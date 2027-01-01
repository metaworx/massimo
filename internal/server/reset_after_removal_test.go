// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Reset by mail after all passwords were removed (reset_after_removal.go,
// mail_reset.go; AP IncidentTools v1.4, Block 13).

import (
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// confirmedAt is when ann's address in effect was confirmed or last changed.
func (r *mailResetRig) confirmedAt(t *testing.T) time.Time {
	t.Helper()
	e, ok, err := r.st.UserEmail(t.Context(), r.ann.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return e.SettledAt()
}

// removeAll removes every password with the choice, as the command does.
func (r *mailResetRig) removeAll(t *testing.T, c store.ResetChoice) {
	t.Helper()
	if _, err := r.st.RemoveAllPasswordsChoosing(t.Context(), c); err != nil {
		t.Fatal(err)
	}
}

// A user whose password a removal took resets it by mail with an address
// confirmed before the cut-off; the new password ends the mark, and the link
// works once.
func TestResetAfterRemovalByMail(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.removeAll(t, store.ResetChoice{Before: r.confirmedAt(t).Add(time.Second)})
	if r.signsIn(t, annPassword) {
		t.Fatal("the removed password signs in")
	}
	token := r.link(t, "ann", "ann@example.org")
	if code, text := r.open(token); code != 200 {
		t.Fatalf("open: %d %s", code, text)
	}
	if code, text := r.redeem(token); code != 204 {
		t.Fatalf("redeem: %d %s", code, text)
	}
	if !r.signsIn(t, resetPassword) {
		t.Error("the new password does not sign in")
	}
	f, _, err := r.st.ResetFacts(t.Context(), r.ann.ID)
	if err != nil || !f.ResetBefore.IsZero() || !f.User.HasPassword {
		t.Errorf("after the reset: %v %+v", err, f.ResetBefore)
	}
	code, text := r.redeem(token)
	r.gone(t, "a second time", code, text)
}

// Who of the removed passwords' users is mailed a link: one and the same
// answer for every kind of account.
func TestResetAfterRemovalWhoIsAdmitted(t *testing.T) {
	t.Parallel()
	confirmAgain := func(t *testing.T, r *mailResetRig) {
		t.Helper()
		if _, err := r.st.ConfirmAddressesAgain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	// after is a removal whose cut-off admits ann's address as it is now
	after := func(t *testing.T, r *mailResetRig) {
		t.Helper()
		r.removeAll(t, store.ResetChoice{Before: r.confirmedAt(t).Add(time.Second)})
	}
	for name, c := range map[string]struct {
		act    func(t *testing.T, r *mailResetRig)
		mailed bool
	}{
		"confirmed just before the cut-off": {after, true},
		"confirmed at the cut-off": {func(t *testing.T, r *mailResetRig) {
			r.removeAll(t, store.ResetChoice{Before: r.confirmedAt(t)})
		}, false},
		"no reset by mail": {func(t *testing.T, r *mailResetRig) { r.removeAll(t, store.ResetChoice{Off: true}) }, false},
		"changed after the removal": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			r.advance(t, time.Hour)
			r.changeAddress(t, "ann2@example.org")
			r.advance(t, resetHold+time.Hour)
		}, false},
		"set back to be confirmed": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			confirmAgain(t, r)
		}, false},
		"confirmed again after the removal": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			confirmAgain(t, r)
			r.advance(t, time.Hour)
			r.changeAddress(t, "ann@example.org")
			r.advance(t, resetHold+time.Hour)
		}, false},
		"the reset off and then on": {func(t *testing.T, r *mailResetRig) {
			r.put(t, `{"reset":false}`)
			after(t, r)
			r.put(t, `{"reset":true}`)
		}, true},
		"a role left out": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			r.put(t, `{"reset_excluded":["viewer"]}`)
		}, false},
		"an owner": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			if _, err := r.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.Role = store.RoleOwner; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}, false},
		"a factor the role needs and ann has none": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			f, _, err := r.st.ResetFacts(t.Context(), r.ann.ID)
			if err != nil || len(f.Role.Capabilities) == 0 {
				t.Fatal(err, f.Role)
			}
			if err := r.st.SetCapabilitySecondFactor(t.Context(), f.Role.Capabilities[0], true, 0); err != nil {
				t.Fatal(err)
			}
		}, false},
		"removed on purpose since": {func(t *testing.T, r *mailResetRig) {
			after(t, r)
			if err := r.st.SetPassword(t.Context(), "ann", "", 0); err != nil {
				t.Fatal(err)
			}
		}, false},
		"never had a password": {func(t *testing.T, r *mailResetRig) {
			if err := r.st.SetPassword(t.Context(), "ann", "", 0); err != nil {
				t.Fatal(err)
			}
			after(t, r)
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startMailReset(t)
			_, unknown := r.ask(t, "nobody")
			c.act(t, r)
			had := len(r.resetMails(t))
			code, text := r.ask(t, "ann")
			if code != 202 || text != unknown {
				t.Errorf("%d %q, want 202 and %q", code, text, unknown)
			}
			if mailed := len(r.resetMails(t)) > had; mailed != c.mailed {
				t.Errorf("mailed %v, want %v", mailed, c.mailed)
			}
		})
	}
}

// confirmedLately gives ann the address address, confirmed eight days ago, so
// that the one before it lasts no longer.
func (r *mailResetRig) confirmedLately(t *testing.T, address string) {
	t.Helper()
	const ago = 8 * 24 * time.Hour
	r.clock.Add(time.Since(r.clock.Now()) - ago)
	r.changeAddress(t, address)
	r.clock.Add(ago)
}

// An address confirmed shortly before a removal resets nothing by mail, also
// not once the user has a password again, until the user confirms it from a
// signed-in session (D30-A).
func TestResetAfterRemovalWaitsForAConfirmation(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.confirmedLately(t, "ann2@example.org")
	_, unknown := r.ask(t, "nobody")
	refused := func(when string) {
		t.Helper()
		had := len(r.resetMails(t))
		if code, text := r.ask(t, "ann"); code != 202 || text != unknown {
			t.Errorf("%s: %d %q, want 202 and %q", when, code, text, unknown)
		}
		if len(r.resetMails(t)) != had {
			t.Errorf("%s: a reset mail", when)
		}
	}
	r.removeAll(t, store.ResetChoice{})
	refused("after the removal")
	// as a manager's one-time code and the password chosen with it
	if _, _, err := r.st.GivePasswordCode(t.Context(), r.ann.ID, 0); err != nil {
		t.Fatal(err)
	}
	if err := r.st.SetPassword(t.Context(), "ann", annPassword, 0); err != nil {
		t.Fatal(err)
	}
	refused("with a password again")
	r.advance(t, resetHold+time.Hour)
	refused("a day later")
	r.annSession = passwordSignIn(t, r.ts, "ann", annPassword)
	r.verify(t, "ann2@example.org")
	r.advance(t, resetHold+time.Hour)
	token := r.link(t, "ann", "ann2@example.org")
	if code, text := r.redeem(token); code != 204 {
		t.Fatalf("redeem: %d %s", code, text)
	}
}

// The notice of a removal reaches an address the removal set back.
func TestMailInvalidatedReachesAnAddressSetBack(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	(&mailResetRig{n}).confirmedLately(t, "ann2@example.org")
	var secrets []string
	got := n.told(t, func() {
		for _, o := range n.stepped(t, store.StepPasswords).Owners {
			secrets = append(secrets, o.Code)
		}
		n.s.tellInvalidated(t.Context())
	})
	if e, _, err := n.st.UserEmail(t.Context(), n.ann.ID); err != nil || e.Verified() != "" || e.Pending != "ann2@example.org" {
		t.Fatalf("not set back: %+v %v", e, err)
	}
	n.invalidated(t, got, store.StepPasswords, secrets, "ann2@example.org")
}

// A link made is judged again when it is opened and redeemed: what ends the
// mark or the admission meanwhile ends the link.
func TestResetAfterRemovalLinkJudgedAgain(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.removeAll(t, store.ResetChoice{Before: r.confirmedAt(t).Add(time.Second)})
	token := r.link(t, "ann", "ann@example.org")
	// a second removal, with no reset: the link is void
	r.removeAll(t, store.ResetChoice{Off: true})
	code, text := r.open(token)
	r.gone(t, "open after a second removal", code, text)
	code, text = r.redeem(token)
	r.gone(t, "redeem after a second removal", code, text)
}

// The two steps and the plan count who the reset admits, and refuse the
// choice where it does not belong; the audit's row and the log's line hold
// the cut-off and the count.
func TestResetAfterRemovalRoutes(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t, manyFailures)
	mine := passwordSignIn(t, r.ts, "anna", switchPassword)
	keyWithPassword(t, r.st, "vic", store.RoleViewer, switchPassword)
	vic, _, err := r.st.User(t.Context(), "vic")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := r.st.SetEmail(t.Context(), vic.ID, "vic@example.org", now, 0); err != nil {
		t.Fatal(err)
	}
	hash := store.LinkHash("vic")
	if err := r.st.NewMailLink(t.Context(), hash, store.LinkVerify, vic.ID, "vic@example.org", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := r.st.RedeemMailLink(t.Context(), hash, store.LinkVerify, now, func(tx *sql.Tx, l store.MailLink) error {
		return r.st.VerifyEmail(t.Context(), tx, l, now.Add(-40*24*time.Hour))
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}

	for query, want := range map[string]string{
		"?step=sessions&no_reset_by_mail=true":                           "reset_choice_step",
		"?step=addresses&addresses_before=2026-01-02":                    "reset_choice_step",
		"?step=passwords&addresses_before=2026-01-02&no_reset_by_mail=1": "reset_choice_both",
		"?step=passwords&addresses_before=soon":                          "reset_date_bad",
		"?step=passwords&addresses_before=0001-01-01":                    "reset_date_bad",
		"?step=passwords&addresses_before=2999-01-02":                    "reset_date_future",
	} {
		code, text := callAPI(t, r.ts, "GET", invalidationPath+query, mine, "")
		if code != 400 || answerCode(text) != want {
			t.Errorf("%s: %d %s, want 400 %s", query, code, text, want)
		}
	}
	for body, want := range map[string]string{
		`{"password":"` + newPassword + `","addresses_before":"2026-01-02","no_reset_by_mail":true}`: "reset_choice_both",
		`{"password":"` + newPassword + `","addresses_before":"soon"}`:                               "reset_date_bad",
		`{"password":"` + newPassword + `","addresses_before":"0001-01-01T00:00:00Z"}`:               "reset_date_bad",
		`{"password":"` + newPassword + `","addresses_before":"2999-01-02"}`:                         "reset_date_future",
	} {
		code, text := callAPI(t, r.ts, "POST", removePasswordsPath, mine, body)
		if code != 400 || answerCode(text) != want {
			t.Errorf("%s: %d %s, want 400 %s", body, code, text, want)
		}
	}
	// the address was confirmed 40 days ago: the usual cut-off admits it, a
	// date before that and none do not; that date sets it back
	for query, want := range map[string]int{"": 1, "&addresses_before=2000-01-02": 0, "&no_reset_by_mail=true": 0} {
		setBack := 0
		if strings.Contains(query, "2000") {
			setBack = 1
		}
		var plan invalidationView
		if code := getJSON(t, r.ts, mine, invalidationPath+"?step=passwords"+query, &plan); code != 200 ||
			plan.ResetAdmitted == nil || *plan.ResetAdmitted != want || plan.ResetOn == nil || *plan.ResetOn ||
			plan.AddressesSetBack == nil || *plan.AddressesSetBack != setBack || plan.AddressesSetBackFrom == nil {
			t.Errorf("%q: %d %+v", query, code, plan)
		}
	}
	var sessions invalidationView
	if code := getJSON(t, r.ts, mine, invalidationPath+"?step=sessions", &sessions); code != 200 || sessions.ResetAdmitted != nil || sessions.ResetOn != nil || sessions.AddressesSetBack != nil || sessions.AddressesSetBackFrom != nil {
		t.Errorf("the sessions' step: %d %+v", code, sessions)
	}
	code, text := callAPI(t, r.ts, "POST", removePasswordsPath, mine, recordBody(t, r, newPassword))
	var done invalidatedView
	if err := json.Unmarshal([]byte(text), &done); code != 200 || err != nil || done.ResetAdmitted == nil || *done.ResetAdmitted != 1 ||
		done.AddressesSetBack == nil || *done.AddressesSetBack != 0 || done.AddressesSetBackFrom == nil {
		t.Fatalf("%d %s %v", code, text, err)
	}
	rows := doneRows(t, r, "auth.remove_passwords")
	if len(rows) != 1 || !strings.Contains(rows[0], `"reset_admitted":1`) || !strings.Contains(rows[0], `"reset_before":"`) || !strings.Contains(rows[0], `"addresses_set_back":0`) || strings.Contains(rows[0], "example.org") {
		t.Errorf("rows %v", rows)
	}
}

// The notice of a removal says in one sentence that the sign-in offers a
// reset by mail, the same to everybody, where it does and no removal left it
// off.
func TestMailInvalidatedResetSentence(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		on    bool
		steps []store.ResetChoice
		said  bool
	}{
		"offered":            {true, []store.ResetChoice{{}}, true},
		"not offered":        {false, []store.ResetChoice{{}}, false},
		"left off":           {true, []store.ResetChoice{{Off: true}}, false},
		"off and then on":    {true, []store.ResetChoice{{Off: true}, {}}, false},
		"on and then off":    {true, []store.ResetChoice{{}, {Off: true}}, false},
		"the sessions' step": {true, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startUntold(t)
			n.clock.Add(time.Since(n.clock.Now()))
			if c.on {
				if err := n.st.SetPassword(t.Context(), store.BootstrapUser, "the server's password 1", store.FromBox); err != nil {
					t.Fatal(err)
				}
				n.put(t, `{"reset":true}`)
			}
			got := n.told(t, func() {
				if c.steps == nil {
					n.stepped(t, store.StepSessions)
				}
				for _, choice := range c.steps {
					if _, err := n.st.RemoveAllPasswordsChoosing(t.Context(), choice); err != nil {
						t.Fatal(err)
					}
				}
				if err := n.s.queueInvalidated(t.Context()); err != nil {
					t.Fatal(err)
				}
			})
			en := mailTables(t)["en"]
			got = slices.DeleteFunc(got, func(m noticed) bool { return m.subject != en["mail.invalidated.subject"] })
			if len(got) != 1 {
				t.Fatalf("%d notices", len(got))
			}
			if said := strings.Contains(got[0].body, en["mail.invalidated_offer.reset"]); said != c.said {
				t.Errorf("sentence %v, want %v: %q", said, c.said, got[0].body)
			}
		})
	}
}
