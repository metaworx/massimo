// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * RemoteOffers keeps the public address last offered for each server and answers the user's Yes or No to it (AP ServerTrust
 * v1.4, Block 13, D57-B), so that an answer binds to the offer made: only for that address, and only for the node the
 * server had when it was offered. The offers live in memory alone; a newer offer for a server replaces the older, an answer
 * to the offer ends it, and a server removed forgets it.
 */
class RemoteOffers(private val servers: ServerStore) {
    /** Result is what an answer came to. */
    enum class Result {
        /** SAVED: Yes, and the address is now the server's `remote` address. */
        SAVED,

        /** DECLINED: No, and the address is noted declined for the server. */
        DECLINED,

        /** NONE: nothing, the answer being for no offer made, or the server changed meanwhile. */
        NONE,
    }

    private val offers = mutableMapOf<String, Pair<String, String>>() // by server id: the address offered and the server's node

    /** offered notes that [address] was offered for the server [s], in place of an offer made before. */
    @Synchronized
    fun offered(s: Server, address: String) {
        offers[s.id] = address to s.node
    }

    /** forget ends the offer for the server [id]: the link offers none now, or the server is removed. */
    @Synchronized
    fun forget(id: String) {
        offers.remove(id)
    }

    /**
     * answer takes the user's [yes] or No for [address] at the server [id]: nothing unless it is the address offered and the
     * server is still of the node it was offered for. Yes writes it only where the server has no `remote` address still
     * ([ServerStore.setRemote]); No notes it declined. Either answer ends the offer.
     */
    @Synchronized
    fun answer(id: String, address: String, yes: Boolean): Result {
        val (offer, node) = offers[id] ?: return Result.NONE
        if (offer != address) return Result.NONE
        offers.remove(id)
        val s = servers.get(id) ?: return Result.NONE
        if (s.node != node) return Result.NONE
        if (!yes) {
            servers.decline(id, address)
            return Result.DECLINED
        }
        return if (servers.setRemote(id, node, address)) Result.SAVED else Result.NONE
    }
}
