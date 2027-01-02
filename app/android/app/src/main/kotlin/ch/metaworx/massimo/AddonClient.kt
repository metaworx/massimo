// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.os.RemoteException
import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.ExecutionException
import java.util.concurrent.Executor
import java.util.concurrent.FutureTask
import java.util.concurrent.TimeUnit
import java.util.concurrent.locks.ReentrantLock
import kotlin.concurrent.withLock
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * AddonClient is the app's side of the link to the add-on "Massimo Server" (AP MobileApp v2.0, Block 7; docs/app.md, "The
 * server on the phone"): it binds the add-on where it may, speaks to it, says whether the app is in front and passes on what
 * it says. Before it binds, the add-on is checked ([AddonRule.trust]): a package of the add-on's name that is signed with
 * another key is never bound and nothing is sent to it, and the check is made again when the binder is there. The first call
 * is `protocol()`, and where the two differ, nothing else is called.
 *
 * Everything runs on [worker], one thread, which the calls of the page wait for on their own: no binder call and no wait for
 * the connection is made on the main thread. A connection that is not there within [timeoutMs] is [AddonState.UNREACHABLE].
 */
class AddonClient(
    private val host: AddonHost,
    private val worker: Executor,
    private val log: Logger,
    private val timeoutMs: Long = CONNECT_MS,
) {
    // written by the worker and by what Android says of the connection, on its own thread
    private val lock = ReentrantLock()
    private val changed = lock.newCondition()
    private var generation = 0
    private var arrived: IMassimoServer? = null
    private var refused = false

    // the worker's alone
    private var bound = false
    private var server: IMassimoServer? = null
    private var listener: IMassimoServerListener? = null
    private var attached: Pair<IMassimoServer, IMassimoServerListener>? = null // what drop detaches, a half-made link's too
    private var state = AddonState.UNREACHABLE
    private var last: JSONObject? = null
    private var front = false
    private var lost = false // the add-on's process went: the next ask binds anew and does not wait for Android
    private var told = ""

    private val listeners = CopyOnWriteArrayList<(JSONObject) -> Unit>()

    /** served is [serves] by what the add-on said last, for the main thread, which waits for nothing. */
    @Volatile
    var served = false
        private set

    /** foreground says that the app is in front (`ProcessLifecycleOwner`), or no longer is; it binds the add-on at the first of it. */
    fun foreground(on: Boolean) = worker.execute {
        front = on
        val had = server
        if (on) ensure()
        val s = server
        // a binding made just now has been told so already
        if (s != null && (!on || s === had)) attempt { s.foreground(listener!!, on) }
    }

    /** refresh asks the add-on for its status again, what the user answered in the meantime included. */
    fun refresh() = worker.execute {
        ensure()?.let(::fetch)
    }

    /** packageChanged is told that the add-on was installed, updated or removed: the link is made anew. */
    fun packageChanged() = worker.execute {
        drop()
        ensure()
        Unit
    }

    /** status is the status now, the add-on's with `addon`, or nothing but `addon` and the fields' empty values. */
    fun status(): JSONObject = onWorker {
        ensure()?.let(::fetch)
        current()
    }

    /** serves says whether the add-on, asked now over the checked binding, runs the server on this phone ([Addresses.phoneServer]). */
    fun serves(): Boolean = serving(status())

    fun setMode(mode: String): JSONObject = change { it.setMode(mode) }

    /** users is the names of the server's users. */
    fun users(): JSONArray = ask { JSONArray(it.users()) }

    /** createOwner makes the server's first owner: the add-on's answer, `refused` or nothing. */
    fun createOwner(name: String, password: String): JSONObject = ask { JSONObject(it.createOwner(name, password)) }

    /** setPassword sets a user's password, with [secondFactorOff] the second factor off too: the add-on's answer. */
    fun setPassword(name: String, password: String, secondFactorOff: Boolean): JSONObject =
        ask { JSONObject(it.setPassword(name, password, secondFactorOff)) }

    /** setMaintenance switches the server's maintenance mode: the add-on's answer, `on` and `since`. */
    fun setMaintenance(on: Boolean): JSONObject = ask { JSONObject(it.setMaintenance(on)) }

    fun setLan(on: Boolean): JSONObject = change { it.setLan(on) }

    fun setBoot(on: Boolean): JSONObject = change { it.setBoot(on) }

    /** deleteData removes the phone server's data, the server off: the status after. */
    fun deleteData(): JSONObject = change { it.deleteData() }

    /** requireAddon refuses with `err_no_addon` where the add-on does not answer. */
    fun requireAddon() {
        onWorker { ensure() ?: throw BridgeException(R.string.err_no_addon) }
    }

    /** listen adds [l], told the status at each change, on the worker; the result removes it. */
    fun listen(l: (JSONObject) -> Unit): () -> Unit {
        listeners.add(l)
        return { listeners.remove(l) }
    }

    private fun change(call: (IMassimoServer) -> String): JSONObject = ask {
        last = JSONObject(call(it))
        announce()
        current()
    }

    // ask is a call of the add-on's for the page: no add-on, or a link that broke, is `err_no_addon`; the add-on's refusals
    // (a mode that needs an owner the server has not, `err_no_owner`, and the other words of [ServerLink]) are said in the
    // app's words, with their code. Another failure of the call keeps the add-on's.
    private fun <T> ask(call: (IMassimoServer) -> T): T = onWorker {
        val s = ensure() ?: throw BridgeException(R.string.err_no_addon)
        try {
            call(s)
        } catch (e: RemoteException) {
            lose(e)
            throw BridgeException(R.string.err_no_addon)
        } catch (e: SecurityException) {
            lose(e)
            throw BridgeException(R.string.err_no_addon)
        } catch (e: IllegalStateException) {
            val code = e.message
            throw REFUSALS[code]?.let { BridgeException(it, code = code!!) } ?: e
        }
    }

    // ensure is the add-on's binder, checked, bound and spoken to; null where there is none, [state] saying why.
    private fun ensure(): IMassimoServer? {
        val why = AddonRule.trust(host.installed(), host.signatures())
        if (why != null) {
            drop()
            state = why
            announce()
            return null
        }
        server?.let { return it }
        if (lost) drop()
        if (!bound) {
            val g = lock.withLock { generation }
            bound = true // before bind, which may answer at once
            if (!host.bind(connection(g))) {
                lose(null)
                return null
            }
        }
        val raw = await()
        if (raw == null) {
            lose(null)
            return null
        }
        return adopt(raw)
    }

    // adopt is the first words to a binder: the check again, the protocol, the listener and whether the app is in front.
    private fun adopt(raw: IMassimoServer): IMassimoServer? {
        val why = AddonRule.trust(host.installed(), host.signatures())
        if (why != null) {
            drop()
            state = why
            announce()
            return null
        }
        try {
            val speaks = AddonRule.protocol(raw.protocol())
            if (speaks != AddonState.OK) {
                drop()
                state = speaks
                announce()
                return null
            }
            val g = lock.withLock { generation }
            val l = host.listener { json -> heard(g, json) }
            raw.attach(l)
            attached = raw to l
            if (front) raw.foreground(l, true)
            last = JSONObject(raw.status())
            listener = l
            server = raw
            lost = false
            state = AddonState.OK
        } catch (e: RemoteException) {
            lose(e)
            return null
        } catch (e: JSONException) {
            lose(e)
            return null
        } catch (e: RuntimeException) {
            lose(e)
            return null
        }
        announce()
        return raw
    }

    // heard is a status the add-on told the listener of the binding [g].
    private fun heard(g: Int, json: String) = worker.execute {
        if (current(g) && server != null) {
            try {
                last = JSONObject(json)
                announce()
            } catch (e: JSONException) {
                log.warn("add-on: a status could not be read")
            }
        }
    }

    private fun fetch(s: IMassimoServer) {
        attempt { last = JSONObject(s.status()) }
        announce()
    }

    // attempt is a call of the add-on's whose failure ends the binding.
    private inline fun attempt(call: () -> Unit) {
        try {
            call()
        } catch (e: RemoteException) {
            lose(e)
        } catch (e: JSONException) {
            lose(e)
        } catch (e: RuntimeException) {
            lose(e)
        }
    }

    // lose ends the binding that did not work: unreachable until the next ask.
    private fun lose(e: Exception?) {
        e?.let { log.warn("add-on: the link failed: ${it.javaClass.simpleName}") }
        drop()
        state = AddonState.UNREACHABLE
        announce()
    }

    // drop detaches the listener and unbinds, and what the binding said is forgotten; what Android still says of it is not
    // heard. The detach first, while the binding stands: the add-on forgets a client, its being in front with it, only where
    // its listener leaves or its process dies, or where no client at all is bound any more, which another app bound to the
    // add-on keeps from happening.
    private fun drop() {
        attached?.let { (raw, l) -> detach(raw, l) }
        attached = null
        if (bound) {
            host.unbind()
            bound = false
        }
        server = null
        listener = null
        last = null
        lost = false
        lock.withLock {
            generation++
            arrived = null
            refused = false
            changed.signalAll()
        }
    }

    // detach is heard or not: a binder that died has no client of the add-on's left anyway.
    private fun detach(raw: IMassimoServer, l: IMassimoServerListener) {
        try {
            raw.detach(l)
        } catch (e: RemoteException) {
            log.warn("add-on: the listener was not detached: ${e.javaClass.simpleName}")
        } catch (e: RuntimeException) {
            log.warn("add-on: the listener was not detached: ${e.javaClass.simpleName}")
        }
    }

    private fun current(g: Int): Boolean = lock.withLock { g == generation }

    private fun await(): IMassimoServer? = lock.withLock {
        var left = TimeUnit.MILLISECONDS.toNanos(timeoutMs)
        while (arrived == null && !refused && left > 0) left = changed.awaitNanos(left)
        arrived
    }

    private fun connection(g: Int): AddonConnection = object : AddonConnection {
        override fun connected(server: IMassimoServer) {
            lock.withLock {
                if (g != generation) return
                arrived = server
                changed.signalAll()
            }
            // the binder of a binding that answered late, or again after the add-on's process went
            worker.execute {
                if (current(g) && this@AddonClient.server == null) lock.withLock { arrived }?.let { adopt(it) }
            }
        }

        override fun disconnected() {
            lock.withLock {
                if (g != generation) return
                arrived = null
            }
            worker.execute {
                if (current(g)) {
                    this@AddonClient.server = null
                    last = null
                    lost = true
                    state = AddonState.UNREACHABLE
                    announce()
                }
            }
        }

        override fun died() {
            refuse(g)
            worker.execute {
                if (current(g)) {
                    lose(null)
                    if (front) ensure()
                }
            }
        }

        override fun unusable() {
            refuse(g)
            worker.execute { if (current(g)) lose(null) }
        }
    }

    private fun refuse(g: Int) = lock.withLock {
        if (g == generation) {
            refused = true
            changed.signalAll()
        }
    }

    // current is the status as it is: the add-on's where it answers, with `addon`, and every field there whatever it said.
    private fun current(): JSONObject {
        val o = last?.takeIf { state == AddonState.OK }?.let { JSONObject(it.toString()) } ?: JSONObject()
        for ((key, value) in NOTHING) if (!o.has(key)) o.put(key, value)
        return o.put(ADDON, state.wire)
    }

    private fun serving(status: JSONObject): Boolean =
        status.optBoolean(ServerLink.RUNNING) && Addresses.phoneServer(status.optString(ServerLink.URL))

    private fun announce() {
        val status = current()
        served = serving(status)
        val now = status.toString()
        if (now == told) return
        told = now
        for (l in listeners) {
            try {
                l(JSONObject(now))
            } catch (e: RuntimeException) {
                log.warn("add-on: a listener failed: ${e.javaClass.simpleName}")
            }
        }
    }

    private fun <T> onWorker(work: () -> T): T {
        val task = FutureTask(work)
        worker.execute(task)
        return try {
            task.get()
        } catch (e: ExecutionException) {
            throw e.cause ?: e
        }
    }

    companion object {
        /** CONNECT_MS is how long a connection is waited for. */
        const val CONNECT_MS = 5000L

        /** ADDON is the status's key of the add-on's state, which the app adds. */
        const val ADDON = "addon"

        // the app's words for each of the add-on's refusals
        private val REFUSALS = mapOf(
            ServerLink.NO_OWNER to R.string.err_no_owner,
            ServerLink.CANNOT_RUN to R.string.err_core_cannot_run,
            ServerLink.NOT_KEPT to R.string.err_core_not_kept,
            ServerLink.USERS_FAILED to R.string.err_core_users_failed,
            ServerLink.NOT_OFF to R.string.err_core_not_off,
            ServerLink.NOT_DELETED to R.string.err_core_not_deleted,
        )

        // the status of an add-on that does not answer: off, and nothing granted
        private val NOTHING = listOf(
            ServerLink.MODE to ServerLink.MODE_OFF,
            ServerLink.LAN to false,
            ServerLink.BOOT to false,
            ServerLink.RUNNING to false,
            ServerLink.STARTING to false,
            ServerLink.ADDRESS to "",
            ServerLink.URL to "",
            ServerLink.VERSION to "",
            ServerLink.ERROR to "",
            ServerLink.NOTIFICATIONS to false,
            ServerLink.BATTERY to false,
            ServerLink.NEEDS_SETUP to false,
            ServerLink.OWNER to false,
            ServerLink.CA to "",
        )
    }
}
