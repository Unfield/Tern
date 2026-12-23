package land.tern.host;

import android.graphics.Canvas;
import android.graphics.ColorFilter;
import android.graphics.Outline;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.PixelFormat;
import android.graphics.RectF;
import android.graphics.drawable.Drawable;
import android.view.View;
import android.view.ViewGroup;

/** Frames places views at the frames Go's layout gave them, in pixels. */
final class Frames {
    /** gradientShader makes a gradient's shader for a box w by h pixels:
     * "L x0 y0 x1 y1" or "R cx cy rx ry" in fractions of the box, then
     * "position r g b a" for each stop; null if the spec is bad. */
    static android.graphics.Shader gradientShader(String gradient, int w, int h) {
        String[] f = gradient.trim().split(" ");
        if (f.length < 15 || (f.length - 5) % 5 != 0) return null;
        double[] n = new double[f.length - 1];
        for (int i = 1; i < f.length; i++) n[i - 1] = Double.parseDouble(f[i]);
        int stops = (n.length - 4) / 5;
        int[] colors = new int[stops];
        float[] at = new float[stops];
        for (int i = 0; i < stops; i++) {
            int k = 4 + i * 5;
            at[i] = (float) n[k];
            colors[i] = color(n[k + 1], n[k + 2], n[k + 3], n[k + 4]);
        }
        android.graphics.Shader.TileMode clamp = android.graphics.Shader.TileMode.CLAMP;
        if (f[0].equals("L")) {
            return new android.graphics.LinearGradient((float) (n[0] * w), (float) (n[1] * h), (float) (n[2] * w),
                    (float) (n[3] * h), colors, at, clamp);
        }
        float cx = (float) (n[0] * w), cy = (float) (n[1] * h);
        float rx = (float) Math.max(0.5, n[2] * w), ry = (float) Math.max(0.5, n[3] * h);
        android.graphics.Shader sh = new android.graphics.RadialGradient(cx, cy, rx, colors, at, clamp);
        android.graphics.Matrix m = new android.graphics.Matrix();
        m.setScale(1, ry / rx, cx, cy);
        sh.setLocalMatrix(m);
        return sh;
    }

    private Frames() {}

    /** A child's frame in its parent, in pixels. */
    static final class Frame extends ViewGroup.LayoutParams {
        int l, t, w, h;
        /** How far the view reaches below its frame: a scroll view that
         * ends at the page's bottom runs on under the navigation bar
         * (TernScreen.fitEdges). */
        int below;

        Frame() { super(0, 0); }
    }

    static Frame frame(View v) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (lp instanceof Frame) return (Frame) lp;
        Frame f = new Frame();
        v.setLayoutParams(f);
        return f;
    }

    /** set gives v a frame in points (density d) and places it now. */
    static void set(View v, double x, double y, double w, double h, float d) {
        int l = (int) Math.round(x * d), t = (int) Math.round(y * d);
        int r = (int) Math.round((x + w) * d), b = (int) Math.round((y + h) * d);
        setPx(v, l, t, Math.max(0, r - l), Math.max(0, b - t));
    }

    static void setPx(View v, int l, int t, int w, int h) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        Frame f;
        if (lp instanceof Frame) {
            f = (Frame) lp;
            if (f.l == l && f.t == t && f.w == w && f.h == h && v.getParent() != null && !v.isLayoutRequested()) return;
        } else {
            f = new Frame();
        }
        f.l = l;
        f.t = t;
        f.w = w;
        f.h = h;
        if (lp != f) v.setLayoutParams(f);
        if (v.getParent() instanceof AbsLayout) {
            measure(v);
            layout(v);
        }
    }

    /** offset moves a view by dx, dy pixels. */
    static void offset(View v, int dx, int dy) {
        Frame f = frame(v);
        f.l += dx;
        f.t += dy;
        v.offsetLeftAndRight(dx);
        v.offsetTopAndBottom(dy);
    }

    static void measure(View v) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (!(lp instanceof Frame)) return;
        Frame f = (Frame) lp;
        v.measure(View.MeasureSpec.makeMeasureSpec(f.w, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(f.h + f.below, View.MeasureSpec.EXACTLY));
    }

    static void layout(View v) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (!(lp instanceof Frame)) return;
        Frame f = (Frame) lp;
        v.layout(f.l, f.t, f.l + f.w, f.t + f.h + f.below);
    }

    static int color(double[] c) {
        return android.graphics.Color.argb((int) Math.round(clamp(c[3]) * 255), (int) Math.round(clamp(c[0]) * 255),
                (int) Math.round(clamp(c[1]) * 255), (int) Math.round(clamp(c[2]) * 255));
    }

    static int color(double r, double g, double b, double a) {
        return android.graphics.Color.argb((int) Math.round(clamp(a) * 255), (int) Math.round(clamp(r) * 255),
                (int) Math.round(clamp(g) * 255), (int) Math.round(clamp(b) * 255));
    }

    private static double clamp(double v) { return v < 0 ? 0 : v > 1 ? 1 : v; }

    /**
     * Box is a view's background: its fill, its border (all sides alike,
     * or each side its own: edges), and its corners.
     */
    static final class Box extends Drawable {
        int fill;
        float radius;
        /** Corners with the radius: 1 top left, 2 top right, 4 bottom right, 8 bottom left. */
        int corners = 15;
        float stroke;
        int strokeColor;
        /** Per side (top, right, bottom, left): width in pixels and color. */
        float[] edgeW;
        int[] edgeC;
        /** box-shadows, the first on top: offset, blur and spread in
         * pixels, and color, five numbers each (null: none). */
        float[] shadows;
        /** The background's gradient (Look), its spec; null none. */
        String gradient;
        private android.graphics.Shader shader;
        private int shaderW = -1, shaderH = -1;
        /** outline: width and offset in pixels, and color (0: none). */
        float outlineW, outlineOff;
        int outlineColor;

        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Path path = new Path();
        private final RectF rect = new RectF();
        private final float[] radii = new float[8];

        /** set takes a spec's box: fill, radius, corners, border, edges. */
        boolean set(Spec s, float d) {
            int fill = s.c[3] > 0 ? color(s.c) : 0;
            float r = (float) (Math.min(s.r, Math.min(s.w, s.h) / 2) * d);
            int corners = s.rc != 0 ? s.rc : 15;
            float stroke = (float) (s.bw * d);
            int strokeColor = s.bw > 0 ? color(s.bc) : 0;
            float[] ew = null;
            int[] ec = null;
            if (s.be != null && !s.be.isEmpty()) {
                String[] n = s.be.trim().split(" ");
                if (n.length == 20) {
                    ew = new float[4];
                    ec = new int[4];
                    for (int i = 0; i < 4; i++) {
                        ew[i] = (float) (Double.parseDouble(n[i * 5]) * d);
                        ec[i] = color(Double.parseDouble(n[i * 5 + 1]), Double.parseDouble(n[i * 5 + 2]),
                                Double.parseDouble(n[i * 5 + 3]), Double.parseDouble(n[i * 5 + 4]));
                    }
                }
            }
            float[] sh = null;
            if (s.sh != null && !s.sh.isEmpty()) {
                String[] all = s.sh.split(";");
                float[] out = new float[all.length * 5];
                int k = 0;
                for (String one : all) {
                    String[] n = one.trim().split(" ");
                    if (n.length != 8) continue;
                    for (int i = 0; i < 4; i++) out[k + i] = (float) (Double.parseDouble(n[i]) * d);
                    out[k + 4] = Float.intBitsToFloat(color(Double.parseDouble(n[4]), Double.parseDouble(n[5]),
                            Double.parseDouble(n[6]), Double.parseDouble(n[7])));
                    k += 5;
                }
                if (k > 0) sh = java.util.Arrays.copyOf(out, k);
            }
            String gr = s.gr == null || s.gr.isEmpty() ? null : s.gr;
            float ow = 0, oo = 0;
            int oc = 0;
            if (s.ol != null && !s.ol.isEmpty()) {
                String[] n = s.ol.trim().split(" ");
                if (n.length == 6) {
                    ow = (float) (Double.parseDouble(n[0]) * d);
                    oo = (float) (Double.parseDouble(n[1]) * d);
                    oc = color(Double.parseDouble(n[2]), Double.parseDouble(n[3]), Double.parseDouble(n[4]), Double.parseDouble(n[5]));
                }
            }
            boolean same = fill == this.fill && r == radius && corners == this.corners && stroke == this.stroke
                    && strokeColor == this.strokeColor && java.util.Arrays.equals(ew, edgeW) && java.util.Arrays.equals(ec, edgeC)
                    && java.util.Arrays.equals(sh, shadows) && java.util.Objects.equals(gr, gradient)
                    && ow == outlineW && oo == outlineOff && oc == outlineColor;
            shadows = sh;
            if (!java.util.Objects.equals(gr, gradient)) {
                gradient = gr;
                shader = null;
            }
            outlineW = ow;
            outlineOff = oo;
            outlineColor = oc;
            this.fill = fill;
            radius = r;
            this.corners = corners;
            this.stroke = stroke;
            this.strokeColor = strokeColor;
            edgeW = ew;
            edgeC = ec;
            if (!same) invalidateSelf();
            return !empty();
        }

        boolean empty() {
            return fill == 0 && stroke == 0 && edgeW == null && shadows == null && gradient == null && outlineColor == 0;
        }

        /** shader makes the gradient's shader for a box w by h pixels:
         * "L x0 y0 x1 y1" or "R cx cy rx ry" in fractions of the box, then
         * "position r g b a" for each stop. */
        private android.graphics.Shader shader(int w, int h) {
            if (shader != null && shaderW == w && shaderH == h) return shader;
            shader = gradientShader(gradient, w, h);
            shaderW = w;
            shaderH = h;
            return shader;
        }

        private void shape(RectF r) {
            path.reset();
            if (radius <= 0) {
                path.addRect(r, Path.Direction.CW);
                return;
            }
            float a = (corners & 1) != 0 ? radius : 0, b = (corners & 2) != 0 ? radius : 0;
            float c = (corners & 4) != 0 ? radius : 0, e = (corners & 8) != 0 ? radius : 0;
            radii[0] = radii[1] = a;
            radii[2] = radii[3] = b;
            radii[4] = radii[5] = c;
            radii[6] = radii[7] = e;
            path.addRoundRect(r, radii, Path.Direction.CW);
        }

        @Override
        public void draw(Canvas canvas) {
            rect.set(getBounds());
            if (shadows != null) {
                // The shadows, last first, around the box and not under it:
                // its shape grown by the spread, offset and blurred, with
                // the box's own shape cut out.
                rect.set(getBounds());
                shape(rect);
                canvas.save();
                canvas.clipOutPath(path);
                paint.setStyle(Paint.Style.FILL);
                float keep = radius;
                for (int k = shadows.length - 5; k >= 0; k -= 5) {
                    float x = shadows[k], y = shadows[k + 1], blur = shadows[k + 2], spread = shadows[k + 3];
                    rect.set(getBounds());
                    rect.inset(-spread, -spread);
                    rect.offset(x, y);
                    radius = Math.max(0, keep + spread);
                    shape(rect);
                    paint.setColor(Float.floatToRawIntBits(shadows[k + 4]));
                    // CSS's blur is twice the Gaussian's deviation;
                    // Android's radius is the deviation / 0.57735.
                    paint.setMaskFilter(blur > 0 ? new android.graphics.BlurMaskFilter(blur / 2 / 0.57735f,
                            android.graphics.BlurMaskFilter.Blur.NORMAL) : null);
                    canvas.drawPath(path, paint);
                }
                paint.setMaskFilter(null);
                radius = keep;
                canvas.restore();
                rect.set(getBounds());
            }
            if (fill != 0) {
                paint.setStyle(Paint.Style.FILL);
                paint.setColor(fill);
                if (radius > 0) {
                    shape(rect);
                    canvas.drawPath(path, paint);
                } else {
                    canvas.drawRect(rect, paint);
                }
            }
            if (gradient != null) {
                android.graphics.Shader sh = shader(getBounds().width(), getBounds().height());
                if (sh != null) {
                    paint.setStyle(Paint.Style.FILL);
                    paint.setColor(0xFF000000);
                    paint.setShader(sh);
                    rect.set(getBounds());
                    shape(rect);
                    canvas.drawPath(path, paint);
                    paint.setShader(null);
                }
            }
            if (outlineColor != 0 && outlineW > 0) {
                paint.setStyle(Paint.Style.STROKE);
                paint.setStrokeWidth(outlineW);
                paint.setColor(outlineColor);
                float grow = outlineOff + outlineW / 2;
                rect.set(getBounds());
                rect.inset(-grow, -grow);
                float keep = radius;
                radius = radius > 0 ? Math.max(0, radius + grow) : 0;
                shape(rect);
                radius = keep;
                canvas.drawPath(path, paint);
                rect.set(getBounds());
            }
            if (stroke > 0) {
                paint.setStyle(Paint.Style.STROKE);
                paint.setStrokeWidth(stroke);
                paint.setColor(strokeColor);
                rect.inset(stroke / 2, stroke / 2);
                if (radius > 0) {
                    float keep = radius;
                    radius = Math.max(0, radius - stroke / 2);
                    shape(rect);
                    radius = keep;
                    canvas.drawPath(path, paint);
                } else {
                    canvas.drawRect(rect, paint);
                }
            }
            if (edgeW != null) {
                float w = getBounds().width(), h = getBounds().height();
                if (radius > 0 && corners == 15 && radius >= Math.min(w, h) / 2 - 1) {
                    // A circle's sides are its quarters, as a browser draws
                    // them (a spinner's ring with one side colored).
                    paint.setStyle(Paint.Style.STROKE);
                    for (int i = 0; i < 4; i++) {
                        if (edgeW[i] <= 0 || edgeC[i] == 0) continue;
                        paint.setStrokeWidth(edgeW[i]);
                        paint.setColor(edgeC[i]);
                        rect.set(getBounds());
                        rect.inset(edgeW[i] / 2, edgeW[i] / 2);
                        canvas.drawArc(rect, 225 + 90 * i, 90, false, paint);
                    }
                    return;
                }
                paint.setStyle(Paint.Style.FILL);
                for (int i = 0; i < 4; i++) {
                    if (edgeW[i] <= 0 || edgeC[i] == 0) continue;
                    paint.setColor(edgeC[i]);
                    switch (i) {
                        case 0: canvas.drawRect(0, 0, w, edgeW[0], paint); break;
                        case 1: canvas.drawRect(w - edgeW[1], 0, w, h, paint); break;
                        case 2: canvas.drawRect(0, h - edgeW[2], w, h, paint); break;
                        default: canvas.drawRect(0, 0, edgeW[3], h, paint);
                    }
                }
            }
        }

        @Override
        public void getOutline(Outline o) {
            if (radius > 0 && corners == 15) o.setRoundRect(getBounds(), radius);
            else o.setRect(getBounds());
            o.setAlpha(0);
        }

        @Override public void setAlpha(int alpha) {}
        @Override public void setColorFilter(ColorFilter cf) {}
        @Override public int getOpacity() { return PixelFormat.TRANSLUCENT; }
    }
}
