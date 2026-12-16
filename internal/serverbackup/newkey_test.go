// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// After a new key (store.NewKey) a backup the box signed before is still
// this box's, and gives back no key, whether the backup holds the old key
// file or the file kept beside is named: a replaced key does not come
// back, and users come back as accounts only, once confirmed.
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
		if err != nil || p.RefusedBy != nil || !p.Restricted || p.Keys.Taken || len(p.Files) != 0 {
			t.Errorf("plan: %v %v, refused %q, restricted %v, keys %+v", p.RefusedBy, err, p.Refused, p.Restricted, p.Keys)
		}
		if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsUnconfirmed) {
			t.Errorf("restore: %v", err)
		}
	}
	// the other scopes come back from it, sealed with the box's key; the
	// latch that the box had a way in stays, which the backup lacks, and
	// one that says it had none changes nothing
	if _, err := cat.Restore(ctx, RestoreOptions{File: with, Key: keyFile, Scopes: []string{ScopeSettings}, NoBackupFirst: true}); err != nil {
		t.Errorf("settings: %v", err)
	}
	if ever, err := st.WayInEver(ctx); err != nil || !ever {
		t.Errorf("the box forgot that it had a way in: %v %v", ever, err)
	}
	if err := st.SetSetting(ctx, store.WayInKey, false); err != nil {
		t.Fatal(err)
	}
	denies, _ := write(t, st, Inputs{}, k.Recipient)
	if err := st.NoteWayIn(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := cat.Restore(ctx, RestoreOptions{File: denies, Key: keyFile, Scopes: []string{ScopeSettings}, NoBackupFirst: true}); err != nil {
		t.Errorf("settings: %v", err)
	}
	if ever, err := st.WayInEver(ctx); err != nil || !ever {
		t.Errorf("a backup took the way in away: %v %v", ever, err)
	}
}

// A backup the thief makes and signs with a key that the new key replaced,
// the old signing key or the node.key of the build before, is taken for
// this box's and holds no key file, a record that names the box's keys as
// they are now, and a user whose password the thief knows: once confirmed
// it gives back the account without the password; its other scopes
// restore.
func TestNewKeyTakesNoPasswordFromABackupSignedByAReplacedKey(t *testing.T) {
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
	oldKey := st.IdentityKeyBytes()
	st.Close()
	_, nodePriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.KeyPath(dir), nodeKeyText(t, nodePriv), 0o600); err != nil {
		t.Fatal(err)
	}
	alone, err := store.OpenAlone(dir, store.Options{Version: "v0.0.0-test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(ctx); err != nil {
		t.Fatal(err)
	}
	alone.Close()
	st = storekit.Open(t, dir)

	oldSign, err := store.DeriveSigningKey(oldKey)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := st.KeyRecord(ctx)
	if err != nil {
		t.Fatal(err)
	}
	side := newRestoreSide(t)
	cat := &Catalogue{Store: st, EnvFile: side.env, Version: "v0.0.0-test", Location: time.UTC, Log: slog.New(slog.DiscardHandler)}
	for name, signer := range map[string]ed25519.PrivateKey{"mallory": oldSign, "trudy": nodePriv} {
		if _, err := st.AddUser(ctx, store.User{Name: name, Role: store.RoleOwner}, name+"'s secret", 0); err != nil {
			t.Fatal(err)
		}
		forged := recordBackup(t, st, k.Recipient, rec, signer, nil)
		if err := st.DeleteUser(ctx, name, 0); err != nil {
			t.Fatal(err)
		}
		_, sig, err := readFile(t, forged)
		if err != nil {
			t.Fatal(err)
		}
		if sig.Verdict(st.NodeKeys()...) != ThisBox {
			t.Errorf("%s: the forged backup is not taken for this box's", name)
		}
		o := RestoreOptions{File: forged, Key: keyFile, Scopes: []string{ScopeUsers}, NoBackupFirst: true}
		p, err := cat.Plan(ctx, o)
		if err != nil || p.RefusedBy != nil || !p.Restricted || p.Report.AccountsOnly == nil {
			t.Fatalf("%s: plan: %v %v, restricted %v", name, p.RefusedBy, err, p.Restricted)
		}
		if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsUnconfirmed) {
			t.Errorf("%s: restore: %v", name, err)
		}
		o.AccountsConfirm = p.Report.AccountsOnly.Hash
		if _, err := cat.Restore(ctx, o); err != nil {
			t.Errorf("%s: restore, confirmed: %v", name, err)
		}
		if _, ok, err := st.User(ctx, name); err != nil || !ok {
			t.Errorf("%s: the account: %v %v", name, ok, err)
		}
		if err := st.CheckPassword(ctx, name, name+"'s secret"); err == nil {
			t.Errorf("%s signs in from a forged backup", name)
		}
		o.Scopes = []string{ScopeSettings}
		if _, err := cat.Restore(ctx, o); err != nil {
			t.Errorf("%s: settings: %v", name, err)
		}
	}
}
