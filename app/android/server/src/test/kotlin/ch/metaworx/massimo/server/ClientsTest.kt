// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

/**
 * ClientsTest holds "the app is in front" (AP MobileApp v2.0, Block 7): what each client says of itself, dropped when its
 * binder dies, and the controller's rule of "While the app is open" that follows it.
 */
class ClientsTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val said = mutableListOf<Boolean>()
    private val clients = Clients { said += it }

    private fun front() = said.last()

    @Test
    fun someClientInFrontIsTheAppInFront() {
        val a = FakeListener()
        val b = FakeListener()
        // a is attached, so that it stays a client when it is no longer in front
        clients.attach(a)
        clients.foreground(a, true)
        assertEquals(true, front())
        clients.foreground(b, true)
        clients.foreground(a, false)
        assertEquals("b is still in front", true, front())
        clients.foreground(b, false)
        assertEquals(false, front())
        assertEquals("a client that says nothing more and is told nothing is watched no more", 0, b.binder.linked)
        assertEquals("the attached one is", 1, a.binder.linked)
    }

    @Test
    fun aClientThatDiesIsInFrontNoMore() {
        val a = FakeListener()
        val b = FakeListener()
        clients.attach(a)
        clients.foreground(a, true)
        clients.foreground(b, true)
        a.binder.die()
        assertEquals("b is still there", true, front())
        b.binder.die()
        assertEquals(false, front())
        // and it is told nothing more
        clients.tell("{}")
        assertEquals(emptyList<String>(), a.told)
    }

    @Test
    fun aDetachedClientIsForgottenWithItsBeingInFront() {
        val a = FakeListener()
        clients.attach(a)
        clients.foreground(a, true)
        clients.detach(a)
        assertEquals(false, front())
        assertEquals("its death is not watched", 0, a.binder.linked)
        clients.tell("{}")
        assertEquals(emptyList<String>(), a.told)
    }

    // An attached listener is told the status, one that says only it is in front is not; a client's death is watched once.
    @Test
    fun theAttachedAreTold() {
        val a = FakeListener()
        val b = FakeListener()
        clients.attach(a)
        clients.attach(a)
        clients.foreground(a, true)
        clients.foreground(b, true)
        clients.tell("""{"mode":"off"}""")
        assertEquals(listOf("""{"mode":"off"}"""), a.told)
        assertEquals(emptyList<String>(), b.told)
        assertEquals(1, a.binder.linked)
        clients.foreground(a, false)
        clients.tell("{}")
        assertEquals("attached, and told still", 2, a.told.size)
    }

    @Test
    fun clearForgetsEveryClient() {
        val a = FakeListener()
        clients.foreground(a, true)
        clients.clear()
        assertEquals(false, front())
        assertEquals(0, a.binder.linked)
    }

    // The rule of "While the app is open" over the link: a client in front starts the server, its death stops it, as does the
    // end of its being in front; a client of Always changes nothing.
    @Test
    fun theServerFollowsTheClientsInFront() {
        val rig = CoreRig(tmp.root, CoreSettings(CoreMode.FOREGROUND))
        val core = rig.controller
        val clients = Clients { core.appForeground(it) }
        val a = FakeListener()
        clients.attach(a)
        assertEquals("nothing runs before a client is in front", false, core.status().running)
        clients.foreground(a, true)
        assertEquals(true, core.status().running)
        a.binder.die()
        assertEquals("the app killed: the server ends", false, core.status().running)

        val b = FakeListener()
        clients.foreground(b, true)
        assertEquals(true, core.status().running)
        clients.foreground(b, false)
        assertEquals(false, core.status().running)

        core.setMode(CoreMode.PERMANENT)
        assertEquals(true, core.status().running)
        clients.foreground(b, true)
        clients.clear()
        assertEquals("Always runs with nobody in front", true, core.status().running)
    }
}
