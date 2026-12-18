package land.tern.host;

import android.content.SharedPreferences;
import android.util.Log;

import com.google.firebase.messaging.FirebaseMessagingService;
import com.google.firebase.messaging.RemoteMessage;

import org.json.JSONException;
import org.json.JSONObject;

import java.util.Map;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

/**
 * Receives FCM's messages and tokens, in builds with
 * mobile.android.fcm. Package push sends Tern's payload as the data field
 * tern, without FCM's notification, so every message comes here, also
 * while the app isn't running: TernPushReceiver.handle shows it and runs
 * the app's push listeners as for a UnifiedPush message. A message with
 * FCM's notification from another sender comes here only while the app
 * is in the foreground (FCM shows it otherwise) and becomes a payload of
 * its title, body, image and data.
 *
 * FCM runs both callbacks on a worker thread and lets the app's process
 * end soon after they return, so they wait for the listeners.
 */
public final class TernFcmService extends FirebaseMessagingService {
    /** How long the listeners may take: FCM gives a message about 20 seconds. */
    private static final long LIMIT = 18_000;

    @Override
    public void onMessageReceived(RemoteMessage m) {
        JSONObject p = payload(m);
        if (p == null) return;
        CountDownLatch done = new CountDownLatch(1);
        TernPushReceiver.handle(getApplicationContext(), p, m.getMessageId(), LIMIT, done::countDown);
        await(done);
    }

    /** payload is the message's Tern payload: the data field tern, else one made of FCM's fields. */
    static JSONObject payload(RemoteMessage m) {
        Map<String, String> data = m.getData();
        String tern = data.get("tern");
        try {
            if (tern != null) return new JSONObject(tern);
            JSONObject p = new JSONObject();
            RemoteMessage.Notification n = m.getNotification();
            if (n != null) {
                if (n.getTitle() != null) p.put("title", n.getTitle());
                if (n.getBody() != null) p.put("body", n.getBody());
                if (n.getTag() != null) p.put("tag", n.getTag());
                if (n.getImageUrl() != null) p.put("image", n.getImageUrl().toString());
            }
            if (!data.isEmpty()) p.put("data", new JSONObject(data));
            return p;
        } catch (JSONException e) {
            Log.w("tern", "fcm message: " + e.getMessage());
            return null;
        }
    }

    /**
     * onNewToken keeps a new token of a subscribed app, and tells the app
     * (pushsubscriptionchange), starting it without its screens if it
     * doesn't run, so that it can tell its server.
     */
    @Override
    public void onNewToken(String token) {
        SharedPreferences prefs = TernNotifications.prefs(this);
        String had = prefs.getString("fcm.token", null);
        if (had == null || had.equals(token)) return; // not subscribed, or no change
        Object old = TernNotifications.subscription(this);
        prefs.edit().putString("fcm.token", token).apply();
        Object now = TernNotifications.subscription(this);
        CountDownLatch done = new CountDownLatch(1);
        try {
            JSONObject b = new JSONObject();
            b.put("oldSubscription", old);
            b.put("newSubscription", now);
            TernBackground.deliver(getApplicationContext(), "pushsubscriptionchange", b, LIMIT, done::countDown);
        } catch (JSONException e) {
            return;
        }
        await(done);
    }

    private static void await(CountDownLatch done) {
        try {
            done.await(LIMIT + 1_000, TimeUnit.MILLISECONDS);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }
}
