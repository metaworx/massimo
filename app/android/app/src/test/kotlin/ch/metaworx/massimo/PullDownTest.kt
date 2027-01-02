// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** When the list's pull down refreshes (AP MobileApp, D217-B). */
class PullDownTest {
    @Test
    fun onForTheListWithNothingOpen() = assertTrue(PullDown.on(Origins.APP, listOpen = false))

    @Test
    fun offWhileSomethingIsOpenOnTheList() = assertFalse(PullDown.on(Origins.APP, listOpen = true))

    @Test
    fun offWhereTheListIsNotShown() {
        assertFalse("a server's page", PullDown.on("https://server.example", listOpen = false))
        assertFalse("no page yet", PullDown.on(null, listOpen = false))
    }
}
