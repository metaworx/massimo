// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.Context

/** ServerText is the server's state in a line, as the notification and the add-on's screen say it. */
object ServerText {
    fun of(context: Context, status: CoreStatus?): String = when {
        status == null || (!status.running && !status.starting && status.error.isEmpty()) -> context.getString(R.string.core_notif_stopped)
        status.error.isNotEmpty() -> status.error
        status.starting -> context.getString(R.string.core_notif_starting)
        status.lan -> context.getString(R.string.core_notif_lan, CoreRule.PORT)
        else -> context.getString(R.string.core_notif_local, status.address)
    }
}
