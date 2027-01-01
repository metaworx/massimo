// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Reset by mail after all passwords were removed (AP IncidentTools v1.4,
// Block 13; D11-A, Mail.D48-H): the command's and the routes' share of it.
// The store marks the accounts (reset_after_removal.go); who of them the
// reset admits is resetAdmits, which the reset itself judges by too
// (mail_reset.go).

import (
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// ResetAdmitted counts the accounts of marked, each without a password after
// a removal, that a reset by mail admits at now, whether or not the reset is
// on at all (store.Invalidation's ResetOn).
func ResetAdmitted(marked []store.ResetFacts, now time.Time) int {
	n := 0
	for _, f := range marked {
		if resetAdmits(f, now) {
			n++
		}
	}
	return n
}

// ResetCutOffText is the cut-off of a removal as the audit's row, the log's
// line and the command say it: the time, or "off" for zero.
func ResetCutOffText(before time.Time) string {
	if before.IsZero() {
		return "off"
	}
	return before.UTC().Format(time.RFC3339)
}

// The refusals of a choice for reset by mail after a removal.
var (
	codeResetBoth   = errorCode("reset_choice_both", "give a cut-off or no reset by mail, not both")
	codeResetDate   = errorCode("reset_date_bad", "the cut-off is an RFC 3339 time (2026-01-02T15:04:05Z) or a date (2026-01-02)")
	codeResetFuture = errorCode("reset_date_future", "the cut-off lies in the future")
	codeResetStep   = errorCode("reset_choice_step", "the choice for reset by mail goes with the removal of passwords alone")
)

// ParseResetChoice reads the choice of a removal: before, an RFC 3339 time or
// a date, which counts from its midnight in loc, "" for none given, and off.
// A time later than now is refused, as both together are.
func ParseResetChoice(before string, off bool, loc *time.Location, now time.Time) (store.ResetChoice, error) {
	c := store.ResetChoice{Off: off}
	if before == "" {
		return c, nil
	}
	if off {
		return c, refuse(http.StatusBadRequest, codeResetBoth)
	}
	at, err := time.Parse(time.RFC3339, before)
	if err != nil {
		if at, err = time.ParseInLocation("2006-01-02", before, loc); err != nil {
			return c, refuse(http.StatusBadRequest, codeResetDate)
		}
	}
	// no date of before 1970 is a cut-off, and the zero time means "none given"
	if at.UTC().Year() < 1970 {
		return c, refuse(http.StatusBadRequest, codeResetDate)
	}
	if at.After(now) {
		return c, refuse(http.StatusBadRequest, codeResetFuture)
	}
	c.Before = at
	return c, nil
}
