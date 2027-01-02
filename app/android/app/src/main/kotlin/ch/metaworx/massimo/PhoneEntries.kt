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
     * deleting runs [delete], `core.deleteData`, and then [forget] with the key [ca] answered before: a server whose data is
     * gone names none. A deletion that fails forgets nothing.
     */
    fun <T> deleting(ca: () -> String, delete: () -> T, forget: (ca: String) -> Unit): T {
        val key = ca()
        val answer = delete()
        forget(key)
        return answer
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
