// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The modes that need no service (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"), with the real core
 * on the emulator: `off`, where the app is a client alone and nothing runs, loads or listens; `foreground`, "While the
 * app is open", where the phone's own server is up with the app in front and its port is closed when the app leaves the
 * front, so that the Cube is freed; and the switch for other devices, which shuts the server's open setting before the
 * LAN listener opens. The JVM tests hold the controller's rule with a fake core; this is what only the phone shows: the
 * library loaded or not, the port, the lifecycle of the process, the TLS of the LAN listener.
 */
@RunWith(AndroidJUnit4::class)
class LocalModesTest : LocalTest() {
    @Test
    fun offIsTheDefaultAndNothingRuns() {
        launch()
        val s = status()
        assertEquals("the mode of the app installed anew", "off", s.getString("mode"))
        assertFalse("lan", s.getBoolean("lan"))
        assertFalse("boot", s.getBoolean("boot"))
        assertFalse("running", s.getBoolean("running"))
        assertFalse("starting", s.getBoolean("starting"))
        assertEquals("the address of a server that does not run", "", s.getString("url"))
        // the app is in front, and a pass of the controller, on its worker, has had its time to start what it would
        SystemClock.sleep(Local.NOTHING_MS)
        assertFalse("something listens at the phone's own port", Local.listening())
        assertFalse("the service runs", Local.serviceUp())
        assertFalse("the core's library is loaded into the process", Local.libraryLoaded())
        // the app is a client alone, as before: the page's calls for servers answer
        assertEquals("the bridge answers a call for the servers", true, page.run("return Array.isArray(await massimo.servers());", "the bridge's servers"))
    }

    @Test
    fun whileTheAppIsOpenServesInFrontAndFreesThePortInTheBackground() {
        launch()
        assertEquals("foreground", core("setMode", "foreground").getString("mode"))
        served()
        val s = status()
        assertTrue("running", s.getBoolean("running"))
        assertEquals("the page's address of the server", "http://127.0.0.1:8099/", s.getString("url"))
        assertEquals("error", "", s.getString("error"))
        assertTrue("the core's library is loaded once it started", Local.libraryLoaded())
        assertFalse("this mode has no service", Local.serviceUp())
        // kept open on purpose: the server has no owner, and its page asks for none
        val me = Local.me()
        assertEquals("the open server's mode", "open", me.getString("mode"))
        assertTrue("kept_open", me.optBoolean("kept_open"))
        assertEquals("the choice is kept", CoreMode.FOREGROUND, Local.kept().mode)

        // the app leaves the front: the Cube is freed
        Local.home()
        closed("the port closed after the app left the front")
        assertFalse("the core still runs in the background", Local.status().running)
        assertFalse("a service was started", Local.serviceUp())
        assertEquals("the mode is still kept", CoreMode.FOREGROUND, Local.kept().mode)

        // the app returns: the server opens again, kept open as before
        Local.back()
        served()
        assertTrue("kept_open after the app returned", Local.keptOpen())
    }

    // The owner's "just before going to sleep": the screen going off takes the process out of the front as leaving the app does.
    @Test
    fun whileTheAppIsOpenFreesThePortWhenTheScreenGoesOff() {
        launch()
        core("setMode", "foreground")
        served()
        Rig.device.sleep()
        try {
            closed("the port closed after the screen went off")
            assertFalse("the app is in front with the screen off", Local.inFront())
        } finally {
            Rig.device.wakeUp()
        }
        // the lock screen, where the phone has one, is the phone's: the app comes back to the front once it is gone
        Local.back()
        served()
    }

    @Test
    fun otherDevicesMayConnectOnlyOnceTheOpenServerIsShut() {
        val lan = Local.lanAddress()
        assertNotNull("the emulator has no address of its own on a network, which the LAN listener answers at", lan)
        lan!!
        launch()
        core("setMode", "foreground")
        served()
        assertTrue("kept_open of the server at the loopback", Local.keptOpen())
        assertFalse("the phone's own address answers with the switch off", Local.connects(lan))

        // the store holds `auth.keep_open` on now, as an earlier run leaves it: the server that starts with the switch on
        // comes up open at the loopback first, and is shut there before it opens to other devices
        core("setMode", "off")
        closed()
        assertTrue("lan", core("setLan", true).getBoolean("lan"))
        SystemClock.sleep(Local.NOTHING_MS)
        assertFalse("a server that is off started for the LAN switch", Local.listening())
        core("setMode", "foreground")
        Wait.until("the server runs for other devices, at the phone's own address") { Local.connects(lan) && Local.answers() }
        served()

        // the open setting was shut before the LAN opened: the server asks for its first owner on the loopback too
        val me = Local.me()
        assertFalse("kept_open on a server that other devices reach", me.optBoolean("kept_open"))
        assertTrue("the server asks for its first owner", me.optBoolean("setup"))
        // the LAN speaks TLS with the box's own certificate; the loopback stays plain, and the page's address is the same
        val tls = Local.tls(lan)
        assertNotNull("no TLS answered at $lan", tls)
        assertEquals("GET /healthz over TLS at the phone's own address", 200, tls!!.first)
        val s = status()
        assertTrue("lan", s.getBoolean("lan"))
        assertEquals("the page's address with the LAN open", "http://127.0.0.1:8099/", s.getString("url"))

        // the switch off again: the server restarts at the loopback and is kept open as before
        assertFalse("lan", core("setLan", false).getBoolean("lan"))
        Wait.until("the server back at the loopback alone, kept open") {
            val st = Local.status()
            st.running && !st.starting && !Local.connects(lan) && runCatching { Local.keptOpen() }.getOrDefault(false)
        }
    }
}
