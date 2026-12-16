// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// After a new key (store.NewKey) a backup the box signed before is still
// this box's, and users and sign-in are refused from it, whether the
// backup holds the old key file or the file kept beside is named: a
// replaced key does not come back.
func TestNewKeyRefusesTheReplacedKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, err := GenerateKey(KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	k.Recipient.Label = "safe"
	keyFile := k.File(time.Now())

	dir := t.TempDir()
	st := storekit.Open(t, dir)
	if _, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	with, _ := write(t, st, Inputs{KeyInBackups: true}, k.Recipient)
	without, _ := write(t, st, Inputs{}, k.Recipient)
	st.Close()

	alone, err := store.OpenAlone(dir, store.Options{Version: "v0.0.0-test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(ctx); err != nil {
		t.Fatal(err)
	}
	alone.Close()
	st = storekit.Open(t, dir)

	for _, path := range []string{with, without} {
		_, sig, err := readFile(t, path)
		if err != nil {
			t.Fatal(err)
		}
		if sig.Verdict(st.NodeKeys()...) != ThisBox {
			t.Errorf("%s, signed before the new key, is not this box's", path)
		}
	}

	retired, err := os.ReadFile(store.IdentityKeyPath(dir) + ".retired")
	if err != nil {
		t.Fatal(err)
	}
	side := newRestoreSide(t)
	cat := &Catalogue{Store: st, EnvFile: side.env, Version: "v0.0.0-test", Location: time.UTC, Log: slog.New(slog.DiscardHandler)}
	for _, o := range []RestoreOptions{
		{File: with, Key: keyFile, Scopes: []string{ScopeUsers}},
		{File: without, Key: keyFile, Scopes: []string{ScopeUsers}, IdentityKey: retired},
	} {
		p, err := cat.Plan(ctx, o)
		if err != nil || !errors.Is(p.RefusedBy, store.ErrKeyReplaced) {
			t.Errorf("plan: %v %v, refused %q", p.RefusedBy, err, p.Refused)
		}
		if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrKeyReplaced) {
			t.Errorf("restore: %v", err)
		}
	}
	// the other scopes come back from it, sealed with the box's key
	if _, err := cat.Restore(ctx, RestoreOptions{File: with, Key: keyFile, Scopes: []string{ScopeSettings}, NoBackupFirst: true}); err != nil {
		t.Errorf("settings: %v", err)
	}
}
