// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A Cube's time-zone rules (AP Apartments v1.6, D75-A, cube_zone.go): the
// view and the apartment say where they differ from the server's zone, and
// POST …/time-zone gives the Cube the zone's rules, which the read-back's
// greeting shows. The recorded greeting's rules are GMT and BST, and the
// rig's zone is Europe/Zurich, so the fake's Cube is an hour behind all
// year. Its greeting's clock is of 2026-11-03.

import (
	"context"
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

const zoneURL = "/api/v1/cubes/KEQ0000100/time-zone"

// zoneAt is the server's clock of these tests, at the greeting's.
var zoneAt = clockGreeting.Add(20 * time.Second)

var (
	zoneCET  = cube.TimeZoneRule{Name: "CET", Month: 10, Hour: 3, OffsetSeconds: 3600}
	zoneCEST = cube.TimeZoneRule{Name: "CEST", Month: 3, Hour: 2, OffsetSeconds: 7200}
)

// setFakeRules gives the fake's Cube rules, as another app's v: does, and
// has the server read the new greeting.
func setFakeRules(t *testing.T, r *rig, winter, summer cube.TimeZoneRule) {
	t.Helper()
	line, err := cube.CmdSetTimeZone(winter, summer)
	if err != nil {
		t.Fatal(err)
	}
	if res := r.rt.queue.Enqueue(engine.Command{Key: "test_rules", Lines: []cube.Message{line}}).Wait(context.Background()); res.Err != nil {
		t.Fatal(res.Err)
	}
	clockReconnect(t, r)
}

// zoneApartment makes the apartment casa over a room of the rig's Cube.
func zoneApartment(t *testing.T, r *rig) {
	t.Helper()
	row, ok, err := r.st.Cube(t.Context(), "KEQ0000100")
	if err != nil || !ok {
		t.Fatalf("cube row: %v %v", ok, err)
	}
	rooms, err := r.st.SyncRooms(t.Context(), row.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"POST", "/api/v1/apartments"}, {"PUT", "/api/v1/apartments/casa/rooms/" + rooms[0].UUID}} {
		body := ""
		if c[0] == "POST" {
			body = `{"key": "casa"}`
		}
		if code, out := do(t, r.ts, c[0], c[1], body); code/100 != 2 {
			t.Fatalf("%s %s: %d %v", c[0], c[1], code, out)
		}
	}
}

func apartmentMismatch(t *testing.T, r *rig) *zoneMismatch {
	t.Helper()
	var d apartmentDetail
	if code := getJSON(t, r.ts, "", "/api/v1/apartments/casa", &d); code != 200 {
		t.Fatalf("casa: %d", code)
	}
	return d.TimeZoneMismatch
}

// The rules of a Cube wrong in summer only show in the Cube's view, its
// list and the apartment, with the two hours they differ; POST sends the
// zone's rules, without a time, and the read-back takes both warnings away.
func TestCubeTimeZoneCorrected(t *testing.T) {
	t.Parallel()
	r, _ := startClockCube(t, zoneAt)
	zoneApartment(t, r)
	hour0 := zoneCEST
	hour0.Hour = 0
	setFakeRules(t, r, zoneCET, hour0)

	from := time.Date(2027, 3, 27, 23, 0, 0, 0, time.UTC)
	until := from.Add(2 * time.Hour)
	m := clockView(t, r).TimeZoneMismatch
	if m == nil || m.TimeZone != "Europe/Zurich" || !m.From.Equal(from) || m.FromLocal != "2027-03-28T00:00" ||
		m.Until == nil || !m.Until.Equal(until) || m.AheadS != 3600 || !m.Correctable {
		t.Fatalf("the Cube's mismatch %+v", m)
	}
	var list []cubeView
	if getJSON(t, r.ts, "", "/api/v1/cubes", &list); len(list) != 1 || list[0].TimeZoneMismatch == nil || list[0].Config == nil {
		t.Fatalf("the list %+v", list)
	}
	a := apartmentMismatch(t, r)
	if a == nil || a.Cube != "KEQ0000100" || a.Rules != "CET/CEST" || !a.From.Equal(from) || a.FromLocal != "2027-03-28T00:00" ||
		a.Until == nil || !a.Until.Equal(until) || a.AheadS != 3600 {
		t.Fatalf("the apartment's mismatch %+v", a)
	}

	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	checks := clockChecks(r)
	want, err := cube.CmdSetTimeZone(zoneCET, zoneCEST)
	if err != nil {
		t.Fatal(err)
	}
	code, out := do(t, r.ts, "POST", zoneURL, "")
	if code != http.StatusOK || out["accepted"] != true || out["line"] != want.String() || out["time_zone"] != "Europe/Zurich" ||
		out["shift_s"] != float64(0) || out["budget"] == nil || out["tz_summer"].(map[string]any)["hour"] != float64(2) ||
		out["tz_winter"].(map[string]any)["name"] != "CET" {
		t.Fatalf("answer %d %v", code, out)
	}
	if got := cubewatch.Strings(received.Since(sent, cubewatch.Except('l', 'q'))); !slices.Equal(got, []string{want.String()}) {
		t.Fatalf("sent %v", got)
	}
	// no time in the line: the rules alone
	raw, err := base64.StdEncoding.DecodeString(want.Data)
	if err != nil || len(raw) != 24 || strings.Contains(want.Data, ",") {
		t.Fatalf("the line %q carries more than the rules", want.Data)
	}
	waitClockChecks(t, r, checks+1) // the read-back
	testkit.Eventually(t, "the warnings gone", func() bool {
		return clockView(t, r).TimeZoneMismatch == nil && apartmentMismatch(t, r) == nil
	})
	rows := auditRows(t, r.ts, "", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "cube.time_zone" {
		t.Fatalf("audit %+v", rows)
	}
	// the rules before and after in the log's change line
	var text string
	testkit.Eventually(t, "the change line", func() bool {
		_, text = callAPI(t, r.ts, "GET", "/api/v1/log?level=debug&kind=change&limit=5", "", "")
		return strings.Contains(text, "cube.time_zone")
	})
	if !strings.Contains(text, "CET/CEST, summer time from the last Sunday of March 00:00 to the last Sunday of October 03:00") ||
		!strings.Contains(text, "CET/CEST, summer time from the last Sunday of March 02:00 to the last Sunday of October 03:00") {
		t.Errorf("the change line %s", text)
	}
}

// A Cube of another country's rules is an hour off all year, and moves by
// that hour now.
func TestCubeTimeZoneShifts(t *testing.T) {
	t.Parallel()
	r, _ := startClockCube(t, zoneAt)
	m := clockView(t, r).TimeZoneMismatch
	// an hour behind until the zone's summer begins, an hour before GMT's
	// does: two hours then, another difference
	if m == nil || !m.From.Equal(zoneAt) || m.Until == nil || !m.Until.Equal(time.Date(2027, 3, 28, 1, 0, 0, 0, time.UTC)) || m.AheadS != -3600 {
		t.Fatalf("mismatch %+v", m)
	}
	code, out := do(t, r.ts, "POST", zoneURL, "")
	if code != http.StatusOK || out["accepted"] != true || out["shift_s"] != float64(3600) {
		t.Fatalf("answer %d %v", code, out)
	}
}

// A zone that names no place gives no warning and no rules; one a Cube's
// rules cannot hold warns, not correctable, and is refused; a role without
// cubes and a user limited to apartments are refused.
func TestCubeTimeZoneRefused(t *testing.T) {
	t.Parallel()
	r, _ := startClockCube(t, zoneAt)
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	for _, c := range []struct {
		zone, code string
		warns      bool
	}{{"UTC", "cube_zone_not_named", false}, {"+01:00", "cube_zone_not_named", false}, {"America/New_York", "cube_zone_unfit", true}} {
		if err := r.st.SetSetting(t.Context(), store.TimeZoneKey, c.zone); err != nil {
			t.Fatal(err)
		}
		m := clockView(t, r).TimeZoneMismatch
		if (m != nil) != c.warns || m != nil && m.Correctable {
			t.Errorf("%s: mismatch %+v", c.zone, m)
		}
		code, text := callAPI(t, r.ts, "POST", zoneURL, "", "")
		if code != http.StatusConflict || !strings.Contains(text, `"`+c.code+`"`) || !strings.Contains(text, c.zone) {
			t.Errorf("%s: %d %s", c.zone, code, text)
		}
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Errorf("sent %v", cubewatch.Strings(got))
	}
}

func TestCubeTimeZoneNeedsCubes(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	st := v.st
	if _, err := st.AddRole(t.Context(), store.Role{Key: "zonekeeper", Capabilities: []string{"read", "restart", "repair"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRole(t.Context(), store.Role{Key: "zoneadmin", Capabilities: []string{"read", "cubes"}}, 0); err != nil {
		t.Fatal(err)
	}
	keeper, admin := userToken(t, st, "zk", "zonekeeper"), userToken(t, st, "za", "zoneadmin")
	guest, limited := v.guest(t, "lim", "zoneadmin", 0)
	v.stayNow(t, st.Now(), "casa", guest.Name)
	received := cubewatch.Lines(v.fc)
	sent := received.Mark()
	for name, token := range map[string]string{"keeper": keeper, "limited": limited} {
		if code, text := callAPI(t, v.ts, "POST", zoneURL, token, ""); code != http.StatusForbidden && code != http.StatusNotFound {
			t.Errorf("%s: %d %s", name, code, text)
		}
	}
	if got := received.Since(sent, cubewatch.Except('l', 'q')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
	if code, text := callAPI(t, v.ts, "POST", zoneURL, admin, ""); code != http.StatusOK {
		t.Fatalf("admin by an API key: %d %s", code, text)
	}
	if got := received.Since(sent, cubewatch.Except('l', 'q')); len(got) != 1 || got[0].Type != 'v' {
		t.Fatalf("admin: sent %v", cubewatch.Strings(got))
	}
}

// At a duty cycle of 95 % the v: waits as a radiogram does; a request that
// ends takes it with it, and nothing is sent when the hold ends.
func TestCubeTimeZoneHeldAndGivenUp(t *testing.T) {
	t.Parallel()
	r, clock := startClockCube(t, zoneAt,
		withFake(fakeDuty(0x5f)),
		editOptions(func(o *Options) { o.Queue.DutyWait = time.Millisecond }))
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	release := r.holdQueue()
	ctx, cancel := context.WithCancel(t.Context())
	// Built by hand, not through testkit.TryRequest: the test cancels the request while the queue holds its command
	req, err := http.NewRequestWithContext(ctx, "POST", r.ts.URL+zoneURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if resp, err := r.ts.Client().Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	r.queueHeld()
	cancel()
	<-done
	clock.Add(2 * time.Minute)
	release()
	// a later radio command goes, the v: before it does not
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	for _, m := range received.Since(sent, cubewatch.Except('l')) {
		if m.Type == 'v' {
			t.Fatalf("the v: went after its request ended: %s", m)
		}
	}
}

// fakeDuty sets the fake's duty cycle before it starts.
func fakeDuty(pct int) func(*fakecube.Server) {
	return func(fc *fakecube.Server) { fc.Duty = pct }
}

// "Set the clocks" after the rules were corrected, before the read-back,
// sends the Cube the corrected rules, not the greeting's; after a greeting,
// the greeting's again. No clock is checked, so nothing reads back.
func TestCubeClockAfterTimeZoneKeepsTheRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	received := cubewatch.Lines(r.fc)
	clockRules := func() string {
		t.Helper()
		sent := received.Mark()
		if code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", ""); code != http.StatusOK || out["accepted"] != true {
			t.Fatalf("clock: %d %v", code, out)
		}
		got := received.Since(sent, cubewatch.Except('l', 'q'))
		if len(got) != 1 {
			t.Fatalf("clock: sent %v", cubewatch.Strings(got))
		}
		rules, _, _ := strings.Cut(got[0].Data, ",")
		return rules
	}
	rulesOf := func(winter, summer cube.TimeZoneRule) string {
		t.Helper()
		line, err := cube.CmdSetTimeZone(winter, summer)
		if err != nil {
			t.Fatal(err)
		}
		return line.Data
	}
	if code, out := do(t, r.ts, "POST", zoneURL, ""); code != http.StatusOK || out["accepted"] != true {
		t.Fatalf("time zone: %d %v", code, out)
	}
	if got, want := clockRules(), rulesOf(zoneCET, zoneCEST); got != want {
		t.Fatalf("the clock's rules %q, want the corrected %q", got, want)
	}
	// the Cube has not shown them yet
	if v := clockView(t, r); v.TimeZoneMismatch == nil || v.Config.Winter.Name != "GMT" {
		t.Errorf("the view before the read-back: %+v %+v", v.TimeZoneMismatch, v.Config)
	}
	// another app's rules, then a new greeting
	other := zoneCEST
	other.Hour = 0
	line, err := cube.CmdSetTimeZone(zoneCET, other)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []engine.Command{{Key: "test_rules", Lines: []cube.Message{line}}, {Key: "refresh", Reconnect: true}} {
		if res := r.rt.queue.Enqueue(c).Wait(context.Background()); res.Err != nil {
			t.Fatal(res.Err)
		}
	}
	testkit.Eventually(t, "the greeting's rules", func() bool {
		z, ok := cubeZone(r.rt.client.Snapshot())
		return ok && z.Summer == other
	})
	if got, want := clockRules(), rulesOf(zoneCET, other); got != want {
		t.Fatalf("the clock's rules %q, want the greeting's %q", got, want)
	}
}

// A Cube with the original software's rules for the server's zone has no
// warning, nor one with the local clock's hours, in the Cube's view and the
// apartment; a summer rule at hour 0 warns.
func TestCubeTimeZoneAgrees(t *testing.T) {
	t.Parallel()
	rules := func(winter, summer string, offset int32, w, s uint8) (cube.TimeZoneRule, cube.TimeZoneRule) {
		return cube.TimeZoneRule{Name: winter, Month: 10, Hour: w, OffsetSeconds: offset},
			cube.TimeZoneRule{Name: summer, Month: 3, Hour: s, OffsetSeconds: offset + 3600}
	}
	r, _ := startClockCube(t, zoneAt)
	zoneApartment(t, r)
	for _, c := range []struct {
		zone           string
		winter, summer string
		offset         int32
		wHour, sHour   uint8
		warns          bool
	}{
		{"Europe/London", "GMT", "BST", 0, 3, 2, false},
		{"Europe/London", "GMT", "BST", 0, 2, 1, false},
		{"Europe/London", "GMT", "BST", 0, 3, 0, true},
		{"Europe/Helsinki", "EET", "EEST", 7200, 3, 2, false},
		{"Europe/Helsinki", "EET", "EEST", 7200, 4, 3, false},
		{"Europe/Helsinki", "EET", "EEST", 7200, 3, 0, true},
		{"Europe/Zurich", "CET", "CEST", 3600, 3, 2, false},
		{"Europe/Zurich", "CET", "CEST", 3600, 3, 0, true},
	} {
		if err := r.st.SetSetting(t.Context(), store.TimeZoneKey, c.zone); err != nil {
			t.Fatal(err)
		}
		winter, summer := rules(c.winter, c.summer, c.offset, c.wHour, c.sHour)
		setFakeRules(t, r, winter, summer)
		testkit.Eventually(t, "the greeting's rules kept", func() bool {
			z, found, _ := r.st.CubeZoneRules(t.Context(), "KEQ0000100")
			return found && z.Summer == summer && z.Winter == winter
		})
		got, apartment := clockView(t, r).TimeZoneMismatch != nil, apartmentMismatch(t, r) != nil
		if got != c.warns || apartment != c.warns {
			t.Errorf("%s, hours %d and %d: the Cube %v, the apartment %v, want %v", c.zone, c.wHour, c.sHour, got, apartment, c.warns)
		}
	}
}

// A request that ends while the v: is on the wire: the Cube's answer still
// counts, for the rules kept, the log's change line and the read-back.
func TestCubeTimeZoneRequestGoneOnTheWire(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	left := make(chan struct{})
	var armed atomic.Bool
	r, _ := startClockCube(t, zoneAt, withFake(func(fc *fakecube.Server) {
		fc.OnReceive(func(m cube.Message) {
			if m.Type == 'v' && armed.CompareAndSwap(true, false) {
				cancel()
				<-left
				// the server's notice of the client's leaving, which
				// nothing tells the test of
				time.Sleep(testkit.Scale(200 * time.Millisecond))
			}
		})
	}))
	armed.Store(true)
	checks := clockChecks(r)
	// Built by hand, not through testkit.TryRequest: the test cancels the request while the Cube holds its answer
	req, err := http.NewRequestWithContext(ctx, "POST", r.ts.URL+zoneURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := r.ts.Client().Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("answered %d before the request ended", resp.StatusCode)
	}
	close(left)
	waitClockChecks(t, r, checks+1) // the read-back
	testkit.Eventually(t, "the change line", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?level=debug&kind=change&limit=5", "", "")
		return strings.Contains(text, "cube.time_zone") && strings.Contains(text, "CET/CEST, summer time from")
	})
	if v := clockView(t, r); v.TimeZoneMismatch != nil {
		t.Errorf("mismatch after the read-back %+v", v.TimeZoneMismatch)
	}
}

// A line held by the duty cycle is built as it is sent: the zone set during
// the hold, which the answer names.
func TestCubeTimeZoneOfTheZoneWhenSent(t *testing.T) {
	t.Parallel()
	r, clock := startClockCube(t, zoneAt,
		withFake(fakeDuty(0x5f)),
		editOptions(func(o *Options) { o.Queue.DutyWait = time.Millisecond }))
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	release := r.holdQueue()
	answered := make(chan reply, 1)
	go func() { answered <- tryDo(r.ts, "POST", zoneURL, "") }()
	r.queueHeld()
	if err := r.st.SetSetting(t.Context(), store.TimeZoneKey, "Europe/Helsinki"); err != nil {
		t.Fatal(err)
	}
	clock.Add(2 * time.Minute)
	release()
	testkit.Eventually(t, "the answer", func() bool { return len(answered) == 1 })
	a := <-answered
	if a.err != nil || a.code != http.StatusOK || a.out["time_zone"] != "Europe/Helsinki" || a.out["tz_summer"].(map[string]any)["name"] != "EEST" {
		t.Fatalf("answer %+v", a)
	}
	got := received.Since(sent, cubewatch.Except('l', 'q'))
	if len(got) != 1 || got[0].String() != a.out["line"] {
		t.Fatalf("sent %v, answered %v", cubewatch.Strings(got), a.out["line"])
	}
}

// A second request replaces one still waiting, which answers 409.
func TestCubeTimeZoneSuperseded(t *testing.T) {
	t.Parallel()
	r, clock := startClockCube(t, zoneAt,
		withFake(fakeDuty(0x5f)),
		editOptions(func(o *Options) { o.Queue.DutyWait = time.Millisecond }))
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	release := r.holdQueue()
	answered := make(chan reply, 2)
	post := func() { answered <- tryDo(r.ts, "POST", zoneURL, "") }
	go post()
	r.queueHeld()
	// behind the held command, another of the key, which the next replaces
	go post()
	testkit.Eventually(t, "the second waiting", func() bool { return r.rt.queue.Len() >= 1 })
	go post()
	testkit.Eventually(t, "one refused", func() bool { return len(answered) >= 1 })
	if a := <-answered; a.code != http.StatusConflict {
		t.Fatalf("the replaced one: %+v", a)
	}
	clock.Add(2 * time.Minute)
	release()
	testkit.Eventually(t, "the others", func() bool { return len(answered) == 2 })
}

// 503 before the greeting brought the Cube's rules; a server with no store,
// or no setting, holds the rules against the system's zone.
func TestCubeTimeZoneWithoutGreetingOrSetting(t *testing.T) {
	t.Parallel()
	noRules := startServer(t, withFake(func(fc *fakecube.Server) {
		fc.Greeting = slices.DeleteFunc(slices.Clone(fc.Greeting), func(m cube.Message) bool {
			c, err := cube.ParseConfig(m.Data)
			return m.Type == 'C' && err == nil && c.Cube != nil
		})
	}))
	if code, text := callAPI(t, noRules.ts, "POST", zoneURL, "", ""); code != http.StatusServiceUnavailable || !strings.Contains(text, "cube_not_connected_yet") {
		t.Errorf("no rules yet: %d %s", code, text)
	}

	bare := startServer(t)
	if m := clockView(t, bare).TimeZoneMismatch; m == nil || m.TimeZone != "Europe/Zurich" {
		t.Errorf("without a store: %+v", m)
	}

	unset := startServer(t, stored(), editOptions(func(o *Options) { o.systemZone = func() string { return "Asia/Tokyo" } }))
	if err := unset.st.DeleteSetting(t.Context(), store.TimeZoneKey); err != nil {
		t.Fatal(err)
	}
	if m := clockView(t, unset).TimeZoneMismatch; m == nil || m.TimeZone != "Asia/Tokyo" {
		t.Errorf("without the setting: %+v", m)
	}
}

// The rules in the change line's words.
func TestRulesText(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		rules cube.CubeConfig
		want  string
	}{
		{cube.CubeConfig{Winter: zoneCET, Summer: zoneCEST}, "CET/CEST, summer time from the last Sunday of March 02:00 to the last Sunday of October 03:00"},
		{cube.CubeConfig{Winter: zoneCET, Summer: zoneCET}, "CET, no summer time"},
		{cube.CubeConfig{Winter: zoneCET}, "CET, no summer time"},
		{cube.CubeConfig{Winter: zoneCET, Summer: cube.TimeZoneRule{Name: "X", Month: 13, Weekday: 9, Hour: 1, OffsetSeconds: 7200}},
			"CET/X, summer time from the last 9 of 13 01:00 to the last Sunday of October 03:00"},
	} {
		if got := rulesText(c.rules); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
