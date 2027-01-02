// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// scopedAlertRig is scopedStreamRig with warnings of the guest's room, the
// first Cube's room 1, and, newer than them, errors that are not hers: of
// another apartment's room 2 and of the server.
func scopedAlertRig(t *testing.T) (v viewRig, clock *testkit.Clock, key string, mine []int64, foreign []int64) {
	t.Helper()
	v, clock, _, key = scopedStreamRig(t)
	warn := func(d time.Duration, room uint8, level string) int64 {
		return v.roomLine(t, "KEQ0000100", clock.Now().Add(d), v.roomRowID(t, "KEQ0000100", room), 0,
			event{Kind: "unconfirmed", Source: "queue", Level: level, Summary: map[string]any{"write": writeSetpoint, "target": "room:1"}})
	}
	for i := range 3 {
		mine = append(mine, warn(time.Duration(i-30)*time.Minute, 1, "warn"))
	}
	slices.Reverse(mine) // newest first
	foreign = []int64{warn(-10*time.Minute, 2, "error")}
	insertLine(t, v.st, 0, event{Kind: "restart", Source: "system", Level: "error"})
	foreign = append(foreign, newestID(t, v.st))
	return v, clock, key, mine, foreign
}

func newestID(t *testing.T, st *store.Store) int64 {
	t.Helper()
	id, err := st.NewestEventID(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func idsOf(alerts []logAlert) []int64 {
	var out []int64
	for _, a := range alerts {
		out = append(out, a.ID)
	}
	return out
}

// Every part of a scoped reader's alerts is of its own alone: the list, the
// pages and their cursor, the marks, the level, and the settle route, which
// answers another's alert as an id that no alert has.
func TestScopedAlertPages(t *testing.T) {
	t.Parallel()
	v, _, key, mine, foreign := scopedAlertRig(t)
	page := func(q string) logAlertsView { return alertPageOf(t, v.ts, key, q) }
	if got := page(""); !slices.Equal(idsOf(got.Alerts), mine) || got.Level != "warn" || got.More || got.NextBefore != 0 {
		t.Fatalf("the list: %v level %q more %v next %d, want %v, warn", idsOf(got.Alerts), got.Level, got.More, got.NextBefore, mine)
	}
	first := page("?limit=2")
	if !slices.Equal(idsOf(first.Alerts), mine[:2]) || !first.More || first.NextBefore != mine[1] || first.Level != "warn" {
		t.Errorf("the first page: %+v", first)
	}
	rest := page("?limit=2&before=" + strconv.FormatInt(first.NextBefore, 10))
	if !slices.Equal(idsOf(rest.Alerts), mine[2:]) || rest.More || rest.NextBefore != 0 || rest.Level != "warn" {
		t.Errorf("the second page: %+v", rest)
	}
	if got := page("?after=" + strconv.FormatInt(mine[1], 10)); !slices.Equal(idsOf(got.Alerts), mine[:1]) {
		t.Errorf("after: %v", idsOf(got.Alerts))
	}
	marks := `{"all": 0, "lines": [` + strconv.FormatInt(mine[1], 10) + `]}`
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/me/preferences/log.seen", key, marks); code != 200 {
		t.Fatalf("the marks: %d %s", code, text)
	}
	if got := page("?limit=2"); !slices.Equal(idsOf(got.Alerts), []int64{mine[0], mine[2]}) || got.More {
		t.Errorf("with one marked seen: %v more %v", idsOf(got.Alerts), got.More)
	}
	if got := page("?seen=true"); !slices.Equal(idsOf(got.Alerts), mine) || got.Alerts[1].Seen == nil || !*got.Alerts[1].Seen {
		t.Errorf("seen=true: %+v", got.Alerts)
	}
	unknown, _ := settleAlertBody(t, v.ts, key, 999999999)
	for _, id := range foreign {
		body, status := settleAlertBody(t, v.ts, key, id)
		if status != 404 || body != strings.ReplaceAll(unknown, "999999999", strconv.FormatInt(id, 10)) {
			t.Errorf("settle of another's alert %d: %d %s", id, status, body)
		}
	}
	if status, code := settleAlert(t, v.ts, key, mine[0]); status != 403 || code != "alert_settle_forbidden" {
		t.Errorf("settle of the room's alert: %d %s", status, code)
	}
}

// Failed sign-ins of all names are one heap to the store: a flood of
// others' after the guest's own leaves the guest's out of the newest page,
// without a word that there are more, in the list, the level and GET
// /api/v1/me; one of the guest's newer than the flood is there, and settled.
// A reader whose stay was over before any of the rows reads nothing.
func TestScopedAlertsSayNothingOfOthers(t *testing.T) {
	t.Parallel()
	v, clock, key, mine, _ := scopedAlertRig(t)
	_, hans := v.guest(t, "hans", lodgerN, 0)
	v.stayBetween(t, clock, "casa", "hans", -10, -5) // over before any of the rows
	old := addFailedSignIn(t, v.st, "gina", clock.Now())
	flood(t, v.st, maxAlertPage, event{Kind: "login_failed", Source: "server", Level: "warn", Summary: map[string]any{"user": "nobody"}, audit: true})
	me := func() (got struct {
		FailedSignIns []failedSignIn `json:"failed_sign_ins"`
		More          bool           `json:"failed_sign_ins_more"`
	}) {
		t.Helper()
		if code := getJSON(t, v.ts, key, "/api/v1/me", &got); code != 200 {
			t.Fatalf("GET /api/v1/me: %d", code)
		}
		return got
	}
	if got := me(); len(got.FailedSignIns) != 0 || got.More {
		t.Errorf("me past the flood: %+v", got)
	}
	if got := alertPageOf(t, v.ts, key, ""); !slices.Equal(idsOf(got.Alerts), mine) || got.More || got.Level != "warn" {
		t.Errorf("the list past the flood: %v more %v", idsOf(got.Alerts), got.More)
	}
	if got := alertPageOf(t, v.ts, hans, "?seen=true"); len(got.Alerts) != 0 || got.Level != "" || got.More || got.NextBefore != 0 {
		t.Errorf("a reader of an old stay: %+v", got)
	}
	// its own by id, on whatever page it would be
	if status, code := settleAlert(t, v.ts, key, old); status != 200 {
		t.Errorf("settle of the own, older one: %d %s", status, code)
	}
	own := addFailedSignIn(t, v.st, "gina", clock.Now())
	if got := me(); len(got.FailedSignIns) != 1 || got.FailedSignIns[0].ID != own || got.More {
		t.Errorf("me: %+v", got)
	}
	got := alertPageOf(t, v.ts, key, "?limit=2")
	if !slices.Equal(idsOf(got.Alerts), []int64{own, mine[0]}) || !got.More || got.NextBefore != mine[0] || !got.Alerts[0].Settle || got.Alerts[1].Settle {
		t.Errorf("with the own sign-in: %v %+v", idsOf(got.Alerts), got)
	}
	if got := alertPageOf(t, v.ts, key, "?before="+strconv.FormatInt(mine[0], 10)); !slices.Equal(idsOf(got.Alerts), mine[1:]) || got.More {
		t.Errorf("the next page: %v", idsOf(got.Alerts))
	}
	// marked seen, or before after, it is left out as any other
	if got := alertPageOf(t, v.ts, key, "?after="+strconv.FormatInt(own, 10)); len(got.Alerts) != 0 {
		t.Errorf("after the own sign-in: %v", idsOf(got.Alerts))
	}
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/me/preferences/log.seen", key, `{"all": 0, "lines": [`+strconv.FormatInt(own, 10)+`]}`); code != 200 {
		t.Fatalf("the marks: %d %s", code, text)
	}
	if got := alertPageOf(t, v.ts, key, ""); !slices.Equal(idsOf(got.Alerts), mine) {
		t.Errorf("with the own sign-in marked seen: %v", idsOf(got.Alerts))
	}
	if status, code := settleAlert(t, v.ts, key, own); status != 200 {
		t.Fatalf("settle: %d %s", status, code)
	}
	if got := me(); len(got.FailedSignIns) != 0 {
		t.Errorf("me after the settle: %+v", got)
	}
}

// An error of the guest's own room raises the level, one behind the page
// and marked seen too; settled by the house, it is gone.
func TestScopedAlertLevel(t *testing.T) {
	t.Parallel()
	v, clock, key, mine, _ := scopedAlertRig(t)
	room := v.roomRowID(t, "KEQ0000100", 1)
	bad := v.roomLine(t, "KEQ0000100", clock.Now().Add(-40*time.Minute), room, 0, event{Kind: "unconfirmed", Source: "queue", Level: "error"})
	if got := alertPageOf(t, v.ts, key, "?limit=1&after="+strconv.FormatInt(bad, 10)); got.Level != "error" || len(got.Alerts) != 0 {
		t.Errorf("an error left out of the page: %+v", got)
	}
	if status, code := settleAlert(t, v.ts, "secret", bad); status != 200 {
		t.Fatalf("the house settles it: %d %s", status, code)
	}
	if got := alertPageOf(t, v.ts, key, ""); got.Level != "warn" || !slices.Equal(idsOf(got.Alerts), mine) {
		t.Errorf("after the house's settle: %q %v", got.Level, idsOf(got.Alerts))
	}
}

// While the alerts are pending a scoped reader is told that and nothing
// else.
func TestScopedAlertsPending(t *testing.T) {
	t.Parallel()
	var gate testkit.Gate
	release := gate.Hold()
	// a row from before, without which there is nothing to bring to its state
	v := startViewRigWith(t, nil, func(o *Options) {
		seedEvent(t, o.Store, 0, event{Kind: "restart", Source: "system", Level: "warn", Time: time.Now()})
	}, beforeRun(func(s *Server) { s.beforeBackfill = gate.Pass }))
	t.Cleanup(release)
	guest, key := v.guest(t, "gina", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	own := addFailedSignIn(t, v.st, "gina", time.Now())
	if got := alertPageOf(t, v.ts, key, "?seen=true"); !got.Pending || len(got.Alerts) != 0 || got.Level != "" || got.More {
		t.Errorf("pending: %+v", got)
	}
	if status, code := settleAlert(t, v.ts, key, own); status != 503 || code != "alerts_pending" {
		t.Errorf("a settle while pending: %d %s", status, code)
	}
}

// device_returned is settled by the list's line, which names its devices in
// list_changes and none of its own, where the device goes into another room
// or leaves; a change within its room or of another device leaves it, and
// by a forget. The settled line of the server's and of a person settles
// proxy_apartments. From a store before the rules, the backfill does the
// same.
func TestApartmentAlertsSettleRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	cube := r.rt.storeID.Load()
	open := func() []int64 {
		t.Helper()
		alerts, _ := alertsOf(t, r.ts, anna, "")
		var out []int64
		for _, a := range alerts {
			if a.Kind == "device_returned" || a.Kind == kindProxyApartments {
				out = append(out, a.ID)
			}
		}
		return out
	}
	write := func(id int64, ev event) int64 {
		t.Helper()
		insertLine(t, r.st, id, ev)
		return newestID(t, r.st)
	}
	returned := func() int64 {
		return write(cube, event{Kind: "device_returned", Source: "device", Level: "warn", Device: "0a0201", Summary: map[string]any{"room": 2}})
	}
	change := func(c ...listChange) {
		write(cube, event{Kind: "metadata", Source: "cube", Level: "info", ListChanges: c})
	}
	a := returned()
	change(listChange{What: "device_moved", Device: "0a0201", Room: 2}, listChange{What: "device_left", Device: "0a0202"})
	change(listChange{What: "room_deleted", Room: 3})
	if got := open(); !slices.Equal(got, []int64{a}) {
		t.Fatalf("after changes that leave it: %v, want %d", got, a)
	}
	change(listChange{What: "device_left", Device: "0a0202"}, listChange{What: "device_moved", Device: "0a0201", Room: 1})
	if got := open(); len(got) != 0 {
		t.Errorf("after its move: %v", got)
	}
	returned()
	change(listChange{What: "device_left", Device: "0a0201"})
	returned()
	write(cube, event{Kind: "device_forgotten", Source: "user", Level: "info", Device: "0a0201"})
	if got := open(); len(got) != 0 {
		t.Errorf("after it left and was forgotten: %v", got)
	}
	for range 2 {
		p := write(0, event{Kind: kindProxyApartments, Source: "system", Level: "warn"})
		write(0, event{Kind: "settled", Source: "system", Level: "info", Summary: map[string]any{"line": p, "kind": kindProxyApartments}})
	}
	if got := open(); len(got) != 0 {
		t.Errorf("after the settled lines: %v", got)
	}
}

// The server's own reads of what it told wait for the backfill: while the
// alerts are pending no line says whether it is settled, so that nothing
// counts as open or as lost. Through the backfill, a shared-LAN line that a
// settled line of before the rules names is settled, and one that none
// names is open.
func TestToldAlertsThroughTheBackfill(t *testing.T) {
	t.Parallel()
	var gate testkit.Gate
	release := gate.Hold()
	var settled, open int64
	line := func(t *testing.T, st *store.Store, ev event) int64 {
		seedEvent(t, st, 0, ev)
		return newestID(t, st)
	}
	r := startServer(t, stored(), beforeRun(func(s *Server) { s.beforeBackfill = gate.Pass }), seedStore(func(st *store.Store, _ int64) {
		raised := event{Kind: kindProxyApartments, Source: "system", Level: "warn", Time: time.Now()}
		settled = line(t, st, raised)
		line(t, st, event{Kind: "settled", Source: "system", Level: "info", Time: time.Now(), Summary: map[string]any{"line": settled, "kind": kindProxyApartments}})
		open = line(t, st, raised)
	}))
	t.Cleanup(release)
	if _, err := r.s.openAlertLines(t.Context(), kindProxyApartments); !errors.Is(err, errAlertsPending) {
		t.Errorf("open lines while pending: %v", err)
	}
	if lost, err := r.s.alertLost(t.Context(), kindProxyApartments, toldOpen); lost || err != nil {
		t.Errorf("lost while pending: %v %v", lost, err)
	}
	release()
	testkit.Eventually(t, "the backfill through", r.st.AlertsSettled)
	got, err := r.s.openAlertLines(t.Context(), kindProxyApartments)
	if err != nil || !slices.Equal(idsOf(got), []int64{open}) {
		t.Errorf("open lines after the backfill: %v %v, want %d alone", idsOf(got), err, open)
	}
}

// An open line of the server's own conditions that no record speaks of, as
// a restore brings one back or a crash leaves it, is settled by the next
// check where the condition does not hold; a check after that writes no
// line and no record.
func TestConditionAlertsWithoutARecordAreSettled(t *testing.T) {
	t.Parallel()
	o := zoneOptions(t, t.TempDir(), "Europe/Zurich")
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	for _, c := range []struct {
		kind, key string
		check     func()
	}{
		{kindProxyApartments, store.ProxyApartmentsToldKey, func() { r.s.proxyAlert(t.Context(), proxyAlertClock) }},
		{kindTimeZone, store.TimeZoneToldKey, func() { r.s.zoneAlert(t.Context()) }},
	} {
		record := func() string {
			raw, _, err := r.st.Setting(t.Context(), c.key)
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
		open := func() []int64 {
			got, err := r.s.openAlertLines(t.Context(), c.kind)
			if err != nil {
				t.Fatal(err)
			}
			return idsOf(got)
		}
		before := record()
		insertLine(t, r.st, 0, event{Kind: c.kind, Source: "system", Level: "warn"})
		if len(open()) != 1 {
			t.Fatalf("%s: the line is not open", c.kind)
		}
		c.check()
		if got := open(); len(got) != 0 {
			t.Errorf("%s: still open after the check: %v", c.kind, got)
		}
		newest := newestID(t, r.st)
		c.check()
		if err := r.st.FlushEvents(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got := newestID(t, r.st); got != newest || record() != before {
			t.Errorf("%s: a second check wrote: newest %d, was %d; record %q, was %q", c.kind, got, newest, record(), before)
		}
	}
}

// A device's flag set in the guest's room goes with the device where it
// moves to another apartment's room: the guest lists nothing, its level is
// none and the id is as unknown; the owner lists it still.
func TestScopedFlagLeavesWithItsDevice(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRigWith(t, func(o *Options) { o.PollInterval = 50 * time.Millisecond })
	rf := v.roomDevice(t, v.rt, 1).RFAddress
	a, err := cube.ParseRFAddress(rf)
	if err != nil {
		t.Fatal(err)
	}
	on := true
	if err := v.fc.SetState(a, fakecube.State{Reported: &on, LinkError: &on}); err != nil {
		t.Fatal(err)
	}
	flags := func(token string) (ids []int64, level string) {
		t.Helper()
		out := alertPageOf(t, v.ts, token, "")
		for _, al := range out.Alerts {
			if al.Device == rf && al.Flag == "link_error" {
				ids = append(ids, al.ID)
			}
		}
		return ids, out.Level
	}
	testkit.Eventually(t, "the flag among the owner's alerts", func() bool {
		ids, _ := flags("secret")
		if len(ids) == 0 {
			clock.Add(10 * time.Second) // the Cube is read by the clock
		}
		return len(ids) == 1
	})
	testkit.Eventually(t, "the flag among the guest's alerts", func() bool { ids, _ := flags(key); return len(ids) == 1 })
	ids, level := flags(key)
	if level != "warn" {
		t.Errorf("the guest's level with the flag: %q", level)
	}
	if status, code := settleAlert(t, v.ts, key, ids[0]); status != 409 {
		t.Errorf("by id, in the room: %d %s, want 409", status, code)
	}
	if code, text := callAPI(t, v.ts, "PUT", confirmBase+"/devices/"+rf, "secret", `{"room_id":2}`); code != 200 {
		t.Fatalf("the move: %d %s", code, text)
	}
	testkit.Eventually(t, "the move in the store", func() bool {
		d, ok := v.rt.deviceOf(rf)
		return ok && d.RoomID == v.rt.roomRow(2)
	})
	if got := alertPageOf(t, v.ts, key, "?seen=true"); len(got.Alerts) != 0 || got.Level != "" {
		t.Errorf("after the move the guest has %v, level %q", idsOf(got.Alerts), got.Level)
	}
	if status, code := settleAlert(t, v.ts, key, ids[0]); status != 404 || code != "alert_unknown" {
		t.Errorf("by id, after the move: %d %s, want 404", status, code)
	}
	if got, _ := flags("secret"); !slices.Equal(got, ids) {
		t.Errorf("the owner's after the move: %v, want %v", got, ids)
	}
}
