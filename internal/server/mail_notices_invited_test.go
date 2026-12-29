// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A guest without a password who is invited again is mailed of the new code
// in words that hold for it: no password beside it, none removed or to
// change.
func TestMailNoticeInvitationRenewed(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	if _, err := n.st.AddApartment(t.Context(), store.Apartment{Key: "a1", Name: "Flat a1", TimeZone: "UTC"}, 0); err != nil {
		t.Fatal(err)
	}
	body := inviting("gus", []map[string]any{entry("a1", 1, 4)}, nil)
	n.ok(t, 201, "POST", "/api/v1/invitations", n.olgaSession, body, n.olgaProof(t))
	n.s.notices.Wait()
	gus, ok, err := n.st.User(t.Context(), "gus")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	// a confirmed address that is the guest's own, and no provider left
	identity := mailIdentityOf(t, n.st, gus.ID)
	n.confirmedBy(t, gus, identity, "gus@example.org")
	if err := n.st.DeleteIdentity(t.Context(), gus.ID, identity, store.AddressKeep); err != nil {
		t.Fatal(err)
	}
	n.releasesSent(t)

	got := n.told(t, func() {
		n.ok(t, 200, "POST", "/api/v1/invitations", n.olgaSession, body, n.olgaProof(t))
	})
	en := mailTables(t)["en"]
	if len(got) != 1 || got[0].to != "gus@example.org" || got[0].subject != en["mail.notice_code_invited.subject"] {
		t.Fatalf("notices %+v", got)
	}
	text := got[0].body
	for _, want := range []string{en["mail.notice_code_invited.intro"], "“gus”", "Done by: “olga”"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in %q", want, text)
		}
	}
	for _, untrue := range []string{en["mail.notice_code_given.intro"], en["mail.notice_code_password.intro"], en["mail.notice.check"]} {
		if strings.Contains(text, untrue) {
			t.Errorf("%q in %q", untrue, text)
		}
	}
}
