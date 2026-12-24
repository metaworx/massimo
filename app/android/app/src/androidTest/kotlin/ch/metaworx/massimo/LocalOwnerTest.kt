// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test
import org.junit.runner.RunWith
import java.net.InetAddress
import java.net.ServerSocket

/**
 * The owner of the phone's server and a forgotten password set again (AP MobileApp v2.0, Block 7; D205-C, D206-C), with
 * the real add-on and core on the emulator: what the app's calls write into the store over the link, `massimo.core`'s
 * `createOwner`, `setPassword` and `users`, read back by signing in at the server with its own page's sign-in (OPAQUE),
 * which the card's "Open on this phone" leads to. The JVM tests hold the calls with a fake core and the Go tests of
 * `app/core` the store; this is what only the two installed apps show: the calls cross the binding, and the server that
 * runs, or starts later, takes what they wrote.
 */
@RunWith(AndroidJUnit4::class)
class LocalOwnerTest : LocalTest() {
    @Test
    fun theOwnerMadeInTheAppSignsInAndANewPasswordReplacesTheOld() {
        launch()
        assertEquals("a mode that needs an owner is refused", Rig.app.getString(R.string.err_no_owner), rejected("setMode", "'foreground'"))
        assertEquals("a user before the owner is made", emptyList<String>(), users())
        makeOwner()
        assertEquals(listOf(OWNER), users())
        core("setMode", "foreground")
        served()

        openOnPhone()
        val token = session(PASSWORD)
        assertNotEquals("the owner was not signed in with the password", REFUSED, token)
        assertEquals("the session answers", 200, Local.get("api/v1/me", token).first)
        toConnect()

        // a forgotten password set again, while the server runs: the old one and the sessions of before are over
        setPassword(NEW_PASSWORD)
        assertEquals(listOf(OWNER), users())
        assertEquals("the session of before", 401, Local.get("api/v1/me", token).first)
        openOnPhone()
        assertEquals("the old password", REFUSED, session(PASSWORD))
        assertNotEquals("the new password", REFUSED, session(NEW_PASSWORD))
        toConnect()

        // and while it is off, as the card sets it in the mode off: the server takes it at its next start
        core("setMode", "off")
        closed()
        // another app may listen at the port now: the saved entry is not opened
        ServerSocket(Local.PORT, 1, InetAddress.getByName("127.0.0.1")).use {
            assertEquals("the phone's server opened while it is off", Rig.app.getString(R.string.err_core_not_running), openSaved())
        }
        setPassword(THIRD_PASSWORD)
        core("setMode", "foreground")
        served()
        openOnPhone()
        assertEquals("the password before", REFUSED, session(NEW_PASSWORD))
        assertNotEquals("the password set with the server off", REFUSED, session(THIRD_PASSWORD))
    }

    // users is `massimo.core.users()`, the names.
    private fun users(): List<String> {
        val a = page.run("return await massimo.core.users();", "core.users()") as JSONArray
        return (0 until a.length()).map(a::getString)
    }

    // setPassword is `massimo.core.setPassword` for the owner, the second factor left as it is, which the owner has not.
    private fun setPassword(password: String) {
        val said = page.run("return await massimo.core.setPassword('$OWNER', '$password', false);", "core.setPassword") as JSONObject
        assertEquals("the password was not set, or a code was answered: $said", 0, said.length())
    }

    // openOnPhone opens the phone's server as the card's "Open on this phone" does, and waits for the server's page.
    private fun openOnPhone() {
        page.waitFor("!document.getElementById('core-open').classList.contains('hidden')", "the card's Open on this phone")
        page.click("#core-open")
        page.waitFor(
            "location.href.startsWith('http://127.0.0.1:8099/') && document.readyState === 'complete' && typeof signIn === 'function'",
            "the phone's server's page",
        )
    }

    // openSaved is `massimo.open` of the saved entry of the phone's server: "opened", or why it was refused.
    private fun openSaved(): String = page.run(
        "const url = 'http://127.0.0.1:8099/'; const s = (await massimo.servers()).find((x) => x.lan === url || x.remote === url); " +
            "try { await massimo.open(s.id, url); return 'opened'; } catch (e) { return e.message; }",
        "the saved entry of the phone's server opened",
    ) as String

    // toConnect goes back to the connect page, by the server page's Select server.
    private fun toConnect() {
        page.click("#menu-servers")
        page.waitConnectPage("the connect page again", "typeof massimo.core === 'object'")
    }

    // session is the token of a session that the server page's own sign-in makes for the owner with [password], or
    // [REFUSED] where it is refused as a wrong password.
    private fun session(password: String): String = page.run(
        "try { return (await signIn('$OWNER', '$password')).token; } catch (e) { return e && e.status === 401 ? '$REFUSED' : String(e && (e.message || e.status)); }",
        "the page's sign-in",
    ) as String

    private companion object {
        const val NEW_PASSWORD = "harbour-violet-2956"
        const val THIRD_PASSWORD = "meadow-copper-6083"
        const val REFUSED = "refused"
    }
}
