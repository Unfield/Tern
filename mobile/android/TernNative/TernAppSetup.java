package land.tern.host;

/**
 * A hook into the app's start: an app's own Java sources
 * (tern.json: mobile.android.sources) may have a class named TernSetup,
 * in no package, that implements it. TernActivity calls it before the host
 * starts: set props, log, onStart.
 */
public interface TernAppSetup {
    void setUp(TernHost host);
}
