// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The scope of a user (AP Apartments v1.4, Block 9, part 9a; Design
// summary "Scope", D42-A, D56-A, P4, Q1; docs/store.md section 6): the
// rooms a user may reach, or none of the limits at all. The server reads
// it from part 9b on; nothing here limits anything by itself.
//
//   - own(u) applies where u's role carries the guest flag, u holds a stay
//     row of any date (a removed apartment's too: fail closed), or u is
//     flagged scoped (D56-A, sticky: a purge or a restore that removes the
//     rows never unscopes). It holds the rooms of the apartments whose stay
//     holds now, read in the apartment's zone (D51-E), less the rooms that
//     are lost; no current stay is the empty set, which is still a scope.
//   - bound(u) applies where u was made by a scoped user (users.bound_by_maker,
//     P4): the maker's effective scope where the maker is scoped now, else
//     the copy in user_bounds (Q1), else the empty set. A chain of more than
//     MaxScopeDepth links, a cycle, and a maker that cannot be read are the
//     empty set, with a Warn.
//   - the effective scope is own ∩ bound where both apply, the one that
//     applies otherwise, and nil, unscoped, only where neither does.
//
// "Scoped" is "the scope is not nil": nothing reads len(Rooms) for it.
// The clock is the caller's now, never cached; the store's clock is
// Store.Now.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// MaxScopeDepth is the longest chain of makers a scope follows: a user, its
// maker, that maker's maker and so on up to this many links. A user made
// beyond it is refused (ErrScopeChainTooDeep); one found beyond it, from a
// restore, has the empty set.
const MaxScopeDepth = 8

// ErrScopeChainTooDeep is a user made by a scoped user whose chain of makers
// is MaxScopeDepth links long already: it would be born with the empty set.
var ErrScopeChainTooDeep = errors.New("store: the chain of makers is too deep")

// ScopeApartment is an apartment of a scope, with the rooms of the scope
// that it holds.
type ScopeApartment struct {
	UUID string
	Key  string
	Name string
	// TimeZone is the apartment's own zone, "" for none; Zone the zone in
	// use and ZoneName its name, "" for the system's (Store.zoneIn).
	TimeZone string
	Zone     *time.Location
	ZoneName string
	// Rooms are the room uuids of the scope that the apartment holds,
	// sorted; none for an apartment without rooms.
	Rooms []string
	// Units are the uuids of the apartment's units that are not lost,
	// sorted (AP HeatSource v1.3, Block 9). They are the apartment's, not
	// the scope's: what a user may reach by them is the server's to say.
	Units []string
}

// HoldsUnit reports whether the apartment, as the scope holds it, has the
// unit. A scope can keep an apartment that has units and no reachable room,
// for which the apartment routes answer 404: until it is decided whether
// such an apartment shows its units, a caller must also ask for a reachable
// room (len(a.Rooms) > 0).
func (a ScopeApartment) HoldsUnit(unitUUID string) bool {
	_, found := slices.BinarySearch(a.Units, unitUUID)
	return found
}

// Scope is what a user may reach: nil, in a *Scope, is the user without
// limits. A Scope that is not nil limits the user to its Rooms, which may be
// none.
type Scope struct {
	// Rooms are the uuids of the rooms the user may reach, sorted.
	Rooms []string
	// Apartments are the live apartments of the scope by key: those whose
	// stay holds now, with the rooms of the scope they hold; for a user
	// that is bounded, only those that hold one of its rooms.
	Apartments []ScopeApartment
	// Until is the next start or end of a stay after now, over the user's
	// own stays and its makers'; the zero time for none.
	Until time.Time
	// HasStays says that the user holds a stay row of any date.
	HasStays bool
}

// Reaches reports whether the scope holds the room; a nil scope, which has
// no limit, holds every room.
func (sc *Scope) Reaches(roomUUID string) bool {
	if sc == nil {
		return true
	}
	_, found := slices.BinarySearch(sc.Rooms, roomUUID)
	return found
}

// scopeRow is what a scope reads of a user.
type scopeRow struct {
	id      int64
	uuid    string
	maker   sql.NullInt64
	bound   bool
	scoped  bool
	removed bool
	guest   bool
}

// scopeRowOf reads the row of the user id, removed or not.
func scopeRowOf(ctx context.Context, q reader, id int64) (scopeRow, bool, error) {
	var r scopeRow
	err := q.QueryRowContext(ctx, `SELECT u.id, u.uuid, u.invited_by, u.bound_by_maker, u.scoped, u.deleted_at IS NOT NULL, r.guest
		FROM users u JOIN roles r ON r.id = u.role_id WHERE u.id = ?`, id).Scan(&r.id, &r.uuid, &r.maker, &r.bound, &r.scoped, &r.removed, &r.guest)
	if errors.Is(err, sql.ErrNoRows) {
		return scopeRow{}, false, nil
	}
	if err != nil {
		return scopeRow{}, false, fmt.Errorf("store: scope: user %d: %w", id, err)
	}
	return r, true, nil
}

// hasStayRow reports whether the user uuid holds a stay row that is not
// deleted, of any date, in any apartment, a removed one included.
func hasStayRow(ctx context.Context, q reader, userUUID string) (bool, error) {
	var has bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM apartment_users WHERE user_uuid = ? AND deleted_at IS NULL)`, userUUID).Scan(&has); err != nil {
		return false, fmt.Errorf("store: scope: %w", err)
	}
	return has, nil
}

// scopes reports whether the user has a scope at all: the effective scope
// is not nil exactly where its own scope or its bound applies.
func (r scopeRow) scopes(ctx context.Context, q reader) (bool, error) {
	if r.guest || r.scoped || r.bound {
		return true, nil
	}
	return hasStayRow(ctx, q, r.uuid)
}

// scoping reads the reader a scope is read in: a transaction, so that the
// rows of one scope are one moment's, unless the store is read-only.
func (s *Store) scoping(ctx context.Context) (reader, func(), error) {
	if s.readOnly {
		return s.db, func() {}, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("store: scope: %w", err)
	}
	return tx, func() { tx.Rollback() }, nil
}

// ScopeOf is the effective scope of the user at now, nil where the user has
// none. It reads the user's flags, its role's guest flag, its stays and its
// makers' as the store holds them, not as the User it is given holds them,
// and caches nothing. A user that is removed has the empty set. An
// integration's user is the caller's to resolve (its linked user's scope).
func (s *Store) ScopeOf(ctx context.Context, user User, now time.Time) (*Scope, error) {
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
	if row.removed {
		return &Scope{Rooms: []string{}, Apartments: []ScopeApartment{}}, nil
	}
	return s.scopeOf(ctx, q, row, now, 0, map[int64]bool{})
}

// scopeOf is the effective scope of a user that is not removed, the user a
// depth of links from the one asked for; seen holds the users of the chain.
func (s *Store) scopeOf(ctx context.Context, q reader, row scopeRow, now time.Time, depth int, seen map[int64]bool) (*Scope, error) {
	seen[row.id] = true
	own, err := s.ownScope(ctx, q, row, now)
	if err != nil {
		return nil, err
	}
	var bound *Scope
	if row.bound {
		if bound, err = s.boundScope(ctx, q, row, now, depth, seen); err != nil {
			return nil, err
		}
	}
	return narrow(own, bound), nil
}

// ownScope is own(u), nil where it does not apply.
func (s *Store) ownScope(ctx context.Context, q reader, row scopeRow, now time.Time) (*Scope, error) {
	has, err := hasStayRow(ctx, q, row.uuid)
	if err != nil {
		return nil, err
	}
	if !has && !row.guest && !row.scoped {
		return nil, nil
	}
	sc := &Scope{Rooms: []string{}, Apartments: []ScopeApartment{}, HasStays: has}
	if !has {
		return sc, nil
	}
	stays, err := s.apartmentStays(ctx, q, `s.user_uuid = ? AND a.deleted_at IS NULL`, row.uuid)
	if err != nil {
		return nil, err
	}
	current := map[string]bool{}
	for _, st := range stays {
		lo, hi := st.Window()
		for _, at := range []time.Time{lo, hi} {
			// the open ends are no events; an event is strictly after now
			if at.Equal(farPast) || at.Equal(farFuture) || !at.After(now) {
				continue
			}
			if sc.Until.IsZero() || at.Before(sc.Until) {
				sc.Until = at
			}
		}
		if st.StateAt(now) == StayCurrent {
			current[st.ApartmentUUID] = true
		}
	}
	for uuid := range current {
		a, err := s.scopeApartment(ctx, q, uuid)
		if err != nil {
			return nil, err
		}
		sc.Apartments = append(sc.Apartments, a)
		sc.Rooms = append(sc.Rooms, a.Rooms...)
	}
	sortScope(sc)
	return sc, nil
}

// scopeApartment reads the live apartment uuid with its rooms that are not
// lost.
func (s *Store) scopeApartment(ctx context.Context, q reader, uuid string) (ScopeApartment, error) {
	var a ScopeApartment
	var id int64
	if err := q.QueryRowContext(ctx, `SELECT id, key, name, time_zone FROM apartments WHERE uuid = ? AND deleted_at IS NULL`, uuid).Scan(&id, &a.Key, &a.Name, &a.TimeZone); err != nil {
		return ScopeApartment{}, fmt.Errorf("store: scope: apartment %s: %w", uuid, err)
	}
	a.UUID = uuid
	a.Zone, a.ZoneName, _ = s.zoneIn(ctx, q, a.TimeZone)
	rows, err := q.QueryContext(ctx, `SELECT ar.room_uuid FROM apartment_rooms ar
		JOIN rooms r ON r.uuid = ar.room_uuid AND r.deleted_at IS NULL
		JOIN cubes c ON c.id = r.cube_id AND c.deleted_at IS NULL
		WHERE ar.apartment_id = ?`, id)
	if err != nil {
		return ScopeApartment{}, fmt.Errorf("store: scope: apartment %s: %w", a.Key, err)
	}
	defer rows.Close()
	a.Rooms = []string{}
	for rows.Next() {
		var room string
		if err := rows.Scan(&room); err != nil {
			return ScopeApartment{}, fmt.Errorf("store: scope: apartment %s: %w", a.Key, err)
		}
		a.Rooms = append(a.Rooms, room)
	}
	if err := rows.Err(); err != nil {
		return ScopeApartment{}, fmt.Errorf("store: scope: apartment %s: %w", a.Key, err)
	}
	slices.Sort(a.Rooms)
	if a.Units, err = scopeUnits(ctx, q, id); err != nil {
		return ScopeApartment{}, fmt.Errorf("store: scope: apartment %s: %w", a.Key, err)
	}
	return a, nil
}

// scopeUnits are the uuids of the units of the apartment id that are not
// lost, sorted.
func scopeUnits(ctx context.Context, q queryRows, id int64) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT au.unit_uuid FROM apartment_units au`+unitHeld+`
		WHERE au.apartment_id = ? AND au.deleted_at IS NULL AND g.id IS NOT NULL ORDER BY au.unit_uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var unit string
		if err := rows.Scan(&unit); err != nil {
			return nil, err
		}
		out = append(out, unit)
	}
	return out, rows.Err()
}

// boundScope is bound(u) of a user flagged bound_by_maker: never nil.
func (s *Store) boundScope(ctx context.Context, q reader, row scopeRow, now time.Time, depth int, seen map[int64]bool) (*Scope, error) {
	cut := func(why string) *Scope {
		s.scopeCut(row.id, why)
		return &Scope{Rooms: []string{}, Apartments: []ScopeApartment{}}
	}
	if !row.maker.Valid {
		return cut("no maker is recorded"), nil
	}
	if depth >= MaxScopeDepth {
		return cut("the chain of makers is deeper than the cap"), nil
	}
	if seen[row.maker.Int64] {
		return cut("the chain of makers is a cycle"), nil
	}
	maker, ok, err := scopeRowOf(ctx, q, row.maker.Int64)
	if err != nil {
		return nil, err
	}
	if !ok {
		return cut("the maker's row cannot be read"), nil
	}
	if !maker.removed {
		m, err := s.scopeOf(ctx, q, maker, now, depth+1, seen)
		if err != nil {
			return nil, err
		}
		if m != nil {
			return m, nil
		}
	}
	return s.copiedScope(ctx, q, row.id)
}

// scopeCut says once per user and cause that a chain was cut to the empty
// set.
func (s *Store) scopeCut(id int64, why string) {
	if _, seen := s.scopeWarned.LoadOrStore(fmt.Sprintf("%d %s", id, why), true); !seen {
		s.log.Warn("store: a user's scope chain is cut, the empty set applies", "user", id, "why", why)
	}
}

// copiedScope is the copy of the maker's last scope in user_bounds (Q1),
// without the rooms that no live room answers to; no rows is the empty set.
// It holds no units (AP HeatSource v1.3, Block 9): the copy records none, and
// those the apartments hold now may be ones the maker never had.
func (s *Store) copiedScope(ctx context.Context, q reader, userID int64) (*Scope, error) {
	rows, err := q.QueryContext(ctx, `SELECT b.room_uuid FROM user_bounds b
		JOIN rooms r ON r.uuid = b.room_uuid AND r.deleted_at IS NULL
		JOIN cubes c ON c.id = r.cube_id AND c.deleted_at IS NULL
		WHERE b.user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	sc := &Scope{Rooms: []string{}, Apartments: []ScopeApartment{}}
	for rows.Next() {
		var room string
		if err := rows.Scan(&room); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: scope: %w", err)
		}
		sc.Rooms = append(sc.Rooms, room)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	slices.Sort(sc.Rooms)
	held, err := s.apartmentsHolding(ctx, q, sc.Rooms)
	if err != nil {
		return nil, err
	}
	sc.Apartments = held
	return sc, nil
}

// apartmentsHolding lists the live apartments that hold any of the rooms,
// each with those it holds, by key, and with no units: it reads for a copy
// (copiedScope).
func (s *Store) apartmentsHolding(ctx context.Context, q reader, rooms []string) ([]ScopeApartment, error) {
	if len(rooms) == 0 {
		return []ScopeApartment{}, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT a.uuid, a.key, a.name, a.time_zone, ar.room_uuid FROM apartment_rooms ar
		JOIN apartments a ON a.id = ar.apartment_id AND a.deleted_at IS NULL ORDER BY a.key`)
	if err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	out := []ScopeApartment{}
	index := map[string]int{}
	for rows.Next() {
		var a ScopeApartment
		var room string
		if err := rows.Scan(&a.UUID, &a.Key, &a.Name, &a.TimeZone, &room); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: scope: %w", err)
		}
		if _, in := slices.BinarySearch(rooms, room); !in {
			continue
		}
		i, ok := index[a.UUID]
		if !ok {
			i = len(out)
			index[a.UUID] = i
			a.Rooms, a.Units = []string{}, []string{}
			out = append(out, a)
		}
		out[i].Rooms = append(out[i].Rooms, room)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	for i := range out {
		slices.Sort(out[i].Rooms)
		out[i].Zone, out[i].ZoneName, _ = s.zoneIn(ctx, q, out[i].TimeZone)
	}
	return out, nil
}

// narrow is the effective scope of its two parts: own ∩ bound where both
// apply, the one that applies otherwise, nil where neither does. Of an
// intersection, the apartments are those that hold a room of it, with
// those rooms; a user with its own stays alone keeps an apartment that
// holds no rooms. Where both apply, an apartment keeps of its units those
// that an apartment of the bound holds, whichever, of those that hold a
// room of the intersection.
func narrow(own, bound *Scope) *Scope {
	switch {
	case own == nil && bound == nil:
		return nil
	case bound == nil:
		return own
	}
	out := &Scope{Rooms: []string{}, Apartments: []ScopeApartment{}, Until: bound.Until}
	if own != nil {
		out.HasStays = own.HasStays
		if !own.Until.IsZero() && (out.Until.IsZero() || own.Until.Before(out.Until)) {
			out.Until = own.Until
		}
	}
	keep := bound.Rooms
	if own != nil {
		keep = intersection(own.Rooms, bound.Rooms)
	}
	out.Rooms = keep
	from := bound.Apartments
	var units []string // the bound's, where both apply
	if own != nil {
		from = own.Apartments
		for _, a := range bound.Apartments {
			if len(intersection(a.Rooms, keep)) > 0 {
				units = append(units, a.Units...)
			}
		}
		slices.Sort(units)
	}
	for _, a := range from {
		a.Rooms = intersection(a.Rooms, keep)
		if len(a.Rooms) == 0 {
			continue
		}
		if own != nil {
			a.Units = intersection(a.Units, units)
		}
		out.Apartments = append(out.Apartments, a)
	}
	return out
}

// NarrowScopes is the scope a call is held to by two scopes at once: the
// intersection of those that are not nil (narrow, the same as an own scope
// and its bound), nil only where both are. The server folds a call through
// an integration's chain with it.
func NarrowScopes(a, b *Scope) *Scope {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return narrow(a, b)
}

// intersection is the uuids both lists hold, in the order of the first; the
// second is sorted.
func intersection(a, b []string) []string {
	out := []string{}
	for _, r := range a {
		if _, in := slices.BinarySearch(b, r); in {
			out = append(out, r)
		}
	}
	return out
}

// sortScope sorts a scope's rooms and apartments, the rooms without
// repeats (a room that two apartments hold).
func sortScope(sc *Scope) {
	slices.Sort(sc.Rooms)
	sc.Rooms = slices.Compact(sc.Rooms)
	slices.SortFunc(sc.Apartments, func(a, b ScopeApartment) int { return strings.Compare(a.Key, b.Key) })
}

// boundOnMake says whether a user made by the user by is bound by it (P4):
// where by's scope is not nil now. A maker whose own chain is MaxScopeDepth
// links long refuses the new user (ErrScopeChainTooDeep, which also covers
// a chain that cannot be followed: a cycle, a maker row that is missing), and
// a maker that is removed refuses it (ErrNoUser).
func (s *Store) boundOnMake(ctx context.Context, q reader, by int64) (bool, error) {
	if by == 0 {
		return false, nil
	}
	row, ok, err := scopeRowOf(ctx, q, by)
	if err != nil || !ok {
		return false, err
	}
	if row.removed {
		// a removed maker makes no one
		return false, fmt.Errorf("%w: the maker %d is removed", ErrNoUser, by)
	}
	scoped, err := row.scopes(ctx, q)
	if err != nil || !scoped {
		return false, err
	}
	// the links above the maker, counted as the scope reads them: a link
	// to a removed maker counts, and nothing beyond it, which reads its copy
	links, seen := 0, map[int64]bool{row.id: true}
	for cur := row; cur.bound; {
		if !cur.maker.Valid || seen[cur.maker.Int64] {
			// a chain that cannot be followed is cut at read, as too deep
			return false, fmt.Errorf("%w: a chain that cannot be followed", ErrScopeChainTooDeep)
		}
		seen[cur.maker.Int64] = true
		next, ok, err := scopeRowOf(ctx, q, cur.maker.Int64)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, fmt.Errorf("%w: a maker cannot be read", ErrScopeChainTooDeep)
		}
		links++
		if next.removed {
			break
		}
		cur = next
	}
	if links >= MaxScopeDepth {
		return false, fmt.Errorf("%w: %d links", ErrScopeChainTooDeep, links)
	}
	return true, nil
}

// boundUsers lists the users a maker bounds that are not removed: those it
// made while it was scoped.
func boundUsers(ctx context.Context, q reader, makerID int64) ([]int64, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM users WHERE invited_by = ? AND bound_by_maker = 1 AND deleted_at IS NULL`, makerID)
	if err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: scope: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: scope: %w", err)
	}
	return ids, nil
}

// copyBounds writes the maker's last scope into user_bounds for each user it
// bounds (Q1), in the transaction of the write that ended the maker's scope.
// An empty set writes no rows, as no copy at all means the empty set.
func (s *Store) copyBounds(ctx context.Context, tx *sql.Tx, users []int64, last *Scope) error {
	now := s.nowText()
	for _, id := range users {
		if _, err := tx.ExecContext(ctx, `DELETE FROM user_bounds WHERE user_id = ?`, id); err != nil {
			return fmt.Errorf("store: scope: %w", err)
		}
		for _, room := range last.Rooms {
			if _, err := tx.ExecContext(ctx, `INSERT INTO user_bounds (user_id, room_uuid, created_at) VALUES (?, ?, ?)`, id, room, now); err != nil {
				return fmt.Errorf("store: scope: %w", err)
			}
		}
	}
	return nil
}

// keepBounds runs change, which may end the scope of the user id, and, where
// it did (the user had a scope before and none after), writes the copy of
// its last scope for the users it bounds (Q1), all in tx. A write that
// leaves the user scoped, a stay row deleted under the sticky flag among
// them, writes no copy: the users it bounds follow its scope, which is
// then the empty set; nor does the clock.
func (s *Store) keepBounds(ctx context.Context, tx *sql.Tx, id int64, change func() error) error {
	users, err := boundUsers(ctx, tx, id)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		return change()
	}
	row, ok, err := scopeRowOf(ctx, tx, id)
	if err != nil {
		return err
	}
	var before *Scope
	if ok && !row.removed {
		if before, err = s.scopeOf(ctx, tx, row, s.now(), 0, map[int64]bool{}); err != nil {
			return err
		}
	}
	if err := change(); err != nil {
		return err
	}
	if before == nil {
		return nil
	}
	if row, ok, err = scopeRowOf(ctx, tx, id); err != nil {
		return err
	}
	if ok && !row.removed {
		after, err := s.scopeOf(ctx, tx, row, s.now(), 0, map[int64]bool{})
		if err != nil || after != nil {
			return err
		}
	}
	return s.copyBounds(ctx, tx, users, before)
}

// ClearBound clears users.bound_by_maker of the user and deletes its copy of a
// maker's scope (user_bounds), in one transaction (P4, Q1): the user is bound
// by no maker any more, so its own scope alone applies, and it is unscoped
// where it has none. Where that ends the user's scope, the users it bounds get
// the copy of its last one, as ClearScoped has it (keepBounds). The server
// reserves it for an unscoped holder of users. A user that is not bound is no
// change.
//
// may, where not nil, is asked of the user as the write's transaction reads it,
// and writes nothing where it refuses: the user may have changed since the
// caller judged it. It runs inside the transaction, so it reads nothing from
// the store.
func (s *Store) ClearBound(ctx context.Context, name string, by int64, may func(User) error) (User, error) {
	if err := s.writable(); err != nil {
		return User{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", name, err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, name)
	if err != nil {
		return User{}, err
	}
	if !ok {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	if may != nil {
		if err := may(u); err != nil {
			return User{}, err
		}
	}
	if u.BoundByMaker {
		err = s.keepBounds(ctx, tx, u.ID, func() error {
			if _, err := tx.ExecContext(ctx, `UPDATE users SET bound_by_maker = 0, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
				s.nowText(), nullID(by), s.nodeID, u.ID); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `DELETE FROM user_bounds WHERE user_id = ?`, u.ID)
			return err
		})
		if err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	out, _, err := s.User(ctx, u.Name)
	return out, err
}

// ClearScoped clears the sticky flag of the user (D56-A): its own scope then
// applies again only where its role carries the guest flag or it holds a
// stay row. It is the one way the flag goes. The server reserves it for an
// unscoped holder of users. Where it leaves the user without a scope, the
// users it bounds get the copy of its last one (Q1).
// may is asked as ClearBound asks it.
func (s *Store) ClearScoped(ctx context.Context, name string, by int64, may func(User) error) (User, error) {
	if err := s.writable(); err != nil {
		return User{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", name, err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, name)
	if err != nil {
		return User{}, err
	}
	if !ok {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	if may != nil {
		if err := may(u); err != nil {
			return User{}, err
		}
	}
	if u.Scoped {
		err = s.keepBounds(ctx, tx, u.ID, func() error {
			_, err := tx.ExecContext(ctx, `UPDATE users SET scoped = 0, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
				s.nowText(), nullID(by), s.nodeID, u.ID)
			return err
		})
		if err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	out, _, err := s.User(ctx, u.Name)
	return out, err
}
