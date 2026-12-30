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
    /** One accessibility element (A11y): TalkBack reads the box, not
     * its children. */
    boolean leaf;
    /** The background, made when the view first has one. */
    Frames.Box box;

    /** Gestures beyond a tap (Gestures.Row): it sees every touch first,
     * and takes the rest of a touch from the children once it returns true. */
    interface Hook {
        boolean touch(AbsLayout v, MotionEvent ev);
    }

    Hook hook;
    /** Whether the hook sees this touch (it began on the view), and has taken it. */
    private boolean hookOn, hooked;
    private View target;
    private boolean targetSelf;

    public AbsLayout(Context c) {
        super(c);
        setClipChildren(false);
        setClipToPadding(false);
        setMotionEventSplittingEnabled(false);
        setWillNotDraw(true);
        // A box that takes focus (a dialog focuses itself) draws no grey
        // highlight over itself: the web shows a focus ring only where
        // CSS draws one.
        if (android.os.Build.VERSION.SDK_INT >= 26) setDefaultFocusHighlightEnabled(false);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return kind; }
    @Override public String label() { return label; }
    @Override public boolean checked() { return false; }

    @Override
    public void addChildrenForAccessibility(java.util.ArrayList<View> out) {
        if (!leaf) super.addChildrenForAccessibility(out);
    }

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

    /** move puts a child after below (null: first) without taking it off
     * the screen: a focused field in it keeps focus and the keyboard. */
    void move(View v, View below) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        detachViewFromParent(v);
        attachViewToParent(v, below != null && below.getParent() == this ? indexOfChild(below) + 1 : 0, lp);
        v.invalidate();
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
        // pointer-events: none: touches pass through the box itself; a
        // child with pointer-events: auto still takes them.
        if (getVisibility() != VISIBLE) return false;
        int a = ev.getActionMasked();
        if (a == MotionEvent.ACTION_DOWN) {
            hooked = false;
            hookOn = !noHit && hook != null && ev.getX() >= 0 && ev.getY() >= 0 && ev.getX() < getWidth() && ev.getY() < getHeight();
        }
        if (hookOn && hook != null) {
            boolean had = hooked;
            if (hook.touch(this, ev) || had) {
                if (!had) {
                    hooked = true;
                    cancelTarget(ev);
                }
                if (a == MotionEvent.ACTION_UP || a == MotionEvent.ACTION_CANCEL) hooked = false;
                return true;
            }
        }
        if (a == MotionEvent.ACTION_DOWN) {
            target = null;
            targetSelf = false;
            float x = ev.getX() + getScrollX(), y = ev.getY() + getScrollY();
            for (int i = getChildCount() - 1; i >= 0; i--) {
                View c = getChildAt(i);
                if (c.getVisibility() != VISIBLE) continue;
                float cx = x - c.getLeft() - c.getTranslationX(), cy = y - c.getTop() - c.getTranslationY();
                boolean inside = cx >= 0 && cy >= 0 && cx < c.getWidth() && cy < c.getHeight();
                if (!inside && c instanceof TernCheck) inside = ((TernCheck) c).near(cx, cy);
                if (!inside && !(c instanceof AbsLayout && !((AbsLayout) c).clip)) continue;
                if (forward(c, ev, x, y)) {
                    target = c;
                    return true;
                }
            }
            if (!noHit && isClickable() && ev.getX() >= 0 && ev.getY() >= 0 && ev.getX() < getWidth() && ev.getY() < getHeight()) {
                downX = ev.getX();
                downY = ev.getY();
                targetSelf = onTouchEvent(ev);
                return targetSelf || hookOn;
            }
            // A view with gestures keeps the touch to see it move.
            return hookOn;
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

    /** Where the touch this box took itself went down. */
    float downX = -1, downY = -1;

    /** deepest is the innermost Tern view under (x, y) in this box, the box
     * itself when no child is there: the element a tap on the box is on,
     * which the click goes to and bubbles up from, as in a browser. */
    View deepest(float x, float y) {
        float px = x + getScrollX(), py = y + getScrollY();
        for (int i = getChildCount() - 1; i >= 0; i--) {
            View c = getChildAt(i);
            // Text and shapes are drawn for their element, the box.
            if (c.getVisibility() != VISIBLE || !(c instanceof TernView) || c instanceof TernLabel || c instanceof TernShape) continue;
            if (c instanceof AbsLayout && ((AbsLayout) c).noHit) continue;
            float cx = px - c.getLeft() - c.getTranslationX(), cy = py - c.getTop() - c.getTranslationY();
            if (cx < 0 || cy < 0 || cx >= c.getWidth() || cy >= c.getHeight()) continue;
            if (c instanceof AbsLayout) return ((AbsLayout) c).deepest(cx, cy);
            // A scrolling box: the element under the finger in its content.
            AbsLayout content = c instanceof Scroller ? ((Scroller) c).content() : null;
            if (content != null) {
                View in = content.deepest(cx + c.getScrollX() - content.getLeft(), cy + c.getScrollY() - content.getTop());
                return in == content || !(in instanceof TernView) || ((TernView) in).node() == 0 ? c : in;
            }
            return c;
        }
        return this;
    }

    /** cancelTarget ends the touch for whatever has it: the hook took it. */
    void cancelTarget(MotionEvent ev) {
        MotionEvent e = MotionEvent.obtain(ev);
        e.setAction(MotionEvent.ACTION_CANCEL);
        if (targetSelf) onTouchEvent(e);
        else if (target != null) forward(target, e, ev.getX() + getScrollX(), ev.getY() + getScrollY());
        e.recycle();
        target = null;
        targetSelf = false;
    }

    private static boolean forward(View c, MotionEvent ev, float x, float y) {
        MotionEvent e = MotionEvent.obtain(ev);
        e.offsetLocation(x - ev.getX() - c.getLeft() - c.getTranslationX(), y - ev.getY() - c.getTop() - c.getTranslationY());
        boolean r = c.dispatchTouchEvent(e);
        e.recycle();
        return r;
    }

    @Override
    public boolean onInterceptTouchEvent(MotionEvent ev) { return false; }
}
