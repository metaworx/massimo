// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// Migration 0204 adds the handover columns, additively (AP ServerTrust,
// Block 14): a binary for 202 opens the file, the down part takes it back
// to the schema of 203 with every row kept, and a session of before holds
// no handover and may be given one.
func TestSessionHandoverMigration(t *testing.T) {
	t.Parallel()
	const at = "2026-12-14T08:00:00.000Z"
	dir := additiveMigration(t, 203, 204, "0204_session_handover", func(ctx context.Context, db *sql.DB) {
		if _, err := db.ExecContext(ctx, `INSERT INTO users (uuid, name, password_hash, role_id, created_at, updated_at) VALUES ('u', 'anna', 'x', (SELECT id FROM roles WHERE key = 'operator'), ?, ?)`,
			at, at); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at) VALUES ('t', (SELECT id FROM users WHERE name = 'anna'), 'session', 'h', 'browser', ?)`, at); err != nil {
			t.Fatal(err)
		}
	}, nil, 202)
	s := open(t, dir)
	tok, ok, err := s.TokenByHash(t.Context(), "h")
	if err != nil || !ok {
		t.Fatalf("%+v %v %v", tok, ok, err)
	}
	if _, _, err := s.SetHandover(t.Context(), tok.ID); err != nil {
		t.Fatal(err)
	}
}

// handoverBox is a store with a user, a session of theirs that holds a
// handover token, and a clock.
type handoverBox struct {
	s       *Store
	user    User
	session Token
	// bearer and secret are the session's token and its handover token.
	bearer, secret string
	now            time.Time
}

func newHandoverBox(t *testing.T) *handoverBox {
	t.Helper()
	ctx := context.Background()
	b := &handoverBox{s: open(t, t.TempDir()), now: time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)}
	b.s.now = func() time.Time { return b.now }
	var err error
	if b.user, err = b.s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw-first-001", 0); err != nil {
		t.Fatal(err)
	}
	b.session, b.bearer, err = b.s.AddSession(ctx, b.user.ID, "laptop", b.now.Add(30*24*time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	if b.secret, _, err = b.s.SetHandover(ctx, b.session.ID); err != nil {
		t.Fatal(err)
	}
	return b
}

// exchange is ExchangeHandover as the server calls it, its user let in.
func (b *handoverBox) exchange(secret string) (HandedOver, error) {
	return b.s.ExchangeHandover(context.Background(), secret, b.now.Add(30*24*time.Hour),
		func(old string) string { return "from " + old }, func(User) error { return nil })
}

// held is the number of rows that hold a handover hash.
func (b *handoverBox) held(t *testing.T) int {
	t.Helper()
	var n int
	if err := b.s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM tokens WHERE handover_hash IS NOT NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestHandoverExchange(t *testing.T) {
	t.Parallel()
	b := newHandoverBox(t)
	ctx := t.Context()
	if _, _, err := b.s.AddPushSubscription(ctx, PushSubscription{UserID: b.user.ID, TokenID: b.session.ID, Endpoint: "https://push.example.invalid/one", P256dh: "k", Auth: "a"}); err != nil {
		t.Fatal(err)
	}
	// the store keeps the hash alone: the secret is in no column of the row
	rows, err := b.s.db.QueryContext(ctx, `SELECT * FROM tokens`)
	if err != nil {
		t.Fatal(err)
	}
	cols, _ := rows.Columns()
	for rows.Next() {
		v := make([]sql.NullString, len(cols))
		p := make([]any, len(cols))
		for i := range v {
			p[i] = &v[i]
		}
		if err := rows.Scan(p...); err != nil {
			t.Fatal(err)
		}
		for i := range v {
			if strings.Contains(v[i].String, b.secret) {
				t.Errorf("column %s holds the handover token", cols[i])
			}
		}
	}
	rows.Close()

	got, err := b.exchange(b.secret)
	if err != nil {
		t.Fatal(err)
	}
	if got.From.ID != b.session.ID || got.To.ID == got.From.ID || got.User.ID != b.user.ID || got.Secret == b.bearer {
		t.Fatalf("%+v", got)
	}
	// an ordinary session: the factor's mark, a label that says where it came from, its own end
	if !got.To.Factor || got.To.Label != "from laptop" || got.To.Kind != TokenSession || got.To.ParentID != 0 || !got.To.RevokeKept {
		t.Errorf("the new session %+v", got.To)
	}
	if _, ok, _ := b.s.TokenByHash(ctx, HashToken(b.bearer)); ok {
		t.Error("the old session lives on")
	}
	if _, ok, _ := b.s.TokenByHash(ctx, HashToken(got.Secret)); !ok {
		t.Error("the new session does not live")
	}
	if subs, err := b.s.PushSubscriptions(ctx, b.user.ID); err != nil || len(subs) != 0 {
		t.Errorf("the old session's push subscriptions: %v %v", subs, err)
	}
	// it gets no handover token of its own, and the used one is known as ended
	if _, _, err := b.s.SetHandover(ctx, got.To.ID); !errors.Is(err, ErrNoToken) {
		t.Errorf("a handover for a session handed over: %v", err)
	}
	if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
		t.Errorf("a second exchange: %v", err)
	}
	if b.held(t) != 1 {
		t.Error("the ended session holds no hash")
	}
}

// Of two exchanges at once one succeeds.
func TestHandoverExchangeOnce(t *testing.T) {
	t.Parallel()
	b := newHandoverBox(t)
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = b.exchange(b.secret)
		}()
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case !errors.Is(err, ErrHandoverEnded):
			t.Errorf("%v", err)
		}
	}
	if won != 1 {
		t.Errorf("%d exchanges succeeded", won)
	}
}

// What may hold a handover token, and what may be exchanged.
func TestHandoverRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("no session of a sign-in", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		key, _, err := b.s.AddToken(ctx, b.user.ID, TokenAPI, "script", time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		of, _, err := b.s.AddKeySession(ctx, key.ID, "script", b.now.Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		revoked, _, err := b.s.AddSession(ctx, b.user.ID, "gone", b.now.Add(time.Hour), false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.s.RevokeToken(ctx, revoked.ID); err != nil {
			t.Fatal(err)
		}
		for name, id := range map[string]int64{"an API key": key.ID, "a key's session": of.ID, "a revoked session": revoked.ID, "no token": 0} {
			if _, _, err := b.s.SetHandover(ctx, id); !errors.Is(err, ErrNoToken) {
				t.Errorf("%s: %v", name, err)
			}
		}
	})
	t.Run("a new one replaces the old", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		next, until, err := b.s.SetHandover(ctx, b.session.ID)
		if err != nil || !until.Equal(b.now.Add(HandoverLifetime)) {
			t.Fatal(until, err)
		}
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrNoHandover) {
			t.Errorf("the replaced one: %v", err)
		}
		if _, err := b.exchange(next); err != nil {
			t.Errorf("the new one: %v", err)
		}
	})
	t.Run("after four hours", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		b.now = b.now.Add(HandoverLifetime - time.Second)
		if _, err := b.exchange(b.secret); err != nil {
			t.Fatal(err)
		}
		b = newHandoverBox(t)
		b.now = b.now.Add(HandoverLifetime)
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
			t.Errorf("at its end: %v", err)
		}
		if _, ok, _ := b.s.TokenByHash(ctx, HashToken(b.bearer)); !ok {
			t.Error("the session ended with it")
		}
	})
	t.Run("the session ended", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		if _, err := b.s.RevokeToken(ctx, b.session.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
			t.Errorf("revoked: %v", err)
		}
		b = newHandoverBox(t)
		b.now = b.now.Add(31 * 24 * time.Hour)
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
			t.Errorf("past its end: %v", err)
		}
	})
	t.Run("the user may not sign in", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		refused := errors.New("refused")
		_, err := b.s.ExchangeHandover(ctx, b.secret, b.now.Add(time.Hour), func(s string) string { return s }, func(u User) error {
			if u.Name != "anna" {
				t.Errorf("checked %q", u.Name)
			}
			return refused
		})
		if !errors.Is(err, refused) {
			t.Fatal(err)
		}
		// nothing changed: the session lives and the token is still good
		if _, ok, _ := b.s.TokenByHash(ctx, HashToken(b.bearer)); !ok {
			t.Error("the session ended")
		}
		if _, err := b.exchange(b.secret); err != nil {
			t.Error(err)
		}
	})
	t.Run("an unknown token", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		for _, secret := range []string{"", "nothing", b.bearer, HashToken(b.secret)} {
			if _, err := b.exchange(secret); !errors.Is(err, ErrNoHandover) {
				t.Errorf("%v", err)
			}
		}
	})
}

// Every change of a password empties the user's handover tokens, by every
// path that writes a password; a rehash and the upgrade of a record at a
// sign-in change none, and another user's stay.
func TestHandoverEndsWithPassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const next = "pw-second-002"
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	record := func(t *testing.T, s *Store, password string) []byte {
		return newTestClient(t).register(s, "anna", password)
	}
	for name, c := range map[string]struct {
		do   func(t *testing.T, b *handoverBox)
		kept bool
	}{
		"a password set":     {do: func(t *testing.T, b *handoverBox) { must(t, b.s.SetPassword(ctx, "anna", next, b.user.ID)) }},
		"a password removed": {do: func(t *testing.T, b *handoverBox) { must(t, b.s.SetPassword(ctx, "anna", "", 0)) }},
		"a record set": {do: func(t *testing.T, b *handoverBox) {
			must(t, b.s.SetOpaqueRecord(ctx, "anna", record(t, b.s, next), OpaqueKSF, b.user.ID))
		}},
		"a password set on the command line": {do: func(t *testing.T, b *handoverBox) { must(t, b.s.SetPasswordOpaque(ctx, "anna", next, 0)) }},
		"a password chosen at a one-time code's sign-in": {do: func(t *testing.T, b *handoverBox) {
			// the code stands beside the password, as after a reset
			u, _, err := b.s.User(ctx, "anna")
			must(t, err)
			tx, err := b.s.db.BeginTx(ctx, nil)
			must(t, err)
			defer tx.Rollback()
			p, err := b.s.TypedPassword(ctx, next)
			must(t, err)
			must(t, b.s.writePassword(ctx, tx, u.ID, p, u.ID))
			must(t, tx.Commit())
		}},
		"a rename": {do: func(t *testing.T, b *handoverBox) {
			_, err := b.s.RenameUser(ctx, "anna", "annette", next, 0)
			must(t, err)
		}},
		"keys only": {do: func(t *testing.T, b *handoverBox) {
			_, err := b.s.SetKeyOnly(ctx, "anna", 0, nil)
			must(t, err)
		}},
		"a one-time code in the password's place": {do: func(t *testing.T, b *handoverBox) {
			_, _, err := b.s.GivePasswordCode(ctx, b.user.ID, 0)
			must(t, err)
		}},
		"a restore": {do: func(t *testing.T, b *handoverBox) {
			from := backupDir(t, b.s)
			rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from})
			if err != nil {
				t.Fatalf("%v %+v", err, rep)
			}
		}},
		"the upgrade of a record at a sign-in": {do: func(t *testing.T, b *handoverBox) {
			must(t, b.s.UpgradeOpaqueRecord(ctx, "anna", record(t, b.s, "pw-first-001"), OpaqueKSF, b.user.ID))
		}, kept: true},
		"a stale hash made again at a sign-in": {do: func(t *testing.T, b *handoverBox) {
			old, err := hashWith("pw-first-001", 1, argonMemory, argonThreads)
			must(t, err)
			_, err = b.s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE name = 'anna'`, old)
			must(t, err)
			must(t, b.s.CheckPassword(ctx, "anna", "pw-first-001"))
		}, kept: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newHandoverBox(t)
			other, err := b.s.AddUser(ctx, User{Name: "bob", Role: RoleViewer}, "bob's password", 0)
			must(t, err)
			theirs, _, err := b.s.AddSession(ctx, other.ID, "phone", b.now.Add(time.Hour), false)
			must(t, err)
			_, _, err = b.s.SetHandover(ctx, theirs.ID)
			must(t, err)
			c.do(t, b)
			var mine, their sql.NullString
			must(t, b.s.db.QueryRowContext(ctx, `SELECT handover_hash FROM tokens WHERE id = ?`, b.session.ID).Scan(&mine))
			must(t, b.s.db.QueryRowContext(ctx, `SELECT handover_hash FROM tokens WHERE id = ?`, theirs.ID).Scan(&their))
			if mine.Valid != c.kept {
				t.Errorf("the handover is kept: %v, want %v", mine.Valid, c.kept)
			}
			if name != "a restore" && !their.Valid {
				t.Error("another user's handover went with it")
			}
		})
	}
}

// A new key clears every password, and with them every handover token.
func TestNewKeyEndsHandovers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	s := openFresh(t, k.dir)
	if _, _, err := s.SetHandover(ctx, k.session.ID); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := newKeyAt(t, k.dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, k.dir)
	defer s.Close()
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM tokens WHERE handover_hash IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d handovers left, %v", n, err)
	}
}

// A discard ends the token of a session that lives, which stays; an ended
// session keeps its hash, and an unknown token is no error.
func TestHandoverDiscarded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("of a session that lives", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		if err := b.s.DiscardHandover(ctx, b.secret); err != nil {
			t.Fatal(err)
		}
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrNoHandover) {
			t.Errorf("discarded, then exchanged: %v", err)
		}
		if _, _, err := b.s.SetHandover(ctx, b.session.ID); err != nil {
			t.Errorf("the session: %v", err)
		}
		if err := b.s.DiscardHandover(ctx, "unknown"); err != nil {
			t.Errorf("an unknown one: %v", err)
		}
	})
	t.Run("of an exchanged one", func(t *testing.T) {
		t.Parallel()
		b := newHandoverBox(t)
		if _, err := b.exchange(b.secret); err != nil {
			t.Fatal(err)
		}
		if err := b.s.DiscardHandover(ctx, b.secret); err != nil {
			t.Fatal(err)
		}
		if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
			t.Errorf("tried again: %v", err)
		}
	})
}

// CheckHandover says what ExchangeHandover would, for the same token, and
// changes nothing: the token stays good and its session lives.
func TestHandoverCheck(t *testing.T) {
	t.Parallel()
	b := newHandoverBox(t)
	ctx := t.Context()
	check := func(secret string, let func(User) error) (Token, User, error) {
		return b.s.CheckHandover(ctx, secret, let)
	}
	in := func(User) error { return nil }
	for range 2 {
		from, u, err := check(b.secret, in)
		if err != nil || from.ID != b.session.ID || u.ID != b.user.ID {
			t.Fatalf("%+v %+v %v", from, u, err)
		}
	}
	if n := b.held(t); n != 1 {
		t.Fatalf("%d hashes held", n)
	}
	refused := errors.New("not let in")
	if _, _, err := check(b.secret, func(User) error { return refused }); !errors.Is(err, refused) {
		t.Errorf("a user not let in: %v", err)
	}
	if _, _, err := check("no-such-token", in); !errors.Is(err, ErrNoHandover) {
		t.Errorf("unknown: %v", err)
	}
	b.now = b.now.Add(HandoverLifetime)
	if _, _, err := check(b.secret, in); !errors.Is(err, ErrHandoverEnded) {
		t.Errorf("past its end: %v", err)
	}
	b.now = b.now.Add(-time.Minute)
	if _, err := b.exchange(b.secret); err != nil {
		t.Fatalf("still good: %v", err)
	}
	if _, _, err := check(b.secret, in); !errors.Is(err, ErrHandoverEnded) {
		t.Errorf("exchanged: %v", err)
	}
}
