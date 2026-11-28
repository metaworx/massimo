// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executor
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/**
 * DiscoveryTest checks where and in what order a search makes its calls
 * into the system (AP MobileApp, D121-A): on its worker alone, never on
 * the caller's thread, which stands for the main thread here; a stop
 * after its start, the lock let go last; the end of a search on the main
 * thread, with the error of a start that failed. The system is a fake
 * [Lan] that records each call.
 */
class DiscoveryTest {
    private val calls: MutableList<String> = Collections.synchronizedList(mutableListOf())
    private val threads: MutableSet<String> = Collections.synchronizedSet(mutableSetOf())
    private val worker = Discovery.worker(WORKER)
    private val main = Executors.newSingleThreadExecutor { r -> Thread(r, MAIN) }
    private var made = 0

    @After
    fun end() {
        worker.shutdownNow()
        main.shutdownNow()
    }

    /** Fake records each call of search number [n], once [gate] lets its lock through, and locks and browses as [lock] and [browse] do. */
    private inner class Fake(
        private val n: Int,
        private val gate: CountDownLatch?,
        private val lock: () -> Unit,
        private val browse: (NsdManager.DiscoveryListener) -> Unit,
    ) : Lan {
        private fun call(what: String) {
            threads += Thread.currentThread().name
            calls += "$n $what"
        }

        override fun lock() {
            gate?.await(WAIT_S, TimeUnit.SECONDS)
            lock.invoke()
            call("lock")
        }

        override fun unlock() = call("unlock")

        override fun browse(listener: NsdManager.DiscoveryListener) {
            call("browse")
            browse.invoke(listener)
        }

        override fun unbrowse(listener: NsdManager.DiscoveryListener) = call("unbrowse")

        override fun follow(info: NsdServiceInfo, on: Executor, report: (NsdServiceInfo) -> Unit): Any = error("no service is found here")

        override fun unfollow(handle: Any) = call("unfollow")

        override fun resolve(info: NsdServiceInfo, listener: NsdManager.ResolveListener): Unit = error("no service is found here")
    }

    private fun discovery(
        gate: CountDownLatch? = null,
        lock: () -> Unit = {},
        browse: (NsdManager.DiscoveryListener) -> Unit = {},
    ) = Discovery(worker, main) { Fake(++made, gate, lock, browse) }

    /** Ended is a search's end: whether it came, on which thread, and with what error. */
    private class Ended {
        private val latch = CountDownLatch(1)
        val thread = AtomicReference<String>()
        val error = AtomicReference<RuntimeException?>()
        val done: (RuntimeException?) -> Unit = { e ->
            thread.set(Thread.currentThread().name)
            error.set(e)
            latch.countDown()
        }

        fun await(): Boolean = latch.await(WAIT_S, TimeUnit.SECONDS)
    }

    @Test
    fun aSearchLocksThenBrowsesAndItsStopLetsTheLockGoLast() {
        val d = discovery()
        val ended = Ended()
        d.search(60_000, {}, ended.done)
        d.stop()
        assertTrue("the search's end", ended.await())
        assertEquals(listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
        assertEquals("the threads the system was called on", setOf(WORKER), threads)
        assertEquals("the thread the end came on", MAIN, ended.thread.get())
        assertNull("the error of a search that ended well", ended.error.get())
    }

    // The activity's pause while the system holds the search's start up:
    // the caller goes on at once, and the stop it asked for comes once the
    // start is through, the lock let go.
    @Test
    fun theCallerNeverWaitsForTheSystemAndItsStopComesAfterTheStart() {
        val gate = CountDownLatch(1)
        val d = discovery(gate)
        val ended = Ended()
        d.search(60_000, {}, ended.done)
        d.stop()
        calls += "the caller went on"
        gate.countDown()
        assertTrue("the search's end", ended.await())
        assertEquals(listOf("the caller went on", "1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
    }

    @Test
    fun aNewSearchEndsTheOneBeforeItFirst() {
        val d = discovery()
        val first = Ended()
        val second = Ended()
        d.search(60_000, {}, first.done)
        d.search(60_000, {}, second.done)
        d.stop()
        assertTrue("the second search's end", second.await())
        assertTrue("the first search's end", first.await())
        assertEquals(
            listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock", "2 lock", "2 browse", "2 unbrowse", "2 unlock"),
            calls,
        )
    }

    @Test
    fun aSearchEndsAtItsTime() {
        val d = discovery()
        val ended = Ended()
        d.search(100, {}, ended.done)
        assertTrue("the search's end at its time", ended.await())
        assertEquals(listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
    }

    @Test
    fun aSearchTheSystemRefusesLetsTheLockGo() {
        val d = discovery(browse = { throw IllegalArgumentException("refused") })
        val ended = Ended()
        d.search(60_000, {}, ended.done)
        assertTrue("the search's end", ended.await())
        assertEquals(listOf("1 lock", "1 browse", "1 unlock"), calls)
    }

    // A lock the system refuses ends the search with the error, which the
    // page's discover fails with, as when the main thread took the lock;
    // what the search took is let go, though the lock was not.
    @Test
    fun aLockThatCannotBeTakenEndsTheSearchWithItsError() {
        val refused = SecurityException("no multicast")
        val d = discovery(lock = { throw refused })
        val ended = Ended()
        d.search(60_000, {}, ended.done)
        assertTrue("the search's end", ended.await())
        assertSame("the search's error", refused, ended.error.get())
        assertEquals(MAIN, ended.thread.get())
        assertEquals(listOf("1 unlock"), calls)
    }

    // The system's services not to be had as a search is made end it with
    // the error, nothing taken; the worker serves the next search.
    @Test
    fun aLanThatCannotBeMadeEndsTheSearchWithItsError() {
        val missing = IllegalStateException("no NsdManager")
        var first = true
        val d = Discovery(worker, main) {
            if (first) {
                first = false
                throw missing
            }
            Fake(++made, null, {}, {})
        }
        val failed = Ended()
        d.search(60_000, {}, failed.done)
        assertTrue("the failed search's end", failed.await())
        assertSame("the failed search's error", missing, failed.error.get())
        assertEquals(MAIN, failed.thread.get())
        val next = Ended()
        d.search(60_000, {}, next.done)
        d.stop()
        assertTrue("the next search's end", next.await())
        assertNull("the next search's error", next.error.get())
        assertEquals(listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
    }

    // NsdManager says a start failed on a thread of its own, the listener
    // no longer registered: nothing is stopped, and the lock goes.
    @Test
    fun aStartThatFailsLaterLetsTheLockGo() {
        val d = discovery(browse = { l -> Thread { l.onStartDiscoveryFailed(Discovery.TYPE, 0) }.start() })
        val ended = Ended()
        d.search(60_000, {}, ended.done)
        assertTrue("the search's end", ended.await())
        assertEquals(listOf("1 lock", "1 browse", "1 unlock"), calls)
    }

    // The activity's end: its stop, then the worker shut down, which ends
    // once the search has let everything go; nothing asked later runs.
    @Test
    fun theWorkerShutDownAfterTheStopEndsWithTheLockLetGo() {
        val d = discovery()
        d.search(60_000, {}) {}
        d.stop()
        worker.shutdown()
        assertTrue("the worker's end", worker.awaitTermination(WAIT_S, TimeUnit.SECONDS))
        assertEquals(listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
        d.search(60_000, {}) {}
        d.stop()
        assertEquals(listOf("1 lock", "1 browse", "1 unbrowse", "1 unlock"), calls)
    }

    private companion object {
        const val WORKER = "test-discovery"
        const val MAIN = "test-main"
        const val WAIT_S = 10L
    }
}
