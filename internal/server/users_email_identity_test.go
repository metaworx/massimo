// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What a change of an identity asks where an address stands on it
// (providers_api.go; AP Mail v1.0, Block 6).

import (
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// An unlink that takes a verified address asks what a removal of the address
// asks; one that takes none asks nothing.
func TestEmailUnlinkAsksAsARemoval(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.roles(t)
	clerkKey, _ := keyWithPassword(t, a.st, "clerk", "clerk", "clerk's password 1")
	clerk := signedIn(t, a.st, "clerk")
	bob, bobs := keyWithPassword(t, a.st, "bob", store.RoleViewer, "bob's password 1")
	const v = "v@example.org"
	vouching := mailIdentityOf(t, a.st, a.ann.ID)
	if ok, err := a.st.ProviderEmail(t.Context(), a.ann.ID, vouching, v, a.clock.Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	other, err := a.st.AddSubjectIdentity(t.Context(), a.ann.ID, "idp", "another", 0)
	if err != nil {
		t.Fatal(err)
	}
	own := "/api/v1/me/profile/identities/"
	theirs := "/api/v1/users/ann/identities/"
	id := strconv.FormatInt(vouching, 10)

	if got := a.call(t, "DELETE", own+strconv.FormatInt(other.ID, 10), a.annSession, "", ""); got.status != 200 {
		t.Errorf("an identity no address stands on: %d %s", got.status, got.text)
	}
	for what, c := range map[string]struct{ path, bearer, code string }{
		"one's own, a session alone":   {own + id, a.annSession, "password_needed"},
		"one's own, a key alone":       {own + id, a.annKey, "password_needed"},
		"a holder of users":            {theirs + id, clerk, "password_needed"},
		"a holder of users, a key":     {theirs + id, clerkKey, "password_needed"},
		"another viewer":               {theirs + id, bob, "capability_required"},
		"the owner's session unproved": {theirs + id, a.olgaSession, "password_needed"},
	} {
		if got := a.call(t, "DELETE", c.path, c.bearer, "", ""); got.status != http.StatusForbidden || !strings.HasPrefix(got.code, c.code) {
			t.Errorf("%s: %d %s", what, got.status, got.text)
		}
		if e := a.stored(t, a.ann); e.Verified() != v {
			t.Fatalf("%s took the address: %+v", what, e)
		}
	}
	if got := a.call(t, "DELETE", own+id, a.annSession, "", proofFor(t, a.s, a.ann.ID)); got.status != 200 {
		t.Fatalf("with the password: %d %s", got.status, got.text)
	}
	if e := a.stored(t, a.ann); e.Verified() != "" || e.Old != v || !e.Removed {
		t.Errorf("after the unlink: %+v", e)
	}

	// the identity of the address before, too
	again := mailIdentityOf(t, a.st, bobs.ID)
	if ok, err := a.st.ProviderEmail(t.Context(), bobs.ID, again, v, a.clock.Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, err := a.st.SetEmail(t.Context(), bobs.ID, "", a.clock.Now(), bobs.ID); err != nil {
		t.Fatal(err)
	}
	if got := a.call(t, "DELETE", own+strconv.FormatInt(again, 10), signedIn(t, a.st, "bob"), "", ""); got.code != "password_needed" {
		t.Errorf("the address before's: %d %s", got.status, got.text)
	}
}

// A link confirmed in place of the identity an address stands on takes it,
// and asks for the password; a session that owes its factor makes neither.
func TestEmailLinkInItsPlaceAsksThePassword(t *testing.T) {
	t.Parallel()
	for what, keep := range map[string]bool{"not said": false, "kept": true} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			linkInPlace(t, keep)
		})
	}
}

// linkInPlace links another account in place of the one ben's address stands
// on, keeping the address or as the request says nothing.
func linkInPlace(t *testing.T, keep bool) {
	t.Helper()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	p := r.withProvider(t, "ben", store.RoleViewer)
	p.signIn(t, "ben@example.org")
	session := r.session(t, p.user, false)
	code, text := callAPI(t, r.ts, "POST", "/api/v1/users/ben/identities/link/idp-ben", session, `{"redirect": "`+r.ts.URL+`/"}`)
	if code != 200 {
		t.Fatalf("link start: %d %s", code, text)
	}
	run := p.f.grant(t, r.ts, text, map[string]any{"sub": "another"})
	pending, ok := strings.CutPrefix(run.fragment, "oidc-link-confirm=")
	if !ok {
		t.Fatalf("no confirmation: %+v", run)
	}
	path := "/api/v1/users/ben/identities/link/pending/" + pending
	if code, text := callAPI(t, r.ts, "GET", path, session, ""); code != 200 || !strings.Contains(squeezed(text), `"addresses":["ben@example.org"]`) {
		t.Fatalf("what the link replaces: %d %s", code, text)
	}
	if keep {
		path += "?remove_address=false"
	}
	if code, text := callAPI(t, r.ts, "POST", path, session, ""); code != 403 || answerCode(text) != "password_needed" {
		t.Fatalf("a session alone: %d %s", code, text)
	}
	if e := p.address(t); e.Verified() != "ben@example.org" {
		t.Fatalf("after the refusal: %+v", e)
	}
	resp, text := callWith(t, r.ts, "POST", path, session, "", map[string]string{ProofHeader: proofFor(t, r.s, p.user.ID)})
	if resp.StatusCode != 200 {
		t.Fatalf("with the password: %d %s", resp.StatusCode, text)
	}
	e := p.address(t)
	if keep && (e.Verified() != "ben@example.org" || e.Identity != 0 || e.Old != "") || !keep && (e.Verified() != "" || e.Old != "ben@example.org" || !e.Removed) {
		t.Errorf("after the link: %+v", e)
	}

	olaf, _ := r.withSecond(t, "olaf", store.RoleOwner)
	identity := mailIdentityOf(t, r.st, olaf.ID)
	if ok, err := r.st.ProviderEmail(t.Context(), olaf.ID, identity, "olaf@example.org", r.s.mailClock().Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	code, text = callAPI(t, r.ts, "DELETE", "/api/v1/me/profile/identities/"+strconv.FormatInt(identity, 10), r.session(t, olaf, false), "")
	if code != 403 || answerCode(text) != "2fa_full_session" {
		t.Errorf("a session that owes its factor: %d %s", code, text)
	}
}

// A link that confirms an address takes a session that gave the code, of a
// user who has a second factor, whatever their role needs.
func TestEmailVerifyNeedsTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.PublicURL, o.AuthFailures = linkPublic, 100 })
	u, _ := r.withSecond(t, "vic", store.RoleViewer)
	link, err := r.s.newMailLink(t.Context(), store.LinkVerify, u.ID, "vic@example.org", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"token":"` + strings.TrimPrefix(link, linkPublic+"#mail=") + `","purpose":"verify"}`
	if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, u, false), body); code != 403 || answerCode(text) != "2fa_full_session" {
		t.Errorf("without the code: %d %s", code, text)
	}
	// with it, let through to the act: that address does not wait
	if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, u, true), body); code != 404 {
		t.Errorf("with the code: %d %s", code, text)
	}
}

// A confirmation of the address starts its unverified count anew, and no
// other limit: the rows from before it still count into each class's own.
func TestMailConfirmationResetsTheUnverifiedCountAlone(t *testing.T) {
	t.Parallel()
	st := storekit.Open(t, t.TempDir())
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	q := outgoingMail{Kind: "test", To: "x@example.org", UserID: 1}
	filled := func(class store.MailClass, n int) []store.OutboxMail {
		return slices.Repeat([]store.OutboxMail{{Class: class, Recipient: q.To, UserID: 2, Created: now, State: store.MailSent, Reset: true}}, n)
	}
	for what, c := range map[string]struct {
		rows  []store.OutboxMail
		class store.MailClass
		over  bool
	}{
		"notices":       {filled(store.MailNotice, mailNoticesPerRecipient), store.MailNotice, true},
		"others":        {filled(store.MailNormal, mailPerRecipient), store.MailNormal, true},
		"resets":        {filled(store.MailReset, mailResetsPerRecipient), store.MailReset, true},
		"below a limit": {filled(store.MailNormal, mailPerRecipient-1), store.MailNormal, false},
	} {
		for _, verified := range []bool{true, false} {
			if got := overRecipient(st, c.rows, now.Add(-time.Hour), q, c.class, verified); got != c.over {
				t.Errorf("%s, verified %v: over %v", what, verified, got)
			}
		}
	}
}

// The server's start takes an address whose identity an older binary
// unlinked.
func TestEmailStartSweepsUnvouchedAddresses(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	o := storeOptions(t, dir, "secret")
	st := o.Store
	ann, err := st.AddUser(t.Context(), store.User{Name: "ann", Role: store.RoleViewer}, annPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := st.ProviderEmail(t.Context(), ann.ID, mailIdentityOf(t, st, ann.ID), "ann@example.org", time.Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	// as a binary does that knows no tie of the address to the identity
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir))+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(t.Context(), `UPDATE user_identities SET deleted_at = '2026-12-01T10:00:00.000Z'`); err != nil {
		t.Fatal(err)
	}
	startServer(t, withOptions(o))
	testkit.Eventually(t, "the address dropped at the start", func() bool {
		e, _, err := st.UserEmail(t.Context(), ann.ID)
		return err == nil && e.Email == ""
	})
}

// An unlink and a change of a provider remove the addresses or keep them as
// the request says: an unlink removes them where it says nothing, a change
// of a provider keeps them.
func TestEmailActionsAskWhetherTheAddressGoes(t *testing.T) {
	t.Parallel()
	const v = "v@example.org"
	for name, c := range map[string]struct {
		method, path, body string
		removed            bool
	}{
		"unlink":                   {"DELETE", "/api/v1/users/ann/identities/%d", "", true},
		"unlink, removed":          {"DELETE", "/api/v1/users/ann/identities/%d?remove_address=true", "", true},
		"unlink, kept":             {"DELETE", "/api/v1/users/ann/identities/%d?remove_address=false", "", false},
		"not counting":             {"PUT", "/api/v1/providers/idp", `{"email_counts":false}`, false},
		"not counting, removed":    {"PUT", "/api/v1/providers/idp", `{"email_counts":false,"remove_addresses":true}`, true},
		"another client, removed":  {"PUT", "/api/v1/providers/idp", `{"client_id":"other","remove_addresses":true}`, true},
		"another client":           {"PUT", "/api/v1/providers/idp", `{"client_id":"other"}`, false},
		"provider removed":         {"DELETE", "/api/v1/providers/idp", "", false},
		"provider removed, so too": {"DELETE", "/api/v1/providers/idp?remove_addresses=true", "", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAddress(t)
			// the store's clock is the machine's: the mail's one set to it, as
			// the two are one in a server
			a.clock.Add(time.Since(a.clock.Now()) + time.Minute)
			identity := mailIdentityOf(t, a.st, a.ann.ID)
			if ok, err := a.st.ProviderEmail(t.Context(), a.ann.ID, identity, v, a.clock.Now()); !ok || err != nil {
				t.Fatal(ok, err)
			}
			if got := a.call(t, "GET", "/api/v1/providers", "secret", "", ""); got.status != 200 || !strings.Contains(squeezed(got.text), `"confirmed_addresses":1`) {
				t.Errorf("the count: %d %s", got.status, got.text)
			}
			if got := a.call(t, "GET", "/api/v1/me/profile/identities", a.annSession, "", ""); got.status != 200 || !strings.Contains(squeezed(got.text), `"addresses":["`+v+`"]`) {
				t.Errorf("what stands on the identity: %d %s", got.status, got.text)
			}
			path := c.path
			if strings.Contains(path, "%d") {
				path = fmt.Sprintf(path, identity)
			}
			act := func() {
				if got := a.call(t, c.method, path, a.olgaSession, c.body, proofFor(t, a.s, a.olga.ID)); got.status != 200 {
					t.Fatalf("%d %s", got.status, got.text)
				}
			}
			if !c.removed {
				act()
				if e := a.stored(t, a.ann); e.Verified() != v || e.Identity != 0 || e.Old != "" || e.Removed {
					t.Errorf("kept: %+v", e)
				}
				return
			}
			// removed: its release mail goes, as after any removal
			a.mailed(t, v, act)
			if e := a.stored(t, a.ann); e.Verified() != "" || e.Old != v || !e.Removed || !slices.Equal(e.Receives(a.clock.Now()), []string{v}) {
				t.Errorf("removed: %+v", e)
			}
		})
	}
}

// A choice that is neither true nor false is refused, and nothing is done.
func TestEmailChoiceMustBeTrueOrFalse(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	identity := mailIdentityOf(t, a.st, a.ann.ID)
	for _, path := range []string{"/api/v1/users/ann/identities/" + strconv.FormatInt(identity, 10) + "?remove_address=no", "/api/v1/providers/idp?remove_addresses=1"} {
		if got := a.call(t, "DELETE", path, a.olgaSession, "", proofFor(t, a.s, a.olga.ID)); got.status != 400 {
			t.Errorf("%s: %d %s", path, got.status, got.text)
		}
	}
	if list, err := a.st.Identities(t.Context(), a.ann.ID); err != nil || len(list) != 1 {
		t.Errorf("identities: %v %v", list, err)
	}
}

// squeezed is a JSON answer without its layout.
func squeezed(text string) string { return strings.Join(strings.Fields(text), "") }
