package land.tern.host;

import android.app.Activity;
import android.os.Handler;
import android.os.Looper;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import ternnative.Ternnative;

/**
 * A native module's Java glue (experimental; ADR 0035, milestone 3).
 * Subclass it with a public constructor without arguments, override call
 * (and listen, reset if it watches something), and name the class in the
 * module's Go manifest (module.Android.Class). Go calls a method of it when
 * the module needs the platform; call answers through the Reply, once,
 * from any thread. See TernModules.
 */
public abstract class TernModule {
    /** The module's name, as JavaScript knows it. */
    protected String name = "";
    /** The host and its activity. */
    protected TernHost host;
    protected Activity activity;
    private final Handler main = new Handler(Looper.getMainLooper());

    /**
     * Runs method with args (JSON: String, Number, Boolean, JSONObject,
     * JSONArray, JSONObject.NULL) and answers through reply. It runs on the
     * main thread; slow work goes to another thread, and the reply follows.
     */
    public void call(String method, JSONArray args, Reply reply) {
        reply.fail("NotSupportedError", name + "." + method + " is not supported on Android");
    }

    /** The app started (on) or stopped listening to event: the first listener came, or the last went. */
    public void listen(String event, boolean on) {}

    /** The app was replaced (tern native dev reloaded it): stop what the old one listened to. */
    public void reset() {}

    /** The app's activity is going away. */
    public void stop() {}

    /**
     * Sends event with value (a JSON value: String, Number, Boolean,
     * JSONObject, JSONArray, or null) to the module's Go handler or the
     * app's listeners. Any thread.
     */
    protected void emit(String event, Object value) {
        String json = TernModules.json(value);
        String n = name;
        main.post(() -> Ternnative.emit(n, event, json));
    }

    /** The answer to one call of a module's glue. */
    public static final class Reply {
        private final long id;
        private final int generation;
        private final TernModules modules;
        private boolean done;

        Reply(long id, int generation, TernModules modules) {
            this.id = id;
            this.generation = generation;
            this.modules = modules;
        }

        /** Answers with value: a JSON value, or null. */
        public void value(Object value) {
            JSONObject o = new JSONObject();
            try {
                o.put("value", value == null ? JSONObject.NULL : value);
            } catch (JSONException ignored) {
            }
            send(o);
        }

        /** Answers with an error: name is a DOMException's, such as NotAllowedError. */
        public void fail(String errorName, String message) {
            JSONObject o = new JSONObject();
            try {
                o.put("error", errorName);
                o.put("message", message == null ? "" : message);
            } catch (JSONException ignored) {
            }
            send(o);
        }

        private void send(JSONObject o) {
            synchronized (this) {
                if (done) return;
                done = true;
            }
            String json = o.toString();
            modules.main.post(() -> {
                if (modules.generation == generation) Ternnative.answer(id, json);
            });
        }
    }
}
