// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.pm.PackageManager
import android.os.IBinder
import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener
import org.json.JSONObject
import java.util.Collections
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * FakeAddon is the add-on's side of the link for the JVM tests: it writes every call into [log], on the thread it came on
 * into [threads], and answers as told.
 */
class FakeAddon : IMassimoServer {
    val log: MutableList<String> = Collections.synchronizedList(mutableListOf())
    val threads: MutableList<String> = Collections.synchronizedList(mutableListOf())

    @Volatile
    var speaks = ServerLink.PROTOCOL

    @Volatile
    var says = JSONObject().put(ServerLink.MODE, ServerLink.MODE_OFF).put(ServerLink.RUNNING, false).toString()

    /** fails is thrown by the next call, where one is set. */
    @Volatile
    var fails: Exception? = null

    var listener: IMassimoServerListener? = null

    private fun heard(call: String) {
        log += call
        threads += Thread.currentThread().name
        fails?.let { throw it }
    }

    override fun protocol(): Int {
        heard("protocol")
        return speaks
    }

    override fun status(): String {
        heard("status")
        return says
    }

    override fun setMode(mode: String?): String {
        heard("setMode $mode")
        says = JSONObject(says).put(ServerLink.MODE, mode).toString()
        return says
    }

    override fun setLan(on: Boolean): String {
        heard("setLan $on")
        says = JSONObject(says).put(ServerLink.LAN, on).toString()
        return says
    }

    override fun setBoot(on: Boolean): String {
        heard("setBoot $on")
        says = JSONObject(says).put(ServerLink.BOOT, on).toString()
        return says
    }

    /** answers are what the calls on the users answer, and [passwords] the passwords they were given (never in [log]). */
    @Volatile
    var users = "[]"

    @Volatile
    var writes = "{}"

    val passwords: MutableList<String> = Collections.synchronizedList(mutableListOf())

    override fun users(): String {
        heard("users")
        return users
    }

    override fun createOwner(name: String?, password: String?): String {
        heard("createOwner $name")
        passwords += password.orEmpty()
        return writes
    }

    override fun setPassword(name: String?, password: String?, secondFactorOff: Boolean): String {
        heard("setPassword $name $secondFactorOff")
        passwords += password.orEmpty()
        return writes
    }

    override fun setMaintenance(on: Boolean): String {
        heard("setMaintenance $on")
        says = JSONObject(says).put(ServerLink.MAINTENANCE, on).toString()
        return JSONObject().put(ServerLink.MAINTENANCE_ON, on).toString()
    }

    override fun deleteData(): String {
        heard("deleteData")
        says = JSONObject(says).put(ServerLink.MODE, ServerLink.MODE_OFF).put(ServerLink.DELETABLE, false).toString()
        return says
    }

    override fun attach(listener: IMassimoServerListener?) {
        heard("attach")
        this.listener = listener
    }

    override fun detach(listener: IMassimoServerListener?) = heard("detach")

    override fun foreground(listener: IMassimoServerListener?, on: Boolean) = heard("foreground $on")

    override fun asBinder(): IBinder = error("the fake is no binder")
}

/** FakeHost is the phone for the JVM tests: what is installed, how it is signed, and the binding of [addon]. */
class FakeHost(var addon: FakeAddon = FakeAddon()) : AddonHost {
    @Volatile
    var installed = true

    @Volatile
    var signatures = PackageManager.SIGNATURE_MATCH

    @Volatile
    var bindAnswers = true

    /** connectsAtBind has the binder told at the bind, as a fast phone does; else the test tells it through [connections]. */
    @Volatile
    var connectsAtBind = true

    val connections = CopyOnWriteArrayList<AddonConnection>()

    @Volatile
    var unbinds = 0

    /** atUnbind is what the add-on had been told when the first binding went. */
    @Volatile
    var atUnbind: List<String>? = null

    override fun installed(): Boolean = installed

    override fun signatures(): Int = signatures

    override fun bind(connection: AddonConnection): Boolean {
        connections += connection
        if (!bindAnswers) return false
        if (connectsAtBind) connection.connected(addon)
        return true
    }

    override fun unbind() {
        if (unbinds++ == 0) atUnbind = addon.log.toList()
    }

    override fun listener(onStatus: (String) -> Unit): IMassimoServerListener = object : IMassimoServerListener {
        override fun onStatus(json: String?) = onStatus(json.orEmpty())

        override fun asBinder(): IBinder = error("the fake is no binder")
    }
}

/** AddonRig is an [AddonClient] over a [FakeHost], its worker the one thread `addon`. */
class AddonRig(val host: FakeHost = FakeHost(), timeoutMs: Long = 2000) : AutoCloseable {
    val worker: ExecutorService = Executors.newSingleThreadExecutor { r -> Thread(r, "addon") }
    val warnings: MutableList<String> = Collections.synchronizedList(mutableListOf())
    val client = AddonClient(host, worker, Logger { warnings += it }, timeoutMs)

    /** events are what the listeners were told. */
    val events: MutableList<JSONObject> = Collections.synchronizedList(mutableListOf())

    init {
        client.listen { events += it }
    }

    /** addon is the fake the host binds. */
    val addon: FakeAddon get() = host.addon

    /** settle waits for what the worker has to do, what that posts included. */
    fun settle() = repeat(3) { worker.submit {}.get() }

    override fun close() {
        worker.shutdownNow()
    }
}
