package com.sheepmanager.offline;

import android.content.Context;
import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.security.SecureRandom;
import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

/** Generates and persists the local JWT signing secret inside the Android sandbox. */
final class OfflineSecret {

    private static final String PREFS = "offline_secret";
    private static final String KEY_ALIAS = "sheep_manager_token_secret";
    private static final String VALUE_KEY = "token_secret";
    private static final String IV_KEY = "token_secret_iv";

    private OfflineSecret() {}

    static synchronized String getOrCreate(Context context) {
        SharedPreferences prefs = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
        String encoded = prefs.getString(VALUE_KEY, null);
        String iv = prefs.getString(IV_KEY, null);
        if (encoded != null) {
            if (iv == null) return encoded;
            try {
                return decrypt(encoded, iv);
            } catch (Exception ignored) {
                // Keystore key was invalidated; generate a fresh local secret.
            }
        }

        String secret = generateSecret();
        try {
            SecretKey key = getOrCreateKey();
            Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
            cipher.init(Cipher.ENCRYPT_MODE, key);
            byte[] ciphertext = cipher.doFinal(secret.getBytes(StandardCharsets.UTF_8));
            prefs
                .edit()
                .putString(VALUE_KEY, Base64.encodeToString(ciphertext, Base64.NO_WRAP))
                .putString(IV_KEY, Base64.encodeToString(cipher.getIV(), Base64.NO_WRAP))
                .apply();
        } catch (Exception e) {
            // App-private preferences remain inside the sandbox if Keystore is unavailable.
            prefs.edit().putString(VALUE_KEY, secret).remove(IV_KEY).apply();
        }
        return secret;
    }

    private static String generateSecret() {
        byte[] bytes = new byte[48];
        new SecureRandom().nextBytes(bytes);
        return Base64.encodeToString(bytes, Base64.NO_WRAP | Base64.URL_SAFE);
    }

    private static SecretKey getOrCreateKey() throws Exception {
        KeyStore keyStore = KeyStore.getInstance("AndroidKeyStore");
        keyStore.load(null);
        if (!keyStore.containsAlias(KEY_ALIAS)) {
            KeyGenerator generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore");
            generator.init(
                new KeyGenParameterSpec.Builder(KEY_ALIAS, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                    .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                    .setRandomizedEncryptionRequired(true)
                    .build()
            );
            generator.generateKey();
        }
        return (SecretKey) keyStore.getKey(KEY_ALIAS, null);
    }

    private static String decrypt(String encoded, String ivEncoded) throws Exception {
        byte[] ciphertext = Base64.decode(encoded, Base64.NO_WRAP);
        byte[] iv = Base64.decode(ivEncoded, Base64.NO_WRAP);
        Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
        cipher.init(Cipher.DECRYPT_MODE, getOrCreateKey(), new GCMParameterSpec(128, iv));
        return new String(cipher.doFinal(ciphertext), StandardCharsets.UTF_8);
    }
}
