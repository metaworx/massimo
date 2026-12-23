// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.app.Application
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.os.Build
import android.os.PatternMatcher
import android.util.Log
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.ProcessLifecycleOwner
import java.io.File
import java.util.concurrent.Executors
import ch.metaworx.massimo.link.Link as ServerLink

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

    /** addonHost is the phone's side of the link to the add-on "Massimo Server". */
    val addonHost: AndroidAddonHost by lazy { AndroidAddonHost(this) }

    /**
     * addon is the link to the add-on "Massimo Server", the server on the phone (AP MobileApp v2.0, Block 7), the
     * process's: the page's calls and events reach the one link, which an activity made anew does not lose. It binds nothing
     * before the app is in front or the page asks.
     */
    val addon: AddonClient by lazy {
        AddonClient(
            host = addonHost,
            worker = Executors.newSingleThreadExecutor { r -> Thread(r, "massimo-addon").apply { isDaemon = true } },
            log = Logger { Log.w(LOG_TAG, it) },
        )
    }

    /** corePresent says whether the connect page has the server on the phone (`window.massimo.core`): [AddonRule.present]. */
    val corePresent: Boolean
        get() = AddonRule.present(addonHost.installed(), BuildConfig.FLAVOR == "play", Build.SUPPORTED_ABIS)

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
        // the screen going off included): the server of the mode "While the app is open" follows it
        ProcessLifecycleOwner.get().lifecycle.addObserver(
            LifecycleEventObserver { _, event ->
                when (event) {
                    Lifecycle.Event.ON_START -> addon.foreground(true)
                    Lifecycle.Event.ON_STOP -> addon.foreground(false)
                    else -> {}
                }
            },
        )
        watchAddon()
    }

    // watchAddon has the link made anew when the add-on is installed, updated or removed while the app runs. The system
    // alone sends these; the queries of the manifest let the app see the add-on's package.
    private fun watchAddon() {
        val receiver = object : BroadcastReceiver() {
            override fun onReceive(context: Context, intent: Intent) = addon.packageChanged()
        }
        val filter = IntentFilter().apply {
            addAction(Intent.ACTION_PACKAGE_ADDED)
            addAction(Intent.ACTION_PACKAGE_REPLACED)
            addAction(Intent.ACTION_PACKAGE_REMOVED)
            addDataScheme("package")
            addDataSchemeSpecificPart(ServerLink.addonOf(packageName), PatternMatcher.PATTERN_LITERAL)
        }
        ContextCompat.registerReceiver(this, receiver, filter, ContextCompat.RECEIVER_NOT_EXPORTED)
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
