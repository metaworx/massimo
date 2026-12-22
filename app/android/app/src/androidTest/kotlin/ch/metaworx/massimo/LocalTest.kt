// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.core.app.ActivityScenario
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule

/**
 * LocalTest is a test of the server on the phone (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone")
 * with the real core: the app as installed anew (the orchestrator clears its data before each test, so that the mode is
 * off and nothing runs), driven by the connect page's bridge, `massimo.core`, as the page's card drives it, and read
 * back from outside: the port, the service, the notification and the Wi-Fi lock, as [Local] sees them. Skipped where
 * this build has no core ([Local.built]). Whatever a test came to, [Local.stopAll] brings what it started to an end.
 */
abstract class LocalTest {
    private var scenario: ActivityScenario<MainActivity>? = null

    /** sc is the activity the test drives. */
    protected val sc: ActivityScenario<MainActivity> get() = scenario ?: throw AssertionError("the activity was not launched")

    /** page is its WebView. */
    protected lateinit var page: Page

    /**
     * capture keeps what a failure showed, with the status and what the system shows of the server, then brings to an end
     * what the test started, closes the activity and takes the app's tasks out of recents ([Rig.removeTasks]).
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
                    Rig.removeTasks()
                }
            }
        },
    )

    @Before
    fun start() {
        assumeTrue(
            "this app has no server on the phone here: app/android/core/core.aar was not there when it was made (make app-core-android), or the phone is 32-bit and below Android 11",
            Local.built,
        )
        Rig.quiet()
        // the app as installed anew: the mode off, and nothing that listens or runs
        assertEquals("the choices of the app installed anew", CoreSettings(), Local.kept())
        assertFalse("something listens at the phone's own port before the test started", Local.listening())
        assertFalse("the service runs before the test started", Local.serviceUp())
    }

    /** launch starts the activity and waits for the connect page with the bridge's `core`. */
    protected fun launch() {
        scenario = ActivityScenario.launch(MainActivity::class.java)
        page = Page(sc)
        page.waitConnectPage("the connect page, its bridge with the server on the phone", "typeof massimo.core === 'object'")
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

    /** served waits until the phone's own server answers at the loopback, and the status says it runs. */
    protected fun served() {
        Wait.until("the phone's own server answers at the loopback") { Local.answers() }
        Wait.until("the status says the server runs") { Local.status().running && !Local.status().starting }
    }

    /** closed waits until nothing listens at the phone's own port. */
    protected fun closed(what: String = "the phone's own port closed") {
        Wait.until(what, Local.STOPPED_MS) { !Local.listening() }
    }
}
