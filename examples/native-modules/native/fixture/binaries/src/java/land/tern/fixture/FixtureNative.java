package land.tern.fixture;

import android.content.Context;

/** The fixture's Java API: its native library (JNI) and its resources. */
public final class FixtureNative {
    static {
        System.loadLibrary("ternfixture");
    }

    private FixtureNative() {}

    public static native int sum(int a, int b);

    public static native String version();

    /** The library's own string resource, through its R class. */
    public static String label(Context c) {
        return c.getString(R.string.ternfixture_label);
    }
}
