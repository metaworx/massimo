// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// The apartment's view for a scoped principal (apartment_scope.go; AP
// Apartments v1.4, Block 9, part 9c), on the view rig's two fake Cubes: a
// guest with a stay reaches the rooms of its apartment and no other, as
// routes and as a stream; what is outside its scope answers as what is not
// there; and an unscoped holder of apartments is as it was. The stays are
// made through the store, since the stay routes answer 501 until Block 12.

// lodger is a role with the capabilities a guest keeps (D4-A) beside
// apartments, which a scoped user loses whatever its role holds.
const lodger = "lodger"

// scopeWorld adds the roles and the apartment "duo", holding the second
// Cube's room 2 and the first Cube's room 2 (which "casa" does not hold).
func (v viewRig) scopeWorld(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	for key, caps := range map[string][]string{
		lodger:      {"read", "setpoint", "lock", "configure", "preferences", "apartments"},
		"lodger-ro": {"read", "preferences"},
	} {
		if _, err := v.st.AddRole(ctx, store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := v.st.AddApartment(ctx, store.Apartment{Key: "duo"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		cube string
		room uint8
	}{{"KEQ0000300", 2}, {"KEQ0000100", 2}} {
		if _, err := v.st.AddApartmentRoom(ctx, "duo", v.room[r.cube][r.room], 0); err != nil {
			t.Fatal(err)
		}
	}
}

// guest adds a user of the role made by maker (0 for none) and returns it
// with an API key.
func (v viewRig) guest(t *testing.T, name, role string, maker int64) (store.User, string) {
	t.Helper()
	u, err := v.st.AddUser(t.Context(), store.User{Name: name, Role: role}, "", maker)
	if err != nil {
		t.Fatal(err)
	}
	_, secret, err := v.st.AddToken(t.Context(), u.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return u, secret
}

// stayNow puts the user into the apartment from an hour ago to one hour
// ahead, by the rig's clock.
func (v viewRig) stayNow(t *testing.T, now time.Time, apt, who string) store.Stay {
	t.Helper()
	at := func(h time.Duration) string { return now.Add(h).In(zurich).Format(store.LocalLayout) }
	s, err := v.st.AddStay(t.Context(), apt, who, at(-time.Hour), at(time.Hour), 0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// listedRoomUIDs are the uids of the rooms an apartment's rooms route lists.
func listedRoomUIDs(rooms []map[string]any) []string {
	var out []string
	for _, r := range rooms {
		out = append(out, r["room_uid"].(string))
	}
	slices.Sort(out)
	return out
}

// cEvent is nEvent that also carries n as its command, the one number a
// scoped stream keeps of an event (its summary is dropped).
func cEvent(kind string, room uint8, device string, n int, at time.Time) event {
	ev := nEvent(kind, room, device, n, at)
	ev.Command = int64(n)
	return ev
}

// numOf is the number of a test event, from its summary or, where a scoped
// stream dropped it, its command.
func numOf(t *testing.T, e testkit.Event) int {
	t.Helper()
	if n := nOf(t, e); n != 0 || e.Kind == "" {
		return n
	}
	c, _ := dataOf(t, e)["command"].(float64)
	return int(c)
}

func sortedUIDs(uids ...string) []string { slices.Sort(uids); return uids }

// A guest with a stay reads and writes the rooms of its apartment and no
// other room: an apartment outside its scope and a room outside it answer
// as one that is not there, byte for byte but the name asked for, and the
// routes that manage apartments stay refused.
func TestScopedApartmentRoutes(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	casa := sortedUIDs(v.room["KEQ0000100"][1], v.room["KEQ0000100"][3], v.room["KEQ0000300"][2])

	// the rooms of casa and no other, by the Cubes' keyed parts alone
	code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", ginaKey, "")
	if code != 200 {
		t.Fatalf("the guest's rooms: %d %s", code, text)
	}
	var rooms []map[string]any
	if err := json.Unmarshal([]byte(text), &rooms); err != nil {
		t.Fatal(err)
	}
	if got := listedRoomUIDs(rooms); !slices.Equal(got, casa) {
		t.Fatalf("the guest's rooms %v, want %v", got, casa)
	}
	for _, sn := range []string{"KEQ0000100", "KEQ0000300", "KEQ0000400"} {
		if strings.Contains(text, sn) {
			t.Errorf("the guest's rooms name the Cube %s: %s", sn, text)
		}
	}
	if strings.Contains(text, "stored_name") {
		t.Errorf("the guest's rooms carry the name the Cube holds: %s", text)
	}
	sawDevice := false
	for _, r := range rooms {
		for _, d := range r["devices"].([]any) {
			dm := d.(map[string]any)
			if _, has := dm["serial"]; has && dm["virtual"] != true {
				t.Errorf("a device of the guest's rooms names its serial: %v", dm)
			}
			sawDevice = sawDevice || dm["virtual"] != true
		}
	}
	if !sawDevice {
		t.Error("the guest's rooms hold no device")
	}
	// the keeper, which holds apartments, still sees the serials: the strip is the scope's
	if _, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", v.keeper, ""); !strings.Contains(text, `"serial"`) {
		t.Errorf("the keeper's rooms carry no device serial: %s", text)
	}

	// an apartment outside the scope, as one that does not exist
	code, outside := callAPI(t, v.ts, "GET", "/api/v1/apartments/other/rooms", ginaKey, "")
	missingCode, missing := callAPI(t, v.ts, "GET", "/api/v1/apartments/nothere/rooms", ginaKey, "")
	if code != 404 || answerCode(outside) != "apartment_unknown" || missingCode != 404 || strings.ReplaceAll(missing, "nothere", "other") != outside {
		t.Fatalf("an apartment outside the scope: %d %s, one that is missing: %d %s", code, outside, missingCode, missing)
	}
	// the uid of the apartment is no way round it
	other, _, _ := v.st.Apartment(t.Context(), "other")
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/"+other.UUID+"/rooms", ginaKey, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("the uid of an apartment outside the scope: %d %s", code, text)
	}
	// a room of another apartment, and a device of one, as ones that are not there
	outRoom := v.room["KEQ0000100"][2]
	const noRoom = "01a9b000-0000-7000-8000-00000000dead"
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/rooms/%s/config", ""},
		{"GET", "/rooms/%s/program", ""},
		{"PUT", "/rooms/%s/setpoint", `{"mode":"auto"}`},
	} {
		code, text := callAPI(t, v.ts, c.method, "/api/v1/apartments/casa"+strings.Replace(c.path, "%s", outRoom, 1), ginaKey, c.body)
		mcode, mtext := callAPI(t, v.ts, c.method, "/api/v1/apartments/casa"+strings.Replace(c.path, "%s", noRoom, 1), ginaKey, c.body)
		if code != 404 || answerCode(text) != "apartment_room_absent" || mcode != 404 || strings.ReplaceAll(mtext, noRoom, outRoom) != text {
			t.Errorf("%s %s with a room outside the scope: %d %s; with one that is missing: %d %s", c.method, c.path, code, text, mcode, mtext)
		}
	}
	outDevice := v.roomDevice(t, v.rt, 2)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/devices/"+outDevice.UID+"/setpoint", ginaKey, `{"mode":"manual","temp":19}`); code != 404 || answerCode(text) != "device_unknown" {
		t.Errorf("a device outside the scope: %d %s", code, text)
	}
	// a room of the scope: written as the Cube's route writes it
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+v.room["KEQ0000300"][2]+"/setpoint", ginaKey, `{"mode":"manual","temp":21}`); code != 200 {
		t.Errorf("the guest's own room: %d %s", code, text)
	}
	// the capability of the route is still asked: a read-only guest writes none
	ro, roKey := v.guest(t, "ro", "lodger-ro", 0)
	v.stayNow(t, time.Now(), "casa", ro.Name)
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", roKey, ""); code != 200 {
		t.Errorf("a read-only guest reads its rooms: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+v.room["KEQ0000300"][2]+"/setpoint", roKey, `{"mode":"auto"}`); code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("a read-only guest's setpoint: %d %s", code, text)
	}
	// the routes that manage apartments are unscoped (route modes, AP Apartments
	// v1.5, Block 10, part 10e): a scoped user gets the mux's 404 of a path no
	// route serves, whatever its capabilities
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa", ginaKey, ""); !muxNotFound(code, text) {
		t.Errorf("an apartment's management route: %d %s", code, text)
	}

	// and so is the list of apartments
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments", ginaKey, ""); !muxNotFound(code, text) {
		t.Errorf("a guest's list of apartments: %d %s", code, text)
	}
	var all []map[string]any
	if code := getJSON(t, v.ts, v.keeper, "/api/v1/apartments", &all); code != 200 || len(all) != 3 {
		t.Errorf("the keeper's apartments: %d %v", code, all)
	}
	// and its rooms of casa and the keeper's are as they were
	if got := listedRoomUIDs(v.roomsOfCasa(t, v.keeper, "")); !slices.Equal(got, casa) {
		t.Errorf("the keeper's rooms %v, want %v", got, casa)
	}
}

// A user a guest made holds the intersection of its own stay and its maker's
// scope: of an apartment it is let into, the rooms of both alone.
func TestScopedApartmentRoomsAreTheIntersection(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	now := time.Now()
	gina, _ := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, now, "casa", gina.Name)
	kim, kimKey := v.guest(t, "kim", lodger, gina.ID)
	v.stayNow(t, now, "duo", kim.Name)
	shared := v.room["KEQ0000300"][2] // duo holds it and casa too: the only room both have
	code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/duo/rooms", kimKey, "")
	var rooms []map[string]any
	if code != 200 || json.Unmarshal([]byte(text), &rooms) != nil || !slices.Equal(listedRoomUIDs(rooms), []string{shared}) {
		t.Errorf("kim's rooms of duo: %d %s", code, text)
	}
	// casa, which holds the room too, is its maker's apartment, not kim's
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", kimKey, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("kim's rooms of its maker's apartment: %d %s", code, text)
	}
	// a room of duo that gina's scope lacks answers as a room that is not there
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/duo/rooms/"+v.room["KEQ0000100"][2]+"/config", kimKey, ""); code != 404 || answerCode(text) != "apartment_room_absent" {
		t.Errorf("a room of duo outside the maker's scope: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/duo/rooms/"+shared+"/config", kimKey, ""); code != 200 {
		t.Errorf("the room both have: %d %s", code, text)
	}
	// a device of duo in a room outside the maker's scope is not there either
	outDev := v.roomDevice(t, v.rt, 2)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/duo/devices/"+outDev.UID+"/setpoint", kimKey, `{"mode":"manual","temp":19}`); code != 404 || answerCode(text) != "device_unknown" {
		t.Errorf("a device outside the maker's scope: %d %s", code, text)
	}
	// and its stream lacks the events of that room
	v.keepAliveByTest()
	resp, _ := testkit.Request(t, v.ts.URL, "GET", "/api/v1/apartments/duo/events", kimKey, "", testkit.WithoutContentType(), testkit.OpenBody())
	if resp.StatusCode != 200 {
		t.Fatalf("kim's stream: %d", resp.StatusCode)
	}
	kw := testkit.StreamWatch(t, resp.Body)
	kw.Await(t, 0, "kim's burst", func(e testkit.Event) bool { return e.ID != "" })
	at := time.Now()
	v.rt.send(cEvent("change", 2, "", 101, at))
	// Built by hand, not through testkit.Never: a pace between two events of the rigs' Cubes, so that the first has been routed (or dropped) before the second comes
	time.Sleep(200 * time.Millisecond)
	v.rt2.send(cEvent("change", 2, "", 7, at))
	kw.Await(t, 0, "the event of the room both have", func(e testkit.Event) bool { return numOf(t, e) == 7 })
	for _, e := range kw.Since(0, nil) {
		if numOf(t, e) == 101 {
			t.Error("kim's stream carries an event of a room outside its maker's scope")
		}
	}
	// the apartment of neither is not there
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/other/rooms", kimKey, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("an apartment of neither: %d %s", code, text)
	}
	// a guest with no stay at all is scoped to nothing: every apartment is not there
	_, noneKey := v.guest(t, "nadia", lodger, 0)
	v.stayNow(t, now.Add(48*time.Hour), "casa", "nadia")
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", noneKey, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("a guest whose stay has not begun: %d %s", code, text)
	}
}

// A guest's apartment stream carries the events of its rooms alone, without
// the serial of a device or who started a command; a resumption replays
// nothing of what the ring holds, it is a resync; an unscoped holder's
// stream is as it was.
func TestScopedApartmentStream(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	v.keepAliveByTest()
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")

	g := v.openApt(t, ginaKey, "", "")
	burst, cursor, gc := aptBurst(t, g, 0, p1, p2)
	for part, states := range burst {
		for _, d := range states {
			st := d["state"].(map[string]any)
			if _, has := st["serial"]; has && st["virtual"] != true {
				t.Errorf("a state of %s names its device's serial: %v", part, st)
			}
			if _, has := d["serial"]; has {
				t.Errorf("a state event of %s names a serial: %v", part, d)
			}
		}
	}
	k := v.openApt(t, v.keeper, "", "")
	_, kid, kc := aptBurst(t, k, 0, p1, p2)

	now := time.Now()
	devIn1 := v.roomDevice(t, v.rt, 1)
	cmd := cEvent("command", 1, devIn1.RFAddress, 1, now)
	cmd.Serial = devIn1.Serial
	cmd.CubeSerial = "KEQ0000100"
	cmd.Error, cmd.Code = "dial tcp 127.0.0.1:9: refused", "queue_failed"
	cmd.Summary["target"] = "device:" + devIn1.Serial
	cmd.By = &eventUser{Name: "someone"}
	cmd.EffectiveUser = &eventUser{Name: "someone"}
	cmd.RealUser = &eventUser{Name: "someone", Integration: "ha"}
	v.rt.send(cmd)
	v.rt.send(cEvent("change", 2, "", 101, now)) // a room of "other"
	v.rt.send(cEvent("change", 0, v.roomDevice(t, v.rt, 2).RFAddress, 102, now))
	v.rt2.send(cEvent("change", 2, "", 2, now))
	v.rt.send(cEvent("change", 1, "", 99, now))
	g.Await(t, gc, "the last event of the guest's rooms", func(e testkit.Event) bool { return numOf(t, e) == 99 })
	k.Await(t, kc, "the last event of the keeper's", func(e testkit.Event) bool { return numOf(t, e) == 99 })
	var got []int
	for _, e := range g.Since(gc, nil) {
		if n := numOf(t, e); n != 0 {
			got = append(got, n)
			if n == 1 {
				d := dataOf(t, e)
				for _, f := range []string{"serial", "cube_serial", "by", "effective_user", "real_user", "summary", "error"} {
					if _, has := d[f]; has {
						t.Errorf("the guest's command event carries %s: %v", f, d)
					}
				}
				if d["kind"] != "command" || d["device"] != devIn1.RFAddress || d["code"] != "queue_failed" {
					t.Errorf("the command event: %v", d)
				}
			}
		}
	}
	if !slices.Equal(got, []int{1, 2, 99}) {
		t.Errorf("the guest's events %v, want [1 2 99]", got)
	}
	// the ids are a count of the stream's own: the events of other rooms between
	// (101, 102) leave no gap
	var ids []int
	for _, e := range g.Since(gc, nil) {
		if numOf(t, e) != 0 {
			id, err := strconv.Atoi(e.ID)
			if err != nil {
				t.Fatalf("the guest's event id %q is no count", e.ID)
			}
			ids = append(ids, id)
		}
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] != ids[i-1]+1 {
			t.Errorf("the guest's ids %v jump", ids)
		}
	}
	for _, e := range k.Since(kc, nil) {
		if numOf(t, e) == 1 {
			if d := dataOf(t, e); d["serial"] == nil || d["by"] == nil {
				t.Errorf("the keeper's command event lacks what the guest's does: %v", d)
			}
		}
	}

	// a resumption with the cursor: no event of the ring, a resync of each Cube and the state
	v.rt.send(cEvent("change", 1, "", 100, time.Now()))
	v.rt2.send(cEvent("change", 2, "", 103, time.Now()))
	again := v.openApt(t, ginaKey, "", cursor)
	_, ac := again.Await(t, 0, "the burst's last event, whose id names every Cube", func(e testkit.Event) bool {
		return e.ID == "2" // the second Cube's last state: a scoped id counts the events with one
	})
	resyncs := 0
	for _, e := range again.Since(0, nil)[:ac] {
		if e.Kind == "resync" {
			resyncs++
		}
		if n := numOf(t, e); n != 0 {
			t.Errorf("a resumed guest's stream replays the event %d", n)
		}
	}
	if resyncs != 2 {
		t.Errorf("the guest's resumed stream has %d resyncs, want one for each Cube", resyncs)
	}
	v.rt.send(cEvent("change", 1, "", 98, time.Now()))
	again.Await(t, ac, "the live event after the resync", func(e testkit.Event) bool { return numOf(t, e) == 98 })
	// the keeper's, resumed from the same cursor, replays them
	kept := v.openApt(t, v.keeper, "", kid)
	kept.Await(t, 0, "the keeper's replay", func(e testkit.Event) bool { return numOf(t, e) == 100 })
}

// A guest's stream ends at the next keep-alive or nudge once its stay is
// ended by a write, and once its stay ends by the clock; another guest's, of
// another apartment, goes on.
func TestScopedApartmentStreamEndsWithTheStay(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	v.scopeWorld(t)
	v.keepAliveByTest() // an hour: only a nudge asks
	now := clock.Now()
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	ginaStay := v.stayNow(t, now, "casa", gina.Name)
	gus, gusKey := v.guest(t, "gus", lodger, 0)
	v.stayNow(t, now, "casa", gus.Name)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	open := func(token string) aptStream {
		w := v.openApt(t, token, "", "")
		aptBurst(t, w, 0, p1, p2)
		return w
	}
	gw, uw, kw := open(ginaKey), open(gusKey), open(v.keeper)
	v.keepAlive("nothing changed", []eventStream{gw, uw, kw}, nil)

	// gina's stay ended by a write, the helper nudges the streams, as Block 12's stay routes will
	if _, _, err := v.st.EndStay(t.Context(), "casa", gina.Name, ginaStay.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	v.keepAlive("gina's stay was ended", []eventStream{uw, kw}, []eventStream{gw})
	// gus's ends by the clock: the next keep-alive finds the scope changed
	clock.Add(2 * time.Hour)
	v.keepAlive("gus's stay ran out", []eventStream{kw}, []eventStream{uw})
	// and what each reaches now is nothing
	for _, key := range []string{ginaKey, gusKey} {
		if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", key, ""); code != 404 || answerCode(text) != "apartment_unknown" {
			t.Errorf("rooms after the stay: %d %s", code, text)
		}
	}
}

// A guest's own write through the apartment's route reaches its stream
// without what names the house: no serial, no Cube, no address, and a
// failure's text, a summary and the findings of a room's mismatches are
// left out.
func TestScopedApartmentStreamLeaksNothingOfAWrite(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	v.keepAliveByTest()
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	g := v.openApt(t, ginaKey, "", "")
	_, _, gc := aptBurst(t, g, 0, p1, p2)
	room := v.room["KEQ0000300"][2]
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+room+"/setpoint", ginaKey, `{"mode":"manual","temp":22}`); code != 200 {
		t.Fatalf("the write: %d %s", code, text)
	}
	g.Await(t, gc, "the write's change event", func(e testkit.Event) bool { return e.Kind == "change" })
	// an unconfirmed and a failure of the room, as the server makes them
	devIn := v.roomDevice(t, v.rt2, 2)
	unc := nEvent("unconfirmed", 2, devIn.RFAddress, 5, time.Now())
	unc.Summary["devices"] = []map[string]any{{"serial": devIn.Serial}}
	unc.Error, unc.Code = "dial tcp 127.0.0.1:62000: connection refused", "queue_failed"
	v.rt2.send(unc)
	g.Await(t, gc, "the unconfirmed event", func(e testkit.Event) bool { return e.Kind == "unconfirmed" })
	all := ""
	for _, e := range g.Since(gc, nil) {
		all += e.Data + "\n"
	}
	secrets := []string{"KEQ0000100", "KEQ0000300", "KEQ0000400", "127.0.0.1", devIn.Serial, v.roomDevice(t, v.rt2, 1).Serial, v.roomDevice(t, v.rt, 1).Serial, "stored_name"}
	for _, secret := range secrets {
		if secret != "" && strings.Contains(all, secret) {
			t.Errorf("the guest's stream names %q: %s", secret, all)
		}
	}
	if !strings.Contains(all, "queue_failed") {
		t.Errorf("the failure's code is gone: %s", all)
	}
}

// The findings of a room and of its devices name other rooms and devices of
// the Cube: a scoped view has none, in the rooms and in an event's state.
func TestScopedViewHasNoMismatches(t *testing.T) {
	t.Parallel()
	mm := []view.Mismatch{{}}
	dev := view.Device{RFAddress: "0a0201", Serial: "NEQ0000201", StoredName: "x", Mismatches: mm}
	room := scopedRoom(view.Room{ID: 1, StoredName: "y", Mismatches: mm, Devices: []view.Device{dev}})
	if room.Mismatches != nil || room.Devices[0].Mismatches != nil || room.StoredName != "" || room.Devices[0].Serial != "" {
		t.Errorf("a scoped room: %+v", room)
	}
	for _, st := range []any{dev, &dev} {
		out := scopedEvent(event{Kind: "state", State: st, Summary: map[string]any{"a": 1}, Error: "x"})
		var d view.Device
		switch o := out.State.(type) {
		case view.Device:
			d = o
		case *view.Device:
			d = *o
		}
		if d.Mismatches != nil || out.Summary != nil || out.Error != "" {
			t.Errorf("a scoped event: %+v", out)
		}
	}
	if len(dev.Mismatches) != 1 {
		t.Error("the ring's device was written to")
	}
	if b := scopedEvent(event{Kind: "battery", Summary: map[string]any{"level": "low", "from": "ok"}}); len(b.Summary) != 1 || b.Summary["level"] != "low" {
		t.Errorf("a battery's summary: %v", b.Summary)
	}
}

// A user removed ends its streams at once, as an apartment written does,
// where the keep-alive is an hour away.
func TestRemovedUserEndsItsStreamAtOnce(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	v.keepAliveByTest()
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	g := v.openApt(t, ginaKey, "", "")
	aptBurst(t, g, 0, p1, p2)
	if code, text := callAPI(t, v.ts, "DELETE", "/api/v1/users/gina", "secret", ""); code != 200 {
		t.Fatalf("the removal: %d %s", code, text)
	}
	testkit.Eventually(t, "the stream's end", g.Ended)
	if g.Err() != nil {
		t.Fatalf("cut, not ended: %v", g.Err())
	}
}

// A guest's write whose body comes after its stay ended is answered by the
// scope of then: the principal is asked again once the body is read, and the
// apartment's route with it.
func TestScopedApartmentWriteIsAskedAgainAfterItsBody(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	stay := v.stayNow(t, time.Now(), "casa", gina.Name)
	const body = `{"mode":"manual","temp":21}`
	held := testkit.HoldRequest(t, v.ts.Listener.Addr().String(), "PUT",
		"/api/v1/apartments/casa/rooms/"+v.room["KEQ0000300"][2]+"/setpoint",
		http.Header{"Authorization": {"Bearer " + ginaKey}, "Content-Type": {"application/json"}}, body, 4)
	held.Held()
	if _, _, err := v.st.EndStay(t.Context(), "casa", gina.Name, stay.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	resp := held.Finish("the write whose stay ended")
	defer resp.Body.Close()
	text, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 404 || answerCode(string(text)) != "apartment_unknown" {
		t.Errorf("a write after the stay ended: %d %s", resp.StatusCode, text)
	}
}
