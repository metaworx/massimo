// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Test

/** What the phone's start does (AP MobileApp v2.0, Block 7): the service starts for Always with its switch on, and for nothing else. */
class BootTest {
    // The phone's start starts the service for Always with the switch on, and for nothing else, from the system's action alone.
    @Test
    fun theBootStartsTheServiceForAlwaysWithTheSwitchOn() {
        for (mode in CoreMode.entries) {
            for (boot in listOf(false, true)) {
                for (lan in listOf(false, true)) {
                    var started = 0
                    Boot.receive(Intent.ACTION_BOOT_COMPLETED, CoreSettings(mode, lan, boot), built = true, owned = true) { started++ }
                    assertEquals("$mode, boot $boot, lan $lan", if (mode == CoreMode.PERMANENT && boot) 1 else 0, started)
                }
            }
        }
    }

    // Without an owner the server does not run (D205-C), and the phone's start starts nothing.
    @Test
    fun aServerWithoutAnOwnerIsNotStartedAtBoot() {
        var started = 0
        Boot.receive(Intent.ACTION_BOOT_COMPLETED, CoreSettings(CoreMode.PERMANENT, lan = false, boot = true), built = true, owned = false) { started++ }
        assertEquals(0, started)
    }

    @Test
    fun noOtherActionAndNoBuildWithoutTheCoreStartsTheService() {
        val always = CoreSettings(CoreMode.PERMANENT, lan = false, boot = true)
        var started = 0
        for (action in listOf(null, "android.intent.action.MY_PACKAGE_REPLACED", "android.intent.action.LOCKED_BOOT_COMPLETED", "ch.metaworx.massimo.core.OFF", "")) {
            Boot.receive(action, always, built = true, owned = true) { started++ }
        }
        Boot.receive(Intent.ACTION_BOOT_COMPLETED, always, built = false, owned = true) { started++ }
        assertEquals(0, started)
    }
}
