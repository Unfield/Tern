package land.tern.example.fixture;

import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;

import java.io.InputStream;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import land.tern.fixture.FixtureNative;
import land.tern.fixture.util.Extras;
import land.tern.host.TernModule;

/**
 * The fixture module's Android glue (package fixture): FixtureNative is
 * the .aar's (a JNI library), Extras the jar's. It also reads the .aar's
 * string resource, asset and manifest entry.
 */
public final class FixtureModule extends TernModule {
    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if (!method.equals("probe")) {
            super.call(method, args, reply);
            return;
        }
        JSONObject o = new JSONObject();
        try {
            o.put("sum", FixtureNative.sum(args.optInt(0), args.optInt(1)));
            o.put("version", FixtureNative.version());
            o.put("extras", "res".equals(FixtureNative.label(activity)) && "asset".equals(asset()) && "aar".equals(flavor())
                    ? Extras.join("ok") : Extras.join(FixtureNative.label(activity), asset(), flavor()));
        } catch (JSONException e) {
            reply.fail("OperationError", e.toString());
            return;
        }
        reply.value(o);
    }

    private String asset() {
        try (InputStream in = activity.getAssets().open("ternfixture/hello.txt")) {
            byte[] b = new byte[64];
            int n = in.read(b);
            return n <= 0 ? "" : new String(b, 0, n, "UTF-8");
        } catch (java.io.IOException e) {
            return "no asset";
        }
    }

    private String flavor() {
        try {
            ApplicationInfo ai = activity.getPackageManager().getApplicationInfo(activity.getPackageName(), PackageManager.GET_META_DATA);
            return ai.metaData == null ? "no meta-data" : ai.metaData.getString("land.tern.fixture.flavor", "no meta-data");
        } catch (PackageManager.NameNotFoundException e) {
            return "no app";
        }
    }
}
