package land.tern.host;

import android.animation.ValueAnimator;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Outline;
import android.graphics.Paint;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.os.Build;
import android.os.SystemClock;
import android.text.SpannableString;
import android.text.Spanned;
import android.text.style.ForegroundColorSpan;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.HapticFeedbackConstants;
import android.view.MenuItem;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.ViewGroup;
import android.view.ViewOutlineProvider;
import android.view.animation.DecelerateInterpolator;
import android.widget.ScrollView;
import android.widget.TextView;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Gestures beyond a tap (experimental; see docs/native/gestures.md and
 * mobile/gestures.go). Android has no swipe actions or pull to refresh
 * outside AndroidX, which Tern's host does without, so they are drawn
 * here in the platform's manner:
 *
 * <ul>
 *   <li>swipe actions on a row (Spec.sw): a horizontal drag reveals them
 *       behind it; a full swipe performs the first, with the platform's
 *       gesture threshold haptic;</li>
 *   <li>a context menu (Spec.cm): a long press shows the platform's
 *       floating context menu at the finger, after LONG_PRESS feedback,
 *       and fires contextmenu when the app listens (Spec.lp);</li>
 *   <li>pull to refresh (Spec.rf, the page patch's n): a circular
 *       indicator, as Material's, fires refresh; the refreshed patch ends
 *       it;</li>
 *   <li>a drag (Spec.pan): pointerdown, pointermove, pointerup and
 *       pointercancel, as Pointer Events.</li>
 * </ul>
 */
final class Gestures {
    private Gestures() {}

    /** A swipe action or a context menu item (mobile.Action). */
    static final class Action {
        int node;
        String label = "", icon = "";
        boolean leading, destructive, disabled;
        double[] color;
        /** A context menu item's state: selected (checked), in a palette,
         * and its section. */
        boolean selected, palette;
        int section;
        /** The submenu the item is in (0: the menu itself), and on a
         * submenu its own id, from 1 (its node is 0). */
        int parent, submenu;

        int background() {
            if (color != null) return Frames.color(color);
            return destructive ? 0xffd93025 : 0xff757575;
        }
    }

    /** swipes reads Spec.sw: "side node label icon flags color" lines. */
    static List<Action> swipes(String spec) {
        List<Action> out = new ArrayList<>();
        if (spec == null) return out;
        for (String line : spec.split("\n")) {
            String[] f = line.split("\t", -1);
            if (f.length < 6) continue;
            Action a = new Action();
            a.leading = f[0].equals("l");
            a.node = parseInt(f[1]);
            a.label = f[2];
            a.icon = f[3];
            a.destructive = f[4].contains("d");
            a.disabled = f[4].contains("o");
            String[] c = f[5].trim().split(" ");
            if (c.length == 4) {
                try {
                    a.color = new double[] {Double.parseDouble(c[0]), Double.parseDouble(c[1]), Double.parseDouble(c[2]), Double.parseDouble(c[3])};
                } catch (NumberFormatException ignored) {
                }
            }
            out.add(a);
        }
        return out;
    }

    /** menu reads Spec.cm: "node label icon flags section [submenu [id]]"
     * lines (see mobile/gestures.go), a submenu among the items; node 0
     * is the title, returned in title[0], or a section's title, in heads
     * (when given). */
    static List<Action> menu(String spec, String[] title) { return menu(spec, title, null); }

    static List<Action> menu(String spec, String[] title, java.util.Map<Integer, String> heads) {
        List<Action> out = new ArrayList<>();
        title[0] = "";
        if (title.length > 1) title[1] = "";
        if (spec == null) return out;
        for (String line : spec.split("\n")) {
            String[] f = line.split("\t", -1);
            if (f.length < 4) continue;
            int n = parseInt(f[0]);
            int sec = f.length > 4 ? parseInt(f[4]) : 0;
            int parent = f.length > 5 ? parseInt(f[5]) : 0;
            if (n == 0 && f[3].contains("m") && f.length > 6) {
                // A submenu, before its items.
                Action a = new Action();
                a.label = f[1];
                a.icon = f[2];
                a.section = sec;
                a.parent = parent;
                a.submenu = parseInt(f[6]);
                out.add(a);
                continue;
            }
            if (n == 0) {
                if (sec == 0) {
                    title[0] = f[1];
                    // The side a popup lines up with (data-native-align).
                    if (title.length > 1) title[1] = f[3];
                }
                else if (heads != null) heads.put(sec, f[1]);
                continue;
            }
            Action a = new Action();
            a.node = n;
            a.label = f[1];
            a.icon = f[2];
            a.destructive = f[3].contains("d");
            a.disabled = f[3].contains("o");
            a.selected = f[3].contains("s");
            a.palette = f[3].contains("p");
            a.section = sec;
            a.parent = parent;
            out.add(a);
        }
        return out;
    }

    private static int parseInt(String s) {
        try {
            return Integer.parseInt(s);
        } catch (NumberFormatException e) {
            return 0;
        }
    }

    /** pointer is a Pointer Event's detail. */
    static String pointer(float x, float y, long time, boolean down) {
        return String.format(Locale.US, "{\"clientX\":%.2f,\"clientY\":%.2f,\"pointerId\":1,\"pointerType\":\"touch\",\"isPrimary\":true,"
                + "\"button\":0,\"buttons\":%d,\"timeStamp\":%d}", x, y, down ? 1 : 0, time);
    }

    /** The haptic constant a drag crossing a threshold plays. */
    static int threshold(boolean on) {
        if (Build.VERSION.SDK_INT >= 34) {
            return on ? HapticFeedbackConstants.GESTURE_THRESHOLD_ACTIVATE : HapticFeedbackConstants.GESTURE_THRESHOLD_DEACTIVATE;
        }
        return HapticFeedbackConstants.CLOCK_TICK;
    }

    /** Row is the gestures of one box: swipe actions, a context menu or a
     * long press, a drag. */
    static final class Row implements AbsLayout.Hook {
        private static final int NONE = 0, SWIPE = 1, PAN = 2, PRESS = 3, OTHER = 4;

        final TernScreen screen;
        final AbsLayout row;
        private final float d;
        private final int slop;
        String cm = "";
        boolean press, pan;
        private String sw = "";
        private List<Action> leading = new ArrayList<>(), trailing = new ArrayList<>();

        /** action returns the node of the row's swipe action labeled label, or 0. */
        int action(String label) {
            for (List<Action> l : List.of(leading, trailing)) {
                for (Action a : l) {
                    if (a.label.equals(label)) return a.node;
                }
            }
            return 0;
        }

        private float x0, y0, lastX, lastY;
        /** The finger's speed across while it swipes, in pixels a second. */
        private android.view.VelocityTracker speed;
        private int mode;
        private boolean steal;
        private final Runnable longPress = this::longPressed;

        /** How far the row is moved: negative shows the trailing actions. */
        private float offset, start;
        private int side;
        private boolean full;
        private Tray tray;
        private ValueAnimator anim;

        Row(TernScreen screen, AbsLayout row) {
            this.screen = screen;
            this.row = row;
            d = row.getResources().getDisplayMetrics().density;
            slop = ViewConfiguration.get(row.getContext()).getScaledTouchSlop();
        }

        void swipe(String spec) {
            if (spec == null) spec = "";
            if (spec.equals(sw)) return;
            sw = spec;
            close(false);
            leading = new ArrayList<>();
            trailing = new ArrayList<>();
            for (Action a : swipes(spec)) (a.leading ? leading : trailing).add(a);
        }

        boolean empty() { return sw.isEmpty() && cm.isEmpty() && !press && !pan; }

        void remove() {
            close(false);
            row.removeCallbacks(longPress);
        }

        boolean isOpen() { return tray != null; }

        @Override
        public boolean touch(AbsLayout v, MotionEvent ev) {
            float x = ev.getRawX(), y = ev.getRawY();
            lastX = x;
            lastY = y;
            switch (ev.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    x0 = x;
                    y0 = y;
                    steal = false;
                    if (speed != null) speed.recycle();
                    speed = android.view.VelocityTracker.obtain();
                    track(ev, x, y);
                    mode = NONE;
                    if (anim != null) anim.cancel();
                    if (pan) row.getParent().requestDisallowInterceptTouchEvent(true);
                    if (!cm.isEmpty() || press) row.postDelayed(longPress, ViewConfiguration.getLongPressTimeout());
                    // An open row: the touch closes it or drags it.
                    if (isOpen()) {
                        screen.closeSwipes(this);
                        start = offset;
                        mode = OTHER;
                        return true;
                    }
                    return false;
                case MotionEvent.ACTION_MOVE: {
                    track(ev, x, y);
                    float dx = x - x0, dy = y - y0;
                    boolean moved = Math.abs(dx) > slop || Math.abs(dy) > slop;
                    if (moved) row.removeCallbacks(longPress);
                    if (mode == NONE || (mode == OTHER && isOpen())) {
                        if (pan && moved && scrollsUnder(x0, y0, Math.abs(dy) >= Math.abs(dx))) {
                            // A scroll container inside the box, under the
                            // finger, scrolls along the drag, as on iOS: a
                            // chat thread's list in a box with pointer
                            // listeners. What it can't scroll goes on to
                            // the page (nested scrolling).
                            mode = OTHER;
                            row.getParent().requestDisallowInterceptTouchEvent(false);
                        } else if (pan && moved) {
                            mode = PAN;
                            send("pointerdown", x0, y0, ev.getEventTime());
                            send("pointermove", x, y, ev.getEventTime());
                            return true;
                        }
                        if ((!leading.isEmpty() || !trailing.isEmpty()) && Math.abs(dx) > slop && Math.abs(dx) > Math.abs(dy) * 1.2f
                                && (isOpen() || (dx < 0 ? !trailing.isEmpty() : !leading.isEmpty()))) {
                            mode = SWIPE;
                            if (!isOpen()) start = 0;
                            x0 = x - (dx < 0 ? -slop : slop);
                            row.getParent().requestDisallowInterceptTouchEvent(true);
                            screen.closeSwipes(this);
                            drag(start + (x - x0));
                            return true;
                        }
                        if (moved && mode == NONE) mode = OTHER;
                    }
                    if (mode == SWIPE) drag(start + (x - x0));
                    else if (mode == PAN) send("pointermove", x, y, ev.getEventTime());
                    return mode == SWIPE || mode == PAN || steal || (mode == OTHER && isOpen());
                }
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL: {
                    row.removeCallbacks(longPress);
                    boolean up = ev.getActionMasked() == MotionEvent.ACTION_UP;
                    if (mode == SWIPE) {
                        track(ev, x, y);
                        float vx = 0;
                        if (speed != null) {
                            speed.computeCurrentVelocity(1000);
                            vx = speed.getXVelocity();
                        }
                        release(up, vx);
                        return true;
                    }
                    if (mode == PAN) {
                        send(up ? "pointerup" : "pointercancel", x, y, ev.getEventTime());
                        return true;
                    }
                    if (mode == OTHER && isOpen()) {
                        settle(0);
                        return true;
                    }
                    return steal;
                }
                default:
                    return mode == SWIPE || mode == PAN || steal;
            }
        }

        private void send(String type, float rawX, float rawY, long time) {
            float[] at = screen.client(rawX, rawY);
            screen.host.send(row.node, type, pointer(at[0], at[1], time, !type.equals("pointerup") && !type.equals("pointercancel")));
        }

        /** scrollsUnder reports whether a scroll container inside the row
         * lies under (rawX, rawY) on screen and scrolls along the drag:
         * vertically, or sideways. */
        private boolean scrollsUnder(float rawX, float rawY, boolean vertical) {
            return scrollsUnder(row, rawX, rawY, vertical);
        }

        private static boolean scrollsUnder(android.view.ViewGroup g, float rawX, float rawY, boolean vertical) {
            int[] at = new int[2];
            for (int i = g.getChildCount() - 1; i >= 0; i--) {
                View c = g.getChildAt(i);
                if (c.getVisibility() != View.VISIBLE) continue;
                c.getLocationOnScreen(at);
                if (rawX < at[0] || rawY < at[1] || rawX >= at[0] + c.getWidth() || rawY >= at[1] + c.getHeight()) {
                    if (!(c instanceof AbsLayout)) continue;
                }
                if (vertical ? c instanceof TernScroll : c instanceof TernHScroll) {
                    if (rawX >= at[0] && rawY >= at[1] && rawX < at[0] + c.getWidth() && rawY < at[1] + c.getHeight()) return true;
                }
                if (c instanceof android.view.ViewGroup && scrollsUnder((android.view.ViewGroup) c, rawX, rawY, vertical)) return true;
            }
            return false;
        }

        /** pressAt long-presses the row at a point on screen, as a finger
         * would: for a script's press step. */
        void pressAt(float rawX, float rawY) {
            lastX = rawX;
            lastY = rawY;
            mode = NONE;
            longPressed();
        }

        /** longPressed shows the context menu, or fires contextmenu. */
        private void longPressed() {
            if (mode != NONE || !row.isAttachedToWindow()) return;
            mode = PRESS;
            steal = true;
            long now = SystemClock.uptimeMillis();
            MotionEvent cancel = MotionEvent.obtain(now, now, MotionEvent.ACTION_CANCEL, 0, 0, 0);
            row.cancelTarget(cancel);
            cancel.recycle();
            row.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS);
            screen.closeSwipes(null);
            float[] at = screen.client(lastX, lastY);
            if (press) {
                // To the element under the finger, from which it bubbles up
                // to the box that listens, as in a browser: a chat's bubble
                // in its thread, not the thread.
                int[] rl = new int[2];
                row.getLocationOnScreen(rl);
                View t = row.deepest(lastX - rl[0], lastY - rl[1]);
                int target = t instanceof TernView && ((TernView) t).node() != 0 ? ((TernView) t).node() : row.node;
                screen.host.send(target, "contextmenu", String.format(Locale.US, "{\"clientX\":%.2f,\"clientY\":%.2f,\"button\":2,\"pointerType\":\"touch\"}", at[0], at[1]));
            }
            // The event may have changed the items: they are read now.
            String[] title = new String[2];
            java.util.Map<Integer, String> heads = new java.util.HashMap<>();
            List<Action> items = menu(cm, title, heads);
            if (items.isEmpty() || !row.isAttachedToWindow()) return;
            screen.lastMenu = new ArrayList<>();
            for (Action a : items) screen.lastMenu.add(a.label);
            boolean palette = false;
            for (Action a : items) palette |= a.palette && a.parent == 0;
            // A palette, such as a chat message's reactions: a popup of its
            // own by the row, on its side.
            if (palette) {
                new MenuPopup(screen, row, items, 0, heads, lastY, title[1]).show();
                return;
            }
            // A popup menu at the finger, in the app's scheme: the view's
            // own context menu would take the phone's.
            int[] sl = new int[2];
            screen.getLocationOnScreen(sl);
            View anchor = new View(screen.getContext());
            android.widget.FrameLayout.LayoutParams lp = new android.widget.FrameLayout.LayoutParams(1, 1, Gravity.TOP | Gravity.LEFT);
            lp.leftMargin = Math.round(lastX - sl[0]);
            lp.topMargin = Math.round(lastY - sl[1]);
            screen.addView(anchor, lp);
            android.widget.PopupMenu pm = new android.widget.PopupMenu(screen.host.themed(), anchor);
            android.view.Menu menu = pm.getMenu();
            {
                int i = 0;
                if (!title[0].isEmpty()) menu.add(0, -1, i++, title[0]).setEnabled(false);
                boolean sections = false;
                for (Action a : items) {
                    if (a.parent != 0) continue;
                    // Sections as groups, parted by lines (Android 9).
                    int group = a.section + 1;
                    sections |= a.section > 0;
                    String head = heads.remove(a.section);
                    if (head != null) menu.add(group, -1, i++, head).setEnabled(false);
                    i = addItem(menu, group, i, a, items);
                }
                if (sections && Build.VERSION.SDK_INT >= 28) menu.setGroupDividerEnabled(true);
            }
            pm.setOnDismissListener(m -> screen.removeView(anchor));
            anchor.post(pm::show);
        }

        /** addItem adds a to a PopupMenu's menu at order i, a submenu
         * with its items (from all), and returns the next order. */
        private int addItem(android.view.Menu menu, int group, int i, Action a, List<Action> all) {
            if (a.submenu > 0) {
                android.view.SubMenu sm = menu.addSubMenu(group, i, i, a.label);
                i++;
                sm.setHeaderTitle(a.label);
                int j = 0;
                for (Action c : all) if (c.parent == a.submenu) j = addItem(sm, 0, j, c, all);
                return i;
            }
            CharSequence label = a.label;
            if (a.destructive) {
                SpannableString s = new SpannableString(a.label);
                s.setSpan(new ForegroundColorSpan(0xffd93025), 0, s.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                label = s;
            }
            MenuItem it = menu.add(group, i, i, label);
            i++;
            it.setEnabled(!a.disabled);
            if (a.selected) {
                it.setCheckable(true);
                it.setChecked(true);
            }
            final int node = a.node;
            it.setOnMenuItemClickListener(m -> {
                screen.host.send(node, "click", null);
                return true;
            });
            return i;
        }

        // Swipe actions.

        private List<Action> actions(int s) { return s < 0 ? trailing : leading; }

        private float openWidth() { return tray == null ? 0 : tray.openWidth(); }

        /** drag moves the row with the finger. */
        private void drag(float x) {
            if (x < 0 && trailing.isEmpty() || x > 0 && leading.isEmpty()) x = 0;
            float w = row.getWidth();
            if (Math.abs(x) > w) x = Math.signum(x) * (w + (Math.abs(x) - w) * 0.2f);
            move(x);
            boolean isFull = x != 0 && Math.abs(x) > Math.max(w * 0.55f, openWidth() + 30 * d);
            if (isFull != full) {
                full = isFull;
                row.performHapticFeedback(threshold(isFull));
                if (tray != null) tray.requestLayout();
            }
        }

        /** move puts the row at x, with the actions behind it. */
        private void move(float x) {
            if (x == 0) {
                offset = 0;
                row.setTranslationX(0);
                tearDown();
                return;
            }
            int s = x < 0 ? -1 : 1;
            if (tray == null || s != side) makeTray(s);
            offset = x;
            row.setTranslationX(x);
            if (tray != null) tray.place(x, full);
        }

        /** track adds a point to the finger's speed, in screen pixels. */
        private void track(MotionEvent ev, float rawX, float rawY) {
            if (speed == null) return;
            MotionEvent e = MotionEvent.obtain(ev);
            e.setLocation(rawX, rawY);
            speed.addMovement(e);
            e.recycle();
        }

        /** release ends a drag: the first action on a full swipe, else, as
         * in a list of the platform's, a flick (v, pixels a second across)
         * opens or closes toward where it goes, and a slow drag opens past
         * half the actions' width. */
        private void release(boolean up, float v) {
            if (offset == 0) {
                tearDown();
                return;
            }
            if (up && full && !actions(side).isEmpty()) {
                perform(actions(side).get(0));
                return;
            }
            boolean keep = up && (Math.abs(v) > 500 * d ? v * side > 0 : Math.abs(offset) > openWidth() / 2);
            settle(keep ? side * openWidth() : 0);
        }

        /** open shows a side's actions (-1 trailing, 1 leading): for scripts. */
        void open(int s) {
            if (actions(s).isEmpty()) return;
            screen.closeSwipes(this);
            makeTray(s);
            settle(s * openWidth());
        }

        void settle(float x) {
            if (tray == null) return;
            full = false;
            animate(x, 260, null);
        }

        private void animate(float to, long ms, Runnable done) {
            if (anim != null) anim.cancel();
            ValueAnimator a = ValueAnimator.ofFloat(offset, to);
            a.setDuration(ms);
            a.setInterpolator(new DecelerateInterpolator(1.6f));
            a.addUpdateListener(va -> {
                float x = (float) va.getAnimatedValue();
                if (x == 0 && to == 0) {
                    move(0);
                    return;
                }
                offset = x;
                row.setTranslationX(x);
                if (tray != null) tray.place(x, full);
            });
            a.addListener(new android.animation.AnimatorListenerAdapter() {
                boolean canceled;

                @Override public void onAnimationCancel(android.animation.Animator an) { canceled = true; }

                @Override
                public void onAnimationEnd(android.animation.Animator an) {
                    if (anim == a) anim = null;
                    if (canceled) return;
                    if (to == 0) move(0);
                    if (done != null) done.run();
                }
            });
            anim = a;
            a.start();
        }

        /** perform runs an action: a destructive one slides the row out,
         * others close it; then its element gets a click. */
        private void perform(Action a) {
            if (a.disabled) return;
            final int node = a.node;
            if (a.destructive) {
                full = true;
                animate(side * row.getWidth(), 180, () -> {
                    screen.host.send(node, "click", null);
                    // The row may stay (the app kept it): back in place.
                    close(false);
                });
                return;
            }
            full = false;
            animate(0, 220, () -> screen.host.send(node, "click", null));
        }

        /** close puts the row back. */
        void close(boolean animated) {
            if (tray == null && offset == 0) return;
            if (animated) {
                settle(0);
                return;
            }
            if (anim != null) anim.cancel();
            move(0);
        }

        private void makeTray(int s) {
            tearDown();
            if (!(row.getParent() instanceof AbsLayout)) return;
            AbsLayout parent = (AbsLayout) row.getParent();
            side = s;
            Tray t = new Tray(row.getContext(), this, actions(s), s, d);
            Frames.Frame f = Frames.frame(row);
            Frames.Frame tf = new Frames.Frame();
            tf.l = f.l;
            tf.t = f.t;
            tf.w = f.w;
            tf.h = f.h;
            t.setLayoutParams(tf);
            float r = row.getBackground() instanceof Frames.Box ? ((Frames.Box) row.getBackground()).radius : 0;
            t.setOutlineProvider(new ViewOutlineProvider() {
                @Override
                public void getOutline(View v, Outline o) { o.setRoundRect(0, 0, v.getWidth(), v.getHeight(), r); }
            });
            t.setClipToOutline(true);
            parent.add(t, parent.indexOfChild(row));
            tray = t;
            screen.openSwipe = this;
        }

        private void tearDown() {
            if (tray != null && tray.getParent() instanceof AbsLayout) ((AbsLayout) tray.getParent()).remove(tray);
            tray = null;
            side = 0;
            full = false;
            if (screen.openSwipe == this) screen.openSwipe = null;
        }

        /** Whether a point on screen is on the row or its actions. */
        boolean hits(float rawX, float rawY) {
            int[] loc = new int[2];
            View v = tray != null ? tray : row;
            v.getLocationOnScreen(loc);
            return rawX >= loc[0] && rawY >= loc[1] && rawX < loc[0] + v.getWidth() && rawY < loc[1] + v.getHeight();
        }

        void tapped(Action a) { perform(a); }
    }

    /** Tray is the actions behind a row, sharing the space it leaves. */
    static final class Tray extends ViewGroup {
        private final List<TextView> buttons = new ArrayList<>();
        private final float[] widths;
        private final int side;
        private float x;
        private boolean full;

        Tray(Context c, Row row, List<Action> actions, int side, float d) {
            super(c);
            this.side = side;
            widths = new float[actions.size()];
            boolean tall = Frames.frame(row.row).h >= 56 * d;
            for (int i = 0; i < actions.size(); i++) {
                Action a = actions.get(i);
                TextView b = new TextView(c);
                b.setGravity(Gravity.CENTER);
                b.setTextColor(0xffffffff);
                b.setTextSize(TypedValue.COMPLEX_UNIT_SP, 14);
                b.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
                b.setBackgroundColor(a.background());
                b.setSingleLine(true);
                b.setContentDescription(a.label);
                b.setEnabled(!a.disabled);
                if (a.disabled) b.setAlpha(0.5f);
                Drawable icon = Icons.icon(a.icon, 24 * d, 0xffffffff);
                if (icon != null) {
                    icon.setBounds(0, 0, Math.round(24 * d), Math.round(24 * d));
                    b.setCompoundDrawables(null, icon, null, null);
                    b.setCompoundDrawablePadding(Math.round(4 * d));
                }
                if (icon == null || tall) b.setText(a.label);
                // The icon and the label as one block, centered: a drawable on
                // top sits at the top padding.
                if (icon != null) {
                    Paint.FontMetrics fm = b.getPaint().getFontMetrics();
                    float block = 24 * d + (b.getText().length() > 0 ? 4 * d + fm.descent - fm.ascent : 0);
                    b.setPadding(0, Math.max(0, Math.round((Frames.frame(row.row).h - block) / 2)), 0, 0);
                    b.setGravity(Gravity.CENTER_HORIZONTAL | Gravity.TOP);
                }
                b.setOnClickListener(v -> row.tapped(a));
                widths[i] = Math.max(74 * d, b.getPaint().measureText(a.label) + 28 * d);
                buttons.add(b);
            }
            // The first action on top: a full swipe stretches it over the others.
            for (int i = buttons.size() - 1; i >= 0; i--) addView(buttons.get(i));
        }

        float openWidth() {
            float w = 0;
            for (float x : widths) w += x;
            return w;
        }

        void place(float x, boolean full) {
            this.x = x;
            this.full = full;
            layoutButtons();
        }

        @Override
        protected void onMeasure(int ws, int hs) {
            setMeasuredDimension(MeasureSpec.getSize(ws), MeasureSpec.getSize(hs));
        }

        @Override
        protected void onLayout(boolean changed, int l, int t, int r, int b) { layoutButtons(); }

        private void layoutButtons() {
            int w = getWidth(), h = getHeight();
            float rev = Math.abs(x), total = Math.max(1, openWidth());
            float edge = side < 0 ? w : 0;
            for (int i = 0; i < buttons.size(); i++) {
                float share = full ? (i == 0 ? rev : 0) : rev * widths[i] / total;
                int l = Math.round(side < 0 ? edge - share : edge), r = Math.round(side < 0 ? edge : edge + share);
                TextView b = buttons.get(i);
                b.measure(MeasureSpec.makeMeasureSpec(Math.max(0, r - l), MeasureSpec.EXACTLY), MeasureSpec.makeMeasureSpec(h, MeasureSpec.EXACTLY));
                b.layout(l, 0, r, h);
                edge += side < 0 ? -share : share;
            }
            if (full && !buttons.isEmpty()) {
                TextView first = buttons.get(0);
                int l = side < 0 ? Math.round(w - rev) : 0, r = side < 0 ? w : Math.round(rev);
                first.measure(MeasureSpec.makeMeasureSpec(Math.max(0, r - l), MeasureSpec.EXACTLY), MeasureSpec.makeMeasureSpec(h, MeasureSpec.EXACTLY));
                first.layout(l, 0, r, h);
            }
        }
    }

    /** Refresher is pull to refresh on a scroll view: a pull down from its
     * top draws Material's circular indicator and, past a threshold, fires
     * refresh until the app ends it (the refreshed patch). */
    static final class Refresher {
        interface Fire {
            void fire(int node);
        }

        final ScrollView sv;
        /** The node refresh fires on; 0: none. */
        int node;
        Fire fire;
        private final float d, threshold, max, radius;
        private final int slop;
        private float x0, y0, pull;
        private boolean atTop, pulling, armed;
        /** Whether a scroll view in the page keeps the touch from the page's
         * scroll view until it is clear the touch isn't a pull. */
        private boolean held;
        /** The node a refresh fired on, while it runs; 0: none. */
        int refreshing;
        private ValueAnimator anim;
        private final Paint disc = new Paint(Paint.ANTI_ALIAS_FLAG), arc = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final RectF oval = new RectF();
        private long spinStart;

        Refresher(ScrollView sv) {
            this.sv = sv;
            d = sv.getResources().getDisplayMetrics().density;
            threshold = 72 * d;
            max = 128 * d;
            radius = 20 * d;
            slop = ViewConfiguration.get(sv.getContext()).getScaledTouchSlop();
            disc.setColor(0xffffffff);
            disc.setShadowLayer(3 * d, 0, 1 * d, 0x40000000);
            arc.setStyle(Paint.Style.STROKE);
            arc.setStrokeWidth(3 * d);
            arc.setStrokeCap(Paint.Cap.ROUND);
        }

        void color(int c) { arc.setColor(c); }

        /** handle sees a touch, from onInterceptTouchEvent and onTouchEvent;
         * true while it pulls. */
        boolean handle(MotionEvent ev) {
            if (node == 0 && !pulling) return false;
            switch (ev.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    x0 = ev.getX();
                    y0 = ev.getY();
                    atTop = sv.getScrollY() == 0 && refreshing == 0;
                    pulling = false;
                    // A scroll view in the page: the page's scroll view
                    // would take a drag down first, as it intercepts.
                    held = atTop && !(sv instanceof PageScroll);
                    if (held) hold(true);
                    return false;
                case MotionEvent.ACTION_MOVE: {
                    float dx = ev.getX() - x0, dy = ev.getY() - y0;
                    if (held && !pulling && (dy < -slop || Math.abs(dx) > slop) && !sv.canScrollVertically(1)) {
                        // Not a pull, and nothing to scroll here: the page's.
                        held = false;
                        hold(false);
                    }
                    if (!pulling && atTop && dy > slop && dy > Math.abs(dx)) {
                        pulling = true;
                        y0 += slop;
                        if (anim != null) anim.cancel();
                        ViewGroup p = (ViewGroup) sv.getParent();
                        if (p != null) p.requestDisallowInterceptTouchEvent(true);
                    }
                    if (!pulling) return false;
                    float raw = Math.max(0, ev.getY() - y0);
                    // It follows the finger at half speed, and less past the threshold.
                    float pl = raw * 0.5f;
                    if (pl > threshold) pl = threshold + (pl - threshold) * 0.4f;
                    set(Math.min(max, pl));
                    boolean on = pull >= threshold;
                    if (on != armed) {
                        armed = on;
                        if (on) sv.performHapticFeedback(threshold(true));
                    }
                    return true;
                }
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL: {
                    held = false;
                    if (!pulling) return false;
                    pulling = false;
                    armed = false;
                    if (ev.getActionMasked() == MotionEvent.ACTION_UP && pull >= threshold) {
                        start();
                    } else {
                        animate(0);
                    }
                    return true;
                }
                default:
                    return pulling;
            }
        }

        private void hold(boolean on) {
            ViewGroup p = (ViewGroup) sv.getParent();
            if (p != null) p.requestDisallowInterceptTouchEvent(on);
        }

        /** start shows the indicator spinning and fires refresh. */
        void start() {
            if (refreshing != 0 || node == 0) return;
            refreshing = node;
            spinStart = SystemClock.uptimeMillis();
            animate(threshold);
            if (fire != null) fire.fire(node);
        }

        /** end stops the indicator of a refresh. */
        void end() {
            if (refreshing == 0) return;
            refreshing = 0;
            animate(0);
        }

        private void set(float p) {
            pull = p;
            sv.postInvalidateOnAnimation();
        }

        private void animate(float to) {
            if (anim != null) anim.cancel();
            ValueAnimator a = ValueAnimator.ofFloat(pull, to);
            a.setDuration(220);
            a.setInterpolator(new DecelerateInterpolator());
            a.addUpdateListener(va -> set((float) va.getAnimatedValue()));
            anim = a;
            a.start();
        }

        /** draw draws the indicator over the content (in its coordinates). */
        void draw(Canvas c) {
            if (pull <= 0) return;
            float cx = sv.getScrollX() + sv.getWidth() / 2f;
            float cy = sv.getScrollY() + pull - radius - 4 * d;
            float alpha = Math.min(1, pull / threshold);
            disc.setAlpha(Math.round(255 * alpha));
            c.drawCircle(cx, cy, radius, disc);
            float r = radius * 0.5f;
            oval.set(cx - r, cy - r, cx + r, cy + r);
            arc.setAlpha(Math.round(255 * alpha));
            if (refreshing != 0) {
                long t = SystemClock.uptimeMillis() - spinStart;
                float rot = (t % 1333) / 1333f * 360f;
                float sweep = 40 + 230 * (float) Math.abs(Math.sin(t / 700.0));
                c.drawArc(oval, rot - 90, sweep, false, arc);
                sv.postInvalidateOnAnimation();
            } else {
                c.drawArc(oval, -90 + 200 * alpha, 300 * alpha, false, arc);
            }
        }
    }

    /** MenuPopup is a context menu with a palette, as a chat app's
     * message menu on Android: a card next to the row (a message's
     * bubble), on its side of the screen, below it or else above, with
     * the palette's items as a row on top (emoji, or icons) and the
     * other items under it, a line between sections. A selected palette
     * item is on a tinted circle, a selected item has a check. */
    static final class MenuPopup {
        private final TernScreen screen;
        private final View row;
        private final List<Action> items;
        /** Every item of the menu, its submenus' too; items are those of
         * the submenu the popup shows (0: the menu itself). */
        private final List<Action> all;
        private final java.util.Map<Integer, String> heads;
        private final float fingerY;
        private final float d;
        private android.widget.PopupWindow pw;

        /** The side of the row it lines up with: e (end), l (start), or "" (the side the row is on). */
        private final String align;

        MenuPopup(TernScreen screen, View row, List<Action> all, int submenu, java.util.Map<Integer, String> heads, float fingerY, String align) {
            this.align = align == null ? "" : align;
            this.screen = screen;
            this.row = row;
            this.all = all;
            this.items = new ArrayList<>();
            for (Action a : all) if (a.parent == submenu) items.add(a);
            this.heads = heads;
            this.fingerY = fingerY;
            d = row.getResources().getDisplayMetrics().density;
        }

        private int dp(float v) { return Math.round(v * d); }

        void show() {
            Context c = screen.host.themed();
            boolean dark = screen.host.dark();
            int fg = dark ? 0xffe6e1e5 : 0xff1c1b1f;
            int red = dark ? 0xfff2b8b5 : 0xffb3261e;
            int line = dark ? 0x33ffffff : 0x1f000000;
            int tint = dark ? 0x40ffffff : 0x1f000000;
            android.widget.LinearLayout box = new android.widget.LinearLayout(c);
            box.setOrientation(android.widget.LinearLayout.VERTICAL);
            android.graphics.drawable.GradientDrawable bg = new android.graphics.drawable.GradientDrawable();
            bg.setColor(dark ? 0xff2b2930 : 0xfff7f2fa);
            bg.setCornerRadius(dp(16));
            box.setBackground(bg);
            box.setPadding(0, dp(6), 0, dp(6));
            box.setClipToOutline(true);
            int width = dp(232);
            android.widget.LinearLayout pal = null;
            int section = -1;
            for (Action a : items) {
                if (a.palette) {
                    if (pal == null) {
                        pal = new android.widget.LinearLayout(c);
                        pal.setOrientation(android.widget.LinearLayout.HORIZONTAL);
                        pal.setGravity(Gravity.CENTER_VERTICAL);
                        pal.setPadding(dp(6), 0, dp(6), dp(4));
                        box.addView(pal, new android.widget.LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(52)));
                        section = a.section;
                    }
                    // An icon centered in its cell, else its text (an emoji).
                    Drawable icon = Icons.icon(a.icon, 24 * d, fg);
                    View t;
                    if (icon != null) {
                        android.widget.ImageView iv = new android.widget.ImageView(c);
                        iv.setImageDrawable(icon);
                        iv.setScaleType(android.widget.ImageView.ScaleType.CENTER);
                        t = iv;
                    } else {
                        TextView tv = new TextView(c);
                        tv.setGravity(Gravity.CENTER);
                        tv.setText(a.icon.isEmpty() ? a.label : a.icon);
                        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 24);
                        tv.setIncludeFontPadding(false);
                        t = tv;
                    }
                    t.setContentDescription(a.label);
                    if (a.selected) {
                        android.graphics.drawable.GradientDrawable sel = new android.graphics.drawable.GradientDrawable();
                        sel.setShape(android.graphics.drawable.GradientDrawable.OVAL);
                        sel.setColor(tint);
                        t.setBackground(sel);
                    }
                    t.setSelected(a.selected);
                    t.setEnabled(!a.disabled);
                    action(t, a);
                    android.widget.LinearLayout.LayoutParams lp = new android.widget.LinearLayout.LayoutParams(dp(42), dp(42), 1);
                    lp.setMargins(dp(1), 0, dp(1), 0);
                    pal.addView(t, lp);
                    continue;
                }
                if (section != -1 && a.section != section) {
                    View sep = new View(c);
                    sep.setBackgroundColor(line);
                    android.widget.LinearLayout.LayoutParams lp = new android.widget.LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1)));
                    lp.setMargins(0, dp(4), 0, dp(4));
                    box.addView(sep, lp);
                }
                if (a.section != section) {
                    section = a.section;
                    String head = heads.get(section);
                    if (head != null && !head.isEmpty()) {
                        TextView h = new TextView(c);
                        h.setText(head);
                        h.setTextSize(TypedValue.COMPLEX_UNIT_SP, 12);
                        h.setTextColor((fg & 0x00ffffff) | 0x99000000);
                        h.setPadding(dp(16), dp(6), dp(16), dp(2));
                        box.addView(h);
                    }
                }
                TextView t = new TextView(c);
                t.setText(a.label);
                t.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
                int color = a.destructive ? red : fg;
                t.setTextColor(color);
                t.setGravity(Gravity.CENTER_VERTICAL);
                t.setSingleLine(true);
                t.setEllipsize(android.text.TextUtils.TruncateAt.END);
                t.setPadding(dp(16), 0, dp(16), 0);
                t.setCompoundDrawablePadding(dp(14));
                Drawable icon = Icons.icon(a.icon, 22 * d, color);
                // A submenu has a chevron; a selected item a check.
                Drawable check = a.submenu > 0 ? Icons.icon("chevron.right", 20 * d, color)
                        : a.selected ? Icons.icon("checkmark", 20 * d, color) : null;
                if (icon != null) icon.setBounds(0, 0, dp(22), dp(22));
                if (check != null) check.setBounds(0, 0, dp(20), dp(20));
                if (icon != null || check != null) t.setCompoundDrawablesRelative(icon, null, check, null);
                t.setEnabled(!a.disabled);
                if (a.disabled) t.setAlpha(0.38f);
                t.setSelected(a.selected);
                action(t, a);
                box.addView(t, new android.widget.LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(48)));
            }
            // The palette sets the width: its items at 44 dp each.
            if (pal != null) width = Math.max(width, pal.getChildCount() * dp(44) + dp(12));
            int screenW = screen.getWidth();
            width = Math.min(width, screenW - dp(16));
            box.measure(View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY), View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED));
            int h = box.getMeasuredHeight();
            pw = new android.widget.PopupWindow(box, width, h, true);
            pw.setElevation(dp(8));
            pw.setOutsideTouchable(true);
            // The card's shape, for the elevation's shadow.
            pw.setBackgroundDrawable(bg.getConstantState().newDrawable());
            pw.setOnDismissListener(() -> {
                if (screen.menuPopup == this) screen.menuPopup = null;
            });
            // Next to the row, on its side: the side data-native-align
            // names (a chat's own messages: the end), else a row in the
            // screen's right half lines up with its right edge.
            int[] rl = new int[2], sl = new int[2];
            row.getLocationOnScreen(rl);
            screen.getLocationOnScreen(sl);
            int left = rl[0] - sl[0], top = rl[1] - sl[1];
            boolean end = left + row.getWidth() / 2f > screenW / 2f;
            if (!align.isEmpty()) {
                end = align.equals("e");
                if (screen.getLayoutDirection() == View.LAYOUT_DIRECTION_RTL) end = !end;
            }
            int x = end ? left + row.getWidth() - width : left;
            x = Math.max(dp(8), Math.min(x, screenW - width - dp(8)));
            int gap = dp(8);
            int screenH = screen.getHeight();
            int y;
            if (top + row.getHeight() + gap + h <= screenH - dp(8)) y = top + row.getHeight() + gap;
            else if (top - gap - h >= dp(8)) y = top - gap - h;
            else y = Math.round(fingerY - sl[1]) - h / 2;
            y = Math.max(dp(8), Math.min(y, screenH - h - dp(8)));
            screen.menuPopup = this;
            final int px = x + sl[0], py = y + sl[1];
            row.post(() -> {
                if (row.isAttachedToWindow()) pw.showAtLocation(screen, Gravity.TOP | Gravity.LEFT, px, py);
            });
        }

        private void action(View v, Action a) {
            v.setClickable(!a.disabled);
            v.setFocusable(!a.disabled);
            android.util.TypedValue tv = new android.util.TypedValue();
            if (v.getBackground() == null && v.getContext().getTheme().resolveAttribute(android.R.attr.selectableItemBackground, tv, true)) {
                v.setBackgroundResource(tv.resourceId);
            }
            final int node = a.node;
            if (a.submenu > 0) {
                // A submenu: its items in a card of their own, in its place.
                final int sub = a.submenu;
                v.setOnClickListener(x -> {
                    dismiss();
                    new MenuPopup(screen, row, all, sub, new java.util.HashMap<>(), fingerY, align).show();
                });
                return;
            }
            v.setOnClickListener(x -> {
                dismiss();
                screen.host.send(node, "click", null);
            });
        }

        /** The popup's text, for scripts: whether it shows label. */
        boolean shows(String label) {
            for (Action a : all) if (a.label.equals(label)) return true;
            return false;
        }

        void dismiss() {
            if (pw != null && pw.isShowing()) pw.dismiss();
        }
    }
}
