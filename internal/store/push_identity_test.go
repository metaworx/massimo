// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The users of an integration in the tests of a push subscription made
// through it: haLinked is linked to anna, haOther too or not, as the
// test says.
const (
	haLinked = "aaaaaaaa11112222333344445555aaaa"
	haOther  = "bbbbbbbb11112222333344445555bbbb"
	// pushIntegration is the uuid of the integration of pushRowsSQL.
	pushIntegration = "01a1e000-0000-7000-8000-0000000000c0"
)

// endpoint is a push service's URL of the tests, by its last segment.
func endpoint(name string) string { return "https://push.example.net/" + name }

// pushRowsSQL writes into db, in the plain SQL of a schema since 0024
// (an integration's users under users.integration_id), a store with an
// integration and four push subscriptions, as a binary of that schema
// writes them, without the columns of 0104: anna, a manager, and her own
// key "anna", with her own subscription "own"; the integration, its own
// user and system user, its key "casa", and its own subscription
// "integration"; its users haLinked, linked to anna, and haOther, not
// linked, each with its identity, and a subscription made through the
// integration for each, "linked" (anna's) and "unlinked" (haOther's own
// user's).
func pushRowsSQL(t *testing.T, ctx context.Context, db *sql.DB, at string) {
	t.Helper()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'anna', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleManager)
	exec(`INSERT INTO integrations (uuid, kind, name, instance_id, max_caps, state, created_at, updated_at)
		VALUES (?, 'homeassistant', 'Casa Esempio', ?, '["read","preferences"]', 'active', ?, ?)`, pushIntegration, instanceA, at, at)
	for _, sub := range []string{"", "system", haLinked, haOther} {
		exec(`INSERT INTO users (uuid, name, role_id, integration_id, created_at, updated_at)
			SELECT ?, ?, r.id, g.id, ?, ? FROM roles r, integrations g WHERE r.key = ? AND g.uuid = ?`,
			newUUID(), integrationUserName(pushIntegration, sub), at, at, RoleIntegration, pushIntegration)
	}
	for _, sub := range []string{"system", haLinked, haOther} {
		acts := integrationUserName(pushIntegration, sub)
		if sub == haLinked {
			acts = "anna"
		}
		exec(`INSERT INTO user_identities (uuid, effective_user_id, integration_id, subject, real_user_id, created_at, updated_at)
			SELECT ?, a.id, g.id, ?, o.id, ?, ? FROM users a, users o, integrations g WHERE a.name = ? AND o.name = ? AND g.uuid = ?`,
			newUUID(), sub, at, at, acts, integrationUserName(pushIntegration, sub), pushIntegration)
	}
	for label, user := range map[string]string{"anna": "anna", "casa": integrationUserName(pushIntegration, "")} {
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at) SELECT ?, id, 'api', ?, ?, ? FROM users WHERE name = ?`,
			newUUID(), HashToken("placeholder-"+label), label, at, user)
	}
	for _, r := range []struct{ name, user, key string }{
		{"own", "anna", "anna"},
		{"integration", integrationUserName(pushIntegration, ""), "casa"},
		{"linked", "anna", "casa"},
		{"unlinked", integrationUserName(pushIntegration, haOther), "casa"},
	} {
		exec(`INSERT INTO push_subscriptions (uuid, user_id, token_id, endpoint, p256dh, auth, created_at)
			SELECT ?, u.id, t.id, ?, 'k', 'a', ? FROM users u, tokens t WHERE u.name = ? AND t.label = ?`, newUUID(), endpoint(r.name), at, r.user, r.key)
	}
}

// pushRows are the subscriptions of db by their endpoints' last segment,
// each with the identity and the installation id it stores.
func pushRows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT endpoint, coalesce(identity_id, 0), instance_id FROM push_subscriptions ORDER BY endpoint`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e, instance string
		var id int64
		if err := rows.Scan(&e, &id, &instance); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s %d %q", strings.TrimPrefix(e, endpoint("")), id, instance))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Migration 0104 removes the subscriptions of before it that were made
// through an integration for one of its users, a row whose user is not
// its key's user, which name no identity (AP IntegrationLeftovers, D1-A),
// and keeps a user's own and the integration's own, naming none: over a
// file at 103, and over the store the newest release left, as its own
// schema holds an integration's users, migrated by every migration since.
func TestPushIdentityMigrationRemovesTheRowsOfBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	want := []string{`integration 0 ""`, `own 0 ""`}
	t.Run("at 103", func(t *testing.T) {
		t.Parallel()
		clock := fixedClock()
		dir := t.TempDir()
		migrateOnly(t, dir, migrationsUpTo(t, 103), clock)
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
		if err != nil {
			t.Fatal(err)
		}
		pushRowsSQL(t, ctx, db, formatTime(clock()))
		if got := pushRows0(t, db); len(got) != 4 {
			t.Fatalf("the rows at 103: %v", got)
		}
		db.Close()
		migrateOnly(t, dir, migrationsUpTo(t, 104), clock)
		if got := pushRows(t, rawDB(t, dir)); !slices.Equal(got, want) {
			t.Fatalf("after 0104: %v, want %v", got, want)
		}
	})
	t.Run("v0.16.0-alpha.1", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if _, version := loadDump(t, filepath.Join("testdata", "releases", "v0.16.0-alpha.1.sql"), Path(dir)); version != 21 {
			t.Fatalf("the release's store is at %d, want 21", version)
		}
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
		if err != nil {
			t.Fatal(err)
		}
		// As the release keeps an integration: its key and users in the
		// integration's row, an identity's own user in own_user_id, the
		// users named by the integration's key; anna and her key
		// "fixture" are the release's own.
		const at = "2026-11-15T18:55:00.000Z"
		q := []string{
			`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at) SELECT 'u-own', 'casa-esempio', 'Casa Esempio', id, '` + at + `', '` + at + `' FROM roles WHERE key = 'integration'`,
			`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at) SELECT 'u-sys', 'casa-esempio.system', 'system', id, '` + at + `', '` + at + `' FROM roles WHERE key = 'integration'`,
			`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at) SELECT 'u-linked', 'casa-esempio.aaaaaaaa', 'Anna', id, '` + at + `', '` + at + `' FROM roles WHERE key = 'integration'`,
			`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at) SELECT 'u-other', 'casa-esempio.bbbbbbbb', 'Bruno', id, '` + at + `', '` + at + `' FROM roles WHERE key = 'integration'`,
			`INSERT INTO integrations (uuid, kind, key, name, instance_id, max_caps, user_id, system_user_id, state, created_at, updated_at)
				SELECT '` + pushIntegration + `', 'homeassistant', 'casa-esempio', 'Casa Esempio', '` + instanceA + `', '["read","preferences"]',
				(SELECT id FROM users WHERE uuid = 'u-own'), (SELECT id FROM users WHERE uuid = 'u-sys'), 'active', '` + at + `', '` + at + `'`,
			`INSERT INTO user_identities (uuid, user_id, integration_id, subject, name, own_user_id, created_at, bound_at)
				SELECT 'i-sys', u.id, g.id, 'system', 'system', u.id, '` + at + `', '` + at + `' FROM users u, integrations g WHERE u.uuid = 'u-sys' AND g.key = 'casa-esempio'`,
			`INSERT INTO user_identities (uuid, user_id, integration_id, subject, name, own_user_id, last_level, created_at, bound_at)
				SELECT 'i-linked', a.id, g.id, '` + haLinked + `', 'Anna', o.id, 'view', '` + at + `', '` + at + `'
				FROM users a, users o, integrations g WHERE a.name = 'anna' AND o.uuid = 'u-linked' AND g.key = 'casa-esempio'`,
			`INSERT INTO user_identities (uuid, user_id, integration_id, subject, name, own_user_id, last_level, created_at, bound_at)
				SELECT 'i-other', o.id, g.id, '` + haOther + `', 'Bruno', o.id, 'view', '` + at + `', '` + at + `' FROM users o, integrations g WHERE o.uuid = 'u-other' AND g.key = 'casa-esempio'`,
			`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at) SELECT 't-casa', id, 'api', '` + HashToken("placeholder-casa") + `', 'casa', '` + at + `' FROM users WHERE uuid = 'u-own'`,
		}
		for _, r := range []struct{ name, user, key string }{
			{"own", "anna", "fixture"},
			{"integration", "casa-esempio", "casa"},
			{"linked", "anna", "casa"},
			{"unlinked", "casa-esempio.bbbbbbbb", "casa"},
		} {
			q = append(q, `INSERT INTO push_subscriptions (uuid, user_id, token_id, endpoint, p256dh, auth, created_at)
				SELECT 'p-`+r.name+`', u.id, t.id, '`+endpoint(r.name)+`', 'k', 'a', '`+at+`' FROM users u, tokens t WHERE u.name = '`+r.user+`' AND t.label = '`+r.key+`'`)
		}
		for _, stmt := range q {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				t.Fatalf("%v: %s", err, stmt)
			}
		}
		if got := pushRows0(t, db); len(got) != 4 {
			t.Fatalf("the release's rows: %v", got)
		}
		db.Close()
		putKey(t, dir)
		s := openFresh(t, dir)
		if got := pushRows(t, s.db); !slices.Equal(got, want) {
			t.Fatalf("after the migrations: %v, want %v", got, want)
		}
		anna, ok, err := s.User(ctx, "anna")
		if err != nil || !ok {
			t.Fatalf("anna: %v %v", ok, err)
		}
		if list, err := s.PushSubscriptions(ctx, anna.ID); err != nil || len(list) != 1 || list[0].Endpoint != endpoint("own") || list[0].IdentityID != 0 {
			t.Fatalf("anna's: %+v %v", list, err)
		}
	})
}

// pushRows0 are the endpoints of db's subscriptions by their last
// segment, in a schema before 0104.
func pushRows0(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT endpoint FROM push_subscriptions ORDER BY endpoint`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.TrimPrefix(e, endpoint("")))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Migration 0104 is additive: binaries for 103, 26 and 100 open the file,
// and its down part takes the schema back to the one of 103 with every
// row kept. A row made through the integration names its identity and
// installation id, and one a binary before 0104 gave another caller,
// which keeps its maker's columns, names none where its key is no key of
// the identity's integration.
func TestPushIdentityMigrationAdditive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	dir := additiveMigration(t, 103, 104, "0104_push_identity", func(ctx context.Context, db *sql.DB) {
		pushRowsSQL(t, ctx, db, formatTime(clock()))
		for _, q := range []string{
			`UPDATE push_subscriptions SET identity_id = (SELECT id FROM user_identities WHERE subject = '` + haLinked + `'), instance_id = '` + instanceA + `'
				WHERE endpoint IN ('` + endpoint("linked") + `', '` + endpoint("own") + `')`,
			`UPDATE push_subscriptions SET identity_id = (SELECT id FROM user_identities WHERE subject = '` + haOther + `'), instance_id = '` + instanceA + `'
				WHERE endpoint = '` + endpoint("unlinked") + `'`,
		} {
			if _, err := db.ExecContext(ctx, q); err != nil {
				t.Fatalf("%v: %s", err, q)
			}
		}
	}, nil, 26, 100)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	linked, _, err := s.IntegrationIdentityByID(ctx, identityOf(t, s, haLinked))
	if err != nil || linked.ID == 0 {
		t.Fatalf("the linked identity: %+v %v", linked, err)
	}
	all, err := s.PushSubscriptions(ctx, 0)
	if err != nil || len(all) != 4 {
		t.Fatalf("the rows: %+v %v", all, err)
	}
	got := map[string]string{}
	for _, p := range all {
		got[strings.TrimPrefix(p.Endpoint, endpoint(""))] = fmt.Sprintf("%d %q", p.IdentityID, p.InstanceID)
	}
	for name, want := range map[string]string{
		"linked":      fmt.Sprintf("%d %q", linked.ID, instanceA),
		"unlinked":    fmt.Sprintf("%d %q", identityOf(t, s, haOther), instanceA),
		"own":         `0 ""`,
		"integration": `0 ""`,
	} {
		if got[name] != want {
			t.Errorf("%s: %s, want %s", name, got[name], want)
		}
	}
}

// identityOf is the id of the identity of the integration's user subject.
func identityOf(t *testing.T, s *Store, subject string) int64 {
	t.Helper()
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM user_identities WHERE subject = ? AND deleted_at IS NULL`, subject).Scan(&id); err != nil {
		t.Fatalf("the identity of %s: %v", subject, err)
	}
	return id
}

// pushLink is a store with an integration and a Massimo user its users
// are linked to, made by the store's own calls.
type pushLink struct {
	s       *Store
	i       Integration
	key     Token // the integration's key
	anna    User  // a manager
	annaKey Token // a key of anna's own
}

// newPushLink registers an integration, collects its key and makes its
// users haLinked and haOther at their first calls, both linked to anna.
func newPushLink(t *testing.T, s *Store) pushLink {
	t.Helper()
	ctx := context.Background()
	l := pushLink{s: s}
	var err error
	if l.anna, err = s.AddUser(ctx, User{Name: "anna", Role: RoleManager}, "", 0); err != nil {
		t.Fatal(err)
	}
	if l.annaKey, _, err = s.AddToken(ctx, l.anna.ID, TokenAPI, "anna's phone", time.Time{}); err != nil {
		t.Fatal(err)
	}
	req, err := s.AddIntegrationRequest(ctx, haRequest(instanceA), "K7Q2PX")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApproveIntegration(ctx, req.UUID, []string{"read", "preferences"}, "", 0); err != nil {
		t.Fatal(err)
	}
	secret, i, err := s.CollectIntegrationKey(ctx, req.UUID, "K7Q2PX")
	if err != nil {
		t.Fatal(err)
	}
	l.i = i
	if l.key, _, err = s.TokenByHash(ctx, HashToken(secret)); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{haLinked, haOther} {
		if _, err := s.IntegrationUser(ctx, i, IntegrationSeen{Subject: sub, Name: sub[:8], Level: "view"}); err != nil {
			t.Fatal(err)
		}
		l.link(t, sub, l.anna.ID)
	}
	return l
}

// link links the integration's user subject to the user id, 0 unlinking
// it, and returns its identity.
func (l pushLink) link(t *testing.T, subject string, id int64) IntegrationIdentity {
	t.Helper()
	got, err := l.s.LinkIntegrationUser(context.Background(), l.i.ID, subject, id, 0)
	if err != nil {
		t.Fatalf("the link of %s to %d: %v", subject, id, err)
	}
	return got
}

// through subscribes endpoint name through the integration for its user
// subject, as the user it acts as now.
func (l pushLink) through(t *testing.T, name, subject string) PushSubscription {
	t.Helper()
	ctx := context.Background()
	id, ok, err := l.s.IntegrationIdentityByID(ctx, identityOf(t, l.s, subject))
	if err != nil || !ok {
		t.Fatalf("the identity of %s: %v %v", subject, ok, err)
	}
	p, _, err := l.s.AddPushSubscription(ctx, PushSubscription{UserID: id.EffectiveUserID, TokenID: l.key.ID, Endpoint: endpoint(name), P256dh: "k", Auth: "a",
		IdentityID: id.ID, InstanceID: instanceA})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// givenToKey makes the row of an older binary: the subscription of
// endpoint name made through the integration for its user subject, whose
// endpoint the integration's own key without a user then took, the
// identity left. The row is the key's own and names no identity.
func (l pushLink) givenToKey(t *testing.T, name, subject string) {
	t.Helper()
	p := l.through(t, name, subject)
	if _, err := l.s.db.Exec(`UPDATE push_subscriptions SET user_id = ?, token_id = ? WHERE id = ?`, l.key.UserID, l.key.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if got, _, err := l.s.PushSubscription(context.Background(), p.ID); err != nil || got.IdentityID != 0 || got.InstanceID != "" {
		t.Fatalf("%s, the integration's own: identity %d %q, %v; want 0 \"\"", name, got.IdentityID, got.InstanceID, err)
	}
}

// own subscribes endpoint name for anna with her own key.
func (l pushLink) own(t *testing.T, name string) PushSubscription {
	t.Helper()
	p, _, err := l.s.AddPushSubscription(context.Background(), PushSubscription{UserID: l.anna.ID, TokenID: l.annaKey.ID, Endpoint: endpoint(name), P256dh: "k", Auth: "a"})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// left are the endpoints of every subscription, by their last segment.
func (l pushLink) left(t *testing.T) []string {
	t.Helper()
	return pushRows0(t, l.s.db)
}

// A subscription made through an integration keeps the identity and the
// installation id of its call, read by every read of a subscription; the
// same endpoint again names those of its new caller: none for the
// integration's own key without a user and for the user's own key, and
// through the integration for another of its users, that one's.
func TestPushSubscriptionKeepsItsIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	linked := identityOf(t, s, haLinked)
	p := l.through(t, "phone", haLinked)
	if p.IdentityID != linked || p.InstanceID != instanceA || p.UserID != l.anna.ID || p.TokenID != l.key.ID {
		t.Fatalf("made through the integration: %+v", p)
	}
	read := func(what string, user, wantID int64, wantInstance string) {
		t.Helper()
		one, _, err := s.PushSubscription(ctx, p.ID)
		mine, err2 := s.PushSubscriptions(ctx, user)
		all, err3 := s.PushSubscriptions(ctx, 0)
		if err != nil || err2 != nil || err3 != nil || len(mine) != 1 || len(all) != 1 {
			t.Fatalf("%s: %+v %+v %+v %v %v %v", what, one, mine, all, err, err2, err3)
		}
		for _, got := range []PushSubscription{one, mine[0], all[0]} {
			if got.ID != p.ID || got.UserID != user || got.IdentityID != wantID || got.InstanceID != wantInstance {
				t.Errorf("%s: %+v, want user %d, %d %q", what, got, user, wantID, wantInstance)
			}
		}
	}
	read("made through the integration", l.anna.ID, linked, instanceA)
	if _, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: l.key.UserID, TokenID: l.key.ID, Endpoint: endpoint("phone"), P256dh: "k", Auth: "a"}); err != nil {
		t.Fatal(err)
	}
	read("the integration's own key", l.key.UserID, 0, "")
	l.through(t, "phone", haLinked)
	l.own(t, "phone")
	read("anna's own key", l.anna.ID, 0, "")
	l.through(t, "phone", haOther)
	read("through the integration for its other user", l.anna.ID, identityOf(t, s, haOther), instanceA)
}

// A removal through an integration for one of its users takes only a
// subscription made through that user: neither the linked user's own,
// nor one made through another of the integration's users, nor one that
// a binary before 0104 gave the linked user's own key, which kept its
// maker's identity, no longer counting; each is ErrNoPushSubscription
// and stays. Its own goes, and the linked user removes any of hers (AP
// IntegrationLeftovers, D3-A).
func TestDeletePushSubscriptionThroughItsIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	linked := identityOf(t, s, haLinked)
	own := l.own(t, "own")
	other := l.through(t, "other", haOther)
	given := l.through(t, "given", haLinked)
	if _, err := s.db.Exec(`UPDATE push_subscriptions SET token_id = ? WHERE id = ?`, l.annaKey.ID, given.ID); err != nil {
		t.Fatal(err)
	}
	mine := l.through(t, "linked", haLinked)
	for _, p := range []PushSubscription{own, other, given} {
		if err := s.DeletePushSubscription(ctx, l.anna.ID, linked, p.ID); !errors.Is(err, ErrNoPushSubscription) {
			t.Errorf("%s removed through %s: %v", p.Endpoint, haLinked, err)
		}
	}
	if got := l.left(t); !slices.Equal(got, []string{"given", "linked", "other", "own"}) {
		t.Fatalf("after the refused removals: %v", got)
	}
	if err := s.DeletePushSubscription(ctx, l.anna.ID, linked, mine.ID); err != nil {
		t.Fatalf("its own removed through %s: %v", haLinked, err)
	}
	for _, p := range []PushSubscription{other, given} {
		if err := s.DeletePushSubscription(ctx, l.anna.ID, 0, p.ID); err != nil {
			t.Errorf("%s removed by anna: %v", p.Endpoint, err)
		}
	}
	if got := l.left(t); !slices.Equal(got, []string{"own"}) {
		t.Fatalf("after the removals: %v", got)
	}
}

// A subscription made through an integration for one of its users goes
// with the end of that link, in the transaction that ends it: an
// unlink, a link to another user, the integration user's removal, and
// the removal of its identity at its user's next call where a store of
// before left it acting for nobody; the same link again keeps it, and
// the linked user's own subscription and one made through the
// integration's other user stay through each (AP IntegrationLeftovers,
// Block 1). A row that a binary before 0104 gave the linked user's own
// key, or the integration's own key without a user, keeps its maker's
// identity, which counts for neither, and stays.
func TestPushSubscriptionEndsWithItsLink(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	l.own(t, "own")
	l.through(t, "other", haOther)
	// The row of an older binary: anna's own key took the endpoint of a
	// row made through the integration, and kept its identity.
	given := l.through(t, "given", haLinked)
	if _, err := s.db.Exec(`UPDATE push_subscriptions SET token_id = ? WHERE id = ?`, l.annaKey.ID, given.ID); err != nil {
		t.Fatal(err)
	}
	// And the integration's own key without a user took the endpoints of
	// a row made through each of its users.
	l.givenToKey(t, "given-key", haLinked)
	l.givenToKey(t, "given-key-other", haOther)
	stay := []string{"given", "given-key", "given-key-other", "other", "own"}
	check := func(what string, want ...string) {
		t.Helper()
		want = append(want, stay...)
		slices.Sort(want)
		if got := l.left(t); !slices.Equal(got, want) {
			t.Fatalf("%s: %v, want %v", what, got, want)
		}
	}

	l.through(t, "linked", haLinked)
	l.link(t, haLinked, l.anna.ID)
	check("the same link again", "linked")
	l.link(t, haLinked, 0)
	check("unlinked")

	l.through(t, "unlinked", haLinked)
	l.link(t, haLinked, l.anna.ID)
	check("linked once unlinked")
	l.through(t, "linked", haLinked)
	l.link(t, haLinked, bob.ID)
	check("linked to bob")

	l.link(t, haLinked, l.anna.ID)
	l.through(t, "linked", haLinked)
	if err := s.DeleteUser(ctx, integrationUserName(l.i.UUID, haLinked), 0); err != nil {
		t.Fatal(err)
	}
	check("the integration's user removed")

	// haOther's own user removed as a store of before removed it, its
	// identity left acting for anna: its next call removes the identity,
	// and its row with it.
	if _, err := s.db.Exec(`UPDATE users SET deleted_at = ? WHERE name = ?`, s.nowText(), integrationUserName(l.i.UUID, haOther)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.IntegrationUser(ctx, l.i, IntegrationSeen{Subject: haOther, Name: "bbbbbbbb", Level: "view"}); err != nil {
		t.Fatal(err)
	}
	stay = []string{"given", "given-key", "given-key-other", "own"}
	check("the identity its next call removed")
}

// A restore of users and sign-in with the integrations carries a
// subscription made through an integration to the identity's row in
// this store, whose id is not the backup's, by the column's foreign key
// as its key's (restore.go follows PRAGMA foreign_key_list).
func TestRestoreCarriesThePushIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := open(t, t.TempDir())
	if _, err := a.AddUser(ctx, User{Name: "owner", Role: RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	l := newPushLink(t, a)
	l.through(t, "linked", haLinked)
	from := backupDir(t, a)
	var identity string
	if err := a.db.QueryRow(`SELECT uuid FROM user_identities WHERE subject = ?`, haLinked).Scan(&identity); err != nil {
		t.Fatal(err)
	}

	s := open(t, t.TempDir())
	// Identities of a provider first, so that the restored ones take ids
	// of their own.
	other, err := s.AddUser(ctx, User{Name: "zoe", Role: RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	for _, mail := range []string{"zoe@example.com", "zoe2@example.com", "zoe3@example.com", "zoe4@example.com", "zoe5@example.com"} {
		if _, err := s.AddIdentity(ctx, other.ID, "cloud", mail, 0); err != nil {
			t.Fatal(err)
		}
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers, ScopeIntegrations}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep.Missing)
	}
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM user_identities WHERE uuid = ?`, identity).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if id == identityOf(t, a, haLinked) {
		t.Fatalf("the identity took the backup's id %d; the test proves nothing", id)
	}
	anna, ok, err := s.User(ctx, "anna")
	if err != nil || !ok {
		t.Fatalf("anna: %v %v", ok, err)
	}
	list, err := s.PushSubscriptions(ctx, anna.ID)
	if err != nil || len(list) != 1 || list[0].IdentityID != id || list[0].InstanceID != instanceA {
		t.Fatalf("anna's subscriptions after the restore: %+v %v; want the identity %d", list, err, id)
	}
	var fk int
	if err := s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
}

// A restore by scope removes every subscription made through an
// integration whose identity no longer acts for its user once the scopes
// are replaced, counted with the rows it removes: users and sign-in
// alone, from a backup taken before the integration's user was removed
// or unlinked, brings the row back, and the integrations alone, from a
// backup in which the identity is unlinked, end its link. The linked
// user's own subscription, one made through the integration's other user
// and the rows an older binary gave the integration's own key, naming
// the identities of both, stay.
func TestRestoreRemovesThePushOfAnEndedLink(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		how    string
		scope  string
		before func(l pushLink) // before the backup
		after  func(l pushLink) // after the backup, before the restore
	}{
		{"users after a removal", ScopeUsers, nil, func(l pushLink) {
			if err := l.s.DeleteUser(context.Background(), integrationUserName(l.i.UUID, haLinked), 0); err != nil {
				t.Fatal(err)
			}
		}},
		{"users after an unlink", ScopeUsers, nil, func(l pushLink) { l.link(t, haLinked, 0) }},
		{"integrations unlinked in the backup", ScopeIntegrations, func(l pushLink) { l.link(t, haLinked, 0) }, func(l pushLink) {
			l.link(t, haLinked, l.anna.ID)
			l.through(t, "linked", haLinked)
		}},
	} {
		t.Run(c.how, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			s := open(t, t.TempDir())
			if _, err := s.AddUser(ctx, User{Name: "owner", Role: RoleOwner}, "", 0); err != nil {
				t.Fatal(err)
			}
			l := newPushLink(t, s)
			l.own(t, "own")
			l.through(t, "other", haOther)
			l.givenToKey(t, "given-key", haLinked)
			l.givenToKey(t, "given-key-other", haOther)
			if c.before != nil {
				c.before(l)
			} else {
				l.through(t, "linked", haLinked)
			}
			from := backupDir(t, s)
			c.after(l)
			rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{c.scope}, Source: from})
			if err != nil {
				t.Fatalf("restore: %v %+v", err, rep.Missing)
			}
			if got, want := l.left(t), []string{"given-key", "given-key-other", "other", "own"}; !slices.Equal(got, want) {
				t.Errorf("after the restore: %v, want %v", got, want)
			}
			if i := slices.IndexFunc(rep.Removed, func(r RestoreCount) bool { return r.Table == "push_subscriptions" }); i < 0 || rep.Removed[i].Rows != 1 {
				t.Errorf("the report's removed rows: %+v", rep.Removed)
			}
		})
	}
}

// A subscription through an integration whose identity no longer acts
// for the user it names, as when a link ends after the call was let in,
// is refused, and nothing is written, a known endpoint's row left as it
// was: unlinked, linked to another user, and with the integration's user
// removed.
func TestPushSubscriptionRefusedOnceItsLinkEnded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	id := identityOf(t, s, haLinked)
	add := func(what, name string) {
		t.Helper()
		_, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: l.anna.ID, TokenID: l.key.ID, Endpoint: endpoint(name), P256dh: "k", Auth: "a",
			IdentityID: id, InstanceID: instanceA})
		if !errors.Is(err, ErrPushLinkEnded) {
			t.Errorf("%s: %v, want ErrPushLinkEnded", what, err)
		}
	}
	own := l.own(t, "own")
	l.through(t, "linked", haLinked)
	l.link(t, haLinked, 0)
	add("unlinked", "new")
	add("unlinked, a known endpoint", "own")
	l.link(t, haLinked, bob.ID)
	add("linked to bob", "new")
	l.link(t, haLinked, l.anna.ID)
	if err := s.DeleteUser(ctx, integrationUserName(l.i.UUID, haLinked), 0); err != nil {
		t.Fatal(err)
	}
	add("the integration's user removed", "new")
	if got := l.left(t); !slices.Equal(got, []string{"own"}) {
		t.Fatalf("written: %v", got)
	}
	if got, _, err := s.PushSubscription(ctx, own.ID); err != nil || got.TokenID != l.annaKey.ID || got.UserID != l.anna.ID || got.IdentityID != 0 {
		t.Fatalf("the known endpoint's row: %+v %v", got, err)
	}
}
