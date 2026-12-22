// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.Proxy
import java.net.URI
import java.net.URL

/**
 * KeepOpen writes the setting `auth.keep_open` of the phone's own server,
 * through its API at the loopback (AP MobileApp v2.0, Block 7, FirstOwner.D18-A;
 * docs/api-v1.md, `PUT /api/v1/settings`): a server without users asks for its
 * first owner at every start, and the page of the app opens it from the loopback
 * address alone, so the adapter keeps it open on purpose while the LAN is shut,
 * and shuts that off again before the LAN opens, which then asks for a first
 * owner as a server does there. A client of the adapter's own, never
 * [ServerApi], which is the ServerTrust's: it speaks plain HTTP to 127.0.0.1 and
 * to no other host, without a token (an open server asks for none), and never
 * through a proxy.
 *
 * [base] is the server's address for the port, `http://127.0.0.1:<port>/`.
 */
class KeepOpen(private val base: (Int) -> String = { port -> "http://127.0.0.1:$port/" }) {
    /** What a write came to. */
    enum class Result {
        /** The setting is as asked. */
        WRITTEN,

        /**
         * The server has users: the setting counts only while it has none, and the first
         * user removes it (`409 setting_keep_open_users` for a `true`, `401` for any write
         * without a token). Nothing to keep open, and nothing to shut: not an error to show.
         */
        USERS,

        /** The server could not be asked, or refused for another reason. */
        FAILED,
    }

    /** write sets `auth.keep_open` to [on] at the server on [port]. */
    fun write(port: Int, on: Boolean): Result {
        val url = try {
            val u = URI(base(port))
            // The adapter sends nothing but this to a server it does not run itself.
            if (u.scheme != "http" || u.host != "127.0.0.1") return Result.FAILED
            URL(u.resolve("api/v1/settings").toString())
        } catch (e: Exception) {
            return Result.FAILED
        }
        val c = url.openConnection(Proxy.NO_PROXY) as HttpURLConnection
        try {
            c.requestMethod = "PUT"
            c.connectTimeout = TIMEOUT_MS
            c.readTimeout = TIMEOUT_MS
            c.doOutput = true
            c.setRequestProperty("Content-Type", "application/json")
            c.outputStream.use { it.write(JSONObject().put(SETTING, on).toString().toByteArray()) }
            return when (c.responseCode) {
                HttpURLConnection.HTTP_OK -> Result.WRITTEN
                // 401 alone: a server with users asks for a token. A 403 is an OPEN server refusing this caller
                // (`server_open_local_only`, `server_open_host_refused`): the setting may still be on, so it is no "users".
                HttpURLConnection.HTTP_UNAUTHORIZED -> Result.USERS
                HttpURLConnection.HTTP_CONFLICT -> if (code(c) == USERS_CODE) Result.USERS else Result.FAILED
                else -> Result.FAILED
            }
        } catch (e: IOException) {
            return Result.FAILED
        } finally {
            c.disconnect()
        }
    }

    // code is the `code` of the refusal's JSON, "" for none.
    private fun code(c: HttpURLConnection): String = try {
        JSONObject(c.errorStream?.bufferedReader()?.use { it.readText() }.orEmpty()).optString("code")
    } catch (e: JSONException) {
        ""
    } catch (e: IOException) {
        ""
    }

    companion object {
        const val SETTING = "auth.keep_open"
        const val USERS_CODE = "setting_keep_open_users"
        private const val TIMEOUT_MS = 5000
    }
}
