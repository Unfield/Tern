package land.tern.host;

import android.Manifest;
import android.app.Activity;
import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.RemoteInput;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.drawable.Icon;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.net.Uri;
import android.provider.Settings;
import android.util.Base64;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URI;
import java.net.URL;
import java.net.URLDecoder;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

import ternnative.Ternnative;

/**
 * Notifications and push on Android (experimental; ADR 0035, milestone 4).
 * The app uses the web's Notification and @ternkit/tern/device's
 * pushManager and notifications; Go sends device patches
 * (mobile/notify.go), which TernDevice passes here:
 *
 * <pre>
 *   notify.request              POST_NOTIFICATIONS (Android 13 and newer)
 *   notify.show, notify.close   NotificationManager, on the app's channel;
 *                               an alarm (TernNotificationReceiver) for
 *                               notifications.schedule
 *   notify.pending, notify.cancel
 *   notify.exact, notify.requestExact
 *                               exact alarms: SCHEDULE_EXACT_ALARM's
 *                               setting, USE_EXACT_ALARM
 *   notify.badge                the badge count, as notifications' number
 *   push.subscribe, push.get, push.unsubscribe
 *                               UnifiedPush: a distributor app (such as
 *                               ntfy) gives the endpoint, a Web Push
 *                               endpoint; messages come encrypted (RFC
 *                               8291) to TernPushReceiver, and Go
 *                               decrypts them; or, in builds with
 *                               mobile.android.fcm and where Google Play
 *                               services is, FCM (TernFcmClient), whose
 *                               messages come to TernFcmService
 * </pre>
 *
 * A tap opens TernActivity with the notification in its intent, which
 * becomes a click event (Ternnative.notice). An action with foreground
 * does the same; any other action is a broadcast to
 * TernNotificationReceiver, which hands it to the app in the background
 * (TernBackground), with a text action's reply from RemoteInput. The host
 * builds without Play services, Gradle and AndroidX (ADR 0035); only
 * builds with mobile.android.fcm add Firebase's client.
 */
public final class TernNotifications {
    static final String CHANNEL = "tern";
    static final String EXTRA = "land.tern.notification";
    static final String PREFS = "land.tern.notifications";
    /** A text action's RemoteInput key. */
    static final String REPLY = "land.tern.reply";
    /** The broadcast of an action handled in the background. */
    static final String ACTION = "land.tern.host.ACTION";
    private static final int REQ_NOTIFY = 0x7e05;
    private static final String TAG = "tern";

    // UnifiedPush (https://unifiedpush.org/developers/spec/android/).
    static final String UP_REGISTER = "org.unifiedpush.android.distributor.REGISTER";
    static final String UP_UNREGISTER = "org.unifiedpush.android.distributor.UNREGISTER";
    static final String UP_ACK = "org.unifiedpush.android.distributor.MESSAGE_ACK";
    static final String UP_BYTES = "org.unifiedpush.android.distributor.feature.BYTES_MESSAGE";

    /** The app's context; activity is null when the app runs without its screens (TernBackground). */
    private final Context context;
    private final Activity activity;
    private final Handler main = new Handler(Looper.getMainLooper());
    /** The answers waiting for the permission prompt. */
    private final List<Answer> waitingForPermission = new ArrayList<>();

    /** The host that runs, for the push receiver (null when none does). */
    static TernNotifications running;

    /** An answer to a device request (TernDevice's, which drops answers to a replaced app). */
    interface Answer {
        void answer(JSONObject o);
    }

    TernNotifications(TernHost host) {
        this(host.activity, host.activity);
    }

    TernNotifications(Context context, Activity activity) {
        this.context = context;
        this.activity = activity;
    }

    // The permission.

    /** permission is Notification.permission: granted, denied or default. */
    static String permission(Context c) {
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        boolean on = nm != null && nm.areNotificationsEnabled();
        if (Build.VERSION.SDK_INT >= 33) {
            if (c.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) {
                return on ? "granted" : "denied";
            }
            // Android doesn't say whether it asked: the app remembers.
            return prefs(c).getBoolean("asked", false) ? "denied" : "default";
        }
        return on ? "granted" : "denied";
    }

    /** refresh tells Go the permission: at the start and when the app comes back. */
    void refresh() {
        Ternnative.setNotificationPermission(permission(context));
        if (!waitingForExact.isEmpty()) {
            // Back from the exact alarm setting: answer, and make the
            // scheduled ones exact if the user allowed it.
            boolean exact = canExact(context);
            if (exact) reschedule(context);
            List<Answer> waiting = new ArrayList<>(waitingForExact);
            waitingForExact.clear();
            for (Answer a : waiting) a.answer(TernDevice.value(exact));
        }
    }

    private final List<Answer> waitingForExact = new ArrayList<>();

    /**
     * requestExact opens the system's setting for exact alarms (Android 12
     * and later), and answers whether the app may schedule them when the
     * user comes back. Without SCHEDULE_EXACT_ALARM in the manifest
     * (mobile.android.exactAlarms "use" or "none") there is nothing to
     * ask: it answers at once.
     */
    private void requestExact(Answer a) {
        if (canExact(context) || Build.VERSION.SDK_INT < 31 || activity == null || !declares(context, Manifest.permission.SCHEDULE_EXACT_ALARM)) {
            a.answer(TernDevice.value(canExact(context)));
            return;
        }
        waitingForExact.add(a);
        if (waitingForExact.size() > 1) return;
        try {
            activity.startActivity(new Intent(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM, Uri.parse("package:" + context.getPackageName())));
        } catch (Exception e) {
            Log.w(TAG, "exact alarms: " + e.getMessage());
            waitingForExact.clear();
            a.answer(TernDevice.value(false));
        }
    }

    /** canExact reports whether the app may set exact alarms. */
    static boolean canExact(Context c) {
        if (Build.VERSION.SDK_INT < 31) return true;
        AlarmManager am = c.getSystemService(AlarmManager.class);
        return am != null && am.canScheduleExactAlarms();
    }

    private static boolean declares(Context c, String permission) {
        try {
            String[] ps = c.getPackageManager().getPackageInfo(c.getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions;
            if (ps != null) for (String x : ps) if (x.equals(permission)) return true;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return false;
    }

    void start() {
        running = this;
        TernBackground.hostStarted();
        refresh();
        intent(activity.getIntent());
    }

    void stop() {
        if (running == this) running = null;
    }

    /** intent tells the app about the notification an intent (a tap) carries. */
    void intent(Intent i) {
        if (i == null) return;
        String n = i.getStringExtra(EXTRA);
        if (n == null) return;
        i.removeExtra(EXTRA);
        String key = i.getStringExtra("key");
        if (key != null) {
            // An action's tap: Android leaves the notification up.
            context.getSystemService(NotificationManager.class).cancel(key, 1);
        }
        try {
            String reply = reply(i);
            if (reply != null) n = new JSONObject(n).put("reply", reply).toString();
            Ternnative.notice("click", n);
        } catch (Exception e) {
            Log.w(TAG, "notification: " + e.getMessage());
        }
    }

    private void requestPermission(Answer a) {
        String p = permission(context);
        if (!p.equals("default") || Build.VERSION.SDK_INT < 33 || activity == null) {
            a.answer(TernDevice.value(p));
            return;
        }
        if (!declares(context, Manifest.permission.POST_NOTIFICATIONS)) {
            // tern.json's mobile.permissions.notifications is false.
            a.answer(TernDevice.value("denied"));
            return;
        }
        waitingForPermission.add(a);
        if (waitingForPermission.size() == 1) {
            activity.requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, REQ_NOTIFY);
        }
    }

    boolean permissionsResult(int request) {
        if (request != REQ_NOTIFY) return false;
        prefs(context).edit().putBoolean("asked", true).apply();
        refresh();
        String p = permission(context);
        List<Answer> waiting = new ArrayList<>(waitingForPermission);
        waitingForPermission.clear();
        for (Answer a : waiting) a.answer(TernDevice.value(p));
        return true;
    }

    // Requests.

    void handle(String api, JSONObject a, Answer answer) {
        switch (api) {
            case "notify.request":
                requestPermission(answer);
                break;
            case "notify.show":
                show(a, answer);
                break;
            case "notify.close": {
                String tag = a.optString("tag");
                int localId = a.optInt("id");
                NotificationManager nm = context.getSystemService(NotificationManager.class);
                nm.cancel(tag.isEmpty() ? "tern.id." + localId : "tern.tag." + tag, 1);
                break;
            }
            case "notify.done":
                TernBackground.finish(a.optInt("wait"));
                break;
            case "notify.pending":
                answer.answer(TernDevice.value(pending(context)));
                break;
            case "notify.exact":
                answer.answer(TernDevice.value(canExact(context)));
                break;
            case "notify.requestExact":
                requestExact(answer);
                break;
            case "notify.badge":
                setBadge(context, a.optInt("count"));
                answer.answer(TernDevice.value(JSONObject.NULL));
                break;
            case "notify.cancel":
                cancel(context, a.optString("tag"));
                answer.answer(TernDevice.value(JSONObject.NULL));
                break;
            case "push.subscribe":
                subscribe(a.optString("applicationServerKey"), answer);
                break;
            case "push.get":
                answer.answer(TernDevice.value(subscription(context)));
                break;
            case "push.unsubscribe":
                answer.answer(TernDevice.value(unsubscribe(context)));
                break;
            default:
                answer.answer(TernDevice.error("NotSupportedError", api + " is not supported"));
        }
    }

    private void show(JSONObject a, Answer answer) {
        if (!permission(context).equals("granted")) {
            answer.answer(TernDevice.error("NotAllowedError", "Notifications are not allowed"));
            return;
        }
        String tag = a.optString("tag");
        JSONObject tern = new JSONObject();
        JSONObject n = new JSONObject();
        try {
            tern.put("id", a.optInt("id"));
            tern.put("tag", tag);
            if (!a.optString("url").isEmpty()) tern.put("url", a.optString("url"));
            if (!a.optString("data").isEmpty()) tern.put("dataJSON", a.optString("data"));
            n.put("title", a.optString("title"));
            n.put("body", a.optString("body"));
            n.put("tern", tern.toString());
            n.put("silent", a.optBoolean("silent"));
            JSONArray actions = a.optJSONArray("actions");
            if (actions != null && actions.length() > 0) n.put("actions", actions);
            if (!a.optString("image").isEmpty()) n.put("image", a.optString("image"));
            if (!a.optString("icon").isEmpty()) n.put("icon", a.optString("icon"));
        } catch (JSONException ignored) {
        }
        if (a.has("at") && a.optDouble("at") > System.currentTimeMillis() + 1000) {
            schedule(context, (long) a.optDouble("at"), tag, n);
            answer.answer(TernDevice.value(JSONObject.NULL));
        } else {
            String key = tag.isEmpty() ? "tern.id." + a.optInt("id") : "tern.tag." + tag;
            post(context, key, n, () -> answer.answer(TernDevice.value(JSONObject.NULL)));
        }
    }

    // Posting, from the app or a receiver.

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    static void channel(Context c) {
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        if (nm == null || nm.getNotificationChannel(CHANNEL) != null) return;
        NotificationChannel ch = new NotificationChannel(CHANNEL, label(c), NotificationManager.IMPORTANCE_HIGH);
        nm.createNotificationChannel(ch);
    }

    private static String label(Context c) {
        ApplicationInfo ai = c.getApplicationInfo();
        CharSequence l = c.getPackageManager().getApplicationLabel(ai);
        return l == null ? "Notifications" : l.toString();
    }

    static final Handler mainThread = new Handler(Looper.getMainLooper());

    /**
     * setBadge keeps the app badge's count (navigator.setAppBadge, a push's
     * badge). Android has no badge of its own: launchers show a dot while
     * the app has notifications, and those that show a count take it from
     * the notifications' number, which post sets to this. A flag (-1) is
     * no number: the dot.
     */
    static void setBadge(Context c, int count) {
        prefs(c).edit().putInt("badge", Math.max(0, count)).apply();
    }

    /**
     * post shows a notification under key (a tag replaces the one before),
     * once its image and icon are downloaded (on another thread; done runs
     * on the main thread after). n is {title, body, tern, silent, actions,
     * image, icon}: tern is the JSON the tap gives back ({id, tag, url,
     * dataJSON}), actions the buttons ({action, title, type, placeholder,
     * foreground}), image and icon URLs (a path is the app's server's).
     */
    static void post(Context c, String key, JSONObject n, Runnable done) {
        String image = n.optString("image"), icon = n.optString("icon");
        if (image.isEmpty() && icon.isEmpty()) {
            post(c, key, n, null, null);
            if (done != null) done.run();
            return;
        }
        new Thread(() -> {
            Bitmap big = bitmap(image, 1440), large = bitmap(icon, 256);
            mainThread.post(() -> {
                post(c, key, n, big, large);
                if (done != null) done.run();
            });
        }, "tern-notification-image").start();
    }

    /** The largest image downloaded for a notification: 10 MB. */
    private static final int IMAGE_LIMIT = 10 << 20;

    /**
     * bitmap downloads and decodes an image, scaled down to at most max
     * pixels on its longer side; null if anything fails.
     */
    static Bitmap bitmap(String url, int max) {
        if (url.isEmpty()) return null;
        try {
            byte[] b = imageBytes(url);
            if (b == null) return null;
            BitmapFactory.Options o = new BitmapFactory.Options();
            o.inJustDecodeBounds = true;
            BitmapFactory.decodeByteArray(b, 0, b.length, o);
            int sample = 1;
            while (Math.max(o.outWidth, o.outHeight) / (sample * 2) >= max) sample *= 2;
            o = new BitmapFactory.Options();
            o.inSampleSize = sample;
            return BitmapFactory.decodeByteArray(b, 0, b.length, o);
        } catch (Exception | OutOfMemoryError e) {
            Log.w(TAG, "notification image " + url + ": " + e.getMessage());
            return null;
        }
    }

    private static byte[] imageBytes(String url) throws Exception {
        if (url.startsWith("data:")) {
            int comma = url.indexOf(',');
            if (comma < 0) return null;
            String meta = url.substring(0, comma), payload = url.substring(comma + 1);
            if (meta.endsWith(";base64")) return Base64.decode(payload, Base64.DEFAULT);
            return URLDecoder.decode(payload, "UTF-8").getBytes("UTF-8");
        }
        URI u = new URI(url);
        if (!u.isAbsolute()) {
            String server = Ternnative.server();
            if (server == null || server.isEmpty()) return null;
            u = new URI(server).resolve(u);
        }
        String abs = TernHost.emulatorLocal(u.toString());
        HttpURLConnection h = (HttpURLConnection) new URL(abs).openConnection();
        h.setConnectTimeout(10000);
        h.setReadTimeout(15000);
        try {
            if (h.getResponseCode() / 100 != 2) return null;
            try (InputStream in = h.getInputStream()) {
                ByteArrayOutputStream out = new ByteArrayOutputStream();
                byte[] buf = new byte[16384];
                for (int r; (r = in.read(buf)) > 0; ) {
                    out.write(buf, 0, r);
                    if (out.size() > IMAGE_LIMIT) return null;
                }
                return out.toByteArray();
            }
        } finally {
            h.disconnect();
        }
    }

    private static void post(Context c, String key, JSONObject n, Bitmap big, Bitmap large) {
        channel(c);
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        String title = n.optString("title"), body = n.optString("body");
        JSONObject click = new JSONObject();
        try {
            click.put("title", title);
            click.put("body", body);
            JSONObject info = new JSONObject();
            info.put("tern", new JSONObject(n.optString("tern", "{}")));
            click.put("userInfo", info);
        } catch (JSONException ignored) {
        }
        PendingIntent pi = PendingIntent.getActivity(c, key.hashCode(), open(c, click),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        int icon = c.getApplicationInfo().icon;
        Notification.Builder b = new Notification.Builder(c, CHANNEL)
                .setSmallIcon(icon != 0 ? icon : android.R.drawable.ic_dialog_info)
                .setContentTitle(title)
                .setContentText(body)
                .setContentIntent(pi)
                .setAutoCancel(true)
                .setOnlyAlertOnce(n.optBoolean("silent"));
        int badge = prefs(c).getInt("badge", 0);
        if (badge > 0) b.setNumber(badge);
        if (big != null) {
            // Collapsed: the picture as the large icon (unless there is one);
            // expanded: the picture, and the body as its summary.
            b.setStyle(new Notification.BigPictureStyle().bigPicture(big).setSummaryText(body)
                    .bigLargeIcon(large != null ? Icon.createWithBitmap(large) : null));
            b.setLargeIcon(large != null ? large : big);
        } else {
            b.setStyle(new Notification.BigTextStyle().bigText(body));
            if (large != null) b.setLargeIcon(large);
        }
        JSONArray actions = n.optJSONArray("actions");
        for (int i = 0; actions != null && i < actions.length() && i < 3; i++) {
            JSONObject a = actions.optJSONObject(i);
            if (a != null) b.addAction(action(c, key, click, a, icon));
        }
        try {
            nm.notify(key, 1, b.build());
        } catch (SecurityException e) {
            Log.w(TAG, "notification: " + e.getMessage());
        }
    }

    /** open is the intent that opens the app with a click (EXTRA). */
    private static Intent open(Context c, JSONObject click) {
        return new Intent(c, TernActivity.class)
                .setFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP)
                .putExtra(EXTRA, click.toString());
    }

    /**
     * action is a notification's button: with foreground, it opens the app
     * as a tap does; else a broadcast to TernNotificationReceiver, which
     * runs the app's listeners in the background. A text action has a
     * RemoteInput, whose PendingIntent must be mutable to get the text.
     */
    private static Notification.Action action(Context c, String key, JSONObject click, JSONObject a, int icon) {
        String id = a.optString("action");
        boolean text = a.optString("type").equals("text");
        JSONObject ck;
        try {
            ck = new JSONObject(click.toString());
            ck.put("action", id);
        } catch (JSONException e) {
            ck = click;
        }
        int req = (key + "#" + id).hashCode();
        int flags = PendingIntent.FLAG_UPDATE_CURRENT | (text ? PendingIntent.FLAG_MUTABLE : PendingIntent.FLAG_IMMUTABLE);
        PendingIntent pi;
        if (a.optBoolean("foreground")) {
            pi = PendingIntent.getActivity(c, req, open(c, ck).putExtra("key", key), flags);
        } else {
            Intent i = new Intent(c, TernNotificationReceiver.class).setAction(ACTION)
                    .putExtra(EXTRA, ck.toString()).putExtra("key", key);
            pi = PendingIntent.getBroadcast(c, req, i, flags);
        }
        Notification.Action.Builder ab = new Notification.Action.Builder(
                Icon.createWithResource(c, icon != 0 ? icon : android.R.drawable.ic_dialog_info), a.optString("title"), pi);
        if (text) {
            String label = a.optString("placeholder");
            ab.addRemoteInput(new RemoteInput.Builder(REPLY).setLabel(label.isEmpty() ? a.optString("title") : label).build());
            ab.setSemanticAction(Notification.Action.SEMANTIC_ACTION_REPLY);
        }
        return ab.build();
    }

    /** reply is the text a text action's RemoteInput got, or null. */
    static String reply(Intent i) {
        Bundle r = RemoteInput.getResultsFromIntent(i);
        if (r == null) return null;
        CharSequence t = r.getCharSequence(REPLY);
        return t == null ? "" : t.toString();
    }

    // Scheduled notifications: an alarm each, and a list in the
    // preferences for notifications.scheduled and cancel.

    static void schedule(Context c, long at, String tag, JSONObject n) {
        if (tag.isEmpty()) tag = "tern-" + UUID.randomUUID();
        cancel(c, tag);
        try {
            n.put("at", at);
            n.put("tag", tag);
        } catch (JSONException ignored) {
        }
        JSONArray list = scheduledList(c);
        list.put(n);
        prefs(c).edit().putString("scheduled", list.toString()).apply();
        setAlarm(c, at, tag);
    }

    /**
     * setAlarm sets the alarm that shows tag at: exact where the app may
     * (SCHEDULE_EXACT_ALARM granted, or USE_EXACT_ALARM), else inexact,
     * which Android may delay, by minutes in Doze.
     */
    private static void setAlarm(Context c, long at, String tag) {
        AlarmManager am = c.getSystemService(AlarmManager.class);
        try {
            if (canExact(c)) {
                am.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, alarm(c, tag));
                return;
            }
        } catch (SecurityException e) {
            // Revoked between the check and the call.
        }
        am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, alarm(c, tag));
    }

    /**
     * reschedule sets the alarms of the scheduled notifications again:
     * after a reboot, which clears alarms, after an update, and when the
     * app may now set exact ones. Those whose time passed meanwhile show
     * now. done runs once they are shown.
     */
    static void reschedule(Context c) {
        reschedule(c, () -> {});
    }

    static void reschedule(Context c, Runnable done) {
        JSONArray list = scheduledList(c), keep = new JSONArray();
        List<JSONObject> missed = new ArrayList<>();
        long now = System.currentTimeMillis();
        for (int i = 0; i < list.length(); i++) {
            JSONObject n = list.optJSONObject(i);
            if (n == null) continue;
            long at = n.optLong("at");
            if (at <= now + 1000) {
                missed.add(n);
            } else {
                keep.put(n);
                setAlarm(c, at, n.optString("tag"));
            }
        }
        prefs(c).edit().putString("scheduled", keep.toString()).apply();
        if (missed.isEmpty()) {
            done.run();
            return;
        }
        int[] left = {missed.size()};
        for (JSONObject n : missed) {
            String tag = n.optString("tag");
            post(c, tag.startsWith("tern-") ? tag : "tern.tag." + tag, n, () -> {
                if (--left[0] == 0) done.run();
            });
        }
    }

    private static PendingIntent alarm(Context c, String tag) {
        Intent i = new Intent(c, TernNotificationReceiver.class).setAction("land.tern.host.SHOW").putExtra("tag", tag);
        return PendingIntent.getBroadcast(c, tag.hashCode(), i, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    static JSONArray scheduledList(Context c) {
        try {
            return new JSONArray(prefs(c).getString("scheduled", "[]"));
        } catch (JSONException e) {
            return new JSONArray();
        }
    }

    static JSONArray pending(Context c) {
        JSONArray out = new JSONArray();
        JSONArray list = scheduledList(c);
        for (int i = 0; i < list.length(); i++) {
            JSONObject n = list.optJSONObject(i);
            if (n == null) continue;
            JSONObject p = new JSONObject();
            try {
                String tag = n.optString("tag");
                p.put("tag", tag.startsWith("tern-") ? "" : tag);
                p.put("title", n.optString("title"));
                p.put("body", n.optString("body"));
                p.put("at", n.optLong("at"));
            } catch (JSONException ignored) {
            }
            out.put(p);
        }
        return out;
    }

    /** cancel cancels the scheduled notification with tag, or all of them. */
    static void cancel(Context c, String tag) {
        JSONArray list = scheduledList(c), keep = new JSONArray();
        AlarmManager am = c.getSystemService(AlarmManager.class);
        for (int i = 0; i < list.length(); i++) {
            JSONObject n = list.optJSONObject(i);
            if (n == null) continue;
            if (tag.isEmpty() || n.optString("tag").equals(tag)) am.cancel(alarm(c, n.optString("tag")));
            else keep.put(n);
        }
        prefs(c).edit().putString("scheduled", keep.toString()).apply();
    }

    /**
     * fire shows the scheduled notification with tag (the alarm went off);
     * done runs once it is posted.
     */
    static void fire(Context c, String tag, Runnable done) {
        JSONArray list = scheduledList(c), keep = new JSONArray();
        JSONObject found = null;
        for (int i = 0; i < list.length(); i++) {
            JSONObject n = list.optJSONObject(i);
            if (n == null) continue;
            if (n.optString("tag").equals(tag)) found = n;
            else keep.put(n);
        }
        prefs(c).edit().putString("scheduled", keep.toString()).apply();
        if (found == null) {
            done.run();
            return;
        }
        post(c, tag.startsWith("tern-") ? tag : "tern.tag." + tag, found, done);
    }

    // Push through UnifiedPush, or FCM.

    /** The app's data directory, where Go keeps the Web Push keys. */
    static String dataDir(Context c) {
        return new File(c.getFilesDir(), "tern").getPath();
    }

    private Answer subscribing;
    private Runnable subscribeTimeout;

    static boolean pushEnabled(Context c) {
        try {
            Bundle md = c.getPackageManager().getApplicationInfo(c.getPackageName(), PackageManager.GET_META_DATA).metaData;
            return md != null && md.getBoolean("TernPush", false);
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    /** distributors are the apps that deliver UnifiedPush messages (ntfy, …). */
    static List<String> distributors(Context c) {
        List<String> out = new ArrayList<>();
        for (ResolveInfo r : c.getPackageManager().queryBroadcastReceivers(new Intent(UP_REGISTER), 0)) {
            String pkg = r.activityInfo.packageName;
            if (!pkg.equals(c.getPackageName()) && !out.contains(pkg)) out.add(pkg);
        }
        return out;
    }

    /** FCM's endpoint for a registration token, which package push sends to. */
    static final String FCM_ENDPOINT = "https://fcm.googleapis.com/v1/projects/%s/messages:send#%s";

    /**
     * subscription is the stored subscription's JSON, or JSONObject.NULL:
     * FCM's when the app subscribed through FCM, else UnifiedPush's.
     */
    static Object subscription(Context c) {
        SharedPreferences p = prefs(c);
        String token = p.getString("fcm.token", null);
        if (token != null) {
            JSONObject s = new JSONObject();
            try {
                s.put("endpoint", String.format(FCM_ENDPOINT, p.getString("fcm.project", ""), token));
                s.put("expirationTime", JSONObject.NULL);
                s.put("keys", new JSONObject());
            } catch (JSONException e) {
                return JSONObject.NULL;
            }
            return s;
        }
        return upSubscription(c);
    }

    /** upSubscription is UnifiedPush's subscription, or JSONObject.NULL. */
    static Object upSubscription(Context c) {
        SharedPreferences p = prefs(c);
        String endpoint = p.getString("up.endpoint", null);
        if (endpoint == null) return JSONObject.NULL;
        JSONObject s = new JSONObject();
        try {
            s.put("endpoint", endpoint);
            s.put("expirationTime", JSONObject.NULL);
            s.put("keys", new JSONObject(Ternnative.pushKeys(dataDir(c))));
            String key = p.getString("up.key", "");
            if (!key.isEmpty()) s.put("applicationServerKey", key);
        } catch (Exception e) {
            return JSONObject.NULL;
        }
        return s;
    }

    private static PendingIntent identity(Context c) {
        // Tells the distributor which app registers (UnifiedPush AND_3).
        return PendingIntent.getBroadcast(c, 0, new Intent("org.unifiedpush.dummy_app"), PendingIntent.FLAG_IMMUTABLE);
    }

    private void subscribe(String key, Answer answer) {
        if (!pushEnabled(context)) {
            answer.answer(TernDevice.error("NotSupportedError", "Push is off: set mobile.push in tern.json"));
            return;
        }
        SharedPreferences p = prefs(context);
        // FCM where Google Play services is (mobile.android.fcm), else
        // UnifiedPush.
        TernFcmClient fcm = TernFcmClient.get(context);
        String noFCM = fcm == null ? null : fcm.unavailable(context);
        if (fcm != null && noFCM == null) {
            subscribeFCM(fcm, answer);
            return;
        }
        Object have = upSubscription(context);
        if (have != JSONObject.NULL && p.getString("up.key", "").equals(key)) {
            answer.answer(TernDevice.value(have));
            return;
        }
        List<String> ds = distributors(context);
        String saved = p.getString("up.distributor", "");
        String d = ds.contains(saved) ? saved : ds.isEmpty() ? null : ds.get(0);
        if (d == null) {
            answer.answer(TernDevice.error("NotSupportedError", fcm != null
                    ? "FCM can't be used (" + noFCM + "), and no UnifiedPush distributor is installed (such as ntfy): Android push needs one of them"
                    : "No UnifiedPush distributor is installed (such as ntfy): Android push needs one"));
            return;
        }
        if (subscribing != null) {
            subscribing.answer(TernDevice.error("AbortError", "Another subscribe came"));
        }
        String token = p.getString("up.token", null);
        if (token == null) token = UUID.randomUUID().toString();
        p.edit().putString("up.token", token).putString("up.distributor", d).putString("up.key", key).apply();
        try {
            Ternnative.pushKeys(dataDir(context)); // made now, sent with the endpoint
        } catch (Exception e) {
            answer.answer(TernDevice.error("AbortError", "push keys: " + e.getMessage()));
            return;
        }
        subscribing = answer;
        Intent reg = new Intent(UP_REGISTER).setPackage(d)
                .putExtra("token", token)
                .putExtra("application", context.getPackageName())
                .putExtra("features", new String[] {UP_BYTES})
                .putExtra("pi", identity(context));
        if (!key.isEmpty()) reg.putExtra("vapid", key);
        context.sendBroadcast(reg);
        subscribeTimeout = () -> endpointFailed("The distributor didn't answer");
        main.postDelayed(subscribeTimeout, 30_000);
    }

    /**
     * subscribeFCM gets FCM's registration token. A UnifiedPush
     * subscription from before ends: the app has one subscription.
     */
    private void subscribeFCM(TernFcmClient fcm, Answer answer) {
        if (subscribing != null) {
            subscribing.answer(TernDevice.error("AbortError", "Another subscribe came"));
        }
        subscribing = answer;
        subscribeTimeout = () -> endpointFailed("FCM didn't give a token within 30 seconds: is the phone online?");
        main.postDelayed(subscribeTimeout, 30_000);
        fcm.token(context, (token, error) -> main.post(() -> {
            if (subscribing != answer) return;
            if (token == null || token.isEmpty()) {
                endpointFailed("FCM gave no token (" + error + "): check that the phone is online and that mobile.android.fcm's "
                        + "Firebase values (projectId, appId, apiKey, senderId, or google-services.json) are the Firebase project's");
                return;
            }
            if (prefs(context).getString("up.endpoint", null) != null) unsubscribeUP(context);
            String project = fcm.project(context);
            prefs(context).edit().putString("fcm.token", token).putString("fcm.project", project).apply();
            endpoint(subscription(context));
        }));
    }

    /** endpoint completes a subscribe (TernPushReceiver's NEW_ENDPOINT). */
    void endpoint(Object subscription) {
        if (subscribing == null) return;
        main.removeCallbacks(subscribeTimeout);
        Answer a = subscribing;
        subscribing = null;
        a.answer(TernDevice.value(subscription));
    }

    void endpointFailed(String reason) {
        if (subscribing == null) return;
        main.removeCallbacks(subscribeTimeout);
        Answer a = subscribing;
        subscribing = null;
        a.answer(TernDevice.error("AbortError", reason));
    }

    static boolean unsubscribe(Context c) {
        SharedPreferences p = prefs(c);
        boolean had = p.getString("fcm.token", null) != null;
        if (had) {
            TernFcmClient fcm = TernFcmClient.get(c);
            if (fcm != null) fcm.delete(c);
            p.edit().remove("fcm.token").remove("fcm.project").apply();
        }
        return unsubscribeUP(c) || had;
    }

    /** unsubscribeUP ends the UnifiedPush subscription. */
    static boolean unsubscribeUP(Context c) {
        SharedPreferences p = prefs(c);
        String token = p.getString("up.token", null);
        String d = p.getString("up.distributor", null);
        boolean had = p.getString("up.endpoint", null) != null;
        if (token != null && d != null) {
            c.sendBroadcast(new Intent(UP_UNREGISTER).setPackage(d).putExtra("token", token).putExtra("pi", identity(c)));
        }
        p.edit().remove("up.endpoint").remove("up.token").remove("up.key").apply();
        try {
            Ternnative.deletePushKeys(dataDir(c));
        } catch (Exception ignored) {
        }
        return had;
    }
}
