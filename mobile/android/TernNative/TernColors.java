package land.tern.host;

import android.app.AlertDialog;
import android.content.Context;
import android.graphics.drawable.GradientDrawable;
import android.text.Editable;
import android.text.InputFilter;
import android.text.TextWatcher;
import android.util.TypedValue;
import android.view.View;
import android.widget.EditText;
import android.widget.GridLayout;
import android.widget.LinearLayout;

import java.util.Locale;

/**
 * The color dialog of {@code <input type="color">}: Android has no color
 * picker of its own (AndroidX hasn't either), so the host shows a palette
 * of swatches, five shades of twelve hues and grays, and a field for any
 * #rrggbb. A swatch picks its color and closes the dialog; the field picks
 * when OK is tapped.
 */
final class TernColors {
    interface Picked {
        /** val is #rrggbb in lower case. */
        void pick(String val, boolean done);
    }

    private TernColors() {}

    /** The palette's rows: Material's 300, 500, 700 and 900 shades and a gray. */
    private static final int[] PALETTE = {
        0xe57373, 0xf06292, 0xba68c8, 0x9575cd, 0x7986cb, 0x64b5f6, 0x4dd0e1, 0x4db6ac, 0x81c784, 0xdce775, 0xffd54f, 0xffb74d,
        0xf44336, 0xe91e63, 0x9c27b0, 0x673ab7, 0x3f51b5, 0x2196f3, 0x00bcd4, 0x009688, 0x4caf50, 0xcddc39, 0xffc107, 0xff9800,
        0xd32f2f, 0xc2185b, 0x7b1fa2, 0x512da8, 0x303f9f, 0x1976d2, 0x0097a7, 0x00796b, 0x388e3c, 0xafb42b, 0xffa000, 0xf57c00,
        0xb71c1c, 0x880e4f, 0x4a148c, 0x311b92, 0x1a237e, 0x0d47a1, 0x006064, 0x004d40, 0x1b5e20, 0x827717, 0xff6f00, 0xe65100,
        0xffffff, 0xeeeeee, 0xe0e0e0, 0xbdbdbd, 0x9e9e9e, 0x757575, 0x616161, 0x424242, 0x303030, 0x212121, 0x121212, 0x000000,
    };

    static String hex(int rgb) { return String.format(Locale.ROOT, "#%06x", rgb & 0xffffff); }

    /** pick shows the dialog for value; picked hears the chosen color. */
    static void pick(Context c, int theme, String value, Picked picked) {
        float d = c.getResources().getDisplayMetrics().density;
        LinearLayout col = new LinearLayout(c);
        col.setOrientation(LinearLayout.VERTICAL);
        int pad = Math.round(20 * d);
        col.setPadding(pad, Math.round(12 * d), pad, 0);

        GridLayout grid = new GridLayout(c);
        grid.setColumnCount(12);
        col.addView(grid);

        EditText field = new EditText(c);
        field.setSingleLine(true);
        field.setText(value);
        field.setFilters(new InputFilter[] {new InputFilter.LengthFilter(7)});
        field.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
        field.setTypeface(android.graphics.Typeface.MONOSPACE);
        GradientDrawable well = new GradientDrawable();
        well.setCornerRadius(4 * d);
        well.setStroke(Math.max(1, Math.round(d)), 0x33000000);
        well.setColor(TernColorWell.parse(value));
        field.setCompoundDrawablePadding(Math.round(8 * d));
        int ws = Math.round(24 * d);
        well.setBounds(0, 0, ws, ws);
        field.setCompoundDrawablesRelative(well, null, null, null);
        LinearLayout.LayoutParams fl = new LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        fl.topMargin = Math.round(12 * d);
        col.addView(field, fl);
        field.addTextChangedListener(new TextWatcher() {
            @Override public void beforeTextChanged(CharSequence s, int a, int b, int n) {}
            @Override public void onTextChanged(CharSequence s, int a, int b, int n) {}
            @Override public void afterTextChanged(Editable e) {
                String v = normal(e.toString());
                if (v != null) well.setColor(TernColorWell.parse(v));
            }
        });

        AlertDialog dlg = new AlertDialog.Builder(c, theme)
                .setView(col)
                .setNegativeButton(android.R.string.cancel, null)
                .setPositiveButton(android.R.string.ok, (di, w) -> {
                    String v = normal(field.getText().toString());
                    if (v != null) picked.pick(v, true);
                })
                .create();
        // The swatches fill the dialog's width: twelve to a row.
        int size = Math.round(22 * d), gap = Math.round(2 * d);
        for (int rgb : PALETTE) {
            View sw = new View(c);
            GradientDrawable g = new GradientDrawable();
            g.setColor(0xff000000 | rgb);
            g.setCornerRadius(3 * d);
            if (rgb == 0xffffff) g.setStroke(Math.max(1, Math.round(d)), 0x33000000);
            sw.setBackground(g);
            String h = hex(rgb);
            sw.setContentDescription(h);
            sw.setOnClickListener(v -> {
                dlg.dismiss();
                picked.pick(h, true);
            });
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED, 1f), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.height = size;
            lp.setMargins(gap, gap, gap, gap);
            grid.addView(sw, lp);
        }
        dlg.show();
    }

    /** A #rrggbb (or rrggbb, #rgb) in lower case, or null. */
    static String normal(String s) {
        s = s.trim().toLowerCase(Locale.ROOT);
        if (s.startsWith("#")) s = s.substring(1);
        if (s.length() == 3) s = "" + s.charAt(0) + s.charAt(0) + s.charAt(1) + s.charAt(1) + s.charAt(2) + s.charAt(2);
        if (s.length() != 6) return null;
        for (int i = 0; i < 6; i++) if (Character.digit(s.charAt(i), 16) < 0) return null;
        return "#" + s;
    }
}
