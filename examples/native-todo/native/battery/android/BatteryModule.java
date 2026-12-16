package land.tern.example;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.os.BatteryManager;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import land.tern.host.TernModule;

/**
 * The battery module's Android glue (package battery): the sticky
 * ACTION_BATTERY_CHANGED intent, and a receiver for it while the app
 * listens. It reports the level and the status; Go makes the State.
 */
public final class BatteryModule extends TernModule {
    private BroadcastReceiver receiver;

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if (!method.equals("read")) {
            super.call(method, args, reply);
            return;
        }
        // A sticky broadcast: registering without a receiver returns the last one.
        Intent last = activity.registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        reply.value(reading(last));
    }

    @Override
    public void listen(String event, boolean on) {
        if (!event.equals("change")) return;
        if (on && receiver == null) {
            receiver = new BroadcastReceiver() {
                @Override
                public void onReceive(Context context, Intent intent) {
                    emit("change", reading(intent));
                }
            };
            activity.registerReceiver(receiver, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        } else if (!on) {
            reset();
        }
    }

    @Override
    public void reset() {
        if (receiver != null) {
            activity.unregisterReceiver(receiver);
            receiver = null;
        }
    }

    @Override
    public void stop() {
        reset();
    }

    private static JSONObject reading(Intent in) {
        JSONObject o = new JSONObject();
        try {
            int level = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
            int scale = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_SCALE, -1);
            o.put("level", level >= 0 && scale > 0 ? (double) level / scale : -1);
            int s = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_STATUS, -1);
            String status = "unknown";
            if (s == BatteryManager.BATTERY_STATUS_CHARGING) status = "charging";
            else if (s == BatteryManager.BATTERY_STATUS_FULL) status = "full";
            else if (s == BatteryManager.BATTERY_STATUS_DISCHARGING || s == BatteryManager.BATTERY_STATUS_NOT_CHARGING) status = "unplugged";
            o.put("status", status);
        } catch (JSONException ignored) {
        }
        return o;
    }
}
