// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File
import java.io.IOException
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.CyclicBarrier
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * The sign-in by which the password confirms a new server's CA (AP AppPages
 * v2.2, Block 31; docs/app.md, "The password confirms the server"), against
 * the kit's TLS servers: what each received, and what the store holds.
 */
class SignInTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val box = TestCerts.box()
    private val other = TestCerts.box("deadbeef")
    private val vector = TestCerts.vector("internal/store/testdata/server_check_vector.json")
    private val ke3 = vector.getString("ke3")
    private val ke3Bytes = Base64.getUrlDecoder().decode(ke3)
    private val node = vector.getString("node_id")
    private val ke2 = "Az09-_x".repeat(61) // 427 characters, as the server's
    private val sites = mutableListOf<TlsSite>()
    private val vouched = Collections.synchronizedSet(mutableSetOf<X509Certificate>())
    private val system = Prober.SystemTrust { chain, _, _ -> if (chain[0] !in vouched) throw CertificateException("not trusted") }
    private val proven = Proven()
    private val api = ServerApi("Massimo/test", system, proven = proven)

    // Tokens kept in the clear: the seal is TokenStore's and tested there.
    private val clear = object : Sealer {
        override fun seal(plain: ByteArray, aad: ByteArray): ByteArray = plain.copyOf()

        override fun open(sealed: ByteArray, aad: ByteArray): ByteArray = sealed.copyOf()
    }
    private val file by lazy { File(tmp.root, "servers.json") }
    private val store by lazy { ServerStore(file) }
    private val sessions by lazy {
        Sessions(
            SessionKeeper(TokenStore(File(tmp.root, "tokens.json"), clear)), LoginStore(File(tmp.root, "logins.json")), api,
            { urls, _ -> urls.map { ProbeResult(it, ok = false) } }, null, {}, contact = { true },
        )
    }
    private var clock = 0L
    private val signIn by lazy { SignIn(api, store, sessions, proven, nanos = { clock }) }

    // what the fake's login/start answers: the server check of the CA [checkCa] and the node [checkNode]
    private var checkCa = box.ca
    private var checkNode = node
    private var change: (JSONObject) -> Unit = {}
    private var finish: Pair<Int, String> = 200 to """{"token":"session-1"}"""

    // the store as it was when a KE3 other than the drop's arrived
    private var savedAtKe3: List<Server>? = null

    // server is a box's: the leaf [by] signs, the sign-in's routes and the session's.
    private fun server(leaf: TestCerts.Made = TestCerts.leaf(box), ca: TestCerts.Made? = box, host: String = "127.0.0.1"): TlsSite {
        val site = TlsSite(leaf, ca, host, box, node).also(sites::add)
        site.routes["/api/v1/login/start"] = {
            val o = JSONObject().put("login", "login-1").put("ke2", ke2).put("ksf", "m=19456,t=2,p=1")
                .put("node_id", checkNode).put("check", SignIn.serverCheck(ke3Bytes, checkNode, checkCa))
            change(o)
            site.send(it, 200, o.toString())
        }
        site.routes["/api/v1/login/finish"] = {
            val got = JSONObject(it.requestBody.readBytes().toString(Charsets.UTF_8)).getString("ke3")
            if (got == SignIn.NO_KE3) {
                site.send(it, 401, """{"error":"wrong user or password","code":"login_wrong"}""")
            } else {
                savedAtKe3 = ServerStore(file).list()
                site.send(it, finish.first, finish.second)
            }
        }
        site.routes["/api/v1/me"] = { site.send(it, 200, """{"user":{"name":"anna"}}""") }
        return site
    }

    @After
    fun stop() = sites.forEach { it.stop() }

    private fun start(site: TlsSite, announced: String = "", ca: String = "") = signIn.start(site.base, "anna", "ke1-x", announced, ca)

    private fun finish(handle: String, addresses: List<String> = emptyList()) = signIn.finish(handle, ke3, "Home", addresses)

    private fun code(block: () -> Unit): String {
        val e = assertThrows(Exception::class.java) { block() }
        return when (e) {
            is Told -> e.code
            is BridgeException -> e.code
            else -> throw AssertionError("not a code of the page's: $e", e)
        }
    }

    // finishes are the KE3 the server received, in order.
    private fun finishes(site: TlsSite) = synchronized(site.seen) {
        site.seen.filter { it.path == "/api/v1/login/finish" }.map { JSONObject(it.body).getString("ke3") }
    }

    // refused holds that the server got the drop's KE3 alone and nothing of the right one anywhere, and that nothing is kept.
    private fun refused(site: TlsSite, kept: Int = 0) {
        assertEquals(listOf(SignIn.NO_KE3), finishes(site))
        assertFalse("KE3 went out", synchronized(site.seen) { site.seen.any { ke3 in it.body || ke3 in it.headers.values.joinToString() } })
        assertEquals(kept, ServerStore(file).list().size)
    }

    @Test
    fun theCheckIsTheServersVector() {
        val key = vector.getString("key_hex").chunked(2).map { it.toInt(16).toByte() }.toByteArray()
        assertEquals(vector.getString("check"), SignIn.serverCheck(key, node, vector.getString("ca_key")))
        assertEquals(vector.getString("ke3"), Base64.getUrlEncoder().withoutPadding().encodeToString(key))
        assertEquals("the key as the app writes it", vector.getString("ca_key"), CaTrust.canonical(vector.getString("ca_key")))
        assertEquals("A".repeat(86), SignIn.NO_KE3)
    }

    @Test
    fun aRightServerIsSavedWithItsPinBeforeKe3() {
        val site = server()
        val started = start(site, node, CaTrust.fingerprintOf(box.ca))
        assertEquals(ke2 to "m=19456,t=2,p=1", started.ke2 to started.ksf)
        val asked = JSONObject(site.seen.single().body)
        assertEquals(listOf("anna", "ke1-x", 2), listOf(asked.getString("user"), asked.getString("ke1"), asked.length()))
        val done = finish(started.handle, listOf("http://plain.example.invalid/", "https://away.example.invalid/", site.base))
        assertEquals("anna", done.user)
        assertEquals(listOf(ke3), finishes(site))
        val saved = ServerStore(file).list().single()
        assertEquals(listOf(saved), savedAtKe3)
        assertEquals(box.ca to site.fp, saved.ca to saved.fp)
        assertEquals("Home" to node, saved.name to saved.node)
        assertEquals("the address signed in at, then the link's; no plain one", site.base to "https://away.example.invalid/", saved.lan to saved.remote)
        assertEquals("session-1", sessions.held(saved))
        assertFalse("kept in the clear nowhere else", "session-1" in file.readText())
        assertEquals("expired: the handle is good once", SignIn.EXPIRED, code { finish(started.handle) })
        assertEquals(listOf(ke3), finishes(site))
    }

    @Test
    fun aCheckThatDoesNotHoldEndsIt() {
        val cases = listOf<Triple<String, String, () -> Unit>>(
            Triple("another CA's", SignIn.CHECK_FAILED, { checkCa = other.ca }),
            Triple("wrong", SignIn.CHECK_FAILED, { change = { it.put("check", SignIn.serverCheck(ByteArray(64), node, box.ca)) } }),
            Triple("no check", SignIn.CHECK_FAILED, { change = { it.remove("check") } }),
            Triple("no node", SignIn.CHECK_FAILED, { change = { it.remove("node_id") } }),
            Triple("another node than announced", SignIn.OTHER_SERVER, { checkNode = "another" }),
            Triple("no node's form", SignIn.OTHER_SERVER, { checkNode = "a node" }),
        )
        for ((what, want, set) in cases) {
            checkCa = box.ca
            checkNode = node
            change = {}
            set()
            val site = server()
            val handle = start(site, node).handle
            assertEquals(what, want, code { finish(handle) })
            refused(site)
        }
    }

    @Test
    fun healthzNamesTheSameNodeAndAListedOneStays() {
        val site = server()
        site.routes["/healthz"] = { site.send(it, 200, """{"ok":true,"node_id":"another"}""") }
        val handle = start(site).handle
        assertEquals(SignIn.OTHER_SERVER, code { finish(handle) })
        refused(site)

        val kept = store.save(JSONObject().put("name", "Old").put("node", node).put("remote", "https://old.example.invalid/"))
        val listed = server()
        val again = start(listed).handle
        val refusal = assertThrows(Told::class.java) { finish(again) }
        assertEquals(SignIn.LISTED, refusal.code)
        assertEquals("the saved server is named", kept.id, refusal.params?.getString("id"))
        refused(listed, kept = 1)
        assertEquals("left as it is", kept, store.list().single())
    }

    @Test
    fun aStoreThatCannotBeWrittenKeepsNothingAndSendsNoKe3() {
        val site = server()
        val handle = start(site).handle
        File(file.path + ".new").mkdirs()
        val why = assertThrows(IOException::class.java) { File(file.path + ".new").writeText("") }.message
        val e = assertThrows(Told::class.java) { finish(handle) }
        assertEquals(why to SignIn.SAVE_FAILED, e.message to e.code)
        assertEquals(emptyList<Server>(), store.list())
        refused(site)
    }

    @Test
    fun ke3GoesOverThePinAlone() {
        val site = server()
        val healthz = site.routes.getValue("/healthz")
        // another host takes the address once the server is proven and saved
        site.routes["/healthz"] = {
            site.presents(TestCerts.leaf(other), other)
            healthz(it)
        }
        val done = finish(start(site).handle)
        assertNull(done.user)
        assertNull(done.step)
        assertEquals(emptyList<String>(), finishes(site))
        assertEquals("saved and pinned all the same", box.ca, store.list().single().ca)
    }

    @Test
    fun aFailedSignInLeavesTheServerSaved() {
        finish = 401 to """{"error":"words of the server","code":"login_wrong"}"""
        val site = server()
        val done = finish(start(site).handle)
        assertNull(done.user)
        assertNull(done.step)
        assertEquals(box.ca, done.server.ca)
        assertNull(sessions.held(done.server))
    }

    @Test
    fun aPendingSecondStepIsAnsweredByItsCode() {
        finish = 200 to """{"second":"totp","pending":"pending-1","expires_at":"2026-12-23T12:00:00Z","recovery_left":2,"secret":"not for the page"}"""
        val site = server()
        site.routes["/api/v1/login/second"] = { site.send(it, 200, """{"token":"session-2"}""") }
        val done = finish(start(site).handle)
        assertNull(done.user)
        val step = done.step!!
        assertEquals("pending-1", step.getString("pending"))
        assertFalse(step.has("secret"))
        assertNull(sessions.held(done.server))
        val signed = signIn.second(done.server, site.base, "pending-1", "123456")
        assertEquals("session-2", sessions.held(done.server))
        assertEquals("anna", signed.user)
    }

    @Test
    fun noByteGoesToAServerWithoutTheBoxCaThatSignedIt() {
        val fingerprint = CaTrust.fingerprintOf(box.ca)
        val self = TestCerts.selfSigned()
        val cases = listOf(
            Triple("no CA in the chain", SignIn.NO_BOX_CA, server(self, null) to ""),
            // a relay that shows the real CA's certificate beside a leaf of its own
            Triple("the real CA, another's leaf", SignIn.NO_BOX_CA, server(TestCerts.leaf(other), box) to ""),
            Triple("the same, the link's CA named", SignIn.NO_BOX_CA, server(TestCerts.leaf(other), box) to fingerprint),
            Triple("another CA than the link's", SignIn.CA_OTHER, server(TestCerts.leaf(other), other) to fingerprint),
            Triple("out of its dates", SignIn.CERT_DATES, server(TestCerts.leaf(box, from = -10, until = -1)) to ""),
        )
        for ((what, want, at) in cases) {
            assertEquals(what, want, code { start(at.first, ca = at.second) })
            assertEquals(what, emptyList<String>(), at.first.paths())
        }
        assertThrows(BridgeException::class.java) { signIn.start("http://127.0.0.1:1/", "anna", "ke1-x", "", "") }
    }

    @Test
    fun aPublicCertificateOnlyWhereLinkKeyProvedIt() {
        val fingerprint = CaTrust.fingerprintOf(box.ca)
        val site = server(TestCerts.selfSigned("proxy"), null, "localhost")
        vouched.add(site.leaf!!.cert)
        site.answers()
        assertEquals("not proven", SignIn.NO_BOX_CA, code { start(site, node, fingerprint) })
        assertEquals(emptyList<String>(), site.paths())

        // proven at another address of the server alone
        val elsewhere = server(TestCerts.selfSigned("proxy"), null, "localhost")
        vouched.add(elsewhere.leaf!!.cert)
        elsewhere.answers()
        assertTrue(LinkKey(api::linkKey, proven).ask(elsewhere.base, node, fingerprint))
        assertEquals("proven elsewhere", SignIn.NO_BOX_CA, code { start(site, node, fingerprint) })
        assertEquals(emptyList<String>(), site.paths())

        assertTrue(LinkKey(api::linkKey, proven).ask(site.base, node, fingerprint))
        val done = finish(start(site, node, fingerprint).handle)
        assertEquals("anna", done.user)
        assertEquals(listOf(ke3), finishes(site))
        assertEquals(box.ca to "", done.server.ca to done.server.fp)
        assertNull("the proof is spent with the save", proven.linkedAt(node, fingerprint, site.base))
    }

    @Test
    fun aPublicCertificatesCheckIsOfTheLinkedKey() {
        val fingerprint = CaTrust.fingerprintOf(box.ca)
        val site = server(TestCerts.selfSigned("proxy"), null, "localhost")
        vouched.add(site.leaf!!.cert)
        site.answers()
        assertTrue(LinkKey(api::linkKey, proven).ask(site.base, node, fingerprint))
        checkCa = other.ca
        val handle = start(site, node, fingerprint).handle
        assertEquals(SignIn.CHECK_FAILED, code { finish(handle) })
        refused(site)
    }

    // The phone's own server is trusted by the key the add-on names, never by what its handshake shows: another CA's
    // handshake is refused with nothing sent, a link that names another key too, and no key is no sign-in at all.
    @Test
    fun thePhonesOwnAddressIsSignedInByTheAddonsKeyAlone() {
        val site = server()
        fun own(key: String, link: String = "") = code {
            SignIn(api, store, sessions, proven, nanos = { clock }, phoneCa = { key }).start(site.base, "anna", "ke1-x", "", link)
        }
        assertEquals("another CA than the add-on's", SignIn.UNREACHED, own(other.ca))
        // the app may ask for the signed answer, which carries no name; the sign-in's start is not sent
        assertTrue(site.paths().toString(), "/api/v1/login/start" !in site.paths())
        assertEquals("no key said", SignIn.UNREACHED, own(""))
        assertEquals("a link of another key", SignIn.CA_OTHER, own(box.ca, CaTrust.fingerprintOf(other.ca)))
        assertTrue(site.paths().toString(), "/api/v1/login/start" !in site.paths())

        val with = SignIn(api, store, sessions, proven, nanos = { clock }, phoneCa = { box.ca })
        val done = with.finish(with.start(site.base, "anna", "ke1-x", "", "").handle, ke3, "This phone", emptyList())
        assertEquals("anna", done.user)
        assertEquals(box.ca, ServerStore(file).list().single().ca)
    }

    @Test
    fun aRefusalOfTheServerIsAFixedCode() {
        val site = server()
        val elsewhere = server()
        val cases = listOf(429 to SignIn.BUSY, 409 to SignIn.NO_USERS, 500 to SignIn.UNREACHED, 401 to SignIn.UNREACHED)
        for ((status, want) in cases) {
            site.routes["/api/v1/login/start"] = { site.send(it, status, """{"error":"words of the server","code":"x"}""") }
            val e = assertThrows(Told::class.java) { start(site) }
            assertEquals(want to want, e.code to e.message)
        }
        site.redirect("/api/v1/login/start", 307, elsewhere.base + "api/v1/login/start")
        assertEquals(SignIn.UNREACHED, code { start(site) })
        assertEquals("no redirect followed", emptyList<String>(), elsewhere.paths())
    }

    // trickled makes the finish of [site] answer a byte at a time until [over], far beyond any wait of the product's: it
    // counts down [done] as its answer ends, so that a test sees whether a call came back before it.
    private fun trickled(site: TlsSite, over: CountDownLatch, done: CountDownLatch) {
        site.routes["/api/v1/login/finish"] = { e ->
            e.responseHeaders.add("Connection", "close")
            e.sendResponseHeaders(401, 0)
            try {
                val end = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(HeldAnswer.CEILING_MS)
                while (System.nanoTime() < end && !over.await(500, TimeUnit.MILLISECONDS)) {
                    e.responseBody.write(' '.code)
                    e.responseBody.flush()
                }
                e.responseBody.close()
            } finally {
                done.countDown()
            }
        }
    }

    @Test
    fun aTrickledDropHoldsNothingBack() {
        val over = CountDownLatch(1)
        val answered = List(3) { CountDownLatch(1) }
        try {
            // the warning comes while the server still answers the drop
            checkCa = other.ca
            val site = server()
            trickled(site, over, answered[0])
            val handle = start(site).handle
            assertEquals(SignIn.CHECK_FAILED, code { finish(handle) })
            assertEquals(1L, answered[0].count)

            // and the next start does, where the one past its minute is dropped
            val old = server()
            trickled(old, over, answered[1])
            start(old)
            clock += TimeUnit.SECONDS.toNanos(SignIn.TTL_S)
            val next = server()
            trickled(next, over, answered[2])
            val again = start(next).handle
            assertEquals(1L, answered[1].count)
            signIn.drop(again)
            assertEquals(1L, answered[2].count)
        } finally {
            over.countDown()
        }
    }

    @Test
    fun aKe2OrKsfOfAnotherFormIsRefused() {
        val cases = listOf(
            "ksf" to "Call 0900 to unlock",
            "ksf" to "m=19456,t=2,p=1 and words",
            "ksf" to "m=123456789,t=2,p=1",
            "ksf" to "",
            "ke2" to "words to the page",
            "ke2" to ke2 + "A",
            "ke2" to ke2.dropLast(1),
            "ke2" to ke2.dropLast(1) + " ",
        )
        for ((field, value) in cases) {
            change = { it.put(field, value) }
            val site = server()
            val e = assertThrows(Told::class.java) { start(site) }
            assertEquals("$field=$value", SignIn.UNREACHED to SignIn.UNREACHED, e.code to e.message)
            assertEquals(listOf(SignIn.NO_KE3), finishes(site))
        }
    }

    @Test
    fun aLeafRenewedBetweenStartAndFinishStillSignsIn() {
        val site = server()
        val first = site.fp
        val handle = start(site).handle
        site.presents(TestCerts.leaf(box), box)
        val done = finish(handle)
        assertEquals("anna", done.user)
        assertEquals("the certificate of the start", first, done.server.fp)
        assertEquals(box.ca, done.server.ca)
    }

    @Test
    fun twoFinishesAtOnceSendOneKe3() {
        val site = server()
        val handle = start(site).handle
        val pool = Executors.newFixedThreadPool(2)
        try {
            val both = CyclicBarrier(2)
            val answers = List(2) {
                pool.submit<String> {
                    both.await(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS)
                    try {
                        finish(handle).user
                    } catch (e: Told) {
                        e.code
                    }
                }
            }.map { it.get(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS) }
            assertEquals(listOf("anna", SignIn.EXPIRED), answers.sorted())
        } finally {
            pool.shutdownNow()
        }
        assertEquals(listOf(ke3), finishes(site))
        assertEquals(1, store.list().size)
    }

    // during runs [act] on a sign-in's handle while its finish asks /healthz, and answers what the finish came to.
    private fun during(site: TlsSite, act: (String) -> Unit): SignIn.Done {
        val healthz = site.routes.getValue("/healthz")
        val asked = CountDownLatch(1)
        val go = HeldAnswer(Unit)
        site.routes["/healthz"] = {
            asked.countDown()
            go.answer()
            healthz(it)
        }
        val handle = start(site).handle
        val pool = Executors.newSingleThreadExecutor()
        try {
            val done = pool.submit<SignIn.Done> { finish(handle) }
            assertTrue(asked.await(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS))
            act(handle)
            go.letGo()
            return done.get(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS)
        } finally {
            pool.shutdownNow()
        }
    }

    @Test
    fun aDropOrAReloadDuringAFinishStopsNothing() {
        val acts = listOf<Pair<String, (String) -> Unit>>("a drop" to { signIn.drop(it) }, "a reload" to { signIn.dropAll()() })
        for ((what, act) in acts) {
            val site = server()
            assertEquals(what, "anna", during(site, act).user)
            assertEquals(what, listOf(ke3), finishes(site))
            store.list().forEach { store.remove(it.id) }
        }
    }

    @Test
    fun aServerRemovedWhileTheFinishRunsKeepsNoSession() {
        val site = server()
        site.routes["/api/v1/login/finish"] = { e ->
            store.list().forEach { store.remove(it.id) }
            site.send(e, 200, finish.second)
        }
        site.routes["/api/v1/logout"] = { site.send(it, 200, "{}") }
        val done = finish(start(site).handle)
        assertNull(done.user)
        assertNull(done.step)
        assertNull(sessions.held(done.server))
        assertEquals("ended at the server too", "Bearer session-1", site.seen.single { it.path == "/api/v1/logout" }.headers["authorization"])
    }

    @Test
    fun aSessionRefusedAtTheCheckIsAFailedSignIn() {
        val site = server()
        site.routes["/api/v1/me"] = { site.send(it, 401, "{}") }
        val done = finish(start(site).handle)
        assertNull(done.user)
        assertNull(done.step)
        assertNull(sessions.held(done.server))
        assertEquals("saved all the same", listOf(done.server), store.list())
    }

    @Test
    fun aDropSendsNoKe3OfThePasswords() {
        val site = server()
        val handle = start(site).handle
        signIn.drop("not the handle")
        assertEquals(emptyList<String>(), finishes(site))
        signIn.drop(handle)
        signIn.drop(handle)
        refused(site)
        assertEquals(SignIn.EXPIRED, code { finish(handle) })
        refused(site)
    }

    @Test
    fun aHandleIsGoodForAMinuteAndOneAtATime() {
        val site = server()
        val handle = start(site).handle
        assertEquals(SignIn.BUSY, code { start(site) })
        clock += TimeUnit.SECONDS.toNanos(SignIn.TTL_S)
        assertEquals(SignIn.EXPIRED, code { finish(handle) })
        refused(site)

        // one past its minute makes way for the next, and is dropped
        val next = server()
        start(next)
        clock += TimeUnit.SECONDS.toNanos(SignIn.TTL_S)
        start(next)
        assertEquals(listOf(SignIn.NO_KE3), finishes(next))
    }

    @Test
    fun thePageGoneDropsItAStartUnderWayToo() {
        val site = server()
        val handle = start(site).handle
        signIn.dropAll()()
        assertEquals(SignIn.EXPIRED, code { finish(handle) })
        refused(site)

        val slow = server()
        val asked = HeldAnswer(Unit)
        val arrived = CountDownLatch(1)
        val answer = slow.routes.getValue("/api/v1/login/start")
        slow.routes["/api/v1/login/start"] = {
            arrived.countDown()
            asked.answer()
            answer(it)
        }
        val pool = Executors.newSingleThreadExecutor()
        try {
            val first = pool.submit<String> { code { start(slow) } }
            assertTrue(arrived.await(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS))
            assertEquals("a second start while one runs", SignIn.BUSY, code { start(slow) })
            signIn.dropAll()()
            asked.letGo()
            assertEquals(SignIn.EXPIRED, first.get(HeldAnswer.CEILING_MS, TimeUnit.MILLISECONDS))
        } finally {
            pool.shutdownNow()
        }
        assertEquals(listOf(SignIn.NO_KE3), finishes(slow))
        assertNotNull(start(site).handle)
    }
}
