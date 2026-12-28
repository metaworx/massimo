// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// The setting's accessors: the key opens a session for its user alone
// while the mode is on; a new key and the mode's end both end them.
func TestMaintenance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOwner}, "anna's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := s.Maintenance(ctx); err != nil || m.On {
		t.Fatalf("at first: %+v %v", m, err)
	}
	enter := func(key string) (Token, error) {
		tok, _, err := s.EnterMaintenance(ctx, HashToken(key), "test", time.Now().Add(time.Hour))
		return tok, err
	}
	live := func(tok Token) bool {
		t.Helper()
		_, ok, err := s.TokenAlive(ctx, tok.ID)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if _, err := enter("one"); !errors.Is(err, ErrMaintenanceKey) {
		t.Fatalf("enter while off: %v", err)
	}
	since := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, err := s.SetMaintenance(ctx, Maintenance{Since: since, By: "cli", User: anna.UUID, KeyHash: HashToken("one")}); err != nil {
		t.Fatal(err)
	}
	if _, err := enter("two"); !errors.Is(err, ErrMaintenanceKey) {
		t.Fatalf("a wrong key: %v", err)
	}
	first, err := enter("one")
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.Maintenance(ctx)
	if err != nil || !m.Opened(first) {
		t.Fatalf("not noted: %+v %v", m, err)
	}
	other, _, err := s.AddToken(ctx, anna.ID, TokenSession, "other", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, done, err := s.ClearMaintenanceBy(ctx, other); err != nil || done {
		t.Fatalf("off by another session: %v %v", done, err)
	}
	ended, err := s.SetMaintenance(ctx, Maintenance{Since: time.Now(), By: "cli", User: anna.UUID, KeyHash: HashToken("two")})
	if err != nil || ended != 1 || live(first) {
		t.Fatalf("a new key: %d %v %v", ended, live(first), err)
	}
	if m, err = s.Maintenance(ctx); err != nil || !m.Since.Equal(since) || len(m.Sessions) != 0 {
		t.Fatalf("after a new key: %+v %v", m, err)
	}
	second, err := enter("two")
	if err != nil {
		t.Fatal(err)
	}
	was, ended, err := s.ClearMaintenance(ctx)
	if err != nil || !was.On || ended != 1 || live(second) || !live(other) {
		t.Fatalf("off: %+v %d %v", was, ended, err)
	}
	if was, _, err := s.ClearMaintenance(ctx); err != nil || was.On {
		t.Fatalf("off twice: %+v %v", was, err)
	}
	// a value that does not parse fails closed, and off removes it
	if err := s.SetSetting(ctx, MaintenanceKey, "nonsense"); err != nil {
		t.Fatal(err)
	}
	if m, err := s.Maintenance(ctx); err == nil || !m.On {
		t.Fatalf("a setting that does not parse: %+v %v", m, err)
	}
	if _, _, err := s.ClearMaintenance(ctx); err != nil {
		t.Fatal(err)
	}
	if m, err := s.Maintenance(ctx); err != nil || m.On {
		t.Fatalf("after off: %+v %v", m, err)
	}
}

// Only an object is a mode: {} is off, and any other value, null among
// them, is on.
func TestMaintenanceValue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	for _, c := range []struct {
		value string
		on    bool
	}{{`{}`, false}, {`null`, true}, {` null `, true}, {`[]`, true}, {`"on"`, true}, {`false`, true}, {`{`, true}, {`garbage`, true}, {``, true}} {
		if err := s.SetSetting(ctx, MaintenanceKey, false); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE settings SET value = ? WHERE key = ?`, c.value, MaintenanceKey); err != nil {
			t.Fatal(err)
		}
		m, err := s.Maintenance(ctx)
		if m.On != c.on || (err != nil) != c.on {
			t.Errorf("%q: on %v %v, want %v", c.value, m.On, err, c.on)
		}
		// as a transaction reads it
		was, _, err := s.ClearMaintenance(ctx)
		if err != nil || was.On != c.on {
			t.Errorf("%q, off: %v %v, want %v", c.value, was.On, err, c.on)
		}
	}
}

// The page's switch turns the mode on where it is off alone: a mode that
// is on keeps its key, and a setting that does not parse counts as on.
func TestSwitchMaintenanceOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	if err := s.SwitchMaintenanceOn(ctx, Maintenance{By: "anna", KeyHash: HashToken("the first"), Sessions: []string{"stray"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SwitchMaintenanceOn(ctx, Maintenance{By: "bert", KeyHash: HashToken("the second")}); !errors.Is(err, ErrMaintenanceOn) {
		t.Errorf("on while on: %v", err)
	}
	m, err := s.Maintenance(ctx)
	if err != nil || !m.On || m.By != "anna" || m.KeyHash != HashToken("the first") || len(m.Sessions) != 0 {
		t.Errorf("the mode: %+v %v", m, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE settings SET value = 'garbage' WHERE key = ?`, MaintenanceKey); err != nil {
		t.Fatal(err)
	}
	if err := s.SwitchMaintenanceOn(ctx, Maintenance{By: "bert"}); !errors.Is(err, ErrMaintenanceOn) {
		t.Errorf("on over a value that does not parse: %v", err)
	}
}

// No restore switches the mode on or off.
func TestRestoreLeavesMaintenance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	without := backupDir(t, a.s)
	if _, err := a.s.SetMaintenance(ctx, Maintenance{By: "cli", KeyHash: HashToken("the backup's")}); err != nil {
		t.Fatal(err)
	}
	with := backupDir(t, a.s)
	for _, c := range []struct {
		from string
		on   bool
	}{{with, false}, {without, true}, {with, true}} {
		s := open(t, t.TempDir())
		if c.on {
			if _, err := s.SetMaintenance(ctx, Maintenance{By: "cli", KeyHash: HashToken("the box's")}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: c.from}); err != nil {
			t.Fatal(err)
		}
		m, err := s.Maintenance(ctx)
		if err != nil || m.On != c.on || c.on && m.KeyHash != HashToken("the box's") {
			t.Errorf("on %v: %+v %v", c.on, m, err)
		}
	}
}
