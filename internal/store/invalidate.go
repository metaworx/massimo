// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Invalidating for all (AP IncidentTools v1.0, Block 4; docs/server.md,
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

// noPasswordSet empties a user's password record; it takes the node. It
// leaves updated_at and updated_by as they are: a step for everybody is
// no change of one user's, and AddedSince would else list every user as
// changed, a role somebody changed among them.
const noPasswordSet = `password_hash = '', opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = NULL, origin = ?, version = version + 1`

// StepRecord is what a step writes of itself inside its own transaction,
// from what it ended: the audit's row and the log's lines. They are there
// exactly when the step's changes are.
type StepRecord func(Invalidation) (AuditEntry, []Event)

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
	// SettingsKey says the settings file's key was found and spared;
	// SettingsKeyUnmatched that the file has a token which is no live key.
	SettingsKey, SettingsKeyUnmatched bool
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
	return s.invalidate(ctx, step, settingsToken, true, nil)
}

// EndAllSessions ends every session of every user, with what each
// subscribed to push, and every handover.
func (s *Store) EndAllSessions(ctx context.Context, record ...StepRecord) (Invalidation, error) {
	return s.invalidate(ctx, StepSessions, "", false, record)
}

// RemoveAllPasswords is EndAllSessions, and empties every user's password
// record, a removed user's too, ends every open one-time code, and makes
// each enabled owner a one-time code, all in one transaction.
func (s *Store) RemoveAllPasswords(ctx context.Context, record ...StepRecord) (Invalidation, error) {
	return s.invalidate(ctx, StepPasswords, "", false, record)
}

// EndAllKeys is RemoveAllPasswords, and ends every API key but the
// one whose hash is settingsToken's, the settings file's, whatever the
// labels say.
func (s *Store) EndAllKeys(ctx context.Context, settingsToken string, record ...StepRecord) (Invalidation, error) {
	return s.invalidate(ctx, StepKeys, settingsToken, false, record)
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

func (s *Store) invalidate(ctx context.Context, step, settingsToken string, plan bool, record []StepRecord) (Invalidation, error) {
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

	var spare string
	if step == StepKeys {
		if spare, err = settingsKeyIn(ctx, tx, settingsToken); err != nil {
			return failed(err)
		}
		r.SettingsKey = spare != ""
		r.SettingsKeyUnmatched = settingsToken != "" && spare == ""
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
		// users.factor_begun, as passwordRemoved records it, a removed
		// user's too: who had a password does not set a factor up as one of
		// a provider alone.
		if err := run(nil, `UPDATE users SET factor_begun = 1, `+noPasswordSet+`
			WHERE password_hash <> '' OR opaque_record IS NOT NULL`, s.nodeID); err != nil {
			return failed(err)
		}
		if err := run(&r.Codes, `UPDATE setup_codes SET expires_at = ? WHERE expires_at > ?`, now, now); err != nil {
			return failed(err)
		}
		if err := s.putLatch(ctx, tx, AuthInvalidatedKey); err != nil {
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
		if err := s.putLatch(ctx, tx, KeysInvalidatedKey); err != nil {
			return failed(err)
		}
	}
	if plan {
		return r, nil
	}
	for _, rec := range record {
		row, events := rec(r)
		if _, err := s.writeAudit(ctx, tx, row); err != nil {
			return failed(err)
		}
		for _, e := range events {
			if err := s.writeEvent(ctx, tx, e); err != nil {
				return failed(err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return r, nil
}

// putLatch writes under key the time of a step, in whole seconds: now,
// and always later than the one before, also with a clock that went
// backwards, since a restore tells a backup of before the step by the
// time not being the very one (restore_invalidated.go).
func (s *Store) putLatch(ctx context.Context, tx *sql.Tx, key string) error {
	at := s.now().UTC().Truncate(time.Second)
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("setting %s: %w", key, err)
	}
	var before time.Time
	// one that does not read is replaced
	if err == nil && json.Unmarshal([]byte(raw), &before) == nil && !at.After(before) {
		at = before.UTC().Truncate(time.Second).Add(time.Second)
	}
	return s.putSetting(ctx, tx, key, at)
}

// settingsKeyIn is the hash of the live API key that is token, the settings
// file's; "" where no live key is.
func settingsKeyIn(ctx context.Context, tx *sql.Tx, token string) (string, error) {
	if token == "" {
		return "", nil
	}
	var hash string
	err := tx.QueryRowContext(ctx, `SELECT hash FROM tokens WHERE kind = ? AND deleted_at IS NULL AND hash = ?`, TokenAPI, HashToken(token)).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return hash, err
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
