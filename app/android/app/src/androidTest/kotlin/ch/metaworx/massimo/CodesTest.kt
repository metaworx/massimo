// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/**
 * The revoke codes (AP MobileApp, Block 21; F43, F44, F47; D102-A, D103-A,
 * D112-A), each read back from the server's audit, where a revoke by code
 * is a row without a user (`token.revoke_code`): a session the process
 * forgot, a key and a session Forget login left, a session Sign out left, and
 * Remove's, each ended by its code at the next contact. A server that does
 * not answer is one whose address the app holds closed, the rig's serve
 * running on: the instrumentation runs in the app's process, which no
 * test can end and go on, and nothing stops the host's serve. D103-A's
 * case keeps a login as one kept before version 6, without a code, so that
 * the next sign-in revokes its key left and My profile's toast says so;
 * one with its code is taken at the probe, and no toast shows. A server
 * removed while it did not answer and added again with its node takes its
 * codes back (Block 20, D117-A), which the next contact posts.
 */
@RunWith(AndroidJUnit4::class)
class CodesTest : EmulatorTest() {
    @Test
    fun aSessionTheProcessForgotIsEndedByItsCode() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A) // asked at each start: the session in memory
        tap(id)
        signIn(t, A, keep = true)
        val token = token()
        toList()
        // the bound key's session, which the keeping holds since D165-A: read with the phone's signature
        val key = server(id).optLong("login_key")
        val session = h.sessionId(token, (Rig.app.applicationContext as MassimoApp).keyProof.header(BindKey.alias(id), t.url, key))
        val mark = h.mark()
        // the process's end, as a swipe from the recent apps: the memory gone, the record left
        (Rig.app.applicationContext as MassimoApp).exit()
        // the start opens the server, the first added, at start (D43-A), which posts its codes
        relaunch()
        h.revokedByCode(mark, session)
        assertFalse("the session still valid at the server", h.listed(session))
    }

    @Test
    fun turnOffWhileTheServerIsDownLeavesCodesTheNextContactTakes() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t)
        tap(id)
        Prompt.pass(Prompt.login(A)) // a fingerprint tap's session, checked at once (F43)
        signedIn(t)
        val token = token()
        // the session of a key bound to the phone: read with the phone's signature, by the key's id (AP MobileApp v1.7, Block 22)
        val session = h.sessionId(token, (Rig.app.applicationContext as MassimoApp).keyProof.header(BindKey.alias(id), t.url, key))
        toList()
        down(id)
        settings(id)
        section(id, "login")
        page.click(row(id) + " .server-login-off")
        confirm()
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}) && !conn.servers.find((s) => s.id === ${q(id)}).login && !document.querySelector('.float.confirm-box')", "the login forgotten, its question gone")
        page.waitFor("!!document.getElementById('toast') && !document.getElementById('toast').classList.contains('hidden')", "Forget login's toast")
        val mark = h.mark()
        up(id, t)
        // the key's code first, which ends the key's session with it; the session's then matches nothing
        h.revokedByCode(mark, key)
        // Forget login took the signing key with the login, so the session is read in the user's list, not by a request of its own
        assertFalse("the session made from the key still valid", h.listed(session))
    }

    @Test
    fun signOutWhileTheServerIsDownIsEndedByItsCode() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        val token = token()
        val session = h.sessionId(token)
        toList()
        down(id)
        val res = page.run("return await massimo.signOut(${q(id)}, '');", "Sign out while the server does not answer") as JSONObject
        assertTrue("its code waits: $res", res.optBoolean("pending"))
        val mark = h.mark()
        up(id, t)
        h.revokedByCode(mark, session)
        assertEquals(401, h.status(token))
    }

    @Test
    fun removeWhileTheServerIsDownEndsItsSessionWhereItIsFoundAgain() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        val token = token()
        val session = h.sessionId(token)
        toList()
        down(id)
        val res = page.run("return await massimo.remove(${q(id)}, '');", "Remove while the server does not answer") as JSONObject
        assertTrue("its codes wait: $res", res.optBoolean("pending"))
        // the server found again at its address: gone.json named the closed one
        val gone = File(Rig.app.filesDir, "gone.json")
        val a = JSONArray(gone.readText())
        a.getJSONObject(0).put("lan", t.url)
        gone.writeText(a.toString())
        val mark = h.mark()
        relaunch()
        list() // the list shown posts a removed server's codes
        h.revokedByCode(mark, session)
        assertEquals(401, h.status(token))
    }

    @Test
    fun aServerAddedAgainWithItsNodeTakesItsCodesBack() {
        // D117-A: Remove while the server does not answer keeps the session's code in gone.json; the server added again
        // with its node takes it back into its entry once its certificate is trusted and the CA it held pinned (D39-D),
        // which shows it waiting, gone.json drops it, and the next contact ends the session by its code
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        val token = token()
        val session = h.sessionId(token)
        toList()
        down(id)
        val res = page.run("return await massimo.remove(${q(id)}, '');", "Remove while the server does not answer") as JSONObject
        assertTrue("its codes wait: $res", res.optBoolean("pending"))
        val gone = File(Rig.app.filesDir, "gone.json")
        assertTrue("kept in gone.json", gone.isFile)
        val mark = h.mark()
        // added again as the Add card adds it, with the node the probe finds
        val again = page.run(
            """
            const [r] = (await massimo.probe([${q(t.url)}], ${q(t.fp)})) || [];
            if (!r || !r.ok || !r.node) throw new Error("the probe found " + JSON.stringify(r));
            return await massimo.save({ name: ${q(A)}, node: r.node, lan: ${q(t.url)}, remote: "", fp: "", ask: "start", push: false, start: false });
            """.trimIndent(),
            "adding $A again",
        ) as JSONObject
        // the removed server held a CA: a server saved with none yet is not it, and takes nothing back (D39-D)
        assertEquals("nothing taken back before the CA is pinned: $again", 0, again.getJSONArray("unended").length())
        assertTrue("gone.json still holds the code", gone.isFile)
        // the Add card's next step: the certificate trusted, which pins the CA the removed server held, and takes the code back
        page.run("await massimo.trust(${q(again.getString("id"))}, ${q(t.fp)}); return 1;", "trusting $A again")
        val back = (0 until servers().length()).map { servers().getJSONObject(it) }.single { it.getString("id") == again.getString("id") }
        val left = back.getJSONArray("unended")
        assertTrue(
            "the session taken back, waiting: $back",
            (0 until left.length()).any { left.getJSONObject(it).optLong("id") == session && left.getJSONObject(it).optBoolean("pending") },
        )
        assertFalse("gone.json still holds it", gone.isFile)
        reloadList() // the list's probe finds it, and its check posts the codes first
        h.revokedByCode(mark, session)
        assertEquals(401, h.status(token))
    }

    @Test
    fun aKeyLeftWithoutItsCodeIsRevokedAtTheSignInAndSaidSo() {
        // D103-A: a login kept before version 6, its record without a code
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        stripCode(id)
        signOut(id, t)
        down(id)
        settings(id)
        section(id, "login")
        page.click(row(id) + " .server-login-off")
        confirm()
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}) && !conn.servers.find((s) => s.id === ${q(id)}).login && !document.querySelector('.float.confirm-box')", "the login forgotten, its question gone")
        up(id, t)
        openSettings(id)
        section(id, "login")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-key-show")})", "Show in My profile")
        page.click(row(id) + " .server-key-show")
        signIn(t, A, keep = false)
        page.waitFor("location.hash.startsWith('#profile')", "My profile")
        val said = page.run("return t('profile.keyRevokedAtSignIn', { id: $key });", "the toast's text") as String
        page.waitFor("!document.getElementById('toast').classList.contains('hidden') && document.getElementById('toast').textContent.includes(${q(said)})", "the toast naming the key")
        assertEquals("the key marked", "0", page.eval("document.querySelectorAll('#profile-tokens li.token-marked').length", "the marks"))
        assertTrue("the key revoked at the sign-in", h.since(0).any { it.action == "token.revoke" && it.target == "token:$key" && it.result == "ok" })
    }

    @Test
    fun aKeyLeftWithItsCodeIsTakenAtTheProbeAndNoToastShows() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t)
        down(id)
        settings(id)
        section(id, "login")
        page.click(row(id) + " .server-login-off")
        confirm()
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}) && !conn.servers.find((s) => s.id === ${q(id)}).login && !document.querySelector('.float.confirm-box')", "the login forgotten, its question gone")
        val mark = h.mark()
        up(id, t)
        h.revokedByCode(mark, key)
        page.waitFor("conn.servers.find((s) => s.id === ${q(id)}).unrevoked.length === 0", "the key's line gone")
        tap(id)
        signIn(t, A, keep = false)
        val said = page.run("return t('profile.keyRevokedAtSignIn', { id: $key });", "the toast's text") as String
        Prompt.none(NO_MORE_MS)
        assertEquals("no toast of a key revoked at the sign-in", "false", page.eval("document.getElementById('toast').textContent.includes(${q(said)})", "the toast"))
    }

    // token is the session the page of the server shown holds.
    private fun token(): String = page.run("return await massimo.token();", "the page's session") as? String ?: throw AssertionError("the page holds no session")

    // down makes the server [id] one that does not answer: its address
    // closed in the app (a port nothing listens on), the list read again.
    private fun down(id: String) {
        Rig.say("the server $id down")
        page.run(
            "const s = conn.servers.find((x) => x.id === ${q(id)}); await massimo.save(Object.assign({}, s, { lan: ${q(CLOSED)} })); return 1;",
            "the server's address closed",
        )
        reloadList()
        page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'offline'", "the server not reachable")
    }

    // up gives the server [id] its address at [t] again, and reads the list
    // again, whose probe finds it and has its codes posted (session).
    private fun up(id: String, t: Target) {
        Rig.say("the server $id up")
        page.run(
            "const s = conn.servers.find((x) => x.id === ${q(id)}); await massimo.save(Object.assign({}, s, { lan: ${q(t.url)} })); return 1;",
            "the server's address again",
        )
        reloadList()
        ready(id)
    }

    // settings opens the server [id]'s settings while it does not answer, through its ⋯.
    private fun settings(id: String) {
        menuItem(id, "settings")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-panel")})", "the server's settings")
    }

    // stripCode makes the login kept for [id] one kept before version 6: no revoke code beside its key's id.
    private fun stripCode(id: String) {
        val logins = LoginStore(File(Rig.app.filesDir, "logins.json"))
        val kept = logins.get(id) ?: return fail("no login kept for $id")
        logins.put(id, kept.copy(code = ""))
    }

    private companion object {
        const val CLOSED = "https://127.0.0.1:9/"
    }
}
