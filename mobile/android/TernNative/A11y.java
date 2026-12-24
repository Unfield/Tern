package land.tern.host;

import android.os.Bundle;
import android.view.View;
import android.view.ViewGroup;
import android.view.accessibility.AccessibilityNodeInfo;
import android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction;
import android.widget.EditText;

import java.util.ArrayList;
import java.util.List;

/**
 * Accessibility: what TalkBack reads of a view, from the role, name,
 * states and value Go computes for its element (mobile/a11y.go, ADR
 * 0037). Every view gets a Node delegate that fills in its
 * AccessibilityNodeInfo; a box that is one element (a button, a row of
 * text) hides its children, so its text is read once.
 */
final class A11y {
    // mobile.View.AX's bits.
    static final int ELEMENT = 1, HIDDEN = 2, MODAL = 4, CHECKED = 8, MIXED = 16, SELECTED = 32,
            EXPANDED = 64, COLLAPSED = 128, PRESSED = 256, TOGGLE = 512, DISABLED = 1024, INVALID = 2048,
            REQUIRED = 4096, CURRENT = 8192, ADJUSTABLE = 16384, VERTICAL = 32768, LANDMARK = 65536;

    private A11y() {}

    /** The ids of a reordered row's custom actions (Spec.mv), from MOVE. */
    static final int MOVE = 0x7e0f0201;

    /** moves reads Spec.mv: {move, label} pairs. */
    static String[][] moves(Spec s) {
        if (s.mv == null || s.mv.isEmpty()) return new String[0][];
        List<String[]> out = new ArrayList<>();
        for (String l : s.mv.split("\n")) {
            String[] f = l.split("\t", 2);
            if (f.length == 2) out.add(f);
        }
        return out.toArray(new String[0][]);
    }

    /** action does the custom action labeled name of v (a reordered
     * row's Move up), as TalkBack's actions menu does: false when v has none. */
    static boolean action(View v, String name) {
        AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
        for (AccessibilityAction a : info.getActionList()) {
            if (a.getLabel() != null && a.getLabel().toString().equals(name)) return v.performAccessibilityAction(a.getId(), null);
        }
        return false;
    }

    /** apply gives v what TalkBack reads of s. Views are reused, so it
     * sets everything each time. */
    static void apply(TernScreen screen, View v, Spec s) {
        int ax = s.ax;
        boolean hidden = (ax & HIDDEN) != 0;
        Node n = v.getAccessibilityDelegate() instanceof Node ? (Node) v.getAccessibilityDelegate() : null;
        if (n == null) {
            n = new Node();
            v.setAccessibilityDelegate(n);
        }
        n.screen = screen;
        n.spec = s;
        if (v instanceof TernLabel) {
            // A run of text: read unless part of an element or a label
            // read as its field's name.
            String t = s.s == null ? "" : s.s.trim();
            imp(v, hidden ? View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS
                    : t.isEmpty() ? View.IMPORTANT_FOR_ACCESSIBILITY_NO : View.IMPORTANT_FOR_ACCESSIBILITY_YES);
            return;
        }
        if (hidden) {
            imp(v, View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS);
            if (v instanceof AbsLayout) ((AbsLayout) v).leaf = false;
            return;
        }
        boolean element = (ax & ELEMENT) != 0;
        String label = s.a11y == null ? "" : s.a11y;
        if (v instanceof AbsLayout && !(v instanceof Scroller)) {
            AbsLayout b = (AbsLayout) v;
            b.leaf = element;
            imp(v, element ? View.IMPORTANT_FOR_ACCESSIBILITY_YES : View.IMPORTANT_FOR_ACCESSIBILITY_AUTO);
            v.setScreenReaderFocusable(element);
            CharSequence cd = element && !label.isEmpty() ? label : null;
            if (!same(v.getContentDescription(), cd)) v.setContentDescription(cd);
        } else if (v instanceof EditText) {
            imp(v, View.IMPORTANT_FOR_ACCESSIBILITY_YES);
        } else if (v instanceof TernImage || v instanceof TernCheck || v instanceof TernSelect || v instanceof TernDate) {
            imp(v, View.IMPORTANT_FOR_ACCESSIBILITY_YES);
            CharSequence cd = label.isEmpty() ? null : label;
            if (!same(v.getContentDescription(), cd)) v.setContentDescription(cd);
        } else if (v instanceof TernSwitch || v instanceof TernSlider) {
            imp(v, View.IMPORTANT_FOR_ACCESSIBILITY_YES);
            CharSequence cd = label.isEmpty() ? null : label;
            if (!same(v.getContentDescription(), cd)) v.setContentDescription(cd);
        }
    }

    private static void imp(View v, int mode) {
        if (v.getImportantForAccessibility() != mode) v.setImportantForAccessibility(mode);
    }

    private static boolean same(CharSequence a, CharSequence b) {
        return a == null ? b == null : b != null && a.toString().contentEquals(b);
    }

    /** focus moves TalkBack's focus to v, or the first element in it. */
    static void focus(View v) {
        View t = first(v);
        (t == null ? v : t).post(() -> (t == null ? v : t).performAccessibilityAction(AccessibilityNodeInfo.ACTION_ACCESSIBILITY_FOCUS, null));
    }

    private static View first(View v) {
        if (v.getVisibility() != View.VISIBLE) return null;
        int imp = v.getImportantForAccessibility();
        if (imp == View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS) return null;
        if (imp == View.IMPORTANT_FOR_ACCESSIBILITY_YES && (!(v instanceof ViewGroup) || v instanceof AbsLayout && ((AbsLayout) v).leaf)) {
            return v;
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            List<View> kids = new ArrayList<>();
            for (int i = 0; i < g.getChildCount(); i++) kids.add(g.getChildAt(i));
            // Reading order: top to bottom, then left to right.
            kids.sort((a, b) -> a.getTop() != b.getTop() ? Integer.compare(a.getTop(), b.getTop()) : Integer.compare(a.getLeft(), b.getLeft()));
            for (View c : kids) {
                View f = first(c);
                if (f != null) return f;
            }
        }
        return null;
    }

    /** dump describes what TalkBack reads under v, one node a line: its
     * text, class, state and hint (the dev host's ax step). */
    static String dump(View v) {
        StringBuilder b = new StringBuilder();
        dump(v, b);
        if (android.os.Build.VERSION.SDK_INT >= 34) {
            List<String> marks = new ArrayList<>();
            landmarks(v, marks);
            if (!marks.isEmpty()) b.append("landmarks: ").append(String.join(" | ", marks)).append('\n');
        }
        return b.toString();
    }

    /** landmarks lists the container titles under v (Android 14 and later). */
    private static void landmarks(View v, List<String> out) {
        if (v.getVisibility() != View.VISIBLE) return;
        // A web view's page is the page's own (TernWeb): not the app's.
        if (v instanceof android.webkit.WebView) return;
        if (android.os.Build.VERSION.SDK_INT >= 34) {
            AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
            CharSequence t = info.getContainerTitle();
            if (t != null && t.length() > 0) out.add(t.toString());
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) landmarks(g.getChildAt(i), out);
        }
    }

    private static void dump(View v, StringBuilder b) {
        if (v.getVisibility() != View.VISIBLE) return;
        // A web view's page is the page's own (TernWeb): not the app's.
        if (v instanceof android.webkit.WebView) return;
        if (v.getImportantForAccessibility() == View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS) return;
        if (v.isImportantForAccessibility() && v.isShown()) {
            AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
            CharSequence text = info.getContentDescription() != null ? info.getContentDescription() : info.getText();
            if (text != null && text.length() > 0 || info.isHeading() || info.getStateDescription() != null) {
                b.append('"').append(text == null ? "" : text).append('"');
                if (info.getClassName() != null) b.append(" <").append(info.getClassName()).append('>');
                if (info.isHeading()) b.append(" [heading]");
                if (info.getStateDescription() != null) b.append(" state=").append(info.getStateDescription());
                if (info.getHintText() != null) b.append(" hint=").append(info.getHintText());
                b.append('\n');
            }
            if (v instanceof AbsLayout && ((AbsLayout) v).leaf) return;
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) dump(g.getChildAt(i), b);
        }
    }

    /** reads reports whether TalkBack reads text under v: a node's text,
     * content description, state or hint contains it (script steps expect and
     * absent). */
    static boolean reads(View v, String text) {
        if (v.getVisibility() != View.VISIBLE) return false;
        // A web view's page is the page's own (TernWeb): not the app's.
        if (v instanceof android.webkit.WebView) return false;
        if (v.getImportantForAccessibility() == View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS) return false;
        if (v.isShown()) {
            AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
            for (CharSequence c : new CharSequence[] {info.getContentDescription(), info.getText(), info.getStateDescription(), info.getHintText()}) {
                if (c != null && c.toString().contains(text)) return true;
            }
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                if (reads(g.getChildAt(i), text)) return true;
            }
        }
        return false;
    }

    /** find returns the view under v TalkBack reads as label. */
    static View find(View v, String label) {
        if (v.getVisibility() != View.VISIBLE) return null;
        // A web view's page is the page's own (TernWeb): not the app's.
        if (v instanceof android.webkit.WebView) return null;
        AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
        CharSequence cd = info.getContentDescription();
        if (cd != null && cd.toString().equals(label) && v.isImportantForAccessibility()) return v;
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                View f = find(g.getChildAt(i), label);
                if (f != null) return f;
            }
        }
        return null;
    }

    /** findLabeled returns the view under v whose content description,
     * text or hint is label (a field read by its placeholder), or null. */
    static View findLabeled(View v, String label) {
        if (v.getVisibility() != View.VISIBLE || v instanceof android.webkit.WebView) return null;
        AccessibilityNodeInfo info = v.createAccessibilityNodeInfo();
        for (CharSequence c : new CharSequence[] {info.getContentDescription(), info.getHintText(), info.getText()}) {
            if (c != null && c.toString().equals(label)) return v;
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                View f = findLabeled(g.getChildAt(i), label);
                if (f != null) return f;
            }
        }
        return null;
    }

    /** A landmark's name without one of its own: its role, as browsers' screen readers say it. */
    static String landmarkName(String role) {
        switch (role) {
            case "contentinfo": return "content information";
            default: return role;
        }
    }

    /** Node fills in a view's AccessibilityNodeInfo from its spec. */
    static final class Node extends View.AccessibilityDelegate {
        TernScreen screen;
        Spec spec;

        @Override
        public void onInitializeAccessibilityNodeInfo(View host, AccessibilityNodeInfo info) {
            super.onInitializeAccessibilityNodeInfo(host, info);
            Spec s = spec;
            if (s == null || host instanceof TernLabel) return;
            int ax = s.ax;
            String role = s.role == null ? "" : s.role;
            String cls = className(role, ax, host);
            if (cls != null) info.setClassName(cls);
            // TalkBack reads this extra as the role (AndroidX sets it too).
            if (role.equals("link")) info.getExtras().putCharSequence("AccessibilityNodeInfo.roleDescription", "link");
            if (role.equals("heading")) info.setHeading(true);
            // TalkBack has no landmark navigation in native views; from
            // Android 14 a landmark's name is its container title, which
            // TalkBack says when its focus moves into it.
            if ((ax & LANDMARK) != 0 && android.os.Build.VERSION.SDK_INT >= 34) {
                String name = s.a11y != null && !s.a11y.isEmpty() ? s.a11y : landmarkName(role);
                info.setContainerTitle(name);
            }
            boolean checkable = (ax & TOGGLE) != 0 || role.equals("checkbox") || role.equals("switch") || role.equals("radio")
                    || role.equals("menuitemcheckbox") || role.equals("menuitemradio");
            if (checkable && !(host instanceof TernSwitch)) {
                info.setCheckable(true);
                info.setChecked((ax & (CHECKED | PRESSED)) != 0);
            }
            if ((ax & SELECTED) != 0) info.setSelected(true);
            if ((ax & DISABLED) != 0) info.setEnabled(false);
            if ((ax & INVALID) != 0) info.setContentInvalid(true);
            List<String> state = new ArrayList<>();
            if ((ax & MIXED) != 0) state.add("partially checked");
            if ((ax & CURRENT) != 0) state.add("current");
            if ((ax & REQUIRED) != 0) state.add("required");
            // AccessibilityNodeInfo has no heading level: TalkBack reads it
            // as the state, before "Heading".
            if (role.equals("heading") && s.lv > 0) state.add("level " + s.lv);
            boolean range = s.ar != null && !s.ar.isEmpty();
            if (s.av != null && !s.av.isEmpty() && !(host instanceof EditText)) state.add(0, s.av);
            if (!state.isEmpty()) info.setStateDescription(String.join(", ", state));
            if (s.ad != null && !s.ad.isEmpty()) {
                if ((ax & INVALID) != 0 && host instanceof EditText) info.setError(s.ad);
                else info.setHintText(s.ad);
            }
            if (host instanceof EditText && s.a11y != null && !s.a11y.isEmpty()) {
                // A field's name: TalkBack reads the hint text as it.
                String ph = s.ph == null ? "" : s.ph;
                info.setHintText(ph.isEmpty() || ph.equals(s.a11y) ? s.a11y : s.a11y + ", " + ph);
                if (s.ad != null && !s.ad.isEmpty() && (ax & INVALID) == 0) info.setHintText(info.getHintText() + ". " + s.ad);
            }
            if (range && !(host instanceof TernSlider)) {
                String[] r = s.ar.split(" ");
                if (r.length == 3) {
                    try {
                        info.setRangeInfo(AccessibilityNodeInfo.RangeInfo.obtain(AccessibilityNodeInfo.RangeInfo.RANGE_TYPE_FLOAT,
                                Float.parseFloat(r[0]), Float.parseFloat(r[1]), Float.parseFloat(r[2])));
                    } catch (NumberFormatException ignored) {
                    }
                }
            }
            if (s.as != null && !s.as.isEmpty()) {
                String[] r = s.as.split(" ");
                try {
                    int pos = Integer.parseInt(r[0]), size = r.length > 1 ? Integer.parseInt(r[1]) : 0;
                    if (pos == 0) {
                        info.setCollectionInfo(AccessibilityNodeInfo.CollectionInfo.obtain(size, 1, false));
                    } else {
                        info.setCollectionItemInfo(AccessibilityNodeInfo.CollectionItemInfo.obtain(pos - 1, 1, 0, 1, false, (ax & SELECTED) != 0));
                    }
                } catch (NumberFormatException ignored) {
                }
            }
            if ((ax & EXPANDED) != 0) {
                info.addAction(AccessibilityAction.ACTION_COLLAPSE);
                state.add(0, "expanded");
                info.setStateDescription(String.join(", ", state));
            } else if ((ax & COLLAPSED) != 0) {
                info.addAction(AccessibilityAction.ACTION_EXPAND);
                state.add(0, "collapsed");
                info.setStateDescription(String.join(", ", state));
            }
            // A row in reorder mode: its moves (Move up, …) as custom actions.
            String[][] moves = moves(s);
            for (int i = 0; i < moves.length; i++) info.addAction(new AccessibilityAction(MOVE + i, moves[i][1]));
            if ((ax & ADJUSTABLE) != 0) {
                info.addAction(AccessibilityAction.ACTION_SCROLL_FORWARD);
                info.addAction(AccessibilityAction.ACTION_SCROLL_BACKWARD);
                // TalkBack adjusts a SeekBar with a range by setting its
                // progress where the node offers it (and Voice Access
                // sets values): it moves by arrow keys too.
                if (range && !(host instanceof TernSlider)) info.addAction(AccessibilityAction.ACTION_SET_PROGRESS);
            }
        }

        @Override
        public boolean performAccessibilityAction(View host, int action, Bundle args) {
            Spec s = spec;
            if (s != null && screen != null && s.n != 0) {
                int ax = s.ax;
                if ((ax & ADJUSTABLE) != 0 && (action == AccessibilityNodeInfo.ACTION_SCROLL_FORWARD || action == AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD)) {
                    boolean up = action == AccessibilityNodeInfo.ACTION_SCROLL_FORWARD;
                    screen.key(s.n, arrow(ax, up));
                    afterAdjust(host);
                    return true;
                }
                if ((ax & ADJUSTABLE) != 0 && action == android.R.id.accessibilityActionSetProgress && args != null) {
                    // Arrow keys until the value reaches the one asked
                    // for, as a keyboard user would press them.
                    float want = args.getFloat(AccessibilityNodeInfo.ACTION_ARGUMENT_PROGRESS_VALUE, Float.NaN);
                    float now = now(s);
                    if (Float.isNaN(want) || Float.isNaN(now)) return false;
                    boolean up = want > now;
                    for (int i = 0; i < 1000 && (up ? now < want : now > want); i++) {
                        screen.key(s.n, arrow(ax, up));
                        float next = now(spec);
                        if (Float.isNaN(next) || next == now) break;
                        now = next;
                    }
                    afterAdjust(host);
                    return true;
                }
                String[][] moves = moves(s);
                if (action >= MOVE && action < MOVE + moves.length) {
                    screen.host.send(s.n, "reorder", "{\"move\":\"" + moves[action - MOVE][0] + "\"}");
                    // TalkBack stays on the row, in its new place.
                    host.post(() -> host.performAccessibilityAction(AccessibilityNodeInfo.ACTION_ACCESSIBILITY_FOCUS, null));
                    return true;
                }
                if ((action == AccessibilityNodeInfo.ACTION_EXPAND && (ax & COLLAPSED) != 0)
                        || (action == AccessibilityNodeInfo.ACTION_COLLAPSE && (ax & EXPANDED) != 0)) {
                    if (host.isClickable()) return host.performClick();
                    screen.send(s.n, "click");
                    return true;
                }
            }
            return super.performAccessibilityAction(host, action, args);
        }
    }

    private static String arrow(int ax, boolean up) {
        return (ax & VERTICAL) != 0 ? (up ? "ArrowUp" : "ArrowDown") : (up ? "ArrowRight" : "ArrowLeft");
    }

    /** now is a slider's value from its range ("min max now"). */
    private static float now(Spec s) {
        if (s == null || s.ar == null) return Float.NaN;
        String[] r = s.ar.split(" ");
        try {
            return r.length == 3 ? Float.parseFloat(r[2]) : Float.NaN;
        } catch (NumberFormatException e) {
            return Float.NaN;
        }
    }

    /** afterAdjust tells TalkBack the slider's value changed, so it reads
     * the new value and draws its focus where the slider now is. */
    private static void afterAdjust(View host) {
        host.sendAccessibilityEvent(android.view.accessibility.AccessibilityEvent.TYPE_VIEW_SCROLLED);
        android.view.accessibility.AccessibilityEvent e = android.view.accessibility.AccessibilityEvent.obtain(
                android.view.accessibility.AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED);
        e.setContentChangeTypes(android.view.accessibility.AccessibilityEvent.CONTENT_CHANGE_TYPE_STATE_DESCRIPTION);
        host.sendAccessibilityEventUnchecked(e);
    }

    /** className is the Android widget TalkBack announces for a role. */
    private static String className(String role, int ax, View host) {
        if (host instanceof EditText || host instanceof TernSwitch || host instanceof TernSlider) return null;
        switch (role) {
            case "button":
                return (ax & TOGGLE) != 0 ? "android.widget.ToggleButton" : "android.widget.Button";
            case "link":
                return "android.widget.Button"; // and the role description "link"
            case "checkbox":
            case "menuitemcheckbox":
                return "android.widget.CheckBox";
            case "switch":
                return "android.widget.Switch";
            case "radio":
            case "menuitemradio":
                return "android.widget.RadioButton";
            case "slider":
                return "android.widget.SeekBar";
            case "progressbar":
                return "android.widget.ProgressBar";
            case "img":
            case "image":
                return "android.widget.ImageView";
            case "tab":
                return "android.app.ActionBar$Tab";
            case "tablist":
                return "android.widget.TabWidget";
            case "combobox":
                return "android.widget.Spinner";
            case "textbox":
            case "searchbox":
                return "android.widget.EditText";
            case "list":
            case "listbox":
            case "menu":
            case "menubar":
                return "android.widget.ListView";
            case "dialog":
            case "alertdialog":
                return "android.app.Dialog";
            default:
                return host instanceof TernImage ? "android.widget.ImageView" : null;
        }
    }
}
