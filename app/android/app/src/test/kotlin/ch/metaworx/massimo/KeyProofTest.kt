// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import java.security.KeyFactory
import java.security.KeyPairGenerator
import java.security.PrivateKey
import java.security.PublicKey
import java.security.Signature
import java.security.spec.ECGenParameterSpec
import java.security.spec.X509EncodedKeySpec
import java.util.Base64

/**
 * JvmBindKeys stands for the Keystore's signing keys in the JVM tests: EC P-256 pairs made in memory at test time, no
 * private key on disk, and a count of the signatures made.
 */
class JvmBindKeys : BindSource {
    private val pairs = HashMap<String, java.security.KeyPair>()

    /** signed counts the signatures made. */
    var signed = 0
        private set

    override fun make(alias: String): ByteArray {
        val g = KeyPairGenerator.getInstance("EC").apply { initialize(ECGenParameterSpec("secp256r1")) }
        val pair = g.generateKeyPair()
        pairs[alias] = pair
        return pair.public.encoded
    }

    override fun has(alias: String): Boolean = alias in pairs

    override fun sign(alias: String, data: ByteArray): ByteArray {
        val key: PrivateKey = pairs[alias]?.private ?: throw KeyInvalidated()
        signed++
        return Signature.getInstance("SHA256withECDSA").apply {
            initSign(key)
            update(data)
        }.sign()
    }

    override fun delete(alias: String) {
        pairs.remove(alias)
    }

    /** public is the public key of [alias] as an SPKI. */
    fun public(alias: String): PublicKey = pairs.getValue(alias).public
}

/** KeyProofTest: the phone's signature of AP MobileApp v1.7, Block 22: the shared vector of the server's test, the window's edges, the clock. */
class KeyProofTest {
    private val b64 = Base64.getUrlDecoder()
    private val base = "http://192.0.2.10:8099/"

    // The server's own vector, read by its path from the module's directory (the unit tests' working directory).
    private val vector = JSONObject(File("../../../internal/server/testdata/keyproof_vector.json").readText())

    private fun cases() = vector.getJSONArray("cases").let { a -> (0 until a.length()).map { a.getJSONObject(it) } }

    private fun vectorKey(): PublicKey = KeyFactory.getInstance("EC").generatePublic(X509EncodedKeySpec(b64.decode(vector.getString("public_key"))))

    private fun verifies(key: PublicKey, text: ByteArray, sig: ByteArray): Boolean =
        Signature.getInstance("SHA256withECDSA").apply {
            initVerify(key)
            update(text)
        }.verify(sig)

    @Test
    fun theVectorsTextIsOurs() {
        for (c in cases()) {
            val text = KeyProof.text(c.getString("purpose"), c.getLong("window"), c.getLong("key_id"))
            assertEquals(c.getString("note"), c.getString("text"), text)
            assertEquals(c.getString("note"), c.getString("text_hex"), text.toByteArray(Charsets.UTF_8).joinToString("") { "%02x".format(it) })
        }
    }

    @Test
    fun theVectorsSignaturesVerifyWithItsPublicKey() {
        val key = vectorKey()
        for (c in cases()) {
            val ok = verifies(key, c.getString("text").toByteArray(Charsets.UTF_8), b64.decode(c.getString("signature")))
            assertTrue(c.getString("note"), ok)
            // another window's text is not what it signed
            val other = KeyProof.text(c.getString("purpose"), c.getLong("window") + 1, c.getLong("key_id"))
            assertFalse(c.getString("note"), verifies(key, other.toByteArray(Charsets.UTF_8), b64.decode(c.getString("signature"))))
        }
    }

    @Test
    fun theVectorsWindowsAndHeadersAreOurs() {
        for (c in cases()) {
            val t = c.getLong("time")
            val d = c.getLong("correction")
            assertEquals(c.getString("note"), c.getLong("window"), KeyProof.window(t))
            assertEquals(c.getString("note"), c.getString("header"), KeyProof.format(t, d, c.getLong("window"), c.getString("signature")))
        }
    }

    @Test
    fun theHeaderOfAProofIsTheVectorsWhenTheClockIsTheVectors() {
        // the phone's clock d seconds ahead of the server, learnt from an answer's Date: t and d come out as the vector's
        for (c in cases()) {
            val t = c.getLong("time")
            val d = c.getLong("correction")
            val phoneMs = (t + d) * 1000 + 250
            val keys = object : BindSource {
                override fun make(alias: String) = ByteArray(0)

                override fun has(alias: String) = true

                override fun sign(alias: String, data: ByteArray): ByteArray {
                    assertEquals(c.getString("text"), String(data, Charsets.UTF_8))
                    return b64.decode(c.getString("signature"))
                }

                override fun delete(alias: String) = Unit
            }
            val proof = KeyProof(keys) { phoneMs }
            proof.note(base, t * 1000)
            val keyId = c.getLong("key_id")
            val header = if (c.getString("purpose") == KeyProof.MAKE) proof.make("massimo.bind.x", base) else proof.header("massimo.bind.x", base, keyId)
            assertEquals(c.getString("note"), c.getString("header"), header)
        }
    }

    @Test
    fun theWindowsEdges() {
        // (t - 30) mod 30 is 0 at the first second of a window and 29 at its last
        assertEquals(59900000L, KeyProof.window(1797000030))
        assertEquals(59900000L, KeyProof.window(1797000059))
        assertEquals(59900001L, KeyProof.window(1797000060))
        assertEquals(59899999L, KeyProof.window(1797000029))
        // floor division for negatives
        assertEquals(-1L, KeyProof.window(0))
        assertEquals(-1L, KeyProof.window(29))
        assertEquals(0L, KeyProof.window(30))
        assertEquals(-2L, KeyProof.window(-1))
        assertEquals(-2L, KeyProof.window(-30))
        assertEquals(-3L, KeyProof.window(-31))
    }

    @Test
    fun aSignatureWeMakeVerifiesWithTheKeyWeMadeAndIsKeptPerWindow() {
        val keys = JvmBindKeys()
        val alias = BindKey.alias("0123456789abcdef01234567")
        val spki = keys.make(alias)
        assertTrue(spki.isNotEmpty())
        var now = 1_797_000_030_000L // the first second of a window, the phone's clock right
        val proof = KeyProof(keys) { now }
        val first = proof.header(alias, base, 42)
        val m = Regex("""t=(\d+), d=(-?\d+), w=(\d+), s=([A-Za-z0-9_-]+)""").matchEntire(first)!!
        assertEquals("1797000030", m.groupValues[1])
        assertEquals("0", m.groupValues[2])
        assertEquals("59900000", m.groupValues[3])
        assertTrue(verifies(keys.public(alias), KeyProof.text("request", 59900000, 42).toByteArray(Charsets.UTF_8), b64.decode(m.groupValues[4])))
        // every request of the window reuses the one signature, with its own time
        now += 29_000
        val last = proof.header(alias, base, 42)
        assertEquals(1, keys.signed)
        assertTrue(last, last.startsWith("t=1797000059, d=0, w=59900000, s=" + m.groupValues[4]))
        // the next window signs anew
        now += 1_000
        proof.header(alias, base, 42)
        assertEquals(2, keys.signed)
        // a make proof is its own: key id 0, and never kept for the requests
        val make = proof.make(alias, base)
        val mm = Regex("""t=\d+, d=-?\d+, w=(\d+), s=([A-Za-z0-9_-]+)""").matchEntire(make)!!
        assertTrue(verifies(keys.public(alias), KeyProof.text("make", mm.groupValues[1].toLong(), 0).toByteArray(Charsets.UTF_8), b64.decode(mm.groupValues[2])))
        assertFalse(verifies(keys.public(alias), KeyProof.text("request", mm.groupValues[1].toLong(), 0).toByteArray(Charsets.UTF_8), b64.decode(mm.groupValues[2])))
    }

    @Test
    fun theServersClockIsLearntPerServerFromItsDate() {
        var now = 1_797_000_100_000L
        val proof = KeyProof(JvmBindKeys()) { now }
        assertEquals("a server not heard yet is read by the phone's own clock", 1_797_000_100L, proof.t(base))
        // the server's clock 90 s behind the phone's
        proof.note(base, 1_797_000_010_000L)
        assertEquals(1_797_000_010L, proof.t(base))
        now += 5_000
        assertEquals("the difference is kept, and time goes on", 1_797_000_015L, proof.t(base))
        assertEquals("another server's clock is not this one's", 1_797_000_105L, proof.t("http://192.0.2.11:8099/"))
        // the same server at another address of its own path shares the origin's difference
        assertEquals(1_797_000_015L, proof.t("http://192.0.2.10:8099/massimo/"))
        // the phone clock ahead by 95 s reads in d with its sign: the phone's clock less the server's
        val keys = JvmBindKeys()
        val alias = BindKey.alias("0123456789abcdef01234567")
        keys.make(alias)
        val p2 = KeyProof(keys) { now }
        p2.note(base, 1_797_000_010_000L)
        assertTrue(p2.header(alias, base, 1).startsWith("t=1797000010, d=95, "))
    }
}
