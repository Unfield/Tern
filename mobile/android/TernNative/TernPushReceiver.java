package land.tern.host;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.util.Base64;
import android.util.Log;

import org.json.JSONObject;

import ternnative.Ternnative;

/**
 * UnifiedPush's connector side (experimental; ADR 0035, milestone 4): the
 * distributor app (ntfy, …) sends the app's endpoint and its messages
 * here. A message is Web Push, encrypted for the keys Go keeps (RFC 8291):
 * Go decrypts it, and a payload with a title becomes a notification, with
 * a push event for the app if it runs. Broadcasts with another token than
 * the app's registration are ignored.
 */
public final class TernPushReceiver extends BroadcastReceiver {
    private static final String P = "org.unifiedpush.android.connector.";

    @Override
    public void onReceive(Context c, Intent i) {
        String action = i.getAction();
        if (action == null || !action.startsWith(P)) return;
        SharedPreferences prefs = TernNotifications.prefs(c);
        String token = prefs.getString("up.token", null);
        if (token == null || !token.equals(i.getStringExtra("token"))) return;
        TernNotifications running = TernNotifications.running;
        switch (action.substring(P.length())) {
            case "NEW_ENDPOINT": {
                String endpoint = i.getStringExtra("endpoint");
                if (endpoint == null || !endpoint.startsWith("https://")) return;
                Object old = TernNotifications.subscription(c);
                prefs.edit().putString("up.endpoint", endpoint).apply();
                Object now = TernNotifications.subscription(c);
                if (running != null) running.endpoint(now);
                if (old != JSONObject.NULL && !old.toString().equals(now.toString())) change(old, now);
                break;
            }
            case "REGISTRATION_FAILED":
                if (running != null) running.endpointFailed("The distributor refused: " + i.getStringExtra("reason"));
                break;
            case "UNREGISTERED": {
                Object old = TernNotifications.subscription(c);
                prefs.edit().remove("up.endpoint").apply();
                if (old != JSONObject.NULL) change(old, JSONObject.NULL);
                break;
            }
            case "MESSAGE":
                PendingResult pending = goAsync();
                message(c.getApplicationContext(), i, token, pending::finish);
                break;
        }
    }

    private static void change(Object old, Object now) {
        try {
            JSONObject b = new JSONObject();
            b.put("oldSubscription", old);
            b.put("newSubscription", now);
            Ternnative.notice("pushsubscriptionchange", b.toString());
        } catch (Exception e) {
            Log.w("tern", "push: " + e.getMessage());
        }
    }

    /** message shows a push that has a title and tells a running app; done runs after. */
    private static void message(Context c, Intent i, String token, Runnable done) {
        byte[] bytes = i.getByteArrayExtra("bytesMessage");
        if (bytes == null) {
            done.run();
            return;
        }
        String id = i.getStringExtra("id");
        String distributor = TernNotifications.prefs(c).getString("up.distributor", null);
        if (id != null && distributor != null) {
            c.sendBroadcast(new Intent(TernNotifications.UP_ACK).setPackage(distributor).putExtra("token", token).putExtra("id", id));
        }
        try {
            String json = Ternnative.decryptPush(TernNotifications.dataDir(c), Base64.encodeToString(bytes, Base64.NO_WRAP));
            JSONObject p = new JSONObject(json);
            String title = p.optString("title");
            boolean shown = !title.isEmpty();
            if (p.has("badge")) TernNotifications.setBadge(c, p.optInt("badge"));
            if (TernNotifications.running != null) {
                JSONObject b = new JSONObject();
                b.put("payload", p);
                b.put("shown", shown);
                Ternnative.notice("push", b.toString());
            }
            if (shown) {
                JSONObject tern = new JSONObject();
                tern.put("tag", p.optString("tag"));
                if (!p.optString("url").isEmpty()) tern.put("url", p.optString("url"));
                if (p.has("data")) tern.put("dataJSON", p.get("data").toString());
                String tag = p.optString("tag");
                String key = tag.isEmpty() ? "tern.push." + (id != null ? id : String.valueOf(System.nanoTime())) : "tern.tag." + tag;
                JSONObject n = new JSONObject();
                n.put("title", title);
                n.put("body", p.optString("body"));
                n.put("tern", tern.toString());
                if (p.has("actions")) n.put("actions", p.getJSONArray("actions"));
                if (!p.optString("image").isEmpty()) n.put("image", p.optString("image"));
                if (!p.optString("icon").isEmpty()) n.put("icon", p.optString("icon"));
                TernNotifications.post(c, key, n, done);
            } else {
                done.run();
            }
        } catch (Exception e) {
            Log.w("tern", "push message: " + e.getMessage());
            done.run();
        }
    }
}
