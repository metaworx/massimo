// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.Activity
import android.app.Instrumentation
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.json.JSONArray
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.util.concurrent.CopyOnWriteArrayList

/**
 * The add-on "Massimo Server" as the app and the system find it (AP MobileApp v2.0, Block 7; docs/app.md, "The server on
 * the phone"), on the emulator: absent, signed with another key, asked by an app that is not its own, stopped and removed
 * while the app has it bound. The JVM tests hold the rules (`AddonRuleTest`, `CallerCheckTest`, `AddonClientTest`); this
 * is what only two installed apps show. The connect page's card has the server's choices only where the add-on can be had
 * (the emulator's x86_64 has no ARM, the add-on's architecture), so that a page loaded with no add-on installed has no
 * card here: the card's offer is shown where the add-on goes from under a page that is shown.
 */
@RunWith(AndroidJUnit4::class)
class LocalAddonTest : LocalTest() {
    @Test
    fun removedWhileBoundTheCardOffersItAndTheAppGoesOn() {
        launchOwned()
        core("setMode", "foreground")
        served()
        page.waitFor("!document.getElementById('core-modes').classList.contains('hidden')", "the card's modes")

        // the add-on removed while the app has it bound and the server runs
        Local.uninstall()
        closed("the port closed once the add-on is gone")
        page.waitFor("$MODES_HIDDEN && !$GET_HIDDEN", "the card offering the add-on, its modes hidden")
        page.waitFor("document.getElementById('core-status').textContent === t('connect.coreAbsent')", "the card saying that the add-on is absent")
        val s = status()
        assertEquals("absent", s.getString("addon"))
        assertEquals("off", s.getString("mode"))
        assertFalse("running", s.getBoolean("running"))
        assertEquals("the calls that change the server are refused", Rig.app.getString(R.string.err_no_addon), rejected("setMode", "'foreground'"))
        assertEquals("and the setup", Rig.app.getString(R.string.err_no_addon), rejected("setup"))

        // "Get the add-on" opens its download page in the browser, which the test takes and does not open
        val opened = CopyOnWriteArrayList<Intent>()
        val monitor = object : Instrumentation.ActivityMonitor() {
            override fun onStartActivity(intent: Intent): Instrumentation.ActivityResult? {
                if (intent.action != Intent.ACTION_VIEW) return null
                opened.add(intent)
                return Instrumentation.ActivityResult(Activity.RESULT_CANCELED, null)
            }
        }
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        instrumentation.addMonitor(monitor)
        try {
            showCard()
            page.click("#core-get")
            Wait.until("the add-on's download page asked for") { opened.isNotEmpty() }
        } finally {
            instrumentation.removeMonitor(monitor)
        }
        assertEquals("the foss build's page", BuildConfig.ADDON_PAGE, opened.first().dataString)

        // the app goes on: its page answers, and the add-on installed again is taken in without a reload
        assertEquals(true, page.run("return Array.isArray(await massimo.servers());", "the bridge's servers"))
        Local.install(Rig.serverApk)
        page.waitFor("!$MODES_HIDDEN && $GET_HIDDEN", "the card's modes back")
        assertEquals("ok", status().getString("addon"))
    }

    @Test
    fun absentAtTheStartTheCardIsOnlyWhereTheAddOnCanBeHad() {
        Local.uninstall()
        launch("typeof massimo === 'object' && typeof conn === 'object' && !!conn.bridge")
        assertEquals("absent", Local.status().getString("addon"))
        if (Build.SUPPORTED_ABIS.contains("arm64-v8a")) {
            page.waitFor("typeof massimo.core === 'object' && !$GET_HIDDEN", "the card offering the add-on")
        } else {
            // the add-on is published for 64-bit ARM, which this phone has not: no card, as where the app has no add-on
            page.waitFor("typeof massimo.core === 'undefined' && document.getElementById('core-card').classList.contains('hidden')", "no card")
        }
        assertEquals("the app is a client as before", true, page.run("return Array.isArray(await massimo.servers());", "the bridge's servers"))
    }

    @Test
    fun anAddOnSignedWithAnotherKeyIsNeverBound() {
        Local.uninstall()
        Local.install(Rig.serverOtherApk)
        assertFalse("the other add-on is signed with the app's key", Local.signedAsApp())
        launch()
        val s = status()
        assertEquals("untrusted", s.getString("addon"))
        assertEquals("off", s.getString("mode"))
        page.waitFor("$MODES_HIDDEN && $GET_HIDDEN", "the card with neither modes nor the offer")
        page.waitFor("document.getElementById('core-status').textContent === t('connect.coreUntrusted')", "the card saying that the add-on is not signed as Massimo")
        assertEquals("refused", Rig.app.getString(R.string.err_no_addon), rejected("setMode", "'foreground'"))
        // the app, in front and asked, has had its time to bind what it would, and nothing of the other's has started
        SystemClock.sleep(Local.NOTHING_MS)
        assertNull("the other-signed add-on's process was started", Local.pid())
        assertFalse("the app bound the other-signed add-on", Local.linkUp())
        assertFalse(Local.listening())
    }

    // The add-on's service is exported, so that any app binds it: what keeps it is the check in every call. The test APK is such an
    // app, signed with the very key, and so refused by its package alone (StrangerActivity).
    @Test
    fun anAppThatIsNotTheAddOnsOwnIsRefused() {
        launch()
        assertEquals("ok", status().getString("addon"))
        val run = "run${SystemClock.elapsedRealtimeNanos()}"
        val test = InstrumentationRegistry.getInstrumentation().context.packageName
        assertNotEquals("the stranger is the app itself", Rig.app.packageName, test)
        Local.show("$test/ch.metaworx.massimo.StrangerActivity", "--es run $run --es addon ${Local.ADDON}")
        Wait.until("the stranger's calls all made") { Local.logged(TAG).contains("$run done") || Local.logged(TAG).contains("$run unbound") }
        val said = Local.logged(TAG).lines().mapNotNull { it.substringAfter("$TAG", "").substringAfter("$run ", "").takeIf(String::isNotEmpty) }
        assertTrue("the stranger did not bind the add-on: $said", said.contains("bound"))
        for (call in listOf("protocol", "status", "setMode", "setLan", "setBoot", "attach", "detach", "foreground", "createOwner", "setPassword", "users", "setMaintenance", "deleteData")) {
            assertTrue("$call was not refused: $said", said.contains("$call SecurityException"))
        }
        // and nothing was changed by what it asked
        assertEquals("off", Local.keptMode())
        assertEquals("off", Local.status().getString("mode"))
        assertFalse("a user was made", Local.status().getBoolean("owner"))
        assertEquals("a user was made", 0, (page.run("return await massimo.core.users();", "the users") as JSONArray).length())
        assertFalse(Local.listening())
        assertFalse(Local.serviceUp())
    }

    // A process that is stopped or killed under the app: the app must go on, and bind it again while it is in front. None of the
    // waits below asks the status first, which would bind anew itself.
    @Test
    fun stoppedWhileBoundTheAppStaysAndBindsItAnew() {
        launchOwned()
        core("setMode", "foreground")
        served()
        val before = Local.pid()
        assertNotNull("the add-on's process", before)

        // stopped as the user's Force stop does: Android ends the binding for good, and the app makes a new one at once
        Rig.device.executeShellCommand("am force-stop ${Local.ADDON}")
        Wait.until("the add-on bound again, in a process of its own, and its server back", Local.STOPPED_MS) {
            Local.pid().let { it != null && it != before } && Local.answers()
        }
        page.waitFor("!$MODES_HIDDEN", "the card with the modes again")
        val s = status()
        assertEquals("ok", s.getString("addon"))
        assertEquals("the mode kept", "foreground", s.getString("mode"))

        // and a process that is killed, as one short of memory is: Android starts it again for the binding the app kept
        val second = Local.pid()
        Local.root("kill $second")
        Wait.until("the add-on's process started again and its server back", Local.STOPPED_MS) {
            Local.pid().let { it != null && it != second } && Local.answers()
        }
        served()
        assertEquals("ok", status().getString("addon"))
        assertEquals("the bridge answers", true, page.run("return Array.isArray(await massimo.servers());", "the bridge's servers"))
    }

    private companion object {
        const val TAG = "MassimoStranger"
        const val MODES_HIDDEN = "document.getElementById('core-modes').classList.contains('hidden')"
        const val GET_HIDDEN = "document.getElementById('core-get').classList.contains('hidden')"
    }
}
