package land.tern.host;

import android.animation.ValueAnimator;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Outline;
import android.graphics.drawable.ColorDrawable;
import android.graphics.drawable.Drawable;
import android.os.Build;
import android.view.HapticFeedbackConstants;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewOutlineProvider;
import android.view.ViewParent;
import android.widget.ScrollView;

import java.util.ArrayList;
import java.util.List;

/**
 * Reorder mode (mobile/reorder.go, docs/native/gestures.md#reordering).
 * A row of a list in reorder mode (Spec.rr) gets a drag handle at its
 * trailing edge. Tern's rows are boxes, not a RecyclerView's items, so
 * the drag is drawn here in ItemTouchHelper's manner: the handle lifts
 * the row at a touch (raised, with a haptic), the row follows the finger,
 * the rows it passes slide aside (a tick each time the row would land
 * somewhere else), the list scrolls near its edges, and the drop sends
 * the move to Go, which has the app move the row. Spec.mv are the row's
 * TalkBack actions (A11y). While a row has its handle, touches on the
 * rest of it do nothing but scroll: Go gives it no tap, swipe actions or
 * menu.
 */
final class Reorder {
    private Reorder() {}

    /** The handle's width, its touch area, in dp. */
    static final int GRIP_DP = 48;

    /** Material's drag handle: two lines. */
    static final String HANDLE = "M20 9H4v2h16V9zM4 15h16v-2H4v2z";

    /** Grip draws a row's drag handle. */
    static final class Grip extends View {
        final Drawable icon;

        Grip(Context c, int color, float d) {
            super(c);
            icon = new Icons.Glyph(HANDLE, 24 * d, color);
            setWillNotDraw(false);
            setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        }

        @Override
        protected void onDraw(Canvas c) {
            int s = Math.min(icon.getIntrinsicWidth(), Math.min(getWidth(), getHeight()));
            int l = (getWidth() - s) / 2, t = (getHeight() - s) / 2;
            icon.setBounds(l, t, l + s, t + s);
            icon.draw(c);
        }
    }

    /** Row is the hook of a row in reorder mode. */
    static final class Row implements AbsLayout.Hook {
        final TernScreen screen;
        final AbsLayout row;
        final Grip grip;
        final float d;
        /** The TalkBack moves: "move label" lines. */
        String moves = "";
        private Drag drag;

        Row(TernScreen screen, AbsLayout row) {
            this.screen = screen;
            this.row = row;
            d = row.getResources().getDisplayMetrics().density;
            grip = new Grip(row.getContext(), screen.host.dark() ? 0x99ffffff : 0x8a000000, d);
            row.add(grip, row.getChildCount());
            place();
            if (ValueAnimator.areAnimatorsEnabled()) {
                grip.setAlpha(0);
                grip.animate().alpha(1).setDuration(200).start();
            }
        }

        /** place puts the handle at the row's trailing edge, the row's height. */
        void place() {
            Frames.Frame f = Frames.frame(row);
            int w = Math.min(Math.round(GRIP_DP * d), f.w);
            boolean rtl = row.getLayoutDirection() == View.LAYOUT_DIRECTION_RTL;
            Frames.setPx(grip, rtl ? 0 : f.w - w, 0, w, f.h);
            if (row.indexOfChild(grip) != row.getChildCount() - 1) {
                row.remove(grip);
                row.add(grip, row.getChildCount());
            }
        }

        void remove() {
            if (drag != null) drag.end(true);
            drag = null;
            if (grip.getParent() == row) row.remove(grip);
        }

        private boolean onGrip(float x) {
            return x >= grip.getLeft() && x < grip.getRight();
        }

        @Override
        public boolean touch(AbsLayout v, MotionEvent ev) {
            switch (ev.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    // The rest of the row takes the touch from its content:
                    // a scroll still scrolls (the scroll view intercepts it).
                    if (onGrip(ev.getX())) {
                        row.getParent().requestDisallowInterceptTouchEvent(true);
                        screen.closeSwipes(null);
                        if (screen.reorderDrag != null) screen.reorderDrag.end(true);
                        drag = screen.reorderDrag = new Drag(screen, row, ev.getRawY());
                    }
                    return true;
                case MotionEvent.ACTION_MOVE:
                    if (drag != null) drag.move(ev.getRawY());
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    if (drag != null) {
                        drag.end(ev.getActionMasked() == MotionEvent.ACTION_CANCEL);
                        if (screen.reorderDrag == drag) screen.reorderDrag = null;
                        drag = null;
                    }
                    return true;
                default:
                    return true;
            }
        }
    }

    /** rows returns the rows of list: its children with a handle. */
    static List<AbsLayout> rows(AbsLayout list) {
        List<AbsLayout> out = new ArrayList<>();
        for (int i = 0; i < list.getChildCount(); i++) {
            View c = list.getChildAt(i);
            if (c instanceof AbsLayout && ((AbsLayout) c).hook instanceof Row && c.getVisibility() == View.VISIBLE) out.add((AbsLayout) c);
        }
        return out;
    }

    static int top(View v) { return Frames.frame(v).t; }

    static int height(View v) { return Frames.frame(v).h; }

    /**
     * Drag is a row dragged by its handle: it follows the finger, the
     * rows it passes slide aside, and the list scrolls near its edges.
     * The rows are the list's children with a handle, which windowing adds
     * and removes as the list scrolls, so each move looks at them again.
     */
    static final class Drag {
        final TernScreen screen;
        final AbsLayout row, list;
        private final float d;
        private final int top0, h;
        private int step;
        /** Where the finger went down, in the list, and where it is now, on screen. */
        private final float start;
        private float rawY;
        private AbsLayout target;
        private ScrollView scroller;
        private boolean ended;
        private final Drawable background;
        private final ViewOutlineProvider outline;
        private final Runnable tick = this::tick;

        Drag(TernScreen screen, AbsLayout row, float rawY) {
            this.screen = screen;
            this.row = row;
            this.list = (AbsLayout) row.getParent();
            d = row.getResources().getDisplayMetrics().density;
            top0 = top(row);
            h = height(row);
            this.rawY = rawY;
            start = inList(rawY);
            target = row;
            background = row.getBackground();
            outline = row.getOutlineProvider();
            // The gap to the next row, else the one before.
            AbsLayout next = null, prev = null;
            for (AbsLayout r : rows(list)) {
                if (r == row) continue;
                int t = top(r);
                if (t > top0 && (next == null || t < top(next))) next = r;
                if (t < top0 && (prev == null || t > top(prev))) prev = r;
            }
            if (next != null) step = h + Math.max(0, top(next) - (top0 + h));
            else if (prev != null) step = h + Math.max(0, top0 - (top(prev) + height(prev)));
            else step = h;
            for (ViewParent p = list.getParent(); p != null; p = p.getParent()) {
                if (p instanceof ScrollView) {
                    scroller = (ScrollView) p;
                    break;
                }
            }
            lift();
            row.postOnAnimation(tick);
        }

        private float inList(float rawY) {
            int[] at = new int[2];
            list.getLocationOnScreen(at);
            return rawY - at[1];
        }

        private void lift() {
            boolean clear = !(background instanceof Frames.Box) || (((Frames.Box) background).fill >>> 24) < 128;
            if (clear) row.setBackground(new ColorDrawable(screen.host.dark() ? 0xff1f1f1f : 0xffffffff));
            float r = background instanceof Frames.Box ? ((Frames.Box) background).radius : 0;
            row.setOutlineProvider(new ViewOutlineProvider() {
                @Override
                public void getOutline(View v, Outline o) { o.setRoundRect(0, 0, v.getWidth(), v.getHeight(), r); }
            });
            // Elevation hardly shows on a dark page: a hairline edge does.
            if (screen.host.dark()) {
                android.graphics.drawable.GradientDrawable edge = new android.graphics.drawable.GradientDrawable();
                edge.setCornerRadius(r);
                edge.setStroke(Math.max(1, Math.round(d)), 0x33ffffff);
                row.setForeground(edge);
            }
            row.animate().translationZ(8 * d).scaleX(1.02f).scaleY(1.02f).setDuration(ValueAnimator.areAnimatorsEnabled() ? 150 : 0).start();
            row.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS);
        }

        void move(float rawY) {
            this.rawY = rawY;
            update();
        }

        private void update() {
            if (ended || row.getParent() != list) return;
            List<AbsLayout> rows = rows(list);
            if (rows.isEmpty()) return;
            int lo = top0, hi = top0 + h;
            for (AbsLayout r : rows) {
                lo = Math.min(lo, top(r));
                hi = Math.max(hi, top(r) + height(r));
            }
            float dy = Math.max(lo - top0, Math.min(hi - h - top0, inList(rawY) - start));
            row.setTranslationY(dy);
            float mid = top0 + h / 2f + dy;
            AbsLayout below = null, above = null;
            boolean anim = ValueAnimator.areAnimatorsEnabled();
            for (AbsLayout r : rows) {
                if (r == row) continue;
                int t = top(r);
                float s = 0;
                if (t > top0 && mid > t + height(r) / 2f) {
                    s = -step;
                    if (below == null || t > top(below)) below = r;
                } else if (t < top0 && mid < t + height(r) / 2f) {
                    s = step;
                    if (above == null || t < top(above)) above = r;
                }
                if (Math.abs(r.getTranslationY() - s) > 0.5f && (r.getTag(R_SHIFT) == null || (float) r.getTag(R_SHIFT) != s)) {
                    r.setTag(R_SHIFT, s);
                    r.animate().translationY(s).setDuration(anim ? 200 : 0).start();
                }
            }
            AbsLayout t = below != null ? below : above != null ? above : row;
            if (t != target) {
                target = t;
                row.performHapticFeedback(Build.VERSION.SDK_INT >= 34 ? HapticFeedbackConstants.SEGMENT_FREQUENT_TICK : HapticFeedbackConstants.CLOCK_TICK);
            }
        }

        /** tick scrolls the list's scroll view while the finger is near its
         * top or bottom edge, faster nearer the edge. */
        private void tick() {
            if (ended) return;
            row.postOnAnimation(tick);
            if (scroller == null) return;
            int[] at = new int[2];
            scroller.getLocationOnScreen(at);
            float top = at[1] + scroller.getPaddingTop(), bottom = at[1] + scroller.getHeight() - scroller.getPaddingBottom();
            float edge = 56 * d, fastest = 14 * d;
            float v = 0;
            if (rawY < top + edge) v = -fastest * Math.min(1, (top + edge - rawY) / edge);
            else if (rawY > bottom - edge) v = fastest * Math.min(1, (rawY - (bottom - edge)) / edge);
            if (v == 0) return;
            int before = scroller.getScrollY();
            scroller.scrollBy(0, Math.round(v));
            if (scroller.getScrollY() != before) update();
        }

        /** end drops the row where it would land, or puts it back. */
        void end(boolean cancelled) {
            if (ended) return;
            ended = true;
            row.removeCallbacks(tick);
            AbsLayout target = cancelled ? row : this.target;
            float dy = 0;
            if (target != row) {
                int t = top(target);
                dy = t > top0 ? t + height(target) - h - top0 : t - top0;
            }
            boolean anim = ValueAnimator.areAnimatorsEnabled();
            if (target == row) {
                for (AbsLayout r : rows(list)) {
                    r.setTag(R_SHIFT, null);
                    if (r != row) r.animate().translationY(0).setDuration(anim ? 200 : 0).start();
                }
            }
            row.animate().translationY(dy).translationZ(0).scaleX(1).scaleY(1).setDuration(anim ? 200 : 0)
                    .withEndAction(() -> settle(target)).start();
        }

        /** settle has Go move the row, then takes the drag's offsets off:
         * the rows are where the move put them, in the same frame. */
        private void settle(AbsLayout target) {
            List<AbsLayout> rows = rows(list);
            if (!rows.contains(row)) rows.add(row);
            float[] before = new float[rows.size()];
            for (int i = 0; i < rows.size(); i++) {
                AbsLayout r = rows.get(i);
                before[i] = r.getTranslationY();
                r.animate().cancel();
                r.setTag(R_SHIFT, null);
                r.setTranslationY(0);
            }
            row.setBackground(background);
            row.setOutlineProvider(outline);
            row.setForeground(null);
            if (target == row) return;
            int at = top(row);
            row.performHapticFeedback(Build.VERSION.SDK_INT >= 30 ? HapticFeedbackConstants.GESTURE_END : HapticFeedbackConstants.VIRTUAL_KEY_RELEASE);
            screen.host.send(row.node, "reorder", "{\"to\":" + target.node + "}");
            if (top(row) == at) {
                // The app didn't move it: back to its place.
                boolean anim = ValueAnimator.areAnimatorsEnabled();
                for (int i = 0; i < rows.size(); i++) {
                    AbsLayout r = rows.get(i);
                    r.setTranslationY(before[i]);
                    r.animate().translationY(0).setDuration(anim ? 250 : 0).start();
                }
            }
            row.sendAccessibilityEvent(android.view.accessibility.AccessibilityEvent.TYPE_VIEW_FOCUSED);
        }
    }

    /** The tag key of the shift a row is animating to. */
    static final int R_SHIFT = 0x7e0f0101;
}
