// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/** The answer to an offer of a public address binds to the offer made (AP ServerTrust v1.4, Block 13, D57-B). */
class RemoteOffersTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val box = "https://box.example.invalid/"
    private val other = "https://other.example.invalid/"

    private fun store() = ServerStore(File(tmp.root, "servers.json"))

    private fun add(st: ServerStore, node: String = "node-a") =
        st.save(JSONObject().put("name", "Home").put("node", node).put("lan", "https://192.168.1.20:8099/"))

    @Test
    fun yesWritesTheAddressOffered() {
        val st = store()
        val offers = RemoteOffers(st)
        val s = add(st)
        offers.offered(s, box)
        assertEquals(RemoteOffers.Result.SAVED, offers.answer(s.id, box, yes = true))
        assertEquals(box, st.get(s.id)?.remote)
        assertEquals("the offer ends with its answer", RemoteOffers.Result.NONE, offers.answer(s.id, box, yes = true))
    }

    @Test
    fun noNotesTheDeclineAndWritesNoAddress() {
        val st = store()
        val offers = RemoteOffers(st)
        val s = add(st)
        offers.offered(s, box)
        assertEquals(RemoteOffers.Result.DECLINED, offers.answer(s.id, box, yes = false))
        assertEquals("", st.get(s.id)?.remote)
        assertEquals(setOf(box), st.get(s.id)?.declined)
    }

    @Test
    fun anAnswerForNoOfferOrAnotherAddressDoesNothing() {
        val st = store()
        val offers = RemoteOffers(st)
        val s = add(st)
        assertEquals("no offer made", RemoteOffers.Result.NONE, offers.answer(s.id, box, yes = true))
        offers.offered(s, box)
        assertEquals("another address", RemoteOffers.Result.NONE, offers.answer(s.id, other, yes = true))
        assertEquals("another address, No", RemoteOffers.Result.NONE, offers.answer(s.id, other, yes = false))
        assertEquals("", st.get(s.id)?.remote)
        assertEquals(emptySet<String>(), st.get(s.id)?.declined)
        assertEquals("the offer stands for its own address", RemoteOffers.Result.SAVED, offers.answer(s.id, box, yes = true))
    }

    @Test
    fun aNewerOfferReplacesTheOlderAndNoneForgetsIt() {
        val st = store()
        val offers = RemoteOffers(st)
        val s = add(st)
        offers.offered(s, box)
        offers.offered(s, other)
        assertEquals(RemoteOffers.Result.NONE, offers.answer(s.id, box, yes = true))
        assertEquals(RemoteOffers.Result.SAVED, offers.answer(s.id, other, yes = true))
        val t = add(st, "node-b")
        offers.offered(t, box)
        offers.forget(t.id)
        assertEquals("the link offers none now, or the server is gone", RemoteOffers.Result.NONE, offers.answer(t.id, box, yes = true))
    }

    @Test
    fun anAnswerAfterTheServerChangedChangesNothing() {
        val st = store()
        val offers = RemoteOffers(st)
        // another node took the entry's place
        val s = add(st)
        offers.offered(s, box)
        st.save(JSONObject().put("id", s.id).put("name", "Home").put("node", "node-b").put("lan", s.lan))
        assertEquals(RemoteOffers.Result.NONE, offers.answer(s.id, box, yes = true))
        assertEquals("", st.get(s.id)?.remote)
        // an address typed meanwhile stays
        val t = add(st, "node-c")
        offers.offered(t, box)
        st.save(JSONObject().put("id", t.id).put("name", "Home").put("node", "node-c").put("lan", t.lan).put("remote", other))
        assertEquals(RemoteOffers.Result.NONE, offers.answer(t.id, box, yes = true))
        assertEquals(other, st.get(t.id)?.remote)
        // the server removed
        val u = add(st, "node-d")
        offers.offered(u, box)
        st.remove(u.id)
        assertEquals(RemoteOffers.Result.NONE, offers.answer(u.id, box, yes = false))
        assertTrue(st.get(u.id) == null)
    }
}
