// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The outbox of account mail (mail_outbox.go; AP Mail v1.0, Block 3), its
// clock a testkit.Clock and its smarthost the kit's fake.

import (
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// outboxRig is a server with mail set up to the fake smarthost, its
// outbox on a clock of the test's.
type outboxRig struct {
	*rig
	fired *atomic.Int64 // the worker's timers that came due
	clock *testkit.Clock
	fake  *smtpfake.Server
	dir   string
	o     Options
}

var outboxStart = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// firedClock is the worker's clock that counts the timers that came due.
type firedClock struct {
	kitClock
	fired *atomic.Int64
}

func (c firedClock) AfterFunc(d time.Duration, f func()) notify.Timer {
	return c.kitClock.AfterFunc(d, func() {
		c.fired.Add(1)
		f()
	})
}

// startOutbox starts a server in users mode and sets mail up to a fake
// smarthost of the options fo, whose user is massimo; change edits the
// server's options.
func startOutbox(t *testing.T, fo smtpfake.Options, change ...func(*Options)) *outboxRig {
	t.Helper()
	if fo.User == "" {
		fo.User, fo.Password = "massimo", mailPass
	}
	r := &outboxRig{clock: testkit.NewClock(outboxStart), fake: smtpfake.Start(t, fo), dir: t.TempDir(), fired: &atomic.Int64{}}
	r.o = storeOptions(t, r.dir, "secret")
	r.o.mailClock = firedClock{kitClock{r.clock}, r.fired}
	r.o.mailKinds = map[string]mailKind{"notice": {class: store.MailNotice}, "reset": {class: store.MailReset}}
	for _, c := range change {
		c(&r.o)
	}
	r.start(t)
	r.put(t, mailBody(r.fake, mailPass))
	return r
}

// start starts a server with the rig's options, and waits for its worker.
func (r *outboxRig) start(t *testing.T) {
	t.Helper()
	r.rig = startServer(t, withLog(slog.LevelDebug), withOptions(r.o))
	if r.o.Store.ReadOnly() {
		return
	}
	testkit.Eventually(t, "the outbox's first wait", func() bool { return r.s.outbox.armed.Load() > 0 })
}

// step does what wakes the worker, and waits for its next wait.
func (r *outboxRig) step(t *testing.T, what string, do func()) {
	t.Helper()
	n := r.s.outbox.armed.Load()
	do()
	testkit.Eventually(t, "the outbox after "+what, func() bool { return r.s.outbox.armed.Load() > n })
}

// pass moves the clock on by d, which makes the worker's timer due.
func (r *outboxRig) pass(t *testing.T, d time.Duration) {
	t.Helper()
	r.step(t, "the clock moved on by "+d.String(), func() { r.clock.Add(d) })
}

// advance moves the clock on by d and, where that made the worker's timer
// due, waits for the worker's next wait.
func (r *outboxRig) advance(t *testing.T, d time.Duration) {
	t.Helper()
	n, fired := r.s.outbox.armed.Load(), r.fired.Load()
	r.clock.Add(d) // runs a due timer before it returns
	if r.fired.Load() > fired {
		testkit.Eventually(t, "the outbox after its timer", func() bool { return r.s.outbox.armed.Load() > n })
	}
}

// settlePassword makes the password that the user name got count for the
// mail settings at once, as one given long ago does (firstPasswordHold):
// for a rig whose user had none and is not about the wait.
func settlePassword(t *testing.T, st *store.Store, name string) {
	t.Helper()
	if _, err := storekit.Raw(t, st).ExecContext(t.Context(), `UPDATE users SET password_first_set_at = NULL WHERE name = ?`, name); err != nil {
		t.Fatal(err)
	}
}

// put changes the mail settings.
func (r *outboxRig) put(t *testing.T, body string) {
	t.Helper()
	r.step(t, "a settings change", func() {
		if !r.o.asksOff {
			// a rig that asks for the password: the server's own token proves its user's
			owner, ok, err := r.st.User(t.Context(), store.BootstrapUser)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			// where mail goes is changed with a password alone, which the
			// bootstrap user gets here where a test gave it none
			if !owner.HasPassword {
				if err := r.st.SetPassword(t.Context(), store.BootstrapUser, "the rig's password 1", 0); err != nil {
					t.Fatal(err)
				}
				settlePassword(t, r.st, store.BootstrapUser)
			}
			if code, why := askedWith(t, r.ts, "PUT", mailRoute, "secret", body, proofFor(t, r.s, owner.ID)); code != 200 {
				t.Fatalf("put: %d %s", code, why)
			}
			return
		}
		if code, _, text := mailCall(t, r.rig, "PUT", mailRoute, "secret", body); code != 200 {
			t.Fatalf("put: %d %s", code, text)
		}
	})
}

// queue queues a mail, which must be taken, and waits for the worker.
func (r *outboxRig) queue(t *testing.T, m outgoingMail) {
	t.Helper()
	r.step(t, "a mail queued", func() { r.add(t, m, mailQueued) })
}

// add queues a mail and checks the answer.
func (r *outboxRig) add(t *testing.T, m outgoingMail, want mailQueueResult) {
	t.Helper()
	got, err := r.s.queueMail(t.Context(), m)
	if err != nil || got != want {
		t.Fatalf("queue %s: %d %v, want %d", m.To, got, err, want)
	}
}

func (r *outboxRig) rows(t *testing.T) []store.OutboxMail {
	t.Helper()
	rows, err := r.st.OutboxMails(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// states are the rows' states, the oldest first.
func (r *outboxRig) states(t *testing.T) string {
	t.Helper()
	var out []string
	for _, m := range r.rows(t) {
		out = append(out, m.State)
	}
	return strings.Join(out, " ")
}

func (r *outboxRig) wantStates(t *testing.T, want string) {
	t.Helper()
	if got := r.states(t); got != want {
		t.Fatalf("states %q, want %q", got, want)
	}
}

// lines counts the lines of a command the smarthost received.
func (r *outboxRig) lines(command string) int {
	return r.fake.Lines.Count(0, func(l string) bool { return strings.HasPrefix(l, command) })
}

// recipients are the envelope recipients of the mails taken, in order.
func (r *outboxRig) recipients() string {
	var out []string
	for _, m := range r.fake.Messages() {
		out = append(out, strings.TrimSuffix(m.To[0], "@example.org"))
	}
	return strings.Join(out, " ")
}

// mailLines are the log's lines of kind mail, the oldest first, as their
// level and state.
func (r *outboxRig) mailLines(t *testing.T) string {
	t.Helper()
	var out []string
	evs := storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "mail", Limit: 100})
	slices.Reverse(evs)
	for _, e := range evs {
		var data struct {
			Summary struct {
				State string `json:"state"`
			} `json:"summary"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			t.Fatal(err)
		}
		out = append(out, strconv.Itoa(e.Level)+":"+data.Summary.State)
	}
	return strings.Join(out, " ")
}

var (
	lineFailing = strconv.Itoa(store.LevelWarn) + ":failing"
	linePaused  = strconv.Itoa(store.LevelWarn) + ":paused"
	lineOK      = strconv.Itoa(store.LevelInfo) + ":ok"
)

// testMail is a mail to name@example.org, an address of no user.
func testMail(name string) outgoingMail {
	return outgoingMail{Kind: "test", To: name + "@example.org",
		Subject: "Outbox subject", Body: "outbox-body-plain-7\n"}
}

// verified is a mail to name@example.org, the verified address of the user
// name, whom it makes where there is none: what the outbox reads the
// address's state from.
func (r *outboxRig) verified(t *testing.T, name string) outgoingMail {
	t.Helper()
	ctx := t.Context()
	u, ok, err := r.st.User(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		if u, err = r.st.AddUser(ctx, store.User{Name: name, Role: store.RoleViewer}, "", 0); err != nil {
			t.Fatal(err)
		}
		if took, err := r.st.ProviderEmail(ctx, u.ID, mailIdentityOf(t, r.st, u.ID), name+"@example.org", r.clock.Now()); err != nil || !took {
			t.Fatal(took, err)
		}
	}
	m := testMail(name)
	m.UserID = u.ID
	return m
}

// noAddress fails where a log line holds a recipient's address.
func (r *outboxRig) noAddress(t *testing.T) {
	t.Helper()
	for _, rec := range r.log.Since(0, func(testkit.Record) bool { return true }) {
		if strings.Contains(rec.Line, "@example.org") && !strings.Contains(rec.Line, "***@example.org") &&
			!strings.Contains(rec.Line, "massimo@example.org") {
			t.Errorf("an unmasked address in %s", rec.Line)
		}
	}
}

// A mail is kept with its body sealed until the smarthost has taken it, then
// the body is erased; the row keeps the Message-ID sent. After 30 days it
// goes.
func TestMailOutboxSendsAndErases(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Hold: smtpfake.End})
	release := r.fake.Gate.Hold()
	defer release()
	r.add(t, testMail("anna"), mailQueued)
	r.fake.Lines.Await(t, 0, "the message's final dot", func(l string) bool { return l == "." })
	rows := r.rows(t)
	if len(rows) != 1 || rows[0].State != store.MailSending || !strings.HasPrefix(rows[0].Body, "v2:") {
		t.Fatalf("held: %+v", rows)
	}
	for _, name := range []string{store.FileName, store.FileName + "-wal"} {
		if b, err := os.ReadFile(filepath.Join(r.dir, name)); err == nil && strings.Contains(string(b), "outbox-body-plain-7") {
			t.Errorf("%s holds the body", name)
		}
	}
	r.step(t, "the reply", release)
	rows = r.rows(t)
	msgs := r.fake.Messages()
	if rows[0].State != store.MailSent || rows[0].Body != "" || rows[0].ReplyCode != 250 || rows[0].SentAt.IsZero() || len(msgs) != 1 ||
		!strings.Contains(msgs[0].Data, "Message-ID: "+rows[0].MessageID) || !strings.Contains(msgs[0].Data, "outbox-body-plain-7") {
		t.Fatalf("sent: %+v %+v", rows, msgs)
	}
	r.noAddress(t)
	r.pass(t, mailKeep-time.Hour)
	r.wantStates(t, store.MailSent)
	r.pass(t, 2*time.Hour)
	r.wantStates(t, "")
}

// A temporary failure is tried again after 1, 5 and 30 minutes, 2 hours and
// then every 6 hours, and given up after 24 hours; one warning line says
// that mail fails, and one that it goes out again.
func TestMailOutboxBackoff(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.MAIL: "451 4.3.0 try later"}})
	r.queue(t, testMail("anna"))
	tries := 1
	for _, d := range []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 6 * time.Hour, 6 * time.Hour} {
		if got := r.lines("MAIL "); got != tries {
			t.Fatalf("after try %d: %d tries", tries, got)
		}
		if next := r.rows(t)[0].NextTry; !next.Equal(r.clock.Now().Add(d)) {
			t.Fatalf("try %d: the next at %v, want %v on", tries, next, d)
		}
		r.advance(t, d-time.Second)
		if got := r.lines("MAIL "); got != tries {
			t.Fatalf("a try before %v passed", d)
		}
		r.pass(t, time.Second)
		tries++
	}
	if rows := r.rows(t); r.lines("MAIL ") != tries || rows[0].State != store.MailQueued || rows[0].Tries != tries || rows[0].ReplyCode != 451 ||
		!rows[0].NextTry.Equal(outboxStart.Add(mailGiveUp)) {
		t.Fatalf("after %d tries: %d, %+v", tries, r.lines("MAIL "), rows)
	}
	// the last try is at 24 hours, and gives it up
	r.pass(t, outboxStart.Add(mailGiveUp).Sub(r.clock.Now()))
	rows := r.rows(t)
	if rows[0].State != store.MailFailed || rows[0].Body != "" || rows[0].Tries != tries+1 {
		t.Fatalf("given up: %+v", rows)
	}
	if got := r.mailLines(t); got != lineFailing {
		t.Errorf("lines: %q", got)
	}
	r.fake.SetReply(smtpfake.MAIL, "")
	r.queue(t, testMail("ben"))
	r.wantStates(t, "failed sent")
	if got := r.mailLines(t); got != lineFailing+" "+lineOK {
		t.Errorf("lines: %q", got)
	}
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/log/alerts", "secret", ""); strings.Contains(text, `"kind":"mail"`) {
		t.Errorf("the alert is not settled: %s", text)
	}
	r.noAddress(t)
}

// A 5xx to RCPT or DATA fails the mail; one before, a TLS failure and a lost
// password pause the outbox, which keeps the mail and counts no try.
func TestMailOutboxRefusals(t *testing.T) {
	t.Parallel()
	no := "554 5.0.0 not here"
	for _, c := range []struct {
		name   string
		fake   smtpfake.Options
		paused bool
	}{
		{"greeting", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.Greeting: no}}, true},
		{"EHLO", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.EHLO: no, smtpfake.HELO: no}}, true},
		{"STARTTLS", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.STARTTLS: no}}, true},
		{"TLS", smtpfake.Options{MaxTLS: tls.VersionTLS11}, true},
		{"AUTH", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}}, true},
		{"MAIL", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.MAIL: no}}, true},
		{"RCPT", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: "550 5.1.1 anna@example.org unknown"}}, false},
		{"DATA", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.DATA: no}}, false},
		{"end", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.End: no}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startOutbox(t, c.fake)
			r.queue(t, testMail("anna"))
			row := r.rows(t)[0]
			if c.paused {
				if row.State != store.MailQueued || row.Tries != 0 || row.Body == "" || row.HeldSince.IsZero() || r.mailLines(t) != linePaused {
					t.Fatalf("paused: %+v, lines %q", row, r.mailLines(t))
				}
			} else if row.State != store.MailFailed || row.Body != "" || row.Tries != 1 || r.mailLines(t) != "" {
				t.Fatalf("failed: %+v, lines %q", row, r.mailLines(t))
			}
			r.noAddress(t)
		})
	}
}

// A password that does not open pauses the outbox without a connection.
func TestMailOutboxLostPassword(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	m, _, err := r.st.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m.Host = "127.0.0.1" // the password was entered for localhost
	if err := r.st.SetSetting(t.Context(), store.MailKey, m); err != nil {
		t.Fatal(err)
	}
	r.queue(t, testMail("anna"))
	r.wantStates(t, store.MailQueued)
	if r.lines("EHLO") != 0 || r.mailLines(t) != linePaused {
		t.Errorf("%d EHLOs, lines %q", r.lines("EHLO"), r.mailLines(t))
	}
}

// A paused outbox probes with its oldest mail after 1, 5 and 30 minutes and
// then hourly. A mail waiting for it outlives 24 hours; one with an expiry
// does not.
func TestMailOutboxProbes(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}})
	r.queue(t, testMail("anna"))
	r.queue(t, testMail("ben"))
	short := testMail("cleo")
	short.Expires = outboxStart.Add(10 * time.Hour)
	r.queue(t, short)
	auths := 1
	for _, d := range []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, time.Hour, time.Hour} {
		if got := r.lines("AUTH "); got != auths {
			t.Fatalf("%d AUTHs, want %d", got, auths)
		}
		if d < mailIdle {
			r.advance(t, d-time.Second)
			if got := r.lines("AUTH "); got != auths {
				t.Fatalf("a probe before %v passed", d)
			}
			r.pass(t, time.Second)
		} else {
			r.pass(t, d)
		}
		auths++
	}
	for range 30 {
		r.pass(t, time.Hour)
	}
	r.wantStates(t, "queued queued failed")
	if rows := r.rows(t); rows[0].Tries != 0 {
		t.Fatalf("a probe counted a try: %+v", rows[0])
	}
	// the smarthost put right, the next probe sends what waited
	r.fake.SetReply(smtpfake.AUTH, "")
	r.pass(t, time.Hour)
	r.wantStates(t, "sent sent failed")
	if r.recipients() != "anna ben" {
		t.Errorf("sent to %q", r.recipients())
	}
	if got := r.mailLines(t); got != linePaused+" "+lineOK {
		t.Errorf("lines: %q", got)
	}
}

// A change of the settings ends a pause at once.
func TestMailOutboxResumesOnSettings(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{User: "massimo", Password: "the-right-password"})
	r.queue(t, testMail("anna"))
	r.wantStates(t, store.MailQueued)
	r.put(t, `{"password":"the-right-password"}`)
	r.wantStates(t, store.MailSent)
}

// A queued mail outlives a restart, and one that the server ended while it
// was being sent is sent again, with the same Message-ID.
func TestMailOutboxRestart(t *testing.T) {
	t.Parallel()
	crash := make(chan struct{}, 1)
	crash <- struct{}{}
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.MAIL: "451 4.3.0 try later"}},
		func(o *Options) {
			o.mailCrash = func() bool {
				select {
				case <-crash:
					return true
				default:
					return false
				}
			}
		})
	r.queue(t, testMail("anna"))
	r.stop()
	r.fake.SetReply(smtpfake.MAIL, "")
	r.clock.Add(time.Minute)
	r.start(t)
	// taken by the smarthost, the server gone before it is written
	testkit.Eventually(t, "the send", func() bool { return len(r.fake.Messages()) == 1 })
	testkit.Eventually(t, "the worker's wait after it", func() bool { return r.s.outbox.armed.Load() > 0 })
	r.wantStates(t, store.MailSending)
	r.stop()
	r.start(t)
	r.wantStates(t, store.MailSent)
	msgs, id := r.fake.Messages(), "Message-ID: "+r.rows(t)[0].MessageID
	if len(msgs) != 2 || !strings.Contains(msgs[0].Data, id) || !strings.Contains(msgs[1].Data, id) {
		t.Fatalf("sent twice with one Message-ID: %+v", msgs)
	}
}

// A body moved to another row does not open: its mail fails with a line, and
// the others go.
func TestMailOutboxBodyDoesNotOpen(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}})
	r.queue(t, testMail("anna"))
	r.queue(t, testMail("ben"))
	db := r.db(t)
	rows := r.rows(t)
	if _, err := db.ExecContext(t.Context(), `UPDATE mail_outbox SET body = ? WHERE id = ?`, rows[0].Body, rows[1].ID); err != nil {
		t.Fatal(err)
	}
	r.fake.SetReply(smtpfake.AUTH, "")
	r.pass(t, time.Minute)
	r.wantStates(t, "sent failed")
	r.log.Await(t, 0, "the line of the body", func(rec testkit.Record) bool {
		return strings.Contains(rec.Line, "sealed body does not open")
	})
	r.noAddress(t)
}

// The stop does not wait for a send that hangs.
func TestMailOutboxStopWhileSending(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Hold: smtpfake.Greeting})
	testkit.Cleanup(t, r.fake.Gate.Hold())
	r.add(t, testMail("anna"), mailQueued)
	testkit.Eventually(t, "the send begun", func() bool { return r.states(t) == store.MailSending })
	begun := time.Now()
	r.stop()
	if d := time.Since(begun); d > testkit.Scale(5*time.Second) {
		t.Errorf("the stop took %v", d)
	}
	r.wantStates(t, store.MailSending)
}

// The server's limits make mails wait, which does not use up their 24 hours;
// a security notice has a budget of its own and goes first, a reset last and
// a third of the hourly limit at most; a test mail counts.
func TestMailOutboxServerLimits(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	r.put(t, `{"per_hour":3,"per_day":6}`)
	if got := sendTest(t, r.rig); !got.OK {
		t.Fatalf("test mail: %+v", got)
	}
	// all queued before the worker sees one, so that their order is its own
	r.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	r.queue(t, testMail("anna"))
	for _, m := range []struct{ name, kind string }{{"reset1", "reset"}, {"reset2", "reset"}, {"ben", "test"}, {"cleo", "test"},
		{"dora", "test"}, {"note", "notice"}} {
		q := testMail(m.name)
		if m.kind != "test" {
			q = r.verified(t, m.name) // a reset and a notice go to a verified address alone
		}
		q.Kind = m.kind
		r.queue(t, q)
	}
	r.fake.SetReply(smtpfake.AUTH, "")
	r.put(t, `{"on":true}`)
	// the test mail and two more fill the hour of 3; the notice goes beside
	if got, want := r.recipients(), "recipient note anna ben"; got != want {
		t.Fatalf("sent %q, want %q", got, want)
	}
	r.pass(t, time.Hour)
	// the next hour, within the day's 6
	if got, want := r.recipients(), "recipient note anna ben cleo dora reset1"; got != want {
		t.Fatalf("sent %q, want %q", got, want)
	}
	r.pass(t, time.Hour)
	// a reset an hour, of the hour's three
	r.pass(t, 24*time.Hour)
	if got, want := r.recipients(), "recipient note anna ben cleo dora reset1 reset2"; got != want {
		t.Fatalf("sent %q, want %q", got, want)
	}
}

// The limits of the server and of a recipient, at their edges.
func TestMailOutboxBudgets(t *testing.T) {
	t.Parallel()
	now := outboxStart
	sent := func(class store.MailClass, n int, ago time.Duration) []store.OutboxMail {
		return slices.Repeat([]store.OutboxMail{{Class: class, SentAt: now.Add(-ago)}}, n)
	}
	m := store.Mail{PerHour: 6, PerDay: 9}
	full := append(sent(store.MailNormal, 6, time.Minute), sent(store.MailNormal, 3, 2*time.Hour)...)
	for _, c := range []struct {
		name  string
		class store.MailClass
		sent  []store.OutboxMail
		free  time.Duration // from now; 0 for now
	}{
		{"the hour full", store.MailNormal, sent(store.MailNormal, 6, 10*time.Minute), 50 * time.Minute},
		{"an hour ago is out", store.MailNormal, sent(store.MailNormal, 6, time.Hour), 0},
		{"the day full", store.MailNormal, sent(store.MailNormal, 9, 2*time.Hour), 22 * time.Hour},
		{"a notice beside a full day", store.MailNotice, full, 0},
		{"others beside full notices", store.MailNormal, sent(store.MailNotice, mailNoticesPerDay, time.Minute), 0},
		{"the notices' hour full", store.MailNotice, sent(store.MailNotice, mailNoticesPerHour, time.Minute), 59 * time.Minute},
		{"the notices' day full", store.MailNotice, sent(store.MailNotice, mailNoticesPerDay, 2*time.Hour), 22 * time.Hour},
		{"a third of the hour in resets", store.MailReset, sent(store.MailReset, 2, time.Minute), 59 * time.Minute},
		{"one reset of the third", store.MailReset, sent(store.MailReset, 1, time.Minute), 0},
		{"a normal mail beside full resets", store.MailNormal, sent(store.MailReset, 2, time.Minute), 0},
		{"a third of the day in resets", store.MailReset, sent(store.MailReset, 3, 2*time.Hour), 22 * time.Hour},
	} {
		want := time.Time{}
		if c.free > 0 {
			want = now.Add(c.free)
		}
		if got := budgetFree(c.class, c.sent, m, now); !got.Equal(want) {
			t.Errorf("%s: %v, want %v", c.name, got, want)
		}
	}
}

// The recipient's limits, checked when a mail is queued and logged masked.
func TestMailOutboxRecipientLimits(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	r.put(t, `{"per_hour":1000,"per_day":1000}`)
	// none is sent: the outbox waits for the smarthost
	r.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	fill := func(name, kind string, verified bool, n int) {
		t.Helper()
		q := testMail(name)
		if verified {
			q = r.verified(t, name)
		}
		q.Kind = kind
		for range n {
			r.add(t, q, mailQueued)
		}
		q.To = strings.ToUpper(name) + "@Example.org"
		r.add(t, q, mailLimited)
	}
	fill("new", "test", false, mailUnverifiedPerAddress)
	// an unverified address gets no other kind at all, and a caller's
	// user that does not hold the address makes it no verified one
	unverified := r.verified(t, "anna")
	unverified.To, unverified.Kind = "new@example.org", "notice"
	r.add(t, unverified, mailUnverified)
	unverified.UserID = 0
	r.add(t, unverified, mailUnverified)
	fill("anna", "test", true, mailPerRecipient)
	fill("anna", "notice", true, mailNoticesPerRecipient) // a budget of its own
	fill("ben", "reset", true, mailResetsPerRecipient)
	r.add(t, r.verified(t, "ben"), mailQueued) // the resets' limit is theirs alone
	r.add(t, outgoingMail{Kind: "test", To: "not an address"}, mailBadAddress)
	r.log.Await(t, 0, "the limit's line", func(rec testkit.Record) bool {
		return strings.Contains(rec.Line, "the recipient's limit")
	})
	r.noAddress(t)
	// a day later there is room again
	r.clock.Add(24 * time.Hour)
	r.add(t, testMail("anna"), mailQueued)
}

// Nothing is queued or sent while mail is off or the server has no user,
// whatever the settings say.
func TestMailOutboxOff(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	r.put(t, `{"on":false}`)
	r.add(t, testMail("anna"), mailOff)

	open := &outboxRig{clock: testkit.NewClock(outboxStart), fake: smtpfake.Start(t, smtpfake.Options{}), dir: t.TempDir()}
	open.o = storeOptions(t, open.dir, "")
	open.o.mailClock = kitClock{open.clock}
	pass := mailPass
	if _, _, err := open.o.Store.SetMail(t.Context(), func(m *store.Mail) error {
		m.On, m.Host, m.Port, m.From, m.CA = true, "localhost", open.fake.Port(), "massimo@example.org", open.fake.CA()
		return nil
	}, &pass, 0); err != nil {
		t.Fatal(err)
	}
	open.start(t)
	open.add(t, testMail("anna"), mailOff)
	// a row there already, as after the last user went
	now := open.clock.Now()
	if _, err := open.st.NewMail(t.Context(), store.OutboxMail{MessageID: "<a@example.org>", Kind: "test", Class: store.MailNormal,
		Recipient: "anna@example.org", GiveUp: now.Add(mailGiveUp), NextTry: now, Created: now}, `{"subject":"s","body":"b"}`,
		now, func([]store.OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	open.step(t, "a wake", open.s.wakeMail)
	open.wantStates(t, store.MailQueued)
	if open.lines("EHLO") != 0 {
		t.Errorf("an open server sent mail")
	}
}

// A user removed or disabled has its queued mails cancelled.
func TestMailOutboxUserGone(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}})
	for _, name := range []string{"anna", "ben", "cleo"} {
		u, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: "guest"}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		q := testMail(name)
		q.UserID = u.ID
		r.queue(t, q)
	}
	if _, err := r.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if err := r.st.DeleteUser(t.Context(), "ben", 0); err != nil {
		t.Fatal(err)
	}
	r.wantStates(t, "cancelled cancelled queued")
	if rows := r.rows(t); rows[0].Body != "" || rows[1].Body != "" {
		t.Errorf("a cancelled mail keeps its body: %+v", rows)
	}
	r.fake.SetReply(smtpfake.AUTH, "")
	r.pass(t, time.Minute)
	if r.recipients() != "cleo" {
		t.Errorf("sent to %q", r.recipients())
	}
}

// A restart's or a store's fault: a mail taken and not written, and not put
// back either, is queued again once the store takes writes.
func TestMailOutboxStoreFault(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	db := r.db(t)
	if _, err := db.ExecContext(t.Context(), `CREATE TRIGGER outbox_fault BEFORE UPDATE OF state ON mail_outbox WHEN OLD.state = 'sending'
		BEGIN SELECT RAISE(ABORT, 'a fault of the test'); END`); err != nil {
		t.Fatal(err)
	}
	r.queue(t, testMail("anna"))
	r.wantStates(t, store.MailSending)
	r.pass(t, mailTrouble) // the fault lasts: queued again fails again
	r.wantStates(t, store.MailSending)
	if _, err := db.ExecContext(t.Context(), `DROP TRIGGER outbox_fault`); err != nil {
		t.Fatal(err)
	}
	r.pass(t, mailTrouble)
	r.wantStates(t, store.MailSent)
	if msgs, id := r.fake.Messages(), "Message-ID: "+r.rows(t)[0].MessageID; len(msgs) != 2 || !strings.Contains(msgs[1].Data, id) {
		t.Errorf("sent again with its Message-ID: %d mails", len(msgs))
	}
}

// Twice a day's limit of mails may wait, security notices apart, and none
// waits longer than 72 hours.
func TestMailOutboxQueueBound(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}})
	r.put(t, `{"per_day":1}`)
	r.queue(t, testMail("anna"))
	r.queue(t, testMail("ben"))
	r.add(t, testMail("cleo"), mailFull)
	note := r.verified(t, "cleo")
	note.Kind = "notice"
	r.queue(t, note)
	waiting, err := r.st.QueuedMail(t.Context())
	if err != nil || len(waiting) != 3 || waiting[0].Body != "" {
		t.Fatalf("waiting, their bodies unread: %v %+v", err, waiting)
	}
	r.advance(t, mailMaxAge-time.Second)
	r.wantStates(t, "queued queued queued")
	r.pass(t, time.Second)
	r.wantStates(t, "failed failed failed")

	rows := slices.Repeat([]store.OutboxMail{{Class: store.MailNotice, State: store.MailQueued}}, 2*mailNoticesPerDay)
	if queueFull(rows[1:], store.MailNotice, 1) || !queueFull(rows, store.MailNotice, 1) || queueFull(rows, store.MailNormal, 1) {
		t.Error("the notices' bound")
	}
}

// A row whose recipient or user was changed is not sent.
func TestMailOutboxEditedRow(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 5.7.8 no"}})
	u, err := r.st.AddUser(t.Context(), store.User{Name: "cleo", Role: "guest"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	r.queue(t, testMail("anna"))
	r.queue(t, testMail("ben"))
	rows := r.rows(t)
	db := r.db(t)
	if _, err := db.ExecContext(t.Context(), `UPDATE mail_outbox SET recipient = 'eve@example.org' WHERE id = ?`, rows[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE mail_outbox SET user_id = ? WHERE id = ?`, u.ID, rows[1].ID); err != nil {
		t.Fatal(err)
	}
	r.fake.SetReply(smtpfake.AUTH, "")
	r.pass(t, time.Minute)
	r.wantStates(t, "failed failed")
	if len(r.fake.Messages()) != 0 {
		t.Errorf("sent: %+v", r.fake.Messages())
	}
	r.log.Await(t, 0, "the line of the row", func(rec testkit.Record) bool { return strings.Contains(rec.Line, "not the one sealed") })
}

// Three recipients refused for good in a row are warned of, without a
// pause; a mail that goes settles it.
func TestMailOutboxRefusingRecipients(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: "554 5.7.1 relay access denied"}})
	r.queue(t, r.verified(t, "anna"))
	r.queue(t, r.verified(t, "anna"))
	r.queue(t, r.verified(t, "anna"))
	r.queue(t, testMail("ben"))
	if got := r.mailLines(t); got != "" {
		t.Fatalf("two recipients: %q", got)
	}
	r.queue(t, testMail("cleo"))
	r.queue(t, testMail("dora"))
	refusing := strconv.Itoa(store.LevelWarn) + ":refusing"
	if got := r.mailLines(t); got != refusing {
		t.Fatalf("lines: %q", got)
	}
	r.fake.SetReply(smtpfake.RCPT, "")
	r.queue(t, testMail("eve")) // nothing paused
	r.wantStates(t, "failed failed failed failed failed failed sent")
	if got := r.mailLines(t); got != refusing+" "+lineOK {
		t.Errorf("lines: %q", got)
	}
}

// A 4xx to one recipient raises no warning.
func TestMailOutboxGreylisted(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: "451 4.7.1 greylisted"}})
	r.queue(t, testMail("anna"))
	r.wantStates(t, store.MailQueued)
	if got := r.mailLines(t); got != "" {
		t.Errorf("lines: %q", got)
	}
}

// A warning says as much as is known: a pause after a failure is warned
// of, and after a change of the settings a failure warns anew.
func TestMailOutboxWarningStates(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.MAIL: "451 4.3.0 later"}})
	r.queue(t, testMail("anna"))
	r.fake.SetReply(smtpfake.MAIL, "550 5.7.1 sender refused")
	r.pass(t, time.Minute)
	if got := r.mailLines(t); got != lineFailing+" "+linePaused {
		t.Fatalf("lines: %q", got)
	}
	r.pass(t, time.Minute) // a probe warns no second time
	r.put(t, `{"from_name":"Massimo"}`)
	if got := r.mailLines(t); got != lineFailing+" "+linePaused+" "+linePaused {
		t.Errorf("lines: %q", got)
	}
}

// A kind that is none is refused, and a mail whose expiry is past is not
// counted.
func TestMailOutboxKinds(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	q := testMail("anna")
	q.Kind = "nonsense"
	if _, err := r.s.queueMail(t.Context(), q); err == nil {
		t.Error("an unknown kind taken")
	}
	q = testMail("anna")
	q.Expires = outboxStart
	r.add(t, q, mailExpired)
	r.wantStates(t, "")
}

// db opens the server's store file beside it.
func (r *outboxRig) db(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(r.dir))+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	testkit.Cleanup(t, func() { db.Close() })
	return db
}
