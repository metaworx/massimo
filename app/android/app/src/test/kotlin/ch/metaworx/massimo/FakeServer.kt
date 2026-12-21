// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import java.io.Closeable
import java.net.InetAddress
import java.net.InetSocketAddress

/**
 * FakeServer answers as a Massimo server for the revokes' tests
 * (RevokerTest, KeysLeftTest), on loopback at [base], and records each
 * request as "<method> <path> <bearer>". Each request is answered on its
 * own thread, so that a test can hold one answer while others are asked.
 *
 * Anna's sessions: `session-anna` (row 7), made with her password;
 * `session-anna-fp` (row 8), made from her key 42; `session-anna-expiring`
 * (row 10), which may list her tokens but is refused (401) by the revoke;
 * `session-anna-quiet` (row 11), whose list of her tokens comes back empty;
 * `session-anna-broken`, whose `GET /api/v1/me` fails (500);
 * `session-anna-bound` (row 54), made from her key 56, a bound key whose
 * secret `key-bound` makes it at `POST /api/v1/login/key` (AP MobileApp,
 * D165-A), where any other key is refused (401).
 * `key-own` is her key 45 used as the bearer, `key-secret` her key itself
 * for the revoke by key, which `DELETE /api/v1/me/token` does not know, as
 * a server older than that route (404); `key-self-<id>` her key of that id,
 * which revokes itself there. `session-bob` is Bob's (row 9); every other
 * bearer is refused (401).
 *
 * Anna's tokens as `GET /api/v1/users/anna/tokens` lists them: her keys
 * 42, 44 to 49 while not revoked, and the sessions 7, 8, 10, 51 and 52, 52
 * while not revoked, each session made at 2026-11-20T10:00:<id>Z, as
 * `GET /api/v1/me` says too, and the session 53, listed without its time as
 * a server that wrote none would list it, while not revoked; 43 is gone
 * already. The revoke of 42, 45, 46, 49 and
 * 52 succeeds once (then 404), 44 fails (500), 47 is refused (403), 48
 * drops the connection, and any other id is 404.
 *
 * It is also the phone's own server for the adapter's `PUT /api/v1/settings`
 * (AP MobileApp v2.0, Block 7): on an open server a write of `auth.keep_open`
 * needs no token and is kept ([keepOpen]); with [users] it is refused (401), as
 * a server with users refuses a write with no token, and with [usersCame] a
 * `true` is a 409 `setting_keep_open_users`, as the server answers where the
 * first user came between the app's look and its write.
 */
class FakeServer : Closeable {
    private val seen = mutableListOf<String>()
    private val gone = mutableSetOf(43L)
    private val ended = mutableSetOf<Long>()
    private val server: HttpServer = HttpServer.create(InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0)

    /** base is the server's address, as a Server keeps it. */
    val base: String

    /** closed is an address where nothing answers: the discard port, as tools/ui-test/run.sh takes it. */
    val closed: String = "http://127.0.0.1:9/"

    private val pool = java.util.concurrent.Executors.newCachedThreadPool { r -> Thread(r).apply { isDaemon = true } }

    init {
        // a thread for each request, so that a test can hold one answer while others are asked
        server.executor = pool
        server.createContext("/massimo/api/v1/") { ex -> handle(ex) }
        server.start()
        base = "http://127.0.0.1:${server.address.port}/massimo/"
    }

    /** requests are the requests the server had, in their order. */
    fun requests(): List<String> = synchronized(seen) { seen.toList() }

    /** onRequest is told each request as [requests] records it, before it is answered: a test's look at that moment. */
    @Volatile
    var onRequest: ((String) -> Unit)? = null

    /** answering is the status a request is answered with instead of its usual answer, by its line as [requests] records it, or null for the usual: a test's refusal or failure of one request. */
    @Volatile
    var answering: ((String) -> Int?)? = null

    /** users says the server has users: a settings write with no token is refused, 401 `token_wrong`. */
    @Volatile
    var users = false

    /** usersCame makes a write of `auth.keep_open` `true` a 409 `setting_keep_open_users`. */
    @Volatile
    var usersCame = false

    private val setting = java.util.concurrent.atomic.AtomicReference<Boolean?>(null)

    private val written = mutableListOf<String>()

    /** keepOpen is `auth.keep_open` as the last write left it, null where none was made. */
    val keepOpen: Boolean? get() = setting.get()

    /** settingsWritten lists the bodies of the `PUT /api/v1/settings` the server took, in their order, each with its Content-Type. */
    fun settingsWritten(): List<String> = synchronized(written) { written.toList() }

    /** end lists the key [id] as ended (`"ended": "idle"`), as a key past its idle limit is listed (D142-A). */
    fun end(id: Long) {
        synchronized(ended) { ended.add(id) }
    }

    /** dropLogout makes `POST /api/v1/logout` end without an answer, a connection that fails. */
    @Volatile
    var dropLogout = false

    override fun close() {
        server.stop(0)
        pool.shutdownNow()
    }

    private fun handle(ex: HttpExchange) {
        val bearer = ex.requestHeaders.getFirst("Authorization").orEmpty().removePrefix("Bearer ")
        val path = ex.requestURI.rawPath.removePrefix("/massimo")
        synchronized(seen) { seen.add("${ex.requestMethod} $path $bearer") }
        onRequest?.invoke("${ex.requestMethod} $path $bearer")
        val m = ex.requestMethod
        answering?.invoke("$m $path $bearer")?.let { code ->
            answer(ex, code, """{"error":"answered $code on request"}""")
            return
        }
        if (dropLogout && m == "POST" && path == "/api/v1/logout") {
            ex.close()
            return
        }
        val anna = setOf("session-anna", "session-anna-fp", "session-anna-expiring", "key-own", "key-secret")
        when {
            m == "PUT" && path == "/api/v1/settings" -> {
                val body = ex.requestBody.readBytes().decodeToString()
                synchronized(written) { written.add(ex.requestHeaders.getFirst("Content-Type").orEmpty() + " " + body) }
                val on = org.json.JSONObject(body).opt("auth.keep_open")
                when {
                    users && bearer.isEmpty() -> answer(ex, 401, """{"code":"token_wrong","error":"missing or wrong token"}""")
                    usersCame && on == true -> answer(ex, 409, """{"code":"setting_keep_open_users","error":"auth.keep_open: the server has users"}""")
                    else -> {
                        setting.set(on as? Boolean)
                        answer(ex, 200, """{"auth.keep_open":{"value":"$on"}}""")
                    }
                }
            }
            m == "GET" && path == "/api/v1/app-link" && bearer == "session-anna" ->
                answer(ex, 200, """{"link":"https://app.massimo.metaworx.ch/add#v=1","qr":"data:image/png;base64,AAAA","addresses":[]}""")
            m == "DELETE" && path == "/api/v1/me/token" && bearer == "key-secret" -> answer(ex, 404, "404 page not found")
            // a key held to addresses, or of a disabled user: its own revoke is refused (403), its revoke code is taken (D141-A)
            m == "DELETE" && path == "/api/v1/me/token" && bearer.startsWith("key-forbidden-") -> answer(ex, 403, """{"error":"address not allowed"}""")
            m == "POST" && path == "/api/v1/tokens/revoke" -> {
                ex.sendResponseHeaders(204, -1)
                ex.close()
            }
            m == "DELETE" && path == "/api/v1/me/token" && bearer.startsWith("key-self-") -> {
                val id = bearer.removePrefix("key-self-").toLongOrNull() ?: 0
                if (synchronized(gone) { gone.add(id) }) answer(ex, 200, """{"ok":true,"id":$id}""") else answer(ex, 401, """{"error":"missing or wrong token"}""")
            }
            m == "POST" && path == "/api/v1/login/key" && bearer == "key-bound" -> answer(ex, 200, """{"token":"session-anna-bound"}""")
            m == "GET" && path == "/api/v1/me" && bearer == "session-anna-broken" -> answer(ex, 500, """{"error":"database is locked"}""")
            m == "GET" && path == "/api/v1/me" && bearer in ME -> answer(ex, 200, ME.getValue(bearer))
            m == "POST" && path == "/api/v1/logout" && bearer in setOf("session-anna", "session-anna-fp", "session-anna-expiring", "session-bob") ->
                answer(ex, 200, """{"ok":true}""")
            m == "GET" && path == "/api/v1/users/anna/tokens" && bearer == "session-anna-quiet" -> answer(ex, 200, "")
            m == "GET" && path == "/api/v1/users/anna/tokens" && bearer in anna -> {
                // key 49 took a new secret, its facts as the server's list gives them (D143-A); a key told to end is listed ended
                val keys = (42L..49L).filter { synchronized(gone) { it !in gone } }.joinToString(",") {
                    val facts = if (it == 49L) ",\"secret_at\":\"2026-12-01T10:00:00Z\",\"secret_by\":\"anna\",\"secret_from\":\"192.0.2.7\"" else ""
                    val over = if (synchronized(ended) { it in ended }) ",\"ended\":\"idle\"" else ""
                    """{"id":$it,"kind":"api"$facts$over}"""
                }
                val more = if (synchronized(gone) { 52L in gone }) "" else ""","""+session(52)
                val timeless = if (synchronized(gone) { 53L in gone }) "" else """,{"id":53,"kind":"session"}"""
                val listed = listOf(session(7), session(8, ""","key_id":42"""), session(10), session(51)).joinToString(",") + timeless
                answer(ex, 200, """[$keys,$listed$more]""")
            }
            m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer == "session-bob" ->
                answer(ex, 403, """{"error":"capability \"users\" required"}""")
            m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer == "session-anna-expiring" ->
                answer(ex, 401, """{"error":"missing or wrong token"}""")
            m == "DELETE" && path.startsWith("/api/v1/users/anna/tokens/") && bearer in anna -> {
                val id = path.substringAfterLast('/').toLongOrNull() ?: 0
                when {
                    synchronized(gone) { id in gone } -> answer(ex, 404, """{"error":"user anna has no token $id"}""")
                    id in setOf(42L, 45L, 46L, 49L, 52L, 53L) -> {
                        if (synchronized(gone) { gone.add(id) }) answer(ex, 200, """{"ok":true,"id":$id}""")
                        else answer(ex, 404, """{"error":"user anna has no token $id"}""")
                    }
                    id == 44L -> answer(ex, 500, """{"error":"database is locked"}""")
                    id == 47L -> answer(ex, 403, """{"error":"not yours"}""")
                    id == 48L -> ex.close() // no answer at all
                    else -> answer(ex, 404, """{"error":"user anna has no token $id"}""")
                }
            }
            else -> answer(ex, 401, """{"error":"missing or wrong token"}""")
        }
    }

    private fun answer(ex: HttpExchange, code: Int, body: String) {
        val b = body.toByteArray()
        ex.responseHeaders.add("Content-Type", "application/json")
        ex.sendResponseHeaders(code, b.size.toLong())
        ex.responseBody.use { it.write(b) }
    }

    companion object {
        /** made is when the fake's token [id] was made, as the server writes it. */
        fun made(id: Long): String = "2026-11-20T10:00:%02dZ".format(id)

        // session is a session's row in the list, with more of its fields.
        private fun session(id: Long, more: String = ""): String = """{"id":$id,"kind":"session","created_at":"${made(id)}"$more}"""

        // me is what GET /api/v1/me answers for a token of a user.
        private fun me(user: String, id: Long, kind: String, more: String = ""): String =
            """{"mode":"users","user":{"name":"$user"},"token":{"id":$id,"kind":"$kind","created_at":"${made(id)}"$more}}"""

        // What GET /api/v1/me answers, by bearer.
        private val ME = mapOf(
            "session-anna" to me("anna", 7, "session"),
            "session-anna-fp" to me("anna", 8, "session", ""","key_id":42"""),
            "session-anna-expiring" to me("anna", 10, "session"),
            "session-anna-quiet" to me("anna", 11, "session"),
            "session-anna-bound" to me("anna", 54, "session", ""","key_id":56"""),
            "key-own" to me("anna", 45, "api"),
            "session-bob" to me("bob", 9, "session"),
        )
    }
}
