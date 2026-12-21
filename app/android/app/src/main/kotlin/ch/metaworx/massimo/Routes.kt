// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.URI
import java.util.concurrent.ExecutorCompletionService
import java.util.concurrent.Executors
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

/**
 * A way the page of a server with a public address is reached (AP
 * ServerTrust, Block 13, D51-A): at the public address; or, [home], at an
 * address in the home network under the public name, the box's own, or with
 * [via] the reverse proxy's. [api] is the address the app's own requests go
 * to, at [via] where there is one.
 */
data class Route(val home: Boolean, val api: String, val via: String? = null) {
    /** box says whether the way is the box's own address, whose certificate is the box's. */
    val box: Boolean get() = home && via == null
}

/**
 * Routes says which servers have ways and which one holds now. A server has
 * them where its saved remote address is `https://` and an address in the
 * home network is known. The box's own, saved or learned, is a way where the
 * app pinned the server's CA, so that the box's certificate is taken at any
 * of its addresses. The reverse proxy's, which the box told the app of, is a
 * way for any server: the certificate there is the public one. Any other
 * server is opened at the address the list chose, as before.
 */
object Routes {
    /** publicUrl is the address whose name the page of [s] keeps on every way, null for a server that can have none. */
    fun publicUrl(s: Server): String? = s.remote.takeIf { it.startsWith("https://") && (s.pin.ca.isNotEmpty() || s.homeProxy.isNotEmpty()) }

    /** saved is the saved LAN address of [s] where it is a way of its own, null otherwise. */
    fun saved(s: Server): String? {
        val pub = publicUrl(s)?.takeIf { s.pin.ca.isNotEmpty() } ?: return null
        // a plain one is asked for the https:// address it redirects to, which is judged then
        return s.lan.takeIf { it.isNotEmpty() && (Origins.plain(it) || elsewhere(it, pub)) }
    }

    /** learned are the addresses of the box the server told the app of (D45-A), each another place than the public one. */
    fun learned(s: Server): List<String> {
        val pub = publicUrl(s)?.takeIf { s.pin.ca.isNotEmpty() } ?: return emptyList()
        return s.home.filter { it != s.lan && elsewhere(it, pub) }
    }

    /** proxies are the addresses of the reverse proxy in the home network that the server told the app of. */
    fun proxies(s: Server): List<String> = if (publicUrl(s) == null) emptyList() else s.homeProxy

    /** has reports whether a way at home is known of [s]. */
    fun has(s: Server): Boolean = saved(s) != null || learned(s).isNotEmpty() || proxies(s).isNotEmpty()

    // elsewhere reports whether [url] is an https:// address of another host or port than [pub], with the same path, since
    // the page keeps the public address's paths.
    private fun elsewhere(url: String, pub: String): Boolean =
        url.startsWith("https://") && Origins.of(url) != Origins.of(pub) && path(url) == path(pub)

    private fun path(url: String): String? = runCatching { URI(url).rawPath.orEmpty().ifEmpty { "/" } }.getOrNull()

    // Way is one way to try: the address asked, at [via] where given, and what a passing answer of it makes.
    private class Way(val url: String, val via: String?, val judge: (ProbeResult?) -> Route?)

    // home is the address the probe's result [r] of a home address of [s] proves to be the box's, null for none.
    private fun home(s: Server, r: ProbeResult?): Route? {
        val pub = publicUrl(s) ?: return null
        val at = r?.takeIf { Addresses.good(s, it) }?.at ?: return null
        return if (elsewhere(at, pub)) Route(true, at) else null
    }

    // public is the public address where the probe's result [r] of it holds, at [via] where given: one that moved
    // elsewhere does not.
    private fun public(s: Server, r: ProbeResult?, via: String?): Route? {
        val pub = publicUrl(s) ?: return null
        val at = r?.takeIf { Addresses.good(s, it) }?.at ?: return null
        return if (at.startsWith("https://") && Origins.of(at) == Origins.of(pub)) Route(via != null, pub, via) else null
    }

    /**
     * choose is the way to [s] now, asked with [probe], an address and where
     * it is dialled instead: the box's own address at home where it proves
     * to be the server's, the saved one before a learned one; else the
     * public address at the reverse proxy's in the home network; else the
     * public address itself; null where none does, or [s] can have no ways.
     * All are asked at once, a later one taken where the ones before it have
     * not answered within [graceMs] of it, as Addresses.pick does, and an
     * address's certificate is checked by the probe before anything is
     * routed there, so that no host that is not the box hears the public
     * name of a box's way.
     */
    fun choose(s: Server, probe: (String, String?) -> ProbeResult, graceMs: Long = Addresses.GRACE_MS): Route? {
        val pub = publicUrl(s) ?: return null
        val ways = buildList {
            (listOfNotNull(saved(s)) + learned(s)).forEach { u -> add(Way(u, null) { home(s, it) }) }
            proxies(s).forEach { v -> add(Way(pub, v) { public(s, it, v) }) }
            add(Way(pub, null) { public(s, it, null) })
        }
        val pool = Executors.newCachedThreadPool()
        try {
            val done = ExecutorCompletionService<Int>(pool)
            val got = arrayOfNulls<ProbeResult>(ways.size)
            val asked = ways.mapIndexed { i, w ->
                done.submit {
                    got[i] = runCatching { probe(w.url, w.via) }.getOrElse { ProbeResult(w.url, ok = false, error = it.message) }
                    i
                }
            }
            val answered = BooleanArray(ways.size)
            var best = -1
            var route: Route? = null
            var until = 0L
            var left = ways.size
            // while one before the best so far may still answer
            while (left > 0 && (best < 0 || (0 until best).any { !answered[it] })) {
                val next = if (best < 0) done.take() else done.poll(until - System.nanoTime(), TimeUnit.NANOSECONDS) ?: break
                val i = next.get()
                left--
                answered[i] = true
                val r = ways[i].judge(got[i]) ?: continue
                if (best < 0) until = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(graceMs)
                if (best < 0 || i < best) {
                    best = i
                    route = r
                }
            }
            asked.forEach { it.cancel(true) }
            return route
        } finally {
            pool.shutdownNow()
        }
    }
}

/**
 * tellRefusal says whether the user is told of a certificate refused on the way [refusedOn], at home or just after it,
 * once the way [chosen] was chosen anew: where none holds, and where the same one comes back, the certificate having
 * been refused at it, whatever was refused: a request of the page's, a link's, or the page itself. Not where the word
 * came [late], from a way left a moment ago, and the way taken since is the one that comes back, nor where another
 * holds.
 */
internal fun tellRefusal(refusedOn: Route?, late: Boolean, chosen: Route?): Boolean =
    chosen == null || chosen == refusedOn && !late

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

/**
 * dial connects to the host and port of [to] on [net]. An address that has
 * not answered within STAGGER_MS is not waited for alone: the next one is
 * tried beside it, and the first that connects is taken, so that one that
 * never answers, a broken IPv6 one, costs a moment and not its time-out.
 */
internal fun dial(net: Net, to: URI): Socket {
    val host = to.host.removePrefix("[").removeSuffix("]")
    val port = if (to.port < 0) 443 else to.port
    val addresses = net.addresses(host)
    val done = LinkedBlockingQueue<Pair<Socket, IOException?>>()
    val tried = mutableListOf<Socket>()
    var won: Socket? = null
    var last: IOException? = null
    var next = 0
    var waiting = 0
    try {
        while (won == null && (next < addresses.size || waiting > 0)) {
            if (next < addresses.size) {
                val s = net.socket()
                val at = InetSocketAddress(addresses[next++], port)
                tried.add(s)
                waiting++
                thread(isDaemon = true, name = "massimo-dial") {
                    val failed = try {
                        s.connect(at, DIAL_MS)
                        null
                    } catch (e: Exception) {
                        e as? IOException ?: IOException(e)
                    }
                    done.add(s to failed)
                }
            }
            val (s, failed) = (if (next < addresses.size) done.poll(STAGGER_MS, TimeUnit.MILLISECONDS) else done.take()) ?: continue
            waiting--
            if (failed == null) won = s else last = failed
        }
    } finally {
        // the others end, those still connecting too
        tried.filter { it !== won }.forEach { runCatching { it.close() } }
    }
    return won ?: throw last ?: IOException("no address of $host")
}

private const val DIAL_MS = 5000
private const val STAGGER_MS = 250L

/** ProxyOverride is the WebView's way to a proxy of the app's, for the one host of the page (MassimoApp). */
interface ProxyOverride {
    /** supported reports whether the WebView can be told to use a proxy. */
    val supported: Boolean

    /**
     * set has the WebView reach [host] through 127.0.0.1:[port], and what a
     * page loads from 127.0.0.1 itself too, of any scheme, and calls [done]
     * once it does.
     */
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
    private val dialer: Dialer = Dialer(network),
    private val realm: String = "massimo-" + random(),
    private val password: String = random(),
    private val retireMs: Long = RETIRE_MS,
) {
    /** On is the way taken for the server [id]'s page: [proxy] null where the page reaches its address itself. */
    private class On(val id: String, val publicUrl: String, val route: Route, val net: Any, val proxy: RouteProxy?)

    @Volatile private var on: On? = null

    // the way at home last left for one that is none: its server and its proxy, until that is retired
    @Volatile private var left: Pair<String, RouteProxy>? = null

    // whether the WebView has taken a proxy of the app's, none to be taken from it since; barred grows where what it was
    // told before counts no more
    @Volatile private var pointed = false
    private var barred = 0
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
     * atHome reports whether the server [id]'s page is at a way at home, or
     * was until just now: the tunnels of the way left are open a moment
     * longer, and what the WebView says of them comes late.
     */
    fun atHome(id: String): Boolean = on?.takeIf { it.id == id }?.route?.home == true || left?.first == id

    /**
     * answers is the user name and the password for a request of HTTP
     * authentication of [host] and [asked], the proxy's alone: its realm is
     * random, the password goes to no other host than 127.0.0.1, and only
     * from the moment the WebView has taken the proxy until it is told to
     * drop it. The request does not say whether a proxy or a server asks,
     * so while the WebView has one it reaches that host through the proxy
     * too, which refuses it (ProxyOverride.set), and no server there can
     * ask.
     */
    fun answers(host: String, asked: String?): Pair<String, String>? =
        if (pointed && host == RouteProxy.LOOPBACK && asked == realm) RouteProxy.USER to password else null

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
        dialer.take(publicUrl, route.via)
        bar() // a proxy the WebView had before is closed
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
        dialer.take(o.publicUrl, route.via)
        if (!wanted) {
            on = On(id, o.publicUrl, route, net.key, null)
            return then(Move.NONE)
        }
        val listener = listen(o.publicUrl, route, net)
        if (o.route.home) o.proxy?.let { left = id to it }
        on = On(id, o.publicUrl, route, net.key, listener)
        point(listener, o.publicUrl) {
            o.proxy?.let { old -> old.retire(retireMs) { if (left?.second === old) left = null } }
            then(if (o.proxy == null) Move.RELOAD else Move.SILENT)
        }
    }

    /** leave ends the way of the page left: its tunnels closed, the override cleared, then [then]. */
    fun leave(then: () -> Unit = {}) {
        on?.proxy?.close()
        on = null
        dialer.clear()
        point(null, "", then)
    }

    /**
     * forget ends the way taken where it is the server [id]'s, which is
     * removed or whose addresses changed, and leaves the other servers'
     * ways of the app's requests.
     */
    fun forget(id: String) {
        val o = on?.takeIf { it.id == id } ?: return
        o.proxy?.close()
        on = null
        dialer.forget(o.publicUrl)
        point(null, "") {}
    }

    private fun bar() {
        pointed = false
        barred++
    }

    // point points the WebView at [listener], or back where null, and calls [then] once every change of the override asked
    // for is done, so that nothing is loaded before.
    private fun point(listener: RouteProxy?, publicUrl: String, then: () -> Unit) {
        val host = listener?.let { URI(publicUrl).host }
        when {
            listener != null && host != null -> {
                overridden = true
                changing++
                val since = barred
                override.set(listener.port, host) {
                    if (since == barred) pointed = true
                    done(then)
                }
            }
            overridden -> {
                bar()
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
        val to = URI(route.via ?: route.api)
        return RouteProxy(authority(URI(publicUrl)), { dial(net, to) }, realm, password, failed = { failed() })
    }

    companion object {
        /** RETIRE_MS is how long the tunnels of a way left stay open, for a request in flight on them. */
        const val RETIRE_MS = 5000L

        /** authority is `name:port` of [u], as a CONNECT names it. */
        fun authority(u: URI): String = "${u.host.lowercase()}:${port(u)}"

        private fun port(u: URI): Int = if (u.port < 0) 443 else u.port

        /** random is a random text of 128 bits. */
        fun random(): String = ByteArray(16).also { java.security.SecureRandom().nextBytes(it) }.joinToString("") { "%02x".format(it) }
    }
}
