// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.net.InetAddress
import java.net.InetSocketAddress
import java.security.cert.CertificateException
import java.util.concurrent.atomic.AtomicBoolean

/** The adapter's two requests of the login by fingerprint, and the revoke, against a fake server (docs/app.md, docs/api-v1.md). */
class ServerApiTest {
    private val noSystemTrust = Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") }
    private val api = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, keyOver = { true })

    private lateinit var server: HttpServer
    private lateinit var base: String
    private val seen = mutableListOf<String>() // "<method> <path> <bearer> <body>"
    private var keyRevoked = false
    private var selfRoute = 200 // what DELETE /api/v1/me/token answers: 200 where it is there, 404 or 405 at an older server
    private val proofs = mutableListOf<String>() // the password's proof each request carried, "" for none

    private fun answer(ex: HttpExchange, code: Int, body: String) {
        val b = body.toByteArray()
        ex.responseHeaders.add("Content-Type", "application/json")
        ex.sendResponseHeaders(code, b.size.toLong())
        ex.responseBody.use { it.write(b) }
    }

    @Before
    fun start() {
        server = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        server.createContext("/massimo/api/v1/") { ex ->
            val bearer = ex.requestHeaders.getFirst("Authorization").orEmpty().removePrefix("Bearer ")
            val body = ex.requestBody.readBytes().toString(Charsets.UTF_8)
            val path = ex.requestURI.rawPath.removePrefix("/massimo")
            seen.add("${ex.requestMethod} $path $bearer $body".trim())
            val proof = ex.requestHeaders.getFirst(ServerApi.PROOF_HEADER).orEmpty()
            proofs.add(proof)
            assertEquals("Massimo/test (Android 17; SM-X)", ex.requestHeaders.getFirst("User-Agent"))
            val tokens = ex.requestMethod == "POST" && path == "/api/v1/users/anna%20maria/tokens"
            when {
                // session-3's: no password entered on it lately, so a key needs the password's proof (AP KeyLife v1.3, D30-A)
                tokens && bearer == "session-3" && proof == "proof-1" ->
                    answer(ex, 201, """{"token":"key-secret","id":43,"kind":"api","label":"x"}""")
                tokens && bearer == "session-3" && proof.isEmpty() ->
                    answer(ex, 403, """{"error":"this needs a fresh sign-in of user anna maria","code":"password_needed","params":{"user":"anna maria","way":"password"}}""")
                tokens && bearer == "session-3" ->
                    answer(ex, 403, """{"error":"the password's proof does not stand","code":"password_proof_wrong"}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/start" && bearer.isEmpty() && JSONObject(body).optString("purpose") == "proof" ->
                    answer(ex, 200, """{"login":"login-1","ke2":"ke2-x","ksf":"m=19456,t=2,p=1","v1":false,"expires_at":"2026-12-10T12:01:00Z"}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/finish" && bearer.isEmpty() &&
                    JSONObject(body).let { it.optString("login") == "login-1" && it.optString("ke3") == "ke3-x" } ->
                    answer(ex, 200, """{"proof":"proof-1","expires_at":"2026-12-10T12:05:00Z"}""")
                // a user with a second factor: the pending step in place of the proof, then its code (AP AppPages v1.1, Block 5)
                ex.requestMethod == "POST" && path == "/api/v1/login/finish" && bearer.isEmpty() && JSONObject(body).optString("ke3") == "ke3-second" ->
                    answer(ex, 200, """{"second":"totp","pending":"pending-1","expires_at":"2026-12-10T12:05:00Z","recovery_left":2}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/second" && bearer.isEmpty() && JSONObject(body).optString("pending") == "pending-1" ->
                    when (JSONObject(body).optString("code")) {
                        "123456" -> answer(ex, 200, """{"proof":"proof-1","expires_at":"2026-12-10T12:05:00Z"}""")
                        "again" -> answer(ex, 200, """{"second":"totp","pending":"pending-2","expires_at":"2026-12-10T12:05:00Z","recovery_left":1}""")
                        else -> answer(ex, 401, """{"error":"wrong code","code":"2fa_wrong","params":{"tries":2}}""")
                    }
                ex.requestMethod == "POST" && path == "/api/v1/login/second" ->
                    answer(ex, 401, """{"error":"the step is spent","code":"2fa_not_started"}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/finish" ->
                    answer(ex, 401, """{"error":"wrong name or password","code":"login_wrong"}""")
                // the one-time code's way (D15-B): the held session's user has a factor, and the code gives a proof and the next code
                ex.requestMethod == "GET" && path == "/api/v1/me" && bearer == "session-factor" ->
                    answer(ex, 200, """{"mode":"users","user":{"name":"anna maria","role":"operator","second_factor":true},"capabilities":["read","backup"]}""")
                ex.requestMethod == "POST" && path == "/api/v1/me/second-factor" && bearer == "session-factor" ->
                    JSONObject(body).let {
                        if (it.optString("code") == "limit-code") {
                            // the server at its limit of proofs: the code is spent, the next one comes, no proof
                            answer(ex, 200, """{"ok":true,"setup_code":"next-code","setup_code_expires_at":"2027-01-10T12:00:00Z"}""")
                        } else if (it.optString("code") == "once-code" && it.optBoolean("proof") && it.optString("factor_code") == "654321") {
                            answer(ex, 200, """{"ok":true,"proof":"proof-1","expires_at":"2026-12-10T12:05:00Z","setup_code":"next-code","setup_code_expires_at":"2027-01-10T12:00:00Z"}""")
                        } else {
                            answer(ex, 403, """{"error":"wrong code","code":"2fa_setup_code_wrong"}""")
                        }
                    }
                // the link: its addresses, a public one among them, and one that is no string (D57-B); a server before it has no route
                ex.requestMethod == "GET" && path == "/api/v1/app-link" && bearer == "session-1" ->
                    answer(ex, 200, """{"link":"https://massimo.metaworx.ch/a#n=x","qr":"data:image/png;base64,AAAA","addresses":["https://box.example.invalid/",7,"https://192.168.1.10:8099/"],"lan":["https://massimo.fritz.example.invalid:8099/",7],"proxy_lan":["https://proxy.example.invalid/"]}""")
                ex.requestMethod == "GET" && path == "/api/v1/app-link" && bearer == "session-none" ->
                    answer(ex, 200, """{"link":"","qr":"","addresses":[],"lan":[],"proxy_lan":[]}""")
                ex.requestMethod == "GET" && path == "/api/v1/app-link" && bearer == "session-old" -> answer(ex, 404, """{"error":"not found"}""")
                ex.requestMethod == "GET" && path == "/api/v1/me" && bearer == "session-1" ->
                    answer(ex, 200, """{"mode":"users","user":{"name":"anna maria","role":"operator"}}""")
                ex.requestMethod == "POST" && path == "/api/v1/users/anna%20maria/tokens" && bearer == "session-1" ->
                    answer(ex, 201, """{"token":"key-secret","id":42,"kind":"api","label":"x"}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/key" && bearer == "key-secret" && !keyRevoked ->
                    answer(ex, 200, """{"token":"session-2","expires_at":"2026-12-18T12:00:00Z"}""")
                ex.requestMethod == "DELETE" && path == "/api/v1/users/anna%20maria/tokens/42" && bearer == "key-secret" && !keyRevoked -> {
                    keyRevoked = true
                    answer(ex, 200, """{"ok":true,"id":42}""")
                }
                ex.requestMethod == "DELETE" && path == "/api/v1/me/token" && selfRoute != 200 -> answer(ex, selfRoute, "")
                ex.requestMethod == "DELETE" && path == "/api/v1/me/token" && bearer == "key-secret" && !keyRevoked -> {
                    keyRevoked = true
                    answer(ex, 200, """{"ok":true,"id":42}""")
                }
                ex.requestMethod == "DELETE" && keyRevoked -> answer(ex, 401, """{"error":"missing or wrong token"}""")
                ex.requestMethod == "POST" && path == "/api/v1/login/key" -> answer(ex, 401, """{"error":"missing or wrong token"}""")
                else -> answer(ex, 403, """{"error":"capability \"users\" required"}""")
            }
        }
        server.start()
        base = "http://127.0.0.1:${server.address.port}/massimo/"
    }

    @After
    fun stop() = server.stop(0)

    @Test
    fun keepThenLogInThenRevoke() {
        val user = api.me(base, Pin(), "session-1")
        assertEquals("anna maria", user)
        val key = api.createKey(base, Pin(), "session-1", user, "SM-X, login by fingerprint")
        assertEquals(ServerApi.Key("key-secret", 42), key)
        assertFalse("a key is never printed", key.toString().contains("key-secret"))
        assertTrue(seen.last().endsWith(JSONObject().put("label", "SM-X, login by fingerprint").toString()))
        assertEquals("session-2", api.loginKey(base, Pin(), key.token))
        api.revoke(base, Pin(), key.token, user, key.id)
        try {
            api.loginKey(base, Pin(), key.token)
            fail("a revoked key made a session")
        } catch (e: ServerApi.Refused) {
            assertEquals("missing or wrong token", e.message)
        }
    }

    @Test
    fun theKeyRevokesItselfAtAnyServer() {
        // DELETE /api/v1/me/token, the key as its own bearer (D80-B)
        api.revokeSelf(base, Pin(), "key-secret", "anna maria", 42)
        assertEquals("DELETE /api/v1/me/token key-secret", seen.single())
        assertKeyRevoked()
        // at a server older than the route, which answers 404 or 405: by the user's name and the key's id
        for (older in listOf(404, 405)) {
            seen.clear()
            keyRevoked = false
            selfRoute = older
            api.revokeSelf(base, Pin(), "key-secret", "anna maria", 42)
            assertEquals(listOf("DELETE /api/v1/me/token key-secret", "DELETE /api/v1/users/anna%20maria/tokens/42 key-secret"), seen)
            assertKeyRevoked()
        }
        // a key the server takes no more is Refused, either way
        for (route in listOf(200, 404)) {
            selfRoute = route
            try {
                api.revokeSelf(base, Pin(), "key-secret", "anna maria", 42)
                fail("a revoked key revoked again")
            } catch (e: ServerApi.Refused) {
                assertEquals("missing or wrong token", e.message)
            }
        }
        // another refusal fails with the server's words, and is not taken for an older server
        selfRoute = 403
        try {
            api.revokeSelf(base, Pin(), "key-secret", "anna maria", 42)
            fail("revoked")
        } catch (e: ServerApi.Failed) {
            assertEquals(403, e.status)
        }
    }

    private fun assertKeyRevoked() {
        try {
            api.loginKey(base, Pin(), "key-secret")
            fail("a revoked key made a session")
        } catch (e: ServerApi.Refused) {
            assertEquals("missing or wrong token", e.message)
        }
    }

    @Test
    fun theKeysRequestCarriesTheProof() {
        // without the proof: Failed, with the refusal's code and params, which the bridge hands to the page (D162-A)
        try {
            api.createKey(base, Pin(), "session-3", "anna maria", "x")
            fail("created without the password")
        } catch (e: ServerApi.Failed) {
            assertEquals(403, e.status)
            assertEquals(ServerApi.PASSWORD_NEEDED, e.code)
            assertEquals("anna maria", e.params?.optString("user"))
            assertEquals("password", e.params?.optString("way"))
        }
        assertEquals("no proof sent where none is given", "", proofs.last())
        // the proof made by OPAQUE through the adapter: no bearer, the purpose proof
        val started = api.proofStart(base, Pin(), "anna maria", "ke1-x")
        assertEquals(ServerApi.ProofStarted("login-1", "ke2-x", "m=19456,t=2,p=1", false), started)
        val start = JSONObject(seen.last().removePrefix("POST /api/v1/login/start").trim())
        assertEquals(listOf("anna maria", "ke1-x", "proof"), listOf(start.optString("user"), start.optString("ke1"), start.optString("purpose")))
        val proved = api.proofFinish(base, Pin(), started.login, "ke3-x")
        assertEquals(ServerApi.Proved.Proof("proof-1"), proved)
        assertFalse("a proof is never printed", proved.toString().contains("proof-1"))
        val proof = (proved as ServerApi.Proved.Proof).proof
        // with it: the key's request carries it as X-Massimo-Password-Proof
        val key = api.createKey(base, Pin(), "session-3", "anna maria", "x", proof = proof)
        assertEquals(ServerApi.Key("key-secret", 43), key)
        assertEquals("proof-1", proofs.last())
        assertTrue(seen.last().startsWith("POST /api/v1/users/anna%20maria/tokens session-3 "))
        // a proof that does not stand fails with its code, no params
        try {
            api.createKey(base, Pin(), "session-3", "anna maria", "x", proof = "proof-2")
            fail("created with a wrong proof")
        } catch (e: ServerApi.Failed) {
            assertEquals("password_proof_wrong", e.code)
            assertEquals(null, e.params)
        }
        // a wrong password: Refused, with the code login_wrong
        try {
            api.proofFinish(base, Pin(), started.login, "A".repeat(86))
            fail("proved")
        } catch (e: ServerApi.Refused) {
            assertEquals("login_wrong", e.code)
        }
        // no other request carries a proof
        assertEquals(listOf("proof-1", "proof-2"), proofs.filter { it.isNotEmpty() })
    }

    @Test
    fun aStepCarriesTheServersClockLessThePhonesAsTheAppNotedIt() {
        // AP AppPages, Block 13 (D25-A): the step's `skew` is the offset the app noted for the server (Proofs.offsetMs), 0 where none is known
        val noted = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, proofs = object : Proofs {
            override fun header(server: String, base: String): String? = null

            override fun make(alias: String, base: String): String = throw UnsupportedOperationException()

            override fun note(base: String, dateMs: Long) = Unit

            override fun offsetMs(base: String): Long = if (base == this@ServerApiTest.base) -90_000L else 0L
        })
        val step = noted.proofFinish(base, Pin(), "login-1", "ke3-second") as ServerApi.Proved.Step
        assertEquals(-90_000L, step.step.getLong("skew"))
        val further = noted.proofSecond(base, Pin(), "pending-1", "again") as ServerApi.Proved.Step
        assertEquals(-90_000L, further.step.getLong("skew"))
        // the app's api without noted offsets says 0
        assertEquals(0L, (api.proofFinish(base, Pin(), "login-1", "ke3-second") as ServerApi.Proved.Step).step.getLong("skew"))
    }

    @Test
    fun aUserWithASecondFactorGetsAStepAndAnswersItWithTheCode() {
        // the end of the proof hands the pending step on, its four fields (AP AppPages v1.1, Block 5)
        val step = api.proofFinish(base, Pin(), "login-1", "ke3-second") as ServerApi.Proved.Step
        assertEquals(listOf("totp", "pending-1", "2026-12-10T12:05:00Z", 2), listOf("second", "pending", "expires_at", "recovery_left").map { step.step.get(it) })
        // a wrong code is Refused with its tries left, and takes no step
        try {
            api.proofSecond(base, Pin(), "pending-1", "000000")
            fail("a wrong code proved")
        } catch (e: ServerApi.Refused) {
            assertEquals("2fa_wrong", e.code)
            assertEquals(2, e.params?.optInt("tries"))
        }
        // the answer to a code may be a further step, else the proof
        val further = api.proofSecond(base, Pin(), "pending-1", "again") as ServerApi.Proved.Step
        assertEquals("pending-2", further.step.getString("pending"))
        assertEquals(ServerApi.Proved.Proof("proof-1"), api.proofSecond(base, Pin(), "pending-1", "123456"))
        // no bearer, no password: the step's id and the code alone
        val second = seen.last()
        assertTrue(second, second.startsWith("POST /api/v1/login/second  "))
        assertEquals(setOf("pending", "code"), JSONObject(second.substringAfter("/login/second").trim()).keys().asSequence().toSet())
        assertEquals("no proof header on the step's request", "", proofs.last())
        // a step the server has spent
        try {
            api.proofSecond(base, Pin(), "pending-x", "123456")
            fail("a spent step proved")
        } catch (e: ServerApi.Refused) {
            assertEquals("2fa_not_started", e.code)
            assertEquals(null, e.params)
        }
    }

    @Test
    fun theOneTimeCodesWayAsksTheFactorAndGivesTheCodeWithTheSession() {
        // D15-B: the flag comes from GET /api/v1/me with the held session, the code's call has it as its bearer
        assertTrue(api.whoami(base, Pin(), "session-factor").secondFactor)
        assertFalse(api.whoami(base, Pin(), "session-1").secondFactor)
        // AP AppPages v1.4, Block 20: what the session may do, and none where the answer has none
        assertEquals(listOf("read", "backup"), api.whoami(base, Pin(), "session-factor").capabilities)
        assertEquals(emptyList<String>(), api.whoami(base, Pin(), "session-1").capabilities)
        val got = api.oneTimeCode(base, Pin(), "session-factor", "once-code", "654321")
        assertEquals(ServerApi.OneTimeCode("proof-1", "next-code", "2027-01-10T12:00:00Z"), got)
        assertFalse("a code is never printed", got.toString().contains("next-code") || got.toString().contains("proof-1"))
        val sent = JSONObject(seen.last().substringAfter("POST /api/v1/me/second-factor session-factor").trim())
        assertEquals(listOf("once-code", true, "654321"), listOf(sent.get("code"), sent.get("proof"), sent.get("factor_code")))
        // without a factor's code the field is left out
        try {
            api.oneTimeCode(base, Pin(), "session-factor", "once-code", "")
            fail("proved without the factor's code")
        } catch (e: ServerApi.Failed) {
            assertEquals("2fa_setup_code_wrong", e.code)
        }
        assertFalse(JSONObject(seen.last().substringAfter("POST /api/v1/me/second-factor session-factor").trim()).has("factor_code"))
    }

    @Test
    fun theNextCodeIsKeptWhereTheServerGivesNoProof() {
        // at its limit of proofs the server spends the code and gives the next one alone, shown once: not thrown away
        val got = api.oneTimeCode(base, Pin(), "session-factor", "limit-code", "")
        assertEquals(ServerApi.OneTimeCode("", "next-code", "2027-01-10T12:00:00Z"), got)
    }

    @Test
    fun anotherAnswerFailsWithTheServersWords() {
        try {
            api.createKey(base, Pin(), "session-1", "bob", "x")
            fail("created")
        } catch (e: ServerApi.Failed) {
            assertEquals(403, e.status)
            assertEquals("capability \"users\" required", e.message)
        }
    }

    @Test
    fun onlyAServersAddress() {
        for (bad in listOf("http://127.0.0.1:1/massimo", "https://appassets.androidplatform.net/", "")) {
            try {
                api.loginKey(bad, Pin(), "key")
                fail("asked $bad")
            } catch (e: java.io.IOException) {
                // not the address of a server
            }
        }
        assertEquals("anna%20maria", ServerApi.segment("anna maria"))
        assertEquals("a%2Fb", ServerApi.segment("a/b"))
    }

    @Test
    fun aRevokeCodeGoesWithoutATokenAndItsAnswerIsRead() {
        // D112-A: 204 taken, 400 malformed, a broken connection, 429 and 5xx later, any other a server that takes no codes
        val codes = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        val heard = mutableListOf<String>()
        codes.createContext("/c/") { ex ->
            val status = ex.requestURI.rawPath.removePrefix("/c/").substringBefore('/').toInt()
            synchronized(heard) { heard.add("${ex.requestMethod} ${ex.requestURI.rawPath} ${ex.requestHeaders.getFirst("Authorization")} ${ex.requestBody.readBytes().toString(Charsets.UTF_8)}") }
            if (status in 300..399) ex.responseHeaders.add("Location", "https://elsewhere.example.net/")
            val body = if (status == 200) "<html>a proxy's page</html>".toByteArray() else ByteArray(0)
            ex.sendResponseHeaders(status, if (status == 204) -1 else body.size.toLong())
            if (body.isNotEmpty()) ex.responseBody.use { it.write(body) } else ex.close()
        }
        codes.start()
        try {
            val at = { status: Int -> "http://127.0.0.1:${codes.address.port}/c/$status/" }
            val code = RevokeCode.of("x")
            assertEquals(ServerApi.Taken.TAKEN, api.revokeCode(at(204), Pin(), code))
            assertEquals("POST /c/204/api/v1/tokens/revoke null {\"code\":\"$code\"}", heard.single())
            assertEquals(ServerApi.Taken.MALFORMED, api.revokeCode(at(400), Pin(), code))
            for (later in listOf(429, 500, 502, 503)) assertEquals("$later", ServerApi.Taken.LATER, api.revokeCode(at(later), Pin(), code))
            for (none in listOf(404, 401, 403, 405, 409, 302, 200)) assertEquals("$none", ServerApi.Taken.NONE, api.revokeCode(at(none), Pin(), code))
        } finally {
            codes.stop(0)
        }
        assertEquals("a broken connection", ServerApi.Taken.LATER, api.revokeCode("http://127.0.0.1:9/", Pin(), RevokeCode.of("x")))
    }

    @Test
    fun theKeyGoesOverHttpsAlone() {
        // AP ServerTrust, D26-A, D27-A: the key is the bearer of two requests, and the third makes one; at an http:// address,
        // a private one (the fake's, loopback) as well as a public one, nothing is sent, whoever asked, the user's tap or the page
        val strict = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust)
        for (url in listOf(base, "http://192.168.1.20:8099/", "http://203.0.113.5:8099/", "http://massimo.example.invalid/")) {
            assertThrows(url, ServerApi.KeyOverPlain::class.java) { strict.loginKey(url, Pin(), "key-secret") }
            assertThrows(url, ServerApi.KeyOverPlain::class.java) { strict.revokeSelf(url, Pin(), "key-secret", "anna maria", 42) }
            assertThrows(url, ServerApi.KeyOverPlain::class.java) { strict.createKey(url, Pin(), "session-1", "anna maria", "SM-X, login by fingerprint") }
            assertFalse(url, strict.keyAllowed(url))
        }
        assertTrue("nothing reached the server: $seen", seen.isEmpty())
        // an https:// address passes the guard as before: the request is made and fails here, at an address where nothing answers
        for (url in listOf("https://127.0.0.1:9/", "https://[::1]:9/")) {
            assertTrue(url, strict.keyAllowed(url))
            val e = assertThrows(url, java.io.IOException::class.java) { strict.loginKey(url, Pin(), "key-secret") }
            assertFalse("$url: asked, not refused: $e", e is ServerApi.KeyOverPlain)
            val r = assertThrows(url, java.io.IOException::class.java) { strict.revokeSelf(url, Pin(), "key-secret", "anna maria", 42) }
            assertFalse("$url: asked, not refused: $r", r is ServerApi.KeyOverPlain)
            val k = assertThrows(url, java.io.IOException::class.java) { strict.createKey(url, Pin(), "session-1", "anna maria", "x") }
            assertFalse("$url: asked, not refused: $k", k is ServerApi.KeyOverPlain)
        }
        // a session is no key: the checks and the logout go over http as before
        assertEquals("anna maria", strict.me(base, Pin(), "session-1"))
    }

    @Test
    fun nothingIsSentOnceTheListsExitStopped() {
        // AP MobileApp D134-A: the gate of send, which every request passes; a plain broken connection, never a refusal
        val exited = AtomicBoolean(true)
        val stopped = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, stopped = exited::get, keyOver = { true })
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.me(base, Pin(), "session-1") }
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.tokens(base, Pin(), "session-1", "anna maria") }
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.loginKey(base, Pin(), "key-secret") }
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.logout(base, Pin(), "session-1") }
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.revokeSelf(base, Pin(), "key-secret", "anna maria", 42) }
        assertEquals("the code stays", ServerApi.Taken.LATER, stopped.revokeCode(base, Pin(), "ab".repeat(32)))
        assertTrue("no connection reached the server: $seen", seen.isEmpty())
        exited.set(false)
        assertEquals("not stopped: asked as before", "anna maria", stopped.me(base, Pin(), "session-1"))
    }

    @Test
    fun theLinkTellsItsAddresses() {
        // D57-B: appLink keeps the strings among the link's addresses, in the server's order, beside the link and its code
        val o = api.appLink(base, Pin(), "session-1")
        assertEquals("https://massimo.metaworx.ch/a#n=x", o.getString("link"))
        assertEquals(listOf("https://box.example.invalid/", "https://192.168.1.10:8099/"), ServerApi.addressesOf(o))
        assertEquals(2, o.getJSONArray("addresses").length())
        // the box's places at home are passed on, the strings among them: the offer leaves them out
        assertEquals(listOf("https://massimo.fritz.example.invalid:8099/"), ServerApi.stringsAt(o, "lan"))
        assertEquals(listOf("https://proxy.example.invalid/"), ServerApi.stringsAt(o, "proxy_lan"))
        assertEquals("GET /api/v1/app-link session-1", seen.last())
        // a server with no address to give: an empty list, never null; one before the link: only `unsupported`
        val none = api.appLink(base, Pin(), "session-none")
        assertEquals(emptyList<String>(), ServerApi.addressesOf(none))
        assertEquals(emptyList<String>(), ServerApi.stringsAt(none, "lan") + ServerApi.stringsAt(none, "proxy_lan"))
        val old = api.appLink(base, Pin(), "session-old")
        assertTrue(old.getBoolean("unsupported"))
        assertEquals(emptyList<String>(), ServerApi.addressesOf(old))
    }

    @Test
    fun addressesOfReadsStringsOnlyAndAFewOfThem() {
        assertEquals(emptyList<String>(), ServerApi.addressesOf(JSONObject("""{"addresses":"https://box.example.invalid/"}""")))
        assertEquals(emptyList<String>(), ServerApi.addressesOf(JSONObject("""{"link":"x"}""")))
        val many = (1..30).joinToString(",", "[", "]") { "\"https://h$it.example.invalid/\"" }
        assertEquals(12, ServerApi.addressesOf(JSONObject("""{"addresses":$many}""")).size)
    }

    // The phone's own server is plain HTTP at a port another app of the phone may take while that server is off (AP
    // MobileApp v2.0, Block 7): nothing goes to its address then, no session, no key, no code, and no held session is
    // handed to a page of it; once the add-on says that it runs, it all goes.
    @Test
    fun nothingGoesToThePhonesServerWhileItIsOff() {
        var runs = false
        val phone = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, keyOver = { true }, phoneServes = { runs }, phoneAt = { true })
        assertThrows(ServerApi.PhoneOff::class.java) { phone.me(base, Pin(), "session-1") }
        assertThrows(ServerApi.PhoneOff::class.java) { phone.loginKey(base, Pin(), "key-secret") }
        assertThrows(ServerApi.PhoneOff::class.java) { phone.logout(base, Pin(), "session-1") }
        assertThrows(ServerApi.PhoneOff::class.java) { phone.proofStart(base, Pin(), "anna maria", "ke1-x") }
        assertThrows(ServerApi.PhoneOff::class.java) { phone.revokeSelf(base, Pin(), "key-secret", "anna maria", 42) }
        assertEquals("a code is kept for later", ServerApi.Taken.LATER, phone.revokeCode(base, Pin(), "code-x"))
        var why: Exception? = null
        assertFalse(phone.proves(base, Pin(), unreached = { why = it }))
        assertTrue("$why", why is ServerApi.PhoneOff)
        assertEquals("the server was sent something while it was off", emptyList<String>(), seen)

        runs = true
        assertTrue(phone.proves(base, Pin()))
        assertEquals("anna maria", phone.me(base, Pin(), "session-1"))
        assertEquals(listOf("GET /api/v1/me session-1"), seen)
    }

    // An API client that is given no word of the add-on takes the phone's own address for off.
    @Test
    fun thePhonesAddressIsOffUntilTheAddonSaysThatItRuns() {
        val unwired = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust)
        assertThrows(ServerApi.PhoneOff::class.java) { unwired.me("http://127.0.0.1:8099/", Pin(), "session-1") }
    }
}
