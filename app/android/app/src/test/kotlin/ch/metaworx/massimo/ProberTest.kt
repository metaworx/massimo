// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.security.cert.CertificateException
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate

class ProberTest {
    private val texts = Texts { id, args -> "$id:${args.joinToString(",")}" }
    private val noSystemTrust = Prober.SystemTrust { _, _, _ -> throw CertificateException("not trusted") }
    private val prober = Prober("Massimo/test", texts, noSystemTrust)

    private fun pem(name: String): X509Certificate = javaClass.getResourceAsStream(name)!!.use {
        CertificateFactory.getInstance("X.509").generateCertificate(it) as X509Certificate
    }

    private val cert = pem("/selfsigned.pem")

    // A certificate made for this test, its key thrown away: a subject of
    // two parts, two DNS names and a private address among its names.
    private val withNames = pem("/san.pem")

    @Test
    fun healthzOfAnAddress() {
        assertEquals("http://192.168.1.20:8099/healthz", Prober.healthz("http://192.168.1.20:8099/"))
        assertEquals("https://massimo.example.net/massimo/healthz", Prober.healthz("https://massimo.example.net/massimo/"))
        assertNull(Prober.healthz("http://192.168.1.20:8099"))
        assertNull(Prober.healthz("https://appassets.androidplatform.net/"))
        assertNull(Prober.healthz(""))
    }

    @Test
    fun interpretTheAnswer() {
        val ok = prober.interpret("u/", 200, """{"ok": true, "node_id": "node-a", "version": "massimo v0.1.0"}""", null)
        assertTrue(ok.ok)
        assertEquals("node-a", ok.node)
        assertEquals("massimo v0.1.0", ok.version)
        assertNull(ok.error)

        val noStore = prober.interpret("u/", 200, """{"ok": true, "version": "massimo v0.1.0"}""", null)
        assertTrue(noStore.ok)
        assertEquals("", noStore.node)

        assertEquals(texts.get(R.string.probe_not_massimo), prober.interpret("u/", 200, """{"ok": false}""", null).error)
        assertEquals(texts.get(R.string.probe_not_massimo), prober.interpret("u/", 200, "<html>", null).error)
        assertEquals(texts.get(R.string.probe_status, 503), prober.interpret("u/", 503, "", null).error)
    }

    @Test
    fun theEyeIsReadFromTheAnswer() {
        fun reveal(body: String) = prober.interpret("u/", 200, body, null).passwordReveal
        assertEquals(true, reveal("""{"ok": true, "password_reveal": true}"""))
        assertEquals(false, reveal("""{"ok": true, "password_reveal": false}"""))
        assertEquals("a server before the setting: as the server's page reads it, on", true, reveal("""{"ok": true}"""))
        assertEquals("not a boolean: as the server's page reads it, on", true, reveal("""{"ok": true, "password_reveal": null}"""))
        assertEquals("not a boolean: on", true, reveal("""{"ok": true, "password_reveal": "false"}"""))
        assertNull("not ok", reveal("""{"ok": false, "password_reveal": true}"""))
        assertNull("not a server's answer", reveal("<html>"))
        assertNull("not 200", prober.interpret("u/", 503, """{"ok": true, "password_reveal": true}""", null).passwordReveal)
        assertEquals(false, ProbeResult("u/", ok = true, passwordReveal = false).toJson().getBoolean("password_reveal"))
        assertEquals(true, ProbeResult("u/", ok = true, passwordReveal = true).toJson().getBoolean("password_reveal"))
        assertFalse(ProbeResult("u/", ok = false).toJson().has("password_reveal"))
    }

    @Test
    fun theContractMinAndTheFeaturesAreReadFromTheAnswer() {
        fun read(body: String) = prober.interpret("u/", 200, body, null)
        val with = read("""{"ok": true, "app_contract": {"min": 14}, "features": {"key_proof": "1.0", "vwt": "1.1"}}""")
        assertEquals(14, with.appMin)
        assertEquals(mapOf("key_proof" to "1.0", "vwt" to "1.1"), with.features)
        assertEquals("a server before the field: none", 0, read("""{"ok": true}""").appMin)
        assertEquals(emptyMap<String, String>(), read("""{"ok": true}""").features)
        assertEquals("no number: none", 0, read("""{"ok": true, "app_contract": {"min": "14"}}""").appMin)
        assertEquals("not above 0: none", 0, read("""{"ok": true, "app_contract": {"min": 0}}""").appMin)
        assertEquals("negative: none", 0, read("""{"ok": true, "app_contract": {"min": -2}}""").appMin)
        assertEquals("not an object: none", 0, read("""{"ok": true, "app_contract": 14}""").appMin)
        assertEquals("not an object: none", emptyMap<String, String>(), read("""{"ok": true, "features": ["key_proof"]}""").features)
        val json = with.toJson()
        assertEquals(14, json.getInt("app_min"))
        assertEquals("1.1", json.getJSONObject("features").getString("vwt"))
        assertEquals(0, read("""{"ok": true}""").toJson().getInt("app_min"))
        assertEquals("an ok answer with none has an empty map", 0, read("""{"ok": true}""").toJson().getJSONObject("features").length())
        // any answer that is not ok carries none
        val failed = listOf(
            prober.interpret("u/", 503, """{"ok": true, "app_contract": {"min": 14}, "features": {"vwt": "1"}}""", null),
            read("""{"ok": false, "app_contract": {"min": 14}, "features": {"vwt": "1"}}"""),
            read("<html>"),
        )
        for (r in failed) {
            assertEquals(0, r.appMin)
            assertEquals(emptyMap<String, String>(), r.features)
            assertFalse(r.toJson().has("app_min"))
            assertFalse(r.toJson().has("features"))
        }
    }

    @Test
    fun maintenanceModeIsReadFromTheAnswer() {
        fun read(body: String) = prober.interpret("u/", 200, body, null)
        val on = read("""{"ok": true, "maintenance": true}""")
        assertTrue(on.maintenance)
        assertEquals(true, on.toJson().get("maintenance"))
        val off = listOf(
            read("""{"ok": true}"""),
            read("""{"ok": true, "maintenance": false}"""),
            read("""{"ok": true, "maintenance": "true"}"""),
            read("""{"ok": false, "maintenance": true}"""),
            prober.interpret("u/", 503, """{"ok": true, "maintenance": true}""", null),
        )
        for (r in off) {
            assertFalse(r.maintenance)
            assertFalse("written only where true", r.toJson().has("maintenance"))
        }
    }

    @Test
    fun resultAsTheContractWritesIt() {
        val plain = ProbeResult("http://192.168.1.20/", ok = true, node = "n", version = "v").toJson()
        assertFalse(plain.has("fingerprint"))
        assertFalse(plain.has("trusted"))
        assertFalse(plain.has("error"))

        val fp = Fingerprint.of(byteArrayOf(1))
        val untrusted = ProbeResult("https://192.168.1.20/", ok = false, tls = Tls(fp, selfSigned = true, trusted = false), error = "x").toJson()
        assertEquals(false, untrusted.get("trusted"))
        assertEquals(true, untrusted.get("self_signed"))
        assertEquals(fp, untrusted.get("fingerprint"))
        assertFalse("no error where the certificate is not trusted", untrusted.has("error"))

        val down = ProbeResult("https://192.168.1.20/", ok = false, tls = Tls(fp, false, true), error = "down").toJson()
        assertEquals("down", down.get("error"))
        assertFalse("no details where the handshake read none", down.has("subject"))

        val details = CertDetails("CN=massimo", "CN=massimo", listOf("massimo.local", "192.168.1.20"), "2026-11-01T00:00:00Z", "2027-11-01T00:00:00Z")
        val shown = ProbeResult("https://192.168.1.20/", ok = true, node = "n", tls = Tls(fp, true, true, details)).toJson()
        assertEquals("CN=massimo", shown.get("subject"))
        assertEquals("CN=massimo", shown.get("issuer"))
        assertEquals(listOf("massimo.local", "192.168.1.20"), shown.getJSONArray("names").let { a -> List(a.length()) { a.getString(it) } })
        assertEquals("2026-11-01T00:00:00Z", shown.get("not_before"))
        assertEquals("2027-11-01T00:00:00Z", shown.get("not_after"))
    }

    @Test
    fun theCertificatesDetails() {
        val d = CertDetails.of(withNames)
        assertEquals("CN=massimo.example.net,O=Massimo Test", d.subject)
        assertEquals("its own issuer", d.subject, d.issuer)
        assertEquals(listOf("massimo.example.net", "massimo.local", "192.168.1.20"), d.names)
        assertEquals("2026-11-20T20:55:53Z", d.notBefore)
        assertEquals("2036-11-17T20:55:53Z", d.notAfter)

        val bare = CertDetails.of(cert)
        assertEquals("CN=massimo-test", bare.subject)
        assertEquals("a certificate without names has none", emptyList<String>(), bare.names)
        assertEquals("2126-10-16T03:39:06Z", bare.notAfter)
    }

    @Test
    fun aPinnedCertificateIsTrusted() {
        val fp = Fingerprint.of(cert.encoded)
        val tm = PinningTrustManager(noSystemTrust, "192.168.1.20", fp)
        tm.checkServerTrusted(arrayOf(cert), "ECDHE_ECDSA")
        assertEquals(Tls(fp, selfSigned = true, trusted = true, cert = CertDetails.of(cert)), tm.seen())
    }

    @Test
    fun anotherCertificateIsRefusedAndReported() {
        val other = Fingerprint.of(byteArrayOf(9))
        val tm = PinningTrustManager(noSystemTrust, "192.168.1.20", other)
        try {
            tm.checkServerTrusted(arrayOf(cert), "ECDHE_ECDSA")
            fail("trusted")
        } catch (e: CertificateException) {
            // refused in the handshake
        }
        assertEquals("refused, and still reported with its details", Tls(Fingerprint.of(cert.encoded), selfSigned = true, trusted = false, cert = CertDetails.of(cert)), tm.seen())
    }

    @Test
    fun theSystemsTrustCounts() {
        var host = ""
        val tm = PinningTrustManager({ _, _, h -> host = h }, "massimo.example.net", null)
        tm.checkServerTrusted(arrayOf(cert), "ECDHE_ECDSA")
        assertEquals("massimo.example.net", host)
        assertTrue(tm.seen()!!.trusted)
    }

    @Test
    fun noCertificateIsRefused() {
        val tm = PinningTrustManager(noSystemTrust, "h", null)
        try {
            tm.checkServerTrusted(emptyArray(), "RSA")
            fail("trusted")
        } catch (e: CertificateException) {
            assertNull(tm.seen())
        }
    }

    @Test
    fun probeAPlainServer() {
        var agent: String? = null
        val server = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        server.createContext("/healthz") { ex ->
            agent = ex.requestHeaders.getFirst("User-Agent")
            val body = """{"ok": true, "node_id": "node-a", "version": "massimo v0.1.0"}""".toByteArray()
            ex.sendResponseHeaders(200, body.size.toLong())
            ex.responseBody.use { it.write(body) }
        }
        server.createContext("/") { ex ->
            ex.sendResponseHeaders(404, -1)
            ex.close()
        }
        server.start()
        try {
            val base = "http://127.0.0.1:${server.address.port}"
            val closed = ServerSocket(0).use { it.localPort }
            val got = prober.probe(listOf("$base/", "$base/other/", "http://127.0.0.1:$closed/", "nonsense"), null)
            assertEquals(4, got.size)
            assertEquals("Massimo/test", agent)
            assertTrue(got[0].ok)
            assertEquals("node-a", got[0].node)
            assertNull(got[0].tls)
            assertEquals(texts.get(R.string.probe_status, 404), got[1].error)
            assertFalse(got[2].ok)
            assertTrue(got[2].error!!.startsWith("${R.string.probe_unreachable}:"))
            assertEquals(texts.get(R.string.err_bad_address, "nonsense"), got[3].error)
            assertEquals(listOf("$base/", "$base/other/", "http://127.0.0.1:$closed/", "nonsense"), got.map { it.url })
        } finally {
            server.stop(0)
        }
    }

    // AP ServerTrust, the owner's finding 2: a name that cannot be looked up, as without internet, is one plain sentence.
    @Test
    fun aNameThatCannotBeLookedUpIsSaidPlainly() {
        val got = prober.probe(listOf("https://nowhere.invalid/"), null).single()
        assertEquals(texts.get(R.string.probe_no_name), got.error)
        assertTrue(got.unreached)
    }

    @Test
    fun aServerThatDoesNotAnswerTimesOut() {
        // the server's answer held back until the probe has ended, so that
        // the probe's end is its own timeout's, however slow the host
        val answer = HeldAnswer("""{"ok": true, "node_id": "node-a"}""".toByteArray())
        val server = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        server.createContext("/healthz") { ex ->
            val body = answer.answer()
            ex.sendResponseHeaders(200, body.size.toLong())
            ex.responseBody.use { it.write(body) }
        }
        server.start()
        try {
            val got = prober.probe(listOf("http://127.0.0.1:${server.address.port}/"), null)
            assertEquals(texts.get(R.string.probe_timeout), got.single().error)
            assertFalse("the probe waited for the server's answer", answer.given)
        } finally {
            answer.letGo()
            server.stop(0)
        }
    }

    @Test
    fun nothingConnectsOnceTheListsExitStopped() {
        // AP MobileApp D134-A: one() answers a result that is not ok, without a connection
        val hits = java.util.concurrent.atomic.AtomicInteger()
        val server = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)
        server.createContext("/healthz") { ex ->
            hits.incrementAndGet()
            val body = """{"ok": true, "node_id": "node-a"}""".toByteArray()
            ex.sendResponseHeaders(200, body.size.toLong())
            ex.responseBody.use { it.write(body) }
        }
        server.start()
        try {
            val base = "http://127.0.0.1:${server.address.port}/"
            val exited = java.util.concurrent.atomic.AtomicBoolean(true)
            val stopped = Prober("Massimo/test", texts, noSystemTrust, exited::get)
            val got = stopped.probe(listOf(base, "${base}other/"), null)
            assertEquals(listOf(base, "${base}other/"), got.map { it.url })
            assertTrue("none ok: $got", got.none { it.ok })
            assertTrue("no certificate seen", got.all { it.tls == null })
            assertEquals("nothing connected", 0, hits.get())
            exited.set(false)
            assertTrue("not stopped: asked as before", stopped.probe(listOf(base), null).single().ok)
            assertEquals(1, hits.get())
        } finally {
            server.stop(0)
        }
    }
}
