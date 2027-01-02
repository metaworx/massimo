// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.pm.PackageManager
import android.os.DeadObjectException
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * AddonClientTest holds the app's side of the link (AP MobileApp v2.0, Block 7): when it binds the add-on and when it does
 * not, what it says to it and in what order, and what the page is told.
 */
class AddonClientTest {
    private var rigs = mutableListOf<AddonRig>()

    private fun rig(host: FakeHost = FakeHost(), timeoutMs: Long = 2000) = AddonRig(host, timeoutMs).also { rigs += it }

    @org.junit.After
    fun close() = rigs.forEach { it.close() }

    private fun AddonRig.addonState() = client.status().getString(AddonClient.ADDON)

    private fun AddonRig.refused(call: AddonClient.() -> Unit) {
        val e = assertThrows(BridgeException::class.java) { client.call() }
        assertEquals(R.string.err_no_addon, e.text)
    }

    @Test
    fun anAbsentAddonIsNotBound() {
        val r = rig(FakeHost().apply { installed = false })
        r.client.foreground(true)
        val status = r.client.status()
        assertEquals("absent", status.getString(AddonClient.ADDON))
        assertEquals(ServerLink.MODE_OFF, status.getString(ServerLink.MODE))
        r.refused { setMode(ServerLink.MODE_PERMANENT) }
        r.refused { setLan(true) }
        r.refused { setBoot(true) }
        r.refused { requireAddon() }
        assertEquals("never bound", 0, r.host.connections.size)
    }

    // A package of the add-on's name that is signed with another key is never bound and nothing is sent to it.
    @Test
    fun anotherSignatureIsNeverBoundAndToldNothing() {
        for (signatures in listOf(PackageManager.SIGNATURE_NO_MATCH, PackageManager.SIGNATURE_NEITHER_SIGNED, PackageManager.SIGNATURE_UNKNOWN_PACKAGE)) {
            val r = rig(FakeHost().apply { this.signatures = signatures })
            r.client.foreground(true)
            r.settle()
            assertEquals("untrusted", r.addonState())
            r.refused { setMode(ServerLink.MODE_PERMANENT) }
            r.refused { requireAddon() }
            r.client.refresh()
            r.settle()
            assertEquals("never bound", 0, r.host.connections.size)
            assertEquals("nothing sent", emptyList<String>(), r.addon.log)
        }
    }

    // The signature is checked again when the binder is there, what is installed by then being what answers.
    @Test
    fun theSignatureIsCheckedAgainWhenTheBinderArrives() {
        val host = FakeHost().apply { connectsAtBind = false }
        val r = rig(host)
        var status: JSONObject? = null
        val asking = thread { status = r.client.status() }
        waitFor { host.connections.size == 1 }
        host.signatures = PackageManager.SIGNATURE_NO_MATCH
        host.connections[0].connected(host.addon)
        asking.join(TimeUnit.SECONDS.toMillis(5))
        assertEquals("untrusted", status!!.getString(AddonClient.ADDON))
        assertEquals("nothing sent", emptyList<String>(), host.addon.log)
        assertEquals(1, host.unbinds)
    }

    // protocol() is the first call, and where the two differ nothing else is called.
    @Test
    fun theProtocolIsComparedBeforeAnythingElse() {
        for ((speaks, state) in listOf(ServerLink.PROTOCOL - 1 to "update_addon", ServerLink.PROTOCOL + 1 to "update_app")) {
            val r = rig()
            r.addon.speaks = speaks
            r.client.foreground(true)
            r.settle()
            assertEquals(state, r.addonState())
            r.refused { setMode(ServerLink.MODE_PERMANENT) }
            assertEquals("only protocol()", setOf("protocol"), r.addon.log.toSet())
            assertEquals("unbound each time", r.host.connections.size, r.host.unbinds)
        }
    }

    @Test
    fun aConnectionThatDoesNotComeIsUnreachable() {
        val r = rig(FakeHost().apply { connectsAtBind = false }, timeoutMs = 100)
        assertEquals("unreachable", r.addonState())
        assertEquals("unbound", 1, r.host.unbinds)
        r.refused { setMode(ServerLink.MODE_FOREGROUND) }

        val none = rig(FakeHost().apply { bindAnswers = false })
        assertEquals("unreachable", none.addonState())
        assertEquals("a bind Android refused is released too", 1, none.host.unbinds)
    }

    // No binder call and no wait for the connection is on the caller's thread: the lifecycle's calls only post.
    @Test
    fun theCallersThreadIsNotHeld() {
        val host = FakeHost().apply { connectsAtBind = false }
        val r = rig(host, timeoutMs = 5000)
        val start = System.nanoTime()
        r.client.foreground(true)
        r.client.refresh()
        r.client.packageChanged()
        assertTrue("returned at once", TimeUnit.NANOSECONDS.toMillis(System.nanoTime() - start) < 1000)
        waitFor { host.connections.isNotEmpty() }
        host.connections.last().connected(host.addon)
        r.settle()
        assertTrue("every call on the worker", host.addon.threads.isNotEmpty() && host.addon.threads.all { it == "addon" })
    }

    // The app binds as it comes to the front, says so, and keeps the binding behind; a status asked for says nothing of it again.
    @Test
    fun theAppSaysWhetherItIsInFront() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        assertEquals(listOf("protocol", "attach", "foreground true", "status"), r.addon.log.toList())
        r.addon.log.clear()
        r.client.foreground(false)
        r.settle()
        assertEquals(listOf("foreground false"), r.addon.log.toList())
        assertEquals("the binding stays", 0, r.host.unbinds)
        r.addon.log.clear()
        r.client.foreground(true)
        r.settle()
        assertEquals(listOf("foreground true"), r.addon.log.toList())
        r.addon.log.clear()
        r.client.status()
        assertEquals(listOf("status"), r.addon.log.toList())
        assertEquals("one binding", 1, r.host.connections.size)
    }

    // A binding made while the app is behind says nothing of being in front, and says it when the app comes.
    @Test
    fun aBindingBehindIsNotInFront() {
        val r = rig()
        r.client.status()
        assertFalse(r.addon.log.any { it.startsWith("foreground") })
        r.client.foreground(true)
        r.settle()
        assertEquals("foreground true", r.addon.log.last())
    }

    // The add-on's process gone and back: the app attaches again and says again that it is in front.
    @Test
    fun aConnectionLostIsMadeAgain() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        r.events.clear()
        r.host.connections[0].disconnected()
        r.settle()
        assertEquals("unreachable", r.events.last().getString(AddonClient.ADDON))
        r.addon.log.clear()
        r.host.connections[0].connected(r.addon)
        r.settle()
        assertEquals(listOf("protocol", "attach", "foreground true", "status"), r.addon.log.toList())
        assertEquals("ok", r.events.last().getString(AddonClient.ADDON))
        assertEquals("the binding stayed", 0, r.host.unbinds)
    }

    // Android may not connect a binding again (the add-on force-stopped): the next ask binds anew, and waits for nothing.
    @Test
    fun anAskAfterTheProcessWentBindsAnew() {
        val r = rig()
        r.client.status()
        r.host.connections[0].disconnected()
        r.settle()
        assertEquals("ok", r.addonState())
        assertEquals(1, r.host.unbinds)
        assertEquals(2, r.host.connections.size)
    }

    // A binding that died is unbound, and bound anew at once while the app is in front; behind, at the next ask.
    @Test
    fun aDeadBindingIsBoundAnew() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        r.host.connections[0].died()
        r.settle()
        assertEquals(1, r.host.unbinds)
        assertEquals(2, r.host.connections.size)
        assertEquals("ok", r.events.last().getString(AddonClient.ADDON))

        r.client.foreground(false)
        r.settle()
        r.host.connections[1].died()
        r.settle()
        assertEquals("not while behind", 2, r.host.connections.size)
        assertEquals("ok", r.addonState())
        assertEquals(3, r.host.connections.size)
    }

    // The page hears each change once, with the add-on appearing and going.
    @Test
    fun theStatusChangesAreToldOnce() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        assertEquals(listOf("ok"), r.events.map { it.getString(AddonClient.ADDON) })
        val listener = r.addon.listener!!
        listener.onStatus(r.addon.says)
        r.settle()
        assertEquals("the same status is told no second time", 1, r.events.size)
        r.addon.says = JSONObject(r.addon.says).put(ServerLink.RUNNING, true).toString()
        listener.onStatus(r.addon.says)
        r.settle()
        assertEquals(2, r.events.size)
        assertEquals(true, r.events.last().getBoolean(ServerLink.RUNNING))

        r.host.installed = false
        r.client.packageChanged()
        r.settle()
        assertEquals("absent", r.events.last().getString(AddonClient.ADDON))
        assertEquals(false, r.events.last().getBoolean(ServerLink.RUNNING))
        r.host.installed = true
        r.client.packageChanged()
        r.settle()
        assertEquals("ok", r.events.last().getString(AddonClient.ADDON))
    }

    // What the listener of a binding that was let go says is not heard.
    @Test
    fun aStatusOfABindingLetGoIsNotHeard() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        val old = r.addon.listener!!
        // the add-on updated: a binding anew, with a listener of its own
        r.client.packageChanged()
        r.settle()
        assertEquals(2, r.host.connections.size)
        r.events.clear()
        old.onStatus(JSONObject().put(ServerLink.RUNNING, true).toString())
        r.settle()
        assertEquals(emptyList<JSONObject>(), r.events.toList())
    }

    @Test
    fun theStatusCarriesEveryField() {
        val r = rig()
        r.addon.says = "{}"
        val status = r.client.status()
        assertEquals("ok", status.getString(AddonClient.ADDON))
        for (key in listOf(ServerLink.MODE, ServerLink.LAN, ServerLink.BOOT, ServerLink.RUNNING, ServerLink.STARTING, ServerLink.ADDRESS, ServerLink.URL, ServerLink.VERSION, ServerLink.ERROR, ServerLink.NOTIFICATIONS, ServerLink.BATTERY, ServerLink.NEEDS_SETUP, ServerLink.OWNER, ServerLink.CA)) {
            assertTrue(key, status.has(key))
        }
        assertEquals(ServerLink.MODE_OFF, status.getString(ServerLink.MODE))
    }

    // `maintenance` is there only where the add-on says it: the page offers the switch by it (an add-on from before the
    // switch, and one that does not answer, have none).
    @Test
    fun aStatusWithoutTheModeStaysWithoutIt() {
        val r = rig()
        r.addon.says = "{}"
        assertFalse(r.client.status().has(ServerLink.MAINTENANCE))
        r.host.installed = false
        assertFalse(r.client.status().has(ServerLink.MAINTENANCE))
        assertThrows(BridgeException::class.java) { r.client.setMaintenance(true) }
    }

    // A mode refused for want of an owner is `err_no_owner`, with the code the page reads; the link stands.
    @Test
    fun aModeThatNeedsAnOwnerIsRefusedAsSuch() {
        val r = rig()
        r.client.foreground(true)
        r.client.status()
        r.addon.fails = IllegalStateException(ServerLink.NO_OWNER)
        val e = assertThrows(BridgeException::class.java) { r.client.setMode(ServerLink.MODE_FOREGROUND) }
        assertEquals(R.string.err_no_owner, e.text)
        assertEquals(ServerLink.NO_OWNER, e.code)
        r.addon.fails = null
        assertEquals("ok", r.client.status().getString(AddonClient.ADDON))
        assertEquals("the link was not ended", 0, r.host.unbinds)
    }

    // What the add-on says comes back with `ok`, the changes through it.
    @Test
    fun aChangeAnswersTheAddonsStatus() {
        val r = rig()
        assertEquals(ServerLink.MODE_PERMANENT, r.client.setMode(ServerLink.MODE_PERMANENT).getString(ServerLink.MODE))
        assertEquals(true, r.client.setLan(true).getBoolean(ServerLink.LAN))
        assertEquals("ok", r.client.setBoot(true).getString(AddonClient.ADDON))
        assertEquals(listOf("protocol", "attach", "status", "setMode permanent", "setLan true", "setBoot true"), r.addon.log.toList())
    }

    // The binding let go detaches the listener first: with another app bound to the add-on its clients are not forgotten at the
    // unbind, and one left in front would keep "While the app is open" running after the app left.
    @Test
    fun theListenerIsDetachedBeforeTheBindingGoes() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        r.addon.log.clear()
        r.client.packageChanged()
        r.settle()
        assertEquals("detached while still bound", listOf("detach"), r.host.atUnbind)

        // a link that broke after the listener was attached
        val half = rig()
        half.addon.says = "{"
        half.client.foreground(true)
        half.settle()
        assertEquals(listOf("protocol", "attach", "foreground true", "status", "detach"), half.addon.log.toList())
        assertEquals(half.addon.log.toList(), half.host.atUnbind)
    }

    // The add-on's words for what it refuses are the app's to say, in its language, with their code; the binding stands.
    @Test
    fun theAddonsRefusalsAreSaidInTheAppsWords() {
        val r = rig()
        r.client.status()
        for ((word, text) in listOf(
            ServerLink.CANNOT_RUN to R.string.err_core_cannot_run,
            ServerLink.NOT_KEPT to R.string.err_core_not_kept,
            ServerLink.USERS_FAILED to R.string.err_core_users_failed,
            ServerLink.NOT_OFF to R.string.err_core_not_off,
            ServerLink.NOT_DELETED to R.string.err_core_not_deleted,
        )) {
            r.addon.fails = IllegalStateException(word)
            val e = assertThrows(word, BridgeException::class.java) { r.client.users() }
            assertEquals(word, text, e.text)
            assertEquals(word, e.code)
        }
        assertEquals(0, r.host.unbinds)
    }

    // The server on this phone is served where the add-on says it runs at its port: what the app opens it by.
    @Test
    fun theAppKnowsWhetherTheAddonServesTheServer() {
        val r = rig()
        val runs = JSONObject().put(ServerLink.RUNNING, true).put(ServerLink.URL, "https://127.0.0.1:8099/")
        assertFalse(r.client.serves())
        assertFalse(r.client.served)
        r.addon.says = runs.toString()
        assertTrue(r.client.serves())
        assertTrue("said by the add-on", r.client.served)
        // stopped, as the add-on's listener tells
        r.addon.listener!!.onStatus(JSONObject().put(ServerLink.RUNNING, false).toString())
        r.settle()
        assertFalse(r.client.served)
        // another port is not the one the app opens
        r.addon.says = runs.put(ServerLink.URL, "https://127.0.0.1:8100/").toString()
        assertFalse(r.client.serves())
        // the binding gone: nothing is served until the add-on has said so again
        r.addon.says = runs.put(ServerLink.URL, "https://127.0.0.1:8099/").toString()
        assertTrue(r.client.serves())
        r.host.connections[0].disconnected()
        r.settle()
        assertFalse(r.client.served)
        // no add-on there
        r.host.installed = false
        assertFalse(r.client.serves())
    }

    @Test
    fun aCallThatFailsEndsTheBinding() {
        val r = rig()
        r.client.foreground(true)
        r.settle()
        r.addon.fails = DeadObjectException()
        r.refused { setMode(ServerLink.MODE_PERMANENT) }
        assertEquals(1, r.host.unbinds)
        assertEquals("unreachable", r.events.last().getString(AddonClient.ADDON))
        r.addon.fails = SecurityException("refused")
        assertEquals("unreachable", r.addonState())
        r.addon.fails = null
        assertEquals("the next ask binds anew", "ok", r.addonState())
    }

    private fun waitFor(done: () -> Boolean) {
        val end = System.nanoTime() + TimeUnit.SECONDS.toNanos(5)
        while (!done()) {
            assertTrue("in time", System.nanoTime() < end)
            Thread.sleep(5)
        }
    }
}
