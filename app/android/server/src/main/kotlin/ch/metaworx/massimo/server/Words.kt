// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import androidx.annotation.StringRes

/** Texts gives the add-on's strings, in the phone's language. */
fun interface Texts {
    fun get(@StringRes id: Int, vararg args: Any): String
}

/** Logger writes the add-on's warnings to the phone's log; never a key, a token or a session. */
fun interface Logger {
    fun warn(message: String)
}
