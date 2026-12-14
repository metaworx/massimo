// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test

/** What a tap on a server in the list does, row for row of the Analysis' table (AP MobileApp, "Opening from the list"). */
class OpeningTest {
    @Test
    fun withoutAKeptLoginThePageOpens() {
        // as before: with its session, or at its card
        for (ask in Server.ASKS) {
            for (held in Held.values()) assertEquals("$ask, $held", Opening.OPEN, Opening.of(ask, false, held))
        }
    }

    @Test
    fun askedAtEachReturnWithASessionInMemoryAsks() {
        // D72-B: each time it is opened from the list, the app hidden or not
        assertEquals(Opening.ASK, Opening.of(Server.ASK_RETURN, true, Held.MEMORY))
        // a sealed one is never the case of such a server, and asks all the same
        assertEquals(Opening.ASK, Opening.of(Server.ASK_RETURN, true, Held.SEALED))
    }

    @Test
    fun askedAtEachStartOrAfterALogoutWithASessionOpensWithIt() {
        // the fingerprint was asked in this run, or is asked after a logout
        assertEquals(Opening.OPEN, Opening.of(Server.ASK_START, true, Held.MEMORY))
        assertEquals(Opening.OPEN, Opening.of(Server.ASK_LOGOUT, true, Held.SEALED))
        assertEquals(Opening.OPEN, Opening.of(Server.ASK_START, true, Held.SEALED))
        assertEquals(Opening.OPEN, Opening.of(Server.ASK_LOGOUT, true, Held.MEMORY))
    }

    @Test
    fun aKeptLoginWithoutASessionLogsInWithTheKey() {
        // D74-A, whatever the server's choice
        for (ask in Server.ASKS) assertEquals(ask, Opening.LOGIN, Opening.of(ask, true, Held.NONE))
    }

    @Test
    fun aSessionOwedATradeForTheKeysIsTradedWhateverTheAsk() {
        // D166-A: the password's session a login was kept bound with, whose trade failed, sealed or in memory
        for (ask in Server.ASKS) {
            for (held in listOf(Held.MEMORY, Held.SEALED)) assertEquals("$ask, $held", Opening.TRADE, Opening.of(ask, true, held, owed = true))
            // none held: the key logs in as for any kept login; none kept: nothing to trade for
            assertEquals(ask, Opening.LOGIN, Opening.of(ask, true, Held.NONE, owed = true))
            assertEquals(ask, Opening.OPEN, Opening.of(ask, false, Held.SEALED, owed = true))
        }
    }

    @Test
    fun theListReadsTheRuleAsAWord() {
        // AP AppPages v1.2, Block 12: the server's `opening`, which the ⋯'s "Open as" draws its icon from
        assertEquals(listOf("open", "ask", "login", "trade"), Opening.values().map { it.field })
        assertEquals("login", Opening.of(Server.ASK_START, true, Held.NONE).field)
        assertEquals("open", Opening.of(Server.ASK_START, false, Held.MEMORY).field)
    }
}
