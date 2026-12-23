// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.io.IOException

/**
 * BoundLockedTest: a Keystore that does not give a signature now (the phone locked, the Keystore busy) is no proof the
 * signing key is gone: the request fails as a broken connection does, the login and its key stay (AP MobileApp v1.7,
 * Block 22, M1); only a key gone for good, no such alias or a key the phone took back, is BindGone (D153-C).
 */
class BoundLockedTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val inner = JvmBindKeys()

    // locked says the Keystore fails to sign as an Android 9 phone locked does
    private var locked = false
    private val keys = object : BindSource by inner {
        override fun sign(alias: String, data: ByteArray): ByteArray {
            if (locked) throw BindUnavailable(java.security.InvalidKeyException("user not authenticated"))
            return inner.sign(alias, data)
        }
    }
    private val base = "http://192.0.2.10:8099/"
    private val fp = Fingerprint.of(byteArrayOf(1, 2, 3))
    private val secret = LoginSecret("k".repeat(64), 7)

    private fun setup(): Triple<LoginProofs, LoginStore, String> {
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", base))
        val logins = LoginStore(File(tmp.root, "logins.json"))
        val jk = JvmKeys()
        logins.put(s.id, LoginStore.seal(jk.encrypter(LoginKey.alias(s.id)), secret, s.id, "node-a", fp, "anna", byApp = true, bound = true))
        inner.make(BindKey.alias(s.id))
        return Triple(LoginProofs(servers, logins, KeyProof(keys) { 1_797_000_030_000L }, keys), logins, s.id)
    }

    @Test
    fun aLockedPhoneFailsTheRequestAndKeepsTheLoginAndItsKey() {
        val (proofs, logins, id) = setup()
        assertNotNull("signs while unlocked", proofs.header("", base))
        locked = true
        // another window, so that no kept signature serves
        val later = KeyProof(keys) { 1_797_000_090_000L }
        val lockedProofs = LoginProofs(ServerStore(File(tmp.root, "servers.json")), logins, later, keys)
        try {
            lockedProofs.header("", base)
            fail("a locked phone signs nothing")
        } catch (e: BindGone) {
            fail("a locked phone is no gone key: $e")
        } catch (e: BindUnavailable) {
            assertTrue("a failure like a broken connection", e is IOException)
        }
        assertNotNull("the login stays", logins.get(id))
        assertTrue("and its key", inner.has(BindKey.alias(id)))
        locked = false
        assertNotNull("signs again once unlocked", lockedProofs.header("", base))
    }

    @Test
    fun theProofForThePageFailsAsUnavailableNotAsGone() {
        val (_, _, id) = setup()
        locked = true
        try {
            KeyProof(keys) { 1_797_000_030_000L }.page(BindKey.alias(id), base, 7)
            fail("a locked phone signs nothing")
        } catch (e: KeyInvalidated) {
            fail("a locked phone is no gone key")
        } catch (e: BindUnavailable) {
            // the call fails, the login stays
        }
    }

    @Test
    fun aKeyGoneForGoodIsGone() {
        val (proofs, _, id) = setup()
        inner.delete(BindKey.alias(id))
        try {
            proofs.header("", base)
            fail("no key, no signature")
        } catch (e: BindGone) {
            assertEquals(false, inner.has(BindKey.alias(id)))
        }
        assertFalse(locked)
    }

    @Test
    fun anUnrecoverableKeyIsGoneOnlyWithoutACauseOrWithAPermanentOne() {
        // the Keystore's mapping (BindKey.goneFor): a transient failure that surfaces as an UnrecoverableKeyException,
        // its cause the failure, is no proof the key is gone (Android 12 and later)
        assertTrue("no cause: gone", BindKey.goneFor(java.security.UnrecoverableKeyException("key not found")))
        val transient = java.security.UnrecoverableKeyException("keystore2 failed").apply { initCause(IllegalStateException("busy")) }
        assertFalse("a cause that is a failure: the login stays", BindKey.goneFor(transient))
    }
}
