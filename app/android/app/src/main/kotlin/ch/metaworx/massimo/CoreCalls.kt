// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * CoreCalls are the connect page's `core.*` calls (docs/app.md, "The server on
 * the phone"; contract version 13), as the bridge makes them over the
 * [CoreController]: what each takes is checked here, so that a page that asks
 * for a mode that is none, or a switch that is no boolean, is refused as any
 * call the app does not know (`err_bad_call`) and changes nothing.
 */
class CoreCalls(private val core: CoreController) {
    /** status is `core.status()`: the status. */
    fun status(): CoreStatus = core.status()

    /** setMode is `core.setMode(mode)`: one of `off`, `foreground` and `permanent`. */
    fun setMode(mode: Any?): CoreStatus = core.setMode(CoreMode.of(mode) ?: throw BridgeException(R.string.err_bad_call))

    /** setLan is `core.setLan(on)`: a boolean. */
    fun setLan(on: Any?): CoreStatus = core.setLan(on as? Boolean ?: throw BridgeException(R.string.err_bad_call))

    /** setBoot is `core.setBoot(on)`: a boolean. */
    fun setBoot(on: Any?): CoreStatus = core.setBoot(on as? Boolean ?: throw BridgeException(R.string.err_bad_call))
}

/** BridgeScript puts the script of the bridge together for a page. */
object BridgeScript {
    /**
     * build is [source], `res/raw/bridge.js`, called with the page's [kind] and whether the connect page's `core` is defined
     * ([core]): the app has the server on the phone built in ([CoreLib]).
     */
    fun build(source: String, kind: String, core: Boolean): String = source + "(" + org.json.JSONObject.quote(kind) + ", " + core + ");"
}
