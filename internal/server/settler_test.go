// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What settles an alert, as the store keeps it on the row, and the alerts
// read from there (AP AlertsStored v1.3, Block 2).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"maps"
	"math/rand/v2"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// randomLine is a line of the log of one of the kinds settleRules knows
// or a counterpart, of cube, its fields drawn from the few values the
// rules ask for, so that lines settle each other often; id is the one the
// store will give it.
func randomLine(rnd *rand.Rand, cube, id int64, now time.Time) store.Event {
	kinds := []string{"settled", "state", "structure", "login_pending", "change"}
	for kind, rule := range settleRules {
		kinds = append(append(kinds, kind), rule.by...)
	}
	slices.Sort(kinds)
	pick := func(of ...string) string { return of[rnd.IntN(len(of))] }
	ev := event{Kind: pick(kinds...), Source: "system", Time: now, Level: pick("info", "info", "warn", "error"), Device: pick("", "0a0101", "0a0102"),
		Summary: map[string]any{
			"key": pick("temp", "mode"), "state": pick("failed", "acknowledged", "cleared", "found"), "level": pick("low", "weak", "ok"),
			"outcome": pick("agree", "disagree", "follows", "left_auto", "ok", "failed", outcomeResendOK), "target": pick("room:1", "room:2"),
			"write": pick(writeSetpoint, "lock"), "what": pick("pairing_not_stopped", "pairing_not_started", watchClear), "flag": pick("error", "link_error"),
			"step": pick("make", "check", "copy"), "for": pick("1m", "1h"), "line": max(1, id-1-rnd.Int64N(12)),
		}}
	if rnd.IntN(4) > 0 {
		ev.Summary["room"] = 1 + rnd.IntN(2)
	}
	if rnd.IntN(2) == 0 {
		ev.Summary["until"] = now.Add(time.Duration(rnd.IntN(3)-1) * time.Hour).UTC().Format(time.RFC3339)
	}
	if ev.Kind == "locked_out" {
		ev.Time = now.Add(-30 * time.Minute)
	}
	// Half the proxy's lines count more like an earlier one (AP
	// ProxyLimits): rows of their kind, settled as any other.
	if strings.HasPrefix(ev.Kind, "proxy_") && rnd.IntN(2) == 0 {
		ev.Source = "proxy"
		ev.Summary["more"], ev.Summary["like"] = 1+rnd.IntN(9), max(1, id-1-rnd.Int64N(12))
	}
	// Half the failed commands are a proxy client's, and of these some
	// count more like an earlier one or for further devices (AP
	// AlertsStored, Block 4).
	if ev.Kind == "command" && ev.Level == "warn" && rnd.IntN(2) == 0 {
		ev.Summary["asked"] = setByProxy
		switch rnd.IntN(3) {
		case 0:
			ev.Summary["more"], ev.Summary["like"] = 1+rnd.IntN(9), max(1, id-1-rnd.Int64N(12))
		case 1:
			ev.Device, ev.Summary["more"], ev.Summary["rest"] = "", 1+rnd.IntN(9), true
			delete(ev.Summary, "key")
		}
	}
	return storedEvent(cube, ev)
}

// openOfRules are the ids of the log's warnings and errors that the
// rules, asked of every line (unsettled), leave open, and how many they
// settle.
func openOfRules(t *testing.T, st *store.Store, now time.Time) (open []int64, settled int) {
	t.Helper()
	var lines, all []event
	for before := int64(0); ; {
		rows := storekit.Events(t, st, store.EventQuery{CubeIDs: cubeRows(t, st), Server: true, Audit: true, BeforeID: before})
		for _, row := range rows {
			ev, err := rowEvent(row)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, ev)
			if !belowWarn(&ev) {
				lines = append(lines, ev)
			}
		}
		if len(rows) < store.MaxEventsPage {
			break
		}
		before = rows[len(rows)-1].ID
	}
	for _, a := range unsettled(lines, all, now) {
		open = append(open, a.ID)
	}
	slices.Sort(open)
	return open, len(lines) - len(open)
}

func cubeRows(t *testing.T, st *store.Store) []int64 {
	t.Helper()
	var ids []int64
	for _, sn := range []string{"KEQ0000100", "KEQ0000200"} {
		if row, ok, err := st.Cube(t.Context(), sn); err != nil {
			t.Fatal(err)
		} else if ok {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

// openRows are the ids the store says are open, those whose time is over
// left out, as the alerts leave them.
func openRows(t *testing.T, st *store.Store, now time.Time) []int64 {
	t.Helper()
	var out []int64
	for before := int64(0); ; {
		rows := storekit.Events(t, st, store.EventQuery{CubeIDs: cubeRows(t, st), Server: true, Audit: true, Open: true, BeforeID: before})
		for _, row := range rows {
			if ev, err := rowEvent(row); err != nil {
				t.Fatal(err)
			} else if !ended(&ev, now) {
				out = append(out, row.ID)
			}
		}
		if len(rows) < store.MaxEventsPage {
			break
		}
		before = rows[len(rows)-1].ID
	}
	slices.Sort(out)
	return out
}

// The state the store keeps is what the rules say of the whole log, on
// logs of every kind in random order: written with the settler, brought
// there by the backfill, and by a backfill beside the writer.
func TestSettledStateEqualsTheRules(t *testing.T) {
	t.Parallel()
	const n = 600
	for name, before := range map[string]int{"as it is written": 0, "by the backfill": n, "by the backfill beside the writer": n / 2} {
		for seed := range uint64(3) {
			t.Run(fmt.Sprintf("%s, seed %d", name, seed), func(t *testing.T) {
				t.Parallel()
				st := storekit.Open(t, "")
				cubes := []int64{0}
				for _, sn := range []string{"KEQ0000100", "KEQ0000200"} {
					row, err := st.AddCube(t.Context(), store.Cube{Serial: sn, Configured: true}, 0)
					if err != nil {
						t.Fatal(err)
					}
					cubes = append(cubes, row.ID)
				}
				ctx, stop := context.WithCancel(context.Background())
				writer := st.StartEvents(ctx)
				t.Cleanup(func() { stop(); <-writer })
				rnd := rand.New(rand.NewPCG(seed, 1))
				now := time.Now()
				newest, err := st.NewestEventID(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				written := func() bool { return st.FlushEvents(ctx) == nil }
				write := func(from, to int) {
					for i := from; i < to; i++ {
						st.AddEvent(randomLine(rnd, cubes[rnd.IntN(len(cubes))], newest+int64(i)+1, now))
						if rnd.IntN(20) == 0 {
							testkit.Eventually(t, "the lines written", written)
						}
					}
					testkit.Eventually(t, "the lines written", written)
				}
				write(0, before)
				if err := st.SetSettler(t.Context(), alertSettler()); err != nil {
					t.Fatal(err)
				}
				filled := make(chan error, 1)
				go func() { filled <- st.BackfillSettled(ctx) }()
				write(before, n)
				if err := <-filled; err != nil {
					t.Fatal(err)
				}
				want, settled := openOfRules(t, st, now)
				got := openRows(t, st, now)
				if !slices.Equal(got, want) {
					t.Fatalf("open: %v\nthe rules: %v", got, want)
				}
				if len(want) < 40 || settled < 40 {
					t.Errorf("%d warnings open and %d settled: the log tests little", len(want), settled)
				}
			})
		}
	}
}

// The proxy's counted lines, written through the log's writer, which
// gives each its like, are kept settled as the rules say: the ones a
// connect settles leave with the line they count, and those that show
// again after it stay (AP ProxyLimits v1.0, Block 1).
func TestSettledStateOfCountedLines(t *testing.T) {
	t.Parallel()
	st := storekit.Open(t, "")
	if err := st.SetSettler(t.Context(), alertSettler()); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	writer := st.StartEvents(ctx)
	t.Cleanup(func() { stop(); <-writer })
	clock := testkit.NewClock(time.Now())
	write := func(ev event) {
		ev.settle()
		st.AddEvent(storedEvent(0, ev))
	}
	c := newProxyCounter(write, kitAfter(clock))
	refused := func() {
		c.add(event{Kind: "proxy_refused", Source: "proxy", Level: "warn", Time: time.Now(), Summary: map[string]any{"remote": "192.0.2.1:1", "why": "cube not connected"}})
		c.add(event{Kind: "proxy_discarded", Source: "proxy", Level: "warn", Time: time.Now(), Summary: map[string]any{"remote": "192.0.2.1:1", "line": "s"}})
	}
	refused()
	refused()
	refused()
	c.before("connected")
	write(event{Kind: "connected", Source: "system", Level: "info", Time: time.Now()})
	refused()
	refused()
	c.close()
	testkit.Eventually(t, "the lines written", func() bool { return st.FlushEvents(ctx) == nil })
	now := time.Now()
	want, settled := openOfRules(t, st, now)
	if got := openRows(t, st, now); !slices.Equal(got, want) {
		t.Fatalf("open: %v\nthe rules: %v", got, want)
	}
	// The refusal before the connect and its count are settled; after it
	// one and its count are open, and the discarded line and its count.
	if settled != 2 || len(want) != 4 {
		t.Errorf("%d warnings open and %d settled, want 4 and 2", len(want), settled)
	}
	counts := 0
	for _, row := range storekit.Events(t, st, store.EventQuery{Server: true, Kind: "proxy_refused"}) {
		ev, err := rowEvent(row)
		if err != nil {
			t.Fatal(err)
		}
		if ev.Summary["more"] != nil && summaryID(&ev, "like") > 0 {
			counts++
		}
	}
	if counts != 2 {
		t.Errorf("%d count lines of proxy_refused name their line, want 2", counts)
	}
}

// settleSource is the source of settleRules and of every function,
// constant and variable of the package it reaches, comments left out,
// and by which names.
func settleSource(t *testing.T) (string, []string) {
	t.Helper()
	fset, files := parseDir(t, ".")
	decls := map[string]ast.Node{}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					decls[d.Name.Name] = d
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok && d.Tok != token.TYPE {
						for _, name := range v.Names {
							decls[name.Name] = v
						}
					}
				}
			}
		}
	}
	seen := map[string]bool{}
	var follow func(name string)
	follow = func(name string) {
		if seen[name] || decls[name] == nil {
			return
		}
		seen[name] = true
		ast.Inspect(decls[name], func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr: // another package's name, or a field
				ast.Inspect(n.X, func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok {
						follow(id.Name)
					}
					return true
				})
				return false
			case *ast.KeyValueExpr:
				if id, ok := n.Key.(*ast.Ident); ok && decls[id.Name] != nil {
					// a field's name: its value alone
					ast.Inspect(n.Value, func(x ast.Node) bool {
						if id, ok := x.(*ast.Ident); ok {
							follow(id.Name)
						}
						return true
					})
					return false
				}
			case *ast.Ident:
				follow(n.Name)
			}
			return true
		})
	}
	follow("settles")
	follow("ended")
	names := slices.Sorted(maps.Keys(seen))
	var out bytes.Buffer
	for _, name := range names {
		if err := printer.Fprint(&out, fset, decls[name]); err != nil {
			t.Fatal(err)
		}
		out.WriteByte('\n')
	}
	return out.String(), names
}

// The rules' version stands for the rules: whoever changes settleRules or
// what it names raises settleVersion, so that the backfill runs again,
// and writes the new sum here.
func TestSettleVersion(t *testing.T) {
	t.Parallel()
	const version, sum = 5, "154e033cf69ea590"
	source, names := settleSource(t)
	for _, name := range []string{"settleRules", "settledBy", "bySettle", "belowWarn", "canSettle", "says", "commandSettles", "commandSettled", "acknowledged", "countedCommand", "sameCommand", "sameMismatch", "holdEnds", "summaryText"} {
		if !slices.Contains(names, name) {
			t.Errorf("the rules' source lacks %s: %v", name, names)
		}
	}
	h := sha256.Sum256([]byte(source))
	if got := hex.EncodeToString(h[:8]); got != sum || settleVersion != version {
		t.Errorf("what settles an alert has changed (%s, version %d; this test has %s, version %d): raise settleVersion where a line would settle other alerts than before, and write both here", got, settleVersion, sum, version)
	}
}

// What the command line writes without a settler settles nothing, so
// that nothing is lost by it: its kinds are nobody's counterpart. The
// maintenance mode's off is, and is written with one (SettleAlertsIn). A
// sign-in that waits for its second step is no alert and settles none.
func TestLinesThatSettleNothing(t *testing.T) {
	t.Parallel()
	by := alertSettler()
	for _, kind := range []string{"change", "open_setup", "second_factor_reset", "invalidated", "login_pending"} {
		if slices.Contains(by.Kinds, kind) {
			t.Errorf("%s settles an alert", kind)
		}
	}
	r := startServer(t, stored())
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	failed := addFailedSignIn(t, r.st, "anna", time.Now())
	insertLine(t, r.st, 0, event{Kind: "login_pending", Source: "server", Level: "info", Summary: map[string]any{"user": "anna", "remote": "192.0.2.10"}, audit: true})
	if got, _ := alertsOf(t, r.ts, anna, ""); !slices.Equal(alertIDs(got), []int64{failed}) {
		t.Errorf("the alerts %v, want the failed sign-in %d alone", alertIDs(got), failed)
	}
}

// Of a line that settles nothing the settler says so without an alert to
// ask about, so that the store reads none (store's TestSettlingPlans): a
// command sent, a finding, a flag raised. One that may settle asks for the
// alerts of its device alone where the rule is of a device.
func TestLinesThatCannotSettleAskForNoAlert(t *testing.T) {
	t.Parallel()
	by := alertSettler()
	for _, c := range []struct {
		kind, level, key, value string
		want                    []string
		device                  bool
	}{
		{"command", "info", "state", "queued", nil, false},
		{"command", "info", "state", "sent", nil, false},
		{"command", "info", "state", "retry", nil, false},
		{"command", "warn", "state", "failed", nil, false},
		{"command", "warn", "state", "acknowledged", nil, false},
		{"command", "warn", "asked", setByProxy, []string{"command"}, true},
		{"command", "info", "asked", setByProxy, nil, false},
		{"command", "info", "state", "acknowledged", []string{"command"}, true},
		{"mismatch", "info", "state", "found", nil, false},
		{"mismatch", "info", "state", "cleared", []string{"mismatch"}, false},
		{"server_backup", "info", "outcome", "failed", nil, false},
		{"server_backup", "info", "outcome", "ok", []string{"server_backup"}, false},
		{"disagree", "info", "outcome", "differ", nil, false},
		{"disagree", "info", "outcome", "agree", []string{"disagree", "wall_reset"}, false},
		{"drift", "info", "outcome", "not_following", nil, false},
		{"drift", "info", "outcome", "follows", []string{"drift"}, true},
		{"drift", "info", "outcome", "left_auto", []string{"drift"}, true},
		{"error_watch", "info", "what", watchBack, nil, false},
		{"error_watch", "info", "what", watchClear, []string{"error_watch"}, true},
		{"unconfirmed", "info", "outcome", "not_resent", nil, false},
		{"unconfirmed", "info", "outcome", outcomeResendOK, []string{"unconfirmed"}, false},
		{"battery", "info", "level", "weak", nil, false},
		{"battery", "info", "level", "ok", []string{"battery"}, true},
		{"clock", "warn", "", "", []string{"clock"}, true},
		{"backup", "warn", "", "", nil, false},
		{"backup", "info", "", "", []string{"backup"}, false},
		{"connected", "info", "", "", []string{"disconnected", "proxy_refused"}, false},
	} {
		line := storedEvent(1, event{Kind: c.kind, Source: "system", Level: c.level, Device: "0a0101", Time: time.Now(), Summary: map[string]any{c.key: c.value}})
		what, err := by.Settles(line)
		slices.Sort(what.Kinds)
		if err != nil || !slices.Equal(what.Kinds, c.want) || len(c.want) > 0 && what.SameDevice != c.device {
			t.Errorf("%s at %s, %s %q: alerts of %v, of its device alone %v (%v); want %v, %v", c.kind, c.level, c.key, c.value, what.Kinds, what.SameDevice, err, c.want, c.device)
		}
	}
}

// An open alert that whoever reaches the server can have caused goes from
// the log by its age, and so from the list; any other that a person
// settles stays until then, a reset of a second factor among them. A
// client on the LAN causes a command that fails and a write that nobody
// confirms (D13-A), and every kind of the proxy's that a person settles: a
// new one of these without byAge fails here.
func TestOldAlertsAnybodyCausesArePruned(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	old := time.Now().AddDate(0, 0, -store.DefaultLogKeepDays-1)
	var stay, aged []string
	for kind := range settleRules {
		if !bySettle(kind) {
			continue
		}
		insertLine(t, r.st, 0, event{Kind: kind, Source: "server", Level: "warn", Time: old, audit: ofName(kind), Summary: map[string]any{"user": "gast"}})
		// the shared-LAN alert is the server's own line, which no client
		// can have written any number of times
		if slices.Contains([]string{"login_failed", "command", "unconfirmed", "unit_unanswered"}, kind) || strings.HasPrefix(kind, "proxy_") && kind != kindProxyApartments {
			aged = append(aged, kind)
		} else {
			stay = append(stay, kind)
		}
	}
	insertLine(t, r.st, 0, event{Kind: "login_failed", Source: "server", Level: "warn", audit: true, Summary: map[string]any{"user": "gast"}})
	for _, kind := range []string{"proxy_discarded", "proxy_delete_refused", "proxy_reset_refused", "proxy_command_refused", "command", "unconfirmed"} {
		if !slices.Contains(aged, kind) {
			t.Errorf("%s is not settled by a person", kind)
		}
	}
	if got, _ := alertsOf(t, r.ts, anna, ""); len(got) != len(stay)+len(aged)+1 {
		t.Fatalf("%d alerts, want %d", len(got), len(stay)+len(aged)+1)
	}
	if _, err := r.st.PruneEvents(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	stay = append(stay, "login_failed") // today's
	var got []string
	alerts, _ := alertsOf(t, r.ts, anna, "")
	for _, a := range alerts {
		got = append(got, a.Kind)
	}
	slices.Sort(got)
	slices.Sort(stay)
	if !slices.Equal(got, stay) || !slices.Contains(got, kindFactorReset) {
		t.Errorf("the alerts after the prune: %v, want %v", got, stay)
	}
}

// flood logs n times each of evs, of the server's, through the store's
// writer, and waits for it after each hundred: by the kit's wait, which
// the race detector and a loaded host stretch, as FlushEvents' own bound
// is not.
func flood(t *testing.T, st *store.Store, n int, evs ...event) {
	t.Helper()
	written := func() bool { return st.FlushEvents(t.Context()) == nil }
	for i := range n {
		for _, ev := range evs {
			ev.Time = time.Now()
			ev.settle()
			st.AddEvent(storedEvent(0, ev))
		}
		if i%100 == 99 || i == n-1 {
			testkit.Eventually(t, "the flood's lines written", written)
		}
	}
}

// An open alert stays in the list however much is logged after it, and a
// settled one leaves it however much came between (AP AlertsStored: both
// were read from the newest thousand lines).
func TestAlertsPastAFlood(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	insertLine(t, r.st, 0, event{Kind: "restart", Source: "system", Level: "error"})
	command := func(state, level, key string) event {
		return event{Kind: "command", Source: "queue", Level: level, Device: "0a0101", Summary: map[string]any{"state": state, "key": key}}
	}
	insertLine(t, r.st, 0, command("failed", "warn", "temp:0a0101"))
	open, _ := alertsOf(t, r.ts, anna, "")
	ids := byKind(t, open)
	flood(t, r.st, 1500, command("sent", "info", "mode:0a0101"))
	insertLine(t, r.st, 0, command("acknowledged", "info", "temp:0a0101"))
	flood(t, r.st, 5000, event{Kind: "log_rotated", Source: "system", Level: "warn"}, event{Kind: "log_rotated", Source: "system", Level: "info"})
	got, level := alertsOf(t, r.ts, anna, "")
	if !slices.Equal(alertIDs(got), []int64{ids["restart"]}) || level != "error" {
		t.Errorf("the alerts %v at %q, want the restart %d at error", alertIDs(got), level, ids["restart"])
	}
}

// alertPageOf asks for a page of the alerts as token's user.
func alertPageOf(t *testing.T, ts *httptest.Server, token, q string) logAlertsView {
	t.Helper()
	var out logAlertsView
	if code := getJSON(t, ts, token, "/api/v1/log/alerts"+q, &out); code != 200 {
		t.Fatalf("GET the alerts%s: %d", q, code)
	}
	return out
}

// The alerts page: limit of the log's at most, newest first, older ones
// before next_before, which more says there are; after and the marks
// apply before the page is cut; the level is of all the open ones. An
// alert past the first page is settled like any other.
func TestAlertsPages(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	insertLine(t, r.st, 0, event{Kind: "open_setup", Source: "system", Level: "warn"})
	insertLine(t, r.st, 0, event{Kind: "restart", Source: "system", Level: "error"})
	flood(t, r.st, 3, event{Kind: "proxy_discarded", Source: "proxy", Level: "warn"})
	// A lockout that is over takes no place.
	insertLine(t, r.st, 0, event{Kind: "locked_out", Source: "server", Level: "warn", Time: time.Now().Add(-time.Hour), Summary: map[string]any{"for": "1m"}, audit: true})
	ids := alertIDs(func() []alertView { a, _ := alertsOf(t, r.ts, anna, ""); return a }())
	if len(ids) != 5 {
		t.Fatalf("the alerts: %v, want 5", ids)
	}
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	page := func(q string, want []int64, next int64) {
		t.Helper()
		out := alertPageOf(t, r.ts, anna, q)
		var got []int64
		for _, a := range out.Alerts {
			got = append(got, a.ID)
		}
		if !slices.Equal(got, want) || out.NextBefore != next || out.More != (next != 0) || out.Level != "error" || out.Pending {
			t.Errorf("%s: %v, next %d, more %v, at %q; want %v, next %d, at error", q, got, out.NextBefore, out.More, out.Level, want, next)
		}
	}
	page("?limit=2", ids[:2], ids[1])
	page("?limit=2&before="+id(ids[1]), ids[2:4], ids[3])
	page("?limit=2&before="+id(ids[3]), ids[4:], 0)
	page("?limit=5", ids, 0)
	page("?limit=1&after="+id(ids[2]), ids[:1], ids[0])
	page("?limit=1&after="+id(ids[2])+"&before="+id(ids[0]), ids[1:2], 0)
	page("?after="+id(ids[0]), nil, 0)
	if code, body := callAPI(t, r.ts, "PUT", "/api/v1/me/preferences/log.seen", anna, `{"all": `+id(ids[4])+`, "lines": [`+id(ids[1])+`]}`); code != 200 {
		t.Fatalf("PUT the marks: %d %s", code, body)
	}
	page("?limit=2", []int64{ids[0], ids[2]}, ids[2])
	page("?limit=2&before="+id(ids[2]), ids[3:4], 0)
	page("?limit=2&seen=true", ids[:2], ids[1])
	for _, q := range []string{"?limit=0", "?limit=1001", "?limit=x", "?before=0", "?before=x"} {
		if code, _ := callAPI(t, r.ts, "GET", "/api/v1/log/alerts"+q, anna, ""); code != 400 {
			t.Errorf("GET the alerts%s: %d, want 400", q, code)
		}
	}
	flood(t, r.st, maxAlertPage, event{Kind: "proxy_discarded", Source: "proxy", Level: "warn"})
	if out := alertPageOf(t, r.ts, anna, "?seen=true"); len(out.Alerts) != maxAlertPage || !out.More || out.Alerts[maxAlertPage-1].ID != out.NextBefore {
		t.Fatalf("without a limit: %d alerts, more %v, next %d", len(out.Alerts), out.More, out.NextBefore)
	}
	if code, e := settleAlert(t, r.ts, anna, ids[4]); code != 200 {
		t.Fatalf("a settle past the first page: %d %s", code, e)
	}
	if code, e := settleAlert(t, r.ts, anna, ids[4]); code != 404 || e != "alert_unknown" {
		t.Errorf("settled again: %d %s, want 404", code, e)
	}
	if code, e := settleAlert(t, r.ts, anna, ids[3]); code != 409 || e != "alert_settled_otherwise" {
		t.Errorf("a restart: %d %s, want 409", code, e)
	}
}

// A holder of guests has a guest's failed sign-ins among the alerts, past
// any number of other names', by the pages; the level says them whatever
// the page, and where a request read no further than the other names'.
func TestAlertsOfAGuestsHolderInAFlood(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	manager := userToken(t, r.st, "mara", store.RoleManager)
	userToken(t, r.st, "gast", store.RoleGuest)
	guest := addFailedSignIn(t, r.st, "gast", time.Now())
	flood(t, r.st, 2*maxAlertPage, event{Kind: "login_failed", Source: "server", Level: "warn", Summary: map[string]any{"user": "nobody"}, audit: true})
	out := alertPageOf(t, r.ts, manager, "")
	if len(out.Alerts) != 1 || out.Alerts[0].ID != guest || !out.Alerts[0].Settle || out.Level != "warn" || out.More {
		t.Errorf("the alerts: %+v, want the guest's failed sign-in %d alone, at warn", out, guest)
	}
	if out := alertPageOf(t, r.ts, manager, "?before="+strconv.FormatInt(guest, 10)); len(out.Alerts) != 0 || out.Level != "warn" {
		t.Errorf("the page after it: %+v, want none, at warn", out)
	}
	var me struct {
		FailedSignIns     []failedSignIn `json:"failed_sign_ins"`
		FailedSignInsMore bool           `json:"failed_sign_ins_more"`
	}
	if code := getJSON(t, r.ts, manager, "/api/v1/me", &me); code != 200 || len(me.FailedSignIns) != 0 || !me.FailedSignInsMore {
		t.Errorf("GET /api/v1/me: %d %+v, want none found and more said", code, me)
	}
	// Of an account made after all of them none can be left unread.
	late := userToken(t, r.st, "late", store.RoleViewer)
	me.FailedSignInsMore = false
	if code := getJSON(t, r.ts, late, "/api/v1/me", &me); code != 200 || len(me.FailedSignIns) != 0 || me.FailedSignInsMore {
		t.Errorf("GET /api/v1/me of a later account: %d %+v, want none and no more", code, me)
	}
	// Beyond the pages a request reads: nothing is listed, yet more is
	// said, and the level is not none; the next page has it.
	flood(t, r.st, (alertPageReads-2)*maxAlertPage, event{Kind: "login_failed", Source: "server", Level: "warn", Summary: map[string]any{"user": "nobody"}, audit: true})
	out = alertPageOf(t, r.ts, manager, "")
	if len(out.Alerts) != 0 || !out.More || out.Level != "warn" {
		t.Errorf("past %d pages: %d alerts, more %v, at %q; want none, more, at warn", alertPageReads, len(out.Alerts), out.More, out.Level)
	}
	if out = alertPageOf(t, r.ts, manager, "?before="+strconv.FormatInt(out.NextBefore, 10)); len(out.Alerts) != 1 || out.Alerts[0].ID != guest || out.Level != "warn" || out.More {
		t.Errorf("the page after them: %+v, want the guest's failed sign-in %d", out, guest)
	}
}

// Until the backfill is through, after an update as after a restore, the
// alerts are pending: the list says so and nothing else, the person's own
// are not told, and a settle is 503 with Retry-After; then all are there.
func TestAlertsPending(t *testing.T) {
	t.Parallel()
	var gate testkit.Gate
	release := gate.Hold()
	r := startServer(t, stored(), beforeRun(func(s *Server) { s.beforeBackfill = gate.Pass }), seedStore(func(st *store.Store, cubeID int64) {
		seedEvent(t, st, cubeID, event{Kind: "disconnected", Source: "cube", Level: "warn", Time: time.Now()})
		seedEvent(t, st, cubeID, event{Kind: "connected", Source: "cube", Level: "info", Time: time.Now()})
	}))
	t.Cleanup(release) // before the server's stop, which waits for the backfill
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	failed := addFailedSignIn(t, r.st, "anna", time.Now())
	own := func() []failedSignIn {
		t.Helper()
		var me struct {
			FailedSignIns []failedSignIn `json:"failed_sign_ins"`
		}
		if code := getJSON(t, r.ts, anna, "/api/v1/me", &me); code != 200 {
			t.Fatalf("GET /api/v1/me: %d", code)
		}
		return me.FailedSignIns
	}
	pending := func(when string) {
		t.Helper()
		if out := alertPageOf(t, r.ts, anna, "?seen=true"); !out.Pending || out.Level != "" || out.Alerts == nil || len(out.Alerts) != 0 || out.More {
			t.Errorf("%s: %+v, want pending and an empty list", when, out)
		}
		if got := own(); len(got) != 0 {
			t.Errorf("%s: %v on her own name", when, got)
		}
		resp, _ := testkit.Request(t, r.ts.URL, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(failed, 10)+"/settle", anna, "")
		if resp.StatusCode != 503 || resp.Header.Get("Retry-After") == "" {
			t.Errorf("%s: a settle %d, Retry-After %q, want 503", when, resp.StatusCode, resp.Header.Get("Retry-After"))
		}
	}
	there := func(when string, want int) {
		t.Helper()
		testkit.Eventually(t, when, func() bool { return !alertPageOf(t, r.ts, anna, "").Pending })
		if got := alertPageOf(t, r.ts, anna, ""); len(got.Alerts) != want || got.Level != "warn" {
			t.Errorf("%s: %+v, want %d alerts", when, got, want)
		}
	}
	pending("the backfill held")
	release()
	there("the backfill through", 1)
	if got := own(); len(got) != 1 || got[0].ID != failed {
		t.Errorf("on her own name: %v, want %d", got, failed)
	}
	release = gate.Hold()
	t.Cleanup(release)
	dir := t.TempDir()
	if err := r.st.Backup(t.Context(), store.Path(dir)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeHistory}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	r.s.backfillAlertsSoon()
	pending("a restore of the history")
	release()
	there("the backfill after it", 1)
}

// rowEvent is what the rules read of a row whose level and kind the row
// has, also where its JSON says another; a row that is no JSON object is
// an error.
func TestRowEvent(t *testing.T) {
	t.Parallel()
	ev, err := rowEvent(store.Event{ID: 7, CubeID: 3, Kind: "backup", Level: store.LevelWarn, Data: json.RawMessage(`{"kind":"x","level":"info","cube_serial":"KEQ0000100","device":"0a0101"}`)})
	if err != nil || ev.ID != 7 || ev.Kind != "backup" || ev.Level != "warn" || ev.CubeSerial != "3" || ev.Device != "0a0101" {
		t.Errorf("%+v %v", ev, err)
	}
	if _, err := rowEvent(store.Event{Data: json.RawMessage(`[]`)}); err == nil {
		t.Error("a list was read")
	}
}
