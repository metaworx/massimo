// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.link

/**
 * Link holds what the app and the add-on "Massimo Server" must say alike: the protocol's number, the mode words, the keys of the
 * status and the names of the add-on's components. Nothing else: how each side decides is its own.
 */
object Link {
    /**
     * PROTOCOL is the number [IMassimoServer.protocol] answers. It rises where an old side would not cope with a new one (a method
     * changed, a meaning changed); an added key of the status does not raise it. The app compares it with the add-on's and says which
     * of the two to update.
     */
    const val PROTOCOL = 2

    /** PORT is the port of the phone's own server, on the loopback and, with the LAN switch, on every interface. */
    const val PORT = 8099

    /** The modes (docs/app.md, "The server on the phone"). */
    const val MODE_OFF = "off"
    const val MODE_FOREGROUND = "foreground"
    const val MODE_PERMANENT = "permanent"

    /** MODES are the modes a `setMode` takes. */
    val MODES = listOf(MODE_OFF, MODE_FOREGROUND, MODE_PERMANENT)

    /** The keys of the status object the add-on answers and the page reads. */
    const val MODE = "mode"
    const val LAN = "lan"
    const val BOOT = "boot"
    const val RUNNING = "running"
    const val STARTING = "starting"
    const val ADDRESS = "address"
    const val URL = "url"
    const val VERSION = "version"
    const val ERROR = "error"
    const val NOTIFICATIONS = "notifications"
    const val BATTERY = "battery"
    const val NEEDS_SETUP = "needs_setup"
    /** OWNER says whether the server has an owner: none, and no mode but off is taken. */
    const val OWNER = "owner"
    /** MAINTENANCE says whether the server is in maintenance mode; an add-on without the switch leaves it out. */
    const val MAINTENANCE = "maintenance"
    /** DELETABLE says whether there is data of the server for `deleteData` to remove; an add-on without that call leaves it out. */
    const val DELETABLE = "deletable"

    /** CA is the public key of the server's certificate authority, in base64; "" for none, and an add-on that does not name it leaves it out. */
    const val CA = "ca"

    /** MAINTENANCE_ON is the key of setMaintenance's answer that says whether the mode is on. */
    const val MAINTENANCE_ON = "on"

    /** NO_OWNER is the message of the add-on's refusal of a mode that needs an owner (an IllegalStateException). */
    const val NO_OWNER = "no_owner"

    /**
     * The messages of the add-on's other refusals, each an IllegalStateException's too, which the app says in its own words: the
     * phone cannot run the server, the add-on could not keep a choice, or a call on the users failed.
     */
    const val CANNOT_RUN = "cannot_run"
    const val NOT_KEPT = "not_kept"
    const val USERS_FAILED = "users_failed"
    /** NOT_OFF is the refusal of a deletion of the data while the server is not off. */
    const val NOT_OFF = "not_off"
    /** NOT_DELETED is a deletion of the data that left some of it behind. */
    const val NOT_DELETED = "not_deleted"

    /** REFUSED is the key of a write's answer that says why it was not done; OWNER_EXISTS, that the server has an owner already. */
    const val REFUSED = "refused"
    const val OWNER_EXISTS = "owner_exists"

    /** ADDON_SUFFIX is what the add-on's application id has over the app's of the same flavour. */
    const val ADDON_SUFFIX = ".server"

    /** addonOf is the application id of the add-on of the app [app]. */
    fun addonOf(app: String): String = app + ADDON_SUFFIX

    /** appOf is the application id of the app whose add-on is [addon]: [addon] without [ADDON_SUFFIX], and [addon] itself where it has none. */
    fun appOf(addon: String): String = addon.removeSuffix(ADDON_SUFFIX)

    /** SERVICE is the add-on's bound service, the class name whatever the flavour's application id. */
    const val SERVICE = "ch.metaworx.massimo.server.LinkService"

    /** SETUP is the add-on's one screen, which the app opens with [EXTRA_SETUP] to have what the mode Always needs asked for. */
    const val SETUP = "ch.metaworx.massimo.server.SetupActivity"

    /** EXTRA_SETUP is the boolean extra that has [SETUP] ask; no other extra is read. */
    const val EXTRA_SETUP = "setup"
}
