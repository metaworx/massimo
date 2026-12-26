// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.fail
import org.junit.Test
import java.io.ByteArrayOutputStream
import java.io.Closeable
import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.nio.ByteBuffer
import java.security.KeyStore
import java.time.Instant
import java.util.Collections
import java.util.Locale
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec
import javax.net.ssl.KeyManagerFactory
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLServerSocket
import kotlin.concurrent.thread

/**
 * The password confirms a new server (AP AppPages v2.2, Block 31), with the
 * real server and the page's own OPAQUE client: the server is added and
 * signed in at, with a second factor too, and a relay with a CA of its own
 * gets no sign-in out of it; a drop and the page loaded anew end one through
 * the real bridge.
 */
class PasswordConfirmsTest : EmulatorTest() {
    @Test
    fun theRightPasswordAddsTheServerAndSignsIn() {
        val done = signIn(Rig.a.url) as JSONObject
        assertEquals(done.toString(), Rig.user, done.optString("user"))
        val app = Rig.app.applicationContext as MassimoApp
        val saved = app.servers.list().single()
        assertEquals(A, saved.name)
        assertEquals("pinned with the certificate shown", Rig.a.fp, saved.fp)
        assertEquals(done.getJSONObject("server").getString("id"), saved.id)
        assertNotNull("the session is held", app.keeper.get(saved.id, false))
    }

    @Test
    fun aRelayWithACaOfItsOwnGetsNoSignIn() {
        Relay(Rig.a).use { relay ->
            val refused = signIn(relay.url) as JSONObject
            assertEquals(refused.toString(), SignIn.CHECK_FAILED, refused.optString("code"))
            assertEquals("the drop's KE3 alone", listOf(SignIn.NO_KE3), relay.finished.toList())
            assertEquals("nothing saved", 0, (Rig.app.applicationContext as MassimoApp).servers.list().size)
        }
    }

    @Test
    fun aSecondFactorIsAnsweredThroughTheBridge() {
        val user = Rig.user + "-factor"
        val app = Rig.app.applicationContext as MassimoApp
        // signed in once by its password, whose session turns the factor on; the server then removed, to be added anew
        val first = (signIn(Rig.a.url, user) as JSONObject).getJSONObject("server").getString("id")
        val secret = enrol(user, app.keeper.get(first, false)!!)
        app.servers.remove(first)
        app.keeper.forget(first)
        val pending = signIn(Rig.a.url, user) as JSONObject
        val step = pending.getJSONObject("step")
        assertEquals(pending.toString(), "totp", step.getString("second"))
        val id = pending.getJSONObject("server").getString("id")
        assertNull("no session before the code", app.keeper.get(id, false))
        val code = totp(secret, serverTime(), 0)
        val done = page.run(
            "return await massimo.signInSecond(${q(id)}, ${q(Rig.a.url)}, ${q(step.getString("pending"))}, ${q(code)});",
            "the second factor's code",
        ) as JSONObject
        assertEquals(done.toString(), user, done.optString("user"))
        assertNotNull("the session is held", app.keeper.get(id, false))
    }

    @Test
    fun aDropAndAPageLoadedAnewEndTheSignIn() {
        Relay(Rig.a).use { relay ->
            val dropped = start(relay.url)
            page.run("await massimo.signInDrop(${q(dropped)});", "the drop")
            assertEquals("the server is told", listOf(SignIn.NO_KE3), relay.finished.toList())
            assertEquals(SignIn.EXPIRED, finishCode(dropped))

            val left = start(relay.url)
            page.eval("window.massimoBefore = true; setTimeout(() => location.reload(), 0); 1", "the page loaded anew")
            page.waitConnectPage("the connect page loaded anew", "!window.massimoBefore && !!window.massimo")
            if (!Wait.within { relay.finished.size == 2 }) fail("the server was not told of the page loaded anew: ${relay.finished}")
            assertEquals(listOf(SignIn.NO_KE3, SignIn.NO_KE3), relay.finished.toList())
            assertEquals(SignIn.EXPIRED, finishCode(left))
            assertEquals("nothing saved", 0, (Rig.app.applicationContext as MassimoApp).servers.list().size)
        }
    }

    // start begins a sign-in at [url] and gives its handle.
    private fun start(url: String): String = page.run(
        """
        const opaque = await opaqueModule();
        const start = opaque.client.startLogin({ password: ${q(Rig.password)} });
        return (await massimo.signInStart(${q(url)}, ${q(Rig.user)}, start.startLoginRequest, "", "")).handle;
        """.trimIndent(),
        "the start at $url",
    ) as String

    // finishCode is the code signInFinish of [handle] refuses with.
    private fun finishCode(handle: String): String = page.run(
        "try { await massimo.signInFinish(${q(handle)}, ${q(SignIn.NO_KE3)}, ${q(A)}, []); return 'answered'; } catch (e) { return e.code; }",
        "a finish of a handle gone",
    ) as String

    // enrol turns a second factor on for [user] as the user does it, by the API with its session [token], just made
    // by the password, and gives its secret; the code it takes is the step before the server's, so that the current
    // one is left, and it is made anew, once, where a step passed before the server checked it.
    private fun enrol(user: String, token: String): String {
        val host = Host(Rig.a)
        val path = "api/v1/users/$user/second-factor"
        val asked = host.send("POST", path, JSONObject(), token)
        assertEquals("POST /$path", 200, asked.first)
        val secret = asked.second.getString("secret")
        var put = host.send("PUT", path, JSONObject().put("code", totp(secret, asked.third, -1)), token)
        // the server takes the step before, now's and the next, so the step before is good only to the end of now's step;
        // where a step passed between the clock read and the server's check, the code is refused (403)
        // and is sent once more, made by the clock of the refused answer,
        // still the step before, so that the code at 0 stays higher
        if (put.first == 403) put = host.send("PUT", path, JSONObject().put("code", totp(secret, put.third, -1)), token)
        assertEquals("PUT /$path: ${put.second.optString("code")}", 200, put.first)
        return secret
    }

    // serverTime is the server's clock, which a code is made by.
    private fun serverTime(): Instant = Host(Rig.a).send("POST", "api/v1/logout", JSONObject()).third

    // totp is the code of [secret] (base32, in groups) for the 30 s step of [at], [off] steps on (RFC 6238, six digits).
    private fun totp(secret: String, at: Instant, off: Int): String {
        var bits = 0
        var value = 0
        val key = ByteArrayOutputStream()
        for (c in secret.filterNot { it == ' ' }) {
            value = (value shl 5) or "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".indexOf(c)
            bits += 5
            if (bits >= 8) {
                bits -= 8
                key.write(value shr bits and 0xff)
            }
        }
        val mac = Mac.getInstance("HmacSHA1").apply { init(SecretKeySpec(key.toByteArray(), "HmacSHA1")) }
        val sum = mac.doFinal(ByteBuffer.allocate(8).putLong(at.epochSecond / 30 + off).array())
        val from = sum.last().toInt() and 0x0f
        val number = ByteBuffer.wrap(sum, from, 4).int and 0x7fffffff
        return "%06d".format(Locale.ROOT, number % 1_000_000)
    }

    // signIn adds the server at [url] by the suite's password, the OPAQUE client the page's own, and gives what
    // signInFinish answers, or `{code}` where it refuses.
    private fun signIn(url: String, user: String = Rig.user): Any? = page.run(
        """
        const password = ${q(Rig.password)};
        const opaque = await opaqueModule();
        const start = opaque.client.startLogin({ password });
        const s = await massimo.signInStart(${q(url)}, ${q(user)}, start.startLoginRequest, "", "");
        const done = opaque.client.finishLogin({ clientLoginState: start.clientLoginState, loginResponse: s.ke2,
          password, keyStretching: keyStretching(s.ksf) });
        if (!done) throw new Error("KE2 did not open");
        try {
          return await massimo.signInFinish(s.handle, done.finishLoginRequest, ${q(A)}, []);
        } catch (e) {
          return { code: e.code, message: e.message };
        }
        """.trimIndent(),
        "the sign-in at $url",
    )

    /**
     * Relay is a host on the phone's loopback with a CA of its own, a box
     * CA by its name, that passes the sign-in's two requests on to [target]:
     * what it answers is the real server's, the certificate is not.
     */
    private class Relay(private val target: Target) : Closeable {
        private val box = TestCerts.box()
        private val socket: SSLServerSocket
        private val api = ServerApi("Massimo/test", { _, _, _ -> throw java.security.cert.CertificateException("pinned alone") })

        /** finished are the KE3 received. */
        val finished: MutableList<String> = Collections.synchronizedList(mutableListOf())

        val url: String get() = "https://127.0.0.1:${socket.localPort}/"

        init {
            val leaf = TestCerts.leaf(box)
            val password = "test".toCharArray()
            val store = KeyStore.getInstance("PKCS12").apply { load(null, null) }
            store.setKeyEntry("server", leaf.key, password, arrayOf(leaf.cert, box.cert))
            val keys = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm()).apply { init(store, password) }
            val context = SSLContext.getInstance("TLS").apply { init(keys.keyManagers, null, null) }
            socket = context.serverSocketFactory.createServerSocket(0, 0, InetAddress.getByName("127.0.0.1")) as SSLServerSocket
            thread(isDaemon = true) {
                while (!socket.isClosed) {
                    try {
                        socket.accept().use { c ->
                            val (path, body) = read(c.getInputStream())
                            val (status, answer) = answer(path, body)
                            val bytes = answer.toByteArray()
                            c.getOutputStream().write("HTTP/1.1 $status x\r\nContent-Length: ${bytes.size}\r\nConnection: close\r\n\r\n".toByteArray() + bytes)
                        }
                    } catch (_: IOException) {
                        // closed, or a handshake the app broke off
                    }
                }
            }
        }

        private fun answer(path: String, body: String): Pair<Int, String> {
            val pin = Pin(fp = target.fp)
            return when (path) {
                "/api/v1/login/start" -> {
                    val asked = JSONObject(body)
                    200 to api.loginStart(target.url, pin, asked.getString("user"), asked.getString("ke1")).toString()
                }

                "/api/v1/login/finish" -> {
                    val asked = JSONObject(body)
                    finished.add(asked.getString("ke3"))
                    // passed on, so that the real server lets the sign-in go
                    runCatching { api.loginFinish(target.url, pin, asked.getString("login"), asked.getString("ke3")) }
                    401 to "{}"
                }

                else -> 404 to "{}"
            }
        }

        // read is the path and the body of the one request on the connection.
        private fun read(input: InputStream): Pair<String, String> {
            fun line(): String {
                val out = StringBuilder()
                while (true) {
                    val c = input.read()
                    if (c < 0 || c == '\n'.code) return out.toString().trimEnd('\r')
                    out.append(c.toChar())
                }
            }
            val path = line().split(' ').getOrElse(1) { "" }
            var length = 0
            while (true) {
                val header = line()
                if (header.isEmpty()) break
                if (header.startsWith("content-length:", ignoreCase = true)) length = header.substringAfter(':').trim().toInt()
            }
            val body = ByteArray(length)
            var at = 0
            while (at < length) {
                val n = input.read(body, at, length - at)
                if (n < 0) break
                at += n
            }
            return path to String(body, 0, at)
        }

        override fun close() = socket.close()
    }
}
