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
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// nodeKeyText is the node.key of the build before for a private key.
func nodeKeyText(t *testing.T, priv ed25519.PrivateKey) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

// oldFormatBackup crafts a backup as the build before the key file made
// it: the store without a record of keys, its opaque.key and a node.key,
// signed by signer, a layout without a key file in the manifest.
func oldFormatBackup(t *testing.T, st *store.Store, r Recipient, signer ed25519.PrivateKey, node []byte) string {
	t.Helper()
	return oldFormatBackupWith(t, st, r, signer, node, false)
}

// oldFormatBackupWith is oldFormatBackup that keeps the store's record of
// keys in the backup where keepRecord is set (a crafted backup of the
// layout before the key file that carries one).
func oldFormatBackupWith(t *testing.T, st *store.Store, r Recipient, signer ed25519.PrivateKey, node []byte, keepRecord bool) string {
	t.Helper()
	snap := t.TempDir()
	if err := st.Backup(context.Background(), store.Path(snap)); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(snap)))
	if err != nil {
		t.Fatal(err)
	}
	if !keepRecord {
		if _, err := db.Exec(`DELETE FROM settings WHERE key IN (?, ?)`, store.KeyRecordKey, store.KeyWarningKey); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	dump, err := os.ReadFile(store.Path(snap))
	if err != nil {
		t.Fatal(err)
	}
	live, _ := st.SchemaVersion()
	path, _ := craft(t, r, []innerEntry{{name: store.FileName, data: dump}, {name: store.OpaqueKeyFileName, data: store.EncodeOpaqueKey(st.IdentityKeyBytes())},
		{name: store.KeyFileName, data: node}}, nil, signer, func(m *Manifest) { m.Schema.Version = live })
	return path
}

// hasNodeKey says whether the store's node keys, the current and the
// former, hold pub.
func hasNodeKey(st *store.Store, pub ed25519.PublicKey) bool {
	return slices.ContainsFunc(st.NodeKeys(), func(k ed25519.PublicKey) bool { return k.Equal(pub) })
}

// Box A, upgraded, has its node.key in its record. A backup of A that
// holds the key file, restored onto a fresh box B, brings A's record of
// former keys with it, proved by the backup's signature under the signing
// key that the key file derives (the manifest of `current` is signed by
// A's own key): a backup A made before the upgrade shows as this
// box's on B, and a key A replaced on purpose is refused on B. The plan
// calls a key this box had before not another box's, by its fingerprint,
// whoever signed the backup that holds it.
func TestRestoreCarriesTheBoxsLineage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, _ := GenerateKey(KindX25519)
	k.Recipient.Label = "safe"
	r, keyFile := k.Recipient, k.File(time.Now())

	// X is a box whose key A replaced on purpose, after it was stolen
	xs := storekit.Open(t, "")
	if _, err := xs.AddUser(ctx, store.User{Name: "xena", Role: store.RoleOwner}, "x's secret", 0); err != nil {
		t.Fatal(err)
	}
	xPub := xs.Keys().SigningPublic()
	xPath, _ := write(t, xs, Inputs{KeyInBackups: true}, r)

	// A, upgraded: its node.key is in its record
	dirA := t.TempDir()
	node1Pub, node1Priv, _ := ed25519.GenerateKey(rand.Reader)
	if err := os.WriteFile(filepath.Join(dirA, store.KeyFileName), nodeKeyText(t, node1Priv), 0o600); err != nil {
		t.Fatal(err)
	}
	a := storekit.Open(t, dirA)
	if _, err := a.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	pre := oldFormatBackup(t, a, r, node1Priv, nodeKeyText(t, node1Priv))
	rec, _, _ := a.KeyRecord(ctx)
	rec.Former = append(rec.Former, store.FormerKey{Kind: store.KindSigning, PublicKey: base64.StdEncoding.EncodeToString(xPub), Fingerprint: store.Fingerprint(xPub),
		Day: "2026-12-01", Reason: store.FormerNewKey})
	if err := a.SetSetting(ctx, store.KeyRecordKey, rec); err != nil {
		t.Fatal(err)
	}
	current, _ := write(t, a, Inputs{KeyInBackups: true}, r)

	b := newRestoreSide(t)
	if _, err := b.c.Restore(ctx, RestoreOptions{File: current, Key: keyFile, Scopes: []string{ScopeUsers}}); err != nil {
		t.Fatal(err)
	}
	st := reopenSide(t, b)
	if !hasNodeKey(st, node1Pub) {
		t.Fatal("A's node.key is no key of this box after the restore")
	}
	_, sig, err := readFile(t, pre)
	if err != nil {
		t.Fatal(err)
	}
	if sig.Verdict(st.NodeKeys()...) != ThisBox {
		t.Error("a backup A made before the upgrade is not this box's on B")
	}

	// X's backup, which holds the key A replaced, gives B no key: its
	// users come back as accounts only, once confirmed
	cat := &Catalogue{Store: st, EnvFile: b.env, Version: "v0.0.0-test", Location: b.c.Location, Log: b.c.Log}
	o := RestoreOptions{File: xPath, Key: keyFile, Scopes: []string{ScopeUsers}}
	key := st.IdentityKeyBytes()
	p, err := cat.Plan(ctx, o)
	if err != nil || p.RefusedBy != nil || !p.Restricted || p.Keys.Taken || p.Report.AccountsOnly == nil {
		t.Fatalf("plan: %q %v, restricted %v", p.Refused, err, p.Restricted)
	}
	if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsUnconfirmed) {
		t.Errorf("restore: %v", err)
	}
	if _, ok, _ := st.User(ctx, "xena"); ok {
		t.Error("an unconfirmed restore changed the store")
	}
	o.AccountsConfirm = p.Report.AccountsOnly.Hash
	if _, err := cat.Restore(ctx, o); err != nil {
		t.Errorf("restore, confirmed: %v", err)
	}
	if err := st.CheckPassword(ctx, "xena", "x's secret"); err == nil || !bytes.Equal(st.IdentityKeyBytes(), key) {
		t.Error("X's backup brought a password or a key")
	}
}

// Whether a key is another box's is decided by its fingerprint: the plan
// of a backup that holds a key file this box had before says the key is
// not another box's, whoever signed the backup.
func TestPlanSharedByFingerprint(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, _ := GenerateKey(KindX25519)
	k.Recipient.Label = "safe"
	r, keyFile := k.Recipient, k.File(time.Now())

	s := newRestoreSide(t)
	was := s.c.Store.IdentityKeyBytes()
	snap := t.TempDir()
	if err := s.c.Store.Backup(ctx, store.Path(snap)); err != nil {
		t.Fatal(err)
	}
	dump, err := os.ReadFile(store.Path(snap))
	if err != nil {
		t.Fatal(err)
	}
	a, ar, aKey := keyBox(t)
	aPath, _ := write(t, a, Inputs{KeyInBackups: true}, ar)
	if _, err := s.c.Restore(ctx, RestoreOptions{File: aPath, Key: aKey, Scopes: []string{ScopeUsers}}); err != nil {
		t.Fatal(err)
	}
	st := reopenSide(t, s)
	live, _ := st.SchemaVersion()
	// signed with the box's current key, so that the whole of it restores
	current, err := store.DeriveSigningKey(st.IdentityKeyBytes())
	if err != nil {
		t.Fatal(err)
	}
	path, _ := craft(t, r, []innerEntry{{name: store.FileName, data: dump}, {name: store.IdentityKeyFileName, data: store.EncodeIdentityKey(was)}}, nil, current,
		func(m *Manifest) { m.Schema.Version = live; m.Files = Files{Layout: filesLayout, Key: true} })
	cat := &Catalogue{Store: st, EnvFile: s.env, Version: "v0.0.0-test", Location: s.c.Location, Log: s.c.Log}
	p, err := cat.Plan(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}})
	if err != nil {
		t.Fatal(err)
	}
	if !p.ThisBox || p.Restricted || !p.Keys.Changes || p.Keys.Shared {
		t.Errorf("this box %v, keys %+v", p.ThisBox, p.Keys)
	}
	// the same plan for a key this box never had is shared
	other, or, oKey := keyBox(t)
	oPath, _ := write(t, other, Inputs{KeyInBackups: true}, or)
	if p, err := cat.Plan(ctx, RestoreOptions{File: oPath, Key: oKey, Scopes: []string{ScopeUsers}}); err != nil || !p.Keys.Changes || !p.Keys.Shared {
		t.Errorf("a stranger's key: %v %+v", err, p.Keys)
	}
}

// A restore that changes the box's key takes its backup first with the
// key file in it, whatever the box's option, and keeps each key file it
// replaces: a second restore does not overwrite the copy the first
// made, so that the original key is still there.
func TestRestoreKeepsEveryKeyItReplaced(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	oldA, rA, keyA := keyBox(t)
	pathA, _ := write(t, oldA, Inputs{KeyInBackups: true}, rA)
	oldB, rB, keyB := keyBox(t)
	pathB, _ := write(t, oldB, Inputs{KeyInBackups: true}, rB)

	side := newRestoreSide(t)
	c := side.c
	dir := c.Store.Dir()
	k0, _ := os.ReadFile(store.IdentityKeyPath(dir))
	res, err := c.Restore(ctx, RestoreOptions{File: pathA, Key: keyA, Scopes: []string{ScopeUsers}})
	if err != nil {
		t.Fatal(err)
	}
	// the backup taken first holds the key it replaces, though the box's
	// option is off
	f, size, _, err := c.OpenCopy(ctx, res.Before.UUID)
	if err != nil {
		t.Fatal(err)
	}
	m, _, _, err := ReadManifest(f, size)
	f.Close()
	if err != nil || !m.Files.Key {
		t.Fatalf("the backup before the restore holds no key file: %+v %v", m.Files, err)
	}
	if got, _ := os.ReadFile(store.IdentityKeyPath(dir) + BeforeRestoreSuffix); !bytes.Equal(got, k0) {
		t.Fatal("the first restore did not keep K0")
	}
	k1, _ := os.ReadFile(store.IdentityKeyPath(dir))
	c.Store = reopenSide(t, side)
	if _, err := c.Restore(ctx, RestoreOptions{File: pathB, Key: keyB, Scopes: []string{ScopeUsers}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(store.IdentityKeyPath(dir) + BeforeRestoreSuffix); !bytes.Equal(got, k0) {
		t.Error("the second restore overwrote the first's copy: K0 is lost")
	}
	later, _ := filepath.Glob(store.IdentityKeyPath(dir) + BeforeRestoreSuffix + ".*")
	if len(later) != 1 {
		t.Fatalf("the second copy: %v", later)
	}
	if got, _ := os.ReadFile(later[0]); !bytes.Equal(got, k1) {
		t.Error("the second copy is not K1")
	}
	if k2, _ := os.ReadFile(store.IdentityKeyPath(dir)); bytes.Equal(k2, k1) || bytes.Equal(k2, k0) {
		t.Error("the third key is not new")
	}
	_ = oldA
}

// Key files a restore puts in place are 0600, whatever mode the files
// they replace had.
func TestRestoredKeyFilesArePrivate(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("modes are not a user's here")
	}
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	path, _ := write(t, old, Inputs{KeyInBackups: true}, r)
	side := newRestoreSide(t)
	dir := side.c.Store.Dir()
	for _, p := range []string{store.IdentityKeyPath(dir), store.OpaqueKeyPath(dir)} {
		if err := os.Chmod(p, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := side.c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{store.IdentityKeyPath(dir), store.OpaqueKeyPath(dir)} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", p, fi, err)
		}
	}
}

// A rename that fails after the store's commit leaves the staged key
// file where it is, names it in the error, and the next start's refusal
// says how to finish; finishing it starts the store.
func TestStagedKeyFileSurvivesAFailedRename(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	path, _ := write(t, old, Inputs{KeyInBackups: true}, r)
	side := newRestoreSide(t)
	c := side.c
	dir := c.Store.Dir()
	idPath := store.IdentityKeyPath(dir)
	c.renameStaged = func(from, to string, _ time.Duration) error {
		if to == idPath {
			return errors.New("read-only file system")
		}
		return os.Rename(from, to)
	}
	res, err := c.Restore(ctx, RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeUsers}})
	if err == nil || !res.Committed || !errors.Is(err, ErrFilesNotPlaced) {
		t.Fatalf("%+v %v", res, err)
	}
	staged, _ := filepath.Glob(filepath.Join(dir, "."+store.IdentityKeyFileName+".restore-*"))
	var newOne string
	for _, p := range staged {
		if !strings.Contains(p, ".restore-before-") {
			newOne = p
		}
	}
	if newOne == "" || !strings.Contains(err.Error(), newOne) {
		t.Fatalf("the error does not name the staged key file %v: %v", staged, err)
	}
	if got, _ := os.ReadFile(newOne); !bytes.Equal(got, store.EncodeIdentityKey(old.IdentityKeyBytes())) {
		t.Fatal("the staged file is not the new key")
	}
	if before, _ := os.ReadFile(idPath + BeforeRestoreSuffix); len(before) == 0 {
		t.Error("the old key was not kept")
	}

	// the next start is refused, and says what to do
	c.Store.Close()
	_, serr := store.Open(dir, store.Options{Version: "test", Logger: c.Log})
	if serr == nil || !strings.Contains(serr.Error(), newOne) || !strings.Contains(serr.Error(), "rename it") {
		t.Fatalf("the start: %v", serr)
	}
	if err := os.Rename(newOne, idPath); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dir, store.Options{Version: "test", Logger: c.Log})
	if err != nil {
		t.Fatalf("after finishing: %v", err)
	}
	st.Close()
}

// A restore of settings or integrations from a backup without a key file,
// on a box that does not hold the key the backup's record names, is
// refused where the rows taken hold a sealed value, in the plan and in
// the restore, before anything is taken; with the key named it restores.
func TestRestoreSealedRowsNeedTheKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old, r, keyFile := keyBox(t)
	if err := old.SetSecretSetting(ctx, store.VAPIDKey, "push key"); err != nil {
		t.Fatal(err)
	}
	path, _ := write(t, old, Inputs{}, r)
	side := newRestoreSide(t)
	o := RestoreOptions{File: path, Key: keyFile, Scopes: []string{ScopeSettings}}
	p, err := side.c.Plan(ctx, o)
	if err != nil || !errors.Is(p.RefusedBy, ErrNoIdentityKey) {
		t.Fatalf("plan: %q %v", p.Refused, err)
	}
	res, err := side.c.Restore(ctx, o)
	if !errors.Is(err, ErrNoIdentityKey) || res.Committed {
		t.Fatalf("restore: %+v %v", res, err)
	}
	if bs, _ := side.c.Store.ServerBackups(ctx); len(bs) != 0 {
		t.Error("a refused restore took a backup")
	}
	o.IdentityKey = store.EncodeIdentityKey(old.IdentityKeyBytes())
	if _, err := side.c.Restore(ctx, o); err != nil {
		t.Errorf("with the key named: %v", err)
	}

	// no sealed value in the rows taken: no key needed
	plain := testStore(t)
	ppath, _ := write(t, plain, Inputs{}, r)
	other := newRestoreSide(t)
	if _, err := other.c.Restore(ctx, RestoreOptions{File: ppath, Key: keyFile, Scopes: []string{ScopeSettings}}); err != nil {
		t.Errorf("a backup with no sealed value: %v", err)
	}
}

// What the manifest says of the key file is what the payload holds: a
// payload of the layout before identity.key holds none, one of the layout
// since holds identity.key just where the manifest says and neither
// opaque.key nor node.key.
func TestOpenChecksTheKeyFilesAgainstTheManifest(t *testing.T) {
	t.Parallel()
	r, ids := keyOf(t, KindX25519, "safe")
	db := store.FileName
	for _, c := range []struct {
		what    string
		names   []string
		edit    func(*Manifest)
		refused bool
	}{
		{"the layout before, with the old files", []string{db, store.OpaqueKeyFileName, store.KeyFileName}, nil, false},
		{"the layout before, with an identity.key", []string{db, store.IdentityKeyFileName}, nil, true},
		{"the layout before, the manifest says a key", []string{db}, func(m *Manifest) { m.Files.Key = true }, true},
		{"the new layout with its key", []string{db, store.IdentityKeyFileName}, func(m *Manifest) { m.Files = Files{Layout: filesLayout, Key: true} }, false},
		{"the new layout, the key hidden from the manifest", []string{db, store.IdentityKeyFileName}, func(m *Manifest) { m.Files = Files{Layout: filesLayout} }, true},
		{"the new layout, a key the payload lacks", []string{db}, func(m *Manifest) { m.Files = Files{Layout: filesLayout, Key: true} }, true},
		{"the new layout with an old key file", []string{db, store.OpaqueKeyFileName}, func(m *Manifest) { m.Files = Files{Layout: filesLayout} }, true},
		{"the new layout with a node.key", []string{db, store.KeyFileName}, func(m *Manifest) { m.Files = Files{Layout: filesLayout} }, true},
		{"a layout that is negative", []string{db}, func(m *Manifest) { m.Files = Files{Layout: -1} }, true},
	} {
		var entries []innerEntry
		for _, n := range c.names {
			entries = append(entries, innerEntry{name: n, data: []byte("x")})
		}
		path, _ := craft(t, r, entries, nil, nil, c.edit)
		_, _, err := openFile(t, path, ids)
		if c.refused != (err != nil) || (c.refused && !errors.Is(err, ErrNotABackup) && !strings.Contains(err.Error(), "layout")) {
			t.Errorf("%s: %v", c.what, err)
		}
	}
}
