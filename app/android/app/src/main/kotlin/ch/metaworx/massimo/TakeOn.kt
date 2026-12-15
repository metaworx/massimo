// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * TakeOn takes on the server that answers at a saved server's addresses
 * with another `node_id` (`takeNode`, contract version 9; AP MobileApp
 * v1.7, D164-C, F50), once the user has typed its id on the connect page:
 * the saved server keeps its id, its name, its addresses and its choices,
 * and takes the new node. [probe] asks its addresses first, with its
 * pin, as the page's probe does: the node is taken only
 * where an address answers with it now and none with the node saved, so
 * that the page's word alone changes nothing.
 *
 * What was bound to the old node goes, by the rules of a node changed by
 * `save` (Bridge.save, [ServerStore.save]): the kept login and its key,
 * made at the old server, never move to the new one ([forgetLogin]); the
 * session the app holds, what was checked of it and the clock found off
 * for it are forgotten on the phone ([Sessions.forget]), since the old
 * server no longer answers there to end it, and since the session would
 * otherwise go to the new server; the keys and sessions left there
 * (`unrevoked`, `unended`) and the record of the session held (`held`) go
 * with the node, and so does the server's CA, pinned or learned: the new
 * node is trusted anew (AP ServerTrust). The pinned certificate stays: one
 * that changed too is trusted by its own step (`trust`).
 */
class TakeOn(
    private val servers: ServerStore,
    private val sessions: Sessions,
    private val probe: (List<String>, Pin?) -> List<ProbeResult>,
    private val forgetLogin: (String) -> Unit,
) {
    /**
     * take gives the server [id] the node [node], trimmed, and returns the
     * server as saved; one that has that node already is returned as it is
     * (a second tap). It refuses an empty node, a server whose own node
     * still answers at one of its addresses, and a node that none of them
     * answers with now; a refusal changes nothing.
     */
    fun take(id: String, node: String): Server {
        val s = servers.get(id) ?: throw BridgeException(R.string.err_no_server)
        val want = node.trim()
        if (want.isEmpty()) throw BridgeException(R.string.err_bad_call)
        if (want == s.node) return s
        val urls = listOf(s.lan, s.remote).filter { it.isNotEmpty() }
        val results = runCatching { probe(urls, s.pin) }.getOrDefault(emptyList())
        // any address that answered counts; a plain one of a server with a CA by its redirect's target alone (Prober)
        if (results.any { Addresses.good(s, it) }) throw BridgeException(R.string.err_take_saved)
        if (results.none { it.ok && it.node == want }) throw BridgeException(R.string.err_take_gone)
        // the session first, so that no check sends it to the new server meanwhile
        sessions.forget(s.id)
        forgetLogin(s.id)
        return servers.save(s.toJson().put("node", want), takingOn = true)
    }
}
