// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The hold of mail after a restore, what switching or diverting mail tells,
// and the notices around a user's removal (AP Mail v1.0, Block 7).

import (
	"context"
	"encoding/json"
	"mime"
	netmail "net/mail"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// subjectsSentTo are the subjects the smarthost has for address.
func subjectsSentTo(t *testing.T, fake *smtpfake.Server, address string) (out []string) {
	t.Helper()
	for _, m := range fake.Messages() {
		if m.To[0] != address {
			continue
		}
		msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
		if err != nil {
			t.Fatal(err)
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, subject)
	}
	return out
}

func subjectOf(t *testing.T, kind string) string {
	t.Helper()
	return mailTables(t)["en"]["mail."+kind+".subject"]
}

// During a hold no mail is queued, although a restore of the settings has
// brought mail on, and no change of the settings but switching mail on ends
// it: no other field, and not switching it off.
func TestMailHeldWhateverTheSettingsSay(t *testing.T) {
	t.Parallel()
	n := heldByRestore(t)
	if _, _, err := n.st.SetMail(t.Context(), func(m *store.Mail) error { m.On = true; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	res, err := n.s.queueMail(t.Context(), outgoingMail{Kind: kindTestMail, To: "new@example.org", UserID: n.ann.ID, Subject: "s", Body: "b\n"})
	if err != nil || res != mailOff {
		t.Errorf("a mail during the hold: %d %v", res, err)
	}
	for _, body := range []string{`{"per_hour":100}`, `{"on":false}`, `{"from_name":"Massimo"}`} {
		if v := cardOf(t, n, "PUT", "/api/v1/mail", body, n.olgaProof(t)); !v.OffByRestore || v.On {
			t.Errorf("after %s: %+v", body, v)
		}
	}
}

// A restore of the users marks the hold with mail not set up, shows nothing
// then, and the mail set up later meets it.
func TestMailSetUpAfterARestoreIsHeld(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	m, _, err := n.st.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	host := m.Host
	if _, _, err := n.st.SetMail(t.Context(), func(m *store.Mail) error { m.Host = ""; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, n.addressRig)
	if _, err := n.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	n.s.wakeMail()
	olga := signedIn(t, n.st, "olga")
	n.olgaSession = olga
	if v := cardOf(t, n, "GET", "/api/v1/mail", "", ""); v.OffByRestore {
		t.Errorf("a warning with mail not set up: %+v", v)
	}
	v := cardOf(t, n, "PUT", "/api/v1/mail", `{"host":"`+host+`"}`, n.olgaProof(t))
	if !v.OffByRestore || v.On {
		t.Errorf("set up: %+v", v)
	}
	wantAlerts(t, n, "restored true")
}

// Switching mail off, or giving it another smarthost or sender, tells the
// owners by the settings of before; nothing else does.
func TestMailSilencedIsToldByTheSettingsOfBefore(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	other := smtpfake.Start(t, smtpfake.Options{User: "massimo", Password: mailPass})
	put := func(body string) {
		t.Helper()
		cardOf(t, n, "PUT", "/api/v1/mail", body, n.olgaProof(t))
		n.s.notices.Wait()
	}
	subject := subjectOf(t, noticeMailChanged)
	told := func() int {
		return len(slices.DeleteFunc(subjectsSentTo(t, n.fake, "olga@example.org"), func(s string) bool { return s != subject }))
	}
	put(`{"per_hour":100}`)
	if told() != 0 {
		t.Fatal("a change that silences nothing told")
	}
	port := strconv.Itoa(other.Port())
	ca, err := json.Marshal(other.CA())
	if err != nil {
		t.Fatal(err)
	}
	put(`{"port":` + port + `,"ca":` + string(ca) + `,"password":"` + mailPass + `"}`)
	if told() != 1 || len(other.Messages()) != 0 {
		t.Fatalf("another smarthost: %d by the one before, %d by the new", told(), len(other.Messages()))
	}
	// off: by the smarthost that was on
	put(`{"on":false}`)
	got := subjectsSentTo(t, other, "olga@example.org")
	if !slices.Equal(got, []string{subject}) {
		t.Fatalf("switched off: %v", got)
	}
	off := mailTables(t)["en"]["mail."+noticeMailChanged+"_off.intro"]
	if body := mailBodyText(t, other.Messages()[0]); !strings.Contains(body, off) {
		t.Errorf("body %q", body)
	}
	// off already: nothing more
	put(`{"from":"other@example.org"}`)
	if k := len(other.Messages()); k != 1 {
		t.Errorf("%d mails of a change with mail off", k)
	}
}

// A last notice that does not go is queued; while notices wait with mail off
// the log says so, until mail is on again.
func TestMailNoticesWaitingWithMailOffAreAnAlert(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	cardOf(t, n, "PUT", "/api/v1/mail", `{"on":false}`, n.olgaProof(t))
	n.s.notices.Wait()
	testkit.Eventually(t, "the notice queued", func() bool {
		return slices.ContainsFunc(n.rows(t), func(m store.OutboxMail) bool { return m.Kind == noticeMailChanged && m.State == store.MailQueued })
	})
	n.s.wakeMail()
	wantAlerts(t, n, "notices_waiting false")
	n.fake.SetReply(smtpfake.MAIL, "")
	cardOf(t, n, "PUT", "/api/v1/mail", `{"on":true}`, n.olgaProof(t))
	wantAlerts(t, n)
}

// Dismiss takes the capability mail, and the restore warning is the owner's
// alone to settle.
func TestMailRestoreWarningIsTheOwnersToSettle(t *testing.T) {
	t.Parallel()
	n := heldByRestore(t)
	viewer, ok, err := n.st.Role(t.Context(), store.RoleViewer)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	// every capability that goes with a role, but mail, which is the owner's
	if _, err := n.st.AddRole(t.Context(), store.Role{Key: "nomail", Capabilities: append(slices.Clone(viewer.Capabilities), "users", "audit")}, 0); err != nil {
		t.Fatal(err)
	}
	keyWithPassword(t, n.st, "nomail", "nomail", "placeholder-pass-1")
	nomail := signedIn(t, n.st, "nomail")
	_, ids := mailAlerts(t, n)
	got := n.call(t, "POST", "/api/v1/mail/dismiss", nomail, "", "")
	if got.status != 403 || strings.Contains(got.text, "password_needed") {
		t.Errorf("dismissed without the capability mail: %d %s", got.status, got.text)
	}
	var raw struct {
		Alerts []struct {
			ID     int64 `json:"id"`
			Settle bool  `json:"settle"`
		} `json:"alerts"`
	}
	text := n.ok(t, 200, "GET", "/api/v1/log/alerts?lines=true", nomail, "", "")
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		t.Fatal(err)
	}
	for _, a := range raw.Alerts {
		if a.ID == ids[0] && a.Settle {
			t.Error("another's to settle")
		}
	}
	got = n.call(t, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(ids[0], 10)+"/settle", nomail, "", "")
	if got.status != 403 || strings.Contains(got.text, "password_needed") {
		t.Errorf("settled by another: %d %s", got.status, got.text)
	}
}

// The audit says whether the security notices are on.
func TestMailAuditSaysTheNoticesSwitch(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	cardOf(t, n, "PUT", "/api/v1/mail", `{"security_notices":false}`, n.olgaProof(t))
	// the row of a later change, whose request names no switch
	cardOf(t, n, "PUT", "/api/v1/mail", `{"per_hour":100}`, n.olgaProof(t))
	rows := auditRows(t, n.ts, n.olgaSession, "?limit=1")
	if len(rows) != 1 || rows[0].Action != "mail.update" {
		t.Fatalf("audit: %+v", rows)
	}
	if m, ok := detailOf(t, rows[0])["mail"].(map[string]any); !ok || m["security_notices"] != false {
		t.Errorf("no switch in the stored settings: %s", rows[0].Detail)
	}
}

// What the server unties at its start is told by the outbox's own loop.
func TestMailNoticeAddressUntiedAtTheStart(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.clock.Add(time.Since(n.clock.Now()))
	identity := mailIdentityOf(t, n.st, n.ann.ID)
	n.stop()
	// as an older binary unlinks: the row alone
	if _, err := storekit.Raw(t, n.st).Exec(`UPDATE user_identities SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, identity); err != nil {
		t.Fatal(err)
	}
	n.start(t)
	subject := subjectOf(t, noticeAddressUnvouched)
	testkit.Eventually(t, "the notice", func() bool {
		return slices.Contains(subjectsSentTo(t, n.fake, "ann@example.org"), subject)
	})
}

// A change of accounts that unties the addresses of many users tells them in
// one job.
func TestMailNoticeManyUntiedInOneJob(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	jobs := map[string]int{}
	a := startAddress(t, func(o *Options) {
		o.noticeQueuing = func(_ context.Context, kind string) {
			if kind != noticeAddressUnvouched {
				return
			}
			id := strings.Fields(string(debug.Stack()))[1] // "goroutine <n> [running]:"
			mu.Lock()
			defer mu.Unlock()
			jobs[id]++
		}
	})
	n := &noticeRig{addressRig: a}
	n.clock.Add(time.Since(n.clock.Now()))
	n.confirmed(t, n.ann, "ann@example.org")
	n.confirmed(t, n.olga, "olga@example.org")
	n.ok(t, 200, "DELETE", "/api/v1/providers/idp?remove_addresses=true", n.olgaSession, "", n.olgaProof(t))
	n.s.notices.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 1 {
		t.Errorf("jobs %v", jobs)
	}
	for _, told := range jobs {
		if told != 2 {
			t.Errorf("told %d", told)
		}
	}
}

// A removed user is told that it was, and a notice that waited for it goes
// all the same.
func TestMailNoticeUserDeleted(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"b"}`, n.olgaProof(t))
	n.s.notices.Wait()
	n.ok(t, 200, "DELETE", "/api/v1/users/ann", n.olgaSession, "", n.olgaProof(t))
	n.s.notices.Wait()
	n.fake.SetReply(smtpfake.MAIL, "")
	n.clock.Add(time.Hour)
	n.s.wakeMail()
	want := []string{subjectOf(t, noticeKeyMade), subjectOf(t, noticeUserDeleted)}
	slices.Sort(want)
	testkit.Eventually(t, "both notices", func() bool {
		got := subjectsSentTo(t, n.fake, "ann@example.org")
		slices.Sort(got)
		return slices.Equal(got, want)
	})
}
