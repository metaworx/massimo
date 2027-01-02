// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.core.app.ActivityScenario
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule

/**
 * LocalTest is a test of the server on the phone (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone")
 * with the real add-on "Massimo Server" and the real core: the app as installed anew (the orchestrator clears its data
 * before each test) and the add-on as installed anew beside it ([Local.fresh]), so that the mode is off and nothing
 * runs, driven by the connect page's bridge, `massimo.core`, as the page's card drives it, and read back from outside:
 * the port, the add-on's process, service, notification and Wi-Fi lock, as [Local] sees them. Skipped where the suite
 * was given no add-on, or one built without the core ([Local.built]). Whatever a test came to, [Local.stopAll] brings
 * what it started to an end and [Local.restore] the add-on back.
 */
abstract class LocalTest {
    private var scenario: ActivityScenario<MainActivity>? = null

    /** sc is the activity the test drives. */
    protected val sc: ActivityScenario<MainActivity> get() = scenario ?: throw AssertionError("the activity was not launched")

    /** page is its WebView. */
    protected lateinit var page: Page

    /**
     * capture keeps what a failure showed, with the status and what the system shows of the server, then brings to an end
     * what the test started, puts the add-on back, closes the activity and takes the app's tasks out of recents
     * ([Rig.removeTasks]).
     */
    @get:Rule
    val capture = KeepOnFailure(
        more = { name -> Rig.chunks("$name: the server on the phone", Local.said()) },
        after = {
            try {
                Local.stopAll()
            } finally {
                try {
                    scenario?.close()
                } finally {
                    try {
                        if (Local.given) Local.restore()
                    } finally {
                        Rig.removeTasks()
                    }
                }
            }
        },
    )

    @Before
    fun start() {
        assumeTrue("the suite was given no add-on (massimoServerApk): tools/app-emulator/run.sh pushes it", Local.given)
        Rig.quiet()
        Local.restore()
        assumeTrue(
            "the add-on was built without the core: app/android/core/core.aar was not there when it was made (make app-core-android)",
            Local.built,
        )
        Local.fresh()
        // nothing that listens or runs, whatever the test before left
        assertFalse("something listens at the phone's own port before the test started", Local.listening())
        assertFalse("the service runs before the test started", Local.serviceUp())
    }

    /** launch starts the activity and waits for the connect page with the bridge's `core`, or with [and] true in it. */
    protected fun launch(and: String = "typeof massimo.core === 'object'") {
        scenario?.close()
        Rig.removeTasks()
        scenario = ActivityScenario.launch(MainActivity::class.java)
        page = Page(sc)
        page.waitConnectPage("the connect page, its bridge with the server on the phone", and)
    }

    /** launchOwned is [launch] and [makeOwner], for a test that has the phone's server serve. */
    protected fun launchOwned() {
        launch()
        makeOwner()
    }

    /**
     * makeOwner makes the first owner of the phone's server in the app, [OWNER] with [PASSWORD], as the card's dialog does,
     * before a test chooses a mode: the one setup step of the tests that serve, since the server never runs open.
     */
    protected fun makeOwner() {
        val said = page.run("return await massimo.core.createOwner('$OWNER', '$PASSWORD');", "the owner made") as JSONObject
        assertEquals("the owner was not made: $said", "", said.optString("refused"))
        assertTrue("the status says the server has no owner", status().getBoolean("owner"))
    }

    /** core calls `massimo.core.<call>(<arg>)` in the page, as the card does, and returns the status it answers. */
    protected fun core(call: String, arg: Any? = null): JSONObject {
        val a = when (arg) {
            null -> ""
            is String -> JSONObject.quote(arg)
            else -> arg.toString()
        }
        return page.run("return await massimo.core.$call($a);", "core.$call($a)") as JSONObject
    }

    /** status is `massimo.core.status()`. */
    protected fun status(): JSONObject = core("status")

    /** rejected is the words `massimo.core.<call>(<arg>)` rejects with, or "" where it is taken. */
    protected fun rejected(call: String, arg: String = ""): String = page.run(
        "try { await massimo.core.$call($arg); return ''; } catch (e) { return String((e && e.message) || e); }",
        "core.$call($arg), rejected",
    ) as String

    /**
     * showCard shows the card of the server on the phone where the page open does not hold it: on the Settings page, which has
     * it in every mode (AP MobileApp v2.7, D215-A).
     */
    protected fun showCard() {
        page.waitFor("!document.getElementById('core-card').classList.contains('hidden') || !!document.querySelector('#page-links .page-link[data-view=app]')", "the page links")
        if (page.eval("document.getElementById('core-card').classList.contains('hidden')", "the card hidden") == "true") {
            page.click("#page-links .page-link[data-view=app]")
        }
        page.waitFor("!document.getElementById('core-card').classList.contains('hidden')", "the card")
    }

    /** openOnPhone opens the phone's server as the card's "Open on this phone" does, and waits for the server's page. */
    protected fun openOnPhone() {
        page.waitFor("!document.getElementById('core-open').classList.contains('hidden')", "the card's Open on this phone")
        showCard()
        page.click("#core-open")
        page.waitFor(
            "location.href.startsWith('https://127.0.0.1:8099/') && document.readyState === 'complete' && typeof signIn === 'function'",
            "the phone's server's page",
        )
    }

    /** toConnect goes back to the connect page, by the server page's Select server. */
    protected fun toConnect() {
        page.click("#menu-servers")
        page.waitConnectPage("the connect page again", "typeof massimo.core === 'object'")
    }

    /**
     * session is the token of a session that the server page's own sign-in makes for the owner with [password], or
     * [REFUSED] where it is refused as a wrong password. The page is the server's, so [openOnPhone] comes first.
     */
    protected fun session(password: String): String = page.run(
        "try { return (await signIn('$OWNER', '$password')).token; } catch (e) { return e && e.status === 401 ? '$REFUSED' : String(e && (e.message || e.status)); }",
        "the page's sign-in",
    ) as String

    /** served waits until the phone's own server answers at the loopback, and the status says it runs. */
    protected fun served() {
        Wait.until("the phone's own server answers at the loopback") { Local.answers() }
        Wait.until("the status says the server runs") {
            val s = Local.status()
            s.optBoolean("running") && !s.optBoolean("starting")
        }
    }

    /** closed waits until nothing listens at the phone's own port, which is before the core's Stop has returned: [stopped] waits for that too. */
    protected fun closed(what: String = "the phone's own port closed") {
        Wait.until(what, Local.STOPPED_MS) { !Local.listening() }
    }

    /**
     * stopped waits until the phone's server is off as the app sees it: nothing listens at the port, [closed], and the
     * status says the core does not run. The port closes a moment before the core's Stop returns, and the status says
     * "running" until its run is cleared, after the store is closed; the app opens the server, and sends it a request, only
     * where the status says it runs (AddonClient.serves), so that a test that goes on to ask whether the app does, or
     * to read the status, waits for both.
     */
    protected fun stopped(what: String = "the phone's own port closed") {
        closed(what)
        Wait.until("the status says the core stopped", Local.STOPPED_MS) { !Local.status().getBoolean("running") }
    }

    /** setupDone waits until the add-on's screen, which the mode Always opens, is gone and the app is in front again. */
    protected fun setupDone() {
        Wait.until("the add-on's screen gone and the app in front") { !Local.addonShown() && Local.inFront() }
    }

    protected companion object {
        const val OWNER = "anna"
        const val REFUSED = "refused"

        /** PASSWORD is a password the rules take: long enough, not common, holding neither the owner's name nor the phone's. */
        const val PASSWORD = "lantern-orbit-4821"
    }
}
