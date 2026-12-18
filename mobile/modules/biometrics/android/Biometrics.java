package land.tern.modules;

import android.Manifest;
import android.app.Activity;
import android.app.KeyguardManager;
import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.hardware.biometrics.BiometricManager;
import android.hardware.biometrics.BiometricPrompt;
import android.os.CancellationSignal;

import org.json.JSONObject;

/**
 * What biometrics and secure storage share on Android: availability, the
 * check before a prompt, and the framework's BiometricPrompt (no AndroidX)
 * with the names package biometrics gives its outcomes. Prompts ask for
 * strong (class 3) biometrics, which a Keystore key can require, or with
 * passcode for the device credential too.
 */
public final class Biometrics {
    private Biometrics() {}

    /** The outcome of a prompt: success, or an error's name and message. */
    public interface Result {
        void success(BiometricPrompt.AuthenticationResult result);

        void error(String name, String message);
    }

    /** authenticators are what a prompt accepts. */
    public static int authenticators(boolean passcode) {
        return BiometricManager.Authenticators.BIOMETRIC_STRONG
                | (passcode ? BiometricManager.Authenticators.DEVICE_CREDENTIAL : 0);
    }

    /** kind is the biometrics the phone has, fingerprint first. */
    static String kind(Context c) {
        PackageManager pm = c.getPackageManager();
        if (pm.hasSystemFeature(PackageManager.FEATURE_FINGERPRINT)) return "fingerprint";
        if (pm.hasSystemFeature(PackageManager.FEATURE_FACE)) return "face";
        if (pm.hasSystemFeature(PackageManager.FEATURE_IRIS)) return "iris";
        return "none";
    }

    static boolean allowed(Context c) {
        return c.checkSelfPermission(Manifest.permission.USE_BIOMETRIC) == PackageManager.PERMISSION_GRANTED;
    }

    static boolean passcode(Context c) {
        KeyguardManager km = (KeyguardManager) c.getSystemService(Context.KEYGUARD_SERVICE);
        return km != null && km.isDeviceSecure();
    }

    /** availability is biometrics.availability's answer. */
    static JSONObject availability(Context c) throws Exception {
        JSONObject o = new JSONObject();
        o.put("kind", kind(c));
        o.put("passcode", passcode(c));
        String reason = null;
        if (!allowed(c)) {
            reason = "notAllowed";
        } else {
            BiometricManager bm = c.getSystemService(BiometricManager.class);
            int r = bm == null ? BiometricManager.BIOMETRIC_ERROR_NO_HARDWARE : bm.canAuthenticate(authenticators(false));
            if (r == BiometricManager.BIOMETRIC_ERROR_NONE_ENROLLED) reason = "notEnrolled";
            else if (r != BiometricManager.BIOMETRIC_SUCCESS) reason = "notSupported";
        }
        o.put("available", reason == null);
        if (reason != null) o.put("reason", reason);
        return o;
    }

    /**
     * check returns the error a prompt would end with now, as {name,
     * message}, or null if it can ask.
     */
    public static String[] check(Context c, boolean passcode) {
        if (!allowed(c)) return new String[] {"NotAllowedError", "the app has no USE_BIOMETRIC permission: tern.json's mobile.permissions.biometrics is false"};
        BiometricManager bm = c.getSystemService(BiometricManager.class);
        int r = bm == null ? BiometricManager.BIOMETRIC_ERROR_NO_HARDWARE : bm.canAuthenticate(authenticators(passcode));
        switch (r) {
            case BiometricManager.BIOMETRIC_SUCCESS:
                return null;
            case BiometricManager.BIOMETRIC_ERROR_NONE_ENROLLED:
                return new String[] {"NotEnrolledError", passcode ? "no fingerprint, face or screen lock is set up" : "no fingerprint or face is set up"};
            default:
                return new String[] {"NotSupportedError", "the phone has no strong biometrics (" + r + ")"};
        }
    }

    /**
     * prompt shows BiometricPrompt, with crypto if not null, on the main
     * thread: title (default: the app's name), reason under it, cancel as
     * the button's label without the passcode (default: the system's).
     */
    public static void prompt(Activity a, JSONObject o, boolean passcode, BiometricPrompt.CryptoObject crypto, Result result) {
        a.runOnUiThread(() -> {
            try {
                String title = o.optString("title", "");
                if (title.isEmpty()) {
                    ApplicationInfo info = a.getApplicationInfo();
                    title = String.valueOf(a.getPackageManager().getApplicationLabel(info));
                }
                BiometricPrompt.Builder b = new BiometricPrompt.Builder(a)
                        .setTitle(title)
                        .setAllowedAuthenticators(authenticators(passcode))
                        .setConfirmationRequired(false);
                String reason = o.optString("reason", "");
                if (!reason.isEmpty()) b.setSubtitle(reason);
                if (!passcode) {
                    String cancel = o.optString("cancel", "");
                    if (cancel.isEmpty()) cancel = a.getString(android.R.string.cancel);
                    b.setNegativeButton(cancel, a.getMainExecutor(), (d, w) -> result.error("AbortError", "The user canceled."));
                }
                BiometricPrompt p = b.build();
                BiometricPrompt.AuthenticationCallback cb = new BiometricPrompt.AuthenticationCallback() {
                    @Override
                    public void onAuthenticationSucceeded(BiometricPrompt.AuthenticationResult r) {
                        result.success(r);
                    }

                    @Override
                    public void onAuthenticationError(int code, CharSequence message) {
                        result.error(name(code), String.valueOf(message));
                    }
                    // onAuthenticationFailed: a finger or face that didn't
                    // match; the prompt stays and lets the user try again.
                };
                CancellationSignal cancel = new CancellationSignal();
                if (crypto != null) p.authenticate(crypto, cancel, a.getMainExecutor(), cb);
                else p.authenticate(cancel, a.getMainExecutor(), cb);
            } catch (SecurityException e) {
                result.error("NotAllowedError", e.toString());
            } catch (Exception e) {
                result.error("OperationError", e.toString());
            }
        });
    }

    /** name names a BiometricPrompt error as package biometrics does. */
    static String name(int code) {
        switch (code) {
            case BiometricPrompt.BIOMETRIC_ERROR_USER_CANCELED:
            case BiometricPrompt.BIOMETRIC_ERROR_CANCELED:
            case BiometricPrompt.BIOMETRIC_ERROR_TIMEOUT:
                return "AbortError";
            case BiometricPrompt.BIOMETRIC_ERROR_LOCKOUT:
            case BiometricPrompt.BIOMETRIC_ERROR_LOCKOUT_PERMANENT:
                return "LockedOutError";
            case BiometricPrompt.BIOMETRIC_ERROR_NO_BIOMETRICS:
            case BiometricPrompt.BIOMETRIC_ERROR_NO_DEVICE_CREDENTIAL:
                return "NotEnrolledError";
            case BiometricPrompt.BIOMETRIC_ERROR_HW_NOT_PRESENT:
            case BiometricPrompt.BIOMETRIC_ERROR_HW_UNAVAILABLE:
            case BiometricPrompt.BIOMETRIC_ERROR_SECURITY_UPDATE_REQUIRED:
                return "NotSupportedError";
            default:
                return "OperationError";
        }
    }
}
