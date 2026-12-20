// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The sessions held (AP MobileApp, Block 21; F41, F43, F47; D100-A,
 * D102-A), each read back from the server's audit where it shows there:
 * the sessions held live with the process, so that the phone's night mode,
 * which makes the activity anew, keeps a session in memory; and a session
 * the server ended itself, made from the key a new one was made from or
 * from a key revoked, is not logged out, so that no refused logout reaches
 * the audit.
 */
@RunWith(AndroidJUnit4::class)
class HeldTest : EmulatorTest() {
    @Test
    fun theNightModeKeepsTheSessionHeld() {
        val t = Rig.a
        val id = add(t, A) // asked at each start: the session in memory
        keepLogin(t, A, id)
        tap(id) // the session held: the page opens with it
        signedIn(t)
        val before = activity()
        try {
            Rig.say("the night mode on")
            Rig.device.executeShellCommand("cmd uimode night yes")
            anew(before)
            signedIn(t)
            Prompt.none(NO_MORE_MS)
        } finally {
            Rig.device.executeShellCommand("cmd uimode night no")
        }
    }

    @Test
    fun aSessionTheServerEndedIsNotLoggedOut() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A)
        val key = keepLogin(t, A, id)
        signOut(id, t) // no session held: the tap logs in with the key
        tap(id)
        Prompt.pass(Prompt.login(A))
        signedIn(t)
        toList()
        val mark = h.mark()
        val stamp = h.stamp() // the refused requests are judged by their time (Host.refusedSince)
        // a second login by the key while its first session is held: the server ends the first itself (D31-A)
        ready(id)
        // not awaited: the page it opens takes the list's place
        page.eval("massimo.open(${q(id)}, conn.probes[${q(id)}].url, { login: true }); 1", "the second login by the key")
        Prompt.pass(Prompt.login(A))
        signedIn(t)
        toList()
        // Forget login with a session made from the key: revoked with it, which ends that session too
        openSettings(id)
        section(id, "login")
        page.click(row(id) + " .server-login-off")
        confirm()
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}) && !conn.servers.find((s) => s.id === ${q(id)}).login && !document.querySelector('.float.confirm-box')", "the login forgotten, its question gone")
        val rows = h.since(mark)
        assertTrue("the key $key not revoked: $rows", rows.any { it.action == "token.revoke" && it.target == "token:$key" && it.result == "ok" })
        assertTrue("a session the server ended was logged out: $rows", rows.none { it.action == "logout" })
        // a refused logout is a row of the address's refused requests, written once its minute is over
        SystemClock.sleep(REFUSALS_MS)
        val refused = h.refusedSince(stamp)
        assertTrue("a refused logout in the audit: $refused", refused.none { it.action == "logout" })
    }

    /**
     * AP AppPages v1.4, Block 20 (F7, D32-A): a signed-in server's ⋯ offers the server's pages, which the app's check of the
     * session found the session may open; Log opens the server at `#log`.
     */
    @Test
    fun aSignedInServersMenuOpensTheServerAtItsLog() {
        val t = Rig.a
        val id = add(t, A)
        keepLogin(t, A, id)
        tap(id) // the key's login: the page opens signed in
        signedIn(t)
        toList()
        ready(id)
        // the list's own check of the session held brings what it may do, so that the ⋯ has the server's pages
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}).capabilities", "the session's capabilities")
        menuItem(id, "page-log")
        page.waitFor("${on(t)} && location.hash === '#log'", "the server opened at its log")
        signedIn(t)
    }

    private companion object {
        const val REFUSALS_MS = 65_000L
    }
}
