// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A sign-in with a one-time code that links another account at the provider
// settles the address the replaced one vouched for, and tells the user of
// the link and of the address.
func TestMailNoticeCodeSignInReplacingAnAccount(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	n := &noticeRig{addressRig: a, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	f := newFakeIdP(t)
	if _, err := n.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Name: "Family cloud", Issuer: f.srv.URL, ClientID: fakeClientID,
		ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	old, err := n.st.AddSubjectIdentity(t.Context(), a.ann.ID, "cloud", "old-sub", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmedBy(t, a.ann, old.ID, "ann@example.org")

	var shown struct {
		Code string `json:"setup_code"`
	}
	n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", "/api/v1/users/ann/second-factor/code", n.olgaSession, `{"replaces_password":true}`, n.olgaProof(t))), &shown)
	})
	got := n.told(t, func() {
		step := n.sec.passwordStepWith(t, "ann", shown.Code)
		started := n.sec.choose(t, step, map[string]any{"provider": "cloud", "redirect": n.ts.URL + "/"})
		confirm := back(t, step, f.grant(t, n.ts, started.text, map[string]any{"sub": "new-sub"})).Get("invite-back")
		done := n.sec.choose(t, step, map[string]any{"confirm": confirm, "link": true})
		if done.status != 200 || done.Token == "" {
			t.Fatalf("the link: %d %s", done.status, done.text)
		}
	})

	if e := n.stored(t, a.ann); e.Email != "" || e.Old != "ann@example.org" || !e.Removed || e.Identity != 0 || e.OldIdentity != 0 {
		t.Errorf("the address after the link: %+v", e)
	}
	got, released := releasesApart(t, got)
	n.want(t, got, "ann@example.org", atSignIn, []string{shown.Code, "new-sub", "old-sub"}, noticeAccountLinked, noticeAddressUnvouched)
	if !slices.Equal(released, []string{"ann@example.org"}) {
		t.Errorf("the release mail: to %v", released)
	}
}
