package land.tern.fixture.util;

/** The fixture's plain jar: Java only. */
public final class Extras {
    private Extras() {}

    public static String join(String... parts) {
        return String.join("+", parts);
    }
}
