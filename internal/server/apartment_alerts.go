// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's alerts as a scoped principal reads them (AP Apartments v1.5,
// Blocks 10d and 12, D62-A, D66-A), out of the open rows the store keeps
// (AP AlertsStored): the failed sign-ins on its own name and, where it
// holds guests, on the names of the users it made, each to settle; and the
// warnings and errors of the rows of its rooms inside its stays' windows,
// with the flags set on those rooms' devices, listed and not to settle.
// Never the house's, a Cube's own, a row of no room, a user it did not
// make, or a reset of a second factor. Nothing of an answer says that
// there is another alert: the rows of the windows are filtered in the
// store's query (store.EventQuery.Windows), and of the failed sign-ins of
// all names, which the store cannot tell apart, the newest page before the
// asked one is read, without a word of older ones.

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// scopedSignIns reports which lines of a failed sign-in are p's to read
// and settle: its own (ownLine) and, where it holds guests and is a
// regular user signed in, those of the users it made, not before the
// account was made, so that a name taken again inherits nothing of a
// removed user's. None of the made users' through an integration, or for
// an integration's user: the narrower of the rules. "Made" is the sign-in
// rights' (D62-A), not the log names' (nameRule).
func (s *Server) scopedSignIns(ctx context.Context, st *store.Store, p *principal) (func(line *event) bool, error) {
	own := func(line *event) bool { return slices.Contains(signInKinds, line.Kind) && ownLine(p, line) }
	if !p.named() || !p.has("guests") || p.integration != nil || p.user.IntegrationID != 0 {
		return own, nil
	}
	rights, err := s.signInRightsOf(ctx, st, p)
	if err != nil {
		return nil, err
	}
	users, err := st.Users(ctx)
	if err != nil {
		return nil, fail(http.StatusInternalServerError, "%v", err)
	}
	var made []store.User
	for _, u := range users {
		if rights.guests[u.UUID] {
			made = append(made, u)
		}
	}
	return func(line *event) bool {
		if own(line) {
			return true
		}
		return slices.Contains(signInKinds, line.Kind) && slices.ContainsFunc(made, func(u store.User) bool {
			return namesUser(u, line) && !line.Time.Before(u.CreatedAt)
		})
	}, nil
}

// scopedAlerts are p's failed sign-ins and the made users' (scopedSignIns)
// before the line of id before (0 for any), newest first, each to settle:
// those among the newest page of all names'. None while the alerts are
// pending.
func (s *Server) scopedAlerts(ctx context.Context, st *store.Store, p *principal, before int64) ([]logAlert, error) {
	if !p.named() || !st.AlertsSettled() {
		return nil, nil
	}
	mine, err := s.scopedSignIns(ctx, st, p)
	if err != nil {
		return nil, err
	}
	var out []logAlert
	for _, kind := range signInKinds {
		rows, err := s.storedRows(ctx, st, nil, logQuery{kind: kind, open: true, minLevel: store.LevelWarn, beforeID: before, audit: true, limit: maxAlertPage})
		if err != nil {
			return nil, err
		}
		for _, line := range s.eventsOf(ctx, st, nil, rows) {
			if mine(&line) {
				a := alertOf(&line, line.Level, "")
				a.Settle = true
				out = append(out, a)
			}
		}
	}
	slices.SortFunc(out, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	return out, nil
}

// scopedRooms are the windows of p's rooms and the served Cubes they are
// of, by row id, with their runtimes.
func (s *Server) scopedRooms(ctx context.Context, st *store.Store, p *principal) ([]store.LogWindow, map[int64]string, map[int64]*runtime, error) {
	ws, err := s.scopedWindows(ctx, st, p)
	if err != nil {
		return nil, nil, nil, err
	}
	serials, rts := s.storeCubes()
	cubes, in := map[int64]string{}, map[int64]*runtime{}
	for _, id := range store.LogWindowsCubes(ws) {
		if rt := rts[id]; rt != nil {
			cubes[id], in[id] = serials[id], rt
		}
	}
	return ws, cubes, in, nil
}

// houseAlert is a line of a room as its scoped reader is listed it: never
// its to settle (D66-A).
func houseAlert(line *event) logAlert {
	a := alertOf(line, line.Level, "")
	a.Settle = false
	return a
}

// windowFlags are the flags set now on the devices of the Cubes of rts
// that are in one of the windows' rooms now, those whose line lies in one of
// the windows: a flag stays with a device that leaves, the reader's right to
// the device does not.
func (s *Server) windowFlags(ctx context.Context, st *store.Store, ws []store.LogWindow, rts map[int64]*runtime) ([]logAlert, error) {
	var out []logAlert
	for _, id := range slices.Sorted(maps.Keys(rts)) {
		flags, err := s.flagAlerts(ctx, st, id, rts[id])
		if err != nil {
			return nil, err
		}
		ids := make([]int64, 0, len(flags))
		for _, f := range flags {
			ids = append(ids, f.ID)
		}
		in, err := st.EventsInWindows(ctx, ids, ws)
		if err != nil {
			return nil, fail(http.StatusInternalServerError, "%v", err)
		}
		for _, f := range flags {
			d, known := rts[id].deviceOf(f.Device)
			if in[f.ID] && known && slices.ContainsFunc(ws, func(w store.LogWindow) bool { return w.RoomID == d.RoomID }) {
				f.Settle = false
				out = append(out, f)
			}
		}
	}
	return out, nil
}

// scopedPage is logAlerts for a scoped principal.
func (s *Server) scopedPage(ctx context.Context, st *store.Store, p *principal, q alertQuery) (alertPage, error) {
	var page alertPage
	ws, cubes, rts, err := s.scopedRooms(ctx, st, p)
	if err != nil {
		return page, err
	}
	var rooms alertPage
	var flags []logAlert
	if len(cubes) > 0 {
		rooms, err = s.openRun(ctx, st, cubes, logQuery{windows: ws}, q, func(line *event, _ bool) (logAlert, bool) {
			return houseAlert(line), true
		})
		if err != nil {
			return page, err
		}
		if flags, err = s.windowFlags(ctx, st, ws, rts); err != nil {
			return page, err
		}
	}
	signIns, err := s.scopedAlerts(ctx, st, p, q.before)
	if err != nil {
		return page, err
	}
	asked := func(a logAlert) bool { return a.ID > q.after && (q.seen == nil || !q.seen.seen(a.ID)) }
	page.alerts = rooms.alerts
	for _, a := range signIns {
		// one older than where the rooms' rows were read to comes with them
		if asked(a) && a.ID >= rooms.next {
			page.alerts = append(page.alerts, a)
		}
	}
	slices.SortFunc(page.alerts, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	page.next = rooms.next
	if len(page.alerts) > q.limit {
		page.alerts = page.alerts[:q.limit]
		page.next = page.alerts[q.limit-1].ID
	}
	if q.before == 0 {
		for _, a := range flags {
			if asked(a) {
				page.alerts = append(page.alerts, a)
			}
		}
		slices.SortStableFunc(page.alerts, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	}
	page.level, err = s.scopedLevel(ctx, st, p, ws, cubes, flags)
	return page, err
}

// scopedLevel is the worst level of all of a scoped principal's open
// alerts, whatever the page and the marks: of its sign-ins, the flags, and
// the rows of its rooms, which alone can be errors. Where alertPageReads
// ends a read of the rooms' rows, all of them its own, the level is warn
// at least.
func (s *Server) scopedLevel(ctx context.Context, st *store.Store, p *principal, ws []store.LogWindow, cubes map[int64]string, flags []logAlert) (string, error) {
	worst := 0
	signIns, err := s.scopedAlerts(ctx, st, p, 0)
	if err != nil {
		return "", err
	}
	for _, a := range slices.Concat(signIns, flags) {
		level, _ := store.ParseLevel(a.Level)
		worst = max(worst, level)
	}
	for _, level := range []int{store.LevelError, store.LevelWarn} {
		if len(cubes) == 0 || worst >= level {
			break
		}
		found, err := s.openRun(ctx, st, cubes, logQuery{windows: ws}, alertQuery{limit: 1}, func(line *event, _ bool) (logAlert, bool) {
			l, _ := store.ParseLevel(line.Level)
			return houseAlert(line), l >= level
		})
		if err != nil {
			return "", err
		}
		if len(found.alerts) > 0 {
			worst = level
		} else if found.next != 0 {
			worst = max(worst, store.LevelWarn)
		}
	}
	if worst < store.LevelWarn {
		return "", nil
	}
	return store.LevelName(worst), nil
}

// scopedByID is alertByID for a scoped principal: an alert that is not
// among its own is none, as an id that no alert has.
func (s *Server) scopedByID(ctx context.Context, st *store.Store, p *principal, id int64) (logAlert, bool, error) {
	none := logAlert{}
	ws, cubes, rts, err := s.scopedRooms(ctx, st, p)
	if err != nil {
		return none, false, err
	}
	row, found, err := st.OpenEvent(ctx, id)
	if err != nil {
		return none, false, fail(http.StatusInternalServerError, "%v", err)
	}
	if found && row.CubeID == 0 {
		mine, err := s.scopedSignIns(ctx, st, p)
		if err != nil {
			return none, false, err
		}
		lines := s.eventsOf(ctx, st, nil, []store.Event{row})
		if len(lines) == 0 || !mine(&lines[0]) {
			return none, false, nil
		}
		a := alertOf(&lines[0], lines[0].Level, "")
		a.Settle = true
		return a, true, nil
	}
	if len(cubes) == 0 {
		return none, false, nil
	}
	if found {
		in, err := s.openRun(ctx, st, cubes, logQuery{windows: ws}, alertQuery{after: id - 1, before: id + 1, limit: 1}, func(line *event, _ bool) (logAlert, bool) {
			return houseAlert(line), true
		})
		if err != nil || len(in.alerts) == 0 {
			return none, false, err
		}
		return in.alerts[0], true, nil
	}
	flags, err := s.windowFlags(ctx, st, ws, rts)
	if err != nil {
		return none, false, err
	}
	if i := slices.IndexFunc(flags, func(f logAlert) bool { return f.ID == id }); i >= 0 {
		return flags[i], true, nil
	}
	return none, false, nil
}

// alert is an alert as a scoped reader is told it: the line of a room by
// the rule of its stream and its names (row) and the alert's own serial and
// Cube from it; the failed sign-ins of its own account and of the users it
// made are told as they are but for the Cube and the names not allowed
// (own), as the lines of its own account are in the log.
func (r nameRule) alert(a logAlert) logAlert {
	a.CubeSerial = ""
	if a.line == nil {
		a.Serial = ""
		return a
	}
	var l event
	if ofName(a.line.Kind) {
		l = r.own(*a.line)
	} else {
		l = r.row(*a.line)
		a.Serial = l.Serial
	}
	a.line = &l
	return a
}
