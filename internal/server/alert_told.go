// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What the server's own condition alerts, proxy_apartments and time_zone,
// share (AP Apartments v1.4, Blocks 4 and 8): a box-own record of what was
// told, kept out of every restore, with the values
//
//   - none: nothing was told;
//   - "open": the line was told, and no person settled it;
//   - "settled": a person settled it (settleLogAlert writes the record
//     before the settled line): it stays quiet while the condition holds,
//     across a restart too, until the condition ends and forms again.
//
// The record is stored before the line is raised, so that one that cannot be
// stored raises nothing; and where the condition holds, the record is "open"
// and no line is open, the log has lost the line (a restore, or a crash
// before the log's writer), and it is raised again. All of it runs under
// s.settleMu.

import (
	"context"
	"errors"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// The values of the record's state.
const (
	toldOpen    = "open"
	toldSettled = "settled"
)

// errAlertsPending: the log's rows are not yet brought to their state, as
// after an update or a restore, so that none says whether it is settled.
var errAlertsPending = errors.New("the log's alerts are being worked out")

// openAlertLines are the lines of a kind of the server's that nobody has
// settled, oldest first; errAlertsPending while no row says so. The caller
// holds s.settleMu.
func (s *Server) openAlertLines(ctx context.Context, kind string) ([]logAlert, error) {
	st := s.opts.Store
	if !st.AlertsSettled() {
		return nil, errAlertsPending
	}
	rows, err := s.storedRows(ctx, st, nil, logQuery{kind: kind, open: true, minLevel: store.LevelWarn, limit: maxAlertPage})
	if err != nil {
		return nil, err
	}
	var open []logAlert
	for _, row := range slices.Backward(rows) {
		open = append(open, logAlert{ID: row.ID, Kind: row.Kind})
	}
	return open, nil
}

// alertLost reports whether a line told is lost: the record says "open" and
// no line of the kind is open; not while the alerts are pending, when the
// next read looks again. The caller holds s.settleMu.
func (s *Server) alertLost(ctx context.Context, kind, state string) (bool, error) {
	if state != toldOpen {
		return false, nil
	}
	open, err := s.openAlertLines(ctx, kind)
	if errors.Is(err, errAlertsPending) {
		return false, nil
	}
	return err == nil && len(open) == 0, err
}
