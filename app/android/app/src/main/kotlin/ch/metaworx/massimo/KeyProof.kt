// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.util.Base64

/**
 * KeyProof makes the phone's signature of a bound login (AP MobileApp v1.7,
 * Block 22; D147-E, D151-D, D152-C, D161-C; docs/api-v1.md, "A key bound to
 * its phone"). The signed text is
 * `"massimo key proof v1\n" ‖ purpose ‖ "\n" ‖ window ‖ "\n" ‖ key id`, with
 * no time in it, ES256 in DER, base64url; the window is
 * `floor((t - 30) / 30)` of [t], the server's time in seconds as the phone
 * estimates it. The phone signs by the server's clock: [note] keeps, per
 * server, the difference between the `Date` of its `https://` answers and the
 * phone's own clock ([clock], a seam for the tests), and [t] adds it. A plain
 * address takes what was learnt at the same server's `https://` address,
 * which [secureOf] names (AP ServerTrust v1.1, Block 1; D32-A). One signature
 * is kept per key and window, reused by every request in it; [header] adds
 * the time and the correction fresh to each.
 */
class KeyProof(
    private val keys: BindSource,
    private val secureOf: (String) -> String? = { null },
    private val clock: () -> Long = System::currentTimeMillis,
) {
    // By the origin of a server's address: the server's clock less the phone's, in ms.
    private val offsets = HashMap<String, Long>()

    // By alias: the window and key id the last request signature was made for, with it.
    private val signed = HashMap<String, Triple<Long, Long, String>>()

    /**
     * skewMs is an offset given to the phone's clock, in ms, 0 in the app: the emulator suite stands in a phone whose clock is
     * wrong with it and shows the correction from the server's Date working (D161-C).
     */
    @Volatile
    var skewMs = 0L

    private fun phone(): Long = clock() + skewMs

    /** Page is what a server's page needs to make the header itself: the window, its signature, and the offset of the server's clock from the phone's in ms. */
    data class Page(val window: Long, val signature: String, val offsetMs: Long)

    /**
     * note keeps the difference between [dateMs], the `Date` of an answer of the server at [base] in ms (second by second),
     * and the phone's clock now. An `http://` answer's is not kept: whoever is in between can write it, and the phone would
     * then sign windows to come (D32-A).
     */
    @Synchronized
    fun note(base: String, dateMs: Long) {
        if (Origins.plain(base)) return
        val origin = Origins.of(base) ?: return
        offsets[origin] = dateMs - phone()
    }

    /**
     * offsetMs is the server's clock less the phone's in ms, as the last answer of the server at [base] said; for an
     * `http://` [base], as the last one at the same server's `https://` address said ([secureOf]); 0 before any.
     */
    @Synchronized
    fun offsetMs(base: String): Long {
        val from = if (Origins.plain(base)) secureOf(base) ?: return 0L else base
        return offsets[Origins.of(from) ?: ""] ?: 0L
    }

    /** forget drops what was learnt of the server at [base]'s clock. */
    @Synchronized
    fun forget(base: String) {
        offsets.remove(Origins.of(base) ?: "")
    }

    /** t is the server's time at [base] in Unix seconds as the phone estimates it now. */
    fun t(base: String): Long = Math.floorDiv(phone() + offsetMs(base), 1000L)

    /** header is the value of `X-Massimo-Key-Proof` for a request now to the server at [base]: `t=…, d=…, w=…, s=…`, signed with the key of [alias], whose id at the server is [keyId]. */
    fun header(alias: String, base: String, keyId: Long, purpose: String = REQUEST): String {
        val now = phone()
        val off = offsetMs(base)
        val t = Math.floorDiv(now + off, 1000L)
        val w = window(t)
        return format(t, Math.floorDiv(now, 1000L) - t, w, signature(alias, purpose, w, keyId))
    }

    /** make is the proof of purpose `make` that goes with a key's making, in the header's form, key id 0, for the key of [alias] (`bind_proof`). */
    fun make(alias: String, base: String): String = header(alias, base, 0L, MAKE)

    /** page is what the server's page at [base] needs to make the header of a request itself: the window now and its signature of the key [keyId] of [alias], and the offset. */
    fun page(alias: String, base: String, keyId: Long): Page {
        val w = window(t(base))
        // the page counts by the real clock: the server's clock less it, the skew of the tests' phone clock added back
        return Page(w, signature(alias, REQUEST, w, keyId), offsetMs(base) + skewMs)
    }

    // signature is the signature of [purpose] for [window] and [keyId], kept for a request's: one per window and key.
    @Synchronized
    private fun signature(alias: String, purpose: String, window: Long, keyId: Long): String {
        if (purpose == REQUEST) {
            val kept = signed[alias]
            if (kept != null && kept.first == window && kept.second == keyId) return kept.third
        }
        val sig = Base64.getUrlEncoder().withoutPadding().encodeToString(keys.sign(alias, text(purpose, window, keyId).toByteArray(Charsets.UTF_8)))
        if (purpose == REQUEST) signed[alias] = Triple(window, keyId, sig)
        return sig
    }

    /** forgetKey drops the signature kept for [alias]: its key is made anew or gone. */
    @Synchronized
    fun forgetKey(alias: String) {
        signed.remove(alias)
    }

    companion object {
        const val HEADER = "X-Massimo-Key-Proof"
        const val REQUEST = "request"
        const val MAKE = "make"

        /** The width of a window in seconds, and how far the phone's estimate of the server's time may be off. */
        const val WINDOW = 30L

        /** text is the signed text: no time, no line feed after the key id. */
        fun text(purpose: String, window: Long, keyId: Long): String = "massimo key proof v1\n$purpose\n$window\n$keyId"

        /** window is the window of [t], the server's time in seconds: `floor((t - 30) / 30)`, floor division for negatives. */
        fun window(t: Long): Long = Math.floorDiv(t - WINDOW, WINDOW)

        /** format is the header's value: the time and the correction fresh, the window and the signature of it. */
        fun format(t: Long, d: Long, w: Long, s: String): String = "t=$t, d=$d, w=$w, s=$s"
    }
}
