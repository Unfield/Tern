package land.tern.host;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.text.InputType;
import android.text.method.PasswordTransformationMethod;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.widget.EditText;
import android.widget.HorizontalScrollView;
import android.widget.ImageView;
import android.widget.ScrollView;
import android.widget.SeekBar;
import android.widget.Switch;

import java.text.DateFormat;
import java.text.ParseException;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;

// The views Tern Native's Android host makes (experimental): one class per
// kind of mobile.View, as TernViews.swift has for UIKit.

/** Text paints measure and draw alike: linear, unhinted advances. */
final class Paints {
    private Paints() {}

    static final int FLAGS = Paint.ANTI_ALIAS_FLAG | Paint.SUBPIXEL_TEXT_FLAG | Paint.LINEAR_TEXT_FLAG;

    static Paint text() {
        Paint p = new Paint(FLAGS);
        p.setHinting(Paint.HINTING_OFF);
        return p;
    }
}

/** A <button>; its label is a child. */
final class TernButton extends AbsLayout {
    TernButton(Context c) {
        super(c);
        kind = "button";
        setClickable(true);
        setFocusable(true);
    }

    @Override
    public void setPressed(boolean pressed) {
        boolean was = isPressed();
        super.setPressed(pressed);
        setAlpha(pressed ? base * 0.6f : base);
        if (pressed != was && onPress != null) onPress.accept(pressed);
    }

    /** The alpha the CSS gives it (opacity). */
    float base = 1;
    /** Told when a finger goes down on it or up, for CSS's :active. */
    java.util.function.Consumer<Boolean> onPress;
}

/** A run of text on a baseline. */
final class TernLabel extends View implements TernView {
    String key = "";
    /** text, or file: a file input's name or Choose File, tapped to pick. */
    String kind = "text";
    int node;
    String text = "";
    float base;
    final Paint paint = Paints.text();

    TernLabel(Context c) {
        super(c);
        setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_YES);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return kind; }
    @Override public String label() { return text; }
    @Override public boolean checked() { return false; }

    void set(String s, Typeface face, float px, int color, float base) {
        if (s == null) s = "";
        boolean changed = !s.equals(text) || paint.getTypeface() != face || paint.getTextSize() != px
                || paint.getColor() != color || this.base != base;
        if (!changed) return;
        if (!s.equals(text)) setContentDescription(s);
        text = s;
        paint.setTypeface(face);
        paint.setTextSize(px);
        paint.setColor(color);
        this.base = base;
        invalidate();
    }

    @Override
    protected void onDraw(Canvas c) {
        if (!text.isEmpty()) c.drawText(text, 0, base, paint);
    }
}

/** An <input>: a native text field, padded as the CSS says. */
final class TernField extends EditText implements TernView {
    String key = "";
    int node;
    final Frames.Box box = new Frames.Box();
    String type = "";
    /** Set while Go changes the field, so that its echo isn't an input. */
    boolean applying;
    /** The value Go last has: an input event only for another. */
    String sent = "";

    TernField(Context c) {
        super(c);
        setBackground(box);
        setSingleLine(true);
        setIncludeFontPadding(false);
        setGravity(Gravity.CENTER_VERTICAL | Gravity.START);
        setMinHeight(0);
        setMinimumHeight(0);
        setMinWidth(0);
        setMinimumWidth(0);
        setImeOptions(EditorInfo.IME_ACTION_DONE);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "input"; }
    @Override public String label() { return getHint() == null ? "" : getHint().toString(); }
    @Override public boolean checked() { return false; }

    void setType(String t) {
        if (t == null) t = "";
        if (t.equals(type)) return;
        type = t;
        int in;
        switch (t) {
            case "number": in = InputType.TYPE_CLASS_NUMBER | InputType.TYPE_NUMBER_FLAG_DECIMAL | InputType.TYPE_NUMBER_FLAG_SIGNED; break;
            case "email": in = InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS; break;
            case "url": in = InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI; break;
            case "password": in = InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD; break;
            case "tel": in = InputType.TYPE_CLASS_PHONE; break;
            default: in = InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_AUTO_CORRECT;
        }
        // setSingleLine replaces the transformation method, so it goes
        // first: after it, setInputType's password masking would be lost
        // and a password show as plain text. The field keeps its font
        // and cursor, which setInputType changes.
        Typeface face = getTypeface();
        int start = getSelectionStart(), end = getSelectionEnd();
        setSingleLine(true);
        setInputType(in);
        setTransformationMethod(t.equals("password") ? PasswordTransformationMethod.getInstance() : null);
        if (face != null) setTypeface(face);
        if (start >= 0 && end >= 0 && end <= length()) setSelection(start, end);
        if (t.equals("email")) setAutofillHints(View.AUTOFILL_HINT_USERNAME);
        else if (t.equals("password")) setAutofillHints(View.AUTOFILL_HINT_PASSWORD);
    }
}

/** A <textarea>: a multi-line text field as tall as layout makes it. */
final class TernTextArea extends EditText implements TernView {
    String key = "";
    int node;
    final Frames.Box box = new Frames.Box();
    boolean applying;
    String sent = "";

    TernTextArea(Context c) {
        super(c);
        setBackground(box);
        setSingleLine(false);
        setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_MULTI_LINE | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        setIncludeFontPadding(false);
        setGravity(Gravity.TOP | Gravity.START);
        setMinHeight(0);
        setMinimumHeight(0);
        setMinWidth(0);
        setMinimumWidth(0);
        setHorizontallyScrolling(false);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "textarea"; }
    @Override public String label() { return getHint() == null ? "" : getHint().toString(); }
    @Override public boolean checked() { return false; }
}

/** A checkbox or radio button, drawn. */
final class TernCheck extends View implements TernView {
    String key = "";
    int node;
    boolean on, radio;
    int tint = 0xff0b57d0;
    boolean dark;
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final RectF rect = new RectF();
    private final Path mark = new Path();

    TernCheck(Context c) {
        super(c);
        setClickable(true);
        setFocusable(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "check"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return on; }

    /** A finger is bigger than a checkbox: 44 points around it count. */
    boolean near(float x, float y) {
        float d = getResources().getDisplayMetrics().density;
        float padX = Math.max(0, 44 * d - getWidth()) / 2, padY = Math.max(0, 44 * d - getHeight()) / 2;
        return x >= -padX && y >= -padY && x < getWidth() + padX && y < getHeight() + padY;
    }

    @Override
    protected void onDraw(Canvas c) {
        float d = getResources().getDisplayMetrics().density;
        rect.set(d, d, getWidth() - d, getHeight() - d);
        float r = radio ? rect.width() / 2 : rect.width() * 0.22f;
        if (on) {
            paint.setStyle(Paint.Style.FILL);
            paint.setColor(tint);
            c.drawRoundRect(rect, r, r, paint);
            mark.reset();
            mark.moveTo(rect.left + rect.width() * 0.25f, rect.centerY());
            mark.lineTo(rect.left + rect.width() * 0.43f, rect.top + rect.height() * 0.7f);
            mark.lineTo(rect.left + rect.width() * 0.76f, rect.top + rect.height() * 0.3f);
            paint.setStyle(Paint.Style.STROKE);
            paint.setStrokeWidth(Math.max(1.5f * d, rect.width() * 0.12f));
            paint.setStrokeCap(Paint.Cap.ROUND);
            paint.setStrokeJoin(Paint.Join.ROUND);
            paint.setColor(0xffffffff);
            c.drawPath(mark, paint);
        } else {
            paint.setStyle(Paint.Style.FILL);
            paint.setColor(dark ? 0xff1c1b1f : 0xffffffff);
            c.drawRoundRect(rect, r, r, paint);
            paint.setStyle(Paint.Style.STROKE);
            paint.setStrokeWidth(1.5f * d);
            paint.setColor(0xff8e8e93);
            c.drawRoundRect(rect, r, r, paint);
        }
    }
}

/** <input type=checkbox switch>: a platform Switch, at its own size. */
final class TernSwitch extends Switch implements TernView {
    String key = "";
    int node;
    boolean applying;

    TernSwitch(Context c) {
        super(c);
        setText(null);
        setShowText(false);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "switch"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return isChecked(); }

    /** The switch's own size, in pixels. */
    int[] intrinsic() {
        measure(View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED));
        return new int[] {getMeasuredWidth(), getMeasuredHeight()};
    }
}

/** <input type=range>: a SeekBar whose steps are the input's. */
final class TernSlider extends SeekBar implements TernView {
    String key = "";
    int node;
    double min = 0, max = 100, step = 1;
    /** The value as last sent or set, as the app writes it. */
    String sent = "";
    boolean applying, tracking;

    TernSlider(Context c) { super(c); }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "range"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return false; }

    private int steps() {
        if (step <= 0 || max <= min) return 1000;
        return (int) Math.max(1, Math.round((max - min) / step));
    }

    /** set takes "min max step" and the value. */
    void set(String range, String value) {
        String[] n = (range == null ? "0 100 1" : range).trim().split(" ");
        if (n.length == 3) {
            try {
                min = Double.parseDouble(n[0]);
                max = Double.parseDouble(n[1]);
                step = Double.parseDouble(n[2]);
            } catch (NumberFormatException ignored) {
            }
        }
        applying = true;
        if (getMax() != steps()) setMax(steps());
        if (value != null && !value.equals(sent)) {
            sent = value;
            try {
                double v = Double.parseDouble(value);
                if (!tracking) setProgress((int) Math.round((v - min) / (max - min) * steps()));
            } catch (NumberFormatException ignored) {
            }
        }
        applying = false;
    }

    /** snapped is the value on its step, as a string, as an <input>'s value is. */
    String snapped() {
        double v = min + (max - min) * getProgress() / steps();
        if (step > 0) {
            v = min + Math.round((v - min) / step) * step;
            v = Math.min(Math.max(v, min), max);
        }
        if (v == Math.rint(v) && Math.abs(v) < 1e9) return Long.toString((long) v);
        return Double.toString(v);
    }

    int intrinsicHeight() {
        measure(View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED));
        return getMeasuredHeight();
    }
}

/** A <select>: shows the selected option's label and a chevron; a tap
 * opens a menu of the options. */
final class TernSelect extends View implements TernView {
    String key = "";
    int node;
    final Frames.Box box = new Frames.Box();
    String text = "";
    String[] labels = new String[0], values = new String[0];
    int picked = -1;
    final Paint paint = Paints.text();
    final Paint chevron = new Paint(Paint.ANTI_ALIAS_FLAG);
    /** appearance: none: no chevron (the page draws one). */
    boolean plain;
    private final Path path = new Path();

    TernSelect(Context c) {
        super(c);
        setBackground(box);
        setClickable(true);
        setFocusable(true);
        chevron.setStyle(Paint.Style.STROKE);
        chevron.setStrokeCap(Paint.Cap.ROUND);
        chevron.setStrokeJoin(Paint.Join.ROUND);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "select"; }
    @Override public String label() { return text; }
    @Override public boolean checked() { return false; }

    /** set takes the options ("label\tvalue" lines), the selected index and its label. */
    void set(String opts, int selected, String text) {
        this.text = text == null ? "" : text;
        setContentDescription(this.text);
        String[] lines = opts == null || opts.isEmpty() ? new String[0] : opts.split("\n", -1);
        labels = new String[lines.length];
        values = new String[lines.length];
        for (int i = 0; i < lines.length; i++) {
            int tab = lines[i].indexOf('\t');
            labels[i] = tab < 0 ? lines[i] : lines[i].substring(0, tab);
            values[i] = tab < 0 ? lines[i] : lines[i].substring(tab + 1);
        }
        picked = selected;
        invalidate();
    }

    @Override
    protected void onDraw(Canvas c) {
        float d = getResources().getDisplayMetrics().density;
        Paint.FontMetrics fm = paint.getFontMetrics();
        float y = (getHeight() - fm.ascent - fm.descent) / 2;
        float right = getWidth() - getPaddingRight();
        c.save();
        c.clipRect(getPaddingLeft(), 0, right, getHeight());
        c.drawText(text, getPaddingLeft(), y, paint);
        c.restore();
        if (plain) return;
        float s = Math.min(10 * d, getHeight() / 3f), cx = right + (getPaddingRight() - s) / 2 + s / 2, cy = getHeight() / 2f;
        chevron.setStrokeWidth(1.6f * d);
        path.reset();
        path.moveTo(cx - s / 2, cy - s / 6);
        path.lineTo(cx, cy - s * 2 / 3);
        path.lineTo(cx + s / 2, cy - s / 6);
        path.moveTo(cx - s / 2, cy + s / 6);
        path.lineTo(cx, cy + s * 2 / 3);
        path.lineTo(cx + s / 2, cy + s / 6);
        c.drawPath(path, chevron);
    }
}

/** <input type=date>, time or datetime-local: the value in a pill; a tap
 * opens the platform's picker. */
final class TernDate extends View implements TernView {
    String key = "";
    int node;
    String type = "date";
    String value = "";
    String min = "", max = "";
    boolean dark;
    final Paint paint = Paints.text();
    private final Paint pill = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final RectF rect = new RectF();

    TernDate(Context c) {
        super(c);
        setClickable(true);
        setFocusable(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "date"; }
    @Override public String label() { return shown(); }
    @Override public boolean checked() { return false; }

    static String pattern(String type) {
        switch (type) {
            case "time": return "HH:mm";
            case "datetime-local": return "yyyy-MM-dd'T'HH:mm";
            default: return "yyyy-MM-dd";
        }
    }

    Date parse(String v) {
        if (v == null || v.isEmpty()) return null;
        try {
            return new SimpleDateFormat(pattern(type), Locale.US).parse(v);
        } catch (ParseException e) {
            return null;
        }
    }

    String format(Date d) { return new SimpleDateFormat(pattern(type), Locale.US).format(d); }

    /** The value as the phone shows dates and times. */
    String shown() { return shown(DateFormat.MEDIUM); }

    String shown(int style) {
        Date d = parse(value);
        if (d == null) return value.isEmpty() ? "—" : value;
        switch (type) {
            case "time": return DateFormat.getTimeInstance(DateFormat.SHORT).format(d);
            case "datetime-local":
                return DateFormat.getDateTimeInstance(style, DateFormat.SHORT).format(d);
            default: return DateFormat.getDateInstance(style).format(d);
        }
    }

    @Override
    protected void onDraw(Canvas c) {
        float d = getResources().getDisplayMetrics().density;
        // The pill fits the box layout gave the input: the short form of
        // the date when the medium one doesn't.
        String s = shown();
        if (paint.measureText(s) + 24 * d > getWidth()) s = shown(DateFormat.SHORT);
        float w = Math.min(paint.measureText(s) + 24 * d, getWidth()), h = Math.min(getHeight(), 34 * d);
        float top = (getHeight() - h) / 2;
        // Right-aligned boxes keep the pill at their right edge, as iOS's
        // compact picker does at its leading one: the pill is the box's.
        rect.set(0, top, w, top + h);
        pill.setColor(dark ? 0x33ffffff : 0x14000000);
        c.drawRoundRect(rect, 8 * d, 8 * d, pill);
        Paint.FontMetrics fm = paint.getFontMetrics();
        c.drawText(s, 12 * d, getHeight() / 2f - (fm.ascent + fm.descent) / 2, paint);
    }
}

/** An <img>: loads its URL in the background, through TernImages' cache. */
final class TernImage extends ImageView implements TernView {
    String key = "";
    int node;
    String url = "";
    String alt = "";
    final Frames.Box box = new Frames.Box();

    TernImage(Context c) {
        super(c);
        setBackground(box);
        setClipToOutline(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "image"; }
    @Override public String label() { return alt; }
    @Override public boolean checked() { return false; }

    void load(String src) {
        if (src == null) src = "";
        if (src.equals(url)) return;
        url = src;
        // setImageBitmap(null) would make a drawable of no bitmap.
        Bitmap cached = TernImages.cached(src);
        if (cached != null) setImageBitmap(cached);
        else setImageDrawable(null);
        if (cached != null || src.isEmpty()) return;
        final String want = src;
        TernImages.load(getContext(), src, bmp -> {
            if (!want.equals(url)) return;
            setImageBitmap(bmp);
            if (loaded != null) loaded.accept(bmp != null);
        });
    }

    /** Called once an image loads (true) or fails (false): the element
     * gets load or error, as an <img> does. */
    java.util.function.Consumer<Boolean> loaded;

    /** fit sets how the image fills its box: CSS's object-fit. */
    void fit(String f) {
        if (f == null) f = "";
        switch (f) {
            case "contain": setScaleType(ScaleType.FIT_CENTER); break;
            case "cover": setScaleType(ScaleType.CENTER_CROP); break;
            case "none": setScaleType(ScaleType.CENTER); break;
            case "scale-down": setScaleType(ScaleType.CENTER_INSIDE); break;
            default: setScaleType(ScaleType.FIT_XY);
        }
    }
}

/** A shape of an inline <svg>: absolute M, L, C and Z commands, filled and stroked. */
final class TernShape extends View implements TernView {
    String key = "";
    int node;
    private String d = "";
    private final Path path = new Path();
    final Paint fill = new Paint(Paint.ANTI_ALIAS_FLAG);
    final Paint stroke = new Paint(Paint.ANTI_ALIAS_FLAG);

    TernShape(Context c) {
        super(c);
        fill.setStyle(Paint.Style.FILL);
        stroke.setStyle(Paint.Style.STROKE);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "shape"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return false; }

    void set(String data, int fillColor, int strokeColor, float width, String style, float density) {
        if (data == null) data = "";
        if (!data.equals(d)) {
            d = data;
            parse(data, density, path);
        }
        String[] parts = (style == null ? "" : style).split(" ", -1);
        String cap = parts.length > 0 ? parts[0] : "", join = parts.length > 1 ? parts[1] : "", rule = parts.length > 2 ? parts[2] : "";
        fill.setColor(fillColor);
        stroke.setColor(strokeColor);
        stroke.setStrokeWidth(width * density);
        stroke.setStrokeCap(cap.equals("round") ? Paint.Cap.ROUND : cap.equals("square") ? Paint.Cap.SQUARE : Paint.Cap.BUTT);
        stroke.setStrokeJoin(join.equals("round") ? Paint.Join.ROUND : join.equals("bevel") ? Paint.Join.BEVEL : Paint.Join.MITER);
        path.setFillType(rule.equals("evenodd") ? Path.FillType.EVEN_ODD : Path.FillType.WINDING);
        invalidate();
    }

    static void parse(String d, float scale, Path p) {
        p.reset();
        float[] nums = new float[6];
        int n = 0;
        char cmd = ' ';
        for (String tok : d.split(" ")) {
            if (tok.isEmpty()) continue;
            char c0 = tok.charAt(0);
            if (tok.length() == 1 && "MLCZ".indexOf(c0) >= 0) {
                flush(p, cmd, nums, n);
                n = 0;
                cmd = c0;
                continue;
            }
            try {
                if (n < 6) nums[n++] = Float.parseFloat(tok) * scale;
            } catch (NumberFormatException ignored) {
            }
        }
        flush(p, cmd, nums, n);
    }

    private static void flush(Path p, char cmd, float[] v, int n) {
        switch (cmd) {
            case 'M': if (n >= 2) p.moveTo(v[0], v[1]); break;
            case 'L': if (n >= 2) p.lineTo(v[0], v[1]); break;
            case 'C': if (n >= 6) p.cubicTo(v[0], v[1], v[2], v[3], v[4], v[5]); break;
            case 'Z': p.close(); break;
            default:
        }
    }

    @Override
    protected void onDraw(Canvas c) {
        if (fill.getColor() != 0) c.drawPath(path, fill);
        if (stroke.getColor() != 0 && stroke.getStrokeWidth() > 0) c.drawPath(path, stroke);
    }
}

/** A scroll view: TernScroll (vertical) and TernHScroll (horizontal). */
interface Scroller extends TernView {
    AbsLayout content();

    View view();
}

/** A vertical scroll view; its children are in content. */
final class TernScroll extends ScrollView implements Scroller {
    String key = "";
    int node;
    final AbsLayout content;
    final Frames.Box box = new Frames.Box();
    /** Pull to refresh. */
    final Gestures.Refresher refresher = new Gestures.Refresher(this);

    @Override
    public boolean onInterceptTouchEvent(MotionEvent ev) {
        return refresher.handle(ev) || super.onInterceptTouchEvent(ev);
    }

    @Override
    public boolean onTouchEvent(MotionEvent ev) {
        return refresher.handle(ev) || super.onTouchEvent(ev);
    }

    @Override
    protected void dispatchDraw(Canvas c) {
        super.dispatchDraw(c);
        refresher.draw(c);
    }

    TernScroll(Context c) {
        super(c);
        content = new AbsLayout(c);
        content.kind = "content";
        content.contentW = 0;
        content.contentH = 0;
        addView(content, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));
        setBackground(box);
        setClipToOutline(true);
        setFillViewport(false);
        setNestedScrollingEnabled(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "scroll"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return false; }
    @Override public AbsLayout content() { return content; }
    @Override public View view() { return this; }
}

/** The page's scroll view, with pull to refresh. */
final class PageScroll extends ScrollView {
    final Gestures.Refresher refresher = new Gestures.Refresher(this);

    PageScroll(Context c) { super(c); }

    @Override
    public boolean onInterceptTouchEvent(MotionEvent ev) {
        return refresher.handle(ev) || super.onInterceptTouchEvent(ev);
    }

    @Override
    public boolean onTouchEvent(MotionEvent ev) {
        return refresher.handle(ev) || super.onTouchEvent(ev);
    }

    @Override
    protected void dispatchDraw(Canvas c) {
        super.dispatchDraw(c);
        refresher.draw(c);
    }
}

/** A scroll view that scrolls sideways only. */
final class TernHScroll extends HorizontalScrollView implements Scroller {
    String key = "";
    int node;
    final AbsLayout content;
    final Frames.Box box = new Frames.Box();

    TernHScroll(Context c) {
        super(c);
        content = new AbsLayout(c);
        content.kind = "content";
        content.contentW = 0;
        content.contentH = 0;
        addView(content, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));
        setBackground(box);
        setClipToOutline(true);
        setFillViewport(false);
        setNestedScrollingEnabled(true);
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "scroll"; }
    @Override public String label() { return ""; }
    @Override public boolean checked() { return false; }
    @Override public AbsLayout content() { return content; }
    @Override public View view() { return this; }
}

/** Typefaces of a size, as views set them. */
final class Px {
    private Px() {}

    static void text(android.widget.TextView v, Typeface face, float px) {
        if (v.getTypeface() != face) v.setTypeface(face);
        if (v.getTextSize() != px) v.setTextSize(TypedValue.COMPLEX_UNIT_PX, px);
    }
}
