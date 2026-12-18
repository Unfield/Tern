package land.tern.host;

import android.content.Context;
import android.os.Handler;
import android.os.Looper;
import android.util.DisplayMetrics;
import android.util.Log;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.TimeZone;

import ternnative.Ternnative;

/**
 * Runs the app's listeners for what reaches it in the background
 * (experimental): an action handled without opening the app, a push that
 * wakes it. When the app runs (its activity started it), the notice goes
 * to it; otherwise this starts the app without its screens: Go runs the
 * app as usual, and of its patches only the device requests for
 * notifications and push are done, others refused. The notice carries a
 * wait id; the app answers with notify.done when its listeners' waitUntil
 * promises have settled, or LIMIT ends the wait. When the activity starts
 * later it starts the app again, with its screens (Bridge.Start replaces
 * the app).
 */
final class TernBackground {
    /** How long a run may take: a receiver's goAsync gets less than a minute. */
    static final long LIMIT = 25_000;
    private static final String TAG = "tern";
    private static final Handler main = new Handler(Looper.getMainLooper());
    private static final Map<Integer, Runnable> waits = new HashMap<>();
    private static int nextWait = 1;
    /** This class started the app (no activity runs it). */
    private static boolean headless;
    private static int generation;
    private static TernNotifications notifications;

    private TernBackground() {}

    /**
     * deliver gives the app a notice (kind click or push) and calls done
     * when its listeners are done, or after LIMIT. Any thread.
     */
    static void deliver(Context c, String kind, JSONObject body, Runnable done) {
        deliver(c, kind, body, LIMIT, done);
    }

    /** deliver with a shorter limit, in ms (a foreground broadcast's 10 s). */
    static void deliver(Context c, String kind, JSONObject body, long limit, Runnable done) {
        main.post(() -> {
            int w = nextWait++;
            waits.put(w, done);
            main.postDelayed(() -> finish(w), Math.min(limit, LIMIT));
            try {
                body.put("wait", w);
            } catch (JSONException ignored) {
            }
            if (TernNotifications.running == null && !headless) {
                if (Ternnative.isDevHost()) {
                    // The dev host gets its bundle from tern native dev, with
                    // its screens: nothing to run here.
                    finish(w);
                    return;
                }
                if (!start(c)) {
                    finish(w);
                    return;
                }
            }
            try {
                Ternnative.notice(kind, body.toString());
            } catch (Exception e) {
                Log.w(TAG, "background " + kind + ": " + e.getMessage());
                finish(w);
                return;
            }
            if (headless) tick();
        });
    }

    /** finish ends the wait w (notify.done, or the limit). */
    static void finish(int w) {
        main.post(() -> {
            Runnable done = waits.remove(w);
            if (done != null) done.run();
        });
    }

    /** hostStarted: the activity starts the app with its screens. */
    static void hostStarted() {
        if (!headless) return;
        headless = false;
        generation++;
        notifications = null;
    }

    /** start starts the app without its screens, as TernHost.start does with them. */
    private static boolean start(Context c) {
        DisplayMetrics dm = c.getResources().getDisplayMetrics();
        float d = dm.density;
        try {
            Ternnative.setFonts(new SystemFonts(d));
        } catch (Exception e) {
            Log.w(TAG, "system font: " + e.getMessage());
        }
        Ternnative.setDataDir(new File(c.getFilesDir(), "tern").getPath());
        Ternnative.setCacheDir(new File(c.getCacheDir(), "tern-pages").getPath());
        TimeZone zone = TimeZone.getDefault();
        Ternnative.setTimeZone(zone.getID(), zone.getOffset(System.currentTimeMillis()) / 1000);
        String s = Ternnative.server();
        if (s != null && !s.isEmpty()) {
            String local = TernHost.emulatorLocal(s);
            if (!local.equals(s)) Ternnative.setServer(local);
        }
        Ternnative.setNotificationPermission(TernNotifications.permission(c));
        notifications = new TernNotifications(c, null);
        Ternnative.setWaker(() -> main.post(TernBackground::tick));
        Ternnative.setLogger(TernLog.shared);
        Ternnative.prepare();
        headless = true;
        generation++;
        try {
            apply(Ternnative.start(dm.widthPixels / d, dm.heightPixels / d, ""));
        } catch (Exception e) {
            Log.w(TAG, "the app couldn't start in the background: " + e.getMessage());
            headless = false;
            return false;
        }
        Log.i(TAG, "started in the background");
        return true;
    }

    private static void tick() {
        if (!headless) return;
        try {
            apply(Ternnative.tick());
        } catch (Exception e) {
            Log.w(TAG, "background tick: " + e.getMessage());
        }
    }

    /** apply does the device requests among patches; the views have no screen. */
    private static void apply(String json) {
        if (json == null || json.isEmpty() || json.equals("[]")) return;
        List<Patch> patches;
        try {
            patches = Patch.parse(json);
        } catch (Exception e) {
            return;
        }
        for (Patch p : patches) {
            if (!"device".equals(p.op) || p.title == null) continue;
            final int id = p.n, gen = generation;
            String api = p.title;
            if (api.startsWith("notify.") || api.startsWith("push.")) {
                JSONObject a;
                try {
                    a = new JSONObject(p.arg == null || p.arg.isEmpty() ? "{}" : p.arg);
                } catch (JSONException e) {
                    a = new JSONObject();
                }
                notifications.handle(api, a, o -> {
                    if (gen == generation && headless) Ternnative.answer(id, o.toString());
                });
            } else if (id != 0 && !api.equals("module.listen") && !api.endsWith(".stop")) {
                Ternnative.answer(id, TernDevice.error("NotSupportedError", api + " is not available while the app runs in the background").toString());
            }
        }
    }
}
