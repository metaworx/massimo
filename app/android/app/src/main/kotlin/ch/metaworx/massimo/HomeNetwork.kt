// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.net.InetAddress

/** LinkRange is one of the phone's own addresses on a network, with the length of its prefix. */
data class LinkRange(val address: InetAddress, val prefix: Int)

/**
 * NetFacts is what the phone knows of a network without asking for a permission for it: its own addresses with their
 * prefixes and its default gateways (ConnectivityManager's link properties), by which a network that looks like home is
 * told (AP ServerTrust, D54-D). No network name is read.
 */
data class NetFacts(val ranges: List<LinkRange> = emptyList(), val gateways: List<InetAddress> = emptyList()) {
    // the ranges that say where the phone is: not the loopback's, no link's own, and none that holds every address
    private val telling: List<LinkRange>
        get() = ranges.filter { !it.address.isLoopbackAddress && !it.address.isLinkLocalAddress && it.prefix in 1..it.address.address.size * 8 }

    /** holds reports whether [a] lies in one of the network's ranges. */
    fun holds(a: InetAddress): Boolean =
        telling.any { it.address.address.size == a.address.size && masked(a, it.prefix).contentEquals(masked(it.address, it.prefix)) }

    /**
     * keys name each range with its gateway, as `192.168.1.0/24 192.168.1.1`: what is remembered of a network. A range
     * with no gateway of its family is left out: a VPN's, which would make every network under it look like home.
     */
    fun keys(): List<String> = telling.mapNotNull { r ->
        gateways.firstOrNull { it.address.size == r.address.address.size && !it.isAnyLocalAddress }
            ?.let { "${text(masked(r.address, r.prefix))}/${r.prefix} ${text(it.address)}" }
    }.distinct()

    // text is an address's, without the interface an IPv6 one of a link's can carry
    private fun text(a: ByteArray): String = InetAddress.getByAddress(a).hostAddress.orEmpty()

    private fun masked(a: InetAddress, prefix: Int): ByteArray {
        val b = a.address
        return ByteArray(b.size) { i -> (b[i].toInt() and (0xff shl (8 - (prefix - i * 8).coerceIn(0, 8)))).toByte() }
    }
}
