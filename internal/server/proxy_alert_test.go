// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The shared-LAN alert (proxy_alert.go, AP Apartments v1.4, Block 8, part
// 8b): the log's proxy_apartments line at warn while a proxy listens and an
// apartment has a user; the server settles it once either ends, a holder of
// settings may settle it, and it then stays quiet until the condition ends
// and forms again. Memberships are made in the store (st.AddStay), since the
// stay routes answer 501 until Block 12; one test goes through the routes
// with stayGuardOff.

// alertRig is a server with a proxy listener, a store whose clock the test
// moves, an apartment casa and the guests bob and carol; stays are made by
// the test.
type alertRig struct {
	switchRig
	clock *testkit.Clock
}

// alertOptions are the options of a server on a store of dir, whose clock
// is clock's.
func alertOptions(t *testing.T, dir string, clock *testkit.Clock, edit func(*Options)) Options {
	t.Helper()
	o := storeOptionsAt(t, dir, "secret", clock.Now)
	o.stayGuardOff = true
	if edit != nil {
		edit(&o)
	}
	return o
}

// newAlertClock is a summer day with no change of the clocks within days
// of it, in Europe/Zurich, the zone every rig starts from (TestMain).
func newAlertClock() *testkit.Clock {
	return testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
}

// startAlert starts a server on o, whose store gets the apartment casa and
// the users bob and carol where it has none.
func startAlert(t *testing.T, clock *testkit.Clock, o Options) alertRig {
	t.Helper()
	o, ports, addr, disc := switchedOptions(t, o)
	sw := switchRig{rig: startServer(t, withOptions(o), listenOn(ports)), ports: ports, addr: addr, disc: disc}
	// the users after the start: a server that starts with a user is in users
	// mode, where the options' token is no key
	st := o.Store
	if _, ok, _ := st.Apartment(t.Context(), "casa"); !ok {
		if _, err := st.AddApartment(t.Context(), store.Apartment{Key: "casa", Name: "Casa"}, 0); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"bob", "carol"} {
			userToken(t, st, n, store.RoleGuest)
		}
	}
	return alertRig{switchRig: sw, clock: clock}
}

// setting puts proxy.enabled as the owner, a JSON value: switchRig's calls
// carry no token, which a server with users refuses.
func (r alertRig) setting(value string) {
	r.t.Helper()
	if code, text := callAPI(r.t, r.ts, "PUT", "/api/v1/settings", "secret", `{"proxy.enabled":`+value+`}`); code != 200 {
		r.t.Fatalf("put proxy.enabled %s: %d %s", value, code, text)
	}
}

// cubeSwitch puts a Cube's proxy_enabled as the owner.
func (r alertRig) cubeSwitch(serial string, on bool) {
	r.t.Helper()
	body := fmt.Sprintf(`{"proxy_enabled":%v}`, on)
	if code, text := callAPI(r.t, r.ts, "PUT", "/api/v1/cubes/"+serial, "secret", body); code != 200 {
		r.t.Fatalf("put %s %s: %d %s", serial, body, code, text)
	}
}

// local is the local date-time h hours from the clock, in the server's zone.
func (r alertRig) local(h int) string {
	return r.clock.Now().Add(time.Duration(h) * time.Hour).In(zurich).Format(store.LocalLayout)
}

// stay adds a stay of a guest to casa, starting at h1 hours from now and
// ending at h2 ("" for an open end), straight into the store.
func (r alertRig) stay(who string, h1 int, h2 *int) store.Stay {
	r.t.Helper()
	ends := ""
	if h2 != nil {
		ends = r.local(*h2)
	}
	st, err := r.st.AddStay(r.t.Context(), "casa", who, r.local(h1), ends, 0)
	if err != nil {
		r.t.Fatal(err)
	}
	return st
}

func hoursOf(h int) *int { return &h }

// read is the server's evaluation, called as a trigger calls it.
func (r alertRig) read(occasion string) { r.s.proxyAlert(r.t.Context(), occasion) }

// lines are the log's lines of a kind of the server's, oldest first.
func (r alertRig) lines(kind string) []store.Event {
	r.t.Helper()
	if err := r.st.FlushEvents(r.t.Context()); err != nil {
		r.t.Fatal(err)
	}
	min := store.LevelDebug
	rows, err := r.st.Events(r.t.Context(), store.EventQuery{Server: true, Kind: kind, MinLevel: &min, Audit: true, Forward: true, Limit: 100})
	if err != nil {
		r.t.Fatal(err)
	}
	return rows
}

// raised are the lines of the alert.
func (r alertRig) raised() []store.Event { return r.lines(kindProxyApartments) }

// open are the alert's open alerts as the owner reads them.
func (r alertRig) open() []alertView {
	r.t.Helper()
	if err := r.st.FlushEvents(r.t.Context()); err != nil {
		r.t.Fatal(err)
	}
	all, _ := alertsOf(r.t, r.ts, "secret", "")
	var out []alertView
	for _, a := range all {
		if a.Kind == kindProxyApartments {
			out = append(out, a)
		}
	}
	return out
}

// told is the box's record of the alert: "", "open" or "settled".
func (r alertRig) told() string {
	r.t.Helper()
	v, err := r.st.SettingString(r.t.Context(), store.ProxyApartmentsToldKey)
	if err != nil {
		r.t.Fatal(err)
	}
	return v
}

// summary is a line's summary.
func alertSummary(t *testing.T, e store.Event) map[string]any {
	t.Helper()
	var ev struct {
		Summary map[string]any `json:"summary"`
	}
	if err := json.Unmarshal(e.Data, &ev); err != nil {
		t.Fatal(err)
	}
	return ev.Summary
}

// settledLines are the settled lines that name the line id, as the server
// writes them: nobody's, not the audit's.
func (r alertRig) settledLines(id int64) []store.Event {
	r.t.Helper()
	var out []store.Event
	for _, e := range r.lines("settled") {
		if s := alertSummary(r.t, e); int64(s["line"].(float64)) == id {
			out = append(out, e)
		}
	}
	return out
}

// wantSettledByTheServer says that the alert is gone, settled by one line of
// the server's, of user 0, which names the line and its kind, and that the
// record is clear.
func (r alertRig) wantSettledByTheServer(why string, id int64) {
	r.t.Helper()
	if open := r.open(); len(open) != 0 {
		r.t.Errorf("%s: the alert is still open: %+v", why, open)
	}
	settled := r.settledLines(id)
	if len(settled) != 1 {
		r.t.Fatalf("%s: %d settled lines for line %d", why, len(settled), id)
	}
	if settled[0].EffectiveUserID != 0 || settled[0].RealUserID != 0 {
		r.t.Errorf("%s: settled by user %d/%d, not the server", why, settled[0].EffectiveUserID, settled[0].RealUserID)
	}
	if k := alertSummary(r.t, settled[0])["kind"]; k != kindProxyApartments {
		r.t.Errorf("%s: the settled line names the kind %v", why, k)
	}
	if r.told() != "" {
		r.t.Errorf("%s: the record is still %q", why, r.told())
	}
}

// With a listener and no user in any apartment there is no alert, however
// often it is read; the record stays unset.
func TestProxyAlertNeedsAUser(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	for _, occ := range []string{"start", "stay", "switch", "clock"} {
		r.read(occ)
	}
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("a listener and no stay: %d lines", len(got))
	}
	if r.told() != "" {
		t.Error("told with no alert")
	}
	// a user with no stay is no user of an apartment
	userToken(t, r.st, "dora", store.RoleGuest)
	r.read("stay")
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("a user with no stay: %d lines", len(got))
	}
}

// The first stay gives one line at warn, with the counts and no name; a
// second stay gives no second; the owner may settle it, a viewer sees it
// and may not.
func TestProxyAlertOneLinePerCondition(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	got := r.raised()
	if len(got) != 1 {
		t.Fatalf("a stay: %d lines", len(got))
	}
	if got[0].Level != store.LevelWarn {
		t.Errorf("level %d, want warn", got[0].Level)
	}
	sum := alertSummary(t, got[0])
	if len(sum) != 3 || sum["occasion"] != "stay" || sum["listeners"] != 1.0 || sum["apartments"] != 1.0 {
		t.Errorf("the summary %v", sum)
	}
	for _, name := range []string{"casa", "bob", "KEQ0000100"} {
		if strings.Contains(string(got[0].Data), name) {
			t.Errorf("the line names %q: %s", name, got[0].Data)
		}
	}
	if r.told() != toldOpen {
		t.Errorf("the record after the line: %q", r.told())
	}
	r.stay("carol", 1, hoursOf(30))
	r.read(proxyAlertStay)
	r.read(proxyAlertSwitch)
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("a second stay: %d lines", len(got))
	}
	open := r.open()
	if len(open) != 1 || open[0].Level != "warn" || open[0].Settle == nil || !*open[0].Settle {
		t.Fatalf("the open alerts: %+v", open)
	}
	// the line's English text for serve's log and the stream
	if eventMessages[kindProxyApartments] != proxyApartmentsMessage || !strings.Contains(proxyApartmentsMessage, "no sign-in") {
		t.Errorf("the English line %q", eventMessages[kindProxyApartments])
	}
}

// Whoever lacks settings may not settle it: 403 alert_settle_forbidden; and
// the alert's settle is off for them.
func TestProxyAlertSettleNeedsSettings(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	viewer := userToken(t, r.st, "ben", store.RoleViewer)
	all, _ := alertsOf(t, r.ts, viewer, "")
	var seen []alertView
	for _, a := range all {
		if a.Kind == kindProxyApartments {
			seen = append(seen, a)
		}
	}
	if len(seen) != 1 || (seen[0].Settle != nil && *seen[0].Settle) {
		t.Fatalf("a viewer sees it, settle off: %+v", seen)
	}
	code, text := callAPI(t, r.ts, "POST", fmt.Sprintf("/api/v1/log/alerts/%d/settle", seen[0].ID), viewer, "")
	if code != 403 || answerCode(text) != "alert_settle_forbidden" {
		t.Errorf("a viewer settled it: %d %s", code, text)
	}
	if len(r.open()) != 1 {
		t.Error("the refused settle closed it")
	}
}

// Each end of the condition settles the alert by a line of the server's: the
// last stay ended or purged, the user removed, the apartment removed, every
// listener stopped, and a stay's end passing with the clock (the time rule,
// D52). The alert is gone and a later start of the condition raises a new line.
func TestProxyAlertSettlesWhenItEnds(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		from int  // the stay's start in hours from now
		ends *int // its end in hours, nil for none
		end  func(r alertRig, st store.Stay)
	}{
		{"the last stay ended", -1, nil, func(r alertRig, st store.Stay) {
			if code, text := callAPI(t, r.ts, "DELETE", stayURL("bob", st.ID), "secret", ""); code != 200 {
				t.Fatalf("end the stay: %d %s", code, text)
			}
		}},
		{"a coming stay deleted", 2, hoursOf(30), func(r alertRig, st store.Stay) {
			if code, text := callAPI(t, r.ts, "DELETE", stayURL("bob", st.ID), "secret", ""); code != 200 {
				t.Fatalf("delete the stay: %d %s", code, text)
			}
		}},
		{"a current stay purged", -1, nil, func(r alertRig, st store.Stay) {
			if code, text := callAPI(t, r.ts, "DELETE", stayURL("bob", st.ID)+"?purge=true", "secret", ""); code != 200 {
				t.Fatalf("purge the stay: %d %s", code, text)
			}
		}},
		{"the user removed", -1, nil, func(r alertRig, _ store.Stay) {
			if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/users/bob", "secret", ""); code != 200 {
				t.Fatalf("remove the user: %d %s", code, text)
			}
		}},
		{"the apartment removed", -1, nil, func(r alertRig, _ store.Stay) {
			if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/apartments/casa", "secret", ""); code != 200 {
				t.Fatalf("remove the apartment: %d %s", code, text)
			}
		}},
		{"every listener stopped", -1, nil, func(r alertRig, _ store.Stay) { r.setting("false") }},
		{"the Cube's own switch off", -1, nil, func(r alertRig, _ store.Stay) { r.cubeSwitch("KEQ0000100", false) }},
		{"the stay's end passes", -1, hoursOf(5), func(r alertRig, _ store.Stay) {
			r.clock.Add(7 * time.Hour)
			r.read(proxyAlertClock)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			clock := newAlertClock()
			r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
			listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
			st := r.stay("bob", c.from, c.ends)
			r.read(proxyAlertStay)
			raised := r.raised()
			if len(raised) != 1 {
				t.Fatalf("raised %d lines", len(raised))
			}
			c.end(r, st)
			r.wantSettledByTheServer(c.name, raised[0].ID)
			if got := r.raised(); len(got) != 1 {
				t.Errorf("the end raised a line: %d", len(got))
			}
		})
	}
}

// The time rule of "an apartment has a user" as the alert reads it (the
// store's stayMakesAUser, D52): the cases sit together, so that an answer
// other than A changes these rows and that function alone. The clock moves
// 6 hours on, and the minute check reads it.
func TestProxyAlertTimeRule(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name         string
		from, to     int  // the stay's start and end in hours from now
		open         bool // an open end
		now, sixLate bool // the alert holds now; holds 6 hours later
	}{
		{"current, open end", -1, 0, true, true, true},
		{"current, ends in 5 hours", -1, 5, false, true, false},
		{"coming, ends in 30 hours", 2, 30, false, true, true},
		{"coming, ends in 4 hours", 2, 4, false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			clock := newAlertClock()
			r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
			var end *int
			if !c.open {
				end = hoursOf(c.to)
			}
			r.stay("bob", c.from, end)
			r.read(proxyAlertClock)
			if got := len(r.open()) == 1; got != c.now {
				t.Fatalf("holds now: %v, want %v", got, c.now)
			}
			clock.Add(6 * time.Hour)
			r.read(proxyAlertClock)
			if got := len(r.open()) == 1; got != c.sixLate {
				t.Errorf("holds 6 hours later: %v, want %v", got, c.sixLate)
			}
		})
	}
	t.Run("past only", func(t *testing.T) {
		t.Parallel()
		clock := newAlertClock()
		r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
		r.stay("bob", -1, hoursOf(5))
		clock.Add(6 * time.Hour) // the stay was never read while it held
		r.read(proxyAlertStart)
		if got := r.raised(); len(got) != 0 || r.told() != "" {
			t.Fatalf("a past stay counted: %d lines, told %q", len(got), r.told())
		}
	})
}

// The minute check runs by itself: a stay's end passes with the clock and
// the loop settles the alert, with no trigger.
func TestProxyAlertLoopReadsTheClock(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, func(o *Options) { o.proxyAlertEvery = 5 * time.Millisecond }))
	r.stay("bob", -1, hoursOf(5))
	testkit.Eventually(t, "the loop to raise the alert", func() bool { return len(r.raised()) == 1 })
	id := r.raised()[0].ID
	clock.Add(6 * time.Hour)
	testkit.Eventually(t, "the loop to settle it", func() bool { return len(r.settledLines(id)) == 1 })
	r.wantSettledByTheServer("the loop", id)
}

// Listeners fixed by -proxy count: the alert needs no switch.
func TestProxyAlertCountsFixedListeners(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, func(o *Options) { o.ProxyFixed = true }))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("a fixed listener: %d lines", len(got))
	}
	// the switches stop nothing there, so the alert stays
	r.setting("false")
	if len(r.open()) != 1 || len(r.lines("settled")) != 0 {
		t.Errorf("the switch settled an alert of a fixed listener: %+v", r.open())
	}
}

// An owner's settle keeps the alert quiet while the condition holds: a
// read, a new stay, a restart on the same store say nothing. Once the
// condition ends, the server settles nothing open (and clears the record),
// and a new condition forms a new line.
func TestProxyAlertQuietAfterAnOwnersSettle(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	dir := t.TempDir()
	o := alertOptions(t, dir, clock, nil)
	r := startAlert(t, clock, o)
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	first := r.raised()
	if len(first) != 1 {
		t.Fatalf("raised %d lines", len(first))
	}
	if code, text := settleAlert(t, r.ts, "secret", first[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if len(r.open()) != 0 {
		t.Fatal("the settle left it open")
	}
	r.stay("carol", 1, hoursOf(30))
	r.read(proxyAlertStay)
	r.read(proxyAlertClock)
	if got := r.raised(); len(got) != 1 || len(r.open()) != 0 || r.told() != toldSettled {
		t.Fatalf("not quiet while it holds: %d lines, %d open, told %q", len(got), len(r.open()), r.told())
	}
	// a restart on the same store says nothing
	r.stop()
	again := startAlert(t, clock, o)
	again.read(proxyAlertStart)
	if got := again.raised(); len(got) != 1 || len(again.open()) != 0 {
		t.Fatalf("a restart: %d lines, %d open", len(got), len(again.open()))
	}
	// the condition ends: nothing open to settle, the record clears
	for _, who := range []string{"bob", "carol"} {
		if code, text := callAPI(t, again.ts, "DELETE", "/api/v1/users/"+who, "secret", ""); code != 200 {
			t.Fatalf("remove %s: %d %s", who, code, text)
		}
	}
	if again.told() != "" {
		t.Error("the record stays after the condition ended")
	}
	if got := again.lines("settled"); len(got) != 1 { // the owner's own, the server wrote none
		t.Errorf("settled lines: %d", len(got))
	}
	// and forms again: a new line, a new alert
	userToken(t, again.st, "erin", store.RoleGuest)
	if _, err := again.st.AddStay(t.Context(), "casa", "erin", again.local(-1), "", 0); err != nil {
		t.Fatal(err)
	}
	again.read(proxyAlertStay)
	got := again.raised()
	if len(got) != 2 || got[1].ID == first[0].ID {
		t.Fatalf("a new condition: %d lines", len(got))
	}
	if open := again.open(); len(open) != 1 || open[0].ID != got[1].ID {
		t.Errorf("the open alerts: %+v", open)
	}
}

// The start raises the alert where the condition holds and nothing was told;
// where it was told, it says nothing, and where it was told and the
// condition ended while the server was stopped, it settles.
func TestProxyAlertAtTheStart(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	o := alertOptions(t, t.TempDir(), clock, nil)
	st := o.Store
	ctx := t.Context()
	if _, err := st.AddApartment(ctx, store.Apartment{Key: "casa"}, 0); err != nil {
		t.Fatal(err)
	}
	userToken(t, st, "bob", store.RoleGuest)
	if _, err := st.AddStay(ctx, "casa", "bob", clock.Now().In(zurich).Add(-time.Hour).Format(store.LocalLayout), "", 0); err != nil {
		t.Fatal(err)
	}
	// settled by a person: no line at the start, though the condition holds
	if err := st.SetSetting(ctx, store.ProxyApartmentsToldKey, toldSettled); err != nil {
		t.Fatal(err)
	}
	told := startAlert(t, clock, o)
	listeningAt(t, told.switchRig, "KEQ0000100", told.addr)
	told.read(proxyAlertStart)
	if got := told.raised(); len(got) != 0 {
		t.Fatalf("a start with the record set: %d lines", len(got))
	}
	told.stop()
	// not told: the start raises, once
	if err := st.DeleteSetting(ctx, store.ProxyApartmentsToldKey); err != nil {
		t.Fatal(err)
	}
	first := startAlert(t, clock, o)
	testkit.Eventually(t, "the start to raise the alert", func() bool { return len(first.raised()) == 1 })
	if s := alertSummary(t, first.raised()[0]); s["occasion"] != "start" {
		t.Errorf("the occasion %v", s["occasion"])
	}
	first.stop()
	second := startAlert(t, clock, o)
	second.read(proxyAlertStart)
	if got := second.raised(); len(got) != 1 {
		t.Fatalf("a second start: %d lines", len(got))
	}
	second.stop()
	// the user is removed while no server runs: the next start settles
	if err := st.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	third := startAlert(t, clock, o)
	id := second.raised()[0].ID
	testkit.Eventually(t, "the start to settle the alert", func() bool { return len(third.settledLines(id)) == 1 })
	third.wantSettledByTheServer("a start", id)
}

// The stay routes, with the guard lifted, make and end the condition: a
// stay raises it with the occasion stay, the end of the last one settles it.
// With the guard standing, nothing is written and nothing raised.
func TestProxyAlertThroughTheStayRoutes(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	code, text := callAPI(t, r.ts, "POST", stayURL("bob", ""), "secret", `{"starts_local": "`+r.local(-1)+`"}`)
	if code != 201 {
		t.Fatalf("add a stay: %d %s", code, text)
	}
	raised := r.raised()
	if len(raised) != 1 || alertSummary(t, raised[0])["occasion"] != "stay" {
		t.Fatalf("the stay raised %d lines", len(raised))
	}
	var st stayView
	if err := json.Unmarshal([]byte(text), &st); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "PUT", stayURL("bob", st.ID), "secret", `{"starts_local": "`+r.local(-2)+`"}`); code != 200 {
		t.Fatalf("change the stay: %d %s", code, text)
	}
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("a change raised a line: %d", len(got))
	}
	if code, text := callAPI(t, r.ts, "DELETE", stayURL("bob", st.ID), "secret", ""); code != 200 {
		t.Fatalf("end the stay: %d %s", code, text)
	}
	r.wantSettledByTheServer("the route's end", raised[0].ID)

	// the guard standing
	gclock := newAlertClock()
	g := startAlert(t, gclock, alertOptions(t, t.TempDir(), gclock, func(o *Options) { o.stayGuardOff = false }))
	if code, _ := callAPI(t, g.ts, "POST", stayURL("bob", ""), "secret", `{}`); code != 501 {
		t.Fatalf("the guard: %d", code)
	}
	if got := g.raised(); len(got) != 0 {
		t.Errorf("a refused stay raised %d lines", len(got))
	}
}

// A restore evaluates the alert again where no restart follows: stays that
// arrived with it raise the line, with the occasion restore.
func TestProxyAlertAfterARestore(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.stay("bob", -1, nil) // what a restore of the apartments brought, written under the server
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("no trigger yet: %d lines", len(got))
	}
	r.s.proxySwitchesRestored(t.Context())
	got := r.raised()
	if len(got) != 1 || alertSummary(t, got[0])["occasion"] != "restore" {
		t.Fatalf("the restore raised %d lines", len(got))
	}
}

// A switch that starts a listener raises the alert where an apartment has a
// user: the setting off settles it, on again forms it with the occasion
// switch.
func TestProxyAlertAtASwitch(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	first := r.raised()
	r.setting("false")
	noneListening(t, r.switchRig, "KEQ0000100")
	r.wantSettledByTheServer("the switch off", first[0].ID)
	r.setting("true")
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	got := r.raised()
	if len(got) != 2 || alertSummary(t, got[1])["occasion"] != "switch" {
		t.Fatalf("the switch on: %d lines", len(got))
	}
}

// The log's prune takes the raised line away while the condition holds: the
// record says "open" and no line is open, so the next read raises it again.
// A person's settle, as "settled", stays quiet through the same prune, across
// a restart too.
func TestProxyAlertRaisedAgainWhereTheLogLostIt(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	o := alertOptions(t, t.TempDir(), clock, nil)
	r := startAlert(t, clock, o)
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	prune := func() {
		t.Helper()
		// the prune keeps the log's newest row, so one comes after the alert's
		r.s.logServer(systemEvent("log_pruned", 0, map[string]any{"removed": 0, "keep_days": 30}))
		if err := r.st.FlushEvents(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := r.st.PruneEvents(t.Context(), time.Now().Add(400*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	prune()
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("the prune left %d lines", len(got))
	}
	r.read(proxyAlertClock)
	got := r.raised()
	if len(got) != 1 || len(r.open()) != 1 || r.told() != toldOpen {
		t.Fatalf("after the prune: %d lines, %d open, told %q", len(got), len(r.open()), r.told())
	}
	r.read(proxyAlertClock)
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("a second read raised again: %d lines", len(got))
	}
	// settled by hand, then pruned: quiet, also after a restart
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if r.told() != toldSettled {
		t.Fatalf("the record after a settle: %q", r.told())
	}
	prune()
	r.read(proxyAlertClock)
	r.stop()
	again := startAlert(t, clock, o)
	again.read(proxyAlertStart)
	if n := len(again.raised()); n != 0 || len(again.open()) != 0 {
		t.Errorf("after a settle and a prune: %d lines, %d open", n, len(again.open()))
	}
}

// A record that cannot be written raises nothing, at any read; once it can,
// one line.
func TestProxyAlertNeedsItsRecord(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	dir := t.TempDir()
	r := startAlert(t, clock, alertOptions(t, dir, clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`CREATE TRIGGER deny_told_i BEFORE INSERT ON settings WHEN NEW.key = '` + store.ProxyApartmentsToldKey + `' BEGIN SELECT RAISE(ABORT, 'denied'); END`,
		`CREATE TRIGGER deny_told_u BEFORE UPDATE ON settings WHEN NEW.key = '` + store.ProxyApartmentsToldKey + `' BEGIN SELECT RAISE(ABORT, 'denied'); END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	r.stay("bob", -1, nil)
	for range 4 {
		r.read(proxyAlertClock)
	}
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("an unwritable record: %d lines", len(got))
	}
	for _, name := range []string{"deny_told_i", "deny_told_u"} {
		if _, err := db.Exec(`DROP TRIGGER ` + name); err != nil {
			t.Fatal(err)
		}
	}
	r.read(proxyAlertClock)
	r.read(proxyAlertClock)
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("the record writable: %d lines", len(got))
	}
}

// A change of an apartment's zone, or of the server's, moves the stays'
// dates: a past stay may be current or coming again, and the alert forms with
// no other trigger.
func TestProxyAlertAfterAZoneChange(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, method, path, body string }{
		{"the apartment's zone", "PUT", "/api/v1/apartments/casa", `{"time_zone":"America/New_York"}`},
		{"the server's zone", "PUT", "/api/v1/settings", `{"server.time_zone":"America/New_York"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			clock := newAlertClock()
			r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
			listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
			r.stay("bob", -1, hoursOf(1))
			r.read(proxyAlertStay)
			first := r.raised()
			clock.Add(2 * time.Hour) // past in Zurich
			r.read(proxyAlertClock)
			r.wantSettledByTheServer("the stay's end", first[0].ID)
			// the same dates read in New York end 6 hours later
			if code, text := callAPI(t, r.ts, c.method, c.path, "secret", c.body); code != 200 {
				t.Fatalf("%s: %d %s", c.name, code, text)
			}
			got := r.raised()
			if len(got) != 2 || alertSummary(t, got[1])["occasion"] != "stay" {
				t.Fatalf("after the zone change: %d lines", len(got))
			}
		})
	}
}

// A Cube that gains or loses its listener through the Cube routes moves the
// alert: one added with a proxy address raises it, its own switch settles it,
// a proxy address that starts the listener again raises it, and its removal
// settles it. The first Cube's own switch is off throughout.
func TestProxyAlertAtTheCubeRoutes(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.switchRig, "KEQ0000100", r.addr)
	r.cubeSwitch("KEQ0000100", false)
	noneListening(t, r.switchRig, "KEQ0000100")
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("no listener: %d lines", len(got))
	}
	g2, err := fakecube.RoomsFixtureOf("KEQ0000300", 3)
	if err != nil {
		t.Fatal(err)
	}
	_, addr2 := cubewatch.Start(t, cubewatch.WithGreeting(g2))
	p3, p4 := r.ports.Keep(t), r.ports.Keep(t)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/cubes", "secret", `{"serial":"KEQ0000300","address":"`+addr2+`","proxy_address":"`+p3+`"}`); code != 201 {
		t.Fatalf("add the Cube: %d %s", code, text)
	}
	listeningAt(t, r.switchRig, "KEQ0000300", p3)
	first := r.raised()
	if len(first) != 1 || alertSummary(t, first[0])["occasion"] != "switch" {
		t.Fatalf("a Cube with a proxy: %d lines", len(first))
	}
	r.cubeSwitch("KEQ0000300", false)
	r.wantSettledByTheServer("the Cube's switch off", first[0].ID)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000300", "secret", `{"proxy_enabled":true,"proxy_address":"`+p4+`"}`); code != 200 {
		t.Fatalf("address and switch: %d %s", code, text)
	}
	listeningAt(t, r.switchRig, "KEQ0000300", p4)
	second := r.raised()
	if len(second) != 2 {
		t.Fatalf("the address change: %d lines", len(second))
	}
	if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/cubes/KEQ0000300", "secret", ""); code != 200 {
		t.Fatalf("remove the Cube: %d %s", code, text)
	}
	r.wantSettledByTheServer("the Cube removed", second[1].ID)
}

// A settle whose record cannot be stored is 500 and settles nothing.
func TestProxyAlertSettleNeedsItsRecord(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	dir := t.TempDir()
	r := startAlert(t, clock, alertOptions(t, dir, clock, nil))
	r.stay("bob", -1, nil)
	r.read(proxyAlertStay)
	got := r.raised()
	lift := triggersOn(t, dir, store.ProxyApartmentsToldKey)
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 500 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if len(r.open()) != 1 || r.told() != toldOpen {
		t.Error("the refused settle closed it")
	}
	lift()
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
}
