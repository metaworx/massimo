// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import androidx.annotation.StringRes
import org.json.JSONObject

/** Texts gives the app's strings, in the phone's language. */
fun interface Texts {
    fun get(@StringRes id: Int, vararg args: Any): String
}

/**
 * BridgeException is a refusal the page shows as it is (docs/app.md:
 * "A failed call rejects with an Error whose message the page shows"),
 * named by one of the app's strings. Where it passes on a refusal of the
 * server's, it carries the refusal's [code] and [params] too, which the
 * page reads beside the words (`password_needed`, `login_wrong`; contract
 * version 7, AP MobileApp D162-A); "" and null for none.
 */
class BridgeException(
    @param:StringRes @get:StringRes val text: Int,
    vararg val args: Any,
    val code: String = "",
    val params: JSONObject? = null,
) : Exception() {
    fun message(texts: Texts): String = texts.get(text, *args)
}

/**
 * Told is a failure in words that are the user's already: a probe's error, with the [code] the page reads, "" for none, and
 * the [params] it reads beside the code, the app's own data, null for none.
 */
class Told(message: String, val code: String = "", val params: JSONObject? = null) : Exception(message)
