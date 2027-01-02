// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.ActivityManager
import android.os.SystemClock
import android.view.View
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The list (AP MobileApp, Block 19; D91-A, D93-A), each step as a user takes
 * it, read back from the server's audit where it shows there: Exit from the
 * list's ☰ ends the app's task, and the session it dropped is ended by its
 * code at the next start; Back closes ☰, then a server's settings, and leaves
 * the app from the bare list, App settings and a server's with the ☰ over
 * them taking two Backs and a third leaving, the list loaded with either
 * open (the app's handover) closing it by Back too, all by what the page
 * tells the app is open (AP AppPages v1.1, Block 3; F53); Store login keeps the login of the session
 * held with one prompt, its key made at the server; the list pulled down
 * checks every server again, and is not to be pulled while anything that Back
 * closes is open (D217-B); and a server's page that fails to load gives
 * way to the list, which says the server does not answer (D108-A). The
 * server gone after the list's probe found it is one whose address the app
 * holds closed, its probe's finding kept, since nothing stops the host's
 * serve (CodesTest); and a certificate that changed keeps its own dialog,
 * the list then saying nothing of a server that does not answer, the
 * change stood in for by another certificate pinned.
 */
@RunWith(AndroidJUnit4::class)
class ListTest : EmulatorTest() {
    @Test
    fun exitLeavesTheRecentAppsAndItsSessionIsEndedAtTheNextStart() {
        val t = Rig.a
        val h = Host(t)
        val id = add(t, A) // asked at each start: the session in memory
        tap(id)
        signIn(t, A, keep = true)
        val token = page.run("return await massimo.token();", "the page's session") as? String ?: return fail("the page holds no session")
        toList()
        // the bound key's session, which the keeping holds since D165-A: read with the phone's signature
        val key = server(id).optLong("login_key")
        val session = h.sessionId(token, (Rig.app.applicationContext as MassimoApp).keyProof.header(BindKey.alias(id), t.url, key))
        ready(id) // the list's check of the session asked before Exit
        val mark = h.mark()
        page.click("#servers-menu > summary")
        page.waitFor("document.getElementById('servers-menu').open && !!document.getElementById('menu-exit')", "Exit in the list's ☰")
        page.click("#menu-exit")
        gone()
        assertTrue("the app is still in the recent apps", noTasks())
        // nothing sent to the server: the session still valid there, no logout
        assertTrue("the session Exit dropped ended at once", h.listed(session))
        assertTrue("Exit logged out: ${h.since(mark)}", h.since(mark).none { it.action == "logout" })
        // started again: the first server added opens at start (D43-A) and takes its codes
        relaunch()
        h.revokedByCode(mark, session)
        assertFalse("the session Exit dropped still valid at the server", h.listed(session))
    }

    @Test
    fun backClosesTheMenuThenTheSettingsThenLeavesTheApp() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        // the page tells the app what is open, ahead of Back: no touch is needed, nor the WebView's history
        page.click("#servers-menu > summary")
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.getElementById('servers-menu').open", "☰ closed by Back")
        told(false)
        openSettings(id)
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.querySelector(${q(row(id) + " .server-panel")})", "the settings closed by Back")
        assertTrue("the list left behind", page.url().startsWith(Origins.CONNECT_URL))
        // the bare list: Back leaves the app
        told(false)
        Rig.device.pressBack()
        gone()
    }

    @Test
    fun backClosesAQuestionAndTheSettingsUnderItStay() {
        val t = Rig.a
        val id = add(t, A)
        keepLogin(t, A, id)
        openSettings(id)
        section(id, "login")
        // a question of the shared box that stays in the panel (Forget login…, D3-A; Remove is the row's ⋯, Block 12): Back closes it, as Cancel does, and the panel stays (AP AppPages v1.1, Block 4)
        page.click(row(id) + " .server-login-off")
        page.waitFor("!!document.querySelector('.float.confirm-box .confirm-yes')", "Forget login's question")
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.querySelector('.float.confirm-box')", "the question closed by Back")
        assertEquals("the settings stay", "true", page.eval("!!document.querySelector(${q(row(id) + " .server-panel")})", "the settings open"))
        assertTrue("the list stays", page.url().startsWith(Origins.CONNECT_URL))
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.querySelector(${q(row(id) + " .server-panel")})", "the settings closed by the second Back")
    }

    @Test
    fun twoBacksCloseAppSettingsWithTheMenuOverThemAndAThirdLeavesTheApp() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        // App settings opened from the Settings page link, which notes them in the address (replaceState)
        page.click("#page-links .page-link[data-view=app]")
        page.waitFor("!document.getElementById('app-card').classList.contains('hidden')", "App settings")
        overThem("!document.getElementById('app-card').classList.contains('hidden')", "App settings")
        page.waitFor("document.getElementById('app-card').classList.contains('hidden') && location.hash === '' && !document.getElementById('servers-body').classList.contains('hidden')", "App settings closed by the second Back, Servers shown")
        assertTrue("the list left behind", page.url().startsWith(Origins.CONNECT_URL))
        told(false)
        Rig.device.pressBack()
        gone()
    }

    @Test
    fun twoBacksCloseAServersSettingsWithTheMenuOverThemAndAThirdLeavesTheApp() {
        val t = Rig.a
        val id = add(t, A)
        openSettings(id)
        val panel = "!!document.querySelector(${q(row(id) + " .server-panel")})"
        overThem(panel, "the server's settings")
        page.waitFor("!document.querySelector(${q(row(id) + " .server-panel")})", "the settings closed by the second Back")
        assertTrue("the list left behind", page.url().startsWith(Origins.CONNECT_URL))
        told(false)
        Rig.device.pressBack()
        gone()
    }

    @Test
    fun theListOpenedWithAServersSettingsOrAppSettingsClosesThemByBack() {
        val t = Rig.a
        val id = add(t, A)
        // the list loaded with #settings=<id>, from the server's ☰, with the panel open at its start
        tap(id)
        card(t)
        page.eval("setTimeout(() => massimo.openServerSettings(), 0); 1", "the server's ☰, This server's settings")
        list()
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-panel")})", "the server's settings, opened at the list's start")
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.querySelector(${q(row(id) + " .server-panel")})", "the settings closed by Back")
        assertTrue("the list left behind", page.url().startsWith(Origins.CONNECT_URL))
        // the same with #app-settings
        tap(id)
        card(t)
        page.eval("setTimeout(() => massimo.openAppSettings(), 0); 1", "the server's ☰, App settings")
        list()
        page.waitFor("!document.getElementById('app-card').classList.contains('hidden')", "App settings, opened at the list's start")
        told(true)
        Rig.device.pressBack()
        page.waitFor("document.getElementById('app-card').classList.contains('hidden')", "App settings closed by Back")
        assertTrue("the list left behind", page.url().startsWith(Origins.CONNECT_URL))
        told(false)
        Rig.device.pressBack()
        gone()
    }

    @Test
    fun storeLoginKeepsTheLoginWithOnePrompt() {
        val t = Rig.b
        val h = Host(t)
        val id = add(t, B)
        tap(id)
        signIn(t, B, keep = false)
        toList()
        val mark = h.mark()
        openSettings(id)
        section(id, "login")
        val store = row(id) + " .server-store-login"
        page.waitFor("!!document.querySelector(${q(store)}) && !document.querySelector(${q(store)}).disabled", "Store login, on")
        page.click(store)
        Prompt.pass(Prompt.keep(B))
        page.waitFor("!!conn.servers.find((s) => s.id === ${q(id)}).login", "the login kept")
        Prompt.none(NO_MORE_MS)
        val key = server(id).optLong("login_key")
        assertTrue("the kept login's key has no id", key > 0)
        val rows = h.since(mark)
        assertTrue("no key $key made at the server: $rows", rows.any { it.action == "token.add" && it.target == "token:$key" && it.result == "ok" })
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-login-kept")})", "the kept login's line")
    }

    @Test
    fun thePullDownChecksEveryServer() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        val before = probes(id)
        pullDown()
        page.waitFor("conn.probeSeq[${q(id)}] > $before && conn.probes[${q(id)}].state === 'lan'", "the server checked again")
    }

    @Test
    fun noPullDownWhileTheMenuIsOpen() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        // a refresh under way as something opens ends with it: else the layout would take no later pull
        sc.onActivity { pullLayout(it).isRefreshing = true }
        page.click("#servers-menu > summary")
        told(true)
        sc.onActivity { assertFalse("still refreshing under the ☰", pullLayout(it).isRefreshing) }
        val before = probes(id)
        pullDown()
        SystemClock.sleep(NO_PROBE_MS)
        assertEquals("a server checked behind the ☰", before, probes(id))
        Rig.device.pressBack()
        page.waitFor("!document.getElementById('servers-menu').open", "☰ closed by Back")
        told(false)
        pullDown()
        page.waitFor("conn.probeSeq[${q(id)}] > $before", "the server checked again, the ☰ closed")
    }

    @Test
    fun aPageThatFailsToLoadReturnsToTheList() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        // gone since the list's probe found it: its address closed in the app, the probe's finding kept
        page.run(
            "const s = conn.servers.find((x) => x.id === ${q(id)}); keepServer(await massimo.save(Object.assign({}, s, { lan: ${q(CLOSED)} }))); " +
                "conn.probeSeq = { ...conn.probeSeq, [${q(id)}]: conn.probeSeq[${q(id)}] + 1 }; conn.probes = { ...conn.probes, [${q(id)}]: { state: 'lan', url: ${q(CLOSED)} } }; return 1;",
            "the server's address closed after its probe",
        )
        page.click(row(id) + " .server-open")
        page.waitFor(
            "location.href === ${q(Origins.CONNECT_URL)} && typeof conn === 'object' && !!conn.bridge && !!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'offline'",
            "back at the list, the server not reachable",
        )
        val said = page.run("return t('connect.unreachable', { name: ${q(A)} });", "the toast's text") as String
        page.waitFor(page.message(q(said)), "the toast saying it does not answer")
        assertEquals("the handover left in the address", "\"\"", page.eval("location.hash", "the address's fragment"))
    }

    @Test
    fun aCertificateThatChangedKeepsItsDialogAndSaysNothingOfAnAnswer() {
        val t = Rig.a
        // a server without a CA, another certificate pinned than the server's (a server with a CA takes no such trust, D39-D): the
        // WebView refuses the server's as a changed one, the probe's finding kept
        val id = page.run(
            """
            const [r] = (await massimo.probe([${q(t.url)}], ${q(t.fp)})) || [];
            if (!r || !r.ok) throw new Error("the probe found " + JSON.stringify(r));
            const s = await massimo.save({ name: ${q(A)}, node: r.node || "", lan: ${q(t.url)}, remote: "", fp: "", ask: "start", push: false, start: false });
            await massimo.trust(s.id, ${q(OTHER_FP)});
            return s.id;
            """.trimIndent(),
            "adding $A with another certificate pinned",
        ) as String
        reloadList()
        page.run(
            "keepServer(Object.assign({}, conn.servers.find((x) => x.id === ${q(id)}), { fp: ${q(OTHER_FP)} })); " +
                "conn.probeSeq = { ...conn.probeSeq, [${q(id)}]: conn.probeSeq[${q(id)}] + 1 }; conn.probes = { ...conn.probes, [${q(id)}]: { state: 'lan', url: ${q(t.url)} } }; return 1;",
            "the probe's finding kept",
        )
        page.click(row(id) + " .server-open")
        val title = Rig.app.getString(R.string.cert_changed_title)
        if (!Rig.device.wait(Until.hasObject(By.text(title)), DIALOG_MS)) fail("no dialog \"$title\"; the system shows: ${Prompt.systemTexts()}")
        Rig.device.findObject(By.res("android", "button1"))?.click() ?: fail("no OK on the dialog")
        list()
        assertEquals("no handover of a server that does not answer", "\"\"", page.eval("location.hash", "the address's fragment"))
        SystemClock.sleep(NO_TOAST_MS)
        assertEquals("a toast of a server that does not answer", "0", page.eval("document.querySelectorAll('#toasts .toast-card').length", "the toasts"))
    }

    // probes counts the checks of the server [id] that the list has begun.
    private fun probes(id: String): Int = page.eval("conn.probeSeq[${q(id)}]", "the probes so far").toInt()

    // pullDown swipes from the list's top down, as a finger pulls it.
    private fun pullDown() {
        val w = Rig.device.displayWidth
        val h = Rig.device.displayHeight
        Rig.device.swipe(w / 2, h / 4, w / 2, h * 3 / 4, SWIPE_STEPS)
    }

    private fun pullLayout(activity: MainActivity): SwipeRefreshLayout = activity.findViewById<View>(R.id.web).parent as SwipeRefreshLayout

    // told waits until the page has told the app that something is open ([open] true) or nothing is, which its back callback and the list's pull down follow.
    private fun told(open: Boolean) {
        page.waitFor("back.told === $open", "the page's word of whether anything is open")
        // the word has reached the activity too: its back callback is on exactly while something is open, the pull down off then
        Wait.until("the back callback ${if (open) "on" else "off"}, the pull down ${if (open) "off" else "on"}") {
            var back = false
            var pull = false
            sc.onActivity {
                back = it.onBackPressedDispatcher.hasEnabledCallbacks()
                pull = pullLayout(it).isEnabled
            }
            back == open && pull != open
        }
    }

    // overThem opens the ☰ over a panel that [shown] says is open, presses Back, which closes the ☰ and leaves the panel and the list, and presses it again, which closes the panel.
    private fun overThem(shown: String, what: String) {
        page.click("#servers-menu > summary")
        page.waitFor("document.getElementById('servers-menu').open", "the ☰ open")
        told(true)
        Rig.device.pressBack()
        page.waitFor("!document.getElementById('servers-menu').open", "the ☰ closed by the first Back")
        assertTrue("the list is shown after the first Back", page.url().startsWith(Origins.CONNECT_URL))
        assertEquals("$what stays", "true", page.eval("($shown)", "$what open"))
        told(true)
        Rig.device.pressBack()
    }

    // noTasks waits until the app has no task in the recent apps.
    private fun noTasks(): Boolean = Wait.within { Rig.app.getSystemService(ActivityManager::class.java).appTasks.isEmpty() }

    private companion object {
        const val CLOSED = "https://127.0.0.1:9/"
        val OTHER_FP = "SHA256:" + List(32) { "00" }.joinToString(":")
        const val DIALOG_MS = 20_000L
        const val NO_TOAST_MS = 2000L
        const val NO_PROBE_MS = 2000L
        const val SWIPE_STEPS = 40
    }
}
