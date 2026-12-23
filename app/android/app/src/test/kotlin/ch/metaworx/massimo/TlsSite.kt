// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import com.sun.net.httpserver.HttpsConfigurator
import com.sun.net.httpserver.HttpsServer
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.security.Principal
import java.security.PrivateKey
import java.security.cert.X509Certificate
import java.util.Collections
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLEngine
import javax.net.ssl.X509ExtendedKeyManager

/**
 * TlsSite is a server on the loopback, over TLS with [leaf] and the CA [ca]
 * after it in the chain, or over plain HTTP without a leaf. It keeps every
 * request it received ([seen]) and answers by [routes]; `/healthz` names the
 * server [id]. Its signed answers are [authority]'s. [presents] changes the
 * certificate of the handshakes that follow, as another host at the address
 * would.
 */
open class TlsSite(
    val leaf: TestCerts.Made?,
    ca: TestCerts.Made?,
    host: String,
    private val authority: TestCerts.Made,
    private val id: String,
) {
    /** Seen is a request as it came. */
    class Seen(val path: String, val headers: Map<String, String>, val body: String)

    val seen: MutableList<Seen> = Collections.synchronizedList(mutableListOf())
    val routes = mutableMapOf<String, (HttpExchange) -> Unit>()
    private val server: HttpServer
    val base: String
    val origin: String get() = base.removeSuffix("/")
    val fp: String get() = Fingerprint.of(leaf!!.cert.encoded)
    private val signer by lazy { TestCerts.proofCert(authority) }

    @Volatile private lateinit var shown: Pair<PrivateKey, Array<X509Certificate>>

    init {
        val address = InetSocketAddress(InetAddress.getByName("127.0.0.1"), 0)
        server = if (leaf == null) {
            HttpServer.create(address, 0)
        } else {
            presents(leaf, ca)
            // no key store, which would refuse a chain whose leaf its CA did not sign, as a relay shows one
            val now = object : X509ExtendedKeyManager() {
                private fun alias(keyType: String?) = "server".takeIf { keyType.orEmpty().startsWith("EC") }

                override fun chooseEngineServerAlias(keyType: String?, issuers: Array<Principal>?, engine: SSLEngine?) = alias(keyType)

                override fun chooseServerAlias(keyType: String?, issuers: Array<Principal>?, socket: Socket?) = alias(keyType)

                override fun getServerAliases(keyType: String?, issuers: Array<Principal>?) = alias(keyType)?.let { arrayOf(it) }

                override fun getCertificateChain(alias: String?) = shown.second

                override fun getPrivateKey(alias: String?) = shown.first

                override fun getClientAliases(keyType: String?, issuers: Array<Principal>?): Array<String>? = null

                override fun chooseClientAlias(keyType: Array<String>?, issuers: Array<Principal>?, socket: Socket?): String? = null
            }
            HttpsServer.create(address, 0).apply {
                httpsConfigurator = HttpsConfigurator(SSLContext.getInstance("TLS").apply { init(arrayOf(now), null, null) })
            }
        }
        server.createContext("/") { e ->
            val path = e.requestURI.path
            val body = e.requestBody.readBytes()
            e.setStreams(ByteArrayInputStream(body), null) // the route reads it again
            seen.add(Seen(path, e.requestHeaders.entries.associate { it.key.lowercase() to it.value.joinToString(",") }, body.toString(Charsets.UTF_8)))
            val route = routes[path]
            if (route == null) send(e, 404, "{}") else route(e)
        }
        server.start()
        base = "${if (leaf == null) "http" else "https"}://$host:${server.address.port}/"
        routes["/healthz"] = { send(it, 200, JSONObject().put("ok", true).put("node_id", id).toString()) }
    }

    fun presents(leaf: TestCerts.Made, ca: TestCerts.Made?) {
        shown = leaf.key to listOfNotNull(leaf.cert, ca?.cert).toTypedArray()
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
    fun answers(kind: String = "cert", node: String = id, by: TestCerts.Made = signer, key: String = authority.ca) {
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
