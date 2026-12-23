// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.app.Application
import android.util.Log
import java.util.concurrent.Executors

/**
 * ServerApp is the add-on's process (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"): it holds the one
 * controller of the server, which the service, the link, the screen and the receivers reach. The process starts when the app
 * binds the add-on, when the phone starts it or at its own update, and starts nothing by itself: the core runs at a command of
 * the app, at the service's word or at the user's own.
 */
class ServerApp : Application() {
    /**
     * core is the server on the phone, or null where this build has none or the phone cannot run it ([CoreOnPhone]); made at
     * the first ask, which loads no library: the core's own is loaded at its first start alone.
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

    internal companion object {
        const val LOG_TAG = "Massimo"
    }
}
