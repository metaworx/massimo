// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The user disabled and enabled again is told, and so is its role changed,
// as raised or as lowered.
func TestMailNoticeUserDisabledAndRole(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.roles(t)
	put := func(body string) []noticed {
		t.Helper()
		return n.told(t, func() { n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, body, n.olgaProof(t)) })
	}
	want := func(got []noticed, kind string) {
		t.Helper()
		n.want(t, got, "ann@example.org", "olga", nil, kind)
	}
	want(put(`{"disabled":true}`), noticeUserDisabled)
	if got := put(`{"disabled":true}`); len(got) != 0 {
		t.Errorf("disabled already: %v", got)
	}
	want(put(`{"disabled":false}`), noticeUserEnabled)
	got := put(`{"role":"clerk"}`)
	want(got, noticeRoleRaised)
	if len(got) == 1 && !strings.Contains(got[0].body, "Role: “clerk”\r\n") {
		t.Errorf("no role: %q", got[0].body)
	}
	want(put(`{"role":"viewer"}`), noticeRoleLowered)
}

// endsAhead gives the body that sets an end a year and months months from
// now, by the wall clock, which the store judges an end by.
func endsAhead() func(months int) string {
	now := time.Now().UTC().Truncate(time.Second)
	return func(months int) string {
		return `{"expires_at":"` + now.AddDate(1, months, 0).Format(time.RFC3339) + `"}`
	}
}

// The user's end moved later or removed is told, an earlier one is not; so
// are a limit to the rooms given to it, and one of its maker's, lifted.
func TestMailNoticeUserWidened(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	put := func(body string) []noticed {
		t.Helper()
		return n.told(t, func() { n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, body, n.olgaProof(t)) })
	}
	want := func(got []noticed, kind string) {
		t.Helper()
		n.want(t, got, "ann@example.org", "olga", nil, kind)
	}
	end := endsAhead()
	for _, body := range []string{end(1), end(0)} {
		if got := put(body); len(got) != 0 {
			t.Errorf("%s: %v", body, got)
		}
	}
	want(put(end(2)), noticeUserEndLater)
	want(put(`{"expires_at":null}`), noticeUserEndLater)
	if _, err := storekit.Raw(t, n.st).Exec(`UPDATE users SET scoped = 1, bound_by_maker = 1 WHERE id = ?`, n.ann.ID); err != nil {
		t.Fatal(err)
	}
	want(put(`{"scoped":false}`), noticeScopeCleared)
	want(put(`{"bound_by_maker":false}`), noticeBoundCleared)
	if got := put(`{"scoped":false,"bound_by_maker":false}`); len(got) != 0 {
		t.Errorf("lifted already: %v", got)
	}
}

// A role's rights changed, or the role switched off or on, is told to every
// user of it, and to no other.
func TestMailNoticeRoleChanged(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.roles(t)
	n.confirmed(t, n.olga, "olga@example.org")
	n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"role":"clerk"}`, n.olgaProof(t))
	n.s.notices.Wait()
	n.written(t)
	viewer, _, err := n.st.Role(t.Context(), store.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	less, _ := json.Marshal(map[string]any{"capabilities": viewer.Capabilities})
	more, _ := json.Marshal(map[string]any{"capabilities": append(slices.Clone(viewer.Capabilities), "users")})
	change := func(path, body, kind string) {
		t.Helper()
		got := n.told(t, func() { n.ok(t, 200, "PUT", path, n.olgaSession, body, n.olgaProof(t)) })
		if kind == "" {
			if len(got) != 0 {
				t.Errorf("%s %s: %v", path, body, got)
			}
			return
		}
		n.want(t, got, "ann@example.org", "olga", nil, kind)
	}
	change("/api/v1/roles/clerk", `{"name":"Clerks"}`, "")
	change("/api/v1/roles/clerk", string(less), noticeRoleLowered)
	change("/api/v1/roles/clerk", string(more), noticeRoleRaised)
	change("/api/v1/roles/clerk/disabled", `{"disabled":true}`, noticeRoleLowered)
	change("/api/v1/roles/clerk/disabled", `{"disabled":false}`, noticeRoleRaised)
}

// The second factor after a provider sign-in switched on and off is told,
// switched to what it was is not.
func TestMailNoticeProviderFactor(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.factor(t)
	set := func(on bool) []noticed {
		t.Helper()
		n.askAt = n.askAt.Add(time.Minute)
		return n.told(t, func() {
			n.ok(t, 200, "PUT", "/api/v1/me/profile/second-factor/provider", n.annSession,
				`{"required":`+strconv.FormatBool(on)+`,"code":"`+n.code()+`"}`, n.annProof(t))
		})
	}
	n.want(t, set(true), "ann@example.org", "ann", nil, noticeProviderFactorOn)
	if got := set(true); len(got) != 0 {
		t.Errorf("as it was: %v", got)
	}
	n.want(t, set(false), "ann@example.org", "ann", nil, noticeProviderFactorOff)
}

// A key edited so that it can do more is told; narrowed it is not.
func TestMailNoticeKeyWidened(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	var made struct {
		ID int64 `json:"id"`
	}
	n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"b"}`, n.olgaProof(t))), &made)
	})
	path := "/api/v1/users/ann/tokens/" + strconv.FormatInt(made.ID, 10)
	end := endsAhead()
	for _, c := range []struct {
		body  string
		wider bool
	}{
		{`{"allowed_from":["192.0.2.0/24","127.0.0.0/8"]}`, false},
		{`{"allowed_from":["192.0.2.0/25","127.0.0.0/8"]}`, false},
		{`{"allowed_from":["192.0.0.0/16","127.0.0.0/8"]}`, true},
		{`{"manages_users":true}`, true},
		{`{"manages_users":false}`, false},
		{`{"allowed_from":[]}`, true},
		{end(0), false},
		{end(1), true},
		{`{"expires_at":null}`, true},
		{`{"idle_exempt":true}`, true},
		{`{"idle_exempt":false}`, false},
	} {
		// a kind has five a day: each step starts with none
		if _, err := storekit.Raw(t, n.st).Exec(`DELETE FROM mail_outbox`); err != nil {
			t.Fatal(err)
		}
		got := n.told(t, func() { n.ok(t, 200, "PUT", path, n.olgaSession, c.body, n.olgaProof(t)) })
		if !c.wider {
			if len(got) != 0 {
				t.Errorf("%s: %v", c.body, got)
			}
			continue
		}
		if len(got) == 0 {
			t.Errorf("%s: not told", c.body)
			continue
		}
		n.want(t, got, "ann@example.org", "olga", nil, noticeKeyWidened)
		if !strings.Contains(got[0].body, "Key: ID "+strconv.FormatInt(made.ID, 10)+", created ") {
			t.Errorf("no key: %q", got[0].body)
		}
	}
}

func TestWiderKey(t *testing.T) {
	t.Parallel()
	list := func(s ...string) (out []netip.Prefix) {
		for _, p := range s {
			out = append(out, netip.MustParsePrefix(p))
		}
		return out
	}
	held := store.Token{AllowedFrom: list("192.0.2.0/24")}
	if widerKey(store.Token{}, held) || widerKey(held, held) {
		t.Error("narrowed or the same")
	}
	if !widerKey(held, store.Token{AllowedFrom: list("192.0.2.0/24", "198.51.100.1/32")}) || !widerKey(held, store.Token{}) {
		t.Error("an address more")
	}
	if !widerKey(held, store.Token{AllowedFrom: held.AllowedFrom, IdleExempt: true}) {
		t.Error("kept from the idle limit")
	}
}

// Another issuer or client of a provider is told to every user with an
// account at it, a new name is not.
func TestMailNoticeProviderChanged(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	f := newFakeIdP(t)
	if _, err := n.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true, EmailNotCounted: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := n.st.AddSubjectIdentity(t.Context(), n.ann.ID, "cloud", "sub-ann", 0); err != nil {
		t.Fatal(err)
	}
	put := func(body string) []noticed {
		t.Helper()
		return n.told(t, func() { n.ok(t, 200, "PUT", "/api/v1/providers/cloud", n.olgaSession, body, n.olgaProof(t)) })
	}
	if got := put(`{"name":"Another"}`); len(got) != 0 {
		t.Errorf("a name: %v", got)
	}
	got := put(`{"client_id":"another-client"}`)
	n.want(t, got, "ann@example.org", "olga", []string{"another-client"}, noticeProviderChanged)
	if len(got) == 1 && !strings.Contains(got[0].body, "Provider: “cloud”\r\n") {
		t.Errorf("no provider: %q", got[0].body)
	}
}

// Sessions ended by another, or all by the user, are told once; a sign-out
// and the end of one of one's own are not.
func TestMailNoticeSessionsEnded(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	session := func() (string, string) {
		t.Helper()
		secret := signedIn(t, n.st, "ann")
		tokens, err := n.st.Tokens(t.Context(), n.ann.ID)
		if err != nil {
			t.Fatal(err)
		}
		var id int64
		for _, tok := range tokens {
			if tok.Kind == store.TokenSession && tok.DeletedAt.IsZero() {
				id = max(id, tok.ID)
			}
		}
		return secret, strconv.FormatInt(id, 10)
	}
	out, _ := session()
	if got := n.told(t, func() { n.ok(t, 200, "POST", "/api/v1/logout", out, "", "") }); len(got) != 0 {
		t.Errorf("a sign-out: %v", got)
	}
	_, id := session()
	if got := n.told(t, func() { n.ok(t, 200, "DELETE", "/api/v1/me/profile/tokens/"+id, n.annSession, "", "") }); len(got) != 0 {
		t.Errorf("one's own: %v", got)
	}
	_, id = session()
	got := n.told(t, func() { n.ok(t, 200, "DELETE", "/api/v1/users/ann/tokens/"+id, n.olgaSession, "", "") })
	n.want(t, got, "ann@example.org", "olga", nil, noticeSessionsEnded)
	session()
	got = n.told(t, func() {
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.annSession, `{"password":"new-placeholder-1","end_others":true}`, n.annProof(t))
	})
	n.want(t, got, "ann@example.org", "ann", []string{"new-placeholder-1"}, noticePasswordChanged, noticeSessionsEnded)
}

// A restore of the users tells each user it brought, at its address, the
// backup's time.
func TestMailNoticeRestored(t *testing.T) {
	t.Parallel()
	a := startAddress(t, func(o *Options) {
		o.serverBackupZone = time.UTC
		o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	})
	a.clock.Add(time.Since(a.clock.Now()) + time.Minute)
	n := &noticeRig{addressRig: a}
	n.confirmed(t, a.ann, "ann@example.org")
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line,
		Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(n.ok(t, 201, "POST", "/api/v1/server-backups", a.olgaSession, "", n.olgaProof(t))), &made)
	body, err := json.Marshal(map[string]any{"key_file": string(k.File(time.Now())), "scopes": []string{"users"}})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/server-backups/" + made.Backup.UUID + "/restore"
	if got := n.told(t, func() { n.ok(t, 200, "POST", path+"/plan", a.olgaSession, string(body), n.olgaProof(t)) }); len(got) != 0 {
		t.Errorf("a plan: %v", got)
	}
	got := n.told(t, func() {
		n.ok(t, 200, "POST", path, a.olgaSession, string(body), n.olgaProof(t))
		a.s.notices.Wait()
		switchMailOn(t, a)
	})
	n.want(t, got, "ann@example.org", "olga", []string{made.Backup.UUID}, noticeRestored)
	if len(got) == 1 && !strings.Contains(got[0].body, "Backup of: ") {
		t.Errorf("no time: %q", got[0].body)
	}

	// none for a restricted backup, or without the users
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	users, err := serverbackup.ParseScopes([]string{"users"})
	if err != nil {
		t.Fatal(err)
	}
	for name, res := range map[string]serverbackup.Restored{
		"restricted":    {Selection: users, Committed: true, Restricted: true},
		"without users": {Committed: true},
		"not committed": {Selection: users},
	} {
		if got := n.told(t, func() { a.s.tellRestored(req, res) }); len(got) != 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A change that touches many tells at most its bound of those with an
// address.
func TestMailNoticeManyAtOnce(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	ids := []int64{n.olga.ID, n.ann.ID}
	for _, name := range []string{"ben", "cleo"} {
		u := n.user(t, name)
		ids = append(ids, u.ID)
	}
	by := toldBy{cause: causeSession, from: "127.0.0.1", actor: "olga"}
	got := n.told(t, func() { n.s.tellUsers(ids, noticeProviderChanged, by, map[string]string{"provider": "cloud"}, 2) })
	var to []string
	for _, m := range got {
		to = append(to, m.to)
	}
	if !slices.Equal(to, []string{"ann@example.org", "ben@example.org"}) {
		t.Errorf("told %v", to)
	}
}

// The further events tell nothing where the user has no verified address.
func TestMailNoticeFurtherNeedsAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	n := &noticeRig{addressRig: a}
	n.roles(t)
	got := n.told(t, func() {
		for _, body := range []string{`{"disabled":true}`, `{"disabled":false}`, `{"role":"clerk"}`} {
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, body, n.olgaProof(t))
		}
		n.s.tellUsers([]int64{n.ann.ID}, noticeRestored, toldBy{}, map[string]string{"backup": "2026-12-01T10:00:00Z"}, 0)
	})
	if len(got) != 0 {
		t.Errorf("%v", got)
	}
}

// A restore's notice told after it took another key is sealed for the next
// start.
func TestMailNoticeRestoredUnderAnotherKey(t *testing.T) {
	t.Parallel()
	a, b := startAddress(t), startAddress(t)
	for _, box := range []*addressRig{a, b} {
		box.clock.Add(time.Since(box.clock.Now()))
	}
	(&noticeRig{addressRig: b}).confirmed(t, b.ann, "ann@example.org")
	if _, err := storekit.Raw(t, b.st).Exec(`DELETE FROM tokens`); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b)
	if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	users, err := serverbackup.ParseScopes([]string{"users"})
	if err != nil {
		t.Fatal(err)
	}
	a.s.tellRestored(httptest.NewRequest(http.MethodPost, "/", nil), serverbackup.Restored{Selection: users, Committed: true, BackupTime: time.Now()})
	a.s.notices.Wait()
	next := t.TempDir()
	if err := a.st.Backup(t.Context(), store.Path(next)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{store.IdentityKeyFileName, store.OpaqueKeyFileName} {
		key, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(next, name), key, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(next, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rows, err := st.OutboxMails(t.Context())
	if err != nil || len(rows) != 1 || rows[0].Kind != noticeRestored {
		t.Fatal(rows, err)
	}
	if body, lost := st.OpenMailBody(rows[0]); lost || !strings.Contains(body, "Backup of: ") || strings.Contains(body, "Done by") {
		t.Errorf("the body does not open at the next start: %q", body)
	}
}

// A new box started from a backup tells the users it brought, naming nobody.
func TestMailNoticeRestoredOnANewBox(t *testing.T) {
	t.Parallel()
	file, keyFile := boxBackup(t, func(old *store.Store) {
		if _, _, err := old.SetMail(t.Context(), func(m *store.Mail) error {
			m.On, m.Host, m.From = true, "smtp.example.org", "massimo@example.org"
			return nil
		}, nil, 0); err != nil {
			t.Fatal(err)
		}
		olga, err := old.AddUserOpaque(t.Context(), store.User{Name: "olga", Role: store.RoleOwner}, oldBoxPassword, 0)
		if err != nil {
			t.Fatal(err)
		}
		if took, err := old.ProviderEmail(t.Context(), olga.ID, mailIdentityOf(t, old, olga.ID), "olga@example.org", time.Now()); err != nil || !took {
			t.Fatal(took, err)
		}
	})
	backup, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	o := openBoxOptions(t, t.TempDir())
	o.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	r := startServer(t, withOptions(o))
	post := func(path string, body []byte) string {
		t.Helper()
		code, text := lanCall(t, r.ts.URL, "POST", path, "", body)
		if code != http.StatusOK {
			t.Fatalf("POST %s: %d %s", path, code, text)
		}
		return text
	}
	var up struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(post("/api/v1/setup/backup", backup)), &up)
	post("/api/v1/setup/backup/restore", jsonBody(map[string]any{"backup": up.Backup.UUID, "key_file": keyFile}))
	r.s.notices.Wait()
	rows, err := o.Store.OutboxMails(t.Context())
	if err != nil || len(rows) != 1 || rows[0].Kind != noticeRestored || rows[0].Recipient != "olga@example.org" {
		t.Fatal(rows, err)
	}
}
