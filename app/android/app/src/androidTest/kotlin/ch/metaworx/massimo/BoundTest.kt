// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.security.KeyStore
import java.security.PrivateKey

/**
 * Sessions bound to the phone (AP MobileApp v1.7, Block 22; D147-E, D150-F,
 * D153-C, D155-C, D161-C), read back from the server: a kept login binds its
 * key to a Keystore key pair of the phone's; every request of the page and
 * the adapter carries the phone's signature; a session copied off the phone
 * is refused without it, and the key's row says so; a signing key the
 * phone no longer gives turns the login off; a login kept before binding
 * asks the password once and is replaced by a bound one, the old key
 * revoked; and the phone's clock, which the signer is given an offset of
 * here, is corrected from the server's Date. A login kept bound, at the
 * sign-in or by Store login, holds a session of its key, the password's
 * signed out (D165-A); a password's session signed in at the card beside
 * it is owed that trade (D168-A), which the next tap makes, behind the
 * login's prompt (D166-A).
 */
@RunWith(AndroidJUnit4::class)
class BoundTest : EmulatorTest() {
    private val process get() = Rig.app.applicationContext as MassimoApp

    @After
    fun rightClock() {
        process.keyProof.skewMs = 0
    }

    private fun keys(h: Host): JSONArray = JSONArray(h.get("api/v1/users/${Rig.user}/tokens", Rig.auditKey).second)

    private fun keyRow(h: Host, id: Long) = (0 until keys(h).length()).map { keys(h).getJSONObject(it) }.firstOrNull { it.getLong("id") == id }

    private fun keystore(): KeyStore = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

    @Test
    fun aKeptLoginIsBoundToAKeystoreKeyOfThePhone() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        assertTrue("the list says the login is bound: ${server(id)}", server(id).getBoolean("login_bound"))
        val k = keystore().getKey(BindKey.alias(id), null) as? PrivateKey ?: return fail("no signing key under ${BindKey.alias(id)}")
        assertEquals("a key of the elliptic curve", "EC", k.algorithm)
        val row = keyRow(h, key) ?: return fail("no key $key at the server")
        assertTrue("the server shows the key bound: $row", row.optBoolean("bound"))
    }

    @Test
    fun aSessionCopiedOffThePhoneIsRefusedWithoutTheSignatureAndTheRowSaysSo() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t)
        tap(id)
        Prompt.pass(Prompt.login(A)) // a session from the bound key
        signedIn(t)
        // the page works with the header it adds: a request of its own has been let in
        val token = page.run("return await massimo.token();", "the page's session") as? String ?: return fail("the page holds no session")
        assertEquals("the copy, without the phone's signature, is refused", 401, h.status(token))
        Wait.until("the key's row says a request was refused") { keyRow(h, key)?.optString("refused_at").orEmpty().isNotEmpty() }
        val row = keyRow(h, key)!!
        assertTrue("from an address: $row", row.optString("refused_from").isNotEmpty())
        // and the page itself goes on
        page.waitFor("state.me && state.me.user", "the page still signed in")
    }

    @Test
    fun aLoginKeptAtTheSignInHoldsASessionOfItsKeyAndThePasswordsIsSignedOut() {
        // D165-A, the phone check's F51: the password's session the login was kept with is traded for one made from the
        // bound key, which the page takes, and the password's is signed out; a copy of what the page holds is worth nothing
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val mark = h.mark()
        tap(id)
        signIn(t, A, keep = true)
        val token = page.run("return await massimo.token();", "the app's session") as? String ?: return fail("the app holds no session")
        assertEquals("the page holds the app's session", true, page.run("return state.token === await massimo.token();", "the page's session and the app's"))
        toList()
        val key = server(id).optLong("login_key")
        assertTrue("the kept login's key has no id", key > 0)
        assertEquals("a copy, without the phone's signature, is refused", 401, h.status(token))
        val (code, body) = h.get("api/v1/me", token, process.keyProof.header(BindKey.alias(id), t.url, key))
        assertEquals("with the phone's signature it answers", 200, code)
        val session = JSONObject(body).getJSONObject("token")
        assertEquals("a session of the bound key", key, session.optLong("key_id"))
        Wait.until("the password's session signed out") {
            h.since(mark).any { it.action == "logout" && it.result == "ok" && it.tokenId > 0 && it.tokenId != session.getLong("id") }
        }
    }

    @Test
    fun storeLoginHoldsASessionOfItsKeyAndThePasswordsIsSignedOut() {
        // D165-A: Store login, where no page holds the session, has the app take the bound key's session itself
        val t = Rig.b
        val h = Host(t)
        val id = add(t, B)
        tap(id)
        signIn(t, B, keep = false)
        val password = page.run("return await massimo.token();", "the password's session") as? String ?: return fail("the app holds no session")
        toList()
        openSettings(id)
        section(id, "login")
        val store = row(id) + " .server-store-login"
        page.waitFor("!!document.querySelector(${q(store)}) && !document.querySelector(${q(store)}).disabled", "Store login, on")
        page.click(store)
        Prompt.pass(Prompt.keep(B))
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}).login", "the login kept")
        assertTrue("the login is bound: ${server(id)}", server(id).getBoolean("login_bound"))
        val key = server(id).optLong("login_key")
        assertTrue("the kept login's key has no id", key > 0)
        Wait.until("the password's session ended at the server") { h.status(password) == 401 }
        // the page opened again with the session held: the key's
        tap(id)
        signedIn(t)
        val token = page.run("return await massimo.token();", "the page's session") as? String ?: return fail("the page holds no session")
        assertNotEquals("a new session", password, token)
        assertEquals("a copy, without the phone's signature, is refused", 401, h.status(token))
        val (code, body) = h.get("api/v1/me", token, process.keyProof.header(BindKey.alias(id), t.url, key))
        assertEquals("with the phone's signature it answers", 200, code)
        assertEquals("a session of the bound key", key, JSONObject(body).getJSONObject("token").optLong("key_id"))
    }

    @Test
    fun aPasswordsSignInAtTheCardBesideABoundLoginIsTradedAtTheNextTap() {
        // D168-A: the prompt cancelled, the password's sign-in at the card without keeping a login holds an unbound session
        // beside the login kept bound, noted as owed the trade once the page hands it in and its check names the login's
        // user (D169-C); then, as D166-A has it, a tap asks for the fingerprint, whatever the ask; cancelled, the card
        // opens and the session stays owed; passed, the page opens with the key's session and the password's is signed out
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t)
        tap(id)
        Prompt.cancel(Prompt.login(A))
        cardWithFingerprint(t)
        signIn(t, A, keep = false)
        val password = page.run("return await massimo.token();", "the password's session") as? String ?: return fail("the app holds no session")
        Wait.until("the password's session owed the trade") { process.servers.get(id)?.untraded == key }
        toList()
        tap(id)
        Prompt.cancel(Prompt.login(A))
        cardWithFingerprint(t)
        assertEquals("cancelled: still owed", key, process.servers.get(id)?.untraded)
        assertEquals("and the password's session not ended", 200, h.status(password))
        toList()
        tap(id)
        Prompt.pass(Prompt.login(A))
        signedIn(t)
        val token = page.run("return await massimo.token();", "the page's session") as? String ?: return fail("the page holds no session")
        assertNotEquals("a new session", password, token)
        assertEquals("a copy, without the phone's signature, is refused", 401, h.status(token))
        val (code, body) = h.get("api/v1/me", token, process.keyProof.header(BindKey.alias(id), t.url, key))
        assertEquals("with the phone's signature it answers", 200, code)
        assertEquals("a session of the bound key", key, JSONObject(body).getJSONObject("token").optLong("key_id"))
        Wait.until("the password's session ended at the server") { h.status(password) == 401 }
        assertEquals("owed no more", 0L, process.servers.get(id)?.untraded)
    }

    @Test
    fun aSigningKeyThePhoneNoLongerGivesTurnsTheLoginOffAndItsKeyIsEndedByItsCode() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t)
        val mark = h.mark()
        keystore().deleteEntry(BindKey.alias(id)) // as the phone takes it back with its screen lock
        reloadList()
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}) && !conn.servers.find((s) => s.id === ${q(id)}).login", "the login turned off")
        Prompt.none(NO_MORE_MS)
        // reached again, the server takes the key's revoke code
        reloadList()
        ready(id)
        h.revokedByCode(mark, key)
    }

    @Test
    fun aPhoneWhoseClockIsOffIsCorrectedFromTheServersDate() {
        val t = Rig.a
        val id = add(t, A)
        keepLogin(t, A, id)
        signOut(id, t)
        // the signer's clock 3 minutes ahead; what it learnt of the server's clock forgotten
        process.keyProof.forget(t.url)
        process.keyProof.skewMs = 180_000
        tap(id)
        Prompt.pass(Prompt.login(A))
        signedIn(t) // the 401 clock_off corrected from its Date and sent once more, by the adapter and by the page
        val off = process.keyProof.offsetMs(t.url)
        assertTrue("the difference learnt is the skew, not 0: $off", off < -170_000 && off > -190_000)
    }

    @Test
    fun aLoginKeptBeforeBindingAsksThePasswordOnceAndIsReplacedByABoundOne() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val old = keepLogin(t, A, id)
        signOut(id, t) // no session held: with one, the tap would open the page signed in and the card would not show
        // the login as one kept before the update: not bound, its signing key not made
        val logins = LoginStore(File(Rig.app.filesDir, "logins.json"))
        logins.put(id, logins.get(id)!!.copy(bound = false))
        keystore().deleteEntry(BindKey.alias(id))
        reloadList()
        assertFalse("the list says the login is not bound", server(id).getBoolean("login_bound"))
        val mark = h.mark()
        tap(id)
        card(t) // the card, no prompt: the password asked once
        Prompt.none(NO_MORE_MS)
        page.waitFor("document.getElementById('login-keep').checked", "the switch that keeps the login, on by itself")
        // signed in with the switch on as it is: its prompt follows the submit, as signIn(keep = true) has it
        page.eval(
            "document.getElementById('login-user').value = ${q(Rig.user)}; document.getElementById('login-password').value = ${q(Rig.password)}; " +
                "document.getElementById('login-form').requestSubmit(); 1",
            "the sign-in form's submit",
        )
        Prompt.pass(Prompt.keep(A))
        signedIn(t)
        toList()
        val s = server(id)
        assertTrue("the login is bound now: $s", s.getBoolean("login_bound"))
        assertNotEquals("a new key", old, s.getLong("login_key"))
        h.revokedByCode(mark, old) // the old key ended by its revoke code, which needs no session
    }

    @Test
    fun aRebindWithTheSwitchOffTurnsTheOldLoginOffAndEndsItsKeyByItsCode() {
        // D155-C: the card's keep switch off, login.off end to end: nothing kept, the old key revoked by its code
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val old = keepLogin(t, A, id)
        signOut(id, t)
        val logins = LoginStore(File(Rig.app.filesDir, "logins.json"))
        logins.put(id, logins.get(id)!!.copy(bound = false))
        keystore().deleteEntry(BindKey.alias(id))
        reloadList()
        val mark = h.mark()
        tap(id)
        card(t)
        page.waitFor("document.getElementById('login-keep').checked", "the switch that keeps the login, on by itself")
        page.click("#login-keep-row .slider")
        page.waitFor("!document.getElementById('login-keep').checked", "the switch off")
        page.eval(
            "document.getElementById('login-user').value = ${q(Rig.user)}; document.getElementById('login-password').value = ${q(Rig.password)}; " +
                "document.getElementById('login-form').requestSubmit(); 1",
            "the sign-in form's submit",
        )
        signedIn(t) // no prompt: nothing is kept
        Prompt.none(NO_MORE_MS)
        toList()
        page.waitFor("!conn.servers.find((s) => s.id === ${q(id)}).login", "the old login turned off")
        h.revokedByCode(mark, old)
    }
}
