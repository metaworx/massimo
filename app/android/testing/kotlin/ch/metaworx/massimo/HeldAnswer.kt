// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean

/**
 * HeldAnswer is an answer the JVM tests hold back until they let it go: a
 * probe's, a server's. A test orders the answers it checks with it, never
 * with a delay or an elapsed time, which a loaded host overruns
 * (docs/testing.md, "A window the test should set"): it lets one go after
 * another, or never, and [given] says whether it came, so that the test
 * checks the product decided without it. An answer never let go comes after
 * [CEILING_MS] all the same, so that a product that waits for it fails its
 * test rather than hang it.
 */
class HeldAnswer<T>(private val value: T) {
    private val gate = CountDownLatch(1)
    private val came = AtomicBoolean()

    /** given reports whether [answer] has given its answer. */
    val given: Boolean get() = came.get()

    /** letGo lets [answer] give its answer. */
    fun letGo() = gate.countDown()

    /**
     * answer gives the answer once the test lets it go, or once [CEILING_MS]
     * has passed; an interrupt, as a product that gives up on it sends, ends
     * the wait with none.
     */
    fun answer(): T {
        gate.await(CEILING_MS, TimeUnit.MILLISECONDS)
        came.set(true)
        return value
    }

    companion object {
        /** CEILING_MS is how long an answer never let go is held: far beyond any window a test sets. */
        const val CEILING_MS = 30_000L
    }
}
