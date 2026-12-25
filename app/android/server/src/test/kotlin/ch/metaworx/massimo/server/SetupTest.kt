// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import ch.metaworx.massimo.server.Setup.Step.BATTERY
import ch.metaworx.massimo.server.Setup.Step.NOTIFICATIONS
import ch.metaworx.massimo.server.Setup.Step.SERVICE
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * SetupTest holds what the add-on's screen does when the app asks it to set Always up (AP MobileApp v2.0, Block 7): nothing
 * where the user did not choose Always, so that no other app that starts the screen can do more than the user did.
 */
class SetupTest {
    @Test
    fun nothingWhereAlwaysIsNotTheChoice() {
        for (mode in listOf(CoreMode.OFF, CoreMode.FOREGROUND)) {
            for (notifications in listOf(false, true)) {
                for (battery in listOf(false, true)) {
                    assertEquals("$mode", emptyList<Setup.Step>(), Setup.steps(mode, 36, notifications, battery))
                }
            }
        }
    }

    @Test
    fun alwaysAsksForWhatItLacksInItsOrder() {
        // API level, notifications granted, out of battery optimisation -> the steps
        val table = listOf(
            listOf(33, false, false) to listOf(NOTIFICATIONS, SERVICE, BATTERY),
            listOf(36, false, true) to listOf(NOTIFICATIONS, SERVICE),
            listOf(36, true, false) to listOf(SERVICE, BATTERY),
            listOf(36, true, true) to listOf(SERVICE),
            // before Android 13 the notifications need no asking
            listOf(32, false, false) to listOf(SERVICE, BATTERY),
            listOf(26, false, true) to listOf(SERVICE),
        )
        for ((given, steps) in table) {
            val (sdk, notifications, battery) = given
            assertEquals("$given", steps, Setup.steps(CoreMode.PERMANENT, sdk as Int, notifications as Boolean, battery as Boolean))
        }
    }
}
