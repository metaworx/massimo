// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Handler
import androidx.annotation.RequiresApi
import org.json.JSONObject
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress
import java.util.concurrent.Executor
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.ScheduledThreadPoolExecutor
import java.util.concurrent.TimeUnit

/**
 * Discovery browses the LAN for `_massimo._tcp`, the announcement of
 * `serve` (AP ServerAnnouncements), and resolves each server it finds into
 * a `found` event (docs/app.md, "The events"). One search runs at a time:
 * a new one ends the one before.
 *
 * A search's calls into the system, the multicast lock's and NsdManager's,
 * are binder calls, which a busy phone may answer seconds late; on the main
 * thread they held up the activity's pause until the system ended the app
 * for not responding (AP MobileApp, D121-A). So none of them is made there:
 * [search] and [stop] hand the work to [worker], one thread that runs it in
 * the order it was asked for, so that a search's stop comes after its start
 * and the lock is let go last, and they return at once. The events and the
 * end of a search come back on [main]; a search that fails as it starts,
 * the lock refused or the system's services not to be had, or whose call
 * into the system throws, ends with the error, as the main thread's call
 * ended the page's `discover` with it.
 */
class Discovery internal constructor(
    private val worker: ScheduledExecutorService,
    private val main: Executor,
    private val lan: () -> Lan,
) {
    /** Discovery searches with the app's NsdManager and Wi-Fi on [worker], [main] the main thread's handler. */
    constructor(context: Context, main: Handler, worker: ScheduledExecutorService) :
        this(worker, Executor { main.post(it) }, { NsdLan(context.applicationContext) })

    private var running: Search? = null // the worker's alone

    /**
     * search browses for [ms] milliseconds, calling [onFound] with each
     * event, then [done], on the main thread: with null at the search's
     * end, or with the error that ended it.
     */
    fun search(ms: Long, onFound: (JSONObject) -> Unit, done: (RuntimeException?) -> Unit) {
        later {
            running?.stop()
            running = null
            val s = try {
                Search(ms, onFound, done)
            } catch (e: RuntimeException) {
                main.execute { done(e) } // nothing was taken yet
                return@later
            }
            running = s
            try {
                s.start()
            } catch (e: RuntimeException) {
                s.stop(e)
            }
        }
    }

    /** stop ends a search, as its time running out would. */
    fun stop() {
        later {
            running?.stop()
            running = null
        }
    }

    // later hands [task] to the worker. Once the activity has ended, its
    // worker takes nothing more, and what comes after is dropped: the stop
    // asked before the end has let everything go.
    private fun later(task: () -> Unit) {
        try {
            worker.execute { task() }
        } catch (e: RejectedExecutionException) {
            // the worker has ended
        }
    }

    private inner class Search(
        private val ms: Long,
        private val onFound: (JSONObject) -> Unit,
        private val done: (RuntimeException?) -> Unit,
    ) : NsdManager.DiscoveryListener {
        private val lan = this@Discovery.lan()

        // onWorker runs the system's callbacks of this search on the worker.
        private val onWorker = Executor { r -> guarded { r.run() } }
        private val seen = HashSet<String>()
        private val reported = HashSet<String>()
        private val queue = ArrayDeque<NsdServiceInfo>()
        private val follows = mutableListOf<Any>()
        private var end: ScheduledFuture<*>? = null
        private var registered = false
        private var resolving = false
        private var finished = false

        fun start() {
            try {
                lan.lock()
            } catch (e: RuntimeException) {
                stop(e) // the page is told, as when the lock was taken on the main thread
                return
            }
            try {
                lan.browse(this)
                registered = true
            } catch (e: RuntimeException) {
                stop() // a search the system refuses finds nothing, as before
                return
            }
            end = try {
                worker.schedule(Runnable { stop() }, ms, TimeUnit.MILLISECONDS)
            } catch (e: RejectedExecutionException) {
                stop() // the worker is ending, and nothing would end the search later
                null
            }
        }

        /** stop ends the search, letting go of what it took, the lock last, and hands [error] to [done]. */
        fun stop(error: RuntimeException? = null) {
            if (finished) return
            finished = true
            end?.cancel(false)
            if (registered) runCatching { lan.unbrowse(this) }
            follows.forEach { runCatching { lan.unfollow(it) } }
            follows.clear()
            queue.clear()
            // The lock last, once nothing of the search listens any more.
            runCatching { lan.unlock() }
            main.execute { done(error) }
        }

        // guarded runs [task] of this search's on the worker; a call into
        // the system that throws there ends the search with the error,
        // where the worker's executor would keep it to itself and the
        // page's search would never end.
        private fun guarded(task: () -> Unit) {
            later {
                try {
                    task()
                } catch (e: RuntimeException) {
                    stop(e)
                }
            }
        }

        override fun onDiscoveryStarted(serviceType: String) {}

        override fun onDiscoveryStopped(serviceType: String) {}

        override fun onStartDiscoveryFailed(serviceType: String, errorCode: Int) {
            guarded {
                registered = false
                stop()
            }
        }

        override fun onStopDiscoveryFailed(serviceType: String, errorCode: Int) {}

        override fun onServiceFound(info: NsdServiceInfo) {
            guarded {
                if (!finished && seen.add(info.serviceName)) resolve(info)
            }
        }

        override fun onServiceLost(info: NsdServiceInfo) {}

        private fun resolve(info: NsdServiceInfo) {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                try {
                    follows += lan.follow(info, onWorker, ::report)
                } catch (e: RuntimeException) {
                    // a service that cannot be resolved is not reported
                }
            } else {
                queue.addLast(info)
                resolveNext()
            }
        }

        // Before Android 14 NsdManager resolves one service at a time.
        private fun resolveNext() {
            if (resolving || finished) return
            val info = queue.removeFirstOrNull() ?: return
            resolving = true
            val listener = object : NsdManager.ResolveListener {
                override fun onServiceResolved(serviceInfo: NsdServiceInfo) {
                    guarded {
                        resolving = false
                        report(serviceInfo)
                        resolveNext()
                    }
                }

                override fun onResolveFailed(serviceInfo: NsdServiceInfo, errorCode: Int) {
                    guarded {
                        resolving = false
                        resolveNext()
                    }
                }
            }
            try {
                lan.resolve(info, listener)
            } catch (e: RuntimeException) {
                resolving = false // a service that cannot be resolved is not reported
                resolveNext()
            }
        }

        @Suppress("DEPRECATION")
        private fun report(info: NsdServiceInfo) {
            if (finished || info.serviceName in reported) return
            val hosts = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                info.hostAddresses
            } else {
                listOfNotNull(info.host)
            }
            val event = Found.event(info.serviceName, hosts, info.port, info.attributes) ?: return
            reported += info.serviceName
            main.execute { onFound(event) }
        }
    }

    companion object {
        const val TYPE = "_massimo._tcp"

        /**
         * worker is a thread for calls into the system that the main thread
         * must not wait for: it runs them one at a time, in the order they
         * were asked for, and a timer cancelled leaves it at once, so that,
         * once shut down, it ends with the last call asked before.
         */
        fun worker(name: String): ScheduledExecutorService =
            ScheduledThreadPoolExecutor(1) { r -> Thread(r, name) }.apply { removeOnCancelPolicy = true }
    }
}

/**
 * Lan is what a search asks of the phone: Wi-Fi's multicast lock and
 * NsdManager's browsing and resolving, each of them a binder call into the
 * system, which a search makes on its worker alone.
 */
internal interface Lan {
    /** lock keeps multicast on the Wi-Fi while the search runs. */
    fun lock()

    /** unlock lets multicast go, where the lock is held. */
    fun unlock()

    /** browse starts browsing for [Discovery.TYPE], what it finds going to [listener]. */
    fun browse(listener: NsdManager.DiscoveryListener)

    /** unbrowse stops the browsing [listener] hears. */
    fun unbrowse(listener: NsdManager.DiscoveryListener)

    /** follow resolves [info] and follows it from Android 14 on, [report] called on [on] with each update, until [unfollow] with what it returns. */
    @RequiresApi(Build.VERSION_CODES.UPSIDE_DOWN_CAKE)
    fun follow(info: NsdServiceInfo, on: Executor, report: (NsdServiceInfo) -> Unit): Any

    /** unfollow ends what [follow] returned [handle] for. */
    fun unfollow(handle: Any)

    /** resolve resolves [info] once, before Android 14, which resolves one service at a time. */
    fun resolve(info: NsdServiceInfo, listener: NsdManager.ResolveListener)
}

/** NsdLan is [Lan] on the phone: the app's NsdManager and a multicast lock of the search's own. */
private class NsdLan(context: Context) : Lan {
    private val nsd = context.getSystemService(NsdManager::class.java)
    private val multicast = context.getSystemService(WifiManager::class.java)
        ?.createMulticastLock("massimo-discovery")?.apply { setReferenceCounted(false) }

    override fun lock() {
        multicast?.acquire()
    }

    override fun unlock() {
        if (multicast?.isHeld == true) multicast.release()
    }

    override fun browse(listener: NsdManager.DiscoveryListener) = nsd.discoverServices(Discovery.TYPE, NsdManager.PROTOCOL_DNS_SD, listener)

    override fun unbrowse(listener: NsdManager.DiscoveryListener) = nsd.stopServiceDiscovery(listener)

    @RequiresApi(Build.VERSION_CODES.UPSIDE_DOWN_CAKE)
    override fun follow(info: NsdServiceInfo, on: Executor, report: (NsdServiceInfo) -> Unit): Any {
        val cb = object : NsdManager.ServiceInfoCallback {
            override fun onServiceInfoCallbackRegistrationFailed(errorCode: Int) {}
            override fun onServiceUpdated(serviceInfo: NsdServiceInfo) = report(serviceInfo)
            override fun onServiceLost() {}
            override fun onServiceInfoCallbackUnregistered() {}
        }
        nsd.registerServiceInfoCallback(info, on, cb)
        return cb
    }

    override fun unfollow(handle: Any) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) nsd.unregisterServiceInfoCallback(handle as NsdManager.ServiceInfoCallback)
    }

    @Suppress("DEPRECATION")
    override fun resolve(info: NsdServiceInfo, listener: NsdManager.ResolveListener) = nsd.resolveService(info, listener)
}

/** Found makes the `found` event of a resolved service, from the TXT keys `name`, `node`, `v`, `tls` and `fp`. */
object Found {
    fun event(serviceName: String, hosts: List<InetAddress>, port: Int, attrs: Map<String, ByteArray?>): JSONObject? {
        val host = pick(hosts) ?: return null
        if (port !in 1..65535) return null
        fun txt(key: String) = attrs[key]?.toString(Charsets.UTF_8)?.trim().orEmpty()
        val service = JSONObject()
            .put("name", txt("name").ifEmpty { serviceName })
            .put("host", host)
            .put("port", port)
            .put("node", txt("node"))
            .put("version", txt("v"))
            .put("tls", txt("tls") == "1")
            .put("fp", Fingerprint.canonical(txt("fp")) ?: "")
        return JSONObject().put("type", "found").put("service", service)
    }

    /** pick is the address to reach a server at: IPv4 first, then IPv6 but link-local, which a URL cannot name. */
    fun pick(hosts: List<InetAddress>): String? {
        val a = hosts.firstOrNull { it is Inet4Address && !it.isLoopbackAddress }
            ?: hosts.firstOrNull { it is Inet6Address && !it.isLinkLocalAddress && !it.isLoopbackAddress }
            ?: return null
        return a.hostAddress?.substringBefore('%')
    }
}
