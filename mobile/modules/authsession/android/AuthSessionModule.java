package land.tern.modules;

import android.app.Activity;
import android.app.Application;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.net.Uri;
import android.os.Bundle;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.Locale;

import land.tern.host.TernModule;
import land.tern.host.TernModules;

/**
 * The browser sign-in's Android glue (package authsession): the page opens
 * in a Custom Tab of the default browser (the Custom Tabs extras, set by
 * hand: the host has no AndroidX), or in the browser itself if it has no
 * Custom Tabs. The page's redirect to the callback scheme comes back to the
 * app's activity as a link (the scheme's intent filter), which this glue
 * claims instead of routing it. Coming back to the app without one (the
 * user closed the tab) answers null.
 */
public final class AuthSessionModule extends TernModule implements TernModules.LinkClaim, Application.ActivityLifecycleCallbacks {
    private Reply pending;
    private String scheme;
    private boolean left;

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if (!"open".equals(method)) {
            super.call(method, args, reply);
            return;
        }
        if (pending != null) {
            reply.fail("InvalidStateError", "a sign-in is already open");
            return;
        }
        String url = args.optString(0, "");
        String s = args.optString(1, "");
        JSONObject o = args.optJSONObject(2);
        boolean ephemeral = o != null && o.optBoolean("ephemeral", false);
        PackageManager pm = activity.getPackageManager();

        // The callback must come back to this app: its scheme needs the
        // app's intent filter (tern.json's mobile.scheme or mobile.schemes).
        Intent probe = new Intent(Intent.ACTION_VIEW, Uri.parse(s + "://callback"));
        probe.addCategory(Intent.CATEGORY_BROWSABLE);
        probe.setPackage(activity.getPackageName());
        if (pm.queryIntentActivities(probe, 0).isEmpty()) {
            reply.fail("NotSupportedError", "the app doesn't open " + s + ": links: add \"" + s + "\" to tern.json's mobile.scheme or mobile.schemes");
            return;
        }

        Intent i = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
        i.addCategory(Intent.CATEGORY_BROWSABLE);
        // A Custom Tab: the session extra (no session) makes a browser that
        // has them show the page in a tab over the app.
        Bundle extras = new Bundle();
        extras.putBinder("android.support.customtabs.extra.SESSION", null);
        i.putExtras(extras);
        i.putExtra("androidx.browser.customtabs.extra.SHARE_STATE", 2);
        if (ephemeral) i.putExtra("androidx.browser.customtabs.extra.ENABLE_EPHEMERAL_BROWSING", true);
        // The browser, not this app, even if its App Links cover the page.
        String browser = browser(pm);
        if (browser != null) i.setPackage(browser);
        try {
            activity.startActivity(i);
        } catch (ActivityNotFoundException e) {
            reply.fail("NotSupportedError", "no browser can open the sign-in page");
            return;
        }
        pending = reply;
        scheme = s.toLowerCase(Locale.ROOT);
        left = false;
        TernModules.claimLinks(this);
        activity.getApplication().registerActivityLifecycleCallbacks(this);
    }

    /** The default browser's package; null if the user has none (the system asks). */
    private String browser(PackageManager pm) {
        Intent web = new Intent(Intent.ACTION_VIEW, Uri.parse("https://example.com/"));
        web.addCategory(Intent.CATEGORY_BROWSABLE);
        ResolveInfo r = pm.resolveActivity(web, PackageManager.MATCH_DEFAULT_ONLY);
        if (r == null || r.activityInfo == null) return null;
        String p = r.activityInfo.packageName;
        return "android".equals(p) || activity.getPackageName().equals(p) ? null : p;
    }

    @Override
    public boolean claim(String url) {
        if (pending == null || !url.toLowerCase(Locale.ROOT).startsWith(scheme + ":")) return false;
        finish(url);
        return true;
    }

    private void finish(String url) {
        Reply r = pending;
        pending = null;
        TernModules.unclaimLinks(this);
        activity.getApplication().unregisterActivityLifecycleCallbacks(this);
        if (r != null) r.value(url);
    }

    @Override
    public void onActivityPaused(Activity a) {
        if (a == activity) left = true;
    }

    @Override
    public void onActivityResumed(Activity a) {
        // Back without the callback, which comes before the resume
        // (onNewIntent): the user closed the page.
        if (a == activity && left && pending != null) finish(null);
    }

    @Override
    public void reset() {
        if (pending != null) finish(null);
    }

    @Override
    public void stop() {
        if (pending != null) finish(null);
    }

    @Override
    public void onActivityCreated(Activity a, Bundle b) {}

    @Override
    public void onActivityStarted(Activity a) {}

    @Override
    public void onActivityStopped(Activity a) {}

    @Override
    public void onActivitySaveInstanceState(Activity a, Bundle b) {}

    @Override
    public void onActivityDestroyed(Activity a) {}
}
