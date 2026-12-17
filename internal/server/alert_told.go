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
// and no line is open, the log has lost the line (its prune, or a crash
// before the log's writer), and it is raised again. All of it runs under
// s.settleMu.

import (
	"context"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// The values of the record's state.
const (
	toldOpen    = "open"
	toldSettled = "settled"
)

// openAlertLines are the lines of a kind of the server's that nobody has
// settled, oldest first. The caller holds s.settleMu.
func (s *Server) openAlertLines(ctx context.Context, kind string) ([]logAlert, error) {
	st := s.opts.Store
	lines, err := s.storedLog(ctx, st, nil, logQuery{kind: kind, minLevel: store.LevelWarn, limit: alertScan})
	if err != nil {
		return nil, err
	}
	open, err := s.openAmong(ctx, st, lines)
	slices.Reverse(open) // openAmong gives the newest first
	return open, err
}

// alertLost reports whether a line told is lost: the record says "open" and
// no line of the kind is open. The caller holds s.settleMu.
func (s *Server) alertLost(ctx context.Context, kind, state string) (bool, error) {
	if state != toldOpen {
		return false, nil
	}
	open, err := s.openAlertLines(ctx, kind)
	return err == nil && len(open) == 0, err
}
