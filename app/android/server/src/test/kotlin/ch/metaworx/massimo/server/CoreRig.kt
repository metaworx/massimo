// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import java.io.File
import java.util.Collections
import java.util.concurrent.Executor

/**
 * CoreRig is a [CoreController] over fakes, for the JVM tests of the server on
 * the phone (AP MobileApp v2.0, Block 7): a core that records its calls, a
 * service and the phone's answers, all into one [log] in the order the
 * controller made them. The server has an owner unless [owned] is false. The
 * worker is the caller's own thread by default, so that a pass has ended when
 * the call that posted it returns; a test of what the worker does gives its
 * own.
 */
class CoreRig(
    dir: File,
    initial: CoreSettings = CoreSettings(),
    worker: Executor = Executor { it.run() },
    owned: Boolean = true,
    data: File = File(dir, "core"),
) {
    /** log is what the controller did to its surroundings, in order: `start <listen> <options>`, `stop`, `service start`, `service stop`, `users`, `createOwner <name>`, `setPassword <name> <off>`, `setMaintenance <on>`. */
    val log: MutableList<String> = Collections.synchronizedList(mutableListOf())

    /** warnings are what the controller wrote to the phone's log. */
    val warnings: MutableList<String> = Collections.synchronizedList(mutableListOf())

    /** made counts the hosts the controller made: the core's library is loaded by the first. */
    @Volatile
    var made = 0

    /** failStart is the error the core's next Start fails with, null for none. */
    @Volatile
    var failStart: Exception? = null

    /** failStop is the error the core's next Stop fails with, null for none. */
    @Volatile
    var failStop: Exception? = null

    /** failStopEnds makes a failing Stop end the core as it gives up: the server's goroutine ended just then, after the 30 s. */
    @Volatile
    var failStopEnds = false

    /** names is what the core's Users answers, and [answer] what a write of a user answers (refused, or nothing). */
    @Volatile
    var names = """["anna"]"""

    @Volatile
    var answer = "{}"

    /** inMaintenance is the core's maintenance mode, and [failMaintenance] the error its next read or switch fails with. */
    @Volatile
    var inMaintenance = false

    @Volatile
    var failMaintenance: Exception? = null

    /** failAfterSwitch is the error a switch of the mode fails with after it has changed the store, null for none. */
    @Volatile
    var failAfterSwitch: Exception? = null

    private fun maintenanceAnswer(): String =
        if (inMaintenance) """{"on":true,"since":"2026-11-01T12:00:00Z"}""" else """{"on":false}"""

    /** caKey is the key the core names its certificate authority by, "" for a store without one. */
    @Volatile
    var caKey = "BGNha2V5b2Z0aGVjYQ=="

    /** onCa is called inside the core's read of the key, before it answers: a test holds it there. */
    @Volatile
    var onCa: () -> Unit = {}

    /** failUsers is the error the next call on the users fails with, null for none. */
    @Volatile
    var failUsers: Exception? = null

    /** passwords are the passwords the core was given; they are never in [log]. */
    val passwords: MutableList<String> = Collections.synchronizedList(mutableListOf())

    /** serviceStarts says whether Android takes the service: false for a phone that refuses it. */
    @Volatile
    var serviceStarts = true

    @Volatile
    var notifications = true

    @Volatile
    var battery = false

    /** onStart is called inside the core's Start, before it returns: a test holds it, or looks at the log at that moment. */
    @Volatile
    var onStart: () -> Unit = {}

    /** events is what the controller registered with the core. */
    @Volatile
    var events: CoreEvents? = null

    private val running = java.util.concurrent.atomic.AtomicBoolean()

    // how the last run ended where it ended by itself, as the core's status gives it (`error`); a Start clears it
    @Volatile
    private var endedWith = ""

    /**
     * coreEnds ends the running core by itself, as its goroutine does, with [error] as how it ended ("" for a stop's end), and tells
     * the controller as the core's dispatcher does, unless [told] is false: the event then comes late, and a test delivers it
     * through [events] when it likes.
     */
    fun coreEnds(error: String = "", told: Boolean = true) {
        running.set(false)
        endedWith = error
        if (told) events!!.onStatus(host.status())
    }

    private val host = object : CoreHost {
        override fun start(dataDir: String, listen: String, optionsJson: String) {
            log += "start $listen $optionsJson"
            onStart()
            failStart?.let { throw it }
            endedWith = ""
            running.set(true)
        }

        override fun stop() {
            log += "stop"
            failStop?.let {
                if (failStopEnds) running.set(false)
                throw it
            }
            running.set(false)
        }

        override fun status(): String {
            val error = if (endedWith.isEmpty()) "" else ""","error":"$endedWith""""
            return """{"running":${running.get()},"address":"${if (running.get()) address else ""}","url":"","version":"massimo v0.20.0-test","cubes":[]$error}"""
        }

        override fun setEvents(events: CoreEvents?) {
            this@CoreRig.events = events
        }

        override fun users(dataDir: String): String {
            log += "users"
            failUsers?.let { throw it }
            return names
        }

        override fun createOwner(dataDir: String, name: String, password: String): String {
            log += "createOwner $name"
            failUsers?.let { throw it }
            passwords += password
            return answer
        }

        override fun ca(dataDir: String): String {
            onCa()
            return caKey
        }

        override fun maintenance(dataDir: String): String {
            failMaintenance?.let { throw it }
            return maintenanceAnswer()
        }

        override fun setMaintenance(dataDir: String, on: Boolean): String {
            log += "setMaintenance $on"
            failMaintenance?.let { throw it }
            inMaintenance = on
            failAfterSwitch?.let { throw it }
            return maintenanceAnswer()
        }

        override fun setPassword(dataDir: String, name: String, password: String, secondFactorOff: Boolean): String {
            log += "setPassword $name $secondFactorOff"
            failUsers?.let { throw it }
            passwords += password
            return answer
        }
    }

    /** address is the address the core says it listens on. */
    @Volatile
    var address = "127.0.0.1:${CoreRule.PORT}"

    /** texts are the add-on's words as the controller asks for them: the string's id, and its arguments. */
    val texts = Texts { id, args -> "#$id" + args.joinToString(",", "(", ")") { it.toString() } }

    /** said is the add-on's word for [id], as the status carries it. */
    fun said(id: Int, vararg args: Any): String = texts.get(id, *args)

    val settingsFile = File(dir, "core_settings.json")

    /** dataDir is the core's data directory, where the note that there is an owner lies. */
    val dataDir = data

    val controller: CoreController

    init {
        CoreSettingsStore(settingsFile).save(initial)
        OwnerMark.set(dataDir, owned)
        controller = CoreController(
            factory = {
                made++
                host
            },
            store = CoreSettingsStore(settingsFile),
            dataDir = dataDir,
            phone = object : CorePhone {
                override fun name() = "Test phone"

                override fun version() = "0.20.0-test"

                override fun notifications() = this@CoreRig.notifications

                override fun battery() = this@CoreRig.battery
            },
            service = object : CoreServiceControl {
                override fun start(): Boolean {
                    log += "service start"
                    return serviceStarts
                }

                override fun stop() {
                    log += "service stop"
                }
            },
            texts = texts,
            log = Logger { warnings += it },
            worker = worker,
        )
    }
}
