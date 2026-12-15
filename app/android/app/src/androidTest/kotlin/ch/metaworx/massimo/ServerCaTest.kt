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
import java.util.Collections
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
        // nor does open load it, whatever the page asks
        val asked = page.run(
            "try { await massimo.open(${q(id)}, ${q(Rig.b.url)}); return 'opened'; } catch (e) { return e.message; }",
            "open at the other server's address",
        )
        assertEquals(Rig.app.getString(R.string.err_unproven_learned), asked)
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
        Plain(body = server(id).getString("node")).use { plain ->
            // without a CA the app reads it: what answers there is the server's /healthz
            val control = page.run("return await massimo.probe([${q(plain.url)}], '');", "the probe without a CA") as JSONArray
            assertTrue(control.toString(), control.getJSONObject(0).getBoolean("ok"))
            at(id, plain.url)
            page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'offline'", "the plain address refused")
            val refused = Rig.app.getString(R.string.probe_ca_plain)
            assertEquals(refused, page.run("return conn.probes[${q(id)}].error;", "the probe's error"))
            val opened = page.run(
                "try { await massimo.open(${q(id)}, ${q(plain.url)}); return 'opened'; } catch (e) { return e.message; }",
                "open at the plain address",
            )
            assertEquals(refused, opened)
            plain.onlyAskedWhereItPoints()
        }
    }

    // A server of this release answers plain HTTP from the network with a redirect to https:// on the same port.
    @Test
    fun aPlainAddressThatRedirectsToTheServerStillOpens() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        Plain(to = t.url).use { plain ->
            at(id, plain.url)
            ready(id)
            assertEquals("the address a tap opens", t.url, page.run("return conn.probes[${q(id)}].url;", "the probe's address"))
            assertEquals("the saved address stays", plain.url, server(id).getString("lan"))
            // the open's answer may be lost with the page, which goes
            page.eval("setTimeout(() => massimo.open(${q(id)}, ${q(plain.url)}), 0); 1", "open at the plain address")
            card(t)
            plain.onlyAskedWhereItPoints()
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

    // Plain is a plain-HTTP server on the emulator's loopback that answers every request either as `/healthz` of the
    // server [body] names does, or with a redirect to the `/healthz` of the address [to], and keeps what it was sent.
    private class Plain(body: String = "", to: String = "") : Closeable {
        private val requests: MutableList<List<String>> = Collections.synchronizedList(mutableListOf())
        private val socket = ServerSocket(0, 8, InetAddress.getByName("127.0.0.1"))
        val url = "http://127.0.0.1:${socket.localPort}/"

        init {
            val json = if (to.isEmpty()) JSONObject().put("ok", true).put("node_id", body).toString() else ""
            val status = if (to.isEmpty()) "200 OK\r\nContent-Type: application/json" else "302 Found\r\nLocation: ${to}healthz"
            val answer = "HTTP/1.1 $status\r\nContent-Length: ${json.toByteArray().size}\r\nConnection: close\r\n\r\n$json"
            thread(isDaemon = true) {
                while (!socket.isClosed) {
                    try {
                        socket.accept().use { c ->
                            val lines = c.getInputStream().bufferedReader()
                            val request = mutableListOf<String>()
                            while (true) request.add(lines.readLine()?.takeIf { it.isNotEmpty() } ?: break)
                            requests.add(request)
                            c.getOutputStream().write(answer.toByteArray())
                        }
                    } catch (e: IOException) {
                        // closed, or a client that gave up
                    }
                }
            }
        }

        // onlyAskedWhereItPoints fails where anything but `GET /healthz` came, or a session with it.
        fun onlyAskedWhereItPoints() = synchronized(requests) {
            assertFalse("never asked", requests.isEmpty())
            for (r in requests) {
                assertEquals("GET /healthz HTTP/1.1", r.first())
                assertFalse(r.toString(), r.any { it.startsWith("Authorization:", ignoreCase = true) })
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
