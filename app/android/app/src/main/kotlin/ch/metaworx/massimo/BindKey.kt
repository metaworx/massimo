// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.security.keystore.KeyPermanentlyInvalidatedException
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.KeyStoreException
import java.security.PrivateKey
import java.security.ProviderException
import java.security.Signature
import java.security.UnrecoverableKeyException
import java.security.spec.ECGenParameterSpec

/**
 * BindSource gives the signing keys of the kept logins (AP MobileApp v1.7,
 * Block 22; D147-E): one EC P-256 key pair per login, whose private key never
 * leaves the phone. [BindKey] is the Android Keystore's; the tests have their
 * own, in the JVM.
 */
interface BindSource {
    /** make makes a new key pair under [alias], replacing one there, and returns its public key as an SPKI. */
    fun make(alias: String): ByteArray

    /** has reports whether the phone still gives the signing key of [alias]. */
    fun has(alias: String): Boolean

    /**
     * sign signs [data] with the key of [alias], ECDSA over SHA-256, the signature in DER; [KeyInvalidated] where the key is
     * gone for good (no such alias, or the phone took it back), [BindUnavailable] for any other failure, which may pass: the
     * phone locked, the Keystore busy.
     */
    fun sign(alias: String, data: ByteArray): ByteArray

    /** delete forgets the key of [alias]; one there is not is no error. */
    fun delete(alias: String)
}

/**
 * BindUnavailable is a failure of the Keystore that is no proof the signing key is gone (the phone locked, the Keystore
 * restarting or busy): the request fails as a broken connection does, and the login stays (AP MobileApp v1.7, Block 22).
 */
class BindUnavailable(cause: Throwable) : IOException("the phone does not give the login's signing key now", cause)

/**
 * BindKey is the phone's signing keys in the Android Keystore: EC P-256,
 * `PURPOSE_SIGN` with SHA-256, no user authentication, since a key that
 * asked for the fingerprint would ask every 30 s (D149-A). From Android 9
 * the phone must be unlocked to use it, and in StrongBox where the phone has
 * one: [strongBox] says it has (`FEATURE_STRONGBOX_KEYSTORE`), and a key is
 * asked of StrongBox only then, with the Keystore's own as the fallback.
 */
class BindKey(private val strongBox: Boolean = false) : BindSource {
    override fun make(alias: String): ByteArray {
        try {
            delete(alias)
            val pair = try {
                generate(alias, box = hasStrongBox())
            } catch (e: ProviderException) {
                // the phone said it has a StrongBox and could not give a key from it (StrongBoxUnavailableException is one): the Keystore's own
                delete(alias)
                generate(alias, box = false)
            }
            return pair.public.encoded
        } catch (e: GeneralSecurityException) {
            throw BindUnavailable(e)
        } catch (e: ProviderException) {
            throw BindUnavailable(e)
        }
    }

    override fun has(alias: String): Boolean = try {
        keyStore().getKey(alias, null) is PrivateKey
    } catch (e: UnrecoverableKeyException) {
        if (goneFor(e)) false else throw BindUnavailable(e)
    } catch (e: KeyPermanentlyInvalidatedException) {
        false
    } catch (e: GeneralSecurityException) {
        throw BindUnavailable(e)
    } catch (e: ProviderException) {
        throw BindUnavailable(e)
    }

    override fun sign(alias: String, data: ByteArray): ByteArray {
        try {
            val key = try {
                keyStore().getKey(alias, null) as? PrivateKey
            } catch (e: UnrecoverableKeyException) {
                if (goneFor(e)) null else throw BindUnavailable(e)
            } ?: throw KeyInvalidated()
            val s = Signature.getInstance("SHA256withECDSA")
            try {
                s.initSign(key)
            } catch (e: KeyPermanentlyInvalidatedException) {
                throw KeyInvalidated()
            }
            s.update(data)
            return s.sign()
        } catch (e: GeneralSecurityException) {
            // a locked phone fails here too (UserNotAuthenticatedException, an InvalidKeyException): the login stays
            throw BindUnavailable(e)
        } catch (e: ProviderException) {
            throw BindUnavailable(e)
        }
    }

    override fun delete(alias: String) {
        try {
            val ks = keyStore()
            if (ks.containsAlias(alias)) ks.deleteEntry(alias)
        } catch (e: KeyStoreException) {
            throw BindUnavailable(e)
        } catch (e: ProviderException) {
            throw BindUnavailable(e)
        }
    }

    private fun generate(alias: String, box: Boolean): java.security.KeyPair {
        val spec = KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_SIGN)
            .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
            .setDigests(KeyProperties.DIGEST_SHA256)
            .setUserAuthenticationRequired(false)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            // usable only while the phone is unlocked
            spec.setUnlockedDeviceRequired(true)
            if (box) spec.setIsStrongBoxBacked(true)
        }
        val gen = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, KEYSTORE)
        gen.initialize(spec.build())
        return gen.generateKeyPair()
    }

    // StrongBox is asked for only where the phone says it has one (Android 9 and later).
    private fun hasStrongBox(): Boolean = Build.VERSION.SDK_INT >= Build.VERSION_CODES.P && strongBox

    private fun keyStore(): KeyStore = KeyStore.getInstance(KEYSTORE).apply { load(null) }

    companion object {
        private const val KEYSTORE = "AndroidKeyStore"

        /**
         * alias is the Keystore alias of the signing key of the server [id]'s
         * kept login; [id] must have a server's form, 24 hex digits, as
         * [LoginKey.alias] asks.
         */
        fun alias(id: String): String {
            require(SERVER_ID.matches(id)) { "not a server's id" }
            return "massimo.bind.$id"
        }

        private val SERVER_ID = Regex("[0-9a-f]{24}")

        /**
         * goneFor says whether an [UnrecoverableKeyException] means the key is gone for good: it has no cause, or the
         * phone took the key back ([KeyPermanentlyInvalidatedException]). From Android 12 a transient failure of the
         * Keystore may surface as one, with the failure as its cause: that is no proof, and the login stays.
         */
        fun goneFor(e: UnrecoverableKeyException): Boolean = e.cause == null || e.cause is KeyPermanentlyInvalidatedException
    }
}
