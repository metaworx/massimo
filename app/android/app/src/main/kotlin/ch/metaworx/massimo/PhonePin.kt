// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject

/**
 * PhonePin is what the app trusts of the server on this phone (AP MobileApp
 * v2.7, Block 26, D216-C; docs/app.md, "On its own phone"): the CA key the
 * add-on's status names ([ca], [ch.metaworx.massimo.link.Link.CA]), which the
 * add-on's signature vouches for, and nothing else. At the phone's own address
 * ([Addresses.phoneServer]) that key is pinned in [probe] and [save] without a
 * question: never one taken from a handshake, and never one the page names. A
 * handshake of another CA there is refused with nothing sent.
 *
 * The one exception to a CA that stays ([ServerStore.repinPhone]): where the
 * add-on's key differs from the pin of the phone's entry, and the address,
 * asked under the add-on's key, answers with the entry's node, the pin is
 * replaced, and [forget] forgets what was held under the old one. Another node
 * there is another server: its entry keeps its pin, and the page offers the
 * take-on.
 */
class PhonePin(
    private val ca: () -> String,
    private val servers: ServerStore,
    private val forget: (old: Server) -> Unit,
    private val texts: Texts,
) {
    /** key is the CA key the add-on says, in the form a [Pin] holds it, "" for none: an add-on that does not answer, or a server without an owner. */
    fun key(): String = CaTrust.canonical(ca()) ?: ""

    // ofPhone says whether [s] is the entry of the server on this phone: one of its two addresses is the phone's own.
    private fun ofPhone(s: Server) = Addresses.phoneServer(s.lan) || Addresses.phoneServer(s.remote)

    // changed forgets what was held of [old] where its record now has another CA.
    private fun changed(old: Server) {
        if (old.otherKey(servers.get(old.id))) forget(old)
    }

    // under is the pin the phone's own addresses of [s], null for a server not saved, are asked under, with the add-on's
    // [key], "" for none; null where they are not to be asked.
    private fun under(s: Server?, key: String): Pin? = when {
        key.isEmpty() -> s?.pin?.takeIf { it.signer.isNotEmpty() }
        s == null -> Pin(ca = key)
        // the key itself, pinned or learned: asked under it, never left to the system's trust
        s.pin.signer == key -> s.pin.copy(fp = "", ca = key, learned = "")
        // another key held of the phone's entry: asked with nothing of the entry, so that nothing is learned into it
        ofPhone(s) -> Pin(ca = key, saved = s.pin.saved)
        // another server's entry moving here keeps its own
        s.pin.signer.isNotEmpty() -> s.pin
        else -> s.pin.copy(fp = "", ca = key)
    }

    /**
     * probe asks [urls] by [ask], [saved] and [pin] being what the page's probe
     * would take, and holds the addresses of the phone's own server to the
     * add-on's key. The other addresses of an entry are asked under its own pin.
     */
    fun probe(urls: List<String>, saved: Server?, pin: Pin?, ask: (saved: Server?, urls: List<String>, pin: Pin?) -> List<ProbeResult>): List<ProbeResult> {
        if (urls.none(Addresses::phoneServer)) return ask(saved, urls, pin)
        val key = key()
        val current = saved?.let { servers.get(it.id) ?: it }
        val (mine, others) = urls.partition(Addresses::phoneServer)
        val by = under(current, key)
        val here = if (by == null) {
            val off = texts.get(R.string.err_core_not_running)
            mine.map { ProbeResult(it, ok = false, error = off, unreached = true) }
        } else {
            val expected = key.ifEmpty { by.signer }
            val unproven = texts.get(R.string.err_core_unproven)
            ask(null, mine, by).map { r ->
                when {
                    r.ok && r.tls?.caKey != expected -> ProbeResult(r.url, ok = false, error = unproven)
                    !r.ok && r.tls != null && r.tls.caKey != expected -> r.copy(tls = null, error = unproven)
                    else -> r
                }
            }
        }
        if (key.isNotEmpty() && current != null && ofPhone(current) && here.any { it.ok && (current.node.isEmpty() || it.node == current.node) }) {
            if (servers.repinPhone(current.id, key)) changed(current)
        }
        val now = current?.let { servers.get(it.id) ?: it }
        val there = if (others.isEmpty()) emptyList() else ask(now, others, now?.pin ?: pin)
        val all = here + there
        // in the order asked, then what the asking found beside them (Bridge.withLearned)
        return urls.mapNotNull { url -> all.firstOrNull { it.url == url } } + all.filter { it.url !in urls }
    }

    /** takeOn is [probe] for a take-on ([TakeOn]), which asks a server's addresses with [pin] and no record. */
    fun takeOn(urls: List<String>, pin: Pin?, ask: (urls: List<String>, pin: Pin?) -> List<ProbeResult>): List<ProbeResult> =
        probe(urls, null, pin) { _, at, by -> ask(at, by) }

    /**
     * save is [ServerStore.save] for [input], [old] being the record it
     * changes: at the phone's own address a record without a CA takes the
     * add-on's key, and a new record is kept only with it. A CA held is
     * replaced by [probe] alone, which has the server's node from the address.
     */
    fun save(input: JSONObject, old: Server?): Server {
        if (listOf("lan", "remote").none { Addresses.phoneServer(ServerStore.str(input, it)) }) return servers.save(input)
        val key = key()
        if (old == null) {
            if (key.isEmpty()) throw BridgeException(R.string.err_core_not_running)
            return servers.savePinned(input, key, "") ?: throw BridgeException(R.string.err_ca_kept, code = ServerStore.CA_KEPT)
        }
        val saved = servers.save(input)
        if (key.isNotEmpty() && saved.ca.isEmpty()) {
            servers.pinned(saved.id, key)
            changed(saved)
        }
        return servers.get(saved.id) ?: saved
    }
}
