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

func TestMailOwnersToldOfAnOwnersWait(t *testing.T) {
	t.Parallel()
	const secret = "third placeholder 1"
	// olaf writes; told are the owners but the account written, the writer
	// among them
	for name, c := range map[string]struct {
		method, path, body string
		status             int
		account            string
		want               []string
	}{
		"an owner added with a password": {"POST", "/api/v1/users", `{"name":"oda","role":"owner","password":"` + secret + `"}`, 201,
			"oda", []string{olafAddress, olgaAddress}},
		"a role raised to owner":  {"PUT", "/api/v1/users/ann", `{"role":"owner"}`, 200, "ann", []string{olafAddress, olgaAddress}},
		"an owner's password set": {"PUT", "/api/v1/users/olga", `{"password":"` + secret + `"}`, 200, "olga", []string{olafAddress}},
		"raised and a password in one": {"PUT", "/api/v1/users/ann", `{"role":"owner","password":"` + secret + `"}`, 200,
			"ann", []string{olafAddress, olgaAddress}},
		"its own password":            {"PUT", olafRoute, `{"password":"` + secret + `"}`, 200, "", nil},
		"an owner added without one":  {"POST", "/api/v1/users", `{"name":"oda","role":"owner"}`, 201, "", nil},
		"a viewer added":              {"POST", "/api/v1/users", `{"name":"vic","role":"viewer","password":"` + secret + `"}`, 201, "", nil},
		"a viewer's password":         {"PUT", "/api/v1/users/ann", `{"password":"` + secret + `"}`, 200, "", nil},
		"an owner's name":             {"PUT", "/api/v1/users/olga", `{"display_name":"Olga"}`, 200, "", nil},
		"an owner's password removed": {"PUT", "/api/v1/users/olga", `{"password":""}`, 200, "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startOwners(t)
			to, body := r.ownersTold(t, func() { r.ok(t, c.status, c.method, c.path, r.session, c.body, "") })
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
			from, err := r.st.PasswordMailFrom(t.Context(), u.ID)
			if err != nil {
				t.Fatal(err)
			}
			zone, _ := r.st.ServerZone(t.Context())
			for _, want := range []string{"“" + c.account + "”", from.In(zone).Format("2006-01-02 15:04 MST"), "“olaf”"} {
				if !strings.Contains(body, want) {
					t.Errorf("the body has no %s: %q", want, body)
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
				if strings.HasPrefix(row.Action, "user") {
					written++
				}
				if d := string(row.Detail); strings.HasPrefix(row.Action, "user") && strings.Contains(d, "@example.org") || strings.Contains(d, secret) {
					t.Errorf("the audit row %s: %s", row.Action, d)
				}
			}
			if written == 0 {
				t.Error("no audit row of the write")
			}
		})
	}
}

// The security notices switched off hold it back; the command line's writes
// tell nobody, and nothing is told where no wait runs, as before the
// server's first way in.
func TestMailOwnersNotToldOfAWait(t *testing.T) {
	t.Parallel()
	t.Run("the notices switched off", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		if _, _, err := r.st.SetMail(t.Context(), func(m *store.Mail) error { m.NoticesOff = true; return nil }, nil, 0); err != nil {
			t.Fatal(err)
		}
		if to, _ := r.ownersTold(t, func() {
			r.ok(t, 200, "PUT", "/api/v1/users/ann", r.session, `{"role":"owner"}`, "")
		}); to != nil {
			t.Errorf("told %v", to)
		}
	})
	t.Run("a waiting owner's password removed", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		if err := r.st.SetPassword(t.Context(), "olga", "fourth placeholder 1", 0); err != nil {
			t.Fatal(err)
		}
		if from, err := r.st.PasswordMailFrom(t.Context(), r.olga.ID); err != nil || from.IsZero() {
			t.Fatal(from, err)
		}
		if to, _ := r.ownersTold(t, func() {
			r.ok(t, 200, "PUT", "/api/v1/users/olga", r.session, `{"password":""}`, "")
		}); to != nil {
			t.Errorf("told %v", to)
		}
	})
	t.Run("from the box, and no wait", func(t *testing.T) {
		t.Parallel()
		r := startOwners(t)
		req := withPrincipal(httptest.NewRequestWithContext(t.Context(), "PUT", olafRoute, nil), &principal{user: r.olaf})
		if to, _ := r.ownersTold(t, func() {
			if err := r.st.SetPassword(t.Context(), "olga", "fourth placeholder 1", store.FromBox); err != nil {
				t.Fatal(err)
			}
			r.s.tellOwnersOfWait(req, r.olga.ID)
		}); to != nil {
			t.Errorf("told %v", to)
		}
	})
}

// The notice names the account and the time in all six languages.
func TestMailOwnerWaitInEveryLanguage(t *testing.T) {
	t.Parallel()
	tables := mailTables(t)
	if len(store.LabelLanguages) != 6 {
		t.Fatal(store.LabelLanguages)
	}
	for _, lang := range store.LabelLanguages {
		subject, body, err := renderMail(slog.Default(), noticeOwnerWait, lang,
			map[string]string{"user": "olga", "account": "oda", "when": "x", "from": "x", "by": "olaf", "until": "2026-12-02 10:00 UTC"})
		line := strings.NewReplacer("{account}", "oda", "{until}", "2026-12-02 10:00 UTC").Replace(tables[lang]["mail.notice_owner_wait.wait"])
		if err != nil || subject != tables[lang]["mail.notice_owner_wait.subject"] ||
			!strings.Contains(body, tables[lang]["mail.notice_owner_wait.intro"]+"\n") || !strings.Contains(body, "\n"+line+"\n") {
			t.Errorf("%s: %v %q %q", lang, err, subject, body)
		}
		if lang != "en" && subject == tables["en"]["mail.notice_owner_wait.subject"] {
			t.Errorf("%s: the English subject", lang)
		}
	}
}
