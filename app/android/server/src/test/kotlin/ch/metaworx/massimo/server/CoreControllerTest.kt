// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import ch.metaworx.massimo.HeldAnswer
import ch.metaworx.massimo.link.Link
import java.io.File
import java.io.IOException
import java.util.concurrent.Executor
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/**
 * CoreControllerTest checks what the controller does to the server on the phone
 * for each choice of the user and each change of the app's being in front (AP
 * MobileApp v2.0, Block 7), over a fake core and the other fakes of [CoreRig]:
 * what runs, in which order, and what the page is told. The rule itself, row for
 * row, is [CoreRuleTest]'s.
 */
class CoreControllerTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private val pools = mutableListOf<java.util.concurrent.ExecutorService>()

    @After
    fun end() = pools.forEach { it.shutdownNow() }

    private fun rig(initial: CoreSettings = CoreSettings(), worker: Executor = Executor { it.run() }, owned: Boolean = true) =
        CoreRig(tmp.newFolder(), initial, worker, owned)

    // what the core is asked to start with, as the rig logs it
    private fun start(lan: Boolean) = "start ${CoreRule.listen(lan)} ${CoreRule.options(lan, "Test phone", "0.20.0-test")}"

    @Test
    fun offIsAClientAlone() {
        val r = rig()
        val c = r.controller
        c.appForeground(true)
        c.appForeground(false)
        c.setLan(true)
        c.setBoot(true)
        c.phoneChanged()
        // nothing was made, started or asked: the core's library is never loaded
        assertEquals(0, r.made)
        assertEquals(emptyList<String>(), r.log)
        assertEquals(false, c.status().running)
        assertEquals(CoreMode.OFF, c.status().mode)
    }

    @Test
    fun whileTheAppIsOpenTheCoreFollowsTheApp() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        // the app is not in front yet: the mode is kept, nothing runs
        c.setMode(CoreMode.FOREGROUND)
        assertEquals(emptyList<String>(), r.log)
        assertEquals(0, r.made)

        c.appForeground(true)
        assertEquals(listOf(start(false)), r.log)
        assertEquals(true, c.status().running)
        // no service in this mode
        assertFalse(r.log.any { it.startsWith("service") })

        c.appForeground(false)
        assertEquals(listOf(start(false), "stop"), r.log)
        assertEquals(false, c.status().running)

        // in front again: the same core is started again, the library not made anew
        c.appForeground(true)
        assertEquals(listOf(start(false), "stop", start(false)), r.log)
        assertEquals(1, r.made)
        assertEquals(true, c.status().running)
    }

    @Test
    fun alwaysRunsTheServiceAndTheCoreWhateverTheApp() {
        val r = rig()
        val c = r.controller
        c.setMode(CoreMode.PERMANENT)
        // the service first, which keeps the process, then the core
        assertEquals(listOf("service start", start(false)), r.log)
        c.appForeground(true)
        c.appForeground(false)
        c.appForeground(true)
        assertEquals("the app's being in front changes nothing", 2, r.log.size)
        assertEquals(true, c.status().running)
    }

    @Test
    fun changingTheModeWhileItRuns() {
        val r = rig(CoreSettings(CoreMode.PERMANENT))
        val c = r.controller
        c.serviceStarted() // Android started the service with the process: the core follows
        assertEquals(listOf(start(false)), r.log)
        c.appForeground(true)
        r.log.clear()

        // Always -> While the app is open, the app in front: the service stops, the core keeps running
        c.setMode(CoreMode.FOREGROUND)
        assertEquals(listOf("service stop"), r.log)
        assertEquals(true, c.status().running)
        r.log.clear()

        // While the app is open -> Always: the service starts, the core keeps running
        c.setMode(CoreMode.PERMANENT)
        assertEquals(listOf("service start"), r.log)
        c.serviceStarted() // Android ran its start command
        r.log.clear()

        // Always -> While the app is open, the app away: the service and the core stop
        c.appForeground(false)
        c.setMode(CoreMode.FOREGROUND)
        assertEquals(listOf("service stop", "stop"), r.log)
        assertEquals(false, c.status().running)
        r.log.clear()

        // -> Off stops everything that runs
        c.appForeground(true)
        r.log.clear()
        c.setMode(CoreMode.PERMANENT)
        c.serviceStarted()
        r.log.clear()
        c.setMode(CoreMode.OFF)
        assertEquals(listOf("service stop", "stop"), r.log)
        assertEquals(false, c.status().running)

        // Off -> Always starts the service, and the core with it
        r.log.clear()
        c.setMode(CoreMode.PERMANENT)
        assertEquals(listOf("service start", start(false)), r.log)
    }

    // Android starts the service of a mode that is not Always (a stale start after the user chose another): it is stopped.
    @Test
    fun aServiceStartedOutOfModeIsStopped() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.controller.serviceStarted()
        assertEquals(listOf("service stop"), r.log)
        assertEquals(0, r.made)
    }

    // The LAN switch restarts a running core with the listener beyond the loopback: the server has an owner, so it may
    // listen there at once.
    @Test
    fun theLanSwitchRestartsTheCore() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.log.clear()

        c.setLan(true)
        assertEquals(listOf("stop", start(true)), r.log)
        assertEquals(true, c.status().lan)
        assertEquals(true, c.status().running)
        r.log.clear()

        c.setLan(false)
        assertEquals(listOf("stop", start(false)), r.log)
        r.log.clear()

        // the boot switch changes nothing that runs
        c.setBoot(true)
        assertEquals(emptyList<String>(), r.log)
    }

    @Test
    fun aCoreStartedForTheLanListensThereAtOnce() {
        val r = rig(CoreSettings(CoreMode.PERMANENT, lan = true))
        r.controller.serviceStarted()
        assertEquals(listOf(start(true)), r.log)
        assertEquals(true, r.controller.status().running)
        assertEquals(1, r.made)
    }

    // The switch is the user's in every mode and counts where the mode runs the core.
    @Test
    fun theLanSwitchCountsWhereTheCoreRuns() {
        val r = rig(CoreSettings(CoreMode.OFF, lan = true))
        r.controller.appForeground(true)
        assertEquals(emptyList<String>(), r.log)
        r.controller.setMode(CoreMode.FOREGROUND)
        assertEquals(listOf(start(true)), r.log)
    }

    // A server without an owner runs in no mode (D205-C): a mode that runs it is refused and nothing changes, the switches
    // are kept and start nothing, and the library is not loaded.
    @Test
    fun withoutAnOwnerNoModeRunsAndNothingStarts() {
        val r = rig(owned = false)
        val c = r.controller
        c.appForeground(true)
        for (mode in listOf(CoreMode.FOREGROUND, CoreMode.PERMANENT)) {
            val e = assertThrows(NoOwnerException::class.java) { c.setMode(mode) }
            assertEquals(Link.NO_OWNER, e.message)
        }
        c.setMode(CoreMode.OFF)
        c.setLan(true)
        c.setBoot(true)
        c.phoneChanged()
        assertEquals(emptyList<String>(), r.log)
        assertEquals(0, r.made)
        assertEquals(CoreMode.OFF, c.settings().mode)
        assertEquals(false, c.status().owner)
        assertEquals(false, c.status().starting)
    }

    // A mode kept from before (the store was cleared, say, and the note with it) starts nothing either: no service, no core,
    // and no setup asked for.
    @Test
    fun aKeptModeWithoutAnOwnerStartsNothing() {
        for (mode in listOf(CoreMode.FOREGROUND, CoreMode.PERMANENT)) {
            val r = rig(CoreSettings(mode), owned = false)
            r.controller.appForeground(true)
            r.controller.serviceStarted()
            r.controller.phoneChanged()
            assertEquals("$mode: a service Android started is stopped", listOf("service stop"), r.log)
            val s = r.controller.status()
            assertEquals("$mode", false, s.running)
            assertEquals("$mode", false, s.starting)
            assertEquals("$mode", false, s.needsSetup)
        }
    }

    // The owner made: the server has one, the status says so, the mode kept runs, and the next controller knows without
    // loading the library.
    @Test
    fun theOwnerMadeLetsTheKeptModeRun() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND), owned = false)
        val c = r.controller
        c.appForeground(true)
        val told = mutableListOf<CoreStatus>()
        c.listen { told += it }
        assertEquals("{}", c.createOwner("anna", "walnut-river-lantern"))
        assertEquals(listOf("createOwner anna", start(false)), r.log)
        assertEquals(listOf("walnut-river-lantern"), r.passwords.toList())
        assertEquals(true, c.status().owner)
        assertEquals(true, c.status().running)
        assertEquals(true, told.last().owner)
        assertTrue(OwnerMark.isSet(r.dataDir))
    }

    // A refused owner is none, except where the server has one already: then the note is made good.
    @Test
    fun aRefusedOwnerIsNone() {
        for ((refused, owned) in listOf("common" to false, "bad_name" to false, "owner_exists" to true)) {
            val r = rig(owned = false)
            r.answer = """{"refused":"$refused"}"""
            assertEquals(r.answer, r.controller.createOwner("anna", "password"))
            assertEquals(refused, owned, r.controller.status().owner)
            assertEquals(refused, owned, OwnerMark.isSet(r.dataDir))
            assertEquals("$refused: nothing started", listOf("createOwner anna"), r.log)
        }
    }

    // The names of the users say that there is an owner, where the note was lost; a password set asks only the store.
    @Test
    fun theUsersAreAskedOfTheStore() {
        val r = rig(owned = false)
        val c = r.controller
        r.names = "[]"
        assertEquals("[]", c.users())
        assertEquals(false, c.status().owner)
        r.names = """["anna"]"""
        assertEquals("""["anna"]""", c.users())
        assertEquals(true, c.status().owner)
        r.answer = """{"code":"abcde"}"""
        assertEquals(r.answer, c.setPassword("anna", "copper-meadow-violin", true))
        assertEquals(listOf("users", "users", "setPassword anna true"), r.log)
    }

    // The core refuses a store without a user (its data was cleared, the note still there): the note goes, the page is told
    // so, and the owner made again lifts the error.
    @Test
    fun aCoreThatFindsNoOwnerTakesTheNoteAway() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.failStart = IOException("core: the server has no owner; the app makes one first")
        val c = r.controller
        c.appForeground(true)
        assertEquals(false, c.status().owner)
        assertEquals(r.said(R.string.core_err_no_owner), c.status().error)
        assertFalse(OwnerMark.isSet(r.dataDir))
        r.log.clear()
        c.setBoot(true)
        assertEquals("nothing more is tried", emptyList<String>(), r.log)

        r.failStart = null
        c.createOwner("anna", "walnut-river-lantern")
        assertEquals("", c.status().error)
        assertEquals(true, c.status().running)
    }

    // In Always the service that runs for the server goes with the note: no notification and Wi-Fi lock stay.
    @Test
    fun aCoreThatFindsNoOwnerStopsTheRunningServiceOfAlways() {
        val r = rig(CoreSettings(CoreMode.PERMANENT))
        val c = r.controller
        c.appForeground(true)
        c.serviceStarted()
        r.log.clear()
        r.failStart = IOException("core: the server has no owner; the app makes one first")
        c.setLan(true)
        assertEquals(listOf("service stop"), r.log.filter { it.startsWith("service") })
        assertEquals(r.said(R.string.core_err_no_owner), c.status().error)
        assertEquals(false, c.status().needsSetup)
    }

    // A service asked for but not yet running is not stopped from outside: Android ends the process of one stopped before
    // it has called startForeground. Where the core finds no owner in the same pass, or the mode changes before the start
    // command ran, that command stops the service itself.
    @Test
    fun aServiceThatDoesNotRunYetIsLeftToStopItself() {
        val r = rig(CoreSettings(CoreMode.PERMANENT))
        r.failStart = IOException("core: the server has no owner; the app makes one first")
        val c = r.controller
        c.appForeground(true)
        assertEquals(listOf("service start"), r.log.filter { it.startsWith("service") })
        assertEquals(r.said(R.string.core_err_no_owner), c.status().error)
        assertEquals(false, c.status().needsSetup)
        assertFalse("its start command does not keep it", CoreRule.startPlan(off = false, CoreMode.PERMANENT, built = true, owned = c.status().owner).keep)

        // the same where the mode goes before the command ran
        val s = rig()
        s.controller.setMode(CoreMode.PERMANENT)
        s.log.clear()
        s.controller.setMode(CoreMode.OFF)
        assertEquals(listOf("stop"), s.log)
        // a command judged before the change says that it runs after it: then it is stopped from outside
        s.log.clear()
        s.controller.serviceStarted()
        assertEquals(listOf("service stop"), s.log)
    }

    // A change made while a listener is told of the one before (here from a listener, as another thread may): every listener
    // hears the two in the order they were made.
    @Test
    fun theStatusesAreToldInTheOrderOfTheChanges() {
        val r = rig(CoreSettings(CoreMode.OFF))
        val c = r.controller
        val heard = mutableListOf<Pair<Boolean, Boolean>>()
        c.listen { if (!it.boot) c.setBoot(true) }
        c.listen { heard += it.lan to it.boot }
        c.setLan(true)
        assertEquals(listOf(true to false, true to true), heard)
    }

    // The port is taken: the status says so in the app's words, nothing is tried again by itself, the next change tries.
    @Test
    fun aTakenPortIsSaidAndNotRetriedInALoop() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        r.failStart = IOException("listen tcp 127.0.0.1:8099: bind: address already in use")
        c.appForeground(true)
        val s = c.status()
        assertEquals(false, s.running)
        assertEquals(false, s.starting)
        assertEquals(r.said(R.string.core_err_port, CoreRule.PORT), s.error)
        assertEquals("the core was asked once", listOf(start(false)), r.log)
        // a pass that came after changed nothing: no call of its own
        c.phoneChanged()
        assertEquals(listOf(start(false)), r.log)

        r.failStart = null
        c.setBoot(true) // not a change that starts anything, and no retry
        assertEquals(listOf(start(false)), r.log)
        c.setMode(CoreMode.FOREGROUND) // a mode change: the retry
        assertEquals(listOf(start(false), start(false)), r.log)
        assertEquals(true, c.status().running)
        assertEquals("", c.status().error)
    }

    // The core's own text names the command line's flags: it goes to the log, and the page gets the app's words.
    @Test
    fun theCoresOwnErrorIsLoggedAndNeverShown() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.failStart = IOException("core: -listen or MASSIMO_LISTEN: something")
        r.controller.appForeground(true)
        assertEquals(r.said(R.string.core_err_start), r.controller.status().error)
        assertFalse(r.controller.status().toJson().toString().contains("MASSIMO"))
        assertTrue(r.warnings.toString(), r.warnings.any { it.contains("MASSIMO_LISTEN") })
    }

    @Test
    fun aStopThatDidNotEndKeepsTheCoreCountedAsRunning() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.controller.appForeground(true)
        r.failStop = IOException("core: the server did not stop within 30s")
        r.controller.appForeground(false)
        assertEquals(true, r.controller.status().running)
        assertEquals(r.said(R.string.core_err_stop), r.controller.status().error)
        // and the next change asks it to stop again
        r.failStop = null
        r.log.clear()
        r.controller.setMode(CoreMode.OFF)
        assertEquals(listOf("stop"), r.log)
        assertEquals(false, r.controller.status().running)
    }

    // A core that ended by itself says so, and is not started again by itself. An event is a cue to read the core's own status, not
    // the fact: one that comes while the core still runs, whatever it says, changes nothing.
    @Test
    fun aCoreThatEndedByItselfIsSaidAndNotRestarted() {
        val r = rig(CoreSettings(CoreMode.PERMANENT))
        val c = r.controller
        c.serviceStarted()
        r.log.clear()

        assertNotNull(r.events)
        r.events!!.onStatus("""{"running":false,"address":"","url":"","version":"x","cubes":[]}""")
        r.events!!.onStatus("""{"running":false,"address":"","url":"","version":"x","cubes":[],"error":"listener: accept failed"}""")
        assertEquals("the core's own status says it runs, whatever an event says", true, c.status().running)
        assertEquals("", c.status().error)

        r.coreEnds("listener: accept failed")
        val s = c.status()
        assertEquals(false, s.running)
        assertEquals(r.said(R.string.core_err_ended), s.error)
        assertEquals(emptyList<String>(), r.log)
        assertTrue(r.warnings.toString(), r.warnings.any { it.contains("accept failed") })

        c.setBoot(false) // not a retry
        assertEquals(emptyList<String>(), r.log)
        c.setMode(CoreMode.PERMANENT) // a mode change is
        assertEquals(listOf(start(false)), r.log)
    }

    // A Stop that gave up (30 s) leaves the core counted as up, with the error; the core's goroutine then ends, and its event, which
    // carries no error, takes the count back: the status stops showing a server that is gone, and the next try starts the core
    // instead of finding it "running" for ever.
    @Test
    fun aCoreThatEndsAfterAStopThatGaveUpIsNoLongerCountedAsRunning() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.failStop = IOException("core: the server did not stop within 30s")
        c.appForeground(false)
        assertEquals(true, c.status().running)
        assertEquals(r.said(R.string.core_err_stop), c.status().error)

        r.coreEnds() // the late end of the Stop, no error of its own
        val s = c.status()
        assertEquals(false, s.running)
        assertEquals("", s.address)
        assertEquals("the stop is done: its error goes", "", s.error)

        // the app is in front again: the core is started, not taken for running (a core counted as up would be left as it is)
        r.failStop = null
        r.log.clear()
        c.appForeground(true)
        assertEquals(listOf(start(false)), r.log)
        assertEquals(true, c.status().running)
        assertEquals("", c.status().error)
    }

    // The same where the core is to run: the late end of a Stop that gave up (a restart for the LAN switch) says that it ended,
    // and the next change starts it; the LAN pass after it finds no dead port to shut against.
    @Test
    fun aLateEndWhereTheCoreIsToRunIsSaidAndTheNextChangeStartsIt() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.failStop = IOException("core: the server did not stop within 30s")
        c.setLan(true) // Stop, which gives up
        assertEquals(r.said(R.string.core_err_stop), c.status().error)
        r.coreEnds()
        assertEquals(false, c.status().running)
        assertEquals(r.said(R.string.core_err_ended), c.status().error)

        r.failStop = null
        r.log.clear()
        c.setLan(true)
        assertEquals(listOf(start(true)), r.log)
        assertEquals(true, c.status().running)
        assertEquals("", c.status().error)
    }

    // A Stop that gives up just as the core ends is read from the core's own status: the stop is done, with no error.
    @Test
    fun aStopThatGaveUpWhereTheCoreHadEndedIsAStop() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.failStop = IOException("core: the server did not stop within 30s")
        r.failStopEnds = true
        c.appForeground(false)
        assertEquals(false, c.status().running)
        assertEquals("", c.status().error)
        r.failStop = null
        r.failStopEnds = false
        r.log.clear()
        c.appForeground(true)
        assertEquals(listOf(start(false)), r.log)
    }

    // An event of a run that is over: the core ended by itself, the user changed the LAN switch before the event came, a new run
    // began, and the late event tells of the old one. It changes nothing: the new core is not marked ended, so that the mode
    // Off still stops it (a core counted as ended is never stopped, and the Cube stays held with the mode off).
    @Test
    fun aLateEventOfARunThatIsOverDoesNotEndTheRunNow() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.coreEnds("listener: accept failed", told = false) // ended by itself; its event is still on its way
        r.log.clear()
        c.setLan(true)
        assertEquals("the pass read the core's own status and started a new run", listOf(start(true)), r.log)
        assertEquals(true, c.status().running)

        // the late event of the run that ended, as the core queued it
        r.events!!.onStatus("""{"running":false,"address":"","url":"","version":"x","cubes":[],"error":"listener: accept failed"}""")
        val s = c.status()
        assertEquals("the run now is not ended", true, s.running)
        assertEquals("", s.error)
        r.log.clear()
        c.setMode(CoreMode.OFF)
        assertEquals("the mode Off stops the run now", listOf("stop"), r.log)
        assertEquals(false, c.status().running)
    }

    // Turning the server off forgets what went wrong: the page's error is not left over a client that has none.
    @Test
    fun turningTheServerOffForgetsItsError() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.failStart = IOException("listen tcp 127.0.0.1:8099: bind: address already in use")
        r.controller.appForeground(true)
        assertEquals(r.said(R.string.core_err_port, CoreRule.PORT), r.controller.status().error)
        r.controller.setMode(CoreMode.OFF)
        assertEquals("", r.controller.status().error)
    }

    // Always where Android would not start the service (a start from the background, say): the core is not started in a process
    // that nothing keeps, the status says so in the app's words, and the next try (the app coming to the front) starts both.
    @Test
    fun aPhoneThatRefusesTheServiceIsToldAndTheCoreIsNotStarted() {
        val r = rig()
        r.serviceStarts = false
        val c = r.controller
        c.setMode(CoreMode.PERMANENT)
        assertEquals(listOf("service start"), r.log)
        val s = c.status()
        assertEquals(r.said(R.string.core_err_service), s.error)
        assertEquals(false, s.running)
        assertEquals(false, s.starting)
        assertEquals("the core was never made", 0, r.made)

        // the phone takes the service now: both start, and the error is gone
        r.serviceStarts = true
        c.appForeground(true)
        assertEquals(listOf("service start", "service start", start(false)), r.log)
        assertEquals("", c.status().error)
        assertEquals(true, c.status().running)
    }

    // Always with its service not on wants the add-on's screen (`needs_setup`): until Android took it, and at no other mode.
    @Test
    fun alwaysNeedsSetupWhileItsServiceIsNotOn() {
        val r = rig()
        r.serviceStarts = false
        val c = r.controller
        assertEquals("off", false, c.status().needsSetup)
        c.setMode(CoreMode.PERMANENT)
        assertEquals("the service was refused", true, c.status().needsSetup)
        // the screen started it, which the service tells
        c.serviceStarted()
        assertEquals("the service runs", false, c.status().needsSetup)
        c.setMode(CoreMode.FOREGROUND)
        assertEquals("another mode", false, c.status().needsSetup)
        c.setMode(CoreMode.OFF)
        assertEquals("off", false, c.status().needsSetup)
    }

    // A core that runs when the service of Always is refused (While the app is open -> Always) is stopped: it may not run without it.
    @Test
    fun aRunningCoreStopsWhereTheServiceOfAlwaysIsRefused() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val c = r.controller
        c.appForeground(true)
        r.log.clear()
        r.serviceStarts = false
        c.setMode(CoreMode.PERMANENT)
        assertEquals(listOf("service start", "stop"), r.log)
        assertEquals(false, c.status().running)
        assertEquals(r.said(R.string.core_err_service), c.status().error)
        // back to the mode that needs no service: it runs again with the app in front
        r.log.clear()
        c.setMode(CoreMode.FOREGROUND)
        assertEquals(listOf(start(false)), r.log)
        assertEquals("", c.status().error)
        assertEquals(true, c.status().running)
    }

    @Test
    fun theStatusSaysWhatTheCoreIsAndWhatThePhoneGrants() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND, lan = true, boot = true))
        val c = r.controller
        r.notifications = false
        r.battery = true
        r.address = "[::]:8100"
        val before = c.status()
        assertEquals(false, before.running)
        assertEquals("", before.address)
        assertEquals("", before.url)
        c.appForeground(true)
        val s = c.status()
        assertEquals(
            """{"mode":"foreground","lan":true,"boot":true,"running":true,"starting":false,"address":"[::]:8100","url":"https://127.0.0.1:8100/","version":"massimo v0.20.0-test","error":"","notifications":false,"battery":true,"needs_setup":false,"owner":true,"maintenance":false,"deletable":true,"ca":"BGNha2V5b2Z0aGVjYQ=="}""",
            JSONSorted.of(s.toJson()),
        )
    }

    // The status names the key of the server's certificate authority once an owner is made or the server has started, none
    // before, from a note that a controller made anew reads without loading the library (AP MobileApp v2.7, Block 25).
    @Test
    fun theStatusNamesTheAuthoritysKeyOnceThereIsAnOwnerOrAStart() {
        val made = rig(owned = false)
        assertEquals("", made.controller.status().ca)
        assertEquals("", made.controller.status().toJson().getString(Link.CA))
        made.controller.createOwner("anna", "walnut-river-lantern")
        assertEquals(made.caKey, made.controller.status().ca)
        assertEquals(made.caKey, made.controller.status().toJson().getString(Link.CA))
        assertEquals(made.caKey, CaMark.get(made.dataDir))

        val started = rig()
        assertEquals("", started.controller.status().ca)
        started.controller.setMode(CoreMode.FOREGROUND)
        assertEquals("nothing is started yet", "", started.controller.status().ca)
        started.controller.appForeground(true)
        assertEquals(started.caKey, started.controller.status().ca)
    }

    // A core that finds no owner (the data was cleared) takes the key away with the note of the owner.
    @Test
    fun aCoreThatFindsNoOwnerNamesNoAuthority() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.controller.appForeground(true)
        assertEquals(r.caKey, r.controller.status().ca)
        r.controller.appForeground(false)
        r.failStart = IOException("core: the server has no owner; the app makes one first")
        r.controller.appForeground(true)
        assertEquals("", r.controller.status().ca)
        assertEquals("", CaMark.get(r.dataDir))
    }

    // The mode is switched in the core while the server runs and while it does not; the status says it from the note,
    // which a controller made anew reads without loading the library, and nothing is started or stopped for it.
    @Test
    fun theMaintenanceModeIsSwitchedAndNoted() {
        val r = rig()
        val c = r.controller
        val told = mutableListOf<Boolean>()
        c.listen { told.add(it.maintenance) }
        assertEquals(false, c.status().maintenance)
        assertEquals(true, JSONObject(c.setMaintenance(true)).getBoolean(Link.MAINTENANCE_ON))
        assertEquals(true, c.status().maintenance)
        assertEquals(true, c.status().toJson().getBoolean(Link.MAINTENANCE))
        assertTrue(MaintenanceMark.isSet(r.dataDir))
        assertEquals(false, JSONObject(c.setMaintenance(false)).getBoolean(Link.MAINTENANCE_ON))
        assertEquals(false, c.status().maintenance)
        assertFalse(MaintenanceMark.isSet(r.dataDir))
        assertEquals(listOf(true, false), told)
        assertEquals("neither starts nor stops the server", listOf("setMaintenance true", "setMaintenance false"), r.log)
    }

    private fun filled(r: CoreRig): File = r.dataDir.apply { File(this, "certs").mkdirs(); File(this, "certs/ca.pem").writeText("a CA"); File(this, "store.json").writeText("{}") }

    // Deleted while the server is off: the data directory and the choices, nothing beside them.
    @Test
    fun theDataIsDeletedWhileTheServerIsOff() {
        val r = rig(CoreSettings(CoreMode.OFF, lan = true, boot = true))
        val data = filled(r)
        val beside = File(data.parentFile, "beside").apply { writeText("kept") }
        val told = mutableListOf<CoreStatus>()
        r.controller.listen { told.add(it) }
        assertEquals(true, r.controller.status().deletable)
        assertEquals(true, r.controller.status().toJson().getBoolean(Link.DELETABLE))
        val after = r.controller.deleteData()
        assertEquals(false, after.deletable)
        assertEquals(false, after.owner)
        assertFalse(data.exists())
        assertEquals(setOf("beside", r.settingsFile.name), data.parentFile!!.list()!!.toSet())
        assertEquals("kept", beside.readText())
        assertEquals(CoreSettings(), CoreSettingsStore(r.settingsFile).get())
        assertEquals(CoreSettings(), r.controller.settings())
        assertEquals(listOf(false), told.map { it.deletable })
        assertEquals("the core is asked nothing", emptyList<String>(), r.log)
    }

    // Refused in every other mode, and while a start is pending: nothing is changed.
    @Test
    fun theDataStaysWhileTheServerIsNotOff() {
        for (mode in listOf(CoreMode.FOREGROUND, CoreMode.PERMANENT)) {
            val r = rig(CoreSettings(mode))
            val data = filled(r)
            assertEquals(Link.NOT_OFF, assertThrows(NotOffException::class.java) { r.controller.deleteData() }.message)
            assertTrue("$mode", File(data, "certs/ca.pem").exists())
            assertEquals(mode, CoreSettingsStore(r.settingsFile).get().mode)
        }
    }

    // A stop the core did not make leaves it running though the mode is off: its data stays.
    @Test
    fun theDataStaysWhileTheCoreStillRuns() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val data = filled(r)
        r.controller.appForeground(true)
        r.failStop = IOException("core: the words of the core")
        r.controller.setMode(CoreMode.OFF)
        assertThrows(NotOffException::class.java) { r.controller.deleteData() }
        assertTrue(File(data, "store.json").exists())
    }

    // What a deletion left aside is removed as the controller is next made; the choices, a new server's by then, stay.
    @Test
    fun whatADeletionLeftAsideGoesAtTheNextStartAndTheChoicesStay() {
        val dir = tmp.newFolder()
        val aside = File(dir, "core.deleting-1").apply { mkdirs(); File(this, "store.json").writeText("{}") }
        val chosen = CoreSettings(CoreMode.PERMANENT, lan = true, boot = true)
        val r = CoreRig(dir, chosen)
        assertFalse(aside.exists())
        assertEquals(chosen, r.controller.settings())
        assertEquals(chosen, CoreSettingsStore(r.settingsFile).get())
        assertTrue(OwnerMark.isSet(r.dataDir))
    }

    // Data that cannot be removed fails the deletion, which stays offered, and blocks neither a later one nor a new server.
    @Test
    fun aRemovalThatFailsIsSaidAndOfferedAgain() {
        val r = rig(CoreSettings(CoreMode.OFF, lan = true))
        val data = filled(r)
        val dir = data.parentFile!!
        // a directory that does not let its files go
        assertTrue(File(data, "certs").setWritable(false))
        fun stuck() = dir.listFiles()!!.filter { it.name.startsWith("core.deleting") }
        try {
            val told = mutableListOf<CoreStatus>()
            r.controller.listen { told.add(it) }
            assertEquals(Link.NOT_DELETED, assertThrows(NotDeletedException::class.java) { r.controller.deleteData() }.message)
            assertFalse(data.exists())
            assertEquals(1, stuck().size)
            assertEquals(true, r.controller.status().deletable)
            assertEquals(false, r.controller.status().owner)
            assertEquals("the failure is told", listOf(false), told.map { it.owner })
            // data made anew meanwhile goes with the next deletion, which the leftover does not block
            filled(r)
        } finally {
            stuck().forEach { File(it, "certs").setWritable(true) }
        }
        assertEquals(false, r.controller.deleteData().deletable)
        assertFalse(data.exists())
        assertEquals(emptyList<File>(), stuck())
    }

    // A data directory that cannot be moved aside fails the deletion, and stays.
    @Test
    fun aRenameThatFailsIsSaidAndKeepsTheData() {
        val dir = tmp.newFolder()
        val locked = File(dir, "locked").apply { mkdirs() }
        val r = CoreRig(dir, data = File(locked, "core"))
        val data = filled(r)
        assertTrue(locked.setWritable(false))
        try {
            assertThrows(NotDeletedException::class.java) { r.controller.deleteData() }
            assertTrue(File(data, "certs/ca.pem").exists())
            assertEquals(true, r.controller.status().deletable)
            assertEquals(true, r.controller.status().owner)
        } finally {
            locked.setWritable(true)
        }
    }

    // Choices that cannot be saved stop the deletion before anything is removed.
    @Test
    fun choicesThatCannotBeSavedKeepTheData() {
        val r = rig(CoreSettings(CoreMode.OFF, lan = true))
        val data = filled(r)
        File(r.settingsFile.path + ".new").mkdir()
        assertThrows(IOException::class.java) { r.controller.deleteData() }
        assertTrue(File(data, "certs/ca.pem").exists())
        assertEquals(true, r.controller.settings().lan)
    }

    // A switch the core did not make changes nothing of the note.
    @Test
    fun aSwitchThatFailsNotesNothing() {
        val r = rig()
        r.failMaintenance = IOException("core: the words of the core")
        assertThrows(IOException::class.java) { r.controller.setMaintenance(true) }
        assertEquals(false, r.controller.status().maintenance)
        assertFalse(MaintenanceMark.isSet(r.dataDir))
    }

    // A switch that fails after the store changed: the mode is read anew, and the status says what the store has.
    @Test
    fun aSwitchThatFailsAfterTheStoreChangedNotesTheStoresTruth() {
        val r = rig()
        val told = mutableListOf<Boolean>()
        r.controller.listen { told.add(it.maintenance) }
        for (on in listOf(true, false)) {
            r.failAfterSwitch = IOException("core: the words of the core")
            assertThrows(IOException::class.java) { r.controller.setMaintenance(on) }
            assertEquals("$on", on, r.controller.status().maintenance)
            assertEquals("$on", on, MaintenanceMark.isSet(r.dataDir))
        }
        assertEquals(listOf(true, false), told)
    }

    // Each start reads the mode anew, so that a note that was lost or stale is set right.
    @Test
    fun aStartReadsTheModeAnew() {
        for (on in listOf(true, false)) {
            val r = rig(CoreSettings(CoreMode.FOREGROUND))
            MaintenanceMark.set(r.dataDir, !on)
            r.inMaintenance = on
            r.controller.appForeground(true)
            assertEquals("$on", true, r.controller.status().running)
            assertEquals("$on", on, r.controller.status().maintenance)
            assertEquals("$on", on, MaintenanceMark.isSet(r.dataDir))
        }
    }

    // A read that fails at a start leaves the server running and the note as it was.
    @Test
    fun aModeThatCannotBeReadKeepsTheServerRunning() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        r.failMaintenance = IOException("core: the words of the core")
        r.controller.appForeground(true)
        assertEquals(true, r.controller.status().running)
        assertEquals("", r.controller.status().error)
        assertEquals(false, r.controller.status().maintenance)
    }

    // A caller is answered with `starting` where a start is asked, before the worker has made it.
    @Test
    fun aStartThatIsAskedIsStartingUntilTheWorkerHasMadeIt() {
        val queue = ArrayDeque<Runnable>()
        val r = rig(CoreSettings(CoreMode.FOREGROUND), worker = Executor { queue.addLast(it) })
        val c = r.controller
        c.appForeground(true)
        assertEquals(emptyList<String>(), r.log)
        val asked = c.status()
        assertEquals(true, asked.starting)
        assertEquals(false, asked.running)

        queue.removeFirst().run()
        val made = c.status()
        assertEquals(false, made.starting)
        assertEquals(true, made.running)
        assertTrue(queue.isEmpty())
    }

    // Start and Stop run on the worker, one at a time and never on the caller's thread: a caller is answered while a start still runs.
    @Test
    fun startAndStopRunOneAtATimeOffTheCallersThread() {
        val pool = Executors.newSingleThreadExecutor { x -> Thread(x, "core-worker") }
        pools += pool
        val r = rig(CoreSettings(CoreMode.FOREGROUND), worker = pool)
        val held = HeldAnswer(Unit)
        val inStart = java.util.concurrent.CountDownLatch(1)
        val threads = java.util.Collections.synchronizedList(mutableListOf<String>())
        r.onStart = {
            threads += Thread.currentThread().name
            inStart.countDown()
            held.answer()
        }
        val c = r.controller
        c.appForeground(true)
        assertTrue("the start began", inStart.await(30, TimeUnit.SECONDS))
        // the caller is answered while the start still runs, `starting`
        val during = c.status()
        assertEquals(true, during.starting)
        assertEquals(false, during.running)
        val done = java.util.concurrent.CountDownLatch(1)
        c.listen { if (it.mode == CoreMode.FOREGROUND && !it.running && !it.starting) done.countDown() }
        c.appForeground(false) // posted behind the start
        assertFalse("no stop while the start runs", r.log.contains("stop"))
        held.letGo()
        assertTrue("the stop came after the start", done.await(30, TimeUnit.SECONDS))
        assertEquals(listOf(start(false), "stop"), r.log)
        assertEquals(listOf("core-worker"), threads)
    }

    @Test
    fun theChoicesAreKeptAndAFileThePhoneCannotWriteChangesNothing() {
        val r = rig()
        r.controller.setMode(CoreMode.FOREGROUND)
        r.controller.setLan(true)
        r.controller.setBoot(true)
        assertEquals(CoreSettings(CoreMode.FOREGROUND, lan = true, boot = true), CoreSettingsStore(r.settingsFile).get())

        // the file beside it cannot be written: a directory in its place
        File(r.settingsFile.path + ".new").mkdir()
        try {
            r.controller.setMode(CoreMode.PERMANENT)
            org.junit.Assert.fail("the mode was kept")
        } catch (e: IOException) {
            // nothing changed, and nothing was asked of the service
        }
        assertEquals(CoreMode.FOREGROUND, r.controller.status().mode)
        assertEquals(CoreMode.FOREGROUND, CoreSettingsStore(r.settingsFile).get().mode)
        assertFalse(r.log.contains("service start"))
    }

    @Test
    fun theListenersAreToldOfChangesAlone() {
        val r = rig(CoreSettings(CoreMode.FOREGROUND))
        val told = mutableListOf<CoreStatus>()
        val remove = r.controller.listen { told += it }
        r.controller.phoneChanged() // nothing changed
        assertEquals(0, told.size)
        r.battery = true
        r.controller.phoneChanged()
        assertEquals(1, told.size)
        assertEquals(true, told[0].battery)
        r.controller.phoneChanged()
        assertEquals(1, told.size)
        r.controller.appForeground(true)
        assertEquals("starting, running", true, told.last().running)
        remove()
        val n = told.size
        r.controller.appForeground(false)
        assertEquals(n, told.size)
    }

    // two writers keep the note, an owner's and a start's: each writes a file of its own before it takes the note's place, so
    // that neither moves away or cuts short what the other wrote. A writer's fixed temporary name, taken, stands for that.
    @Test
    fun theCaNoteIsWrittenThroughAFileOfItsOwn() {
        val dir = tmp.newFolder()
        File(dir, "ca.new").mkdir()
        CaMark.set(dir, "a-key")
        assertEquals("a-key", CaMark.get(dir))
        assertEquals("nothing is left behind", listOf("ca", "ca.new"), dir.list()!!.sorted())
    }

    @Test
    fun theDataDeletedTakesTheAuthoritysKeyWithIt() {
        val r = rig()
        r.controller.createOwner("anna", "a long password")
        assertEquals(r.caKey, r.controller.status().ca)
        val after = r.controller.deleteData()
        assertEquals("the key of the deleted server", "", after.ca)
        assertEquals("", CaMark.get(r.dataDir))
    }

    // a call on the users that finds an owner notes the key: a deletion waits until it is noted, so that the note does not
    // bring the deleted directory back
    @Test
    fun aDeletionWaitsForTheKeyBeingNoted() {
        val r = rig()
        val reading = java.util.concurrent.CountDownLatch(1)
        val release = java.util.concurrent.CountDownLatch(1)
        r.onCa = {
            reading.countDown()
            release.await()
        }
        val users = Thread { r.controller.users() }.apply { start() }
        assertTrue(reading.await(5, TimeUnit.SECONDS))
        val deletion = Thread { r.controller.deleteData() }.apply { start() }
        val until = System.nanoTime() + TimeUnit.SECONDS.toNanos(5)
        while (deletion.isAlive && deletion.state != Thread.State.BLOCKED && System.nanoTime() < until) Thread.sleep(5)
        release.countDown()
        users.join(5000)
        deletion.join(5000)
        assertFalse("the note brought the directory back", r.dataDir.exists())
        assertEquals("", r.controller.status().ca)
    }
}

/** JSONSorted writes a JSON object with its keys in the order its fields have in the status, which org.json's map does not keep. */
private object JSONSorted {
    fun of(o: org.json.JSONObject): String {
        val order = listOf("mode", "lan", "boot", "running", "starting", "address", "url", "version", "error", "notifications", "battery", "needs_setup", "owner", "maintenance", "deletable", "ca")
        assertEquals(order.toSet(), o.keys().asSequence().toSet())
        return order.joinToString(",", "{", "}") { k -> "\"$k\":" + o.get(k).let { v -> if (v is String) org.json.JSONObject.quote(v) else v.toString() } }
    }
}
