// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * ServerBack is the decision of the system's Back on a server's page (AP
 * AppPages v1.4, Block 15; F1 to F3, D29-A), the clock passed in, so that it
 * runs on the JVM. The app asks the page to close its top layer (the ☰, a
 * dialog) and goes on only where nothing was closed: Back inside the server
 * where its history has a page of it before the current one, and where the
 * Back would leave the server, the first asks for a second ([Outcome.Toast])
 * and the second, within [BACK_AGAIN_MS] of its press, leaves
 * ([Outcome.Leave]).
 *
 * The ask is asynchronous: [press] returns the number of the ask, [answered]
 * takes the page's answer (or [BACK_ASK_MS] passing with none, as a
 * `false`) and drops one that is late or of a page that has changed since.
 * A page that answers true every time must not trap the user: after three
 * true answers in a row, each within [BACK_AGAIN_MS] of the one before, the
 * next Back skips the ask, and so does each Back that follows within
 * [BACK_AGAIN_MS] of the one before; a false answer or a pause ends the run.
 * Main thread only.
 */
class ServerBack {
    /** What a Back came to. */
    enum class Outcome {
        /** Nothing: an ask was out, the answer was late, or the page changed. */
        Dropped,

        /** The page closed something; the Back is ended. */
        Closed,

        /** Back inside the server: the WebView goes back in its history. */
        Back,

        /** The Back would leave the server: the toast, and the second Back leaves. */
        Toast,

        /** The second Back within the time: leave, back in the history or to the list. */
        Leave,
    }

    /** What [press] asks of the caller. */
    sealed interface Press {
        /** Ask the page, with this number, and answer it with [answered] (or a `false` after [BACK_ASK_MS]). */
        data class Ask(val seq: Int) : Press

        /** An ask is out: this Back is dropped. */
        data object Dropped : Press

        /** The page answered true too often: no ask, take [skipped]. */
        data object Skip : Press
    }

    private var seq = 0
    private var out = false
    private var pressedAt = 0L
    private var armedAt: Long? = null
    private var trues = 0
    private var lastTrue = 0L

    /** armed says whether a leaving Back is waiting for its second. */
    val armed: Boolean get() = armedAt != null

    /** press is a Back at [now]: whether to ask the page, to take the step at once, or nothing. */
    fun press(now: Long): Press {
        if (out) return Press.Dropped
        pressedAt = now
        if (trues >= TRAP && now - lastTrue <= BACK_AGAIN_MS) {
            lastTrue = now // the run goes on while the Backs keep coming: a page that always answers true cannot trap Back
            return Press.Skip
        }
        out = true
        seq++
        return Press.Ask(seq)
    }

    /** skipped is the step of a [Press.Skip] at [now], [leaves] saying whether the Back leaves the server. */
    fun skipped(leaves: Boolean, now: Long): Outcome = step(leaves, now)

    /**
     * answered is the page's answer to ask [ask], [closed] true where it closed something, or none within
     * [BACK_ASK_MS] (false), at [now]; [leaves] says whether a Back would leave the server (the step the answer goes on to).
     * A leaving Back arms from the answer's time, the second Back is timed at its own press.
     */
    fun answered(ask: Int, closed: Boolean, leaves: Boolean, now: Long): Outcome {
        if (!out || ask != seq) return Outcome.Dropped
        out = false
        seq++ // the other of the answer and the timeout is late
        if (!closed) {
            trues = 0
            return step(leaves, now)
        }
        armedAt = null
        trues = if (trues > 0 && pressedAt - lastTrue <= BACK_AGAIN_MS) trues + 1 else 1
        lastTrue = pressedAt
        return Outcome.Closed
    }

    /** history is any change of the WebView's history: a leaving Back waits no more. */
    fun history() {
        armedAt = null
    }

    /** page is a new page starting: an ask out is dropped, nothing waits, and the count of true answers starts again. */
    fun page() {
        out = false
        seq++
        armedAt = null
        trues = 0
    }

    private fun step(leaves: Boolean, now: Long): Outcome {
        if (!leaves) {
            armedAt = null
            return Outcome.Back
        }
        val at = armedAt
        if (at != null && pressedAt - at <= BACK_AGAIN_MS) {
            armedAt = null
            return Outcome.Leave
        }
        armedAt = now
        return Outcome.Toast
    }

    companion object {
        /** BACK_AGAIN_MS is how long a leaving Back waits for its second: a short toast's length. */
        const val BACK_AGAIN_MS = 2000L

        /**
         * BACK_ASK_MS is how long the app waits for the page's answer before it goes on: 1 s (AP AppPages v1.4,
         * Block 15, D33), as a page that closed its ☰ answered in 114 to 550 ms on the emulator.
         */
        const val BACK_ASK_MS = 1000L

        /** TRAP is the number of true answers in a row after which the next Back skips the ask. */
        const val TRAP = 3

        /**
         * ASK is the script the app runs in the server's page: the page's own `closeTop` where it has one (the
         * parts of the web page), a boolean, and false for a page of any older version.
         */
        const val ASK = "window.MassimoParts && typeof MassimoParts.closeTop === \"function\" ? MassimoParts.closeTop() : false"

        /**
         * leaves says whether a Back leaves the server [opened]: no page before the current one ([before] null), or one of
         * another origin, the list.
         */
        fun leaves(before: String?, opened: String?): Boolean = before == null || Origins.of(before) != opened
    }
}
