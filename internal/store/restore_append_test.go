// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

// A backup's record, proved, only appends: an entry that names this box's
// own keys, current or just replaced (all public), as replaced on purpose
// touches nothing of this box's, and no later restore of this box's own
// key is refused for it. What is new to this box is appended, and
// FormerToAdd counts it, for the plan.
func TestRestoreFormerOnlyAppendsNewEntries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := open(t, t.TempDir())
	cur := s.Keys()
	curFP, _ := cur.Fingerprints()
	curDER, _ := cur.CAPublicDER()
	extra, _, _ := ed25519.GenerateKey(rand.Reader)

	rec, _, _ := a.s.KeyRecord(ctx)
	rec.Former = append(rec.Former,
		formerOf(KindSigning, cur.SigningPublic(), FormerNewKey), // this box's current keys, named as replaced
		formerOf(KindCA, curDER, FormerNewKey),
		formerOf(KindSigning, extra, FormerNodeKey))
	if err := a.s.writeKeyRecord(ctx, rec); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)
	taken, _ := a.s.Keys().Fingerprints()
	own, _, _ := s.KeyRecord(ctx)
	if n := len(FormerToAdd(own, rec, &curFP, taken, "2026-12-13")); n != 1 {
		t.Errorf("the plan's count of entries to add is %d, wanted 1 (the extra key)", n)
	}

	if _, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, MergeFormer: true, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.KeyRecord(ctx)
	for _, f := range got.Former {
		if f.Reason == FormerNewKey && (f.Fingerprint == curFP.Signing || f.Fingerprint == curFP.CA) {
			t.Errorf("this box's own key was upgraded: %+v", f)
		}
	}
	if got.replaced(curFP) {
		t.Error("this box's own keys are on its list of replaced keys: its genuine backups are refused")
	}
	if !got.has(KindSigning, Fingerprint(extra)) {
		t.Error("an entry new to this box was not appended")
	}
}
