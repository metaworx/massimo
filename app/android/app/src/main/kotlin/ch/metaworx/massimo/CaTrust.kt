// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.security.GeneralSecurityException
import java.security.KeyFactory
import java.security.MessageDigest
import java.security.PublicKey
import java.security.cert.CertificateException
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.security.spec.X509EncodedKeySpec
import java.util.Base64
import java.util.Date
import javax.security.auth.x500.X500Principal

/**
 * Pin is what the app trusts of one server beside the system's authorities
 * (AP ServerTrust): the public key [ca] of the server's CA once it has one
 * (SubjectPublicKeyInfo, base64; D1-A), else the fingerprint [fp] of its
 * certificate. [node] is the server's id, which its signed answers and key
 * statements name; [id] the app's own, "" for a server not saved; [followed]
 * the origins a redirect of this server's led to that the user trusted;
 * [certAt] the origins where a signed answer named a certificate (`cert`);
 * [saved] the addresses saved as the server's.
 * [learned] is a CA key taken from a signed answer at a public address
 * (D37-A), which no user confirmed: it only narrows what is accepted, beside
 * the system's authorities, and accepts no certificate by itself.
 */
data class Pin(
    val fp: String = "",
    val ca: String = "",
    val node: String = "",
    val id: String = "",
    val followed: Map<String, String> = emptyMap(),
    val certAt: Set<String> = emptySet(),
    val saved: Set<String> = emptySet(),
    val learned: String = "",
) {
    /** signer is the CA key a signed answer is taken under: the pinned one, else the learned one, "" for none. */
    val signer: String get() = ca.ifEmpty { learned }

    override fun toString(): String = "Pin(id=$id, fp=${fp.isNotEmpty()}, ca=${ca.isNotEmpty()}, learned=${learned.isNotEmpty()})"

    companion object {
        /** NONE is nothing of a server: the system alone is trusted. */
        val NONE = Pin()
    }
}

/**
 * NameLimit is what a CA certificate may sign for, its name constraints:
 * the permitted DNS names, the names below which none is permitted, and the
 * permitted address ranges, in CIDR form.
 */
data class NameLimit(val names: List<String>, val excluded: List<String>, val addresses: List<String>)

/**
 * CaTrust is the app's rules of a certificate under a server's CA (AP
 * ServerTrust, "What the app keeps and checks"): the pinned CA key signed
 * it and it is within its dates; its names are not compared. The leaf alone
 * is judged, never a chain: a certificate of the box's CA signs no other.
 */
object CaTrust {
    /** PROOF_NAME is the subject common name of the signing certificate of the signed answer (D36-B), which is no server certificate. */
    const val PROOF_NAME = "massimo server proof"

    // The subject of the box's CA certificate begins so (internal/certs, ca.go).
    private const val BOX_CA = "CN=Massimo box CA "

    private const val NAME_CONSTRAINTS = "2.5.29.30"

    /** keyFingerprint is [spki]'s fingerprint as `massimo tls show` writes the CA key's: `SHA256:` and unpadded base64. */
    fun keyFingerprint(spki: ByteArray): String =
        "SHA256:" + Base64.getEncoder().withoutPadding().encodeToString(MessageDigest.getInstance("SHA-256").digest(spki))

    /** fingerprintOf is the fingerprint of the CA key [ca] as a [Pin] holds it, "" for none. */
    fun fingerprintOf(ca: String): String = bytes(ca)?.let(::keyFingerprint) ?: ""

    /** bytes is [b64] decoded, null for nothing or what is not base64. */
    fun bytes(b64: String): ByteArray? = try {
        if (b64.isEmpty()) null else Base64.getDecoder().decode(b64)
    } catch (e: IllegalArgumentException) {
        null
    }

    /** publicKey is the elliptic-curve key [ca] (SubjectPublicKeyInfo, base64), null where it is none. */
    fun publicKey(ca: String): PublicKey? {
        val spki = bytes(ca) ?: return null
        return try {
            KeyFactory.getInstance("EC").generatePublic(X509EncodedKeySpec(spki))
        } catch (e: GeneralSecurityException) {
            null
        }
    }

    /** canonical is [ca] in the one form a [Pin] holds a key in, null where it is no key. */
    fun canonical(ca: String): String? = publicKey(ca)?.let { Base64.getEncoder().encodeToString(it.encoded) }

    /** certificate reads a certificate from its DER form, null where it is none. */
    fun certificate(der: ByteArray): X509Certificate? = try {
        CertificateFactory.getInstance("X.509").generateCertificate(der.inputStream()) as? X509Certificate
    } catch (e: CertificateException) {
        null
    }

    /** signedBy reports whether [key]'s private key signed [cert]. */
    fun signedBy(cert: X509Certificate, key: PublicKey): Boolean = try {
        cert.verify(key)
        true
    } catch (e: GeneralSecurityException) {
        false
    } catch (e: RuntimeException) {
        false // a provider that rejects the key's form
    }

    /** inDates reports whether [at] is within [cert]'s validity. */
    fun inDates(cert: X509Certificate, at: Date): Boolean = try {
        cert.checkValidity(at)
        true
    } catch (e: CertificateException) {
        false
    }

    // parts are the subject's attributes as RFC 2253 writes them ("CN=x"),
    // split where no backslash escapes the separator.
    private fun parts(cert: X509Certificate): List<String> =
        cert.subjectX500Principal.getName(X500Principal.RFC2253).split(Regex("""(?<!\\)[,+]"""))

    /** isProofCertificate reports whether [cert] is marked as signing answers alone: its common name is [PROOF_NAME]. */
    fun isProofCertificate(cert: X509Certificate): Boolean = parts(cert).any { it == "CN=$PROOF_NAME" }

    /** proofSubject reports whether [cert]'s subject is exactly the common name [PROOF_NAME], as the signing certificate's is. */
    fun proofSubject(cert: X509Certificate): Boolean = cert.subjectX500Principal.getName(X500Principal.RFC2253) == "CN=$PROOF_NAME"

    /**
     * opens reports whether the certificate [der], which the system does not
     * trust, is the server's of [pin] for a page: signed by its CA and within
     * its dates, or the one [pass], a signed answer's, names; for a server
     * without a CA the pinned one, or the one the user trusted at [origin], a
     * redirect's target. Never the signed answer's own.
     */
    fun opens(pin: Pin, der: ByteArray, origin: String, pass: Proven.Pass?, at: Date): Boolean {
        val leaf = certificate(der) ?: return false
        if (isProofCertificate(leaf)) return false
        val fp = Fingerprint.of(der)
        if (pin.ca.isEmpty()) return Fingerprint.same(fp, pin.fp) || Fingerprint.same(fp, pin.followed[origin])
        return serves(leaf, pin.ca, at) || (pass != null && pass.vouched == Vouched.CERT && Fingerprint.same(fp, pass.fp) && inDates(leaf, at))
    }

    /**
     * serves reports whether [leaf] is a server certificate of the CA [ca] at
     * [at]: signed by its key, within its dates, and not the signing
     * certificate, which the same key signed.
     */
    fun serves(leaf: X509Certificate, ca: String, at: Date): Boolean {
        val key = publicKey(ca) ?: return false
        return !isProofCertificate(leaf) && signedBy(leaf, key) && inDates(leaf, at)
    }

    /** selfSigned reports whether [cert]'s own key signed it. */
    fun selfSigned(cert: X509Certificate): Boolean = signedBy(cert, cert.publicKey)

    /**
     * outdated is the certificate [der] where the CA [ca] signed it and [at]
     * is outside its dates: the server's by its key, which no trust of the
     * user's takes the CA's place for; null else.
     */
    fun outdated(ca: String, der: ByteArray, at: Date): X509Certificate? {
        val key = publicKey(ca) ?: return null
        return certificate(der)?.takeIf { !isProofCertificate(it) && signedBy(it, key) && !inDates(it, at) }
    }

    /**
     * boxCa is the certificate of [chain] that is the box's CA and signed the
     * leaf (the first of the chain), which is within its dates and a server's;
     * null where the chain holds none. Which CA the app pins at a first
     * contact is read here: the box's own, known by its subject, and no other
     * authority's, a public one's or an owner's own. One with the leaf's own
     * key is none: it would make the holder of a server certificate's key an
     * authority.
     */
    fun boxCa(chain: Array<X509Certificate>, at: Date): X509Certificate? {
        val leaf = chain.firstOrNull() ?: return null
        if (isProofCertificate(leaf) || !inDates(leaf, at)) return null
        return chain.drop(1).firstOrNull { c ->
            c.basicConstraints >= 0 && parts(c).any { it.startsWith(BOX_CA) } && !c.publicKey.encoded.contentEquals(leaf.publicKey.encoded) &&
                signedBy(leaf, c.publicKey)
        }
    }

    /** limitOf is [ca]'s name constraints, null where it has none or they cannot be read. */
    fun limitOf(ca: X509Certificate): NameLimit? {
        val ext = ca.getExtensionValue(NAME_CONSTRAINTS) ?: return null
        return try {
            // the extension's value in an OCTET STRING: NameConstraints, a SEQUENCE of [0] permitted and [1] excluded subtrees
            val outer = Der.read(ext, 0)
            val constraints = Der.read(outer.value, 0)
            val names = mutableListOf<String>()
            val excluded = mutableListOf<String>()
            val addresses = mutableListOf<String>()
            for (tree in Der.children(constraints.value)) {
                for (subtree in Der.children(tree.value)) {
                    val name = Der.read(subtree.value, 0)
                    when {
                        name.tag == 0x82 && tree.tag == 0xA0 -> names.add(String(name.value, Charsets.US_ASCII))
                        name.tag == 0x82 && tree.tag == 0xA1 -> excluded.add(String(name.value, Charsets.US_ASCII))
                        name.tag == 0x87 && tree.tag == 0xA0 -> range(name.value)?.let(addresses::add)
                    }
                }
            }
            NameLimit(names, excluded, addresses)
        } catch (e: IndexOutOfBoundsException) {
            null
        }
    }

    // range is an address and its mask, 8 or 32 bytes, as CIDR writes them.
    private fun range(b: ByteArray): String? {
        if (b.size != 8 && b.size != 32) return null
        val half = b.size / 2
        val prefix = (half until b.size).sumOf { Integer.bitCount(b[it].toInt() and 0xff) }
        val a = b.copyOfRange(0, half)
        val text = if (half == 4) a.joinToString(".") { (it.toInt() and 0xff).toString() } else ipv6(a)
        return "$text/$prefix"
    }

    // ipv6 writes 16 bytes as RFC 5952 does: the longest run of zero groups as "::".
    private fun ipv6(a: ByteArray): String {
        val g = IntArray(8) { ((a[2 * it].toInt() and 0xff) shl 8) or (a[2 * it + 1].toInt() and 0xff) }
        var best = -1
        var length = 1
        var i = 0
        while (i < 8) {
            var j = i
            while (j < 8 && g[j] == 0) j++
            if (j - i > length) {
                best = i
                length = j - i
            }
            i = if (j == i) i + 1 else j
        }
        fun hex(from: Int, to: Int) = (from until to).joinToString(":") { g[it].toString(16) }
        return if (best < 0) hex(0, 8) else hex(0, best) + "::" + hex(best + length, 8)
    }

    // Der reads the few DER values of the name constraints.
    private object Der {
        class Value(val tag: Int, val value: ByteArray, val end: Int)

        fun read(b: ByteArray, at: Int): Value {
            val tag = b[at].toInt() and 0xff
            var i = at + 1
            var n = b[i++].toInt() and 0xff
            if (n >= 0x80) {
                val count = n and 0x7f
                if (count > 2) throw IndexOutOfBoundsException("too long")
                n = 0
                repeat(count) { n = (n shl 8) or (b[i++].toInt() and 0xff) }
            }
            if (i + n > b.size) throw IndexOutOfBoundsException("cut short")
            return Value(tag, b.copyOfRange(i, i + n), i + n)
        }

        fun children(b: ByteArray): List<Value> {
            val out = mutableListOf<Value>()
            var i = 0
            while (i < b.size) {
                val v = read(b, i)
                out.add(v)
                i = v.end
            }
            return out
        }
    }
}
