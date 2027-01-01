// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONObject
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.URI
import java.net.URL
import java.net.URLDecoder
import java.net.UnknownHostException
import java.util.Base64
import java.util.concurrent.Callable
import java.util.concurrent.ExecutionException
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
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
    private const val MAX_MARKS = 2
    private const val TIMEOUT_MS = 4000

    /** FOLLOW_MS is how long a whole [follow] takes at most, whatever each of its answers does. */
    const val FOLLOW_MS = 15_000L

    // letters and signs that draw nothing: the Hangul fillers and the empty Braille pattern
    private val blanks = setOf(0x115F, 0x1160, 0x2800, 0x3164, 0xFFA0)
    private val quad = Regex("""((25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])""")
    private val own = setOf("localhost", "localhost.localdomain", "localhost6", "localhost6.localdomain6", "ip6-localhost", "ip6-loopback")
    internal val nodes = Regex("""[A-Za-z0-9._-]{1,64}""")
    private val hashes = Regex("""[A-Za-z0-9_-]{43}""")
    private val digits = Regex("""[0-9]+""")

    // an invitation's two values (AP Apartments v1.6, Block 16): the one-time code as the server writes it, and a login
    // name by the server's rule, which Block 14 widens to 254 characters with + and '
    private val codes = Regex("""[a-z2-7]{5}-[a-z2-7]{5}""")
    private val users = Regex("""[a-z0-9][a-z0-9._@+'-]{0,253}""")

    // the fragment the connect page opens a server at for an invitation: the two values, percent-encoded as
    // encodeURIComponent writes them, and nothing else
    private val invited = Regex("""(invite=([a-z2-7]{5}-[a-z2-7]{5})?&)?user=[a-z0-9](?:[a-z0-9._'-]|%40|%2B){0,253}""")

    // an invitation's code in a link's data, wherever the link holds it
    private val coded = Regex("""[#?&]invite=""")

    /** holdsCode reports whether [text], a link, is an invitation's by its form, whose data the activity drops. */
    fun holdsCode(text: String): Boolean = coded.containsMatchIn(text)

    /** atInvitation reports whether [url], a page of the WebView's history, still has an invitation's fragment. */
    fun atInvitation(url: String?): Boolean = url.orEmpty().substringAfter('#', "").startsWith("invite=")

    /**
     * toJson is what the connect page gets of a link: the server it names,
     * with `user` for an invitation and `invite` where the link has it, the
     * code or "" (contract version 14), the code the page's alone; `{error}` for one it cannot add from; null for a
     * text that is none.
     */
    fun toJson(read: Read): JSONObject? = when (read) {
        is Read.Of -> JSONObject()
            .put("node", read.server.node)
            .put("ca", read.server.ca)
            .put("name", read.server.name)
            .put("addresses", JSONArray(read.server.addresses))
            // put leaves a null invite out: an absent and an empty one stay two things
            .apply { if (read.server.user.isNotEmpty()) put("user", read.server.user).put("invite", read.server.invite) }
        Read.Newer -> JSONObject().put("error", "newer")
        Read.Bad -> JSONObject().put("error", "bad")
        Read.Empty -> JSONObject().put("error", "empty")
        Read.Plain, Read.None -> null
    }

    /** opensInvitation reports whether [fragment], without its `#`, is an invitation's, which `open` may load. */
    fun opensInvitation(fragment: String): Boolean = invited.matches(fragment)

    /**
     * Server is what a link says of a server: its node id, the fingerprint of
     * its CA's key as the app writes one (`SHA256:` and base64), "" for none,
     * the name it gives, "" for none, and its `https://` addresses. An invitation (AP Apartments v1.6, Block 16) names
     * the guest's login name too, [user], "" for a link that is none, and [invite]: the one-time code; "" where the code
     * comes another way; null for a guest who signs in already, the link naming the user alone. The code is in no text
     * of this object: a log or a crash that prints it says only that there is one.
     */
    data class Server(
        val node: String,
        val ca: String,
        val name: String,
        val addresses: List<String>,
        val invite: String? = null,
        val user: String = "",
    ) {
        override fun toString(): String =
            "Server(node=$node, ca=$ca, name=$name, addresses=$addresses, invite=${if (invite.isNullOrEmpty()) invite else "set"}, user=$user)"
    }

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
        var invite: String? = null
        var user: String? = null
        val addresses = LinkedHashSet<String>()
        for ((key, raw) in pairs) {
            val value = decode(raw) ?: return Read.Bad
            when (key) {
                "n" -> if (node.isEmpty()) node = value
                "ca" -> if (ca.isEmpty()) ca = fingerprint(value) ?: return Read.Bad
                "name" -> if (name.isEmpty()) name = shown(value)
                "a" -> if (addresses.size < MAX_ADDRESSES) address(value)?.let(addresses::add)
                "invite" -> if (invite == null) invite = value
                "user" -> if (user == null) user = value
                // a key this app does not know says nothing to it
            }
        }
        if (!nodes.matches(node) || addresses.isEmpty()) return Read.Bad
        // either key makes the link an invitation, which needs a name; a value of another form refuses the link whole
        if (invite != null || user != null) {
            if (user == null || !users.matches(user)) return Read.Bad
            if (!invite.isNullOrEmpty() && !codes.matches(invite)) return Read.Bad
        }
        return Read.Of(Server(node, ca, name, addresses.toList(), invite, user.orEmpty()))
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

    // an address the app may save, over https alone, of printable ASCII, so that the question shows it as it is, at a
    // port there is, and not the phone's own; null for any other
    private fun address(value: String): String? {
        if (value.length > MAX_ADDRESS || !value.startsWith("https://") || value.any { it !in '!'..'~' }) return null
        val saved = try {
            ServerStore.address(value)
        } catch (e: BridgeException) {
            return null
        }
        val u = URI(saved)
        if (u.port != -1 && u.port !in 1..65535) return null
        return saved.takeUnless { phoneItself(u.host) }
    }

    // whether [host] is the phone's own: a loopback address, or the unspecified one, which reaches it too. A name's last
    // label starts with no digit; a number is a dotted quad written in full, any other being read by each resolver its
    // own way. No name is resolved.
    internal fun phoneItself(host: String): Boolean {
        val h = host.lowercase().removePrefix("[").removeSuffix("]").trimEnd('.')
        if (':' in h) {
            return try {
                InetAddress.getByName(h).let { it.isLoopbackAddress || it.isAnyLocalAddress }
            } catch (e: UnknownHostException) {
                true
            }
        }
        if (h.substringAfterLast('.').firstOrNull()?.isDigit() != true) return h in own || h.endsWith(".localhost")
        return !quad.matches(h) || h.substringBefore('.').toInt().let { it == 0 || it == 127 }
    }

    // a name as it is shown: no control or format character, among them those
    // that reorder a text, none that draws nothing, no more than MAX_MARKS
    // combining marks on a character, its spaces single, and no more than
    // MAX_NAME
    private fun shown(value: String): String {
        val kept = StringBuilder()
        var i = 0
        var n = 0
        var marks = 0
        while (i < value.length && n < MAX_NAME) {
            val c = value.codePointAt(i)
            i += Character.charCount(c)
            val space = Character.isWhitespace(c) || Character.isSpaceChar(c)
            val type = Character.getType(c).toByte()
            val hidden = c in blanks || when (type) {
                Character.CONTROL, Character.FORMAT, Character.SURROGATE, Character.UNASSIGNED, Character.PRIVATE_USE -> true
                else -> false
            }
            val mark = type == Character.NON_SPACING_MARK || type == Character.COMBINING_SPACING_MARK || type == Character.ENCLOSING_MARK
            if (space) {
                if (kept.isNotEmpty() && kept.last() != ' ') kept.append(' ')
                marks = 0
            } else if (hidden || (mark && marks == MAX_MARKS)) {
                continue
            } else {
                kept.appendCodePoint(c)
                marks = if (mark) marks + 1 else 0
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
     * [Read.Empty] where it does and leads to no link. All of it takes
     * [within] ms at most: a host that drips its answer is let go, the
     * request closed where [ask] is [Closeable]. To be called for the user's
     * own act alone.
     */
    fun follow(text: String, ask: (String) -> Reply = Asking(), within: Long = FOLLOW_MS): Read {
        val first = read(text)
        if (first !is Read.Plain) return first
        // a thread for the requests, so that waiting for one can end while it still reads
        val pool = Executors.newSingleThreadExecutor { r -> Thread(r, "massimo-link").apply { isDaemon = true } }
        return try {
            hops(text.trim(), first, ask, pool, System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(within))
        } finally {
            pool.shutdown()
        }
    }

    private fun hops(text: String, first: Read, ask: (String) -> Reply, pool: ExecutorService, deadline: Long): Read {
        var current = text
        var hops = 0
        while (true) {
            val none = if (hops == 0) first else Read.Empty
            val url = current.substringBefore('#')
            val asked = pool.submit(Callable { ask(url) })
            val reply = try {
                asked.get((deadline - System.nanoTime()).coerceAtLeast(0), TimeUnit.NANOSECONDS)
            } catch (e: TimeoutException) {
                asked.cancel(true)
                (ask as? Closeable)?.close()
                return none
            } catch (e: ExecutionException) {
                if (e.cause is IOException || e.cause is IllegalArgumentException) return none
                throw e
            }
            if (reply.status != 301 && reply.status != 302) return none
            val location = reply.location ?: return none
            if (hops == MAX_HOPS) return Read.Empty
            var target = try {
                URI(url).resolve(URI(location.trim())).toString()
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

    // Asking asks an address as a stranger would: the system's trust alone, no
    // cookie (the app sets no CookieHandler, and the WebView's cookies are not
    // this connection's), no redirect followed, and a User-Agent that names
    // neither the phone nor the app's version. close ends the request under way.
    private class Asking : (String) -> Reply, Closeable {
        @Volatile
        private var open: HttpsURLConnection? = null

        override fun invoke(url: String): Reply {
            val c = URL(url).openConnection() as HttpsURLConnection
            open = c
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

        override fun close() {
            open?.disconnect()
        }
    }
}
