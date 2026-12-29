// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The setpoint history for a scoped reader (AP Apartments v1.6, Block 19 item
// 2; D7-A, D64-A), on the log and on the apartment's stream alike. The rig is
// the scoped stream rig's: the apartment "casa" (rooms 1 and 3 of the first
// Cube, room 2 of the second), "other" (room 2 of the first), and gina, a
// guest in casa from an hour ago to an hour ahead.

// setpointPeople are the users of the tests: one gina made, another guest of
// her apartment and the house's manager.
type setpointPeople struct {
	viewRig
	clock                 *testkit.Clock
	gina, kid, hana, boss store.User
	ginaKey               string
}

func startSetpointPeople(t *testing.T) setpointPeople {
	t.Helper()
	v, clock, gina, key := scopedStreamRig(t)
	p := setpointPeople{viewRig: v, clock: clock, gina: gina, ginaKey: key}
	p.kid, _ = v.guest(t, "kidname", lodgerN, gina.ID)
	p.hana, _ = v.guest(t, "hananame", lodgerN, 0)
	p.boss, _ = v.guest(t, "bossname", store.RoleManager, 0)
	v.stayBetween(t, clock, "casa", p.hana.Name, -1, 1)
	return p
}

// setpointCase is one change and what gina is told of it.
type setpointCase struct {
	what      string
	setBy     string
	eff, real int64
	want, by  string // gina's set_by and by.name
	command   bool   // whether gina is told the command
}

// cases are every source, by the reader, a user it made, another guest, the
// house's manager, a proxy, an integration's call, no user, and each source
// nobody sent.
func (p setpointPeople) cases() []setpointCase {
	return []setpointCase{
		{"the reader", setByUser, p.gina.ID, 0, "user", "gina", true},
		{"a user it made", setByUser, p.kid.ID, 0, "user", "kidname", true},
		{"another guest of the apartment", setByUser, p.hana.ID, 0, "other", "", false},
		{"the house's manager", setByUser, p.boss.ID, 0, "other", "", false},
		{"a proxy", setByProxy, 0, 0, "other", "", false},
		{"an integration's call for the reader", setByUser, p.gina.ID, p.boss.ID, "user", "gina", true},
		{"an integration's call for another", setByUser, p.hana.ID, p.boss.ID, "other", "", false},
		{"no user", setByUser, 0, 0, "other", "", false},
		{"the server", setByServer, 0, 0, "server", "", true},
		{"a device", setByDevice, 0, 0, "device", "", true},
		{"the programme", setByProgram, 0, 0, "program", "", true},
		{"a window", setByWindow, 0, 0, "window", "", true},
		{"an end", setByEnd, 0, 0, "end", "", true},
		{"unseen", setByUnseen, 0, 0, "unseen", "", true},
	}
}

// commandIDs are commands of the store, one per case, for the rows to name.
func (p setpointPeople) commandIDs(t *testing.T, n int) []int64 {
	t.Helper()
	var ids []int64
	for range n {
		c, err := p.st.AddCommand(t.Context(), store.Command{CubeID: p.cubeIDOf(t, "KEQ0000100"), Action: "room.setpoint", Target: "room:1", Request: json.RawMessage(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
	}
	return ids
}

// event is a case as a state event of room 1, at at, of the command, with
// everything a line may carry about who did it.
func (p setpointPeople) event(command int64, c setpointCase, at time.Time) event {
	ev := event{Kind: "state", Source: "device", Device: "0a0101", Serial: "MEQ0000001", CubeSerial: "KEQ0000100",
		SetBy: c.setBy, Command: command, Time: at, room: 1,
		Summary: map[string]any{"remote": "10.9.8.7", "via": "preset"}, Params: map[string]any{"command": "secretparam"}}
	ev.userID, ev.realUserID = c.eff, c.real
	name := func(id int64) *eventUser {
		switch id {
		case p.gina.ID:
			return &eventUser{Name: "gina"}
		case p.kid.ID:
			return &eventUser{Name: "kidname"}
		case p.hana.ID:
			return &eventUser{Name: "hananame", DisplayName: "Hana Display"}
		case p.boss.ID:
			return &eventUser{Name: "bossname", DisplayName: "Boss Display", Display: "Integration Display", Integration: "integration-uuid"}
		}
		return nil
	}
	ev.By, ev.EffectiveUser = name(c.eff), name(c.eff)
	ev.RealUser = name(c.real)
	if ev.RealUser == nil {
		ev.RealUser = name(c.eff)
	}
	return ev
}

// check compares what gina is told of a case, and searches the whole body of
// the line for what she may not learn.
func (p setpointPeople) check(t *testing.T, where string, c setpointCase, body string) {
	t.Helper()
	var l map[string]any
	if err := json.Unmarshal([]byte(body), &l); err != nil {
		t.Fatalf("%s: %s: %v: %s", where, c.what, err, body)
	}
	if got, _ := l["set_by"].(string); got != c.want {
		t.Errorf("%s: %s: set_by %q, want %q: %s", where, c.what, got, c.want, body)
	}
	by, _ := l["by"].(map[string]any)
	if got, _ := by["name"].(string); got != c.by {
		t.Errorf("%s: %s: by %q, want %q: %s", where, c.what, got, c.by, body)
	}
	for _, hidden := range []string{"hananame", "Hana Display", "bossname", "Boss Display", "Integration Display", "integration-uuid",
		"10.9.8.7", "preset", "MEQ0000001", "KEQ0000100", "cube_serial", `"serial"`, "remote"} {
		if strings.Contains(body, hidden) {
			t.Errorf("%s: %s: %q shown: %s", where, c.what, hidden, body)
		}
	}
	if c.want != "other" {
		return
	}
	for _, key := range []string{"by", "effective_user", "real_user", "command", "summary", "params", "code"} {
		if v, has := l[key]; has {
			t.Errorf("%s: %s: an other line has %q %v: %s", where, c.what, key, v, body)
		}
	}
}

// The log and the stream tell a scoped reader the same of who changed a
// setpoint, and the house's readers get what they got before.
func TestScopedSetByOnTheLogAndTheStream(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	cases := p.cases()
	now := p.clock.Now()
	room1 := p.roomRowID(t, "KEQ0000100", 1)
	commands := p.commandIDs(t, len(cases))
	var ids []int64
	for i, c := range cases {
		ids = append(ids, p.roomLine(t, "KEQ0000100", now.Add(-time.Duration(len(cases)-i)*time.Minute), room1, 0, p.event(commands[i], c, time.Time{})))
	}
	lines := logLinesOf(t, p.ts, p.ginaKey, "?level=debug&limit=1000&setpoints=all", nil)
	if got := lineIDs(lines); !slices.Equal(got, ids) {
		t.Fatalf("gina's setpoint changes: %v, want %v", got, ids)
	}
	for i, c := range cases {
		b, _ := json.Marshal(lines[i])
		p.check(t, "the log", c, string(b))
		if got, _ := lines[i]["command"].(float64); (int64(got) == commands[i]) != c.command || !c.command && got != 0 {
			t.Errorf("%s: command %v of %d, told: %v", c.what, got, commands[i], c.command)
		}
	}

	owner := logLinesOf(t, p.ts, "secret", "?level=debug&limit=1000&setpoints=all", nil)
	proxy := lineByID(t, owner, ids[4])
	other := lineByID(t, owner, ids[2])
	if proxy["set_by"] != setByProxy || proxy["command"] != float64(commands[4]) || other["set_by"] != setByUser ||
		other["by"].(map[string]any)["name"] != "hananame" || proxy["summary"].(map[string]any)["remote"] != "10.9.8.7" {
		t.Errorf("the owner's lines: %v %v", proxy, other)
	}

	w := p.openApt(t, p.ginaKey, "", "")
	_, _, c := aptBurst(t, w, 0, mustPart(t, p.viewRig, "KEQ0000100"), mustPart(t, p.viewRig, "KEQ0000300"))
	house := p.openApt(t, "secret", "", "")
	_, _, hc := aptBurst(t, house, 0, mustPart(t, p.viewRig, "KEQ0000100"), mustPart(t, p.viewRig, "KEQ0000300"))
	for i, cs := range cases {
		at := now.Add(time.Duration(i) * time.Second)
		p.rt.send(p.event(commands[i], cs, at))
		stamp := at.Format(time.RFC3339Nano)
		is := func(e testkit.Event) bool { return e.Kind == "state" && dataOf(t, e)["time"] == stamp }
		e, next := w.Await(t, c, cs.what, is)
		c = next
		p.check(t, "the stream", cs, e.Data)
		if got, _ := dataOf(t, e)["command"].(float64); (int64(got) == commands[i]) != cs.command || !cs.command && got != 0 {
			t.Errorf("the stream: %s: command %v of %d, told: %v", cs.what, got, commands[i], cs.command)
		}
		he, hnext := house.Await(t, hc, cs.what, is)
		hc = hnext
		if d := dataOf(t, he); d["set_by"] != cs.setBy || d["command"] != float64(commands[i]) {
			t.Errorf("the owner's stream: %s: %s", cs.what, he.Data)
		}
	}
}

// room= and setpoints= hold inside the windows alone: another apartment's room,
// one of an earlier stay elsewhere, an unknown uid and a deleted room answer
// alike; the own account's lines are in neither filter; limit counts the rows
// after the filter, with before= and after= paging and the edges of a stay.
func TestScopedLogSetpointFilters(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	now := p.clock.Now()
	room1, room2 := p.roomRowID(t, "KEQ0000100", 1), p.roomRowID(t, "KEQ0000100", 2)
	line := func(at time.Duration, room int64, setBy string, user int64) int64 {
		ev := event{Kind: "state", Source: "device", Device: "0a0101", SetBy: setBy}
		ev.userID = user
		return p.roomLine(t, "KEQ0000100", now.Add(at), room, 0, ev)
	}
	// an earlier stay of gina's, in "other": its room is not in her scope now
	p.stayBetween(t, p.clock, "other", p.gina.Name, -30, -20)
	earlier := line(-25*time.Hour, room2, setByDevice, 0)
	old := line(-50*time.Minute, room1, setByDevice, 0)
	prog := line(-40*time.Minute, room1, setByProgram, 0)
	line(-39*time.Minute, room2, setByDevice, 0)
	proxy := line(-30*time.Minute, room1, setByProxy, 0)
	plain := p.roomLine(t, "KEQ0000100", now.Add(-20*time.Minute), room1, 0, event{Kind: "change", Source: "config"})
	mine := line(-10*time.Minute, room1, setByUser, p.gina.ID)
	line(-5*time.Minute, room2, setByProxy, 0)
	failed := addFailedSignIn(t, p.st, p.gina.Name, now)

	all := []int64{old, prog, proxy, mine}
	for q, want := range map[string][]int64{
		"?level=debug":                  {old, prog, proxy, plain, mine, failed},
		"?setpoints=all":                all,
		"?setpoints=no_program":         {old, proxy, mine},
		"?setpoints=all&limit=2":        {proxy, mine},
		"?setpoints=no_program&limit=2": {proxy, mine},
		fmt.Sprintf("?setpoints=all&limit=2&before=%d", proxy): {old, prog},
		fmt.Sprintf("?setpoints=all&limit=2&after=%d", old):    {prog, proxy},
		"?setpoints=no_program&limit=2&after=0":                {old, proxy},
	} {
		if got := logIDsOf(t, p.ts, p.ginaKey, q, nil); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", q, got, want)
		}
	}
	uid := func(cube string, room uint8) string { return p.room[cube][room] }
	read := func(q string) (int, string) { return callAPI(t, p.ts, "GET", "/api/v1/log"+q, p.ginaKey, "") }
	for _, set := range []string{"", "&setpoints=all"} {
		want := []int64{old, prog, proxy, mine}
		if set == "" {
			want = []int64{old, prog, proxy, plain, mine}
		}
		if got := logIDsOf(t, p.ts, p.ginaKey, "?room="+uid("KEQ0000100", 1)+set, nil); !slices.Equal(got, want) {
			t.Errorf("her room%s: %v, want %v", set, got, want)
		}
		for _, q := range []string{"", "&limit=1", "&after=0", "&after=999999999", "&before=999999999"} {
			_, unknown := read("?room=00000000-0000-4000-8000-000000000000" + set + q)
			// "other"'s room, which she had in an earlier stay and whose rows are there
			code, body := read("?room=" + uid("KEQ0000100", 2) + set + q)
			if code != 200 || body != unknown || strings.TrimSpace(body) != "[]" {
				t.Errorf("another room%s%s: %d %q, want %q", set, q, code, body, unknown)
			}
			if code, body := read("?room=nonsense" + set + q); code != 200 || body != unknown {
				t.Errorf("a bad uid%s%s: %d %q", set, q, code, body)
			}
		}
	}
	// the row of her earlier stay is not read: that stay's room is not of her
	// scope, nor is a room of it that is deleted now
	if got := logIDsOf(t, p.ts, p.ginaKey, "?setpoints=all&limit=1000", nil); slices.Contains(got, earlier) {
		t.Errorf("the earlier stay's row is read: %v", got)
	}
	// a deleted room of her apartment answers as her log reads it: its row
	// with its uid, or neither, as for any other room
	room3 := p.roomRowID(t, "KEQ0000100", 3)
	gone := line(-2*time.Minute, room3, setByDevice, 0)
	uid3 := uid("KEQ0000100", 3)
	if got := logIDsOf(t, p.ts, p.ginaKey, "?setpoints=all&room="+uid3, nil); !slices.Equal(got, []int64{gone}) {
		t.Errorf("her room 3: %v, want %v", got, gone)
	}
	if _, err := storekit.Raw(t, p.st).ExecContext(t.Context(), `UPDATE rooms SET deleted_at = ? WHERE id = ?`, "2026-07-10T09:59:00.000Z", room3); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"?setpoints=all&room=" + uid3, "?room=" + uid3} {
		if got := logIDsOf(t, p.ts, p.ginaKey, q, nil); len(got) != 0 {
			t.Errorf("a deleted room, %s: %v, want no row", q, got)
		}
	}
	for _, q := range []string{"?setpoints=bogus", "?setpoints=ALL"} {
		if code, body := read(q); code != 400 {
			t.Errorf("%s: %d %s", q, code, body)
		}
	}
}

// A failure's params reach a scoped reader on the stream as in the log: the
// room and the numbers, nothing that names a house or a user.
func TestScopedStreamKeepsTheParamsTheLogKeeps(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	now := p.clock.Now()
	ev := event{Kind: "command", Source: "cube", Time: now, room: 1, Code: "cube_unreachable",
		Params: map[string]any{"address": "10.9.8.7", "host": "cube.example.invalid", "serial": "KEQ0000100",
			"reason": "secretreason", "detail": "secretdetail", "room": 1, "min": 4.5}}
	id := p.roomLine(t, "KEQ0000100", now.Add(-time.Minute), p.roomRowID(t, "KEQ0000100", 1), 0, ev)
	w := p.openApt(t, p.ginaKey, "", "")
	_, _, c := aptBurst(t, w, 0, mustPart(t, p.viewRig, "KEQ0000100"), mustPart(t, p.viewRig, "KEQ0000300"))
	p.rt.send(ev)
	sent, _ := w.Await(t, c, "the command", func(e testkit.Event) bool { return e.Kind == "command" })
	logged := lineByID(t, logLinesOf(t, p.ts, p.ginaKey, "?level=debug&limit=1000", nil), id)
	want := map[string]any{"room": 1.0, "min": 4.5}
	for where, got := range map[string]any{"the stream": dataOf(t, sent)["params"], "the log": logged["params"]} {
		if m, _ := got.(map[string]any); !maps.Equal(m, want) {
			t.Errorf("%s: params %v, want %v", where, got, want)
		}
	}
}

// A room the reader may not read asks the log nothing: with the indexes of a
// room's rows gone, the own room's page fails and another's, or an unknown
// uid's, is still empty.
func TestScopedLogForeignRoomReadsNoLog(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	for _, index := range []string{"log_set_room", "log_room_time"} {
		if _, err := storekit.Raw(t, p.st).ExecContext(t.Context(), "DROP INDEX "+index); err != nil {
			t.Fatal(err)
		}
	}
	for _, set := range []string{"", "&setpoints=all"} {
		if code, body := callAPI(t, p.ts, "GET", "/api/v1/log?room="+p.room["KEQ0000100"][1]+set, p.ginaKey, ""); code != 500 {
			t.Errorf("her room%s: %d %s, want the query to fail", set, code, body)
		}
		for _, uid := range []string{p.room["KEQ0000100"][2], "00000000-0000-4000-8000-000000000000"} {
			if code, body := callAPI(t, p.ts, "GET", "/api/v1/log?room="+uid+set, p.ginaKey, ""); code != 200 || strings.TrimSpace(body) != "[]" {
				t.Errorf("room %s%s: %d %s", uid, set, code, body)
			}
		}
	}
}

// The edges of a stay: a row at its start is read, one at its end is not.
func TestScopedLogSetpointsAtTheEdgesOfAStay(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	now := p.clock.Now()
	room1 := p.roomRowID(t, "KEQ0000100", 1)
	line := func(at time.Time) int64 {
		return p.roomLine(t, "KEQ0000100", at, room1, 0, event{Kind: "state", Source: "device", Device: "0a0101", SetBy: setByDevice})
	}
	// gina's stay runs from an hour before the rig's clock to an hour after
	line(now.Add(-time.Hour - time.Second))
	first := line(now.Add(-time.Hour))
	last := line(now.Add(time.Hour - time.Second))
	line(now.Add(time.Hour))
	if got := logIDsOf(t, p.ts, p.ginaKey, "?setpoints=all", nil); !slices.Equal(got, []int64{first, last}) {
		t.Errorf("the edges: %v, want %v", got, []int64{first, last})
	}
}

// command= finds no setpoint change that reads "other": it would tell a
// hidden user's from a proxy's.
func TestScopedLogCommandFindsNoOtherSetpoint(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	now := p.clock.Now()
	room1 := p.roomRowID(t, "KEQ0000100", 1)
	line := func(setBy string, user, command int64) int64 {
		ev := event{Kind: "state", Source: "device", Device: "0a0101", SetBy: setBy, Command: command}
		ev.userID = user
		return p.roomLine(t, "KEQ0000100", now.Add(-time.Minute), room1, 0, ev)
	}
	cmds := p.commandIDs(t, 6)
	own := line(setByUser, p.gina.ID, cmds[0])
	made := line(setByUser, p.kid.ID, cmds[1])
	server := line(setByServer, 0, cmds[2])
	line(setByUser, p.hana.ID, cmds[3])
	line(setByProxy, 0, cmds[4])
	line(setByUser, 0, cmds[5])
	for cmd, want := range map[int64][]int64{cmds[0]: {own}, cmds[1]: {made}, cmds[2]: {server}, cmds[3]: nil, cmds[4]: nil, cmds[5]: nil} {
		for _, set := range []string{"", "&setpoints=all"} {
			if got := logIDsOf(t, p.ts, p.ginaKey, "?command="+strconv.FormatInt(cmd, 10)+set, nil); !slices.Equal(got, want) {
				t.Errorf("command=%d%s: %v, want %v", cmd, set, got, want)
			}
		}
	}
}

// The stream's names are read again with its scope: a user removed or no
// longer the reader's own reads "other" from the next check on, one made
// meanwhile is named from it.
func TestScopedStreamReadsItsNamesAgain(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	given, _ := p.guest(t, "givenname", lodgerN, p.gina.ID)
	w := p.openApt(t, p.ginaKey, "", "")
	_, _, c := aptBurst(t, w, 0, mustPart(t, p.viewRig, "KEQ0000100"), mustPart(t, p.viewRig, "KEQ0000300"))
	late, _ := p.guest(t, "latename", lodgerN, p.gina.ID)
	n := 0
	told := func(user store.User, name string) string {
		t.Helper()
		n++
		at := p.clock.Now().Add(time.Duration(n) * time.Second)
		ev := event{Kind: "state", Source: "device", Device: "0a0101", SetBy: setByUser, Time: at, room: 1}
		ev.userID, ev.By = user.ID, &eventUser{Name: name}
		p.rt.send(ev)
		stamp := at.Format(time.RFC3339Nano)
		e, next := w.Await(t, c, name, func(e testkit.Event) bool { return e.Kind == "state" && dataOf(t, e)["time"] == stamp })
		c = next
		set, _ := dataOf(t, e)["set_by"].(string)
		if (set == "other") == strings.Contains(e.Data, name) {
			t.Errorf("%s: %s", name, e.Data)
		}
		return set
	}
	if got := []string{told(p.kid, "kidname"), told(given, "givenname"), told(late, "latename")}; !slices.Equal(got, []string{"user", "user", "other"}) {
		t.Errorf("at the start: %v", got)
	}
	if err := p.st.DeleteUser(t.Context(), p.kid.Name, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := storekit.Raw(t, p.st).ExecContext(t.Context(), `UPDATE users SET invited_by = ? WHERE id = ?`, p.hana.ID, given.ID); err != nil {
		t.Fatal(err)
	}
	p.keepAlive("the users changed", []eventStream{w}, nil)
	if got := []string{told(p.kid, "kidname"), told(given, "givenname"), told(late, "latename")}; !slices.Equal(got, []string{"other", "other", "user"}) {
		t.Errorf("after the check: %v", got)
	}
}

// A device filter holds as the room's: only the rows of the reader's rooms
// within its stays, and a device it may not read answers as one no Cube has
// (the list of a device's menu in an apartment's view).
func TestScopedLogSetpointsOfADevice(t *testing.T) {
	t.Parallel()
	p := startSetpointPeople(t)
	now := p.clock.Now()
	room1, room2 := p.roomRowID(t, "KEQ0000100", 1), p.roomRowID(t, "KEQ0000100", 2)
	line := func(at time.Duration, room int64, device string) int64 {
		return p.roomLine(t, "KEQ0000100", now.Add(at), room, 0, event{Kind: "state", Source: "device", Device: device, SetBy: setByDevice})
	}
	line(-2*time.Hour, room1, "0a0101") // before her stay
	mine := line(-30*time.Minute, room1, "0a0101")
	line(-20*time.Minute, room2, "0a0101") // the device in another's room
	line(-10*time.Minute, room2, "0a0109") // another's device
	read := func(q string) (int, string) {
		return callAPI(t, p.ts, "GET", "/api/v1/log?setpoints=all"+q, p.ginaKey, "")
	}
	for _, room := range []string{"", "&room=" + p.room["KEQ0000100"][1]} {
		if got := logIDsOf(t, p.ts, p.ginaKey, "?setpoints=all&device=0a0101"+room, nil); !slices.Equal(got, []int64{mine}) {
			t.Errorf("her device%s: %v, want %v", room, got, mine)
		}
		for _, q := range []string{"", "&after=0", "&before=999999999"} {
			_, unknown := read("&device=0a0f0f" + room + q)
			if code, body := read("&device=0a0109" + room + q); code != 200 || body != unknown || strings.TrimSpace(body) != "[]" {
				t.Errorf("another's device%s%s: %d %q, want %q", room, q, code, body, unknown)
			}
		}
	}
}
