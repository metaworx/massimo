// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.ActivityManager
import android.os.Bundle
import android.os.Parcel
import android.os.Process
import android.webkit.WebView
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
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
            page.waitConnectPage()
            val got = page.run(
                "const r = await massimo.servers(); return { version: massimo.version, list: Array.isArray(r), token: typeof massimo.token };",
                "the bridge's servers",
            ) as JSONObject
            assertEquals("the bridge's contract version", 13, got.getInt("version"))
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
            page.waitConnectPage("the connect page's channel", "typeof massimoChannel === 'object'")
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
            page.waitConnectPage("the connect page, its own search ended", "${EmulatorTest.LIST_READY} && !conn.searching")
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
            Page(again).waitConnectPage("the connect page again")
        }
    }

    // A password of the dialogs of the server on the phone, shown by its eye, is a text field's value, which the WebView's own
    // state holds as it does any field's: the activity saves none of the connect page's state (AP MobileApp v2.0, Block 7).
    @Test
    fun aPasswordShownInADialogOfThePhonesServerIsNotSaved() {
        ActivityScenario.launch(MainActivity::class.java).use { sc ->
            val page = Page(sc)
            page.waitConnectPage("the connect page and its parts", "typeof window.MassimoParts === 'object' && ${EmulatorTest.LIST_READY}")
            val type = page.run(
                """
                window.MassimoParts.phoneOwner(document.getElementById('phone-ask'),
                  { users: async () => [], createOwner: () => new Promise(() => {}), setPassword: () => new Promise(() => {}) });
                const frame = () => new Promise((done) => requestAnimationFrame(() => done()));
                while (!document.getElementById('phone-owner-password')) await frame();
                const field = () => document.getElementById('phone-owner-password');
                field().closest('.pw-box').querySelector('button.pw-eye').click();
                const put = (id, v) => {
                  const e = document.getElementById(id);
                  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(e, v);
                  e.dispatchEvent(new Event('input', { bubbles: true }));
                };
                put('phone-owner-name', '$NAME');
                put('phone-owner-password', '$SHOWN');
                await frame();
                return field().type;
                """.trimIndent(),
                "the owner's dialog, the password typed and shown",
            )
            assertEquals("the password is shown", "text", type)
            // the control of what follows: the WebView's own state holds what is typed and shown
            Wait.until("the WebView's state holds the password shown") {
                var held = false
                sc.onActivity { a -> held = holds(Bundle().also { a.findViewById<WebView>(R.id.web).saveState(it) }, SHOWN) }
                held
            }
            sc.moveToState(Lifecycle.State.CREATED)
            var saved = false
            sc.onActivity { a ->
                val state = Bundle()
                InstrumentationRegistry.getInstrumentation().callActivityOnSaveInstanceState(a, state)
                saved = holds(state, SHOWN) || holds(state, NAME)
            }
            assertFalse("the activity's saved state holds what was typed in the dialog", saved)
        }
    }

    // The activity made anew, as a new appearance chosen in App settings has it, keeps App settings open: of the connect
    // page its address alone is kept, which says them.
    @Test
    fun appSettingsStayOpenWhenTheActivityIsMadeAnew() {
        ActivityScenario.launch(MainActivity::class.java).use { sc ->
            val page = Page(sc)
            page.waitConnectPage("the connect page, its list", EmulatorTest.LIST_READY)
            assertEquals("#app-settings", page.run("showPage('app'); return location.hash;", "App settings"))
            sc.recreate()
            Page(sc).waitConnectPage("App settings again", "!document.getElementById('app-card').classList.contains('hidden')")
        }
    }

    // holds says whether the bytes of [state] have [text], as UTF-8 or as the UTF-16 the WebView keeps a page's fields in.
    private fun holds(state: Bundle, text: String): Boolean {
        val parcel = Parcel.obtain()
        try {
            parcel.writeBundle(state)
            val bytes = String(parcel.marshall(), Charsets.ISO_8859_1)
            return listOf(Charsets.UTF_8, Charsets.UTF_16LE).any { String(text.toByteArray(it), Charsets.ISO_8859_1) in bytes }
        } finally {
            parcel.recycle()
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

        // what the case types in the dialog, found again in no saved state
        const val NAME = "saved-state-name"
        const val SHOWN = "walnut-river-lantern"
    }
}
