package land.tern.modules;

import org.json.JSONArray;

import land.tern.host.TernModule;

/**
 * The QR scanner's Android glue (package qrscanner). Android has no QR
 * reader in the platform: a scanner would need Google Play services' code
 * scanner or a decoder library such as ZXing with the camera, in every
 * app. Until then scanQR rejects with NotSupportedError, and Tern UI's
 * QRScanner offers its paste field; an Android app can still open invite
 * links that another device's camera app reads (App Links).
 */
public final class QRScannerModule extends TernModule {
    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if ("availability".equals(method)) {
            try {
                reply.value(new org.json.JSONObject().put("available", false).put("reason", "notSupported"));
            } catch (org.json.JSONException e) {
                reply.fail("OperationError", e.getMessage());
            }
            return;
        }
        if ("scan".equals(method)) {
            reply.fail("NotSupportedError", "scanQR: Android has no QR scanner yet; paste the link instead");
            return;
        }
        super.call(method, args, reply);
    }
}
