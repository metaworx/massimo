// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
)

// A restore of users and sign-in takes the key file's keys into the
// record: the box's former CA key and signing key are listed with the
// reason restore, the record names the new keys, and the warning's state
// and the record's own flag stay the box's.
func TestRestoreTakesTheKeyIntoTheRecord(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	was := s.Keys()
	wasFP, _ := was.Fingerprints()
	if _, err := s.NoteKeyInBackups(ctx, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RaiseKeyWarning(ctx, OccasionFirstStart); err != nil {
		t.Fatal(err)
	}
	key := a.s.IdentityKeyBytes()
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, SourceKey: key}); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := s.KeyRecord(ctx)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	newFP, _ := a.s.Keys().Fingerprints()
	if rec.KeyFingerprints != newFP {
		t.Errorf("the record names %+v, the key file's are %+v", rec.KeyFingerprints, newFP)
	}
	if !rec.has(KindSigning, wasFP.Signing) || !rec.has(KindCA, wasFP.CA) {
		t.Errorf("former keys %+v", rec.Former)
	}
	for _, f := range rec.Former {
		if f.Reason != FormerRestore || f.Day == "" {
			t.Errorf("former key %+v, reason %q wanted", f, FormerRestore)
		}
	}
	if !rec.KeyInBackups {
		t.Error("a restore took the box's option out of the record")
	}
	if w, _ := s.KeyWarning(ctx); !w.Open {
		t.Error("a restore settled the box's warning")
	}
	// a restore of the same key again, after the start that reads it, lists
	// nothing twice
	s = reopen(t, s, from)
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, SourceKey: key}); err != nil {
		t.Fatal(err)
	}
	if again, _, _ := s.KeyRecord(ctx); len(again.Former) != len(rec.Former) {
		t.Errorf("former keys %+v, then %+v", rec.Former, again.Former)
	}
}

// A key the box's record lists as replaced on purpose (new-key) is
// refused by a restore from any source, in the plan too, and nothing is
// changed.
func TestRestoreRefusesAReplacedKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	rec, _, _ := s.KeyRecord(ctx)
	fp, _ := a.s.Keys().Fingerprints()
	rec.Former = append(rec.Former, FormerKey{Kind: KindCA, PublicKey: "x", Fingerprint: fp.CA, Day: "2026-12-13", Reason: FormerNewKey})
	if err := s.writeKeyRecord(ctx, rec); err != nil {
		t.Fatal(err)
	}
	key := a.s.IdentityKeyBytes()
	for _, dry := range []bool{true, false} {
		_, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, SourceKey: key, DryRun: dry})
		if !errors.Is(err, ErrKeyReplaced) {
			t.Errorf("dry %v: %v", dry, err)
		}
	}
	if rows(t, s, "users") != 0 || rows(t, s, "cubes") != 0 {
		t.Error("a refused restore changed the store")
	}
	// without users and sign-in no key is taken, so the list does not matter
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Errorf("a restore without the key: %v", err)
	}
}
