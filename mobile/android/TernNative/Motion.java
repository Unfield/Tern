package land.tern.host;

import android.view.View;

/** Motion: a view's transform and its animations, as Go computes them
 * (mobile/views.go). */
final class Motion {
    private Motion() {}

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
        if (!(v.getTag(Layers.R_SPIN) instanceof android.animation.Animator) && v.getRotation() != r) v.setRotation(r);
    }
}
