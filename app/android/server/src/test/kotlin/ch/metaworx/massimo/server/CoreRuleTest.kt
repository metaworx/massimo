// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * The rule of the three modes (AP MobileApp v2.0, Block 7; docs/app.md, "The
 * server on the phone"), as a table written out, not derived: every mode, with
 * the app in front and not, the LAN switch and the boot switch on and off.
 */
class CoreRuleTest {
    @Test
    fun theCoreRunsByModeAndByTheAppInFront() {
        // mode, app in front -> the core is to run
        val table = listOf(
            Triple(CoreMode.OFF, false, false),
            Triple(CoreMode.OFF, true, false),
            Triple(CoreMode.FOREGROUND, false, false),
            Triple(CoreMode.FOREGROUND, true, true),
            Triple(CoreMode.PERMANENT, false, true),
            Triple(CoreMode.PERMANENT, true, true),
        )
        for ((mode, front, want) in table) assertEquals("$mode, app in front: $front", want, CoreRule.wantRunning(mode, front))
    }

    // The core may run where it is wanted and, in Always, the service is on: a core with no service to keep its process is not started.
    @Test
    fun theCoreMayRunInAlwaysOnlyWhileTheServiceIsOn() {
        // mode, app in front, the service is on -> the core may run
        val table = listOf(
            listOf(CoreMode.OFF, false, false, false),
            listOf(CoreMode.OFF, true, true, false),
            listOf(CoreMode.FOREGROUND, false, false, false),
            listOf(CoreMode.FOREGROUND, false, true, false),
            listOf(CoreMode.FOREGROUND, true, false, true),
            listOf(CoreMode.FOREGROUND, true, true, true),
            listOf(CoreMode.PERMANENT, false, false, false),
            listOf(CoreMode.PERMANENT, true, false, false),
            listOf(CoreMode.PERMANENT, false, true, true),
            listOf(CoreMode.PERMANENT, true, true, true),
        )
        for (row in table) assertEquals("$row", row[3], CoreRule.mayRun(row[0] as CoreMode, row[1] as Boolean, row[2] as Boolean))
    }

    // The core's SQLite makes statx and clock_gettime64 at every Start on 32-bit ARM and x86, which Android's seccomp policy for apps
    // allows from Android 11 only: a 64-bit process runs it on every Android, a 32-bit one from API 30.
    @Test
    fun thePhoneCanRunTheCoreIn64BitOrFromAndroid11() {
        // 64-bit process, API level -> the phone can run the core
        val table = listOf(
            Triple(true, 26, true),
            Triple(true, 30, true),
            Triple(true, 36, true),
            Triple(false, 26, false),
            Triple(false, 29, false),
            Triple(false, 30, true),
            Triple(false, 36, true),
        )
        for ((is64Bit, sdkInt, can) in table) assertEquals("64-bit $is64Bit, API $sdkInt", can, CoreRule.phoneCanRun(is64Bit, sdkInt))
    }

    @Test
    fun theServiceRunsInThePermanentModeAlone() {
        assertEquals(false, CoreRule.wantService(CoreMode.OFF))
        assertEquals(false, CoreRule.wantService(CoreMode.FOREGROUND))
        assertEquals(true, CoreRule.wantService(CoreMode.PERMANENT))
    }

    // What the service does at a start command, as a table written out: it stays for Always alone, calls startForeground in every
    // row (the promise of startForegroundService), and sets the mode off for the notification's "Switch off" alone.
    @Test
    fun theServiceFollowsItsStartCommand() {
        // "Switch off" command, kept mode, the build has the core, the server has an owner -> startForeground, stays, sets
        // the mode off
        val table = listOf(
            listOf(false, CoreMode.OFF, true, true, true, false, false),
            listOf(false, CoreMode.FOREGROUND, true, true, true, false, false),
            listOf(false, CoreMode.PERMANENT, true, true, true, true, false),
            listOf(false, CoreMode.PERMANENT, true, false, true, false, false),
            listOf(true, CoreMode.OFF, true, true, true, false, true),
            listOf(true, CoreMode.FOREGROUND, true, true, true, false, true),
            listOf(true, CoreMode.PERMANENT, true, true, true, false, true),
            listOf(true, CoreMode.PERMANENT, true, false, true, false, true),
            listOf(false, CoreMode.OFF, false, true, true, false, false),
            listOf(false, CoreMode.FOREGROUND, false, true, true, false, false),
            listOf(false, CoreMode.PERMANENT, false, true, true, false, false),
            listOf(true, CoreMode.PERMANENT, false, true, true, false, false),
        )
        for (row in table) {
            val plan = CoreRule.startPlan(row[0] as Boolean, row[1] as CoreMode, row[2] as Boolean, row[3] as Boolean)
            assertEquals("$row", StartPlan(foreground = row[4] as Boolean, keep = row[5] as Boolean, switchOff = row[6] as Boolean), plan)
        }
    }

    // The two switches are kept in every mode, and count where the mode runs the core: the LAN in both that run it, the boot in Always alone.
    @Test
    fun theSwitchesCountWhereTheirModeRuns() {
        // mode, lan, boot -> the LAN is open, the service starts with the phone
        val table = listOf(
            listOf(CoreMode.OFF, false, false, false, false),
            listOf(CoreMode.OFF, true, false, false, false),
            listOf(CoreMode.OFF, false, true, false, false),
            listOf(CoreMode.OFF, true, true, false, false),
            listOf(CoreMode.FOREGROUND, false, false, false, false),
            listOf(CoreMode.FOREGROUND, true, false, true, false),
            listOf(CoreMode.FOREGROUND, false, true, false, false),
            listOf(CoreMode.FOREGROUND, true, true, true, false),
            listOf(CoreMode.PERMANENT, false, false, false, false),
            listOf(CoreMode.PERMANENT, true, false, true, false),
            listOf(CoreMode.PERMANENT, false, true, false, true),
            listOf(CoreMode.PERMANENT, true, true, true, true),
        )
        for (row in table) {
            val s = CoreSettings(row[0] as CoreMode, row[1] as Boolean, row[2] as Boolean)
            assertEquals("$s: the LAN", row[3], CoreRule.wantLan(s))
            assertEquals("$s: at boot", row[4], CoreRule.startsAtBoot(s))
        }
    }

    @Test
    fun theCoreListensAtTheLoopbackOrEverywhere() {
        assertEquals("127.0.0.1:8099", CoreRule.listen(false))
        assertEquals(":8099", CoreRule.listen(true))
    }

    // No proxy, nothing beyond the two keys and the version: the core refuses a key it does not know.
    @Test
    fun theCoresOptions() {
        val off = JSONObject(CoreRule.options(false, "Test phone", "0.20.0"))
        assertEquals(setOf("announce", "name", "version"), off.keys().asSequence().toSet())
        assertEquals(false, off.getBoolean("announce"))
        assertEquals("Test phone", off.getString("name"))
        assertEquals("v0.20.0", off.getString("version"))
        assertEquals(true, JSONObject(CoreRule.options(true, "Test phone", "v0.20.0")).getBoolean("announce"))
        assertEquals("v0.20.0", JSONObject(CoreRule.options(true, "Test phone", "v0.20.0")).getString("version"))
    }
}
