// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test
import ch.metaworx.massimo.link.Link as ServerLink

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
        var answer = ""
        PhoneEntries.deleting({ key }, { key = ""; "done" }, { ca, then -> forgotten = PhoneEntries.of(list, ca).map { it.id }; then() }) { answer = it.getOrThrow() }
        assertEquals("done", answer)
        assertEquals(listOf("lanOnly"), forgotten)
        assertEquals("an add-on that names none", emptyList<String>(), PhoneEntries.of(list).map { it.id })
    }

    // Data left behind is out of use all the same, and the key with it: the entries are forgotten at that failure, since a
    // second press has no key to find them by. A refusal forgets nothing.
    @Test
    fun aDeletionThatLeftDataForgetsTooAndARefusalNothing() {
        for ((code, want) in listOf(ServerLink.NOT_DELETED to listOf("k"), ServerLink.NOT_OFF to emptyList())) {
            val forgotten = mutableListOf<String>()
            var failed: Throwable? = null
            PhoneEntries.deleting<String>({ "k" }, { throw BridgeException(R.string.err_no_addon, code = code) }, { ca, then -> forgotten.add(ca); then() }) {
                failed = it.exceptionOrNull()
            }
            assertEquals(code, (failed as BridgeException).code)
            assertEquals(code, want, forgotten)
        }
    }

    // An entry at another address is removed as Remove does, which may wait for a server: one after the other, and the
    // deletion is done only after the last.
    @Test
    fun entriesElsewhereAreRemovedOneAfterTheOtherAndThoseHereAtOnce() {
        val list = listOf(entry("lan", lan = "https://192.0.2.5:8099/"), entry("tls", lan = "https://127.0.0.1:8099/"), entry("name", remote = "https://box.example.org/"))
        val done = mutableListOf<String>()
        val waiting = mutableListOf<() -> Unit>()
        PhoneEntries.forget(list, { done.add("here ${it.id}") }, { s, next -> done.add("elsewhere ${s.id}"); waiting.add(next) }) { done.add("done") }
        assertEquals(listOf("here tls", "elsewhere lan"), done)
        waiting.removeAt(0)()
        assertEquals("elsewhere name", done.last())
        waiting.removeAt(0)()
        assertEquals("done", done.last())
    }
}
