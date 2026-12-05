// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** When a covered page asks for the fingerprint at a return (AP MobileApp, D125-A). */
class ReturnAskTest {
    @Test
    fun focusBeforeTheResumeAsksAtTheResume() {
        val r = ReturnAsk()
        r.returned(covered = true)
        assertFalse("asked at the start", r.resumed(false))
        assertFalse("asked at the focus, not yet resumed", r.focus(true))
        assertTrue(r.resumed(true))
        assertFalse(r.focus(true))
    }

    @Test
    fun theResumeBeforeTheFocusAsksAtTheFocus() {
        val r = ReturnAsk()
        r.returned(covered = true)
        assertFalse(r.resumed(true))
        assertTrue(r.focus(true))
        assertFalse(r.resumed(true))
    }

    @Test
    fun focusWhilePausedAsksNothing() {
        val r = ReturnAsk()
        r.returned(covered = true)
        r.resumed(true)
        r.resumed(false)
        assertFalse(r.focus(true))
        assertTrue(r.resumed(true))
    }

    @Test
    fun focusBackFromThePromptOrASheetAsksNoMore() {
        val r = ReturnAsk()
        r.returned(covered = true)
        r.resumed(true)
        assertTrue(r.focus(true))
        assertFalse(r.focus(false)) // the prompt's dialog takes the focus
        assertFalse(r.focus(true)) // and gives it back
        assertFalse(r.resumed(false))
        assertFalse(r.resumed(true))
        assertFalse(r.focus(false)) // a system sheet
        assertFalse(r.focus(true))
    }

    @Test
    fun aPageNotCoveredAsksNever() {
        val r = ReturnAsk()
        r.returned(covered = false)
        assertFalse(r.resumed(true))
        assertFalse(r.focus(true))
    }

    @Test
    fun aReturnHiddenAgainBeforeItCameToTheFrontAsksNoMore() {
        val r = ReturnAsk()
        r.returned(covered = true)
        r.focus(true)
        r.hidden()
        assertFalse(r.resumed(true))
    }

    @Test
    fun everyReturnAsksOnce() {
        val r = ReturnAsk()
        repeat(3) {
            r.returned(covered = true)
            assertFalse(r.focus(true))
            assertTrue(r.resumed(true))
            assertFalse(r.focus(true))
            assertFalse(r.resumed(true))
            r.resumed(false)
            r.focus(false)
            r.hidden()
        }
    }
}
