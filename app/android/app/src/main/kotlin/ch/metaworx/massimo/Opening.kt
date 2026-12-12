// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/** Held is where the app holds a server's session: none, in its memory alone, or sealed (SessionKeeper). */
enum class Held { NONE, MEMORY, SEALED }

/**
 * Opening is what a tap on a server in the connect page's list does (AP
 * MobileApp, F40; D72-B, D74-A, D166-A, D168-A, D169-C; docs/app.md, "The login by
 * fingerprint"), which the bridge's `open` applies, so that no page opens
 * around it. A prompt cancelled or failed opens the page at its sign-in
 * card, the session held withheld for that opening.
 */
enum class Opening {
    /** OPEN opens the page, with the session held, or at its card where none is. */
    OPEN,

    /** ASK asks for the fingerprint without the key, then opens the page with the session held. */
    ASK,

    /** LOGIN asks for the fingerprint with the kept key, then opens the page with the session it makes. */
    LOGIN,

    /**
     * TRADE asks for the fingerprint with the kept key, whatever the server's
     * ask, and makes a session with it in place of the one held, owed that
     * trade, then opens the page with the session held: the key's, or the
     * one before where the trade failed again (D166-A, D168-A).
     */
    TRADE,
    ;

    /**
     * field is how the connect page's list reads the rule, as the server's
     * `opening` (docs/app.md, within bridge version 10; AP AppPages v1.2,
     * Block 12): open, ask, login or trade, which the ⋯'s "Open as" shows
     * with the icon of how it goes.
     */
    val field: String get() = name.lowercase()

    companion object {
        /**
         * of is what a tap does for a server asked at [ask] (one of
         * Server.ASKS), with a login by fingerprint [kept] or not, its
         * session [held] where it is, and [owed] a trade for one of the
         * kept login's key or not: without a kept login the page opens,
         * with its session or at its card, as before; with one and no
         * session the prompt makes one with the key (D74-A); with one
         * and a session owed the trade, any of the login's user not of the
         * key of a login kept bound (Sessions.owed: the password's it was
         * kept with whose trade failed, D166-A, or one signed in at the card
         * beside it, D168-A), the prompt makes the key's in its place, at
         * any ask; with one and another session, another user's among them
         * (D169-C), a server asked at each return asks each time it is
         * opened (D72-B), any other opens with it, the fingerprint having
         * been asked in this run (at each start) or being asked after a
         * logout.
         */
        fun of(ask: String, kept: Boolean, held: Held, owed: Boolean = false): Opening = when {
            !kept -> OPEN
            held == Held.NONE -> LOGIN
            owed -> TRADE
            ask == Server.ASK_RETURN -> ASK
            else -> OPEN
        }
    }
}
