// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// An opaque.key made while identity.key was being made, with other
// bytes, wins: identity.key is written again from it, and the two files
// never differ (the first file made is the key).
func TestOpaqueKeyMadeMeanwhileWins(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := open(t, dir)
	mine := NewIdentityKey()
	theirs := NewIdentityKey()
	if err := os.Remove(OpaqueKeyPath(dir)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(OpaqueKeyPath(dir), EncodeOpaqueKey(theirs), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.createOpaqueCopy(mine)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, theirs) {
		t.Error("the key is not the one of the opaque.key made first")
	}
	b, _ := os.ReadFile(IdentityKeyPath(dir))
	if k, err := ParseIdentityKey(b); err != nil || !bytes.Equal(k, theirs) {
		t.Errorf("identity.key differs from opaque.key: %v", err)
	}
	// the same bytes: nothing is written again
	if got, err := s.createOpaqueCopy(theirs); err != nil || !bytes.Equal(got, theirs) {
		t.Errorf("the same key: %v", err)
	}
}

// A start removes the temporary key files that a crash left, older than
// a minute, and no younger one (a creation may be running).
func TestStartRemovesStaleKeyTemps(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	copyTemplate(t, dir)
	old := filepath.Join(dir, ".identity.key.new-1")
	young := filepath.Join(dir, ".identity.key.new-2")
	oldOpq := filepath.Join(dir, ".opaque.key.new-3")
	for _, p := range []string{old, young, oldOpq} {
		if err := os.WriteFile(p, []byte("sample bytes, not a key"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	for _, p := range []string{old, oldOpq} {
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	open(t, dir)
	for _, p := range []string{old, oldOpq} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s was left", p)
		}
	}
	if _, err := os.Stat(young); err != nil {
		t.Errorf("a young temporary file was removed: %v", err)
	}
}
