// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.URI
import java.util.Collections
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread

/**
 * A server with a public address and a pinned CA keeps one page, the public
 * one, at home and away (AP ServerTrust, Block 13). The public address is
 * server a at 10.0.2.2, the emulator's name for the host, which its
 * certificate names; the home address is a relay of the test's own on the
 * emulator's loopback, which the test closes to leave home.
 */
class RouteTest : EmulatorTest() {
    private val route get() = (Rig.app.applicationContext as MassimoApp).route

    @Test
    fun onePageAtHomeAndAway() {
        val away = Target("https://10.0.2.2:${URI(Rig.a.url).port}/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(away.url, home.url)
            tap(id)
            card(away)
            assertTrue("through the way at home", home.count() > 0)
            assertEquals(home.url, route.base(id))
            proxyAsksItsPassword()
            signIn(away, A, keep = false)
            page.eval("window.__massimoRouteMark = true; 1", "a mark on the page")

            // away from home: the relay gone, the page moves to the public address on the request that fails
            home.close()
            Wait.until("the public way", MOVE_MS) { route.base(id) == away.url }
            stays(away, "on the public way")

            // home again: the network changes, and the page moves back
            home.open()
            val before = home.count()
            try {
                Rig.device.executeShellCommand("svc wifi disable")
                Wait.until("the way at home again", MOVE_MS) { route.base(id) == home.url }
                stays(away, "on the way at home again")
                Wait.until("through the way at home", MOVE_MS) { home.count() > before }
            } finally {
                Rig.device.executeShellCommand("svc wifi enable")
            }

            // leaving the page ends the way, and it is taken again at the next tap, the session still held
            toList()
            assertNull(route.base(id))
            assertNull(route.port)
            tap(id)
            signedIn(away)
            assertEquals(home.url, route.base(id))

            // and at the app's next start, the first server added being opened at start
            toList()
            relaunch()
            signedIn(away)
            assertEquals(home.url, route.base(id))
        }
    }

    // A box's address the app learned of (D45-A), put into the record as the answer of GET /api/v1/app-link is kept: where
    // the public address does not answer, the list finds the server there and opens its public page through it.
    @Test
    fun aLearnedAddressIsTheWayWhereThePublicOneFails() {
        val dead = Target("https://10.0.2.2:$DEAD_PORT/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(Rig.a.url, "")
            val servers = (Rig.app.applicationContext as MassimoApp).servers
            val node = servers.get(id)!!.node
            servers.save(servers.get(id)!!.toJson().put("lan", "").put("remote", dead.url))
            servers.home(id, node, listOf(home.url))
            reloadList()
            tap(id)
            card(dead)
            assertTrue("through the learned way", home.count() > 0)
            assertEquals(home.url, route.base(id))
            signIn(dead, A, keep = false)
        }
    }

    // keep adds server a with [remote] as its public address and [lan] as its home one, its CA pinned at the first
    // contact, and returns its id once the list's probe found it.
    private fun keep(remote: String, lan: String): String {
        val id = page.run(
            """
            const [r] = (await massimo.probe([${q(remote)}], ${q(Rig.a.fp)})) || [];
            if (!r || !r.ok) throw new Error("the probe found " + JSON.stringify(r));
            const s = await massimo.save({ name: ${q(A)}, node: r.node || "", lan: ${q(lan)}, remote: ${q(remote)}, fp: "", ask: "start", push: false, start: false });
            await massimo.trust(s.id, ${q(Rig.a.fp)});
            return s.id;
            """.trimIndent(),
            "adding the server",
        ) as String
        reloadList()
        Wait.until("the server's CA pinned") { server(id).optString("ca_fingerprint").isNotEmpty() }
        return id
    }

    // stays fails where the page was loaded again or lost its sign-in, or does not reach its server, [what] said.
    private fun stays(t: Target, what: String) {
        signedIn(t)
        assertEquals("$what: the page was not loaded again", "true", page.eval("window.__massimoRouteMark === true", "the mark"))
        val who = page.run("const r = await fetch('api/v1/me', { headers: { Authorization: 'Bearer ' + state.token } }); return r.status;", "who $what")
        assertEquals("$what: a request of the page's", 200, who)
    }

    // Another program on the phone reaching the port gets nothing without the process's password.
    private fun proxyAsksItsPassword() {
        val port = route.port!!
        for (auth in listOf("", "Proxy-Authorization: Basic bWFzc2ltbzpndWVzcw==\r\n")) {
            Socket("127.0.0.1", port).use { c ->
                c.soTimeout = 5000
                c.getOutputStream().write("CONNECT 10.0.2.2:${URI(Rig.a.url).port} HTTP/1.1\r\n$auth\r\n".toByteArray())
                assertEquals("HTTP/1.1 407 Proxy Authentication Required", c.getInputStream().bufferedReader().readLine())
            }
        }
    }

    // Relay passes each connection to its port on the emulator's loopback on to the host's [to].
    private class Relay(private val to: Int) : Closeable {
        private val sockets = Collections.synchronizedSet(mutableSetOf<Socket>())
        private val taken = AtomicInteger()
        private var server = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
        private val port = server.localPort
        val url = "https://127.0.0.1:$port/"

        init {
            serve(server)
        }

        fun count(): Int = taken.get()

        fun open() {
            server = ServerSocket().apply {
                reuseAddress = true
                bind(InetSocketAddress(InetAddress.getByName("127.0.0.1"), port), 50)
            }
            serve(server)
        }

        private fun serve(from: ServerSocket) = thread(isDaemon = true) {
            while (!from.isClosed) {
                val client = try {
                    from.accept()
                } catch (e: IOException) {
                    break
                }
                taken.incrementAndGet()
                thread(isDaemon = true) {
                    try {
                        val host = Socket("10.0.2.2", to)
                        sockets.add(client)
                        sockets.add(host)
                        thread(isDaemon = true) { pump(host, client) }
                        pump(client, host)
                    } catch (e: IOException) {
                        client.close()
                    }
                }
            }
        }

        private fun pump(from: Socket, into: Socket) {
            try {
                from.getInputStream().copyTo(into.getOutputStream())
            } catch (e: IOException) {
                // closed
            } finally {
                from.close()
                into.close()
            }
        }

        override fun close() {
            server.close()
            synchronized(sockets) { sockets.toList() }.forEach { it.close() }
            sockets.clear()
        }
    }

    private companion object {
        /** DEAD_PORT is a port of the host where nothing listens, one the WebView does not refuse to use. */
        const val DEAD_PORT = 61999

        const val MOVE_MS = 90_000L
    }
}
