package land.tern.host;

import android.os.SystemClock;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.ViewGroup;
import android.widget.EditText;

/**
 * TapAway hears taps while a text field has the keyboard and tells Go
 * where they landed: Go closes the keyboard unless it was a control
 * (mobile/keyboard.go). What is under the finger gets the tap as always.
 */
final class TapAway {
    private final TernHost host;
    private final View root;
    private float x, y;
    private long began;
    private boolean tap;
    private int node;

    /** root holds the views whose touches it sees: a screen, a sheet. */
    TapAway(TernHost host, View root) {
        this.host = host;
        this.root = root;
    }

    /** before sees a touch before the views under it do. */
    void before(MotionEvent ev) {
        switch (ev.getActionMasked()) {
            case MotionEvent.ACTION_DOWN:
                x = ev.getRawX();
                y = ev.getRawY();
                began = SystemClock.uptimeMillis();
                tap = root.findFocus() instanceof EditText;
                if (tap) node = node(root, x, y);
                break;
            case MotionEvent.ACTION_MOVE:
                int slop = ViewConfiguration.get(root.getContext()).getScaledTouchSlop();
                if (Math.hypot(ev.getRawX() - x, ev.getRawY() - y) > slop) tap = false;
                break;
            case MotionEvent.ACTION_POINTER_DOWN:
            case MotionEvent.ACTION_CANCEL:
                tap = false;
                break;
            case MotionEvent.ACTION_UP:
                // A long press is no tap: it opened a menu.
                if (!tap || SystemClock.uptimeMillis() - began >= ViewConfiguration.getLongPressTimeout()) break;
                tap = false;
                // After the tap's own handlers, which may focus a field.
                final long at = began;
                root.postDelayed(() -> {
                    if (host.focusedAt < at && root.findFocus() instanceof EditText) host.send(node, "tern:away", null);
                }, 50);
                break;
            default:
        }
    }

    /** node is the element under the screen point (x, y) that a touch
     * there goes to, 0 for the page itself. */
    private static int node(View v, float x, float y) {
        if (v.getVisibility() != View.VISIBLE) return 0;
        int[] at = new int[2];
        v.getLocationOnScreen(at);
        boolean inside = x >= at[0] && y >= at[1] && x < at[0] + v.getWidth() && y < at[1] + v.getHeight();
        AbsLayout box = v instanceof AbsLayout ? (AbsLayout) v : null;
        // Children of a box that doesn't clip may lie outside it.
        if (!inside && (box == null || box.clip)) return 0;
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = g.getChildCount() - 1; i >= 0; i--) {
                int n = node(g.getChildAt(i), x, y);
                if (n != 0) return n;
            }
        }
        // Text and shapes are drawn for their element, the box around them;
        // pointer-events: none lets a touch through, and so does the
        // overlay over the page, which is no element.
        if (!inside || v instanceof TernLabel || v instanceof TernShape || box != null && box.noHit) return 0;
        return v instanceof TernView ? ((TernView) v).node() : 0;
    }
}
