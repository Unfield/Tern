package land.tern.host;

import android.animation.Animator;
import android.animation.AnimatorListenerAdapter;
import android.animation.ValueAnimator;
import android.graphics.Rect;
import android.view.View;
import android.view.animation.LinearInterpolator;

import java.util.ArrayList;
import java.util.List;

/**
 * Motion: a view's transform and the animations Go computes
 * (mobile/motion.go). A patch's an is entries separated by ";", each
 * "channel duration delay values", the values sampled evenly over the
 * duration. A ValueAnimator plays them on the main thread: nothing of Go
 * or JavaScript runs while they play.
 */
final class Motion {
    private Motion() {}

    /** The tag key of a view's running animator. */
    private static final int R_ANIM = 0x7e7e0002;

    /** transform turns and scales v ("sx sy rotate skew ox oy", null for
     * none) about the origin ox, oy (points, density d). Skew has no
     * view property on Android and is left out. A spinning view keeps its
     * spin's rotation. */
    static void transform(View v, String tf, float d) {
        float sx = 1, sy = 1, r = 0, ox = v.getWidth() / 2f, oy = v.getHeight() / 2f;
        if (tf != null && !tf.isEmpty()) {
            String[] n = tf.trim().split(" ");
            if (n.length == 6) {
                sx = Float.parseFloat(n[0]);
                sy = Float.parseFloat(n[1]);
                r = Float.parseFloat(n[2]);
                ox = Float.parseFloat(n[4]) * d;
                oy = Float.parseFloat(n[5]) * d;
            }
        }
        if (v.getPivotX() != ox) v.setPivotX(ox);
        if (v.getPivotY() != oy) v.setPivotY(oy);
        if (v.getScaleX() != sx) v.setScaleX(sx);
        if (v.getScaleY() != sy) v.setScaleY(sy);
        if (!(v.getTag(Layers.R_SPIN) instanceof Animator) && v.getRotation() != r) v.setRotation(r);
    }

    /** One channel of an animation. */
    static final class Channel {
        String name;
        long dur, delay;
        float[] v;
    }

    static List<Channel> parse(String an) {
        List<Channel> out = new ArrayList<>();
        if (an == null || an.isEmpty()) return out;
        for (String e : an.split(";")) {
            String[] f = e.trim().split(" ", 4);
            if (f.length != 4) continue;
            String[] vs = f[3].split(",");
            if (vs.length < 2) continue;
            Channel c = new Channel();
            c.name = f[0];
            c.dur = Math.round(Double.parseDouble(f[1]) * 1000);
            c.delay = Math.round(Double.parseDouble(f[2]) * 1000);
            c.v = new float[vs.length];
            for (int i = 0; i < vs.length; i++) c.v[i] = Float.parseFloat(vs[i]);
            out.add(c);
        }
        return out;
    }

    /** at is the samples' value at fraction f of the time. */
    static float at(float[] v, float f) {
        if (f <= 0) return v[0];
        if (f >= 1) return v[v.length - 1];
        float x = f * (v.length - 1);
        int i = (int) x;
        return v[i] + (v[i + 1] - v[i]) * (x - i);
    }

    private static Channel find(List<Channel> cs, String name) {
        for (Channel c : cs) if (c.name.equals(name)) return c;
        return null;
    }

    private static void stop(View v) {
        Object a = v.getTag(R_ANIM);
        if (a instanceof Animator) ((Animator) a).cancel();
        v.setTag(R_ANIM, null);
    }

    /** reset ends v's animation and its marks, for a view kept for reuse. */
    static void reset(View v) {
        stop(v);
        css(v, null, 1);
        v.setTranslationX(0);
        v.setTranslationY(0);
        v.setClipBounds(null);
    }

    private static ValueAnimator animator(View v, long dur, long delay) {
        stop(v);
        ValueAnimator a = ValueAnimator.ofFloat(0, 1);
        a.setDuration(Math.max(1, dur));
        a.setStartDelay(Math.max(0, delay));
        a.setInterpolator(new LinearInterpolator());
        v.setTag(R_ANIM, a);
        return a;
    }

    /**
     * play runs keyframe channels (o, x, y, sx, sy, r, h, w) on v,
     * density d. keep leaves it at the last frame (an outro); done runs
     * when they end.
     */
    static void play(View v, String an, boolean keep, float d, Runnable done) {
        List<Channel> cs = parse(an);
        if (cs.isEmpty()) {
            if (done != null) done.run();
            return;
        }
        Channel first = cs.get(0);
        final Channel o = find(cs, "o"), x = find(cs, "x"), y = find(cs, "y"), sx = find(cs, "sx"), sy = find(cs, "sy");
        final Channel r = find(cs, "r"), h = find(cs, "h"), w = find(cs, "w");
        final float alpha = v.getAlpha(), scaleX = v.getScaleX(), scaleY = v.getScaleY(), rot = v.getRotation();
        final Rect clip = new Rect();
        ValueAnimator a = animator(v, first.dur, first.delay);
        ValueAnimator.AnimatorUpdateListener at = an1 -> {
            float f = (float) an1.getAnimatedValue();
            if (o != null) v.setAlpha(alpha * at(o.v, f));
            if (x != null) v.setTranslationX(at(x.v, f) * d);
            if (y != null) v.setTranslationY(at(y.v, f) * d);
            if (sx != null) v.setScaleX(scaleX * at(sx.v, f));
            if (sy != null) v.setScaleY(scaleY * at(sy.v, f));
            if (r != null) v.setRotation(rot + at(r.v, f));
            if (h != null || w != null) {
                clip.set(0, 0, Math.round(v.getWidth() * (w == null ? 1 : at(w.v, f))),
                        Math.round(v.getHeight() * (h == null ? 1 : at(h.v, f))));
                v.setClipBounds(clip);
            }
        };
        a.addUpdateListener(at);
        a.addListener(new AnimatorListenerAdapter() {
            boolean cancelled;

            @Override public void onAnimationCancel(Animator an1) { cancelled = true; }

            @Override
            public void onAnimationEnd(Animator an1) {
                if (v.getTag(R_ANIM) == a) v.setTag(R_ANIM, null);
                if (!keep || cancelled) {
                    if (o != null) v.setAlpha(alpha);
                    v.setTranslationX(0);
                    v.setTranslationY(0);
                    v.setScaleX(scaleX);
                    v.setScaleY(scaleY);
                    if (r != null) v.setRotation(rot);
                    v.setClipBounds(null);
                }
                if (done != null && !cancelled) done.run();
            }
        });
        // The first frame shows during the delay, as on the web.
        at.onAnimationUpdate(a);
        a.start();
    }

    /** The tag keys of a view's CSS animation: its animator and its spec. */
    private static final int R_CSS = 0x7e7e0011, R_CSS_SPEC = 0x7e7e0012;

    /**
     * css runs a CSS animation (@keyframes, a patch's ca): "@ repeat
     * fill", then channels (o, x, y, sx, sy, r) as play has them. Go made
     * the iterations and directions into the values, so it loops (repeat
     * inf) or plays once; fill forwards or both keeps the last frame. The
     * same spec again leaves it running; null or "" stops it.
     */
    static void css(View v, String spec, float d) {
        String was = (String) v.getTag(R_CSS_SPEC);
        if (spec == null) spec = "";
        if (spec.equals(was == null ? "" : was)) return;
        Object old = v.getTag(R_CSS);
        if (old instanceof Animator) ((Animator) old).cancel();
        v.setTag(R_CSS, null);
        v.setTag(R_CSS_SPEC, spec.isEmpty() ? null : spec);
        if (spec.isEmpty()) return;
        int semi = spec.indexOf(';');
        if (!spec.startsWith("@ ") || semi < 0) return;
        String[] head = spec.substring(2, semi).split(" ");
        boolean loop = head.length > 0 && head[0].equals("inf");
        String fill = head.length > 1 ? head[1] : "none";
        List<Channel> cs = parse(spec.substring(semi + 1));
        if (cs.isEmpty()) return;
        Channel first = cs.get(0);
        final Channel o = find(cs, "o"), x = find(cs, "x"), y = find(cs, "y"), sx = find(cs, "sx"), sy = find(cs, "sy");
        final Channel r = find(cs, "r");
        final float alpha = v.getAlpha(), scaleX = v.getScaleX(), scaleY = v.getScaleY(), rot = v.getRotation();
        final float tx = v.getTranslationX(), ty = v.getTranslationY();
        ValueAnimator a = ValueAnimator.ofFloat(0, 1);
        a.setDuration(Math.max(1, first.dur));
        a.setStartDelay(Math.max(0, first.delay));
        a.setInterpolator(new LinearInterpolator());
        if (loop) a.setRepeatCount(ValueAnimator.INFINITE);
        ValueAnimator.AnimatorUpdateListener at = an1 -> {
            float f = (float) an1.getAnimatedValue();
            if (o != null) v.setAlpha(alpha * at(o.v, f));
            if (x != null) v.setTranslationX(tx + at(x.v, f) * d);
            if (y != null) v.setTranslationY(ty + at(y.v, f) * d);
            if (sx != null) v.setScaleX(scaleX * at(sx.v, f));
            if (sy != null) v.setScaleY(scaleY * at(sy.v, f));
            if (r != null) v.setRotation(rot + at(r.v, f));
        };
        a.addUpdateListener(at);
        final boolean keep = fill.equals("forwards") || fill.equals("both");
        a.addListener(new AnimatorListenerAdapter() {
            boolean cancelled;

            @Override public void onAnimationCancel(Animator an1) { cancelled = true; }

            @Override
            public void onAnimationEnd(Animator an1) {
                if (v.getTag(R_CSS) == a) v.setTag(R_CSS, null);
                if (keep && !cancelled) return;
                if (o != null) v.setAlpha(alpha);
                if (x != null) v.setTranslationX(tx);
                if (y != null) v.setTranslationY(ty);
                if (sx != null) v.setScaleX(scaleX);
                if (sy != null) v.setScaleY(scaleY);
                if (r != null) v.setRotation(rot);
            }
        });
        // backwards and both show the first frame during the delay.
        if (first.delay == 0 || fill.equals("backwards") || fill.equals("both")) at.onAnimationUpdate(a);
        v.setTag(R_CSS, a);
        a.start();
    }

    /** What a view was before a patch changed it, for progress channels. */
    static final class Before {
        float alpha, sx, sy, rot, x, y;
        int w, h, fill;
    }

    static Before before(View v, Frames.Box box) {
        Before b = new Before();
        Frames.Frame f = Frames.frame(v);
        b.alpha = v.getAlpha();
        b.sx = v.getScaleX();
        b.sy = v.getScaleY();
        b.rot = v.getRotation();
        b.x = f.l + v.getTranslationX();
        b.y = f.t + v.getTranslationY();
        b.w = f.w;
        b.h = f.h;
        b.fill = box == null ? 0 : box.fill;
        return b;
    }

    /** change runs progress channels (po, pc, pt, pf) on v, from what it
     * was (b) to what it is now. */
    static void change(View v, String an, Before b, Frames.Box box) {
        List<Channel> cs = parse(an);
        if (cs.isEmpty()) return;
        final Channel po = find(cs, "po"), pc = find(cs, "pc"), pt = find(cs, "pt"), pf = find(cs, "pf");
        Channel first = cs.get(0);
        final float alpha = v.getAlpha(), sx = v.getScaleX(), sy = v.getScaleY(), rot = v.getRotation();
        final int fill = box == null ? 0 : box.fill;
        Frames.Frame f = Frames.frame(v);
        final int l = f.l, t = f.t, w = f.w, h = f.h;
        final float dx = b.x - l, dy = b.y - t;
        final boolean sized = pf != null && (b.w != w || b.h != h);
        ValueAnimator a = animator(v, first.dur, first.delay);
        ValueAnimator.AnimatorUpdateListener at = an1 -> {
            float k = (float) an1.getAnimatedValue();
            if (po != null) {
                float p = at(po.v, k);
                v.setAlpha(b.alpha + (alpha - b.alpha) * p);
            }
            if (pc != null && box != null) {
                box.fill = mix(b.fill, fill, at(pc.v, k));
                box.invalidateSelf();
            }
            if (pt != null) {
                float p = at(pt.v, k);
                v.setScaleX(b.sx + (sx - b.sx) * p);
                v.setScaleY(b.sy + (sy - b.sy) * p);
                v.setRotation(b.rot + (rot - b.rot) * p);
            }
            if (pf != null) {
                float p = at(pf.v, k);
                v.setTranslationX(dx * (1 - p));
                v.setTranslationY(dy * (1 - p));
                if (sized) {
                    Frames.setPx(v, l, t, Math.round(b.w + (w - b.w) * p), Math.round(b.h + (h - b.h) * p));
                }
            }
        };
        a.addUpdateListener(at);
        a.addListener(new AnimatorListenerAdapter() {
            @Override
            public void onAnimationEnd(Animator an1) {
                if (v.getTag(R_ANIM) == a) v.setTag(R_ANIM, null);
                if (pf != null) {
                    v.setTranslationX(0);
                    v.setTranslationY(0);
                }
            }
        });
        at.onAnimationUpdate(a);
        a.start();
    }

    private static int mix(int a, int b, float p) {
        int out = 0;
        for (int s = 0; s < 32; s += 8) {
            int x = (a >>> s) & 0xff, y = (b >>> s) & 0xff;
            out |= (Math.round(x + (y - x) * p) & 0xff) << s;
        }
        return out;
    }
}
