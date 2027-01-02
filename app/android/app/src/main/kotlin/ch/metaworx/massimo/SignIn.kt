// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URI
import java.security.MessageDigest
import java.security.SecureRandom
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.Date
import java.util.concurrent.TimeUnit
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec
import kotlin.concurrent.thread

/**
 * SignIn is the sign-in at a server the app trusts nothing of yet, by which
 * the user's password confirms the server's CA (AP AppPages v2.2, Block 31,
 * D55-A; docs/app.md, "The password confirms the server"). The connect page
 * runs OPAQUE and hands over KE1 and KE3; this class compares and pins, and no
 * argument of the page's names a key to pin.
 *
 * KE3, and nothing made from it, leaves the phone before all of this holds, in
 * this order: the server's `check` is the one of the CA key of the handshake
 * that carried its answer (or of the key `linkKey` proved at this address); its
 * `node_id` is the one announced or linked and the one `/healthz` gives over
 * the pin; no server of that node is kept; and the server is saved with its
 * pin. KE3 then goes over that pin alone.
 *
 * One sign-in at a time. Its handle is good once, for [TTL_S] seconds. Every
 * end of one that was started, short of the finish's request, sends the server
 * [NO_KE3], which lets the address go and opens nothing; no outcome waits for
 * that longer than [DROP_WAIT_MS], so that the server cannot hold back what
 * the user is told of it. Every failure before
 * the check has passed is one of the fixed codes here, never the server's
 * words; nothing of KE1, KE3 or the check is logged or put into one.
 */
class SignIn(
    private val api: ServerApi,
    private val servers: ServerStore,
    private val sessions: Sessions,
    private val proven: Proven,
    private val now: () -> Date = { Date() },
    private val nanos: () -> Long = System::nanoTime,
    // the CA key pinned at the phone's own server ([PhonePin.key]) by the address, "" for none; null for another address
    private val phoneCa: (base: String) -> String? = { null },
) {
    /** Started is what the page gets of a start: the [handle] for the rest, and the server's [ke2] and [ksf] for OPAQUE. */
    class Started(val handle: String, val ke2: String, val ksf: String)

    /**
     * Done is the end of a sign-in at [server], at the address [url]: the [user]
     * signed in, or the pending second [step]; both null where the server is
     * saved but the sign-in failed.
     */
    class Done(val server: Server, val url: String, val user: String? = null, val step: JSONObject? = null)

    private class Pending(
        val handle: String,
        val base: String,
        val user: String,
        val login: String,
        val ke2: String,
        val ksf: String,
        val node: String, // announced or linked, "" for none
        val nodeId: String, // the answer's
        val check: String, // the answer's
        val pin: Pin, // the CA key the check is of: what the start was trusted by, and the drop is
        val leafFp: String, // the leaf's, where the box CA signed it
        val linkCa: String, // "" but for the key linkKey proved
        val began: Long,
    )

    private val lock = Any()
    private var slot: Pending? = null
    private var generation = 0 // raised as the page goes: what began before is nobody's
    private var starting = -1 // the generation of the start under way

    /**
     * start sends [user]'s name and [ke1] to the `https://` address [url], only
     * where the server shows a box CA that signed its certificate (that of the
     * fingerprint [linkCa], where one is given), or where `linkKey` proved the
     * key of [linkCa] for [node] at this very address. [node] is the server's id
     * as announced or linked, "" for none.
     */
    fun start(url: String, user: String, ke1: String, node: String, linkCa: String): Started {
        val base = ServerStore.address(url)
        if (Origins.plain(base)) throw BridgeException(R.string.err_bad_call)
        val wait = DropWait()
        val mine: Int
        val late: Pending?
        synchronized(lock) {
            late = slot
            if (starting == generation || (late != null && !expired(late))) throw told(BUSY)
            slot = null
            mine = generation
            starting = mine
        }
        try {
            late?.let { forfeit(it, wait) }
            val p = try {
                opened(base, user, ke1, node, linkCa, wait)
            } catch (e: Exception) {
                throw fault(e)
            }
            val kept = synchronized(lock) { (generation == mine).also { if (it) slot = p } }
            if (!kept) {
                forfeit(p, wait)
                throw told(EXPIRED)
            }
            return Started(p.handle, p.ke2, p.ksf)
        } finally {
            synchronized(lock) { if (starting == mine) starting = -1 }
        }
    }

    /**
     * finish takes [ke3], which the page made once the password opened KE2,
     * and, where the order above holds, saves the server as [name] with the
     * address signed in at and the link's [addresses], pinned, and signs in.
     */
    fun finish(handle: String, ke3: String, name: String, addresses: List<String>): Done {
        val p = take(handle) ?: throw told(EXPIRED)
        val server = try {
            checked(p, ke3)
            save(p, name, addresses)
        } catch (e: Exception) {
            forfeit(p, DropWait())
            throw fault(e)
        }
        return try {
            // over the saved record's pin alone
            signedIn(server, p.base, api.loginFinish(p.base, server.pin, p.login, ke3), p.user)
        } catch (e: Exception) {
            Done(server, p.base) // saved and pinned stays; the server's page signs in
        }
    }

    /** second answers the pending step [pending] of a sign-in at [s] with [code], at [url], over the server's pin; it throws as [ServerApi] does. */
    fun second(s: Server, url: String, pending: String, code: String): Done = signedIn(s, url, api.loginSecond(url, s.pin, pending, code), "")

    /** drop ends the sign-in of [handle], where it still is one; it never fails. */
    fun drop(handle: String) {
        take(handle)?.let { forfeit(it, DropWait()) }
    }

    /**
     * dropAll forgets the sign-in under way at once, the page that began it
     * gone or loaded anew, a start still on its way included, and answers what
     * then tells the server, to run off the main thread.
     */
    fun dropAll(): () -> Unit {
        val p = synchronized(lock) {
            generation++
            slot.also { slot = null }
        }
        return { p?.let { forfeit(it, DropWait()) } }
    }

    private fun take(handle: String): Pending? = synchronized(lock) { slot?.takeIf { it.handle == handle }?.also { slot = null } }

    private fun expired(p: Pending) = nanos() - p.began >= TimeUnit.SECONDS.toNanos(TTL_S)

    // forfeit sends the KE3 no password makes, over the trust of the start; whatever comes of it. The request runs on a
    // thread of its own, which holds nothing, and is waited for only as far as [wait] has time left.
    private fun forfeit(p: Pending, wait: DropWait) = forfeit(p.base, p.pin, p.login, wait)

    private fun forfeit(base: String, pin: Pin, login: String, wait: DropWait) {
        wait.on(thread(isDaemon = true, name = "sign-in-drop") { runCatching { api.loginFinish(base, pin, login, NO_KE3) } })
    }

    // DropWait is what one outcome has left to wait for its drops, [DROP_WAIT_MS] in all.
    private class DropWait {
        private var left = TimeUnit.MILLISECONDS.toNanos(DROP_WAIT_MS)

        fun on(drop: Thread) {
            if (left <= 0) return
            val began = System.nanoTime()
            TimeUnit.NANOSECONDS.timedJoin(drop, left)
            left -= System.nanoTime() - began
        }
    }

    // opened makes the first contact and keeps what the finish judges; nothing of the answer but KE2 and ksf leaves it
    private fun opened(base: String, user: String, ke1: String, node: String, linkCa: String, wait: DropWait): Pending {
        val began = nanos()
        // the phone's own server is trusted by the key the add-on names alone, never by what its handshake shows
        val own = phoneCa(base)
        if (own != null) {
            if (own.isEmpty()) throw told(UNREACHED)
            if (linkCa.isNotEmpty() && CaTrust.fingerprintOf(own) != linkCa) throw told(CA_OTHER)
        }
        val linked = if (own != null || linkCa.isEmpty()) null else proven.linkedAt(node, linkCa, base)
        val answer: JSONObject
        val ca: String
        var leafFp = ""
        if (own != null) {
            ca = own
            answer = api.loginStart(base, Pin(ca = ca, node = node), user, ke1)
        } else if (linked != null) {
            ca = linked
            answer = api.loginStart(base, Pin(ca = ca, node = node), user, ke1)
        } else {
            val box = BoxCheck(linkCa)
            val got = try {
                api.firstLoginStart(base, user, ke1, box::accept)
            } catch (e: IOException) {
                // why the handshake was refused, where none passed
                throw box.why?.takeIf { box.key == null } ?: e
            }
            answer = got.first
            ca = Base64.getEncoder().encodeToString(box.key ?: throw told(UNREACHED))
            leafFp = Fingerprint.of(got.second.first().encoded)
        }
        val pin = Pin(ca = ca, node = node)
        val login = ServerStore.str(answer, "login")
        val ke2 = ServerStore.str(answer, "ke2")
        val ksf = ServerStore.str(answer, "ksf")
        // the two the page gets before anything is checked: their forms only, so that they carry no words of the server's
        if (login.isEmpty() || !KE2.matches(ke2) || !KSF.matches(ksf)) {
            if (login.isNotEmpty()) forfeit(base, pin, login, wait)
            throw told(UNREACHED)
        }
        return Pending(
            handle = Base64.getUrlEncoder().withoutPadding().encodeToString(ByteArray(HANDLE).also(random::nextBytes)),
            base = base, user = user, login = login, ke2 = ke2, ksf = ksf, node = node,
            nodeId = ServerStore.str(answer, "node_id"), check = ServerStore.str(answer, "check"), pin = pin, leafFp = leafFp,
            linkCa = if (linked != null) linkCa else "", began = began,
        )
    }

    // BoxCheck judges the first contact's handshake: a box CA that signed the certificate, within its dates, and the
    // link's where it names one; every handshake of the request shows the same key.
    private inner class BoxCheck(private val linkCa: String) {
        var key: ByteArray? = null
            private set
        var why: Exception? = null
            private set

        fun accept(chain: Array<X509Certificate>) {
            val at = now()
            val leaf = chain.first()
            if (!CaTrust.inDates(leaf, at)) {
                val (from, until, clock) = Prober.dates(leaf, at)
                refuse(BridgeException(R.string.err_cert_dates, from, until, clock, code = CERT_DATES))
            }
            val spki = CaTrust.boxCa(chain, at)?.publicKey?.encoded ?: refuse(told(NO_BOX_CA))
            if (linkCa.isNotEmpty() && CaTrust.keyFingerprint(spki) != linkCa) refuse(told(CA_OTHER))
            if (key?.contentEquals(spki) == false) refuse(told(CA_OTHER))
            key = spki
        }

        private fun refuse(e: Exception): Nothing {
            why = e
            throw CertificateException("refused before anything is sent")
        }
    }

    // checked is the order up to the save: it throws where any of it does not hold.
    private fun checked(p: Pending, ke3: String) {
        if (expired(p)) throw told(EXPIRED)
        val key = try {
            Base64.getUrlDecoder().decode(ke3)
        } catch (e: IllegalArgumentException) {
            null
        }
        if (key?.size != KE3) throw BridgeException(R.string.err_bad_call)
        if (p.check.isEmpty() || p.nodeId.isEmpty()) throw told(CHECK_FAILED) // absent is wrong
        // constant in time, the answer's text against the one of the key of the trust above
        if (!MessageDigest.isEqual(serverCheck(key, p.nodeId, p.pin.ca).toByteArray(), p.check.toByteArray())) throw told(CHECK_FAILED)
        if (!Link.nodes.matches(p.nodeId) || (p.node.isNotEmpty() && p.nodeId != p.node)) throw told(OTHER_SERVER)
        if (api.node(p.base, p.pin.copy(node = p.nodeId)) != p.nodeId) throw told(OTHER_SERVER)
    }

    // save keeps the server with its pin, the address signed in at and then the link's, each in its empty slot
    private fun save(p: Pending, name: String, addresses: List<String>): Server {
        val at = mutableMapOf("lan" to "", "remote" to "")
        for (url in listOf(p.base) + addresses) {
            val a = runCatching { ServerStore.address(url) }.getOrNull()?.takeUnless(Origins::plain) ?: continue
            val where = if (Origins.isPrivateHost(URI(a).host.orEmpty())) "lan" else "remote"
            if (at[where].isNullOrEmpty()) at[where] = a
        }
        val input = JSONObject().put("name", name).put("node", p.nodeId).put("lan", at["lan"]).put("remote", at["remote"])
        val saved = try {
            servers.savePinned(input, p.pin.ca, p.leafFp)
        } catch (e: IOException) {
            // the phone's own reason, after the check has passed: the page says "Not saved: {error}"
            throw Told(e.message ?: SAVE_FAILED, SAVE_FAILED)
        } ?: throw Told(LISTED, LISTED, JSONObject().put("id", servers.list().firstOrNull { it.node == p.nodeId }?.id))
        if (p.linkCa.isNotEmpty()) proven.unlink(p.node, p.linkCa)
        return saved
    }

    // signedIn keeps a session as setToken does, or passes the pending step on
    private fun signedIn(s: Server, url: String, end: ServerApi.Proved, typed: String): Done = when (end) {
        is ServerApi.Proved.Step -> Done(s, url, step = end.step)
        is ServerApi.Proved.Proof -> {
            sessions.replace(s, end.proof, url)
            val user = runCatching { sessions.look(s, url, tapped = true).user }.getOrNull()
            when {
                // removed from the list meanwhile: no session stays for it, here or at the server
                servers.get(s.id) == null -> {
                    runCatching { sessions.signOut(s, url) }
                    Done(s, url)
                }
                // a session the check found refused is forgotten: the sign-in failed
                sessions.held(s) == null -> Done(s, url)
                else -> Done(s, url, user = user ?: typed)
            }
        }
    }

    // fault is a failure before the KE3 as the page is told it: a fixed code, never the server's words
    private fun fault(e: Exception): Exception = when (e) {
        is Told, is BridgeException -> e
        is ServerApi.Failed -> told(
            when (e.status) {
                HTTP_TOO_MANY -> BUSY
                HttpURLConnection.HTTP_CONFLICT -> NO_USERS
                else -> UNREACHED
            },
        )
        else -> told(UNREACHED)
    }

    companion object {
        /** The codes of a refusal (docs/app.md, "The password confirms the server"). */
        const val NO_BOX_CA = "no_box_ca"
        const val CA_OTHER = "ca_other"
        const val CERT_DATES = "cert_dates"
        const val NO_USERS = "no_users"
        const val BUSY = "busy"
        const val UNREACHED = "unreached"
        const val EXPIRED = "expired"
        const val CHECK_FAILED = "check_failed"
        const val OTHER_SERVER = "other_server"
        const val LISTED = "listed"
        const val SAVE_FAILED = "save_failed"

        /** TTL_S is how long a handle is good, the server's minute for its login. */
        const val TTL_S = 60L

        /** DROP_WAIT_MS is the most an outcome waits for the server's answer to its [NO_KE3]. */
        const val DROP_WAIT_MS = 3_000L

        // OPAQUE's second message, 320 bytes in base64url, and the key stretching as the server writes it
        private val KE2 = Regex("[A-Za-z0-9_-]{427}")
        private val KSF = Regex("m=[0-9]{1,8},t=[0-9]{1,3},p=[0-9]{1,3}")

        /** KE3 is the length of OPAQUE's third message in bytes. */
        private const val KE3 = 64

        /** NO_KE3 is 64 zero bytes, which the server refuses as a wrong password: the end of a sign-in not gone on with. */
        val NO_KE3: String = Base64.getUrlEncoder().withoutPadding().encodeToString(ByteArray(KE3))

        private const val HANDLE = 16
        private const val HTTP_TOO_MANY = 429
        private val random = SecureRandom()

        private fun told(code: String) = Told(code, code)

        /**
         * serverCheck is the server's `check` of a sign-in's start (docs/api-v1.md,
         * "The server check"): HMAC-SHA-256 keyed with KE3 over the label, the
         * node id and the CA key (SubjectPublicKeyInfo, standard base64), each a
         * line, in base64url without padding.
         */
        internal fun serverCheck(ke3: ByteArray, nodeId: String, caKey: String): String {
            val mac = Mac.getInstance("HmacSHA256")
            mac.init(SecretKeySpec(ke3, "HmacSHA256"))
            val text = "massimo server check v1\n$nodeId\n$caKey\n"
            return Base64.getUrlEncoder().withoutPadding().encodeToString(mac.doFinal(text.toByteArray(Charsets.UTF_8)))
        }
    }
}
