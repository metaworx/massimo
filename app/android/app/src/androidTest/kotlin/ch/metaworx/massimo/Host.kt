// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.fail
import java.net.URL
import java.net.URLEncoder
import java.security.cert.X509Certificate
import java.time.Instant
import javax.net.ssl.HostnameVerifier
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSession
import javax.net.ssl.X509TrustManager

/**
 * Host is a server of the suite's as the test itself reads it, over the
 * certificate pinned by its fingerprint, as the app pins it: its audit
 * (`GET /api/v1/audit`, with the owner's key), where the app's steps are
 * read back, and who a session is (`GET /api/v1/me`). Nothing it sends or
 * reads is logged.
 */
class Host(private val target: Target) {
    /** Row is an audit row: its id, action, target (`token:<id>`, `user:<name>`), the token that made the request, how it went, its time, and, for a row of refused requests, the time of its last request ([last], else [time]); a refused row's time is its first request's. */
    data class Row(val id: Long, val action: String, val target: String, val tokenId: Long, val result: String, val time: Instant, val last: Instant = time)

    private val pinned = Pinned(target.fp)
    private val ssl = SSLContext.getInstance("TLS").apply { init(null, arrayOf(pinned), null) }

    /**
     * get sends `GET <path>` with [bearer], and with [proof] the phone's signature in `X-Massimo-Key-Proof`, which a
     * key bound to the phone and its sessions ask (AP MobileApp v1.7, Block 22); it returns the status and the body.
     */
    fun get(path: String, bearer: String, proof: String? = null): Pair<Int, String> {
        val c = open(path, bearer, proof)
        try {
            val code = c.responseCode
            val body = (if (code < HTTP_ERRORS) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: ""
            return code to body
        } finally {
            c.disconnect()
        }
    }

    /**
     * send sends `<method> <path>` with the JSON [body], with [bearer] where one is given, and returns the status, the
     * answer's object (empty for none) and the server's time (its `Date` header): a step a test makes at the server
     * itself, as a user's second factor turned on.
     */
    fun send(method: String, path: String, body: JSONObject, bearer: String? = null): Triple<Int, JSONObject, Instant> {
        val c = open(path, bearer, null)
        try {
            c.requestMethod = method
            c.doOutput = true
            c.setRequestProperty("Content-Type", "application/json")
            c.outputStream.use { it.write(body.toString().toByteArray()) }
            val code = c.responseCode
            val text = (if (code < HTTP_ERRORS) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() }.orEmpty()
            return Triple(code, JSONObject(text.ifEmpty { "{}" }), Instant.ofEpochMilli(c.getHeaderFieldDate("Date", 0)))
        } finally {
            c.disconnect()
        }
    }

    // open is a connection for `GET <path>` with [bearer], and [proof] where given, over the pinned certificate.
    private fun open(path: String, bearer: String?, proof: String? = null): HttpsURLConnection {
        val c = URL(target.url + path).openConnection() as HttpsURLConnection
        c.sslSocketFactory = ssl.socketFactory
        c.hostnameVerifier = pinned // the certificate is the pinned one, whatever names it holds
        c.connectTimeout = TIMEOUT_MS
        c.readTimeout = TIMEOUT_MS
        if (bearer != null) c.setRequestProperty("Authorization", "Bearer $bearer")
        if (proof != null) c.setRequestProperty(KeyProof.HEADER, proof)
        return c
    }

    // instant reads a time of the audit, failing with the row where it does not parse, so that no row is hidden by one.
    private fun instant(text: String, what: String, row: JSONObject): Instant =
        try {
            Instant.parse(text)
        } catch (e: java.time.format.DateTimeParseException) {
            fail("the audit's $what is not a time (\"$text\"): $row")
            throw e
        }

    /**
     * rows are the user's newest audit rows, at most [limit], newest first;
     * with [anyone] every row, those of requests refused before anyone was
     * known among them, which are one row per address and minute.
     */
    fun rows(limit: Int = ROWS, anyone: Boolean = false): List<Row> {
        val who = if (anyone) "" else "user=" + URLEncoder.encode(Rig.user, "UTF-8") + "&"
        val (code, body) = get("api/v1/audit?${who}limit=$limit", Rig.auditKey)
        assertEquals("GET /api/v1/audit at ${target.url}", 200, code)
        val a = JSONArray(body)
        return List(a.length()) { i ->
            val o = a.getJSONObject(i)
            val time = instant(o.optString("time"), "time", o)
            val last = o.optJSONObject("detail")?.optString("last").orEmpty()
            Row(o.optLong("id"), o.optString("action"), o.optString("target"), o.optLong("token_id"), o.optString("result"), time, if (last.isEmpty()) time else instant(last, "detail.last", o))
        }
    }

    /** mark is the newest audit row's id, 0 for none, before a step whose rows [since] reads. */
    fun mark(): Long = rows(1, anyone = true).firstOrNull()?.id ?: 0

    /** since are the user's audit rows after [mark], oldest first; with [anyone] every row. */
    fun since(mark: Long, anyone: Boolean = false): List<Row> = rows(anyone = anyone).filter { it.id > mark }.sortedBy { it.id }

    /**
     * stamp is a time on the server's clock for a step's refused requests:
     * everything before the call is before the stamp, and everything after
     * its return is after it. The server's `Date` header is to the second,
     * rounded down, so the call reads it, waits a second and returns it one
     * second on; the server's clock, not the phone's, since the audit's
     * times are the server's. Taken before the step [refusedSince] reads.
     */
    fun stamp(): Instant {
        val c = open("api/v1/audit?limit=1", Rig.auditKey)
        val date: Long
        try {
            assertEquals("GET /api/v1/audit at ${target.url}", 200, c.responseCode)
            date = c.getHeaderFieldDate("Date", 0)
            if (date <= 0) fail("no Date header in GET /api/v1/audit at ${target.url}")
        } finally {
            c.disconnect()
        }
        Thread.sleep(STAMP_MS)
        return Instant.ofEpochMilli(date).plusSeconds(1)
    }

    /**
     * refusedSince are the rows of refused requests, anyone's, that began at
     * or after [stamp], oldest first. The server writes an address's refused
     * requests as one row when their minute ends, so the row's id comes after
     * the steps that follow the refusal and an id cannot tell which step
     * caused it: a row is judged by its time, which is the first refused
     * request's. Read once the minute is over (a test sleeps 65 s), and
     * taken by every test that reads refused rows, never [since] with an id.
     * Two limits: a row names only its first request's action, so a later
     * refusal of another action within its minute is not seen; and a row
     * that began before the stamp and ended after it holds refusals of both
     * sides and cannot be judged, so it fails the test, naming the row.
     */
    fun refusedSince(stamp: Instant): List<Row> {
        val refused = rows(anyone = true).filter { it.result == "refused" }
        refused.firstOrNull { it.time.isBefore(stamp) && !it.last.isBefore(stamp) }?.let {
            fail("a row of refused requests straddles the stamp $stamp: $it")
        }
        return refused.filter { !it.time.isBefore(stamp) }.sortedBy { it.time }
    }

    /**
     * revokedByCode waits until the audit has the token [tokenId] revoked
     * by its code after [mark], a row of nobody's, and fails with the rows
     * it saw where that does not come within [Wait.WAIT_MS].
     */
    fun revokedByCode(mark: Long, tokenId: Long) {
        var rows: List<Row> = emptyList()
        val revoked = Wait.within {
            rows = since(mark, anyone = true)
            rows.any { it.action == "token.revoke_code" && it.target == "token:$tokenId" && it.result == "ok" }
        }
        if (!revoked) fail("the token $tokenId not revoked by its code: $rows")
    }

    /** sessionId is the row of the session [token] at the server (`GET /api/v1/me`'s `token.id`), with [proof] for a bound session. */
    fun sessionId(token: String, proof: String? = null): Long {
        val (code, body) = get("api/v1/me", token, proof)
        assertEquals("GET /api/v1/me at ${target.url}", 200, code)
        val id = JSONObject(body).optJSONObject("token")?.optLong("id") ?: 0
        if (id <= 0) fail("no session's id in GET /api/v1/me at ${target.url}")
        return id
    }

    /** status is the status `GET /api/v1/me` answers to [token]: 200 while it is valid, 401 once it ended. */
    fun status(token: String): Int = get("api/v1/me", token).first

    /**
     * listed says whether the live sessions and keys of the suite's user (`GET /api/v1/users/{name}/tokens`, with the
     * owner's key) hold the token [tokenId]: how a bound session is seen ended once the phone's signing key is gone
     * with its login, since no request of it can be signed then.
     */
    fun listed(tokenId: Long): Boolean {
        val (code, body) = get("api/v1/users/" + URLEncoder.encode(Rig.user, "UTF-8") + "/tokens", Rig.auditKey)
        assertEquals("GET /api/v1/users/${Rig.user}/tokens at ${target.url}", 200, code)
        val a = JSONArray(body)
        return (0 until a.length()).any { a.getJSONObject(it).optLong("id") == tokenId }
    }

    // Pinned trusts the one certificate whose fingerprint is the server's
    // (Fingerprint, as the server writes it), for any host name.
    private class Pinned(private val fp: String) : X509TrustManager, HostnameVerifier {
        override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {
            val leaf = chain?.firstOrNull() ?: throw java.security.cert.CertificateException("no certificate")
            if (!Fingerprint.same(Fingerprint.of(leaf.encoded), fp)) throw java.security.cert.CertificateException("not the pinned certificate")
        }

        override fun checkClientTrusted(chain: Array<X509Certificate>?, authType: String?) =
            throw java.security.cert.CertificateException("no client certificates")

        override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()

        override fun verify(hostname: String?, session: SSLSession?): Boolean {
            val leaf = session?.peerCertificates?.firstOrNull() as? X509Certificate ?: return false
            return Fingerprint.same(Fingerprint.of(leaf.encoded), fp)
        }
    }

    private companion object {
        const val TIMEOUT_MS = 10_000
        const val HTTP_ERRORS = 400
        const val ROWS = 200
        const val STAMP_MS = 1_000L
    }
}
