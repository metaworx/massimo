// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.ActivityManager
import android.os.Process
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The shell's smoke test, on a phone by hand (app/README.md) and in the
 * emulator suite (tools/app-emulator/README.md): the connect page loads
 * from the app's copy of the UI, the bridge answers it at the contract's
 * version, and it refuses the page a server's call; closed while it
 * searches the LAN, it lets the search's multicast lock go and the app
 * goes on answering. It needs no server, so it is no [EmulatorTest], and
 * drives the page through the kit's [Page] all the same: the WebView's
 * first start may hold the main thread up for seconds, which a wait of its
 * own would fail on.
 */
@RunWith(AndroidJUnit4::class)
class ConnectPageTest {
    /** removeTasks takes the app's tasks out of recents once a case has closed its activity, so that the orchestrator's clear kills nothing of the next test ([Rig.removeTasks]). */
    @After
    fun removeTasks() = Rig.removeTasks()

    @Test
    fun theBridgeAnswersTheConnectPage() {
        ActivityScenario.launch(MainActivity::class.java).use { sc ->
            val page = Page(sc)
            page.waitFor("document.readyState === 'complete' && location.href.endsWith('/ui/connect.html')", "the connect page")
            val got = page.run(
                "const r = await massimo.servers(); return { version: massimo.version, list: Array.isArray(r), token: typeof massimo.token };",
                "the bridge's servers",
            ) as JSONObject
            assertEquals("the bridge's contract version", 10, got.getInt("version"))
            assertTrue("massimo.servers() answers a list", got.getBoolean("list"))
            assertEquals("the connect page's massimo.token", "undefined", got.getString("token"))
            // The bundle ran to its end under the page's CSP: a part that read a global of the web page would have broken it at load (tools/uibundle's guard).
            val confirm = page.run(
                "return window.MassimoParts ? typeof window.MassimoParts.confirm : 'no MassimoParts';",
                "the connect page's parts",
            )
            assertEquals("MassimoParts.confirm in the connect page", "function", confirm)
        }
    }

    @Test
    fun theConnectPageMayNotAskForAToken() {
        ActivityScenario.launch(MainActivity::class.java).use { sc ->
            val page = Page(sc)
            page.waitFor("document.readyState === 'complete' && typeof massimoChannel === 'object'", "the connect page's channel")
            val got = page.run(
                """
                return await new Promise((resolve) => {
                  massimoChannel.addEventListener("message", (ev) => {
                    const m = JSON.parse(ev.data);
                    if (m.id === 99) resolve(m.error ? "refused" : "answered");
                  });
                  massimoChannel.postMessage(JSON.stringify({ id: 99, call: "token", args: [] }));
                });
                """.trimIndent(),
                "the bridge's answer to a call for the token",
            )
            assertEquals("the bridge's answer to the connect page's call for the token", "refused", got)
        }
    }

    // The page closed while its search runs (AP MobileApp, D121-A): the
    // search's calls into the system and the network callback's are made
    // off the main thread, so that the activity's pause never waits for
    // them, as it did on a busy emulator until the system ended the app
    // for not responding; the multicast lock is let go once the stop,
    // which comes after the start, has run. The page's own search at its
    // start, of 5 s, has ended before the case's search of a minute begins,
    // so that the lock held is the minute's, and only the close's stop lets
    // it go within the 15 s the case waits.
    @Test
    fun theConnectPageClosedWhileItSearchesLetsTheLockGoAndTheAppAnswers() {
        val sc = ActivityScenario.launch(MainActivity::class.java)
        try {
            val page = Page(sc)
            page.waitFor("location.href.endsWith('/ui/connect.html') && ${EmulatorTest.LIST_READY} && !conn.searching", "the connect page, its own search ended")
            page.run("massimo.discover(60000); return true;", "a search of a minute")
            Wait.until("the search's multicast lock held") { multicastHeld() }
        } finally {
            sc.close()
        }
        Wait.until("the search's multicast lock let go after the page closed", CLOSED_MS) { !multicastHeld() }
        val am = Rig.app.getSystemService(ActivityManager::class.java)
        val errors = am.processesInErrorState.orEmpty().filter { it.pid == Process.myPid() }
        assertTrue("the app is in no error state: ${errors.map { it.shortMsg }}", errors.isEmpty())
        ActivityScenario.launch(MainActivity::class.java).use { again ->
            Page(again).waitFor("document.readyState === 'complete' && location.href.endsWith('/ui/connect.html')", "the connect page again")
        }
    }

    // multicastHeld reports whether Wi-Fi's dump lists the search's lock
    // among the multicast locks held (Discovery's NsdLan names it).
    private fun multicastHeld(): Boolean {
        val dump = Rig.device.executeShellCommand("dumpsys wifi")
        return dump.substringAfter("Multicast Locks held:", "").lineSequence().drop(1)
            .takeWhile { it.startsWith(" ") }
            .any { "massimo-discovery" in it }
    }

    private companion object {
        // CLOSED_MS is how long the case waits for the lock after the close:
        // well within the minute its search would run without the close's stop.
        const val CLOSED_MS = 15_000L
    }
}
