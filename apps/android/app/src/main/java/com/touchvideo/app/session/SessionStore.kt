package com.touchvideo.app.session

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.byteArrayPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import java.security.KeyStore
import javax.crypto.AEADBadTagException
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

internal interface SessionStore {
    suspend fun read(): String?
    suspend fun save(token: String)
    suspend fun clear()
}

private val Context.sessions by preferencesDataStore(
    name = "session",
    corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
)

internal class DeviceSessionStore(context: Context) : SessionStore {
    private val store = context.applicationContext.sessions
    private val tokenKey = byteArrayPreferencesKey("token")
    private val alias = "touchvideo.session.v1"

    private fun key(): SecretKey {
        val keystore = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (keystore.getKey(alias, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        generator.init(
            KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .build(),
        )
        return generator.generateKey()
    }

    override suspend fun save(token: String) {
        val sealed = withContext(Dispatchers.IO) {
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.ENCRYPT_MODE, key())
            check(cipher.iv.size == IV_SIZE)
            cipher.iv + cipher.doFinal(token.toByteArray())
        }
        store.edit { it[tokenKey] = sealed }
    }

    override suspend fun read(): String? = withContext(Dispatchers.IO) {
        val sealed = store.data.first()[tokenKey] ?: return@withContext null
        if (sealed.size <= IV_SIZE + 16) {
            clear()
            return@withContext null
        }
        try {
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, sealed, 0, IV_SIZE))
            cipher.doFinal(sealed, IV_SIZE, sealed.size - IV_SIZE).decodeToString()
        } catch (_: AEADBadTagException) {
            // Restored data from another device cannot be opened with this device's key.
            clear()
            null
        }
    }

    override suspend fun clear() {
        store.edit { it.remove(tokenKey) }
    }

    private companion object {
        const val IV_SIZE = 12
    }
}
