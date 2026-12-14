// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
)

// openErr opens the store of dir as a start does and returns the error,
// closing what opened.
func openErr(t *testing.T, dir string) error {
	t.Helper()
	s, err := Open(dir, Options{Version: "test", Logger: quiet()})
	if err == nil {
		s.Close()
	}
	return err
}

// withUser makes a store in a new directory with a user of version 2
// and a provider's sealed secret, closed, and returns the directory.
func withUser(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s := open(t, dir)
	ctx := context.Background()
	if _, err := s.AddUserOpaque(ctx, User{Name: "olga", Role: RoleOwner}, "olga's password", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "m", ClientSecret: "provider secret", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	s.Close()
	return dir
}

// openDB opens the store file of dir beside the store, to change a row
// the way a test needs.
func openDB(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

// signsIn runs the OPAQUE sign-in of a user against the store: whether
// the store's keys open the user's record.
func signsIn(t *testing.T, s *Store, name, password string) bool {
	t.Helper()
	start, ke3 := newTestClient(t).login(s, name, password)
	return ke3 != nil && s.FinishOpaque(start, ke3) == nil
}

// A new store makes the one key file and, beside it, opaque.key with the
// same bytes, for a build before this one; no node.key; mode 0600; the
// record names the keys the key file derives and the log says the file
// was made.
func TestKeyFileFresh(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	log, logged := testkit.LogWatch(nil)
	copyTemplate(t, dir)
	s, err := Open(dir, Options{Version: "test", Logger: log})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, err := os.ReadFile(IdentityKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	opq, err := os.ReadFile(OpaqueKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	key, err := ParseIdentityKey(id)
	if err != nil || len(key) != IdentityKeyLen || !bytes.Equal(id, EncodeIdentityKey(key)) {
		t.Fatalf("identity.key: %v", err)
	}
	if okey, err := ParseIdentityKey(opq); err != nil || !bytes.Equal(okey, key) || !bytes.Contains(opq, []byte("MASSIMO OPAQUE KEY")) {
		t.Errorf("opaque.key: not the same bytes in the old file's form: %v", err)
	}
	if _, err := os.Stat(KeyPath(dir)); err == nil {
		t.Error("a node.key was made")
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{IdentityKeyPath(dir), OpaqueKeyPath(dir)} {
			if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o600 {
				t.Errorf("%s: %v %v", p, fi, err)
			}
		}
	}
	rec, ok, err := s.KeyRecord(context.Background())
	if err != nil || !ok {
		t.Fatalf("record %v %v", ok, err)
	}
	ks, _ := DeriveKeys(key)
	fp, _ := ks.Fingerprints()
	if rec.KeyFingerprints != fp || len(rec.Former) != 0 || rec.KeyInBackups {
		t.Errorf("record %+v, keys %+v", rec, fp)
	}
	if !bytes.Equal(s.NodePublicKey(), ks.SigningPublic()) || !bytes.Equal(s.IdentityKeyBytes(), key) {
		t.Error("the store's keys are not the key file's")
	}
	if logged.Count(0, testkit.Msg("key file created")) != 1 {
		t.Errorf("log: %v", logged.Since(0, nil))
	}
	// a second start finds it and makes nothing
	s.Close()
	if err := openErr(t, dir); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(IdentityKeyPath(dir)); !bytes.Equal(again, id) {
		t.Error("the key file changed at a second start")
	}
}

// A box of the build before has opaque.key alone: the start writes
// identity.key from it, the same bytes, and the users sign in, the
// sealed secrets open. Both files equal start as they are; both with
// different bytes refuse the start and change nothing.
func TestKeyFileCopiedAndBoth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := withUser(t)
	was, _ := os.ReadFile(IdentityKeyPath(dir))
	if err := os.Remove(IdentityKeyPath(dir)); err != nil {
		t.Fatal(err)
	}
	s := openFresh(t, dir)
	if now, _ := os.ReadFile(IdentityKeyPath(dir)); !bytes.Equal(now, was) {
		t.Error("identity.key is not what opaque.key held")
	}
	if !signsIn(t, s, "olga", "olga's password") {
		t.Error("sign-in")
	}
	if p, ok, _ := s.Provider(ctx, "cloud"); !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		t.Errorf("the sealed secret: %+v", p)
	}
	s.Close()

	// both equal: as they are
	if err := openErr(t, dir); err != nil {
		t.Errorf("both equal: %v", err)
	}
	// both different: refused, naming the files, nothing written
	other := EncodeIdentityKey(NewIdentityKey())
	if err := os.WriteFile(IdentityKeyPath(dir), other, 0o600); err != nil {
		t.Fatal(err)
	}
	err := openErr(t, dir)
	if !errors.Is(err, ErrKeysDiffer) || !strings.Contains(err.Error(), "identity.key") || !strings.Contains(err.Error(), "opaque.key") {
		t.Errorf("both different: %v", err)
	}
	if now, _ := os.ReadFile(IdentityKeyPath(dir)); !bytes.Equal(now, other) {
		t.Error("a refused start wrote a key file")
	}
}

// A store that holds what its key file keeps open, a record of its
// keys, a user of version 2 or a sealed secret, and has no key file does
// not start, and makes none; a store with none of them does, and makes
// both files.
func TestKeyFileMissing(t *testing.T) {
	t.Parallel()
	remove := func(dir string) {
		os.Remove(IdentityKeyPath(dir))
		os.Remove(OpaqueKeyPath(dir))
	}
	// users and secrets: with the record
	dir := withUser(t)
	remove(dir)
	err := openErr(t, dir)
	if !errors.Is(err, ErrKeyMissing) || !strings.Contains(err.Error(), "identity.key") {
		t.Fatalf("users, a secret and a record: %v", err)
	}
	if _, err := os.Stat(IdentityKeyPath(dir)); err == nil {
		t.Error("a refused start made a key file")
	}
	// the record alone
	dir = t.TempDir()
	openFresh(t, dir).Close()
	remove(dir)
	if err := openErr(t, dir); !errors.Is(err, ErrKeyMissing) {
		t.Errorf("a record alone: %v", err)
	}
	// a user of version 2 alone
	dir = withUser(t)
	dropRecord(t, dir)
	remove(dir)
	db := openDB(t, dir)
	db.Exec(`DELETE FROM auth_providers`)
	db.Close()
	if err := openErr(t, dir); !errors.Is(err, ErrKeyMissing) || !strings.Contains(err.Error(), "users") {
		t.Errorf("a user alone: %v", err)
	}
	// a sealed secret alone
	dir = withUser(t)
	dropRecord(t, dir)
	remove(dir)
	db = openDB(t, dir)
	db.Exec(`DELETE FROM users`)
	db.Close()
	if err := openErr(t, dir); !errors.Is(err, ErrKeyMissing) || !strings.Contains(err.Error(), "sealed") {
		t.Errorf("a sealed secret alone: %v", err)
	}
	// none: a key file is made, both
	dir = t.TempDir()
	openFresh(t, dir).Close()
	dropRecord(t, dir)
	remove(dir)
	if err := openErr(t, dir); err != nil {
		t.Fatalf("nothing kept: %v", err)
	}
	for _, p := range []string{IdentityKeyPath(dir), OpaqueKeyPath(dir)} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}

// A key file that is not the one the record names refuses the start,
// naming both: the record's fingerprint and the file's.
func TestKeyRecordMismatch(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := openFresh(t, dir)
	rec, _, _ := s.KeyRecord(context.Background())
	s.Close()
	other := NewIdentityKey()
	setKey(t, dir, EncodeIdentityKey(other))
	ks, _ := DeriveKeys(other)
	fp, _ := ks.Fingerprints()
	err := openErr(t, dir)
	if !errors.Is(err, ErrKeyMismatch) || !strings.Contains(err.Error(), rec.CA) || !strings.Contains(err.Error(), fp.CA) {
		t.Fatalf("a key the record does not name: %v\nrecord %s\nfile %s", err, rec.CA, fp.CA)
	}
}

// The node.key of a build before is not read as a key, but its public
// half joins the record as a former signing key, so that a backup it
// signed is still this box's, and the file stays where it is, unused.
func TestNodeKeyJoinsTheRecord(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	text := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if err := os.WriteFile(KeyPath(dir), text, 0o600); err != nil {
		t.Fatal(err)
	}
	s := open(t, dir)
	rec, _, _ := s.KeyRecord(context.Background())
	if len(rec.Former) != 1 || rec.Former[0].Reason != FormerNodeKey || rec.Former[0].Kind != KindSigning || rec.Former[0].Fingerprint != Fingerprint(pub) {
		t.Fatalf("former keys %+v", rec.Former)
	}
	keys := s.NodeKeys()
	if len(keys) != 2 || !keys[1].Equal(pub) || keys[0].Equal(pub) {
		t.Errorf("node keys %d", len(keys))
	}
	if after, _ := os.ReadFile(KeyPath(dir)); !bytes.Equal(after, text) {
		t.Error("node.key was changed")
	}
	// a second start adds it no second time
	s.Close()
	s2 := openFresh(t, dir)
	if rec, _, _ := s2.KeyRecord(context.Background()); len(rec.Former) != 1 {
		t.Errorf("former keys at the second start: %+v", rec.Former)
	}
}

// oldLogic is what the build before this one did at its start with the
// store this one opened: opaque.key read, its bytes the OPAQUE keys and
// the sealing key's source, and nothing of identity.key, the record or
// the settings it does not know. A store opened without keys then takes
// them as that build did.
func oldLogic(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir, Options{Version: "old", Logger: quiet(), NoKeys: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	b, err := os.ReadFile(OpaqueKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(b)
	if blk == nil || blk.Type != opaquePEM || len(blk.Bytes) != 96 {
		t.Fatalf("opaque.key is no key of the old build's form")
	}
	s.opq = mustOpaqueServer()
	if err := setOpaqueKey(s.opq, blk.Bytes); err != nil {
		t.Fatal(err)
	}
	if err := s.setSealKey(blk.Bytes); err != nil {
		t.Fatal(err)
	}
	return s
}

// The rollback: a store opened by this build, with a user and a sealed
// secret, then opened as the build before opens it, reads the same
// opaque.key: the user signs in and the secret opens; and this build
// opens it again afterwards.
func TestRollbackToTheBuildBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := withUser(t)
	old := oldLogic(t, dir)
	if !signsIn(t, old, "olga", "olga's password") {
		t.Error("the old build's sign-in")
	}
	if p, ok, _ := old.Provider(ctx, "cloud"); !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		t.Errorf("the old build's sealed secret: %+v", p)
	}
	old.Close()
	// forward again: this build still opens it as before
	s := openFresh(t, dir)
	if !signsIn(t, s, "olga", "olga's password") {
		t.Error("sign-in after the rollback")
	}
}

// The warning's state: each occasion raises it once, an open one is not
// raised again (but for a new key, a new file to keep), it is settled
// once, and the state is the store's setting.
func TestKeyWarningState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	if w, err := s.KeyWarning(ctx); err != nil || w.Open || !w.Raised.IsZero() {
		t.Fatalf("a new store: %+v %v", w, err)
	}
	raised, err := s.RaiseKeyWarning(ctx, OccasionFirstStart)
	if err != nil || !raised {
		t.Fatalf("raise: %v %v", raised, err)
	}
	if again, _ := s.RaiseKeyWarning(ctx, OccasionFirstConfig); again {
		t.Error("an open warning raised again")
	}
	w, _ := s.KeyWarning(ctx)
	if !w.Open || w.Occasion != OccasionFirstStart || !w.Pending || w.Raised.IsZero() {
		t.Errorf("state %+v", w)
	}
	if err := s.KeyWarningLogged(ctx); err != nil {
		t.Fatal(err)
	}
	if w, _ := s.KeyWarning(ctx); w.Pending || !w.Open {
		t.Errorf("logged: %+v", w)
	}
	if again, _ := s.RaiseKeyWarning(ctx, OccasionNewKey); !again {
		t.Error("a new key did not raise an open warning")
	}
	if ok, _ := s.SettleKeyWarning(ctx); !ok {
		t.Error("settle: none was open")
	}
	if ok, _ := s.SettleKeyWarning(ctx); ok {
		t.Error("settled twice")
	}
	if w, _ := s.KeyWarning(ctx); w.Open || w.Settled.IsZero() || w.Raised.IsZero() {
		t.Errorf("settled: %+v", w)
	}
	// the option noted: what it was before
	if was, err := s.NoteKeyInBackups(ctx, true); err != nil || was {
		t.Errorf("first note: was %v %v", was, err)
	}
	if was, _ := s.NoteKeyInBackups(ctx, true); !was {
		t.Error("the option was on and said off")
	}
	if was, _ := s.NoteKeyInBackups(ctx, false); !was {
		t.Error("the option went off and said it was off before")
	}
	if on, _ := s.KeyInBackups(ctx); on {
		t.Error("the record says on")
	}
}
