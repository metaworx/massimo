// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.security.cert.CertificateException
import java.util.concurrent.atomic.AtomicBoolean

/**
 * The sessions the app holds (docs/app.md, contract version 3) against a
 * fake server: checked with GET /api/v1/me and forgotten on a 401, signed
 * out of one server and of all, and Turn off's revoke, with the session and
 * with the key, a failure logged without any secret.
 */
class SessionsTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val noSystemTrust = Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") }
    private val api = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, keyOver = { true })

    // a phone whose every request carries a proof, as a bound login's does: the fake answers a session's check with clock_off
    private val signing = object : Proofs {
        override fun header(server: String, base: String): String? = "t=1, d=0, w=0, s=x"

        override fun make(alias: String, base: String): String = throw UnsupportedOperationException()

        override fun note(base: String, dateMs: Long) = Unit
    }
    private val signingApi = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, proofs = signing, keyOver = { true })

    private lateinit var server: HttpServer
    private lateinit var base: String
    private lateinit var closed: String
    private val seen = mutableListOf<String>() // "<method> <path> <bearer>"
    private val logged = mutableListOf<String>()

    // Tokens kept in the clear: the seal is TokenStore's and tested there.
    private val plain = object : Sealer {
        override fun seal(plain: ByteArray, aad: ByteArray): ByteArray = plain.copyOf()

        override fun open(sealed: ByteArray, aad: ByteArray): ByteArray = sealed.copyOf()
    }
    private lateinit var keeper: SessionKeeper
    private lateinit var logins: LoginStore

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
            val path = ex.requestURI.rawPath.removePrefix("/massimo")
            synchronized(seen) { seen.add("${ex.requestMethod} $path $bearer") }
            val m = ex.requestMethod
            when {
                m == "GET" && path == "/api/v1/me" && bearer == "session-anna" -> answer(ex, 200, """{"mode":"users","user":{"name":"anna"},"capabilities":["read","log"]}""")
                m == "GET" && path == "/api/v1/me" && bearer == "session-clock" && ex.requestHeaders.getFirst(KeyProof.HEADER) != null ->
                    answer(ex, 401, """{"error":"off","code":"clock_off","params":{"offset":-90}}""")
                m == "GET" && path == "/api/v1/me" && bearer == "session-bob" -> answer(ex, 200, """{"mode":"users","user":{"name":"bob"}}""")
                m == "GET" && path == "/api/v1/me" && bearer == "api-key" ->
                    answer(ex, 200, """{"mode":"users","user":{"name":"anna"},"token":{"id":45,"kind":"api"}}""")
                m == "POST" && path == "/api/v1/logout" && bearer in setOf("session-anna", "session-bob") -> answer(ex, 200, """{"ok":true}""")
                m == "POST" && path == "/api/v1/logout" && bearer == "api-key" -> answer(ex, 400, """{"error":"the token is an API key, not a session"}""")
                // key-self revokes itself; key-secret meets a server older than the route, whose mux knows none
                m == "DELETE" && path == "/api/v1/me/token" && bearer == "key-self" -> answer(ex, 200, """{"ok":true,"id":42}""")
                m == "DELETE" && path == "/api/v1/me/token" && bearer == "key-secret" -> answer(ex, 404, "404 page not found")
                // a key refused with 403 (its list of addresses, a disabled user): its revoke code is taken at once (D141-A)
                m == "DELETE" && path == "/api/v1/me/token" && bearer.startsWith("key-forbidden") -> answer(ex, 403, """{"error":"address not allowed"}""")
                m == "POST" && path == "/api/v1/tokens/revoke" -> {
                    val body = ex.requestBody.readBytes().decodeToString()
                    if (body.contains(RevokeCode.of("key-forbidden"))) {
                        ex.sendResponseHeaders(204, -1)
                        ex.close()
                    } else {
                        answer(ex, 503, """{"error":"unavailable"}""")
                    }
                }
                m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer == "session-bob" ->
                    answer(ex, 403, """{"error":"capability \"users\" required"}""")
                m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer in setOf("session-anna", "key-secret") ->
                    when (path.substringAfterLast('/')) {
                        "42" -> answer(ex, 200, """{"ok":true,"id":42}""")
                        "43" -> answer(ex, 404, """{"error":"user anna has no token 43"}""")
                        else -> answer(ex, 500, """{"error":"database is locked"}""")
                    }
                // a user limited to an apartment: its session, and the server's 404 for another's key, whatever the name
                m == "GET" && path == "/api/v1/me" && bearer == "session-gil" -> answer(ex, 200, """{"mode":"users","user":{"name":"gil"}}""")
                m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer == "session-gil" -> answer(ex, 404, "404 page not found")
                // a session whose 404 is followed by a check the server fails
                m == "GET" && path == "/api/v1/me" && bearer == "session-mute" -> answer(ex, 500, """{"error":"database is locked"}""")
                m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer == "session-mute" -> answer(ex, 404, "404 page not found")
                else -> answer(ex, 401, """{"error":"missing or wrong token"}""")
            }
        }
        server.start()
        base = "http://127.0.0.1:${server.address.port}/massimo/"
        closed = "http://127.0.0.1:${ServerSocket(0).use { it.localPort }}/"
        keeper = SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain))
        logins = LoginStore(File(tmp.root, "logins.json"))
    }

    @After
    fun stop() = server.stop(0)

    // probe answers as the server at base, node-a; any other address is refused.
    private fun probe(urls: List<String>, pin: Pin?): List<ProbeResult> =
        urls.map { u -> if (u == base) ProbeResult(u, ok = true, node = "node-a") else ProbeResult(u, ok = false, error = "refused") }

    private fun sessions() = Sessions(keeper, logins, api, ::probe, log = Logger { logged.add(it) }, contact = { true })

    private fun home(lan: String = base, remote: String = "", id: String = "s1", node: String = "node-a") =
        Server(id, "Home", node, lan, remote, "", Server.ASK_START, false)

    private fun requests(): List<String> = synchronized(seen) { seen.toList() }

    private fun kept(keyId: Long) = KeptLogin("anna", "node-a", "", byteArrayOf(1), byteArrayOf(2), keyId)

    @Test
    fun aCheckNamesTheUserAndIsRemembered() {
        val st = sessions()
        assertNull("nothing held, nothing asked", st.check(home(), base))
        assertTrue(requests().isEmpty())
        st.put(home(), "session-anna")
        assertNull("not checked yet", st.user(home()))
        assertNull("no capabilities before the check (AP AppPages v1.4, Block 20, D32-A)", st.capabilities(home()))
        assertEquals("anna", st.check(home(), base))
        assertEquals("anna", st.user(home()))
        assertEquals("what the check found, no request of its own", listOf("read", "log"), st.capabilities(home()))
        assertEquals(listOf("GET /api/v1/me session-anna"), requests())
        // an address that does not answer leaves the last check
        assertEquals("anna", st.check(home(lan = closed), closed))
        // an address that is not the server's is not asked
        assertEquals("anna", st.check(home(), closed))
        assertEquals(1, requests().size)
        // a new session holds no check of the one before
        st.put(home(), "session-bob")
        assertNull(st.user(home()))
        assertNull("nor its capabilities", st.capabilities(home()))
        assertEquals("bob", st.check(home(), base))
        assertEquals("an answer with none: an empty list, not null", emptyList<String>(), st.capabilities(home()))
    }

    // Sessions as the app makes them, with their own say of what a check may contact: https:// addresses alone (AP ServerTrust, Block 1)
    private fun byItself() = Sessions(keeper, logins, api, ::probe, log = Logger { logged.add(it) })

    @Test
    fun aPlainAddressIsNotCheckedByItself() {
        val st = byItself()
        st.put(home(), "session-anna")
        assertEquals("the user's tap's check asks, plain or not", "anna", st.look(home(), base, tapped = true).user)
        assertEquals(1, requests().size)
        // the connect page's check, with nothing of its own to ask: no request, what the last check found
        assertEquals("anna", st.check(home(), base))
        assertEquals("anna", st.look(home(), base).user)
        assertEquals("a plain address: no token goes out by itself", 1, requests().size)
        // a session not checked yet says nothing, and asks nothing
        st.put(home(), "session-bob")
        assertNull(st.check(home(), base))
        assertEquals(1, requests().size)
        assertTrue("nothing logged either: $logged", logged.isEmpty())
        // a session held for a server with none: nothing
        assertNull(byItself().check(home(id = "s2"), base))
        assertEquals(1, requests().size)
    }

    @Test
    fun aTlsAddressIsCheckedByItself() {
        // the address of no server: its connection is refused, which a check logs as a check that was made and failed
        val tls = closed.replace("http://", "https://")
        val st = byItself()
        val s = home(lan = tls)
        st.put(s, "session-anna")
        assertNull("nothing checked before", st.check(s, tls))
        assertTrue("the check was made, and failed: $logged", logged.any { it.contains("was not checked") })
        // the same address over plain HTTP asks nothing and logs nothing
        logged.clear()
        val plainAt = home(lan = closed, id = "s3")
        st.put(plainAt, "session-anna")
        assertNull(st.check(plainAt, closed))
        assertTrue(logged.isEmpty())
    }

    @Test
    fun aClockTheServerFindsOffKeepsTheSessionAndRecordsTheOffset() {
        // D161-C: the retry did not mend it, and the session is not at fault: not forgotten, the offset kept for the connect page
        val st = Sessions(keeper, logins, signingApi, ::probe, log = Logger { logged.add(it) }, contact = { true })
        st.put(home(), "session-clock")
        assertNull("the user is not known yet", st.check(home(), base))
        assertEquals("the session stays", "session-clock", keeper.get("s1", false))
        assertEquals("the offset, with its sign", -90L, st.clockOff(home()))
        assertEquals("sent twice, the retry", 2, requests().size)
    }

    @Test
    fun whereASessionIsHeld() {
        // what a tap's Opening reads (AP MobileApp, F40): none, sealed without a kept login, in memory with one asked at each start
        val st = sessions()
        assertEquals(Held.NONE, st.where(home()))
        st.put(home(), "session-anna")
        assertEquals(Held.SEALED, st.where(home()))
        logins.put("s1", kept(42))
        keeper.move("s1", true)
        assertEquals(Held.MEMORY, st.where(home()))
        st.put(home(), null)
        assertEquals(Held.NONE, st.where(home()))
    }

    @Test
    fun aSessionTheServerRefusesIsForgotten() {
        val st = sessions()
        st.put(home(), "session-dead")
        assertNull(st.check(home(), base))
        assertNull("forgotten", keeper.get("s1", false))
        assertFalse("and gone from the sealed store", File(tmp.root, "tokens.json").readText().contains("s1"))
        assertNull(st.check(home(), base))
        assertEquals("the next check sends nothing that counts against the address", 1, requests().size)
    }

    @Test
    fun signOutEndsTheSessionAndForgetsIt() {
        val st = sessions()
        st.put(home(), "session-anna")
        st.check(home(), base)
        assertTrue(st.signOut(home(), base))
        assertEquals("POST /api/v1/logout session-anna", requests().last())
        assertNull(st.held(home()))
        assertNull(st.user(home()))
        assertFalse("none held: nothing to end", st.signOut(home(), base))
        assertEquals(2, requests().size)

        // without an address that answers: forgotten on the phone alone
        st.put(home(), "session-anna")
        assertFalse(st.signOut(home(), ""))
        assertNull(st.held(home()))
        assertEquals(2, requests().size)

        // an API key is no session: forgotten, not ended, said in the log
        st.put(home(), "api-key")
        assertFalse(st.signOut(home(), base))
        assertNull(st.held(home()))
        assertTrue(logged.single(), logged.single().contains("status 400"))
        assertFalse(logged.single().contains("api-key"))
    }

    @Test
    fun aTokenPutEndsTheSessionItReplaces() {
        // a session the page's new sign-in replaces ends at the address the page was opened at, once (D68-A)
        val st = sessions()
        st.put(home(), "session-anna")
        val ending = st.put(home(), "session-bob", base)
        assertEquals("the new one held at once", "session-bob", st.held(home()))
        assertTrue("the end is the caller's, before its check", requests().isEmpty())
        ending!!.end()
        assertEquals(listOf("POST /api/v1/logout session-anna"), requests())
        assertEquals("session-bob", st.held(home()))
        for (none in listOf(st.put(home(), "session-bob", base), st.put(home(), null, base), st.put(home(), "session-anna"), st.put(home(), "session-bob"))) {
            assertNull("the same token, a forgetting and a put without the address end nothing", none)
        }
        assertEquals(1, requests().size)
        assertTrue(logged.isEmpty())
    }

    @Test
    fun twoPutsAtOnceEachEndTheirOwn() {
        // each put reads the session it replaces and keeps its own in one step: none is ended twice, none lost
        val st = sessions()
        st.put(home(), "t0")
        val endings = java.util.concurrent.ConcurrentLinkedQueue<Sessions.Ending>()
        val start = java.util.concurrent.CountDownLatch(1)
        val threads = (1..4).map { n ->
            Thread {
                start.await()
                for (i in 1..50) st.put(home(), "t$n-$i", base)?.let(endings::add)
            }
        }
        threads.forEach { it.start() }
        start.countDown()
        threads.forEach { it.join() }
        endings.forEach { it.end() }
        val all = listOf("t0") + (1..4).flatMap { n -> (1..50).map { "t$n-$it" } }
        val ended = requests().map { it.substringAfterLast(' ') }
        assertEquals("every token replaced ended once", (all - st.held(home())!!).sorted(), ended.sorted())
    }

    @Test
    fun aKeyReplacedIsNotEndedAndItsRefusalLogsNothing() {
        // a key the page held: the server refuses a logout of it with 400, which is no failure
        val st = sessions()
        st.put(home(), "api-key")
        st.put(home(), "session-anna", base)!!.end()
        assertEquals(listOf("POST /api/v1/logout api-key"), requests())
        assertTrue(logged.toString(), logged.isEmpty())
        // a key checked as one is not even asked
        st.put(home(), "api-key")
        st.check(home(), base)
        assertNull("a key checked as one is no session to end", st.put(home(), "session-anna", base))
        assertEquals(listOf("POST /api/v1/logout api-key", "GET /api/v1/me api-key"), requests())
        assertTrue(logged.isEmpty())
    }

    @Test
    fun signOutOfAllEndsEverySessionWhereItAnswers() {
        val st = sessions()
        val a = home()
        val b = home(lan = closed, id = "s2", node = "node-b")
        val c = home(id = "s3")
        st.put(a, "session-anna")
        st.put(b, "session-bob")
        assertEquals(1, st.signOutAll(listOf(a, b, c)))
        assertEquals(listOf("POST /api/v1/logout session-anna"), requests())
        assertNull(st.held(a))
        assertNull("one that does not answer is forgotten all the same", st.held(b))
        assertTrue(logged.single(), logged.single().contains("s2"))
        assertFalse(logged.single().contains("session-bob"))
        assertEquals(0, st.signOutAll(listOf(a, b, c)))
    }

    @Test
    fun turnOffRevokesTheKeyWithTheSessionThenSignsOut() {
        val st = sessions()
        logins.put("s1", kept(42))
        st.put(home(), "session-anna")
        assertTrue("kept at each start: in memory", keeper.inMemory("s1"))
        assertEquals(Sessions.Revoke.REVOKED, st.revokeWithSession(home(), base, kept(42)))
        assertEquals(listOf("DELETE /api/v1/users/anna/tokens/42 session-anna", "POST /api/v1/logout session-anna"), requests())
        assertNull("signed out", st.held(home()))

        // the key gone already counts as revoked
        st.put(home(), "session-anna")
        assertEquals(Sessions.Revoke.REVOKED, st.revokeWithSession(home(), base, kept(43)))
        assertTrue(logged.isEmpty())
    }

    @Test
    fun turnOffFallsBackToTheKeyWhereTheSessionCannot() {
        val st = sessions()
        logins.put("s1", kept(42))
        assertEquals("no session held", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        st.put(home(), "session-anna")
        assertEquals("a login kept before its id was", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(0)))
        assertEquals("an address that is not the server's", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), closed, kept(42)))
        assertTrue(requests().isEmpty())

        st.put(home(), "session-bob")
        assertEquals("another user's session", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        st.put(home(), "session-dead")
        assertEquals("a dead session", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        assertNull("forgotten", st.held(home()))
        assertTrue(logged.isEmpty())
    }

    @Test
    fun turnOffTakesNoRevokedFromAnotherUsersSession() {
        // the server answers that session 404, which would read as revoked already, anna's key live
        val st = sessions()
        logins.put("s1", kept(42))
        st.put(home(), "session-gil")
        assertEquals("not yet checked", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        st.check(home(), base)
        assertEquals("checked", Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        assertEquals("asked whose it is on the 404, and not asked with once known",
            listOf("DELETE /api/v1/users/anna/tokens/42 session-gil", "GET /api/v1/me session-gil", "GET /api/v1/me session-gil"), requests())
        assertEquals("the session stays", "session-gil", st.held(home()))
    }

    @Test
    fun turnOffTakesNoRevokedWhereTheSessionsUserIsNotSaid() {
        val st = sessions()
        logins.put("s1", kept(42))
        st.put(home(), "session-mute")
        assertEquals(Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42)))
        assertEquals(listOf("DELETE /api/v1/users/anna/tokens/42 session-mute", "GET /api/v1/me session-mute"), requests())
    }

    @Test
    fun aRecordOfASessionBeforeNamesNobody() {
        // anna's sealed session no longer opened, so only its record as held is left when gil signs in
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val left = KeysLeft(servers, logins, api, logged::add, Checks().leaving)
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", base))
        val st = Sessions(keeper, logins, api, ::probe, left, logged::add, contact = { true })
        logins.put(s.id, kept(42))
        servers.hold(s.id, HeldSession("anna", 5))
        st.put(s, "session-gil")
        assertNull("the record of the one before goes with the put", servers.get(s.id)!!.held)
        // and one left there all the same does not settle a 404
        servers.hold(s.id, HeldSession("anna", 5))
        assertEquals(Sessions.Revoke.BY_KEY, st.revokeWithSession(s, base, kept(42)))
        assertEquals(listOf("DELETE /api/v1/users/anna/tokens/42 session-gil", "GET /api/v1/me session-gil"), requests())
    }

    @Test
    fun turnOffTakesTheUsersNameAsTheServerDoes() {
        val st = sessions()
        st.put(home(), "session-anna")
        st.check(home(), base)
        // the fake knows no path under "Anna": its 401 shows that the session was asked with
        assertEquals(Sessions.Revoke.BY_KEY, st.revokeWithSession(home(), base, kept(42).copy(user = " Anna")))
        assertTrue(requests().toString(), requests().any { it.startsWith("DELETE /api/v1/users/%20Anna/tokens/42 ") })
    }

    @Test
    fun aFailedRevokeIsLoggedWithoutASecret() {
        val st = sessions()
        logins.put("s1", kept(44))
        st.put(home(), "session-anna")
        assertEquals(Sessions.Revoke.FAILED, st.revokeWithSession(home(), base, kept(44)))
        val line = logged.single()
        assertTrue(line, line.contains("s1") && line.contains("status 500") && line.contains("database is locked"))
        assertFalse(line, line.contains("session-anna"))

        assertEquals(Sessions.KeyRevoke.FAILED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-secret", 44)))
        assertFalse(logged.last(), logged.last().contains("key-secret"))
        assertEquals(Sessions.KeyRevoke.FAILED, st.revokeWithKey(home(lan = closed), closed, "anna", LoginSecret("key-secret", 42)))
        assertFalse(logged.last(), logged.last().contains("key-secret"))
        assertEquals(3, logged.size)
    }

    // held runs [test] against the revokes' fake server, with a store of
    // servers and its KeysLeft, a server Home kept there at the fake's
    // address, and its Sessions.
    private fun held(test: (FakeServer, ServerStore, Sessions, Server) -> Unit) = FakeServer().use { fake ->
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val checks = Checks()
        val left = KeysLeft(servers, logins, api, logged::add, checks.leaving)
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
        test(fake, servers, Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, checks, contact = { true }), s)
    }

    @Test
    fun aCheckTheListsExitStoppedWritesAndRevokesNothing() {
        // AP MobileApp, Block 19 (D91-A): a check asked for just before Exit, its answer coming after it,
        // writes no check nor record as held and revokes no key left; once stopped, a check asks nothing
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val left = KeysLeft(servers, logins, api, logged::add)
            val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
            val exited = AtomicBoolean(false)
            val st = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, Checks(), exited::get, contact = { true })
            st.put(s, "session-anna")
            servers.leave(s.id, "anna", 42) // a key left there, which a check of anna's session revokes
            fake.onRequest = { if (it.startsWith("GET /api/v1/me ")) exited.set(true) }
            assertNull(st.check(s, fake.base))
            assertNull("no record as held", servers.get(s.id)!!.held)
            assertNull("no check kept", st.user(s))
            assertEquals("the key left still left", 1, servers.get(s.id)!!.unrevoked.size)
            assertEquals("nothing but the check's own request: ${fake.requests()}", 1, fake.requests().size)
            assertNull(st.check(s, fake.base))
            assertEquals("stopped: nothing asked", 1, fake.requests().size)
        }
    }

    @Test
    fun aSessionCheckedIsRecordedAsHeldUntilItEnds() {
        // D102-A: its user, id and time once a check learns them, no secret; cleared where it ends, is left or replaced
        held { fake, servers, st, s ->
            st.put(s, "session-anna")
            assertNull("not checked yet", servers.get(s.id)!!.held)
            st.check(s, fake.base)
            assertEquals(HeldSession("anna", 7, FakeServer.made(7)), servers.get(s.id)!!.held)
            assertFalse("never to the page", servers.get(s.id)!!.toJson().has("held"))
            assertFalse("no secret in the file", File(tmp.root, "servers.json").readText().contains("session-anna"))
            assertTrue(st.signOut(s, fake.base))
            assertNull("ended: cleared", servers.get(s.id)!!.held)
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertFalse(st.signOut(s, ""))
            assertNull("left: cleared", servers.get(s.id)!!.held)
            assertEquals(listOf(SessionLeft("anna", 7, FakeServer.made(7))), servers.get(s.id)!!.unended)
            servers.ended(s.id, servers.get(s.id)!!.unended)
            st.put(s, "session-anna")
            st.check(s, fake.base)
            st.put(s, "session-bob")
            assertNull("replaced: cleared", servers.get(s.id)!!.held)
            st.check(s, fake.base)
            assertEquals(9L, servers.get(s.id)!!.held!!.id)
            st.put(s, null)
            assertNull("forgotten: cleared", servers.get(s.id)!!.held)
        }
    }

    @Test
    fun aSessionInMemoryGoesIntoUnendedAtTheNextProcess() {
        // F47: the process ends with the session in memory; the next one's start leaves it, a sealed one still held stays
        held { fake, servers, st, s ->
            logins.put(s.id, kept(42))
            val sealed = servers.save(org.json.JSONObject().put("name", "Cabin").put("node", "node-a").put("lan", fake.base))
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertTrue("kept at each start: in memory", keeper.inMemory(s.id))
            st.put(sealed, "session-bob")
            st.check(sealed, fake.base)
            // the next process: a new keeper over the same file, its memory empty
            val next = SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain))
            next.leaveForgotten(servers, logins)
            assertNull(servers.get(s.id)!!.held)
            assertEquals(listOf(SessionLeft("anna", 7, FakeServer.made(7))), servers.get(s.id)!!.unended)
            assertEquals("a sealed session is still held", 9L, servers.get(sealed.id)!!.held!!.id)
            assertTrue(servers.get(sealed.id)!!.unended.isEmpty())
            assertEquals("once", 1, ServerStore(File(tmp.root, "servers.json")).get(s.id)!!.unended.size)
            next.leaveForgotten(servers, logins)
            assertEquals(1, servers.get(s.id)!!.unended.size)
        }
    }

    @Test
    fun aKeyTypedIntoTheCardIsNeverRecordedNorLeft() {
        // the card's "API key" way: the page's token, of kind api; no held, nothing in unended after a new process or Exit
        held { fake, servers, st, s ->
            logins.put(s.id, kept(42))
            st.put(s, "key-own")
            assertEquals("anna", st.check(s, fake.base))
            assertNull(servers.get(s.id)!!.held)
            val next = SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain))
            next.leaveForgotten(servers, logins)
            keeper.dropMemory()
            keeper.leaveForgotten(servers, logins)
            assertTrue(servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun oneHolderOverTwoActivitiesKeepsWhatWasChecked() {
        // D102-A: the activity made anew (dark mode, language, Appearance) takes the process's holders
        held { fake, servers, _, s ->
            val checks = Checks()
            val left = KeysLeft(servers, logins, api, logged::add)
            val first = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, checks, contact = { true })
            first.put(s, "session-anna")
            first.check(s, fake.base)
            val second = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, checks, contact = { true })
            assertEquals("the new activity's Sessions knows the user", "anna", second.user(s))
            assertEquals("session-anna", second.held(s))
            assertFalse(second.signOut(s, ""))
            assertEquals("and leaves the session by the id the first one checked", listOf(SessionLeft("anna", 7, FakeServer.made(7))), servers.get(s.id)!!.unended)
        }
    }

    @Test
    fun aSessionTheSameKeyReplacesIsNotLoggedOut() {
        // F41, D100-A: POST /api/v1/login/key ended the key's earlier session itself (D31-A)
        held { fake, servers, st, s ->
            assertNull(st.put(s, "session-anna-fp", fake.base, keyId = 42))
            st.check(s, fake.base)
            assertNull("made from the same key: no logout, nothing left", st.put(s, "session-anna", fake.base, keyId = 42))
            assertTrue(servers.get(s.id)!!.unended.isEmpty())
            // not checked yet, the key known from its making all the same
            assertNull(st.put(s, "session-anna-expiring", fake.base, keyId = 42))
            // a password session replaced is logged out as before
            st.put(s, "session-bob", fake.base)!!.end()
            assertEquals("POST /api/v1/logout session-anna-expiring", fake.requests().last())
            assertTrue(fake.requests().none { it == "POST /api/v1/logout session-anna-fp" || it == "POST /api/v1/logout session-anna" })
        }
    }

    @Test
    fun turnOffForgetsASessionTheKeyEndedWithoutALogout() {
        // F41, D100-A: a session made from the key revoked ended with it
        held { fake, servers, st, s ->
            logins.put(s.id, kept(42))
            st.put(s, "session-anna-fp", fake.base, keyId = 42)
            st.check(s, fake.base)
            assertEquals(Sessions.Revoke.REVOKED, st.revokeWithSession(s, fake.base, kept(42)))
            assertEquals("DELETE /api/v1/users/anna/tokens/42 session-anna-fp", fake.requests().last())
            assertTrue("no logout of a session that ended", fake.requests().none { it.startsWith("POST /api/v1/logout") })
            assertNull(st.held(s))
            assertNull(servers.get(s.id)!!.held)
            assertTrue(servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun aLoginKeptBoundTradesThePasswordsSessionForOneOfItsKey() {
        // AP MobileApp, D165-A: Store login, where no page holds the session, has the app take the key's session itself:
        // made from the key, the password's ended before the new one is checked (D68-A, D127-A), and held in its place
        held { fake, servers, st, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = true))
            assertEquals("the key's session held", "session-anna-bound", st.held(s))
            val r = fake.requests()
            val made = r.indexOf("POST /api/v1/login/key key-bound")
            val ended = r.indexOf("POST /api/v1/logout session-anna")
            val checked = r.indexOf("GET /api/v1/me session-anna-bound")
            assertTrue("made, the password's ended, then the new one checked: $r", made >= 0 && made < ended && ended < checked)
            assertEquals("anna", st.user(s))
            assertEquals("recorded as held, a session of the key", 56L, servers.get(s.id)!!.held!!.keyId)
            assertTrue("nothing left: the password's session ended", servers.get(s.id)!!.unended.isEmpty())
            assertEquals("nothing owed (D166-A)", 0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun aTradeForThePageMakesTheSessionAndEndsNothingTillThePageHandsItIn() {
        // D165-A: the page takes the session with setToken, whose replace ends the password's once the page holds the new
        // one; till then the app holds the password's and ends nothing
        held { fake, servers, st, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            st.put(s, "session-anna")
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = false))
            assertEquals("the password's session held still", "session-anna", st.held(s))
            assertEquals("the key's session made, nothing else asked", listOf("POST /api/v1/login/key key-bound"), fake.requests())
            assertEquals("owed the trade till the page hands the new one in (D166-A)", 56L, servers.get(s.id)!!.untraded)
            // the page's setToken
            st.replace(s, "session-anna-bound", fake.base)
            st.look(s, fake.base)
            assertEquals("POST /api/v1/logout session-anna", fake.requests()[1])
            assertEquals("session-anna-bound", st.held(s))
            assertEquals("owed no more", 0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun aTradeTheServerRefusesChangesNothingAndTheLoginStays() {
        // D165-A: a refusal answers null: the password's session held as it was, nothing ended, the login kept
        held { fake, servers, st, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertNull(st.trade(s, fake.base, "key-refused", 56, hold = true))
            assertEquals("the password's session held", "session-anna", st.held(s))
            assertTrue("nothing ended: ${fake.requests()}", fake.requests().none { it.startsWith("POST /api/v1/logout") })
            assertEquals("its record as held kept", 7L, servers.get(s.id)!!.held!!.id)
            assertTrue("the login kept", logins.get(s.id)!!.bound)
            // D166-A: a key the server refuses is owed nothing, so that no prompt is asked in vain; D168-A: waived, so that
            // neither a check nor an opening notes that session owed again, a new process's included
            assertEquals("waived", -56L, servers.get(s.id)!!.untraded)
            val login = logins.get(s.id)!!
            assertFalse(st.owed(s, login))
            st.check(s, fake.base)
            assertFalse("a check notes it owed no more", st.owed(s, login))
            val next = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, KeysLeft(servers, logins, api, logged::add), logged::add, Checks(), contact = { true })
            assertFalse("nor an opening of a new process", next.owed(s, login))
            assertEquals(-56L, ServerStore(File(tmp.root, "servers.json")).get(s.id)!!.untraded)
            // forgotten, then a password's session held again: judged anew at its check, and owed
            st.put(s, null)
            assertEquals(0L, servers.get(s.id)!!.untraded)
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertTrue(st.owed(s, login))
        }
    }

    @Test
    fun aTradeThatFailsLeavesTheSessionOwedTillOneOfTheKeyReplacesIt() {
        // D166-A: a broken connection leaves the password's session owed the trade, for the next opening, which tries again;
        // a session of the key put in its place settles it
        held { fake, servers, st, _ ->
            val s = servers.save(org.json.JSONObject().put("name", "Cabin").put("node", "node-a").put("lan", closed).put("remote", fake.base))
            logins.put(s.id, kept(56).copy(bound = true))
            st.put(s, "session-anna")
            assertNull(st.trade(s, closed, "key-bound", 56, hold = false))
            assertEquals("owed", 56L, servers.get(s.id)!!.untraded)
            assertNull("failed again: still owed", st.trade(s, closed, "key-bound", 56, hold = true))
            assertEquals(56L, servers.get(s.id)!!.untraded)
            assertEquals("the password's session held, nothing ended", "session-anna", st.held(s))
            // the next opening's, which answers
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = true))
            assertEquals("session-anna-bound", st.held(s))
            assertEquals("owed no more", 0L, servers.get(s.id)!!.untraded)
            assertTrue("the password's ended: ${fake.requests()}", fake.requests().contains("POST /api/v1/logout session-anna"))
        }
    }

    @Test
    fun whatASessionIsOwedGoesWithItWhicheverWayItEnds() {
        // D166-A, D168-A: a session put in its place (a sign-in, the page's setToken) is judged anew at its check, the key's
        // owed nothing, another user's nothing (D169-C), and any other of the login's user owed the trade; Sign out, a
        // forget (Turn off, Remove, Forget all, a refusal) and the process's end take the note with them, a waiver too
        held { fake, servers, st, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            fun hold(token: String) {
                st.put(s, token)
                st.check(s, fake.base)
            }
            st.put(s, "session-anna")
            assertEquals("its user not known as it is put: nothing noted yet", 0L, servers.get(s.id)!!.untraded)
            st.check(s, fake.base)
            assertEquals("owed once its check names the login's user", 56L, servers.get(s.id)!!.untraded)
            st.put(s, "session-anna")
            assertEquals("the same session handed in again: still owed", 56L, servers.get(s.id)!!.untraded)
            st.put(s, "session-anna-bound", keyId = 56)
            assertEquals("a session of the key put in its place", 0L, servers.get(s.id)!!.untraded)
            hold("session-bob")
            assertEquals("another user's, owed nothing (D169-C)", 0L, servers.get(s.id)!!.untraded)
            hold("session-anna")
            assertEquals("the login's user's again, owed anew", 56L, servers.get(s.id)!!.untraded)
            st.put(s, null)
            assertEquals("forgotten by the page", 0L, servers.get(s.id)!!.untraded)
            hold("session-anna")
            st.waive(s, 56)
            st.put(s, null)
            assertEquals("a waiver forgotten by the page", 0L, servers.get(s.id)!!.untraded)
            hold("session-anna")
            assertEquals(56L, servers.get(s.id)!!.untraded)
            assertTrue(st.signOut(s, fake.base))
            assertEquals("signed out", 0L, servers.get(s.id)!!.untraded)
            hold("session-anna")
            st.forget(s.id)
            assertEquals("forgotten", 0L, servers.get(s.id)!!.untraded)
            hold("session-anna")
            assertEquals(56L, servers.get(s.id)!!.untraded)
            SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain)).leaveForgotten(servers, logins)
            assertEquals("the process's end, the session in memory", 0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun aPasswordsSessionSignedInAtTheCardBesideALoginKeptBoundIsOwedTheTrade() {
        // D168-A: the prompt cancelled, then the password's sign-in at the card without keeping a login: the page's setToken
        // holds an unbound session beside the login kept bound, owed the trade once its check names the login's user
        // (D169-C); the next opening trades it, the password's ended
        held { fake, servers, st, s ->
            val login = kept(56).copy(bound = true)
            logins.put(s.id, login)
            st.replace(s, "session-anna", fake.base) // the page's setToken
            assertEquals("its user not known as it is put", 0L, servers.get(s.id)!!.untraded)
            assertFalse("nor owed at an opening before its check", st.owed(s, login))
            st.look(s, fake.base)
            assertEquals("owed after its check", 56L, servers.get(s.id)!!.untraded)
            assertTrue("the opening trades it", st.owed(s, login))
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = true))
            assertFalse("traded: owed no more", st.owed(s, login))
            assertEquals(0L, servers.get(s.id)!!.untraded)
            assertTrue("the password's ended: ${fake.requests()}", fake.requests().contains("POST /api/v1/logout session-anna"))
        }
    }

    @Test
    fun aKeyTypedIntoTheCardBesideALoginKeptBoundIsOwedTheTradeAndNotLoggedOut() {
        // D168-A: the card's API key way beside a login kept bound holds a key that works from anywhere: owed the trade,
        // which holds the bound key's session in its place and ends nothing, a key being no session
        held { fake, servers, st, s ->
            val login = kept(56).copy(bound = true)
            logins.put(s.id, login)
            st.replace(s, "key-own", fake.base)
            st.look(s, fake.base)
            assertEquals("owed", 56L, servers.get(s.id)!!.untraded)
            assertTrue(st.owed(s, login))
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = true))
            assertEquals("session-anna-bound", st.held(s))
            assertFalse(st.owed(s, login))
            assertTrue("no logout of a key: ${fake.requests()}", fake.requests().none { it == "POST /api/v1/logout key-own" })
        }
    }

    @Test
    fun aSessionOfTheKeptKeyIsNeverOwed() {
        // D168-A: the opening by fingerprint's and a trade's session, the key known as it is put; the same handed in again by
        // the page; one the page hands in whose key the app learns at its check alone; and one sealed, found by a new
        // process by its record as held
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val left = KeysLeft(servers, logins, api, logged::add)
            val none = { urls: List<String>, _: Pin? -> urls.map { ProbeResult(it, ok = false) } }
            val s = servers.save(org.json.JSONObject().put("name", "Barn").put("node", "node-a").put("lan", fake.base).put("ask", Server.ASK_LOGOUT))
            val login = kept(56).copy(bound = true)
            logins.put(s.id, login)
            val st = Sessions(keeper, logins, api, none, left, logged::add, Checks(), contact = { true })
            st.replace(s, "session-anna-bound", fake.base, keyId = 56)
            assertEquals(0L, servers.get(s.id)!!.untraded)
            assertFalse("before its check", st.owed(s, login))
            st.look(s, fake.base)
            assertFalse("after it", st.owed(s, login))
            st.replace(s, "session-anna-bound", fake.base) // the card's fingerprint button hands the session in again
            st.look(s, fake.base)
            assertFalse(st.owed(s, login))
            assertEquals(0L, servers.get(s.id)!!.untraded)
            st.put(s, null)
            st.replace(s, "session-anna-bound", fake.base) // its key not said: judged at its check
            st.look(s, fake.base)
            assertEquals("its check names the key", 0L, servers.get(s.id)!!.untraded)
            val next = Sessions(SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain)), logins, api, none, left, logged::add, Checks(), contact = { true })
            assertFalse("sealed, a new process's opening", next.owed(s, login))
            assertEquals(0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun nothingIsOwedBesideNoLoginOrALoginKeptUnbound() {
        // D168-A: no login kept, or one kept unbound, as at a server that cannot bind: the password's session owes nothing
        held { fake, servers, st, s ->
            st.replace(s, "session-anna", fake.base)
            st.look(s, fake.base)
            assertEquals("no login kept", 0L, servers.get(s.id)!!.untraded)
            assertFalse(st.owed(s, null))
            val unbound = kept(56)
            logins.put(s.id, unbound)
            st.put(s, null)
            st.replace(s, "session-anna", fake.base)
            st.look(s, fake.base)
            assertEquals("a login kept unbound", 0L, servers.get(s.id)!!.untraded)
            assertFalse(st.owed(s, unbound))
        }
    }

    @Test
    fun aSessionHeldFromBeforeTheNoteIsOwedAtTheNextOpeningOrCheck() {
        // D168-A: a password's session sealed by an earlier version beside a login kept bound, never noted: the next
        // opening notes it by its record as held, before any check of the new process, and a check notes it too
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val left = KeysLeft(servers, logins, api, logged::add)
            val none = { urls: List<String>, _: Pin? -> urls.map { ProbeResult(it, ok = false) } }
            val s = servers.save(org.json.JSONObject().put("name", "Barn").put("node", "node-a").put("lan", fake.base).put("ask", Server.ASK_LOGOUT))
            fun restart() = Sessions(SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain)), logins, api, none, left, logged::add, Checks(), contact = { true })
            val earlier = restart()
            earlier.replace(s, "session-anna", fake.base)
            earlier.look(s, fake.base)
            // the login kept bound by a version before the note, which left the session as it was
            val login = kept(56).copy(bound = true)
            logins.put(s.id, login)
            assertEquals("not noted", 0L, servers.get(s.id)!!.untraded)
            assertTrue("the opening of a new process", restart().owed(s, login))
            assertEquals(56L, servers.get(s.id)!!.untraded)
            servers.untrade(s.id, 0)
            restart().check(s, fake.base)
            assertEquals("a check of a new process", 56L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun anotherUsersSessionBesideALoginKeptBoundIsOwedNothingAndAsksForNoPrompt() {
        // D169-C: bob signs in at the card beside anna's login kept bound: his session is owed no trade, so that no tap,
        // nor Open at start, of this process or the next, asks for a prompt for it; it stays signed in, and what anna's
        // session before it was owed goes with that one
        held { fake, servers, st, s ->
            val login = kept(56).copy(bound = true)
            logins.put(s.id, login)
            st.replace(s, "session-anna", fake.base)
            st.look(s, fake.base)
            assertEquals("anna's password's session, owed", 56L, servers.get(s.id)!!.untraded)
            st.replace(s, "session-bob", fake.base) // the page's setToken
            st.look(s, fake.base)
            assertEquals("bob's owed nothing", 0L, servers.get(s.id)!!.untraded)
            assertFalse(st.owed(s, login))
            assertTrue("no trade at a tap", Opening.of(s.ask, true, st.where(s), st.owed(s, login)) != Opening.TRADE)
            val next = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, KeysLeft(servers, logins, api, logged::add), logged::add, Checks(), contact = { true })
            assertFalse("nor at a new process's opening, by its record as held", next.owed(s, login))
            assertEquals("signed in still", "session-bob", st.held(s))
            assertEquals("bob", st.user(s))
            assertTrue("bob's not ended: ${fake.requests()}", fake.requests().none { it == "POST /api/v1/logout session-bob" })
        }
    }

    // ending is [held] with the server's revoke codes posted by a Codes of the same store, as the app's Sessions posts them
    // at a fingerprint login (D169-C); the Codes too, for a test's next contact.
    private fun ending(test: (FakeServer, ServerStore, Sessions, Codes, Server) -> Unit) = FakeServer().use { fake ->
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val checks = Checks()
        val left = KeysLeft(servers, logins, api, logged::add, checks.leaving)
        val none = { urls: List<String>, _: Pin? -> urls.map { ProbeResult(it, ok = false) } }
        val codes = Codes(servers, GoneStore(File(tmp.root, "gone.json")), api, none, logged::add, leaving = checks.leaving, contact = { true })
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
        test(fake, servers, Sessions(keeper, logins, api, none, left, logged::add, checks, post = codes::post, contact = { true }), codes, s)
    }

    @Test
    fun aFingerprintLoginEndsEverySessionTheAppHoldsOrHasNotedThereWhoeverItIs() {
        // D169-C: bob's session held from the card beside anna's login kept bound, and a session of each noted as left there
        // with its code; anna's fingerprint login (a tap's prompt, the card's button) signs bob's out, ends the noted ones by
        // their codes, both before the new session's check, and holds hers alone; no sign-out of all, nothing new asked, and
        // the login stays kept
        ending { fake, servers, st, _, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            assertTrue(servers.leaveSession(s.id, "bob", 12, "", RevokeCode.of("session-bob-old")))
            assertTrue(servers.leaveSession(s.id, "anna", 51, "", RevokeCode.of("session-anna-old")))
            st.replace(s, "session-bob", fake.base)
            st.look(s, fake.base)
            val before = fake.requests().size
            st.login(s, "session-anna-bound", fake.base, 56)
            val r = fake.requests().drop(before)
            val out = r.indexOf("POST /api/v1/logout session-bob")
            val coded = r.indices.filter { r[it].startsWith("POST /api/v1/tokens/revoke") }
            val checked = r.indexOf("GET /api/v1/me session-anna-bound")
            assertTrue("bob's signed out, the two noted ended by their codes, then hers checked: $r", out >= 0 && coded.size == 2 && out < coded.first() && coded.last() < checked)
            val asked = listOf("POST /api/v1/logout session-bob", "POST /api/v1/tokens/revoke", "GET /api/v1/me ", "GET /api/v1/users/anna/tokens ", "DELETE /api/v1/users/anna/tokens/")
            assertTrue("nothing else asked: $r", r.all { line -> asked.any { line.startsWith(it) } })
            assertEquals("hers alone held", "session-anna-bound", st.held(s))
            assertTrue("nothing noted waits: ${servers.get(s.id)!!.unended}", servers.get(s.id)!!.codes().isEmpty())
            assertTrue("the login kept", logins.get(s.id)!!.bound)
            assertEquals(0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun aTradeEndsTheSessionsNotedThereAsAFingerprintLoginDoes() {
        // D169-C: the trade's prompt at a tap or at Open at start (D166-A), and the keeping's trade (D165-A), are fingerprint
        // logins too: the password's session ended, and another user's noted as left there ended by its code, before the
        // new session's check
        ending { fake, servers, st, _, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            assertTrue(servers.leaveSession(s.id, "bob", 12, "", RevokeCode.of("session-bob-old")))
            st.replace(s, "session-anna", fake.base)
            st.look(s, fake.base)
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = true))
            val r = fake.requests()
            val ended = r.indexOf("POST /api/v1/logout session-anna")
            val coded = r.indexOfFirst { it.startsWith("POST /api/v1/tokens/revoke") }
            val checked = r.indexOf("GET /api/v1/me session-anna-bound")
            assertTrue("the password's ended, bob's by its code, then the new one checked: $r", ended in 0 until coded && coded < checked)
            assertEquals("session-anna-bound", st.held(s))
            assertTrue(servers.get(s.id)!!.codes().isEmpty())
        }
    }

    @Test
    fun aTradeForThePageEndsTheSessionsNotedThereAtOnce() {
        // D169-C: the keeping's trade for the page ends the sessions noted there by their codes as it makes the new one;
        // the password's is ended once the page hands the new one in, as before (D165-A)
        ending { fake, servers, st, _, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            assertTrue(servers.leaveSession(s.id, "bob", 12, "", RevokeCode.of("session-bob-old")))
            st.put(s, "session-anna")
            assertEquals("session-anna-bound", st.trade(s, fake.base, "key-bound", 56, hold = false))
            val r = fake.requests()
            assertTrue("the key's session made, then bob's code: $r", r.size == 2 && r[0] == "POST /api/v1/login/key key-bound" && r[1].startsWith("POST /api/v1/tokens/revoke"))
            assertTrue(servers.get(s.id)!!.codes().isEmpty())
            assertEquals("the password's held till the page hands the new one in", "session-anna", st.held(s))
        }
    }

    @Test
    fun aFingerprintLoginWhoseEndingsFailHoldsTheNewSessionAndLeavesTheOthersNoted() {
        // D169-C: a logout that fails and a server that takes no code now lose neither the new session nor the login: the
        // session replaced stays noted with its code, beside the one noted before, and the next contact ends both
        ending { fake, servers, st, codes, s ->
            logins.put(s.id, kept(56).copy(bound = true))
            assertTrue(servers.leaveSession(s.id, "bob", 12, "", RevokeCode.of("session-bob-old")))
            st.replace(s, "session-bob", fake.base)
            st.look(s, fake.base)
            fake.dropLogout = true
            fake.answering = { r -> if (r.startsWith("POST /api/v1/tokens/revoke")) 503 else null }
            st.login(s, "session-anna-bound", fake.base, 56)
            assertEquals("the new session held", "session-anna-bound", st.held(s))
            assertTrue("the login kept", logins.get(s.id)!!.bound)
            assertEquals("both noted with their codes", setOf(RevokeCode.of("session-bob"), RevokeCode.of("session-bob-old")), servers.get(s.id)!!.codes().toSet())
            fake.dropLogout = false
            fake.answering = null
            assertTrue("the next contact", codes.post(s, fake.base))
            assertTrue(servers.get(s.id)!!.codes().isEmpty())
            assertTrue("no secret logged: $logged", logged.none { it.contains("session-bob") || it.contains("session-anna") })
        }
    }

    @Test
    fun aTradeAtAServerThatDoesNotAnswerChangesNothingAndLogsNoSecret() {
        // D165-A: a broken connection answers null, the session held as it was, a line in the log without the key
        val st = sessions()
        logins.put(home().id, kept(56).copy(bound = true))
        st.put(home(lan = closed), "session-anna")
        assertNull(st.trade(home(lan = closed), closed, "key-bound", 56, hold = true))
        assertEquals("session-anna", st.held(home(lan = closed)))
        assertTrue("one line, naming the server: $logged", logged.size == 1 && logged.single().contains("s1") && logged.single().contains("not traded"))
        assertTrue("no secret logged: $logged", logged.none { it.contains("key-bound") || it.contains("session-anna") })
    }

    @Test
    fun aTradeAfterTheListsExitSendsNothing() {
        // D134-A: nothing goes to a server after Exit, and nothing is logged as failed; the password's session stays
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
            val left = KeysLeft(servers, logins, api, logged::add)
            val st = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, Checks(), stopped = { true }, contact = { true })
            st.put(s, "session-anna")
            assertNull(st.trade(s, fake.base, "key-bound", 56, hold = true))
            assertTrue("nothing sent: ${fake.requests()}", fake.requests().isEmpty())
            assertEquals("session-anna", st.held(s))
            assertTrue(logged.isEmpty())
            assertEquals("nothing written: no note (D166-A)", 0L, servers.get(s.id)!!.untraded)
        }
    }

    @Test
    fun aCheckLogsWhatItSwallowsWithoutASecret() {
        // D102-A: a server's failure and a broken connection, as end writes them
        val st = sessions()
        st.put(home(lan = closed), "session-anna")
        st.check(home(lan = closed), closed)
        assertTrue(logged.single(), logged.single().contains("s1") && logged.single().contains("not checked"))
        held { fake, _, sf, s ->
            sf.put(s, "no-such-session")
            sf.check(s, fake.base) // refused: forgotten, no failure
            assertEquals(1, logged.size)
            // the server's failure (500), as end writes one
            sf.put(s, "session-anna-broken")
            assertNull(sf.check(s, fake.base))
            assertEquals(2, logged.size)
            assertTrue(logged.last(), logged.last().contains(s.id) && logged.last().contains("not checked") && logged.last().contains("status 500"))
        }
        assertTrue(logged.toString(), logged.none { it.contains("session-") })
    }

    @Test
    fun aSealedSessionNoCheckOfThisProcessSawIsLeftByItsRecord() {
        // the review: after a restart Checks is empty; the record as held stands in for the check
        held { fake, servers, st, s ->
            fun restart(): Sessions {
                val k = SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain))
                return Sessions(k, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, KeysLeft(servers, logins, api, logged::add), logged::add, Checks(), contact = { true })
            }
            val left7 = listOf(SessionLeft("anna", 7, FakeServer.made(7)))
            st.put(s, "session-anna")
            st.check(s, fake.base)
            // Sign out where the server does not answer
            assertFalse(restart().signOut(s, ""))
            assertEquals(left7, servers.get(s.id)!!.unended)
            servers.ended(s.id, left7)
            // a session the page's new one replaces, before its ending runs
            st.put(s, "session-anna")
            st.check(s, fake.base)
            val ending = restart().put(s, "session-bob", fake.base)
            assertEquals("left by its record until its ending", left7, servers.get(s.id)!!.unended)
            ending!!.end()
            assertTrue("and taken away once ended", servers.get(s.id)!!.unended.isEmpty())
            // Sign out of all, the server not answering (this probe answers nowhere)
            st.put(s, "session-anna")
            st.check(s, fake.base)
            assertEquals(0, restart().signOutAll(listOf(servers.get(s.id)!!)))
            assertEquals(left7, servers.get(s.id)!!.unended)
            assertNull(servers.get(s.id)!!.held)
        }
    }

    @Test
    fun aSessionFromTheKeySealedBeforeARestartIsNotLoggedOut() {
        // the re-review: after a restart the record as held keeps the key a session was made from (D100-A)
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val left = KeysLeft(servers, logins, api, logged::add)
            val none = { urls: List<String>, _: Pin? -> urls.map { ProbeResult(it, ok = false) } }
            // asked after a logout: the session sealed, as without a kept login
            val s = servers.save(org.json.JSONObject().put("name", "Barn").put("node", "node-a").put("lan", fake.base).put("ask", Server.ASK_LOGOUT))
            logins.put(s.id, kept(42))
            fun restart() = Sessions(SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), plain)), logins, api, none, left, logged::add, Checks(), contact = { true })
            val first = Sessions(keeper, logins, api, none, left, logged::add, Checks(), contact = { true })
            first.put(s, "session-anna-fp", fake.base, keyId = 42)
            first.check(s, fake.base)
            assertEquals("the key kept with the record", 42L, servers.get(s.id)!!.held!!.keyId)
            assertEquals(42L, ServerStore(File(tmp.root, "servers.json")).get(s.id)!!.held!!.keyId)

            // the key's next session replaces it: the server ended it, no logout
            assertNull(restart().put(s, "session-anna", fake.base, keyId = 42))
            assertTrue(fake.requests().none { it.startsWith("POST /api/v1/logout") })
            assertTrue(servers.get(s.id)!!.unended.isEmpty())

            // Turn off revokes the key: the session made from it ended with it, no logout
            first.put(s, "session-anna-fp", fake.base, keyId = 42)
            first.check(s, fake.base)
            assertEquals(Sessions.Revoke.REVOKED, restart().revokeWithSession(s, fake.base, kept(42)))
            assertEquals("DELETE /api/v1/users/anna/tokens/42 session-anna-fp", fake.requests().last())
            assertTrue(fake.requests().none { it.startsWith("POST /api/v1/logout") })
            assertTrue(servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun aSignOutLeavesTheSessionRecordedWhileTheServerIsAsked() {
        // the review: an app that ends during the logout leaves the session in unended, not unrecorded
        held { fake, servers, st, s ->
            st.put(s, "session-anna")
            st.check(s, fake.base)
            var during: List<SessionLeft>? = null
            fake.onRequest = { line -> if (line == "POST /api/v1/logout session-anna") during = ServerStore(File(tmp.root, "servers.json")).get(s.id)!!.unended }
            assertTrue(st.signOut(s, fake.base))
            assertEquals("in the file while the server was asked", listOf(SessionLeft("anna", 7, FakeServer.made(7))), during)
            assertTrue("gone once it ended", servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun turnOffWithTheKeyItself() {
        val st = sessions()
        assertEquals(Sessions.KeyRevoke.REVOKED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-self", 42)))
        assertEquals("the key revokes itself (D80-B)", "DELETE /api/v1/me/token key-self", requests().single())
        assertEquals(Sessions.KeyRevoke.REVOKED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-secret", 42)))
        assertEquals(
            "a server older than the route: by the user and the id",
            listOf("DELETE /api/v1/me/token key-secret", "DELETE /api/v1/users/anna/tokens/42 key-secret"),
            requests().drop(1),
        )
        assertEquals(
            "a key the server takes no more is refused, not revoked: revoked, or given a new secret elsewhere (D137-A)",
            Sessions.KeyRevoke.REFUSED,
            st.revokeWithKey(home(), base, "anna", LoginSecret("key-revoked", 42)),
        )
        assertTrue(logged.isEmpty())
    }

    @Test
    fun aKeyRefusedWith401IsSentByItsCodeAtOnceToo() {
        // D160-A: a 401 on the key's own revoke sends the key's revoke code at once, as D141-A does after a 403; the key stays
        // refused, Turn off's words unchanged, whatever the code's answer
        val st = sessions()
        assertEquals(Sessions.KeyRevoke.REFUSED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-revoked", 42)))
        assertEquals(listOf("DELETE /api/v1/me/token key-revoked", "POST /api/v1/tokens/revoke "), requests())
        assertTrue(logged.isEmpty())
    }

    @Test
    fun aKeyRefusedWith401AfterExitSendsNoCode() {
        // D134-A, D160-A: the Exit comes after the first request: the code is not sent, and the key is still noted as refused
        val stopped = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, stopped = { requests().isNotEmpty() }, keyOver = { true })
        val st = Sessions(keeper, logins, stopped, ::probe, log = Logger { logged.add(it) }, contact = { true })
        assertEquals(Sessions.KeyRevoke.REFUSED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-revoked", 42)))
        assertEquals(listOf("DELETE /api/v1/me/token key-revoked"), requests())
    }

    @Test
    fun aKeyRefusedWith403IsRevokedByItsCodeAtOnce() {
        // D141-A: the key's own revoke is refused (403); its revoke code is sent in a second request, which needs no token
        val st = sessions()
        assertEquals(Sessions.KeyRevoke.REVOKED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-forbidden", 42)))
        assertEquals(listOf("DELETE /api/v1/me/token key-forbidden", "POST /api/v1/tokens/revoke "), requests())
        assertTrue(logged.isEmpty())
    }

    @Test
    fun aKeyRefusedWith403WhoseCodeIsNotTakenIsAFailure() {
        // the code request fails (503): the key is left with its code, as a failure is
        val st = sessions()
        assertEquals(Sessions.KeyRevoke.FAILED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-forbidden-down", 42)))
        assertEquals(2, requests().size)
        assertFalse(logged.joinToString("\n"), logged.any { it.contains("key-forbidden") })
    }

    @Test
    fun aKeyRefusedWith403AfterExitSendsNoSecondRequest() {
        // D134-A, D141-A: the Exit comes after the first request: the code request is not sent, and the answer is a failure
        val stopped = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, stopped = { requests().isNotEmpty() }, keyOver = { true })
        val st = Sessions(keeper, logins, stopped, ::probe, log = Logger { logged.add(it) }, contact = { true })
        assertEquals(Sessions.KeyRevoke.FAILED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-forbidden", 42)))
        assertEquals(listOf("DELETE /api/v1/me/token key-forbidden"), requests())
    }

    @Test
    fun turnOffWithTheKeyAfterExitIsAFailureNotARefusal() {
        // D134-A, D137-A: once stopped the key's revoke sends nothing and is no refusal, so no key is noted for it
        val stopped = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, stopped = { true }, keyOver = { true })
        val st = Sessions(keeper, logins, stopped, ::probe, log = Logger { logged.add(it) }, contact = { true })
        assertEquals(Sessions.KeyRevoke.FAILED, st.revokeWithKey(home(), base, "anna", LoginSecret("key-revoked", 42)))
        assertTrue("nothing sent: ${requests()}", requests().isEmpty())
    }

    // replaced makes a session of Anna's, checks it, replaces it by [next]
    // (with [keyId] for a key's session) with [Sessions.replace] and checks
    // the new one, as setToken and openKept do (D127-A); the fake server's
    // requests are then those of [check].
    private fun replaced(first: String, next: String, keyId: Long, failing: Boolean = false, check: (FakeServer, ServerStore, Sessions, Server) -> Unit) {
        held { fake, servers, st, s ->
            st.put(s, first, fake.base)
            st.check(s, fake.base)
            fake.dropLogout = failing
            st.replace(s, next, fake.base, keyId)
            fake.dropLogout = false
            st.look(s, fake.base)
            check(fake, servers, st, s)
        }
    }

    @Test
    fun aPasswordSessionReplacedByAKeysIsLoggedOutOnceAndNotRevokedByItsId() {
        // D127-A: the logout before the check, which revokes the sessions left by their ids and would make it refused
        replaced("session-anna", "session-anna-fp", 42) { fake, servers, _, s ->
            assertEquals(listOf("POST /api/v1/logout session-anna"), fake.requests().filter { it.startsWith("POST /api/v1/logout") })
            assertTrue("no revoke of the old session's id: ${fake.requests()}", fake.requests().none { it.startsWith("DELETE /api/v1/users/anna/tokens/7 ") })
            assertTrue("the logout took the note away", servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun aCheckWhoseSessionWasReplacedMeanwhileSendsNothingWithItsToken() {
        // D131-A: the replaced session's logout may be running; a list or a revoke with its token would be refused
        held { fake, servers, st, s ->
            st.put(s, "session-anna", fake.base)
            st.check(s, fake.base)
            // its logout fails: session 7 stays noted as left, for a check to revoke
            fake.dropLogout = true
            st.replace(s, "session-anna-fp", fake.base, 42)
            fake.dropLogout = false
            assertEquals(listOf(7L), servers.get(s.id)!!.unended.map { it.id })
            val reached = java.util.concurrent.CountDownLatch(1)
            val hold = HeldAnswer(Unit)
            fake.onRequest = { r ->
                if (r == "GET /api/v1/me session-anna-fp") {
                    reached.countDown()
                    hold.answer()
                }
            }
            val found = java.util.concurrent.atomic.AtomicReference<Sessions.Look>()
            val asking = Thread { found.set(st.look(s, fake.base)) }
            asking.start()
            assertTrue("the check asked who is in", reached.await(HeldAnswer.CEILING_MS, java.util.concurrent.TimeUnit.MILLISECONDS))
            // the session it asks about is replaced while the answer is held
            try {
                st.replace(s, "session-bob", fake.base)
            } finally {
                hold.letGo()
            }
            asking.join(HeldAnswer.CEILING_MS)
            assertFalse("the check ended", asking.isAlive)
            val withOld = fake.requests().filter { it.endsWith(" session-anna-fp") }
            assertEquals("only the question and the logout used the old token: $withOld", listOf("GET /api/v1/me session-anna-fp", "POST /api/v1/logout session-anna-fp"), withOld)
            assertEquals("nothing revoked", emptyList<Long>(), found.get().revoked)
            assertNull("not the user of the session replaced, nor a check of the new one", found.get().user)
            assertEquals("session-bob", st.held(s))
            assertEquals("the note stays for the next check of Anna's", listOf(7L), servers.get(s.id)!!.unended.map { it.id })
        }
    }

    // replacedWhileAnswering is a check of Anna's session whose answer to
    // `GET /api/v1/me` is held and then [status]; the session is replaced by
    // Bob's, which is checked, while it is held (D132-A).
    private fun replacedWhileAnswering(status: Int, test: (Sessions.Look, Sessions, Server) -> Unit) {
        held { fake, _, st, s ->
            st.put(s, "session-anna-fp", fake.base)
            st.check(s, fake.base)
            val reached = java.util.concurrent.CountDownLatch(1)
            val hold = HeldAnswer(Unit)
            fake.onRequest = { r ->
                if (r == "GET /api/v1/me session-anna-fp") {
                    reached.countDown()
                    hold.answer()
                }
            }
            fake.answering = { r -> if (r == "GET /api/v1/me session-anna-fp") status else null }
            val found = java.util.concurrent.atomic.AtomicReference<Sessions.Look>()
            val asking = Thread { found.set(st.look(s, fake.base)) }
            asking.start()
            assertTrue("the check asked who is in", reached.await(HeldAnswer.CEILING_MS, java.util.concurrent.TimeUnit.MILLISECONDS))
            try {
                st.replace(s, "session-bob", fake.base)
                assertEquals("the new session is checked", "bob", st.check(s, fake.base))
            } finally {
                hold.letGo()
            }
            asking.join(HeldAnswer.CEILING_MS)
            assertFalse("the check ended", asking.isAlive)
            assertEquals("session-bob", st.held(s))
            test(found.get(), st, s)
        }
    }

    @Test
    fun aRefusalOfACheckWhoseSessionWasReplacedMeanwhileAnswersTheSessionHeldNow() {
        // D132-A: the logout of the replaced session got there first; that is no sign-out of the new one
        replacedWhileAnswering(401) { found, st, s ->
            assertEquals("the user of the session held now, not null", "bob", found.user)
            assertEquals("its record stays", "bob", st.user(s))
            assertTrue("the refusal's catch ran, not the connection's: $logged", logged.none { it.contains("not checked") })
        }
    }

    @Test
    fun aFailureOfACheckWhoseSessionWasReplacedMeanwhileKeepsTheRecordOfTheSessionHeldNow() {
        // D132-A: a 5xx about the replaced session wipes nothing of the new one
        replacedWhileAnswering(500) { found, st, s ->
            assertEquals("the user of the session held now, not null", "bob", found.user)
            assertEquals("its record stays", "bob", st.user(s))
            assertTrue("the failure's catch ran, not the connection's: $logged", logged.last().let { it.contains("not checked") && it.contains("status 500") })
        }
    }

    @Test
    fun aFailureOfACheckOfTheSessionStillHeldRemovesItsRecord() {
        // D132-A: the record is removed while the token is still held, as before it
        held { fake, _, st, s ->
            st.put(s, "session-anna-fp", fake.base)
            assertEquals("anna", st.check(s, fake.base))
            fake.answering = { r -> if (r == "GET /api/v1/me session-anna-fp") 500 else null }
            assertNull("nothing known of a session the server failed", st.look(s, fake.base).user)
            assertNull("its record is gone", st.user(s))
            assertEquals("session-anna-fp", st.held(s))
        }
    }

    @Test
    fun aCheckWhoseSessionWasReplacedDuringItsRevokeDoesNotAnswerTheReplacedUser() {
        // D133-A: the session is still held when the whoami is answered; the replacement comes
        // while KeysLeft asks for the user's list, so only the answer after the revoke can know
        held { fake, servers, st, s ->
            st.put(s, "session-anna", fake.base)
            servers.leave(s.id, "anna", 42) // a key left there, so that the check sends its list request
            val reached = java.util.concurrent.CountDownLatch(1)
            val hold = HeldAnswer(Unit)
            fake.onRequest = { r ->
                if (r == "GET /api/v1/users/anna/tokens session-anna") {
                    reached.countDown()
                    hold.answer()
                }
            }
            val found = java.util.concurrent.atomic.AtomicReference<Sessions.Look>()
            val asking = Thread { found.set(st.look(s, fake.base)) }
            asking.start()
            assertTrue("the check asked for the list", reached.await(HeldAnswer.CEILING_MS, java.util.concurrent.TimeUnit.MILLISECONDS))
            try {
                st.replace(s, "session-bob", fake.base)
            } finally {
                hold.letGo()
            }
            asking.join(HeldAnswer.CEILING_MS)
            assertFalse("the check ended", asking.isAlive)
            assertEquals("session-bob", st.held(s))
            // the fake keeps a logged-out session alive, so the list and the revoke of 42 succeed
            // here, where a real server would refuse them (KeysLeft swallows that and returns [])
            assertEquals("the ids revoked stay as returned", listOf(42L), found.get().revoked)
            assertNull("not anna, whose session was replaced; nothing of bob's is checked yet", found.get().user)
            assertNull("no record of the replaced session", st.user(s))
            assertEquals("bob", st.check(s, fake.base))
        }
    }

    // exitDuringAnswer is a check of Anna's session, already checked, whose
    // answer to `GET /api/v1/me` is [status] and comes after the list's Exit
    // (D133-A).
    private fun exitDuringAnswer(status: Int) {
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
            val exited = AtomicBoolean(false)
            val st = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, null, logged::add, Checks(), exited::get, contact = { true })
            st.put(s, "session-anna-fp", fake.base)
            assertEquals("anna", st.check(s, fake.base))
            fake.onRequest = { r -> if (r == "GET /api/v1/me session-anna-fp") exited.set(true) }
            fake.answering = { r -> if (r == "GET /api/v1/me session-anna-fp") status else null }
            assertNull("stopped: nothing answered", st.look(s, fake.base).user)
            assertEquals("the session is still held", "session-anna-fp", st.held(s))
            assertEquals("its record is still there", "anna", st.user(s))
        }
    }

    @Test
    fun aRefusalOfACheckThatTheListsExitStoppedForgetsNothing() {
        // D133-A: D91-A's "writes nothing more" holds for the refusal's catch too
        exitDuringAnswer(401)
    }

    @Test
    fun aFailureOfACheckThatTheListsExitStoppedRemovesNoRecord() {
        // D133-A: and for the failure's
        exitDuringAnswer(500)
    }

    @Test
    fun aKeysSessionReplacedByAPasswordSessionIsLoggedOutOnceAndNotRevokedByItsId() {
        replaced("session-anna-fp", "session-anna", 0) { fake, servers, _, s ->
            assertEquals(listOf("POST /api/v1/logout session-anna-fp"), fake.requests().filter { it.startsWith("POST /api/v1/logout") })
            assertTrue("no revoke of the old session's id: ${fake.requests()}", fake.requests().none { it.startsWith("DELETE /api/v1/users/anna/tokens/8 ") })
            assertTrue("the logout took the note away", servers.get(s.id)!!.unended.isEmpty())
        }
    }

    @Test
    fun aLogoutThatFailedLeavesTheReplacedSessionForTheCheckToRevoke() {
        replaced("session-anna", "session-anna-fp", 42, failing = true) { fake, servers, _, s ->
            assertTrue("the logout was asked", fake.requests().any { it == "POST /api/v1/logout session-anna" })
            assertTrue("the check revoked it by its id: ${fake.requests()}", fake.requests().contains("DELETE /api/v1/users/anna/tokens/7 session-anna-fp"))
            assertTrue("and dropped the note", servers.get(s.id)!!.unended.isEmpty())
        }
    }

    // racing is a store of servers with Home kept at the fake's address, a
    // Sessions and a Codes that share one [Leaving] and record the codes they
    // post, for the tests of a code post that comes while a sign-out runs.
    private fun racing(fake: FakeServer, answering: Boolean = false, test: (ServerStore, Sessions, Codes, List<String>, Server) -> Unit) {
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val checks = Checks()
        val left = KeysLeft(servers, logins, api, logged::add, checks.leaving)
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
        val none = { urls: List<String>, _: Pin? -> urls.map { ProbeResult(it, ok = answering, node = "node-a") } }
        val st = Sessions(keeper, logins, api, none, left, logged::add, checks, contact = { true })
        val posted = java.util.Collections.synchronizedList(mutableListOf<String>())
        val codes = Codes(
            servers, GoneStore(File(tmp.root, "gone.json")), api, none, logged::add,
            revoke = { _, _, code ->
                posted.add(code)
                ServerApi.Taken.TAKEN
            },
            leaving = checks.leaving,
            contact = { true },
        )
        test(servers, st, codes, posted, s)
    }

    @Test
    fun aCodeIsNotPostedWhileItsSessionIsSigningOut() {
        // D126-A: a post between the leaving and the logout would end the session first and the logout would be refused
        FakeServer().use { fake ->
            racing(fake) { servers, st, codes, posted, s ->
                st.put(s, "session-anna")
                st.check(s, fake.base)
                val during = mutableListOf<List<String>>()
                fake.onRequest = { r ->
                    if (r.startsWith("POST /api/v1/logout")) {
                        assertEquals("the session is noted with its code", 1, servers.get(s.id)!!.codes().size)
                        codes.post(s, fake.base)
                        during.add(posted.toList())
                    }
                }
                assertTrue(st.signOut(s, fake.base))
                assertEquals("no code posted while the logout was asked", listOf(emptyList<String>()), during)
                assertTrue("the logout ended it: no entry, nothing to post", servers.get(s.id)!!.codes().isEmpty())
                assertFalse(codes.post(s, fake.base))
                assertTrue(posted.isEmpty())
            }
        }
    }

    @Test
    fun aCodeWaitsForTheNextContactWhereTheLogoutFailed() {
        FakeServer().use { fake ->
            racing(fake) { servers, st, codes, posted, s ->
                st.put(s, "session-anna")
                st.check(s, fake.base)
                val during = mutableListOf<List<String>>()
                fake.onRequest = { r ->
                    // the logout is asked, and its connection is dropped: a failure
                    if (r.startsWith("POST /api/v1/logout")) {
                        codes.post(s, fake.base)
                        during.add(posted.toList())
                    }
                }
                fake.dropLogout = true
                assertFalse("the logout failed", st.signOut(s, fake.base))
                // the JDK's client asks a POST again once on a connection that dropped, so the logout may be seen twice
                assertTrue("the logout was asked", during.isNotEmpty())
                assertTrue("no code posted while the failed logout was asked: $during", during.all { it.isEmpty() })
                val code = servers.get(s.id)!!.codes().single()
                assertTrue("the sign-out has answered: its code goes", codes.post(s, fake.base))
                assertEquals(listOf(code), posted.toList())
            }
        }
    }

    @Test
    fun aCodeIsNotPostedWhileTheSessionItReplacesIsEnding() {
        FakeServer().use { fake ->
            racing(fake) { servers, st, codes, posted, s ->
                st.put(s, "session-anna")
                st.check(s, fake.base)
                val ending = st.put(s, "session-bob", fake.base)!!
                codes.post(s, fake.base)
                assertTrue("noted, and its logout not yet run: the code waits", posted.isEmpty())
                val during = mutableListOf<List<String>>()
                fake.onRequest = { r ->
                    if (r.startsWith("POST /api/v1/logout")) {
                        assertEquals("the session is noted with its code", 1, servers.get(s.id)!!.codes().size)
                        codes.post(s, fake.base)
                        during.add(posted.toList())
                    }
                }
                ending.end()
                assertEquals(listOf(emptyList<String>()), during)
                assertTrue(servers.get(s.id)!!.codes().isEmpty())
                assertTrue(posted.isEmpty())
            }
        }
    }

    @Test
    fun aCodeIsNotPostedWhileSignOutOfAllRuns() {
        FakeServer().use { fake ->
            racing(fake, answering = true) { servers, st, codes, posted, s ->
                st.put(s, "session-anna")
                st.check(s, fake.base)
                val during = mutableListOf<List<String>>()
                fake.onRequest = { r ->
                    if (r.startsWith("POST /api/v1/logout")) {
                        assertEquals("the session is noted with its code", 1, servers.get(s.id)!!.codes().size)
                        codes.post(s, fake.base)
                        during.add(posted.toList())
                    }
                }
                assertEquals(1, st.signOutAll(listOf(s)))
                assertEquals("the logout was asked once, no code posted meanwhile", listOf(emptyList<String>()), during)
                assertTrue(servers.get(s.id)!!.codes().isEmpty())
                assertTrue(posted.isEmpty())
            }
        }
    }

    @Test
    fun twoSignOutsOfOneCodeHoldItUntilBothHaveAnswered() {
        val leaving = Leaving()
        val code = RevokeCode.of("session-anna")
        leaving.add(code)
        leaving.add(code)
        leaving.remove(code)
        assertTrue("the second sign-out is still running", leaving.has(code))
        leaving.remove(code)
        assertFalse(leaving.has(code))
        leaving.remove(code) // one too many changes nothing
        assertFalse(leaving.has(code))
    }

    @Test
    fun aRemovedServersCodeWaitsWhileItsSignOutRuns() {
        val servers = ServerStore(File(tmp.root, "servers.json"))
        val gone = GoneStore(File(tmp.root, "gone.json"))
        val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", base))
        val code = RevokeCode.of("session-anna")
        servers.leaveSession(s.id, "anna", 7, FakeServer.made(7), code)
        val leaving = Leaving()
        val posted = mutableListOf<String>()
        val codes = Codes(
            servers, gone, api, { urls, _ -> urls.map { ProbeResult(it, ok = true, node = "node-a") } }, logged::add,
            revoke = { _, _, c ->
                posted.add(c)
                ServerApi.Taken.TAKEN
            },
            leaving = leaving,
            contact = { true },
        )
        val now = servers.get(s.id)!!
        leaving.add(code)
        val waiting = codes.removing(now, base)
        assertTrue("nothing posted", posted.isEmpty())
        assertEquals("kept for the removed server's list", listOf(code), waiting.waiting.map { it.code })
        gone.add(now, waiting.waiting)
        codes.postGone()
        assertTrue("postGone leaves it out too", posted.isEmpty())
        leaving.remove(code)
        codes.postGone()
        assertEquals(listOf(code), posted)
    }

    @Test
    fun aCheckWhoseListIsHeldWhenTheListsExitComesRevokesNothing() {
        // AP MobileApp D134-A: the Exit lands while the list of the keys left is asked; the answer
        // comes, and the revoke after it is not sent: the key stays noted for the next start
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val exited = AtomicBoolean(false)
            val gated = ServerApi("Massimo/test (Android 17; SM-X)", noSystemTrust, stopped = exited::get, keyOver = { true })
            val left = KeysLeft(servers, logins, gated, logged::add)
            val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
            val st = Sessions(keeper, logins, gated, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, left, logged::add, Checks(), exited::get, contact = { true })
            st.put(s, "session-anna-fp", fake.base)
            servers.leave(s.id, "anna", 45) // a key the fake would revoke
            val reached = java.util.concurrent.CountDownLatch(1)
            val hold = HeldAnswer(Unit)
            fake.onRequest = { r ->
                if (r == "GET /api/v1/users/anna/tokens session-anna-fp") {
                    reached.countDown()
                    hold.answer()
                }
            }
            val found = java.util.concurrent.atomic.AtomicReference<Sessions.Look>()
            val asking = Thread { found.set(st.look(s, fake.base)) }
            asking.start()
            assertTrue("the check asked for the list", reached.await(HeldAnswer.CEILING_MS, java.util.concurrent.TimeUnit.MILLISECONDS))
            try {
                exited.set(true)
            } finally {
                hold.letGo()
            }
            asking.join(HeldAnswer.CEILING_MS)
            assertFalse("the check ended", asking.isAlive)
            assertTrue("no revoke sent: ${fake.requests()}", fake.requests().none { it.startsWith("DELETE ") })
            assertEquals("nothing revoked", emptyList<Long>(), found.get().revoked)
            assertEquals("the key stays noted", listOf(45L), servers.get(s.id)!!.unrevoked.map { it.id })
            assertTrue("the stop is logged as after Exit, never as a class name: $logged", logged.none { it.contains("StoppedIO") } && logged.any { it.contains("after Exit") })
        }
    }

    @Test
    fun aCheckThatTheListsExitStoppedLearnsNoKeyIdOfTheLogin() {
        // AP MobileApp D134-A: learnKeyId writes the login; after the Exit it writes nothing (a guard: D133-A's test of
        // the answer after the Exit passed this on origin/main already)
        FakeServer().use { fake ->
            val servers = ServerStore(File(tmp.root, "servers.json"))
            val s = servers.save(org.json.JSONObject().put("name", "Home").put("node", "node-a").put("lan", fake.base))
            logins.put(s.id, kept(0))
            val exited = AtomicBoolean(false)
            val st = Sessions(keeper, logins, api, { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, null, logged::add, Checks(), exited::get, contact = { true })
            st.put(s, "session-anna-fp", fake.base)
            fake.onRequest = { r -> if (r == "GET /api/v1/me session-anna-fp") exited.set(true) }
            assertNull(st.look(s, fake.base).user)
            assertEquals("the login's key id not learnt", 0L, logins.get(s.id)!!.keyId)
        }
    }
}
