package land.tern.host;

import android.app.AlarmManager;
import android.app.NotificationManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.util.Log;

import org.json.JSONObject;

/**
 * Shows a notification the app scheduled (notifications.schedule) when its
 * alarm goes off, whether or not the app runs (TernNotifications); sets
 * the alarms again after a reboot or an update, and when the user allows
 * exact alarms; and hands the app a tap on an action it handles in the
 * background: the app's notificationclick listeners run, without its
 * screens if it wasn't running (TernBackground), and the notification goes
 * away when they are done.
 */
public final class TernNotificationReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent i) {
        String action = i.getAction();
        if ("land.tern.host.SHOW".equals(action)) {
            String tag = i.getStringExtra("tag");
            if (tag == null) return;
            PendingResult pending = goAsync();
            TernNotifications.fire(c.getApplicationContext(), tag, pending::finish);
            return;
        }
        if (Intent.ACTION_BOOT_COMPLETED.equals(action) || Intent.ACTION_MY_PACKAGE_REPLACED.equals(action)
                || AlarmManager.ACTION_SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED.equals(action)) {
            // Alarms are gone after a reboot and an update; exact ones may
            // be set now that the user allowed them.
            PendingResult pending = goAsync();
            TernNotifications.reschedule(c.getApplicationContext(), pending::finish);
            return;
        }
        if (!TernNotifications.ACTION.equals(action)) return;
        String click = i.getStringExtra(TernNotifications.EXTRA);
        String key = i.getStringExtra("key");
        if (click == null) return;
        JSONObject b;
        try {
            b = new JSONObject(click);
            String reply = TernNotifications.reply(i);
            if (reply != null) b.put("reply", reply);
        } catch (Exception e) {
            Log.w("tern", "notification action: " + e.getMessage());
            return;
        }
        Context app = c.getApplicationContext();
        PendingResult pending = goAsync();
        TernBackground.deliver(app, "click", b, () -> {
            if (key != null) app.getSystemService(NotificationManager.class).cancel(key, 1);
            pending.finish();
        });
    }
}
