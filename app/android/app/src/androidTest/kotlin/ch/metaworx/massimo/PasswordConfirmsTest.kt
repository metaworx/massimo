// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Test
import java.io.Closeable
import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.security.KeyStore
import java.util.Collections
import javax.net.ssl.KeyManagerFactory
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLServerSocket
import kotlin.concurrent.thread

/**
 * The password confirms a new server (AP AppPages v2.2, Block 31), with the
 * real server and the page's own OPAQUE client: the server is added and
 * signed in at, and a relay with a CA of its own gets no sign-in out of it.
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

    // signIn adds the server at [url] by the suite's password, the OPAQUE client the page's own, and gives what
    // signInFinish answers, or `{code}` where it refuses.
    private fun signIn(url: String): Any? = page.run(
        """
        const password = ${q(Rig.password)};
        const opaque = await opaqueModule();
        const start = opaque.client.startLogin({ password });
        const s = await massimo.signInStart(${q(url)}, ${q(Rig.user)}, start.startLoginRequest, "", "");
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
