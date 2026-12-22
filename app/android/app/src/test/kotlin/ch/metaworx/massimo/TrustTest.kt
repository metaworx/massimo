// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import com.sun.net.httpserver.HttpsConfigurator
import com.sun.net.httpserver.HttpsServer
import org.json.JSONArray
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
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.SocketTimeoutException
import java.security.KeyPair
import java.security.KeyStore
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Collections
import java.util.Date
import java.util.concurrent.Executor
import javax.net.ssl.KeyManagerFactory
import javax.net.ssl.SSLContext

/**
 * What the app asks of an address before it sends anything it holds there
 * (AP ServerTrust, Block 7): the probe's and the requests' trust, the signed
 * answer, the hand-over, a new key and a redirect, against fake servers on
 * the loopback with certificates made here.
 */
class TrustTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val box = TestCerts.box()
    private val other = TestCerts.box("deadbeef")
    private val signer = TestCerts.proofCert(box)
    private val texts = Texts { id, _ -> "$id" }
    private val sites = mutableListOf<Site>()

    // the certificates the phone's own authorities vouch for in a test
    private val vouched = Collections.synchronizedSet(mutableSetOf<X509Certificate>())
    private val system = Prober.SystemTrust { chain, _, _ -> if (chain[0] !in vouched) throw CertificateException("not trusted") }

    private class Notes : Learnt {
        val got: MutableList<String> = Collections.synchronizedList(mutableListOf())

        override fun pinned(id: String, ca: String) {
            got.add("pinned $id $ca")
        }

        override fun newKey(id: String, ca: String) {
            got.add("newKey $id $ca")
        }

        override fun learned(id: String, node: String, base: String, ca: String): Boolean {
            got.add("learned $id $ca")
            return true
        }

        override fun answeredCert(id: String, origin: String) {
            got.add("cert $id $origin")
        }

        override fun moved(id: String, from: String, to: String, permanent: Boolean) {
            got.add("moved $id $from $to $permanent")
        }
    }

    private val notes = Notes()

    private class Seen(val path: String, val headers: Map<String, String>)

    // Site is a server on the loopback, over TLS with [leaf] and the CA after
    // it in the chain, or over plain HTTP without one.
    private inner class Site(val leaf: TestCerts.Made?, ca: TestCerts.Made? = box, host: String = "127.0.0.1") {
        val seen: MutableList<Seen> = Collections.synchronizedList(mutableListOf())
        val routes = mutableMapOf<String, (HttpExchange) -> Unit>()
        private val server: HttpServer
        val base: String
        val origin: String get() = base.removeSuffix("/")
        val fp: String get() = Fingerprint.of(leaf!!.cert.encoded)

        init {
            val address = InetSocketAddress(InetAddress.getByName("127.0.0.1"), 0)
            server = if (leaf == null) {
                HttpServer.create(address, 0)
            } else {
                val store = KeyStore.getInstance("PKCS12").apply { load(null, null) }
                val chain = listOfNotNull(leaf.cert, ca?.cert).toTypedArray<java.security.cert.Certificate>()
                store.setKeyEntry("server", leaf.key, PASSWORD, chain)
                val keys = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm()).apply { init(store, PASSWORD) }
                HttpsServer.create(address, 0).apply {
                    httpsConfigurator = HttpsConfigurator(SSLContext.getInstance("TLS").apply { init(keys.keyManagers, null, null) })
                }
            }
            server.createContext("/") { e ->
                val path = e.requestURI.path
                seen.add(Seen(path, e.requestHeaders.entries.associate { it.key.lowercase() to it.value.joinToString(",") }))
                val route = routes[path]
                if (route == null) send(e, 404, "{}") else route(e)
            }
            server.start()
            base = "${if (leaf == null) "http" else "https"}://$host:${server.address.port}/"
            routes["/healthz"] = { send(it, 200, JSONObject().put("ok", true).put("node_id", NODE).toString()) }
            sites.add(this)
        }

        fun send(e: HttpExchange, status: Int, body: String) {
            val bytes = body.toByteArray()
            e.responseHeaders.add("Connection", "close")
            e.sendResponseHeaders(status, bytes.size.toLong())
            e.responseBody.use { it.write(bytes) }
        }

        fun redirect(path: String, status: Int, to: String) {
            routes[path] = { e ->
                e.responseHeaders.add("Location", to)
                send(e, status, "")
            }
        }

        // answers gives the signed answer naming [kind]: the certificate shown, or the origin asked
        // [key] is the CA's public key the answer carries, "" for an older server's answer without one
        fun answers(kind: String = "cert", node: String = NODE, by: TestCerts.Made = signer, key: String = box.ca) {
            routes["/api/v1/server-proof"] = { e ->
                val asked = JSONObject(e.requestBody.readBytes().toString(Charsets.UTF_8))
                val value = if (kind == "cert") fp else asked.getString("origin")
                val answer = TestCerts.answer(by, asked, node, kind, value)
                send(e, 200, (if (key.isEmpty()) answer else answer.put("ca_key", key)).toString())
            }
        }

        fun states(vararg statements: JSONObject) {
            routes["/api/v1/key-statements"] = { send(it, 200, JSONObject().put("statements", JSONArray(statements.toList())).toString()) }
        }

        fun paths(): List<String> = synchronized(seen) { seen.map { it.path } }

        fun sent(header: String): Boolean = synchronized(seen) { seen.any { header in it.headers } }

        fun stop() = server.stop(0)
    }

    @After
    fun stop() = sites.forEach { it.stop() }

    private fun prober(proven: Proven = Proven()) = Prober("Massimo/test", texts, system, proven = proven, learnt = notes)

    private fun api(proven: Proven = Proven()) = ServerApi("Massimo/test", system, proven = proven, learnt = notes)

    private fun probe(site: Site, pin: Pin?, with: Prober = prober()) = with.probe(listOf(site.base), pin).single()

    private fun caPin(ca: TestCerts.Made = box) = Pin(fp = "SHA256:" + "AB:".repeat(31) + "AB", ca = ca.ca, node = NODE, id = "s1")

    @Test
    fun aServerUnderItsCaIsReadAtOnce() {
        val site = Site(TestCerts.leaf(box))
        val r = probe(site, caPin())
        assertTrue(r.error, r.ok)
        assertEquals(box.ca, r.tls!!.caKey)
        assertEquals(listOf("/healthz"), site.paths())
    }

    @Test
    fun anotherCasServerIsReadNothingOf() {
        val site = Site(TestCerts.leaf(other), other)
        val r = probe(site, caPin())
        assertFalse(r.ok)
        assertFalse("the user may be asked", r.tls!!.trusted)
        assertEquals(other.ca, r.tls!!.caKey)
        assertFalse("healthz is not read", "/healthz" in site.paths())
        assertFalse(site.sent("authorization"))
    }

    @Test
    fun aProxiedAddressIsProvenByTheSignedAnswer() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        site.answers()
        val p = prober()
        val r = probe(site, caPin(), p)
        assertTrue(r.error, r.ok)
        val asked = site.seen.first { it.path == "/api/v1/server-proof" }
        // the server's cross-origin protection refuses a request with these that a proxy passed on under another Host
        assertFalse("origin" in asked.headers)
        assertFalse("sec-fetch-site" in asked.headers)
        assertFalse("authorization" in asked.headers)
        assertEquals("Massimo/test", asked.headers["user-agent"])
        assertTrue(notes.got.contains("cert s1 ${site.origin}"))
        site.seen.clear()
        assertTrue(probe(site, caPin(), p).ok)
        assertEquals("the proof is kept while the app runs", listOf("/healthz"), site.paths())
    }

    @Test
    fun aCertificateTheSystemTrustsDoesNotProveTheServer() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        for (answer in listOf<() -> Unit>({ }, { site.answers(node = "another") }, { site.answers(by = TestCerts.proofCert(other)) })) {
            answer()
            val r = probe(site, caPin())
            assertFalse(r.ok)
            assertEquals("", r.node)
            assertEquals("${R.string.err_unproven_learned}", r.error)
            assertTrue("no trust question of a certificate the phone trusts", r.tls!!.trusted)
        }
    }

    @Test
    fun anOriginAnswerCountsWithTheSystemsAuthorityAloneAndNeverAfterACert() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        site.answers("origin")
        assertFalse("a certificate no authority vouches for", probe(site, caPin()).ok)
        vouched.add(site.leaf!!.cert)
        assertTrue(probe(site, caPin()).ok)
        // an address that named its certificate once, this run or before, never falls back to naming itself
        val named = Proven()
        site.answers("cert")
        assertTrue(probe(site, caPin(), prober(named)).ok)
        site.answers("origin")
        assertFalse(probe(site, caPin().copy(certAt = setOf(site.origin))).ok)
        assertThrows(Unproven::class.java) { Asker("Massimo/test", system, named, notes, 4000).answer(site.base, caPin()) }
    }

    @Test
    fun theHandOverPinsTheCaWithoutAQuestion() {
        val old = TestCerts.selfSigned()
        val oldFp = Fingerprint.of(old.cert.encoded)
        val site = Site(TestCerts.leaf(box))
        site.states(TestCerts.statement("certificate", NODE, oldFp, box, old))
        val pin = Pin(fp = oldFp, node = NODE, id = "s1")
        val r = probe(site, pin)
        assertTrue(r.error, r.ok)
        assertEquals(listOf("pinned s1 ${box.ca}"), notes.got)
        assertFalse(site.sent("authorization"))
    }

    @Test
    fun aStatementThatDoesNotHoldAsksTheTrustQuestion() {
        val old = TestCerts.selfSigned()
        val oldFp = Fingerprint.of(old.cert.encoded)
        val site = Site(TestCerts.leaf(box))
        for (statement in listOf(
            TestCerts.statement("certificate", "another", oldFp, box, old),
            TestCerts.statement("certificate", NODE, oldFp, box, TestCerts.selfSigned()),
            // the connection shows a certificate of another CA than the one named
            TestCerts.statement("certificate", NODE, oldFp, other, old),
        )) {
            site.states(statement)
            val r = probe(site, Pin(fp = oldFp, node = NODE, id = "s1"))
            assertFalse(r.ok)
            assertFalse(r.tls!!.trusted)
        }
        // and none is followed for a server that has a CA pinned
        site.states(TestCerts.statement("certificate", NODE, oldFp, box, old))
        assertFalse(probe(site, Pin(fp = oldFp, ca = other.ca, node = NODE, id = "s1")).ok)
        assertEquals(emptyList<String>(), notes.got)
    }

    @Test
    fun aCaSignedCertificatesKeyHandsNothingOver() {
        // the key of a server certificate, long past its end, signs no hand-over to another CA
        for (stolen in listOf(TestCerts.leaf(box, from = -60, until = -30), TestCerts.leaf(box))) {
            val fp = Fingerprint.of(stolen.cert.encoded)
            val site = Site(TestCerts.leaf(other), other)
            site.states(TestCerts.statement("certificate", NODE, fp, other, stolen))
            val r = probe(site, Pin(fp = fp, node = NODE, id = "s1"))
            assertFalse(r.ok)
            assertFalse(r.tls!!.trusted)
            assertEquals(emptyList<String>(), notes.got)
        }
    }

    @Test
    fun aCaOfThePinnedCertificatesOwnKeyIsPinnedNever() {
        val old = TestCerts.selfSigned("Massimo box CA 0badcafe")
        val itsOwn = TestCerts.box(keys = KeyPair(old.cert.publicKey, old.key))
        val site = Site(old, itsOwn)
        assertTrue(probe(site, Pin(fp = site.fp, node = NODE, id = "s1")).ok)
        assertEquals(emptyList<String>(), notes.got)
    }

    @Test
    fun aCertificateOfTheCaOutsideItsDatesIsAnErrorWithTheDates() {
        val expired = TestCerts.leaf(box, from = -30, until = -1)
        val site = Site(expired)
        site.answers()
        val said = mutableListOf<List<Any>>()
        val prober = Prober("Massimo/test", { id, args -> said.add(args.toList()); "$id" }, system, proven = Proven(), learnt = notes)
        val r = probe(site, caPin(), prober)
        assertFalse(r.ok)
        assertTrue("no trust question: trusting cannot help", r.tls!!.trusted)
        assertEquals("${R.string.err_cert_dates}", r.error)
        assertEquals("from, to and the phone's clock", 3, said.single().size)
        assertEquals("nothing asked of it", emptyList<String>(), site.paths())
    }

    @Test
    fun aTrustTakesNoCasPlaceForACertificateThatCaSigned() {
        val expired = TestCerts.leaf(box, from = -30, until = -1)
        val site = Site(expired)
        val proven = Proven()
        assertFalse(probe(site, caPin(), prober(proven)).ok)
        val store = ServerStore(File(tmp.root, "kept.json"))
        val s = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", site.base))
        store.trust(s.id, Fingerprint.of(byteArrayOf(1)))
        store.pinned(s.id, box.ca)
        val before = store.get(s.id)!!
        val seen = proven.candidate(site.fp)!!
        store.trust(s.id, site.fp, seen.ca, seen.follow, leaf = seen.leaf)
        assertEquals("nothing changes", before, store.get(s.id))
        // one the CA did not sign takes no place of it, whatever the user says (D39-D)
        caKept { store.trust(s.id, Fingerprint.of(TestCerts.selfSigned().cert.encoded), leaf = TestCerts.selfSigned().cert) }
        assertEquals("nothing changes", before, store.get(s.id))
    }

    @Test
    fun onlyARedirectThatMayBeSavedSaysSo() {
        val target = Site(TestCerts.leaf(box))
        val from = Site(TestCerts.leaf(box))
        vouched.add(target.leaf!!.cert)
        vouched.add(from.leaf!!.cert)
        for ((status, forGood) in listOf(301 to true, 302 to false)) {
            from.redirect("/healthz", status, "${target.base}healthz")
            val r = probe(from, null)
            assertTrue(r.error, r.ok)
            assertEquals(forGood, r.movedForGood)
            assertEquals(forGood, r.toJson().getBoolean("moved_for_good"))
        }
        val plain = Site(null)
        plain.redirect("/healthz", 301, "${target.base}healthz")
        assertFalse("over plain HTTP", probe(plain, null).movedForGood)
    }

    @Test
    fun theOldCertificateIsRefusedAfterAHandOver() {
        val old = TestCerts.selfSigned()
        val before = Site(old, null)
        val now = Site(TestCerts.leaf(box))
        now.states(TestCerts.statement("certificate", NODE, before.fp, box, old))
        now.signedIn()
        val store = ServerStore(File(tmp.root, "handed.json"))
        val saved = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", now.base))
        store.trust(saved.id, before.fp)
        assertTrue(probe(before, store.get(saved.id)!!.pin).ok)

        assertTrue(probe(now, store.get(saved.id)!!.pin, Prober("Massimo/test", texts, system, learnt = store)).ok)
        before.seen.clear()
        val r = probe(before, store.get(saved.id)!!.pin)
        assertFalse("the pinned certificate counts for nothing", r.ok)
        assertFalse(r.tls!!.trusted)
        assertThrows(IOException::class.java) { api().me(before.base, store.get(saved.id)!!.pin, "session-1") }
        assertFalse(before.sent("authorization"))
    }

    private val plain = object : Sealer {
        override fun seal(plain: ByteArray, aad: ByteArray): ByteArray = plain.copyOf()

        override fun open(sealed: ByteArray, aad: ByteArray): ByteArray = sealed.copyOf()
    }

    // Phone is what the app holds of one server whose pinned certificate the
    // box's CA has taken the place of, hand-over statement and all: the first
    // probe of a run pins the CA, and what was read before it is out of date.
    private inner class Phone(name: String) {
        private val old = TestCerts.selfSigned()
        val site = Site(TestCerts.leaf(box))
        val fp = Fingerprint.of(old.cert.encoded)
        val store = ServerStore(File(tmp.root, "$name-servers.json"))
        val gone = GoneStore(File(tmp.root, "$name-gone.json"))
        private val logins = LoginStore(File(tmp.root, "$name-logins.json"))
        private val learnt = object : Learnt by store {
            override fun pinned(id: String, ca: String) {
                store.pinned(id, ca)
                gone.pinned(id, ca)
            }
        }
        val api = ServerApi("Massimo/test", system, learnt = learnt)
        val prober = Prober("Massimo/test", texts, system, learnt = learnt)
        val left = KeysLeft(store, logins, api, {})
        val sessions = Sessions(SessionKeeper(TokenStore(File(tmp.root, "$name-tokens.json"), plain)), logins, api, prober::probe, left, {})
        val codes = Codes(store, gone, api, prober::probe, {})
        val revoker = Revoker(store, logins, sessions, left, prober::probe, Executor { it.run() }, codes, gone) { logins.forget(it) }
        val id: String

        init {
            site.states(TestCerts.statement("certificate", NODE, fp, box, old))
            site.routes["/api/v1/logout"] = { site.send(it, 200, "{}") }
            site.routes["/api/v1/users/anna/tokens"] = { site.send(it, 200, """[{"id":42,"kind":"api"}]""") }
            site.routes["/api/v1/users/anna/tokens/42"] = { site.send(it, 200, "{}") }
            site.routes["/api/v1/tokens/revoke"] = {
                it.sendResponseHeaders(204, -1)
                it.close()
            }
            site.signedIn()
            id = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", site.base)).id
            store.trust(id, fp)
        }

        fun record(): Server = store.get(id)!!

        fun keep() = logins.put(id, KeptLogin("anna", NODE, fp, byteArrayOf(1), byteArrayOf(2), 42))

        fun learn() {
            assertTrue(prober.probe(listOf(site.base), record().pin).single().ok)
            assertEquals(box.ca, record().ca)
        }

        fun asked(path: String) = path in site.paths()
    }

    private val noKey = Revoker.ByKey { _, _, then -> then(null) }

    @Test
    fun theSignOutOfAllGoesByTheRecordAsItIsAfterItsProbe() {
        val p = Phone("all")
        val before = p.record()
        p.sessions.put(before, "session-1")
        assertEquals(1, p.sessions.signOutAll(listOf(before)))
        assertTrue(p.asked("/api/v1/logout"))
    }

    @Test
    fun turnOffAndForgetAllGoByTheRecordAsItIsAfterTheirProbe() {
        for (all in listOf(false, true)) {
            val p = Phone("off-$all")
            p.keep()
            p.sessions.put(p.record(), "session-1")
            var went = ""
            if (all) {
                p.revoker.forgetAll(noKey) { went = it.revoked.joinToString() }
                assertEquals(p.id, went)
            } else {
                p.revoker.turnOff(p.id, "", noKey) { went = it.outcome.name }
                assertEquals("REVOKED", went)
            }
            assertTrue(p.asked("/api/v1/users/anna/tokens/42"))
        }
    }

    @Test
    fun removeSignsOutByTheRecordAsItIsAfterItsProbe() {
        val p = Phone("remove")
        p.sessions.put(p.record(), "session-1")
        var done = false
        p.revoker.remove(p.id, "", noKey) { done = it.isSuccess }
        assertTrue(done)
        assertTrue(p.asked("/api/v1/logout"))
    }

    @Test
    fun theKeysLeftGoByTheRecordAsItIsNow() {
        val p = Phone("left")
        val before = p.record()
        assertTrue(p.left.add(p.id, "anna", 42))
        p.learn()
        assertEquals(listOf(42L), p.left.revoke(before, p.site.base, "session-1", ServerApi.Me("anna", 0, 1)))
        // and at an address the record has learnt since it was read, a redirect's
        val to = p.site.base.replace("127.0.0.1", "localhost")
        p.store.moved(p.id, p.site.base, to, false)
        assertTrue(p.left.add(p.id, "anna", 42))
        assertEquals(listOf(42L), p.left.revoke(before, to, "session-1", ServerApi.Me("anna", 0, 1)))
    }

    @Test
    fun theRevokeCodesGoByTheRecordAsItIsAfterTheirProbe() {
        // the removed server's own probe, and that of a server of the list with its node
        for (listed in listOf(false, true)) {
            val p = Phone("codes-$listed")
            val code = RevokeCode.of("left there")
            if (listed) {
                p.gone.add(Server("gone", "Old", NODE, "", "https://127.0.0.1:1/", "", Server.ASK_START, false), listOf(GoneCode(code, false)))
            } else {
                p.gone.add(p.record(), listOf(GoneCode(code, false)))
                p.store.remove(p.id)
            }
            p.codes.postGone()
            assertTrue(p.asked("/api/v1/tokens/revoke"))
            assertEquals(emptyList<GoneServer>(), p.gone.list())
        }
    }

    @Test
    fun codesArePostedAtAnAddressTheRecordLearntSince() {
        val p = Phone("moved")
        p.learn()
        val before = p.record()
        val to = p.site.base.replace("127.0.0.1", "localhost")
        p.store.moved(p.id, p.site.base, to, false)
        assertTrue(p.store.leave(p.id, "anna", 42, RevokeCode.of("left there")))
        assertTrue(p.codes.post(before, to))
        assertTrue(p.asked("/api/v1/tokens/revoke"))
    }

    @Test
    fun thePinnedCertificateUnderTheBoxesCaPinsTheCa() {
        val site = Site(TestCerts.leaf(box))
        assertTrue(probe(site, Pin(fp = site.fp, node = NODE, id = "s1")).ok)
        assertEquals(listOf("pinned s1 ${box.ca}"), notes.got)
    }

    @Test
    fun aNewKeyIsFollowedByItsStatement() {
        val next = TestCerts.box("00000002")
        val site = Site(TestCerts.leaf(next), next)
        site.states(TestCerts.statement("ca", NODE, CaTrust.fingerprintOf(box.ca), next, box))
        val r = probe(site, caPin())
        assertTrue(r.error, r.ok)
        assertEquals(listOf("newKey s1 ${next.ca}"), notes.got)
    }

    @Test
    fun aRedirectIsFollowedToATargetThatPasses() {
        val target = Site(TestCerts.leaf(box))
        val from = Site(TestCerts.leaf(box))
        for ((status, permanent) in listOf(301 to true, 302 to false)) {
            notes.got.clear()
            from.redirect("/healthz", status, "${target.base}healthz")
            val r = probe(from, caPin())
            assertTrue(r.error, r.ok)
            assertEquals(from.base, r.url)
            assertEquals(target.base, r.movedTo)
            assertEquals(listOf("moved s1 ${from.base} ${target.base} $permanent"), notes.got)
        }
        // another host: the CA's certificate is the server's whatever name it is reached by
        notes.got.clear()
        val elsewhere = target.base.replace("127.0.0.1", "localhost")
        from.redirect("/healthz", 301, "${elsewhere}healthz")
        val moved = probe(from, caPin())
        assertTrue(moved.error, moved.ok)
        assertEquals(elsewhere, moved.movedTo)
        // another path of the same server
        notes.got.clear()
        from.redirect("/healthz", 301, "massimo/healthz")
        from.routes["/massimo/healthz"] = { from.send(it, 200, """{"ok":true,"node_id":"$NODE"}""") }
        assertEquals("${from.base}massimo/", probe(from, caPin()).movedTo)
    }

    @Test
    fun aRedirectOverPlainHttpMovesNoSavedAddress() {
        val target = Site(TestCerts.leaf(box))
        val from = Site(null)
        from.redirect("/healthz", 301, "${target.base}healthz")
        val r = probe(from, caPin())
        assertTrue(r.error, r.ok)
        assertEquals(listOf("moved s1 ${from.base} ${target.base} false"), notes.got)
    }

    @Test
    fun aRedirectNeverGoesToPlainHttpNorASixthTime() {
        val plain = Site(null)
        val from = Site(TestCerts.leaf(box))
        from.redirect("/healthz", 301, "${plain.base}healthz")
        assertEquals("${R.string.probe_redirect_plain}", probe(from, caPin()).error)
        assertEquals("nothing asked over plain HTTP", emptyList<String>(), plain.paths())

        from.redirect("/healthz", 302, "/1/healthz")
        for (i in 1..5) from.redirect("/$i/healthz", 302, "/${i + 1}/healthz")
        assertEquals("${R.string.probe_redirect_loop}", probe(from, caPin()).error)
        assertFalse("/6/healthz" in from.paths())
        from.routes["/5/healthz"] = { from.send(it, 200, """{"ok":true,"node_id":"$NODE"}""") }
        assertTrue("five in a row", probe(from, caPin()).ok)
        from.redirect("/healthz", 301, "/elsewhere")
        assertEquals("${R.string.probe_redirect_bad}", probe(from, caPin()).error)
    }

    @Test
    fun aRedirectsTargetThatDoesNotPassIsAFailureForAServerWithACa() {
        val target = Site(TestCerts.leaf(other), other)
        val from = Site(TestCerts.leaf(box))
        from.redirect("/healthz", 301, "${target.base}healthz")
        val r = probe(from, caPin())
        assertFalse(r.ok)
        assertTrue("no question: the CA stays", r.tls!!.trusted)
        assertEquals("${R.string.err_unproven_learned}", r.error)
        assertFalse("/healthz" in target.paths())
        assertEquals(emptyList<String>(), notes.got)
    }

    @Test
    fun aRedirectOfAServerWithoutACaAsksOnce() {
        val cert = TestCerts.selfSigned()
        val target = Site(cert, null)
        target.routes["/healthz"] = {
            target.send(it, 200, """{"ok":true,"node_id":"$NODE","app_contract":{"min":14},"features":{"vwt":"1.0"}}""")
        }
        val from = Site(cert, null)
        from.redirect("/healthz", 301, "${target.base}healthz")
        val pin = Pin(fp = from.fp, node = NODE, id = "s1")
        val proven = Proven()
        val asked = probe(from, pin, prober(proven))
        assertFalse(asked.ok)
        assertEquals("", asked.node)
        assertEquals(target.base, asked.movedTo)
        assertFalse(asked.tls!!.trusted)
        assertNull("a redirect not followed carries no eye", asked.passwordReveal)
        assertFalse(asked.toJson().has("password_reveal"))
        assertEquals("a redirect not followed carries no minimum", 0, asked.appMin)
        assertEquals(emptyMap<String, String>(), asked.features)
        assertFalse(asked.toJson().has("app_min"))
        assertFalse(asked.toJson().has("features"))
        assertEquals("what the user's trust takes", target.origin, proven.candidate(target.fp)!!.follow)
        assertEquals(emptyList<String>(), notes.got)

        val followed = probe(from, pin.copy(followed = mapOf(target.origin to target.fp)), prober(proven))
        assertTrue(followed.error, followed.ok)
        assertEquals("the target's own answer, which has no field", true, followed.passwordReveal)
        assertEquals(14, followed.appMin)
        assertEquals(mapOf("vwt" to "1.0"), followed.features)
        assertEquals("the saved address stays", listOf("moved s1 ${from.base} ${target.base} false"), notes.got)
        // a server not saved yet holds nothing to compare: any address's check
        assertTrue(probe(from, Pin(fp = from.fp)).ok)
    }

    @Test
    fun aRedirectsTargetPinsNoCaForTheAddressThatRedirects() {
        val cert = TestCerts.selfSigned()
        val target = Site(TestCerts.leaf(box))
        val from = Site(cert, null)
        from.redirect("/healthz", 301, "${target.base}healthz")
        val r = probe(from, Pin(fp = from.fp, node = NODE, id = "s1", followed = mapOf(target.origin to target.fp)))
        assertTrue(r.error, r.ok)
        assertEquals("no CA pinned by it", listOf("moved s1 ${from.base} ${target.base} false"), notes.got)

        val store = ServerStore(File(tmp.root, "followed.json"))
        val s = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", from.base))
        store.trust(s.id, from.fp)
        store.trust(s.id, target.fp, box.ca, target.origin)
        assertEquals("", store.get(s.id)!!.ca)
        assertEquals(from.fp, store.get(s.id)!!.fp)

        // a server the system alone vouched for keeps it so
        val public = store.save(JSONObject().put("name", "Public").put("node", NODE).put("remote", "https://old.example.invalid/"))
        store.trust(public.id, target.fp, box.ca, target.origin)
        assertEquals("", store.get(public.id)!!.fp)
        assertEquals("", store.get(public.id)!!.ca)
        assertEquals(mapOf(target.origin to target.fp), store.get(public.id)!!.followed)
        // one added at the target is pinned as any other
        val added = store.save(JSONObject().put("name", "Added").put("node", "$NODE-added").put("remote", target.base))
        store.trust(added.id, target.fp, box.ca, target.origin, added = true)
        assertEquals(target.fp, store.get(added.id)!!.fp)
        assertEquals(box.ca, store.get(added.id)!!.ca)
        // one added at the address typed, which redirects over plain HTTP, takes what was trusted at the target
        val typed = store.save(JSONObject().put("name", "Typed").put("node", "$NODE-typed").put("lan", "http://192.0.2.7/"))
        store.trust(typed.id, target.fp, box.ca, target.origin, added = true)
        assertEquals(box.ca, store.get(typed.id)!!.ca)
        assertEquals(mapOf(target.origin to target.fp), store.get(typed.id)!!.followed)
    }

    @Test
    fun aRequestWithABearerGoesToNoPlainAddressOfAServerWithACa() {
        val site = Site(null)
        assertThrows(Unproven::class.java) { api().me(site.base, caPin(), "session-1") }
        assertEquals(emptyList<String>(), site.paths())
        assertFalse(api().proves(site.base, caPin()))
        assertTrue("without a CA as before", api().proves(site.base, Pin()))
    }

    private fun Site.signedIn() {
        routes["/api/v1/me"] = { send(it, 200, """{"user":{"name":"anna"}}""") }
    }

    @Test
    fun aRequestAsksTheSignedAnswerFirst() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        site.signedIn()
        site.answers()
        val api = api()
        assertEquals("anna", api.me(site.base, caPin(), "session-1"))
        assertEquals("the bearer goes after the proof", listOf("/api/v1/server-proof", "/api/v1/me"), site.paths())
        assertTrue(api.proves(site.base, caPin()))
    }

    @Test
    fun nothingHeldGoesWhereTheAnswerDoesNotHold() {
        for (vouch in listOf(true, false)) {
            val site = Site(TestCerts.selfSigned("proxy"), null)
            if (vouch) vouched.add(site.leaf!!.cert)
            site.signedIn()
            site.answers(node = "another")
            assertThrows(IOException::class.java) { api().me(site.base, caPin(), "session-1") }
            assertThrows(IOException::class.java) { api().loginKey(site.base, caPin(), "key-secret") }
            assertFalse(api().proves(site.base, caPin()))
            assertFalse(site.sent("authorization"))
            assertFalse("/api/v1/me" in site.paths())
        }
    }

    // The CA of a server the app has pinned nothing of (D37-A): learned at a public address, it only narrows.

    // a site with a certificate of a public authority's, as a reverse proxy shows one, at a name
    private fun publicSite(vouch: Boolean = true): Site {
        val site = Site(TestCerts.selfSigned("proxy"), null, "localhost")
        if (vouch) vouched.add(site.leaf!!.cert)
        site.signedIn()
        return site
    }

    // the box's own address on the LAN: a certificate its CA signed, which the phone does not know
    private fun lanSite(ca: TestCerts.Made = box): Site {
        val site = Site(TestCerts.leaf(ca), ca)
        site.signedIn()
        return site
    }

    // the pin of a saved server without a certificate or CA pinned, whose addresses are [sites]'
    private fun unpinned(vararg sites: Site, id: String = "s1") = Pin(node = NODE, id = id, saved = sites.map { it.base }.toSet())

    private fun stored(name: String = "learned", vararg addresses: Pair<String, String>): Pair<ServerStore, String> {
        val store = ServerStore(File(tmp.root, "$name.json"))
        val input = JSONObject().put("name", "Home").put("node", NODE)
        addresses.forEach { (at, url) -> input.put(at, url) }
        return store to store.save(input).id
    }

    private fun unproven(block: () -> Unit): Unproven = assertThrows(Unproven::class.java) { block() }

    @Test
    fun aServerWithNothingPinnedTakesTheCaOfItsSignedAnswer() {
        for (kind in listOf("cert", "origin")) {
            notes.got.clear()
            val site = publicSite()
            site.answers(kind)
            val api = api()
            assertEquals("anna", api.me(site.base, unpinned(site), "session-1"))
            assertEquals("asked before the bearer goes", listOf("/api/v1/server-proof", "/api/v1/me"), site.paths())
            assertEquals(kind, "learned s1 ${box.ca}", notes.got.first())
            assertEquals(kind == "cert", "cert s1 ${site.origin}" in notes.got)
            assertTrue(api.proves(site.base, unpinned(site)))
        }
    }

    @Test
    fun theCaIsAskedBeforeAPageIsHandedATokenToo() {
        val site = publicSite()
        site.answers()
        // as the bridge asks for a token: anew, at each hand-over
        assertTrue(api().proves(site.base, unpinned(site), again = true))
        assertEquals("/api/v1/server-proof", site.paths().first())
        assertEquals("/healthz", site.paths().last())
        assertEquals("learned s1 ${box.ca}", notes.got.first())
    }

    @Test
    fun aLearnedKeyIsKeptApartFromAConfirmedOne() {
        val site = publicSite()
        site.answers()
        val lan = lanSite()
        val (store, id) = stored(addresses = arrayOf("lan" to lan.base, "remote" to site.base))
        assertEquals("anna", ServerApi("Massimo/test", system, learnt = store).me(site.base, store.get(id)!!.pin, "session-1"))
        val kept = ServerStore(File(tmp.root, "learned.json"))
        for (s in listOf(store.get(id)!!, kept.get(id)!!)) {
            assertEquals("kept across a restart", box.ca, s.learnedCa)
            assertEquals("", s.ca)
            assertTrue(s.toJson().getBoolean("ca_learned"))
            assertFalse(s.toJson().has("ca_fingerprint"))
        }
        val edited = kept.save(JSONObject().put("id", id).put("name", "Ours").put("node", NODE).put("lan", lan.base).put("remote", site.base))
        assertEquals("an edit leaves it learned", box.ca to "", edited.learnedCa to edited.ca)
        // another node is another server, which only the take-on gives it (D39-D)
        caKept { kept.save(JSONObject().put("id", id).put("name", "Ours").put("node", "anew").put("lan", lan.base).put("remote", site.base)) }
        assertEquals(box.ca, kept.get(id)!!.learnedCa)
        val anew = kept.save(JSONObject().put("id", id).put("name", "Ours").put("node", "anew").put("lan", lan.base).put("remote", site.base), takingOn = true)
        assertEquals("another node is another server", "", anew.learnedCa)
    }

    @Test
    fun aLearnedKeyAcceptsNoCertificateTheSystemDoesNot() {
        val site = publicSite()
        site.answers()
        val lan = lanSite()
        lan.answers()
        val (store, id) = stored(addresses = arrayOf("lan" to lan.base, "remote" to site.base))
        val api = ServerApi("Massimo/test", system, learnt = store)
        api.me(site.base, store.get(id)!!.pin, "session-1")
        val pin = store.get(id)!!.pin
        assertEquals(box.ca, pin.learned)

        // the box's own certificate, which the learned key signed, at the LAN address: not the system's, so nothing
        assertThrows(IOException::class.java) { api.me(lan.base, pin, "session-1") }
        assertFalse(api.proves(lan.base, pin))
        assertFalse(lan.sent("authorization"))
        // nor after a pass of the run's for the very certificate
        val proven = Proven()
        proven.passed(pin, lan.origin, Proven.Pass(lan.fp, Vouched.CERT))
        assertThrows(IOException::class.java) { api(proven).me(lan.base, pin, "session-1") }
        assertFalse(lan.sent("authorization"))
        // the WebView's question about it is refused too, and the probe asks the first contact's
        assertFalse(CaTrust.opens(pin, lan.leaf!!.cert.encoded, lan.origin, proven.pass(pin, lan.origin), Date()))
        // a certificate the system trusts, but for another name, proven before: the name holds
        val misnamed = Site(TestCerts.proofCert(box, cn = "nameless"), null, "localhost")
        misnamed.signedIn()
        vouched.add(misnamed.leaf!!.cert)
        proven.passed(pin, misnamed.origin, Proven.Pass(misnamed.fp, Vouched.CERT))
        assertThrows(IOException::class.java) { api(proven).me(misnamed.base, pin, "session-1") }
        assertFalse(misnamed.sent("authorization"))
        // one the user trusted at a redirect's target counts as before, the learned key or not
        assertEquals("anna", api().me(lan.base, pin.copy(followed = mapOf(lan.origin to lan.fp)), "session-1"))
        val asked = probe(lan, pin)
        assertFalse(asked.ok)
        assertFalse(asked.tls!!.trusted)
        assertEquals(box.ca, asked.tls!!.caKey)
    }

    @Test
    fun aLearnedKeyKeepsWhatTheAppHoldsOffPlainHttp() {
        val site = publicSite()
        site.answers()
        val plain = Site(null, host = "localhost")
        plain.signedIn()
        val (store, id) = stored(addresses = arrayOf("lan" to plain.base, "remote" to site.base))
        val before = store.get(id)!!.pin
        val api = ServerApi("Massimo/test", system, learnt = store)
        assertEquals("anna", api.me(site.base, before, "session-1"))
        // the record as it is now, and one a caller read before the key was learned
        for (pin in listOf(store.get(id)!!.pin, before)) {
            assertThrows(IOException::class.java) { api.me(plain.base, pin, "session-1") }
            assertFalse(api.proves(plain.base, pin))
        }
        assertEquals(emptyList<String>(), plain.paths())
    }

    @Test
    fun aLearnedKeyNarrowsWhatTheSystemTrusts() {
        val site = publicSite()
        site.answers()
        val (store, id) = stored(addresses = arrayOf("remote" to site.base))
        val api = ServerApi("Massimo/test", system, learnt = store)
        api.me(site.base, store.get(id)!!.pin, "session-1")
        val pin = store.get(id)!!.pin
        assertTrue(probe(site, pin).ok)

        // another address the system trusts: it gets nothing without the answer under the key, and the user is told why
        val elsewhere = publicSite()
        for (answer in listOf<() -> Unit>({ }, { elsewhere.answers(by = TestCerts.proofCert(other), key = other.ca) })) {
            answer()
            val failed = unproven { api().me(elsewhere.base, pin, "session-1") }
            assertEquals(R.string.err_unproven_learned, failed.text)
            assertEquals("${R.string.err_unproven_learned}", probe(elsewhere, pin).error)
            assertFalse(probe(elsewhere, pin).ok)
            assertFalse(elsewhere.sent("authorization"))
            // what a page is refused with says it too
            var told: Unproven? = null
            assertFalse(api().proves(elsewhere.base, pin) { told = it })
            assertEquals(R.string.err_unproven_learned, told!!.text)
        }
        // an address not reached is no failed proof
        assertFalse(api().proves("https://localhost:1/", pin) { throw AssertionError("told of ${it.reason}") })
        // asked to come later, the words are those of any address
        elsewhere.routes["/api/v1/server-proof"] = { elsewhere.send(it, 429, "{}") }
        assertEquals(R.string.err_unproven, unproven { api().me(elsewhere.base, pin, "session-1") }.text)
        // a pinned key's failure says what helps too, and not where it is to be asked later
        assertEquals(R.string.err_unproven, unproven { api().me(elsewhere.base, caPin(), "session-1") }.text)
        elsewhere.routes.remove("/api/v1/server-proof")
        assertEquals(R.string.err_unproven_learned, unproven { api().me(elsewhere.base, caPin(), "session-1") }.text)
    }

    // caKept is a refusal of the store to change what the app trusts of a server with a CA (D39-D), and nothing changed.
    private fun caKept(block: () -> Unit) {
        val e = assertThrows(BridgeException::class.java) { block() }
        assertEquals(R.string.err_ca_kept, e.text)
        assertEquals(ServerStore.CA_KEPT, e.code)
    }

    @Test
    fun aServerWithACaTakesNoTrustAndNoOtherNode() {
        val one = Fingerprint.of(byteArrayOf(1))
        val two = Fingerprint.of(byteArrayOf(2))
        val at = "https://home.example.invalid/"
        for (confirmed in listOf(true, false)) {
            val file = File(tmp.root, "kept-$confirmed.json")
            val (store, id) = stored("kept-$confirmed", "remote" to at)
            if (confirmed) {
                store.trust(id, one)
                store.pinned(id, box.ca)
            } else {
                assertTrue(store.learned(id, NODE, at, box.ca))
            }
            val before = store.get(id)!!
            caKept { store.trust(id, two) }
            caKept { store.trust(id, two, other.ca) }
            caKept { store.trust(id, two, follow = "https://to.example.invalid") }
            caKept { store.trust(id, two, added = true) }
            caKept { store.save(JSONObject().put("id", id).put("name", "Home").put("node", "anew").put("remote", at)) }
            caKept { store.save(JSONObject().put("id", id).put("name", "Home").put("node", "").put("remote", at)) }
            assertEquals("$confirmed: nothing changed", before, store.get(id))
            assertEquals("$confirmed: nor on disk", before, ServerStore(file).get(id))
            // an edit of the same node goes through, the CA kept
            val edited = store.save(JSONObject().put("id", id).put("name", "Ours").put("node", NODE).put("remote", at))
            assertEquals("$confirmed", before.ca to before.learnedCa, edited.ca to edited.learnedCa)
            assertEquals(before.fp, edited.fp)
            // the take-on's own save is the way to another node, which drops the CA with it
            // no second record has the node of a server with a CA
            caKept { store.save(JSONObject().put("name", "Second").put("node", NODE).put("remote", "https://second.example.invalid/")) }
            assertEquals("$confirmed: one record", listOf(id), store.list().map { it.id })
            val taken = store.save(JSONObject().put("id", id).put("name", "Ours").put("node", "anew").put("remote", at), takingOn = true)
            assertEquals("$confirmed", "" to "", taken.ca to taken.learnedCa)
            // Remove and a new Add of the node go through: the removed record is gone
            val (again, aid) = stored("again-$confirmed", "remote" to at)
            if (confirmed) {
                again.trust(aid, one)
                again.pinned(aid, box.ca)
            } else {
                assertTrue(again.learned(aid, NODE, at, box.ca))
            }
            caKept { again.save(JSONObject().put("name", "Second").put("node", NODE).put("remote", "https://second.example.invalid/")) }
            again.remove(aid)
            assertEquals(NODE, again.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", at)).node)
        }
        // without a CA, as before: another certificate takes the place of the one trusted
        val (store, id) = stored("kept-none", "remote" to at)
        store.trust(id, one)
        store.trust(id, two)
        assertEquals(two, store.get(id)!!.fp)
        store.trust(id, one, added = true)
        assertEquals(one, store.get(id)!!.fp)
    }

    @Test
    fun trustingTheLanCertificateOfAServerWithALearnedKeyIsRefused() {
        for (learned in listOf(box, other)) {
            val site = publicSite()
            site.answers(by = TestCerts.proofCert(learned), key = learned.ca)
            val lan = lanSite()
            val (store, id) = stored("repair-${learned.ca.takeLast(12).filter(Char::isLetterOrDigit)}", "lan" to lan.base, "remote" to site.base)
            val proven = Proven()
            val api = ServerApi("Massimo/test", system, proven = proven, learnt = store)
            api.me(site.base, store.get(id)!!.pin, "session-1")
            assertEquals(learned.ca, store.get(id)!!.learnedCa)
            val asked = probe(lan, store.get(id)!!.pin, Prober("Massimo/test", texts, system, proven = proven, learnt = store))
            assertFalse("the trust question", asked.tls!!.trusted)
            // as the bridge's trust takes what the probe offered
            val seen = proven.candidate(asked.tls!!.fingerprint)!!
            caKept { store.trust(id, asked.tls!!.fingerprint, seen.ca, leaf = seen.leaf) }
            val now = store.get(id)!!
            assertEquals("the key stays learned, nothing confirmed or replaced (D39-D)", learned.ca to "", now.learnedCa to now.ca)
            assertThrows(IOException::class.java) { api.me(lan.base, now.pin, "session-1") }
        }
    }

    @Test
    fun aKeyIsNotLearnedAtAnAddressWrittenAsANumber() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        site.signedIn()
        site.answers()
        assertEquals("anna", api().me(site.base, unpinned(site), "session-1"))
        assertEquals(listOf("/api/v1/me"), site.paths())
        assertEquals(emptyList<String>(), notes.got)
    }

    @Test
    fun aKeyIsKeptOnlyWhereTheRecordIsStillWhatTheAskingStartedFrom() {
        val changes = listOf<(ServerStore, String, Site) -> Unit>(
            { store, id, _ -> store.save(JSONObject().put("id", id).put("name", "Home").put("node", NODE).put("remote", "https://right.example.invalid/")) },
            { store, id, site -> store.save(JSONObject().put("id", id).put("name", "Home").put("node", "anew").put("remote", site.base)) },
            { store, id, _ -> store.trust(id, Fingerprint.of(byteArrayOf(1))) },
        )
        for ((n, change) in changes.withIndex()) {
            val site = publicSite()
            val (store, id) = stored("changed-$n", "remote" to site.base)
            site.routes["/api/v1/server-proof"] = { e ->
                // the user corrects the record while the address is asked
                change(store, id, site)
                site.answers()
                site.routes.getValue("/api/v1/server-proof")(e)
            }
            ServerApi("Massimo/test", system, learnt = store).me(site.base, store.get(id)!!.pin, "session-1")
            assertEquals("$n", "", store.get(id)!!.learnedCa)
        }
    }

    @Test
    fun anAddressIsAskedForTheCaOnceWhileTheAppRuns() {
        val first = publicSite()
        val second = publicSite()
        val api = api()
        val pin = unpinned(first, second)
        // a server before the signed answer: the request goes as before
        assertEquals("anna", api.me(first.base, pin, "session-1"))
        first.answers()
        assertEquals("anna", api.me(first.base, pin, "session-1"))
        assertTrue(api.proves(first.base, pin))
        assertEquals(1, first.paths().count { it == "/api/v1/server-proof" })
        assertEquals(emptyList<String>(), notes.got)
        second.answers()
        assertEquals("anna", api.me(second.base, pin, "session-1"))
        assertEquals("another address of the server is asked", "learned s1 ${box.ca}", notes.got.first())
        // a box set up anew, taken on with its id, is another server: its address is asked again
        first.routes["/healthz"] = { first.send(it, 200, """{"ok":true,"node_id":"anew"}""") }
        first.answers(node = "anew", by = TestCerts.proofCert(other), key = other.ca)
        assertEquals("anna", api.me(first.base, pin.copy(node = "anew"), "session-1"))
        assertEquals("learned s1 ${other.ca}", notes.got.last { it.startsWith("learned") })
    }

    @Test
    fun anAskingThatWasNotAnsweredOrToldToComeLaterUsesUpNothing() {
        val failures = mapOf<String, (Site) -> Unit>(
            "the connection dropped" to { s -> s.routes["/api/v1/server-proof"] = { it.close() } },
            "a bound" to { s -> s.routes["/api/v1/server-proof"] = { s.send(it, 429, "{}") } },
            "no certificate of the proxy's yet" to { s -> s.routes["/api/v1/server-proof"] = { s.send(it, 503, "{}") } },
        )
        for ((what, fail) in failures) {
            notes.got.clear()
            val site = publicSite()
            fail(site)
            val api = api()
            assertEquals(what, "anna", api.me(site.base, unpinned(site), "session-1"))
            assertEquals(what, emptyList<String>(), notes.got)
            site.answers()
            assertEquals(what, "anna", api.me(site.base, unpinned(site), "session-1"))
            assertEquals(what, "learned s1 ${box.ca}", notes.got.first())
        }
    }

    @Test
    fun anAnswerThatTricklesInHoldsNothingForLong() {
        // the headers never end: each byte starts the read's own time-out anew
        val leaf = TestCerts.selfSigned("proxy")
        vouched.add(leaf.cert)
        val keys = KeyStore.getInstance("PKCS12").apply {
            load(null, null)
            setKeyEntry("server", leaf.key, PASSWORD, arrayOf<java.security.cert.Certificate>(leaf.cert))
        }
        val managers = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm()).apply { init(keys, PASSWORD) }
        val tls = SSLContext.getInstance("TLS").apply { init(managers.keyManagers, null, null) }
        val server = tls.serverSocketFactory.createServerSocket(0, 4, InetAddress.getByName("127.0.0.1"))
        val trickle = Thread {
            try {
                server.accept().use { s ->
                    s.getInputStream().read(ByteArray(4096))
                    s.getOutputStream().write("HTTP/1.1 200 OK\r\nX-Slow: ".toByteArray())
                    repeat(100) {
                        s.getOutputStream().write('x'.code)
                        s.getOutputStream().flush()
                        Thread.sleep(100)
                    }
                }
            } catch (e: Exception) {
                // the app went away
            }
        }.apply { isDaemon = true }
        trickle.start()
        try {
            val base = "https://localhost:${server.localPort}/"
            val started = System.nanoTime()
            assertEquals("", Asker("Massimo/test", system, Proven(), notes, 1_000).learn(base, Pin(node = NODE, id = "s1", saved = setOf(base))))
            assertTrue("held ${(System.nanoTime() - started) / 1_000_000} ms", System.nanoTime() - started < 6_000_000_000L)
        } finally {
            server.close()
        }
    }

    @Test
    fun whereTheAnswerGivesNoCaNothingChanges() {
        val refusals = mapOf<String, (Site) -> Unit>(
            "an older server" to {},
            "a refusal" to { s -> s.routes["/api/v1/server-proof"] = { s.send(it, 403, """{"code":"server_proof_unvouched"}""") } },
            "no key" to { s -> s.answers(key = "") },
            "no key of the text" to { s -> s.answers(key = "not a key") },
            "another key than signed" to { s -> s.answers(key = other.ca) },
            "another node" to { s -> s.answers(node = "another") },
            "not the signing certificate" to { s -> s.answers(by = TestCerts.leaf(box)) },
            "outside its dates" to { s -> s.answers(by = TestCerts.proofCert(box, from = -30, until = -1)) },
        )
        for ((what, answer) in refusals) {
            val site = publicSite()
            answer(site)
            val api = api()
            assertEquals(what, "anna", api.me(site.base, unpinned(site), "session-1"))
            assertTrue(what, api.proves(site.base, unpinned(site)))
            assertEquals(what, emptyList<String>(), notes.got)
        }
    }

    @Test
    fun nothingIsAskedOfAServerWithAPinOrOfAnAddressNotItsOwn() {
        val site = publicSite()
        site.answers()
        val elsewhere = publicSite()
        val plain = Site(null, host = "localhost")
        plain.signedIn()
        plain.answers()
        val pins = mapOf(
            "a certificate pinned" to unpinned(site).copy(fp = site.fp),
            "a redirect's certificate trusted" to unpinned(site).copy(followed = mapOf(elsewhere.origin to elsewhere.fp)),
            "a server not saved" to unpinned(site, id = ""),
            "no node to check" to unpinned(site).copy(node = ""),
            "an address a redirect led to, not saved" to unpinned(elsewhere),
        )
        val api = api()
        for ((what, pin) in pins) {
            assertEquals(what, "anna", api.me(site.base, pin, "session-1"))
            assertFalse(what, "/api/v1/server-proof" in site.paths())
        }
        assertEquals("anna", api.me(plain.base, unpinned(plain), "session-1"))
        assertFalse("over plain HTTP", "/api/v1/server-proof" in plain.paths())
        val stopped = ServerApi("Massimo/test", system, stopped = { true }, learnt = notes)
        stopped.proves(site.base, unpinned(site))
        assertFalse("after Exit nothing connects", "/api/v1/server-proof" in site.paths())
        assertEquals(emptyList<String>(), notes.got)
    }

    @Test
    fun theCaIsLearnedOnlyWhereTheSystemVouchesForTheAddress() {
        for (kind in listOf("cert", "origin")) {
            val site = publicSite(vouch = false)
            site.answers(kind)
            val asker = Asker("Massimo/test", system, Proven(), notes, 4_000)
            assertEquals(kind, "", asker.learn(site.base, unpinned(site)))
            assertEquals(listOf("/api/v1/server-proof"), site.paths())
            assertEquals(emptyList<String>(), notes.got)
        }
        // nor where the record does not take it
        val site = publicSite()
        site.answers()
        assertEquals("", Asker("Massimo/test", system, Proven(), Learnt.NONE, 4_000).learn(site.base, unpinned(site)))
    }

    // the authorities the app calls the system's are the phone's own alone, never one a user added
    @Test
    fun theSystemsAuthoritiesAreNeverOnesTheUserAdded() {
        val config = File("src/main/res/xml/network_security_config.xml").readText()
        assertEquals(listOf("system"), Regex("""<certificates src="([^"]*)"""").findAll(config).map { it.groupValues[1] }.toList())
        assertFalse("debug-overrides" in config)
    }

    @Test
    fun forAServerWithACaThePinnedKeyDecides() {
        val site = publicSite()
        site.answers(key = other.ca)
        assertEquals("anna", api().me(site.base, caPin(), "session-1"))
        assertEquals(listOf("cert s1 ${site.origin}"), notes.got)
        site.answers(by = TestCerts.proofCert(other), key = other.ca)
        assertThrows(IOException::class.java) { api().me(site.base, caPin(), "session-1") }
    }

    @Test
    fun aStoreTakesALearnedCaOnlyWhereNothingIsPinned() {
        val store = ServerStore(File(tmp.root, "takes.json"))
        fun url(name: String) = "https://$name.example.invalid/"
        fun saved(name: String) = store.save(JSONObject().put("name", name).put("node", "$NODE-$name").put("remote", url(name))).id
        fun takes(id: String, name: String, ca: String = box.ca) = store.learned(id, "$NODE-$name", url(name), ca)
        val bare = saved("bare")
        assertFalse("another node", store.learned(bare, "anew", url("bare"), box.ca))
        assertFalse("another address", store.learned(bare, "$NODE-bare", url("other"), box.ca))
        assertTrue(takes(bare, "bare"))
        assertEquals(box.ca, store.get(bare)!!.learnedCa)
        assertTrue("learned at another address too", takes(bare, "bare"))
        assertFalse(takes(bare, "bare", other.ca))
        assertEquals(box.ca, store.get(bare)!!.learnedCa)
        val pinned = saved("pinned")
        store.trust(pinned, Fingerprint.of(byteArrayOf(1)))
        assertFalse(takes(pinned, "pinned"))
        val followed = saved("followed")
        store.trust(followed, Fingerprint.of(byteArrayOf(2)), follow = "https://to.example.invalid")
        assertFalse(takes(followed, "followed"))
        assertFalse(store.learned("gone", "", "", box.ca))
        // nothing the user trusts for the server takes its place, a redirect's certificate beside it included (D39-D); a CA
        // pinned by the hand-over does
        val trusted = saved("trusted")
        takes(trusted, "trusted")
        caKept { store.trust(trusted, Fingerprint.of(byteArrayOf(3))) }
        assertEquals(box.ca to "", store.get(trusted)!!.let { it.learnedCa to it.ca })
        val redirected = saved("redirected")
        takes(redirected, "redirected")
        caKept { store.trust(redirected, Fingerprint.of(byteArrayOf(4)), follow = "https://to.example.invalid") }
        assertEquals(box.ca, store.get(redirected)!!.learnedCa)
        val handed = saved("handed")
        takes(handed, "handed")
        store.pinned(handed, other.ca)
        assertEquals(other.ca to "", store.get(handed)!!.let { it.ca to it.learnedCa })
        // an address a redirect led to is none of those saved as the server's
        store.moved(bare, url("bare"), "https://moved.example.invalid/", false)
        assertEquals(setOf(url("bare")), store.get(bare)!!.pin.saved)
    }

    // The link's `ca` (AP ServerTrust, the link and its code): the key a signed answer at the link's public address carries is
    // compared with the link's fingerprint before the server is added, and a match pins it as one the user confirmed.

    @Test
    fun theKeyOfASignedAnswerIsAskedOfALinksAddressAndKeptNowhere() {
        val site = publicSite()
        site.answers()
        val asker = Asker("Massimo/test", system, Proven(), notes, 4_000)
        assertEquals(box.ca, asker.key(site.base, NODE))
        assertEquals(listOf("/api/v1/server-proof"), site.paths())
        assertEquals("nothing is learned or noted", emptyList<String>(), notes.got)
        // another server's answer carries another key, which does not read as the first's
        val elsewhere = publicSite()
        elsewhere.answers(by = TestCerts.proofCert(other), key = other.ca)
        assertEquals(other.ca, asker.key(elsewhere.base, NODE))
        assertTrue(CaTrust.fingerprintOf(box.ca) != CaTrust.fingerprintOf(other.ca))
    }

    @Test
    fun theKeyOfALinksAddressIsAskedOnlyWhereTheSystemVouchesAndTheNodeIsTheLinks() {
        val unvouched = publicSite(vouch = false)
        unvouched.answers()
        val asker = Asker("Massimo/test", system, Proven(), notes, 4_000)
        unproven { asker.key(unvouched.base, NODE) }
        val site = publicSite()
        site.answers()
        unproven { asker.key(site.base, "another") }
        unproven { asker.key(site.base, "") }
        val plain = Site(null, host = "localhost")
        plain.answers()
        unproven { asker.key(plain.base, NODE) }
        assertFalse("plain HTTP is not asked", "/api/v1/server-proof" in plain.paths())
        val numbered = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(numbered.leaf!!.cert)
        numbered.answers()
        unproven { asker.key(numbered.base, NODE) }
        assertFalse("an address written as a number is not asked", "/api/v1/server-proof" in numbered.paths())
        val older = publicSite()
        older.answers(key = "")
        unproven { asker.key(older.base, NODE) }
        assertEquals(emptyList<String>(), notes.got)
        // after the list's Exit nothing connects
        val stopped = ServerApi("Massimo/test", system, stopped = { true })
        assertThrows(ServerApi.StoppedIO::class.java) { stopped.linkKey(site.base, NODE) }
        assertEquals(box.ca, api().linkKey(site.base, NODE))
    }

    @Test
    fun aKeyThatMatchesALinksCaIsPinnedAsConfirmedWithTheAddressesOfTheLink() {
        val site = publicSite()
        site.answers()
        val lan = lanSite()
        val hash = CaTrust.fingerprintOf(box.ca)
        val proven = Proven()
        // as the bridge's linkKey keeps what it proved, and its save takes it
        val key = api().linkKey(site.base, NODE)
        assertEquals(hash, CaTrust.fingerprintOf(key))
        proven.linked(NODE, hash, key)
        val store = ServerStore(File(tmp.root, "linked.json"), now = { "2026-12-22T10:00:00Z" })
        val saved = store.save(JSONObject().put("name", "Home").put("node", NODE).put("lan", lan.base).put("remote", site.base))
        assertEquals("not pinned by the save alone", "", saved.ca)
        val pinned = store.pinLinked(saved, hash, proven)
        for (s in listOf(pinned, store.get(saved.id)!!, ServerStore(File(tmp.root, "linked.json")).get(saved.id)!!)) {
            assertEquals("pinned as one the user confirmed", box.ca to "", s.ca to s.learnedCa)
            assertEquals(hash, s.toJson().getString("ca_fingerprint"))
            assertFalse(s.toJson().has("ca_learned"))
            assertEquals("2026-12-22T10:00:00Z", s.trustedAt)
            assertEquals("both addresses are the server's", lan.base to site.base, s.lan to s.remote)
            assertEquals(box.ca, s.pin.signer)
        }
        // the box's own address at home is a way of it now, which a key only learned gives none (D40-A)
        assertTrue(Routes.has(pinned))
        assertFalse(Routes.has(pinned.copy(ca = "", learnedCa = box.ca)))
        // no learning is left for it: its LAN address is its own, under the CA
        assertEquals("", Asker("Massimo/test", system, Proven(), notes, 4_000).learn(site.base, pinned.pin))
    }

    @Test
    fun aKeyThatDoesNotMatchALinksCaIsNeverPinned() {
        val hash = CaTrust.fingerprintOf(box.ca)
        val store = ServerStore(File(tmp.root, "unlinked.json"))
        val saved = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", "https://right.example.invalid/"))
        // nothing proved: the app kept no key for that link's hash
        assertEquals(saved, store.pinLinked(saved, hash, Proven()))
        // a key kept for another node or another hash is not this link's
        val proven = Proven()
        proven.linked("another", hash, box.ca)
        proven.linked(NODE, CaTrust.fingerprintOf(other.ca), other.ca)
        assertEquals(saved, store.pinLinked(saved, hash, proven))
        assertEquals("", store.get(saved.id)!!.ca)
        // a record that holds something pinned already, or another node, takes none
        proven.linked(NODE, hash, box.ca)
        val pinnedFp = store.save(JSONObject().put("name", "Pinned").put("node", NODE).put("remote", "https://pinned.example.invalid/")).also { store.trust(it.id, Fingerprint.of(byteArrayOf(1))) }
        assertFalse(store.confirm(pinnedFp.id, NODE, box.ca))
        assertFalse("another node", store.confirm(saved.id, "another", box.ca))
        assertFalse("no node", store.confirm(saved.id, "", box.ca))
        assertFalse("no such server", store.confirm("gone", NODE, box.ca))
        val followed = store.save(JSONObject().put("name", "Followed").put("node", "$NODE-f").put("remote", "https://followed.example.invalid/"))
        store.trust(followed.id, Fingerprint.of(byteArrayOf(2)), follow = "https://to.example.invalid")
        assertFalse(store.confirm(followed.id, "$NODE-f", box.ca))
        assertTrue(store.confirm(saved.id, NODE, box.ca))
        assertFalse("a CA confirmed stays", store.confirm(saved.id, NODE, other.ca))
        assertEquals(box.ca, store.get(saved.id)!!.ca)
    }

    private fun badCall(block: () -> Unit) {
        val e = assertThrows(BridgeException::class.java) { block() }
        assertEquals(R.string.err_bad_call, e.text)
    }

    @Test
    fun theBridgesLinkKeyAsksWhatItIsGivenAndKeepsOnlyAMatch() {
        val site = publicSite()
        site.answers()
        val elsewhere = publicSite()
        elsewhere.answers(by = TestCerts.proofCert(other), key = other.ca)
        val hash = CaTrust.fingerprintOf(box.ca)
        val proven = Proven()
        val linkKey = LinkKey(api()::linkKey, proven)
        assertTrue(linkKey.valid(site.base, NODE, hash))
        assertFalse("a hash is SHA256:", linkKey.valid(site.base, NODE, hash.removePrefix("SHA256:")))
        assertFalse(linkKey.valid(site.base, "n".repeat(ServerStore.MAX_TEXT + 1), hash))
        assertFalse(linkKey.valid("https://" + "a".repeat(5000), NODE, hash))
        assertTrue(linkKey.asked(site.base, NODE))
        assertFalse("plain", linkKey.asked("http://localhost:1/", NODE))
        assertFalse("a number", linkKey.asked("https://192.0.2.1/", NODE))
        assertFalse("no node", linkKey.asked(site.base, ""))
        // a key of another fingerprint than the link's: no match, and nothing kept for the save
        assertFalse(linkKey.ask(elsewhere.base, NODE, hash))
        assertNull(proven.linkedKey(NODE, hash))
        assertNull(proven.linkedKey(NODE, CaTrust.fingerprintOf(other.ca)))
        // an address that proves nothing throws
        val unvouched = publicSite(vouch = false)
        unvouched.answers()
        unproven { linkKey.ask(unvouched.base, NODE, hash) }
        assertNull(proven.linkedKey(NODE, hash))
        // the match is kept for that node and hash alone
        assertTrue(linkKey.ask(site.base, NODE, hash))
        assertEquals(box.ca, proven.linkedKey(NODE, hash))
        assertNull(proven.linkedKey("another", hash))
        assertNull(proven.linkedKey(NODE, CaTrust.fingerprintOf(other.ca)))
    }

    @Test
    fun aLinkedSaveTakesOnlyANewNodeTheAppProvedTheKeyFor() {
        val hash = CaTrust.fingerprintOf(box.ca)
        val otherHash = CaTrust.fingerprintOf(other.ca)
        val input = { node: String -> JSONObject().put("name", "Cabin").put("node", node).put("lan", "https://192.0.2.10:62910/").put("remote", "https://cabin.example.invalid/") }
        val store = ServerStore(File(tmp.root, "saved-linked.json"))
        val held = store.save(JSONObject().put("name", "Held").put("node", "$NODE-held").put("remote", "https://held.example.invalid/"))
        val before = store.list()
        val proven = Proven()
        proven.linked(NODE, hash, box.ca)
        proven.linked("$NODE-held", hash, box.ca)
        proven.linked("$NODE-other", otherHash, other.ca)
        // an id, even of a record, and a `link_ca` for a node nobody proved the key for, another hash or no node
        badCall { store.saveLinked(input(NODE).put("id", held.id), hash, proven) }
        badCall { store.saveLinked(input(NODE).put("id", "gone"), hash, proven) }
        badCall { store.saveLinked(input("$NODE-none"), hash, proven) }
        badCall { store.saveLinked(input("$NODE-other"), hash, proven) }
        badCall { store.saveLinked(input(NODE), otherHash, proven) }
        badCall { store.saveLinked(input(NODE), hash, Proven()) }
        badCall { store.saveLinked(input(""), hash, proven) }
        // a node another record has, whatever that record holds (D39-D): no second record, no pin
        badCall { store.saveLinked(input("$NODE-held"), hash, proven) }
        assertEquals("nothing was saved or changed", before, store.list())
        // a new node whose key the app proved: saved and pinned in one step, the proof used up
        val saved = store.saveLinked(input(NODE), hash, proven)
        assertEquals(box.ca to "", saved.ca to saved.learnedCa)
        assertEquals("https://192.0.2.10:62910/" to "https://cabin.example.invalid/", saved.lan to saved.remote)
        assertEquals(saved, store.get(saved.id))
        assertEquals(2, store.list().size)
        assertNull(proven.linkedKey(NODE, hash))
        badCall { store.saveLinked(input(NODE), hash, proven) }
        assertEquals(2, store.list().size)
        // a node a record with a CA has is as well refused
        proven.linked(NODE, hash, box.ca)
        badCall { store.saveLinked(input(NODE), hash, proven) }
        assertEquals(2, store.list().size)
    }

    @Test
    fun aKeyLearnedBeforeALinkConfirmsItIsReplacedByTheConfirmedOne() {
        val store = ServerStore(File(tmp.root, "learned-link.json"))
        val saved = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", "https://right.example.invalid/"))
        assertTrue(store.learned(saved.id, NODE, "https://right.example.invalid/", box.ca))
        assertEquals(box.ca, store.get(saved.id)!!.learnedCa)
        // nothing is pinned of a learned key, so that a confirmation takes its place
        assertTrue(store.confirm(saved.id, NODE, box.ca))
        assertEquals(box.ca to "", store.get(saved.id)!!.let { it.ca to it.learnedCa })
    }

    @Test
    fun aTrustThatPutsAnotherCaInAKeysPlaceEndsTheSession() {
        val bare = Server("s1", "Home", NODE, "", "https://home.example.invalid/", "", Server.ASK_START, false)
        val learned = bare.copy(learnedCa = box.ca)
        assertTrue("another CA in a learned key's place", learned.otherKey(bare.copy(ca = other.ca)))
        assertFalse("the learned key confirmed", learned.otherKey(bare.copy(ca = box.ca)))
        assertFalse("a certificate trusted alone, as for any server", learned.otherKey(bare.copy(fp = "11")))
        val pinned = bare.copy(ca = box.ca)
        assertTrue(pinned.otherKey(bare.copy(ca = other.ca)))
        assertTrue(pinned.otherKey(bare.copy(fp = "11")))
        assertFalse(pinned.otherKey(pinned))
    }

    @Test
    fun aRemovedServersCodesStayOffPlainHttpByItsLearnedKey() {
        val (store, id) = stored("removed", "lan" to "http://box.example.invalid/", "remote" to "https://home.example.invalid/")
        assertTrue(store.learned(id, NODE, "https://home.example.invalid/", box.ca))
        val file = File(tmp.root, "removed-gone.json")
        GoneStore(file).add(store.get(id)!!, listOf(GoneCode(RevokeCode.of("left there"), false)))
        val gone = GoneStore(file).list().single().server()
        assertEquals("" to box.ca, gone.ca to gone.learnedCa)
        assertFalse(Addresses.takes(gone, "http://box.example.invalid/"))
        assertTrue(Addresses.takes(gone, "https://home.example.invalid/"))
        // a CA the hand-over pins of it takes the learned key's place
        GoneStore(file).pinned(id, other.ca)
        assertEquals(other.ca to "", GoneStore(file).list().single().server().let { it.ca to it.learnedCa })
    }

    // A server that has shown a CA is never reached with less (AP ServerTrust, D3-A).

    @Test
    fun whatAPlainAddressOfAServerWithACaSaysItselfCountsForNothing() {
        val plain = Site(null)
        for (pin in listOf(caPin(), Pin(node = NODE, id = "s1", learned = box.ca))) {
            val r = probe(plain, pin)
            assertFalse(r.ok)
            assertEquals("", r.node)
            assertEquals("${R.string.probe_ca_plain}", r.error)
        }
        assertEquals("asked where it points, and no more", listOf("/healthz", "/healthz"), plain.paths())
        assertTrue("a server without a CA as before", probe(plain, null).ok)
    }

    // caServer is a server with the box's CA saved at [lan] and [remote].
    private fun caServer(lan: String = "", remote: String = "") = Server("s1", "Home", NODE, lan, remote, "", Server.ASK_START, false, ca = box.ca)

    private fun opened(server: Server, url: String) = Addresses.opened(server, url, prober(), api())

    // said is what the user is told where [url] of [server] is not opened.
    private fun said(server: Server, url: String): String = when (val e = assertThrows(Exception::class.java) { opened(server, url) }) {
        is Unproven -> "${e.text}"
        is BridgeException -> "${e.text}"
        is Told -> e.message.orEmpty()
        else -> throw AssertionError(e)
    }

    // code is the one the page reads where [url] of [server] is not opened.
    private fun code(server: Server, url: String): String = when (val e = assertThrows(Exception::class.java) { opened(server, url) }) {
        is BridgeException -> e.code
        is Told -> e.code
        is Unproven -> ""
        else -> throw AssertionError(e)
    }

    @Test
    fun onlyAnAddressNotReachedHasTheCodeThePageProbesOn() {
        val gone = Site(TestCerts.leaf(box)).also { it.stop() }
        val closed = Site(null).also { it.stop() }
        val down = Site(TestCerts.leaf(box))
        down.routes["/healthz"] = { down.send(it, 502, "{}") }
        val foreign = Site(TestCerts.leaf(other), other)
        val plain = Site(null)
        val server = caServer(plain.base, gone.base)
        for (url in listOf(gone.base, down.base, closed.base)) assertEquals(url, Addresses.UNREACHED, code(server, url))
        for (target in listOf(gone, down)) {
            plain.redirect("/healthz", 302, "${target.base}healthz")
            assertEquals("a redirect's target", Addresses.UNREACHED, code(server, plain.base))
        }
        plain.redirect("/healthz", 302, "${foreign.base}healthz")
        assertEquals("a proof that failed", "", code(server, plain.base))
        assertEquals("", code(server, foreign.base))
        plain.routes.remove("/healthz")
        assertEquals("answering for itself, with a status too", "", code(server, plain.base))
    }

    @Test
    fun aPlainAddressOfAServerWithACaOpensWhereItRedirects() {
        val target = Site(TestCerts.leaf(box))
        val foreign = Site(TestCerts.leaf(other), other)
        val gone = Site(TestCerts.leaf(box)).also { it.stop() }
        val plain = Site(null)
        val server = caServer(plain.base)
        assertEquals("its own answer", "${R.string.probe_ca_plain}", said(server, plain.base))
        plain.redirect("/healthz", 302, "${foreign.base}healthz")
        assertEquals("a target that does not pass the check", "${R.string.err_unproven_learned}", said(server, plain.base))
        assertFalse("nothing read there", "/healthz" in foreign.paths())
        plain.redirect("/healthz", 302, "${gone.base}healthz")
        assertEquals("a target not reached says so, not to take the address it redirects to", "${R.string.probe_unreachable}", said(server, plain.base))
        plain.redirect("/healthz", 302, "${target.base}healthz")
        assertEquals(target.base, opened(server, plain.base))
        assertFalse(plain.sent("authorization"))
        assertEquals(listOf("/healthz"), plain.paths().distinct())
    }

    @Test
    fun anAddressNotReachedIsNoFailedProof() {
        val gone = Site(TestCerts.leaf(box)).also { it.stop() }
        val plain = Site(null).also { it.stop() }
        val server = caServer(plain.base, gone.base)
        assertEquals("${R.string.probe_unreachable}", said(server, gone.base))
        assertEquals("a plain address not reached", "${R.string.probe_unreachable}", said(server, plain.base))
        assertEquals(R.string.probe_timeout, Addresses.unreached(SocketTimeoutException()).text)
        assertEquals("an answer is one", R.string.err_server, Addresses.unreached(ServerApi.Failed(503, "busy")).text)
    }

    // The phone's authorities vouch once, to the signed answer, which names the origin: the request made after it is
    // refused, which is the proof's failure and not the network's.
    @Test
    fun aCertificateRefusedAfterItsAnswerIsAFailedProof() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        site.answers("origin")
        var calls = 0
        val once = Prober.SystemTrust { _, _, _ -> if (calls++ != 0) throw CertificateException("not trusted") }
        var told: Unproven? = null
        val api = ServerApi("Massimo/test", once, learnt = notes)
        assertFalse(api.proves(site.base, caPin(), again = true, unreached = { throw AssertionError(it) }) { told = it })
        assertEquals("another certificate", told!!.reason)

        // the same behind a redirect, where the probe has no question to ask
        calls = -1
        val from = Site(null)
        from.redirect("/healthz", 302, "${site.base}healthz")
        val r = probe(from, caPin(), Prober("Massimo/test", texts, once, learnt = notes))
        assertFalse(r.ok)
        assertEquals("${R.string.err_unproven_learned}", r.error)
    }

    @Test
    fun aCertificateThePhoneTrustsOpensNoPageWithoutTheSignedAnswer() {
        val caSigned = Site(TestCerts.leaf(box))
        val trusted = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(trusted.leaf!!.cert)
        val confirmed = caServer(remote = caSigned.base)
        for (server in listOf(confirmed, confirmed.copy(ca = "", learnedCa = box.ca))) {
            trusted.routes.remove("/api/v1/server-proof")
            assertEquals("the phone's authorities alone", "${R.string.err_unproven_learned}", said(server, trusted.base))
            trusted.answers()
            assertEquals("with the signed answer", trusted.base, opened(server, trusted.base))
        }
        assertEquals("the certificate the CA signed", caSigned.base, opened(confirmed, caSigned.base))
        val none = confirmed.copy(ca = "")
        assertEquals("a server without a CA as before, nothing asked", "https://localhost:1/", opened(none, "https://localhost:1/"))
    }

    @Test
    fun theTakeOnCountsNoAnswerOfAPlainAddressOfAServerWithACa() {
        val held = caServerWithAPlainLan()
        held.secure.routes["/healthz"] = { held.secure.send(it, 200, JSONObject().put("ok", true).put("node_id", "other-node").toString()) }
        val taken = TakeOn(held.store, held.sessions, held.probe) { held.logins.forget(it) }.take(held.server.id, "other-node")
        // the plain address still answers with the node saved, which counts for nothing
        assertEquals(listOf("/healthz"), held.plain.paths())
        assertFalse(held.plain.sent("authorization"))
        assertEquals("" to "", taken.ca to taken.learnedCa)
    }

    // What the app sends on its own choice of an address, for a server with a CA.

    private class HeldOfCaServer(val secure: Site, val plain: Site, val store: ServerStore, val server: Server, val sessions: Sessions, val logins: LoginStore, val left: KeysLeft, val probe: (List<String>, Pin?) -> List<ProbeResult>)

    // a saved server with a pinned CA, a plain LAN address listed before its https one, both answering, and a session held;
    // with [keep] a login kept too, and with [byProbe] the CA pinned only by the first probe, as a hand-over pins it
    private var held = 0

    private fun caServerWithAPlainLan(keep: Boolean = false, byProbe: Boolean = false): HeldOfCaServer {
        val secure = Site(TestCerts.leaf(box))
        val plain = Site(null)
        for (site in listOf(secure, plain)) {
            site.routes["/api/v1/logout"] = { site.send(it, 200, """{"ok":true}""") }
            site.routes["/api/v1/users/anna/tokens/42"] = { site.send(it, 200, """{"ok":true,"id":42}""") }
        }
        // a file of its own each time: one node has one record where it has a CA (D39-D)
        val n = held++
        val store = ServerStore(File(tmp.root, "held-$n.json"))
        val id = store.save(JSONObject().put("name", "Home").put("node", NODE).put("lan", plain.base).put("remote", secure.base)).id
        if (!byProbe) store.pinned(id, box.ca)
        val logins = LoginStore(File(tmp.root, "held-logins-$n.json"))
        val clear = object : Sealer {
            override fun seal(plain: ByteArray, aad: ByteArray): ByteArray = plain.copyOf()

            override fun open(sealed: ByteArray, aad: ByteArray): ByteArray = sealed.copyOf()
        }
        val api = api()
        val prober = prober()
        val probe = { urls: List<String>, pin: Pin? ->
            prober.probe(urls, if (byProbe) pin?.copy(ca = box.ca) else pin).also { if (byProbe) store.pinned(id, box.ca) }
        }
        val left = KeysLeft(store, logins, api, {})
        val sessions = Sessions(SessionKeeper(TokenStore(File(tmp.root, "held-tokens.json"), clear)), logins, api, probe, left, {}, contact = { true })
        if (keep) logins.put(id, KeptLogin("anna", NODE, "", byteArrayOf(1), byteArrayOf(2), 42))
        val server = store.get(id)!!
        sessions.put(server, "session-1")
        return HeldOfCaServer(secure, plain, store, server, sessions, logins, left, probe)
    }

    private fun HeldOfCaServer.sentOverHttps(path: String) {
        assertTrue(secure.paths().toString(), path in secure.paths())
        assertFalse("nothing held goes over plain HTTP", plain.sent("authorization"))
    }

    @Test
    fun signOutOfAllGoesToTheHttpsAddressOfAServerWithACa() {
        val held = caServerWithAPlainLan()
        assertEquals(1, held.sessions.signOutAll(listOf(held.server)))
        held.sentOverHttps("/api/v1/logout")
    }

    @Test
    fun aCaTheProbePinsCountsForTheAddressChosen() {
        val all = caServerWithAPlainLan(byProbe = true)
        assertEquals(1, all.sessions.signOutAll(listOf(all.server)))
        all.sentOverHttps("/api/v1/logout")
        val removed = caServerWithAPlainLan(byProbe = true)
        val revoker = Revoker(removed.store, removed.logins, removed.sessions, removed.left, removed.probe, Executor { it.run() }) {}
        revoker.remove(removed.server.id, "", Revoker.ByKey { _, _, then -> then(null) }) { it.getOrThrow() }
        removed.sentOverHttps("/api/v1/logout")
        val off = caServerWithAPlainLan(keep = true, byProbe = true)
        var went: Revoker.Outcome? = null
        Revoker(off.store, off.logins, off.sessions, off.left, off.probe, Executor { it.run() }) {}
            .turnOff(off.server.id, "", Revoker.ByKey { _, _, then -> then(null) }) { went = it.outcome }
        assertEquals(Revoker.Outcome.REVOKED, went)
        off.sentOverHttps("/api/v1/users/anna/tokens/42")
    }

    @Test
    fun aSignOutAskedAtThePlainAddressOfAServerWithACaGoesToItsHttpsOne() {
        val held = caServerWithAPlainLan()
        assertTrue(held.sessions.signOut(held.server, held.plain.base))
        held.sentOverHttps("/api/v1/logout")
    }

    @Test
    fun theRevokerTakesTheHttpsAddressOfAServerWithACa() {
        // Turn off and Remove, asked at the plain address and at none
        for (url in listOf<(HeldOfCaServer) -> String>({ it.plain.base }, { "" })) {
            for (kept in listOf(true, false)) {
                val held = caServerWithAPlainLan(kept)
                val revoker = Revoker(held.store, held.logins, held.sessions, held.left, held.probe, Executor { it.run() }) { held.logins.forget(it) }
                val none = Revoker.ByKey { _, _, then -> then(null) }
                if (kept) {
                    var off: Revoker.Off? = null
                    revoker.turnOff(held.server.id, url(held), none) { off = it }
                    assertEquals(Revoker.Outcome.REVOKED, off!!.outcome)
                    held.sentOverHttps("/api/v1/users/anna/tokens/42")
                } else {
                    revoker.remove(held.server.id, url(held), none) { it.getOrThrow() }
                    held.sentOverHttps("/api/v1/logout")
                }
            }
        }
    }

    @Test
    fun aPageIsHandedNothingAfterTheCertificateChanged() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        site.signedIn()
        site.answers()
        val proven = Proven()
        val api = api(proven)
        // a proof of before, of a certificate the address no longer shows
        proven.passed(caPin(), site.origin, Proven.Pass("SHA256:" + "CD:".repeat(31) + "CD", Vouched.CERT))
        assertTrue("the run's proof stands", api.proves(site.base, caPin()))
        assertEquals(emptyList<String>(), site.paths())
        assertTrue("asked anew, the server answers for what it shows now", api.proves(site.base, caPin(), again = true))
        assertEquals(listOf("/api/v1/server-proof", "/healthz"), site.paths())
        site.answers(node = "another")
        proven.passed(caPin(), site.origin, Proven.Pass("SHA256:" + "CD:".repeat(31) + "CD", Vouched.CERT))
        assertFalse(api.proves(site.base, caPin(), again = true))
    }

    @Test
    fun aRequestUnderTheCaAsksNoAnswer() {
        val site = Site(TestCerts.leaf(box))
        site.signedIn()
        val proven = Proven()
        assertEquals("anna", api(proven).me(site.base, caPin(), "session-1"))
        assertEquals(listOf("/api/v1/me"), site.paths())
        assertNotNull("a page there may be handed the session", proven.pass(caPin(), site.origin))
    }

    @Test
    fun theStoreKeepsWhatWasLearnt() {
        val file = File(tmp.root, "servers.json")
        val store = ServerStore(file)
        val s = store.save(JSONObject().put("name", "Home").put("node", NODE).put("remote", "https://old.example.invalid/"))
        val fp = Fingerprint.of(byteArrayOf(1))
        store.trust(s.id, fp)
        store.pinned(s.id, box.ca)
        store.pinned(s.id, other.ca) // a CA once pinned is not replaced by the hand-over
        assertEquals(box.ca, ServerStore(file).get(s.id)!!.ca)
        assertEquals(CaTrust.fingerprintOf(box.ca), ServerStore(file).get(s.id)!!.toJson().getString("ca_fingerprint"))
        assertFalse("the key itself is not the page's", ServerStore(file).get(s.id)!!.toJson().has("ca"))

        store.newKey(s.id, other.ca)
        assertTrue(ServerStore(file).get(s.id)!!.newKey)
        store.toldNewKey(s.id)
        assertFalse(ServerStore(file).get(s.id)!!.newKey)

        // a redirect for this run: beside the saved address, gone with the process
        store.moved(s.id, "https://old.example.invalid/", "https://now.example.invalid/", false)
        assertTrue(store.get(s.id)!!.has("https://now.example.invalid/"))
        assertFalse(ServerStore(file).get(s.id)!!.has("https://now.example.invalid/"))
        store.moved(s.id, "https://old.example.invalid/", "https://new.example.invalid/", true)
        assertEquals("https://new.example.invalid/", ServerStore(file).get(s.id)!!.remote)
        store.moved(s.id, "https://none.example.invalid/", "https://evil.example.invalid/", true)
        assertFalse(store.get(s.id)!!.has("https://evil.example.invalid/"))

        // another certificate trusted by the user does not take the CA's place (D39-D)
        caKept { store.trust(s.id, Fingerprint.of(byteArrayOf(2))) }
        assertEquals("the new key the old one vouched for stays", other.ca, store.get(s.id)!!.ca)
        assertEquals(fp, store.get(s.id)!!.fp)
        assertTrue(store.get(s.id)!!.toJson().has("ca_fingerprint"))
        // a redirect's target trusted is kept beside the pinned certificate, where there is no CA
        val plain = store.save(JSONObject().put("name", "Plain").put("node", "$NODE-plain").put("remote", "https://plain.example.invalid/")).id
        store.trust(plain, Fingerprint.of(byteArrayOf(2)))
        store.trust(plain, Fingerprint.of(byteArrayOf(3)), follow = "https://moved.example.invalid")
        assertEquals(Fingerprint.of(byteArrayOf(2)), store.get(plain)!!.fp)
        assertEquals(mapOf("https://moved.example.invalid" to Fingerprint.of(byteArrayOf(3))), ServerStore(file).get(plain)!!.followed)
        assertNull(ServerStore(file).get("none"))
    }

    private companion object {
        const val NODE = "node-a"
        val PASSWORD = "test".toCharArray()
    }

    // The reverse proxy's address in the home network (AP ServerTrust, D53-A): dialled under the public name, a name of
    // the site's certificate at a port where nothing listens.
    private val publicUrl = "https://localhost:1/"

    private fun there(site: Site, pin: Pin?, url: String = publicUrl) = prober().probe(listOf(url), pin, site.base).single()

    @Test
    fun theReverseProxysAddressIsDialledUnderThePublicName() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        site.answers()
        assertFalse("nothing at the public address itself", prober().probe(listOf(publicUrl), caPin()).single().ok)
        val r = there(site, caPin())
        assertTrue(r.error, r.ok)
        assertEquals(publicUrl, r.at)
        assertEquals(listOf("/healthz", "/api/v1/server-proof", "/healthz"), site.paths())
        assertTrue("the public name is asked", site.seen.all { it.headers["host"] == "localhost:1" })
    }

    @Test
    fun nothingThePhoneHoldsWidensWhatTheReverseProxysAddressShows() {
        // the box's own certificate, which the pinned CA, a learned key and a pinned certificate each take at its address
        val site = Site(TestCerts.leaf(box))
        val pins = listOf(caPin(), Pin(learned = box.ca, node = NODE, id = "s1"), Pin(fp = site.fp, node = NODE, id = "s1"))
        for (pin in pins) {
            assertFalse(there(site, pin).ok)
            assertEquals(pin.toString(), emptyList<String>(), site.paths())
        }
        val dialer = Dialer().apply { take(publicUrl, site.base) }
        val api = ServerApi("Massimo/test", system, proven = Proven(), learnt = notes, dialer = dialer)
        for (pin in pins) {
            assertThrows(IOException::class.java) { api.me(publicUrl, pin, "session") }
            api.proves(publicUrl, pin, again = true)
            assertEquals(pin.toString(), emptyList<String>(), site.paths())
        }
        assertTrue(notes.got.isEmpty())
    }

    @Test
    fun aCertificateOfAnotherNameIsRefusedAtTheReverseProxysAddress() {
        val site = Site(TestCerts.selfSigned("proxy"), null)
        vouched.add(site.leaf!!.cert)
        site.answers()
        assertFalse(there(site, caPin(), "https://massimo.example.invalid/").ok)
        assertEquals(emptyList<String>(), site.paths())
    }

    @Test
    fun aRedirectAtTheReverseProxysAddressIsNotFollowed() {
        val target = Site(TestCerts.leaf(box))
        val site = Site(TestCerts.leaf(box))
        vouched.add(site.leaf!!.cert)
        vouched.add(target.leaf!!.cert)
        site.redirect("/healthz", 301, "${target.base}healthz")
        val r = there(site, caPin())
        assertFalse(r.ok)
        assertEquals("${R.string.probe_redirect_bad}", r.error)
        assertEquals(emptyList<String>(), target.paths())
    }

    @Test
    fun theAppsRequestsGoToTheAddressTaken() {
        val site = Site(TestCerts.leaf(box))
        vouched.add(site.leaf!!.cert)
        site.routes["/api/v1/me"] = { site.send(it, 200, JSONObject().put("user", JSONObject().put("name", "anna")).toString()) }
        val dialer = Dialer()
        val api = ServerApi("Massimo/test", system, proven = Proven(), learnt = notes, dialer = dialer)
        dialer.take(publicUrl, site.base)
        assertEquals("anna", api.me(publicUrl, caPin(), "session"))
        assertTrue(site.sent("authorization"))
        dialer.take(publicUrl, null)
        assertThrows(IOException::class.java) { api.me(publicUrl, caPin(), "session") }
    }
}
