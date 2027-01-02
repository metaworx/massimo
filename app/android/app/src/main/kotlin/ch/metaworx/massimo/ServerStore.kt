// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.File
import java.security.cert.X509Certificate
import java.io.IOException
import java.net.URI
import java.security.SecureRandom
import java.time.Instant
import java.time.temporal.ChronoUnit

/**
 * A key of the phone's that Turn off or Forget all could not revoke at its
 * server (AP MobileApp, D57-A): its user and its row at the server, no
 * secret; the next session the app holds there for that user revokes it.
 * [code] is its revoke code (D112-A), "" for none, which the app posts at
 * the next contact; [taken] says the server took it (`204`), the entry
 * kept, hidden from the page, until the next session there for that user
 * checks it. [refused] marks a key whose own revoke the server refused
 * (`401`, AP MobileApp D137-A, D139-A): revoked, ended or given a new secret,
 * which the app cannot tell apart; its texts say what happened and no more (D142-A).
 */
data class KeyLeft(val user: String, val id: Long, val code: String = "", val taken: Boolean = false, val refused: Boolean = false) {
    /** toJson is the key as the connect page sees it, `{user, id}`, with `pending: true` while its code waits and `refused: true` where the server refused it; never the code. */
    fun toJson(): JSONObject = JSONObject().put("user", user).put("id", id).apply {
        if (code.isNotEmpty()) put("pending", true)
        if (refused) put("refused", true)
    }

    /** fileJson is the key as the store keeps it, with its code and whether it was taken. */
    fun fileJson(): JSONObject = JSONObject().put("user", user).put("id", id).apply {
        if (code.isNotEmpty()) put("code", code)
        if (taken) put("taken", true)
        if (refused) put("refused", true)
    }

    /** same reports whether [o] is this key, whatever its code says. */
    fun same(o: KeyLeft): Boolean = user == o.user && id == o.id

    // An entry is its token, whatever its code says: equal where same.
    override fun equals(other: Any?): Boolean = other is KeyLeft && same(other)

    override fun hashCode(): Int = 31 * user.hashCode() + id.hashCode()

    override fun toString(): String = "KeyLeft(user=$user, id=$id, pending=${code.isNotEmpty()}, taken=$taken, refused=$refused)"
}

/**
 * A session of the phone's that the app forgot without the server ending
 * it (AP MobileApp, D70-A): Turn off, Forget all, Sign out, Sign out of
 * all or a session replaced, the server not answering; its user, its row
 * at the server and when it was made ([createdAt], as the server writes
 * it), as the session's last check found them, no secret; the next
 * session the app holds there for that user revokes it, where the row of
 * that id was made then: an id a store rolled back gave again is
 * another's. [code] and [taken] are as [KeyLeft]'s; [leftAt] is when it
 * was left (RFC 3339), for the 30 days a removed server's session code is
 * kept (D116-A).
 */
data class SessionLeft(val user: String, val id: Long, val createdAt: String = "", val code: String = "", val taken: Boolean = false, val leftAt: String = "") {
    /** toJson is the session as the connect page sees it, `{user, id, created_at}`, with `pending: true` while its code waits; never the code. */
    fun toJson(): JSONObject = JSONObject().put("user", user).put("id", id).put("created_at", createdAt).apply { if (code.isNotEmpty()) put("pending", true) }

    /** fileJson is the session as the store keeps it, with its code, whether it was taken, and when it was left. */
    fun fileJson(): JSONObject = JSONObject().put("user", user).put("id", id).put("created_at", createdAt).apply {
        if (code.isNotEmpty()) put("code", code)
        if (taken) put("taken", true)
        if (leftAt.isNotEmpty()) put("left_at", leftAt)
    }

    /** same reports whether [o] is this session, whatever its code says. */
    fun same(o: SessionLeft): Boolean = user == o.user && id == o.id && createdAt == o.createdAt

    // An entry is its token, whatever its code says: equal where same.
    override fun equals(other: Any?): Boolean = other is SessionLeft && same(other)

    override fun hashCode(): Int = listOf(user, id, createdAt).hashCode()

    override fun toString(): String = "SessionLeft(user=$user, id=$id, createdAt=$createdAt, pending=${code.isNotEmpty()}, taken=$taken)"
}

/**
 * The session the app holds at a server, as a check found it (AP
 * MobileApp, D102-A): its user, its row at the server and when it was made,
 * no secret. It is kept in the app's file alone, never given to the page,
 * so that a session the process forgets with its memory, a swipe from the
 * recent apps or Android ending a hidden app, goes into [Server.unended]
 * at the next process's start (SessionKeeper.leaveForgotten), with its
 * revoke [code] (D112-A), so that the next contact ends it. [keyId] is the
 * key it was made from, 0 for none, so that after a restart a session the
 * server ended with its key, or with the key's next session, is not logged
 * out (D100-A).
 */
data class HeldSession(val user: String, val id: Long, val createdAt: String = "", val code: String = "", val keyId: Long = 0) {
    /** fileJson is the session as the store keeps it, `{user, id, created_at, code, key_id}`. */
    fun fileJson(): JSONObject = JSONObject().put("user", user).put("id", id).put("created_at", createdAt).apply {
        if (code.isNotEmpty()) put("code", code)
        if (keyId > 0) put("key_id", keyId)
    }

    /** left is the session as one left valid at the server at [at]. */
    fun left(at: String = ""): SessionLeft = SessionLeft(user, id, createdAt, code, leftAt = at)

    // The session is its token, whose code follows from it.
    override fun equals(other: Any?): Boolean = other is HeldSession && user == other.user && id == other.id && createdAt == other.createdAt

    override fun hashCode(): Int = listOf(user, id, createdAt).hashCode()

    override fun toString(): String = "HeldSession(user=$user, id=$id, createdAt=$createdAt, keyId=$keyId)"
}

/**
 * A server the app keeps (docs/app.md, "A server"); [ask] is when the
 * fingerprint is asked once a login is kept, one of [ASKS]; [start] marks
 * the one server the app opens at its start; [trustedAt] is when its
 * pinned fingerprint was trusted (RFC 3339), "" for none; [unrevoked] are
 * the keys of the phone's left valid there (contract version 4), [unended]
 * its sessions left valid there (version 5); [held] the session the app
 * holds there, once a check learnt its id, kept in the file alone, as is
 * [untraded], the id of the key of a login kept bound that owes the session
 * held a trade for one of its own (AP MobileApp, D166-A, D168-A), its
 * negative where that key can make none in its place (waived), 0 for none.
 * [ca] is the public key of the server's CA once the app pins it, a [Pin]'s
 * form (AP ServerTrust, D1-A), "" for none: [fp] then stays what the app
 * shows and a kept login is bound to, and counts for no connection.
 * [followed] are the origins a redirect led to that the user trusted, each
 * with the certificate's fingerprint trusted there,
 * [certAt] those where a signed answer named a certificate, [newKey] a new CA
 * key followed and not yet told, [moved], kept while the process runs
 * alone, the addresses a redirect of the server's led to (D25-C), [home]
 * the addresses of the box in the home network that the server told the app
 * of (AP ServerTrust, D45-A), and [homeProxy] the reverse proxy's there that
 * it told of (D53-A), both kept in the file alone, and [declined] the
 * public addresses the user answered No to when asked to use one when away
 * from home (D57-B, [PublicOffer]), kept in the file alone as well, and
 * [homeNets] the networks a way at home answered on (NetFacts.keys; AP
 * ServerTrust, D54-D), kept in the file alone too.
 */
data class Server(
    val id: String,
    val name: String,
    val node: String,
    val lan: String,
    val remote: String,
    val fp: String,
    val ask: String,
    val push: Boolean,
    val start: Boolean = false,
    val trustedAt: String = "",
    val unrevoked: List<KeyLeft> = emptyList(),
    val unended: List<SessionLeft> = emptyList(),
    val held: HeldSession? = null,
    val untraded: Long = 0,
    val ca: String = "",
    val followed: Map<String, String> = emptyMap(),
    val certAt: Set<String> = emptySet(),
    val newKey: Boolean = false,
    val moved: Set<String> = emptySet(),
    val learnedCa: String = "",
    val home: List<String> = emptyList(),
    val homeProxy: List<String> = emptyList(),
    val declined: Set<String> = emptySet(),
    val homeNets: List<String> = emptyList(),
) {
    /** pin is what the app trusts of the server beside the system's authorities. */
    val pin: Pin get() = Pin(fp, ca, node, id, followed, certAt, setOf(lan, remote).filterTo(mutableSetOf()) { it.isNotEmpty() }, learnedCa)

    /**
     * otherKey reports whether [now], this server after a trust, has another
     * CA key than it, or none in the pinned one's place: another server's
     * key, which the session held never goes to. A key nobody confirmed
     * counts where another CA takes its place.
     */
    fun otherKey(now: Server?): Boolean =
        ca.isNotEmpty() && now?.ca != ca || learnedCa.isNotEmpty() && !now?.ca.isNullOrEmpty() && now?.ca != learnedCa

    /** otherCa reports whether [fingerprint], a link's CA key, "" for none, is another than the one the app holds of the server, confirmed or learned. */
    fun otherCa(fingerprint: String): Boolean = fingerprint.isNotEmpty() && pin.signer.isNotEmpty() && CaTrust.fingerprintOf(pin.signer) != fingerprint

    /**
     * toJson is the server as the connect page sees it, with the user whose
     * login is kept, [login], or "", the user of the session the app holds
     * and checked, [session], or null (contract version 3), the keys left
     * valid there (version 4), and the sessions, and the id of the kept
     * login's key, [loginKey], 0 for none or not known (version 5); no entry
     * the server took, no code and no `held`, an entry whose code waits
     * `pending: true` (version 6); [opening] is how a tap on the server
     * would open it (`Opening.of`, the `opening` field within version 10),
     * "" for the file's, which has none; [capabilities] is what the checked
     * session may do, an array read only and never kept (`capabilities`, within
     * version 12), absent for a session not checked yet.
     */
    fun toJson(login: String = "", session: String? = null, loginKey: Long = 0, loginBound: Boolean = false, opening: String = "", capabilities: List<String>? = null): JSONObject = JSONObject()
        .put("id", id)
        .put("name", name)
        .put("node", node)
        .put("lan", lan)
        .put("remote", remote)
        .put("fp", fp)
        .put("login", login)
        .put("login_key", if (login.isEmpty()) 0 else loginKey.coerceAtLeast(0))
        .put("login_bound", login.isNotEmpty() && loginBound)
        .put("ask", ask)
        .put("push", push)
        .put("start", start)
        .put("session", session ?: JSONObject.NULL)
        .put("trusted_at", trustedAt)
        .put("unrevoked", JSONArray().apply { unrevoked.filter { !it.taken }.forEach { put(it.toJson()) } })
        .put("unended", JSONArray().apply { unended.filter { !it.taken }.forEach { put(it.toJson()) } })
        .apply {
            if (opening.isNotEmpty()) put("opening", opening)
            if (capabilities != null) put("capabilities", JSONArray(capabilities))
            if (ca.isNotEmpty()) put("ca_fingerprint", CaTrust.fingerprintOf(ca))
            // a CA key nobody confirmed: the page sends nothing held over http://, and names none
            if (learnedCa.isNotEmpty()) put("ca_learned", true)
        }

    /**
     * fileJson is the server as the store keeps it: what the page sees, but
     * the login, its key and the session, which are kept elsewhere, and with
     * the session held, which the page never sees.
     */
    fun fileJson(): JSONObject = toJson().apply {
        remove("login")
        remove("login_key")
        remove("login_bound")
        remove("session")
        remove("ca_fingerprint")
        remove("ca_learned")
        if (ca.isNotEmpty()) put("ca", ca)
        if (learnedCa.isNotEmpty()) put("learned_ca", learnedCa)
        if (followed.isNotEmpty()) put("followed", JSONObject(followed as Map<*, *>))
        if (certAt.isNotEmpty()) put("cert_at", JSONArray(certAt.toList()))
        if (home.isNotEmpty()) put("home", JSONArray(home))
        if (homeProxy.isNotEmpty()) put("home_proxy", JSONArray(homeProxy))
        if (homeNets.isNotEmpty()) put("home_nets", JSONArray(homeNets))
        if (declined.isNotEmpty()) put("declined_remote", JSONArray(declined.toList()))
        if (newKey) put("new_key", true)
        put("unrevoked", JSONArray().apply { unrevoked.forEach { put(it.fileJson()) } })
        put("unended", JSONArray().apply { unended.forEach { put(it.fileJson()) } })
        held?.let { put("held", it.fileJson()) }
        if (untraded != 0L) put("untraded", untraded)
    }

    /** codes are the revoke codes that wait to be posted at the server: its keys' and sessions' left, not taken (D112-A). */
    fun codes(): List<String> = (unrevoked.filter { !it.taken }.map { it.code } + unended.filter { !it.taken }.map { it.code }).filter(RevokeCode::valid).distinct()

    /**
     * has reports whether [url] is one of the server's addresses: its two, one a redirect of theirs led to, or one of the
     * box in the home network that the server told the app of.
     */
    fun has(url: String): Boolean = url.isNotEmpty() && (url == lan || url == remote || url in moved || url in home)

    /**
     * opening is the server's address that [url] is at, where `open` may
     * load [url]: one of its addresses ([has]), alone or with My profile's
     * fragment that marks a key, `#profile?key=<id>` (docs/use/web-account.md, "My
     * profile"), or at one of the pages of the server's ☰ ([PAGES], AP
     * AppPages v1.4, Block 20), or with an invitation's fragment
     * ([Link.opensInvitation], its three forms, contract version 14), at an `https://` address;
     * null for any other URL.
     */
    fun opening(url: String): String? {
        val at = url.indexOf('#')
        val base = if (at < 0) url else url.substring(0, at)
        if (!has(base)) return null
        if (at < 0) return base
        val fragment = url.substring(at + 1)
        // an invitation's code never goes over plain HTTP, where others read along; the phone's own server speaks TLS too
        if (Link.opensInvitation(fragment)) return if (Origins.plain(base)) null else base
        return if (PROFILE_KEY.matches(fragment) || fragment in PAGES) base else null
    }

    companion object {
        /** The choices of when the fingerprint is asked: at each return, at each start, after a logout. */
        const val ASK_RETURN = "return"
        const val ASK_START = "start"
        const val ASK_LOGOUT = "logout"
        val ASKS = setOf(ASK_RETURN, ASK_START, ASK_LOGOUT)

        /**
         * The fragments of the server's ☰ pages, the connect page's ⋯ opens
         * the server at: log, Week programmes, Room settings, Cube settings, System
         * settings, Maintenance, System info, Personal settings (`MENU_ENTRIES` of
         * ui/src/shared/menupages.ts; a Go test holds the lists equal). A
         * server too old for one of them shows its home page instead.
         */
        val PAGES = listOf("log", "programmes", "roomsettings", "cube", "system", "maintenance", "info", "me")

        // My profile's fragment that marks a key (ui/src/profile/index.tsx).
        private val PROFILE_KEY = Regex("""profile\?key=[1-9][0-9]{0,14}""")
    }
}

/**
 * ServerStore keeps the servers, in their order, as a JSON array in one
 * file of the app's own; every change is written at once, through a file
 * beside it renamed over it. One server at most opens at the app's start
 * (D43-A), the first one added until the user chooses; [now] is the time a
 * fingerprint is trusted at.
 */
class ServerStore(private val file: File, private val now: () -> String = { nowUtc() }) : Learnt {
    // The servers that had version 1's switch "Ask for my fingerprint or
    // PIN" on, found by load: their session is forgotten once (takeLegacy).
    private val legacy = mutableSetOf<String>()
    private val servers: MutableList<Server> = load()

    // The addresses redirects led to, by server, while the process runs.
    private val moves = mutableMapOf<String, Set<String>>()

    /** list is the servers, in their order. */
    @Synchronized
    fun list(): List<Server> = servers.map(::withMoves)

    /** get is the server kept under [id], or null. */
    @Synchronized
    fun get(id: String): Server? = servers.firstOrNull { it.id == id }?.let(::withMoves)

    /** atStart is the server the app opens at its start, or null for the list. */
    @Synchronized
    fun atStart(): Server? = servers.firstOrNull { it.start }?.let(::withMoves)

    // withMoves is [s] as the app uses it: with the addresses redirects led to, and without an address told as at home
    // whose origin another server has, saved or led to, so that no server's word takes what the app sends to another.
    private fun withMoves(s: Server): Server {
        val moved = moves[s.id]?.let { s.copy(moved = it) } ?: s
        if (moved.home.isEmpty()) return moved
        val others = servers.filter { it.id != s.id }.flatMap { listOf(it.lan, it.remote) + moves[it.id].orEmpty() }.mapNotNullTo(mutableSetOf(), Origins::of)
        return moved.copy(home = moved.home.filter { Origins.of(it) !in others })
    }

    /**
     * secureOf is the `https://` address of the server that has the address [url] ([Server.has]), null where it has none,
     * and where more than one server has [url]: two sites' home addresses can be the same, and the one's must not be read
     * by the other's clock.
     */
    @Synchronized
    fun secureOf(url: String): String? = list().singleOrNull { it.has(url) }?.let { s -> (listOf(s.lan, s.remote) + s.moved).firstOrNull { !Origins.plain(it) } }

    /**
     * save adds [input] where it has no `id`, giving it one, or replaces the
     * server with its `id`, in place. `fp` and `trusted_at` are kept as
     * [trust] set them, `unrevoked` as [leave] and [revoked] set it,
     * `unended` as [leaveSession] and [ended], `held` as [hold] set it and
     * `untraded` as [untrade] did,
     * all dropped where the node changed: those keys and sessions are
     * another server's; a removed server's of the node it has now are
     * taken back by [Codes.adopt] (AP MobileApp, D117-A). The CA, pinned or
     * learned, and the redirect targets trusted are the node's too, and go
     * where a node that was known changed (AP ServerTrust), which only the
     * take-on ([takingOn]) does for a server with a CA: any other save that
     * changes the node of one refuses and changes nothing, and so does one
     * that would make a second record of the node of a server with a CA (D39-D).
     * `start` true turns it off at every other server; the first server
     * added opens at start whatever it says.
     */
    @Synchronized
    fun save(input: JSONObject, takingOn: Boolean = false, pinCa: String = "", pinFp: String = ""): Server {
        val id = str(input, "id")
        val old = if (id.isEmpty()) null else get(id) ?: throw BridgeException(R.string.err_no_server)
        val lan = address(str(input, "lan"))
        val remote = address(str(input, "remote"))
        if (lan.isEmpty() && remote.isEmpty()) throw BridgeException(R.string.err_no_address)
        var name = str(input, "name").trim().take(MAX_TEXT)
        if (name.isEmpty()) name = URI(lan.ifEmpty { remote }).host
        val node = str(input, "node").trim().take(MAX_TEXT)
        // what the app trusts of a server is its node's: another node is trusted anew (AP ServerTrust, "Another node")
        val sameNode = old != null && (old.node.isEmpty() || old.node == node)
        // another node drops the CA with it: that is the take-on's alone, which the user confirms by the id typed (D39-D)
        if (old != null && !sameNode && !takingOn && old.pin.signer.isNotEmpty()) throw BridgeException(R.string.err_ca_kept, code = CA_KEPT)
        // a node a server with a CA has is not a second record's: the one for it is that server, which Remove and a new Add replace
        if (node.isNotEmpty() && (old == null || old.node != node) && servers.any { it.id != old?.id && it.node == node && it.pin.signer.isNotEmpty() }) {
            throw BridgeException(R.string.err_ca_kept, code = CA_KEPT)
        }
        val s = Server(
            id = old?.id ?: newId(),
            name = name,
            node = node,
            lan = lan,
            remote = remote,
            fp = if (pinCa.isEmpty()) old?.fp ?: "" else pinFp,
            ask = str(input, "ask").takeIf { it in Server.ASKS } ?: old?.ask ?: Server.ASK_START,
            push = input.opt("push") == true,
            start = input.opt("start") == true || (old == null && servers.isEmpty()),
            trustedAt = if (pinCa.isEmpty()) old?.trustedAt ?: "" else now(),
            unrevoked = if (old != null && old.node == node) old.unrevoked else emptyList(),
            unended = if (old != null && old.node == node) old.unended else emptyList(),
            held = if (old != null && old.node == node) old.held else null,
            untraded = if (old != null && old.node == node) old.untraded else 0,
            // the pinned certificate stays, and is trusted anew by its own step; the CA goes with its node
            ca = pinCa.ifEmpty { if (sameNode) old?.ca.orEmpty() else "" },
            followed = if (sameNode) old?.followed.orEmpty() else emptyMap(),
            certAt = if (old != null && old.node == node) old.certAt else emptySet(),
            newKey = sameNode && old?.newKey == true,
            // a key nobody confirmed stays unconfirmed through an edit, and goes with the node it was learned of
            learnedCa = if (old != null && old.node == node) old.learnedCa else "",
            // what the server told of the box's addresses is its node's
            home = if (old != null && old.node == node) old.home else emptyList(),
            homeProxy = if (old != null && old.node == node) old.homeProxy else emptyList(),
            // an address declined is the node's too
            declined = if (old != null && old.node == node) old.declined else emptySet(),
            homeNets = if (old != null && old.node == node) old.homeNets else emptyList(),
        )
        if (old != null && (old.lan != lan || old.remote != remote || !sameNode)) moves.remove(s.id)
        if (s.start) servers.replaceAll { if (it.start && it.id != s.id) it.copy(start = false) else it }
        val at = servers.indexOfFirst { it.id == s.id }
        if (at >= 0) servers[at] = s else servers.add(s)
        write()
        return s
    }

    /**
     * savePinned adds a new server with its CA key [ca] pinned, as one the
     * user confirmed, and the certificate's fingerprint [fp], "" for none, in
     * one write: a record is never there without its pin. null, and nothing
     * changed, where a server of the node is kept already; where the store
     * cannot be written it keeps nothing and throws (AP AppPages v2.2, Block 31).
     */
    @Synchronized
    fun savePinned(input: JSONObject, ca: String, fp: String): Server? {
        val node = str(input, "node")
        if (node.isEmpty() || ca.isEmpty() || str(input, "id").isNotEmpty()) throw BridgeException(R.string.err_bad_call)
        if (servers.any { it.node == node }) return null
        val before = servers.toList()
        return try {
            save(input, pinCa = ca, pinFp = fp)
        } catch (e: IOException) {
            servers.clear()
            servers.addAll(before)
            throw e
        }
    }

    /** remove forgets the server, with its pinned certificate; one not kept is no error. */
    @Synchronized
    fun remove(id: String) {
        moves.remove(id)
        if (servers.removeAll { it.id == id }) write()
    }

    /**
     * trust pins [fp] for the server, in the server's form, and notes when
     * (`trusted_at`). [ca] is the CA to pin with it, where the certificate
     * trusted is one the box's CA signed; "" keeps a CA pinned where the
     * certificate is the one trusted already, and drops it for any other,
     * which the user trusted in its place. [follow] is the origin a redirect
     * led to, "" for none, which the user's trust takes (D25-C): for a server
     * saved before it is kept beside what the app trusts of it, which the
     * address that redirects still shows; with [added] the server is being
     * added, and takes what was trusted at the target. [leaf] is the
     * certificate trusted, where a probe saw it: one a server's pinned CA
     * signed changes nothing, the CA being trusted for it in its dates and
     * never outside them. A server with a CA, pinned or learned, refuses
     * every other trust, and changes nothing (D39-D).
     */
    @Synchronized
    fun trust(id: String, fp: String, ca: String = "", follow: String = "", added: Boolean = false, leaf: X509Certificate? = null) {
        val canonical = Fingerprint.canonical(fp) ?: throw BridgeException(R.string.err_bad_fp)
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0) throw BridgeException(R.string.err_no_server)
        val old = servers[at]
        if (leaf != null && CaTrust.publicKey(old.ca)?.let { CaTrust.signedBy(leaf, it) } == true) return
        // a server with a CA, confirmed or learned, is asked no certificate question: nothing here replaces, drops or adds to
        // its CA or its pin; the ways on are the take-on and Remove with a new Add (AP ServerTrust, D39-D)
        if (old.pin.signer.isNotEmpty()) throw BridgeException(R.string.err_ca_kept, code = CA_KEPT)
        val followed = if (follow.isEmpty()) old.followed else old.followed + (follow to canonical)
        // a CA of the target's is not pinned for a server saved before: the address that redirects shows the pinned
        // certificate, or one the system trusts, which it did not sign
        if (follow.isNotEmpty() && old.ca.isEmpty() && !added) {
            servers[at] = old.copy(followed = followed)
            write()
            return
        }
        val pinned = ca.ifEmpty { if (old.fp == canonical) old.ca else "" }
        servers[at] = old.copy(
            fp = canonical,
            trustedAt = now(),
            ca = pinned,
            followed = followed,
            // the user's trust takes the place of a key nobody confirmed
            learnedCa = "",
            // another server's key, another server's ways of answering
            certAt = if (pinned == old.pin.signer) old.certAt else emptySet(),
            newKey = old.newKey && pinned == old.ca,
        )
        write()
    }

    /**
     * repinPhone pins [ca], the key the add-on's status names, for the entry
     * [id] of the server on this phone, in the place of what was pinned of it:
     * the one exception to a CA that stays (AP MobileApp v2.7, Block 26). False
     * where nothing changed: the key is pinned already, or the entry has no
     * address of the phone's own server.
     */
    @Synchronized
    fun repinPhone(id: String, ca: String): Boolean {
        val s = get(id) ?: return false
        if (s.ca == ca || !(Addresses.phoneServer(s.lan) || Addresses.phoneServer(s.remote))) return false
        change(id) { it.copy(ca = ca, fp = "", learnedCa = "", certAt = emptySet(), newKey = false, trustedAt = now()) }
        return true
    }

    @Synchronized
    override fun pinned(id: String, ca: String) {
        change(id) { if (it.ca.isEmpty()) it.copy(ca = ca, learnedCa = "") else it }
    }

    /**
     * confirm pins the CA key [ca] of the server [id], as one the user
     * confirmed: the key whose fingerprint a link named, which the app proved
     * itself at an address of the link before the server was saved. Only a
     * record of that [node] with nothing pinned (no CA, no certificate, no
     * redirect target) takes it; false where it is not kept.
     */
    @Synchronized
    fun confirm(id: String, node: String, ca: String): Boolean {
        val s = get(id) ?: return false
        if (node.isEmpty() || s.node != node || s.ca.isNotEmpty() || s.fp.isNotEmpty() || s.followed.isNotEmpty()) return false
        change(id) { it.copy(ca = ca, learnedCa = "", trustedAt = now()) }
        return true
    }

    /**
     * pinLinked is [saved], a server just added from a link whose `ca` has the
     * fingerprint [linkCa], as it is after [confirm] took the key [proven]
     * kept for that node and fingerprint (`linkKey`, [Proven.linked]); as it
     * was where the app proved no key, or the record is not one to take it.
     */
    @Synchronized
    fun pinLinked(saved: Server, linkCa: String, proven: Proven): Server {
        val key = proven.linkedKey(saved.node, linkCa) ?: return saved
        return if (confirm(saved.id, saved.node, key)) get(saved.id) ?: saved else saved
    }

    /**
     * saveLinked saves a new server added by a link whose `ca` has the
     * fingerprint [linkCa], and pins the key [proven] kept for its node and
     * that fingerprint, as one step of the store: the check, the save and the
     * pin cannot be separated by another save. [input] must name no `id`,
     * must have a node that no record has (a node is one record's, D39-D),
     * and the app must have proved the key (`linkKey`); anything else throws
     * [BridgeException] `err_bad_call` and saves nothing, as does a record
     * that cannot take the key, which is then not left behind.
     */
    @Synchronized
    fun saveLinked(input: JSONObject, linkCa: String, proven: Proven): Server {
        val node = str(input, "node").trim().take(MAX_TEXT)
        if (str(input, "id").isNotEmpty() || node.isEmpty() || servers.any { it.node == node } || proven.linkedKey(node, linkCa) == null) {
            throw BridgeException(R.string.err_bad_call)
        }
        val saved = save(input)
        val pinned = pinLinked(saved, linkCa, proven)
        if (pinned.ca.isEmpty()) {
            remove(saved.id)
            throw BridgeException(R.string.err_bad_call)
        }
        proven.unlink(node, linkCa)
        return pinned
    }

    @Synchronized
    override fun learned(id: String, node: String, base: String, ca: String): Boolean {
        // compared and set in one step: the record may have been changed while the address was asked
        val s = get(id) ?: return false
        if (s.node != node || (base != s.lan && base != s.remote)) return false
        // only where nothing is pinned of the server: a CA beside a pinned certificate could ask the user again and again
        if (s.ca.isNotEmpty() || s.fp.isNotEmpty() || s.followed.isNotEmpty()) return false
        if (s.learnedCa.isEmpty()) change(id) { it.copy(learnedCa = ca) }
        return get(id)?.learnedCa == ca
    }

    @Synchronized
    override fun newKey(id: String, ca: String) {
        change(id) { if (it.ca == ca) it else it.copy(ca = ca, newKey = true) }
    }

    /** toldNewKey notes that the user was told of the server's new key. */
    @Synchronized
    fun toldNewKey(id: String) {
        change(id) { it.copy(newKey = false) }
    }

    /**
     * home keeps the addresses in the home network that the server told of
     * over a session held there: the [box]'s, those the app may load, and the
     * reverse [proxy]'s, which the app only dials, so without a path; both
     * `https://` addresses in the server's form, six of each at most.
     * Nothing is kept of a server whose node is no longer [node].
     */
    @Synchronized
    fun home(id: String, node: String, box: List<String>, proxy: List<String> = emptyList()) {
        fun valid(told: List<String>) = told.mapNotNull { u -> runCatching { address(u) }.getOrNull()?.takeIf { it.startsWith("https://") } }
            .distinct().take(MAX_HOME)
        val dialled = valid(proxy).filter { runCatching { URI(it).rawPath.orEmpty() in setOf("", "/") }.getOrDefault(false) }
        change(id) { if (it.node == node) it.copy(home = valid(box), homeProxy = dialled) else it }
    }

    /**
     * homeNet keeps [keys], the ranges and gateways of a network a way at home answered on (NetFacts.keys), the newest
     * last, at most [MAX_NETS]: one seen again is the newest, so that the network of every day is not the first to go.
     * Nothing of a server whose node is no longer [node].
     */
    @Synchronized
    fun homeNet(id: String, node: String, keys: List<String>) {
        if (servers.none { it.id == id && it.node == node }) return
        // change writes nothing where the order stays as it is
        change(id) { it.copy(homeNets = (it.homeNets - keys.toSet() + keys).takeLast(MAX_NETS)) }
    }

    /**
     * decline notes that the user answered No to the public [address] offered for the server [id] ([PublicOffer], D57-B),
     * of whose origin none is offered again: another path of the same host is the same answer. A No to an origin noted
     * already makes it the newest; at most [MAX_HOME] are kept, the newest, and none of a server not kept.
     */
    @Synchronized
    fun decline(id: String, address: String) {
        val a = runCatching { address(address) }.getOrNull()?.takeIf { it.startsWith("https://") } ?: return
        val origin = Origins.of(a) ?: return
        change(id) { s -> s.copy(declined = (s.declined.filter { Origins.of(it) != origin } + a).takeLast(MAX_HOME).toSet()) }
    }

    /**
     * setRemote saves [address] as the public address of the server [id] where it is still kept, has no `remote` address
     * and is of the [node] given, and reports whether it wrote; otherwise it changes nothing. The address passes [address]'s
     * check, which refuses with a [BridgeException]; a way taken to the server's old addresses is the caller's to drop.
     */
    @Synchronized
    fun setRemote(id: String, node: String, address: String): Boolean {
        val s = servers.firstOrNull { it.id == id } ?: return false
        if (s.remote.isNotEmpty() || s.node != node) return false
        val remote = address(address)
        if (remote.isEmpty()) return false
        moves.remove(id)
        change(id) { it.copy(remote = remote) }
        return true
    }

    @Synchronized
    override fun answeredCert(id: String, origin: String) {
        change(id) { it.copy(certAt = it.certAt + origin) }
    }

    /**
     * moved keeps the address [to] that a redirect of [from], one of the
     * server's, led to: for this run beside the saved ones, and where
     * [permanent] in [from]'s place (D25-C).
     */
    @Synchronized
    override fun moved(id: String, from: String, to: String, permanent: Boolean) {
        val s = servers.firstOrNull { it.id == id } ?: return
        if (from != s.lan && from != s.remote) return
        val target = try {
            address(to)
        } catch (e: BridgeException) {
            return
        }
        moves[id] = (moves[id] ?: emptySet()) + target
        if (permanent) change(id) { it.copy(lan = if (it.lan == from) target else it.lan, remote = if (it.remote == from) target else it.remote) }
    }

    // change writes the server [id] as [to] makes it, where it differs.
    private fun change(id: String, to: (Server) -> Server) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0) return
        val next = to(servers[at])
        if (next == servers[at]) return
        servers[at] = next
        write()
    }

    /**
     * leave notes the key [keyId] of [user]'s as left valid on the server
     * [id] (KeysLeft), with its revoke [code] where the app has one, and
     * reports whether it is noted now: a key noted already is, once, and
     * takes the code where it had none; a key without an id, or of a server
     * not kept, is not. [refused] marks a key whose own revoke the server
     * refused (D139-A): a mark once made is never lost by a later note.
     */
    @Synchronized
    fun leave(id: String, user: String, keyId: Long, code: String = "", refused: Boolean = false): Boolean {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || keyId <= 0 || user.isEmpty()) return false
        val had = servers[at].unrevoked.firstOrNull { it.user == user && it.id == keyId }
        val key = KeyLeft(user, keyId, code.takeIf(RevokeCode::valid) ?: "", refused = refused || had?.refused == true)
        if (had != null && (had.code.isNotEmpty() || had.taken || key.code.isEmpty())) {
            if (had.refused == key.refused) return true
            servers[at] = servers[at].copy(unrevoked = servers[at].unrevoked.map { if (it.same(had)) it.copy(refused = true) else it })
            write()
            return true
        }
        servers[at] = servers[at].copy(unrevoked = servers[at].unrevoked.filter { !it.same(key) } + key)
        write()
        return true
    }

    /** revoked drops [keys] from the keys left on the server [id], revoked at last or gone there. */
    @Synchronized
    fun revoked(id: String, keys: Collection<KeyLeft>) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || keys.isEmpty()) return
        val rest = servers[at].unrevoked.filter { k -> keys.none { it.same(k) } }
        if (rest.size == servers[at].unrevoked.size) return
        servers[at] = servers[at].copy(unrevoked = rest)
        write()
    }

    /**
     * refuse marks [keys] of the server [id] as refused (D145-A): a key whose code the server took and whose key lives
     * still, which the app asks about as one the server refused. Its code is of no use against a new secret, and goes.
     */
    @Synchronized
    fun refuse(id: String, keys: Collection<KeyLeft>) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || keys.isEmpty()) return
        val marked = servers[at].unrevoked.map { k -> if (keys.any { it.same(k) }) k.copy(code = "", taken = false, refused = true) else k }
        // KeyLeft's equality is its user and id alone, so the files' lines are compared
        if (marked.map { it.fileJson().toString() } == servers[at].unrevoked.map { it.fileJson().toString() }) return
        servers[at] = servers[at].copy(unrevoked = marked)
        write()
    }

    /**
     * leaveSession notes the session [sessionId] of [user]'s, made at
     * [createdAt], as left valid on the server [id] (D70-A), with its revoke
     * [code] where the app has one, and reports whether it is noted now: a
     * session noted already is, once, and takes the code where it had none;
     * one without an id, or of a server not kept, is not.
     */
    @Synchronized
    fun leaveSession(id: String, user: String, sessionId: Long, createdAt: String = "", code: String = ""): Boolean {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || sessionId <= 0 || user.isEmpty()) return false
        val left = SessionLeft(user, sessionId, createdAt, code.takeIf(RevokeCode::valid) ?: "", leftAt = now())
        val had = servers[at].unended.firstOrNull { it.same(left) }
        if (had != null && (had.code.isNotEmpty() || had.taken || left.code.isEmpty())) return true
        servers[at] = servers[at].copy(unended = servers[at].unended.filter { !it.same(left) } + left)
        write()
        return true
    }

    /** ended drops [sessions] from the sessions left on the server [id], revoked at last or gone there. */
    @Synchronized
    fun ended(id: String, sessions: Collection<SessionLeft>) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || sessions.isEmpty()) return
        val rest = servers[at].unended.filter { x -> sessions.none { it.same(x) } }
        if (rest.size == servers[at].unended.size) return
        servers[at] = servers[at].copy(unended = rest)
        write()
    }

    /**
     * takeBack takes a removed server's revoke [codes] into the server [id],
     * which has its node (AP MobileApp, D117-A): each a key or a session
     * left there, with its user, id, `created_at` and code, as [leave] and
     * [leaveSession] note them, an entry noted already keeping itself and
     * taking the code where it had none and was not taken; a code without a
     * user or id is passed over ([GoneCode.takeable]). It reports whether
     * the server is kept, the codes then in its entry, written; false for a
     * server not kept. A write that fails leaves the entry as it was, and
     * throws.
     */
    @Synchronized
    fun takeBack(id: String, codes: List<GoneCode>): Boolean {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0) return false
        val before = servers[at]
        var keys = before.unrevoked
        var sessions = before.unended
        for (c in codes) {
            if (!c.takeable() || !RevokeCode.valid(c.code)) continue
            if (c.session) {
                val left = SessionLeft(c.user, c.id, c.createdAt, c.code, leftAt = c.leftAt)
                val had = sessions.firstOrNull { it.same(left) }
                sessions = when {
                    had == null -> sessions + left
                    had.code.isNotEmpty() || had.taken -> sessions
                    else -> sessions.map { if (it.same(left)) it.copy(code = c.code, leftAt = it.leftAt.ifEmpty { c.leftAt }) else it }
                }
            } else {
                val key = KeyLeft(c.user, c.id, c.code)
                val had = keys.firstOrNull { it.same(key) }
                keys = when {
                    had == null -> keys + key
                    had.code.isNotEmpty() || had.taken -> keys
                    else -> keys.map { if (it.same(key)) it.copy(code = c.code) else it }
                }
            }
        }
        // compared entry by entry with what each says of its code, since an entry equals another by its token alone
        val same = keys.map { it.fileJson().toString() } == before.unrevoked.map { it.fileJson().toString() } &&
            sessions.map { it.fileJson().toString() } == before.unended.map { it.fileJson().toString() }
        if (same) return true
        servers[at] = before.copy(unrevoked = keys, unended = sessions)
        try {
            write()
        } catch (e: IOException) {
            servers[at] = before
            throw e
        }
        return true
    }

    /**
     * took marks the key or session left on the server [id] whose revoke
     * code is [code] as taken by the server (`204`), its code dropped: its
     * line goes from the page, and the next session there for its user
     * checks it (KeysLeft.revoke). It reports whether one was marked.
     */
    @Synchronized
    fun took(id: String, code: String): Boolean = withCode(id, code) { it.copy(code = "", taken = true) }

    /**
     * dropCode drops the revoke code [code] of the key or session left on
     * the server [id], the entry staying as before codes: a server that
     * takes no codes, or a code it found malformed.
     */
    @Synchronized
    fun dropCode(id: String, code: String): Boolean = withCode(id, code) { it.copy(code = "") }

    // withCode changes the entries of the server [id] whose code is [code] by
    // [key] and [session] alike, and writes the file where one changed.
    private fun withCode(id: String, code: String, change: (Pending) -> Pending): Boolean {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || code.isEmpty()) return false
        val s = servers[at]
        var changed = false
        val keys = s.unrevoked.map { k ->
            if (k.code != code) return@map k
            changed = true
            change(Pending(k.code, k.taken)).let { p -> k.copy(code = p.code, taken = p.taken) }
        }
        val sessions = s.unended.map { x ->
            if (x.code != code) return@map x
            changed = true
            change(Pending(x.code, x.taken)).let { p -> x.copy(code = p.code, taken = p.taken) }
        }
        if (!changed) return false
        servers[at] = s.copy(unrevoked = keys, unended = sessions)
        write()
        return true
    }

    // Pending is what an entry left says of its code.
    private data class Pending(val code: String, val taken: Boolean)

    /**
     * hold records [held] as the session the app holds at the server [id]
     * (D102-A), in place of one recorded before; nothing for a server not
     * kept.
     */
    @Synchronized
    fun hold(id: String, held: HeldSession) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || held.id <= 0 || held.user.isEmpty()) return
        val had = servers[at].held
        if (had != null && had == held && had.code == held.code && had.keyId == held.keyId) return
        servers[at] = servers[at].copy(held = held)
        write()
    }

    /**
     * unhold clears the session recorded as held at the server [id]: it
     * ended, went into `unended`, or was replaced; with [sessionId] only
     * where the record is that session's, so that a record of the next one
     * stays.
     */
    @Synchronized
    fun unhold(id: String, sessionId: Long = 0) {
        val at = servers.indexOfFirst { it.id == id }
        val had = if (at < 0) null else servers[at].held
        if (had == null || sessionId > 0 && had.id != sessionId) return
        servers[at] = servers[at].copy(held = null)
        write()
    }

    /**
     * untrade notes at the server [id] that the session the app holds there
     * is owed a trade for one of the key [keyId], a login's kept bound
     * (AP MobileApp, D166-A, D168-A): a session not of that key, till one of
     * the key replaces it; the key's id negative waives it, the key making
     * none in its place; 0 clears the note. [Sessions] sets it as each
     * session comes to be held, is checked or opened, and clears it as one
     * is forgotten. Nothing for a server not kept.
     */
    @Synchronized
    fun untrade(id: String, keyId: Long) {
        val at = servers.indexOfFirst { it.id == id }
        if (at < 0 || servers[at].untraded == keyId) return
        servers[at] = servers[at].copy(untraded = keyId)
        write()
    }

    /**
     * leaveHeld moves the session recorded as held at each server into its
     * `unended` where [holds] says the app holds it no more (D102-A): at a
     * new process's start, the sessions kept in memory gone with the last,
     * and at Exit; a session the app still holds, sealed, stays recorded.
     * A note that the session held is owed a trade ([untrade]) goes with it.
     */
    @Synchronized
    fun leaveHeld(holds: (Server) -> Boolean) {
        var changed = false
        servers.replaceAll { s ->
            val h = s.held
            if (h == null && s.untraded == 0L || holds(s)) return@replaceAll s
            changed = true
            if (h == null) return@replaceAll s.copy(untraded = 0)
            val left = h.left(now())
            s.copy(held = null, untraded = 0, unended = if (s.unended.any { it.same(left) }) s.unended else s.unended + left)
        }
        if (changed) write()
    }

    /**
     * takeLegacy is the ids of the servers that had version 1's switch on,
     * once: their sessions were kept behind a prompt the app no longer
     * asks, so the caller forgets them, and the file is written without
     * the switch.
     */
    @Synchronized
    fun takeLegacy(): Set<String> {
        if (legacy.isEmpty()) return emptySet()
        val ids = legacy.toSet()
        legacy.clear()
        write()
        return ids
    }

    private fun load(): MutableList<Server> {
        if (!file.isFile) return mutableListOf()
        return try {
            val a = JSONArray(file.readText())
            MutableList(a.length()) { i ->
                val o = a.getJSONObject(i)
                if (o.opt("biometric") == true) legacy.add(str(o, "id"))
                Server(
                    id = str(o, "id"),
                    name = str(o, "name"),
                    node = str(o, "node"),
                    lan = str(o, "lan"),
                    remote = str(o, "remote"),
                    fp = str(o, "fp"),
                    ask = str(o, "ask").takeIf { it in Server.ASKS } ?: Server.ASK_START,
                    push = o.opt("push") == true,
                    start = o.opt("start") == true,
                    trustedAt = str(o, "trusted_at"),
                    unrevoked = keysLeft(o.optJSONArray("unrevoked")),
                    unended = sessionsLeft(o.optJSONArray("unended")),
                    held = heldOf(o.optJSONObject("held")),
                    untraded = o.optLong("untraded"),
                    ca = CaTrust.canonical(str(o, "ca")) ?: "",
                    followed = pairs(o.optJSONObject("followed")),
                    certAt = strings(o.optJSONArray("cert_at")),
                    home = strings(o.optJSONArray("home")).toList(),
                    homeProxy = strings(o.optJSONArray("home_proxy")).toList(),
                    declined = strings(o.optJSONArray("declined_remote")),
                    homeNets = strings(o.optJSONArray("home_nets")).toList(),
                    newKey = o.optBoolean("new_key"),
                    learnedCa = if (str(o, "ca").isEmpty()) CaTrust.canonical(str(o, "learned_ca")) ?: "" else "",
                )
            }.filter { it.id.isNotEmpty() }.let(::oneAtStart).toMutableList()
        } catch (e: JSONException) {
            // A file the app cannot read is kept for a look, not lost.
            file.renameTo(File(file.path + ".bad"))
            mutableListOf()
        } catch (e: IOException) {
            mutableListOf()
        }
    }

    private fun write() {
        val a = JSONArray()
        servers.forEach { a.put(it.fileJson()) }
        val tmp = File(file.path + ".new")
        tmp.writeText(a.toString())
        if (!tmp.renameTo(file)) throw IOException("cannot replace ${file.name}")
    }

    companion object {
        const val MAX_TEXT = 200
        private const val MAX_HOME = 6

        /** MAX_NETS is how many ranges with their gateway are remembered of a server (D54-D). */
        const val MAX_NETS = 12

        /** CA_KEPT is the code of a refusal to change what the app trusts of a server with a CA (docs/app.md, `trust`; D39-D). */
        const val CA_KEPT = "ca_kept"
        private val random = SecureRandom()

        /** nowUtc is the time now as `trusted_at` writes it: RFC 3339 in UTC, to the second. */
        fun nowUtc(): String = Instant.now().truncatedTo(ChronoUnit.SECONDS).toString()

        private fun strings(a: JSONArray?): Set<String> =
            if (a == null) emptySet() else (0 until a.length()).mapNotNull { (a.opt(it) as? String)?.takeIf(String::isNotEmpty) }.toSet()

        private fun pairs(o: JSONObject?): Map<String, String> =
            if (o == null) emptyMap() else o.keys().asSequence().mapNotNull { k -> Fingerprint.canonical(str(o, k))?.let { k to it } }.toMap()

        // keysLeft reads a server's keys left, each {user, id}, leaving out
        // what is not one.
        private fun keysLeft(a: JSONArray?): List<KeyLeft> {
            if (a == null) return emptyList()
            return (0 until a.length()).mapNotNull { i ->
                val o = a.optJSONObject(i) ?: return@mapNotNull null
                KeyLeft(str(o, "user"), o.optLong("id"), str(o, "code").takeIf(RevokeCode::valid) ?: "", o.optBoolean("taken"), o.optBoolean("refused"))
                    .takeIf { it.user.isNotEmpty() && it.id > 0 }
            }.distinctBy { it.user to it.id }
        }

        // sessionsLeft reads a server's sessions left, each {user, id},
        // leaving out what is not one.
        private fun sessionsLeft(a: JSONArray?): List<SessionLeft> {
            if (a == null) return emptyList()
            return (0 until a.length()).mapNotNull { i ->
                val o = a.optJSONObject(i) ?: return@mapNotNull null
                SessionLeft(str(o, "user"), o.optLong("id"), str(o, "created_at"), str(o, "code").takeIf(RevokeCode::valid) ?: "", o.optBoolean("taken"), str(o, "left_at"))
                    .takeIf { it.user.isNotEmpty() && it.id > 0 }
            }.distinctBy { Triple(it.user, it.id, it.createdAt) }
        }

        // heldOf reads a server's session held, {user, id, created_at, code, key_id}, null
        // for none or what is not one.
        private fun heldOf(o: JSONObject?): HeldSession? {
            if (o == null) return null
            return HeldSession(str(o, "user"), o.optLong("id"), str(o, "created_at"), str(o, "code").takeIf(RevokeCode::valid) ?: "", o.optLong("key_id").coerceAtLeast(0))
                .takeIf { it.user.isNotEmpty() && it.id > 0 }
        }

        // oneAtStart keeps the first server marked to open at start, and no other.
        private fun oneAtStart(list: List<Server>): List<Server> {
            val first = list.indexOfFirst { it.start }
            return list.mapIndexed { i, s -> if (s.start && i != first) s.copy(start = false) else s }
        }

        /** str is the string at [key], or "" where there is none or it is not a string. */
        fun str(o: JSONObject, key: String): String = o.opt(key) as? String ?: ""

        /**
         * address checks a server's address: "" for none, else an http or
         * https URL with a host and a path ending in `/`, no user, query or
         * fragment, and not the app's own origin.
         */
        fun address(url: String): String {
            val s = url.trim()
            if (s.isEmpty()) return ""
            val bad = BridgeException(R.string.err_bad_address, s)
            val u = try {
                URI(s)
            } catch (e: java.net.URISyntaxException) {
                throw bad
            }
            val origin = Origins.of(s) ?: throw bad
            if (origin == Origins.APP || u.rawUserInfo != null || u.rawQuery != null || u.rawFragment != null) throw bad
            if (!u.rawPath.orEmpty().endsWith("/")) throw bad
            return s
        }

        private fun newId(): String {
            val b = ByteArray(12)
            random.nextBytes(b)
            return b.joinToString("") { (it.toInt() and 0xff).toString(16).padStart(2, '0') }
        }
    }
}
