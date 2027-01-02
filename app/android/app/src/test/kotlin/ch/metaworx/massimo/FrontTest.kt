// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test

class FrontTest {
    private val bounds = mutableListOf<() -> Unit>()
    private val front = Front { ms, run ->
        assertEquals(Front.BOUND_MS, ms)
        bounds.add(run)
    }
    private val said = mutableListOf<Boolean>()

    private fun ask() = front.whenFront { said.add(it) }

    @Test
    fun inFrontAtOnce() {
        front.resumed(true)
        ask()
        assertEquals(listOf(true), said)
    }

    // A screen the app opened over itself has not paused it yet: the app is not in front until it was left and came back.
    @Test
    fun aScreenOnItsWayOverTheAppIsWaitedFor() {
        front.resumed(true)
        front.covering()
        ask()
        front.resumed(true)
        assertEquals("the screen has not come yet", emptyList<Boolean>(), said)
        front.resumed(false)
        assertEquals(emptyList<Boolean>(), said)
        front.resumed(true)
        assertEquals(listOf(true), said)
        bounds.single()()
        assertEquals("answered once", listOf(true), said)
    }

    @Test
    fun aWaitEndsAtItsBound() {
        ask()
        bounds.single()()
        front.resumed(true)
        assertEquals(listOf(false), said)
    }
}
