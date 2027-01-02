// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import java.security.cert.X509Certificate
import java.util.Date
import javax.net.ssl.HostnameVerifier
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext

/**
 * ServerApi makes the adapter's own requests (docs/app.md) at a server's
 * address [base], a URL ending in `/`, over a connection that trusts what
 * the server's [Pin] and the probe do: the login by fingerprint's, and the
 * check and the end of a session the app holds. For a server with a CA a
 * request goes only to an address that showed it is the server's: a
 * certificate that CA signed, or one the signed answer proved, asked first
 * where neither is so ([Asker]; AP ServerTrust, "The signed answer"); never
 * over plain HTTP ([Unproven], nothing sent). A server nothing is pinned of
 * takes its CA key here, before a request goes to one of its `https://`
 * addresses, where the address carries the key ([Asker.learn], D37-A): a key
 * that only narrows, so that an address then takes what the app holds where
 * the system trusts its certificate and the signed answer proves it.
 * The page never sees what they carry, but for the
 * two messages of a proof of the password, which it makes (D162-A). No key,
 * token or proof is ever written to a log. Once [stopped] (the list's Exit, AP
 * MobileApp D91-A), no request is made: each call throws [StoppedIO] before
 * it connects (D134-A). A request with a bearer to a server whose kept login
 * is bound carries the phone's signature ([Proofs], `X-Massimo-Key-Proof`;
 * AP MobileApp v1.7, Block 22); the `Date` of every answer teaches the
 * phone the server's clock, and a `401 clock_off` is corrected from it and
 * sent once more, a second one thrown as [ClockOff] (D161-C).
 *
 * The phone's own server ([Addresses.phoneServer], AP MobileApp v2.0, Block
 * 7) speaks TLS under its own CA, which the app pins as the add-on names it
 * ([PhonePin]), at a port any app of the phone may take while that server is
 * off: no request goes to its address unless the add-on says it runs there
 * ([phoneServes]), else [PhoneOff] is thrown and nothing sent, and [proves]
 * says no, so that no held session is handed to a page of it either.
 */
class ServerApi(
    private val userAgent: String,
    private val systemTrust: Prober.SystemTrust = AndroidTrust(),
    private val stopped: () -> Boolean = { false },
    private val proofs: Proofs = Proofs.NONE,
    private val keyOver: (url: String) -> Boolean = Origins::keyAllowed,
    private val proven: Proven = Proven(),
    learnt: Learnt = Learnt.NONE,
    private val now: () -> Date = { Date() },
    private val dialer: Dialer = Dialer(),
    private val phoneServes: () -> Boolean = { false },
    private val phoneAt: (url: String) -> Boolean = Addresses::phoneServer,
) {
    private val asker = Asker(userAgent, systemTrust, proven, learnt, TIMEOUT_MS, now, dialer = dialer)

    /**
     * KeyOverPlain is the refusal to make a key at, or send the kept key to, a
     * plain `http://` address ([Origins.keyAllowed], AP ServerTrust, D26-A,
     * D27-A): nothing is sent.
     * The Bridge refuses first, with its words; this is the last guard of
     * every way to the key.
     */
    class KeyOverPlain : IOException("no key is made or sent over plain HTTP")

    /** keyAllowed says whether the kept key may be sent to [url] ([Origins.keyAllowed]). */
    fun keyAllowed(url: String): Boolean = keyOver(url)

    /**
     * StoppedIO is the refusal to send after the list's Exit (D134-A): a
     * plain broken connection to its callers, never [Refused] or [Failed],
     * which forget a session or drop a code. Nothing is forgotten on it, and
     * what a caller noted stays noted for the next start.
     */
    class StoppedIO : IOException("stopped: the app has exited")

    /**
     * PhoneOff is the refusal to send to the phone's own server's address
     * while the add-on does not say that it runs: a plain broken connection
     * to its callers, as [StoppedIO] is, so that nothing is forgotten on it
     * and what a caller noted stays noted for when the server runs.
     */
    class PhoneOff : IOException("the server on this phone is not running")

    // offPhone says that [base] is the phone's own server's address while it does not run: asked at each use, since it may
    // stop at any time.
    private fun offPhone(base: String) = phoneAt(base) && !phoneServes()

    /**
     * Refused is an answer 401: the server takes the bearer no more, or,
     * for a proof's end, the password was wrong, or, for the code of a
     * second factor, the code; [code] is the refusal's code where the server
     * gives one (`login_wrong`, `2fa_wrong`), else "", and [params] its
     * params where it gives them (a wrong code's `tries` left, AP AppPages
     * v1.1, Block 5), else null.
     */
    class Refused(message: String, val code: String = "", val params: JSONObject? = null) : IOException(message)

    /**
     * Failed is any other answer than the one asked for, with the server's
     * message, and the refusal's [code] and [params] where the server gives
     * them, else "" and null: `403` `password_needed` with the user asked
     * and its way (AP KeyLife v1.3, D30-A), which Store login answers with
     * the password's proof (AP MobileApp, D162-A).
     */
    class Failed(val status: Int, message: String, val code: String = "", val params: JSONObject? = null) : IOException(message)

    /**
     * ProofStarted is the server's answer to the start of a proof of the
     * password ([proofStart]): the sign-in's [login], the server's [ke2] and
     * its key stretching [ksf] for the page's OPAQUE client, and whether the
     * server still takes the password sign-in ([v1]).
     */
    data class ProofStarted(val login: String, val ke2: String, val ksf: String, val v1: Boolean)

    /**
     * Proved is what the end of a proof of the password, or a code of its
     * second factor, answers (AP AppPages v1.1, Block 5): the [Proof] itself,
     * or a [Step] still pending, which a user with a second factor gets in
     * place of it (`second`, `pending`, `expires_at`, `recovery_left`, and `skew`; the
     * server's `login/finish` and `login/second` answer it), for the page to
     * ask the code of.
     */
    sealed class Proved {
        /** Proof is a proof of the password, good once for its user; never in a log. */
        data class Proof(val proof: String) : Proved() {
            override fun toString(): String = "Proof" // never the proof
        }

        /** Step is the pending step as the server answered it, its four fields and `skew` alone. */
        data class Step(val step: JSONObject) : Proved() {
            override fun toString(): String = "Step(${step.optString("second")})"
        }
    }

    /**
     * OneTimeCode is what the server answers the code of a user without a
     * password (`POST /api/v1/me/second-factor`, with `proof`): the [proof]
     * of the change asked and the next one-time code, [setupCode], with the
     * time it ends at, [setupCodeExpiresAt] as the server writes it, "" for
     * none; never in a log.
     */
    data class OneTimeCode(val proof: String, val setupCode: String, val setupCodeExpiresAt: String) {
        override fun toString(): String = "OneTimeCode" // never a code
    }

    /** Key is an API key just made: shown once, and its row. */
    data class Key(val token: String, val id: Long) {
        override fun toString(): String = "Key(id=$id)" // never the key
    }

    /**
     * Me is whose a session is: the user's name, the key the session was
     * made from (`token.key_id`, `POST /api/v1/login/key`), 0 for none, the
     * session's own row (`token.id`), its kind (`token.kind`, `session`
     * or `api` for a key the page holds) and when it was made
     * (`token.created_at`, as the server writes it), and whether the user has a second factor (`user.second_factor`), and what the session may do
     * (`capabilities`, an array of names, read only: the ⋯'s server pages, AP AppPages v1.4, Block 20, D32-A).
     */
    data class Me(
        val user: String,
        val keyId: Long,
        val tokenId: Long = 0,
        val kind: String = "",
        val createdAt: String = "",
        val secondFactor: Boolean = false,
        val capabilities: List<String> = emptyList(),
    )

    /**
     * Token is a row of a user's sessions and keys: its id, its kind, `session` or `api`, and when it was made, as the server writes it;
     * [ended] says why a key has ended (`idle`, `expired`), "" while it lives; [secretAt], [secretBy] and [secretFrom] are, for a key
     * that took a new secret, when, who gave it and from which address (AP MobileApp, D143-A), "" where the server does not say.
     */
    data class Token(
        val id: Long,
        val kind: String,
        val createdAt: String = "",
        val ended: String = "",
        val secretAt: String = "",
        val secretBy: String = "",
        val secretFrom: String = "",
    )

    /** Taken is how a server answered a revoke code (`POST /api/v1/tokens/revoke`, D112-A). */
    enum class Taken {
        /** 204: taken, whether it matched a live token or not; the code goes. */
        TAKEN,

        /** 400: the server calls the code malformed; it goes, logged. */
        MALFORMED,

        /** A broken connection, 429 or 5xx: the code waits for the next contact. */
        LATER,

        /** Any other answer, 404 first: a server that takes no codes; the code goes, the entry as before codes. */
        NONE,
    }

    /**
     * appLink is the link that adds the server to an app, with its QR code's
     * address (`GET /api/v1/app-link`, AP ServerTrust, Block 10), asked with
     * [session]: the fields `link` and `qr`, "" where the server has none, and
     * `addresses`, the `https://` addresses the link names, and `lan` and
     * `proxy_lan`, those the box and the reverse proxy are reached at in the
     * home network, each an array of strings (see [stringsAt]), or `unsupported` alone for a server before the
     * link, which has no such route (404).
     */
    fun appLink(base: String, pin: Pin, session: String): JSONObject {
        val o = try {
            request("GET", base, "api/v1/app-link", pin, session, null, HttpURLConnection.HTTP_OK)
        } catch (e: Failed) {
            if (e.status != HttpURLConnection.HTTP_NOT_FOUND) throw e
            return JSONObject().put("unsupported", true)
        }
        return JSONObject().put("link", ServerStore.str(o, "link")).put("qr", ServerStore.str(o, "qr")).put("addresses", JSONArray(stringsAt(o, "addresses")))
            .put("lan", JSONArray(stringsAt(o, "lan"))).put("proxy_lan", JSONArray(stringsAt(o, "proxy_lan")))
    }

    /** HomeAddresses are the addresses in the home network a server tells of: the [box]'s own and the reverse [proxy]'s. */
    data class HomeAddresses(val box: List<String>, val proxy: List<String>)

    /**
     * home is the addresses in the home network that the server tells a signed-in user (`GET /api/v1/app-link`'s `lan`
     * and `proxy_lan`; AP ServerTrust, D45-A, D53-A), null from a server that tells none, one before this.
     */
    fun home(base: String, pin: Pin, session: String): HomeAddresses? {
        val o = try {
            request("GET", base, "api/v1/app-link", pin, session, null, HttpURLConnection.HTTP_OK)
        } catch (e: Failed) {
            if (e.status != HttpURLConnection.HTTP_NOT_FOUND) throw e
            return null
        }
        fun list(name: String) = o.optJSONArray(name)?.let { a -> (0 until a.length()).mapNotNull { a.opt(it) as? String } }
        val box = list("lan") ?: return null
        return HomeAddresses(box, list("proxy_lan").orEmpty())
    }

    /** me is the name of the user whose [session] it is (`GET /api/v1/me`). */
    fun me(base: String, pin: Pin, session: String): String = whoami(base, pin, session).user

    /** whoami is whose [session] is (`GET /api/v1/me`): the user, and the key it was made from. */
    fun whoami(base: String, pin: Pin, session: String): Me {
        val o = request("GET", base, "api/v1/me", pin, session, null, HttpURLConnection.HTTP_OK)
        val user = o.optJSONObject("user")?.let { ServerStore.str(it, "name") } ?: ""
        if (user.isEmpty()) throw Failed(HttpURLConnection.HTTP_OK, "no user signed in")
        val token = o.optJSONObject("token")
        return Me(
            user,
            token?.optLong("key_id") ?: 0,
            token?.optLong("id") ?: 0,
            token?.let { ServerStore.str(it, "kind") } ?: "",
            token?.let { ServerStore.str(it, "created_at") } ?: "",
            o.optJSONObject("user")?.optBoolean("second_factor") ?: false,
            o.optJSONArray("capabilities")?.let { a -> (0 until a.length()).mapNotNull { i -> a.optString(i).takeIf { it.isNotEmpty() } } } ?: emptyList(),
        )
    }

    /** tokens are the sessions and keys of [user]'s (`GET /api/v1/users/{name}/tokens`), asked with [bearer], the user's. */
    fun tokens(base: String, pin: Pin, bearer: String, user: String): List<Token> {
        val text = send("GET", base, "api/v1/users/${segment(user)}/tokens", pin, bearer, { null }, HttpURLConnection.HTTP_OK)
        // an empty answer is no list: a list without tokens is "[]"
        if (text.isBlank()) throw Failed(HttpURLConnection.HTTP_OK, "no list of tokens in the answer")
        val a = try {
            JSONArray(text)
        } catch (e: JSONException) {
            throw Failed(HttpURLConnection.HTTP_OK, "no list of tokens in the answer")
        }
        return (0 until a.length()).mapNotNull { i ->
            a.optJSONObject(i)?.let {
                Token(
                    it.optLong("id"), ServerStore.str(it, "kind"), ServerStore.str(it, "created_at"), ServerStore.str(it, "ended"),
                    ServerStore.str(it, "secret_at"), ServerStore.str(it, "secret_by"), ServerStore.str(it, "secret_from"),
                )
            }
        }
    }

    /**
     * createKey makes an API key of [user]'s, labelled [label], with the user's [session]. With [bindKey], the
     * phone's public key as an SPKI in base64url, and [bindAlias], the alias of its pair, the key is bound to the
     * phone (`bind_key`) with a proof of purpose `make` in the body (`bind_proof`), made anew where a `401 clock_off`
     * has the request sent once more. [proof], where not empty, is a proof of the user's password ([proofFinish]),
     * sent as [PROOF_HEADER] (AP KeyLife v1.3, D28-A; AP MobileApp, D162-A), beside `X-Massimo-Key-Proof` where the
     * session is bound: a server that asks for the password refuses the key without it, [Failed] `403`
     * `password_needed`, where none was entered on the session in the last 5 minutes. The server judges `bind_proof`
     * before it takes the password's proof (AP KeyLife, D32-A), so a `clock_off` spends none, and the request sent
     * once more carries the same.
     * [KeyOverPlain] at a plain address, nothing sent: the key would arrive in the clear.
     */
    fun createKey(base: String, pin: Pin, session: String, user: String, label: String, bindKey: String = "", bindAlias: String = "", proof: String = ""): Key {
        if (!keyOver(base)) throw KeyOverPlain()
        val text = send(
            "POST", base, "api/v1/users/${segment(user)}/tokens", pin, session,
            {
                JSONObject().put("label", label).apply {
                    if (bindKey.isNotEmpty()) put("bind_key", bindKey).put("bind_proof", proofs.make(bindAlias, base))
                }
            },
            HttpURLConnection.HTTP_CREATED, signed = bindKey.isNotEmpty(),
            headers = if (proof.isEmpty()) emptyMap() else mapOf(PROOF_HEADER to proof),
        )
        val o = try {
            JSONObject(text.ifBlank { "{}" })
        } catch (e: JSONException) {
            JSONObject()
        }
        val token = ServerStore.str(o, "token")
        if (token.isEmpty()) throw Failed(HttpURLConnection.HTTP_CREATED, "no key in the answer")
        return Key(token, o.optLong("id"))
    }

    /** canBind says whether the server at [base] can bind a key to a phone: `key_proof` among the features of `GET /healthz` (D155-C). */
    fun canBind(base: String, pin: Pin): Boolean {
        val o = request("GET", base, "healthz", pin, null, null, HttpURLConnection.HTTP_OK)
        return o.optJSONObject("features")?.has("key_proof") == true
    }

    /**
     * firstLoginStart starts a sign-in (`POST /api/v1/login/start`) at an
     * address the app trusts nothing of yet: the name and [ke1] go out only
     * where [accept] passed the handshake's chain ([Asker.first]), which is
     * answered beside the server's answer. [Failed] carries the status alone.
     */
    fun firstLoginStart(base: String, user: String, ke1: String, accept: (Array<X509Certificate>) -> Unit): Pair<JSONObject, Array<X509Certificate>> {
        if (stopped()) throw StoppedIO()
        val (code, text, chain) = asker.first(base, "api/v1/login/start", JSONObject().put("user", user).put("ke1", ke1), accept)
        if (code != HttpURLConnection.HTTP_OK) throw Failed(code, "status $code")
        return JSONObject(text) to chain
    }

    /** loginStart is [firstLoginStart] at an address of the server of [pin], over that pin. */
    fun loginStart(base: String, pin: Pin, user: String, ke1: String): JSONObject =
        request("POST", base, "api/v1/login/start", pin, null, JSONObject().put("user", user).put("ke1", ke1), HttpURLConnection.HTTP_OK)

    /**
     * loginFinish ends a sign-in with [ke3] (`POST /api/v1/login/finish`) over
     * [pin]: [Proved.Proof] holds the session's token here, [Proved.Step] the
     * pending second step.
     */
    fun loginFinish(base: String, pin: Pin, login: String, ke3: String): Proved =
        proved(base, request("POST", base, "api/v1/login/finish", pin, null, JSONObject().put("login", login).put("ke3", ke3), HttpURLConnection.HTTP_OK), "token")

    /** loginSecond is [proofSecond] for a sign-in's pending step: the session's token, or a further step. */
    fun loginSecond(base: String, pin: Pin, pending: String, code: String): Proved =
        proved(base, request("POST", base, "api/v1/login/second", pin, null, JSONObject().put("pending", pending).put("code", code), HttpURLConnection.HTTP_OK), "token")

    /** node is the `node_id` of `GET /healthz` at [base], over [pin]. */
    fun node(base: String, pin: Pin): String = ServerStore.str(request("GET", base, "healthz", pin, null, null, HttpURLConnection.HTTP_OK), "node_id")

    /**
     * proofStart starts a proof of [user]'s password by OPAQUE
     * (`POST /api/v1/login/start` with the purpose `proof`, without
     * `Authorization`) with [ke1], the connect page's: the page runs the
     * OPAQUE client, so the password stays in the page, and the adapter
     * carries its two messages alone (AP MobileApp, D162-A).
     */
    fun proofStart(base: String, pin: Pin, user: String, ke1: String): ProofStarted {
        val body = JSONObject().put("user", user).put("ke1", ke1).put("purpose", PURPOSE_PROOF)
        val o = request("POST", base, "api/v1/login/start", pin, null, body, HttpURLConnection.HTTP_OK)
        val login = ServerStore.str(o, "login")
        val ke2 = ServerStore.str(o, "ke2")
        if (login.isEmpty() || ke2.isEmpty()) throw Failed(HttpURLConnection.HTTP_OK, "no sign-in in the answer")
        return ProofStarted(login, ke2, ServerStore.str(o, "ksf"), o.optBoolean("v1"))
    }

    /**
     * proofFinish ends the proof [proofStart] began (`POST
     * /api/v1/login/finish`, without `Authorization`) with [ke3], the
     * page's, and answers the proof, good once for its user, or, for a user
     * with a second factor, the pending step in its place, which [proofSecond]
     * answers with its code (AP AppPages v1.1, Block 5); [Refused]
     * `login_wrong` for a wrong password.
     */
    fun proofFinish(base: String, pin: Pin, login: String, ke3: String): Proved =
        proved(base, request("POST", base, "api/v1/login/finish", pin, null, JSONObject().put("login", login).put("ke3", ke3), HttpURLConnection.HTTP_OK))

    /**
     * proofSecond answers the pending step [pending] of a proof with [code],
     * the code of the user's second factor or a recovery code (`POST
     * /api/v1/login/second`, without `Authorization`, at the address the
     * probe found, over the probe's trust):
     * the proof, or a further step. A wrong code is [Refused] `2fa_wrong`
     * with its `tries` left in [Refused.params], a step too old `2fa_not_started`.
     */
    fun proofSecond(base: String, pin: Pin, pending: String, code: String): Proved =
        proved(base, request("POST", base, "api/v1/login/second", pin, null, JSONObject().put("pending", pending).put("code", code), HttpURLConnection.HTTP_OK))

    /**
     * oneTimeCode gives the one-time code [code] of a user who has no
     * password, with the code of the user's second factor, [factorCode],
     * where the user has one, for the proof of the change the server asked
     * the password for (`POST /api/v1/me/second-factor`, with `proof`, AP
     * AppPages v1.1, Block 5, D15-B): the bearer is the [session] the app
     * holds, which this marks as unlocked. The answer holds the next code.
     */
    fun oneTimeCode(base: String, pin: Pin, session: String, code: String, factorCode: String): OneTimeCode {
        val body = JSONObject().put("code", code).put("proof", true).apply { if (factorCode.isNotEmpty()) put("factor_code", factorCode) }
        val o = request("POST", base, "api/v1/me/second-factor", pin, session, body, HttpURLConnection.HTTP_OK)
        // at the server's limit of proofs it answers the next code without a proof: the code is spent and shown once, so it is
        // handed on with an empty [OneTimeCode.proof], which the page takes for no proof
        val proof = ServerStore.str(o, "proof")
        val next = ServerStore.str(o, "setup_code")
        if (proof.isEmpty() && next.isEmpty()) throw Failed(HttpURLConnection.HTTP_OK, "no proof in the answer")
        return OneTimeCode(proof, next, ServerStore.str(o, "setup_code_expires_at"))
    }

    // [Proofs.offsetMs] is Date - (clock + skewMs), so a test phone's simulated wrong clock still shows the note; the bridge's `off` adds skewMs back only because its page counts by the real Date.now().
    // proved is an answer of the proof's end: the pending step it holds, else the proof. The step carries `skew`, the server's
    // clock less the phone's at [base] in ms as the answers' Date noted it (AP AppPages, Block 13 (D25-A)): the step's note of a
    // clock that differs, as the server's page shows it. [field] is what the end gives, a sign-in's `token`.
    private fun proved(base: String, o: JSONObject, field: String = "proof"): Proved {
        val second = ServerStore.str(o, "second")
        val pending = ServerStore.str(o, "pending")
        if (second.isNotEmpty() && pending.isNotEmpty()) {
            val step = JSONObject().put("second", second).put("pending", pending)
            step.put("expires_at", ServerStore.str(o, "expires_at")).put("recovery_left", o.optInt("recovery_left"))
            step.put("skew", proofs.offsetMs(base))
            return Proved.Step(step)
        }
        val proof = ServerStore.str(o, field)
        if (proof.isEmpty()) throw Failed(HttpURLConnection.HTTP_OK, "no $field in the answer")
        return Proved.Proof(proof)
    }

    /**
     * loginKey makes a session from [key] (`POST /api/v1/login/key`); [Refused] where the server takes the key no more;
     * [KeyOverPlain] at a plain address, nothing sent.
     */
    fun loginKey(base: String, pin: Pin, key: String): String {
        if (!keyOver(base)) throw KeyOverPlain()
        val o = request("POST", base, "api/v1/login/key", pin, key, JSONObject(), HttpURLConnection.HTTP_OK)
        val token = ServerStore.str(o, "token")
        if (token.isEmpty()) throw Failed(HttpURLConnection.HTTP_OK, "no session in the answer")
        return token
    }

    /** logout ends [session] (`POST /api/v1/logout`); [Refused] where the server had ended it already. */
    fun logout(base: String, pin: Pin, session: String) {
        request("POST", base, "api/v1/logout", pin, session, JSONObject(), HttpURLConnection.HTTP_OK)
    }

    /** revoke revokes the key [id] of [user]'s, with [bearer], the key itself or a session of the user's. */
    fun revoke(base: String, pin: Pin, bearer: String, user: String, id: Long) {
        request("DELETE", base, "api/v1/users/${segment(user)}/tokens/$id", pin, bearer, null, HttpURLConnection.HTTP_OK)
    }

    /**
     * revokeCode posts the revoke code [code] of a token the app forgot
     * (`POST /api/v1/tokens/revoke`, D112-A), without `Authorization`: a code
     * lets nothing in, so plain HTTP outside the private ranges carries it
     * too. 204 is [Taken.TAKEN], 400 [Taken.MALFORMED], a broken connection,
     * 429 and 5xx [Taken.LATER], and any other answer, a server older than
     * the route (404), 401, 403, 405, 409, a redirect or a proxy's page of
     * 200, [Taken.NONE].
     */
    fun revokeCode(base: String, pin: Pin, code: String): Taken = try {
        send("POST", base, "api/v1/tokens/revoke", pin, null, { JSONObject().put("code", code) }, HttpURLConnection.HTTP_NO_CONTENT)
        Taken.TAKEN
    } catch (e: Refused) {
        Taken.NONE
    } catch (e: Failed) {
        when {
            e.status == HttpURLConnection.HTTP_BAD_REQUEST -> Taken.MALFORMED
            e.status == HTTP_TOO_MANY || e.status >= HttpURLConnection.HTTP_INTERNAL_ERROR -> Taken.LATER
            else -> Taken.NONE
        }
    } catch (e: IOException) {
        Taken.LATER
    }

    /**
     * revokeSelf revokes [key], a key of [user]'s whose id is [id], with the
     * key itself as the bearer: `DELETE /api/v1/me/token` (AP MobileApp,
     * D80-B), which needs neither the name nor the id, and at a server older
     * than that route, which answers 404 or 405, [revoke] by the user's name
     * and the key's id. [Refused] where the server takes the key no more;
     * [KeyOverPlain] at a plain address, nothing sent.
     */
    fun revokeSelf(base: String, pin: Pin, key: String, user: String, id: Long) {
        if (!keyOver(base)) throw KeyOverPlain()
        try {
            request("DELETE", base, "api/v1/me/token", pin, key, null, HttpURLConnection.HTTP_OK)
        } catch (e: Failed) {
            if (e.status != HttpURLConnection.HTTP_NOT_FOUND && e.status != HttpURLConnection.HTTP_BAD_METHOD) throw e
            revoke(base, pin, key, user, id)
        }
    }

    private fun request(method: String, base: String, path: String, pin: Pin, bearer: String?, body: JSONObject?, want: Int): JSONObject {
        val text = send(method, base, path, pin, bearer, { body }, want)
        return try {
            if (text.isBlank()) JSONObject() else JSONObject(text)
        } catch (e: JSONException) {
            JSONObject()
        }
    }

    // send makes a request and returns the answer's text where its status
    // is [want]; [Refused] for a 401, [Failed] with the server's words for
    // any other, each with the refusal's code, and [Failed] with its params.
    // A null [bearer] sends no Authorization; [headers] go as they are,
    // with each attempt. [body] is made anew for each attempt. With a
    // bearer to a server whose kept login is bound the header
    // X-Massimo-Key-Proof goes along; every answer's Date is noted
    // ([Proofs.note]); a 401 clock_off of a request that carried a proof,
    // in its header or [signed] in its body, is sent once more with the
    // clock corrected from that answer's Date, and a second is thrown as
    // [ClockOff] (D161-C).
    // Once [stopped] it throws [StoppedIO] before anything connects (D134-A), and [PhoneOff] at the address of the
    // phone's own server while that does not run.
    private fun send(
        method: String,
        base: String,
        path: String,
        pin: Pin,
        bearer: String?,
        body: () -> JSONObject?,
        want: Int,
        signed: Boolean = false,
        headers: Map<String, String> = emptyMap(),
    ): String {
        var again = true
        while (true) {
            if (stopped()) throw StoppedIO()
            if (offPhone(base)) throw PhoneOff()
            val a = exchange(method, base, path, pin, bearer, body(), signed, headers)
            if (a.code == want) return a.text
            val o = try {
                if (a.text.isBlank()) JSONObject() else JSONObject(a.text)
            } catch (e: JSONException) {
                JSONObject()
            }
            val refusal = ServerStore.str(o, "code")
            if (a.code == HttpURLConnection.HTTP_UNAUTHORIZED && a.proved && refusal == "clock_off") {
                if (again) {
                    again = false
                    continue
                }
                throw ClockOff(o.optJSONObject("params")?.optLong("offset") ?: 0L)
            }
            val said = ServerStore.str(o, "error").ifEmpty { "status ${a.code}" }
            if (a.code == HttpURLConnection.HTTP_UNAUTHORIZED) throw Refused(said, refusal, o.optJSONObject("params"))
            throw Failed(a.code, said, refusal, o.optJSONObject("params"))
        }
    }

    // Answer is an answer as it came: its status, its text and whether the request carried a proof.
    private class Answer(val code: Int, val text: String, val proved: Boolean)

    /**
     * proves reports whether [base] is an address of the server of [pin],
     * before something the app holds is handed to a page there: every
     * address of a server without a CA; else one whose certificate the CA
     * signed or a signed answer proved, asked with a `GET /healthz` that
     * carries nothing where the run has not seen it yet, and with [again]
     * each time, so that a certificate that changed since is proven anew.
     * [failed] is told where it was the proof that failed, [unreached] where
     * the address was not reached or did not answer `/healthz`, or is the
     * phone's own server's while that does not run ([PhoneOff]).
     */
    fun proves(base: String, pin: Pin, again: Boolean = false, unreached: (IOException) -> Unit = {}, failed: (Unproven) -> Unit = {}): Boolean {
        if (offPhone(base)) {
            unreached(PhoneOff())
            return false
        }
        val known = learned(base, pin)
        if (known.signer.isEmpty()) return true
        if (Origins.plain(base)) return false
        val origin = Origins.of(base) ?: return false
        if (!again && proven.pass(known, origin) != null) return true
        return try {
            request("GET", base, "healthz", known, null, null, HttpURLConnection.HTTP_OK)
            true
        } catch (e: IOException) {
            if (e is Unproven) failed(e) else unreached(e)
            false
        }
    }

    /**
     * linkKey is the CA key the signed answer at [base] carries for the server
     * of [node] ([Asker.key]); nothing is kept. It throws [Unproven] where the
     * address does not prove it, and an [IOException] where it is not reached.
     */
    fun linkKey(base: String, node: String): String {
        if (stopped()) throw StoppedIO() // D134-A: after the list's Exit nothing connects
        return asker.key(base, node)
    }

    // learned is [pin] with the CA key of a server nothing is pinned of,
    // where [base] gives it: asked before anything held goes there, and kept
    // as a key that only narrows what is accepted (D37-A).
    private fun learned(base: String, pin: Pin): Pin {
        if (stopped()) return pin // D134-A: after the list's Exit nothing connects
        val ca = asker.learn(base, pin)
        return if (ca.isEmpty()) pin else pin.copy(learned = ca)
    }

    // exchange makes one request. A server with a CA takes it only at an
    // address that shows it is the server's: the handshake refuses any other
    // certificate, so that nothing is sent, the signed answer is asked, and
    // the request made once more for the certificate it proved.
    private fun exchange(
        method: String,
        base: String,
        path: String,
        given: Pin,
        bearer: String?,
        body: JSONObject?,
        signed: Boolean,
        headers: Map<String, String>,
    ): Answer {
        val pin = learned(base, given)
        if (pin.signer.isNotEmpty() && Origins.plain(base)) throw Unproven("plain")
        var asked = false
        while (true) {
            var tm: PinningTrustManager? = null
            try {
                return once(method, base, path, pin, bearer, body, signed, headers) { tm = it }
            } catch (e: IOException) {
                if (pin.signer.isEmpty() || tm?.refused != true) throw e
                // refused still, for a certificate the answer did not name: the proof failed, not the network
                if (asked) throw Unproven("another certificate")
                asked = true
                asker.answer(base, pin)
            }
        }
    }

    private fun once(
        method: String,
        base: String,
        path: String,
        pin: Pin,
        bearer: String?,
        body: JSONObject?,
        signed: Boolean,
        headers: Map<String, String>,
        made: (PinningTrustManager) -> Unit,
    ): Answer {
        val target = Prober.healthz(base)?.removeSuffix("healthz")?.plus(path) ?: throw IOException("not the address of a server")
        val proof = if (bearer != null) proofs.header(pin.id, base) else null
        val dialled = dialer.open(URL(target))
        val conn = dialled.connection as HttpURLConnection
        conn.connectTimeout = TIMEOUT_MS
        conn.readTimeout = TIMEOUT_MS
        conn.instanceFollowRedirects = false
        conn.useCaches = false
        conn.requestMethod = method
        conn.setRequestProperty("User-Agent", userAgent)
        conn.setRequestProperty("Accept", "application/json")
        if (bearer != null) conn.setRequestProperty("Authorization", "Bearer $bearer")
        if (proof != null) conn.setRequestProperty(KeyProof.HEADER, proof)
        for ((name, value) in headers) conn.setRequestProperty(name, value)
        val origin = Origins.of(base)
        val trust = (conn as? HttpsURLConnection)?.let { https ->
            val tm = PinningTrustManager(
                systemTrust,
                https.url.host.removePrefix("[").removeSuffix("]"),
                Fingerprint.canonical(pin.fp),
                ca = pin.ca,
                also = origin?.let(pin.followed::get).orEmpty(),
                pass = origin?.let { proven.pass(pin, it) },
                now = now,
                learned = pin.ca.isEmpty() && pin.learned.isNotEmpty(),
                publicOnly = dialled.publicOnly,
            )
            https.sslSocketFactory = SSLContext.getInstance("TLS").apply { init(null, arrayOf(tm), null) }.socketFactory
            https.hostnameVerifier = HostnameVerifier { name, session -> tm.verifyHost(name, session) }
            made(tm)
            tm
        }
        try {
            if (body != null) {
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
            }
            val code = conn.responseCode
            // the certificate under the CA proved the address: a page there may be handed what the app holds
            if (pin.ca.isNotEmpty() && origin != null && trust?.by == PinningTrustManager.By.CA) {
                trust.seen()?.let { proven.passed(pin, origin, Proven.Pass(it.fingerprint)) }
            }
            // the server's clock, which [KeyProof.note] keeps from an https answer alone
            conn.getHeaderFieldDate("Date", -1L).takeIf { it >= 0 }?.let { proofs.note(base, it) }
            val text = (if (code < 400) conn.inputStream else conn.errorStream)?.use { readAtMost(it) } ?: ""
            return Answer(code, text, proof != null || signed)
        } finally {
            conn.disconnect()
        }
    }

    companion object {
        private const val TIMEOUT_MS = 10_000
        private const val MAX_BODY = 64 * 1024
        private const val HTTP_TOO_MANY = 429
        private const val PURPOSE_PROOF = "proof"

        /** PROOF_HEADER carries a proof of the password with a request the server asks it of (asks.go's ProofHeader; AP KeyLife v1.3, D28-A). */
        const val PROOF_HEADER = "X-Massimo-Password-Proof"

        /** PASSWORD_NEEDED is the code of the server's refusal that asks for the password first (`403`, AP KeyLife v1.3, D30-A). */
        const val PASSWORD_NEEDED = "password_needed"

        /** MAX_ADDRESSES is how many of the link's addresses are read (the server tells six at most). */
        private const val MAX_ADDRESSES = 12

        /** stringsAt is the strings among the array [name] of an answer of `GET /api/v1/app-link`, twelve at most; none where it has none. */
        fun stringsAt(o: JSONObject, name: String): List<String> =
            o.optJSONArray(name)?.let { a -> (0 until a.length()).mapNotNull { a.opt(it) as? String }.take(MAX_ADDRESSES) }.orEmpty()

        /** addressesOf is the strings among the `addresses` of that answer. */
        fun addressesOf(o: JSONObject): List<String> = stringsAt(o, "addresses")

        /** segment is [s] as one segment of a URL's path. */
        fun segment(s: String): String = URLEncoder.encode(s, "UTF-8").replace("+", "%20")

        private fun readAtMost(input: InputStream): String {
            val buf = ByteArray(MAX_BODY)
            var n = 0
            while (n < MAX_BODY) {
                val r = input.read(buf, n, MAX_BODY - n)
                if (r < 0) break
                n += r
            }
            return String(buf, 0, n, Charsets.UTF_8)
        }
    }
}
