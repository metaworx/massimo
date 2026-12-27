// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import "strings"

// HoldsSecret reports whether secret stands in text: for a test that a log,
// an audit's rows or a store's text keep no secret. For a secret of any
// other kind than a one-time code it is strings.Contains.
//
// A secret that is only digits, such as the six digits of a one-time code,
// is found only where its digits stand alone: with no digit directly before
// it and none directly after. A text of a log or an audit is full of
// numbers (the fraction of a time, an id, a count, a duration), and six
// digits taken at random are among them now and then, as the digits of a
// longer number: about once in ten thousand runs for the log of a few
// sign-ins. A code that leaked stands alone, as `"code":"123456"` or
// `code=123456 `, or as the whole text, so the match a longer number gives
// is no leak and fails nothing. A digit beside a letter, a sign or a
// separator does not join a number: `a123456`, `-123456` and `.123456` are
// found. Only the ASCII digits count as digits.
//
// An empty secret is found in every text, as strings.Contains has it, so
// that a test that did not get its secret fails and does not pass: a test
// that wants to check its secret first fails on "" itself.
func HoldsSecret(text, secret string) bool {
	if !onlyDigits(secret) {
		return strings.Contains(text, secret)
	}
	for from := 0; ; {
		i := strings.Index(text[from:], secret)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(secret)
		if (i == 0 || !isDigit(text[i-1])) && (end == len(text) || !isDigit(text[end])) {
			return true
		}
		// the digits are part of a longer number here; the next place may stand alone
		from = i + 1
	}
}

// onlyDigits reports whether s is not empty and every byte of it an ASCII
// digit.
func onlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
