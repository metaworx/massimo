// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// markedSession is a session of u on which its password was just entered.
func markedSession(t *testing.T, r secondRig, u store.User) string {
	t.Helper()
	session := r.session(t, u, false)
	tok, ok, err := r.st.TokenByHash(t.Context(), store.HashToken(session))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	state, err := r.st.CheckPasswordState(t.Context(), u.Name, secondPassword)
	if err != nil {
		t.Fatal(err)
	}
	r.s.marks.mark(tok.ID, r.s.askNow(), state)
	return session
}

// linkAnother takes ben's link of another account at its provider up to the
// confirmation, whose path it returns.
func linkAnother(t *testing.T, p providerUser, session string) string {
	t.Helper()
	code, text := callAPI(t, p.r.ts, "POST", "/api/v1/users/ben/identities/link/idp-ben", session, `{"redirect": "`+p.r.ts.URL+`/"}`)
	if code != 200 {
		t.Fatalf("link start: %d %s", code, text)
	}
	run := p.f.grant(t, p.r.ts, text, map[string]any{"sub": "another"})
	pending, ok := strings.CutPrefix(run.fragment, "oidc-link-confirm=")
	if !ok {
		t.Fatalf("no confirmation: %+v", run)
	}
	return "/api/v1/users/ben/identities/link/pending/" + pending
}

// A link that could give an account without an address its first one asks
// for the password itself: a session's mark would let whoever holds the
// session link an account of theirs, whose next sign-in sets the address.
// Where no address can come of it, the mark does.
func TestEmailLinkThatCouldFillTheAddressAsksThePassword(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		before func(t *testing.T, p providerUser)
		asked  bool
	}{
		"no address": {asked: true},
		"an address of its own, waiting": {before: func(t *testing.T, p providerUser) {
			if _, err := p.r.st.SetEmail(t.Context(), p.user.ID, "ben@example.org", p.r.s.mailClock().Now(), 0); err != nil {
				t.Fatal(err)
			}
		}},
		"the provider's address not counted": {before: func(t *testing.T, p providerUser) {
			if _, err := p.r.st.UpdateProvider(t.Context(), "idp-ben", func(a *store.AuthProvider) error { a.EmailNotCounted = true; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			p := r.withProvider(t, "ben", store.RoleViewer)
			if c.before != nil {
				c.before(t, p)
			}
			session := markedSession(t, r, p.user)
			path := linkAnother(t, p, session)
			code, text := callAPI(t, r.ts, "POST", path, session, "")
			if !c.asked {
				if code != 200 {
					t.Fatalf("on the mark: %d %s", code, text)
				}
				return
			}
			if code != 403 || answerCode(text) != "password_needed" {
				t.Fatalf("on the mark: %d %s", code, text)
			}
			resp, text := callWith(t, r.ts, "POST", path, session, "", map[string]string{ProofHeader: proofFor(t, r.s, p.user.ID)})
			if resp.StatusCode != 200 {
				t.Fatalf("with the password: %d %s", resp.StatusCode, text)
			}
		})
	}
}

// The same of an identity assigned to, or changed on, one's own account;
// another's is asked as any way in.
func TestEmailOwnIdentityThatCouldFillTheAddressAsksThePassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	p := r.withProvider(t, "olaf", store.RoleOwner)
	other := r.withProvider(t, "ben", store.RoleViewer)
	session := markedSession(t, r, p.user)
	const own = "/api/v1/users/olaf/identities"
	add := `{"provider":"idp-ben","email":"olaf@example.org"}`
	if code, text := callAPI(t, r.ts, "POST", own, session, add); code != 403 || answerCode(text) != "password_needed" {
		t.Fatalf("assigned on the mark: %d %s", code, text)
	}
	resp, text := callWith(t, r.ts, "POST", own, session, add, map[string]string{ProofHeader: proofFor(t, r.s, p.user.ID)})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("assigned with the password: %d %s", resp.StatusCode, text)
	}
	list, err := r.st.Identities(t.Context(), p.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	var unused int64
	for _, i := range list {
		if i.Email == "olaf@example.org" {
			unused = i.ID
		}
	}
	change := `{"email":"other@example.org"}`
	if code, text := callAPI(t, r.ts, "PUT", own+"/"+strconv.FormatInt(unused, 10), session, change); code != 403 || answerCode(text) != "password_needed" {
		t.Errorf("changed on the mark: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/users/ben/identities", session, `{"provider":"idp-olaf","email":"ben@example.org"}`); code != http.StatusCreated {
		t.Errorf("another's on the mark: %d %s (%s)", code, text, other.user.Name)
	}
}

// A scoped manager, who sets nobody's address, unlinks no identity that an
// address of another stands on.
func TestEmailScopedManagerDropsNoAddress(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	identity := mailIdentityOf(t, st, m.dave.ID)
	if ok, err := st.ProviderEmail(t.Context(), m.dave.ID, identity, "dave@example.org", m.s.mailClock().Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/dave/identities/"+strconv.FormatInt(identity, 10), m.miaSession, "")
	if code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("%d %s", code, text)
	}
	if e, _, err := st.UserEmail(t.Context(), m.dave.ID); err != nil || e.Verified() != "dave@example.org" {
		t.Errorf("dave's address: %+v %v", e, err)
	}
}

// vouchedBy takes no address of a provider whose addresses do not count.
func TestEmailNotCountedIsNotVouched(t *testing.T) {
	t.Parallel()
	claims := oidcClaims{Email: "ann@example.org", EmailVerified: []byte("true")}
	u := store.User{ID: 1}
	if vouchedBy(store.AuthProvider{Key: "idp"}, u, 1, claims) == nil {
		t.Fatal("a counted provider vouches for nothing")
	}
	if v := vouchedBy(store.AuthProvider{Key: "idp", EmailNotCounted: true}, u, 1, claims); v != nil {
		t.Errorf("%+v", v)
	}
}
