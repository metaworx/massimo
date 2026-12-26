// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The password reset by mail (mail_reset.go; AP Mail v1.0, Block 10).

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const (
	resetRoute    = "/api/v1/password-reset"
	resetPassword = "a fresh password 1"
)

// mailResetRig is a server with the reset on, ann's address confirmed and a day
// old.
type mailResetRig struct{ *noticeRig }

func startMailReset(t *testing.T, change ...func(*Options)) *mailResetRig {
	t.Helper()
	a := startAddress(t, change...)
	n := &noticeRig{addressRig: a, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	r := &mailResetRig{n}
	r.confirmed(t, a.ann, "ann@example.org")
	r.put(t, `{"reset":true}`)
	r.advance(t, resetHold+time.Hour)
	return r
}

// changeAddress gives ann the address, confirmed by its link's act.
func (r *mailResetRig) changeAddress(t *testing.T, address string) {
	t.Helper()
	ctx, now := t.Context(), r.clock.Now()
	if _, err := r.st.SetEmail(ctx, r.ann.ID, address, now, 0); err != nil {
		t.Fatal(err)
	}
	hash := store.LinkHash(address)
	if err := r.st.NewMailLink(ctx, hash, store.LinkVerify, r.ann.ID, address, now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := r.st.RedeemMailLink(ctx, hash, store.LinkVerify, now, func(tx *sql.Tx, l store.MailLink) error {
		return r.st.VerifyEmail(ctx, tx, l, now)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

// ask asks for a reset of name and waits until the server has looked.
func (r *mailResetRig) ask(t *testing.T, name string) (int, string) {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"name": name})
	rec := sendFrom(r.s, "POST", resetRoute, nextCaller(), "", string(raw))
	r.s.notices.Wait()
	return rec.Code, rec.Body.String()
}

// resetMails are the rows of the reset mails, whatever their state.
func (r *mailResetRig) resetMails(t *testing.T) []store.OutboxMail {
	t.Helper()
	return slices.DeleteFunc(r.rows(t), func(m store.OutboxMail) bool { return m.Kind != store.KindResetMail })
}

// link asks for ann's reset by name and returns the token mailed to address.
func (r *mailResetRig) link(t *testing.T, name, address string) string {
	t.Helper()
	return r.mailed(t, address, func() { r.ask(t, name) })
}

func (r *mailResetRig) post(path string, body map[string]any) (int, string) {
	raw, _ := json.Marshal(body)
	rec := sendFrom(r.s, "POST", path, nextCaller(), "", string(raw))
	return rec.Code, rec.Body.String()
}

func (r *mailResetRig) open(token string) (int, string) {
	return r.post(openRoute, map[string]any{"token": token})
}

// redeem redeems token with a new password typed, and the fields more.
func (r *mailResetRig) redeem(token string, more ...string) (int, string) {
	body := map[string]any{"token": token, "purpose": store.LinkReset, "password": resetPassword}
	for i := 0; i+1 < len(more); i += 2 {
		body[more[i]] = more[i+1]
	}
	return r.post(redeemRoute, body)
}

func (r *mailResetRig) signsIn(t *testing.T, password string) bool {
	t.Helper()
	code, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"`+password+`"}`)
	return code == 200 && text != ""
}

func (r *mailResetRig) live(t *testing.T) int {
	t.Helper()
	tokens, err := r.st.Tokens(t.Context(), r.ann.ID)
	if err != nil {
		t.Fatal(err)
	}
	return len(slices.DeleteFunc(tokens, func(k store.Token) bool { return !k.DeletedAt.IsZero() }))
}

func (r *mailResetRig) gone(t *testing.T, what string, code int, body string) {
	t.Helper()
	if code != 404 || answerCode(body) != "mail_link_gone" {
		t.Errorf("%s: %d %s, want 404 mail_link_gone", what, code, body)
	}
}

// A known name, an unknown one and an excluded role's get the same status and
// body, before anybody is looked up.
func TestResetRequestAnswersAlike(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	looking := make(chan struct{}, 8)
	var hold bool
	r := startMailReset(t, func(o *Options) {
		o.resetLooking = func(context.Context) {
			if hold {
				looking <- struct{}{}
				<-release
			}
		}
	})
	r.confirmed(t, r.olga, "olga@example.org")
	r.advance(t, resetHold+time.Hour)
	hold = true
	answers := map[string]string{}
	for _, name := range []string{"ann", "nobody", "olga", "ann@example.org", "nobody@example.org"} {
		raw, _ := json.Marshal(map[string]string{"name": name})
		rec := sendFrom(r.s, "POST", resetRoute, nextCaller(), "", string(raw))
		answers[name] = rec.Result().Status + " " + rec.Body.String()
		// the answer is out while the lookup still waits
		<-looking
		if n := len(r.resetMails(t)); n != 0 {
			t.Fatalf("%s: %d mails before the lookup", name, n)
		}
	}
	for name, got := range answers {
		if got != answers["nobody"] || !strings.HasPrefix(got, "202 ") {
			t.Errorf("%s: %q, want %q", name, got, answers["nobody"])
		}
	}
	close(release)
	r.s.notices.Wait()
	// ann's, once: the second request names her again within ten minutes;
	// olga's role is never reset
	if got := r.resetMails(t); len(got) != 1 || got[0].UserID != r.ann.ID {
		t.Errorf("mails %+v", got)
	}
}

// The mailed link sets the new password once, ends every session and key,
// signs nobody in and tells the user; what was asked for is in no audit row.
func TestResetByMail(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	if r.live(t) != 2 {
		t.Fatalf("%d tokens of ann", r.live(t))
	}
	token := r.link(t, "ann@example.org", "ann@example.org")
	code, text := r.open(token)
	if code != 200 || !strings.Contains(text, `"purpose": "reset"`) || strings.Contains(text, "address") || strings.Contains(text, `"code"`) {
		t.Fatalf("open: %d %s", code, text)
	}
	var redeemed int
	got := r.told(t, func() { redeemed, text = r.redeem(token) })
	if redeemed != 204 || text != "" {
		t.Fatalf("redeem: %d %q, want 204 and no body", redeemed, text)
	}
	if n := r.live(t); n != 0 {
		t.Errorf("%d sessions and keys live, want none", n)
	}
	for what, bearer := range map[string]string{"the session": r.annSession, "the key": r.annKey} {
		if code, _ := callAPI(t, r.ts, "GET", "/api/v1/me", bearer, ""); code != 401 {
			t.Errorf("%s: %d, want 401", what, code)
		}
	}
	code, text = r.redeem(token)
	r.gone(t, "a second time", code, text)
	if r.signsIn(t, annPassword) || !r.signsIn(t, resetPassword) {
		t.Error("the old password signs in, or the new one does not")
	}
	tables := mailTables(t)["en"]
	if len(got) != 1 || got[0].to != "ann@example.org" || got[0].subject != tables["mail.notice_password_reset.subject"] ||
		!strings.Contains(got[0].body, "stay linked: idp") || !strings.Contains(got[0].body, "ann") {
		t.Errorf("told %+v", got)
	}
	actions := map[string]int{}
	for _, row := range auditRows(t, r.ts, "secret", "?limit=200") {
		if !strings.HasPrefix(row.Action, "password_reset.") {
			continue
		}
		actions[row.Action]++
		if detail := string(row.Detail); strings.Contains(detail, "example.org") || strings.Contains(detail, resetPassword) || strings.Contains(detail, token) {
			t.Errorf("%s keeps %s", row.Action, detail)
		}
		if row.Action == "password_reset.request" && (row.Target != "" || strings.Contains(string(row.Detail), "body")) {
			t.Errorf("the request's row: %q %s", row.Target, row.Detail)
		}
	}
	if actions["password_reset.request"] != 1 || actions["password_reset.mail"] != 1 || actions["password_reset.redeem"] != 1 {
		t.Errorf("audit rows %v", actions)
	}
	lines := storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "password_reset", Audit: true, Limit: 10})
	if len(lines) != 1 || lines[0].Level != store.LevelWarn || strings.Contains(string(lines[0].Data), "example.org") {
		t.Errorf("log lines %+v", lines)
	}
}

// The record of an OPAQUE registration sets the password too.
func TestResetByRegistration(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	token := r.link(t, "ann", "ann@example.org")
	c := opaqueClient(t)
	req, err := c.RegistrationInit([]byte(resetPassword))
	if err != nil {
		t.Fatal(err)
	}
	code, text := r.post(regRoute, map[string]any{"token": token, "request": opaqueB64.EncodeToString(req.Serialize())})
	var out struct{ Response, KSF string }
	if json.Unmarshal([]byte(text), &out); code != 200 {
		t.Fatalf("register: %d %s", code, text)
	}
	b, _ := opaqueB64.DecodeString(out.Response)
	resp, err := c.Deserialize.RegistrationResponse(b)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := c.RegistrationFinalize(resp, nil, nil, opaqueOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	code, text = r.post(redeemRoute, map[string]any{"token": token, "purpose": "reset", "record": opaqueB64.EncodeToString(rec.Serialize()), "ksf": out.KSF})
	if code != 204 {
		t.Fatalf("redeem: %d %s", code, text)
	}
	if _, code, body := opaqueSignIn(t, r.ts, "ann", resetPassword, ""); code != 200 {
		t.Errorf("the sign-in: %d %s", code, body)
	}
}

// A user with a second factor is asked its code at redeem, which leaves the
// factor as it was, and the sign-in after it asks it as ever.
func TestResetAsksTheSecondFactor(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	recovery := r.factor(t)
	before, _, err := r.st.Factor(t.Context(), r.ann.ID)
	if err != nil {
		t.Fatal(err)
	}
	token := r.link(t, "ann", "ann@example.org")
	if code, text := r.open(token); code != 200 || !strings.Contains(text, `"code": true`) {
		t.Fatalf("open: %d %s", code, text)
	}
	code, text := r.redeem(token)
	if code != 403 || answerCode(text) != "2fa_code_needed" {
		t.Fatalf("without a code: %d %s", code, text)
	}
	code, text = r.redeem(token, "code", r.wrongCode())
	if code != 403 || answerCode(text) != "2fa_code_wrong" {
		t.Fatalf("a wrong code: %d %s", code, text)
	}
	if !r.signsIn(t, annPassword) || r.live(t) == 0 {
		t.Fatal("a refused redeem changed the account")
	}
	if code, text = r.redeem(token, "code", r.code()); code != 204 {
		t.Fatalf("with the code: %d %s", code, text)
	}
	after, has, err := r.st.Factor(t.Context(), r.ann.ID)
	if err != nil || !has || after.UUID != before.UUID {
		t.Errorf("the factor %v %v %v", has, after.UUID, err)
	}
	code, text = callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"`+resetPassword+`"}`)
	if code != 200 || !strings.Contains(text, `"second"`) || strings.Contains(text, `"token"`) {
		t.Errorf("the sign-in after: %d %s, want a second step", code, text)
	}
	// a recovery code is taken too
	r.advance(t, resetLater)
	token = r.link(t, "ann", "ann@example.org")
	if code, text = r.redeem(token, "code", recovery[0]); code != 204 {
		t.Errorf("with a recovery code: %d %s", code, text)
	}
}

// resetLater is past the time a second request queues nothing.
const resetLater = store.ResetAgain + time.Minute

// Whoever may not be reset is mailed nothing.
func TestResetNotMailed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	update := func(t *testing.T, r *mailResetRig, change func(*store.User)) {
		t.Helper()
		if _, err := r.st.UpdateUser(ctx, "ann", func(u *store.User) error { change(u); return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	for name, arrange := range map[string]func(t *testing.T, r *mailResetRig){
		"disabled": func(t *testing.T, r *mailResetRig) { update(t, r, func(u *store.User) { u.Disabled = true }) },
		"ended": func(t *testing.T, r *mailResetRig) {
			update(t, r, func(u *store.User) { u.ExpiresAt = r.clock.Now().Add(-time.Hour) })
		},
		"no password": func(t *testing.T, r *mailResetRig) {
			if _, err := r.st.SetKeyOnly(ctx, "ann", 0, nil); err != nil {
				t.Fatal(err)
			}
		},
		"a role that holds users": func(t *testing.T, r *mailResetRig) {
			r.roles(t)
			update(t, r, func(u *store.User) { u.Role = "clerk" })
		},
		"a role that holds passwords": func(t *testing.T, r *mailResetRig) {
			r.roles(t)
			update(t, r, func(u *store.User) { u.Role = "keys" })
		},
		"the manager":      func(t *testing.T, r *mailResetRig) { update(t, r, func(u *store.User) { u.Role = "manager" }) },
		"the owner":        func(t *testing.T, r *mailResetRig) { update(t, r, func(u *store.User) { u.Role = store.RoleOwner }) },
		"a role left out":  func(t *testing.T, r *mailResetRig) { r.put(t, `{"reset_excluded":["viewer"]}`) },
		"the reset off":    func(t *testing.T, r *mailResetRig) { r.put(t, `{"reset":false}`) },
		"mail off":         func(t *testing.T, r *mailResetRig) { r.put(t, `{"on":false}`) },
		"a factor wanting": func(t *testing.T, r *mailResetRig) { r.markRead(t) },
		"held by a restore": func(t *testing.T, r *mailResetRig) {
			if err := r.st.SetSetting(ctx, store.MailRestoreKey, store.MailRestore{Off: true}); err != nil {
				t.Fatal(err)
			}
		},
		"the address removed": func(t *testing.T, r *mailResetRig) {
			if _, err := r.st.SetEmail(ctx, r.ann.ID, "", r.clock.Now(), 0); err != nil {
				t.Fatal(err)
			}
		},
		"an address waiting alone": func(t *testing.T, r *mailResetRig) {
			if _, err := r.st.SetEmail(ctx, r.ann.ID, "", r.clock.Now(), 0); err != nil {
				t.Fatal(err)
			}
			if _, err := r.st.SetEmail(ctx, r.ann.ID, "ann@example.org", r.clock.Now(), 0); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startMailReset(t)
			arrange(t, r)
			r.s.notices.Wait()
			switch name {
			case "the reset off", "mail off", "held by a restore":
				if code, text := callAPI(t, r.ts, "GET", resetRoute, "", ""); code != 200 || strings.Contains(text, "true") {
					t.Errorf("offered: %d %s", code, text)
				}
			}
			for _, asked := range []string{"ann", "ann@example.org"} {
				if code, text := r.ask(t, asked); code != 202 {
					t.Fatalf("%s: %d %s", asked, code, text)
				}
			}
			if got := r.resetMails(t); len(got) != 0 {
				t.Errorf("mails %+v", got)
			}
		})
	}
}

// markRead has the capability read need a second factor.
func (r *mailResetRig) markRead(t *testing.T) {
	t.Helper()
	if err := r.st.SetCapabilitySecondFactor(t.Context(), "read", true, 0); err != nil {
		t.Fatal(err)
	}
}

// A newly confirmed address waits a day, the first too; the address before
// and one that waits never get a reset.
func TestResetHoldsNewAddresses(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.changeAddress(t, "new@example.org")
	r.advance(t, resetHold-time.Minute)
	for _, asked := range []string{"ann", "new@example.org", "ann@example.org"} {
		r.ask(t, asked)
	}
	if got := r.resetMails(t); len(got) != 0 {
		t.Fatalf("within the day: %+v", got)
	}
	r.advance(t, time.Minute)
	r.ask(t, "ann@example.org") // the address before
	if got := r.resetMails(t); len(got) != 0 {
		t.Fatalf("to the address before: %+v", got)
	}
	r.link(t, "NEW@example.org", "new@example.org")
}

// The login name's account and every account whose address matches are
// mailed, each mail naming its login (D23-D).
func TestResetOfASharedAddress(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	_, ben := keyWithPassword(t, r.st, "ben", store.RoleViewer, "ben's password 1")
	r.confirmed(t, ben, "ann@example.org")
	r.advance(t, resetHold)
	before := len(r.fake.Messages())
	r.step(t, "two reset mails", func() { r.ask(t, "ann@example.org") })
	r.reach(t, "both reset mails", before+2)
	var logins []string
	for _, m := range r.fake.Messages()[before:] {
		body := mailBodyText(t, m)
		for _, name := range []string{"ann", "ben"} {
			if strings.Contains(body, "login name: "+name) || strings.Contains(body, "login name: "+unlinked(name)) {
				logins = append(logins, name)
			}
		}
	}
	slices.Sort(logins)
	if !slices.Equal(logins, []string{"ann", "ben"}) {
		t.Errorf("the mails name %v", logins)
	}
}

// Within ten minutes nothing more is queued; an account is mailed three times
// an hour, and an address's requests are looked up three times an hour.
func TestResetLimits(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.link(t, "ann", "ann@example.org")
	r.ask(t, "ann")
	if n := len(r.resetMails(t)); n != 1 {
		t.Fatalf("within ten minutes: %d mails", n)
	}
	for range 2 {
		r.advance(t, resetLater)
		r.link(t, "ann", "ann@example.org")
	}
	r.advance(t, resetLater)
	if code, _ := r.ask(t, "ann"); code != 202 {
		t.Fatal(code)
	}
	if n := len(r.resetMails(t)); n != 3 {
		t.Fatalf("a fourth within the hour: %d mails", n)
	}
	// three a day for one recipient, the hour past
	r.advance(t, time.Hour)
	r.ask(t, "ann")
	if n := len(r.resetMails(t)); n != 3 {
		t.Errorf("a fourth within the day: %d mails", n)
	}

	var looked int
	s := startMailReset(t, func(o *Options) { o.resetLooking = func(context.Context) { looked++ } })
	from := nextCaller()
	for i := range resetsPerHour + 2 {
		rec := sendFrom(s.s, "POST", resetRoute, from, "", `{"name":"nobody"}`)
		s.s.notices.Wait()
		if rec.Code != 202 {
			t.Fatalf("request %d: %d %s", i, rec.Code, rec.Body)
		}
	}
	if looked != resetsPerHour {
		t.Errorf("%d requests looked up, want %d", looked, resetsPerHour)
	}
	for name, body := range map[string]string{"none": `{}`, "blank": `{"name":" "}`, "more": `{"name":"a","x":1}`,
		"long": `{"name":"` + strings.Repeat("a", resetNameMax+1) + `"}`} {
		if rec := sendFrom(s.s, "POST", resetRoute, nextCaller(), "", body); rec.Code != 400 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

// A link that was mailed sets nothing once its ground is gone, has expired or
// was replaced.
func TestResetRefusedAtRedeem(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(t *testing.T, r *mailResetRig){
		"a factor wanting":  func(t *testing.T, r *mailResetRig) { r.markRead(t) },
		"the role left out": func(t *testing.T, r *mailResetRig) { r.put(t, `{"reset_excluded":["viewer"]}`) },
		"the reset off": func(t *testing.T, r *mailResetRig) {
			r.put(t, `{"reset":false}`)
			r.put(t, `{"reset":true}`)
		},
		"mail off":   func(t *testing.T, r *mailResetRig) { r.put(t, `{"on":false}`) },
		"expired":    func(t *testing.T, r *mailResetRig) { r.advance(t, resetLife) },
		"replaced":   func(t *testing.T, r *mailResetRig) { r.advance(t, resetLater); r.link(t, "ann", "ann@example.org") },
		"a new mail": func(t *testing.T, r *mailResetRig) { r.changeAddress(t, "new@example.org") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startMailReset(t)
			token := r.link(t, "ann", "ann@example.org")
			change(t, r)
			code, text := r.open(token)
			r.gone(t, "open", code, text)
			code, text = r.post(regRoute, map[string]any{"token": token, "request": registrationRequest(t)})
			r.gone(t, "register", code, text)
			code, text = r.redeem(token)
			r.gone(t, "redeem", code, text)
			if !r.signsIn(t, annPassword) && !r.hasFactorWant(name) {
				t.Error("the password changed")
			}
		})
	}
}

// hasFactorWant says that the case's own sign-in answers a step.
func (r *mailResetRig) hasFactorWant(name string) bool { return name == "a factor wanting" }

// The send judges the mail again: one whose ground is gone without a change
// that voids it does not go.
func TestResetMootAtSend(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.link(t, "ann", "ann@example.org")
	row := r.resetMails(t)[0]
	if moot, err := r.s.resetMoot(t.Context(), row); moot || err != nil {
		t.Fatal(moot, err)
	}
	r.markRead(t)
	if moot, err := r.s.resetMoot(t.Context(), row); !moot || err != nil {
		t.Error("still to send", moot, err)
	}
}

// The reset is off at first; turning it on asks the password, and the card
// offers it only where it can be mailed.
func TestResetSettings(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	offered := func() bool {
		t.Helper()
		code, text := callAPI(t, a.ts, "GET", resetRoute, "", "")
		if code != 200 {
			t.Fatalf("offered: %d %s", code, text)
		}
		return strings.Contains(text, "true")
	}
	if offered() {
		t.Error("offered at first")
	}
	if code, text := askedWith(t, a.ts, "PUT", mailRoute, "secret", `{"reset":true}`, ""); code != 403 || text != "password_needed" {
		t.Errorf("without the password: %d %s", code, text)
	}
	a.put(t, `{"reset":true,"reset_excluded":["viewer"]}`)
	if !offered() {
		t.Error("not offered once on")
	}
	code, text := callAPI(t, a.ts, "GET", mailRoute, "secret", "")
	var v mailView
	if json.Unmarshal([]byte(text), &v); code != 200 || !v.Reset || !slices.Equal(v.ResetExcluded, []string{"viewer"}) {
		t.Fatalf("the view: %d %s", code, text)
	}
	always := map[string]bool{}
	for _, role := range v.ResetRoles {
		always[role.Key] = role.Always
	}
	if !always[store.RoleOwner] || !always["manager"] || always[store.RoleViewer] {
		t.Errorf("always left out: %v", always)
	}
	olga := proofFor(t, a.s, a.olga.ID)
	if code, text := askedWith(t, a.ts, "PUT", mailRoute, a.olgaSession, `{"reset_excluded":["nosuch"]}`, olga); code != 400 {
		t.Errorf("an unknown role: %d %s", code, text)
	}
	none := startMailReset(t, func(o *Options) { o.PublicURL = "" })
	if code, text := callAPI(t, none.ts, "GET", resetRoute, "", ""); code != 200 || strings.Contains(text, "true") {
		t.Errorf("without a public address: %d %s", code, text)
	}
}

// Reset mails take a third of the day's at most of the queue, and the others
// keep their room.
func TestResetQueueBound(t *testing.T) {
	t.Parallel()
	var rows []store.OutboxMail
	for range 6 {
		rows = append(rows, store.OutboxMail{Class: store.MailReset, State: store.MailQueued})
	}
	if !queueFull(rows, store.MailReset, 9) || queueFull(rows, store.MailNormal, 9) || queueFull(rows[:5], store.MailReset, 9) {
		t.Error("the queue's bounds")
	}
}

// What was asked for is in no log line, and an unknown one in no audit row.
func TestResetKeepsWhatWasAsked(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	const asked = "zz-asked@example.org"
	r.ask(t, asked)
	r.link(t, "ann@example.org", "ann@example.org")
	for _, what := range []string{asked, "ann@example.org"} {
		if n := r.log.Count(0, func(l testkit.Record) bool { return strings.Contains(l.Line, what) }); n != 0 {
			t.Errorf("%d log lines hold %s", n, what)
		}
	}
	for _, row := range auditRows(t, r.ts, "secret", "?limit=200") {
		if strings.HasPrefix(row.Action, "password_reset.") && strings.Contains(string(row.Detail)+row.Target, "example.org") {
			t.Errorf("%s: %s %s", row.Action, row.Target, row.Detail)
		}
	}
}

// release drops ann's address before, as its mailed link does.
func (r *mailResetRig) release(t *testing.T, old string) {
	t.Helper()
	ctx, now, hash := t.Context(), r.clock.Now(), store.LinkHash("release")
	if err := r.st.NewMailLink(ctx, hash, store.LinkRelease, r.ann.ID, old, now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := r.st.RedeemMailLink(ctx, hash, store.LinkRelease, now, func(tx *sql.Tx, l store.MailLink) error {
		return r.st.ReleaseOldAddress(ctx, tx, l, now)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

// Dropping the old address lifts no hold, and voids a link mailed before it.
func TestResetAfterARelease(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.changeAddress(t, "new@example.org")
	r.release(t, "ann@example.org")
	r.ask(t, "ann")
	if got := r.resetMails(t); len(got) != 0 {
		t.Fatalf("within the day, the old one released: %+v", got)
	}
	s := startMailReset(t)
	s.changeAddress(t, "new@example.org")
	s.advance(t, resetHold)
	token := s.link(t, "ann", "new@example.org")
	s.release(t, "ann@example.org")
	code, text := s.redeem(token)
	s.gone(t, "after the release", code, text)
}

// A removed address is not filled again by a provider, so no reset goes.
func TestResetOfARemovedAddress(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	if _, err := r.st.SetEmail(t.Context(), r.ann.ID, "", r.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	took, err := r.st.ProviderEmail(t.Context(), r.ann.ID, mailIdentityOf(t, r.st, r.ann.ID), "ann@example.org", r.clock.Now())
	if err != nil || took {
		t.Fatal(took, err)
	}
	r.advance(t, resetHold)
	r.ask(t, "ann")
	r.ask(t, "ann@example.org")
	if got := r.resetMails(t); len(got) != 0 {
		t.Errorf("mails %+v", got)
	}
}

// A recipient's three reset mails a day are not counted anew by a
// confirmation of the address.
func TestResetRecipientCountStands(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	_, ben := keyWithPassword(t, r.st, "ben", store.RoleViewer, "ben's password 1")
	_, carla := keyWithPassword(t, r.st, "carla", store.RoleViewer, "carla's password 1")
	r.confirmed(t, ben, "ann@example.org")
	r.advance(t, resetHold)
	for i := range 3 {
		if i > 0 {
			r.advance(t, resetLater)
		}
		r.link(t, "ann", "ann@example.org")
	}
	r.confirmed(t, carla, "ann@example.org")
	r.ask(t, "ben")
	if n := len(r.resetMails(t)); n != 3 {
		t.Errorf("%d reset mails to one recipient in a day", n)
	}
}

// The security notices off silence the notice of a reset, not the reset.
func TestResetWithSecurityNoticesOff(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.put(t, `{"security_notices":false}`)
	r.advance(t, time.Hour)
	token := r.link(t, "ann", "ann@example.org")
	if code, text := r.redeem(token); code != 204 {
		t.Fatalf("redeem: %d %s", code, text)
	}
	r.s.notices.Wait()
	for _, m := range r.rows(t) {
		if m.Kind == store.NoticePasswordReset {
			t.Errorf("a notice %+v", m)
		}
	}
}
