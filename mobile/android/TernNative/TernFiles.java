package land.tern.host;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;
import android.webkit.MimeTypeMap;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;

/**
 * The files navigator.share hands to other apps, read only: Go writes
 * them under the cache directory's tern-share (mobile/device.go), and
 * this provider serves that directory and nothing else, to the app the
 * share sheet's intent grants it to. AndroidX's FileProvider does the
 * same; the host has no AndroidX. The manifest declares it, not
 * exported, with grantUriPermissions, at {@code <application id>.tern.files}.
 */
public final class TernFiles extends ContentProvider {
    /** The authority: the application ID and ".tern.files". */
    static String authority(Context c) { return c.getPackageName() + ".tern.files"; }

    /** The shared files' directory. */
    static File root(Context c) { return new File(c.getCacheDir(), "tern-share"); }

    /** A content URI for a file Go wrote under root, or null. */
    static Uri uri(Context c, String path) {
        try {
            String root = root(c).getCanonicalPath() + File.separator;
            String p = new File(path).getCanonicalPath();
            if (!p.startsWith(root)) return null;
            Uri.Builder b = new Uri.Builder().scheme("content").authority(authority(c));
            for (String seg : p.substring(root.length()).split("/")) b.appendPath(seg);
            return b.build();
        } catch (IOException e) {
            return null;
        }
    }

    private File file(Uri uri) throws FileNotFoundException {
        Context c = getContext();
        if (c == null) throw new FileNotFoundException(uri.toString());
        try {
            File root = root(c);
            File f = root;
            for (String seg : uri.getPathSegments()) f = new File(f, seg);
            String p = f.getCanonicalPath();
            if (!p.startsWith(root.getCanonicalPath() + File.separator) || !f.isFile()) throw new FileNotFoundException(uri.toString());
            return f;
        } catch (IOException e) {
            throw new FileNotFoundException(uri.toString());
        }
    }

    @Override public boolean onCreate() { return true; }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
        if (!"r".equals(mode)) throw new SecurityException("read only");
        return ParcelFileDescriptor.open(file(uri), ParcelFileDescriptor.MODE_READ_ONLY);
    }

    @Override
    public Cursor query(Uri uri, String[] projection, String selection, String[] args, String sort) {
        File f;
        try {
            f = file(uri);
        } catch (FileNotFoundException e) {
            return null;
        }
        if (projection == null) projection = new String[] {OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE};
        MatrixCursor c = new MatrixCursor(projection, 1);
        Object[] row = new Object[projection.length];
        for (int i = 0; i < projection.length; i++) {
            if (OpenableColumns.DISPLAY_NAME.equals(projection[i])) row[i] = f.getName();
            else if (OpenableColumns.SIZE.equals(projection[i])) row[i] = f.length();
        }
        c.addRow(row);
        return c;
    }

    @Override
    public String getType(Uri uri) { return type(uri.getLastPathSegment()); }

    /** The MIME type of a file name, from its extension. */
    static String type(String name) {
        if (name != null) {
            int dot = name.lastIndexOf('.');
            if (dot >= 0) {
                String t = MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substring(dot + 1).toLowerCase(java.util.Locale.ROOT));
                if (t != null) return t;
            }
        }
        return "application/octet-stream";
    }

    @Override public Uri insert(Uri uri, ContentValues values) { throw new UnsupportedOperationException("read only"); }
    @Override public int delete(Uri uri, String selection, String[] args) { throw new UnsupportedOperationException("read only"); }
    @Override public int update(Uri uri, ContentValues values, String selection, String[] args) { throw new UnsupportedOperationException("read only"); }
}
