// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.URI
import java.util.concurrent.Callable
import java.util.concurrent.ExecutorCompletionService
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException

/**
 * A way the page of a server with a public address is reached (AP
 * ServerTrust, Block 13, D51-A): at the public address, or, [home], at an
 * address of the box in the home network under the public name. [api] is the
 * address the app's own requests go to.
 */
data class Route(val home: Boolean, val api: String)

/**
 * Routes says which servers have ways and which one holds now. A server has
 * them where the app pinned its CA, so that the box's certificate is taken at
 * any of its addresses, its saved remote address is `https://`, and an
 * address of the box in the home network is known, saved or learned: any
 * other server is opened at the address the list chose, as before.
 */
object Routes {
    /** publicUrl is the address whose name the page of [s] keeps on every way, null for a server without ways. */
    fun publicUrl(s: Server): String? = s.remote.takeIf { s.pin.ca.isNotEmpty() && it.startsWith("https://") }

    /** saved is the saved LAN address of [s] where it is another place than the public one, null otherwise. */
    fun saved(s: Server): String? {
        val pub = publicUrl(s) ?: return null
        // a plain one is asked for the https:// address it redirects to, which is judged then
        return s.lan.takeIf { it.isNotEmpty() && (Origins.plain(it) || elsewhere(it, pub)) }
    }

    /** learned are the addresses of the box the server told the app of (D45-A), each another place than the public one. */
    fun learned(s: Server): List<String> {
        val pub = publicUrl(s) ?: return emptyList()
        return s.home.filter { it != s.lan && elsewhere(it, pub) }
    }

    /** has reports whether a way at home is known of [s]. */
    fun has(s: Server): Boolean = saved(s) != null || learned(s).isNotEmpty()

    // elsewhere reports whether [url] is an https:// address of another host or port than [pub], with the same path, since
    // the page keeps the public address's paths.
    private fun elsewhere(url: String, pub: String): Boolean =
        url.startsWith("https://") && Origins.of(url) != Origins.of(pub) && path(url) == path(pub)

    private fun path(url: String): String? = runCatching { URI(url).rawPath.orEmpty().ifEmpty { "/" } }.getOrNull()

    // home is the address the probe's result [r] of a home address of [s] proves to be the box's, null for none.
    private fun home(s: Server, r: ProbeResult?): Route? {
        val pub = publicUrl(s) ?: return null
        val at = r?.takeIf { Addresses.good(s, it) }?.at ?: return null
        return if (elsewhere(at, pub)) Route(true, at) else null
    }

    // public is the public route where the probe's result [r] of the public address holds: one that moved elsewhere
    // does not.
    private fun public(s: Server, r: ProbeResult?): Route? {
        val pub = publicUrl(s) ?: return null
        val at = r?.takeIf { Addresses.good(s, it) }?.at ?: return null
        return if (at.startsWith("https://") && Origins.of(at) == Origins.of(pub)) Route(false, pub) else null
    }

    /**
     * choose is the way to [s] now, asked with [probe]: the saved LAN
     * address where it proves to be the server's, else the public one, else
     * the first learned one that does; null where none does, or [s] has no
     * ways. The saved and the public address are asked at once, the public
     * one taken where the LAN one has not answered within [graceMs] of it, as
     * Addresses.pick does; a learned one is asked only where both fail, and
     * an address's certificate is checked by the probe before anything is
     * routed there, so that no host that is not the box hears the public name.
     */
    fun choose(s: Server, probe: (String) -> ProbeResult, graceMs: Long = Addresses.GRACE_MS): Route? {
        val pub = publicUrl(s) ?: return null
        val lan = saved(s)
        val pool = Executors.newCachedThreadPool()
        val ask = { u: String -> Callable { runCatching { probe(u) }.getOrElse { ProbeResult(u, ok = false, error = it.message) } } }
        try {
            val done = ExecutorCompletionService<ProbeResult>(pool)
            val l = lan?.let { done.submit(ask(it)) }
            val p = done.submit(ask(pub))
            if (l != null) {
                val first = done.take()
                if (first == l) {
                    home(s, l.get())?.let { return it }
                } else if (public(s, p.get()) != null) {
                    val late = try {
                        l.get(graceMs, TimeUnit.MILLISECONDS)
                    } catch (e: TimeoutException) {
                        null
                    }
                    home(s, late)?.let { return it }
                } else {
                    home(s, l.get())?.let { return it }
                }
            }
            public(s, p.get())?.let { return it }
            val others = learned(s)
            if (others.isEmpty()) return null
            val each = ExecutorCompletionService<ProbeResult>(pool)
            others.forEach { each.submit(ask(it)) }
            repeat(others.size) { home(s, each.take().get())?.let { r -> return r } }
            return null
        } finally {
            pool.shutdownNow()
        }
    }
}

/** Net is the network a route is taken on, so that its tunnels end with it: a stale one reaches nothing. */
interface Net {
    /** key tells one network from another. */
    val key: Any

    /** addresses are the addresses of [host] on this network. */
    fun addresses(host: String): Array<InetAddress>

    /** socket is a socket of this network, not yet connected. */
    fun socket(): Socket

    companion object {
        /** DEFAULT is the system's default network, for a phone that names none. */
        val DEFAULT = object : Net {
            override val key: Any = "default"

            override fun addresses(host: String): Array<InetAddress> = InetAddress.getAllByName(host)

            override fun socket(): Socket = Socket()
        }
    }
}

/** ProxyOverride is the WebView's way to a proxy of the app's, for the one host of the page (MassimoApp). */
interface ProxyOverride {
    /** supported reports whether the WebView can be told to use a proxy. */
    val supported: Boolean

    /** set has the WebView reach [host] through 127.0.0.1:[port], and calls [done] once it does. */
    fun set(port: Int, host: String, done: () -> Unit)

    /** clear ends it, and calls [done] once it has. */
    fun clear(done: () -> Unit)
}

/**
 * RouteSwitch is the route of the server's page shown, for the process (AP
 * ServerTrust, Block 13): the proxy of its way and the override that points
 * the WebView at it, made anew for each way taken, so that a way changes
 * under a page without a reload. Its calls come from the main thread;
 * [base] and [answers] from any.
 */
class RouteSwitch(
    private val override: ProxyOverride,
    private val network: () -> Net?,
    private val realm: String = "massimo-" + random(),
    private val password: String = random(),
    private val retireMs: Long = RETIRE_MS,
) {
    /** On is the way taken for the server [id]'s page: [proxy] null where the page reaches its address itself. */
    private class On(val id: String, val publicUrl: String, val route: Route, val net: Any, val proxy: RouteProxy?)

    @Volatile private var on: On? = null
    private var overridden = false
    private var changing = 0 // changes of the override not yet told as done
    private val waiting = mutableListOf<() -> Unit>() // what waits for them

    /** failed is told, on a proxy's thread, where a way reaches nothing any more. */
    @Volatile var failed: () -> Unit = {}

    /** supported reports whether the WebView can be told to use a proxy. */
    val supported: Boolean get() = override.supported

    /** base is the address the app's own requests for the server [id] go to now, null where no way of it is taken. */
    fun base(id: String): String? = on?.takeIf { it.id == id }?.route?.api

    /** port is where the proxy of the way taken listens, null for none. */
    val port: Int? get() = on?.proxy?.port

    /** route is the way taken for the server [id]'s page, null for none. */
    fun route(id: String): Route? = on?.takeIf { it.id == id }?.route

    /**
     * answers is the user name and the password for a request of HTTP
     * authentication of [host] and [asked], the proxy's alone: its realm is
     * random, and the password goes to no other host than the loopback's.
     */
    fun answers(host: String, asked: String?): Pair<String, String>? =
        if (host == RouteProxy.LOOPBACK && asked == realm) RouteProxy.USER to password else null

    /** changedNetwork reports whether the way taken was taken on another network than the default one now. */
    fun changedNetwork(): Boolean {
        val o = on ?: return false
        val now = network() ?: return false // none: nothing to move to
        return o.net != now.key
    }

    /**
     * enter takes [route] for the server [id]'s page, about to load at
     * [publicUrl]; through the proxy where [proxy] says a way at home is
     * known of the server, so that a later move needs no reload. [then] loads
     * the page, once the WebView is told.
     */
    fun enter(id: String, publicUrl: String, route: Route, proxy: Boolean, then: () -> Unit) {
        on?.proxy?.close()
        val net = network() ?: Net.DEFAULT
        val listener = if (proxy && override.supported) listen(publicUrl, route, net) else null
        on = On(id, publicUrl, route, net.key, listener)
        point(listener, publicUrl, then)
    }

    /** Move says what a move of the way asks of the page. */
    enum class Move {
        /** NONE: the way stays. */
        NONE,

        /** SILENT: the way changed under the page. */
        SILENT,

        /** RELOAD: the WebView started to use the proxy, which the page loaded does not. */
        RELOAD,
    }

    /**
     * move takes [route] for the server [id]'s page shown, loaded at
     * [publicUrl]: the override pointed at a proxy of its own, the one before
     * retired, its tunnels closed a little later, or a start of the override,
     * which needs the page loaded again. [then] is called once the WebView is
     * told, with what the move asks of the page.
     */
    fun move(id: String, publicUrl: String, route: Route, then: (Move) -> Unit) {
        val net = network() ?: Net.DEFAULT
        // a page loaded with no way known of its server reaches its public address itself
        val o = on?.takeIf { it.id == id } ?: On(id, publicUrl, Route(false, publicUrl), net.key, null)
        val wanted = o.proxy != null || route.home && override.supported
        if (o.route == route && o.net == net.key) return then(Move.NONE)
        if (!wanted) {
            on = On(id, o.publicUrl, route, net.key, null)
            return then(Move.NONE)
        }
        val listener = listen(o.publicUrl, route, net)
        on = On(id, o.publicUrl, route, net.key, listener)
        point(listener, o.publicUrl) {
            o.proxy?.retire(retireMs)
            then(if (o.proxy == null) Move.RELOAD else Move.SILENT)
        }
    }

    /** leave ends the way of the page left: its tunnels closed, the override cleared, then [then]. */
    fun leave(then: () -> Unit = {}) {
        on?.proxy?.close()
        on = null
        point(null, "", then)
    }

    /** forget is leave where the way taken is the server [id]'s: it is removed, or its addresses changed. */
    fun forget(id: String) {
        if (on?.id == id) leave()
    }

    // point points the WebView at [listener], or back where null, and calls [then] once every change of the override asked
    // for is done, so that nothing is loaded before.
    private fun point(listener: RouteProxy?, publicUrl: String, then: () -> Unit) {
        val host = listener?.let { URI(publicUrl).host }
        when {
            listener != null && host != null -> {
                overridden = true
                changing++
                override.set(listener.port, host) { done(then) }
            }
            overridden -> {
                overridden = false
                changing++
                override.clear { done(then) }
            }
            changing > 0 -> waiting.add(then)
            else -> then()
        }
    }

    private fun done(then: () -> Unit) {
        changing--
        then()
        if (changing == 0) {
            val w = waiting.toList()
            waiting.clear()
            w.forEach { it() }
        }
    }

    private fun listen(publicUrl: String, route: Route, net: Net): RouteProxy {
        val to = URI(route.api)
        return RouteProxy(authority(URI(publicUrl)), { connect(net, to) }, realm, password, failed = { failed() })
    }

    private fun connect(net: Net, to: URI): Socket {
        val host = to.host.removePrefix("[").removeSuffix("]")
        var last: IOException? = null
        for (a in net.addresses(host)) {
            val s = net.socket()
            try {
                s.connect(InetSocketAddress(a, port(to)), CONNECT_MS)
                return s
            } catch (e: IOException) {
                s.close()
                last = e
            }
        }
        throw last ?: IOException("no address of $host")
    }

    companion object {
        /** RETIRE_MS is how long the tunnels of a way left stay open, for a request in flight on them. */
        const val RETIRE_MS = 5000L
        private const val CONNECT_MS = 5000

        /** authority is `name:port` of [u], as a CONNECT names it. */
        fun authority(u: URI): String = "${u.host.lowercase()}:${port(u)}"

        private fun port(u: URI): Int = if (u.port < 0) 443 else u.port

        /** random is a random text of 128 bits. */
        fun random(): String = ByteArray(16).also { java.security.SecureRandom().nextBytes(it) }.joinToString("") { "%02x".format(it) }
    }
}
