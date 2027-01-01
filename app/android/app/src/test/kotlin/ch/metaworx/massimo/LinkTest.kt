// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.assertThrows
import org.junit.Test
import java.io.Closeable
import java.io.IOException
import java.security.cert.CertificateException
import java.util.concurrent.CountDownLatch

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
            // printable ASCII alone: a path that reorders or hides what the question shows, and a space
            "$base#v=1&n=$node&a=https://heating.example.invalid/%E2%80%AE/",
            "$base#v=1&n=$node&a=https://heating.example.invalid/%E2%80%8B/",
            "$base#v=1&n=$node&a=https://heating.example.invalid/%C3%A4/",
            "$base#v=1&n=$node&a=https://heating.example.invalid/%20/",
            // no port there is
            "$base#v=1&n=$node&a=https://heating.example.invalid:0/",
            "$base#v=1&n=$node&a=https://heating.example.invalid:65536/",
            // the phone itself, however it is written
            "$base#v=1&n=$node&a=https://127.0.0.1:62910/",
            "$base#v=1&n=$node&a=https://127.8.9.1/",
            "$base#v=1&n=$node&a=https://0.0.0.0/",
            "$base#v=1&n=$node&a=https://127.1/",
            "$base#v=1&n=$node&a=https://2130706433/",
            "$base#v=1&n=$node&a=https://0177.0.0.1/",
            "$base#v=1&n=$node&a=https://LocalHost./",
            "$base#v=1&n=$node&a=https://box.localhost:62910/",
            "$base#v=1&n=$node&a=https://ip6-localhost/",
            "$base#v=1&n=$node&a=https://%5B::1%5D:62910/",
            "$base#v=1&n=$node&a=https://%5B::%5D/",
            "$base#v=1&n=$node&a=https://%5B::ffff:127.0.0.1%5D/",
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
    fun addressesThatStay() {
        val kept = listOf("https://10.0.2.2:1/", "https://192.168.1.20:65535/", "https://massimo-00000001.local:62910/", "https://127.example.invalid/")
        assertEquals(kept, (of("$base#v=1&n=$node" + kept.joinToString("") { "&a=$it" }) as Link.Read.Of).server.addresses)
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
        // nothing that draws nothing: the Hangul fillers and the empty Braille pattern
        assertEquals("ab", name("a%E3%85%A4%E2%A0%80%E1%85%9F%E1%85%A0%EF%BE%A0b"))
        // two combining marks on a character at most, however many are sent, also with a hidden one between
        val mark = "%CC%81"
        assertEquals("e\u0301\u0301a\u0301", name("e$mark$mark$mark%E2%80%8B${mark}a$mark"))
    }

    // What Server info asks the server for: its link and code, or, at a server before the link, which has no such route,
    // that it has none; any other refusal stays a failure.
    @Test
    fun theLinkAServerMakes() {
        FakeServer().use { server ->
            val api = ServerApi("Massimo/test", { _, _, _ -> throw CertificateException("not trusted") })
            val link = api.appLink(server.base, Pin(), "session-anna")
            assertEquals("$base#v=1", link.getString("link"))
            assertEquals("data:image/png;base64,AAAA", link.getString("qr"))
            server.answering = { 404 }
            assertEquals("""{"unsupported":true}""", api.appLink(server.base, Pin(), "session-anna").toString())
            server.answering = { 403 }
            assertThrows(ServerApi.Failed::class.java) { api.appLink(server.base, Pin(), "session-anna") }
        }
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

    // A host that never ends its answer holds no follow: it ends with the whole time, and the request under way is closed.
    @Test(timeout = 20_000)
    fun theWholeFollowIsBounded() {
        val held = CountDownLatch(1)
        var closed = 0
        class Drip : (String) -> Link.Reply, Closeable {
            override fun invoke(url: String): Link.Reply {
                if (url == "https://example.org/a") return Link.Reply(302, "/b")
                held.await()
                return Link.Reply(200, null)
            }

            override fun close() {
                closed++
            }
        }
        try {
            assertEquals("at the first request", Link.Read.Plain, Link.follow("https://example.org/b", Drip(), 200))
            assertEquals("after a redirect", Link.Read.Empty, Link.follow("https://example.org/a", Drip(), 200))
            assertEquals(2, closed)
        } finally {
            held.countDown()
        }
    }

    @Test
    fun aLinkAndNoLinkAreAskedNowhere() {
        val web = Web(emptyMap())
        assertEquals(Link.Read.Of(server), Link.follow("$base#$data", web))
        assertEquals(Link.Read.None, Link.follow("http://example.org/a", web))
        assertEquals(emptyList<String>(), web.asked)
    }

    private val code = "abcde-fgh23"

    @Test
    fun anInvitationsCodeAndName() {
        val of = of("$base#$data&invite=$code&user=anna") as Link.Read.Of
        assertEquals("the server as without the two, v still 1", server.copy(invite = code, user = "anna"), of.server)
        assertEquals("the page's button, the same data", of, Link.read("massimo:add?$data&invite=$code&user=anna"))
        assertEquals("a bare one: the code another way", server.copy(invite = "", user = "anna"), (of("$base#$data&invite=&user=anna") as Link.Read.Of).server)
        // a guest who signs in already: the name alone, no code key, which is not an empty one
        val signs = (of("$base#$data&user=anna") as Link.Read.Of).server
        assertEquals(server.copy(invite = null, user = "anna"), signs)
        assertNull(signs.invite)
        assertEquals("", (of("$base#$data&invite=&user=anna") as Link.Read.Of).server.invite)
        // the name as the server writes it, a + percent-encoded
        val long = "a.b+c@example.invalid'x"
        assertEquals(long, (of("$base#$data&invite=&user=a.b%2Bc%40example.invalid%27x") as Link.Read.Of).server.user)
        assertEquals("a".repeat(254), (of("$base#$data&user=${"a".repeat(254)}") as Link.Read.Of).server.user)
        val first = (of("$base#$data&invite=$code&user=anna&invite=zzzzz-zzzzz&user=eve") as Link.Read.Of).server
        assertEquals("the first of each", listOf(code, "anna"), listOf(first.invite, first.user))
        assertEquals("a link that is none has neither", listOf(null, ""), (of("$base#$data") as Link.Read.Of).server.let { listOf(it.invite, it.user) })
    }

    @Test
    fun aMalformedInvitationRefusesTheLink() {
        for (extra in listOf(
            "invite=ABCDE-FGH23&user=anna",
            "invite=abcdefgh23&user=anna",
            "invite=abcde-fgh231&user=anna",
            "invite=abcde-fgh18&user=anna",
            "invite=abcde-fgh23%20&user=anna",
            "invite=$code",
            "invite=$code&user=",
            "invite=$code&user=Anna",
            "invite=$code&user=.anna",
            "invite=$code&user=a%20b",
            "invite=$code&user=%3Cimg%3E",
            "invite=$code&user=${"a".repeat(255)}",
            "invite=$code&user=%zz",
            "user=",
            "invite=",
        )) {
            assertEquals(extra, Link.Read.Bad, of("$base#$data&$extra"))
        }
    }

    @Test
    fun theCodeIsInNoText() {
        val read = of("$base#$data&invite=$code&user=anna") as Link.Read.Of
        for (text in listOf(read.toString(), read.server.toString(), "$read", listOf(read).toString())) {
            assertFalse(text, text.contains(code))
        }
        assertTrue(read.server.toString().contains("invite=set"))
    }

    @Test
    fun aFollowedAddressAsksNothingWithTheCode() {
        val web = Web(mapOf("https://example.org/a" to Link.Reply(302, "$base#$data&invite=$code&user=anna")))
        assertEquals(code, (Link.follow("https://example.org/a", web) as Link.Read.Of).server.invite)
        assertEquals(listOf("https://example.org/a"), web.asked)
    }

    // the page's button for an invitation: all the data in the fragment, which Android writes into no log
    @Test
    fun anInvitationsIntentKeepsItsDataInTheFragment() {
        val want = Link.Read.Of(server.copy(invite = code, user = "anna"))
        assertEquals(want, of("massimo://add#$data&invite=$code&user=anna"))
        assertEquals(want, of("massimo:add#$data&invite=$code&user=anna"))
        assertTrue(Link.holdsCode("massimo://add#$data&invite=$code&user=anna"))
    }

    @Test
    fun anInvitationsLinkIsToldByItsForm() {
        for (text in listOf("$base#$data&invite=$code&user=anna", "$base#invite=&user=anna&v=1", "massimo:add?invite=$code")) {
            assertTrue(text, Link.holdsCode(text))
        }
        for (text in listOf("$base#$data", "massimo:add?$data", "$base#$data&name=invite=", "$base#$data&reinvite=1")) {
            assertFalse(text, Link.holdsCode(text))
        }
    }

    // what the saved-state filter asks of each page of the WebView's history, its url and its original url
    @Test
    fun aPageStillAtAnInvitation() {
        assertTrue(Link.atInvitation("https://home.example.net/#invite=$code&user=anna"))
        assertTrue(Link.atInvitation("https://home.example.net/#invite=&user=anna"))
        for (url in listOf(null, "", "https://home.example.net/", "https://home.example.net/#log", "https://home.example.net/?invite=1")) {
            assertFalse("$url", Link.atInvitation(url))
        }
    }

    @Test
    fun whatTheConnectPageGetsOfALink() {
        val plain = Link.toJson(of("$base#$data"))!!
        assertEquals(listOf("addresses", "ca", "name", "node"), plain.keys().asSequence().sorted().toList())
        val invited = Link.toJson(of("$base#$data&invite=&user=anna"))!!
        assertEquals(listOf("", "anna"), listOf(invited.getString("invite"), invited.getString("user")))
        assertEquals(code, Link.toJson(of("$base#$data&invite=$code&user=anna"))!!.getString("invite"))
        val signs = Link.toJson(of("$base#$data&user=anna"))!!
        assertEquals("anna", signs.getString("user"))
        assertFalse("no code key, not an empty one", signs.has("invite"))
        assertEquals("bad", Link.toJson(of("$base#$data&invite=nonsense&user=anna"))!!.getString("error"))
        assertNull(Link.toJson(Link.Read.None))
    }
}
