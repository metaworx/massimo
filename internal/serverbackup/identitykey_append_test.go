// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A backup that proves its record (it carries its own key file and is
// signed by the key derived from it, as any attacker's can be) that names
// this box's own current keys as replaced on purpose upgrades nothing of
// this box's: a genuine backup of this box is restored afterwards (no
// ErrKeyReplaced). What the backup appends, the keys that are new to this
// box, is counted in the plan, and its effects say so.
func TestProvedForeignRecordOnlyAppends(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	evil, r, keyFile := keyBox(t)
	victim := newRestoreSide(t)
	vk := victim.c.Store.Keys()
	vDER, err := vk.CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	vFP, _ := vk.Fingerprints()

	// a genuine backup of the victim, with its key file
	if _, err := victim.c.Store.AddUser(ctx, store.User{Name: "vera", Role: store.RoleOwner}, "vera's secret", 0); err != nil {
		t.Fatal(err)
	}
	genuine, _ := write(t, victim.c.Store, Inputs{KeyInBackups: true}, r)

	entry := func(kind string, pub []byte) store.FormerKey {
		return store.FormerKey{Kind: kind, PublicKey: base64.StdEncoding.EncodeToString(pub), Fingerprint: store.Fingerprint(pub), Day: "2026-12-01", Reason: store.FormerNewKey}
	}
	x1, _, _ := ed25519.GenerateKey(rand.Reader)
	x2, _, _ := ed25519.GenerateKey(rand.Reader)
	rec, _, _ := evil.KeyRecord(ctx)
	rec.Former = append(rec.Former, entry(store.KindSigning, vk.SigningPublic()), entry(store.KindCA, vDER), entry(store.KindSigning, x1), entry(store.KindSigning, x2))
	crafted := recordBackup(t, evil, r, rec, evil.Keys().Signing, evil.IdentityKeyBytes())

	o := RestoreOptions{File: crafted, Key: keyFile, Scopes: []string{ScopeUsers}}
	p, err := victim.c.Plan(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if p.Keys.FormerAdded != 2 {
		t.Errorf("the plan counts %d former keys, wanted 2", p.Keys.FormerAdded)
	}
	said := false
	for _, e := range p.Keys.Effects {
		said = said || strings.Contains(e, "former key")
	}
	if !said {
		t.Errorf("the plan's effects do not name the former keys: %q", p.Keys.Effects)
	}
	if _, err := victim.c.Restore(ctx, o); err != nil {
		t.Fatal(err)
	}
	st := reopenSide(t, victim)
	got, _, _ := st.KeyRecord(ctx)
	if !got.HasFormer(store.KeyFingerprints{Signing: store.Fingerprint(x1)}) || !got.HasFormer(store.KeyFingerprints{Signing: store.Fingerprint(x2)}) {
		t.Errorf("the keys that are new to the box were not appended: %+v", got.Former)
	}
	for _, f := range got.Former {
		if f.Reason == store.FormerNewKey && (f.Fingerprint == vFP.Signing || f.Fingerprint == vFP.CA) {
			t.Errorf("this box's own key was made new-key: %+v", f)
		}
	}

	// the genuine backup of the victim still restores
	cat := &Catalogue{Store: st, EnvFile: victim.env, Version: "v0.0.0-test", Location: victim.c.Location, Log: victim.c.Log}
	if _, err := cat.Restore(ctx, RestoreOptions{File: genuine, Key: keyFile, Scopes: []string{ScopeUsers}}); err != nil {
		if errors.Is(err, store.ErrKeyReplaced) {
			t.Fatalf("a genuine backup is refused as a replaced key: %v", err)
		}
		t.Fatal(err)
	}
}
