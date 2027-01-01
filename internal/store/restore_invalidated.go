// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The restore latch (AP IncidentTools v1.0, Block 5, D14-A;
// docs/store.md, "A backup older than an invalidation"): what was removed
// for everybody (invalidate.go) does not come back with a restore, and an
// address set back to be confirmed (confirm_addresses.go) comes back so. A
// backup is of after a step only where its own store holds the very time
// this store holds for it: a restore never replaces these settings, and
// only hands a store that holds none the backup's (adoptLatches), so only
// a store that went through that step, or was restored from one that had,
// holds that time. A backup with an earlier one, another one, none or one
// that does not read is older. No clock of the backup's is asked. A
// password set on this server since the step stays (withhold).

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// RestoreInvalidated is what a restore does not bring back since it was
// removed for everybody after the backup was made: when the passwords
// were, and when the API keys were; and when the addresses were set back to
// be confirmed (ConfirmAddressesAgain), as the backup's verified ones then
// come back. Nil for what comes back as ever.
type RestoreInvalidated struct {
	Passwords *time.Time `json:"passwords,omitempty"`
	Keys      *time.Time `json:"keys,omitempty"`
	Addresses *time.Time `json:"addresses,omitempty"`
}

// keysSince is the temporary table of the hashes of the API keys live as
// the restore began, each made since the keys were last removed or spared
// then (the settings file's).
const keysSince = "restore_keys_since"

// livePasswords is the temporary table of the password records of the
// users live as the restore began, where the passwords stay out.
const livePasswords = "restore_passwords"

// passwordColumns are a user's password record.
const passwordColumns = `password_hash, opaque_record, opaque_ksf, auth_version, password_changed_at`

// latches sets r.rep.Invalidated for the scopes restored.
func (r *restorer) latches(ctx context.Context) error {
	var out RestoreInvalidated
	var err error
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		if out.Passwords, err = r.olderThan(ctx, AuthInvalidatedKey); err != nil {
			return err
		}
	}
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		if out.Keys, err = r.olderThan(ctx, KeysInvalidatedKey); err != nil {
			return err
		}
	}
	// a restricted restore brings accounts without an address
	if r.scopes[ScopeUsers] && !r.sel.Restricted {
		if out.Addresses, err = r.olderThan(ctx, AddressesInvalidatedKey); err != nil {
			return err
		}
	}
	if out.Passwords != nil || out.Keys != nil || out.Addresses != nil {
		r.rep.Invalidated = &out
	}
	return nil
}

// olderThan is the time this store holds under key where the backup is
// older than it, nil where it is not or this store holds none. A time of
// this store's that does not read refuses the restore.
func (r *restorer) olderThan(ctx context.Context, key string) (*time.Time, error) {
	read := func(db string) (at time.Time, ok bool, err error) {
		var raw string
		err = r.tx.QueryRowContext(ctx, `SELECT value FROM `+db+`.settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return at, false, nil
		}
		if err == nil {
			err = json.Unmarshal([]byte(raw), &at)
		}
		return at, err == nil, err
	}
	live, ok, err := read("main")
	if err != nil {
		return nil, fmt.Errorf("store: restore: setting %s: %w", key, err)
	}
	if !ok {
		return nil, nil
	}
	// The backup's that does not read is none.
	if theirs, ok, _ := read("bk"); ok && theirs.Equal(live) {
		return nil, nil
	}
	return &live, nil
}

// keysLatched says whether the backup's API keys stay out.
func (r *restorer) keysLatched() bool {
	return r.rep.Invalidated != nil && r.rep.Invalidated.Keys != nil
}

// latch narrows an entry of scopeTables where the keys stay out: of the
// backup only the keys that are live here now are taken, so that none
// that was removed comes back, with the settings file's key as ever, and
// only their push subscriptions. The live rows are selected as ever.
func (r *restorer) latch(e scopeTable) scopeTable {
	if !r.keysLatched() {
		return e
	}
	const since = `SELECT hash FROM temp.` + keysSince
	switch e.table {
	case "tokens":
		e.where = `(` + e.where + `) AND ('{db}' = 'main' OR hash IN (` + since + `))`
	case "push_subscriptions":
		e.where = `(` + e.where + `) AND ('{db}' = 'main' OR token_id IN (SELECT id FROM {db}.tokens WHERE hash IN (` + since + `)))`
	}
	return e
}

// passwordsLatched says whether the backup's passwords stay out.
func (r *restorer) passwordsLatched() bool {
	return r.rep.Invalidated != nil && r.rep.Invalidated.Passwords != nil
}

// wouldTake says whether the scopes restored take the backup's key id,
// were the latches not: such a reference is let go, any other to a key
// this store lacks refuses the restore as it did.
func (r *restorer) wouldTake(ctx context.Context, id int64) (bool, error) {
	var parts []string
	for _, e := range scopeTables {
		if e.table == "tokens" && e.scope != "" && r.scopes[e.scope] {
			parts = append(parts, where(e, "bk"))
		}
	}
	if len(parts) == 0 {
		return false, nil
	}
	n, err := r.count(ctx, `SELECT count(*) FROM bk.tokens WHERE id = ? AND (`+strings.Join(parts, " OR ")+`)`, id)
	return n > 0, err
}

// resetMarks is the temporary table of the marks of a removal of all
// passwords (reset_after_removal.go) as the restore began.
const resetMarks = "restore_reset_marks"

// keepResetMarks leaves no backup's mark in the users taken from it, and
// gives each that was live and marked before the restore its mark again,
// unless the restore gave it a password.
func (r *restorer) keepResetMarks(ctx context.Context) error {
	if !slices.Contains(r.order, "users") {
		return nil
	}
	if _, err := r.exec(ctx, `UPDATE main.users SET reset_removed_at = NULL, reset_before = NULL WHERE `+r.fromBackup("users")); err != nil {
		return fmt.Errorf("store: restore: the marks of a removal: %w", err)
	}
	if _, err := r.exec(ctx, `UPDATE main.users SET (reset_removed_at, reset_before) =
			(SELECT reset_removed_at, reset_before FROM temp.`+resetMarks+` k WHERE k.uuid = users.uuid)
		WHERE password_hash = '' AND opaque_record IS NULL AND uuid IN (SELECT uuid FROM temp.`+resetMarks+`) AND `+r.fromBackup("users")); err != nil {
		return fmt.Errorf("store: restore: the marks of a removal: %w", err)
	}
	return nil
}

// withhold takes from the rows restored what the latches keep out: the
// backup's password records, a user live before the restore keeping its
// own (the one-time codes of every restore are expired, expireCodes, a
// live one among them), and the integrations' open requests, which could
// still fetch a key.
func (r *restorer) withhold(ctx context.Context) error {
	if r.rep.Invalidated == nil {
		return nil
	}
	now := r.s.nowText()
	// before the mail steps, which judge by the addresses as they then are
	if r.rep.Invalidated.Addresses != nil && slices.Contains(r.order, "users") {
		if _, err := r.s.unconfirmAddresses(ctx, r.tx, r.fromBackup("users")); err != nil {
			return fmt.Errorf("store: restore: the backup's addresses: %w", err)
		}
	}
	// the addresses a removal of all passwords set back, which the backup
	// holds as confirmed (D30-A); a restricted restore brings none
	if r.passwordsLatched() && slices.Contains(r.order, "users") && !r.sel.Restricted {
		from, ok, err := r.s.setBackSince(ctx, r.tx)
		if err == nil && ok {
			text := formatTime(from)
			_, err = r.s.unconfirmAddresses(ctx, r.tx, settledSince+` AND `+r.fromBackup("users"), text, text)
		}
		if err != nil {
			return fmt.Errorf("store: restore: the addresses of before a removal: %w", err)
		}
	}
	if r.passwordsLatched() && slices.Contains(r.order, "users") {
		if err := r.withholdPasswords(ctx); err != nil {
			return err
		}
	}
	if r.keysLatched() {
		if _, err := r.exec(ctx, `UPDATE main.integrations SET request_expires_at = ? WHERE request_expires_at > ? AND `+r.fromBackup("integrations"), now, now); err != nil {
			return err
		}
	}
	return nil
}

// withholdPasswords empties the password records of the users taken from
// the backup, and gives each that was live before the restore its live
// one again. An OPAQUE record is bound to the user's name and to the
// store's key: where the restore changes either, it cannot sign in, and
// the user comes without one. A backup that had a password latches that
// the server has had a way in (WayInKey), so that none is set unasked.
func (r *restorer) withholdPasswords(ctx context.Context) error {
	had, err := r.count(ctx, `SELECT count(*) FROM bk.users WHERE (password_hash <> '' OR opaque_record IS NOT NULL) AND `+r.selOf("users", "bk"))
	if err != nil {
		return err
	}
	if _, err := r.exec(ctx, `UPDATE main.users SET `+noPasswordSet+` WHERE `+r.fromBackup("users"), r.s.nodeID); err != nil {
		return err
	}
	sameKey := bytes.Equal(r.liveKey, r.newKey)
	if _, err := r.exec(ctx, `UPDATE main.users SET (`+passwordColumns+`) = (SELECT `+passwordColumns+` FROM temp.`+livePasswords+` k WHERE k.uuid = users.uuid)
		WHERE `+r.fromBackup("users")+` AND EXISTS (SELECT 1 FROM temp.`+livePasswords+` k WHERE k.uuid = users.uuid
			AND (k.opaque_record IS NULL OR ? AND k.name = users.name))`, sameKey); err != nil {
		return err
	}
	if had == 0 {
		return nil
	}
	if err := r.s.putSetting(ctx, r.tx, WayInKey, true); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	return nil
}

// adoptLatches gives a store that holds no time of a step the backup's: a
// new box, or one that never removed anything, then tells a backup of
// before that step from then on. A time this store holds stays as it is,
// and one of the backup's that does not read is none.
func (r *restorer) adoptLatches(ctx context.Context) error {
	for _, key := range []string{AuthInvalidatedKey, KeysInvalidatedKey, AddressesInvalidatedKey} {
		n, err := r.count(ctx, `SELECT count(*) FROM main.settings WHERE key = ? AND deleted_at IS NULL`, key)
		if err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		var raw string
		err = r.tx.QueryRowContext(ctx, `SELECT value FROM bk.settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("store: restore: the backup's setting %s: %w", key, err)
		}
		var at time.Time
		if json.Unmarshal([]byte(raw), &at) != nil {
			continue
		}
		if err := r.s.putSetting(ctx, r.tx, key, at); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
	}
	return r.adoptSetBack(ctx)
}

// adoptSetBack is adoptLatches for the removals' entries of
// AddressesSetBackKey, which go with their latch.
func (r *restorer) adoptSetBack(ctx context.Context) error {
	n, err := r.count(ctx, `SELECT count(*) FROM main.settings WHERE key = ? AND deleted_at IS NULL`, AddressesSetBackKey)
	if err != nil || n > 0 {
		return err
	}
	var raw string
	err = r.tx.QueryRowContext(ctx, `SELECT value FROM bk.settings WHERE key = ? AND deleted_at IS NULL`, AddressesSetBackKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: restore: the backup's setting %s: %w", AddressesSetBackKey, err)
	}
	var held []setBack
	if json.Unmarshal([]byte(raw), &held) != nil {
		return nil
	}
	if err := r.s.putSetting(ctx, r.tx, AddressesSetBackKey, held); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	return nil
}
