// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

// livesCube is a store with a Cube, rooms 1 and 2, and devices a and b
// in room 1, each at life 0.
func livesCube(t *testing.T) (*Store, int64, []DeviceInput) {
	t.Helper()
	ctx := context.Background()
	s := openFresh(t, t.TempDir())
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000100", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, c.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Flur", RoomID: 1},
	}
	if _, err := s.SyncDevices(ctx, c.ID, "KEQ0000100", in); err != nil {
		t.Fatal(err)
	}
	return s, c.ID, in
}

// liveAt is the live life at rf.
func liveAt(t *testing.T, s *Store, cubeID int64, rf string) Device {
	t.Helper()
	d, ok, err := s.DeviceByRF(context.Background(), cubeID, rf)
	if err != nil || !ok {
		t.Fatalf("no live device at %s: %v", rf, err)
	}
	return d
}

// repaired forgets in[i] and syncs it back, as a re-pairing does: a
// provisional life.
func repaired(t *testing.T, s *Store, cubeID int64, in []DeviceInput, i int) Device {
	t.Helper()
	ctx := context.Background()
	rest := append(append([]DeviceInput(nil), in[:i]...), in[i+1:]...)
	if _, err := s.SyncDevices(ctx, cubeID, "KEQ0000100", rest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncDevices(ctx, cubeID, "KEQ0000100", in); err != nil {
		t.Fatal(err)
	}
	d := liveAt(t, s, cubeID, in[i].RFAddress)
	if !d.Provisional {
		t.Fatalf("the re-paired device is not provisional: %+v", d)
	}
	return d
}

// A revival continues the last ended life: the provisional row is
// merged into it, the ended life is live again at the radio address, and
// a second answer is refused.
func TestReviveLife(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	life0 := liveAt(t, s, cubeID, "0a0102")
	prov := repaired(t, s, cubeID, in, 0)
	last, ok, err := s.RevivableLife(ctx, prov)
	if err != nil || !ok || last.ID != life0.ID || last.EndedAt == "" {
		t.Fatalf("the revivable life: %+v %v %v", last, ok, err)
	}
	if _, err := s.ReviveLife(ctx, prov.ID, 1); !errors.Is(err, ErrNotRevivable) {
		t.Fatalf("revive of another life: %v", err)
	}
	revived, err := s.ReviveLife(ctx, prov.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if revived.ID != life0.ID || revived.EndedAt != "" || revived.RFAddress != "0a0102" || revived.Provisional {
		t.Fatalf("the revived life: %+v", revived)
	}
	if d := liveAt(t, s, cubeID, "0a0102"); d.ID != life0.ID {
		t.Fatalf("the live life is %+v, want life 0", d)
	}
	merged, _, err := s.DeviceByID(ctx, prov.ID)
	if err != nil || merged.MergedInto != life0.ID {
		t.Fatalf("the provisional row: %+v %v", merged, err)
	}
	if _, err := s.ReviveLife(ctx, prov.ID, 0); !errors.Is(err, ErrNotLive) {
		t.Fatalf("a second answer: %v", err)
	}
	if _, err := s.ReviveLife(ctx, life0.ID, 0); !errors.Is(err, ErrNotProvisional) {
		t.Fatalf("a revival of an answered life: %v", err)
	}
	// The next sync keeps the revived life.
	rows, err := s.SyncDevices(ctx, cubeID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range rows {
		if d.RFAddress == "0a0102" && d.ID != life0.ID {
			t.Fatalf("the sync after the revival: %+v", d)
		}
	}
	// The revival is the source of its own settings, until the re-pairing.
	src, ok, err := s.LifeSourceOf(ctx, revived)
	if err != nil || !ok || !src.Revived || src.Device.ID != life0.ID || src.Before.IsZero() {
		t.Fatalf("the source: %+v %v %v", src, ok, err)
	}
}

// A new life keeps the provisional row, without the flag.
func TestAnswerNewLife(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	prov := repaired(t, s, cubeID, in, 0)
	d, err := s.AnswerNewLife(ctx, prov.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Provisional || d.Life != 1 {
		t.Fatalf("the new life: %+v", d)
	}
	if _, err := s.AnswerNewLife(ctx, prov.ID); !errors.Is(err, ErrNotProvisional) {
		t.Fatalf("a second answer: %v", err)
	}
	if _, ok, err := s.LifeSourceOf(ctx, liveAt(t, s, cubeID, "0a0102")); err != nil || ok {
		t.Fatalf("a new life has no source: %v %v", ok, err)
	}
}

// SetReplaces links a predecessor, ends its life where it is live
// (D24.1), and refuses an unknown one, the device itself, a life of its
// own key, a loop, and a predecessor taken.
func TestSetReplaces(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	in = append(in, DeviceInput{Serial: "JEQ0000504", RFAddress: "0a0104", Type: "radiator_thermostat", Name: "Küche", RoomID: 2})
	if _, err := s.SyncDevices(ctx, cubeID, "KEQ0000100", in); err != nil {
		t.Fatal(err)
	}
	rooms, err := s.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	a, b, c := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103"), liveAt(t, s, cubeID, "0a0104")
	if _, _, err := s.SetReplaces(ctx, a.ID, "00000000-0000-8000-8000-000000000000", ReplaceEnd{}); !errors.Is(err, ErrNoPredecessor) {
		t.Fatalf("unknown: %v", err)
	}
	if _, _, err := s.SetReplaces(ctx, a.ID, a.UUID, ReplaceEnd{}); !errors.Is(err, ErrReplacesSelf) {
		t.Fatalf("itself: %v", err)
	}
	if _, err := s.CheckReplaces(ctx, a.ID, b.UUID); err != nil {
		t.Fatalf("the check: %v", err)
	}
	d, pred, err := s.SetReplaces(ctx, a.ID, b.UUID, ReplaceEnd{As: ReplacedRoom0, Room: rooms[0].ID, Name: "Flur"})
	if err != nil {
		t.Fatal(err)
	}
	if d.ReplacesID != b.ID || pred.ID != b.ID || pred.EndedAt != "" {
		t.Fatalf("the link: %+v %+v", d, pred)
	}
	ended, _, err := s.DeviceByID(ctx, b.ID)
	if err != nil || ended.EndedAt == "" || ended.ReplacedAs != ReplacedRoom0 || ended.RoomID != rooms[0].ID || ended.CubeName != "Flur" {
		t.Fatalf("the predecessor's end: %+v %v", ended, err)
	}
	if _, _, err := s.SetReplaces(ctx, c.ID, b.UUID, ReplaceEnd{}); !errors.Is(err, ErrReplacesTaken) {
		t.Fatalf("taken: %v", err)
	}
	// A loop: an ended life that replaces a, which a would replace.
	_, x := insertLife(t, s, cubeID, "tenant-a", "LEQ0000001", "", 0, true, a.ID)
	if _, _, err := s.SetReplaces(ctx, a.ID, x, ReplaceEnd{}); !errors.Is(err, ErrReplacesLoop) {
		t.Fatalf("a loop: %v", err)
	}
	// A life of its own key: c re-paired and answered new, then c's new
	// life naming its life 0.
	old := liveAt(t, s, cubeID, "0a0104")
	prov := repaired(t, s, cubeID, in, 2)
	if _, err := s.AnswerNewLife(ctx, prov.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetReplaces(ctx, prov.ID, old.UUID, ReplaceEnd{}); !errors.Is(err, ErrReplacesSameDevice) {
		t.Fatalf("its own key: %v", err)
	}
	// The source of a's settings is b, ended now: until its end.
	src, ok, err := s.LifeSourceOf(ctx, liveAt(t, s, cubeID, "0a0102"))
	if err != nil || !ok || src.Revived || src.Device.ID != b.ID || src.Before.IsZero() {
		t.Fatalf("the source: %+v %v %v", src, ok, err)
	}
}

// The loop check walks a predecessor's chain by the serial too (S4): a
// life of the device's serial under another key_tenant, whose key
// differs, in the chain is a loop.
func TestSetReplacesLoopBySerial(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, _ := livesCube(t)
	a := liveAt(t, s, cubeID, "0a0102")
	sameSerial, _ := insertLife(t, s, cubeID, "tenant-old", a.Serial, "", 0, true, 0)
	_, x := insertLife(t, s, cubeID, "tenant-a", "LEQ0000001", "", 0, true, sameSerial)
	if _, _, err := s.SetReplaces(ctx, a.ID, x, ReplaceEnd{}); !errors.Is(err, ErrReplacesLoop) {
		t.Fatalf("a chain back to the device's serial: %v", err)
	}
	_, free := insertLife(t, s, cubeID, "tenant-a", "LEQ0000002", "", 0, true, 0)
	if _, _, err := s.SetReplaces(ctx, a.ID, free, ReplaceEnd{}); err != nil {
		t.Fatalf("a chain that does not lead back: %v", err)
	}
}

// logLives is every row of the log: its id, device_id and room_id.
func logLives(t *testing.T, s *Store) map[int64][2]int64 {
	t.Helper()
	rows, err := s.db.Query(`SELECT id, coalesce(device_id, 0), coalesce(room_id, 0) FROM log`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64][2]int64{}
	for rows.Next() {
		var id, dev, room int64
		if err := rows.Scan(&id, &dev, &room); err != nil {
			t.Fatal(err)
		}
		out[id] = [2]int64{dev, room}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// A revival changes no row of the log: the rows written during the
// provisional life keep its device_id and their room, as the rows of
// the life revived keep theirs; the count and every pair are the same.
func TestReviveLifeLeavesTheLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	rooms, err := s.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	life0 := liveAt(t, s, cubeID, "0a0102")
	emit := func(d Device, room int64) {
		t.Helper()
		if err := s.InsertEvent(ctx, Event{CubeID: cubeID, Time: time.Now(), Kind: "state", Source: "device", Device: d.RFAddress, Serial: d.Serial,
			Data: json.RawMessage(`{}`), DeviceID: d.ID, RoomID: room}); err != nil {
			t.Fatal(err)
		}
	}
	emit(life0, rooms[0].ID)
	prov := repaired(t, s, cubeID, in, 0)
	emit(prov, rooms[0].ID)
	emit(prov, rooms[1].ID)
	before := logLives(t, s)
	if len(before) != 3 {
		t.Fatalf("%d log rows, want 3", len(before))
	}
	provRows := 0
	for _, r := range before {
		if r[0] == prov.ID {
			provRows++
		}
	}
	if provRows != 2 {
		t.Fatalf("%d rows of the provisional life, want 2: %v", provRows, before)
	}
	if _, err := s.ReviveLife(ctx, prov.ID, 0); err != nil {
		t.Fatal(err)
	}
	if after := logLives(t, s); !reflect.DeepEqual(after, before) {
		t.Fatalf("the log after the revival: %v, was %v", after, before)
	}
}

// A move answered "new" is refused for a provisional life, which stays
// as it was: live, provisional, its revivable life the answered one
// (B10).
func TestNewLifeOnMoveRefusesUnanswered(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	rooms, err := s.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	life0 := liveAt(t, s, cubeID, "0a0102")
	prov := repaired(t, s, cubeID, in, 0)
	if _, err := s.NewLifeOnMove(ctx, prov.ID, rooms[0].ID, rooms[1].ID); !errors.Is(err, ErrUnanswered) {
		t.Fatalf("new life of a provisional life: %v", err)
	}
	now, _, err := s.DeviceByID(ctx, prov.ID)
	if err != nil || now.EndedAt != "" || !now.Provisional {
		t.Fatalf("the provisional life after the refusal: %+v %v", now, err)
	}
	last, ok, err := s.RevivableLife(ctx, now)
	if err != nil || !ok || last.ID != life0.ID {
		t.Fatalf("the revivable life: %+v %v %v", last, ok, err)
	}
	// Answered, it moves.
	if _, err := s.AnswerNewLife(ctx, prov.ID); err != nil {
		t.Fatal(err)
	}
	nd, err := s.NewLifeOnMove(ctx, prov.ID, rooms[0].ID, rooms[1].ID)
	if err != nil || nd.Life != 2 {
		t.Fatalf("the move after the answer: %+v %v", nd, err)
	}
	if ended, _, err := s.DeviceByID(ctx, prov.ID); err != nil || ended.Provisional || ended.EndedAt == "" {
		t.Fatalf("the ended life: %+v %v", ended, err)
	}
}

// insertLife writes a device row by hand, for the cases SyncDevices
// does not make: another key_tenant, a long chain. It returns its id.
func insertLife(t *testing.T, s *Store, cubeID int64, tenant, serial, rf string, life uint16, ended bool, replaces int64) (int64, string) {
	t.Helper()
	key := deviceKey(tenant, serial)
	uuid, err := deviceUUID(key, cubeKey(tenant, "KEQ0000100"), life)
	if err != nil {
		t.Fatal(err)
	}
	now := s.nowText()
	var endedAt any
	if ended {
		endedAt = now
	}
	res, err := s.db.Exec(`INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_id, started_at, ended_at, replaces_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'radiator_thermostat', ?, ?, ?, ?, ?, ?)`, uuid, key, tenant, life, serial, rf, cubeID, now, endedAt, nullID(replaces), now, now)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id, uuid
}

// The rules of replaces beyond the first test: the same serial under
// another key_tenant is the same device; a merged row is no
// predecessor; a link changes from one predecessor to another, freeing
// the first, and setting it again changes nothing; a predecessor on
// another Cube is taken where its serial differs, and refused with a code
// of its own where it is the same device (R11); a re-pairing nobody has
// answered is no predecessor.
func TestSetReplacesRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	in = append(in, DeviceInput{Serial: "JEQ0000504", RFAddress: "0a0104", Type: "radiator_thermostat", Name: "Küche", RoomID: 2},
		DeviceInput{Serial: "JEQ0000505", RFAddress: "0a0105", Type: "radiator_thermostat", Name: "Bad 2", RoomID: 2})
	if _, err := s.SyncDevices(ctx, cubeID, "KEQ0000100", in); err != nil {
		t.Fatal(err)
	}
	a, b, c, e := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103"), liveAt(t, s, cubeID, "0a0104"), liveAt(t, s, cubeID, "0a0105")

	// a's serial under another key_tenant: its key differs, its serial not.
	_, oldTenant := insertLife(t, s, cubeID, "tenant-old", a.Serial, "0a0199", 0, true, 0)
	if _, _, err := s.SetReplaces(ctx, a.ID, oldTenant, ReplaceEnd{}); !errors.Is(err, ErrReplacesSameDevice) {
		t.Fatalf("the same serial under another key_tenant: %v", err)
	}

	// A row merged into another: b re-paired and revived.
	prov := repaired(t, s, cubeID, in, 1)
	if _, err := s.ReviveLife(ctx, prov.ID, b.Life); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetReplaces(ctx, c.ID, prov.UUID, ReplaceEnd{}); !errors.Is(err, ErrNoPredecessor) {
		t.Fatalf("a merged predecessor: %v", err)
	}

	// A re-pairing nobody has answered: e re-paired, then named.
	eProv := repaired(t, s, cubeID, in, 3)
	if _, _, err := s.SetReplaces(ctx, a.ID, eProv.UUID, ReplaceEnd{}); !errors.Is(err, ErrPredecessorUnanswered) {
		t.Fatalf("an unanswered predecessor: %v", err)
	}
	if _, err := s.AnswerNewLife(ctx, eProv.ID); err != nil {
		t.Fatal(err)
	}
	_ = e

	// a replaces b, then c instead: b is free again for another device;
	// the same link set again changes nothing.
	if _, _, err := s.SetReplaces(ctx, a.ID, b.UUID, ReplaceEnd{As: ReplacedRemove}); err != nil {
		t.Fatal(err)
	}
	d, _, err := s.SetReplaces(ctx, a.ID, c.UUID, ReplaceEnd{As: ReplacedRemove})
	if err != nil || d.ReplacesID != c.ID {
		t.Fatalf("the changed link: %+v %v", d, err)
	}
	if again, _, err := s.SetReplaces(ctx, a.ID, c.UUID, ReplaceEnd{As: ReplacedRemove}); err != nil || again.ReplacesID != c.ID {
		t.Fatalf("the same link again: %+v %v", again, err)
	}
	if row := liveAt(t, s, cubeID, "0a0102"); row.ReplacesID != c.ID {
		t.Fatalf("a's row: %+v", row)
	}
	if _, _, err := s.SetReplaces(ctx, eProv.ID, b.UUID, ReplaceEnd{}); err != nil {
		t.Fatalf("e replacing b, b being free: %v", err)
	}

	// Another Cube.
	other, err := s.AddCube(ctx, Cube{Serial: "KEQ0000200", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncDevices(ctx, other.ID, "KEQ0000200", []DeviceInput{
		{Serial: "JEQ0000600", RFAddress: "0a0201", Type: "radiator_thermostat", Name: "Andere"},
		{Serial: a.Serial, RFAddress: "0a0202", Type: "radiator_thermostat", Name: "Gleiche"},
	}); err != nil {
		t.Fatal(err)
	}
	foreign, same := liveAt(t, s, other.ID, "0a0201"), liveAt(t, s, other.ID, "0a0202")
	if _, _, err := s.SetReplaces(ctx, a.ID, same.UUID, ReplaceEnd{}); !errors.Is(err, ErrReplacesOtherCube) {
		t.Fatalf("its own serial on another Cube: %v", err)
	}
	if _, _, err := s.SetReplaces(ctx, a.ID, foreign.UUID, ReplaceEnd{As: ReplacedHidden, KeepRoom: true}); err != nil {
		t.Fatalf("a predecessor on another Cube: %v", err)
	}
}

// A replaced device re-paired starts an answered life, with no revival
// offered (D24.4): neither RevivableLife nor ReviveLife takes the
// replaced life, and a removed one is no return.
func TestReplacedLifeNotRevived(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	a, b := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103")
	if _, _, err := s.SetReplaces(ctx, b.ID, a.UUID, ReplaceEnd{As: ReplacedRemove}); err != nil {
		t.Fatal(err)
	}
	rows, back, err := s.SyncDevicesReturns(ctx, cubeID, "KEQ0000100", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(back) != 0 {
		t.Fatalf("a removed device back is no return: %+v", back)
	}
	var again Device
	for _, d := range rows {
		if d.RFAddress == "0a0102" {
			again = d
		}
	}
	if again.ID == 0 || again.ID == a.ID || again.Provisional || again.Life != 1 {
		t.Fatalf("the re-paired device: %+v", again)
	}
	// A provisional life by hand, as a re-pairing of before this block:
	// the replaced life is not revivable either.
	if _, err := s.db.Exec(`UPDATE devices SET provisional = 1 WHERE id = ?`, again.ID); err != nil {
		t.Fatal(err)
	}
	again.Provisional = true
	if _, ok, err := s.RevivableLife(ctx, again); err != nil || ok {
		t.Fatalf("a replaced life offered: %v %v", ok, err)
	}
	if _, err := s.ReviveLife(ctx, again.ID, 0); !errors.Is(err, ErrNotRevivable) {
		t.Fatalf("a replaced life revived: %v", err)
	}
}

// A device replaced while hidden, or kept paired in room 0, starts no
// life while it stays so, and a new answered life once the visible list
// shows it again, or it is put into a room: a return, naming the replaced
// life with its room and the successor (D24.5).
func TestReplacedDeviceReturns(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, c := range []struct {
		as   string
		stay DeviceInput
		back DeviceInput
	}{
		{ReplacedHidden, DeviceInput{RoomID: 1, Hidden: true}, DeviceInput{RoomID: 1}},
		{ReplacedRoom0, DeviceInput{RoomID: 0}, DeviceInput{RoomID: 2}},
	} {
		t.Run(c.as, func(t *testing.T) {
			s, cubeID, in := livesCube(t)
			rooms, err := s.Rooms(ctx, cubeID)
			if err != nil {
				t.Fatal(err)
			}
			a, b := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103")
			end := ReplaceEnd{As: c.as, KeepRoom: true}
			if c.as == ReplacedRoom0 {
				end = ReplaceEnd{As: c.as, Room: rooms[0].ID}
			}
			if _, _, err := s.SetReplaces(ctx, b.ID, a.UUID, end); err != nil {
				t.Fatal(err)
			}
			with := func(d DeviceInput) []DeviceInput {
				out := append([]DeviceInput(nil), in...)
				out[0].RoomID, out[0].Hidden = d.RoomID, d.Hidden
				return out
			}
			rows, back, err := s.SyncDevicesReturns(ctx, cubeID, "KEQ0000100", with(c.stay))
			if err != nil || len(back) != 0 || len(rows) != 1 {
				t.Fatalf("still as it was left: %d rows %+v %v", len(rows), back, err)
			}
			rows, back, err = s.SyncDevicesReturns(ctx, cubeID, "KEQ0000100", with(c.back))
			if err != nil || len(back) != 1 || len(rows) != 2 {
				t.Fatalf("back: %d rows %+v %v", len(rows), back, err)
			}
			r := back[0]
			if r.Device.RFAddress != "0a0102" || r.Device.Provisional || r.Device.Life != 1 || r.Replaced.ID != a.ID ||
				r.Replaced.RoomID != rooms[0].ID || r.Successor != b.UUID {
				t.Fatalf("the return: %+v", r)
			}
		})
	}
}

// The walk of a chain of predecessors is one query: a chain of 500
// lives whose last replaces the device is a loop, one that does not is
// taken.
func TestSetReplacesLongChain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, _ := livesCube(t)
	a, b := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103")
	chain := func(n int, last int64, prefix string) string {
		prev, uuid := last, ""
		for i := range n {
			prev, uuid = insertLife(t, s, cubeID, "tenant-a", fmt.Sprintf("%s%05d", prefix, i), "", 0, true, prev)
		}
		return uuid
	}
	loop := chain(500, a.ID, "LEQ00")
	start := time.Now()
	if _, _, err := s.SetReplaces(ctx, a.ID, loop, ReplaceEnd{}); !errors.Is(err, ErrReplacesLoop) {
		t.Fatalf("a chain of 500 back to the device: %v", err)
	}
	t.Logf("the walk of 500 took %v", time.Since(start))
	free := chain(500, 0, "MEQ00")
	if _, _, err := s.SetReplaces(ctx, b.ID, free, ReplaceEnd{}); err != nil {
		t.Fatalf("a chain of 500 that does not lead back: %v", err)
	}
}

// A move answered "new" ends the life in its old room and starts the
// next one in the new room, with the same prefix.
func TestNewLifeOnMove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, _ := livesCube(t)
	rooms, err := s.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	room1, room2 := rooms[0].ID, rooms[1].ID
	old := liveAt(t, s, cubeID, "0a0102")
	nd, err := s.NewLifeOnMove(ctx, old.ID, room1, room2)
	if err != nil {
		t.Fatal(err)
	}
	if nd.Life != 1 || nd.RoomID != room2 || nd.UUID[:18] != old.UUID[:18] || nd.UUID == old.UUID || nd.Provisional {
		t.Fatalf("the new life: %+v (old %+v)", nd, old)
	}
	ended, _, err := s.DeviceByID(ctx, old.ID)
	if err != nil || ended.EndedAt == "" || ended.RoomID != room1 {
		t.Fatalf("the old life: %+v %v", ended, err)
	}
	if d := liveAt(t, s, cubeID, "0a0102"); d.ID != nd.ID {
		t.Fatalf("the live life: %+v", d)
	}
	if _, err := s.NewLifeOnMove(ctx, old.ID, room1, room2); !errors.Is(err, ErrNotLive) {
		t.Fatalf("an ended life: %v", err)
	}
}

// uuidWithLife changes the life bits alone.
func TestUUIDWithLife(t *testing.T) {
	t.Parallel()
	u, err := deviceUUID(deviceKey("tenant-a", "JEQ0000502"), cubeKey("tenant-a", "KEQ0000100"), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, life := range []uint16{1, 7, 16383} {
		got, err := uuidWithLife(u, life)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := deviceUUID(deviceKey("tenant-a", "JEQ0000502"), cubeKey("tenant-a", "KEQ0000100"), life)
		if got != want {
			t.Errorf("life %d: %s, want %s", life, got, want)
		}
	}
	if _, err := uuidWithLife(u, 16384); err == nil {
		t.Error("life 16384 taken")
	}
	if _, err := uuidWithLife("not-a-uuid", 1); err == nil {
		t.Error("a bad uuid taken")
	}
}

// The type families (AP Apartments v1.4, Block 3, D48-A): the two
// radiator thermostats are one, every other type its own.
func TestSameTypeFamily(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"radiator_thermostat", "radiator_thermostat", true},
		{"radiator_thermostat", "radiator_thermostat_plus", true},
		{"radiator_thermostat_plus", "radiator_thermostat", true},
		{"wall_thermostat", "wall_thermostat", true},
		{"radiator_thermostat", "wall_thermostat", false},
		{"wall_thermostat", "radiator_thermostat_plus", false},
		{"shutter_contact", "eco_switch", false},
		{"shutter_contact", "shutter_contact", true},
		{"unknown_9", "unknown_9", true},
		{"unknown_9", "radiator_thermostat", false},
	} {
		if got := SameTypeFamily(c.a, c.b); got != c.want {
			t.Errorf("SameTypeFamily(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// typedCube is livesCube with a plus radiator thermostat, a wall
// thermostat and a window contact besides its two radiator thermostats.
func typedCube(t *testing.T) (*Store, int64) {
	t.Helper()
	s, cubeID, in := livesCube(t)
	in = append(in,
		DeviceInput{Serial: "JEQ0000504", RFAddress: "0a0104", Type: "radiator_thermostat_plus", Name: "Plus", RoomID: 2},
		DeviceInput{Serial: "JEQ0000505", RFAddress: "0a0105", Type: "wall_thermostat", Name: "Wand", RoomID: 2},
		DeviceInput{Serial: "JEQ0000506", RFAddress: "0a0106", Type: "shutter_contact", Name: "Fenster", RoomID: 2})
	if _, err := s.SyncDevices(context.Background(), cubeID, "KEQ0000100", in); err != nil {
		t.Fatal(err)
	}
	return s, cubeID
}

// A link across type families is refused with ErrReplacesOtherType, which
// names both types, and writes nothing; the plus model replaces the
// plain one.
func TestSetReplacesOtherType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID := typedCube(t)
	rt, plus, wall := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0104"), liveAt(t, s, cubeID, "0a0105")
	_, _, err := s.SetReplaces(ctx, rt.ID, wall.UUID, ReplaceEnd{})
	var te *ReplacesTypeError
	if !errors.Is(err, ErrReplacesOtherType) || !errors.As(err, &te) || te.Type != "radiator_thermostat" || te.Predecessor != "wall_thermostat" {
		t.Fatalf("a radiator thermostat replacing a wall thermostat: %v", err)
	}
	if _, _, err := s.SetReplaces(ctx, wall.ID, rt.UUID, ReplaceEnd{}); !errors.Is(err, ErrReplacesOtherType) {
		t.Fatalf("a wall thermostat replacing a radiator thermostat: %v", err)
	}
	if got := liveAt(t, s, cubeID, "0a0102"); got.ReplacesID != 0 {
		t.Fatalf("a refused link wrote: %+v", got)
	}
	if _, _, err := s.SetReplaces(ctx, plus.ID, rt.UUID, ReplaceEnd{As: ReplacedHidden, KeepRoom: true}); err != nil {
		t.Fatalf("a plus model replacing a plain one: %v", err)
	}
}

// Predecessors lists what a link accepts, across the Cubes: its type
// family, neither itself nor a life of its own device (on any Cube), none
// another device replaces, not the life it replaces itself, none a
// re-pairing nobody has answered; a life of another device on another Cube
// is listed (R11 refuses only the same device there).
func TestPredecessors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID := typedCube(t)
	other, err := s.AddCube(ctx, Cube{Serial: "KEQ0000200", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	// another Cube: another device, and the device of 0a0102 itself, moved there
	if _, err := s.SyncDevices(ctx, other.ID, "KEQ0000200", []DeviceInput{
		{Serial: "JEQ0000600", RFAddress: "0a0201", Type: "radiator_thermostat", Name: "Andere"},
		{Serial: "JEQ0000502", RFAddress: "0a0202", Type: "radiator_thermostat", Name: "Selbst"}}); err != nil {
		t.Fatal(err)
	}
	rt, rt2, plus, wall := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103"), liveAt(t, s, cubeID, "0a0104"), liveAt(t, s, cubeID, "0a0105")
	far := liveAt(t, s, other.ID, "0a0201")
	uuids := func(id int64) []string {
		list, err := s.Predecessors(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range list {
			out = append(out, p.UUID)
		}
		return out
	}
	if got := uuids(rt.ID); !reflect.DeepEqual(got, []string{rt2.UUID, plus.UUID, far.UUID}) {
		t.Fatalf("the radiator thermostat's candidates: %v", got)
	}
	if got := uuids(wall.ID); len(got) != 0 {
		t.Fatalf("the wall thermostat's candidates: %v", got)
	}
	// plus replaces rt2: rt2 is taken, for rt, but not for plus itself.
	if _, _, err := s.SetReplaces(ctx, plus.ID, rt2.UUID, ReplaceEnd{As: ReplacedHidden, KeepRoom: true}); err != nil {
		t.Fatal(err)
	}
	if got := uuids(rt.ID); !reflect.DeepEqual(got, []string{plus.UUID, far.UUID}) {
		t.Fatalf("after rt2 was taken: %v", got)
	}
	// the life a device replaces already is not offered to it again (a second link would write a second line)
	if got := uuids(plus.ID); slices.Contains(got, rt2.UUID) {
		t.Fatalf("the life the device replaces is offered again: %v", got)
	}
	// A device re-paired: its ended life stays a candidate, its provisional one is not.
	in := []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Flur", RoomID: 1},
		{Serial: "JEQ0000505", RFAddress: "0a0105", Type: "wall_thermostat", Name: "Wand", RoomID: 2},
		{Serial: "JEQ0000506", RFAddress: "0a0106", Type: "shutter_contact", Name: "Fenster", RoomID: 2},
	}
	prov := repaired(t, s, cubeID, append(in, DeviceInput{Serial: "JEQ0000504", RFAddress: "0a0104", Type: "radiator_thermostat_plus", Name: "Plus", RoomID: 2}), 4)
	// (rt2's replaced life ended at the sync that followed; its next one is a candidate.)
	got := uuids(rt.ID)
	if !prov.Provisional || len(got) != 3 || !slices.Contains(got, plus.UUID) || !slices.Contains(got, far.UUID) || slices.Contains(got, prov.UUID) {
		t.Fatalf("after a re-pairing: %v (provisional %+v)", got, prov)
	}
	if _, err := s.Predecessors(ctx, plus.ID); !errors.Is(err, ErrNotLive) {
		t.Fatalf("an ended life: %v", err)
	}
}

// DeviceLives lists every life of the device, on every Cube, oldest
// first, with the uuids of the lives it points to.
func TestDeviceLives(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	a, b := liveAt(t, s, cubeID, "0a0102"), liveAt(t, s, cubeID, "0a0103")
	next, err := s.NewLifeOnMove(ctx, a.ID, a.RoomID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetReplaces(ctx, b.ID, a.UUID, ReplaceEnd{As: ReplacedEnded}); err != nil {
		t.Fatal(err)
	}
	other, err := s.AddCube(ctx, Cube{Serial: "KEQ0000200", Configured: true, Source: SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncDevices(ctx, other.ID, "KEQ0000200", []DeviceInput{{Serial: a.Serial, RFAddress: "0a0201", Type: "radiator_thermostat", Name: "Dort"}}); err != nil {
		t.Fatal(err)
	}
	moved := liveAt(t, s, other.ID, "0a0201")
	lives, err := s.DeviceLives(ctx, next)
	if err != nil {
		t.Fatal(err)
	}
	if len(lives) != 3 {
		t.Fatalf("the lives: %+v", lives)
	}
	byUUID := map[string]DeviceLife{}
	for _, l := range lives {
		byUUID[l.UUID] = l
	}
	if l := byUUID[a.UUID]; l.ReplacedByUUID != b.UUID || l.EndedAt == "" || l.CubeID != cubeID {
		t.Errorf("the ended life: %+v", l)
	}
	if l := byUUID[next.UUID]; l.ReplacedByUUID != "" || l.EndedAt != "" || l.Life != 1 {
		t.Errorf("the live life: %+v", l)
	}
	if l := byUUID[moved.UUID]; l.CubeID != other.ID {
		t.Errorf("the other Cube's life: %+v", l)
	}
	own, err := s.DeviceLives(ctx, liveAt(t, s, cubeID, "0a0103"))
	if err != nil || len(own) != 1 || own[0].ReplacesUUID != a.UUID {
		t.Fatalf("the replacing device's lives: %+v %v", own, err)
	}
	// A revived life: the provisional row lists as merged into it.
	prov := repaired(t, s, cubeID, in, 1)
	if _, err := s.ReviveLife(ctx, prov.ID, b.Life); err != nil {
		t.Fatal(err)
	}
	lives, err = s.DeviceLives(ctx, liveAt(t, s, cubeID, "0a0103"))
	if err != nil || len(lives) != 2 {
		t.Fatalf("the revived device's lives: %+v %v", lives, err)
	}
	if merged := byLife(lives, prov.UUID); merged.MergedIntoUUID != b.UUID {
		t.Errorf("the merged row: %+v", merged)
	}
}

// byLife finds the life of uuid in lives.
func byLife(lives []DeviceLife, uuid string) DeviceLife {
	for _, l := range lives {
		if l.UUID == uuid {
			return l
		}
	}
	return DeviceLife{}
}
