package land.tern.host;

import android.content.Context;

import com.google.android.gms.common.ConnectionResult;
import com.google.android.gms.common.GoogleApiAvailabilityLight;
import com.google.firebase.FirebaseApp;
import com.google.firebase.messaging.FirebaseMessaging;

/**
 * Firebase Cloud Messaging's client side (experimental), in builds with
 * mobile.android.fcm: tern native compiles this folder with Firebase's
 * libraries, which it downloads once (internal/nativeapp/firebase.go).
 * FirebaseInitProvider sets Firebase up from the resources the build
 * writes (google_app_id, gcm_defaultSenderId, google_api_key,
 * project_id). FCM's auto-init is off until the app subscribes, so the
 * app makes no token and contacts no Firebase service before.
 */
public final class TernFcm implements TernFcmClient {
    /**
     * unavailable checks that Google Play services is installed, enabled
     * and genuine. Its version isn't checked: the libraries ask for the
     * newest, but FCM works with older ones, and Play services updates
     * itself.
     */
    @Override
    public String unavailable(Context c) {
        GoogleApiAvailabilityLight a = GoogleApiAvailabilityLight.getInstance();
        int r = a.isGooglePlayServicesAvailable(c, 0);
        if (r == ConnectionResult.SUCCESS) return null;
        return "Google Play services: " + a.getErrorString(r);
    }

    @Override
    public void token(Context c, Token answer) {
        FirebaseMessaging m;
        try {
            m = FirebaseMessaging.getInstance();
        } catch (RuntimeException e) {
            // Firebase isn't set up: no FirebaseApp, or its values are wrong.
            answer.done(null, "Firebase isn't set up: " + e.getMessage());
            return;
        }
        m.setAutoInitEnabled(true);
        m.getToken().addOnCompleteListener(t -> {
            if (t.isSuccessful() && t.getResult() != null) {
                answer.done(t.getResult(), null);
                return;
            }
            Exception e = t.getException();
            String why = e == null ? "no token" : e.getMessage();
            for (Throwable cause = e == null ? null : e.getCause(); cause != null; cause = cause.getCause()) {
                why += ": " + cause.getMessage();
            }
            answer.done(null, why);
        });
    }

    @Override
    public void delete(Context c) {
        try {
            FirebaseMessaging m = FirebaseMessaging.getInstance();
            m.setAutoInitEnabled(false);
            m.deleteToken();
        } catch (RuntimeException ignored) {
        }
    }

    @Override
    public String project(Context c) {
        return FirebaseApp.getInstance().getOptions().getProjectId();
    }
}
