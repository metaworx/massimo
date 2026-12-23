// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException

/**
 * BindGone is the signing key of a bound login the phone no longer gives (the
 * screen lock turned off, the key taken back; AP MobileApp, D153-C): no
 * request of that login can be signed, and the login is to be turned off,
 * its key ended by its revoke code.
 */
class BindGone : IOException("the phone no longer gives the login's signing key")

/**
 * ClockOff is a `401 clock_off` that remained after the one retry of
 * [ServerApi] (AP MobileApp, D161-C): the phone's estimate of the server's
 * time is [offset] seconds off by the server's own count, the `t` it sent
 * less the server's time, with its sign. It is no [ServerApi.Refused]: the
 * session is not at fault and nothing is forgotten on it.
 */
class ClockOff(val offset: Long) : IOException("clock_off: $offset") {
    /** ahead is true where the phone's estimate is ahead of the server's clock: the offset is positive. */
    val ahead: Boolean get() = offset > 0
}

/**
 * Proofs gives [ServerApi] the phone's signature for a request to the server
 * at [base], and takes the `Date` of every answer to learn that server's
 * clock (D161-C), of which an `https://` one's alone is kept ([KeyProof.note]).
 */
interface Proofs {
    /** header is the value of `X-Massimo-Key-Proof` for a request now, or null where the login kept for that server is not bound; [BindGone] where it is and its key is not given. */
    fun header(server: String, base: String): String?

    /** make is the proof of purpose `make` for the key of [alias] (`bind_proof` of the request that makes a bound key), computed anew at each call. */
    fun make(alias: String, base: String): String

    /** note takes the `Date` of an answer of the server at [base], in ms. */
    fun note(base: String, dateMs: Long)

    /** offsetMs is the server's clock less the phone's at [base] in ms, as the last answers' `Date` said; 0 where none is known. */
    fun offsetMs(base: String): Long = 0L

    companion object {
        /** NONE signs nothing and learns nothing: the tests' of what is not bound. */
        val NONE = object : Proofs {
            override fun header(server: String, base: String): String? = null

            override fun make(alias: String, base: String): String = throw UnsupportedOperationException()

            override fun note(base: String, dateMs: Long) = Unit
        }
    }
}

/**
 * LoginProofs is [Proofs] over the app's servers and their kept logins: a
 * request to an address of a server whose kept login is bound ([KeptLogin.bound])
 * carries the phone's signature for that login's key, whatever the bearer
 * (the key itself, the sessions made from it; a session of another way, which
 * the server reads without regard to it, takes the header as it takes none).
 */
class LoginProofs(private val servers: ServerStore, private val logins: LoginStore, val proof: KeyProof, private val keys: BindSource) : Proofs {
    override fun header(server: String, base: String): String? {
        val bound = boundOf(server, base) ?: return null
        if (!keys.has(bound.alias)) throw BindGone()
        return try {
            proof.header(bound.alias, base, bound.keyId)
        } catch (e: KeyInvalidated) {
            throw BindGone()
        }
    }

    override fun make(alias: String, base: String): String = proof.make(alias, base)

    override fun note(base: String, dateMs: Long) = proof.note(base, dateMs)

    override fun offsetMs(base: String): Long = proof.offsetMs(base)

    /** Bound is the signing key of a bound login: the server's id, its alias and the key's id at the server. */
    data class Bound(val serverId: String, val alias: String, val keyId: Long)

    /**
     * boundOf is the signing key of the bound login kept for the server
     * [server], whose request to its address [base] it is, null where there
     * is none. Where no server is named, the one server that has the address,
     * none where two have it: one server's proof never goes with another's
     * request.
     */
    fun boundOf(server: String, base: String): Bound? {
        val s = (if (server.isEmpty()) servers.list().singleOrNull { it.has(base) } else servers.get(server)?.takeIf { it.has(base) }) ?: return null
        return boundOfServer(s.id)
    }

    /** boundOfServer is the signing key of the bound login kept for the server [id], null where there is none. */
    fun boundOfServer(id: String): Bound? {
        val kept = logins.get(id) ?: return null
        if (!kept.bound || kept.keyId <= 0) return null
        return Bound(id, BindKey.alias(id), kept.keyId)
    }
}
