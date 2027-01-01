// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The link to the address before that drops it at once (users_email_release.go;
// AP Mail v1.0, Block 6).

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// confirmed has ann set address and redeem the link mailed to it; where an
// address before is left, it returns the token of the release link mailed to
// old and that mail's text.
func (a *addressRig) confirmed(t *testing.T, address, old string) (release, text string) {
	t.Helper()
	token := a.mailed(t, address, func() {
		if got := a.own(t, address); got.status != 200 || got.EmailMail != emailMailSent {
			t.Fatalf("set %s: %d %s", address, got.status, got.text)
		}
	})
	redeem := func() {
		if code, why := a.redeem(t, a.annSession, token); code != 204 {
			t.Fatalf("confirm %s: %d %s", address, code, why)
		}
	}
	if old == "" {
		redeem()
		return "", ""
	}
	return a.linkMailed(t, old, redeem)
}

// releaseCall opens or redeems a release link.
func (a *addressRig) releaseCall(t *testing.T, route, bearer, token string) (int, string) {
	t.Helper()
	body := `{"token":"` + token + `"`
	if route == redeemRoute {
		body += `,"purpose":"release"`
	}
	return callAPI(t, a.ts, "POST", route, bearer, body+"}")
}

func TestEmailReleaseDropsTheOldAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	const v, b, c = "v@example.org", "b@example.org", "c@example.org"
	a.confirmed(t, v, "")
	a.clock.Add(time.Hour)
	if n := len(a.fake.Messages()); n != 1 {
		t.Fatalf("a first address: %d mails, want the verification alone", n)
	}
	first, text := a.confirmed(t, b, v)
	until := a.clock.Now().Add(7 * 24 * time.Hour)
	for _, want := range []string{"was replaced by another one", "may have told you so", "ann", until.Format("2006-01-02")} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in %q", want, text)
		}
	}
	if strings.Contains(text, b) {
		t.Errorf("the new address in the mail to the old: %q", text)
	}
	// a further change: a fresh link to V, the earlier one void
	a.clock.Add(time.Hour)
	second, _ := a.confirmed(t, c, v)
	if code, body := a.releaseCall(t, openRoute, "", first); code != 404 {
		t.Errorf("the link before: %d %s", code, body)
	}
	changed := a.stored(t, a.ann).ChangedSince()
	for range 2 { // open consumes nothing
		code, body := a.releaseCall(t, openRoute, "", second)
		if code != 200 || !strings.Contains(body, v) || !strings.Contains(body, `"ann"`) || strings.Contains(body, c) || !strings.Contains(body, "release") {
			t.Fatalf("open: %d %s", code, body)
		}
	}
	for what, bearer := range map[string]string{"no session": "", "an API key": a.annKey, "a manager's key": a.olgaKey, "a manager's session": a.olgaSession, "a key's session": a.keySession(t, a.annKey)} {
		if code, body := a.releaseCall(t, redeemRoute, bearer, second); code != 403 {
			t.Errorf("%s: %d %s", what, code, body)
		}
	}
	a.clock.Add(time.Minute)
	if code, body := a.releaseCall(t, redeemRoute, a.annSession, second); code != 204 {
		t.Fatalf("release: %d %s", code, body)
	}
	e, now := a.stored(t, a.ann), a.clock.Now()
	if e.Old != "" || e.Receiving(v, now) || len(e.Receives(now)) != 1 || !e.ChangedSince().Equal(changed) {
		t.Errorf("released: %+v, changed %v", e, changed)
	}
	for _, m := range a.rows(t) {
		if m.Recipient == v {
			t.Errorf("the outbox keeps the address released: %d", m.ID)
		}
	}
	if code, body := a.releaseCall(t, redeemRoute, a.annSession, second); code != 404 {
		t.Errorf("again: %d %s", code, body)
	}
	a.noAddress(t)
}

// After a removal the link leaves no address at all; past the old
// address's time it opens nothing, and a disabled user gets neither mail nor
// link.
func TestEmailReleaseAfterARemovalAndItsEnd(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	const v = "v@example.org"
	a.confirmed(t, v, "")
	remove := func() {
		if got := a.own(t, ""); got.status != 200 {
			t.Fatalf("remove: %d %s", got.status, got.text)
		}
	}
	token, text := a.linkMailed(t, v, remove)
	if !strings.Contains(text, "was removed on") {
		t.Errorf("the removal's text: %q", text)
	}
	if code, body := a.releaseCall(t, redeemRoute, a.annSession, token); code != 204 {
		t.Fatalf("release: %d %s", code, body)
	}
	if e := a.stored(t, a.ann); len(e.Receives(a.clock.Now())) != 0 || !e.Removed {
		t.Errorf("after a removal and a release: %+v", e)
	}

	a.clock.Add(25 * time.Hour)
	a.confirmed(t, v, "")
	token = a.mailed(t, v, remove)
	a.clock.Add(7 * 24 * time.Hour)
	if code, body := a.releaseCall(t, openRoute, "", token); code != 404 {
		t.Errorf("past its end: %d %s", code, body)
	}

	a.confirmed(t, v, "")
	if _, err := a.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	before := len(a.rows(t))
	if _, err := a.st.SetEmail(t.Context(), a.ann.ID, "", a.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	a.s.wakeMail()
	testkit.Eventually(t, "the due ended", func() bool {
		due, err := a.st.ReleaseDue(t.Context())
		return err == nil && len(due) == 0
	})
	if n := len(a.rows(t)); n != before {
		t.Errorf("a mail for a disabled user: %d rows, %d before", n, before)
	}
}

// A user with a second factor drops the address from a session that gave it
// alone, whatever their role needs.
func TestEmailReleaseNeedsTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.PublicURL, o.AuthFailures = linkPublic, 100 })
	for _, role := range []string{store.RoleOwner, store.RoleViewer} {
		u, _ := r.withSecond(t, "u-"+role, role)
		link, err := r.s.newMailLink(t.Context(), store.LinkRelease, u.ID, "old@example.org", time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"token":"` + strings.TrimPrefix(link, linkPublic+"#mail=") + `","purpose":"release"}`
		if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, u, false), body); code != 403 || answerCode(text) != "2fa_full_session" {
			t.Errorf("%s without the code: %d %s", role, code, text)
		}
		// a full one is let through, to the act: the address is not theirs
		if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, u, true), body); code != 404 {
			t.Errorf("%s with the code: %d %s", role, code, text)
		}
	}
}

// One address gets two release mails a day.
func TestEmailReleaseTwoADay(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	const v = "v@example.org"
	if _, err := a.st.ProviderEmail(t.Context(), a.ann.ID, mailIdentityOf(t, a.st, a.ann.ID), v, a.clock.Now()); err != nil {
		t.Fatal(err)
	}
	released := func() int {
		n := 0
		for _, m := range a.rows(t) {
			if m.Kind == kindReleaseMail {
				n++
			}
		}
		return n
	}
	for i, address := range []string{"a@example.org", "", "b@example.org", ""} {
		if address != "" {
			// a change of the account's address, as its link would
			if _, err := a.st.SetEmail(t.Context(), a.ann.ID, address, a.clock.Now(), a.ann.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := a.st.ProviderEmail(t.Context(), a.ann.ID, mailIdentityOf(t, a.st, a.ann.ID), address, a.clock.Now()); err != nil {
				t.Fatal(err)
			}
		} else if _, err := a.st.SetEmail(t.Context(), a.ann.ID, "", a.clock.Now(), a.ann.ID); err != nil {
			t.Fatal(err)
		}
		a.clock.Add(time.Minute)
		// a mail held back shows nothing: two waits of the worker, so that a
		// pass begun after the change has ended before the clock moves on
		a.step(t, "the change", a.s.wakeMail)
		a.step(t, "a pass after the change", a.s.wakeMail)
		// past the day's two, the mail stays due
		testkit.Eventually(t, "the release mail handled", func() bool {
			due, err := a.st.ReleaseDue(t.Context())
			return err == nil && (len(due) == 0) == (i < releasePerDay) && len(a.fake.Messages()) == released()
		})
		if got, want := released(), min(i+1, releasePerDay); got != want {
			t.Errorf("change %d: %d release mails, want %d", i+1, got, want)
		}
	}
	// once the day has room, the old address gets its link
	a.clock.Add(25 * time.Hour)
	a.s.wakeMail()
	testkit.Eventually(t, "the release mail that was held back", func() bool {
		due, err := a.st.ReleaseDue(t.Context())
		return err == nil && len(due) == 0 && released() == releasePerDay+1
	})
}

// With mail off or no public address the release mail stays due, and goes
// once both are there.
func TestEmailReleaseWaitsForMail(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		public string
		off    bool
	}{"mail off": {linkPublic, true}, "no public address": {"", false}} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			a := startAddress(t, func(o *Options) { o.PublicURL = c.public })
			mailOn := func(on bool) {
				t.Helper()
				if _, _, err := a.st.SetMail(t.Context(), func(m *store.Mail) error { m.On = on; return nil }, nil, 0); err != nil {
					t.Fatal(err)
				}
			}
			mailOn(!c.off)
			identity := mailIdentityOf(t, a.st, a.ann.ID)
			for _, address := range []string{"v@example.org", ""} {
				var err error
				if address != "" {
					_, err = a.st.ProviderEmail(t.Context(), a.ann.ID, identity, address, a.clock.Now())
				} else {
					_, err = a.st.SetEmail(t.Context(), a.ann.ID, "", a.clock.Now(), a.ann.ID)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			// two passes: one may have begun before the writes
			a.step(t, "a pass", a.s.wakeMail)
			a.step(t, "a second pass", a.s.wakeMail)
			if due, err := a.st.ReleaseDue(t.Context()); err != nil || len(due) != 1 {
				t.Fatalf("due: %v %v", due, err)
			}
			if !c.off {
				return
			}
			mailOn(true)
			a.s.mailChanged()
			testkit.Eventually(t, "the release mail", func() bool {
				due, err := a.st.ReleaseDue(t.Context())
				return err == nil && len(due) == 0 && len(a.fake.Messages()) == 1
			})
		})
	}
}

// A link to the address before lives as long as that address still lasts,
// not seven days anew, and the profile names that address also while a
// verified one stands.
func TestEmailReleaseLinkLivesAsLongAsTheOldAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	const v = "v@example.org"
	a.confirmed(t, v, "")
	a.clock.Add(time.Hour)
	a.confirmed(t, "b@example.org", v)
	a.clock.Add(3 * 24 * time.Hour)
	second, _ := a.confirmed(t, "c@example.org", v)
	if got := a.call(t, "GET", ownRoute, a.annSession, "", ""); got.status != 200 || !strings.Contains(got.text, `"email_kept": "`+v+`"`) {
		t.Errorf("the profile: %d %s", got.status, got.text)
	}
	a.clock.Add(4*24*time.Hour - time.Second)
	if code, body := a.releaseCall(t, openRoute, "", second); code != 200 {
		t.Errorf("before the old address's end: %d %s", code, body)
	}
	a.clock.Add(time.Second)
	if code, body := a.releaseCall(t, openRoute, "", second); code != 404 {
		t.Errorf("at its end: %d %s", code, body)
	}
}

// The address before gets the security notices and the release mail alone,
// after a change and a removal and after a removal alone: it is not the
// account's, so no reset and no other mail goes to it, and the account has
// no address once the current one is removed.
func TestEmailAddressBeforeGetsNoticesOnly(t *testing.T) {
	t.Parallel()
	const v = "v@example.org"
	for name, changed := range map[string]bool{"changed and removed": true, "removed": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAddress(t)
			a.confirmed(t, v, "")
			if changed {
				a.clock.Add(time.Hour)
				a.confirmed(t, "a@example.org", v)
			}
			a.clock.Add(time.Hour)
			a.mailed(t, v, func() { a.own(t, "") })
			e, now := a.stored(t, a.ann), a.clock.Now()
			if e.InEffect(now) != "" || !slices.Equal(e.Receives(now), []string{v}) {
				t.Fatalf("after the removal: %+v", e)
			}
			queue := func(kind string) mailQueueResult {
				got, err := a.s.queueMail(t.Context(), outgoingMail{Kind: kind, To: v, UserID: a.ann.ID, Subject: kind, Body: "text"})
				if err != nil {
					t.Fatal(err)
				}
				return got
			}
			if got := queue("reset"); got != mailUnverified {
				t.Errorf("a reset to the address before: %v", got)
			}
			if got := queue("notice"); got != mailQueued {
				t.Errorf("a notice to the address before: %v", got)
			}
		})
	}
}

// A clock that reads a little before the time the store wrote, as one set
// back does, still sends the release mail: the link lives the seven days at
// most.
func TestEmailReleaseWithTheClockSetBack(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	const v = "v@example.org"
	a.confirmed(t, v, "")
	if _, err := a.st.SetEmail(t.Context(), a.ann.ID, "", a.clock.Now().Add(time.Minute), a.ann.ID); err != nil {
		t.Fatal(err)
	}
	token := a.mailed(t, v, a.s.wakeMail)
	if code, body := a.releaseCall(t, openRoute, "", token); code != 200 {
		t.Errorf("the link: %d %s", code, body)
	}
}

// An address before with no end gets no link: nothing is queued, and nothing
// fails.
func TestReleaseOfAnOpenEntrySendsNothing(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	if _, err := r.st.ConfirmAddressesAgain(t.Context()); err != nil {
		t.Fatal(err)
	}
	e, ok, err := r.st.UserEmail(t.Context(), r.ann.ID)
	if err != nil || !ok || !e.OldOpen() {
		t.Fatalf("%v %v %+v", ok, err, e)
	}
	had := len(r.rows(t))
	if err := r.s.sendRelease(t.Context(), r.ann.ID, e); err != nil {
		t.Fatal(err)
	}
	if n := len(r.rows(t)); n != had {
		t.Errorf("%d mails queued", n-had)
	}
}
