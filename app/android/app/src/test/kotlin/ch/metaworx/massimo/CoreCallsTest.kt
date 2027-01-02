// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * CoreCallsTest checks the connect page's `core.*` calls (AP MobileApp v2.0,
 * Block 7; contract version 13): what each takes, what the page that asks for
 * something else is told, who may call them, and that the script defines them
 * for the connect page alone and where the phone can have the server.
 */
class CoreCallsTest {
    private val rig = AddonRig()
    private val calls = CoreCalls(rig.client)

    @After
    fun close() = rig.close()

    @Test
    fun theModeIsOneOfThree() {
        for (mode in ServerLink.MODES) assertEquals(mode, calls.setMode(mode).getString(ServerLink.MODE))
        assertEquals(ServerLink.MODE_PERMANENT, calls.status().getString(ServerLink.MODE))
    }

    @Test
    fun aModeThatIsNoneIsRefusedAndNothingIsAsked() {
        for (bad in listOf<Any?>("always", "Foreground", "", null, JSONObject.NULL, 1, true, JSONObject())) {
            try {
                calls.setMode(bad)
                fail("took $bad")
            } catch (e: BridgeException) {
                assertEquals("$bad", R.string.err_bad_call, e.text)
            }
        }
        assertEquals("the add-on was asked nothing", 0, rig.host.connections.size)
    }

    @Test
    fun theSwitchesAreBooleans() {
        assertEquals(true, calls.setLan(true).getBoolean(ServerLink.LAN))
        assertEquals(false, calls.setLan(false).getBoolean(ServerLink.LAN))
        assertEquals(true, calls.setBoot(true).getBoolean(ServerLink.BOOT))
        assertEquals(false, calls.setBoot(false).getBoolean(ServerLink.BOOT))
        rig.addon.log.clear()
        for (bad in listOf<Any?>("true", "yes", 1, 0, null, JSONObject.NULL)) {
            for (call in listOf(calls::setLan, calls::setBoot)) {
                try {
                    call(bad)
                    fail("took $bad")
                } catch (e: BridgeException) {
                    assertEquals("$bad", R.string.err_bad_call, e.text)
                }
            }
        }
        assertEquals(emptyList<String>(), rig.addon.log.toList())
    }

    @Test
    fun theMaintenanceSwitchIsABoolean() {
        assertEquals(true, calls.setMaintenance(true).getBoolean(ServerLink.MAINTENANCE_ON))
        assertEquals(true, calls.status().getBoolean(ServerLink.MAINTENANCE))
        assertEquals(false, calls.setMaintenance(false).getBoolean(ServerLink.MAINTENANCE_ON))
        rig.addon.log.clear()
        for (bad in listOf<Any?>("true", 1, null, JSONObject.NULL)) {
            try {
                calls.setMaintenance(bad)
                fail("took $bad")
            } catch (e: BridgeException) {
                assertEquals("$bad", R.string.err_bad_call, e.text)
            }
        }
        assertEquals(emptyList<String>(), rig.addon.log.toList())
    }

    @Test
    fun theDataIsDeletedThroughTheAddon() {
        assertEquals(false, calls.deleteData().getBoolean(ServerLink.DELETABLE))
        assertTrue(rig.addon.log.toString(), "deleteData" in rig.addon.log)
    }

    // The users' calls pass what they were given to the add-on, and answer what it says; a name, a password or a switch of
    // another kind asks it nothing. No password goes to the app's log.
    @Test
    fun theUsersCallsPassTheirArgumentsOn() {
        rig.addon.users = """["anna","bert"]"""
        rig.addon.writes = """{"refused":"common"}"""
        assertEquals("""["anna","bert"]""", calls.users().toString())
        assertEquals("common", calls.createOwner("anna", "walnut-river-lantern").getString(ServerLink.REFUSED))
        rig.addon.writes = """{"code":"abcde-fghij","code_expires_at":"2026-12-30T00:00:00Z"}"""
        assertEquals("abcde-fghij", calls.setPassword("bert", "copper-meadow-violin", true).getString("code"))
        assertEquals(listOf("walnut-river-lantern", "copper-meadow-violin"), rig.addon.passwords.toList())
        assertTrue(rig.addon.log.toString(), rig.addon.log.containsAll(listOf("users", "createOwner anna", "setPassword bert true")))
        assertFalse(rig.warnings.toString(), rig.warnings.any { "walnut" in it || "copper" in it })
        rig.addon.log.clear()
        for (bad in listOf<Any?>(null, JSONObject.NULL, 1, true)) {
            for (ask in listOf<() -> Any>({ calls.createOwner(bad, "p") }, { calls.createOwner("n", bad) },
                { calls.setPassword(bad, "p", false) }, { calls.setPassword("n", bad, false) })) {
                try {
                    ask()
                    fail("took $bad")
                } catch (e: BridgeException) {
                    assertEquals("$bad", R.string.err_bad_call, e.text)
                }
            }
        }
        for (bad in listOf<Any?>("true", 1, null)) {
            try {
                calls.setPassword("n", "p", bad)
                fail("took $bad")
            } catch (e: BridgeException) {
                assertEquals("$bad", R.string.err_bad_call, e.text)
            }
        }
        assertEquals(emptyList<String>(), rig.addon.log.toList())
    }

    // The page that asks is the connect page alone: a server's page, and any other, are refused before any call is made.
    @Test
    fun onlyTheConnectPageMayAsk() {
        for (call in listOf("core.status", "core.setMode", "core.setLan", "core.setBoot", "core.install", "core.setup", "core.users",
            "core.createOwner", "core.setPassword", "core.setMaintenance", "core.deleteData")) {
            assertTrue(call, Origins.allowed(Caller.CONNECT, call))
            assertFalse("$call from a server's page", Origins.allowed(Caller.SERVER, call))
            assertFalse("$call from another page", Origins.allowed(Caller.NONE, call))
        }
    }

    // The core is defined where the phone can have the server, for the connect page: the script is called with whether it can.
    @Test
    fun theScriptIsCalledWithWhetherThePhoneCanHaveTheServer() {
        assertEquals("(function () {})(\"connect\", true);", BridgeScript.build("(function () {})", "connect", true))
        assertEquals("(function () {})(\"connect\", false);", BridgeScript.build("(function () {})", "connect", false))
        assertEquals("(function () {})(\"server\", false);", BridgeScript.build("(function () {})", "server", false))
    }

    @Test
    fun theScriptDefinesTheCoreForTheConnectPageWhereThePhoneCanHaveIt() {
        val script = File("src/main/res/raw/bridge.js").readText()
        val connect = script.substringAfter("if (kind === \"connect\") {").substringBefore("} else {")
        val server = script.substringAfter("if (kind === \"connect\") {").substringAfter("} else {").substringBefore("Object.defineProperty")
        assertTrue("the guard", connect.contains("if (hasCore === true) {"))
        assertEquals("api.core is defined once, behind it", 1, Regex("api\\.core =").findAll(connect).count())
        assertTrue(connect.indexOf("if (hasCore === true) {") < connect.indexOf("api.core ="))
        for (call in listOf("status", "setMode", "setLan", "setBoot", "install", "setup", "users", "createOwner", "setPassword",
            "setMaintenance", "deleteData")) {
            assertTrue(call, connect.substringAfter("api.core =").contains("$call: (") && connect.contains("call(\"core.$call\""))
        }
        assertFalse("a server's page has no core", server.contains("core"))
        assertTrue("version 14", script.contains("const api = { version: 14 };"))
    }
}
