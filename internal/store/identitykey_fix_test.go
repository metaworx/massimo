// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Opens of one fresh data directory at once end with one key file: the
// file made first is the key every open holds, and no open replaces it.
func TestKeyFileCreatedOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	copyTemplate(t, dir)
	const n = 6
	stores := make([]*Store, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			stores[i], errs[i] = Open(dir, Options{Version: "test", Logger: quiet()})
		}()
	}
	close(start)
	wg.Wait()
	file, err := os.ReadFile(IdentityKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	want, err := ParseIdentityKey(file)
	if err != nil {
		t.Fatal(err)
	}
	opened := 0
	for i, s := range stores {
		if errs[i] != nil {
			// A concurrent open of one SQLite file may be refused for its
			// own reasons; none of them may be a key refused or changed.
			if errors.Is(errs[i], ErrKeysDiffer) || errors.Is(errs[i], ErrKeyMismatch) {
				t.Errorf("open %d: %v", i, errs[i])
			}
			continue
		}
		opened++
		if !bytes.Equal(s.IdentityKeyBytes(), want) {
			t.Errorf("open %d holds another key than the file's", i)
		}
		s.Close()
	}
	if opened == 0 {
		t.Fatalf("no open succeeded: %v", errs)
	}
	if opq, _ := os.ReadFile(OpaqueKeyPath(dir)); !bytes.Equal(opq, EncodeOpaqueKey(want)) {
		t.Error("opaque.key is not the key file's copy")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*.new-*")); len(left) > 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

// createKeyFile leaves a file that is there as it is, and says so.
func TestCreateKeyFileKeepsTheFirst(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := open(t, dir)
	first, _ := os.ReadFile(IdentityKeyPath(dir))
	made, err := s.createKeyFile(IdentityKeyFileName, EncodeIdentityKey(NewIdentityKey()))
	if err != nil || made {
		t.Fatalf("made %v, %v", made, err)
	}
	if again, _ := os.ReadFile(IdentityKeyPath(dir)); !bytes.Equal(again, first) {
		t.Error("the file was replaced")
	}
}

// Two key files that differ are refused with the name of the one the
// store's rows are sealed with: the record's, or without a record the
// opaque.key of the build before; neither is to be deleted blind.
func TestKeysDifferNamesTheRightFile(t *testing.T) {
	t.Parallel()
	dir := withUser(t)
	other := EncodeIdentityKey(NewIdentityKey())

	// identity.key is the one the record names: opaque.key is the leftover
	if err := os.WriteFile(OpaqueKeyPath(dir), EncodeOpaqueKey(mustKey(t, other)), 0o600); err != nil {
		t.Fatal(err)
	}
	err := openErr(t, dir)
	if !errors.Is(err, ErrKeysDiffer) || !strings.Contains(err.Error(), IdentityKeyPath(dir)+" is the file this store's rows") ||
		!strings.Contains(err.Error(), OpaqueKeyPath(dir)+" is a leftover") {
		t.Fatalf("the record names identity.key: %v", err)
	}

	// the other way: identity.key replaced, opaque.key the record's
	dir2 := withUser(t)
	b, _ := os.ReadFile(IdentityKeyPath(dir2))
	if err := os.WriteFile(OpaqueKeyPath(dir2), EncodeOpaqueKey(mustKey(t, b)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(IdentityKeyPath(dir2), other, 0o600); err != nil {
		t.Fatal(err)
	}
	err = openErr(t, dir2)
	if !errors.Is(err, ErrKeysDiffer) || !strings.Contains(err.Error(), OpaqueKeyPath(dir2)+" is the file this store's rows") ||
		!strings.Contains(err.Error(), IdentityKeyPath(dir2)+" is a leftover") {
		t.Fatalf("the record names opaque.key: %v", err)
	}

	// no record: the build before's file
	dropRecord(t, dir2)
	err = openErr(t, dir2)
	if !errors.Is(err, ErrKeysDiffer) || !strings.Contains(err.Error(), "no record of its keys") || !strings.Contains(err.Error(), "whose file is "+OpaqueKeyPath(dir2)) ||
		!strings.Contains(err.Error(), "delete neither blindly") {
		t.Fatalf("no record: %v", err)
	}

	// a record that names neither
	dir3 := withUser(t)
	setKey(t, dir3, other)
	setKey(t, dir3, EncodeIdentityKey(NewIdentityKey()))
	if err := os.WriteFile(OpaqueKeyPath(dir3), EncodeOpaqueKey(mustKey(t, other)), 0o600); err != nil {
		t.Fatal(err)
	}
	err = openErr(t, dir3)
	if !errors.Is(err, ErrKeysDiffer) || !strings.Contains(err.Error(), "names neither") {
		t.Fatalf("neither: %v", err)
	}
}

func mustKey(t *testing.T, text []byte) []byte {
	t.Helper()
	k, err := ParseIdentityKey(text)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// A restore's staged key file, left beside by a rename that failed after
// the store's commit, is named by the start's refusal, with the way to
// finish it; and a staged copy of the replaced file is not.
func TestStagedKeyFileNamedByTheRefusal(t *testing.T) {
	t.Parallel()
	dir := withUser(t)
	staged := filepath.Join(dir, "."+IdentityKeyFileName+".restore-123")
	before := filepath.Join(dir, "."+IdentityKeyFileName+".restore-before-456")
	if err := os.WriteFile(staged, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(before, []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	// the record names a key that identity.key does not hold
	s := open(t, dir)
	rec, _, _ := s.KeyRecord(context.Background())
	rec.KeyFingerprints, _ = mustDerive(t, NewIdentityKey()).Fingerprints()
	if err := s.writeKeyRecord(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	s.Close()
	err := openErr(t, dir)
	if !errors.Is(err, ErrKeyMismatch) || !strings.Contains(err.Error(), staged) || strings.Contains(err.Error(), before) || !strings.Contains(err.Error(), "rename it") {
		t.Fatalf("%v", err)
	}
}

func mustDerive(t *testing.T, key []byte) *KeySet {
	t.Helper()
	ks, err := DeriveKeys(key)
	if err != nil {
		t.Fatal(err)
	}
	return ks
}

// Calls that raise, settle or note at once make one change each: of many
// raising the warning, one reports it raised.
func TestKeyWarningRaisedOnce(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	var raised atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := s.RaiseKeyWarning(context.Background(), OccasionFirstConfig); err != nil {
				t.Error(err)
			} else if ok {
				raised.Add(1)
			}
		}()
	}
	wg.Wait()
	if raised.Load() != 1 {
		t.Errorf("%d callers raised the warning", raised.Load())
	}
	var settled atomic.Int32
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := s.SettleKeyWarning(context.Background()); err != nil {
				t.Error(err)
			} else if ok {
				settled.Add(1)
			}
		}()
	}
	wg.Wait()
	if settled.Load() != 1 {
		t.Errorf("%d callers settled the warning", settled.Load())
	}
}

// ReadNodeKeys reads the node.key of the build before also where the key
// file is there and the first start has not joined it to the record: an
// upgraded binary's inspect knows its own old backups.
func TestReadNodeKeysBeforeTheFirstStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	key := NewIdentityKey()
	if err := os.WriteFile(OpaqueKeyPath(dir), EncodeOpaqueKey(key), 0o600); err != nil {
		t.Fatal(err)
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(priv)
	if err := os.WriteFile(KeyPath(dir), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	keys, err := ReadNodeKeys(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	sign, _ := DeriveSigningKey(key)
	if len(keys) != 2 || !keys[0].Equal(sign.Public()) || !keys[1].Equal(pub) {
		t.Fatalf("%d keys", len(keys))
	}
	// the node.key alone, as before
	if err := os.Remove(OpaqueKeyPath(dir)); err != nil {
		t.Fatal(err)
	}
	if keys, err := ReadNodeKeys(context.Background(), dir); err != nil || len(keys) != 1 || !keys[0].Equal(pub) {
		t.Errorf("node.key alone: %d %v", len(keys), err)
	}
	if _, err := ReadNodeKeys(context.Background(), t.TempDir()); err == nil {
		t.Error("an empty directory has keys")
	}
}
