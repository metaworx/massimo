// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/**
 * What the app trusts of the server on this phone (AP MobileApp v2.7, Block
 * 26): the key the add-on names, pinned unasked in a probe and a save at the
 * phone's own address, and nowhere else.
 */
class PhonePinTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val own = TestCerts.box().ca
    private val next = TestCerts.box("0badcafe").ca
    private val other = TestCerts.box("deadbeef").ca
    private val phone = "https://127.0.0.1:8099/"
    private val lan = "https://192.168.1.20:8099/"
    private val store by lazy { ServerStore(File(tmp.root, "servers.json")) }
    private val forgotten = mutableListOf<String>()
    private var says = own
    private val pins by lazy { PhonePin({ says }, store, { forgotten.add(it.id) }, { id, _ -> "#$id" }) }

    // asked are the addresses and pins the prober was given
    private val asked = mutableListOf<Pair<List<String>, Pin?>>()

    // probe answers each address as a server whose certificate the CA [shows] signed, trusted where the pin names it
    private fun probe(urls: List<String>, saved: Server?, shows: String = own, pin: Pin? = null, node: String = "node-a") =
        pins.probe(urls, saved, pin) { _, at, by -> answer(at, by, shows, node) }

    private fun answer(at: List<String>, by: Pin?, shows: String, node: String): List<ProbeResult> {
        asked.add(at to by)
        return at.map { url ->
            val trusted = by?.ca == shows
            ProbeResult(url, ok = trusted, node = if (trusted) node else "", tls = Tls("SHA256:x", true, trusted, caKey = shows))
        }
    }

    private fun entry(url: String, ca: String = "", name: String = "This phone"): Server {
        val input = JSONObject().put("name", name).put("node", "node-a").put("lan", url)
        return if (ca.isEmpty()) store.save(input) else store.savePinned(input, ca, "")!!
    }

    @Test
    fun aProbeAtThePhonesAddressPinsTheAddonsKeyAndNeverThePages() {
        val got = probe(listOf(phone), null, pin = Pin(fp = "SHA256:page")).single()
        assertTrue(got.ok)
        assertEquals(own, asked.single().second?.ca)
        assertEquals("", asked.single().second?.fp)
    }

    @Test
    fun aHandshakeOfAnotherCaIsRefusedWithNothingToAsk() {
        val got = probe(listOf(phone), null, shows = other).single()
        assertEquals(false, got.ok)
        assertNull("nothing to trust is offered", got.tls)
        assertEquals("#${R.string.err_core_unproven}", got.error)
    }

    @Test
    fun aChangedCaIsPinnedAnewAndTheSessionForgotten() {
        val s = entry(phone, own)
        says = next
        assertTrue(probe(listOf(phone), s, shows = next).single().ok)
        assertEquals(next, store.get(s.id)?.ca)
        assertEquals(listOf(s.id), forgotten)
        // the same key again changes and forgets nothing
        probe(listOf(phone), store.get(s.id), shows = next)
        assertEquals(listOf(s.id), forgotten)
    }

    @Test
    fun anEntryWithoutACaTakesTheKeyAndKeepsItsSession() {
        val s = entry(phone)
        probe(listOf(phone), s)
        assertEquals(own, store.get(s.id)?.ca)
        assertEquals(emptyList<String>(), forgotten)
    }

    @Test
    fun nothingIsRepinnedForAnotherAddress() {
        val s = entry(lan, other, "Box")
        probe(listOf(lan), s, shows = other)
        assertNull("the page's probe, as it would be", asked.single().second)
        // an entry of another server asked at the phone's address keeps its CA
        probe(listOf(phone), s)
        assertEquals(other, asked.last().second?.ca)
        assertEquals(other, store.get(s.id)?.ca)
        assertEquals(emptyList<String>(), forgotten)
        assertEquals(false, store.repinPhone(s.id, next))
    }

    @Test
    fun noKeyNoContactAtThePhonesAddress() {
        says = ""
        val got = probe(listOf(phone, lan), null)
        assertEquals("#${R.string.err_core_not_running}", got[0].error)
        assertTrue(got[0].unreached)
        assertEquals("the phone's address is not asked", listOf(listOf(lan)), asked.map { it.first })
    }

    @Test
    fun aSaveAtThePhonesAddressPinsTheKeyAndNeedsIt() {
        val input = { JSONObject().put("name", "This phone").put("node", "node-a").put("lan", phone) }
        says = ""
        assertThrows(BridgeException::class.java) { pins.save(input(), null) }
        assertEquals(emptyList<Server>(), store.list())
        says = own
        val saved = pins.save(input(), null)
        assertEquals(own, saved.ca)
        // a save asks no address, so it replaces no CA: a probe does, which has the server's node from the address
        says = next
        val again = pins.save(input().put("id", saved.id), saved)
        assertEquals(own, again.ca)
        assertEquals(emptyList<String>(), forgotten)
        probe(listOf(phone), again, shows = next)
        assertEquals(next, store.get(saved.id)?.ca)
        assertEquals(listOf(saved.id), forgotten)
    }

    @Test
    fun anotherNodeAtThePhonesAddressKeepsThePinAndIsSaid() {
        val s = entry(phone, other, "Box")
        val got = probe(listOf(phone), s, node = "node-b").single()
        assertTrue("another server answers, as the take-on needs it said", got.ok)
        assertEquals("node-b", got.node)
        assertEquals("asked with nothing of the entry", "", asked.single().second?.id)
        assertEquals(other, store.get(s.id)?.ca)
        assertEquals(emptyList<String>(), forgotten)
        pins.save(JSONObject().put("id", s.id).put("name", "Box").put("node", "node-a").put("lan", phone), s)
        assertEquals("nor does a save replace it", other, store.get(s.id)?.ca)
    }

    @Test
    fun aTakeOnAsksThePhonesAddressUnderTheAddonsKey() {
        val s = entry(phone, other, "Box")
        val got = pins.takeOn(listOf(phone), s.pin) { at, by -> answer(at, by, own, "node-b") }.single()
        assertTrue(got.ok)
        assertEquals("node-b", got.node)
        assertEquals(other, store.get(s.id)?.ca)
    }

    // A record there already is not pinned on the address typed: the probe pins it once the address answers with its node,
    // and then forgets what was held under another key.
    @Test
    fun aSaveOfARecordThereAlreadyLeavesThePinningToTheProbe() {
        val s = store.save(JSONObject().put("name", "Kitchen").put("node", "node-a").put("lan", lan))
        assertTrue(store.learned(s.id, "node-a", lan, other))
        val learnt = store.get(s.id)!!
        val moved = pins.save(JSONObject().put("id", s.id).put("name", "Kitchen").put("node", "node-a").put("lan", phone), learnt)
        assertEquals("", moved.ca)
        probe(listOf(phone), moved, node = "node-b")
        assertEquals("another node answers there", "", store.get(s.id)?.ca)
        assertEquals(emptyList<String>(), forgotten)
        probe(listOf(phone), store.get(s.id))
        assertEquals(own, store.get(s.id)?.ca)
        assertEquals(listOf(s.id), forgotten)
    }

    @Test
    fun aLearnedKeyThatIsThePhonesIsAskedUnderAsPinned() {
        val name = "https://box.example.org/"
        val s = store.save(JSONObject().put("name", "Home").put("node", "node-a").put("remote", name))
        assertTrue(store.learned(s.id, "node-a", name, own))
        assertTrue(probe(listOf(phone), store.get(s.id)).single().ok)
        assertEquals(own, asked.single().second?.ca)
        assertEquals("", asked.single().second?.learned)
        assertEquals(emptyList<String>(), forgotten)
    }

    @Test
    fun anEntryMovedToThePhonesAddressIsPinnedByTheProbe() {
        val old = entry(lan, "", "Kitchen")
        val moved = pins.save(JSONObject().put("id", old.id).put("name", "Kitchen").put("node", "node-a").put("lan", phone), old)
        assertEquals("", moved.ca)
        probe(listOf(phone), moved)
        assertEquals(own, store.get(old.id)?.ca)
    }
}
