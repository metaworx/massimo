// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.net.Authenticator
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.PasswordAuthentication
import java.net.Proxy
import java.net.URI
import java.net.URL
import java.net.URLConnection
import java.util.concurrent.ConcurrentHashMap

/**
 * A connection of the app's own, [publicOnly] where it goes to the reverse
 * proxy's address in the home network: only the system's check for the URL's
 * name counts for it, so that neither a box's CA nor a key learned widens
 * what is taken there.
 */
class Dialled(val connection: URLConnection, val publicOnly: Boolean)

/**
 * Dialer opens the app's own requests (AP ServerTrust, Block 13): as they
 * are, or, for the address of the reverse proxy in the home network, through
 * a proxy of the app's own on the loopback (RouteProxy), which dials that
 * address while the URL, its name in the handshake and in the certificate's
 * check, stays the public one. Its proxies answer this process alone: the
 * password is given by the process's Authenticator, and to them alone.
 */
class Dialer(
    private val network: () -> Net? = { null },
    private val realm: String = "massimo-app-" + RouteSwitch.random(),
    private val password: String = RouteSwitch.random(),
) {
    private class Taken(val via: String, val net: Any)

    private val taken = ConcurrentHashMap<String, Taken>() // by origin
    private val proxies = HashMap<Pair<String, String>, RouteProxy>() // by authority and address

    /**
     * take has the requests to the origin of [publicUrl] go to [via] from
     * now on, on the network there is now, or directly where null. The
     * listeners of the name for another address end: they take no new
     * connection, and their tunnels close a little later.
     */
    fun take(publicUrl: String, via: String?) {
        val origin = Origins.of(publicUrl) ?: return
        if (via == null) taken.remove(origin) else taken[origin] = Taken(via, net().key)
        val to = via?.let { RouteSwitch.authority(URI(it)) }
        val authority = RouteSwitch.authority(URI(publicUrl))
        end { (name, at) -> name == authority && at != to }
    }

    /** ports are where the listeners of the app's own requests listen. */
    internal val ports: List<Int> get() = synchronized(proxies) { proxies.values.map { it.port } }

    /** forget ends what was taken to the server at [publicUrl], and the listeners of its name; other servers keep theirs. */
    fun forget(publicUrl: String) {
        val origin = Origins.of(publicUrl) ?: return
        taken.remove(origin)
        val authority = RouteSwitch.authority(URI(publicUrl))
        end { (name, _) -> name == authority }
    }

    /** clear has every request go directly, and ends every listener. */
    fun clear() {
        taken.clear()
        end { true }
    }

    // end retires the listeners whose name and address [which] says.
    private fun end(which: (Pair<String, String>) -> Boolean) {
        val gone = synchronized(proxies) {
            proxies.keys.filter(which).mapNotNull { proxies.remove(it) }
        }
        for (p in gone) {
            Passwords.of.remove(p.port)
            p.retire(RouteSwitch.RETIRE_MS)
        }
    }

    /** via is the address the requests to [url] go to, null for directly: none on another network than it was taken on. */
    fun via(url: String): String? = Origins.of(url)?.let(taken::get)?.takeIf { it.net == net().key }?.via

    /** open is the connection to [url], at [via]; nothing is connected yet. */
    fun open(url: URL, via: String? = via(url.toString())): Dialled {
        if (via == null) return Dialled(url.openConnection(), false)
        val proxy = proxy(url.toURI(), URI(via))
        val at = InetSocketAddress(InetAddress.getByAddress(RouteProxy.LOOPBACK, byteArrayOf(127, 0, 0, 1)), proxy.port)
        return Dialled(url.openConnection(Proxy(Proxy.Type.HTTP, at)), true)
    }

    private fun net(): Net = network() ?: Net.DEFAULT

    // proxy is the listener that takes the name of [url] to [via], one for each pair while the process lives.
    private fun proxy(url: URI, via: URI): RouteProxy = synchronized(proxies) {
        val authority = RouteSwitch.authority(url)
        proxies.getOrPut(authority to RouteSwitch.authority(via)) {
            // the network there is at each connect: nothing is sent before the public name is checked
            RouteProxy(authority, { dial(net(), via) }, realm, password).also { Passwords.of[it.port] = realm to password }
        }
    }

    // Passwords answers the challenge of the app's own proxies, told by their port and realm, and no other request.
    private object Passwords : Authenticator() {
        val of = ConcurrentHashMap<Int, Pair<String, String>>() // realm and password by port

        init {
            setDefault(this)
        }

        override fun getPasswordAuthentication(): PasswordAuthentication? {
            if (requestorType != RequestorType.PROXY) return null
            val (realm, password) = of[requestingPort] ?: return null
            val loopback = requestingHost == RouteProxy.LOOPBACK || requestingSite?.isLoopbackAddress == true
            if (!loopback || requestingPrompt != realm) return null
            return PasswordAuthentication(RouteProxy.USER, password.toCharArray())
        }
    }
}
