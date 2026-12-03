// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Devices (AP Apartments v1.1, Block 1; docs/store.md section 5,
// migration 0106): one row per device life, a physical device on one Cube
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
}

const deviceColumns = `id, uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, ended_at, provisional, merged_into, replaces_id`

func scanDevice(row scanner) (Device, error) {
	var d Device
	var life int64
	var provisional int64
	var roomID, mergedInto, replacesID sql.NullInt64
	var endedAt sql.NullString
	if err := row.Scan(&d.ID, &d.UUID, &d.DeviceKey, &d.KeyTenant, &life, &d.Serial, &d.RFAddress, &d.Type,
		&d.CubeName, &d.CubeID, &roomID, &d.StartedAt, &endedAt, &provisional, &mergedInto, &replacesID); err != nil {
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
// metadata: its serial, radio address, type, name and room number.
type DeviceInput struct {
	Serial    string
	RFAddress string
	Type      string
	Name      string
	RoomID    uint8 // the Cube's room number; 0 for none
}

// SyncDevices brings a Cube's devices in step with the metadata: a device
// the Cube names gets a live row (a new life, or a revival of the last
// ended one), one it leaves out is ended, and a name or a room change
// updates the row. It returns the live rows afterwards; a store opened
// read-only returns them unchanged.
func (s *Store) SyncDevices(ctx context.Context, cubeID int64, cubeSerial string, in []DeviceInput) ([]Device, error) {
	if s.readOnly {
		return s.Devices(ctx, cubeID)
	}
	tenant, err := s.TenantID()
	if err != nil {
		return nil, fmt.Errorf("store: devices: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: devices: %w", err)
	}
	defer tx.Rollback()
	now := s.nowText()
	// The room rows, by the Cube's room number, for the room_id column.
	rooms, err := s.rooms(ctx, tx, cubeID)
	if err != nil {
		return nil, err
	}
	roomByNumber := map[uint8]int64{}
	for _, r := range rooms {
		roomByNumber[r.RoomID] = r.ID
	}
	// The live rows, by radio address.
	live, err := s.devices(ctx, tx, cubeID)
	if err != nil {
		return nil, err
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
			return nil, fmt.Errorf("store: devices: %w", err)
		}
	}
	// Add or update the lives the Cube names. A device whose serial is
	// blank, or repeats another's in this batch, is skipped with a Warn
	// naming the Cube and the radio address, never the serial, so that
	// the other devices still sync (B2).
	seen := map[string]bool{}
	for _, d := range in {
		sn := strings.ToUpper(strings.TrimSpace(strings.Trim(d.Serial, "\x00")))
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
				return nil, err
			}
			key, keyTenant, provisional := deviceKey(tenant, sn), tenant, 0
			if ok {
				key, keyTenant, provisional = revive.DeviceKey, revive.KeyTenant, 1
			}
			uuid, err := deviceUUID(key, cubeKey(keyTenant, cubeSerial), nextLife)
			if err != nil {
				return nil, err
			}
			roomID := nullID(roomByNumber[d.RoomID])
			if _, err := tx.ExecContext(ctx, `INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, provisional, created_at, updated_at, origin)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid, key, keyTenant, int(nextLife), sn, d.RFAddress, d.Type, d.Name, cubeID, roomID, now, provisional, now, now, s.nodeID); err != nil {
				return nil, fmt.Errorf("store: devices: %w", err)
			}
			continue
		}
		// A live row: update the name and the room where they changed.
		roomID := roomByNumber[d.RoomID]
		if cur.CubeName == d.Name && cur.RoomID == roomID {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET cube_name = ?, room_id = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
			WHERE id = ?`, d.Name, nullID(roomID), now, s.nodeID, cur.ID); err != nil {
			return nil, fmt.Errorf("store: devices: %w", err)
		}
	}
	out, err := s.devices(ctx, tx, cubeID)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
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
