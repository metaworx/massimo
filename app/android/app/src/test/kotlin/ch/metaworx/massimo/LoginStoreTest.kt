// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.security.GeneralSecurityException

class LoginStoreTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val fp = Fingerprint.of(byteArrayOf(1, 2, 3))
    private val secret = LoginSecret("k".repeat(64), 7)

    // The Keystore alias of a login kept before the app key, of a server's id.
    private val alias = LoginKey.alias("0123456789abcdef01234567")

    @Test
    fun sealedKeptAndOpened() {
        val keys = JvmKeys()
        val st = LoginStore(File(tmp.root, "logins.json"))
        assertNull(st.get("s1"))
        assertEquals("", st.user("s1"))
        val kept = LoginStore.seal(keys.encrypter(alias), secret, "s1", "node-a", fp, "anna")
        assertFalse(String(kept.sealed, Charsets.ISO_8859_1).contains(secret.key))
        st.put("s1", kept)
        // Another store over the same file reads what was kept.
        val again = LoginStore(File(tmp.root, "logins.json")).get("s1")!!
        assertEquals(kept, again)
        assertEquals("anna", st.user("s1"))
        assertEquals(listOf("s1"), st.ids())
        assertEquals(secret, LoginStore.open(keys.decrypter(alias, again.iv), again, "s1"))
        assertFalse(st.get("s1").toString().contains(secret.key))
        // The key's row in clear beside it, for Turn off with a session (contract version 3).
        assertEquals(7L, again.keyId)
        assertTrue(File(tmp.root, "logins.json").readText().contains("\"key_id\":7"))
        // Sealed by a key of its own: a login kept before the app key.
        assertFalse(again.byApp)
        assertFalse(File(tmp.root, "logins.json").readText().contains("\"app\""))
    }

    @Test
    fun theAppKeyIsKeptBesideTheLoginsAndNoneOfThem() {
        val file = File(tmp.root, "logins.json")
        val st = LoginStore(file)
        assertNull(st.appKey())
        val sealed = SealedKey(byteArrayOf(1, 2, 3), byteArrayOf(4, 5, 6))
        st.putAppKey(sealed)
        val kept = LoginStore.seal(JvmKeys().encrypter("x"), secret, "s1", "", "", "anna", byApp = true)
        st.put("s1", kept)
        val again = LoginStore(file)
        assertEquals(sealed, again.appKey())
        assertEquals("a login under the app key says so", kept, again.get("s1"))
        assertTrue(again.get("s1")!!.byApp)
        assertTrue(file.readText().contains("\"app\":true"))
        assertEquals("the app key is no server's login", listOf("s1"), again.ids())
        assertNull(again.get(LoginStore.APP))
        assertFalse(again.forget(LoginStore.APP))
        assertEquals(sealed, again.appKey())
        // Forgetting the logins leaves it; forgetting it leaves them.
        assertTrue(again.forget("s1"))
        assertEquals(sealed, again.appKey())
        again.put("s1", kept)
        again.forgetAppKey()
        assertNull(again.appKey())
        assertEquals(kept, again.get("s1"))
    }

    @Test
    fun aLoginKeptBeforeVersionThreeHasNoKeyId() {
        val keys = JvmKeys()
        val kept = LoginStore.seal(keys.encrypter(alias), secret, "s1", "", "", "anna")
        val st = LoginStore(File(tmp.root, "logins.json"))
        st.put("s1", kept.copy(keyId = 0))
        val file = File(tmp.root, "logins.json")
        file.writeText(file.readText().replace(",\"key_id\":0", "").replace("\"key_id\":0,", ""))
        assertFalse(file.readText().contains("key_id"))
        assertEquals(0L, st.get("s1")!!.keyId)
    }

    @Test
    fun opensForNothingElse() {
        val keys = JvmKeys()
        val kept = LoginStore.seal(keys.encrypter(alias), secret, "s1", "node-a", fp, "anna")
        // Another server, node, fingerprint or user: the seal does not open.
        for (bad in listOf(
            "s2" to kept,
            "s1" to kept.copy(node = "node-b"),
            "s1" to kept.copy(fp = Fingerprint.of(byteArrayOf(9))),
            "s1" to kept.copy(user = "bob"),
        )) {
            try {
                LoginStore.open(keys.decrypter(alias, kept.iv), bad.second, bad.first)
                fail("opened for $bad")
            } catch (e: GeneralSecurityException) {
                // refused
            }
        }
    }

    @Test
    fun forgetOneAndAll() {
        val keys = JvmKeys()
        val st = LoginStore(File(tmp.root, "logins.json"))
        for (id in listOf("s1", "s2")) st.put(id, LoginStore.seal(keys.encrypter(alias), secret, id, "", "", "anna"))
        assertTrue(st.forget("s1"))
        assertFalse(st.forget("s1"))
        assertNull(st.get("s1"))
        assertEquals(listOf("s2"), st.ids())
        // A file the app cannot read is none.
        File(tmp.root, "logins.json").writeText("{not json")
        assertTrue(LoginStore(File(tmp.root, "logins.json")).ids().isEmpty())
    }

    @Test
    fun aKeyTakenBackOpensNothing() {
        val keys = JvmKeys()
        val kept = LoginStore.seal(keys.encrypter(alias), secret, "s1", "", "", "anna")
        keys.delete(alias)
        try {
            keys.decrypter(alias, kept.iv)
            fail("a deleted key opened")
        } catch (e: KeyInvalidated) {
            // the login is forgotten
        }
    }

    @Test
    fun theKeysCodeIsKeptBesideItsId() {
        // D112-A: written at the key's making, in clear as the id is; a login kept before version 6 takes it at its unseal
        val keys = JvmKeys()
        val st = LoginStore(File(tmp.root, "logins.json"))
        val kept = LoginStore.seal(keys.encrypter(alias), secret, "s1", "node-a", fp, "anna")
        assertEquals(RevokeCode.of(secret.key), kept.code)
        st.put("s1", kept)
        assertEquals(RevokeCode.of(secret.key), LoginStore(File(tmp.root, "logins.json")).get("s1")!!.code)
        assertFalse(File(tmp.root, "logins.json").readText().contains(secret.key))
        val before = kept.copy(code = "")
        st.put("s2", before)
        assertTrue(st.setCode("s2", before, RevokeCode.of(secret.key)))
        assertEquals(RevokeCode.of(secret.key), st.get("s2")!!.code)
        assertFalse("not a login kept meanwhile", st.setCode("s2", before.copy(user = "bob"), RevokeCode.of("other")))
        assertEquals(RevokeCode.of(secret.key), st.get("s2")!!.code)
    }

    @Test
    fun aBoundLoginIsKeptBoundAndOneKeptBeforeIsNot() {
        // AP MobileApp v1.7, Block 22: the login says in clear that its key is bound to the phone's signing key
        val keys = JvmKeys()
        val st = LoginStore(File(tmp.root, "logins.json"))
        val bound = LoginStore.seal(keys.encrypter(alias), secret, "s1", "node-a", fp, "anna", bound = true)
        val before = LoginStore.seal(keys.encrypter(alias), secret, "s2", "node-a", fp, "anna")
        assertTrue(bound.bound)
        assertFalse(before.bound)
        st.put("s1", bound)
        st.put("s2", before)
        val again = LoginStore(File(tmp.root, "logins.json"))
        assertTrue(again.get("s1")!!.bound)
        assertFalse("a login kept before binding reads as not bound", again.get("s2")!!.bound)
        assertFalse("bound is part of what a login is", bound == bound.copy(bound = false))
    }

    @Test
    fun aServersJsonSaysWhetherItsLoginIsBound() {
        val s = Server("s1", "Home", "node-a", "http://192.0.2.10:8099/", "", "", Server.ASK_START, false)
        assertTrue(s.toJson("anna", null, 7, true).getBoolean("login_bound"))
        assertFalse(s.toJson("anna", null, 7, false).getBoolean("login_bound"))
        assertFalse("no login, nothing bound", s.toJson("", null, 0, true).getBoolean("login_bound"))
        assertFalse("not in the file's copy of the server", s.fileJson().has("login_bound"))
    }

    @Test
    fun theProofsOfALoginAreItsKeysAndOnlyWhereBound() {
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", "http://192.0.2.10:8099/"))
        val logins = LoginStore(File(tmp.root, "logins.json"))
        val keys = JvmBindKeys()
        val proofs = LoginProofs(servers, logins, KeyProof(keys) { 1_797_000_030_000L }, keys)
        val jk = JvmKeys()
        // none kept, none bound
        assertNull(proofs.header(s.id, "http://192.0.2.10:8099/"))
        logins.put(s.id, LoginStore.seal(jk.encrypter(alias), secret, s.id, "node-a", fp, "anna", byApp = true))
        assertNull("kept before binding: no header", proofs.header(s.id, "http://192.0.2.10:8099/"))
        logins.put(s.id, LoginStore.seal(jk.encrypter(alias), secret, s.id, "node-a", fp, "anna", byApp = true, bound = true))
        try {
            proofs.header(s.id, "http://192.0.2.10:8099/")
            fail("the signing key is not given yet")
        } catch (e: BindGone) {
            // D153-C
        }
        keys.make(BindKey.alias(s.id))
        assertTrue(proofs.header(s.id, "http://192.0.2.10:8099/")!!.startsWith("t=1797000030, d=0, w=59900000, s="))
        assertNull("another address is no server's", proofs.header("", "http://192.0.2.99:8099/"))
    }

    // Two servers can have one address, two sites' home networks among them: a request carries the proof of the server
    // it is for.
    @Test
    fun aRequestIsSignedForTheServerItIsFor() {
        val site = com.sun.net.httpserver.HttpServer.create(java.net.InetSocketAddress("127.0.0.1", 0), 0)
        site.createContext("/") { e ->
            val body = """{"user": {"name": "anna"}}""".toByteArray()
            e.sendResponseHeaders(200, body.size.toLong())
            e.responseBody.use { it.write(body) }
        }
        site.start()
        try {
            val base = "http://127.0.0.1:${site.address.port}/"
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val logins = LoginStore(File(tmp.root, "logins.json"))
            val inner = JvmBindKeys()
            val signed = mutableListOf<String>()
            val keys = object : BindSource by inner {
                override fun sign(alias: String, data: ByteArray): ByteArray {
                    signed.add(alias)
                    return inner.sign(alias, data)
                }
            }
            val jk = JvmKeys()
            val (first, second) = listOf("a", "b").map { name ->
                val s = servers.save(org.json.JSONObject().put("name", name).put("node", "node-$name").put("lan", base))
                logins.put(s.id, LoginStore.seal(jk.encrypter(LoginKey.alias(s.id)), secret, s.id, "node-$name", fp, "anna", byApp = true, bound = true))
                inner.make(BindKey.alias(s.id))
                servers.get(s.id)!!
            }
            val proofs = LoginProofs(servers, logins, KeyProof(keys) { 1_797_000_030_000L }, keys)
            val api = ServerApi("Massimo/test", proofs = proofs, keyOver = { true })
            api.me(base, second.pin, "token")
            assertEquals(listOf(BindKey.alias(second.id)), signed)
            api.me(base, first.pin, "token")
            assertEquals(BindKey.alias(first.id), signed.last())
        } finally {
            site.stop(0)
        }
    }
}
