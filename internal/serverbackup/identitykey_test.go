// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// keyBox is a box with a user and a provider's secret, which only its
// key file opens, and a recipient key: the old box of these tests.
func keyBox(t *testing.T) (*store.Store, Recipient, []byte) {
	t.Helper()
	st := testStore(t)
	ctx := context.Background()
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", ClientSecret: "provider secret", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	k, err := GenerateKey(KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	k.Recipient.Label = "safe"
	return st, k.Recipient, k.File(time.Now())
}

// reopenSide closes the side's store and opens it again, as the restart
// after a restore does.
func reopenSide(t *testing.T, side restoreSide) *store.Store {
	t.Helper()
	dir := side.c.Store.Dir()
	side.c.Store.Close()
	st, err := store.Open(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// opensWithKey says whether the store's own key opens the old box's
// sealed secret and its user's password.
func opensWithKey(t *testing.T, st *store.Store) bool {
	t.Helper()
	ctx := context.Background()
	p, ok, err := st.Provider(ctx, "cloud")
	if err != nil || !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		return false
	}
	return st.CheckPassword(ctx, "olga", "olga's secret") == nil
}

// A backup made by the build before this one holds opaque.key and
// node.key and no identity.key and no record of keys: users and sign-in
// restore from its opaque.key, the box's keys become the old box's, the
// node.key's public half is a former signing key of the box it is of, and
// a restore of the identity alone takes the node id and no key.
func TestRestoreBackupOfTheBuildBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	snap := t.TempDir()
	if err := old.Backup(ctx, store.Path(snap)); err != nil {
		t.Fatal(err)
	}
	// the build before kept no record of keys
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(snap)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM settings WHERE key IN (?, ?)`, store.KeyRecordKey, store.KeyWarningKey); err != nil {
		t.Fatal(err)
	}
	db.Close()
	dump, err := os.ReadFile(store.Path(snap))
	if err != nil {
		t.Fatal(err)
	}
	nodePub, nodePriv, _ := ed25519.GenerateKey(rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(nodePriv)
	nodeText := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	live, _ := old.SchemaVersion()
	path, _ := craft(t, r, []innerEntry{{name: store.FileName, data: dump}, {name: store.OpaqueKeyFileName, data: store.EncodeOpaqueKey(old.IdentityKeyBytes())},
		{name: store.KeyFileName, data: nodeText}}, nil, nodePriv, func(m *Manifest) { m.Schema.Version = live })

	side := newRestoreSide(t)
	c := side.c
	before := c.Store.NodePublicKey()
	oldFP, _ := old.Keys().Fingerprints()
	o := RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}}
	p, err := c.Plan(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if p.Refused != "" || p.Keys.Source != KeyFromOldBackup || !p.Keys.Taken || !p.Keys.Changes || !p.Keys.Shared || p.Keys.After == nil || *p.Keys.After != oldFP ||
		len(p.Keys.Effects) == 0 {
		t.Fatalf("plan: %q keys %+v", p.Refused, p.Keys)
	}
	if _, err := os.Stat(store.IdentityKeyPath(c.Store.Dir()) + BeforeRestoreSuffix); err == nil {
		t.Fatal("the plan changed the key file")
	}
	res, err := c.Restore(ctx, o)
	if err != nil {
		t.Fatalf("%v %+v", err, res.Report)
	}
	if b, _ := os.ReadFile(store.IdentityKeyPath(c.Store.Dir())); !bytes.Equal(b, store.EncodeIdentityKey(old.IdentityKeyBytes())) {
		t.Error("identity.key is not the old box's")
	}
	if b, _ := os.ReadFile(store.OpaqueKeyPath(c.Store.Dir())); !bytes.Equal(b, store.EncodeOpaqueKey(old.IdentityKeyBytes())) {
		t.Error("opaque.key is not the old box's")
	}
	st := reopenSide(t, side)
	if !opensWithKey(t, st) {
		t.Error("the old box's secret and password do not open")
	}
	rec, ok, _ := st.KeyRecord(ctx)
	if got, _ := st.Keys().Fingerprints(); !ok || got != oldFP || rec.KeyFingerprints != oldFP {
		t.Errorf("the record %+v, keys %+v", rec, got)
	}
	// the keys the box had are former keys, with the reason restore; the
	// node.key of a backup that is not of this box's line is no key of
	// this box (a hostile backup's node.key), and the record lists none
	reasons := map[string]bool{}
	for _, f := range rec.Former {
		reasons[f.Reason+"/"+f.Kind] = true
	}
	if !reasons[store.FormerRestore+"/"+store.KindSigning] || !reasons[store.FormerRestore+"/"+store.KindCA] || reasons[store.FormerNodeKey+"/"+store.KindSigning] {
		t.Errorf("former keys %+v", rec.Former)
	}
	keys := st.NodeKeys()
	if !slices.ContainsFunc(keys, func(k ed25519.PublicKey) bool { return k.Equal(before) }) || slices.ContainsFunc(keys, func(k ed25519.PublicKey) bool { return k.Equal(nodePub) }) {
		t.Errorf("the node keys: the former one missing, or a foreign node.key in (%d)", len(keys))
	}

	// the identity alone: the node id, and no key file
	side2 := newRestoreSide(t)
	idBefore, _ := os.ReadFile(store.IdentityKeyPath(side2.c.Store.Dir()))
	if _, err := side2.c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Identity: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(store.IdentityKeyPath(side2.c.Store.Dir())); !bytes.Equal(b, idBefore) {
		t.Error("the identity took a key file")
	}
	if _, err := os.Stat(store.KeyPath(side2.c.Store.Dir())); err == nil {
		t.Error("the identity made a node.key")
	}
	st2 := reopenSide(t, side2)
	if id, _ := st2.SettingString(ctx, store.NodeIDKey); id != old.NodeID() {
		t.Errorf("the node id %q, the backup's %q", id, old.NodeID())
	}
}

// A backup without a key file, made by a box started without the option,
// restores users and sign-in onto a new box with the key file named, and
// the passwords and secrets open; it is refused without, in the plan and
// in the restore, nothing changed; and a key file that is not the one
// its record names is refused, naming the record.
func TestRestoreNeedsTheKeyFileNamed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	path, _ := write(t, old, Inputs{}, r)
	if m, _, _ := readFile(t, path); m.Files.Key {
		t.Fatal("a backup made without the option holds the key file")
	}
	side := newRestoreSide(t)
	c := side.c
	idBefore, _ := os.ReadFile(store.IdentityKeyPath(c.Store.Dir()))
	o := RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}}

	p, err := c.Plan(ctx, o)
	if err != nil || !errors.Is(p.RefusedBy, ErrNoIdentityKey) || p.Keys.Source != "" || p.Keys.Taken != true {
		t.Fatalf("plan without: %q %v keys %+v", p.Refused, err, p.Keys)
	}
	if res, err := c.Restore(ctx, o); !errors.Is(err, ErrNoIdentityKey) || res.Committed {
		t.Fatalf("restore without: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(store.IdentityKeyPath(c.Store.Dir())); !bytes.Equal(b, idBefore) {
		t.Error("a refused restore changed the key file")
	}
	if _, ok, _ := c.Store.User(ctx, "olga"); ok {
		t.Error("a refused restore changed the store")
	}

	// another box's key file: not the one the record names
	other := store.EncodeIdentityKey(store.NewIdentityKey())
	wrong := o
	wrong.IdentityKey = other
	if _, err := c.Plan(ctx, wrong); !errors.Is(err, store.ErrKeyMismatch) {
		t.Errorf("a key the record does not name: %v", err)
	}
	if _, err := c.Restore(ctx, wrong); !errors.Is(err, store.ErrKeyMismatch) {
		t.Errorf("a restore with a key the record does not name: %v", err)
	}
	// not a key file at all
	bad := o
	bad.IdentityKey = []byte("not a key")
	if _, err := c.Plan(ctx, bad); err == nil {
		t.Error("a text that is no key file was taken")
	}

	// the right one, as opaque.key or identity.key text
	for name, text := range map[string][]byte{"identity.key": store.EncodeIdentityKey(old.IdentityKeyBytes()), "opaque.key": store.EncodeOpaqueKey(old.IdentityKeyBytes())} {
		side := newRestoreSide(t)
		good := o
		good.IdentityKey = text
		p, err := side.c.Plan(ctx, good)
		if err != nil || p.Refused != "" || p.Keys.Source != KeyFromFile || !p.Keys.Changes {
			t.Fatalf("%s: plan %q %v keys %+v", name, p.Refused, err, p.Keys)
		}
		if _, err := side.c.Restore(ctx, good); err != nil {
			t.Fatalf("%s: restore: %v", name, err)
		}
		if st := reopenSide(t, side); !opensWithKey(t, st) {
			t.Errorf("%s: the passwords and secrets do not open", name)
		}
	}
}

// A backup without a key file, made by this box, restores users and
// sign-in with this box's own key file, the one its record names, and
// changes no key; the plan says so.
func TestRestoreWithTheBoxsOwnKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	side := newRestoreSide(t)
	c := side.c
	if _, err := c.Store.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	k, _ := GenerateKey(KindX25519)
	k.Recipient.Label = "safe"
	path, _ := write(t, c.Store, Inputs{}, k.Recipient)
	if _, err := c.Store.AddUser(ctx, store.User{Name: "bob", Role: store.RoleOperator}, "", 0); err != nil {
		t.Fatal(err)
	}
	o := RestoreOptions{File: path, Key: k.File(time.Now()), Scopes: []string{ScopeUsers}}
	p, err := c.Plan(ctx, o)
	if err != nil || p.Refused != "" || p.Keys.Source != KeyFromBox || p.Keys.Changes || p.Keys.Shared || !p.ThisBox {
		t.Fatalf("plan %q %v keys %+v", p.Refused, err, p.Keys)
	}
	before, _ := os.ReadFile(store.IdentityKeyPath(c.Store.Dir()))
	if _, err := c.Restore(ctx, o); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(store.IdentityKeyPath(c.Store.Dir())); !bytes.Equal(after, before) {
		t.Error("the key file changed")
	}
	st := reopenSide(t, side)
	if _, ok, _ := st.User(ctx, "bob"); ok {
		t.Error("bob is still there")
	}
	if rec, _, _ := st.KeyRecord(ctx); len(rec.Former) != 0 {
		t.Errorf("a restore with the same key listed a former key: %+v", rec.Former)
	}
}

// A backup made by this box before a restore of users that changed its
// key is still this box's, by the former signing key its record lists,
// though its current signing key is another; the backup of the box it
// took the key from is this box's now, which has its keys.
func TestVerdictKnowsFormerKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	oldPath, _ := write(t, old, Inputs{KeyInBackups: true}, r)
	side := newRestoreSide(t)
	k, _ := GenerateKey(KindX25519)
	k.Recipient.Label = "mine"
	own, _ := write(t, side.c.Store, Inputs{}, k.Recipient)
	if _, err := side.c.Restore(ctx, RestoreOptions{File: oldPath, Key: keyFile, Scopes: []string{ScopeUsers}}); err != nil {
		t.Fatal(err)
	}
	st := reopenSide(t, side)
	_, sig, err := readFile(t, own)
	if err != nil {
		t.Fatal(err)
	}
	if sig.Verdict(st.NodeKeys()...) != ThisBox {
		t.Error("a backup this box made before the restore is not this box's")
	}
	if sig.Verdict(st.NodePublicKey()) != OtherBox {
		t.Error("the former key is the current one")
	}
	_, sig2, _ := readFile(t, oldPath)
	if sig2.Verdict(st.NodeKeys()...) != ThisBox {
		t.Error("the old box's backup is not this box's, which has its keys now")
	}
}

// The option that puts the key file into the backups is the box's: a
// restore that takes the backup's settings file drops the backup's own
// lines of it, in any case, with an export prefix, and keeps the one
// the box's file has; a box without the line has none afterwards.
func TestRestoreKeepsTheBoxsKeyOption(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, backup, box, want string
	}{
		{"neither", "MASSIMO_LISTEN=:8080\n", "MASSIMO_LISTEN=:9000\n", "MASSIMO_LISTEN=:8080\n"},
		{"the backup's on, the box's none", "MASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n", "MASSIMO_LISTEN=:9000\n", "MASSIMO_LISTEN=:8080\n"},
		{"the box's on, the backup's none", "MASSIMO_LISTEN=:8080\n", "MASSIMO_LISTEN=:9000\nMASSIMO_KEY_IN_BACKUPS=on\n", "MASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n"},
		{"the box's on, the backup's off with an export", "export MASSIMO_KEY_IN_BACKUPS=off\nMASSIMO_LISTEN=:8080\n", "MASSIMO_KEY_IN_BACKUPS=on\n", "MASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n"},
		{"a byte order mark", "\xEF\xBB\xBFMASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n", "MASSIMO_KEY_IN_BACKUPS=off\n", "\xEF\xBB\xBFMASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=off\n"},
	} {
		if got := string(keepKeyOption([]byte(tc.backup), []byte(tc.box))); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}

	// end to end: the env file of the backup is placed, the option stays
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	envFile := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(envFile, []byte("MASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, _ := write(t, old, Inputs{EnvFile: envFile, KeyInBackups: true}, r)
	side := newRestoreSide(t)
	if err := os.WriteFile(side.env, []byte("MASSIMO_LISTEN=:9000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := side.c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeSettings}, Env: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(side.env); string(b) != "MASSIMO_LISTEN=:8080\n" {
		t.Errorf("the box had no option, and has %q", b)
	}
	if err := os.WriteFile(side.env, []byte("MASSIMO_LISTEN=:9000\nMASSIMO_KEY_IN_BACKUPS=on\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path2, _ := write(t, old, Inputs{EnvFile: envFile}, r)
	if _, err := side.c.Restore(ctx, RestoreOptions{File: path2, Key: keyFile, Scopes: []string{ScopeSettings}, Env: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(side.env); string(b) != "MASSIMO_LISTEN=:8080\nMASSIMO_KEY_IN_BACKUPS=on\n" {
		t.Errorf("the box had the option on, and has %q", b)
	}
}

// With the option a backup holds the key file, listed in its manifest, and
// a restore on a new box takes it with users and sign-in as before, with
// no key named; without it the manifest says none.
func TestBackupHoldsTheKeyFileOnlyWithTheOption(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	with, mw := write(t, old, Inputs{KeyInBackups: true}, r)
	_, mo := write(t, old, Inputs{}, r)
	if !mw.Files.Key || mo.Files.Key {
		t.Fatalf("manifests: with %+v, without %+v", mw.Files, mo.Files)
	}
	side := newRestoreSide(t)
	res, err := side.c.Restore(ctx, RestoreOptions{File: with, Key: keyFile, Scopes: []string{ScopeUsers}})
	if err != nil {
		t.Fatalf("%v %+v", err, res.Report)
	}
	if st := reopenSide(t, side); !opensWithKey(t, st) {
		t.Error("the restored users and secrets do not open")
	}
	var names []string
	for _, f := range res.Files {
		names = append(names, f.Name)
	}
	if !slices.Contains(names, store.IdentityKeyFileName) || !slices.Contains(names, store.OpaqueKeyFileName) {
		t.Errorf("the files placed: %v", names)
	}
}
