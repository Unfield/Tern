package land.tern.modules;

import org.json.JSONArray;
import org.json.JSONObject;

import land.tern.host.TernModule;

/**
 * Biometrics' Android glue (package biometrics): the framework's
 * BiometricPrompt, through Biometrics, which secure storage shares. Go
 * checks the options and keeps the error names to its list; this asks.
 */
public final class BiometricsModule extends TernModule {
    @Override
    public void call(String method, JSONArray args, Reply reply) {
        try {
            switch (method) {
                case "availability":
                    reply.value(Biometrics.availability(activity));
                    break;
                case "authenticate": {
                    JSONObject o = args.optJSONObject(0);
                    if (o == null) o = new JSONObject();
                    boolean passcode = o.optBoolean("passcode", false);
                    String[] fail = Biometrics.check(activity, passcode);
                    if (fail != null) {
                        reply.fail(fail[0], fail[1]);
                        break;
                    }
                    Biometrics.prompt(activity, o, passcode, null, new Biometrics.Result() {
                        @Override
                        public void success(android.hardware.biometrics.BiometricPrompt.AuthenticationResult r) {
                            reply.value(null);
                        }

                        @Override
                        public void error(String name, String message) {
                            reply.fail(name, message);
                        }
                    });
                    break;
                }
                default:
                    super.call(method, args, reply);
            }
        } catch (Exception e) {
            reply.fail("OperationError", e.toString());
        }
    }
}
