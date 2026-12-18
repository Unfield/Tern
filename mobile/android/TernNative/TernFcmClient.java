package land.tern.host;

import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.util.Log;

/**
 * Firebase Cloud Messaging, in builds with mobile.android.fcm (experimental).
 * The host compiles without Firebase; such builds add TernFcm
 * (mobile/android-fcm), which implements this with Firebase's client and
 * which the manifest names with the meta-data TernFcm.
 */
interface TernFcmClient {
    /** The answer to token: the registration token, or why there is none. */
    interface Token {
        void done(String token, String error);
    }

    /**
     * unavailable says why FCM can't be used on this phone (Google Play
     * services, which delivers its messages, is missing or disabled), or
     * returns null when it can.
     */
    String unavailable(Context c);

    /** token gets the registration token (and turns FCM's auto-init on). Any thread. */
    void token(Context c, Token answer);

    /** delete deletes the token (and turns auto-init off). */
    void delete(Context c);

    /** project is the Firebase project's ID, for the endpoint. */
    String project(Context c);

    /** get returns the app's FCM client, or null when the app was built without FCM. */
    static TernFcmClient get(Context c) {
        try {
            Bundle md = c.getPackageManager().getApplicationInfo(c.getPackageName(), PackageManager.GET_META_DATA).metaData;
            String name = md == null ? null : md.getString("TernFcm");
            if (name == null) return null;
            return (TernFcmClient) Class.forName(name).getDeclaredConstructor().newInstance();
        } catch (Exception e) {
            Log.w("tern", "fcm: " + e);
            return null;
        }
    }
}
