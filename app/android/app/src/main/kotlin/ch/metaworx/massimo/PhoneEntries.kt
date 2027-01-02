// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.net.URI
import java.net.URISyntaxException
import ch.metaworx.massimo.link.Link as ServerLink

/** PhoneEntries says which of the app's servers are the server on this phone, which `core.deleteData` forgets. */
object PhoneEntries {
    /**
     * of are the entries kept at the phone itself, at the add-on's port ([atPhone]), those of the same node that hold the
     * same CA key as one of them, and those that hold [ca], the key the add-on names its server's authority by ("" for none):
     * the phone's own server at another address. A same node with another CA, or none, may be another server's restored from
     * the phone's backup, and stays.
     */
    fun of(servers: List<Server>, ca: String = ""): List<Server> {
        val here = servers.filter { atPhone(it.lan) || atPhone(it.remote) }
        val same = here.filter { it.node.isNotEmpty() && it.pin.signer.isNotEmpty() }.map { it.node to it.pin.signer }.toSet()
        return servers.filter { it in here || (it.node to it.pin.signer) in same || (ca.isNotEmpty() && it.pin.signer == ca) }
    }

    /**
     * deleting runs [delete], `core.deleteData`, then [forget] with the key [ca] answered before (a server whose data is gone
     * names none), which calls its continuation; [done] gets the deletion's result after that. A deletion that answers
     * `not_deleted` forgets as well, the data being out of use and the key gone with it; another failure forgets nothing.
     */
    fun <T> deleting(ca: () -> String, delete: () -> T, forget: (ca: String, then: () -> Unit) -> Unit, done: (Result<T>) -> Unit) {
        val key = ca()
        val answer = runCatching(delete)
        val gone = answer.isSuccess || (answer.exceptionOrNull() as? BridgeException)?.code == ServerLink.NOT_DELETED
        if (gone) forget(key) { done(answer) } else done(answer)
    }

    /**
     * forget forgets [entries]: those at the phone itself by [here], asking no server; the others by [elsewhere], one after
     * the other, each calling its continuation; then [done].
     */
    fun forget(entries: List<Server>, here: (Server) -> Unit, elsewhere: (Server, next: () -> Unit) -> Unit, done: () -> Unit) {
        val (mine, others) = entries.partition { atPhone(it.lan) || atPhone(it.remote) }
        mine.forEach(here)
        fun next(i: Int) {
            if (i == others.size) done() else elsewhere(others[i]) { next(i + 1) }
        }
        next(0)
    }

    /** atPhone says whether [url] is an address of the phone itself, over either scheme, at the add-on's port. */
    fun atPhone(url: String): Boolean {
        val u = try {
            URI(url)
        } catch (e: URISyntaxException) {
            return false
        }
        val host = u.host ?: return false
        val scheme = u.scheme?.lowercase()
        return (scheme == "http" || scheme == "https") && u.port == ServerLink.PORT && Link.phoneItself(host)
    }
}
