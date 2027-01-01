// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// casaOn gives the apartment casa the rooms 1 and 2 of r's Cube.
func casaOn(t *testing.T, r *rig) {
	t.Helper()
	ctx := t.Context()
	rows, err := r.st.Rooms(ctx, r.rt.storeID.Load())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddApartment(ctx, store.Apartment{Key: "casa"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, x := range rows {
		if x.RoomID == 1 || x.RoomID == 2 {
			if _, err := r.st.AddApartmentRoom(ctx, "casa", x.UUID, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// casaRooms are casa's rooms, each "uid number", "uid lost" where lost.
func casaRooms(t *testing.T, st *store.Store) []string {
	t.Helper()
	a, ok, err := st.Apartment(t.Context(), "casa")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	var out []string
	for _, x := range a.Rooms {
		n := strconv.Itoa(int(x.RoomID))
		if x.Lost {
			n = "lost"
		}
		out = append(out, x.RoomUUID+" "+n)
	}
	slices.Sort(out)
	return out
}

// withRoom4 is f with a fourth room, which 0a0204 moves into.
func withRoom4(f *backup.File) *backup.File {
	f.Rooms = append(f.Rooms, cube.RoomMeta{ID: 4, Name: "Neu", RFAddress: 0x0a0204})
	return movedTo(f, 0x0a0204, 4)
}

// casaKeeps wants casa to hold the rooms it held, under their numbers.
func casaKeeps(t *testing.T, st *store.Store, was []string) {
	t.Helper()
	if got := casaRooms(t, st); len(was) != 2 || !slices.Equal(got, was) {
		t.Errorf("casa holds %v, held %v", got, was)
	}
}

// A restore that moves devices and makes a room leaves an apartment the
// rooms it held, by their uids, whole, aborted in the middle and resumed
// after a restart (AP Apartments; AP HouseSettings, Block 8).
func TestRestoreLeavesAnApartmentItsRooms(t *testing.T) {
	t.Parallel()
	t.Run("whole", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, short, stored())
		casaOn(t, r)
		was := casaRooms(t, r.st)
		restoreStarts(t, r, "", withRoom4(movedTo(backupOf(t, r.ts), moved, 2)))
		restoreOver(t, r, restoreDone)
		wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2, 0x0a0204: 4})
		casaKeeps(t, r.st, was)
		rows, err := r.st.Rooms(t.Context(), r.rt.storeID.Load())
		if err != nil || len(rows) != 4 {
			t.Fatalf("rooms: %v %v", rows, err)
		}
		for _, x := range rows {
			if x.RoomID == 4 && slices.Contains(was, x.UUID+" 4") {
				t.Errorf("the new room has casa's uid: %v", x)
			}
		}
	})
	t.Run("aborted", func(t *testing.T) {
		t.Parallel()
		var on atomic.Bool
		on.Store(true)
		r := restoreRig(t, short, stored())
		casaOn(t, r)
		was := casaRooms(t, r.st)
		cutting(r, cube.RFRemoveGroup, &on)
		r.fc.OnReceive(func(m cube.Message) {
			if rc, err := cube.ParseRadioCommand(m.Data); m.Type == 's' && err == nil && rc.Command == cube.RFRemoveGroup {
				r.fc.SetDuty(69)
			}
		})
		restoreStarts(t, r, "", withRoom4(movedTo(backupOf(t, r.ts), moved, 2)))
		restoreShows(t, r, "the wait to send again", func(st map[string]any) bool { return st["waiting"] == "budget" })
		casaKeeps(t, r.st, was)
		on.Store(false)
		do(t, r.ts, "DELETE", restoreBase, "")
		r.fc.SetDuty(0)
		restoreOver(t, r, restoreFailed)
		casaKeeps(t, r.st, was)
	})
	t.Run("restarted", func(t *testing.T) {
		t.Parallel()
		k, crash := killAt(t, "left")
		r := startServer(t, rooms(), stored(), settled(crash))
		k.st = r.st
		casaOn(t, r)
		was := casaRooms(t, r.st)
		restoreStarts(t, r, "", withRoom4(movedTo(backupOf(t, r.ts), moved, 2)))
		st := k.kill(r)
		after := startedAgain(t, r, st, settled(short))
		restoreShows(t, after, "the restore's end", func(st map[string]any) bool { return st["state"] != "running" })
		casaKeeps(t, after.st, was)
	})
}

// A row of a room that the Cube's list no longer holds, and the server has
// not yet marked deleted, is not taken over by the room a restore makes
// under its number: the apartment that held it does not get the new room.
func TestRestoreMakesNoRoomOfAnApartment(t *testing.T) {
	t.Parallel()
	// the names make the room, or without them the move's list write does
	for name, skipped := range map[string]string{"by the names": "", "by a move": ",names"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			makesNoRoomOfAnApartment(t, skipped)
		})
	}
}

func makesNoRoomOfAnApartment(t *testing.T, skipped string) {
	t.Helper()
	times, release := held(t)
	r := restoreRig(t, func(o *runTimes) { short(o); times(o) }, stored())
	casaOn(t, r)
	cubeID := r.rt.storeID.Load()
	q, f := "?skip=clock"+skipped, withRoom4(backupOf(t, r.ts))
	planned := plan(t, r.ts, q, f)
	if code, out := postBackup(t, r.ts, restoreBase+q+"&plan="+planned["plan"].(string), "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	rows, err := r.st.SyncRooms(t.Context(), cubeID, []uint8{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	gone := ""
	for _, x := range rows {
		if x.RoomID == 4 {
			gone = x.UUID
		}
	}
	if _, err := r.st.AddApartmentRoom(t.Context(), "casa", gone, 0); err != nil {
		t.Fatal(err)
	}
	release()
	restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{0x0a0204: 4})
	if got := casaRooms(t, r.st); !slices.Contains(got, gone+" lost") {
		t.Errorf("casa has the new room: %v", got)
	}
}

// A scoped user is told nothing of a Cube's restore but that the settings
// cannot be written at the moment: no run, no starter, no line of its
// steps in the log or on the apartment's stream, and the restore's own
// routes are closed to them (D64-A).
func TestRestoreTellsAScopedUserNothing(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	v := startViewRigWith(t, nil, nil, runTimesFor(func(o *runTimes) {
		o.reread, o.slots, o.pause = 20*time.Millisecond, 20*time.Millisecond, 20*time.Millisecond
		times(o)
	}))
	v.scopeWorld(t)
	_, owner := v.guest(t, "olga", store.RoleOwner, 0)
	_, gus := v.guest(t, "gus", lodger, 0)
	v.stayNow(t, time.Now(), "casa", "gus")
	stream := v.openApt(t, gus, "", "")

	code, text := callAPI(t, v.ts, "GET", "/api/v1/cubes/KEQ0000100/backup", owner, "")
	f, err := backup.Unmarshal([]byte(text), false)
	if code != 200 || err != nil {
		t.Fatal(code, err)
	}
	// a device of casa's room 1 into casa's room 3
	f = movedTo(f, moved, 3)
	code, text = callAPI(t, v.ts, "POST", restoreBase+"/plan?skip=clock", owner, string(marshal(t, f)))
	var p struct{ Plan string }
	if err := json.Unmarshal([]byte(text), &p); err != nil || code != 200 {
		t.Fatalf("plan: %d %s", code, text)
	}
	if code, text = callAPI(t, v.ts, "POST", restoreBase+"?skip=clock&plan="+p.Plan, owner, string(marshal(t, f))); code != 202 {
		t.Fatalf("restore: %d %s", code, text)
	}
	var run struct{ ID string }
	if err := json.Unmarshal([]byte(text), &run); err != nil || run.ID == "" {
		t.Fatal(text, err)
	}

	apt := "/api/v1/apartments/casa/"
	for path, body := range map[string]string{
		apt + "rooms/" + v.room["KEQ0000100"][1] + "/config":          `{"eco_temp":18}`,
		apt + "rooms/" + v.room["KEQ0000100"][1] + "/program":         `{"week":{}}`,
		apt + "devices/" + v.lifeOf(t, v.rt, "0a0204").UUID + "/lock": `{"locked":true}`,
	} {
		code, text := callAPI(t, v.ts, "PUT", path, gus, body)
		if strings.Contains(text, run.ID) || strings.Contains(text, "olga") || strings.Contains(text, `"by"`) || strings.Contains(text, `"run"`) {
			t.Errorf("%s tells of the run: %d %s", path, code, text)
		}
		if strings.HasSuffix(path, "/config") && (code != 409 || answerCode(text) != "config_locked") {
			t.Errorf("%s: %d %s", path, code, text)
		}
	}
	for _, method := range []string{"GET", "DELETE"} {
		if code, text := callAPI(t, v.ts, method, restoreBase, gus, ""); code != 404 && code != 403 {
			t.Errorf("%s restore: %d %s", method, code, text)
		}
	}
	// the gate's own refusal, were a route of a scoped user's to take it
	p1 := &principal{scope: &store.Scope{}}
	he := v.s.structureRefusal(context.WithValue(t.Context(), principalKey, p1), v.rt)
	if he == nil || strings.Contains(he.Error(), "olga") || strings.Contains(he.Error(), run.ID) || he.(*httpError).params["by"] != nil {
		t.Errorf("the structure's refusal: %v", he)
	}

	release()
	testkit.Eventually(t, "the restore's end", func() bool {
		_, text := callAPI(t, v.ts, "GET", restoreBase, owner, "")
		var st struct{ State string }
		return json.Unmarshal([]byte(text), &st) == nil && st.State != "" && st.State != runRunning
	})
	v.rt.emit(cEvent("drift", 1, "0a0202", 4711, time.Now()))
	stream.Await(t, 0, "the marker", func(e testkit.Event) bool {
		if strings.Contains(e.Data, `"restore`) || strings.Contains(e.Data, "olga") {
			t.Errorf("on the apartment's stream: %s", e.Data)
		}
		return strings.Contains(e.Data, `"command":4711`)
	})
	// the house's log first, which has the steps written
	testkit.Eventually(t, "the step in the house's log", func() bool {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/log?limit=1000", owner, "")
		return code == 200 && strings.Contains(text, `"restore_step"`)
	})
	code, text = callAPI(t, v.ts, "GET", "/api/v1/log?min_level=debug&limit=1000", gus, "")
	if code != 200 || strings.Contains(text, `"restore_`) || strings.Contains(text, "olga") {
		t.Errorf("the scoped log: %d %s", code, text)
	}
}

// A restore that moves a device out of an apartment's room into another's
// leaves it the life it had, in the new room, so that the one guest loses
// it and the other gets it, without a reconnection (AP Apartments): also
// where the store fails as the join goes. A store that fails before it ends
// the move with nothing sent.
func TestRestoreMovesADeviceBetweenApartments(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"whole", "the store fails at the join", "the store fails before"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			times, release := held(t)
			v := startViewRigWith(t, nil, nil, runTimesFor(func(o *runTimes) {
				o.reread, o.slots, o.pause = 20*time.Millisecond, 20*time.Millisecond, 20*time.Millisecond
				times(o)
			}))
			v.scopeWorld(t)
			_, owner := v.guest(t, "olga", store.RoleOwner, 0)
			_, gus := v.guest(t, "gus", lodger, 0)
			_, ina := v.guest(t, "ina", lodger, 0)
			v.stayNow(t, time.Now(), "casa", "gus")
			v.stayNow(t, time.Now(), "other", "ina")
			raw := storekit.Raw(t, v.st)
			// every sync of the rooms fails from here: a row to be marked
			// deleted, and no update of rooms taken
			broken := func() {
				for _, q := range []string{
					`CREATE TRIGGER nosync BEFORE UPDATE ON rooms BEGIN SELECT RAISE(ABORT, 'probe'); END`,
					`INSERT INTO rooms (uuid, cube_id, room_id, created_at, updated_at, origin) SELECT 'stale', cube_id, 99, created_at, updated_at, origin FROM rooms WHERE cube_id = ? LIMIT 1`,
				} {
					var args []any
					if strings.HasPrefix(q, "INSERT") {
						args = []any{v.rt.storeID.Load()}
					}
					if _, err := raw.Exec(q, args...); err != nil {
						t.Error(err)
					}
				}
			}
			var once sync.Once
			var started atomic.Bool
			v.fc.OnReceive(func(m cube.Message) {
				if rc, err := cube.ParseRadioCommand(m.Data); how == "the store fails at the join" && started.Load() && m.Type == 's' && err == nil && rc.Command != cube.RFRemoveGroup && rc.Command != cube.RFRemoveLink {
					once.Do(broken)
				}
			})
			was := v.lifeOf(t, v.rt, "0a0202")
			path := "/api/v1/apartments/%s/devices/" + was.UUID + "/setpoint"
			set := func(apt, token string) int {
				code, _ := callAPI(t, v.ts, "PUT", fmt.Sprintf(path, apt), token, `{"mode":"auto"}`)
				return code
			}
			if old, new := set("casa", gus), set("other", ina); old != 200 || new != 404 {
				t.Fatalf("before: %d %d", old, new)
			}

			code, text := callAPI(t, v.ts, "GET", "/api/v1/cubes/KEQ0000100/backup", owner, "")
			f, err := backup.Unmarshal([]byte(text), false)
			if code != 200 || err != nil {
				t.Fatal(code, err)
			}
			f = movedTo(f, moved, 2)
			const q = "?skip=clock,names"
			code, text = callAPI(t, v.ts, "POST", restoreBase+"/plan"+q, owner, string(marshal(t, f)))
			var p struct{ Plan string }
			if err := json.Unmarshal([]byte(text), &p); err != nil || code != 200 {
				t.Fatalf("plan: %d %s", code, text)
			}
			if code, text = callAPI(t, v.ts, "POST", restoreBase+q+"&plan="+p.Plan, owner, string(marshal(t, f))); code != 202 {
				t.Fatalf("restore: %d %s", code, text)
			}
			if how == "the store fails before" {
				broken()
			}
			from := v.lines.Mark()
			started.Store(true)
			release()
			var end struct{ State string }
			testkit.Eventually(t, "the restore's end", func() bool {
				_, text := callAPI(t, v.ts, "GET", restoreBase, owner, "")
				return json.Unmarshal([]byte(text), &end) == nil && end.State != "" && end.State != runRunning
			})
			want, old, new, room := restoreDone, 404, 200, uint8(2)
			switch how {
			case "the store fails before":
				want, old, new, room = restoreFailed, 200, 404, 1
				if got := radioSent(v.rig, from); len(got) != 0 {
					t.Errorf("sent although the move did not begin: %v", got)
				}
			}
			if end.State != want {
				t.Errorf("the restore ended %v, want %v", end.State, want)
			}
			testkit.Eventually(t, "the old guest", func() bool { return set("casa", gus) == old })
			testkit.Eventually(t, "the new guest", func() bool { return set("other", ina) == new })
			now := v.lifeOf(t, v.rt, "0a0202")
			held, ok, err := v.st.RoomByRowID(t.Context(), now.RoomID)
			if err != nil || !ok || now.UUID != was.UUID || held.RoomID != room {
				t.Errorf("the life %v in room %d, was %v; want the same in room %d (%v %v)", now.UUID, held.RoomID, was.UUID, room, ok, err)
			}
			if _, house := callAPI(t, v.ts, "GET", "/api/v1/log?limit=1000", owner, ""); strings.Contains(house, "device_returned") {
				t.Errorf("a restore's move is no return: %s", house)
			}
		})
	}
}

// A store that does not answer before the names are written makes the
// restore wait, not end.
func TestRestoreNamesWaitForTheStore(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, func(o *runTimes) { short(o); times(o) }, stored())
	raw := storekit.Raw(t, r.st)
	restoreStarts(t, r, "", withRoom4(backupOf(t, r.ts)))
	for _, q := range []string{
		`CREATE TRIGGER nosync BEFORE UPDATE ON rooms BEGIN SELECT RAISE(ABORT, 'probe'); END`,
		`INSERT INTO rooms (uuid, cube_id, room_id, created_at, updated_at, origin) SELECT 'stale', cube_id, 99, created_at, updated_at, origin FROM rooms LIMIT 1`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	release()
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == whyStore })
	if _, err := raw.Exec(`DROP TRIGGER nosync`); err != nil {
		t.Fatal(err)
	}
	restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{0x0a0204: 4})
}

// A move begun, its leave cut off, waits where the store fails, also once
// the restore is aborted: the log says the wait once, and the move that ends
// there names the device as in no room.
func TestRestoreBegunMoveWaitsForTheStore(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"going on", "aborted"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			var on, started atomic.Bool
			on.Store(true)
			times, release := held(t)
			r := restoreRig(t, func(o *runTimes) {
				short(o)
				o.tick = 10 * time.Millisecond
				if how == "aborted" {
					o.finish = testkit.Scale(time.Second)
				}
				times(o)
			}, stored(), withLog(slog.LevelInfo))
			raw := storekit.Raw(t, r.st)
			cubeID := r.rt.storeID.Load()
			var once sync.Once
			r.fc.OnReceive(func(m cube.Message) {
				if rc, err := cube.ParseRadioCommand(m.Data); started.Load() && m.Type == 's' && err == nil && rc.Command == cube.RFRemoveGroup {
					once.Do(func() {
						for _, q := range []string{
							`CREATE TRIGGER nosync BEFORE UPDATE ON rooms BEGIN SELECT RAISE(ABORT, 'probe'); END`,
							`INSERT INTO rooms (uuid, cube_id, room_id, created_at, updated_at, origin) SELECT 'stale', cube_id, 99, created_at, updated_at, origin FROM rooms LIMIT 1`,
						} {
							if _, err := raw.Exec(q); err != nil {
								t.Error(err)
							}
						}
					})
				}
			})
			cutting(r, cube.RFRemoveGroup, &on)
			restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
			if cubeID == 0 {
				t.Fatal("no row of the Cube")
			}
			started.Store(true)
			release()
			restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == whyStore })
			on.Store(false)
			said := func(msg string) int {
				return len(r.log.Since(0, func(x testkit.Record) bool { return strings.HasPrefix(x.Msg, msg) }))
			}
			// some tries further on
			time.Sleep(testkit.Scale(500 * time.Millisecond))
			if got := stepStates(restoreShows(t, r, "still waiting", func(map[string]any) bool { return true })); !slices.Equal(got, []string{unitWaiting + "/" + whyStore}) {
				t.Errorf("waiting: %v", got)
			}
			if got := said("restore: rooms not kept in step"); got != 1 {
				t.Errorf("the wait said %d times", got)
			}
			if how == "going on" {
				if _, err := raw.Exec(`DROP TRIGGER nosync`); err != nil {
					t.Fatal(err)
				}
				restoreOver(t, r, restoreDone)
				wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
			} else {
				do(t, r.ts, "DELETE", restoreBase, "")
				st := restoreShows(t, r, "the restore's end", func(st map[string]any) bool { return st["state"] != "running" })
				wantParted(t, st)
			}
			testkit.Eventually(t, "the wait's end said", func() bool { return said("restore: the wait for the store is over") == 1 })
		})
	}
}

// A move whose room and device list the Cube does not take, here for a room
// name longer than it holds, asks for the device's C line again: the guest
// of the room it left no longer reaches it (AP Apartments).
func TestRestoreRefusedListAsksWhereTheDeviceIs(t *testing.T) {
	t.Parallel()
	v := startViewRigWith(t, nil, nil, runTimesFor(func(o *runTimes) {
		o.reread, o.slots, o.pause = 20*time.Millisecond, 20*time.Millisecond, 20*time.Millisecond
	}))
	v.scopeWorld(t)
	_, owner := v.guest(t, "olga", store.RoleOwner, 0)
	_, gus := v.guest(t, "gus", lodger, 0)
	v.stayNow(t, time.Now(), "casa", "gus")
	path := "/api/v1/apartments/casa/devices/" + v.lifeOf(t, v.rt, "0a0202").UUID + "/setpoint"
	set := func() int {
		code, _ := callAPI(t, v.ts, "PUT", path, gus, `{"mode":"auto"}`)
		return code
	}
	if got := set(); got != 200 {
		t.Fatalf("before: %d", got)
	}
	code, text := callAPI(t, v.ts, "GET", "/api/v1/cubes/KEQ0000100/backup", owner, "")
	f, err := backup.Unmarshal([]byte(text), false)
	if code != 200 || err != nil {
		t.Fatal(code, err)
	}
	f.Rooms = append(f.Rooms, cube.RoomMeta{ID: 4, Name: strings.Repeat("n", 300), RFAddress: moved})
	f = movedTo(f, moved, 4)
	const q = "?skip=clock,names"
	code, text = callAPI(t, v.ts, "POST", restoreBase+"/plan"+q, owner, string(marshal(t, f)))
	var p struct{ Plan string }
	if err := json.Unmarshal([]byte(text), &p); err != nil || code != 200 {
		t.Fatalf("plan: %d %s", code, text)
	}
	if code, text = callAPI(t, v.ts, "POST", restoreBase+q+"&plan="+p.Plan, owner, string(marshal(t, f))); code != 202 {
		t.Fatalf("restore: %d %s", code, text)
	}
	var end struct{ State string }
	testkit.Eventually(t, "the restore's end", func() bool {
		_, text = callAPI(t, v.ts, "GET", restoreBase, owner, "")
		return json.Unmarshal([]byte(text), &end) == nil && end.State != "" && end.State != runRunning
	})
	if end.State != restoreFailed {
		t.Fatalf("the list was taken: %s", text)
	}
	testkit.Eventually(t, "the guest of the room left", func() bool { return set() == 404 })
}
