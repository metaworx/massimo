// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.io.IOException
import java.net.HttpURLConnection
import java.util.concurrent.Callable
import java.util.concurrent.Executors
import kotlin.math.abs

/** Logger writes the adapter's warnings to the phone's log; never a key, a token or a session. */
fun interface Logger {
    fun warn(message: String)
}

/**
 * Checked is what a check found of the session held for a server: its user,
 * its row at the server, its kind (`session`, or `api` for a key the page
 * holds), when it was made, as GET /api/v1/me answered for it, the key it
 * was made from (`token.key_id`, 0 for none or not known), and a session's
 * revoke code, worked out from the secret ("" for a key the page holds,
 * which gets none: D112-A), and what the session may do as the answer
 * names it (`capabilities`; null where the session was not checked in this
 * process, a record held from before: AP AppPages v1.4, Block 20, D32-A).
 */
data class Checked(val user: String, val id: Long, val kind: String, val createdAt: String, val keyId: Long = 0, val code: String = "", val capabilities: List<String>? = null) {
    override fun toString(): String = "Checked(user=$user, id=$id, kind=$kind, keyId=$keyId)"
}

/**
 * Leaving holds the revoke codes of the sessions whose sign-out is running in
 * this process, from before [Sessions] notes them in `unended` until
 * their logout has answered (AP MobileApp, D126-A). [Codes] posts none of
 * them, and [KeysLeft] revokes none of them by its id (D130-A): a code that came between the noting and the logout would end the
 * session first, and the logout would be refused. Where the logout ends the
 * session its entry goes; where it fails, the code stays for the next
 * contact. A count per code, so that two sign-outs of one session at once
 * hold it until both have answered. Shared by the threads that sign out and
 * those that post.
 */
class Leaving {
    private val codes = HashMap<String, Int>()

    /** add marks [code] as left by a sign-out that is running. */
    fun add(code: String) {
        synchronized(codes) { codes[code] = (codes[code] ?: 0) + 1 }
    }

    /** remove marks the logout that [add] marked as answered, or as failed. */
    fun remove(code: String) {
        synchronized(codes) {
            val n = (codes[code] ?: return) - 1
            if (n > 0) codes[code] = n else codes.remove(code)
        }
    }

    /** has reports whether a sign-out of the session with [code] is running. */
    fun has(code: String): Boolean = synchronized(codes) { code in codes }
}

/**
 * Checks holds what the checks found of the sessions held, by server id,
 * and the key a session `login.fingerprint` made was made from before a
 * check found it: the process's ([MassimoApp]), as the sessions kept in
 * memory are, so that an activity made anew, by the phone's dark mode or
 * language or the app's Appearance, keeps them (AP MobileApp, D102-A).
 */
class Checks {
    internal val checked = HashMap<String, Checked>()
    internal val made = HashMap<String, Long>()

    // By server id: how far off the server found the phone's estimate of its time at the last check, in seconds with the
    // sign of the server's `offset`, for a server that said clock_off after the one retry (D161-C); none for one that did not.
    internal val clock = HashMap<String, Long>()

    /** leaving holds the codes of the sign-outs running (D126-A). */
    val leaving = Leaving()

    /** clear forgets everything checked, as the process's end does: Exit. */
    fun clear() = synchronized(checked) {
        checked.clear()
        made.clear()
        clock.clear()
    }
}

/**
 * Sessions checks, ends and forgets the sessions the app holds for its
 * servers (docs/app.md, contract version 5), where [keeper] keeps them, and
 * turns a kept login off at its server: the connect page's `session`,
 * `signOut` and `signOutAll`, and the revokes of `forget` and `forgetAll`
 * ([Revoker]). A check that finds the session's user, and its id, also
 * revokes the keys and the sessions [left] there for that user, and gives a
 * login kept before its key's id was the session's key. A session replaced
 * is ended at the server (`setToken`, D68-A), before the check of the
 * new one (D127-A), and one forgotten without the
 * server ending it is left in [left] by the id its last check found
 * (D70-A). Each request goes to an address of the server that answered
 * with its node, over the probe's trust ([ServerApi]); [probe] asks a
 * server's addresses for that where the page names none. A failure at a
 * server, and one a check swallows, is written to [log] without any secret.
 * A session a check found is recorded as the server's `held` in [left]'s
 * store, its id, user and time and no secret, and cleared where it ends,
 * goes into `unended` or is replaced, so that one the process forgets goes
 * into `unended` at the next start (D102-A). A session the server ended
 * itself, made from the key a new one was made from (D31-A) or from a key
 * revoked, is forgotten without a logout and goes into no `unended`
 * (D100-A). A login just kept bound has the password's session it was
 * kept with traded for one of its key ([trade], D165-A). Any session of
 * the login's user held beside a login kept bound that is not one of its
 * key, the password's it was kept with or one put later, by a sign-in at
 * the card or a key typed there, is noted in [left]'s store as owed the
 * trade (D166-A, D168-A), which the next opening makes ([owed]): noted by
 * its check, which names its user and the key it was made from, and
 * settled at the opening by what is known of them, so that a session held
 * from before the note is noted too; another user's is owed nothing and
 * asks for no prompt (D169-C); a session forgotten takes the note with it,
 * and a key that can make none waives it ([waive]). A session made from
 * the key of the login kept ([login], [trade]) ends every other session
 * the app holds or has noted at its server, whoever's it is (D169-C): the
 * one it replaces signed out, and those left there ended by their revoke
 * codes ([post]). What was checked is [checks]', which outlive the
 * activity.
 * Once [stopped] (the list's Exit, AP MobileApp D91-A), a check asks and
 * writes nothing more, not even one asked for just before: the requests of
 * every method end at [ServerApi]'s gate as a broken connection (D134-A),
 * which forgets nothing and leaves what was noted, noted.
 * Over plain HTTP the app checks no session by itself (docs/app.md, "Over
 * plain HTTP"): [contact] says which addresses a check asks without the
 * user's act, `https://` ones by default ([Origins.byItself]); the check of
 * a session the user just handed in or made at a server's page (`tapped`)
 * asks at the address the page was opened at, as before.
 */
class Sessions(
    private val keeper: SessionKeeper,
    private val logins: LoginStore,
    private val api: ServerApi,
    private val probe: (List<String>, Pin?) -> List<ProbeResult>,
    private val left: KeysLeft? = null,
    private val log: Logger,
    checks: Checks = Checks(),
    private val stopped: () -> Boolean = { false },
    // the server's revoke codes posted at an address (Codes.post, D112-A); none by default
    private val post: (Server, String) -> Boolean = { _, _ -> false },
    private val contact: (url: String) -> Boolean = Origins::byItself,
) {
    // By server id: what the last check found of the session held, and the
    // key a session put from a key was made from, till a check finds it.
    private val checked = checks.checked
    private val made = checks.made
    private val clock = checks.clock
    private val leaving = checks.leaving

    /** Ending is the end at the server of a session a [put] replaced, for the caller to run once, before the check of the new session (D127-A); [replace] does. */
    fun interface Ending {
        fun end()
    }

    /** Look is what a check found: the session's user, null for none, and the ids of the keys and sessions left that it revoked. */
    data class Look(val user: String?, val revoked: List<Long> = emptyList())

    /** Revoke is how a kept login's key went at its server with the session the app holds. */
    enum class Revoke {
        /** The server revoked it, or had already. */
        REVOKED,

        /** The session cannot: none is held, the server refused it, or it is another user's; the key itself has to. */
        BY_KEY,

        /** The server did not answer as asked; logged. */
        FAILED,
    }

    /** clockOff is how many seconds the server [s] found the phone's time for it off at the last check, with the sign of its `offset` (positive: ahead); 0 for none (D161-C). */
    fun clockOff(s: Server): Long = synchronized(checked) { clock[s.id] ?: 0L }

    /** inMemory reports whether the session of [s] is kept in memory alone (SessionKeeper.memoryFor). */
    fun inMemory(s: Server): Boolean = SessionKeeper.memoryFor(s.ask, logins.get(s.id) != null)

    /** held is the session the app holds for [s], or null. */
    fun held(s: Server): String? = keeper.get(s.id, inMemory(s))

    /** where is where the app holds a session for [s], for a tap's [Opening]: none, in memory, or sealed. */
    fun where(s: Server): Held {
        val memory = inMemory(s)
        return when {
            keeper.get(s.id, memory) == null -> Held.NONE
            memory -> Held.MEMORY
            else -> Held.SEALED
        }
    }

    /**
     * put keeps [token] for [s] (`setToken`, `login.fingerprint`), null
     * forgetting it; what was checked of the one before holds no more, nor
     * its record as held, nor what it was owed: [token] is judged at its
     * check, which names its user (D168-A, D169-C). The token goes first,
     * so that a check of the one before that answers meanwhile records and
     * revokes nothing (check records only for the token still held), and
     * the one before is read and replaced in one step, so that
     * two puts at once each replace their own. A session the new token
     * replaces is to end at [url], an address of the server's, once
     * (D68-A): put returns that [Ending], for the caller to run before the
     * check of the new session (D127-A), which would revoke the old one by
     * its id, left in [left], and make its logout refused. Till then
     * the session is noted in [left] by its id, user and time as its last
     * check found them (D70-A), so that an app ended meanwhile leaves it
     * recorded, and the Ending that ends it takes the note away; one the
     * server does not end, not reached, stays noted, and one never checked
     * is ended alone. A key the page held is not ended, its 400 there no
     * failure and in no log. [keyId] is the key [token] was made from
     * (`login.fingerprint`), 0 for none: a session made from the same key as
     * the one it replaces is not ended, nor left, since the server ended it
     * when it made the new one (D31-A, D100-A). Without [url] what was held
     * is replaced alone, and null is returned. The Ending marks the replaced
     * session's code as leaving ([Leaving]) until it has run, so that the
     * caller MUST run it, once, whatever happens meanwhile (in a `finally`):
     * one dropped holds its code back for the life of the process. A
     * caller that signs in uses [replace], which does so.
     */
    fun put(s: Server, token: String?, url: String? = null, keyId: Long = 0): Ending? {
        var wasKey = 0L
        val (old, was) = synchronized(checked) {
            val old = keeper.swap(s.id, token, inMemory(s))
            // what this process checked of it, else its record as held: a
            // sealed session no check of this process has seen yet
            val replaced = old != null && old != token
            val was = checked.remove(s.id) ?: if (replaced) heldAsChecked(s) else null
            wasKey = was?.keyId?.takeIf { it > 0 } ?: made[s.id] ?: 0
            if (keyId > 0 && token != null) made[s.id] = keyId else made.remove(s.id)
            // in the same step as the swap, so that no check's record of the one replaced outlives it, nor that of one
            // whose sealed token no longer opened, which the swap finds none of
            val stale = old == null && token != null && runCatching { left?.held(s.id)?.code }.getOrNull() != RevokeCode.of(token)
            if (replaced || stale) runCatching { left?.unhold(s.id) }
            // D166-A: what the one held was owed goes with it; the one put in its place is judged at its check, which
            // names its user (D168-A, D169-C)
            if (old != token) runCatching { left?.untrade(s.id, 0) }
            old to was
        }
        if (url == null || token == null || old == null || old == token || was?.kind == KIND_KEY) return null
        if (keyId > 0 && wasKey == keyId) return null // ended by the server with the new one's making
        // marked before leave notes it, so that no post reads it unmarked from the store (D126-A)
        val mark = was?.code?.takeIf(RevokeCode::valid)
        if (mark != null) leaving.add(mark)
        try {
            leave(s, was)
        } catch (e: Throwable) {
            if (mark != null) leaving.remove(mark)
            throw e
        }
        return Ending {
            try {
                if (s.has(url) && end(s, url, old, quietKey = true)) unleave(s, was)
            } finally {
                if (mark != null) leaving.remove(mark)
            }
        }
    }

    /**
     * replace is [put] with its Ending run at once, exactly once, whatever it
     * does (D127-A): the session [token] replaces is ended at [url] before
     * any check of [token], which revokes the sessions left by their ids and
     * would make that logout refused. `setToken` and the kept login's
     * opening call it, then [look]. A logout that fails leaves the session
     * noted in [left], and the check ends it there; the leaving mark is
     * cleared by the Ending in either case ([Leaving]).
     */
    fun replace(s: Server, token: String?, url: String, keyId: Long = 0) {
        val ending = put(s, token, url, keyId) ?: return
        try {
            ending.end()
        } catch (e: Exception) {
            // not ended: the session stays noted as left, for the check
        }
    }

    /**
     * login holds [token], a session just made at [url] from [keyId], the
     * key of the login kept for [s] (a fingerprint login: a tap's prompt, the
     * card's fingerprint button, a trade's at a tap, at Open at start or
     * after the keeping), and ends every other session the app holds or has
     * noted at that server, whoever's it is (AP MobileApp, D169-C): the one
     * it replaces as [replace] ends it (D68-A, D127-A), one of the same key
     * being ended by the server already (D31-A), and then those left there,
     * its own among them where its logout failed, by their revoke codes
     * ([post], D112-A), before the new session's check ([look]), which
     * revokes those of its user by their ids, as at any check. Nothing new is
     * asked of the server, and nothing ends the sessions of other devices. A
     * session whose ending fails stays noted with its code, for the next
     * contact; neither the new session nor the login is lost by it.
     */
    fun login(s: Server, token: String, url: String, keyId: Long) {
        replace(s, token, url, keyId)
        if (!stopped()) runCatching { post(s, url) } // D134-A: nothing posted after the list's Exit
        runCatching { look(s, url) }
    }

    /**
     * trade makes a session from [key], the key of the login kept bound for
     * [s], whose id is [keyId], at [url] (`POST /api/v1/login/key`, which
     * [ServerApi] signs with the phone's proof as a fingerprint's opening does),
     * in place of the password's session the login was kept with, so that every
     * session the app holds at a server that binds is bound (AP MobileApp,
     * D165-A): right after the keeping, and at the next opening of the server
     * where that failed (D166-A). It first notes the session held as owed the
     * trade ([owe]). With [hold] the app takes the new session itself (Store
     * login, an opening, where no page holds the session) as a fingerprint
     * login does ([login]): the password's session ended at [url] before the
     * new one is checked (D68-A, D127-A), the sessions noted there ended by
     * their codes (D169-C), and the note cleared. Without it the session is
     * made alone, for the page to take with `setToken`, whose replace ends
     * the password's once the page holds the new one, and clears the note
     * then; the sessions noted there are ended by their codes at once
     * (D169-C). Where the trade
     * fails, a broken connection, a phone locked whose key cannot sign, a
     * refusal or Exit, it answers null and changes nothing else: the
     * password's session stays held as it is, the login stays kept, and the
     * note stays, so that the next opening tries again; but where the key
     * can make no session, the server refusing it or the phone having lost
     * the key it is bound to, the note is waived ([waive]), since trying
     * again would ask for the fingerprint in vain.
     */
    fun trade(s: Server, url: String, key: String, keyId: Long, hold: Boolean): String? {
        if (stopped()) return null
        owe(s, keyId)
        if (!s.has(url)) return null
        val session = try {
            api.loginKey(url, s.pin, key)
        } catch (e: Exception) {
            if (e is ServerApi.Refused || e is BindGone) waive(s, keyId)
            // D134-A: after the list's Exit nothing is logged as failed
            if (e !is ServerApi.StoppedIO) log.warn("trade: the session of ${s.id} was not traded at ${where(url)}: ${if (e is IOException) what(e) else e.javaClass.simpleName}")
            return null
        }
        // D169-C: a session of the key ends every other the app holds or has noted there
        if (hold) login(s, session, url, keyId) else if (!stopped()) runCatching { post(s, url) }
        return session
    }

    /**
     * owe notes that the session held for [s] is owed a trade for one of the
     * key [keyId], a login's just kept bound (D166-A): written to the store
     * beside the session's record as held, never to the page; cleared by any
     * session put in its place, judged anew at its check ([put], [look];
     * D168-A, D169-C), and so read by a tap's [Opening], which trades it
     * ([owed]).
     * Nothing once [stopped] (D134-A).
     */
    fun owe(s: Server, keyId: Long) {
        if (!stopped()) runCatching { left?.untrade(s.id, keyId) }
    }

    /**
     * waive notes that the key [keyId] of the login kept bound for [s] can
     * make no session in place of the one held, the server refusing it or
     * the phone no longer opening it or giving its signing key (D166-A):
     * the session is owed nothing, and no check or opening notes it owed
     * again (D168-A), so that no prompt is asked in vain, till another
     * session is put in its place or it is forgotten. Nothing once
     * [stopped] (D134-A).
     */
    fun waive(s: Server, keyId: Long) {
        if (!stopped()) runCatching { left?.untrade(s.id, -keyId.coerceAtLeast(0)) }
    }

    /**
     * owed reports whether the session held for [s] is owed a trade for one
     * of the key of [kept], the login kept there, as a tap and Open at start
     * ask (Opening.TRADE; D166-A, D168-A): as noted, once the note is settled
     * by what is known of the session's user and of the key it was made from
     * (its check, its making, its record as held; no key known counts as
     * none), so that a session held from before the note, which no put of
     * this version judged, is noted too, and another user's is not (D169-C);
     * one whose user is not known keeps its note as it is, for its check to
     * judge. Nothing for no session held, or once [stopped] (D134-A).
     */
    fun owed(s: Server, kept: KeptLogin?): Boolean {
        if (kept == null || stopped()) return false
        synchronized(checked) {
            if (held(s) == null) return false
            val user = (checked[s.id]?.user ?: heldAsChecked(s)?.user).orEmpty()
            if (user.isNotEmpty()) settle(s, kept, madeFrom(s), user)
        }
        val note = runCatching { left?.untraded(s.id) }.getOrNull() ?: 0
        return note > 0 && note == kept.keyId
    }

    // owing is what a session of [user] held beside [kept], the login kept at its server, made from the key [keyId] (0 for
    // a password's, a key the page holds, or none known), is owed (D168-A): the id of the login's key where it is bound and
    // the session is its user's and none of its key's; else 0: for a login kept unbound or at a server that cannot bind,
    // for none, and for another user's session, which asks for no prompt and stays till the next fingerprint login there
    // ends it (D169-C)
    private fun owing(kept: KeptLogin?, keyId: Long, user: String): Long =
        if (kept != null && kept.bound && kept.keyId > 0 && keyId != kept.keyId && user == kept.user) kept.keyId else 0

    // settle sets the note of the session held for [s] as [owing] says for [kept], [keyId] and [user], where it does not
    // name the login's key already, owed or waived, which stays as it is; a session of the key, another user's, or one
    // beside no login kept bound, clears it, a waiver too. Run under the lock of what was checked, as put's step, so that
    // no put comes between the read and the write.
    private fun settle(s: Server, kept: KeptLogin?, keyId: Long, user: String) {
        val owe = owing(kept, keyId, user)
        val note = runCatching { left?.untraded(s.id) }.getOrNull() ?: return
        if (owe == 0L || abs(note) != owe) runCatching { left?.untrade(s.id, owe) }
    }

    /** user is the user the last check found for the session held for [s], null where none is held or none was checked. */
    fun user(s: Server): String? {
        // D133-A: the record and the token read in one step, so that a put between the two
        // reads cannot answer the record of the session just replaced
        return synchronized(checked) { if (held(s) != null) checked[s.id]?.user else null }
    }

    /**
     * capabilities is what the session held for [s] may do, as the last
     * check of it found (`GET /api/v1/me`, no request of its own: AP AppPages
     * v1.4, Block 20, D32-A); null for none held, and for one not checked
     * since the app started.
     */
    fun capabilities(s: Server): List<String>? =
        synchronized(checked) { if (held(s) != null) checked[s.id]?.capabilities else null }

    /**
     * forget forgets the session held for the server [id], what was checked of it, its record as held, what it was owed
     * (D166-A), and the clock the server found off (D161-C), in one step a check's record cannot come between: the server
     * is removed, or another server was taken on at its addresses (TakeOn, D164-C).
     */
    fun forget(id: String) {
        synchronized(checked) {
            checked.remove(id)
            made.remove(id)
            clock.remove(id)
            keeper.forget(id)
            runCatching { left?.unhold(id) }
            runCatching { left?.untrade(id, 0) }
        }
    }

    /**
     * check asks the server at [url], an address of [s]'s, whose the
     * session held for it is (`GET /api/v1/me`): the user's name; null where
     * none is held, or the server refused it, which forgets it. A server that
     * cannot be asked leaves what the last check found. With the user known,
     * the keys left there for that user are revoked with the session
     * ([KeysLeft]), and a login kept for that user without its key's id
     * (kept before contract version 3) takes the id of the key the session
     * was made from, so that Turn off revokes it with a session. A session
     * found is recorded as the server's `held`, a key the page holds not;
     * what either is owed the trade is settled by the key it was made from
     * and its user, another user's owed nothing (D168-A, D169-C).
     * It is the check the app makes by itself, the connect page's `session`:
     * at a plain address it asks nothing ([look]).
     */
    fun check(s: Server, url: String): String? = look(s, url).user

    /**
     * look is [check], with the ids of the keys and sessions left that the
     * check revoked (`setToken`'s answer). A check whose session was replaced
     * while the server was asked revokes nothing and sends no further request
     * with that token (D131-A), and answers what the last check found of the session held now
     * (null till that one is checked), where the server refused or failed the
     * one asked about and it was replaced or forgotten meanwhile (D132-A). One
     * whose session was replaced or forgotten while its revoke ran answers the
     * same, not the replaced session's user (D133-A); once [stopped], a refusal
     * or a failure writes nothing and answers null (D133-A). A server's failure and a broken
     * connection, which it swallows, go to the log as [end]'s do. At a plain
     * address it asks nothing and sends no token unless the user's tap opened
     * the server there ([tapped]: the page's `setToken`, a fingerprint tap's
     * session): it answers what the last check found, as when the server
     * cannot be asked.
     */
    fun look(s: Server, url: String, tapped: Boolean = false): Look {
        if (!tapped && !contact(url)) return Look(user(s))
        val token = held(s) ?: return Look(null)
        if (!s.has(url)) return Look(user(s))
        if (stopped()) return Look(null)
        return try {
            val me = api.whoami(url, s.pin, token)
            synchronized(checked) { clock.remove(s.id) }
            // the list's Exit meanwhile (stopped): nothing written or revoked after it
            if (stopped()) return Look(null)
            // a session handed in meanwhile is not the one asked about; its
            // record as held written in the same step, so that a put or a
            // forget meanwhile leaves none of the one before
            val still = synchronized(checked) {
                if (held(s) != token) return@synchronized false
                // D134-A: the Exit may land between the test above and this step, after
                // Exit's own clearing of the checks and its record of the sessions held
                if (stopped()) return@synchronized false
                val code = if (me.kind == KIND_SESSION) RevokeCode.of(token) else ""
                val c = Checked(me.user, me.tokenId, me.kind, me.createdAt, me.keyId.takeIf { it > 0 } ?: made[s.id] ?: 0, code, me.capabilities)
                checked[s.id] = c
                if (c.kind == KIND_SESSION && c.id > 0) runCatching { left?.hold(s.id, HeldSession(c.user, c.id, c.createdAt, c.code, c.keyId)) }
                // D168-A: the key the server says the session was made from settles what it is owed, a key the page holds
                // and one held from before the note included; D169-C: and its user, another user's owed nothing
                settle(s, logins.get(s.id), c.keyId, c.user)
                true
            }
            // D131-A: the check of a session replaced meanwhile asks nothing more with
            // its token, whose logout may be running (a list or a revoke would be
            // refused). It answers what the session now held was last found to be, as
            // when the server cannot be asked, never the user of the one replaced; and
            // it learns nothing of the login from a session no longer held: the check
            // of the one held now learns it.
            // D134-A: the Exit may have come in the record step; not even the login's write follows it
            if (stopped()) return Look(null)
            if (!still) return Look(user(s))
            learnKeyId(s, me)
            // D133-A: the revoke is I/O, so it runs outside the lock; a replacement during it (or
            // during learnKeyId) must not leave the replaced session's user as the answer: me.user
            // only while the token is still held, else what the session held now was last found
            // to be. The ids revoked stay as returned, they were revoked.
            val revoked = left?.revoke(s, url, token, me) ?: emptyList()
            Look(if (held(s) == token) me.user else user(s), revoked)
        } catch (e: ServerApi.Refused) {
            // a dead session counts as nothing at the server once forgotten; D132-A: but
            // only while it is still the one held, as with D131-A's: a refusal about a
            // session replaced meanwhile (its logout got there first) answers what the one
            // held now was last found to be
            // D133-A: once stopped (the list's Exit, D91-A), nothing is forgotten
            if (stopped()) return Look(null)
            Look(if (forgetIf(s, token)) null else user(s))
        } catch (e: ServerApi.Failed) {
            log.warn("session: the session of ${s.id} was not checked at ${where(url)}: ${what(e)}")
            // D132-A: its record is removed only while the token is still held, the test and
            // the write in one step; the record of a session held now stays
            // D133-A: once stopped (the list's Exit, D91-A), the record stays and the answer is null
            if (stopped()) return Look(null)
            val removed = synchronized(checked) {
                (held(s) == token).also { if (it) checked.remove(s.id) }
            }
            Look(if (removed) null else user(s))
        } catch (e: ServerApi.StoppedIO) {
            Look(null) // D134-A: after the list's Exit, nothing is asked, so nothing is logged as failed
        } catch (e: ClockOff) {
            // D161-C: the phone's time for the server is off, which no retry mended: the session is not at fault and stays;
            // the connect page says the offset
            synchronized(checked) { clock[s.id] = e.offset }
            log.warn("session: the session of ${s.id} was not checked at ${where(url)}: ${what(e)}")
            Look(user(s))
        } catch (e: IOException) {
            log.warn("session: the session of ${s.id} was not checked at ${where(url)}: ${what(e)}")
            Look(user(s))
        }
    }

    /**
     * keyOf is the id of the key of [kept], the login kept for [s]: the one
     * kept beside it, else, for a login kept before contract version 3, the
     * key the session held for [s] was made from, asked at [url]
     * (`GET /api/v1/me`) and kept with the login; 0 where neither says,
     * the session forgotten where the server refused it (F28).
     */
    fun keyOf(s: Server, url: String, kept: KeptLogin): Long {
        if (kept.keyId > 0) return kept.keyId
        val token = held(s) ?: return 0
        if (!s.has(url)) return 0
        return try {
            learnKeyId(s, api.whoami(url, s.pin, token), kept)
        } catch (e: ServerApi.Refused) {
            forgetIf(s, token)
            0
        } catch (e: IOException) {
            0
        }
    }

    // learnKeyId gives [kept], the login kept for [s] as read, the id of the
    // key the session was made from, where it has none and is the session's
    // user's, in one step of the store's that leaves a login kept or
    // forgotten meanwhile as it is; it returns the login's key id, 0 for none.
    private fun learnKeyId(s: Server, me: ServerApi.Me, kept: KeptLogin? = logins.get(s.id)): Long {
        if (kept == null) return 0
        if (kept.keyId > 0) return kept.keyId
        if (me.keyId <= 0 || kept.user != me.user) return 0
        return if (logins.setKeyId(s.id, kept, me.keyId)) me.keyId else 0
    }

    /**
     * signOut ends the session held for [s] at [url], an address of the
     * server's that answered (`POST /api/v1/logout`), or "" for none, and
     * forgets it in every case, a session the server did not end left by
     * the id its last check found, or its record as held (D70-A); it
     * reports whether the server ended it, or had already. The session is
     * left first and taken away once ended, as [put]'s ending does, so that
     * an app that ends while the server is asked leaves it recorded.
     */
    fun signOut(s: Server, url: String): Boolean = signOutWith(s, url).ended

    /** SignedOut is what a sign-out came to: whether the server ended the session, and whether the session it left waits for its revoke code (contract version 6). */
    data class SignedOut(val ended: Boolean, val pending: Boolean)

    /** signOutWith is [signOut], saying too whether the session it left carries its revoke code: the connect page's `signOut`. */
    fun signOutWith(s: Server, url: String): SignedOut {
        val token = held(s)
        val was = synchronized(checked) { checked[s.id] } ?: heldAsChecked(s)
        if (token == null) {
            forget(s.id)
            return SignedOut(false, false)
        }
        // the session's code waits until the logout has answered, marked before
        // leave notes it, so that no post reads it unmarked from the store (D126-A)
        val mark = was?.code?.takeIf(RevokeCode::valid)
        if (mark != null) leaving.add(mark)
        var noted = false
        val ended = try {
            noted = leave(s, was)
            forget(s.id)
            // a plain [url] of a server with a CA gives way to the address that takes the session
            val at = if (!s.has(url)) "" else if (Addresses.takes(s, url)) url else answering(s).second.orEmpty()
            (at.isNotEmpty() && end(s, at, token)).also { if (it) unleave(s, was) }
        } finally {
            if (mark != null) leaving.remove(mark)
        }
        return SignedOut(ended, !ended && noted && was != null && RevokeCode.valid(was.code))
    }

    /**
     * signOutAll signs the app out of every server in [servers] it holds a
     * session for: each forgotten at once, then ended at the address of the
     * server's that answers with its node, the LAN one first, never a plain
     * one of a server with a CA ([Addresses.takes]), all servers at once. It
     * returns how many the servers ended.
     */
    fun signOutAll(servers: List<Server>): Int {
        val held = servers.mapNotNull { s -> held(s)?.let { Triple(s, it, synchronized(checked) { checked[s.id] } ?: heldAsChecked(s)) } }
        // each left first, taken away once ended, as signOut does, and its
        // code waits until its logout has answered, marked before leave
        // notes it so that no post reads it unmarked from the store (D126-A)
        val marked = java.util.concurrent.ConcurrentHashMap.newKeySet<String>()
        // a code unmarked by its task, or here by the end of the run: once
        fun unmark(code: String) {
            if (marked.remove(code)) leaving.remove(code)
        }
        var pool: java.util.concurrent.ExecutorService? = null
        try {
            held.forEach { (s, _, was) ->
                val mark = was?.code?.takeIf(RevokeCode::valid)
                if (mark != null) {
                    leaving.add(mark)
                    marked.add(mark)
                }
                leave(s, was)
                forget(s.id)
            }
            if (held.isEmpty()) return 0
            val p = Executors.newFixedThreadPool(held.size.coerceAtMost(MAX_PARALLEL))
            pool = p
            val ends = held.map { (s, token, was) ->
                p.submit(
                    Callable {
                        try {
                            val (now, url) = answering(s)
                            // the probe may have pinned the CA; a session made under an old key goes to no new one (D21-D)
                            val ended = if (url == null) {
                                if (!stopped()) log.warn("sign out: ${s.id} did not answer; its session is not ended there")
                                false
                            } else if (s.ca.isNotEmpty() && now.ca != s.ca) {
                                false
                            } else {
                                end(now, url, token)
                            }
                            if (ended) unleave(s, was)
                            ended
                        } finally {
                            was?.code?.let(::unmark)
                        }
                    },
                )
            }
            return ends.count { runCatching { it.get() }.getOrDefault(false) }
        } finally {
            pool?.shutdown()
            marked.toList().forEach(::unmark) // any whose task never started
        }
    }

    // answering probes [s]'s addresses, and gives its record as that left it
    // with the address of its that answers and takes what the app holds.
    private fun answering(s: Server): Pair<Server, String?> {
        val results = probe(listOf(s.lan, s.remote).filter { it.isNotEmpty() }, s.pin)
        val now = left?.record(s) ?: s
        return now to Addresses.answering(now, results)
    }

    /**
     * revokeWithSession revokes the key of [kept], the login kept for [s],
     * at [url] with the session the app holds for [s]
     * (`DELETE /api/v1/users/{name}/tokens/{id}`), then signs that session
     * out: Turn off without the prompt (AP MobileApp, F6); a session made
     * from that key ended with it, and is forgotten without a logout
     * (D100-A). A server answers another user's session `404` where that
     * user is limited to an apartment, so a `404` means revoked already for
     * a session of the login's own user alone (AP Apartments, Block 16): one
     * known to be another's is not used, and one no check of this run has
     * named is asked whose it is on a `404`.
     * [Revoke.BY_KEY]
     * where it cannot, the session forgotten where the server refused it;
     * [keyOf] gives a login kept without its key's id the session's key
     * first.
     */
    fun revokeWithSession(s: Server, url: String, kept: KeptLogin): Revoke {
        val token = held(s) ?: return Revoke.BY_KEY
        if (kept.keyId <= 0 || !s.has(url)) return Revoke.BY_KEY
        // the user a check of this run named, which alone settles what a 404 means: the record as held may be of a session before
        val named = synchronized(checked) { if (held(s) == token) checked[s.id]?.user?.takeIf { it.isNotEmpty() } else null }
        val known = knownUser(s, token)
        if (known != null && !sameUser(known, kept.user)) return Revoke.BY_KEY
        try {
            api.revoke(url, s.pin, token, kept.user, kept.keyId)
        } catch (e: ServerApi.Refused) {
            forgetIf(s, token)
            return Revoke.BY_KEY
        } catch (e: ServerApi.Failed) {
            when (e.status) {
                HttpURLConnection.HTTP_NOT_FOUND -> if (named == null && !sessionOf(s, url, token, kept.user)) return Revoke.BY_KEY // else revoked already
                HttpURLConnection.HTTP_FORBIDDEN -> return Revoke.BY_KEY // the session is another user's
                else -> {
                    log.warn("turn off: the key of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
                    return Revoke.FAILED
                }
            }
        } catch (e: IOException) {
            log.warn("turn off: the key of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
            return Revoke.FAILED
        }
        if (madeFrom(s) == kept.keyId) forget(s.id) else signOut(s, url)
        return Revoke.REVOKED
    }

    // knownUser is the user of the session [token] held for [s], as its check
    // or its record as held names it, null where neither does.
    private fun knownUser(s: Server, token: String): String? =
        synchronized(checked) { if (held(s) == token) (checked[s.id] ?: heldAsChecked(s))?.user else null }?.takeIf { it.isNotEmpty() }

    // sessionOf asks at [url] whether the session [token] is [user]'s
    // (`GET /api/v1/me`); false too where the server does not say.
    private fun sessionOf(s: Server, url: String, token: String, user: String): Boolean =
        try {
            sameUser(api.whoami(url, s.pin, token).user, user)
        } catch (e: IOException) {
            false
        }

    // sameUser compares two names as the server looks a user up: trimmed, in lower case.
    private fun sameUser(a: String, b: String): Boolean = a.trim().lowercase() == b.trim().lowercase()

    // madeFrom is the key the session held for [s] was made from, as its
    // check or its making found it, else as its record as held says (a
    // session sealed before this process), 0 for none or not known.
    private fun madeFrom(s: Server): Long = synchronized(checked) {
        checked[s.id]?.keyId?.takeIf { it > 0 } ?: made[s.id] ?: heldAsChecked(s)?.keyId ?: 0
    }

    /** KeyRevoke is how the key's own revoke went at its server (D137-A). */
    enum class KeyRevoke {
        /** The server revoked it. */
        REVOKED,

        /** The server refused the key (`401`): revoked already, or given a new secret elsewhere (KeyLife.D13-A); the app cannot tell which. */
        REFUSED,

        /** The server did not answer as asked, or the app had exited (D134-A); logged. */
        FAILED,
    }

    /** keyAllowed says whether the kept key may be sent to [url]: an `https://` address alone ([ServerApi.keyAllowed], D26-A). */
    fun keyAllowed(url: String): Boolean = api.keyAllowed(url)

    /**
     * revokeWithKey revokes the kept key with the key itself, [secret], opened
     * after the prompt, at [url]: Turn off where the app holds no session
     * (`DELETE /api/v1/me/token`, at an older server by its user and id,
     * [ServerApi.revokeSelf]). It reports whether the server revoked it, took
     * the key no more ([KeyRevoke.REFUSED], which is not "revoked": a key given
     * a new secret elsewhere lives on, KeyLife.D13-A, AP MobileApp D137-A), or
     * failed, [ServerApi.StoppedIO] after Exit included (D134-A); a failure is
     * logged. A `403` (a disabled user or role) is
     * answered at once with the key's revoke code in a second request, which
     * needs no token: a `204` is [KeyRevoke.REVOKED]; no answer, or any failure
     * of it, is [KeyRevoke.FAILED], the key left with its code (D141-A). A `401`
     * sends the revoke code at once too (AP MobileApp v1.7, D160-A): a key held
     * to a list answers it from another address, a bound key whose signature is
     * refused likewise, and the key may live; the answer stays
     * [KeyRevoke.REFUSED], the code's own not changing it. Where the phone no
     * longer gives a bound login's signing key ([BindGone], D153-C) the revoke
     * code ends the key as for a `403`. At a plain address nothing is sent
     * ([ServerApi.KeyOverPlain]: [KeyRevoke.FAILED]; Revoker asks [keyAllowed] first).
     */
    fun revokeWithKey(s: Server, url: String, user: String, secret: LoginSecret): KeyRevoke {
        return try {
            api.revokeSelf(url, s.pin, secret.key, user, secret.id)
            KeyRevoke.REVOKED
        } catch (e: ServerApi.Refused) {
            // D160-A: the key's revoke code at once too; the key stays noted as refused, whatever the code does
            runCatching { api.revokeCode(url, s.pin, RevokeCode.of(secret.key)) }
            KeyRevoke.REFUSED // the server takes the key no more: revoked already, or given a new secret (D137-A)
        } catch (e: BindGone) {
            byCode(s, url, secret) // D153-C
        } catch (e: ServerApi.Failed) {
            if (e.status == HttpURLConnection.HTTP_FORBIDDEN) return byCode(s, url, secret)
            log.warn("turn off: the key of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
            KeyRevoke.FAILED
        } catch (e: IOException) {
            log.warn("turn off: the key of ${s.id} was not revoked at ${where(url)}: ${what(e)}")
            KeyRevoke.FAILED
        }
    }

    // byCode revokes the key [secret] by its revoke code, after its own revoke was
    // refused with a 403 (D141-A): the code needs no token, so no address list,
    // disabled user or disabled role stands in its way (`POST /api/v1/tokens/revoke`
    // matches a live key by its code alone). Only a 204 is revoked; after Exit the
    // request is not sent (D134-A), and the answer is a failure.
    private fun byCode(s: Server, url: String, secret: LoginSecret): KeyRevoke =
        if (api.revokeCode(url, s.pin, RevokeCode.of(secret.key)) == ServerApi.Taken.TAKEN) {
            KeyRevoke.REVOKED
        } else {
            log.warn("turn off: the key of ${s.id} was refused (403), and its revoke code was not taken at ${where(url)}")
            KeyRevoke.FAILED
        }

    // end ends [token] at [url]; a session the server had ended already
    // counts as ended, an API key (which is no session) and a failure as not.
    // With quietKey a key's 400 is no failure: the page held a key, which
    // a logout does not end, and the log leaves it out.
    private fun end(s: Server, url: String, token: String, quietKey: Boolean = false): Boolean {
        return try {
            api.logout(url, s.pin, token)
            true
        } catch (e: ServerApi.Refused) {
            true
        } catch (e: ServerApi.Failed) {
            if (quietKey && e.status == HttpURLConnection.HTTP_BAD_REQUEST) return true
            log.warn("sign out: the session of ${s.id} was not ended at ${where(url)}: ${what(e)}")
            false
        } catch (e: IOException) {
            log.warn("sign out: the session of ${s.id} was not ended at ${where(url)}: ${what(e)}")
            false
        }
    }

    // leave notes a session forgotten without the server ending it in
    // [left], by the id, the user and the time it was made that its last
    // check found, [was]: a session's alone, a key the page held being
    // none (D70-A); one never checked is forgotten on the phone alone. Its
    // record as held goes: it is left now. It reports whether it was noted.
    private fun leave(s: Server, was: Checked?): Boolean {
        // its own record alone: a check of the next session, done meanwhile, keeps its
        if (was != null && was.id > 0) runCatching { left?.unhold(s.id, was.id) }
        if (was == null || was.kind != KIND_SESSION || was.id <= 0) return false
        return runCatching { left?.addSession(s.id, was.user, was.id, was.createdAt, was.code) }.getOrNull() == true
    }

    // heldAsChecked is the record of the session held for [s] as a check of
    // it: what a session sealed before this process, which no check of this
    // one has seen, is left by; null for none.
    private fun heldAsChecked(s: Server): Checked? =
        runCatching { left?.held(s.id) }.getOrNull()?.let { Checked(it.user, it.id, KIND_SESSION, it.createdAt, it.keyId, it.code) }

    // forgetIf forgets the session held for [s] where it is still [token],
    // in one step a put cannot come between: a session the server refused
    // is forgotten, and one handed in meanwhile is not.
    // It answers whether it forgot: the token was still the one held.
    private fun forgetIf(s: Server, token: String): Boolean = synchronized(checked) {
        val still = held(s) == token
        if (still) forget(s.id)
        still
    }

    // unleave takes away the note [leave] made of [was], the session ended.
    private fun unleave(s: Server, was: Checked?) {
        if (was == null || was.kind != KIND_SESSION || was.id <= 0) return
        runCatching { left?.endedSession(s.id, was.user, was.id, was.createdAt) }
    }

    private companion object {
        const val MAX_PARALLEL = 8

        // The kinds of a token as GET /api/v1/me names them (docs/api-v1.md).
        const val KIND_SESSION = "session"
        const val KIND_KEY = "api"

        // where is an address as a log names it: its origin, no path.
        fun where(url: String): String = Origins.of(url) ?: "?"

        // what is a failure as a log names it: the server's status and
        // words, or the kind of the failure; never what was sent.
        fun what(e: IOException): String = when (e) {
            is ServerApi.Failed -> "status ${e.status}, ${e.message}"
            is ServerApi.StoppedIO -> "after Exit" // D134-A
            is ServerApi.PhoneOff -> "the server on this phone is not running"
            is ClockOff -> "the phone's time for the server is ${e.offset} s off"
            else -> e.javaClass.simpleName
        }
    }
}
