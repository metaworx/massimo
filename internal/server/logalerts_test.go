// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's unsettled warnings and errors (AP LogAlerts v1.0, Block 1):
// each kind settled by its counterpart for the same Cube, a hold by its
// end, one without a counterpart left; a device's flag while it is set.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// Every kind of settleRules, and every kind that settles one, is a kind
// the log keeps.
func TestSettleRulesKnowTheirKinds(t *testing.T) {
	t.Parallel()
	for kind, rule := range settleRules {
		if !slices.Contains(eventKinds, kind) {
			t.Errorf("%s: not a kind of the log", kind)
		}
		for _, by := range rule.by {
			if !slices.Contains(eventKinds, by) {
				t.Errorf("%s: settled by %s, not a kind of the log", kind, by)
			}
		}
	}
}

// A warning or an error is settled by a later counterpart of the same
// Cube below warn, or at any level where its rule says any; a hold by
// its end; a kind without a counterpart only by a mark.
func TestUnsettled(t *testing.T) {
	t.Parallel()
	now := time.Now()
	ev := func(id int64, kind, level, cube string, summary map[string]any) event {
		return event{ID: id, Kind: kind, Level: level, CubeSerial: cube, Summary: summary, Time: now.Add(time.Duration(id-100) * time.Second)}
	}
	cmd := func(state string) map[string]any { return map[string]any{"state": state, "key": "temp:0a0101"} }
	lines := []event{
		ev(1, "disconnected", "warn", "KEQ0000100", nil),
		ev(3, "disconnected", "warn", "KEQ0000100", nil),
		ev(5, "command", "warn", "KEQ0000100", cmd("retried")),
		ev(7, "command", "warn", "KEQ0000100", map[string]any{"state": "failed", "key": "mode:0a0102"}),
		ev(8, "hold", "warn", "KEQ0000100", map[string]any{"reason": "duty_cycle", "until": now.Add(-time.Minute).UTC().Format(time.RFC3339)}),
		ev(9, "hold", "warn", "KEQ0000100", map[string]any{"reason": "duty_cycle", "until": now.Add(time.Hour).UTC().Format(time.RFC3339)}),
		ev(10, "restart", "error", "", nil),
		ev(12, "backup", "warn", "KEQ0000100", nil),
		ev(13, "backup", "warn", "KEQ0000100", nil),
		ev(14, "proxy_delete_refused", "warn", "KEQ0000100", nil),
		// a value the next start refuses: settled by the file read again,
		// a warning too, the newest the alert, or by a start
		ev(15, "settings_read", "warn", "", nil),
		ev(17, "settings_read", "warn", "", nil),
		ev(20, "settings_read", "warn", "", nil),
		ev(21, "settings_read", "warn", "", nil),
	}
	lines[2].Device, lines[3].Device = "0a0101", "0a0102"
	ack := ev(6, "command", "info", "KEQ0000100", cmd("acknowledged"))
	ack.Device = "0a0101"
	settling := []event{
		ev(2, "connected", "info", "KEQ0000100", nil),
		ev(4, "connected", "info", "KEQ0000200", nil), // another Cube's
		ack,
		ev(11, "server_started", "info", "", nil),
		ev(16, "settings_read", "info", "", nil),
		ev(17, "settings_read", "warn", "", nil),
		ev(19, "server_started", "info", "", nil),
		ev(20, "settings_read", "warn", "", nil),
		ev(21, "settings_read", "warn", "", nil),
	}
	var got []int64
	for _, a := range unsettled(lines, settling, now) {
		got = append(got, a.ID)
	}
	if want := []int64{3, 7, 9, 12, 13, 14, 21}; !slices.Equal(got, want) {
		t.Fatalf("unsettled %v, want %v", got, want)
	}
}

// A battery's low level is settled by a later battery event of the same
// device at ok, not by another device's, nor by a weak one.
func TestBatterySettles(t *testing.T) {
	t.Parallel()
	now := time.Now()
	ev := func(id int64, device, level, to string) event {
		return event{ID: id, Kind: "battery", Level: level, CubeSerial: "KEQ0000100", Device: device, Summary: map[string]any{"level": to},
			Time: now.Add(time.Duration(id-100) * time.Second)}
	}
	lines := []event{ev(1, "0a0101", "warn", "low"), ev(3, "0a0102", "warn", "low"), ev(6, "0a0101", "warn", "low")}
	settling := []event{
		ev(2, "0a0101", "info", "ok"),
		ev(4, "0a0103", "info", "ok"),   // another device's
		ev(5, "0a0102", "info", "weak"), // not ok
	}
	var got []int64
	for _, a := range unsettled(lines, settling, now) {
		got = append(got, a.ID)
	}
	if want := []int64{3, 6}; !slices.Equal(got, want) {
		t.Fatalf("unsettled %v, want %v", got, want)
	}
}

// A wall thermostat's mode reset is settled by a later agreement of its
// room, also as the store reads the room back, not by another room's,
// nor by a room check's other outcome; a line without a room by no
// agreement (a person's settle: TestSettledSettles).
func TestWallResetSettles(t *testing.T) {
	t.Parallel()
	now := time.Now()
	ev := func(id int64, kind, level string, summary map[string]any) event {
		return event{ID: id, Kind: kind, Level: level, CubeSerial: "KEQ0000100", Summary: summary, Time: now.Add(time.Duration(id-100) * time.Second)}
	}
	reset := func(id int64, room any) event {
		summary := map[string]any{"mode": "auto", "was_mode": "manual"}
		if room != nil {
			summary["room"] = room
		}
		e := ev(id, "wall_reset", "warn", summary)
		e.Device = "0a0201"
		return e
	}
	agreed := func(id int64, room any, outcome string) event {
		return ev(id, "disagree", "info", map[string]any{"room": room, "outcome": outcome})
	}
	lines := []event{reset(1, uint8(1)), reset(3, uint8(2)), reset(5, nil), reset(7, uint8(1))}
	settling := []event{
		agreed(2, uint8(1), "agree"),
		agreed(4, float64(3), "agree"),      // another room's
		agreed(6, float64(2), "not_resent"), // not agreeing
		agreed(8, float64(1), "agree"),      // as the store reads it back
	}
	var got []int64
	for _, a := range unsettled(lines, settling, now) {
		got = append(got, a.ID)
	}
	if want := []int64{3, 5}; !slices.Equal(got, want) {
		t.Fatalf("unsettled %v, want %v", got, want)
	}
}

// GET /api/v1/log/alerts over a device's battery: its level's event at
// low is an alert, at warn; another device's level back at ok leaves it,
// the device's own settles it; a weak level's event, at info, is none.
func TestLogAlertsBatteryLevel(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{PollInterval: 100 * time.Millisecond}))
	ts, st := r.ts, r.st
	ctx := t.Context()
	row, _, _ := st.Cube(ctx, "KEQ0000100")
	add := func(device, level, to string) {
		t.Helper()
		ev := event{Kind: "battery", Source: "device", Device: device, Level: level, Time: time.Now(), Summary: map[string]any{"level": to}}
		ev.settle()
		if err := st.InsertEvent(ctx, storedEvent(row.ID, ev)); err != nil {
			t.Fatal(err)
		}
	}
	alerts := func() []logAlert {
		var out logAlertsView
		if code := getJSON(t, ts, "", "/api/v1/log/alerts", &out); code != 200 {
			t.Fatalf("GET the alerts: %d", code)
		}
		return out.Alerts
	}
	add("0a010d", "info", "weak")
	add("0a010d", "warn", "low")
	got := alerts()
	if len(got) != 1 || got[0].Kind != "battery" || got[0].Device != "0a010d" || got[0].Level != "warn" {
		t.Fatalf("the low level: %+v, want its battery event alone", got)
	}
	add("0a0108", "info", "ok")
	if got := alerts(); len(got) != 1 {
		t.Fatalf("another device ok: %+v, want the low level still", got)
	}
	add("0a010d", "info", "ok")
	if got := alerts(); len(got) != 0 {
		t.Fatalf("the device ok again: %+v, want none", got)
	}
}

// settings_read's line holds all that its read found, so that a later
// one settles it, a warning too, and the newest is the alert while it
// warns; a start settles it, and the start's own notes, a warning after
// its server_started, are the alert (AP StartConfiguration, D11-A).
// Another kind's lines settle it not, at any level: any keeps to by.
func TestSettingsReadSettles(t *testing.T) {
	t.Parallel()
	now := time.Now()
	ev := func(id int64, kind, level string) event {
		return event{ID: id, Kind: kind, Level: level, Source: "system", Time: now.Add(time.Duration(id-100) * time.Second)}
	}
	warned := func(id int64) event { return ev(id, "settings_read", "warn") }
	read := func(id int64) event { return ev(id, "settings_read", "info") }
	started := func(id int64) event { return ev(id, "server_started", "info") }
	rotated := func(id int64, level string) event { return ev(id, "log_rotated", level) }
	for _, c := range []struct {
		name string
		log  []event // oldest first
		want []int64
	}{
		{"two warnings in a row", []event{warned(1), warned(2)}, []int64{2}},
		{"three warnings in a row", []event{warned(1), warned(2), warned(3)}, []int64{3}},
		{"a warning, then an info line", []event{warned(1), read(2)}, nil},
		{"a warning, then a start", []event{warned(1), started(2)}, nil},
		{"a warning, then a start that writes its notes", []event{warned(1), started(2), warned(3)}, []int64{3}},
		{"the start's notes, then a read that warns", []event{started(1), warned(2), warned(3)}, []int64{3}},
		{"the start's notes, then a read without a finding", []event{started(1), warned(2), read(3)}, nil},
		{"an info line, then a warning", []event{read(1), warned(2)}, []int64{2}},
		{"a warning, then another kind's warning and its counterpart", []event{warned(1), rotated(2, "warn"), rotated(3, "info")}, []int64{1}},
	} {
		// As logAlerts reads them: the warnings and errors, and every
		// line, whatever its level, of the kinds that settle one of them.
		var lines, settling []event
		kinds := map[string]bool{}
		for _, e := range c.log {
			if !belowWarn(&e) {
				lines = append(lines, e)
				for _, k := range settleRules[e.Kind].by {
					kinds[k] = true
				}
			}
		}
		for _, e := range c.log {
			if kinds[e.Kind] {
				settling = append(settling, e)
			}
		}
		var got []int64
		for _, a := range unsettled(lines, settling, now) {
			got = append(got, a.ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: unsettled %v, want %v", c.name, got, c.want)
		}
	}
}

// A communication error's alert names, of the radiograms that failed
// while the flag stayed set, the most severe, of two as severe the
// oldest (D181): the state lines from the one that set the flag on, as
// the store gives them back, and the device's state now; a line before
// the flag's counts not.
func TestFlagRadiogram(t *testing.T) {
	t.Parallel()
	line := func(id int64, code int) event {
		st := map[string]any{"error": true}
		if code >= 0 {
			st["failed_radiogram"] = map[string]any{"code": float64(code)}
		}
		return event{ID: id, Kind: "state", Device: "0a0101", State: map[string]any{"rf_address": "0a0101", "state": st}}
	}
	run := func(codes ...int) []event {
		var out []event
		for i, c := range codes {
			out = append(out, line(int64(10+i), c))
		}
		return out
	}
	rt := func(r cube.RadiogramType) *cube.RadiogramType { return &r }
	for _, c := range []struct {
		name   string
		states []event
		from   int // the index of the line that set the flag
		now    *cube.RadiogramType
		want   *cube.RadiogramType
	}{
		{"the time push, then a setpoint", run(0x03, 0x40), 0, rt(0x40), rt(cube.RadiogramControlMode)},
		{"a setpoint, then a removal's link", run(0x40, 0x21), 0, rt(0x21), rt(cube.RadiogramRemoveLinkPartner)},
		{"two setpoints, the oldest", run(0x41, 0x40), 0, rt(0x40), rt(cube.RadiogramSetPointTemperature)},
		{"a configuration over a control", run(0x40, 0x11, 0x44), 0, rt(0x44), rt(cube.RadiogramConfigTemperatures)},
		{"a code the list lacks, then the time push, the oldest", run(0xf6, 0x03), 0, rt(0x03), rt(0xf6)},
		{"a line before the flag's counts not", run(0x21, 0x03, 0x40), 1, rt(0x40), rt(cube.RadiogramControlMode)},
		{"the state now, not yet in a line", run(0x03), 0, rt(0x10), rt(cube.RadiogramConfigWeekTemperatureProfile)},
		{"lines without one, the state now's", run(-1, -1), 0, rt(0x03), rt(cube.RadiogramTimeInformation)},
		{"none", run(-1), 0, nil, nil},
	} {
		got := flagRadiogram(c.states, &c.states[c.from], c.now)
		if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// GET /api/v1/log/alerts: a disconnect settled by the next connect, an
// error of the server's left, a device's transmit error while it is set,
// at the line that set it; after leaves out the older ones.
func TestLogAlertsRoute(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{PollInterval: 100 * time.Millisecond}))
	fc, ts, st := r.fc, r.ts, r.st
	fc.KeepErrors(true) // the transmit error lasts through the automatic reset of its report, until the test clears it
	ctx := t.Context()
	row, _, _ := st.Cube(ctx, "KEQ0000100")
	add := func(ev event, cubeID int64) {
		t.Helper()
		ev.settle()
		if err := st.InsertEvent(ctx, storedEvent(cubeID, ev)); err != nil {
			t.Fatal(err)
		}
	}
	add(event{Kind: "disconnected", Time: time.Now()}, row.ID)
	add(event{Kind: "connected", Time: time.Now(), Summary: map[string]any{"cause": "loss"}}, row.ID)
	add(event{Kind: "restart", Source: "system", Level: "error", Error: "no helper", Time: time.Now()}, 0)
	var out logAlertsView
	testkit.Eventually(t, "the restart's error", func() bool {
		return getJSON(t, ts, "", "/api/v1/log/alerts", &out) == 200 && len(out.Alerts) == 1
	})
	if a := out.Alerts[0]; a.Kind != "restart" || a.Level != "error" || out.Level != "error" || a.CubeSerial != "" {
		t.Fatalf("the alerts: %+v", out)
	}
	restart := out.Alerts[0].ID

	greeting := recorded(t)
	last := greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(last.Data)
	flagged := append([]byte(nil), raw...)
	// 0a010d: a transmit error, and its battery flag, which is no alert:
	// the battery's alerts are its level's (TestLogAlertsBatteryLevel)
	copy(flagged, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12 | 0x08, 0x01 | 0x80, 30, 42, 0, 0, 0})
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(flagged)})
	testkit.Eventually(t, "the transmit error", func() bool {
		return getJSON(t, ts, "", "/api/v1/log/alerts", &out) == 200 && len(out.Alerts) >= 2
	})
	if len(out.Alerts) != 2 {
		t.Fatalf("the transmit error and the battery flag: %+v, want the restart's and the error's alone", out.Alerts)
	}
	a := out.Alerts[0]
	if a.Kind != "state" || a.Flag != "error" || a.Device != "0a010d" || a.Level != "warn" || a.CubeSerial != "KEQ0000100" || a.ID <= restart || out.Level != "error" {
		t.Fatalf("the transmit error: %+v", out)
	}
	getJSON(t, ts, "", "/api/v1/log/alerts?after="+strconv.FormatInt(restart, 10), &out)
	if len(out.Alerts) != 1 || out.Alerts[0].Flag != "error" || out.Level != "warn" {
		t.Fatalf("after the restart's line: %+v", out)
	}

	fc.SetDeviceList(last)
	testkit.Eventually(t, "the error cleared", func() bool {
		return getJSON(t, ts, "", "/api/v1/log/alerts", &out) == 200 && len(out.Alerts) == 1
	})
	if code, _ := callAPI(t, ts, "GET", "/api/v1/log/alerts?after=x", "", ""); code != 400 {
		t.Fatalf("a bad after: %d", code)
	}
}

// GET /api/v1/log/alerts over the settings file read again and again
// (AP StartConfiguration, D11-A): of the reads that warn in a row, the
// newest alone is the alert, and the answer's level, the log's sign, is
// warn with it; a read without a finding leaves neither; another kind's
// warning and its counterpart leave it as it is; a start settles a
// read's warning, and its own notes, after its server_started, are the
// alert; a start without notes leaves none.
func TestLogAlertsSettingsReadInARow(t *testing.T) {
	t.Parallel()
	refused := []Refusal{{Settings: []string{"MASSIMO_HSTS"}, Error: `-hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more`}}
	notes := []string{"MASSIMO_HSTS is given on lines 3 and 4; the first wins"}
	// newest is the newest settings_read's id, with the store's written.
	newest := func(r *rig) int64 {
		t.Helper()
		rows := storekit.Events(t, r.st, store.EventQuery{Kind: "settings_read", Limit: 1})
		if len(rows) != 1 {
			t.Fatalf("the newest settings_read: %v", rows)
		}
		return rows[0].ID
	}
	// read writes a read's settings_read, a warning where it found a
	// refusal or a note, and answers its id.
	read := func(r *rig, refused []Refusal, notes []string) int64 {
		t.Helper()
		r.s.LogSettingsRead(t.Context(), "the settings file changed", nil, nil, refused, notes)
		return newest(r)
	}
	// sign checks the alerts, with the store's written: want's, newest
	// first, settings_read at warn, and the level warn with one, "" with
	// none.
	sign := func(r *rig, what string, want ...int64) {
		t.Helper()
		if err := r.st.FlushEvents(t.Context()); err != nil {
			t.Fatal(err)
		}
		var out logAlertsView
		if code := getJSON(t, r.ts, "", "/api/v1/log/alerts", &out); code != 200 {
			t.Fatalf("%s: GET: %d", what, code)
		}
		var got []int64
		for _, a := range out.Alerts {
			if a.Kind != "settings_read" || a.Level != "warn" {
				t.Fatalf("%s: an alert %+v", what, a)
			}
			got = append(got, a.ID)
		}
		level := ""
		if len(want) > 0 {
			level = "warn"
		}
		if !slices.Equal(got, want) || out.Level != level {
			t.Fatalf("%s: the alerts %v at %q, want %v at %q", what, got, out.Level, want, level)
		}
	}
	first := startServer(t, stored())
	sign(first, "the start")
	sign(first, "a refusal", read(first, refused, nil))
	sign(first, "a note after it", read(first, nil, notes))
	sign(first, "both after it", read(first, refused, notes))
	read(first, nil, nil)
	sign(first, "a read without a finding")
	last := read(first, refused, nil)
	sign(first, "a refusal again", last)
	first.s.LogRotated("size", "serve.log.1", 1, nil, errors.New("log not rotated: permission denied"))
	first.s.LogRotated("size", "serve.log.1", 1, nil, nil)
	sign(first, "a failed rotation and a good one after it", last)
	first.stop()

	second := startServer(t, again(first), withOptions(Options{SettingsNotes: notes}))
	start := newest(second)
	if start <= last {
		t.Fatalf("the start's notes: no settings_read after %d", last)
	}
	sign(second, "the start's notes", start)
	sign(second, "a read after the start's notes", read(second, refused, notes))
	second.stop()

	third := startServer(t, again(second))
	sign(third, "a start without notes")
}

// A person's marks (Block 2): all hides the alerts up to its id, a
// line's mark that line alone; another person's alerts stay; a document
// that is not marks is refused.
func TestLogAlertsSeenMarks(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	ctx := t.Context()
	anna := userToken(t, st, "anna", store.RoleOwner)
	ben := userToken(t, st, "ben", store.RoleOwner)
	var ids []int64
	for i := 0; i < 3; i++ {
		ev := event{Kind: "restart", Source: "system", Level: "error", Time: time.Now()}
		ev.settle()
		if err := st.InsertEvent(ctx, storedEvent(0, ev)); err != nil {
			t.Fatal(err)
		}
	}
	alerts := func(token string) []int64 {
		t.Helper()
		var out logAlertsView
		if code := getJSON(t, ts, token, "/api/v1/log/alerts", &out); code != 200 {
			t.Fatalf("GET: %d", code)
		}
		var got []int64
		for _, a := range out.Alerts {
			got = append(got, a.ID)
		}
		return got
	}
	ids = alerts(anna)
	if len(ids) != 3 {
		t.Fatalf("the alerts: %v", ids)
	}
	newest, middle, oldest := ids[0], ids[1], ids[2]
	put := func(body string) int {
		t.Helper()
		code, _ := callAPI(t, ts, "PUT", "/api/v1/me/preferences/log.seen", anna, body)
		return code
	}
	if code := put(`{"all": ` + strconv.FormatInt(oldest, 10) + `, "lines": [` + strconv.FormatInt(newest, 10) + `]}`); code != 200 {
		t.Fatalf("PUT: %d", code)
	}
	if got := alerts(anna); !slices.Equal(got, []int64{middle}) {
		t.Fatalf("anna's alerts after her marks: %v, want %d", got, middle)
	}
	if got := alerts(ben); len(got) != 3 {
		t.Fatalf("ben's alerts: %v", got)
	}
	for _, bad := range []string{`{"all": -1}`, `{"all": 1, "lines": [0]}`, `{"seen": 1}`, `[1]`} {
		if code := put(bad); code != 400 {
			t.Errorf("PUT %s: %d", bad, code)
		}
	}
}

// alertView is an alert as GET /api/v1/log/alerts answers it, each
// field as its JSON has it, or nil where it has none.
type alertView struct {
	ID         int64          `json:"id"`
	Kind       string         `json:"kind"`
	Level      string         `json:"level"`
	CubeSerial string         `json:"cube_serial"`
	Seen       *bool          `json:"seen"`
	Settle     *bool          `json:"settle"`
	Line       map[string]any `json:"line"`
}

// alertsOf asks GET /api/v1/log/alerts with the query q as token's
// user, and answers the alerts and the worst level.
func alertsOf(t *testing.T, ts *httptest.Server, token, q string) ([]alertView, string) {
	t.Helper()
	var out struct {
		Level  string      `json:"level"`
		Alerts []alertView `json:"alerts"`
	}
	if code := getJSON(t, ts, token, "/api/v1/log/alerts"+q, &out); code != 200 {
		t.Fatalf("GET the alerts%s: %d", q, code)
	}
	return out.Alerts, out.Level
}

// alertIDs are the ids of alerts, newest first, as they come.
func alertIDs(alerts []alertView) []int64 {
	var out []int64
	for _, a := range alerts {
		out = append(out, a.ID)
	}
	return out
}

// insertLine writes ev into the store's log, the Cube's of cubeID or,
// with 0, the server's, settled as the server settles an event.
func insertLine(t *testing.T, st *store.Store, cubeID int64, ev event) {
	t.Helper()
	if ev.Time.IsZero() {
		ev.Time = time.Now()
	}
	ev.settle()
	if err := st.InsertEvent(t.Context(), storedEvent(cubeID, ev)); err != nil {
		t.Fatal(err)
	}
}

// byKind are the ids of the alerts by their kind, of one alert each.
func byKind(t *testing.T, alerts []alertView) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	for _, a := range alerts {
		if _, twice := out[a.Kind]; twice {
			t.Fatalf("two alerts of the kind %s: %v", a.Kind, alerts)
		}
		out[a.Kind] = a.ID
	}
	return out
}

// GET /api/v1/log/alerts with seen=true lists the alerts the person
// marked seen beside the others, each with seen, and the level the
// worst of them; without it the marked ones are left out, and no alert
// has seen. With lines=true each alert carries its line as GET
// /api/v1/log lists it. A kind that nothing but a person settles has
// settle (AP OpenAlerts, Block 2: D2-B, D4-A).
func TestLogAlertsSeenAndLines(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	row, _, _ := st.Cube(t.Context(), "KEQ0000100")
	anna := userToken(t, st, "anna", store.RoleOwner)
	insertLine(t, st, 0, event{Kind: "restart", Source: "system", Level: "error", Error: "no helper"})
	insertLine(t, st, row.ID, event{Kind: "disconnected"})
	insertLine(t, st, row.ID, event{Kind: "proxy_discarded", Source: "proxy", Level: "warn", Summary: map[string]any{"remote": "192.0.2.10", "duty_pct": 100}})
	all, _ := alertsOf(t, ts, anna, "")
	ids := byKind(t, all)
	if len(all) != 3 || ids["restart"] == 0 || ids["disconnected"] == 0 || ids["proxy_discarded"] == 0 {
		t.Fatalf("the alerts: %+v, want the restart's, the disconnect's and the discard's", all)
	}
	restart := ids["restart"]
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/me/preferences/log.seen", anna, `{"all": 0, "lines": [`+strconv.FormatInt(restart, 10)+`]}`); code != 200 {
		t.Fatalf("PUT the marks: %d", code)
	}

	unseen, level := alertsOf(t, ts, anna, "")
	if got := alertIDs(unseen); slices.Contains(got, restart) || len(got) != 2 || level != "warn" {
		t.Fatalf("without seen: %v at %q, want the two unmarked at warn", got, level)
	}
	for _, a := range unseen {
		if a.Seen != nil || a.Line != nil {
			t.Errorf("without seen and lines: %+v has seen or line", a)
		}
	}

	both, level := alertsOf(t, ts, anna, "?seen=true")
	if len(both) != 3 || level != "error" {
		t.Fatalf("with seen: %+v at %q, want the three at error", both, level)
	}
	for _, a := range both {
		if a.Seen == nil || *a.Seen != (a.ID == restart) {
			t.Errorf("with seen: %s %d has seen %v, want %v", a.Kind, a.ID, a.Seen, a.ID == restart)
		}
		if settle := a.Settle != nil && *a.Settle; settle != (a.Kind == "proxy_discarded") {
			t.Errorf("%s: settle %v", a.Kind, a.Settle)
		}
	}

	var log []map[string]any
	if code := getJSON(t, ts, anna, "/api/v1/log?level=warn&limit=1000", &log); code != 200 {
		t.Fatalf("GET the log: %d", code)
	}
	lines := map[int64]map[string]any{}
	for _, l := range log {
		id, _ := l["id"].(float64)
		lines[int64(id)] = l
	}
	withLines, _ := alertsOf(t, ts, anna, "?lines=true")
	if len(withLines) != 2 {
		t.Fatalf("with lines: %+v, want the two unmarked", withLines)
	}
	for _, a := range withLines {
		if a.Seen != nil {
			t.Errorf("with lines alone: %s has seen", a.Kind)
		}
		if want := lines[a.ID]; want == nil || !reflect.DeepEqual(a.Line, want) {
			t.Errorf("%s's line: %v, want %v as GET /api/v1/log lists it", a.Kind, a.Line, want)
		}
	}
	if got, _ := alertsOf(t, ts, anna, "?seen=true&lines=true"); len(got) != 3 || got[0].Line == nil || got[0].Seen == nil {
		t.Errorf("with seen and lines: %+v", got)
	}
	for _, q := range []string{"?seen=x", "?lines=maybe"} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/log/alerts"+q, anna, ""); code != 400 {
			t.Errorf("GET the alerts%s: %d, want 400", q, code)
		}
	}
}

// POST /api/v1/log/alerts/{id}/settle (AP OpenAlerts, Block 2: D10-B,
// D12-A, D14-A): a proxy_discarded settled by one person and an
// open_setup by another leave the alerts of both, each by a settled
// line at info in the alert's log, the Cube's or the server's, with the
// line, the kind and the person; a second settle finds it settled. A
// failed command and an unconfirmed write, which their counterpart
// settles too, carry settle and are settled so as well (Block 4,
// D15-A), and so is a wall thermostat's mode reset, which its room's
// agreement settles too (Block 5, D16-A). A disconnect, which the next
// connect settles, is 409; an unknown id 404, and so is an audit line
// for a person without audit.
func TestLogAlertSettle(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	row, _, _ := st.Cube(t.Context(), "KEQ0000100")
	anna := userToken(t, st, "anna", store.RoleOwner)
	ben := userToken(t, st, "ben", store.RoleViewer)
	insertLine(t, st, row.ID, event{Kind: "proxy_discarded", Source: "proxy", Level: "warn", Summary: map[string]any{"remote": "192.0.2.10", "duty_pct": 100}})
	insertLine(t, st, 0, event{Kind: "open_setup", Source: "system", Level: "warn", Summary: map[string]any{"user": "anna", "role": "owner"}})
	insertLine(t, st, row.ID, event{Kind: "disconnected"})
	insertLine(t, st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", Summary: map[string]any{"user": "nobody", "remote": "192.0.2.10"}, audit: true})
	insertLine(t, st, row.ID, event{Kind: "command", Source: "queue", Level: "warn", Device: "0a0101", Error: "no answer",
		Summary: map[string]any{"state": "failed", "step": 1, "key": "temp:0a0101"}})
	insertLine(t, st, row.ID, event{Kind: "unconfirmed", Source: "device", Level: "warn", Device: "0a0101",
		Summary: map[string]any{"write": "lock", "target": "device:0a0101", "source": "api", "outcome": "not_confirmed", "minutes": 5, "confirmed": 0}})
	insertLine(t, st, row.ID, event{Kind: "wall_reset", Source: "device", Level: "warn", Device: "0a0201",
		Summary: map[string]any{"mode": "auto", "was_mode": "manual", "silent_min": 12, "room": 1}})
	open, _ := alertsOf(t, ts, anna, "")
	ids := byKind(t, open)
	discarded, setup, lost, failed := ids["proxy_discarded"], ids["open_setup"], ids["disconnected"], ids["login_failed"]
	command, unconfirmed, wall := ids["command"], ids["unconfirmed"], ids["wall_reset"]
	if discarded == 0 || setup == 0 || lost == 0 || failed == 0 || command == 0 || unconfirmed == 0 || wall == 0 {
		t.Fatalf("the alerts: %v", ids)
	}
	for _, a := range open {
		want := a.Kind != "disconnected" && a.Kind != "login_failed"
		if settle := a.Settle != nil && *a.Settle; settle != want {
			t.Errorf("%s: settle %v, want %v", a.Kind, a.Settle, want)
		}
	}
	settle := func(token string, id string) (int, string) {
		t.Helper()
		return callAPI(t, ts, "POST", "/api/v1/log/alerts/"+id+"/settle", token, "")
	}
	settleID := func(token string, id int64) (int, string) {
		t.Helper()
		return settle(token, strconv.FormatInt(id, 10))
	}
	codeOf := func(body string) string {
		var e struct {
			Code string `json:"code"`
		}
		json.Unmarshal([]byte(body), &e)
		return e.Code
	}

	code, body := settleID(anna, discarded)
	var ok map[string]any
	if json.Unmarshal([]byte(body), &ok); code != 200 || !reflect.DeepEqual(ok, map[string]any{"ok": true}) {
		t.Fatalf("anna settles the discard: %d %s, want 200 {\"ok\": true}", code, body)
	}
	if code, body := settleID(ben, setup); code != 200 {
		t.Fatalf("ben settles the open setup: %d %s", code, body)
	}
	if code, body := settleID(anna, command); code != 200 {
		t.Fatalf("anna settles the failed command: %d %s", code, body)
	}
	if code, body := settleID(ben, unconfirmed); code != 200 {
		t.Fatalf("ben settles the unconfirmed write: %d %s", code, body)
	}
	if code, body := settleID(anna, wall); code != 200 {
		t.Fatalf("anna settles the wall thermostat's mode reset: %d %s", code, body)
	}
	for _, who := range []string{anna, ben} {
		got, _ := alertsOf(t, ts, who, "?seen=true")
		gotIDs := alertIDs(got)
		for _, id := range []int64{discarded, setup, command, unconfirmed, wall} {
			if slices.Contains(gotIDs, id) {
				t.Errorf("the alerts after the settles: %v, want no %d", gotIDs, id)
			}
		}
		if !slices.Contains(gotIDs, lost) {
			t.Errorf("the alerts after the settles: %v, want the disconnect %d", gotIDs, lost)
		}
	}

	var settled []event
	if code := getJSON(t, ts, anna, "/api/v1/log?kind=settled", &settled); code != 200 || len(settled) != 5 {
		t.Fatalf("the settled lines: %d %+v", code, settled)
	}
	for i, want := range []struct {
		line       int64
		kind, cube string
		by         string
	}{
		{discarded, "proxy_discarded", "KEQ0000100", "anna"}, {setup, "open_setup", "", "ben"},
		{command, "command", "KEQ0000100", "anna"}, {unconfirmed, "unconfirmed", "KEQ0000100", "ben"},
		{wall, "wall_reset", "KEQ0000100", "anna"},
	} {
		l := settled[i]
		if l.Level != "info" || l.Source != "system" || l.CubeSerial != want.cube || summaryText(&l, "line") != strconv.FormatInt(want.line, 10) || summaryText(&l, "kind") != want.kind ||
			l.By == nil || l.By.Name != want.by {
			t.Errorf("settled line %d: %+v, want line %d, kind %s, Cube %q, by %s, source system at info", i, l, want.line, want.kind, want.cube, want.by)
		}
	}

	if code, body := settleID(anna, discarded); code != 404 || codeOf(body) != "alert_unknown" {
		t.Errorf("the discard settled again: %d %s, want 404 alert_unknown", code, body)
	}
	if code, body := settleID(anna, lost); code != 409 || codeOf(body) != "alert_settled_otherwise" {
		t.Errorf("the disconnect: %d %s, want 409 alert_settled_otherwise", code, body)
	}
	if code, body := settleID(anna, 999999999); code != 404 || codeOf(body) != "alert_unknown" {
		t.Errorf("an unknown id: %d %s, want 404 alert_unknown", code, body)
	}
	if code, body := settleID(ben, failed); code != 404 || codeOf(body) != "alert_unknown" {
		t.Errorf("the audit's line for ben, without audit: %d %s, want 404 alert_unknown", code, body)
	}
	if code, body := settleID(anna, failed); code != 409 {
		t.Errorf("the audit's line for anna, with audit: %d %s, want 409: a sign-in settles it", code, body)
	}
	if code, _ := settle(anna, "x"); code != 400 {
		t.Errorf("a bad id: %d, want 400", code)
	}
}

// unsettled with settled lines: a kind that nothing but a person
// settles is settled by a later settled of the same Cube (or the
// server's) whose line is its id, also one past what float64 prints
// whole; not by one naming another id, one before it or another
// Cube's; and a kind something else settles alone not at all. A failed
// command, which a person settles too (Block 4, D15-A), is settled by a
// settled line naming it or by its counterpart, the same key
// acknowledged, whichever comes; not by one naming another id. A wall
// thermostat's mode reset, which a person settles too (Block 5, D16-A),
// is settled by a settled line naming it, also one without a room, which
// no agreement settles; not by one naming another id.
func TestSettledSettles(t *testing.T) {
	t.Parallel()
	now := time.Now()
	ev := func(id int64, kind, cube string) event {
		return event{ID: id, Kind: kind, Level: "warn", CubeSerial: cube, Time: now.Add(time.Duration(id%1000-100) * time.Second)}
	}
	settled := func(id int64, cube string, line any) event {
		return event{ID: id, Kind: "settled", Level: "info", CubeSerial: cube, Summary: map[string]any{"line": line, "kind": "proxy_discarded"},
			Time: now.Add(time.Duration(id%1000-100) * time.Second)}
	}
	command := func(id int64, state, key string) event {
		e := ev(id, "command", "KEQ0000100")
		e.Device, e.Summary = "0a0101", map[string]any{"state": state, "key": key}
		if state == "acknowledged" {
			e.Level = "info"
		}
		return e
	}
	settledOf := func(id int64, kind string, line any) event {
		e := settled(id, "KEQ0000100", line)
		e.Summary["kind"] = kind
		return e
	}
	wallReset := func(id int64, room any) event {
		e := ev(id, "wall_reset", "KEQ0000100")
		e.Device, e.Summary = "0a0201", map[string]any{"mode": "auto", "was_mode": "manual"}
		if room != nil {
			e.Summary["room"] = room
		}
		return e
	}
	lines := []event{
		ev(1, "proxy_discarded", "KEQ0000100"),
		ev(3, "proxy_discarded", "KEQ0000100"),
		ev(5, "open_setup", ""),
		ev(8, "proxy_delete_refused", "KEQ0000100"),
		ev(10, "disconnected", "KEQ0000100"),
		ev(12, "proxy_discarded", "KEQ0000100"),
		command(20, "failed", "mode:0a0101"),
		command(22, "failed", "temp:0a0101"),
		command(24, "failed", "lock:0a0101"),
		wallReset(30, uint8(1)),
		wallReset(32, nil),
		wallReset(34, uint8(1)),
		ev(2000001, "structure", "KEQ0000100"),
	}
	settling := []event{
		settled(2, "KEQ0000100", int64(1)),        // settles 1
		settled(4, "KEQ0000100", float64(99)),     // another id
		settled(6, "", float64(5)),                // the server's settles the server's
		settled(7, "KEQ0000100", float64(8)),      // before the alert
		settled(11, "KEQ0000100", float64(10)),    // a disconnect is the next connect's
		settled(13, "KEQ0000200", float64(12)),    // another Cube's
		settled(2000002, "KEQ0000100", 2000001.0), // as the store gives it back

		// the failed commands
		settledOf(21, "command", float64(20)),      // a person settles 20
		command(23, "acknowledged", "temp:0a0101"), // its counterpart settles 22
		settledOf(25, "command", float64(99)),      // another id: 24 stays open

		// the wall thermostat's mode resets
		settledOf(31, "wall_reset", float64(30)), // a person settles 30
		settledOf(33, "wall_reset", float64(32)), // and 32, without a room
		settledOf(35, "wall_reset", float64(99)), // another id: 34 stays open
	}
	var got []int64
	for _, a := range unsettled(lines, settling, now) {
		got = append(got, a.ID)
	}
	if want := []int64{3, 8, 10, 12, 24, 34}; !slices.Equal(got, want) {
		t.Fatalf("unsettled %v, want %v", got, want)
	}
}

// A removed Cube's alerts go with its row (D13): its disconnect, which
// only its next connect would settle, leaves the alerts once DELETE
// /api/v1/cubes/{sn} removed it.
func TestLogAlertsCubeRemoved(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	row, _, _ := st.Cube(t.Context(), "KEQ0000100")
	anna := userToken(t, st, "anna", store.RoleOwner)
	insertLine(t, st, row.ID, event{Kind: "disconnected"})
	if got, _ := alertsOf(t, ts, anna, ""); len(got) != 1 || got[0].Kind != "disconnected" || got[0].CubeSerial != "KEQ0000100" {
		t.Fatalf("the alerts: %+v, want the disconnect", got)
	}
	if code, body := callAPI(t, ts, "DELETE", "/api/v1/cubes/KEQ0000100", anna, ""); code != 200 {
		t.Fatalf("DELETE the Cube: %d %s", code, body)
	}
	if got, level := alertsOf(t, ts, anna, "?seen=true"); len(got) != 0 || level != "" {
		t.Fatalf("the alerts after the removal: %+v at %q, want none", got, level)
	}
}
