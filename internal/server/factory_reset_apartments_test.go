// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// emptyHouse is a greeting as of a Cube that holds nothing: its hello and
// C line, a room and device list with no entry, and no device. No real
// Cube was factory reset for us: what one greets with then is assumed.
func emptyHouse(t *testing.T, was []cube.Message) []cube.Message {
	t.Helper()
	raw, err := (&cube.Metadata{}).Encode()
	if err != nil {
		t.Fatal(err)
	}
	var cubeC cube.Message
	for _, m := range was {
		if m.Type == 'C' {
			cubeC = m
			break
		}
	}
	return []cube.Message{was[0], {Type: 'M', Data: "00,01," + base64.StdEncoding.EncodeToString(raw)}, cubeC, {Type: 'L'}}
}

// A Cube that comes back empty: the apartment's rooms of it are lost, a
// guest writes nothing there, the stays and the apartment stay; rooms made
// anew under the old numbers are other rooms, which no apartment holds.
func TestApartmentsOverAnEmptiedCube(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	uid := v.room["KEQ0000100"][1]
	write := func() (int, string) {
		return callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+uid+"/setpoint", token, `{"mode":"auto"}`)
	}
	house := v.fc.Greeting
	greet := func(lines []cube.Message, rooms int) {
		t.Helper()
		v.fc.SetGreeting(lines)
		v.fc.Drop()
		testkit.Eventually(t, "the Cube's rooms", func() bool {
			rows, err := v.st.Rooms(t.Context(), v.rt.storeID.Load())
			return err == nil && len(rows) == rooms
		})
	}
	was := v.lifeOf(t, v.rt, "0a0201")
	// live is the device's live life, ok where it has one.
	live := func() (store.Device, bool) {
		d, ok, err := v.st.DeviceByRF(t.Context(), v.rt.storeID.Load(), "0a0201")
		return d, err == nil && ok && d.EndedAt == ""
	}
	greet(emptyHouse(t, house), 0)
	testkit.Eventually(t, "the device's life ended", func() bool { _, ok := live(); return !ok })
	if code, text := write(); code != 404 {
		t.Errorf("a write into a room of the emptied Cube: %d %s", code, text)
	}
	greet(house, 3)
	testkit.Eventually(t, "a life of its own for the device", func() bool {
		d, ok := live()
		return ok && d.UUID != was.UUID
	})
	rows, err := v.st.Rooms(t.Context(), v.rt.storeID.Load())
	if err != nil {
		t.Fatal(err)
	}
	var now []string
	for _, r := range rows {
		now = append(now, r.UUID)
	}
	held := listedRoomUIDs(v.roomsOfCasa(t, v.keeper, ""))
	for _, u := range held {
		if slices.Contains(now, u) {
			t.Errorf("casa holds the new room %s", u)
		}
	}
	if code, text := write(); code != 404 {
		t.Errorf("a write after the rooms are made anew: %d %s", code, text)
	}
	var d apartmentDetail
	if code := getJSON(t, v.ts, v.keeper, "/api/v1/apartments/casa", &d); code != 200 || len(d.Stays) != 1 {
		t.Errorf("casa and its stays: %d %+v", code, d.Stays)
	}
}

// The factory reset and its window are the house's: a scoped user gets
// none of the routes, and no line of them in a log it reads.
func TestScopedUserAndTheFactoryReset(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	// no guest role holds the capability, and a user of a role that has it,
	// limited to apartments by its stay, holds it to no effect
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "visitor", Guest: true, Capabilities: []string{"read", "factory.reset"}}, 0); !errors.Is(err, store.ErrGuestCapability) {
		t.Errorf("a guest role with factory.reset: %v", err)
	}
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "resetter", Capabilities: []string{"read", "factory.reset"}}, 0); err != nil {
		t.Fatal(err)
	}
	guest, token := v.guest(t, "rita", "resetter", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	const window = "/api/v1/cubes/KEQ0000100/proxy/reset-window"
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/v1/cubes/KEQ0000100/factory-reset"}, {"POST", window}, {"GET", window}, {"DELETE", window},
	} {
		if code, text := callAPI(t, v.ts, c.method, c.path, token, ""); code != 403 && code != 404 {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, text)
		}
	}
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/cubes/KEQ0000100/factory-reset", "secret", "{}"); code != 200 {
		t.Fatalf("the owner's reset: %d %s", code, text)
	}
	testkit.Eventually(t, "the reset's line in the house's log", func() bool {
		_, text := callAPI(t, v.ts, "GET", "/api/v1/log?level=debug&limit=200", "secret", "")
		return strings.Contains(text, "cube.factory_reset")
	})
	for _, path := range []string{"/api/v1/log?level=debug&limit=200", "/api/v1/log/alerts?lines=true&seen=true"} {
		code, text := callAPI(t, v.ts, "GET", path, token, "")
		if code != 200 || strings.Contains(text, "factory_reset") {
			t.Errorf("GET %s: %d %s", path, code, text)
		}
	}
}

// An apartment's write of a week programme or a room's settings waits
// while a factory reset holds the Cube, as the Cube's own write does.
func TestApartmentWriteWaitsForAReset(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	release, err := v.s.holdForReset(t.Context(), v.rt)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	path := "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1] + "/config"
	go func() {
		resp, _, err := testkit.TryRequest(v.ts.URL, "PUT", path, v.keeper, `{"comfort_temp":22.5}`)
		if err != nil {
			done <- 0
			return
		}
		done <- resp.StatusCode
	}()
	if testkit.Within(time.Second, func() bool { return len(done) > 0 }) {
		t.Fatalf("the write was answered while the reset holds the Cube: %d", <-done)
	}
	release()
	if code := <-done; code != 200 && code != 202 {
		t.Errorf("after the reset: %d", code)
	}
}

// noRoomList is the greeting without its room and device list.
func noRoomList(was []cube.Message) []cube.Message {
	return slices.DeleteFunc(slices.Clone(was), func(m cube.Message) bool { return m.Type == 'M' })
}

// resetHeld is casa's room 1 on the first Cube with a guest in it, and the life
// of a device there, as before a reset.
type resetHeld struct {
	v     viewRig
	uid   string
	token string
	life  store.Device
}

func holdRoom(t *testing.T, v viewRig) resetHeld {
	t.Helper()
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	return resetHeld{v: v, uid: v.room["KEQ0000100"][1], token: token, life: v.lifeOf(t, v.rt, "0a0201")}
}

// ended fails the test unless the room of before is gone from the store and
// from the guest's reach, and the device's life of before with it, while
// the apartment and its stay remain.
func (h resetHeld) ended(t *testing.T) {
	t.Helper()
	rows, err := h.v.st.Rooms(t.Context(), h.v.rt.storeID.Load())
	if err != nil || slices.ContainsFunc(rows, func(r store.Room) bool { return r.UUID == h.uid }) {
		t.Errorf("the room of before is live: %v %v", rows, err)
	}
	if d, ok, err := h.v.st.DeviceByRF(t.Context(), h.v.rt.storeID.Load(), "0a0201"); err != nil || ok && d.UUID == h.life.UUID && d.EndedAt == "" {
		t.Errorf("the life of before goes on: %+v %v", d, err)
	}
	if code, text := callAPI(t, h.v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+h.uid+"/setpoint", h.token, `{"mode":"auto"}`); code != 404 {
		t.Errorf("the guest's write: %d %s", code, text)
	}
	var d apartmentDetail
	if code := getJSON(t, h.v.ts, h.v.keeper, "/api/v1/apartments/casa", &d); code != 200 || len(d.Stays) != 1 {
		t.Errorf("casa and its stays: %d %+v", code, d.Stays)
	}
}

// remade waits for the three rooms of the Cube's list and fails where casa
// holds one of them.
func (h resetHeld) remade(t *testing.T) {
	t.Helper()
	var rows []store.Room
	testkit.Eventually(t, "the Cube's rooms made again", func() bool {
		var err error
		rows, err = h.v.st.Rooms(t.Context(), h.v.rt.storeID.Load())
		return err == nil && len(rows) == 3
	})
	for _, u := range listedRoomUIDs(h.v.roomsOfCasa(t, h.v.keeper, "")) {
		if slices.ContainsFunc(rows, func(r store.Room) bool { return r.UUID == u }) {
			t.Errorf("casa holds the new room %s", u)
		}
	}
}

func (h resetHeld) reset(t *testing.T) {
	t.Helper()
	if code, text := callAPI(t, h.v.ts, "POST", "/api/v1/cubes/KEQ0000100/factory-reset", "secret", "{}"); code != 200 {
		t.Fatalf("reset: %d %s", code, text)
	}
}

// The server's own reset, the Cube greeting without a list afterwards: the
// rooms and lives end at its A:, and a room listed again under its number
// is a new one in no apartment.
func TestAcceptedResetEndsTheRoomsWithoutAList(t *testing.T) {
	t.Parallel()
	h := holdRoom(t, startViewRig(t))
	house := h.v.fc.Greeting
	h.v.fc.SetGreeting(noRoomList(house))
	h.reset(t)
	h.ended(t)
	h.v.fc.SetGreeting(house)
	h.v.fc.Drop()
	h.remade(t)
	h.ended(t)
}

// A Cube that lists its old rooms all the same: they come back as new
// rooms in no apartment.
func TestAcceptedResetOfACubeThatKeepsItsRooms(t *testing.T) {
	t.Parallel()
	h := holdRoom(t, startViewRig(t))
	h.reset(t)
	h.remade(t)
	h.ended(t)
}

// No A: from the Cube: nothing ends.
func TestUnansweredResetEndsNothing(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored(), rooms(), withOptions(Options{cubeOptions: quickReplies}))
	var was []store.Room
	testkit.Eventually(t, "the rooms' rows", func() bool {
		var err error
		was, err = rg.s.opts.Store.Rooms(t.Context(), rg.rt.storeID.Load())
		return err == nil && len(was) > 0
	})
	rg.fc.SetSilent(true)
	t.Cleanup(func() { rg.fc.SetSilent(false) })
	if code, text := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}"); code != 502 {
		t.Fatalf("reset: %d %s", code, text)
	}
	now, err := rg.s.opts.Store.Rooms(t.Context(), rg.rt.storeID.Load())
	if err != nil || !reflect.DeepEqual(now, was) {
		t.Errorf("the rooms: %+v %v, before %+v", now, err, was)
	}
}

// A LAN client's a: through the window, answered A:, ends them alike.
func TestAcceptedResetOfAClientEndsTheRooms(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{}, rooms())
	st := rg.s.opts.Store
	was := map[string]bool{}
	testkit.Eventually(t, "the rooms' and devices' rows", func() bool {
		rows, err := st.Rooms(t.Context(), rg.rt.storeID.Load())
		devs, derr := st.Devices(t.Context(), rg.rt.storeID.Load())
		if err != nil || derr != nil || len(rows) == 0 || len(devs) == 0 {
			return false
		}
		for _, r := range rows {
			was[r.UUID] = true
		}
		for _, d := range devs {
			was[d.UUID] = true
		}
		return true
	})
	rg.fc.SetGreeting(noRoomList(rg.fc.Greeting))
	conn, r := proxyClient(t, addr)
	if code, body := callAPI(t, rg.ts, "POST", resetWindowPath, "", ""); code != 200 {
		t.Fatalf("open: %d %s", code, body)
	}
	mark := logMark(t, rg.ts)
	sendReset(t, conn)
	if m, err := r.Read(); err != nil || m.Type != 'A' {
		t.Fatalf("a: answered %v %v", m, err)
	}
	logAfter(t, mark, "the passed a:", isChange(actionResetAccepted))
	rows, err := st.Rooms(t.Context(), rg.rt.storeID.Load())
	devs, derr := st.Devices(t.Context(), rg.rt.storeID.Load())
	if err != nil || derr != nil {
		t.Fatal(err, derr)
	}
	for _, row := range rows {
		if was[row.UUID] {
			t.Errorf("room %d goes on", row.RoomID)
		}
	}
	for _, d := range devs {
		if was[d.UUID] {
			t.Errorf("the life of %s goes on", d.RFAddress)
		}
	}
}
