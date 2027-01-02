// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import core.Core
import core.Events

/**
 * CoreLib is the server this build of the add-on carries: the `.aar` of `make
 * app-core-android` was there when it was made. It is the build that serves; a
 * release of the add-on is made with it. The sibling in `src/noCore` is the
 * add-on without it, which builds, lints and passes its JVM tests with no `.aar`.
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

    override fun users(dataDir: String): String = Core.users(dataDir)

    override fun createOwner(dataDir: String, name: String, password: String): String = Core.createOwner(dataDir, name, password)

    override fun setPassword(dataDir: String, name: String, password: String, secondFactorOff: Boolean): String =
        Core.setPassword(dataDir, name, password, secondFactorOff)

    override fun ca(dataDir: String): String = Core.ca(dataDir)

    override fun maintenance(dataDir: String): String = Core.maintenance(dataDir)

    override fun setMaintenance(dataDir: String, on: Boolean): String = Core.setMaintenance(dataDir, on)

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
