package land.tern.host;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.net.Uri;
import android.net.http.HttpResponseCache;
import android.os.Handler;
import android.os.Looper;
import android.util.Base64;
import android.util.LruCache;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.net.URLDecoder;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import ternnative.Ternnative;

/**
 * TernImages loads images for <img>: data: URLs, and http(s) URLs through
 * HttpURLConnection with an HTTP cache on disk (100 MB), decoded off the
 * main thread and kept in memory (an eighth of the app's heap).
 */
final class TernImages {
    private TernImages() {}

    interface Done {
        void loaded(Bitmap b);
    }

    private static final LruCache<String, Bitmap> cache =
            new LruCache<String, Bitmap>((int) Math.min(Integer.MAX_VALUE, Runtime.getRuntime().maxMemory() / 8)) {
                @Override
                protected int sizeOf(String key, Bitmap b) { return b.getByteCount(); }
            };
    private static final Map<String, List<Done>> waiting = new HashMap<>();
    private static final ExecutorService pool = Executors.newFixedThreadPool(4);
    private static final Handler main = new Handler(Looper.getMainLooper());
    private static boolean httpCache;

    static Bitmap cached(String url) { return url.isEmpty() ? null : cache.get(url); }

    static void load(Context ctx, final String url, Done done) {
        List<Done> list = waiting.get(url);
        if (list != null) {
            list.add(done);
            return;
        }
        list = new ArrayList<>();
        list.add(done);
        waiting.put(url, list);
        if (!httpCache) {
            httpCache = true;
            try {
                HttpResponseCache.install(new File(ctx.getCacheDir(), "tern-images"), 100L << 20);
            } catch (Exception ignored) {
            }
        }
        pool.execute(() -> {
            Bitmap b = null;
            try {
                b = url.startsWith("file://") ? file(Uri.parse(url).getPath()) : decode(fetch(url));
            } catch (Exception e) {
                android.util.Log.w("tern", "image " + url.substring(0, Math.min(url.length(), 120)) + ": " + e);
            }
            final Bitmap img = b;
            main.post(() -> {
                if (img != null) cache.put(url, img);
                List<Done> l = waiting.remove(url);
                if (l != null) for (Done d : l) d.loaded(img);
            });
        });
    }

    /** A file the user picked (URL.createObjectURL), decoded at about the
     * screen's size: a photo's 12 or 50 megapixels would take 48 or 200 MB. */
    private static Bitmap file(String path) {
        BitmapFactory.Options o = new BitmapFactory.Options();
        o.inJustDecodeBounds = true;
        BitmapFactory.decodeFile(path, o);
        if (o.outWidth <= 0 || o.outHeight <= 0) return null;
        android.util.DisplayMetrics dm = android.content.res.Resources.getSystem().getDisplayMetrics();
        int side = Math.max(dm.widthPixels, dm.heightPixels);
        int sample = 1;
        while (Math.max(o.outWidth, o.outHeight) / (sample * 2) >= side) sample *= 2;
        o = new BitmapFactory.Options();
        o.inSampleSize = sample;
        Bitmap b = BitmapFactory.decodeFile(path, o);
        if (b == null) return null;
        // The camera's orientation.
        try {
            int o2 = new android.media.ExifInterface(path).getAttributeInt(android.media.ExifInterface.TAG_ORIENTATION, 1);
            int deg = o2 == 6 ? 90 : o2 == 3 ? 180 : o2 == 8 ? 270 : 0;
            if (deg != 0) {
                android.graphics.Matrix m = new android.graphics.Matrix();
                m.postRotate(deg);
                Bitmap r = Bitmap.createBitmap(b, 0, 0, b.getWidth(), b.getHeight(), m, true);
                if (r != b) b.recycle();
                b = r;
            }
        } catch (Exception ignored) {
        }
        b.prepareToDraw();
        return b;
    }

    private static byte[] fetch(String url) throws Exception {
        if (url.startsWith("data:")) {
            int comma = url.indexOf(',');
            if (comma < 0) return null;
            String meta = url.substring(0, comma), payload = url.substring(comma + 1);
            if (meta.endsWith(";base64")) return Base64.decode(payload, Base64.DEFAULT);
            return URLDecoder.decode(payload, "UTF-8").getBytes("UTF-8");
        }
        // Redirects are followed here, so that each hop gets the cookies
        // of where it goes: the app's session only on the app's server.
        HttpURLConnection c = null;
        URL u = new URL(url);
        for (int hops = 0; ; hops++) {
            c = (HttpURLConnection) u.openConnection();
            c.setInstanceFollowRedirects(false);
            c.setConnectTimeout(30000);
            c.setReadTimeout(60000);
            String cookies = Ternnative.imageCookies(u.toString());
            if (cookies != null && !cookies.isEmpty()) c.setRequestProperty("Cookie", cookies);
            int code = c.getResponseCode();
            String to = c.getHeaderField("Location");
            if (code < 300 || code > 399 || code == 304 || to == null || hops >= 10) break;
            URL next = new URL(u, to);
            c.disconnect();
            if (!"http".equals(next.getProtocol()) && !"https".equals(next.getProtocol())) return null;
            u = next;
        }
        try (InputStream in = c.getInputStream()) {
            ByteArrayOutputStream out = new ByteArrayOutputStream();
            byte[] buf = new byte[16384];
            for (int n; (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
            return out.toByteArray();
        } finally {
            c.disconnect();
        }
    }

    private static Bitmap decode(byte[] b) {
        if (b == null) return null;
        Bitmap bmp = BitmapFactory.decodeByteArray(b, 0, b.length);
        if (bmp != null) bmp.prepareToDraw();
        return bmp;
    }
}
