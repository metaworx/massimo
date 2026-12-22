// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import core.Core
import core.Events

/**
 * CoreLib is the server this build carries: the `.aar` of `make
 * app-core-android` was there when it was made. It is the build with the
 * core, which no release build is yet: `ci.yml` hands the `.aar` to its app
 * jobs, while `build.yml`, `release.yml` and F-Droid do not run `make
 * app-core-android` (the APK's packaging waits for the owner's decision). The
 * sibling in `src/noCore` is the client alone.
 */
internal object CoreLib {
    /** factory makes the server's host, which loads its library at its first call, and not before. */
    val factory: (() -> CoreHost)? = { GoCore() }
}

/**
 * GoCore is [CoreHost] over gomobile's `core.Core`. Its first call into
 * `Core` loads the native library (`Seq.touch`), which is why it is made when
 * the server is first to start and no sooner.
 */
private class GoCore : CoreHost {
    override fun start(dataDir: String, listen: String, optionsJson: String) = Core.start(dataDir, listen, optionsJson)

    override fun stop() = Core.stop()

    override fun status(): String = Core.status()

    override fun setEvents(events: CoreEvents?) {
        Core.setEvents(
            events?.let { e ->
                object : Events {
                    override fun onStatus(json: String) = e.onStatus(json)

                    override fun onNotification(json: String) = e.onNotification(json)
                }
            },
        )
    }
}
