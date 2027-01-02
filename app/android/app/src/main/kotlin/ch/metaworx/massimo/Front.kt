// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * Front says when the app is in front again (docs/app.md, "The owner's login, stored as the owner is made"; AP MobileApp
 * v2.7, Block 27): its activity resumed, and no screen on its way over it that the app itself opened ([covering]: Massimo
 * Server's setup, whose dialogs and lists follow one another). The connect page waits on it (`front()`) with what asks for
 * the fingerprint, whose prompt a covered app is not shown. A wait ends after [BOUND_MS] at the latest. [later] runs its
 * second argument after so many milliseconds; main thread only.
 */
class Front(private val later: (Long, () -> Unit) -> Unit) {
    private var resumed = false
    private var coming = false
    private val waiting = mutableListOf<(Boolean) -> Unit>()

    /** resumed is the activity at the front (top resumed) or not. */
    fun resumed(on: Boolean) {
        resumed = on
        if (!on) {
            coming = false
            return
        }
        if (coming) return
        val due = waiting.toList()
        waiting.clear()
        due.forEach { it(true) }
    }

    /** covering is told as the app opens a screen over itself, which has not taken the front yet. */
    fun covering() {
        if (resumed) coming = true
    }

    /** whenFront calls [done] once: true as the app is in front, at once where it is, false where it is not in [BOUND_MS]. */
    fun whenFront(done: (Boolean) -> Unit) {
        if (resumed && !coming) {
            done(true)
            return
        }
        // a wrapper of its own for each wait, so that the bound ends this one alone
        val wait: (Boolean) -> Unit = { done(it) }
        waiting.add(wait)
        later(BOUND_MS) { if (waiting.remove(wait)) wait(false) }
    }

    companion object {
        /** BOUND_MS is how long a wait lasts at most: the time to answer the setup's questions and come back. */
        const val BOUND_MS = 180_000L
    }
}
