// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The restore latch (AP IncidentTools v1.0, Block 5, D14-A;
// docs/store.md, "A backup older than an invalidation"): what was removed
// for everybody (invalidate.go) does not come back with a restore. A
// backup is of after a step only where its own store holds the very time
// this store holds for it: a restore never brings these settings, so only
// a store that went through that step has that time. A backup with an
// earlier one, another one, none or one that does not read is older. No
// clock of the backup's is asked.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// RestoreInvalidated is what a restore does not bring back since it was
// removed for everybody after the backup was made: when the passwords
// were, and when the API keys were; nil for what comes back as ever.
type RestoreInvalidated struct {
	Passwords *time.Time `json:"passwords,omitempty"`
	Keys      *time.Time `json:"keys,omitempty"`
}

// keysSince is the temporary table of the hashes of the API keys live as
// the restore began, each made since the keys were last removed or spared
// then (the settings file's).
const keysSince = "restore_keys_since"

// latches sets r.rep.Invalidated for the scopes restored.
func (r *restorer) latches(ctx context.Context) error {
	var out RestoreInvalidated
	var err error
	if r.scopes[ScopeUsers] {
		if out.Passwords, err = r.olderThan(ctx, AuthInvalidatedKey); err != nil {
			return err
		}
	}
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		if out.Keys, err = r.olderThan(ctx, KeysInvalidatedKey); err != nil {
			return err
		}
	}
	if out.Passwords != nil || out.Keys != nil {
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

// withhold takes from the rows restored what the latches keep out: the
// password records, as the invalidation empties them (the one-time codes
// of every restore are expired, expireCodes), and the integrations' open
// requests, which could still fetch a key.
func (r *restorer) withhold(ctx context.Context) error {
	if r.rep.Invalidated == nil {
		return nil
	}
	now := r.s.nowText()
	if r.rep.Invalidated.Passwords != nil {
		if _, err := r.exec(ctx, `UPDATE main.users SET `+noPasswordSet+` WHERE `+r.fromBackup("users"), now, r.s.nodeID); err != nil {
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
