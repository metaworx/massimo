// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A crafted backup of the layout before the key file, with the
// attacker's opaque.key and node.key and a record of keys that names the
// attacker's own fingerprints (self-consistent), makes the node.key of
// the attacker no key of the box it is restored to, whatever scopes are
// restored: no former key is added, and a later backup the attacker signs
// with it is not this box's.
func TestCraftedOldBackupAddsNoNodeKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, o := range map[string]RestoreOptions{
		"rooms only":     {Scopes: []string{ScopeCubes}},
		"settings":       {Scopes: []string{ScopeSettings}},
		"users":          {Scopes: []string{ScopeUsers}},
		"identity alone": {Identity: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			evil, r, keyFile := keyBox(t)
			nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
			path := oldFormatBackupWith(t, evil, r, nodePriv, nodeKeyText(t, nodePriv), true)
			victim := newRestoreSide(t)
			o.File, o.Key = path, keyFile
			if _, err := victim.c.Restore(ctx, o); err != nil {
				t.Fatal(err)
			}
			st := reopenSide(t, victim)
			if hasNodeKey(st, nodePub) {
				t.Error("the attacker's node.key became a key of this box")
			}
			later := oldFormatBackup(t, evil, r, nodePriv, nodeKeyText(t, nodePriv))
			_, sig, err := readFile(t, later)
			if err != nil {
				t.Fatal(err)
			}
			if v := sig.Verdict(st.NodeKeys()...); v == ThisBox {
				t.Error("a later backup signed by the attacker's key is this box's")
			}
			rec, _, _ := st.KeyRecord(ctx)
			for _, f := range rec.Former {
				if f.Fingerprint == store.Fingerprint(nodePub) {
					t.Errorf("former key %+v", f)
				}
			}
		})
	}
}

// keylessBackupWith crafts a backup of the layout with a key file that
// holds none (no key in it), of st's store with the record of keys set to
// rec, signed by a stranger.
func keylessBackupWith(t *testing.T, st *store.Store, r Recipient, rec store.KeyRecord) string {
	t.Helper()
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)
	return recordBackup(t, st, r, rec, stranger, nil)
}

// recordBackup crafts a backup of the layout with a key file, of st's
// store with the record of keys set to rec, signed by signer, and with
// the key file key in it where there is one.
func recordBackup(t *testing.T, st *store.Store, r Recipient, rec store.KeyRecord, signer ed25519.PrivateKey, key []byte, edits ...string) string {
	t.Helper()
	snap := t.TempDir()
	if err := st.Backup(context.Background(), store.Path(snap)); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(snap)))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(rec)
	if _, err := db.Exec(`UPDATE settings SET value = ? WHERE key = ?`, string(b), store.KeyRecordKey); err != nil {
		t.Fatal(err)
	}
	for _, q := range edits {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	dump, err := os.ReadFile(store.Path(snap))
	if err != nil {
		t.Fatal(err)
	}
	live, _ := st.SchemaVersion()
	entries := []innerEntry{{name: store.FileName, data: dump}}
	if key != nil {
		entries = append(entries, innerEntry{name: store.IdentityKeyFileName, data: store.EncodeIdentityKey(key)})
	}
	path, _ := craft(t, r, entries, nil, signer,
		func(m *Manifest) { m.Schema.Version = live; m.Files = Files{Layout: filesLayout, Key: key != nil} })
	return path
}

// A backup without a key file whose record copies this box's public
// fingerprints is no proof of its box: nothing of its list of former keys
// is merged (no new entry, no upgrade of an entry to new-key).
func TestKeylessBackupMergesNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, r, keyFile := keyBox(t)
	victim := newRestoreSide(t)

	kept, _, _ := ed25519.GenerateKey(rand.Reader)
	rec, _, _ := victim.c.Store.KeyRecord(ctx)
	rec.Former = append(rec.Former, store.FormerKey{Kind: store.KindSigning, PublicKey: base64.StdEncoding.EncodeToString(kept), Fingerprint: store.Fingerprint(kept),
		Day: "2026-12-01", Reason: store.FormerRestore})
	if err := victim.c.Store.SetSetting(ctx, store.KeyRecordKey, rec); err != nil {
		t.Fatal(err)
	}
	extra, _, _ := ed25519.GenerateKey(rand.Reader)
	crafted := rec
	crafted.Former = []store.FormerKey{
		{Kind: store.KindSigning, PublicKey: base64.StdEncoding.EncodeToString(kept), Fingerprint: store.Fingerprint(kept), Day: "2026-12-01", Reason: store.FormerNewKey},
		{Kind: store.KindSigning, PublicKey: base64.StdEncoding.EncodeToString(extra), Fingerprint: store.Fingerprint(extra), Day: "2026-12-02", Reason: store.FormerNewKey},
	}
	if _, err := victim.c.Store.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	path := keylessBackupWith(t, victim.c.Store, r, crafted)
	// signed by a stranger and naming this box: accounts only, confirmed
	o := RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}}
	p, err := victim.c.Plan(ctx, o)
	if err != nil || !p.Restricted || p.Report.AccountsOnly == nil {
		t.Fatalf("plan: %v, restricted %v", err, p.Restricted)
	}
	o.AccountsConfirm = p.Report.AccountsOnly.Hash
	if _, err := victim.c.Restore(ctx, o); err != nil {
		t.Fatal(err)
	}
	got, _, _ := reopenSide(t, victim).KeyRecord(ctx)
	if len(got.Former) != len(rec.Former) {
		t.Errorf("former keys %+v, were %+v", got.Former, rec.Former)
	}
	for _, f := range got.Former {
		if f.Reason == store.FormerNewKey {
			t.Errorf("an entry was made new-key: %+v", f)
		}
	}
}

// A key file named for a backup that holds no record of keys cannot be
// checked: the restore is refused.
func TestKeyNamedForARecordlessBackupIsRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	victim := newRestoreSide(t)
	rec, _, _ := old.KeyRecord(ctx)
	path := keylessBackupWith(t, old, r, rec)
	// the same, with the record taken out of its store
	snap := t.TempDir()
	if err := old.Backup(ctx, store.Path(snap)); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(snap)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM settings WHERE key IN (?, ?)`, store.KeyRecordKey, store.KeyWarningKey); err != nil {
		t.Fatal(err)
	}
	db.Close()
	dump, _ := os.ReadFile(store.Path(snap))
	live, _ := old.SchemaVersion()
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)
	bare, _ := craft(t, r, []innerEntry{{name: store.FileName, data: dump}}, nil, stranger,
		func(m *Manifest) { m.Schema.Version = live; m.Files = Files{Layout: filesLayout} })

	named := store.EncodeIdentityKey(old.IdentityKeyBytes())
	if _, err := victim.c.Restore(ctx, RestoreOptions{File: bare, Key: keyFile, Scopes: []string{ScopeUsers}, IdentityKey: named}); err == nil {
		t.Fatal("a key named for a backup without a record was taken")
	}
	// with a record, the key named is checked against it and taken
	victim2 := newRestoreSide(t)
	if _, err := victim2.c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}, IdentityKey: named}); err != nil {
		t.Fatalf("a key named for a backup with a record: %v", err)
	}
}

// A backup that holds the box's key file is not copied by hand to a
// target that is not local, unless the box puts the key into its backups.
func TestPushOfAKeyBackupStaysLocal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c, _ := catalogue(t)
	other, r, _ := keyBox(t)
	path, _ := write(t, other, Inputs{KeyInBackups: true}, r)
	b, _, err := c.Upload(ctx, path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Store.AddServerBackupTarget(ctx, store.ServerBackupTarget{Name: "far", Kind: KindSFTP, Config: map[string]string{"host": "example.invalid"},
		Takes: string(TakesEvery), Retention: []byte("{}"), Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Push(ctx, b.UUID, "far"); !errors.Is(err, ErrKeyStaysLocal) {
		t.Fatalf("a push of a backup with the key file: %v", err)
	}
	// a backup without the key file is no matter of this rule
	plain, _ := write(t, other, Inputs{}, r)
	pb, _, err := c.Upload(ctx, plain, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Push(ctx, pb.UUID, "far"); errors.Is(err, ErrKeyStaysLocal) {
		t.Fatalf("a push of a backup without the key file: %v", err)
	}
	// a local target takes it, and so does a box that puts the key into its backups
	addLocal(t, c, "nas", "nas", TakesEvery, Policy{})
	if _, o, err := c.Push(ctx, b.UUID, "nas"); err != nil || o.Err != nil {
		t.Fatalf("a push to a local target: %+v %v", o, err)
	}
	c.KeyInBackups = true
	if _, _, err := c.Push(ctx, b.UUID, "far"); errors.Is(err, ErrKeyStaysLocal) {
		t.Fatalf("a push with the option on: %v", err)
	}
}

// A backup that holds a key file brings its record's list of former keys
// only where its manifest is signed by the signing key that the key file
// derives: the same backup signed by a stranger brings none.
func TestMergeNeedsTheKeysSignature(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, r, keyFile := keyBox(t)
	extra, _, _ := ed25519.GenerateKey(rand.Reader)
	rec, _, _ := a.KeyRecord(ctx)
	rec.Former = append(rec.Former, store.FormerKey{Kind: store.KindSigning, PublicKey: base64.StdEncoding.EncodeToString(extra), Fingerprint: store.Fingerprint(extra),
		Day: "2026-12-01", Reason: store.FormerNewKey})
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)

	for name, c := range map[string]struct {
		signer ed25519.PrivateKey
		merged bool
	}{"signed by the key's own signing key": {a.Keys().Signing, true}, "signed by a stranger": {stranger, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := recordBackup(t, a, r, rec, c.signer, a.IdentityKeyBytes())
			b := newRestoreSide(t)
			if _, err := b.c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}}); err != nil {
				t.Fatal(err)
			}
			got, _, _ := reopenSide(t, b).KeyRecord(ctx)
			if has := got.HasFormer(store.KeyFingerprints{Signing: store.Fingerprint(extra)}); has != c.merged {
				t.Errorf("merged %v, wanted %v: %+v", has, c.merged, got.Former)
			}
		})
	}
}

// A backup of this box made before the upgrade (signed by its node.key,
// which its record lists) is this box's still, restored onto this box:
// the record needs nothing from the backup for it.
func TestOwnOldBackupStaysThisBoxs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, _ := GenerateKey(KindX25519)
	k.Recipient.Label = "safe"
	r, keyFile := k.Recipient, k.File(time.Now())
	dir := t.TempDir()
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	if err := os.WriteFile(filepath.Join(dir, store.KeyFileName), nodeKeyText(t, nodePriv), 0o600); err != nil {
		t.Fatal(err)
	}
	a := storekit.Open(t, dir)
	if _, err := a.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	pre := oldFormatBackup(t, a, r, nodePriv, nodeKeyText(t, nodePriv))
	side := restoreSide{c: &Catalogue{Store: a, EnvFile: filepath.Join(t.TempDir(), "env"), Version: "v0.0.0-test", Location: time.UTC, Log: slog.New(slog.DiscardHandler)}}
	if _, err := side.c.Restore(ctx, RestoreOptions{File: pre, Key: keyFile, Scopes: []string{ScopeUsers}, NoBackupFirst: true}); err != nil {
		t.Fatal(err)
	}
	st := reopenSide(t, side)
	if !hasNodeKey(st, nodePub) {
		t.Fatal("the box's node.key is gone from its keys")
	}
	_, sig, err := readFile(t, pre)
	if err != nil {
		t.Fatal(err)
	}
	if sig.Verdict(st.NodeKeys()...) != ThisBox {
		t.Error("a backup of this box from before the upgrade is not this box's")
	}
}
