// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Where the server marked "Open at start" opens (AP MobileApp, D43-A): the LAN address first, as the connect page chooses;
 * at an `https://` address alone, never a plain one, which waits for the user's tap (AP ServerTrust, Block 1).
 */
class AddressesTest {
    private val lan = "https://192.168.1.20:8099/"
    private val plainLan = "http://192.168.1.20:8099/"
    private val remote = "https://massimo.example.net/"
    private val s = Server("s1", "Home", "node-a", lan, remote, "", Server.ASK_START, false, start = true)

    private fun ok(u: String, node: String = "node-a") = ProbeResult(u, ok = true, node = node)

    private fun refused(u: String) = ProbeResult(u, ok = false, error = "refused")

    // The answers are ordered with HeldAnswer, never with a delay: an
    // answer held back comes only once pick has taken the other one (its
    // took), or only once pick has decided, which shows that pick did not
    // wait for it, on a loaded host too.

    @Test
    fun theFirstThatIsTheServer() {
        assertEquals(lan, Addresses.answering(s, listOf(ok(lan), ok(remote))))
        assertEquals("the LAN address is another server", remote, Addresses.answering(s, listOf(ok(lan, "node-b"), ok(remote))))
        assertNull(Addresses.answering(s, listOf(refused(lan), refused(remote))))
        // a server without a store has no node to match
        assertEquals(lan, Addresses.answering(s.copy(node = ""), listOf(ok(lan, ""), ok(remote))))
    }

    @Test
    fun aServerWithACaTakesNothingHeldAtAPlainAddress() {
        val pinned = s.copy(lan = plainLan, ca = "the CA's key")
        assertEquals(remote, Addresses.answering(pinned, listOf(ok(plainLan), ok(remote))))
        assertNull(Addresses.answering(pinned, listOf(ok(plainLan), refused(remote))))
        assertEquals("without a CA as before", plainLan, Addresses.answering(s.copy(lan = plainLan), listOf(ok(plainLan), ok(remote))))
    }

    @Test
    fun theLanAddressWinsWithoutWaitingForTheRemoteOne() {
        val far = HeldAnswer(ok(remote))
        val got = Addresses.pick(s, { u -> if (u == lan) ok(u) else far.answer() }, graceMs = 200)
        assertEquals(lan, got)
        assertFalse("waited for the remote address", far.given)
    }

    @Test
    fun awayFromHomeTheRemoteOneAfterAShortGrace() {
        // the LAN address times out only once pick has decided; the remote one answers at once
        val home = HeldAnswer(refused(lan))
        val got = Addresses.pick(s, { u -> if (u == lan) home.answer() else ok(u) }, graceMs = 200)
        assertEquals(remote, got)
        assertFalse("waited for the LAN address's timeout", home.given)
    }

    @Test
    fun theLanAddressStillWinsWithinTheGrace() {
        // the LAN address answers once pick has taken the remote one's
        // answer, within a grace that no stall of the host reaches
        val home = HeldAnswer(ok(lan))
        val got = Addresses.pick(s, { u -> if (u == lan) home.answer() else ok(u) }, graceMs = HeldAnswer.CEILING_MS, took = { home.letGo() })
        assertEquals(lan, got)
    }

    @Test
    fun aLanAddressThatFailsLeavesTheRemoteOne() {
        // the remote address answers once pick has taken the LAN one's answer
        val far = HeldAnswer(ok(remote))
        assertEquals(remote, Addresses.pick(s, { u -> if (u == lan) refused(u) else far.answer() }, took = { far.letGo() }))
        val other = HeldAnswer(ok(remote))
        assertEquals(
            "the LAN one answers as another server",
            remote,
            Addresses.pick(s, { u -> if (u == lan) ok(u, "node-b") else other.answer() }, took = { other.letGo() }),
        )
    }

    @Test
    fun noneAnsweringOpensTheList() {
        assertNull(Addresses.pick(s, { u -> refused(u) }))
        assertNull("a remote answer of another server", Addresses.pick(s, { u -> if (u == lan) refused(u) else ok(u, "node-b") }))
        assertNull("a probe that throws is no answer", Addresses.pick(s, { _ -> throw IllegalStateException("boom") }))
        assertNull(Addresses.pick(s.copy(lan = "", remote = ""), { u -> ok(u) }))
    }

    @Test
    fun oneAddressAlone() {
        assertEquals(remote, Addresses.pick(s.copy(lan = ""), { u -> ok(u) }))
        assertEquals(lan, Addresses.pick(s.copy(remote = ""), { u -> ok(u) }))
        assertNull(Addresses.pick(s.copy(remote = ""), { u -> refused(u) }))
    }

    @Test
    fun aPlainAddressIsNeverAskedByItself() {
        val asked = java.util.Collections.synchronizedList(mutableListOf<String>())
        val probe = { u: String ->
            asked.add(u)
            ok(u)
        }
        // a plain LAN address that answers, beside an https remote one that answers too: the https one, and the plain one is not even asked
        assertEquals(remote, Addresses.pick(s.copy(lan = plainLan), probe))
        assertEquals(listOf(remote), asked)
        // a plain address alone, or two: the list, waiting for a tap, and nothing is sent
        asked.clear()
        assertNull(Addresses.pick(s.copy(lan = plainLan, remote = ""), probe))
        assertNull(Addresses.pick(s.copy(lan = plainLan, remote = "http://massimo.example.net/"), probe))
        assertNull("a plain address in the home network too", Addresses.pick(s.copy(lan = "", remote = "http://10.0.0.5:8099/"), probe))
        assertTrue("nothing was sent to a plain address", asked.isEmpty())
    }

    @Test
    fun aTlsAddressIsAskedAndTakenAsBefore() {
        assertEquals(lan, Addresses.pick(s.copy(remote = ""), { u -> ok(u) }))
        assertEquals(remote, Addresses.pick(s.copy(lan = ""), { u -> ok(u) }))
        // where the https remote one does not answer, the plain LAN one is not taken in its place
        assertNull(Addresses.pick(s.copy(lan = plainLan), { u -> if (u == plainLan) ok(u) else refused(u) }))
    }

    // AP ServerTrust: the app never asks less of a server than before.
    @Test
    fun aPageOfAServerWithACaIsLoadedOverHttpsAtAProvenAddressAlone() {
        for (server in listOf(s.copy(ca = "the CA's key"), s.copy(learnedCa = "the CA's key"))) {
            assertFalse("over plain HTTP, proven or not", Addresses.loads(server, plainLan) { throw AssertionError("not asked") })
            assertFalse("an address that showed nothing", Addresses.loads(server, lan) { false })
            assertTrue(Addresses.loads(server, lan) { true })
        }
        // a server without a CA as before, over plain HTTP too, and nothing asked of the address
        assertTrue(Addresses.loads(s, plainLan) { throw AssertionError("not asked") })
        assertTrue(Addresses.loads(s, lan) { throw AssertionError("not asked") })
    }

    @Test
    fun aPlainAddressOfAServerWithACaIsOpenedAtItsRedirectsTargetAlone() {
        val server = s.copy(ca = "the CA's key")
        fun to(at: String?, node: String = "node-a") = { urls: List<String>, _: Pin? -> urls.map { ok(it, node).copy(movedTo = at) } }
        assertEquals(remote, Addresses.opened(server, plainLan, to(remote)) { true })
        assertNull("no redirect", Addresses.opened(server, plainLan, to(null)) { true })
        assertNull("another server at the target", Addresses.opened(server, plainLan, to(remote, "node-b")) { true })
        assertNull("a target that showed nothing", Addresses.opened(server, plainLan, to(remote)) { false })
        assertNull("a target that is plain", Addresses.opened(server, plainLan, to(plainLan)) { true })
        val unasked = { _: List<String>, _: Pin? -> throw AssertionError("not asked") }
        assertEquals(lan, Addresses.opened(server, lan, unasked) { true })
        assertNull(Addresses.opened(server, lan, unasked) { false })
        assertEquals(plainLan, Addresses.opened(s, plainLan, unasked) { throw AssertionError("not asked") })
    }
}
