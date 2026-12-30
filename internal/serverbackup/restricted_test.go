// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// keyHolder is a box with what a restore could hand back that lets
// someone in: users with passwords and a second factor, a custom role, a
// sign-in provider, an integration with its key, an API key, settings
// that open doors, an env file with MASSIMO_API_TOKEN.
type keyHolder struct {
	dir, env, backup string
	keyFile          []byte
	recipient        Recipient
}

// makeHolder makes the box and backs it up with its key file and env file.
func makeHolder(t *testing.T) keyHolder {
	t.Helper()
	ctx := context.Background()
	id, err := GenerateKey(KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	id.Recipient.Label = "safe"
	h := keyHolder{dir: t.TempDir(), keyFile: id.File(time.Now()), recipient: id.Recipient}
	side := newRestoreSide(t)
	h.env = side.env
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	st := storekit.Open(t, h.dir)
	defer st.Close()
	olga, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0)
	must(err)
	_, err = st.AddRole(ctx, store.Role{Key: "cleaner", Name: "Cleaner", Capabilities: []string{"read"}}, 0)
	must(err)
	ben, err := st.AddUser(ctx, store.User{Name: "ben", DisplayName: "Ben", Role: "cleaner"}, "ben's secret", 0)
	must(err)
	_, err = st.SetFactor(ctx, ben.ID, []byte("12345678901234567890"), 1)
	must(err)
	_, err = st.RenewRecovery(ctx, ben.ID)
	must(err)
	_, _, err = st.GivePasswordCode(ctx, ben.ID, 0)
	must(err)
	p, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://id.example.invalid", ClientID: "massimo-client",
		ClientSecret: "provider secret", Enabled: true, AutoCreate: true}, 0)
	must(err)
	_, err = st.LinkIdentity(ctx, ben.ID, p.ID, "subject-ben", store.IdentityDetails{Email: "ben@example.invalid"})
	must(err)
	_, _, err = st.AddToken(ctx, ben.ID, store.TokenAPI, "ben's script", time.Time{})
	must(err)
	req, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Home", InstanceID: "0123456789abcdef0123456789abcdef"}, "CODE-1234")
	must(err)
	_, err = st.ApproveIntegration(ctx, req.UUID, []string{"read"}, "", olga.ID)
	must(err)
	_, _, err = st.CollectIntegrationKey(ctx, req.UUID, "CODE-1234")
	must(err)
	must(st.SetSetting(ctx, store.ProxiedURLKey, "https://massimo.example.invalid"))
	must(st.SetSetting(ctx, store.PasswordLoginKey, true))
	must(st.SetSetting(ctx, store.LogKeepDaysKey, 11))
	must(st.SetSecretSetting(ctx, store.VAPIDKey, map[string]string{"private": "old push secret"}))
	must(os.WriteFile(h.env, []byte("MASSIMO_API_TOKEN=a-token-in-the-env-file\n"), 0o600))
	h.backup, _ = write(t, st, Inputs{KeyInBackups: true, EnvFile: h.env}, h.recipient)
	return h
}

// newKey gives the box of dir a new key and opens it again.
func newKey(t *testing.T, dir string) *store.Store {
	t.Helper()
	alone, err := store.OpenAlone(dir, store.Options{Version: "v0.0.0-test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(context.Background()); err != nil {
		t.Fatal(err)
	}
	alone.Close()
	return storekit.Open(t, dir)
}

func catalogueOf(st *store.Store, env string) *Catalogue {
	return &Catalogue{Store: st, EnvFile: env, Version: "v0.0.0-test", Location: time.UTC, Log: slog.New(slog.DiscardHandler)}
}

// dropIntegrations takes every integration out of the store of dir, its
// users with it, as no call does: the box the integration is missing on.
func dropIntegrations(t *testing.T, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir))+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`DELETE FROM tokens WHERE user_id IN (SELECT id FROM users WHERE integration_id IS NOT NULL)`,
		`DELETE FROM users WHERE integration_id IS NOT NULL`,
		`DELETE FROM integrations`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

// After a new key a backup from before gives back, once confirmed, only
// what is missing: accounts with their names and roles, providers
// disabled and without a secret, integrations without a key; nothing that
// lets someone in, and nothing of the accounts that are there (the
// owner's decisions of 2026-12-16, D47-B, D49-A, D50-A).
func TestRestoreAfterNewKeyGivesAccountsOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := newKey(t, h.dir)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(st.SetPassword(ctx, "olga", "olga's new secret", 0))
	must(st.DeleteUser(ctx, "ben", 0))
	must(st.DeleteRole(ctx, "cleaner", 0))
	must(st.DeleteProvider(ctx, "cloud", 0))
	gs, err := st.Integrations(ctx)
	must(err)
	if len(gs) != 1 {
		t.Fatalf("integrations: %+v", gs)
	}
	dropIntegrations(t, h.dir)
	must(st.SetSetting(ctx, store.ProxiedURLKey, "https://now.example.invalid"))
	must(st.SetSetting(ctx, store.LogKeepDaysKey, 30))
	must(os.WriteFile(h.env, []byte("MASSIMO_LISTEN=:9000\n"), 0o600))
	key := st.IdentityKeyBytes()

	cat := catalogueOf(st, h.env)
	o := RestoreOptions{File: h.backup, Key: h.keyFile, Scopes: []string{ScopeSettings, ScopeUsers, ScopeIntegrations}, NoBackupFirst: true}
	p, err := cat.Plan(ctx, o)
	if err != nil || p.RefusedBy != nil || !p.Restricted || p.Keys.Taken || len(p.Files) != 0 {
		t.Fatalf("plan: %v %v restricted %v keys %+v files %+v", p.RefusedBy, err, p.Restricted, p.Keys, p.Files)
	}
	if p.Env && p.EnvRefused == "" {
		t.Error("the env file is offered")
	}
	a := p.Report.AccountsOnly
	if a == nil || a.Hash == "" {
		t.Fatalf("no list of accounts: %+v", p.Report)
	}
	if len(a.Accounts) != 1 || a.Accounts[0].Name != "ben" || a.Accounts[0].Role != "cleaner" {
		t.Errorf("accounts: %+v", a.Accounts)
	}
	if len(a.Providers) != 1 || a.Providers[0].Issuer != "https://id.example.invalid" || a.Providers[0].ClientID != "massimo-client" {
		t.Errorf("providers: %+v", a.Providers)
	}
	if !slices.Equal(a.Roles, []string{"cleaner"}) || len(a.Integrations) != 1 || a.Integrations[0].Name != "Home" {
		t.Errorf("roles %v, integrations %+v", a.Roles, a.Integrations)
	}

	// without the confirmation, and with another list's, nothing comes back
	if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsUnconfirmed) {
		t.Errorf("unconfirmed: %v", err)
	}
	o.AccountsConfirm = "0000"
	if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsChanged) {
		t.Errorf("another list: %v", err)
	}
	if _, ok, _ := st.User(ctx, "ben"); ok {
		t.Fatal("ben came back without the confirmation")
	}
	// the files and the identity are not taken under the rule
	for name, with := range map[string]func(o *RestoreOptions){
		"env":      func(o *RestoreOptions) { o.Env = true },
		"identity": func(o *RestoreOptions) { o.Identity = true },
	} {
		bad := o
		bad.AccountsConfirm = a.Hash
		with(&bad)
		if _, err := cat.Restore(ctx, bad); !errors.Is(err, ErrRestrictedBackup) {
			t.Errorf("%s: %v", name, err)
		}
	}

	o.AccountsConfirm = a.Hash
	before := held(t, h.dir)
	res, err := cat.Restore(ctx, o)
	if err != nil || len(res.Files) != 0 {
		t.Fatalf("restore: %v, files %+v", err, res.Files)
	}
	// ben's API key, one-time code and recovery codes are in the backup
	if after := held(t, h.dir); after != before {
		t.Errorf("keys, sessions, codes and recovery codes %v, were %v", after, before)
	}
	ben, ok, err := st.User(ctx, "ben")
	if err != nil || !ok || ben.Role != "cleaner" || ben.DisplayName != "Ben" {
		t.Fatalf("ben: %+v %v %v", ben, ok, err)
	}
	if err := st.CheckPassword(ctx, "ben", "ben's secret"); err == nil {
		t.Error("ben's old password signs in")
	}
	if _, ok, _ := st.Factor(ctx, ben.ID); ok {
		t.Error("ben's second factor came back")
	}
	if ids, _ := st.Identities(ctx, ben.ID); len(ids) != 0 {
		t.Errorf("ben's identities came back: %+v", ids)
	}
	if ts, _ := st.Tokens(ctx, ben.ID); len(ts) != 0 {
		t.Errorf("ben's keys came back: %+v", ts)
	}
	if r, ok, err := st.Role(ctx, "cleaner"); err != nil || !ok || len(r.Capabilities) != 0 {
		t.Errorf("the role: %+v %v %v", r, ok, err)
	}
	if err := st.CheckPassword(ctx, "olga", "olga's new secret"); err != nil {
		t.Errorf("olga, who was there, is locked out: %v", err)
	}
	pr, ok, err := st.Provider(ctx, "cloud")
	if err != nil || !ok || pr.Enabled || pr.AutoCreate || pr.ClientSecret != "" || pr.Issuer != "https://id.example.invalid" {
		t.Errorf("the provider: %+v %v %v", pr, ok, err)
	}
	gs, err = st.Integrations(ctx)
	must(err)
	if len(gs) != 1 || gs[0].State != store.IntegrationDisabled || len(gs[0].MaxCaps) != 0 || gs[0].RequestCode != "" || gs[0].UserID == 0 || gs[0].SystemUserID == 0 {
		t.Fatalf("the integration: %+v", gs)
	}
	if ts, _ := st.Tokens(ctx, gs[0].UserID); len(ts) != 0 {
		t.Errorf("the integration's key came back: %+v", ts)
	}
	if v, _, _ := st.Setting(ctx, store.ProxiedURLKey); string(v) != `"https://now.example.invalid"` {
		t.Errorf("the server's address came from the backup: %s", v)
	}
	if v, _, _ := st.Setting(ctx, store.LogKeepDaysKey); string(v) != "11" {
		t.Errorf("a retention setting did not come back: %s", v)
	}
	if raw, ok, _ := st.SecretSetting(ctx, store.VAPIDKey); ok {
		t.Errorf("the old push key came back: %s", raw)
	}
	if !slices.Equal(st.IdentityKeyBytes(), key) {
		t.Error("the key changed")
	}
	// a second restore has nothing left to bring
	p, err = cat.Plan(ctx, o)
	if err != nil || p.Report.AccountsOnly == nil || len(p.Report.AccountsOnly.Accounts)+len(p.Report.AccountsOnly.Providers)+len(p.Report.AccountsOnly.Integrations) != 0 {
		t.Errorf("a second plan: %v %+v", err, p.Report.AccountsOnly)
	}
}

// A server without a user is not closed by accounts that have no
// password: nobody could sign in.
func TestRestoreAccountsNeedsAUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	empty := storekit.Open(t, "")
	rec, ok, err := empty.KeyRecord(ctx)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	other := storekit.Box(t, "")
	if _, err := other.AddUser(ctx, store.User{Name: "mallory", Role: store.RoleOwner}, "mallory's secret", 0); err != nil {
		t.Fatal(err)
	}
	forged := keylessBackupWith(t, other, h.recipient, rec)
	cat := catalogueOf(empty, h.env)
	o := RestoreOptions{File: forged, Key: h.keyFile, Scopes: []string{ScopeUsers}, NoBackupFirst: true}
	p, err := cat.Plan(ctx, o)
	if err != nil || !p.Restricted || !errors.Is(p.RefusedBy, store.ErrRestoreAccountsNoUsers) {
		t.Fatalf("plan: %v %v", p.RefusedBy, err)
	}
	if p.Report.AccountsOnly != nil {
		o.AccountsConfirm = p.Report.AccountsOnly.Hash
	}
	if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsNoUsers) {
		t.Errorf("restore: %v", err)
	}
	if n, err := empty.CountUsers(ctx); err != nil || n != 0 {
		t.Errorf("%d users %v", n, err)
	}
}

// Which backups follow the rule: one that names this box and is not
// signed with its current key; on a box that never took a new key, one
// signed with a key the box had before still restores as it did.
func TestWhichBackupsAreRestricted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := storekit.Open(t, h.dir)
	current := func() ed25519.PrivateKey {
		t.Helper()
		k, err := store.DeriveSigningKey(st.IdentityKeyBytes())
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	_, stranger, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	restricted := func(path string) bool {
		t.Helper()
		p, err := catalogueOf(st, h.env).Plan(ctx, RestoreOptions{File: path, Key: h.keyFile, Scopes: []string{ScopeHistory}})
		if err != nil {
			t.Fatal(err)
		}
		return p.Restricted
	}
	rec, _, err := st.KeyRecord(ctx)
	if err != nil {
		t.Fatal(err)
	}
	old := current()
	byStranger := recordBackup(t, st, h.recipient, rec, stranger, nil)
	other := storekit.Box(t, "")
	otherRec, _, err := other.KeyRecord(ctx)
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := keylessBackupWith(t, other, h.recipient, otherRec)
	for name, c := range map[string]struct {
		path string
		want bool
	}{
		"signed with the current key": {h.backup, false},
		"signed by anybody else":      {byStranger, true},
		"another box's":               {elsewhere, false},
	} {
		if got := restricted(c.path); got != c.want {
			t.Errorf("before a new key, %s: restricted %v", name, got)
		}
	}
	st.Close()

	st = newKey(t, h.dir)
	rec, _, err = st.KeyRecord(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		path string
		want bool
	}{
		"signed with the replaced key": {recordBackup(t, st, h.recipient, rec, old, nil), true},
		"made before the new key":      {h.backup, true},
		"signed with the new key":      {recordBackup(t, st, h.recipient, rec, current(), nil), false},
		"another box's":                {elsewhere, false},
	} {
		if got := restricted(c.path); got != c.want {
			t.Errorf("after a new key, %s: restricted %v", name, got)
		}
	}
}

// held counts what a store holds that lets someone in by itself: live API
// keys and sessions, one-time codes that still count and recovery codes.
func held(t *testing.T, dir string) [4]int {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir))+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n [4]int
	for i, q := range []string{
		`SELECT count(*) FROM tokens WHERE kind = 'api' AND deleted_at IS NULL`,
		`SELECT count(*) FROM tokens WHERE kind = 'session' AND deleted_at IS NULL`,
		`SELECT count(*) FROM setup_codes WHERE expires_at > strftime('%Y-%m-%dT%H:%M:%fZ', 'now')`,
		`SELECT count(*) FROM recovery_codes`,
	} {
		if err := db.QueryRow(q).Scan(&n[i]); err != nil {
			t.Fatal(err)
		}
	}
	return n
}

// The rule holds for every scope on its own, the integrations and their
// API keys among them: a backup signed with the replaced key, or with a
// key of the forger's own, brings back no key and no code, and takes none
// that is there away.
func TestRestrictedScopesEachOnItsOwn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := newKey(t, h.dir)
	rec, _, err := st.KeyRecord(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, stranger, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	backups := map[string]string{"the replaced key": h.backup, "a key of the forger's own": recordBackup(t, st, h.recipient, rec, stranger, nil)}
	cat := catalogueOf(st, h.env)
	restore := func(t *testing.T, signer, path, scope string) {
		t.Helper()
		o := RestoreOptions{File: path, Key: h.keyFile, Scopes: []string{scope}, NoBackupFirst: true}
		p, err := cat.Plan(ctx, o)
		if err != nil || !p.Restricted || p.RefusedBy != nil || p.Keys.Taken {
			t.Fatalf("%s, %s: plan: %v %v, restricted %v, keys %+v", signer, scope, p.RefusedBy, err, p.Restricted, p.Keys)
		}
		if scope == ScopeUsers || scope == ScopeIntegrations {
			o.AccountsConfirm = p.Report.AccountsOnly.Hash
		}
		before := held(t, h.dir)
		if _, err := cat.Restore(ctx, o); err != nil {
			t.Fatalf("%s, %s: %v", signer, scope, err)
		}
		if after := held(t, h.dir); after != before {
			t.Errorf("%s, %s: keys, sessions, codes and recovery codes %v, were %v", signer, scope, after, before)
		}
	}
	for signer, path := range backups {
		// with the integration there, its key stays; without it, it comes
		// back without one
		before := held(t, h.dir)
		restore(t, signer, path, ScopeIntegrations)
		if after := held(t, h.dir); after != before {
			t.Errorf("%s: the integration's key: %v, was %v", signer, after, before)
		}
		dropIntegrations(t, h.dir)
		for _, scope := range []string{ScopeIntegrations, ScopeSettings, ScopeUsers, ScopeHistory} {
			restore(t, signer, path, scope)
		}
		gs, err := st.Integrations(ctx)
		if err != nil || len(gs) != 1 {
			t.Fatalf("%s: integrations: %+v %v", signer, gs, err)
		}
		if ts, err := st.Tokens(ctx, gs[0].UserID); err != nil || len(ts) != 0 {
			t.Errorf("%s: the integration's key came back: %+v %v", signer, ts, err)
		}
	}
}

// forged returns a function that makes a backup of the box as it is now,
// changed by the statements given and signed with a key of the forger's
// own, and the catalogue's options for its users and integrations.
func forged(t *testing.T, st *store.Store, h keyHolder) func(edits ...string) RestoreOptions {
	t.Helper()
	rec, _, err := st.KeyRecord(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, stranger, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(t.TempDir(), "massimo.db")
	if err := st.Backup(context.Background(), snap); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Rename(snap, store.Path(dir)); err != nil {
		t.Fatal(err)
	}
	as, err := store.OpenReadOnly(dir, store.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { as.Close() })
	return func(edits ...string) RestoreOptions {
		t.Helper()
		return RestoreOptions{File: recordBackup(t, as, h.recipient, rec, stranger, nil, edits...), Key: h.keyFile,
			Scopes: []string{ScopeUsers, ScopeIntegrations}, NoBackupFirst: true}
	}
}

// loseAll takes from the box of dir what a forged backup of it would add:
// ben with his role, the sign-in provider and the integration.
func loseAll(t *testing.T, st *store.Store, dir string) {
	t.Helper()
	ctx := context.Background()
	if err := st.DeleteUser(ctx, "ben", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteRole(ctx, "cleaner", 0); err != nil {
		t.Fatal(err)
	}
	dropIntegrations(t, dir)
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir))+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{`DELETE FROM user_identities WHERE provider_id IS NOT NULL`, `DELETE FROM auth_providers`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

// The list confirmed names each account's role as this box has it, not as
// the backup calls it, so that no backup shows the owner's role as
// another; a role that comes with the account is marked new.
func TestRestoreListShowsTheRoleGiven(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := newKey(t, h.dir)
	make := forged(t, st, h)
	o := make(`UPDATE roles SET name = 'Guest' WHERE key = 'owner'`, `UPDATE roles SET name = 'Owner' WHERE key = 'cleaner'`,
		`UPDATE users SET name = 'eve', uuid = '00000000-0000-7000-8000-000000000e0e' WHERE name = 'olga'`)
	loseAll(t, st, h.dir)
	p, err := catalogueOf(st, h.env).Plan(ctx, o)
	if err != nil || p.Report.AccountsOnly == nil {
		t.Fatalf("plan: %v %+v", err, p)
	}
	got := map[string]store.RestoreAccount{}
	for _, a := range p.Report.AccountsOnly.Accounts {
		got[a.Name] = a
	}
	if e := got["eve"]; e.Role != store.RoleOwner || e.RoleName == "Guest" || e.NewRole {
		t.Errorf("an account of the owner's role: %+v", e)
	}
	if b := got["ben"]; b.Role != "cleaner" || b.RoleName != "Owner" || !b.NewRole {
		t.Errorf("an account of a role that comes with it: %+v", b)
	}
}

// Integrations of a restricted backup come back only once the list is
// confirmed, as users and sign-in do.
func TestRestoreOfIntegrationsNeedsTheConfirmation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := newKey(t, h.dir)
	dropIntegrations(t, h.dir)
	cat := catalogueOf(st, h.env)
	o := RestoreOptions{File: h.backup, Key: h.keyFile, Scopes: []string{ScopeIntegrations}, NoBackupFirst: true}
	p, err := cat.Plan(ctx, o)
	if err != nil || p.Report.AccountsOnly == nil || len(p.Report.AccountsOnly.Integrations) != 1 {
		t.Fatalf("plan: %v %+v", err, p.Report.AccountsOnly)
	}
	if g := p.Report.AccountsOnly.Integrations[0]; len(g.Users) != 2 || g.InstanceID != "0123456789abcdef0123456789abcdef" {
		t.Errorf("what it would add: %+v", g)
	}
	if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsUnconfirmed) {
		t.Errorf("unconfirmed: %v", err)
	}
	if gs, err := st.Integrations(ctx); err != nil || len(gs) != 0 {
		t.Fatalf("added without the confirmation: %+v %v", gs, err)
	}
	o.AccountsConfirm = p.Report.AccountsOnly.Hash
	if _, err := cat.Restore(ctx, o); err != nil {
		t.Fatal(err)
	}
	if gs, err := st.Integrations(ctx); err != nil || len(gs) != 1 {
		t.Errorf("confirmed: %+v %v", gs, err)
	}
}

// The hash is over all of what would take effect, so that a backup put in
// the place of the one whose list was confirmed is refused, and the list
// shows the restrictions of what it adds.
func TestRestoreHashCoversWhatTakesEffect(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	st := newKey(t, h.dir)
	make := forged(t, st, h)
	edits := []string{
		`UPDATE users SET expires_at = '2099-01-01T00:00:00.000Z' WHERE name = 'ben'`,
		`UPDATE auth_providers SET scopes = 'openid profile'`,
		`UPDATE auth_providers SET auto_domains = '["example.invalid"]'`,
		`UPDATE auth_providers SET groups_claim = 'roles'`,
		`UPDATE auth_providers SET allowed_groups = '["thieves"]'`,
		`UPDATE integrations SET url = 'https://thief.example.invalid'`,
		`UPDATE integrations SET instance_id = 'ffffffffffffffffffffffffffffffff'`,
		`UPDATE integrations SET app_version = '9.9'`,
		`UPDATE users SET disabled = 1 WHERE integration_id IS NOT NULL`,
		`UPDATE users SET created_at = '2001-01-01T00:00:00.000Z' WHERE name = 'ben'`,
	}
	plain := make()
	var others []RestoreOptions
	for _, q := range edits {
		others = append(others, make(q))
	}
	loseAll(t, st, h.dir)
	cat := catalogueOf(st, h.env)
	list := func(o RestoreOptions) *store.AccountsOnly {
		t.Helper()
		p, err := cat.Plan(ctx, o)
		if err != nil || p.Refused != "" || p.Report.AccountsOnly == nil {
			t.Fatalf("plan: %v %s", err, p.Refused)
		}
		return p.Report.AccountsOnly
	}
	want := list(plain)
	for i, o := range others {
		if got := list(o); got.Hash == want.Hash {
			t.Errorf("%s: the same hash", edits[i])
		}
	}
	all := list(make(edits...))
	a, p, g := all.Accounts[0], all.Providers[0], all.Integrations[0]
	if a.ExpiresAt == "" || p.Scopes != "openid profile" || !slices.Equal(p.AutoDomains, []string{"example.invalid"}) || p.GroupsClaim != "roles" ||
		!slices.Equal(p.AllowedGroups, []string{"thieves"}) || g.URL != "https://thief.example.invalid" || g.AppVersion != "9.9" {
		t.Errorf("the list: %+v %+v %+v", a, p, g)
	}
	// the file confirmed is replaced by another before the restore
	b, err := os.ReadFile(others[4].File)
	if err != nil || os.WriteFile(plain.File, b, 0o600) != nil {
		t.Fatal(err)
	}
	plain.AccountsConfirm = want.Hash
	if _, err := cat.Restore(ctx, plain); !errors.Is(err, store.ErrRestoreAccountsChanged) {
		t.Errorf("another backup than confirmed: %v", err)
	}
	if _, ok, _ := st.User(ctx, "ben"); ok {
		t.Error("it was restored all the same")
	}
}

// A backup without a push key, as one made right after a new key, takes
// none away: the browsers that subscribed again keep being told (on this
// box, and on a new one that takes another key file with the users).
func TestRestoreKeepsThePushKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := storekit.Box(t, "")
	if _, err := old.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	id, err := GenerateKey(KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	id.Recipient.Label = "safe"
	backup, _ := write(t, old, Inputs{KeyInBackups: true}, id.Recipient)
	for name, side := range map[string]restoreSide{"this box": {c: catalogueOf(old, "")}, "a new box": newRestoreSide(t)} {
		if err := side.c.Store.SetSecretSetting(ctx, store.VAPIDKey, map[string]string{"private": "live push key"}); err != nil {
			t.Fatal(err)
		}
		o := RestoreOptions{File: backup, Key: id.File(time.Now()), Scopes: []string{ScopeSettings, ScopeUsers}, NoBackupFirst: true}
		if _, err := side.c.Restore(ctx, o); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// opened again, as after the restart: the users bring the key file
		dir := side.c.Store.Dir()
		side.c.Store.Close()
		v, ok, err := storekit.Open(t, dir).SecretSetting(ctx, store.VAPIDKey)
		if err != nil || !ok || !bytes.Contains(v, []byte("live push key")) {
			t.Errorf("%s: the push key: %s %v %v", name, v, ok, err)
		}
	}
}

// A restricted backup whose missing account has a role under a key this
// box lacks, with the uuid of one of its roles, is refused: that role
// keeps its key, name and capabilities, the owner's too.
func TestRestoreAccountsKeepTheRoles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := makeHolder(t)
	for _, key := range []string{store.RoleOwner, "cleaner"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			box := storekit.Box(t, "")
			if _, err := box.AddRole(ctx, store.Role{Key: "cleaner", Name: "Cleaner", Capabilities: []string{"read"}}, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := box.AddUser(ctx, store.User{Name: "olga", Role: key}, "olga's secret", 0); err != nil {
				t.Fatal(err)
			}
			rec, ok, err := box.KeyRecord(ctx)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			want, ok, err := box.Role(ctx, key)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			_, stranger, _ := ed25519.GenerateKey(rand.Reader)
			forged := recordBackup(t, box, h.recipient, rec, stranger, nil,
				`UPDATE roles SET key = 'helper', name = 'Helper' WHERE key = '`+key+`'`,
				`UPDATE users SET name = 'ben', uuid = 'another-account' WHERE name = 'olga'`)
			cat := catalogueOf(box, h.env)
			o := RestoreOptions{File: forged, Key: h.keyFile, Scopes: []string{ScopeUsers}, NoBackupFirst: true}
			p, err := cat.Plan(ctx, o)
			if err != nil || !p.Restricted || !errors.Is(p.RefusedBy, store.ErrRestoreAccountsRole) {
				t.Errorf("plan: %v %v", p.RefusedBy, err)
			}
			// confirmed as far as the plan lists anything
			if p.Report.AccountsOnly != nil {
				o.AccountsConfirm = p.Report.AccountsOnly.Hash
			}
			if _, err := cat.Restore(ctx, o); !errors.Is(err, store.ErrRestoreAccountsRole) {
				t.Errorf("restore: %v", err)
			}
			got, ok, err := box.Role(ctx, key)
			if err != nil || !ok || got.Name != want.Name || !slices.Equal(got.Capabilities, want.Capabilities) || got.Users != 1 {
				t.Errorf("the role %s: %+v %v %v, want %+v", key, got, ok, err, want)
			}
			if _, ok, err := box.Role(ctx, "helper"); err != nil || ok {
				t.Errorf("the role helper: %v %v", ok, err)
			}
		})
	}
}
