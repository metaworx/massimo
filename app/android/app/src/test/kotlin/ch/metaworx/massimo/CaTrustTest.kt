// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.time.Instant
import java.util.Date

/**
 * The app's rules of a box's CA (AP ServerTrust, Block 7): a server's
 * certificate, the signed answer and the key statements, against the Go
 * server's vectors and certificates made here.
 */
class CaTrustTest {
    private val box = TestCerts.box()
    private val other = TestCerts.box("deadbeef")
    private val now = Date()
    private val noSystemTrust = Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") }

    private fun judge(leaf: X509Certificate, ca: String, chain: Array<X509Certificate> = arrayOf(leaf)): PinningTrustManager {
        val tm = PinningTrustManager(noSystemTrust, "192.0.2.1", null, ca = ca)
        tm.checkServerTrusted(chain, "ECDHE_ECDSA")
        return tm
    }

    @Test
    fun aCertificateOfTheCaIsTheServersAndNoOther() {
        val leaf = TestCerts.leaf(box).cert
        assertTrue(CaTrust.serves(leaf, box.ca, now))
        assertEquals(PinningTrustManager.By.CA, judge(leaf, box.ca).by)
        assertFalse("another CA's", CaTrust.serves(TestCerts.leaf(other).cert, box.ca, now))
        assertThrows(CertificateException::class.java) { judge(TestCerts.leaf(other).cert, box.ca) }
        for (bad in listOf(TestCerts.leaf(box, from = -30, until = -1).cert, TestCerts.leaf(box, from = 1, until = 30).cert)) {
            assertFalse("outside its dates", CaTrust.serves(bad, box.ca, now))
            assertThrows(CertificateException::class.java) { judge(bad, box.ca) }
        }
    }

    @Test
    fun theSigningCertificateIsNeverAServers() {
        val signer = TestCerts.proofCert(box).cert
        assertTrue("the CA signed it", CaTrust.signedBy(signer, box.cert.publicKey))
        assertFalse(CaTrust.serves(signer, box.ca, now))
        assertThrows(CertificateException::class.java) { judge(signer, box.ca) }
        // nor where the fingerprint is the pinned one, or the system trusts it
        val pinned = PinningTrustManager(noSystemTrust, "h", Fingerprint.of(signer.encoded))
        assertThrows(CertificateException::class.java) { pinned.checkServerTrusted(arrayOf(signer), "ECDHE_ECDSA") }
        val system = PinningTrustManager({ _, _, _ -> }, "h", null)
        assertThrows(CertificateException::class.java) { system.checkServerTrusted(arrayOf(signer), "ECDHE_ECDSA") }
        assertFalse(CaTrust.opens(Pin(ca = box.ca), signer.encoded, "https://h", null, now))
    }

    @Test
    fun theLeafAloneIsCompared() {
        // a chain that ends in the pinned CA does not make the first certificate its own
        val stranger = TestCerts.leaf(other).cert
        val chain = arrayOf(stranger, TestCerts.leaf(box).cert, box.cert)
        assertThrows(CertificateException::class.java) { judge(stranger, box.ca, chain) }
    }

    @Test
    fun aPinnedCaTakesNoFingerprintOfAnOldCertificate() {
        val old = TestCerts.selfSigned().cert
        val tm = PinningTrustManager(noSystemTrust, "h", Fingerprint.of(old.encoded), ca = box.ca)
        assertThrows(CertificateException::class.java) { tm.checkServerTrusted(arrayOf(old), "ECDHE_ECDSA") }
        assertTrue(tm.refused)
        assertFalse(CaTrust.opens(Pin(fp = Fingerprint.of(old.encoded), ca = box.ca), old.encoded, "https://h", null, now))
    }

    @Test
    fun thePagesCertificate() {
        val leaf = TestCerts.leaf(box).cert
        assertTrue(CaTrust.opens(Pin(ca = box.ca), leaf.encoded, "https://h", null, now))
        assertFalse(CaTrust.opens(Pin(ca = box.ca), TestCerts.leaf(other).cert.encoded, "https://h", null, now))
        val proxy = TestCerts.selfSigned().cert
        val fp = Fingerprint.of(proxy.encoded)
        assertTrue("a signed answer named it", CaTrust.opens(Pin(ca = box.ca), proxy.encoded, "https://h", Proven.Pass(fp, Vouched.CERT), now))
        assertFalse(
            "an origin answer names no certificate the system refuses",
            CaTrust.opens(Pin(ca = box.ca), proxy.encoded, "https://h", Proven.Pass(fp, Vouched.ORIGIN), now),
        )
        assertTrue("without a CA, the pinned one", CaTrust.opens(Pin(fp = fp), proxy.encoded, "https://h", null, now))
        assertTrue("or a redirect's target trusted", CaTrust.opens(Pin(followed = mapOf("https://h" to fp)), proxy.encoded, "https://h", null, now))
        assertFalse(CaTrust.opens(Pin(followed = mapOf("https://h" to fp)), proxy.encoded, "https://i", null, now))
        assertFalse(CaTrust.opens(Pin(), proxy.encoded, "https://h", null, now))
    }

    @Test
    fun theBoxesCaIsReadOfTheChain() {
        val leaf = TestCerts.leaf(box).cert
        assertEquals(box.cert, CaTrust.boxCa(arrayOf(leaf, box.cert), now))
        assertNull("another's chain", CaTrust.boxCa(arrayOf(leaf, other.cert), now))
        assertNull("no chain", CaTrust.boxCa(arrayOf(leaf), now))
        // an authority with the certificate's own key is whoever holds that key, not a box's CA
        val own = TestCerts.selfSigned("Massimo box CA 0badcafe")
        val itsOwn = TestCerts.box(keys = java.security.KeyPair(own.cert.publicKey, own.key))
        assertNull("the leaf's own key", CaTrust.boxCa(arrayOf(own.cert, itsOwn.cert), now))
        val limit = CaTrust.limitOf(box.cert)!!
        assertEquals(listOf("local", "home.arpa"), limit.names)
        assertEquals(listOf(".co.uk"), limit.excluded)
        assertEquals(listOf("192.168.0.0/16"), limit.addresses)
        assertNull(CaTrust.limitOf(leaf))
    }

    @Test
    fun theServersVectorsOfTheSignedAnswer() {
        val v = TestCerts.vector("internal/server/testdata/server_proof_vector.json")
        val ca = v.getString("ca_public_spki_der_base64")
        val at = Date.from(Instant.parse(v.getString("at")))
        val node = v.getString("node_id")
        val cases = v.getJSONArray("cases")
        var origins = 0
        for (i in 0 until cases.length()) {
            val c = cases.getJSONObject(i)
            val name = c.getString("name")
            val asked = c.getJSONObject("asked")
            val leaf = TestCerts.certificate(c.getString("seen_certificate_der_base64"))
            fun verify() = SignedAnswer.verify(
                c.getJSONObject("answer"), ca, node, asked.getString("nonce"), asked.getString("origin"), leaf, true, at,
            )
            if (c.getBoolean("taken")) {
                // the key the answer carries is the pinned one, which a server with nothing pinned learns (D37-A)
                assertEquals(name, ca, CaTrust.canonical(c.getJSONObject("answer").getString("ca_key")))
                if (verify() == Vouched.ORIGIN) {
                    // the same answer where no system authority vouched for the address
                    val refused = assertThrows(name, Unproven::class.java) {
                        SignedAnswer.verify(c.getJSONObject("answer"), ca, node, asked.getString("nonce"), asked.getString("origin"), leaf, false, at)
                    }
                    assertEquals(name, "no system authority", refused.reason)
                    origins++
                }
            } else {
                val e = assertThrows(name, Unproven::class.java) { verify() }
                assertEquals(name, c.getString("refused_for"), e.reason)
            }
        }
        assertTrue("both kinds of answer and every refusal", cases.length() >= 16)
        assertTrue("an origin answer among those taken", origins > 0)
    }

    @Test
    fun anAnswerThatDoesNotHold() {
        val signer = TestCerts.proofCert(box)
        val leaf = TestCerts.leaf(box).cert
        val asked = JSONObject().put("purpose", "address").put("nonce", "bm9uY2U=")
        val origin = "https://massimo.example.invalid"
        fun verify(answer: JSONObject, seen: X509Certificate = leaf, vouched: Boolean = true) =
            SignedAnswer.verify(answer, box.ca, "node-a", "bm9uY2U=", origin, seen, vouched, now)

        val named = TestCerts.answer(signer, asked, "node-a", "cert", Fingerprint.of(leaf.encoded))
        assertEquals(Vouched.CERT, verify(named))
        val expired = TestCerts.leaf(box, from = -30, until = -1).cert
        assertEquals(
            "shown certificate",
            assertThrows(Unproven::class.java) {
                verify(TestCerts.answer(signer, asked, "node-a", "cert", Fingerprint.of(expired.encoded)), expired)
            }.reason,
        )
        val at = TestCerts.answer(signer, asked, "node-a", "origin", origin)
        assertEquals(Vouched.ORIGIN, verify(at))
        assertEquals("no system authority", assertThrows(Unproven::class.java) { verify(at, vouched = false) }.reason)
        assertEquals(
            "a path is bound by no answer",
            "value",
            assertThrows(Unproven::class.java) { verify(TestCerts.answer(signer, asked, "node-a", "origin", "$origin/massimo")) }.reason,
        )
        assertEquals("kind", assertThrows(Unproven::class.java) { verify(TestCerts.answer(signer, asked, "node-a", "name", origin)) }.reason)
        val wrong = TestCerts.proofCert(box, cn = "massimo")
        assertEquals("name", assertThrows(Unproven::class.java) { verify(TestCerts.answer(wrong, asked, "node-a", "origin", origin)) }.reason)
    }

    @Test
    fun theHandOverOfTheServersVector() {
        val identity = TestCerts.vector("internal/store/testdata/identity_key_vector.json")
        val statement = identity.getJSONObject("certificates").getJSONObject("statement")
        val text = String(java.util.Base64.getDecoder().decode(statement.getString("text_base64")), Charsets.UTF_8)
        val s = KeyStatement(text, statement.getString("signature_base64"), statement.getString("certificate_der_base64"))
        val node = statement.getString("node_id")
        val fp = Fingerprint.of(java.util.Base64.getDecoder().decode(statement.getString("certificate_der_base64")))
        // the connection shows a certificate of the vector's CA, made here with its test key
        val spki = identity.getJSONObject("ca").getString("public_spki_der_base64")
        val vectorCa = TestCerts.Made(
            TestCerts.box(keys = java.security.KeyPair(CaTrust.publicKey(spki), TestCerts.vectorKey())).cert,
            TestCerts.vectorKey(),
        )
        val leaf = TestCerts.leaf(vectorCa).cert

        // the form of a CA key's fingerprint, which a `ca` statement names the key before in, is the server's own
        assertEquals(identity.getJSONObject("ca").getString("fingerprint"), CaTrust.fingerprintOf(spki))
        assertEquals(CaTrust.canonical(spki), KeyStatements.handOver(listOf(s), fp, node, leaf, now))
        assertNull("another node", KeyStatements.handOver(listOf(s), fp, "node-b", leaf, now))
        assertNull("a connection of another CA", KeyStatements.handOver(listOf(s), fp, node, TestCerts.leaf(box).cert, now))
        assertNull("another pin", KeyStatements.handOver(listOf(s), Fingerprint.of(byteArrayOf(1)), node, leaf, now))
        assertNull("a text changed", KeyStatements.handOver(listOf(s.copy(text = s.text.replace("2026", "2027"))), fp, node, leaf, now))
    }

    @Test
    fun theNewKeyOfTheServersVector() {
        val identity = TestCerts.vector("internal/store/testdata/identity_key_vector.json")
        val statement = identity.getJSONObject("certificates").getJSONObject("new_key")
        val text = String(java.util.Base64.getDecoder().decode(statement.getString("text_base64")), Charsets.UTF_8)
        val s = KeyStatement(text, statement.getString("signature_base64"), "")
        val node = statement.getString("node_id")
        val old = identity.getJSONObject("ca").getString("public_spki_der_base64")
        val new = statement.getString("new_public_spki_der_base64")
        val newCa = TestCerts.Made(
            TestCerts.box(keys = java.security.KeyPair(CaTrust.publicKey(new), TestCerts.privateKey(statement.getString("new_private_hex")))).cert,
            TestCerts.privateKey(statement.getString("new_private_hex")),
        )
        val leaf = TestCerts.leaf(newCa).cert

        assertEquals(statement.getString("new_fingerprint"), CaTrust.fingerprintOf(new))
        assertEquals(CaTrust.canonical(new), KeyStatements.newKey(listOf(s), old, node, leaf, now))
        assertNull("another node", KeyStatements.newKey(listOf(s), old, "node-b", leaf, now))
        assertNull("another pinned key", KeyStatements.newKey(listOf(s), box.ca, node, leaf, now))
        assertNull("a connection of another CA", KeyStatements.newKey(listOf(s), old, node, TestCerts.leaf(box).cert, now))
        assertNull("a text changed", KeyStatements.newKey(listOf(s.copy(text = s.text.replace("2026", "2027"))), old, node, leaf, now))
    }

    @Test
    fun aNewKeyOfTheCaBefore() {
        val next = TestCerts.box("00000002")
        val last = TestCerts.box("00000003")
        val node = "node-a"
        fun statement(from: TestCerts.Made, to: TestCerts.Made, of: String = node, signer: TestCerts.Made = from) =
            KeyStatements.parse(
                JSONObject().put("statements", org.json.JSONArray().put(TestCerts.statement("ca", of, CaTrust.fingerprintOf(from.ca), to, signer))),
            ).single()

        val one = statement(box, next)
        val two = statement(next, last)
        assertEquals(next.ca, KeyStatements.newKey(listOf(one), box.ca, node, TestCerts.leaf(next).cert, now))
        assertEquals("a chain of two", last.ca, KeyStatements.newKey(listOf(one, two), box.ca, node, TestCerts.leaf(last).cert, now))
        assertNull("the first's old key is not the pinned one", KeyStatements.newKey(listOf(two), box.ca, node, TestCerts.leaf(last).cert, now))
        assertNull("signed by another", KeyStatements.newKey(listOf(statement(box, next, signer = other)), box.ca, node, TestCerts.leaf(next).cert, now))
        assertNull("a connection of another CA", KeyStatements.newKey(listOf(one), box.ca, node, TestCerts.leaf(other).cert, now))
        assertNull("another node", KeyStatements.newKey(listOf(statement(box, next, of = "node-b")), box.ca, node, TestCerts.leaf(next).cert, now))
        assertNull("back to the pinned one", KeyStatements.newKey(listOf(one, statement(next, box)), box.ca, node, TestCerts.leaf(box).cert, now))
        assertNull("no statement", KeyStatements.newKey(emptyList(), box.ca, node, TestCerts.leaf(box).cert, now))
        // a statement of the other kind is none of these, and none of the hand-over's is one of a new key
        val handOver = KeyStatement(one.text.replace("\nca\n", "\ncertificate\n"), one.signature, "")
        assertNull(KeyStatements.newKey(listOf(handOver), box.ca, node, TestCerts.leaf(next).cert, now))
    }
}
