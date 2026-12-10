// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * ReturnAsk is the rule of when the covered page asks for the fingerprint at
 * a return (AP MobileApp, D125-A): once the activity is resumed with the
 * window's focus, whichever of the two comes last, not at the activity's
 * start, while the launcher's task may still be on top and the system
 * evicts a prompt asked then and goes on drawing it. The window can take
 * focus before the resume and nothing orders the two, so both are waited
 * for. It asks once per return: the focus that comes back from the prompt's
 * own dialog or a system sheet finds it taken. A cold start is not a
 * return: no page is covered, and the page's own login asks. Main thread
 * only.
 */
class ReturnAsk {
    private var armed = false
    private var resumed = false
    private var focused = false

    /** returned is the activity's start: a [covered] page waits for the resume and the focus. */
    fun returned(covered: Boolean) {
        armed = covered
    }

    /** resumed is the activity at the front (top resumed) or not: true to ask, once per return. */
    fun resumed(on: Boolean): Boolean {
        resumed = on
        return take()
    }

    /** focus is the window's focus changing: true to ask, once per return. */
    fun focus(hasFocus: Boolean): Boolean {
        focused = hasFocus
        return take()
    }

    /** hidden is the activity's stop: a return that never came to the front asks no more. */
    fun hidden() {
        armed = false
    }

    private fun take(): Boolean {
        if (!armed || !resumed || !focused) return false
        armed = false
        return true
    }
}
