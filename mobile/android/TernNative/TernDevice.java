package land.tern.host;

import android.Manifest;
import android.app.Activity;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.ContentResolver;
import android.content.ContentValues;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.location.Location;
import android.location.LocationListener;
import android.location.LocationManager;
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.Uri;
import android.os.Build;
import android.os.CancellationSignal;
import android.os.Handler;
import android.os.Looper;
import android.os.LocaleList;
import android.os.SystemClock;
import android.provider.MediaStore;
import android.provider.OpenableColumns;
import android.provider.Settings;
import android.webkit.MimeTypeMap;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import ternnative.Ternnative;

/**
 * The web's device APIs on Android (experimental; ADR 0035, milestone 2).
 * The app calls the standard API (navigator.geolocation,
 * navigator.clipboard, navigator.share, input type=file); Go sends a
 * device patch with the request's id, the API and its arguments, and this
 * answers through Ternnative.answer with JSON: {"value": …} or {"error":
 * name, "message": …, "code": n}. See mobile/device.go for the protocol.
 *
 * <pre>
 *   geo.get, geo.watch, geo.stop   LocationManager (no Play services); the
 *                                  permission is asked for at first use
 *   clip.write, clip.read          ClipboardManager
 *   share                          the share sheet (ACTION_SEND chooser)
 *   file.pick                      for images, videos or any file, a
 *                                  chooser of the photo picker (API 33+),
 *                                  the camera app (ACTION_IMAGE_CAPTURE)
 *                                  and the files (ACTION_OPEN_DOCUMENT);
 *                                  capture opens
 *                                  the camera, other types
 *                                  ACTION_GET_CONTENT
 *   passkey.create, passkey.get    Credential Manager, Android 14 and later
 *                                  (TernPasskeys.java)
 * </pre>
 *
 * Picked files are copied into the cache (tern-files), which the app may
 * read and upload; each launch empties it. The host also tells Go the
 * phone's languages, reduced motion (animations off) and network.
 */
public final class TernDevice {
    private static final int REQ_LOCATION = 0x7e01, REQ_PICK = 0x7e02, REQ_CAMERA = 0x7e03, REQ_SHARE = 0x7e04, REQ_OPEN = 0x7e05;
    private static final String SHARED = "land.tern.host.SHARED";

    private final TernHost host;
    private final Activity activity;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    /** Bumped by a reload: answers to the old app's requests are dropped. */
    private int generation;

    TernDevice(TernHost host) {
        this.host = host;
        this.activity = host.activity;
        this.passkeys = new TernPasskeys(activity, this::answer);
    }

    /** Passkeys (navigator.credentials). */
    private final TernPasskeys passkeys;

    // Start, reset.

    private ConnectivityManager.NetworkCallback netCallback;
    private boolean online = true;

    /** model is deviceInfo()'s model: the manufacturer and the model,
     * "Google Pixel 8", without the manufacturer twice when the model
     * starts with it ("samsung" "SM-S911B" is "Samsung SM-S911B"). */
    static String model() {
        String m = android.os.Build.MANUFACTURER == null ? "" : android.os.Build.MANUFACTURER.trim();
        String model = android.os.Build.MODEL == null ? "" : android.os.Build.MODEL.trim();
        if (m.isEmpty() || model.toLowerCase(java.util.Locale.ROOT).startsWith(m.toLowerCase(java.util.Locale.ROOT))) return model;
        return Character.toUpperCase(m.charAt(0)) + m.substring(1) + " " + model;
    }

    /** start tells Go what navigator and matchMedia report, before Start,
     * and watches the network. */
    void start() {
        Ternnative.setLanguages(LocaleList.getDefault().toLanguageTags());
        // Intl's default locale: the format locale (dates, numbers).
        Ternnative.setLocale(java.util.Locale.getDefault(java.util.Locale.Category.FORMAT).toLanguageTag());
        Ternnative.setPasskeys(TernPasskeys.supported());
        String version = "", build = "";
        try {
            android.content.pm.PackageInfo pi = activity.getPackageManager().getPackageInfo(activity.getPackageName(), 0);
            version = pi.versionName == null ? "" : pi.versionName;
            build = String.valueOf(pi.getLongVersionCode());
        } catch (Exception ignored) {
        }
        Ternnative.setDevice("android", model(), "Android", android.os.Build.VERSION.RELEASE, version, build);
        ConnectivityManager cm = activity.getSystemService(ConnectivityManager.class);
        if (cm != null) {
            online = connected(cm);
            Ternnative.setOnline(online);
            netCallback = new ConnectivityManager.NetworkCallback() {
                @Override public void onAvailable(Network n) { main.post(() -> setOnline(connected(cm))); }
                @Override public void onLost(Network n) { main.post(() -> setOnline(connected(cm))); }
            };
            try {
                cm.registerDefaultNetworkCallback(netCallback);
            } catch (Exception e) {
                netCallback = null;
            }
        }
        // The files the last launch picked.
        io.execute(() -> delete(filesDir()));
    }

    private static boolean connected(ConnectivityManager cm) {
        Network n = cm.getActiveNetwork();
        NetworkCapabilities c = n == null ? null : cm.getNetworkCapabilities(n);
        return c != null && c.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET);
    }

    private void setOnline(boolean on) {
        if (on == online) return;
        online = on;
        Ternnative.setOnline(on);
    }

    void resumed() {
        ConnectivityManager cm = activity.getSystemService(ConnectivityManager.class);
        if (cm != null) setOnline(connected(cm));
    }

    void stop() {
        ConnectivityManager cm = activity.getSystemService(ConnectivityManager.class);
        if (cm != null && netCallback != null) {
            try {
                cm.unregisterNetworkCallback(netCallback);
            } catch (Exception ignored) {
            }
        }
        reset();
    }

    /** reset ends the requests of an app a reload replaced. */
    void reset() {
        generation++;
        for (List<CancellationSignal> cs : gets.values()) for (CancellationSignal c : cs) c.cancel();
        gets.clear();
        for (int id : new ArrayList<>(watches.keySet())) unwatch(id);
        waitingForPermission.clear();
        pendingPick = 0;
        pendingShare = 0;
        passkeys.reset();
    }

    /** handle does what a device patch asks. */
    void handle(int id, String api, String arg) {
        JSONObject a;
        try {
            a = arg.isEmpty() ? new JSONObject() : new JSONObject(arg);
        } catch (JSONException e) {
            a = new JSONObject();
        }
        if (host.verbose) host.log.log("device " + api + " #" + id + " " + arg);
        switch (api) {
            case "geo.get":
                locate(id, a.optBoolean("high"), a.optDouble("maxAge", 0), false);
                break;
            case "geo.watch":
                locate(id, a.optBoolean("high"), 0, true);
                break;
            case "geo.stop": {
                List<CancellationSignal> cs = gets.remove(id);
                if (cs != null) for (CancellationSignal c : cs) c.cancel();
                unwatch(id);
                break;
            }
            case "clip.write": {
                ClipboardManager cb = activity.getSystemService(ClipboardManager.class);
                cb.setPrimaryClip(ClipData.newPlainText("", a.optString("text")));
                answer(id, value(JSONObject.NULL));
                break;
            }
            case "clip.read":
                paste(id);
                break;
            case "share":
                share(id, a);
                break;
            case "passkey.create":
            case "passkey.get":
                passkeys.handle(id, api, a);
                break;
            case "file.open":
                openFile(id, a);
                break;
            case "file.photos":
                saveToPhotos(id, a);
                break;
            case "locale.set":
                setLanguage(id, a.optString("locale"));
                break;
            case "file.pick":
                pick(id, a.optString("accept"), a.optBoolean("multiple"), a.isNull("capture") ? null : a.optString("capture"), a.optJSONObject("labels"), a.optJSONArray("anchor"));
                break;
            default:
                if (api.startsWith("notify.") || api.startsWith("push.")) {
                    // Notifications and push (TernNotifications.java).
                    int gen = generation;
                    host.notifications.handle(api, a, o -> {
                        if (gen == generation) answer(id, o);
                    });
                    break;
                }
                fail(id, "NotSupportedError", api + " is not supported", 0);
        }
    }

    // Answers.

    static JSONObject value(Object v) {
        JSONObject o = new JSONObject();
        try {
            o.put("value", v);
        } catch (JSONException ignored) {
        }
        return o;
    }

    private void answer(int id, JSONObject o) {
        Ternnative.answer(id, o.toString());
    }

    /** answerLater answers from another thread, unless a reload came first. */
    private void answerLater(int id, JSONObject o, int gen) {
        main.post(() -> {
            if (gen == generation) answer(id, o);
        });
    }

    static JSONObject error(String name, String message) {
        JSONObject o = new JSONObject();
        try {
            o.put("error", name);
            o.put("message", message);
        } catch (JSONException ignored) {
        }
        return o;
    }

    private void fail(int id, String name, String message, int code) {
        JSONObject o = new JSONObject();
        try {
            o.put("error", name);
            o.put("message", message);
            if (code != 0) o.put("code", code);
        } catch (JSONException ignored) {
        }
        answer(id, o);
    }

    // Geolocation.

    private final Map<Integer, List<CancellationSignal>> gets = new HashMap<>();
    private final Map<Integer, LocationListener> watches = new HashMap<>();
    /** Requests that wait for the permission: id to {high, maxAge, watch}. */
    private final Map<Integer, double[]> waitingForPermission = new HashMap<>();

    private boolean granted(String p) {
        return activity.checkSelfPermission(p) == PackageManager.PERMISSION_GRANTED;
    }

    private boolean declared(String p) {
        try {
            String[] ps = activity.getPackageManager()
                    .getPackageInfo(activity.getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions;
            if (ps != null) for (String x : ps) if (x.equals(p)) return true;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return false;
    }

    private void locate(int id, boolean high, double maxAge, boolean watch) {
        boolean fine = granted(Manifest.permission.ACCESS_FINE_LOCATION);
        boolean coarse = granted(Manifest.permission.ACCESS_COARSE_LOCATION);
        if (!fine && !coarse) {
            if (!declared(Manifest.permission.ACCESS_COARSE_LOCATION)) {
                // tern.json's mobile.permissions.location is false.
                fail(id, "GeolocationPositionError", "The app doesn't use the location (tern.json: mobile.permissions.location)", 1);
                return;
            }
            boolean asking = !waitingForPermission.isEmpty();
            waitingForPermission.put(id, new double[] {high ? 1 : 0, maxAge, watch ? 1 : 0});
            if (!asking) {
                activity.requestPermissions(new String[] {
                    Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION}, REQ_LOCATION);
            }
            return;
        }
        LocationManager lm = activity.getSystemService(LocationManager.class);
        List<String> providers = providers(lm, fine);
        if (providers.isEmpty()) {
            fail(id, "GeolocationPositionError", "Location is off", 2);
            return;
        }
        try {
            if (watch) {
                // Every provider that is on: the first fix comes from
                // whichever has one (GPS outdoors, the network indoors).
                LocationListener l = loc -> answer(id, value(position(loc)));
                watches.put(id, l);
                for (String p : providers) lm.requestLocationUpdates(p, 1000, 0, l, Looper.getMainLooper());
                return;
            }
            if (maxAge > 0) {
                for (String p : providers) {
                    Location last = lm.getLastKnownLocation(p);
                    if (last != null && (SystemClock.elapsedRealtimeNanos() - last.getElapsedRealtimeNanos()) / 1e6 <= maxAge) {
                        answer(id, value(position(last)));
                        return;
                    }
                }
            }
            // One position: asked of every provider, the first answers.
            List<CancellationSignal> cs = new ArrayList<>();
            gets.put(id, cs);
            int gen = generation;
            int[] left = {providers.size()};
            for (String p : providers) {
                CancellationSignal cancel = new CancellationSignal();
                cs.add(cancel);
                lm.getCurrentLocation(p, cancel, activity.getMainExecutor(), loc -> {
                    if (gets.get(id) != cs || gen != generation) return;
                    left[0]--;
                    if (loc == null && left[0] > 0) return;
                    gets.remove(id);
                    for (CancellationSignal c : cs) c.cancel();
                    if (loc == null) fail(id, "GeolocationPositionError", "No position", 2);
                    else answer(id, value(position(loc)));
                });
            }
        } catch (SecurityException e) {
            fail(id, "GeolocationPositionError", "User denied Geolocation", 1);
        }
    }

    /** providers are the location providers that are on: GPS (with the
     * fine location), the fused provider and the network's. */
    private static List<String> providers(LocationManager lm, boolean fine) {
        List<String> out = new ArrayList<>();
        String[] all = fine
                ? new String[] {LocationManager.GPS_PROVIDER, LocationManager.FUSED_PROVIDER, LocationManager.NETWORK_PROVIDER}
                : new String[] {LocationManager.FUSED_PROVIDER, LocationManager.NETWORK_PROVIDER};
        for (String p : all) {
            try {
                if (lm.isProviderEnabled(p)) out.add(p);
            } catch (IllegalArgumentException ignored) {
                // Not on this phone.
            }
        }
        return out;
    }

    private void unwatch(int id) {
        LocationListener l = watches.remove(id);
        if (l != null) activity.getSystemService(LocationManager.class).removeUpdates(l);
    }

    private static JSONObject position(Location l) {
        JSONObject p = new JSONObject(), c = new JSONObject();
        try {
            c.put("latitude", l.getLatitude());
            c.put("longitude", l.getLongitude());
            c.put("accuracy", l.hasAccuracy() ? l.getAccuracy() : 0);
            c.put("altitude", l.hasAltitude() ? l.getAltitude() : JSONObject.NULL);
            c.put("altitudeAccuracy", l.hasVerticalAccuracy() ? l.getVerticalAccuracyMeters() : JSONObject.NULL);
            c.put("heading", l.hasBearing() && l.hasSpeed() && l.getSpeed() > 0 ? l.getBearing() : JSONObject.NULL);
            c.put("speed", l.hasSpeed() ? l.getSpeed() : JSONObject.NULL);
            p.put("coords", c);
            p.put("timestamp", l.getTime());
        } catch (JSONException ignored) {
        }
        return p;
    }

    void permissionsResult(int request, String[] permissions, int[] results) {
        if (host.notifications.permissionsResult(request)) return;
        if (request != REQ_LOCATION) return;
        Map<Integer, double[]> waiting = new HashMap<>(waitingForPermission);
        waitingForPermission.clear();
        boolean any = false;
        for (int r : results) any |= r == PackageManager.PERMISSION_GRANTED;
        for (Map.Entry<Integer, double[]> e : waiting.entrySet()) {
            double[] w = e.getValue();
            if (any) locate(e.getKey(), w[0] != 0, w[1], w[2] != 0);
            else fail(e.getKey(), "GeolocationPositionError", "User denied Geolocation", 1);
        }
    }

    // Clipboard.

    private void paste(int id) {
        ClipboardManager cb = activity.getSystemService(ClipboardManager.class);
        ClipData clip = cb.getPrimaryClip();
        StringBuilder s = new StringBuilder();
        if (clip != null) {
            for (int i = 0; i < clip.getItemCount(); i++) {
                CharSequence t = clip.getItemAt(i).coerceToText(activity);
                if (t != null) s.append(t);
            }
        }
        answer(id, value(s.toString()));
    }

    // Sharing.

    private int pendingShare;
    private boolean shareChosen;
    private BroadcastReceiver shareReceiver;

    private void share(int id, JSONObject a) {
        String title = a.optString("title"), text = a.optString("text"), url = a.optString("url");
        String body = text.isEmpty() ? url : url.isEmpty() ? text : text + "\n" + url;
        // Files: Go wrote each under its own name; TernFiles serves them
        // to the app the user chooses, read only.
        ArrayList<Uri> uris = new ArrayList<>();
        String type = null;
        JSONArray files = a.optJSONArray("files");
        for (int i = 0; files != null && i < files.length(); i++) {
            JSONObject f = files.optJSONObject(i);
            Uri u = f == null ? null : TernFiles.uri(activity, f.optString("path"));
            if (u == null) continue;
            uris.add(u);
            String t = f.optString("type", "application/octet-stream");
            type = type == null ? t : commonType(type, t);
        }
        if (body.isEmpty() && uris.isEmpty()) body = title;
        Intent send = new Intent(uris.size() > 1 ? Intent.ACTION_SEND_MULTIPLE : Intent.ACTION_SEND);
        if (uris.isEmpty()) {
            send.setType("text/plain");
        } else {
            send.setType(type);
            if (uris.size() > 1) send.putParcelableArrayListExtra(Intent.EXTRA_STREAM, uris);
            else send.putExtra(Intent.EXTRA_STREAM, uris.get(0));
            android.content.ClipData clip = android.content.ClipData.newRawUri(title, uris.get(0));
            for (int i = 1; i < uris.size(); i++) clip.addItem(new android.content.ClipData.Item(uris.get(i)));
            send.setClipData(clip);
            send.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        }
        if (!body.isEmpty()) send.putExtra(Intent.EXTRA_TEXT, body);
        if (!title.isEmpty()) {
            send.putExtra(Intent.EXTRA_SUBJECT, title);
            send.putExtra(Intent.EXTRA_TITLE, title);
        }
        // The chooser says which app the user chose: without one, the
        // share was dismissed (AbortError).
        if (shareReceiver == null) {
            shareReceiver = new BroadcastReceiver() {
                @Override public void onReceive(Context c, Intent i) { shareChosen = true; }
            };
            activity.registerReceiver(shareReceiver, new IntentFilter(SHARED), Context.RECEIVER_NOT_EXPORTED);
        }
        Intent chosen = new Intent(SHARED).setPackage(activity.getPackageName());
        PendingIntent pi = PendingIntent.getBroadcast(activity, 0, chosen,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE);
        Intent chooser = Intent.createChooser(send, title.isEmpty() ? null : title, pi.getIntentSender());
        pendingShare = id;
        shareChosen = false;
        try {
            activity.startActivityForResult(chooser, REQ_SHARE);
        } catch (Exception e) {
            pendingShare = 0;
            fail(id, "AbortError", e.getMessage() == null ? "No share sheet" : e.getMessage(), 0);
        }
    }

    private int pendingOpen;

    /** openFile hands a file to the app that opens its type, read only
     * through TernFiles; without one, the share sheet. It answers when the
     * user comes back. */
    private void openFile(int id, JSONObject a) {
        Uri u = TernFiles.uri(activity, a.optString("path"));
        if (u == null) {
            fail(id, "NotFoundError", "No such file", 0);
            return;
        }
        String type = a.optString("type");
        if (type.isEmpty()) type = "application/octet-stream";
        String name = a.optString("name");
        Intent view = new Intent(Intent.ACTION_VIEW).setDataAndType(u, type)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        view.setClipData(android.content.ClipData.newRawUri(name, u));
        pendingOpen = id;
        try {
            // Android 11 and later hide other apps from resolveActivity
            // without <queries>: try the viewer, then the share sheet.
            try {
                activity.startActivityForResult(view, REQ_OPEN);
            } catch (android.content.ActivityNotFoundException none) {
                Intent send = new Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, u)
                        .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                send.setClipData(android.content.ClipData.newRawUri(name, u));
                activity.startActivityForResult(Intent.createChooser(send, name.isEmpty() ? null : name), REQ_OPEN);
            }
        } catch (Exception e) {
            pendingOpen = 0;
            fail(id, "NotSupportedError", e.getMessage() == null ? "No app opens this file" : e.getMessage(), 0);
        }
    }

    /** saveToPhotos copies an image or a video into the shared Pictures
     * or Movies collection (MediaStore, Android 10 and later, without a
     * permission), in a folder named for the app. */
    private void saveToPhotos(int id, JSONObject a) {
        String path = a.optString("path"), type = a.optString("type"), name = a.optString("name");
        File f = new File(path);
        if (path.isEmpty() || !f.isFile()) {
            fail(id, "NotFoundError", "No such file", 0);
            return;
        }
        boolean video = type.startsWith("video/");
        if (!video && !type.startsWith("image/")) {
            fail(id, "NotSupportedError", "Only images and videos go to the gallery", 0);
            return;
        }
        if (Build.VERSION.SDK_INT < 29) {
            fail(id, "NotSupportedError", "Saving to the gallery needs Android 10", 0);
            return;
        }
        int gen = generation;
        String app = String.valueOf(activity.getApplicationInfo().loadLabel(activity.getPackageManager()));
        new Thread(() -> {
            ContentResolver cr = activity.getContentResolver();
            ContentValues v = new ContentValues();
            v.put(MediaStore.MediaColumns.DISPLAY_NAME, name.isEmpty() ? f.getName() : name);
            v.put(MediaStore.MediaColumns.MIME_TYPE, type);
            v.put(MediaStore.MediaColumns.RELATIVE_PATH, (video ? android.os.Environment.DIRECTORY_MOVIES : android.os.Environment.DIRECTORY_PICTURES) + "/" + app);
            v.put(MediaStore.MediaColumns.IS_PENDING, 1);
            Uri collection = video ? MediaStore.Video.Media.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY)
                    : MediaStore.Images.Media.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY);
            Uri u = null;
            try {
                u = cr.insert(collection, v);
                if (u == null) throw new java.io.IOException("The gallery didn't take the file");
                try (InputStream in = new java.io.FileInputStream(f); OutputStream out = cr.openOutputStream(u)) {
                    if (out == null) throw new java.io.IOException("The gallery didn't take the file");
                    byte[] buf = new byte[64 * 1024];
                    for (int n; (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
                }
                ContentValues done = new ContentValues();
                done.put(MediaStore.MediaColumns.IS_PENDING, 0);
                cr.update(u, done, null, null);
                answerLater(id, value(JSONObject.NULL), gen);
            } catch (Exception e) {
                if (u != null) cr.delete(u, null, null);
                answerLater(id, error("DataError", e.getMessage() == null ? "The gallery didn't take the file" : e.getMessage()), gen);
            }
        }).start();
    }

    /** The MIME type that covers both: image/png and image/jpeg are image/*. */
    private static String commonType(String a, String b) {
        if (a.equals(b)) return a;
        int i = a.indexOf('/'), j = b.indexOf('/');
        if (i > 0 && j > 0 && a.substring(0, i).equals(b.substring(0, j))) return a.substring(0, i) + "/*";
        return "*/*";
    }

    private void shareDone() {
        int id = pendingShare;
        if (id == 0) return;
        int gen = generation;
        // The broadcast may come just after the result.
        main.postDelayed(() -> {
            if (pendingShare != id || gen != generation) return;
            pendingShare = 0;
            if (shareChosen) answer(id, value(JSONObject.NULL));
            else fail(id, "AbortError", "Share canceled", 0);
        }, 300);
    }

    // Files.

    private int pendingPick;
    private Uri cameraUri;

    private File filesDir() { return new File(activity.getCacheDir(), "tern-files"); }

    private static void delete(File f) {
        File[] kids = f.listFiles();
        if (kids != null) for (File k : kids) delete(k);
        //noinspection ResultOfMethodCallIgnored
        f.delete();
    }

    /** The MIME types accept names: image/png, image/*, and extensions. */
    private static List<String> types(String accept) {
        List<String> out = new ArrayList<>();
        for (String raw : accept.split(",")) {
            String a = raw.trim().toLowerCase();
            if (a.isEmpty()) continue;
            if (a.startsWith(".")) {
                String t = MimeTypeMap.getSingleton().getMimeTypeFromExtension(a.substring(1));
                if (t != null) out.add(t);
            } else out.add(a);
        }
        return out;
    }

    private void pick(int id, String accept, boolean multiple, String capture, JSONObject labels, JSONArray anchor) {
        List<String> ts = types(accept);
        boolean mediaOnly = !ts.isEmpty();
        for (String t : ts) mediaOnly &= t.startsWith("image/") || t.startsWith("video/");
        boolean images = ts.isEmpty(), videos = ts.isEmpty();
        for (String t : ts) {
            images |= t.startsWith("image/") || t.equals("*/*");
            videos |= t.startsWith("video/") || t.equals("*/*");
        }
        pendingPick = id;
        try {
            boolean camera = cameraAllowed();
            if (capture != null && mediaOnly && camera) {
                Intent cam = cameraIntent(videos && !images, capture);
                activity.startActivityForResult(cam, REQ_CAMERA);
                return;
            }
            Intent files = new Intent(Intent.ACTION_GET_CONTENT);
            files.addCategory(Intent.CATEGORY_OPENABLE);
            files.setType(ts.size() == 1 ? ts.get(0) : "*/*");
            if (ts.size() > 1) files.putExtra(Intent.EXTRA_MIME_TYPES, ts.toArray(new String[0]));
            files.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, multiple);
            if (!images && !videos) {
                activity.startActivityForResult(files, REQ_PICK);
                return;
            }
            // A field that takes any file, or images or videos: a sheet
            // from the bottom with the photo picker, the camera and the
            // files, in the app's language (tern.native.file.*), as the
            // iOS host shows. The files are ACTION_OPEN_DOCUMENT: the photo
            // picker takes over ACTION_GET_CONTENT for images.
            final Intent photos;
            if (Build.VERSION.SDK_INT >= 33) {
                // The photo picker: no permission.
                photos = new Intent(MediaStore.ACTION_PICK_IMAGES);
                if (images != videos) photos.setType(images ? "image/*" : "video/*");
                if (multiple) photos.putExtra(MediaStore.EXTRA_PICK_IMAGES_MAX, MediaStore.getPickImagesMaxLimit());
            } else {
                photos = new Intent(Intent.ACTION_GET_CONTENT);
                photos.addCategory(Intent.CATEGORY_OPENABLE);
                photos.setType(images && videos ? "*/*" : images ? "image/*" : "video/*");
                if (images && videos) photos.putExtra(Intent.EXTRA_MIME_TYPES, new String[] {"image/*", "video/*"});
                photos.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, multiple);
            }
            Intent docs = new Intent(Intent.ACTION_OPEN_DOCUMENT);
            docs.addCategory(Intent.CATEGORY_OPENABLE);
            docs.setType(ts.size() == 1 ? ts.get(0) : "*/*");
            if (ts.size() > 1) docs.putExtra(Intent.EXTRA_MIME_TYPES, ts.toArray(new String[0]));
            docs.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, multiple);
            boolean videoOnly = videos && !images;
            List<String> names = new ArrayList<>();
            List<String> icons = new ArrayList<>();
            List<Runnable> acts = new ArrayList<>();
            names.add(label(labels, "library", "Photo Library"));
            icons.add("photo.on.rectangle");
            acts.add(() -> startPick(id, photos, REQ_PICK));
            if (camera) {
                names.add(videoOnly ? label(labels, "cameraVideo", "Take Photo or Video") : label(labels, "camera", "Take Photo"));
                icons.add("camera");
                acts.add(() -> {
                    try {
                        startPick(id, cameraIntent(videoOnly, capture), REQ_CAMERA);
                    } catch (Exception e) {
                        failPick(id, e);
                    }
                });
            }
            names.add(label(labels, "files", "Choose File"));
            icons.add("folder");
            acts.add(() -> startPick(id, docs, REQ_PICK));
            Runnable cancel = () -> {
                if (pendingPick != id) return;
                pendingPick = 0;
                answer(id, value(new JSONArray()));
            };
            // A menu at the input (the paperclip), with icons, as the iOS
            // host shows; without a view to show it from, a bottom sheet.
            android.view.View at = null;
            for (int i = 0; anchor != null && i < anchor.length() && at == null; i++) at = host.shownView(anchor.optInt(i));
            if (at != null) sourceMenu(at, names, icons, acts, cancel);
            else sourceSheet(names, acts, label(labels, "cancel", "Cancel"), cancel);
        } catch (Exception e) {
            pendingPick = 0;
            dropCameraUri();
            host.log.log("file.pick: " + e);
            answer(id, value(new JSONArray()));
        }
    }

    /**
     * setLanguage makes the system's own views follow the app's language
     * (setLocale; Go keeps it for navigator and Intl): on Android 13 and
     * later the app's locale, as Settings' per-app language sets it, which
     * the system keeps and applies at once (the activity handles the
     * configuration change without restarting). "" goes back to the
     * phone's languages.
     */
    private void setLanguage(int id, String tag) {
        if (Build.VERSION.SDK_INT >= 33) {
            try {
                android.app.LocaleManager lm = activity.getSystemService(android.app.LocaleManager.class);
                if (lm != null) lm.setApplicationLocales(tag.isEmpty() ? LocaleList.getEmptyLocaleList() : LocaleList.forLanguageTags(tag));
            } catch (Exception e) {
                host.log.log("setLocale: " + e);
            }
        }
        answer(id, value(JSONObject.NULL));
    }

    /** label is one of the sheet's texts, as the app sent it (its
     * language), else English. */
    private static String label(JSONObject labels, String key, String english) {
        String v = labels == null ? "" : labels.optString(key, "");
        return v.isEmpty() ? english : v;
    }

    /** startPick starts what the user chose in the sheet. */
    private void startPick(int id, Intent intent, int request) {
        if (pendingPick != id) return;
        try {
            activity.startActivityForResult(intent, request);
        } catch (Exception e) {
            failPick(id, e);
        }
    }

    private void failPick(int id, Exception e) {
        if (pendingPick != id) return;
        pendingPick = 0;
        dropCameraUri();
        host.log.log("file.pick: " + e);
        answer(id, value(new JSONArray()));
    }

    /**
     * sourceSheet shows a sheet from the bottom of the screen with a row
     * for each choice and Cancel below them, in the app's scheme. Cancel,
     * a tap outside and Back run cancel.
     */
    /** sourceMenu shows the file input's sources as a menu at v, with icons. */
    private void sourceMenu(android.view.View v, List<String> names, List<String> icons, List<Runnable> acts, Runnable cancel) {
        float d = activity.getResources().getDisplayMetrics().density;
        android.widget.PopupMenu m = new android.widget.PopupMenu(host.themed(), v, android.view.Gravity.START);
        int color = host.dark() ? 0xffe6e1e5 : 0xff1c1b1f;
        for (int i = 0; i < names.size(); i++) {
            android.view.MenuItem mi = m.getMenu().add(0, i, i, names.get(i));
            android.graphics.drawable.Drawable icon = Icons.icon(icons.get(i), 24 * d, color);
            if (icon != null) mi.setIcon(icon);
        }
        if (Build.VERSION.SDK_INT >= 29) m.setForceShowIcon(true);
        boolean[] chosen = {false};
        m.setOnMenuItemClickListener(mi -> {
            chosen[0] = true;
            acts.get(mi.getItemId()).run();
            return true;
        });
        m.setOnDismissListener(pm -> {
            // A choice dismisses the menu before its click: wait for it.
            v.post(() -> {
                if (!chosen[0]) cancel.run();
            });
        });
        m.show();
    }

    private void sourceSheet(List<String> names, List<Runnable> acts, String cancelText, Runnable cancel) {
        float d = activity.getResources().getDisplayMetrics().density;
        android.content.Context c = host.themed();
        android.app.Dialog dlg = new android.app.Dialog(c);
        dlg.requestWindowFeature(android.view.Window.FEATURE_NO_TITLE);
        boolean dark = host.dark();
        android.widget.LinearLayout col = new android.widget.LinearLayout(c);
        col.setOrientation(android.widget.LinearLayout.VERTICAL);
        android.graphics.drawable.GradientDrawable bg = new android.graphics.drawable.GradientDrawable();
        float r = 28 * d;
        bg.setCornerRadii(new float[] {r, r, r, r, 0, 0, 0, 0});
        bg.setColor(dark ? 0xff2b2930 : 0xfff7f2fa);
        col.setBackground(bg);
        col.setPadding(0, Math.round(12 * d), 0, Math.round(8 * d));
        boolean[] chosen = {false};
        android.util.TypedValue ripple = new android.util.TypedValue();
        c.getTheme().resolveAttribute(android.R.attr.selectableItemBackground, ripple, true);
        for (int i = 0; i <= names.size(); i++) {
            boolean isCancel = i == names.size();
            android.widget.TextView row = new android.widget.TextView(c);
            row.setText(isCancel ? cancelText : names.get(i));
            row.setTextSize(android.util.TypedValue.COMPLEX_UNIT_SP, 16);
            row.setTextColor(isCancel ? host.accent() : dark ? 0xffe6e1e5 : 0xff1c1b1f);
            row.setGravity(android.view.Gravity.CENTER_VERTICAL);
            row.setPadding(Math.round(24 * d), 0, Math.round(24 * d), 0);
            row.setMinHeight(Math.round(56 * d));
            if (ripple.resourceId != 0) row.setBackgroundResource(ripple.resourceId);
            row.setFocusable(true);
            Runnable act = isCancel ? null : acts.get(i);
            row.setOnClickListener(v -> {
                chosen[0] = act != null;
                dlg.dismiss();
                if (act != null) act.run();
            });
            if (isCancel) {
                android.view.View line = new android.view.View(c);
                line.setBackgroundColor(dark ? 0x33ffffff : 0x1f000000);
                android.widget.LinearLayout.LayoutParams lp = new android.widget.LinearLayout.LayoutParams(-1, Math.max(1, Math.round(d)));
                lp.topMargin = lp.bottomMargin = Math.round(4 * d);
                col.addView(line, lp);
            }
            col.addView(row, new android.widget.LinearLayout.LayoutParams(-1, -2));
        }
        dlg.setContentView(col);
        android.view.Window win = dlg.getWindow();
        if (win != null) {
            win.setBackgroundDrawable(new android.graphics.drawable.ColorDrawable(android.graphics.Color.TRANSPARENT));
            win.setGravity(android.view.Gravity.BOTTOM);
            win.setLayout(android.view.ViewGroup.LayoutParams.MATCH_PARENT, android.view.ViewGroup.LayoutParams.WRAP_CONTENT);
            win.setWindowAnimations(android.R.style.Animation_InputMethod);
        }
        dlg.setCanceledOnTouchOutside(true);
        dlg.setOnDismissListener(di -> {
            if (!chosen[0]) cancel.run();
        });
        dlg.show();
    }

    /**
     * cameraAllowed reports whether the camera app can take a photo for
     * the app: there is a camera, and the app doesn't declare CAMERA
     * without having it (ACTION_IMAGE_CAPTURE fails then).
     */
    private boolean cameraAllowed() {
        PackageManager pm = activity.getPackageManager();
        if (!pm.hasSystemFeature(PackageManager.FEATURE_CAMERA_ANY)) return false;
        if (activity.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) return true;
        try {
            String[] declared = pm.getPackageInfo(activity.getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions;
            if (declared != null) for (String p : declared) if (Manifest.permission.CAMERA.equals(p)) return false;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return true;
    }

    /**
     * cameraIntent asks the camera app for a photo (or a video) written
     * into a MediaStore entry of this app's (no permission), which
     * activityResult copies and removes. (Not a pending entry: only its
     * owner may write that.)
     */
    private Intent cameraIntent(boolean video, String capture) {
        dropCameraUri();
        ContentValues cv = new ContentValues();
        String stamp = String.valueOf(System.currentTimeMillis() / 1000);
        cv.put(MediaStore.MediaColumns.DISPLAY_NAME, (video ? "VID_" : "IMG_") + stamp + (video ? ".mp4" : ".jpg"));
        cv.put(MediaStore.MediaColumns.MIME_TYPE, video ? "video/mp4" : "image/jpeg");
        Uri collection = video ? MediaStore.Video.Media.EXTERNAL_CONTENT_URI : MediaStore.Images.Media.EXTERNAL_CONTENT_URI;
        cameraUri = activity.getContentResolver().insert(collection, cv);
        Intent cam = new Intent(video ? MediaStore.ACTION_VIDEO_CAPTURE : MediaStore.ACTION_IMAGE_CAPTURE);
        cam.putExtra(MediaStore.EXTRA_OUTPUT, cameraUri);
        cam.addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
        if ("user".equals(capture)) cam.putExtra("android.intent.extras.CAMERA_FACING", 1);
        return cam;
    }

    /** dropCameraUri removes the camera's MediaStore entry, unused. */
    private void dropCameraUri() {
        Uri u = cameraUri;
        cameraUri = null;
        if (u == null) return;
        ContentResolver cr = activity.getContentResolver();
        io.execute(() -> {
            try {
                cr.delete(u, null, null);
            } catch (Exception ignored) {
            }
        });
    }

    void activityResult(int request, int result, Intent data) {
        if (request == REQ_OPEN) {
            int id = pendingOpen;
            pendingOpen = 0;
            if (id != 0) answer(id, value(JSONObject.NULL));
            return;
        }
        if (request == REQ_SHARE) {
            shareDone();
            return;
        }
        if (request != REQ_PICK && request != REQ_CAMERA) return;
        int id = pendingPick;
        pendingPick = 0;
        if (id == 0) return;
        int gen = generation;
        List<Uri> uris = new ArrayList<>();
        // The camera's entry: from capture, or the camera in the chooser,
        // which answers without data.
        Uri cam = cameraUri;
        cameraUri = null;
        if (result == Activity.RESULT_OK) {
            if (data != null && data.getClipData() != null) {
                ClipData c = data.getClipData();
                for (int i = 0; i < c.getItemCount(); i++) uris.add(c.getItemAt(i).getUri());
            } else if (data != null && data.getData() != null) uris.add(data.getData());
            if (cam != null && (request == REQ_CAMERA || uris.isEmpty())) {
                uris.clear();
                uris.add(cam);
            }
        }
        if (host.verbose) host.log.log("file.pick #" + id + ": result " + result + ", " + uris.size() + " files");
        ContentResolver cr = activity.getContentResolver();
        io.execute(() -> {
            JSONArray files = new JSONArray();
            for (Uri u : uris) {
                JSONObject f = keep(cr, u);
                if (f != null) files.put(f);
            }
            if (cam != null) {
                try {
                    cr.delete(cam, null, null);
                } catch (Exception ignored) {
                }
            }
            answerLater(id, value(files), gen);
        });
    }

    /** keep copies a picked file into the app's cache and describes it. */
    private JSONObject keep(ContentResolver cr, Uri u) {
        String name = null;
        try (Cursor c = cr.query(u, new String[] {OpenableColumns.DISPLAY_NAME}, null, null, null)) {
            if (c != null && c.moveToFirst() && !c.isNull(0)) name = c.getString(0);
        } catch (Exception ignored) {
        }
        String type = cr.getType(u);
        if (name == null || name.isEmpty()) {
            String ext = type == null ? null : MimeTypeMap.getSingleton().getExtensionFromMimeType(type);
            name = "file" + (ext == null ? "" : "." + ext);
        }
        name = name.replace('/', '_');
        if (type == null) {
            int dot = name.lastIndexOf('.');
            type = dot < 0 ? null : MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substring(dot + 1).toLowerCase());
            if (type == null) type = "application/octet-stream";
        }
        File dir = new File(filesDir(), UUID.randomUUID().toString());
        //noinspection ResultOfMethodCallIgnored
        dir.mkdirs();
        File to = new File(dir, name);
        try (InputStream in = cr.openInputStream(u); OutputStream out = new FileOutputStream(to)) {
            if (in == null) return null;
            byte[] buf = new byte[65536];
            for (int n; (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
        } catch (Exception e) {
            main.post(() -> host.log.log("file.pick: " + e));
            return null;
        }
        JSONObject f = new JSONObject();
        try {
            f.put("path", to.getPath());
            f.put("name", name);
            f.put("type", type);
            f.put("size", to.length());
            f.put("lastModified", System.currentTimeMillis());
        } catch (JSONException ignored) {
        }
        return f;
    }
}
