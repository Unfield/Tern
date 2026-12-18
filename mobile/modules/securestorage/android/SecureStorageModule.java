package land.tern.modules;

import android.content.Context;
import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;

import org.json.JSONArray;

import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

import land.tern.host.TernModule;

/**
 * Secure storage's Android glue (package securestorage): each value is
 * encrypted with AES-GCM under a key that lives in the Android Keystore
 * (hardware-backed where the phone has it, never exported) and kept in
 * the app's private preferences, "tern.secure", as base64 of the IV and
 * the ciphertext; the key's name is the associated data, so a value can't
 * be moved to another key. Go checks keys and values and emits the change
 * events; this stores. Keystore work runs off the main thread.
 */
public final class SecureStorageModule extends TernModule {
    private static final String ALIAS = "land.tern.secure", PREFS = "tern.secure";
    private final ExecutorService io = Executors.newSingleThreadExecutor();

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        String key = args.optString(0, "");
        String value = args.optString(1, "");
        io.execute(() -> {
            try {
                SharedPreferences p = activity.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
                if (!swept) {
                    sweep(p);
                    swept = true;
                }
                switch (method) {
                    case "get": {
                        String sealed = p.getString(key, null);
                        String plain = null;
                        if (sealed != null) {
                            try {
                                plain = open(key, sealed);
                            } catch (Exception e) {
                                // Restored from a backup to another phone, or the
                                // key was lost: the Keystore key isn't there, so
                                // the value is gone.
                                p.edit().remove(key).commit();
                            }
                        }
                        reply.value(plain);
                        break;
                    }
                    case "set":
                        if (!p.edit().putString(key, seal(key, value)).commit()) throw new IllegalStateException("couldn't write");
                        reply.value(null);
                        break;
                    case "remove":
                        p.edit().remove(key).commit();
                        reply.value(null);
                        break;
                    case "keys":
                        reply.value(new JSONArray(p.getAll().keySet()));
                        break;
                    case "clear":
                        p.edit().clear().commit();
                        reply.value(null);
                        break;
                    default:
                        reply.fail("NotSupportedError", name + "." + method + " is not supported");
                }
            } catch (Exception e) {
                reply.fail("OperationError", e.toString());
            }
        });
    }

    /** Whether this process dropped the values it can't open. */
    private static boolean swept;

    /** sweep removes values the Keystore key can't open: ones a backup
     * restored (Android backs up the preferences, but a Keystore key
     * never leaves the phone it was made on, and an uninstall deletes
     * it), so that keys() lists only values get can read. */
    private static void sweep(SharedPreferences p) {
        SharedPreferences.Editor e = null;
        for (java.util.Map.Entry<String, ?> en : p.getAll().entrySet()) {
            boolean ok = en.getValue() instanceof String;
            if (ok) {
                try {
                    open(en.getKey(), (String) en.getValue());
                } catch (Exception x) {
                    ok = false;
                }
            }
            if (!ok) {
                if (e == null) e = p.edit();
                e.remove(en.getKey());
            }
        }
        if (e != null) e.commit();
    }

    private static SecretKey key() throws Exception {
        KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
        ks.load(null);
        if (ks.containsAlias(ALIAS)) return ((KeyStore.SecretKeyEntry) ks.getEntry(ALIAS, null)).getSecretKey();
        KeyGenerator g = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore");
        g.init(new KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .build());
        return g.generateKey();
    }

    private static String seal(String name, String value) throws Exception {
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(Cipher.ENCRYPT_MODE, key());
        c.updateAAD(name.getBytes(StandardCharsets.UTF_8));
        byte[] iv = c.getIV();
        byte[] ct = c.doFinal(value.getBytes(StandardCharsets.UTF_8));
        byte[] out = new byte[1 + iv.length + ct.length];
        out[0] = (byte) iv.length;
        System.arraycopy(iv, 0, out, 1, iv.length);
        System.arraycopy(ct, 0, out, 1 + iv.length, ct.length);
        return Base64.encodeToString(out, Base64.NO_WRAP);
    }

    private static String open(String name, String sealed) throws Exception {
        byte[] in = Base64.decode(sealed, Base64.NO_WRAP);
        int n = in[0];
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(Cipher.DECRYPT_MODE, key(), new GCMParameterSpec(128, in, 1, n));
        c.updateAAD(name.getBytes(StandardCharsets.UTF_8));
        byte[] pt = c.doFinal(in, 1 + n, in.length - 1 - n);
        return new String(pt, StandardCharsets.UTF_8);
    }

    @Override
    public void stop() {
        io.shutdown();
    }
}
