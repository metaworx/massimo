// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The tests of the replacement (AP Apartments v1.2, Block 2a) run on the
// rooms fixture (fakecube.RoomsFixture): room 1 holds the wall thermostat
// 0a0201 and the radiator thermostats 0a0202 and 0a0203, room 2 the
// radiator thermostats 0a0204, 0a0205 and 0a0206, room 3 the window
// contact 0a0207.

// setHidden makes rfs the Cube's hidden list, as PUT /api/v1/cubes/{sn}
// with hidden does, which keeps the devices' lives in step with it.
func setHidden(t *testing.T, r *rig, rfs ...cube.RFAddress) {
	t.Helper()
	setHiddenAs(t, r, "", rfs...)
}

// setHiddenAs is setHidden with token, on a server that asks for one.
func setHiddenAs(t *testing.T, r *rig, token string, rfs ...cube.RFAddress) {
	t.Helper()
	list := make([]string, 0, len(rfs))
	for _, rf := range rfs {
		list = append(list, `"`+rf.String()+`"`)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100", token, `{"hidden": [`+strings.Join(list, ", ")+`]}`); code != 200 {
		t.Fatalf("hidden %v: %d %s", rfs, code, text)
	}
}

// hiddenParked lists rfs in no room, in the metadata and by their C lines
// (after rooms()), so that, once on the hidden list, each is a hidden
// predecessor of the state "hidden": replaced and linked at once. One still
// in a visible room is hidden_in_room (D50-D), which a choice replaces.
func hiddenParked(rfs ...cube.RFAddress) startOpt {
	return func(c *startConfig) {
		for _, rf := range rfs {
			listIn(c.t, c.greeting, rf, 0, "", 0)
			withConfigRoom(c.t, c.greeting, rf, 0)
		}
	}
}

// forget ends the store's life of the device at rf, as the sync does
// for a device the Cube no longer names, and keeps it so until the next
// sync; the Cube keeps the device.
func forget(t *testing.T, r *rig, rf string) {
	t.Helper()
	md := r.rt.client.Snapshot().Metadata()
	in := slices.DeleteFunc(deviceInputs(md, nil), func(d store.DeviceInput) bool { return d.RFAddress == rf })
	r.rt.livesMu.Lock()
	rows, err := r.st.SyncDevices(context.Background(), r.rt.storeID.Load(), "KEQ0000100", in)
	if err == nil {
		r.rt.setDevices(rows)
	}
	r.rt.livesMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

// linesOf is every stored line of the Cube of the kind.
func linesOf(t *testing.T, r *rig, kind string) []store.Event {
	t.Helper()
	var out []store.Event
	for _, e := range storedLog(t, r) {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	slices.SortFunc(out, func(a, b store.Event) int { return int(a.ID - b.ID) })
	return out
}

// lifeRow is the store's live life of the rig's device rf.
func lifeRow(t *testing.T, r *rig, rf string) store.Device {
	t.Helper()
	d, ok, err := r.st.DeviceByRF(context.Background(), r.rt.storeID.Load(), rf)
	if err != nil || !ok {
		t.Fatalf("no live life at %s: %v", rf, err)
	}
	return d
}

// rowOf is the store's life of uuid, whatever its state.
func rowOf(t *testing.T, r *rig, uuid string) store.Device {
	t.Helper()
	d, ok, err := r.st.DeviceByUUID(context.Background(), uuid)
	if err != nil || !ok {
		t.Fatalf("no life %s: %v", uuid, err)
	}
	return d
}

// replacePath is the replacement's route of rf, with its query.
func replacePath(rf, uuid, choice string) string {
	p := confirmBase + "/devices/" + rf + "/life/replace?replaces=" + uuid
	if choice != "" {
		p += "&predecessor=" + choice
	}
	return p
}

// pairedNoRoom adds rf, of the type and the configuration of the
// fixture's like, paired and listed in no room, to the greeting: a C line
// naming no room and an entry of room 0 in the list, named name. A device
// the list does not name has no life in the store (Block 1), which a
// replacement needs.
func pairedNoRoom(t *testing.T, g []cube.Message, rf, like cube.RFAddress, typ cube.DeviceType, serial, name string) []cube.Message {
	t.Helper()
	tmpl := rawConfig(t, g, like)
	g = slices.Clone(g)
	i := slices.IndexFunc(g, func(m cube.Message) bool { return m.Type == 'L' })
	g = slices.Insert(g, i, configLine(tmpl, rf, 0, serial))
	withMetadata(t, g, func(md *cube.Metadata) {
		md.Devices = append(md.Devices, cube.DeviceMeta{Type: typ, RFAddress: rf, Serial: serial, Name: name})
	})
	return g
}

// stepLines are the lines of every step of a preview, the metadata's
// among them, in order.
func stepLines(p repairPlan) []string {
	var out []string
	for _, s := range p.Steps {
		out = append(out, s.Lines...)
	}
	return out
}

// metadataWith is the metadata line the Cube gets for md changed by f.
func metadataWith(t *testing.T, md *cube.Metadata, f func(*cube.Metadata)) string {
	t.Helper()
	cp := *md
	cp.Rooms = slices.Clone(md.Rooms)
	cp.Devices = slices.Clone(md.Devices)
	f(&cp)
	lines, err := cube.WriteMetadataCommands(&cp)
	if err != nil || len(lines) != 1 {
		t.Fatalf("metadata %v %v", lines, err)
	}
	return lines[0].String()
}

// (a) An active predecessor taken out of its room into room 0: the
// preview asks for the choice, shows the steps and their cost, and the
// run sends exactly those: after a wakeup of room 2, 0x23 naming room 2, the 0x21 to the room's addressee naming it, its
// own 0x21s to each partner, then the metadata with it in room 0 named
// "MEQ0000204 thermostat", still paired; the new device, in no room,
// moved into room 2 (0x20s and 0x22) with the predecessor's name in the
// same metadata. The predecessor's life ends in room 2, the new device's
// life links it, and a device_replaces line says room0. A stale plan is
// refused and sends nothing.
func TestReplaceRoom0(t *testing.T) {
	t.Parallel()
	replaceRoom0Case(t)
}

// D50-D: the same replacement of a predecessor that is on the hidden list
// and still in room 2 (hidden_in_room): the same choice, steps and run as an
// active one's, the predecessor unlinked from the room's visible members.
func TestReplaceRoom0HiddenInRoom(t *testing.T) {
	t.Parallel()
	replaceRoom0Case(t, 0x0a0204)
}

// Another hidden member of the room is a partner no step names, as for an
// active one (the skip set), the predecessor itself unlinked from the
// visible members all the same.
func TestReplaceRoom0HiddenInRoomWithAHiddenPartner(t *testing.T) {
	t.Parallel()
	replaceRoom0Case(t, 0x0a0204, 0x0a0206)
}

// replaceRoom0Case is TestReplaceRoom0 with hide the Cube's hidden list.
func replaceRoom0Case(t *testing.T, hide ...cube.RFAddress) {
	t.Helper()
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	const fresh = cube.RFAddress(0x0a0208)
	r := startServer(t, withGreeting(pairedNoRoom(t, g, fresh, 0x0a0204, cube.DeviceRadiatorThermostat, "MEQ0000208", "Neu")),
		withFake(func(fc *fakecube.Server) { fc.Apply = true }), stored())
	ctx := context.Background()
	pred := lifeRow(t, r, "0a0204")
	// the predecessor's labels are part of the offer and go to the
	// successor with the run (D25; AP Apartments v1.4, Block 5); its own
	// label in another language stays
	for _, l := range []struct {
		id    int64
		lang  string
		label string
	}{{pred.ID, "", "Schlaf"}, {pred.ID, "de", "Schlafzimmer links"}, {lifeRow(t, r, "0a0208").ID, "fr", "Chambre"}, {lifeRow(t, r, "0a0208").ID, "de", "Neu (de)"}} {
		if _, _, err := r.st.SetLabel(ctx, store.LabelDevice, l.id, l.lang, l.label, 0); err != nil {
			t.Fatal(err)
		}
	}
	skip206 := slices.Contains(hide, 0x0a0206)
	state := predActive
	if len(hide) > 0 {
		setHidden(t, r, hide...)
		state = predHiddenInRoom
	}
	md := r.rt.client.Snapshot().Metadata()
	checkRefusals(t, r.ts, []refusalCase{
		{method: "GET", path: replacePath("0a0208", pred.UUID, ""), status: 400, code: "replaces_choice_needed",
			params: `{"uuid": "` + pred.UUID + `", "choices": ["room0", "remove"]}`},
		{method: "POST", path: confirmBase + "/devices/0a0208/life", body: `{"replaces": "` + pred.UUID + `"}`, status: 409, code: "replaces_needs_preview",
			params: `{"uuid": "` + pred.UUID + `", "route": "` + replaceRoute + `"}`},
	})
	path := replacePath("0a0208", pred.UUID, "room0")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 || p.Action != "replace" || p.Plan == "" {
		t.Fatalf("preview: %d %s", code, body)
	}
	t205, t206 := cube.DeviceRadiatorThermostat, cube.DeviceRadiatorThermostat
	room2 := func(rf cube.RFAddress) cube.Target { return cube.Target{RFAddress: rf, RoomID: 2, Room: true} }
	out := []string{
		cube.CmdSetGroup(0x0a0204, 2, true).String(),
		linkPartner(room2(0x0a0205), false, 0x0a0204, cube.DeviceRadiatorThermostat),
		linkPartner(direct(0x0a0204), false, 0x0a0205, t205),
		linkPartner(direct(0x0a0204), false, 0x0a0206, t206),
	}
	in := []string{
		linkPartner(room2(0x0a0205), true, fresh, cube.DeviceRadiatorThermostat),
		linkPartner(direct(fresh), true, 0x0a0205, t205),
		linkPartner(direct(fresh), true, 0x0a0206, t206),
		cube.CmdSetGroup(fresh, 2, false).String(),
	}
	radiograms := 8
	if skip206 { // a hidden partner is none: no 0x21 and no 0x20 names it
		out = slices.DeleteFunc(out, func(l string) bool { return l == linkPartner(direct(0x0a0204), false, 0x0a0206, t206) })
		in = slices.DeleteFunc(in, func(l string) bool { return l == linkPartner(direct(fresh), true, 0x0a0206, t206) })
		radiograms = 6
	}
	meta := metadataWith(t, md, func(m *cube.Metadata) {
		for i := range m.Devices {
			if m.Devices[i].RFAddress == 0x0a0204 {
				m.Devices[i].RoomID, m.Devices[i].Name = 0, "MEQ0000204 thermostat"
			}
		}
		for i := range m.Rooms {
			if m.Rooms[i].ID == 2 && m.Rooms[i].RFAddress == 0x0a0204 {
				m.Rooms[i].RFAddress = 0x0a0205
			}
		}
		for i := range m.Devices {
			if m.Devices[i].RFAddress == fresh {
				m.Devices[i].RoomID, m.Devices[i].Name = 2, "Heizung Schlafen 1"
			}
		}
	})
	if want := append(append(slices.Clone(out), in...), meta); !slices.Equal(stepLines(p), want) {
		t.Fatalf("the preview's lines:\n%s\nwant\n%s", strings.Join(stepLines(p), "\n"), strings.Join(want, "\n"))
	}
	// three wakeups: room 2 before each step, and the new device
	if p.Radiograms != radiograms || p.Wakeups != 3 || p.DutyCostPct != radioCostEstimate(3, radiograms) || !p.Metadata || !p.Untested {
		t.Fatalf("the preview's cost: %+v", p)
	}
	offer, _ := p.Details["offer"].(map[string]any)
	room, _ := offer["room"].(map[string]any)
	if p.Details["predecessor"] != "room0" || p.Details["state"] != state || p.Details["parked_name"] != "MEQ0000204 thermostat" ||
		offer["name"] != "Heizung Schlafen 1" || room["room_id"] != float64(2) || !slices.Equal(anyStrings(offer["applied"]), []string{"name", "labels", "room"}) ||
		!reflect.DeepEqual(offer["labels"], []any{map[string]any{"language": "default", "label": "Schlaf"}, map[string]any{"language": "de", "label": "Schlafzimmer links"}}) {
		t.Fatalf("the preview's details: %v", p.Details)
	}
	received := cubewatch.Lines(r.fc)
	// A stale plan: refused, nothing sent.
	sent := received.Mark()
	status, sbody := sendWith(t, r.ts, "POST", path+"&plan=0000", "", nil)
	if got := refusalIn(t, sbody); status != http.StatusConflict || got.Code != "repair_changed" {
		t.Fatalf("a stale plan: %d %s", status, sbody)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	// The run.
	sent = received.Mark()
	rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, "")
	if rcode != 200 || rout["ok"] != true {
		t.Fatalf("run: %d %v", rcode, rout)
	}
	// The predecessor's C line names room 2, its room: woken with it
	// (cubeio.MoveCommands); the new device, in no room, woken itself.
	want := append([]string{"z:1e,G,02"}, out...)
	want = append(append(append(want, "z:1e,G,02", "z:1e,D,0a0208"), in...), meta, "c:0a0208", "c:0a0204")
	sameLines(t, received, sent, want)
	// Still paired, in room 0; the new device in room 2 under its name.
	if c := r.rt.client.Snapshot().Config(0x0a0204); c == nil {
		t.Fatal("the predecessor is no longer paired")
	}
	if code, d := do(t, r.ts, "GET", confirmBase+"/devices/0a0208", ""); code != 200 || d["room_id"] != float64(2) || d["name"] != "Schlaf" { // the default label it took over
		t.Fatalf("the new device: %d %v", code, d)
	}
	ended := rowOf(t, r, pred.UUID)
	rooms, err := r.st.Rooms(ctx, r.rt.storeID.Load())
	if err != nil {
		t.Fatal(err)
	}
	if ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedRoom0 || ended.RoomID != rooms[1].ID || ended.CubeName != "Heizung Schlafen 1" {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	if d := lifeRow(t, r, "0a0208"); d.ReplacesID != pred.ID {
		t.Fatalf("the new life: %+v", d)
	}
	// the labels: the predecessor's whole set onto the successor's life, its own
	// (also in a language the predecessor lacks) gone, the predecessor's as they were
	if got, err := r.st.Labels(ctx, store.LabelDevice, d0208(t, r).ID); err != nil || !reflect.DeepEqual(got, map[string]string{"": "Schlaf", "de": "Schlafzimmer links"}) {
		t.Fatalf("the successor's labels: %v %v", got, err)
	}
	if got, err := r.st.Labels(ctx, store.LabelDevice, pred.ID); err != nil || len(got) != 2 {
		t.Fatalf("the predecessor's labels: %v %v", got, err)
	}
	testkit.Eventually(t, "the device_replaces line", func() bool {
		rows := linesOf(t, r, "device_replaces")
		return len(rows) == 1 && strings.Contains(string(rows[0].Data), `"predecessor":"room0"`) && strings.Contains(string(rows[0].Data), `"replaces_serial":"MEQ0000204"`)
	})
}

// d0208 is the live life of the fixture's added device 0a0208.
func d0208(t *testing.T, r *rig) store.Device { return lifeRow(t, r, "0a0208") }

// anyStrings is a JSON array of strings.
func anyStrings(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// (b) An active predecessor removed from the Cube: after a wakeup of
// room 2, the one 0x21 to the room's addressee naming it, then t: with
// the force flag; the new device, already in room 2, keeps its room and
// takes the predecessor's name, in the one metadata write without the
// predecessor. The preview's lines are what the run sends.
func TestReplaceRemove(t *testing.T) {
	t.Parallel()
	replaceRemoveCase(t, false)
}

// D50-D: the removal of a predecessor on the hidden list and still in
// room 2 (hidden_in_room): the same lines as an active one's, its t: with
// the force flag after the unlink from the room's visible members.
func TestReplaceRemoveHiddenInRoom(t *testing.T) {
	t.Parallel()
	replaceRemoveCase(t, true)
}

// replaceRemoveCase is TestReplaceRemove, the predecessor hidden or not.
func replaceRemoveCase(t *testing.T, hidden bool) {
	t.Helper()
	r := startServer(t, rooms(), stored())
	pred := lifeRow(t, r, "0a0204")
	state := predActive
	if hidden {
		setHidden(t, r, 0x0a0204)
		state = predHiddenInRoom
	}
	md := r.rt.client.Snapshot().Metadata()
	path := replacePath("0a0205", pred.UUID, "remove")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 {
		t.Fatalf("preview: %d %s", code, body)
	}
	meta := metadataWith(t, md, func(m *cube.Metadata) {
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
	if want := []string{unlink, del, meta}; !slices.Equal(stepLines(p), want) {
		t.Fatalf("the preview's lines:\n%s\nwant\n%s", strings.Join(stepLines(p), "\n"), strings.Join(want, "\n"))
	}
	if p.Radiograms != 1 || p.Details["predecessor"] != "remove" || p.Details["state"] != state || !p.Untested {
		t.Fatalf("the preview: %+v", p)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
		t.Fatalf("run: %d %v", rcode, rout)
	}
	sameLines(t, received, sent, []string{"z:1e,G,02", unlink, del, meta, "c:0a0205"})
	if c := r.rt.client.Snapshot().Config(0x0a0204); c != nil {
		t.Fatal("the predecessor is still paired")
	}
	if ended := rowOf(t, r, pred.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedRemove {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	testkit.Eventually(t, "the device_replaces line", func() bool {
		rows := linesOf(t, r, "device_replaces")
		return len(rows) == 1 && strings.Contains(string(rows[0].Data), `"predecessor":"remove"`)
	})
}

// A hidden predecessor is replaced without a question and with no line
// sent: its life ends, the link is written, a device_replaces line says
// hidden. The route refuses a choice for it, and it sends nothing either.
func TestReplaceHidden(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
	pred := lifeRow(t, r, "0a0204")
	setHidden(t, r, 0x0a0204)
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	checkRefusals(t, r.ts, []refusalCase{
		{method: "GET", path: replacePath("0a0205", pred.UUID, "room0"), status: 400, code: "replaces_choice_unused",
			params: `{"uuid": "` + pred.UUID + `", "state": "hidden"}`},
	})
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	if ended := rowOf(t, r, pred.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedHidden {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	testkit.Eventually(t, "the device_replaces line", func() bool {
		rows := linesOf(t, r, "device_replaces")
		return len(rows) == 1 && strings.Contains(string(rows[0].Data), `"predecessor":"hidden"`)
	})
}

// An ended predecessor: the link alone, nothing sent, a device_replaces
// line saying ended; the route refuses a choice for it. The route without
// a choice, for a predecessor that is not active, is covered with a
// hidden one: TestReplacePlanBindsThePredecessor (the new device in the
// predecessor's room under its name already: nothing sent),
// TestReplaceHiddenMovesTheDevice and TestReplaceHiddenAloneInItsRoom
// (moved into the predecessor's room and named).
func TestReplaceEnded(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	pred := lifeRow(t, r, "0a0204")
	// 0a0204's life ends at a move answered new.
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_id": 1, "life": "new", "copy": false}`); code != 200 || out["life"] == nil {
		t.Fatalf("move: %d %v", code, out)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	checkRefusals(t, r.ts, []refusalCase{
		{method: "GET", path: replacePath("0a0205", pred.UUID, "remove"), status: 400, code: "replaces_choice_unused",
			params: `{"uuid": "` + pred.UUID + `", "state": "ended"}`},
	})
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	if ended := rowOf(t, r, pred.UUID); ended.ReplacedAs != store.ReplacedEnded {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	testkit.Eventually(t, "the device_replaces line", func() bool {
		rows := linesOf(t, r, "device_replaces")
		return len(rows) == 1 && strings.Contains(string(rows[0].Data), `"predecessor":"ended"`)
	})
}

// The new device's move into the predecessor's room is refused before
// anything is sent where it is a second wall thermostat there: a hidden
// wall thermostat of room 1, which has a visible one, is replaced by a
// third (a device replaces one of its own type family only, D48-A). The
// hidden one, still in its room, goes out of it by the choice, and the
// visible one is the wall thermostat that is taken (D50-D).
func TestReplaceSecondWall(t *testing.T) {
	t.Parallel()
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	g = pairedNoRoom(t, g, 0x0a0209, 0x0a0201, cube.DeviceWallThermostat, "NEQ0000209", "Neu")
	g = pairedNoRoom(t, g, 0x0a020a, 0x0a0201, cube.DeviceWallThermostat, "NEQ000020A", "Versteckt")
	listIn(t, g, 0x0a020a, 0, "", 1)
	r := startServer(t, withGreeting(g), withFake(func(fc *fakecube.Server) { fc.Apply = true }), stored())
	setHidden(t, r, 0x0a020a)
	pred := lifeRow(t, r, "0a020a") // a wall thermostat of room 1, which has a visible one
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	checkNothing(t, r.ts, replacePath("0a0209", pred.UUID, "room0"), "room_wall_thermostat_taken", `{"room": 1, "device": "0a0201"}`)
	status, body := sendWith(t, r.ts, "POST", replacePath("0a0209", pred.UUID, "room0")+"&plan=0000", "", nil)
	if got := refusalIn(t, body); status != http.StatusConflict || got.Code != "room_wall_thermostat_taken" {
		t.Fatalf("the run: %d %s", status, body)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
}

// startWithSecondCube starts the rooms fixture with a second Cube,
// KEQ0000300, that holds 0a0204's serial too, as a device moved there
// (its 0a0306), and returns the server's rig and the second Cube's
// runtime once its lives are in the store.
func startWithSecondCube(t *testing.T, extra ...startOpt) (*rig, *runtime) {
	t.Helper()
	g2, err := fakecube.RoomsFixtureOf("KEQ0000300", 3)
	if err != nil {
		t.Fatal(err)
	}
	withMetadata(t, g2, func(md *cube.Metadata) {
		for i := range md.Devices {
			if md.Devices[i].RFAddress == 0x0a0306 {
				md.Devices[i].Serial = "MEQ0000204"
			}
		}
	})
	for i, m := range g2 {
		if m.Type == 'C' && strings.HasPrefix(m.Data, "0a0306,") {
			raw := rawConfig(t, g2, 0x0a0306)
			g2[i] = configLine(raw, 0x0a0306, 2, "MEQ0000204")
		}
	}
	second := &fakecube.Server{Greeting: g2}
	addr2, err := second.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	testkit.Cleanup(t, func() { second.Close() })
	r := startServer(t, append([]startOpt{rooms(), stored(), alsoCube(CubeConfig{Serial: "KEQ0000300", Addr: addr2})}, extra...)...)
	var rt2 *runtime
	testkit.Eventually(t, "the second Cube's lives", func() bool {
		rt2 = r.s.runtimeBySerial("KEQ0000300")
		if rt2 == nil || rt2.storeID.Load() == 0 {
			return false
		}
		_, ok, _ := r.st.DeviceByRF(context.Background(), rt2.storeID.Load(), "0a0305")
		return ok
	})
	return r, rt2
}

// The refusals: a predecessor of the same device on another Cube
// (replaces_other_cube_same_device), one active on another Cube
// (replaces_active_other_cube), and a re-pairing not yet answered
// (replaces_unanswered).
func TestReplaceRefusals(t *testing.T) {
	t.Parallel()
	r, rt2 := startWithSecondCube(t)
	other, _, _ := r.st.DeviceByRF(context.Background(), rt2.storeID.Load(), "0a0305")
	same, _, _ := r.st.DeviceByRF(context.Background(), rt2.storeID.Load(), "0a0306")
	rePair(t, r, "0a0206")
	unanswered := lifeOfDevice(t, r, "0a0206")["uuid"].(string)
	path := confirmBase + "/devices/0a0205/life"
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: confirmBase + "/devices/0a0204/life", body: `{"replaces": "` + same.UUID + `"}`, status: 409,
			code: "replaces_other_cube_same_device", params: `{"device": "0a0204"}`},
		{method: "POST", path: path, body: `{"replaces": "` + other.UUID + `"}`, status: 409,
			code: "replaces_active_other_cube", params: `{"uuid": "` + other.UUID + `", "cube": "KEQ0000300"}`},
		{method: "POST", path: path, body: `{"replaces": "` + unanswered + `"}`, status: 409,
			code: "replaces_unanswered", params: `{"uuid": "` + unanswered + `"}`},
	})
	checkNothing(t, r.ts, replacePath("0a0205", other.UUID, "room0"), "replaces_active_other_cube", `{"uuid": "`+other.UUID+`", "cube": "KEQ0000300"}`)
}

// A replaced device is not offered for revival: re-paired, it starts an
// answered life (D24.4), and writes no device_returned, its life having
// ended before the replacement. A device not replaced is offered as
// before.
func TestReplacedRepairedNoRevival(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	pred := lifeRow(t, r, "0a0204")
	forget(t, r, "0a0204") // gone from the Cube, as before a factory reset
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	r.s.syncDevices(context.Background(), r.rt) // re-paired
	life := lifeOfDevice(t, r, "0a0204")
	if life["provisional"] != nil || life["revivable"] != nil || life["uuid"] == pred.UUID || life["life"] != float64(1) {
		t.Fatalf("the re-paired device: %v", life)
	}
	if rows := linesOf(t, r, "device_returned"); len(rows) != 0 {
		t.Fatalf("device_returned for a device not hidden nor parked: %+v", rows)
	}
	rePair(t, r, "0a0206")
	if other := lifeOfDevice(t, r, "0a0206"); other["provisional"] != true || other["revivable"] == nil {
		t.Fatalf("a device not replaced: %v", other)
	}
}

// device_returned: a device replaced while hidden (in no room), shown
// again, starts a new life with the alert, which names no room, the
// successor and the new life; its move into room 1 settles it. (One hidden
// in a room is replaced through the route and parked, D50-D: TestParkedReturns.)
func TestDeviceReturned(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
	pred := lifeRow(t, r, "0a0204")
	succ := lifeRow(t, r, "0a0205")
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	m := logMark(t, r.ts)
	setHidden(t, r)
	back, _ := logAfter(t, m, "device_returned", logLine("device_returned", "0a0204"))
	life := lifeRow(t, r, "0a0204")
	if back.Level != "warn" || back.Serial != "MEQ0000204" || summaryText(&back, "room") != "" || summaryText(&back, "successor") != succ.UUID ||
		summaryText(&back, "uuid") != life.UUID || summaryText(&back, "replaced") != pred.UUID || life.Provisional {
		t.Fatalf("the alert: %+v, the life %+v", back, life)
	}
	open := func() bool {
		var v logAlertsView
		getJSON(t, r.ts, "", "/api/v1/log/alerts", &v)
		return slices.ContainsFunc(v.Alerts, func(a logAlert) bool { return a.ID == back.ID })
	}
	if !open() {
		t.Fatal("the alert is not open")
	}
	// The move into room 1 settles it.
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_id": 1, "copy": false}`); code != 200 {
		t.Fatalf("move: %d %v", code, out)
	}
	testkit.Eventually(t, "the alert settled by the move", func() bool { return !open() })
}

// runtimeBySerial is the runtime the server serves serial by, nil for
// none.
func (s *Server) runtimeBySerial(serial string) *runtime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cubes[strings.ToLower(serial)]
}

// R10: the restore's preview of a configure holder without backup has no
// source serial and no backup_id; with backup it has them.
func TestLifeRestoreHidesSource(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored(), editOptions(func(o *Options) { o.Token = "secret" }))
	st := r.st
	for key, caps := range map[string][]string{"configurer": {"read", "configure"}, "backer": {"read", "configure", "backup"}} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	configurer := userToken(t, st, "configurer", "configurer")
	backer := userToken(t, st, "backer", "backer")
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "secret", `{"comfort_temp": 23.5}`); code != 200 {
		t.Fatalf("config: %d %s", code, text)
	}
	testkit.Eventually(t, "the predecessor's settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0204)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 23.5
	})
	pred := lifeRow(t, r, "0a0204")
	setHiddenAs(t, r, "secret", 0x0a0204)
	if code, text := callAPI(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", "secret", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %s", code, text)
	}
	// The source from the Cube: cube for backup alone.
	for _, c := range []struct {
		token string
		cube  bool
	}{{configurer, false}, {backer, true}} {
		code, body := callAPI(t, r.ts, "GET", confirmBase+"/devices/0a0205/life/restore", c.token, "")
		d := detailsOf(t, body)
		if _, has := d["cube"]; code != 200 || has != c.cube || d["source"] != "cube" || c.cube && d["cube"] != "KEQ0000100" {
			t.Errorf("restore preview, cube %v: %d %s", c.cube, code, body)
		}
	}
	// The source from a backup: backup_id for backup alone.
	if code, text := callAPI(t, r.ts, "POST", confirmBase+"/backups", "secret", ""); code != 201 {
		t.Fatalf("backup: %d %s", code, text)
	}
	setHiddenAs(t, r, "secret")
	rePair(t, r, "0a0203")
	if code, text := callAPI(t, r.ts, "POST", confirmBase+"/devices/0a0203/life", "secret", `{"revive": 0}`); code != 200 {
		t.Fatalf("revive: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0203/config", "secret", `{"comfort_temp": 25}`); code != 200 {
		t.Fatalf("config: %d %s", code, text)
	}
	testkit.Eventually(t, "the revived device's new settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0203)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 25
	})
	for _, c := range []struct {
		token  string
		backup bool
	}{{configurer, false}, {backer, true}} {
		code, body := callAPI(t, r.ts, "GET", confirmBase+"/devices/0a0203/life/restore", c.token, "")
		d := detailsOf(t, body)
		if _, has := d["backup_id"]; code != 200 || has != c.backup || d["source"] != "backup" || d["taken_at"] == nil {
			t.Errorf("restore preview, backup_id %v: %d %s", c.backup, code, body)
		}
	}
}

// detailsOf is the details of a preview's body.
func detailsOf(t *testing.T, body string) map[string]any {
	t.Helper()
	var p repairPlan
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatalf("no preview: %v\n%s", err, body)
	}
	return p.Details
}

// The replacement's route needs structure, its preview and its run.
func TestReplaceCapability(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), editOptions(func(o *Options) { o.Token = "secret" }))
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "configurer", Capabilities: []string{"read", "configure", "pair"}}, 0); err != nil {
		t.Fatal(err)
	}
	tok := userToken(t, r.st, "configurer", "configurer")
	pred := lifeRow(t, r, "0a0204")
	for _, method := range []string{"GET", "POST"} {
		code, text := callAPI(t, r.ts, method, replacePath("0a0205", pred.UUID, "room0"), tok, "")
		if code != http.StatusForbidden || errorOf(text) != `capability "structure" required` {
			t.Errorf("%s: %d %s", method, code, text)
		}
	}
}

// D50-D, the case that motivated it: the room's own wall thermostat is on the
// hidden list and still in its room, and a new wall thermostat replaces it.
// Its preview needs the choice (room0 or remove) and, with it, the hidden one
// goes out of the room first, so that no second wall thermostat is counted
// (room_wall_thermostat_taken, which its still being listed there caused). The
// new one takes its name and room 1; its life ends as the choice says.
func TestReplaceHiddenWallThermostatInRoom(t *testing.T) {
	t.Parallel()
	for _, choice := range []string{store.ReplacedRoom0, store.ReplacedRemove} {
		t.Run(choice, func(t *testing.T) {
			t.Parallel()
			g, err := fakecube.RoomsFixture()
			if err != nil {
				t.Fatal(err)
			}
			const fresh = cube.RFAddress(0x0a0209)
			g = pairedNoRoom(t, g, fresh, 0x0a0201, cube.DeviceWallThermostat, "NEQ0000209", "Neu")
			r := startServer(t, withGreeting(g), withFake(func(fc *fakecube.Server) { fc.Apply = true }), stored())
			pred := lifeRow(t, r, "0a0201")
			setHidden(t, r, 0x0a0201)
			received := cubewatch.Lines(r.fc)
			sent := received.Mark()
			checkRefusals(t, r.ts, []refusalCase{
				{method: "GET", path: replacePath("0a0209", pred.UUID, ""), status: 400, code: "replaces_choice_needed",
					params: `{"uuid": "` + pred.UUID + `", "choices": ["room0", "remove"]}`},
				{method: "POST", path: confirmBase + "/devices/0a0209/life", body: `{"replaces": "` + pred.UUID + `"}`, status: 409, code: "replaces_needs_preview",
					params: `{"uuid": "` + pred.UUID + `", "route": "` + replaceRoute + `"}`},
			})
			path := replacePath("0a0209", pred.UUID, choice)
			code, p, body := previewOf(t, r.ts, path)
			if code != 200 || p.Details["state"] != predHiddenInRoom || p.Details["predecessor"] != choice || !p.Untested || !p.Metadata {
				t.Fatalf("preview: %d %s", code, body)
			}
			if choice == store.ReplacedRemove && !slices.Contains(stepLines(p), cube.CmdDeleteDevices(true, 0x0a0201).String()) {
				t.Fatalf("no t: with the force flag for the predecessor:\n%s", strings.Join(stepLines(p), "\n"))
			}
			time.Sleep(testkit.Scale(100 * time.Millisecond))
			sameLines(t, received, sent, nil) // a preview sends nothing
			if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
				t.Fatalf("run: %d %v", rcode, rout)
			}
			if code, d := do(t, r.ts, "GET", confirmBase+"/devices/0a0209", ""); code != 200 || d["room_id"] != float64(1) {
				t.Fatalf("the new device: %d %v", code, d)
			}
			if ended := rowOf(t, r, pred.UUID); ended.EndedAt == "" || ended.ReplacedAs != choice {
				t.Fatalf("the predecessor's life: %+v", ended)
			}
			if d := lifeRow(t, r, "0a0209"); d.ReplacesID != pred.ID {
				t.Fatalf("the new life: %+v", d)
			}
			if choice == store.ReplacedRoom0 {
				md := r.rt.client.Snapshot().Metadata()
				if listRoomOfRF(r, "0a0201") != 0 || md == nil || !r.rt.hidden()[0x0a0201] {
					t.Fatalf("the predecessor stays hidden, parked in room 0: room %d, hidden %v", listRoomOfRF(r, "0a0201"), r.rt.hidden()[0x0a0201])
				}
			}
		})
	}
}

// D50-D: a device of the hidden list in a visible room of ANOTHER Cube stays
// "hidden": linked at once, its life ended, no room applied.
func TestReplaceHiddenOnAnotherCubeStaysHidden(t *testing.T) {
	t.Parallel()
	r, rt2 := startWithSecondCube(t)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000300", "", `{"hidden": ["0a0304"]}`); code != 200 {
		t.Fatalf("hidden on the second Cube: %d %s", code, text)
	}
	other := lifeRow2(t, r, rt2, "0a0304")
	var cands struct {
		Predecessors []struct{ UUID, State string } `json:"predecessors"`
	}
	getJSON(t, r.ts, "", confirmBase+"/devices/0a0205/predecessors", &cands)
	got := ""
	for _, c := range cands.Predecessors {
		if c.UUID == other.UUID {
			got = c.State
		}
	}
	if got != predHidden {
		t.Fatalf("0a0304, hidden in a room of the other Cube: state %q, want %q", got, predHidden)
	}
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+other.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	if ended := rowOf(t, r, other.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedHidden {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
}

// lifeRow2 is the store's live life of rf on the Cube of rt2.
func lifeRow2(t *testing.T, r *rig, rt2 *runtime, rf string) store.Device {
	t.Helper()
	d, ok, err := r.st.DeviceByRF(context.Background(), rt2.storeID.Load(), rf)
	if err != nil || !ok {
		t.Fatalf("no live life at %s: %v", rf, err)
	}
	return d
}

// D50-D, the list and the other routes: GET …/predecessors lists the state
// hidden_in_room next to active; the route refuses a missing choice, and a
// choice for a hidden one that is in no room, which needs none.
func TestPredecessorsHiddenInRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0206), stored())
	setHidden(t, r, 0x0a0204, 0x0a0206)
	var cands struct {
		Predecessors []struct{ UUID, State string } `json:"predecessors"`
	}
	getJSON(t, r.ts, "", confirmBase+"/devices/0a0205/predecessors", &cands)
	want := map[string]string{lifeRow(t, r, "0a0204").UUID: predHiddenInRoom, lifeRow(t, r, "0a0206").UUID: predHidden, lifeRow(t, r, "0a0203").UUID: predActive}
	for _, c := range cands.Predecessors {
		if w, ok := want[c.UUID]; ok && w != c.State {
			t.Errorf("%s: state %q, want %q", c.UUID, c.State, w)
		}
		delete(want, c.UUID)
	}
	if len(want) != 0 {
		t.Errorf("not listed: %v (%+v)", want, cands.Predecessors)
	}
	order := []string{}
	for _, c := range cands.Predecessors {
		order = append(order, c.State)
	}
	if i, j := slices.Index(order, predActive), slices.Index(order, predHiddenInRoom); i < 0 || j < 0 || j <= i || slices.Index(order, predHidden) <= j {
		t.Errorf("the states' order: %v", order)
	}
}
