// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.Application
import android.content.pm.PackageManager
import android.os.Build
import android.util.Log
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.ProcessLifecycleOwner
import java.io.File
import java.util.concurrent.Executors

/**
 * MassimoApp is the app's process (AP MobileApp, D102-A): it holds what
 * lives with the process rather than with an activity, the servers kept,
 * the sessions kept in memory ([keeper]) and what was checked of them
 * ([checks]), so that an activity made anew, by the phone's dark mode or
 * language or the app's Appearance, keeps them (the manifest's
 * configChanges stays as it is: AppCompat's night mode needs the new
 * activity). At the process's start, before any activity, each server's
 * session recorded as held that the app no longer holds, the memory of the
 * process before gone with it, moves into the server's `unended`, so that
 * the next session the app holds there for that user ends it, or its
 * revoke code at the next contact; a sealed session, still held, stays.
 */
class MassimoApp : Application() {
    /** servers are the servers the app keeps, one store for the process. */
    lateinit var servers: ServerStore
        private set

    /** keeper keeps the sessions held, in memory or sealed. */
    lateinit var keeper: SessionKeeper
        private set

    /** checks are what the checks found of the sessions held. */
    val checks = Checks()

    /** proven is what was found of addresses while the process runs: the certificates a signed answer proved (AP ServerTrust). */
    val proven = Proven()

    /** dialer opens the app's own requests, those at the reverse proxy's address at home through a proxy of its own. */
    val dialer: Dialer by lazy { Dialer({ DeviceNet.current(applicationContext) }) }

    /** route is the way to the server whose page is shown, and the proxy of it, for the process (AP ServerTrust, Block 13). */
    val route: RouteSwitch by lazy { RouteSwitch(WebViewOverride(applicationContext), { DeviceNet.current(applicationContext) }, dialer) }

    /** gone keeps the removed servers' revoke codes still to post (D112-A, D116-A). */
    lateinit var gone: GoneStore
        private set

    /**
     * core is the server on the phone (AP MobileApp v2.0, Block 7), the process's: its service and the page's calls
     * reach the one controller, which an activity made anew does not lose. Null where this build has no core, or the phone cannot run it
     * ([CoreOnPhone]); made at the first ask, which loads no library: the core's own is loaded at its first start alone.
     */
    val core: CoreController? by lazy {
        CoreOnPhone.factory?.let { factory ->
            CoreController(
                factory = factory,
                store = CoreSettingsStore(CoreFiles.settings(this)),
                dataDir = CoreFiles.data(this),
                phone = CorePhoneAndroid(this),
                service = CoreServiceAndroid(this),
                keepOpen = KeepOpen()::write,
                texts = Texts { id, args -> getString(id, *args) },
                log = Logger { Log.w(LOG_TAG, it) },
                // one thread, which Start and Stop (up to 30 s) never overlap on, and which holds up no other
                worker = Executors.newSingleThreadExecutor { r -> Thread(r, "massimo-core").apply { isDaemon = true } },
            )
        }
    }

    private lateinit var logins: LoginStore

    /** bindKeys are the phone's signing keys of the bound logins, in StrongBox where the phone has it (AP MobileApp v1.7, D147-E). */
    lateinit var bindKeys: BindSource
        private set

    /** keyProof makes the phone's signatures and keeps what it learnt of each server's clock, for the process, so that an activity made anew keeps it. */
    lateinit var keyProof: KeyProof
        private set

    override fun onCreate() {
        super.onCreate()
        servers = ServerStore(File(filesDir, "servers.json"))
        val tokens = TokenStore(File(filesDir, "tokens.json"), KeystoreSealer())
        // Version 1's switch kept a session behind a prompt the app asks no more.
        servers.takeLegacy().forEach { tokens.remove(it) }
        keeper = SessionKeeper(tokens)
        logins = LoginStore(File(filesDir, "logins.json"))
        gone = GoneStore(File(filesDir, "gone.json"))
        bindKeys = BindKey(Build.VERSION.SDK_INT >= Build.VERSION_CODES.P && packageManager.hasSystemFeature(PackageManager.FEATURE_STRONGBOX_KEYSTORE))
        keyProof = KeyProof(bindKeys, servers::secureOf)
        runCatching { keeper.leaveForgotten(servers, logins) }
        // the app in front, by the process's lifecycle (STARTED, which it keeps for ~700 ms after the last activity stops,
        // the screen going off included): the core of the mode "While the app is open" follows it
        if (CoreOnPhone.factory != null) {
            ProcessLifecycleOwner.get().lifecycle.addObserver(
                LifecycleEventObserver { _, event ->
                    when (event) {
                        Lifecycle.Event.ON_START -> core?.appForeground(true)
                        Lifecycle.Event.ON_STOP -> core?.appForeground(false)
                        else -> {}
                    }
                },
            )
        }
    }

    /**
     * exit drops the sessions kept in memory as the process's end does, each
     * one recorded as held moving into its server's `unended` at once: the
     * list's Exit (D91-A), which then ends the task.
     */
    fun exit() {
        keeper.dropMemory()
        checks.clear()
        runCatching { keeper.leaveForgotten(servers, logins) }
    }

    private companion object {
        const val LOG_TAG = "Massimo"
    }
}
