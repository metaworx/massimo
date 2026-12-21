// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.net.InetAddress
import java.net.InetSocketAddress
import java.security.Signature
import java.security.cert.CertificateException
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import java.util.Base64

/**
 * ServerApiBoundTest: a bound login's requests carry the phone's signature, a clock found off is corrected from the
 * answer's Date and sent once more, and a key is made bound with a proof in its body (AP MobileApp v1.7, Block 22).
 */
class ServerApiBoundTest {
    private val noSystemTrust = Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") }
    private val keys = JvmBindKeys()
    private val id = "0123456789abcdef01234567"
    private val alias = BindKey.alias(id)

    // the server's clock is the real one, since the JDK's HttpServer writes its own Date on every answer, whatever a
    // handler sets: the fake keeps the Date each answer carried ([dates]); the phone's clock stands still, 90 s ahead of
    // the real one at the start
    private val phoneMs = System.currentTimeMillis() + 90_000
    private val phoneS = phoneMs / 1000
    private val proof = KeyProof(keys) { phoneMs }
    private var bound = true

    // the fake speaks plain HTTP: the proofs take it for an https address, whose clock is learnt (D32-A), unless [asPlain]
    private var asPlain = false

    private fun seenAs(base: String): String = if (asPlain) base else base.replaceFirst("http://", "https://")

    private val proofs = object : Proofs {
        override fun header(server: String, base: String): String? {
            if (!bound) return null
            if (!keys.has(alias)) throw BindGone()
            return proof.header(alias, seenAs(base), 42)
        }

        override fun make(alias: String, base: String): String = proof.make(alias, seenAs(base))

        override fun note(base: String, dateMs: Long) = proof.note(seenAs(base), dateMs)
    }
    private val api = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, proofs = proofs, keyOver = { true })

    private lateinit var server: HttpServer
    private lateinit var base: String
    private val seen = mutableListOf<String>() // "<method> <path>"
    private val headers = mutableListOf<String>()
    private val bodies = mutableListOf<String>()
    private val passwords = mutableListOf<String>() // the password's proof each request carried, "" for none
    private val dates = mutableListOf<Long>() // the Date of each answer, in Unix seconds

    // what the fake does: the number of requests with a proof it answers clock_off first, and the offset it names
    private var clockOffs = 0
    private var offset = 90

    private fun answer(ex: HttpExchange, code: Int, body: String) {
        val b = body.toByteArray()
        ex.responseHeaders.add("Content-Type", "application/json")
        ex.sendResponseHeaders(code, b.size.toLong())
        dated(ex)
        ex.responseBody.use { it.write(b) }
    }

    // dated keeps the Date the server wrote on the answer of [ex], once its headers are sent
    private fun dated(ex: HttpExchange) {
        val d = ZonedDateTime.parse(ex.responseHeaders.getFirst("Date"), DateTimeFormatter.RFC_1123_DATE_TIME).toEpochSecond()
        synchronized(seen) { dates.add(d) }
    }

    @Before
    fun start() {
        keys.make(alias)
        server = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        server.createContext("/") { ex ->
            val path = ex.requestURI.rawPath
            val body = ex.requestBody.readBytes().toString(Charsets.UTF_8)
            val h = ex.requestHeaders.getFirst(KeyProof.HEADER).orEmpty()
            val hasBearer = ex.requestHeaders.getFirst("Authorization") != null
            synchronized(seen) {
                seen.add("${ex.requestMethod} $path")
                headers.add(h)
                bodies.add(body)
                passwords.add(ex.requestHeaders.getFirst(ServerApi.PROOF_HEADER).orEmpty())
            }
            val carried = h.isNotEmpty() || body.contains("bind_proof")
            when {
                carried && clockOffs > 0 -> {
                    clockOffs--
                    answer(ex, 401, """{"error":"off","code":"clock_off","params":{"offset":$offset}}""")
                }
                ex.requestMethod == "GET" && path == "/healthz" -> answer(ex, 200, """{"ok":true,"features":{"key_proof":"1.0"}}""")
                ex.requestMethod == "GET" && path == "/api/v1/me" && hasBearer ->
                    answer(ex, 200, """{"mode":"users","user":{"name":"anna"},"token":{"id":7,"kind":"session"}}""")
                ex.requestMethod == "POST" && path == "/api/v1/users/anna/tokens" -> answer(ex, 201, """{"token":"key-secret","id":42,"kind":"api","bound":true}""")
                ex.requestMethod == "POST" && path == "/api/v1/tokens/revoke" -> {
                    ex.sendResponseHeaders(204, -1)
                    dated(ex)
                    ex.close()
                }
                else -> answer(ex, 401, """{"error":"missing or wrong token","code":"token_wrong"}""")
            }
        }
        server.start()
        base = "http://127.0.0.1:${server.address.port}/"
    }

    @After
    fun stop() = server.stop(0)

    private fun field(header: String, name: String): String = Regex("""(?:^|, )$name=([^,]*)""").find(header)!!.groupValues[1]

    @Test
    fun everyRequestOfABoundLoginWithABearerCarriesTheHeader() {
        assertEquals("anna", api.me(base, Pin(), "session-1"))
        api.me(base, Pin(), "session-1")
        assertEquals(2, headers.size)
        assertTrue(headers.toString(), headers.all { it.isNotEmpty() })
        // the first request is read by the phone's own clock: 90 s ahead
        assertEquals(phoneS.toString(), field(headers[0], "t"))
        assertEquals("0", field(headers[0], "d"))
    }

    @Test
    fun theHeaderIsSignedForTheKeyAndTheWindow() {
        api.me(base, Pin(), "session-1")
        val h = headers.single()
        val t = field(h, "t").toLong()
        val w = field(h, "w").toLong()
        assertEquals(KeyProof.window(t), w)
        val ok = Signature.getInstance("SHA256withECDSA").apply {
            initVerify(keys.public(alias))
            update(KeyProof.text("request", w, 42).toByteArray(Charsets.UTF_8))
        }.verify(Base64.getUrlDecoder().decode(field(h, "s")))
        assertTrue(ok)
    }

    @Test
    fun noHeaderForALoginNotBoundOrARequestWithoutABearer() {
        bound = false
        api.me(base, Pin(), "session-1")
        assertEquals(listOf(""), headers)
        bound = true
        headers.clear()
        assertEquals(ServerApi.Taken.TAKEN, api.revokeCode(base, Pin(), RevokeCode.of("key-secret")))
        assertEquals("a revoke code lets nothing in: no header", listOf(""), headers)
    }

    @Test
    fun theDateOfEveryAnswerTeachesTheServersClock() {
        api.me(base, Pin(), "session-1") // read by the phone's clock, 90 s ahead
        api.me(base, Pin(), "session-1") // read by the server's, from the first answer's Date
        assertEquals(phoneS.toString(), field(headers[0], "t"))
        assertEquals("the first answer's Date", dates[0], field(headers[1], "t").toLong())
        assertEquals("the phone's clock less the server's", (phoneS - dates[0]).toString(), field(headers[1], "d"))
    }

    @Test
    fun aClockOffIsCorrectedFromTheAnswersDateAndSentOnce() {
        clockOffs = 1
        assertEquals("anna", api.me(base, Pin(), "session-1"))
        assertEquals(2, headers.size)
        // the first by the phone's clock, 90 s ahead of the server; the retry by the server's own, from the refusal's Date
        assertEquals(phoneS.toString(), field(headers[0], "t"))
        assertEquals("the refusal's Date", dates[0], field(headers[1], "t").toLong())
        assertEquals("the phone's clock less the server's", (phoneS - dates[0]).toString(), field(headers[1], "d"))
    }

    @Test
    fun aSecondClockOffIsThrownAsTheOffsetAndForgetsNothing() {
        clockOffs = 5
        offset = -42
        try {
            api.me(base, Pin(), "session-1")
            fail("no answer expected")
        } catch (e: ClockOff) {
            assertEquals(-42, e.offset)
            assertFalse(e.ahead)
        } catch (e: ServerApi.Refused) {
            fail("a clock off is no refusal of the session: $e")
        }
        assertEquals("one retry only", 2, headers.size)
    }

    @Test
    fun atAPlainAddressAClockOffIsNotCorrectedFromTheAnswersDate() {
        asPlain = true
        clockOffs = 2
        try {
            api.me(base, Pin(), "session-1")
            fail("a second clock_off is thrown")
        } catch (e: ClockOff) {
            assertEquals(90L, e.offset)
        }
        assertEquals(2, headers.size)
        assertTrue(headers.toString(), headers.all { field(it, "d") == "0" && field(it, "t") == phoneS.toString() })
        assertEquals(0L, proof.offsetMs(base))
    }

    @Test
    fun aKeyIsMadeBoundWithAProofInItsBody() {
        val spki = Base64.getUrlEncoder().withoutPadding().encodeToString(keys.make(alias))
        val made = api.createKey(base, Pin(), "session-1", "anna", "Phone", spki, alias)
        assertEquals(42L, made.id)
        val body = JSONObject(bodies.single())
        assertEquals("Phone", body.getString("label"))
        assertEquals(spki, body.getString("bind_key"))
        val p = body.getString("bind_proof")
        val ok = Signature.getInstance("SHA256withECDSA").apply {
            initVerify(keys.public(alias))
            update(KeyProof.text("make", field(p, "w").toLong(), 0).toByteArray(Charsets.UTF_8))
        }.verify(Base64.getUrlDecoder().decode(field(p, "s")))
        assertTrue("a proof of purpose make for key id 0", ok)
        assertEquals("the caller's own header is its own: the bound login's here", 1, headers.count { it.isNotEmpty() })
    }

    @Test
    fun theMakeProofIsMadeAnewForTheRetryAfterAClockOff() {
        bound = false // a session of the password: no header of its own, only the body's proof
        val spki = Base64.getUrlEncoder().withoutPadding().encodeToString(keys.make(alias))
        clockOffs = 1
        api.createKey(base, Pin(), "session-1", "anna", "Phone", spki, alias)
        assertEquals(2, bodies.size)
        val first = JSONObject(bodies[0]).getString("bind_proof")
        val second = JSONObject(bodies[1]).getString("bind_proof")
        assertEquals(phoneS.toString(), field(first, "t"))
        assertEquals("corrected by the refusal's Date", dates[0].toString(), field(second, "t"))
    }

    @Test
    fun aBoundKeysRequestCarriesThePasswordsProofToo() {
        // Store login after a 403 password_needed at a server that binds (D162-A with Block 22): the password's proof in
        // its header, the make proof in the body and the bound session's own signature on one request; the retry after
        // a clock off carries the same password's proof, which the server judges after the body's (AP KeyLife, D32-A)
        val spki = Base64.getUrlEncoder().withoutPadding().encodeToString(keys.make(alias))
        clockOffs = 1
        val made = api.createKey(base, Pin(), "session-1", "anna", "Phone", spki, alias, proof = "proof-1")
        assertEquals(42L, made.id)
        assertEquals(listOf("proof-1", "proof-1"), passwords)
        assertTrue("the session's own signature on both", headers.all { it.isNotEmpty() })
        assertTrue("the make proof in both bodies", bodies.all { JSONObject(it).has("bind_proof") })
    }

    @Test
    fun aKeyIsMadeWithoutBindingWhereNoneIsAsked() {
        bound = false
        api.createKey(base, Pin(), "session-1", "anna", "Phone")
        val body = JSONObject(bodies.single())
        assertFalse(body.has("bind_key"))
        assertFalse(body.has("bind_proof"))
    }

    @Test
    fun aServerSaysWhetherItCanBind() {
        assertTrue(api.canBind(base, Pin()))
        assertEquals("healthz asks no bearer: no header", listOf(""), headers)
    }

    @Test
    fun aSigningKeyTheBridgeNoLongerGivesIsBindGoneAndNothingIsSent() {
        keys.delete(alias)
        try {
            api.me(base, Pin(), "session-1")
            fail("no answer expected")
        } catch (e: BindGone) {
            assertNotNull(e)
        }
        assertTrue("nothing went out: $seen", seen.isEmpty())
    }
}
