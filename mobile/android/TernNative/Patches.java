package land.tern.host;

import android.util.JsonReader;
import android.util.JsonToken;

import java.io.IOException;
import java.io.StringReader;
import java.util.ArrayList;
import java.util.List;

// The patches Go sends (mobile.Patch, mobile.View, mobile.Tab and
// mobile.BarItem), read with a streaming reader: mounting a long list
// makes hundreds of patches, and a tree of JSONObjects would cost more
// than applying them.

/** One view as Go describes it (mobile.View). */
final class Spec {
    String t = "";
    int n;
    double x, y, w, h;
    double[] c = new double[4];
    double r;
    int rc;
    double bw;
    double[] bc = new double[4];
    String be;
    double fd;
    boolean hd, cl, nh, sx, sy;
    /** overscroll-behavior on the block axis: null, contain or none. */
    String os;
    /** letter-spacing in points, which the text's width includes. */
    double ls;
    double cw = -1, ch = -1;
    String s;
    double b = Double.NaN;
    String f;
    double z = Double.NaN;
    double[] fg = new double[4];
    double[] p = new double[4];
    String ph, it;
    double lh;
    /** A text field's text-align: "" for the start edge, left, right or center. */
    String ta = "";
    boolean on, tap;
    /** Accessibility (A11y.java): role, name, flags (mobile.View.AX), a
     * heading's level, value, hint, a range's "min max now", an item's
     * "pos size". */
    String role, a11y, av, ad, ar, as;
    int ax, lv;
    String u, fit, o, rg;
    boolean off;
    /** Web views (an <iframe>, mobile/frames.go): srcdoc, flags, Referer. */
    String doc, rp;
    int wf;
    /** Text fields (mobile/keyboard.go): keyboard, return key, autofill,
     * read only; autocapitalize, autocorrect and spellcheck. */
    String kb, ek, ac, cp, cr, sc;
    boolean ro;
    /** Swipe actions and context menu items (mobile.View.Swipe, Menu);
     * lp: a contextmenu listener; rf: the node pull to refresh fires on;
     * pan: pointer listeners for a drag. */
    String sw, cm;
    boolean lp, pan;
    /** Reorder mode (Reorder): rr, a row of a list in reorder mode; mv,
     * its TalkBack moves, "move label" lines. */
    boolean rr;
    String mv;
    int rf;
    /** A CSS animation (@keyframes) the view plays: see Motion.css. */
    String ca;
    /** Seconds a turn takes: the view spins (a CSS spinner). */
    double sp;
    /** box-shadow: "x y blur spread r g b a", several separated by ";". */
    String sh;
    /** The look beyond fill and border: transform "sx sy rotate skew ox
     * oy", gradient, outline "width offset r g b a" (Frames.Box). */
    String tf, gr, ol;
    /** position: sticky: "top max" (TernScreen.stick). */
    String sk;
    /** appearance: none: a select without its own chevron. */
    boolean pl;

    double size() { return Double.isNaN(z) ? 16 : z; }
}

/** A tab of the tab bar (mobile.Tab). */
final class TabSpec {
    String path = "", title = "", icon;
}

/** An item of a navigation bar (mobile.BarItem): a button that taps node
 * n, or with items a menu. */
final class BarSpec {
    int n;
    String s, i;
    boolean lead, off, bad;
    List<BarSpec> items;
    /** A round picture (data-native-avatar): its initials and image URL,
     * and the initials' circle and text colors as the page draws them. */
    String av, img;
    double[] avbg, avfg;
    /** In a menu: a group shown in place, a checkable item's state
     * ("on", "off") and whether it is a radio. */
    boolean grp, radio;
    String chk;
}

/** One change to the views or the screens (mobile.Patch). */
final class Patch {
    String op = "";
    int s;
    boolean hasS;
    String url, title, k, p, after, from, to;
    /** A device request's arguments (JSON; TernDevice). */
    String arg;
    /** A layer's type (Layers). */
    String type;
    /** An animation (Motion). */
    String an;
    Spec v;
    double dx, dy, w, h;
    double[] bg;
    int tab;
    boolean hasTab;
    /** The page's refresh node, or the node a refresh ended on. */
    int n;
    List<TabSpec> tabs;
    List<BarSpec> bar;
    /** The bar's JSON, to compare bars. */
    String barKey = "";

    static List<Patch> parse(String json) throws IOException {
        List<Patch> out = new ArrayList<>();
        JsonReader r = new JsonReader(new StringReader(json));
        r.beginArray();
        while (r.hasNext()) out.add(patch(r));
        r.endArray();
        return out;
    }

    private static Patch patch(JsonReader r) throws IOException {
        Patch p = new Patch();
        r.beginObject();
        while (r.hasNext()) {
            String name = r.nextName();
            if (r.peek() == JsonToken.NULL) {
                r.nextNull();
                continue;
            }
            switch (name) {
                case "op": p.op = r.nextString(); break;
                case "s": p.s = r.nextInt(); p.hasS = true; break;
                case "url": p.url = r.nextString(); break;
                case "title": p.title = r.nextString(); break;
                case "arg": p.arg = r.nextString(); break;
                case "type": p.type = r.nextString(); break;
                case "an": p.an = r.nextString(); break;
                case "k": p.k = r.nextString(); break;
                case "p": p.p = r.nextString(); break;
                case "after": p.after = r.nextString(); break;
                case "from": p.from = r.nextString(); break;
                case "to": p.to = r.nextString(); break;
                case "v": p.v = spec(r); break;
                case "dx": p.dx = r.nextDouble(); break;
                case "dy": p.dy = r.nextDouble(); break;
                case "w": p.w = r.nextDouble(); break;
                case "h": p.h = r.nextDouble(); break;
                case "bg": p.bg = new double[4]; color(r, p.bg); break;
                case "tab": p.tab = r.nextInt(); p.hasTab = true; break;
                case "n": p.n = r.nextInt(); break;
                case "tabs": p.tabs = tabs(r); break;
                case "bar": {
                    StringBuilder key = new StringBuilder();
                    p.bar = bar(r, key);
                    p.barKey = key.toString();
                    break;
                }
                default: r.skipValue();
            }
        }
        r.endObject();
        return p;
    }

    private static void color(JsonReader r, double[] into) throws IOException {
        r.beginArray();
        int i = 0;
        while (r.hasNext()) {
            double v = r.nextDouble();
            if (i < into.length) into[i] = v;
            i++;
        }
        r.endArray();
    }

    private static Spec spec(JsonReader r) throws IOException {
        Spec s = new Spec();
        r.beginObject();
        while (r.hasNext()) {
            String name = r.nextName();
            if (r.peek() == JsonToken.NULL) {
                r.nextNull();
                continue;
            }
            switch (name) {
                case "t": s.t = r.nextString(); break;
                case "n": s.n = r.nextInt(); break;
                case "x": s.x = r.nextDouble(); break;
                case "y": s.y = r.nextDouble(); break;
                case "w": s.w = r.nextDouble(); break;
                case "h": s.h = r.nextDouble(); break;
                case "c": color(r, s.c); break;
                case "r": s.r = r.nextDouble(); break;
                case "rc": s.rc = r.nextInt(); break;
                case "bw": s.bw = r.nextDouble(); break;
                case "bc": color(r, s.bc); break;
                case "be": s.be = r.nextString(); break;
                case "fd": s.fd = r.nextDouble(); break;
                case "hd": s.hd = r.nextBoolean(); break;
                case "cl": s.cl = r.nextBoolean(); break;
                case "nh": s.nh = r.nextBoolean(); break;
                case "ls": s.ls = r.nextDouble(); break;
                case "sx": s.sx = r.nextBoolean(); break;
                case "sy": s.sy = r.nextBoolean(); break;
                case "os": s.os = r.nextString(); break;
                case "cw": s.cw = r.nextDouble(); break;
                case "ch": s.ch = r.nextDouble(); break;
                case "s": s.s = r.nextString(); break;
                case "b": s.b = r.nextDouble(); break;
                case "f": s.f = r.nextString(); break;
                case "z": s.z = r.nextDouble(); break;
                case "fg": color(r, s.fg); break;
                case "p": color(r, s.p); break;
                case "ph": s.ph = r.nextString(); break;
                case "lh": s.lh = r.nextDouble(); break;
                case "ta": s.ta = r.nextString(); break;
                case "it": s.it = r.nextString(); break;
                case "on": s.on = r.nextBoolean(); break;
                case "tap": s.tap = r.nextBoolean(); break;
                case "role": s.role = r.nextString(); break;
                case "a11y": s.a11y = r.nextString(); break;
                case "ax": s.ax = r.nextInt(); break;
                case "lv": s.lv = r.nextInt(); break;
                case "av": s.av = r.nextString(); break;
                case "ad": s.ad = r.nextString(); break;
                case "ar": s.ar = r.nextString(); break;
                case "as": s.as = r.nextString(); break;
                case "u": s.u = r.nextString(); break;
                case "fit": s.fit = r.nextString(); break;
                case "doc": s.doc = r.nextString(); break;
                case "wf": s.wf = r.nextInt(); break;
                case "rp": s.rp = r.nextString(); break;
                case "o": s.o = r.nextString(); break;
                case "rg": s.rg = r.nextString(); break;
                case "off": s.off = r.nextBoolean(); break;
                case "kb": s.kb = r.nextString(); break;
                case "ek": s.ek = r.nextString(); break;
                case "ac": s.ac = r.nextString(); break;
                case "cp": s.cp = r.nextString(); break;
                case "cr": s.cr = r.nextString(); break;
                case "sc": s.sc = r.nextString(); break;
                case "ro": s.ro = r.nextBoolean(); break;
                case "sw": s.sw = r.nextString(); break;
                case "cm": s.cm = r.nextString(); break;
                case "lp": s.lp = r.nextBoolean(); break;
                case "pan": s.pan = r.nextBoolean(); break;
                case "rr": s.rr = r.nextBoolean(); break;
                case "mv": s.mv = r.nextString(); break;
                case "rf": s.rf = r.nextInt(); break;
                case "sp": s.sp = r.nextDouble(); break;
                case "ca": s.ca = r.nextString(); break;
                case "sh": s.sh = r.nextString(); break;
                case "tf": s.tf = r.nextString(); break;
                case "gr": s.gr = r.nextString(); break;
                case "ol": s.ol = r.nextString(); break;
                case "sk": s.sk = r.nextString(); break;
                case "pl": s.pl = r.nextBoolean(); break;
                default: r.skipValue();
            }
        }
        r.endObject();
        return s;
    }

    private static List<TabSpec> tabs(JsonReader r) throws IOException {
        List<TabSpec> out = new ArrayList<>();
        r.beginArray();
        while (r.hasNext()) {
            TabSpec t = new TabSpec();
            r.beginObject();
            while (r.hasNext()) {
                String name = r.nextName();
                if (r.peek() == JsonToken.NULL) {
                    r.nextNull();
                    continue;
                }
                switch (name) {
                    case "path": t.path = r.nextString(); break;
                    case "title": t.title = r.nextString(); break;
                    case "icon": t.icon = r.nextString(); break;
                    default: r.skipValue();
                }
            }
            r.endObject();
            out.add(t);
        }
        r.endArray();
        return out;
    }

    private static List<BarSpec> bar(JsonReader r, StringBuilder key) throws IOException {
        List<BarSpec> out = new ArrayList<>();
        r.beginArray();
        key.append('[');
        while (r.hasNext()) {
            BarSpec b = new BarSpec();
            r.beginObject();
            key.append('{');
            while (r.hasNext()) {
                String name = r.nextName();
                if (r.peek() == JsonToken.NULL) {
                    r.nextNull();
                    continue;
                }
                key.append(name).append('=');
                switch (name) {
                    case "n": b.n = r.nextInt(); key.append(b.n); break;
                    case "s": b.s = r.nextString(); key.append(b.s); break;
                    case "i": b.i = r.nextString(); key.append(b.i); break;
                    case "lead": b.lead = r.nextBoolean(); key.append(b.lead); break;
                    case "off": b.off = r.nextBoolean(); key.append(b.off); break;
                    case "bad": b.bad = r.nextBoolean(); key.append(b.bad); break;
                    case "items": b.items = bar(r, key); break;
                    case "av": b.av = r.nextString(); key.append(b.av); break;
                    case "img": b.img = r.nextString(); key.append(b.img); break;
                    case "avbg": b.avbg = new double[4]; color(r, b.avbg); key.append(java.util.Arrays.toString(b.avbg)); break;
                    case "avfg": b.avfg = new double[4]; color(r, b.avfg); key.append(java.util.Arrays.toString(b.avfg)); break;
                    case "grp": b.grp = r.nextBoolean(); key.append(b.grp); break;
                    case "radio": b.radio = r.nextBoolean(); key.append(b.radio); break;
                    case "chk": b.chk = r.nextString(); key.append(b.chk); break;
                    default: r.skipValue();
                }
                key.append(';');
            }
            r.endObject();
            key.append('}');
            out.add(b);
        }
        r.endArray();
        key.append(']');
        return out;
    }
}
