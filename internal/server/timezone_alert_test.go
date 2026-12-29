// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The time zone's warning keeps the box's record as the shared-LAN alert
// does (alert_told.go): a line the log's prune took is told again while the
// zone is not named, a settle by hand and a record that cannot be stored are
// kept; and a record of the form before reads as "open".

// zoneLines are the time_zone lines of the log, oldest first.
func zoneLines(t *testing.T, r *rig) []store.Event { return zoneLinesOf(t, r, kindTimeZone) }

// zoneLinesOf are the lines of a kind of the server's, oldest first.
func zoneLinesOf(t *testing.T, r *rig, kind string) []store.Event {
	t.Helper()
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	min := store.LevelDebug
	rows, err := r.st.Events(t.Context(), store.EventQuery{Server: true, Kind: kind, MinLevel: &min, Audit: true, Forward: true, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// pruneLog prunes the log of every line but its newest, which a line of the
// test's is made to be.
func pruneLog(t *testing.T, r *rig) {
	t.Helper()
	r.s.logServer(systemEvent("log_pruned", 0, map[string]any{"removed": 0, "keep_days": 30}))
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.PruneEvents(t.Context(), time.Now().Add(400*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

// loseLines takes the lines of a kind out of the log's file, as a crash
// before the log's writer loses them: the prune spares an open one.
func loseLines(t *testing.T, st *store.Store, kind string) {
	t.Helper()
	if err := st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(st.File())+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(t.Context(), `DELETE FROM log WHERE kind = ?`, kind); err != nil {
		t.Fatal(err)
	}
}

func zoneRecord(t *testing.T, r *rig) zoneToldRecord {
	t.Helper()
	rec, ok, err := r.s.zoneTold(t.Context())
	if err != nil || !ok {
		t.Fatalf("the record: %v %v", ok, err)
	}
	return rec
}

func zoneOptions(t *testing.T, dir, system string) Options {
	o := storeOptions(t, dir, "secret")
	o.systemZone = func() string { return system }
	return o
}

// The log loses the line while the zone is still not named: the next read
// tells it again, with the occasion it had; a hand-settled warning, which
// the prune takes, stays quiet, across a restart.
func TestZoneAlertToldAgainWhereTheLogLostIt(t *testing.T) {
	t.Parallel()
	o := zoneOptions(t, t.TempDir(), "UTC")
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneLines(t, r); len(got) != 1 {
		t.Fatalf("the first start: %d lines", len(got))
	}
	loseLines(t, r.st, kindTimeZone)
	if got := zoneLines(t, r); len(got) != 0 {
		t.Fatalf("%d lines left", len(got))
	}
	r.s.zoneAlert(t.Context())
	got := zoneLines(t, r)
	if len(got) != 1 || alertSummary(t, got[0])["occasion"] != "created" || len(zoneAlerts(t, r, "secret")) != 1 {
		t.Fatalf("after the loss: %d lines, %d open", len(got), len(zoneAlerts(t, r, "secret")))
	}
	r.s.zoneAlert(t.Context())
	if got := zoneLines(t, r); len(got) != 1 {
		t.Fatalf("a second read told again: %d lines", len(got))
	}
	// settled by hand, then pruned: quiet, also at a restart
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if rec := zoneRecord(t, r); rec.State != toldSettled || rec.Zone != "UTC" {
		t.Fatalf("the record after a settle: %+v", rec)
	}
	pruneLog(t, r)
	r.s.zoneAlert(t.Context())
	r.stop()
	again := startServer(t, withOptions(o), withLog(nil), quiet())
	again.s.zoneAlert(t.Context())
	if n := len(zoneLines(t, again)); n != 0 || len(zoneAlerts(t, again, "secret")) != 0 {
		t.Errorf("after a settle and a prune: %d lines, %d open", n, len(zoneAlerts(t, again, "secret")))
	}
	// a change to a named zone settles by the counterpart and clears the state
	if code, text := putZone(t, again, `"Europe/Rome"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if rec := zoneRecord(t, again); rec.State != "" || rec.Zone != "Europe/Rome" {
		t.Errorf("the record after a named zone: %+v", rec)
	}
}

// A record of the form before, the zone's name alone, reads as open: an
// unnamed zone whose line the log does not have is told again at the start;
// a named zone's is cleared.
func TestZoneAlertOldRecordReadsAsOpen(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		zone      string
		lines     int
		wantState string
	}{{"UTC", 1, toldOpen}, {"Europe/Zurich", 0, ""}} {
		o := zoneOptions(t, t.TempDir(), c.zone)
		ctx := t.Context()
		if err := o.Store.SetSetting(ctx, store.TimeZoneKey, c.zone); err != nil {
			t.Fatal(err)
		}
		if err := o.Store.SetSetting(ctx, store.TimeZoneToldKey, c.zone); err != nil { // the old form
			t.Fatal(err)
		}
		r := startServer(t, withOptions(o), withLog(nil), quiet())
		if got := zoneLines(t, r); len(got) != c.lines {
			t.Errorf("%s: %d lines, want %d", c.zone, len(got), c.lines)
		}
		if rec := zoneRecord(t, r); rec.State != c.wantState || rec.Zone != c.zone {
			t.Errorf("%s: the record %+v", c.zone, rec)
		}
		if got := zoneLines(t, r); c.lines == 1 && (len(got) != 1 || alertSummary(t, got[0])["occasion"] != "changed") {
			t.Errorf("%s: the occasion of a line told again from the old form", c.zone)
		}
	}
}

// A record that cannot be stored tells nothing, and the line comes once it
// can: the next start tells the change it did not.
func TestZoneAlertNeedsItsRecord(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	o := zoneOptions(t, dir, "Europe/Zurich")
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, kind := range []string{"INSERT", "UPDATE"} {
		q := fmt.Sprintf(`CREATE TRIGGER deny_zone_%s BEFORE %s ON settings WHEN NEW.key = '%s' BEGIN SELECT RAISE(ABORT, 'denied'); END`, kind, kind, store.TimeZoneToldKey)
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		if code, text := putZone(t, r, `"UTC"`); code != 200 {
			t.Fatalf("put: %d %s", code, text)
		}
		putZone(t, r, `"+01:00"`)
	}
	if got := zoneLines(t, r); len(got) != 0 {
		t.Fatalf("an unwritable record: %d lines", len(got))
	}
	for _, kind := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`DROP TRIGGER deny_zone_` + kind); err != nil {
			t.Fatal(err)
		}
	}
	r.stop()
	again := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneLines(t, again); len(got) != 1 {
		t.Fatalf("the record writable, at the next start: %d lines", len(got))
	}
	again.s.zoneAlert(t.Context())
	if got := zoneLines(t, again); len(got) != 1 {
		t.Errorf("a read told again: %d lines", len(got))
	}
}

// triggersOn makes the store refuse writes of a setting, and returns what
// takes them away again.
func triggersOn(t *testing.T, dir, key string) (lift func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	name := strings.NewReplacer(".", "_").Replace(key)
	for _, kind := range []string{"INSERT", "UPDATE"} {
		q := fmt.Sprintf(`CREATE TRIGGER deny_%s_%s BEFORE %s ON settings WHEN NEW.key = '%s' BEGIN SELECT RAISE(ABORT, 'denied'); END`, kind, name, kind, key)
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return func() {
		for _, kind := range []string{"INSERT", "UPDATE"} {
			if _, err := db.Exec(fmt.Sprintf(`DROP TRIGGER deny_%s_%s`, kind, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// A same-value PUT after a record that could not be stored does not hide the
// change it never told: the record, of the value before, is of another
// value, and the PUT tells the change.
func TestZoneAlertSameValueAfterAFailedRecord(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	o := zoneOptions(t, dir, "Europe/Zurich")
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	lift := triggersOn(t, dir, store.TimeZoneToldKey)
	if code, text := putZone(t, r, `"UTC"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if got := zoneLines(t, r); len(got) != 0 {
		t.Fatalf("an unwritable record: %d lines", len(got))
	}
	lift()
	if code, text := putZone(t, r, `"UTC"`); code != 200 {
		t.Fatalf("put again: %d %s", code, text)
	}
	if got := zoneLines(t, r); len(got) != 1 || len(zoneAlerts(t, r, "secret")) != 1 {
		t.Fatalf("the same value again: %d lines", len(got))
	}
	r.stop()
	again := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneLines(t, again); len(got) != 1 {
		t.Errorf("a restart: %d lines", len(got))
	}
}

// A same-value PUT keeps the record's state: a hand-settled warning stays
// settled.
func TestZoneAlertSameValueKeepsTheState(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(zoneOptions(t, t.TempDir(), "UTC")), withLog(nil), quiet())
	got := zoneLines(t, r)
	if len(got) != 1 {
		t.Fatalf("the first start: %d lines", len(got))
	}
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if code, text := putZone(t, r, `"UTC"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if rec := zoneRecord(t, r); rec.State != toldSettled || rec.Zone != "UTC" {
		t.Errorf("the record after the same value: %+v", rec)
	}
	if n := len(zoneLines(t, r)); n != 1 || len(zoneAlerts(t, r, "secret")) != 0 {
		t.Errorf("the same value: %d lines, %d open", n, len(zoneAlerts(t, r, "secret")))
	}
}

// A change to a named zone settles the warning by one time_zone_ok line; where
// the line was lost with a crash, the record says the warning is open and the
// next start makes it up, once.
func TestZoneAlertCounterpartLostWithACrash(t *testing.T) {
	t.Parallel()
	o := zoneOptions(t, t.TempDir(), "UTC")
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	if code, text := putZone(t, r, `"Europe/Rome"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if got := zoneLinesOf(t, r, kindTimeZoneOK); len(got) != 1 || len(zoneAlerts(t, r, "secret")) != 0 {
		t.Fatalf("a change to a named zone: %d ok lines, %d open", len(got), len(zoneAlerts(t, r, "secret")))
	}
	if rec := zoneRecord(t, r); rec.State != "" || rec.Zone != "Europe/Rome" {
		t.Fatalf("the record: %+v", rec)
	}
	r.stop()
	// a crash: the ok line is lost, the record is as the change stored it
	ctx := t.Context()
	if err := o.Store.SetSetting(ctx, store.TimeZoneKey, "UTC"); err != nil {
		t.Fatal(err)
	}
	crashed := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, crashed, "secret"); len(got) != 1 {
		t.Fatalf("the unnamed zone: %d open", len(got))
	}
	if err := o.Store.SetSetting(ctx, store.TimeZoneKey, "Europe/Rome"); err != nil {
		t.Fatal(err)
	}
	if err := crashed.s.zoneSetTold(ctx, zoneToldRecord{Zone: "Europe/Rome", State: toldOpen}); err != nil {
		t.Fatal(err)
	}
	before := len(zoneLinesOf(t, crashed, kindTimeZoneOK))
	crashed.stop()
	again := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, again, "secret"); len(got) != 0 {
		t.Fatalf("after the start: %d open", len(got))
	}
	if n := len(zoneLinesOf(t, again, kindTimeZoneOK)); n != before+1 {
		t.Errorf("ok lines: %d, want %d", n, before+1)
	}
	if rec := zoneRecord(t, again); rec.State != "" {
		t.Errorf("the record: %+v", rec)
	}
	again.s.zoneAlert(t.Context())
	if n := len(zoneLinesOf(t, again, kindTimeZoneOK)); n != before+1 {
		t.Errorf("a read doubled the line: %d", n)
	}
}

// The minute loop tells a line the log lost.
func TestZoneAlertLoopToldAgain(t *testing.T) {
	t.Parallel()
	o := zoneOptions(t, t.TempDir(), "UTC")
	o.proxyAlertEvery = 5 * time.Millisecond
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneLines(t, r); len(got) != 1 {
		t.Fatalf("the first start: %d lines", len(got))
	}
	pruneLog(t, r)
	testkit.Eventually(t, "the loop to tell the line again", func() bool { return len(zoneLines(t, r)) == 1 })
}

// A settle whose record cannot be stored is 500 and settles nothing, for the
// time zone's warning.
func TestZoneAlertSettleNeedsItsRecord(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	r := startServer(t, withOptions(zoneOptions(t, dir, "UTC")), withLog(nil), quiet())
	got := zoneLines(t, r)
	lift := triggersOn(t, dir, store.TimeZoneToldKey)
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 500 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if len(zoneAlerts(t, r, "secret")) != 1 {
		t.Error("the refused settle closed it")
	}
	lift()
	if code, text := settleAlert(t, r.ts, "secret", got[0].ID); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
}
