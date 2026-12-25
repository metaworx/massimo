// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The mode `permanent`, "Always" (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"), with the real
 * add-on and core on the emulator: the add-on's `CoreService` as the system lists it (a foreground service of the type
 * `connectedDevice`, its notification, its Wi-Fi lock), the server that answers with the app in the background, the
 * notification's "Switch off", the way back to the mode that needs no service, and what the add-on's own screen, which the
 * app opens for this mode, asks of the phone (the notification permission, the battery list). The tests that are not about
 * the permissions give the add-on the notification permission and the battery exemption first, so that no dialog and no
 * system screen comes in front.
 */
@RunWith(AndroidJUnit4::class)
class LocalServiceTest : LocalTest() {
    @Test
    fun alwaysRunsInTheBackgroundAndTheNotificationSwitchesItOff() {
        Local.grantNotifications()
        Local.exempt()
        launchOwned()
        assertEquals("permanent", core("setMode", "permanent").getString("mode"))
        Wait.until("the service runs as a foreground service of the type connectedDevice") { Local.serviceForeground() }
        setupDone()
        served()
        Wait.until("the service's notification is posted") { Local.notified() }
        Wait.until("the service holds its Wi-Fi lock") { Local.wifiLocked() }
        val s = status()
        assertTrue("notifications", s.getBoolean("notifications"))
        assertTrue("battery", s.getBoolean("battery"))
        assertFalse("needs_setup", s.getBoolean("needs_setup"))
        assertEquals("the choice is kept", "permanent", Local.keptMode())

        // the app leaves the front, as it does for another app or the screen turning off: the server stays
        Local.home()
        SystemClock.sleep(Local.NOTHING_MS)
        assertTrue("the server stopped with the app in the background", Local.answers())
        assertTrue("the service stopped with the app in the background", Local.serviceForeground())
        assertTrue("the Wi-Fi lock was let go with the app in the background", Local.wifiLocked())

        // "Switch off" in the notification: the mode off, the server and the service end
        Local.switchOff()
        closed("the port closed after Switch off")
        Wait.until("the service ended") { !Local.serviceUp() }
        Wait.until("the notification gone") { !Local.notified() }
        Wait.until("the Wi-Fi lock let go") { !Local.wifiLocked() }
        assertEquals("the mode kept after Switch off", "off", Local.keptMode())
        Wait.until("the status says the core stopped") { !Local.status().getBoolean("running") }
        Local.closeShade()
    }

    // A double tap on "Switch off": the first command ends the service, the second finds none and starts a new one, which the
    // controller does not count. That one must stop itself and hold nothing (a notification, a Wi-Fi lock), and the mode stays off.
    @Test
    fun aSecondSwitchOffToAStoppedServiceLeavesNothingRunning() {
        Local.grantNotifications()
        Local.exempt()
        launchOwned()
        core("setMode", "permanent")
        Wait.until("the service runs as a foreground service of the type connectedDevice") { Local.serviceForeground() }
        setupDone()
        served()
        Local.switchOff()
        closed("the port closed after the first Switch off")
        Wait.until("the service ended") { !Local.serviceUp() }
        Wait.until("the notification gone") { !Local.notified() }
        Wait.until("the Wi-Fi lock let go") { !Local.wifiLocked() }
        Local.closeShade()

        Local.sendSwitchOff()
        SystemClock.sleep(Local.NOTHING_MS)
        assertFalse("the second Switch off left a service running", Local.serviceUp())
        assertFalse("the second Switch off left a notification", Local.notified())
        assertFalse("the second Switch off left the Wi-Fi lock held", Local.wifiLocked())
        assertFalse("the server listens", Local.listening())
        assertEquals("the mode stays off", "off", Local.keptMode())
        assertFalse("the core runs", Local.status().getBoolean("running"))
        // and the service can be switched on again: the second command left nothing behind that stands in the way
        assertEquals("permanent", core("setMode", "permanent").getString("mode"))
        Wait.until("the service runs again") { Local.serviceForeground() }
        setupDone()
        served()
    }

    @Test
    fun alwaysGivesWayToWhileTheAppIsOpenAndToOffThroughTheBridge() {
        Local.grantNotifications()
        Local.exempt()
        launchOwned()
        core("setMode", "permanent")
        Wait.until("the service runs") { Local.serviceForeground() }
        setupDone()
        served()

        // the mode without a service: the service ends, the server stays while the app is in front
        assertEquals("foreground", core("setMode", "foreground").getString("mode"))
        Wait.until("the service ended") { !Local.serviceUp() }
        Wait.until("the notification gone") { !Local.notified() }
        Wait.until("the Wi-Fi lock let go") { !Local.wifiLocked() }
        assertTrue("the server stopped with the service", Local.answers())
        assertTrue("running", status().getBoolean("running"))
        // and it follows the app again
        Local.home()
        closed("the port closed after the app left the front")
        Local.back()
        served()

        // off ends everything
        assertEquals("off", core("setMode", "off").getString("mode"))
        closed("the port closed after the mode off")
        assertFalse("the service runs", Local.serviceUp())
        assertEquals("the mode kept", "off", Local.keptMode())
    }

    @Test
    fun alwaysOpensTheBatteryListAndTheAppIsBackAfterBack() {
        Local.grantNotifications()
        launchOwned()
        assertFalse("the add-on is exempt from battery optimisation before the test", status().getBoolean("battery"))
        core("setMode", "permanent")
        // the add-on's screen asks for what the mode needs: the notification permission is given, so the service starts
        // and the phone's list of apps that battery optimisation leaves out comes next, in the system's Settings
        assertTrue("the system's Settings did not come in front", Rig.device.wait(Until.hasObject(By.pkg("com.android.settings")), SETTINGS_MS))
        // it does not stop the server, which is not the app's screen
        Wait.until("the service runs with the Settings in front") { Local.serviceForeground() }
        Wait.until("the server answers with the Settings in front") { Local.answers() }
        assertFalse("battery", Local.status().getBoolean("battery"))
        Local.leaveSettings()
        setupDone()
        assertFalse("the system's Settings stays open", Local.settingsShown())
        val s = status()
        assertEquals("permanent", s.getString("mode"))
        assertFalse("battery", s.getBoolean("battery"))
        assertTrue("running", s.getBoolean("running"))
    }

    @Test
    fun alwaysAskedForTheNotificationsAndRefusedStillRuns() {
        Local.exempt()
        launchOwned()
        assertFalse("the notification permission is given before the test", status().getBoolean("notifications"))
        core("setMode", "permanent")
        // the phone asks once, in its own dialog, for the add-on
        val deny = Rig.device.wait(Until.findObject(By.res("com.android.permissioncontroller", "permission_deny_button")), SETTINGS_MS)
        assertNotNull("no dialog for the notification permission; the system shows: ${Prompt.systemTexts()}", deny)
        deny!!.click()
        setupDone()
        Wait.until("the status says the notifications are refused") { !Local.status().getBoolean("notifications") }
        // a refusal does not stop the service or the server, which Android then lists in its task manager alone
        Wait.until("the service runs as a foreground service") { Local.serviceForeground() }
        served()
        assertFalse("a refused notification is posted", Local.notified())
        assertFalse("notifications", status().getBoolean("notifications"))
    }

    private companion object {
        const val SETTINGS_MS = 15_000L
    }
}
