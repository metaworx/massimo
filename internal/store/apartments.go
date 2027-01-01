// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Apartments (AP Apartments v1.4, Block 4; docs/store.md section 5,
// migration 0402): an apartment is a name and a short key with the rooms
// that belong to it and the users that stay in it, each stay one row with
// its dates (D41-A, D43-A). The rooms and the users are held by uuid, not
// by a foreign key, since they are in other restore scopes; the store
// checks them on write, and a room or a user gone since is shown as lost
// where the apartment is read.
//
// The range of a stay is half-open, starts_local <= t < ends_local, over
// local date-times without a zone, to the minute (D51-E): both NULL is
// always, a start only an open end, an end only runs from the row's
// creation, as the apartment's local time, until then. Two stays of one
// user in one apartment may not overlap, compared as those local texts in
// the writing transaction (one apartment, one zone); one that begins where
// another ends does not overlap. Every other check, the state of a stay,
// that an end is after now, turns the local date-times into instants by
// the apartment's zone as it is at that moment (LocalInstant) and compares
// them with the store's clock: a change of the zone keeps each stay's
// local times and moves their instants. The apartment's zone is its own
// field, else the setting server.time_zone, else the system's. Ending a
// current stay sets its end to the apartment's local now, a coming stay is
// deleted, a past one stays and only a purge deletes it. A row deleted is
// a tombstone, as every replicated row.
//
// Who may be put into an apartment, and from when the scope it gives
// holds, are the server's rules (Block 12's guard); this file keeps the
// rows.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The refusals of the apartments.
var (
	// ErrNoApartment is an apartment, by key or uuid, with no live row.
	ErrNoApartment = errors.New("store: no such apartment")
	// ErrApartmentExists is a key a live apartment holds already.
	ErrApartmentExists = errors.New("store: apartment exists")
	// ErrBadApartment is a key or a name the store refuses.
	ErrBadApartment = errors.New("store: bad apartment")
	// ErrApartmentRoomMissing is a room the apartment does not hold.
	ErrApartmentRoomMissing = errors.New("store: the apartment holds no such room")
	// ErrNoStay is a stay, by uuid, of this user in this apartment, with
	// no live row.
	ErrNoStay = errors.New("store: no such stay")
	// ErrBadStay is dates the store refuses: not a local date-time, a
	// start not before its end, or an end that is not after now.
	ErrBadStay = errors.New("store: bad stay")
	// ErrStayOverlap is a stay that overlaps another stay of the same
	// user in the same apartment.
	ErrStayOverlap = errors.New("store: the stay overlaps another stay of the user in the apartment")
	// ErrStayPast is a stay that is over: it is not changed, and only a
	// purge deletes it.
	ErrStayPast = errors.New("store: the stay is past")
)

// The states of a stay at an instant.
const (
	StayCurrent = "current"
	StayComing  = "coming"
	StayPast    = "past"
)

// maxApartmentName is the longest name an apartment has, in bytes.
const maxApartmentName = 100

// Apartment is one live row of apartments, with what hangs on it.
type Apartment struct {
	ID   int64
	UUID string
	Key  string
	Name string
	// TimeZone is the apartment's own zone, a name or a fixed offset, ""
	// for none; Zone is the zone in use, ZoneName its name ("" for the
	// system's, where the setting is missing) and ZoneSource where it
	// comes from (ZoneSourceApartment, ZoneSourceServer or ZoneSourceSystem). The store
	// fills the three as it reads the apartment.
	TimeZone   string
	Zone       *time.Location
	ZoneName   string
	ZoneSource string
	// CubeSerial is the Cube of the apartment's rooms with the lowest
	// serial, a room that is lost counting if its Cube's row is still
	// there, and CubeRules the time-zone rules that Cube's last greeting
	// brought, nil for none stored; "" and nil for an apartment without a
	// Cube.
	CubeSerial string
	CubeRules  *ZoneRules
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Version    int64
	// Rooms are the apartment's rooms by Cube serial and room number,
	// those lost last; Stays its stays but those deleted, by their start,
	// those of removed users with the user lost. Both are read by
	// ApartmentDetail; Apartments fills Rooms alone and counts the stays.
	Rooms []ApartmentRoom
	Stays []Stay
	// Current and Coming count the stays of each state, as Apartments
	// reads them.
	Current, Coming int
}

// LostRooms counts the apartment's rooms that no live room answers to.
func (a Apartment) LostRooms() int {
	n := 0
	for _, r := range a.Rooms {
		if r.Lost {
			n++
		}
	}
	return n
}

// ApartmentRoom is a room held by an apartment. Lost says that no live
// room has the uuid now (the room, or its Cube, was removed, or a restore
// of the Cubes left it out): Cube and RoomID are then empty.
type ApartmentRoom struct {
	RoomUUID  string
	Cube      string // the Cube's serial
	RoomID    uint8  // the Cube's room number
	Lost      bool
	CreatedAt time.Time
}

// Stay is one row of apartment_users: a user in an apartment from
// StartsLocal to EndsLocal, local date-times (LocalLayout) read in Zone,
// "" for none. UserLost says that the user is gone (removed, or a restore
// of the users left it out): User is then empty and the stay counts for
// nobody.
type Stay struct {
	ID            string // the stay's uuid
	ApartmentUUID string
	ApartmentKey  string
	UserUUID      string
	User          string // the user's login name; "" where lost
	UserLost      bool
	StartsLocal   string
	EndsLocal     string
	CreatedAt     time.Time
	CreatedBy     int64
	Version       int64
	// Zone is its apartment's zone as the store read it: the dates are
	// instants only by it, now.
	Zone *time.Location
	// zoneOwn is the apartment's own zone as it names it, "" for none or one
	// that does not load, which the server's zone stands in for.
	zoneOwn string
}

// farPast and farFuture are the far ends of time, the open ends of a stay
// window (Stay.Window); their local texts are the open ends of its range
// (Stay.Range).
var (
	farPast        = time.Unix(-1<<40, 0).UTC()
	farFuture      = time.Unix(1<<40, 0).UTC()
	farPastLocal   = "0000-01-01T00:00"
	farFutureLocal = "9999-12-31T23:59"
)

func (st Stay) loc() *time.Location {
	if st.Zone == nil {
		return time.UTC
	}
	return st.Zone
}

// Range is the local interval [lo, hi) a stay covers, as texts that
// compare as the times do: the start, which is the row's creation, as the
// zone's local time, for a stay with an end only and open for one with
// neither; and the end, open for one without.
func (st Stay) Range() (lo, hi string) {
	lo, hi = st.StartsLocal, st.EndsLocal
	if lo == "" {
		lo = farPastLocal
		if hi != "" {
			lo = FormatLocal(st.CreatedAt, st.loc())
		}
	}
	if hi == "" {
		hi = farFutureLocal
	}
	return lo, hi
}

// Window is Range as instants, by the stay's zone as it is now.
func (st Stay) Window() (lo, hi time.Time) {
	l, h := st.Range()
	lo, hi = farPast, farFuture
	if l != farPastLocal {
		lo = LocalInstant(st.loc(), l)
	}
	if h != farFutureLocal {
		hi = LocalInstant(st.loc(), h)
	}
	return lo, hi
}

// StateAt is the stay's state at t: current while lo <= t < hi, coming
// before it, past from its end.
func (st Stay) StateAt(t time.Time) string {
	lo, hi := st.Window()
	switch {
	case !t.Before(hi):
		return StayPast
	case t.Before(lo):
		return StayComing
	}
	return StayCurrent
}

// Now is the store's clock, which the states of stays are read by.
func (s *Store) Now() time.Time { return s.now() }

// State is the stay's state now, by the store's clock.
func (s *Store) State(st Stay) string { return st.StateAt(s.now()) }

// apartmentKeyOf normalises a key.
func apartmentKeyOf(k string) string { return strings.ToLower(strings.TrimSpace(k)) }

// checkApartment normalises an apartment to write and checks it: a zone of
// its own must be one ParseZone reads (ErrBadZone).
func checkApartment(a *Apartment) error {
	a.Key = apartmentKeyOf(a.Key)
	a.Name = strings.TrimSpace(a.Name)
	a.TimeZone = strings.TrimSpace(a.TimeZone)
	switch {
	case !roleKey.MatchString(a.Key):
		return fmt.Errorf("%w: key %q: lower case letters, digits, _ and -, starting with a letter, up to 32", ErrBadApartment, a.Key)
	case len(a.Name) > maxApartmentName:
		return fmt.Errorf("%w: name longer than %d bytes", ErrBadApartment, maxApartmentName)
	}
	if a.TimeZone != "" {
		if _, err := ParseZone(a.TimeZone); err != nil {
			return err
		}
	}
	return nil
}

const apartmentColumns = `id, uuid, key, name, time_zone, created_at, updated_at, version`

func scanApartment(row scanner) (Apartment, error) {
	var a Apartment
	var created, updated sql.NullString
	if err := row.Scan(&a.ID, &a.UUID, &a.Key, &a.Name, &a.TimeZone, &created, &updated, &a.Version); err != nil {
		return Apartment{}, err
	}
	a.CreatedAt, a.UpdatedAt = parseTime(created), parseTime(updated)
	return a, nil
}

// reader is a *sql.DB or a *sql.Tx.
type reader interface {
	queryer
	queryRows
}

// fill reads what hangs on the apartment row that is no column of it: its
// zone, and the Cube of its rooms with that Cube's last time-zone rules.
func (s *Store) fill(ctx context.Context, q reader, a *Apartment) error {
	a.Zone, a.ZoneName, a.ZoneSource = s.zoneIn(ctx, q, a.TimeZone)
	var serial, rules string
	err := q.QueryRowContext(ctx, `SELECT c.serial, c.tz_rules FROM apartment_rooms ar
		JOIN rooms r ON r.uuid = ar.room_uuid
		JOIN cubes c ON c.id = r.cube_id
		WHERE ar.apartment_id = ? ORDER BY c.serial LIMIT 1`, a.ID).Scan(&serial, &rules)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return fmt.Errorf("store: apartment %s: %w", a.Key, err)
	}
	a.CubeSerial = serial
	if z, ok, err := parseZoneRules(rules); err != nil {
		return err
	} else if ok {
		a.CubeRules = &z
	}
	return nil
}

// apartment reads the live apartment ref names, a key or a uuid.
func (s *Store) apartment(ctx context.Context, q reader, ref string) (Apartment, bool, error) {
	ref = strings.ToLower(strings.TrimSpace(ref))
	a, err := scanApartment(q.QueryRowContext(ctx, `SELECT `+apartmentColumns+` FROM apartments WHERE (key = ? OR uuid = ?) AND deleted_at IS NULL`, ref, ref))
	if errors.Is(err, sql.ErrNoRows) {
		return Apartment{}, false, nil
	}
	if err != nil {
		return Apartment{}, false, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if err := s.fill(ctx, q, &a); err != nil {
		return Apartment{}, false, err
	}
	return a, true, nil
}

// Apartment returns an apartment by key or uuid, with its rooms and its
// stays, those past too.
func (s *Store) Apartment(ctx context.Context, ref string) (Apartment, bool, error) {
	a, ok, err := s.apartment(ctx, s.db, ref)
	if err != nil || !ok {
		return Apartment{}, ok, err
	}
	if a.Rooms, err = s.apartmentRooms(ctx, s.db, a.ID); err != nil {
		return Apartment{}, false, err
	}
	if a.Stays, err = s.apartmentStays(ctx, s.db, `s.apartment_id = ?`, a.ID); err != nil {
		return Apartment{}, false, err
	}
	return a, true, nil
}

// queryRows is a *sql.DB or a *sql.Tx, for a query of rows.
type queryRows interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (s *Store) apartmentRooms(ctx context.Context, q queryRows, apartmentID int64) ([]ApartmentRoom, error) {
	rows, err := q.QueryContext(ctx, `SELECT ar.room_uuid, coalesce(c.serial, ''), coalesce(r.room_id, 0), r.id IS NULL, ar.created_at
		FROM apartment_rooms ar
		LEFT JOIN rooms r ON r.uuid = ar.room_uuid AND r.deleted_at IS NULL
		LEFT JOIN cubes c ON c.id = r.cube_id AND c.deleted_at IS NULL
		WHERE ar.apartment_id = ?`, apartmentID)
	if err != nil {
		return nil, fmt.Errorf("store: apartment rooms: %w", err)
	}
	defer rows.Close()
	out := []ApartmentRoom{}
	for rows.Next() {
		var r ApartmentRoom
		var id int64
		var created sql.NullString
		if err := rows.Scan(&r.RoomUUID, &r.Cube, &id, &r.Lost, &created); err != nil {
			return nil, fmt.Errorf("store: apartment rooms: %w", err)
		}
		r.RoomID, r.CreatedAt = uint8(id), parseTime(created)
		// a room whose Cube is gone is lost as well
		if r.Cube == "" {
			r.Lost, r.RoomID = true, 0
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: apartment rooms: %w", err)
	}
	slices.SortFunc(out, func(a, b ApartmentRoom) int {
		switch {
		case a.Lost != b.Lost:
			if a.Lost {
				return 1
			}
			return -1
		case a.Cube != b.Cube:
			return strings.Compare(a.Cube, b.Cube)
		case a.RoomID != b.RoomID:
			return int(a.RoomID) - int(b.RoomID)
		}
		return strings.Compare(a.RoomUUID, b.RoomUUID)
	})
	return out, nil
}

const stayColumns = `s.uuid, a.uuid, a.key, s.user_uuid, coalesce(u.name, ''), u.id IS NULL, s.starts_local, s.ends_local, s.created_at, coalesce(s.created_by, 0), s.version, a.time_zone`

const stayFrom = ` FROM apartment_users s JOIN apartments a ON a.id = s.apartment_id LEFT JOIN users u ON u.uuid = s.user_uuid AND u.deleted_at IS NULL `

// scanStay reads a stay; zone is the apartment's own zone, which it resolves
// as the apartment is: the server's zone is given, read once for a list.
// extra are the destinations of columns a query adds to stayColumns.
func (s *Store) scanStay(row scanner, server *time.Location, extra ...any) (Stay, error) {
	var st Stay
	var starts, ends, created sql.NullString
	var own string
	dest := append([]any{&st.ID, &st.ApartmentUUID, &st.ApartmentKey, &st.UserUUID, &st.User, &st.UserLost, &starts, &ends, &created, &st.CreatedBy, &st.Version, &own}, extra...)
	if err := row.Scan(dest...); err != nil {
		return Stay{}, err
	}
	st.StartsLocal, st.EndsLocal, st.CreatedAt = starts.String, ends.String, parseTime(created)
	st.Zone = server
	if own != "" {
		if loc, err := ParseZone(own); err == nil {
			st.Zone, st.zoneOwn = loc, own
		}
	}
	return st, nil
}

// apartmentStays reads the stays that are not deleted and where selects
// (over s, a and u), by their start.
func (s *Store) apartmentStays(ctx context.Context, q reader, where string, args ...any) ([]Stay, error) {
	server, _ := s.serverZone(ctx, q)
	rows, err := q.QueryContext(ctx, `SELECT `+stayColumns+stayFrom+`WHERE s.deleted_at IS NULL AND `+where, args...)
	if err != nil {
		return nil, fmt.Errorf("store: stays: %w", err)
	}
	defer rows.Close()
	out := []Stay{}
	for rows.Next() {
		st, err := s.scanStay(rows, server)
		if err != nil {
			return nil, fmt.Errorf("store: stays: %w", err)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: stays: %w", err)
	}
	slices.SortStableFunc(out, func(a, b Stay) int {
		la, _ := a.Window()
		lb, _ := b.Window()
		if c := la.Compare(lb); c != 0 {
			return c
		}
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

// Apartments returns the live apartments by key, each with its rooms and
// the count of its current and coming stays.
func (s *Store) Apartments(ctx context.Context) ([]Apartment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+apartmentColumns+` FROM apartments WHERE deleted_at IS NULL ORDER BY key`)
	if err != nil {
		return nil, fmt.Errorf("store: apartments: %w", err)
	}
	var out []Apartment
	for rows.Next() {
		a, err := scanApartment(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: apartments: %w", err)
		}
		out = append(out, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: apartments: %w", err)
	}
	now := s.now()
	for i := range out {
		if err := s.fill(ctx, s.db, &out[i]); err != nil {
			return nil, err
		}
		if out[i].Rooms, err = s.apartmentRooms(ctx, s.db, out[i].ID); err != nil {
			return nil, err
		}
		stays, err := s.apartmentStays(ctx, s.db, `s.apartment_id = ?`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for _, st := range stays {
			if st.UserLost {
				continue
			}
			switch st.StateAt(now) {
			case StayCurrent:
				out[i].Current++
			case StayComing:
				out[i].Coming++
			}
		}
	}
	if out == nil {
		out = []Apartment{}
	}
	return out, nil
}

// ApartmentsWithUsers counts the live apartments that have a user at now:
// the count the server's shared-LAN alert reads (AP Apartments v1.4,
// Block 8, proxy_apartments).
func (s *Store) ApartmentsWithUsers(ctx context.Context, now time.Time) (int, error) {
	stays, err := s.apartmentStays(ctx, s.db, `a.deleted_at IS NULL`)
	if err != nil {
		return 0, err
	}
	have := map[string]bool{}
	for _, st := range stays {
		if !st.UserLost && stayMakesAUser(st, now) {
			have[st.ApartmentUUID] = true
		}
	}
	return len(have), nil
}

// stayMakesAUser is the time rule of "an apartment has a user", D52-A of AP
// Apartments v1.4 (decided by the owner): a live stay (a live row of a live
// apartment's live user, which the caller has read) that is not past at now,
// current or coming. The server re-reads it at the triggers, at the start and
// once a minute, since a stay's end passes with no write. The other options
// are one line each:
//
//	B, any live row of any date:  return true (and the server needs no ticker)
//	C, only stays current at now: return st.StateAt(now) == StayCurrent
//
// Nothing else decides it; TestApartmentsWithUsers holds the cases together.
func stayMakesAUser(st Stay, now time.Time) bool {
	return st.StateAt(now) != StayPast
}

// AddApartment adds an apartment, by the user by (0: the command line).
func (s *Store) AddApartment(ctx context.Context, a Apartment, by int64) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	if err := checkApartment(&a); err != nil {
		return Apartment{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: add apartment %s: %w", a.Key, err)
	}
	defer tx.Rollback()
	if _, ok, err := s.apartment(ctx, tx, a.Key); err != nil {
		return Apartment{}, err
	} else if ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrApartmentExists, a.Key)
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `INSERT INTO apartments (uuid, key, name, time_zone, created_at, updated_at, updated_by, origin) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), a.Key, a.Name, a.TimeZone, now, now, nullID(by), s.nodeID); err != nil {
		return Apartment{}, fmt.Errorf("store: add apartment %s: %w", a.Key, err)
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: add apartment %s: %w", a.Key, err)
	}
	out, _, err := s.Apartment(ctx, a.Key)
	return out, err
}

// UpdateApartment changes an apartment, a key or uuid, with change, in one
// transaction; a new key is checked as AddApartment checks one.
func (s *Store) UpdateApartment(ctx context.Context, ref string, change func(*Apartment) error, by int64) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Apartment{}, err
	}
	if !ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	was := a.Key
	if err := change(&a); err != nil {
		return Apartment{}, err
	}
	if err := checkApartment(&a); err != nil {
		return Apartment{}, err
	}
	if a.Key != was {
		if _, taken, err := s.apartment(ctx, tx, a.Key); err != nil {
			return Apartment{}, err
		} else if taken {
			return Apartment{}, fmt.Errorf("%w: %s", ErrApartmentExists, a.Key)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE apartments SET key = ?, name = ?, time_zone = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		a.Key, a.Name, a.TimeZone, s.nowText(), nullID(by), s.nodeID, a.ID); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	out, _, err := s.Apartment(ctx, a.UUID)
	return out, err
}

// DeleteApartment removes an apartment: a tombstone, whose key is free
// again. Its rooms and its stays stay as they are, the stays with their
// dates, and are read through the apartment's uuid (Stay.ApartmentUUID);
// its units are taken out of it.
func (s *Store) DeleteApartment(ctx context.Context, ref string, by int64) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Apartment{}, err
	}
	if !ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `UPDATE apartments SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		now, now, nullID(by), s.nodeID, a.ID); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE apartment_units SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1
		WHERE apartment_id = ? AND deleted_at IS NULL`, now, now, nullID(by), s.nodeID, a.ID); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	return a, nil
}

// AddApartmentRoom puts a room, by its uuid, into an apartment: a room
// that is in it is a no-op. A room with no live row, or whose Cube is
// removed, is ErrNoRoom.
func (s *Store) AddApartmentRoom(ctx context.Context, ref, roomUUID string, by int64) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	roomUUID = strings.ToLower(strings.TrimSpace(roomUUID))
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Apartment{}, err
	}
	if !ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM rooms r JOIN cubes c ON c.id = r.cube_id AND c.deleted_at IS NULL WHERE r.uuid = ? AND r.deleted_at IS NULL`, roomUUID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoRoom, roomUUID)
	}
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	now := s.nowText()
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO apartment_rooms (apartment_id, room_uuid, created_at) VALUES (?, ?, ?)`, a.ID, roomUUID, now)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if err := touchApartment(ctx, tx, s, a.ID, by); err != nil {
			return Apartment{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	out, _, err := s.Apartment(ctx, a.UUID)
	return out, err
}

// RemoveApartmentRoom takes a room, by its uuid, out of an apartment, a
// lost one too; a room the apartment does not hold is
// ErrApartmentRoomMissing.
func (s *Store) RemoveApartmentRoom(ctx context.Context, ref, roomUUID string, by int64) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	roomUUID = strings.ToLower(strings.TrimSpace(roomUUID))
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Apartment{}, err
	}
	if !ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM apartment_rooms WHERE apartment_id = ? AND room_uuid = ?`, a.ID, roomUUID)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Apartment{}, fmt.Errorf("%w: %s", ErrApartmentRoomMissing, roomUUID)
	}
	if err := touchApartment(ctx, tx, s, a.ID, by); err != nil {
		return Apartment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	out, _, err := s.Apartment(ctx, a.UUID)
	return out, err
}

// touchApartment bumps the apartment's version for a change of its
// rooms, which have no replication columns of their own.
func touchApartment(ctx context.Context, tx *sql.Tx, s *Store, id, by int64) error {
	if _, err := tx.ExecContext(ctx, `UPDATE apartments SET updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`, s.nowText(), nullID(by), s.nodeID, id); err != nil {
		return fmt.Errorf("store: apartment: %w", err)
	}
	return nil
}

// stayDates are the local dates of a stay to write, "" for none; read by
// readStayDates and checked by check.
type stayDates struct{ starts, ends string }

// readStayDates reads the two dates a request gives as LocalLayout texts.
func readStayDates(starts, ends string) (stayDates, error) {
	var d stayDates
	var err error
	if starts = strings.TrimSpace(starts); starts != "" {
		if d.starts, err = CheckLocal(starts); err != nil {
			return stayDates{}, err
		}
	}
	if ends = strings.TrimSpace(ends); ends != "" {
		if d.ends, err = CheckLocal(ends); err != nil {
			return stayDates{}, err
		}
	}
	return d, nil
}

// check refuses a start that is not before the end, and an end that is
// not after now in the zone: such a stay would be over when it is made.
func (d stayDates) check(loc *time.Location, now time.Time) error {
	switch {
	case d.starts != "" && d.ends != "" && d.starts >= d.ends:
		return fmt.Errorf("%w: the start is not before the end", ErrBadStay)
	case d.ends != "" && !LocalInstant(loc, d.ends).After(now):
		return fmt.Errorf("%w: the end is not in the future", ErrBadStay)
	}
	return nil
}

// stayOf reads the live stay id of the user userUUID in the apartment.
func (s *Store) stayOf(ctx context.Context, q reader, apartmentID int64, userUUID, id string) (Stay, error) {
	stays, err := s.apartmentStays(ctx, q, `s.apartment_id = ? AND s.user_uuid = ? AND s.uuid = ?`, apartmentID, userUUID, strings.ToLower(strings.TrimSpace(id)))
	if err != nil {
		return Stay{}, err
	}
	if len(stays) == 0 {
		return Stay{}, fmt.Errorf("%w: %s", ErrNoStay, id)
	}
	return stays[0], nil
}

// uuidShape is the form of a uuid, as newUUID writes it.
var uuidShape = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// UserByUID returns the user of a uid, removed or not; a user that is not
// in the file at all (a restore of the users left it out) is none.
func (s *Store) UserByUID(ctx context.Context, uid string) (User, bool, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.uuid = ?`, strings.ToLower(uid)))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, fmt.Errorf("store: user %s: %w", uid, err)
	}
	return u, true, nil
}

// userUUIDOf is the uuid of the live user who, a login name or a uid;
// ErrNoUser where there is none. With removed, a uid names a removed user
// too, and one that is not in the file at all: the stays that hold it
// are the user's own (a removed user's stays are taken out by it).
func userUUIDOf(ctx context.Context, tx *sql.Tx, who string, removed bool) (string, error) {
	var uuid string
	err := tx.QueryRowContext(ctx, `SELECT uuid FROM users WHERE name = ? AND deleted_at IS NULL`, NormalName(who)).Scan(&uuid)
	if errors.Is(err, sql.ErrNoRows) && uuidShape.MatchString(strings.ToLower(who)) {
		uid := strings.ToLower(who)
		err = tx.QueryRowContext(ctx, `SELECT uuid FROM users WHERE uuid = ? AND (deleted_at IS NULL OR ?)`, uid, removed).Scan(&uuid)
		if errors.Is(err, sql.ErrNoRows) && removed {
			return uid, nil
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s", ErrNoUser, who)
	}
	if err != nil {
		return "", fmt.Errorf("store: user %s: %w", who, err)
	}
	return uuid, nil
}

// noOverlap refuses the local range [lo, hi) where another stay of the user
// in the apartment, but the one named but, covers a minute of it. Stays of
// removed users are the user's own: the user is the uuid. The ranges are
// texts of one zone, the apartment's, and compare as such.
func (s *Store) noOverlap(ctx context.Context, tx *sql.Tx, apartmentID int64, userUUID, but, lo, hi string) error {
	others, err := s.apartmentStays(ctx, tx, `s.apartment_id = ? AND s.user_uuid = ? AND s.uuid <> ?`, apartmentID, userUUID, but)
	if err != nil {
		return err
	}
	for _, o := range others {
		olo, ohi := o.Range()
		if lo < ohi && olo < hi {
			return fmt.Errorf("%w: %s", ErrStayOverlap, o.ID)
		}
	}
	return nil
}

// AddStay adds a stay of the user name in an apartment. starts and ends
// are local date-times, YYYY-MM-DDTHH:MM, "" for none, read in the
// apartment's zone. The user must be live (ErrNoUser), the dates right
// (ErrBadStay) and the stay overlap none of the user's others in the
// apartment (ErrStayOverlap), all in one transaction. The rule of who may
// stay is the server's.
func (s *Store) AddStay(ctx context.Context, ref, name, starts, ends string, by int64) (Stay, error) {
	if err := s.writable(); err != nil {
		return Stay{}, err
	}
	d, err := readStayDates(starts, ends)
	if err != nil {
		return Stay{}, err
	}
	now := s.now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Stay{}, fmt.Errorf("store: stay: %w", err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Stay{}, err
	}
	if !ok {
		return Stay{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	if err := d.check(a.Zone, now); err != nil {
		return Stay{}, err
	}
	userUUID, err := userUUIDOf(ctx, tx, name, false)
	if err != nil {
		return Stay{}, err
	}
	created := now.UTC().Truncate(time.Millisecond)
	id, err := s.addStayIn(ctx, tx, a, userUUID, d, created, by)
	if err != nil {
		return Stay{}, err
	}
	if err := tx.Commit(); err != nil {
		return Stay{}, fmt.Errorf("store: stay: %w", err)
	}
	return s.readStay(ctx, a.ID, userUUID, id)
}

// addStayIn writes a stay of the user userUUID in the apartment a within tx,
// its dates checked already: ErrStayOverlap where it overlaps a stay the
// user has there. It returns the stay's identifier.
func (s *Store) addStayIn(ctx context.Context, tx *sql.Tx, a Apartment, userUUID string, d stayDates, created time.Time, by int64) (string, error) {
	st := Stay{StartsLocal: d.starts, EndsLocal: d.ends, CreatedAt: created, Zone: a.Zone}
	lo, hi := st.Range()
	if err := s.noOverlap(ctx, tx, a.ID, userUUID, "", lo, hi); err != nil {
		return "", err
	}
	id := newUUID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, ends_local, created_at, created_by, updated_at, updated_by, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, a.ID, userUUID, nullText(d.starts), nullText(d.ends), formatTime(created), nullID(by), formatTime(created), nullID(by), s.nodeID); err != nil {
		return "", fmt.Errorf("store: stay: %w", err)
	}
	// the user's first stay row flags it scoped for good (D56-A); the row
	// of the user is not bumped, as the Cubes' tz_rules are not
	if _, err := tx.ExecContext(ctx, `UPDATE users SET scoped = 1 WHERE uuid = ? AND scoped = 0`, userUUID); err != nil {
		return "", fmt.Errorf("store: stay: %w", err)
	}
	return id, nil
}

func (s *Store) readStay(ctx context.Context, apartmentID int64, userUUID, id string) (Stay, error) {
	return s.stayOf(ctx, s.db, apartmentID, userUUID, id)
}

// SetStay changes the dates of a stay of the user name, both at once: a
// date left "" is none. A stay that is over is ErrStayPast; the new dates
// are checked and the overlap as AddStay's.
func (s *Store) SetStay(ctx context.Context, ref, name, id, starts, ends string, by int64) (Stay, error) {
	if err := s.writable(); err != nil {
		return Stay{}, err
	}
	d, err := readStayDates(starts, ends)
	if err != nil {
		return Stay{}, err
	}
	now := s.now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Stay{}, fmt.Errorf("store: stay: %w", err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Stay{}, err
	}
	if !ok {
		return Stay{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	userUUID, err := userUUIDOf(ctx, tx, name, false)
	if err != nil {
		return Stay{}, err
	}
	was, err := s.stayOf(ctx, tx, a.ID, userUUID, id)
	if err != nil {
		return Stay{}, err
	}
	if was.StateAt(now) == StayPast {
		return Stay{}, fmt.Errorf("%w: %s", ErrStayPast, was.ID)
	}
	if err := d.check(a.Zone, now); err != nil {
		return Stay{}, err
	}
	next := was
	next.StartsLocal, next.EndsLocal = d.starts, d.ends
	lo, hi := next.Range()
	if err := s.noOverlap(ctx, tx, a.ID, userUUID, was.ID, lo, hi); err != nil {
		return Stay{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE apartment_users SET starts_local = ?, ends_local = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE uuid = ?`,
		nullText(d.starts), nullText(d.ends), s.nowText(), nullID(by), s.nodeID, was.ID); err != nil {
		return Stay{}, fmt.Errorf("store: stay: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Stay{}, fmt.Errorf("store: stay: %w", err)
	}
	return s.readStay(ctx, a.ID, userUUID, was.ID)
}

// EndStay ends a stay of the user name, a login name or a uid (a removed
// user, whose stays are listed lost, only has its uid): a current one gets
// its end set to now, the apartment's local now to the minute, and is
// returned, a coming one is deleted, a past one is ErrStayPast, unless
// purge deletes it. A current stay that began in this minute is deleted
// too, as an end at its start would be no stay. The bool says that the stay
// is deleted; the Stay is the row as it was, or as it is after.
func (s *Store) EndStay(ctx context.Context, ref, name, id string, purge bool, by int64) (Stay, bool, error) {
	if err := s.writable(); err != nil {
		return Stay{}, false, err
	}
	now := s.now().UTC().Truncate(time.Millisecond)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Stay{}, false, fmt.Errorf("store: stay: %w", err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Stay{}, false, err
	}
	if !ok {
		return Stay{}, false, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	userUUID, err := userUUIDOf(ctx, tx, name, true)
	if err != nil {
		return Stay{}, false, err
	}
	was, err := s.stayOf(ctx, tx, a.ID, userUUID, id)
	if err != nil {
		return Stay{}, false, err
	}
	// A stay with no start began when it was made: an "always" stay ended
	// in that very minute is deleted too, not kept as an empty past row.
	// Whether it began this minute is decided by instants, since local
	// texts repeat in the hour a change back repeats.
	loc := was.loc()
	lo, startAt := FormatLocal(was.CreatedAt, loc), was.CreatedAt
	if was.StartsLocal != "" {
		lo, startAt = was.StartsLocal, LocalInstant(loc, was.StartsLocal)
	}
	local := FormatLocal(now, loc)
	deleted := false
	switch was.StateAt(now) {
	case StayPast:
		if !purge {
			return Stay{}, false, fmt.Errorf("%w: %s", ErrStayPast, was.ID)
		}
		deleted = true
	case StayComing:
		deleted = true
	default:
		deleted = !startAt.Truncate(time.Minute).Before(now.Truncate(time.Minute))
	}
	end := local
	if !deleted && local <= lo {
		// current, but the local clock is at or before the start: the
		// repeated hour of a change back. The end is a minute after the
		// start, whose first occurrence is past already.
		t, _ := time.Parse(LocalLayout, lo)
		end = t.Add(time.Minute).Format(LocalLayout)
	}
	text := formatTime(now)
	if deleted {
		drop := func() error {
			_, err := tx.ExecContext(ctx, `UPDATE apartment_users SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE uuid = ?`,
				text, text, nullID(by), s.nodeID, was.ID)
			return err
		}
		// a maker left with no stay row and no sticky flag has no scope any
		// more, and leaves the users it bounds its last one (Q1)
		var makerID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE uuid = ? AND deleted_at IS NULL`, userUUID).Scan(&makerID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			err = drop()
		case err == nil:
			err = s.keepBounds(ctx, tx, makerID, drop)
		}
		if err != nil {
			return Stay{}, false, fmt.Errorf("store: stay: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return Stay{}, false, fmt.Errorf("store: stay: %w", err)
		}
		return was, true, nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE apartment_users SET ends_local = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE uuid = ?`,
		end, text, nullID(by), s.nodeID, was.ID); err != nil {
		return Stay{}, false, fmt.Errorf("store: stay: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Stay{}, false, fmt.Errorf("store: stay: %w", err)
	}
	out, err := s.readStay(ctx, a.ID, userUUID, was.ID)
	return out, false, err
}
