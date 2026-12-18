package land.tern.modules;

import android.content.Context;
import android.content.SharedPreferences;
import android.hardware.biometrics.BiometricPrompt;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyPermanentlyInvalidatedException;
import android.security.keystore.KeyProperties;
import android.util.Base64;

import org.json.JSONArray;
import org.json.JSONObject;

import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.security.KeyFactory;
import java.security.KeyPairGenerator;
import java.security.KeyStore;
import java.security.PrivateKey;
import java.security.PublicKey;
import java.security.SecureRandom;
import java.security.spec.MGF1ParameterSpec;
import java.security.spec.X509EncodedKeySpec;
import java.util.HashSet;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.OAEPParameterSpec;
import javax.crypto.spec.PSource;
import javax.crypto.spec.SecretKeySpec;

import land.tern.host.TernModule;

/**
 * Secure storage's Android glue (package securestorage): each value is
 * encrypted with AES-GCM under a key that lives in the Android Keystore
 * (hardware-backed where the phone has it, never exported) and kept in
 * the app's private preferences, "tern.secure", as base64 of the IV and
 * the ciphertext; the key's name is the associated data, so a value can't
 * be moved to another key. Go checks keys and values and emits the change
 * events; this stores. Keystore work runs off the main thread.
 *
 * An item set with biometrics lives in "tern.secure.bio" instead: its
 * value is encrypted with a fresh AES-GCM key, which is wrapped with the
 * public half of an RSA key pair in the Keystore whose private half needs
 * the user's authentication for every use. Setting needs no prompt;
 * getting unwraps the key in a BiometricPrompt's CryptoObject. One pair
 * takes strong biometrics and is invalidated when a fingerprint or face is
 * enrolled (the item is then gone: get returns null); the other, for
 * passcode, takes the device credential too.
 */
public final class SecureStorageModule extends TernModule {
    private static final String ALIAS = "land.tern.secure", PREFS = "tern.secure";
    private static final String BIO_PREFS = "tern.secure.bio", BIO_ALIAS = "land.tern.secure.bio",
            PASSCODE_ALIAS = "land.tern.secure.bio.passcode";
    private final ExecutorService io = Executors.newSingleThreadExecutor();

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        String key = args.optString(0, "");
        String value = args.optString(1, "");
        JSONObject opts = args.optJSONObject(method.equals("get") ? 1 : 2);
        JSONObject o = opts == null ? new JSONObject() : opts;
        io.execute(() -> {
            try {
                SharedPreferences p = activity.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
                SharedPreferences bio = activity.getSharedPreferences(BIO_PREFS, Context.MODE_PRIVATE);
                if (!swept) {
                    sweep(p);
                    sweepBio(bio);
                    swept = true;
                }
                switch (method) {
                    case "get": {
                        if (bio.contains(key)) {
                            getBio(bio, key, o, reply);
                            break;
                        }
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
                        if (o.optBoolean("biometrics", false)) {
                            boolean passcode = o.optBoolean("passcode", false);
                            String[] fail = Biometrics.check(activity, passcode);
                            if (fail != null) {
                                reply.fail(fail[0], fail[1]);
                                break;
                            }
                            // A pair a new fingerprint invalidated takes its items along.
                            if (invalidated(passcode)) dropPair(bio, passcode);
                            if (!bio.edit().putString(key, sealBio(key, value, passcode)).commit()) throw new IllegalStateException("couldn't write");
                            p.edit().remove(key).commit();
                        } else {
                            if (!p.edit().putString(key, seal(key, value)).commit()) throw new IllegalStateException("couldn't write");
                            bio.edit().remove(key).commit();
                        }
                        reply.value(null);
                        break;
                    case "remove":
                        p.edit().remove(key).commit();
                        bio.edit().remove(key).commit();
                        reply.value(null);
                        break;
                    case "keys": {
                        Set<String> all = new HashSet<>(p.getAll().keySet());
                        all.addAll(bio.getAll().keySet());
                        reply.value(new JSONArray(all));
                        break;
                    }
                    case "clear":
                        p.edit().clear().commit();
                        bio.edit().clear().commit();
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

    /** sweepBio drops items whose Keystore pair is gone (a backup restored them, or the app was reinstalled). */
    private static void sweepBio(SharedPreferences p) {
        if (p.getAll().isEmpty()) return;
        boolean bioKey, passKey;
        try {
            KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
            ks.load(null);
            bioKey = ks.containsAlias(BIO_ALIAS);
            passKey = ks.containsAlias(PASSCODE_ALIAS);
        } catch (Exception e) {
            return;
        }
        SharedPreferences.Editor e = null;
        for (java.util.Map.Entry<String, ?> en : p.getAll().entrySet()) {
            Object v = en.getValue();
            boolean ok = v instanceof String && (((String) v).startsWith("p:") ? passKey : bioKey);
            if (!ok) {
                if (e == null) e = p.edit();
                e.remove(en.getKey());
            }
        }
        if (e != null) e.commit();
    }

    /** OAEP as the Keystore does it: SHA-256, with MGF1's SHA-1. */
    private static final OAEPParameterSpec OAEP = new OAEPParameterSpec("SHA-256", "MGF1", MGF1ParameterSpec.SHA1, PSource.PSpecified.DEFAULT);
    private static final String RSA = "RSA/ECB/OAEPWithSHA-256AndMGF1Padding";

    /** publicKey returns the alias's key pair's public key, making the pair if it isn't there. */
    private static PublicKey publicKey(String alias, boolean passcode) throws Exception {
        KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
        ks.load(null);
        if (!ks.containsAlias(alias)) {
            KeyPairGenerator g = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_RSA, "AndroidKeyStore");
            g.initialize(new KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                    .setKeySize(2048)
                    .setDigests(KeyProperties.DIGEST_SHA256, KeyProperties.DIGEST_SHA1)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_RSA_OAEP)
                    .setUserAuthenticationRequired(true)
                    .setUserAuthenticationParameters(0, Biometrics.authenticators(passcode))
                    .setInvalidatedByBiometricEnrollment(!passcode)
                    .build());
            g.generateKeyPair();
        }
        // The public key, in software: encrypting needs no authentication.
        PublicKey k = ks.getCertificate(alias).getPublicKey();
        return KeyFactory.getInstance(k.getAlgorithm()).generatePublic(new X509EncodedKeySpec(k.getEncoded()));
    }

    /** sealBio is "b:" or "p:" and base64 of the wrapped key's length (2 bytes), the wrapped key, and seal's IV and ciphertext. */
    private static String sealBio(String name, String value, boolean passcode) throws Exception {
        byte[] raw = new byte[32];
        new SecureRandom().nextBytes(raw);
        Cipher rsa = Cipher.getInstance(RSA);
        rsa.init(Cipher.ENCRYPT_MODE, publicKey(passcode ? PASSCODE_ALIAS : BIO_ALIAS, passcode), OAEP);
        byte[] wrapped = rsa.doFinal(raw);
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(Cipher.ENCRYPT_MODE, new SecretKeySpec(raw, "AES"));
        c.updateAAD(name.getBytes(StandardCharsets.UTF_8));
        byte[] iv = c.getIV();
        byte[] ct = c.doFinal(value.getBytes(StandardCharsets.UTF_8));
        ByteBuffer b = ByteBuffer.allocate(2 + wrapped.length + 1 + iv.length + ct.length);
        b.putShort((short) wrapped.length).put(wrapped).put((byte) iv.length).put(iv).put(ct);
        return (passcode ? "p:" : "b:") + Base64.encodeToString(b.array(), Base64.NO_WRAP);
    }

    /** getBio prompts for the item's pair and answers with its value, or null if the pair was invalidated. */
    private void getBio(SharedPreferences bio, String key, JSONObject o, Reply reply) throws Exception {
        String sealed = bio.getString(key, "");
        boolean passcode = sealed.startsWith("p:");
        byte[] in = Base64.decode(sealed.substring(2), Base64.NO_WRAP);
        ByteBuffer b = ByteBuffer.wrap(in);
        byte[] wrapped = new byte[b.getShort()];
        b.get(wrapped);
        byte[] iv = new byte[b.get()];
        b.get(iv);
        byte[] ct = new byte[b.remaining()];
        b.get(ct);
        Cipher rsa = Cipher.getInstance(RSA);
        try {
            KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
            ks.load(null);
            PrivateKey k = (PrivateKey) ks.getKey(passcode ? PASSCODE_ALIAS : BIO_ALIAS, null);
            if (k == null) throw new KeyPermanentlyInvalidatedException();
            rsa.init(Cipher.DECRYPT_MODE, k, OAEP);
        } catch (KeyPermanentlyInvalidatedException e) {
            // A fingerprint or face was enrolled since: every item of
            // the pair is unreadable, so they go, and the pair with them.
            dropPair(bio, passcode);
            reply.value(null);
            return;
        }
        String[] fail = Biometrics.check(activity, passcode);
        if (fail != null) {
            reply.fail(fail[0], fail[1]);
            return;
        }
        Biometrics.prompt(activity, o, passcode, new BiometricPrompt.CryptoObject(rsa), new Biometrics.Result() {
            @Override
            public void success(BiometricPrompt.AuthenticationResult r) {
                io.execute(() -> {
                    try {
                        byte[] raw = r.getCryptoObject().getCipher().doFinal(wrapped);
                        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
                        c.init(Cipher.DECRYPT_MODE, new SecretKeySpec(raw, "AES"), new GCMParameterSpec(128, iv));
                        c.updateAAD(key.getBytes(StandardCharsets.UTF_8));
                        reply.value(new String(c.doFinal(ct), StandardCharsets.UTF_8));
                    } catch (Exception e) {
                        reply.fail("OperationError", e.toString());
                    }
                });
            }

            @Override
            public void error(String name, String message) {
                reply.fail(name, message);
            }
        });
    }

    /** invalidated reports whether the pair is there but a newly enrolled fingerprint or face invalidated it. */
    private static boolean invalidated(boolean passcode) {
        try {
            KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
            ks.load(null);
            String alias = passcode ? PASSCODE_ALIAS : BIO_ALIAS;
            if (!ks.containsAlias(alias)) return false;
            Cipher.getInstance(RSA).init(Cipher.DECRYPT_MODE, (PrivateKey) ks.getKey(alias, null), OAEP);
            return false;
        } catch (KeyPermanentlyInvalidatedException e) {
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    /** dropPair removes the items of one key pair, and the pair. */
    private static void dropPair(SharedPreferences bio, boolean passcode) {
        String prefix = passcode ? "p:" : "b:";
        SharedPreferences.Editor e = bio.edit();
        for (java.util.Map.Entry<String, ?> en : bio.getAll().entrySet()) {
            if (en.getValue() instanceof String && ((String) en.getValue()).startsWith(prefix)) e.remove(en.getKey());
        }
        e.commit();
        try {
            KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
            ks.load(null);
            ks.deleteEntry(passcode ? PASSCODE_ALIAS : BIO_ALIAS);
        } catch (Exception ignored) {
        }
    }

    @Override
    public void stop() {
        io.shutdown();
    }
}
