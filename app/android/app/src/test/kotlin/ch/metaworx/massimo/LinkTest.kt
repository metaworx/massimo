// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test
import java.io.IOException

/** LinkTest reads the link that adds a server, and follows one without its data (AP ServerTrust, Block 10). */
class LinkTest {
    private val node = "01999999-0000-7000-8000-000000000001"

    // the SHA-256 of nothing, as the server writes it in a link and as the app writes a fingerprint
    private val caLink = "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU"
    private val ca = "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU"
    private val base = "https://app.massimo.metaworx.ch/add"
    private val address = "https://192.168.1.20:62910/"
    private val data = "v=1&n=$node&ca=$caLink&a=https://heating.example.invalid/&a=$address&name=Haus%20%26%20Hof%20%2B%20%C3%84h"
    private val server = Link.Server(node, ca, "Haus & Hof + Äh", listOf("https://heating.example.invalid/", address))

    private fun of(text: String) = Link.read(text)

    private fun name(value: String) = (of("$base#v=1&n=$node&a=$address&name=$value") as Link.Read.Of).server.name

    @Test
    fun theLinkAsTheServerMakesIt() {
        assertEquals(Link.Read.Of(server), of("$base#$data"))
        assertEquals(" around it, whatever its host: read as it is", Link.Read.Of(server), of("  https://short.example.org/x#$data\n"))
        // the page's button: the same data in the query of the app's scheme
        assertEquals(Link.Read.Of(server), of("massimo:add?$data"))
        assertEquals(Link.Read.Of(server), of("massimo://add?$data"))
        assertEquals("a key this app does not know says nothing to it", Link.Read.Of(server), of("$base#$data&otp=123456&x"))
        // IPv6 in brackets, percent-encoded as the server writes it; an address once; no CA and no name
        assertEquals(
            Link.Read.Of(Link.Server(node, "", "", listOf("https://[2001:db8::7]:62910/"))),
            of("$base#v=1&n=$node&a=https://%5B2001:db8::7%5D:62910/&a=https://%5B2001:db8::7%5D:62910/"),
        )
    }

    @Test
    fun aNewerFormIsRefused() {
        for (v in listOf("2", "10", "99999999999999999999")) {
            assertEquals(v, Link.Read.Newer, of("$base#v=$v&n=$node&a=$address"))
            assertEquals("whatever else it holds", Link.Read.Newer, of("$base#v=$v&n=%zz"))
        }
        assertEquals(Link.Read.Newer, of("massimo:add?v=2"))
    }

    @Test
    fun whatHoldsNoServer() {
        for (
        text in listOf(
            "$base#v=0&n=$node&a=$address",
            "$base#v=x&n=$node&a=$address",
            "$base#v=&n=$node&a=$address",
            "massimo:add",
            "massimo:add?n=$node&a=$address",
            "$base#v=1&a=$address",
            "$base#v=1&n=$node",
            "$base#v=1&n=a%20b&a=$address",
            "$base#v=1&n=${"a".repeat(65)}&a=$address",
            "$base#v=1&n=$node&a=$address&ca=short",
            "$base#v=1&n=$node&a=$address&ca=${caLink.dropLast(1)}%2F",
            "$base#v=1&n=$node&a=$address&name=%zz",
            "$base#$data&pad=${"a".repeat(4096)}",
            // no address the app saves, over TLS alone: each of these, and nothing else
            "$base#v=1&n=$node&a=http://192.168.1.20:62910/",
            "$base#v=1&n=$node&a=https://user:pw@heating.example.invalid/",
            "$base#v=1&n=$node&a=https://heating.example.invalid/%3Fq=1",
            "$base#v=1&n=$node&a=https://heating.example.invalid",
            "$base#v=1&n=$node&a=javascript:alert(1)",
            "$base#v=1&n=$node&a=https://appassets.androidplatform.net/",
        )
        ) {
            assertEquals(text, Link.Read.Bad, of(text))
        }
    }

    @Test
    fun whatIsNoLink() {
        for (text in listOf("https://heating.example.invalid/", "https://example.org/x#top", base, "https://example.org/x?v=1")) {
            assertEquals(text, Link.Read.Plain, of(text))
        }
        for (text in listOf("", "192.168.1.20:8099", "http://192.168.1.20/#v=1&n=$node&a=$address", "heating.example.invalid", "ftp://x/#v=1")) {
            assertEquals(text, Link.Read.None, of(text))
        }
    }

    @Test
    fun addressesAreLimited() {
        val many = (1..40).joinToString("") { "&a=https://192.0.2.$it/" }
        assertEquals(Link.MAX_ADDRESSES, (of("$base#v=1&n=$node$many") as Link.Read.Of).server.addresses.size)
    }

    // a name is shown as it is: no character that hides or reorders, one line, and not without end
    @Test
    fun theNameIsMadeShowable() {
        assertEquals("a b c", name("%20a%0A%09b%E2%80%AE%00%20c%20"))
        assertEquals(80, name("x".repeat(300)).length)
        assertEquals("<b>x</b>", name("%3Cb%3Ex%3C/b%3E"))
        assertEquals("a+b", name("a+b"))
    }

    // the addresses asked, and what each answers
    private class Web(private val answers: Map<String, Link.Reply>) : (String) -> Link.Reply {
        val asked = mutableListOf<String>()

        override fun invoke(url: String): Link.Reply {
            asked += url
            return answers[url] ?: throw IOException("refused")
        }
    }

    private fun moved(to: String, status: Int = 302) = Link.Reply(status, to)

    @Test
    fun aRedirectLeadsToALink() {
        val web = Web(mapOf("https://example.org/a" to moved("$base#$data", 301)))
        assertEquals(Link.Read.Of(server), Link.follow("https://example.org/a", web))
        assertEquals("asked once, and no further than the data", listOf("https://example.org/a"), web.asked)
    }

    // the fragment is never sent, is carried along where the target names none, and a target may be relative
    @Test
    fun theFragmentIsCarried() {
        val web = Web(mapOf("https://example.org/a" to moved("/b"), "https://example.org/b" to moved("$base#$data")))
        assertEquals(Link.Read.Of(server), Link.follow("https://example.org/a#mine", web))
        assertEquals(listOf("https://example.org/a", "https://example.org/b"), web.asked)
    }

    @Test
    fun fiveRedirectsAtMost() {
        fun chain(n: Int) = Web((0 until n).associate { "https://example.org/$it" to moved(if (it == n - 1) "$base#$data" else "${it + 1}") })
        assertEquals(Link.Read.Of(server), Link.follow("https://example.org/0", chain(5)))
        val six = chain(6)
        assertEquals(Link.Read.Empty, Link.follow("https://example.org/0", six))
        assertEquals("the sixth not followed", 6, six.asked.size)
    }

    @Test
    fun whatLeadsToNoLink() {
        val start = "https://example.org/a"
        val cases = mapOf(
            "to http" to moved("http://example.org/b#$data"),
            "to another scheme" to moved("massimo:add?$data"),
            "no address" to moved("https://exa mple"),
        )
        for ((name, reply) in cases) {
            val web = Web(mapOf(start to reply))
            assertEquals(name, Link.Read.Empty, Link.follow(start, web))
            assertEquals(name, listOf(start), web.asked)
        }
        assertEquals("an end without the data", Link.Read.Empty, Link.follow(start, Web(mapOf(start to moved("/b"), "https://example.org/b" to Link.Reply(200, null)))))
        // no redirect at all: a server's address, or an unreachable one
        for (reply in listOf(Link.Reply(200, null), Link.Reply(404, null), Link.Reply(307, "$base#$data"), Link.Reply(302, null))) {
            assertEquals(reply.toString(), Link.Read.Plain, Link.follow(start, Web(mapOf(start to reply))))
        }
        assertEquals(Link.Read.Plain, Link.follow(start, Web(emptyMap())))
    }

    @Test
    fun aLinkAndNoLinkAreAskedNowhere() {
        val web = Web(emptyMap())
        assertEquals(Link.Read.Of(server), Link.follow("$base#$data", web))
        assertEquals(Link.Read.None, Link.follow("http://example.org/a", web))
        assertEquals(emptyList<String>(), web.asked)
    }
}
