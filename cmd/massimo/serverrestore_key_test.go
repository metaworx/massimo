// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A backup made without the option that puts the key file into the
// backups restores users and sign-in onto a new box with -identity-key
// naming the old box's key file, and is refused without it, its plan
// saying what the box's keys are afterwards; a text that is no key file
// is refused before anything is read.
func TestStoreRestoreNamesTheKeyFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := storekit.Open(t, "")
	if _, err := old.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "old-box.zip")
	if _, err := serverbackup.Write(ctx, serverbackup.Inputs{Store: old, Trigger: serverbackup.TriggerManual, Version: "test"}, []serverbackup.Recipient{k.Recipient}, file); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	named := filepath.Join(t.TempDir(), "identity.key")
	os.WriteFile(named, store.EncodeIdentityKey(old.IdentityKeyBytes()), 0o600)
	notAKey := filepath.Join(t.TempDir(), "other.txt")
	os.WriteFile(notAKey, []byte("not a key file\n"), 0o600)

	restore := func(dir string, a restoreArgs) (string, error) {
		var out, notes bytes.Buffer
		c := &backupCLI{dir: dir, out: &out, notesTo: &notes, log: slog.New(slog.DiscardHandler)}
		a.scopes, a.keyFile = []string{"all"}, keyFile
		err := c.restore(ctx, file, a)
		return out.String() + notes.String(), err
	}
	fresh := t.TempDir()
	storekit.Open(t, fresh).Close()
	before, _ := os.ReadFile(store.IdentityKeyPath(fresh))

	if _, err := restore(fresh, restoreArgs{plan: true}); err != nil {
		t.Fatalf("plan without: %v", err)
	}
	var plan bytes.Buffer
	c := &backupCLI{dir: fresh, out: &plan, notesTo: &bytes.Buffer{}, log: slog.New(slog.DiscardHandler)}
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"all"}, keyFile: keyFile, plan: true}); err != nil || !strings.Contains(plan.String(), "refused: ") || !strings.Contains(plan.String(), "no key file") {
		t.Fatalf("the plan without the key file: %v\n%s", err, plan.String())
	}
	if _, err := restore(fresh, restoreArgs{}); err == nil || !strings.Contains(err.Error(), "identity.key") {
		t.Fatalf("without the key file: %v", err)
	}
	if after, _ := os.ReadFile(store.IdentityKeyPath(fresh)); !bytes.Equal(after, before) {
		t.Error("a refused restore changed the key file")
	}
	if _, err := restore(fresh, restoreArgs{identityKeyFile: notAKey}); err == nil || !strings.Contains(err.Error(), "-identity-key") {
		t.Errorf("a text that is no key file: %v", err)
	}
	if _, err := restore(fresh, restoreArgs{identityKeyFile: filepath.Join(t.TempDir(), "gone")}); err == nil || !strings.Contains(err.Error(), "-identity-key") {
		t.Errorf("a file that is not there: %v", err)
	}

	plan.Reset()
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"all"}, keyFile: keyFile, identityKeyFile: named, plan: true}); err != nil ||
		!strings.Contains(plan.String(), "key file: from the key file named by -identity-key") || !strings.Contains(plan.String(), "CA key ") {
		t.Fatalf("the plan with the key file: %v\n%s", err, plan.String())
	}
	out, err := restore(fresh, restoreArgs{identityKeyFile: named})
	if err != nil || !strings.Contains(out, "restored settings, users") {
		t.Fatalf("with the key file: %v\n%s", err, out)
	}
	for _, name := range []string{store.IdentityKeyFileName, store.OpaqueKeyFileName} {
		want, _ := os.ReadFile(filepath.Join(old.Dir(), name))
		if got, _ := os.ReadFile(filepath.Join(fresh, name)); !bytes.Equal(got, want) {
			t.Errorf("%s is not the old box's", name)
		}
	}
	st, err := store.Open(fresh, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.CheckPassword(ctx, "olga", "olga's secret"); err != nil {
		t.Errorf("olga: %v", err)
	}
}
