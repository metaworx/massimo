// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The request to a manager (second_ask.go; AP Mail v1.0, Block 8): who is
// mailed, how often, and that the answer, the step and the account tell and
// change nothing.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const askManagerRoute = "/api/v1/login/second/ask"

// askRig is the notice rig where ann, a viewer with a verified address, has
// a factor, and olga, the owner, has one too.
type askRig struct{ *noticeRig }

func startAsk(t *testing.T, change ...func(*Options)) askRig {
	t.Helper()
	a := startAddress(t, change...)
	n := &noticeRig{addressRig: a, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	n.confirmed(t, a.ann, "ann@example.org")
	n.confirmed(t, a.olga, "olga@example.org")
	n.factor(t)
	return askRig{n}
}

// step signs name in with password and returns the pending step.
func (a askRig) step(t *testing.T, name, password string) secondAnswer {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"user": name, "password": password})
	got := readSecond(callAPI(t, a.ts, "POST", "/api/v1/login", "", string(b)))
	if got.status != 200 || got.Pending == "" {
		t.Fatalf("the sign-in of %s: %d %s", name, got.status, got.text)
	}
	return got
}

func (a askRig) annStep(t *testing.T) secondAnswer { return a.step(t, "ann", annPassword) }

// ask asks a manager for the pending step, and returns the answer.
func (a askRig) ask(t *testing.T, pending string) (int, string) {
	t.Helper()
	return callAPI(t, a.ts, "POST", askManagerRoute, "", `{"pending":"`+pending+`"}`)
}

// ends waits until done holds, a wait for each row of the outbox that ends
// meanwhile.
func (a askRig) ends(t *testing.T, what string, done func([]store.OutboxMail) bool) {
	t.Helper()
	ended := func() (n int) {
		for _, m := range a.rows(t) {
			if m.State != store.MailQueued && m.State != store.MailSending {
				n++
			}
		}
		return n
	}
	for {
		had := ended()
		if done(a.rows(t)) {
			return
		}
		testkit.Eventually(t, what, func() bool { return ended() > had })
	}
}

// drained waits until what was to be queued is, and nothing waits to be
// sent: told counts what comes after as what was told.
func (a askRig) drained(t *testing.T) {
	t.Helper()
	a.s.notices.Wait()
	a.ends(t, "the outbox empty", func(rows []store.OutboxMail) bool {
		return !slices.ContainsFunc(rows, func(m store.OutboxMail) bool {
			return m.State == store.MailQueued || m.State == store.MailSending
		})
	})
}

// askMails counts the rows a request makes, and no other: the worker and the
// notices of other changes queue theirs when they get to it.
func (a askRig) askMails(t *testing.T) (n int) {
	t.Helper()
	for _, m := range a.rows(t) {
		if m.Kind == kindFactorAsk || m.Kind == kindFactorAskMore || m.Kind == noticeFactorAsked {
			n++
		}
	}
	return n
}

// asked asks, wants the answer of a request taken, waits for what it mails
// and returns it.
func (a askRig) asked(t *testing.T, pending string) []noticed {
	t.Helper()
	a.drained(t)
	return a.told(t, func() {
		if status, text := a.ask(t, pending); status != 200 || strings.Join(strings.Fields(text), "") != `{"ok":true}` {
			t.Fatalf("ask: %d %q", status, text)
		}
	})
}

// recipients are the sorted addresses of got's mails of kind.
func (a askRig) recipients(t *testing.T, got []noticed, kind string) []string {
	t.Helper()
	subject := mailTables(t)["en"]["mail."+kind+".subject"]
	var out []string
	for _, m := range got {
		if m.subject == subject {
			out = append(out, strings.TrimSuffix(m.to, "@example.org"))
		}
	}
	slices.Sort(out)
	return out
}

// manager adds a user of role with a verified address name@example.org and
// a factor of its own, and returns it.
func (a askRig) manager(t *testing.T, name, role string) store.User {
	t.Helper()
	u, err := a.st.AddUser(t.Context(), store.User{Name: name, Role: role}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	a.confirmed(t, u, name+"@example.org")
	return u
}

// Everyone who may reset the factor and has a verified address is mailed,
// and nobody else: the judgement is the reset route's own, which every one
// mailed passes and every one else is refused by.
func TestAskManagerMails(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.roles(t)
	a.manager(t, "kim", "keys")   // a viewer with passwords
	a.manager(t, "cleo", "clerk") // a viewer with users
	a.manager(t, "vera", store.RoleViewer)
	off := a.manager(t, "dis", "clerk")
	if _, err := a.st.UpdateUser(t.Context(), off.Name, func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	gone := a.manager(t, "xia", "clerk")
	if _, err := a.st.UpdateUser(t.Context(), gone.Name, func(u *store.User) error { u.ExpiresAt = time.Now().Add(-time.Hour); return nil }, 0); err != nil {
		t.Fatal(err)
	}
	// may reset, but has no verified address
	bare, err := a.st.AddUser(t.Context(), store.User{Name: "bea", Role: "clerk"}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.SetEmail(t.Context(), bare.ID, "bea@example.org", a.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	// a capability that needs a second factor holds for a manager too:
	// signed in with its factor it may reset
	if err := a.st.SetCapabilitySecondFactor(t.Context(), "passwords", true, 0); err != nil {
		t.Fatal(err)
	}

	step := a.annStep(t)
	got := a.asked(t, step.Pending)
	want := []string{"cleo", "kim", "olga"}
	if have := a.recipients(t, got, kindFactorAsk); !slices.Equal(have, want) {
		t.Errorf("mailed %q, want %q", have, want)
	}
	if have := a.recipients(t, got, noticeFactorAsked); !slices.Equal(have, []string{"ann"}) {
		t.Errorf("the asking user's notice goes to %q", have)
	}
	asked := mailTables(t)["en"]["mail."+noticeFactorAsked+".subject"]
	for _, m := range got {
		login := "Someone who entered the password of “ann”, but could not give the code"
		if m.subject == asked {
			login = "The account's login name: “ann”\r\n"
		}
		for _, l := range []string{login, "From the address: 127.0.0.1\r\n", "When: " + serverTime(t, a.st, a.clock.Now()) + "\r\n", "Massimo never asks you by mail"} {
			if !strings.Contains(m.body, l) {
				t.Errorf("%q: no %q in %q", m.subject, l, m.body)
			}
		}
		for _, s := range []string{"#mail=", "http", step.Pending, annPassword} {
			if strings.Contains(m.body, s) {
				t.Errorf("%q holds %q", m.subject, s)
			}
		}
	}
	// the judgement is the reset's own: refused for the unmailed, let
	// through (404 once ann's factor is gone) for the mailed
	reset := func(name string) int {
		// a session that gave the manager's factor, as theirs would
		id := a.userID(t, name)
		_, session, err := a.st.AddSession(t.Context(), id, "Firefox", time.Now().Add(SessionLifetime), true)
		if err != nil {
			t.Fatal(err)
		}
		status, _ := askedWith(t, a.ts, "DELETE", "/api/v1/users/ann/second-factor", session, "", proofFor(t, a.s, id))
		return status
	}
	for _, name := range []string{"vera", "dis", "xia"} {
		if status := reset(name); status != 401 && status != 403 {
			t.Errorf("%s, not mailed: the reset answers %d", name, status)
		}
	}
	for _, name := range []string{"cleo", "kim", "olga", "bea"} {
		if status := reset(name); status != 200 && status != 404 {
			t.Errorf("%s, who may reset: the reset answers %d", name, status)
		}
	}
}

func (a askRig) userID(t *testing.T, name string) int64 {
	t.Helper()
	u, ok, err := a.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return u.ID
}

// Who may reset is judged of the asking user: a role that does not outrank
// it reaches it no more than the reset does.
func TestAskManagerRank(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.roles(t)
	a.manager(t, "cleo", "clerk") // viewer and users, which does not outrank a user with passwords
	kim := a.manager(t, "kim", "keys")
	if _, err := a.st.SetFactor(t.Context(), kim.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	got := a.asked(t, a.step(t, "kim", secondPassword).Pending)
	if have := a.recipients(t, got, kindFactorAsk); !slices.Equal(have, []string{"olga"}) {
		t.Errorf("mailed %q, want olga alone", have)
	}
}

// A user asks once a day, whatever the number of pending steps, and after a
// restart; a day later again.
func TestAskManagerOncePerDay(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	step := a.annStep(t)
	if got := a.asked(t, step.Pending); len(got) != 2 {
		t.Fatalf("the first: %d mails", len(got))
	}
	for _, pending := range []string{step.Pending, a.annStep(t).Pending} {
		if got := a.asked(t, pending); len(got) != 0 {
			t.Errorf("a second: %v", got)
		}
	}
	a.stop()
	a.start(t)
	a.sec.rig = a.rig
	if got := a.asked(t, a.annStep(t).Pending); len(got) != 0 {
		t.Errorf("after a restart: %v", got)
	}
	a.clock.Add(factorAskWindow - time.Minute)
	if got := a.asked(t, a.annStep(t).Pending); len(got) != 0 {
		t.Errorf("a minute short of a day: %v", got)
	}
	a.clock.Add(time.Minute)
	if got := a.asked(t, a.annStep(t).Pending); len(got) != 2 {
		t.Errorf("a day later: %d mails", len(got))
	}
}

// One manager is mailed at most factorAsksPerManager requests a day, whoever
// asks, then once that more asked; a request nobody could be mailed does not
// spend the asker's day.
func TestAskManagerPerManagerLimit(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	var got []noticed
	var last store.User
	for i := range factorAsksPerManager + 2 {
		name := "user" + string(rune('a'+i))
		u, err := a.st.AddUser(t.Context(), store.User{Name: name, Role: store.RoleViewer}, secondPassword, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.st.SetFactor(t.Context(), u.ID, secondSecret, 0); err != nil {
			t.Fatal(err)
		}
		from := a.log.Mark()
		got = append(got, a.asked(t, a.step(t, name, secondPassword).Pending)...)
		last = u
		if i >= factorAsksPerManager {
			a.log.Await(t, from, "the line of what was mailed", func(rec testkit.Record) bool {
				return strings.Contains(rec.Line, "second factor was asked for") && strings.Contains(rec.Line, "mailed=0")
			})
		}
	}
	if n := len(a.recipients(t, got, kindFactorAsk)); n != factorAsksPerManager {
		t.Errorf("olga was mailed %d requests, want %d", n, factorAsksPerManager)
	}
	if n := len(a.recipients(t, got, kindFactorAskMore)); n != 1 {
		t.Errorf("olga was told %d times that more asked", n)
	}
	if claimed, err := a.st.ClaimFactorAsk(t.Context(), last.ID, a.clock.Now(), factorAskWindow); err != nil || !claimed {
		t.Errorf("the day of a request not mailed is spent: %v %v", claimed, err)
	}
	// the requests spend nothing of what else the manager gets
	for i := range mailPerRecipient {
		a.queue(t, outgoingMail{Kind: kindTestMail, To: "olga@example.org", UserID: a.olga.ID, Subject: "Test", Body: fmt.Sprint(i)})
	}
}

// Requests to managers go after other mail and before password resets.
func TestAskManagerSendRank(t *testing.T) {
	t.Parallel()
	order := []store.MailClass{store.MailNotice, store.MailNormal, store.MailAsk, store.MailReset}
	if !slices.IsSortedFunc(order, func(a, b store.MailClass) int { return cmp.Compare(sendRank(a), sendRank(b)) }) {
		t.Errorf("the classes are not sent in the order %v", order)
	}
}

// A request to a manager counts against the budget of requests alone, and
// no other mail counts against it.
func TestAskManagerBudget(t *testing.T) {
	t.Parallel()
	now := outboxStart
	full := func(class store.MailClass, n int) (rows []store.OutboxMail) {
		for range n {
			rows = append(rows, store.OutboxMail{Class: class, State: store.MailQueued, SentAt: now})
		}
		return rows
	}
	m := store.Mail{PerHour: 30, PerDay: 200}
	classes := []store.MailClass{store.MailNotice, store.MailNormal, store.MailAsk}
	for _, filled := range classes {
		for _, class := range classes {
			if free := budgetFree(class, full(filled, mailAsksPerDay), m, now); free.IsZero() != (class != filled) {
				t.Errorf("sent of class %d, a mail of class %d is free at %v", filled, class, free)
			}
			if got := queueFull(full(filled, 2*mailAsksPerDay), class, m.PerDay); got != (class == filled) {
				t.Errorf("waiting of class %d, a mail of class %d: full %v", filled, class, got)
			}
		}
	}
}

// The answer is the same where nobody may be mailed, somebody is, and the
// day's request is used; asked without mail the route refuses and the step
// offers nothing.
func TestAskManagerAnswerAlike(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	offered := func(s secondAnswer) bool { return strings.Contains(s.text, `"ask_manager": true`) }
	step := a.annStep(t)
	if !offered(step) {
		t.Errorf("the step does not offer the request: %s", step.text)
	}
	status, first := a.ask(t, step.Pending) // somebody is mailed
	a.s.notices.Wait()
	status2, used := a.ask(t, a.annStep(t).Pending) // the day's one is used
	a.s.notices.Wait()
	// nobody to mail: the owner's address gone
	if _, err := a.st.SetEmail(t.Context(), a.olga.ID, "", a.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	a.clock.Add(factorAskWindow)
	status3, nobody := a.ask(t, a.annStep(t).Pending)
	a.s.notices.Wait()
	if status != 200 || status2 != 200 || status3 != 200 || first != used || first != nobody {
		t.Errorf("answers differ: %d %q, %d %q, %d %q", status, first, status2, used, status3, nobody)
	}

	a.put(t, `{"on":false}`)
	off := a.annStep(t)
	if offered(off) {
		t.Errorf("mail off, still offered: %s", off.text)
	}
	before := a.askMails(t)
	if status, text := a.ask(t, off.Pending); status != 409 || answerCode(text) != "mail_off" {
		t.Errorf("mail off: %d %s", status, text)
	}
	a.s.notices.Wait()
	if got := a.askMails(t); got != before {
		t.Errorf("mail off queued %d mails of the request", got-before)
	}
}

// Only a live pending step of the asker's own address asks: no step, a
// spent one, one past its time and another address mail nothing, and a
// refused request does not use the day's one.
func TestAskManagerNeedsAPendingStep(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	spent := a.annStep(t)
	if got := answerSecond(t, a.ts, spent.Pending, "code", a.code()); got.status != 200 {
		t.Fatalf("the code: %d %s", got.status, got.text)
	}
	old := a.annStep(t)
	a.askAt = a.askAt.Add(secondTTL)
	for _, pending := range []string{"nothing", spent.Pending, old.Pending} {
		if status, text := a.ask(t, pending); status != 401 || answerCode(text) != "2fa_not_started" {
			t.Errorf("%s: %d %s", pending, status, text)
		}
	}
	if status, _ := a.ask(t, ""); status != 400 {
		t.Errorf("no pending: %d", status)
	}
	// another address's step
	live := a.annStep(t)
	a.s.logins.mu.Lock()
	a.s.logins.seconds[live.Pending].login.addrKey = store.LockoutAddr("192.0.2.1")
	a.s.logins.mu.Unlock()
	if status, text := a.ask(t, live.Pending); status != 401 || answerCode(text) != "2fa_not_started" {
		t.Errorf("another address: %d %s", status, text)
	}
	a.s.notices.Wait()
	if rows := a.rows(t); len(rows) != 0 {
		t.Errorf("rows %v", rows)
	}
	if got := a.asked(t, a.annStep(t).Pending); len(got) != 2 {
		t.Errorf("the day's one is gone: %d mails", len(got))
	}
}

// The other steps do not ask: a password asked again, a sign-in with a
// one-time code in place of the password, and a factor reset or to set up.
func TestAskManagerOtherSteps(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	refused := func(what string, step secondAnswer) {
		t.Helper()
		if step.Pending == "" || strings.Contains(step.text, "ask_manager") {
			t.Fatalf("%s: %d %s", what, step.status, step.text)
		}
		if status, text := a.ask(t, step.Pending); status != 400 {
			t.Errorf("%s: %d %s", what, status, text)
		}
	}
	proof := readSecond(callAPI(t, a.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"`+annPassword+`","purpose":"proof"}`))
	refused("a proof", proof)
	var code struct {
		Code string `json:"setup_code"`
	}
	json.Unmarshal([]byte(a.ok(t, 200, "POST", "/api/v1/users/ann/second-factor/code", a.olgaSession, `{"replaces_password":true}`, a.olgaProof(t))), &code)
	a.s.notices.Wait()
	refused("a code in place of the password", a.sec.loginWithCode(t, "ann", code.Code))
	a.ok(t, 200, "DELETE", "/api/v1/users/ann/second-factor", a.olgaSession, "", a.olgaProof(t))
	a.ok(t, 200, "PUT", "/api/v1/users/ann", a.olgaSession, `{"password":"new-placeholder-9"}`, a.olgaProof(t))
	refused("a factor reset", a.step(t, "ann", "new-placeholder-9"))
}

// The request spends no step, counts no code and extends nothing, and the
// lockout stays as it was.
func TestAskManagerChangesNothing(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	step := a.annStep(t)
	wantRefused(t, "a wrong code", answerSecond(t, a.ts, step.Pending, "code", a.wrongCode()), 401, "2fa_wrong")
	wantRefused(t, "a second", answerSecond(t, a.ts, step.Pending, "code", a.wrongCode()), 401, "2fa_wrong")
	a.asked(t, step.Pending)
	// the third wrong code still spends it, as without the request
	last := answerSecond(t, a.ts, step.Pending, "code", a.wrongCode())
	if last.status != 401 || last.Params.Tries != 0 {
		t.Errorf("the third wrong code: %d %s", last.status, last.text)
	}
	if status, _ := a.ask(t, step.Pending); status != 401 {
		t.Errorf("the spent step asks: %d", status)
	}

	// asked often, the step still takes its code and the time of its step
	// is the password's
	late := a.annStep(t)
	a.askAt = a.askAt.Add(secondTTL - time.Second)
	for range 5 {
		a.ask(t, late.Pending)
	}
	a.s.notices.Wait()
	a.askAt = a.askAt.Add(time.Second)
	wantRefused(t, "past the step's time", answerSecond(t, a.ts, late.Pending, "code", a.code()), 401, "2fa_not_started")

	again := a.annStep(t)
	a.ask(t, again.Pending)
	a.s.notices.Wait()
	if got := answerSecond(t, a.ts, again.Pending, "code", a.code()); got.status != 200 || got.Token == "" {
		t.Errorf("the code after the request: %d %s", got.status, got.text)
	}
}

// Requests count no failure toward the lockout: the same sign-ins and wrong
// codes lock a user out after as many, asked or not.
func TestAskManagerLockout(t *testing.T) {
	t.Parallel()
	const failures = 6
	run := func(ask bool) (answers []int) {
		a := startAsk(t, func(o *Options) { o.AuthFailures = failures })
		for range failures {
			got := readSecond(callAPI(t, a.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"`+annPassword+`"}`))
			if got.Pending == "" {
				answers = append(answers, got.status)
				continue
			}
			if ask {
				for range 3 {
					a.ask(t, got.Pending)
				}
				a.s.notices.Wait()
			}
			w := answerSecond(t, a.ts, got.Pending, "code", a.wrongCode())
			answers = append(answers, got.status, w.status)
		}
		return answers
	}
	without, with := run(false), run(true)
	if !slices.Equal(without, with) || !slices.Contains(without, 429) {
		t.Errorf("without requests %v, with %v", without, with)
	}
}

// A locked out name is answered as at the code, and mails nothing.
func TestAskManagerLockedOut(t *testing.T) {
	t.Parallel()
	a := startAsk(t, func(o *Options) { o.AuthFailures = 3 })
	step := a.annStep(t)
	for range 3 {
		callAPI(t, a.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"wrong-placeholder"}`)
	}
	if status, text := a.ask(t, step.Pending); status != 429 {
		t.Errorf("locked out: %d %s", status, text)
	}
	a.s.notices.Wait()
	if rows := a.rows(t); len(rows) != 0 {
		t.Errorf("rows %v", rows)
	}
}

// The pending step is in no audit row, log line or command row; the row is
// of the request's own action.
func TestAskManagerNoPendingKept(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	step := a.annStep(t)
	a.asked(t, step.Pending)
	a.ask(t, "another-placeholder-step")
	rows := auditRows(t, a.ts, "secret", "")
	var seen int
	for _, row := range rows {
		if strings.Contains(string(row.Detail), step.Pending) || strings.Contains(string(row.Detail), "another-placeholder-step") {
			t.Errorf("the pending step in the row %s %s", row.Action, row.Detail)
		}
		if row.Action != "second_factor.ask" {
			continue
		}
		seen++
		if row.CommandID != 0 || row.Target != "user:ann" && row.Target != "" {
			t.Errorf("row %+v", row)
		}
	}
	if seen != 1 {
		t.Errorf("%d rows of the request, want 1", seen)
	}
	a.s.notices.Wait()
	if n := a.log.Count(0, testkit.Contains(step.Pending)); n != 0 {
		t.Errorf("%d log lines with the pending step", n)
	}
}

// Only a sign-in's code step after the password asks: a provider's does not.
func TestAskManagerStepKinds(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		step pendingSecond
		may  bool
	}{
		"the code after the password": {pendingSecond{}, true},
		"a provider's":                {pendingSecond{provider: true}, false},
		"a code in place of one":      {pendingSecond{byCode: true}, false},
		"a password asked again":      {pendingSecond{login: pendingLogin{purpose: purposeProof}}, false},
		"a factor to set up":          {pendingSecond{asks: asksSetup}, false},
		"the one-time code":           {pendingSecond{asks: asksOneTimeCode}, false},
		"a password to choose":        {pendingSecond{asks: asksPassword}, false},
	} {
		if got := c.step.mayAsk(); got != c.may {
			t.Errorf("%s: %v", name, got)
		}
	}
}
