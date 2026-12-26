// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

// A session with a fresh mark of the password changes the limits, and nothing
// of where mail goes, in whose name, or whether it goes and is told: that asks
// the password itself.
func TestMailRedirectAndSilenceAskThePasswordItself(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	other := smtpfake.Start(t, smtpfake.Options{User: "massimo", Password: mailPass})
	ca, err := json.Marshal(other.CA())
	if err != nil {
		t.Fatal(err)
	}
	stored := func() store.Mail {
		t.Helper()
		m, _, err := n.st.Mail(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	// the proof marks the session
	cardOf(t, n, "PUT", mailRoute, `{"per_hour":50}`, n.olgaProof(t))
	before := stored()
	for _, body := range []string{
		`{"host":"mail.example.org"}`, `{"port":2525}`, `{"mode":"tls"}`, `{"user":"other"}`, `{"ca":` + string(ca) + `}`,
		`{"password":"placeholder-other"}`, `{"password":""}`, `{"from":"other@example.org"}`, `{"from_name":"Other"}`,
		`{"reply_to":"other@example.org"}`, `{"on":false}`, `{"security_notices":false}`,
	} {
		got := n.call(t, "PUT", mailRoute, n.olgaSession, body, "")
		if got.status != 403 || got.code != "password_needed" {
			t.Errorf("%s: %d %s", body, got.status, got.text)
		}
	}
	if now := stored(); !reflect.DeepEqual(now, before) {
		t.Errorf("written unasked: %+v", now)
	}
	// the mark is enough for the rest, and for a field sent as it is
	for _, body := range []string{`{"per_hour":60}`, `{"per_day":90,"on":true}`, `{"security_notices":true,"host":"localhost"}`} {
		if got := n.call(t, "PUT", mailRoute, n.olgaSession, body, ""); got.status != 200 {
			t.Errorf("%s: %d %s", body, got.status, got.text)
		}
	}
	// and with the password each of them goes
	cardOf(t, n, "PUT", mailRoute, `{"reply_to":"other@example.org"}`, n.olgaProof(t))
}

// A change that cost the password is told however many notices of changes the
// address has had, and whatever the notices' switch says, sent or queued.
func TestMailRedirectIsToldOverEveryBound(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	put := func(body string) {
		t.Helper()
		cardOf(t, n, "PUT", mailRoute, body, n.olgaProof(t))
		n.s.notices.Wait()
	}
	for i := range ownerNoticesPerDay + 1 {
		put(`{"per_hour":` + strconv.Itoa(100+i) + `}`)
	}
	if k := changedNotices(t, n.fake, "olga@example.org"); k != ownerNoticesPerDay {
		t.Fatalf("%d notices of the limits", k)
	}
	put(`{"reply_to":"a@example.org"}`)
	if k := changedNotices(t, n.fake, "olga@example.org"); k != ownerNoticesPerDay+1 {
		t.Fatalf("after the cap: %d notices", k)
	}
	// with the notices off, by the smarthost of before
	put(`{"security_notices":false}`)
	sent := changedNotices(t, n.fake, "olga@example.org")
	put(`{"reply_to":"b@example.org"}`)
	put(`{"reset":true}`)
	if k := changedNotices(t, n.fake, "olga@example.org"); k != sent+2 {
		t.Fatalf("notices off: %d notices, want %d", k, sent+2)
	}
	// queued where the smarthost of before does not take them: the outbox's
	// bounds do not drop one
	n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	queued := func() (k int) {
		for _, m := range n.rows(t) {
			if m.Kind == noticeMailChanged && m.State == store.MailQueued {
				k++
			}
		}
		return k
	}
	for i := range store.MailNoticesPerKind + 1 {
		put(`{"reply_to":"c` + strconv.Itoa(i) + `@example.org"}`)
		testkit.Eventually(t, "the notice queued", func() bool { return queued() == i+1 })
	}
}

// Switching mail on lifts a restore's hold, which asks the password itself,
// and tells the owners, whatever else the request changes.
func TestMailLiftOfARestoresHold(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{"alone": `{"on":true}`, "with another reply address": `{"on":true,"reply_to":"new@example.org"}`} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := heldByRestore(t)
			before := changedNotices(t, n.fake, "olga@example.org")
			cardOf(t, n, "PUT", mailRoute, `{"per_hour":100}`, n.olgaProof(t))
			n.s.notices.Wait()
			got := n.call(t, "PUT", mailRoute, n.olgaSession, body, "")
			if got.status != 403 || got.code != "password_needed" {
				t.Fatalf("unasked: %d %s", got.status, got.text)
			}
			if v := cardOf(t, n, "PUT", mailRoute, body, n.olgaProof(t)); v.OffByRestore || !v.On {
				t.Fatalf("switched on: %+v", v)
			}
			// the change of the limits above and the lift
			testkit.Eventually(t, "the owners told", func() bool {
				return changedNotices(t, n.fake, "olga@example.org") == before+2
			})
		})
	}
}

// A restore of the settings alone that brings another mail server, or another
// switch of the notices, holds mail as a restore of the users does, and the
// owners are told at the lift.
func TestMailOffByARestoreOfTheSettings(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(*store.Mail)
		held   bool
	}{
		"another smarthost":    {func(m *store.Mail) { m.Host = "mail.example.org" }, true},
		"the notices switched": {func(m *store.Mail) { m.NoticesOff = true }, true},
		"another limit":        {func(m *store.Mail) { m.PerHour = 5 }, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			n.confirmed(t, n.olga, "olga@example.org")
			m, _, err := n.st.Mail(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			set := func(change func(*store.Mail)) {
				t.Helper()
				if _, _, err := n.st.SetMail(t.Context(), func(x *store.Mail) error { *x = m; change(x); return nil }, nil, 0); err != nil {
					t.Fatal(err)
				}
			}
			set(c.change)
			dir := backupDir(t, n.addressRig)
			set(func(*store.Mail) {})
			rep, err := n.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeSettings}, Source: dir})
			if err != nil {
				t.Fatal(err)
			}
			got, err := n.st.MailRestore(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			now, _, err := n.st.Mail(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if got.Off != c.held || now.On == c.held || (rep.MailOff != nil) != c.held {
				t.Errorf("held %v, on %v, reported %+v", got.Off, now.On, rep.MailOff)
			}
		})
	}
}
