// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Invalidating for all (AP IncidentTools v1.0, Block 4; docs/store.md,
// "Invalidating for all"): three steps, each with the one before, run by
// massimo user end-sessions, remove-passwords and end-keys beside a
// running server, each one transaction. Second factors, recovery codes
// and provider links stay. The times of the last steps are settings of
// the box's own, which no API takes and no restore brings or removes
// (scopeTables).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The settings of the invalidation: when the passwords, and when the keys,
// were last removed for everybody.
const (
	AuthInvalidatedKey = "auth.invalidated_at"
	KeysInvalidatedKey = "auth.keys_invalidated_at"
)

// The steps of an invalidation, each with the one before.
const (
	StepSessions  = "sessions"
	StepPasswords = "passwords"
	StepKeys      = "keys"
)

// noPasswordSet empties a user's password record; it takes the time and
// the node.
const noPasswordSet = `password_hash = '', opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = NULL, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1`

// ErrSettingsKeyUnread is the keys' step refused: the store holds a key
// labelled as the settings file's, and the token the caller read is none
// of the store's live keys. Ending it would end it for good, since a
// revoked key's hash stays taken.
var ErrSettingsKeyUnread = errors.New("store: the settings file's key is in the store, and the MASSIMO_API_TOKEN read is not it")

// OwnerCode is the one-time code made for an owner, shown once.
type OwnerCode struct {
	Name, Code string
	SetupCode  SetupCode
}

// WaysBack counts the enabled users by the way each gets in again once
// its password is gone.
type WaysBack struct {
	// Users are the enabled users who sign in.
	Users int
	// Provider have a linked account at a sign-in provider that is on.
	Provider int
	// Code have none, and a manager or an owner above them who can give a
	// one-time code.
	Code int
	// Box have neither: a code of the server's command line alone, which
	// an owner is.
	Box int
}

// Invalidation is what a step ends, or, from InvalidationPlan, would end.
type Invalidation struct {
	Step string
	// Sessions are the live sessions ended, Subscriptions the push
	// subscriptions removed.
	Sessions, Subscriptions int
	// Passwords are the users, the removed ones aside, who lose a
	// password; Codes the open one-time codes that stop working.
	Passwords, Codes int
	// Keys are the API keys ended, Requests the integrations' requests
	// closed, which could else still fetch a key.
	Keys, Requests int
	// SettingsKey says the settings file's key was found and spared.
	SettingsKey bool
	// Ways are the ways back, read before the step.
	Ways WaysBack
	// Owners are the enabled owners' one-time codes, made by the steps
	// that remove passwords; none in a plan.
	Owners []OwnerCode
}

// InvalidationPlan is what the step would end, and changes nothing.
// settingsToken is the settings file's MASSIMO_API_TOKEN as the caller
// read it, "" for none; only the keys' step reads it.
func (s *Store) InvalidationPlan(ctx context.Context, step, settingsToken string) (Invalidation, error) {
	return s.invalidate(ctx, step, settingsToken, true)
}

// EndAllSessions ends every session of every user, with what each
// subscribed to push, and every handover.
func (s *Store) EndAllSessions(ctx context.Context) (Invalidation, error) {
	return s.invalidate(ctx, StepSessions, "", false)
}

// RemoveAllPasswords is EndAllSessions, and empties every user's password
// record, a removed user's too, ends every open one-time code, and makes
// each enabled owner a one-time code, all in one transaction.
func (s *Store) RemoveAllPasswords(ctx context.Context) (Invalidation, error) {
	return s.invalidate(ctx, StepPasswords, "", false)
}

// EndAllKeys is RemoveAllPasswords, and ends every API key but the
// settings file's, found by settingsToken (ErrSettingsKeyUnread).
func (s *Store) EndAllKeys(ctx context.Context, settingsToken string) (Invalidation, error) {
	return s.invalidate(ctx, StepKeys, settingsToken, false)
}

// PasswordsRemovedWithin is when every password was last removed, where
// that is at most d ago.
func (s *Store) PasswordsRemovedWithin(ctx context.Context, d time.Duration) (time.Time, bool, error) {
	raw, ok, err := s.Setting(ctx, AuthInvalidatedKey)
	if err != nil || !ok {
		return time.Time{}, false, err
	}
	var at time.Time
	if err := json.Unmarshal(raw, &at); err != nil {
		return time.Time{}, false, fmt.Errorf("store: setting %s: %w", AuthInvalidatedKey, err)
	}
	return at, s.now().Sub(at) < d, nil
}

func (s *Store) invalidate(ctx context.Context, step, settingsToken string, plan bool) (Invalidation, error) {
	r := Invalidation{Step: step}
	if err := s.writable(); err != nil {
		return r, err
	}
	failed := func(err error) (Invalidation, error) {
		return Invalidation{Step: step}, fmt.Errorf("store: end all %s: %w", step, err)
	}
	if step != StepSessions && step != StepPasswords && step != StepKeys {
		return failed(errors.New("no such step"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(s.inUse(err))
	}
	defer tx.Rollback()
	now := s.nowText()
	if r.Ways, err = waysBack(ctx, tx, now); err != nil {
		return failed(err)
	}
	count := func(into *int, query string, args ...any) error {
		return tx.QueryRowContext(ctx, query, args...).Scan(into)
	}
	run := func(into *int, query string, args ...any) error {
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil || into == nil {
			return err
		}
		n, err := res.RowsAffected()
		*into += int(n)
		return err
	}

	// The settings file's key first, so that a refusal comes before any
	// change.
	var spare string
	if step == StepKeys {
		if spare, err = settingsKeyIn(ctx, tx, settingsToken); err != nil {
			return failed(err)
		}
		r.SettingsKey = spare != ""
	}

	// sessions
	if err := count(&r.Sessions, `SELECT count(*) FROM tokens WHERE kind = ? AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)`, TokenSession, now); err != nil {
		return failed(err)
	}
	if err := run(nil, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE kind = ? AND deleted_at IS NULL`, now, s.nodeID, TokenSession); err != nil {
		return failed(err)
	}
	if err := run(&r.Subscriptions, `DELETE FROM push_subscriptions WHERE token_id IN (SELECT id FROM tokens WHERE kind = ?)`, TokenSession); err != nil {
		return failed(err)
	}
	if err := endAllHandovers(ctx, tx); err != nil {
		return failed(err)
	}

	if step != StepSessions {
		// As a new key does (newKeyRows): a server that had a way in stays
		// one that had it, else a first password could be set without one
		// being asked (WayInEver).
		had, err := wayInOf(ctx, tx)
		if err != nil {
			return failed(err)
		}
		if had {
			if err := s.putSetting(ctx, tx, WayInKey, true); err != nil {
				return failed(err)
			}
		}
		if err := count(&r.Passwords, `SELECT count(*) FROM users WHERE (password_hash <> '' OR opaque_record IS NOT NULL) AND deleted_at IS NULL`); err != nil {
			return failed(err)
		}
		if err := run(nil, `UPDATE users SET `+noPasswordSet+`
			WHERE password_hash <> '' OR opaque_record IS NOT NULL`, now, s.nodeID); err != nil {
			return failed(err)
		}
		if err := run(&r.Codes, `UPDATE setup_codes SET expires_at = ? WHERE expires_at > ?`, now, now); err != nil {
			return failed(err)
		}
		if err := s.putSetting(ctx, tx, AuthInvalidatedKey, s.now().UTC().Truncate(time.Second)); err != nil {
			return failed(err)
		}
		if !plan {
			if r.Owners, err = s.ownerCodes(ctx, tx, now); err != nil {
				return failed(err)
			}
		}
	}

	if step == StepKeys {
		if err := count(&r.Keys, `SELECT count(*) FROM tokens WHERE kind = ? AND deleted_at IS NULL AND hash <> ?`, TokenAPI, spare); err != nil {
			return failed(err)
		}
		if err := run(&r.Subscriptions, `DELETE FROM push_subscriptions WHERE token_id IN (SELECT id FROM tokens WHERE kind = ? AND hash <> ?)`, TokenAPI, spare); err != nil {
			return failed(err)
		}
		if err := run(nil, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE kind = ? AND deleted_at IS NULL AND hash <> ?`, now, s.nodeID, TokenAPI, spare); err != nil {
			return failed(err)
		}
		// An integration's request that may still collect its key would
		// make a new one.
		if err := run(&r.Requests, `UPDATE integrations SET request_expires_at = ?, updated_at = ?, origin = ?, version = version + 1 WHERE request_expires_at > ? AND deleted_at IS NULL`, now, now, s.nodeID, now); err != nil {
			return failed(err)
		}
		if err := s.putSetting(ctx, tx, KeysInvalidatedKey, s.now().UTC().Truncate(time.Second)); err != nil {
			return failed(err)
		}
	}
	if plan {
		return r, nil
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return r, nil
}

// settingsKeyIn is the hash of the live API key that is token, the settings
// file's; "" where the store holds no key that is, or is labelled as, the
// settings file's.
func settingsKeyIn(ctx context.Context, tx *sql.Tx, token string) (string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT hash, label FROM tokens WHERE kind = ? AND deleted_at IS NULL`, TokenAPI)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	want, labelled := "", false
	if token != "" {
		want = HashToken(token)
	}
	found := ""
	for rows.Next() {
		var hash, label string
		if err := rows.Scan(&hash, &label); err != nil {
			return "", err
		}
		if hash == want {
			found = hash
		}
		// The label is a content column, so it is compared here, not in SQL.
		labelled = labelled || label == BootstrapLabel
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if found == "" && labelled {
		return "", ErrSettingsKeyUnread
	}
	return found, nil
}

// enabledUser is the condition of a user u who signs in: regular, not
// disabled and not past its end. It takes the store's now.
const enabledUser = `u.deleted_at IS NULL AND u.integration_id IS NULL AND u.disabled = 0 AND (u.expires_at IS NULL OR u.expires_at > ?)`

// waysBack counts the enabled users by how each gets in without a
// password. An owner is above everyone else, a manager above all but
// managers and owners.
func waysBack(ctx context.Context, tx *sql.Tx, now string) (WaysBack, error) {
	var w WaysBack
	rows, err := tx.QueryContext(ctx, `SELECT r.key, EXISTS (SELECT 1 FROM user_identities i JOIN auth_providers p ON p.id = i.provider_id
			WHERE i.effective_user_id = u.id AND i.deleted_at IS NULL AND p.deleted_at IS NULL AND p.enabled = 1)
		FROM users u JOIN roles r ON r.id = u.role_id WHERE `+enabledUser, now)
	if err != nil {
		return w, err
	}
	defer rows.Close()
	type user struct {
		role     string
		provider bool
	}
	var users []user
	owners, managers := 0, 0
	for rows.Next() {
		var u user
		if err := rows.Scan(&u.role, &u.provider); err != nil {
			return w, err
		}
		users = append(users, u)
		switch u.role {
		case RoleOwner:
			owners++
		case RoleManager:
			managers++
		}
	}
	if err := rows.Err(); err != nil {
		return w, err
	}
	for _, u := range users {
		w.Users++
		switch {
		case u.provider:
			w.Provider++
		case u.role != RoleOwner && (owners > 0 || u.role != RoleManager && managers > 0):
			w.Code++
		default:
			w.Box++
		}
	}
	return w, nil
}

// ownerCodes makes in tx a one-time code in place of the password of each
// enabled owner, the oldest first.
func (s *Store) ownerCodes(ctx context.Context, tx *sql.Tx, now string) ([]OwnerCode, error) {
	rows, err := tx.QueryContext(ctx, `SELECT u.id, u.name FROM users u JOIN roles r ON r.id = u.role_id WHERE r.key = ? AND `+enabledUser+` ORDER BY u.id`, RoleOwner, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	var names []string
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		ids, names = append(ids, id), append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	var out []OwnerCode
	for i, id := range ids {
		code, c, err := s.makeSetupCode(ctx, tx, id, SetupCodeUse{ReplacesPassword: true})
		if err != nil {
			return nil, err
		}
		out = append(out, OwnerCode{Name: names[i], Code: code, SetupCode: c})
	}
	return out, nil
}
