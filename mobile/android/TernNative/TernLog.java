package land.tern.host;

import android.util.Log;

/**
 * TernLog sends the app's log to Logcat, tag "tern": console.log,
 * console.warn and console.error from the app's JavaScript, and the
 * errors of its calls into Go with their stack, in every build.
 *
 * <pre>adb logcat -s tern</pre>
 */
public final class TernLog implements ternnative.Logger {
    public static final String TAG = "tern";
    public static final TernLog shared = new TernLog();

    @Override
    public void log(String level, String msg) {
        if (msg == null) msg = "";
        // Logcat cuts entries at about 4 KB: a long stack goes in parts.
        for (int i = 0; i < msg.length(); i += 4000) {
            String part = msg.substring(i, Math.min(msg.length(), i + 4000));
            switch (level == null ? "" : level) {
                case "error": Log.e(TAG, part); break;
                case "warn": Log.w(TAG, part); break;
                case "debug": Log.d(TAG, part); break;
                default: Log.i(TAG, part);
            }
        }
    }
}
