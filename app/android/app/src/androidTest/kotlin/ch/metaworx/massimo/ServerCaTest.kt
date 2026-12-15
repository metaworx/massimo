// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread

/**
 * A server is trusted by the key of its CA (AP ServerTrust, Block 7): a
 * renewed certificate and another address of the same server ask nothing,
 * and another CA's certificate asks. Such a server is never reached with
 * less (Block 8): not over plain HTTP, and not by a certificate the phone
 * trusts alone.
 */
class ServerCaTest : EmulatorTest() {
    @Test
    fun aRenewalAndANewAddressAskNothingAndAnotherCaAsks() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        val ca = caOf(t)
        assertEquals("the CA pinned at the first contact", ca, server(id).getString("ca_fingerprint"))

        // stands in for a renewal: the certificate the app kept is not the one the server shows, which the CA signed
        val servers = (Rig.app.applicationContext as MassimoApp).servers
        servers.trust(id, OTHER, servers.get(id)!!.ca)
        reloadList()
        ready(id)

        // another address of the same server
        at(id, t.url.replace("127.0.0.1", "localhost"))
        ready(id)
        assertEquals(ca, server(id).getString("ca_fingerprint"))
        openSettings(id)
        section(id, "info")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-certificate .cert-ca")})", "the CA in Server info")
        assertEquals(ca, page.text(row(id) + " .server-certificate .cert-ca"))

        // the other server's address: another CA signed what it shows
        at(id, Rig.b.url)
        page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'cert'", "the other CA's certificate refused")
        page.click(row(id) + " .server-open")
        page.waitFor("document.getElementById('fp-dialog').open", "the trust question")
        assertEquals("the CA trusted until now", ca, page.text("#fp-old"))
        assertEquals("the other server's CA", caOf(Rig.b), page.text("#fp-new"))
        page.click("#fp-cancel")
        assertEquals("Cancel keeps the CA", ca, server(id).getString("ca_fingerprint"))
    }

    @Test
    fun aServerThatDropsToPlainHttpIsNotReached() {
        val id = add(Rig.a, A)
        ready(id)
        Plain(server(id).getString("node")).use { plain ->
            // without a CA the app reads it: what answers there is the server's /healthz
            val control = page.run("return await massimo.probe([${q(plain.url)}], '');", "the probe without a CA") as JSONArray
            assertTrue(control.toString(), control.getJSONObject(0).getBoolean("ok"))
            val asked = plain.asked.get()

            at(id, plain.url)
            page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'offline'", "the plain address refused")
            val refused = Rig.app.getString(R.string.probe_ca_plain)
            assertEquals(refused, page.run("return conn.probes[${q(id)}].error;", "the probe's error"))
            val opened = page.run(
                "try { await massimo.open(${q(id)}, ${q(plain.url)}); return 'opened'; } catch (e) { return e.message; }",
                "open at the plain address",
            )
            assertEquals(refused, opened)
            assertEquals("nothing asked over plain HTTP", asked, plain.asked.get())
        }
    }

    // The emulator has no certificate its own authorities trust, so the phone's trust is stood in for by one that trusts
    // every chain, in the probe and the request that decide whether a page is loaded.
    @Test
    fun aCertificateThePhoneTrustsProvesNothingWithoutTheAnswer() {
        val id = add(Rig.a, A)
        ready(id)
        val pin = (Rig.app.applicationContext as MassimoApp).servers.get(id)!!.pin
        val vouching = Prober.SystemTrust { _, _, _ -> }
        val prober = Prober(AGENT, Texts { text, args -> Rig.app.getString(text, *args) }, vouching)
        val other = Rig.b.url
        assertTrue("the phone's authorities alone take it", prober.probe(listOf(other), null).single().ok)
        assertFalse("its CA is another", prober.probe(listOf(other), pin).single().ok)
        assertFalse(ServerApi(AGENT, vouching).proves(other, pin, again = true))
        assertTrue(ServerApi(AGENT, vouching).proves(Rig.a.url, pin, again = true))
    }

    // Plain is a plain-HTTP server on the emulator's loopback that answers every request as `/healthz` of the server
    // [node] does, and counts them.
    private class Plain(node: String) : Closeable {
        val asked = AtomicInteger()
        private val socket = ServerSocket(0, 8, InetAddress.getByName("127.0.0.1"))
        val url = "http://127.0.0.1:${socket.localPort}/"

        init {
            val body = JSONObject().put("ok", true).put("node_id", node).toString()
            val answer = "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: ${body.toByteArray().size}\r\n" +
                "Connection: close\r\n\r\n" + body
            thread(isDaemon = true) {
                while (!socket.isClosed) {
                    try {
                        socket.accept().use { c ->
                            asked.incrementAndGet()
                            val lines = c.getInputStream().bufferedReader()
                            while (!lines.readLine().isNullOrEmpty()) Unit
                            c.getOutputStream().write(answer.toByteArray())
                        }
                    } catch (e: IOException) {
                        // closed, or a client that gave up
                    }
                }
            }
        }

        override fun close() = socket.close()
    }

    // at saves [url] as the server's LAN address, and reads the list again.
    private fun at(id: String, url: String) {
        page.run(
            "const s = (await massimo.servers()).find((x) => x.id === ${q(id)}); await massimo.save(Object.assign({}, s, { lan: ${q(url)} })); return 1;",
            "the address saved",
        )
        reloadList()
    }

    private companion object {
        const val AGENT = "Massimo/emulator"
        val OTHER = "SHA256:" + List(32) { "00" }.joinToString(":")
    }
}
