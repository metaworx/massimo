// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The replacement's plan and its runs that stop (AP Apartments v1.2,
// Block 2a, T1, T2, T3, 4-A), on the rooms fixture
// (devicelife_replace_test.go): what a stop answers, and the preview
// asked for again, which completes the replacement from where it
// stopped.

// losing is a start whose fake Cube loses each line lose matches while
// armed is set (fakecube.Server.LoseIf), and whose Cube client waits
// three seconds for a reply: the run waits it out once, for the line
// lost. Scaled, and not shorter, since each of the other answers on the
// connection is to come within it too, and a loaded runner's, under
// -race, take longer (docs/testing.md, "The scale").
func losing(armed *atomic.Bool, lose func(cube.Message) bool) []startOpt {
	return []startOpt{
		withFake(func(fc *fakecube.Server) {
			fc.LoseIf = func(m cube.Message) bool { return armed.Load() && lose(m) }
		}),
		editOptions(func(o *Options) {
			o.cubeOptions = func(co *cubelan.Options) { co.ReplyTimeout = testkit.Scale(3 * time.Second) }
		}),
	}
}

// stopped is the answer of a run that stopped: its code, the code of the
// refusal that stopped it (params.reason), and what the stop left.
type stopped struct {
	Code   string `json:"code"`
	Params struct {
		Reason struct {
			Code string `json:"code"`
		} `json:"reason"`
	} `json:"params"`
	CubeChanged *bool  `json:"cube_changed"`
	Left        string `json:"predecessor_left"`
}

// stopIn reads the answer of a run that stopped.
func stopIn(t *testing.T, body string) stopped {
	t.Helper()
	var s stopped
	if err := json.Unmarshal([]byte(body), &s); err != nil {
		t.Fatalf("no JSON answer: %v\n%s", err, body)
	}
	return s
}

// checkStop checks a run's answer: 502, repair_stopped for the reason,
// cube_changed as changed, the predecessor left as left.
func checkStop(t *testing.T, status int, body, reason string, changed bool, left string) {
	t.Helper()
	s := stopIn(t, body)
	if status != http.StatusBadGateway || s.Code != "repair_stopped" || s.Params.Reason.Code != reason ||
		s.CubeChanged == nil || *s.CubeChanged != changed || s.Left != left {
		t.Fatalf("the stop: %d %s\nwant 502 repair_stopped for %s, cube_changed %t, predecessor_left %s", status, body, reason, changed, left)
	}
}

// room0Lines are the lines of the replacement of 0a0204, active in room
// 2, taken out of it into room 0, by fresh, a radiator thermostat in no
// room (TestReplaceRoom0): the predecessor's out half (its 0x23, the 0x21
// to the room's addressee naming it, its own 0x21s to each partner);
// fresh's in half into room 2 (0x20s and 0x22); the metadata with 0a0204
// in room 0 under its parked name, room 2's master 0a0205, and fresh in
// room 2 under the predecessor's name.
func room0Lines(t *testing.T, md *cube.Metadata, fresh cube.RFAddress) (out, in []string, meta string) {
	t.Helper()
	typ := cube.DeviceRadiatorThermostat
	room2 := func(rf cube.RFAddress) cube.Target { return cube.Target{RFAddress: rf, RoomID: 2, Room: true} }
	out = []string{
		cube.CmdSetGroup(0x0a0204, 2, true).String(),
		linkPartner(room2(0x0a0205), false, 0x0a0204, typ),
		linkPartner(direct(0x0a0204), false, 0x0a0205, typ),
		linkPartner(direct(0x0a0204), false, 0x0a0206, typ),
	}
	in = []string{
		linkPartner(room2(0x0a0205), true, fresh, typ),
		linkPartner(direct(fresh), true, 0x0a0205, typ),
		linkPartner(direct(fresh), true, 0x0a0206, typ),
		cube.CmdSetGroup(fresh, 2, false).String(),
	}
	meta = metadataWith(t, md, func(m *cube.Metadata) {
		for i := range m.Devices {
			switch m.Devices[i].RFAddress {
			case 0x0a0204:
				m.Devices[i].RoomID, m.Devices[i].Name = 0, "MEQ0000204 thermostat"
			case fresh:
				m.Devices[i].RoomID, m.Devices[i].Name = 2, "Heizung Schlafen 1"
			}
		}
		for i := range m.Rooms {
			if m.Rooms[i].ID == 2 && m.Rooms[i].RFAddress == 0x0a0204 {
				m.Rooms[i].RFAddress = 0x0a0205
			}
		}
	})
	return out, in, meta
}

// freshRig is a server over the rooms fixture with fresh, 0a0208, a
// radiator thermostat paired in no room, and opts.
func freshRig(t *testing.T, opts ...startOpt) *rig {
	t.Helper()
	return freshRigOf(t, 0x0a0208, 0x0a0204, cube.DeviceRadiatorThermostat, "MEQ0000208", opts...)
}

// freshRigOf is freshRig for the device fresh of type typ and serial,
// which has the configuration of like, a device of the fixture.
func freshRigOf(t *testing.T, fresh, like cube.RFAddress, typ cube.DeviceType, serial string, opts ...startOpt) *rig {
	t.Helper()
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	g = pairedNoRoom(t, g, fresh, like, typ, serial, "Neu")
	return startServer(t, append([]startOpt{withGreeting(g), withFake(func(fc *fakecube.Server) { fc.Apply = true }), stored()}, opts...)...)
}

// T1: two hidden predecessors whose replacements write the same to the
// Cube, nothing, as both carry the name and the room the new device has
// already: their plans differ, since a plan binds what the run writes to
// the store; the one's plan does not run the other's replacement, which
// sends nothing and links nothing, and its own plan runs it.
func TestReplacePlanBindsThePredecessor(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204, 0x0a0206), stored())
	for _, rf := range []string{"0a0204", "0a0206"} {
		if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/"+rf, `{"name": "Heizung Schlafen 2"}`); code != 200 {
			t.Fatalf("rename %s: %d %v", rf, code, out)
		}
	}
	testkit.Eventually(t, "the renamed lives", func() bool {
		return lifeRow(t, r, "0a0204").CubeName == "Heizung Schlafen 2" && lifeRow(t, r, "0a0206").CubeName == "Heizung Schlafen 2"
	})
	a, b := lifeRow(t, r, "0a0204"), lifeRow(t, r, "0a0206")
	setHidden(t, r, 0x0a0204, 0x0a0206)
	codeA, pa, bodyA := previewOf(t, r.ts, replacePath("0a0205", a.UUID, ""))
	codeB, pb, bodyB := previewOf(t, r.ts, replacePath("0a0205", b.UUID, ""))
	if codeA != 200 || codeB != 200 || pa.Plan == "" || pb.Plan == "" {
		t.Fatalf("the previews: %d %s\n%d %s", codeA, bodyA, codeB, bodyB)
	}
	if len(stepLines(pa)) != 0 || len(stepLines(pb)) != 0 || pa.Metadata || pb.Metadata || pa.Plan == pb.Plan {
		t.Fatalf("the previews: %s\n%s", bodyA, bodyB)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	pathB := replacePath("0a0205", b.UUID, "")
	status, body := sendWith(t, r.ts, "POST", pathB+"&plan="+pa.Plan, "", nil)
	if got := refusalIn(t, body); status != http.StatusConflict || got.Code != "repair_changed" {
		t.Fatalf("B's replacement with A's plan: %d %s", status, body)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	if rowOf(t, r, b.UUID).EndedAt != "" || lifeRow(t, r, "0a0205").ReplacesID != 0 {
		t.Fatal("A's plan linked B")
	}
	if code, out := do(t, r.ts, "POST", pathB+"&plan="+pb.Plan, ""); code != 200 || out["ok"] != true {
		t.Fatalf("B's replacement with its plan: %d %v", code, out)
	}
	sameLines(t, received, sent, nil)
	if ended := rowOf(t, r, b.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedHidden {
		t.Fatalf("B's life: %+v", ended)
	}
	if d := lifeRow(t, r, "0a0205"); d.ReplacesID != b.ID || rowOf(t, r, a.UUID).EndedAt != "" {
		t.Fatalf("the new life %+v, A's %+v", d, rowOf(t, r, a.UUID))
	}
}

// T2: a run that stops in the new device's step, its 0x22 lost on its
// way, after the predecessor's step: 502, the Cube changed, the
// predecessor unlinked; nothing linked. The preview asked for again
// completes it: the predecessor's unlink again, without the 0x23, as its
// C line names no room now, and so woken itself; the new device's step
// and the metadata as before; then the link. A run of it that stops at
// its first line, which the Cube loses, changed nothing on the Cube and
// still says the predecessor unlinked, as the first run left it.
func TestReplaceRetryAfterAStep(t *testing.T) {
	t.Parallel()
	const fresh = cube.RFAddress(0x0a0208)
	setGroup := cube.CmdSetGroup(fresh, 2, false).String()
	var armed atomic.Bool
	var lost atomic.Pointer[string] // the line the fake loses while armed
	lost.Store(&setGroup)
	r := freshRig(t, losing(&armed, func(m cube.Message) bool { return m.String() == *lost.Load() })...)
	pred := lifeRow(t, r, "0a0204")
	out, in, meta := room0Lines(t, r.rt.client.Snapshot().Metadata(), fresh)
	path := replacePath("0a0208", pred.UUID, "room0")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 || !p.Untested {
		t.Fatalf("preview: %d %s", code, body)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	armed.Store(true)
	status, sbody := sendWith(t, r.ts, "POST", path+"&plan="+p.Plan, "", nil)
	armed.Store(false)
	checkStop(t, status, sbody, "cube_no_reply", true, leftUnlinked)
	want := append([]string{"z:1e,G,02"}, out...)
	want = append(append(append(want, "z:1e,G,02", "z:1e,D,0a0208"), in...), "c:0a0208", "c:0a0204")
	sameLines(t, received, sent, want)
	if rowOf(t, r, pred.UUID).EndedAt != "" || lifeRow(t, r, "0a0208").ReplacesID != 0 {
		t.Fatal("linked by a run that stopped")
	}
	// The preview again.
	code, p, body = previewOf(t, r.ts, path)
	if code != 200 || p.Details["state"] != predActive || p.Details["parked_name"] != "MEQ0000204 thermostat" {
		t.Fatalf("the preview again: %d %s", code, body)
	}
	retry := append(append(slices.Clone(out[1:]), in...), meta)
	if !slices.Equal(stepLines(p), retry) {
		t.Fatalf("the preview's lines:\n%s\nwant\n%s", strings.Join(stepLines(p), "\n"), strings.Join(retry, "\n"))
	}
	// Its run stops at its first line, the 0x21 to the room's addressee,
	// lost: no line taken, and the predecessor unlinked still.
	unlink := out[1]
	lost.Store(&unlink)
	sent = received.Mark()
	armed.Store(true)
	status, sbody = sendWith(t, r.ts, "POST", path+"&plan="+p.Plan, "", nil)
	armed.Store(false)
	checkStop(t, status, sbody, "cube_no_reply", false, leftUnlinked)
	sameLines(t, received, sent, []string{"z:1e,G,02", "z:1e,D,0a0204", unlink, "c:0a0208", "c:0a0204"})
	if rowOf(t, r, pred.UUID).EndedAt != "" || lifeRow(t, r, "0a0208").ReplacesID != 0 {
		t.Fatal("linked by a run that stopped")
	}
	code, p, body = previewOf(t, r.ts, path)
	if code != 200 || !slices.Equal(stepLines(p), retry) {
		t.Fatalf("the preview a third time: %d %s", code, body)
	}
	sent = received.Mark()
	if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
		t.Fatalf("the run again: %d %v", rcode, rout)
	}
	want = append([]string{"z:1e,G,02", "z:1e,D,0a0204"}, out[1:]...)
	want = append(append(append(want, "z:1e,G,02", "z:1e,D,0a0208"), in...), meta, "c:0a0208", "c:0a0204")
	sameLines(t, received, sent, want)
	if ended := rowOf(t, r, pred.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedRoom0 || ended.RoomID != r.rt.roomRowID(2) {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	if d := lifeRow(t, r, "0a0208"); d.ReplacesID != pred.ID {
		t.Fatalf("the new life: %+v", d)
	}
}

// A run whose first step, the predecessor's out half, starts with the
// reset of 0a0205, a flagged member of room 2 (cubeio.MoveCommands), and
// whose next line, the predecessor's 0x23, the Cube loses: the Cube took
// the r:, and so changed, but the predecessor is left unchanged, as only
// a line of the step other than an r: takes the step's leaves.
func TestReplaceStopAfterAReset(t *testing.T) {
	t.Parallel()
	setGroup := cube.CmdSetGroup(0x0a0204, 2, true).String()
	reset := cube.CmdResetError(0x0a0205).String()
	var armed atomic.Bool
	opts := append(losing(&armed, func(m cube.Message) bool { return m.String() == setGroup }),
		withFake(func(fc *fakecube.Server) { withErrorFlag(t, fc.Greeting, 0x0a0205, cube.RFRemoveLink) }))
	r := freshRig(t, opts...)
	pred := lifeRow(t, r, "0a0204")
	path := replacePath("0a0208", pred.UUID, "room0")
	code, p, body := previewOf(t, r.ts, path)
	if lines := stepLines(p); code != 200 || len(lines) < 2 || lines[0] != reset || lines[1] != setGroup {
		t.Fatalf("preview: %d %s", code, body)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	armed.Store(true)
	status, sbody := sendWith(t, r.ts, "POST", path+"&plan="+p.Plan, "", nil)
	armed.Store(false)
	checkStop(t, status, sbody, "cube_no_reply", true, leftUnchanged)
	sameLines(t, received, sent, []string{"z:1e,G,02", reset, setGroup, "c:0a0208", "c:0a0204"})
	if rowOf(t, r, pred.UUID).EndedAt != "" || lifeRow(t, r, "0a0208").ReplacesID != 0 {
		t.Fatal("linked by a run that stopped")
	}
}

// T2, T3: a run whose writes to the Cube all went through, and whose
// store step is refused, the new device's life ended meanwhile (as by
// another request): 502, the refusal nested as its reason
// (device_life_unknown), the Cube changed, the predecessor parked. Its
// row keeps the name and the room it had, which the sync does not take
// from its parked entry. The preview asked for again has nothing to send:
// no out half for the parked predecessor, no rename of it, the new
// device in room 2 under the predecessor's name already; its run links
// the new device's life, and the predecessor's life ends in room 2 under
// its name, replaced into room 0.
func TestReplaceRetryAfterTheStore(t *testing.T) {
	t.Parallel()
	const fresh = cube.RFAddress(0x0a0208)
	var armed atomic.Bool
	var end func() error
	ended := make(chan error, 1)
	r := freshRig(t, withFake(func(fc *fakecube.Server) {
		fc.OnReceive(func(m cube.Message) {
			if m.Type == 'm' && armed.CompareAndSwap(true, false) {
				ended <- end()
			}
		})
	}))
	ctx := context.Background()
	pred := lifeRow(t, r, "0a0204")
	life := lifeRow(t, r, "0a0208")
	out, in, meta := room0Lines(t, r.rt.client.Snapshot().Metadata(), fresh)
	path := replacePath("0a0208", pred.UUID, "room0")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 {
		t.Fatalf("preview: %d %s", code, body)
	}
	// The other request: the new device's life ends at the metadata write.
	end = func() error {
		_, err := r.st.NewLifeOnMove(ctx, life.ID, 0, 0)
		return err
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	armed.Store(true)
	status, sbody := sendWith(t, r.ts, "POST", path+"&plan="+p.Plan, "", nil)
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("the run wrote no metadata: %d %s", status, sbody)
	}
	checkStop(t, status, sbody, "device_life_unknown", true, leftParked)
	want := append([]string{"z:1e,G,02"}, out...)
	want = append(append(append(want, "z:1e,G,02", "z:1e,D,0a0208"), in...), meta, "c:0a0208", "c:0a0204")
	sameLines(t, received, sent, want)
	r.rt.pumpSync(t) // the metadata's sync
	if row := rowOf(t, r, pred.UUID); row.EndedAt != "" || row.CubeName != "Heizung Schlafen 1" || row.RoomID != r.rt.roomRowID(2) {
		t.Fatalf("the parked predecessor's row: %+v", row)
	}
	// The preview again.
	code, p, body = previewOf(t, r.ts, path)
	offer, _ := p.Details["offer"].(map[string]any)
	room, _ := offer["room"].(map[string]any)
	if code != 200 || len(stepLines(p)) != 0 || p.Metadata || p.Details["state"] != predActive || p.Details["parked_name"] != "MEQ0000204 thermostat" ||
		offer["name"] != "Heizung Schlafen 1" || room["room_id"] != float64(2) || !slices.Equal(anyStrings(offer["applied"]), []string{"name", "room"}) {
		t.Fatalf("the preview again: %d %s", code, body)
	}
	sent = received.Mark()
	if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
		t.Fatalf("the run again: %d %v", rcode, rout)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	gone := rowOf(t, r, pred.UUID)
	if gone.EndedAt == "" || gone.ReplacedAs != store.ReplacedRoom0 || gone.RoomID != r.rt.roomRowID(2) || gone.CubeName != "Heizung Schlafen 1" {
		t.Fatalf("the predecessor's life: %+v", gone)
	}
	if d := lifeRow(t, r, "0a0208"); d.ReplacesID != pred.ID || d.UUID == life.UUID {
		t.Fatalf("the new life: %+v", d)
	}
	if code, d := do(t, r.ts, "GET", confirmBase+"/devices/0a0208", ""); code != 200 || d["room_id"] != float64(2) || d["name"] != "Heizung Schlafen 1" {
		t.Fatalf("the new device: %d %v", code, d)
	}
}

// 4-A: a removal that stops after the predecessor's t:, its metadata
// write lost on its way: 502, the Cube changed, the predecessor unpaired;
// its life is still open, and the Cube's list still names it, as the
// snapshot does again once the connection is made again. Only the
// removal completes it: without a choice, or with room0, the route asks
// for remove, and POST …/life for the route. Its preview has the one
// metadata write, without the predecessor, the new device under its name
// and room 2's master the new device; its run sends that alone and links
// the new device's life with the predecessor removed.
func TestReplaceUnpairedRetry(t *testing.T) {
	t.Parallel()
	for _, again := range []bool{false, true} {
		name := "connection kept"
		if again {
			name = "connection made again"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var armed atomic.Bool
			r := startServer(t, append([]startOpt{rooms(), stored()}, losing(&armed, func(m cube.Message) bool { return m.Type == 'm' })...)...)
			pred := lifeRow(t, r, "0a0204")
			meta := metadataWith(t, r.rt.client.Snapshot().Metadata(), func(m *cube.Metadata) {
				m.Devices = slices.DeleteFunc(m.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0204 })
				for i := range m.Devices {
					if m.Devices[i].RFAddress == 0x0a0205 {
						m.Devices[i].Name = "Heizung Schlafen 1"
					}
				}
				for i := range m.Rooms {
					if m.Rooms[i].ID == 2 {
						m.Rooms[i].RFAddress = 0x0a0205
					}
				}
			})
			unlink := linkPartner(cube.Target{RFAddress: 0x0a0205, RoomID: 2, Room: true}, false, 0x0a0204, cube.DeviceRadiatorThermostat)
			del := cube.CmdDeleteDevices(true, 0x0a0204).String()
			path := replacePath("0a0205", pred.UUID, "remove")
			code, p, body := previewOf(t, r.ts, path)
			if code != 200 {
				t.Fatalf("preview: %d %s", code, body)
			}
			received := cubewatch.Lines(r.fc)
			sent := received.Mark()
			armed.Store(true)
			status, sbody := sendWith(t, r.ts, "POST", path+"&plan="+p.Plan, "", nil)
			armed.Store(false)
			checkStop(t, status, sbody, "cube_no_reply", true, leftUnpaired)
			sameLines(t, received, sent, []string{"z:1e,G,02", unlink, del, meta, "c:0a0205"})
			if again {
				regreeted(t, r.fc, r.rt)
				if md := r.rt.client.Snapshot().Metadata(); !slices.ContainsFunc(md.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0204 }) {
					t.Fatal("the Cube's list, read again, does not name the predecessor")
				}
			}
			if r.rt.client.Snapshot().Config(0x0a0204) != nil {
				t.Fatal("the predecessor is still paired")
			}
			if row := rowOf(t, r, pred.UUID); row.EndedAt != "" {
				t.Fatalf("the predecessor's life: %+v", row)
			}
			choices := `{"uuid": "` + pred.UUID + `", "choices": ["remove"]}`
			checkRefusals(t, r.ts, []refusalCase{
				{method: "GET", path: replacePath("0a0205", pred.UUID, ""), status: 400, code: "replaces_choice_needed", params: choices},
				{method: "GET", path: replacePath("0a0205", pred.UUID, "room0"), status: 400, code: "replaces_choice_needed", params: choices},
				{method: "POST", path: confirmBase + "/devices/0a0205/life", body: `{"replaces": "` + pred.UUID + `"}`, status: 409, code: "replaces_needs_preview",
					params: `{"uuid": "` + pred.UUID + `", "route": "` + replaceRoute + `"}`},
			})
			code, p, body = previewOf(t, r.ts, path)
			if code != 200 || p.Details["state"] != predUnpaired || p.Details["predecessor"] != "remove" || !p.Untested || !slices.Equal(stepLines(p), []string{meta}) {
				t.Fatalf("the preview again: %d %s\nwant the one line %s", code, body, meta)
			}
			sent = received.Mark()
			if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
				t.Fatalf("the run again: %d %v", rcode, rout)
			}
			sameLines(t, received, sent, []string{meta})
			if ended := rowOf(t, r, pred.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedRemove {
				t.Fatalf("the predecessor's life: %+v", ended)
			}
			if d := lifeRow(t, r, "0a0205"); d.ReplacesID != pred.ID || d.CubeName != "Heizung Schlafen 1" {
				t.Fatalf("the new life: %+v", d)
			}
			if md := r.rt.client.Snapshot().Metadata(); slices.ContainsFunc(md.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0204 }) {
				t.Fatal("the Cube's list still names the predecessor")
			}
		})
	}
}
