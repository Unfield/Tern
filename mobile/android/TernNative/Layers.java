package land.tern.host;

import android.animation.ObjectAnimator;
import android.animation.ValueAnimator;
import android.app.AlertDialog;
import android.app.Dialog;
import android.graphics.Color;
import android.graphics.drawable.ColorDrawable;
import android.graphics.drawable.GradientDrawable;
import android.util.JsonReader;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowManager;
import android.view.animation.LinearInterpolator;
import android.widget.FrameLayout;
import android.widget.ScrollView;

import java.io.StringReader;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * The top layer (mobile's layers.go): a modal dialog as a sheet at the
 * bottom (a Dialog with gravity bottom), a confirmation as the system's
 * alert (AlertDialog), popovers and position: fixed elements above the
 * page. Experimental.
 */
final class Layers {
    private final TernScreen screen;
    /** The popovers over the page, in the visible area. */
    Overlay overlay;
    private final Map<String, Sheet> sheets = new HashMap<>();
    private final Map<String, AlertDialog> alerts = new HashMap<>();

    Layers(TernScreen screen) { this.screen = screen; }

    /** A layer's views: its element at its top left. */
    static final class Box extends AbsLayout {
        boolean dismissOutside;
        /** A touch outside it goes on below, and it hears of it (a field's list). */
        boolean passOutside;

        Box(android.content.Context c) {
            super(c);
            kind = "layer";
        }
    }

    /** Overlay holds popovers. A touch outside them closes the top one
     * that closes on it, and ends there; other touches go below. */
    final class Overlay extends AbsLayout {
        Overlay(android.content.Context c) { super(c); }

        @Override
        public boolean dispatchTouchEvent(MotionEvent ev) {
            if (super.dispatchTouchEvent(ev)) return true;
            if (ev.getActionMasked() != MotionEvent.ACTION_DOWN) return false;
            for (int i = getChildCount() - 1; i >= 0; i--) {
                View c = getChildAt(i);
                if (c instanceof Box && ((Box) c).passOutside) {
                    final int node = ((Box) c).node;
                    final int at = elementBelow(ev.getRawX(), ev.getRawY());
                    post(() -> screen.host.send(node, "outside", "{\"at\":" + at + "}"));
                }
            }
            for (int i = getChildCount() - 1; i >= 0; i--) {
                View c = getChildAt(i);
                if (c instanceof Box && ((Box) c).dismissOutside) {
                    final int node = ((Box) c).node;
                    post(() -> screen.send(node, "dismiss"));
                    return true;
                }
            }
            return false;
        }
    }

    /** elementBelow is the node of the element under the screen point
     * (x, y) in the views below the overlay, which a touch goes on to; 0
     * for none. A press in a list's own field doesn't close the list. */
    private int elementBelow(float x, float y) {
        if (overlay == null || !(overlay.getParent() instanceof ViewGroup)) return 0;
        ViewGroup parent = (ViewGroup) overlay.getParent();
        for (int i = parent.indexOfChild(overlay) - 1; i >= 0; i--) {
            int n = deepest(parent.getChildAt(i), x, y);
            if (n != 0) return n;
        }
        return 0;
    }

    /** deepest is the node of the innermost element view of v under the
     * screen point (x, y), or 0. */
    private static int deepest(View v, float x, float y) {
        if (v.getVisibility() != View.VISIBLE) return 0;
        int[] at = new int[2];
        v.getLocationOnScreen(at);
        if (x < at[0] || y < at[1] || x >= at[0] + v.getWidth() || y >= at[1] + v.getHeight()) return 0;
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = g.getChildCount() - 1; i >= 0; i--) {
                int n = deepest(g.getChildAt(i), x, y);
                if (n != 0) return n;
            }
        }
        return v instanceof TernView ? ((TernView) v).node() : 0;
    }

    /** A sheet: a dialog at the bottom whose views scroll. */
    final class Sheet {
        final Dialog dialog;
        final ScrollView scroll;
        final Box box;
        final int node;
        /** Go closed it: its dismissal isn't the user's. */
        boolean closing;

        Sheet(String key, int node, double w, double h, double[] bg) {
            this.node = node;
            android.content.Context c = screen.getContext();
            box = new Box(c);
            box.key = key;
            box.node = node;
            scroll = new ScrollView(c);
            scroll.addView(box, new ScrollView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
            dialog = new Dialog(screen.host.themed());
            dialog.requestWindowFeature(Window.FEATURE_NO_TITLE);
            FrameLayout frame = new FrameLayout(c) {
                private final TapAway tapAway = new TapAway(screen.host, this);

                @Override
                public boolean dispatchTouchEvent(MotionEvent ev) {
                    tapAway.before(ev);
                    return super.dispatchTouchEvent(ev);
                }
            };
            GradientDrawable shape = new GradientDrawable();
            float r = 16 * screen.d;
            shape.setCornerRadii(new float[] {r, r, r, r, 0, 0, 0, 0});
            shape.setColor(bg != null && bg[3] > 0 ? Frames.color(bg) : screen.host.background());
            frame.setBackground(shape);
            frame.setClipToOutline(true);
            // The grabber, as on a bottom sheet.
            View grab = new View(c);
            GradientDrawable g = new GradientDrawable();
            g.setCornerRadius(3 * screen.d);
            g.setColor(0x66888888);
            grab.setBackground(g);
            FrameLayout.LayoutParams glp = new FrameLayout.LayoutParams((int) (36 * screen.d), (int) (5 * screen.d), Gravity.CENTER_HORIZONTAL | Gravity.TOP);
            glp.topMargin = (int) (6 * screen.d);
            frame.addView(scroll, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
            frame.addView(grab, glp);
            dialog.setContentView(frame);
            Window win = dialog.getWindow();
            if (win != null) {
                win.setBackgroundDrawable(new ColorDrawable(Color.TRANSPARENT));
                win.setGravity(Gravity.BOTTOM);
                win.setLayout(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
                win.setWindowAnimations(android.R.style.Animation_InputMethod);
                win.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE);
            }
            dialog.setCanceledOnTouchOutside(true);
            dialog.setOnDismissListener(di -> {
                if (closing) return;
                forget(box.key);
                screen.send(node, "dismiss");
            });
            size(w, h);
        }

        void size(double w, double h) {
            box.contentW = (int) Math.round(w * screen.d);
            box.contentH = (int) Math.round(h * screen.d);
            int max = (int) (screen.getHeight() * 0.9);
            ViewGroup.LayoutParams lp = scroll.getLayoutParams();
            int want = Math.min(box.contentH, max > 0 ? max : box.contentH);
            if (lp.height != want) {
                lp.height = want;
                scroll.setLayoutParams(lp);
            }
            box.requestLayout();
        }
    }

    void layer(Patch p) {
        if (p.k == null) return;
        String key = p.k;
        String kind = p.title == null ? "" : p.title;
        switch (kind) {
            case "alert": {
                if (alerts.containsKey(key)) return;
                AlertDialog a = alert(key, p.arg);
                if (a == null) return;
                alerts.put(key, a);
                a.show();
                return;
            }
            case "sheet": {
                Sheet s = sheets.get(key);
                if (s != null) {
                    s.size(p.w, p.h);
                    return;
                }
                s = new Sheet(key, p.n, p.w, p.h, p.bg);
                sheets.put(key, s);
                screen.views.put(key, s.box);
                s.dialog.show();
                return;
            }
            default: {
                View v = screen.views.get(key);
                Box b = v instanceof Box ? (Box) v : new Box(screen.getContext());
                b.key = key;
                b.node = p.n;
                b.dismissOutside = "dismiss".equals(p.type);
                b.passOutside = "outside".equals(p.type);
                b.noHit = "pass".equals(p.type);
                Frames.set(b, p.dx, p.dy, p.w, p.h, screen.d);
                if (b.getParent() == null) {
                    overlay(p.p).add(b, overlay(p.p).getChildCount());
                    screen.views.put(key, b);
                }
            }
        }
    }

    void unlayer(Patch p) {
        if (p.k == null) return;
        AlertDialog a = alerts.remove(p.k);
        if (a != null) {
            if (a.isShowing()) a.dismiss();
            return;
        }
        Sheet s = sheets.get(p.k);
        if (s != null) {
            s.closing = true;
            if (s.dialog.isShowing()) s.dialog.dismiss();
        }
        forget(p.k);
    }

    /** closeAll closes the screen's sheets and alerts, which are windows
     * of their own: the router left the screen, and its dialogs went with
     * its page, as in a browser. */
    void closeAll() {
        for (AlertDialog a : alerts.values()) {
            if (a.isShowing()) a.dismiss();
        }
        alerts.clear();
        for (String key : new java.util.ArrayList<>(sheets.keySet())) {
            Sheet s = sheets.get(key);
            s.closing = true;
            if (s.dialog.isShowing()) s.dialog.dismiss();
            forget(key);
        }
    }

    private void forget(String key) {
        sheets.remove(key);
        View v = screen.views.get(key);
        if (v == null) return;
        screen.drop(v);
        if (v.getParent() instanceof AbsLayout) ((AbsLayout) v.getParent()).remove(v);
        else if (v.getParent() instanceof ViewGroup) ((ViewGroup) v.getParent()).removeView(v);
        screen.views.remove(key);
    }

    /** tapAlert taps the button titled text of an alert the screen
     * shows, for a script: the alert closes and the button's element gets
     * the click. It returns what is missing, or null. */
    String tapAlert(String text) {
        if (alerts.isEmpty()) return "no alert";
        for (AlertDialog a : new ArrayList<>(alerts.values())) {
            if (!a.isShowing()) continue;
            for (int which : new int[] {AlertDialog.BUTTON_POSITIVE, AlertDialog.BUTTON_NEGATIVE, AlertDialog.BUTTON_NEUTRAL}) {
                android.widget.Button b = a.getButton(which);
                if (b != null && b.isEnabled() && b.getVisibility() == View.VISIBLE && text.equalsIgnoreCase(b.getText().toString())) {
                    b.performClick();
                    return null;
                }
            }
        }
        return "no enabled button " + text + " in the alert";
    }

    /** windows returns the root views of the sheets and alerts shown,
     * which are windows of their own (script steps expect and absent). */
    List<View> windows() {
        List<View> out = new ArrayList<>();
        for (Sheet sh : sheets.values()) {
            if (sh.dialog.isShowing() && sh.dialog.getWindow() != null) out.add(sh.dialog.getWindow().getDecorView());
        }
        for (AlertDialog a : alerts.values()) {
            if (a.isShowing() && a.getWindow() != null) out.add(a.getWindow().getDecorView());
        }
        return out;
    }

    /** trapModal hides what is behind the screen's topmost modal dialog
     * from TalkBack, or shows it all again when there is none; it reports
     * whether there is one. */
    boolean trapModal() {
        View modal = null;
        if (overlay != null) {
            for (int i = overlay.getChildCount() - 1; i >= 0 && modal == null; i--) {
                View c = overlay.getChildAt(i);
                if (c.getVisibility() == View.VISIBLE && hasModal(c)) modal = c;
            }
        }
        if (modal == null && !trapped) return false;
        trapped = modal != null;
        int hide = View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS, auto = View.IMPORTANT_FOR_ACCESSIBILITY_AUTO;
        imp(screen.pageScroll, trapped ? hide : auto);
        if (screen.header != null) imp(screen.header, trapped ? hide : auto);
        if (overlay != null) {
            for (int i = 0; i < overlay.getChildCount(); i++) {
                View c = overlay.getChildAt(i);
                if (c != modal) imp(c, trapped ? hide : auto);
                else if (c.getImportantForAccessibility() == hide) imp(c, auto);
            }
        }
        return trapped;
    }

    private boolean trapped;

    private static void imp(View v, int mode) {
        if (v.getImportantForAccessibility() != mode) v.setImportantForAccessibility(mode);
    }

    /** hasModal reports whether v or a view in it is a modal dialog's. */
    private static boolean hasModal(View v) {
        if (v.getAccessibilityDelegate() instanceof A11y.Node) {
            Spec s = ((A11y.Node) v.getAccessibilityDelegate()).spec;
            if (s != null && (s.ax & A11y.MODAL) != 0) return true;
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                View c = g.getChildAt(i);
                if (c.getVisibility() == View.VISIBLE && hasModal(c)) return true;
            }
        }
        return false;
    }

    /** The overlay for popovers in parent: a sheet's, or the screen's. */
    private AbsLayout overlay(String parent) {
        if (parent != null && !parent.isEmpty()) {
            Sheet s = sheets.get(parent);
            if (s != null) return s.box;
        }
        if (overlay == null) {
            overlay = new Overlay(screen.getContext());
            screen.addView(overlay, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
            overlay.setTranslationY(screen.headerShown());
        }
        return overlay;
    }

    /** alert makes the system's alert of a layer's JSON (layers.go). */
    private AlertDialog alert(String key, String json) {
        String title = null, message = null;
        List<String[]> actions = new ArrayList<>();
        try {
            JsonReader r = new JsonReader(new StringReader(json == null ? "{}" : json));
            r.beginObject();
            while (r.hasNext()) {
                String name = r.nextName();
                switch (name) {
                    case "title": title = r.nextString(); break;
                    case "message": message = r.nextString(); break;
                    case "actions":
                        r.beginArray();
                        while (r.hasNext()) {
                            String[] a = {"", "0", "", ""};
                            r.beginObject();
                            while (r.hasNext()) {
                                switch (r.nextName()) {
                                    case "s": a[0] = r.nextString(); break;
                                    case "n": a[1] = String.valueOf(r.nextInt()); break;
                                    case "role": a[2] = r.nextString(); break;
                                    case "off": a[3] = r.nextBoolean() ? "1" : ""; break;
                                    default: r.skipValue();
                                }
                            }
                            r.endObject();
                            actions.add(a);
                        }
                        r.endArray();
                        break;
                    default: r.skipValue();
                }
            }
            r.endObject();
        } catch (Exception e) {
            return null;
        }
        AlertDialog.Builder b = new AlertDialog.Builder(screen.host.themed(), screen.host.dialogTheme());
        if (title != null) b.setTitle(title);
        if (message != null) b.setMessage(message);
        b.setCancelable(false);
        // Android has a positive and a negative button: cancel is the
        // negative, the last other action the positive.
        String[] cancel = null, ok = null, other = null;
        for (String[] a : actions) {
            if (a[2].equals("cancel")) cancel = a;
            else if (ok == null) ok = a;
            else {
                other = ok;
                ok = a;
            }
        }
        if (cancel != null) {
            final String[] a = cancel;
            b.setNegativeButton(a[0], (d, w) -> click(key, a));
        }
        if (ok != null) {
            final String[] a = ok;
            b.setPositiveButton(a[0], (d, w) -> click(key, a));
        }
        if (other != null) {
            final String[] a = other;
            b.setNeutralButton(a[0], (d, w) -> click(key, a));
        }
        AlertDialog dlg = b.create();
        final String[] dest = ok != null && ok[2].equals("destructive") ? ok : null;
        final String[] okA = ok, cancelA = cancel;
        dlg.setOnShowListener(di -> {
            screen.host.tintButtons(dlg);
            if (dest != null) dlg.getButton(AlertDialog.BUTTON_POSITIVE).setTextColor(0xFFD32F2F);
            if (okA != null && okA[3].equals("1")) dlg.getButton(AlertDialog.BUTTON_POSITIVE).setEnabled(false);
            if (cancelA != null && cancelA[3].equals("1")) dlg.getButton(AlertDialog.BUTTON_NEGATIVE).setEnabled(false);
        });
        return dlg;
    }

    private void click(String key, String[] action) {
        alerts.remove(key);
        screen.send(Integer.parseInt(action[1]), "click");
    }

    /** spin turns a view once every seconds (0 stops), as a CSS
     * spinner's rotate animation does. */
    static void spin(View v, double seconds) {
        Object tag = v.getTag(R_SPIN);
        ObjectAnimator a = tag instanceof ObjectAnimator ? (ObjectAnimator) tag : null;
        if (seconds <= 0) {
            if (a != null) {
                a.cancel();
                v.setRotation(0);
                v.setTag(R_SPIN, null);
            }
            return;
        }
        long ms = Math.round(seconds * 1000);
        if (a != null && a.getDuration() == ms) return;
        if (a != null) a.cancel();
        a = ObjectAnimator.ofFloat(v, View.ROTATION, 0f, 360f);
        a.setDuration(ms);
        a.setRepeatCount(ValueAnimator.INFINITE);
        a.setInterpolator(new LinearInterpolator());
        a.start();
        v.setTag(R_SPIN, a);
    }

    /** The tag key of a view's spin animator. */
    static final int R_SPIN = 0x7e7e0001;
}
