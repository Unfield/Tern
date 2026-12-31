package land.tern.host;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.graphics.Color;
import android.graphics.Insets;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.os.Process;
import android.os.SystemClock;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.text.SpannableStringBuilder;
import android.text.Spanned;
import android.text.TextUtils;
import android.text.style.ForegroundColorSpan;
import android.text.style.RelativeSizeSpan;
import android.text.style.StyleSpan;
import android.text.style.TypefaceSpan;
import android.util.Log;
import android.util.TypedValue;
import android.view.ContextThemeWrapper;
import android.view.Gravity;
import android.view.HapticFeedbackConstants;
import android.view.Menu;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.inputmethod.InputMethodManager;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.PopupMenu;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.SearchView;
import android.graphics.Outline;
import android.view.ViewOutlineProvider;
import android.widget.TextView;
import android.window.OnBackInvokedCallback;
import android.window.OnBackInvokedDispatcher;

import java.io.File;
import java.io.FileOutputStream;
import java.net.URI;
import android.provider.Settings;
import android.view.accessibility.AccessibilityNodeInfo;
import android.widget.EditText;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import ternnative.Ternnative;

/**
 * Tern Native's Android host (experimental): it shows a Tern Native app as
 * Android views. The Go side (package mobile) lays the app out and sends
 * patches; this applies them to trees of views that mirror the elements,
 * and sends taps, text input and scrolling back. Go runs on the main
 * thread, inside each call. It is the Android counterpart of
 * mobile/ios/TernNative/TernHost.swift, and behaves the same where the
 * platforms allow.
 *
 * An app is a stack of screens: a Tern app's pages, which its router
 * pushes and pops, or one screen for an app with one component; with tabs
 * (tern.json's mobile.tabs), a bottom bar with a stack for each tab. Each
 * screen has its own views, page, title and bar items. The top bar and the
 * tab bar are the host's own views, so that the app needs no AndroidX.
 * Timers and HTTP responses finish in Go on other threads; Go then wakes
 * the host, which calls Tick on the main thread. The host follows the
 * phone's dark mode: it tells Go, which lays an app with dark styles out
 * again and says which scheme it used.
 *
 * In the dev host, the bundle runs in QuickJS and comes from tern native
 * dev, which tells the app when it changed; the host then reloads it, off
 * the main thread.
 */
public final class TernHost {
    /** Logs a line: errors, and timings when verbose. */
    public interface Logger {
        void log(String line);
    }

    final Activity activity;
    /** The web's device APIs: location, clipboard, sharing, files. */
    public final TernDevice device;
    /** Notifications and push (TernNotifications.java). */
    public final TernNotifications notifications;
    /** Native modules' glue (TernModules.java). */
    public final TernModules modules;
    private final float d;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService loader = Executors.newSingleThreadExecutor();

    private final FrameLayout frame;
    private final LinearLayout column;
    private final View topSpace, bottomSpace;
    private final LinearLayout bar;
    private final ImageView backButton;
    private final TextView titleView;
    private final LinearLayout actions;
    private final FrameLayout content;
    private final LinearLayout tabBar;
    /** Screens that hide the tab bar (data-native-tabs="hidden"), and whether it is hidden. */
    private final java.util.Set<Integer> noTabs = new java.util.HashSet<>();
    private boolean tabsHidden;
    /** Screens' navigation bars (data-native-navbar): hidden or transparent, by id. */
    private final Map<Integer, String> navbars = new HashMap<>();
    /** The navigation bar shown: "", hidden or transparent. */
    private String navbarShown = "";
    /**
     * The stacks presented over the tab shown (a link's
     * data-native-presentation), bottom first, by index (their screens'
     * tabIndex). Android shows sheets and full-screen ones alike: over the
     * whole screen, sliding up, with a close button on the first screen.
     */
    private final List<Integer> modals = new ArrayList<>();

    /** The stack shown: the top presented one, else the tab's. */
    private int shownStack() {
        return modals.isEmpty() ? activeTab : modals.get(modals.size() - 1);
    }
    private final View barLine, tabLine;

    /** The screens, by id, and their order in the stacks. */
    final Map<Integer, TernScreen> screens = new HashMap<>();
    final List<Integer> order = new ArrayList<>();
    private List<TabSpec> tabSpecs = new ArrayList<>();
    private String tabsKey = "";
    private int activeTab;
    private TernScreen shownScreen;
    private String shownBar = "";

    /** The root component's props (JSON); "" for tern.json's. */
    public String props = "";
    /** Called after the first screen is on screen. */
    public Runnable onStart;
    public Logger log = line -> Log.i(TernLog.TAG, line);
    public boolean verbose;
    /** The app's server: the TernServer extra, or the one the build has. */
    public String server;
    /** The dev server's URL in the dev host, null in an app. */
    private String devServer;

    private final Map<String, Typeface> goFonts = new HashMap<>();
    private boolean started, shown, waking, running;
    // The dev host loads the bundle off the main thread (see load).
    private boolean loading, loadAgain, tickPending, darkPending, resizePending;
    private boolean phoneDark, appDark;
    private float vw, vh;
    private View errorView;
    private int navInset, imeInset;
    private Object backCallback;
    private boolean backRegistered;

    public TernHost(Activity activity) {
        this.activity = activity;
        this.device = new TernDevice(this);
        this.notifications = new TernNotifications(this);
        this.modules = new TernModules(this);
        // The app's console and errors go to Logcat (TernLog).
        Ternnative.setLogger(TernLog.shared);
        // Start needs the content's size, which comes after the first
        // layout: meanwhile the app's modules run on another thread.
        Ternnative.prepare();
        d = activity.getResources().getDisplayMetrics().density;
        Intent in = activity.getIntent();
        if (in != null) {
            server = in.getStringExtra("TernServer");
            verbose = in.getBooleanExtra("TernVerbose", false);
        }
        phoneDark = (activity.getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
                == Configuration.UI_MODE_NIGHT_YES;

        frame = new FrameLayout(activity);
        column = new LinearLayout(activity);
        column.setOrientation(LinearLayout.VERTICAL);
        frame.addView(column, new FrameLayout.LayoutParams(-1, -1));

        topSpace = new View(activity);
        column.addView(topSpace, new LinearLayout.LayoutParams(-1, 0));

        bar = new LinearLayout(activity);
        bar.setOrientation(LinearLayout.HORIZONTAL);
        bar.setGravity(Gravity.CENTER_VERTICAL);
        bar.setPadding(px(4), 0, px(4), 0);
        backButton = new ImageView(activity);
        backButton.setScaleType(ImageView.ScaleType.CENTER);
        backButton.setContentDescription("Back");
        backButton.setOnClickListener(v -> back());
        bar.addView(backButton, new LinearLayout.LayoutParams(px(48), px(48)));
        titleView = new TextView(activity);
        titleView.setSingleLine(true);
        titleView.setEllipsize(TextUtils.TruncateAt.END);
        titleView.setAccessibilityHeading(true);
        // At the bar's start in either direction, whatever the title's language.
        titleView.setTextAlignment(View.TEXT_ALIGNMENT_VIEW_START);
        LinearLayout.LayoutParams tp = new LinearLayout.LayoutParams(0, -2, 1);
        tp.setMarginStart(px(12));
        bar.addView(titleView, tp);
        actions = new LinearLayout(activity);
        actions.setOrientation(LinearLayout.HORIZONTAL);
        actions.setGravity(Gravity.CENTER_VERTICAL);
        bar.addView(actions, new LinearLayout.LayoutParams(-2, -1));
        column.addView(bar, new LinearLayout.LayoutParams(-1, px(64)));
        searchRow = new FrameLayout(activity);
        searchRow.setPadding(px(16), px(2), px(16), px(8));
        searchView = new SearchView(activity);
        searchView.setIconifiedByDefault(false);
        searchView.setMaxWidth(Integer.MAX_VALUE);
        searchView.setOnQueryTextListener(new SearchView.OnQueryTextListener() {
            @Override public boolean onQueryTextChange(String t) {
                if (settingSearch) return true;
                searchInput(t);
                // The clear button: the web's search event, as for Return.
                if (t.isEmpty() && searchShown != 0) send(searchShown, "search", null);
                return true;
            }
            @Override public boolean onQueryTextSubmit(String t) {
                searchSubmit(t);
                return true;
            }
        });
        searchView.setOnQueryTextFocusChangeListener((v, has) -> {
            if (searchShown != 0) send(searchShown, has ? "focus" : "blur", null);
        });
        searchRow.addView(searchView, new FrameLayout.LayoutParams(-1, px(48)));
        column.addView(searchRow, new LinearLayout.LayoutParams(-1, -2));
        searchRow.setVisibility(View.GONE);
        barLine = new View(activity);
        column.addView(barLine, new LinearLayout.LayoutParams(-1, Math.max(1, Math.round(d * 0.5f))));

        content = new FrameLayout(activity);
        column.addView(content, new LinearLayout.LayoutParams(-1, 0, 1));
        tabLine = new View(activity);
        column.addView(tabLine, new LinearLayout.LayoutParams(-1, Math.max(1, Math.round(d * 0.5f))));
        tabBar = new LinearLayout(activity);
        tabBar.setOrientation(LinearLayout.HORIZONTAL);
        column.addView(tabBar, new LinearLayout.LayoutParams(-1, px(68)));
        bottomSpace = new View(activity);
        column.addView(bottomSpace, new LinearLayout.LayoutParams(-1, 0));
        bar.setVisibility(View.GONE);
        barLine.setVisibility(View.GONE);
        tabBar.setVisibility(View.GONE);
        tabLine.setVisibility(View.GONE);

        frame.setOnApplyWindowInsetsListener((v, ins) -> {
            Insets sys = ins.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
            Insets ime = ins.getInsets(WindowInsets.Type.ime());
            size(topSpace, sys.top);
            size(bottomSpace, sys.bottom);
            safeArea(sys.top);
            if ("transparent".equals(navbarShown) || "hidden".equals(navbarShown)) useNavbar(navbarShown);
            column.setPadding(sys.left, 0, sys.right, 0);
            navInset = sys.bottom;
            imeInset = ime.bottom;
            keyboard();
            fitEdgesSoon();
            return WindowInsets.CONSUMED;
        });
        content.addOnLayoutChangeListener((v, l, t, r, b, ol, ot, or, ob) -> {
            if (r - l != or - ol || b - t != ob - ot) main.post(this::contentResized);
        });
        colors();
    }

    /** The view to show: the activity's content. */
    public View root() { return frame; }

    private int px(float pt) { return Math.round(pt * d); }

    private static void size(View v, int h) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (lp.height == h) return;
        lp.height = h;
        v.setLayoutParams(lp);
    }

    /** keyboard makes room for the keyboard under the shown screen's page. */
    private void keyboard() {
        int below = navInset + (tabBar.getVisibility() == View.VISIBLE ? tabBar.getHeight() + tabLine.getHeight() : 0);
        int kb = Math.max(0, imeInset - below);
        for (TernScreen s : screens.values()) s.keyboard(s == shownScreen ? kb : 0);
        // Go lays the page out above the keyboard and scrolls the focused
        // field into view. A large title that shows pushes the page down
        // by its height, which Go's page doesn't count: it covers as much.
        int told = kb > 0 && shownScreen != null ? kb + shownScreen.headerShown() : kb;
        // While patches are applied or the bundle loads, it waits: they
        // tell it again once done (afterApplying, load).
        if (told != keyboardTold && running && !loading && applyDepth == 0) {
            keyboardTold = told;
            apply(Ternnative.keyboard(told / d));
        }
    }

    /** The keyboard's height as Go was last told, in pixels. */
    private int keyboardTold;

    /** The launch arguments: the "args" extra, split at spaces (as -bench). */
    public List<String> arguments() {
        Intent in = activity.getIntent();
        String a = in == null ? null : in.getStringExtra("args");
        if (a == null || a.trim().isEmpty()) return new ArrayList<>();
        return new ArrayList<>(Arrays.asList(a.trim().split("\\s+")));
    }

    /** argument returns the launch argument after name, or null. */
    public String argument(String name) {
        List<String> args = arguments();
        int i = args.indexOf(name);
        return i >= 0 && i + 1 < args.size() ? args.get(i + 1) : null;
    }

    // Colors: the app's scheme decides the bars' (Go says which, in a scheme
    // patch); until then, the phone's.

    boolean dark() { return appDark; }

    /** shownView returns the view of node on a screen, attached, or null. */
    View shownView(int node) {
        if (node == 0) return null;
        for (TernScreen s : screens.values()) {
            View v = s.views.get("e" + node);
            if (v != null && v.isAttachedToWindow()) return v;
        }
        return null;
    }

    int background() { return appDark ? 0xff000000 : 0xffffffff; }

    private int barColor() { return appDark ? 0xff1c1b1f : 0xfff7f7f8; }

    private int textColor() { return appDark ? 0xffe6e1e5 : 0xff1c1b1f; }

    /** The color of titles: the bar's and the large titles'. */
    int titleColor() { return textColor(); }

    /** The screen shown. */
    TernScreen shownScreen() { return shownScreen; }

    private int secondaryColor() { return appDark ? 0xff9aa0a6 : 0xff5f6368; }

    int accent() { return tint != 0 ? tint : appDark ? 0xffa8c7fa : 0xff0b57d0; }

    /** The app's tint (mobile.tint), 0 for the platform's colors. */
    private int tint;

    /** The color of the bar's icons and back arrow: the tint, else the text's. */
    private int barTint() { return tint != 0 ? tint : textColor(); }

    /** A context in the app's scheme, for platform controls and menus:
     * with the app's tint as its accent where the build has the style
     * (TernThemed, from mobile.tint), the platform's otherwise. */
    Context themed() {
        int t = style(appDark ? "TernThemedDark" : "TernThemed");
        ContextThemeWrapper c = new ContextThemeWrapper(activity, t != 0 ? t : appDark
                ? android.R.style.Theme_DeviceDefault : android.R.style.Theme_DeviceDefault_Light);
        // The platform's menus and pickers take some colors from night
        // resources, which follow the configuration, not the theme: the
        // app's scheme (mobile.appearance) may not be the phone's.
        android.content.res.Configuration cfg = new android.content.res.Configuration();
        cfg.uiMode = (activity.getResources().getConfiguration().uiMode & ~android.content.res.Configuration.UI_MODE_NIGHT_MASK)
                | (appDark ? android.content.res.Configuration.UI_MODE_NIGHT_YES : android.content.res.Configuration.UI_MODE_NIGHT_NO);
        c.applyOverrideConfiguration(cfg);
        return c;
    }

    /** The theme of dialogs and pickers in the app's scheme, with the
     * app's tint as their accent (TernDialog, from mobile.tint). */
    int dialogTheme() {
        int t = style(appDark ? "TernDialogDark" : "TernDialog");
        if (t != 0) return t;
        return appDark ? android.R.style.Theme_DeviceDefault_Dialog_Alert : android.R.style.Theme_DeviceDefault_Light_Dialog_Alert;
    }

    /** tintText gives a text field the app's tint: its cursor, selection
     * and handles, where the theme (the dev host's) doesn't. */
    void tintText(android.widget.EditText e) {
        Object done = e.getTag(TINTED);
        if (tint == 0 || (done instanceof Integer && (Integer) done == tint)) return;
        e.setTag(TINTED, tint);
        android.graphics.drawable.GradientDrawable caret = new android.graphics.drawable.GradientDrawable();
        caret.setColor(tint);
        caret.setSize(px(2), px(20));
        e.setTextCursorDrawable(caret);
        e.setHighlightColor((tint & 0x00ffffff) | 0x66000000);
        Drawable l = e.getTextSelectHandleLeft(), r = e.getTextSelectHandleRight(), m = e.getTextSelectHandle();
        if (l != null) { l = l.mutate(); l.setTint(tint); e.setTextSelectHandleLeft(l); }
        if (r != null) { r = r.mutate(); r.setTint(tint); e.setTextSelectHandleRight(r); }
        if (m != null) { m = m.mutate(); m.setTint(tint); e.setTextSelectHandle(m); }
    }

    /** The tag key of the tint a text field has (tintText). */
    private static final int TINTED = 0x7e000001;

    /** tintButtons shows a dialog's buttons in the app's tint, after
     * show(): where the build has no tinted theme (the dev host, which
     * serves every app), the buttons still take it. */
    void tintButtons(android.app.AlertDialog d) {
        if (tint == 0) return;
        for (int which : new int[] {android.app.AlertDialog.BUTTON_POSITIVE, android.app.AlertDialog.BUTTON_NEGATIVE, android.app.AlertDialog.BUTTON_NEUTRAL}) {
            android.widget.Button b = d.getButton(which);
            if (b != null) b.setTextColor(tint);
        }
    }

    /** tintHeader colors a date picker's header (the date in large) in
     * the app's tint where the theme doesn't (the dev host). The calendar's
     * selected day keeps the theme's accent there. */
    void tintHeader(android.app.Dialog d) {
        if (tint == 0 || style(appDark ? "TernDialogDark" : "TernDialog") != 0) return;
        int id = activity.getResources().getIdentifier("date_picker_header", "id", "android");
        View h = id == 0 ? null : d.findViewById(id);
        if (h != null) h.setBackgroundColor(tint);
    }

    private final Map<String, Integer> styles = new HashMap<>();

    /** The build's style name, 0 if it has none. */
    private int style(String name) {
        Integer id = styles.get(name);
        if (id == null) {
            id = activity.getResources().getIdentifier(name, "style", activity.getPackageName());
            styles.put(name, id);
        }
        return id;
    }

    /** topEdge is called when screen s scrolls off its top or back to it:
     * a transparent bar, and the status bar above a page without a bar,
     * have no background while the page is at its top and the bar's once
     * content scrolls under them, as a scroll edge appearance does. */
    void topEdge(TernScreen s) {
        if (s != topScreen()) return;
        bar.setBackgroundColor(barBackground());
        edges();
    }

    /** Whether the top screen's page is scrolled off its top. */
    private boolean topScrolled() {
        TernScreen s = topScreen();
        return s != null && s.pageScroll.getScrollY() > 0;
    }

    private int barBackground() {
        return "transparent".equals(navbarShown) && !topScrolled() ? 0 : topBarColor();
    }

    /** The navigation bar's color: what the page paints along its top
     * edge (the "fill" patch of type top), as a Material top app bar
     * takes the surface's color, else the bar's own. */
    private int topBarColor() {
        return shownScreen != null && shownScreen.topFill != 0 ? shownScreen.topFill : barColor();
    }

    private void colors() {
        int barBg = barColor();
        bar.setBackgroundColor(barBackground());
        tabBar.setBackgroundColor(barBg);
        barLine.setBackgroundColor(appDark ? 0x33ffffff : 0x1f000000);
        tabLine.setBackgroundColor(appDark ? 0x33ffffff : 0x1f000000);
        titleView.setTextColor(textColor());
        backButton.setImageDrawable(backCloses ? Icons.close(px(24), barTint()) : Icons.back(px(24), barTint()));
        frame.setBackgroundColor(background());
        edges();
        WindowInsetsController c = activity.getWindow().getInsetsController();
        if (c != null) {
            int light = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            c.setSystemBarsAppearance(appDark ? 0 : light, light);
        }
        shownBar = "";
        tabsKey = "";
        if (!tabSpecs.isEmpty()) {
            List<TabSpec> t = tabSpecs;
            tabSpecs = new ArrayList<>();
            showTabs(t);
        }
        for (TernScreen s : screens.values()) s.restyle();
        if (started) syncStack(false);
    }

    /** edges colors the areas under the status bar and the navigation bar
     * as what is next to them. */
    private void edges() {
        boolean bare = "transparent".equals(navbarShown) || "hidden".equals(navbarShown);
        int top = bare ? (topScrolled() ? topBarColor() : 0) : bar.getVisibility() == View.VISIBLE ? topBarColor() : screenColor();
        bar.setBackgroundColor(barBackground());
        searchRow.setBackgroundColor(bar.getVisibility() == View.VISIBLE ? topBarColor() : 0);
        int bottom = tabBar.getVisibility() == View.VISIBLE ? barColor() : shownScreen != null && shownScreen.fill != 0 ? shownScreen.fill : screenColor();
        topSpace.setBackgroundColor(top);
        bottomSpace.setBackgroundColor(bottom);
        // A tab bar that came or went, a bar shown or hidden: whether a
        // scroll view runs on under the navigation bar.
        fitEdgesSoon();
    }

    private int screenColor() {
        if (shownScreen != null && shownScreen.getBackground() instanceof android.graphics.drawable.ColorDrawable) {
            return ((android.graphics.drawable.ColorDrawable) shownScreen.getBackground()).getColor();
        }
        return background();
    }

    // Accessibility.

    /** announce has TalkBack say text (a live region changed). */
    @SuppressWarnings("deprecation")
    private void announce(String text, boolean assertive) {
        if (text.isEmpty()) return;
        if (verbose) log.log("announce " + (assertive ? "assertive" : "polite") + ": " + text);
        android.view.accessibility.AccessibilityManager am = activity.getSystemService(android.view.accessibility.AccessibilityManager.class);
        if (am == null || !am.isEnabled()) return;
        // announceForAccessibility is deprecated for live regions, but
        // Go's regions are computed, not views.
        content.announceForAccessibility(text);
    }

    private float textScale = -1;
    private boolean reducedMotion, moreContrast, prefsPending;

    /** preferences tells Go the phone's text size, animation and
     * contrast settings, and applies what changes. */
    void preferences() {
        float scale = activity.getResources().getConfiguration().fontScale;
        float anim = Settings.Global.getFloat(activity.getContentResolver(), Settings.Global.ANIMATOR_DURATION_SCALE, 1f);
        boolean contrast = false;
        if (android.os.Build.VERSION.SDK_INT >= 34) {
            android.app.UiModeManager um = activity.getSystemService(android.app.UiModeManager.class);
            contrast = um != null && um.getContrast() > 0;
        }
        if (scale == textScale && (anim == 0f) == reducedMotion && contrast == moreContrast) return;
        textScale = scale;
        reducedMotion = anim == 0f;
        moreContrast = contrast;
        if (started && loading) {
            prefsPending = true;
            return;
        }
        long t0 = System.nanoTime();
        int n = apply(Ternnative.setPreferences(scale, reducedMotion, moreContrast));
        if (verbose) log.log(String.format(Locale.US, "preferences text %.2f motion %s contrast %s: %.2f ms, %d patches",
                scale, reducedMotion ? "reduce" : "full", moreContrast ? "more" : "normal", ms(t0), n));
    }

    // Dark mode.

    /** phoneDark tells Go the phone's scheme when it changes. */
    void phoneDark(boolean dark) {
        if (dark == phoneDark) return;
        phoneDark = dark;
        if (!started) return;
        if (loading) {
            darkPending = true;
            return;
        }
        long t0 = System.nanoTime();
        int n = apply(Ternnative.setDark(dark));
        if (verbose) log.log(String.format(Locale.US, "scheme %s: %.2f ms, %d patches; go %s", dark ? "dark" : "light", ms(t0), n, Ternnative.stats()));
    }

    /** rtl: the app is right to left (a dir patch). */
    private boolean rtl;

    /** useDir lays the host's own views (the toolbar, the tab bar)
     * out in the app's direction, and turns the screen transitions: a
     * screen comes in from the left in a right-to-left app. Go lays
     * the screens' content out itself. */
    private void useDir(String dir) {
        boolean r = "rtl".equals(dir);
        if (r == rtl) return;
        rtl = r;
        activity.getWindow().getDecorView().setLayoutDirection(r ? View.LAYOUT_DIRECTION_RTL : View.LAYOUT_DIRECTION_LTR);
        // The back arrow points the way screens go back.
        backButton.setScaleX(r ? -1 : 1);
    }

    /** side is 1, or -1 in a right-to-left app: the direction screens move in. */
    private float side() {
        return rtl ? -1 : 1;
    }

    /**
     * useLook applies the app's appearance and tint (a look patch). An
     * app that keeps one appearance (mobile.appearance dark or light)
     * sets it as the app's night mode, so that what the system draws for
     * it (the keyboard where it follows the app, the splash screen, system
     * dialogs) has it too; the host's own bars, dialogs and controls follow
     * the scheme Go lays the app out in. A built app also has it in its
     * manifest, which TernActivity applies before the window shows.
     */
    private void useLook(String appearance, String hex) {
        TernActivity.nightMode(activity, appearance);
        int t = 0;
        if (hex.length() == 9 && hex.startsWith("#")) {
            try {
                long v = Long.parseLong(hex.substring(1), 16);
                t = (int) (((v & 0xff) << 24) | (v >> 8));
            } catch (NumberFormatException ignored) {
                t = 0;
            }
        }
        if (t == tint) return;
        tint = t;
        colors();
    }

    /** useScheme shows the bars, the status bar and the controls in the
     * scheme the app is laid out in. */
    private void useScheme(String scheme) {
        boolean dark = "dark".equals(scheme);
        if (dark == appDark) return;
        appDark = dark;
        colors();
    }

    // Starting.

    private void contentResized() {
        int w = content.getWidth(), h = content.getHeight();
        if (w <= 0 || h <= 0) return;
        if (!started) {
            started = true;
            start(w / d, h / d);
            return;
        }
        if (Math.abs(w / d - vw) < 0.5 && Math.abs(h / d - vh) < 0.5) return;
        // While the tab bar slides away, the page keeps the height it
        // will have (hideTabs told Go): the area's passing sizes don't count.
        if (tabsSliding) return;
        if (loading || !running) {
            resizePending = true;
            return;
        }
        vw = w / d;
        vh = h / d;
        apply(Ternnative.resize(vw, vh));
    }

    private void start(float w, float h) {
        try {
            Ternnative.setFonts(new SystemFonts(d));
        } catch (Exception e) {
            log.log("system font: " + e.getMessage());
        }
        Ternnative.setDataDir(new File(activity.getFilesDir(), "tern").getPath());
        TernCrashes.start(activity);
        Ternnative.setCacheDir(new File(activity.getCacheDir(), "tern-pages").getPath());
        java.util.TimeZone zone = java.util.TimeZone.getDefault();
        Ternnative.setTimeZone(zone.getID(), zone.getOffset(System.currentTimeMillis()) / 1000);
        String s = server != null ? server : Ternnative.server();
        if (s != null && !s.isEmpty()) {
            String local = emulatorLocal(s);
            if (server != null || !local.equals(s)) Ternnative.setServer(local);
        }
        Ternnative.setWaker(this::wake);
        Ternnative.setDark(phoneDark);
        preferences();
        device.start();
        notifications.start();
        startDev();
        vw = w;
        vh = h;
        if (devServer != null) {
            waitForDev(null);
            load();
            return;
        }
        long t = System.nanoTime();
        String json;
        try {
            json = Ternnative.start(w, h, props);
        } catch (Exception e) {
            fail("The app couldn't start", e.getMessage());
            return;
        }
        registerFonts();
        apply(json);
        running = true;
        Ternnative.shown(ms(t));
    }

    /** isEmulator reports whether the app runs in the Android emulator. */
    public static boolean isEmulator() {
        return Build.FINGERPRINT.startsWith("generic") || Build.FINGERPRINT.contains("emulator")
                || Build.HARDWARE.contains("ranchu") || Build.HARDWARE.contains("goldfish") || Build.PRODUCT.contains("sdk");
    }

    /** emulatorLocal points a server on the Mac's loopback (127.0.0.1,
     * localhost) at the Mac from the emulator, where it is 10.0.2.2. */
    static String emulatorLocal(String url) {
        if (!isEmulator()) return url;
        try {
            URI u = new URI(url);
            String h = u.getHost();
            if (h == null || !(h.equals("127.0.0.1") || h.equals("localhost") || h.equals("[::1]") || h.equals("::1"))) return url;
            return new URI(u.getScheme(), u.getUserInfo(), "10.0.2.2", u.getPort(), u.getPath(), u.getQuery(), u.getFragment()).toString();
        } catch (Exception e) {
            return url;
        }
    }

    static double ms(long since) { return (System.nanoTime() - since) / 1e6; }

    // Waking.

    /** wake runs on any thread: Go has timers or responses for Tick. */
    private void wake() {
        main.post(() -> {
            if (waking) return;
            waking = true;
            // Let a burst of wakes through as one Tick.
            main.post(() -> {
                waking = false;
                tick();
            });
        });
    }

    /** tick delivers timers and responses to the app and applies the patches. */
    public void tick() {
        if (loading) {
            tickPending = true;
            return;
        }
        long t0 = System.nanoTime();
        String out;
        try {
            out = Ternnative.tick();
        } catch (Exception e) {
            report("timer or response", e);
            return;
        }
        int n = apply(out);
        if (verbose && n > 0) log.log(String.format(Locale.US, "tick: %.2f ms, %d patches; go %s", ms(t0), n, Ternnative.stats()));
    }

    private void report(String what, Exception e) {
        // Go has logged it, with the stack (TernLog).
        if (devServer != null) fail("Error in " + what, e.getMessage());
    }

    // The dev host.

    /** startDev connects the dev host to tern native dev: the URL comes
     * from the TernDevURL extra, which tern native dev passes; launched
     * from the home screen, from the last launch by tern native dev, or in
     * the emulator from the Mac's address there (10.0.2.2), or else from
     * the manifest (the Mac's Bonjour name). */
    private void startDev() {
        if (!Ternnative.isDevHost()) return;
        SharedPreferences prefs = activity.getSharedPreferences("tern", Context.MODE_PRIVATE);
        Intent in = activity.getIntent();
        String arg = in == null ? null : in.getStringExtra("TernDevURL");
        if (arg != null) prefs.edit().putString("TernLastDevURL", arg).apply();
        String url = arg != null ? arg : prefs.getString("TernLastDevURL", null);
        if (url == null) url = isEmulator() ? "http://10.0.2.2:8790" : meta("TernDevURL");
        devServer = url == null ? "" : url;
        Ternnative.configure(devServer);
        Ternnative.watch(() -> main.post(this::reload));
    }

    private String meta(String key) {
        try {
            ApplicationInfo ai = activity.getPackageManager().getApplicationInfo(activity.getPackageName(), PackageManager.GET_META_DATA);
            return ai.metaData == null ? null : ai.metaData.getString(key);
        } catch (PackageManager.NameNotFoundException e) {
            return null;
        }
    }

    /** reload loads the bundle from tern native dev again, after a change
     * or when tern native dev comes back. */
    public void reload() {
        if (!started || devServer == null) return;
        load();
    }

    /** load fetches the bundle from tern native dev and runs it, off the
     * main thread: tern native dev may be slow, stopped or out of reach,
     * and Android stops an app whose main thread doesn't answer for a few
     * seconds. Ticks and events wait until it is done. */
    private void load() {
        if (loading) {
            loadAgain = true;
            return;
        }
        loading = true;
        final boolean first = !running;
        final float w = vw, h = vh;
        final String p = props;
        final long t = System.nanoTime();
        loader.execute(() -> {
            String json = null;
            Exception err = null;
            try {
                json = first ? Ternnative.start(w, h, p) : Ternnative.reload();
            } catch (Exception e) {
                err = e;
            }
            final String out = json;
            final Exception e = err;
            main.post(() -> {
                loading = false;
                loaded(out, e, t);
                // A keyboard that opened or closed while it loaded.
                keyboard();
                if (prefsPending) {
                    prefsPending = false;
                    textScale = -1;
                    preferences();
                }
                if (darkPending) {
                    darkPending = false;
                    apply(Ternnative.setDark(phoneDark));
                }
                if (resizePending && running) {
                    resizePending = false;
                    contentResized();
                }
                if (loadAgain) {
                    loadAgain = false;
                    load();
                } else if (tickPending) {
                    tickPending = false;
                    tick();
                }
            });
        });
    }

    private void loaded(String json, Exception err, long t) {
        if (err != null) {
            String msg = String.valueOf(err.getMessage());
            if (msg.startsWith("can't reach tern native dev")) {
                // Watch starts the app when tern native dev is back.
                if (running) log.log(msg);
                else waitForDev(msg);
            } else {
                fail(running ? "Build or start failed" : "The app couldn't start in the dev host", msg);
            }
            return;
        }
        hideError();
        registerFonts();
        int n = apply(json);
        running = true;
        Ternnative.shown(ms(t));
        if (verbose) log.log("loaded: " + n + " patches");
    }

    /** waitForDev says that the dev host waits for tern native dev, and how
     * to start it; detail is why the last try failed. */
    private void waitForDev(String detail) {
        if (errorView != null) frame.removeView(errorView);
        LinearLayout box = new LinearLayout(activity);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setGravity(Gravity.CENTER);
        box.setPadding(px(32), px(32), px(32), px(32));
        box.setBackgroundColor(phoneDark ? 0xff000000 : 0xffffffff);
        box.setClickable(true);
        ProgressBar spin = new ProgressBar(activity);
        spin.setIndeterminate(true);
        box.addView(spin, new LinearLayout.LayoutParams(px(36), px(36)));
        TextView text = new TextView(activity);
        text.setGravity(Gravity.CENTER);
        int fg = phoneDark ? 0xffe6e1e5 : 0xff1c1b1f, dim = phoneDark ? 0xff9aa0a6 : 0xff5f6368;
        SpannableStringBuilder b = new SpannableStringBuilder();
        span(b, "Waiting for tern native dev\n\n", fg, 1.25f, Typeface.BOLD, false);
        span(b, "On your Mac, in your app's folder:\n", dim, 1f, Typeface.NORMAL, false);
        span(b, "go tool tern native dev -android\n\n", fg, 0.95f, Typeface.NORMAL, true);
        span(b, isEmulator()
                ? "The app starts as soon as tern native dev answers at\n"
                : "The phone and the Mac need the same network (or adb reverse tcp:8790 tcp:8790 over USB). The app starts as soon as tern native dev answers at\n",
                dim, 1f, Typeface.NORMAL, false);
        span(b, devServer == null ? "" : devServer, fg, 0.95f, Typeface.NORMAL, true);
        if (detail != null) span(b, "\n\n" + detail, dim, 0.8f, Typeface.NORMAL, false);
        text.setText(b);
        text.setTextSize(TypedValue.COMPLEX_UNIT_SP, 15);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(-1, -2);
        lp.topMargin = px(16);
        box.addView(text, lp);
        frame.addView(box, new FrameLayout.LayoutParams(-1, -1));
        errorView = box;
    }

    private static void span(SpannableStringBuilder b, String s, int color, float size, int style, boolean mono) {
        int start = b.length();
        b.append(s);
        int end = b.length();
        b.setSpan(new ForegroundColorSpan(color), start, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        if (size != 1f) b.setSpan(new RelativeSizeSpan(size), start, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        if (style != Typeface.NORMAL) b.setSpan(new StyleSpan(style), start, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        if (mono) b.setSpan(new TypefaceSpan("monospace"), start, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
    }

    /** fail shows an error over the app: red, with the message. In the dev
     * host it goes away with the next reload that works, or with a tap. */
    public void fail(String title, String message) {
        log.log(title + ": " + message);
        if (errorView != null) frame.removeView(errorView);
        ScrollView box = new ScrollView(activity);
        box.setBackgroundColor(Color.rgb(191, 26, 26));
        TextView text = new TextView(activity);
        text.setTextIsSelectable(false);
        text.setPadding(px(16), topSpace.getHeight() + px(12), px(16), px(24));
        SpannableStringBuilder b = new SpannableStringBuilder();
        span(b, title + "\n\n", 0xffffffff, 1.4f, Typeface.BOLD, false);
        span(b, message == null ? "" : message, 0xffffffff, 0.9f, Typeface.NORMAL, true);
        if (devServer != null) span(b, "\n\nFix the code and save: the app reloads. Tap to dismiss.", 0xbfffffff, 1f, Typeface.NORMAL, false);
        text.setText(b);
        text.setTextSize(TypedValue.COMPLEX_UNIT_SP, 14);
        text.setOnClickListener(v -> hideError());
        box.setOnClickListener(v -> hideError());
        box.addView(text, new ScrollView.LayoutParams(-1, -2));
        frame.addView(box, new FrameLayout.LayoutParams(-1, -1));
        errorView = box;
    }

    public void hideError() {
        if (errorView != null) frame.removeView(errorView);
        errorView = null;
    }

    /** registerFonts writes the Go fonts views may name to files, as
     * Android loads typefaces, so that text in them is as wide here as in
     * the layout. */
    private void registerFonts() {
        long n = Ternnative.fontCount();
        for (long i = 0; i < n; i++) {
            String key = Ternnative.fontKey(i);
            if (goFonts.containsKey(key)) continue;
            try {
                File dir = new File(activity.getCacheDir(), "tern-fonts");
                if (!dir.isDirectory() && !dir.mkdirs()) continue;
                File f = new File(dir, Integer.toHexString(key.hashCode()) + ".ttf");
                try (FileOutputStream out = new FileOutputStream(f)) {
                    out.write(Ternnative.fontData(i));
                }
                goFonts.put(key, Typeface.createFromFile(f));
            } catch (Exception e) {
                log.log("font " + key + ": " + e.getMessage());
            }
        }
    }

    /** font returns the typeface of a font key: a Go font's, or the system font's. */
    Typeface font(String key, double size) {
        if (key == null || key.isEmpty()) return Typeface.DEFAULT;
        Typeface f = goFonts.get(key);
        if (f != null) return f;
        return SystemFonts.typeface(key);
    }

    // Events.

    /** detail is an event's detail as JSON: one key and its value. */
    public static String detail(String key, Object value) {
        StringBuilder b = new StringBuilder("{");
        b.append(org.json.JSONObject.quote(key)).append(':');
        if (value instanceof Boolean || value instanceof Number) b.append(value);
        else b.append(org.json.JSONObject.quote(String.valueOf(value)));
        return b.append('}').toString();
    }

    /** send dispatches an event to a node in Go and applies the patches;
     * it returns the time in Go and applying, in milliseconds, and the
     * number of patches. */
    public double[] send(int node, String type, String detail) {
        if (applyDepth > 0) {
            afterApply.add(() -> send(node, type, detail));
            return new double[3];
        }
        if (loading) return new double[3];
        long t0 = System.nanoTime();
        String out;
        try {
            out = Ternnative.event(node, type, detail == null ? "" : detail);
        } catch (Exception e) {
            report(type + " handler", e);
            return new double[3];
        }
        long t1 = System.nanoTime();
        int n = apply(out);
        long t2 = System.nanoTime();
        if (verbose) {
            log.log(String.format(Locale.US, "event %s #%d: go %.2f ms, apply %.2f ms, %d patches; go %s",
                    type, node, (t1 - t0) / 1e6, (t2 - t1) / 1e6, n, Ternnative.stats()));
        }
        return new double[] {(t1 - t0) / 1e6, (t2 - t1) / 1e6, n};
    }

    /** reportScroll tells Go that a scroll view (node 0: the page of the
     * top screen) is at an offset in points. */
    public void reportScroll(int node, float x, float y) {
        TernScreen s = node == 0 ? topScreen() : null;
        if (s == null) {
            for (TernScreen c : screens.values()) {
                if (c.views.containsKey("e" + node)) {
                    s = c;
                    break;
                }
            }
        }
        if (s != null) s.reportScroll(node, x, y);
    }

    void scrolled(int screen, int node, float x, float y) {
        if (loading) return;
        apply(Ternnative.scrollScreen(screen, node, x, y));
    }

    // Navigation.

    private List<TernScreen> stack(int tab) {
        List<TernScreen> out = new ArrayList<>();
        for (int id : order) {
            TernScreen s = screens.get(id);
            if (s != null && s.tabIndex == tab) out.add(s);
        }
        return out;
    }

    /** topScreen is the screen shown: the top of the shown tab's stack. */
    public TernScreen topScreen() {
        List<TernScreen> st = stack(shownStack());
        if (!st.isEmpty()) return st.get(st.size() - 1);
        return order.isEmpty() ? null : screens.get(order.get(order.size() - 1));
    }

    /** All screens' views, by key (keys are unique across screens). */
    public Map<String, View> views() {
        Map<String, View> all = new HashMap<>();
        for (TernScreen s : screens.values()) all.putAll(s.views);
        return all;
    }

    /** back pops the shown stack, as the back button and gesture do; it
     * returns false at a stack's first screen. */
    public boolean back() {
        if (loading) return true;
        List<TernScreen> st = stack(shownStack());
        if (st.size() < 2) return closeShown();
        TernScreen top = st.get(st.size() - 1);
        screens.remove(top.id);
        order.remove(Integer.valueOf(top.id));
        syncStack(true);
        TernScreen now = st.get(st.size() - 2);
        try {
            apply(Ternnative.back(now.id));
        } catch (Exception e) {
            report("back", e);
        }
        return true;
    }

    /**
     * closeShown closes the presented stack shown (back on its first
     * screen, its close button): Go goes back to the top screen of the
     * stack under it. False without one.
     */
    private boolean closeShown() {
        if (modals.isEmpty()) return false;
        int below = modals.size() > 1 ? modals.get(modals.size() - 2) : activeTab;
        List<TernScreen> bs = stack(below);
        if (bs.isEmpty()) return false;
        try {
            apply(Ternnative.back(bs.get(bs.size() - 1).id));
        } catch (Exception e) {
            report("back", e);
        }
        return true;
    }

    /** When the app last gave a field the keyboard (TapAway). */
    long focusedAt;

    /** leaveFocus closes the keyboard and clears the focus of the field
     * being edited, if it is in from (or anywhere, for null). */
    private void leaveFocus(View from) {
        View f = activity.getCurrentFocus();
        if (f == null) return;
        if (from != null) {
            View v = f;
            while (v != null && v != from) v = v.getParent() instanceof View ? (View) v.getParent() : null;
            if (v == null) return;
        }
        InputMethodManager im = (InputMethodManager) activity.getSystemService(Context.INPUT_METHOD_SERVICE);
        if (im != null) im.hideSoftInputFromWindow(f.getWindowToken(), 0);
        f.clearFocus();
    }

    /** syncStack shows the shown tab's top screen, its title and bar items. */
    private void syncStack(boolean animated) {
        List<TernScreen> st = stack(shownStack());
        TernScreen top = st.isEmpty() ? null : st.get(st.size() - 1);
        TernScreen old = shownScreen;
        int contentTop = content.getTop();
        if (top != old) {
            // A field on the screen that leaves keeps no keyboard, as on
            // iOS, where a push or a pop takes the field out of the window.
            if (old != null) leaveFocus(old);
            boolean push = old != null && top != null && st.contains(old);
            // A presented stack opens over the one shown, or closes.
            boolean presents = old != null && top != null && modals.contains(top.tabIndex) && old.tabIndex != top.tabIndex
                    && modals.indexOf(top.tabIndex) > modals.indexOf(old.tabIndex);
            // (A presented stack's index comes after every tab's.)
            boolean dismisses = old != null && top != null && old.tabIndex != top.tabIndex
                    && !modals.contains(old.tabIndex) && old.tabIndex >= Math.max(1, tabSpecs.size());
            if (top != null && top.getParent() == null) content.addView(top, new FrameLayout.LayoutParams(-1, -1));
            if (top != null) top.setVisibility(View.VISIBLE);
            shownScreen = top;
            if (animated && old != null && top != null && old.getParent() != null && (presents || dismisses)) {
                float h = content.getHeight();
                if (presents) {
                    top.bringToFront();
                    top.setTranslationY(h);
                    top.animate().translationY(0).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).withEndAction(() -> hide(old)).start();
                } else {
                    old.bringToFront();
                    unshift(top);
                    top.setTranslationY(0);
                    old.animate().translationY(h).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).withEndAction(() -> {
                        old.setTranslationY(0);
                        hide(old);
                    }).start();
                }
            } else if (animated && old != null && top != null && old.getParent() != null) {
                float w = content.getWidth();
                if (push) {
                    // The new screen slides in over the old one, which
                    // moves a little the same way and dims.
                    top.bringToFront();
                    top.setTranslationX(w * side());
                    top.animate().translationX(0).setDuration(PUSH_MS).setInterpolator(EMPHASIZED)
                            .withEndAction(() -> hide(old)).start();
                    old.animate().translationX(-w / 4 * side()).alpha(0.85f).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).start();
                } else {
                    // Back: the old screen leaves to the side, from where
                    // the back gesture left it, and the one below comes
                    // back from where a push put it.
                    old.bringToFront();
                    boolean gesture = backGesture == old;
                    backGesture = null;
                    if (!gesture) {
                        top.setTranslationX(-w / 4 * side());
                        top.setAlpha(0.85f);
                    }
                    top.animate().translationX(0).alpha(1).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).start();
                    old.animate().translationX(w * side()).setDuration(gesture ? POP_GESTURE_MS : PUSH_MS)
                            .setInterpolator(gesture ? DECELERATE : EMPHASIZED).withEndAction(() -> hide(old)).start();
                }
            } else {
                if (top != null && backGesture != top) {
                    top.animate().cancel();
                    unshift(top);
                }
                if (old != null) hide(old);
            }
        }
        for (int i = 0; i < content.getChildCount(); i++) {
            View c = content.getChildAt(i);
            if (c != top && c != old && c.getVisibility() != View.GONE) c.setVisibility(View.GONE);
        }
        // Screens that are gone leave the content.
        for (int i = content.getChildCount() - 1; i >= 0; i--) {
            View c = content.getChildAt(i);
            if (c instanceof TernScreen && !screens.containsValue(c) && c != old) content.removeView(c);
        }
        showBar(top, st.size());
        if (animated && old != null && old != top && old.getParent() != null) keepPlace(old, contentTop);
        if (top != null) {
            // A pane with a title: TalkBack reads the new screen's title
            // when it shows (a push, a pop, a tab switch).
            String t = top.title == null || top.title.isEmpty()
                    ? (activeTab < tabSpecs.size() ? tabSpecs.get(activeTab).title : "") : top.title;
            CharSequence was = top.getAccessibilityPaneTitle();
            if (t != null && !t.isEmpty() && (was == null || !t.contentEquals(was))) top.setAccessibilityPaneTitle(t);
            if (old != null && old != top) old.setAccessibilityPaneTitle(null);
        }
        backCallback(st.size() > 1 || !modals.isEmpty());
        List<TernScreen> tabStack = stack(activeTab);
        TernScreen tabTop = tabStack.isEmpty() ? null : tabStack.get(tabStack.size() - 1);
        hideTabs(!modals.isEmpty() || (tabTop != null && noTabs.contains(tabTop.id)), animated);
        keyboard();
        edges();
    }

    /**
     * hideTabs hides the tab bar while the screen on top says so
     * (data-native-tabs="hidden"), as a pushed screen hides it on iOS: the
     * bar leaves sideways with the screen that is covered, and comes back
     * with it on Back. The page's area takes the bar's room at once, so
     * the new screen is laid out for its final height from its first
     * frame: during the slide, the bar is drawn over it (the area runs
     * under the bar), and no screen jumps when it is gone.
     */
    private void hideTabs(boolean hide, boolean animated) {
        if (hide == tabsHidden || tabSpecs.isEmpty()) return;
        tabsHidden = hide;
        tabsSliding = false;
        tabBar.animate().cancel();
        tabLine.animate().cancel();
        float w = frame.getWidth() * side();
        int room = tabBar.getHeight() + tabLine.getHeight();
        if (hide) {
            Runnable gone = () -> {
                tabsSliding = false;
                if (!tabsHidden) return;
                tabBar.setTranslationX(0);
                tabLine.setTranslationX(0);
                tabBar.setVisibility(View.GONE);
                tabLine.setVisibility(View.GONE);
                underTabs(0, 0);
                keyboard();
                edges();
                content.post(this::contentResized);
            };
            if (animated && room > 0 && tabBar.getVisibility() == View.VISIBLE) {
                underTabs(room, content.getHeight() + room);
                // Go lays the screens out for the taller area now, before
                // the push's first frame, rather than when the area has
                // been measured again.
                if (running && !loading && content.getHeight() > 0) {
                    vw = content.getWidth() / d;
                    vh = (content.getHeight() + room) / d;
                    apply(Ternnative.resize(vw, vh));
                    tabsSliding = true;
                }
                tabBar.animate().translationX(-w).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).withEndAction(gone).start();
                tabLine.animate().translationX(-w).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).start();
            } else gone.run();
        } else {
            tabBar.setVisibility(View.VISIBLE);
            tabLine.setVisibility(View.VISIBLE);
            if (animated) {
                // Over the page's area until it is back in place, then
                // the area gives its room back.
                underTabs(px(68) + Math.max(1, Math.round(d * 0.5f)), content.getHeight());
                tabBar.setTranslationX(-w);
                tabLine.setTranslationX(-w);
                tabLine.animate().translationX(0).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).start();
                tabBar.animate().translationX(0).setDuration(PUSH_MS).setInterpolator(EMPHASIZED).withEndAction(() -> {
                    if (!tabsHidden) underTabs(0, 0);
                }).start();
            } else {
                tabBar.setTranslationX(0);
                tabLine.setTranslationX(0);
                underTabs(0, 0);
            }
            edges();
        }
    }

    /** tabsSliding: the tab bar slides away and the page already has its room. */
    private boolean tabsSliding;

    /** underTabs runs the page's area under the tab bar by room pixels
     * (0: above it, as laid out), with the bar drawn over it: the area
     * gets the fixed height h, as LinearLayout's measure ignores negative
     * margins. */
    private void underTabs(int room, int h) {
        LinearLayout.LayoutParams cp = (LinearLayout.LayoutParams) content.getLayoutParams();
        LinearLayout.LayoutParams lp = (LinearLayout.LayoutParams) tabLine.getLayoutParams();
        if (room > 0) {
            cp.height = h;
            cp.weight = 0;
            lp.topMargin = -room;
        } else {
            cp.height = 0;
            cp.weight = 1;
            lp.topMargin = 0;
        }
        content.setLayoutParams(cp);
        tabLine.setLayoutParams(lp);
        float z = room > 0 ? 2 : 0;
        tabBar.setTranslationZ(z);
        tabLine.setTranslationZ(z);
    }

    /**
     * keepPlace keeps the screen that leaves where it was while the bar
     * comes or goes with the push or pop (the page area moves by the
     * bar's height): it moves the other way until it is hidden.
     */
    private void keepPlace(TernScreen leaving, int contentTop) {
        content.getViewTreeObserver().addOnPreDrawListener(new android.view.ViewTreeObserver.OnPreDrawListener() {
            @Override
            public boolean onPreDraw() {
                content.getViewTreeObserver().removeOnPreDrawListener(this);
                int moved = content.getTop() - contentTop;
                if (moved != 0 && leaving != shownScreen && leaving.getVisibility() == View.VISIBLE) {
                    leaving.setTranslationY(leaving.getTranslationY() - moved);
                }
                return true;
            }
        });
    }

    private void hide(TernScreen s) {
        s.animate().cancel();
        unshift(s);
        if (s != shownScreen) s.setTranslationY(0);
        if (s == shownScreen) return;
        s.setVisibility(View.GONE);
        if (!screens.containsValue(s)) content.removeView(s);
    }

    // The search field (data-native-search): a SearchView under the bar.

    private final FrameLayout searchRow;
    private final SearchView searchView;
    /** The node of the input the search field stands for (0: none shown),
     * and the text Go has. */
    private int searchShown;
    private String searchSent = "";
    private boolean settingSearch;

    /** showSearch shows the top screen's search field, if it has one and
     * a bar. */
    private void showSearch(TernScreen top, String nb) {
        int node = top == null || "hidden".equals(nb) ? 0 : top.searchNode;
        int vis = node == 0 ? View.GONE : View.VISIBLE;
        if (searchRow.getVisibility() != vis) searchRow.setVisibility(vis);
        searchShown = node;
        if (node == 0) return;
        searchView.setQueryHint(top.searchHint);
        searchView.setContentDescription(top.searchLabel.isEmpty() ? null : top.searchLabel);
        searchSent = top.searchValue;
        if (!searchView.getQuery().toString().equals(top.searchValue)) {
            settingSearch = true;
            searchView.setQuery(top.searchValue, false);
            settingSearch = false;
        }
        styleSearch();
    }

    /** styleSearch draws the field as Material 3's search bar: a pill in
     * the surface's container color, without the platform's underline. */
    private void styleSearch() {
        searchRow.setBackgroundColor(bar.getVisibility() == View.VISIBLE ? barBackground() : background());
        GradientDrawable pill = new GradientDrawable();
        pill.setCornerRadius(px(24));
        pill.setColor(appDark ? 0xff2b2930 : 0xffece6f0);
        searchView.setBackground(pill);
        android.content.res.Resources res = activity.getResources();
        View plate = searchView.findViewById(res.getIdentifier("android:id/search_plate", null, null));
        if (plate != null) plate.setBackground(null);
        TextView text = searchView.findViewById(res.getIdentifier("android:id/search_src_text", null, null));
        if (text != null) {
            text.setTextColor(textColor());
            text.setHintTextColor(secondaryColor());
            text.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
            if (!(searchView.getContentDescription() == null)) text.setContentDescription(searchView.getContentDescription());
        }
        for (String name : new String[] {"search_mag_icon", "search_close_btn"}) {
            View v = searchView.findViewById(res.getIdentifier("android:id/" + name, null, null));
            if (v instanceof ImageView) ((ImageView) v).setColorFilter(secondaryColor());
        }
    }

    /** searchInput tells the app that the field's text is t: an input event. */
    private void searchInput(String t) {
        if (searchShown == 0 || t.equals(searchSent)) return;
        searchSent = t;
        TernScreen top = topScreen();
        if (top != null && top.searchNode == searchShown) top.searchValue = t;
        send(searchShown, "input", "{\"value\":" + org.json.JSONObject.quote(t) + "}");
    }

    /** searchSubmit is the keyboard's Search key: keydown Enter and the
     * web's search event, and the keyboard goes. */
    private void searchSubmit(String t) {
        if (searchShown == 0) return;
        searchInput(t);
        int node = searchShown;
        send(node, "keydown", "{\"key\":\"Enter\",\"code\":\"Enter\"}");
        send(node, "search", null);
        send(node, "keyup", "{\"key\":\"Enter\",\"code\":\"Enter\"}");
        searchView.clearFocus();
    }

    /** showBar shows the top screen's title, back button and bar items. A
     * stack's only screen without a title has no bar. */
    private void showBar(TernScreen top, int depth) {
        String title = top != null ? top.title : "";
        if (top == null && activeTab < tabSpecs.size()) title = tabSpecs.get(activeTab).title;
        if (title == null) title = "";
        String nb = top == null ? "" : navbars.getOrDefault(top.id, "");
        boolean bare = "hidden".equals(nb)
                || (nb.isEmpty() && depth <= 1 && modals.isEmpty() && title.isEmpty() && (top == null || top.bar.isEmpty()));
        int vis = bare ? View.GONE : View.VISIBLE;
        if (bar.getVisibility() != vis) bar.setVisibility(vis);
        int lineVis = bare || "transparent".equals(nb) ? View.GONE : View.VISIBLE;
        if (barLine.getVisibility() != lineVis) barLine.setVisibility(lineVis);
        useNavbar(nb);
        titleView.setText(title);
        // A stack's first screen with a title has a large title, which
        // collapses into the bar as the page scrolls (followTitle); a
        // screen without a bar or with a transparent one has none.
        largeBar = depth <= 1 && !title.isEmpty() && nb.isEmpty();
        if (top != null) top.largeTitle(largeBar ? title : null);
        titleView.setTextSize(TypedValue.COMPLEX_UNIT_SP, largeBar ? 22 : 20);
        titleView.setTypeface(Typeface.create(Typeface.DEFAULT, largeBar ? 600 : 500, false));
        followTitle(top);
        // A presented stack's first screen closes it: a close button.
        boolean closes = depth <= 1 && !modals.isEmpty();
        if (closes != backCloses) {
            backCloses = closes;
            backButton.setImageDrawable(closes ? Icons.close(px(24), barTint()) : Icons.back(px(24), barTint()));
            backButton.setContentDescription(closes ? "Close" : "Back");
        }
        backButton.setVisibility(depth > 1 || closes ? View.VISIBLE : View.GONE);
        ((LinearLayout.LayoutParams) titleView.getLayoutParams()).setMarginStart(depth > 1 || closes ? px(4) : px(12));
        showSearch(top, nb);
        String key = (top == null ? "" : top.id + ":" + top.barKey) + ":" + appDark;
        if (key.equals(shownBar)) return;
        shownBar = key;
        actions.removeAllViews();
        if (top == null) return;
        // Leading items first: Android's bar has no leading side but the
        // back button.
        List<BarSpec> items = new ArrayList<>();
        for (BarSpec b : top.bar) if (b.lead) items.add(b);
        for (BarSpec b : top.bar) if (!b.lead) items.add(b);
        for (BarSpec it : items) actions.addView(barButton(it));
    }

    /** env(safe-area-inset-top) under a transparent bar, as Go was told, in dp. */
    private float safeTop = -1;

    /** safeArea tells Go how much of a page under a transparent bar the
     * status bar (top pixels) and the bar cover: env(safe-area-inset-top). */
    private void safeArea(int top) {
        float t = top / d + 64;
        if (Math.abs(t - safeTop) < 0.5f) return;
        safeTop = t;
        // Without a bar, the page runs under the status bar alone.
        boolean now = started && !loading && running;
        if (now) apply(Ternnative.setSafeArea(t, 0, 0, 0));
        else Ternnative.setSafeArea(t, 0, 0, 0);
        if (now) apply(Ternnative.setStatusBar(top / d));
        else Ternnative.setStatusBar(top / d);
    }

    /**
     * useNavbar lays the bar out for the screen on top: over the page,
     * without background or title, for a transparent bar (the page runs
     * under it and the status bar); in the column above it otherwise.
     */
    private void useNavbar(String nb) {
        boolean clear = "transparent".equals(nb);
        // Without a bar the page runs under the status bar too, from the
        // top of the display.
        boolean bleed = clear || "hidden".equals(nb);
        navbarShown = nb;
        // The status bar's space and the bar take no room in the column:
        // their negative bottom margins pull the page up under them.
        // (LinearLayout ignores a weighted child's negative margins when it
        // shares out the room, so the page's own margin can't do this.)
        int status = topSpace.getLayoutParams().height;
        LinearLayout.LayoutParams sp = (LinearLayout.LayoutParams) topSpace.getLayoutParams();
        LinearLayout.LayoutParams bp = (LinearLayout.LayoutParams) bar.getLayoutParams();
        int spDown = bleed ? -status : 0, bpTop = clear ? status : 0, bpDown = clear ? -(status + px(64)) : 0;
        if (sp.bottomMargin != spDown) {
            sp.bottomMargin = spDown;
            topSpace.setLayoutParams(sp);
        }
        if (bp.topMargin != bpTop || bp.bottomMargin != bpDown) {
            bp.topMargin = bpTop;
            bp.bottomMargin = bpDown;
            bar.setLayoutParams(bp);
        }
        bar.setTranslationZ(clear ? 1 : 0);
        topSpace.setTranslationZ(bleed ? 1 : 0);
        bar.setBackgroundColor(barBackground());
        titleView.setVisibility(clear ? View.INVISIBLE : View.VISIBLE);
        edges();
    }

    /** avatar is a bar item with data-native-avatar: a round picture, its
     * image or else its initials, in the page's colors for them (Avatar's
     * circle), else on the accent's soft color. */
    private View avatar(BarSpec it) {
        FrameLayout box = new FrameLayout(activity);
        actionsParams(box, px(48));
        FrameLayout circle = new FrameLayout(activity);
        int side = px(32);
        circle.setOutlineProvider(new ViewOutlineProvider() {
            @Override public void getOutline(View v, Outline o) { o.setOval(0, 0, v.getWidth(), v.getHeight()); }
        });
        circle.setClipToOutline(true);
        circle.setBackgroundColor(it.avbg != null ? Frames.color(it.avbg) : (accent() & 0x00ffffff) | 0x29000000);
        TextView t = new TextView(activity);
        t.setText(it.av);
        t.setTextColor(it.avfg != null ? Frames.color(it.avfg) : accent());
        t.setTextSize(TypedValue.COMPLEX_UNIT_SP, 13);
        // The initials shrink to fit the circle, on one line.
        t.setMaxLines(1);
        t.setIncludeFontPadding(false);
        t.setPadding(px(2), 0, px(2), 0);
        t.setAutoSizeTextTypeUniformWithConfiguration(6, 13, 1, TypedValue.COMPLEX_UNIT_SP);
        t.setTypeface(Typeface.create(Typeface.DEFAULT, 600, false));
        t.setGravity(Gravity.CENTER);
        t.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);
        circle.addView(t, new FrameLayout.LayoutParams(-1, -1));
        if (it.img != null && !it.img.isEmpty()) {
            ImageView img = new ImageView(activity);
            img.setScaleType(ImageView.ScaleType.CENTER_CROP);
            img.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);
            circle.addView(img, new FrameLayout.LayoutParams(-1, -1));
            android.graphics.Bitmap b = TernImages.cached(it.img);
            if (b != null) img.setImageBitmap(b);
            else TernImages.load(activity, it.img, bm -> { if (bm != null) img.setImageBitmap(bm); });
        }
        box.addView(circle, new FrameLayout.LayoutParams(side, side, Gravity.CENTER));
        box.setContentDescription(it.s);
        box.setEnabled(!it.off);
        box.setAlpha(it.off ? 0.4f : 1f);
        box.setClickable(true);
        box.setOnClickListener(x -> { if (it.n != 0) send(it.n, "click", null); });
        return box;
    }

    private View barButton(BarSpec it) {
        if (it.av != null && !it.av.isEmpty() && (it.items == null || it.items.isEmpty())) return avatar(it);
        boolean menu = it.items != null && !it.items.isEmpty();
        String iconName = it.i != null && !it.i.isEmpty() ? it.i : menu ? "ellipsis.circle" : null;
        Drawable icon = Icons.icon(iconName, px(24), barTint());
        View v;
        if (icon != null) {
            ImageView b = new ImageView(activity);
            b.setImageDrawable(icon);
            b.setScaleType(ImageView.ScaleType.CENTER);
            v = b;
            actionsParams(v, px(48));
        } else {
            TextView b = new TextView(activity);
            b.setText(it.s == null ? "" : it.s);
            b.setTextColor(accent());
            b.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
            b.setTypeface(Typeface.create(Typeface.DEFAULT, 500, false));
            b.setGravity(Gravity.CENTER);
            b.setPadding(px(12), 0, px(12), 0);
            v = b;
            actionsParams(v, -2);
        }
        v.setContentDescription(it.s);
        v.setEnabled(!it.off);
        v.setAlpha(it.off ? 0.4f : 1f);
        GradientDrawable ripple = new GradientDrawable();
        ripple.setColor(0);
        v.setBackground(ripple);
        v.setOnClickListener(x -> {
            if (menu) barMenu(x, it);
            else if (it.n != 0) send(it.n, "click", null);
        });
        return v;
    }

    private void actionsParams(View v, int w) {
        v.setLayoutParams(new LinearLayout.LayoutParams(w, px(48)));
    }

    /** barMenu shows a bar item's menu: its title, then its items. */
    /** Whether the bar shows a large title's screen. */
    private boolean largeBar;
    /** Whether the back button is a presented stack's close button. */
    private boolean backCloses;

    /** followTitle shows the bar's title once the shown screen's large
     * title has scrolled under the bar, fading it in over the title's last
     * third, and the bar's line with it, as iOS's bar does. */
    void followTitle(TernScreen s) {
        float a = 1;
        if (largeBar && s != null && s.header != null) {
            int h = s.headerHeight(), shown = s.headerShown();
            a = shown <= 0 ? 1 : Math.max(0, Math.min(1, (h / 3f - shown) / (h / 3f)));
        }
        if (titleView.getAlpha() != a) titleView.setAlpha(a);
        if (barLine.getAlpha() != a) barLine.setAlpha(a);
        // TalkBack reads the large title while it shows, the bar's once it
        // has collapsed.
        int imp = a < 0.5f ? View.IMPORTANT_FOR_ACCESSIBILITY_NO : View.IMPORTANT_FOR_ACCESSIBILITY_AUTO;
        if (titleView.getImportantForAccessibility() != imp) titleView.setImportantForAccessibility(imp);
    }

    private void barMenu(View anchor, BarSpec it) {
        PopupMenu m = new PopupMenu(themed(), anchor, Gravity.END);
        Menu menu = m.getMenu();
        if (it.s != null && !it.s.isEmpty()) menu.add(Menu.NONE, -1, 0, it.s).setEnabled(false);
        List<BarSpec> byId = new ArrayList<>();
        menuItems(menu, it.items, byId, new int[] {1}, 0, new int[] {1});
        // Groups part with a line, as UIMenu's inline groups do.
        menu.setGroupDividerEnabled(true);
        if (android.os.Build.VERSION.SDK_INT >= 29) m.setForceShowIcon(true);
        m.setOnMenuItemClickListener(mi -> {
            if (mi.getItemId() < 0 || mi.getItemId() >= byId.size() || mi.hasSubMenu()) return false;
            BarSpec sub = byId.get(mi.getItemId());
            if (sub != null && sub.n != 0) send(sub.n, "click", null);
            return true;
        });
        m.show();
    }

    /** menuItems adds a bar menu's entries to menu: groups (parted by a
     * line), submenus, and items with their icons and checked states;
     * byId is each item by its id. */
    private void menuItems(Menu menu, List<BarSpec> items, List<BarSpec> byId, int[] group, int g, int[] order) {
        for (BarSpec sub : items) {
            if (sub.items != null && !sub.items.isEmpty() && sub.grp) {
                menuItems(menu, sub.items, byId, group, group[0]++, order);
                continue;
            }
            CharSequence label = sub.s == null ? "" : sub.s;
            if (sub.bad) {
                android.text.SpannableString red = new android.text.SpannableString(label);
                red.setSpan(new android.text.style.ForegroundColorSpan(0xffd93025), 0, red.length(), android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                label = red;
            }
            android.graphics.drawable.Drawable icon = sub.i == null || sub.i.isEmpty() ? null : Icons.icon(sub.i, px(24), sub.bad ? 0xffd93025 : textColor());
            int id = byId.size();
            byId.add(sub);
            if (sub.items != null && !sub.items.isEmpty()) {
                android.view.SubMenu sm = menu.addSubMenu(g, id, order[0]++, label);
                if (icon != null) sm.setIcon(icon);
                sm.setHeaderTitle(label);
                menuItems(sm, sub.items, byId, group, 0, new int[] {1});
                continue;
            }
            android.view.MenuItem mi = menu.add(g, id, order[0]++, label);
            mi.setEnabled(!sub.off);
            if (icon != null) mi.setIcon(icon);
            if (sub.chk != null) {
                mi.setCheckable(true);
                mi.setChecked("on".equals(sub.chk));
                if (sub.radio) menu.setGroupCheckable(g, true, true);
            }
        }
    }

    // Transitions. Pushing and popping slide the screens with Material's
    // emphasized easing; on Android 14 and later the back gesture is
    // predictive: the screen follows the finger, shrinking a little with
    // rounded corners over the screen below, and the release finishes or
    // cancels the pop (OnBackAnimationCallback).

    private static final int PUSH_MS = 300, POP_GESTURE_MS = 200;
    private static final android.animation.TimeInterpolator EMPHASIZED = new android.view.animation.PathInterpolator(0.2f, 0f, 0f, 1f);
    private static final android.animation.TimeInterpolator DECELERATE = new android.view.animation.DecelerateInterpolator(1.5f);

    /** The screen the back gesture moves, while one runs; null otherwise. */
    private TernScreen backGesture;
    private TernScreen backBelow;

    /** unshift puts a screen back where it belongs, after a transition. */
    private void unshift(TernScreen s) {
        s.setTranslationX(0);
        s.setScaleX(1);
        s.setScaleY(1);
        s.setAlpha(1);
        if (s.getClipToOutline()) {
            s.setClipToOutline(false);
            s.setOutlineProvider(android.view.ViewOutlineProvider.BACKGROUND);
        }
    }

    private void backStarted() {
        if (loading) return;
        List<TernScreen> st = stack(shownStack());
        if (st.size() < 2) return;
        TernScreen top = st.get(st.size() - 1), below = st.get(st.size() - 2);
        if (top != shownScreen) return;
        top.animate().cancel();
        below.animate().cancel();
        if (below.getParent() == null) content.addView(below, 0, new FrameLayout.LayoutParams(-1, -1));
        below.setVisibility(View.VISIBLE);
        below.setTranslationX(-content.getWidth() / 4f * side());
        below.setAlpha(0.85f);
        top.bringToFront();
        final float r = 28 * d;
        top.setOutlineProvider(new android.view.ViewOutlineProvider() {
            @Override
            public void getOutline(View v, android.graphics.Outline o) {
                o.setRoundRect(0, 0, v.getWidth(), v.getHeight(), r * Math.min(1, Math.abs(v.getTranslationX()) / (v.getWidth() * 0.1f + 1)));
            }
        });
        top.setClipToOutline(true);
        backGesture = top;
        backBelow = below;
    }

    /** backProgress moves the screens with the gesture: p from 0 to 1. */
    private void backProgress(float p, boolean fromLeft) {
        TernScreen top = backGesture;
        if (top == null) return;
        float w = content.getWidth();
        float scale = 1 - 0.1f * p;
        top.setScaleX(scale);
        top.setScaleY(scale);
        // Follows the finger: away from the edge the swipe started at.
        top.setTranslationX((fromLeft ? 1 : -1) * p * w * 0.3f);
        top.invalidateOutline();
        if (backBelow != null) {
            backBelow.setTranslationX(-w / 4 * side() * (1 - p));
            backBelow.setAlpha(0.85f + 0.15f * p);
        }
    }

    private void backCancelled() {
        TernScreen top = backGesture, below = backBelow;
        backGesture = null;
        backBelow = null;
        if (top == null) return;
        top.animate().translationX(0).scaleX(1).scaleY(1).setDuration(POP_GESTURE_MS).setInterpolator(DECELERATE)
                .withEndAction(() -> unshift(top)).start();
        if (below != null && below != shownScreen) {
            below.animate().translationX(-content.getWidth() / 4f * side()).setDuration(POP_GESTURE_MS).setInterpolator(DECELERATE)
                    .withEndAction(() -> hide(below)).start();
        }
    }

    private void backInvoked() {
        backBelow = null;
        if (!back()) {
            backGesture = null;
            activity.finish();
        }
    }

    private void backCallback(boolean on) {
        if (Build.VERSION.SDK_INT < 33) return;
        OnBackInvokedDispatcher disp = activity.getOnBackInvokedDispatcher();
        if (backCallback == null) {
            if (Build.VERSION.SDK_INT >= 34) {
                backCallback = new android.window.OnBackAnimationCallback() {
                    @Override
                    public void onBackStarted(android.window.BackEvent e) { backStarted(); }

                    @Override
                    public void onBackProgressed(android.window.BackEvent e) {
                        backProgress(e.getProgress(), e.getSwipeEdge() == android.window.BackEvent.EDGE_LEFT);
                    }

                    @Override
                    public void onBackCancelled() { backCancelled(); }

                    @Override
                    public void onBackInvoked() { backInvoked(); }
                };
            } else {
                backCallback = (OnBackInvokedCallback) this::back;
            }
        }
        if (on && !backRegistered) {
            disp.registerOnBackInvokedCallback(OnBackInvokedDispatcher.PRIORITY_DEFAULT, (OnBackInvokedCallback) backCallback);
            backRegistered = true;
        } else if (!on && backRegistered) {
            disp.unregisterOnBackInvokedCallback((OnBackInvokedCallback) backCallback);
            backRegistered = false;
        }
    }

    // Tabs.

    /** showTabs shows the tab bar, a stack for each tab. */
    private void showTabs(List<TabSpec> tabs) {
        StringBuilder k = new StringBuilder();
        for (TabSpec t : tabs) k.append(t.path).append('\t').append(t.title).append('\t').append(t.icon).append('\n');
        if (k.toString().equals(tabsKey) && tabSpecs.size() == tabs.size()) {
            highlightTabs();
            return;
        }
        tabsKey = k.toString();
        tabSpecs = tabs;
        tabBar.removeAllViews();
        int vis = tabs.isEmpty() || tabsHidden ? View.GONE : View.VISIBLE;
        tabBar.setVisibility(vis);
        tabLine.setVisibility(vis);
        for (int i = 0; i < tabs.size(); i++) {
            final int index = i;
            TabSpec t = tabs.get(i);
            LinearLayout item = new LinearLayout(activity);
            item.setOrientation(LinearLayout.VERTICAL);
            item.setGravity(Gravity.CENTER);
            item.setContentDescription(t.title);
            FrameLayout pill = new FrameLayout(activity);
            ImageView icon = new ImageView(activity);
            icon.setScaleType(ImageView.ScaleType.CENTER);
            Drawable dr = Icons.icon(t.icon, px(24), secondaryColor());
            if (dr != null) icon.setImageDrawable(dr);
            pill.addView(icon, new FrameLayout.LayoutParams(-1, -1));
            item.addView(pill, new LinearLayout.LayoutParams(px(56), px(30)));
            TextView label = new TextView(activity);
            label.setText(t.title);
            label.setTextSize(TypedValue.COMPLEX_UNIT_SP, 12);
            label.setGravity(Gravity.CENTER);
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(-2, -2);
            lp.topMargin = px(4);
            item.addView(label, lp);
            item.setOnClickListener(v -> selectTab(index));
            tabBar.addView(item, new LinearLayout.LayoutParams(0, -1, 1));
        }
        highlightTabs();
        keyboard();
        edges();
    }

    private void highlightTabs() {
        for (int i = 0; i < tabBar.getChildCount(); i++) {
            LinearLayout item = (LinearLayout) tabBar.getChildAt(i);
            boolean on = i == activeTab;
            FrameLayout pill = (FrameLayout) item.getChildAt(0);
            ImageView icon = (ImageView) pill.getChildAt(0);
            TextView label = (TextView) item.getChildAt(1);
            int c = on ? (tint != 0 ? tint : appDark ? 0xffe6e1e5 : 0xff1c1b1f) : secondaryColor();
            if (icon.getDrawable() instanceof Icons.Glyph) ((Icons.Glyph) icon.getDrawable()).setColor(c);
            label.setTextColor(c);
            label.setTypeface(Typeface.create(Typeface.DEFAULT, on ? 700 : 500, false));
            GradientDrawable g = new GradientDrawable();
            g.setCornerRadius(px(15));
            g.setColor(on ? (tint != 0 ? (tint & 0xffffff) | 0x33000000 : appDark ? 0x40a8c7fa : 0x260b57d0) : 0);
            pill.setBackground(g);
            item.setSelected(on);
        }
    }

    /** selectTab shows tab i, as a tap on the tab bar does. */
    public void selectTab(int i) {
        if (loading || i < 0 || i >= tabSpecs.size()) return;
        // The field being edited belongs to the tab left: close its
        // keyboard, as UIKit does when the field leaves the window.
        if (i != activeTab) leaveFocus(null);
        activeTab = i;
        highlightTabs();
        syncStack(false);
        try {
            apply(Ternnative.selectTab(i));
        } catch (Exception e) {
            report("tab", e);
        }
    }

    // Patches.

    /** apply applies a JSON list of patches and returns how many there were. */
    public int apply(String json) {
        if (json == null || json.isEmpty() || json.equals("[]")) return 0;
        applyDepth++;
        try {
            return applyPatches(json);
        } finally {
            if (--applyDepth == 0) afterApplying();
        }
    }

    /** How deep apply is, and what waits until it is done: events the
     * patches caused (send), such as a focused field that goes away
     * losing focus. Go hears them after the patches, or the rest of the
     * patches, made before them, would overwrite what they change. */
    private int applyDepth;
    private final List<Runnable> afterApply = new ArrayList<>();

    /** afterApplying runs what waited for the patches, then tells Go the
     * keyboard's height again: it may have closed while they were
     * applied (keyboard() waits then), or the screen on top changed. */
    private void afterApplying() {
        while (!afterApply.isEmpty()) {
            List<Runnable> fs = new ArrayList<>(afterApply);
            afterApply.clear();
            for (Runnable f : fs) f.run();
        }
        keyboard();
        fitEdgesSoon();
    }

    /** fitEdges lets the shown screen's scroll view that ends at the
     * page's bottom run on under the navigation bar (TernScreen.fitEdges),
     * drawn over the bar's area, which stops clipping it. With a tab bar
     * the page ends at the tab bar, as before. */
    private boolean fitPending;

    /** fitEdgesSoon fits the scroll views to the screen's edges once the
     * views are laid out. */
    void fitEdgesSoon() {
        if (fitPending) return;
        fitPending = true;
        main.post(() -> {
            fitPending = false;
            fitEdges();
        });
    }

    private void fitEdges() {
        boolean on = false;
        int px = tabBar.getVisibility() == View.VISIBLE ? 0 : navInset;
        for (TernScreen s : screens.values()) {
            boolean shown = s == shownScreen;
            boolean e = s.fitEdges(shown ? px : 0);
            s.setClipChildren(!(shown && e));
            s.pageScroll.setClipChildren(!(shown && e));
            on |= shown && e;
        }
        column.setClipChildren(!on);
        content.setClipChildren(!on);
        // Over the bar's area, which is painted as before.
        content.setTranslationZ(on ? 1 : 0);
    }

    private int applyPatches(String json) {
        List<Patch> patches;
        try {
            patches = Patch.parse(json);
        } catch (Exception e) {
            log.log("bad patches: " + json.substring(0, Math.min(200, json.length())));
            return 0;
        }
        boolean stack = false, reset = false;
        // An error the app reported and went on after: Go has logged it;
        // the dev host shows it once the patches are in.
        Patch failure = null;
        for (Patch p : patches) {
            switch (p.op) {
                case "error":
                    if (failure == null) failure = p;
                    break;
                case "device":
                    if (p.title != null && p.title.startsWith("module")) modules.handle(p.n, p.title, p.arg == null ? "" : p.arg);
                    else device.handle(p.n, p.title == null ? "" : p.title, p.arg == null ? "" : p.arg);
                    break;
                case "reset":
                    // A reload: the new app opens its screens again, and
                    // the old one's device requests are over.
                    device.reset();
                    modules.reset();
                    for (TernScreen s : screens.values()) content.removeView(s);
                    screens.clear();
                    order.clear();
                    noTabs.clear();
                    navbars.clear();
                    modals.clear();
                    shownScreen = null;
                    reset = true;
                    break;
                case "screen": {
                    if (!p.hasS || screens.containsKey(p.s)) continue;
                    TernScreen s = new TernScreen(activity, this, p.s);
                    s.url = p.url == null ? "" : p.url;
                    s.tabIndex = p.tab;
                    s.setVisibility(View.GONE);
                    content.addView(s, new FrameLayout.LayoutParams(-1, -1));
                    screens.put(p.s, s);
                    order.add(p.s);
                    stack = true;
                    break;
                }
                case "close":
                    if (!p.hasS) continue;
                    noTabs.remove(p.s);
                    navbars.remove(p.s);
                    TernScreen gone = screens.remove(p.s);
                    if (gone != null) gone.layers.closeAll();
                    order.remove(Integer.valueOf(p.s));
                    stack = true;
                    break;
                case "title": {
                    TernScreen s = screens.get(p.s);
                    if (s == null) continue;
                    s.title = p.title == null ? "" : p.title;
                    stack = true;
                    break;
                }
                case "url": {
                    TernScreen s = screens.get(p.s);
                    if (s != null) s.url = p.url == null ? "" : p.url;
                    break;
                }
                case "look":
                    useLook(p.type == null ? "system" : p.type, p.title == null ? "" : p.title);
                    break;
                case "scheme":
                    useScheme(p.title == null ? "light" : p.title);
                    break;
                case "dir":
                    useDir(p.title);
                    break;
                case "tabs":
                    showTabs(p.tabs == null ? new ArrayList<>() : p.tabs);
                    break;
                case "tab":
                    if (p.tab < tabSpecs.size() && p.tab != activeTab) {
                        activeTab = p.tab;
                        highlightTabs();
                        stack = true;
                    }
                    break;
                case "bar": {
                    TernScreen s = screens.get(p.s);
                    if (s != null) {
                        s.showBar(p.bar, p.barKey);
                        stack = true;
                    }
                    break;
                }
                case "present":
                    if (!modals.contains(p.tab)) modals.add(p.tab);
                    stack = true;
                    break;
                case "dismiss":
                    modals.remove(Integer.valueOf(p.tab));
                    stack = true;
                    break;
                case "search": {
                    // The screen's search field (data-native-search).
                    TernScreen s = screens.get(p.s);
                    if (s != null) {
                        s.searchNode = p.n;
                        s.searchHint = p.title == null ? "" : p.title;
                        s.searchLabel = p.type == null ? "" : p.type;
                        s.searchValue = p.arg == null ? "" : p.arg;
                        stack = true;
                    }
                    break;
                }
                case "navbar":
                    if (!p.hasS) continue;
                    if (p.type == null || p.type.isEmpty()) navbars.remove(p.s);
                    else navbars.put(p.s, p.type);
                    stack = true;
                    break;
                case "tabbar":
                    if (!p.hasS) continue;
                    if ("hidden".equals(p.type)) noTabs.add(p.s);
                    else noTabs.remove(p.s);
                    stack = true;
                    break;
                case "select": {
                    // setSelectionRange or select() on a text field.
                    TernScreen s = screens.get(p.s);
                    View v = s == null || p.k == null ? null : s.views.get(p.k);
                    if (v instanceof EditText) TernKeys.select((EditText) v, p.arg);
                    break;
                }
                case "post": {
                    // iframe.contentWindow.postMessage (mobile/frames.go).
                    TernScreen s = screens.get(p.s);
                    View v = s == null || p.k == null ? null : s.views.get(p.k);
                    if (v instanceof TernWeb) ((TernWeb) v).post(p.arg, p.title);
                    break;
                }
                case "focus": {
                    TernScreen s = screens.get(p.s);
                    View v = s == null || p.k == null ? null : s.views.get(p.k);
                    if (v != null && ("a11y".equals(p.type) || !(v instanceof EditText))) {
                        // TalkBack's focus only (a dialog that opened, the
                        // button that opened a closed one, element.focus()).
                        A11y.focus(v);
                        if (verbose) log.log("focus " + p.k);
                    } else if (v != null && v.requestFocus()) {
                        focusedAt = SystemClock.uptimeMillis();
                        InputMethodManager im = (InputMethodManager) activity.getSystemService(Context.INPUT_METHOD_SERVICE);
                        if (im != null) im.showSoftInput(v, InputMethodManager.SHOW_IMPLICIT);
                    }
                    break;
                }
                case "blur": {
                    // element.blur(): the field gives up focus and the keyboard.
                    TernScreen s = screens.get(p.s);
                    View v = s == null || p.k == null ? null : s.views.get(p.k);
                    if (v != null && v.hasFocus()) {
                        InputMethodManager im = (InputMethodManager) activity.getSystemService(Context.INPUT_METHOD_SERVICE);
                        if (im != null) im.hideSoftInputFromWindow(v.getWindowToken(), 0);
                        v.clearFocus();
                    }
                    break;
                }
                case "announce":
                    announce(p.title == null ? "" : p.title, "assertive".equals(p.type));
                    break;
                case "haptic":
                    haptic(p.title == null ? "" : p.title);
                    break;
                case "vibrate":
                    vibrate(p.title == null ? "" : p.title);
                    break;
                case "open":
                    if (p.url != null) {
                        try {
                            activity.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(p.url)));
                        } catch (Exception e) {
                            log.log("open " + p.url + ": " + e.getMessage());
                        }
                    }
                    break;
                default: {
                    TernScreen s = p.hasS ? screens.get(p.s) : topScreen();
                    if (s == null) continue;
                    s.apply(p);
                }
            }
        }
        if (stack || reset) syncStack(shown && !reset);
        else edges();
        trapModal();
        if (!shown && !order.isEmpty()) {
            shown = true;
            if (verbose || activity.getIntent().getBooleanExtra("TernVerbose", false)) {
                // The first frame with the first screen's views: the next
                // display refresh.
                frame.post(() -> log.log(String.format(Locale.US, "first screen on screen %.0f ms after process start", sinceProcessStart() * 1000)));
            }
            if (onStart != null) onStart.run();
            String script = activity.getIntent().getStringExtra("TernScript");
            if (script != null) run(new ArrayList<>(Arrays.asList(script.split(";"))));
        }
        if (failure != null && devServer != null) {
            fail(failure.title == null ? "Error" : failure.title, failure.p == null ? "" : failure.p);
        }
        return patches.size();
    }

    /** trapModal keeps TalkBack in a modal dialog over the page (one the
     * page's top layer shows, not a sheet, which is a window of its own):
     * the page, the other layers and the bars are hidden from it while
     * the dialog is open, as iOS's accessibilityViewIsModal does. */
    private void trapModal() {
        TernScreen s = shownScreen;
        boolean modal = s != null && s.layers.trapModal();
        int imp = modal ? View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS : View.IMPORTANT_FOR_ACCESSIBILITY_AUTO;
        for (View v : new View[] {bar, tabBar}) {
            if (v.getImportantForAccessibility() != imp) v.setImportantForAccessibility(imp);
        }
    }

    /** swipeAction returns the node of the swipe action labeled label of
     * the topmost row on screen that has one, or 0: what a full swipe on
     * that row would click (benchmarks and tests). */
    public int swipeAction(String label) {
        int node = 0, best = Integer.MAX_VALUE;
        int[] at = new int[2];
        for (View v : views().values()) {
            if (!(v instanceof AbsLayout) || !(((AbsLayout) v).hook instanceof Gestures.Row) || !v.isShown()) continue;
            int n = ((Gestures.Row) ((AbsLayout) v).hook).action(label);
            if (n == 0) continue;
            v.getLocationOnScreen(at);
            if (at[1] < best) {
                best = at[1];
                node = n;
            }
        }
        return node;
    }

    /** trimMemory gives back memory the app can do without: the screens'
     * pools of views for reuse, and what the Go heap doesn't use. */
    public void trimMemory() {
        for (TernScreen s : screens.values()) s.trimPool();
        Ternnative.trimMemory();
        if (verbose) log.log("memory trimmed; go " + Ternnative.memory());
    }

    // Haptics.

    /** haptic plays haptic feedback (@ternkit/tern/device's haptics) with
     * the platform's feedback constants, as the user's settings allow. */
    void haptic(String kind) {
        int c;
        switch (kind) {
            case "light": c = HapticFeedbackConstants.KEYBOARD_TAP; break;
            case "medium": c = HapticFeedbackConstants.VIRTUAL_KEY; break;
            case "heavy": c = HapticFeedbackConstants.LONG_PRESS; break;
            case "selection": c = HapticFeedbackConstants.CLOCK_TICK; break;
            case "success": c = HapticFeedbackConstants.CONFIRM; break;
            case "warning": c = HapticFeedbackConstants.LONG_PRESS; break;
            case "error": c = HapticFeedbackConstants.REJECT; break;
            default: return;
        }
        if (verbose) log.log("haptic " + kind);
        content.performHapticFeedback(c);
    }

    /** vibrate plays navigator.vibrate's pattern: milliseconds on, off,
     * on, …; "" stops. */
    void vibrate(String pattern) {
        Vibrator v = activity.getSystemService(Vibrator.class);
        if (v == null || !v.hasVibrator()) return;
        String[] parts = pattern.isEmpty() ? new String[0] : pattern.split(",");
        long[] timings = new long[parts.length + 1];
        boolean any = false;
        for (int i = 0; i < parts.length; i++) {
            try {
                timings[i + 1] = Math.max(0, Long.parseLong(parts[i].trim()));
            } catch (NumberFormatException ignored) {
            }
            if (i % 2 == 0 && timings[i + 1] > 0) any = true;
        }
        try {
            v.cancel();
            if (any) v.vibrate(VibrationEffect.createWaveform(timings, -1));
        } catch (SecurityException e) {
            log.log("vibrate: " + e.getMessage());
        }
    }

    /** sinceProcessStart is the time since the process started, in seconds. */
    public static double sinceProcessStart() {
        return (SystemClock.uptimeMillis() - Process.getStartUptimeMillis()) / 1000.0;
    }

    // Scripts.

    /** The steps of the running script that failed so far. */
    private int scriptFailures;

    /**
     * run runs steps, one a second, as a user would: for screenshots,
     * smoke tests and tern native test (the TernScript extra, "step;step").
     * Steps: fill:N=text puts text into the Nth text field of the top
     * screen, type:Text types it into the focused one, a letter at a time,
     * as the keyboard does, and fails if the field loses focus,
     * touch:Text taps the text Text wherever it is, keyboard:open and
     * keyboard:closed check whether a field has the keyboard, tap:Text
     * taps the button or link that shows Text (tap:Text@1
     * the second one), back goes back, tab:N shows tab N, bar:Text taps a
     * bar item or menu item, swipe:Text and lead:Text show the trailing or
     * leading swipe actions of the row that shows Text, refresh pulls to
     * refresh, scroll:Y scrolls the page to Y (scroll:end to its end),
     * wait:S waits S seconds more, log:what logs what, ax logs what
     * TalkBack reads, activate:Label, increment:Label and decrement:Label
     * do what TalkBack does to the element read as Label, expect:Text
     * waits until something on screen reads Text, absent:Text until
     * nothing does, and crash:go and crash:host crash the app (in Go, in
     * Java), for crash reports.
     *
     * A step that finds nothing to act on tries again for up to 10
     * seconds, then fails: it logs "script: FAIL ..." and the script goes
     * on. The last line is "script: done, N failed". Store builds (tern
     * native build -release) run no scripts.
     */
    public void run(List<String> steps) {
        if (!Ternnative.scripts()) {
            log.log("script: ignored in a store build");
            return;
        }
        scriptFailures = 0;
        step(steps, SystemClock.uptimeMillis());
    }

    private void step(List<String> steps, long since) {
        if (steps.isEmpty()) {
            log.log("script: done, " + scriptFailures + " failed");
            return;
        }
        String step = steps.get(0);
        double delay = 1.0;
        int colon = step.indexOf(':');
        String verb = colon < 0 ? step : step.substring(0, colon), arg = colon < 0 ? "" : step.substring(colon + 1);
        TernScreen top = topScreen();
        // missing is what the step didn't find; it tries again.
        String missing = null;
        switch (verb) {
            case "fill": {
                String[] parts = arg.split("=", 2);
                List<View> fields = top == null ? new ArrayList<>() : top.ordered("input", "textarea");
                int i = -1;
                try {
                    i = Integer.parseInt(parts[0]);
                } catch (NumberFormatException ignored) {
                }
                if (parts.length == 2 && i >= 0 && i < fields.size()) ((android.widget.EditText) fields.get(i)).setText(parts[1]);
                else missing = "no field for " + step;
                break;
            }
            case "type": {
                // type:Text types into the focused field as the keyboard does.
                View f = null;
                if (top != null) for (View v : top.ordered("input", "textarea")) if (v.isFocused()) f = v;
                if (f == null) {
                    missing = "no field has focus";
                    break;
                }
                type(arg, (EditText) f, lost -> {
                    if (lost != null) {
                        scriptFailures++;
                        log.log("script: FAIL " + step + ": " + lost);
                    }
                    List<String> rest = new ArrayList<>(steps.subList(1, steps.size()));
                    main.postDelayed(() -> step(rest, SystemClock.uptimeMillis()), 1000);
                });
                return;
            }
            case "focus": {
                // focus:N: the Nth field takes focus and the keyboard.
                List<View> fields = top == null ? new ArrayList<>() : top.ordered("input", "textarea");
                int i = -1;
                try {
                    i = Integer.parseInt(arg);
                } catch (NumberFormatException ignored) {
                }
                if (i >= 0 && i < fields.size()) {
                    View f = fields.get(i);
                    f.requestFocus();
                    android.view.inputmethod.InputMethodManager im = activity.getSystemService(android.view.inputmethod.InputMethodManager.class);
                    if (im != null) im.showSoftInput(f, 0);
                } else {
                    missing = "no field for " + step;
                }
                break;
            }
            case "touch": {
                // touch:Text: a finger taps the text Text, on a control or not.
                View l = null;
                if (top != null) for (View v : top.ordered("text")) if (l == null && ((TernLabel) v).text.trim().equals(arg)) l = v;
                if (l == null) {
                    missing = "nothing on screen shows " + arg;
                    break;
                }
                int[] at = new int[2], root = new int[2];
                View decor = l.getRootView();
                l.getLocationOnScreen(at);
                decor.getLocationOnScreen(root);
                float x = at[0] - root[0] + l.getWidth() / 2f, y = at[1] - root[1] + l.getHeight() / 2f;
                long now = SystemClock.uptimeMillis();
                for (int action : new int[] {android.view.MotionEvent.ACTION_DOWN, android.view.MotionEvent.ACTION_UP}) {
                    android.view.MotionEvent e = android.view.MotionEvent.obtain(now, now + action * 50, action, x, y, 0);
                    decor.dispatchTouchEvent(e);
                    e.recycle();
                }
                break;
            }
            case "keyboard": {
                // keyboard:open and keyboard:closed: whether a field has it.
                boolean typing = false;
                if (top != null) for (View v : top.ordered("input", "textarea")) typing |= v.isFocused();
                if (typing != arg.equals("open")) missing = typing ? "a field has the keyboard" : "no field has the keyboard";
                break;
            }
            case "tap": {
                String text = arg;
                int nth = 0;
                int at = arg.lastIndexOf('@');
                if (at >= 0) {
                    try {
                        nth = Integer.parseInt(arg.substring(at + 1));
                        text = arg.substring(0, at);
                    } catch (NumberFormatException ignored) {
                    }
                }
                View v = top == null ? null : top.tappable(text, nth);
                if (v != null) v.performClick();
                else missing = "nothing shows " + arg;
                break;
            }
            case "alert": {
                // alert:Text taps the button Text of the alert shown,
                // which closes it, as a finger does.
                String miss = top == null ? "no screen" : top.layers.tapAlert(arg);
                if (miss != null) missing = miss;
                break;
            }
            case "back":
                back();
                break;
            case "tab":
                try {
                    selectTab(Integer.parseInt(arg));
                } catch (NumberFormatException e) {
                    missing = "no tab " + arg;
                }
                break;
            case "search": {
                // search:Text types Text into the search field; a
                // backslash and n at the end also presses Search.
                if (searchShown == 0) {
                    missing = "no search field";
                    break;
                }
                boolean submit = arg.endsWith("\\n");
                searchView.setQuery(submit ? arg.substring(0, arg.length() - 2) : arg, submit);
                break;
            }
            case "bar": {
                Integer node = top == null ? null : top.barNodes.get(arg);
                if (node != null) send(node, "click", null);
                else missing = "no bar item " + arg;
                break;
            }
            case "swipe":
            case "lead": {
                Gestures.Row r = top == null ? null : top.swipeRow(arg);
                if (r != null) r.open(verb.equals("swipe") ? -1 : 1);
                else missing = "no swipe actions on " + arg;
                break;
            }
            case "drag":
            case "lift": {
                // drag:Text=N drags the row in reorder mode that shows Text
                // by N rows (down; -N up) from its handle, as a finger
                // would, and drops it; lift:Text=N holds it until drop.
                int eq = arg.lastIndexOf('=');
                int n = 0;
                try {
                    n = eq < 0 ? 0 : Integer.parseInt(arg.substring(eq + 1));
                } catch (NumberFormatException ignored) {
                }
                String miss = top == null || eq < 0 ? "no row for " + step : top.scriptDrag(arg.substring(0, eq), n, verb.equals("lift"));
                if (miss != null) missing = miss;
                break;
            }
            case "drop":
                if (top == null || !top.scriptDrop()) missing = "no row lifted";
                break;
            case "action": {
                // action:Label=Name does the TalkBack action Name (a custom
                // action, such as a row's Move up) of the element read as Label.
                int eq = arg.lastIndexOf('=');
                View v = eq < 0 ? null : A11y.find(activity.getWindow().getDecorView(), arg.substring(0, eq));
                if (v == null) missing = "nothing reads " + (eq < 0 ? arg : arg.substring(0, eq));
                else if (!A11y.action(v, arg.substring(eq + 1))) missing = arg.substring(0, eq) + " has no action " + arg.substring(eq + 1);
                break;
            }
            case "press":
                // press:Text long-presses the text Text, as a finger would:
                // the context menu of the box around it, or contextmenu on
                // the text's element.
                if (top == null || !top.pressRow(arg)) missing = "nothing to long-press shows " + arg;
                break;
            case "item":
                // item:Label: the context menu the last press opened has
                // an item Label (or, with item:-, close it).
                if (arg.equals("-")) {
                    if (top != null && top.menuPopup != null) top.menuPopup.dismiss();
                } else if (top == null || !top.lastMenu.contains(arg)) {
                    missing = "the menu has no " + arg + (top == null ? "" : ": " + String.join(", ", top.lastMenu));
                }
                break;
            case "refresh":
                if (top == null || !top.pullToRefresh()) missing = "nothing to refresh";
                break;
            case "activate":
            case "increment":
            case "decrement": {
                // What TalkBack's double tap (swipe up, down on a slider)
                // does to the element read as arg.
                View v = A11y.find(activity.getWindow().getDecorView(), arg);
                int action = verb.equals("activate") ? AccessibilityNodeInfo.ACTION_CLICK
                        : verb.equals("increment") ? AccessibilityNodeInfo.ACTION_SCROLL_FORWARD : AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD;
                if (v == null || !v.performAccessibilityAction(action, null)) missing = "nothing reads " + arg;
                break;
            }
            case "ax":
                // ax logs what TalkBack reads on screen, in order.
                log.log("ax:\n" + A11y.dump(activity.getWindow().getDecorView()));
                break;
            case "bottom": {
                // bottom:Label: the element read as Label (or with Label as
                // its hint) ends at most 32 dp above the bottom of the
                // page's visible area (above the keyboard while it is
                // open), and at most 8 dp below it, as a composer at the
                // end of a full-height column does.
                View e = top == null ? null : A11y.findLabeled(top, arg);
                if (e == null) {
                    missing = "nothing reads " + arg;
                    break;
                }
                int[] at = new int[2], page = new int[2];
                e.getLocationOnScreen(at);
                top.pageScroll.getLocationOnScreen(page);
                float d = activity.getResources().getDisplayMetrics().density;
                float gap = ((page[1] + top.pageScroll.getHeight() - top.pageScroll.getPaddingBottom()) - (at[1] + e.getHeight())) / d;
                if (gap < -8 || gap > 32) missing = arg + " ends " + Math.round(gap) + " dp above the viewport's bottom";
                break;
            }
            case "edge": {
                // edge:Label: the scroll container around the element read
                // as Label runs on to the screen's bottom edge, under the
                // navigation bar, and its end keeps clear of the bar.
                View e = top == null ? null : A11y.findLabeled(top, arg);
                if (e == null) {
                    missing = "nothing reads " + arg;
                    break;
                }
                android.view.ViewParent p = e.getParent();
                while (p != null && !(p instanceof TernScroll)) p = p.getParent();
                if (!(p instanceof TernScroll)) {
                    missing = arg + " is in no scroll container";
                    break;
                }
                TernScroll sc = (TernScroll) p;
                int[] at = new int[2], end = new int[2];
                sc.getLocationOnScreen(at);
                bottomSpace.getLocationOnScreen(end);
                int screenEnd = end[1] + bottomSpace.getHeight();
                int gap = screenEnd - (at[1] + sc.getHeight());
                if (Math.abs(gap) > 2 || sc.getPaddingBottom() < navInset - 1) {
                    String why = top.edgeReason(sc);
                    missing = arg + "'s scroll view ends " + Math.round(gap / d) + " dp above the screen's bottom (padding " + sc.getPaddingBottom() + " px): " + (why == null ? "it should run on (navigation bar " + navInset + " px, tab bar " + (tabBar.getVisibility() == View.VISIBLE ? "shown" : "hidden") + ")" : why);
                }
                break;
            }
            case "expect":
            case "absent": {
                // expect:Text waits until a node TalkBack reads contains
                // Text; absent:Text until none does.
                boolean found = A11y.reads(activity.getWindow().getDecorView(), arg);
                if (top != null) for (View w : top.layers.windows()) found = found || A11y.reads(w, arg);
                if (found != verb.equals("expect")) missing = verb.equals("expect") ? "nothing reads " + arg : "still reads " + arg;
                break;
            }
            case "crash":
                // crash:go panics in Go, crash:host throws in Java: what
                // the crash reports are for.
                log.log("script: crashing (" + arg + ")");
                if (arg.equals("go")) Ternnative.crash("crash:go from a script");
                else throw new IllegalStateException("crash:host from a script");
                break;
            case "scroll":
                // scroll:Y scrolls the top screen's page to Y (dp), scroll:end to its end.
                if (top != null) {
                    ScrollView sv = top.pageScroll;
                    int end = Math.max(0, sv.getChildAt(0).getHeight() - sv.getHeight() + sv.getPaddingBottom() + sv.getPaddingTop());
                    int y = end;
                    if (!arg.equals("end")) {
                        try {
                            y = Math.min(end, top.scrollY((int) Math.round(Double.parseDouble(arg) * top.d)));
                        } catch (NumberFormatException e) {
                            y = 0;
                        }
                    }
                    sv.scrollTo(0, y);
                }
                break;
            case "wait":
                try {
                    delay += Double.parseDouble(arg);
                } catch (NumberFormatException e) {
                    delay += 1;
                }
                break;
            default:
                log.log("script: " + arg);
        }
        if (missing != null) {
            if (SystemClock.uptimeMillis() - since < 10_000) {
                main.postDelayed(() -> step(steps, since), 250);
                return;
            }
            scriptFailures++;
            log.log("script: FAIL " + step + ": " + missing);
            log.log("ax:\n" + A11y.dump(activity.getWindow().getDecorView()));
        }
        List<String> rest = new ArrayList<>(steps.subList(1, steps.size()));
        main.postDelayed(() -> step(rest, SystemClock.uptimeMillis()), (long) (delay * 1000));
    }

    /**
     * type types text into a focused field letter by letter, through the
     * connection a keyboard types with. done gets what went wrong, if the
     * field lost focus on the way, else null.
     */
    private void type(String text, EditText field, java.util.function.Consumer<String> done) {
        if (text.isEmpty()) {
            done.accept(null);
            return;
        }
        int n = text.offsetByCodePoints(0, 1);
        String c = text.substring(0, n);
        android.view.inputmethod.InputConnection in = field.onCreateInputConnection(new android.view.inputmethod.EditorInfo());
        if (in != null) in.commitText(c, 1);
        main.postDelayed(() -> {
            if (field.isFocused()) type(text.substring(n), field, done);
            else done.accept("the field lost focus after " + c);
        }, 150);
    }
}
