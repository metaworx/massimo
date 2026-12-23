// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.Closeable
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.security.MessageDigest
import java.util.Base64
import kotlin.concurrent.thread

/**
 * RouteProxy is one route of the page to the server (AP ServerTrust,
 * Block 13): a CONNECT proxy on 127.0.0.1 alone, at a port of its own,
 * that opens a tunnel to one place only, [authority], `name:port` of the
 * address the page names, by [dial], never by anything a request names, and
 * ends no TLS. A request with another name or port, or that is no CONNECT,
 * is refused, as is one without the password: the phone's other apps can
 * reach the loopback. The head of a request has a size cap and a short
 * time. The tunnels are bounded, and so are, apart from them and few, the
 * connections that have not given the password, the oldest closed for a
 * newer one, so that a program without it takes no tunnel's place.
 * [failed] is told where [dial] reaches nothing.
 */
class RouteProxy(
    private val authority: String,
    private val dial: () -> Socket,
    private val realm: String,
    password: String,
    private val failed: () -> Unit = {},
    private val headMs: Int = HEAD_MS,
    private val maxTunnels: Int = MAX_TUNNELS,
    private val accepted: () -> Unit = {}, // between accept and serve, for the tests
) : Closeable {
    private val server = ServerSocket(0, BACKLOG, InetAddress.getByName(LOOPBACK))

    // Guarded by open: every socket not yet closed, those of them accepted that have not given the password, oldest
    // first, the number of tunnels, and whether the proxy is closed.
    private val open = mutableSetOf<Socket>()
    private val unproven = LinkedHashSet<Socket>()
    private var tunnels = 0
    private var closed = false

    private val expected = ("Basic " + Base64.getEncoder().encodeToString("$USER:$password".toByteArray())).toByteArray()

    /** port is where the proxy listens, the system's choice, new for each route. */
    val port: Int = server.localPort

    init {
        thread(isDaemon = true, name = "massimo-route") {
            while (true) {
                val client = try {
                    server.accept()
                } catch (e: IOException) {
                    break // closed
                }
                accepted()
                val out = synchronized(open) {
                    if (closed) {
                        client
                    } else {
                        open.add(client)
                        unproven.add(client)
                        unproven.firstOrNull()?.takeIf { unproven.size > MAX_UNPROVEN }
                    }
                }
                out?.let(::end)
                if (out === client) continue
                thread(isDaemon = true, name = "massimo-tunnel") {
                    try {
                        serve(client)
                    } catch (e: IOException) {
                        // the other side went
                    } finally {
                        end(client)
                    }
                }
            }
        }
    }

    /**
     * retire stops taking connections at once, and closes the tunnels open
     * after [afterMs]: a request in flight on them may still finish, and
     * one of the page's writes, sent again as its connection closes, runs
     * once by its Idempotency-Key. [then] is told once they are closed.
     */
    fun retire(afterMs: Long, then: () -> Unit = {}) {
        closeQuietly(server)
        if (afterMs <= 0) {
            close()
            return then()
        }
        thread(isDaemon = true, name = "massimo-retire") {
            try {
                Thread.sleep(afterMs)
            } catch (e: InterruptedException) {
                // close now
            }
            close()
            then()
        }
    }

    /** close stops taking connections and closes every tunnel; none opens after it. */
    override fun close() {
        closeQuietly(server)
        val all = synchronized(open) {
            closed = true
            open.toList()
        }
        all.forEach(::end)
    }

    private fun end(s: Socket) {
        synchronized(open) {
            open.remove(s)
            unproven.remove(s)
        }
        close(s)
    }

    // serve answers the requests of one connection: a client refused for want of the password asks again on it.
    private fun serve(client: Socket) {
        client.tcpNoDelay = true
        val input = client.getInputStream()
        val output = client.getOutputStream()
        repeat(ATTEMPTS) {
            val head = head(client, input) ?: return
            val line = head.first().split(' ')
            if (line.size != 3 || !line[2].startsWith("HTTP/1.")) return answer(output, "400 Bad Request")
            if (line[0] != "CONNECT") return answer(output, "405 Method Not Allowed")
            val given = head.drop(1).firstOrNull { it.startsWith("Proxy-Authorization:", ignoreCase = true) }
                ?.substringAfter(':')?.trim().orEmpty().toByteArray()
            if (!MessageDigest.isEqual(given, expected)) {
                output.write(
                    ("HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"$realm\"\r\n" +
                        "Content-Length: 0\r\n\r\n").toByteArray(),
                )
                output.flush()
                return@repeat
            }
            if (!line[1].equals(authority, ignoreCase = true)) return answer(output, "403 Forbidden")
            // one of the tunnels now, and none that a newer connection closes; null where it was closed meanwhile
            val admitted = synchronized(open) {
                if (closed || !unproven.remove(client)) null else (tunnels < maxTunnels).also { if (it) tunnels++ }
            } ?: return
            if (!admitted) return answer(output, "503 Service Unavailable")
            try {
                tunnel(client, input, output)
            } finally {
                synchronized(open) { tunnels-- }
            }
            return
        }
    }

    // head is the request line and the headers of one request, within headMs and MAX_HEAD bytes, null for none.
    private fun head(client: Socket, input: InputStream): List<String>? {
        val deadline = System.nanoTime() + headMs * 1_000_000L
        val buf = StringBuilder()
        while (!buf.endsWith("\r\n\r\n")) {
            val left = (deadline - System.nanoTime()) / 1_000_000L
            if (left <= 0 || buf.length >= MAX_HEAD) return null
            client.soTimeout = left.toInt().coerceAtLeast(1)
            val c = input.read() // a socket timeout ends the connection
            if (c < 0) return null
            buf.append(c.toChar())
        }
        return buf.removeSuffix("\r\n\r\n").toString().split("\r\n")
    }

    private fun tunnel(client: Socket, input: InputStream, output: OutputStream) {
        val upstream = try {
            dial()
        } catch (e: IOException) {
            answer(output, "502 Bad Gateway")
            failed()
            return
        }
        try {
            // closed meanwhile (retire, close): no tunnel opens
            if (!synchronized(open) { !closed && client in open && open.add(upstream) }) return
            output.write("HTTP/1.1 200 Connection established\r\n\r\n".toByteArray())
            output.flush()
            client.soTimeout = 0
            upstream.soTimeout = 0
            upstream.tcpNoDelay = true
            // taken here: either socket may be closed under the tunnel, and what a thread of its own throws ends the app
            val from = upstream.getInputStream()
            val to = upstream.getOutputStream()
            val back = thread(isDaemon = true, name = "massimo-tunnel-back") {
                pump(from, output)
                end(client)
            }
            pump(input, to)
            end(upstream)
            back.join()
        } finally {
            end(upstream)
        }
    }

    private fun pump(from: InputStream, to: OutputStream) {
        val b = ByteArray(BUFFER)
        try {
            while (true) {
                val n = from.read(b)
                if (n < 0) return
                to.write(b, 0, n)
                to.flush()
            }
        } catch (e: IOException) {
            // either side closed
        }
    }

    private fun answer(output: OutputStream, status: String) {
        output.write("HTTP/1.1 $status\r\nContent-Length: 0\r\nConnection: close\r\n\r\n".toByteArray())
        output.flush()
    }

    private fun close(s: Socket) {
        try {
            s.close()
        } catch (e: IOException) {
            // gone already
        }
    }

    private fun closeQuietly(c: Closeable) {
        try {
            c.close()
        } catch (e: IOException) {
            // gone already
        }
    }

    companion object {
        /** LOOPBACK is the one address the proxy listens on, the host of its password's requests too. */
        const val LOOPBACK = "127.0.0.1"

        /** USER is the user name of the proxy's password. */
        const val USER = "massimo"
        private const val BACKLOG = 50
        private const val MAX_TUNNELS = 64
        private const val MAX_UNPROVEN = 8
        private const val MAX_HEAD = 8192
        private const val HEAD_MS = 2000
        private const val ATTEMPTS = 3
        private const val BUFFER = 16 * 1024
    }
}
