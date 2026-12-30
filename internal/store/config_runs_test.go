// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
	"time"
)

// A restore of the Cubes leaves a settings run going: its rows stay, its
// command, which the backup has not, is cleared, and nothing dangles.
func TestRestoreKeepsAConfigRun(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := a.s
	from := backupDir(t, s)
	c, err := s.AddCommand(ctx, Command{CubeID: a.cubes[0].ID, Action: "config.run", State: StateSent})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := s.ReplaceConfigRun(ctx, ConfigRun{UUID: "run", CubeID: a.cubes[0].ID, Kind: "send", State: ConfigRunWaiting,
		Command: c.UUID, RealUserID: 7, Started: now, Alive: now, Values: []ConfigRunValue{{Room: 1, Device: "0a0101", Field: "eco_temp", State: "waiting"}}}); err != nil {
		t.Fatal(err)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{"KEQ0000000"}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	run, ok, err := s.ConfigRunOf(ctx, a.cubes[0].ID)
	if err != nil || !ok || !run.Live() || len(run.Values) != 1 {
		t.Errorf("run %v %v %+v", ok, err, run)
	}
	if run.RealUserID != 7 {
		t.Errorf("the starter lost over a restore of the Cubes: %+v", run)
	}
	var fk int
	if err := s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
}

// Migration 0301 is additive: a binary for 202 or later reads the file,
// and the down part takes only the runs.
func TestConfigRunsMigrationAdditive(t *testing.T) {
	t.Parallel()
	dir := additiveMigration(t, 300, 301, "0301_config_runs", nil, nil, 202)
	open(t, dir)
}

// Migration 0304 is additive: a binary for 303 reads the file, and the
// down part takes only the restores.
func TestConfigRunStepsMigrationAdditive(t *testing.T) {
	t.Parallel()
	dir := additiveMigration(t, 303, 304, "0304_config_run_steps", nil, nil)
	open(t, dir)
}

// A durable write is synced at its commit, and the store goes back to its
// usual setting after it.
func TestConfigRunTxDurable(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	mode := func(q interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}) (n int) {
		t.Helper()
		if err := q.QueryRowContext(ctx, `PRAGMA synchronous`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for durable, want := range map[bool]int{true: 2, false: 1} {
		var within int
		if err := s.configRunTx(ctx, durable, func(tx *sql.Tx) error { within = mode(tx); return nil }); err != nil {
			t.Fatal(err)
		}
		if within != want || mode(s.db) != 1 {
			t.Errorf("durable %v: %d within, %d after", durable, within, mode(s.db))
		}
	}
}

// A run that is over is set live again with its values, as a retry does.
func TestReplaceConfigRunRevives(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := s.ReplaceConfigRun(ctx, ConfigRun{UUID: "run", CubeID: c.ID, Kind: "send", State: "done", Started: now, Ended: now, Alive: now,
		Values: []ConfigRunValue{{Room: 1, Device: "0a0101", Field: "eco_temp", State: "failed", Attempts: 1}}}); err != nil {
		t.Fatal(err)
	}
	run, ok, err := s.ConfigRunOf(ctx, c.ID)
	if err != nil || !ok || run.Live() {
		t.Fatalf("%v %v %+v", ok, err, run)
	}
	run.State, run.Ended, run.Values[0].State, run.Values[0].Force = ConfigRunWaiting, time.Time{}, "waiting", true
	if _, err := s.ReplaceConfigRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.ConfigRunOf(ctx, c.ID)
	if err != nil || !ok || !got.Live() || got.UUID != "run" || !got.Ended.IsZero() || !got.Values[0].Force || got.Values[0].Attempts != 1 {
		t.Errorf("%v %v %+v", ok, err, got)
	}
}

// A run set live again has a row identifier never given out before, so a
// late write of the row before does not reach it.
func TestReplaceConfigRunNewRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	r := ConfigRun{UUID: "run", CubeID: c.ID, Kind: "send", State: "done", Started: now, Ended: now, Alive: now,
		Values: []ConfigRunValue{{Room: 1, Device: "0a0101", Field: "eco_temp", State: "unconfirmed"}}}
	before, err := s.ReplaceConfigRun(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	r.State, r.Ended, r.Values[0].State = ConfigRunWaiting, time.Time{}, "waiting"
	if after, err := s.ReplaceConfigRun(ctx, r); err != nil || after == before {
		t.Fatalf("row %d after %d, %v", after, before, err)
	}
	if err := s.UpdateConfigRun(ctx, before, ConfigRunUpdate{UUID: "run", State: "done", Alive: now, Values: []ConfigRunValue{{State: "confirmed"}}}); err != nil {
		t.Fatal(err)
	}
	got, _, err := s.ConfigRunOf(ctx, c.ID)
	if err != nil || !got.Live() || got.Values[0].State != "waiting" {
		t.Errorf("%v %+v", err, got)
	}
}

// A restore of users or integrations ends a live run, whose starter's ids
// may be somebody else's after it; other scopes leave it.
func TestRestoreScopesAndAConfigRun(t *testing.T) {
	t.Parallel()
	for _, scope := range RestoreScopes {
		if scope == ScopeIdentity {
			continue // the node's and tenant's ids alone
		}
		t.Run(scope, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			b := newRestoreBox(t)
			s := b.s
			from := backupDir(t, s)
			now := time.Now()
			if _, err := s.ReplaceConfigRun(ctx, ConfigRun{UUID: "run", CubeID: b.cubes[0].ID, Kind: "send", State: ConfigRunWaiting, Started: now, Alive: now}); err != nil {
				t.Fatal(err)
			}
			if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{scope}, Source: from, TakeKey: true}); err != nil {
				t.Fatalf("%v %+v", err, rep)
			}
			run, ok, err := s.ConfigRunOf(ctx, b.cubes[0].ID)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			ends := scope == ScopeUsers || scope == ScopeIntegrations
			if ends && (run.Live() || run.State != "interrupted" || run.Why != "starter" || run.Ended.IsZero()) || !ends && !run.Live() {
				t.Errorf("run %s %s, ended %v", run.State, run.Why, run.Ended)
			}
		})
	}
}

// A Cube's restore keeps its backup and steps, and a restore of the store's
// users leaves it going, nobody's any more.
func TestRestoreScopesAndACubesRestore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newRestoreBox(t)
	s := b.s
	from := backupDir(t, s)
	now := time.Now()
	kept := &ConfigRunRestore{Backup: []byte(`{"version":1}`), Options: []byte(`{}`), Hash: "h", Plan: "p", RadioCommands: 3, BeforeBackupID: 7}
	step := ConfigRunStep{Pos: 0, Kind: "move", Device: "0a0101", Room: 2, Text: "move", State: "waiting", Data: []byte(`{"key":"k"}`)}
	id, err := s.ReplaceConfigRun(ctx, ConfigRun{UUID: "run", CubeID: b.cubes[0].ID, Kind: "restore", State: ConfigRunWaiting, Started: now, Alive: now,
		Restore: kept, Steps: []ConfigRunStep{step}})
	if err != nil {
		t.Fatal(err)
	}
	step.State, step.Why, step.Attempts = "failed", "slots", 1
	if err := s.UpdateConfigRun(ctx, id, ConfigRunUpdate{UUID: "run", State: ConfigRunRunning, Alive: now, Steps: []ConfigRunStep{step}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	run, ok, err := s.ConfigRunOf(ctx, b.cubes[0].ID)
	if err != nil || !ok || !run.Live() || run.UserID != 0 || run.TokenID != 0 {
		t.Fatalf("%v %v %+v", ok, err, run)
	}
	if !reflect.DeepEqual(run.Restore, kept) || len(run.Steps) != 1 || !reflect.DeepEqual(run.Steps[0], step) {
		t.Errorf("%+v %+v", run.Restore, run.Steps)
	}
}
