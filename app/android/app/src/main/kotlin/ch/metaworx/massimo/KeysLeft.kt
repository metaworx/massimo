// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.HttpURLConnection

/**
 * KeysLeft keeps the keys of the phone's logins that Turn off, Forget all
 * or a login forgotten could not revoke at their servers (AP MobileApp,
 * D57-A), a server's `unrevoked`, and the sessions the app forgot without
 * the server ending them (D70-A), a server's `unended`: each one's user and
 * id, no secret, in [servers] (docs/app.md, contract version 5). The next
 * session the app holds at a server for one of those users revokes them
 * there (Sessions.check), since any session of a user may revoke the
 * user's tokens by their ids (`DELETE /api/v1/users/{name}/tokens/{id}`).
 * A failure is written to [log] with the ids, the origin and the status
 * alone.
 *
 * A session left whose sign-out is running in this process ([leaving], the
 * process's, shared with [Sessions] and [Codes]) is not revoked by a check
 * (AP MobileApp, D130-A): its logout is in flight, and a revoke of its id
 * by a check on another thread would make the server refuse that logout.
 * It stays noted, and the next check revokes it where the logout failed.
 */
class KeysLeft(
    private val servers: ServerStore,
    private val logins: LoginStore,
    private val api: ServerApi,
    private val log: Logger,
    private val leaving: Leaving = Leaving(),
) {
    /**
     * add notes the key [keyId] of [user]'s as left valid on the server [id],
     * with its revoke [code] where the app has one (D112-A), and reports
     * whether it is noted: one without an id is not, and is forgotten on the
     * phone alone.
     */
    fun add(id: String, user: String, keyId: Long, code: String = ""): Boolean = servers.leave(id, user, keyId, code)

    /**
     * addSession notes the session [sessionId] of [user]'s, made at
     * [createdAt], as left valid on the server [id], with its revoke [code]
     * where the app has one, and reports whether it is noted: one whose id
     * was never learnt is not, and is forgotten on the phone alone.
     */
    fun addSession(id: String, user: String, sessionId: Long, createdAt: String = "", code: String = ""): Boolean =
        servers.leaveSession(id, user, sessionId, createdAt, code)

    /** endedSession drops the session [sessionId] of [user]'s, made at [createdAt], from those left on the server [id]: it was ended after all, its code with it. */
    fun endedSession(id: String, user: String, sessionId: Long, createdAt: String = "") = servers.ended(id, listOf(SessionLeft(user, sessionId, createdAt)))

    /** hold records [held] as the session the app holds at the server [id] (D102-A). */
    fun hold(id: String, held: HeldSession) = servers.hold(id, held)

    /**
     * undoKey revokes [keyId], a key of [user]'s just made at the server [id] with [bearer] and not kept
     * (Store login, [key] its secret), and says whether it is revoked or gone. A key not revoked, whether
     * the app has exited ([ServerApi.StoppedIO], D134-A) or the revoke failed (D135-A), is noted as left,
     * with its revoke code, so that the next check revokes it; one the server has no more (404), as
     * [revoke] treats it, is gone and noted nowhere ([noted] says which are noted).
     */
    fun undoKey(id: String, url: String, fp: String, bearer: String, user: String, keyId: Long, key: String): Boolean = try {
        api.revoke(url, fp, bearer, user, keyId)
        true
    } catch (e: IOException) {
        if (noted(e)) runCatching { add(id, user, keyId, RevokeCode.of(key)) }
        e is ServerApi.Failed && e.status == HttpURLConnection.HTTP_NOT_FOUND
    }

    /** unhold clears the server's record of the session held: it ended, was left or replaced; with [sessionId] only that session's record. */
    fun unhold(id: String, sessionId: Long = 0) = servers.unhold(id, sessionId)

    /** held is the server's record of the session held, null for none. */
    fun held(id: String): HeldSession? = servers.get(id)?.held

    /**
     * revoke revokes the keys and the sessions left on [s] whose user is
     * [me]'s, the user of [session], at [url], an address of the server's
     * that answered, the keys first. An id is revoked only where the user's
     * list of sessions and keys (`GET /api/v1/users/{name}/tokens`) has it
     * as of its kind, a key as an API key and a session as a session made
     * when the one left was, so that an id a store rolled back gave another
     * live session is not signed out (a session left without its time
     * never matches, and is dropped unasked), and never the token in use,
     * the key it was made from or the key of the login kept there now, ids a store rolled back may have given again:
     * those stay noted. One the list does not have so is gone, or no more
     * ours, and is dropped unasked. One the server revoked, or has no more
     * (404), is dropped; one it refuses (403) stays, and so does one it
     * could not be asked about, logged. A session the server refuses (401)
     * or no answer stops it: the rest wait for the next. An entry whose code
     * the server took (D112-A) is checked so too: dropped where the list has
     * it not, the code having ended it, and revoked where it has it, a token
     * the server had not seen since its update. A session left whose code
     * is marked as leaving ([Leaving]) is skipped, and stays noted (D130-A);
     * a key left is never marked so (`Leaving.add` takes a session's code
     * alone: `Sessions.put`, `signOutWith`, `signOutAll`). It returns the ids
     * the server revoked now.
     */
    fun revoke(s: Server, url: String, session: String, me: ServerApi.Me): List<Long> {
        val now = servers.get(s.id) ?: return emptyList()
        val keys = now.unrevoked.filter { it.user == me.user }
        val sessions = now.unended.filter { it.user == me.user }
        if (keys.isEmpty() && sessions.isEmpty() || !s.has(url)) return emptyList()
        val listed = try {
            api.tokens(url, s.fp, session, me.user)
        } catch (e: ServerApi.Refused) {
            return emptyList()
        } catch (e: IOException) {
            log.warn("keys left: the keys of ${s.id} were not listed at ${where(url)}: ${what(e)}")
            return emptyList()
        }
        val apiKeys = listed.filter { it.kind == KIND_KEY }.map { it.id }.toSet()
        val made = listed.filter { it.kind == KIND_SESSION }.associate { it.id to it.createdAt }
        val inUse = setOf(me.tokenId, me.keyId, logins.get(s.id)?.keyId ?: 0).filter { it > 0 }
        val revoked = mutableListOf<Long>()
        val keysGone = mutableListOf<KeyLeft>()
        val sessionsGone = mutableListOf<SessionLeft>()

        // one revokes the id of a token of the kind named, a key or a
        // session, where the list has it as of that kind, and reports
        // whether the rest may go on; gone notes it dropped
        fun one(named: String, id: Long, there: Boolean, gone: () -> Unit): Boolean {
            if (id in inUse) return true // the token in use, its key, the login's key
            if (!there) {
                gone()
                return true
            }
            try {
                api.revoke(url, s.fp, session, me.user, id)
                gone()
                revoked.add(id)
            } catch (e: ServerApi.Refused) {
                return false
            } catch (e: ServerApi.Failed) {
                when (e.status) {
                    HttpURLConnection.HTTP_NOT_FOUND -> gone() // revoked already
                    HttpURLConnection.HTTP_FORBIDDEN -> Unit // not this session's to revoke
                    else -> log.warn("${named}s left: the $named $id of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
                }
            } catch (e: IOException) {
                log.warn("${named}s left: the $named $id of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
                return false
            }
            return true
        }
        run {
            for (k in keys) if (!one("key", k.id, k.id in apiKeys) { keysGone.add(k) }) return@run
            for (x in sessions) {
                // its sign-out is running: revoking its id now would make that logout refused (D130-A)
                if (x.code.isNotEmpty() && leaving.has(x.code)) continue
                if (!one("session", x.id, x.createdAt.isNotEmpty() && made[x.id] == x.createdAt) { sessionsGone.add(x) }) return@run
            }
        }
        servers.revoked(s.id, keysGone)
        servers.ended(s.id, sessionsGone)
        return revoked
    }

    private companion object {
        // The kinds of a user's tokens (docs/api-v1.md): an API key, a session.
        const val KIND_KEY = "api"
        const val KIND_SESSION = "session"

        fun where(url: String): String = Origins.of(url) ?: "?"

        // noted says which failures of an undo note the key as left: every one but a 404, a key the
        // server has no more, which [revoke] and Revoker's finish drop too (D135-A, widening D134-A's Exit alone).
        fun noted(e: IOException): Boolean = !(e is ServerApi.Failed && e.status == HttpURLConnection.HTTP_NOT_FOUND)

        // what is a failure as a log names it: the status, or the kind of the failure.
        fun what(e: IOException): String = when (e) {
            is ServerApi.Failed -> "status ${e.status}"
            is ServerApi.StoppedIO -> "after Exit" // D134-A
            else -> e.javaClass.simpleName
        }
    }
}
