// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import ch.metaworx.massimo.ServerBack.Outcome
import ch.metaworx.massimo.ServerBack.Press
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** The Back on a server's page (AP AppPages v1.4, Block 15; F1 to F3, D29-A). */
class ServerBackTest {
    private val b = ServerBack()

    private fun ask(now: Long): Int = (b.press(now) as Press.Ask).seq

    private fun back(now: Long, closed: Boolean, leaves: Boolean): Outcome = b.answered(ask(now), closed, leaves, now)

    @Test
    fun aPageThatClosesSomethingEndsTheBack() {
        assertEquals(Outcome.Closed, back(0, closed = true, leaves = true))
        assertFalse(b.armed)
    }

    @Test
    fun nothingOpenInsideTheServerGoesBack() {
        assertEquals(Outcome.Back, back(0, closed = false, leaves = false))
        assertFalse(b.armed)
    }

    @Test
    fun aLeavingBackShowsTheToastAndArms() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        assertTrue(b.armed)
    }

    @Test
    fun theSecondBackWithinTheTimeLeaves() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        assertEquals(Outcome.Leave, back(ServerBack.BACK_AGAIN_MS, closed = false, leaves = true))
        assertFalse(b.armed)
    }

    @Test
    fun theSecondBackAfterTheTimeArmsAgain() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        assertEquals(Outcome.Toast, back(ServerBack.BACK_AGAIN_MS + 1, closed = false, leaves = true))
        assertEquals(Outcome.Leave, back(ServerBack.BACK_AGAIN_MS + 1 + 500, closed = false, leaves = true))
    }

    @Test
    fun theSecondBackIsTimedAtItsPressNotAtItsAnswer() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        val second = ask(1900)
        // the answer comes after the time has run out, the press was within it
        assertEquals(Outcome.Leave, b.answered(second, false, leaves = true, now = 2300))
    }

    @Test
    fun aHistoryChangeDisarms() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        b.history()
        assertFalse(b.armed)
        assertEquals(Outcome.Toast, back(500, closed = false, leaves = true))
    }

    @Test
    fun aBackThatClosedSomethingDisarms() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        assertEquals(Outcome.Closed, back(500, closed = true, leaves = true))
        assertFalse(b.armed)
        assertEquals(Outcome.Toast, back(1000, closed = false, leaves = true))
    }

    @Test
    fun aBackInsideTheServerDisarms() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        assertEquals(Outcome.Back, back(500, closed = false, leaves = false))
        assertFalse(b.armed)
    }

    @Test
    fun aBackWhileAnAskIsOutIsDropped() {
        val first = ask(0)
        assertEquals(Press.Dropped, b.press(100))
        assertEquals(Outcome.Toast, b.answered(first, false, leaves = true, now = 50))
    }

    @Test
    fun aLateAnswerIsDropped() {
        val first = ask(0)
        // the timeout answers first, the page's answer arrives after it
        assertEquals(Outcome.Toast, b.answered(first, false, leaves = true, now = 50))
        assertEquals(Outcome.Dropped, b.answered(first, true, leaves = true, now = 60))
        assertTrue("the late true disarmed", b.armed)
    }

    @Test
    fun anAnswerOfAPageThatChangedIsDropped() {
        val first = ask(0)
        b.page()
        assertEquals(Outcome.Dropped, b.answered(first, true, leaves = false, now = 10))
        // and the next Back asks again
        assertTrue(b.press(10) is Press.Ask)
    }

    @Test
    fun aNewPageDisarms() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        b.page()
        assertFalse(b.armed)
    }

    @Test
    fun theThirdTrueInARowSkipsTheAsk() {
        assertEquals(Outcome.Closed, back(0, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(1500, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(3000, closed = true, leaves = true))
        assertEquals(Press.Skip, b.press(4000))
        assertEquals(Outcome.Toast, b.skipped(leaves = true, now = 4000))
    }

    @Test
    fun aPageThatAlwaysAnswersTrueCannotTrapTheLeavingBack() {
        repeat(3) { n -> assertEquals(Outcome.Closed, back(n * 500L, closed = true, leaves = true)) }
        assertEquals(Press.Skip, b.press(1500))
        assertEquals(Outcome.Toast, b.skipped(leaves = true, now = 1500))
        assertEquals(Press.Skip, b.press(2500))
        assertEquals(Outcome.Leave, b.skipped(leaves = true, now = 2500))
    }

    @Test
    fun theSkippingRunEndsAfterAPause() {
        repeat(3) { n -> assertEquals(Outcome.Closed, back(n * 500L, closed = true, leaves = true)) }
        assertEquals(Press.Skip, b.press(1500))
        assertEquals(Outcome.Toast, b.skipped(leaves = true, now = 1500))
        assertTrue(b.press(1500 + ServerBack.BACK_AGAIN_MS + 1) is Press.Ask)
    }

    @Test
    fun aSkipKeepsTheRunUntilAFalseAnswer() {
        repeat(3) { n -> assertEquals(Outcome.Closed, back(n * 500L, closed = true, leaves = true)) }
        assertEquals(Press.Skip, b.press(1500))
        assertEquals(Outcome.Back, b.skipped(leaves = false, now = 1500))
        assertEquals(Press.Skip, b.press(2000))
        assertEquals(Outcome.Back, b.skipped(leaves = false, now = 2000))
        // a pause: the ask goes out again, and its false answer ends the run
        assertEquals(Outcome.Back, back(2000 + ServerBack.BACK_AGAIN_MS + 1, closed = false, leaves = false))
        assertTrue(b.press(5000) is Press.Ask)
    }

    @Test
    fun aLeavingBackArmsFromTheAnswersTime() {
        val first = ask(0)
        assertEquals(Outcome.Toast, b.answered(first, false, leaves = true, now = 300))
        // 2200 is 1900 after the arming, though 2200 after the first press
        val second = ask(2200)
        assertEquals(Outcome.Leave, b.answered(second, false, leaves = true, now = 2300))
    }

    @Test
    fun twoTruesDoNotSkip() {
        assertEquals(Outcome.Closed, back(0, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(500, closed = true, leaves = true))
        assertTrue(b.press(1000) is Press.Ask)
    }

    @Test
    fun truesFarApartDoNotCount() {
        assertEquals(Outcome.Closed, back(0, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(1000, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(1000 + ServerBack.BACK_AGAIN_MS + 1, closed = true, leaves = true))
        assertTrue(b.press(1000 + ServerBack.BACK_AGAIN_MS + 2) is Press.Ask)
    }

    @Test
    fun aFalseAnswerEndsTheRun() {
        assertEquals(Outcome.Closed, back(0, closed = true, leaves = true))
        assertEquals(Outcome.Closed, back(100, closed = true, leaves = true))
        assertEquals(Outcome.Toast, back(200, closed = false, leaves = true))
        assertEquals(Outcome.Closed, back(300, closed = true, leaves = true))
        assertTrue(b.press(400) is Press.Ask)
    }

    @Test
    fun theSkipEndsWhenTheTimeHasPassedSinceTheLastTrue() {
        repeat(3) { n -> assertEquals(Outcome.Closed, back(n * 100L, closed = true, leaves = true)) }
        assertTrue(b.press(200 + ServerBack.BACK_AGAIN_MS + 1) is Press.Ask)
    }

    @Test
    fun theSkippedSecondBackLeaves() {
        assertEquals(Outcome.Toast, back(0, closed = false, leaves = true))
        repeat(3) { n -> assertEquals(Outcome.Closed, back(100L + n, closed = true, leaves = true)) }
        // the trues disarmed; the skipped Back arms, the next one leaves
        assertEquals(Press.Skip, b.press(500))
        assertEquals(Outcome.Toast, b.skipped(leaves = true, now = 500))
        assertEquals(Press.Skip, b.press(900))
        assertEquals(Outcome.Leave, b.skipped(leaves = true, now = 900))
    }

    @Test
    fun leavesWhereNothingOrTheListIsBefore() {
        val server = "https://host-a.example:8443"
        assertTrue(ServerBack.leaves(null, server))
        assertTrue(ServerBack.leaves(Origins.CONNECT_URL, server))
        assertFalse(ServerBack.leaves("$server/ui/#log", server))
        assertTrue(ServerBack.leaves("$server/ui/#log", null))
    }
}
