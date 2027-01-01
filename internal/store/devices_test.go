// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"
)

// u64bytes is an 8-byte big-endian form of n, for the keyed parts.
func u64bytes(n uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], n)
	return b[:]
}

// The device uuid's fixed vectors, with placeholder serials and a fixed
// tenant: the exact uuid strings hold the layout, so a change of it fails
// here (AP Apartments v1.1, Block 1, step 3).
func TestDeviceUUIDVectors(t *testing.T) {
	t.Parallel()
	dev := deviceKey("tenant-a", "JEQ0000502")
	cube := cubeKey("tenant-a", "KEQ0000100")
	for life, want := range map[uint16]string{
		0:     "10d085a3-e7ae-8079-ba0a-701e3164c000",
		1:     "10d085a3-e7ae-8079-ba0a-701e3164c001",
		16383: "10d085a3-e7ae-8079-ba0a-701e3164ffff",
	} {
		u, err := deviceUUID(dev, cube, life)
		if err != nil {
			t.Fatal(err)
		}
		if u != want {
			t.Errorf("life %d: %q, want %q", life, u, want)
		}
	}
}

// Every device bit, Cube bit and life bit changes the uuid in its own
// place, and the version and the variant hold.
func TestDeviceUUIDBitFlip(t *testing.T) {
	t.Parallel()
	dev := binary.BigEndian.Uint64(deviceKey("tenant-a", "JEQ0000502"))
	cube := binary.BigEndian.Uint64(cubeKey("tenant-a", "KEQ0000100"))
	base, err := deviceUUID(u64bytes(dev), u64bytes(cube), 0)
	if err != nil {
		t.Fatal(err)
	}
	if base[14] != '8' {
		t.Fatalf("the version digit: %q", base)
	}
	if !strings.Contains("89ab", string(base[19])) {
		t.Fatalf("the variant: %q", base)
	}
	for i := 0; i < deviceKeyBits; i++ {
		u, err := deviceUUID(u64bytes(dev^(1<<uint(i))), u64bytes(cube), 0)
		if err != nil {
			t.Fatal(err)
		}
		if u == base {
			t.Errorf("device bit %d does not change the uuid", i)
		}
	}
	for i := 0; i < cubeKeyBits; i++ {
		u, err := deviceUUID(u64bytes(dev), u64bytes(cube^(1<<uint(i))), 0)
		if err != nil {
			t.Fatal(err)
		}
		if u == base {
			t.Errorf("Cube bit %d does not change the uuid", i)
		}
	}
	for i := 0; i < lifeBits; i++ {
		u, err := deviceUUID(u64bytes(dev), u64bytes(cube), 1<<uint(i))
		if err != nil {
			t.Fatal(err)
		}
		if u == base {
			t.Errorf("life bit %d does not change the uuid", i)
		}
	}
}

// A life above 16383 is refused; 16383 is the last accepted.
func TestDeviceUUIDLifeBound(t *testing.T) {
	t.Parallel()
	dev := deviceKey("tenant-a", "JEQ0000502")
	cube := cubeKey("tenant-a", "KEQ0000100")
	if _, err := deviceUUID(dev, cube, 16383); err != nil {
		t.Fatalf("life 16383: %v", err)
	}
	if _, err := deviceUUID(dev, cube, 16384); err == nil {
		t.Fatal("life 16384 accepted")
	}
}

// The device uuid's layout: the device part spans the first 60 bits, so
// every uuid of one physical device starts with the same 18 characters,
// the version digit fixed; the Cube part and the life follow.
func TestDeviceUUIDLayout(t *testing.T) {
	t.Parallel()
	dev := deviceKey("tenant-a", "JEQ0000502")
	cube := cubeKey("tenant-a", "KEQ0000100")
	u0, err := deviceUUID(dev, cube, 0)
	if err != nil {
		t.Fatal(err)
	}
	u1, err := deviceUUID(dev, cube, 1)
	if err != nil {
		t.Fatal(err)
	}
	// The version digit is 8, in the third group's first character.
	if u0[14] != '8' || u1[14] != '8' {
		t.Fatalf("version digit: %q %q", u0, u1)
	}
	// The device part is the same prefix.
	if u0[:18] != u1[:18] {
		t.Fatalf("the device prefix differs: %q %q", u0[:18], u1[:18])
	}
	// The life differs.
	if u0 == u1 {
		t.Fatalf("two lives share a uuid: %q", u0)
	}
	// A different device has a different prefix.
	other := deviceKey("tenant-a", "JEQ0000503")
	if u, err := deviceUUID(other, cube, 0); err != nil {
		t.Fatal(err)
	} else if u[:18] == u0[:18] {
		t.Fatalf("two devices share a prefix: %q", u0[:18])
	}
	// A different Cube keeps the device prefix but changes the rest.
	cube2 := cubeKey("tenant-a", "KEQ0000200")
	u2, err := deviceUUID(dev, cube2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if u2[:18] != u0[:18] {
		t.Fatalf("the device prefix changed across Cubes: %q %q", u2[:18], u0[:18])
	}
	if u2 == u0 {
		t.Fatalf("two Cubes share a uuid: %q", u0)
	}
}

// The keyed parts are keyed by tenant.id: a different tenant gives a
// different key, and the key is case-insensitive in the serial.
func TestDeviceKeyTenant(t *testing.T) {
	t.Parallel()
	a := deviceKey("tenant-a", "JEQ0000502")
	b := deviceKey("tenant-b", "JEQ0000502")
	if hex.EncodeToString(a) == hex.EncodeToString(b) {
		t.Fatalf("two tenants share a device key: %x", a)
	}
	upper := deviceKey("tenant-a", "jeq0000502")
	if hex.EncodeToString(a) != hex.EncodeToString(upper) {
		t.Fatalf("the key is not case-insensitive: %x %x", a, upper)
	}
}

// SyncDevices makes a life for a device the Cube names, ends one it
// leaves out, and updates the name and the room of a live one.
func TestSyncDevices(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The room rows, so that room_id resolves.
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "shutter_contact", Name: "Window", RoomID: 2},
	}
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("two devices, got %d", len(rows))
	}
	byRF := map[string]Device{}
	for _, d := range rows {
		byRF[d.RFAddress] = d
	}
	bad := byRF["0a0102"]
	if bad.Life != 0 || bad.Serial != "JEQ0000502" || bad.CubeName != "Bad" || bad.RoomID == 0 || bad.Provisional {
		t.Fatalf("the first life: %+v", bad)
	}
	// A name and a room change update the row, not a new life.
	in[0].Name, in[0].RoomID = "Bath", 2
	rows, err = s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("still two devices, got %d", len(rows))
	}
	for _, d := range rows {
		if d.RFAddress == "0a0102" && (d.CubeName != "Bath" || d.Life != 0) {
			t.Fatalf("the moved device: %+v", d)
		}
	}
	// A device the Cube leaves out is ended.
	rows, err = s.SyncDevices(ctx, cube.ID, "KEQ0000100", in[:1])
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("one device left, got %d", len(rows))
	}
	// It comes back as a new life.
	rows, err = s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range rows {
		if d.RFAddress == "0a0103" && d.Life != 1 {
			t.Fatalf("the re-paired device's life: %+v", d)
		}
	}
}

// A device's key matches under another key_tenant: a restore onto a box
// with another tenant.id still finds the ended life, and the re-sighting
// continues it (life 1, provisional) instead of starting a fresh life 0.
func TestDeviceKeyTenantMatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1}}
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	life0 := rows[0]
	// The life ends, then the box's tenant.id becomes another, as a
	// cubes restore onto a box with another tenant.id leaves the row.
	if _, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, TenantIDKey, "tenant-other"); err != nil {
		t.Fatal(err)
	}
	rows, err = s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("one device, got %d", len(rows))
	}
	d := rows[0]
	if d.Life != 1 || !d.Provisional {
		t.Fatalf("the device did not continue its life under the old key_tenant: %+v", d)
	}
	// The continued life keeps the old row's key, key_tenant and prefix (C3).
	if hex.EncodeToString(d.DeviceKey) != hex.EncodeToString(life0.DeviceKey) {
		t.Errorf("the key changed: %x, want %x", d.DeviceKey, life0.DeviceKey)
	}
	if d.KeyTenant != life0.KeyTenant {
		t.Errorf("the key_tenant changed: %q, want %q", d.KeyTenant, life0.KeyTenant)
	}
	if d.UUID[:18] != life0.UUID[:18] {
		t.Errorf("the prefix changed: %q, want %q", d.UUID[:18], life0.UUID[:18])
	}
	// No fresh life 0 started beside the continued one.
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM devices WHERE cube_id = ?`, cube.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 { // the ended life 0 and the continued life 1
		t.Fatalf("lives: %d, want 2", n)
	}
}

// A second serial under one device_key is skipped with a Warn: the
// clashing device gets no row, and the other devices still sync (C2).
func TestSyncDevicesRefusesSecondSerial(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	tenant := mustTenant(t, s)
	// An ended life whose key is JEQ0000502's but whose stored serial is
	// another's: the key hit compares the serial and skips the device.
	insertEndedLife(t, s, cube.ID, tenant, "JEQ0000502", "JEQ0000999", "0a0102", 0)
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Good", RoomID: 1},
	})
	if err != nil {
		t.Fatalf("the sync aborted: %v", err)
	}
	if len(rows) != 1 || rows[0].RFAddress != "0a0103" {
		t.Fatalf("the good device lost: %+v", rows)
	}
}

// A blank serial, and a serial repeated within one batch, are skipped
// with the other devices still synced.
func TestSyncDevicesSkipsBadSerial(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{
		{Serial: "", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Blank", RoomID: 1},
		{Serial: "JEQ0000502", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Good", RoomID: 1},
		{Serial: "JEQ0000502", RFAddress: "0a0104", Type: "radiator_thermostat", Name: "Repeat", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0105", Type: "radiator_thermostat", Name: "Good2", RoomID: 1},
	}
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("two good devices, got %d: %+v", len(rows), rows)
	}
	byRF := map[string]bool{}
	for _, d := range rows {
		byRF[d.RFAddress] = true
	}
	for _, rf := range []string{"0a0103", "0a0105"} {
		if !byRF[rf] {
			t.Errorf("the good device %s lost", rf)
		}
	}
	for _, rf := range []string{"0a0102", "0a0104"} {
		if byRF[rf] {
			t.Errorf("the bad device %s kept", rf)
		}
	}
}

// A device re-paired a second time still syncs: the next life is the
// maximum over every row of the device's keys, whatever their state (C1),
// and the life offered for revival stays the answered one (C5).
func TestSyncDevicesRepairTwice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	a := DeviceInput{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1}
	b := DeviceInput{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Other", RoomID: 1}
	if _, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{a, b}); err != nil {
		t.Fatal(err)
	}
	// Forget a, then re-pair it: life 1, provisional.
	if _, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{b}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{a, b}); err != nil {
		t.Fatal(err)
	}
	// Forget a again and re-pair it again: life 2, provisional (C1).
	if _, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{b}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{a, b})
	if err != nil {
		t.Fatalf("the second re-pairing aborted: %v", err)
	}
	byRF := map[string]Device{}
	for _, d := range rows {
		byRF[d.RFAddress] = d
	}
	if d := byRF["0a0102"]; d.Life != 2 || !d.Provisional {
		t.Fatalf("the twice re-paired device: %+v", d)
	}
	// The life offered for revival is the answered life 0 (C5).
	if last, ok, err := s.lastEndedLife(ctx, s.db, cube.ID, deviceKey(mustTenant(t, s), "JEQ0000502")); err != nil || !ok || last.Life != 0 {
		t.Fatalf("the revivable life: %+v %v %v", last, ok, err)
	}
	// A third sync with another device's rename still works.
	b.Name = "Other renamed"
	if rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", []DeviceInput{a, b}); err != nil {
		t.Fatalf("the third sync: %v", err)
	} else {
		for _, d := range rows {
			if d.RFAddress == "0a0103" && d.CubeName != "Other renamed" {
				t.Fatalf("the rename: %+v", d)
			}
		}
	}
}

// insertEndedLife writes an ended, answered life of a device directly,
// for the tests of a second serial under one key; the key is made with
// keyTenant and keySerial, the stored serial is serial.
func insertEndedLife(t *testing.T, s *Store, cubeID int64, keyTenant, keySerial, serial, rf string, life int) {
	t.Helper()
	ctx := context.Background()
	now := s.nowText()
	uuid, err := deviceUUID(deviceKey(keyTenant, keySerial), cubeKey(keyTenant, "KEQ0000100"), uint16(life))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, started_at, ended_at, provisional, created_at, updated_at, origin)
		VALUES (?, ?, ?, ?, ?, ?, 'radiator_thermostat', 'Old', ?, ?, ?, 0, ?, ?, '')`,
		uuid, deviceKey(keyTenant, keySerial), keyTenant, life, serial, rf, cubeID, now, now, now, now); err != nil {
		t.Fatal(err)
	}
}

func mustTenant(t *testing.T, s *Store) string {
	t.Helper()
	tenant, err := s.TenantID()
	if err != nil {
		t.Fatal(err)
	}
	if tenant == "" {
		t.Fatal("no tenant.id")
	}
	return tenant
}

// The log's room_id and device_id are written with the row, and read back.
func TestEventRoomAndDevice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	cube, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1}}
	rows, err := s.SyncDevices(ctx, cube.ID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	dev := rows[0]
	if err := s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0102", Serial: "JEQ0000502",
		Data: []byte(`{"kind":"state"}`), RoomID: dev.RoomID, DeviceID: dev.ID}); err != nil {
		t.Fatal(err)
	}
	evs, err := s.Events(ctx, EventQuery{CubeID: cube.ID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || evs[0].RoomID != dev.RoomID || evs[0].DeviceID != dev.ID {
		t.Fatalf("the event's room and device: %+v", evs)
	}
}

// The uuid's text form is a valid UUID shape.
func TestDeviceUUIDShape(t *testing.T) {
	t.Parallel()
	u, err := deviceUUID(deviceKey("t", "JEQ0000502"), cubeKey("t", "KEQ0000100"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(u) != 36 || u[8] != '-' || u[13] != '-' || u[18] != '-' || u[23] != '-' {
		t.Fatalf("not a uuid: %q", u)
	}
	if strings.ContainsAny(u, "ghijklmnopqrstuvwxyz") {
		t.Fatalf("not hex: %q", u)
	}
}
