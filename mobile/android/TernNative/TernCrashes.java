package land.tern.host;

import android.content.Context;
import android.content.pm.PackageInfo;
import android.os.Build;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;
import java.util.TimeZone;

import ternnative.Ternnative;

/**
 * Crash reports (docs/native/device-apis.md, Crash reports): an uncaught exception in
 * the Java host, on any thread, leaves a file in files/tern/crashes, which
 * Go turns into a report at the next start (package mobile's crash.go,
 * which also describes the format). Go's own panics are written by the Go
 * runtime. Native crashes outside Go are left to the system's tombstones.
 */
final class TernCrashes {
    private static boolean installed;
    private static String version = "", build = "", os = "", device = "", app = "";

    private TernCrashes() {}

    /** dir is the crash directory: files/tern/crashes. */
    static File dir(Context c) {
        return new File(new File(c.getFilesDir(), "tern"), "crashes");
    }

    /** install sets the handler up, once: as early as the app can. */
    static synchronized void install(Context c) {
        if (installed) return;
        installed = true;
        Context ctx = c.getApplicationContext() != null ? c.getApplicationContext() : c;
        try {
            PackageInfo p = ctx.getPackageManager().getPackageInfo(ctx.getPackageName(), 0);
            version = p.versionName == null ? "" : p.versionName;
            build = String.valueOf(p.getLongVersionCode());
        } catch (Exception ignored) {
        }
        CharSequence label = ctx.getApplicationInfo().loadLabel(ctx.getPackageManager());
        app = label == null ? "" : label.toString();
        os = "Android " + Build.VERSION.RELEASE + " (API " + Build.VERSION.SDK_INT + ")";
        device = (Build.MANUFACTURER + " " + Build.MODEL).trim();
        File dir = dir(ctx);
        //noinspection ResultOfMethodCallIgnored
        dir.mkdirs();
        Thread.UncaughtExceptionHandler previous = Thread.getDefaultUncaughtExceptionHandler();
        Thread.setDefaultUncaughtExceptionHandler((thread, e) -> {
            try {
                write(dir, thread, e);
            } catch (Throwable ignored) {
                // A crash report must never stop the crash.
            }
            if (previous != null) previous.uncaughtException(thread, e);
            else {
                android.os.Process.killProcess(android.os.Process.myPid());
                System.exit(10);
            }
        });
    }

    /** start hands Go the app's version and the phone's system, and Go
     * turns earlier runs' crash files into reports. After setDataDir. */
    static void start(Context c) {
        install(c);
        try {
            Ternnative.crashReports(version, build, os, device);
        } catch (Exception e) {
            Log.w("tern", "crash reports: " + e.getMessage());
        }
    }

    private static void write(File dir, Thread thread, Throwable e) throws Exception {
        SimpleDateFormat f = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US);
        f.setTimeZone(TimeZone.getTimeZone("UTC"));
        String message = (e.getClass().getName() + (e.getMessage() != null ? ": " + e.getMessage() : "")).replace('\n', ' ');
        StringBuilder b = new StringBuilder();
        b.append("tern-crash 1\nkind: java\n");
        b.append("time: ").append(f.format(new Date())).append('\n');
        b.append("app: ").append(app).append('\n');
        b.append("version: ").append(version).append('\n');
        b.append("build: ").append(build).append('\n');
        b.append("os: ").append(os).append('\n');
        b.append("device: ").append(device).append('\n');
        b.append("message: ").append(message).append("\n\n");
        b.append("thread: ").append(thread.getName()).append('\n');
        b.append(Log.getStackTraceString(e));
        try (FileOutputStream out = new FileOutputStream(new File(dir, "java-" + System.currentTimeMillis() + ".crash"))) {
            out.write(b.toString().getBytes(StandardCharsets.UTF_8));
        }
    }
}
