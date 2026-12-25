// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.annotation.SuppressLint
import org.json.JSONException
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.SocketTimeoutException
import java.net.URL
import java.security.SecureRandom
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.Date
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.ExecutionException
import java.util.concurrent.FutureTask
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
import javax.net.ssl.HostnameVerifier
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.X509TrustManager

/**
 * Proven is what the app found of addresses while it runs: the certificate at
 * which an address proved it is a server's ([Pass]), and the CA seen beside a
 * certificate, which a trust question takes where the user trusts it
 * ([Candidate]). One for the process (MassimoApp).
 */
class Proven {
    /** Pass is a certificate, by its fingerprint, that proved an address: under the CA ([vouched] null), or by a signed answer. */
    data class Pass(val fp: String, val vouched: Vouched? = null)

    /**
     * Candidate is what a trust question of a certificate pins beside it: the
     * box's CA that signed it, "" for none, and the origin a redirect led to,
     * "" for none; [leaf] is the certificate itself, as the probe saw it.
     */
    data class Candidate(val ca: String, val follow: String, val leaf: X509Certificate? = null)

    private data class At(val ca: String, val node: String, val origin: String)

    private val passes = ConcurrentHashMap<At, Pass>()
    private val certAt = ConcurrentHashMap.newKeySet<At>()
    private val candidates = ConcurrentHashMap<String, Candidate>()
    private val firstProofs = ConcurrentHashMap<Triple<String, String, String>, Lazy<String?>>()
    private val learnedCas = ConcurrentHashMap<Pair<String, String>, String>()
    private val linkedCas = ConcurrentHashMap<Pair<String, String>, String>()
    private val linkedUrls = ConcurrentHashMap.newKeySet<Triple<String, String, String>>()

    /**
     * firstProof runs [ask] for [pin]'s server at [base] once while the app
     * runs and answers what it gave then, "" for nothing; a caller meanwhile
     * waits for it. Where [ask] gives null, the address was not reached or
     * asked to be asked later: that counts for no asking.
     */
    fun firstProof(pin: Pin, base: String, ask: () -> String?): String {
        val key = Triple(pin.id, pin.node, base)
        val asked = firstProofs.computeIfAbsent(key) { lazy(ask) }
        val got = asked.value
        if (got == null) firstProofs.remove(key, asked)
        return got.orEmpty()
    }

    /** learned is the CA key learned of [pin]'s server while the app runs, null for none. */
    fun learned(pin: Pin): String? = learnedCas[pin.id to pin.node]

    /** learn keeps that [ca] was learned of [pin]'s server. */
    fun learn(pin: Pin, ca: String) {
        learnedCas[pin.id to pin.node] = ca
    }

    /**
     * linked keeps that the signed answer of the server of [node] carried the CA key [ca], whose fingerprint is [fingerprint], the
     * one a link named: what the app proved itself, which a save of that link's server takes (D37-A, the link's `ca`).
     * [url] is the address that proved it, the one a sign-in's first contact may go to ([linkedAt]).
     */
    fun linked(node: String, fingerprint: String, ca: String, url: String) {
        linkedCas[node to fingerprint] = ca
        linkedUrls.add(Triple(node, fingerprint, url))
    }

    /** linkedAt is [linkedKey] where the address [url] itself proved it, else null. */
    fun linkedAt(node: String, fingerprint: String, url: String): String? =
        if (Triple(node, fingerprint, url) in linkedUrls) linkedKey(node, fingerprint) else null

    /** linkedKey is the CA key [linked] kept for [node] and [fingerprint], null for none. */
    fun linkedKey(node: String, fingerprint: String): String? = linkedCas[node to fingerprint]

    /** unlink drops what [linked] kept for [node] and [fingerprint], once the server it was proved for is saved. */
    fun unlink(node: String, fingerprint: String) {
        linkedCas.remove(node to fingerprint)
        linkedUrls.removeAll { it.first == node && it.second == fingerprint }
    }

    /** pass is what proved [origin] for [pin], null for nothing yet. */
    fun pass(pin: Pin, origin: String): Pass? = passes[At(pin.signer, pin.node, origin)]

    /** passed keeps [pass] for [pin] at [origin]. */
    fun passed(pin: Pin, origin: String, pass: Pass) {
        passes[At(pin.signer, pin.node, origin)] = pass
    }

    /** answeredCert reports whether a signed answer at [origin] named a certificate, for [pin]'s server or one of its node and CA key. */
    fun answeredCert(pin: Pin, origin: String): Boolean = origin in pin.certAt || At(pin.signer, pin.node, origin) in certAt

    /** noteCert keeps that a signed answer at [origin] named a certificate. */
    fun noteCert(pin: Pin, origin: String) {
        certAt.add(At(pin.signer, pin.node, origin))
    }

    /** offer keeps what a trust question of the certificate [fp] pins. */
    fun offer(fp: String, candidate: Candidate) {
        candidates[fp] = candidate
    }

    /** candidate is what was offered for [fp], null where no probe saw it. */
    fun candidate(fp: String): Candidate? = Fingerprint.canonical(fp)?.let { candidates[it] }
}

/** Learnt is what a probe or a request finds that the app keeps of a saved server, by its id (ServerStore). */
interface Learnt {
    /** pinned is the CA key [ca] the server is pinned to from now on, by the hand-over (D18-A) or its own certificate. */
    fun pinned(id: String, ca: String)

    /** newKey is the server's new CA key [ca], which the old one vouched for (D21-D): the user signs in again. */
    fun newKey(id: String, ca: String)

    /**
     * learned is the CA key [ca] that a signed answer at [base] carried for a
     * server the app had nothing pinned of (D37-A), asked of its [node]:
     * kept, as a key nobody confirmed, only where the record still has that
     * node and address and still nothing pinned; false where it is not kept.
     */
    fun learned(id: String, node: String, base: String, ca: String): Boolean

    /** answeredCert is a signed answer at [origin] that named a certificate. */
    fun answeredCert(id: String, origin: String)

    /** moved is the address [to] that [from] redirected to; [permanent] where the saved address is replaced by it (D25-C). */
    fun moved(id: String, from: String, to: String, permanent: Boolean)

    /** NONE keeps nothing. */
    object NONE : Learnt {
        override fun pinned(id: String, ca: String) {}

        override fun newKey(id: String, ca: String) {}

        override fun learned(id: String, node: String, base: String, ca: String): Boolean = false

        override fun answeredCert(id: String, origin: String) {}

        override fun moved(id: String, from: String, to: String, permanent: Boolean) {}
    }
}

/**
 * LeafRecorder accepts whatever certificate a server shows and keeps it, for
 * the two requests that carry nothing the app holds and whose answers are
 * checked against it: the signed answer's and the key statements'. A
 * certificate marked as the signed answer's own is refused.
 */
@SuppressLint("CustomX509TrustManager") // checks nothing by design: what comes over it is verified against the certificate seen
internal class LeafRecorder(private val check: ((Array<X509Certificate>, String) -> Unit)? = null) : X509TrustManager {
    @Volatile var chain: Array<X509Certificate> = emptyArray()
        private set
    @Volatile var authType: String = ""
        private set

    val leaf: X509Certificate? get() = chain.firstOrNull()

    @Suppress("TrustAllX509TrustManager") // nothing held is sent, and the answer is verified against the certificate seen
    override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {
        val leaf = chain?.firstOrNull() ?: throw CertificateException("no certificate")
        if (CaTrust.isProofCertificate(leaf)) throw CertificateException("the signed answer's certificate")
        check?.invoke(chain, authType.orEmpty())
        this.chain = chain
        this.authType = authType.orEmpty()
    }

    override fun checkClientTrusted(chain: Array<X509Certificate>?, authType: String?) {
        throw CertificateException("no client certificates")
    }

    override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()
}

/**
 * Asker asks an address for the signed answer and for the key statements,
 * over connections of their own that send nothing the app holds: the
 * User-Agent, and for the answer a random number and the origin asked. No
 * `Origin` header goes with them, so that the server's cross-origin
 * protection does not refuse them behind a proxy that rewrites `Host`.
 */
class Asker(
    private val userAgent: String,
    private val systemTrust: Prober.SystemTrust,
    private val proven: Proven,
    private val learnt: Learnt,
    private val timeoutMs: Int,
    private val now: () -> Date = { Date() },
    // the whole of one asking: an answer that trickles in holds the requests that wait for it no longer
    private val deadlineMs: Long = 2L * timeoutMs,
    private val dialer: Dialer = Dialer(),
) {
    private class Fetched(val code: Int, val text: String, val recorder: LeafRecorder, val named: Boolean)

    /**
     * answer proves [base], an `https://` address, for [pin] by the signed
     * answer, and keeps the pass for the certificate the answer's connection
     * showed. It throws [Unproven] where the address does not prove it, and
     * an [IOException] where it is not reached. [via] is where the address is
     * dialled (Dialer).
     */
    fun answer(base: String, pin: Pin, via: String? = dialer.via(base)): Proven.Pass {
        val origin = Origins.of(base) ?: throw Unproven("address")
        if (pin.signer.isEmpty() || !origin.startsWith("https://")) throw Unproven("plain")
        val pass = ask(base, origin, pin, learning = false, via).pass
        // an address that named its certificate never falls back to naming itself
        if (pass.vouched == Vouched.ORIGIN && proven.answeredCert(pin, origin)) throw Unproven("cert before")
        keep(pin, origin, pass)
        return pass
    }

    /**
     * learn is the CA key of a server the app has pinned nothing of, neither
     * a CA nor a certificate (D37-A): the signed answer at [base], an
     * `https://` address saved as the server's, whose certificate a system
     * authority vouched for, carries the key, and is taken under it with
     * every check of a pinned CA's answer. The key is kept as one nobody
     * confirmed ([Pin.learned]): it only narrows what is accepted. An address
     * written as a number is not asked. An address is asked once while the
     * app runs, one not reached or asking to be asked later not counted; ""
     * where it gives no key, and nothing is changed or said then.
     */
    fun learn(base: String, pin: Pin): String {
        if (pin.id.isEmpty() || pin.node.isEmpty() || pin.signer.isNotEmpty() || pin.fp.isNotEmpty() || pin.followed.isNotEmpty()) return ""
        // learned already, by a caller that read the record before
        proven.learned(pin)?.let { return it }
        val origin = Origins.of(base) ?: return ""
        if (base !in pin.saved || !origin.startsWith("https://") || Origins.numbered(base)) return ""
        return proven.firstProof(pin, base) {
            try {
                val got = ask(base, origin, pin, learning = true, dialer.via(base))
                if (!learnt.learned(pin.id, pin.node, base, got.ca)) {
                    ""
                } else {
                    keep(pin.copy(learned = got.ca), origin, got.pass)
                    proven.learn(pin, got.ca)
                    got.ca
                }
            } catch (e: Unproven) {
                // an older server, a refusal, a bad answer: the app goes on as before; a bound is asked again later
                if (e.later) null else ""
            } catch (e: IOException) {
                null
            } catch (e: Exception) {
                ""
            }
        }
    }

    /**
     * key is the CA key the signed answer at [base] carries for the server of
     * [node], as [learn] reads it but for a record: asked of an `https://`
     * address a system authority vouches for, taken under the key it carries
     * with every check of a pinned CA's answer, and kept nowhere. A link's
     * address is asked so, before the server is added, to compare the key with
     * the link's `ca`. It throws [Unproven] where the address does not prove
     * it, and an [IOException] where it is not reached.
     */
    fun key(base: String, node: String, via: String? = dialer.via(base)): String {
        val origin = Origins.of(base) ?: throw Unproven("address")
        if (node.isEmpty() || !origin.startsWith("https://") || Origins.numbered(base)) throw Unproven("plain")
        return ask(base, origin, Pin(node = node), learning = true, via).ca
    }

    // keep notes what an answer at [origin] proved for [pin].
    private fun keep(pin: Pin, origin: String, pass: Proven.Pass) {
        if (pass.vouched == Vouched.CERT) {
            proven.noteCert(pin, origin)
            if (pin.id.isNotEmpty()) learnt.answeredCert(pin.id, origin)
        }
        proven.passed(pin, origin, pass)
    }

    private class Answered(val ca: String, val pass: Proven.Pass)

    // ask asks [base] for a signed answer and takes it under the CA key of
    // [pin], or with [learning] under the key it carries. Under a key nobody
    // confirmed it is taken only where a system authority vouched for the
    // certificate of the connection it came over.
    private fun ask(base: String, origin: String, pin: Pin, learning: Boolean, via: String?): Answered {
        val nonce = Base64.getEncoder().encodeToString(ByteArray(NONCE).also(random::nextBytes))
        val body = JSONObject().put("purpose", SignedAnswer.PURPOSE).put("nonce", nonce).put("origin", origin)
        val got = fetch(base, "api/v1/server-proof", body, via)
        if (got.code != HttpURLConnection.HTTP_OK) {
            throw Unproven("refused", later = got.code == HTTP_TOO_MANY || got.code >= HttpURLConnection.HTTP_INTERNAL_ERROR)
        }
        val leaf = got.recorder.leaf ?: throw Unproven("no certificate")
        val at = now()
        val answer = try {
            JSONObject(got.text)
        } catch (e: JSONException) {
            throw Unproven("not an answer")
        }
        // the key the answer carries counts only where nothing is pinned: the pinned one decides
        val ca = if (learning) CaTrust.canonical(ServerStore.str(answer, "ca_key")) ?: throw Unproven("no CA key") else pin.signer
        val system = systemVouched(base, got)
        val vouched = SignedAnswer.verify(answer, ca, pin.node, nonce, origin, leaf, system, at)
        if (pin.ca.isEmpty() && !system) throw Unproven("no system authority")
        return Answered(ca, Proven.Pass(Fingerprint.of(leaf.encoded), vouched))
    }

    /**
     * statements reads [base]'s key statements and the certificate of the
     * connection they came over; null where the address gives none.
     */
    fun statements(base: String, via: String? = dialer.via(base)): Pair<List<KeyStatement>, X509Certificate>? {
        if (Origins.plain(base)) return null
        val got = try {
            fetch(base, "api/v1/key-statements", null, via)
        } catch (e: IOException) {
            return null
        }
        val leaf = got.recorder.leaf ?: return null
        if (got.code != HttpURLConnection.HTTP_OK) return null
        return try {
            KeyStatements.parse(JSONObject(got.text)) to leaf
        } catch (e: JSONException) {
            null
        }
    }

    // systemVouched reports whether a system authority signed the certificate seen, for the address's host.
    private fun systemVouched(base: String, got: Fetched): Boolean {
        if (!got.named) return false
        val host = URL(base).host.removePrefix("[").removeSuffix("]")
        return try {
            systemTrust.check(got.recorder.chain, got.recorder.authType, host)
            true
        } catch (e: CertificateException) {
            false
        }
    }

    // fetch asks [path] of [base]. At the reverse proxy's address at home the system's check for the name is made in
    // the handshake, so that nothing at all is sent to a host that does not pass it.
    private fun fetch(base: String, path: String, body: JSONObject?, via: String?, accept: ((Array<X509Certificate>) -> Unit)? = null): Fetched {
        val target = Prober.healthz(base)?.removeSuffix("healthz")?.plus(path) ?: throw IOException("not the address of a server")
        val url = URL(target)
        val dialled = dialer.open(url, via)
        val conn = dialled.connection as? HttpsURLConnection ?: throw Unproven("plain")
        val host = url.host.removePrefix("[").removeSuffix("]")
        val recorder = LeafRecorder { chain, authType ->
            if (dialled.publicOnly) systemTrust.check(chain, authType, host)
            accept?.invoke(chain)
        }
        // the platform calls the verifier where the name is not its own to decide: it says whether the name holds
        var named = true
        conn.sslSocketFactory = SSLContext.getInstance("TLS").apply { init(null, arrayOf(recorder), null) }.socketFactory
        conn.hostnameVerifier = HostnameVerifier { name, session ->
            named = HttpsURLConnection.getDefaultHostnameVerifier().verify(name, session)
            named || !dialled.publicOnly
        }
        conn.connectTimeout = timeoutMs
        conn.readTimeout = timeoutMs
        conn.instanceFollowRedirects = false
        conn.useCaches = false
        conn.setRequestProperty("User-Agent", userAgent)
        conn.setRequestProperty("Accept", "application/json")
        return within(conn) { exchange(conn, body, recorder) { named } }
    }

    /**
     * first is the request a sign-in makes of an `https://` address the app
     * trusts nothing of yet (AP AppPages v2.2, Block 31, D55-A): [accept]
     * judges the certificate in the handshake and throws to refuse it, so
     * that not a byte of [body] is sent. It answers the status, the text of a
     * 200 and the chain of the handshake that [accept] passed.
     */
    fun first(base: String, path: String, body: JSONObject, accept: (Array<X509Certificate>) -> Unit): Triple<Int, String, Array<X509Certificate>> {
        val got = fetch(base, path, body, dialer.via(base), accept)
        return Triple(got.code, got.text, got.recorder.chain)
    }

    // within runs [work] over [conn] for [deadlineMs] at most: each read's own time-out starts anew with every byte.
    private fun within(conn: HttpsURLConnection, work: () -> Fetched): Fetched {
        val task = FutureTask(work)
        Thread(task, "massimo-proof").apply { isDaemon = true }.start()
        return try {
            task.get(deadlineMs, TimeUnit.MILLISECONDS)
        } catch (e: TimeoutException) {
            // the connection closed from its own thread, the caller not held by the closing
            Thread({ conn.disconnect() }, "massimo-proof-end").apply { isDaemon = true }.start()
            throw SocketTimeoutException("no whole answer in time")
        } catch (e: ExecutionException) {
            throw e.cause as? IOException ?: IOException(e.cause)
        }
    }

    private fun exchange(conn: HttpsURLConnection, body: JSONObject?, recorder: LeafRecorder, named: () -> Boolean): Fetched {
        val end = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(deadlineMs)
        try {
            if (body != null) {
                conn.requestMethod = "POST"
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
            }
            val code = conn.responseCode
            val text = if (code == HttpURLConnection.HTTP_OK) conn.inputStream.use { readAtMost(it, end) } else ""
            return Fetched(code, text, recorder, named())
        } finally {
            conn.disconnect()
        }
    }

    // readAtMost reads the answer up to [MAX_BODY], until [end] at the latest, so that a thread nobody waits for ends too.
    private fun readAtMost(input: InputStream, end: Long): String {
        val out = ByteArrayOutputStream()
        val buf = ByteArray(4096)
        while (out.size() <= MAX_BODY) {
            if (System.nanoTime() > end) throw SocketTimeoutException("no whole answer in time")
            val r = input.read(buf)
            if (r < 0) return out.toString(Charsets.UTF_8.name())
            out.write(buf, 0, r)
        }
        throw IOException("the answer is too long")
    }

    private companion object {
        const val NONCE = 32
        const val MAX_BODY = 128 * 1024
        const val HTTP_TOO_MANY = 429
        val random = SecureRandom()
    }
}
