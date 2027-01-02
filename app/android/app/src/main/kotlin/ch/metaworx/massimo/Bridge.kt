// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.Handler
import android.os.Looper
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.util.Base64
import java.io.IOException
import java.util.concurrent.Executor
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * Bridge is the native side of `window.massimo` (docs/app.md, contract
 * version 11): it takes the messages of the page's script (res/raw/bridge.js),
 * checks who sent each by its origin, and answers it. The connect page gets
 * the calls of the server list, the sessions the app holds, the app's
 * settings and version, Store login with the two messages of the password's
 * proof it may ask for (D162-A), Exit and the take-on of another server
 * at a server's addresses ([TakeOn], version 9); a server's page only its own
 * session, its login by fingerprint, the phone's signature of a bound login
 * (`proof`, version 8) and the ways back to the list, to its settings there and to the app's.
 * The login's key never reaches a page: the
 * bridge makes and holds it and hands a page the session alone, each login
 * sealed under the one app key ([AppKey]), which a prompt opens for one
 * step. Turn off, Remove and Forget all are the [Revoker]'s, and the keys
 * and sessions they leave valid are [left]'s; their revoke codes are posted
 * at each contact by [codes] (contract version 6, D112-A), a removed
 * server's kept in [gone]. [exited] is set by the list's Exit, which
 * [sessions], [codes], the [revoker] and the activity's `ServerApi` and
 * `Prober` are given too, so that nothing more of this activity's goes
 * to a server (D134-A).
 */
class Bridge(
    private val host: Host,
    private val servers: ServerStore,
    private val keeper: SessionKeeper,
    private val sessions: Sessions,
    private val left: KeysLeft,
    private val codes: Codes,
    private val gone: GoneStore,
    private val logins: LoginStore,
    private val keys: KeySource,
    private val bindKeys: BindSource,
    private val proofs: LoginProofs,
    private val api: ServerApi,
    private val prober: Prober,
    private val discovery: Discovery,
    private val biometric: Biometric,
    private val settings: AppSettings,
    private val texts: Texts,
    private val log: Logger,
    private val keyLabel: String,
    private val version: String,
    private val exited: AtomicBoolean,
    private val io: Executor,
    private val main: Handler,
    private val proven: Proven = Proven(),
    private val links: (String) -> Link.Read = { Link.follow(it) },
    private val takenCodes: TakenCodes = TakenCodes(),
    private val addon: AddonClient? = null,
    private val addonPage: String = "",
) {
    // the public address last offered for each server, which the user's answer binds to (D57-B)
    private val offers = RemoteOffers(servers)

    /** Host is what the bridge needs of the activity. */
    interface Host {
        /** open loads [url], an address of the server, in the WebView. */
        fun open(url: String)

        /** connectPage shows the connect page again, with [fragment] for what it opens at its start ("" for nothing): a server's settings or App settings. */
        fun connectPage(fragment: String = "")

        /** privacy is told that what keeps the page from Recents may have changed (guarded). */
        fun privacy()

        /** appearance gives the app the appearance saved, one of Settings.APPEARANCES. */
        fun appearance(appearance: String)

        /**
         * exit ends the app as a swipe from the recent apps does (AP
         * MobileApp, D91-A): the sessions held in memory dropped, each one
         * recorded as held moving into its server's `unended` with its revoke
         * code (MassimoApp.exit), nothing sent to a server, and the task out of
         * the recent apps.
         */
        fun exit()

        /**
         * backOpen is told by the list's page whether anything on it is open that Back closes (contract version 10): while
         * the list is shown the back callback is on exactly while it is.
         */
        fun backOpen(open: Boolean)

        /**
         * base is the address the app's own requests for the server of [o] go to now: that of the way taken to it (Routes),
         * else the one opened.
         */
        fun base(o: Opened): String = o.url

        /**
         * take has the app's requests to the origin of [publicUrl] go the way
         * [way] from now on, before a page is loaded by it (Dialer); null or
         * a way of the box's: directly.
         */
        fun take(publicUrl: String, way: Route?) {}

        /** routes reports whether [s] is opened by one of its ways (Routes), its page at its public address. */
        fun routes(s: Server): Boolean = false

        /** network is the phone's default network, which says whether it looks like home (D54-D), null for none. */
        fun network(): Net? = null

        /** load loads [url], the page of [s] at [publicUrl], by [route]. */
        fun load(s: Server, publicUrl: String, route: Route, url: String) = open(url)

        /** unroute ends the ways taken to the server [id], which was at [publicUrl]: removed, or its addresses changed. */
        fun unroute(id: String, publicUrl: String) {}

        /**
         * addonSetup opens the add-on's screen that asks the phone for what the mode Always needs and lacks, on the main
         * thread (`core.setMode("permanent")`, `core.setup()`); false where there is none to open.
         */
        fun addonSetup(): Boolean = false

        /** whenFront calls [done], on the main thread, once the app is in front, or with false where it is not in time ([Front]). */
        fun whenFront(done: (Boolean) -> Unit) = done(true)

        /** openPage shows [url] in the phone's browser, on the main thread (`core.install()`); false where nothing can. */
        fun openPage(url: String): Boolean = false
    }

    /** Reply posts a message back to the frame that sent one. */
    fun interface Reply {
        fun post(message: String)
    }

    /**
     * Opened is the server `open` loaded: its id, the origin its page has,
     * the address it was opened at, and whether the session held is
     * withheld from the page for this opening ([withheld]: `token()`
     * answers null, so that its sign-in card shows), a prompt of a tap
     * having been cancelled or failed, or the sign-in icon tapped, until
     * the page has a session of its own (contract version 5).
     */
    data class Opened(val id: String, val origin: String, val url: String, val withheld: Boolean = false) {
        /**
         * leaving is this opening once its page gives way to the connect
         * page: withheld where its server is [guarded], a kept login asked
         * at each return, so that a way back into the page, Back among
         * them, shows its card and not the session held (D72-B); any other
         * as it is.
         */
        fun leaving(guarded: Boolean): Opened = if (guarded && !withheld) copy(withheld = true) else this

        /**
         * takes says whether the page's setToken([token]) changes the
         * session the app holds: not null from a page whose session is
         * withheld, which holds none of its own to forget, so that the
         * session withheld is not forgotten unended.
         */
        fun takes(token: String?): Boolean = token != null || !withheld
    }

    private val current = AtomicReference<Opened?>(null)

    /** opened is the server the page shown was opened for, null before any. */
    var opened: Opened?
        get() = current.get()
        set(value) = current.set(value)

    // The connect page's channel, for the events.
    private var connect: Reply? = null

    // the connect page's `core.*` calls, the server on the phone in the add-on (within contract version 13; AP MobileApp v2.0, Block 7),
    // and its event: the status as it changes, which this bridge hands the page for as long as it lives
    private val coreCalls = addon?.let { CoreCalls(it) }
    private val unlistenCore = addon?.listen { status -> event(JSONObject().put("type", "core").put("status", status)) }

    private val revoker = Revoker(servers, logins, sessions, left, prober::probe, io, codes, gone, log, exited::get, ::forgetLogin)

    // the server on this phone is trusted by the key the add-on's status names, and by nothing else (PhonePin)
    private val phonePin = PhonePin(
        ca = { addon?.status()?.optString(ServerLink.CA).orEmpty() },
        servers = servers,
        // another CA pinned: the session and the kept login of the old one go nowhere, as at a trust
        forget = { old ->
            sessions.forget(old.id)
            logins.get(old.id)?.let {
                forgetLeavingKey(old, it)
                keeper.move(old.id, false)
            }
        },
        texts = texts,
    )
    // the sign-in by which the password confirms a new server's CA (contract version 13; AP AppPages v2.2, Block 31)
    private val signIn = SignIn(api, servers, sessions, proven, phoneCa = { base -> if (Addresses.phoneServer(base)) phonePin.key() else null })

    // the take-on of another server at a server's addresses (contract version 9; AP MobileApp, D164-C)
    private val takeOn = TakeOn(servers, sessions, { urls, pin -> phonePin.takeOn(urls, pin, prober::probe) }, ::forgetLogin)

    // The prompt of the app key's steps, on the main thread, its answer on
    // io; where io takes nothing more, the activity having gone, the app
    // key every step holds is dropped, and the answer with it.
    private val prompt = AppKey.Prompt { title, cipher, done ->
        main.post { biometric.withKey(title, cipher) { c -> onIo { done(c) } } }
    }

    // The app key (AP MobileApp, D63-A); a key the phone took back forgets
    // every login under it, each key left by its id (D57-A), its session
    // sealed as a server's without a kept login is.
    private val appKey = AppKey(logins, keys, prompt, { id, kept ->
        val s = servers.get(id)
        if (s != null) forgetLeavingKey(s, kept) else forgetLogin(id)
        keeper.move(id, false)
    })

    /** server is the server kept under [id]. */
    fun server(id: String): Server? = servers.get(id)

    /**
     * guarded reports whether the page shown, of [origin], is that of a
     * server with a kept login asked at each return: the app covers it while
     * it is hidden, and Recents keeps no picture of it.
     */
    fun guarded(origin: String?): Boolean {
        val now = opened ?: return false
        if (origin == null || origin != now.origin) return false
        return guardedServer(now.id)
    }

    // guardedServer reports whether the server [id] has a kept login asked at each return.
    private fun guardedServer(id: String): Boolean {
        val s = servers.get(id) ?: return false
        return s.ask == Server.ASK_RETURN && logins.get(s.id) != null
    }

    /**
     * leaving takes the connect page loading in place of the opened
     * server's page (MainActivity's onPageStarted), whether by the page's
     * way back or by Back: the opening of a server asked at each return is
     * withheld (Opened.leaving), so that the page, reached again without
     * a tap and its prompt, shows its card (AP MobileApp, D72-B).
     */
    fun leaving() {
        val o = opened ?: return
        val next = o.leaving(guardedServer(o.id))
        if (next !== o) current.compareAndSet(o, next)
    }

    /** pageStarted drops the sign-in a page began, which the page now gone or loaded anew has no handle of (MainActivity's onPageStarted). */
    fun pageStarted() = onIo(signIn.dropAll())

    /**
     * failed takes a main frame of [origin] that failed to load (MainActivity's
     * onReceivedError; AP MobileApp, D108-A): where it is the opened
     * server's, the opening is dropped and its server's id returned, for the
     * list's handover `#unreachable=<id>`; null for any other origin.
     */
    fun failed(origin: String?): String? {
        val o = opened ?: return null
        if (origin == null || origin != o.origin || !current.compareAndSet(o, null)) return null
        return o.id
    }

    /** covers reports whether the page of [origin] is guarded and signed in, with a session the cover keeps from others; not one at its card, the session withheld. */
    fun covers(origin: String?): Boolean = guarded(origin) && opened?.let { !it.withheld && keeper.inMemory(it.id) } == true

    /** close drops the app key a step still holds, as the activity goes (onDestroy). */
    fun close() {
        onIo(signIn.dropAll())
        appKey.dropAll()
        takenCodes.clear()
        unlistenCore?.invoke()
    }

    /** postCodes posts the revoke codes waiting for the server [id] at [url], the address it was opened at, in the background (D112-A): Open at start's. */
    fun postCodes(id: String, url: String) {
        val s = servers.get(id) ?: return
        onIo { if (!exited.get()) runCatching { codes.post(s, url) } }
    }

    /** postGone posts a removed server's revoke codes where the probe finds it at its node, in the background: the app's start and the list shown. */
    fun postGone() = onIo { if (!exited.get()) runCatching { codes.postGone() } }

    /** onMessage handles one message of the page's script, on the main thread. */
    fun onMessage(data: String, origin: String, isMainFrame: Boolean, reply: Reply) {
        if (exited.get()) return // the app is ending: the page is answered no more
        val msg = try {
            JSONObject(data)
        } catch (e: JSONException) {
            return
        }
        val id = msg.opt("id") as? Number ?: return
        val call = ServerStore.str(msg, "call")
        val args = msg.optJSONArray("args") ?: JSONArray()
        val answer = Answer(id.toLong(), reply)
        val now = opened
        val caller = Origins.caller(origin, isMainFrame, now?.origin)
        if (!Origins.allowed(caller, call)) {
            answer.fail(BridgeException(R.string.err_not_allowed))
            return
        }
        if (caller == Caller.CONNECT) connect = reply
        try {
            dispatch(call, args, answer, now)
        } catch (e: Exception) {
            answer.fail(e)
        }
    }

    private val offered = AtomicReference<String?>(null)

    /**
     * offerLink keeps the link an intent carried until the connect page takes
     * it (`takeLink`), the latest alone; nothing of it is read before.
     */
    fun offerLink(link: String) {
        offered.set(link)
        event(JSONObject().put("type", "link"))
    }

    // taken is the link of an intent not yet taken, read; one of the app's
    // host without the data is asked where it leads, since the user tapped or
    // scanned it, and no other host's, which an intent another app made up may name
    private fun taken(link: String): Link.Read {
        val read = Link.read(link)
        if (read !is Link.Read.Plain) return read
        val own = Origins.of(link) == "https://" + Link.HOST
        val followed = if (own) links(link) else read
        return if (followed is Link.Read.Plain) Link.Read.Empty else followed
    }

    /** event sends an event to the connect page (docs/app.md, "The events"). */
    fun event(detail: JSONObject) {
        val c = connect ?: return
        val s = JSONObject().put("event", detail).toString()
        if (Looper.myLooper() == main.looper) c.post(s) else main.post { c.post(s) }
    }

    private fun dispatch(call: String, args: JSONArray, answer: Answer, now: Opened?) {
        when (call) {
            "hello" -> answer.ok(null)
            // the server on the phone (within contract version 13; AP MobileApp v2.0, Block 7), in the add-on "Massimo Server": the
            // mode, the switches and the status, from the connect page alone. Where the add-on does not answer, the status says
            // why and the calls that change it are refused (`err_no_addon`); Always opens the add-on's screen for what it
            // lacks, and `install` the page to get the add-on from
            "core.status" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                background(answer) { c.status() }
            }
            "core.setMode" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val mode = args.opt(0)
                background(answer) {
                    val status = c.setMode(mode)
                    if (status.optString(ServerLink.MODE) == ServerLink.MODE_PERMANENT) main.post { host.addonSetup() }
                    status
                }
            }
            // the server's users, made with its store alone (D205-C, D206-C): the owner, the names and a forgotten password. No
            // password is kept beyond the call, and none is said in its answer or its error
            "core.users" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                background(answer) { c.users() }
            }
            "core.createOwner" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val name = args.opt(0)
                val password = args.opt(1)
                background(answer) { c.createOwner(name, password) }
            }
            "core.setPassword" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val name = args.opt(0)
                val password = args.opt(1)
                val secondFactorOff = args.opt(2)
                background(answer) { c.setPassword(name, password, secondFactorOff) }
            }
            "core.setLan" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val on = args.opt(0)
                background(answer) { c.setLan(on) }
            }
            "core.setBoot" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val on = args.opt(0)
                background(answer) { c.setBoot(on) }
            }
            "core.setMaintenance" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                val on = args.opt(0)
                background(answer) { c.setMaintenance(on) }
            }
            // the phone server's data deleted, the server off (AP MobileApp v2.7, Block 29): then the app forgets its entries of that
            // server, their logins, sessions and pins, asking no server
            "core.deleteData" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                io.execute {
                    try {
                        PhoneEntries.deleting(phonePin::key, c::deleteData, ::forgetPhoneEntries) { r -> r.fold({ answer.ok(it) }, { answer.fail(it) }) }
                    } catch (e: Exception) {
                        answer.fail(e)
                    }
                }
            }
            "core.setup" -> {
                val c = coreCalls ?: throw BridgeException(R.string.err_no_addon)
                io.execute {
                    try {
                        c.requireAddon()
                        main.post { if (host.addonSetup()) answer.ok(null) else answer.fail(BridgeException(R.string.err_no_addon)) }
                    } catch (e: Exception) {
                        answer.fail(e)
                    }
                }
            }
            "core.install" -> {
                if (coreCalls == null || addonPage.isEmpty()) throw BridgeException(R.string.err_no_addon)
                main.post { if (host.openPage(addonPage)) answer.ok(null) else answer.fail(BridgeException(R.string.err_no_browser)) }
            }
            // the link that adds a server (contract version 12; AP ServerTrust, "The link and its code"): a text read by its
            // form, an address without the data followed, and the link of an intent; null for none
            "readLink" -> answer.ok(Link.toJson(Link.read(string(args, 0))))
            "followLink" -> {
                val text = string(args, 0)
                background(answer) { Link.toJson(links(text)) }
            }
            // whether the signed answer at the link's address carries the CA key whose fingerprint the link names (contract version 12;
            // AP ServerTrust, the link's `ca`): {match}, null for an address that is not asked (plain, or written as a number); a
            // key that matches is kept for the save of the link's server, which pins it
            "linkKey" -> {
                val url = string(args, 0)
                val node = string(args, 1)
                val ca = string(args, 2)
                val linkKey = LinkKey(api::linkKey, proven)
                if (!linkKey.valid(url, node, ca)) throw bad()
                if (!linkKey.asked(url, node)) {
                    answer.ok(null)
                } else {
                    relay(answer) { JSONObject().put("match", linkKey.ask(url, node, ca)) }
                }
            }
            // the sign-in at a server not trusted yet (contract version 13; AP AppPages v2.2, Block 31, D55-A): SignIn holds
            // its state and order; KE3 leaves the phone only after the server's check passed, and the server is saved first
            "signInStart" -> {
                val url = string(args, 0)
                val user = string(args, 1)
                val ke1 = string(args, 2)
                val node = args.opt(3) as? String ?: ""
                val ca = args.opt(4) as? String ?: ""
                if (listOf(url, user, ke1, ca).any { it.length > MAX_TOKEN } || user.isEmpty() || ke1.isEmpty() || node.length > ServerStore.MAX_TEXT) throw bad()
                background(answer) {
                    val started = signIn.start(url, user, ke1, node, ca)
                    JSONObject().put("handle", started.handle).put("ke2", started.ke2).put("ksf", started.ksf)
                }
            }
            "signInFinish" -> {
                val handle = string(args, 0)
                val ke3 = string(args, 1)
                val name = args.opt(2) as? String ?: ""
                val addresses = args.optJSONArray(3)?.let(::strings).orEmpty()
                if (ke3.length > MAX_TOKEN || addresses.size > MAX_URLS) throw bad()
                io.execute {
                    val done: SignIn.Done
                    try {
                        done = signIn.finish(handle, ke3, name, addresses)
                        val server = kept(null, done.server)
                        answer.ok(ended(done).put("server", server))
                    } catch (e: Exception) {
                        answer.fail(e)
                        return@execute
                    }
                    if (done.user != null) learnHome(done.server.id, done.url)
                }
            }
            "signInDrop" -> {
                val handle = string(args, 0)
                background(answer) {
                    signIn.drop(handle)
                    null
                }
            }
            // the code of the second factor a sign-in's pending step asks for, as proofSecond's but for the session, which
            // the app keeps and the page never sees; never over plain HTTP
            "signInSecond" -> {
                val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
                val url = string(args, 1)
                val pending = string(args, 2)
                val code = string(args, 3)
                if (s.opening(url) != url) throw BridgeException(R.string.err_open_url)
                if (Origins.plain(url)) throw BridgeException(R.string.err_plain)
                if (pending.isEmpty() || pending.length > MAX_TOKEN || code.isEmpty() || code.length > MAX_TOKEN) throw bad()
                relay(answer) {
                    val done = takenCodes.relayed(s.id, code) { signIn.second(s, url, pending, code) }
                    if (done.user != null) onIo { learnHome(s.id, url) }
                    ended(done)
                }
            }
            "takeLink" -> {
                val link = offered.getAndSet(null)
                if (link == null) answer.ok(null) else background(answer) { Link.toJson(taken(link)) }
            }
            "servers" -> background(answer) {
                servers.list().forEach { s -> logins.get(s.id)?.let { bindGone(s, it) } } // D153-C
                JSONArray().apply { servers.list().forEach { put(json(it)) } }
            }
            "save" -> save(args.optJSONObject(0) ?: throw bad(), answer)
            "remove" -> remove(string(args, 0), args.opt(1) as? String ?: "", answer)
            "session" -> {
                val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
                val url = string(args, 1)
                // the server's revoke codes first, so that the check finds what they ended (D112-A)
                background(answer) {
                    if (exited.get()) return@background null
                    runCatching { codes.post(s, url) }
                    sessions.check(s, url).also { user -> if (user != null) onIo { learnHome(s.id, url) } }
                }
            }
            "signOut" -> {
                val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
                val url = args.opt(1) as? String ?: ""
                // pending: the session this sign-out left carries its revoke code (contract version 6)
                background(answer) {
                    val out = sessions.signOutWith(s, url)
                    JSONObject().put("ended", out.ended).put("pending", out.pending)
                }
            }
            "signOutAll" -> background(answer) {
                sessions.signOutAll(servers.list())
                null
            }
            "settings" -> background(answer) { settings.get().toJson() }
            "saveSettings" -> {
                val input = args.optJSONObject(0) ?: throw bad()
                io.execute {
                    try {
                        val saved = settings.save(input)
                        answer.ok(saved.toJson())
                        // after the answer: a new appearance loads the page again
                        main.post { host.appearance(saved.appearance) }
                    } catch (e: Exception) {
                        answer.fail(e)
                    }
                }
            }
            "discover" -> {
                val ms = (args.opt(0) as? Number)?.toLong() ?: DISCOVER_MS
                // A search that fails as it starts ends the page's discover with the error.
                discovery.search(ms.coerceIn(MIN_DISCOVER_MS, MAX_DISCOVER_MS), ::event) { e -> if (e == null) answer.ok(null) else answer.fail(e) }
            }
            // the third argument (contract version 11) is the id of a saved server, whose pin is the app's own record's,
            // never the page's: its CA, the hand-over to it, a new key and a redirect are followed for it (AP ServerTrust)
            "probe" -> {
                val urls = strings(args.optJSONArray(0) ?: throw bad())
                if (urls.size > MAX_URLS) throw bad()
                val saved = (args.opt(2) as? String)?.takeIf { it.isNotEmpty() }?.let(servers::get)
                val pin = saved?.pin ?: (args.opt(1) as? String)?.ifEmpty { null }?.let { Pin(fp = it) }
                background(answer) {
                    JSONArray().apply {
                        var used = pin
                        phonePin.probe(urls, saved, pin) { s, asked, by ->
                            // the phone's own address and the entry's others may be asked apart: the pin that holds something is kept
                            if (by != null && (by.fp.isNotEmpty() || by.ca.isNotEmpty())) used = by
                            withLearned(s, asked, by, prober.probe(asked, by))
                        }.forEach {
                            // what a probe over the pinned certificate or CA found of key_proof is what the tap and the card ask next
                            val by = used
                            if (by != null && (by.fp.isNotEmpty() || by.ca.isNotEmpty()) && it.ok) {
                                Origins.of(it.at)?.let { o -> bindCache[o] = System.currentTimeMillis() to it.keyProof }
                            }
                            put(it.toJson())
                        }
                    }
                }
            }
            // takes on the server that answers at the server's addresses with another node, once the user has typed its id
            // (contract version 9; AP MobileApp, D164-C): what was bound to the old node goes as a node changed by save takes
            // it, the CA among it (AP ServerTrust), and a removed server's codes of the new node are taken back as save takes
            // them (D117-A); the certificate stays, one that changed too trusted by its own step
            "takeNode" -> {
                val id = string(args, 0)
                val node = string(args, 1)
                background(answer) {
                    val taken = takeOn.take(id, node)
                    runCatching { codes.adopt(taken) }.onFailure { e -> log.warn("takeNode: the removed server's revoke codes were not taken back: ${e.javaClass.simpleName}") }
                    main.post { host.privacy() }
                    json(servers.get(taken.id) ?: taken)
                }
            }
            // the certificate the user trusted, and with it the box's CA that signed it, as the probe saw it, and the origin
            // a redirect led to; the third argument says that the server is being added (contract version 11; AP ServerTrust)
            "trust" -> {
                val id = string(args, 0)
                val fp = string(args, 1)
                val added = args.opt(2) == true
                background(answer) {
                    val old = servers.get(id)
                    val seen = proven.candidate(fp)
                    servers.trust(id, fp, seen?.ca.orEmpty(), seen?.follow.orEmpty(), added, seen?.leaf)
                    // a server added again takes back the codes of the removed one that held this CA, now that it holds it (D39-D)
                    servers.get(id)?.let { s ->
                        runCatching { codes.adopt(s) }.onFailure { e -> log.warn("trust: the removed server's revoke codes were not taken back: ${e.javaClass.simpleName}") }
                    }
                    // another CA, or none in the pinned one's place, is another server's key: the session held never goes there
                    val new = servers.get(id)
                    val other = old != null && old.otherKey(new)
                    if (other) sessions.forget(id)
                    // A login kept for the old certificate opens for nothing
                    // else; its key, the same server's, is left to revoke.
                    val kept = logins.get(id)
                    if (old != null && (other || !Fingerprint.same(old.fp, new?.fp)) && kept != null) {
                        forgetLeavingKey(old, kept)
                        keeper.move(id, false)
                    }
                    null
                }
            }
            "open" -> open(args, answer)
            "forget" -> forget(string(args, 0), args.opt(1) as? String ?: "", answer)
            "forgetAll" -> forgetAll(answer)
            "token" -> {
                val o = now ?: throw bad()
                // withheld for this opening: its card shows (Opened.withheld); and from a page whose address does not show it is
                // the server's, one with a CA (AP ServerTrust, "The signed answer")
                if (o.withheld) {
                    answer.ok(null)
                } else {
                    background(answer) {
                        val at = host.base(o)
                        val held = servers.get(o.id)?.let { if (api.proves(at, it.pin, again = true)) sessions.held(it) else null }
                        if (held != null) onIo { learnHome(o.id, at) }
                        held
                    }
                }
            }
            "setToken" -> {
                val o = now ?: throw bad()
                val id = o.id
                val token = when (val t = args.opt(0)) {
                    is String -> t.ifEmpty { null }
                    null, JSONObject.NULL -> null
                    else -> throw bad()
                }
                if (token != null && token.length > MAX_TOKEN) throw bad()
                // a page at its card holds no session of its own: its null forgets nothing (Opened.takes)
                if (!o.takes(token)) {
                    answer.ok(null)
                    return
                }
                // null forgets it: Sign out, Forget key, and the dead session
                // the page drops at the server's first 401. A session the new
                // one replaces is ended there first (D127-A), so that the
                // check of the new one, which revokes the sessions left by
                // their ids, does not come before its logout and make the
                // server refuse it; one whose logout failed stays left, and
                // the check ends it. Then the new session is checked before
                // the answer (Sessions.look): its id learnt, for a session
                // forgotten later without the server (D70-A), the keys and
                // sessions left there for its user revoked, and a login kept
                // without its key's id given that id; the answer names what
                // it revoked, {revoked}, for My profile, which reads its keys
                // once it has it (D67-A); null for null. The answer thus
                // waits for the logout as well as the check (D68-A had it
                // after the answer). A session handed in ends what the
                // opening withheld (release).
                io.execute {
                    val at = host.base(o)
                    val revoked = try {
                        val s = servers.get(id)
                        // the replaced session is ended inside replace, before the look (D127-A)
                        if (s != null) sessions.replace(s, token, at)
                        // after replace: a reload meanwhile gets the card, which is harmless
                        if (token != null) release(o)
                        if (token == null || s == null) null else runCatching { sessions.look(s, at, tapped = true).revoked }.getOrDefault(emptyList())
                    } catch (e: Exception) {
                        answer.fail(e)
                        return@execute
                    }
                    answer.ok(revoked?.let { JSONObject().put("revoked", JSONArray(it)) })
                    if (token != null) learnHome(id, at)
                }
            }
            "login.status" -> {
                val o = now ?: throw bad()
                val can = biometric.canStrong()
                background(answer) {
                    val s = servers.get(o.id) ?: throw BridgeException(R.string.err_no_server)
                    logins.get(s.id)?.let { bindGone(s, it) } // D153-C: a login whose signing key is gone is turned off here
                    val kept = logins.get(s.id)
                    val at = host.base(o)
                    // rebind (version 8, D155-C): a login kept before binding at a server that can bind asks for the password once,
                    // so that the card does not offer the fingerprint for it but the keeping of a new, bound login
                    val rebind = kept != null && !kept.bound && Origins.keyAllowed(o.url) && bindable(s, at)
                    // key_id: the kept login's key, 0 for none or not known (contract version 5; AP MobileApp, D65-A); server:
                    // the server the page was opened for, at the address it was opened at, its node and pinned fingerprint or CA,
                    // which the sign-in card names in place of the address bar the app has not (D62-A)
                    JSONObject().put("can", can).put("user", if (rebind) "" else logins.user(s.id)).put("ask", s.ask).put("plain", !Origins.keyAllowed(o.url))
                        .put("bound", kept?.bound == true).put("rebind", rebind)
                        .put("key_id", logins.get(s.id)?.keyId?.coerceAtLeast(0) ?: 0)
                        // ca_fingerprint: that of the CA key pinned (version 11), which the card names in the certificate's place
                        .put("server", JSONObject().put("name", s.name).put("url", o.url).put("node", s.node).put("fp", s.fp).apply {
                            if (s.ca.isNotEmpty()) put("ca_fingerprint", CaTrust.fingerprintOf(s.ca))
                        })
                }
            }
            // the phone's signature of a bound login for this server's page (version 8; AP MobileApp v1.7, Block 22): the
            // window, its signature and the server's clock less the phone's in ms, from which the page makes each request's
            // header; the argument true is the page's clock_off: the app learns the server's clock again itself, from its
            // own request, and never from the page, which could name any time (D161-C); null for a login not bound
            "proof" -> {
                val o = now ?: throw bad()
                val resync = args.opt(0) == true
                background(answer) { proofOf(o, resync) }
            }
            // true (within version 9, D165-A): the page takes a session made from the key kept bound in place of the password's,
            // which login.keep then answers; a page that does not say so is answered true and keeps the password's
            "login.keep" -> {
                val o = now ?: throw bad()
                val trade = if (args.opt(0) == true) Trade.PAGE else Trade.NONE
                keep(servers.get(o.id) ?: throw BridgeException(R.string.err_no_server), host.base(o), answer, trade)
            }
            // turns off the login kept before binding, as the card's keep switch left off asks after a password sign-in
            // (D155-C): its key ended by its revoke code, left noted where the server did not take it; the page's session stays.
            // It is the one call of a server's page that changes a login without the fingerprint, and so acts only in that
            // case, login.status's rebind (a login kept, not bound, the server able to bind), and only once the page has
            // set a session in this opening; any other call is refused (D73-A: a server page gets no settings)
            "login.off" -> {
                val o = now ?: throw bad()
                background(answer) {
                    val s = servers.get(o.id) ?: throw BridgeException(R.string.err_no_server)
                    val kept = logins.get(s.id)
                    val at = host.base(o)
                    if (kept == null || kept.bound || !Origins.keyAllowed(o.url) || sessions.held(s) == null || !bindable(s, at)) throw bad()
                    endOldKey(s, at, kept, 0)
                    forgetLogin(s.id)
                    keeper.move(s.id, false)
                    true
                }
            }
            "login.fingerprint" -> {
                val o = now ?: throw bad()
                val s = servers.get(o.id) ?: throw BridgeException(R.string.err_no_server)
                fingerprint(s, host.base(o), answer) { session ->
                    if (session != null) release(o)
                    answer.ok(session)
                }
            }
            "connect" -> {
                answer.ok(null)
                host.connectPage()
            }
            // ☰'s two entries on a server's page (contract version 5; AP MobileApp, D73-A): the connect page with this
            // server's settings open, its id the bridge's, or App settings; the page reads and saves nothing of them
            "openServerSettings" -> {
                val o = now ?: throw bad()
                answer.ok(null)
                host.connectPage(Origins.settingsOf(o.id))
            }
            "openAppSettings" -> {
                answer.ok(null)
                host.connectPage(Origins.APP_SETTINGS)
            }
            // whether the list's page has anything open (contract version 10; AP AppPages v1.1, Block 3): the back callback follows
            "backOpen" -> {
                host.backOpen(args.opt(0) == true)
                answer.ok(null)
            }
            // the list's ☰ (contract version 7; AP MobileApp, Block 19): the build's version, whether the phone has a strong
            // biometric enrolled, which Store login needs, and Exit: from then on nothing of this activity's goes to a server, not
            // even a check the page asked for just before (sessions, codes, the revoker, ServerApi and Prober look at exited), so that the codes Exit leaves go
            // at the next start
            // within version 14: answered once the app is in front (AP MobileApp v2.7, Block 27)
            "front" -> main.post { host.whenFront { answer.ok(it) } }
            "about" -> answer.ok(JSONObject().put("version", version).put("can", biometric.canStrong()))
            "exit" -> {
                exited.set(true)
                answer.ok(null)
                host.exit()
            }
            // Store login in a server's settings (contract version 7): the session held there kept as a login, at the
            // address the probe found, one of the server's own, without a fragment; its third argument, optional, the
            // proof of the password the page made where the server asked for it (AP MobileApp, D162-A), within version 7
            // on 0.18 and 9 on 0.19, with no new number: the connect page and this bridge ship in the same APK, and the
            // page tests for proofStart
            "keep" -> {
                val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
                val url = string(args, 1)
                if (s.opening(url) != url) throw BridgeException(R.string.err_open_url)
                val proof = args.opt(2) as? String ?: ""
                if (proof.length > MAX_TOKEN) throw bad()
                keep(s, url, answer, Trade.APP, proof)
            }
            // the proof of the password Store login asks for (D162-A), as a server's page makes it: OPAQUE runs in the
            // connect page, so the password stays there, and the bridge carries its two messages to the server at the
            // address the probe found, never over plain HTTP outside the private ranges, where no login is kept
            "proofStart" -> {
                val (s, url) = proofAt(args)
                val user = string(args, 2)
                val ke1 = string(args, 3)
                if (user.isEmpty() || user.length > MAX_TOKEN || ke1.isEmpty() || ke1.length > MAX_TOKEN) throw bad()
                relay(answer) {
                    val r = api.proofStart(url, s.pin, user, ke1)
                    JSONObject().put("login", r.login).put("ke2", r.ke2).put("ksf", r.ksf).put("v1", r.v1)
                }
            }
            "proofFinish" -> {
                val (s, url) = proofAt(args)
                val login = string(args, 2)
                val ke3 = string(args, 3)
                if (login.isEmpty() || login.length > MAX_TOKEN || ke3.isEmpty() || ke3.length > MAX_TOKEN) throw bad()
                relay(answer) { proved(api.proofFinish(url, s.pin, login, ke3)) }
            }
            // the code of the second factor a proof's pending step asks for (AP AppPages v1.1, Block 5; within version 10): the
            // server's `login/second` at the address the probe found, answered as proofFinish is, with the proof or a further step
            "proofSecond" -> {
                val (s, url) = proofAt(args)
                val pending = string(args, 2)
                val code = string(args, 3)
                if (pending.isEmpty() || pending.length > MAX_TOKEN || code.isEmpty() || code.length > MAX_TOKEN) throw bad()
                relay(answer) { takenCodes.relayed(s.id, code) { proved(api.proofSecond(url, s.pin, pending, code)) } }
            }
            // a server's page's own sign-in is sent by the WebView, so the page tells what the server took (contract version 12; AP
            // AppPages v1.4, Block 17, D31-D): a TOTP code after a request the server took, and whether a code a `2fa_wrong` refused
            // was taken a moment ago; both for the server the app opened, in memory, answering a boolean alone
            "codeTaken" -> {
                val code = string(args, 0)
                if (code.length > MAX_LABEL) throw bad()
                takenCodes.took((now ?: throw bad()).id, code)
                answer.ok(null)
            }
            "codeWasTaken" -> {
                val code = string(args, 0)
                if (code.length > MAX_LABEL) throw bad()
                answer.ok(takenCodes.wasTaken((now ?: throw bad()).id, code))
            }
            // whether the user of the session held at the server has a second factor (GET /api/v1/me, D15-B), which the dialog of
            // a user without a password asks the factor's code for; the session never goes to the page
            "secondFactor" -> {
                val (s, url) = proofAt(args)
                relay(answer) {
                    val session = sessions.held(s) ?: throw BridgeException(R.string.err_no_session)
                    api.whoami(url, s.pin, session).secondFactor
                }
            }
            // the link that adds this server to another phone, with its code (AP ServerTrust, Block 10): asked of the server
            // with the session held, which never goes to the page; null without a session
            "appLink" -> {
                val (s, url) = proofAt(args)
                relay(answer) { sessions.held(s)?.let { api.appLink(url, s.pin, it) } }
            }
            // the public address a server added from the LAN may be asked to use when away from home, read from its link with the
            // session held (AP ServerTrust v1.4, Block 13, D57-B): nothing saved and nothing dialled; null for none
            "remoteOffer" -> {
                val id = string(args, 0)
                val url = string(args, 1)
                relay(answer) { offerRemote(id, url) }
            }
            // the user's answer to that offer: Yes saves the address as the server's `remote`, as the connect page's own save does,
            // and learns its home addresses; No notes it as declined. The server as saved, or null.
            "remoteAnswer" -> {
                val id = string(args, 0)
                val address = string(args, 1)
                val yes = args.opt(2) == true
                val url = args.opt(3) as? String ?: ""
                if (address.length > MAX_TOKEN || url.length > MAX_TOKEN) throw bad()
                background(answer) { answerRemote(id, address, yes, url) }
            }
            // the one-time code of a user without a password, with the factor's code where the user has one, for the proof of
            // a change (POST /api/v1/me/second-factor, D15-B): the session held is the bearer; the answer is the proof and the
            // next code
            "oneTimeCode" -> {
                val (s, url) = proofAt(args)
                val code = string(args, 2)
                val factorCode = args.opt(3) as? String ?: ""
                if (code.isEmpty() || code.length > MAX_TOKEN || factorCode.length > MAX_TOKEN) throw bad()
                relay(answer) {
                    val session = sessions.held(s) ?: throw BridgeException(R.string.err_no_session)
                    val r = api.oneTimeCode(url, s.pin, session, code, factorCode)
                    JSONObject().put("setup_code", r.setupCode).apply {
                        if (r.proof.isNotEmpty()) put("proof", r.proof) // none at the server's limit of proofs: the code is still shown
                        if (r.setupCodeExpiresAt.isNotEmpty()) put("setup_code_expires_at", r.setupCodeExpiresAt)
                    }
                }
            }
            else -> throw bad()
        }
    }

    // json is a server as the connect page sees it: with the user whose
    // login is kept, the user of the session held, as last checked, and the
    // id of the kept login's key, and how a tap would open it (Opening.of,
    // the field `opening`: open, ask, login or trade; AP AppPages v1.2,
    // Block 12), which the page cannot work out from what it sees. The rule
    // is read as a tap reads it, and `sessions.owed` settles the note it
    // reads (it may write the store, `ServerStore.untrade`), idempotently, as
    // the tap does anyway; a tap's exceptions by the address it opens (plain
    // HTTP, the home network's included, a login to rebind) the page maps, the
    // address being its probe's.
    private fun json(s: Server): JSONObject {
        val kept = logins.get(s.id)
        val opening = Opening.of(s.ask, kept != null, sessions.where(s), owed(s, kept)).field
        return s.toJson(logins.user(s.id), sessions.user(s), kept?.keyId ?: 0, kept?.bound == true, opening, sessions.capabilities(s)).apply {
            // the phone's time for the server found off by it (D161-C), in seconds with the sign of its offset; absent for none
            sessions.clockOff(s).takeIf { it != 0L }?.let { put("clock_off", it) }
        }
    }

    // save keeps a server; its session moves where its new choice of when
    // the fingerprint is asked keeps it, and a node that changed forgets
    // its login, which opens for nothing else; a removed server's codes of
    // its node are taken back into its entry (AP MobileApp, D117-A), so
    // that the answer shows them waiting.
    private fun save(input: JSONObject, answer: Answer) {
        background(answer) { saveNow(input) }
    }

    // saveNow is save's work, on a worker thread: the server as the connect page sees it once kept.
    private fun saveNow(input: JSONObject): JSONObject {
        // a new server added by a link whose `ca` the app proved (linkKey): the key is pinned as one the user confirmed; the
        // link's other addresses go with it, so that a `link_ca` the app did not prove, or for an id or a node a record has,
        // saves nothing (ServerStore.saveLinked)
        val linkCa = ServerStore.str(input, "link_ca")
        if (linkCa.isNotEmpty()) return kept(null, servers.saveLinked(input, linkCa, proven))
        val id = ServerStore.str(input, "id")
        val old = if (id.isEmpty()) null else servers.get(id)
        return kept(old, phonePin.save(input, old))
    }

    // kept is what follows a server's being kept as [saved], [old] being what it was, null for a new one: its removed
    // server's codes taken back, the way taken to the addresses it had dropped, its login and session moved; the server as the
    // connect page sees it.
    private fun kept(old: Server?, saved: Server): JSONObject {
        if (saved.node.isNotEmpty()) {
            runCatching { codes.adopt(saved) }.onFailure { e -> log.warn("save: the removed server's revoke codes were not taken back: ${e.javaClass.simpleName}") }
        }
        val s = servers.get(saved.id) ?: saved
        // a way taken to the server is of the addresses it had
        if (old != null && (old.lan != s.lan || old.remote != s.remote || old.node != s.node)) main.post { host.unroute(s.id, old.remote) }
        if (old != null && logins.get(s.id) != null && old.node != s.node) forgetLogin(s.id)
        if (old != null) keeper.move(s.id, sessions.inMemory(s))
        main.post { host.privacy() }
        return json(s)
    }

    // offerRemote reads the link of the server [id] over the session held, at [base], an https:// address of it, and answers
    // the public address the user is asked to use when away from home, {address, host, unicode} (PublicOffer, D57-B), null for
    // none: a server with a public address already, or an address of another way than https://, or without a session. It saves
    // and dials nothing: the address is used after the user's Yes alone, and every way proves the box's key before it is used.
    // The offer is noted, which the answer binds to (RemoteOffers); the places the link says the box is reached at in the home
    // network are no candidates.
    private fun offerRemote(id: String, base: String): JSONObject? {
        if (exited.get()) return null
        val s = servers.get(id) ?: throw BridgeException(R.string.err_no_server)
        if (s.remote.isNotEmpty() || !base.startsWith("https://") || !s.has(base)) return null
        val token = sessions.held(s) ?: return null
        val link = api.appLink(base, s.pin, token)
        val offer = PublicOffer.choose(s, ServerApi.addressesOf(link), ServerApi.stringsAt(link, "lan"), ServerApi.stringsAt(link, "proxy_lan"))
        if (offer == null) {
            offers.forget(id)
            return null
        }
        offers.offered(s, offer.address)
        return JSONObject().put("address", offer.address).put("host", offer.host).apply { if (offer.unicode.isNotEmpty()) put("unicode", offer.unicode) }
    }

    // answerRemote takes the user's answer to the offer of [address] for the server [id]: Yes writes it as the server's remote
    // address where the server still has none and is of the node it was offered for, as one change, has the way and the
    // session follow as a save does, and has learnHome run again at [url], where the page found the server; No notes it as
    // declined, so that it is not asked again. An answer for an address not offered, or one that changed meanwhile, changes
    // nothing. The server as it is now; null for No.
    private fun answerRemote(id: String, address: String, yes: Boolean, url: String): JSONObject? {
        val s = servers.get(id) ?: throw BridgeException(R.string.err_no_server)
        return when (offers.answer(id, address, yes)) {
            RemoteOffers.Result.DECLINED -> null
            RemoteOffers.Result.NONE -> json(s)
            RemoteOffers.Result.SAVED -> {
                // the server removed since the write has nothing to follow
                val saved = servers.get(id)?.let { kept(s, it) } ?: return null
                if (url.startsWith("https://")) onIo { learnHome(id, url) }
                saved
            }
        }
    }

    // open loads a server's address, or My profile's there with a key
    // marked (`#profile?key=<id>`, contract version 4), or one of the pages
    // of the server's ☰ (`ServerStore.PAGES`; AP AppPages v1.4, Block 20), as a tap's rule
    // says (Opening, contract version 5; AP MobileApp, D72-B, D74-A): the
    // page at once, or the fingerprint first, without the key for the
    // session held or with it for a new one, the prompt titled with the
    // server's name; a prompt cancelled or failed opens the page with the
    // session withheld for that opening, so that its card shows, and
    // {signIn: true} opens it so without a prompt; a key the server
    // refuses is forgotten and rejects, as do the key's other failures.
    // With {login: true} it logs in by fingerprint first, and resolves
    // false without opening where the prompt was dismissed.
    private fun open(args: JSONArray, answer: Answer) {
        val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
        val url = string(args, 1)
        val base = s.opening(url) ?: throw BridgeException(R.string.err_open_url)
        Origins.of(base) ?: throw BridgeException(R.string.err_open_url)
        val opts = args.optJSONObject(2)
        // an invitation's code goes to no server whose CA key, confirmed or learned, is not the link's (contract version 14);
        // the page gives the link's as `ca`, and a learned one it does not know
        if (s.otherCa(opts?.optString("ca").orEmpty())) throw BridgeException(R.string.err_open_url, code = "ca_other")
        if (Addresses.phoneServer(base)) {
            // the server on this phone: opened only where the add-on says it runs, for another app may listen at its port
            io.execute {
                val runs = runCatching { addon?.serves() }.getOrNull() == true
                main.post {
                    try {
                        if (!runs) throw BridgeException(R.string.err_core_not_running)
                        openAt(s, url, base, opts, answer)
                    } catch (e: Exception) {
                        answer.fail(e)
                    }
                }
            }
        } else if (host.routes(s)) {
            openByWay(s, url, base, opts, answer)
        } else {
            openAt(s, url, base, opts, answer)
        }
    }

    // openAt opens [s] at [base], the address [url] is at, the page at its origin.
    private fun openAt(s: Server, url: String, base: String, opts: JSONObject?, answer: Answer) {
        whereLoaded(s, base, answer) { now, at ->
            val origin = Origins.of(at) ?: throw BridgeException(R.string.err_open_url)
            val go = { withheld: Boolean ->
                answer.ok(true)
                opened = Opened(now.id, origin, at, withheld)
                host.open(at + url.removePrefix(base))
                // the revoke codes at the address opened, in the background (D112-A); the user's tap opened it, plain or not
                onIo { if (!exited.get()) runCatching { codes.post(now, at, tapped = true) } }
            }
            openAs(now, at, opts, answer, go)
        }
    }

    // openByWay opens [s] by the way that holds now (Routes.choose), the page at its public address, the app's requests at
    // the way's; where no way holds, as at [base] without ways, which says why.
    private fun openByWay(s: Server, url: String, base: String, opts: JSONObject?, answer: Answer) {
        io.execute {
            val way: Route?
            val now: Server
            val public = Routes.publicUrl(s)
            try {
                way = servers.chooseWay(s, host.network()) { u, via -> prober.probe(listOf(u), s.pin, via).single() }
                now = servers.get(s.id) ?: s
                if (public != null) host.take(public, way)
                if (way != null) {
                    var why: Exception = Unproven("no proof")
                    if (!api.proves(way.api, now.pin, again = true, unreached = { why = Addresses.unreached(it) }) { why = it }) throw why
                }
            } catch (e: Exception) {
                if (public != null) host.take(public, null)
                answer.fail(e)
                return@execute
            }
            main.post {
                try {
                    val public = Routes.publicUrl(now)
                    val origin = public?.let(Origins::of)
                    if (way == null || public == null || origin == null) return@post openAt(now, url, base, opts, answer)
                    openAs(now, way.api, opts, answer) { withheld ->
                        answer.ok(true)
                        opened = Opened(now.id, origin, public, withheld)
                        host.load(now, public, way, public + url.removePrefix(base))
                        onIo { if (!exited.get()) runCatching { codes.post(now, way.api, tapped = true) } }
                    }
                } catch (e: Exception) {
                    answer.fail(e)
                }
            }
        }
    }

    // withLearned adds to [results], a probe of [urls], the ways at home that the app learned of [saved], where neither its
    // public address nor another of [urls] answers for it: the box's addresses (D45-A), each a result of its own, else the
    // reverse proxy's (D53-A), where the public address answers under its own name and its result takes the other's place.
    // The list then opens the server by it, and what the app asks of the public address meanwhile goes there too.
    private fun withLearned(saved: Server?, urls: List<String>, pin: Pin?, results: List<ProbeResult>): List<ProbeResult> {
        val s = saved?.takeIf(host::routes) ?: return results
        val public = Routes.publicUrl(s)?.takeIf { it in urls } ?: return results
        host.take(public, null)
        if (results.any { Addresses.good(s, it) }) return results
        val learned = Routes.learned(s).filter { it !in urls }
        val found = prober.probe(learned, pin).filter { Addresses.good(s, it) }
        if (found.isNotEmpty()) return results + found
        for (via in Routes.proxies(s)) {
            val there = prober.probe(listOf(public), pin, via).single()
            if (Addresses.good(s, there)) {
                host.take(public, Route(true, public, via))
                return results.map { if (it.url == public) there else it }
            }
        }
        return results
    }

    // learnHome asks the server [id], over the session held, at [base], an `https://` address, where it is reached at home
    // (D45-A, D53-A), and keeps what it tells, before the public address is lost; nothing of a server without a public
    // address, and a failure changes nothing.
    private fun learnHome(id: String, base: String) {
        if (exited.get()) return
        runCatching {
            val s = servers.get(id) ?: return
            if (!s.remote.startsWith("https://") || !base.startsWith("https://") || !s.has(base)) return
            val token = sessions.held(s) ?: return
            api.home(base, s.pin, token)?.let { servers.home(s.id, s.node, it.box, it.proxy) }
        }
    }

    // whereLoaded runs [then] with the address a page of [s] is loaded from for [base] (Addresses.opened): at once, with
    // [base], for a server without a CA; for one with, once the address has shown again that it is the server's, before
    // any prompt, a plain one asked for its redirect alone. Otherwise [answer] fails with why, and nothing is opened.
    private fun whereLoaded(s: Server, base: String, answer: Answer, then: (Server, String) -> Unit) {
        if (s.pin.signer.isEmpty()) {
            then(s, base)
            return
        }
        io.execute {
            val at: String
            val now: Server
            try {
                at = Addresses.opened(s, base, prober, api)
                // the record as the probe left it: the address a redirect led to is one of the server's for this run
                now = servers.get(s.id) ?: s
            } catch (e: Exception) {
                answer.fail(e)
                return@execute
            }
            main.post {
                try {
                    then(now, at)
                } catch (e: Exception) {
                    answer.fail(e)
                }
            }
        }
    }

    // openAs opens [s] at [base] as the call's [opts] or the server's rule says; [go] opens the page.
    private fun openAs(s: Server, base: String, opts: JSONObject?, answer: Answer, go: (Boolean) -> Unit) {
        when {
            opts?.opt("signIn") == true -> go(true)
            opts?.opt("login") == true -> fingerprint(s, base, answer) { session -> if (session == null) answer.ok(false) else go(false) }
            else -> io.execute {
                // the store and the sealed session are read off the main thread
                val rule: Opening
                val rebind: Boolean
                try {
                    val kept = logins.get(s.id)
                    kept?.let { bindGone(s, it) } // D153-C
                    val now = logins.get(s.id)
                    rule = Opening.of(s.ask, now != null, sessions.where(s), owed(s, now))
                    // D155-C: a login kept before binding, at a server that can bind, opens the card at its first use
                    rebind = rule == Opening.LOGIN && Origins.keyAllowed(base) &&
                        logins.get(s.id)?.let { !it.bound } == true && bindable(s, base)
                } catch (e: Exception) {
                    answer.fail(e)
                    return@execute
                }
                main.post { tap(s, base, rule, rebind, answer, go) }
            }
        }
    }

    // tap opens [s] at [base] as [rule] says, on the main thread, where the
    // prompt shows; [go] opens the page, the session withheld or not. Over
    // plain HTTP, in the home network too, the key is not sent (D36-A, D26-A): the
    // card opens, and says why.
    private fun tap(s: Server, base: String, rule: Opening, rebind: Boolean, answer: Answer, go: (Boolean) -> Unit) {
        try {
            when {
                rule == Opening.OPEN -> go(false)
                rule == Opening.ASK -> biometric.unlock(texts.get(R.string.login_title, s.name)) { passed -> go(!passed) }
                // D166-A: no key over any plain HTTP (AP ServerTrust, D26-A): the page opens with the session, still owed
                rule == Opening.TRADE -> if (!Origins.keyAllowed(base)) go(false) else retrade(s, base, go)
                !Origins.keyAllowed(base) -> go(true)
                rebind -> go(true) // the card asks for the password once, then keeps a bound login (D155-C)
                else -> fingerprint(s, base, answer) { session -> go(session == null) }
            }
        } catch (e: Exception) {
            answer.fail(e)
        }
    }

    // owed reports whether the session held for [s] is owed a trade for one
    // of the key of [kept], the login kept there (Sessions.owed, D166-A,
    // D168-A): the note settled and read anew, for the key of the login kept now.
    private fun owed(s: Server, kept: KeptLogin?): Boolean = sessions.owed(s, kept)

    /**
     * owes reports whether Open at start, which is no tap, finds the session
     * held for [s] owed a trade (Opening.TRADE, AP MobileApp D166-A, D168-A) at
     * [url], the address it opens: then it has [retrade] make it before the
     * page opens, as a tap does. Read off the main thread.
     */
    fun owes(s: Server, url: String): Boolean {
        val kept = logins.get(s.id)
        return Origins.keyAllowed(url) && Opening.of(s.ask, kept != null, sessions.where(s), owed(s, kept)) == Opening.TRADE
    }

    /**
     * retrade makes a session of the kept login's key in place of the one
     * held for [s], owed that trade (Opening.TRADE; AP MobileApp, D166-A):
     * the login's prompt asked once, whatever the server's ask, the key
     * opened behind it, and the session made at [base] and held, the one
     * before ended ahead of the new one's check (Sessions.trade, which clears
     * the note); then [go] opens the page with the session held, on the main
     * thread, as a tap's opening by fingerprint does. Where the trade fails
     * again, the page opens with the session held before, still owed, so that
     * the next opening tries again, unless the key can make none (refused,
     * or gone from the phone), whose note is waived (Sessions.waive), since
     * the prompt would be asked in vain. A prompt cancelled or failed opens the page at its
     * card, the session withheld for that opening, as each prompt of a tap's
     * does, and still owed. None of them ends the session or turns the login
     * off, the rules of the opening by fingerprint judging a dead key when no
     * session is held (D142-A, D153-C).
     */
    fun retrade(s: Server, base: String, go: (Boolean) -> Unit) {
        val kept = logins.get(s.id)
        if (kept == null || !Revoker.matches(s, kept)) return go(false)
        onIo {
            try {
                appKey.open(texts.get(R.string.login_title, s.name), s.id, kept) { r ->
                    when (r) {
                        is AppKey.Result.Opened ->
                            runCatching { sessions.trade(s, base, r.secret.key, r.secret.id.takeIf { it > 0 } ?: kept.keyId, hold = true) }
                        is AppKey.Result.Gone -> sessions.waive(s, kept.keyId) // the login opens no more: asked in vain
                        else -> {}
                    }
                    main.post { go(r is AppKey.Result.Dismissed) }
                }
            } catch (e: Exception) {
                main.post { go(false) }
            }
        }
    }

    // release gives the page of the opening [o] the sessions held from now
    // on, once it has a session of its own (setToken, login.fingerprint):
    // a reload no longer shows its card. A later opening is left as it is.
    private fun release(o: Opened) {
        if (o.withheld) current.compareAndSet(o, o.copy(withheld = false))
    }

    // fingerprint asks for the fingerprint, opens the server's kept key in
    // a step of its own (under the app key, or with its own for a login
    // kept before it), makes a session with it at url and keeps it as the
    // server's choice says; then gets the session, on the main thread, or
    // null where the prompt was dismissed. A key the server refuses, or
    // that opens no more, is forgotten and fails the answer.
    private fun fingerprint(s: Server, url: String, answer: Answer, then: (String?) -> Unit) {
        if (!Origins.keyAllowed(url)) throw BridgeException(R.string.err_plain_login)
        val kept = logins.get(s.id) ?: throw BridgeException(R.string.err_no_login)
        if (!Revoker.matches(s, kept)) {
            forgetLeavingKey(s, kept)
            throw BridgeException(R.string.err_login_changed)
        }
        onIo {
            try {
                if (bindGone(s, kept)) throw BridgeException(R.string.err_key_invalidated) // D153-C
                if (!kept.bound && bindable(s, url)) throw BridgeException(R.string.err_rebind) // D155-C
                openKept(s, url, kept, answer, then)
            } catch (e: Exception) {
                answer.fail(e)
            }
        }
    }

    // openKept opens the kept login of [s] for fingerprint, on io, and
    // makes the session with it; the session is checked at once, as
    // setToken checks a page's (D102-A, F43): its id learnt before the page
    // opens, so that nothing forgets it unrecorded, and the keys and
    // sessions left there revoked as at any check. A session it replaces
    // is ended there first (D127-A), before that check, which would revoke
    // it by its id and make the server refuse the logout; the page waits
    // for both. One made from the same key, the server ended with this
    // one's making, and is not logged out (D100-A). Whoever's the session
    // replaced is, and the sessions noted there, any user's, end with it
    // (Sessions.login, AP MobileApp D169-C).
    private fun openKept(s: Server, url: String, kept: KeptLogin, answer: Answer, then: (String?) -> Unit) {
        appKey.open(texts.get(R.string.login_title, s.name), s.id, kept) { r ->
            when (r) {
                is AppKey.Result.Opened -> try {
                    val session = api.loginKey(url, s.pin, r.secret.key)
                    val keyId = r.secret.id.takeIf { it > 0 } ?: kept.keyId
                    sessions.login(s, session, url, keyId) // ends every other session held or noted there, before the check
                    main.post { then(session) }
                } catch (e: ServerApi.Refused) {
                    // D142-A: the key's id is noted as left, marked refused, with no code, as Turn off notes it
                    runCatching { left.refused(s.id, kept.user, r.secret.id.takeIf { it > 0 } ?: kept.keyId) }
                    forgetLogin(s.id)
                    answer.fail(BridgeException(R.string.err_key_refused))
                } catch (e: BindGone) {
                    forgetLeavingKey(s, kept) // D153-C
                    answer.fail(BridgeException(R.string.err_key_invalidated))
                } catch (e: ServerApi.PhoneOff) {
                    answer.fail(e) // nothing was sent: said as it is, not as what a server answered
                } catch (e: IOException) {
                    answer.fail(BridgeException(R.string.err_server, why(e)))
                } catch (e: Exception) {
                    answer.fail(e)
                }
                is AppKey.Result.Gone -> {
                    forgetLeavingKey(s, kept)
                    answer.fail(BridgeException(R.string.err_key_invalidated))
                }
                is AppKey.Result.Failed -> answer.fail(BridgeException(R.string.err_storage, reason(r.error)))
                else -> main.post { then(null) }
            }
        }
    }

    // proofAt is the server and the address of a proof's message (proofStart,
    // proofFinish; D162-A): the server's own address, the one the probe
    // found, never one of plain HTTP outside the private ranges (the proof is
    // the password's, not the key: it is left as it was).
    private fun proofAt(args: JSONArray): Pair<Server, String> {
        val s = servers.get(string(args, 0)) ?: throw BridgeException(R.string.err_no_server)
        val url = string(args, 1)
        if (s.opening(url) != url) throw BridgeException(R.string.err_open_url)
        if (Origins.plainOutside(url)) throw BridgeException(R.string.err_plain)
        return s to url
    }

    // proved is the end of a proof as the page gets it: the proof, a string, or the pending step, an object (AP AppPages v1.1, Block 5).
    private fun proved(p: ServerApi.Proved): Any = when (p) {
        is ServerApi.Proved.Proof -> p.proof
        is ServerApi.Proved.Step -> p.step
    }

    // ended is a sign-in's end as the page gets it: the pending step, the user signed in, or `failed`.
    private fun ended(done: SignIn.Done): JSONObject = when {
        done.step != null -> JSONObject().put("step", done.step)
        done.user != null -> JSONObject().put("user", done.user)
        else -> JSONObject().put("failed", true)
    }

    // relay sends a proof's message in the background (D162-A): a refusal of
    // the server's rejects with its words, its code and its params, which the
    // page reads (login_wrong, a wrong password), any other failure with the
    // server's words.
    private fun relay(answer: Answer, work: () -> Any?) = background(answer) {
        try {
            work()
        } catch (e: ServerApi.Refused) {
            throw BridgeException(R.string.err_server, reason(e), code = e.code, params = e.params)
        } catch (e: ServerApi.Failed) {
            throw BridgeException(R.string.err_server, reason(e), code = e.code, params = e.params)
        } catch (e: Unproven) {
            throw e
        } catch (e: ServerApi.PhoneOff) {
            throw e
        } catch (e: IOException) {
            throw BridgeException(R.string.err_server, reason(e))
        }
    }

    // keep keeps the login by fingerprint for the session held at [s], at
    // [url], the address the page was opened at (login.keep, the page just
    // signed in) or the one the connect page's probe found (keep, Store
    // login): the user's name from the session, a key of the user's made
    // with it, with [proof], a proof of the password, where the page made one
    // (D162-A), then the prompt, which opens the app key, or makes it the
    // first time, to seal the key under, its revoke code beside its id
    // (D112-A); a prompt not passed revokes the key again and resolves false.
    // A server that asks for the password first (403 password_needed, AP
    // KeyLife v1.3, D30-A) is said in plain words, the refusal's code and
    // params handed to the page, which asks for the password and keeps again
    // with its proof (D162-A), sent beside the key's bind_key and bind_proof
    // where the server can bind.
    // A login kept bound then has the password's session traded for one of its
    // key, as [trade] says (D165-A): where that fails the login stays kept, the
    // password's session held, and the answer is true; the session is noted
    // as owed the trade, which the next opening makes (D166-A), as it is for
    // a page that takes none.
    private fun keep(s: Server, url: String, answer: Answer, trade: Trade, proof: String = "") {
        // no key is made over plain HTTP, in the home network too (AP ServerTrust, D27-A): it would arrive in the clear
        if (!Origins.keyAllowed(url)) throw BridgeException(R.string.err_plain_login)
        if (!biometric.canStrong()) throw BridgeException(R.string.err_no_biometric)
        val session = sessions.held(s) ?: throw BridgeException(R.string.err_no_session)
        // a bound login is renewed by Turn off and Store login: a new pair made in its place would sign the old key's
        // requests with the wrong key and leave the login dead (AP MobileApp v1.7, Block 22)
        if (logins.get(s.id)?.bound == true) throw BridgeException(R.string.err_bound_keep)
        io.execute {
            val user: String
            val key: ServerApi.Key
            val old = logins.get(s.id)
            val alias = BindKey.alias(s.id)
            // a server that can bind gets a key bound to the phone (D155-C); an older one keeps the login as before
            val bind = bindable(s, url)
            try {
                user = api.me(url, s.pin, session)
                key = if (bind) {
                    val spki = Base64.getUrlEncoder().withoutPadding().encodeToString(bindKeys.make(alias))
                    proofs.proof.forgetKey(alias)
                    try {
                        api.createKey(url, s.pin, session, user, takeBytes(keyLabel, MAX_LABEL), spki, alias, proof)
                    } catch (e: Exception) {
                        runCatching { bindKeys.delete(alias) } // the pair of a key never made
                        throw e
                    }
                } else {
                    api.createKey(url, s.pin, session, user, takeBytes(keyLabel, MAX_LABEL), proof = proof)
                }
            } catch (e: ServerApi.Refused) {
                answer.fail(BridgeException(R.string.err_no_session))
                return@execute
            } catch (e: ServerApi.Failed) {
                // the refusal's code and params handed on (password_needed, password_proof_wrong), its words plain
                // where it asks for the password, never the server's raw text there
                val text = if (e.code == ServerApi.PASSWORD_NEEDED) BridgeException(R.string.err_password_needed, code = e.code, params = e.params) else null
                answer.fail(text ?: BridgeException(R.string.err_server, reason(e), code = e.code, params = e.params))
                return@execute
            } catch (e: ServerApi.PhoneOff) {
                answer.fail(e)
                return@execute
            } catch (e: IOException) {
                answer.fail(BridgeException(R.string.err_server, why(e)))
                return@execute
            }
            val undo = {
                if (bind) runCatching { bindKeys.delete(alias) }
                left.undoKey(s.id, url, s.pin, session, user, key.id, key.token)
            }
            if (exited.get()) {
                // D134-A: the list's Exit came while the key was made: no prompt; the key is noted as left, for the next start
                undo()
                answer.ok(false)
                return@execute
            }
            val step = appKey.step()
            try {
                step.keep(texts.get(R.string.login_keep_title, s.name), s.id, s.node, s.fp, user, LoginSecret(key.token, key.id), bind) { r ->
                    step.close()
                    when (r) {
                        AppKey.Result.Kept -> try {
                            if (old != null) endOldKey(s, url, old, key.id) // D155-C: the login kept before is ended
                            keeper.move(s.id, SessionKeeper.memoryFor(s.ask, true))
                            main.post { host.privacy() }
                            // D165-A: the password's session traded for one of the key just kept bound; null where it failed,
                            // and for a page that takes none, the session then owed the trade, for the next opening (D166-A)
                            val traded = when {
                                !bind -> null
                                trade == Trade.NONE -> null.also { sessions.owe(s, key.id) }
                                else -> sessions.trade(s, url, key.token, key.id, hold = trade == Trade.APP)
                            }
                            answer.ok(if (trade == Trade.PAGE && traded != null) traded else true)
                        } catch (e: Exception) {
                            answer.fail(BridgeException(R.string.err_storage, reason(e)))
                        }
                        is AppKey.Result.Failed -> {
                            undo()
                            answer.fail(BridgeException(R.string.err_storage, reason(r.error)))
                        }
                        else -> {
                            undo()
                            answer.ok(false)
                        }
                    }
                }
            } catch (e: Exception) {
                step.close()
                undo()
                answer.fail(BridgeException(R.string.err_storage, reason(e)))
            }
        }
    }

    /**
     * Trade is who takes the session made from a key just kept bound, in place
     * of the password's (AP MobileApp, D165-A): the app itself, at Store login,
     * where no page holds the session; the page, whose login.keep(true) is
     * answered the session for its setToken, which ends the password's once
     * the page holds the new one, so that no request of the page's meets a
     * session ended under it; or nobody, for a page that does not take one,
     * which keeps the password's session, owed the trade the next opening
     * makes (D166-A).
     */
    private enum class Trade { APP, PAGE, NONE }

    // forget turns a server's login off (Turn off, AP MobileApp F6), at
    // url, the address the probe chose: the key revoked with the session the
    // app holds there, without the prompt, else with the key itself after
    // the prompt once; then the session signed out and the login forgotten,
    // the prompt or the server failing or not, a key not revoked left
    // (Revoker); the answer says whether the server revoked the key, or refused
    // it, revoked or given a new secret elsewhere (refused, D137-A).
    private fun forget(id: String, url: String, answer: Answer) {
        io.execute {
            val k = byKey()
            try {
                revoker.turnOff(id, url, k) { off ->
                    main.post { host.privacy() }
                    // pending: what Turn off left waits for its revoke code (contract version 6)
                    answer.ok(
                        JSONObject().put("revoked", off.outcome == Revoker.Outcome.REVOKED).put("left", off.outcome == Revoker.Outcome.LEFT)
                            .put("refused", off.outcome == Revoker.Outcome.REFUSED) // D137-A
                            .put("pending", off.pending),
                    )
                }
            } catch (e: Exception) {
                k.close()
                answer.fail(e)
            }
        }
    }

    // remove forgets a server (Revoker.remove): a kept login is turned off
    // first, at url or the address that answers, as forget turns it off (AP
    // MobileApp, Block 14), else the session signed out there (D69-A), then
    // the server, its certificate, its session and its login go. The answer
    // says whether the login's key was revoked (revoked), the ids of the
    // phone's keys still valid there (keys: its unrevoked, the login's among
    // them where it could not be revoked) and of its sessions (sessions: its
    // unended, the one signed out among them where the server did not end
    // it, contract version 5), and whether the login's key went without its
    // id being known (local).
    private fun remove(id: String, url: String, answer: Answer) {
        io.execute {
            val k = byKey()
            val remote = servers.get(id)?.remote.orEmpty()
            try {
                revoker.remove(id, url, k) { r ->
                    r.fold({ removed ->
                        closePages(id, remote)
                        answer.ok(
                            JSONObject()
                                .put("revoked", removed.off?.outcome == Revoker.Outcome.REVOKED)
                                .put("keys", JSONArray(removed.keys))
                                .put("sessions", JSONArray(removed.sessions))
                                .put("local", removed.off?.outcome == Revoker.Outcome.LOCAL)
                                .put("refused", JSONArray(removed.refused)) // D139-A
                                // the login's key refused with no id known: nothing to name, said apart (D139-A)
                                .put("refusedUnknown", removed.off?.let { it.outcome == Revoker.Outcome.REFUSED && !it.noted } ?: false)
                                .put("pending", removed.pending),
                        )
                    }, { e -> answer.fail(e) })
                }
            } catch (e: Exception) {
                k.close()
                answer.fail(e)
            }
        }
    }

    // forgetAll turns every kept login off as forget does, one server after
    // the other (AP MobileApp, D56-A), in one step of the app key, so that
    // the fingerprint is asked once for every login under it (D63-A); the
    // answer names the servers whose key was revoked and those that keep
    // one (contract version 4).
    private fun forgetAll(answer: Answer) {
        io.execute {
            val k = byKey(forgetAll = true)
            try {
                revoker.forgetAll(k) { done ->
                    main.post { host.privacy() }
                    answer.ok(
                        JSONObject().put("revoked", JSONArray(done.revoked)).put("left", JSONArray(done.left)).put("local", JSONArray(done.local))
                            .put("pending", JSONArray(done.pending)).put("refused", JSONArray(done.refused)), // D139-A
                    )
                }
            } catch (e: Exception) {
                k.close()
                answer.fail(e)
            }
        }
    }

    // byKey opens the kept logins' keys after the prompt for one run of
    // Turn off, Remove or Forget all: one step of the app key, which the
    // run ends (Revoker.byKey); the prompt on the main thread and the rest
    // on io, titled for its server, but Forget all's one prompt for the
    // app key, which opens every server's login. A key that does not open is
    // said in the log and counts as not opened.
    private fun byKey(forgetAll: Boolean = false): Revoker.ByKey = Revoker.byKey(appKey.step(), { s, kept ->
        if (forgetAll && kept.byApp) texts.get(R.string.login_forget_all_title) else texts.get(R.string.login_off_title, s.name)
    }, log)

    // onIo runs [work] on io; where io takes nothing more, nothing, and the
    // app key a step still holds is dropped.
    private fun onIo(work: () -> Unit) {
        try {
            io.execute(work)
        } catch (e: RejectedExecutionException) {
            // the activity went: its pages wait for nothing
            appKey.dropAll()
        }
    }

    // forgetLeavingKey forgets the login kept for [s] whose key stays valid
    // at the server (the phone no longer opens it, or the certificate was
    // trusted anew), the key left by its id to revoke with the next session
    // there (D57-A); not for a server whose node changed, whose key is
    // another server's.
    private fun forgetLeavingKey(s: Server, kept: KeptLogin) {
        if (kept.node == s.node) runCatching { left.add(s.id, kept.user, kept.keyId, kept.code) }
        forgetLogin(s.id)
    }

    // forgetPhoneEntries forgets the entries of the server on this phone, whose data is gone, then calls [then]: those at the
    // phone itself asking no server; one at another address as Remove does, since a server there may be another that has the
    // same CA key (a backup restored with its key), whose key and session are revoked where it answers, else their codes kept.
    private fun forgetPhoneEntries(ca: String, then: () -> Unit) =
        PhoneEntries.forget(PhoneEntries.of(servers.list(), ca), ::forgetPhoneEntry, ::removePhoneEntry, then)

    // forgetPhoneEntry forgets the entry [s] on the phone alone: its login, session and pin, and what was noted of it.
    private fun forgetPhoneEntry(s: Server) {
        servers.remove(s.id)
        sessions.forget(s.id)
        forgetLogin(s.id)
        closePages(s.id, s.remote)
    }

    // removePhoneEntry removes [s] as Remove does, then calls [next]; where that fails, the entry stays.
    private fun removePhoneEntry(s: Server, next: () -> Unit) {
        val k = byKey()
        val failed = { e: Throwable -> log.warn("core: an entry of the deleted server stays: ${e.javaClass.simpleName}") }
        try {
            revoker.remove(s.id, "", k) { r ->
                r.fold({ closePages(s.id, s.remote) }, failed)
                next()
            }
        } catch (e: Exception) {
            k.close()
            failed(e)
            next()
        }
    }

    // closePages keeps no page of a server that is gone: none for a restore, no offer, no way taken to it.
    private fun closePages(id: String, remote: String) {
        current.getAndUpdate { o -> o?.takeIf { it.id != id } }
        offers.forget(id)
        main.post {
            host.unroute(id, remote)
            host.privacy()
        }
    }

    // forgetLogin forgets the server's kept login and its Keystore key.
    private fun forgetLogin(id: String) {
        logins.forget(id)
        runCatching { keys.delete(LoginKey.alias(id)) }
        // D153-C: the signing key goes with the kept login, whichever way it goes
        runCatching { bindKeys.delete(BindKey.alias(id)) }
        proofs.proof.forgetKey(BindKey.alias(id))
    }

    // bindGone turns off the bound login [kept] of [s] where the phone no longer gives its signing key (the screen lock
    // turned off, the key taken back; D153-C), as Turn off does: the login forgotten, its key ended by its revoke code,
    // left noted for the next contact; it reports whether it did.
    private fun bindGone(s: Server, kept: KeptLogin): Boolean {
        if (!kept.bound || bindKeys.has(BindKey.alias(s.id))) return false
        dropBound(s, kept)
        return true
    }

    // dropBound turns the bound login off for good, its signing key being gone, as Turn off does.
    private fun dropBound(s: Server, kept: KeptLogin) {
        forgetLeavingKey(s, kept)
        keeper.move(s.id, false)
    }

    // endOldKey ends the key of the login kept before, [old], which a new login kept for [s] replaced (D155-C), by its
    // revoke code, which needs no session: a session's refusal (401) says nothing of the old key, and a 404 may be another
    // user's. A code the server did not take (or none known) leaves the key noted with it, as a login forgotten does.
    private fun endOldKey(s: Server, url: String, old: KeptLogin, newId: Long) {
        if (old.keyId <= 0 || old.keyId == newId || old.node != s.node || old.user.isEmpty()) return
        val taken = old.code.isNotEmpty() && !exited.get() && api.revokeCode(url, s.pin, old.code) == ServerApi.Taken.TAKEN
        if (!taken) runCatching { left.add(s.id, old.user, old.keyId, old.code) }
    }

    // bindable says whether the server [s] at [url] can bind a login to the phone (`key_proof` among its healthz features),
    // asked at most once a minute per address; false where it does not answer.
    private fun bindable(s: Server, url: String): Boolean {
        val origin = Origins.of(url) ?: return false
        val now = System.currentTimeMillis()
        bindCache[origin]?.let { (at, v) -> if (now - at < BIND_CACHE_MS) return v }
        return try {
            api.canBind(url, s.pin).also { bindCache[origin] = now to it }
        } catch (e: IOException) {
            false
        }
    }

    private val bindCache = java.util.concurrent.ConcurrentHashMap<String, Pair<Long, Boolean>>()

    // resync learns the server's clock again with a GET /healthz of its own, whose Date is noted as every answer's of
    // ServerApi is, and at an http:// address not kept (KeyProof.note, D32-A); not more than once in 10 s per address, the
    // clock learnt then being the one to use
    private fun resync(url: String, pin: Pin) {
        val origin = Origins.of(url) ?: return
        val now = System.currentTimeMillis()
        val last = resynced[origin]
        if (last != null && now - last < RESYNC_MS) return
        api.canBind(url, pin)
        resynced[origin] = now
    }

    private val resynced = java.util.concurrent.ConcurrentHashMap<String, Long>()

    // proofOf is the signature of the bound login of the page [o] is for, null for none. With [resync] the phone first learns
    // the server's clock again from its own request (D161-C): never from the page. A signing key
    // gone for good turns the login off (D153-C); any other failure of the Keystore is a failure of this call alone, and the
    // login stays (a locked phone fails to sign).
    private fun proofOf(o: Opened, resync: Boolean): JSONObject? {
        if (exited.get()) throw ServerApi.StoppedIO() // after Exit an answer of null would read as "not bound" (D134-A)
        val s = servers.get(o.id) ?: return null
        val kept = logins.get(s.id) ?: return null
        if (bindGone(s, kept)) throw BridgeException(R.string.err_key_invalidated)
        // no signature for a page whose address does not show it is the server's (AP ServerTrust)
        // without a word of the proof or the network, the address is a plain one of a server with a CA
        var why: Exception = Unproven("plain")
        val at = host.base(o)
        if (!api.proves(at, s.pin, unreached = { why = Addresses.unreached(it) }) { why = it }) throw why
        val bound = proofs.boundOfServer(s.id) ?: return null
        if (resync) resync(at, s.pin)
        val page = try {
            proofs.proof.page(bound.alias, at, bound.keyId)
        } catch (e: KeyInvalidated) {
            dropBound(s, kept)
            throw BridgeException(R.string.err_key_invalidated)
        }
        return JSONObject().put("w", page.window).put("s", page.signature).put("off", page.offsetMs)
    }

    // why is a failure as the page is told it: a clock the server found off, in the app's words, else the reason.
    private fun why(e: Throwable): String = when (e) {
        is ClockOff -> if (e.ahead) texts.get(R.string.err_clock_ahead, e.offset) else texts.get(R.string.err_clock_behind, -e.offset)
        is Unproven -> texts.get(e.text)
        else -> reason(e)
    }

    private fun background(answer: Answer, work: () -> Any?) {
        io.execute {
            try {
                answer.ok(work())
            } catch (e: Exception) {
                answer.fail(e)
            }
        }
    }

    private fun message(e: Throwable): String = when (e) {
        is BridgeException -> e.message(texts)
        is Unproven -> texts.get(e.text)
        is ServerApi.PhoneOff -> texts.get(R.string.err_core_not_running)
        is Told -> e.message.orEmpty()
        else -> texts.get(R.string.err_internal, e.message ?: e.javaClass.simpleName)
    }

    private inner class Answer(private val id: Long, private val reply: Reply) {
        fun ok(value: Any?) = post(JSONObject().put("id", id).put("result", value ?: JSONObject.NULL))

        // a refusal of the server's passed on carries its code and params beside the words (within version 7 on 0.18 and 9 on 0.19, D162-A)
        fun fail(e: Throwable) = post(
            JSONObject().put("id", id).put("error", message(e)).apply {
                if (e is BridgeException && e.code.isNotEmpty()) put("code", e.code).put("params", e.params ?: JSONObject())
                if (e is Told && e.code.isNotEmpty()) {
                    put("code", e.code)
                    e.params?.let { put("params", it) }
                }
            },
        )

        private fun post(o: JSONObject) {
            val s = o.toString()
            if (Looper.myLooper() == main.looper) reply.post(s) else main.post { reply.post(s) }
        }
    }

    private companion object {
        const val DISCOVER_MS = 5000L
        const val MIN_DISCOVER_MS = 500L
        const val MAX_DISCOVER_MS = 60_000L
        const val MAX_URLS = 16
        const val MAX_TOKEN = 4096
        const val MAX_LABEL = 64
        const val BIND_CACHE_MS = 60_000L
        const val RESYNC_MS = 10_000L

        fun bad() = BridgeException(R.string.err_bad_call)

        fun reason(e: Throwable): String = e.message ?: e.javaClass.simpleName

        // takeBytes is s cut to at most max bytes of UTF-8, between characters: the server's limit of a label.
        fun takeBytes(s: String, max: Int): String {
            var n = 0
            val b = StringBuilder()
            for (ch in s) {
                n += ch.toString().toByteArray(Charsets.UTF_8).size
                if (n > max) break
                b.append(ch)
            }
            return b.toString()
        }

        fun string(args: JSONArray, i: Int): String = args.opt(i) as? String ?: throw bad()

        fun strings(a: JSONArray): List<String> = List(a.length()) { i -> a.opt(i) as? String ?: throw bad() }
    }
}
