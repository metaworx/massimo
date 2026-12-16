// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The answers to a device's life (AP Apartments v1.1, Block 2;
// docs/store.md section 5): a re-paired device whose device_key has an
// ended life on its Cube runs on a provisional life until someone
// answers. The answer revives the last ended life (ReviveLife), keeps
// the new life (AnswerNewLife), or names the life of another device it
// replaces (SetReplaces). A move between rooms answered "new" ends the
// life and starts the next one (NewLifeOnMove). None of them rewrites
// the log: a revived provisional row is marked merged_into the life it
// continues, and a log row keeps the device_id it was written with. No
// read follows merged_into yet: the scoped log window of AP Apartments,
// Block 12, will resolve a row's device_id through it, one step.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// ReplacesTypeError is the refusal of a replacement across type families
// (ErrReplacesOtherType): the device's type and the predecessor's.
type ReplacesTypeError struct {
	Type, Predecessor string
}

func (e *ReplacesTypeError) Error() string {
	return fmt.Sprintf("%v: a %s cannot replace a %s", ErrReplacesOtherType, e.Type, e.Predecessor)
}

// Is makes the error an ErrReplacesOtherType.
func (e *ReplacesTypeError) Is(target error) bool { return target == ErrReplacesOtherType }

// SameTypeFamily reports whether two device types, as the store keeps
// them (cube.DeviceType's names), may replace one another: the two
// radiator thermostats are one family (cube.DeviceType.IsRadiatorThermostat),
// every other type a family of its own. A type nobody knows is its own.
func SameTypeFamily(a, b string) bool {
	var ta, tb cube.DeviceType
	if ta.UnmarshalText([]byte(a)) != nil || tb.UnmarshalText([]byte(b)) != nil {
		return a == b
	}
	return ta == tb || ta.IsRadiatorThermostat() && tb.IsRadiatorThermostat()
}

// RoomByRowID returns a live room by its row id, rooms.id; ok is false
// where the room is gone.
func (s *Store) RoomByRowID(ctx context.Context, id int64) (Room, bool, error) {
	r, err := scanRoom(s.db.QueryRowContext(ctx, `SELECT `+roomColumns+` FROM rooms WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Room{}, false, nil
	}
	if err != nil {
		return Room{}, false, fmt.Errorf("store: room: %w", err)
	}
	return r, true, nil
}

// DeviceByRF returns a Cube's live device life at a radio address; ok is
// false where the Cube has none.
func (s *Store) DeviceByRF(ctx context.Context, cubeID int64, rf string) (Device, bool, error) {
	return s.deviceWhere(ctx, s.db, `cube_id = ? AND rf_address = ? AND ended_at IS NULL AND merged_into IS NULL AND deleted_at IS NULL`, cubeID, strings.ToLower(rf))
}

// DeviceByID returns a device life by its row id, whatever its state;
// ok is false where the store has none.
func (s *Store) DeviceByID(ctx context.Context, id int64) (Device, bool, error) {
	return s.deviceWhere(ctx, s.db, `id = ? AND deleted_at IS NULL`, id)
}

// DeviceByUUID returns a device life by its uuid, one merged into
// another left out; ok is false where the store has none.
func (s *Store) DeviceByUUID(ctx context.Context, uuid string) (Device, bool, error) {
	return s.deviceWhere(ctx, s.db, `uuid = ? AND merged_into IS NULL AND deleted_at IS NULL`, strings.ToLower(strings.TrimSpace(uuid)))
}

// deviceWhere reads the one device row the condition names.
func (s *Store) deviceWhere(ctx context.Context, q rowQuerier, where string, args ...any) (Device, bool, error) {
	d, err := scanDevice(q.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices WHERE `+where+` LIMIT 1`, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, false, nil
	}
	if err != nil {
		return Device{}, false, fmt.Errorf("store: device: %w", err)
	}
	return d, true, nil
}

// RevivableLife returns the life a provisional device life may revive:
// the last ended, answered life of its device_key on its Cube; ok is
// false for a life that is not provisional, or has none to revive.
func (s *Store) RevivableLife(ctx context.Context, d Device) (Device, bool, error) {
	if !d.Provisional || d.EndedAt != "" || d.MergedInto != 0 {
		return Device{}, false, nil
	}
	last, ok, err := s.lastEndedLife(ctx, s.db, d.CubeID, d.DeviceKey)
	if err != nil || !ok {
		return Device{}, false, err
	}
	// A life another device replaces is not offered for revival (AP
	// Apartments v1.2, D24.4).
	if replaced, err := s.hasSuccessor(ctx, s.db, last.ID); err != nil || replaced {
		return Device{}, false, err
	}
	return last, true, nil
}

// hasSuccessor reports whether another device life replaces the life id.
func (s *Store) hasSuccessor(ctx context.Context, q rowQuerier, id int64) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM devices WHERE replaces_id = ? AND deleted_at IS NULL`, id).Scan(&n); err != nil {
		return false, fmt.Errorf("store: device: %w", err)
	}
	return n > 0, nil
}

// liveIn reads a live device row in tx, refusing one the store has not
// (ErrNoDevice) and one that ended or was merged (ErrNotLive).
func liveIn(ctx context.Context, s *Store, tx *sql.Tx, id int64) (Device, error) {
	d, ok, err := s.deviceWhere(ctx, tx, `id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return Device{}, err
	}
	if !ok {
		return Device{}, ErrNoDevice
	}
	if d.EndedAt != "" || d.MergedInto != 0 {
		return Device{}, ErrNotLive
	}
	return d, nil
}

// ReviveLife answers a provisional life id with a revival of life, which
// must be the last ended, answered life of its device on its Cube
// (RevivableLife): the ended life continues, taking the provisional
// row's radio address, type, name and room, and the provisional row is
// marked merged_into it. The log is left as it is. It returns the
// revived life.
func (s *Store) ReviveLife(ctx context.Context, id int64, life uint16) (Device, error) {
	if err := s.writable(); err != nil {
		return Device{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, fmt.Errorf("store: revive: %w", err)
	}
	defer tx.Rollback()
	d, err := liveIn(ctx, s, tx, id)
	if err != nil {
		return Device{}, err
	}
	if !d.Provisional {
		return Device{}, ErrNotProvisional
	}
	last, ok, err := s.lastEndedLife(ctx, tx, d.CubeID, d.DeviceKey)
	if err != nil {
		return Device{}, err
	}
	if !ok || last.Life != life {
		return Device{}, ErrNotRevivable
	}
	if replaced, err := s.hasSuccessor(ctx, tx, last.ID); err != nil {
		return Device{}, err
	} else if replaced {
		return Device{}, ErrNotRevivable // a replaced life is not revived (D24.4)
	}
	now := s.nowText()
	// The provisional row leaves the live radio addresses first, so that
	// the revived one may take its address (devices_rf).
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET merged_into = ?, provisional = 0, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
		WHERE id = ?`, last.ID, now, s.nodeID, d.ID); err != nil {
		return Device{}, fmt.Errorf("store: revive: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET ended_at = NULL, rf_address = ?, type = ?, cube_name = ?, room_id = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
		WHERE id = ?`, d.RFAddress, d.Type, d.CubeName, nullID(d.RoomID), now, s.nodeID, last.ID); err != nil {
		return Device{}, fmt.Errorf("store: revive: %w", err)
	}
	// What was set on the provisional life meanwhile goes to the revived
	// one (its row's own labels are no longer read, being merged).
	if _, err := s.copyDeviceLabels(ctx, tx, d.ID, last.ID, true, false); err != nil {
		return Device{}, err
	}
	out, _, err := s.deviceWhere(ctx, tx, `id = ?`, last.ID)
	if err != nil {
		return Device{}, err
	}
	if err := tx.Commit(); err != nil {
		return Device{}, fmt.Errorf("store: revive: %w", err)
	}
	return out, nil
}

// AnswerNewLife answers a provisional life id as a new life: the flag
// goes, and the life stays as it is.
func (s *Store) AnswerNewLife(ctx context.Context, id int64) (Device, error) {
	if err := s.writable(); err != nil {
		return Device{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	defer tx.Rollback()
	d, err := liveIn(ctx, s, tx, id)
	if err != nil {
		return Device{}, err
	}
	if !d.Provisional {
		return Device{}, ErrNotProvisional
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET provisional = 0, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
		s.nowText(), s.nodeID, d.ID); err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	d.Provisional = false
	return d, nil
}

// replacesChain is the chain of predecessors from a device life on,
// the life itself first, each row once: one recursive query, so that a
// long chain costs one statement under the write transaction and
// livesMu, not one per link. UNION, not UNION ALL, drops a row met
// again, so that the walk ends on a loop too; a chain crosses devices
// and Cubes, and only the table's rows bound it. It answers whether a
// row of the chain is the life id, a life of key, or a life of the
// serial (S4: a life under another key_tenant is the same device too).
const replacesChain = `WITH RECURSIVE chain(id, replaces_id, device_key, serial) AS (
		SELECT id, replaces_id, device_key, serial FROM devices WHERE id = ?
		UNION
		SELECT d.id, d.replaces_id, d.device_key, d.serial FROM devices d JOIN chain c ON d.id = c.replaces_id
	)
	SELECT EXISTS (SELECT 1 FROM chain WHERE id = ? OR device_key = ? OR (? <> '' AND serial = ? COLLATE NOCASE))`

// ReplaceEnd is how a link to a predecessor ends its life (AP Apartments
// v1.2, Block 2a, D24.1): As, how it was replaced (ReplacedEnded,
// ReplacedHidden, ReplacedRoom0, ReplacedRemove), and for a live
// predecessor Room, the rooms.id it ends in, its room before the
// replacement's writes moved it (0 for none), and KeepRoom, which keeps
// the row's room as it is; Name, where set, the name its life ends with,
// the one it had before a replacement renamed it for room 0.
type ReplaceEnd struct {
	As       string
	Room     int64
	KeepRoom bool
	Name     string
	// Labels copies the predecessor's labels onto the replacing life, in
	// the link's transaction, as a replacement's run does (D25).
	Labels bool
}

// CheckReplaces answers whether the live device life id may replace the
// predecessor life of uuid, as SetReplaces checks it, and returns the
// predecessor; it writes nothing.
func (s *Store) CheckReplaces(ctx context.Context, id int64, uuid string) (Device, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, fmt.Errorf("store: replaces: %w", err)
	}
	defer tx.Rollback()
	d, err := liveIn(ctx, s, tx, id)
	if err != nil {
		return Device{}, err
	}
	return s.replacesCheck(ctx, tx, d, uuid)
}

// replacesCheck is the rules of a link of d to the predecessor of uuid:
// an unknown predecessor (ErrNoPredecessor), then replacesRules.
func (s *Store) replacesCheck(ctx context.Context, tx *sql.Tx, d Device, uuid string) (Device, error) {
	pred, ok, err := s.deviceWhere(ctx, tx, `uuid = ? AND merged_into IS NULL AND deleted_at IS NULL`, strings.ToLower(strings.TrimSpace(uuid)))
	if err != nil {
		return Device{}, err
	}
	if !ok {
		return Device{}, ErrNoPredecessor
	}
	refusal, err := s.replacesRules(ctx, tx, d, pred)
	if err != nil {
		return Device{}, err
	}
	if refusal != nil {
		return Device{}, refusal
	}
	return pred, nil
}

// replacesRules is the rules of a link of d to the predecessor pred, a
// row the store has: the life itself (ErrReplacesSelf), a life of the same physical device, its device_key
// or its serial the same, on the same Cube (ErrReplacesSameDevice: that
// is a revival) or on another (ErrReplacesOtherCube, R11), a predecessor
// of another type family (ErrReplacesOtherType, a *ReplacesTypeError), a
// predecessor whose chain of predecessors leads back to the device, by
// its life, its key or its serial (ErrReplacesLoop, S4), one another
// device replaces already (ErrReplacesTaken), and a re-pairing nobody has
// answered (ErrPredecessorUnanswered). A refusal is the first return, a
// failure of the store the second. Predecessors asks it for each life of
// the Cube, so that what it lists is what a link accepts.
func (s *Store) replacesRules(ctx context.Context, q rowQuerier, d, pred Device) (refusal, err error) {
	switch {
	case pred.ID == d.ID:
		return ErrReplacesSelf, nil
	case bytes.Equal(pred.DeviceKey, d.DeviceKey) || pred.Serial != "" && strings.EqualFold(pred.Serial, d.Serial):
		if pred.CubeID != d.CubeID {
			return ErrReplacesOtherCube, nil
		}
		return ErrReplacesSameDevice, nil
	case !SameTypeFamily(pred.Type, d.Type):
		return &ReplacesTypeError{Type: d.Type, Predecessor: pred.Type}, nil
	}
	// The predecessor's own chain must not lead back to the device, by
	// this life, another of its device_key or one of its serial (the
	// predecessor itself is checked above).
	if pred.ReplacesID != 0 {
		var loop bool
		if err := q.QueryRowContext(ctx, replacesChain, pred.ReplacesID, d.ID, d.DeviceKey, d.Serial, d.Serial).Scan(&loop); err != nil {
			return nil, fmt.Errorf("store: replaces: %w", err)
		}
		if loop {
			return ErrReplacesLoop, nil
		}
	}
	var other int64
	err = q.QueryRowContext(ctx, `SELECT id FROM devices WHERE replaces_id = ? AND id <> ? AND deleted_at IS NULL LIMIT 1`, pred.ID, d.ID).Scan(&other)
	switch {
	case err == nil:
		return ErrReplacesTaken, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("store: replaces: %w", err)
	}
	if pred.Provisional && pred.EndedAt == "" {
		return ErrPredecessorUnanswered, nil
	}
	return nil, nil
}

// Predecessors lists the lives the live device life id may replace
// (AP Apartments v1.4, Block 3, D48-A): the lives of every Cube the store
// keeps that replacesRules accepts, so that a link to each of them is
// accepted too; an ended or hidden life of another device on another
// Cube may be a predecessor (R11 refuses only the same device there). The
// life the device replaces already is left out: linking it again would
// write a second device_replaces line. What only the server knows, that a
// life active on another Cube is refused (replaces_active_other_cube), is
// the server's to leave out. It returns the lives by their row id, oldest
// first.
func (s *Store) Predecessors(ctx context.Context, id int64) ([]Device, error) {
	d, ok, err := s.deviceWhere(ctx, s.db, `id = ? AND ended_at IS NULL AND merged_into IS NULL AND deleted_at IS NULL`, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotLive
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+deviceColumns+` FROM devices
		WHERE id <> ? AND merged_into IS NULL AND deleted_at IS NULL ORDER BY id`, d.ID)
	if err != nil {
		return nil, fmt.Errorf("store: predecessors: %w", err)
	}
	var all []Device
	for rows.Next() {
		p, err := scanDevice(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: predecessors: %w", err)
		}
		all = append(all, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("store: predecessors: %w", err)
	}
	rows.Close()
	var out []Device
	for _, p := range all {
		if p.ID == d.ReplacesID {
			continue
		}
		refusal, err := s.replacesRules(ctx, s.db, d, p)
		if err != nil {
			return nil, err
		}
		if refusal == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

// DeviceLife is a device life with the uuids of the lives it points to:
// the one it was merged into, the one it replaces, and the one that
// replaced it ("" for none).
type DeviceLife struct {
	Device
	MergedIntoUUID string
	ReplacesUUID   string
	ReplacedByUUID string
}

// DeviceLives lists every life of the device d on every Cube the store
// keeps: the rows of its device_key, and of its serial too (S4: a life
// under another key_tenant is the same device), oldest first.
func (s *Store) DeviceLives(ctx context.Context, d Device) ([]DeviceLife, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+deviceColumns+`,
			coalesce((SELECT m.uuid FROM devices m WHERE m.id = d.merged_into), ''),
			coalesce((SELECT p.uuid FROM devices p WHERE p.id = d.replaces_id), ''),
			coalesce((SELECT r.uuid FROM devices r WHERE r.replaces_id = d.id AND r.deleted_at IS NULL ORDER BY r.id DESC LIMIT 1), '')
		FROM devices d
		WHERE (d.device_key = ? OR (? <> '' AND d.serial = ? COLLATE NOCASE)) AND d.deleted_at IS NULL
		ORDER BY d.started_at, d.id`, d.DeviceKey, d.Serial, d.Serial)
	if err != nil {
		return nil, fmt.Errorf("store: device lives: %w", err)
	}
	defer rows.Close()
	var out []DeviceLife
	for rows.Next() {
		var l DeviceLife
		var life, provisional int64
		var roomID, mergedInto, replacesID sql.NullInt64
		var endedAt sql.NullString
		if err := rows.Scan(&l.ID, &l.UUID, &l.DeviceKey, &l.KeyTenant, &life, &l.Serial, &l.RFAddress, &l.Type,
			&l.CubeName, &l.CubeID, &roomID, &l.StartedAt, &endedAt, &provisional, &mergedInto, &replacesID, &l.ReplacedAs,
			&l.MergedIntoUUID, &l.ReplacesUUID, &l.ReplacedByUUID); err != nil {
			return nil, fmt.Errorf("store: device lives: %w", err)
		}
		l.Life, l.RoomID, l.EndedAt, l.Provisional = uint16(life), roomID.Int64, endedAt.String, provisional != 0
		l.MergedInto, l.ReplacesID = mergedInto.Int64, replacesID.Int64
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: device lives: %w", err)
	}
	return out, nil
}

// SetReplaces links the live device life id to the predecessor life of
// uuid, another device it replaces, answers a provisional life as new,
// and ends the predecessor's life where it is live (D24.1), as end says:
// its end now, in end.Room, and how it was replaced. The refusals are
// replacesCheck's. A life that replaced another before replaces this one
// from now on; the one it replaced stays ended. It returns the life and
// the predecessor as it was before.
func (s *Store) SetReplaces(ctx context.Context, id int64, uuid string, end ReplaceEnd) (Device, Device, error) {
	if err := s.writable(); err != nil {
		return Device{}, Device{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
	}
	defer tx.Rollback()
	d, err := liveIn(ctx, s, tx, id)
	if err != nil {
		return Device{}, Device{}, err
	}
	pred, err := s.replacesCheck(ctx, tx, d, uuid)
	if err != nil {
		return Device{}, Device{}, err
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET replaces_id = ?, provisional = 0, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
		pred.ID, now, s.nodeID, d.ID); err != nil {
		return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
	}
	switch {
	case pred.EndedAt != "":
		// Ended already: by the sync, as a removal's run's write of the
		// metadata may end it first, or long before. Its end and its room
		// stay; how it was replaced is written once.
		as := end.As
		if as == "" {
			as = ReplacedEnded
		}
		if pred.ReplacedAs == "" {
			if _, err := tx.ExecContext(ctx, `UPDATE devices SET replaced_as = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
				as, now, s.nodeID, pred.ID); err != nil {
				return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
			}
		}
	case end.KeepRoom:
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET ended_at = ?, replaced_as = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
			now, end.As, now, s.nodeID, pred.ID); err != nil {
			return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
		}
	default:
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET ended_at = ?, replaced_as = ?, room_id = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
			now, end.As, nullID(end.Room), now, s.nodeID, pred.ID); err != nil {
			return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
		}
	}
	if end.Labels {
		// The successor takes the predecessor's labels with its name
		// (D24.3, D25; AP Apartments v1.4, Block 5): store only.
		if _, err := s.copyDeviceLabels(ctx, tx, pred.ID, d.ID, true, true); err != nil {
			return Device{}, Device{}, err
		}
	}
	if end.Name != "" {
		// The sync may have taken the name the replacement gave it in
		// room 0 already; the ended life keeps the one it had.
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET cube_name = ? WHERE id = ?`, end.Name, pred.ID); err != nil {
			return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Device{}, Device{}, fmt.Errorf("store: replaces: %w", err)
	}
	d.ReplacesID, d.Provisional = pred.ID, false
	return d, pred, nil
}

// NewLifeOnMove ends the live device life id in the room of row fromRoom,
// where it lived (the sync may have moved its row on already), and starts
// its next life in the room of row toRoom (0 for none), as a move between
// rooms answered "new" does: the same key, key_tenant, Cube part, serial,
// radio address, type and name, the life number the next over every row
// of the device on its Cube (C1). A provisional life, a re-pairing nobody
// has answered, is refused (ErrUnanswered): ended, it would leave the
// answered lives and the revivable one as they were (B10) only by
// staying provisional, and its answer comes first. It returns the new
// life.
func (s *Store) NewLifeOnMove(ctx context.Context, id, fromRoom, toRoom int64) (Device, error) {
	if err := s.writable(); err != nil {
		return Device{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	defer tx.Rollback()
	d, err := liveIn(ctx, s, tx, id)
	if err != nil {
		return Device{}, err
	}
	if d.Provisional {
		return Device{}, ErrUnanswered
	}
	var next int64
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(life), -1) + 1 FROM devices WHERE cube_id = ? AND (device_key = ? OR serial = ?)`,
		d.CubeID, d.DeviceKey, d.Serial).Scan(&next); err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	if next > MaxLife {
		return Device{}, fmt.Errorf("store: new life: device life %d above %d", next, MaxLife)
	}
	uuid, err := uuidWithLife(d.UUID, uint16(next))
	if err != nil {
		return Device{}, err
	}
	now := s.nowText()
	// The ended row keeps its provisional flag as it is (0, the check
	// above): an end never answers a life.
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET ended_at = ?, room_id = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE id = ?`,
		now, nullID(fromRoom), now, s.nodeID, d.ID); err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, provisional, created_at, updated_at, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		uuid, d.DeviceKey, d.KeyTenant, next, d.Serial, d.RFAddress, d.Type, d.CubeName, d.CubeID, nullID(toRoom), now, now, now, s.nodeID)
	if err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	newID, err := res.LastInsertId()
	if err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	// The new life starts with the labels of the one that ended
	// (AP Apartments v1.4, Block 5, D13-A).
	if _, err := s.copyDeviceLabels(ctx, tx, d.ID, newID, false, false); err != nil {
		return Device{}, err
	}
	out, _, err := s.deviceWhere(ctx, tx, `id = ?`, newID)
	if err != nil {
		return Device{}, err
	}
	if err := tx.Commit(); err != nil {
		return Device{}, fmt.Errorf("store: new life: %w", err)
	}
	return out, nil
}

// uuidWithLife is a device uuid with another life in its low 14 bits:
// the same device and Cube parts, so that a life the store continues
// keeps the prefix of the row it continues (C3).
func uuidWithLife(uuid string, life uint16) (string, error) {
	if life > MaxLife {
		return "", fmt.Errorf("store: device life %d above %d", life, MaxLife)
	}
	raw, err := hex.DecodeString(strings.ReplaceAll(uuid, "-", ""))
	if err != nil || len(raw) != 16 {
		return "", fmt.Errorf("store: device uuid %q is no uuid", uuid)
	}
	var b [16]byte
	copy(b[:], raw)
	lo := binary.BigEndian.Uint64(b[8:16])
	lo = lo&^uint64(1<<lifeBits-1) | uint64(life)
	binary.BigEndian.PutUint64(b[8:16], lo)
	return uuidText(b), nil
}

// LifeSource is where a device life's settings are restored from (AP
// Apartments v1.1, Block 2, step 4): the life whose serial the stored
// backups name, on its Cube, and the time the settings were last its,
// before which a backup holds them (zero for no bound).
type LifeSource struct {
	Device Device
	// Revived says that the life was revived, Device the life itself;
	// else Device is the predecessor it replaces.
	Revived bool
	Before  time.Time
}

// LifeSourceOf finds the source of a device life's settings: the
// predecessor it replaces, its settings until the predecessor's end (no
// bound for a predecessor still live); else, for a revived life, the
// life itself, its settings until the re-pairing that the newest row
// merged into it started. ok is false for a life that neither replaces
// another nor was revived.
func (s *Store) LifeSourceOf(ctx context.Context, d Device) (LifeSource, bool, error) {
	if d.ReplacesID != 0 {
		pred, ok, err := s.deviceWhere(ctx, s.db, `id = ?`, d.ReplacesID)
		if err != nil || !ok {
			return LifeSource{}, false, err
		}
		src := LifeSource{Device: pred}
		if pred.EndedAt != "" {
			src.Before = parseTime(sql.NullString{String: pred.EndedAt, Valid: true})
		}
		return src, true, nil
	}
	merged, ok, err := s.deviceWhere(ctx, s.db, `merged_into = ? AND deleted_at IS NULL ORDER BY started_at DESC, id DESC`, d.ID)
	if err != nil || !ok {
		return LifeSource{}, false, err
	}
	return LifeSource{Device: d, Revived: true, Before: parseTime(sql.NullString{String: merged.StartedAt, Valid: true})}, true, nil
}
