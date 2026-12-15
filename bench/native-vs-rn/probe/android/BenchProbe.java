package land.tern.bench;

import android.app.Activity;
import android.os.Debug;
import android.os.Handler;
import android.os.Looper;
import android.os.Process;
import android.os.SystemClock;
import android.text.Editable;
import android.text.TextWatcher;
import android.util.Log;
import android.view.Choreographer;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewTreeObserver;
import android.view.Window;
import android.widget.EditText;
import android.widget.ScrollView;
import android.widget.TextView;

import org.json.JSONObject;

import java.lang.reflect.Method;
import java.util.List;
import java.util.Locale;

/**
 * BenchProbe measures the Tern Native app (examples/native-todo) and the
 * React Native app (bench/react-native-todo) in the same way, as
 * ../ios/BenchProbe.swift does on iOS. Both apps compile this file
 * unchanged and call install() from their activity's onCreate; it does
 * nothing unless the launch arguments (the "args" extra) contain -probe.
 *
 * It knows nothing about either framework, only about Android's views:
 *
 * - Input: it wraps the window's callback, so it sees every touch and key
 *   event when the activity receives it, before any view does. The events
 *   themselves come from outside (adb shell input).
 * - Results: the "status label" is the text both apps show above their
 *   list ("3 offen · 4 insgesamt", "0 Zeichen · 143 ✓"). Ticking, deleting
 *   and typing change it. A pre-draw listener checks it on every frame, so
 *   "draw" is the frame whose drawing first shows the change, on the UI
 *   thread, before the render thread and the GPU.
 * - Start: at the first frame that shows the status label it calls
 *   Activity.reportFullyDrawn(), so the system logs "Fully drawn" with the
 *   time since the launch intent, the same for both apps.
 * - Scrolling: while a finger is down or the biggest ScrollView moves,
 *   Choreographer callbacks count frames and late frames, and the "Zeile N"
 *   texts inside the visible part of the list (frames with rows missing).
 *
 * Each result is one JSON line in the log, tag BenchProbe.
 */
public final class BenchProbe {
    private static final String TAG = "BenchProbe";
    private static BenchProbe instance;

    private final Activity activity;
    private final Handler main = new Handler(Looper.getMainLooper());
    private View statusView;
    private boolean firstSeen;
    private String lastKind = "";

    // The input waiting for its result.
    private String pendingKind;
    private long pendingT0;
    private String pendingBefore;

    // Scrolling.
    private boolean frameLoop;
    private int touchesDown;
    private ScrollView scroll;
    private Scroll stats;

    public static void install(Activity a, List<String> args) {
        if (args == null || !args.contains("-probe") || instance != null) return;
        instance = new BenchProbe(a);
    }

    private BenchProbe(Activity a) {
        activity = a;
        Window w = a.getWindow();
        final Window.Callback inner = w.getCallback();
        w.setCallback((Window.Callback) java.lang.reflect.Proxy.newProxyInstance(
                Window.Callback.class.getClassLoader(), new Class<?>[] {Window.Callback.class}, (proxy, m, margs) -> {
                    if (margs != null && margs.length == 1) {
                        if (m.getName().equals("dispatchTouchEvent")) touch((MotionEvent) margs[0]);
                        else if (m.getName().equals("dispatchKeyEvent")) key((KeyEvent) margs[0]);
                    }
                    try {
                        return m.invoke(inner, margs);
                    } catch (java.lang.reflect.InvocationTargetException e) {
                        throw e.getCause();
                    }
                }));
        // Typing: the time a text field's text is about to change, whether
        // the change comes from a key event or from the keyboard (IME).
        w.getDecorView().getViewTreeObserver().addOnGlobalFocusChangeListener((old, now) -> {
            if (now instanceof EditText && now.getTag(R.id_probe) == null) {
                now.setTag(R.id_probe, Boolean.TRUE);
                ((EditText) now).addTextChangedListener(new TextWatcher() {
                    @Override
                    public void beforeTextChanged(CharSequence s, int start, int count, int after) {
                        begin("type");
                    }

                    @Override
                    public void onTextChanged(CharSequence s, int start, int before, int count) {}

                    @Override
                    public void afterTextChanged(Editable s) {}
                });
            }
        });
        w.getDecorView().getViewTreeObserver().addOnPreDrawListener(new ViewTreeObserver.OnPreDrawListener() {
            @Override
            public boolean onPreDraw() {
                preDraw();
                return true;
            }
        });
        emit(json("event", "install", "since_start_ms", sinceStartMS()));
    }

    // Input.

    private void touch(MotionEvent e) {
        switch (e.getActionMasked()) {
            case MotionEvent.ACTION_DOWN:
                touchesDown = 1;
                if (stats == null) stats = new Scroll();
                stats.dragged = false;
                startFrames();
                break;
            case MotionEvent.ACTION_MOVE:
                if (stats != null) stats.dragged = true;
                break;
            case MotionEvent.ACTION_UP:
                touchesDown = 0;
                if (stats == null || !stats.dragged) begin("tap");
                break;
            case MotionEvent.ACTION_CANCEL:
                touchesDown = 0;
                break;
            default:
                break;
        }
    }

    private void key(KeyEvent e) {
        // Key events from adb reach the app as text changes through the
        // keyboard, or not at all; typing is timed by the text watcher.
    }

    private void begin(String kind) {
        // One keystroke can change a field's text more than once (the
        // keyboard's change, then the app setting the text it keeps in its
        // state): the first change starts the measurement.
        if ("type".equals(kind) && "type".equals(pendingKind)) return;
        if (pendingKind != null) emit(json("event", pendingKind, "result", "superseded"));
        pendingKind = kind;
        pendingT0 = System.nanoTime();
        pendingBefore = statusText();
    }

    // Frames.

    private void preDraw() {
        long now = System.nanoTime();
        if (!firstSeen) {
            String t = statusText();
            if (t == null) return;
            firstSeen = true;
            lastKind = kind(t);
            activity.reportFullyDrawn();
            emit(json("event", "first_frame", "status", t, "draw_since_start_ms", sinceStartMS()));
            main.postDelayed(() -> memory("idle"), 3000);
            return;
        }
        if (pendingKind == null) return;
        String t = statusText();
        if (t != null && !t.equals(pendingBefore)) {
            emit(json("event", pendingKind, "before", pendingBefore, "after", t,
                    "draw_ms", (now - pendingT0) / 1e6, "cpu_ms", cpuMS()));
            pendingKind = null;
            String k = kind(t);
            if (!k.equals(lastKind)) {
                lastKind = k;
                main.postDelayed(() -> memory("screen " + k), 2000);
            }
        } else if (now - pendingT0 > 3_000_000_000L) {
            emit(json("event", pendingKind, "result", "no change", "before", pendingBefore));
            pendingKind = null;
        }
    }

    private void startFrames() {
        if (frameLoop) return;
        frameLoop = true;
        Choreographer.getInstance().postFrameCallback(this::frame);
    }

    private void frame(long frameNanos) {
        if (scroll == null || !scroll.isAttachedToWindow()) scroll = findScroll(activity.getWindow().getDecorView());
        float refresh = activity.getWindow().getDecorView().getDisplay().getRefreshRate();
        long period = (long) (1e9 / refresh);
        if (stats != null && scroll != null) {
            stats.step(frameNanos, period, scroll.getScrollY(), () -> visibleRows(scroll));
            if (touchesDown == 0 && stats.finished(frameNanos)) {
                if (stats.frames > 0) {
                    JSONObject r = stats.report(scroll.getResources().getDisplayMetrics().density);
                    put(r, "event", "scroll");
                    put(r, "refresh_ms", period / 1e6);
                    emit(r);
                    main.postDelayed(() -> memory("after scroll"), 2000);
                }
                stats = null;
            }
        }
        if (stats == null && touchesDown == 0) {
            frameLoop = false;
            return;
        }
        Choreographer.getInstance().postFrameCallback(this::frame);
    }

    private static ScrollView findScroll(View v) {
        ScrollView best = null;
        if (v instanceof ScrollView && v.isShown() && v.canScrollVertically(1) | v.canScrollVertically(-1)) best = (ScrollView) v;
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                ScrollView s = findScroll(g.getChildAt(i));
                if (s != null && (best == null || content(s) > content(best))) best = s;
            }
        }
        return best;
    }

    private static int content(ScrollView s) {
        return s.getChildCount() == 0 ? 0 : s.getChildAt(0).getHeight();
    }

    /** visibleRows counts the "Zeile N" texts whose centre is in the visible
     * part of the scroll view, skipping subtrees outside it. */
    static int visibleRows(ScrollView s) {
        int top = s.getScrollY(), bottom = top + s.getHeight();
        return rows(s, 0, top, bottom, true);
    }

    private static int rows(View v, int y, int top, int bottom, boolean isScroll) {
        int n = 0;
        if (!(v instanceof ViewGroup)) return 0;
        ViewGroup g = (ViewGroup) v;
        for (int i = 0; i < g.getChildCount(); i++) {
            View c = g.getChildAt(i);
            if (c.getVisibility() != View.VISIBLE) continue;
            int cy = y + c.getTop() + Math.round(c.getTranslationY()) - (isScroll ? 0 : v.getScrollY());
            int ch = c.getHeight();
            if (cy + ch < top - 400 || cy > bottom + 400) continue;
            String t = text(c);
            if (t != null) {
                int mid = cy + ch / 2;
                if (t.startsWith("Zeile ") && mid >= top && mid <= bottom) n++;
                continue;
            }
            n += rows(c, cy, top, bottom, false);
        }
        return n;
    }

    // The status label.

    private String statusText() {
        if (statusView != null && statusView.isAttachedToWindow() && statusView.isShown()) {
            String t = text(statusView);
            if (t != null && isStatus(t)) return t;
        }
        statusView = find(activity.getWindow().getDecorView());
        return statusView == null ? null : text(statusView);
    }

    private static View find(View v) {
        if (!v.isShown()) return null;
        String t = text(v);
        if (t != null) return isStatus(t) ? v : null;
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) {
                View f = find(g.getChildAt(i));
                if (f != null) return f;
            }
        }
        return null;
    }

    static boolean isStatus(String t) {
        return (t.contains(" offen · ") && t.contains("insgesamt")) || t.contains(" Zeichen · ");
    }

    static String kind(String t) {
        return t.contains("Zeichen") ? "rows" : "todos";
    }

    /** text is what a view shows as text: a TextView's text, React
     * Native's text view's text, or a view's content description (Tern's
     * text runs set theirs to their text). */
    static String text(View v) {
        if (v instanceof EditText) return null;
        if (v instanceof TextView) return String.valueOf(((TextView) v).getText());
        if (v.getClass().getSimpleName().equals("PreparedLayoutTextView")) {
            try {
                Method m = v.getClass().getMethod("getText");
                Object o = m.invoke(v);
                return o == null ? null : o.toString();
            } catch (ReflectiveOperationException e) {
                return null;
            }
        }
        if (v instanceof ViewGroup) return null;
        CharSequence d = v.getContentDescription();
        return d == null ? null : d.toString();
    }

    // Memory, CPU, time.

    private void memory(String when) {
        new Thread(() -> {
            Debug.MemoryInfo m = new Debug.MemoryInfo();
            Debug.getMemoryInfo(m);
            emit(json("event", "memory", "when", when, "pss_mb", m.getTotalPss() / 1024.0, "cpu_ms", cpuMS()));
        }).start();
    }

    static long cpuMS() {
        return Process.getElapsedCpuTime();
    }

    static double sinceStartMS() {
        return SystemClock.elapsedRealtime() - Process.getStartElapsedRealtime();
    }

    private void emit(JSONObject o) {
        put(o, "app", activity.getPackageName());
        Log.i(TAG, o.toString());
    }

    private static JSONObject json(Object... kv) {
        JSONObject o = new JSONObject();
        for (int i = 0; i + 1 < kv.length; i += 2) put(o, (String) kv[i], kv[i + 1]);
        return o;
    }

    private static void put(JSONObject o, String k, Object v) {
        try {
            o.put(k, v);
        } catch (Exception ignored) {
            // Only for NaN, which never comes here.
        }
    }

    /** A tag key for the text fields the probe watches. */
    private static final class R {
        static final int id_probe = 0x7f0b7e57;
    }

    interface Rows {
        int count();
    }

    /** Scroll counts frames while the list moves. */
    static final class Scroll {
        boolean dragged;
        int frames, dropped, blankFrames, restRows = -1, minRows = Integer.MAX_VALUE;
        long last, lastMove, firstMove, worst;
        final long start = System.nanoTime();
        final long cpu0 = cpuMS();
        int lastY = Integer.MIN_VALUE;
        long distance;

        void step(long now, long period, int y, Rows rows) {
            if (restRows < 0) restRows = rows.count();
            if (lastY == Integer.MIN_VALUE) {
                lastY = y;
                last = now;
                return;
            }
            if (y != lastY) {
                if (firstMove == 0) firstMove = now;
                lastMove = now;
                distance += Math.abs(y - lastY);
                frames++;
                long dt = now - last;
                worst = Math.max(worst, dt);
                dropped += Math.max(0, Math.round((double) dt / period) - 1);
                int n = rows.count();
                minRows = Math.min(minRows, n);
                if (restRows > 0 && n < restRows - 1) blankFrames++;
            }
            lastY = y;
            last = now;
        }

        boolean finished(long now) {
            return now - Math.max(lastMove, start) > 1_000_000_000L;
        }

        JSONObject report(float density) {
            return json("frames", frames, "dropped", dropped, "worst_ms", worst / 1e6,
                    "moving_ms", (lastMove - firstMove) / 1e6, "distance_dp", distance / density,
                    "rows_at_rest", restRows, "min_rows", minRows == Integer.MAX_VALUE ? -1 : minRows,
                    "blank_frames", blankFrames, "cpu_ms", cpuMS() - cpu0,
                    "wall_ms", (System.nanoTime() - start) / 1e6);
        }
    }

    @Override
    public String toString() {
        return String.format(Locale.US, "BenchProbe(%s)", activity.getPackageName());
    }
}
