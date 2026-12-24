// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test

/**
 * Where the add-on has a server (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"): the build carries
 * the core and the phone can run it ([CoreRule.phoneCanRun]), decided in [CoreOnPhone] alone. Where it has none the controller is
 * never made (so no card, no `core` object, no library loaded), and what is kept starts nothing.
 */
class CoreOnPhoneTest {
    private val carried: () -> CoreHost = { error("the host is never made by a test of the decision") }

    @Test
    fun theAddonHasTheServerWhereTheBuildCarriesItAndThePhoneCanRunIt() {
        // 64-bit process, API level -> the add-on has a server, with the core carried
        val table = listOf(
            Triple(true, 26, true),
            Triple(true, 36, true),
            Triple(false, 26, false),
            Triple(false, 29, false),
            Triple(false, 30, true),
            Triple(false, 36, true),
        )
        for ((is64Bit, sdkInt, has) in table) {
            assertEquals("64-bit $is64Bit, API $sdkInt", has, CoreOnPhone.of(carried, is64Bit, sdkInt) != null)
            // a build that carries none has none on any phone
            assertNull("no core carried, 64-bit $is64Bit, API $sdkInt", CoreOnPhone.of(null, is64Bit, sdkInt))
        }
        assertEquals("the factory is the build's own", carried, CoreOnPhone.of(carried, true, 26))
    }

    // The choices kept in the file may say Always or While the app is open on a phone that cannot run the core (the file is as kept, and
    // the rule is the phone's): nothing starts there, not at the phone's start, not after an update, and a start command of the service
    // ends at once; the same choices on a phone that can run it start.
    @Test
    fun aKeptModeStartsNothingWhereThePhoneCannotRunTheCore() {
        for ((is64Bit, sdkInt, runs) in listOf(Triple(false, 26, false), Triple(false, 29, false), Triple(true, 26, true), Triple(false, 30, true))) {
            val built = CoreOnPhone.of(carried, is64Bit, sdkInt) != null
            for (mode in CoreMode.entries) {
                for (boot in listOf(false, true)) {
                    val settings = CoreSettings(mode, lan = true, boot = boot)
                    var atBoot = 0
                    var afterUpdate = 0
                    Boot.receive(Intent.ACTION_BOOT_COMPLETED, settings, built, owned = true) { atBoot++ }
                    Updated.receive(Intent.ACTION_MY_PACKAGE_REPLACED, settings, built, owned = true) { afterUpdate++ }
                    val label = "64-bit $is64Bit, API $sdkInt, $mode, boot $boot"
                    assertEquals("$label: at the phone's start", if (runs && mode == CoreMode.PERMANENT && boot) 1 else 0, atBoot)
                    assertEquals("$label: after an update", if (runs && mode == CoreMode.PERMANENT) 1 else 0, afterUpdate)
                    // the service's start command: it stays for Always where the add-on has the core, and never otherwise
                    assertEquals("$label: the service stays", runs && mode == CoreMode.PERMANENT, CoreRule.startPlan(off = false, mode, built, owned = true).keep)
                    assertEquals("$label: Switch off sets the mode", runs, CoreRule.startPlan(off = true, mode, built, owned = true).switchOff)
                }
            }
        }
        assertNotNull(CoreOnPhone.of(carried, false, 30))
    }
}
