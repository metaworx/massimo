// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The push key and the subscriptions of a box that took a new key
// (newkey.go; docs/store.md, "A new key"; the owner's decision of
// 2026-12-16, D48-A). The push key was kept sealed under the key file a
// thief has, so the box takes a new one, made at its first use, and every
// subscription, bound to the old key, is removed. Two things are kept of
// them:
//
//   - the old key pair with the subscriptions, sealed, until the server
//     takes them for one last notification (TakeRetiredPush), once;
//   - for each subscription a user made in the page or with a key, the
//     digest of its address, the user and the label (PushRenewals), so
//     that the same browser can subscribe again for the same user. They
//     send nothing: there is no address and no key in them.
//
// A restore takes neither (restore.go, scopeTables).

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The settings of the retired push key.
const (
	// RetiredPushKey holds, sealed, the push key a new key took out of
	// use and the subscriptions made for it.
	RetiredPushKey = "push.vapid_retired"
	// PushRenewalsKey holds which browsers, by the digest of their
	// address, may subscribe again, for which user.
	PushRenewalsKey = "push.renewals"
)

// RetiredSubscription is a subscription made for the retired push key.
type RetiredSubscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

// RetiredPush is the push key taken out of use, as the server kept it,
// and the subscriptions made for it.
type RetiredPush struct {
	VAPID         json.RawMessage       `json:"vapid"`
	Subscriptions []RetiredSubscription `json:"subscriptions"`
}

// PushRenewal is a browser of a user that had a subscription before the
// push key changed: ID is the digest of its address (PushRenewalID).
type PushRenewal struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// pushRenewalKept is a PushRenewal as the setting keeps it, with its
// user's uuid.
type pushRenewalKept struct {
	PushRenewal
	User string `json:"user"`
}

// PushRenewalID is the digest of a subscription's address by which a
// browser finds its renewal.
func PushRenewalID(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:])
}

// takePush takes the push key and every subscription out of use within
// the transaction of a new key, before the sealed secrets are sealed
// again: the key is opened with oldSeal and its setting removed, the
// renewals are written, and what is to be kept sealed is returned
// (keepRetiredPush). VAPID is nil where there is nothing to send with: no
// subscription, no key, or one that does not open. Where the server has
// not sent its last notification since an earlier new key, that one's
// record stays: its subscriptions are bound to its key.
func (s *Store) takePush(ctx context.Context, tx *sql.Tx, oldSeal []byte) (RetiredPush, error) {
	var retired, none RetiredPush
	var renewals []pushRenewalKept
	if err := readSettingIn(ctx, tx, PushRenewalsKey, &renewals); err != nil {
		return none, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT p.endpoint, p.p256dh, p.auth, p.label, coalesce(p.identity_id, 0), u.uuid
		FROM push_subscriptions p JOIN users u ON u.id = p.user_id ORDER BY p.id`)
	if err != nil {
		return none, err
	}
	for rows.Next() {
		var sub RetiredSubscription
		var label, user string
		var identity int64
		if err := rows.Scan(&sub.Endpoint, &sub.P256dh, &sub.Auth, &label, &identity, &user); err != nil {
			rows.Close()
			return none, err
		}
		retired.Subscriptions = append(retired.Subscriptions, sub)
		// One made through an integration for a user is the integration's
		// to make again, not a page's.
		if identity != 0 {
			continue
		}
		kept := pushRenewalKept{PushRenewal: PushRenewal{ID: PushRenewalID(sub.Endpoint), Label: label}, User: user}
		renewals = append(slices.DeleteFunc(renewals, func(r pushRenewalKept) bool { return r.ID == kept.ID && r.User == kept.User }), kept)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return none, err
	}
	var value string
	if err := readSettingIn(ctx, tx, VAPIDKey, &value); err != nil {
		value = "" // kept plain, no string: nothing sealed to take over
	}
	if box, ok := strings.CutPrefix(value, sealedPrefix); ok && len(retired.Subscriptions) > 0 {
		// One that does not open was lost before: there is nothing left to
		// send with.
		if plain, err := openBox(oldSeal, VAPIDKey, box); err == nil && json.Valid([]byte(plain)) {
			retired.VAPID = json.RawMessage(plain)
		}
	}
	if len(renewals) > 0 {
		if err := s.putSetting(ctx, tx, PushRenewalsKey, renewals); err != nil {
			return none, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions`); err != nil {
		return none, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, VAPIDKey); err != nil {
		return none, err
	}
	return retired, nil
}

// keepRetiredPush keeps what takePush took, sealed with newSeal, within
// the same transaction; nothing where there is nothing to send with.
func (s *Store) keepRetiredPush(ctx context.Context, tx *sql.Tx, newSeal []byte, retired RetiredPush) error {
	if retired.VAPID == nil {
		return nil
	}
	raw, err := json.Marshal(retired)
	if err != nil {
		return err
	}
	sealed, err := sealBox(newSeal, RetiredPushKey, string(raw))
	if err != nil {
		return err
	}
	return s.putSetting(ctx, tx, RetiredPushKey, sealedPrefix+sealed)
}

// TakeRetiredPush returns the retired push key with its subscriptions and
// removes them from the store, in one transaction: once, whatever becomes
// of what the caller does with them. false where there is none, or where
// it does not open, which removes it as well.
func (s *Store) TakeRetiredPush(ctx context.Context) (RetiredPush, bool, error) {
	var none RetiredPush
	if err := s.writable(); err != nil {
		return none, false, err
	}
	raw, ok, err := s.SecretSetting(ctx, RetiredPushKey)
	lost := errors.Is(err, ErrSecretLost)
	if err != nil && !lost {
		return none, false, err
	}
	if !ok {
		return none, false, nil
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, RetiredPushKey)
	if err != nil {
		return none, false, fmt.Errorf("store: setting %s: %w", RetiredPushKey, err)
	}
	if n, _ := res.RowsAffected(); n == 0 || lost {
		return none, false, nil
	}
	var r RetiredPush
	if err := json.Unmarshal(raw, &r); err != nil {
		return none, false, fmt.Errorf("store: setting %s: %w", RetiredPushKey, err)
	}
	return r, true, nil
}

// pushRenewals reads the setting PushRenewalsKey.
func (s *Store) pushRenewals(ctx context.Context) ([]pushRenewalKept, error) {
	raw, ok, err := s.Setting(ctx, PushRenewalsKey)
	if err != nil || !ok {
		return nil, err
	}
	var all []pushRenewalKept
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("store: setting %s: %w", PushRenewalsKey, err)
	}
	return all, nil
}

// PushRenewals are the browsers of the user userID that may subscribe
// again.
func (s *Store) PushRenewals(ctx context.Context, userID int64) ([]PushRenewal, error) {
	all, err := s.pushRenewals(ctx)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	u, ok, err := s.UserByID(ctx, userID)
	if err != nil || !ok {
		return nil, err
	}
	var out []PushRenewal
	for _, r := range all {
		if r.User == u.UUID {
			out = append(out, r.PushRenewal)
		}
	}
	return out, nil
}

// RemovePushRenewal removes the user's renewal id, once the browser has
// subscribed again; one of another user, or none, stays as it is.
func (s *Store) RemovePushRenewal(ctx context.Context, userID int64, id string) error {
	all, err := s.pushRenewals(ctx)
	if err != nil || len(all) == 0 {
		return err
	}
	u, ok, err := s.UserByID(ctx, userID)
	if err != nil || !ok {
		return err
	}
	left := slices.DeleteFunc(slices.Clone(all), func(r pushRenewalKept) bool { return r.ID == id && r.User == u.UUID })
	if len(left) == len(all) {
		return nil
	}
	return s.SetSetting(ctx, PushRenewalsKey, left)
}
