package land.tern.host;

import android.app.Activity;
import android.credentials.CreateCredentialException;
import android.credentials.CreateCredentialRequest;
import android.credentials.CreateCredentialResponse;
import android.credentials.CredentialManager;
import android.credentials.CredentialOption;
import android.credentials.GetCredentialException;
import android.credentials.GetCredentialRequest;
import android.credentials.GetCredentialResponse;
import android.os.Bundle;
import android.os.CancellationSignal;
import android.os.OutcomeReceiver;

import org.json.JSONException;
import org.json.JSONObject;

import java.util.function.BiConsumer;

/**
 * Passkeys for navigator.credentials (webapis.ts), with the platform's
 * Credential Manager (Android 14, API 34, and later; the host doesn't
 * bundle androidx.credentials, which older versions would need). A
 * passkey.create or passkey.get device request carries WebAuthn's options
 * as JSON, which Credential Manager takes as they are, in the bundles
 * androidx.credentials writes (the keys below are its); the answer is the
 * credential's JSON as the passkey provider wrote it.
 *
 * The relying party's domain must list the app with the get_login_creds
 * relation in its assetlinks.json (kit serves it for tern.json's
 * mobile.links); clientDataJSON's origin is then
 * android:apk-key-hash:..., which the accounts package accepts for the
 * app's certificates.
 */
final class TernPasskeys {
    private static final String TYPE = "androidx.credentials.TYPE_PUBLIC_KEY_CREDENTIAL";
    private static final String SUBTYPE = "androidx.credentials.BUNDLE_KEY_SUBTYPE";
    private static final String REQUEST_JSON = "androidx.credentials.BUNDLE_KEY_REQUEST_JSON";
    private static final String CLIENT_DATA_HASH = "androidx.credentials.BUNDLE_KEY_CLIENT_DATA_HASH";
    private static final String PREFER_IMMEDIATE = "androidx.credentials.BUNDLE_KEY_PREFER_IMMEDIATELY_AVAILABLE_CREDENTIALS";
    private static final String CREATE_SUBTYPE = "androidx.credentials.BUNDLE_VALUE_SUBTYPE_CREATE_PUBLIC_KEY_CREDENTIAL_REQUEST";
    private static final String GET_SUBTYPE = "androidx.credentials.BUNDLE_VALUE_SUBTYPE_GET_PUBLIC_KEY_CREDENTIAL_OPTION";
    private static final String DISPLAY_INFO = "androidx.credentials.BUNDLE_KEY_REQUEST_DISPLAY_INFO";
    private static final String USER_ID = "androidx.credentials.BUNDLE_KEY_USER_ID";
    private static final String USER_DISPLAY_NAME = "androidx.credentials.BUNDLE_KEY_USER_DISPLAY_NAME";
    private static final String REGISTRATION_JSON = "androidx.credentials.BUNDLE_KEY_REGISTRATION_RESPONSE_JSON";
    private static final String AUTHENTICATION_JSON = "androidx.credentials.BUNDLE_KEY_AUTHENTICATION_RESPONSE_JSON";

    private final Activity activity;
    private final BiConsumer<Integer, JSONObject> answer;
    private CancellationSignal pending;

    TernPasskeys(Activity activity, BiConsumer<Integer, JSONObject> answer) {
        this.activity = activity;
        this.answer = answer;
    }

    /** supported: Credential Manager is there (Android 14 and later). */
    static boolean supported() {
        return android.os.Build.VERSION.SDK_INT >= 34;
    }

    void reset() {
        if (pending != null) pending.cancel();
        pending = null;
    }

    void handle(int id, String api, JSONObject o) {
        if (!supported()) {
            answer.accept(id, TernDevice.error("NotSupportedError", "Passkeys need Android 14"));
            return;
        }
        if (pending != null) {
            answer.accept(id, TernDevice.error("InvalidStateError", "A passkey request is already in progress"));
            return;
        }
        CredentialManager cm = activity.getSystemService(CredentialManager.class);
        if (cm == null) {
            answer.accept(id, TernDevice.error("NotSupportedError", "No Credential Manager"));
            return;
        }
        CancellationSignal cancel = new CancellationSignal();
        pending = cancel;
        String json = o.toString();
        if (api.equals("passkey.create")) {
            Bundle data = createBundle(o, json);
            CreateCredentialRequest req = new CreateCredentialRequest.Builder(TYPE, data, data)
                    .setAlwaysSendAppInfoToProvider(true)
                    .build();
            cm.createCredential(activity, req, cancel, activity.getMainExecutor(),
                    new OutcomeReceiver<CreateCredentialResponse, CreateCredentialException>() {
                        @Override
                        public void onResult(CreateCredentialResponse r) {
                            done(cancel, id, r.getData().getString(REGISTRATION_JSON));
                        }

                        @Override
                        public void onError(CreateCredentialException e) {
                            failed(cancel, id, e.getType(), e.getMessage());
                        }
                    });
        } else {
            Bundle data = new Bundle();
            data.putString(SUBTYPE, GET_SUBTYPE);
            data.putString(REQUEST_JSON, json);
            data.putByteArray(CLIENT_DATA_HASH, null);
            data.putBoolean(PREFER_IMMEDIATE, false);
            CredentialOption option = new CredentialOption.Builder(TYPE, data, data).build();
            GetCredentialRequest req = new GetCredentialRequest.Builder(new Bundle())
                    .addCredentialOption(option)
                    .setAlwaysSendAppInfoToProvider(true)
                    .build();
            cm.getCredential(activity, req, cancel, activity.getMainExecutor(),
                    new OutcomeReceiver<GetCredentialResponse, GetCredentialException>() {
                        @Override
                        public void onResult(GetCredentialResponse r) {
                            done(cancel, id, r.getCredential().getData().getString(AUTHENTICATION_JSON));
                        }

                        @Override
                        public void onError(GetCredentialException e) {
                            failed(cancel, id, e.getType(), e.getMessage());
                        }
                    });
        }
    }

    /** createBundle is androidx.credentials' CreatePublicKeyCredentialRequest, as a bundle. */
    static Bundle createBundle(JSONObject o, String json) {
        Bundle b = new Bundle();
        b.putString(SUBTYPE, CREATE_SUBTYPE);
        b.putString(REQUEST_JSON, json);
        b.putByteArray(CLIENT_DATA_HASH, null);
        b.putBoolean(PREFER_IMMEDIATE, false);
        JSONObject user = o.optJSONObject("user");
        String name = user == null ? "" : user.optString("name");
        String display = user == null ? "" : user.optString("displayName");
        Bundle info = new Bundle();
        info.putCharSequence(USER_ID, name.isEmpty() ? display : name);
        if (!display.isEmpty()) info.putCharSequence(USER_DISPLAY_NAME, display);
        b.putBundle(DISPLAY_INFO, info);
        return b;
    }

    private void done(CancellationSignal c, int id, String json) {
        if (pending != c) return;
        pending = null;
        if (json == null) {
            answer.accept(id, TernDevice.error("UnknownError", "The passkey provider answered without a credential"));
            return;
        }
        try {
            answer.accept(id, TernDevice.value(new JSONObject(json)));
        } catch (JSONException e) {
            answer.accept(id, TernDevice.error("UnknownError", "The passkey provider's answer isn't JSON"));
        }
    }

    private void failed(CancellationSignal c, int id, String type, String message) {
        if (pending != c) return;
        pending = null;
        answer.accept(id, TernDevice.error(errorName(type), message == null ? type : message));
    }

    /** errorName is the DOMException a browser rejects with for a Credential Manager error type. */
    static String errorName(String type) {
        if (type == null) return "UnknownError";
        if (type.endsWith("TYPE_USER_CANCELED") || type.endsWith("TYPE_NO_CREDENTIAL") || type.endsWith("TYPE_NO_CREATE_OPTIONS")
                || type.endsWith("TYPE_INTERRUPTED")) return "NotAllowedError";
        // androidx's DOM exceptions: ...DOM_EXCEPTION/androidx.credentials.TYPE_<NAME>_ERROR.
        if (type.contains("INVALID_STATE")) return "InvalidStateError";
        if (type.contains("SECURITY")) return "SecurityError";
        if (type.contains("NOT_ALLOWED")) return "NotAllowedError";
        if (type.contains("NOT_SUPPORTED")) return "NotSupportedError";
        if (type.contains("ABORT")) return "AbortError";
        return "UnknownError";
    }
}
