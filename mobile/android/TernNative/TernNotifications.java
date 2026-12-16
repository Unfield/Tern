package land.tern.host;

import android.Manifest;
import android.app.Activity;
import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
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
 *   push.subscribe, push.get, push.unsubscribe
 *                               UnifiedPush: a distributor app (such as
 *                               ntfy) gives the endpoint, a Web Push
 *                               endpoint; messages come encrypted (RFC
 *                               8291) to TernPushReceiver, and Go
 *                               decrypts them
 * </pre>
 *
 * A tap opens TernActivity with the notification in its intent, which
 * becomes a click event (Ternnative.notice). Android has no Firebase here:
 * the host builds without Play services, Gradle and AndroidX (ADR 0035).
 */
public final class TernNotifications {
    static final String CHANNEL = "tern";
    static final String EXTRA = "land.tern.notification";
    static final String PREFS = "land.tern.notifications";
    private static final int REQ_NOTIFY = 0x7e05;
    private static final String TAG = "tern";

    // UnifiedPush (https://unifiedpush.org/developers/spec/android/).
    static final String UP_REGISTER = "org.unifiedpush.android.distributor.REGISTER";
    static final String UP_UNREGISTER = "org.unifiedpush.android.distributor.UNREGISTER";
    static final String UP_ACK = "org.unifiedpush.android.distributor.MESSAGE_ACK";
    static final String UP_BYTES = "org.unifiedpush.android.distributor.feature.BYTES_MESSAGE";

    private final TernHost host;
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
        this.host = host;
        this.activity = host.activity;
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
        Ternnative.setNotificationPermission(permission(activity));
    }

    void start() {
        running = this;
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
        try {
            Ternnative.notice("click", n);
        } catch (Exception e) {
            Log.w(TAG, "notification: " + e.getMessage());
        }
    }

    private boolean declared() {
        try {
            String[] ps = activity.getPackageManager()
                    .getPackageInfo(activity.getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions;
            if (ps != null) for (String x : ps) if (x.equals(Manifest.permission.POST_NOTIFICATIONS)) return true;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return false;
    }

    private void requestPermission(Answer a) {
        String p = permission(activity);
        if (!p.equals("default") || Build.VERSION.SDK_INT < 33) {
            a.answer(TernDevice.value(p));
            return;
        }
        if (!declared()) {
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
        prefs(activity).edit().putBoolean("asked", true).apply();
        refresh();
        String p = permission(activity);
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
                NotificationManager nm = activity.getSystemService(NotificationManager.class);
                nm.cancel(tag.isEmpty() ? "tern.id." + localId : "tern.tag." + tag, 1);
                break;
            }
            case "notify.pending":
                answer.answer(TernDevice.value(pending(activity)));
                break;
            case "notify.cancel":
                cancel(activity, a.optString("tag"));
                answer.answer(TernDevice.value(JSONObject.NULL));
                break;
            case "push.subscribe":
                subscribe(a.optString("applicationServerKey"), answer);
                break;
            case "push.get":
                answer.answer(TernDevice.value(subscription(activity)));
                break;
            case "push.unsubscribe":
                answer.answer(TernDevice.value(unsubscribe(activity)));
                break;
            default:
                answer.answer(TernDevice.error("NotSupportedError", api + " is not supported"));
        }
    }

    private void show(JSONObject a, Answer answer) {
        if (!permission(activity).equals("granted")) {
            answer.answer(TernDevice.error("NotAllowedError", "Notifications are not allowed"));
            return;
        }
        String tag = a.optString("tag");
        JSONObject tern = new JSONObject();
        try {
            tern.put("id", a.optInt("id"));
            tern.put("tag", tag);
            if (!a.optString("url").isEmpty()) tern.put("url", a.optString("url"));
            if (!a.optString("data").isEmpty()) tern.put("dataJSON", a.optString("data"));
        } catch (JSONException ignored) {
        }
        String title = a.optString("title"), body = a.optString("body");
        boolean silent = a.optBoolean("silent");
        if (a.has("at") && a.optDouble("at") > System.currentTimeMillis() + 1000) {
            schedule(activity, (long) a.optDouble("at"), title, body, tag, tern.toString(), silent);
        } else {
            String key = tag.isEmpty() ? "tern.id." + a.optInt("id") : "tern.tag." + tag;
            post(activity, key, title, body, tern.toString(), silent);
        }
        answer.answer(TernDevice.value(JSONObject.NULL));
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

    /**
     * post shows a notification under key (a tag replaces the one before);
     * tern is the JSON the tap gives back ({id, tag, url, dataJSON}).
     */
    static void post(Context c, String key, String title, String body, String tern, boolean silent) {
        channel(c);
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        JSONObject click = new JSONObject();
        try {
            click.put("title", title);
            click.put("body", body);
            JSONObject info = new JSONObject();
            info.put("tern", new JSONObject(tern));
            click.put("userInfo", info);
        } catch (JSONException ignored) {
        }
        Intent open = new Intent(c, TernActivity.class)
                .setFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP)
                .putExtra(EXTRA, click.toString());
        PendingIntent pi = PendingIntent.getActivity(c, key.hashCode(), open,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        int icon = c.getApplicationInfo().icon;
        Notification.Builder b = new Notification.Builder(c, CHANNEL)
                .setSmallIcon(icon != 0 ? icon : android.R.drawable.ic_dialog_info)
                .setContentTitle(title)
                .setContentText(body)
                .setStyle(new Notification.BigTextStyle().bigText(body))
                .setContentIntent(pi)
                .setAutoCancel(true)
                .setOnlyAlertOnce(silent);
        try {
            nm.notify(key, 1, b.build());
        } catch (SecurityException e) {
            Log.w(TAG, "notification: " + e.getMessage());
        }
    }

    // Scheduled notifications: an alarm each, and a list in the
    // preferences for notifications.scheduled and cancel.

    static void schedule(Context c, long at, String title, String body, String tag, String tern, boolean silent) {
        if (tag.isEmpty()) tag = "tern-" + UUID.randomUUID();
        cancel(c, tag);
        JSONObject n = new JSONObject();
        try {
            n.put("at", at);
            n.put("title", title);
            n.put("body", body);
            n.put("tag", tag);
            n.put("tern", tern);
            n.put("silent", silent);
        } catch (JSONException ignored) {
        }
        JSONArray list = scheduledList(c);
        list.put(n);
        prefs(c).edit().putString("scheduled", list.toString()).apply();
        AlarmManager am = c.getSystemService(AlarmManager.class);
        // Inexact (no SCHEDULE_EXACT_ALARM): Android may delay it a few minutes.
        am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, alarm(c, tag));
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

    /** fire shows the scheduled notification with tag (the alarm went off). */
    static void fire(Context c, String tag) {
        JSONArray list = scheduledList(c), keep = new JSONArray();
        for (int i = 0; i < list.length(); i++) {
            JSONObject n = list.optJSONObject(i);
            if (n == null) continue;
            if (!n.optString("tag").equals(tag)) {
                keep.put(n);
                continue;
            }
            String key = tag.startsWith("tern-") ? tag : "tern.tag." + tag;
            post(c, key, n.optString("title"), n.optString("body"), n.optString("tern"), n.optBoolean("silent"));
        }
        prefs(c).edit().putString("scheduled", keep.toString()).apply();
    }

    // Push through UnifiedPush.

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

    /** subscription is the stored subscription's JSON, or JSONObject.NULL. */
    static Object subscription(Context c) {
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
        if (!pushEnabled(activity)) {
            answer.answer(TernDevice.error("NotSupportedError", "Push is off: set mobile.push in tern.json"));
            return;
        }
        SharedPreferences p = prefs(activity);
        Object have = subscription(activity);
        if (have != JSONObject.NULL && p.getString("up.key", "").equals(key)) {
            answer.answer(TernDevice.value(have));
            return;
        }
        List<String> ds = distributors(activity);
        String saved = p.getString("up.distributor", "");
        String d = ds.contains(saved) ? saved : ds.isEmpty() ? null : ds.get(0);
        if (d == null) {
            answer.answer(TernDevice.error("NotSupportedError",
                    "No UnifiedPush distributor is installed (such as ntfy): Android push needs one"));
            return;
        }
        if (subscribing != null) {
            subscribing.answer(TernDevice.error("AbortError", "Another subscribe came"));
        }
        String token = p.getString("up.token", null);
        if (token == null) token = UUID.randomUUID().toString();
        p.edit().putString("up.token", token).putString("up.distributor", d).putString("up.key", key).apply();
        try {
            Ternnative.pushKeys(dataDir(activity)); // made now, sent with the endpoint
        } catch (Exception e) {
            answer.answer(TernDevice.error("AbortError", "push keys: " + e.getMessage()));
            return;
        }
        subscribing = answer;
        Intent reg = new Intent(UP_REGISTER).setPackage(d)
                .putExtra("token", token)
                .putExtra("application", activity.getPackageName())
                .putExtra("features", new String[] {UP_BYTES})
                .putExtra("pi", identity(activity));
        if (!key.isEmpty()) reg.putExtra("vapid", key);
        activity.sendBroadcast(reg);
        subscribeTimeout = () -> endpointFailed("The distributor didn't answer");
        main.postDelayed(subscribeTimeout, 30_000);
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
