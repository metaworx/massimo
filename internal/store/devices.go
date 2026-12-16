// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Devices (AP Apartments v1.1, Block 1; docs/store.md section 5,
// migration 0300): one row per device life, a physical device on one Cube
// from one pairing to its removal. The server keeps the rows in step with
// the Cube's metadata (SyncDevices): a device the Cube names gets a row,
// one it forgets is ended, and a device that comes back after a factory
// reset is a new life, or a revival of the last ended one (Block 2).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrKeyClash is a device_key already held by another serial, refused by
// SyncDevices (AP Apartments v1.1, Block 1, step 3).
var ErrKeyClash = errors.New("store: devices: a device_key already holds another serial")

// The refusals of the answers to a device's life (AP Apartments v1.1,
// Block 2): ReviveLife, AnswerNewLife, SetReplaces and NewLifeOnMove.
var (
	// ErrNoDevice is a device life the store has no row of.
	ErrNoDevice = errors.New("store: devices: no such device life")
	// ErrNotLive is a life that has ended or was merged into another.
	ErrNotLive = errors.New("store: devices: the device life is not live")
	// ErrNotProvisional is a life whose re-pairing is answered already.
	ErrNotProvisional = errors.New("store: devices: the device life is answered already")
	// ErrUnanswered is a provisional life, a re-pairing nobody has
	// answered, that a move asked to end: it is answered first (R1).
	ErrUnanswered = errors.New("store: devices: the device life is a re-pairing not yet answered")
	// ErrNotRevivable is a life number that is not the last ended,
	// answered life of the device on its Cube.
	ErrNotRevivable = errors.New("store: devices: not the device's last ended life")
	// ErrNoPredecessor is a predecessor's uuid the store has no row of.
	ErrNoPredecessor = errors.New("store: devices: no such predecessor")
	// ErrReplacesSelf is a life named as its own predecessor.
	ErrReplacesSelf = errors.New("store: devices: a device life cannot replace itself")
	// ErrReplacesSameDevice is a predecessor that is a life of the same
	// physical device, its device_key the same: that is a revival.
	ErrReplacesSameDevice = errors.New("store: devices: a device cannot replace a life of its own")
	// ErrReplacesLoop is a predecessor whose own chain of predecessors
	// leads back to the device.
	ErrReplacesLoop = errors.New("store: devices: the replacement would make a loop")
	// ErrReplacesTaken is a predecessor another device replaces already.
	ErrReplacesTaken = errors.New("store: devices: another device replaces that life already")
	// ErrReplacesOtherCube is a predecessor of the same physical device,
	// its device_key or its serial the same, on another Cube: lives on
	// different Cubes are kept apart (AP Apartments v1.2, R11).
	ErrReplacesOtherCube = errors.New("store: devices: a life of the same device on another Cube cannot be replaced")
	// ErrReplacesOtherType is a predecessor of another type family than
	// the device: the radiator thermostats are one family, and the wall
	// thermostat, the shutter contact and the eco switch one each (AP
	// Apartments v1.4, Block 3, D48-A). The error is a *ReplacesTypeError.
	ErrReplacesOtherType = errors.New("store: devices: a device replaces only a device of its own type family")
	// ErrPredecessorUnanswered is a predecessor that is a re-pairing
	// nobody has answered: it is answered first (AP Apartments v1.2,
	// Block 2a).
	ErrPredecessorUnanswered = errors.New("store: devices: the predecessor is a re-pairing not yet answered")
)

// How a replacement ended a predecessor's life (devices.replaced_as, AP
// Apartments v1.2, Block 2a, D24): it had ended already, it was an open
// life the Cube's visible list did not show, it was taken out of its room
// into room 0 and kept paired, or it was unpaired from the Cube.
const (
	ReplacedEnded  = "ended"
	ReplacedHidden = "hidden"
	ReplacedRoom0  = "room0"
	ReplacedRemove = "remove"
)

// rowQuerier is a *sql.DB or a *sql.Tx, for a query of one row.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Device is one row of devices.
type Device struct {
	ID          int64
	UUID        string
	DeviceKey   []byte
	KeyTenant   string
	Life        uint16
	Serial      string
	RFAddress   string
	Type        string
	CubeName    string
	CubeID      int64
	RoomID      int64 // the rooms.id now; 0 for none
	StartedAt   string
	EndedAt     string // "" for a live life
	Provisional bool
	MergedInto  int64
	ReplacesID  int64
	// ReplacedAs is how a replacement ended the life (ReplacedEnded,
	// ReplacedHidden, ReplacedRoom0, ReplacedRemove); "" for a life no
	// replacement ended (migration 0301).
	ReplacedAs string
}

const deviceColumns = `id, uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, ended_at, provisional, merged_into, replaces_id, replaced_as`

func scanDevice(row scanner) (Device, error) {
	var d Device
	var life int64
	var provisional int64
	var roomID, mergedInto, replacesID sql.NullInt64
	var endedAt sql.NullString
	if err := row.Scan(&d.ID, &d.UUID, &d.DeviceKey, &d.KeyTenant, &life, &d.Serial, &d.RFAddress, &d.Type,
		&d.CubeName, &d.CubeID, &roomID, &d.StartedAt, &endedAt, &provisional, &mergedInto, &replacesID, &d.ReplacedAs); err != nil {
		return Device{}, err
	}
	d.Life = uint16(life)
	d.RoomID = roomID.Int64
	d.EndedAt = endedAt.String
	d.Provisional = provisional != 0
	d.MergedInto = mergedInto.Int64
	d.ReplacesID = replacesID.Int64
	return d, nil
}

// DeviceInput is what SyncDevices learns of a device from the Cube's
// metadata: its serial, radio address, type, name and room number,
// whether the Cube's visible list leaves it out (Hidden: the hidden list
// or the hidden room), and whether it is parked (Parked: in room 0 under
// the name a replacement gives a predecessor it keeps paired, AP
// Apartments v1.2, Block 2a).
type DeviceInput struct {
	Serial    string
	RFAddress string
	Type      string
	Name      string
	RoomID    uint8 // the Cube's room number; 0 for none
	Hidden    bool
	Parked    bool
}

// DeviceSerial is a device's serial from the Cube as the store keeps it:
// the NULs that pad it dropped, trimmed, upper case. A name made of it,
// as a parked predecessor's (AP Apartments v1.2, D24.2), is compared with
// it so.
func DeviceSerial(sn string) string {
	return strings.ToUpper(strings.TrimSpace(strings.Trim(sn, "\x00")))
}

// Return is a replaced device seen again (AP Apartments v1.2, Block 2a,
// D24.5): the new life the sync started for it, its life that a
// replacement ended while it was hidden or kept paired in room 0, and the
// uuid of the life that replaced it.
type Return struct {
	Device    Device
	Replaced  Device
	Successor string
}

// SyncDevices brings a Cube's devices in step with the metadata
// (SyncDevicesReturns), and returns the live rows afterwards.
func (s *Store) SyncDevices(ctx context.Context, cubeID int64, cubeSerial string, in []DeviceInput) ([]Device, error) {
	rows, _, err := s.SyncDevicesReturns(ctx, cubeID, cubeSerial, in)
	return rows, err
}

// SyncDevicesReturns brings a Cube's devices in step with the metadata: a
// device the Cube names gets a live row (a new life, or a revival of the
// last ended one), one it leaves out is ended, and a name or a room
// change updates the row. A device whose last life another device
// replaces is offered no revival: its new life is answered (D24.4). Where
// a replacement ended that life while the device was hidden or kept
// paired in room 0, the new life is a return (D24.5), which it lists; such
// a device that is still hidden gets no life until the visible list shows
// it again. It returns the live rows afterwards; a store opened read-only
// returns them unchanged.
func (s *Store) SyncDevicesReturns(ctx context.Context, cubeID int64, cubeSerial string, in []DeviceInput) ([]Device, []Return, error) {
	if s.readOnly {
		rows, err := s.Devices(ctx, cubeID)
		return rows, nil, err
	}
	tenant, err := s.TenantID()
	if err != nil {
		return nil, nil, fmt.Errorf("store: devices: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("store: devices: %w", err)
	}
	defer tx.Rollback()
	now := s.nowText()
	// The room rows, by the Cube's room number, for the room_id column.
	rooms, err := s.rooms(ctx, tx, cubeID)
	if err != nil {
		return nil, nil, err
	}
	roomByNumber := map[uint8]int64{}
	for _, r := range rooms {
		roomByNumber[r.RoomID] = r.ID
	}
	// The live rows, by radio address.
	live, err := s.devices(ctx, tx, cubeID)
	if err != nil {
		return nil, nil, err
	}
	byRF := map[string]Device{}
	for _, d := range live {
		byRF[d.RFAddress] = d
	}
	named := map[string]DeviceInput{}
	for _, d := range in {
		named[d.RFAddress] = d
	}
	// End the lives the Cube no longer names.
	for _, d := range live {
		if _, ok := named[d.RFAddress]; ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET ended_at = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
			WHERE id = ? AND ended_at IS NULL`, now, now, s.nodeID, d.ID); err != nil {
			return nil, nil, fmt.Errorf("store: devices: %w", err)
		}
	}
	var returns []Return
	// Add or update the lives the Cube names. A device whose serial is
	// blank, or repeats another's in this batch, is skipped with a Warn
	// naming the Cube and the radio address, never the serial, so that
	// the other devices still sync (B2).
	seen := map[string]bool{}
	for _, d := range in {
		sn := DeviceSerial(d.Serial)
		if len(sn) != 10 || seen[sn] {
			s.log.Warn("device not kept in step with the cube: the serial is blank or repeats another's", "cube", cubeSerial, "rf", d.RFAddress)
			continue
		}
		seen[sn] = true
		d.Serial = sn
		cur, ok := byRF[d.RFAddress]
		if !ok {
			// A new device, or one back after a forget: a new life, or a
			// revival of the last ended one (Block 2 answers it; here the
			// provisional life is made where there is an answered ended
			// life to revive, and a plain life where there is none). A life
			// matched under an old key_tenant continues with that row's own
			// key, key_tenant and Cube key (C3), and its number is the next
			// one over every row of the device's keys (C1). A clashing
			// device is skipped with a Warn (C2).
			revive, nextLife, ok, err := s.lastLife(ctx, tx, cubeID, tenant, sn)
			if err != nil {
				if errors.Is(err, ErrKeyClash) {
					s.log.Warn("device not kept in step with the cube: a device_key already holds another serial", "cube", cubeSerial, "rf", d.RFAddress)
					continue
				}
				return nil, nil, err
			}
			key, keyTenant, provisional := deviceKey(tenant, sn), tenant, 0
			var back *Return
			if ok {
				key, keyTenant = revive.DeviceKey, revive.KeyTenant
				back, provisional, err = s.afterReplacement(ctx, tx, revive, d)
				if err != nil {
					return nil, nil, err
				}
				if provisional < 0 {
					continue // still as its replacement left it: no life yet
				}
			}
			uuid, err := deviceUUID(key, cubeKey(keyTenant, cubeSerial), nextLife)
			if err != nil {
				return nil, nil, err
			}
			roomID := nullID(roomByNumber[d.RoomID])
			res, err := tx.ExecContext(ctx, `INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, provisional, created_at, updated_at, origin)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid, key, keyTenant, int(nextLife), sn, d.RFAddress, d.Type, d.Name, cubeID, roomID, now, provisional, now, now, s.nodeID)
			if err != nil {
				return nil, nil, fmt.Errorf("store: devices: %w", err)
			}
			if ok {
				// The same device's next life starts with the last life's
				// labels (AP Apartments v1.4, Block 5, D13-A), unless that
				// life was replaced: its labels went to the successor, and
				// a copy would give two devices the same names. A revival
				// reads the revived life's through merged_into instead.
				replaced, err := s.hasSuccessor(ctx, tx, revive.ID)
				if err != nil {
					return nil, nil, err
				}
				if !replaced {
					newID, err := res.LastInsertId()
					if err != nil {
						return nil, nil, fmt.Errorf("store: devices: %w", err)
					}
					if _, err := s.copyDeviceLabels(ctx, tx, revive.ID, newID, false, false); err != nil {
						return nil, nil, err
					}
				}
			}
			if back != nil {
				if back.Device, _, err = s.deviceWhere(ctx, tx, `uuid = ?`, uuid); err != nil {
					return nil, nil, err
				}
				returns = append(returns, *back)
			}
			continue
		}
		// A live row: update the name and the room where they changed.
		// A parked device's row keeps the name and the room it had
		// before a replacement parked it: the replacement ends its life
		// with them, and a replacement run again after one that stopped
		// past the Cube's writes finds them there (T2).
		if d.Parked {
			continue
		}
		roomID := roomByNumber[d.RoomID]
		if cur.CubeName == d.Name && cur.RoomID == roomID {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET cube_name = ?, room_id = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
			WHERE id = ?`, d.Name, nullID(roomID), now, s.nodeID, cur.ID); err != nil {
			return nil, nil, fmt.Errorf("store: devices: %w", err)
		}
	}
	out, err := s.devices(ctx, tx, cubeID)
	if err != nil {
		return nil, nil, err
	}
	return out, returns, tx.Commit()
}

// afterReplacement decides the life a device seen without a live row
// starts, whose last ended, answered life on the Cube is last (AP
// Apartments v1.2, Block 2a): where no other life replaces last, a
// provisional life that may revive it (provisional 1); where one does, an
// answered life (0, D24.4), and where the replacement ended last while the
// device was hidden or kept paired in room 0, a return (D24.5) once the
// visible list shows it outside room 0: while it is hidden, or still in
// room 0 where the replacement parked it, it starts no life yet
// (provisional -1).
func (s *Store) afterReplacement(ctx context.Context, tx *sql.Tx, last Device, d DeviceInput) (*Return, int, error) {
	var successor string
	err := tx.QueryRowContext(ctx, `SELECT uuid FROM devices WHERE replaces_id = ? AND deleted_at IS NULL ORDER BY id DESC LIMIT 1`, last.ID).Scan(&successor)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, 1, nil
	case err != nil:
		return nil, 0, fmt.Errorf("store: devices: %w", err)
	}
	switch last.ReplacedAs {
	case ReplacedHidden:
		if d.Hidden {
			return nil, -1, nil
		}
	case ReplacedRoom0:
		if d.Hidden || d.RoomID == 0 {
			return nil, -1, nil
		}
	default:
		return nil, 0, nil
	}
	return &Return{Replaced: last, Successor: successor}, 0, nil
}

// Devices returns a Cube's live devices, by radio address.
func (s *Store) Devices(ctx context.Context, cubeID int64) ([]Device, error) {
	return s.devices(ctx, s.db, cubeID)
}

func (s *Store) devices(ctx context.Context, q interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, cubeID int64) ([]Device, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+deviceColumns+` FROM devices
		WHERE cube_id = ? AND ended_at IS NULL AND merged_into IS NULL AND deleted_at IS NULL ORDER BY rf_address`, cubeID)
	if err != nil {
		return nil, fmt.Errorf("store: devices: %w", err)
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, fmt.Errorf("store: devices: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) lastEndedLife(ctx context.Context, q rowQuerier, cubeID int64, key []byte) (Device, bool, error) {
	row := q.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices
		WHERE cube_id = ? AND device_key = ? AND ended_at IS NOT NULL AND merged_into IS NULL AND provisional = 0 AND deleted_at IS NULL
		ORDER BY life DESC LIMIT 1`, cubeID, key)
	d, err := scanDevice(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, false, nil
	}
	if err != nil {
		return Device{}, false, fmt.Errorf("store: device: %w", err)
	}
	return d, true, nil
}

// lastLife finds a device's revivable life and its next life number, by
// its serial, under the current tenant.id first and then under each
// key_tenant the Cube's rows hold (B4): a restore onto a box with another
// tenant.id still finds the life. A row found under a key whose serial
// differs from serial is a second serial under one device_key, refused as
// ErrKeyClash. nextLife is the maximum over every row of the device's
// keys, whatever their state (C1); revive is the last ended, answered life
// to revive, ok false for none.
func (s *Store) lastLife(ctx context.Context, tx *sql.Tx, cubeID int64, tenant, serial string) (revive Device, nextLife uint16, ok bool, err error) {
	tenants := []string{tenant}
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT key_tenant FROM devices WHERE cube_id = ? AND key_tenant <> ?`, cubeID, tenant)
	if err != nil {
		return Device{}, 0, false, fmt.Errorf("store: devices: %w", err)
	}
	for rows.Next() {
		var kt string
		if err := rows.Scan(&kt); err != nil {
			rows.Close()
			return Device{}, 0, false, fmt.Errorf("store: devices: %w", err)
		}
		tenants = append(tenants, kt)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Device{}, 0, false, fmt.Errorf("store: devices: %w", err)
	}
	rows.Close()
	var keys [][]byte
	for _, kt := range tenants {
		keys = append(keys, deviceKey(kt, serial))
	}
	// The next life, over every row of the device's keys whatever their
	// state (C1): a provisional life that cannot be answered in Block 1
	// must not be given its number again.
	args := make([]any, 0, len(keys)+1)
	args = append(args, cubeID)
	ph := make([]string, len(keys))
	for i, k := range keys {
		ph[i] = "?"
		args = append(args, k)
	}
	var next int64
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(life), -1) + 1 FROM devices WHERE cube_id = ? AND device_key IN (`+strings.Join(ph, ",")+`)`, args...).Scan(&next); err != nil {
		return Device{}, 0, false, fmt.Errorf("store: devices: %w", err)
	}
	nextLife = uint16(next)
	// The revivable life: the last ended, answered one, across the keys.
	for _, k := range keys {
		d, found, err := s.lastEndedLife(ctx, tx, cubeID, k)
		if err != nil {
			return Device{}, 0, false, err
		}
		if !found {
			continue
		}
		if d.Serial != "" && !strings.EqualFold(d.Serial, serial) {
			return Device{}, 0, false, ErrKeyClash
		}
		if !ok || d.Life > revive.Life {
			revive, ok = d, true
		}
	}
	return revive, nextLife, ok, nil
}
