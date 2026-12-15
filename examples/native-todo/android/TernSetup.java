import android.os.Debug;
import android.os.Handler;
import android.os.Looper;
import android.view.Choreographer;
import android.view.View;
import android.widget.ScrollView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Locale;

import land.tern.host.TernAppSetup;
import land.tern.host.TernHost;
import land.tern.host.TernView;

import ternnative.Ternnative;

/**
 * TernSetup sets up Tern Native's Android host for native-todo's
 * measurements, as ios/NativeTodo/TernSetup.swift does on iOS. Launch
 * arguments (the "args" extra): -todos N, -rows N, -tab rows, -bench, and
 * -probe for the comparison with React Native (bench/native-vs-rn).
 * Without them the app starts with tern.json's props.
 *
 *   adb shell am start -S -n land.tern.spike.nativetodo/land.tern.host.TernActivity --es args -bench
 */
public final class TernSetup implements TernAppSetup {
    private static final Handler main = new Handler(Looper.getMainLooper());

    @Override
    public void setUp(TernHost host) {
        List<String> args = host.arguments();
        land.tern.bench.BenchProbe.install((android.app.Activity) host.root().getContext(), args);
        boolean bench = args.contains("-bench");
        if (bench || args.contains("-todos") || args.contains("-rows") || args.contains("-tab")) {
            int todos = number(host.argument("-todos"), bench ? 500 : 3);
            int rows = number(host.argument("-rows"), 1000);
            String tab = host.argument("-tab");
            host.props = props(todos, rows, tab == null ? "todos" : tab);
        }
        host.verbose = host.verbose || args.contains("-verbose");
        host.onStart = () -> Choreographer.getInstance().postFrameCallback(t -> {
            host.log.log(String.format(Locale.US, "first frame %.0f ms after process start, %d views; memory %s; go %s",
                    TernHost.sinceProcessStart() * 1000, host.views().size(), pss(), Ternnative.memory()));
            if (bench) main.postDelayed(() -> new Bench(host).todos(), 1000);
        });
    }

    private static int number(String s, int fallback) {
        try {
            return s == null ? fallback : Integer.parseInt(s);
        } catch (NumberFormatException e) {
            return fallback;
        }
    }

    /** props are the app's props with n todos, rows rows and a start tab,
     * as core.Props makes them for the headless runs. */
    static String props(int n, int rows, String tab) {
        try {
            JSONArray todos = new JSONArray();
            String[] first = {"Release v1.30 schreiben", "Tern Native: Phase 1", "Simulator-Screenshots"};
            for (int i = 0; i < Math.max(n, first.length) && todos.length() < n; i++) {
                JSONObject t = new JSONObject();
                t.put("id", i + 1);
                t.put("title", i < first.length ? first[i] : "Aufgabe " + (i + 1) + " mit etwas längerem Titel");
                t.put("done", i < first.length ? i == 0 : i % 3 == 0);
                todos.put(t);
            }
            return new JSONObject().put("todos", todos).put("rows", rows).put("tab", tab).toString();
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    /** pss is the app's proportional set size, as dumpsys meminfo counts it. */
    static String pss() {
        Debug.MemoryInfo m = new Debug.MemoryInfo();
        Debug.getMemoryInfo(m);
        return String.format(Locale.US, "%.1f MB PSS", m.getTotalPss() / 1024.0);
    }

    /** Bench runs with -bench: on the todo list (500 todos) toggles, typing
     * and deleting the first todo; then on the 1000-row list typing in the
     * note field, ticking rows and scrolling, and memory. */
    static final class Bench {
        final TernHost host;

        Bench(TernHost host) { this.host = host; }

        private List<View> sorted(String kind) {
            List<View> out = new ArrayList<>();
            for (View v : host.views().values()) {
                if (v instanceof TernView && ((TernView) v).kind().equals(kind) && v.isShown()) out.add(v);
            }
            int[] a = new int[2], b = new int[2];
            Collections.sort(out, (x, y) -> {
                x.getLocationOnScreen(a);
                y.getLocationOnScreen(b);
                return Integer.compare(a[1], b[1]);
            });
            return out;
        }

        private static String label(View v) {
            String l = ((TernView) v).label();
            return l == null ? "" : l;
        }

        private List<double[]> type(String text) {
            List<double[]> out = new ArrayList<>();
            List<View> fields = sorted("input");
            if (fields.isEmpty()) return out;
            int node = ((TernView) fields.get(0)).node();
            StringBuilder b = new StringBuilder();
            for (char c : text.toCharArray()) {
                b.append(c);
                out.add(host.send(node, "input", TernHost.detail("value", b.toString())));
            }
            return out;
        }

        void todos() {
            List<double[]> toggles = new ArrayList<>();
            for (int round = 0; round < 5; round++) {
                int n = 0;
                for (View v : sorted("button")) {
                    String l = label(v);
                    if (!(l.isEmpty() || l.equals("✓"))) continue;
                    toggles.add(host.send(((TernView) v).node(), "click", null));
                    if (++n == 4) break;
                }
            }
            List<double[]> typing = type("Milch kaufen");
            List<double[]> deletes = new ArrayList<>();
            for (int i = 0; i < 5; i++) {
                for (View v : sorted("button")) {
                    if (label(v).equals("×")) {
                        deletes.add(host.send(((TernView) v).node(), "click", null));
                        break;
                    }
                }
            }
            report("todos toggle", toggles);
            report("todos type", typing);
            report("todos delete first", deletes);
            main.postDelayed(this::rows, 500);
        }

        void rows() {
            View tab = null;
            for (View v : sorted("button")) {
                if (label(v).endsWith("Zeilen")) tab = v;
            }
            if (tab == null) {
                host.log.log("bench: no list tab");
                return;
            }
            List<double[]> open = new ArrayList<>();
            open.add(host.send(((TernView) tab).node(), "click", null));
            report("rows open", open);
            host.log.log("rows: " + host.views().size() + " views, memory " + pss() + "; go " + Ternnative.memory());
            main.postDelayed(() -> {
                List<double[]> typing = type("Hallo Welt, 1000 Zeilen");
                List<double[]> ticks = new ArrayList<>();
                int n = 0;
                for (View v : sorted("check")) {
                    TernView c = (TernView) v;
                    ticks.add(host.send(c.node(), "change", TernHost.detail("checked", !c.checked())));
                    if (++n == 10) break;
                }
                report("rows type", typing);
                report("rows tick", ticks);
                main.postDelayed(this::scroll, 500);
            }, 500);
        }

        private void report(String name, List<double[]> xs) {
            if (xs.isEmpty()) return;
            List<Double> total = new ArrayList<>(), go = new ArrayList<>();
            double apply = 0, patches = 0;
            for (double[] x : xs) {
                total.add(x[0] + x[1]);
                go.add(x[0]);
                apply += x[1];
                patches += x[2];
            }
            Collections.sort(total);
            Collections.sort(go);
            host.log.log(String.format(Locale.US,
                    "bench %s x%d: go median %.2f ms max %.2f ms, total median %.2f ms max %.2f ms, apply %.2f ms avg, %.1f patches avg",
                    name, xs.size(), go.get(go.size() / 2), go.get(go.size() - 1), total.get(total.size() / 2),
                    total.get(total.size() - 1), apply / xs.size(), patches / xs.size()));
        }

        /** scroll scrolls the long list to the bottom and back in 8 s, one
         * step per display refresh, and counts the refreshes that came late. */
        void scroll() {
            ScrollView found = null;
            for (View v : sorted("scroll")) {
                if (v instanceof ScrollView) {
                    found = (ScrollView) v;
                    break;
                }
            }
            if (found == null) {
                host.log.log("bench: no scroll view");
                return;
            }
            final ScrollView scroll = found;
            View content = scroll.getChildAt(0);
            final int maxY = Math.max(0, content.getHeight() - scroll.getHeight());
            final float density = scroll.getResources().getDisplayMetrics().density;
            final float rate = scroll.getDisplay().getRefreshRate();
            final long refresh = (long) (1e9 / rate);
            final long length = 8_000_000_000L;
            final List<Double> work = new ArrayList<>();
            Choreographer.FrameCallback cb = new Choreographer.FrameCallback() {
                long start, last, worst;
                int frames, dropped, maxViews;

                @Override
                public void doFrame(long now) {
                    if (start == 0) {
                        start = last = now;
                        Choreographer.getInstance().postFrameCallback(this);
                        return;
                    }
                    long dt = now - last;
                    last = now;
                    frames++;
                    worst = Math.max(worst, dt);
                    dropped += Math.max(0, Math.round((double) dt / refresh) - 1);
                    double p = (double) (now - start) / length;
                    if (p >= 1) {
                        scroll.scrollTo(0, 0);
                        Collections.sort(work);
                        host.log.log(String.format(Locale.US,
                                "bench scroll: %d pt down and up in 8 s, %d frames, %d dropped, worst %.2f ms (refresh %.2f ms), work per frame median %.2f ms max %.2f ms, at most %d views",
                                Math.round(maxY / density), frames, dropped, worst / 1e6, refresh / 1e6,
                                work.get(work.size() / 2), work.get(work.size() - 1), maxViews));
                        host.log.log("memory after bench: " + pss() + "; go " + Ternnative.memory());
                        main.postDelayed(() -> host.log.log("memory 2 s after bench: " + pss() + "; go " + Ternnative.memory()), 2000);
                        return;
                    }
                    double tri = p < 0.5 ? p * 2 : (1 - p) * 2;
                    long t0 = System.nanoTime();
                    scroll.scrollTo(0, (int) Math.round(maxY * tri));
                    work.add((System.nanoTime() - t0) / 1e6);
                    maxViews = Math.max(maxViews, host.views().size());
                    Choreographer.getInstance().postFrameCallback(this);
                }
            };
            Choreographer.getInstance().postFrameCallback(cb);
        }
    }
}
