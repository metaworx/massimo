// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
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
        stopped()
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

    // The card's own way (AP MobileApp v2.7, Block 27): the dialog's switch, on as it opens, has "This phone" added by the
    // sign-in that saves a server pinned, and its login kept with one prompt of the finger; no sheet, no page opened. The CA
    // key it is pinned by is the add-on's, which only the real add-on and core show.
    @Test
    fun theOwnerMadeByTheCardHasTheLoginKeptByFingerprint() {
        Fingers.check()
        launch()
        page.waitFor("!document.getElementById('core-modes').classList.contains('hidden')", "the card's modes")
        // the dialog has the switch by what about said of the phone's biometric
        page.waitFor("conn.version !== ''", "about answered")
        page.click("#core-mode-foreground")
        page.waitFor("!!document.getElementById('phone-owner-keep')", "the owner's dialog with its switch")
        assertEquals("the switch is on", "true", page.eval("document.getElementById('phone-owner-keep').checked", "the switch"))
        val name = page.eval("t('connect.coreName')", "the entry's name").trim('"')
        page.run(
            "const fill = (id, v) => { const e = document.getElementById(id); e.value = v; e.dispatchEvent(new Event('input', { bubbles: true })); }; " +
                "fill('phone-owner-name', '$OWNER'); fill('phone-owner-password', '$PASSWORD'); fill('phone-owner-password-again', '$PASSWORD'); " +
                "await new Promise((r) => setTimeout(r, 100)); document.querySelector('.phone-dialog form').requestSubmit(); return true;",
            "the dialog filled and sent",
        )
        Prompt.pass(Prompt.keep(name))
        Wait.until("the login kept") {
            page.run("return (await massimo.servers()).some((s) => s.login === '$OWNER');", "the saved entry") == true
        }
        assertEquals("one entry, at the loopback, with the CA pinned", true, page.run(
            "const a = await massimo.servers(); return a.length === 1 && a[0].lan === 'https://127.0.0.1:8099/' && !!a[0].ca_fingerprint;",
            "the list",
        ))
        Prompt.none(PROMPT_NONE_MS)
    }

    // The data of the phone's server deleted (AP MobileApp v2.7, Block 29; D218-A): refused while it is not off; then the
    // owner and the app's saved entry are gone, and a new owner is made and "This phone" opened anew.
    @Test
    fun theDataDeletedLeavesAServerAsNew() {
        launchOwned()
        core("setMode", "foreground")
        served()
        openOnPhone()
        val token = session(PASSWORD)
        assertNotEquals("the owner was not signed in with the password", REFUSED, token)
        toConnect()
        assertEquals("the data deleted while the server runs", Rig.app.getString(R.string.err_core_not_off), rejected("deleteData"))
        assertEquals(listOf(OWNER), users())

        core("setMode", "off")
        stopped()
        // through the card, as a user does: the button, then the dialog's Delete, so that the page reads its list anew
        showCard()
        page.waitFor("!document.getElementById('core-delete-row').classList.contains('hidden')", "the card's Delete the server's data")
        page.click("#core-delete")
        page.waitFor("!!document.getElementById('phone-delete-yes')", "the question of the server's data")
        page.click("#phone-delete-yes")
        page.waitFor("!document.getElementById('phone-delete-yes') && document.getElementById('core-delete-row').classList.contains('hidden')", "the data deleted")
        val after = status()
        assertFalse("an owner is left: $after", after.getBoolean("owner"))
        assertFalse("data is left: $after", after.getBoolean("deletable"))
        assertEquals(emptyList<String>(), users())
        assertEquals("the app's entry of the server stays", 0, page.run("return (await massimo.servers()).length;", "the saved servers"))

        makeOwner()
        core("setMode", "foreground")
        served()
        assertEquals("a session of the deleted server", 401, Local.get("api/v1/me", token).first)
        openOnPhone()
        assertNotEquals("the new owner's password", REFUSED, session(PASSWORD))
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

    // openSaved is `massimo.open` of the saved entry of the phone's server: "opened", or why it was refused.
    private fun openSaved(): String = page.run(
        "const url = 'https://127.0.0.1:8099/'; const s = (await massimo.servers()).find((x) => x.lan === url || x.remote === url); " +
            "try { await massimo.open(s.id, url); return 'opened'; } catch (e) { return e.message; }",
        "the saved entry of the phone's server opened",
    ) as String

    private companion object {
        const val NEW_PASSWORD = "harbour-violet-2956"
        const val THIRD_PASSWORD = "meadow-copper-6083"
        const val PROMPT_NONE_MS = 4000L
    }
}
