// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	goruntime "runtime"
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

// Heating units in apartments (apartment_units_api.go, unitVisible; AP
// HeatSource v1.3, Block 9): the routes that put a unit into an apartment and
// take it out, and what a user limited to apartments sees, reads, follows and
// commands of the units of its apartments.

const (
	tenant = "tenant" // reads and commands units
	looker = "looker" // reads units only
)

// unitWorld is the view rig with a moving clock, a source with the units "a"
// and "b", "a" in the apartment "casa" and "b" in "other".
type unitWorld struct {
	viewRig
	clock  *testkit.Clock
	source store.Integration
	key    string // the source's
	owner  string
	a, b   string // the units' ids
}

func startUnitWorld(t *testing.T) unitWorld {
	t.Helper()
	return startUnitWorldWith(t, nil)
}

// startUnitWorldWith is startUnitWorld with the server's options changed by
// tweak first (none for nil).
func startUnitWorldWith(t *testing.T, tweak func(*Options)) unitWorld {
	t.Helper()
	clock := testkit.NewClock(time.Now())
	w := unitWorld{viewRig: startViewRigWith(t, clock, tweak), clock: clock}
	w.scopeWorld(t)
	ctx := t.Context()
	for key, caps := range map[string][]string{
		tenant: {"read", "setpoint", "preferences", "guests", "units.read", "units.control"},
		looker: {"read", "units.read"},
	} {
		if _, err := w.st.AddRole(ctx, store.Role{Key: key, Guest: true, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	w.owner = userToken(t, w.st, "boss", store.RoleOwner)
	w.source, w.key = registerHA(t, w.st, integrationCeiling)
	w.a = writtenUnit(t, w.rig, "PUT", "/api/v1/units/a", w.key, cmdDesc).ID
	w.b = writtenUnit(t, w.rig, "PUT", "/api/v1/units/b", w.key, cmdDesc).ID
	w.assign(t, "casa", w.a)
	w.assign(t, "other", w.b)
	return w
}

func (w unitWorld) assign(t *testing.T, apt, unit string) {
	t.Helper()
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/apartments/"+apt+"/units/"+unit, w.owner, ""); code != 200 {
		t.Fatalf("assign: %d %s", code, text)
	}
}

// listed are the ids of the units the key's caller lists, sorted.
func (w unitWorld) listed(t *testing.T, key string) []string {
	t.Helper()
	var out []string
	for _, u := range unitsOf(t, w.rig, key, nil) {
		out = append(out, u.ID)
	}
	slices.Sort(out)
	return out
}

// sees fails unless the key's caller lists and reads exactly the units of
// want among a and b, and commands the others as units that are not there.
func (w unitWorld) sees(t *testing.T, who, key string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := w.listed(t, key); !slices.Equal(got, want) {
		t.Errorf("%s lists %v, want %v", who, got, want)
	}
	for _, id := range []string{w.a, w.b} {
		code, text := callAPI(t, w.ts, "GET", "/api/v1/units/"+id, key, "")
		if slices.Contains(want, id) {
			if code != 200 {
				t.Errorf("%s reads %s: %d %s", who, id, code, text)
			}
			continue
		}
		if code != 404 || answerCode(text) != "unit_unknown" {
			t.Errorf("%s reads the hidden %s: %d %s", who, id, code, text)
		}
		code, text = callAPI(t, w.ts, "POST", "/api/v1/units/"+id+"/set", key, `{"field":"eco","value":false}`)
		if code != 404 && code != 403 || code == 404 && answerCode(text) != "unit_unknown" {
			t.Errorf("%s sets the hidden %s: %d %s", who, id, code, text)
		}
	}
}

// ready has the source heard and just gone, so that commands are taken.
func (w unitWorld) ready() {
	w.s.hearSource(context.Background(), w.source.ID)
	d := &w.s.unitCmds
	d.leave(d.join(w.source.ID), w.clock.Now())
}

func (w unitWorld) setEco(t *testing.T, key, unit string) (int, string) {
	t.Helper()
	return callAPI(t, w.ts, "POST", "/api/v1/units/"+unit+"/set", key, `{"field":"eco","value":false}`)
}

// The routes need apartments and sight of the unit; a lost unit is taken out
// without sight; the apartment lists the units its caller sees.
func TestApartmentUnitAssignment(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	// kay holds read and apartments, no units.read
	blind := w.keeper
	path := "/api/v1/apartments/casa/units/"
	units := func(key string) (out []apartmentUnitView) {
		t.Helper()
		code, text := callAPI(t, w.ts, "GET", "/api/v1/apartments/casa", key, "")
		var d apartmentDetail
		if code != 200 || json.Unmarshal([]byte(text), &d) != nil || d.Units == nil {
			t.Fatalf("casa: %d %s", code, text)
		}
		return d.Units
	}
	refused := func(method, id, key string, status int, code string) {
		t.Helper()
		got, text := callAPI(t, w.ts, method, path+id, key, "")
		if got != status || answerCode(text) != code {
			t.Errorf("%s %s: %d %s, want %d %s", method, id, got, text, status, code)
		}
	}

	if got := units(w.owner); len(got) != 1 || got[0].UnitUID != w.a || got[0].Lost {
		t.Errorf("casa's units: %+v", got)
	}
	code, text := callAPI(t, w.ts, "GET", "/api/v1/apartments", w.owner, "")
	if code != 200 || !strings.Contains(text, w.a) || !strings.Contains(text, w.b) {
		t.Errorf("the list: %d %s", code, text)
	}
	// without sight: not told, not handed out, not taken, and no word of
	// whether the apartment holds it
	if got := units(blind); len(got) != 0 {
		t.Errorf("without units.read: %+v", got)
	}
	refused("PUT", w.b, blind, 404, "unit_unknown")
	refused("DELETE", w.a, blind, 404, "unit_unknown")
	refused("DELETE", w.b, blind, 404, "unit_unknown")
	// without apartments
	viewer := userToken(t, w.st, "vic", store.RoleViewer)
	refused("PUT", w.b, viewer, 403, "capability_required")
	refused("DELETE", w.a, viewer, 403, "capability_required")
	// a scoped user finds neither route
	_, guest := w.guest(t, "gus", looker, 0)
	refused("PUT", w.b, guest, 404, "")
	refused("DELETE", w.a, guest, 404, "")

	refused("PUT", "01a28c24-0000-7000-8000-000000000009", w.owner, 404, "unit_unknown")
	refused("DELETE", w.b, w.owner, 404, "apartment_unit_absent")
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/apartments/nowhere/units/"+w.a, w.owner, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("no apartment: %d %s", code, text)
	}
	w.assign(t, "casa", w.a) // again: no change

	// the change lines are the unit's, and name the apartment
	lines := unitLines(t, w.rig, unitReader{who: "the owner", key: w.owner}, "&kind=unit_change")
	if len(lines) != 2 || lines[0].Summary["action"] != "apartment.unit_add" || lines[0].Summary["apartment"] != "casa" || lines[0].Summary["unit"] != w.a {
		t.Errorf("the lines: %+v", lines)
	}
	if code, text := callAPI(t, w.ts, "GET", "/api/v1/log?limit=1000", blind, ""); code != 200 || strings.Contains(text, "apartment.unit_add") {
		t.Errorf("a holder of read without sight reads the line: %d %s", code, text)
	}

	if code, text := callAPI(t, w.ts, "DELETE", path+w.a, w.owner, ""); code != 200 || strings.Contains(text, w.a) {
		t.Fatalf("taken out: %d %s", code, text)
	}
	w.assign(t, "casa", w.a)
	// a deleted unit is lost: told to every holder of apartments, and taken
	// out without sight
	if code, text := callAPI(t, w.ts, "DELETE", "/api/v1/units/a", w.key, ""); code != 200 {
		t.Fatalf("the source's delete: %d %s", code, text)
	}
	if got := units(blind); len(got) != 1 || !got[0].Lost || got[0].UnitUID != w.a {
		t.Errorf("the lost unit: %+v", got)
	}
	refused("PUT", w.a, w.owner, 404, "unit_unknown")
	if code, text := callAPI(t, w.ts, "DELETE", path+w.a, blind, ""); code != 200 || strings.Contains(text, w.a) {
		t.Errorf("the lost unit taken out: %d %s", code, text)
	}
}

// A guest sees the units of the apartments of a stay that holds now, and no
// other, while the apartment has a room of its scope.
func TestScopedUnitReads(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	_, key := w.guest(t, "gina", tenant, 0)
	w.sees(t, "a guest without a stay", key)

	at := func(h time.Duration) string { return w.clock.Now().Add(h).In(zurich).Format(store.LocalLayout) }
	if _, err := w.st.AddStay(t.Context(), "casa", "gina", at(time.Hour), at(3*time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	w.sees(t, "before the stay", key)
	w.clock.Add(2 * time.Hour)
	w.sees(t, "during the stay", key, w.a)
	w.clock.Add(2 * time.Hour)
	w.sees(t, "after the stay", key)

	w.stayNow(t, w.clock.Now(), "casa", "gina")
	w.sees(t, "again", key, w.a)
	// an apartment with units and no room shows nothing (D48-A)
	if _, err := w.st.AddApartment(t.Context(), store.Apartment{Key: "bare"}, 0); err != nil {
		t.Fatal(err)
	}
	w.assign(t, "bare", w.b)
	w.stayNow(t, w.clock.Now(), "bare", "gina")
	w.sees(t, "with an apartment of no room", key, w.a)
	// a lost unit is none
	if code, text := callAPI(t, w.ts, "DELETE", "/api/v1/units/a", w.key, ""); code != 200 {
		t.Fatalf("the source's delete: %d %s", code, text)
	}
	if got := w.listed(t, key); len(got) != 0 {
		t.Errorf("after the delete: %v", got)
	}
}

// A user bounded by its maker sees a unit only where its maker holds it too
// (D13-B), and none once the maker is removed.
func TestScopedUnitBoundByMaker(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, ginaKey := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	// of no guest role and with no stay: bounded alone
	vera, veraKey := w.guest(t, "vera", store.RoleViewer, gina.ID)
	w.sees(t, "the maker", ginaKey, w.a)
	w.sees(t, "the made user", veraKey, w.a)
	// a stay of its own in an apartment its maker holds nothing of
	w.stayNow(t, w.clock.Now(), "other", vera.Name)
	w.sees(t, "with a stay its maker lacks", veraKey)
	w.stayNow(t, w.clock.Now(), "casa", vera.Name)
	w.sees(t, "with a stay its maker shares", veraKey, w.a)
	if err := w.st.DeleteUser(t.Context(), gina.Name, 0); err != nil {
		t.Fatal(err)
	}
	w.sees(t, "with its maker removed", veraKey)
}

// A call through an integration for a user linked to a guest is held to the
// guest's units, and the source's own calls see none.
func TestScopedUnitsThroughAnIntegration(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, _ := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	other, key := registerHAAt(t, w.st, strings.Repeat("9", 32), integrationCeiling)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+w.source.UUID, w.owner, `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	h := asFrom(haAnna, LevelControl, strings.Repeat("9", 32))
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/me", key, "", h); resp.StatusCode != 200 {
		t.Fatalf("the user of the integration: %d %s", resp.StatusCode, text)
	}
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+other.UUID+"/users/"+haAnna, w.owner, `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	got := unitsOf(t, w.rig, key, h)
	if len(got) != 1 || got[0].ID != w.a {
		t.Errorf("through an integration: %+v", got)
	}
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/units/"+w.b, key, "", h); resp.StatusCode != 404 {
		t.Errorf("through an integration, the hidden unit: %d %s", resp.StatusCode, text)
	}
	if got := unitsOf(t, w.rig, w.key, as(haAnna, LevelControl)); len(got) != 0 {
		t.Errorf("the source: %+v", got)
	}
}

// A guest commands the units it sees where its role controls them, reads its
// own command while it sees the unit, and has at most 3 waiting.
func TestScopedUnitCommands(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, ginaKey := w.guest(t, "gina", tenant, 0)
	gus, gusKey := w.guest(t, "gus", tenant, 0)
	lou, louKey := w.guest(t, "lou", looker, 0)
	stay := w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.stayNow(t, w.clock.Now(), "casa", gus.Name)
	w.stayNow(t, w.clock.Now(), "casa", lou.Name)
	w.ready()

	if code, text := w.setEco(t, louKey, w.a); code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("a role without units.control: %d %s", code, text)
	}
	if code, text := w.setEco(t, ginaKey, w.b); code != 404 || answerCode(text) != "unit_unknown" {
		t.Errorf("the unit of another apartment: %d %s", code, text)
	}
	var first unitAccepted
	for i := range 3 {
		code, text := w.setEco(t, ginaKey, w.a)
		var a unitAccepted
		if code != 202 || json.Unmarshal([]byte(text), &a) != nil {
			t.Fatalf("command %d: %d %s", i, code, text)
		}
		if i == 0 {
			first = a
		}
	}
	if code, text := w.setEco(t, ginaKey, w.a); code != 409 || answerCode(text) != "unit_own_command_limit" {
		t.Errorf("the fourth: %d %s", code, text)
	}
	// its own cap alone: another guest and the house still command
	for who, key := range map[string]string{"another guest": gusKey, "the owner": w.owner} {
		if code, text := w.setEco(t, key, w.a); code != 202 {
			t.Errorf("%s: %d %s", who, code, text)
		}
	}
	read := func(key string) (int, string) {
		t.Helper()
		return callAPI(t, w.ts, "GET", "/api/v1/commands/"+first.ID, key, "")
	}
	if code, text := read(ginaKey); code != 200 || strings.Contains(text, w.a) || strings.Contains(text, "request") {
		t.Errorf("its own command: %d %s", code, text)
	}
	for who, key := range map[string]string{"another guest": gusKey, "a reader": louKey} {
		if code, text := read(key); code != 404 || answerCode(text) != "command_unknown" {
			t.Errorf("%s reads it: %d %s", who, code, text)
		}
	}
	if _, err := w.st.RemoveApartmentUnit(t.Context(), "casa", w.a, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := read(ginaKey); code != 404 || answerCode(text) != "command_unknown" {
		t.Errorf("after the unit was taken out: %d %s", code, text)
	}
	w.assign(t, "casa", w.a)
	if _, _, err := w.st.EndStay(t.Context(), "casa", "gina", stay.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := w.setEco(t, ginaKey, w.a); code != 404 || answerCode(text) != "unit_unknown" {
		t.Errorf("after the stay: %d %s", code, text)
	}
}

// A guest reads no line and no alert of a unit (D47-A), its own command's
// among them.
func TestScopedUnitLogHidden(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, key := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.ready()
	code, text := w.setEco(t, key, w.a)
	var a unitAccepted
	if code != 202 || json.Unmarshal([]byte(text), &a) != nil {
		t.Fatalf("the command: %d %s", code, text)
	}
	if code, text := callAPI(t, w.ts, "POST", "/api/v1/units/"+w.a+"/commands/"+a.ID, w.key, `{"ok":false,"error":"no"}`); code != 200 {
		t.Fatalf("the refusal: %d %s", code, text)
	}
	owner := unitReader{who: "the owner", key: w.owner}
	all := unitLines(t, w.rig, owner, "")
	i := slices.IndexFunc(all, func(e event) bool { return e.Kind == "unit_refused" })
	if i < 0 {
		t.Fatalf("no line of the refusal: %+v", all)
	}
	guest := unitReader{who: "the guest", key: key}
	if got := unitLines(t, w.rig, guest, ""); len(got) != 0 {
		t.Errorf("the guest's log: %+v", got)
	}
	if alerts, _ := alertsAs(t, w.rig, guest); slices.ContainsFunc(alerts, func(v alertView) bool { return slices.Contains(unitLogKinds, v.Kind) }) {
		t.Errorf("the guest's alerts: %+v", alerts)
	}

	// an unanswered command is the house's alert, which the guest neither
	// reads nor settles
	w.ready()
	if code, text := w.setEco(t, key, w.a); code != 202 {
		t.Fatalf("the second command: %d %s", code, text)
	}
	w.clock.Add(2 * time.Minute)
	var id int64
	testkit.Eventually(t, "the owner's alert", func() bool {
		alerts, _ := alertsAs(t, w.rig, owner)
		i := slices.IndexFunc(alerts, func(v alertView) bool { return v.Kind == "unit_unanswered" })
		if i >= 0 {
			id = alerts[i].ID
		}
		return i >= 0
	})
	if alerts, _ := alertsAs(t, w.rig, guest); slices.ContainsFunc(alerts, func(v alertView) bool { return slices.Contains(unitLogKinds, v.Kind) }) {
		t.Errorf("the guest's alerts of an unanswered command: %+v", alerts)
	}
	if code, text := callAPI(t, w.ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(id, 10)+"/settle", key, ""); code != 404 {
		t.Errorf("the guest settles it: %d %s", code, text)
	}
}

// A guest's stream has the units of its apartment alone, ids of its own, no
// resume, and ends at the end of its stay or when its scope changes, before
// any event of what it lost.
func TestScopedUnitStream(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, key := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.keepAliveByTest()

	s := openUnits(t, w.rig, "", key, nil)
	ev, _, at := unitEventOf(t, s, testkit.Cursor(0), "unit", w.a)
	if ev.ID != "1" {
		t.Errorf("the first id: %q", ev.ID)
	}
	writtenUnit(t, w.rig, "PATCH", "/api/v1/units/b/state", w.key, `{"values":{"eco":true}}`)
	writtenUnit(t, w.rig, "PATCH", "/api/v1/units/a/state", w.key, `{"values":{"eco":true}}`)
	ev, _, at = unitEventOf(t, s, at, "unit_state", w.a)
	if ev.ID != "2" {
		t.Errorf("the change's id: %q", ev.ID)
	}
	noUnitEvents(t, s, testkit.Cursor(0), "the guest", w.b)

	// a ticket opens the stream as the guest's own
	code, text := callAPI(t, w.ts, "POST", "/api/v1/units/events/ticket", key, "")
	var ticket struct{ Ticket string }
	if code != 200 || json.Unmarshal([]byte(text), &ticket) != nil {
		t.Fatalf("the ticket: %d %s", code, text)
	}
	byTicket := openUnits(t, w.rig, "?ticket="+ticket.Ticket, "", nil)
	unitEventOf(t, byTicket, testkit.Cursor(0), "unit", w.a)
	noUnitEvents(t, byTicket, testkit.Cursor(0), "the guest by ticket", w.b)

	// no resume: a resync, then what it sees
	resumed := openUnits(t, w.rig, "?last_event_id=1", key, nil)
	resumed.Await(t, testkit.Cursor(0), "a resync", func(e testkit.Event) bool { return e.Kind == "resync" })
	unitEventOf(t, resumed, testkit.Cursor(0), "unit", w.a)

	// the unit taken out: no event of it follows, and the stream ends
	if _, err := w.st.RemoveApartmentUnit(t.Context(), "casa", w.a, 0); err != nil {
		t.Fatal(err)
	}
	writtenUnit(t, w.rig, "PATCH", "/api/v1/units/a/state", w.key, `{"values":{"eco":false}}`)
	testkit.Eventually(t, "the end of the stream", s.Ended)
	s.HasNot(t, at, "an event of the unit taken out", func(e testkit.Event) bool { return strings.Contains(e.Data, w.a) })

	w.assign(t, "casa", w.a)
	timed := openUnits(t, w.rig, "", key, nil)
	unitEventOf(t, timed, testkit.Cursor(0), "unit", w.a)
	w.clock.Add(2 * time.Hour)
	testkit.Eventually(t, "the end of the stream at the stay's end", timed.Ended)
}

// The assignment's routes keep an Idempotency-Key as the room routes do: a
// retry answers the first answer again and changes nothing.
func TestApartmentUnitReplay(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	path := "/api/v1/apartments/casa/units/" + w.b
	for _, method := range []string{"PUT", "DELETE"} {
		key := map[string]string{"Idempotency-Key": "k-" + method}
		resp, text := callWith(t, w.ts, method, path, w.owner, "", key)
		if resp.StatusCode != 200 || resp.Header.Get("Idempotent-Replayed") != "" {
			t.Fatalf("%s: %d %s", method, resp.StatusCode, text)
		}
		again, same := callWith(t, w.ts, method, path, w.owner, "", key)
		if again.StatusCode != 200 || again.Header.Get("Idempotent-Replayed") != "true" || same != text {
			t.Errorf("%s replayed: %d %q %s", method, again.StatusCode, again.Header.Get("Idempotent-Replayed"), same)
		}
	}
}

// The command of a change of an apartment keeps the answer, which lists its
// units: a call through an integration, which may not see them, reads none of
// them there, whoever made the change.
func TestApartmentUnitCommandRow(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	// the units' source: it sees none of its own units
	h := as(haAnna, LevelAdmin)
	actsAs(t, w.s, w.key, haAnna, LevelAdmin)
	casa := "/api/v1/apartments/casa/"
	for i, c := range [][2]string{
		{"PUT", casa + "units/" + w.b},
		{"DELETE", casa + "units/" + w.b},
		{"DELETE", casa + "rooms/" + w.room["KEQ0000100"][1]},
	} {
		idem := "row-" + strconv.Itoa(i)
		resp, text := callWith(t, w.ts, c[0], c[1], w.owner, "", map[string]string{"Idempotency-Key": idem})
		if resp.StatusCode != 200 {
			t.Fatalf("%s %s: %d %s", c[0], c[1], resp.StatusCode, text)
		}
		var id int64
		if err := storekit.Raw(t, w.st).QueryRowContext(t.Context(), `SELECT max(id) FROM commands WHERE action LIKE 'apartment.%'`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		path := "/api/v1/commands/" + strconv.FormatInt(id, 10)
		if code, text := callAPI(t, w.ts, "GET", path, w.owner, ""); code != 200 || !strings.Contains(text, w.a) {
			t.Errorf("%s %s, the owner: %d %s", c[0], c[1], code, text)
		}
		resp, text = callWith(t, w.ts, "GET", path, w.key, "", h)
		if resp.StatusCode != 200 || strings.Contains(text, w.a) || strings.Contains(text, w.b) {
			t.Errorf("%s %s, through an integration: %d %s", c[0], c[1], resp.StatusCode, text)
		}
	}
}

// A unit taken out over the API ends an idle stream of a guest that had it at
// once, with no event and no keep-alive to find it out.
func TestScopedUnitStreamEndsAtRemoval(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, key := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.keepAliveByTest()
	s := openUnits(t, w.rig, "", key, nil)
	unitEventOf(t, s, testkit.Cursor(0), "unit", w.a)
	if code, text := callAPI(t, w.ts, "DELETE", "/api/v1/apartments/casa/units/"+w.a, w.owner, ""); code != 200 {
		t.Fatalf("taken out: %d %s", code, text)
	}
	testkit.Eventually(t, "the end of the stream at the removal", s.Ended)
}

// A guest's waiting commands count over all its units together.
func TestScopedUnitCommandCapOverUnits(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	w.assign(t, "casa", w.b)
	gina, key := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.ready()
	for _, unit := range []string{w.a, w.a, w.b} {
		if code, text := w.setEco(t, key, unit); code != 202 {
			t.Fatalf("a command: %d %s", code, text)
		}
	}
	for _, unit := range []string{w.a, w.b} {
		if code, text := w.setEco(t, key, unit); code != 409 || answerCode(text) != "unit_own_command_limit" {
			t.Errorf("the fourth: %d %s", code, text)
		}
	}
}

// An id of the ring, read while the caller was unscoped, resumes nothing once
// it is scoped.
func TestScopedUnitStreamNoResumeOfRingID(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	nia, key := w.guest(t, "nia", store.RoleViewer, 0)
	w.keepAliveByTest()
	before := openUnits(t, w.rig, "", key, nil)
	ev, _ := before.Await(t, testkit.Cursor(0), "the ring's id", func(e testkit.Event) bool { return strings.HasPrefix(e.ID, "u") })
	endUnitStreams(t, w.rig, before)
	writtenUnit(t, w.rig, "PATCH", "/api/v1/units/b/state", w.key, `{"values":{"eco":true}}`)
	writtenUnit(t, w.rig, "PATCH", "/api/v1/units/a/state", w.key, `{"values":{"eco":true}}`)
	w.stayNow(t, w.clock.Now(), "casa", nia.Name)

	after := openUnits(t, w.rig, "?last_event_id="+ev.ID, key, nil)
	after.Await(t, testkit.Cursor(0), "a resync", func(e testkit.Event) bool { return e.Kind == "resync" })
	unitEventOf(t, after, testkit.Cursor(0), "unit", w.a)
	noUnitEvents(t, after, testkit.Cursor(0), "the scoped caller", w.b)
}

// A unit of a removed integration, taken out of an apartment, leaves no row
// to give its line a unit: the line names it by its id, and is read by a
// holder of audit that is not scoped and does not come through an integration
// alone.
func TestApartmentUnitRemovedIntegrationLine(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, guest := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	_, otherKey := registerHAAt(t, w.st, strings.Repeat("9", 32), integrationCeiling)
	h := asFrom(haAnna, LevelAdmin, strings.Repeat("9", 32))
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/me", otherKey, "", h); resp.StatusCode != 200 {
		t.Fatalf("the user of the integration: %d %s", resp.StatusCode, text)
	}
	if _, err := storekit.Raw(t, w.st).ExecContext(t.Context(), `UPDATE integrations SET deleted_at = '2026-01-01T00:00:00Z' WHERE uuid = ?`, w.source.UUID); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, w.ts, "DELETE", "/api/v1/apartments/casa/units/"+w.a, w.keeper, ""); code != 200 || strings.Contains(text, w.a) {
		t.Fatalf("taken out without sight: %d %s", code, text)
	}
	if err := w.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	removed := `"action":"apartment.unit_remove"`
	for _, c := range []struct {
		who, key string
		headers  map[string]string
		reads    bool
	}{
		{"the owner", w.owner, nil, true},
		{"a holder of read without audit", w.keeper, nil, false},
		{"a call through an integration", otherKey, h, false},
		{"a scoped user", guest, nil, false},
	} {
		resp, text := callWith(t, w.ts, "GET", "/api/v1/log?limit=1000", c.key, "", c.headers)
		if got := strings.Contains(strings.ReplaceAll(text, " ", ""), removed); resp.StatusCode != 200 || got != c.reads {
			t.Errorf("%s: %d, reads the line %v, want %v: %s", c.who, resp.StatusCode, got, c.reads, text)
		}
	}
}

// The audit row of a refused assignment is the unit's, as that of a taken one
// is: a call through an integration that does not see the unit does not read
// it, and one that does, reads it.
func TestApartmentUnitRefusedRows(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	viewer := userToken(t, w.st, "vic", store.RoleViewer)
	_, guest := w.guest(t, "gus", looker, 0)
	// the source sees none of its units; the other integration sees them
	// where the owner says so
	source := as(haAnna, LevelAdmin)
	actsAs(t, w.s, w.key, haAnna, LevelAdmin)
	_, otherKey := registerHAAt(t, w.st, strings.Repeat("9", 32), integrationCeiling)
	other := asFrom(haAnna, LevelAdmin, strings.Repeat("9", 32))
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/me", otherKey, "", other); resp.StatusCode != 200 {
		t.Fatalf("the user of the integration: %d %s", resp.StatusCode, text)
	}
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+w.source.UUID, w.owner, `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	// in capitals: the row's target is in lower case all the same
	for _, c := range []struct {
		key    string
		status int
	}{{viewer, 403}, {guest, 404}} {
		if code, text := callAPI(t, w.ts, "PUT", "/api/v1/apartments/casa/units/"+strings.ToUpper(w.b), c.key, ""); code != c.status {
			t.Fatalf("refused: %d %s, want %d", code, text, c.status)
		}
	}
	refused := func(key string, h map[string]string) (n int) {
		t.Helper()
		resp, text := callWith(t, w.ts, "GET", "/api/v1/audit?limit=1000", key, "", h)
		var rows []struct {
			Action string `json:"action"`
			Target string `json:"target"`
			Result string `json:"result"`
		}
		if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &rows) != nil {
			t.Fatalf("the audit: %d %s", resp.StatusCode, text)
		}
		for _, r := range rows {
			if r.Action == "apartment.unit_add" && r.Result != store.ResultOK {
				if r.Target != "unit:"+w.b {
					t.Errorf("a refused row's target: %q", r.Target)
				}
				n++
			}
		}
		return n
	}
	if n := refused(w.owner, nil); n != 2 {
		t.Errorf("the owner reads %d refused rows", n)
	}
	if n := refused(otherKey, other); n != 2 {
		t.Errorf("an integration with sight reads %d refused rows", n)
	}
	if n := refused(w.key, source); n != 0 {
		t.Errorf("an integration without sight reads %d refused rows", n)
	}
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/audit?limit=1000", w.key, "", source); strings.Contains(strings.ToLower(text), w.b) {
		t.Errorf("an integration without sight reads of the unit: %d %s", resp.StatusCode, text)
	}
}

// An answer too long to keep whole is kept as its text, which names the units:
// a call through an integration reads none of it.
func TestApartmentUnitCommandCutAnswer(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	w.guest(t, "gina", tenant, 0)
	for i := range 1200 {
		at := func(h int) string {
			return w.clock.Now().Add(time.Duration(h) * time.Hour).In(zurich).Format(store.LocalLayout)
		}
		if _, err := w.st.AddStay(t.Context(), "casa", "gina", at(48*i+24), at(48*i+25), 0); err != nil {
			t.Fatal(err)
		}
	}
	actsAs(t, w.s, w.key, haAnna, LevelAdmin)
	resp, text := callWith(t, w.ts, "DELETE", "/api/v1/apartments/casa/rooms/"+w.room["KEQ0000100"][1], w.owner, "", map[string]string{"Idempotency-Key": "long"})
	if resp.StatusCode != 200 || len(text) <= maxAnswerKept {
		t.Fatalf("the room taken out: %d, %d bytes", resp.StatusCode, len(text))
	}
	var id int64
	if err := storekit.Raw(t, w.st).QueryRowContext(t.Context(), `SELECT max(id) FROM commands WHERE action = 'apartment.room_remove'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/commands/" + strconv.FormatInt(id, 10)
	if code, text := callAPI(t, w.ts, "GET", path, w.owner, ""); code != 200 || !strings.Contains(text, `"answer"`) || !strings.Contains(text, w.a) {
		t.Fatalf("the owner: %d %.300s", code, text)
	}
	resp, text = callWith(t, w.ts, "GET", path, w.key, "", as(haAnna, LevelAdmin))
	if resp.StatusCode != 200 || strings.Contains(text, w.a) || strings.Contains(text, `"answer"`) {
		t.Errorf("through an integration: %d %.300s", resp.StatusCode, text)
	}
}

// parkedAtCommandOrder reports whether a request of s waits for the commands'
// lock in commandUnit: its stack is the one thing that shows it got so far.
func parkedAtCommandOrder(s *Server) bool {
	buf := make([]byte, 1<<20)
	n := goruntime.Stack(buf, true)
	for n == len(buf) {
		buf = make([]byte, 2*len(buf))
		n = goruntime.Stack(buf, true)
	}
	frame := fmt.Sprintf("(*Server).commandUnit(%p", s)
	return slices.ContainsFunc(strings.Split(string(buf[:n]), "\n\n"), func(g string) bool {
		header, _, _ := strings.Cut(g, "\n")
		return (strings.Contains(header, "[sync.Mutex.Lock") || strings.Contains(header, "[semacquire")) && strings.Contains(g, frame)
	})
}

// A guest's command that waits for the commands' lock is judged by the scope
// of the time it gets it: the unit taken out meanwhile is not there.
func TestScopedUnitCommandScopeReadUnderTheLock(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	gina, key := w.guest(t, "gina", tenant, 0)
	w.stayNow(t, w.clock.Now(), "casa", gina.Name)
	w.ready()
	w.s.unitCmds.order.Lock()
	unlock := sync.OnceFunc(w.s.unitCmds.order.Unlock)
	testkit.Cleanup(t, unlock)
	answer := make(chan string, 1)
	go func() {
		resp, text, err := testkit.TryRequest(w.ts.URL, "POST", "/api/v1/units/"+w.a+"/set", key, `{"field":"eco","value":false}`)
		if err != nil {
			answer <- err.Error()
			return
		}
		answer <- strconv.Itoa(resp.StatusCode) + " " + answerCode(text)
	}()
	testkit.Eventually(t, "the command at the lock", func() bool { return parkedAtCommandOrder(w.s) })
	if _, err := w.st.RemoveApartmentUnit(t.Context(), "casa", w.a, 0); err != nil {
		t.Fatal(err)
	}
	unlock()
	if got := <-answer; got != "404 unit_unknown" {
		t.Errorf("the command after the unit was taken out: %s", got)
	}
}

// crowd is guests with a stay in casa, by name, and their keys.
func (w unitWorld) crowd(t *testing.T, names ...string) map[string]string {
	t.Helper()
	keys := map[string]string{}
	for _, name := range names {
		_, keys[name] = w.guest(t, name, tenant, 0)
		w.stayNow(t, w.clock.Now(), "casa", name)
	}
	return keys
}

// All users limited to apartments together have at most 6 commands of one
// unit waiting, whoever of them made them; the others take the places left
// (D50-A).
func TestScopedUnitCommandGroupCap(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	w.assign(t, "casa", w.b)
	keys := w.crowd(t, "gina", "gus", "ada")
	w.ready()
	accept := func(who, key, unit string) (a unitAccepted) {
		t.Helper()
		code, text := w.setEco(t, key, unit)
		if code != 202 || json.Unmarshal([]byte(text), &a) != nil {
			t.Fatalf("%s: %d %s", who, code, text)
		}
		return a
	}
	refused := func(who, key, code string) {
		t.Helper()
		if got, text := w.setEco(t, key, w.a); got != 409 || answerCode(text) != code {
			t.Errorf("%s: %d %s, want %s", who, got, text, code)
		}
	}

	// the owner's count for nothing: six guests' commands follow its two
	accept("the owner", w.owner, w.a)
	accept("the owner", w.owner, w.a)
	var first unitAccepted
	for i := range 3 {
		a := accept("gina", keys["gina"], w.a)
		if i == 0 {
			first = a
		}
	}
	for range 3 {
		accept("gus", keys["gus"], w.a)
	}
	refused("a third guest's first", keys["ada"], "unit_group_command_limit")
	// a guest with 3 of its own reads its own reason first
	refused("a guest at its own cap", keys["gina"], "unit_own_command_limit")
	// per unit
	accept("ada, another unit", keys["ada"], w.b)
	// the two places left are the house's
	refused("ada at 8 waiting", keys["ada"], "unit_group_command_limit")
	refused("the owner at 8 waiting", w.owner, "unit_command_limit")

	// a removed guest's commands wait still, and hold their places
	if err := w.st.DeleteUser(t.Context(), "gina", 0); err != nil {
		t.Fatal(err)
	}
	refused("after a guest's removal", keys["ada"], "unit_group_command_limit")
	// one that ends frees one place
	if code, text := callAPI(t, w.ts, "POST", "/api/v1/units/"+w.a+"/commands/"+first.ID, w.key, `{"ok":true}`); code != 200 {
		t.Fatalf("the confirmation: %d %s", code, text)
	}
	accept("ada, a place freed", keys["ada"], w.a)
	refused("ada, the place taken", keys["ada"], "unit_group_command_limit")
}

// The places 7 and 8 are free for the others while six guests' commands
// wait.
func TestScopedUnitCommandGroupCapLeavesPlaces(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	keys := w.crowd(t, "gina", "gus")
	w.ready()
	for _, key := range keys {
		for range maxScopedUnitCommands {
			if code, text := w.setEco(t, key, w.a); code != 202 {
				t.Fatalf("a guest's command: %d %s", code, text)
			}
		}
	}
	for i := range 2 {
		if code, text := w.setEco(t, w.owner, w.a); code != 202 {
			t.Errorf("place %d: %d %s", 7+i, code, text)
		}
	}
}

// Of two guests at once for the sixth place one is taken: the count and the
// row are one step.
func TestScopedUnitCommandGroupCapAtOnce(t *testing.T) {
	t.Parallel()
	gate := &testkit.Gate{}
	w := startUnitWorldWith(t, func(o *Options) { o.unitCommandChecked = gate.Pass })
	keys := w.crowd(t, "gina", "gus", "ada", "bo")
	w.ready()
	for who, n := range map[string]int{"gina": 3, "gus": 2} {
		for range n {
			if code, text := w.setEco(t, keys[who], w.a); code != 202 {
				t.Fatalf("%s: %d %s", who, code, text)
			}
		}
	}
	release := gate.Hold()
	testkit.Cleanup(t, release)
	aside := cmdRig{r: w.rig}.aside
	set := "/api/v1/units/" + w.a + "/set"
	one := aside("POST", set, keys["ada"], `{"field":"eco","value":true}`)
	gate.Held(t, "the first set")
	two := aside("POST", set, keys["bo"], `{"field":"eco","value":false}`)
	// a second set past the checks is there well within this
	testkit.Within(time.Second, func() bool { return gate.Waiting() > 1 })
	release()
	got := []string{(<-one)[:3], (<-two)[:3]}
	slices.Sort(got)
	if n, err := w.st.OpenUnitCommands(t.Context(), 0); err != nil || len(n) != maxScopedUnitPlaces || !slices.Equal(got, []string{"202", "409"}) {
		t.Errorf("%d open (%v), answered %v", len(n), err, got)
	}
}

// A waiting command the server no longer tracks, though its row is open,
// counts as a limited user's, whoever made it: the limit fails closed
// (D50-A).
func TestScopedUnitCommandGroupCapUntracked(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	keys := w.crowd(t, "gina", "gus")
	w.ready()
	send := func(who, key string) {
		t.Helper()
		if code, text := w.setEco(t, key, w.a); code != 202 {
			t.Fatalf("%s: %d %s", who, code, text)
		}
	}
	for range 2 {
		send("the owner", w.owner)
	}
	// as where the store refused their end until it was given up
	open, err := w.st.OpenUnitCommands(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range open {
		w.s.unitCmds.take(c.ID)
	}
	for range 3 {
		send("gina", keys["gina"])
	}
	send("gus", keys["gus"])
	if code, text := w.setEco(t, keys["gus"], w.a); code != 409 || answerCode(text) != "unit_group_command_limit" {
		t.Errorf("gus, with two untracked: %d %s", code, text)
	}
}

// A guest's commands sent through an integration on its behalf count among
// the guests' (D50-A).
func TestScopedUnitCommandGroupCapThroughAnIntegration(t *testing.T) {
	t.Parallel()
	w := startUnitWorld(t)
	keys := w.crowd(t, "gina", "gus", "ada")
	other, key := registerHAAt(t, w.st, strings.Repeat("9", 32), integrationCeiling)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+w.source.UUID, w.owner, `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	h := asFrom(haAnna, LevelControl, strings.Repeat("9", 32))
	if resp, text := callWith(t, w.ts, "GET", "/api/v1/me", key, "", h); resp.StatusCode != 200 {
		t.Fatalf("the user of the integration: %d %s", resp.StatusCode, text)
	}
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+other.UUID+"/users/"+haAnna, w.owner, `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	w.ready()
	for range maxScopedUnitCommands {
		if resp, text := callWith(t, w.ts, "POST", "/api/v1/units/"+w.a+"/set", key, `{"field":"eco","value":false}`, h); resp.StatusCode != 202 {
			t.Fatalf("through the integration: %d %s", resp.StatusCode, text)
		}
		if code, text := w.setEco(t, keys["gus"], w.a); code != 202 {
			t.Fatalf("gus: %d %s", code, text)
		}
	}
	if code, text := w.setEco(t, keys["ada"], w.a); code != 409 || answerCode(text) != "unit_group_command_limit" {
		t.Errorf("a third guest: %d %s", code, text)
	}
}
