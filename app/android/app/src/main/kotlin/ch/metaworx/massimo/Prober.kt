// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.annotation.SuppressLint
import android.net.http.X509TrustManagerExtensions
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.MalformedURLException
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import java.net.URL
import java.security.KeyStore
import java.security.cert.CertificateException
import java.security.cert.CertificateParsingException
import java.security.cert.X509Certificate
import java.text.DateFormat
import java.time.temporal.ChronoUnit
import java.util.Base64
import java.util.Date
import java.util.concurrent.Callable
import java.util.concurrent.ExecutionException
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
import javax.net.ssl.HostnameVerifier
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSession
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager
import javax.security.auth.x500.X500Principal

/**
 * What the probe saw of a server's certificate (docs/app.md, "A probe
 * result"): its fingerprint, whether it is its own issuer, whether it was
 * trusted, what it says of itself ([cert], contract version 3), and where
 * the box's CA signed it, that CA's public key ([caKey], a [Pin]'s form) and
 * name limit (version 11).
 */
data class Tls(
    val fingerprint: String,
    val selfSigned: Boolean,
    val trusted: Boolean,
    val cert: CertDetails? = null,
    val caKey: String = "",
    val limit: NameLimit? = null,
)

/**
 * CertDetails is what a certificate says of itself, as the connect page
 * shows it in a server's settings (docs/app.md, "A probe result"): its
 * subject's and its issuer's distinguished names (RFC 4514), the DNS names
 * and IP addresses it is for, and its validity in RFC 3339, to the second.
 */
data class CertDetails(val subject: String, val issuer: String, val names: List<String>, val notBefore: String, val notAfter: String) {
    /** put writes the details into a probe result's [o]. */
    fun put(o: JSONObject): JSONObject = o
        .put("subject", subject)
        .put("issuer", issuer)
        .put("names", JSONArray(names))
        .put("not_before", notBefore)
        .put("not_after", notAfter)

    companion object {
        private const val SAN_DNS = 2
        private const val SAN_IP = 7

        /** of reads the details of [c]. */
        fun of(c: X509Certificate): CertDetails = CertDetails(
            subject = c.subjectX500Principal.getName(X500Principal.RFC2253),
            issuer = c.issuerX500Principal.getName(X500Principal.RFC2253),
            names = names(c),
            notBefore = utc(c.notBefore),
            notAfter = utc(c.notAfter),
        )

        // names are the subject alternative names that are a DNS name or
        // an IP address, in the certificate's order; none where it cannot
        // be read.
        private fun names(c: X509Certificate): List<String> = try {
            c.subjectAlternativeNames.orEmpty().mapNotNull { e ->
                val kind = e.getOrNull(0) as? Int
                if (kind == SAN_DNS || kind == SAN_IP) e.getOrNull(1) as? String else null
            }
        } catch (e: CertificateParsingException) {
            emptyList()
        }

        private fun utc(d: Date): String = d.toInstant().truncatedTo(ChronoUnit.SECONDS).toString()
    }
}

/**
 * ProbeResult is one address's answer to `GET <url>healthz`; [movedTo] is the
 * address a redirect led to, which answered, and [movedForGood] says that
 * every redirect to it was a `301` over TLS from an address that passed its
 * check, and that it passed without a question (D25-C): an address that may
 * be saved in place of the one asked.
 */
data class ProbeResult(
    val url: String,
    val ok: Boolean,
    val node: String = "",
    val version: String = "",
    val tls: Tls? = null,
    val error: String? = null,
    val keyProof: Boolean = false,
    /**
     * passwordReveal is `/healthz`'s `password_reveal`, which only shows or hides the password dialog's eye (AP AppPages v1.4,
     * Block 18): an `ok` answer without it is what a server before the setting says, which the server's page reads as on;
     * null for any answer that is not `ok` and for a redirect that was not followed.
     */
    val passwordReveal: Boolean? = null,
    /**
     * appMin is `/healthz`'s `app_contract.min`, the lowest contract version the server's page works with, and [features] its
     * `features` map, name and version (AP AppPages v1.4, Block 22, D30-A): the row says "Update the app" below `min`, and
     * "This server is too old for this app" where a feature the app needs is missing. They only show a message, no step of the
     * app asks them (the unsigned `/healthz` is no proof). 0 for none, and none for any answer that is not `ok` and for a
     * redirect that was not followed.
     */
    val appMin: Int = 0,
    val features: Map<String, String> = emptyMap(),
    /**
     * maintenance is `/healthz`'s `maintenance` (AP IncidentTools v1.1, Block 11): the server is in maintenance mode and takes no
     * sign-in, which the connect page says of its row. True only for an `ok` answer that says `maintenance: true`; false for any
     * other answer and for a redirect that was not followed.
     */
    val maintenance: Boolean = false,
    val movedTo: String? = null,
    val movedForGood: Boolean = false,
    /** unreached: the address, or a redirect's target, gave no `/healthz`, which is no failed proof; not part of [toJson]. */
    val unreached: Boolean = false,
) {
    /** at is the address that answered: the one a redirect led to, else the one asked. */
    val at: String get() = movedTo ?: url

    /** toJson is the result as the connect page reads it (docs/app.md, "A probe result"). */
    fun toJson(): JSONObject {
        val o = JSONObject().put("url", url).put("ok", ok).put("node", node).put("version", version).put("key_proof", keyProof)
        passwordReveal?.let { o.put("password_reveal", it) }
        if (ok) {
            o.put("app_min", appMin).put("features", JSONObject(features))
        }
        if (maintenance) o.put("maintenance", true)
        movedTo?.let { o.put("moved_to", it).put("moved_for_good", movedForGood) }
        if (tls != null) {
            o.put("fingerprint", tls.fingerprint).put("self_signed", tls.selfSigned).put("trusted", tls.trusted)
            tls.cert?.put(o)
            if (tls.caKey.isNotEmpty()) o.put("ca", CaTrust.fingerprintOf(tls.caKey))
            tls.limit?.let { o.put("ca_names", JSONArray(it.names)).put("ca_excluded", JSONArray(it.excluded)).put("ca_addresses", JSONArray(it.addresses)) }
        }
        if (!ok && error != null && tls?.trusted != false) o.put("error", error)
        return o
    }
}

/**
 * Prober asks addresses for `/healthz`, in parallel. A certificate counts
 * where the system trusts it for the address's host, or where it is the
 * server's by its [Pin]: signed by the pinned CA, else of the pinned
 * fingerprint; for any other the probe reports it and reads nothing from the
 * server. Where the server has a CA, an address the system alone trusts
 * counts only with the server's signed answer (AP ServerTrust, "The signed
 * answer"). The probe follows the hand-over to the CA (D18-A), a new key
 * (D21-D) and a redirect (D25-C); it sends nothing the app holds. Once
 * [stopped] (the list's Exit, AP MobileApp D91-A), an address is not asked:
 * its result is not ok, without a connection (D134-A).
 */
class Prober(
    private val userAgent: String,
    private val texts: Texts,
    private val systemTrust: SystemTrust = AndroidTrust(),
    private val stopped: () -> Boolean = { false },
    private val proven: Proven = Proven(),
    private val learnt: Learnt = Learnt.NONE,
    private val now: () -> Date = { Date() },
    private val dialer: Dialer = Dialer(),
) {
    /** SystemTrust checks a chain as the system does, for [host]. */
    fun interface SystemTrust {
        @Throws(CertificateException::class)
        fun check(chain: Array<X509Certificate>, authType: String, host: String)
    }

    private val asker = Asker(userAgent, systemTrust, proven, learnt, TIMEOUT_MS.toInt(), now, dialer = dialer)

    /**
     * probe asks each of [urls] at once, answering in their order; [pin] is
     * what is trusted of their server beside the system's authorities. With
     * [via], the reverse proxy's address in the home network, each is dialled
     * there under its own name, only the system's check for that name counts
     * for the certificate, and a redirect is not followed.
     */
    fun probe(urls: List<String>, pin: Pin?, via: String? = null): List<ProbeResult> {
        if (urls.isEmpty()) return emptyList()
        val pool = Executors.newFixedThreadPool(urls.size)
        try {
            val futures = urls.map { u -> pool.submit(Callable { one(u, pin, via) }) }
            // an address may take several requests, each with its own time: a redirect, a statement, a signed answer
            val deadline = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(STEPS * TIMEOUT_MS + GRACE_MS)
            return futures.mapIndexed { i, f ->
                try {
                    f.get((deadline - System.nanoTime()).coerceAtLeast(0), TimeUnit.NANOSECONDS)
                } catch (e: TimeoutException) {
                    f.cancel(true)
                    ProbeResult(urls[i], ok = false, error = texts.get(R.string.probe_timeout), unreached = true)
                } catch (e: ExecutionException) {
                    ProbeResult(urls[i], ok = false, error = unreachable(e.cause ?: e), unreached = true)
                }
            }
        } finally {
            pool.shutdownNow()
        }
    }

    // unreachable is why an address was not reached, as the user is told it: a name that cannot be looked up, as where
    // the phone has no internet, in one plain sentence, else in the system's words.
    private fun unreachable(e: Throwable): String =
        if (e is UnknownHostException) texts.get(R.string.probe_no_name) else texts.get(R.string.probe_unreachable, reason(e))

    // Step is what one address answered: the result, a redirect's status and
    // Location, the pin after what the address taught, and the handshake.
    private class Step(
        val result: ProbeResult,
        val pin: Pin,
        val tm: PinningTrustManager? = null,
        val code: Int = 0,
        val location: String? = null,
    ) {
        /** passed reports whether the address passed the check of its server over TLS itself: what a permanent redirect of it may replace. */
        val passed: Boolean
            get() = when (tm?.by) {
                PinningTrustManager.By.PIN, PinningTrustManager.By.CA, PinningTrustManager.By.PASS -> true
                PinningTrustManager.By.SYSTEM -> pin.signer.isEmpty()
                null -> false
            }
    }

    // one probes [url] and follows its redirects, five in a row at most
    // (D25-C): never to a plain address, so that nothing moves from https://
    // to http://, and no target without the check of its own.
    internal fun one(url: String, pin: Pin?, via: String? = null): ProbeResult {
        // D134-A: after the list's Exit nothing connects
        if (stopped()) return ProbeResult(url, ok = false, error = texts.get(R.string.probe_unreachable, "after Exit"))
        var at = url
        var p = pin ?: Pin.NONE
        // A server that has shown a CA is never reached over plain HTTP (AP ServerTrust, D3-A): a plain address of it is
        // asked, with nothing held as every address is, where it points and nothing else. Its own answer counts for
        // nothing; only an https:// target that passes the check does (AP ServerTrust, "Redirects").
        val pointer = p.signer.isNotEmpty() && Origins.plain(url)
        var permanent = true
        for (hop in 0..MAX_REDIRECTS) {
            val step = ask(at, p, via)
            p = step.pin
            val location = step.location
            // the reverse proxy's address at home is asked for the one name alone
            if (location != null && via != null) return ProbeResult(url, ok = false, error = texts.get(R.string.probe_redirect_bad))
            if (location == null) {
                // answering for itself, it counts for nothing; not reached, it says so
                if (pointer && hop == 0) {
                    return if (step.code == 0) step.result.copy(url = url) else ProbeResult(url, ok = false, error = texts.get(R.string.probe_ca_plain))
                }
                return arrived(url, at, step, permanent)
            }
            if (hop == MAX_REDIRECTS) break
            val target = redirected(at, location)
                ?: return ProbeResult(url, ok = false, error = texts.get(R.string.probe_redirect_bad))
            if (Origins.plain(target)) return ProbeResult(url, ok = false, error = texts.get(R.string.probe_redirect_plain))
            permanent = permanent && step.code == HttpURLConnection.HTTP_MOVED_PERM && step.passed
            at = target
        }
        return ProbeResult(url, ok = false, error = texts.get(R.string.probe_redirect_loop))
    }

    // redirected is the server's address that [location], a redirect of the
    // /healthz of [at], names; null where it names none.
    private fun redirected(at: String, location: String): String? {
        val to = try {
            URL(URL(healthz(at) ?: return null), location).toString()
        } catch (e: MalformedURLException) {
            return null
        }
        if (!to.endsWith("/healthz")) return null
        return to.removeSuffix("healthz").takeIf { healthz(it) != null }
    }

    // arrived is the result of the address [at] that answered for [asked]
    // (D25-C). A redirect's target of a saved server without a CA is taken
    // only at an origin the user trusted, with the certificate trusted there
    // or one the system trusts; else the trust question is asked, once, which
    // names both addresses. One of a server with a CA passes the server's
    // check or fails: there is no question to ask. A server not yet saved has
    // nothing to hold the target to beside the check of any address.
    private fun arrived(asked: String, at: String, step: Step, permanent: Boolean): ProbeResult {
        val pin = step.pin
        val moved = at != asked
        val tls = step.result.tls
        val origin = Origins.of(at).orEmpty()
        if (tls != null) proven.offer(tls.fingerprint, Proven.Candidate(tls.caKey, if (moved) origin else "", step.tm?.leaf))
        if (!moved) return step.result
        val result = step.result.copy(url = asked, movedTo = at, movedForGood = permanent && step.result.ok)
        if (!result.ok) {
            // behind a redirect there is nothing to ask: a certificate refused there is a proof that failed
            return if (pin.ca.isEmpty()) result else result.copy(tls = tls?.copy(trusted = true), error = result.error ?: texts.get(R.string.err_unproven_learned))
        }
        if (pin.ca.isEmpty() && pin.id.isNotEmpty()) {
            val known = pin.followed[origin]
            val followed = known != null && tls != null && (Fingerprint.same(tls.fingerprint, known) || step.tm?.by == PinningTrustManager.By.SYSTEM)
            if (!followed) return result.copy(ok = false, node = "", version = "", keyProof = false, passwordReveal = null, appMin = 0, features = emptyMap(), maintenance = false, tls = tls?.copy(trusted = false))
        }
        // another server at the target is none of the saved one's addresses; the saved address is replaced only where
        // the target passed without a question, which is under the server's CA
        if (pin.id.isNotEmpty() && (pin.node.isEmpty() || result.node == pin.node)) learnt.moved(pin.id, asked, at, permanent && pin.ca.isNotEmpty())
        return result
    }

    // ask asks the one address [at]: what the server's CA or fingerprint
    // does not prove is followed up by the hand-over, a new key's statements
    // or the signed answer, and then asked once more.
    private fun ask(at: String, pin: Pin, via: String?): Step {
        var step = connect(at, pin, via)
        // a redirect of anyone's leads only to a target that passes the check itself
        if (step.location != null) return step
        val tm = step.tm ?: return step
        val origin = Origins.of(at) ?: return step
        // nothing follows a certificate refused at the reverse proxy's address: no statement read there, no answer asked
        if (via != null && tm.refused) return step
        var p = pin
        // the server's own certificate outside its dates: nothing to ask the server, and no question a trust could answer
        tm.outdated?.let { return outdated(at, step, it) }
        if (p.ca.isNotEmpty()) {
            if (tm.refused) {
                val followed = statements(at, via) { list, leaf -> KeyStatements.newKey(list, p.ca, p.node, leaf, now()) }
                if (followed != null) {
                    if (p.id.isNotEmpty()) learnt.newKey(p.id, followed)
                    p = p.copy(ca = followed)
                    step = connect(at, p, via)
                }
            }
            // refused still, or trusted by the system alone: the server's signed answer proves the address, or nothing does
            val now = step.tm
            if (now != null && (now.refused || now.by == PinningTrustManager.By.SYSTEM) && step.location == null && !Origins.plain(at)) {
                step = try {
                    asker.answer(at, p, via)
                    connect(at, p, via)
                } catch (e: IOException) {
                    unproven(at, step, e)
                }
                if (step.tm?.by == PinningTrustManager.By.SYSTEM) step = unproven(at, step, Unproven("another certificate"))
            }
        } else if (p.learned.isNotEmpty()) {
            // a key nobody confirmed: an address the system vouches for is the server's only by the signed answer too; any
            // other, the box's own certificate at the LAN address included, is refused in the handshake (judge), with no
            // question and no loosening (AP ServerTrust, D40-A)
            if (tm.by == PinningTrustManager.By.SYSTEM && !Origins.plain(at)) {
                step = try {
                    asker.answer(at, p, via)
                    connect(at, p, via)
                } catch (e: IOException) {
                    unproven(at, step, e)
                }
                if (step.tm?.by == PinningTrustManager.By.SYSTEM) step = unproven(at, step, Unproven("another certificate"))
            }
        } else if (p.fp.isNotEmpty() && p.node.isNotEmpty() && tm.refused) {
            val ca = statements(at, via) { list, leaf -> KeyStatements.handOver(list, p.fp, p.node, leaf, now()) }
            if (ca != null) {
                if (p.id.isNotEmpty()) learnt.pinned(p.id, ca)
                p = p.copy(ca = ca)
                step = connect(at, p, via)
            }
        }
        val got = step.tm
        val leaf = got?.seen()
        // the pinned certificate itself, under the box's CA: the CA is pinned from here on. One trusted at a redirect's
        // target pins none: the address that redirects may be another box's.
        if (p.ca.isEmpty() && p.id.isNotEmpty() && got?.by == PinningTrustManager.By.PIN && leaf != null && leaf.caKey.isNotEmpty() &&
            Fingerprint.same(leaf.fingerprint, p.fp)
        ) {
            learnt.pinned(p.id, leaf.caKey)
            p = p.copy(ca = leaf.caKey)
        }
        if (p.ca.isNotEmpty() && leaf != null && got.by != null && got.by != PinningTrustManager.By.SYSTEM && got.by != PinningTrustManager.By.PASS) {
            proven.passed(p, origin, Proven.Pass(leaf.fingerprint))
        }
        return Step(step.result, p, step.tm, step.code, step.location)
    }

    // outdated is [step]'s address with a certificate of the server's CA
    // outside its dates [leaf]: an error that names them and the phone's time.
    private fun outdated(at: String, step: Step, leaf: X509Certificate): Step {
        val (from, until, clock) = dates(leaf, now())
        val error = texts.get(R.string.err_cert_dates, from, until, clock)
        return Step(ProbeResult(at, ok = false, tls = step.tm?.seen()?.copy(trusted = true), error = error), step.pin, step.tm)
    }

    // statements reads [at]'s key statements and lets [follow] judge them
    // against the certificate they came over.
    private fun statements(at: String, via: String?, follow: (List<KeyStatement>, X509Certificate) -> String?): String? {
        val (list, leaf) = asker.statements(at, via) ?: return null
        return follow(list, leaf)
    }

    // unproven is [step]'s address not proven by a signed answer: a
    // certificate the system does not trust stays the trust question's, one
    // it trusts is an address that does not answer for the server.
    private fun unproven(at: String, step: Step, e: IOException): Step {
        val tls = step.tm?.seen()
        val error = if (e is Unproven) texts.get(e.text) else unreachable(e)
        val trusted = step.tm?.refused == false
        return Step(ProbeResult(at, ok = false, tls = tls?.copy(trusted = trusted), error = error, unreached = e !is Unproven), step.pin, step.tm)
    }

    // connect asks [at]'s /healthz once, trusting what [pin] and the system do.
    private fun connect(at: String, pin: Pin, via: String?): Step {
        fun failed(error: String) = Step(ProbeResult(at, ok = false, error = error), pin)
        val target = healthz(at) ?: return failed(texts.get(R.string.err_bad_address, at))
        val dialled = try {
            dialer.open(URL(target), via)
        } catch (e: IOException) {
            return failed(texts.get(R.string.probe_unreachable, reason(e)))
        }
        val conn = dialled.connection as HttpURLConnection
        conn.connectTimeout = TIMEOUT_MS.toInt()
        conn.readTimeout = TIMEOUT_MS.toInt()
        conn.instanceFollowRedirects = false
        conn.useCaches = false
        conn.setRequestProperty("User-Agent", userAgent)
        conn.setRequestProperty("Accept", "application/json")
        val tm = (conn as? HttpsURLConnection)?.let { https ->
            val tm = PinningTrustManager(
                systemTrust,
                https.url.host.removePrefix("[").removeSuffix("]"),
                Fingerprint.canonical(pin.fp),
                ca = pin.ca,
                also = Origins.of(at)?.let(pin.followed::get).orEmpty(),
                pass = Origins.of(at)?.let { proven.pass(pin, it) },
                learned = pin.ca.isEmpty() && pin.learned.isNotEmpty(),
                systemToo = true,
                now = now,
                publicOnly = dialled.publicOnly,
            )
            https.sslSocketFactory = SSLContext.getInstance("TLS").apply { init(null, arrayOf(tm), null) }.socketFactory
            https.hostnameVerifier = HostnameVerifier { name, session -> tm.verifyHost(name, session) }
            tm
        }
        return try {
            val code = conn.responseCode
            val location = if (code == HttpURLConnection.HTTP_MOVED_PERM || code == HttpURLConnection.HTTP_MOVED_TEMP) conn.getHeaderField("Location") else null
            val body = if (code == HttpURLConnection.HTTP_OK) conn.inputStream.use { readAtMost(it, MAX_BODY) } else ""
            Step(interpret(at, code, body, tm?.seen()), pin, tm, code, location)
        } catch (e: IOException) {
            val seen = tm?.seen()
            val result = when {
                seen != null && !seen.trusted -> ProbeResult(at, ok = false, tls = seen)
                e is SocketTimeoutException -> ProbeResult(at, ok = false, tls = seen, error = texts.get(R.string.probe_timeout), unreached = true)
                else -> ProbeResult(at, ok = false, tls = seen, error = unreachable(e), unreached = true)
            }
            Step(result, pin, tm)
        } finally {
            conn.disconnect()
        }
    }

    /** interpret reads an answer of `/healthz`. */
    internal fun interpret(url: String, code: Int, body: String, tls: Tls?): ProbeResult {
        if (code != HttpURLConnection.HTTP_OK) {
            return ProbeResult(url, ok = false, tls = tls, error = texts.get(R.string.probe_status, code), unreached = true)
        }
        val o = try {
            JSONObject(body)
        } catch (e: JSONException) {
            null
        }
        if (o == null || o.opt("ok") != true) {
            return ProbeResult(url, ok = false, tls = tls, error = texts.get(R.string.probe_not_massimo))
        }
        return ProbeResult(url, ok = true, node = ServerStore.str(o, "node_id"), version = ServerStore.str(o, "version"), tls = tls,
            keyProof = o.optJSONObject("features")?.has("key_proof") == true,
            passwordReveal = o.opt("password_reveal") != false,
            appMin = appMinOf(o), features = featuresOf(o),
            maintenance = o.opt("maintenance") == true,
        )
    }

    /** appMinOf is `app_contract.min` where it is a whole number above 0, else 0: a server before the field says none. */
    private fun appMinOf(o: JSONObject): Int {
        val min = o.optJSONObject("app_contract")?.opt("min")
        return if (min is Int && min > 0) min else 0
    }

    /** featuresOf is the `features` object as the answer has it, each name with its version text; none where it is no object. */
    private fun featuresOf(o: JSONObject): Map<String, String> {
        val f = o.optJSONObject("features") ?: return emptyMap()
        val out = linkedMapOf<String, String>()
        for (k in f.keys()) out[k] = ServerStore.str(f, k)
        return out
    }

    companion object {
        const val TIMEOUT_MS = 4000L
        private const val GRACE_MS = 250L
        private const val MAX_BODY = 64 * 1024
        private const val STEPS = 3

        /** MAX_REDIRECTS is how many redirects in a row the probe follows (D25-C). */
        const val MAX_REDIRECTS = 5

        /** healthz is the URL probed for a server's address, null where it is no address of a server. */
        fun healthz(url: String): String? = try {
            ServerStore.address(url).ifEmpty { null }?.plus("healthz")
        } catch (e: BridgeException) {
            null
        }

        /** dates are [leaf]'s validity and the time [now] of the phone's clock, as err_cert_dates names them. */
        fun dates(leaf: X509Certificate, now: Date): Triple<String, String, String> {
            val date = DateFormat.getDateTimeInstance(DateFormat.MEDIUM, DateFormat.SHORT)
            return Triple(date.format(leaf.notBefore), date.format(leaf.notAfter), date.format(now))
        }

        private fun reason(e: Throwable): String = e.message ?: e.javaClass.simpleName

        private fun readAtMost(input: InputStream, max: Int): String {
            val buf = ByteArray(max)
            var n = 0
            while (n < max) {
                val r = input.read(buf, n, max - n)
                if (r < 0) break
                n += r
            }
            return String(buf, 0, n, Charsets.UTF_8)
        }
    }
}

/**
 * PinningTrustManager is the app's rule of a server's certificate, the leaf
 * alone: where the server has a CA ([ca], a [Pin]'s), one that CA signed and
 * within its dates, or the one of [pass], which a signed answer proved, and
 * the fingerprint counts for nothing; else the certificate whose fingerprint
 * is [accept], or [also], the one the user trusted at a redirect's target,
 * or a chain the system trusts for [host]. With [systemToo],
 * the probe's, a chain the system trusts is read from a server with a CA too
 * ([By.SYSTEM]), which proves nothing by itself. The signed answer's own
 * certificate is never a server's. With [learned], a server whose CA key
 * nobody confirmed (D37-A), a certificate counts only where the system
 * trusts it for [host] and a signed answer proved it, never by that key
 * alone; the probe reads one the system alone trusts, which proves nothing.
 * With [publicOnly], an address of the reverse proxy in the home network
 * (Dialled), a chain the system does not trust for [host] is refused before
 * anything else is asked of it, and its name must hold: no CA, key or
 * certificate the app holds widens what is taken there, the rules above
 * only narrowing it. It records what it saw, so that a refused
 * certificate is still reported with its fingerprint. Refusing throws in the
 * handshake: nothing is sent.
 */
@SuppressLint("CustomX509TrustManager") // pinning a server's own CA is the point
internal class PinningTrustManager(
    private val system: Prober.SystemTrust,
    private val host: String,
    private val accept: String?,
    private val ca: String = "",
    private val also: String = "",
    private val pass: Proven.Pass? = null,
    private val systemToo: Boolean = false,
    private val now: () -> Date = { Date() },
    private val learned: Boolean = false,
    private val publicOnly: Boolean = false,
) : X509TrustManager {
    /** By is what made the certificate count. */
    enum class By { PIN, CA, PASS, SYSTEM }

    @Volatile private var fingerprint: String? = null
    @Volatile private var selfSigned = false
    @Volatile private var details: CertDetails? = null
    @Volatile private var box: X509Certificate? = null

    /** by is what made the certificate count, null before a handshake did. */
    @Volatile var by: By? = null
        private set

    /** refused reports whether the certificate was refused. */
    @Volatile var refused = false
        private set

    /** leaf is the server's certificate as the handshake showed it. */
    @Volatile var leaf: X509Certificate? = null
        private set

    /** outdated is the certificate where it was refused for its dates alone: the server's CA signed it. */
    @Volatile var outdated: X509Certificate? = null
        private set

    override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {
        val leaf = chain?.firstOrNull() ?: throw CertificateException("no certificate")
        val fp = Fingerprint.of(leaf.encoded)
        fingerprint = fp
        selfSigned = isSelfSigned(leaf)
        details = CertDetails.of(leaf)
        box = CaTrust.boxCa(chain, now())
        this.leaf = leaf
        by = null
        refused = false
        outdated = null
        try {
            by = judge(leaf, fp, chain, authType.orEmpty())
        } catch (e: CertificateException) {
            refused = true
            outdated = CaTrust.outdated(ca, leaf.encoded, now())
            throw e
        }
    }

    private fun judge(leaf: X509Certificate, fp: String, chain: Array<X509Certificate>, authType: String): By {
        if (CaTrust.isProofCertificate(leaf)) throw CertificateException("the signed answer's certificate")
        if (publicOnly) system.check(chain, authType, host)
        if (learned) {
            // a certificate the user trusted at a redirect's target was confirmed, and counts as before
            if (Fingerprint.same(fp, also)) return By.PIN
            system.check(chain, authType, host)
            if (pass != null && Fingerprint.same(fp, pass.fp)) return By.PASS
            if (!systemToo) throw CertificateException("not proven to be the server's")
            return By.SYSTEM
        }
        if (ca.isEmpty()) {
            if (Fingerprint.same(fp, accept) || Fingerprint.same(fp, also)) return By.PIN
        } else {
            val at = now()
            if (CaTrust.serves(leaf, ca, at)) return By.CA
            if (pass != null && Fingerprint.same(fp, pass.fp) && CaTrust.inDates(leaf, at)) {
                if (pass.vouched == Vouched.ORIGIN) system.check(chain, authType, host)
                return By.PASS
            }
            if (!systemToo) throw CertificateException("not proven to be the server's")
        }
        system.check(chain, authType, host)
        return By.SYSTEM
    }

    /**
     * verifyHost checks the name of a certificate the system vouches for; a
     * pinned one, one under the server's CA and one a signed answer named are
     * the server's whatever their names.
     */
    fun verifyHost(name: String, session: SSLSession): Boolean {
        // under a key nobody confirmed, and at the reverse proxy's address, the name holds as for any server
        if (!publicOnly && (by == By.PIN || (!learned && (by == By.CA || (by == By.PASS && pass?.vouched != Vouched.ORIGIN))))) return true
        val ok = HttpsURLConnection.getDefaultHostnameVerifier().verify(name, session)
        if (!ok) refused = true
        return ok
    }

    override fun checkClientTrusted(chain: Array<X509Certificate>?, authType: String?) {
        throw CertificateException("no client certificates")
    }

    override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()

    /** seen is what the handshake showed of the server's certificate, null before one did. */
    fun seen(): Tls? = fingerprint?.let {
        val box = box
        Tls(it, selfSigned, !refused, details, box?.let { c -> Base64.getEncoder().encodeToString(c.publicKey.encoded) }.orEmpty(), box?.let(CaTrust::limitOf))
    }

    private fun isSelfSigned(c: X509Certificate): Boolean {
        if (c.subjectX500Principal != c.issuerX500Principal) return false
        return try {
            c.verify(c.publicKey)
            true
        } catch (e: Exception) {
            false
        }
    }
}

/** AndroidTrust is the system's trust, with the network security configuration's rules per host. */
class AndroidTrust : Prober.SystemTrust {
    private val ext: X509TrustManagerExtensions by lazy {
        val f = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
        f.init(null as KeyStore?)
        X509TrustManagerExtensions(f.trustManagers.filterIsInstance<X509TrustManager>().first())
    }

    override fun check(chain: Array<X509Certificate>, authType: String, host: String) {
        ext.checkServerTrusted(chain, authType, host)
    }
}
