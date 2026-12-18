package land.tern.host;

import android.app.Activity;
import android.content.res.Configuration;
import android.graphics.Color;
import android.os.Bundle;
import android.util.Log;

/**
 * The app around Tern Native's Android host (experimental): one activity
 * that shows a TernHost. tern native build and tern native dev compile it
 * into every app, so an app needs no Java of its own. An app that wants to
 * set the host up adds Java sources (tern.json: mobile.android.sources)
 * with a class TernSetup, in no package, that implements TernAppSetup.
 */
public class TernActivity extends Activity {
    private TernHost host;

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        // First: a crash from here on leaves a report (TernCrashes).
        TernCrashes.install(this);
        // Edge to edge: the host lays its bars out under the system's.
        getWindow().getDecorView();
        getWindow().setDecorFitsSystemWindows(false);
        getWindow().setStatusBarColor(Color.TRANSPARENT);
        getWindow().setNavigationBarColor(Color.TRANSPARENT);
        getWindow().setNavigationBarContrastEnforced(false);
        host = new TernHost(this);
        try {
            Class<?> c = Class.forName("TernSetup");
            Object setup = c.getDeclaredConstructor().newInstance();
            if (setup instanceof TernAppSetup) ((TernAppSetup) setup).setUp(host);
        } catch (ClassNotFoundException ignored) {
            // No setup: the app as it is.
        } catch (ReflectiveOperationException e) {
            Log.w("tern", "TernSetup: " + e);
        }
        setContentView(host.root());
        // A link that launched the app (mobile.scheme, mobile.links): the
        // app opens it once it has started.
        link(getIntent());
    }

    /** link gives the app the deep link an intent carries, once. */
    private void link(android.content.Intent i) {
        if (i == null || !android.content.Intent.ACTION_VIEW.equals(i.getAction()) || i.getData() == null) return;
        String url = i.getData().toString();
        i.setData(null);
        if (TernModules.claimed(url)) return;
        try {
            ternnative.Ternnative.openURL(url);
        } catch (Exception e) {
            Log.w("tern", "link " + url + ": " + e.getMessage());
        }
    }

    @Override
    public void onConfigurationChanged(Configuration c) {
        super.onConfigurationChanged(c);
        host.phoneDark((c.uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES);
        host.preferences();
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onBackPressed() {
        // Before Android 13; from 13 on the host registers a callback.
        if (!host.back()) super.onBackPressed();
    }

    @Override
    protected void onActivityResult(int request, int result, android.content.Intent data) {
        super.onActivityResult(request, result, data);
        host.device.activityResult(request, result, data);
    }

    @Override
    public void onRequestPermissionsResult(int request, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(request, permissions, results);
        host.device.permissionsResult(request, permissions, results);
    }

    @Override
    protected void onResume() {
        super.onResume();
        // Animation scale and contrast change without a configuration
        // change: look again when the app comes back.
        host.preferences();
        host.device.resumed();
        host.notifications.refresh();
    }

    @Override
    public void onTrimMemory(int level) {
        super.onTrimMemory(level);
        // In the background, or the system runs low on memory: give back
        // what isn't in use.
        if (level >= TRIM_MEMORY_UI_HIDDEN || level == TRIM_MEMORY_RUNNING_LOW || level == TRIM_MEMORY_RUNNING_CRITICAL) host.trimMemory();
    }

    @Override
    protected void onNewIntent(android.content.Intent intent) {
        super.onNewIntent(intent);
        // A tap on a notification, or a link, while the app runs.
        host.notifications.intent(intent);
        link(intent);
    }

    @Override
    protected void onDestroy() {
        host.notifications.stop();
        host.device.stop();
        host.modules.stop();
        super.onDestroy();
    }

    /** The host this activity shows. */
    public TernHost host() { return host; }
}
