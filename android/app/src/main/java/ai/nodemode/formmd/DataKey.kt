package ai.nodemode.formmd

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.io.File
import java.security.GeneralSecurityException
import java.security.KeyStore
import java.security.SecureRandom
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

object DataKey {
    private const val STORE = "AndroidKeyStore"
    private const val ALIAS = "formmd-data-key"
    private const val FILE = "form.md.key.wrapped"
    private const val IV = 12
    private const val TAG = 16
    private const val SIZE = 32

    fun unwrapped(context: Context, data: File): ByteArray {
        val file = File(context.noBackupFilesDir, FILE)
        if (file.exists()) return open(file)
        if (data.list().orEmpty().isNotEmpty()) {
            throw IllegalStateException("the key that unlocks its data is missing from this device. form.md does not make a new key over existing data, so nothing was changed.")
        }
        return make(file)
    }

    fun line(key: ByteArray): ByteArray {
        val digits = "0123456789abcdef"
        val out = ByteArray(key.size * 2 + 1)
        key.forEachIndexed { i, b ->
            out[2 * i] = digits[(b.toInt() shr 4) and 15].code.toByte()
            out[2 * i + 1] = digits[b.toInt() and 15].code.toByte()
        }
        out[out.size - 1] = '\n'.code.toByte()
        return out
    }

    private fun store(): KeyStore = KeyStore.getInstance(STORE).apply { load(null) }

    private fun open(file: File): ByteArray {
        val wrapping = store().getKey(ALIAS, null) as? SecretKey
            ?: throw IllegalStateException("the Android Keystore no longer holds the key that protects its data, so its data cannot be unlocked. Nothing was changed.")
        val held = file.readBytes()
        if (held.size != IV + SIZE + TAG) throw IllegalStateException("its wrapped data key is damaged, so its data cannot be unlocked. Nothing was changed.")
        return try {
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, wrapping, GCMParameterSpec(TAG * 8, held, 0, IV))
            cipher.doFinal(held, IV, held.size - IV)
        } catch (e: GeneralSecurityException) {
            throw IllegalStateException("the Android Keystore could not unwrap its data key, so its data cannot be unlocked. Nothing was changed.")
        }
    }

    private fun make(file: File): ByteArray {
        val wrapping = store().getKey(ALIAS, null) as? SecretKey ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, STORE).run {
            init(
                KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                    .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                    .setKeySize(256)
                    .build()
            )
            generateKey()
        }
        val key = ByteArray(SIZE).also { SecureRandom().nextBytes(it) }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, wrapping)
        val sealed = cipher.iv + cipher.doFinal(key)
        val temp = File.createTempFile("wrap", ".tmp", file.parentFile)
        try {
            temp.writeBytes(sealed)
            java.nio.file.Files.move(temp.toPath(), file.toPath())
        } finally {
            temp.delete()
        }
        return key
    }
}
