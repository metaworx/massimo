// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.SocketTimeoutException
import java.util.Base64
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

class RouteProxyTest {
    private val closeables = mutableListOf<AutoCloseable>()

    @After
    fun close() = closeables.forEach { runCatching { it.close() } }

    // box is a server that answers each connection with its greeting and then echoes it.
    private fun box(greeting: String): ServerSocket {
        val s = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
        closeables.add(s)
        thread(isDaemon = true) {
            while (true) {
                val c = try {
                    s.accept()
                } catch (e: IOException) {
                    break
                }
                thread(isDaemon = true) {
                    runCatching {
                        c.getOutputStream().write(greeting.toByteArray())
                        c.getInputStream().copyTo(c.getOutputStream())
                    }
                }
            }
        }
        return s
    }

    private fun proxy(to: ServerSocket, headMs: Int = 5000, max: Int = 64, failed: () -> Unit = {}, port: Int = to.localPort): RouteProxy =
        RouteProxy("massimo.example.invalid:443", { Socket().apply { connect(InetSocketAddress("127.0.0.1", port), 2000) } }, "realm", "secret", failed, headMs, max)
            .also { closeables.add(it) }

    private fun client(p: RouteProxy): Socket = Socket("127.0.0.1", p.port).apply {
        soTimeout = 5000
        closeables.add(this)
    }

    private fun basic(password: String) = "Proxy-Authorization: Basic " + Base64.getEncoder().encodeToString("massimo:$password".toByteArray()) + "\r\n"

    private fun send(c: Socket, head: String) {
        c.getOutputStream().write(head.toByteArray())
        c.getOutputStream().flush()
    }

    private fun connect(c: Socket, target: String = "massimo.example.invalid:443", auth: String = basic("secret")): String {
        send(c, "CONNECT $target HTTP/1.1\r\nHost: $target\r\n$auth\r\n")
        return head(c.getInputStream())
    }

    private fun head(input: InputStream): String {
        val b = StringBuilder()
        while (!b.endsWith("\r\n\r\n")) {
            val c = input.read()
            if (c < 0) break
            b.append(c.toChar())
        }
        return b.toString()
    }

    private fun read(c: Socket, n: Int): String {
        val b = ByteArray(n)
        var at = 0
        while (at < n) {
            val got = c.getInputStream().read(b, at, n - at)
            if (got < 0) break
            at += got
        }
        return String(b, 0, at)
    }

    // closed reports whether the other side of [c] ends the connection, without a byte more.
    private fun closed(c: Socket): Boolean = try {
        c.getInputStream().read() < 0
    } catch (e: SocketTimeoutException) {
        false
    } catch (e: IOException) {
        true
    }

    @Test
    fun itTunnelsToItsDialAlone() {
        val p = proxy(box("box"))
        val c = client(p)
        assertTrue(connect(c).startsWith("HTTP/1.1 200 "))
        assertEquals("box", read(c, 3))
        send(c, "ping")
        assertEquals("ping", read(c, 4))
    }

    @Test
    fun itListensOnTheLoopbackAloneAtAPortOfItsOwn() {
        val to = box("box")
        val a = proxy(to)
        assertNotEquals(a.port, proxy(to).port)
        val others = java.net.NetworkInterface.getNetworkInterfaces().asSequence()
            .flatMap { it.inetAddresses.asSequence() }.filter { !it.isLoopbackAddress && it is java.net.Inet4Address }
        for (address in others) {
            val reached = runCatching { Socket().use { it.connect(InetSocketAddress(address, a.port), 500) } }.isSuccess
            assertTrue("reached at $address", !reached)
        }
    }

    @Test
    fun anotherNameOrPortAndAnotherMethodAreRefused() {
        val p = proxy(box("box"))
        for (target in listOf("other.example.invalid:443", "massimo.example.invalid:8443", "127.0.0.1:443")) {
            val c = client(p)
            assertTrue(target, connect(c, target).startsWith("HTTP/1.1 403 "))
            assertTrue(target, closed(c))
        }
        val c = client(p)
        send(c, "GET http://massimo.example.invalid/ HTTP/1.1\r\n${basic("secret")}\r\n")
        assertTrue(head(c.getInputStream()).startsWith("HTTP/1.1 405 "))
    }

    @Test
    fun thePasswordIsAskedAndAWrongOneRefused() {
        val p = proxy(box("box"))
        val c = client(p)
        val asked = connect(c, auth = "")
        assertTrue(asked, asked.startsWith("HTTP/1.1 407 "))
        assertTrue(asked, asked.contains("Proxy-Authenticate: Basic realm=\"realm\""))
        assertTrue(connect(c, auth = basic("wrong")).startsWith("HTTP/1.1 407 "))
        // asked again on the same connection, as a browser does
        assertTrue(connect(c).startsWith("HTTP/1.1 200 "))
    }

    @Test
    fun aHeadOverTheCapOrTooSlowIsDropped() {
        val long = client(proxy(box("box")))
        runCatching { send(long, "CONNECT massimo.example.invalid:443 HTTP/1.1\r\nX: " + "a".repeat(9000)) }
        assertTrue(closed(long))
        val slow = client(proxy(box("box"), headMs = 300))
        send(slow, "CONNECT massimo.example.invalid:443 HTTP/1.1\r\n")
        assertTrue(closed(slow))
    }

    @Test
    fun aTunnelOverTheBoundIsRefused() {
        val p = proxy(box("box"), max = 1)
        val first = client(p)
        assertTrue(connect(first).startsWith("HTTP/1.1 200 "))
        val second = client(p)
        assertTrue(connect(second).startsWith("HTTP/1.1 503 "))
        assertTrue(closed(second))
    }

    // Another program that opens connections and says nothing, or nothing with the password, takes no tunnel's place.
    @Test
    fun connectionsWithoutThePasswordDoNotFillTheProxy() {
        val p = proxy(box("box"), max = 2)
        val idle = (1..40).map { client(p) }
        val asked = client(p)
        assertTrue(connect(asked, auth = "").startsWith("HTTP/1.1 407 "))
        for (i in 1..2) assertTrue("tunnel $i", connect(client(p)).startsWith("HTTP/1.1 200 "))
        // the oldest went for the newer ones: a handful wait at most
        idle.take(30).forEach { c -> assertTrue(closed(c)) }
    }

    @Test
    fun aConnectionThatSaysNothingIsDroppedSoon() {
        val c = client(RouteProxy("massimo.example.invalid:443", { Socket() }, "realm", "secret").also { closeables.add(it) })
        c.soTimeout = 3500
        assertTrue(closed(c))
    }

    @Test
    fun aConnectionTakenAsTheProxyClosesOpensNoTunnel() {
        val dialled = CountDownLatch(1)
        var p: RouteProxy? = null
        val made = RouteProxy(
            "massimo.example.invalid:443", { dialled.countDown(); Socket() }, "realm", "secret",
            accepted = { p!!.close() },
        )
        p = made
        closeables.add(made)
        val c = client(made)
        runCatching { send(c, "CONNECT massimo.example.invalid:443 HTTP/1.1\r\n${basic("secret")}\r\n") }
        assertTrue(closed(c))
        assertTrue("nothing was dialled", !dialled.await(300, TimeUnit.MILLISECONDS))
    }

    @Test
    fun aDialThatFailsIsSaid() {
        val gone = box("box").also { it.close() }
        val told = CountDownLatch(1)
        val c = client(proxy(gone, failed = told::countDown))
        assertTrue(connect(c).startsWith("HTTP/1.1 502 "))
        assertTrue(told.await(5, TimeUnit.SECONDS))
    }

    // A tunnel's two sockets closed as it opens: nothing of its threads is left uncaught, which would end the app.
    @Test
    fun aRouteClosedAsATunnelOpensThrowsNothing() {
        val thrown = java.util.Collections.synchronizedList(mutableListOf<Throwable>())
        val before = Thread.getDefaultUncaughtExceptionHandler()
        Thread.setDefaultUncaughtExceptionHandler { _, e -> thrown.add(e) }
        try {
            val to = box("box")
            repeat(100) { i ->
                val p = proxy(to)
                val c = client(p)
                send(c, "CONNECT massimo.example.invalid:443 HTTP/1.1\r\n${basic("secret")}\r\n")
                if (i % 2 == 0) head(c.getInputStream())
                p.close()
                c.close()
            }
            Thread.sleep(300)
        } finally {
            Thread.setDefaultUncaughtExceptionHandler(before)
        }
        assertEquals(emptyList<Throwable>(), thrown.toList())
    }

    @Test
    fun aRetiredRouteTakesNoConnectionAndClosesItsTunnelsLater() {
        val p = proxy(box("box"))
        val c = client(p)
        assertTrue(connect(c).startsWith("HTTP/1.1 200 "))
        assertEquals("box", read(c, 3))
        p.retire(1500)
        // a listener closes beside its thread
        assertTrue((1..50).any { runCatching { Socket("127.0.0.1", p.port).close() }.isFailure.also { gone -> if (!gone) Thread.sleep(10) } })
        send(c, "ping")
        assertEquals("ping", read(c, 4))
        assertTrue(closed(c))
    }
}
