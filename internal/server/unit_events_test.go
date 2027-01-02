// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const unitStreamPath = "/api/v1/units/events"

// openUnits opens the units' stream, query as "?lang=de" or "".
func openUnits(t *testing.T, r *rig, query, token string, headers map[string]string) eventStream {
	t.Helper()
	return openEventStream(t, r.ts, unitStreamPath+query, token, headers)
}

// unitEventOf waits for the next event of the kind of the unit id on w
// after from, and returns it with its data decoded.
func unitEventOf(t *testing.T, w eventStream, from testkit.Cursor, kind, id string) (testkit.Event, map[string]any, testkit.Cursor) {
	t.Helper()
	var data map[string]any
	ev, next := w.Await(t, from, "a "+kind+" of "+id, func(e testkit.Event) bool {
		var d map[string]any
		if e.Kind != kind || json.Unmarshal([]byte(e.Data), &d) != nil || d["id"] != id {
			return false
		}
		data = d
		return true
	})
	return ev, data, next
}

// noUnitEvents fails for any event of a unit of one of ids on w after from.
func noUnitEvents(t *testing.T, w eventStream, from testkit.Cursor, who string, ids ...string) {
	t.Helper()
	w.HasNot(t, from, "an event of a unit hidden from "+who, func(e testkit.Event) bool {
		for _, id := range ids {
			if strings.Contains(e.Data, id) {
				return true
			}
		}
		return false
	})
}

// A stream opens with the units its caller sees, then carries their
// changes, each named in the caller's language; a change that changes
// nothing is none.
func TestUnitStreamEvents(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	de := openUnits(t, r, "?lang=de", owner, nil)
	ev, data, at := unitEventOf(t, de, testkit.Cursor(0), "unit", u.ID)
	if data["label"] != "Pelletsheizung" || !strings.HasPrefix(ev.ID, "u") {
		t.Fatalf("the first event: %q %v", ev.ID, data)
	}
	en := openUnits(t, r, "", owner, map[string]string{"Accept-Language": "en"})
	_, _, enAt := unitEventOf(t, en, testkit.Cursor(0), "unit", u.ID)

	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	for _, c := range []struct {
		w     eventStream
		from  testkit.Cursor
		label string
		mode  string
	}{{de, at, "Pelletsheizung", "Betriebswahl"}, {en, enAt, "Pellet boiler", "Mode"}} {
		_, data, _ := unitEventOf(t, c.w, c.from, "unit_state", u.ID)
		fields := data["fields"].([]any)[0].(map[string]any)
		if data["label"] != c.label || fields["label"] != c.mode || data["values"].(map[string]any)["mode"] != "Heizbetrieb" {
			t.Errorf("a patch in %s: %v", c.label, data)
		}
	}

	// The same patch and the same description announce nothing; the next
	// change that does is a later description, which then comes first.
	at = de.Mark()
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	writtenUnit(t, r, "PUT", unitPath, key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	_, data, next := unitEventOf(t, de, at, "unit", u.ID)
	if data["label"] != "Pellets" {
		t.Errorf("the new description: %v", data)
	}
	de.HasNot(t, at, "a state event of writes that changed nothing", func(e testkit.Event) bool { return e.Kind == "unit_state" })

	// unitChanged announces the unit whatever its row says, as a label's
	// write needs.
	r.s.unitChanged(t.Context(), u.ID)
	_, _, next = unitEventOf(t, de, next, "unit", u.ID)

	if code, text := callAPI(t, r.ts, "DELETE", unitPath, key, ""); code != 200 {
		t.Fatalf("delete: %d %s", code, text)
	}
	if _, data, _ := unitEventOf(t, de, next, "unit_gone", u.ID); len(data) != 1 {
		t.Errorf("the deleted unit, its uuid alone: %v", data)
	}
}

// A reconnecting stream resumes after the id it read, and one whose id the
// ring no longer holds, or never held, is told to start over.
func TestUnitStreamResume(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	first := openUnits(t, r, "", owner, nil)
	ev, _, _ := unitEventOf(t, first, testkit.Cursor(0), "unit", u.ID)

	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	second := writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
	resumed := openUnits(t, r, "?last_event_id="+ev.ID, owner, nil)
	_, data, at := unitEventOf(t, resumed, testkit.Cursor(0), "unit_state", u.ID)
	if data["values"].(map[string]any)["mode"] != "Heizbetrieb" {
		t.Errorf("the replayed patch: %v", data)
	}
	unitEventOf(t, resumed, at, "unit", second.ID)
	resumed.HasNot(t, testkit.Cursor(0), "a resync", func(e testkit.Event) bool { return e.Kind == "resync" })

	beyond := func(last, what string) {
		t.Helper()
		w := openUnits(t, r, "", owner, map[string]string{"Last-Event-ID": last})
		_, from := w.Await(t, testkit.Cursor(0), "the resync of "+what, func(e testkit.Event) bool { return e.Kind == "resync" })
		unitEventOf(t, w, from, "unit", u.ID)
	}
	beyond("u0-1", "another epoch's id")
	for range replaySize + 1 {
		r.s.unitChanged(t.Context(), u.ID)
	}
	beyond(ev.ID, "an id the ring dropped")
}

// The maintenance mode ends the units' stream as every other one, and
// leaves that of a session the maintenance key opened, which goes on to
// deliver.
func TestUnitStreamInMaintenance(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	o.maintenanceEvery = quickMaintenance
	r := startServer(t, withOptions(o), quiet())
	_, key := registerHA(t, r.st, integrationCeiling)
	u := writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	r.keepAliveByTest() // no stream ends at a keep-alive of its own
	before := openUnits(t, r, "", anna, nil)
	unitEventOf(t, before, testkit.Cursor(0), "unit", u.ID)

	maintenanceOn(t, r.st, "anna")
	testkit.Eventually(t, "the end of the units' stream", before.Ended)

	_, session, _ := enterMaintenance(t, r.ts, theMaintenanceKey)
	held := openUnits(t, r, "", session, nil)
	_, _, at := unitEventOf(t, held, testkit.Cursor(0), "unit", u.ID)
	r.keepAlive("in the mode", []eventStream{held}, nil)
	r.s.unitChanged(t.Context(), u.ID)
	unitEventOf(t, held, at, "unit", u.ID)
}

// A caller with units.read and no read opens the stream with a ticket,
// keeps it past a keep-alive, and loses it with units.read.
func TestUnitStreamOfUnitsReadAlone(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	r.keepAliveByTest()
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "heating", Name: "Heating", Capabilities: []string{"units.read"}}, 0); err != nil {
		t.Fatal(err)
	}
	only := userToken(t, r.st, "hans", "heating")
	ticket := ticketAt(t, r.ts, unitStreamPath+"/ticket", only, nil)
	w := openUnits(t, r, "?ticket="+ticket, "", nil)
	_, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	r.keepAlive("with units.read alone", []eventStream{w}, nil)
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	unitEventOf(t, w, at, "unit_state", u.ID)
	if _, err := r.st.UpdateRole(t.Context(), "heating", func(x *store.Role) error { x.Capabilities = []string{"read"}; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("without units.read", nil, []eventStream{w})
}

// A ticket of the units' stream opens no Cube's stream, and one of a Cube
// none of the units'.
func TestUnitStreamTicketTarget(t *testing.T) {
	t.Parallel()
	r, _, _, _ := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	units := ticketAt(t, r.ts, unitStreamPath+"/ticket", owner, nil)
	r.lateTicket(units, "a units ticket at a Cube's stream")
	cube := ticketFor(t, r.ts, owner, "KEQ0000100")
	if resp := send(t, "GET", r.ts.URL+unitStreamPath+"?ticket="+cube, ""); resp.StatusCode != 401 {
		t.Errorf("a Cube's ticket at the units' stream: %d", resp.StatusCode)
	}
}

// Neither the source's own key nor an integration the units are hidden from
// gets their events; the flag shows them to the other integration as unit
// and takes them as unit_gone.
func TestUnitStreamVisibility(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	barrierI, barrier := registerHAAt(t, r.st, strings.Repeat("8", 32), integrationCeiling)
	flag := func(integration store.Integration, on string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+integration.UUID, "secret", `{"units_to_integrations":`+on+`}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	// A third integration's unit, shown to all others: what it sends after
	// a change says that the streams have had the change before it.
	mark := writtenUnit(t, r, "PUT", unitPath, barrier, `{"kind":"heat_source","lang":"de"}`)
	userToken(t, r.st, "boss", store.RoleOwner)
	made := userToken(t, r.st, "made", store.RoleManager)
	asAnIntegrations(t, r.st, "made", i)
	flag(barrierI, "true")
	r.keepAliveByTest()
	source := openUnits(t, r, "", key, nil)
	hidden := openUnits(t, r, "", other, nil)
	// The source's users see its units no more than its key does: one it
	// acts for, and the key of one it made.
	acting := openUnits(t, r, "", key, as(haAnna, LevelControl))
	ofMade := openUnits(t, r, "", made, nil)
	theirs := openUnits(t, r, "", other, asFrom(haBruno, LevelControl, strings.Repeat("9", 32)))
	own := []eventStream{source, acting, ofMade}
	all := append([]eventStream{hidden, theirs}, own...)
	for _, w := range all {
		unitEventOf(t, w, testkit.Cursor(0), "unit", mark.ID)
	}
	// passed changes the third unit and waits for each stream to have it,
	// and so all the changes before it.
	n := 0
	passed := func(streams ...eventStream) {
		t.Helper()
		marks := make([]testkit.Cursor, len(streams))
		for i, w := range streams {
			marks[i] = w.Mark()
		}
		n++
		writtenUnit(t, r, "PATCH", unitPath+"/state", barrier, `{"available":`+[]string{"true", "false"}[n%2]+`}`)
		for i, w := range streams {
			unitEventOf(t, w, marks[i], "unit_state", mark.ID)
		}
	}
	// A keep-alive takes the caller anew, which keeps the same rules.
	r.keepAlive("before the changes", all, nil)
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	writtenUnit(t, r, "PUT", unitPath, key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	r.s.unitChanged(t.Context(), u.ID)
	passed(all...)
	for _, w := range append([]eventStream{hidden}, own...) {
		noUnitEvents(t, w, testkit.Cursor(0), "its source, or an integration without the flag", u.ID)
	}

	// The flag: the other integration gets the unit, its source never.
	from := hidden.Mark()
	theirsFrom := theirs.Mark()
	flag(i, "true")
	unitEventOf(t, theirs, theirsFrom, "unit", u.ID)
	_, data, from := unitEventOf(t, hidden, from, "unit", u.ID)
	if data["label"] != "Pellets" {
		t.Errorf("the unit shown: %v", data)
	}
	flag(i, "false")
	if _, data, _ := unitEventOf(t, hidden, from, "unit_gone", u.ID); len(data) != 1 {
		t.Errorf("the unit hidden, its uuid alone: %v", data)
	}
	passed(own...)
	for _, w := range own {
		noUnitEvents(t, w, testkit.Cursor(0), "its source", u.ID)
	}

	// A replay hides what its caller may not see now.
	owner := userToken(t, r.st, "boss2", store.RoleOwner)
	replay, got := replayed(t, r, epochOf(t, r, owner)+"-0", other, nil)
	passed(replay)
	for _, e := range got {
		if e.Kind != "unit_gone" && strings.Contains(e.Data, u.ID) {
			t.Errorf("a unit event with the content of a hidden unit: %+v", e)
		}
	}
}

// epochOf is the epoch of the stream's ids, by the id of a fresh stream's
// state.
func epochOf(t *testing.T, r *rig, key string) string {
	t.Helper()
	w := openUnits(t, r, "", key, nil)
	ev, _ := w.Await(t, testkit.Cursor(0), "the state's id", func(e testkit.Event) bool { return e.ID != "" })
	epoch, _, _ := strings.Cut(ev.ID, "-")
	return epoch
}

// A disabled or revoked integration's units are told as state, unavailable
// and not gone (D23-A); enabled again they stay so until their source says otherwise (D21-A).
func TestUnitStreamOfAnEndedIntegration(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, method, body string }{
		{"disabled", "PUT", `{"state":"disabled"}`},
		{"revoked", "DELETE", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, i, _, u := unitRig(t)
			viewer := userToken(t, r.st, "vera", store.RoleViewer)
			userToken(t, r.st, "boss", store.RoleOwner)
			w := openUnits(t, r, "", viewer, nil)
			_, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			if code, text := callAPI(t, r.ts, c.method, "/api/v1/integrations/"+i.UUID, "secret", c.body); code != 200 {
				t.Fatalf("%s: %d %s", c.name, code, text)
			}
			_, data, next := unitEventOf(t, w, at, "unit_state", u.ID)
			if data["available"] != false {
				t.Errorf("%s: %v", c.name, data)
			}
			w.HasNot(t, at, "a unit_gone of a unit still visible", func(e testkit.Event) bool { return e.Kind == "unit_gone" })
			at = next
			if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"state":"active"}`); code != 200 {
				t.Fatalf("enabled again: %d %s", code, text)
			}
			r.s.unitChanged(t.Context(), u.ID)
			if _, data, _ := unitEventOf(t, w, at, "unit", u.ID); data["available"] != false {
				t.Errorf("enabled again: %v", data)
			}
			w.HasNot(t, at, "a state event of enabling", func(e testkit.Event) bool { return e.Kind == "unit_state" })
		})
	}
}

// Another installation accepted may change who sees any unit: every stream
// starts over.
func TestUnitStreamAtAnAcceptedInstance(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	w := openUnits(t, r, "", owner, nil)
	ev, _, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	other := strings.Repeat("9", 32)
	if resp, text := callWith(t, r.ts, "GET", "/api/v1/me", key, "", asFrom(haAnna, LevelView, other)); resp.StatusCode != 403 {
		t.Fatalf("a call from another installation: %d %s", resp.StatusCode, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/"+i.UUID+"/accept-instance", "secret", ""); code != 200 {
		t.Fatalf("accept: %d %s", code, text)
	}
	testkit.Eventually(t, "the end of the stream", w.Ended)
	again := openUnits(t, r, "", owner, map[string]string{"Last-Event-ID": ev.ID})
	_, from := again.Await(t, testkit.Cursor(0), "the resync", func(e testkit.Event) bool { return e.Kind == "resync" })
	unitEventOf(t, again, from, "unit", u.ID)
}

// replayed opens the stream resuming after the id last and returns it with
// the events of its replay, all of which are written before it answers the
// keep-alive it is then asked for. keepAliveByTest must be set.
func replayed(t *testing.T, r *rig, last, token string, headers map[string]string) (eventStream, []testkit.Event) {
	t.Helper()
	w := openUnits(t, r, "?last_event_id="+last, token, headers)
	r.s.streamNudge.nudge()
	w.Await(t, testkit.Cursor(0), "the keep-alive after the replay", isKeepAlive)
	return w, w.Since(testkit.Cursor(0), func(e testkit.Event) bool { return e.Kind != "" })
}

// A replay tells each unit once, however often it changed: as unit where its
// description did, a deleted one once and without its content, one made and
// deleted meanwhile not at all, unless the key was sent it meanwhile: a
// client of it may show it.
func TestUnitStreamReplayCollapsed(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	gone := writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
	described := writtenUnit(t, r, "PUT", unitPath+"3", key, unitDesc)
	first := openUnits(t, r, "", owner, nil)
	ev, _ := first.Await(t, testkit.Cursor(0), "the state's id", func(e testkit.Event) bool { return e.ID != "" })
	endUnitStreams(t, r, first)
	patch := func(path, mode string) {
		t.Helper()
		writtenUnit(t, r, "PATCH", path+"/state", key, `{"values":{"mode":"`+mode+`"}}`)
	}
	remove := func(path string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "DELETE", path, key, ""); code != 200 {
			t.Fatalf("delete %s: %d %s", path, code, text)
		}
	}
	writtenUnit(t, r, "PUT", unitPath+"3", key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	patch(unitPath+"3", "Standby")
	patch(unitPath+"2", "Standby")
	patch(unitPath+"2", "Heizbetrieb")
	brief := writtenUnit(t, r, "PUT", unitPath+"4", key, unitDesc)
	remove(unitPath + "4")
	for i := range 20 {
		patch(unitPath, []string{"Heizbetrieb", "Standby"}[i%2])
	}
	remove(unitPath + "2")

	_, got := replayed(t, r, ev.ID, owner, nil)
	var told []string
	for _, e := range got {
		var d struct{ ID string }
		if err := json.Unmarshal([]byte(e.Data), &d); err != nil {
			t.Fatal(err)
		}
		told = append(told, e.Kind+" "+d.ID)
	}
	want := []string{"unit " + described.ID, "unit_state " + u.ID, "unit_gone " + gone.ID}
	if !slices.Equal(told, want) || strings.Contains(strings.Join(told, " "), brief.ID) {
		t.Fatalf("the replay: %q, want %q", told, want)
	}
	if strings.Contains(got[2].Data, "values") {
		t.Errorf("the deleted unit's event: %s", got[2].Data)
	}
	// each id has told every change before it: the last is the newest
	if last := got[len(got)-1].ID; last == "" || got[0].ID == "" {
		t.Errorf("the replay's ids: %q %q", got[0].ID, last)
	}

	// another client of the key is sent a unit that then goes
	other := openUnits(t, r, "", owner, nil)
	seen := writtenUnit(t, r, "PUT", unitPath+"5", key, unitDesc)
	unitEventOf(t, other, testkit.Cursor(0), "unit", seen.ID)
	remove(unitPath + "5")
	_, got = replayed(t, r, ev.ID, owner, nil)
	all := fmt.Sprint(got)
	if len(got) != 4 || got[3].Kind != "unit_gone" || !strings.Contains(got[3].Data, seen.ID) || strings.Contains(all, brief.ID) {
		t.Errorf("the replay after another client's unit: %s", all)
	}
}

// An id within a replay stands only where no unit still to come changed
// before it.
func TestCollapseUnitChangesIDs(t *testing.T) {
	t.Parallel()
	got := collapseUnitChanges([]unitChange{
		{seq: 1, id: "a", kind: unitEvent}, {seq: 2, id: "b", kind: unitStateEvent},
		{seq: 3, id: "a", kind: unitStateEvent}, {seq: 4, id: "c", kind: unitStateEvent},
		{seq: 5, id: "d", kind: unitStateEvent}, {seq: 6, id: "d", kind: unitEvent},
	})
	var told []string
	for _, c := range got {
		told = append(told, fmt.Sprintf("%s %d %s %v", c.id, c.seq, c.kind, c.noID))
	}
	want := []string{"b 2 unit_state true", "a 3 unit false", "c 4 unit_state false", "d 6 unit false"}
	if !slices.Equal(told, want) {
		t.Errorf("collapsed: %q, want %q", told, want)
	}
}

// Ids can be made up, and one between the flag's two changes names a change
// that says the unit was seen: no caller is told of it that was not sent it.
// One whose first stream is newer than the id starts over, and one that
// streamed before is resumed and told nothing of the unit.
func TestUnitStreamMadeUpID(t *testing.T) {
	t.Parallel()
	r, i, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	_, before := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	r.keepAliveByTest()
	epoch := epochOf(t, r, owner)
	away := openUnits(t, r, "", before, nil)
	// ended as a stream that fell behind is, so that it is sent nothing more
	endUnitStreams(t, r, away)
	// An integration that is sent the unit while the flag is on is told,
	// at its reconnection, that it is gone.
	_, saw := registerHAAt(t, r.st, strings.Repeat("7", 32), integrationCeiling)
	watching := openUnits(t, r, "", saw, nil)
	flag := func(on string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":`+on+`}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	flag("true")
	shown, _, _ := unitEventOf(t, watching, testkit.Cursor(0), "unit", u.ID)
	flag("false")
	_, later := registerHAAt(t, r.st, strings.Repeat("8", 32), integrationCeiling)
	_, fresh := registerHAAt(t, r.st, strings.Repeat("6", 32), integrationCeiling)
	openUnits(t, r, "", later, nil) // its first stream is after both changes
	for _, c := range []struct {
		who, key string
		resync   bool
	}{
		{"an integration that never streamed", fresh, true},
		{"one whose first stream is after the id", later, true},
		{"one that streamed before the flag and was away", before, false},
	} {
		_, got := replayed(t, r, epoch+"-1", c.key, nil)
		want := 0
		if c.resync {
			want = 1
		}
		if len(got) != want || c.resync && got[0].Kind != "resync" || slices.ContainsFunc(got, func(e testkit.Event) bool { return strings.Contains(e.Data, u.ID) }) {
			t.Errorf("%s was told: %+v", c.who, got)
		}
	}
	if _, got := replayed(t, r, shown.ID, saw, nil); len(got) != 1 || got[0].Kind != "unit_gone" || !strings.Contains(got[0].Data, u.ID) {
		t.Errorf("the one that was sent the unit: %+v", got)
	}
}

// A description put that a patch overtakes is still told as unit: what the
// stream announced last decides, not the write that announces.
func TestUnitStreamOverlappingWrites(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	w := openUnits(t, r, "", owner, nil)
	_, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	// the put has committed and not yet announced when the patch does
	if _, _, err := r.st.PutUnit(t.Context(), i.ID, "boiler", []byte(strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1)), 0); err != nil {
		t.Fatal(err)
	}
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	_, data, _ := unitEventOf(t, w, at, "unit", u.ID)
	if data["label"] != "Pellets" {
		t.Errorf("the description: %v", data)
	}
	w.HasNot(t, at, "the new description as a state", func(e testkit.Event) bool { return e.Kind == "unit_state" })
}

// A stream that falls behind is ended, and its reconnection resumes, told
// the unit once.
func TestUnitStreamFallsBehind(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	w := openUnits(t, r, "", owner, nil)
	ev, _, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	// Published under the stream's lock, which its writer takes for each
	// change: it holds one at most, and the channel the rest.
	h := &r.s.unitStream
	h.mu.Lock()
	for range unitSubscriberBuffer + 2 {
		h.publish(unitChange{id: u.ID, kind: unitStateEvent, was: h.known[u.ID].judged()})
	}
	h.mu.Unlock()
	testkit.Eventually(t, "the end of the stream that fell behind", w.Ended)
	_, got := replayed(t, r, ev.ID, owner, nil)
	if len(got) != 1 || got[0].Kind != "unit_state" || !strings.HasSuffix(got[0].ID, fmt.Sprintf("-%d", unitSubscriberBuffer+2)) {
		t.Errorf("resumed: %+v", got)
	}
}

// An installation id accepted ends the streams also where only the read
// after its commit fails, and so does an attach.
func TestUnitStreamEndsAtAnotherInstance(t *testing.T) {
	t.Parallel()
	const newer = "99999999999999999999999999999999"
	for _, c := range []string{"accepted, the read after it failing", "attached"} {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			r, i, key, u := unitRig(t)
			owner := userToken(t, r.st, "boss", store.RoleOwner)
			w := openUnits(t, r, "", owner, nil)
			unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			if c == "attached" {
				code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/requests", "",
					`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"`+newer+`","url":"http://ha:8123","version":"2026.11.2"}`)
				var req struct{ ID string }
				if testkit.DecodeInto(t, text, &req); code != 201 {
					t.Fatalf("a request: %d %s", code, text)
				}
				if code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/"+req.ID+"/approve", "secret", `{"attach":"`+i.UUID+`"}`); code != 200 {
					t.Fatalf("the attach: %d %s", code, text)
				}
			} else {
				if resp, text := callWith(t, r.ts, "GET", "/api/v1/me", key, "", asFrom(haAnna, LevelView, newer)); resp.StatusCode != 403 {
					t.Fatalf("a call from another installation: %d %s", resp.StatusCode, text)
				}
				if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `CREATE TRIGGER unreadable AFTER UPDATE OF instance_id ON integrations
					BEGIN UPDATE integrations SET version = 'x' WHERE id = NEW.id; END`); err != nil {
					t.Fatal(err)
				}
				if code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/"+i.UUID+"/accept-instance", "secret", ""); code != 500 {
					t.Fatalf("accept: %d %s", code, text)
				}
			}
			testkit.Eventually(t, "the end of the stream", w.Ended)
		})
	}
}

// A restore of a server backup ends the units' streams, the units and
// integrations being the backup's then; here one that restarts nothing.
func TestUnitStreamEndsAtARestore(t *testing.T) {
	t.Parallel()
	r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct{ Backup struct{ UUID string } }
	testkit.DecodeInto(t, text, &made)
	w := openUnits(t, r.rig, "", "secret", nil)
	r.keepAliveByTest()
	body := jsonBody(map[string]any{"key_file": string(keyFile), "scopes": []string{"settings"}})
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(body)); code != 200 {
		t.Fatalf("the restore: %d %s", code, text)
	}
	testkit.Eventually(t, "the end of the stream", w.Ended)
}

// A unit that becomes unavailable is told whole, with the values of that
// write, and again when it returns (D23-A). A client that was away for a
// new label and the loss reads one unit with both.
func TestUnitStreamUnavailable(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	w := openUnits(t, r, "", owner, nil)
	ev, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	patch := func(body string) {
		t.Helper()
		writtenUnit(t, r, "PATCH", unitPath+"/state", key, body)
	}
	mode := func(data map[string]any) any { return data["values"].(map[string]any)["mode"] }

	patch(`{"values":{"mode":"Heizbetrieb"},"available":false}`)
	_, data, at := unitEventOf(t, w, at, "unit_state", u.ID)
	if data["available"] != false || mode(data) != "Heizbetrieb" || data["label"] != "Pelletsheizung" {
		t.Errorf("unavailable with values: %v", data)
	}
	patch(`{"available":true}`)
	last, data, _ := unitEventOf(t, w, at, "unit_state", u.ID)
	if data["available"] != true {
		t.Errorf("available again: %v", data)
	}
	w.HasNot(t, testkit.Cursor(0), "a unit_gone", func(e testkit.Event) bool { return e.Kind == "unit_gone" })
	if ev.ID == last.ID {
		t.Fatalf("no newer id: %q", last.ID)
	}

	writtenUnit(t, r, "PUT", unitPath, key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	patch(`{"values":{"mode":"Standby"},"available":false}`)
	_, got := replayed(t, r, last.ID, owner, nil)
	if len(got) != 1 || got[0].Kind != "unit" {
		t.Fatalf("the replay: %+v", got)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(got[0].Data), &d); err != nil {
		t.Fatal(err)
	}
	if d["label"] != "Pellets" || d["available"] != false || mode(d) != "Standby" {
		t.Errorf("the replayed unit: %v", d)
	}
}

// controlMarks is the control of the first field and action of a unit event.
func controlMarks(data map[string]any) [2]any {
	first := func(list string) any { return data[list].([]any)[0].(map[string]any)["control"] }
	return [2]any{first("fields"), first("actions")}
}

// controlRig is a unitRig with a caller of its own that holds
// units.control, "a user" or "an integration", and set, which gives it the
// capabilities caps.
func controlRig(t *testing.T, who string) (r *rig, key string, u unitWritten, token string, set func(caps ...string)) {
	t.Helper()
	r, i, key, u := unitRig(t)
	r.keepAliveByTest()
	userToken(t, r.st, "boss", store.RoleOwner)
	if who == "a user" {
		if _, err := r.st.AddRole(t.Context(), store.Role{Key: "heating", Name: "Heating", Capabilities: []string{"units.read", "units.control"}}, 0); err != nil {
			t.Fatal(err)
		}
		token = userToken(t, r.st, "hans", "heating")
		set = func(caps ...string) {
			t.Helper()
			if _, err := r.st.UpdateRole(t.Context(), "heating", func(x *store.Role) error { x.Capabilities = caps; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}
	} else {
		other, theirs := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
		token = theirs
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
		set = func(caps ...string) {
			t.Helper()
			if _, err := r.st.SetIntegration(t.Context(), other.UUID, func(x *store.Integration) error { x.MaxCaps = caps; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	return r, key, u, token, set
}

// A caller that loses or gains units.control while its stream is open is
// told its units again at the keep-alive that notices it, with no id; one
// whose units.control stays is told nothing (D24-B). A user by its role,
// an integration by its maximum.
func TestUnitStreamControlChanged(t *testing.T) {
	t.Parallel()
	for _, who := range []string{"a user", "an integration"} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			r, _, u, token, set := controlRig(t, who)
			w := openUnits(t, r, "", token, nil)
			_, data, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			if controlMarks(data) != [2]any{true, true} {
				t.Fatalf("the marks at first: %v", data)
			}
			isUnit := func(e testkit.Event) bool { return e.Kind != "" && !isKeepAlive(e) }
			// quiet is a keep-alive that tells no unit.
			quiet := func(what string) {
				t.Helper()
				at := w.Mark()
				r.keepAlive(what, []eventStream{w}, nil)
				w.HasNot(t, at, "a unit told "+what, isUnit)
			}
			quiet("with nothing changed")
			set("read", "units.read", "units.control")
			quiet("with units.control kept")
			for _, c := range []struct {
				what    string
				caps    []string
				control bool
			}{
				{"without units.control", []string{"read", "units.read"}, false},
				{"with units.control again", []string{"read", "units.read", "units.control"}, true},
			} {
				at := w.Mark()
				set(c.caps...)
				r.keepAlive(c.what, []eventStream{w}, nil)
				got := w.Since(at, isUnit)
				if len(got) != 1 || got[0].Kind != "unit" || got[0].ID != "" {
					t.Fatalf("%s: %+v", c.what, got)
				}
				var d map[string]any
				if err := json.Unmarshal([]byte(got[0].Data), &d); err != nil {
					t.Fatal(err)
				}
				if d["id"] != u.ID || controlMarks(d) != [2]any{c.control, c.control} {
					t.Errorf("%s: %v", c.what, d)
				}
				quiet("again " + c.what)
			}
		})
	}
}

// endUnitStreams ends every units stream, as one that fell behind is, and
// waits for the end of w.
func endUnitStreams(t *testing.T, r *rig, w eventStream) {
	t.Helper()
	h := &r.s.unitStream
	h.mu.Lock()
	for ch, gone := range h.subs {
		delete(h.subs, ch)
		close(gone)
	}
	h.mu.Unlock()
	testkit.Eventually(t, "the end of the stream", w.Ended)
}

// A resume after units.control was gained or lost tells the units again,
// before the replay and with no id, to every client of the key with an id
// from before; one whose units.control stays is told the changes alone
// (D24-B).
func TestUnitStreamControlChangedAway(t *testing.T) {
	t.Parallel()
	for _, who := range []string{"a user", "an integration"} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			r, key, u, token, set := controlRig(t, who)
			w := openUnits(t, r, "", token, nil)
			ev, _, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			endUnitStreams(t, r, w)
			// resume is what a client that resumes from last is sent, each
			// event as its kind, whether it has an id, and its marks.
			resume := func(last string) ([]string, string) {
				t.Helper()
				w, got := replayed(t, r, last, token, nil)
				endUnitStreams(t, r, w)
				var told []string
				newest := last
				for _, e := range got {
					var d map[string]any
					if err := json.Unmarshal([]byte(e.Data), &d); err != nil || d["id"] != u.ID {
						t.Fatalf("an event of the resume: %v %+v", err, e)
					}
					told = append(told, fmt.Sprintf("%s %v %v", e.Kind, e.ID != "", controlMarks(d)))
					if e.ID != "" {
						newest = e.ID
					}
				}
				return told, newest
			}
			check := func(what, last string, want ...string) string {
				t.Helper()
				got, newest := resume(last)
				if !slices.Equal(got, want) {
					t.Errorf("%s: %q, want %q", what, got, want)
				}
				return newest
			}
			change := func(mode string) {
				t.Helper()
				writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"`+mode+`"}}`)
			}

			check("with nothing changed", ev.ID)
			set("read", "units.read")
			change("Heizbetrieb")
			check("without units.control", ev.ID, "unit false [false false]", "unit_state true [false false]")
			newest := check("a second client of the key", ev.ID, "unit false [false false]", "unit_state true [false false]")
			change("Standby")
			newest = check("from an id the loss was told before", newest, "unit_state true [false false]")
			set("read", "units.read", "units.control")
			check("with units.control again", newest, "unit false [true true]")

			// A change that an open stream saw counts for a client that
			// was away, too.
			w = openUnits(t, r, "", token, nil)
			ev, _, _ = unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			set("read", "units.read")
			r.keepAlive("without units.control", []eventStream{w}, nil)
			endUnitStreams(t, r, w)
			check("after another client saw the loss", ev.ID, "unit false [false false]")
		})
	}
}

// remembered is the uuids the stream remembers as sent, over all callers.
func remembered(r *rig) []string {
	h := &r.s.unitStream
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, t := range h.told {
		out = slices.AppendSeq(out, maps.Keys(t.units))
	}
	slices.Sort(out)
	return out
}

func deleteUnit(t *testing.T, r *rig, path, key string) {
	t.Helper()
	if code, text := callAPI(t, r.ts, "DELETE", path, key, ""); code != 200 {
		t.Fatalf("delete %s: %d %s", path, code, text)
	}
}

// A second stream has seen the loss of units.control and been sent events
// without it, while a first one, not yet at its keep-alive, still sends the
// old marks: a resume from the id the first one sent tells the units again.
func TestUnitStreamControlChangedBetweenStreams(t *testing.T) {
	t.Parallel()
	for _, who := range []string{"a user", "an integration"} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			r, key, u, token, set := controlRig(t, who)
			first := openUnits(t, r, "", token, nil)
			_, _, at := unitEventOf(t, first, testkit.Cursor(0), "unit", u.ID)
			// past the integration's write, which nudges the streams
			set("read", "units.read")
			second := openUnits(t, r, "", token, nil)
			_, _, secondAt := unitEventOf(t, second, testkit.Cursor(0), "unit", u.ID)
			writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
			stale, data, _ := unitEventOf(t, first, at, "unit_state", u.ID)
			if controlMarks(data) != [2]any{true, true} {
				t.Fatalf("the first stream is past its keep-alive: %v", data)
			}
			unitEventOf(t, second, secondAt, "unit_state", u.ID)
			endUnitStreams(t, r, first)
			_, got := replayed(t, r, stale.ID, token, nil)
			if len(got) != 1 || got[0].Kind != "unit" || got[0].ID != "" || !strings.Contains(got[0].Data, `"control":false`) {
				t.Errorf("the resume: %+v", got)
			}
		})
	}
}

// A unit sent on connect alone, or told again at a keep-alive alone, is one
// the caller is told gone.
func TestUnitStreamGoneOfAUnitSentOnce(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"on connect", "told again"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			r, key, u, token, set := controlRig(t, "a user")
			w := openUnits(t, r, "", token, nil)
			_, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			if how == "told again" {
				// as if the connect had not recorded it
				h := &r.s.unitStream
				h.mu.Lock()
				for _, told := range h.told {
					clear(told.units)
				}
				h.mu.Unlock()
				set("read", "units.read")
				r.keepAlive("without units.control", []eventStream{w}, nil)
			}
			deleteUnit(t, r, unitPath, key)
			unitEventOf(t, w, at, "unit_gone", u.ID)
		})
	}
}

// A removed unit is remembered while a change of the ring names it, however
// many clients were told it is gone, and forgotten after.
func TestUnitStreamForgetsGoneUnits(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	gone := writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
	w := openUnits(t, r, "", owner, nil)
	ev, _ := w.Await(t, testkit.Cursor(0), "the state's id", func(e testkit.Event) bool { return e.ID != "" })
	endUnitStreams(t, r, w)
	deleteUnit(t, r, unitPath+"2", key)
	for range 2 {
		w, got := replayed(t, r, ev.ID, owner, nil)
		if len(got) != 1 || got[0].Kind != "unit_gone" || !strings.Contains(got[0].Data, gone.ID) {
			t.Errorf("a client of the key: %+v", got)
		}
		endUnitStreams(t, r, w)
	}
	want := []string{u.ID, gone.ID}
	slices.Sort(want)
	for range replaySize - 1 {
		r.s.unitChanged(t.Context(), u.ID)
	}
	if got := remembered(r); !slices.Equal(got, want) {
		t.Errorf("with the removal in the ring: %q, want %q", got, want)
	}
	r.s.unitChanged(t.Context(), u.ID)
	if got := remembered(r); !slices.Equal(got, []string{u.ID}) {
		t.Errorf("with the removal dropped: %q", got)
	}
}

// A stream that reaches a change the ring has dropped ends, sending none of
// what is queued, and its client starts over.
func TestUnitStreamBehindTheRing(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	w := openUnits(t, r, "", owner, nil)
	ev, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	h := &r.s.unitStream
	h.mu.Lock()
	for range replaySize + unitSubscriberBuffer {
		h.publish(unitChange{id: u.ID, kind: unitStateEvent, was: h.known[u.ID].judged()})
	}
	h.mu.Unlock()
	testkit.Eventually(t, "the end of the stream", w.Ended)
	w.HasNot(t, at, "a change the ring dropped", func(e testkit.Event) bool { return e.Kind != "" })
	_, got := replayed(t, r, ev.ID, owner, nil)
	if len(got) != 2 || got[0].Kind != "resync" {
		t.Errorf("resumed: %+v", got)
	}
}

// Past maxTracked callers those with no stream are forgotten, and start
// over; one with a stream is kept.
func TestUnitStreamForgetsCallers(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	away := userToken(t, r.st, "boss", store.RoleOwner)
	stays := userToken(t, r.st, "boss2", store.RoleOwner)
	r.keepAliveByTest()
	w := openUnits(t, r, "", away, nil)
	ev, _, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	endUnitStreams(t, r, w)
	testkit.Eventually(t, "the stream's end counted", func() bool {
		h := &r.s.unitStream
		h.mu.Lock()
		defer h.mu.Unlock()
		for _, told := range h.told {
			if told.streams != 0 {
				return false
			}
		}
		return true
	})
	open := openUnits(t, r, "", stays, nil)
	unitEventOf(t, open, testkit.Cursor(0), "unit", u.ID)
	h := &r.s.unitStream
	h.mu.Lock()
	for i := range maxTracked {
		h.told[unitCaller{token: fmt.Sprint(i)}] = &unitTold{}
	}
	h.mu.Unlock()
	userToken(t, r.st, "boss3", store.RoleOwner)
	third := userToken(t, r.st, "boss4", store.RoleOwner)
	unitEventOf(t, openUnits(t, r, "", third, nil), testkit.Cursor(0), "unit", u.ID)
	h.mu.Lock()
	kept := len(h.told)
	h.mu.Unlock()
	if kept != 2 {
		t.Errorf("callers kept, the open stream's and the new one: %d", kept)
	}
	if _, got := replayed(t, r, ev.ID, away, nil); len(got) == 0 || got[0].Kind != "resync" {
		t.Errorf("a forgotten caller: %+v", got)
	}
}

// Two users an integration's key acts for are two callers: one who was sent
// no unit is told none gone, whatever the other was sent.
func TestUnitStreamCallersActedFor(t *testing.T) {
	t.Parallel()
	r, i, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	instance := strings.Repeat("9", 32)
	_, other := registerHAAt(t, r.st, instance, integrationCeiling)
	anna, bruno := asFrom(haAnna, LevelControl, instance), asFrom(haBruno, LevelControl, instance)
	r.keepAliveByTest()
	epoch := epochOf(t, r, owner)
	flag := func(on string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":`+on+`}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	away := openUnits(t, r, "", other, bruno)
	// its answer's headers come after it subscribed
	endUnitStreams(t, r, away)
	flag("true")
	seeing := openUnits(t, r, "", other, anna)
	unitEventOf(t, seeing, testkit.Cursor(0), "unit", u.ID)
	flag("false")
	if _, got := replayed(t, r, epoch+"-1", other, bruno); slices.ContainsFunc(got, func(e testkit.Event) bool { return strings.Contains(e.Data, u.ID) }) {
		t.Errorf("the other user was told: %+v", got)
	}
}

// A narrower maximum nudges the integration's streams, which tell their
// units again without waiting for the keep-alive.
func TestUnitStreamControlChangedByTheMaximum(t *testing.T) {
	t.Parallel()
	r, i, _, u := unitRig(t)
	other, token := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	w := openUnits(t, r, "", token, nil)
	_, _, at := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+other.UUID, "secret", `{"max_caps":["read","units.read"]}`); code != 200 {
		t.Fatalf("the maximum: %d %s", code, text)
	}
	if _, data, _ := unitEventOf(t, w, at, "unit", u.ID); controlMarks(data) != [2]any{false, false} {
		t.Errorf("told again: %v", data)
	}
}

// wasToldGone fails unless got takes the unit id away.
func wasToldGone(t *testing.T, got []testkit.Event, id string) {
	t.Helper()
	if !slices.ContainsFunc(got, func(e testkit.Event) bool { return e.Kind == "unit_gone" && strings.Contains(e.Data, id) }) {
		t.Errorf("a client keeps a unit that is gone: %+v", got)
	}
}

// A client that reads a new unit from the resend of a resume, or from an
// event of a replay that carries no id, and is cut off before the next id,
// is told gone when the unit is deleted before it resumes.
func TestUnitStreamGoneAfterACut(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the resend", "an event without an id"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			r, key, u, token, set := controlRig(t, "a user")
			w := openUnits(t, r, "", token, nil)
			ev, _, _ := unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
			endUnitStreams(t, r, w)
			if how == "the resend" {
				set("read", "units.read")
			} else {
				r.s.unitChanged(t.Context(), u.ID)
			}
			made := writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
			r.s.unitChanged(t.Context(), u.ID)
			w, got := replayed(t, r, ev.ID, token, nil)
			endUnitStreams(t, r, w)
			// what the client reads before it is cut off has no id
			at := slices.IndexFunc(got, func(e testkit.Event) bool { return strings.Contains(e.Data, made.ID) })
			if at < 0 || slices.ContainsFunc(got[:at+1], func(e testkit.Event) bool { return e.ID != "" }) {
				t.Fatalf("the new unit before any id: %+v", got)
			}
			deleteUnit(t, r, unitPath+"2", key)
			_, got = replayed(t, r, ev.ID, token, nil)
			wasToldGone(t, got, made.ID)
		})
	}
}

// firstLines is the first n lines a stream sends.
func firstLines(t *testing.T, r *rig, query, token string, n int) []string {
	t.Helper()
	resp, _ := testkit.Request(t, r.ts.URL, "GET", unitStreamPath+query, token, "",
		testkit.WithoutContentType(), testkit.OpenBody())
	defer resp.Body.Close()
	rd := bufio.NewScanner(resp.Body)
	var lines []string
	for len(lines) < n && rd.Scan() {
		lines = append(lines, rd.Text())
	}
	return lines
}

// A caller the server does not know comes with the newest id, is told to
// start over and is cut off before the last unit, the only one with an id.
// The resync has an EventSource forget its id, and the same id sent again
// starts over again.
func TestUnitStreamResyncCutOff(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	r.keepAliveByTest()
	second := writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
	w := openUnits(t, r, "", owner, nil)
	ev, _ := w.Await(t, testkit.Cursor(0), "the state's id", func(e testkit.Event) bool { return e.ID != "" })
	endUnitStreams(t, r, w)
	h := &r.s.unitStream
	h.mu.Lock()
	clear(h.told)
	h.mu.Unlock()
	if got := firstLines(t, r, "?last_event_id="+ev.ID, owner, 2); !slices.Equal(got, []string{"id:", "event: resync"}) {
		t.Fatalf("the resync: %q", got)
	}
	for _, c := range []struct {
		who, last string
		resync    bool
	}{
		{"the old id again", ev.ID, true},
		{"no id, as an EventSource sends after the empty one", "", false},
	} {
		w, got := replayed(t, r, c.last, owner, nil)
		endUnitStreams(t, r, w)
		want := []string{"unit " + u.ID, "unit " + second.ID}
		if c.resync {
			want = append([]string{"resync "}, want...)
		}
		var told []string
		for _, e := range got {
			var d struct{ ID string }
			if err := json.Unmarshal([]byte(e.Data), &d); err != nil {
				t.Fatal(err)
			}
			told = append(told, e.Kind+" "+d.ID)
		}
		if !slices.Equal(told, want) {
			t.Errorf("%s: %q, want %q", c.who, told, want)
		}
	}
}

// A label of a unit, or of an item of it, set or removed sends the unit to
// the subscribers who see it, named in the language of each; one that does
// not see it is sent nothing, and a write that changes nothing nothing.
func TestUnitStreamOfALabel(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	barrierI, barrier := registerHAAt(t, r.st, strings.Repeat("8", 32), integrationCeiling)
	// The third integration's unit, shown to the others: a change of it
	// that a stream has says that it has had the changes before it.
	mark := writtenUnit(t, r, "PUT", unitPath, barrier, `{"kind":"heat_source","lang":"de"}`)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+barrierI.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	label := func(method, path, body string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, method, path, owner, body); code != 200 {
			t.Fatalf("%s %s: %d %s", method, path, code, text)
		}
	}
	// a label set before the streams open, so that each reads the labels
	// once before the writes
	label("PUT", itemLabels(u.ID, "group:circuit")+"/default", `{"label":"Kreis"}`)
	// no keep-alive reads the labels again
	r.keepAliveByTest()
	de := openUnits(t, r, "?lang=de", owner, nil)
	en := openUnits(t, r, "?lang=en", owner, nil)
	source := openUnits(t, r, "", key, nil)
	hidden := openUnits(t, r, "", other, nil)
	for _, w := range []eventStream{de, en} {
		unitEventOf(t, w, testkit.Cursor(0), "unit", u.ID)
	}
	for _, w := range []eventStream{source, hidden} {
		unitEventOf(t, w, testkit.Cursor(0), "unit", mark.ID)
	}
	name := func(data map[string]any, item string) any {
		if item == "" {
			return data["label"]
		}
		return data["fields"].([]any)[0].(map[string]any)["label"]
	}
	// told waits for the unit on both streams that see it, each with its name.
	told := func(item string, from []testkit.Cursor, inDE, inEN string) {
		t.Helper()
		for i, c := range []struct {
			w    eventStream
			want string
		}{{de, inDE}, {en, inEN}} {
			_, data, _ := unitEventOf(t, c.w, from[i], "unit", u.ID)
			if name(data, item) != c.want {
				t.Errorf("%q: %v, want %q", item, name(data, item), c.want)
			}
		}
	}
	marks := func() []testkit.Cursor { return []testkit.Cursor{de.Mark(), en.Mark()} }
	for _, c := range []struct{ item, sourceDE, sourceEN string }{
		{"", "Pelletsheizung", "Pellet boiler"},
		{"field:mode", "Betriebswahl", "Mode"},
	} {
		path := itemLabels(u.ID, c.item) + "/de"
		at := marks()
		label("PUT", path, `{"label":"Mein Name"}`)
		told(c.item, at, "Mein Name", c.sourceEN)
		at = marks()
		label("DELETE", path, "")
		told(c.item, at, c.sourceDE, c.sourceEN)
	}
	// The same label again, and one not there removed: nothing.
	label("PUT", itemLabels(u.ID, "group:circuit")+"/default", `{"label":"Kreis"}`)
	label("DELETE", itemLabels(u.ID, "")+"/de", "")
	quiet := marks()
	label("PUT", itemLabels(u.ID, "group:circuit")+"/default", `{"label":"Kreis"}`)
	label("DELETE", itemLabels(u.ID, "")+"/de", "")
	writtenUnit(t, r, "PATCH", unitPath+"/state", barrier, `{"available":false}`)
	for i, w := range []eventStream{de, en} {
		unitEventOf(t, w, quiet[i], "unit_state", mark.ID)
		w.HasNot(t, quiet[i], "a unit of a write that changed nothing", func(e testkit.Event) bool {
			return strings.Contains(e.Data, u.ID)
		})
	}
	for _, w := range []eventStream{source, hidden} {
		unitEventOf(t, w, testkit.Cursor(0), "unit_state", mark.ID)
		noUnitEvents(t, w, testkit.Cursor(0), "one who does not see it", u.ID)
	}
}
