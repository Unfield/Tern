package land.tern.host;

import android.content.Context;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;

/**
 * A view whose children sit at the frames Go's layout gave them: boxes,
 * buttons, a screen's page and a scroll view's content. Children are added
 * and placed without a layout pass (Frames), and touches reach children
 * that lie outside the box (position: absolute, such as a dropdown below
 * a field) unless it clips, as on iOS.
 */
public class AbsLayout extends ViewGroup implements TernView {
    String key = "";
    int node;
    String kind = "box";
    String label;
    /** pointer-events: none: touches pass through the view. */
    boolean noHit;
    /** overflow: hidden. */
    boolean clip;
    /** The size the view reports when measured (a page, a scroll's
     * content); -1 takes the parent's. */
    int contentW = -1, contentH = -1;
    /** The background, made when the view first has one. */
    Frames.Box box;

    private View target;
    private boolean targetSelf;

    public AbsLayout(Context c) {
        super(c);
        setClipChildren(false);
        setClipToPadding(false);
        setMotionEventSplittingEnabled(false);
        setWillNotDraw(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return kind; }
    @Override public String label() { return label; }
    @Override public boolean checked() { return false; }

    void setClip(boolean on) {
        clip = on;
        setClipChildren(on);
        setClipToOutline(on);
    }

    @Override
    protected void onMeasure(int ws, int hs) {
        for (int i = 0, n = getChildCount(); i < n; i++) Frames.measure(getChildAt(i));
        int w = contentW >= 0 ? contentW : MeasureSpec.getSize(ws);
        int h = contentH >= 0 ? contentH : MeasureSpec.getSize(hs);
        setMeasuredDimension(w, h);
    }

    @Override
    protected void onLayout(boolean changed, int l, int t, int r, int b) {
        for (int i = 0, n = getChildCount(); i < n; i++) Frames.layout(getChildAt(i));
    }

    /** add puts a child at index without a layout pass, at its frame. */
    void add(View v, int index) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (!(lp instanceof Frames.Frame)) lp = new Frames.Frame();
        addViewInLayout(v, index, lp, true);
        Frames.measure(v);
        Frames.layout(v);
        v.invalidate();
        invalidate();
    }

    /** remove takes a child out without a layout pass. */
    void remove(View v) {
        removeViewInLayout(v);
        invalidate();
    }

    @Override
    protected boolean checkLayoutParams(ViewGroup.LayoutParams p) { return p instanceof Frames.Frame; }

    @Override
    protected ViewGroup.LayoutParams generateDefaultLayoutParams() { return new Frames.Frame(); }

    @Override
    public ViewGroup.LayoutParams generateLayoutParams(android.util.AttributeSet attrs) { return new Frames.Frame(); }

    @Override
    protected ViewGroup.LayoutParams generateLayoutParams(ViewGroup.LayoutParams p) { return new Frames.Frame(); }

    @Override
    public boolean shouldDelayChildPressedState() { return false; }

    // Touches: the topmost child under the finger gets them, also when it
    // lies outside this view, and a box that listens gets the rest.

    @Override
    public boolean dispatchTouchEvent(MotionEvent ev) {
        if (noHit || getVisibility() != VISIBLE) return false;
        int a = ev.getActionMasked();
        if (a == MotionEvent.ACTION_DOWN) {
            target = null;
            targetSelf = false;
            float x = ev.getX() + getScrollX(), y = ev.getY() + getScrollY();
            for (int i = getChildCount() - 1; i >= 0; i--) {
                View c = getChildAt(i);
                if (c.getVisibility() != VISIBLE) continue;
                float cx = x - c.getLeft(), cy = y - c.getTop();
                boolean inside = cx >= 0 && cy >= 0 && cx < c.getWidth() && cy < c.getHeight();
                if (!inside && c instanceof TernCheck) inside = ((TernCheck) c).near(cx, cy);
                if (!inside && !(c instanceof AbsLayout && !((AbsLayout) c).clip)) continue;
                if (forward(c, ev, x, y)) {
                    target = c;
                    return true;
                }
            }
            if (isClickable() && ev.getX() >= 0 && ev.getY() >= 0 && ev.getX() < getWidth() && ev.getY() < getHeight()) {
                targetSelf = onTouchEvent(ev);
                return targetSelf;
            }
            return false;
        }
        boolean handled = false;
        if (targetSelf) {
            handled = onTouchEvent(ev);
        } else if (target != null) {
            handled = forward(target, ev, ev.getX() + getScrollX(), ev.getY() + getScrollY());
        }
        if (a == MotionEvent.ACTION_UP || a == MotionEvent.ACTION_CANCEL) {
            target = null;
            targetSelf = false;
        }
        return handled;
    }

    private static boolean forward(View c, MotionEvent ev, float x, float y) {
        MotionEvent e = MotionEvent.obtain(ev);
        e.offsetLocation(x - ev.getX() - c.getLeft(), y - ev.getY() - c.getTop());
        boolean r = c.dispatchTouchEvent(e);
        e.recycle();
        return r;
    }

    @Override
    public boolean onInterceptTouchEvent(MotionEvent ev) { return false; }
}
