// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.view.KeyEvent
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * Back on a server's page (AP AppPages v1.4, Block 15; F1 to F3, D29-A): the
 * page is asked to close its top layer first; with nothing open, a Back that
 * would leave the server arms [ServerBack] and shows Android's toast, and a
 * second within two seconds leaves for the list. The visible toast is the
 * phone check's: these cases read [ServerBack]'s state.
 */
@RunWith(AndroidJUnit4::class)
class ServerBackTest : EmulatorTest() {
    @Test
    fun backClosesTheMenuAndThePageStaysShown() {
        val t = Rig.a
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        menu(open = true)
        Rig.device.pressBack()
        menu(open = false)
        assertTrue("the server's page is gone", page.url().startsWith(t.origin))
        assertFalse("a Back that closed something armed the next", armed())
    }

    @Test
    fun backWithNothingOpenArmsAndASecondBackShowsTheList() {
        val t = Rig.a
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        assertTrue("the server's page is gone", page.url().startsWith(t.origin))
        Rig.device.pressBack()
        Wait.until("a leaving Back armed") { armed() }
        // at once: the second Back is within two seconds of the first, the toast's time
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        list()
    }

    @Test
    fun aServerOpenedAtTheStartClosesItsMenuOnBackAndTheAppStaysInFront() {
        val t = Rig.a
        add(t, A)
        relaunch() // the first server added opens at start, with no list behind it
        card(t)
        signIn(t, A, keep = false)
        assertFalse("the list is behind the page", page.canGoBack())
        menu(open = true)
        Rig.device.pressBack()
        menu(open = false)
        assertTrue("the app left the server's page", page.url().startsWith(t.origin))
        assertFalse(armed())
    }

    @Test
    fun aPageOfTheMenuGoesBackToThePageBeforeWithNoToast() {
        val t = Rig.a
        val id = add(t, A)
        tap(id)
        signIn(t, A, keep = false)
        menu(open = true)
        page.touch("#menu-log")
        page.waitFor("location.hash === '#log'", "the log shown")
        Rig.device.pressBack()
        page.waitFor("location.hash !== '#log'", "the page before the log")
        assertTrue("the server's page is gone", page.url().startsWith(t.origin))
        assertFalse("a Back inside the server armed the leaving Back", armed())
    }

    private fun menu(open: Boolean) {
        if (open) page.touch("#nav-menu > summary")
        page.waitFor("document.getElementById('nav-menu').open === $open", "☰ ${if (open) "open" else "closed"}")
    }

    private fun armed(): Boolean {
        var a = false
        sc.onActivity { a = it.serverBack.armed }
        return a
    }
}
