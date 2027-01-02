// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

/**
 * CoreHost is the server the add-on carries (docs/app.md, "The core"): the
 * calls of the Go package `app/core` that the adapter makes, as the
 * controller ([CoreController]) sees them, so that its rule is tested with a
 * fake. The real one, `GoCore`, wraps gomobile's `core.Core` and exists only
 * in a build that has the `.aar` ([CoreLib]); calling it loads the native
 * library, which nothing of the add-on does before the server is to run.
 *
 * Every call may take a while and none may be made on the main thread: `stop`
 * waits for the server up to 30 s. A call that fails throws; its text is the
 * core's own and names the command line's flags, so it goes to the log and
 * never to the page.
 */
interface CoreHost {
    /** start opens the store in [dataDir] and serves on [listen] with [optionsJson]; it returns once the server listens. */
    fun start(dataDir: String, listen: String, optionsJson: String)

    /** stop ends the server and closes the store, and returns when both are done; nothing where none runs. */
    fun stop()

    /** status is the core's state as JSON: `running`, `address`, `url`, `version`, `cubes` and `error`. */
    fun status(): String

    /** setEvents registers what the core tells the app, or takes it away with null. */
    fun setEvents(events: CoreEvents?)

    /** users is the names of the server's users in [dataDir]'s store, a JSON array. */
    fun users(dataDir: String): String

    /** createOwner makes the server's first owner, only while there is none, and answers the core's JSON (`refused` or nothing). */
    fun createOwner(dataDir: String, name: String, password: String): String

    /** setPassword sets a user's password, with [secondFactorOff] takes the second factor away too, and answers the core's JSON. */
    fun setPassword(dataDir: String, name: String, password: String, secondFactorOff: Boolean): String

    /** ca is the public key of [dataDir]'s certificate authority, its SubjectPublicKeyInfo in base64, "" without a store. */
    fun ca(dataDir: String): String

    /** maintenance is the maintenance mode of [dataDir]'s store, JSON: `on`, and `since` while it is on. */
    fun maintenance(dataDir: String): String

    /** setMaintenance switches the maintenance mode, without a key, and answers as [maintenance]. */
    fun setMaintenance(dataDir: String, on: Boolean): String
}

/** CoreEvents is what the core tells the add-on, as `core.Events` has it, JSON as text. */
interface CoreEvents {
    /** onStatus is the core's status, when the server has started or stopped. */
    fun onStatus(json: String)

    /** onNotification is a notification the server's rules made for a user; Block 11's, nothing yet. */
    fun onNotification(json: String) {}
}
