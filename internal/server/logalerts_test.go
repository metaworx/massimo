// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's unsettled warnings and errors (AP LogAlerts v1.0, Block 1):
// each kind settled by its counterpart for the same Cube, a hold by its
// end, one without a counterpart left; a device's flag while it is set;
// a failed sign-in until someone who may settles it (AP FailedSignIns
// v1.0, Block 1).

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// unsettled is what the store's state must say (settler.go), worked out
// from the lines alone, as the alerts were at every read before the row
// kept it: the oracle of TestSettledStateEqualsTheRules. They are the
// warnings and errors of lines (oldest first) that no
// later event of settling, later by its id, settles, or that have not
// ended by now; of a kind a person settles, no later settled line names
// (settledBy), nor, where it has one, its counterpart.
func unsettled(lines, settling []event, now time.Time) []logAlert {
	var out []logAlert
	for i := range lines {
		a := &lines[i]
		rule := settleRules[a.Kind]
		if rule.ends != nil && !rule.ends(a).After(now) {
			continue
		}
		byPerson := bySettle(a.Kind)
		settled := false
		for j := range settling {
			l := &settling[j]
			if byPerson && settledBy(a, l) ||
				l.ID > a.ID && l.CubeSerial == a.CubeSerial && (belowWarn(l) || rule.any) && slices.Contains(rule.by, l.Kind) && (rule.when == nil || rule.when(l)) && (rule.match == nil || rule.match(a, l)) {
				settled = true
				break
			}
		}
		if !settled {
			out = append(out, alertOf(a, a.Level, ""))
		}
	}
	return out
}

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
	if len(out.Alerts) != 1 || out.Alerts[0].Flag != "error" || out.Level != "error" {
		t.Fatalf("after the restart's line: %+v, want the flag's alone, at the level of all", out)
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
	Device     string         `json:"device"`
	Flag       string         `json:"flag"`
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
	if got := alertIDs(unseen); slices.Contains(got, restart) || len(got) != 2 || level != "error" {
		t.Fatalf("without seen: %v at %q, want the two unmarked, at the level of all", got, level)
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
// connect settles, is 409; an unknown id 404, and so is a failed sign-in
// on another's name for a person who does not see it, which an owner
// settles (AP FailedSignIns v1.0, D1-C: TestSettleFailedSignIn).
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
		want := a.Kind != "disconnected"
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
	if code, body := settleID(anna, failed); code != 200 {
		t.Errorf("the failed sign-in for anna, an owner: %d %s, want 200", code, body)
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

// An alert is settled by a line logged after it whatever their times,
// as where the server's clock was set back between them (AP ClockWakeup
// v1.1, Block 5): a disconnect by a connect stamped an hour before it,
// and a failed sign-in stamped an hour ahead by its settle, among the
// alerts and among the person's own (GET /api/v1/me).
func TestAlertsSettledByOrder(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	row, _, _ := st.Cube(t.Context(), "KEQ0000100")
	anna := userToken(t, st, "anna", store.RoleOwner)
	now := time.Now()
	insertLine(t, st, row.ID, event{Kind: "disconnected", Time: now})
	if got, _ := alertsOf(t, ts, anna, ""); len(got) != 1 || got[0].Kind != "disconnected" {
		t.Fatalf("the alerts: %+v, want the disconnect", got)
	}
	insertLine(t, st, row.ID, event{Kind: "connected", Time: now.Add(-time.Hour), Summary: map[string]any{"cause": "loss"}})
	if got, _ := alertsOf(t, ts, anna, ""); len(got) != 0 {
		t.Errorf("the alerts: %+v, want the disconnect settled by the connect logged after it, an hour earlier by its time", got)
	}

	own := func() []failedSignIn {
		t.Helper()
		code, body := callAPI(t, ts, "GET", "/api/v1/me", anna, "")
		var me struct {
			FailedSignIns []failedSignIn `json:"failed_sign_ins"`
		}
		if err := json.Unmarshal([]byte(body), &me); code != 200 || err != nil {
			t.Fatalf("GET /api/v1/me: %d %v %s", code, err, body)
		}
		return me.FailedSignIns
	}
	failed := addFailedSignIn(t, st, "anna", now.Add(time.Hour))
	if got := own(); len(got) != 1 || got[0].ID != failed {
		t.Fatalf("anna's own failed sign-ins: %+v, want %d", got, failed)
	}
	if code, e := settleAlert(t, ts, anna, failed); code != 200 {
		t.Fatalf("anna settles her failed sign-in: %d %s", code, e)
	}
	if got, _ := alertsOf(t, ts, anna, ""); slices.Contains(alertIDs(got), failed) {
		t.Errorf("the alerts after the settle: %+v, want no %d", got, failed)
	}
	if got := own(); len(got) != 0 {
		t.Errorf("anna's own failed sign-ins after the settle: %+v, want none: the settle is logged after it, an hour earlier by its time", got)
	}
}

// addFailedSignIn writes into the store a failed sign-in on name, at at
// or now for the zero time, as logSignIn writes one, and answers its
// line's id.
func addFailedSignIn(t *testing.T, st *store.Store, name string, at time.Time) int64 {
	t.Helper()
	insertLine(t, st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", Time: at,
		Summary: map[string]any{"user": name, "remote": "192.0.2.10"}, audit: true})
	return storekit.Events(t, st, store.EventQuery{Kind: "login_failed", Audit: true, Limit: 1})[0].ID
}

// signInAlerts are the alerts of token's user, each a failed sign-in, by
// their lines' ids: whether each has settle.
func signInAlerts(t *testing.T, ts *httptest.Server, token string) map[int64]bool {
	t.Helper()
	alerts, _ := alertsOf(t, ts, token, "")
	out := map[int64]bool{}
	for _, a := range alerts {
		if a.Kind != "login_failed" {
			t.Fatalf("an alert %+v, want failed sign-ins alone", a)
		}
		out[a.ID] = a.Settle != nil && *a.Settle
	}
	return out
}

// settleAlert asks token's user to settle the alert of line id, and
// answers the status and the error's code.
func settleAlert(t *testing.T, ts *httptest.Server, token string, id int64) (int, string) {
	t.Helper()
	status, body := callAPI(t, ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(id, 10)+"/settle", token, "")
	var e struct {
		Code string `json:"code"`
	}
	json.Unmarshal([]byte(body), &e)
	return status, e.Code
}

// A failed sign-in stays open: a later sign-in of the same name, which
// the log keeps too, settles it no more (AP FailedSignIns v1.0, Block 1:
// D1-C), also for the one who signed in.
func TestFailedSignInStays(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	if _, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOwner}, "anna-pass", 0); err != nil {
		t.Fatal(err)
	}
	if code, body := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"wrong"}`); code != 401 {
		t.Fatalf("a wrong password: %d %s", code, body)
	}
	code, body := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"anna-pass"}`)
	if code != 200 {
		t.Fatalf("the right one: %d %s", code, body)
	}
	var sess struct {
		Token string `json:"token"`
	}
	json.Unmarshal([]byte(body), &sess)
	var lines []event
	if code := getJSON(t, ts, sess.Token, "/api/v1/log?kind=login", &lines); code != 200 || len(lines) != 1 {
		t.Fatalf("the sign-in's line: %d %+v", code, lines)
	}
	alerts, level := alertsOf(t, ts, sess.Token, "")
	if len(alerts) != 1 || alerts[0].Kind != "login_failed" || alerts[0].ID >= lines[0].ID || level != "warn" || alerts[0].Settle == nil || !*alerts[0].Settle {
		t.Fatalf("the alerts after the sign-in %d: %+v at %q, want the failed one before it, to settle", lines[0].ID, alerts, level)
	}
}

// A failed sign-in is settled by hand by who may (AP FailedSignIns v1.0,
// Block 1: D1-C, D9-A, D10-A, D11-A). A holder of users settles any
// name's, an unknown name's among them, and has them among its alerts
// also without audit; a holder of guests a guest's, which it sees without
// audit, and no other: 404 where it does not see it, 403 where audit
// shows it; a person their own, without audit and without it among their
// alerts, but none from before their account was made. The settled line
// is the audit's, and settles the alert for every reader, with audit or
// without.
func TestSettleFailedSignIn(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	for _, role := range []store.Role{
		{Key: "keeper", Capabilities: []string{"read", "users"}},
		{Key: "host", Capabilities: []string{"read", "guests", "audit"}},
		{Key: "auditor", Capabilities: []string{"read", "audit"}},
	} {
		if _, err := st.AddRole(t.Context(), role, 0); err != nil {
			t.Fatal(err)
		}
	}
	// on ben's name before his account was made, as on a removed user's
	before := addFailedSignIn(t, st, "ben", time.Now().Add(-time.Hour))
	olga := userToken(t, st, "olga", store.RoleOwner)
	kim := userToken(t, st, "kim", "keeper")            // users, without audit
	mona := userToken(t, st, "mona", store.RoleManager) // guests, without audit
	hugo := userToken(t, st, "hugo", "host")            // guests and audit
	ada := userToken(t, st, "ada", "auditor")           // audit alone
	ben := userToken(t, st, "ben", store.RoleViewer)    // none of them
	gina := userToken(t, st, "gina", store.RoleGuest)
	nobody := addFailedSignIn(t, st, "nobody", time.Time{}) // no user's name
	guest1 := addFailedSignIn(t, st, "gina", time.Time{})
	guest2 := addFailedSignIn(t, st, "gina", time.Time{})
	ben1 := addFailedSignIn(t, st, "ben", time.Time{})
	ben2 := addFailedSignIn(t, st, "ben", time.Time{})
	adas := addFailedSignIn(t, st, "ada", time.Time{})

	sees := func(who, token string, want map[int64]bool) {
		t.Helper()
		if got := signInAlerts(t, ts, token); !maps.Equal(got, want) {
			t.Errorf("%s's alerts %v, want %v (line: settle)", who, got, want)
		}
	}
	all := map[int64]bool{before: true, nobody: true, guest1: true, guest2: true, ben1: true, ben2: true, adas: true}
	sees("olga", olga, all)
	sees("kim", kim, all)
	sees("mona", mona, map[int64]bool{guest1: true, guest2: true})
	sees("hugo", hugo, map[int64]bool{before: false, nobody: false, guest1: true, guest2: true, ben1: false, ben2: false, adas: false})
	sees("ada", ada, map[int64]bool{before: false, nobody: false, guest1: false, guest2: false, ben1: false, ben2: false, adas: true})
	sees("ben", ben, map[int64]bool{})
	// a guest is scoped: its alerts are its own account's alone, each to
	// settle (AP Apartments v1.5, Block 10, part 10d)
	sees("gina", gina, map[int64]bool{guest1: true, guest2: true})

	for _, c := range []struct {
		what, token string
		line        int64
		status      int
		code        string
	}{
		{"ben, a guest's", ben, guest1, 404, "alert_unknown"},
		{"ben, an unknown name's", ben, nobody, 404, "alert_unknown"},
		{"ben, one on his name from before his account", ben, before, 404, "alert_unknown"},
		{"mona, an unknown name's", mona, nobody, 404, "alert_unknown"},
		{"mona, no guest's", mona, ben1, 404, "alert_unknown"},
		{"hugo, an unknown name's that he sees", hugo, nobody, 403, "alert_settle_forbidden"},
		{"hugo, no guest's that he sees", hugo, ben1, 403, "alert_settle_forbidden"},
		{"ada, a guest's that she sees", ada, guest1, 403, "alert_settle_forbidden"},
	} {
		if status, code := settleAlert(t, ts, c.token, c.line); status != c.status || code != c.code {
			t.Errorf("%s: %d %s, want %d %s", c.what, status, code, c.status, c.code)
		}
	}
	settles := []struct {
		by, token string
		line      int64
	}{
		{"ben", ben, ben1},     // his own, without audit and not among his alerts
		{"ada", ada, adas},     // her own, among her alerts
		{"mona", mona, guest1}, // a guest's, without audit
		{"hugo", hugo, guest2}, // a guest's
		{"kim", kim, nobody},   // an unknown name's, without audit
		{"olga", olga, before}, // a user's
	}
	for _, c := range settles {
		if status, code := settleAlert(t, ts, c.token, c.line); status != 200 {
			t.Fatalf("%s settles line %d: %d %s", c.by, c.line, status, code)
		}
	}
	for _, token := range []string{ben, olga} {
		if status, code := settleAlert(t, ts, token, ben1); status != 404 || code != "alert_unknown" {
			t.Errorf("a failed sign-in settled again: %d %s, want 404 alert_unknown", status, code)
		}
	}
	sees("olga after the settles", olga, map[int64]bool{ben2: true})
	sees("kim after the settles", kim, map[int64]bool{ben2: true})
	sees("mona after the settles", mona, map[int64]bool{})
	sees("hugo after the settles", hugo, map[int64]bool{ben2: false})
	sees("ada after the settles", ada, map[int64]bool{ben2: false})

	var lines []event
	if code := getJSON(t, ts, olga, "/api/v1/log?kind=settled", &lines); code != 200 || len(lines) != len(settles) {
		t.Fatalf("the settled lines: %d %+v", code, lines)
	}
	for i, want := range settles {
		l := lines[i]
		if l.Level != "info" || l.Source != "system" || l.CubeSerial != "" || summaryID(&l, "line") != want.line || summaryText(&l, "kind") != "login_failed" ||
			l.By == nil || l.By.Name != want.by {
			t.Errorf("settled line %d: %+v, want line %d, kind login_failed, by %s, the server's at info", i, l, want.line, want.by)
		}
	}
	for who, token := range map[string]string{"kim": kim, "ben": ben} {
		var unseen []event
		if code := getJSON(t, ts, token, "/api/v1/log?kind=settled", &unseen); code != 200 || len(unseen) != 0 {
			t.Errorf("%s's settled lines, without audit: %d %+v, want none: they are the audit's", who, code, unseen)
		}
	}
}

// GET /api/v1/me, and the answer a sign-in gives, list the failed
// sign-ins on a regular user's own name since the account was made that
// nobody has settled, newest first (AP FailedSignIns v1.0, Block 1: D5-B,
// D11-A): none of another name, none from before the account, none once
// settled, and then no field; none through an integration, and none on an
// open server, where anyone settles them.
func TestMeFailedSignIns(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	ctx := t.Context()
	addFailedSignIn(t, st, "anna", time.Now().Add(-time.Hour)) // before her account
	userToken(t, st, "olga", store.RoleOwner)
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleViewer}, "anna-pass", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	userToken(t, st, "ben", store.RoleViewer)
	signIn := func(name, password string) (int, string) {
		t.Helper()
		return callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"`+password+`"}`)
	}
	for _, name := range []string{"anna", "ben", " Anna"} {
		if code, body := signIn(name, "wrong"); code != 401 {
			t.Fatalf("a wrong password of %q: %d %s", name, code, body)
		}
	}
	rows := storekit.Events(t, st, store.EventQuery{Kind: "login_failed", Audit: true, Limit: 10})
	if len(rows) != 4 {
		t.Fatalf("the failed sign-ins: %v", rows)
	}
	both := []int64{rows[0].ID, rows[2].ID} // " Anna", then "anna": ben's between
	listed := func(what, body string) []int64 {
		t.Helper()
		var out struct {
			FailedSignIns []failedSignIn `json:"failed_sign_ins"`
		}
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("%s: %v: %s", what, err, body)
		}
		var ids []int64
		for _, f := range out.FailedSignIns {
			if f.Remote != "127.0.0.1" || f.Time.Before(anna.CreatedAt) {
				t.Errorf("%s: %+v, want it from 127.0.0.1, since the account", what, f)
			}
			ids = append(ids, f.ID)
		}
		if len(ids) == 0 && strings.Contains(body, "failed_sign_ins") {
			t.Errorf("%s: an empty failed_sign_ins, want none: %s", what, body)
		}
		return ids
	}
	me := func(token string) string {
		t.Helper()
		code, body := callAPI(t, ts, "GET", "/api/v1/me", token, "")
		if code != 200 {
			t.Fatalf("GET /api/v1/me: %d %s", code, body)
		}
		return body
	}
	if got := listed("me", me(key)); !slices.Equal(got, both) {
		t.Fatalf("me: %v, want %v, newest first", got, both)
	}
	if got := signInAlerts(t, ts, key); len(got) != 0 {
		t.Errorf("anna's alerts, without users, guests or audit: %v, want none", got)
	}
	code, body := signIn("anna", "anna-pass")
	if code != 200 {
		t.Fatalf("anna signs in: %d %s", code, body)
	}
	var sess struct {
		Token string `json:"token"`
	}
	json.Unmarshal([]byte(body), &sess)
	if got := listed("the sign-in's answer", body); !slices.Equal(got, both) {
		t.Errorf("the sign-in's answer: %v, want %v", got, both)
	}
	if got := listed("me after the sign-in", me(sess.Token)); !slices.Equal(got, both) {
		t.Errorf("me after the sign-in: %v, want %v: a sign-in settles nothing", got, both)
	}

	// Through an integration: its key, and a call for its user linked to
	// anna, which neither sees nor settles hers.
	i, ikey := registerHA(t, st, []string{"read"})
	if _, err := st.IntegrationUser(ctx, i, store.IntegrationSeen{Subject: haAnna, Name: "Anna", Level: LevelView}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.LinkIntegrationUser(ctx, i.ID, haAnna, anna.ID, 0); err != nil {
		t.Fatal(err)
	}
	for what, headers := range map[string]map[string]string{"the integration's key": nil, "a call for anna's": as(haAnna, LevelView)} {
		resp, body := callWith(t, ts, "GET", "/api/v1/me", ikey, "", headers)
		if resp.StatusCode != 200 || strings.Contains(body, "failed_sign_ins") {
			t.Errorf("me through %s: %d %s, want no failed_sign_ins", what, resp.StatusCode, body)
		}
	}
	resp, body := callWith(t, ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(both[0], 10)+"/settle", ikey, "", as(haAnna, LevelView))
	if resp.StatusCode != 404 || !strings.Contains(body, "alert_unknown") {
		t.Errorf("anna's settled through an integration: %d %s, want 404 alert_unknown", resp.StatusCode, body)
	}

	if status, code := settleAlert(t, ts, sess.Token, both[0]); status != 200 {
		t.Fatalf("anna settles the newer: %d %s", status, code)
	}
	if got := listed("me after one settle", me(sess.Token)); !slices.Equal(got, both[1:]) {
		t.Errorf("me after one settle: %v, want %v", got, both[1:])
	}
	if status, code := settleAlert(t, ts, key, both[1]); status != 200 {
		t.Fatalf("anna settles the older: %d %s", status, code)
	}
	if got := listed("me after both settles", me(sess.Token)); len(got) != 0 {
		t.Errorf("me after both settles: %v, want none", got)
	}
	code, body = signIn("anna", "anna-pass")
	if got := listed("a sign-in after both settles", body); code != 200 || len(got) != 0 {
		t.Errorf("a sign-in after both settles: %d %v", code, got)
	}

	// An open server, which has no regular user: nobody's own, and anyone
	// from the local network settles them.
	open := startServer(t, stored())
	line := addFailedSignIn(t, open.st, "anna", time.Time{})
	if code, body := callAPI(t, open.ts, "GET", "/api/v1/me", "", ""); code != 200 || strings.Contains(body, "failed_sign_ins") {
		t.Errorf("me on an open server: %d %s, want no failed_sign_ins", code, body)
	}
	if got := signInAlerts(t, open.ts, ""); !maps.Equal(got, map[int64]bool{line: true}) {
		t.Errorf("the open server's alerts: %v, want %d to settle", got, line)
	}
	if status, code := settleAlert(t, open.ts, "", line); status != 200 {
		t.Errorf("the settle on the open server: %d %s", status, code)
	}
	if got := signInAlerts(t, open.ts, ""); len(got) != 0 {
		t.Errorf("the open server's alerts after the settle: %v, want none", got)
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

// A room's command that was passed on has no device: one of another room,
// failed or acknowledged, leaves its alert open, as its line is written
// and through the backfill. A device that moved stays the same device.
func TestCommandsWithoutADeviceSettleByRoom(t *testing.T) {
	t.Parallel()
	command := func(device, state string, more ...string) event {
		ev := event{Kind: "command", Source: "queue", Level: "warn", Device: device, Summary: map[string]any{"state": state, "key": ""}}
		if state == "acknowledged" {
			ev.Level = "info"
		} else {
			ev.Summary["asked"] = setByProxy
		}
		return ev
	}
	type line struct {
		ev   event
		room int // 0 for none, else the first or the second room
	}
	first := line{command("", "failed"), 1}
	// numbered is a proxy client's line, which names its room's number.
	numbered := func(state string, number, room int) line {
		ev := command("", state)
		ev.Summary["room"] = number
		return line{ev, room}
	}
	for _, c := range []struct {
		name  string
		lines []line
		open  []int // the lines still open, by their place
	}{
		{"another room fails", []line{first, {command("", "failed"), 2}}, []int{0, 1}},
		{"another room is acknowledged", []line{first, {command("", "acknowledged"), 2}}, []int{0}},
		{"its room is acknowledged", []line{first, {command("", "acknowledged"), 1}}, nil},
		{"no room is acknowledged", []line{first, {command("", "acknowledged"), 0}}, []int{0}},
		{"neither device nor room", []line{{command("", "failed"), 0}, {command("", "acknowledged"), 0}}, nil},
		{"a device that moved", []line{{command("0a0101", "failed"), 1}, {command("0a0101", "acknowledged"), 2}}, nil},
		{"a person's command of its room", []line{numbered("failed", 1, 1), {command("", "acknowledged"), 1}}, nil},
		{"a person's command of another room", []line{numbered("failed", 1, 1), {command("", "acknowledged"), 2}}, []int{0}},
		{"a person's command of no room, the alert's room unlisted", []line{numbered("failed", 7, 0), {command("", "acknowledged"), 0}}, []int{0}},
		{"a line from before the number", []line{first, numbered("acknowledged", 1, 1)}, nil},
		{"the number where the row is gone", []line{numbered("failed", 1, 0), numbered("acknowledged", 1, 1)}, nil},
		{"another number, neither room listed", []line{numbered("failed", 7, 0), numbered("acknowledged", 8, 0)}, []int{0}},
		{"a new room of the number is acknowledged", []line{numbered("failed", 1, 1), numbered("acknowledged", 1, 2)}, []int{0}},
		{"a new room of the number fails", []line{numbered("failed", 1, 1), numbered("failed", 1, 2)}, []int{0, 1}},
	} {
		for _, backfilled := range []bool{false, true} {
			st := storekit.Open(t, "")
			cube, err := st.AddCube(t.Context(), store.Cube{Serial: "KEQ0000100", Configured: true}, 0)
			if err != nil {
				t.Fatal(err)
			}
			rooms, err := st.SyncRooms(t.Context(), cube.ID, []uint8{1, 2})
			if err != nil || len(rooms) != 2 {
				t.Fatalf("rooms: %v %v", rooms, err)
			}
			settle := func() {
				if err := st.SetSettler(t.Context(), alertSettler()); err != nil {
					t.Fatal(err)
				}
			}
			if !backfilled {
				settle()
			}
			var ids []int64
			for _, l := range c.lines {
				se := storedEvent(cube.ID, l.ev)
				se.Time = time.Now()
				if l.room != 0 {
					se.RoomID = rooms[l.room-1].ID
				}
				if err := st.InsertEvent(t.Context(), se); err != nil {
					t.Fatal(err)
				}
				newest, err := st.NewestEventID(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				ids = append(ids, newest)
			}
			if backfilled {
				settle()
				if err := st.BackfillSettled(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			var got, want []int64
			for _, row := range storekit.Events(t, st, store.EventQuery{CubeIDs: []int64{cube.ID}, Kind: "command", Open: true, Forward: true}) {
				if row.Level >= store.LevelWarn {
					got = append(got, row.ID)
				}
			}
			for _, i := range c.open {
				want = append(want, ids[i])
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("%s, backfilled %v: open %v, want %v", c.name, backfilled, got, want)
			}
		}
	}
}
