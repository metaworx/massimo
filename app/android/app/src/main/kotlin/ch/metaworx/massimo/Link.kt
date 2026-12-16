// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.URI
import java.net.URL
import java.net.URLDecoder
import java.util.Base64
import javax.net.ssl.HttpsURLConnection

/**
 * Link reads the link that adds a server (AP ServerTrust, "The link and its
 * code"; docs/api-v1.md, "The link"), which the server makes
 * (internal/applink): the one place the app reads its form. The data is the
 * fragment of an `https://` address, whatever its host, or the query of a
 * `massimo:` one. A link comes from anyone, a stranger's web page among
 * them: every field is checked here, nothing of one is trusted, and reading
 * one sends nothing.
 */
object Link {
    /** HOST is the app's host, which the manifest declares (D22-B, D24-A). */
    const val HOST = "app.massimo.metaworx.ch"

    /** VERSION is the form this app reads, the link's `v`; a higher one is refused. */
    const val VERSION = 1

    /** MAX_ADDRESSES is how many of a link's addresses are taken, no more than one `probe` asks. */
    const val MAX_ADDRESSES = 16

    private const val MAX_LINK = 4096
    private const val MAX_ADDRESS = 200
    private const val MAX_NAME = 80
    private const val MAX_HOPS = 5
    private const val TIMEOUT_MS = 4000
    private val nodes = Regex("""[A-Za-z0-9._-]{1,64}""")
    private val hashes = Regex("""[A-Za-z0-9_-]{43}""")
    private val digits = Regex("""[0-9]+""")

    /**
     * Server is what a link says of a server: its node id, the fingerprint of
     * its CA's key as the app writes one (`SHA256:` and base64), "" for none,
     * the name it gives, "" for none, and its `https://` addresses.
     */
    data class Server(val node: String, val ca: String, val name: String, val addresses: List<String>)

    /** Read is what a text is. */
    sealed class Read {
        /** Of is a link with a server's data. */
        data class Of(val server: Server) : Read()

        /** Newer is a link of a form above [VERSION]. */
        object Newer : Read()

        /** Bad is a link whose data is no server's. */
        object Bad : Read()

        /** Plain is an `https://` address without the data: a server's, or one that redirects to a link. */
        object Plain : Read()

        /** None is no link and no `https://` address. */
        object None : Read()

        /** Empty is an address that redirected and holds no server at its end. */
        object Empty : Read()
    }

    /** read is what [text] is, by its form alone: nothing is sent. */
    fun read(text: String): Read {
        val t = text.trim()
        val scheme = t.substringBefore(':', "").lowercase()
        val data = when (scheme) {
            "massimo" -> t.substringBefore('#').substringAfter('?', "").ifEmpty { t.substringAfter('#', "") }
            "https" -> t.substringAfter('#', "")
            else -> return Read.None
        }
        if (scheme == "https" && data.split('&').none { it.startsWith("v=") }) return Read.Plain
        return if (t.length > MAX_LINK) Read.Bad else data(data)
    }

    private fun data(data: String): Read {
        val pairs = data.split('&').filter { it.isNotEmpty() }.map { it.substringBefore('=') to it.substringAfter('=', "") }
        // the form first: a newer one may write anything else another way
        val v = pairs.firstOrNull { it.first == "v" }?.second ?: return Read.Bad
        if (!digits.matches(v)) return Read.Bad
        if ((v.toIntOrNull() ?: Int.MAX_VALUE) > VERSION) return Read.Newer
        if (v.toInt() != VERSION) return Read.Bad
        var node = ""
        var ca = ""
        var name = ""
        val addresses = LinkedHashSet<String>()
        for ((key, raw) in pairs) {
            val value = decode(raw) ?: return Read.Bad
            when (key) {
                "n" -> if (node.isEmpty()) node = value
                "ca" -> if (ca.isEmpty()) ca = fingerprint(value) ?: return Read.Bad
                "name" -> if (name.isEmpty()) name = shown(value)
                "a" -> if (addresses.size < MAX_ADDRESSES) address(value)?.let(addresses::add)
                // a key this app does not know says nothing to it
            }
        }
        if (!nodes.matches(node) || addresses.isEmpty()) return Read.Bad
        return Read.Of(Server(node, ca, name, addresses.toList()))
    }

    // decode takes the percent escapes of a value; a + is itself
    private fun decode(s: String): String? = try {
        URLDecoder.decode(s.replace("+", "%2B"), "UTF-8")
    } catch (e: IllegalArgumentException) {
        null
    }

    // the CA's fingerprint of a link's `ca`, the SHA-256 in base64 of the URL's alphabet
    private fun fingerprint(value: String): String? {
        if (!hashes.matches(value)) return null
        return "SHA256:" + Base64.getEncoder().withoutPadding().encodeToString(Base64.getUrlDecoder().decode(value))
    }

    // an address the app may save, over https alone; null for any other
    private fun address(value: String): String? {
        if (value.length > MAX_ADDRESS || !value.startsWith("https://")) return null
        return try {
            ServerStore.address(value)
        } catch (e: BridgeException) {
            null
        }
    }

    // a name as it is shown: no control or format character, among them those
    // that reorder a text, its spaces single, and no more than MAX_NAME
    private fun shown(value: String): String {
        val kept = StringBuilder()
        var i = 0
        var n = 0
        while (i < value.length && n < MAX_NAME) {
            val c = value.codePointAt(i)
            i += Character.charCount(c)
            val space = Character.isWhitespace(c) || Character.isSpaceChar(c)
            val hidden = when (Character.getType(c).toByte()) {
                Character.CONTROL, Character.FORMAT, Character.SURROGATE, Character.UNASSIGNED, Character.PRIVATE_USE -> true
                else -> false
            }
            if (space) {
                if (kept.isNotEmpty() && kept.last() != ' ') kept.append(' ')
            } else if (!hidden) {
                kept.appendCodePoint(c)
            } else {
                continue
            }
            n++
        }
        return kept.toString().trim()
    }

    /** Reply is an answer's status and its `Location`, the body left unread. */
    data class Reply(val status: Int, val location: String?)

    /**
     * follow is what [text] is, an `https://` address without the data asked
     * for where it leads (AP ServerTrust, "Redirects"): once each, with no
     * cookie and nothing of the app's, a 301 or a 302 followed, five in a
     * row at most, to `https://` alone, the fragment carried along where the
     * target names none; the body is not read. The first address that holds
     * the data is the link. [Read.Plain] where [text] does not redirect,
     * [Read.Empty] where it does and leads to no link. To be called for the
     * user's own act alone.
     */
    fun follow(text: String, ask: (String) -> Reply = ::get): Read {
        val first = read(text)
        if (first !is Read.Plain) return first
        var current = text.trim()
        var hops = 0
        while (true) {
            val none = if (hops == 0) first else Read.Empty
            val reply = try {
                ask(current.substringBefore('#'))
            } catch (e: IOException) {
                return none
            } catch (e: IllegalArgumentException) {
                return none
            }
            if (reply.status != 301 && reply.status != 302) return none
            val location = reply.location ?: return none
            if (hops == MAX_HOPS) return Read.Empty
            var target = try {
                URI(current.substringBefore('#')).resolve(URI(location.trim())).toString()
            } catch (e: java.net.URISyntaxException) {
                return Read.Empty
            } catch (e: IllegalArgumentException) {
                return Read.Empty
            }
            if (!target.startsWith("https://", ignoreCase = true)) return Read.Empty
            if ('#' !in target && '#' in current) target += "#" + current.substringAfter('#')
            current = target
            hops++
            val next = read(current)
            if (next !is Read.Plain) return next
        }
    }

    // get asks [url] as a stranger would: the system's trust alone, no cookie
    // (the app sets no CookieHandler, and the WebView's cookies are not this
    // connection's), no redirect followed, and a User-Agent that names
    // neither the phone nor the app's version
    private fun get(url: String): Reply {
        val c = URL(url).openConnection() as HttpsURLConnection
        c.instanceFollowRedirects = false
        c.useCaches = false
        c.connectTimeout = TIMEOUT_MS
        c.readTimeout = TIMEOUT_MS
        c.setRequestProperty("User-Agent", "massimo")
        return try {
            Reply(c.responseCode, c.getHeaderField("Location"))
        } finally {
            c.disconnect()
        }
    }
}
