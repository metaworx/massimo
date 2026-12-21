// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.net.IDN

/**
 * An Offer is the public address of a server that the app may ask its user to
 * use when away from home (AP ServerTrust v1.4, Block 13, D57-B): [address] is
 * what would be saved as the server's `remote`, in the form the app dials it
 * (`https://`, the host in lower case and, for a name of other scripts, in
 * its ASCII form, the port left out where it is 443, a path ending in `/`);
 * [host] is the host and port the question names, as the app dials them;
 * [unicode] is the host as its name reads in other scripts where that differs
 * from [host] (punycode, `xn--`), "" where it does not.
 */
data class Offer(val address: String, val host: String, val unicode: String = "")

/**
 * PublicOffer decides which public address, if any, a server is asked to take
 * as its `remote` (AP ServerTrust v1.4, Block 13, D57-B). A server added from
 * the LAN holds the box's address and its CA but no public one; the box's link
 * (`GET /api/v1/app-link`, `addresses`) lists the public address where the
 * box knows one. Pure: it dials nothing and saves nothing.
 */
object PublicOffer {
    // the names that are no public ones: those of internal/server/private-suffixes.txt (RFC 6762, RFC 8375, ICANN's `.internal`, the
    // customary `.lan`, `.home` and `.localdomain`), a superset of it, and `localhost` (RFC 6761), `.corp` and `.intranet`
    internal val homeSuffixes = listOf("local", "localhost", "lan", "home", "internal", "home.arpa", "localdomain", "corp", "intranet")
    private val label = Regex("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
    // an octet has no leading zero ("012" is read as octal by some resolvers): such a host is no IP address, and no name either
    private val ipv4 = Regex("""^(0|[1-9]\d{0,2})\.(0|[1-9]\d{0,2})\.(0|[1-9]\d{0,2})\.(0|[1-9]\d{0,2})$""")
    private val port = Regex("^[0-9]{1,5}$")

    /**
     * choose is the offer for [s], from the [addresses] its link lists, or null for none: where [s] has an address from
     * elsewhere already, `remote`, whatever it is; where the link lists no `https://` address of a public host, or
     * several (the app chooses none of them); and where an address of the one's origin was declined before
     * ([Server.declined]). An address of a host in the home network (a private, loopback or link-local IP, a `.local` or
     * other name of the home network, a name without a dot), any address of the places the server is reached at in the
     * home network: its own LAN address, those it told of before (`home`, `homeProxy`) and those its link tells of now
     * ([lan], [proxy]: the box's configured names among them, which may be no reserved ones), one with a user, a query or
     * a fragment, or a path that does not end in `/`, and any `http://` address, is no candidate, and counts for nothing.
     */
    fun choose(s: Server, addresses: List<String>, lan: List<String> = emptyList(), proxy: List<String> = emptyList()): Offer? {
        if (s.remote.isNotEmpty()) return null
        val own = (listOf(s.lan) + s.home + s.homeProxy + lan + proxy).mapNotNullTo(mutableSetOf()) { originOf(it) }
        val found = addresses.mapNotNull(::candidate).filter { originOf(it.address) !in own }.distinctBy { it.address }
        val declined = s.declined.mapNotNullTo(mutableSetOf()) { originOf(it) }
        return found.singleOrNull()?.takeIf { originOf(it.address) !in declined }
    }

    // originOf is the origin of [url] (Origins.of) with the root label's dot of its host left out: `nas.example.invalid.` and
    // `nas.example.invalid` are the same place, which the candidates, written without it, are compared with.
    private fun originOf(url: String): String? {
        val o = Origins.of(url) ?: return null
        val scheme = o.substringBefore("://") + "://"
        val rest = o.substringAfter("://")
        if (rest.startsWith("[")) return o
        val colon = rest.lastIndexOf(':')
        val host = if (colon < 0) rest else rest.substring(0, colon)
        return scheme + host.trimEnd('.') + if (colon < 0) "" else rest.substring(colon)
    }

    /** candidate is the offer [url] makes, null where it is no `https://` address of a public host, in the form [Offer] describes. */
    fun candidate(url: String): Offer? {
        val s = url.trim()
        if (s.length > 2048 || !s.startsWith("https://", ignoreCase = true) || s.any { it.isWhitespace() || it.isISOControl() }) return null
        val rest = s.substring("https://".length)
        val at = rest.indexOfFirst { it == '/' || it == '?' || it == '#' }
        val authority = if (at < 0) rest else rest.substring(0, at)
        val path = if (at < 0) "/" else rest.substring(at)
        if (path.contains('?') || path.contains('#') || !path.endsWith("/")) return null
        if (authority.isEmpty() || authority.contains('@')) return null
        val (rawHost, rawPort) = hostAndPort(authority) ?: return null
        if (rawPort != null && (!port.matches(rawPort) || rawPort.toInt() !in 1..65535)) return null
        val host = publicHost(rawHost) ?: return null
        val unicode = if (rawHost.startsWith("[")) "" else runCatching { IDN.toUnicode(host) }.getOrDefault(host).takeIf { it != host }.orEmpty()
        val shown = if (rawPort == null || rawPort.toInt() == 443) host else "$host:${rawPort.toInt()}"
        val address = "https://$shown$path"
        // the app's own check of an address, which the saving makes again
        if (runCatching { ServerStore.address(address) }.getOrNull() != address) return null
        return Offer(address, shown, unicode)
    }

    // hostAndPort splits an authority, an IPv6 address in brackets; null for what is none.
    private fun hostAndPort(authority: String): Pair<String, String?>? {
        if (authority.startsWith("[")) {
            val close = authority.indexOf(']')
            if (close < 0) return null
            val tail = authority.substring(close + 1)
            if (tail.isNotEmpty() && !tail.startsWith(":")) return null
            return authority.substring(0, close + 1) to tail.removePrefix(":").takeIf { tail.isNotEmpty() }
        }
        val colon = authority.lastIndexOf(':')
        if (colon < 0) return authority to null
        return authority.substring(0, colon) to authority.substring(colon + 1)
    }

    // publicHost is [raw] as the app dials it where it is a public host, null where it is not one: a DNS name in its ASCII
    // form, or a public IPv4 or IPv6 address (in brackets).
    private fun publicHost(raw: String): String? {
        if (raw.startsWith("[")) {
            val v6 = raw.substring(1, raw.length - 1).lowercase()
            return if (publicV6(v6)) "[$v6]" else null
        }
        if (raw.isEmpty()) return null
        ipv4.matchEntire(raw)?.let { m ->
            val o = m.groupValues.drop(1).map { it.toInt() }
            return if (o.all { it in 0..255 } && publicV4(o)) raw else null
        }
        val ascii = try {
            IDN.toASCII(raw.trimEnd('.'), IDN.USE_STD3_ASCII_RULES).lowercase()
        } catch (e: IllegalArgumentException) {
            return null
        }
        if (ascii.isEmpty() || ascii.length > 253) return null
        val labels = ascii.split('.')
        if (labels.size < 2 || !labels.all { label.matches(it) }) return null
        // a name of digits alone is no name: a malformed IP address
        if (labels.last().all { it.isDigit() }) return null
        if (homeSuffixes.any { ascii == it || ascii.endsWith(".$it") }) return null
        return ascii
    }

    // publicV4 reports whether an IPv4 address is public: not this network's, private (RFC 1918), shared (RFC 6598, the
    // carrier-grade NAT's and VPNs'), loopback, link-local, multicast or reserved.
    private fun publicV4(o: List<Int>): Boolean {
        val (a, b) = o
        return !(a == 0 || a == 10 || a == 127 || a >= 224 || (a == 100 && b in 64..127) || (a == 169 && b == 254) ||
            (a == 172 && b in 16..31) || (a == 192 && b == 168))
    }

    // publicV6 reports whether an IPv6 address (the text between the brackets) is public: not unspecified, loopback,
    // unique local (fc00::/7), link-local (fe80::/10), multicast; one that embeds an IPv4 address is judged as it.
    private fun publicV6(a: String): Boolean {
        if (a.isEmpty() || !a.all { it in "0123456789abcdef:." }) return false
        val words = expandV6(a) ?: return false
        if (words.all { it == 0 } || words.take(7).all { it == 0 } && words[7] == 1) return false
        val first = words[0]
        if (first and 0xfe00 == 0xfc00 || first and 0xffc0 == 0xfe80 || first and 0xff00 == 0xff00) return false
        // ::a.b.c.d and ::ffff:a.b.c.d, and the NAT64 prefix 64:ff9b::/96: the IPv4 address in the last 32 bits
        if (words.take(5).all { it == 0 } && (words[5] == 0 || words[5] == 0xffff) ||
            words[0] == 0x64 && words[1] == 0xff9b && words.subList(2, 6).all { it == 0 }
        ) {
            return publicV4(v4Of(words[6], words[7]))
        }
        // 6to4, 2002::/16: the IPv4 address after the prefix
        if (first == 0x2002) return publicV4(v4Of(words[1], words[2]))
        return true
    }

    private fun v4Of(high: Int, low: Int) = listOf(high shr 8, high and 0xff, low shr 8, low and 0xff)

    // expandV6 is the eight 16-bit words of an IPv6 address, null for text that is none.
    private fun expandV6(a: String): List<Int>? {
        var text = a
        val dot = text.lastIndexOf('.')
        if (dot >= 0) {
            val colon = text.lastIndexOf(':')
            val m = ipv4.matchEntire(text.substring(colon + 1)) ?: return null
            val o = m.groupValues.drop(1).map { it.toInt() }
            if (o.any { it > 255 }) return null
            text = text.substring(0, colon + 1) + "%x:%x".format((o[0] shl 8) or o[1], (o[2] shl 8) or o[3])
        }
        val halves = text.split("::")
        if (halves.size > 2) return null
        val head = wordsOf(halves[0]) ?: return null
        if (halves.size == 1) return head.takeIf { it.size == 8 }
        val tail = wordsOf(halves[1]) ?: return null
        if (head.size + tail.size > 7) return null
        return head + List(8 - head.size - tail.size) { 0 } + tail
    }

    // wordsOf are the 16-bit words of colon-separated groups of hex digits, null where one is none.
    private fun wordsOf(text: String): List<Int>? {
        if (text.isEmpty()) return emptyList()
        val out = text.split(':').map { w -> if (w.length in 1..4) w.toIntOrNull(16) else null }
        return if (out.any { it == null }) null else out.filterNotNull()
    }
}
