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

    // Where the server on this phone is opened: https:// at the phone itself, at the add-on's port, which the app pins by the
    // add-on's key and asks only where the add-on says it runs there.
    @Test
    fun theServerOnThisPhoneIsHttpsAtItsPort() {
        for (url in listOf("https://127.0.0.1:8099/", "https://localhost:8099/", "https://[::1]:8099/", "HTTPS://127.0.0.1:8099/x")) {
            assertTrue(url, Addresses.phoneServer(url))
        }
        for (url in listOf("http://127.0.0.1:8099/", "https://127.0.0.1:8100/", "https://127.0.0.1/", "https://192.168.1.5:8099/", "https://box:8099/", "not a url", "")) {
            assertFalse(url, Addresses.phoneServer(url))
        }
    }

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

    // AP ServerTrust, the owner's finding 2: no internet is said in one plain sentence, not in the resolver's words.
    @Test
    fun aNameThatCannotBeLookedUpIsSaidPlainly() {
        val told = Addresses.unreached(java.net.UnknownHostException("Unable to resolve host \"massimo.example.net\""))
        assertEquals(R.string.probe_no_name, told.text)
        assertEquals(Addresses.UNREACHED, told.code)
        assertEquals(R.string.probe_unreachable, Addresses.unreached(java.io.IOException("refused")).text)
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
    fun aKeptPageIsBroughtBackOnlyWhereItsServerIsKeptAndLoadsIt() {
        assertFalse("a server removed meanwhile", Addresses.restores(null, lan) { true })
        assertTrue("without a CA as before", Addresses.restores(s, plainLan) { throw AssertionError("not asked") })
        val server = s.copy(ca = "a-ca")
        assertFalse("nothing proven in this run", Addresses.restores(server, lan) { false })
        assertFalse("over plain HTTP", Addresses.restores(server, plainLan) { true })
        assertTrue(Addresses.restores(server, lan) { true })
    }
}
