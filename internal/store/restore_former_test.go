// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// formerOf makes a record's entry for a public key, as another box's
// record would hold it.
func formerOf(kind string, pub []byte, reason string) FormerKey {
	return FormerKey{Kind: kind, PublicKey: base64.StdEncoding.EncodeToString(pub), Fingerprint: Fingerprint(pub), Day: "2026-11-01", Reason: reason}
}

// A restore takes the former keys of the backup's own record into this
// box's: the backup's node.key entry, its replaced keys. A backup's
// record only adds: an entry this box lists as replaced stays so, whatever
// reason the backup gives, and what the backup states of a fingerprint or
// a kind is not believed.
func TestRestoreMergesTheBackupsFormerKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	nodePub, _, _ := ed25519.GenerateKey(rand.Reader)
	replacedPub, _, _ := ed25519.GenerateKey(rand.Reader)
	weakPub, _, _ := ed25519.GenerateKey(rand.Reader)
	rec, _, _ := a.s.KeyRecord(ctx)
	rec.Former = append(rec.Former,
		formerOf(KindSigning, nodePub, FormerNodeKey),
		formerOf(KindSigning, replacedPub, FormerNewKey),
		formerOf(KindSigning, weakPub, FormerRestore),
		FormerKey{Kind: "other", PublicKey: "AAAA", Fingerprint: "SHA256:x", Reason: FormerNewKey},     // no kind of ours
		FormerKey{Kind: KindSigning, PublicKey: "AAAA", Fingerprint: "SHA256:y", Reason: FormerNewKey}, // not a key
		FormerKey{Kind: KindSigning, PublicKey: base64.StdEncoding.EncodeToString(nodePub), Fingerprint: "SHA256:stated", Day: "not a day", Reason: "made-up"})
	if err := a.s.writeKeyRecord(ctx, rec); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)

	s := open(t, t.TempDir())
	own, _, _ := s.KeyRecord(ctx)
	own.Former = append(own.Former, formerOf(KindSigning, weakPub, FormerNewKey)) // this box replaced it on purpose
	if err := s.writeKeyRecord(ctx, own); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, MergeFormer: true, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.KeyRecord(ctx)
	byFP := map[string]FormerKey{}
	for _, f := range got.Former {
		byFP[f.Fingerprint] = f
	}
	if f := byFP[Fingerprint(nodePub)]; f.Reason != FormerNodeKey || f.Day != "2026-11-01" {
		t.Errorf("the node.key entry: %+v", f)
	}
	if f := byFP[Fingerprint(replacedPub)]; f.Reason != FormerNewKey {
		t.Errorf("the replaced entry: %+v", f)
	}
	if f := byFP[Fingerprint(weakPub)]; f.Reason != FormerNewKey {
		t.Errorf("this box's replaced entry was weakened: %+v", f)
	}
	for fp, f := range byFP {
		if fp == "SHA256:stated" || f.Kind == "other" || fp == "SHA256:y" {
			t.Errorf("an entry believed as stated: %+v", f)
		}
	}
	// the key this box took is no former key of it
	taken, _ := a.s.Keys().Fingerprints()
	if got.has(KindSigning, taken.Signing) || got.has(KindCA, taken.CA) {
		t.Error("the key taken is listed as former")
	}
	// a key the backup's record lists as replaced is refused on this box
	if !got.replaced(KeyFingerprints{Signing: Fingerprint(replacedPub)}) {
		t.Error("the replaced key is not refused on this box")
	}
	// its public key is read back at the next start as a former signing key
	s.Close()
	setKey(t, s.dir, EncodeIdentityKey(a.s.IdentityKeyBytes()))
	if keys := openFresh(t, s.dir).NodeKeys(); len(keys) < 3 {
		t.Errorf("%d node keys at the next start", len(keys))
	}
}

// A backup adds at most maxFromBackup entries at a restore, and none to
// a record that holds maxFormerKeys; the keys the box replaces itself are
// always written, up to ownFormerKeys more, and a restore that would
// forget one is refused.
func TestRestoreBoundsTheFormerKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	rec, _, _ := a.s.KeyRecord(ctx)
	for range 4 * maxFromBackup {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		rec.Former = append(rec.Former, formerOf(KindSigning, pub, FormerRestore))
	}
	if err := a.s.writeKeyRecord(ctx, rec); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)
	take := RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, MergeFormer: true, SourceKey: a.s.IdentityKeyBytes()}
	s := open(t, t.TempDir())
	before, _, _ := s.KeyRecord(ctx)
	if _, err := s.Restore(ctx, take); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.KeyRecord(ctx)
	// the box's own two (its signing key and CA key) and at most 50 more
	if added := len(got.Former) - len(before.Former); added < 2 || added > 2+maxFromBackup {
		t.Errorf("%d entries added", added)
	}

	// a full record takes nothing from a backup, and keeps the box's own
	full := open(t, t.TempDir())
	own, _, _ := full.KeyRecord(ctx)
	for range maxFormerKeys {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		own.Former = append(own.Former, formerOf(KindSigning, pub, FormerRestore))
	}
	if err := full.writeKeyRecord(ctx, own); err != nil {
		t.Fatal(err)
	}
	if _, err := full.Restore(ctx, take); err != nil {
		t.Fatalf("a full record: %v", err)
	}
	after, _, _ := full.KeyRecord(ctx)
	if len(after.Former) != len(own.Former)+2 {
		t.Errorf("%d entries, was %d: the backup added, or the box's own were not kept", len(after.Former), len(own.Former))
	}

	// no room for the box's own: refused, and nothing changed
	over := open(t, t.TempDir())
	rec2, _, _ := over.KeyRecord(ctx)
	for range maxFormerKeys + ownFormerKeys {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		rec2.Former = append(rec2.Former, formerOf(KindSigning, pub, FormerRestore))
	}
	if err := over.writeKeyRecord(ctx, rec2); err != nil {
		t.Fatal(err)
	}
	if _, err := over.Restore(ctx, take); !errors.Is(err, ErrFormerFull) {
		t.Fatalf("a record without room: %v", err)
	}
	if rows(t, over, "users") != 0 {
		t.Error("a refused restore changed the store")
	}
}

// A backup whose record names another key than the one taken is not
// merged, and without MergeFormer (the caller's proof) no record is.
func TestRestoreMergesOnlyWhereTold(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	stray, _, _ := ed25519.GenerateKey(rand.Reader)
	rec, _, _ := a.s.KeyRecord(ctx)
	rec.Former = append(rec.Former, formerOf(KindSigning, stray, FormerNewKey))
	if err := a.s.writeKeyRecord(ctx, rec); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := s.KeyRecord(ctx); got.has(KindSigning, Fingerprint(stray)) {
		t.Error("a record not proved was merged")
	}

	// a record that names another key
	bad := newRestoreBox(t)
	rec2, _, _ := bad.s.KeyRecord(ctx)
	rec2.Former = append(rec2.Former, formerOf(KindSigning, stray, FormerNewKey))
	rec2.KeyFingerprints.CA = "SHA256:another"
	if err := bad.s.writeKeyRecord(ctx, rec2); err != nil {
		t.Fatal(err)
	}
	from2 := backupDir(t, bad.s)
	s2 := open(t, t.TempDir())
	if _, err := s2.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from2, TakeKey: true, MergeFormer: true, SourceKey: bad.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := s2.KeyRecord(ctx); got.has(KindSigning, Fingerprint(stray)) {
		t.Error("the list of a record that names another key was merged")
	}

	// no key taken: no record changes, whatever is asked
	b := open(t, t.TempDir())
	was, _, _ := b.KeyRecord(ctx)
	if _, err := b.Restore(ctx, RestoreSelection{Scopes: []string{ScopeIdentity}, Source: from, SourceKey: a.s.IdentityKeyBytes(), MergeFormer: true}); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := b.KeyRecord(ctx); len(got.Former) != len(was.Former) || got.KeyFingerprints != was.KeyFingerprints {
		t.Errorf("record %+v, was %+v", got, was)
	}
}

// A restore of rows with sealed values from a backup whose key file is
// not known is refused, in the plan and in the restore, and changes
// nothing; a backup whose rows hold none restores as before.
func TestRestoreRefusesSealedRowsWithoutTheKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		if err := os.Remove(filepath.Join(from, name)); err != nil {
			t.Fatal(err)
		}
	}
	s := open(t, t.TempDir())
	for _, dry := range []bool{true, false} {
		_, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings, ScopeIntegrations}, Source: from, DryRun: dry})
		if !errors.Is(err, ErrRestoreNoSourceKey) {
			t.Errorf("dry %v: %v", dry, err)
		}
	}
	if raw, ok, _ := s.Setting(ctx, "poll_interval"); ok {
		t.Errorf("a refused restore changed the settings: %s", raw)
	}
	// the key named makes it restore
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Errorf("with the key: %v", err)
	}
	// a backup without a sealed value needs none
	plain := open(t, t.TempDir())
	if err := plain.SetSetting(ctx, "poll_interval", "30s"); err != nil {
		t.Fatal(err)
	}
	pfrom := backupDir(t, plain)
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		os.Remove(filepath.Join(pfrom, name))
	}
	if rep, err := open(t, t.TempDir()).Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: pfrom}); err != nil || rep.Lost != 0 {
		t.Errorf("a backup with no sealed value: %v, lost %d", err, rep.Lost)
	}
}
