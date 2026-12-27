// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const smtpPassword = "smtp-password-plain-1"

// mailSetUp stores a smarthost with a password.
func mailSetUp(t *testing.T, s *Store, host string) {
	t.Helper()
	password := smtpPassword
	if _, _, err := s.SetMail(context.Background(), func(m *Mail) error {
		m.On, m.Host, m.User, m.From, m.CA = true, host, "massimo", "massimo@example.org", "pem"
		return nil
	}, &password, 0); err != nil {
		t.Fatal(err)
	}
}

// The password is stored sealed, read back with the settings, and lost
// where the row does not open.
func TestMailPasswordSealed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	m, secret, err := s.Mail(ctx)
	if err != nil || !reflect.DeepEqual(m, DefaultMail()) || secret.Set || m.Enabled() {
		t.Fatalf("unset: %+v %+v %v", m, secret, err)
	}
	mailSetUp(t, s, "mail.example.org")
	m, secret, err = s.Mail(ctx)
	if err != nil || !m.Enabled() || !secret.Set || secret.Lost || secret.Password != smtpPassword {
		t.Fatalf("set: %+v %+v %v", m, secret, err)
	}
	for _, key := range []string{MailKey, MailPasswordKey} {
		raw, ok, err := s.Setting(ctx, key)
		if err != nil || !ok || strings.Contains(string(raw), smtpPassword) {
			t.Errorf("%s: %s %v %v", key, raw, ok, err)
		}
	}
	// the password kept plain, for this very server, is none the store wrote
	plain, err := json.Marshal(mailPassword{Password: smtpPassword, Server: m.serverMark()})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, MailPasswordKey, string(plain)); err != nil {
		t.Fatal(err)
	}
	if _, secret, err = s.Mail(ctx); err != nil || !secret.Set || !secret.Lost || secret.Password != "" {
		t.Errorf("kept plain: %+v %v", secret, err)
	}
	if err := s.SetSetting(ctx, MailPasswordKey, "v1:no-box"); err != nil {
		t.Fatal(err)
	}
	if _, secret, err = s.Mail(ctx); err != nil || !secret.Set || !secret.Lost || secret.Password != "" {
		t.Errorf("garbage: %+v %v", secret, err)
	}
}

// A change of host, port, mode, user or CA certificate removes the stored
// password unless the same change brings one; any other change keeps it, and
// "" removes it.
func TestMailPasswordGoesWithItsServer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	for name, c := range map[string]struct {
		change func(*Mail)
		keeps  bool
	}{
		"host":     {func(m *Mail) { m.Host = "other.example.org" }, false},
		"port":     {func(m *Mail) { m.Port = 465 }, false},
		"mode":     {func(m *Mail) { m.Mode = "tls" }, false},
		"user":     {func(m *Mail) { m.User = "another" }, false},
		"ca":       {func(m *Mail) { m.CA = "other pem" }, false},
		"switch":   {func(m *Mail) { m.On = false }, true},
		"sender":   {func(m *Mail) { m.From, m.FromName, m.ReplyTo = "a@example.org", "A", "b@example.org" }, true},
		"limits":   {func(m *Mail) { m.PerHour, m.PerDay = 1, 2 }, true},
		"nothing":  {func(*Mail) {}, true},
		"same ca ": {func(m *Mail) { m.CA = "pem" }, true},
	} {
		mailSetUp(t, s, "mail.example.org")
		change := func(m *Mail) error { c.change(m); return nil }
		_, secret, err := s.SetMail(ctx, change, nil, 0)
		if err != nil || secret.Set != c.keeps {
			t.Errorf("%s: password kept %v, want %v (%v)", name, secret.Set, c.keeps, err)
		}
		if _, stored, err := s.Mail(ctx); err != nil || stored.Set != c.keeps {
			t.Errorf("%s: stored %+v %v", name, stored, err)
		}
	}
	mailSetUp(t, s, "mail.example.org")
	next := "smtp-password-plain-2"
	if _, secret, err := s.SetMail(ctx, func(m *Mail) error { m.Host = "other.example.org"; return nil }, &next, 0); err != nil || secret.Password != next {
		t.Errorf("a new host with a password: %+v %v", secret, err)
	}
	none := ""
	if _, secret, err := s.SetMail(ctx, func(*Mail) error { return nil }, &none, 0); err != nil || secret.Set {
		t.Errorf("an empty password: %+v %v", secret, err)
	}
	refusal := errors.New("refused")
	mailSetUp(t, s, "mail.example.org")
	if _, _, err := s.SetMail(ctx, func(*Mail) error { return refusal }, &none, 0); !errors.Is(err, refusal) {
		t.Errorf("a refusing change: %v", err)
	}
	if _, secret, _ := s.Mail(ctx); !secret.Set {
		t.Error("a refused change took the password")
	}
}

// A restore of the settings brings the settings and the password together,
// from a backup with a password and from one without.
func TestRestoreSettingsKeepsMailPair(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	mailSetUp(t, a.s, "backup.example.org")
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	mailSetUp(t, s, "live.example.org")
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	m, secret, err := s.Mail(ctx)
	if err != nil || m.Host != "backup.example.org" || secret.Lost || secret.Password != smtpPassword {
		t.Errorf("restored: %+v %+v %v", m, secret, err)
	}

	none := ""
	if _, _, err := a.s.SetMail(ctx, func(*Mail) error { return nil }, &none, 0); err != nil {
		t.Fatal(err)
	}
	from = backupDir(t, a.s)
	mailSetUp(t, s, "live.example.org")
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from, SourceKey: a.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	if m, secret, err := s.Mail(ctx); err != nil || m.Host != "backup.example.org" || secret.Set {
		t.Errorf("restored without a password: %+v %+v %v", m, secret, err)
	}
}

// Only the owner holds mail: no role can be created or changed to hold it,
// and a row that has it gives nothing.
func TestMailIsTheOwnersAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	if _, err := s.AddRole(ctx, Role{Key: "postman", Capabilities: []string{"read", CapabilityMail}}, 0); !errors.Is(err, ErrOwnerCapability) {
		t.Errorf("add: %v", err)
	}
	for _, key := range []string{"manager", "operator", "viewer", "guest"} {
		_, err := s.UpdateRole(ctx, key, func(r *Role) error { r.Capabilities = append(r.Capabilities, CapabilityMail); return nil }, 0)
		if !errors.Is(err, ErrOwnerCapability) {
			t.Errorf("%s: %v", key, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO role_capabilities (role_id, capability) SELECT id, ? FROM roles WHERE key = 'manager'`, CapabilityMail); err != nil {
		t.Fatal(err)
	}
	caps, _, _, err := s.Effective(ctx, "manager", []string{CapabilityMail, "read"})
	if err != nil || slices.Contains(caps, CapabilityMail) {
		t.Errorf("manager's set: %v %v", caps, err)
	}
	// and the role can still be changed, the row then gone
	if _, err := s.UpdateRole(ctx, "manager", func(r *Role) error { r.Name = "Boss"; return nil }, 0); err != nil {
		t.Errorf("a change of a role with the row: %v", err)
	}
	if caps, _, _, _ = s.Effective(ctx, RoleOwner, []string{CapabilityMail}); !slices.Contains(caps, CapabilityMail) {
		t.Errorf("owner's set: %v", caps)
	}
}

// A settings row written past SetMail, naming another server, account, way
// or CA, does not get the stored password: it reads as lost.
func TestMailPasswordBoundToItsServer(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	password := "smtp-password"
	stored, _, err := s.SetMail(ctx, func(m *Mail) error {
		m.Host, m.User = "mail.example.org", "massimo"
		return nil
	}, &password, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Mail){
		"host": func(m *Mail) { m.Host = "other.example.org" }, "port": func(m *Mail) { m.Port = 25 },
		"mode": func(m *Mail) { m.Mode = "plain" }, "user": func(m *Mail) { m.User = "other" }, "ca": func(m *Mail) { m.CA = "x" },
	} {
		m := stored
		change(&m)
		if err := s.SetSetting(ctx, MailKey, m); err != nil {
			t.Fatal(err)
		}
		if _, secret, err := s.Mail(ctx); err != nil || !secret.Lost || secret.Password != "" {
			t.Errorf("%s: %+v %v", name, secret.Lost, err)
		}
	}
	stored.On = true
	if err := s.SetSetting(ctx, MailKey, stored); err != nil {
		t.Fatal(err)
	}
	if _, secret, err := s.Mail(ctx); err != nil || secret.Password != password {
		t.Errorf("the same server: lost %v, %v", secret.Lost, err)
	}
}
