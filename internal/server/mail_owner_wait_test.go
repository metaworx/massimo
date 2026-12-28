// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The owners are told when somebody else makes an account an owner that
// waits for the sensitive mail settings: added with a password, given the
// role, given a password (AP Mail v1.0, Block 11).

import (
	"log/slog"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const olgaAddress, olafAddress = "olga@example.org", "olaf@example.org"

// startOwners is startFirstPassword with both owners' addresses confirmed.
func startOwners(t *testing.T) *firstRig {
	t.Helper()
	r := startFirstPassword(t)
	r.confirmed(t, r.olga, olgaAddress)
	r.confirmed(t, r.olaf, olafAddress)
	return r
}

// ownersTold are, of the mails do queues, the addresses told of an owner's
// wait, sorted, and one body of them.
func (r *firstRig) ownersTold(t *testing.T, do func()) ([]string, string) {
	t.Helper()
	var to []string
	body := ""
	subject := mailTables(t)["en"]["mail.notice_owner_wait.subject"]
	for _, m := range r.told(t, do) {
		if m.subject == subject {
			to, body = append(to, m.to), m.body
		}
	}
	slices.Sort(to)
	return to, body
}

// The other owners are told of every write by which somebody makes an account
// an owner or gives an owner a way in, a wait running or not.
func TestMailOwnersToldOfAnOwner(t *testing.T) {
	t.Parallel()
	const secret = "third placeholder 1"
	var (
		both = []string{olafAddress, olgaAddress}
		olaf = []string{olafAddress}
	)
	// olaf writes; told are the owners but the account written, the writer
	// among them, once
	for name, c := range map[string]struct {
		method, path, body string
		status             int
		account            string // "" for nobody told
		want               []string
		waits              bool // the notice names the end of a wait
		before             func(t *testing.T, r *firstRig) string
	}{
		"an owner added with a password": {method: "POST", path: "/api/v1/users", body: `{"name":"oda","role":"owner","password":"` + secret + `"}`,
			status: 201, account: "oda", want: both, waits: true},
		"an owner added without one": {method: "POST", path: "/api/v1/users", body: `{"name":"oda","role":"owner"}`,
			status: 201, account: "oda", want: both},
		"an owner added with a one-time code": {method: "POST", path: "/api/v1/users", body: `{"name":"oda","role":"owner","one_time_code":true}`,
			status: 201, account: "oda", want: both},
		"a role raised to owner": {method: "PUT", path: "/api/v1/users/ann", body: `{"role":"owner"}`, status: 200, account: "ann", want: both, waits: true},
		"an owner's password set": {method: "PUT", path: "/api/v1/users/olga", body: `{"password":"` + secret + `"}`,
			status: 200, account: "olga", want: olaf, waits: true},
		"raised and a password in one": {method: "PUT", path: "/api/v1/users/ann", body: `{"role":"owner","password":"` + secret + `"}`,
			status: 200, account: "ann", want: both, waits: true},
		"a one-time code for an owner": {method: "POST", path: "/api/v1/users/olga/second-factor/code", body: `{}`,
			status: 200, account: "olga", want: olaf},
		"a code in place of an owner's password": {method: "POST", path: "/api/v1/users/olga/second-factor/code", body: `{"replaces_password":true}`,
			status: 200, account: "olga", want: olaf},
		"a provider's account linked to an owner": {method: "POST", path: "/api/v1/users/olga/identities", body: `{"provider":"idp","subject":"sub-new"}`,
			status: 201, account: "olga", want: olaf},
		"an owner's linked account changed": {method: "PUT", path: "/api/v1/users/olga/identities/", body: `{"subject":"sub-other"}`,
			status: 200, account: "olga", want: olaf,
			before: func(t *testing.T, r *firstRig) string {
				i, err := r.st.AddSubjectIdentity(t.Context(), r.olga.ID, "idp", "sub-new", 0)
				if err != nil {
					t.Fatal(err)
				}
				return strconv.FormatInt(i.ID, 10)
			}},
		"its own password":            {method: "PUT", path: olafRoute, body: `{"password":"` + secret + `"}`, status: 200},
		"its own account link":        {method: "POST", path: olafRoute + "/identities", body: `{"provider":"idp","subject":"sub-new"}`, status: 201},
		"a viewer added":              {method: "POST", path: "/api/v1/users", body: `{"name":"vic","role":"viewer","password":"` + secret + `"}`, status: 201},
		"a viewer's password":         {method: "PUT", path: "/api/v1/users/ann", body: `{"password":"` + secret + `"}`, status: 200},
		"a viewer's code":             {method: "POST", path: "/api/v1/users/ann/second-factor/code", body: `{}`, status: 200},
		"a viewer's link":             {method: "POST", path: "/api/v1/users/ann/identities", body: `{"provider":"idp","subject":"sub-new"}`, status: 201},
		"an owner's name":             {method: "PUT", path: "/api/v1/users/olga", body: `{"display_name":"Olga"}`, status: 200},
		"an owner's password removed": {method: "PUT", path: "/api/v1/users/olga", body: `{"password":""}`, status: 200},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startOwners(t)
			path := c.path
			if c.before != nil {
				path += c.before(t, r)
			}
			to, body := r.ownersTold(t, func() { r.ok(t, c.status, c.method, path, r.session, c.body, "") })
			if !slices.Equal(to, c.want) {
				t.Fatalf("told %v, want %v", to, c.want)
			}
			if c.want == nil {
				return
			}
			u, ok, err := r.st.User(t.Context(), c.account)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			en := mailTables(t)["en"]
			line := en["mail.notice_owner_wait.none"]
			if c.waits {
				from, err := r.st.PasswordMailFrom(t.Context(), u.ID)
				if err != nil {
					t.Fatal(err)
				}
				zone, _ := r.st.ServerZone(t.Context())
				line = strings.ReplaceAll(en["mail.notice_owner_wait.wait"], "{until}", from.In(zone).Format("2006-01-02 15:04 MST"))
			}
			// the mail shows a login name as one no program links
			line = strings.ReplaceAll(line, "{account}", c.account)
			for _, want := range []string{"\n" + line + "\r\n", "“olaf”"} {
				if !strings.Contains(body, want) {
					t.Errorf("the body has no %q: %q", want, body)
				}
			}
			if strings.Contains(body, "@") || strings.Contains(body, secret) {
				t.Errorf("an address or the password in the body: %q", body)
			}
			rows, err := r.st.AuditList(t.Context(), time.Time{}, 0, "")
			if err != nil {
				t.Fatal(err)
			}
			written := 0
			for _, row := range rows {
				if row.Target == "user:"+c.account || strings.HasPrefix(row.Action, "user") {
					written++
					if d := string(row.Detail); strings.Contains(d, "@example.org") || strings.Contains(d, secret) {
						t.Errorf("the audit row %s: %s", row.Action, d)
					}
				}
			}
			if written == 0 {
				t.Error("no audit row of the write")
			}
		})
	}
}

// No day's bound folds one of these notices into the one of further changes,
// and, as the notices of the mail settings, they go with the security notices
// switched off. The command line's writes tell nobody, and nothing is told
// before the server's first way in.
func TestMailOwnersToldOfAnOwnerAlways(t *testing.T) {
	t.Parallel()
	t.Run("more than the day's", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		for i := range store.MailNoticesPerKind + 2 {
			if to, _ := r.ownersTold(t, func() {
				r.ok(t, 200, "POST", "/api/v1/users/olga/second-factor/code", r.session, `{}`, "")
			}); !slices.Equal(to, []string{olafAddress}) {
				t.Fatalf("write %d told %v", i+1, to)
			}
		}
	})
	t.Run("the notices switched off", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		if _, _, err := r.st.SetMail(t.Context(), func(m *store.Mail) error { m.NoticesOff = true; return nil }, nil, 0); err != nil {
			t.Fatal(err)
		}
		if to, _ := r.ownersTold(t, func() {
			r.ok(t, 200, "PUT", "/api/v1/users/ann", r.session, `{"role":"owner"}`, "")
		}); !slices.Equal(to, []string{olafAddress, olgaAddress}) {
			t.Errorf("told %v", to)
		}
	})
	t.Run("from the box, and before the first way in", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		req := withPrincipal(httptest.NewRequestWithContext(t.Context(), "PUT", olafRoute, nil), &principal{mode: modeOpen})
		if to, _ := r.ownersTold(t, func() {
			if err := r.st.SetPassword(t.Context(), "olga", "fourth placeholder 1", store.FromBox); err != nil {
				t.Fatal(err)
			}
			r.s.tellOwnersOfOwner(req, r.olga.ID)
		}); to != nil {
			t.Errorf("told %v", to)
		}
	})
}

// The notice names the account, and the time or that none runs, in all six
// languages.
func TestMailOwnerWaitInEveryLanguage(t *testing.T) {
	t.Parallel()
	tables := mailTables(t)
	if len(store.LabelLanguages) != 6 {
		t.Fatal(store.LabelLanguages)
	}
	for _, lang := range store.LabelLanguages {
		for until, key := range map[string]string{"2026-12-02 10:00 UTC": "wait", "": "none"} {
			subject, body, err := renderMail(slog.Default(), noticeOwnerWait, lang,
				map[string]string{"user": "olga", "account": "oda", "when": "x", "from": "x", "by": "olaf", "until": until})
			line := strings.NewReplacer("{account}", "oda", "{until}", until).Replace(tables[lang]["mail.notice_owner_wait."+key])
			if err != nil || subject != tables[lang]["mail.notice_owner_wait.subject"] ||
				!strings.Contains(body, tables[lang]["mail.notice_owner_wait.intro"]+"\n") || !strings.Contains(body, "\n"+line+"\n") {
				t.Errorf("%s, %s: %v %q %q", lang, key, err, subject, body)
			}
			if lang != "en" && subject == tables["en"]["mail.notice_owner_wait.subject"] {
				t.Errorf("%s: the English subject", lang)
			}
		}
	}
}
