// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.util.Collections
import java.util.concurrent.atomic.AtomicInteger

/**
 * The modes that need no service (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"), with the real
 * add-on and core on the emulator: `off`, where the app is a client alone and nothing runs, loads or listens;
 * `foreground`, "While the app is open", where the phone's own server is up with the app in front and its port is closed
 * when the app leaves the front, so that the Cube is freed; and the switch for other devices, which opens the server to the
 * LAN in TLS. The JVM tests hold the controller's rule with a fake core and the link with fakes; this is what only the phone
 * shows: the two apps bound to each other, the library loaded or not, the port, the lifecycle of the app's process reaching
 * the add-on.
 */
@RunWith(AndroidJUnit4::class)
class LocalModesTest : LocalTest() {
    @Test
    fun offIsTheDefaultAndNothingRuns() {
        launch()
        val s = status()
        assertEquals("the add-on, installed and signed as the app is", "ok", s.getString("addon"))
        assertEquals("the mode of the add-on installed anew", "off", s.getString("mode"))
        assertFalse("lan", s.getBoolean("lan"))
        assertFalse("boot", s.getBoolean("boot"))
        assertFalse("running", s.getBoolean("running"))
        assertFalse("starting", s.getBoolean("starting"))
        assertFalse("needs_setup", s.getBoolean("needs_setup"))
        assertEquals("the address of a server that does not run", "", s.getString("url"))
        // the app is in front, and a pass of the add-on's controller, on its worker, has had its time to start what it would
        SystemClock.sleep(Local.NOTHING_MS)
        assertFalse("something listens at the phone's own port", Local.listening())
        assertFalse("the service runs", Local.serviceUp())
        // the app has the add-on bound, its process up, and yet the core's library is not loaded into it
        assertTrue("the app has not bound the add-on", Local.linkUp())
        assertNotNull("the add-on's process is not up, so that its library says nothing", Local.pid())
        assertFalse("the core's library is loaded into the add-on's process", Local.libraryLoaded())
        // the app is a client alone, as before: the page's calls for servers answer
        assertEquals("the bridge answers a call for the servers", true, page.run("return Array.isArray(await massimo.servers());", "the bridge's servers"))
    }

    @Test
    fun whileTheAppIsOpenServesInFrontAndFreesThePortInTheBackground() {
        launchOwned()
        assertEquals("foreground", core("setMode", "foreground").getString("mode"))
        served()
        val s = status()
        assertTrue("running", s.getBoolean("running"))
        assertEquals("the page's address of the server", "https://127.0.0.1:8099/", s.getString("url"))
        assertEquals("error", "", s.getString("error"))
        assertTrue("the core's library is loaded once it started", Local.libraryLoaded())
        assertFalse("this mode has no service", Local.serviceUp())
        assertEquals("the choice is kept", "foreground", Local.keptMode())

        // the app leaves the front: the add-on is told so, and the Cube is freed
        Local.home()
        stopped("the port closed after the app left the front")
        assertFalse("a service was started", Local.serviceUp())
        assertEquals("the mode is still kept", "foreground", Local.keptMode())

        // the app returns: the server is up again
        Local.back()
        served()
    }

    // The switch for other devices: off, the server listens at the loopback alone; on, at the phone's own address too, in TLS by
    // the phone's own certificate authority, and a caller from another address is answered in TLS alone. Its certificate names
    // the phone's address, its link holds it and it is announced on the LAN, all from the listing of the phone's interfaces.
    @Test
    fun otherDevicesConnectInTlsOnlyWhereSwitchedOn() {
        launchOwned()
        val lan = Local.lanAddress()
        core("setMode", "foreground")
        served()
        assertFalse("the server listens beyond the loopback with the switch off", Local.connects(lan))

        assertTrue("lan", core("setLan", true).getBoolean("lan"))
        Wait.until("the server listens at the phone's own address") { Local.connects(lan) }
        served()
        val s = status()
        assertEquals("error", "", s.getString("error"))
        assertEquals("the page's address of the server stays", "https://127.0.0.1:8099/", s.getString("url"))
        val (code, ca) = Local.get("ca.crt")
        assertEquals("the phone's certificate authority", 200, code)
        assertEquals("TLS at the phone's own address, by that authority", 200, Local.tls(lan, "healthz", ca))
        assertEquals("plain HTTP to another device", 302 to "https://$lan:8099/healthz", Local.fromAnotherAddress(lan, "healthz"))
        assertEquals("plain HTTP at the loopback", 302 to "https://127.0.0.1:8099/healthz", Local.plain("127.0.0.1", "healthz"))

        // what another device finds the server by: the certificate names the phone's address, the link holds it
        val names = Local.certificateNames(lan, ca)
        assertTrue("the certificate names the phone's address $lan: $names", lan in names)
        openOnPhone()
        val token = session(PASSWORD)
        assertNotEquals("no session for the link", REFUSED, token)
        toConnect()
        val (linkCode, said) = Local.get("api/v1/app-link", token)
        assertEquals("the link: $said", 200, linkCode)
        val link = JSONObject(said)
        val addresses = link.getJSONArray("addresses").let { a -> (0 until a.length()).map(a::getString) }
        assertTrue("the link's addresses hold the phone's own, https://$lan:8099/: $addresses", "https://$lan:8099/" in addresses)
        assertTrue("the link names it: ${link.getString("link")}", link.getString("link").contains("&a=https://$lan:8099/"))
        // and the announcement on the LAN is made: the mDNS group was joined
        Wait.until("the server announced on the LAN") { Local.coreLog().contains("INFO announced on the LAN") }

        assertFalse("lan", core("setLan", false).getBoolean("lan"))
        Wait.until("the server no longer listens at the phone's own address") { !Local.connects(lan) }
        served()
    }

    // The phone's server is at a port any program of the phone may take while it is off (docs/app.md, "The
    // server on the phone", Limits). The app holds a session of it, and is asked to check it, as the list does, and to sign
    // it out: nothing it holds goes to the port. The JVM tests hold the API client; this is the app's own wiring of it to
    // the add-on's word.
    @Test
    fun nothingTheAppHoldsGoesToThePortWhileTheServerIsOff() {
        launchOwned()
        core("setMode", "foreground")
        served()
        openOnPhone()
        val token = session(PASSWORD)
        assertNotEquals("the owner was not signed in", REFUSED, token)
        page.run("await setToken('$token'); return true;", "the page's session handed to the app")
        assertEquals("the app holds the session", token, page.run("return await massimo.token();", "the session the app holds"))
        toConnect()
        core("setMode", "off")
        stopped()
        Impostor().use { other ->
            val before = other.connections()
            onSaved("await massimo.session(s.id, url);", "the held session checked")
            onSaved("try { await massimo.signOut(s.id, url); } catch (e) { }", "the held session signed out")
            // not even a TLS hello, which this plain program would not understand as a request
            assertEquals("the app connected to the port", before, other.connections())
        }
    }

    // onSaved runs [js] in the connect page with `s`, the saved entry of the phone's server, and `url`, its address.
    private fun onSaved(js: String, what: String) {
        page.run(
            "const url = 'https://127.0.0.1:8099/'; const s = (await massimo.servers()).find((x) => x.lan === url || x.remote === url); $js return true;",
            what,
        )
    }

    // The owner's "just before going to sleep": the screen going off takes the app's process out of the front as leaving the app does.
    @Test
    fun whileTheAppIsOpenFreesThePortWhenTheScreenGoesOff() {
        launchOwned()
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
}

// Impostor is another program of the phone at the server's port while the server is off: it answers every request as if
// all were well and keeps each request's head.
private class Impostor : AutoCloseable {
    private val socket = ServerSocket(Local.PORT, BACKLOG, InetAddress.getByName("127.0.0.1"))
    private val heard = Collections.synchronizedList(mutableListOf<String>())
    private val taken = AtomicInteger()

    init {
        Thread {
            while (!socket.isClosed) {
                try {
                    socket.accept().use { c ->
                        taken.incrementAndGet()
                        c.soTimeout = READ_MS
                        val r = c.getInputStream().bufferedReader()
                        heard.add(generateSequence { r.readLine()?.takeIf(String::isNotEmpty) }.joinToString("\n"))
                        c.getOutputStream().write("HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\n{}".toByteArray())
                    }
                } catch (e: IOException) {
                    // a connection that sent nothing, or the socket closed at the test's end
                }
            }
        }.apply { isDaemon = true }.start()
    }

    fun requests(): List<String> = synchronized(heard) { heard.toList() }

    /** connections is how many were taken, whatever they sent. */
    fun connections(): Int = taken.get()

    override fun close() = socket.close()

    private companion object {
        const val BACKLOG = 8
        const val READ_MS = 5000
    }
}
