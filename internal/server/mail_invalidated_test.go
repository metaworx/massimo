// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The notices of an invalidation for all (mail_notices.go,
// tellInvalidated; AP IncidentTools v1.3, Block 8), against the fake
// smarthost. A step run on the store is the command line's.

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// startUntold is startNotices with no tick: the test queues by its own call.
func startUntold(t *testing.T) *noticeRig {
	t.Helper()
	return startNotices(t, func(o *Options) { o.maintenanceEvery = time.Hour })
}

// stepped runs the step as the command line does.
func (n *noticeRig) stepped(t *testing.T, step string) store.Invalidation {
	t.Helper()
	var done store.Invalidation
	var err error
	switch step {
	case store.StepSessions:
		done, err = n.st.EndAllSessions(t.Context())
	case store.StepPasswords:
		done, err = n.st.RemoveAllPasswords(t.Context())
	default:
		done, err = n.st.EndAllKeys(t.Context(), "secret")
	}
	if err != nil {
		t.Fatal(err)
	}
	return done
}

// waiting says whether a step still waits to be told.
func (n *noticeRig) waiting(t *testing.T) bool {
	t.Helper()
	_, _, ok, err := n.st.InvalidationUntold(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// invalidated holds got to one notice of the step's text for each of to,
// and to no other; each says a time of the step, since the rig began; none
// holds a link, an actor, an address or a secret.
func (n *noticeRig) invalidated(t *testing.T, got []noticed, step string, secrets []string, to ...string) {
	t.Helper()
	en := mailTables(t)["en"]
	intro := "mail.invalidated.intro"
	if step != store.StepSessions {
		intro = "mail.invalidated_" + step + ".intro"
	}
	var have []string
	for _, m := range got {
		if m.subject != en["mail.invalidated.subject"] {
			continue
		}
		have = append(have, m.to)
		for _, want := range []string{en[intro], "The account's login name: ", en["mail.invalidated.self"]} {
			if !strings.Contains(m.body, want) {
				t.Errorf("no %q in %q", want, m.body)
			}
		}
		zone, _ := n.st.ServerZone(t.Context())
		_, rest, ok := strings.Cut(m.body, "\r\nWhen: ")
		line, _, _ := strings.Cut(rest, "\r\n")
		if at, err := time.ParseInLocation("2006-01-02 15:04 MST", line, zone); !ok || err != nil {
			t.Errorf("no time in %q: %v", m.body, err)
		} else {
			// the mail says whole minutes
			testkit.Between(t, "the step's time in the mail", at, n.began.Truncate(time.Minute), time.Now(), 0)
		}
		for _, s := range append([]string{"http", "#mail=", "Done by", "From the address"}, secrets...) {
			if strings.Contains(m.body, s) {
				t.Errorf("%q holds %q", m.body, s)
			}
		}
	}
	slices.Sort(have)
	slices.Sort(to)
	if !slices.Equal(have, to) {
		t.Errorf("notices to %v, want %v", have, to)
	}
}

// One notice goes to a verified address or to a live old one, none to an
// unverified one or a disabled user; a command's step is told once. The
// removal sets ann's new address back to be confirmed, and the older one
// before, which still lasts, keeps its place (D28-D, D30-A).
func TestMailInvalidatedRecipients(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	n.clock.Add(time.Since(n.clock.Now()))
	if _, err := n.st.SetEmail(t.Context(), n.ann.ID, "new@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, n.ann, "new@example.org")
	if _, err := n.st.SetEmail(t.Context(), n.olga.ID, "olga@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	dora, err := n.st.AddUser(t.Context(), store.User{Name: "dora", Role: store.RoleViewer}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, dora, "dora@example.org")
	if _, err := n.st.UpdateUser(t.Context(), "dora", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	var secrets []string
	got := n.told(t, func() {
		for _, o := range n.stepped(t, store.StepPasswords).Owners {
			secrets = append(secrets, o.Code)
		}
		n.s.tellInvalidated(t.Context())
	})
	n.invalidated(t, got, store.StepPasswords, secrets, "ann@example.org")
	if n.waiting(t) {
		t.Error("the step still waits")
	}
	if got := n.told(t, func() { n.s.tellInvalidated(t.Context()) }); len(got) != 0 {
		t.Errorf("told again: %v", got)
	}
}

// Steps that no notice went for between them are told as one, the largest.
func TestMailInvalidatedLargerStep(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		steps []string
		want  string
	}{
		"sessions alone":      {[]string{store.StepSessions}, store.StepSessions},
		"a larger one after":  {[]string{store.StepSessions, store.StepKeys}, store.StepKeys},
		"a smaller one after": {[]string{store.StepKeys, store.StepSessions}, store.StepKeys},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startUntold(t)
			got := n.told(t, func() {
				for _, step := range c.steps {
					n.stepped(t, step)
				}
				n.s.tellInvalidated(t.Context())
			})
			if len(got) != 1 {
				t.Errorf("%v", got)
			}
			n.invalidated(t, got, c.want, nil, "ann@example.org")
		})
	}
}

// The notice goes with the security notices off, waits while mail is off,
// and where mail is not set up none is queued and the step waits no more.
func TestMailInvalidatedSwitches(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	if _, _, err := n.st.SetMail(t.Context(), func(m *store.Mail) error { m.NoticesOff = true; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	n.s.mailChanged()
	got := n.told(t, func() {
		n.stepped(t, store.StepSessions)
		n.s.tellInvalidated(t.Context())
	})
	n.invalidated(t, got, store.StepSessions, nil, "ann@example.org")

	n.put(t, `{"on":false}`)
	sent := len(n.fake.Messages())
	n.stepped(t, store.StepSessions)
	n.s.tellInvalidated(t.Context())
	if n.waiting(t) || len(n.fake.Messages()) != sent {
		t.Fatalf("while off: waiting %v, %d mails", n.waiting(t), len(n.fake.Messages())-sent)
	}
	n.put(t, `{"on":true}`)
	testkit.Eventually(t, "the notice", func() bool { return len(n.fake.Messages()) == sent+1 })

	n.put(t, `{"on":false,"host":""}`)
	rows := len(n.rows(t))
	n.stepped(t, store.StepSessions)
	n.s.tellInvalidated(t.Context())
	if n.waiting(t) || len(n.rows(t)) != rows {
		t.Errorf("not set up: waiting %v, %d rows more", n.waiting(t), len(n.rows(t))-rows)
	}
}

// A step run while the server is down is told at its next start, and one run
// beside it on the tick.
func TestMailInvalidatedStartAndTick(t *testing.T) {
	t.Parallel()
	for name, every := range map[string]time.Duration{"at the start": time.Hour, "on the tick": quickMaintenance} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t, func(o *Options) { o.maintenanceEvery = every })
			sent := len(n.fake.Messages())
			if every == time.Hour {
				n.stop()
				n.stepped(t, store.StepPasswords)
				n.start(t)
			} else {
				n.stepped(t, store.StepPasswords)
			}
			testkit.Eventually(t, "the notice", func() bool { return len(n.fake.Messages()) > sent })
			if n.waiting(t) || len(n.fake.Messages()) != sent+1 {
				t.Errorf("waiting %v, %d mails", n.waiting(t), len(n.fake.Messages())-sent)
			}
		})
	}
}

// A button's step is told at once, to whoever pressed too.
func TestMailInvalidatedButton(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	n.confirmed(t, n.olga, "olga@example.org")
	got := n.told(t, func() {
		n.ok(t, 200, "POST", endSessionsPath, n.olgaSession, `{}`, n.olgaProof(t))
	})
	n.invalidated(t, got, store.StepSessions, nil, "ann@example.org", "olga@example.org")

	got = n.told(t, func() {
		n.ok(t, 200, "POST", removePasswordsPath, n.olgaSession, `{"password":"placeholder-pass-2"}`, n.olgaProof(t))
	})
	n.invalidated(t, got, store.StepPasswords, []string{"placeholder-pass-2"}, "ann@example.org", "olga@example.org")
	if n.waiting(t) {
		t.Error("the step still waits")
	}
}

// A queueing that fails keeps the step, is logged once and is not tried again
// within invalidatedRetry.
func TestMailInvalidatedRetry(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	db := n.db(t)
	if _, err := db.ExecContext(t.Context(), `CREATE TRIGGER no_mail BEFORE INSERT ON mail_outbox BEGIN SELECT RAISE(ABORT, 'no'); END`); err != nil {
		t.Fatal(err)
	}
	mark := n.log.Mark()
	n.stepped(t, store.StepSessions)
	n.s.tellInvalidated(t.Context())
	n.clock.Add(invalidatedRetry)
	n.s.tellInvalidated(t.Context())
	failed := n.log.Since(mark, func(r testkit.Record) bool { return strings.Contains(r.Line, "notices of an invalidation not queued") })
	if len(failed) != 1 || !n.waiting(t) {
		t.Fatalf("waiting %v, lines %v", n.waiting(t), failed)
	}
	if _, err := db.ExecContext(t.Context(), `DROP TRIGGER no_mail`); err != nil {
		t.Fatal(err)
	}
	// the attempt just failed: the next waits
	n.clock.Add(invalidatedRetry - time.Second)
	n.s.tellInvalidated(t.Context())
	if !n.waiting(t) {
		t.Fatal("tried again before its time")
	}
	got := n.told(t, func() {
		n.clock.Add(time.Second)
		n.s.tellInvalidated(t.Context())
	})
	n.invalidated(t, got, store.StepSessions, nil, "ann@example.org")
}

// A record that does not read is cleared and warned of once, without its
// value, and nothing is sent.
func TestMailInvalidatedUnreadable(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	if err := n.st.SetSetting(t.Context(), store.InvalidationUntoldKey, "no-such-record"); err != nil {
		t.Fatal(err)
	}
	mark := n.log.Mark()
	got := n.told(t, func() {
		n.s.tellInvalidated(t.Context())
		n.s.tellInvalidated(t.Context())
	})
	if len(got) != 0 || n.waiting(t) {
		t.Errorf("sent %v, waiting %v", got, n.waiting(t))
	}
	warned := n.log.Since(mark, func(r testkit.Record) bool { return strings.Contains(r.Line, "invalidation to tell did not read") })
	if len(warned) != 1 || !strings.Contains(warned[0].Line, "level=WARN") || strings.Contains(warned[0].Line, "no-such-record") {
		t.Errorf("warnings: %v", warned)
	}
}
