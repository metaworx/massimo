// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Tokens (docs/store.md section 6): a session the web UI holds for 30
// days, extended on use, or an API key, which ends at its end date where
// it has one (AP KeyLife, Block 4). A token is
// 32 random bytes shown once; the store keeps its SHA-256. A revoked
// token is a tombstone (deleted_at, revoked_at before migration 0024)
// that keeps its row, so that the audit's token_id still
// points at something. A session made from a key names it (parent_id,
// migration 0025): it lives while the key is neither revoked nor past its
// end, and the key's next session ends it. A token whose secret the store
// made keeps the hash of its revoke code (revoke_hash, migration 0100), by
// which a client that forgot the token ends it (RevokeByCode). A key made
// with a key as the bearer names it (made_by, migration 0101), and a
// revoke of that key, by its id or by its code, revokes it, and the keys
// it made (AP KeyLife, D5-A). An API key unused for the days of the
// setting auth.key_idle_days ends, unless it is kept from it
// (idle_exempt, migration 0102) or is the settings file's (AP KeyLife,
// Block 3); an end is a state read at each check, nothing written, so a
// key lives again where the limit is raised, the key excluded or its end
// date moved later (D6-A). Every place a token is let in, counted or sent
// to holds to one rule, alive. A live key takes a new secret (RekeyToken,
// Block 5), its row and so its id, label, end date, exclusion, maker and
// heirs kept, and the revoke code of the new secret with it; the old
// secret's hash and revoke code are kept in a revoked row of their own,
// so that a client still sending the old secret is an ended token and no
// guess, and the old secret's code ends nothing. A key may be held to a
// list of addresses and CIDR ranges (allowed_from, migration 0108; AP
// KeyLife v1.3, D25-A, D44-A), which a session made from it follows at
// each request, its key's row read with it; the server checks it.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The kinds of a token.
const (
	TokenSession = "session"
	TokenAPI     = "api"
)

// ErrNoToken is the error of a token that does not exist or is revoked.
var ErrNoToken = errors.New("store: no such token")

// ErrBearerEnded is a write refused because the token the request was let
// in with has ended since; an ErrNoToken too, for a caller that needs no
// difference.
var ErrBearerEnded = fmt.Errorf("%w: the request's own has ended", ErrNoToken)

// ErrEndPassed is the error of an API key's end date that is not after
// the store's now (AP KeyLife, Block 4): a key is made or moved to end
// later, never at once nor in the past.
var ErrEndPassed = errors.New("store: the end date has passed")

// ErrSettingsKey is the error of a change to the life of the settings
// file's key (AP KeyLife, D3-A): it never ends, by the idle limit nor by
// a date, and is changed in the file.
var ErrSettingsKey = errors.New("store: the key is the settings file's MASSIMO_API_TOKEN: its life is the file's")

// ErrEndLater is the error of an API key's end date moved later or
// removed where the caller asked that it be neither (TokenLife.NoLater,
// AP KeyLife, D10-A), judged against the end the row holds as it is
// written.
var ErrEndLater = errors.New("store: the key's end date would move later or be removed")

// ErrKeyKept is the error of a new secret for an API key kept from the
// idle limit where the caller asked for a key held to it alone
// (RekeyToken's kept false, AP KeyLife, D10-A), judged on the row the
// new secret is written to.
var ErrKeyKept = errors.New("store: the key is kept from the idle limit")

// ErrSwitchNeedsFrom is the error of an API key's switch to manage other
// users without the password on a key without a list of addresses, made
// so or left so by a list removed while the switch is on (AP KeyLife v1.3,
// D26-A, D45-A), judged on the row as it is written.
var ErrSwitchNeedsFrom = errors.New("store: only a key held to addresses manages other users without the password")

// ErrBindWithList is the error of an API key made bound to a phone (AP
// MobileApp v1.7, Block 22, D156-C) together with a list of addresses or
// the switch to manage other users: a bound key holds neither.
var ErrBindWithList = errors.New("store: a key bound to its phone holds no list of addresses and no switch")

// Token is one row of tokens, without the hash.
type Token struct {
	ID           int64
	UUID         string
	UserID       int64
	Kind         string
	Label        string
	CreatedAt    time.Time
	ExpiresAt    time.Time // zero: never
	LastUsedAt   time.Time
	LastUsedFrom string
	DeletedAt    time.Time // when it was revoked; zero while it lives
	Version      int64
	// ParentID is the key a session was made from (AddKeySession), 0
	// for a session of a sign-in and for a key.
	ParentID int64
	// MadeBy is the API key that made this key, the bearer of the
	// request that made it (AddKey, AP KeyLife, D5-A): a revoke of that
	// key revokes this one. 0 for a key made by a session, the command
	// line, the bootstrap or an integration's approval, and for a session.
	MadeBy int64
	// RevokeKept says the row holds the hash of the token's revoke code
	// (revoke_hash); a token made before migration 0100 gets it at its
	// first use after it (TouchToken), one whose secret the store never
	// held none.
	RevokeKept bool
	// IdleExempt keeps an API key from the idle limit (idle_exempt,
	// migration 0102; AP KeyLife, D7-A): it does not end however long it
	// stays unused. An integration's key never has it.
	IdleExempt bool
	// SecretAt is when the key last took a new secret (secret_at,
	// migration 0106; AP KeyLife, D12-A, D16-A), zero until it takes one:
	// the idle clock counts from the latest of it, LastUsedAt and
	// CreatedAt, and LastUsedAt stays what the key's uses were.
	SecretAt time.Time
	// AllowedFrom is the list of addresses and CIDR ranges the key is let
	// in from (allowed_from, migration 0108; AP KeyLife v1.3, D25-A,
	// D44-A), nil for anywhere. For a session made from a key it is the
	// key's, read with its row by TokenByHash, TokenAlive and
	// TokenAliveAs, so that a list narrowed holds for the session at
	// once; Token and Tokens give a session none. An entry the store
	// cannot read is the zero prefix, which holds no address, so that such
	// a list lets nothing in rather than everything.
	AllowedFrom []netip.Prefix
	// ManagesUsers is the switch of a key held to addresses by which, used
	// directly, it adds users, sets other users' passwords and gives them
	// roles without the password (manages_users, migration 0109; AP
	// KeyLife v1.3, D26-A, D45-A); false for every other token, a session
	// made from such a key among them.
	ManagesUsers bool
	// BindKey is the public key of the key pair the phone that made an API
	// key keeps (bind_key, migration 0200; AP MobileApp v1.7, Block 22,
	// D147-E): an SPKI in base64url, P-256 alone, "" for a key that is no
	// phone's. For a session made from a key it is the key's, read with its
	// row by TokenByHash, TokenAlive and TokenAliveAs; Token and Tokens give
	// a session none. A key with it answers only with the phone's
	// signature, and so does its session (server/keyproof.go).
	BindKey string
	// RefusedFrom and RefusedAt are the address and the time of the last
	// request of this key, or of a session made from it, that was refused
	// for a missing or wrong signature or for an address outside its list
	// (refused_from and refused_at, migration 0200; D150-F); empty and zero
	// until one is. They sit on the key's row, never a session's.
	RefusedFrom string
	RefusedAt   time.Time
	// Factor says that the token passed a second factor (factor,
	// migration 0201; AP SecondFactor, D61-A): a session made so
	// (AddSession) or marked since (MarkTokenFactor), a key made with it
	// (KeyOptions.Factor), the settings file's key, and a session made
	// from a key, which copies its key's when it is made.
	Factor bool

	// SettingsKey, IdleEndsAt, EndsAt and Ended are the token's life under
	// the rule alive at the check that read it (lifeRule.apply): Tokens,
	// TokenByHash, TokenAlive and SetTokenLife give them; Token gives the
	// row alone, and they are zero there.

	// SettingsKey says the token is the settings file's MASSIMO_API_TOKEN,
	// by the hash Bootstrap last applied (D3-A): the idle limit passes
	// over it.
	SettingsKey bool
	// IdleEndsAt is when an API key ends unused: its last use, or its
	// making where it was never used, plus the idle limit; zero where the
	// limit is off, for a key kept from it, the settings file's and a
	// session.
	IdleEndsAt time.Time
	// EndsAt is the earlier of the token's end date (ExpiresAt) and
	// IdleEndsAt, zero for neither.
	EndsAt time.Time
	// Ended says why the token has ended (EndedRevoked, EndedExpired,
	// EndedIdle), "" while it lives by its own row; a session made from a
	// key is not judged by its key here, Tokens listing such a session
	// only while it lives.
	Ended string

	hash string // the hash, for the settings file's key alone (SettingsKey); never shown
}

// Why a token has ended (Token.Ended); the API shows the last two as a
// key's ended.
const (
	EndedRevoked = "revoked"
	EndedExpired = "expired" // its end date has passed
	EndedIdle    = "idle"    // an API key unused for longer than the idle limit
)

// Expired reports whether the token's end has passed at now.
func (t Token) Expired(now time.Time) bool { return !t.ExpiresAt.IsZero() && !now.Before(t.ExpiresAt) }

// HashToken returns the hash the store keeps of a token: SHA-256, hex.
func HashToken(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

// revokeLabel is what RevokeCode puts before the secret: the label
// holds a version, so that another derivation could follow beside it.
const revokeLabel = "massimo revoke v1"

// RevokeCode returns a token's revoke code: the hex of SHA-256 of
// "massimo revoke v1" followed by the secret as the server gave it, 64
// hex digits (AP MobileApp v1.6, D112-A). The store keeps HashToken of
// the code (revoke_hash), from which no code can be had back, so that
// only a client that once held the secret ends the token by its code,
// and neither the store nor a backup of it can. The code lets nothing
// in: no request is authenticated by it.
func RevokeCode(secret string) string {
	h := sha256.Sum256([]byte(revokeLabel + secret))
	return hex.EncodeToString(h[:])
}

// revokeHashOf is the revoke_hash of a token's secret.
func revokeHashOf(secret string) string { return HashToken(RevokeCode(secret)) }

// nullText is a text as the store writes it, NULL for "".
func nullText(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// NewSecret returns a new token: 32 random bytes, hex.
func NewSecret() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("store: token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// tokenColumns are the columns scanToken reads, of the token t alone;
// liveTokenColumns are them with a session's list of addresses its key
// k's, joined as tokenJoins joins it (AP KeyLife v1.3, D44-A).
const (
	tokenColumnsBase = `t.id, t.uuid, t.user_id, t.kind, t.label, t.created_at, t.expires_at, t.last_used_at, t.last_used_from, t.deleted_at, t.version, t.parent_id, t.made_by, t.revoke_hash IS NOT NULL, t.idle_exempt, t.secret_at, t.hash, t.manages_users, t.factor`
	tokenColumns     = tokenColumnsBase + `, t.allowed_from, t.bind_key, t.refused_from, t.refused_at`
	liveTokenColumns = tokenColumnsBase + `, CASE WHEN t.parent_id IS NULL THEN t.allowed_from ELSE k.allowed_from END, CASE WHEN t.parent_id IS NULL THEN t.bind_key ELSE k.bind_key END, t.refused_from, t.refused_at`
)

// tokenJoins joins a token t to its user u and to the key k a session was
// made from, for the rule alive.
const tokenJoins = ` FROM tokens t LEFT JOIN users u ON u.id = t.user_id LEFT JOIN tokens k ON k.id = t.parent_id`

// alive is the rule of a live token t, joined as tokenJoins joins it
// (AP KeyLife, Blocks 2 to 4): not revoked, not past its own end
// (endAliveT), not ended unused (idleAliveT), its user there and not
// removed, and for a session made from a key, the key there, not
// revoked, not past its end and not ended unused; so a session whose key
// a binary before migration 0025 revoked is refused all the same. It is
// never NULL, so NOT alive is its opposite. It takes lifeRule.args.
// TokenByHash, TokenAlive, TokenEnded, Tokens, PushSubscriptions and
// AddKeySession hold to it, and lifeRule.apply is its form in Go for a
// token's own row.
const alive = `(t.deleted_at IS NULL AND ` + endAliveT + ` AND ` + idleAliveT + ` AND u.id IS NOT NULL AND u.deleted_at IS NULL
	AND (t.parent_id IS NULL OR (k.id IS NOT NULL AND k.deleted_at IS NULL AND ` + endAliveK + ` AND ` + idleAliveK + `)))`

// endAliveT and endAliveK are the end-date part of alive, for the token t
// and the key k a session was made from: no end, an end after the time
// of the check, or the settings file's key (its hash, AP KeyLife, D3-A),
// which never ends whatever its row holds, as an end date that the
// bootstrap clears may be left there by a binary before that. Each takes
// the time of the check and the file's hash.
const (
	endAliveT = `(t.expires_at IS NULL OR t.expires_at > ? OR t.hash = ?)`
	endAliveK = `(k.expires_at IS NULL OR k.expires_at > ? OR k.hash = ?)`
)

// idleAliveT and idleAliveK are the idle part of alive, for the token t
// and the key k a session was made from (AP KeyLife, Block 3): a token
// other than an API key, a key kept from the limit (idle_exempt), the
// settings file's key (its hash, D3-A), any token while the limit is off
// (the cutoff ""), or a key whose latest of its last use, its making and
// its last new secret (secret_at, D12-A, D16-A) is after the cutoff, the
// time of the check less the limit: SQLite's max of several values is
// NULL where one is, so each of the two that may be NULL is coalesced
// with created_at, which is never NULL, and created_at is a value of its
// own, so that a last use and a new secret both before the making (a
// clock stepped back) count from the making, as lifeRule.apply does.
// Each takes the file's hash and the cutoff twice.
const (
	idleAliveT = `(t.kind <> '` + TokenAPI + `' OR t.idle_exempt <> 0 OR t.hash = ? OR ? = '' OR max(t.created_at, coalesce(t.last_used_at, t.created_at), coalesce(t.secret_at, t.created_at)) > ?)`
	idleAliveK = `(k.kind <> '` + TokenAPI + `' OR k.idle_exempt <> 0 OR k.hash = ? OR ? = '' OR max(k.created_at, coalesce(k.last_used_at, k.created_at), coalesce(k.secret_at, k.created_at)) > ?)`
)

// lifeRule is what the rule alive takes at one check (AP KeyLife, Block
// 3): its time, the settings file's hash ("" for none), which the idle
// limit passes over, and the idle limit, 0 where it is off.
type lifeRule struct {
	now  time.Time
	file string
	idle time.Duration
}

// rule reads the rule alive at now: the setting auth.key_idle_days,
// read at each check so that a change applies at once, and the
// settings file's hash as Bootstrap last applied it. A setting that
// cannot be read fails the check, as a token that cannot be read does.
// It reads through s.db, so it is called outside a transaction: the
// store has one connection.
func (s *Store) rule(ctx context.Context, now time.Time) (lifeRule, error) {
	days, _, err := s.SettingInt(ctx, KeyIdleDaysKey)
	if err != nil {
		return lifeRule{}, err
	}
	r := lifeRule{now: now, file: s.settingsHash()}
	if days > 0 {
		r.idle = time.Duration(days) * 24 * time.Hour
	}
	return r, nil
}

// args are alive's arguments under r: the end-date part's, then the idle
// part's, for t and again for k.
func (r lifeRule) args() []any {
	at, cutoff := formatTime(r.now), ""
	if r.idle > 0 {
		cutoff = formatTime(r.now.Add(-r.idle))
	}
	return []any{at, r.file, r.file, cutoff, cutoff, at, r.file, r.file, cutoff, cutoff}
}

// apply gives t, a token as its row has it, its life under r, by the
// rule alive's own parts in Go (TestKeyEndRule holds the two to each
// other): SettingsKey, IdleEndsAt, EndsAt, and Ended, revoked first,
// then whichever of its end date and its idle end came first, the end
// date where both came at once; the settings file's key has neither,
// whatever its row holds (D3-A). Its user and the key a session was made
// from are the SQL's alone.
func (r lifeRule) apply(t *Token) {
	t.SettingsKey = r.file != "" && t.hash == r.file
	t.IdleEndsAt = time.Time{}
	if t.Kind == TokenAPI && !t.IdleExempt && !t.SettingsKey && r.idle > 0 {
		from := t.CreatedAt // the latest of the making, the last use and the last new secret
		if t.LastUsedAt.After(from) {
			from = t.LastUsedAt
		}
		if t.SecretAt.After(from) {
			from = t.SecretAt
		}
		t.IdleEndsAt = from.Add(r.idle)
	}
	end := t.ExpiresAt
	if t.SettingsKey {
		end = time.Time{}
	}
	t.EndsAt = end
	if !t.IdleEndsAt.IsZero() && (t.EndsAt.IsZero() || t.IdleEndsAt.Before(t.EndsAt)) {
		t.EndsAt = t.IdleEndsAt
	}
	switch {
	case !t.DeletedAt.IsZero():
		t.Ended = EndedRevoked
	case ended(t.EndsAt, r.now) && t.EndsAt.Equal(end):
		t.Ended = EndedExpired
	case ended(t.EndsAt, r.now):
		t.Ended = EndedIdle
	default:
		t.Ended = ""
	}
}

func scanToken(row scanner) (Token, error) {
	var t Token
	var created, expires, used, deleted, secretAt, allowed, bind, refusedFrom, refusedAt sql.NullString
	var parent, madeBy sql.NullInt64
	if err := row.Scan(&t.ID, &t.UUID, &t.UserID, &t.Kind, &t.Label, &created, &expires, &used, &t.LastUsedFrom, &deleted, &t.Version, &parent, &madeBy,
		&t.RevokeKept, &t.IdleExempt, &secretAt, &t.hash, &t.ManagesUsers, &t.Factor, &allowed, &bind, &refusedFrom, &refusedAt); err != nil {
		return Token{}, err
	}
	t.CreatedAt, t.ExpiresAt, t.LastUsedAt, t.DeletedAt = parseTime(created), parseTime(expires), parseTime(used), parseTime(deleted)
	t.SecretAt = parseTime(secretAt)
	t.BindKey, t.RefusedFrom, t.RefusedAt = bind.String, refusedFrom.String, parseTime(refusedAt)
	t.AllowedFrom = parsePrefixes(allowed)
	t.ParentID, t.MadeBy = parent.Int64, madeBy.Int64
	return t, nil
}

// prefixesText is a list of addresses and CIDR ranges as the store keeps
// it (allowed_from, key_from): each as netip.Prefix writes it, joined by
// commas; NULL for none, anywhere.
func prefixesText(l []netip.Prefix) any {
	if len(l) == 0 {
		return nil
	}
	parts := make([]string, len(l))
	for i, p := range l {
		parts[i] = p.String()
	}
	return strings.Join(parts, ",")
}

// parsePrefixes reads a list prefixesText wrote, nil for NULL or empty;
// an entry that does not read is the zero prefix, which holds no address,
// so that a list damaged in the file lets nothing in rather than
// everything.
func parsePrefixes(v sql.NullString) []netip.Prefix {
	if !v.Valid || strings.TrimSpace(v.String) == "" {
		return nil
	}
	var out []netip.Prefix
	for _, f := range strings.Split(v.String, ",") {
		p, err := netip.ParsePrefix(strings.TrimSpace(f))
		if err != nil {
			p = netip.Prefix{}
		}
		out = append(out, p)
	}
	return out
}

// AddToken creates a token of a kind for a user, with a label and an
// end (zero: never), and returns it with the secret, which is shown
// once and never stored. An integration's user is ErrIntegrationUser:
// its integration's key is CollectIntegrationKey's.
func (s *Store) AddToken(ctx context.Context, userID int64, kind, label string, expires time.Time) (Token, string, error) {
	return s.addToken(ctx, userID, kind, label, expires, false)
}

// addToken is AddToken; ofIntegration lets an integration's user have
// it, which AddToken does not: the tests make an integration's key so,
// where CollectIntegrationKey makes it through insertToken in its
// transaction. The store makes the secret, so the row keeps the hash of
// its revoke code.
func (s *Store) addToken(ctx context.Context, userID int64, kind, label string, expires time.Time, ofIntegration bool) (Token, string, error) {
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	t, err := s.addTokenHash(ctx, userID, kind, HashToken(secret), revokeHashOf(secret), expires, KeyOptions{Label: label}, ofIntegration)
	return t, secret, err
}

// KeyOptions are what AddKey makes an API key with.
type KeyOptions struct {
	// Label names the key in its user's list.
	Label string
	// MadeBy is the API key that was the bearer of the request that makes
	// this one (AP KeyLife, D5-A), 0 for none: a key made by a session of
	// any kind, by the command line, the bootstrap or an integration's
	// approval. A revoke of that key revokes this one. It names the maker
	// by its id alone; a request's bearer is Maker.
	MadeBy int64
	// Maker, where its ID is not 0, is the API key a request was let in
	// with, as TokenByHash gave it: it names the maker in MadeBy's place,
	// and the key is made only while the maker still holds the secret the
	// request was let in with, so that a request let in with a secret a new
	// one has replaced since (RekeyToken) makes none, ErrNoToken, as one
	// whose bearer was revoked meanwhile makes none (AP KeyLife, Block 5).
	// A maker read without its secret makes none either.
	Maker Token
	// IdleExempt keeps the key from the idle limit (AP KeyLife, D7-A):
	// who may set it is the caller's question, the server's.
	IdleExempt bool
	// Expires is the key's end date (AP KeyLife, Block 4), zero for none;
	// one not after the store's now is ErrEndPassed.
	Expires time.Time
	// AllowedFrom holds the key to these addresses and CIDR ranges (AP
	// KeyLife v1.3, D44-A), nil for anywhere: what a bearer held to a list
	// may give is the caller's question, the server's.
	AllowedFrom []netip.Prefix
	// ManagesUsers switches the key to manage other users without the
	// password (AP KeyLife v1.3, D26-A, D45-A), never taken from a maker;
	// a key without AllowedFrom is ErrSwitchNeedsFrom. Who may set it is
	// the caller's question, the server's.
	ManagesUsers bool
	// BindKey binds the key to the phone whose public key it is (AP
	// MobileApp v1.7, Block 22, D147-E): an SPKI in base64url, P-256,
	// as the server has checked it; "" for a key that is no phone's. A
	// bound key holds no list and no switch (D156-C): AllowedFrom or
	// ManagesUsers beside it is ErrBindWithList.
	BindKey string
	// Factor marks the token as having passed a second factor (AP
	// SecondFactor, D61-A): the caller's to say, of the sign-in or of the
	// token that makes this one.
	Factor bool
}

// AddKey creates an API key for a user with opts, its end date the one
// opts give (none where zero), and returns it with the secret, shown
// once; AddToken of a key is AddKey without a maker, an exclusion or an
// end checked. The store makes the secret, so the row keeps the hash of
// its revoke code, as addToken's do. An end date that has passed is
// ErrEndPassed, and nothing is made; an integration's user is
// ErrIntegrationUser, as with AddToken.
func (s *Store) AddKey(ctx context.Context, userID int64, opts KeyOptions) (Token, string, error) {
	if endPassed(opts.Expires, s.now()) {
		return Token{}, "", fmt.Errorf("%w: %s", ErrEndPassed, formatTime(opts.Expires))
	}
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	t, err := s.addTokenHash(ctx, userID, TokenAPI, HashToken(secret), revokeHashOf(secret), opts.Expires, opts, false)
	return t, secret, err
}

// AddSession creates a session of a sign-in for a user, as AddToken does,
// marked as having passed a second factor where factor is true (AP
// SecondFactor, D61-A).
func (s *Store) AddSession(ctx context.Context, userID int64, label string, expires time.Time, factor bool) (Token, string, error) {
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	t, err := s.addTokenHash(ctx, userID, TokenSession, HashToken(secret), revokeHashOf(secret), expires, KeyOptions{Label: label, Factor: factor}, false)
	return t, secret, err
}

// MarkTokenFactor marks a token not revoked as having passed a second
// factor (AP SecondFactor, D61-A): the session that enrolled one.
// ErrNoToken where there is no such token.
func (s *Store) MarkTokenFactor(ctx context.Context, id int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE tokens SET factor = 1, origin = ?, version = version + 1 WHERE id = ? AND deleted_at IS NULL`, s.nodeID, id)
	if err != nil {
		return fmt.Errorf("store: token %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: %d", ErrNoToken, id)
	}
	return nil
}

// endPassed reports whether the end date end, as the store keeps it, is
// not after now as the rule alive compares the two: a key that ended
// there at once. A zero end is none, and has not passed.
func endPassed(end, now time.Time) bool {
	return !end.IsZero() && formatTime(end) <= formatTime(now)
}

// EndPassed reports whether an API key's end date end has passed by the
// store's clock, as AddKey and SetTokenLife refuse it (ErrEndPassed): for
// a caller that refuses it before it asks for the password (AP KeyLife
// v1.3, D32-A).
func (s *Store) EndPassed(end time.Time) bool {
	return endPassed(end, s.now())
}

// bearerLives is ErrNoToken where the token bearer, which a request was
// let in with as TokenByHash gave it, is no longer live in tx under the
// rule r: not alive, or given a new secret since. The zero Token is a
// request without a token, and passes.
func (s *Store) bearerLives(ctx context.Context, tx queryer, r lifeRule, bearer Token) error {
	if bearer.ID == 0 {
		return nil
	}
	var live bool
	args := append([]any{bearer.ID, bearer.hash}, r.args()...)
	err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1`+tokenJoins+` WHERE t.id = ? AND t.hash = ? AND `+alive+`)`, args...).Scan(&live)
	if err != nil {
		return fmt.Errorf("store: token %d: %w", bearer.ID, err)
	}
	if !live {
		return fmt.Errorf("%w: %d", ErrBearerEnded, bearer.ID)
	}
	return nil
}

// AddPasswordSession makes the session of a password sign-in of the user
// userID, with a label and an end, while its password is still the one of
// state: compared in the inserting transaction, so that no session is made
// with a password that a change has replaced, and one made before the
// change is there for the change to end. ErrPasswordChanged otherwise.
// factor marks it as AddSession does.
func (s *Store) AddPasswordSession(ctx context.Context, userID int64, state PasswordState, label string, expires time.Time, factor bool) (Token, string, error) {
	if err := s.writable(); err != nil {
		return Token{}, "", err
	}
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Token{}, "", fmt.Errorf("store: session of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	stands, err := passwordStands(ctx, tx, "id = ?", userID, state)
	if err != nil {
		return Token{}, "", err
	}
	if !stands {
		return Token{}, "", fmt.Errorf("%w: user %d", ErrPasswordChanged, userID)
	}
	id, err := s.insertToken(ctx, tx, lifeRule{}, userID, TokenSession, HashToken(secret), revokeHashOf(secret), expires, KeyOptions{Label: label, Factor: factor}, false)
	if err != nil {
		return Token{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return Token{}, "", fmt.Errorf("store: session of user %d: %w", userID, err)
	}
	t, _, err := s.Token(ctx, id)
	return t, secret, err
}

// AddTokenHash creates a token whose secret the caller holds, as the
// bootstrap does with MASSIMO_API_TOKEN; an integration's user is
// ErrIntegrationUser, as with AddToken. The store never sees the
// secret, so the row keeps no revoke code's hash.
func (s *Store) AddTokenHash(ctx context.Context, userID int64, kind, label, hash string, expires time.Time) (Token, error) {
	return s.addTokenHash(ctx, userID, kind, hash, "", expires, KeyOptions{Label: label}, false)
}

// addTokenHash is AddTokenHash, with the hash of the token's revoke code,
// "" for none, its label, the key that made it, 0 for none, its exclusion
// from the idle limit and its second factor's mark in opts (KeyOptions;
// the maker and the exclusion a key's alone), and addToken's
// ofIntegration. A maker that is no live API key
// under the rule alive is ErrNoToken, and nothing is made: the check and
// the insert are one statement, so that a request whose bearer was let in
// before its revoke, and makes its key after it, leaves no live key
// naming a revoked maker that no later revoke would reach.
func (s *Store) addTokenHash(ctx context.Context, userID int64, kind, hash, revokeHash string, expires time.Time, opts KeyOptions, ofIntegration bool) (Token, error) {
	if err := s.writable(); err != nil {
		return Token{}, err
	}
	r, err := s.rule(ctx, s.now())
	if err != nil {
		return Token{}, err
	}
	id, err := s.insertToken(ctx, s.db, r, userID, kind, hash, revokeHash, expires, opts, ofIntegration)
	if err != nil {
		return Token{}, err
	}
	t, _, err := s.Token(ctx, id)
	return t, err
}

// insertToken is addTokenHash's checks and insert in q, the database or a
// transaction, and returns the token's id. Its maker, where opts name
// one, is checked under the rule r, read before (rule reads through
// s.db); a token without a maker needs none, and takes the zero rule.
func (s *Store) insertToken(ctx context.Context, q interface {
	queryer
	execer
}, r lifeRule, userID int64, kind, hash, revokeHash string, expires time.Time, opts KeyOptions, ofIntegration bool) (int64, error) {
	if kind != TokenSession && kind != TokenAPI {
		return 0, fmt.Errorf("store: token kind %q", kind)
	}
	if !ofIntegration {
		if err := noWayIn(ctx, q, "id = ?", userID); err != nil {
			return 0, err
		}
	}
	madeBy, makerHash, exempt, allowed, manages := opts.MadeBy, "", opts.IdleExempt, prefixesText(opts.AllowedFrom), opts.ManagesUsers
	// held is the token that must still live for the insert: the maker.
	// Only an API key is recorded as one (made_by, D5-A).
	held, heldKind := madeBy, TokenAPI
	if opts.Maker.ID != 0 {
		if opts.Maker.hash == "" {
			return 0, fmt.Errorf("%w: the maker %d was read without its secret", ErrNoToken, opts.Maker.ID)
		}
		held, heldKind, makerHash, madeBy = opts.Maker.ID, opts.Maker.Kind, opts.Maker.hash, 0
		if heldKind == TokenAPI {
			madeBy = held
		}
	}
	if kind != TokenAPI {
		madeBy, held, makerHash, exempt, allowed, manages = 0, 0, "", false, nil, false
	}
	if manages && allowed == nil {
		return 0, ErrSwitchNeedsFrom
	}
	bind := opts.BindKey
	if kind != TokenAPI {
		bind = ""
	}
	if bind != "" && (allowed != nil || manages) {
		return 0, ErrBindWithList
	}
	args := append([]any{newUUID(), userID, kind, hash, opts.Label, s.nowText(), nullTime(expires), s.nodeID, nullID(madeBy), exempt, nullText(revokeHash), allowed, manages, nullText(bind), opts.Factor, held, held, heldKind,
		makerHash, makerHash}, r.args()...)
	res, err := q.ExecContext(ctx, `INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, expires_at, origin, made_by, idle_exempt, revoke_hash, allowed_from, manages_users, bind_key, factor)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ? WHERE ? = 0 OR EXISTS (SELECT 1`+tokenJoins+` WHERE t.id = ? AND t.kind = ? AND (? = '' OR t.hash = ?) AND `+alive+`)`, args...)
	if err != nil {
		return 0, fmt.Errorf("store: add token: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, fmt.Errorf("%w: the maker %d is no live token", ErrNoToken, held)
	}
	id, _ := res.LastInsertId()
	return id, nil
}

// Token returns a token by identifier, revoked or not.
func (s *Store) Token(ctx context.Context, id int64) (Token, bool, error) {
	t, err := scanToken(s.db.QueryRowContext(ctx, `SELECT `+tokenColumns+` FROM tokens t WHERE t.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, false, nil
	}
	if err != nil {
		return Token{}, false, fmt.Errorf("store: token %d: %w", id, err)
	}
	return t, true, nil
}

// TokenByHash finds a live token by the hash of its secret, under the
// rule alive at the store's now: not revoked, not past its end, not an
// API key ended unused, its user not removed, and for a session made
// from a key, the key neither revoked, past its end nor ended unused;
// the token comes with its life (Token.EndsAt). An ended key is so
// refused before its use is written, and its use never brings it back
// (AP KeyLife, D6-A).
func (s *Store) TokenByHash(ctx context.Context, hash string) (Token, bool, error) {
	return s.liveToken(ctx, `t.hash = ?`, hash)
}

// KeyByHash finds the API key of a hash that is not revoked, whatever
// else of its life (ended by a date or unused, its user disabled or
// removed), with its life under the rule at the store's now; ok is false
// for none. The server finds the settings file's key by it (settingsKey),
// so that what it refuses for that key holds in every state of it (AP
// KeyLife, D3-A).
func (s *Store) KeyByHash(ctx context.Context, hash string) (Token, bool, error) {
	r, err := s.rule(ctx, s.now())
	if err != nil {
		return Token{}, false, err
	}
	t, err := scanToken(s.db.QueryRowContext(ctx, `SELECT `+tokenColumns+` FROM tokens t WHERE t.hash = ? AND t.kind = ? AND t.deleted_at IS NULL`, hash, TokenAPI))
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, false, nil
	}
	if err != nil {
		return Token{}, false, fmt.Errorf("store: key: %w", err)
	}
	r.apply(&t)
	return t, true, nil
}

// TokenAlive returns a token by identifier while it lives, under the rule
// TokenByHash holds to, with its life; ok is false for one that does not,
// and for none. The event stream asks it at each keep-alive (the
// server's stillAdmitted).
func (s *Store) TokenAlive(ctx context.Context, id int64) (Token, bool, error) {
	return s.liveToken(ctx, `t.id = ?`, id)
}

// TokenAliveAs returns the token t, as TokenByHash gave it, while it
// lives under the rule TokenByHash holds to and still holds the secret
// it was let in with, with its life; ok is false for one that does not,
// one given a new secret since (RekeyToken, AP KeyLife, Block 5) among
// them, and for one read without its secret. The event stream asks it
// at each keep-alive (the server's stillAdmitted), so that a stream
// opened with a key's old secret, or a ticket taken with it, ends at a
// new secret as at a revoke.
func (s *Store) TokenAliveAs(ctx context.Context, t Token) (Token, bool, error) {
	if t.hash == "" {
		return Token{}, false, nil
	}
	return s.liveToken(ctx, `t.id = ? AND t.hash = ?`, t.ID, t.hash)
}

// liveToken is the token where (of t, with its arguments args) selects,
// while it lives under the rule alive at the store's now, with its life,
// and for a session made from a key with the key's list of addresses.
func (s *Store) liveToken(ctx context.Context, where string, args ...any) (Token, bool, error) {
	r, err := s.rule(ctx, s.now())
	if err != nil {
		return Token{}, false, err
	}
	t, err := scanToken(s.db.QueryRowContext(ctx, `SELECT `+liveTokenColumns+tokenJoins+` WHERE `+where+` AND `+alive,
		append(args, r.args()...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, false, nil
	}
	if err != nil {
		return Token{}, false, fmt.Errorf("store: token: %w", err)
	}
	r.apply(&t)
	return t, true, nil
}

// TokenEnded reports whether hash is the hash of a token the store issued
// that has ended by now, the rule alive no longer holding for it: revoked
// (deleted_at: a logout, a revoke, a removed user's tokens), past its end
// (expires_at), an API key ended unused (the idle limit), its user
// removed, or a session made from a key that was revoked, is past its end
// or ended unused. A live token, and a hash no token has, are not. The server asks it of a token it refuses, so that one it issued
// and that ended, which a client may still send, does not count toward
// the address's lockout as a guess does: a guessed secret never hits the
// hash of a token that was issued (docs/api-v1.md, "Authentication").
func (s *Store) TokenEnded(ctx context.Context, hash string, now time.Time) (bool, error) {
	end, _, err := s.TokenEnding(ctx, hash, now)
	return end != NotEnded, err
}

// TokenEnd is how a token that is not live ended, as TokenEnding says it.
type TokenEnd int

const (
	// NotEnded: the token is live, or no token the store issued has the hash.
	NotEnded TokenEnd = iota
	// Ended: the token ended in any way TokenEnded names.
	Ended
	// Moved: the session ended because an exchange of its handover token
	// took it over at the home address (handed_over HandedOverMoved; AP
	// ServerTrust, Block 17, D63-A). It is also Ended in every way that
	// matters for the lockout and for a use: it is revoked.
	Moved
)

// TokenEnding is TokenEnded with the way the token ended, and its id: Moved for a
// session that an exchange of its handover token ended, Ended for any
// other end, NotEnded for a live token and for a hash no token has. The
// mark is read only where the token is not live: a row is marked in the
// transaction that revokes it, and a revoked row is never live again, so
// a mark never lets a token in. No store code deletes a token row, so the
// mark lasts as long as the row (docs/store.md, "A session taken to the home address").
func (s *Store) TokenEnding(ctx context.Context, hash string, now time.Time) (TokenEnd, int64, error) {
	r, err := s.rule(ctx, now)
	if err != nil {
		return NotEnded, 0, err
	}
	var id int64
	var handedOver int
	err = s.db.QueryRowContext(ctx, `SELECT t.id, t.handed_over`+tokenJoins+` WHERE t.hash = ? AND NOT `+alive,
		append([]any{hash}, r.args()...)...).Scan(&id, &handedOver)
	if errors.Is(err, sql.ErrNoRows) {
		return NotEnded, 0, nil
	}
	if err != nil {
		return NotEnded, 0, fmt.Errorf("store: ended token: %w", err)
	}
	if handedOver == HandedOverMoved {
		return Moved, id, nil
	}
	return Ended, id, nil
}

// Tokens lists a user's live tokens, oldest first, each with its life
// under the rule alive at the store's now: a session under the rule, so
// one made from a key only while the key lives, and a key while it is not
// revoked, ended or not, so that it can still be revoked; an ended key
// says why (Token.Ended, AP KeyLife, D6-A).
func (s *Store) Tokens(ctx context.Context, userID int64) ([]Token, error) {
	r, err := s.rule(ctx, s.now())
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+tokenColumns+tokenJoins+` WHERE t.user_id = ? AND t.deleted_at IS NULL AND (t.kind = ? OR `+alive+`) ORDER BY t.id`,
		append([]any{userID, TokenAPI}, r.args()...)...)
	if err != nil {
		return nil, fmt.Errorf("store: tokens: %w", err)
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		t, err := scanToken(rows)
		if err != nil {
			return nil, fmt.Errorf("store: tokens: %w", err)
		}
		r.apply(&t)
		out = append(out, t)
	}
	return out, rows.Err()
}

// RevokeToken revokes a token not revoked yet, and for a key the live
// sessions made from it and its heirs, the keys it made and theirs
// (revokeHeirs); what each subscribed to push goes with it. It returns
// the heirs it revoked, oldest first, [] for none; ErrNoToken when there
// is no such token, or it is revoked already.
func (s *Store) RevokeToken(ctx context.Context, id int64) ([]int64, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	defer tx.Rollback()
	heirs, err := s.revokeToken(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	return heirs, nil
}

// revokeToken is RevokeToken within tx, which RevokeByCode shares, so
// that a revoke by code ends what a revoke ends, the heirs included.
func (s *Store) revokeToken(ctx context.Context, tx *sql.Tx, id int64) ([]int64, error) {
	now := s.nowText()
	res, err := tx.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE id = ? AND deleted_at IS NULL`, now, s.nodeID, id)
	if err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("%w: %d", ErrNoToken, id)
	}
	if err := revokeSessionsOf(ctx, tx, id, now, s.nodeID); err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	// What the token subscribed to push goes with it.
	if err := removePushSubscriptions(ctx, tx, 0, id); err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	heirs, err := s.revokeHeirs(ctx, tx, `?`, []any{id}, now)
	if err != nil {
		return nil, fmt.Errorf("store: token %d: %w", id, err)
	}
	return heirs, nil
}

// revokeHeirs revokes in tx the heirs of the tokens roots selects (an SQL
// list or SELECT of ids, with its args): the keys made by them (made_by),
// and theirs, followed from key to key in any state, so that a key past
// its end, or one a binary before migration 0101 revoked alone, passes
// the revoke on (AP KeyLife, D5-A); each not revoked yet is revoked with
// its sessions and what they and it subscribed to push. The settings
// file's key, by the hash Bootstrap last applied, is passed over, and so
// are the keys it made: whoever made it, it goes with no other key's
// revoke nor its maker's user's removal, as the API revokes it neither
// (MobileApp.D86-A, D89-A). The tokens spare names are passed over the
// same way (RevokeOtherTokens). It returns those it revoked, oldest
// first, [] for none.
func (s *Store) revokeHeirs(ctx context.Context, tx *sql.Tx, roots string, args []any, now string, spare ...int64) ([]int64, error) {
	file := s.settingsHash()
	spared := "0" // no token has the id 0
	for _, id := range spare {
		spared += ", " + strconv.FormatInt(id, 10)
	}
	rows, err := tx.QueryContext(ctx, `WITH RECURSIVE heirs(id) AS (SELECT id FROM tokens WHERE made_by IN (`+roots+`) AND hash <> ? AND id NOT IN (`+spared+`)
		UNION SELECT t.id FROM tokens t JOIN heirs h ON t.made_by = h.id WHERE t.hash <> ? AND t.id NOT IN (`+spared+`))
		SELECT t.id FROM tokens t JOIN heirs h ON h.id = t.id WHERE t.deleted_at IS NULL ORDER BY t.id`, append(args, file, file)...)
	if err != nil {
		return nil, fmt.Errorf("heirs: %w", err)
	}
	heirs := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("heirs: %w", err)
		}
		heirs = append(heirs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("heirs: %w", err)
	}
	for _, id := range heirs {
		if _, err := tx.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE id = ? AND deleted_at IS NULL`, now, s.nodeID, id); err != nil {
			return nil, fmt.Errorf("heir %d: %w", id, err)
		}
		if err := revokeSessionsOf(ctx, tx, id, now, s.nodeID); err != nil {
			return nil, fmt.Errorf("heir %d: %w", id, err)
		}
		if err := removePushSubscriptions(ctx, tx, 0, id); err != nil {
			return nil, fmt.Errorf("heir %d: %w", id, err)
		}
	}
	return heirs, nil
}

// settingsHash is the hash of the settings file's token that Bootstrap
// last applied, "" for none and before it ran (the command line runs it
// never).
func (s *Store) settingsHash() string {
	if h := s.fileHash.Load(); h != nil {
		return *h
	}
	return ""
}

// RevokeByCode revokes, as RevokeToken does, the token whose revoke
// code is code (RevokeCode), a key's sessions and heirs with it, and
// returns it as it was before with the heirs it revoked, oldest first,
// [] for none; ok false where none matched: no row of that code, one
// revoked already, or the settings file's key, by the hash Bootstrap last
// applied (settingsHash), which no revoke ends. A token past its end, an
// API key's end date (AP KeyLife, Block 4) among them, and an API key
// ended unused, which an end leaves unrevoked (D6-A), are revoked all the
// same, so that what its revoke ends goes with it: the code is matched on
// deleted_at alone, not under the rule alive. The
// code is looked up by a plain read first, so that one that matches
// nothing, which anyone may post, takes no write transaction; a match is
// read again inside it.
func (s *Store) RevokeByCode(ctx context.Context, code string) (Token, []int64, bool, error) {
	const live = `SELECT ` + tokenColumns + ` FROM tokens t WHERE t.revoke_hash = ? AND t.deleted_at IS NULL AND t.hash <> ?`
	hash, keep := HashToken(code), s.settingsHash()
	if _, err := scanToken(s.db.QueryRowContext(ctx, live, hash, keep)); errors.Is(err, sql.ErrNoRows) {
		return Token{}, nil, false, nil
	} else if err != nil {
		return Token{}, nil, false, fmt.Errorf("store: revoke by code: %w", err)
	}
	if err := s.writable(); err != nil {
		return Token{}, nil, false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Token{}, nil, false, fmt.Errorf("store: revoke by code: %w", err)
	}
	defer tx.Rollback()
	t, err := scanToken(tx.QueryRowContext(ctx, live, hash, keep))
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, nil, false, nil // revoked meanwhile
	}
	if err != nil {
		return Token{}, nil, false, fmt.Errorf("store: revoke by code: %w", err)
	}
	heirs, err := s.revokeToken(ctx, tx, t.ID)
	if err != nil {
		return Token{}, nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return Token{}, nil, false, fmt.Errorf("store: token %d: %w", t.ID, err)
	}
	return t, heirs, true, nil
}

// revokeSessionsOf revokes the live sessions made from the key keyID,
// and what they subscribed to push.
func revokeSessionsOf(ctx context.Context, tx execer, keyID int64, now, node string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE token_id IN (SELECT id FROM tokens WHERE parent_id = ? AND deleted_at IS NULL)`, keyID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE parent_id = ? AND deleted_at IS NULL`, now, node, keyID)
	return err
}

// RekeyToken gives the live API key id a new secret, and returns the key
// with its life under the rule alive and the secret, shown once and never
// stored (AP KeyLife, Block 5; MobileApp.D76-A). The key keeps its row,
// so its id, label, end date, exclusion from the idle limit, maker and
// heirs stay, and so do its last use and its making; secret_at is written
// now, so that the idle clock, which counts from the latest of the three,
// starts again (AP KeyLife, D12-A, D16-A); its hash and the hash of its
// revoke code are replaced in one transaction, the new secret's code then ending the key and its
// heirs (RevokeByCode). The old hash is kept in a revoked row of its own,
// an API key of the key's user and label, made and revoked now, since the
// hash is unique and a revoked row keeps its hash: a client still sending
// the old secret is so a token that ended (TokenEnded), not a guess that
// counts toward the lockout (MobileApp.D64-A); the old secret's revoke
// code moves onto that row too, so that it matches only a revoked row and
// ends nothing, as a code taken already. Every session of the key (a key
// has one at a time, AddKeySession) is revoked with what it subscribed to
// push, and so is what the key itself subscribed, since no session made
// from the key may give it a new secret (AP KeyLife, D9-A):
// whoever held the old secret holds nothing. ErrNoToken where id is no
// live API key: none, a session, revoked, past its end date or ended
// unused; ErrSettingsKey where it is the settings file's key, by the hash
// Bootstrap last applied, whose secret is the file's: the next start
// would not add it back, its hash being taken by the old secret's row
// (D3-A); ErrIntegrationUser where it is an integration's key, which the
// integration learns by its approval's code alone; ErrKeyKept where kept
// is false and the key, as the transaction reads it, is kept from the
// idle limit (AP KeyLife, D10-A: kept says the caller manages the key's
// user), so that a key kept by another request after the caller's read
// is judged. factor says that the token asking for the new secret is
// marked as having passed the second factor, which the key's mark then
// follows, whatever it was: the new secret is that caller's (AP
// SecondFactor, D61-A, D77-A). A refusal changes nothing. Who may give a
// key a new secret is the caller's question (the server's).
func (s *Store) RekeyToken(ctx context.Context, id int64, kept, factor bool) (Token, string, error) {
	return s.RekeyTokenAs(ctx, Token{}, id, kept, factor)
}

// RekeyTokenAs is RekeyToken for a request that bearer let in: one that
// has ended by the time of the write gives no new secret,
// ErrBearerEnded. A zero bearer is none.
func (s *Store) RekeyTokenAs(ctx context.Context, bearer Token, id int64, kept, factor bool) (Token, string, error) {
	if err := s.writable(); err != nil {
		return Token{}, "", err
	}
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	r, err := s.rule(ctx, s.now()) // before the transaction, which holds the store's one connection
	if err != nil {
		return Token{}, "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	defer tx.Rollback()
	if err := s.bearerLives(ctx, tx, r, bearer); err != nil {
		return Token{}, "", err
	}
	t, err := scanToken(tx.QueryRowContext(ctx, `SELECT `+tokenColumns+tokenJoins+` WHERE t.id = ? AND t.kind = ? AND `+alive,
		append([]any{id, TokenAPI}, r.args()...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, "", fmt.Errorf("%w: no live API key %d", ErrNoToken, id)
	}
	if err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	if file := s.settingsHash(); file != "" && t.hash == file {
		return Token{}, "", fmt.Errorf("%w: key %d", ErrSettingsKey, id)
	}
	if t.IdleExempt && !kept {
		return Token{}, "", fmt.Errorf("%w: key %d", ErrKeyKept, id)
	}
	var integration sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT integration_id FROM users WHERE id = ?`, t.UserID).Scan(&integration); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	if integration.Valid {
		return Token{}, "", fmt.Errorf("%w: its key %d takes no new secret; revoked, the integration registers again", ErrIntegrationUser, id)
	}
	// The old secret's revoke code, NULL for a key made before the store
	// kept codes, moves with its hash onto the revoked row below.
	var oldRevoke sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT revoke_hash FROM tokens WHERE id = ?`, id).Scan(&oldRevoke); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	now := s.nowText()
	// The key's row first: revoke_hash is unique where it is not NULL
	// (tokens_revoke), so the old code is free for the revoked row once
	// the new secret's has replaced it.
	// secret_at with it: the new secret counts as a use for the idle
	// limit, the last use and its address kept (AP KeyLife, D12-A, D16-A).
	res, err := tx.ExecContext(ctx, `UPDATE tokens SET hash = ?, revoke_hash = ?, secret_at = ?, factor = ?, origin = ?, version = version + 1 WHERE id = ? AND deleted_at IS NULL`,
		HashToken(secret), revokeHashOf(secret), now, factor, s.nodeID, id)
	if err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Token{}, "", fmt.Errorf("%w: no live API key %d", ErrNoToken, id)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, deleted_at, revoke_hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), t.UserID, TokenAPI, t.hash, t.Label, now, s.nodeID, now, oldRevoke); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: the old secret's row: %w", id, err)
	}
	if err := revokeSessionsOf(ctx, tx, id, now, s.nodeID); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	if err := removePushSubscriptions(ctx, tx, 0, id); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Token{}, "", fmt.Errorf("store: new secret of key %d: %w", id, err)
	}
	// The key as the transaction left it, from the row it read: no read
	// after the commit, whose failure would answer an error for a key
	// whose new secret nobody then knows.
	t.hash, t.Version, t.RevokeKept, t.Factor = HashToken(secret), t.Version+1, true, factor
	t.SecretAt = parseTime(sql.NullString{String: now, Valid: true})
	r.apply(&t)
	return t, secret, nil
}

// AddKeySession makes a session from the live API key keyID, with a
// label and an end, and returns it with the secret, shown once: the
// session names the key, and the key's earlier sessions are revoked,
// so that a key has one live session at a time. ErrNoToken where the key
// is not a live API key under the rule alive: none, revoked, past its end
// or ended unused; ErrIntegrationUser where its user is an integration's,
// which makes no session. It names the key by its id alone, whatever its
// secret; a request's bearer goes to AddKeySessionAs.
func (s *Store) AddKeySession(ctx context.Context, keyID int64, label string, expires time.Time) (Token, string, error) {
	return s.addKeySession(ctx, keyID, "", label, expires)
}

// AddKeySessionAs is AddKeySession of key, the API key a request was let
// in with, as TokenByHash gave it: the session is made only while the key
// still holds the secret the request was let in with, so that a request
// let in with a secret a new one has replaced since (RekeyToken, AP
// KeyLife, Block 5) makes none, ErrNoToken, as for a key revoked
// meanwhile. A key read without its secret makes none either.
func (s *Store) AddKeySessionAs(ctx context.Context, key Token, label string, expires time.Time) (Token, string, error) {
	if key.hash == "" {
		return Token{}, "", fmt.Errorf("%w: key %d was read without its secret", ErrNoToken, key.ID)
	}
	return s.addKeySession(ctx, key.ID, key.hash, label, expires)
}

// addKeySession is AddKeySession, and with hash not "" AddKeySessionAs:
// the key keyID is taken only while its hash is hash.
func (s *Store) addKeySession(ctx context.Context, keyID int64, hash, label string, expires time.Time) (Token, string, error) {
	if err := s.writable(); err != nil {
		return Token{}, "", err
	}
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	r, err := s.rule(ctx, s.now()) // before the transaction, which holds the store's one connection
	if err != nil {
		return Token{}, "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Token{}, "", fmt.Errorf("store: session of key %d: %w", keyID, err)
	}
	defer tx.Rollback()
	var userID int64
	var factor bool
	err = tx.QueryRowContext(ctx, `SELECT t.user_id, t.factor`+tokenJoins+` WHERE t.id = ? AND t.kind = ? AND (? = '' OR t.hash = ?) AND `+alive,
		append([]any{keyID, TokenAPI, hash, hash}, r.args()...)...).Scan(&userID, &factor)
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, "", fmt.Errorf("%w: key %d", ErrNoToken, keyID)
	}
	if err != nil {
		return Token{}, "", fmt.Errorf("store: session of key %d: %w", keyID, err)
	}
	if err := noWayIn(ctx, tx, "id = ?", userID); err != nil {
		return Token{}, "", err
	}
	now := s.nowText()
	if err := revokeSessionsOf(ctx, tx, keyID, now, s.nodeID); err != nil {
		return Token{}, "", fmt.Errorf("store: session of key %d: %w", keyID, err)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, expires_at, origin, parent_id, revoke_hash, factor) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), userID, TokenSession, HashToken(secret), label, now, nullTime(expires), s.nodeID, keyID, revokeHashOf(secret), factor)
	if err != nil {
		return Token{}, "", fmt.Errorf("store: session of key %d: %w", keyID, err)
	}
	if err := tx.Commit(); err != nil {
		return Token{}, "", fmt.Errorf("store: session of key %d: %w", keyID, err)
	}
	id, _ := res.LastInsertId()
	t, _, err := s.Token(ctx, id)
	return t, secret, err
}

// RevokeSessions revokes every live session of a user, as a password
// set by someone else does; API keys stay.
func (s *Store) RevokeSessions(ctx context.Context, userID int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	return s.revokeSessions(ctx, s.db, userID)
}

// revokeSessions is RevokeSessions in q, the database or a transaction.
func (s *Store) revokeSessions(ctx context.Context, q execer, userID int64) error {
	if _, err := q.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE user_id = ? AND kind = ? AND deleted_at IS NULL`, s.nowText(), s.nodeID, userID, TokenSession); err != nil {
		return fmt.Errorf("store: sessions of %d: %w", userID, err)
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE token_id IN (SELECT id FROM tokens WHERE user_id = ? AND kind = ? AND deleted_at IS NOT NULL)`, userID, TokenSession); err != nil {
		return fmt.Errorf("store: sessions of %d: %w", userID, err)
	}
	return nil
}

// RevokeOtherTokens ends every session and API key of a user but the
// token keep, the calling one, in one transaction, for the enrolment's
// "end the others" (AP SecondFactor, D23-A). Where keep is a session made
// from a key, the key is kept with it, since the session lives only while
// it does. The settings file's key stays too, as no revoke ends it
// (revokeHeirs). The keys the ended ones made, and theirs, of any user,
// end with them (AP KeyLife, D5-A), the kept ones passed over; what each
// ended token subscribed to push goes with it. It returns the ids it
// ended, ascending. ErrNoToken, and nothing ended, where keep is no token
// of the user that is not revoked.
func (s *Store) RevokeOtherTokens(ctx context.Context, userID, keep int64) ([]int64, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	failed := func(err error) ([]int64, error) {
		return nil, fmt.Errorf("store: other tokens of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	var parent sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT parent_id FROM tokens WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, keep, userID).Scan(&parent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %d is no token of user %d", ErrNoToken, keep, userID)
	}
	if err != nil {
		return failed(err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM tokens WHERE user_id = ? AND deleted_at IS NULL AND id NOT IN (?, ?) AND hash <> ? ORDER BY id`,
		userID, keep, parent.Int64, s.settingsHash())
	if err != nil {
		return failed(err)
	}
	var ended []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return failed(err)
		}
		ended = append(ended, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	now := s.nowText()
	roots, args := []string{}, []any{}
	for _, id := range ended {
		if _, err := tx.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE id = ?`, now, s.nodeID, id); err != nil {
			return failed(err)
		}
		if err := removePushSubscriptions(ctx, tx, 0, id); err != nil {
			return failed(err)
		}
		roots, args = append(roots, "?"), append(args, id)
	}
	if len(ended) > 0 {
		heirs, err := s.revokeHeirs(ctx, tx, strings.Join(roots, ", "), args, now, keep, parent.Int64)
		if err != nil {
			return failed(err)
		}
		ended = append(ended, heirs...)
		slices.Sort(ended)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return ended, nil
}

// TokenLife is what SetTokenLife changes of an API key's life; a nil
// field keeps what the key has.
type TokenLife struct {
	// IdleExempt keeps the key from the idle limit (true) or holds it to
	// it (false); an integration's key takes no exclusion (AP
	// MobileApp, D75).
	IdleExempt *bool
	// Expires is the key's end date (AP KeyLife, Block 4): a time after
	// the store's now sets or moves it, else ErrEndPassed; the zero time
	// removes it, the key then ending by the idle limit alone.
	Expires *time.Time
	// NoLater refuses, ErrEndLater, an Expires that moves the key's end
	// date later or removes it where the key has one (AP KeyLife,
	// D10-A): a condition of the write itself, so that an end set by
	// another request between the caller's read and this write is
	// judged, not the one the caller read. Setting an end on a key
	// without one, or an earlier one, stays open.
	NoLater bool
	// AllowedFrom holds the key to these addresses and CIDR ranges (AP
	// KeyLife v1.3, D44-A), an empty list to none, anywhere; the key's
	// sessions follow it at once.
	AllowedFrom *[]netip.Prefix
	// ManagesUsers switches the key to manage other users without the
	// password, or off (AP KeyLife v1.3, D26-A, D45-A).
	ManagesUsers *bool
	// By, where its ID is not 0, is the token the request was let in
	// with: one that has ended by the time of the write changes nothing,
	// ErrBearerEnded.
	By Token
}

// SetTokenLife changes the life of the API key id, its list of addresses
// and its switch among it (AP KeyLife v1.3, D44-A, D45-A), not revoked,
// ended or not, since a key kept from the idle limit, or whose end date
// is moved later or removed, lives again (AP KeyLife, D6-A), and returns
// it with
// its life under the rule at the store's now. ErrNoToken where there is
// no such key: none, a session or revoked; ErrSettingsKey where it is the
// settings file's key, by the hash Bootstrap last applied, whose life is
// the file's (D3-A); ErrIntegrationUser where an integration's key is to
// be kept from the idle limit; ErrEndPassed where the end date given has
// passed; ErrEndLater where life.NoLater is set and the end the row holds
// as it is written would move later or go; ErrSwitchNeedsFrom where the
// row as it is written would carry the switch without a list, the switch
// set on a key without one or the list removed while it is on. A
// refusal changes nothing. Who
// may change it is the caller's question (the server's, D4-A, D7-A,
// D10-A).
func (s *Store) SetTokenLife(ctx context.Context, id int64, life TokenLife) (Token, error) {
	if err := s.writable(); err != nil {
		return Token{}, err
	}
	if life.Expires != nil && endPassed(*life.Expires, s.now()) {
		return Token{}, fmt.Errorf("%w: %s", ErrEndPassed, formatTime(*life.Expires))
	}
	var integration sql.NullInt64
	var hash string
	err := s.db.QueryRowContext(ctx, `SELECT u.integration_id, t.hash FROM tokens t JOIN users u ON u.id = t.user_id WHERE t.id = ? AND t.kind = ? AND t.deleted_at IS NULL`,
		id, TokenAPI).Scan(&integration, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, fmt.Errorf("%w: key %d", ErrNoToken, id)
	}
	if err != nil {
		return Token{}, fmt.Errorf("store: token %d: %w", id, err)
	}
	if file := s.settingsHash(); file != "" && hash == file {
		return Token{}, fmt.Errorf("%w: key %d", ErrSettingsKey, id)
	}
	if life.IdleExempt != nil && *life.IdleExempt && integration.Valid {
		return Token{}, fmt.Errorf("%w: its key %d is held to the idle limit", ErrIntegrationUser, id)
	}
	var exempt, expires, allowed, manages any
	if life.IdleExempt != nil {
		exempt = *life.IdleExempt
	}
	if life.ManagesUsers != nil {
		manages = *life.ManagesUsers
	}
	if life.AllowedFrom != nil {
		allowed = prefixesText(*life.AllowedFrom)
	}
	if life.Expires != nil {
		expires = nullTime(*life.Expires)
	}
	// noLater: no end on the row, or a new end at or before it; times
	// compare as the text the store writes them in (formatTime).
	noLater := life.NoLater && life.Expires != nil
	// The switch is judged on the row as it is written, read in the
	// transaction that writes it: on, by this change or before it, with
	// the list as it will be (D45-A). The list is read, never filtered on,
	// as a content column is (rule_test.go).
	r, err := s.rule(ctx, s.now()) // before the transaction, which holds the store's one connection
	if err != nil {
		return Token{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Token{}, fmt.Errorf("store: token %d: %w", id, err)
	}
	defer tx.Rollback()
	if err := s.bearerLives(ctx, tx, r, life.By); err != nil {
		return Token{}, err
	}
	var on bool
	var from sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT manages_users, allowed_from FROM tokens WHERE id = ? AND kind = ? AND deleted_at IS NULL`, id, TokenAPI).Scan(&on, &from)
	if errors.Is(err, sql.ErrNoRows) {
		return Token{}, fmt.Errorf("%w: key %d", ErrNoToken, id)
	}
	if err != nil {
		return Token{}, fmt.Errorf("store: token %d: %w", id, err)
	}
	if life.ManagesUsers != nil {
		on = *life.ManagesUsers
	}
	if life.AllowedFrom != nil {
		from = sql.NullString{Valid: allowed != nil}
	}
	if on && !from.Valid {
		return Token{}, fmt.Errorf("%w: key %d", ErrSwitchNeedsFrom, id)
	}
	res, err := tx.ExecContext(ctx, `UPDATE tokens SET idle_exempt = coalesce(?, idle_exempt), expires_at = CASE WHEN ? THEN ? ELSE expires_at END,
		allowed_from = CASE WHEN ? THEN ? ELSE allowed_from END, manages_users = coalesce(?, manages_users),
		origin = ?, version = version + 1 WHERE id = ? AND kind = ? AND deleted_at IS NULL
		AND (NOT ? OR expires_at IS NULL OR (? IS NOT NULL AND ? <= expires_at))`,
		exempt, life.Expires != nil, expires, life.AllowedFrom != nil, allowed, manages, s.nodeID, id, TokenAPI, noLater, expires, expires)
	if err != nil {
		return Token{}, fmt.Errorf("store: token %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// The key read live in this transaction: its end refused.
		if noLater {
			return Token{}, fmt.Errorf("%w: key %d", ErrEndLater, id)
		}
		return Token{}, fmt.Errorf("%w: key %d", ErrNoToken, id)
	}
	if err := tx.Commit(); err != nil {
		return Token{}, fmt.Errorf("store: token %d: %w", id, err)
	}
	t, _, err := s.Token(ctx, id)
	if err != nil {
		return Token{}, err
	}
	r.apply(&t)
	return t, nil
}

// NoteRefusal records on a key's row the address and the time of a
// request of the key, or of a session made from it, that was refused for
// a missing or wrong signature or for an address outside its list (AP
// MobileApp v1.7, Block 22, D150-F): refused_from and refused_at, the
// store's now. The server calls it at most once a minute per key. The
// row's version is left as a use leaves it.
func (s *Store) NoteRefusal(ctx context.Context, keyID int64, from string) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET refused_from = ?, refused_at = ? WHERE id = ? AND kind = ?`,
		from, s.nowText(), keyID, TokenAPI); err != nil {
		return fmt.Errorf("store: key %d: refusal: %w", keyID, err)
	}
	return nil
}

// TouchToken records a use at now from an address and, for a session,
// moves its end to expires (zero keeps it); revokeHash, the hash of the
// token's revoke code, fills a row without one and leaves one written
// alone ("" writes none). The server calls it at most once an hour per
// token, and at the first use of a token without the hash; for a session
// made from a key it calls it for the key too, whose idle limit counts
// the session's use as its own (AP KeyLife, Block 3).
func (s *Store) TouchToken(ctx context.Context, id int64, from string, expires time.Time, revokeHash string) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET last_used_at = ?, last_used_from = ?, expires_at = coalesce(?, expires_at), revoke_hash = coalesce(revoke_hash, ?) WHERE id = ?`,
		s.nowText(), from, nullTime(expires), nullText(revokeHash), id); err != nil {
		return fmt.Errorf("store: token %d: %w", id, err)
	}
	return nil
}

// LiveToken is the token id while it lives under the rule TokenByHash
// holds to; false for one that does not: revoked, past its end, ended
// unused, or its user removed.
func (s *Store) LiveToken(ctx context.Context, id int64) (Token, bool, error) {
	return s.liveToken(ctx, `t.id = ?`, id)
}
