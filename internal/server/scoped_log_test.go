// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/view"
)

// The log, its alerts and the settle for a scoped principal inside its stays'
// windows (AP Apartments v1.5, Block 12): the rows of the rooms of its scope
// written during one of its own stays, its own account's lines besides, told
// without a serial, a name the Cube holds or another user's name; the stay routes
// without their guard, and a stay shortened or ended through them ends the
// stream at once. The rig is the scoped stream rig's: the view rig's two
// Cubes on a clock the test moves, the apartment "casa" (room 1 and 3 of the
// first Cube, room 2 of the second), "other" (room 2 of the first), and gina,
// a guest in casa from an hour ago to an hour ahead.

// roomRowID is the rooms.id of the room of the Cube.
func (v viewRig) roomRowID(t *testing.T, cube string, room uint8) int64 {
	t.Helper()
	id := v.s.runtimeOfSerial(cube).roomRow(room)
	if id == 0 {
		t.Fatalf("no row id of room %d of %s", room, cube)
	}
	return id
}

// roomLine writes a row of the log of the Cube at at, of the room (a rooms.id,
// 0 for none) and the device life (a devices.id, 0 for none), named by its
// summary's "n".
func (v viewRig) roomLine(t *testing.T, cube string, at time.Time, room, device int64, ev event) int64 {
	t.Helper()
	ev.Time = at
	if ev.Kind == "" {
		ev.Kind = "change"
	}
	se := storedEvent(v.cubeIDOf(t, cube), ev)
	se.RoomID, se.DeviceID = room, device
	if err := v.st.InsertEvent(t.Context(), se); err != nil {
		t.Fatal(err)
	}
	rows := storekit.Events(t, v.st, store.EventQuery{CubeID: se.CubeID, Audit: true, Limit: 1})
	return rows[0].ID
}

// The window: gina reads the rows of casa's rooms written during her stays,
// the earlier one included while the current goes on, and none of the gap,
// of the guest before her, of a room outside her apartment or of no room;
// her own failed sign-in is among the lines; no serial is on a row.
func TestScopedLogReadsItsWindows(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	now := clock.Now()
	v.stayBetween(t, clock, "casa", gina.Name, -30, -26) // an earlier stay
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	room2 := v.roomRowID(t, "KEQ0000100", 2) // of "other"
	cubeLine := event{Source: "cube", Serial: "KEQ0000100", Summary: map[string]any{"n": 1}}
	dev := event{Source: "device", Device: "0a0102", Serial: "JEQ0000502", Summary: map[string]any{"n": 2}}
	at := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }
	ids := map[string]int64{
		"before-her":   v.roomLine(t, "KEQ0000100", at(-40), room1, 0, dev),
		"earlier":      v.roomLine(t, "KEQ0000100", at(-28), room1, 0, dev),
		"earlier-cube": v.roomLine(t, "KEQ0000100", at(-27), room1, 0, cubeLine),
		"gap":          v.roomLine(t, "KEQ0000100", at(-10), room1, 0, dev),
		"now":          v.roomLine(t, "KEQ0000100", at(-0.5), room1, 0, dev),
		"other-room":   v.roomLine(t, "KEQ0000100", at(-0.5), room2, 0, dev),
		"no-room":      v.roomLine(t, "KEQ0000100", at(-0.5), 0, 0, dev),
		"future":       v.roomLine(t, "KEQ0000100", at(0.5), room1, 0, dev),
	}
	own := addFailedSignIn(t, v.st, "gina", time.Time{})
	want := []int64{ids["earlier"], ids["earlier-cube"], ids["now"], ids["future"], own}
	slices.Sort(want)
	lines := logLinesOf(t, v.ts, key, "?level=debug", nil)
	if got := lineIDs(lines); !slices.Equal(got, want) {
		t.Errorf("the log lists %v, want %v (earlier, earlier-cube, now, future, own)", got, want)
	}
	for _, l := range lines {
		if _, has := l["cube_serial"]; has {
			t.Errorf("a line with the Cube's S/N: %v", l)
		}
		if l["source"] == "cube" && l["serial"] != nil && l["serial"] != "" {
			t.Errorf("a Cube's own line with its serial: %v", l)
		}
		if l["serial"] != nil {
			t.Errorf("a line with a serial: %v", l)
		}
	}
	// pages: forward after a cursor and the last of a limit
	if got := logIDsOf(t, v.ts, key, fmt.Sprintf("?level=debug&after=%d&limit=2", want[0]), nil); !slices.Equal(got, want[1:3]) {
		t.Errorf("a page forward lists %v, want %v", got, want[1:3])
	}
	if got := logIDsOf(t, v.ts, key, "?level=debug&limit=2", nil); !slices.Equal(got, want[3:]) {
		t.Errorf("the last page lists %v, want %v", got, want[3:])
	}
	// the stay ended: nothing of the rooms, the own line stays
	if code, text := callAPI(t, v.ts, "DELETE", stayURL(gina.Name, v.stayOf(t, gina, "casa", true)), "secret", ""); code != 200 {
		t.Fatalf("end the stay: %d %s", code, text)
	}
	if got := logIDsOf(t, v.ts, key, "?level=debug", nil); !slices.Equal(got, []int64{own}) {
		t.Errorf("after the stay's end the log lists %v, want the own line %d", got, own)
	}
	// an unscoped principal reads them all
	all := logIDsOf(t, v.ts, "secret", "?level=debug&limit=1000", nil)
	for name, id := range ids {
		if !slices.Contains(all, id) {
			t.Errorf("the owner's log misses %s", name)
		}
	}
}

// stayOf is the id of gina's stay in the apartment now (current, or with
// current false the first other).
func (v viewRig) stayOf(t *testing.T, u store.User, apt string, current bool) string {
	t.Helper()
	rows, err := v.st.StaysOf(t.Context(), u.UUID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ApartmentKey == apt && (v.st.State(r.Stay) == store.StayCurrent) == current {
			return r.ID
		}
	}
	t.Fatalf("no stay of %s in %s", u.Name, apt)
	return ""
}

// A membership made in advance reads none of the previous guest's log, and
// the next guest's is not read after the stay: hana's stay begins after
// gina's rows were written, and ends before ivo's begins.
func TestScopedLogMembershipInAdvance(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	hana, hanaKey := v.guest(t, "hana", lodgerN, 0)
	ivo, ivoKey := v.guest(t, "ivo", lodgerN, 0)
	// made now, from two and from five hours ahead
	v.stayBetween(t, clock, "casa", hana.Name, 2, 4)
	v.stayBetween(t, clock, "casa", ivo.Name, 5, 7)
	dev := event{Source: "device", Device: "0a0102", Serial: "JEQ0000502", Summary: map[string]any{"n": 3}}
	before := v.roomLine(t, "KEQ0000100", now.Add(30*time.Minute), room1, 0, dev)
	hers := v.roomLine(t, "KEQ0000100", now.Add(3*time.Hour), room1, 0, dev)
	his := v.roomLine(t, "KEQ0000100", now.Add(6*time.Hour), room1, 0, dev)
	clock.Add(3*time.Hour + 30*time.Minute) // hana's stay is current, gina's is over, ivo's is to come
	if got := logIDsOf(t, v.ts, hanaKey, "?level=debug", nil); !slices.Equal(got, []int64{hers}) {
		t.Errorf("hana reads %v, want only %d, written in her stay (%d is the previous guest's, %d the next's)", got, hers, before, his)
	}
	if got := logIDsOf(t, v.ts, ivoKey, "?level=debug", nil); len(got) != 0 {
		t.Errorf("ivo reads %v before its stay", got)
	}
	clock.Add(3 * time.Hour) // hana's is over, ivo's is current
	if got := logIDsOf(t, v.ts, ivoKey, "?level=debug", nil); !slices.Equal(got, []int64{his}) {
		t.Errorf("ivo reads %v, want only %d", got, his)
	}
	if got := logIDsOf(t, v.ts, hanaKey, "?level=debug", nil); len(got) != 0 {
		t.Errorf("hana reads %v after its stay", got)
	}
}

// Alerts of the house in the windows: a warning of a room of casa written in
// gina's stay is hers to see, with its line and no S/N, but the house's to
// settle, not hers (403; AP Apartments v1.5, Block 12, D66-A); one of the gap,
// of another apartment's room and of a Cube without a room is as unknown to
// her as an id no alert has.
func TestScopedAlertsAndSettleFollowTheWindow(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	now := clock.Now()
	v.stayBetween(t, clock, "casa", gina.Name, -30, -26)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	room2 := v.roomRowID(t, "KEQ0000100", 2)
	warn := func(h float64, room int64) int64 {
		return v.roomLine(t, "KEQ0000100", now.Add(time.Duration(h*float64(time.Hour))), room, 0,
			event{Kind: "unconfirmed", Source: "queue", Level: "warn", Serial: "KEQ0000100", Summary: map[string]any{"room": 1, "write": writeSetpoint, "target": "room:1"}})
	}
	inStay, earlier := warn(-0.5, room1), warn(-28, room1)
	gap, other, none := warn(-10, room1), warn(-0.5, room2), warn(-0.5, 0)
	alerts, _ := alertsOf(t, v.ts, key, "?lines=true")
	if got := alertIDs(alerts); !slices.Equal(got, []int64{earlier, inStay}) { // newest first
		t.Fatalf("gina's alerts %v, want %v", got, []int64{earlier, inStay})
	}
	for _, a := range alerts {
		if a.CubeSerial != "" || a.Line["cube_serial"] != nil {
			t.Errorf("an alert with the Cube's S/N: %+v", a)
		}
		if a.Settle != nil && *a.Settle {
			t.Errorf("alert %d of the house is listed to settle: %+v", a.ID, a)
		}
	}
	unknown, _ := settleAlertBody(t, v.ts, key, 999999999)
	for what, id := range map[string]int64{"the gap's": gap, "another room's": other, "a line without a room": none} {
		status, code := settleAlert(t, v.ts, key, id)
		body, _ := settleAlertBody(t, v.ts, key, id)
		if status != 404 || code != "alert_unknown" || body != strings.ReplaceAll(unknown, "999999999", strconv.FormatInt(id, 10)) {
			t.Errorf("gina settles %s alert: %d %s %s", what, status, code, body)
		}
	}
	// listed to her, so a 403 and not a 404; the alert stays open for her and
	// for the owner (D66-A)
	for _, id := range []int64{inStay, earlier} {
		if status, code := settleAlert(t, v.ts, key, id); status != 403 || code != "alert_settle_forbidden" {
			t.Errorf("gina settles the house's alert %d: %d %s, want 403 alert_settle_forbidden", id, status, code)
		}
	}
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{earlier, inStay}) {
		t.Errorf("gina's alerts after her refused settle: %v", got)
	}
	if got := alertIDs(mustAlerts(t, v.ts, "secret")); !slices.Contains(got, inStay) {
		t.Errorf("the owner's alerts after gina's refused settle: %v", got)
	}
	// the owner settles it, and it is gone from gina's list too
	if status, code := settleAlert(t, v.ts, "secret", inStay); status != 200 {
		t.Fatalf("the owner settles it: %d %s", status, code)
	}
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{earlier}) {
		t.Errorf("gina's alerts after the owner's settle: %v", got)
	}
	if got := alertIDs(mustAlerts(t, v.ts, "secret")); slices.Contains(got, inStay) || !slices.Contains(got, gap) {
		t.Errorf("the owner's alerts after the settle: %v", got)
	}
	// her own failed sign-in is still listed and settled
	own := addFailedSignIn(t, v.st, "gina", time.Time{})
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{own, earlier}) {
		t.Errorf("gina's alerts with her own: %v", got)
	}
	if status, code := settleAlert(t, v.ts, key, own); status != 200 {
		t.Errorf("gina settles her own: %d %s", status, code)
	}
}

// A device moved to another apartment's room with a new life: casa's guest
// reads the rows of its room and its room's setpoint, the other's the rows of
// the new life; a row written between the move's radio writes and the new
// life carries the old life and the new room, and is the old room's: casa's
// guest reads it, the other's does not (S3).
func TestScopedLogDeviceMovedBetweenApartments(t *testing.T) {
	t.Parallel()
	v, clock, _, ginaKey := scopedStreamRig(t)
	gus, gusKey := v.guest(t, "gus", lodgerN, 0)
	v.stayBetween(t, clock, "other", gus.Name, -1, 1)
	now := clock.Now()
	rt := v.s.runtimeOfSerial("KEQ0000100")
	d, ok, err := v.st.DeviceByRF(t.Context(), rt.storeID.Load(), v.roomDevice(t, rt, 1).RFAddress)
	if err != nil || !ok {
		t.Fatalf("the device's life: %v %v", ok, err)
	}
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	room2 := v.roomRowID(t, "KEQ0000100", 2)
	dev := event{Source: "device", Device: d.RFAddress, Serial: d.Serial, Summary: map[string]any{"n": 5}}
	oldRow := v.roomLine(t, "KEQ0000100", now.Add(time.Minute), room1, d.ID, dev)
	setpoint := v.roomLine(t, "KEQ0000100", now.Add(2*time.Minute), room1, 0, event{Kind: "change", Source: "config", Summary: map[string]any{"n": 6}})
	moveRow := v.roomLine(t, "KEQ0000100", now.Add(3*time.Minute), room2, d.ID, dev)
	clock.Add(5 * time.Minute) // the new life starts after the move's rows
	nl, err := v.st.NewLifeOnMove(t.Context(), d.ID, room1, room2)
	if err != nil {
		t.Fatal(err)
	}
	newRow := v.roomLine(t, "KEQ0000100", clock.Now().Add(time.Minute), room2, nl.ID, dev)
	if got := logIDsOf(t, v.ts, ginaKey, "?level=debug", nil); !slices.Equal(got, []int64{oldRow, setpoint, moveRow}) {
		t.Errorf("casa's guest reads %v, want %v", got, []int64{oldRow, setpoint, moveRow})
	}
	if got := logIDsOf(t, v.ts, gusKey, "?level=debug", nil); !slices.Equal(got, []int64{newRow}) {
		t.Errorf("the other's guest reads %v, want %v (not the move's %d)", got, []int64{newRow}, moveRow)
	}
	// room= goes by the room a row is read by: the move's row answers for the
	// room the device left, never for the one it went to (AP Apartments v1.6,
	// Block 19 item 2)
	rt2 := v.s.runtimeOfSerial("KEQ0000100")
	uid := func(n uint8) string { return v.room[rt2.cubeSerial()][n] }
	for q, want := range map[string][]int64{uid(1): {oldRow, setpoint, moveRow}, uid(2): nil} {
		if got := logIDsOf(t, v.ts, ginaKey, "?level=debug&room="+q, nil); !slices.Equal(got, want) {
			t.Errorf("casa's guest, room %s: %v, want %v", q, got, want)
		}
	}
	if got := logIDsOf(t, v.ts, gusKey, "?level=debug&room="+uid(2), nil); !slices.Equal(got, []int64{newRow}) {
		t.Errorf("the other's guest, its room: %v, want %v", got, []int64{newRow})
	}
}

// The stay routes are open and nudge the streams: a stay shortened or ended
// through them ends the guest's stream at once, with no keep-alive (the rig
// runs none); that a stay of another apartment ends none is
// TestStayRouteOfAnotherApartmentKeepsTheStreamOpen.
func TestStayRoutesNudgeTheStreams(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*testing.T, viewRig, *testkit.Clock, store.User, string) (string, string){
		"shortened": func(t *testing.T, v viewRig, clock *testkit.Clock, gina store.User, stay string) (string, string) {
			end := clock.Now().Add(10 * time.Minute).In(zurich).Format(store.LocalLayout)
			start := clock.Now().Add(-time.Hour).In(zurich).Format(store.LocalLayout)
			return "PUT", fmt.Sprintf(`{"starts_local": %q, "ends_local": %q}`, start, end)
		},
		"ended": func(t *testing.T, v viewRig, clock *testkit.Clock, gina store.User, stay string) (string, string) {
			return "DELETE", ""
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v, clock, gina, key := scopedStreamRig(t)
			w := v.openApt(t, key, "", "")
			v.keepAlive("nothing changed", []eventStream{w}, nil)
			stay := v.stayOf(t, gina, "casa", true)
			method, body := change(t, v, clock, gina, stay)
			if code, text := callAPI(t, v.ts, method, stayURL(gina.Name, stay), "secret", body); code != 200 {
				t.Fatalf("%s the stay: %d %s", method, code, text)
			}
			testkit.Eventually(t, "the stream ended by the route's nudge", w.Ended)
		})
	}
}

// lineByID is the line of the id among the lines.
func lineByID(t *testing.T, lines []map[string]any, id int64) map[string]any {
	t.Helper()
	for _, l := range lines {
		if int64(l["id"].(float64)) == id {
			return l
		}
	}
	t.Fatalf("no line %d among %v", id, lineIDs(lines))
	return nil
}

// A row of a room tells the guest nothing of the house, whoever wrote it:
// no serial anywhere (the line's, the state's, a change's target, a
// summary's), no name the Cube holds, no address in an error text, no
// finding, no one's name (the review's item 1).
func TestScopedLogHasNoHouseInIt(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	hana, _ := v.guest(t, "hana", lodgerN, 0)
	ev := event{Kind: "change", Source: "device", Device: "0a0102", Serial: "MEQ0000777", Level: "warn",
		Error: "dial tcp 192.168.1.50:62910: refused", Summary: map[string]any{"target": "MEQ0000777", "name": "Bad", "room_name": "Bad", "n": 9},
		Code: "stay_overlap", Params: map[string]any{"user": "hana", "address": "192.168.1.50", "room": 1},
		State:       view.Device{RFAddress: "0a0102", Serial: "MEQ0000777", StoredName: "Radiator of the owner"},
		Changes:     map[string]view.Change{"stored_name": {From: "a", To: "b"}, "serial": {From: "", To: "MEQ0000777"}, "temp": {From: 1.0, To: 2.0}},
		ListChanges: []listChange{{Device: "0a0102", Serial: "MEQ0000888"}}}
	ev.userID = hana.ID
	id := v.roomLine(t, "KEQ0000100", now.Add(-10*time.Minute), room1, 0, ev)
	virtual := v.roomLine(t, "KEQ0000100", now.Add(-9*time.Minute), room1, 0, event{Kind: "state", Source: "device", Device: "0a0103", Serial: "VEQ0000001",
		State: view.Device{RFAddress: "0a0103", Serial: "VEQ0000001", Virtual: true}})
	lines := logLinesOf(t, v.ts, key, "?level=debug", nil)
	l := lineByID(t, lines, id)
	b, _ := json.Marshal(l)
	for _, k := range []string{"by", "effective_user", "real_user", "serial", "error", "summary", "list_changes"} {
		if _, has := l[k]; has {
			t.Errorf("the line has %q: %s", k, b)
		}
	}
	for _, leak := range []string{"hana", "MEQ0000", "192.168", "Radiator", "stored_name", "dial tcp"} {
		if strings.Contains(string(b), leak) {
			t.Errorf("the line says %q: %s", leak, b)
		}
	}
	if st, _ := l["state"].(map[string]any); st == nil || st["device"] == nil && st["rf_address"] == nil {
		t.Errorf("the line's state is gone: %s", b)
	}
	if ch, _ := l["changes"].(map[string]any); ch["temp"] == nil || len(ch) != 1 {
		t.Errorf("the changes: %v", l["changes"])
	}
	if p, _ := l["params"].(map[string]any); p["room"] == nil || len(p) != 1 {
		t.Errorf("the params: %v", l["params"])
	}
	// a virtual wall thermostat's serial is the server's own and stays
	if st, _ := lineByID(t, lines, virtual)["state"].(map[string]any); st["serial"] != "VEQ0000001" {
		t.Errorf("a virtual device's state: %v", st)
	}
	// the alert's line is told the same, and its own serial is gone
	alerts, _ := alertsOf(t, v.ts, key, "?lines=true")
	if len(alerts) != 1 || alerts[0].ID != id {
		t.Fatalf("the alerts: %+v", alerts)
	}
	ab, _ := json.Marshal(alerts[0])
	for _, leak := range []string{"hana", "MEQ0000", "192.168", "dial tcp", `"by"`, `"serial"`} {
		if strings.Contains(string(ab), leak) {
			t.Errorf("the alert says %q: %s", leak, ab)
		}
	}
}

// The names of a row: the reader's own and those of the users it made are
// kept; its maker's, another guest's of the same apartment and what an
// integration's call names beside them are not (D64-A). The log's filters
// that would tell the rest are refused, a name or a serial.
func TestScopedLogNamesOnlyTheReaderAndItsMade(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	boss, _ := v.guest(t, "boss", store.RoleManager, 0)
	if _, err := storekit.Raw(t, v.st).ExecContext(t.Context(), `UPDATE users SET invited_by = ? WHERE id = ?`, boss.ID, gina.ID); err != nil {
		t.Fatal(err)
	}
	kid, _ := v.guest(t, "kid", lodgerN, gina.ID) // made by gina
	hana, _ := v.guest(t, "hana", lodgerN, 0)     // another guest of casa
	line := func(h int, eff, real int64) int64 {
		ev := event{Kind: "change", Source: "config", Summary: map[string]any{"n": h}}
		ev.userID, ev.realUserID = eff, real
		return v.roomLine(t, "KEQ0000100", now.Add(-time.Duration(h)*time.Minute), room1, 0, ev)
	}
	byGina, byKid, byBoss, byHana := line(1, gina.ID, 0), line(2, kid.ID, 0), line(3, boss.ID, 0), line(4, hana.ID, 0)
	viaIntegration := line(5, kid.ID, hana.ID) // effective: its made user, real: another
	lines := logLinesOf(t, v.ts, key, "?level=debug&limit=1000", nil)
	nameOf := func(id int64, field string) string {
		u, _ := lineByID(t, lines, id)[field].(map[string]any)
		n, _ := u["name"].(string)
		return n
	}
	for what, c := range map[string]struct {
		id          int64
		field, want string
	}{
		"a row by the reader":                            {byGina, "effective_user", "gina"},
		"a row by the reader, by":                        {byGina, "by", "gina"},
		"a row by a user it made":                        {byKid, "effective_user", "kid"},
		"a row by its maker":                             {byBoss, "effective_user", ""},
		"a row by its maker, by":                         {byBoss, "by", ""},
		"a row by another guest of its apartment":        {byHana, "effective_user", ""},
		"an integration's row, the made effective user":  {viaIntegration, "effective_user", "kid"},
		"an integration's row, the real user is another": {viaIntegration, "real_user", ""},
	} {
		if got := nameOf(c.id, c.field); got != c.want {
			t.Errorf("%s: %s is %q, want %q", what, c.field, got, c.want)
		}
	}
	// the filters: itself and a made user are asked for, any other name and
	// a serial are refused with one answer, a name that exists or not
	for _, q := range []string{"?user=gina", "?user=GINA", "?user=kid", "?device=0a0102"} {
		if code, body := callAPI(t, v.ts, "GET", "/api/v1/log"+q, key, ""); code != 200 {
			t.Errorf("GET /log%s: %d %s", q, code, body)
		}
	}
	if got := logIDsOf(t, v.ts, key, "?user=kid", nil); !slices.Equal(got, []int64{byKid, viaIntegration}) {
		t.Errorf("the rows of kid: %v, want %v", got, []int64{byKid, viaIntegration})
	}
	var refusals []string
	for _, name := range []string{"hana", "boss", "nobody-at-all"} {
		code, body := callAPI(t, v.ts, "GET", "/api/v1/log?user="+name, key, "")
		if code != 400 {
			t.Errorf("GET /log?user=%s: %d %s, want 400", name, code, body)
		}
		refusals = append(refusals, strings.ReplaceAll(body, name, "X"))
	}
	if refusals[0] != refusals[1] || refusals[1] != refusals[2] {
		t.Errorf("a name that exists is told from one that does not: %q", refusals)
	}
	for _, q := range []string{"?serial=MEQ0000777", "?device=MEQ0000777"} {
		if code, body := callAPI(t, v.ts, "GET", "/api/v1/log"+q, key, ""); code != 400 {
			t.Errorf("GET /log%s: %d %s, want 400", q, code, body)
		}
	}
}

// A flapping Cube elsewhere with more lines than the alerts scan does not
// crowd out the guest's alert: it is listed, and the house's to settle, not
// hers (the review's item 6; D66-A).
func TestScopedAlertsAreNotCrowdedOutByTheHouse(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	room2 := v.roomRowID(t, "KEQ0000100", 2) // of "other"
	warn := func(at time.Time, room int64, n int) int64 {
		return v.roomLine(t, "KEQ0000100", at, room, 0, event{Kind: "unconfirmed", Source: "queue", Level: "warn",
			Summary: map[string]any{"room": 1, "write": writeSetpoint, "target": "room:1", "n": n}})
	}
	mine := warn(now.Add(-30*time.Minute), room1, 0)
	for i := 0; i < maxAlertPage+100; i++ {
		warn(now.Add(-20*time.Minute+time.Duration(i)*time.Millisecond), room2, i+1)
	}
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{mine}) {
		t.Fatalf("the guest's alerts: %v, want only %d", got, mine)
	}
	if status, code := settleAlert(t, v.ts, key, mine); status != 403 || code != "alert_settle_forbidden" {
		t.Errorf("the guest settles it: %d %s, want 403 alert_settle_forbidden", status, code)
	}
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{mine}) {
		t.Errorf("after the refused settle: %v, want it listed", got)
	}
}

// A stay made late reads nothing before it, in the server's answer too.
func TestScopedLogAStayMadeLateReadsNoEarlierRow(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	ivo, ivoKey := v.guest(t, "ivo", lodgerN, 0)
	at := func(h time.Duration) string { return now.Add(h).In(zurich).Format(store.LocalLayout) }
	// made now, though it says it began three hours ago
	if _, err := v.st.AddStay(t.Context(), "casa", ivo.Name, at(-3*time.Hour), at(5*time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	dev := event{Source: "device", Device: "0a0102", Summary: map[string]any{"n": 1}}
	before := v.roomLine(t, "KEQ0000100", now.Add(-2*time.Hour), room1, 0, dev)
	after := v.roomLine(t, "KEQ0000100", now.Add(time.Minute), room1, 0, dev)
	got := logIDsOf(t, v.ts, ivoKey, "?level=debug", nil)
	if slices.Contains(got, before) || !slices.Contains(got, after) {
		t.Errorf("ivo reads %v: not %d (before the stay was made), but %d", got, before, after)
	}
}

// A name taken again is another user: the removed user's rows keep its id, so
// a row by a removed "maria" that gina did not make does not show her name,
// or her display name, to gina once gina makes a user of that name, on a
// row and on an alert's line; the filter by name reads the user the name
// names now, whose rows these are not (the re-review's item 1).
func TestScopedLogNameTakenAgainIsAnotherUser(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	ctx := t.Context()
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	old, err := v.st.AddUser(ctx, store.User{Name: "maria", DisplayName: "Maria Rossi", Role: store.RoleGuest}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	ev := event{Kind: "change", Source: "config", Summary: map[string]any{"n": 1}}
	ev.userID = old.ID
	row := v.roomLine(t, "KEQ0000100", now.Add(-10*time.Minute), room1, 0, ev)
	alert := event{Kind: "unconfirmed", Source: "queue", Level: "warn", Summary: map[string]any{"room": 1, "write": writeSetpoint}}
	alert.userID = old.ID
	alertID := v.roomLine(t, "KEQ0000100", now.Add(-9*time.Minute), room1, 0, alert)
	if err := v.st.DeleteUser(ctx, "maria", 0); err != nil {
		t.Fatal(err)
	}
	mine, err := v.st.AddUser(ctx, store.User{Name: "maria", Role: store.RoleGuest}, "", gina.ID) // made by gina
	if err != nil {
		t.Fatal(err)
	}
	line := lineByID(t, logLinesOf(t, v.ts, key, "?level=debug&limit=1000", nil), row)
	if b, _ := json.Marshal(line); strings.Contains(string(b), "maria") || strings.Contains(string(b), "Rossi") {
		t.Errorf("the removed maria's row tells her name: %s", b)
	}
	alerts, _ := alertsOf(t, v.ts, key, "?lines=true")
	if len(alerts) != 1 || alerts[0].ID != alertID {
		t.Fatalf("the alerts: %+v", alerts)
	}
	if b, _ := json.Marshal(alerts[0]); strings.Contains(string(b), "maria") || strings.Contains(string(b), "Rossi") {
		t.Errorf("the alert's line tells the removed maria's name: %s", b)
	}
	// the name filter reads the user made now: not the removed one's rows
	if got := logIDsOf(t, v.ts, key, "?level=debug&user=maria", nil); slices.Contains(got, row) {
		t.Errorf("?user=maria lists the removed maria's row: %v", got)
	}
	// a row of the made maria is told with her name
	ev.userID = mine.ID
	again := v.roomLine(t, "KEQ0000100", now.Add(-8*time.Minute), room1, 0, ev)
	by, _ := lineByID(t, logLinesOf(t, v.ts, key, "?level=debug&limit=1000", nil), again)["by"].(map[string]any)
	if by["name"] != "maria" {
		t.Errorf("a row by the maria gina made: by %v", by)
	}
}

// A failed sign-in on a name that a user the reader made now has, from before
// that user was made, is not the made user's: it is not listed to its maker,
// with its address or without, while one after it is (the re-review's item 2).
func TestScopedAlertsOfAMadeUserStartAtItsCreation(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	ctx := t.Context()
	if _, err := v.st.AddRole(ctx, store.Role{Key: "maker-n", Capabilities: []string{"read", "setpoint", "notifications", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	mia, miaKey := v.guest(t, "mia", "maker-n", 0)
	v.stayBetween(t, clock, "casa", mia.Name, -1, 1)
	insertLine(t, v.st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", Time: clock.Now().Add(-5 * time.Minute),
		Summary: map[string]any{"user": "maria", "remote": "198.51.100.77"}, audit: true})
	before := storeEventID(t, v.st, 0, "login_failed")
	clock.Add(time.Minute)
	if _, err := v.st.AddUser(ctx, store.User{Name: "maria", Role: store.RoleGuest}, "", mia.ID); err != nil {
		t.Fatal(err)
	}
	clock.Add(time.Minute)
	insertLine(t, v.st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", Time: clock.Now(),
		Summary: map[string]any{"user": "maria", "remote": "198.51.100.78"}, audit: true})
	after := storeEventID(t, v.st, 0, "login_failed")
	alerts, _ := alertsOf(t, v.ts, miaKey, "?lines=true")
	got := alertIDs(alerts)
	if slices.Contains(got, before) || !slices.Contains(got, after) {
		t.Errorf("mia's alerts %v: not the sign-in %d from before the made maria existed, but %d after it", got, before, after)
	}
	if ids := logIDsOf(t, v.ts, miaKey, "?level=debug&limit=1000", nil); slices.Contains(ids, before) || !slices.Contains(ids, after) {
		t.Errorf("mia's log %v: not %d, but %d", ids, before, after)
	}
}

// A failed sign-in of a user the reader made stays that user's when the user
// gets another login name: it is listed to the maker then, and one of a
// user of another's who has the name now is not.
func TestScopedAlertsOfAMadeUserAfterRename(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	ctx := t.Context()
	if _, err := v.st.AddRole(ctx, store.Role{Key: "maker-r", Capabilities: []string{"read", "setpoint", "notifications", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	mia, miaKey := v.guest(t, "mia", "maker-r", 0)
	v.stayBetween(t, clock, "casa", mia.Name, -1, 1)
	made, err := v.st.AddUser(ctx, store.User{Name: "maria", Role: store.RoleGuest}, "", mia.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := v.st.AddUser(ctx, store.User{Name: "nora", Role: store.RoleGuest}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	clock.Add(time.Minute)
	failed := func(u store.User) int64 {
		t.Helper()
		insertLine(t, v.st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", Time: clock.Now(),
			Summary: map[string]any{"user": "maria", "user_uuid": u.UUID, "remote": "198.51.100.77"}, audit: true})
		return storeEventID(t, v.st, 0, "login_failed")
	}
	hers := failed(made)
	for _, names := range [][2]string{{"maria", "marie"}, {"nora", "maria"}} {
		if _, err := v.st.RenameUser(ctx, names[0], names[1], "", 0); err != nil {
			t.Fatal(err)
		}
	}
	clock.Add(time.Minute)
	others := failed(other)
	alerts, _ := alertsOf(t, v.ts, miaKey, "?lines=true")
	if got := alertIDs(alerts); !slices.Contains(got, hers) || slices.Contains(got, others) {
		t.Errorf("mia's alerts %v: want the sign-in %d of the user she made, and not %d of who has the name now", got, hers, others)
	}
	if ids := logIDsOf(t, v.ts, miaKey, "?level=debug&limit=1000", nil); !slices.Contains(ids, hers) || slices.Contains(ids, others) {
		t.Errorf("mia's log %v: want %d, not %d", ids, hers, others)
	}
}

// A row written during a move is read by the room the device left, and says
// nothing of the room it went to: no room id or uid in its state or its changes
// (the re-review's item 6); a row of the room itself keeps them.
func TestScopedLogOfAMoveNamesNoOtherRoom(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	now := clock.Now()
	rt := v.s.runtimeOfSerial("KEQ0000100")
	d, ok, err := v.st.DeviceByRF(t.Context(), rt.storeID.Load(), v.roomDevice(t, rt, 1).RFAddress)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	room1, room2 := v.roomRowID(t, "KEQ0000100", 1), v.roomRowID(t, "KEQ0000100", 2)
	uid2 := rt.roomInfo()[2].UID
	state := func(room uint8, uid string) view.Device {
		return view.Device{RFAddress: d.RFAddress, Serial: d.Serial, RoomID: room, RoomUID: uid, Name: "Bad"}
	}
	own := v.roomLine(t, "KEQ0000100", now.Add(time.Minute), room1, d.ID, event{Kind: "state", Source: "device", Device: d.RFAddress,
		State: state(1, rt.roomInfo()[1].UID), Changes: map[string]view.Change{"room_id": {From: 0, To: 1}}})
	moveRow := v.roomLine(t, "KEQ0000100", now.Add(3*time.Minute), room2, d.ID, event{Kind: "state", Source: "device", Device: d.RFAddress,
		State: state(2, uid2), Changes: map[string]view.Change{"room_id": {From: 1, To: 2}, "setpoint": {From: 18.0, To: 19.0}}})
	clock.Add(5 * time.Minute)
	if _, err := v.st.NewLifeOnMove(t.Context(), d.ID, room1, room2); err != nil {
		t.Fatal(err)
	}
	lines := logLinesOf(t, v.ts, key, "?level=debug", nil)
	moved := lineByID(t, lines, moveRow)
	if b, _ := json.Marshal(moved); strings.Contains(string(b), uid2) || strings.Contains(string(b), `"room_id"`) || strings.Contains(string(b), `"room_uid"`) {
		t.Errorf("the move's row names the other room: %s", b)
	}
	if ch, _ := moved["changes"].(map[string]any); ch["setpoint"] == nil {
		t.Errorf("the move's row lost its setpoint change: %v", moved["changes"])
	}
	if b, _ := json.Marshal(lineByID(t, lines, own)); !strings.Contains(string(b), `"room_id"`) {
		t.Errorf("a row of the room itself lost its room: %s", b)
	}
}

// The summary a guest keeps of its own command and unconfirmed lines is what
// the page words them by, and no more: the state and budget of a failed command, the
// write, the room, the outcome and the devices by radio address with what they
// show; never the target, the key, a serial or a device's flags.
func TestScopedLogKeepsTheWordsOfACommandAndAnUnconfirmedWrite(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	cmd := v.roomLine(t, "KEQ0000100", now.Add(-5*time.Minute), room1, 0, event{Kind: "command", Source: "queue", Level: "warn", Code: "command_discarded",
		Params:  map[string]any{"room": 1, "address": "192.168.1.50", "user": "owner"},
		Summary: map[string]any{"state": "dropped", "step": 4, "key": "setpoint:MEQ0000777", "duty_pct": 3, "free_slots": 40}})
	unc := v.roomLine(t, "KEQ0000100", now.Add(-4*time.Minute), room1, 0, event{Kind: "unconfirmed", Source: "queue", Level: "warn",
		Summary: map[string]any{"write": "setpoint", "room": 1, "target": "room:1", "minutes": 5, "outcome": "not_confirmed", "devices": []map[string]any{
			{"rf_address": "0a0102", "serial": "MEQ0000777", "shows": map[string]any{"setpoint": 18}, "error": true}}}})
	lines := logLinesOf(t, v.ts, key, "?level=debug", nil)
	c, u := lineByID(t, lines, cmd), lineByID(t, lines, unc)
	if s, _ := c["summary"].(map[string]any); s["state"] != "dropped" || s["duty_pct"] == nil || len(s) != 3 {
		t.Errorf("the command's summary: %v", c["summary"])
	}
	if p, _ := c["params"].(map[string]any); p["room"] == nil || len(p) != 1 || c["code"] != "command_discarded" {
		t.Errorf("the command's code and params: %v %v", c["code"], c["params"])
	}
	s, _ := u["summary"].(map[string]any)
	devs, _ := s["devices"].([]any)
	if s["write"] != "setpoint" || len(devs) != 1 || s["target"] != nil || s["key"] != nil {
		t.Fatalf("the unconfirmed write's summary: %v", u["summary"])
	}
	if d, _ := devs[0].(map[string]any); d["rf_address"] != "0a0102" || d["shows"] == nil || len(d) != 2 {
		t.Errorf("the unconfirmed write's device: %v", devs[0])
	}
	if b, _ := json.Marshal(lines); strings.Contains(string(b), "MEQ0000777") || strings.Contains(string(b), "192.168") {
		t.Errorf("a serial or an address in the log: %s", b)
	}
}

// The radio budget is on the lines of failed commands alone, on every other the
// state (AP HouseSettings, D28-C).
func TestScopedLogHasTheBudgetOfFailedCommandsAlone(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	ids := map[string]int64{}
	for i, state := range []string{store.StateSent, "retried", store.StateAcknowledged, store.StateDropped, store.StateFailed} {
		ids[state] = v.roomLine(t, "KEQ0000100", clock.Now().Add(time.Duration(i-10)*time.Minute), room1, 0, event{Kind: "command", Source: "queue", Level: "warn",
			Summary: map[string]any{"state": state, "duty_pct": 3, "free_slots": 40}})
	}
	lines := logLinesOf(t, v.ts, key, "?level=debug", nil)
	for state, id := range ids {
		want := map[string]any{"state": state}
		if state == store.StateDropped || state == store.StateFailed {
			want["duty_pct"], want["free_slots"] = float64(3), float64(40)
		}
		if got := lineByID(t, lines, id)["summary"]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", state, got, want)
		}
	}
}

// A guest settles its own failed sign-ins and, holding guests, those of the
// users it made; the house's alerts of its rooms are listed to it without
// settle and are 403 to it, wherever a person settles them (AP Apartments
// v1.5, Block 12, D66-A).
func TestScopedSettlesTheMadeUsersAlertsNotTheHouses(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	now := clock.Now()
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "hostr", Capabilities: []string{"read", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	rex, key := v.guest(t, "rex", "hostr", 0)
	v.stayBetween(t, clock, "casa", rex.Name, -1, 1)
	v.guest(t, "kid", store.RoleGuest, rex.ID)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	house := v.roomLine(t, "KEQ0000100", now.Add(-10*time.Minute), room1, 0,
		event{Kind: "unconfirmed", Source: "queue", Level: "warn", Serial: "KEQ0000100", Summary: map[string]any{"room": 1, "write": writeSetpoint, "target": "room:1"}})
	own := addFailedSignIn(t, v.st, "rex", time.Time{})
	kid := addFailedSignIn(t, v.st, "kid", time.Time{})
	alerts, _ := alertsOf(t, v.ts, key, "")
	for _, a := range alerts {
		settles := a.Settle != nil && *a.Settle
		if want := a.ID != house; settles != want {
			t.Errorf("alert %d (%s): settle %v, want %v", a.ID, a.Kind, settles, want)
		}
	}
	if got := alertIDs(alerts); !slices.Equal(got, []int64{kid, own, house}) {
		t.Fatalf("rex's alerts %v, want %v", got, []int64{kid, own, house})
	}
	if status, code := settleAlert(t, v.ts, key, house); status != 403 || code != "alert_settle_forbidden" {
		t.Errorf("rex settles the house's: %d %s, want 403 alert_settle_forbidden", status, code)
	}
	for what, id := range map[string]int64{"its own": own, "the made user's": kid} {
		if status, code := settleAlert(t, v.ts, key, id); status != 200 {
			t.Errorf("rex settles %s failed sign-in: %d %s", what, status, code)
		}
	}
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{house}) {
		t.Errorf("rex's alerts after its settles: %v, want only the house's %d", got, house)
	}
}

// A device's flag in a room of the guest's stay is listed to it and is 409
// to settle, as to everyone: only the device's clearing settles it, and no
// 403, which is the house's alert of a kind a person settles (D66-A).
func TestScopedDeviceFlagIsListedAndSettledOtherwise(t *testing.T) {
	t.Parallel()
	v, _, _, key := scopedStreamRigWith(t, func(o *Options) { o.PollInterval = 100 * time.Millisecond })
	fc, rt := v.fc, v.s.runtimes()[0]
	fc.KeepErrors(true) // the flag lasts through the automatic reset of its report
	dev := v.roomDevice(t, rt, 1)
	rf, err := cube.ParseRFAddress(dev.RFAddress)
	if err != nil {
		t.Fatal(err)
	}
	on := true
	pumpSync(t, v.s)
	if err := fc.SetState(rf, fakecube.State{Reported: &on, Error: &on}); err != nil {
		t.Fatal(err)
	}
	var flag alertView
	testkit.Eventually(t, "the flag among the guest's alerts", func() bool {
		alerts, _ := alertsOf(t, v.ts, key, "")
		for _, a := range alerts {
			if a.Flag == "error" && a.Device == dev.RFAddress {
				flag = a
				return true
			}
		}
		return false
	})
	if flag.Settle != nil && *flag.Settle {
		t.Errorf("the flag is listed to settle: %+v", flag)
	}
	if status, code := settleAlert(t, v.ts, key, flag.ID); status != 409 || code != "alert_settled_otherwise" {
		t.Errorf("the guest settles the flag: %d %s, want 409 alert_settled_otherwise", status, code)
	}
}

// An integration acting for a scoped user reads no room's row (D65-A): the
// house's alert of its rooms is not among the alerts it is listed, so a settle
// of it is 404 and never 200 (AP Apartments v1.5, Block 12, D66-A).
func TestScopedIntegrationSettlesNoHouseAlert(t *testing.T) {
	t.Parallel()
	v, clock, gina, _ := scopedStreamRig(t)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	house := v.roomLine(t, "KEQ0000100", clock.Now().Add(-10*time.Minute), room1, 0,
		event{Kind: "unconfirmed", Source: "queue", Level: "warn", Serial: "KEQ0000100", Summary: map[string]any{"room": 1, "write": writeSetpoint, "target": "room:1"}})
	i, key := registerHA(t, v.st, []string{"read", "setpoint", "preferences", "notifications", "guests"})
	actsAs(t, v.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"`+gina.Name+`"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	via := as(haAnna, LevelAdmin)
	var list struct {
		Alerts []alertView `json:"alerts"`
	}
	if resp, body := callWith(t, v.ts, "GET", "/api/v1/log/alerts", key, "", via); resp.StatusCode != 200 || json.Unmarshal([]byte(body), &list) != nil {
		t.Fatalf("the integration's alerts: %d %s", resp.StatusCode, body)
	}
	if got := alertIDs(list.Alerts); slices.Contains(got, house) {
		t.Errorf("the integration's alerts %v hold the house alert %d", got, house)
	}
	resp, body := callWith(t, v.ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(house, 10)+"/settle", key, "", via)
	if resp.StatusCode != 404 || !strings.Contains(body, "alert_unknown") {
		t.Errorf("the integration settles the house alert: %d %s, want 404 alert_unknown", resp.StatusCode, body)
	}
	if got := alertIDs(mustAlerts(t, v.ts, "secret")); !slices.Contains(got, house) {
		t.Errorf("the owner's alerts %v lost the house alert %d", got, house)
	}
}

// A house alert of a kind only its counterpart settles, in a room of the
// guest's window, is listed to it and 409 to settle, as to everyone, not the
// 403 of a kind a person settles (D66-A).
func TestScopedCounterpartOnlyHouseAlertIs409(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	backup := v.roomLine(t, "KEQ0000100", clock.Now().Add(-10*time.Minute), room1, 0,
		event{Kind: "backup", Source: "server", Level: "warn", Serial: "KEQ0000100", Summary: map[string]any{"n": 1}})
	if got := alertIDs(mustAlerts(t, v.ts, key)); !slices.Equal(got, []int64{backup}) {
		t.Fatalf("the guest's alerts %v, want %d listed", got, backup)
	}
	if status, code := settleAlert(t, v.ts, key, backup); status != 409 || code != "alert_settled_otherwise" {
		t.Errorf("the guest settles it: %d %s, want 409 alert_settled_otherwise", status, code)
	}
	if status, code := settleAlert(t, v.ts, "secret", backup); status != 409 {
		t.Errorf("the owner settles it: %d %s, want 409 as well", status, code)
	}
}

// A line whose user a restore removed while it waited to be written says
// user_lost to a named reader, in the log and in its alert, and nothing of
// it to a guest, whether the line is a row of its rooms or one of its own
// account (AP Apartments v1.5, D68-B).
func TestScopedLogSaysNothingOfARemovedUser(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	at := clock.Now().Add(-30 * time.Minute)
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	// a user id the store does not hold, as a restore leaves a waiting line's
	const gone = 9999
	row := v.roomLine(t, "KEQ0000100", at, room1, 0, event{Kind: "unconfirmed", Source: "queue", Level: "warn", userID: gone,
		Summary: map[string]any{"room": 1, "write": writeSetpoint}})
	insertLine(t, v.st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", userID: gone,
		Summary: map[string]any{"user": "gina", "remote": "192.0.2.10"}, audit: true})
	own := storekit.Events(t, v.st, store.EventQuery{Kind: "login_failed", Audit: true, Limit: 1})[0].ID
	for _, id := range []int64{row, own} {
		line := lineByID(t, logLinesOf(t, v.ts, "secret", "?level=debug&limit=1000", nil), id)
		if line["user_lost"] != true || line["by"] != nil || line["effective_user"] != nil || line["real_user"] != nil {
			t.Errorf("the owner reads %v, want user_lost and no user", line)
		}
		guest := lineByID(t, logLinesOf(t, v.ts, key, "?level=debug", nil), id)
		if _, has := guest["user_lost"]; has {
			t.Errorf("the guest is told of a removed user: %v", guest)
		}
		for reader, want := range map[string]any{"secret": true, key: nil} {
			alerts, _ := alertsOf(t, v.ts, reader, "?lines=true")
			i := slices.Index(alertIDs(alerts), id)
			if i < 0 {
				t.Errorf("no alert of line %d among %v", id, alertIDs(alerts))
			} else if got := alerts[i].Line["user_lost"]; got != want {
				t.Errorf("the alert's line %d says user_lost %v, want %v", id, got, want)
			}
		}
	}
}
