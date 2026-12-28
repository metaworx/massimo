// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
)

// keyedStore is a store with what a new key touches: withUser's owner and
// provider secret, a user with a password record of version 1, one
// removed, a second factor, a one-time code, a session with a push
// subscription, an API key, a backup target's secret, the sealed push
// key, and opaque.key and node.key beside the key file.
type keyedStore struct {
	dir                      string
	key                      []byte // the key file's bytes
	olga, carl               User
	factor                   []byte
	session, api             Token
	sessionSecret, apiSecret string
}

// errStop is the crash a test puts into a new key.
var errStop = errors.New("stopped here")

func makeKeyed(t *testing.T) keyedStore {
	t.Helper()
	ctx := context.Background()
	k := keyedStore{dir: withUser(t), factor: []byte("12345678901234567890")}
	s := openFresh(t, k.dir)
	defer s.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var err error
	k.olga, _, err = s.User(ctx, "olga")
	must(err)
	_, err = s.AddUser(ctx, User{Name: "bob", Role: RoleViewer}, "bob's password", 0)
	must(err)
	_, err = s.AddUser(ctx, User{Name: "gina", Role: RoleViewer}, "gina's password", 0)
	must(err)
	must(s.DeleteUser(ctx, "gina", 0))
	k.carl, err = s.AddUser(ctx, User{Name: "carl", Role: RoleViewer}, "carl's password", 0)
	must(err)
	_, _, err = s.GivePasswordCode(ctx, k.carl.ID, 0)
	must(err)
	_, err = s.SetFactor(ctx, k.olga.ID, k.factor, 1)
	must(err)
	k.session, k.sessionSecret, err = s.AddSession(ctx, k.olga.ID, "browser", time.Now().Add(time.Hour), true)
	must(err)
	k.api, k.apiSecret, err = s.AddToken(ctx, k.olga.ID, TokenAPI, "script", time.Time{})
	must(err)
	_, _, err = s.AddPushSubscription(ctx, PushSubscription{UserID: k.olga.ID, TokenID: k.session.ID, Endpoint: "https://push.example.invalid/one", P256dh: "k", Auth: "a"})
	must(err)
	_, err = s.AddServerBackupTarget(ctx, ServerBackupTarget{Name: "NAS", Kind: "webdav", Config: map[string]string{"url": "https://nas.example.invalid/dav", "user": "massimo"},
		Secret: "target secret", Takes: "every"}, 0)
	must(err)
	must(s.SetSecretSetting(ctx, VAPIDKey, map[string]string{"private": "push secret"}))
	k.key = s.IdentityKeyBytes()
	// the signing key of a box that had one before the key file
	must(os.WriteFile(KeyPath(k.dir), []byte("an old node.key"), 0o600))
	return k
}

// newKeyAt opens the store alone and gives it a new key, stopping after
// the step named; "" stops nowhere.
func newKeyAt(t *testing.T, dir, stop string) (NewKeyReport, error) {
	t.Helper()
	s, err := OpenAlone(dir, Options{Version: "test", Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if stop != "" {
		s.newKeyStop = func(step string) error {
			if step == stop {
				return errStop
			}
			return nil
		}
	}
	return s.NewKey(context.Background())
}

func readKey(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ParseIdentityKey(b)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// checkNewKey checks a box whose new key is in place: the files, the
// sealed secrets, the passwords, sessions and codes, the record of the
// keys, the warning and the statement.
func checkNewKey(t *testing.T, k keyedStore) {
	t.Helper()
	ctx := context.Background()
	s := openFresh(t, k.dir)
	defer s.Close()
	fresh := readKey(t, IdentityKeyPath(k.dir))
	if bytes.Equal(fresh, k.key) {
		t.Fatal("the key file holds the old key")
	}
	if !bytes.Equal(readKey(t, IdentityKeyPath(k.dir)+retiredSuffix), k.key) {
		t.Error("identity.key.retired does not hold the old key")
	}
	if !bytes.Equal(readKey(t, OpaqueKeyPath(k.dir)), fresh) {
		t.Error("opaque.key does not hold the new key")
	}
	for _, gone := range []string{KeyPath(k.dir), filepath.Join(k.dir, newKeyFileName), IdentityKeyPath(k.dir) + retiredSuffix + "-2"} {
		if _, err := os.Stat(gone); err == nil {
			t.Errorf("%s is there", gone)
		}
	}
	if b, err := os.ReadFile(KeyPath(k.dir) + retiredSuffix); err != nil || string(b) != "an old node.key" {
		t.Errorf("node.key.retired: %q %v", b, err)
	}

	// the secrets open under the new key
	if p, ok, _ := s.Provider(ctx, "cloud"); !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		t.Errorf("the provider's secret: %+v", p)
	}
	if f, ok, err := s.Factor(ctx, k.olga.ID); err != nil || !ok || f.SecretLost || !bytes.Equal(f.Secret, k.factor) {
		t.Errorf("the factor: %v %v %+v", ok, err, f)
	}
	if ts, err := s.ServerBackupTargets(ctx); err != nil || len(ts) != 1 || ts[0].SecretLost || ts[0].Secret != "target secret" {
		t.Errorf("the target: %+v %v", ts, err)
	}
	// the push key is gone from its place and waits sealed, with the
	// subscriptions, for the server's one last notification
	if raw, ok, err := s.Setting(ctx, VAPIDKey); err != nil || ok {
		t.Errorf("the push key: %s %v %v", raw, ok, err)
	}
	if raw, ok, err := s.Setting(ctx, RetiredPushKey); err != nil || !ok || !strings.HasPrefix(string(raw), `"`+sealedPrefix) {
		t.Errorf("the retired push key: %.20s %v %v", raw, ok, err)
	}
	if raw, ok, err := s.SecretSetting(ctx, RetiredPushKey); err != nil || !ok || !strings.Contains(string(raw), "push secret") {
		t.Errorf("the retired push key does not open: %v %v", ok, err)
	}

	// no password record and no session left, the old sign-in refused
	count := func(query string, args ...any) (n int) {
		t.Helper()
		if err := s.db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM users WHERE password_hash <> '' OR opaque_record IS NOT NULL`); n != 0 {
		t.Errorf("%d password records left, a removed user's included", n)
	}
	if n := count(`SELECT count(*) FROM users WHERE name IN ('bob', 'olga') AND factor_begun = 1`); n != 2 {
		t.Errorf("a removed password recorded for %d of 2 users", n)
	}
	if signsIn(t, s, "olga", "olga's password") {
		t.Error("the old password signs in")
	}
	if err := s.CheckPassword(ctx, "bob", "bob's password"); err == nil {
		t.Error("a password of version 1 signs in")
	}
	if n := count(`SELECT count(*) FROM tokens WHERE kind = ? AND deleted_at IS NULL`, TokenSession); n != 0 {
		t.Errorf("%d sessions left", n)
	}
	if n := count(`SELECT count(*) FROM push_subscriptions`); n != 0 {
		t.Errorf("%d push subscriptions left", n)
	}
	if _, ok, err := s.TokenByHash(ctx, HashToken(k.apiSecret)); err != nil || !ok {
		t.Errorf("the API key is gone: %v %v", ok, err)
	}
	if n := count(`SELECT count(*) FROM setup_codes WHERE expires_at > ?`, s.nowText()); n != 0 {
		t.Errorf("%d one-time codes still count", n)
	}
	if ever, err := s.WayInEver(ctx); err != nil || !ever {
		t.Errorf("a server that had a way in: %v %v", ever, err)
	}

	// the former keys, the warning and the statement
	oldKeys, err := DeriveKeys(k.key)
	if err != nil {
		t.Fatal(err)
	}
	oldFP, _ := oldKeys.Fingerprints()
	newKeys, _ := DeriveKeys(fresh)
	newFP, _ := newKeys.Fingerprints()
	rec, ok, err := s.KeyRecord(ctx)
	if err != nil || !ok || rec.KeyFingerprints != newFP || !rec.replaced(oldFP) || rec.replaced(newFP) {
		t.Errorf("record %+v %v %v", rec, ok, err)
	}
	former := rec.FormerSigningKeys()
	listed := false
	for _, p := range former {
		listed = listed || p.Equal(oldKeys.SigningPublic())
	}
	if !listed {
		t.Error("the old signing key is not a former one")
	}
	if w, err := s.KeyWarning(ctx); err != nil || !w.Open || w.Occasion != OccasionNewKey || !w.Pending {
		t.Errorf("warning %+v %v", w, err)
	}
	if fp, ok, err := s.TakeNewKeyNotice(ctx); err != nil || !ok || fp != newFP {
		t.Errorf("the notice: %+v %v %v", fp, ok, err)
	}
	if _, ok, _ := s.TakeNewKeyNotice(ctx); ok {
		t.Error("the notice comes twice")
	}

	list, err := certs.Statements(k.dir)
	if err != nil || len(list) != 1 {
		t.Fatalf("statements %v %v", list, err)
	}
	oldDER, _ := oldKeys.CAPublicDER()
	newDER, _ := newKeys.CAPublicDER()
	day := list[0].Text[strings.LastIndexByte(list[0].Text, '\n')+1:]
	if want := certs.StatementText(certs.StatementCA, s.NodeID(), certs.KeyFingerprint(oldDER), newDER, day); list[0].Text != want {
		t.Errorf("statement %q, want %q", list[0].Text, want)
	}
	pub, err := x509.ParsePKIXPublicKey(oldDER)
	if err != nil {
		t.Fatal(err)
	}
	sig, _ := base64.StdEncoding.DecodeString(list[0].Signature)
	sum := sha256.Sum256([]byte(list[0].Text))
	if !ecdsa.VerifyASN1(pub.(*ecdsa.PublicKey), sum[:], sig) {
		t.Error("the statement does not verify with the old CA key")
	}
	if list[0].Key != base64.StdEncoding.EncodeToString(oldDER) || list[0].Certificate != "" {
		t.Errorf("statement's key %q certificate %q", list[0].Key, list[0].Certificate)
	}
	if b, ok := certs.StatementsOfNode(mustRead(t, certs.HandoverPath(k.dir)), s.NodeID()); !ok || len(b) == 0 {
		t.Error("a restore would not take the statement")
	}
}

// A new key seals every secret again, leaves no password record, no
// session and no code, keeps the API keys, retires the old key file,
// records the old keys as replaced, raises the warning and leads the
// apps over by a statement the old CA key signs.
func TestNewKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)

	s, err := OpenAlone(k.dir, Options{Version: "test", Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s.NewKeyPlan(ctx)
	s.Close()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Passwords, ",") != "bob,olga" || plan.Sessions != 1 || plan.Codes != 1 || plan.APIKeys != 1 || plan.Factors != 1 || plan.Secrets < 5 {
		t.Errorf("plan %+v", plan)
	}

	rep, err := newKeyAt(t, k.dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Lost != 0 || rep.Secrets != plan.Secrets || rep.Sessions != 1 || rep.Before == rep.After || rep.After == (KeyFingerprints{}) {
		t.Errorf("report %+v", rep)
	}
	checkNewKey(t, k)

	// the build before, which knows opaque.key alone, reads the secrets
	old := oldLogic(t, k.dir)
	if p, ok, _ := old.Provider(ctx, "cloud"); !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		t.Errorf("the old build's sealed secret: %+v", p)
	}
}

// A stop before the store changed leaves a box that starts with the old
// key, and takes the file written beside away; a stop after it is
// finished by the next start.
func TestNewKeyStopped(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"staged", "rows", "committed", "statement", "retired", "opaque", "node"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			k := makeKeyed(t)
			if _, err := newKeyAt(t, k.dir, step); !errors.Is(err, errStop) {
				t.Fatalf("new key: %v", err)
			}
			if _, err := os.Stat(filepath.Join(k.dir, newKeyFileName)); err != nil {
				t.Fatalf("no file beside after a stop: %v", err)
			}
			if step == "staged" || step == "rows" {
				s := openFresh(t, k.dir)
				defer s.Close()
				if !bytes.Equal(s.IdentityKeyBytes(), k.key) || s.NewKeyWasFinished() {
					t.Error("not the old key")
				}
				if _, err := os.Stat(filepath.Join(k.dir, newKeyFileName)); err == nil {
					t.Error("the new key that was never taken is still there")
				}
				if !signsIn(t, s, "olga", "olga's password") {
					t.Error("sign-in")
				}
				if p, ok, _ := s.Provider(context.Background(), "cloud"); !ok || p.SecretLost {
					t.Errorf("the sealed secret: %+v", p)
				}
				if list, err := certs.Statements(k.dir); err != nil || len(list) != 0 {
					t.Errorf("statements %v %v", list, err)
				}
				return
			}
			s := openFresh(t, k.dir)
			if !s.NewKeyWasFinished() {
				t.Error("the start did not finish the new key")
			}
			s.Close()
			checkNewKey(t, k)
		})
	}
}

// A command that finds an earlier one finished at its open makes no
// further key; a store that is not held alone takes none.
func TestNewKeyRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	s := openFresh(t, k.dir)
	if _, err := s.NewKey(ctx); err == nil {
		t.Error("a store that is not held alone takes a new key")
	}
	s.Close()
	if _, err := newKeyAt(t, k.dir, "committed"); !errors.Is(err, errStop) {
		t.Fatal(err)
	}
	if _, err := newKeyAt(t, k.dir, ""); !errors.Is(err, ErrNewKeyFinished) {
		t.Errorf("after an earlier one: %v", err)
	}
	checkNewKey(t, k)
}

// Each new key keeps the key before it in a file of its own and says
// which.
func TestNewKeyTwice(t *testing.T) {
	t.Parallel()
	k := makeKeyed(t)
	first, err := newKeyAt(t, k.dir, "")
	if err != nil {
		t.Fatal(err)
	}
	between := readKey(t, IdentityKeyPath(k.dir))
	second, err := newKeyAt(t, k.dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if first.Retired != IdentityKeyPath(k.dir)+retiredSuffix || second.Retired != IdentityKeyPath(k.dir)+retiredSuffix+"-2" {
		t.Fatalf("retired files %q and %q", first.Retired, second.Retired)
	}
	if !bytes.Equal(readKey(t, first.Retired), k.key) || !bytes.Equal(readKey(t, second.Retired), between) {
		t.Error("the retired files do not hold the keys before")
	}
}

// The push key and every subscription go with a new key; the server takes
// them once, for its last notification, and each user's browsers are kept
// by the digest of their address, with their labels, to subscribe again
// (the owner's decision of 2026-12-16, D48-A).
func TestNewKeyRetiresThePushKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	s := openFresh(t, k.dir)
	if _, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: k.olga.ID, TokenID: k.api.ID, Endpoint: "https://push.example.invalid/two", P256dh: "k2", Auth: "a2", Label: "desk"}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := newKeyAt(t, k.dir, ""); err != nil {
		t.Fatal(err)
	}
	// a second new key before any start keeps the first one's: the
	// subscriptions are bound to that key
	if _, err := newKeyAt(t, k.dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, k.dir)
	defer s.Close()
	want := []PushRenewal{{ID: PushRenewalID("https://push.example.invalid/two"), Label: "desk"}}
	got, err := s.PushRenewals(ctx, k.olga.ID)
	if err != nil || len(got) != 2 || got[1].ID != want[0].ID && got[0].ID != want[0].ID {
		t.Errorf("renewals: %+v %v", got, err)
	}
	if other, err := s.PushRenewals(ctx, k.carl.ID); err != nil || len(other) != 0 {
		t.Errorf("another user's renewals: %+v %v", other, err)
	}
	// another user takes none of them
	if err := s.RemovePushRenewal(ctx, k.carl.ID, want[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RemovePushRenewal(ctx, k.olga.ID, PushRenewalID("https://push.example.invalid/one")); err != nil {
		t.Fatal(err)
	}
	if got, err = s.PushRenewals(ctx, k.olga.ID); err != nil || !slices.Equal(got, want) {
		t.Errorf("after one is renewed: %+v %v", got, err)
	}

	r, ok, err := s.TakeRetiredPush(ctx)
	if err != nil || !ok || !strings.Contains(string(r.VAPID), "push secret") || len(r.Subscriptions) != 2 {
		t.Fatalf("taken: %+v %v %v", r, ok, err)
	}
	if _, ok, err := s.TakeRetiredPush(ctx); err != nil || ok {
		t.Errorf("taken twice: %v %v", ok, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM settings WHERE key = ?`, RetiredPushKey).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d rows of the retired key left: %v", n, err)
	}
}

// A renewal waiting from an earlier new key is another user's own: the
// same browser's address for two users keeps both.
func TestNewKeyKeepsEachUsersRenewal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	s := openFresh(t, k.dir)
	const endpoint = "https://push.example.invalid/one"
	if err := s.SetSetting(ctx, PushRenewalsKey, []pushRenewalKept{{PushRenewal: PushRenewal{ID: PushRenewalID(endpoint), Label: "carl's"}, User: k.carl.UUID}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: k.olga.ID, TokenID: k.api.ID, Endpoint: endpoint, P256dh: "k1", Auth: "a1", Label: "olga's"}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := newKeyAt(t, k.dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, k.dir)
	defer s.Close()
	for _, u := range []User{k.olga, k.carl} {
		got, err := s.PushRenewals(ctx, u.ID)
		if err != nil || !slices.ContainsFunc(got, func(r PushRenewal) bool { return r.ID == PushRenewalID(endpoint) }) {
			t.Errorf("%s: %+v %v", u.Name, got, err)
		}
	}
}
