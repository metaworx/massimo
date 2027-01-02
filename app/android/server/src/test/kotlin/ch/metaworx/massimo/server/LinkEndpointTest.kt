// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener
import ch.metaworx.massimo.link.Link
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.lang.reflect.InvocationTargetException

/**
 * LinkEndpointTest holds what the calls of the link do (AP MobileApp v2.0, Block 7): every one behind the caller check, and
 * with it the same words the controller says.
 */
class LinkEndpointTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val app = 10002
    private val other = 10003
    private var caller = app
    private val warned = mutableListOf<String>()
    private val rig by lazy { CoreRig(tmp.root) }
    private val clients by lazy { Clients { front -> rig.controller.appForeground(front) } }

    private fun endpoint(core: CoreController? = rig.controller) = LinkEndpoint(
        allowed = { it == app },
        callingUid = { caller },
        core = core,
        clients = clients,
        cannotRun = { "cannot run" },
        log = Logger { warned += it },
    )

    // Every method of the AIDL has one of the endpoint's of its name and parameters, and each of them refuses a caller that is
    // not the app: nothing is changed, nothing attached, nothing told. A method added to the AIDL fails here until it is one.
    @Test
    fun everyCallIsRefusedToAnyOtherCaller() {
        val calls = IMassimoServer::class.java.declaredMethods.filter { !it.isSynthetic && it.name != "asBinder" }
        assertEquals(
            setOf("protocol", "status", "setMode", "setLan", "setBoot", "attach", "detach", "foreground", "createOwner", "setPassword", "users", "setMaintenance", "deleteData"),
            calls.map { it.name }.toSet(),
        )
        val endpoint = endpoint()
        val listener = FakeListener()
        // a listener attached by the app: an intruder's calls leave it attached
        endpoint.attach(listener)
        caller = other
        rig.log.clear()
        for (call in calls) {
            val method = LinkEndpoint::class.java.getMethod(call.name, *call.parameterTypes)
            val args = call.parameterTypes.map { type ->
                when (type) {
                    java.lang.Boolean.TYPE -> true
                    String::class.java -> Link.MODE_PERMANENT
                    IMassimoServerListener::class.java -> FakeListener()
                    else -> fail("a parameter of another kind: $type")
                }
            }
            val thrown = assertThrows(call.name, InvocationTargetException::class.java) { method.invoke(endpoint, *args.toTypedArray()) }
            assertTrue("${call.name}: ${thrown.cause}", thrown.cause is SecurityException)
        }
        assertEquals("nothing was done", emptyList<String>(), rig.log)
        assertEquals("the mode is as it was", CoreMode.OFF, rig.controller.settings().mode)
        assertEquals("the app's listener stays", 1, listener.binder.linked)
        assertEquals("each refusal is warned of", calls.size, warned.size)
    }

    @Test
    fun theAppIsAnswered() {
        val endpoint = endpoint()
        assertEquals(Link.PROTOCOL, endpoint.protocol())
        assertEquals(Link.MODE_OFF, JSONObject(endpoint.status()).getString(Link.MODE))
        assertEquals(Link.MODE_FOREGROUND, JSONObject(endpoint.setMode(Link.MODE_FOREGROUND)).getString(Link.MODE))
        assertEquals(true, JSONObject(endpoint.setLan(true)).getBoolean(Link.LAN))
        assertEquals(true, JSONObject(endpoint.setBoot(true)).getBoolean(Link.BOOT))
        assertEquals(CoreSettings(CoreMode.FOREGROUND, lan = true, boot = true), rig.controller.settings())

        assertEquals(true, JSONObject(endpoint.setMaintenance(true)).getBoolean(Link.MAINTENANCE_ON))
        assertEquals(true, JSONObject(endpoint.status()).getBoolean(Link.MAINTENANCE))
        assertEquals(false, JSONObject(endpoint.setMaintenance(false)).getBoolean(Link.MAINTENANCE_ON))

        val listener = FakeListener()
        endpoint.attach(listener)
        endpoint.foreground(listener, true)
        assertEquals(true, JSONObject(endpoint.status()).getBoolean(Link.RUNNING))
        endpoint.foreground(listener, false)
        assertEquals(false, JSONObject(endpoint.status()).getBoolean(Link.RUNNING))
        endpoint.detach(listener)
        assertEquals(0, listener.binder.linked)
    }

    @Test
    fun aModeThatIsNoneIsRefusedAsAnArgument() {
        val endpoint = endpoint()
        for (mode in listOf(null, "", "Always", "permanent ")) {
            assertThrows("$mode", IllegalArgumentException::class.java) { endpoint.setMode(mode) }
        }
        assertEquals(CoreMode.OFF, rig.controller.settings().mode)
    }

    // The calls on the users are the controller's; a mode that needs an owner the server has not is refused with the word
    // the app reads, and what the core throws reaches the app as an IllegalStateException with none of its words, the log
    // by its class alone.
    @Test
    fun theUsersCallsAreTheCoresAndKeepItsWordsFromTheApp() {
        val ownerless = CoreRig(tmp.newFolder(), owned = false)
        val bare = endpoint(core = ownerless.controller)
        val e = assertThrows(IllegalStateException::class.java) { bare.setMode(Link.MODE_PERMANENT) }
        assertEquals(Link.NO_OWNER, e.message)
        assertEquals("{}", bare.createOwner("anna", "walnut-river-lantern"))
        assertEquals("""["anna"]""", bare.users())
        assertEquals("{}", bare.setPassword("anna", "copper-meadow-violin", false))
        assertEquals(listOf("createOwner anna", "users", "setPassword anna false"), ownerless.log)
        assertEquals(listOf("walnut-river-lantern", "copper-meadow-violin"), ownerless.passwords.toList())

        ownerless.failUsers = java.io.IOException("core: the words of the core")
        for (call in listOf<() -> String>({ bare.users() }, { bare.createOwner("b", "p") }, { bare.setPassword("b", "p", true) })) {
            val thrown = assertThrows(IllegalStateException::class.java) { call() }
            assertEquals("the word the app says in its own", Link.USERS_FAILED, thrown.message)
        }
        assertEquals("what the log holds of a failed call: its class and no word of the core's",
            List(3) { "link: a call on the users failed: IOException" }, warned)
        assertTrue(warned.toString(), warned.none { "walnut" in it || "copper" in it })

        for (call in listOf<() -> String>({ bare.createOwner(null, "p") }, { bare.createOwner("n", null) },
            { bare.setPassword(null, "p", false) }, { bare.setPassword("n", null, false) })) {
            assertThrows(IllegalArgumentException::class.java) { call() }
        }
    }

    // A build without the core, or a phone that cannot run it: the status says so with everything off, and a change is refused.
    @Test
    fun aPhoneThatCannotRunTheServerSaysSo() {
        val endpoint = endpoint(core = null)
        val status = JSONObject(endpoint.status())
        assertEquals(Link.MODE_OFF, status.getString(Link.MODE))
        assertEquals("cannot run", status.getString(Link.ERROR))
        assertEquals(false, status.getBoolean(Link.RUNNING))
        assertEquals(false, status.getBoolean(Link.NEEDS_SETUP))
        assertEquals(Link.CANNOT_RUN, assertThrows(IllegalStateException::class.java) { endpoint.setMode(Link.MODE_PERMANENT) }.message)
        assertThrows(IllegalStateException::class.java) { endpoint.setLan(true) }
        assertThrows(IllegalStateException::class.java) { endpoint.setBoot(true) }
        assertEquals(Link.CANNOT_RUN, assertThrows(IllegalStateException::class.java) { endpoint.users() }.message)
        assertThrows(IllegalStateException::class.java) { endpoint.createOwner("anna", "walnut-river-lantern") }
        assertThrows(IllegalStateException::class.java) { endpoint.setPassword("anna", "walnut-river-lantern", false) }
        assertEquals(Link.CANNOT_RUN, assertThrows(IllegalStateException::class.java) { endpoint.setMaintenance(true) }.message)
        assertEquals(false, status.getBoolean(Link.MAINTENANCE))
        assertEquals(Link.CANNOT_RUN, assertThrows(IllegalStateException::class.java) { endpoint.deleteData() }.message)
    }

    // The data is deleted through the endpoint, and a server that is not off is refused with its own word.
    @Test
    fun theDataIsDeletedOrRefused() {
        val endpoint = endpoint()
        endpoint.setMode(Link.MODE_FOREGROUND)
        assertEquals(Link.NOT_OFF, assertThrows(IllegalStateException::class.java) { endpoint.deleteData() }.message)
        endpoint.setMode(Link.MODE_OFF)
        assertEquals(false, JSONObject(endpoint.deleteData()).getBoolean(Link.DELETABLE))
    }

    // A switch of the maintenance mode that the core did not make is a choice that could not be kept, in the app's words;
    // the log has the class of what was thrown alone.
    @Test
    fun aSwitchOfTheModeThatFailsIsOneThatWasNotKept() {
        val endpoint = endpoint()
        rig.failMaintenance = java.io.IOException("core: the words of the core")
        assertEquals(Link.NOT_KEPT, assertThrows(IllegalStateException::class.java) { endpoint.setMaintenance(true) }.message)
        assertEquals(listOf("link: the maintenance mode could not be switched: IOException"), warned)
        assertEquals(false, JSONObject(endpoint.status()).getBoolean(Link.MAINTENANCE))
    }

    // A choice the phone cannot keep is an IllegalStateException, one of those a binder carries to the app.
    @Test
    fun aChoiceThatCannotBeKeptIsCarriedToTheApp() {
        val endpoint = endpoint()
        rig.settingsFile.delete()
        rig.settingsFile.mkdirs()
        rig.settingsFile.resolve("kept").writeText("a directory where the file goes")
        assertEquals(Link.NOT_KEPT, assertThrows(IllegalStateException::class.java) { endpoint.setMode(Link.MODE_FOREGROUND) }.message)
        assertEquals(CoreMode.OFF, rig.controller.settings().mode)
    }
}
