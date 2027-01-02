// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * PullDown is the rule of when the list's pull down refreshes (AP MobileApp, D217-B): the list shown, and nothing open on
 * it that Back closes, as its page says (backOpen, contract version 10): under a dialog, a panel or a menu a pull would
 * check the servers behind it.
 */
object PullDown {
    /** on says whether the pull down is on: [shown] is the origin of the page shown, [listOpen] the list's page's word. */
    fun on(shown: String?, listOpen: Boolean): Boolean = shown == Origins.APP && !listOpen
}
