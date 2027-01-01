// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's lines of heating units (unit_log.go): who reads them, in the
// log, the alerts and the streams, and what writes them.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/units"
)

// unitReader is a caller of the log: its key, and whether it reads the
// lines of the source's unit and of a unit that is unknown.
type unitReader struct {
	who            string
	key            string
	headers        map[string]string
	unit, unknown  bool
	noStream       bool // a scoped caller opens no Cube's stream
	alertForbidden int  // what a settle of the unit's alert answers it
}

// unitLogWorld is unitRig with every kind of reader: the source's unit is
// hidden from the other integration "deaf", and shown to "other".
type unitLogWorld struct {
	r       *rig
	source  store.Integration
	key     string
	unit    store.Unit
	readers []unitReader
}

func startUnitLogWorld(t *testing.T) unitLogWorld {
	t.Helper()
	r, i, key, written := unitRig(t)
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "auditor", Capabilities: []string{"read", "audit"}}, 0); err != nil {
		t.Fatal(err)
	}
	u, ok, err := r.st.UnitByUUID(t.Context(), written.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	made := userToken(t, r.st, "made", store.RoleManager)
	asAnIntegrations(t, r.st, "made", i)
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	w := unitLogWorld{r: r, source: i, key: key, unit: u}
	w.readers = []unitReader{
		{who: "the owner", key: userToken(t, r.st, "boss", store.RoleOwner), unit: true, unknown: true},
		{who: "units.read without audit", key: userToken(t, r.st, "vera", store.RoleViewer), unit: true},
		{who: "audit without units.read", key: userToken(t, r.st, "adam", "auditor"), unknown: true, alertForbidden: http.StatusNotFound},
		{who: "the source's key", key: key, alertForbidden: http.StatusNotFound},
		{who: "a user the source made", key: made, alertForbidden: http.StatusNotFound},
		{who: "a user the source acts for", key: key, headers: as(haAnna, LevelControl), alertForbidden: http.StatusNotFound},
		{who: "another integration without the flag", key: other, alertForbidden: http.StatusNotFound},
		{who: "a guest", key: userToken(t, r.st, "gina", store.RoleGuest), noStream: true, alertForbidden: http.StatusNotFound},
	}
	return w
}

// command is a set of the unit's mode by the user of name, as its line
// takes it.
func (w unitLogWorld) command(item string) unitCommandLine {
	return unitCommandLine{Unit: w.unit, Item: item, Value: "Heizbetrieb"}
}

// unitLines are the lines of units that GET /api/v1/log gives the reader.
func unitLines(t *testing.T, r *rig, rd unitReader, query string) []event {
	t.Helper()
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	resp, text := callWith(t, r.ts, "GET", "/api/v1/log?limit=1000"+query, rd.key, "", rd.headers)
	var lines []event
	if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &lines) != nil {
		t.Fatalf("%s: the log: %d %s", rd.who, resp.StatusCode, text)
	}
	return slices.DeleteFunc(lines, func(e event) bool { return !slices.Contains(unitLogKinds, e.Kind) })
}

// unitKindsOf are the kinds of lines, sorted.
func unitKindsOf(lines []event) (out []string) {
	for _, l := range lines {
		out = append(out, l.Kind)
	}
	slices.Sort(out)
	return out
}

// alertsAs are the alerts the reader is listed, and the worst level.
func alertsAs(t *testing.T, r *rig, rd unitReader) ([]alertView, string) {
	t.Helper()
	resp, text := callWith(t, r.ts, "GET", "/api/v1/log/alerts?seen=true&lines=true", rd.key, "", rd.headers)
	var out struct {
		Level  string      `json:"level"`
		Alerts []alertView `json:"alerts"`
	}
	if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &out) != nil {
		t.Fatalf("%s: the alerts: %d %s", rd.who, resp.StatusCode, text)
	}
	return out.Alerts, out.Level
}

// A unit's lines are read by who sees the unit, whatever it holds of audit,
// and those of an unknown unit by audit alone, never through an integration:
// in the log, the alerts, their level and one alert's settle.
func TestUnitLinesAreReadByWhoSeesTheUnit(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r := w.r
	insertLine(t, r.st, 0, w.command("field:mode").line(unitResultRefused, "nein"))
	insertLine(t, r.st, 0, w.command("field:mode").line(unitResultTimeout, ""))
	alert := storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "unit_unanswered", Audit: true, Limit: 1})[0].ID
	gone := w.command("field:mode")
	gone.Unit.ID = 0 // as a pruned unit's row leaves it
	insertLine(t, r.st, 0, gone.line(unitResultCancelled, "restart"))

	for _, rd := range w.readers {
		var want []string
		if rd.unit {
			want = []string{"unit_describe", "unit_mode", "unit_refused", "unit_unanswered"}
		}
		if rd.unknown {
			want = append(want, "unit_cancelled")
		}
		slices.Sort(want)
		lines := unitLines(t, r, rd, "")
		if got := unitKindsOf(lines); !slices.Equal(got, want) {
			t.Errorf("%s reads %v, want %v", rd.who, got, want)
		}
		alerts, level := alertsAs(t, r, rd)
		listed := slices.ContainsFunc(alerts, func(a alertView) bool { return a.ID == alert })
		if listed != rd.unit || (level == "warn") != rd.unit {
			t.Errorf("%s: the unit's alert listed %v, level %q, want %v", rd.who, listed, level, rd.unit)
		}
		if rd.alertForbidden != 0 {
			resp, text := callWith(t, r.ts, "POST", fmt.Sprintf("/api/v1/log/alerts/%d/settle", alert), rd.key, "", rd.headers)
			if resp.StatusCode != rd.alertForbidden {
				t.Errorf("%s settles it: %d %s", rd.who, resp.StatusCode, text)
			}
		}
	}

	// The other integration with the flag reads them, but no unknown unit's.
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+w.source.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	for _, rd := range w.readers {
		if rd.who != "another integration without the flag" {
			continue
		}
		want := []string{"unit_describe", "unit_mode", "unit_refused", "unit_unanswered"}
		if got := unitKindsOf(unitLines(t, r, rd, "")); !slices.Equal(got, want) {
			t.Errorf("with the flag %s reads %v, want %v", rd.who, got, want)
		}
	}

	// The names are the reader's, as they are now.
	owner := w.readers[0]
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/units/"+w.unit.UUID+"/labels/de", owner.key, `{"label":"Kessel"}`); code != 200 {
		t.Fatalf("the label: %d %s", code, text)
	}
	owner.headers = map[string]string{"Accept-Language": "de"}
	for _, l := range unitLines(t, r, owner, "") {
		// an unknown unit's line keeps the name it was written with
		if l.Kind != "unit_cancelled" && l.Summary["name"] != "Kessel" {
			t.Errorf("%s names the unit %v", l.Kind, l.Summary["name"])
		}
		if l.Kind == "unit_refused" && (l.Summary["item_name"] != "Betriebswahl" || l.Summary["value_name"] != "Heizbetrieb" || l.Summary["error"] != "nein") {
			t.Errorf("the refusal's names: %v", l.Summary)
		}
	}

	// Who sees the unit settles its alert, by a line of the unit.
	viewer := w.readers[1]
	if resp, text := callWith(t, r.ts, "POST", fmt.Sprintf("/api/v1/log/alerts/%d/settle", alert), viewer.key, "", nil); resp.StatusCode != 200 {
		t.Fatalf("the settle: %d %s", resp.StatusCode, text)
	}
	lines := unitLines(t, r, viewer, "&kind=unit_settled")
	if len(lines) != 1 || lines[0].Summary["kind"] != "unit_unanswered" || lines[0].Summary["name"] == nil {
		t.Fatalf("the settled line: %+v", lines)
	}
	if got := unitLines(t, r, w.readers[3], "&kind=unit_settled"); len(got) != 0 {
		t.Errorf("the source reads the settled line: %+v", got)
	}
	if alerts, level := alertsAs(t, r, viewer); len(alerts) != 0 || level != "" {
		t.Errorf("settled, but %v %q", alerts, level)
	}
}

// A page is full where the reader's lines are there, however many unit lines
// it does not see lie among them.
func TestUnitLinesLeavePagesFull(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r := w.r
	for range 8 {
		insertLine(t, r.st, 0, event{Kind: "backups_pruned", Source: "system", Summary: map[string]any{"removed": 1}})
		insertLine(t, r.st, 0, w.command("field:mode").line(unitResultOK, ""))
	}
	resp, text := callWith(t, r.ts, "GET", "/api/v1/log?limit=5&kind=backups_pruned", w.key, "", nil)
	var page []event
	if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &page) != nil || len(page) != 5 {
		t.Fatalf("by kind: %d %d lines", resp.StatusCode, len(page))
	}
	_, text = callWith(t, r.ts, "GET", "/api/v1/log?limit=5", w.key, "", nil)
	if json.Unmarshal([]byte(text), &page) != nil || len(page) != 5 ||
		slices.ContainsFunc(page, func(e event) bool { return slices.Contains(unitLogKinds, e.Kind) }) {
		t.Errorf("the source's page: %s", text)
	}
}

// Live and in a replay, on a Cube's stream and on the merged one, a unit's
// lines go to who sees the unit at the time they are written.
//
// One caller's streams at a time, in a subtest that closes them: every
// stream judges each unit's line through the store's one connection, and
// with every caller's streams open at once a line waited its turn behind
// all of them, past a wait's time under the race detector.
func TestUnitLinesOnTheStreams(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r := w.r
	rt := r.s.runtimes()[0]
	cube := rt.cubeSerial()
	newest := func() string {
		rt.subsMu.Lock()
		defer rt.subsMu.Unlock()
		return rt.streamID(rt.seq)
	}
	barrier := func() { r.s.logServer(systemEvent("backups_pruned", 0, map[string]any{"removed": 1})) }
	passed := func(e testkit.Event) bool { return e.Kind == "backups_pruned" }
	of := func(kind string) func(testkit.Event) bool {
		return func(e testkit.Event) bool { return e.Kind == kind }
	}
	type open struct {
		rd   unitReader
		name string
		w    eventStream
		from testkit.Cursor
	}
	check := func(t *testing.T, what string, s open, kind string, sees bool) {
		t.Helper()
		if sees {
			s.w.Await(t, s.from, what+": "+kind+" on "+s.name+" stream of "+s.rd.who, of(kind))
			return
		}
		s.w.Await(t, s.from, what+": the line after on "+s.name+" stream of "+s.rd.who, passed)
		s.w.HasNot(t, s.from, "a "+kind+" on "+s.name+" stream of "+s.rd.who, of(kind))
	}
	unknown := w.command("field:mode")
	unknown.Unit.ID = 0

	for _, rd := range w.readers {
		if rd.noStream {
			continue
		}
		t.Run(rd.who, func(t *testing.T) {
			before := newest()
			var live []open
			for name, path := range map[string]string{"the Cube's": "/api/v1/cubes/" + cube + "/events", "the merged": "/api/v1/events"} {
				live = append(live, open{rd: rd, name: name, w: openEventStream(t, r.ts, path, rd.key, rd.headers)})
			}
			r.s.logUnitCommand(w.command("field:mode"), unitResultOK, "")
			r.s.logUnitCommand(unknown, unitResultCancelled, "restart")
			barrier()
			for _, s := range live {
				check(t, "live", s, "unit_acknowledged", rd.unit)
				check(t, "live", s, "unit_cancelled", rd.unknown)
			}

			// A replay, from the id before the lines.
			for name, path := range map[string]string{
				"the Cube's": "/api/v1/cubes/" + cube + "/events?last_event_id=" + before,
				"the merged": "/api/v1/events?last_event_id=" + cube + ":" + before,
			} {
				s := open{rd: rd, name: name, w: openEventStream(t, r.ts, path, rd.key, rd.headers)}
				check(t, "replayed", s, "unit_acknowledged", rd.unit)
				check(t, "replayed", s, "unit_cancelled", rd.unknown)
			}
		})
	}

	// A unit just hidden: the flag off, the other integration gets no more
	// lines of it, and none of those before in a replay.
	flag := func(on string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+w.source.UUID, "secret", `{"units_to_integrations":`+on+`}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	other := w.readers[6]
	flag("true")
	live := open{rd: other, name: "the Cube's", w: openCubeStream(t, r.ts, cube, "", other.key, nil)}
	since := newest()
	r.s.logUnitCommand(w.command("field:mode"), unitResultOK, "")
	check(t, "with the flag", live, "unit_acknowledged", true)
	flag("false")
	live.from = live.w.Mark()
	r.s.logUnitCommand(w.command("field:mode"), unitResultOK, "")
	barrier()
	check(t, "hidden again", live, "unit_acknowledged", false)
	replay := open{rd: other, name: "the Cube's", w: openCubeStream(t, r.ts, cube, "?last_event_id="+since, other.key, nil)}
	check(t, "replayed once hidden", replay, "unit_acknowledged", false)
}

// An apartment's stream gets no unit's line, whatever its subscriber holds.
func TestUnitLinesReachNoApartment(t *testing.T) {
	t.Parallel()
	line := newUnitLine("unit_mode", 1, "system", 0, 0, nil)
	line.server = true
	apartment := &subscriber{audit: true, rooms: map[uint8]bool{1: true}}
	if apartment.sees(line, 0) {
		t.Error("an apartment's stream sees a unit's line")
	}
	if house := (&subscriber{}); !house.sees(line, 0) {
		t.Error("a house stream is not handed the line to judge")
	}
	if got := filterEvents([]event{line}, logQuery{audit: true, limit: 10}); len(got) != 0 {
		t.Errorf("a ring's page holds it: %v", got)
	}
}

// An open stream names a unit's line in the language its reader has set
// meanwhile, the Cube's stream and the merged one, one opened with ?lang=
// too, whose names are resolved apart from the request's (AP HeatSource
// v1.3).
func TestUnitLineNamesFollowTheLanguage(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r, owner := w.r, w.readers[0]
	for lang, label := range map[string]string{"de": "Wahl", "fr": "Choix"} {
		path := "/api/v1/units/" + w.unit.UUID + "/items/field:mode/labels/" + lang
		if code, text := callAPI(t, r.ts, "PUT", path, owner.key, `{"label":"`+label+`"}`); code != 200 {
			t.Fatalf("the label: %d %s", code, text)
		}
	}
	uid, ok, err := r.st.UserIDByName(t.Context(), "boss")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	speaks := func(lang string) {
		t.Helper()
		if _, err := r.st.SetPreference(t.Context(), uid, "ui", json.RawMessage(`{"lang":"`+lang+`"}`)); err != nil {
			t.Fatal(err)
		}
	}
	speaks("de")
	cube := r.s.runtimes()[0].cubeSerial()
	for _, path := range []string{"/api/v1/cubes/" + cube + "/events?lang=de", "/api/v1/events", "/api/v1/events?lang=de"} {
		speaks("de")
		stream := openEventStream(t, r.ts, path, owner.key, nil)
		named := func(label string) {
			t.Helper()
			from := stream.Mark()
			r.s.logUnitCommand(w.command("field:mode"), unitResultOK, "")
			stream.Await(t, from, path+": a line that says "+label, func(e testkit.Event) bool {
				return e.Kind == "unit_acknowledged" && strings.Contains(e.Data, `"item_name":"`+label+`"`)
			})
		}
		named("Wahl")
		speaks("fr")
		// the stream looks at its caller again, and at the language with it
		testkit.Eventually(t, path+": the new language", func() bool {
			r.s.streamNudge.nudge()
			from := stream.Mark()
			r.s.logUnitCommand(w.command("field:mode"), unitResultOK, "")
			e, _ := stream.Await(t, from, path+": the next line", func(e testkit.Event) bool { return e.Kind == "unit_acknowledged" })
			return strings.Contains(e.Data, `"item_name":"Choix"`)
		})
	}
}

// What writes a unit's line: a label and a description that changed, a mode
// that changed, and the delete, which names the unit and reaches a stream
// once.
func TestUnitLinesWritten(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r, owner := w.r, w.readers[0]
	count := func(kind string) int { t.Helper(); return len(unitLines(t, r, owner, "&kind="+kind)) }

	writtenUnit(t, r, "PUT", unitPath, w.key, unitDesc)
	if n := count("unit_describe"); n != 1 {
		t.Errorf("an unchanged put: %d describe lines", n)
	}
	writtenUnit(t, r, "PUT", unitPath, w.key, strings.Replace(unitDesc, "Pelletsheizung", "Pellets", 1))
	if n := count("unit_describe"); n != 2 {
		t.Errorf("a changed put: %d describe lines", n)
	}
	// the new unit's line says it is one, the change's does not
	if d := unitLines(t, r, owner, "&kind=unit_describe"); len(d) == 2 && (d[0].Summary["new"] != true || d[1].Summary["new"] != nil) {
		t.Errorf("new: %v then %v", d[0].Summary["new"], d[1].Summary["new"])
	}

	label := "/api/v1/units/" + w.unit.UUID + "/items/field:mode/labels/de"
	for range 2 {
		if code, text := callAPI(t, r.ts, "PUT", label, owner.key, `{"label":"Wahl"}`); code != 200 {
			t.Fatalf("the label: %d %s", code, text)
		}
	}
	for range 2 {
		if code, text := callAPI(t, r.ts, "DELETE", label, owner.key, ""); code != 200 {
			t.Fatalf("the label removed: %d %s", code, text)
		}
	}
	if set, removed := count("unit_label"), count("unit_label_remove"); set != 1 || removed != 1 {
		t.Errorf("a label set and removed twice: %d and %d lines", set, removed)
	}

	// unitRig's patch wrote the mode's line.
	if n := count("unit_mode"); n != 1 {
		t.Errorf("a changed mode: %d lines", n)
	}

	stream := openEventStream(t, r.ts, "/api/v1/events", owner.key, nil)
	deleteUnit(t, r, unitPath, w.key)
	r.s.logServer(systemEvent("backups_pruned", 0, map[string]any{"removed": 1}))
	stream.Await(t, 0, "the line after the delete's", func(e testkit.Event) bool { return e.Kind == "backups_pruned" })
	var sent int
	stream.HasNot(t, 0, "a second delete line", func(e testkit.Event) bool {
		if e.Kind == "unit_delete" && strings.Contains(e.Data, "Pellets") {
			sent++
		}
		return sent > 1
	})
	if sent != 1 {
		t.Errorf("the delete's line reached the stream %d times", sent)
	}
	lines := unitLines(t, r, owner, "&kind=unit_delete")
	if len(lines) != 1 || lines[0].Summary["name"] != "Pellets" || lines[0].Summary["unit"] != w.unit.UUID {
		t.Errorf("the delete's line: %+v", lines)
	}
}

// A source key writes a burst of lines in a window and an integration's
// keys together a bounded number; the next line after says how many were
// left out.
func TestUnitLineBound(t *testing.T) {
	t.Parallel()
	var l unitBound
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	written := func(key unitLineKey, slot, tries int) (n int) {
		for range tries {
			if _, due := l.take(key, slot, false, at); due {
				n++
			}
		}
		return n
	}
	one := unitLineKey{1, "a"}
	if n := written(one, slotMode, unitLineBurst+3); n != unitLineBurst {
		t.Errorf("%d lines of a window", n)
	}
	if n := written(one, slotUnit, 1); n != 0 {
		t.Error("the unit's lines have a bound of their own")
	}
	total := unitLineBurst
	for i := range 2 * unitLineTotal {
		total += written(unitLineKey{1, fmt.Sprint(i)}, slotUnit, 1)
	}
	if total != unitLineTotal {
		t.Errorf("%d lines of one integration's keys, want %d", total, unitLineTotal)
	}
	if n := written(unitLineKey{2, "a"}, slotMode, 1); n != 1 {
		t.Error("another integration's line is not due")
	}
	if left, due := l.take(one, slotMode, false, at.Add(unitLineWindow)); !due || left != 3 {
		t.Errorf("after the window: due %v, left out %d", due, left)
	}
}

// A source that flaps, or that removes its unit and makes it again, writes
// no more than the bound, and the last state reaches the log when the
// window ends.
func TestUnitLinesOfAFlappingSource(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t) // one description line is written
	count := func(kind string) int { t.Helper(); return len(c.lines(t, kind)) }
	mode := func(v string) {
		t.Helper()
		writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{"values":{"mode":"`+v+`"}}`)
	}
	for n := range unitLineBurst - 1 {
		mode([]string{"Heizbetrieb", "Standby"}[n%2])
	}
	mode("Heizbetrieb")
	mode("Standby")
	if n := count("unit_mode"); n != unitLineBurst-1 {
		t.Fatalf("a flapping mode: %d lines", n)
	}
	c.clock.Add(unitLineWindow)
	lines := c.lines(t, "unit_mode")
	if len(lines) != unitLineBurst || lines[len(lines)-1].Summary["to"] != "Standby" || lines[len(lines)-1].Summary["left_out"] != 1.0 {
		t.Fatalf("after the window: %+v", lines)
	}

	// Two descriptions in turn, then deletes and new puts: one bound.
	c.clock.Add(unitLineWindow)
	described, removed := count("unit_describe"), count("unit_delete")
	for n := range 2 * unitLineBurst {
		writtenUnit(t, c.r, "PUT", unitPath, c.key, strings.Replace(cmdDesc, `"lang":"en"`, `"lang":"`+[]string{"de", "en"}[n%2]+`"`, 1))
	}
	for range 3 {
		deleteUnit(t, c.r, unitPath, c.key)
		writtenUnit(t, c.r, "PUT", unitPath, c.key, cmdDesc)
	}
	deleteUnit(t, c.r, unitPath, c.key)
	if d, r := count("unit_describe")-described, count("unit_delete")-removed; d != unitLineBurst || r != 0 {
		t.Fatalf("%d describe and %d delete lines, want %d and 0", d, r, unitLineBurst)
	}
	c.clock.Add(unitLineWindow)
	gone := c.lines(t, "unit_delete")
	if len(gone) != removed+1 || gone[len(gone)-1].Summary["left_out"] == nil || count("unit_describe")-described != unitLineBurst {
		t.Errorf("after the window: %+v", gone)
	}
}

// The alert of an unanswered command is settled by a later success of the
// same unit and item, or its late confirmation; nothing else.
func TestUnitAlertSettles(t *testing.T) {
	t.Parallel()
	w := startUnitLogWorld(t)
	r, owner := w.r, w.readers[0]
	open := func() int { t.Helper(); a, _ := alertsAs(t, r, owner); return len(a) }
	mode, action := w.command("field:mode"), w.command(units.ItemAction+"dhw_once")
	other := mode
	other.Unit.UUID = "01a28c24-0000-7000-8000-000000000000"
	for _, result := range []string{unitResultOK, unitResultLate} {
		insertLine(t, r.st, 0, mode.line(unitResultLost, ""))
		for _, l := range []event{action.line(result, ""), other.line(result, ""), mode.line(unitResultRefused, "no")} {
			insertLine(t, r.st, 0, l)
		}
		if n := open(); n != 1 {
			t.Fatalf("%s: %d alerts before the success, want 1", result, n)
		}
		insertLine(t, r.st, 0, mode.line(result, ""))
		if n := open(); n != 0 {
			t.Errorf("%s: %d alerts after the success", result, n)
		}
	}
}

func TestCleanUnitError(t *testing.T) {
	t.Parallel()
	if got := cleanUnitError(" a\nb\x00c‮d "); got != "a b c d" {
		t.Errorf("%q", got)
	}
	if got := cleanUnitError(strings.Repeat("ä", 2*maxUnitError)); got != strings.Repeat("ä", maxUnitError) {
		t.Errorf("%d bytes", len(got))
	}
}
