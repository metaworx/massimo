// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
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
		Command: c.UUID, Started: now, Alive: now, Values: []ConfigRunValue{{Room: 1, Device: "0a0101", Field: "eco_temp", State: "waiting"}}}); err != nil {
		t.Fatal(err)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{"KEQ0000000"}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	run, ok, err := s.ConfigRunOf(ctx, a.cubes[0].ID)
	if err != nil || !ok || !run.Live() || len(run.Values) != 1 {
		t.Errorf("run %v %v %+v", ok, err, run)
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
	dir := additiveMigration(t, 300, 301, "0301_config_runs", nil, 202)
	open(t, dir)
}
