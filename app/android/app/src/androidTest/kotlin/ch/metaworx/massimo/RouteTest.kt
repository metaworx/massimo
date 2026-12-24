// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.net.ConnectivityManager
import android.webkit.WebView
import androidx.test.uiautomator.By
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.Closeable
import java.io.File
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.URI
import java.security.MessageDigest
import java.util.Collections
import java.util.Date
import java.util.concurrent.atomic.AtomicInteger
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocket
import kotlin.concurrent.thread

/**
 * A server with a public address and a pinned CA keeps one page, the public
 * one, at home and away (AP ServerTrust, Block 13). The public address is
 * server a at 10.0.2.2, the emulator's name for the host, which its
 * certificate names; the home address is a relay of the test's own on the
 * emulator's loopback, which the test closes to leave home. The reverse
 * proxy at home (D53-A) is such a relay too, to server a with its CA added
 * to the phone as a user's authority, which the debug build trusts and
 * stands for a public certificate's.
 */
class RouteTest : EmulatorTest() {
    private val route get() = (Rig.app.applicationContext as MassimoApp).route

    // The tests that expect the way at home have the public address answer as well: the head start of 50 ms would
    // decide them by a race. A way at home that fails still has the public address asked at once.
    @Before
    fun homeFirst() {
        homeHeadStartMs = MOVE_MS
    }

    @After
    fun homeHeadStartAsShipped() {
        homeHeadStartMs = Routes.HEAD_MS
    }

    @Test
    fun onePageAtHomeAndAway() {
        val away = Target("https://10.0.2.2:${URI(Rig.a.url).port}/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(away.url, home.url)
            tap(id)
            card(away)
            assertTrue("through the way at home", home.count() > 0)
            assertEquals(home.url, route.base(id))
            proxyAsksItsPassword()
            signIn(away, A, keep = false)
            page.eval("window.__massimoRouteMark = true; 1", "a mark on the page")

            // away from home: the relay gone, the page moves to the public address on the request that fails
            home.close()
            Wait.until("the public way", MOVE_MS) { route.base(id) == away.url }
            stays(away, "on the public way")

            // home again: the network changes, Wi-Fi off and on, and the page moves back; an emulator may have no mobile
            // data to take over meanwhile
            home.open()
            val before = home.count()
            val networks = Rig.app.getSystemService(ConnectivityManager::class.java)
            val wifi = networks.activeNetwork
            try {
                Rig.device.executeShellCommand("svc wifi disable")
                Wait.until("Wi-Fi gone", MOVE_MS) { networks.activeNetwork != wifi }
            } finally {
                Rig.device.executeShellCommand("svc wifi enable")
            }
            Wait.until("the way at home again", MOVE_MS) { route.base(id) == home.url }
            stays(away, "on the way at home again")
            Wait.until("through the way at home", MOVE_MS) { home.count() > before }

            // leaving the page ends the way, and it is taken again at the next tap, the session still held
            toList()
            assertNull(route.base(id))
            assertNull(route.port)
            tap(id)
            signedIn(away)
            assertEquals(home.url, route.base(id))

            // and at the app's next start, the first server added being opened at start
            toList()
            relaunch()
            signedIn(away)
            assertEquals(home.url, route.base(id))
        }
    }

    // A box's address the app learned of (D45-A), put into the record as the answer of GET /api/v1/app-link is kept: where
    // the public address does not answer, the list finds the server there and opens its public page through it.
    @Test
    fun aLearnedAddressIsTheWayWhereThePublicOneFails() {
        val dead = Target("https://10.0.2.2:$DEAD_PORT/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(Rig.a.url, "")
            val servers = (Rig.app.applicationContext as MassimoApp).servers
            val node = servers.get(id)!!.node
            servers.save(servers.get(id)!!.toJson().put("lan", "").put("remote", dead.url))
            servers.home(id, node, listOf(home.url))
            reloadList()
            tap(id)
            card(dead)
            assertTrue("through the learned way", home.count() > 0)
            assertEquals(home.url, route.base(id))
            signIn(dead, A, keep = false)
        }
    }

    // The reverse proxy's address at home (D53-A), as GET /api/v1/app-link's proxy_lan is kept: where the public address
    // does not answer, it is dialled under the public name, by the app's own requests with their proxy's password, and by
    // the page, and only the system's check counts.
    @Test
    fun theReverseProxysAddressIsTheWayWhereThePublicOneFails() {
        val dead = Target("https://10.0.2.2:$DEAD_PORT/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { proxy ->
            trusting(Rig.a) {
                val id = keep(Rig.a.url, "")
                announce(id, dead.url, proxy.url)
                tapPublic(id)
                card(dead)
                assertTrue("through the reverse proxy's address", proxy.count() > 0)
                assertEquals(dead.url, route.base(id))
                assertEquals(proxy.url, route.route(id)?.via)
                signIn(dead, A, keep = false)
            }
        }
    }

    // The box's address at home is another host's now, as where the phone's network changed without a word: the page's
    // next request is shown a certificate the app does not take there, and the way is chosen again, without a dialog.
    @Test
    fun aBoxsWayThatShowsAnotherCertificateIsChosenAgain() {
        val away = Target("https://10.0.2.2:${URI(Rig.a.url).port}/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(away.url, home.url)
            tap(id)
            card(away)
            signIn(away, A, keep = false)
            assertEquals(home.url, route.base(id))
            page.eval("window.__massimoRouteMark = true; 1", "a mark on the page")
            home.lead(URI(Rig.b.url).port)
            Wait.until("the public way", MOVE_MS) {
                page.eval("fetch('healthz', { cache: 'no-store' }).catch(() => {}); 1", "a request of the page's")
                route.base(id) == away.url
            }
            stays(away, "on the public way")
        }
    }

    // As above where no other way answers, the server's public address gone: the user is told of the certificate, not
    // only that the server is not reached.
    @Test
    fun aBoxsWayWithAnotherCertificateAndNoOtherWaySaysSo() {
        val dead = Target("https://10.0.2.2:$DEAD_PORT/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(Rig.a.url, home.url)
            val servers = (Rig.app.applicationContext as MassimoApp).servers
            servers.save(servers.get(id)!!.toJson().put("remote", dead.url))
            reloadList()
            tap(id)
            card(dead)
            signIn(dead, A, keep = false)
            assertEquals(home.url, route.base(id))
            home.lead(URI(Rig.b.url).port)
            val title = Rig.app.getString(R.string.cert_changed_title)
            Wait.until("the dialog \"$title\"", MOVE_MS) {
                Rig.device.hasObject(By.text(title)) || run {
                    page.eval("fetch('healthz', { cache: 'no-store' }).catch(() => {}); 1", "a request of the page's")
                    false
                }
            }
            Rig.device.findObject(By.res("android", "button1"))?.click() ?: fail("no OK on the dialog")
            list()
        }
    }

    // The page itself loaded anew meets the other certificate: the way is chosen again, and the page is shown by it.
    @Test
    fun aPageLoadedAnewOnAWayThatShowsAnotherCertificateIsShownByTheNext() {
        val away = Target("https://10.0.2.2:${URI(Rig.a.url).port}/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(away.url, home.url)
            tap(id)
            card(away)
            signIn(away, A, keep = false)
            assertEquals(home.url, route.base(id))
            page.eval("window.__massimoRouteMark = true; 1", "a mark on the page")
            home.lead(URI(Rig.b.url).port)
            page.eval("location.reload(); 1", "the page loaded anew")
            Wait.until("the public way", MOVE_MS) { route.base(id) == away.url }
            page.waitFor("location.href.startsWith(${q(away.url)}) && !window.__massimoRouteMark && !!document.querySelector('.pile')", "the page shown by the public way", MOVE_MS)
            signedIn(away)
        }
    }

    // Another program on the phone answers on the loopback in the proxy's name, its realm read from a 407 of the proxy's:
    // a page that loads from it while a way is used, one without the server's content policy, is not made to give it the
    // password.
    @Test
    fun aProgramOnTheLoopbackGetsNoPasswordOfTheProxys() {
        val away = Target("https://10.0.2.2:${URI(Rig.a.url).port}/", Rig.a.fp)
        Relay(URI(Rig.a.url).port).use { home ->
            val id = keep(away.url, home.url)
            tap(id)
            card(away)
            assertEquals(home.url, route.base(id))
            Impostor(proxysRealm()).use { other ->
                val at = "127.0.0.1:${other.port}"
                val html = """
                    <script>
                    window.__done = [];
                    const done = (what) => () => window.__done.push(what);
                    const el = (tag, what, src) => { const e = document.createElement(tag); e.onload = e.onerror = done(what); e.src = src; document.documentElement.appendChild(e); };
                    el('img', 'img', 'http://$at/img');
                    el('img', 'name', 'http://localhost:${other.port}/name');
                    el('iframe', 'frame', 'http://$at/frame');
                    fetch('http://$at/fetch', { mode: 'no-cors', credentials: 'include' }).then(done('fetch'), done('fetch'));
                    try { const w = new WebSocket('ws://$at/socket'); w.onclose = done('socket'); } catch (e) { done('socket')(); }
                    </script>
                """.trimIndent()
                sc.onActivity { it.findViewById<WebView>(R.id.web).loadDataWithBaseURL(away.url, html, "text/html", "utf-8", null) }
                page.waitFor("!!window.__done && window.__done.length === 5", "every load ended")
                assertEquals("a password was given, for", emptyList<String>(), other.passworded())
            }
        }
    }

    // A host at the proxy's address that shows a certificate the app's pinned CA signed, but the system does not trust, as
    // server a itself does where its CA is not among the phone's authorities, is no way: only the system's check counts
    // there, and the server is opened at its public address.
    @Test
    fun aHostAtTheProxysAddressThatFailsTheSystemsCheckIsNoWay() {
        Relay(URI(Rig.a.url).port).use { hostile ->
            val id = keep(Rig.a.url, "")
            announce(id, Rig.a.url, hostile.url)
            tapPublic(id)
            card(Rig.a)
            Wait.until("the address tried", MOVE_MS) { hostile.count() > 0 }
            assertNull(route.route(id)?.via)
            signIn(Rig.a, A, keep = false)
        }
    }

    // proxysRealm is the realm the app's proxy asks with, as any program on the phone reads it from the port.
    private fun proxysRealm(): String = Socket("127.0.0.1", route.port!!).use { c ->
        c.soTimeout = 5000
        c.getOutputStream().write("CONNECT 10.0.2.2:443 HTTP/1.1\r\n\r\n".toByteArray())
        val lines = c.getInputStream().bufferedReader().let { r -> generateSequence { r.readLine() }.takeWhile { it.isNotEmpty() }.toList() }
        lines.first { it.startsWith("Proxy-Authenticate:") }.substringAfter("realm=\"").substringBefore('"')
    }

    // Impostor asks each request on the emulator's loopback for a password in [realm], and notes which came with one.
    private class Impostor(private val realm: String) : Closeable {
        private val server = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
        private val got = Collections.synchronizedList(mutableListOf<String>())
        val port = server.localPort

        init {
            thread(isDaemon = true) {
                while (!server.isClosed) {
                    val client = try {
                        server.accept()
                    } catch (e: IOException) {
                        break
                    }
                    thread(isDaemon = true) { serve(client) }
                }
            }
        }

        private fun serve(client: Socket) {
            try {
                client.use {
                    val head = it.getInputStream().bufferedReader()
                    val first = head.readLine() ?: return
                    while (true) {
                        val line = head.readLine() ?: return
                        if (line.isEmpty()) break
                        if (line.startsWith("Authorization:", ignoreCase = true)) got.add(first.split(' ')[1])
                    }
                    it.getOutputStream().write(
                        ("HTTP/1.1 401 Unauthorized\r\nWWW-Authenticate: Basic realm=\"$realm\"\r\nContent-Length: 0\r\n" +
                            "Connection: close\r\n\r\n").toByteArray(),
                    )
                }
            } catch (e: IOException) {
                // the other side went
            }
        }

        fun passworded(): List<String> = got.toList()

        override fun close() = server.close()
    }

    // tapPublic taps the server [id] once the list found it at its public address, as it does by the reverse proxy's too.
    private fun tapPublic(id: String) {
        page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'remote'", "the server's probe at its public address")
        page.click(row(id) + " .server-open")
    }

    // announce makes [remote] the public address of the server [id] and keeps [proxy] as the reverse proxy's address at
    // home, as the answer of GET /api/v1/app-link is kept, and loads the list anew.
    private fun announce(id: String, remote: String, proxy: String) {
        val servers = (Rig.app.applicationContext as MassimoApp).servers
        val node = servers.get(id)!!.node
        servers.save(servers.get(id)!!.toJson().put("lan", "").put("remote", remote))
        servers.home(id, node, emptyList(), listOf(proxy))
        reloadList()
    }

    // trusting runs [work] with the CA of [t] among the phone's authorities added by a user, which a shell of the
    // userdebug image can write and take away.
    private fun trusting(t: Target, work: () -> Unit) {
        val seen = LeafRecorder()
        val tls = SSLContext.getInstance("TLS").apply { init(null, arrayOf(seen), null) }
        val at = URI(t.url)
        (tls.socketFactory.createSocket(at.host, at.port) as SSLSocket).use { it.startHandshake() }
        val ca = CaTrust.boxCa(seen.chain, Date()) ?: throw AssertionError("${t.url} shows no box CA")
        // the name the system looks a certificate up by: OpenSSL's old hash of its subject
        val hash = MessageDigest.getInstance("MD5").digest(ca.subjectX500Principal.encoded)
        val name = "%02x%02x%02x%02x.0".format(hash[3], hash[2], hash[1], hash[0])
        val file = File(Rig.app.cacheDir, name).apply { writeBytes(ca.encoded) }
        val dir = "/data/misc/user/0/cacerts-added"
        try {
            for (command in listOf("mkdir -p $dir", "chmod 755 $dir", "cp ${file.absolutePath} $dir/$name", "chmod 644 $dir/$name", "restorecon -R $dir")) {
                Rig.device.executeShellCommand("su 0 $command")
            }
            assertTrue("the authority was not added: the image has no su", Rig.device.executeShellCommand("su 0 ls $dir").contains(name))
            work()
        } finally {
            Rig.device.executeShellCommand("su 0 rm -f $dir/$name")
            file.delete()
        }
    }

    // keep adds server a with [remote] as its public address and [lan] as its home one, its CA pinned at the first
    // contact, and returns its id once the list's probe found it.
    private fun keep(remote: String, lan: String): String {
        val id = page.run(
            """
            const [r] = (await massimo.probe([${q(remote)}], ${q(Rig.a.fp)})) || [];
            if (!r || !r.ok) throw new Error("the probe found " + JSON.stringify(r));
            const s = await massimo.save({ name: ${q(A)}, node: r.node || "", lan: ${q(lan)}, remote: ${q(remote)}, fp: "", ask: "start", push: false, start: false });
            await massimo.trust(s.id, ${q(Rig.a.fp)});
            return s.id;
            """.trimIndent(),
            "adding the server",
        ) as String
        reloadList()
        Wait.until("the server's CA pinned") { server(id).optString("ca_fingerprint").isNotEmpty() }
        // The relay stands for home on the emulator's loopback, which no network's range holds: the network is kept as
        // one a way at home answered on, so that it looks like home (AP ServerTrust, D54-D).
        val app = Rig.app.applicationContext as MassimoApp
        val network = DeviceNet.current(app)!!.facts.keys()
        assertTrue("the network says nothing of itself", network.isNotEmpty())
        app.servers.homeNet(id, app.servers.get(id)!!.node, network)
        return id
    }

    // stays fails where the page was loaded again or lost its sign-in, or does not reach its server, [what] said.
    private fun stays(t: Target, what: String) {
        signedIn(t)
        assertEquals("$what: the page was not loaded again", "true", page.eval("window.__massimoRouteMark === true", "the mark"))
        val who = page.run("const r = await fetch('api/v1/me', { headers: { Authorization: 'Bearer ' + state.token } }); return r.status;", "who $what")
        assertEquals("$what: a request of the page's", 200, who)
    }

    // Another program on the phone reaching the port gets nothing without the process's password.
    private fun proxyAsksItsPassword() {
        val port = route.port!!
        for (auth in listOf("", "Proxy-Authorization: Basic bWFzc2ltbzpndWVzcw==\r\n")) {
            Socket("127.0.0.1", port).use { c ->
                c.soTimeout = 5000
                c.getOutputStream().write("CONNECT 10.0.2.2:${URI(Rig.a.url).port} HTTP/1.1\r\n$auth\r\n".toByteArray())
                assertEquals("HTTP/1.1 407 Proxy Authentication Required", c.getInputStream().bufferedReader().readLine())
            }
        }
    }

    // Relay passes each connection to its port on the emulator's loopback on to the host's [to].
    private class Relay(@Volatile private var to: Int) : Closeable {
        private val sockets = Collections.synchronizedSet(mutableSetOf<Socket>())
        private val taken = AtomicInteger()
        private var server = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
        private val port = server.localPort
        val url = "https://127.0.0.1:$port/"

        init {
            serve(server)
        }

        fun count(): Int = taken.get()

        fun open() {
            server = ServerSocket().apply {
                reuseAddress = true
                bind(InetSocketAddress(InetAddress.getByName("127.0.0.1"), port), 50)
            }
            serve(server)
        }

        private fun serve(from: ServerSocket) = thread(isDaemon = true) {
            while (!from.isClosed) {
                val client = try {
                    from.accept()
                } catch (e: IOException) {
                    break
                }
                taken.incrementAndGet()
                thread(isDaemon = true) {
                    try {
                        val host = Socket("10.0.2.2", to)
                        sockets.add(client)
                        sockets.add(host)
                        thread(isDaemon = true) { pump(host, client) }
                        pump(client, host)
                    } catch (e: IOException) {
                        client.close()
                    }
                }
            }
        }

        private fun pump(from: Socket, into: Socket) {
            try {
                from.getInputStream().copyTo(into.getOutputStream())
            } catch (e: IOException) {
                // closed
            } finally {
                from.close()
                into.close()
            }
        }

        // lead has the connections from now on go to the host's [port], and ends those open.
        fun lead(port: Int) {
            to = port
            drop()
        }

        override fun close() {
            server.close()
            drop()
        }

        private fun drop() {
            synchronized(sockets) { sockets.toList() }.forEach { it.close() }
            sockets.clear()
        }
    }

    private companion object {
        /** DEAD_PORT is a port of the host where nothing listens, one the WebView does not refuse to use. */
        const val DEAD_PORT = 61999

        const val MOVE_MS = 90_000L
    }
}
