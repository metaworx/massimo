// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.PublicKey
import java.security.Signature
import java.security.cert.X509Certificate
import java.util.Date

/** Vouched is what a signed answer names of an address: the certificate shown there, or its origin. */
enum class Vouched { CERT, ORIGIN }

/**
 * Unproven is an address that did not prove it is the server's: nothing the
 * app holds goes there. [reason] says in one word what failed, for a test
 * and the log, never for the user. [learned] says that it failed under a CA
 * key the user never confirmed, which may be the wrong one; [later] that
 * the server asked to be asked again.
 */
class Unproven(val reason: String, val later: Boolean = false) : IOException("the address did not prove it is the server's: $reason") {
    /**
     * text is what the user is told. A proof that failed says what helps, to remove the server and add it again, as for a
     * box set up anew. Not an address that was not to be asked, one that asked to be asked later, or one the phone's
     * authorities do not vouch for, for which no question is asked (D39-D).
     */
    val text: Int get() = when {
        reason == "plain" -> R.string.probe_ca_plain
        later || reason == "no system authority" -> R.string.err_unproven
        else -> R.string.err_unproven_learned
    }
}

// signed reports whether the key's private key signed text: ECDSA over its
// SHA-256, ASN.1 DER, in base64.
private fun signed(text: String, signature: String, key: PublicKey): Boolean {
    val sig = CaTrust.bytes(signature) ?: return false
    return try {
        val v = Signature.getInstance("SHA256withECDSA")
        v.initVerify(key)
        v.update(text.toByteArray(Charsets.UTF_8))
        v.verify(sig)
    } catch (e: GeneralSecurityException) {
        false
    }
}

/**
 * SignedAnswer checks the server's answer of `POST /api/v1/server-proof`
 * (docs/api-v1.md, "The signed answer"), by which an address whose
 * certificate the pinned CA did not sign, a public or a proxied one, shows
 * it is the server's.
 */
object SignedAnswer {
    private const val LABEL = "massimo server proof v1"

    /** PURPOSE is the one purpose there is: whether the server at an address is the node the app knows. */
    const val PURPOSE = "address"

    /**
     * verify takes the [answer] to a request with the random [nonce] and the
     * [origin] asked, over a connection that showed [leaf], which the system's
     * authorities vouched for where [systemVouched], for the server of [node]
     * whose CA is [ca]: it returns what the answer names, and throws
     * [Unproven] where any part of it does not hold.
     */
    fun verify(
        answer: JSONObject,
        ca: String,
        node: String,
        nonce: String,
        origin: String,
        leaf: X509Certificate,
        systemVouched: Boolean,
        at: Date,
    ): Vouched {
        val caKey = CaTrust.publicKey(ca) ?: throw Unproven("no pinned CA")
        val cert = CaTrust.bytes(ServerStore.str(answer, "certificate"))?.let(CaTrust::certificate) ?: throw Unproven("certificate")
        if (!CaTrust.signedBy(cert, caKey)) throw Unproven("ca")
        if (!CaTrust.inDates(cert, at)) throw Unproven("dates")
        if (!CaTrust.proofSubject(cert)) throw Unproven("name")
        val text = ServerStore.str(answer, "text")
        if (!signed(text, ServerStore.str(answer, "signature"), cert.publicKey)) throw Unproven("signature")
        val lines = text.split("\n")
        if (lines.size != 6 || lines[0] != LABEL) throw Unproven("label")
        if (lines[1] != PURPOSE) throw Unproven("purpose")
        if (lines[2] != nonce) throw Unproven("nonce")
        if (node.isEmpty() || lines[3] != node) throw Unproven("node")
        val value = lines[5]
        return when (lines[4]) {
            "cert" -> {
                val seen = Fingerprint.of(leaf.encoded)
                if (value.split(",").none { Fingerprint.same(it, seen) }) throw Unproven("value")
                if (CaTrust.isProofCertificate(leaf) || !CaTrust.inDates(leaf, at)) throw Unproven("shown certificate")
                Vouched.CERT
            }

            "origin" -> {
                if (value != origin || !origin.startsWith("https://")) throw Unproven("value")
                if (!systemVouched) throw Unproven("no system authority")
                Vouched.ORIGIN
            }

            else -> throw Unproven("kind")
        }
    }
}

/** KeyStatement is one signed key statement, as `GET /api/v1/key-statements` gives it. */
data class KeyStatement(val text: String, val signature: String, val certificate: String)

/**
 * KeyStatements follows the server's key statements (docs/api-v1.md, "Key
 * statements"): the hand-over from a pinned self-signed certificate to the
 * box's CA (D18-A), and a new key in place of a stolen one (D21-D). Both
 * are read over a connection that carries nothing the app holds.
 */
object KeyStatements {
    private const val LABEL = "massimo key statement v1"

    /** MAX_CHAIN is how many new keys in a row the app follows. */
    const val MAX_CHAIN = 8

    private const val MAX_STATEMENTS = 64

    /** parse reads the answer's statements. */
    fun parse(o: JSONObject): List<KeyStatement> {
        val a = o.optJSONArray("statements") ?: return emptyList()
        return (0 until minOf(a.length(), MAX_STATEMENTS)).mapNotNull { i ->
            val s = a.optJSONObject(i) ?: return@mapNotNull null
            KeyStatement(ServerStore.str(s, "text"), ServerStore.str(s, "signature"), ServerStore.str(s, "certificate"))
        }
    }

    // lines are a statement's six, where it is one of [kind] for the server
    // of [node]; null else.
    private fun lines(s: KeyStatement, kind: String, node: String): List<String>? =
        s.text.split("\n").takeIf { it.size == 6 && it[0] == LABEL && it[1] == kind && node.isNotEmpty() && it[2] == node }

    /**
     * handOver is the CA key that a statement signed with the key of the
     * certificate the app pins, [fp], names for the server of [node], where
     * [leaf], the certificate of the connection the statements came over,
     * verifies under that CA; null where none does. Only a self-signed
     * certificate's key signs a hand-over (D18-A): a pinned certificate that
     * an authority signed takes its CA from the chain alone. Its dates are
     * not read, as a pinned certificate's never are.
     */
    fun handOver(statements: List<KeyStatement>, fp: String, node: String, leaf: X509Certificate, at: Date): String? {
        val pinned = Fingerprint.canonical(fp) ?: return null
        for (s in statements.asReversed()) {
            val l = lines(s, "certificate", node) ?: continue
            val old = CaTrust.bytes(s.certificate)?.let(CaTrust::certificate) ?: continue
            if (l[3] != pinned || Fingerprint.of(old.encoded) != pinned || !CaTrust.selfSigned(old)) continue
            if (!signed(s.text, s.signature, old.publicKey)) continue
            val ca = CaTrust.canonical(l[4]) ?: continue
            if (CaTrust.serves(leaf, ca, at)) return ca
        }
        return null
    }

    /**
     * newKey follows the statements of the kind `ca` from the pinned key [ca]
     * for the server of [node], each signed by the key before it, at most
     * [MAX_CHAIN] of them, and is the last new key where [leaf], the
     * certificate of the connection they came over, verifies under it; null
     * where there is none to follow or it does not.
     */
    fun newKey(statements: List<KeyStatement>, ca: String, node: String, leaf: X509Certificate, at: Date): String? {
        var current = CaTrust.canonical(ca) ?: return null
        val seen = mutableSetOf(current)
        while (true) {
            val key = CaTrust.publicKey(current) ?: return null
            val print = CaTrust.fingerprintOf(current)
            val next = statements.asReversed().firstNotNullOfOrNull { s ->
                val l = lines(s, "ca", node) ?: return@firstNotNullOfOrNull null
                if (l[3] != print || !signed(s.text, s.signature, key)) return@firstNotNullOfOrNull null
                CaTrust.canonical(l[4])
            } ?: break
            // a key met before, or more new keys than a few: not a chain to follow
            if (!seen.add(next) || seen.size > MAX_CHAIN + 1) return null
            current = next
        }
        return current.takeIf { seen.size > 1 && CaTrust.serves(leaf, current, at) }
    }
}
