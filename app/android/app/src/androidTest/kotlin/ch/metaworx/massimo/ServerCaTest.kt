// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.util.Collections
import kotlin.concurrent.thread

/**
 * A server is trusted by the key of its CA (AP ServerTrust, Block 7): another
 * address of the same server asks nothing, and another CA's certificate asks
 * no question either, it is an error (D39-D). Such a server is never reached with
 * less (Block 8): not over plain HTTP, and not by a certificate the phone
 * trusts alone.
 */
class ServerCaTest : EmulatorTest() {
    @Test
    fun aNewAddressAsksNothingAndAnotherCaIsTheErrorAlone() {
        val t = Rig.a
        val first = add(t, A)
        ready(first)
        val ca = caOf(t)
        assertEquals("the CA pinned at the first contact", ca, server(first).getString("ca_fingerprint"))

        // stands in for a renewal: a kept fingerprint that differs from the certificate shown, which the CA signed. A server
        // with a CA takes no such trust any more (D39-D), so the record is made anew, the fingerprint before the CA (trust before pinned)
        val servers = (Rig.app.applicationContext as MassimoApp).servers
        val key = servers.get(first)!!.ca
        val node = servers.get(first)!!.node
        servers.remove(first)
        val id = servers.save(JSONObject().put("name", A).put("node", node).put("lan", t.url)).id
        servers.trust(id, OTHER, key)
        reloadList()
        ready(id)
        assertEquals("the CA unchanged", ca, server(id).getString("ca_fingerprint"))
        assertTrue("the kept fingerprint differs from the certificate shown", !Fingerprint.same(server(id).getString("fp"), t.fp))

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
        // a tap says the error and asks no question: no sheet, nothing trusted (D39-D)
        page.click(row(id) + " .server-open")
        page.waitFor(
            "!document.getElementById('toast').classList.contains('hidden') && document.getElementById('toast').classList.contains('bad') && " +
                "document.getElementById('toast').textContent.includes(new URL(${q(Rig.b.url)}).host)",
            "the error of another CA, with the address",
        )
        assertEquals("no certificate question", "false", page.eval("document.getElementById('fp-dialog').open", "the trust question's sheet"))
        assertEquals("the CA stays", ca, server(id).getString("ca_fingerprint"))
    }

    // Server b took a new key in place of a stolen one (massimo store new-key, AP ServerTrust, D21-D): an app that pinned
    // its old CA follows to the new one by the statement the old key signed, says so once, and asks nothing.
    @Test
    fun aNewKeyIsFollowedWithTheNoticeAndNoQuestion() {
        val t = Rig.b
        val first = add(t, B)
        ready(first)
        val ca = caOf(t)
        val servers = (Rig.app.applicationContext as MassimoApp).servers
        val node = servers.get(first)!!.node
        servers.remove(first)
        // as a phone that last saw the server before its new key
        val id = servers.save(JSONObject().put("name", B).put("node", node).put("lan", t.url)).id
        servers.trust(id, OTHER, Rig.oldCaB)
        reloadList()

        // By.pkg makes a new selector each time: one takes a text once
        val title = By.pkg(Rig.app.packageName).text(Rig.app.getString(R.string.new_key_title))
        assertTrue("the notice of the new key", Rig.device.wait(Until.hasObject(title), NOTICE_MS))
        assertTrue("it names the server", Rig.device.hasObject(By.pkg(Rig.app.packageName).text(Rig.app.getString(R.string.new_key_text, B))))
        Rig.device.findObject(By.res("android", "button1"))?.click() ?: fail("no OK on the notice")
        assertTrue("the notice goes", Rig.device.wait(Until.gone(title), NOTICE_MS))

        ready(id)
        assertEquals("the new CA is pinned", ca, server(id).getString("ca_fingerprint"))
        assertEquals("no certificate question", "false", page.eval("document.getElementById('fp-dialog').open", "the trust question's sheet"))
        reloadList()
        ready(id)
        assertFalse("told once", Rig.device.hasObject(title))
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
        const val NOTICE_MS = 30_000L
        val OTHER = "SHA256:" + List(32) { "00" }.joinToString(":")
    }
}
