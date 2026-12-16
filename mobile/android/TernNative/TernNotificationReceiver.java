package land.tern.host;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * Shows a notification the app scheduled (notifications.schedule) when its
 * alarm goes off, whether or not the app runs (TernNotifications).
 */
public final class TernNotificationReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent i) {
        if (!"land.tern.host.SHOW".equals(i.getAction())) return;
        String tag = i.getStringExtra("tag");
        if (tag != null) TernNotifications.fire(c, tag);
    }
}
