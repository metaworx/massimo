// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// testSecret is a placeholder TOTP secret of 20 bytes.
var testSecret = []byte("placeholder-secret-0")

// withFactor adds the user name with a factor whose last step is step,
// and returns the user and its recovery codes.
func withFactor(t *testing.T, s *Store, name string, step int64) (User, []string) {
	t.Helper()
	ctx := context.Background()
	u, err := s.AddUser(ctx, User{Name: name, Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	codes, err := s.SetFactor(ctx, u.ID, testSecret, step)
	if err != nil {
		t.Fatal(err)
	}
	return u, codes
}

// factorOf is the uuid of the user's factor.
func factorOf(t *testing.T, s *Store, userID int64) string {
	t.Helper()
	f, ok, err := s.Factor(context.Background(), userID)
	if err != nil || !ok {
		t.Fatalf("factor: %v %v", ok, err)
	}
	return f.UUID
}

// useRecovery is UseRecovery of the user's factor, a test failure on an
// error.
func useRecovery(t *testing.T, s *Store, userID int64, code string) (bool, int) {
	t.Helper()
	ok, failures, err := s.UseRecovery(context.Background(), factorOf(t, s, userID), code)
	if err != nil {
		t.Fatal(err)
	}
	return ok, failures
}

// useStep is UseStep of the user's factor, a test failure on an error.
func useStep(t *testing.T, s *Store, userID, step int64) bool {
	t.Helper()
	ok, err := s.UseStep(context.Background(), factorOf(t, s, userID), step)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// failFactor counts n wrong codes and returns the count after the last.
func failFactor(t *testing.T, s *Store, userID int64, n int) (count int) {
	t.Helper()
	factor := factorOf(t, s, userID)
	for range n {
		var err error
		if count, err = s.FactorFailed(context.Background(), factor); err != nil {
			t.Fatal(err)
		}
	}
	return count
}

// failuresOf is the factor's count of wrong codes in a row.
func failuresOf(t *testing.T, s *Store, userID int64) int {
	t.Helper()
	f, ok, err := s.Factor(context.Background(), userID)
	if err != nil || !ok {
		t.Fatalf("factor: %v %v", ok, err)
	}
	return f.Failures
}

// A factor is set and read back: the user says it has one, the file holds
// its secret and the key of its recovery codes sealed and no code, and
// the ten codes are distinct. A user has one factor at most, an
// integration's user and a removed one none, and a secret too short is
// refused.
func TestSetFactor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	plain, err := s.AddUser(ctx, User{Name: "bob", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.Factor(ctx, plain.ID); ok || err != nil || plain.HasFactor {
		t.Fatalf("a new user has a factor: %v %v %v", ok, plain.HasFactor, err)
	}
	if _, err := s.SetFactor(ctx, plain.ID, []byte("short"), 0); err == nil {
		t.Fatal("a secret of 5 bytes taken")
	}
	anna, codes := withFactor(t, s, "anna", 7)
	f, ok, err := s.Factor(ctx, anna.ID)
	if err != nil || !ok || f.Kind != FactorTOTP || string(f.Secret) != string(testSecret) || f.SecretLost ||
		f.LastStep != 7 || f.Failures != 0 || f.CodesClosed() || f.UUID == "" || f.UserID != anna.ID || f.CreatedAt.IsZero() {
		t.Fatalf("factor %+v %v %v", f, ok, err)
	}
	if u, _, _ := s.User(ctx, "anna"); !u.HasFactor {
		t.Error("the user does not say it has a factor")
	}
	if u, _, _ := s.User(ctx, "bob"); u.HasFactor {
		t.Error("another user says it has one")
	}
	form := regexp.MustCompile(`^[a-z2-7]{5}-[a-z2-7]{5}$`)
	seen := map[string]bool{}
	for _, c := range codes {
		if !form.MatchString(c) {
			t.Errorf("a recovery code %q", c)
		}
		seen[c] = true
	}
	if len(codes) != RecoveryCodeCount || len(seen) != RecoveryCodeCount {
		t.Fatalf("%d codes, %d distinct, want %d", len(codes), len(seen), RecoveryCodeCount)
	}
	if n, err := s.RecoveryLeft(ctx, anna.ID); err != nil || n != 10 {
		t.Fatalf("left %d %v", n, err)
	}
	var secret, key string
	if err := s.db.QueryRowContext(ctx, `SELECT secret, recovery_key FROM user_factors WHERE user_id = ?`, anna.ID).Scan(&secret, &key); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{secret, key} {
		if !strings.HasPrefix(v, "v2:") || strings.Contains(v, "placeholder") {
			t.Errorf("not sealed in the file: %q", v)
		}
	}
	macs := rows(t, s, "recovery_codes WHERE length(mac) = 64")
	if macs != 10 {
		t.Errorf("%d MACs of SHA-256, want 10", macs)
	}
	for _, c := range codes {
		if n := rows(t, s, "recovery_codes WHERE mac LIKE '%"+strings.ReplaceAll(c, "-", "")+"%'"); n != 0 {
			t.Errorf("a code in the file")
		}
	}

	if _, err := s.SetFactor(ctx, anna.ID, testSecret, 0); !errors.Is(err, ErrHasFactor) {
		t.Errorf("a second factor: %v", err)
	}
	if n := rows(t, s, "recovery_codes"); n != 10 {
		t.Errorf("%d codes after the refusal", n)
	}
	integrationOnly(t, s)
	var integrationUser int64
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE integration_id IS NOT NULL LIMIT 1`).Scan(&integrationUser); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetFactor(ctx, integrationUser, testSecret, 0); !errors.Is(err, ErrIntegrationUser) {
		t.Errorf("an integration's user: %v", err)
	}
	if err := s.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{plain.ID, 9999} {
		if _, err := s.SetFactor(ctx, id, testSecret, 0); !errors.Is(err, ErrNoUser) {
			t.Errorf("no user %d: %v", id, err)
		}
	}
}

// The secret and the key of the recovery codes are sealed under
// opaque.key with the row's uuid: under another opaque.key, or in another
// user's row, the secret is lost, and no recovery code is judged, nor
// counted as wrong; with the key found again both are good.
func TestFactorSealed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	s := open(t, dir)
	anna, codes := withFactor(t, s, "anna", 0)
	s.Close()
	opq := anotherKey(t, dir)
	s = open(t, dir)
	f, ok, err := s.Factor(ctx, anna.ID)
	if err != nil || !ok || !f.SecretLost || f.Secret != nil {
		t.Fatalf("under another opaque.key: %+v %v %v", f, ok, err)
	}
	if ok, _, err := s.UseRecovery(ctx, f.UUID, codes[0]); ok || !errors.Is(err, ErrFactorLost) {
		t.Fatalf("a recovery code under another opaque.key: %v %v", ok, err)
	}
	if _, err := s.RenewRecovery(ctx, anna.ID); !errors.Is(err, ErrFactorLost) {
		t.Fatalf("new codes under another opaque.key: %v", err)
	}
	if n := failuresOf(t, s, anna.ID); n != 0 {
		t.Errorf("%d wrong codes counted", n)
	}
	s.Close()
	setKey(t, dir, opq)
	dropRecord(t, dir) // the record names the other key
	s = open(t, dir)
	if ok, _ := useRecovery(t, s, anna.ID, codes[0]); !ok {
		t.Fatal("a recovery code with the key found again")
	}

	// A secret copied into another user's row does not open there, and
	// one written plain is not taken.
	bob, _ := withFactor(t, s, "bob", 0)
	if _, err := s.db.ExecContext(ctx, `UPDATE user_factors SET secret = (SELECT secret FROM user_factors WHERE user_id = ?) WHERE user_id = ?`, anna.ID, bob.ID); err != nil {
		t.Fatal(err)
	}
	if f, _, _ := s.Factor(ctx, bob.ID); !f.SecretLost || f.Secret != nil {
		t.Errorf("a copied box: %+v", f)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE user_factors SET secret = 'placeholder-planted-00' WHERE user_id = ?`, bob.ID); err != nil {
		t.Fatal(err)
	}
	if f, _, _ := s.Factor(ctx, bob.ID); !f.SecretLost || f.Secret != nil {
		t.Errorf("a plain secret: %+v", f)
	}
}

// A step is used once, and only one above the last used: the one of the
// enrolment's code and older ones are refused, also after a restart.
func TestUseStep(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := open(t, dir)
	anna, _ := withFactor(t, s, "anna", 100)
	for _, c := range []struct {
		step int64
		want bool
	}{{100, false}, {99, false}, {101, true}, {101, false}, {100, false}, {103, true}, {102, false}} {
		if got := useStep(t, s, anna.ID, c.step); got != c.want {
			t.Errorf("step %d: %v, want %v", c.step, got, c.want)
		}
	}
	s.Close()
	s = open(t, dir)
	if useStep(t, s, anna.ID, 103) {
		t.Error("a step taken again after a restart")
	}
	if ok, err := s.UseStep(context.Background(), "no-such-factor", 200); ok || !errors.Is(err, ErrNoFactor) {
		t.Errorf("no factor: %v %v", ok, err)
	}
}

// atOnce runs f n times at once and counts the runs that reported true.
func atOnce(n int, f func() bool) int {
	var wg sync.WaitGroup
	var took atomic.Int32
	for range n {
		wg.Go(func() {
			if f() {
				took.Add(1)
			}
		})
	}
	wg.Wait()
	return int(took.Load())
}

// Of many requests with one code at once, one alone passes: a step and a
// recovery code each.
func TestFactorOnceAtOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, codes := withFactor(t, s, "anna", 0)
	factor := factorOf(t, s, anna.ID)
	if n := atOnce(16, func() bool { ok, err := s.UseStep(ctx, factor, 5); return ok && err == nil }); n != 1 {
		t.Errorf("a step passed %d times", n)
	}
	if n := atOnce(16, func() bool { ok, _, err := s.UseRecovery(ctx, factor, codes[0]); return ok && err == nil }); n != 1 {
		t.Errorf("a recovery code passed %d times", n)
	}
	if n, _ := s.RecoveryLeft(ctx, anna.ID); n != 9 {
		t.Errorf("%d codes left, want 9", n)
	}
}

// Ten recovery codes, each good once, however it is typed; a wrong one,
// a used one and another user's are counted; renewed codes replace the
// old.
func TestRecoveryCodes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, codes := withFactor(t, s, "anna", 0)
	_, bobs := withFactor(t, s, "bob", 0)
	for i, c := range codes {
		typed := c
		if i%2 == 1 {
			typed = "  " + strings.ToUpper(strings.ReplaceAll(c, "-", " ")) + " "
		}
		if ok, n := useRecovery(t, s, anna.ID, typed); !ok || n != 0 {
			t.Fatalf("code %d: %v, %d failures", i, ok, n)
		}
		if left, _ := s.RecoveryLeft(ctx, anna.ID); left != 9-i {
			t.Fatalf("%d left after code %d", left, i)
		}
	}
	for i, c := range []string{codes[0], bobs[0], "aaaaa-aaaaa", "", "123456"} {
		if ok, n := useRecovery(t, s, anna.ID, c); ok || n != i+1 {
			t.Errorf("%q: %v, %d failures, want %d", c, ok, n, i+1)
		}
	}
	fresh, err := s.RenewRecovery(ctx, anna.ID)
	if err != nil || len(fresh) != 10 {
		t.Fatalf("renew: %v %v", fresh, err)
	}
	if n, _ := s.RecoveryLeft(ctx, anna.ID); n != 10 {
		t.Errorf("%d left after the renewal", n)
	}
	if ok, _ := useRecovery(t, s, anna.ID, fresh[3]); !ok {
		t.Error("a new code refused")
	}
	again, err := s.RenewRecovery(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := useRecovery(t, s, anna.ID, fresh[4]); ok {
		t.Error("an unused code of before the renewal taken")
	}
	if ok, _ := useRecovery(t, s, anna.ID, again[4]); !ok {
		t.Error("a code of the second renewal refused")
	}
	if n, _ := s.RecoveryLeft(ctx, anna.ID+1); n != 10 {
		t.Errorf("bob's codes %d", n)
	}
	if _, err := s.RenewRecovery(ctx, 9999); !errors.Is(err, ErrNoFactor) {
		t.Errorf("renew, no factor: %v", err)
	}
	if ok, _, err := s.UseRecovery(ctx, "no-such-factor", codes[0]); ok || !errors.Is(err, ErrNoFactor) {
		t.Errorf("use, no factor: %v %v", ok, err)
	}
}

// The thirtieth wrong code in a row closes the factor to codes (AP
// SecondFactor, D75-C): it takes a recovery code alone, and a right one
// opens it again; a right code before the thirtieth starts the count anew.
func TestFactorClosed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, codes := withFactor(t, s, "anna", 0)
	if n := failFactor(t, s, anna.ID, FactorMaxFailures-1); n != 29 {
		t.Fatalf("count %d", n)
	}
	if !useStep(t, s, anna.ID, 1) || failuresOf(t, s, anna.ID) != 0 {
		t.Fatal("a right code after 29 wrong ones")
	}
	failFactor(t, s, anna.ID, FactorMaxFailures-1)
	// the thirtieth, a wrong recovery code
	if ok, n := useRecovery(t, s, anna.ID, "aaaaa-aaaaa"); ok || n != 30 {
		t.Fatalf("the thirtieth: %v %d", ok, n)
	}
	if f, _, _ := s.Factor(ctx, anna.ID); !f.CodesClosed() {
		t.Fatalf("not closed: %+v", f)
	}
	if useStep(t, s, anna.ID, 2) {
		t.Error("a code taken by a closed factor")
	}
	if n := failFactor(t, s, anna.ID, 1); n != 31 {
		t.Errorf("count %d", n)
	}
	if ok, n := useRecovery(t, s, anna.ID, codes[0]); !ok || n != 0 {
		t.Fatalf("a recovery code at a closed factor: %v %d", ok, n)
	}
	if !useStep(t, s, anna.ID, 2) {
		t.Error("a code refused after the recovery code")
	}
	if _, err := s.FactorFailed(ctx, "no-such-factor"); !errors.Is(err, ErrNoFactor) {
		t.Errorf("no factor: %v", err)
	}
}

// A factor reset and set again between a caller's read and its call is
// another one: what was read of the old takes no step and no recovery
// code of the new one, and counts no wrong code against it.
func TestFactorReplaced(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, _ := withFactor(t, s, "anna", 0)
	old := factorOf(t, s, anna.ID)
	if err := s.DropFactor(ctx, anna.ID, false); err != nil {
		t.Fatal(err)
	}
	codes, err := s.SetFactor(ctx, anna.ID, testSecret, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := s.UseStep(ctx, old, 5); ok || !errors.Is(err, ErrNoFactor) {
		t.Errorf("a step of the old secret: %v %v", ok, err)
	}
	if _, err := s.FactorFailed(ctx, old); !errors.Is(err, ErrNoFactor) {
		t.Errorf("a wrong code of the old factor: %v", err)
	}
	for _, c := range []string{codes[0], "aaaaa-aaaaa"} {
		if ok, _, err := s.UseRecovery(ctx, old, c); ok || !errors.Is(err, ErrNoFactor) {
			t.Errorf("a recovery code at the old factor: %v %v", ok, err)
		}
	}
	f, _, err := s.Factor(ctx, anna.ID)
	if err != nil || f.LastStep != 0 || f.Failures != 0 {
		t.Errorf("the new factor %+v %v", f, err)
	}
	if ok, _ := useRecovery(t, s, anna.ID, codes[0]); !ok {
		t.Error("the new factor's code")
	}
}

// A factor dropped takes its recovery codes, and the user's sessions
// where asked, the keys staying; a user removed takes its factor.
func TestDropFactor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	anna, _ := withFactor(t, s, "anna", 0)
	bob, _ := withFactor(t, s, "bob", 0)
	_, session, _ := s.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), true)
	_, key, _ := s.AddToken(ctx, anna.ID, TokenAPI, "key", time.Time{})
	_, bobs, _ := s.AddSession(ctx, bob.ID, "browser", time.Now().Add(time.Hour), true)
	live := func(secret string) bool {
		_, ok, err := s.TokenByHash(ctx, HashToken(secret))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if err := s.DropFactor(ctx, anna.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Factor(ctx, anna.ID); ok || !live(session) || !live(key) {
		t.Fatal("dropped without the sessions")
	}
	// the sessions that stay have given no factor any more; a key keeps
	// its mark (D84-A)
	if mustToken(t, s, session).Factor {
		t.Error("a session after its user's own turn-off is still marked")
	}
	if !mustToken(t, s, bobs).Factor {
		t.Error("another user's session lost its mark")
	}
	if n := rows(t, s, "recovery_codes"); n != 10 {
		t.Errorf("%d recovery codes left, want bob's 10", n)
	}
	if err := s.DropFactor(ctx, anna.ID, true); !errors.Is(err, ErrNoFactor) || !live(session) {
		t.Errorf("dropped twice: %v", err)
	}
	if _, err := s.SetFactor(ctx, anna.ID, testSecret, 0); err != nil {
		t.Fatalf("set again: %v", err)
	}
	if err := s.DropFactor(ctx, anna.ID, true); err != nil {
		t.Fatal(err)
	}
	if live(session) || !live(key) || !live(bobs) {
		t.Errorf("session %v, key %v, bob's %v", live(session), live(key), live(bobs))
	}
	if err := s.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	if n, m := rows(t, s, "user_factors"), rows(t, s, "recovery_codes"); n != 0 || m != 0 {
		t.Errorf("after bob went: %d factors, %d codes", n, m)
	}
}

// userRow is a new operator without a password, written as a row in plain
// SQL: AddUser writes and reads the users' columns of the newest
// migration, which a file at an earlier version has not got.
func userRow(t *testing.T, s *Store, name string) User {
	t.Helper()
	now := s.nowText()
	res, err := s.db.ExecContext(t.Context(), `INSERT INTO users (uuid, name, role_id, created_at, updated_at, origin) VALUES (?, ?, (SELECT id FROM roles WHERE key = ? AND deleted_at IS NULL), ?, ?, ?)`,
		newUUID(), name, RoleOperator, now, now, s.nodeID)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return User{ID: id, Name: name, Role: RoleOperator}
}

// withFactorRow is userRow with a factor's row as a store before 0202
// has it, written past SetFactor, which names a column of 0202.
func withFactorRow(t *testing.T, s *Store, name string) User {
	t.Helper()
	u := userRow(t, s, name)
	if _, err := s.db.ExecContext(t.Context(), `INSERT INTO user_factors (uuid, user_id, kind, secret, recovery_key, last_step, created_at, origin) VALUES (?, ?, ?, 'x', 'x', 0, ?, ?)`,
		newUUID(), u.ID, FactorTOTP, s.nowText(), s.nodeID); err != nil {
		t.Fatal(err)
	}
	return u
}

// Migration 0201 raises min_reader (AP SecondFactor, D74-A): the file is
// copied first, a binary for 200 refuses it, and the down part takes it
// back to the schema of 200, the factors gone with it.
func TestSecondFactorMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at200 := t.TempDir()
	migrateOnly(t, at200, migrationsUpTo(t, 200), clock)
	dir := copyStore(t, at200)
	up := Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 201)}
	s, err := Open(dir, up)
	if err != nil {
		t.Fatal(err)
	}
	if v, mr := s.SchemaVersion(); v != 201 || mr != 201 {
		t.Fatalf("schema %d min_reader %d", v, mr)
	}
	if _, err := os.Stat(Path(dir) + ".before-201"); err != nil {
		t.Fatalf("no copy before 0201: %v", err)
	}
	anna := withFactorRow(t, s, "anna")
	if _, _, err := s.AddSession(ctx, anna.ID, "browser", clock().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE roles SET second_factor = 1 WHERE key = 'operator'`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	old := Options{Logger: quiet(), migrations: migrationsUpTo(t, 200), readerVersion: 200}
	if _, err := Open(dir, old); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "store downgrade -to 200") {
		t.Fatalf("a binary for 200: %v", err)
	}
	d, err := Downgrade(dir, 200, up)
	if err != nil || d.To != 200 {
		t.Fatalf("downgrade %+v %v", d, err)
	}
	if want, got := fileSchema(t, rawDB(t, at200)), fileSchema(t, rawDB(t, dir)); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("after the down part:\n%v\nwant the schema of 200:\n%v", got, want)
	}
	if n := tableRows(t, rawDB(t, dir)); n["users"] != 1 || n["tokens"] != 1 {
		t.Errorf("rows after the down part: %v", n)
	}
}

// Migration 0202 puts the marked capabilities in place of a role's flag
// (AP SecondFactor v1.12, Block 13): a session a build of 201 marked for a
// user without a factor, or for one with a provider's account, loses the
// mark; who has a factor is recorded as begun; and the down part asks no
// less than 202 did.
func TestSecondFactorMarksMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at201 := t.TempDir()
	migrateOnly(t, at201, migrationsUpTo(t, 201), clock)
	dir := copyStore(t, at201)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 201)})
	if err != nil {
		t.Fatal(err)
	}
	anna := withFactorRow(t, s, "anna")
	bert := userRow(t, s, "bert")
	carl := withFactorRow(t, s, "carl")
	// a provider's row as a store before 0309 has it, written past AddProvider, which names a column of 0309
	res, err := s.db.ExecContext(ctx, `INSERT INTO auth_providers (uuid, key, issuer, client_id, enabled, created_at, updated_at, origin) VALUES (?, 'cloud', 'https://cloud.example.com', 'massimo', 1, ?, ?, ?)`,
		newUUID(), s.nowText(), s.nowText(), s.nodeID)
	if err != nil {
		t.Fatal(err)
	}
	providerID, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LinkIdentity(ctx, carl.ID, providerID, "sub-carl", IdentityDetails{}); err != nil {
		t.Fatal(err)
	}
	end := clock().Add(time.Hour)
	_, annas, _ := s.AddSession(ctx, anna.ID, "browser", end, true)
	_, berts, _ := s.AddSession(ctx, bert.ID, "provider", end, true)
	_, carls, _ := s.AddSession(ctx, carl.ID, "provider", end, true)
	_, bertsKey, err := s.AddKey(ctx, bert.ID, KeyOptions{Label: "key", Factor: true})
	if err != nil {
		t.Fatal(err)
	}
	s.Close()

	up := Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 202)}
	if s, err = Open(dir, up); err != nil {
		t.Fatal(err)
	}
	if v, mr := s.SchemaVersion(); v != 202 || mr != 202 {
		t.Fatalf("schema %d min_reader %d", v, mr)
	}
	for what, c := range map[string]struct {
		secret string
		marked bool
	}{
		"a session of a user with a factor":          {annas, true},
		"a session of one without":                   {berts, false},
		"a session of one with a provider's account": {carls, false},
		"a key": {bertsKey, true},
	} {
		if got := mustToken(t, s, c.secret).Factor; got != c.marked {
			t.Errorf("%s after 0202: marked %v, want %v", what, got, c.marked)
		}
	}
	for name, want := range map[string]int{"anna": 1, "bert": 0, "carl": 1} {
		var got int
		if err := s.db.QueryRowContext(ctx, `SELECT factor_begun FROM users WHERE name = ?`, name).Scan(&got); err != nil || got != want {
			t.Errorf("%s: factor_begun %d %v, want %d", name, got, err, want)
		}
	}
	// and a factor stored from now on records it
	if _, err := s.SetFactor(ctx, bert.ID, testSecret, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DropFactor(ctx, bert.ID, false); err != nil {
		t.Fatal(err)
	}
	var begun int
	if err := s.db.QueryRowContext(ctx, `SELECT factor_begun FROM users WHERE id = ?`, bert.ID).Scan(&begun); err != nil || begun != 1 {
		t.Errorf("a factor set and dropped: factor_begun %d %v", begun, err)
	}
	for key, caps := range map[string][]string{"updater": {"read", "update"}, "booter": {"reboot"}, "saver": {"backup.server"}, "plain": {"read"}} {
		// by SQL: the file is at schema 202, which AddRole's columns (0305's
		// guest flag) are not
		now := formatTime(clock())
		res, err := s.db.ExecContext(ctx, `INSERT INTO roles (uuid, key, builtin, created_at, updated_at, origin) VALUES (?, ?, 0, ?, ?, '')`, newUUID(), key, now, now)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		for _, c := range caps {
			if _, err := s.db.ExecContext(ctx, `INSERT INTO role_capabilities (role_id, capability) VALUES (?, ?)`, id, c); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, c := range []string{"restart", "backup.retry"} {
		if err := s.SetCapabilitySecondFactor(ctx, c, true, 0); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()

	old := Options{Logger: quiet(), migrations: migrationsUpTo(t, 201), readerVersion: 201}
	if _, err := Open(dir, old); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "store downgrade -to 201") {
		t.Fatalf("a binary for 201: %v", err)
	}
	if d, err := Downgrade(dir, 201, up); err != nil || d.To != 201 {
		t.Fatalf("downgrade %+v %v", d, err)
	}
	if want, got := fileSchema(t, rawDB(t, at201)), fileSchema(t, rawDB(t, dir)); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("after the down part:\n%v\nwant the schema of 201:\n%v", got, want)
	}
	db := rawDB(t, dir)
	required := func(key string) (v int) {
		t.Helper()
		if err := db.QueryRow(`SELECT second_factor FROM roles WHERE key = ?`, key).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	// manager and updater hold restart or what includes it; the
	// integration's role holds it too and never requires one
	for key, want := range map[string]int{RoleOwner: 1, "updater": 1, "booter": 1, "saver": 1, "plain": 0, RoleViewer: 0, RoleIntegration: 0} {
		if got := required(key); got != want {
			t.Errorf("%s after the down part: %d, want %d", key, got, want)
		}
	}
}
