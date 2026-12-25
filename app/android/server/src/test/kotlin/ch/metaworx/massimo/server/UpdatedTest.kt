// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Test

/** What the add-on's own update does (AP MobileApp v2.0, Block 7): the service starts again for Always, the boot switch aside, and for nothing else. */
class UpdatedTest {
    // An update starts the service for Always whatever the boot switch and the LAN switch say, and for no other mode, from the system's action alone.
    @Test
    fun theUpdateStartsTheServiceForAlwaysWhateverTheSwitchesSay() {
        for (mode in CoreMode.entries) {
            for (boot in listOf(false, true)) {
                for (lan in listOf(false, true)) {
                    var started = 0
                    Updated.receive(Intent.ACTION_MY_PACKAGE_REPLACED, CoreSettings(mode, lan, boot), built = true, owned = true) { started++ }
                    assertEquals("$mode, boot $boot, lan $lan", if (mode == CoreMode.PERMANENT) 1 else 0, started)
                }
            }
        }
    }

    // Without an owner the server does not run (D205-C), and an update starts nothing.
    @Test
    fun aServerWithoutAnOwnerIsNotStartedAfterAnUpdate() {
        var started = 0
        Updated.receive(Intent.ACTION_MY_PACKAGE_REPLACED, CoreSettings(CoreMode.PERMANENT, lan = false, boot = true), built = true, owned = false) { started++ }
        assertEquals(0, started)
    }

    @Test
    fun noOtherActionAndNoBuildWithoutTheCoreStartsTheService() {
        val always = CoreSettings(CoreMode.PERMANENT, lan = false, boot = true)
        var started = 0
        for (action in listOf(null, Intent.ACTION_BOOT_COMPLETED, "android.intent.action.LOCKED_BOOT_COMPLETED", "ch.metaworx.massimo.core.OFF", "")) {
            Updated.receive(action, always, built = true, owned = true) { started++ }
        }
        Updated.receive(Intent.ACTION_MY_PACKAGE_REPLACED, always, built = false, owned = true) { started++ }
        assertEquals(0, started)
    }

    // The phone's start is the boot's, and the update's is not: the two receivers never take each other's action.
    @Test
    fun theBootAndTheUpdateDoNotTakeEachOthersAction() {
        val always = CoreSettings(CoreMode.PERMANENT, lan = false, boot = true)
        var started = 0
        Boot.receive(Intent.ACTION_MY_PACKAGE_REPLACED, always, built = true, owned = true) { started++ }
        Updated.receive(Intent.ACTION_BOOT_COMPLETED, always, built = true, owned = true) { started++ }
        assertEquals(0, started)
    }
}
