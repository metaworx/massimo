// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The commands to heating units (units_commands.go): their routes, the
// source's confirmation, the delivery on the units' stream, the timeout and
// who reads a command.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// cmdDesc is a unit with a field of each kind of write and two actions.
const cmdDesc = `{"kind":"heat_source","lang":"en","fields":[
  {"key":"mode","role":"mode","type":"enum","writable":true,"options":[{"value":"Standby"},{"value":"Heizbetrieb"}]},
  {"key":"target","type":"number","writable":true,"min":10,"max":30,"step":0.5},
  {"key":"note","type":"text","writable":true},
  {"key":"eco","type":"bool","writable":true},
  {"key":"fault","role":"fault","type":"bool"}],
 "actions":[{"key":"dhw_once","params":[{"key":"minutes","type":"number","min":0,"max":400,"step":5}]},{"key":"quit"}]}`

// cmdRig is a unitRig whose unit is cmdDesc, with the owner's key and a
// clock the test moves on.
type cmdRig struct {
	r     *rig
	i     store.Integration
	key   string // the source's
	owner string
	unit  string
	clock *testkit.Clock
}

func startCmdRig(t *testing.T, opts ...func(*Options)) cmdRig {
	t.Helper()
	clock := testkit.NewClock(time.Now())
	o := storeOptions(t, t.TempDir(), "secret")
	o.clock = kitClock{clock}
	for _, f := range opts {
		f(&o)
	}
	r := startServer(t, withOptions(o), quiet())
	r.keepAliveByTest()
	i, key := registerHA(t, r.st, integrationCeiling)
	u := writtenUnit(t, r, "PUT", unitPath, key, cmdDesc)
	return cmdRig{r: r, i: i, key: key, owner: userToken(t, r.st, "boss", store.RoleOwner), unit: u.ID, clock: clock}
}

// post is a POST below the unit's path.
func (c cmdRig) post(t *testing.T, tail, key, body string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	return callWith(t, c.r.ts, "POST", "/api/v1/units/"+c.unit+tail, key, body, headers)
}

// sourceJustLeft has a stream of the source heard, open and ended at the
// clock's time, so that commands are taken for the grace from now (HeatSource.D40-A).
func (c cmdRig) sourceJustLeft() {
	c.r.s.hearSource(context.Background(), c.i.ID)
	d := &c.r.s.unitCmds
	d.leave(d.join(c.i.ID), c.clock.Now())
}

// accepted is the command of a 202.
func accepted(t *testing.T, resp *http.Response, text string) string {
	t.Helper()
	var a unitAccepted
	if resp.StatusCode != http.StatusAccepted || json.Unmarshal([]byte(text), &a) != nil || a.ID == "" || a.State != store.StateSent {
		t.Fatalf("not accepted: %d %s", resp.StatusCode, text)
	}
	return a.ID
}

func (c cmdRig) setUnit(t *testing.T, field, value string) string {
	t.Helper()
	resp, text := c.post(t, "/set", c.owner, `{"field":"`+field+`","value":`+value+`}`, nil)
	return accepted(t, resp, text)
}

// confirm is the source's confirmation, and the state it is answered.
func (c cmdRig) confirm(t *testing.T, cmd, body string) string {
	t.Helper()
	resp, text := c.post(t, "/commands/"+cmd, c.key, body, nil)
	var a unitAccepted
	if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &a) != nil || a.ID != cmd {
		t.Fatalf("confirm %s: %d %s", body, resp.StatusCode, text)
	}
	return a.State
}

// row is the command's row.
func (c cmdRig) row(t *testing.T, cmd string) (store.Command, map[string]any) {
	t.Helper()
	row, ok, err := c.r.st.CommandByUUID(t.Context(), cmd)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	var res map[string]any
	if err := json.Unmarshal(row.Result, &res); err != nil {
		t.Fatal(err)
	}
	return row, res
}

// ended fails unless the command is in state with the result's code.
func (c cmdRig) ended(t *testing.T, cmd, state, code string) {
	t.Helper()
	row, res := c.row(t, cmd)
	got, _ := res["code"].(string)
	if row.State != state || got != code {
		t.Errorf("command %s: %s %q %v, want %s %q", cmd, row.State, got, res, state, code)
	}
}

// lines are the unit lines of the kind the owner reads.
func (c cmdRig) lines(t *testing.T, kind string) []event {
	t.Helper()
	return unitLines(t, c.r, unitReader{who: "the owner", key: c.owner}, "&kind="+kind)
}

func (c cmdRig) alerts(t *testing.T) int {
	t.Helper()
	a, _ := alertsAs(t, c.r, unitReader{who: "the owner", key: c.owner})
	return len(a)
}

// commandEvent waits for the next unit_command on w after from.
func commandEvent(t *testing.T, w eventStream, from testkit.Cursor) (map[string]any, testkit.Cursor) {
	t.Helper()
	ev, next := w.Await(t, from, "a unit_command", func(e testkit.Event) bool { return e.Kind == unitCommandEventKind })
	var d map[string]any
	if err := json.Unmarshal([]byte(ev.Data), &d); err != nil {
		t.Fatal(err)
	}
	return d, next
}

func isCommandEvent(e testkit.Event) bool { return e.Kind == unitCommandEventKind }

// A set reaches the source alone, and its confirmation ends it once: one
// line, and a second confirmation changes nothing.
func TestUnitCommandAcknowledged(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	source := openUnits(t, c.r, "", c.key, nil)
	owner := openUnits(t, c.r, "", c.owner, nil)
	forUser := openUnits(t, c.r, "", c.key, as(haAnna, LevelControl))
	_, otherKey := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	other := openUnits(t, c.r, "", otherKey, nil)

	cmd := c.setUnit(t, "eco", "false")
	got, _ := commandEvent(t, source, 0)
	want := map[string]any{"command": cmd, "unit": c.unit, "source_key": "boiler", "item": "field:eco", "value": false, "expires_in": 60.0}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("the event's %s: %v, want %v", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the event: %v", got)
	}
	// a change every stream but the source's is told comes after
	writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{"values":{"fault":true}}`)
	owner.Await(t, 0, "the state after the command", func(e testkit.Event) bool { return e.Kind == "unit_state" })
	for who, w := range map[string]eventStream{"the owner": owner, "a call for a user": forUser, "another integration": other} {
		w.HasNot(t, 0, "a unit_command for "+who, isCommandEvent)
	}

	if state := c.confirm(t, cmd, `{"ok":true}`); state != store.StateAcknowledged {
		t.Fatalf("state %s", state)
	}
	if state := c.confirm(t, cmd, `{"ok":false,"error":"late"}`); state != store.StateAcknowledged {
		t.Errorf("the second: %s", state)
	}
	c.confirm(t, cmd, `{"ok":true}`)
	c.ended(t, cmd, store.StateAcknowledged, "")
	if row, _ := c.row(t, cmd); row.Status != http.StatusAccepted || row.UnitID == 0 || row.Target != "unit:"+c.unit {
		t.Errorf("the row: %+v", row)
	}
	lines := c.lines(t, "unit_acknowledged")
	if len(lines) != 1 || lines[0].Summary["item"] != "field:eco" || lines[0].Summary["value"] != false || lines[0].Summary["result"] != unitResultOK {
		t.Fatalf("the line: %+v", lines)
	}
	if n := len(c.lines(t, "unit_late")) + len(c.lines(t, "unit_refused")); n != 0 || c.alerts(t) != 0 {
		t.Errorf("%d more lines", n)
	}
	// the timer went with the command
	c.clock.Add(unitCommandTimeout)
	if c.alerts(t) != 0 {
		t.Error("an alert for an acknowledged command")
	}
}

// A refusal keeps the source's error, cleaned, is an info line and no
// alert, and no later success is a late one.
func TestUnitCommandRefused(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	resp, text := c.post(t, "/actions/dhw_once", c.owner, `{"params":{"minutes":30}}`, nil)
	cmd := accepted(t, resp, text)
	if state := c.confirm(t, cmd, `{"ok":false,"error":" no\nfuel\u202e `+strings.Repeat("x", 300)+`"}`); state != store.StateFailed {
		t.Fatalf("state %s", state)
	}
	c.ended(t, cmd, store.StateFailed, "unit_refused")
	_, res := c.row(t, cmd)
	said, _ := res["error"].(string)
	if !strings.HasPrefix(said, "no fuel ") || len([]rune(said)) > maxUnitError {
		t.Errorf("the row's error: %q", said)
	}
	lines := c.lines(t, "unit_refused")
	if len(lines) != 1 || lines[0].Level != "info" || lines[0].Summary["error"] != said {
		t.Fatalf("the line: %+v", lines)
	}
	if c.confirm(t, cmd, `{"ok":true}`) != store.StateFailed || len(c.lines(t, "unit_late")) != 0 || c.alerts(t) != 0 {
		t.Error("a success after a refusal did something")
	}
}

// A command written and not confirmed ends as a timeout, with the alert; a
// late success leaves the row, writes one line and settles the alert.
func TestUnitCommandTimeout(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	source := openUnits(t, c.r, "", c.key, nil)
	cmd := c.setUnit(t, "mode", `"Heizbetrieb"`)
	commandEvent(t, source, 0)
	c.clock.Add(unitCommandTimeout - time.Second)
	if row, _ := c.row(t, cmd); row.State != store.StateSent {
		t.Fatalf("before the time: %s", row.State)
	}
	c.clock.Add(time.Second)
	c.ended(t, cmd, store.StateFailed, "unit_timeout")
	lines := c.lines(t, "unit_unanswered")
	if len(lines) != 1 || lines[0].Summary["result"] != unitResultTimeout || lines[0].Level != "warn" || c.alerts(t) != 1 {
		t.Fatalf("the alert: %+v", lines)
	}
	if c.confirm(t, cmd, `{"ok":false,"error":"too late"}`) != store.StateFailed || len(c.lines(t, "unit_late")) != 0 || c.alerts(t) != 1 {
		t.Error("a late refusal did something")
	}
	for range 3 {
		if c.confirm(t, cmd, `{"ok":true}`) != store.StateFailed {
			t.Error("a late success changed the state")
		}
	}
	c.ended(t, cmd, store.StateFailed, "unit_timeout")
	if n := len(c.lines(t, "unit_late")); n != 1 || c.alerts(t) != 0 {
		t.Errorf("%d late lines, %d alerts", n, c.alerts(t))
	}
}

// A command no stream took is lost at its time; one never written is
// written to the stream that connects, with the time it has left; one
// written is never written again.
func TestUnitCommandDelivery(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	lost := c.setUnit(t, "note", `"x"`)
	c.clock.Add(unitCommandTimeout)
	c.ended(t, lost, store.StateDropped, "unit_lost")
	if l := c.lines(t, "unit_unanswered"); len(l) != 1 || l[0].Summary["result"] != unitResultLost {
		t.Fatalf("the lost line: %+v", l)
	}

	c.sourceJustLeft()
	first := c.setUnit(t, "mode", `"Standby"`)
	second := c.setUnit(t, "mode", `"Heizbetrieb"`)
	c.clock.Add(20 * time.Second)
	one := openUnits(t, c.r, "", c.key, nil)
	got, at := commandEvent(t, one, 0)
	if got["command"] != first || got["expires_in"] != 40.0 {
		t.Errorf("the first: %v", got)
	}
	if got, at = commandEvent(t, one, at); got["command"] != second {
		t.Errorf("the second: %v", got)
	}
	two := openUnits(t, c.r, "", c.key, nil)
	third := c.setUnit(t, "target", "21.5")
	got, _ = commandEvent(t, two, 0)
	if got["command"] != third || got["value"] != 21.5 {
		t.Errorf("the newest stream's first: %v", got)
	}
	one.HasNot(t, at, "a command beside the newest stream", isCommandEvent)
}

// The newest stream of a source alone takes its commands, one at a time in
// their order; the next newest takes over, and what was taken is not taken
// again, nor is one whose time is up.
func TestUnitDispatchClaim(t *testing.T) {
	t.Parallel()
	var d unitDispatch
	now := time.Now()
	clock := kitClock{testkit.NewClock(now)}
	old, newest := d.join(1), d.join(1)
	for _, id := range []int64{2, 1, 3} {
		d.add(&unitPending{id: id, integration: 1, deadline: now.Add(unitCommandTimeout)}, clock, func(int64) {})
	}
	d.add(&unitPending{id: 4, integration: 2, deadline: now.Add(unitCommandTimeout)}, clock, func(int64) {})
	if got := d.claim(old, now); got != nil {
		t.Fatalf("the older stream takes %v", got)
	}
	taken := func(st *unitSourceStream, at time.Time) (id int64) {
		if p := d.claim(st, at); p != nil {
			return p.id
		}
		return 0
	}
	if one, two := taken(newest, now), taken(newest, now); one != 1 || two != 2 {
		t.Fatalf("the newest takes %d and %d", one, two)
	}
	d.leave(newest, time.Now())
	if id := taken(old, now.Add(unitCommandTimeout)); id != 0 {
		t.Errorf("taken after its time: %d", id)
	}
	if one, two := taken(old, now), taken(old, now); one != 3 || two != 0 {
		t.Errorf("the next takes %d and %d", one, two)
	}
	d.take(1)
	d.close()
	if clock.Pending() != 0 {
		t.Errorf("%d timers after the close", clock.Pending())
	}
}

// stalledWriter keeps what is written to it, each write once the gate lets
// it through.
type stalledWriter struct {
	gate   *testkit.Gate
	answer *httptest.ResponseRecorder
}

func (w stalledWriter) Header() http.Header  { return w.answer.Header() }
func (w stalledWriter) WriteHeader(code int) { w.answer.WriteHeader(code) }
func (w stalledWriter) Flush()               {}
func (w stalledWriter) Write(b []byte) (int, error) {
	w.gate.Pass()
	return w.answer.Write(b)
}

// stall has a stream of the source write what waits and stall in the first
// write; written lets it go and gives all it wrote.
func (c cmdRig) stall(t *testing.T) (written func() string) {
	t.Helper()
	gate := &testkit.Gate{}
	release := gate.Hold()
	w := stalledWriter{gate: gate, answer: httptest.NewRecorder()}
	st := c.r.s.unitCmds.join(c.i.ID)
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.r.s.writeUnitCommands(context.Background(), w, st)
	}()
	testkit.Cleanup(t, release)
	gate.Held(t, "the first command's write")
	return func() string {
		release()
		<-done
		return w.answer.Body.String()
	}
}

// A command behind a write that stalls is not taken for written: the next
// stream of the source is written it, and without one it ends as lost.
func TestUnitCommandBehindAStalledWrite(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	first, second := c.setUnit(t, "eco", "true"), c.setUnit(t, "eco", "false")
	written := c.stall(t)
	c.clock.Add(unitCommandTimeout)
	c.ended(t, first, store.StateFailed, "unit_timeout")
	c.ended(t, second, store.StateDropped, "unit_lost")
	if text := written(); !strings.Contains(text, first) || strings.Contains(text, second) {
		t.Errorf("written: %s", text)
	}

	first, second = c.setUnit(t, "eco", "true"), c.setUnit(t, "eco", "false")
	written = c.stall(t)
	next := openUnits(t, c.r, "", c.key, nil)
	if got, _ := commandEvent(t, next, 0); got["command"] != second {
		t.Errorf("the next stream is written %v", got)
	}
	if text := written(); strings.Contains(text, second) {
		t.Errorf("written twice: %s", text)
	}
}

// A command ended while a write before it stalls is not written.
func TestUnitCommandCancelledBehindAStalledWrite(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	first, second := c.setUnit(t, "eco", "true"), c.setUnit(t, "eco", "false")
	written := c.stall(t)
	deleteUnit(t, c.r, unitPath, c.key)
	c.ended(t, second, store.StateDropped, "unit_deleted")
	if text := written(); !strings.Contains(text, first) || strings.Contains(text, second) {
		t.Errorf("written: %s", text)
	}
}

// brokenWriter fails every write.
type brokenWriter struct{ http.ResponseWriter }

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("gone") }

// A command whose write failed is not written again and ends as lost.
func TestUnitCommandWriteFails(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	cmd := c.setUnit(t, "eco", "true")
	st := c.r.s.unitCmds.join(c.i.ID)
	if c.r.s.writeUnitCommands(context.Background(), brokenWriter{}, st) {
		t.Fatal("the stream goes on")
	}
	if again := c.r.s.unitCmds.claim(st, c.clock.Now()); again != nil {
		t.Errorf("taken again: %v", again)
	}
	c.clock.Add(unitCommandTimeout)
	c.ended(t, cmd, store.StateDropped, "unit_lost")
}

// A source without units.read is let into the units' stream for its
// commands, stays in it, and reads no unit; nobody else is.
func TestUnitCommandSourceWithoutUnitsRead(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	_, key := registerHAAt(t, c.r.st, strings.Repeat("7", 32), []string{"read"})
	u := writtenUnit(t, c.r, "PUT", "/api/v1/units/stove", key, cmdDesc)
	if code, _ := callAPI(t, c.r.ts, "GET", "/api/v1/units", key, ""); code != 403 {
		t.Fatalf("the source reads units: %d", code)
	}
	if _, err := c.r.st.AddRole(t.Context(), store.Role{Key: "plain", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	plain := userToken(t, c.r.st, "plain", "plain")
	if code, _ := callAPI(t, c.r.ts, "POST", "/api/v1/units/events/ticket", plain, ""); code != 403 {
		t.Errorf("a user without units.read gets a ticket: %d", code)
	}
	code, text := callAPI(t, c.r.ts, "POST", "/api/v1/units/events/ticket", key, "")
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	if json.Unmarshal([]byte(text), &ticket); code != 200 && code != 201 || ticket.Ticket == "" {
		t.Fatalf("the source's ticket: %d %s", code, text)
	}
	byTicket := openEventStream(t, c.r.ts, unitStreamPath+"?ticket="+ticket.Ticket, "", nil)
	c.r.keepAlive("the source without units.read", []eventStream{byTicket}, nil)
	byKey := openUnits(t, c.r, "", key, nil)
	c.r.keepAlive("the source without units.read", []eventStream{byKey}, nil)
	resp, text := callWith(t, c.r.ts, "POST", "/api/v1/units/"+u.ID+"/set", c.owner, `{"field":"eco","value":true}`, nil)
	cmd := accepted(t, resp, text)
	if got, _ := commandEvent(t, byKey, 0); got["command"] != cmd {
		t.Errorf("the event: %v", got)
	}
	byKey.HasNot(t, 0, "a unit event", func(e testkit.Event) bool { return strings.HasPrefix(e.Kind, "unit") && !isCommandEvent(e) })
	resp, text = callWith(t, c.r.ts, "POST", "/api/v1/units/"+u.ID+"/commands/"+cmd, key, `{"ok":true}`, nil)
	if resp.StatusCode != 200 {
		t.Errorf("its confirmation: %d %s", resp.StatusCode, text)
	}
}

// Each refused write answers its code, repeats no value and sends nothing.
func TestUnitCommandRefusals(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	viewer := userToken(t, c.r.st, "vera", store.RoleViewer)
	const secret = "s3cretvalue"
	for _, x := range []struct {
		tail, key, body string
		status          int
		code            string
	}{
		{"/set", c.owner, `{"field":"mode","value":"` + secret + `"}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"mode","value":7}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"mode"}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"target","value":9}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"target","value":31}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"target","value":20.3}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"target","value":"` + secret + `"}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"note","value":"` + secret + `\u0007"}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"eco","value":"` + secret + `"}`, 400, "unit_value_invalid"},
		{"/set", c.owner, `{"field":"fault","value":true}`, 422, "unit_no_control"},
		{"/set", c.owner, `{"field":"` + secret + `","value":true}`, 422, "unit_no_control"},
		{"/set", c.owner, `{"field":"eco","value":true,"` + secret + `":1}`, 400, ""},
		{"/set", c.owner, `{"field":"eco","value":true} {}`, 400, ""},
		{"/set", c.owner, secret, 400, ""},
		{"/set", c.owner, `{"field":"note","value":"` + strings.Repeat("a", 1<<16) + `"}`, 413, "unit_body_too_large"},
		{"/actions/" + secret, c.owner, `{}`, 422, "unit_no_control"},
		{"/actions/dhw_once", c.owner, ``, 400, "unit_value_invalid"},
		{"/actions/dhw_once", c.owner, `{"params":{"minutes":7}}`, 400, "unit_value_invalid"},
		{"/actions/dhw_once", c.owner, `{"params":{"minutes":5,"` + secret + `":1}}`, 400, "unit_param_unknown"},
		{"/actions/quit", c.owner, `{"params":{"minutes":5}}`, 400, "unit_param_unknown"},
		{"/set", viewer, `{"field":"eco","value":true}`, 403, "capability_required"},
		{"/set", c.key, `{"field":"eco","value":true}`, 404, "unit_unknown"},
	} {
		resp, text := c.post(t, x.tail, x.key, x.body, nil)
		if resp.StatusCode != x.status || x.code != "" && answerCode(text) != x.code || strings.Contains(text, secret) {
			t.Errorf("%s %.80s: %d %.200s, want %d %s", x.tail, x.body, resp.StatusCode, text, x.status, x.code)
		}
	}
	if code, text := callAPI(t, c.r.ts, "POST", "/api/v1/units/nothing/set", c.owner, `{"field":"eco","value":true}`); code != 404 {
		t.Errorf("no unit: %d %s", code, text)
	}
	list, err := c.r.st.OpenUnitCommands(t.Context(), 0)
	if err != nil || len(list) != 0 {
		t.Errorf("%d commands of refused writes, %v", len(list), err)
	}

	writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{"available":false}`)
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, nil)
	if resp.StatusCode != 409 || answerCode(text) != "unit_unavailable" {
		t.Errorf("unavailable: %d %s", resp.StatusCode, text)
	}
}

// A unit takes eight open commands; an ended one makes room.
func TestUnitCommandCap(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	var first string
	for i := range maxUnitCommands {
		cmd := c.setUnit(t, "eco", "true")
		if i == 0 {
			first = cmd
		}
	}
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, nil)
	if resp.StatusCode != 409 || answerCode(text) != "unit_command_limit" {
		t.Fatalf("one more: %d %s", resp.StatusCode, text)
	}
	c.confirm(t, first, `{"ok":true}`)
	c.setUnit(t, "eco", "false")
}

// aside sends a request from a goroutine of its own and gives the status
// and the text it was answered.
func (c cmdRig) aside(method, path, key, body string) <-chan string {
	done := make(chan string, 1)
	go func() {
		resp, text, err := testkit.TryRequest(c.r.ts.URL, method, path, key, body)
		if err != nil {
			done <- err.Error()
			return
		}
		done <- strconv.Itoa(resp.StatusCode) + " " + text
	}()
	return done
}

// gatedCmdRig is a cmdRig whose commands pass gate between their checks and
// their row.
func gatedCmdRig(t *testing.T) (cmdRig, *testkit.Gate) {
	t.Helper()
	gate := &testkit.Gate{}
	return startCmdRig(t, func(o *Options) { o.unitCommandChecked = gate.Pass }), gate
}

// Of two sets at once for the last place one is taken: the count and the
// row are one step.
func TestUnitCommandCapAtOnce(t *testing.T) {
	t.Parallel()
	c, gate := gatedCmdRig(t)
	for range maxUnitCommands - 1 {
		c.setUnit(t, "eco", "true")
	}
	release := gate.Hold()
	testkit.Cleanup(t, release)
	set := "/api/v1/units/" + c.unit + "/set"
	one := c.aside("POST", set, c.owner, `{"field":"eco","value":true}`)
	gate.Held(t, "the first set")
	two := c.aside("POST", set, c.owner, `{"field":"eco","value":false}`)
	// a second set past the checks is there well within this
	testkit.Within(time.Second, func() bool { return gate.Waiting() > 1 })
	release()
	got := []string{(<-one)[:3], (<-two)[:3]}
	slices.Sort(got)
	if n, err := c.r.st.OpenUnitCommands(t.Context(), 0); err != nil || len(n) != maxUnitCommands || !slices.Equal(got, []string{"202", "409"}) {
		t.Errorf("%d open (%v), answered %v", len(n), err, got)
	}
}

// A unit removed or its integration switched off while a set is between its
// checks and its row leaves no command behind: the set is refused, or the
// end waits for it and ends it.
func TestUnitCommandAgainstDeleteAndDisable(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct {
		method, path, body, code string
		source                   bool
	}{
		"deleted":  {"DELETE", unitPath, "", "unit_deleted", true},
		"disabled": {"PUT", "/api/v1/integrations/", `{"state":"disabled"}`, "integration_disabled", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, gate := gatedCmdRig(t)
			release := gate.Hold()
			testkit.Cleanup(t, release)
			set := c.aside("POST", "/api/v1/units/"+c.unit+"/set", c.owner, `{"field":"eco","value":true}`)
			gate.Held(t, "the set")
			path, key := x.path+c.i.UUID, "secret"
			if x.source {
				path, key = x.path, c.key
			}
			ended := c.aside(x.method, path, key, x.body)
			// without the wait it is done well within this
			testkit.Within(time.Second, func() bool { return len(ended) > 0 })
			release()
			answer := <-set
			if got := <-ended; !strings.HasPrefix(got, "200 ") {
				t.Fatalf("%s: %s", name, got)
			}
			code, text, _ := strings.Cut(answer, " ")
			var a unitAccepted
			switch {
			case code == "202" && json.Unmarshal([]byte(text), &a) == nil:
				c.ended(t, a.ID, store.StateDropped, x.code)
			case !x.source || code != "404": // only a unit removed first refuses it
				t.Fatalf("the set: %s", answer)
			}
			if n, err := c.r.st.OpenUnitCommands(t.Context(), 0); err != nil || len(n) != 0 {
				t.Errorf("%d left open, %v", len(n), err)
			}
		})
	}
}

// A retry with the Idempotency-Key answers the first 202 while the command
// waits and after it ended, and sends nothing; another request under the
// key is refused, another action too.
func TestUnitCommandIdempotency(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	source := openUnits(t, c.r, "", c.key, nil)
	key := map[string]string{"Idempotency-Key": "once"}
	body := `{"field":"eco","value":true}`
	resp, text := c.post(t, "/set", c.owner, body, key)
	cmd := accepted(t, resp, text)
	replay := func(when, tail, body string, headers map[string]string, want string) {
		t.Helper()
		resp, text := c.post(t, tail, c.owner, body, headers)
		if got := accepted(t, resp, text); got != want || resp.Header.Get("Idempotent-Replayed") != "true" {
			t.Errorf("%s: %s %q, want %s", when, got, resp.Header.Get("Idempotent-Replayed"), want)
		}
	}
	replay("waiting", "/set", body, key, cmd)
	if resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":false}`, key); resp.StatusCode != 422 {
		t.Errorf("another body: %d %s", resp.StatusCode, text)
	}
	c.confirm(t, cmd, `{"ok":false,"error":"no"}`)
	replay("refused", "/set", body, key, cmd)

	run := map[string]string{"Idempotency-Key": "run"}
	resp, text = c.post(t, "/actions/quit", c.owner, `{}`, run)
	quit := accepted(t, resp, text)
	if resp, text := c.post(t, "/actions/dhw_once", c.owner, `{}`, run); resp.StatusCode != 422 {
		t.Errorf("another action under the key: %d %s", resp.StatusCode, text)
	}
	c.clock.Add(unitCommandTimeout)
	replay("timed out", "/actions/quit", `{}`, run, quit)
	_, at := commandEvent(t, source, 0)
	_, at = commandEvent(t, source, at)
	third := c.setUnit(t, "eco", "true")
	if got, _ := commandEvent(t, source, at); got["command"] != third {
		t.Errorf("a replay sent a command: %v", got)
	}
}

// A confirmation that comes before the request is answered keeps its end,
// and a replay still answers the 202.
func TestUnitCommandConfirmedBeforeItsAnswer(t *testing.T) {
	t.Parallel()
	var confirm func(string)
	c := startCmdRig(t, func(o *Options) {
		o.unitCommandSent = func(cmd string) {
			if confirm != nil {
				confirm(cmd)
			}
		}
	})
	confirm = func(cmd string) { c.confirm(t, cmd, `{"ok":true}`) }
	key := map[string]string{"Idempotency-Key": "fast"}
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, key)
	cmd := accepted(t, resp, text)
	c.ended(t, cmd, store.StateAcknowledged, "")
	resp, text = c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, key)
	if accepted(t, resp, text) != cmd {
		t.Errorf("the replay: %s", text)
	}
	c.clock.Add(unitCommandTimeout)
	if c.alerts(t) != 0 {
		t.Error("an alert")
	}
}

// A success confirmed between the end of a command that ran out of time and
// the writing of its alert is written after the alert, and settles it.
func TestUnitCommandLateBeforeItsAlert(t *testing.T) {
	t.Parallel()
	gate := &testkit.Gate{}
	c := startCmdRig(t, func(o *Options) { o.unitCommandEnded = func(string) { gate.Pass() } })
	cmd := c.setUnit(t, "eco", "true")
	release := gate.Hold()
	testkit.Cleanup(t, release)
	expired := make(chan struct{})
	go func() { defer close(expired); c.clock.Add(unitCommandTimeout) }()
	gate.Held(t, "the end of the command")
	confirmed := c.confirmAside(cmd)
	// without the wait for the alert's line it is done well within this
	testkit.Within(time.Second, func() bool { return len(confirmed) > 0 })
	release()
	<-expired
	if got := <-confirmed; got != "200" {
		t.Fatalf("the confirmation: %s", got)
	}
	alert, late := c.lines(t, "unit_unanswered"), c.lines(t, "unit_late")
	if len(alert) != 1 || len(late) != 1 || late[0].ID < alert[0].ID || c.alerts(t) != 0 {
		t.Errorf("alert %+v, late %+v, %d open", alert, late, c.alerts(t))
	}
}

// confirmAside sends the source's success from a goroutine of its own and
// gives the status it was answered.
func (c cmdRig) confirmAside(cmd string) <-chan string {
	done := make(chan string, 1)
	go func() {
		resp, text, err := testkit.TryRequest(c.r.ts.URL, "POST", "/api/v1/units/"+c.unit+"/commands/"+cmd, c.key, `{"ok":true}`)
		if err != nil || resp.StatusCode != 200 {
			done <- text + " " + fmt.Sprint(err)
			return
		}
		done <- "200"
	}()
	return done
}

// A confirmation and the timeout at once: one end, with its one line; a
// success that came second is the late line.
func TestUnitCommandConfirmationAgainstTimer(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	ends := map[int64]int{}
	var ids []int64
	for range maxUnitCommands {
		c.sourceJustLeft()
		cmd := c.setUnit(t, "eco", "true")
		confirmed := c.confirmAside(cmd)
		c.clock.Add(unitCommandTimeout)
		if got := <-confirmed; got != "200" {
			t.Fatalf("the confirmation: %s", got)
		}
		row, _ := c.row(t, cmd)
		kind := "unit_unanswered"
		if row.State == store.StateAcknowledged {
			kind = "unit_acknowledged"
		} else {
			c.ended(t, cmd, store.StateDropped, "unit_lost")
		}
		ids = append(ids, row.ID)
		if !slices.ContainsFunc(c.lines(t, kind), func(e event) bool { return e.Command == row.ID }) {
			t.Errorf("%s: no %s line", row.State, kind)
		}
	}
	for _, kind := range []string{"unit_acknowledged", "unit_unanswered"} {
		for _, e := range c.lines(t, kind) {
			ends[e.Command]++
		}
	}
	for _, id := range ids {
		if ends[id] != 1 {
			t.Errorf("command %d: %d lines of its end", id, ends[id])
		}
	}
}

// A source that repeats its late success costs no lock that the commands of
// every unit wait at, and its line is written once, over a restart too.
func TestUnitCommandLateRepeated(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	cmd := c.setUnit(t, "eco", "true")
	c.clock.Add(unitCommandTimeout)
	c.confirm(t, cmd, `{"ok":true}`)
	c.r.s.unitCmds.order.Lock()
	unlock := sync.OnceFunc(c.r.s.unitCmds.order.Unlock)
	testkit.Cleanup(t, unlock)
	again := c.confirmAside(cmd)
	if !testkit.Within(testkit.Wait, func() bool { return len(again) > 0 }) {
		t.Error("a repeated success waits for the commands' lock")
	}
	unlock()
	if got := <-again; got != "200" {
		t.Fatalf("the confirmation: %s", got)
	}
	c.r.stop()
	c.r = startServer(t, withOptions(Options{Store: c.r.st, Token: "secret"}), quiet())
	c.confirm(t, cmd, `{"ok":true}`)
	if n := len(c.lines(t, "unit_late")); n != 1 {
		t.Errorf("%d late lines", n)
	}
}

// An end that the store refuses is tried again, so that the command does
// not stay open and counted until a restart.
func TestUnitCommandEndTriedAgain(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	cmd := c.setUnit(t, "eco", "true")
	db := storekit.Raw(t, c.r.st)
	if _, err := db.Exec(`CREATE TRIGGER no_end BEFORE UPDATE OF state ON commands BEGIN SELECT RAISE(ABORT, 'no'); END`); err != nil {
		t.Fatal(err)
	}
	c.clock.Add(unitCommandTimeout)
	c.clock.Add(unitEndRetry)
	if row, _, _ := c.r.st.CommandByUUID(t.Context(), cmd); row.State != store.StateSent || len(c.lines(t, "unit_unanswered")) != 0 {
		t.Fatalf("refused, but %s", row.State)
	}
	if _, err := db.Exec(`DROP TRIGGER no_end`); err != nil {
		t.Fatal(err)
	}
	c.clock.Add(unitEndRetry)
	c.ended(t, cmd, store.StateDropped, "unit_lost")
	if n := len(c.lines(t, "unit_unanswered")); n != 1 {
		t.Errorf("%d lines", n)
	}
}

// A command that runs out of time after a later one of the same item was
// confirmed leaves no alert open; one of another item, or confirmed before
// it was made, does.
func TestUnitCommandTimeoutAfterALaterSuccess(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	c.confirm(t, c.setUnit(t, "eco", "true"), `{"ok":true}`)
	first := c.setUnit(t, "eco", "false")
	c.confirm(t, c.setUnit(t, "eco", "true"), `{"ok":true}`)
	other := c.setUnit(t, "note", `"x"`)
	c.clock.Add(unitCommandTimeout)
	c.ended(t, first, store.StateDropped, "unit_lost")
	c.ended(t, other, store.StateDropped, "unit_lost")
	levels := map[any]string{}
	for _, l := range c.lines(t, "unit_unanswered") {
		levels[l.Summary["item"]] = l.Level
	}
	if levels["field:eco"] != "info" || levels["field:note"] != "warn" || c.alerts(t) != 1 {
		t.Errorf("levels %v, %d alerts", levels, c.alerts(t))
	}
}

// What a server before left waiting is ended at the start, with its line,
// and a replay still answers its 202.
func TestUnitCommandRestart(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	key := map[string]string{"Idempotency-Key": "over"}
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, key)
	cmd := accepted(t, resp, text)
	c.r.stop()
	r := startServer(t, withOptions(Options{Store: c.r.st, Token: "secret"}), quiet())
	c.r = r
	c.ended(t, cmd, store.StateDropped, "server_restarted")
	lines := c.lines(t, "unit_cancelled")
	if len(lines) != 1 || lines[0].Summary["reason"] != "restart" || c.alerts(t) != 0 {
		t.Fatalf("the line: %+v", lines)
	}
	resp, text = c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, key)
	if accepted(t, resp, text) != cmd {
		t.Errorf("the replay: %s", text)
	}
	if c.confirm(t, cmd, `{"ok":true}`) != store.StateDropped || len(c.lines(t, "unit_late")) != 0 {
		t.Error("a confirmation after the restart did something")
	}
}

// A unit removed, or its integration switched off or revoked, ends what
// waits at once, each with its line and no alert.
func TestUnitCommandCancelled(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct {
		end          func(t *testing.T, c cmdRig)
		code, reason string
	}{
		"deleted": {func(t *testing.T, c cmdRig) { deleteUnit(t, c.r, unitPath, c.key) }, "unit_deleted", "unit_deleted"},
		"disabled": {func(t *testing.T, c cmdRig) {
			if code, text := callAPI(t, c.r.ts, "PUT", "/api/v1/integrations/"+c.i.UUID, "secret", `{"state":"disabled"}`); code != 200 {
				t.Fatal(code, text)
			}
		}, "integration_disabled", "integration_disabled"},
		"revoked": {func(t *testing.T, c cmdRig) {
			if code, text := callAPI(t, c.r.ts, "DELETE", "/api/v1/integrations/"+c.i.UUID, "secret", ""); code != 200 {
				t.Fatal(code, text)
			}
		}, "integration_disabled", "integration_disabled"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := startCmdRig(t)
			one, two := c.setUnit(t, "eco", "true"), c.setUnit(t, "eco", "false")
			x.end(t, c)
			c.ended(t, one, store.StateDropped, x.code)
			c.ended(t, two, store.StateDropped, x.code)
			lines := c.lines(t, "unit_cancelled")
			if len(lines) != 2 || lines[0].Summary["reason"] != x.reason {
				t.Fatalf("the lines: %+v", lines)
			}
			c.clock.Add(unitCommandTimeout)
			if c.alerts(t) != 0 || len(c.lines(t, "unit_unanswered")) != 0 {
				t.Error("an alert of a cancelled command")
			}
			if name == "deleted" {
				if c.confirm(t, one, `{"ok":true}`) != store.StateDropped {
					t.Error("a confirmation changed it")
				}
				return
			}
			resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, nil)
			if resp.StatusCode != 409 || answerCode(text) != "unit_unavailable" {
				t.Errorf("after it: %d %s", resp.StatusCode, text)
			}
		})
	}
}

// Only the unit's source confirms, and only its own unit's command.
func TestUnitCommandConfirmationAccess(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	made := userToken(t, c.r.st, "made", store.RoleOwner)
	asAnIntegrations(t, c.r.st, "made", c.i)
	_, other := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	if code, text := callAPI(t, c.r.ts, "POST", "/api/v1/roles", "secret", `{"key":"night"}`); code != 201 {
		t.Fatal(code, text)
	}
	cmd := c.setUnit(t, "eco", "true")
	second := writtenUnit(t, c.r, "PUT", "/api/v1/units/stove", c.key, cmdDesc)
	// the newest audit row with a command that is no unit's: the role's
	cube := auditRows(t, c.r.ts, "secret", "?limit=1000")
	i := slices.IndexFunc(cube, func(a auditView) bool {
		return a.CommandID != 0 && a.Action != unitSetAction && a.Action != "unit.describe"
	})
	if i < 0 {
		t.Fatalf("no other command: %+v", cube)
	}
	other1 := cube[i]
	for _, x := range []struct {
		who, path, key, body string
		headers              map[string]string
		status               int
		code                 string
	}{
		{"another integration", c.unit + "/commands/" + cmd, other, `{"ok":true}`, nil, 404, "unit_unknown"},
		{"the owner", c.unit + "/commands/" + cmd, c.owner, `{"ok":true}`, nil, 403, "unit_source_only"},
		{"a made user's key", c.unit + "/commands/" + cmd, made, `{"ok":true}`, nil, 403, "unit_source_only"},
		{"a call for a user", c.unit + "/commands/" + cmd, c.key, `{"ok":true}`, as(haAnna, LevelAdmin), 403, "unit_source_only"},
		{"another unit's command", second.ID + "/commands/" + cmd, c.key, `{"ok":true}`, nil, 404, "command_unknown"},
		{"no command", c.unit + "/commands/nothing", c.key, `{"ok":true}`, nil, 404, "command_unknown"},
		{"no unit command", c.unit + "/commands/" + strconv.FormatInt(other1.CommandID, 10), c.key, `{"ok":true}`, nil, 404, "command_unknown"},
		{"no ok", c.unit + "/commands/" + cmd, c.key, `{}`, nil, 400, ""},
		{"an error with ok", c.unit + "/commands/" + cmd, c.key, `{"ok":true,"error":"x"}`, nil, 400, ""},
	} {
		resp, text := callWith(t, c.r.ts, "POST", "/api/v1/units/"+x.path, x.key, x.body, x.headers)
		if resp.StatusCode != x.status || x.code != "" && answerCode(text) != x.code {
			t.Errorf("%s: %d %s", x.who, resp.StatusCode, text)
		}
	}
	if row, _ := c.row(t, cmd); row.State != store.StateSent {
		t.Errorf("a refused confirmation ended it: %s", row.State)
	}
}

// A refused command, whose row has no unit's id, is judged by the unit its
// target names as a sent one is; only one that names no kept unit is
// unknown, and audit's.
func TestUnitRefusedCommandRead(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	if _, err := c.r.st.AddRole(t.Context(), store.Role{Key: "auditor", Capabilities: []string{"read", "audit"}}, 0); err != nil {
		t.Fatal(err)
	}
	auditor := userToken(t, c.r.st, "adam", "auditor")
	sent := c.setUnit(t, "eco", "true")
	c.post(t, "/set", c.owner, `{"field":"mode","value":7}`, nil)
	c.post(t, "/actions/nothing", c.owner, `{}`, nil)
	callWith(t, c.r.ts, "POST", "/api/v1/units/nothing/set", c.owner, `{"field":"eco","value":true}`, nil)
	var refused []string
	var unknown string
	for _, row := range auditRows(t, c.r.ts, "secret", "?limit=1000") {
		if row.Action != unitSetAction && row.Action != unitRunAction {
			continue
		}
		switch id := strconv.FormatInt(row.CommandID, 10); {
		case row.Target == "unit:nothing":
			unknown = id
		case row.Result != store.ResultOK:
			refused = append(refused, id)
		}
	}
	if len(refused) != 2 || unknown == "" {
		t.Fatalf("the rows: %v %q", refused, unknown)
	}
	for _, id := range append(refused, sent) {
		if code, text := callAPI(t, c.r.ts, "GET", "/api/v1/commands/"+id, auditor, ""); code != 404 || answerCode(text) != "command_unknown" {
			t.Errorf("audit without sight reads %s: %d %s", id, code, text)
		}
		if code, text := callAPI(t, c.r.ts, "GET", "/api/v1/commands/"+id, c.owner, ""); code != 200 {
			t.Errorf("the owner reads %s: %d %s", id, code, text)
		}
	}
	if code, text := callAPI(t, c.r.ts, "GET", "/api/v1/commands/"+unknown, auditor, ""); code != 200 {
		t.Errorf("audit reads an unknown unit's: %d %s", code, text)
	}
	if n, err := c.r.st.OpenUnitCommands(t.Context(), 0); err != nil || len(n) != 1 {
		t.Errorf("%d open, %v", len(n), err)
	}
}

// To a caller without read every command it may not read is one and the
// same answer: a Cube's, a hidden unit's and one that is not there.
func TestUnitCommandsNotCountedWithoutRead(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	if _, err := c.r.st.AddRole(t.Context(), store.Role{Key: "heating", Capabilities: []string{"units.read", "units.control"}}, 0); err != nil {
		t.Fatal(err)
	}
	hans := userToken(t, c.r.st, "hans", "heating")
	// an integration without read, to which the unit is not shown
	_, other := registerHAAt(t, c.r.st, strings.Repeat("9", 32), []string{"units.read", "units.control"})
	hidden := c.setUnit(t, "eco", "true")
	if code, text := callAPI(t, c.r.ts, "POST", "/api/v1/roles", "secret", `{"key":"night"}`); code != 201 {
		t.Fatal(code, text)
	}
	rows := auditRows(t, c.r.ts, "secret", "?limit=1000")
	i := slices.IndexFunc(rows, func(a auditView) bool { return a.Action == "role.add" && a.CommandID != 0 })
	if i < 0 {
		t.Fatalf("no command of the role: %+v", rows)
	}
	for who, x := range map[string]struct {
		key     string
		headers map[string]string
	}{
		"a user":                     {key: hans},
		"an integration":             {key: other},
		"a user it acts for, hidden": {key: other, headers: as(haAnna, LevelControl)},
	} {
		var want string
		for _, id := range []string{"nothing", strconv.FormatInt(rows[i].CommandID, 10), hidden, "999999"} {
			resp, text := callWith(t, c.r.ts, "GET", "/api/v1/commands/"+id, x.key, "", x.headers)
			got := strconv.Itoa(resp.StatusCode) + " " + text
			if want == "" {
				want = got
			}
			if resp.StatusCode != 403 || got != want {
				t.Errorf("%s, command %s: %s, the first %s", who, id, got, want)
			}
		}
	}
}

// A unit's command is read by its author, also without read, and by a
// holder of audit who sees the unit; through an integration only where the
// unit is seen; by no scoped caller. The audit record has neither the body
// nor the action's key.
func TestUnitCommandRead(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	for key, caps := range map[string][]string{"heating": {"units.read", "units.control"}, "auditor": {"read", "audit"}} {
		if _, err := c.r.st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	hans := userToken(t, c.r.st, "hans", "heating")
	auditor := userToken(t, c.r.st, "adam", "auditor")
	viewer := userToken(t, c.r.st, "vera", store.RoleViewer)
	_, other := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	resp, text := c.post(t, "/actions/dhw_once", hans, `{"params":{"minutes":35}}`, nil)
	cmd := accepted(t, resp, text)
	read := func(who, key string, headers map[string]string, id string, status int) string {
		t.Helper()
		resp, text := callWith(t, c.r.ts, "GET", "/api/v1/commands/"+id, key, "", headers)
		if resp.StatusCode != status {
			t.Errorf("%s: %d %s, want %d", who, resp.StatusCode, text, status)
		}
		return text
	}
	if text := read("the author without read", hans, nil, cmd, 200); !strings.Contains(text, "dhw_once") || !strings.Contains(text, "35") {
		t.Errorf("the command: %s", text)
	}
	read("the owner", c.owner, nil, cmd, 200)
	read("audit without sight of the unit", auditor, nil, cmd, 404)
	read("another user", viewer, nil, cmd, 404)
	read("the source", c.key, nil, cmd, 404)
	read("an integration with units hidden", other, nil, cmd, 404)
	if code, text := callAPI(t, c.r.ts, "POST", "/api/v1/roles", "secret", `{"key":"night"}`); code != 201 {
		t.Fatal(code, text)
	}
	rows := auditRows(t, c.r.ts, "secret", "?limit=1000")
	for _, row := range rows {
		if row.Action == unitRunAction && (strings.Contains(string(row.Detail), "dhw_once") || strings.Contains(string(row.Detail), "minutes")) {
			t.Errorf("the audit row holds it: %s", row.Detail)
		}
	}
	if !slices.ContainsFunc(rows, func(a auditView) bool { return a.Action == unitRunAction && a.Target == "unit:"+c.unit }) {
		t.Errorf("no row of the run: %+v", rows)
	}
	i := slices.IndexFunc(rows, func(a auditView) bool { return a.Action == "role.add" && a.CommandID != 0 })
	if i < 0 {
		t.Fatalf("no command of the role: %+v", rows)
	}
	read("another command without read", hans, nil, strconv.FormatInt(rows[i].CommandID, 10), 403)
	read("no command without read", hans, nil, "nothing", 403)

	// Through another integration with the flag: its call for a user sets and
	// reads, until the flag goes, the author's right included (D32-A).
	flag := func(on string) {
		t.Helper()
		if code, text := callAPI(t, c.r.ts, "PUT", "/api/v1/integrations/"+c.i.UUID, "secret", `{"units_to_integrations":`+on+`}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	flag("true")
	anna := asFrom(haAnna, LevelControl, strings.Repeat("9", 32))
	resp, text = c.post(t, "/set", other, `{"field":"eco","value":true}`, anna)
	theirs := accepted(t, resp, text)
	read("the integration's user, its author", other, anna, theirs, 200)
	flag("false")
	read("the author once the unit is hidden", other, anna, theirs, 404)

	row, _ := c.row(t, cmd)
	if ok, err := c.r.s.unitCommandReadable(t.Context(), c.r.st, &principal{mode: modeUsers, scope: &store.Scope{}}, row); ok || err != nil {
		t.Errorf("a scoped caller: %v %v", ok, err)
	}
}
