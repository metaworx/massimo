// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The password reset by mail (mail_reset.go; AP Mail v1.0, Block 10).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const (
	resetRoute    = "/api/v1/password-reset"
	resetPassword = "a fresh password 1"
)

// ownPassword gives the server token's user a password, without which
// nobody turns the reset on.
func ownPassword(t *testing.T, a *addressRig) {
	t.Helper()
	if err := a.st.SetPassword(t.Context(), store.BootstrapUser, "the server's password 1", 0); err != nil {
		t.Fatal(err)
	}
	settlePassword(t, a.st, store.BootstrapUser)
}

// mailResetRig is a server with the reset on, ann's address confirmed and a day
// old.
type mailResetRig struct{ *noticeRig }

func startMailReset(t *testing.T, change ...func(*Options)) *mailResetRig {
	t.Helper()
	// no random wait after an answer, unless a test sets one
	a := startAddress(t, append([]func(*Options){func(o *Options) { o.resetPause = func() time.Duration { return 0 } }}, change...)...)
	n := &noticeRig{addressRig: a, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	r := &mailResetRig{n}
	r.confirmed(t, a.ann, "ann@example.org")
	ownPassword(t, a)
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
	return r.postFrom(nextCaller(), path, body)
}

func (r *mailResetRig) postFrom(addr, path string, body map[string]any) (int, string) {
	raw, _ := json.Marshal(body)
	rec := sendFrom(r.s, "POST", path, addr, "", string(raw))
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
	ownPassword(t, a)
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

// A role or a capability switched off does not take away the factor the role
// needs: nobody without one is reset meanwhile.
func TestResetWhileSwitchedOff(t *testing.T) {
	t.Parallel()
	for name, off := range map[string]func(t *testing.T, r *mailResetRig){
		"the capability": func(t *testing.T, r *mailResetRig) {
			if err := r.st.SetCapabilityDisabled(t.Context(), "read", true, 0); err != nil {
				t.Fatal(err)
			}
		},
		"the role": func(t *testing.T, r *mailResetRig) {
			if err := r.st.SetRoleDisabled(t.Context(), store.RoleViewer, true, 0); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startMailReset(t)
			token := r.link(t, "ann", "ann@example.org")
			r.markRead(t)
			off(t, r)
			code, text := r.redeem(token)
			r.gone(t, "redeem", code, text)
			r.advance(t, resetLater)
			r.ask(t, "ann")
			if got := r.resetMails(t); len(got) != 1 {
				t.Errorf("mails %+v", got)
			}
		})
	}
}

// Turning the reset on, or taking a role back into it, asks the password
// itself or a proof: a session that gave it a moment ago is not enough.
func TestResetTurnedOnAsksThePassword(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	olga := proofFor(t, a.s, a.olga.ID)
	if code, why := askedWith(t, a.ts, "PUT", mailRoute, a.olgaSession, `{"per_day":50}`, olga); code != 200 {
		t.Fatalf("a change with a proof: %d %s", code, why)
	}
	asked := func(body string) {
		t.Helper()
		if code, why := askedWith(t, a.ts, "PUT", mailRoute, a.olgaSession, body, ""); code != 403 || why != "password_needed" {
			t.Errorf("%s by the mark alone: %d %s", body, code, why)
		}
	}
	marked := func(body string) {
		t.Helper()
		if code, why := askedWith(t, a.ts, "PUT", mailRoute, a.olgaSession, body, ""); code != 200 {
			t.Errorf("%s by the mark: %d %s", body, code, why)
		}
	}
	asked(`{"reset":true}`)
	if code, why := askedWith(t, a.ts, "PUT", mailRoute, a.olgaSession, `{"reset":true,"reset_excluded":["viewer"]}`, proofFor(t, a.s, a.olga.ID)); code != 200 {
		t.Fatalf("with a proof: %d %s", code, why)
	}
	asked(`{"reset_excluded":[]}`)
	// narrowing, or off, is asked as any setting
	marked(`{"reset":false}`)
	marked(`{"reset_excluded":["viewer","manager"]}`)
}

// A user without a password neither turns the reset on nor takes a role back
// into it, a fresh mark notwithstanding; off and narrower stay as they are.
func TestResetNeedsAPassword(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	ownPassword(t, a)
	olaf, err := a.st.AddUser(t.Context(), store.User{Name: "olaf", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	session := signedIn(t, a.st, "olaf")
	tokens, err := a.st.Tokens(t.Context(), olaf.ID)
	if err != nil || len(tokens) != 1 {
		t.Fatal(tokens, err)
	}
	state, ok, err := a.st.CurrentPasswordState(t.Context(), olaf.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	a.s.marks.mark(tokens[0].ID, a.s.askNow(), state)
	put := func(body string, status int, why string) {
		t.Helper()
		if code, got := askedWith(t, a.ts, "PUT", mailRoute, session, body, ""); code != status || why != "" && got != why {
			t.Errorf("%s: %d %s, want %d %s", body, code, got, status, why)
		}
	}
	put(`{"per_day":250}`, 200, "") // the mark is live
	put(`{"reset":true}`, 403, "mail_needs_password")
	put(`{"host":"mail.example.org"}`, 403, "mail_needs_password")
	put(`{"on":false}`, 403, "mail_needs_password")
	a.put(t, `{"reset":true,"reset_excluded":["viewer"]}`)
	put(`{"reset_excluded":[]}`, 403, "mail_needs_password")
	put(`{"reset_excluded":["viewer","manager"]}`, 200, "")
	put(`{"reset":false}`, 200, "")
}

// The owners are told when the reset is switched or its roles change.
func TestResetSwitchIsTold(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.confirmed(t, r.olga, "olga@example.org")
	intro := mailTables(t)["en"]["mail."+noticeMailChanged+"_reset.intro"]
	for _, body := range []string{`{"reset":false}`, `{"reset":true}`, `{"reset_excluded":["viewer"]}`} {
		got := r.told(t, func() { r.put(t, body) })
		if len(got) != 1 || got[0].to != "olga@example.org" || !strings.Contains(got[0].body, intro) {
			t.Errorf("%s: %+v", body, got)
		}
	}
	if got := r.told(t, func() { r.put(t, `{"reset":true,"reset_excluded":["viewer"]}`) }); len(got) != 0 {
		t.Errorf("nothing changed: %+v", got)
	}
}

// The key of a removed role is dropped where the settings still hold it; a
// new unknown one is refused.
func TestResetExcludedStaleRole(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	m, _, err := r.st.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m.ResetExcluded = []string{"gone"}
	if err := r.st.SetSetting(t.Context(), store.MailKey, m); err != nil {
		t.Fatal(err)
	}
	proof := func() string { return proofFor(t, r.s, r.olga.ID) }
	if code, why := askedWith(t, r.ts, "PUT", mailRoute, r.olgaSession, `{"reset_excluded":["nosuch","gone"]}`, proof()); code != 400 {
		t.Errorf("a new unknown role: %d %s", code, why)
	}
	if code, why := askedWith(t, r.ts, "PUT", mailRoute, r.olgaSession, `{"reset_excluded":["gone","viewer"]}`, proof()); code != 200 {
		t.Fatalf("with the stale key: %d %s", code, why)
	}
	if m, _, err = r.st.Mail(t.Context()); err != nil || !slices.Equal(m.ResetExcluded, []string{"viewer"}) {
		t.Errorf("left out %v %v", m.ResetExcluded, err)
	}
}

// The redeem neither feeds nor obeys the name's lockout, and a reset lifts
// it.
func TestResetAndTheNamesLockout(t *testing.T) {
	t.Parallel()
	few := func(o *Options) { o.AuthFailures = 5 }
	signIn := func(r *mailResetRig, password string) (int, string) {
		rec := sendFrom(r.s, "POST", "/api/v1/login", nextCaller(), "", `{"user":"ann","password":"`+password+`"}`)
		return rec.Code, answerCode(rec.Body.String())
	}
	guess := func(r *mailResetRig) {
		for range 5 {
			signIn(r, "wrong wrong wrong 1")
		}
		if code, why := signIn(r, annPassword); code != 429 || why != "user_locked_out" {
			t.Fatalf("not locked: %d %s", code, why)
		}
	}
	// no code and wrong codes leave the name alone
	r := startMailReset(t, few)
	r.factor(t)
	token := r.link(t, "ann", "ann@example.org")
	for range 7 {
		if code, text := r.redeem(token); code != 403 || answerCode(text) != "2fa_code_needed" {
			t.Fatalf("without a code: %d %s", code, text)
		}
	}
	for range 3 {
		if code, text := r.redeem(token, "code", r.wrongCode()); code != 403 || answerCode(text) != "2fa_code_wrong" {
			t.Fatalf("a wrong code: %d %s", code, text)
		}
	}
	if code, why := signIn(r, annPassword); code != 200 {
		t.Errorf("the name after codes at a redeem: %d %s", code, why)
	}
	// a locked name redeems, and is free after it
	guess(r)
	if code, text := r.redeem(token, "code", r.code()); code != 204 {
		t.Fatalf("locked: %d %s", code, text)
	}
	if code, why := signIn(r, resetPassword); code != 200 {
		t.Errorf("after the reset: %d %s", code, why)
	}
	s := startMailReset(t, few)
	token = s.link(t, "ann", "ann@example.org")
	guess(s)
	if code, text := s.redeem(token); code != 204 {
		t.Fatalf("without a factor: %d %s", code, text)
	}
	if code, why := signIn(s, resetPassword); code != 200 {
		t.Errorf("after the reset: %d %s", code, why)
	}
}

// Wrong codes at a redeem count against the factor, the address and the
// link, and a locked address redeems nothing.
func TestResetWrongCodesCount(t *testing.T) {
	t.Parallel()
	r := startMailReset(t, func(o *Options) { o.AuthFailures = 3 })
	r.factor(t)
	token := r.link(t, "ann", "ann@example.org")
	body := func(code string) map[string]any {
		return map[string]any{"token": token, "purpose": store.LinkReset, "password": resetPassword, "code": code}
	}
	// an IPv6 client: the gate of the links looks at its /64 alone
	from := func(i int) string { return fmt.Sprintf("[2001:db8:7::%d]:4000", i) }
	for i := range 3 {
		if code, text := r.postFrom(from(i+1), redeemRoute, body(r.wrongCode())); code != 403 {
			t.Fatalf("a wrong code: %d %s", code, text)
		}
	}
	if code, text := r.postFrom(from(9), redeemRoute, body(r.code())); code != 429 || answerCode(text) != "address_locked_out" {
		t.Errorf("the address: %d %s", code, text)
	}
	for range 2 {
		r.redeem(token, "code", r.wrongCode())
	}
	if f, _, err := r.st.Factor(t.Context(), r.ann.ID); err != nil || f.Failures != 5 {
		t.Errorf("the factor's count %d %v", f.Failures, err)
	}
	code, text := r.redeem(token, "code", r.code())
	r.gone(t, "the link after five wrong codes", code, text)
}

// A newer link leaves the older one usable; redeeming one voids the others.
func TestResetLinksStandBeside(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	first := r.link(t, "ann", "ann@example.org")
	r.advance(t, resetLater)
	second := r.link(t, "ann", "ann@example.org")
	if code, text := r.open(second); code != 200 {
		t.Fatalf("the newer: %d %s", code, text)
	}
	if code, text := r.redeem(first); code != 204 {
		t.Fatalf("the older: %d %s", code, text)
	}
	code, text := r.redeem(second)
	r.gone(t, "the other after a redeem", code, text)
}

// What changes between the checks and the write is refused by the write's
// own check, and a recovery code is spent on no redeem refused before it.
func TestResetRaces(t *testing.T) {
	t.Parallel()
	for name, meanwhile := range map[string]func(t *testing.T, r *mailResetRig){
		"a factor set up": func(t *testing.T, r *mailResetRig) { r.factor(t) },
		"the role marked": func(t *testing.T, r *mailResetRig) { r.markRead(t) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var hook func()
			r := startMailReset(t, func(o *Options) { o.resetWriting = func(context.Context) { hook() } })
			token := r.link(t, "ann", "ann@example.org")
			hook = func() { meanwhile(t, r) }
			code, text := r.redeem(token)
			r.gone(t, "redeem", code, text)
			if err := r.st.CheckPassword(t.Context(), "ann", annPassword); err != nil {
				t.Error("the password changed:", err)
			}
		})
	}
	t.Run("before the code", func(t *testing.T) {
		t.Parallel()
		var hook func()
		r := startMailReset(t, func(o *Options) { o.resetLocked = func(context.Context) { hook() } })
		codes := r.factor(t)
		token := r.link(t, "ann", "ann@example.org")
		hook = func() {
			if _, _, err := r.st.SetMail(t.Context(), func(m *store.Mail) error { m.On = false; return nil }, nil, 0); err != nil {
				t.Error(err)
			}
		}
		before, err := r.st.RecoveryLeft(t.Context(), r.ann.ID)
		if err != nil {
			t.Fatal(err)
		}
		code, text := r.redeem(token, "code", codes[0])
		r.gone(t, "mail switched off meanwhile", code, text)
		if after, err := r.st.RecoveryLeft(t.Context(), r.ann.ID); err != nil || after != before {
			t.Errorf("recovery codes %d, were %d (%v)", after, before, err)
		}
	})
}

// The link's own address is judged at open, register and redeem, and a
// restore's hold refuses a live link.
func TestResetLinkJudged(t *testing.T) {
	t.Parallel()
	refused := func(r *mailResetRig, token, what string) {
		t.Helper()
		code, text := r.open(token)
		r.gone(t, what+": open", code, text)
		code, text = r.post(regRoute, map[string]any{"token": token, "request": registrationRequest(t)})
		r.gone(t, what+": register", code, text)
		code, text = r.redeem(token, "password", "x")
		r.gone(t, what+": redeem", code, text)
	}
	r := startMailReset(t)
	now := r.clock.Now()
	if err := r.st.NewMailLink(t.Context(), store.LinkHash("another-address"), store.LinkReset, r.ann.ID, "other@example.org", now.Add(resetLife), now); err != nil {
		t.Fatal(err)
	}
	refused(r, "another-address", "another address")
	s := startMailReset(t)
	token := s.link(t, "ann", "ann@example.org")
	if err := s.st.SetSetting(t.Context(), store.MailRestoreKey, store.MailRestore{Off: true}); err != nil {
		t.Fatal(err)
	}
	refused(s, token, "held by a restore")
}

// An excluded role's link and a changed address's stay void though the
// change is taken back.
func TestResetStaysVoid(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	token := r.link(t, "ann", "ann@example.org")
	r.put(t, `{"reset_excluded":["viewer"]}`)
	r.put(t, `{"reset_excluded":[]}`)
	code, text := r.redeem(token)
	r.gone(t, "left out and taken back", code, text)
	s := startMailReset(t)
	token = s.link(t, "ann", "ann@example.org")
	s.changeAddress(t, "new@example.org")
	s.changeAddress(t, "ann@example.org")
	s.advance(t, resetHold)
	code, text = s.redeem(token)
	s.gone(t, "changed and changed back", code, text)
}

// The request's lockout holds an IPv6 client's /64.
func TestResetRequestLockout(t *testing.T) {
	t.Parallel()
	r := startMailReset(t, func(o *Options) { o.AuthFailures = 3 })
	// what refused links count against is the /64
	for range 3 {
		r.s.limiter.fail(t.Context(), store.LockoutAddr(callerNet("2001:db8::1")))
	}
	rec := sendFrom(r.s, "POST", resetRoute, "[2001:db8::2]:4000", "", `{"name":"ann"}`)
	if rec.Code != 429 {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// What a redeem sends: one password, typed only where that sign-in is on and
// checked as any new one, and a factor whose secret opens.
func TestResetRedeemBody(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	token := r.link(t, "ann", "ann@example.org")
	for name, more := range map[string]map[string]any{
		"neither":   {},
		"both":      {"password": resetPassword, "record": "AAAA", "ksf": store.OpaqueKSF},
		"too short": {"password": "x"},
	} {
		body := map[string]any{"token": token, "purpose": store.LinkReset}
		for k, v := range more {
			body[k] = v
		}
		code, text := r.post(redeemRoute, body)
		if code != 400 {
			t.Errorf("%s: %d %s", name, code, text)
		}
		if (name == "neither" || name == "both") && !strings.Contains(text, "either") {
			t.Errorf("%s: %s", name, text)
		}
	}
	if err := r.st.SetSetting(t.Context(), store.PasswordLoginKey, false); err != nil {
		t.Fatal(err)
	}
	if code, text := r.redeem(token); code != 403 || answerCode(text) != "login_password_off" {
		t.Errorf("typed where off: %d %s", code, text)
	}
	s := startMailReset(t)
	s.factor(t)
	token = s.link(t, "ann", "ann@example.org")
	if _, err := storekit.Raw(t, s.st).Exec(`UPDATE user_factors SET secret = 'lost', recovery_key = 'lost' WHERE user_id = ?`, s.ann.ID); err != nil {
		t.Fatal(err)
	}
	if code, text := s.redeem(token, "code", "123456"); code != 403 || answerCode(text) != "2fa_factor_lost" {
		t.Errorf("a lost factor: %d %s", code, text)
	}
}

// A smarthost password that does not open offers nothing.
func TestResetNotOfferedWithALostPassword(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	m, _, err := r.st.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m.Host = "127.0.0.1" // the password was entered for another server
	if err := r.st.SetSetting(t.Context(), store.MailKey, m); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "GET", resetRoute, "", ""); code != 200 || strings.Contains(text, "true") {
		t.Errorf("%d %s", code, text)
	}
}

// An account is mailed three times an hour, whatever the addresses.
func TestResetAccountLimit(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	for range resetsPerHour {
		r.s.resetByAccount.allow(strconv.FormatInt(r.ann.ID, 10), r.clock.Now())
	}
	r.ask(t, "ann")
	if got := r.resetMails(t); len(got) != 0 {
		t.Errorf("mails %+v", got)
	}
}

// No more than resetJobs lookups run at once.
func TestResetJobs(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	looking := make(chan struct{}, resetJobs+2)
	r := startMailReset(t, func(o *Options) {
		o.resetLooking = func(context.Context) {
			looking <- struct{}{}
			<-release
		}
	})
	for range resetJobs + 2 {
		if rec := sendFrom(r.s, "POST", resetRoute, nextCaller(), "", `{"name":"nobody"}`); rec.Code != 202 {
			t.Fatal(rec.Code)
		}
	}
	for range resetJobs {
		<-looking
	}
	close(release)
	r.s.notices.Wait()
	if n := len(looking); n != 0 {
		t.Errorf("%d more looked up", n)
	}
}

// Each lookup waits a random moment, under resetJitter, before it looks.
func TestResetPause(t *testing.T) {
	t.Parallel()
	seen := map[time.Duration]bool{}
	for range 100 {
		d := resetPause()
		if d < 0 || d >= resetJitter {
			t.Fatalf("a wait of %s", d)
		}
		seen[d] = true
	}
	if len(seen) < 2 {
		t.Error("always the same wait")
	}
	var order []string
	r := startMailReset(t, func(o *Options) {
		o.resetPause = func() time.Duration { order = append(order, "wait"); return 0 }
		o.resetLooking = func(context.Context) { order = append(order, "look") }
	})
	r.ask(t, "nobody")
	r.ask(t, "ann")
	if got := strings.Join(order, " "); got != "wait look wait look" {
		t.Errorf("order %q", got)
	}
}

// The ended sessions are forgotten: what one had proved goes with it.
func TestResetForgetsTheMarks(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	tokens, err := r.st.Tokens(t.Context(), r.ann.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range tokens {
		r.s.marks.mark(k.ID, r.s.askNow(), store.PasswordState{})
	}
	token := r.link(t, "ann", "ann@example.org")
	if code, text := r.redeem(token); code != 204 {
		t.Fatalf("redeem: %d %s", code, text)
	}
	for _, k := range tokens {
		if _, _, ok := r.s.marks.until(k.ID, r.s.askNow()); ok {
			t.Errorf("token %d is still marked", k.ID)
		}
	}
}

// The worker judges a waiting reset mail again before it sends it.
func TestResetMootInTheWorker(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.fake.SetReply(smtpfake.RCPT, "451 4.0.0 later")
	r.step(t, "the first try", func() { r.ask(t, "ann") })
	if rows := r.resetMails(t); len(rows) != 1 || rows[0].Tries != 1 || rows[0].State != store.MailQueued {
		t.Fatalf("the first try: %+v", rows)
	}
	r.markRead(t)
	sent := len(r.fake.Messages())
	r.fake.SetReply(smtpfake.RCPT, "")
	r.advance(t, 2*time.Minute)
	testkit.Eventually(t, "the mail cancelled", func() bool { return r.resetMails(t)[0].State == store.MailCancelled })
	if n := len(r.fake.Messages()); n != sent {
		t.Errorf("%d mails sent", n-sent)
	}
}

// The address is asked again once the redeem has the factor's lock: of
// redeems that all passed the gate, none is judged after the address is
// locked out.
func TestResetLockedWhileWaiting(t *testing.T) {
	t.Parallel()
	var hook func()
	r := startMailReset(t, func(o *Options) {
		o.AuthFailures = 3
		o.resetLocked = func(context.Context) { hook() }
	})
	codes := r.factor(t)
	token := r.link(t, "ann", "ann@example.org")
	const from = "203.0.113.9"
	hook = func() {
		for range 3 {
			r.s.limiter.fail(t.Context(), store.LockoutAddr(from))
		}
	}
	code, text := r.postFrom(from+":4000", redeemRoute, map[string]any{"token": token, "purpose": store.LinkReset, "password": resetPassword, "code": codes[0]})
	if code != 429 || answerCode(text) != "address_locked_out" {
		t.Errorf("%d %s", code, text)
	}
}

// A wrong code at a redeem tells the user as one at a sign-in does: by push,
// which is all either sends.
func TestResetWrongCodeTold(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := startMailReset(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, fmt.Sprintf("%d %s %v", user, n.Kind, n.Values["event"]))
		})}
	})
	r.factor(t)
	svc := pushService(t, r.ts)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", signedIn(t, r.st, "ann"), svc.Subscription("/send/ann", "phone")); code != 201 {
		t.Fatalf("ann subscribes: %d %s", code, text)
	}
	token := r.link(t, "ann", "ann@example.org")
	r.redeem(token, "code", r.wrongCode())
	testkit.Eventually(t, "the wrong code told", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Contains(told, fmt.Sprintf("%d second_factor wrong_code", r.ann.ID))
	})
}
