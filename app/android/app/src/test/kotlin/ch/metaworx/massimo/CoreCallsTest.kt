// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/**
 * CoreCallsTest checks the connect page's `core.*` calls (AP MobileApp v2.0,
 * Block 7; contract version 13): what each takes, what the page that asks for
 * something else is told, who may call them, and that the script defines them
 * for the connect page alone and where the app has the core built in.
 */
class CoreCallsTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private fun calls(initial: CoreSettings = CoreSettings()): Pair<CoreCalls, CoreRig> {
        val rig = CoreRig(tmp.root, initial)
        return CoreCalls(rig.controller) to rig
    }

    @Test
    fun theModeIsOneOfThree() {
        val (c, r) = calls()
        for (mode in CoreMode.entries) assertEquals(mode, c.setMode(mode.wire).mode)
        // the last, kept
        assertEquals(CoreMode.PERMANENT, CoreSettingsStore(r.settingsFile).get().mode)
        assertEquals(CoreMode.PERMANENT, c.status().mode)
    }

    @Test
    fun aModeThatIsNoneIsRefusedAndChangesNothing() {
        val (c, r) = calls(CoreSettings(CoreMode.FOREGROUND))
        for (bad in listOf<Any?>("always", "Foreground", "", null, JSONObject.NULL, 1, true, JSONObject())) {
            try {
                c.setMode(bad)
                fail("took $bad")
            } catch (e: BridgeException) {
                assertEquals("$bad", R.string.err_bad_call, e.text)
            }
        }
        assertEquals(CoreMode.FOREGROUND, c.status().mode)
        assertEquals(emptyList<String>(), r.log)
    }

    @Test
    fun theSwitchesAreBooleans() {
        val (c, _) = calls()
        assertEquals(true, c.setLan(true).lan)
        assertEquals(false, c.setLan(false).lan)
        assertEquals(true, c.setBoot(true).boot)
        assertEquals(false, c.setBoot(false).boot)
        for (bad in listOf<Any?>("true", "yes", 1, 0, null, JSONObject.NULL)) {
            for (call in listOf(c::setLan, c::setBoot)) {
                try {
                    call(bad)
                    fail("took $bad")
                } catch (e: BridgeException) {
                    assertEquals("$bad", R.string.err_bad_call, e.text)
                }
            }
        }
        assertEquals(false, c.status().lan)
        assertEquals(false, c.status().boot)
    }

    @Test
    fun theStatusIsTheControllers() {
        val (c, r) = calls(CoreSettings(CoreMode.FOREGROUND, lan = false, boot = true))
        assertEquals(r.controller.status(), c.status())
        assertEquals(true, c.status().boot)
    }

    // The page that asks is the connect page alone: a server's page, and any other, are refused before any call is made.
    @Test
    fun onlyTheConnectPageMayAsk() {
        for (call in listOf("core.status", "core.setMode", "core.setLan", "core.setBoot")) {
            assertTrue(call, Origins.allowed(Caller.CONNECT, call))
            assertFalse("$call from a server's page", Origins.allowed(Caller.SERVER, call))
            assertFalse("$call from another page", Origins.allowed(Caller.NONE, call))
        }
    }

    // The core is defined where the app has it built in, for the connect page: the script is called with whether it has.
    @Test
    fun theScriptIsCalledWithWhetherTheAppHasTheCore() {
        assertEquals("(function () {})(\"connect\", true);", BridgeScript.build("(function () {})", "connect", true))
        assertEquals("(function () {})(\"connect\", false);", BridgeScript.build("(function () {})", "connect", false))
        assertEquals("(function () {})(\"server\", false);", BridgeScript.build("(function () {})", "server", false))
    }

    @Test
    fun theScriptDefinesTheCoreForTheConnectPageWhereTheAppHasIt() {
        val script = File("src/main/res/raw/bridge.js").readText()
        val connect = script.substringAfter("if (kind === \"connect\") {").substringBefore("} else {")
        val server = script.substringAfter("if (kind === \"connect\") {").substringAfter("} else {").substringBefore("Object.defineProperty")
        assertTrue("the guard", connect.contains("if (hasCore === true) {"))
        assertEquals("api.core is defined once, behind it", 1, Regex("api\\.core =").findAll(connect).count())
        assertTrue(connect.indexOf("if (hasCore === true) {") < connect.indexOf("api.core ="))
        assertFalse("a server's page has no core", server.contains("core"))
        assertTrue("version 13", script.contains("const api = { version: 13 };"))
    }
}
