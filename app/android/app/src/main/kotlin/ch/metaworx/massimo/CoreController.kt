// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONException
import org.json.JSONObject
import java.io.File
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executor

/** CorePhone is what the controller asks of the phone. */
interface CorePhone {
    /** name is the name the announcement on the LAN carries. */
    fun name(): String

    /** version is the app's version, which the server names itself by. */
    fun version(): String

    /** notifications says whether the app may show the service's notification (always, before Android 13). */
    fun notifications(): Boolean

    /** battery says whether the phone leaves the app out of its battery optimisation. */
    fun battery(): Boolean
}

/** CoreServiceControl starts and stops [CoreService], the foreground service of [CoreMode.PERMANENT]. */
interface CoreServiceControl {
    /** start asks Android to start the service; false where it would not. */
    fun start(): Boolean

    /** stop asks Android to stop it. */
    fun stop()
}

/**
 * CoreStatus is what the page sees of the server on the phone (docs/app.md,
 * "The server on the phone"): the choices as kept, whether the core is up or
 * being started, where it is, the app's words for what went wrong, and what the
 * phone has granted the mode. Every field is always there; a text is "" for none.
 */
data class CoreStatus(
    val mode: CoreMode,
    val lan: Boolean,
    val boot: Boolean,
    val running: Boolean,
    val starting: Boolean,
    val address: String,
    val url: String,
    val version: String,
    val error: String,
    val notifications: Boolean,
    val battery: Boolean,
) {
    fun toJson(): JSONObject = JSONObject()
        .put("mode", mode.wire)
        .put("lan", lan)
        .put("boot", boot)
        .put("running", running)
        .put("starting", starting)
        .put("address", address)
        .put("url", url)
        .put("version", version)
        .put("error", error)
        .put("notifications", notifications)
        .put("battery", battery)
}

/**
 * CoreController is the one owner of the server on the phone (AP MobileApp
 * v2.0, Block 7): it keeps the three choices ([CoreSettings]), knows whether the
 * app is in front, and brings the core to what [CoreRule] wants after every
 * change: the core started or stopped, the foreground service started or
 * stopped, and the core restarted where the LAN switch changed. The service is
 * only the container that keeps the process alive (notification, Wi-Fi lock);
 * it never starts or stops the core itself, and in [CoreMode.PERMANENT] the core
 * runs only while the service is on ([CoreRule.mayRun]).
 *
 * Start and Stop can take long (Stop up to 30 s) and run one at a time on
 * [worker], never on a caller's thread; each change posts a pass that brings the
 * core to the state wanted *now*, so that passes that overtook one another do
 * the same. No pass is posted by a failure or by the core's own events: a start
 * that failed (a taken port, say) says so in [CoreStatus.error] and is tried
 * again at the next change of the mode, of the LAN switch, of the app's being in
 * front or of the service, never by a loop.
 *
 * The core is not made before the first start ([factory]), so that in
 * [CoreMode.OFF] its library is never loaded. Its own error texts name the
 * command line's flags and go to [log]; the page gets the app's words.
 *
 * The phone's own server is kept open on purpose while the LAN is shut, and
 * shut again before the LAN opens ([KeepOpen]); a core started on the LAN is
 * therefore always started at the loopback first, where the setting is shut,
 * and restarted.
 */
class CoreController(
    private val factory: () -> CoreHost,
    private val store: CoreSettingsStore,
    private val dataDir: File,
    private val phone: CorePhone,
    private val service: CoreServiceControl,
    private val keepOpen: (port: Int, on: Boolean) -> KeepOpen.Result,
    private val texts: Texts,
    private val log: Logger,
    private val worker: Executor,
) : CoreEvents {
    private val lock = Any()
    private var settings = store.get()
    private var inForeground = false
    private var host: CoreHost? = null
    private var up = false
    private var upLan = false
    private var inStart = false
    private var pending = 0
    private var serviceOn = false
    private var address = ""
    private var version = ""
    private var error = ""
    private val listeners = CopyOnWriteArrayList<(CoreStatus) -> Unit>()

    // the status the listeners were told last: the one the controller starts with, so that the first change is news
    private var told: String = snapshot(phone.notifications(), phone.battery()).toJson().toString()

    /** status is the status now. */
    fun status(): CoreStatus {
        val notifications = phone.notifications()
        val battery = phone.battery()
        return synchronized(lock) { snapshot(notifications, battery) }
    }

    /** settings are the choices as kept. */
    fun settings(): CoreSettings = synchronized(lock) { settings }

    /**
     * setMode keeps the mode and brings the core and the service to it, and answers the status at once, with
     * [CoreStatus.starting] where a start is asked; where the phone cannot keep it, it throws and nothing changed.
     */
    fun setMode(mode: CoreMode): CoreStatus = change { it.copy(mode = mode) }

    /** setLan keeps the switch for other devices; a running core is restarted with it. */
    fun setLan(on: Boolean): CoreStatus = change { it.copy(lan = on) }

    /** setBoot keeps the switch for the start with the phone; it starts and stops nothing now, and so is no new try. */
    fun setBoot(on: Boolean): CoreStatus = change(retry = false) { it.copy(boot = on) }

    /** appForeground is the app's being in front (`ProcessLifecycleOwner` STARTED) or not: [CoreMode.FOREGROUND]'s core follows it. */
    fun appForeground(on: Boolean) {
        synchronized(lock) {
            if (inForeground == on) return
            inForeground = on
            pending++
        }
        worker.execute(::reconcile)
        tell()
    }

    /** serviceStarted is the service's word that it runs (Android started it, with the process anew or by the boot): the core follows. */
    fun serviceStarted() {
        synchronized(lock) {
            serviceOn = true
            pending++
        }
        worker.execute(::reconcile)
    }

    /** phoneChanged is told that what the phone grants may have changed (a permission answered, the battery list left). */
    fun phoneChanged() = tell()

    /** listen adds [l], called with the status at each change, on whatever thread changed it; the result removes it. */
    fun listen(l: (CoreStatus) -> Unit): () -> Unit {
        listeners.add(l)
        return { listeners.remove(l) }
    }

    // change keeps the settings [edit] makes and, where it is a [retry], posts the pass that brings the core to them.
    private fun change(retry: Boolean = true, edit: (CoreSettings) -> CoreSettings): CoreStatus {
        synchronized(lock) {
            val next = edit(settings)
            store.save(next)
            settings = next
            if (next.mode == CoreMode.OFF) error = ""
            if (retry) pending++
        }
        if (retry) worker.execute(::reconcile)
        tell()
        return status()
    }

    // snapshot is the status of the state, with the phone's answers given.
    private fun snapshot(notifications: Boolean, battery: Boolean): CoreStatus {
        val s = settings
        val needs = CoreRule.wantRunning(s.mode, inForeground) && (!up || upLan != CoreRule.wantLan(s))
        val running = up && !inStart
        return CoreStatus(
            mode = s.mode,
            lan = s.lan,
            boot = s.boot,
            running = running,
            starting = inStart || (pending > 0 && needs),
            address = if (running) address else "",
            url = if (running) "http://127.0.0.1:${portOf(address)}/" else "",
            version = version,
            error = error,
            notifications = notifications,
            battery = battery,
        )
    }

    // tell passes the status to the listeners, where it is not the one they were told last.
    private fun tell() {
        val status = status()
        val json = status.toJson().toString()
        synchronized(lock) {
            if (json == told) return
            told = json
        }
        for (l in listeners) {
            try {
                l(status)
            } catch (e: Exception) {
                log.warn("core: a listener failed: ${e.javaClass.simpleName}")
            }
        }
    }

    // reconcile is a pass: one at a time on the worker.
    private fun reconcile() {
        try {
            pass()
        } catch (e: Exception) {
            log.warn("core: a pass failed: ${e.javaClass.simpleName}: ${e.message}")
            synchronized(lock) { if (error.isEmpty()) error = texts.get(R.string.core_err_start) }
        } finally {
            synchronized(lock) {
                pending--
                inStart = false
            }
            tell()
        }
    }

    private fun pass() {
        val s: CoreSettings
        val front: Boolean
        synchronized(lock) {
            s = settings
            front = inForeground
        }
        val lan = CoreRule.wantLan(s)
        val (isUp, isLan) = synchronized(lock) { up to upLan }
        val reaches = CoreRule.wantRunning(s.mode, front) && (!isUp || isLan != lan)
        // a new try forgets what the last one said; the service's own word, below, is a new one
        if (reaches) synchronized(lock) { error = "" }
        syncService(CoreRule.wantService(s.mode))
        // The core runs only where it may: in Always, only while the service is on. A service Android would not start (a
        // start from the background that the phone refuses) leaves the core stopped, and says so; the next change, or the
        // app's coming to the front, tries the service again.
        val may = CoreRule.mayRun(s.mode, front, synchronized(lock) { serviceOn })
        when {
            may && (!isUp || isLan != lan) -> reach(lan)
            !may && isUp -> stopCore()
        }
    }

    // syncService has the service as the mode wants it; the one call into Android per change.
    private fun syncService(want: Boolean) {
        if (synchronized(lock) { serviceOn } == want) return
        if (want) {
            if (service.start()) {
                synchronized(lock) { serviceOn = true }
            } else {
                synchronized(lock) { error = texts.get(R.string.core_err_service) }
                tell()
            }
        } else {
            service.stop()
            synchronized(lock) { serviceOn = false }
        }
    }

    // reach brings the core to run with [lan], which it does not yet: from nothing, or with the other setting. The
    // loopback comes first wherever the LAN is to be opened, since the setting that keeps the server open may be on in
    // the store from an earlier run, and is shut through the loopback before the LAN is.
    private fun reach(lan: Boolean) {
        synchronized(lock) { inStart = true }
        tell()
        if (!synchronized(lock) { up } && !run(false)) return
        if (lan) {
            if (!shut()) return
            if (!stopCore() || !run(true)) return
        } else {
            if (synchronized(lock) { upLan } && (!stopCore() || !run(false))) return
            open()
        }
    }

    // run starts the core with [lan]; false where it did not start, its error told in the app's words.
    private fun run(lan: Boolean): Boolean {
        val h = host ?: factory().also {
            host = it
            it.setEvents(this)
        }
        try {
            h.start(dataDir.path, CoreRule.listen(lan), CoreRule.options(lan, phone.name(), phone.version()))
        } catch (e: Exception) {
            log.warn("core: start failed: ${e.message}")
            val taken = e.message.orEmpty().contains("address already in use")
            synchronized(lock) { error = if (taken) texts.get(R.string.core_err_port, CoreRule.PORT) else texts.get(R.string.core_err_start) }
            return false
        }
        val status = try {
            JSONObject(h.status())
        } catch (e: JSONException) {
            JSONObject()
        }
        synchronized(lock) {
            up = true
            upLan = lan
            address = status.optString("address").ifEmpty { CoreRule.listen(lan) }
            version = status.optString("version")
        }
        return true
    }

    // stopCore stops the core; false where it did not stop within the core's own limit, which still counts it as running.
    private fun stopCore(): Boolean {
        val h = host ?: return true
        try {
            h.stop()
        } catch (e: Exception) {
            log.warn("core: stop failed: ${e.message}")
            synchronized(lock) { error = texts.get(R.string.core_err_stop) }
            return false
        }
        synchronized(lock) {
            up = false
            upLan = false
            address = ""
        }
        return true
    }

    // shut turns `auth.keep_open` off at the loopback before the LAN opens; false where that could not be done,
    // and the LAN stays shut. A server with users has none to turn off.
    private fun shut(): Boolean {
        if (keepOpen(CoreRule.PORT, false) != KeepOpen.Result.FAILED) return true
        synchronized(lock) { error = texts.get(R.string.core_err_open) }
        return false
    }

    // open keeps the server open at the loopback while the LAN is shut, so that the page opens it without asking for its
    // first owner; a server with users is left as it is, and a write that failed only means that the page asks.
    private fun open() {
        if (keepOpen(CoreRule.PORT, true) == KeepOpen.Result.FAILED) log.warn("core: the server could not be kept open")
    }

    /** onStatus is the core's own word (`Events.OnStatus`): where it ended by itself, the controller says so; a stop's end is its own. */
    override fun onStatus(json: String) {
        val o = try {
            JSONObject(json)
        } catch (e: JSONException) {
            return
        }
        val said = o.optString("error")
        var ended = false
        synchronized(lock) {
            if (!o.optBoolean("running") && said.isNotEmpty() && up && !inStart) {
                up = false
                upLan = false
                address = ""
                error = texts.get(R.string.core_err_ended)
                ended = true
            }
        }
        if (!ended) return
        log.warn("core: the server ended: $said")
        tell()
    }

    private companion object {
        // portOf is the port of an address as the core gives it, "127.0.0.1:8099" or "[::]:8099".
        fun portOf(address: String): Int = address.substringAfterLast(':').toIntOrNull() ?: CoreRule.PORT
    }
}
