package land.tern.host;

import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.CopyOnWriteArrayList;

/**
 * The app's native modules' glue (experimental; ADR 0035, milestone 3). A
 * module's logic is Go (package mobile/module); when it needs the platform,
 * Go calls a method of its glue, a subclass of TernModule in the module's
 * android/ folder, which tern native compiles into the app and names in
 * the manifest (meta-data land.tern.module.NAME: the class). Go's call
 * comes as a device patch ("module", a negative id, {"module", "method",
 * "args"}); "module.listen" tells the glue about listeners.
 */
public final class TernModules {
    private static final String PREFIX = "land.tern.module.";

    private final TernHost host;
    final Handler main = new Handler(Looper.getMainLooper());
    /** Bumped by a reload: answers to the old app's calls are dropped. */
    int generation;
    private final Map<String, String> classes = new HashMap<>();
    private final Map<String, TernModule> made = new HashMap<>();

    TernModules(TernHost host) {
        this.host = host;
        try {
            ApplicationInfo ai = host.activity.getPackageManager()
                    .getApplicationInfo(host.activity.getPackageName(), PackageManager.GET_META_DATA);
            Bundle md = ai.metaData;
            if (md != null) {
                for (String k : md.keySet()) {
                    if (k.startsWith(PREFIX)) classes.put(k.substring(PREFIX.length()), md.getString(k));
                }
            }
        } catch (PackageManager.NameNotFoundException ignored) {
        }
    }

    /**
     * A glue's claim on the links that open the app: an auth session's
     * callback is its answer, not a page to open. claim runs on the main
     * thread and returns true for a link it takes.
     */
    public interface LinkClaim {
        boolean claim(String url);
    }

    private static final CopyOnWriteArrayList<LinkClaim> claims = new CopyOnWriteArrayList<>();

    /** Adds a claim on the links that open the app; unclaimLinks removes it. */
    public static void claimLinks(LinkClaim c) {
        if (!claims.contains(c)) claims.add(c);
    }

    public static void unclaimLinks(LinkClaim c) {
        claims.remove(c);
    }

    /** Whether a glue took url (TernActivity then doesn't route it). */
    static boolean claimed(String url) {
        for (LinkClaim c : claims) {
            if (c.claim(url)) return true;
        }
        return false;
    }

    /** The glue of module name, made on first use; null if it has none. */
    public TernModule module(String name) {
        TernModule m = made.get(name);
        if (m != null) return m;
        String cls = classes.get(name);
        if (cls == null) return null;
        try {
            Object o = Class.forName(cls).getDeclaredConstructor().newInstance();
            if (!(o instanceof TernModule)) {
                host.log.log("native module " + name + ": " + cls + " doesn't extend TernModule");
                return null;
            }
            m = (TernModule) o;
        } catch (ReflectiveOperationException e) {
            host.log.log("native module " + name + ": " + e);
            return null;
        }
        m.name = name;
        m.host = host;
        m.activity = host.activity;
        made.put(name, m);
        return m;
    }

    /** handle does what a module patch asks. */
    void handle(long id, String api, String arg) {
        JSONObject o;
        try {
            o = new JSONObject(arg);
        } catch (Exception e) {
            o = new JSONObject();
        }
        String name = o.optString("module");
        if (api.equals("module.listen")) {
            TernModule m = module(name);
            if (m != null) m.listen(o.optString("event"), o.optBoolean("on"));
            return;
        }
        String method = o.optString("method");
        if (host.verbose) host.log.log("module " + name + "." + method + " #" + id);
        TernModule.Reply reply = new TernModule.Reply(id, generation, this);
        TernModule m = module(name);
        if (m == null) {
            reply.fail("NotSupportedError", "native module " + name + " has no Android glue");
            return;
        }
        JSONArray args = o.optJSONArray("args");
        try {
            m.call(method, args == null ? new JSONArray() : args, reply);
        } catch (RuntimeException e) {
            reply.fail("Error", name + "." + method + ": " + e);
        }
    }

    /** reset ends the calls and listeners of an app a reload replaced. */
    void reset() {
        generation++;
        for (TernModule m : made.values()) m.reset();
    }

    void stop() {
        for (TernModule m : made.values()) m.stop();
    }

    static String json(Object value) {
        if (value == null || value == JSONObject.NULL) return "null";
        if (value instanceof JSONObject || value instanceof JSONArray) return value.toString();
        if (value instanceof String) return JSONObject.quote((String) value);
        if (value instanceof Boolean) return value.toString();
        if (value instanceof Number) {
            try {
                return JSONObject.numberToString((Number) value);
            } catch (Exception e) {
                return "null"; // NaN, infinity
            }
        }
        return JSONObject.quote(value.toString());
    }
}
