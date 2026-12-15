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
import java.net.URL
import java.security.SecureRandom
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.Date
import java.util.concurrent.ConcurrentHashMap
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
    private val certAt = ConcurrentHashMap.newKeySet<Pair<String, String>>()
    private val candidates = ConcurrentHashMap<String, Candidate>()
    private val firstProofs = ConcurrentHashMap<Triple<String, String, String>, Lazy<String>>()
    private val learnedCas = ConcurrentHashMap<Pair<String, String>, String>()

    /**
     * firstProof runs [ask] for [pin]'s server at [base] once while the app
     * runs and answers what it gave then; a caller meanwhile waits for it.
     */
    fun firstProof(pin: Pin, base: String, ask: () -> String): String = firstProofs.computeIfAbsent(Triple(pin.id, pin.node, base)) { lazy(ask) }.value

    /** learned is the CA key learned of [pin]'s server while the app runs, null for none. */
    fun learned(pin: Pin): String? = learnedCas[pin.id to pin.node]

    /** learn keeps that [ca] was learned of [pin]'s server. */
    fun learn(pin: Pin, ca: String) {
        learnedCas[pin.id to pin.node] = ca
    }

    /** pass is what proved [origin] for [pin], null for nothing yet. */
    fun pass(pin: Pin, origin: String): Pass? = passes[At(pin.ca, pin.node, origin)]

    /** passed keeps [pass] for [pin] at [origin]. */
    fun passed(pin: Pin, origin: String, pass: Pass) {
        passes[At(pin.ca, pin.node, origin)] = pass
    }

    /** answeredCert reports whether a signed answer at [origin] named a certificate, for [pin]'s server or one of its node. */
    fun answeredCert(pin: Pin, origin: String): Boolean = origin in pin.certAt || (pin.node to origin) in certAt

    /** noteCert keeps that a signed answer at [origin] named a certificate. */
    fun noteCert(pin: Pin, origin: String) {
        certAt.add(pin.node to origin)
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
     * learned is the CA key [ca] that a signed answer carried for a server
     * the app had nothing pinned of (D37-A); false where it is not kept.
     */
    fun learned(id: String, ca: String): Boolean

    /** answeredCert is a signed answer at [origin] that named a certificate. */
    fun answeredCert(id: String, origin: String)

    /** moved is the address [to] that [from] redirected to; [permanent] where the saved address is replaced by it (D25-C). */
    fun moved(id: String, from: String, to: String, permanent: Boolean)

    /** NONE keeps nothing. */
    object NONE : Learnt {
        override fun pinned(id: String, ca: String) {}

        override fun newKey(id: String, ca: String) {}

        override fun learned(id: String, ca: String): Boolean = false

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
internal class LeafRecorder : X509TrustManager {
    @Volatile var chain: Array<X509Certificate> = emptyArray()
        private set
    @Volatile var authType: String = ""
        private set

    val leaf: X509Certificate? get() = chain.firstOrNull()

    @Suppress("TrustAllX509TrustManager") // nothing held is sent, and the answer is verified against the certificate seen
    override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {
        val leaf = chain?.firstOrNull() ?: throw CertificateException("no certificate")
        if (CaTrust.isProofCertificate(leaf)) throw CertificateException("the signed answer's certificate")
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
) {
    private class Fetched(val code: Int, val text: String, val recorder: LeafRecorder, val named: Boolean)

    /**
     * answer proves [base], an `https://` address, for [pin] by the signed
     * answer, and keeps the pass for the certificate the answer's connection
     * showed. It throws [Unproven] where the address does not prove it, and
     * an [IOException] where it is not reached.
     */
    fun answer(base: String, pin: Pin): Proven.Pass {
        val origin = Origins.of(base) ?: throw Unproven("address")
        if (pin.ca.isEmpty() || !origin.startsWith("https://")) throw Unproven("plain")
        val pass = ask(base, origin, pin, learning = false).pass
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
     * every check of a pinned CA's answer. The key is the server's pinned CA
     * from then on. An address is asked once while the app runs; "" where it
     * gives no key, and nothing is changed or said then.
     */
    fun learn(base: String, pin: Pin): String {
        if (pin.id.isEmpty() || pin.node.isEmpty() || pin.ca.isNotEmpty() || pin.fp.isNotEmpty() || pin.followed.isNotEmpty()) return ""
        // learned already, by a caller that read the record before
        proven.learned(pin)?.let { return it }
        val origin = Origins.of(base) ?: return ""
        if (base !in pin.saved || !origin.startsWith("https://")) return ""
        return proven.firstProof(pin, base) {
            try {
                val got = ask(base, origin, pin, learning = true)
                if (!learnt.learned(pin.id, got.ca)) {
                    ""
                } else {
                    keep(pin.copy(ca = got.ca), origin, got.pass)
                    proven.learn(pin, got.ca)
                    got.ca
                }
            } catch (e: Exception) {
                // an older server, a refusal, a bound, a bad answer: the app goes on as before
                ""
            }
        }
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

    // ask asks [base] for a signed answer and takes it under the CA pinned,
    // or with [learning] under the key it carries, where a system authority
    // vouched for the certificate of the connection it came over.
    private fun ask(base: String, origin: String, pin: Pin, learning: Boolean): Answered {
        val nonce = Base64.getEncoder().encodeToString(ByteArray(NONCE).also(random::nextBytes))
        val body = JSONObject().put("purpose", SignedAnswer.PURPOSE).put("nonce", nonce).put("origin", origin)
        val got = fetch(base, "api/v1/server-proof", body)
        if (got.code != HttpURLConnection.HTTP_OK) throw Unproven("refused")
        val leaf = got.recorder.leaf ?: throw Unproven("no certificate")
        val at = now()
        val answer = try {
            JSONObject(got.text)
        } catch (e: JSONException) {
            throw Unproven("not an answer")
        }
        // the key the answer carries counts only where nothing is pinned: the pinned one decides
        val ca = if (learning) CaTrust.canonical(ServerStore.str(answer, "ca_key")) ?: throw Unproven("no CA key") else pin.ca
        val system = systemVouched(base, got)
        val vouched = SignedAnswer.verify(answer, ca, pin.node, nonce, origin, leaf, system, at)
        if (learning && !system) throw Unproven("no system authority")
        return Answered(ca, Proven.Pass(Fingerprint.of(leaf.encoded), vouched))
    }

    /**
     * statements reads [base]'s key statements and the certificate of the
     * connection they came over; null where the address gives none.
     */
    fun statements(base: String): Pair<List<KeyStatement>, X509Certificate>? {
        if (Origins.plain(base)) return null
        val got = try {
            fetch(base, "api/v1/key-statements", null)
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

    private fun fetch(base: String, path: String, body: JSONObject?): Fetched {
        val target = Prober.healthz(base)?.removeSuffix("healthz")?.plus(path) ?: throw IOException("not the address of a server")
        val conn = URL(target).openConnection() as? HttpsURLConnection ?: throw Unproven("plain")
        val recorder = LeafRecorder()
        // the platform calls the verifier where the name is not its own to decide: it says whether the name holds
        var named = true
        conn.sslSocketFactory = SSLContext.getInstance("TLS").apply { init(null, arrayOf(recorder), null) }.socketFactory
        conn.hostnameVerifier = HostnameVerifier { name, session ->
            named = HttpsURLConnection.getDefaultHostnameVerifier().verify(name, session)
            true
        }
        conn.connectTimeout = timeoutMs
        conn.readTimeout = timeoutMs
        conn.instanceFollowRedirects = false
        conn.useCaches = false
        conn.setRequestProperty("User-Agent", userAgent)
        conn.setRequestProperty("Accept", "application/json")
        try {
            if (body != null) {
                conn.requestMethod = "POST"
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
            }
            val code = conn.responseCode
            val text = if (code == HttpURLConnection.HTTP_OK) conn.inputStream.use(::readAtMost) else ""
            return Fetched(code, text, recorder, named)
        } finally {
            conn.disconnect()
        }
    }

    private fun readAtMost(input: InputStream): String {
        val out = ByteArrayOutputStream()
        val buf = ByteArray(4096)
        while (out.size() <= MAX_BODY) {
            val r = input.read(buf)
            if (r < 0) return out.toString(Charsets.UTF_8.name())
            out.write(buf, 0, r)
        }
        throw IOException("the answer is too long")
    }

    private companion object {
        const val NONCE = 32
        const val MAX_BODY = 128 * 1024
        val random = SecureRandom()
    }
}
