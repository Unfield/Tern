package land.tern.host;

import android.graphics.Paint;
import android.graphics.Rect;
import android.graphics.Typeface;

import java.util.HashMap;
import java.util.Map;

/**
 * SystemFonts measures text in the system font (Roboto) for Go's layout,
 * with the same paint settings TernLabel draws with: font-family:
 * system-ui and -apple-system name it, and in the monospaced system font
 * (Typeface.MONOSPACE), ui-monospace (also monospace, SF Mono and Menlo).
 * Keys are "<family>/<weight>/<normal|italic>". Go calls width from the thread it
 * lays out on (the main thread, or the dev host's loader), so measuring is
 * synchronized.
 */
public final class SystemFonts implements ternnative.Fonts {
    private static final int[] WEIGHTS = {100, 200, 300, 400, 500, 600, 700, 800, 900};
    private static final Map<String, Typeface> faces = new HashMap<>();

    private final float density;
    private final Paint paint = Paints.text();
    private String lastKey;
    private double lastSize = -1;

    public SystemFonts(float density) { this.density = density; }

    /** typeface returns the system font for a key. */
    public static synchronized Typeface typeface(String key) {
        Typeface f = faces.get(key);
        if (f != null) return f;
        String[] parts = key.split("/");
        int w = 400;
        if (parts.length > 1) {
            try {
                w = Integer.parseInt(parts[1]);
            } catch (NumberFormatException ignored) {
            }
        }
        w = Math.max(1, Math.min(1000, w));
        boolean italic = parts.length > 2 && parts[2].equals("italic");
        f = Typeface.create(parts[0].equals("ui-monospace") ? Typeface.MONOSPACE : Typeface.DEFAULT, w, italic);
        faces.put(key, f);
        return f;
    }

    /** faces describes the faces, with metrics in ems, as JSON (mobile.FontFace). */
    @Override
    public String faces() {
        StringBuilder b = new StringBuilder("[");
        Paint p = Paints.text();
        p.setTextSize(100);
        Rect bounds = new Rect();
        for (String family : new String[] {"system-ui", "ui-monospace"}) {
            for (int w : WEIGHTS) {
                for (int i = 0; i < 2; i++) {
                    boolean italic = i == 1;
                    p.setTypeface(typeface(family + "/" + w + "/" + (italic ? "italic" : "normal")));
                    Paint.FontMetrics fm = p.getFontMetrics();
                    p.getTextBounds("H", 0, 1, bounds);
                    if (b.length() > 1) b.append(',');
                    b.append("{\"Family\":\"").append(family).append("\",\"Weight\":").append(w)
                            .append(",\"Italic\":").append(italic)
                            .append(",\"Ascent\":").append(-fm.ascent / 100)
                            .append(",\"Descent\":").append(fm.descent / 100)
                            .append(",\"LineGap\":").append(fm.leading / 100)
                            .append(",\"CapHeight\":").append(-bounds.top / 100f)
                            .append(",\"UnderlinePos\":").append(p.getUnderlinePosition() / 100)
                            .append(",\"UnderlineThick\":").append(p.getUnderlineThickness() / 100)
                            .append('}');
                }
            }
        }
        return b.append(']').toString();
    }

    /** width measures text in a face at a size, in points. */
    @Override
    public synchronized double width(String key, double size, String text) {
        if (key == null || text == null || text.isEmpty()) return 0;
        if (!key.equals(lastKey) || size != lastSize) {
            paint.setTypeface(typeface(key));
            paint.setTextSize((float) (size * density));
            lastKey = key;
            lastSize = size;
        }
        return paint.measureText(text) / density;
    }
}
