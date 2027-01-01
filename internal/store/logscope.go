// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The log a scoped user reads (AP Apartments v1.5, Block 12; D51-E, D41-A,
// D43-A; docs/store.md section 6): the rows of the rooms of its scope that
// were written inside one of its own stays.
//
//   - A window is a stay's [starts_local, ends_local), read in the
//     apartment's zone as it is when the check is made (Stay.Window: a
//     skipped local time is the instant after the gap, a repeated one its
//     first occurrence), never earlier than its row's creation (a stay with
//     no start, or one in the past, does not read the guests before it) nor
//     than the moment the apartment took the room in; one without an end
//     runs on.
//   - A room's windows are the union over the user's stays in the
//     apartments that hold the room, so a membership made in advance, or
//     the gap between two stays, shows no row of another guest.
//   - A user bound by its maker alone has no stay: its window is its own
//     creation on, cut by the maker's windows of the room, as its scope is
//     the maker's. Where the maker's scope is a copy (user_bounds) or
//     nothing, no window is known, and no row is shown: it fails closed.
//   - The windows are applied by the query that reads the log
//     (EventQuery.Windows), not by a filter over a whole read: a page is
//     the newest rows that pass, whatever lies between them.
//
// A device's rows are read by their life (R4, S3 of the Analysis):
// log.device_id is resolved through devices.merged_into, one step, and a
// row written between a move's radio writes and the new life it starts
// carries the old life and the new room; it is no row of a scoped reader.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// LogWindow is a span of time in which the rows of a room, by its row id
// (rooms.id), may be read: From at or before the row's time and To after
// it; the zero time for an open end.
type LogWindow struct {
	RoomID int64
	CubeID int64
	From   time.Time
	To     time.Time
}

// span is a half-open interval of instants, farPast and farFuture for the
// open ends.
type span struct{ lo, hi time.Time }

// LogWindows are the windows of the user in which the log rows of rooms (by
// uuid) may be read at now: nil for a room with no window. A user that has
// no scope of its own (neither stays, nor the guest flag, nor a bound) is
// open on every room asked for: the caller's scope narrows it (an
// integration's key).
func (s *Store) LogWindows(ctx context.Context, user User, now time.Time, rooms []string) ([]LogWindow, error) {
	if len(rooms) == 0 {
		return []LogWindow{}, nil
	}
	// read before the scoping transaction: the store has one connection
	keep, err := s.LogKeepDays(ctx)
	if err != nil {
		return nil, err
	}
	var cutoff time.Time
	if keep > 0 {
		cutoff = now.AddDate(0, 0, -(keep + 1))
	}
	q, done, err := s.scoping(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	row, ok, err := scopeRowOf(ctx, q, user.ID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrNoUser, user.ID)
	}
	by, scoped := map[string][]span(nil), true // a user that is removed has no window
	if !row.removed {
		if by, scoped, err = s.windowsOf(ctx, q, row, now, 0, map[int64]bool{}); err != nil {
			return nil, err
		}
	}
	// What the log no longer keeps is no window: a span that ended before
	// the retention (log.keep_days, a day more for the daily prune) is left
	// out, and one that began before it begins at it, so that the windows
	// of a guest of many stays stay few.
	out := []LogWindow{}
	for _, uuid := range slices.Sorted(slices.Values(rooms)) {
		spans := []span{{farPast, farFuture}}
		if scoped {
			spans = unionSpans(by[uuid])
		}
		if !cutoff.IsZero() {
			spans = clipSpans(spans, cutoff)
		}
		if len(spans) == 0 {
			continue
		}
		var room, cube int64
		err := q.QueryRowContext(ctx, `SELECT r.id, r.cube_id FROM rooms r JOIN cubes c ON c.id = r.cube_id AND c.deleted_at IS NULL
			WHERE r.uuid = ? AND r.deleted_at IS NULL`, uuid).Scan(&room, &cube)
		if err != nil {
			continue // a room that no live room answers to has no rows to read
		}
		for _, sp := range spans {
			w := LogWindow{RoomID: room, CubeID: cube}
			if !sp.lo.Equal(farPast) {
				w.From = sp.lo
			}
			if !sp.hi.Equal(farFuture) {
				w.To = sp.hi
			}
			out = append(out, w)
		}
	}
	return out, nil
}

// windowsOf are the windows of a user that is not removed, by room uuid,
// and whether the user has any limit at all (false: none, as scopeOf's nil).
func (s *Store) windowsOf(ctx context.Context, q reader, row scopeRow, now time.Time, depth int, seen map[int64]bool) (map[string][]span, bool, error) {
	seen[row.id] = true
	own, ownApplies, err := s.ownWindows(ctx, q, row)
	if err != nil {
		return nil, false, err
	}
	if !row.bound {
		return own, ownApplies, nil
	}
	bound, err := s.boundWindows(ctx, q, row, now, depth, seen)
	if err != nil {
		return nil, false, err
	}
	if !ownApplies {
		return bound, true, nil
	}
	// own and bound: the user's own windows, of the rooms the bound has
	out := map[string][]span{}
	for room, spans := range own {
		if _, in := bound[room]; in {
			out[room] = spans
		}
	}
	return out, true, nil
}

// ownWindows are the windows of the user's own stays in the live
// apartments, by the uuid of each room the apartment holds that is not
// lost; applies is false where own(u) does not apply (scope.go).
func (s *Store) ownWindows(ctx context.Context, q reader, row scopeRow) (map[string][]span, bool, error) {
	has, err := hasStayRow(ctx, q, row.uuid)
	if err != nil {
		return nil, false, err
	}
	if !has && !row.guest && !row.scoped {
		return nil, false, nil
	}
	out := map[string][]span{}
	if !has {
		return out, true, nil
	}
	stays, err := s.apartmentStays(ctx, q, `s.user_uuid = ? AND a.deleted_at IS NULL`, row.uuid)
	if err != nil {
		return nil, false, err
	}
	held := map[string][]string{}
	roomsAdded := map[string]map[string]time.Time{}
	for _, st := range stays {
		rooms, ok := held[st.ApartmentUUID]
		if !ok {
			a, err := s.scopeApartment(ctx, q, st.ApartmentUUID)
			if err != nil {
				return nil, false, err
			}
			rooms = a.Rooms
			held[st.ApartmentUUID] = rooms
		}
		if st.CreatedAt.IsZero() {
			continue // a creation time that does not read opens nothing
		}
		lo, hi := st.Window()
		// A stay reads from the moment it was written at the earliest,
		// whatever its start says (no start, or one in the past): the
		// rows of the guest before it are not its own (AP Apartments
		// v1.5, Block 12, D64-A).
		if lo.Before(st.CreatedAt) {
			lo = st.CreatedAt
		}
		added, ok := roomsAdded[st.ApartmentUUID]
		if !ok {
			if added, err = s.roomsAddedAt(ctx, q, st.ApartmentUUID); err != nil {
				return nil, false, err
			}
			roomsAdded[st.ApartmentUUID] = added
		}
		for _, room := range rooms {
			from := lo
			// ... and a room reads from the moment the apartment took
			// it in: a stay of the apartment before that was not a stay
			// of the room, whose rows are another apartment's guests'.
			t, known := added[room]
			if !known {
				t = farFuture // the room is held by uuid; not found: nothing
			}
			if t.After(from) {
				from = t
			}
			if from.Before(hi) {
				out[room] = append(out[room], span{from, hi})
			}
		}
	}
	return out, true, nil
}

// roomsAddedAt is when the apartment took each of its rooms in
// (apartment_rooms.created_at), by room uuid. A time that does not parse
// is the far future: that room has no window (fail closed).
func (s *Store) roomsAddedAt(ctx context.Context, q reader, apartment string) (map[string]time.Time, error) {
	rows, err := q.QueryContext(ctx, `SELECT ar.room_uuid, ar.created_at FROM apartment_rooms ar
		JOIN apartments a ON a.id = ar.apartment_id WHERE a.uuid = ?`, apartment)
	if err != nil {
		return nil, fmt.Errorf("store: log windows: rooms of %s: %w", apartment, err)
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var room, at string
		if err := rows.Scan(&room, &at); err != nil {
			return nil, fmt.Errorf("store: log windows: rooms of %s: %w", apartment, err)
		}
		t, ok := parseTimeText(at)
		if !ok {
			t = farFuture
		}
		out[room] = t
	}
	return out, rows.Err()
}

// boundWindows are the windows of a user bound by its maker: from its own
// creation on, cut by the maker's windows of each room. A maker whose scope
// is not live (a copy, removed, cut) gives none.
func (s *Store) boundWindows(ctx context.Context, q reader, row scopeRow, now time.Time, depth int, seen map[int64]bool) (map[string][]span, error) {
	none := map[string][]span{}
	if !row.maker.Valid || depth >= MaxScopeDepth || seen[row.maker.Int64] {
		return none, nil
	}
	maker, ok, err := scopeRowOf(ctx, q, row.maker.Int64)
	if err != nil {
		return nil, err
	}
	if !ok || maker.removed {
		return none, nil
	}
	var created string
	if err := q.QueryRowContext(ctx, `SELECT created_at FROM users WHERE id = ?`, row.id).Scan(&created); err != nil {
		return nil, fmt.Errorf("store: log windows: user %d: %w", row.id, err)
	}
	from, ok := parseTimeText(created)
	if !ok {
		return none, nil // a creation time that does not read opens nothing
	}
	by, scoped, err := s.windowsOf(ctx, q, maker, now, depth+1, seen)
	if err != nil {
		return nil, err
	}
	if !scoped {
		return none, nil // the maker has no scope now: the copy applies, and holds no windows
	}
	out := map[string][]span{}
	for room, spans := range by {
		for _, sp := range spans {
			lo, hi := sp.lo, sp.hi
			if from.After(lo) {
				lo = from
			}
			if lo.Before(hi) {
				out[room] = append(out[room], span{lo, hi})
			}
		}
	}
	return out, nil
}

// parseTimeText reads a time the store wrote; ok is false for text that
// does not read, which a caller takes to open nothing.
func parseTimeText(v string) (time.Time, bool) {
	t, err := time.Parse(timeLayout, v)
	return t, err == nil
}

// clipSpans are the spans from cutoff on: those that end at or before it
// are dropped, the others begin at it at the earliest.
func clipSpans(spans []span, cutoff time.Time) []span {
	var out []span
	for _, sp := range spans {
		if !sp.hi.After(cutoff) {
			continue
		}
		if sp.lo.Before(cutoff) {
			sp.lo = cutoff
		}
		out = append(out, sp)
	}
	return out
}

// unionSpans are the spans merged: sorted, overlapping or touching ones
// joined, empty ones dropped.
func unionSpans(spans []span) []span {
	spans = slices.DeleteFunc(slices.Clone(spans), func(sp span) bool { return !sp.lo.Before(sp.hi) })
	slices.SortFunc(spans, func(a, b span) int { return a.lo.Compare(b.lo) })
	var out []span
	for _, sp := range spans {
		if n := len(out); n > 0 && !sp.lo.After(out[n-1].hi) {
			if sp.hi.After(out[n-1].hi) {
				out[n-1].hi = sp.hi
			}
			continue
		}
		out = append(out, sp)
	}
	return out
}

// windowTerm is the term of an events query that holds a row to the
// windows of its Cube (EventQuery.Windows), with its arguments: the row's
// room (effectiveRoom) is one of those of a window and its time lies in
// that window. A line that counts further ones (summary.more) is in none:
// it counts by device and key, over failures that may be older than the
// window, and its first line stands for it. The windows are one JSON argument read by json_each, so
// that their number is no depth of the expression and no count of
// arguments; the term is a filter, never a range of an index, so that the
// page keeps the index and the id order of its own terms.
func windowTerm(windows []LogWindow) (string, []any) {
	if len(windows) == 0 {
		return "0", nil // no window: no row
	}
	rooms := make([]int64, 0, len(windows))
	spans := make([][3]any, 0, len(windows))
	seen := map[int64]bool{}
	for _, w := range windows {
		from, to := "", windowFarEnd
		if !w.From.IsZero() {
			from = formatTime(w.From)
		}
		if !w.To.IsZero() {
			to = formatTime(w.To)
		}
		spans = append(spans, [3]any{w.RoomID, from, to})
		if !seen[w.RoomID] {
			seen[w.RoomID] = true
			rooms = append(rooms, w.RoomID)
		}
	}
	rj, _ := json.Marshal(rooms)
	sj, _ := json.Marshal(spans)
	term := "(" + effectiveRoom + ` IN (SELECT value FROM json_each(?)) AND EXISTS (SELECT 1 FROM json_each(?) w
		WHERE json_extract(w.value, '$[0]') = ` + effectiveRoom + ` AND log.time >= json_extract(w.value, '$[1]') AND log.time < json_extract(w.value, '$[2]'))
		AND json_extract(log.data, '$.summary.more') IS NULL)`
	return term, []any{string(rj), string(sj)}
}

// windowFarEnd is the text of a time after every row, the open end of a
// window.
const windowFarEnd = "9999-12-31T23:59:59.999Z"

// effectiveRoom is the room a row is read by (S3). Rows are read by their
// room, but a row written between a move's radio writes and the new life
// it starts (NewLifeOnMove) carries the life that ends and the room it goes
// to; it belongs to the ended life, and so to the room NewLifeOnMove wrote
// back to it, the one it left. The row's life is found through merged_into
// (R4). A row is such a one where its life ended at or after it, in
// another room than the row's, while the life that follows began, at that
// end, in the row's room. Any other row is read by its room.
const effectiveRoom = `coalesce(CASE WHEN log.device_id IS NULL THEN NULL ELSE (SELECT l.room_id FROM devices l
	WHERE l.id = coalesce((SELECT p.merged_into FROM devices p WHERE p.id = log.device_id), log.device_id)
		AND l.ended_at IS NOT NULL AND l.room_id IS NOT NULL AND log.time >= l.started_at AND log.time <= l.ended_at
		AND l.room_id IS NOT log.room_id
		AND EXISTS (SELECT 1 FROM devices n WHERE n.cube_id = l.cube_id AND n.device_key = l.device_key
			AND n.started_at = l.ended_at AND n.room_id IS log.room_id)) END, log.room_id)`

// windowsOfCube are the windows of one Cube, nil-safe: none for a Cube
// they do not name (the server's 0 included).
func windowsOfCube(windows []LogWindow, cube int64) []LogWindow {
	var out []LogWindow
	for _, w := range windows {
		if w.CubeID == cube {
			out = append(out, w)
		}
	}
	return out
}

// windowsBounds are the earliest start and the latest end of the windows,
// the zero time where one is open: the page's own bounds, which eventsQuery
// turns into id bounds as it does Since and Before.
func windowsBounds(windows []LogWindow) (from, to time.Time) {
	if len(windows) == 0 {
		return
	}
	openFrom, openTo := false, false
	for i, w := range windows {
		if w.From.IsZero() {
			openFrom = true
		} else if i == 0 || from.IsZero() || w.From.Before(from) {
			from = w.From
		}
		if w.To.IsZero() {
			openTo = true
		} else if w.To.After(to) {
			to = w.To
		}
	}
	if openFrom {
		from = time.Time{}
	}
	if openTo {
		to = time.Time{}
	}
	return
}

// LogWindowsCubes are the Cubes of the windows, sorted.
func LogWindowsCubes(windows []LogWindow) []int64 {
	var out []int64
	for _, w := range windows {
		out = append(out, w.CubeID)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// EventsInWindows is the subset of ids that are rows of the log the
// windows let through (EventQuery.Windows): those of a room in its window,
// the audit's included, in no order. The device flags' alerts are asked
// by it, each by the line that set the flag.
func (s *Store) EventsInWindows(ctx context.Context, ids []int64, windows []LogWindow) (map[int64]bool, error) {
	out := map[int64]bool{}
	if len(ids) == 0 || len(windows) == 0 {
		return out, nil
	}
	term, args := windowTerm(windows)
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	all := make([]any, 0, len(ids)+len(args))
	for _, id := range ids {
		all = append(all, id)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM log WHERE id IN (`+marks+`) AND `+term, append(all, args...)...)
	if err != nil {
		return nil, fmt.Errorf("store: events in windows: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: events in windows: %w", err)
		}
		out[id] = true
	}
	return out, rows.Err()
}
