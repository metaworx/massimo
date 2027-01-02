// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test

class PhoneEntriesTest {
    private fun entry(id: String, lan: String = "", remote: String = "", node: String = "phone", ca: String = "") =
        Server(id = id, name = id, node = node, lan = lan, remote = remote, fp = "", ask = Server.ASK_START, push = false, ca = ca)

    // The entries at the phone itself, over either scheme, and those of the same node with the same CA; not another server's.
    @Test
    fun theEntriesOfTheServerOnThisPhone() {
        val list = listOf(
            entry("plain", lan = "http://127.0.0.1:8099/", node = "old"),
            entry("tls", lan = "https://127.0.0.1:8099/", ca = "k"),
            entry("name", remote = "http://localhost:8099/", node = "other"),
            entry("same", lan = "https://192.0.2.5:8099/", ca = "k"),
            entry("anotherCa", lan = "https://192.0.2.6:8099/", ca = "x"),
            entry("noCa", lan = "http://192.0.2.7:8099/"),
            entry("anotherNode", lan = "https://192.0.2.8:8099/", node = "box", ca = "k"),
            entry("anotherPort", lan = "http://127.0.0.1:8100/", node = "box"),
        )
        assertEquals(listOf("plain", "tls", "name", "same"), PhoneEntries.of(list).map { it.id })
    }

    // An entry of the phone's server kept at a network address alone goes too, by the key the add-on named before the
    // deletion: after it there is none to ask.
    @Test
    fun anEntryAtANetworkAddressAloneGoesByTheKeyReadBeforeTheDeletion() {
        val list = listOf(entry("lanOnly", lan = "https://192.0.2.5:8099/", ca = "k"), entry("box", lan = "https://192.0.2.6:8099/", node = "box", ca = "x"))
        var key = "k"
        var forgotten = emptyList<String>()
        val answer = PhoneEntries.deleting({ key }, { key = ""; "done" }, { ca -> forgotten = PhoneEntries.of(list, ca).map { it.id } })
        assertEquals("done", answer)
        assertEquals(listOf("lanOnly"), forgotten)
        assertEquals("an add-on that names none", emptyList<String>(), PhoneEntries.of(list).map { it.id })
    }
}
