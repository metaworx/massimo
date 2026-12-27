// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The request to a manager (second_ask.go; AP Mail v1.0, Block 8) where it
// is moot, refused, cut short or dropped, and what its mail says.

import (
	"context"
	"mime"
	netmail "net/mail"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// askRows are the rows of kind.
func (a askRig) askRows(t *testing.T, kind string) []store.OutboxMail {
	t.Helper()
	return slices.DeleteFunc(a.rows(t), func(m store.OutboxMail) bool { return m.Kind != kind })
}

// held pauses the outbox and has ann ask, so that the request waits.
func (a askRig) held(t *testing.T) secondAnswer {
	t.Helper()
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	step := a.annStep(t)
	if status, text := a.ask(t, step.Pending); status != 200 {
		t.Fatalf("ask: %d %s", status, text)
	}
	a.s.notices.Wait()
	// the outbox has tried its oldest mail, put it back and marked every row
	// as waiting: queued alone, a row may still be claimed
	testkit.Eventually(t, "the outbox paused", func() bool {
		return !slices.ContainsFunc(a.rows(t), func(m store.OutboxMail) bool {
			return m.State != store.MailQueued || m.HeldSince.IsZero()
		})
	})
	if rows := a.askRows(t, kindFactorAsk); len(rows) != 1 || !rows[0].Expires.Equal(rows[0].Created.Add(factorAskWindow)) {
		t.Fatalf("the waiting request: %+v", rows)
	}
	return step
}

// resume lets the outbox send again and waits until the request has ended,
// and returns how it did and the mails of it the smarthost took.
func (a askRig) resume(t *testing.T) (string, int) {
	t.Helper()
	a.fake.SetReply(smtpfake.AUTH, "")
	a.s.mailChanged()
	// other mails go before it: a wait for each that ends
	ended := func() (n int) {
		for _, m := range a.rows(t) {
			if m.State != store.MailQueued && m.State != store.MailSending {
				n++
			}
		}
		return n
	}
	var state string
	for {
		had := ended()
		state = a.askRows(t, kindFactorAsk)[0].State
		if state != store.MailQueued && state != store.MailSending {
			break
		}
		testkit.Eventually(t, "the request ended", func() bool { return ended() > had })
	}
	subject := mailTables(t)["en"]["mail."+kindFactorAsk+".subject"]
	taken := 0
	for _, m := range a.fake.Messages() {
		msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
		if err != nil {
			t.Fatal(err)
		}
		got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil {
			t.Fatal(err)
		}
		if got == subject {
			taken++
		}
	}
	return state, taken
}

// A request that waited is not sent once it is moot.
func TestAskManagerMootAtSend(t *testing.T) {
	t.Parallel()
	reset := func(a askRig, t *testing.T) {
		if _, _, err := a.st.ResetFactor(t.Context(), a.ann.ID); err != nil {
			t.Fatal(err)
		}
	}
	for name, moot := range map[string]func(askRig, *testing.T){
		"the factor reset and set up anew": func(a askRig, t *testing.T) { reset(a, t); a.factor(t) },
		"the asking user is disabled": func(a askRig, t *testing.T) {
			if _, err := a.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		},
		"the asking user has ended": func(a askRig, t *testing.T) {
			if _, err := a.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.ExpiresAt = a.clock.Now(); return nil }, 0); err != nil {
				t.Fatal(err)
			}
		},
		"the asking user has changed the password": func(a askRig, t *testing.T) {
			if err := a.st.SetPassword(t.Context(), "ann", "another secret 1", 0); err != nil {
				t.Fatal(err)
			}
		},
		"the factor turned off": func(a askRig, t *testing.T) {
			if err := a.st.DropFactor(t.Context(), a.ann.ID, false); err != nil {
				t.Fatal(err)
			}
		},
		"the manager may reset no more": func(a askRig, t *testing.T) {
			a.manager(t, "olaf", store.RoleOwner)
			if _, err := a.st.UpdateUser(t.Context(), "olga", func(u *store.User) error { u.Role = store.RoleViewer; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		},
		"the manager's address is removed": func(a askRig, t *testing.T) {
			if _, err := a.st.SetEmail(t.Context(), a.olga.ID, "", a.clock.Now(), 0); err != nil {
				t.Fatal(err)
			}
		},
		"the asking user is deleted": func(a askRig, t *testing.T) {
			if err := a.st.DeleteUser(t.Context(), "ann", 0); err != nil {
				t.Fatal(err)
			}
		},
		"the manager is deleted": func(a askRig, t *testing.T) {
			a.manager(t, "olaf", store.RoleOwner)
			if err := a.st.DeleteUser(t.Context(), "olga", 0); err != nil {
				t.Fatal(err)
			}
			// at once, unlike a notice of the deleted user's, which waits
			if rows := a.askRows(t, kindFactorAsk); rows[0].State != store.MailCancelled || rows[0].Body != "" {
				t.Errorf("the deleted manager's request: %s", rows[0].State)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAsk(t)
			a.held(t)
			moot(a, t)
			if state, taken := a.resume(t); state != store.MailCancelled || taken != 0 {
				t.Errorf("%s, %d sent", state, taken)
			}
		})
	}
	t.Run("not moot", func(t *testing.T) {
		t.Parallel()
		a := startAsk(t)
		a.held(t)
		if state, taken := a.resume(t); state != store.MailSent || taken != 1 {
			t.Errorf("%s, %d sent", state, taken)
		}
	})
}

// Signing in with the factor cancels the waiting request at once.
func TestAskManagerSignInCancels(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	step := a.held(t)
	if got := answerSecond(t, a.ts, step.Pending, "code", a.wrongCode()); got.status != 401 {
		t.Fatalf("a wrong code: %d %s", got.status, got.text)
	}
	if rows := a.askRows(t, kindFactorAsk); rows[0].State != store.MailQueued {
		t.Fatalf("a wrong code: %s", rows[0].State)
	}
	if got := answerSecond(t, a.ts, step.Pending, "code", a.code()); got.status != 200 {
		t.Fatalf("the code: %d %s", got.status, got.text)
	}
	if rows := a.askRows(t, kindFactorAsk); rows[0].State != store.MailCancelled || rows[0].Body != "" {
		t.Errorf("after the sign-in: %s", rows[0].State)
	}
}

// A request that waited a day is given up.
func TestAskManagerExpires(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.held(t)
	a.clock.Add(factorAskWindow)
	if state, taken := a.resume(t); state != store.MailFailed || taken != 0 {
		t.Errorf("%s, %d sent", state, taken)
	}
}

// A panic while a request is queued ends nothing, and the day is not spent.
func TestAskManagerPanic(t *testing.T) {
	t.Parallel()
	first := true
	a := startAsk(t, func(o *Options) {
		o.askQueuing = func(context.Context) {
			if first {
				first = false
				panic("a test's")
			}
		}
	})
	step := a.annStep(t)
	a.ask(t, step.Pending)
	a.s.notices.Wait()
	if rows := a.rows(t); len(rows) != 0 {
		t.Fatalf("rows %v", rows)
	}
	if got := a.asked(t, a.annStep(t).Pending); len(got) != 2 {
		t.Errorf("after the panic: %d mails", len(got))
	}
}

// A stop of the server between the day's claim and the queueing cuts
// nothing short.
func TestAskManagerStopWhileQueuing(t *testing.T) {
	t.Parallel()
	claimed, stopped, held := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	a := startAsk(t, func(o *Options) {
		o.askQueuing = func(ctx context.Context) {
			close(claimed)
			<-stopped
			held <- ctx.Err()
		}
	})
	a.ask(t, a.annStep(t).Pending)
	<-claimed
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.stop()
	}()
	testkit.Eventually(t, "the server stopping", func() bool {
		if a.s.track() == nil {
			return true
		}
		a.s.wg.Done()
		return false
	})
	close(stopped)
	if err := <-held; err != nil {
		t.Errorf("the request's context ended with the server: %v", err)
	}
	<-done
	if rows := a.askRows(t, kindFactorAsk); len(rows) != 1 {
		t.Errorf("%d requests queued while the server stopped", len(rows))
	}
}

// Where the queueing fails for every manager, the day is not spent.
func TestAskManagerFailureReleases(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	raw := storekit.Raw(t, a.st)
	if _, err := raw.Exec(`CREATE TRIGGER fail_ask BEFORE INSERT ON mail_outbox WHEN NEW.kind = 'factor_ask' BEGIN SELECT RAISE(ABORT, 'a test''s'); END`); err != nil {
		t.Fatal(err)
	}
	a.ask(t, a.annStep(t).Pending)
	a.s.notices.Wait()
	if _, err := raw.Exec(`DROP TRIGGER fail_ask`); err != nil {
		t.Fatal(err)
	}
	if got := a.asked(t, a.annStep(t).Pending); len(a.recipients(t, got, kindFactorAsk)) != 1 {
		t.Errorf("after the failure: %v", got)
	}
}

// Only the first ask of a live step writes an audit row.
func TestAskManagerAuditRows(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	count := func() (n int) {
		for _, row := range auditRows(t, a.ts, "secret", "") {
			if row.Action == "second_factor.ask" {
				n++
			}
		}
		return n
	}
	for range 40 {
		a.ask(t, "no-such-step")
	}
	if n := count(); n != 0 {
		t.Errorf("%d rows of requests with no step", n)
	}
	step := a.annStep(t)
	for range 40 {
		a.ask(t, step.Pending)
	}
	a.s.notices.Wait()
	if n := count(); n != 1 {
		t.Errorf("%d rows of one step's requests", n)
	}
	// the log names who asked, as the mail that says more asked promises
	named := 0
	for _, rec := range a.log.Since(0, func(testkit.Record) bool { return true }) {
		if strings.Contains(rec.Line, "a reset of a second factor asked") && strings.Contains(rec.Line, "user=ann") {
			named++
		}
	}
	if named != 1 {
		t.Errorf("%d lines of the request", named)
	}
}

// One ask is mailed to factorAsksPerAsk managers at most: the lowest rank
// that suffices first, then those with the fewest requests today, those
// whose day is full last.
func TestAskManagerBoundsRecipients(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.roles(t)
	var ids []int64
	for i := range factorAsksPerAsk + 1 {
		ids = append(ids, a.manager(t, "c"+strconv.Itoa(i), "clerk").ID)
	}
	ann, _, err := a.st.User(t.Context(), "ann")
	if err != nil {
		t.Fatal(err)
	}
	pick := func() (out []int64) {
		got, err := a.s.factorResetters(t.Context(), ann, a.clock.Now(), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range got {
			out = append(out, r.id)
		}
		return out
	}
	// the owner ranks above the clerks
	if got := pick(); !slices.Equal(got, ids[:factorAsksPerAsk]) {
		t.Errorf("picked %v of %v", got, ids)
	}
	// one request today puts the first clerk behind the others
	a.asksOf(t, ids[0], 1)
	if got := pick(); !slices.Equal(got, ids[1:]) {
		t.Errorf("after a request of the first: %v of %v", got, ids)
	}
	// a full day puts it behind the owner too
	a.asksOf(t, ids[0], factorAsksPerManager)
	a.asksOf(t, ids[1], factorAsksPerManager)
	if got := pick(); got[len(got)-1] != a.olga.ID || slices.Contains(got, ids[0]) {
		t.Errorf("with full days: %v, owner %d", got, a.olga.ID)
	}
	got := a.asked(t, a.annStep(t).Pending)
	if n := len(a.recipients(t, got, kindFactorAsk)); n != factorAsksPerAsk {
		t.Errorf("%d managers mailed", n)
	}
}

// asksOf adds rows of n requests to the manager id, as sent today.
func (a askRig) asksOf(t *testing.T, id int64, n int) {
	t.Helper()
	now := a.clock.Now()
	for range n {
		row := store.OutboxMail{MessageID: "<x@example.org>", Kind: kindFactorAsk, Class: store.MailAsk, UserID: id,
			GiveUp: now, NextTry: now.Add(48 * time.Hour), Created: now}
		if _, err := a.st.QueueAsk(t.Context(), "none", row, "b", now, func([]store.OutboxMail) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := storekit.Raw(t, a.st).Exec(`UPDATE mail_outbox SET state = 'sent', sent_at = created_at, body = '' WHERE message_id = '<x@example.org>'`); err != nil {
		t.Fatal(err)
	}
}

// A provider's sign-in does not ask.
func TestAskManagerProviderStep(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	signIn := viaProvider(t, r, anna)
	if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
		t.Fatal(err)
	}
	step := signIn()
	if step.Pending == "" || step.Second != "totp" || strings.Contains(step.text, "ask_manager") {
		t.Fatalf("the provider's step: %d %s", step.status, step.text)
	}
	if status, text := callAPI(t, r.ts, "POST", askManagerRoute, "", `{"pending":"`+step.Pending+`"}`); status != 400 {
		t.Errorf("a provider's step asks: %d %s", status, text)
	}
}

// What changed since the password was given ends the request.
func TestAskManagerChangedSinceTheStep(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(askRig, *testing.T)
		status int
		code   string
	}{
		"password sign-in switched off": {func(a askRig, t *testing.T) {
			if err := a.st.SetSetting(t.Context(), store.PasswordLoginKey, false); err != nil {
				t.Fatal(err)
			}
		}, 403, "login_password_off"},
		"the user changed": {func(a askRig, t *testing.T) {
			if _, err := a.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.DisplayName = "Ann"; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}, 401, "2fa_not_started"},
		"the factor gone": {func(a askRig, t *testing.T) {
			// the row alone, so that no version of the user moves
			if _, err := storekit.Raw(t, a.st).Exec(`DELETE FROM user_factors WHERE user_id = ?`, a.ann.ID); err != nil {
				t.Fatal(err)
			}
		}, 401, "2fa_not_started"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAsk(t)
			step := a.annStep(t)
			c.change(a, t)
			if status, text := a.ask(t, step.Pending); status != c.status || answerCode(text) != c.code {
				t.Errorf("%d %s", status, text)
			}
			a.s.notices.Wait()
			if rows := a.rows(t); len(rows) != 0 {
				t.Errorf("rows %v", rows)
			}
		})
	}
}

// A scoped manager resets the guest it made alone.
func TestAskManagerScopedManager(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	owner := m.user(t, "olga", store.RoleOwner, 0)
	for _, c := range []struct {
		by, of store.User
		may    bool
	}{
		{m.mia, m.dave, true},
		{m.mia, m.zed, false},
		{owner, m.zed, true},
		{m.mia, m.mia, false},
	} {
		if got := m.s.mayResetFactorOf(t.Context(), c.by, c.of, m.clock.Now()); got != c.may {
			t.Errorf("%s of %s: %v", c.by.Name, c.of.Name, got)
		}
	}
}

// An owner who asks is mailed to the other owners, and to nobody where it is
// the only one.
func TestAskManagerOwnerAsks(t *testing.T) {
	t.Parallel()
	for name, two := range map[string]bool{"the only owner": false, "one of two": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAsk(t)
			if two {
				a.manager(t, "olaf", store.RoleOwner)
			}
			if _, err := a.st.SetFactor(t.Context(), a.olga.ID, secondSecret, 0); err != nil {
				t.Fatal(err)
			}
			got := a.asked(t, a.step(t, "olga", olgaPassword).Pending)
			var want []string
			if two {
				want = []string{"olaf"}
			}
			if have := a.recipients(t, got, kindFactorAsk); !slices.Equal(have, want) {
				t.Errorf("mailed %q, want %q", have, want)
			}
		})
	}
}

// The manager's mail names the page's own control, says to check before how
// to reset, warns, and says what to do with the one-time code.
func TestAskManagerMailText(t *testing.T) {
	t.Parallel()
	for lang, texts := range mailTables(t) {
		how := texts["mail.factor_ask.how"]
		for _, s := range []string{texts["users.resetSecondItem"], texts["nav.settingsTitle"] + " → " + texts["users.title"], "⋯"} {
			if s == "" || !strings.Contains(how, s) {
				t.Errorf("%s: how does not say %q: %q", lang, s, how)
			}
		}
		if lang == "nl" {
			for k, v := range texts {
				if strings.HasPrefix(k, "mail.factor_ask") && strings.ContainsAny(v, "‘") {
					t.Errorf("nl: %s quotes with ‘’: %q", k, v)
				}
			}
		}
	}
	a := startAsk(t)
	got := a.asked(t, a.annStep(t).Pending)
	texts := mailTables(t)["en"]
	var body string
	for _, m := range got {
		if m.subject == texts["mail.factor_ask.subject"] {
			body = m.body
		}
	}
	last := -1
	for _, key := range []string{"intro", "warning", "check", "denied", "how", "code"} {
		line := strings.ReplaceAll(texts["mail.factor_ask."+key], "{user}", "ann")
		at := strings.Index(body, line)
		if line == "" || at <= last {
			t.Errorf("%s is not after what comes before it: %q", key, body)
		}
		last = at
	}
}

// A manager whose address is removed is not mailed, though the old one still
// gets its notices.
func TestAskManagerNeverTheOldAddress(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	if _, err := a.st.SetEmail(t.Context(), a.olga.ID, "", a.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	e, _, err := a.st.UserEmail(t.Context(), a.olga.ID)
	if err != nil || !slices.Contains(e.Receives(a.clock.Now()), "olga@example.org") {
		t.Fatalf("the old address gets no notices: %+v %v", e, err)
	}
	ann, _, err := a.st.User(t.Context(), "ann")
	if err != nil {
		t.Fatal(err)
	}
	got, err := a.s.factorResetters(t.Context(), ann, a.clock.Now(), time.Now())
	if err != nil || len(got) != 0 {
		t.Errorf("picked %v %v", got, err)
	}
}

// While a restore of the users holds mail off, the request is as on a server
// that sends none: the step offers none and takes none, and nothing is
// queued. The restore cancels the one that waited, so its day of life never
// runs on into the hold or past it; once mail is on again it is asked anew.
func TestAskManagerHeldByRestore(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.clock.Add(time.Since(a.clock.Now()))
	// taken before the request, so the restored account has asked nobody
	dir := backupDir(t, a.addressRig)
	a.held(t)
	a.addressRig.step(t, "the restore", func() {
		if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir}); err != nil {
			t.Fatal(err)
		}
		a.s.wakeMail()
	})
	cancelled := func() {
		t.Helper()
		rows := a.askRows(t, kindFactorAsk)
		if len(rows) != 1 || rows[0].State != store.MailCancelled {
			t.Fatalf("the requests: %+v", rows)
		}
	}
	cancelled()

	step := a.annStep(t)
	if strings.Contains(step.text, "ask_manager") {
		t.Errorf("the request is offered while mail is held: %s", step.text)
	}
	before := len(a.rows(t))
	if status, text := a.ask(t, step.Pending); status != 409 || !strings.Contains(text, `"mail_off"`) {
		t.Errorf("ask while held: %d %s", status, text)
	}
	a.s.notices.Wait()
	if got := len(a.rows(t)); got != before {
		t.Errorf("a held request queued %d mails", got-before)
	}

	a.fake.SetReply(smtpfake.AUTH, "")
	switchMailOn(t, a.addressRig)
	cancelled()
	step = a.annStep(t)
	if !strings.Contains(step.text, "ask_manager") {
		t.Errorf("the request is not offered again: %s", step.text)
	}
	if have := a.recipients(t, a.asked(t, step.Pending), kindFactorAsk); !slices.Equal(have, []string{"olga"}) {
		t.Errorf("mailed after the hold: %q", have)
	}
}

// The switch of the security notices silences the asking user's notice and
// not the request to the managers, which is no notice.
func TestAskManagerNoticesOff(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	if _, _, err := a.st.SetMail(t.Context(), func(m *store.Mail) error { m.NoticesOff = true; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	a.s.mailChanged()
	step := a.annStep(t)
	got := a.asked(t, step.Pending)
	if have := a.recipients(t, got, kindFactorAsk); !slices.Equal(have, []string{"olga"}) {
		t.Errorf("mailed %q", have)
	}
	if have := a.recipients(t, got, noticeFactorAsked); len(have) != 0 {
		t.Errorf("a notice with notices off goes to %q", have)
	}
	if rows := a.askRows(t, noticeFactorAsked); len(rows) != 0 {
		t.Errorf("queued: %+v", rows)
	}
}
