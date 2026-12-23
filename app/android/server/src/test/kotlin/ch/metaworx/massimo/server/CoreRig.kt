// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import java.io.File
import java.util.Collections
import java.util.concurrent.Executor

/**
 * CoreRig is a [CoreController] over fakes, for the JVM tests of the server on
 * the phone (AP MobileApp v2.0, Block 7): a core that records its calls, a
 * service, the phone's answers and the loopback write of `auth.keep_open`, all
 * into one [log] in the order the controller made them. The worker is the
 * caller's own thread by default, so that a pass has ended when the call that
 * posted it returns; a test of what the worker does gives its own.
 */
class CoreRig(
    dir: File,
    initial: CoreSettings = CoreSettings(),
    worker: Executor = Executor { it.run() },
    keepOpen: ((Int, Boolean) -> KeepOpen.Result)? = null,
) {
    /** log is what the controller did to its surroundings, in order: `start <listen> <options>`, `stop`, `service start`, `service stop`, `keep_open true`. */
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

    /** keepOpenAnswer is what a write of `auth.keep_open` came to, by the value written. */
    @Volatile
    var keepOpenAnswer: (Boolean) -> KeepOpen.Result = { KeepOpen.Result.WRITTEN }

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
    }

    /** address is the address the core says it listens on. */
    @Volatile
    var address = "127.0.0.1:${CoreRule.PORT}"

    /** texts are the add-on's words as the controller asks for them: the string's id, and its arguments. */
    val texts = Texts { id, args -> "#$id" + args.joinToString(",", "(", ")") { it.toString() } }

    /** said is the add-on's word for [id], as the status carries it. */
    fun said(id: Int, vararg args: Any): String = texts.get(id, *args)

    val settingsFile = File(dir, "core_settings.json")

    val controller: CoreController

    init {
        CoreSettingsStore(settingsFile).save(initial)
        controller = CoreController(
            factory = {
                made++
                host
            },
            store = CoreSettingsStore(settingsFile),
            dataDir = File(dir, "core"),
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
            keepOpen = keepOpen ?: { _, on ->
                log += "keep_open $on"
                keepOpenAnswer(on)
            },
            texts = texts,
            log = Logger { warnings += it },
            worker = worker,
        )
    }
}
