// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Push subscriptions (docs/store.md section 5): the browsers and
// apps a user's notifications go to by Web Push, each tied to the
// session or API key that subscribed, so that revoking it, or removing
// the user, removes the subscription. A row is removed, not marked: a
// subscription is bound to this server's VAPID key and is not
// replicated.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// VAPIDKey is the setting that holds the server's VAPID key pair (RFC
// 8292), made at its first use; GET /api/v1/settings does not show it.
const VAPIDKey = "push.vapid"

// ErrNoPushSubscription is the error of a subscription that does not
// exist, or is another user's, or is not the caller's own where only
// that may be removed.
var ErrNoPushSubscription = errors.New("store: no such push subscription")

// ErrPushLinkEnded is the error of a subscription made through an
// integration whose identity no longer acts for the subscription's user
// when it is written: the link ended after the call was let in.
var ErrPushLinkEnded = errors.New("store: the integration's user no longer acts for the subscription's user")

// ErrTooManyPushSubscriptions is the error of a new subscription for a
// user who already has MaxPushSubscriptionsPerUser.
var ErrTooManyPushSubscriptions = errors.New("store: the user has the most push subscriptions")

// MaxPushSubscriptionsPerUser is the most subscriptions one user keeps:
// the phones and browsers of one person fit well under it, and each
// subscription is one POST at every notification, so that a count
// without a bound lets a dead endpoint list hold the delivery slots.
// A subscription of a live known endpoint of the user's own is an update and
// always passes; rows that are not sent to (an ended session) do not count.
const MaxPushSubscriptionsPerUser = 16

// PushSubscription is one row of push_subscriptions.
type PushSubscription struct {
	ID       int64
	UUID     string
	UserID   int64
	TokenID  int64
	Endpoint string
	// P256dh and Auth are the subscriber's keys, base64url (RFC 8291).
	P256dh, Auth string
	Label        string
	CreatedAt    time.Time
	LastOKAt     time.Time // zero: none yet
	Failures     int
	// IdentityID is the integration's identity a row made through an
	// integration for one of its users was made through, and InstanceID
	// the installation id that call came with (migration 0104; AP
	// IntegrationLeftovers, D2-A): the end of that link removes the row.
	// They are 0 and "" for a row any other caller made, and where the
	// row's key is no key of the identity's integration
	// (pushIdentityCounts).
	IdentityID int64
	InstanceID string
}

// pushIdentityCounts is the condition, in a query of push_subscriptions
// p, of a row whose identity counts: its key is a key of the identity's
// integration, and the row's user is not the key's own, as for every row
// made through an integration for one of its users (an integration's
// users hold no keys). A binary before 0104 that gave a known endpoint to
// another caller left the identity and the installation id of the row's
// maker before: they name nothing of a caller through no integration,
// nor of the integration's own key without a user. Another user of the
// same integration keeps them, its maker's identity acting for another
// user than the row's.
const pushIdentityCounts = `EXISTS (SELECT 1 FROM user_identities i JOIN users ku ON ku.integration_id = i.integration_id JOIN tokens kt ON kt.user_id = ku.id
	WHERE i.id = p.identity_id AND kt.id = p.token_id AND kt.user_id <> p.user_id)`

// pushIdentityActs is the condition, in a query of push_subscriptions p,
// of a row whose identity still acts for its user: live, and acting as
// the row's user (liveIntegrationIdentity).
const pushIdentityActs = `EXISTS (SELECT 1 FROM user_identities WHERE id = p.identity_id AND effective_user_id = p.user_id AND integration_id IS NOT NULL
	AND ` + liveIntegrationIdentity + `)`

// pushColumns are a row's columns, its identity and its installation id
// only where the identity counts.
const pushColumns = `p.id, p.uuid, p.user_id, p.token_id, p.endpoint, p.p256dh, p.auth, p.label, p.created_at, p.last_ok_at, p.failures,
	CASE WHEN ` + pushIdentityCounts + ` THEN p.identity_id ELSE 0 END, CASE WHEN ` + pushIdentityCounts + ` THEN p.instance_id ELSE '' END`

func scanPush(row scanner) (PushSubscription, error) {
	var p PushSubscription
	var created, ok sql.NullString
	if err := row.Scan(&p.ID, &p.UUID, &p.UserID, &p.TokenID, &p.Endpoint, &p.P256dh, &p.Auth, &p.Label, &created, &ok, &p.Failures,
		&p.IdentityID, &p.InstanceID); err != nil {
		return PushSubscription{}, err
	}
	p.CreatedAt, p.LastOKAt = parseTime(created), parseTime(ok)
	return p, nil
}

// AddPushSubscription keeps a subscription, and reports whether it is
// new: a new row, or the row of its endpoint, which then belongs to the
// user and token given, with the keys and label given, its delivery
// record cleared. Its identity and installation id are p's in both:
// those of a call through an integration for one of its users, none for
// any other caller. An identity that no longer acts for p's user, the
// link ended since the call was let in, is ErrPushLinkEnded, read in the
// transaction that writes the row, so that the end of a link does not
// fall between. A new row for a user who has MaxPushSubscriptionsPerUser
// is ErrTooManyPushSubscriptions, whether it is made, moved from
// another user's or revived from an ended session of the user's own;
// the user's own live row of a known endpoint is updated whatever the
// count. Only rows that are sent to (PushSubscriptions)
// count.
func (s *Store) AddPushSubscription(ctx context.Context, p PushSubscription) (PushSubscription, bool, error) {
	if err := s.writable(); err != nil {
		return PushSubscription{}, false, err
	}
	// The store has one connection: the rule is read before the
	// transaction takes it.
	rule, err := s.rule(ctx, s.now())
	if err != nil {
		return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
	}
	defer tx.Rollback()
	if p.IdentityID != 0 {
		var acts bool
		if err := tx.QueryRowContext(ctx, `SELECT `+pushIdentityActs+` FROM (SELECT ? AS identity_id, ? AS user_id) p`, p.IdentityID, p.UserID).Scan(&acts); err != nil {
			return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
		}
		if !acts {
			return PushSubscription{}, false, fmt.Errorf("%w: identity %d, user %d", ErrPushLinkEnded, p.IdentityID, p.UserID)
		}
	}
	// full refuses a row that would be the user's beyond the cap. It
	// counts in the transaction that writes, so that two calls at once
	// do not both pass the last place, and only the rows PushSubscriptions
	// sends to (alive tokens), so that the cap and the sending agree.
	full := func() error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions p JOIN tokens t ON t.id = p.token_id
			JOIN users u ON u.id = p.user_id LEFT JOIN tokens k ON k.id = t.parent_id WHERE `+alive+` AND p.user_id = ?`,
			append(rule.args(), p.UserID)...).Scan(&n); err != nil {
			return fmt.Errorf("store: add push subscription: %w", err)
		}
		if n >= MaxPushSubscriptionsPerUser {
			return fmt.Errorf("%w: user %d has %d", ErrTooManyPushSubscriptions, p.UserID, n)
		}
		return nil
	}
	var id, owner, ownLive int64
	created := false
	err = tx.QueryRowContext(ctx, `SELECT id, user_id FROM push_subscriptions WHERE endpoint = ?`, p.Endpoint).Scan(&id, &owner)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := full(); err != nil {
			return PushSubscription{}, false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO push_subscriptions (uuid, user_id, token_id, endpoint, p256dh, auth, label, created_at, identity_id, instance_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			newUUID(), p.UserID, p.TokenID, p.Endpoint, p.P256dh, p.Auth, p.Label, s.nowText(), nullID(p.IdentityID), p.InstanceID)
		if err != nil {
			return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
		}
		id, _ = res.LastInsertId()
		created = true
	case err != nil:
		return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
	default:
		// A row of another user moves to this one, and a row of this
		// user's that is not counted (its session ended) comes back to
		// life: either counts as new. Only a live row of the user's own
		// is updated whatever the count.
		counted := false
		if owner == p.UserID {
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions p JOIN tokens t ON t.id = p.token_id
				JOIN users u ON u.id = p.user_id LEFT JOIN tokens k ON k.id = t.parent_id WHERE `+alive+` AND p.id = ?`,
				append(rule.args(), id)...).Scan(&ownLive); err != nil {
				return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
			}
			counted = ownLive > 0
		}
		if !counted {
			if err := full(); err != nil {
				return PushSubscription{}, false, err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE push_subscriptions SET user_id = ?, token_id = ?, p256dh = ?, auth = ?, label = ?, last_ok_at = NULL, failures = 0,
			identity_id = ?, instance_id = ? WHERE id = ?`,
			p.UserID, p.TokenID, p.P256dh, p.Auth, p.Label, nullID(p.IdentityID), p.InstanceID, id); err != nil {
			return PushSubscription{}, false, fmt.Errorf("store: push subscription %d: %w", id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return PushSubscription{}, false, fmt.Errorf("store: add push subscription: %w", err)
	}
	got, _, err := s.PushSubscription(ctx, id)
	return got, created, err
}

// PushSubscription returns a subscription by identifier.
func (s *Store) PushSubscription(ctx context.Context, id int64) (PushSubscription, bool, error) {
	p, err := scanPush(s.db.QueryRowContext(ctx, `SELECT `+pushColumns+` FROM push_subscriptions p WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return PushSubscription{}, false, nil
	}
	if err != nil {
		return PushSubscription{}, false, fmt.Errorf("store: push subscription %d: %w", id, err)
	}
	return p, true, nil
}

// PushSubscriptions lists a user's subscriptions, oldest first; with
// userID 0, every subscription that may be sent to: its token alive (the
// rule of tokens.go: neither revoked, past its end nor ended unused, its
// user not removed, and a session made from a key only while the key is
// neither), its user neither disabled nor expired.
func (s *Store) PushSubscriptions(ctx context.Context, userID int64) ([]PushSubscription, error) {
	now := s.now()
	r, err := s.rule(ctx, now)
	if err != nil {
		return nil, err
	}
	q := `SELECT ` + pushColumns + `, ` + alive + `, u.disabled, u.expires_at
		FROM push_subscriptions p JOIN tokens t ON t.id = p.token_id JOIN users u ON u.id = p.user_id LEFT JOIN tokens k ON k.id = t.parent_id`
	args := r.args()
	if userID != 0 {
		q += ` WHERE p.user_id = ?`
		args = append(args, userID)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY p.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: push subscriptions: %w", err)
	}
	defer rows.Close()
	out := []PushSubscription{}
	for rows.Next() {
		var p PushSubscription
		var created, ok, userEnd sql.NullString
		var tokenAlive, disabled bool
		if err := rows.Scan(&p.ID, &p.UUID, &p.UserID, &p.TokenID, &p.Endpoint, &p.P256dh, &p.Auth, &p.Label, &created, &ok, &p.Failures,
			&p.IdentityID, &p.InstanceID, &tokenAlive, &disabled, &userEnd); err != nil {
			return nil, fmt.Errorf("store: push subscriptions: %w", err)
		}
		p.CreatedAt, p.LastOKAt = parseTime(created), parseTime(ok)
		live := tokenAlive && !disabled && !ended(parseTime(userEnd), now)
		if userID != 0 || live {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}

// ended says whether an end, zero for none, has passed at now.
func ended(end, now time.Time) bool { return !end.IsZero() && !now.Before(end) }

// DeletePushSubscription removes one of a user's subscriptions, with
// identityID not 0 only one made through that identity of an integration,
// where its identity counts (pushIdentityCounts): a call through an
// integration for one of its users removes only those (AP
// IntegrationLeftovers, D3-A). ErrNoPushSubscription when the user has
// none of that identifier so made.
func (s *Store) DeletePushSubscription(ctx context.Context, userID, identityID, id int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	q, args := `DELETE FROM push_subscriptions AS p WHERE p.id = ? AND p.user_id = ?`, []any{id, userID}
	if identityID != 0 {
		q, args = q+` AND p.identity_id = ? AND `+pushIdentityCounts, append(args, identityID)
	}
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("store: push subscription %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: %d", ErrNoPushSubscription, id)
	}
	return nil
}

// RemovePushSubscription removes a subscription whoever's it is, as a
// push service that answers 404 or 410 asks.
func (s *Store) RemovePushSubscription(ctx context.Context, id int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ?`, id); err != nil {
		return fmt.Errorf("store: push subscription %d: %w", id, err)
	}
	return nil
}

// DeleteOwnPushSubscription removes one of a user's subscriptions made
// with the token tokenID or with the other token of its key's line: the
// key a session tokenID was made from, or a session made from a key
// tokenID (AP SubscriptionRemoval, D1-A). That includes a session that
// has ended without being revoked, whose subscriptions are not sent to
// and go at the key's next session: the key may remove them first, as
// it may its live session's. It is one statement, so that
// a subscription its endpoint gives to another caller meanwhile is not
// removed. ErrNoPushSubscription when the user has none of that
// identifier so made.
func (s *Store) DeleteOwnPushSubscription(ctx context.Context, userID, tokenID, id int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ? AND user_id = ?
		AND (token_id = ? OR token_id = (SELECT parent_id FROM tokens WHERE id = ?) OR token_id IN (SELECT id FROM tokens WHERE parent_id = ?))`,
		id, userID, tokenID, tokenID, tokenID)
	if err != nil {
		return fmt.Errorf("store: push subscription %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: %d", ErrNoPushSubscription, id)
	}
	return nil
}

// NotePushResult records a delivery: one the push service took clears
// the failures and sets last_ok_at, one it did not counts a failure.
func (s *Store) NotePushResult(ctx context.Context, id int64, ok bool) error {
	if err := s.writable(); err != nil {
		return err
	}
	q, args := `UPDATE push_subscriptions SET failures = failures + 1 WHERE id = ?`, []any{id}
	if ok {
		q, args = `UPDATE push_subscriptions SET last_ok_at = ?, failures = 0 WHERE id = ?`, []any{s.nowText(), id}
	}
	if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("store: push subscription %d: %w", id, err)
	}
	return nil
}

// removePushSubscriptions removes subscriptions within a transaction:
// those of a token, or with token 0, every one of a user.
func removePushSubscriptions(ctx context.Context, tx execer, userID, tokenID int64) error {
	q, args := `DELETE FROM push_subscriptions WHERE user_id = ?`, []any{userID}
	if tokenID != 0 {
		q, args = `DELETE FROM push_subscriptions WHERE token_id = ?`, []any{tokenID}
	}
	_, err := tx.ExecContext(ctx, q, args...)
	return err
}

// removeLinkPush is called in the transaction that ends a link, and
// removes the subscriptions made through the integration for the user of
// that link (AP IntegrationLeftovers, Block 1). where says which rows,
// as a condition on the row p with its arguments args; of those, only a
// row whose identity counts goes (pushIdentityCounts).
func removeLinkPush(ctx context.Context, tx execer, where string, args ...any) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions AS p WHERE `+where+` AND `+pushIdentityCounts, args...)
	return err
}

// removeEndedLinkPush removes, within tx, every subscription made through
// an integration whose identity no longer acts for its user: removed,
// either of its users removed, or acting as another user now
// (pushIdentityActs). It reports how many went. A restore by scope calls
// it, since it can bring back such a row from a backup taken before the
// link ended, or end the link itself (restore.go, repair).
func removeEndedLinkPush(ctx context.Context, tx execer) (int, error) {
	res, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions AS p WHERE p.identity_id IS NOT NULL AND `+pushIdentityCounts+` AND NOT `+pushIdentityActs)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// execer is what runs a statement: the database or a transaction.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}
