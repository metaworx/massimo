// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject

/**
 * TakenCodes is the record of the one-time codes of a second factor that a
 * server took from this phone a moment ago (AP AppPages v1.4, Block 17, F6,
 * D31-D): where the same server refuses a code on the record with `2fa_wrong`,
 * the page says that the code was used, not that it was wrong.
 *
 * What it keeps: the six digits of a TOTP code, spaces left out as the server
 * leaves them out, per server, with the time they were taken; a recovery code
 * never (it works once for good, which "used a moment ago" would say wrongly).
 * A code counts for [TAKEN_MS] after the taking, which is when no step of
 * the server's window of three matches it any more, and at most [CAP] are kept
 * for each server, the oldest dropped, so that one server's page cannot push
 * another's out.
 *
 * It lives in memory alone: it takes a clock and nothing else, so it has no
 * store, no file, no JSON and no log to write to, and it answers a page only a
 * boolean, and only for a code the page holds already.
 */
class TakenCodes(private val clock: () -> Long = System::currentTimeMillis) {
    private val taken = HashMap<String, ArrayDeque<Pair<String, Long>>>()

    /** took records [code], which the server [server] took, where it is six digits once the spaces are left out. */
    @Synchronized
    fun took(server: String, code: String) {
        val digits = digits(code) ?: return
        val now = clock()
        val list = taken.getOrPut(server) { ArrayDeque() }
        purge(list, now)
        list.removeAll { it.first == digits }
        list.addLast(digits to now)
        while (list.size > CAP) list.removeFirst()
    }

    /** wasTaken says whether the server [server] took [code] less than [TAKEN_MS] ago. */
    @Synchronized
    fun wasTaken(server: String, code: String): Boolean {
        val digits = digits(code) ?: return false
        val list = taken[server] ?: return false
        purge(list, clock())
        if (list.isEmpty()) taken.remove(server)
        return list.any { it.first == digits }
    }

    /** clear forgets every code, as the bridge closes. */
    @Synchronized
    fun clear() = taken.clear()

    /**
     * relayed runs [work], the request that answers the step of [server] with
     * [code]: an answer that is no refusal records the code, and a `2fa_wrong`
     * for a code on the record carries `used: true` among its params.
     */
    fun <T> relayed(server: String, code: String, work: () -> T): T {
        val answer = try {
            work()
        } catch (e: ServerApi.Refused) {
            if (e.code == WRONG && wasTaken(server, code)) {
                throw ServerApi.Refused(e.message.orEmpty(), e.code, (e.params ?: JSONObject()).put("used", true))
            }
            throw e
        }
        took(server, code)
        return answer
    }

    private fun purge(list: ArrayDeque<Pair<String, Long>>, now: Long) = list.removeAll { now - it.second >= TAKEN_MS }

    private fun digits(code: String): String? {
        val d = code.filterNot { it.isWhitespace() }
        return if (d.length == 6 && d.all { it in '0'..'9' }) d else null
    }

    companion object {
        /** TAKEN_MS is how long a code counts: the server takes the steps now-1 to now+1, 30 s each. */
        const val TAKEN_MS = 90_000L

        /** CAP is the most codes kept for one server. */
        const val CAP = 16

        private const val WRONG = "2fa_wrong"
    }
}
