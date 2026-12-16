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
    private Frames() {}

    /** A child's frame in its parent, in pixels. */
    static final class Frame extends ViewGroup.LayoutParams {
        int l, t, w, h;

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
                View.MeasureSpec.makeMeasureSpec(f.h, View.MeasureSpec.EXACTLY));
    }

    static void layout(View v) {
        ViewGroup.LayoutParams lp = v.getLayoutParams();
        if (!(lp instanceof Frame)) return;
        Frame f = (Frame) lp;
        v.layout(f.l, f.t, f.l + f.w, f.t + f.h);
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
        /** box-shadow: offset, blur and spread in pixels, and color (0: none). */
        float shadowX, shadowY, shadowBlur, shadowSpread;
        int shadowColor;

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
            float sx = 0, sy = 0, sb = 0, ss = 0;
            int sc = 0;
            if (s.sh != null && !s.sh.isEmpty()) {
                String[] n = s.sh.trim().split(" ");
                if (n.length == 8) {
                    sx = (float) (Double.parseDouble(n[0]) * d);
                    sy = (float) (Double.parseDouble(n[1]) * d);
                    sb = (float) (Double.parseDouble(n[2]) * d);
                    ss = (float) (Double.parseDouble(n[3]) * d);
                    sc = color(Double.parseDouble(n[4]), Double.parseDouble(n[5]), Double.parseDouble(n[6]), Double.parseDouble(n[7]));
                }
            }
            boolean same = fill == this.fill && r == radius && corners == this.corners && stroke == this.stroke
                    && strokeColor == this.strokeColor && java.util.Arrays.equals(ew, edgeW) && java.util.Arrays.equals(ec, edgeC)
                    && sx == shadowX && sy == shadowY && sb == shadowBlur && ss == shadowSpread && sc == shadowColor;
            shadowX = sx;
            shadowY = sy;
            shadowBlur = sb;
            shadowSpread = ss;
            shadowColor = sc;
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

        boolean empty() { return fill == 0 && stroke == 0 && edgeW == null; }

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
            if (shadowColor != 0 && (fill >>> 24) == 0xFF && shadowSpread <= 0) {
                // The shadow, under the box: its shape grown by the
                // spread, drawn with a shadow layer and covered by the fill.
                rect.inset(-shadowSpread, -shadowSpread);
                float keep = radius;
                radius = Math.max(0, radius + shadowSpread);
                shape(rect);
                radius = keep;
                paint.setStyle(Paint.Style.FILL);
                paint.setColor(fill);
                paint.setShadowLayer(Math.max(1, shadowBlur), shadowX, shadowY, shadowColor);
                canvas.drawPath(path, paint);
                paint.clearShadowLayer();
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
