// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.SocketTimeoutException
import java.net.URI
import java.net.URISyntaxException
import java.net.UnknownHostException
import java.util.concurrent.Callable
import java.util.concurrent.ExecutorCompletionService
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * Addresses chooses the address a server is opened at as the connect page
 * does (docs/app.md, "Which address"): its LAN address where it answers with
 * the server's node, else its remote one; the address a redirect of the one
 * taken led to in its place (D25-C). The app uses it where it opens a
 * server without the page: the server marked to open at start (D43-A), and
 * the sign-out of every server. What it does by itself it does at an
 * `https://` address alone ([Origins.byItself]): where a server's `https://`
 * address answers, that one is used, and a server with a plain address alone
 * waits for the user's tap (docs/app.md, "Over plain HTTP").
 */
object Addresses {
    /** GRACE_MS is how long the LAN address may still answer once the remote one has. */
    const val GRACE_MS = 1000L

    /** UNREACHED is the code of a rejection for an address that did not answer (docs/app.md, `open`; contract version 11). */
    const val UNREACHED = "unreached"

    /** good reports whether [r] is [s] answering: `/healthz` ok, with its node where it has one. */
    fun good(s: Server, r: ProbeResult?): Boolean = r != null && r.ok && (s.node.isEmpty() || r.node == s.node)

    /**
     * takes reports whether what the app holds of [s] may go to [url]: for a
     * server with a CA, pinned or learned, never over plain HTTP (AP
     * ServerTrust, "The app pins the CA").
     */
    fun takes(s: Server, url: String): Boolean = s.pin.signer.isEmpty() || !Origins.plain(url)

    /**
     * loads reports whether a page of [s] may be loaded from [url] (AP ServerTrust, "The app never asks less of a
     * server than before"): for a server with a CA, pinned or learned, never over plain HTTP, and only where [proven]
     * says that the address has shown it is the server's, since the WebView asks nobody about a certificate that the
     * phone's authorities trust. [proven] is asked for such a server alone.
     */
    fun loads(s: Server, url: String, proven: () -> Boolean): Boolean = takes(s, url) && (s.pin.signer.isEmpty() || proven())

    /**
     * opened is the address a page is loaded from where [url] of [s] is to be opened: [url] itself for a server without a
     * CA. For one with a CA, once [api] shows anew that the address is the server's, before anything of it is loaded; a
     * plain address is asked by [prober] where it points and counts for nothing else, and the `https://` address a
     * redirect led to is opened in its place (AP ServerTrust, "Redirects"). It throws why nothing may be opened: the
     * probe's own error ([Told]), an address not reached ([unreached]), or a proof that failed ([Unproven]). Where an
     * address was not reached, the code is [UNREACHED], on which the connect page does as after a failed page load.
     */
    fun opened(s: Server, url: String, prober: Prober, api: ServerApi): String {
        if (s.pin.signer.isEmpty()) return url
        var at = url
        if (Origins.plain(url)) {
            val r = prober.probe(listOf(url), s.pin).single()
            at = r.movedTo?.takeIf { good(s, r) } ?: throw r.error?.let { Told(it, if (r.unreached) UNREACHED else "") } ?: Unproven("no target")
        }
        var why: Exception = Unproven("no proof")
        if (!api.proves(at, s.pin, again = true, unreached = { why = unreached(it) }) { why = it }) throw why
        return at
    }

    /** unreached is an address that did not answer, which is no failed proof, as the user is told it, with the code [UNREACHED]. */
    fun unreached(e: IOException): BridgeException = when (e) {
        is SocketTimeoutException -> BridgeException(R.string.probe_timeout, code = UNREACHED)
        is ServerApi.PhoneOff -> BridgeException(R.string.err_core_not_running, code = UNREACHED)
        is ServerApi.Failed, is ServerApi.Refused -> BridgeException(R.string.err_server, e.message.orEmpty(), code = UNREACHED)
        is UnknownHostException -> BridgeException(R.string.probe_no_name, code = UNREACHED)
        else -> BridgeException(R.string.probe_unreachable, e.message ?: e.javaClass.simpleName, code = UNREACHED)
    }

    /**
     * phoneServer says whether [url] is where the server on this phone is opened (AP MobileApp v2.0, Block 7): plain HTTP at
     * the phone itself, at the add-on's port, where nothing proves who answers and any app of the phone may while that server
     * is off. The app opens it, and sends it a request, only where the add-on says it runs there ([AddonClient.serves]; [ServerApi]).
     */
    fun phoneServer(url: String): Boolean {
        val u = try {
            URI(url)
        } catch (e: URISyntaxException) {
            return false
        }
        val host = u.host ?: return false
        return "http".equals(u.scheme, ignoreCase = true) && u.port == ServerLink.PORT && Link.phoneItself(host)
    }

    /**
     * phoneLoopback says whether [url] is the server on this phone at the very address its add-on gives (`127.0.0.1`,
     * [phoneServer]), not by a name: what is sent there never leaves the phone, so an invitation's code goes there over plain
     * HTTP too.
     */
    fun phoneLoopback(url: String): Boolean = phoneServer(url) && URI(url).host == "127.0.0.1"

    /**
     * restores reports whether the page the WebView kept, of [s] at [url], is brought back: its server is still kept, and
     * [loads] it by what the run has [proven] of its address. Nothing is asked: the list's probe does that.
     */
    fun restores(s: Server?, url: String, proven: (Server) -> Boolean): Boolean = s != null && loads(s, url) { proven(s) }

    /**
     * answering is the first of [results], in the order probed, the LAN
     * address first, that is [s] answering at an address that takes what the
     * app holds of it ([takes]), or null. [s] is the record as the probe left
     * it: the probe may have pinned the CA.
     */
    fun answering(s: Server, results: List<ProbeResult>): String? = results.firstOrNull { good(s, it) && takes(s, it.at) }?.at

    /**
     * pick asks [s]'s two addresses at once with [probe] and takes the LAN
     * one where it answers, without waiting for the remote one; the remote
     * one where the LAN one did not, or has not within [graceMs] of the
     * remote one's answer, so that a phone away from home does not wait for
     * the LAN address's timeout. A plain address is not asked at all
     * ([Origins.byItself]): the server's `https://` address answers where it
     * has one, else none does. Null where neither answers. [took] is told
     * the first answer pick takes, before it decides on it: its tests let
     * the other answer come only then, so that the order is theirs and no
     * thread's (AddressesTest).
     */
    fun pick(s: Server, probe: (String) -> ProbeResult, graceMs: Long = GRACE_MS, took: (ProbeResult) -> Unit = {}): String? {
        val urls = listOf(s.lan, s.remote).filter { it.isNotEmpty() && Origins.byItself(it) }
        if (urls.isEmpty()) return null
        val pool = Executors.newFixedThreadPool(urls.size)
        try {
            val done = ExecutorCompletionService<ProbeResult>(pool)
            val asked = urls.associateWith { u ->
                done.submit(Callable { runCatching { probe(u) }.getOrElse { ProbeResult(u, ok = false, error = it.message) } })
            }
            val lan = asked[s.lan]
            val remote = asked[s.remote]
            val first = done.take().get()
            took(first)
            fun at(r: ProbeResult?): String? = r?.takeIf { good(s, it) }?.at
            if (lan == null || remote == null) return at(first)
            if (first.url == s.lan) return at(first) ?: at(remote.get())
            if (!good(s, first)) return at(lan.get())
            val late = runCatching { lan.get(graceMs, TimeUnit.MILLISECONDS) }.getOrNull()
            return at(late) ?: at(first)
        } finally {
            pool.shutdownNow()
        }
    }
}
