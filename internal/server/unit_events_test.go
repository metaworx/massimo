// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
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
	if _, data, _ := unitEventOf(t, de, next, "unit_gone", u.ID); data["reason"] != "removed" {
		t.Errorf("the deleted unit: %v", data)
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
	flag(barrierI, "true")
	r.keepAliveByTest()
	source := openUnits(t, r, "", key, nil)
	hidden := openUnits(t, r, "", other, nil)
	for _, w := range []eventStream{source, hidden} {
		unitEventOf(t, w, testkit.Cursor(0), "unit", mark.ID)
	}
	n := 0
	passed := func(w eventStream, from testkit.Cursor) testkit.Cursor {
		t.Helper()
		n++
		writtenUnit(t, r, "PATCH", unitPath+"/state", barrier, `{"available":`+[]string{"true", "false"}[n%2]+`}`)
		kind := []string{"unit_state", "unit_gone"}[n%2]
		_, _, next := unitEventOf(t, w, from, kind, mark.ID)
		return next
	}
	// A keep-alive takes the caller anew, which keeps the same rules.
	r.keepAlive("before the changes", []eventStream{source, hidden}, nil)
	from := hidden.Mark()
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Heizbetrieb"}}`)
	writtenUnit(t, r, "PUT", unitPath, key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	r.s.unitChanged(t.Context(), u.ID)
	passed(hidden, from)
	noUnitEvents(t, source, testkit.Cursor(0), "its source", u.ID)
	noUnitEvents(t, hidden, testkit.Cursor(0), "an integration without the flag", u.ID)

	// The flag: the other integration gets the unit, its source never.
	from = hidden.Mark()
	flag(i, "true")
	_, data, from := unitEventOf(t, hidden, from, "unit", u.ID)
	if data["label"] != "Pellets" {
		t.Errorf("the unit shown: %v", data)
	}
	flag(i, "false")
	if _, data, _ := unitEventOf(t, hidden, from, "unit_gone", u.ID); data["reason"] != "removed" {
		t.Errorf("the unit hidden: %v", data)
	}
	passed(source, source.Mark())
	noUnitEvents(t, source, testkit.Cursor(0), "its source", u.ID)

	// A replay hides what its caller may not see now.
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	replay := openUnits(t, r, "?last_event_id="+epochOf(t, r, owner)+"-0", other, nil)
	passed(replay, testkit.Cursor(0))
	replay.HasNot(t, testkit.Cursor(0), "a unit event with the content of a hidden unit", func(e testkit.Event) bool {
		return e.Kind != "unit_gone" && strings.Contains(e.Data, u.ID)
	})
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

// A disabled or revoked integration's units are told unavailable; enabled
// again they stay so until their source says otherwise (D21-A).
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
			_, data, at := unitEventOf(t, w, at, "unit_gone", u.ID)
			if data["reason"] != "unavailable" {
				t.Errorf("the reason: %v", data)
			}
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
