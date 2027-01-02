// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONObject
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * CoreCalls are the connect page's `core.*` calls (docs/app.md, "The server on
 * the phone"; within contract version 13), as the bridge makes them over the
 * [AddonClient]: what each takes is checked here, so that a page that asks
 * for a mode that is none, or a switch that is no boolean, is refused as any
 * call the app does not know (`err_bad_call`) and changes nothing.
 */
class CoreCalls(private val addon: AddonClient) {
    /** status is `core.status()`: the status. */
    fun status(): JSONObject = addon.status()

    /** setMode is `core.setMode(mode)`: one of `off`, `foreground` and `permanent`. */
    fun setMode(mode: Any?): JSONObject =
        addon.setMode((mode as? String)?.takeIf { it in ServerLink.MODES } ?: throw BridgeException(R.string.err_bad_call))

    /** setLan is `core.setLan(on)`: a boolean. */
    fun setLan(on: Any?): JSONObject = addon.setLan(on as? Boolean ?: throw BridgeException(R.string.err_bad_call))

    /** setBoot is `core.setBoot(on)`: a boolean. */
    fun setBoot(on: Any?): JSONObject = addon.setBoot(on as? Boolean ?: throw BridgeException(R.string.err_bad_call))

    /** users is `core.users()`: the names of the server's users. */
    fun users(): JSONArray = addon.users()

    /** createOwner is `core.createOwner(name, password)`: two texts. */
    fun createOwner(name: Any?, password: Any?): JSONObject = addon.createOwner(text(name), text(password))

    /** setPassword is `core.setPassword(name, password, secondFactorOff)`: two texts and a boolean. */
    fun setPassword(name: Any?, password: Any?, secondFactorOff: Any?): JSONObject =
        addon.setPassword(text(name), text(password), secondFactorOff as? Boolean ?: throw BridgeException(R.string.err_bad_call))

    /** setMaintenance is `core.setMaintenance(on)`: a boolean; it answers the mode, not the status. */
    fun setMaintenance(on: Any?): JSONObject = addon.setMaintenance(on as? Boolean ?: throw BridgeException(R.string.err_bad_call))

    /** deleteData is `core.deleteData()`. */
    fun deleteData(): JSONObject = addon.deleteData()

    private fun text(v: Any?): String = v as? String ?: throw BridgeException(R.string.err_bad_call)

    /** requireAddon refuses `core.setup()` where the add-on does not answer. */
    fun requireAddon() = addon.requireAddon()
}

/** BridgeScript puts the script of the bridge together for a page. */
object BridgeScript {
    /**
     * build is [source], `res/raw/bridge.js`, called with the page's [kind] and whether the connect page's `core` is defined
     * ([core]): [AddonRule.present].
     */
    fun build(source: String, kind: String, core: Boolean): String = source + "(" + org.json.JSONObject.quote(kind) + ", " + core + ");"
}
