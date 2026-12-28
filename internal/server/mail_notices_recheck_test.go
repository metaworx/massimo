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
	if _, err := n.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, OwnBackup: true}); err != nil {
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

// changedNotices counts the notices of a change of the mail settings that
// fake has for address.
func changedNotices(t *testing.T, fake *smtpfake.Server, address string) int {
	t.Helper()
	subject := subjectOf(t, noticeMailChanged)
	return len(slices.DeleteFunc(subjectsSentTo(t, fake, address), func(s string) bool { return s != subject }))
}

// Every change of how mail goes or whom it names, and switching it off, is
// told the owners by the settings of before; nothing else is.
func TestMailSilencedIsToldByTheSettingsOfBefore(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	other := smtpfake.Start(t, smtpfake.Options{User: "massimo", Password: mailPass})
	ca, err := json.Marshal(other.CA())
	if err != nil {
		t.Fatal(err)
	}
	put := func(body string) {
		t.Helper()
		cardOf(t, n, "PUT", "/api/v1/mail", body, n.olgaProof(t))
		n.s.notices.Wait()
	}
	told := func() (int, int) {
		return changedNotices(t, n.fake, "olga@example.org"), changedNotices(t, other, "olga@example.org")
	}
	put(`{"on":true,"password":"` + mailPass + `"}`)
	if before, after := told(); before+after != 0 {
		t.Fatal("a change of nothing told")
	}
	for i, body := range []string{
		`{"per_hour":100}`,
		`{"reply_to":"reply@example.org"}`,
		`{"port":` + strconv.Itoa(other.Port()) + `,"ca":` + string(ca) + `,"password":"` + mailPass + `"}`,
	} {
		put(body)
		if before, after := told(); before != i+1 || after != 0 {
			t.Fatalf("after %s: %d by the smarthost of before, %d by the new", body, before, after)
		}
	}
	// off: by the smarthost that was on
	put(`{"on":false}`)
	if before, after := told(); before != 3 || after != 1 {
		t.Fatalf("switched off: %d and %d", before, after)
	}
	off := mailTables(t)["en"]["mail."+noticeMailChanged+"_off.intro"]
	if body := mailBodyText(t, other.Messages()[0]); !strings.Contains(body, off) {
		t.Errorf("body %q", body)
	}
	// off already: nothing is sent, the notice waits
	rows := len(n.rows(t))
	put(`{"from":"other@example.org"}`)
	if k, sent := len(n.rows(t)), len(other.Messages()); k != rows+1 || sent != 1 {
		t.Errorf("a change with mail off: %d rows more, %d sent", k-rows, sent)
	}
}

// A new password alone is told, by the password of before.
func TestMailPasswordChangeIsTold(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	cardOf(t, n, "PUT", "/api/v1/mail", `{"password":"placeholder-other"}`, n.olgaProof(t))
	n.s.notices.Wait()
	if k := changedNotices(t, n.fake, "olga@example.org"); k != 1 {
		t.Errorf("%d notices", k)
	}
}

// An address takes six notices of changes of the settings a day; over it the
// log warns, and nothing is sent or queued.
func TestMailChangeNoticesAreCapped(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	change := func(i int) {
		t.Helper()
		cardOf(t, n, "PUT", "/api/v1/mail", `{"per_hour":`+strconv.Itoa(100+i)+`}`, n.olgaProof(t))
		n.s.notices.Wait()
	}
	for i := range ownerNoticesPerDay {
		change(i)
	}
	wantAlerts(t, n)
	rows := len(n.rows(t))
	change(ownerNoticesPerDay)
	if k := changedNotices(t, n.fake, "olga@example.org"); k != ownerNoticesPerDay || len(n.rows(t)) != rows {
		t.Errorf("%d sent, %d rows more", k, len(n.rows(t))-rows)
	}
	wantAlerts(t, n, "untold true")
}

// A last notice that does not go by the settings of before is queued and
// warned of; while notices wait with mail off the log says so, until mail is
// on again. The first warning is the owner's to settle.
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
	wantAlerts(t, n, "notices_waiting false", "untold true")
	n.fake.SetReply(smtpfake.MAIL, "")
	cardOf(t, n, "PUT", "/api/v1/mail", `{"on":true}`, n.olgaProof(t))
	wantAlerts(t, n, "untold true")
	_, ids := mailAlerts(t, n)
	n.ok(t, 200, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(ids[0], 10)+"/settle", n.olgaSession, "", "")
	wantAlerts(t, n)
}

// The line massimo mail off writes is a warning that the owner alone settles.
func TestMailOffOnTheBoxIsAnAlert(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	if err := n.st.InsertEvent(t.Context(), MailUntoldEvent()); err != nil {
		t.Fatal(err)
	}
	wantAlerts(t, n, "untold true")
	viewer, ok, err := n.st.Role(t.Context(), store.RoleViewer)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, err := n.st.AddRole(t.Context(), store.Role{Key: "nomail", Capabilities: append(slices.Clone(viewer.Capabilities), "audit")}, 0); err != nil {
		t.Fatal(err)
	}
	keyWithPassword(t, n.st, "nomail", "nomail", "placeholder-pass-1")
	_, ids := mailAlerts(t, n)
	got := n.call(t, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(ids[0], 10)+"/settle", signedIn(t, n.st, "nomail"), "", "")
	if got.status != 403 {
		t.Errorf("settled by another: %d %s", got.status, got.text)
	}
}

// The address before stays through every change: V, A, V again and then B.
// Each change is told to whoever loses or keeps the account's notices, the
// one dropped at once among them.
func TestMailNoticeAddressBackAndOn(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.clock.Add(time.Since(n.clock.Now()))
	const v, a, b = "ann@example.org", "a@example.org", "b@example.org"
	change := func(to string) []string {
		t.Helper()
		token := n.mailed(t, to, func() { n.own(t, to) })
		got := n.told(t, func() {
			if code, why := n.redeem(t, n.annSession, token); code != 204 {
				t.Fatalf("redeem: %d %s", code, why)
			}
		})
		got, _ = releasesApart(t, got)
		var who []string
		for _, m := range got {
			if m.subject == subjectOf(t, noticeAddressChanged) {
				who = append(who, m.to)
			}
		}
		slices.Sort(who)
		return who
	}
	for _, c := range []struct {
		to   string
		told []string
	}{
		{a, []string{a, v}},
		{v, []string{a, v}},
		{b, []string{a, b, v}},
	} {
		n.clock.Add(time.Hour)
		slices.Sort(c.told)
		if got := change(c.to); !slices.Equal(got, c.told) {
			t.Errorf("to %s: told %v, want %v", c.to, got, c.told)
		}
	}
	if e := n.stored(t, n.ann); e.Email != b || e.Old != a {
		t.Errorf("stored %+v", e)
	}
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
	n.refused(t)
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
