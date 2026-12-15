package land.tern.host;

/**
 * What the host's views have in common: the Go key and node, and what an
 * app's own code (measurements, smoke tests) reads of them.
 */
public interface TernView {
    /** The view's key in Go ("e12", or a run's). */
    String key();

    /** The element's node, 0 for views that aren't elements. */
    int node();

    /** The view's kind, as mobile.View names it (box, button, input...). */
    String kind();

    /** The accessibility label, a text's text or a field's placeholder. */
    String label();

    /** Whether a checkbox or switch is on. */
    boolean checked();
}
