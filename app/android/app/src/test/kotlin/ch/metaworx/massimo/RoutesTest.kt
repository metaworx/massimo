// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.InetAddress
import java.net.Socket

class RoutesTest {
    private val public = "https://massimo.example.invalid/"
    private val lan = "https://192.0.2.10:62910/"
    private val learned = "https://192.0.2.11:62910/"

    private val front = "https://192.0.2.5/"
    private val atFront = "$public at $front"

    private fun server(
        lan: String = this.lan,
        remote: String = public,
        ca: String = "key",
        home: List<String> = emptyList(),
        proxy: List<String> = emptyList(),
    ) = Server(
        id = "s", name = "Home", node = "node", lan = lan, remote = remote, fp = "", ask = Server.ASK_START, push = false,
        ca = ca, home = home, homeProxy = proxy,
    )

    // probe answers for the addresses in [up] alone, one dialled elsewhere named "<address> at <there>", keeping what was
    // asked in [asked].
    private fun probe(vararg up: String, asked: MutableList<String> = mutableListOf(), moved: Map<String, String> = emptyMap(), node: String = "node") =
        { u: String, via: String? ->
            val name = if (via == null) u else "$u at $via"
            synchronized(asked) { asked.add(name) }
            ProbeResult(u, ok = name in up, node = node, movedTo = moved[name])
        }

    @Test
    fun theBoxsWaysAreThoseOfAServerWithAPinnedCaAndAPublicHttpsAddress() {
        assertTrue(Routes.has(server()))
        assertFalse(Routes.has(server(ca = "")))
        assertFalse(Routes.has(server(remote = "")))
        assertFalse(Routes.has(server(remote = "http://massimo.example.invalid/")))
        assertFalse(Routes.has(server(lan = ""))) // nothing at home is known
        assertFalse(Routes.has(server(lan = public)))
        assertTrue(Routes.has(server(lan = "", home = listOf(learned))))
        assertFalse(Routes.has(server(lan = "https://192.0.2.10:62910/massimo/"))) // the page keeps the public address's paths
        assertNull(Routes.choose(server(ca = ""), probe(public, lan)))
    }

    @Test
    fun theBoxsAddressFirstThenTheReverseProxysThenThePublicOne() {
        val s = server(home = listOf(learned), proxy = listOf(front))
        assertEquals(Route(true, lan), Routes.choose(s, probe(lan, learned, atFront, public)))
        assertEquals(Route(true, learned), Routes.choose(s, probe(learned, atFront, public)))
        assertEquals(Route(true, public, front), Routes.choose(s, probe(atFront, public)))
        assertEquals(Route(false, public), Routes.choose(s, probe(public)))
        assertNull(Routes.choose(s, probe()))
    }

    @Test
    fun aBetterWayThatAnswersLateIsNotWaitedForLong() {
        val s = server(proxy = listOf(front))
        val slow = { u: String, via: String? ->
            if (via != null || u == lan) Thread.sleep(2000)
            ProbeResult(u, ok = true, node = "node")
        }
        assertEquals(Route(false, public), Routes.choose(s, slow, graceMs = 20))
        assertEquals(Route(true, lan), Routes.choose(s, slow, graceMs = 5000))
    }

    @Test
    fun aServerWithoutAPinnedCaHasTheReverseProxysWayAlone() {
        val s = server(ca = "", home = listOf(learned), proxy = listOf(front))
        assertTrue(Routes.has(s))
        val asked = mutableListOf<String>()
        assertEquals(Route(true, public, front), Routes.choose(s, probe(lan, learned, atFront, public, asked = asked)))
        synchronized(asked) { assertTrue("an address of the box is not asked", asked.all { it == atFront || it == public }) }
        assertEquals(Route(false, public), Routes.choose(s, probe(lan, learned, public)))
    }

    @Test
    fun withoutAnAnnouncedProxyThereIsNoWayThroughOne() {
        val s = server(ca = "")
        assertFalse(Routes.has(s))
        assertNull(Routes.publicUrl(s))
        val asked = mutableListOf<String>()
        assertNull(Routes.choose(s, probe(lan, public, atFront, asked = asked)))
        assertTrue("nothing is asked", asked.isEmpty())
        val pinned = mutableListOf<String>()
        Routes.choose(server(), probe(lan, public, asked = pinned))
        assertFalse(pinned.any { " at " in it })
        // nor where the public address is none
        assertFalse(Routes.has(server(remote = "", proxy = listOf(front))))
    }

    @Test
    fun anotherServerAtAnAddressIsNoWay() {
        assertNull(Routes.choose(server(), probe(lan, public, node = "other")))
    }

    @Test
    fun aPlainSavedAddressIsTheWayOfWhereItRedirects() {
        val plain = "http://192.0.2.10:62910/"
        assertEquals(Route(true, lan), Routes.choose(server(lan = plain), probe(plain, public, moved = mapOf(plain to lan))))
        // one that answers over plain HTTP is none, nor one that leads to the public address
        assertEquals(Route(false, public), Routes.choose(server(lan = plain), probe(plain, public)))
        assertEquals(Route(false, public), Routes.choose(server(lan = plain), probe(plain, public, moved = mapOf(plain to public))))
    }

    @Test
    fun aPublicAddressThatMovedElsewhereIsNoWay() {
        assertNull(Routes.choose(server(), probe(public, moved = mapOf(public to "https://other.example.invalid/"))))
        assertNull(Routes.choose(server(proxy = listOf(front)), probe(atFront, moved = mapOf(atFront to "https://other.example.invalid/"))))
    }

    private class Recorded(override val supported: Boolean = true) : ProxyOverride {
        val calls = mutableListOf<String>()
        var ports = mutableListOf<Int>()
        val pending = ArrayDeque<() -> Unit>()
        var later = false

        override fun set(port: Int, host: String, done: () -> Unit) {
            calls.add("set $host")
            ports.add(port)
            if (later) pending.add(done) else done()
        }

        override fun clear(done: () -> Unit) {
            calls.add("clear")
            if (later) pending.add(done) else done()
        }
    }

    private class OnNet(var key: Any?) {
        fun net(): Net? = key?.let { k ->
            object : Net {
                override val key: Any = k
                override fun addresses(host: String): Array<InetAddress> = Net.DEFAULT.addresses(host)
                override fun socket(): Socket = Socket()
            }
        }
    }

    private fun listens(port: Int) = runCatching { Socket("127.0.0.1", port).close() }.isSuccess

    // stopped reports whether nothing listens at [port] soon: a listener closes beside its thread.
    private fun stopped(port: Int): Boolean = (1..200).any { !listens(port).also { up -> if (up) Thread.sleep(10) } }

    @Test
    fun aPageIsLoadedOnceTheWebViewIsToldOfItsProxy() {
        val o = Recorded().apply { later = true }
        val s = RouteSwitch(o, OnNet("wifi")::net)
        var loaded = false
        s.enter("s", public, Route(true, lan), proxy = true) { loaded = true }
        assertFalse(loaded)
        assertEquals(listOf("set massimo.example.invalid"), o.calls)
        o.pending.removeFirst()()
        assertTrue(loaded)
        assertEquals(lan, s.base("s"))
        assertNull(s.base("another"))
    }

    @Test
    fun theProxysPasswordGoesToTheLoopbackAndItsRealmAlone() {
        val s = RouteSwitch(Recorded(), OnNet("wifi")::net, realm = "realm", password = "secret")
        assertEquals(RouteProxy.USER to "secret", s.answers("127.0.0.1", "realm"))
        assertNull(s.answers("massimo.example.invalid", "realm"))
        assertNull(s.answers("127.0.0.1", "other"))
        assertNull(s.answers("127.0.0.1", null))
        assertTrue(RouteSwitch(Recorded(), OnNet("wifi")::net).answers("127.0.0.1", "massimo") == null) // the realm is random
    }

    @Test
    fun aMoveMakesAListenerOfItsOwnAndRetiresTheOneBefore() {
        val o = Recorded()
        val net = OnNet("wifi")
        val s = RouteSwitch(o, net::net, retireMs = 0)
        s.enter("s", public, Route(true, lan), proxy = true) {}
        val first = o.ports.last()
        assertFalse(s.changedNetwork())
        net.key = "mobile"
        assertTrue(s.changedNetwork())
        var move: RouteSwitch.Move? = null
        s.move("s", public, Route(false, public)) { move = it }
        assertEquals(RouteSwitch.Move.SILENT, move)
        assertEquals(public, s.base("s"))
        assertFalse(s.changedNetwork())
        assertTrue(stopped(first))
        assertTrue(listens(o.ports.last()))
        // the same way on the same network stays
        s.move("s", public, Route(false, public)) { move = it }
        assertEquals(RouteSwitch.Move.NONE, move)
        net.key = null
        assertFalse("with no network there is nothing to move to", s.changedNetwork())
    }

    @Test
    fun aWayAtHomeLearnedUnderAPageWithoutProxyNeedsTheLoadAnew() {
        val o = Recorded()
        val net = OnNet("wifi")
        val s = RouteSwitch(o, net::net)
        var move: RouteSwitch.Move? = null
        // nothing taken: the public way is what the page has
        s.move("s", public, Route(false, public)) { move = it }
        assertEquals(RouteSwitch.Move.NONE, move)
        assertEquals(emptyList<String>(), o.calls)
        s.move("s", public, Route(true, learned)) { move = it }
        assertEquals(RouteSwitch.Move.RELOAD, move)
        assertEquals(learned, s.base("s"))
    }

    @Test
    fun leavingAndForgettingClearTheOverride() {
        val o = Recorded()
        val s = RouteSwitch(o, OnNet("wifi")::net)
        s.leave()
        assertEquals("nothing to clear", emptyList<String>(), o.calls)
        s.enter("s", public, Route(true, lan), proxy = true) {}
        val port = o.ports.last()
        s.forget("another")
        assertEquals(lan, s.base("s"))
        s.forget("s")
        assertNull(s.base("s"))
        assertEquals("clear", o.calls.last())
        assertTrue(stopped(port))
    }

    @Test
    fun whatFollowsAClearWaitsForIt() {
        val o = Recorded()
        val s = RouteSwitch(o, OnNet("wifi")::net)
        s.enter("s", public, Route(true, lan), proxy = true) {}
        o.later = true
        s.leave()
        var loaded = false
        s.leave { loaded = true }
        assertFalse(loaded)
        o.pending.removeFirst()()
        assertTrue(loaded)
    }

    @Test
    fun theAppsRequestsFollowTheReverseProxysWayOnItsNetworkAlone() {
        val net = OnNet("wifi")
        val dialer = Dialer(net::net)
        val s = RouteSwitch(Recorded(), net::net, dialer)
        s.enter("s", public, Route(true, public, front), proxy = true) {}
        assertEquals(front, dialer.via(public + "api/v1/me"))
        assertNull(dialer.via(lan))
        net.key = "mobile"
        assertNull("another network's address is not dialled", dialer.via(public))
        net.key = "wifi"
        s.move("s", public, Route(false, public)) {}
        assertNull(dialer.via(public))
        s.move("s", public, Route(true, public, front)) {}
        assertEquals(front, dialer.via(public))
        s.leave()
        assertNull(dialer.via(public))
    }

    @Test
    fun withoutAProxyNothingIsSetAndTheAppsRequestsFollowTheWay() {
        val o = Recorded(supported = false)
        val s = RouteSwitch(o, OnNet("wifi")::net)
        var loaded = false
        s.enter("s", public, Route(false, public), proxy = true) { loaded = true }
        assertTrue(loaded)
        assertEquals(emptyList<String>(), o.calls)
        s.move("s", public, Route(true, lan)) {}
        assertEquals(emptyList<String>(), o.calls)
    }
}
