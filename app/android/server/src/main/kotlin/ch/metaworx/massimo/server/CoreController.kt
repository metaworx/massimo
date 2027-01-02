// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import ch.metaworx.massimo.link.Link
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.ExecutionException
import java.util.concurrent.Executor
import java.util.concurrent.FutureTask

/** CorePhone is what the controller asks of the phone. */
interface CorePhone {
    /** name is the name the announcement on the LAN carries. */
    fun name(): String

    /** version is the add-on's version, the app's, which the server names itself by. */
    fun version(): String

    /** notifications says whether the add-on may show the service's notification (always, before Android 13). */
    fun notifications(): Boolean

    /** battery says whether the phone leaves the add-on out of its battery optimisation. */
    fun battery(): Boolean
}

/** NoOwnerException is a mode that runs the server chosen while it has no owner; its message is [Link.NO_OWNER]. */
class NoOwnerException : IllegalStateException(Link.NO_OWNER)

/** NotOffException is a deletion of the data asked while the server is not off; its message is [Link.NOT_OFF]. */
class NotOffException : IllegalStateException(Link.NOT_OFF)

/** NotDeletedException is a deletion that left data of the server behind; its message is [Link.NOT_DELETED]. */
class NotDeletedException : IllegalStateException(Link.NOT_DELETED)

/** CoreServiceControl starts and stops [CoreService], the foreground service of [CoreMode.PERMANENT]. */
interface CoreServiceControl {
    /** start asks Android to start the service; false where it would not. */
    fun start(): Boolean

    /** stop asks Android to stop it. */
    fun stop()
}

/**
 * CoreStatus is what the add-on says of the server on the phone (docs/app.md,
 * "The server on the phone"): the choices as kept, whether the core is up or
 * being started, where it is, the add-on's words for what went wrong, what the
 * phone has granted the mode, whether the mode Always still wants its
 * service ([needsSetup]), whether the server has an owner ([owner]), whether it is in maintenance mode ([maintenance]) and
 * the public key of its certificate authority ([ca]).
 * Every field is always there; a text is "" for none.
 * The app adds `addon` to it before the page sees it.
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
    val needsSetup: Boolean,
    val owner: Boolean,
    val maintenance: Boolean,
    val deletable: Boolean = false,
    val ca: String,
) {
    fun toJson(): JSONObject = JSONObject()
        .put(Link.MODE, mode.wire)
        .put(Link.LAN, lan)
        .put(Link.BOOT, boot)
        .put(Link.RUNNING, running)
        .put(Link.STARTING, starting)
        .put(Link.ADDRESS, address)
        .put(Link.URL, url)
        .put(Link.VERSION, version)
        .put(Link.ERROR, error)
        .put(Link.NOTIFICATIONS, notifications)
        .put(Link.BATTERY, battery)
        .put(Link.NEEDS_SETUP, needsSetup)
        .put(Link.OWNER, owner)
        .put(Link.MAINTENANCE, maintenance)
        .put(Link.DELETABLE, deletable)
        .put(Link.CA, ca)

    companion object {
        /** none is the status where this phone cannot run the server, with [error] as why: everything off. */
        fun none(error: String): CoreStatus = CoreStatus(
            mode = CoreMode.OFF, lan = false, boot = false, running = false, starting = false,
            address = "", url = "", version = "", error = error, notifications = false, battery = false, needsSetup = false,
            owner = false, maintenance = false, ca = "",
        )
    }
}

/**
 * CoreController is the one owner of the server on the phone (AP MobileApp
 * v2.0, Block 7): it keeps the three choices ([CoreSettings]), knows whether the
 * app is in front (some client of the link says so, [Clients]), and brings the core to what [CoreRule] wants after every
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
 * What the controller believes of the core ([up]) is the worker's own doing, and it is read again from the core's own status
 * at the start and at the end of each pass, after a Stop that gave up, and when the core's event comes: the event is a cue to
 * read, never the fact, since events are delivered late and one may belong to a run that is over. Each Start begins a run
 * ([epoch]); a reading that was begun before a Start is of the run before and changes nothing.
 *
 * The core is not made before the first start or the first call on the users
 * ([factory]), so that an add-on nobody has used never loads its library. Its
 * own error texts name the command line's flags and go to [log]; the page gets
 * the add-on's words.
 *
 * The phone's own server never runs open (D205-C): a mode that runs it is
 * refused while it has no owner ([NoOwnerException]), and nothing runs without
 * one. The owner is made through [createOwner], with the store alone, and a
 * forgotten password set through [setPassword]; [OwnerMark] notes that there is
 * one, without loading the library.
 *
 * The maintenance mode is switched through [setMaintenance], with the store alone too, while the server runs and while it
 * does not; [MaintenanceMark] notes it for the status, anew at each switch and each start.
 *
 * The data of the server is removed through [deleteData], only while it is off and neither runs nor starts: on [worker],
 * the choices back to their defaults, then the data directory renamed aside under a name of its own and removed. A
 * directory left aside, by a process that stopped meanwhile or by a removal that failed, is removed as the controller is
 * next made and at the next deletion, and the status keeps it `deletable` till then.
 */
class CoreController(
    private val factory: () -> CoreHost,
    private val store: CoreSettingsStore,
    private val dataDir: File,
    private val phone: CorePhone,
    private val service: CoreServiceControl,
    private val texts: Texts,
    private val log: Logger,
    private val worker: Executor,
) : CoreEvents {
    // held by every call on the data directory's users and owner, and by a deletion
    private val dataLock = Any()

    // what a deletion left aside is removed; the choices are the ones kept, which may be a new server's by now
    init {
        removeAside()
    }

    private val lock = Any()
    private var settings = store.get()
    private var inForeground = false
    @Volatile
    private var host: CoreHost? = null
    private var up = false
    private var upLan = false
    private var hasOwner = OwnerMark.isSet(dataDir)
    private var inMaintenance = MaintenanceMark.isSet(dataDir)
    private var ca = CaMark.get(dataDir)

    // held from a read or a switch of the mode in the core to its note, so that a start's read is not noted over a switch
    private val maintenanceNote = Any()
    private var inStart = false

    // epoch counts the runs the controller has started: it moves before each Start, so that an event read of the core
    // before it, which may be of the run that was, is told from one of the run now
    private var epoch = 0
    private var pending = 0
    // serviceOn: the service was asked for and not stopped since; serviceRuns: it has said so ([serviceStarted]). Android ends
    // the process where a service asked for with startForegroundService is stopped before it has called startForeground, so
    // only one that runs is stopped from here. One that does not yet stops itself at its start command, where it is not
    // wanted by then ([CoreRule.startPlan]).
    private var serviceOn = false
    private var serviceRuns = false
    private var address = ""
    private var version = ""
    private var error = ""
    private val listeners = CopyOnWriteArrayList<(CoreStatus) -> Unit>()

    // the status the listeners were told last: the one the controller starts with, so that the first change is news
    private var told: String = snapshot(phone.notifications(), phone.battery()).toJson().toString()

    // the statuses taken and not told yet, the oldest first, and whether a thread is telling them ([tell]); reading is held
    // from the phone's answers to the status taken from them, so that the order of the statuses is that of the answers too
    private val untold = ArrayDeque<CoreStatus>()
    private var telling = false
    private val reading = Any()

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
     * A mode that runs the server needs an owner: without one it throws [NoOwnerException] and nothing changed.
     */
    fun setMode(mode: CoreMode): CoreStatus {
        if (mode != CoreMode.OFF && !synchronized(lock) { hasOwner }) throw NoOwnerException()
        return change { it.copy(mode = mode) }
    }

    /** users is the names of the server's users, as the core's JSON array. */
    fun users(): String {
        var noted = false
        val names = synchronized(dataLock) {
            hostOf().users(dataDir.path).also { if (JSONArray(it).length() > 0) noted = noteOwner() }
        }
        if (noted) ownerNoted() else tell() // the key noted may be news all the same
        return names
    }

    /** createOwner makes the server's first owner and answers the core's JSON; on success the server has one. */
    fun createOwner(name: String, password: String): String {
        var noted = false
        val answer = synchronized(dataLock) {
            hostOf().createOwner(dataDir.path, name, password).also {
                val refused = JSONObject(it).optString(Link.REFUSED)
                if (refused.isEmpty() || refused == Link.OWNER_EXISTS) noted = noteOwner()
            }
        }
        if (noted) ownerNoted() else tell() // the key noted may be news all the same
        return answer
    }

    /** setPassword sets a user's password, with [secondFactorOff] the second factor off too, and answers the core's JSON. */
    fun setPassword(name: String, password: String, secondFactorOff: Boolean): String =
        synchronized(dataLock) { hostOf().setPassword(dataDir.path, name, password, secondFactorOff) }

    /**
     * setMaintenance switches the maintenance mode on or off and answers the core's JSON; the status says it from then on.
     * Where the switch fails, the mode is read anew, since the store may have changed all the same.
     */
    fun setMaintenance(on: Boolean): String {
        val h = hostOf()
        try {
            synchronized(dataLock) { synchronized(maintenanceNote) {
                try {
                    return h.setMaintenance(dataDir.path, on).also(::noteMaintenance)
                } catch (e: Exception) {
                    readMaintenance(h)
                    throw e
                }
            } }
        } finally {
            tell()
        }
    }

    // readMaintenance notes what the core says of the mode, [maintenanceNote] held; where it cannot say, the note stays as
    // it is until the next switch or start.
    private fun readMaintenance(h: CoreHost) {
        try {
            noteMaintenance(h.maintenance(dataDir.path))
        } catch (e: Exception) {
            log.warn("core: the maintenance mode could not be read: ${e.javaClass.simpleName}")
        }
    }

    /**
     * deleteData removes the server's data, all that is in the data directory, and puts the choices back to their defaults,
     * answering the status; where the mode is not off, or the core runs or starts, it throws [NotOffException], and where
     * the choices cannot be kept [IOException], with nothing changed either way. Where the data could not all be removed it
     * throws [NotDeletedException]. It waits for the worker.
     */
    fun deleteData(): CoreStatus {
        val task = FutureTask(::removeData)
        worker.execute(task)
        try {
            task.get()
        } catch (e: ExecutionException) {
            throw e.cause ?: e
        } finally {
            tell() // a failed deletion may have taken the server's data out of use all the same
        }
        return status()
    }

    // removeData is deleteData on the worker, where no pass runs beside it. The defaults are saved before the data goes, so
    // that a process that stops in between leaves no choice to reset.
    private fun removeData() {
        settle()
        synchronized(dataLock) {
            synchronized(lock) {
                if (settings.mode != CoreMode.OFF || up || inStart) throw NotOffException()
                val defaults = CoreSettings()
                store.save(defaults)
                settings = defaults
            }
            // a name of its own: what an earlier deletion left aside does not block this one
            val aside = File(dataDir.parentFile, "${dataDir.name}$ASIDE-${System.nanoTime()}")
            if (dataDir.exists() && !dataDir.renameTo(aside)) throw NotDeletedException()
            synchronized(lock) {
                hasOwner = false
                inMaintenance = false
                ca = ""
                address = ""
                version = ""
                error = ""
            }
            if (!removeAside()) throw NotDeletedException()
        }
    }

    // leftAside are the data directories a deletion has moved aside and not yet removed.
    private fun leftAside(): List<File> =
        dataDir.parentFile?.listFiles { f -> f.name.startsWith(dataDir.name + ASIDE) }?.toList().orEmpty()

    // removeAside removes them, and says whether none is left.
    private fun removeAside(): Boolean {
        var gone = true
        for (f in leftAside()) {
            if (!f.deleteRecursively()) {
                log.warn("core: the removed data could not be deleted yet")
                gone = false
            }
        }
        return gone
    }

    /** setLan keeps the switch for other devices; a running core is restarted with it. */
    fun setLan(on: Boolean): CoreStatus = change { it.copy(lan = on) }

    /** setBoot keeps the switch for the start with the phone; it starts and stops nothing now, and so is no new try. */
    fun setBoot(on: Boolean): CoreStatus = change(retry = false) { it.copy(boot = on) }

    /** appForeground is whether some client of the link says the app is in front: [CoreMode.FOREGROUND]'s core follows it. */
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
            serviceRuns = true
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
        val needs = hasOwner && CoreRule.wantRunning(s.mode, inForeground) && (!up || upLan != CoreRule.wantLan(s))
        val running = up && !inStart
        return CoreStatus(
            mode = s.mode,
            lan = s.lan,
            boot = s.boot,
            running = running,
            starting = inStart || (pending > 0 && needs),
            address = if (running) address else "",
            url = if (running) "https://127.0.0.1:${portOf(address)}/" else "",
            version = version,
            error = error,
            notifications = notifications,
            battery = battery,
            needsSetup = hasOwner && CoreRule.wantService(s.mode) && !serviceOn,
            owner = hasOwner,
            maintenance = inMaintenance,
            deletable = dataDir.list()?.isNotEmpty() == true || leftAside().isNotEmpty(),
            ca = ca,
        )
    }

    // noteMaintenance keeps what the core answered of the mode, [maintenanceNote] held.
    private fun noteMaintenance(answer: String) {
        val on = JSONObject(answer).getBoolean(Link.MAINTENANCE_ON)
        MaintenanceMark.set(dataDir, on)
        synchronized(lock) { inMaintenance = on }
    }

    // hostOf is the core's host, made at its first need; its events are the controller's.
    @Synchronized
    private fun hostOf(): CoreHost = host ?: factory().also {
        host = it
        it.setEvents(this)
    }

    // noteOwner notes that the server has an owner, and its authority's key, under the data lock, so that no deletion comes
    // between the core's answer and the notes; it says whether the owner is news, which [ownerNoted] acts on outside the lock.
    private fun noteOwner(): Boolean {
        OwnerMark.set(dataDir, true)
        noteCa(hostOf())
        synchronized(lock) {
            if (hasOwner) return false
            hasOwner = true
            if (error == texts.get(R.string.core_err_no_owner)) error = ""
            pending++
        }
        return true
    }

    // ownerNoted runs the mode kept, which may run now that there is an owner.
    private fun ownerNoted() {
        worker.execute(::reconcile)
        tell()
    }

    // noteCa keeps the key of the server's certificate authority; where the core cannot say, the note stays as it is.
    private fun noteCa(h: CoreHost) {
        try {
            val key = h.ca(dataDir.path)
            CaMark.set(dataDir, key)
            synchronized(lock) { ca = key }
        } catch (e: Exception) {
            log.warn("core: the authority's key could not be read: ${e.javaClass.simpleName}")
        }
    }

    // tell passes the status to the listeners, where it is not the one they were told last, and each hears the statuses in
    // the order they were taken: one thread tells at a time, and a change that comes while it does, from another thread or
    // from a listener, is left for it. No lock is held while a listener runs, which may wait for one that the caller of tell
    // holds (the link's clients).
    private fun tell() {
        synchronized(reading) {
            val notifications = phone.notifications()
            val battery = phone.battery()
            synchronized(lock) {
                val status = snapshot(notifications, battery)
                val json = status.toJson().toString()
                if (json == told) return
                told = json
                untold.add(status)
                if (telling) return
                telling = true
            }
        }
        while (true) {
            val status = synchronized(lock) { untold.removeFirstOrNull().also { if (it == null) telling = false } } ?: return
            for (l in listeners) {
                try {
                    l(status)
                } catch (e: Exception) {
                    log.warn("core: a listener failed: ${e.javaClass.simpleName}")
                }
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
            // an event that came during the pass was not applied (the pass owns what it does): the core's status is read once more
            settle()
            tell()
        }
    }

    private fun pass() {
        settle() // a core that ended since the last pass, by itself or after a Stop that gave up, is not counted as up
        val s: CoreSettings
        val front: Boolean
        val owned: Boolean
        synchronized(lock) {
            s = settings
            front = inForeground
            owned = hasOwner
        }
        val lan = CoreRule.wantLan(s)
        val (isUp, isLan) = synchronized(lock) { up to upLan }
        val reaches = owned && CoreRule.wantRunning(s.mode, front) && (!isUp || isLan != lan)
        // a new try forgets what the last one said; the service's own word, below, is a new one
        if (reaches) synchronized(lock) { error = "" }
        syncService(owned && CoreRule.wantService(s.mode))
        // The core runs only where it may: in Always, only while the service is on. A service Android would not start (a
        // start from the background that the phone refuses) leaves the core stopped, and says so; the next change, or the
        // app's coming to the front, tries the service again.
        val may = owned && CoreRule.mayRun(s.mode, front, synchronized(lock) { serviceOn })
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
            val runs = synchronized(lock) {
                serviceOn = false
                serviceRuns.also { serviceRuns = false }
            }
            if (runs) service.stop()
        }
    }

    // reach brings the core to run with [lan], which it does not yet: from nothing, or with the other setting.
    private fun reach(lan: Boolean) {
        synchronized(lock) { inStart = true }
        tell()
        if (synchronized(lock) { up } && !stopCore()) return
        run(lan)
    }

    // run starts the core with [lan]; false where it did not start, its error told in the app's words.
    private fun run(lan: Boolean): Boolean {
        val h = hostOf()
        synchronized(lock) { epoch++ }
        try {
            h.start(dataDir.path, CoreRule.listen(lan), CoreRule.options(lan, phone.name(), phone.version()))
        } catch (e: Exception) {
            log.warn("core: start failed: ${e.message}")
            val why = e.message.orEmpty()
            // the store has no user (the data was cleared): the note goes, with it the service that waits for the server, its
            // notification and Wi-Fi lock (stopped here where it runs, else by its own start command), and the page asks for
            // an owner
            val ownerless = why.contains("no owner")
            if (ownerless) {
                synchronized(dataLock) {
                    OwnerMark.set(dataDir, false)
                    MaintenanceMark.set(dataDir, false)
                    CaMark.set(dataDir, "")
                }
                syncService(false)
            }
            synchronized(lock) {
                if (ownerless) {
                    hasOwner = false
                    inMaintenance = false
                    ca = ""
                }
                error = when {
                    ownerless -> texts.get(R.string.core_err_no_owner)
                    why.contains("address already in use") -> texts.get(R.string.core_err_port, CoreRule.PORT)
                    else -> texts.get(R.string.core_err_start)
                }
            }
            return false
        }
        val status = try {
            JSONObject(h.status())
        } catch (e: JSONException) {
            JSONObject()
        }
        // a core that started has an owner; noted under the data lock, as every write beside the store is
        synchronized(dataLock) {
            OwnerMark.set(dataDir, true)
            noteCa(h)
        }
        // the server runs all the same where the mode cannot be read
        synchronized(maintenanceNote) { readMaintenance(h) }
        synchronized(lock) {
            hasOwner = true
            up = true
            upLan = lan
            address = status.optString("address").ifEmpty { CoreRule.listen(lan) }
            version = status.optString("version")
        }
        return true
    }

    // stopCore stops the core; false where it did not stop within the core's own limit and is still running, which counts it as
    // up. A Stop that gave up may have ended just then: the core's own status says which.
    private fun stopCore(): Boolean {
        val h = host ?: return true
        try {
            h.stop()
        } catch (e: Exception) {
            log.warn("core: stop failed: ${e.message}")
            if (readHost(h)?.optBoolean("running") != false) {
                synchronized(lock) { error = texts.get(R.string.core_err_stop) }
                return false
            }
        }
        synchronized(lock) {
            up = false
            upLan = false
            address = ""
        }
        return true
    }

    /**
     * onStatus is the core's own word (`Events.OnStatus`): a cue to read its status, not the fact, since events are
     * delivered late and one may belong to a run that is over. Where the core is not running and was counted as up, it ended,
     * by itself or after a Stop that gave up, and the controller says so; where it runs, or a Start began since the reading
     * ([epoch]), or the worker is in a start of its own (it reads at its end), the event changes nothing.
     */
    override fun onStatus(json: String) {
        val h = host ?: return
        val seen = synchronized(lock) {
            if (inStart) return
            epoch
        }
        val st = readHost(h) ?: return
        var said: String? = null
        synchronized(lock) {
            if (inStart || epoch != seen) return
            said = down(st)
        }
        said?.let {
            if (it.isNotEmpty()) log.warn("core: the server ended: $it")
            tell()
        }
    }

    // settle takes `up` from the core's own status where the two differ, on the worker, between its own changes: the pass's
    // first and last reading.
    private fun settle() {
        val h = host ?: return
        if (!synchronized(lock) { up }) return
        val st = readHost(h) ?: return
        val said = synchronized(lock) { down(st) } ?: return
        if (said.isNotEmpty()) log.warn("core: the server ended: $said")
    }

    // readHost is the core's own status, null where it cannot be read.
    private fun readHost(h: CoreHost): JSONObject? = try {
        JSONObject(h.status())
    } catch (e: Exception) {
        log.warn("core: the status could not be read: ${e.javaClass.simpleName}")
        null
    }

    // down, with [lock] held, counts the core as not up where its status [st] says it does not run, and returns the core's own
    // text for how it ended ("" for none), or null where nothing changed. A core that ended with a text ended by itself, and
    // the status says so; one that ended after a Stop that gave up took that error back with it: it is "ended" where it is to
    // run, so that the page says to turn it on, and no error where it is not.
    private fun down(st: JSONObject): String? {
        if (!up || st.optBoolean("running")) return null
        up = false
        upLan = false
        address = ""
        val said = st.optString("error")
        if (said.isNotEmpty()) {
            error = texts.get(R.string.core_err_ended)
        } else if (error == texts.get(R.string.core_err_stop)) {
            error = if (CoreRule.wantRunning(settings.mode, inForeground)) texts.get(R.string.core_err_ended) else ""
        }
        return said
    }

    private companion object {
        /** ASIDE marks a data directory that a deletion has moved aside. */
        const val ASIDE = ".deleting"

        // portOf is the port of an address as the core gives it, "127.0.0.1:8099" or "[::]:8099".
        fun portOf(address: String): Int = address.substringAfterLast(':').toIntOrNull() ?: CoreRule.PORT
    }
}
