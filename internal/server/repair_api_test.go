// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// The repairs' tests run over copyGreeting (config_api_test.go): room 1
// holds the radiator thermostat 0a010a, its master, and the wall
// thermostat copyWall; copyNew, copyNew2 and copyContact are in no room
// until a test puts them somewhere.

// withMetadata changes the metadata of the greeting's M line.
func withMetadata(t *testing.T, greeting []cube.Message, change func(md *cube.Metadata)) {
	t.Helper()
	for i, g := range greeting {
		if g.Type != 'M' {
			continue
		}
		p, err := cube.ParseMetadataPart(g.Data)
		if err != nil {
			t.Fatal(err)
		}
		md, err := cube.ParseMetadata([]cube.MetadataPart{p})
		if err != nil {
			t.Fatal(err)
		}
		change(md)
		enc, err := md.Encode()
		if err != nil {
			t.Fatal(err)
		}
		greeting[i] = cube.Message{Type: 'M', Data: "00,01," + base64.StdEncoding.EncodeToString(enc)}
		return
	}
	t.Fatal("no M line")
}

// listIn lists rf, of type typ, in room in the greeting's metadata.
func listIn(t *testing.T, greeting []cube.Message, rf cube.RFAddress, typ cube.DeviceType, serial string, room uint8) {
	t.Helper()
	withMetadata(t, greeting, func(md *cube.Metadata) {
		for i := range md.Devices {
			if md.Devices[i].RFAddress == rf {
				md.Devices[i].RoomID = room
				return
			}
		}
		md.Devices = append(md.Devices, cube.DeviceMeta{Type: typ, RFAddress: rf, Serial: serial, Name: "Dev " + rf.String(), RoomID: room})
	})
}

// withContactInRoom1 puts the shutter contact into room 1, by its C line
// and by the metadata.
func withContactInRoom1(t *testing.T, greeting []cube.Message) {
	t.Helper()
	withConfigRoom(t, greeting, copyContact, 1)
	listIn(t, greeting, copyContact, cube.DeviceShutterContact, "IEQ0000003", 1)
}

// repairing is the start of the repairs' tests: copyGreeting's Cube,
// the resets read back at once.
func repairing() startOpt {
	return func(c *startConfig) {
		withGreeting(copyGreeting(c.t))(c)
		editOptions(func(o *Options) { o.ResetSettle = time.Millisecond })(c)
	}
}

// previewOf GETs a repair's preview.
func previewOf(t *testing.T, ts *httptest.Server, path string) (int, repairPlan, string) {
	t.Helper()
	code, body := callAPI(t, ts, "GET", path, "", "")
	var p repairPlan
	if code == 200 {
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatal(err)
		}
	}
	return code, p, body
}

// runRepairOf previews a repair and runs it with the preview's plan.
func runRepairOf(t *testing.T, ts *httptest.Server, path, query string) (repairPlan, int, map[string]any) {
	t.Helper()
	code, p, body := previewOf(t, ts, path+query)
	if code != 200 {
		t.Fatalf("GET %s: %d %s", path+query, code, body)
	}
	sep := "?"
	if query != "" {
		sep = "&"
	}
	code, out := do(t, ts, "POST", path+query+sep+"plan="+p.Plan, "")
	return p, code, out
}

// linkPartner is a 0x20 (add) or 0x21 to target naming partner.
func linkPartner(target cube.Target, add bool, partner cube.RFAddress, typ cube.DeviceType) string {
	return cube.CmdLinkPartner(target, add, partner, typ).String()
}

// room1 is room 1's member rf addressed with the room flag.
func room1(rf cube.RFAddress) cube.Target { return cube.Target{RFAddress: rf, RoomID: 1, Room: true} }

// direct addresses rf alone.
func direct(rf cube.RFAddress) cube.Target { return cube.Target{RFAddress: rf} }

// relinkLines are the re-link of room 1 with 0a010a, the wall
// thermostat and the contact, for add (0x20 and 0x22) or not (0x21, no
// 0x22): each member named to the room's addressee, the master 0a010a
// but for itself, where the wall thermostat takes its place; the contact
// directly where a thermostat is named; the member told of each partner.
func relinkLines(add bool) []string {
	const rad = cube.DeviceRadiatorThermostat
	const wall = cube.DeviceWallThermostat
	const contact = cube.DeviceShutterContact
	var out []string
	part := func(lines ...string) { out = append(out, lines...) }
	group := func(rf cube.RFAddress) {
		if add {
			part(cube.CmdSetGroup(rf, 1, false).String())
		}
	}
	part("z:1e,G,01",
		linkPartner(room1(copyWall), add, 0x0a010a, rad),
		linkPartner(direct(copyContact), add, 0x0a010a, rad),
		linkPartner(direct(0x0a010a), add, copyWall, wall),
		linkPartner(direct(0x0a010a), add, copyContact, contact))
	group(0x0a010a)
	part("z:1e,G,01",
		linkPartner(room1(0x0a010a), add, copyWall, wall),
		linkPartner(direct(copyContact), add, copyWall, wall),
		linkPartner(direct(copyWall), add, 0x0a010a, rad),
		linkPartner(direct(copyWall), add, copyContact, contact))
	group(copyWall)
	part("z:1e,G,01",
		linkPartner(room1(0x0a010a), add, copyContact, contact),
		linkPartner(direct(copyContact), add, 0x0a010a, rad),
		linkPartner(direct(copyContact), add, copyWall, wall))
	group(copyContact)
	return out
}

// A re-link of room 1 adds every member's links and group again, one
// command per member after the room's wakeup, and unlinks nothing; the
// preview names those lines and their cost and sends nothing, and the
// run sends exactly them, then reads the slots back.
func TestRepairRelink(t *testing.T) {
	t.Parallel()
	rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withContactInRoom1(t, fc.Greeting) }))
	fc, ts := rg.fc, rg.ts
	const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	code, p, body := previewOf(t, ts, path)
	if code != 200 || p.Action != "relink" || p.Plan == "" || len(p.Steps) != 3 || p.Refused != "" {
		t.Fatalf("preview: %d %s", code, body)
	}
	// 14 radiograms, three of them with the room flag to a room of three:
	// two more slots each, held until the members' next wakeup.
	if p.Radiograms != 14 || p.DutyCostPct != radioCostEstimate(3, 14) || p.DutyCostPct != 26.5 || p.Slots != 20 || p.Held != 6 || p.Wakeups != 3 || p.Resets != 0 || p.Metadata {
		t.Fatalf("preview's cost: %s", body)
	}
	var shown []string
	for _, st := range p.Steps {
		shown = append(shown, "z:1e,G,01")
		shown = append(shown, st.Lines...)
	}
	want := relinkLines(true)
	if strings.Join(shown, "\n") != strings.Join(want, "\n") {
		t.Fatalf("preview's lines:\n%s\nwant\n%s", strings.Join(shown, "\n"), strings.Join(want, "\n"))
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("the preview sent %v", cubewatch.Strings(got))
	}
	code, out := do(t, ts, "POST", path+"?plan="+p.Plan, "")
	if code != 200 || out["ok"] != true || out["confirmation"] != "pending" {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, want)
	steps, _ := out["steps"].([]any)
	if len(steps) != 3 {
		t.Fatalf("steps %v", out["steps"])
	}
	for _, st := range steps {
		if m := st.(map[string]any); m["accepted"] != m["lines"] || m["error"] != nil {
			t.Fatalf("step %v", m)
		}
	}
}

// A preview counts the resets the queue's prelude sends, by the
// engine's list (AP RadioHealth v1.3, D204-A): with 0a010a's
// communication error set, the re-link's first step resets it as its
// Target, and each later step as the flagged member its room-flagged
// line reaches; the run sends exactly those r:, after each wakeup, the
// fake keeping the flag.
func TestRepairPreviewCountsTheQueuesResets(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
		withContactInRoom1(t, fc.Greeting)
		withErrorFlag(t, fc.Greeting, 0x0a010a, 0x03)
	}))
	fc, ts := r.fc, r.ts
	const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	code, p, body := previewOf(t, ts, path)
	if code != 200 || len(p.Steps) != 3 || p.Resets != 3 || p.Radiograms != 14 {
		t.Fatalf("preview: %d %s", code, body)
	}
	for i, st := range p.Steps {
		if !st.Reset {
			t.Fatalf("step %d without its reset: %s", i, body)
		}
	}
	if code, out := do(t, ts, "POST", path+"?plan="+p.Plan, ""); code != 200 || out["ok"] != true {
		t.Fatalf("run: %d %v", code, out)
	}
	reset := cube.CmdResetError(0x0a010a).String()
	var want []string
	for _, l := range relinkLines(true) {
		want = append(want, l)
		if l == "z:1e,G,01" {
			want = append(want, reset)
		}
	}
	sameLines(t, received, sent, want)
}

// nothingOf asserts that a repair's preview has nothing to send, why
// naming want, and that its run is refused with 409, with the preview's
// code and params.
func nothingOf(t *testing.T, ts *httptest.Server, path, want string) repairPlan {
	t.Helper()
	code, p, body := previewOf(t, ts, path)
	if code != 200 || p.Plan != "" || len(p.Steps) != 0 || !strings.Contains(p.Nothing, want) {
		t.Fatalf("GET %s: %d %s, want nothing to send for %q", path, code, body, want)
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	code, out := do(t, ts, "POST", path+sep+"plan=0", "")
	var params any
	if p.Params != nil {
		params = p.Params
	}
	if code != http.StatusConflict || out["code"] != nil && out["code"] != p.Code || out["code"] == nil && p.Code != "" || !reflect.DeepEqual(out["params"], params) {
		t.Fatalf("POST %s: %d %v, want 409 with %q %v", path, code, out, p.Code, p.Params)
	}
	return p
}

// A room whose list and Cube disagree is not re-linked: the placement
// repairs it first.
func TestRepairRelinkRefusesADisagreeingRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyContact, 1) }))
	fc, ts := r.fc, r.ts
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink", "0d0e0f")
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
}

// A run needs the preview's plan, and one whose plan differs from the
// repair as it is now is refused: nothing is sent.
func TestRepairNeedsItsPlan(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withContactInRoom1(t, fc.Greeting) }))
	fc, ts := r.fc, r.ts
	const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	if code, out := do(t, ts, "POST", path, ""); code != http.StatusBadRequest {
		t.Fatalf("without a plan: %d %v", code, out)
	}
	if code, out := do(t, ts, "POST", path+"?plan=0000", ""); code != http.StatusConflict || !strings.Contains(out["error"].(string), "preview it again") {
		t.Fatalf("with another plan: %d %v", code, out)
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
}

// A repair that would leave fewer free slots than the queue waits for
// is refused before it starts, in its preview and its run.
func TestRepairRefusedForTheSlots(t *testing.T) {
	t.Parallel()
	rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
		withContactInRoom1(t, fc.Greeting)
		fc.SetFreeSlots(8)
	}))
	fc, ts := rg.fc, rg.ts
	const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	code, p, body := previewOf(t, ts, path)
	if code != 200 || !strings.Contains(p.Refused, "memory slots") || p.Code != "repair_memory_slots" || p.Params["free"] != float64(8) || p.Params["min"] != float64(5) {
		t.Fatalf("preview with 8 slots free: %d %s", code, body)
	}
	if code, out := do(t, ts, "POST", path+"?plan="+p.Plan, ""); code != http.StatusConflict || out["code"] != "repair_memory_slots" || out["error"] != p.Refused {
		t.Fatalf("run: %d %v", code, out)
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
}

// A repair is refused for its radiograms' cost alone: the preview's
// higher figure, with the wakeups, refuses nothing that runs without them
// (AP ServerLeftovers v1.1, Block 5, D6-B).
func TestRepairRefusalLeavesWakeupsOut(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		what, duty string // duty as the H line writes it, hex
		pct        int
		refused    bool
	}{{"at 70 %", "46", 70, false}, {"at 78 %", "4e", 78, true}} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
				withContactInRoom1(t, fc.Greeting)
				fc.Greeting = withHelloField(t, fc.Greeting, 5, c.duty)
			}))
			const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/relink"
			code, p, body := previewOf(t, r.ts, path)
			if code != 200 || p.Budget.DutyCyclePct != c.pct || p.DutyCostPct != 26.5 || (p.Refused != "") != c.refused {
				t.Fatalf("preview: %d %s", code, body)
			}
			code, out := do(t, r.ts, "POST", path+"?plan="+p.Plan, "")
			if !c.refused {
				if code != 200 || out["ok"] != true {
					t.Fatalf("run: %d %v", code, out)
				}
				return
			}
			if code != http.StatusConflict || p.Code != "repair_duty_cycle" || p.Params["cost"] != 17.5 || !strings.Contains(p.Refused, "17.5") {
				t.Fatalf("run: %d %v; preview %s", code, out, body)
			}
		})
	}
}

// clearOnReset makes the fake Cube clear a device's error flag at its
// r:, as the Cube does (docs/cube-protocol.md, the r: findings).
func clearOnReset(t *testing.T, fc *fakecube.Server) {
	fc.DiscardIf = func(m cube.Message) bool {
		if m.Type != 'r' {
			return false
		}
		_, b64, _ := strings.Cut(m.Data, ",")
		raw, err := base64.StdEncoding.DecodeString(b64)
		for i := 0; err == nil && i+3 <= len(raw); i += 3 {
			off := false
			fc.SetState(cube.RFAddressFromBytes(raw[i:i+3]), fakecube.State{Error: &off})
		}
		return false
	}
}

// The resets of a room and of the Cube: one r: per flagged device, by
// their C lines, free; the device list read after them shows the flags
// gone, or names those still set.
func TestRepairReset(t *testing.T) {
	t.Parallel()
	flag := func(fc *fakecube.Server) {
		withErrorFlag(t, fc.Greeting, 0x0a010a, cube.RFRemoveLink)
		withErrorFlag(t, fc.Greeting, 0x0a010d, 0x03)
	}
	t.Run("room", func(t *testing.T) {
		r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { flag(fc); clearOnReset(t, fc) }))
		fc, ts := r.fc, r.ts
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/rooms/1/repair/reset", "")
		if p.Radiograms != 0 || p.Resets != 1 || p.DutyCostPct != 0 || p.Wakeups != 0 || p.Refused != "" {
			t.Fatalf("preview %+v", p)
		}
		if code != 200 || out["ok"] != true || out["confirmation"] != nil {
			t.Fatalf("run: %d %v", code, out)
		}
		if still, _ := out["still_flagged"].([]any); len(still) != 0 {
			t.Fatalf("still flagged: %v", still)
		}
		sameLines(t, received, sent, []string{cube.CmdResetError(0x0a010a).String()})
	})
	t.Run("cube", func(t *testing.T) {
		r := startServer(t, repairing(), withFake(flag))
		fc, ts := r.fc, r.ts
		fc.KeepErrors(true) // the flags still set after the reset, as of devices the Cube cannot reach
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/repair/reset", "")
		if p.Resets != 2 || p.Radiograms != 0 {
			t.Fatalf("preview %+v", p)
		}
		still, _ := out["still_flagged"].([]any)
		if code != 200 || len(still) != 2 {
			t.Fatalf("run, the fake keeping the flags: %d %v", code, out)
		}
		sameLines(t, received, sent, []string{cube.CmdResetError(0x0a010d).String(), cube.CmdResetError(0x0a010a).String()})
	})
	t.Run("nothing flagged", func(t *testing.T) {
		ts := startServer(t, repairing()).ts
		nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/rooms/1/repair/reset", "no device of room 1 has a communication error")
		nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/repair/reset", "no device of the cube")
	})
}

// withRoom1Thermostats puts the two new radiator thermostats into room
// 1 beside 0a010a and the wall thermostat, by their C lines and the
// metadata: copyNew keeps its own settings (0a010d's, with room 1's
// Saturday and Sunday), copyNew2 gets 0a010a's where same is set.
func withRoom1Thermostats(t *testing.T, greeting []cube.Message, same bool) {
	t.Helper()
	ref := rawConfig(t, greeting, 0x0a010a)
	withConfigRoom(t, greeting, copyNew, 1)
	listIn(t, greeting, copyNew, cube.DeviceRadiatorThermostat, "TEQ0000001", 1)
	if !same {
		return
	}
	for i, g := range greeting {
		if g.Type == 'C' && strings.HasPrefix(g.Data, copyNew2.String()+",") {
			greeting[i] = configLine(ref, copyNew2, 1, "TEQ0000004")
		}
	}
	listIn(t, greeting, copyNew2, cube.DeviceRadiatorThermostat, "TEQ0000004", 1)
}

// A thermostat's configuration is re-sent from what most of its room's
// other thermostats share by their C lines: 0a010a and copyNew2 share
// temperatures that the wall thermostat does not, all three 0a010a's
// week programme; copyNew gets the five days of it that differ, then the
// shared temperatures with its own offset and window-open minutes, and
// its C line is read again.
func TestRepairResendConfig(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withRoom1Thermostats(t, fc.Greeting, true) }))
	fc, ts, s := r.fc, r.ts, r.s
	snap := s.cubes["keq0000100"].client.Snapshot()
	refProg := snap.Config(0x0a010a).Thermostat.WeekProgram
	own := snap.Config(copyNew).Thermostat
	var want []string
	want = append(want, "z:1e,G,01")
	for _, d := range []cube.Weekday{cube.Monday, cube.Tuesday, cube.Wednesday, cube.Thursday, cube.Friday} {
		ls, err := cube.CmdSetDayProgram(direct(copyNew), d, refProg[d])
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, cubewatch.Strings(ls)...)
	}
	temps, err := cube.CmdSetTemperatures(direct(copyNew), cube.TemperatureSettings{Comfort: 22, Eco: 15, Max: 30.5, Min: 4.5,
		Offset: own.TempOffset, WindowOpen: 5, WindowOpenMinutes: own.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, temps.String(), "c:"+copyNew.String())
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/config", "")
	if p.Action != "config" || p.Details["others"] != float64(3) || p.Details["temperatures_by"] != float64(2) || p.Details["program_by"] != float64(3) {
		t.Fatalf("preview %+v", p)
	}
	if code != 200 || out["ok"] != true {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, want)
}

// On a tie the room's order decides (RoomMajority.D9), where the repair
// refused before: room 1's other thermostats, 0a010a, its master, and
// the wall thermostat, differ in their temperatures, and copyNew gets
// 0a010a's with its own offset and window-open minutes, after the five
// days of the programme both share that differ from its own.
func TestRepairResendOnATie(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withRoom1Thermostats(t, fc.Greeting, false) }))
	fc, ts, s := r.fc, r.ts, r.s
	snap := s.cubes["keq0000100"].client.Snapshot()
	refProg := snap.Config(0x0a010a).Thermostat.WeekProgram
	own := snap.Config(copyNew).Thermostat
	want := []string{"z:1e,G,01"}
	for _, d := range []cube.Weekday{cube.Monday, cube.Tuesday, cube.Wednesday, cube.Thursday, cube.Friday} {
		ls, err := cube.CmdSetDayProgram(direct(copyNew), d, refProg[d])
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, cubewatch.Strings(ls)...)
	}
	temps, err := cube.CmdSetTemperatures(direct(copyNew), cube.TemperatureSettings{Comfort: 22, Eco: 15, Max: 30.5, Min: 4.5,
		Offset: own.TempOffset, WindowOpen: 5, WindowOpenMinutes: own.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, temps.String(), "c:"+copyNew.String())
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/config", "")
	if p.Action != "config" || p.Details["others"] != float64(2) || p.Details["temperatures_by"] != float64(1) || p.Details["program_by"] != float64(2) {
		t.Fatalf("preview %+v", p)
	}
	if code != 200 || out["ok"] != true {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, want)
}

// Without another thermostat the Cube holds a valid state for, nothing
// is re-sent and the answer says why: a device alone in its room has
// nothing to take its configuration from, nor one whose room's other
// thermostats have not reported since the Cube's restart.
func TestRepairResendRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
		withRoom1Thermostats(t, fc.Greeting, false)
		fc.Greeting = withoutValues(t, withoutValues(t, fc.Greeting, 0x0a010a), copyWall)
	}))
	fc, ts := r.fc, r.ts
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/config",
		"room 1 has no other thermostat the cube holds a valid state for to take the configuration from: its 2 others")
	nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a010d/repair/config", "room 6 has no other thermostat to take the configuration from")
	// each with its code
	checkNothing(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/config", "repair_no_valid_thermostat", `{"room": 1, "dead": 2}`)
	checkNothing(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a010d/repair/config", "repair_no_other_thermostat", `{"room": 6}`)
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
}

// A device the metadata lists in room 1 whose C line names no room is
// placed there with the placement's link half, the metadata left as it
// is; one whose C line names room 6 is moved from there. The link half
// wakes the device itself after room 1, whose group it is not in yet,
// which the preview counts.
func TestRepairPlace(t *testing.T) {
	t.Parallel()
	t.Run("from no room", func(t *testing.T) {
		r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
			listIn(t, fc.Greeting, copyContact, cube.DeviceShutterContact, "IEQ0000003", 1)
		}))
		fc, ts := r.fc, r.ts
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0d0e0f/repair/place", "")
		if p.Action != "move" || len(p.Steps) != 1 || p.Radiograms != 4 || p.Wakeups != 2 { // room 1's and the contact's own
			t.Fatalf("preview %+v", p)
		}
		if code != 200 || out["confirmation"] != "pending" {
			t.Fatalf("run: %d %v", code, out)
		}
		sameLines(t, received, sent, []string{"z:1e,G,01", "z:1e,D,0d0e0f",
			linkPartner(room1(0x0a010a), true, copyContact, cube.DeviceShutterContact),
			linkPartner(direct(copyContact), true, 0x0a010a, cube.DeviceRadiatorThermostat),
			linkPartner(direct(copyContact), true, copyWall, cube.DeviceWallThermostat),
			cube.CmdSetGroup(copyContact, 1, false).String(),
			"c:" + copyContact.String()})
	})
	t.Run("from room 6", func(t *testing.T) {
		r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyWall, 6) }))
		fc, ts := r.fc, r.ts
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		_, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/place", "")
		if code != 200 {
			t.Fatalf("run: %d %v", code, out)
		}
		sameLines(t, received, sent, []string{"z:1e,G,06",
			cube.CmdSetGroup(copyWall, 6, true).String(),
			linkPartner(cube.Target{RFAddress: 0x0a010d, RoomID: 6, Room: true}, false, copyWall, cube.DeviceWallThermostat),
			linkPartner(direct(copyWall), false, 0x0a010d, cube.DeviceRadiatorThermostat),
			"z:1e,G,01", "z:1e,D,0c0d0e",
			linkPartner(room1(0x0a010a), true, copyWall, cube.DeviceWallThermostat),
			linkPartner(direct(copyWall), true, 0x0a010a, cube.DeviceRadiatorThermostat),
			cube.CmdSetGroup(copyWall, 1, false).String(),
			"c:" + copyWall.String()})
	})
	t.Run("in its room", func(t *testing.T) {
		ts := startServer(t, repairing()).ts
		nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0a010a/repair/place", "in room 1 already")
	})
}

// listedEntry is the first entry of the metadata md that lists rf, false
// where it lists none.
func listedEntry(md *cube.Metadata, rf cube.RFAddress) (cube.DeviceMeta, bool) {
	for _, d := range md.Devices {
		if d.RFAddress == rf {
			return d, true
		}
	}
	return cube.DeviceMeta{}, false
}

// listedRoom is the room the server's metadata lists rf in, false where
// it does not list it.
func listedRoom(s *Server, rf cube.RFAddress) (uint8, bool) {
	d, ok := listedEntry(s.cubes["keq0000100"].client.Snapshot().Metadata(), rf)
	return d.RoomID, ok
}

// A device is listed where its C line has it, metadata only: moved in
// the list from room 1 to room 6; one the list does not have, in a room
// it does not have, is listed there once the room has a name, the
// device its master.
func TestRepairList(t *testing.T) {
	t.Parallel()
	t.Run("another room", func(t *testing.T) {
		rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyWall, 6) }))
		fc, ts, s := rg.fc, rg.ts, rg.s
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/list", "")
		if p.Radiograms != 0 || !p.Metadata || p.DutyCostPct != 0 {
			t.Fatalf("preview %+v", p)
		}
		if code != 200 || out["ok"] != true {
			t.Fatalf("run: %d %v", code, out)
		}
		for _, m := range received.Since(sent, cubewatch.Except('l')) {
			if m.Type != 'm' {
				t.Fatalf("sent %s", m)
			}
		}
		if room, ok := listedRoom(s, copyWall); !ok || room != 6 {
			t.Fatalf("listed in %d %v", room, ok)
		}
	})
	t.Run("a master that leaves", func(t *testing.T) {
		// The wall thermostat, room 1's master, is listed in room 6, whose
		// master is 000000: room 1's goes to its radiator thermostat,
		// room 6's to the wall thermostat (room master rule, 2026-12-08).
		rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
			withConfigRoom(t, fc.Greeting, copyWall, 6)
			withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
				for i := range md.Rooms {
					switch md.Rooms[i].ID {
					case 1:
						md.Rooms[i].RFAddress = copyWall
					case 6:
						md.Rooms[i].RFAddress = 0
					}
				}
			})
		}))
		fc, ts, s := rg.fc, rg.ts, rg.s
		before := *s.cubes["keq0000100"].client.Snapshot().Metadata()
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		if _, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/list", ""); code != 200 || out["ok"] != true {
			t.Fatalf("run: %d %v", code, out)
		}
		want := before
		want.Rooms = append([]cube.RoomMeta(nil), before.Rooms...)
		want.Devices = append([]cube.DeviceMeta(nil), before.Devices...)
		seen := 0
		for i := range want.Rooms {
			switch want.Rooms[i].ID {
			case 1:
				want.Rooms[i].RFAddress, seen = 0x0a010a, seen+1
			case 6:
				want.Rooms[i].RFAddress, seen = copyWall, seen+1
			}
		}
		if seen != 2 {
			t.Fatalf("rooms 1 and 6 not both listed: %+v", want.Rooms)
		}
		for i := range want.Devices {
			if want.Devices[i].RFAddress == copyWall {
				want.Devices[i].RoomID = 6
			}
		}
		lines, err := cube.WriteMetadataCommands(&want)
		if err != nil {
			t.Fatal(err)
		}
		var wantLines, got []string
		for _, l := range lines {
			wantLines = append(wantLines, l.String())
		}
		for _, m := range received.Since(sent, cubewatch.Except('l')) {
			got = append(got, m.String())
		}
		if strings.Join(got, "\n") != strings.Join(wantLines, "\n") {
			t.Fatalf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantLines, "\n"))
		}
	})
	t.Run("another room's master stays", func(t *testing.T) {
		// Room 1's master is its RT 0a010a by its C line, though the list
		// has it in room 6; room 6's master is 0a010d. Listing the WT, no
		// master, from room 1 in room 6 writes its entry only: both
		// masters stay.
		rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
			withConfigRoom(t, fc.Greeting, copyWall, 6)
			withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
				for i := range md.Rooms {
					switch md.Rooms[i].ID {
					case 1:
						md.Rooms[i].RFAddress = 0x0a010a
					case 6:
						md.Rooms[i].RFAddress = 0x0a010d
					}
				}
				for i := range md.Devices {
					if md.Devices[i].RFAddress == 0x0a010a {
						md.Devices[i].RoomID = 6
					}
				}
			})
		}))
		fc, ts, s := rg.fc, rg.ts, rg.s
		before := *s.cubes["keq0000100"].client.Snapshot().Metadata()
		received := cubewatch.Lines(fc)
		sent := received.Mark()
		if _, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/list", ""); code != 200 || out["ok"] != true {
			t.Fatalf("run: %d %v", code, out)
		}
		want := before
		want.Devices = append([]cube.DeviceMeta(nil), before.Devices...)
		for i := range want.Devices {
			if want.Devices[i].RFAddress == copyWall {
				want.Devices[i].RoomID = 6
			}
		}
		lines, err := cube.WriteMetadataCommands(&want)
		if err != nil {
			t.Fatal(err)
		}
		var wantLines, got []string
		for _, l := range lines {
			wantLines = append(wantLines, l.String())
		}
		for _, m := range received.Since(sent, cubewatch.Except('l')) {
			got = append(got, m.String())
		}
		if strings.Join(got, "\n") != strings.Join(wantLines, "\n") {
			t.Fatalf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantLines, "\n"))
		}
	})
	t.Run("a new room", func(t *testing.T) {
		rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyNew, 7) }))
		ts, s := rg.ts, rg.s
		const path = "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/list"
		if p := nothingOf(t, ts, path, "give room_name"); p.Details["code"] != "room_name_needed" || p.Details["room"] != float64(7) {
			t.Fatalf("without the room's name: %+v", p)
		}
		if _, code, out := runRepairOf(t, ts, path, "?room_name="+url.QueryEscape("Attic")); code != 200 {
			t.Fatalf("run: %d %v", code, out)
		}
		if room, ok := listedRoom(s, copyNew); !ok || room != 7 {
			t.Fatalf("listed in %d %v", room, ok)
		}
		for _, r := range s.cubes["keq0000100"].client.Snapshot().Metadata().Rooms {
			if r.ID == 7 && (r.Name != "Attic" || r.RFAddress != copyNew) {
				t.Fatalf("room 7: %+v", r)
			}
		}
	})
}

// A device the list lacks is listed under the name the request gives,
// else "<room name> <type> <n>", n the lowest number the names of that
// form in the room leave free, whatever their case (D185); the run
// writes exactly the Cube's metadata with the device's entry added. The
// fixture's room 1 is "Wohnzimmer", its devices 0a010a and the wall
// thermostat.
func TestRepairListNamesTheDevice(t *testing.T) {
	t.Parallel()
	const path = "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/list"
	for _, c := range []struct {
		name  string
		names map[cube.RFAddress]string // room 1's devices renamed
		query string
		want  string
	}{
		{"the default", nil, "", "Wohnzimmer radiator thermostat 1"},
		{"a taken n", map[cube.RFAddress]string{0x0a010a: "wohnzimmer Radiator Thermostat 1", copyWall: "Wohnzimmer radiator thermostat 3"}, "",
			"Wohnzimmer radiator thermostat 2"},
		{"another type's name takes no n", map[cube.RFAddress]string{copyWall: "Wohnzimmer wall thermostat 1"}, "", "Wohnzimmer radiator thermostat 1"},
		{"a given name", nil, "?name=" + url.QueryEscape(" Sofa side "), "Sofa side"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
				withConfigRoom(t, fc.Greeting, copyNew, 1)
				withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
					for i := range md.Devices {
						if n, ok := c.names[md.Devices[i].RFAddress]; ok {
							md.Devices[i].Name = n
						}
					}
				})
			}))
			fc, ts, s := r.fc, r.ts, r.s
			before := *s.cubes["keq0000100"].client.Snapshot().Metadata()
			received := cubewatch.Lines(fc)
			sent := received.Mark()
			p, code, out := runRepairOf(t, ts, path, c.query)
			if p.Details["name"] != c.want || p.Details["room_name"] != "Wohnzimmer" || p.Details["type"] != "radiator_thermostat" || p.Details["listed"] != false {
				t.Fatalf("the preview's details %v", p.Details)
			}
			if code != 200 || out["ok"] != true {
				t.Fatalf("run: %d %v", code, out)
			}
			want := before
			want.Devices = append(append([]cube.DeviceMeta(nil), before.Devices...),
				cube.DeviceMeta{Type: cube.DeviceRadiatorThermostat, RFAddress: copyNew, Serial: "TEQ0000001", Name: c.want, RoomID: 1})
			lines, err := cube.WriteMetadataCommands(&want)
			if err != nil {
				t.Fatal(err)
			}
			var wantLines, got []string
			for _, l := range lines {
				wantLines = append(wantLines, l.String())
			}
			for _, m := range received.Since(sent, cubewatch.Except('l')) {
				got = append(got, m.String())
			}
			if strings.Join(got, "\n") != strings.Join(wantLines, "\n") {
				t.Fatalf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantLines, "\n"))
			}
		})
	}
	t.Run("a name too long", func(t *testing.T) {
		ts := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyNew, 1) })).ts
		if code, body := callAPI(t, ts, "GET", path+"?name="+strings.Repeat("x", 33), "", ""); code != http.StatusBadRequest {
			t.Fatalf("GET: %d %s", code, body)
		}
	})
	t.Run("a new room's name too long, dropped", func(t *testing.T) {
		ts := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyNew, 7) })).ts
		code, p, body := previewOf(t, ts, path+"?room_name="+url.QueryEscape("Wohnzimmer im Erdgeschoss"))
		if code != 200 || p.Details["name"] != "radiator thermostat 1" || p.Details["room_name"] != "Wohnzimmer im Erdgeschoss" {
			t.Fatalf("GET: %d %s", code, body)
		}
	})
}

// The default name's rules (D185, D201): the lowest free n, a name of
// that form whatever its case; where the whole would pass 32 bytes,
// with a room's name of umlauts or a two-digit n, the room's name
// dropped, "<type> <n>", n the lowest free in that form.
func TestDefaultDeviceName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		room  string
		typ   cube.DeviceType
		taken []string
		want  string
	}{
		{"Bath", cube.DeviceWallThermostat, nil, "Bath wall thermostat 1"},
		{"Bath", cube.DeviceShutterContact, []string{"Bath window contact 2", "BATH WINDOW CONTACT 1", "Bath window contact 04"}, "Bath window contact 3"},
		{"Bath", cube.DeviceEcoSwitch, []string{"Bath eco button", "Bath eco button x", "Bath eco button -1", "Bath eco button 0"}, "Bath eco button 1"},
		{"Bath", cube.DeviceRadiatorThermostatPlus, nil, "Bath radiator thermostat plus 1"},
		{"Wohnzimmer", cube.DeviceRadiatorThermostat, nil, "Wohnzimmer radiator thermostat 1"},
		{"Wohnzimmer Süd", cube.DeviceShutterContact, nil, "Wohnzimmer Süd window contact 1"}, // 32 bytes
		{"Wohnzimmer Süd", cube.DeviceRadiatorThermostat, nil, "radiator thermostat 1"},
		{"aÄÄÄÄÄÄ", cube.DeviceRadiatorThermostat, nil, "radiator thermostat 1"},
		{"Attic over the garage", cube.DeviceRadiatorThermostat, []string{"Attic over radiator thermostat 1", "radiator thermostat 1"},
			"radiator thermostat 2"},
		{"Wohnzimmer", cube.DeviceRadiatorThermostat, []string{"Wohnzimmer radiator thermostat 1", "Wohnzimmer radiator thermostat 2",
			"Wohnzimmer radiator thermostat 3", "Wohnzimmer radiator thermostat 4", "Wohnzimmer radiator thermostat 5",
			"Wohnzimmer radiator thermostat 6", "Wohnzimmer radiator thermostat 7", "Wohnzimmer radiator thermostat 8",
			"Wohnzimmer radiator thermostat 9"}, "radiator thermostat 1"},
		{"", cube.DeviceWallThermostat, []string{"wall thermostat 1"}, "wall thermostat 2"},
		{" ", cube.DeviceEcoSwitch, nil, "eco button 1"},
	} {
		got := defaultDeviceName(c.room, c.typ, c.taken)
		if got != c.want || len(got) > maxNameBytes || checkName(got) != nil {
			t.Errorf("%q %s %v: %q (%d bytes), want %q", c.room, c.typ, c.taken, got, len(got), c.want)
		}
	}
}

// A room whose metadata names a device of another room as its master
// gets its wall thermostat as master, metadata only; a valid master is
// left alone.
func TestRepairMaster(t *testing.T) {
	t.Parallel()
	rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withRoomMaster(t, fc.Greeting, 1, 0x0a010d) }))
	fc, ts, s := rg.fc, rg.ts, rg.s
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, ts, "/api/v1/cubes/KEQ0000100/rooms/1/repair/master", "")
	if p.Details["new_master"] != copyWall.String() || p.Radiograms != 0 || !p.Metadata {
		t.Fatalf("preview %+v", p)
	}
	if code != 200 {
		t.Fatalf("run: %d %v", code, out)
	}
	for _, m := range received.Since(sent, cubewatch.Except('l')) {
		if m.Type != 'm' {
			t.Fatalf("sent %s", m)
		}
	}
	for _, r := range s.cubes["keq0000100"].client.Snapshot().Metadata().Rooms {
		if r.ID == 1 && r.RFAddress != copyWall {
			t.Fatalf("room 1's master %s", r.RFAddress)
		}
	}
	nothingOf(t, ts, "/api/v1/cubes/KEQ0000100/rooms/1/repair/master", "a thermostat of the room already")
}

// A room with no RT or WT, by its C lines and the room list alike, that
// names a stale master gets 000000 (AP FakeGroup v1.2, Block 7): room 7,
// empty, names room 1's radiator thermostat, as a room a move emptied
// before Block 6 kept it. The run writes the room list alone; then the
// room has nothing to name.
func TestRepairMasterOfAnEmptyRoom(t *testing.T) {
	t.Parallel()
	rg := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
		withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
			md.Rooms = append(md.Rooms, cube.RoomMeta{ID: 7, Name: "Empty", RFAddress: 0x0a010a})
		})
	}))
	fc, ts, s := rg.fc, rg.ts, rg.s
	const path = "/api/v1/cubes/KEQ0000100/rooms/7/repair/master"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, ts, path, "")
	if p.Details["master"] != "0a010a" || p.Details["new_master"] != "000000" || p.Radiograms != 0 || !p.Metadata {
		t.Fatalf("preview %+v", p)
	}
	if code != 200 {
		t.Fatalf("run: %d %v", code, out)
	}
	got := received.Since(sent, cubewatch.Except('l'))
	if len(got) == 0 {
		t.Fatal("nothing sent")
	}
	for _, m := range got {
		if m.Type != 'm' {
			t.Fatalf("sent %s", m)
		}
	}
	for _, r := range s.cubes["keq0000100"].client.Snapshot().Metadata().Rooms {
		if r.ID == 7 && r.RFAddress != 0 {
			t.Fatalf("room 7's master %s", r.RFAddress)
		}
	}
	nothingOf(t, ts, path, "room 7 has no thermostat to name as its master")
}

// Every preview sends nothing to the Cube, whichever repair.
func TestRepairPreviewsSendNothing(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) {
		withContactInRoom1(t, fc.Greeting)
		withErrorFlag(t, fc.Greeting, 0x0a010a, 0x03)
		withRoomMaster(t, fc.Greeting, 1, 0x0a010d)
		withConfigRoom(t, fc.Greeting, copyNew, 1)
	}))
	fc, ts := r.fc, r.ts
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	const base = "/api/v1/cubes/KEQ0000100"
	for _, path := range []string{"/repair/reset", "/rooms/1/repair/reset", "/rooms/1/repair/master", "/rooms/1/repair/relink",
		"/rooms/1/repair/unlink-relink", "/devices/0a0b0c/repair/config", "/devices/0a0b0c/repair/place", "/devices/0a0b0c/repair/list"} {
		if code, _, body := previewOf(t, ts, base+path); code >= 500 {
			t.Fatalf("GET %s: %d %s", path, code, body)
		}
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("the previews sent %v", cubewatch.Strings(got))
	}
}

// A role without repair is refused every repair, its preview included,
// and the wakeups (AP ClockWakeup v1.1, Block 2), and sends nothing; one
// with repair alone is let through, but for "unlink all and re-link",
// which needs structure as well, and sends the wakeups' lines alone:
// a repair's run is refused for its plan.
func TestRepairNeedsRepair(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	fc, ts, s := rg.fc, rg.ts, rg.s
	st := s.opts.Store
	st.AddRole(t.Context(), store.Role{Key: "builder", Capabilities: []string{"read", "configure", "structure", "pair"}}, 0)
	st.AddRole(t.Context(), store.Role{Key: "fixer", Capabilities: []string{"read", "repair"}}, 0)
	builder := userToken(t, st, "builder", "builder")
	fixer := userToken(t, st, "fixer", "fixer")
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	var woken []string // the fixer's wakeups, of fillRoute's room 6 and device 0a010d
	wakeups := 0
	for _, r := range registeredRoutes(t) {
		if r.capability != "repair" {
			continue
		}
		code, text := callAPI(t, ts, r.method, fillRoute(r.path)+"?plan=0", builder, "")
		if code != http.StatusForbidden || errorOf(text) != `capability "repair" required` {
			t.Errorf("builder: %s %s: %d %s", r.method, r.path, code, text)
		}
		if got := received.Since(sent, cubewatch.Except('l')); !slices.Equal(cubewatch.Strings(got), woken) {
			t.Fatalf("builder: %s %s sent %v", r.method, r.path, cubewatch.Strings(got))
		}
		code, text = callAPI(t, ts, r.method, fillRoute(r.path)+"?plan=0", fixer, "")
		needsStructure := strings.HasSuffix(r.path, "/unlink-relink")
		if refused := code == http.StatusForbidden; refused != needsStructure ||
			needsStructure && errorOf(text) != `capability "structure" required` {
			t.Errorf("fixer: %s %s: %d %s", r.method, r.path, code, text)
		}
		switch r.path {
		case "/api/v1/cubes/{sn}/rooms/{id}/wakeup":
			woken, wakeups = append(woken, "z:1e,G,06"), wakeups+1
		case "/api/v1/cubes/{sn}/devices/{rf}/wakeup":
			woken, wakeups = append(woken, "z:1e,D,0a010d"), wakeups+1
		}
	}
	if wakeups != 2 {
		t.Fatalf("%d wakeups under repair, want a room's and a device's", wakeups)
	}
	if got := received.Since(sent, cubewatch.Except('l')); !slices.Equal(cubewatch.Strings(got), woken) {
		t.Fatalf("sent %v, want %v", cubewatch.Strings(got), woken)
	}
}

// "Unlink all and re-link" removes every link of room 1, one command per
// member with the 0x21s of a move's unlink half and no 0x23, then sends
// the re-link of every member; its preview says it has not yet run on
// hardware, and its run sends exactly the lines it showed.
func TestRepairUnlinkRelink(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { withContactInRoom1(t, fc.Greeting) }))
	fc, ts := r.fc, r.ts
	const path = "/api/v1/cubes/KEQ0000100/rooms/1/repair/unlink-relink"
	received := cubewatch.Lines(fc)
	sent := received.Mark()
	code, p, body := previewOf(t, ts, path)
	if code != 200 || p.Action != "unlink_relink" || !p.Untested || len(p.Notes) != 1 || len(p.Steps) != 6 {
		t.Fatalf("preview: %d %s", code, body)
	}
	// 11 radiograms out, 14 in; six with the room flag to a room of three.
	if p.Radiograms != 25 || p.Held != 12 || p.Wakeups != 6 || p.Refused != "" {
		t.Fatalf("preview's cost: %s", body)
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("the preview sent %v", cubewatch.Strings(got))
	}
	code, out := do(t, ts, "POST", path+"?plan="+p.Plan, "")
	if code != 200 || out["ok"] != true || out["confirmation"] != "pending" {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, append(relinkLines(false), relinkLines(true)...))
}

// The repair re-sends what the report of members that differ names
// (RoomMajority.D9): room 1's 0a010a, its master, and the wall
// thermostat differ in their temperatures, a tie the master's decides,
// so the report finds the wall thermostat's; its repair sends it
// 0a010a's. 0a010a's repair takes the wall thermostat's, as with one
// other thermostat the repair copies that one from either side
// (SetpointModes, D6-B); each preview names the one it copies from.
func TestRepairResendNamesWhatTheReportNames(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing())
	snap := r.rt.client.Snapshot()
	var found []string
	mismatches, _ := findMismatches(snap, snap.Metadata(), view.NewHidden(nil, snap.Metadata(), false), nil)
	for _, m := range mismatches {
		if m.Room == 1 && (m.Finding == view.MismatchTemperatures || m.Finding == view.MismatchProgramme) {
			found = append(found, m.Finding+" "+m.Device)
		}
	}
	if !slices.Equal(found, []string{"temperatures 0c0d0e"}) {
		t.Fatalf("the report of room 1: %v", found)
	}
	w := snap.Config(copyWall).Wall
	rad := snap.Config(0x0a010a).Thermostat
	for _, c := range []struct {
		path     string
		source   cube.RFAddress
		settings cube.TemperatureSettings
		to       cube.RFAddress
	}{
		{"0c0d0e", 0x0a010a, cube.TemperatureSettings{Comfort: 22, Eco: 15, Max: 30.5, Min: 4.5,
			Offset: w.TempOffset, WindowOpen: 5, WindowOpenMinutes: cubeio.RoomRadiator(snap, 1, copyWall).WindowOpenMins}, copyWall},
		{"0a010a", copyWall, cube.TemperatureSettings{Comfort: w.ComfortTemp, Eco: w.EcoTemp, Max: w.MaxSetpoint, Min: w.MinSetpoint,
			Offset: rad.TempOffset, WindowOpen: w.WindowOpenTemp, WindowOpenMinutes: rad.WindowOpenMins}, 0x0a010a},
	} {
		code, p, body := previewOf(t, r.ts, "/api/v1/cubes/KEQ0000100/devices/"+c.path+"/repair/config")
		temps, err := cube.CmdSetTemperatures(direct(c.to), c.settings)
		if err != nil {
			t.Fatal(err)
		}
		if code != 200 || len(p.Steps) != 1 || !slices.Equal(p.Steps[0].Lines, []string{temps.String()}) || p.Details["source"] != c.source.String() ||
			p.Details["others"] != float64(1) || p.Details["thermostats"] != float64(1) || p.Details["temperatures_by"] != float64(1) {
			t.Fatalf("%s's repair: %d %s", c.path, code, body)
		}
	}
}

// With two thermostats, a repair is refused while a configuration write
// to the room is still on its way, its preview and its run, so that both
// directions cannot be run and swap the two: after one repair's run, the
// other's and its own; and while a week programme written to the room is
// pending.
func TestRepairResendRefusedWhilePending(t *testing.T) {
	t.Parallel()
	const (
		a = "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/config"
		b = "/api/v1/cubes/KEQ0000100/devices/0a010a/repair/config"
	)
	t.Run("after a repair", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, repairing(), quiet())
		release := r.fc.HoldApply() // the C lines lag, as on hardware
		t.Cleanup(release)
		code, before, body := previewOf(t, r.ts, b)
		if code != 200 || before.Plan == "" {
			t.Fatalf("preview before: %d %s", code, body)
		}
		if _, code, out := runRepairOf(t, r.ts, a, ""); code != 200 || out["ok"] != true {
			t.Fatalf("the first run: %d %v", code, out)
		}
		checkNothing(t, r.ts, b, "repair_config_pending", `{"room": 1}`)
		checkNothing(t, r.ts, a, "repair_config_pending", `{"room": 1}`)
		status, answer := sendWith(t, r.ts, "POST", b+"?plan="+before.Plan, "", nil)
		if got := refusalIn(t, answer); status != http.StatusConflict || got.Code != "repair_config_pending" {
			t.Fatalf("the other's run: %d %s", status, answer)
		}
	})
	t.Run("a room write", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, repairing(), quiet())
		release := r.fc.HoldApply()
		t.Cleanup(release)
		status, answer := sendWith(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1/program", `{"monday": [{"until": "24:00", "temp": 20}]}`, nil)
		if status != http.StatusOK {
			t.Fatalf("the programme's write: %d %s", status, answer)
		}
		checkNothing(t, r.ts, b, "repair_config_pending", `{"room": 1}`)
		checkNothing(t, r.ts, a, "repair_config_pending", `{"room": 1}`)
	})
	t.Run("two that agree", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, repairing(), quiet(), withFake(func(fc *fakecube.Server) {
			withConfigRoom(t, fc.Greeting, copyWall, 0)
			for i, g := range fc.Greeting {
				if g.Type == 'C' && strings.HasPrefix(g.Data, copyNew2.String()+",") {
					fc.Greeting[i] = configLine(rawConfig(t, fc.Greeting, 0x0a010a), copyNew2, 1, "TEQ0000004")
				}
			}
			listIn(t, fc.Greeting, copyNew2, cube.DeviceRadiatorThermostat, "TEQ0000004", 1)
		}))
		release := r.fc.HoldApply()
		t.Cleanup(release)
		status, answer := sendWith(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1/program", `{"monday": [{"until": "24:00", "temp": 20}]}`, nil)
		if status != http.StatusOK {
			t.Fatalf("the programme's write: %d %s", status, answer)
		}
		checkNothing(t, r.ts, b, "repair_config_same", `{"device": "0a010a", "room": 1, "thermostats": 1}`)
	})
}

// What writes to the room's thermostats holds the lock of the
// configuration writes while it sends: the run of a repair that copies one
// thermostat's configuration, and the copy of a room's settings to a
// device put into it.
func TestConfigWritersHoldTheLock(t *testing.T) {
	t.Parallel()
	const repair = "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/config"
	for name, c := range map[string]struct{ method, path, body string }{
		"a repair's run": {"POST", repair, ""},
		"a copy":         {"PUT", "/api/v1/cubes/KEQ0000100/devices/0a0b0c", `{"room_id": 1}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var gate testkit.Gate
			r := startServer(t, repairing(), quiet(), withFake(func(fc *fakecube.Server) { holdTemperatures(fc, &gate) }))
			path := c.path
			if c.method == "POST" {
				code, p, body := previewOf(t, r.ts, path)
				if code != 200 || p.Plan == "" {
					t.Fatalf("preview: %d %s", code, body)
				}
				path += "?plan=" + p.Plan
			}
			release := gate.Hold()
			t.Cleanup(release)
			done := inBackground(r, c.method, path, c.body)
			gate.Held(t, "the 0x11 at the fake Cube")
			select {
			case r.rt.configs <- struct{}{}:
				<-r.rt.configs
				t.Fatal("the lock of the configuration writes is not held")
			default:
			}
			release()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A repair run while another writer sends, the other direction's repair or
// a week programme's write, waits for it and is built again under the
// lock, so that it finds the writer's values on their way and is refused,
// although its plan was previewed before them: as pending in a room of
// two thermostats, as changed in a room of three, where what it would send
// is another with the programme written.
func TestRepairResendBuiltAgainUnderTheLock(t *testing.T) {
	t.Parallel()
	const (
		base = "/api/v1/cubes/KEQ0000100"
		a    = base + "/devices/0c0d0e/repair/config"
		b    = base + "/devices/0a010a/repair/config"
		day  = `{"monday": [{"until": "24:00", "temp": 20}]}`
	)
	for name, c := range map[string]struct {
		method, path, body string
		three              bool // copyNew, another programme and temperatures, in room 1 too, and repaired
		want               string
	}{
		"the other direction":     {method: "POST", path: a, want: "repair_config_pending"},
		"a room programme":        {method: "PUT", path: base + "/rooms/1/program", body: day, want: "repair_config_pending"},
		"a device programme":      {method: "PUT", path: base + "/devices/0c0d0e/program", body: day, want: "repair_config_pending"},
		"a programme among three": {method: "PUT", path: base + "/rooms/1/program", body: day, three: true, want: "repair_changed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var gate testkit.Gate
			repaired, rf := b, "0a010a"
			if c.three {
				repaired, rf = base+"/devices/0a0b0c/repair/config", "0a0b0c"
			}
			r := startServer(t, repairing(), quiet(), withFake(func(fc *fakecube.Server) {
				holdRadiograms(fc, &gate)
				if c.three {
					withRoom1Thermostats(t, fc.Greeting, false)
				}
			}))
			release := r.fc.HoldApply() // the C lines lag, as on hardware
			t.Cleanup(release)
			path := c.path
			if c.method == "POST" {
				_, p, _ := previewOf(t, r.ts, path)
				path += "?plan=" + p.Plan
			}
			code, earlier, body := previewOf(t, r.ts, repaired)
			if code != 200 || earlier.Plan == "" {
				t.Fatalf("preview before: %d %s", code, body)
			}
			let := gate.Hold()
			t.Cleanup(let)
			first := inBackground(r, c.method, path, c.body)
			gate.Held(t, "the first writer's radiogram at the fake Cube")

			req := httptest.NewRequest("POST", repaired+"?plan="+earlier.Plan, nil)
			req.SetPathValue("sn", "KEQ0000100")
			req.SetPathValue("rf", rf)
			built, second := make(chan struct{}, 2), make(chan error, 1)
			go func() {
				second <- r.s.runRepair(httptest.NewRecorder(), req, r.rt, func(q *http.Request, rt *runtime) (*repairAction, error) {
					a, err := r.s.buildResend(q, rt)
					built <- struct{}{}
					return a, err
				})
			}()
			<-built // built once, before anything of the first writer is recorded
			let()
			if err := <-first; err != nil {
				t.Fatal(err)
			}
			err := <-second
			if code, _ := codeOf(err); code != c.want {
				t.Fatalf("the run previewed before: %v, want %s", err, c.want)
			}
		})
	}
}

// inBackground sends a request and reports on the channel it returns how
// it went: nil for a 200.
func inBackground(r *rig, method, path, body string) <-chan error {
	done := make(chan error, 1)
	go func() {
		resp, text, err := testkit.TryRequest(r.ts.URL, method, path, "", body)
		if err == nil && resp.StatusCode != http.StatusOK {
			err = fmt.Errorf("%s %s answered %d %s", method, path, resp.StatusCode, text)
		}
		done <- err
	}()
	return done
}

// holdRadiograms has the fake Cube answer each s: line once gate is open.
func holdRadiograms(fc *fakecube.Server, gate *testkit.Gate) {
	fc.DiscardIf = func(m cube.Message) bool {
		if m.Type == 's' {
			gate.Pass()
		}
		return false
	}
}

// holdTemperatures is holdRadiograms for the 0x11 alone, which neither a
// move nor its links send.
func holdTemperatures(fc *fakecube.Server, gate *testkit.Gate) {
	fc.DiscardIf = func(m cube.Message) bool {
		if c, err := cube.ParseRadioCommand(m.Data); m.Type == 's' && err == nil && c.Command == cube.RFSetTemperatures {
			gate.Pass()
		}
		return false
	}
}

// mondayDiffers gives the wall thermostat another Monday than 0a010a's,
// and returns its C line as copyGreeting has it, with 0a010a's.
func mondayDiffers(t *testing.T, greeting []cube.Message) cube.Message {
	t.Helper()
	raw := rawConfig(t, greeting, copyWall)
	was := configLine(raw, copyWall, raw[5], string(raw[8:18]))
	other := append([]byte(nil), raw...)
	const day = 2 * cube.DaySlots                                                 // one day's bytes, Saturday first
	copy(other[22+2*day:22+3*day], rawConfig(t, greeting, 0x0a010d)[0x1d+2*day:]) // Monday
	for i, g := range greeting {
		if g.Type == 'C' && strings.HasPrefix(g.Data, copyWall.String()+",") {
			greeting[i] = configLine(other, copyWall, raw[5], string(raw[8:18]))
		}
	}
	return was
}

// A repair records what it sent: with the days taken and the temperatures
// not yet, its follow-up goes on, so that the other direction stays
// refused, and a configuration write builds on the temperatures sent.
func TestRepairResendHalfTaken(t *testing.T) {
	t.Parallel()
	const (
		base = "/api/v1/cubes/KEQ0000100"
		a    = base + "/devices/0c0d0e/repair/config"
		b    = base + "/devices/0a010a/repair/config"
	)
	var taken cube.Message
	r := startServer(t, repairing(), quiet(),
		editOptions(func(o *Options) { o.FollowUpDelays = slices.Repeat([]time.Duration{50 * time.Millisecond}, 1200) }),
		withFake(func(fc *fakecube.Server) { taken = mondayDiffers(t, fc.Greeting) }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	snap := r.rt.client.Snapshot()
	if slices.Equal(snap.Config(copyWall).Wall.WeekProgram[cube.Monday], snap.Config(0x0a010a).Thermostat.WeekProgram[cube.Monday]) {
		t.Fatal("the fixture's Mondays are the same")
	}
	p, code, out := runRepairOf(t, r.ts, a, "")
	if code != 200 || out["ok"] != true || !reflect.DeepEqual(p.Details["days"], []any{"monday"}) {
		t.Fatalf("the run: %d %v of %v", code, out, p.Details)
	}
	r.fc.SetConfig(taken)
	testkit.Eventually(t, "the Monday taken in the C line", func() bool {
		s := r.rt.client.Snapshot()
		return slices.Equal(s.Config(copyWall).Wall.WeekProgram[cube.Monday], s.Config(0x0a010a).Thermostat.WeekProgram[cube.Monday])
	})
	step := func() (int, bool) {
		r.rt.follow.mu.Lock()
		defer r.rt.follow.mu.Unlock()
		if d := r.rt.follow.devices[copyWall]; d != nil {
			return d.step, true
		}
		return 0, false
	}
	at, _ := step()
	testkit.Eventually(t, "a re-read that saw it", func() bool {
		s, followed := step()
		return !followed || s > at+1
	})
	var prog map[string]any
	getJSON(t, r.ts, "", base+"/rooms/1/program", &prog) // the day taken is no longer pending
	if prog["pending"] != false {
		t.Fatalf("the programme: %v", prog)
	}
	checkNothing(t, r.ts, b, "repair_config_pending", `{"room": 1}`)

	received := cubewatch.Lines(r.fc)
	mark := received.Mark()
	if status, answer := sendWith(t, r.ts, "PUT", base+"/devices/0c0d0e/config", `{"comfort_temp": 23}`, nil); status != http.StatusOK {
		t.Fatalf("the configuration's write: %d %s", status, answer)
	}
	eco := sentEco(t, received, mark)
	if want := []float64{snap.Config(0x0a010a).Thermostat.EcoTemp}; !slices.Equal(eco, want) || snap.Config(copyWall).Wall.EcoTemp == want[0] {
		t.Fatalf("the write after it sends eco %v, want the repair's %v", eco, want)
	}
}

// In a room of three thermostats a repair does not wait: after a week
// programme written to the room, as Make them match writes it, the C lines
// lag, and the odd thermostat's repair is built over the day on its way,
// not over what most of the room had before.
func TestRepairResendAmongThreeKeepsThePendingDay(t *testing.T) {
	t.Parallel()
	const (
		base = "/api/v1/cubes/KEQ0000100"
		odd  = base + "/devices/0a0b0c/repair/config"
	)
	r := startServer(t, repairing(), quiet(),
		withFake(func(fc *fakecube.Server) { withRoom1Thermostats(t, fc.Greeting, false) }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	code, p, body := previewOf(t, r.ts, odd)
	if code != 200 || p.Plan == "" || p.Details["others"] != float64(2) || p.Details["source"] != nil ||
		!slices.Contains(p.Details["days"].([]any), any("monday")) {
		t.Fatalf("preview before: %d %s", code, body)
	}
	if status, answer := sendWith(t, r.ts, "PUT", base+"/rooms/1/program", `{"monday": [{"until": "24:00", "temp": 20}]}`, nil); status != http.StatusOK {
		t.Fatalf("the programme's write: %d %s", status, answer)
	}
	code, after, body := previewOf(t, r.ts, odd)
	if code != 200 || after.Plan == "" || after.Plan == p.Plan || slices.Contains(after.Details["days"].([]any), any("monday")) {
		t.Fatalf("preview after the write: %d %s", code, body)
	}
}

// A step of a repair the Cube discards in part records the lines it took
// alone: the days are followed, and a configuration write after it builds
// on the thermostat's own temperatures, not on those discarded.
func TestRepairResendPartlyDiscarded(t *testing.T) {
	t.Parallel()
	const (
		base = "/api/v1/cubes/KEQ0000100"
		a    = base + "/devices/0c0d0e/repair/config"
		b    = base + "/devices/0a010a/repair/config"
	)
	var discard atomic.Bool
	r := startServer(t, repairing(), quiet(), withFake(func(fc *fakecube.Server) {
		mondayDiffers(t, fc.Greeting)
		fc.DiscardIf = func(m cube.Message) bool {
			c, err := cube.ParseRadioCommand(m.Data)
			return discard.Load() && m.Type == 's' && err == nil && c.Command == cube.RFSetTemperatures
		}
	}))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	own := r.rt.client.Snapshot().Config(copyWall).Wall.EcoTemp
	discard.Store(true)
	_, code, out := runRepairOf(t, r.ts, a, "")
	discard.Store(false)
	if code == 200 || !reflect.DeepEqual(out["code"], "repair_stopped") {
		t.Fatalf("the run: %d %v", code, out)
	}
	checkNothing(t, r.ts, b, "repair_config_pending", `{"room": 1}`)
	received := cubewatch.Lines(r.fc)
	mark := received.Mark()
	if status, answer := sendWith(t, r.ts, "PUT", base+"/devices/0c0d0e/config", `{"comfort_temp": 23}`, nil); status != http.StatusOK {
		t.Fatalf("the configuration's write: %d %s", status, answer)
	}
	if eco := sentEco(t, received, mark); !slices.Equal(eco, []float64{own}) {
		t.Fatalf("the write after it sends eco %v, want the thermostat's own %v", eco, own)
	}
}

// sentEco lists the eco temperature of each 0x11 the fake Cube received
// since from.
func sentEco(t *testing.T, received *testkit.Watch[cube.Message], from testkit.Cursor) []float64 {
	t.Helper()
	var eco []float64
	for _, m := range received.Since(from, cubewatch.Type('s')) {
		if c, err := cube.ParseRadioCommand(m.Data); err == nil && c.Command == cube.RFSetTemperatures {
			temps, err := c.Temperatures()
			if err != nil {
				t.Fatal(err)
			}
			eco = append(eco, temps.Eco)
		}
	}
	return eco
}

// A repair's preview names the thermostats of the room that did not show
// the last write by the follow-up's last re-read, when the refusal of a
// write on its way no longer holds.
func TestRepairResendNamesTheUnconfirmed(t *testing.T) {
	t.Parallel()
	const (
		a = "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/config"
		b = "/api/v1/cubes/KEQ0000100/devices/0a010a/repair/config"
	)
	r := startServer(t, repairing(), quiet(),
		editOptions(func(o *Options) { o.FollowUpDelays = []time.Duration{20 * time.Millisecond, 20 * time.Millisecond} }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	_, earlier, _ := previewOf(t, r.ts, b)
	p, code, out := runRepairOf(t, r.ts, a, "")
	if code != 200 || out["ok"] != true || p.Details["unconfirmed"] != nil || earlier.Plan == "" {
		t.Fatalf("the run: %d %v of %v", code, out, p.Details)
	}
	var warned repairPlan
	testkit.Eventually(t, "the other direction's preview naming the unconfirmed", func() bool {
		_, warned, _ = previewOf(t, r.ts, b)
		return warned.Plan != "" && reflect.DeepEqual(warned.Details["unconfirmed"], []any{"0c0d0e"})
	})
	// The plan previewed without the warning no longer runs; the one with
	// it does, though both send the same.
	if !reflect.DeepEqual(warned.Steps, earlier.Steps) || warned.Plan == earlier.Plan {
		t.Fatalf("the plan with the warning %s %v, without %s %v", warned.Plan, warned.Steps, earlier.Plan, earlier.Steps)
	}
	status, answer := sendWith(t, r.ts, "POST", b+"?plan="+earlier.Plan, "", nil)
	if got := refusalIn(t, answer); status != http.StatusConflict || got.Code != "repair_changed" {
		t.Fatalf("the run previewed without the warning: %d %s", status, answer)
	}
	if code, out := do(t, r.ts, "POST", b+"?plan="+warned.Plan, ""); code != 200 || out["ok"] != true {
		t.Fatalf("the run previewed with it: %d %v", code, out)
	}
}

// A room's programme names the days on which the thermostats the Cube
// holds a valid state for differ, a written one counted as written; one
// that has not reported does not count, and a device's programme names
// none.
func TestRoomProgramDifferingDays(t *testing.T) {
	t.Parallel()
	const base = "/api/v1/cubes/KEQ0000100"
	r := startServer(t, repairing(), quiet(), withFake(func(fc *fakecube.Server) {
		mondayDiffers(t, fc.Greeting)
		withRoom1Thermostats(t, fc.Greeting, false) // the new device, another programme
		copy(fc.Greeting, outOfDate(t, fc.Greeting, copyNew))
	}))
	get := func(path string) map[string]any {
		var out map[string]any
		getJSON(t, r.ts, "", base+path, &out)
		return out
	}
	room := get("/rooms/1/program")
	if !reflect.DeepEqual(room["differing_days"], []any{"monday"}) || room["program_consistent"] != false {
		t.Fatalf("the room's programme: differing %v, consistent %v", room["differing_days"], room["program_consistent"])
	}
	if d := get("/devices/0c0d0e/program"); d["differing_days"] != nil {
		t.Fatalf("a device's programme names %v", d["differing_days"])
	}
	release := r.fc.HoldApply()
	t.Cleanup(release)
	if status, answer := sendWith(t, r.ts, "PUT", base+"/rooms/1/program", `{"monday": [{"until": "24:00", "temp": 20}]}`, nil); status != http.StatusOK {
		t.Fatalf("the write: %d %s", status, answer)
	}
	if got := get("/rooms/1/program")["differing_days"]; !reflect.DeepEqual(got, []any{}) {
		t.Fatalf("after the write: differing %v", got)
	}
}

// A configuration's repair clears the warning as soon as the devices
// agree, while the follow-up still follows the device and the structure
// change holds its room; while the device has not taken it, the warning
// stays (AP SetpointModes v1.0, Block 4).
func TestRepairResendClearsTheWarning(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		taken bool
		want  int
	}{{"taken", true, 0}, {"not taken", false, 1}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, repairing(), withFake(func(fc *fakecube.Server) { fc.Apply = true }))
			if !c.taken {
				t.Cleanup(r.fc.HoldApply())
			}
			warned := func() int {
				return len(r.rt.mismatchesOf(func(m view.Mismatch) bool {
					return m.Finding == view.MismatchTemperatures && m.Device == copyWall.String()
				}))
			}
			if n := warned(); n != 1 {
				t.Fatalf("%d warnings before the repair", n)
			}
			_, code, out := runRepairOf(t, r.ts, "/api/v1/cubes/KEQ0000100/devices/0c0d0e/repair/config", "")
			if code != 200 || out["ok"] != true {
				t.Fatalf("run: %d %v", code, out)
			}
			if !r.rt.followedRooms(r.rt.client.Snapshot())[1] {
				t.Fatal("room 1 not followed: the check is not one within the follow-up")
			}
			if n := warned(); n != c.want {
				t.Fatalf("%d warnings after the repair, want %d", n, c.want)
			}
		})
	}
}

// followedShortly is a server whose follow-ups end soon.
func followedShortly() startOpt {
	return editOptions(func(o *Options) {
		o.PollInterval, o.FollowUpDelays, o.FollowUpReconnectGap = 50*time.Millisecond, shortFollow, time.Hour
	})
}

// waitFollowEnded waits until no device is followed.
func waitFollowEnded(t *testing.T, r *rig) {
	t.Helper()
	testkit.Eventually(t, "the follow-ups over", func() bool {
		r.rt.follow.mu.Lock()
		defer r.rt.follow.mu.Unlock()
		return len(r.rt.follow.devices) == 0
	})
}

// A change not confirmed is left out of a repair only until a newer write:
// that one is followed, and the repair is built over it.
func TestRepairResendKeepsAWriteAfterAnUnconfirmedOne(t *testing.T) {
	t.Parallel()
	r := startResend(t, followedShortly(), withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	deaf := []cube.RFAddress{0x0a010a, copyWall, copyNew, copyNew2}
	for _, rf := range deaf {
		r.fc.SetDeaf(rf, true)
	}
	putOnTheWay(t, r, "/rooms/1/program", mondayBody)
	waitUnconfirmed(t, r.ts, "not_confirmed")
	waitFollowEnded(t, r)
	for _, rf := range deaf {
		r.fc.SetDeaf(rf, false)
	}
	r.rt.follow.mu.Lock()
	r.rt.follow.delays = []time.Duration{time.Hour} // the newer write stays followed
	r.rt.follow.mu.Unlock()
	t.Cleanup(r.fc.HoldApply())
	from := r.lines.Mark()
	putOnTheWay(t, r, "/rooms/1/config", `{"comfort_temp":23.5}`)
	if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), copyNew, map[string]any{cfgComfort: 23.5})
}

// A repair the C line shows at once ends its follow-up as taken. A later
// write to the device that nothing tells apart still runs to the last
// re-read.
func TestRepairResendShownAtOnce(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), followedShortly(), withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	if _, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0c0d0e/repair/config", ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	waitFollowEnded(t, r)
	if r.rt.sentUnshown(copyWall) || r.rt.unconfirmedConfig(copyWall) {
		t.Fatalf("after the repair: unshown %v, unconfirmed %v", r.rt.sentUnshown(copyWall), r.rt.unconfirmedConfig(copyWall))
	}
	r.rt.afterWrite(copyWall)
	waitFollowEnded(t, r)
	if !r.rt.unconfirmedConfig(copyWall) {
		t.Fatal("the later write's follow-up ended on the repair's values")
	}
}

// A repair taken only after the follow-up's last re-read counts as taken
// once the C line shows it.
func TestRepairResendTakenLate(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(), followedShortly(), withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	if _, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0c0d0e/repair/config", ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	waitFollowEnded(t, r)
	if !r.rt.unconfirmedConfig(copyWall) {
		t.Fatal("not taken, and confirmed")
	}
	release()
	r.rt.writer().Reread(t.Context(), copyWall)
	testkit.Eventually(t, "the repair seen taken", func() bool { return !r.rt.unconfirmedConfig(copyWall) })
}

// A device moved into a room whose settings it has already: its C line
// shows all the copy sent from the start, and the move's follow-up, which
// the copy's replaces, still waits for it to name the room.
func TestCopyKeepsTheMovesFollowUp(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(),
		editOptions(func(o *Options) {
			o.PollInterval, o.FollowUpReconnectGap = 50*time.Millisecond, time.Hour
			o.FollowUpDelays = slices.Repeat([]time.Duration{50 * time.Millisecond}, 1200)
		}),
		withFake(func(fc *fakecube.Server) {
			fc.Apply = true
			ref := rawConfig(t, fc.Greeting, 0x0a010a)
			for i, g := range fc.Greeting {
				if g.Type == 'C' && strings.HasPrefix(g.Data, copyNew2.String()+",") {
					fc.Greeting[i] = configLine(ref, copyNew2, 0, "TEQ0000004")
				}
			}
		}))
	// The room agrees first, so that the copy changes nothing.
	if _, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0c0d0e/repair/config", ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	waitFollowEnded(t, r)
	release := r.fc.HoldApply()
	t.Cleanup(release)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/"+copyNew2.String(), `{"room_id":1}`); code != 200 {
		t.Fatalf("the move: %d %v", code, out)
	}
	followed := func() (step int, ok bool) {
		r.rt.follow.mu.Lock()
		defer r.rt.follow.mu.Unlock()
		if d := r.rt.follow.devices[copyNew2]; d != nil {
			return d.step, true
		}
		return 0, false
	}
	testkit.Eventually(t, "two re-reads of the moved device", func() bool {
		step, ok := followed()
		return !ok || step >= 2
	})
	if _, ok := followed(); !ok {
		t.Fatalf("the follow-up ended with the C line's room %d", r.rt.client.Snapshot().Config(copyNew2).RoomID)
	}
	release()
	waitFollowEnded(t, r)
	if room := r.rt.client.Snapshot().Config(copyNew2).RoomID; room != 1 || r.rt.unconfirmedConfig(copyNew2) {
		t.Fatalf("the moved device: room %d, unconfirmed %v", room, r.rt.unconfirmedConfig(copyNew2))
	}
}

// Notes that ran out before the follow-up's last re-read, the re-reads held
// up, show nothing: a repair not taken stays unconfirmed.
func TestRepairResendNotTakenPastItsNotes(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing(),
		editOptions(func(o *Options) {
			o.PollInterval, o.FollowUpReconnectGap = 50*time.Millisecond, time.Hour
			o.FollowUpDelays = []time.Duration{300 * time.Millisecond, 300 * time.Millisecond}
		}),
		withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	t.Cleanup(r.fc.HoldApply())
	if _, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0c0d0e/repair/config", ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	r.rt.confirms.mu.Lock()
	for i := range r.rt.confirms.sent {
		r.rt.confirms.sent[i].at = time.Now().Add(-pendingTimeout - time.Second)
	}
	r.rt.confirms.mu.Unlock()
	waitFollowEnded(t, r)
	if !r.rt.unconfirmedConfig(copyWall) {
		t.Fatal("not taken, and no longer unconfirmed")
	}
}
