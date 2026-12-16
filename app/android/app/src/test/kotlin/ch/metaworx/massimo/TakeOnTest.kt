// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.security.cert.CertificateException

/**
 * The take-on of another server at a saved server's addresses (`takeNode`,
 * contract version 9; AP MobileApp v1.7, D164-C, F50), against a probe that
 * answers from a table: the new node taken where an address answers with
 * it and none with the node saved, the server keeping its id, name,
 * addresses, choices and pinned certificate; what was bound to the old
 * node gone as a node changed by `save` takes it, the kept login, its
 * key, the session held with what was checked of it and the clock found
 * off, the keys and sessions left there and the record of the session
 * held; nothing changed where the saved node still answers, where no
 * address answers with the new one, for an empty node, or for a server not
 * kept; a second take of the node taken answered as it is, without a
 * probe; the probe asked with the pinned fingerprint. The Bridge's wiring
 * of it (the call's arguments, the answer's shape, the codes taken back)
 * is checked by reading it and on a phone.
 */
class TakeOnTest {
    @get:Rule
    val tmp = TemporaryFolder()

    // Tokens kept in the clear: the seal is TokenStore's and tested there.
    private val plain = object : Sealer {
        override fun seal(plain: ByteArray, aad: ByteArray): ByteArray = plain.copyOf()

        override fun open(sealed: ByteArray, aad: ByteArray): ByteArray = sealed.copyOf()
    }
    private val api = ServerApi("Massimo/test (Android 17; SM-X)", Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") })
    private val logged = mutableListOf<String>()
    private val forgotten = mutableListOf<String>()

    // How each address answers, by URL: the node it answers with; none, a refused connection.
    private val answers = HashMap<String, String>()

    // The probes asked, each its addresses and the fingerprint given.
    private val probes = mutableListOf<Pair<List<String>, String?>>()

    private lateinit var servers: ServerStore
    private lateinit var logins: LoginStore
    private lateinit var keeper: SessionKeeper
    private lateinit var checks: Checks
    private lateinit var sessions: Sessions
    private lateinit var takeOn: TakeOn

    @Before
    fun start() {
        servers = ServerStore(File(tmp.root, "servers.json"))
        logins = LoginStore(File(tmp.root, "logins.json"))
        keeper = SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain))
        checks = Checks()
        val probe = { urls: List<String>, pin: Pin? ->
            probes.add(urls to pin?.fp?.ifEmpty { null })
            urls.map { u -> answers[u]?.let { ProbeResult(u, ok = true, node = it) } ?: ProbeResult(u, ok = false, error = "refused") }
        }
        sessions = Sessions(keeper, logins, api, probe, null, logged::add, checks)
        // As the Bridge's forgetLogin: the login, and with it its Keystore keys.
        takeOn = TakeOn(servers, sessions, probe) { id ->
            logins.forget(id)
            forgotten.add(id)
        }
    }

    // saved is a server kept with the old node at a LAN and a remote address, its certificate pinned, a login kept, a
    // session held and checked with its clock found off, a key and a session left there and the session's record as held.
    private fun saved(): Server {
        val s = servers.save(JSONObject().put("name", "Barn").put("node", OLD).put("lan", LAN).put("remote", REMOTE).put("ask", Server.ASK_LOGOUT).put("push", true))
        servers.trust(s.id, FP)
        logins.put(s.id, KeptLogin("anna", OLD, FP, byteArrayOf(1), byteArrayOf(2), 45))
        sessions.put(servers.get(s.id)!!, "session-of-the-old-server")
        checks.clock[s.id] = 180L
        servers.leave(s.id, "anna", 46)
        servers.leaveSession(s.id, "anna", 9, "2026-12-01T10:00:00Z")
        servers.hold(s.id, HeldSession("anna", 8, "2026-12-01T09:00:00Z"))
        return servers.get(s.id)!!
    }

    private fun refused(text: Int, block: () -> Unit) {
        try {
            block()
            fail("not refused")
        } catch (e: BridgeException) {
            assertEquals(text, e.text)
        }
    }

    // unchanged asserts that what was bound to the old node is all there still.
    private fun unchanged(s: Server) {
        val now = servers.get(s.id)!!
        assertEquals("the node saved", OLD, now.node)
        assertEquals("the keys left", listOf(46L), now.unrevoked.map { it.id })
        assertEquals("the sessions left", listOf(9L), now.unended.map { it.id })
        assertEquals("the record of the session held", 8L, now.held?.id)
        assertEquals("the kept login", "anna", logins.get(s.id)?.user)
        assertEquals("the session held", "session-of-the-old-server", sessions.held(now))
        assertEquals("the clock found off", 180L, sessions.clockOff(now))
        assertTrue("no login forgotten", forgotten.isEmpty())
    }

    @Test
    fun theNewNodeIsTakenAndWhatWasBoundToTheOldGoes() {
        val s = saved()
        answers[LAN] = NEW
        val taken = takeOn.take(s.id, "  $NEW\n")
        assertEquals("the node typed, trimmed", NEW, taken.node)
        assertEquals("the probe at both addresses, with the pin", listOf(listOf(LAN, REMOTE) to FP), probes)
        // the server is the same entry: its id, name, addresses, choices and certificate
        assertEquals(s.id, taken.id)
        assertEquals(listOf(s.id), servers.list().map { it.id })
        assertEquals("Barn", taken.name)
        assertEquals(LAN, taken.lan)
        assertEquals(REMOTE, taken.remote)
        assertEquals(Server.ASK_LOGOUT, taken.ask)
        assertTrue(taken.push)
        assertEquals("the certificate is not taken on by this step", FP, taken.fp)
        assertEquals(s.trustedAt, taken.trustedAt)
        // what was bound to the old node: gone
        assertTrue("the keys left there", taken.unrevoked.isEmpty())
        assertTrue("the sessions left there", taken.unended.isEmpty())
        assertNull("the record of the session held", taken.held)
        assertNull("the kept login", logins.get(s.id))
        assertEquals("forgotten with its keys", listOf(s.id), forgotten)
        assertNull("the session held, never sent to the new server", sessions.held(taken))
        assertFalse("the session held, nowhere", keeper.holds(s.id, true) || keeper.holds(s.id, false))
        assertEquals("the clock found off", 0L, sessions.clockOff(taken))
        // and so it is kept
        val again = ServerStore(File(tmp.root, "servers.json")).get(s.id)!!
        assertEquals(NEW, again.node)
        assertTrue(again.unrevoked.isEmpty() && again.unended.isEmpty() && again.held == null)
    }

    @Test
    fun theRemoteAddressAnsweringWithTheNewNodeIsEnough() {
        val s = saved()
        answers[REMOTE] = NEW
        assertEquals(NEW, takeOn.take(s.id, NEW).node)
    }

    @Test
    fun nothingIsTakenWhereTheSavedNodeStillAnswers() {
        val s = saved()
        // the LAN address given to another server, the remote one still the saved server's
        answers[LAN] = NEW
        answers[REMOTE] = OLD
        refused(R.string.err_take_saved) { takeOn.take(s.id, NEW) }
        unchanged(s)
    }

    @Test
    fun theCaGoesWithTheNodeAndThePinnedCertificateStays() {
        val s = saved()
        // a redirect's target is trusted beside the certificate; the CA is pinned after: a server with a CA takes no trust (D39-D)
        servers.trust(s.id, FP, follow = "https://away.example.net")
        servers.pinned(s.id, "the CA's key")
        assertEquals(setOf("https://away.example.net"), servers.get(s.id)!!.followed.keys)
        servers.save(servers.get(s.id)!!.toJson().put("name", "Shed"))
        assertEquals("an edit keeps the CA", "the CA's key", servers.get(s.id)!!.ca)
        answers[LAN] = NEW
        val taken = takeOn.take(s.id, NEW)
        assertEquals("" to "", taken.ca to taken.learnedCa)
        assertTrue("the redirect targets trusted", taken.followed.isEmpty())
        assertEquals("the pinned certificate", FP, taken.fp)
        assertEquals("", ServerStore(File(tmp.root, "servers.json")).get(s.id)!!.ca)
    }

    @Test
    fun nothingIsTakenWhereNoAddressAnswersWithTheNode() {
        val s = saved()
        refused(R.string.err_take_gone) { takeOn.take(s.id, NEW) }
        unchanged(s)
        // a third server answers there now, not the one whose id was typed
        answers[LAN] = THIRD
        refused(R.string.err_take_gone) { takeOn.take(s.id, NEW) }
        unchanged(s)
    }

    @Test
    fun aSecondTakeIsAnsweredAsItIs() {
        val s = saved()
        answers[LAN] = NEW
        val first = takeOn.take(s.id, NEW)
        val asked = probes.size
        val second = takeOn.take(s.id, NEW)
        assertEquals(NEW, second.node)
        assertSame("the server as it is", servers.get(s.id), second)
        assertEquals("no probe for it", asked, probes.size)
        assertEquals(first.id, second.id)
    }

    @Test
    fun anEmptyNodeAndAServerNotKeptAreRefused() {
        val s = saved()
        answers[LAN] = NEW
        refused(R.string.err_bad_call) { takeOn.take(s.id, " ") }
        refused(R.string.err_no_server) { takeOn.take("no-such-server", NEW) }
        assertTrue("nothing probed", probes.isEmpty())
        unchanged(s)
    }

    @Test
    fun aServerWithoutAPinIsProbedWithout() {
        val s = servers.save(JSONObject().put("name", "Shed").put("node", OLD).put("lan", LAN))
        answers[LAN] = NEW
        assertEquals(NEW, takeOn.take(s.id, NEW).node)
        assertEquals(listOf(listOf(LAN) to null), probes)
    }

    private companion object {
        const val LAN = "http://192.168.1.20:8099/"
        const val REMOTE = "https://home.example.net/"
        const val OLD = "11111111-1111-4111-8111-111111111111"
        const val NEW = "22222222-2222-4222-8222-222222222222"
        const val THIRD = "33333333-3333-4333-8333-333333333333"
        val FP: String = Fingerprint.of(byteArrayOf(7))
    }
}
