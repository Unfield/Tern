package land.tern.host;

import android.app.DatePickerDialog;
import android.app.TimePickerDialog;
import android.content.Context;
import android.content.res.ColorStateList;
import android.text.Editable;
import android.text.TextWatcher;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.Menu;
import android.view.MenuItem;
import android.view.View;
import android.view.ViewGroup;
import android.view.inputmethod.BaseInputConnection;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.PopupMenu;
import android.widget.ScrollView;
import android.widget.SeekBar;
import android.widget.TextView;

import java.util.ArrayList;
import java.util.Calendar;
import java.util.Collections;
import java.util.Date;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** One screen: a page of the app, with its own views. */
public final class TernScreen extends FrameLayout {
    public final int id;
    String url = "";
    /** The tab whose stack the screen is in. */
    int tabIndex;
    String title = "";
    /** The bar's items, and their nodes by their text (bar:Text). */
    List<BarSpec> bar = new ArrayList<>();
    String barKey = "";
    final Map<String, Integer> barNodes = new HashMap<>();
    /** The search field in the bar (data-native-search): its input's
     * node (0: none), placeholder, accessible name and value. */
    int searchNode;
    String searchHint = "", searchLabel = "", searchValue = "";

    final PageScroll pageScroll;
    final AbsLayout page;
    final Map<String, View> views = new HashMap<>();
    final TernHost host;
    final float d;
    /** The items of the last context menu a long press opened, for
     * scripts' item step, and the palette popup on screen, if any. */
    List<String> lastMenu = new ArrayList<>();
    Gestures.MenuPopup menuPopup;

    private final Map<String, ArrayList<View>> pool = new HashMap<>();
    private final Map<Integer, float[]> reported = new HashMap<>();
    private final Map<Integer, View> moving = new HashMap<>();
    private boolean applying;
    /** The page's background, 0 for the scheme's. */
    private int pageBg;
    /** The row whose swipe actions show. */
    Gestures.Row openSwipe;
    /** The row being dragged by its handle (Reorder). */
    Reorder.Drag reorderDrag;
    /** The top layer: popovers over the page, sheets and alerts (Layers). */
    final Layers layers;

    TernScreen(Context c, TernHost host, int id) {
        super(c);
        this.host = host;
        this.id = id;
        d = c.getResources().getDisplayMetrics().density;
        pageScroll = new PageScroll(c);
        pageScroll.refresher.fire = this::refresh;
        pageScroll.refresher.color(host.accent());
        pageScroll.setFillViewport(false);
        pageScroll.setClipToPadding(false);
        page = new AbsLayout(c);
        page.kind = "page";
        page.contentW = 0;
        page.contentH = 0;
        pageScroll.addView(page, new ScrollView.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        addView(pageScroll, new LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT));
        // A page that now fits, or scroll views placed anew: those that
        // end at its bottom may run on under the navigation bar.
        pageScroll.addOnLayoutChangeListener((v, l, t, r, b, ol, ot, or, ob) -> host.fitEdgesSoon());
        page.addOnLayoutChangeListener((v, l, t, r, b, ol, ot, or, ob) -> host.fitEdgesSoon());
        pageScroll.setOnScrollChangeListener((v, x, y, ox, oy) -> {
            followHeader();
            scrolled(0, v);
            if ((y > 0) != (oy > 0)) host.topEdge(this);
        });
        setBackgroundColor(host.background());
        layers = new Layers(this);
    }

    // The large title: a stack's first screen with a title shows it big
    // above the page, in the page scroll's top padding, and it scrolls away
    // under the bar as the page scrolls, where the bar's own title takes
    // over (TernHost.followTitle), as a large top app bar collapses. The
    // padding keeps the page's viewport (Go's layout) the same size, so
    // collapsing lays nothing out again: Go sees the page's offset less the
    // header's height (pageY).

    /** The large title's view, or null while the screen has none. */
    TextView header;

    /** largeTitle shows title as the screen's large title; null hides it. */
    void largeTitle(String title) {
        if (title == null || title.isEmpty()) {
            if (header == null) return;
            int top = headerHeight();
            removeView(header);
            header = null;
            pagePadding();
            if (pageScroll.getScrollY() > 0) pageScroll.scrollBy(0, -Math.min(top, pageScroll.getScrollY()));
            followHeader();
            return;
        }
        if (header == null) {
            header = new TextView(getContext());
            header.setSingleLine(true);
            header.setEllipsize(android.text.TextUtils.TruncateAt.END);
            header.setTextSize(android.util.TypedValue.COMPLEX_UNIT_SP, 30);
            header.setTypeface(android.graphics.Typeface.create(android.graphics.Typeface.DEFAULT, 700, false));
            header.setGravity(android.view.Gravity.BOTTOM | android.view.Gravity.START);
            header.setPadding(Math.round(16 * d), 0, Math.round(16 * d), Math.round(6 * d));
            header.setAccessibilityHeading(true);
            addView(header, indexOfChild(pageScroll) + 1, new LayoutParams(LayoutParams.MATCH_PARENT, Math.round(HEADER * d)));
            pagePadding();
        }
        header.setTextColor(host.titleColor());
        if (!title.contentEquals(header.getText())) header.setText(title);
        followHeader();
    }

    /** The large title's height, in dp. */
    static final float HEADER = 56;

    int headerHeight() { return header == null ? 0 : Math.round(HEADER * d); }

    private int keyboardPx;

    private void pagePadding() {
        int top = headerHeight();
        if (pageScroll.getPaddingTop() != top || pageScroll.getPaddingBottom() != keyboardPx) {
            pageScroll.setPadding(0, top, 0, keyboardPx);
        }
    }

    /** headerShown is how much of the large title shows, in pixels. */
    int headerShown() {
        return Math.max(0, headerHeight() - pageScroll.getScrollY());
    }

    /** followHeader moves the large title with the page, and the popovers'
     * overlay with the page's viewport. */
    void followHeader() {
        int shown = headerShown();
        if (header != null) header.setTranslationY(-pageScroll.getScrollY());
        if (layers.overlay != null) layers.overlay.setTranslationY(shown);
        if (host.shownScreen() == this) host.followTitle(this);
    }

    /** pageY is the page scroll's offset as Go counts it: from the top of
     * the page, below the large title. */
    int pageY(int scrollY) { return Math.max(0, scrollY - headerHeight()); }

    /** scrollY is where the page scroll goes for Go's offset y (pixels):
     * the top shows the large title again. */
    int scrollY(int y) { return y <= 0 ? 0 : y + headerHeight(); }

    /** The views of the screen. */
    public Map<String, View> views() { return views; }

    /** keyboard makes room under the page for the keyboard, px high. Go
     * scrolls the focused field into view (TernHost.keyboard). */
    void keyboard(int px) {
        if (keyboardPx == px) return;
        keyboardPx = px;
        pagePadding();
    }

    // Scrolling tells Go when a scroll view has moved far enough that other
    // rows come into view, and once more when it stops.

    private final Runnable settle = this::settle;

    private void settle() {
        for (Map.Entry<Integer, View> e : new ArrayList<>(moving.entrySet())) {
            float[] last = reported.get(e.getKey());
            View sv = e.getValue();
            float x = sv.getScrollX() / d, y = (sv == pageScroll ? pageY(sv.getScrollY()) : sv.getScrollY()) / d;
            if (last == null || last[0] != x || last[1] != y) reportScroll(e.getKey(), x, y);
        }
        moving.clear();
    }

    void scrolled(int node, View sv) {
        restick(sv);
        if (applying) return;
        if (openSwipe != null) closeSwipes(null);
        float x = sv.getScrollX() / d, y = (sv == pageScroll ? pageY(sv.getScrollY()) : sv.getScrollY()) / d;
        float[] last = reported.get(node);
        if (last == null) last = new float[2];
        float step = Math.max(40, Math.min(sv.getWidth(), sv.getHeight()) / d / 4);
        if (Math.abs(y - last[1]) >= step || Math.abs(x - last[0]) >= step) reportScroll(node, x, y);
        moving.put(node, sv);
        removeCallbacks(settle);
        postDelayed(settle, 120);
    }

    void reportScroll(int node, float x, float y) {
        reported.put(node, new float[] {x, y});
        host.scrolled(id, node, x, y);
    }

    // Events.

    void send(int node, String type) { host.send(node, type, null); }

    /** The user's selection in a text field: Go keeps it for selectionStart (mobile/keyboard.go). */
    private void selected(int node, int start, int end) {
        if (node == 0) return;
        try {
            host.send(node, "tern:selection", new org.json.JSONObject().put("start", start).put("end", end).toString());
        } catch (org.json.JSONException ignored) {
        }
    }

    private void send(int node, String type, String key, Object value) {
        host.send(node, type, TernHost.detail(key, value));
    }

    /** key presses and releases a key on node, as a keyboard would (a
     * slider's TalkBack swipe up or down). */
    void key(int node, String key) {
        send(node, "keydown", "key", key);
        send(node, "keyup", "key", key);
    }

    private static boolean composing(EditText t) {
        return BaseInputConnection.getComposingSpanStart(t.getText()) != -1;
    }

    // The navigation bar.

    void showBar(List<BarSpec> items, String key) {
        if (key.equals(barKey)) return;
        bar = items == null ? new ArrayList<>() : items;
        barKey = key;
        barNodes.clear();
        for (BarSpec b : bar) {
            if (b.s != null && b.n != 0) barNodes.put(b.s, b.n);
            if (b.items != null) for (BarSpec it : b.items) if (it.s != null && it.n != 0) barNodes.put(it.s, it.n);
        }
    }

    /** ordered returns the screen's views of a kind, top to bottom. */
    public List<View> ordered(String... kinds) {
        List<View> out = new ArrayList<>();
        List<String> want = java.util.Arrays.asList(kinds);
        for (View v : views.values()) {
            if (v instanceof TernView && want.contains(((TernView) v).kind())) out.add(v);
        }
        final Map<View, int[]> at = new HashMap<>();
        for (View v : out) {
            int[] p = new int[2];
            v.getLocationInWindow(p);
            at.put(v, p);
        }
        Collections.sort(out, (a, b) -> {
            int[] pa = at.get(a), pb = at.get(b);
            return pa[1] != pb[1] ? Integer.compare(pa[1], pb[1]) : Integer.compare(pa[0], pb[0]);
        });
        return out;
    }

    /** tappable returns the button or tappable box around the text, the nth of them. */
    public View tappable(String text, int nth) {
        int seen = 0;
        for (View l : ordered("text")) {
            if (!((TernLabel) l).text.trim().equals(text)) continue;
            View v = l;
            while (v != null && v != page) {
                if (v instanceof TernButton || v instanceof AbsLayout && v.isClickable() || v instanceof TernImage && v.isClickable()) {
                    if (seen == nth) return v;
                    seen++;
                    break;
                }
                v = v.getParent() instanceof View ? (View) v.getParent() : null;
            }
        }
        return null;
    }

    // Patches.

    /** apply applies one patch to this screen's views. */
    void apply(Patch p) {
        closeSwipe(p);
        applying = true;
        try {
            apply1(p);
        } finally {
            applying = false;
        }
    }

    /** The color below the viewport, from the "fill" patch; 0: none. */
    int fill;
    /** The color along the page's top edge, for the bar ("fill" of type top); 0: none. */
    int topFill;

    private void apply1(Patch p) {
        switch (p.op) {
            case "page": {
                page.contentW = (int) Math.round(p.w * d);
                page.contentH = (int) Math.round(p.h * d);
                sizeNow(page);
                pageBg = p.bg != null && p.bg[3] > 0 ? Frames.color(p.bg) : 0;
                setBackgroundColor(pageBg != 0 ? pageBg : host.background());
                pageScroll.refresher.node = p.n;
                // How the page scrolls (overflow-y and overscroll-behavior
                // of <html> and <body>): not at all when hidden, without
                // the stretch past its ends with none.
                pageScroll.locked = "hidden".equals(p.type);
                pageScroll.setOverScrollMode("none".equals(p.type) || pageScroll.locked ? View.OVER_SCROLL_NEVER : View.OVER_SCROLL_IF_CONTENT_SCROLLS);
                break;
            }
            case "fill":
                // What is at the viewport's bottom (a composer): the host
                // paints the navigation bar's area with it. Type top: what
                // the page paints along its top edge, for the toolbar.
                if ("top".equals(p.type)) topFill = p.bg != null && p.bg[3] > 0 ? Frames.color(p.bg) : 0;
                else fill = p.bg != null && p.bg[3] > 0 ? Frames.color(p.bg) : 0;
                break;
            case "refreshed": {
                if (pageScroll.refresher.refreshing == p.n) pageScroll.refresher.end();
                for (View v : views.values()) {
                    if (v instanceof TernScroll && ((TernScroll) v).refresher.refreshing == p.n) ((TernScroll) v).refresher.end();
                }
                break;
            }
            case "offset": {
                // A reload's offsets, and scrolls from script and for the
                // keyboard ("smooth" ones animate).
                int x = (int) Math.round(p.dx * d), y = (int) Math.round(p.dy * d);
                boolean smooth = "smooth".equals(p.type) && android.animation.ValueAnimator.areAnimatorsEnabled();
                if (p.k != null && !p.k.isEmpty()) {
                    View v = views.get(p.k);
                    if (v instanceof Scroller) {
                        if (smooth && v instanceof ScrollView) ((ScrollView) v).smoothScrollTo(x, y);
                        else if (smooth && v instanceof android.widget.HorizontalScrollView) ((android.widget.HorizontalScrollView) v).smoothScrollTo(x, y);
                        else v.scrollTo(x, y);
                        reported.put(((Scroller) v).node(), new float[] {(float) p.dx, (float) p.dy});
                    }
                } else {
                    if (smooth) pageScroll.smoothScrollTo(x, scrollY(y));
                    else pageScroll.scrollTo(x, scrollY(y));
                    reported.put(0, new float[] {(float) p.dx, (float) p.dy});
                }
                break;
            }
            case "del": {
                View v = p.k == null ? null : views.get(p.k);
                if (v != null) {
                    if (p.an != null && !p.an.isEmpty()) {
                        leaveAfter(v, p.an);
                        break;
                    }
                    discard(v);
                    drop(v);
                }
                break;
            }
            case "anim": {
                // An outro: the view stays at its last frame until Go removes it.
                View v = p.k == null ? null : views.get(p.k);
                if (v == null) return;
                if (v instanceof AbsLayout) ((AbsLayout) v).noHit = true;
                Motion.play(v, p.an, true, d, null);
                break;
            }
            case "add": {
                if (p.k == null || p.v == null) return;
                View old = views.get(p.k);
                if (old != null) {
                    discard(old);
                    drop(old);
                }
                View v = make(p.v.t, p.v);
                setKey(v, p.k);
                configure(v, p.v);
                insert(v, p.p == null ? "" : p.p, p.after);
                views.put(p.k, v);
                if (p.an != null) Motion.play(v, p.an, false, d, null);
                break;
            }
            case "set": {
                if (p.k == null || p.v == null) return;
                View v = views.get(p.k);
                if (v == null) return;
                if (kindOf(v).equals(p.v.t) && axisOk(v, p.v)) {
                    if (p.an != null && !p.an.isEmpty()) {
                        Motion.Before b = Motion.before(v, box(v));
                        configure(v, p.v);
                        Motion.change(v, p.an, b, box(v));
                    } else {
                        configure(v, p.v);
                    }
                    return;
                }
                // Another kind: a new view in its place, with its children.
                View nv = make(p.v.t, p.v);
                setKey(nv, p.k);
                configure(nv, p.v);
                keepFocus(v, () -> {
                    AbsLayout from = container(v), to = container(nv);
                    if (from != null && to != null) {
                        List<View> kids = new ArrayList<>();
                        for (int i = 0; i < from.getChildCount(); i++) kids.add(from.getChildAt(i));
                        for (View c : kids) {
                            from.remove(c);
                            to.add(c, to.getChildCount());
                        }
                    }
                    ViewGroup parent = (ViewGroup) v.getParent();
                    if (parent instanceof AbsLayout) {
                        int i = parent.indexOfChild(v);
                        ((AbsLayout) parent).remove(v);
                        ((AbsLayout) parent).add(nv, i);
                    }
                });
                views.put(p.k, nv);
                break;
            }
            case "layer":
                layers.layer(p);
                break;
            case "unlayer":
                layers.unlayer(p);
                break;
            case "move": {
                View v = p.k == null ? null : views.get(p.k);
                if (v == null) return;
                String into = p.p == null ? "" : p.p;
                AbsLayout parent = containerOf(into);
                if (v.getParent() == parent && (into.isEmpty() || views.containsKey(into))) {
                    parent.move(v, p.after == null || p.after.isEmpty() ? null : views.get(p.after));
                    break;
                }
                keepFocus(v, () -> {
                    detach(v);
                    insert(v, into, p.after);
                });
                break;
            }
            case "shift": {
                if (p.p == null) return;
                View from = p.from == null ? null : views.get(p.from), to = p.to == null ? null : views.get(p.to);
                AbsLayout parent = containerOf(p.p);
                if (from == null || to == null || parent == null) return;
                int i = parent.indexOfChild(from), j = parent.indexOfChild(to);
                if (i < 0 || j < i) return;
                int dx = (int) Math.round(p.dx * d), dy = (int) Math.round(p.dy * d);
                for (int k = i; k <= j; k++) {
                    View c = parent.getChildAt(k);
                    Motion.Before b = p.an == null ? null : Motion.before(c, null);
                    Frames.offset(c, dx, dy);
                    if (stickies.contains(c)) moveSticky(c);
                    if (b != null) Motion.change(c, p.an, b, null);
                }
                parent.invalidate();
                break;
            }
            default:
        }
    }

    /** sizeNow gives a scroll view's content its size at once, so that
     * an offset in the same patches isn't cut to the old size. */
    private static void sizeNow(AbsLayout content) {
        content.measure(View.MeasureSpec.makeMeasureSpec(content.contentW, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(content.contentH, View.MeasureSpec.EXACTLY));
        content.layout(0, 0, content.contentW, content.contentH);
        content.requestLayout();
    }

    private static boolean axisOk(View v, Spec s) {
        if (v instanceof TernHScroll) return s.sx && !s.sy;
        if (v instanceof TernScroll) return !(s.sx && !s.sy);
        return true;
    }

    /** discard takes a view that goes away out of its parent. A focused
     * field that goes away takes its keyboard with it, as on iOS (Android
     * may keep it open with nothing to type into). */
    private void discard(View v) {
        if (v.hasFocus()) hideKeyboard(v);
        detach(v);
    }

    /** Whether keepFocus is moving the focused field: its focus events are no news to the app. */
    private boolean movingFocus;

    /** keepFocus runs move, which takes v out of its parent and puts it
     * (or its children) elsewhere. Android takes the focus from a field
     * that leaves the window: a focused one gets it back, and the app
     * hears nothing of it. */
    private void keepFocus(View v, Runnable move) {
        View f = v.findFocus();
        if (f == null) {
            move.run();
            return;
        }
        movingFocus = true;
        try {
            move.run();
            if (f.isAttachedToWindow()) f.requestFocus();
        } finally {
            movingFocus = false;
        }
        if (f.isFocused()) return;
        // It is gone from the screen: the keyboard goes too.
        hideKeyboard(this);
        if (f.getOnFocusChangeListener() != null) f.getOnFocusChangeListener().onFocusChange(f, false);
    }

    private void detach(View v) {
        if (v.getParent() instanceof AbsLayout) ((AbsLayout) v.getParent()).remove(v);
        else if (v.getParent() instanceof ViewGroup) ((ViewGroup) v.getParent()).removeView(v);
    }

    private AbsLayout containerOf(String key) {
        if (key == null || key.isEmpty()) return page;
        View v = views.get(key);
        if (v == null) return page;
        AbsLayout c = container(v);
        return c == null ? page : c;
    }

    private static AbsLayout container(View v) {
        if (v instanceof Scroller) return ((Scroller) v).content();
        if (v instanceof AbsLayout) return (AbsLayout) v;
        return null;
    }

    private void insert(View v, String parentKey, String after) {
        // A parent that is gone (a closed sheet's views, dropped with it)
        // or not made: the view stays out of the screen rather than in the
        // page, where it would show at its place in that parent.
        if (parentKey != null && !parentKey.isEmpty() && !views.containsKey(parentKey)) return;
        AbsLayout parent = containerOf(parentKey);
        int index = 0;
        if (after != null && !after.isEmpty()) {
            View below = views.get(after);
            if (below != null && below.getParent() == parent) index = parent.indexOfChild(below) + 1;
        }
        parent.add(v, index);
    }

    /** drop forgets a removed view and its subtree, and keeps views for reuse. */
    void drop(View v) {
        AbsLayout c = container(v);
        if (c != null) {
            for (int i = c.getChildCount() - 1; i >= 0; i--) {
                View k = c.getChildAt(i);
                if (k instanceof TernView) {
                    drop(k);
                    c.remove(k);
                }
            }
        }
        if (v instanceof TernView) {
            String key = ((TernView) v).key();
            if (views.get(key) == v) views.remove(key);
        }
        if (v instanceof TernWeb) ((TernWeb) v).destroy();
        if (stickies.remove(v)) v.setTranslationY(0);
        String k = kindOf(v);
        // A view TalkBack has its focus on isn't reused for another
        // element: TalkBack's next action on it, often right after a
        // scroll moved the rows, would reach that element.
        if ((k.equals("text") || k.equals("box") || k.equals("rect")) && !v.isAccessibilityFocused()) {
            ArrayList<View> list = pool.get(k);
            if (list == null) pool.put(k, list = new ArrayList<>());
            if (list.size() < 300) {
                if (v instanceof TernLabel) ((TernLabel) v).set("", null, 1, 0, 0);
                if (v instanceof AbsLayout) {
                    AbsLayout a = (AbsLayout) v;
                    dropGestures(a);
                    a.setOnClickListener(null);
                    a.setClickable(false);
                    a.noHit = false;
                }
                Motion.reset(v);
                v.setAlpha(1);
                v.setVisibility(VISIBLE);
                list.add(v);
            }
        }
    }

    /** leaveAfter plays a view's outro and removes it when it ends: Go
     * already forgot it. */
    private void leaveAfter(View v, String an) {
        forgetKeys(v);
        if (v instanceof AbsLayout) ((AbsLayout) v).noHit = true;
        Motion.play(v, an, true, d, () -> {
            discard(v);
            drop(v);
        });
    }

    private void forgetKeys(View v) {
        if (v instanceof TernView) {
            String key = ((TernView) v).key();
            if (views.get(key) == v) views.remove(key);
        }
        AbsLayout c = container(v);
        if (c != null) for (int i = 0; i < c.getChildCount(); i++) forgetKeys(c.getChildAt(i));
    }

    // position: sticky. Go places a sticky view where the flow puts it;
    // as its scroll view (or the page) scrolls, it moves down (by its
    // translation) to stay its top below the visible area's top, at most
    // max points.

    /** The sticky views. */
    final java.util.Set<View> stickies = new java.util.HashSet<>();
    private static final int R_STICK = 0x7e7e0003;

    /** stick notes v's sticky spec ("top max", null for none). */
    void stick(View v, String sk) {
        String[] n = sk == null ? new String[0] : sk.trim().split(" ");
        if (n.length != 2) {
            if (stickies.remove(v)) {
                v.setTag(R_STICK, null);
                v.setTranslationY(0);
            }
            return;
        }
        v.setTag(R_STICK, new float[] {Float.parseFloat(n[0]) * d, Float.parseFloat(n[1]) * d});
        stickies.add(v);
        moveSticky(v);
    }

    /** restick moves the sticky views in scroll view sv as it scrolled. */
    void restick(View sv) {
        for (View v : stickies) if (scroller(v) == sv) moveSticky(v);
    }

    private View scroller(View v) {
        for (android.view.ViewParent p = v.getParent(); p instanceof View; p = p.getParent()) {
            if (p == page) return pageScroll;
            if (p instanceof AbsLayout && ((View) p).getParent() instanceof Scroller && ((Scroller) ((View) p).getParent()).content() == p) {
                return (View) ((View) p).getParent();
            }
        }
        return null;
    }

    void moveSticky(View v) {
        Object t = v.getTag(R_STICK);
        View sv = scroller(v);
        if (!(t instanceof float[]) || sv == null) return;
        float[] s = (float[]) t;
        View content = sv == pageScroll ? page : ((Scroller) sv).content();
        // Where the view's top is in the flow, in the content's coordinates.
        float at = Frames.frame(v).t;
        for (android.view.ViewParent p = v.getParent(); p instanceof View && p != content; p = p.getParent()) {
            at += ((View) p).getTop() + ((View) p).getTranslationY();
        }
        float top = sv.getScrollY() - (sv == pageScroll ? pageScroll.getPaddingTop() : 0);
        float shift = Math.min(Math.max(0, top + s[0] - at), s[1]);
        if (v.getTranslationY() != shift) v.setTranslationY(shift);
    }

    /** trimPool lets the views kept for reuse go. */
    void trimPool() { pool.clear(); }

    private static String kindOf(View v) {
        if (v instanceof TernView) return ((TernView) v).kind();
        return "";
    }

    private static void setKey(View v, String key) {
        if (v instanceof AbsLayout) ((AbsLayout) v).key = key;
        else if (v instanceof TernLabel) ((TernLabel) v).key = key;
        else if (v instanceof TernField) ((TernField) v).key = key;
        else if (v instanceof TernTextArea) ((TernTextArea) v).key = key;
        else if (v instanceof TernCheck) ((TernCheck) v).key = key;
        else if (v instanceof TernSwitch) ((TernSwitch) v).key = key;
        else if (v instanceof TernSlider) ((TernSlider) v).key = key;
        else if (v instanceof TernSelect) ((TernSelect) v).key = key;
        else if (v instanceof TernDate) ((TernDate) v).key = key;
        else if (v instanceof TernImage) ((TernImage) v).key = key;
        else if (v instanceof TernWeb) ((TernWeb) v).key = key;
        else if (v instanceof TernShape) ((TernShape) v).key = key;
        else if (v instanceof TernScroll) ((TernScroll) v).key = key;
        else if (v instanceof TernHScroll) ((TernHScroll) v).key = key;
    }

    private static void setNode(View v, int n) {
        if (v instanceof AbsLayout) ((AbsLayout) v).node = n;
        else if (v instanceof TernLabel) ((TernLabel) v).node = n;
        else if (v instanceof TernField) ((TernField) v).node = n;
        else if (v instanceof TernTextArea) ((TernTextArea) v).node = n;
        else if (v instanceof TernCheck) ((TernCheck) v).node = n;
        else if (v instanceof TernSwitch) ((TernSwitch) v).node = n;
        else if (v instanceof TernSlider) ((TernSlider) v).node = n;
        else if (v instanceof TernSelect) ((TernSelect) v).node = n;
        else if (v instanceof TernDate) ((TernDate) v).node = n;
        else if (v instanceof TernImage) ((TernImage) v).node = n;
        else if (v instanceof TernWeb) ((TernWeb) v).node = n;
        else if (v instanceof TernShape) ((TernShape) v).node = n;
        else if (v instanceof TernScroll) ((TernScroll) v).node = n;
        else if (v instanceof TernHScroll) ((TernHScroll) v).node = n;
    }

    private View make(String kind, Spec spec) {
        ArrayList<View> list = pool.get(kind);
        if (list != null && !list.isEmpty()) return list.remove(list.size() - 1);
        Context c = getContext();
        switch (kind) {
            case "button": {
                TernButton b = new TernButton(c);
                b.setOnClickListener(v -> send(b.node, "click"));
                b.onPress = on -> { if (b.node != 0) send(b.node, "tern:active", "on", on); };
                return b;
            }
            case "input": {
                TernField f = new TernField(c);
                f.onSelect = (st, en) -> selected(f.node, st, en);
                f.addTextChangedListener(new TextWatcher() {
                    @Override public void beforeTextChanged(CharSequence s, int a, int b, int n) {}
                    @Override public void onTextChanged(CharSequence s, int a, int b, int n) {}
                    @Override
                    public void afterTextChanged(Editable s) {
                        String t = s.toString();
                        if (f.applying || t.equals(f.sent)) return;
                        f.sent = t;
                        send(f.node, "input", "value", t);
                    }
                });
                f.setOnFocusChangeListener((v, has) -> {
                    if (movingFocus) return;
                    if (has) {
                        send(f.node, "focus");
                    } else {
                        send(f.node, "change", "value", f.getText().toString());
                        send(f.node, "blur");
                        send(f.node, "focusout");
                    }
                });
                f.setOnEditorActionListener((v, action, ev) -> {
                    boolean enter = action == EditorInfo.IME_ACTION_DONE || action == EditorInfo.IME_ACTION_GO
                            || action == EditorInfo.IME_ACTION_SEND || action == EditorInfo.IME_NULL
                            && ev != null && ev.getKeyCode() == KeyEvent.KEYCODE_ENTER && ev.getAction() == KeyEvent.ACTION_DOWN;
                    if (!enter) return false;
                    hideKeyboard(f);
                    f.clearFocus();
                    send(f.node, "keydown", "key", "Enter");
                    return true;
                });
                return f;
            }
            case "check": {
                TernCheck ch = new TernCheck(c);
                ch.setOnClickListener(v -> {
                    ch.on = !ch.on;
                    ch.invalidate();
                    send(ch.node, "change", "checked", ch.on);
                    send(ch.node, "click");
                });
                return ch;
            }
            case "textarea": {
                TernTextArea a = new TernTextArea(c);
                a.onSelect = (st, en) -> selected(a.node, st, en);
                a.addTextChangedListener(new TextWatcher() {
                    @Override public void beforeTextChanged(CharSequence s, int x, int y, int n) {}
                    @Override public void onTextChanged(CharSequence s, int x, int y, int n) {}
                    @Override
                    public void afterTextChanged(Editable s) {
                        String t = s.toString();
                        if (a.applying || t.equals(a.sent)) return;
                        a.sent = t;
                        send(a.node, "input", "value", t);
                    }
                });
                a.setOnFocusChangeListener((v, has) -> {
                    if (movingFocus) return;
                    if (has) {
                        send(a.node, "focus");
                    } else {
                        send(a.node, "change", "value", a.getText().toString());
                        send(a.node, "blur");
                        send(a.node, "focusout");
                    }
                });
                return a;
            }
            case "select": {
                TernSelect sel = new TernSelect(c);
                sel.setOnClickListener(v -> pick(sel));
                return sel;
            }
            case "color": {
                TernColorWell cw = new TernColorWell(c);
                cw.setOnClickListener(v -> {
                    send(cw.node, "click");
                    TernColors.pick(host.themed(), host.dialogTheme(), cw.value, (val, done) -> {
                        if (!val.equals(cw.value)) {
                            cw.setValue(val);
                            send(cw.node, "input", "value", val);
                            send(cw.node, "change", "value", val);
                        }
                    });
                });
                return cw;
            }
            case "switch": {
                TernSwitch sw = new TernSwitch(host.themed());
                sw.setOnCheckedChangeListener((b, on) -> {
                    if (sw.applying) return;
                    send(sw.node, "change", "checked", on);
                    send(sw.node, "click");
                });
                return sw;
            }
            case "range": {
                TernSlider sl = new TernSlider(host.themed());
                sl.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
                    @Override
                    public void onProgressChanged(SeekBar s, int progress, boolean fromUser) {
                        if (!fromUser || sl.applying) return;
                        String v = sl.snapped();
                        if (v.equals(sl.sent)) return;
                        sl.sent = v;
                        send(sl.node, "input", "value", v);
                    }

                    @Override public void onStartTrackingTouch(SeekBar s) { sl.tracking = true; }

                    @Override
                    public void onStopTrackingTouch(SeekBar s) {
                        sl.tracking = false;
                        send(sl.node, "change", "value", sl.sent.isEmpty() ? sl.snapped() : sl.sent);
                    }
                });
                return sl;
            }
            case "date": {
                TernDate dt = new TernDate(c);
                dt.setOnClickListener(v -> pickDate(dt));
                return dt;
            }
            case "text":
                return new TernLabel(c);
            case "file": {
                // <input type="file">: a tap is a click, which opens the picker.
                TernLabel f = new TernLabel(c);
                f.kind = "file";
                f.setClickable(true);
                f.setOnClickListener(v -> send(f.node, "click"));
                return f;
            }
            case "image": {
                TernImage img = new TernImage(c);
                img.loaded = bmp -> {
                    if (img.node == 0) return;
                    if (bmp == null) send(img.node, "error");
                    // Its size in pixels: an <img>'s natural size.
                    else host.send(img.node, "load", "{\"naturalWidth\":" + bmp.getWidth() + ",\"naturalHeight\":" + bmp.getHeight() + "}");
                };
                return img;
            }
            case "web": {
                TernWeb w = new TernWeb(host.activity);
                w.loaded = () -> send(w.node, "load");
                w.message = detail -> host.send(w.node, "tern:message", detail);
                return w;
            }
            case "shape":
                return new TernShape(c);
            case "scroll":
                if (spec.sx && !spec.sy) return new TernHScroll(c);
                return new TernScroll(c);
            case "rect": {
                AbsLayout b = new AbsLayout(c);
                b.kind = "rect";
                return b;
            }
            default:
                return new AbsLayout(c);
        }
    }

    private void hideKeyboard(View v) {
        InputMethodManager im = (InputMethodManager) getContext().getSystemService(Context.INPUT_METHOD_SERVICE);
        if (im != null) im.hideSoftInputFromWindow(v.getWindowToken(), 0);
    }

    /** pick shows a select's options in a menu, or a multiple select's
     * in a dialog of checkboxes, each toggle a change, as on the web. */
    private void pick(TernSelect sel) {
        if (sel.multiple) {
            boolean[] on = sel.chosen.clone();
            android.app.AlertDialog multi = new android.app.AlertDialog.Builder(host.themed(), host.dialogTheme())
                    .setMultiChoiceItems(sel.labels, on, (dlg, i, checked) -> {
                        on[i] = checked;
                        org.json.JSONArray vs = new org.json.JSONArray();
                        for (int j = 0; j < on.length; j++) if (on[j]) vs.put(sel.values[j]);
                        send(sel.node, "input", "value", vs.toString());
                        send(sel.node, "change", "value", vs.toString());
                    })
                    .setPositiveButton(android.R.string.ok, null)
                    .show();
            host.tintButtons(multi);
            return;
        }
        PopupMenu m = new PopupMenu(host.themed(), sel);
        Menu menu = m.getMenu();
        for (int i = 0; i < sel.labels.length; i++) {
            MenuItem it = menu.add(Menu.NONE, i, i, sel.labels[i]);
            it.setCheckable(true);
            it.setChecked(i == sel.picked);
        }
        menu.setGroupCheckable(Menu.NONE, true, true);
        m.setOnMenuItemClickListener(it -> {
            String v = sel.values[it.getItemId()];
            send(sel.node, "input", "value", v);
            send(sel.node, "change", "value", v);
            return true;
        });
        m.show();
    }

    /** pickDate shows the platform's date or time picker for a date input. */
    private void pickDate(TernDate dt) {
        final Calendar cal = Calendar.getInstance();
        Date now = dt.parse(dt.value);
        if (now != null) cal.setTime(now);
        int theme = host.dialogTheme();
        final Runnable done = () -> {
            String v = dt.format(cal.getTime());
            dt.value = v;
            dt.invalidate();
            send(dt.node, "input", "value", v);
            send(dt.node, "change", "value", v);
        };
        final Runnable time = () -> {
            TimePickerDialog t = new TimePickerDialog(host.themed(), theme, (tp, h, min) -> {
                cal.set(Calendar.HOUR_OF_DAY, h);
                cal.set(Calendar.MINUTE, min);
                done.run();
            }, cal.get(Calendar.HOUR_OF_DAY), cal.get(Calendar.MINUTE), android.text.format.DateFormat.is24HourFormat(getContext()));
            t.show();
            host.tintButtons(t);
        };
        if (dt.type.equals("time")) {
            time.run();
            return;
        }
        DatePickerDialog dlg = new DatePickerDialog(host.themed(), theme, (dp, y, mo, day) -> {
            cal.set(Calendar.YEAR, y);
            cal.set(Calendar.MONTH, mo);
            cal.set(Calendar.DAY_OF_MONTH, day);
            if (dt.type.equals("datetime-local")) time.run();
            else done.run();
        }, cal.get(Calendar.YEAR), cal.get(Calendar.MONTH), cal.get(Calendar.DAY_OF_MONTH));
        Date lo = dt.parse(dt.min), hi = dt.parse(dt.max);
        if (lo != null) dlg.getDatePicker().setMinDate(lo.getTime());
        if (hi != null) dlg.getDatePicker().setMaxDate(hi.getTime());
        dlg.show();
        host.tintButtons(dlg);
        host.tintHeader(dlg);
    }

    /**
     * fade applies opacity and visibility: hidden, to every kind of view,
     * so that a control styled opacity: 0, such as a file input over a
     * drop zone, is invisible as in a browser and still takes taps.
     */
    private static void fade(View v, Spec s) {
        float alpha = (float) (1 - s.fd);
        if (v instanceof TernButton) ((TernButton) v).base = alpha;
        if (v.getAlpha() != alpha && !v.isPressed()) v.setAlpha(alpha);
        int vis = s.hd ? INVISIBLE : VISIBLE;
        if (v.getVisibility() != vis) v.setVisibility(vis);
    }

    private void configure(View v, Spec s) {
        setNode(v, s.n);
        if (v instanceof TernLabel) {
            TernLabel l = (TernLabel) v;
            double size = s.size();
            float px = (float) (size * d);
            double base = Double.isNaN(s.b) ? s.h : s.b;
            int color = Frames.color(s.c);
            if (l.kind.equals("file")) {
                color = s.off ? 0xFF8E8E93 : 0xFF0A84FF;
                l.setEnabled(!s.off);
            }
            l.set(s.s, host.font(s.f, size), px, color, (float) (base * d), (float) (s.ls * d));
            // A file input is read by its label (aria-label, as "Attach
            // files" on a paperclip), else by what it shows.
            if (l.kind.equals("file")) l.setContentDescription(s.a11y != null && !s.a11y.isEmpty() ? s.a11y : s.s);
            fade(v, s);
            A11y.apply(this, v, s);
            // The run's box, and room under the baseline for descenders.
            Frames.set(v, s.x, s.y, s.w + 2, Math.max(s.h, base + size * 0.35), d);
            // SVG text may be turned about its baseline's start.
            if (s.tf != null || v.getRotation() != 0 || v.getScaleX() != 1) Motion.transform(v, s.tf, d);
            return;
        }
        if (v instanceof TernSwitch) {
            TernSwitch sw = (TernSwitch) v;
            sw.applying = true;
            if (sw.isChecked() != s.on) sw.setChecked(s.on);
            sw.applying = false;
            sw.setEnabled(!s.off);
            tint(sw);
            // A switch is its own size, centered in the box layout gave it.
            int[] in = sw.intrinsic();
            int cx = (int) Math.round((s.x + s.w / 2) * d), cy = (int) Math.round((s.y + s.h / 2) * d);
            Frames.setPx(v, cx - in[0] / 2, cy - in[1] / 2, in[0], in[1]);
            fade(v, s);
            A11y.apply(this, v, s);
            return;
        }
        if (v instanceof TernSlider) {
            TernSlider sl = (TernSlider) v;
            sl.set(s.rg, s.s == null ? "50" : s.s);
            sl.setEnabled(!s.off);
            tint(sl);
            // A slider is as wide as its box and its own height, centered.
            int h = sl.intrinsicHeight();
            int cy = (int) Math.round((s.y + s.h / 2) * d);
            Frames.setPx(v, (int) Math.round(s.x * d), cy - h / 2, (int) Math.round(s.w * d), h);
            fade(v, s);
            A11y.apply(this, v, s);
            return;
        }
        Frames.set(v, s.x, s.y, s.w, s.h, d);
        stick(v, s.sk);
        if (v instanceof TernShape) {
            ((TernShape) v).set(s.s, s.c[3] > 0 ? Frames.color(s.c) : 0, s.fg[3] > 0 ? Frames.color(s.fg) : 0,
                    (float) s.bw, s.it, d);
            ((TernShape) v).setGradient(s.gr);
            fade(v, s);
            A11y.apply(this, v, s);
            return;
        }
        Frames.Box box = box(v);
        if (box != null) {
            boolean shows = box.set(s, d);
            if (v instanceof AbsLayout) {
                if (shows && v.getBackground() != box) v.setBackground(box);
                else if (!shows && v.getBackground() != null) v.setBackground(null);
            }
        }
        fade(v, s);
        Layers.spin(v, s.sp);
        Motion.transform(v, s.tf, d);
        Motion.css(v, s.ca, d);
        if (v instanceof AbsLayout) {
            AbsLayout a = (AbsLayout) v;
            if (a.clip != s.cl) a.setClip(s.cl);
            a.noHit = s.nh;
        } else if (!(v instanceof Scroller) && !(v instanceof TernImage) && !(v instanceof TernWeb)) {
            v.setClipToOutline(s.cl);
        }
        if (v instanceof TernButton) {
            TernButton b = (TernButton) v;
            b.label = s.a11y;
            b.setEnabled(!s.off);
        } else if (v instanceof TernField) {
            TernField f = (TernField) v;
            f.applying = true;
            Px.text(f, host.font(s.f, s.size()), (float) (s.size() * d));
            f.setTextColor(Frames.color(s.fg));
            f.setHintTextColor(Frames.color(s.fg[0], s.fg[1], s.fg[2], s.fg[3] * 0.45));
            host.tintText(f);
            String hint = s.ph == null ? "" : s.ph;
            if (!hint.equals(f.label())) f.setHint(hint);
            pad(f, s);
            f.setGravity(Gravity.CENTER_VERTICAL | align(s.ta));
            f.setType(s.it, s.kb, s.ac, s.cp, s.cr, s.sc);
            f.setImeOptions(TernKeys.imeAction(s.ek, EditorInfo.IME_ACTION_DONE));
            f.setEnabled(!s.off);
            // readonly: it shows its text, takes no focus and no typing.
            f.setFocusable(!s.ro);
            f.setFocusableInTouchMode(!s.ro);
            // Only a value Go changed: what the user types is already there,
            // and setting it again would move the caret. A field not being
            // edited shows the start of its text, as a browser's does.
            String value = s.s == null ? "" : s.s;
            if (!value.equals(f.getText().toString()) && !composing(f)) {
                f.setText(value);
                f.setSelection(f.hasFocus() ? value.length() : 0);
            }
            f.sent = f.getText().toString();
            f.applying = false;
        } else if (v instanceof TernTextArea) {
            TernTextArea a = (TernTextArea) v;
            a.applying = true;
            Px.text(a, host.font(s.f, s.size()), (float) (s.size() * d));
            a.setTextColor(Frames.color(s.fg));
            host.tintText(a);
            a.setHintTextColor(Frames.color(s.fg[0], s.fg[1], s.fg[2], s.fg[3] * 0.45));
            String hint = s.ph == null ? "" : s.ph;
            if (!hint.equals(a.label())) a.setHint(hint);
            pad(a, s);
            a.setGravity(Gravity.TOP | align(s.ta));
            lineHeight(a, s);
            String value = s.s == null ? "" : s.s;
            if (!value.equals(a.getText().toString()) && !composing(a)) {
                int at = Math.min(a.getSelectionEnd(), value.length());
                a.setText(value);
                a.setSelection(Math.max(0, at));
            }
            a.sent = a.getText().toString();
            a.applying = false;
            a.setEnabled(!s.off);
            a.setFocusable(!s.ro);
            a.setFocusableInTouchMode(!s.ro);
            a.setImeOptions(TernKeys.imeAction(s.ek, EditorInfo.IME_ACTION_UNSPECIFIED));
            a.setTraits(s.cp, s.cr, s.sc);
            if (s.ac != null) {
                String fill = TernKeys.autofill(s.ac);
                if (fill != null) a.setAutofillHints(fill);
            }
        } else if (v instanceof TernColorWell) {
            TernColorWell cw = (TernColorWell) v;
            pad(cw, s);
            cw.setValue(s.s);
            cw.setEnabled(!s.off);
        } else if (v instanceof TernSelect) {
            TernSelect sel = (TernSelect) v;
            sel.paint.setTypeface(host.font(s.f, s.size()));
            sel.paint.setTextSize((float) (s.size() * d));
            sel.paint.setColor(Frames.color(s.fg));
            sel.chevron.setColor(Frames.color(s.fg[0], s.fg[1], s.fg[2], s.fg[3] * 0.6));
            if (sel.plain != s.pl) {
                sel.plain = s.pl;
                sel.invalidate();
            }
            pad(sel, s);
            int picked = -1;
            try {
                picked = Integer.parseInt(s.rg == null ? "" : s.rg);
            } catch (NumberFormatException ignored) {
            }
            sel.set(s.o, picked, s.s);
            if ("multiple".equals(s.it)) sel.setMultiple(s.rg);
            else sel.multiple = false;
            sel.setEnabled(!s.off);
        } else if (v instanceof TernDate) {
            TernDate dt = (TernDate) v;
            dt.type = s.it == null ? "date" : s.it;
            dt.value = s.s == null ? "" : s.s;
            String[] r = (s.rg == null ? "" : s.rg).split(" ", -1);
            dt.min = r.length > 0 ? r[0] : "";
            dt.max = r.length > 1 ? r[1] : "";
            dt.paint.setTypeface(host.font(s.f, s.size()));
            dt.paint.setTextSize((float) (s.size() * d));
            dt.paint.setColor(Frames.color(s.fg));
            dt.dark = host.dark();
            dt.setEnabled(!s.off);
            dt.invalidate();
        } else if (v instanceof TernCheck) {
            TernCheck c = (TernCheck) v;
            c.on = s.on;
            c.radio = "radio".equals(s.it);
            c.tint = host.accent();
            c.dark = host.dark();
            c.invalidate();
        } else if (v instanceof Scroller) {
            AbsLayout content = ((Scroller) v).content();
            int cw = (int) Math.round((s.cw >= 0 ? s.cw : s.w) * d), ch = (int) Math.round((s.ch >= 0 ? s.ch : s.h) * d);
            if (content.contentW != cw || content.contentH != ch) {
                content.contentW = cw;
                content.contentH = ch;
                sizeNow(content);
            }
            Scroller sc = (Scroller) v;
            if (v instanceof TernScroll) {
                Gestures.Refresher r = ((TernScroll) v).refresher;
                if (r.fire == null) {
                    r.fire = this::refresh;
                    r.color(host.accent());
                }
                r.node = s.rf;
            }
            // Past its ends only when the content scrolls, and never with
            // overscroll-behavior: none.
            v.setOverScrollMode("none".equals(s.os) ? View.OVER_SCROLL_NEVER : View.OVER_SCROLL_IF_CONTENT_SCROLLS);
            if (!(v.getTag() instanceof Boolean)) {
                v.setTag(Boolean.TRUE);
                v.setOnScrollChangeListener((sv, x, y, ox, oy) -> scrolled(sc.node(), sv));
            }
        } else if (v instanceof TernImage) {
            TernImage img = (TernImage) v;
            img.load(s.u);
            img.fit(s.fit);
            img.alt = s.a11y == null ? "" : s.a11y;
            tappable(img, s.tap);
        } else if (v instanceof TernWeb) {
            // A container: TalkBack reads the page inside it.
            TernWeb w = (TernWeb) v;
            w.title = s.a11y == null ? "" : s.a11y;
            w.set(s.u, s.doc, s.wf, s.rp, (int) Math.round(s.bw * d));
            return;
        } else if (v instanceof AbsLayout) {
            AbsLayout b = (AbsLayout) v;
            if (!b.kind.equals("rect")) tappable(b, s.tap);
        }
        A11y.apply(this, v, s);
        if (v instanceof AbsLayout && !((AbsLayout) v).kind.equals("rect")) {
            reorder((AbsLayout) v, s);
            gestures((AbsLayout) v, s);
        }
    }

    /** reorder gives a row of a list in reorder mode its drag handle
     * (Reorder), or takes it off. */
    private void reorder(AbsLayout b, Spec s) {
        Reorder.Row r = b.hook instanceof Reorder.Row ? (Reorder.Row) b.hook : null;
        if (!s.rr) {
            if (r != null) {
                r.remove();
                b.hook = null;
            }
            return;
        }
        if (r == null) {
            if (b.hook instanceof Gestures.Row) ((Gestures.Row) b.hook).remove();
            b.hook = r = new Reorder.Row(this, b);
        }
        r.place();
        r.moves = s.mv == null ? "" : s.mv;
    }

    // Gestures (Gestures.java).

    /** gestures gives a box the gestures its spec asks for. */
    private void gestures(AbsLayout b, Spec s) {
        if (b.hook instanceof Reorder.Row) return;
        boolean any = (s.sw != null && !s.sw.isEmpty()) || (s.cm != null && !s.cm.isEmpty()) || s.lp || s.pan;
        Gestures.Row r = b.hook instanceof Gestures.Row ? (Gestures.Row) b.hook : null;
        if (!any) {
            if (r != null) dropGestures(b);
            return;
        }
        if (r == null) b.hook = r = new Gestures.Row(this, b);
        r.swipe(s.sw);
        r.cm = s.cm == null ? "" : s.cm;
        r.press = s.lp;
        r.pan = s.pan;
    }

    private static void dropGestures(AbsLayout b) {
        if (b.hook instanceof Gestures.Row) ((Gestures.Row) b.hook).remove();
        if (b.hook instanceof Reorder.Row) ((Reorder.Row) b.hook).remove();
        b.setTranslationY(0);
        b.setTranslationZ(0);
        b.hook = null;
        b.setOnCreateContextMenuListener(null);
        b.setTranslationX(0);
    }

    /** refresh fires refresh on node, from a pull. */
    private void refresh(int node) {
        closeSwipes(null);
        host.send(node, "refresh", null);
    }

    /** closeSwipes closes the open swipe actions but keep's. */
    void closeSwipes(Gestures.Row keep) {
        if (openSwipe != null && openSwipe != keep) openSwipe.close(true);
    }

    /** closeSwipe closes open swipe actions before a patch that moves
     * views around them or changes the row. */
    private void closeSwipe(Patch p) {
        Gestures.Row o = openSwipe;
        if (o == null) return;
        switch (p.op) {
            case "shift":
            case "move":
            case "del":
            case "page":
                o.close(false);
                break;
            case "set":
            case "add":
                if (p.k != null && p.k.equals(o.row.key)) o.close(false);
                break;
            default:
        }
    }

    /** client is a point on screen in the page's viewport (clientX, clientY), in points. */
    float[] client(float rawX, float rawY) {
        int[] loc = new int[2];
        pageScroll.getLocationOnScreen(loc);
        return new float[] {(rawX - loc[0]) / d, (rawY - loc[1] - headerShown()) / d};
    }

    private TapAway tapAway;

    @Override
    public boolean dispatchTouchEvent(MotionEvent ev) {
        if (tapAway == null) tapAway = new TapAway(host, this);
        tapAway.before(ev);
        // A touch elsewhere closes open swipe actions.
        if (ev.getActionMasked() == MotionEvent.ACTION_DOWN && openSwipe != null && !openSwipe.hits(ev.getRawX(), ev.getRawY())) {
            closeSwipes(null);
        }
        return super.dispatchTouchEvent(ev);
    }

    /** reorderRow returns the row in reorder mode that shows text. */
    Reorder.Row reorderRow(String text) {
        for (View v : views.values()) {
            if (!(v instanceof TernLabel) || !text.equals(((TernLabel) v).text.trim())) continue;
            for (android.view.ViewParent p = v.getParent(); p instanceof AbsLayout && p != page; p = p.getParent()) {
                if (((AbsLayout) p).hook instanceof Reorder.Row) return (Reorder.Row) ((AbsLayout) p).hook;
            }
        }
        return null;
    }

    /** scriptDrag drags the row in reorder mode that shows text by n rows
     * (down when n is positive) from its handle, as a finger would, and
     * drops it unless hold: then it stays lifted until scriptDrop. null,
     * or what is missing. */
    String scriptDrag(String text, int n, boolean hold) {
        Reorder.Row r = reorderRow(text);
        if (r == null || !(r.row.getParent() instanceof AbsLayout)) return "no row in reorder mode shows " + text;
        java.util.List<AbsLayout> rows = Reorder.rows((AbsLayout) r.row.getParent());
        rows.sort((a, b) -> Integer.compare(Reorder.top(a), Reorder.top(b)));
        int i = rows.indexOf(r.row);
        if (n == 0 || i < 0 || i + n < 0 || i + n >= rows.size()) return "no row " + n + " from " + text;
        AbsLayout target = rows.get(i + n);
        if (reorderDrag != null) reorderDrag.end(true);
        int[] at = new int[2];
        r.grip.getLocationOnScreen(at);
        float y0 = at[1] + r.grip.getHeight() / 2f;
        float dy = (Reorder.top(target) + Reorder.height(target) / 2f) - (Reorder.top(r.row) + Reorder.height(r.row) / 2f)
                + (n > 0 ? 1 : -1) * Math.min(8 * d, Reorder.height(target) / 4f);
        Reorder.Drag drag = new Reorder.Drag(this, r.row, y0);
        for (int k = 1; k <= 8; k++) drag.move(y0 + dy * k / 8f);
        if (hold) reorderDrag = drag;
        else drag.end(false);
        return null;
    }

    /** scriptDrop drops the row a scriptDrag holds. */
    boolean scriptDrop() {
        if (reorderDrag == null) return false;
        reorderDrag.end(false);
        reorderDrag = null;
        return true;
    }

    /** swipeRow returns the gestures of the row that shows text. */
    Gestures.Row swipeRow(String text) {
        for (View v : views.values()) {
            if (!(v instanceof TernLabel) || !text.equals(((TernLabel) v).text.trim())) continue;
            for (android.view.ViewParent p = v.getParent(); p instanceof AbsLayout && p != page; p = p.getParent()) {
                if (((AbsLayout) p).hook instanceof Gestures.Row) return (Gestures.Row) ((AbsLayout) p).hook;
            }
        }
        return null;
    }

    /** fitEdges lets each scroll view that ends at the page's bottom (the
     * scrolling part of a `height: 100dvh` page, a page whose root is an
     * overflow container) run px on under the navigation bar, as on iOS
     * under the home indicator: its rows scroll under the bar and its end
     * stops above it. Only while the page itself doesn't scroll and no
     * keyboard is up; px 0 ends it. True when one does. */
    boolean fitEdges(int px) {
        boolean any = false;
        for (View v : views.values()) {
            if (!(v instanceof TernScroll)) continue;
            TernScroll sc = (TernScroll) v;
            int want = px > 0 && edgeReason(sc) == null ? px : 0;
            sc.edge(want);
            any |= want > 0;
        }
        return any;
    }

    /** edgeReason says why sc doesn't end at the page's bottom, where it
     * may run on under the navigation bar (fitEdges); null when it does. */
    String edgeReason(TernScroll sc) {
        int viewH = pageScroll.getHeight() - pageScroll.getPaddingTop() - pageScroll.getPaddingBottom();
        int pageH = page.contentH;
        if (keyboardPx > 0) return "the keyboard is up";
        if (pageH > viewH + 1) return "the page is " + pageH + " px tall in " + viewH;
        if (sc.getVisibility() != VISIBLE || !sc.isAttachedToWindow()) return "not shown";
        // Only what is laid out in the page (not a sheet's or a popover's
        // layer): frames read, never given (Frames.frame would replace a
        // layer's own layout params).
        if (!(sc.getLayoutParams() instanceof Frames.Frame)) return "not in the page";
        Frames.Frame f = (Frames.Frame) sc.getLayoutParams();
        int bottom = f.t + f.h;
        for (android.view.ViewParent p = sc.getParent(); p != page; p = p.getParent()) {
            if (!(p instanceof AbsLayout) || !(((View) p).getLayoutParams() instanceof Frames.Frame)) return "not in the page";
            if (((AbsLayout) p).clip) return "a box around it clips";
            if (p.getParent() instanceof TernScroll) return "in a scroll container";
            bottom += ((Frames.Frame) ((View) p).getLayoutParams()).t;
        }
        if (Math.abs(bottom - viewH) > 1) return "it ends at " + bottom + " px, the page at " + viewH;
        return null;
    }

    /** pressRow long-presses the text text, as a finger would, for a
     * script's press step: the box around it with a context menu, or
     * that listens to contextmenu. False when there is none. */
    boolean pressRow(String text) {
        // The label that reads the text, else one that holds it, as a
        // bubble whose text runs on into "(edited)" on a narrow screen,
        // else a box or an image whose description holds it.
        View found = null;
        int rank = 3;
        String want = spaced(text);
        for (View v : views.values()) {
            if (!v.isAttachedToWindow()) continue;
            int r = 3;
            if (v instanceof TernLabel) {
                String t = spaced(String.valueOf(((TernLabel) v).text));
                if (t.equals(want)) r = 0;
                else if (t.contains(want)) r = 1;
            } else if (v.getContentDescription() != null && spaced(v.getContentDescription().toString()).contains(want)) {
                r = 2;
            }
            if (r < rank && pressBox(v) != null) {
                rank = r;
                found = v;
            }
        }
        if (found == null) return false;
        View v = found;
        Gestures.Row r = pressBox(v);
        // Into view first, as a finger needs it: the thread or the page
        // scrolls to it.
        v.requestRectangleOnScreen(new android.graphics.Rect(0, 0, v.getWidth(), v.getHeight()), true);
        int[] at = new int[2];
        v.getLocationOnScreen(at);
        r.pressAt(at[0] + v.getWidth() / 2f, at[1] + v.getHeight() / 2f);
        return true;
    }

    private static String spaced(String s) {
        return s.replaceAll("\\s+", " ").trim();
    }

    /** pressBox is the box around v, or v itself, with a context menu or
     * that listens to contextmenu. */
    private Gestures.Row pressBox(View v) {
        for (android.view.ViewParent p = v instanceof AbsLayout ? (android.view.ViewParent) v : v.getParent(); p instanceof View && p != page; p = p.getParent()) {
            if (p instanceof AbsLayout && ((AbsLayout) p).hook instanceof Gestures.Row) {
                Gestures.Row r = (Gestures.Row) ((AbsLayout) p).hook;
                if (r.press || !r.cm.isEmpty()) return r;
            }
        }
        return null;
    }

    /** pullToRefresh starts the first refresh, as a pull would: for scripts. */
    boolean pullToRefresh() {
        if (pageScroll.refresher.node != 0) {
            pageScroll.refresher.start();
            return true;
        }
        for (View v : views.values()) {
            if (v instanceof TernScroll && ((TernScroll) v).refresher.node != 0) {
                ((TernScroll) v).refresher.start();
                return true;
            }
        }
        return false;
    }

    private void tappable(View v, boolean on) {
        if (on == v.isClickable()) return;
        if (on) {
            final View t = v;
            // The click goes to the element under the finger and bubbles
            // up to the box (a tap from TalkBack: the box itself).
            v.setOnClickListener(x -> {
                View at = t;
                if (t instanceof AbsLayout) {
                    AbsLayout b = (AbsLayout) t;
                    at = b.deepest(b.downX, b.downY);
                    b.downX = b.downY = -1;
                }
                send(nodeOf(at) != 0 ? nodeOf(at) : nodeOf(t), "click");
            });
        } else {
            v.setOnClickListener(null);
        }
        v.setClickable(on);
    }

    private static int nodeOf(View v) { return v instanceof TernView ? ((TernView) v).node() : 0; }

    /** lineHeight draws a text area's lines at CSS line-height, each line
     * centered in its height as CSS does: lines lh apart, and half the
     * extra space above the first (in the top padding). */
    private void lineHeight(TernTextArea a, Spec s) {
        if (s.lh <= 0) return;
        int lh = (int) Math.round(s.lh * d);
        android.graphics.Paint.FontMetricsInt fm = a.getPaint().getFontMetricsInt();
        int natural = fm.descent - fm.ascent;
        if (lh <= natural) return;
        a.setLineHeight(lh);
        int half = (lh - natural) / 2;
        a.setPadding(a.getPaddingLeft(), a.getPaddingTop() + half, a.getPaddingRight(), Math.max(0, a.getPaddingBottom() - half));
    }

    /** align is a text field's horizontal gravity for CSS text-align
     * (Spec.ta): left and right are physical, "" the start edge. */
    private static int align(String ta) {
        switch (ta == null ? "" : ta) {
            case "left": return Gravity.LEFT;
            case "right": return Gravity.RIGHT;
            case "center": return Gravity.CENTER_HORIZONTAL;
            default: return Gravity.START;
        }
    }

        private void pad(View v, Spec s) {
        v.setPadding((int) Math.round(s.p[3] * d), (int) Math.round(s.p[0] * d), (int) Math.round(s.p[1] * d), (int) Math.round(s.p[2] * d));
    }

    private static Frames.Box box(View v) {
        if (v instanceof TernField) return ((TernField) v).box;
        if (v instanceof TernTextArea) return ((TernTextArea) v).box;
        if (v instanceof TernSelect) return ((TernSelect) v).box;
        if (v instanceof TernImage) return ((TernImage) v).box;
        if (v instanceof TernWeb) return ((TernWeb) v).box;
        if (v instanceof TernScroll) return ((TernScroll) v).box;
        if (v instanceof TernHScroll) return ((TernHScroll) v).box;
        if (v instanceof AbsLayout) {
            AbsLayout a = (AbsLayout) v;
            if (a.box == null) a.box = new Frames.Box();
            return a.box;
        }
        return null;
    }

    /** restyle follows the app's scheme in views that draw their own colors. */
    void restyle() {
        setBackgroundColor(pageBg != 0 ? pageBg : host.background());
        if (header != null) header.setTextColor(host.titleColor());
        for (View v : views.values()) {
            if (v instanceof TernCheck) {
                ((TernCheck) v).tint = host.accent();
                ((TernCheck) v).dark = host.dark();
                v.invalidate();
            } else if (v instanceof TernDate) {
                ((TernDate) v).dark = host.dark();
                v.invalidate();
            } else if (v instanceof TernSwitch || v instanceof TernSlider) {
                tint(v);
            }
        }
    }

    /** tint colors a switch or slider with the scheme's accent: the views
     * outlive a change of scheme, and their theme's colors don't follow. */
    private void tint(View v) {
        int accent = host.accent();
        boolean dark = host.dark();
        int off = dark ? 0xff49454f : 0xffc4c6d0;
        int[][] states = {{android.R.attr.state_checked}, {}};
        if (v instanceof TernSwitch) {
            TernSwitch sw = (TernSwitch) v;
            sw.setThumbTintList(new ColorStateList(states, new int[] {accent, dark ? 0xff938f99 : 0xfff4f4f6}));
            sw.setTrackTintList(new ColorStateList(states, new int[] {(accent & 0x00ffffff) | 0x80000000, off}));
        } else if (v instanceof TernSlider) {
            TernSlider sl = (TernSlider) v;
            sl.setThumbTintList(ColorStateList.valueOf(accent));
            sl.setProgressTintList(ColorStateList.valueOf(accent));
            sl.setProgressBackgroundTintList(ColorStateList.valueOf(off));
        }
    }
}
