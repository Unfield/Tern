package land.tern.host;

import android.graphics.Canvas;
import android.graphics.ColorFilter;
import android.graphics.Matrix;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.PixelFormat;
import android.graphics.RectF;
import android.graphics.drawable.Drawable;

import java.util.HashMap;
import java.util.Map;

/**
 * Icons maps the SF Symbol names apps give tabs and bar items
 * (tern.json's mobile.tabs, data-native-icon) to Material icons, drawn
 * from their 24 by 24 path data (Material Design Icons, Apache License
 * 2.0). A name without a Material icon has none: its tab or bar item shows
 * its title. docs/native/platforms.md lists the names.
 */
public final class Icons {
    private Icons() {}

    private static final String CHEVRON = "M10 6 8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z";
    private static final String SWAP_VERT = "M16 17.01V10h-2v7.01h-3L15 21l4-3.99h-3zM9 3 5 6.99h3V14h2V6.99h3L9 3z";
    private static final String ARROW_UP = "M4 12l1.41 1.41L11 7.83V20h2V7.83l5.58 5.59L20 12l-8-8-8 8z";
    private static final String ARROW_DOWN = "M20 12l-1.41-1.41L13 16.17V4h-2v12.17l-5.58-5.59L4 12l8 8 8-8z";
    private static final String HOME = "M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z";
    private static final String SEARCH = "M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z";
    private static final String ACCOUNT = "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 3c1.66 0 3 1.34 3 3s-1.34 3-3 3-3-1.34-3-3 1.34-3 3-3zm0 14.2c-2.5 0-4.71-1.28-6-3.22.03-1.99 4-3.08 6-3.08 1.99 0 5.97 1.09 6 3.08-1.29 1.94-3.5 3.22-6 3.22z";
    private static final String MORE = "M12 8c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm0 2c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm0 6c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2z";
    private static final String LIST = "M3 13h2v-2H3v2zm0 4h2v-2H3v2zm0-8h2V7H3v2zm4 4h14v-2H7v2zm0 4h14v-2H7v2zM7 7v2h14V7H7z";
    private static final String CHECK_CIRCLE = "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z";
    private static final String EDIT = "M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04c.39-.39.39-1.02 0-1.41l-2.34-2.34c-.39-.39-1.02-.39-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z";
    private static final String ADD = "M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z";
    private static final String BOOKS = "M4 6H2v14c0 1.1.9 2 2 2h14v-2H4V6zm16-4H8c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zm-1 9H9V9h10v2zm-4 4H9v-2h6v2zm4-8H9V5h10v2z";
    private static final String CHECK = "M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z";
    private static final String UNDO = "M12.5 8c-2.65 0-5.05.99-6.9 2.6L2 7v9h9l-3.62-3.62c1.39-1.16 3.16-1.88 5.12-1.88 3.54 0 6.55 2.31 7.6 5.5l2.37-.78C21.08 11.03 17.15 8 12.5 8z";
    private static final String TO_TOP = "M8 11h3v10h2V11h3l-4-4-4 4zM4 3v2h16V3H4z";
    private static final String CIRCLE = "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8z";
    private static final String SHARE = "M18 16.08c-.76 0-1.44.3-1.96.77L8.91 12.7c.05-.23.09-.46.09-.7s-.04-.47-.09-.7l7.05-4.11c.54.5 1.25.81 2.04.81 1.66 0 3-1.34 3-3s-1.34-3-3-3-3 1.34-3 3c0 .24.04.47.09.7L8.04 9.81C7.5 9.31 6.79 9 6 9c-1.66 0-3 1.34-3 3s1.34 3 3 3c.79 0 1.5-.31 2.04-.81l7.12 4.16c-.05.21-.08.43-.08.65 0 1.61 1.31 2.92 2.92 2.92 1.61 0 2.92-1.31 2.92-2.92s-1.31-2.92-2.92-2.92z";
    private static final String ARCHIVE = "M20.54 5.23l-1.39-1.68C18.88 3.21 18.47 3 18 3H6c-.47 0-.88.21-1.16.55L3.46 5.23C3.17 5.57 3 6.02 3 6.5V19c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2V6.5c0-.48-.17-.93-.46-1.27zM12 17.5L6.5 12H10v-2h4v2h3.5L12 17.5zM5.12 5l.81-1h12l.94 1H5.12z";
    private static final String DELETE = "M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z";
    private static final String STAR = "M12 17.27L18.18 21l-1.64-7.03L22 9.24l-7.19-.61L12 2 9.19 8.63 2 9.24l5.46 4.73L5.82 21z";
    private static final String HEART = "M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z";
    private static final String BELL = "M12 22c1.1 0 2-.9 2-2h-4c0 1.1.89 2 2 2zm6-6v-5c0-3.07-1.64-5.64-4.5-6.32V4c0-.83-.67-1.5-1.5-1.5s-1.5.67-1.5 1.5v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z";
    private static final String CALENDAR = "M20 3h-1V1h-2v2H7V1H5v2H4c-1.1 0-2 .9-2 2v16c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm0 18H4V8h16v13z";
    private static final String DOC = "M14 2H6c-1.1 0-1.99.9-1.99 2L4 20c0 1.1.89 2 1.99 2H18c1.1 0 2-.9 2-2V8l-6-6zm2 16H8v-2h8v2zm0-4H8v-2h8v2zm-3-5V3.5L18.5 9H13z";
    private static final String GRID = "M4 8h4V4H4v4zm6 12h4v-4h-4v4zm-6 0h4v-4H4v4zm0-6h4v-4H4v4zm6 0h4v-4h-4v4zm6-10v4h4V4h-4zm-6 4h4V4h-4v4zm6 6h4v-4h-4v4zm0 6h4v-4h-4v4z";
    private static final String LOGOUT = "M17 7l-1.41 1.41L18.17 11H8v2h10.17l-2.58 2.58L17 17l5-5zM4 5h8V3H4c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h8v-2H4V5z";
    private static final String LAYERS = "M11.99 18.54l-7.37-5.73L3 14.07l9 7 9-7-1.63-1.27-7.38 5.74zM12 16l7.36-5.73L21 9l-9-7-9 7 1.63 1.27L12 16z";
    private static final String TUNE = "M3 17v2h6v-2H3zM3 5v2h10V5H3zm10 16v-2h8v-2h-8v-2h-2v6h2zM7 9v2H3v2h4v2h2V9H7zm14 4v-2H11v2h10zm-6-4h2V7h4V5h-4V3h-2v6z";
    private static final String SETTINGS = "M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z";
    private static final String LOCK = "M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zm-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2zm3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z";
    private static final String BACK = "M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z";
    private static final String PHONE = "M20.01 15.38c-1.23 0-2.42-.2-3.53-.56-.35-.12-.74-.03-1.01.24l-1.57 1.97c-2.83-1.35-5.48-3.9-6.89-6.83l1.95-1.66c.27-.28.35-.67.24-1.02-.37-1.11-.56-2.3-.56-3.53 0-.54-.45-.99-.99-.99H4.19C3.65 3 3 3.24 3 3.99 3 13.28 10.73 21 20.01 21c.71 0 .99-.63.99-1.18v-3.45c0-.54-.45-.99-.99-.99z";
    private static final String VIDEO = "M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z";
    private static final String INFO = "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-6h2v6zm0-8h-2V7h2v2z";
    private static final String PIN = "M16 9V4h1c.55 0 1-.45 1-1s-.45-1-1-1H7c-.55 0-1 .45-1 1s.45 1 1 1h1v5c0 1.66-1.34 3-3 3v2h5.97v7l1 1 1-1v-7H19v-2c-1.66 0-3-1.34-3-3z";
    private static final String PHOTO = "M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z";
    private static final String CAMERA = "M12 15.2c1.77 0 3.2-1.43 3.2-3.2S13.77 8.8 12 8.8 8.8 10.23 8.8 12s1.43 3.2 3.2 3.2zM9 2L7.17 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2h-3.17L15 2H9zm3 15c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5z";
    private static final String FOLDER = "M10 4H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z";
    private static final String CLOSE = "M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z";

    private static final String REPLY = "M10 9V5l-7 7 7 7v-4.1c5 0 8.5 1.6 11 5.1-1-5-4-10-11-11z";
    private static final String COPY = "M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z";
    private static final String DOWNLOAD = "M19 9h-4V3H9v6H5l7 7 7-7zM5 18v2h14v-2H5z";
    private static final String MOOD = "M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm3.5-9c.83 0 1.5-.67 1.5-1.5S16.33 8 15.5 8 14 8.67 14 9.5s.67 1.5 1.5 1.5zm-7 0c.83 0 1.5-.67 1.5-1.5S9.33 8 8.5 8 7 8.67 7 9.5 7.67 11 8.5 11zm3.5 6.5c2.33 0 4.31-1.46 5.11-3.5H6.89c.8 2.04 2.78 3.5 5.11 3.5z";
    private static final String UNPIN = "M16 9V4h1c.55 0 1-.45 1-1s-.45-1-1-1H7c-.55 0-1 .45-1 1s.45 1 1 1h1v5c0 1.66-1.34 3-3 3v2h5.97v7l1 1 1-1v-7H19v-2c-1.66 0-3-1.34-3-3zM2.81 2.81L1.39 4.22l18.38 18.38 1.41-1.41z";

    /** SF Symbol names and the Material icon each shows. */
    static final Map<String, String> SYMBOLS = new HashMap<>();

    static {
        put(HOME, "house", "house.fill");
        put(SEARCH, "magnifyingglass");
        put(ACCOUNT, "person.crop.circle", "person.crop.circle.fill", "person.circle", "person.circle.fill", "person", "person.fill");
        put(MORE, "ellipsis.circle", "ellipsis.circle.fill", "ellipsis");
        put(LIST, "list.bullet", "list.dash", "checklist");
        put(CHECK_CIRCLE, "checkmark.circle", "checkmark.circle.fill");
        put(EDIT, "square.and.pencil", "pencil");
        put(ADD, "plus", "plus.circle", "plus.circle.fill");
        put(BOOKS, "books.vertical", "books.vertical.fill", "book", "book.fill");
        put(DELETE, "trash", "trash.fill");
        put(CHECK, "checkmark");
        put(UNDO, "arrow.uturn.backward", "arrow.uturn.left", "arrow.counterclockwise");
        put(TO_TOP, "arrow.up.to.line");
        put(CIRCLE, "circle");
        put(SHARE, "square.and.arrow.up");
        put(ARCHIVE, "archivebox", "archivebox.fill", "tray.and.arrow.down");
        put(STAR, "star", "star.fill");
        put(HEART, "heart", "heart.fill");
        put(BELL, "bell", "bell.fill");
        put(CALENDAR, "calendar");
        put(DOC, "doc.text", "doc.text.fill", "doc");
        put(GRID, "square.grid.2x2", "square.grid.2x2.fill");
        put(LOGOUT, "rectangle.portrait.and.arrow.right", "arrow.right.square");
        put(TUNE, "slider.horizontal.3");
        put(LAYERS, "rectangle.stack", "square.stack");
        put(SETTINGS, "gear", "gearshape", "gearshape.fill");
        put(BACK, "chevron.left", "arrow.left");
        put(PIN, "pin", "pin.fill");
        put(PHOTO, "photo", "photo.fill", "photo.on.rectangle", "photo.on.rectangle.angled");
        put(CAMERA, "camera", "camera.fill");
        put(FOLDER, "folder", "folder.fill");
        put(LOCK, "lock", "lock.fill", "lock.shield", "lock.shield.fill");
        put(CLOSE, "xmark");
        put(PHONE, "phone", "phone.fill");
        put(VIDEO, "video", "video.fill");
        put(INFO, "info.circle", "info.circle.fill");
        put(REPLY, "arrowshape.turn.up.left", "arrowshape.turn.up.left.fill", "arrowshape.left");
        put(COPY, "doc.on.doc", "doc.on.doc.fill", "doc.on.clipboard");
        put(DOWNLOAD, "square.and.arrow.down", "arrow.down.to.line", "arrow.down.circle");
        put(MOOD, "face.smiling", "face.smiling.fill");
        put(UNPIN, "pin.slash", "pin.slash.fill");
        put(CHEVRON, "chevron.right", "chevron.forward");
        put(SWAP_VERT, "arrow.up.arrow.down", "arrow.up.and.down");
        put(ARROW_UP, "arrow.up");
        put(ARROW_DOWN, "arrow.down");
        put(Reorder.HANDLE, "line.3.horizontal", "line.horizontal.3");
    }

    private static void put(String path, String... names) {
        for (String n : names) SYMBOLS.put(n, path);
    }

    /** icon returns a drawable for an SF Symbol's name, size points wide, or null. */
    public static Drawable icon(String name, float sizePx, int color) {
        if (name == null || name.isEmpty()) return null;
        String d = SYMBOLS.get(name);
        if (d == null) return null;
        return new Glyph(d, sizePx, color);
    }

    /** back is the back arrow. */
    static Drawable back(float sizePx, int color) { return new Glyph(BACK, sizePx, color); }

    /** close is the close (X) of a presented stack's first screen. */
    static Drawable close(float sizePx, int color) { return new Glyph(CLOSE, sizePx, color); }

    /** A 24 by 24 icon, filled. */
    static final class Glyph extends Drawable {
        private final Path path;
        private final Path drawn = new Path();
        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final int size;
        private final Matrix m = new Matrix();

        Glyph(String d, float sizePx, int color) {
            path = SvgPath.parse(d);
            size = Math.round(sizePx);
            paint.setColor(color);
        }

        void setColor(int c) {
            paint.setColor(c);
            invalidateSelf();
        }

        @Override public int getIntrinsicWidth() { return size; }
        @Override public int getIntrinsicHeight() { return size; }

        @Override
        public void draw(Canvas c) {
            android.graphics.Rect b = getBounds();
            float s = Math.min(b.width(), b.height()) / 24f;
            m.reset();
            m.setScale(s, s);
            m.postTranslate(b.left + (b.width() - 24 * s) / 2, b.top + (b.height() - 24 * s) / 2);
            path.transform(m, drawn);
            c.drawPath(drawn, paint);
        }

        @Override public void setAlpha(int a) { paint.setAlpha(a); }
        @Override public void setColorFilter(ColorFilter cf) { paint.setColorFilter(cf); }
        @Override public int getOpacity() { return PixelFormat.TRANSLUCENT; }

        @Override
        public void setTint(int tint) { setColor(tint); }
    }

    /** SvgPath parses SVG path data: every command, relative and absolute. */
    static final class SvgPath {
        private final String s;
        private int i;

        private SvgPath(String s) { this.s = s; }

        static Path parse(String d) {
            Path p = new Path();
            new SvgPath(d).run(p);
            return p;
        }

        private void space() {
            while (i < s.length() && (s.charAt(i) == ' ' || s.charAt(i) == ',' || s.charAt(i) == '\n' || s.charAt(i) == '\t')) i++;
        }

        private boolean number() {
            space();
            if (i >= s.length()) return false;
            char c = s.charAt(i);
            return c == '-' || c == '+' || c == '.' || (c >= '0' && c <= '9');
        }

        private float num() {
            space();
            int start = i;
            if (i < s.length() && (s.charAt(i) == '-' || s.charAt(i) == '+')) i++;
            boolean dot = false, exp = false;
            while (i < s.length()) {
                char c = s.charAt(i);
                if (c >= '0' && c <= '9') {
                    i++;
                } else if (c == '.' && !dot && !exp) {
                    dot = true;
                    i++;
                } else if ((c == 'e' || c == 'E') && !exp) {
                    exp = true;
                    i++;
                    if (i < s.length() && (s.charAt(i) == '-' || s.charAt(i) == '+')) i++;
                } else {
                    break;
                }
            }
            return start == i ? 0 : Float.parseFloat(s.substring(start, i));
        }

        private float flag() {
            space();
            if (i < s.length() && (s.charAt(i) == '0' || s.charAt(i) == '1')) return s.charAt(i++) - '0';
            return num();
        }

        private void run(Path p) {
            float x = 0, y = 0, sx = 0, sy = 0, cx = 0, cy = 0;
            char prev = ' ';
            char cmd = ' ';
            while (true) {
                space();
                if (i >= s.length()) break;
                char c = s.charAt(i);
                if (Character.isLetter(c) && c != 'e' && c != 'E') {
                    cmd = c;
                    i++;
                } else if (cmd == ' ') {
                    break;
                }
                boolean rel = Character.isLowerCase(cmd);
                float ox = rel ? x : 0, oy = rel ? y : 0;
                switch (Character.toUpperCase(cmd)) {
                    case 'M':
                        x = ox + num();
                        y = oy + num();
                        p.moveTo(x, y);
                        sx = x;
                        sy = y;
                        cmd = rel ? 'l' : 'L';
                        break;
                    case 'L':
                        x = ox + num();
                        y = oy + num();
                        p.lineTo(x, y);
                        break;
                    case 'H':
                        x = ox + num();
                        p.lineTo(x, y);
                        break;
                    case 'V':
                        y = oy + num();
                        p.lineTo(x, y);
                        break;
                    case 'C': {
                        float x1 = ox + num(), y1 = oy + num(), x2 = ox + num(), y2 = oy + num();
                        x = ox + num();
                        y = oy + num();
                        p.cubicTo(x1, y1, x2, y2, x, y);
                        cx = x2;
                        cy = y2;
                        break;
                    }
                    case 'S': {
                        float x1 = x, y1 = y;
                        char pu = Character.toUpperCase(prev);
                        if (pu == 'C' || pu == 'S') {
                            x1 = 2 * x - cx;
                            y1 = 2 * y - cy;
                        }
                        float x2 = ox + num(), y2 = oy + num();
                        x = ox + num();
                        y = oy + num();
                        p.cubicTo(x1, y1, x2, y2, x, y);
                        cx = x2;
                        cy = y2;
                        break;
                    }
                    case 'Q': {
                        float x1 = ox + num(), y1 = oy + num();
                        x = ox + num();
                        y = oy + num();
                        p.quadTo(x1, y1, x, y);
                        cx = x1;
                        cy = y1;
                        break;
                    }
                    case 'T': {
                        float x1 = x, y1 = y;
                        char pu = Character.toUpperCase(prev);
                        if (pu == 'Q' || pu == 'T') {
                            x1 = 2 * x - cx;
                            y1 = 2 * y - cy;
                        }
                        x = ox + num();
                        y = oy + num();
                        p.quadTo(x1, y1, x, y);
                        cx = x1;
                        cy = y1;
                        break;
                    }
                    case 'A': {
                        float rx = num(), ry = num(), rot = num(), large = flag(), sweep = flag();
                        float nx = ox + num(), ny = oy + num();
                        arc(p, x, y, rx, ry, rot, large != 0, sweep != 0, nx, ny);
                        x = nx;
                        y = ny;
                        break;
                    }
                    case 'Z':
                        p.close();
                        x = sx;
                        y = sy;
                        break;
                    default:
                        return;
                }
                prev = cmd;
                // Numbers that follow repeat the command; Z takes none.
                if (Character.toUpperCase(cmd) == 'Z') cmd = ' ';
            }
        }

        /** arc adds an SVG elliptical arc, through its center parameters. */
        private static void arc(Path p, float x0, float y0, float rx, float ry, float rotDeg, boolean large, boolean sweep, float x, float y) {
            if (rx == 0 || ry == 0) {
                p.lineTo(x, y);
                return;
            }
            rx = Math.abs(rx);
            ry = Math.abs(ry);
            double phi = Math.toRadians(rotDeg), cos = Math.cos(phi), sin = Math.sin(phi);
            double dx = (x0 - x) / 2, dy = (y0 - y) / 2;
            double x1 = cos * dx + sin * dy, y1 = -sin * dx + cos * dy;
            double l = x1 * x1 / (rx * rx) + y1 * y1 / (ry * ry);
            if (l > 1) {
                rx *= Math.sqrt(l);
                ry *= Math.sqrt(l);
            }
            double num = rx * rx * ry * ry - rx * rx * y1 * y1 - ry * ry * x1 * x1;
            double den = rx * rx * y1 * y1 + ry * ry * x1 * x1;
            double co = Math.sqrt(Math.max(0, num / den)) * (large == sweep ? -1 : 1);
            double cx1 = co * rx * y1 / ry, cy1 = -co * ry * x1 / rx;
            double cx = cos * cx1 - sin * cy1 + (x0 + x) / 2, cy = sin * cx1 + cos * cy1 + (y0 + y) / 2;
            double a1 = Math.atan2((y1 - cy1) / ry, (x1 - cx1) / rx);
            double a2 = Math.atan2((-y1 - cy1) / ry, (-x1 - cx1) / rx);
            double da = a2 - a1;
            if (sweep && da < 0) da += 2 * Math.PI;
            if (!sweep && da > 0) da -= 2 * Math.PI;
            if (rotDeg == 0) {
                p.arcTo(new RectF((float) (cx - rx), (float) (cy - ry), (float) (cx + rx), (float) (cy + ry)),
                        (float) Math.toDegrees(a1), (float) Math.toDegrees(da), false);
                return;
            }
            Path arc = new Path();
            arc.arcTo(new RectF((float) -rx, (float) -ry, (float) rx, (float) ry), (float) Math.toDegrees(a1), (float) Math.toDegrees(da), true);
            Matrix m = new Matrix();
            m.setRotate(rotDeg);
            m.postTranslate((float) cx, (float) cy);
            arc.transform(m);
            p.addPath(arc);
            p.lineTo(x, y);
        }
    }
}
