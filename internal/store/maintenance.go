// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The maintenance mode (AP IncidentTools v1.0, Block 1): one setting,
// which the running server reads at each request and the command line
// writes beside it. It holds the hash of the maintenance key, the user
// the key lets in and the sessions the key opened. No API takes it
// (PUT /api/v1/settings) and no restore brings or removes it
// (scopeTables).

import (
	"bytes"
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

// MaintenanceKey is the setting of the maintenance mode.
const MaintenanceKey = "maintenance"

// ErrMaintenanceKey is an entry with a key that opens nothing: the mode
// is off, has no key, or another one.
var ErrMaintenanceKey = errors.New("store: not the maintenance key of a mode that is on")

// ErrMaintenanceOn is a switch-on where the mode is on already
// (SwitchMaintenanceOn).
var ErrMaintenanceOn = errors.New("store: the maintenance mode is on already")

// ErrMaintenanceValue is a setting of the mode that is no value of one:
// the mode counts as on. Another error of Maintenance says only that the
// setting could not be read.
var ErrMaintenanceValue = errors.New("not a maintenance mode")

// Maintenance is the maintenance mode as the store keeps it.
type Maintenance struct {
	On    bool      `json:"on"`
	Since time.Time `json:"since"`
	// By is who switched it on: "cli" for the command line.
	By string `json:"by"`
	// KeepProxies says that the proxies and discovery stay open (-proxies
	// keep).
	KeepProxies bool `json:"proxies_kept,omitempty"`
	// KeyHash is HashToken of the maintenance key, "" for a mode without
	// one; the key itself is never stored.
	KeyHash string `json:"key_hash,omitempty"`
	// User is the uuid of the user the key lets in: a uuid, since a row's
	// id may be another row's after a restore.
	User string `json:"user,omitempty"`
	// Sessions are the uuids of the sessions the key opened.
	Sessions []string `json:"sessions,omitempty"`
}

// Opened reports whether t is a session the maintenance key opened, while
// the mode is on.
func (m Maintenance) Opened(t Token) bool {
	return m.On && t.Kind == TokenSession && t.UUID != "" && slices.Contains(m.Sessions, t.UUID)
}

// Maintenance returns the mode, the zero value where it is off. A setting
// that cannot be read or does not parse is an error and On: the mode
// fails closed.
func (s *Store) Maintenance(ctx context.Context) (Maintenance, error) {
	raw, ok, err := s.Setting(ctx, MaintenanceKey)
	if err != nil {
		return Maintenance{On: true}, err
	}
	if !ok {
		return Maintenance{}, nil
	}
	m, err := parseMaintenance(raw)
	if err != nil {
		return Maintenance{On: true}, fmt.Errorf("store: setting %s: %w: %w", MaintenanceKey, ErrMaintenanceValue, err)
	}
	return m, nil
}

// parseMaintenance reads the setting's value, which is an object: any
// other value, null included, is an error.
func parseMaintenance(raw []byte) (Maintenance, error) {
	if v := bytes.TrimSpace(raw); len(v) == 0 || v[0] != '{' {
		return Maintenance{}, errors.New("not an object")
	}
	var m Maintenance
	err := json.Unmarshal(raw, &m)
	return m, err
}

// maintenanceIn reads the mode within tx; a value that does not parse is
// the zero mode with On, as Maintenance reads it, and no error.
func maintenanceIn(ctx context.Context, tx *sql.Tx) (Maintenance, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, MaintenanceKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Maintenance{}, nil
	}
	if err != nil {
		return Maintenance{}, fmt.Errorf("setting %s: %w", MaintenanceKey, err)
	}
	m, err := parseMaintenance([]byte(raw))
	if err != nil {
		return Maintenance{On: true}, nil
	}
	return m, nil
}

// SetMaintenance switches the mode on with m, in place of one that is on
// already: whose sessions end, with their number returned, and whose time
// of switching on stays.
func (s *Store) SetMaintenance(ctx context.Context, m Maintenance) (int, error) {
	ended := 0
	err := s.maintenanceTx(ctx, func(tx *sql.Tx) error {
		old, err := maintenanceIn(ctx, tx)
		if err != nil {
			return err
		}
		if ended, err = s.endMaintenanceSessions(ctx, tx, old); err != nil {
			return err
		}
		m.On, m.Sessions = true, nil
		if old.On && !old.Since.IsZero() {
			m.Since = old.Since
		}
		return s.putSetting(ctx, tx, MaintenanceKey, m)
	})
	return ended, err
}

// SwitchMaintenanceOn switches the mode on with m where it is off, else
// ErrMaintenanceOn and nothing changes (AP IncidentTools v1.1, Block 10):
// the switch of the page, which never replaces the key of a mode that is
// on, a command's run meanwhile among them. A setting that does not parse
// counts as on.
func (s *Store) SwitchMaintenanceOn(ctx context.Context, m Maintenance) error {
	return s.maintenanceTx(ctx, func(tx *sql.Tx) error {
		old, err := maintenanceIn(ctx, tx)
		if err != nil {
			return err
		}
		if old.On {
			return ErrMaintenanceOn
		}
		m.On, m.Sessions = true, nil
		return s.putSetting(ctx, tx, MaintenanceKey, m)
	})
}

// ClearMaintenance switches the mode off and ends the sessions its key
// opened. It returns the mode as it was, the zero value where it was off
// already, and the number of sessions ended.
func (s *Store) ClearMaintenance(ctx context.Context) (Maintenance, int, error) {
	var was Maintenance
	ended := 0
	err := s.maintenanceTx(ctx, func(tx *sql.Tx) (err error) {
		if was, err = maintenanceIn(ctx, tx); err != nil || !was.On {
			return err
		}
		ended, err = s.clearMaintenance(ctx, tx, was)
		return err
	})
	return was, ended, err
}

// ClearMaintenanceBy is ClearMaintenance asked by a session: done only
// while the mode is on and t is a session its key opened, else false and
// nothing changes.
func (s *Store) ClearMaintenanceBy(ctx context.Context, t Token) (int, bool, error) {
	ended, done := 0, false
	err := s.maintenanceTx(ctx, func(tx *sql.Tx) error {
		m, err := maintenanceIn(ctx, tx)
		if err != nil || !m.Opened(t) {
			return err
		}
		done = true
		ended, err = s.clearMaintenance(ctx, tx, m)
		return err
	})
	return ended, done && err == nil, err
}

// EnterMaintenance opens a session for the maintenance key's user and
// notes it in the mode, in one transaction, so that a mode switched off
// or given a new key meanwhile gets none: ErrMaintenanceKey. keyHash is
// HashToken of the key presented.
func (s *Store) EnterMaintenance(ctx context.Context, keyHash, label string, expires time.Time) (Token, string, error) {
	secret, err := NewSecret()
	if err != nil {
		return Token{}, "", err
	}
	var id int64
	err = s.maintenanceTx(ctx, func(tx *sql.Tx) error {
		m, err := maintenanceIn(ctx, tx)
		if err != nil {
			return err
		}
		if !m.On || m.KeyHash == "" || subtle.ConstantTimeCompare([]byte(m.KeyHash), []byte(keyHash)) != 1 {
			return ErrMaintenanceKey
		}
		var user int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE uuid = ? AND deleted_at IS NULL`, m.User).Scan(&user)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMaintenanceKey
		}
		if err != nil {
			return err
		}
		if id, err = s.insertToken(ctx, tx, lifeRule{}, user, TokenSession, HashToken(secret), revokeHashOf(secret), expires, KeyOptions{Label: label}, false); err != nil {
			return err
		}
		var uuid string
		if err := tx.QueryRowContext(ctx, `SELECT uuid FROM tokens WHERE id = ?`, id).Scan(&uuid); err != nil {
			return err
		}
		m.Sessions = append(m.Sessions, uuid)
		return s.putSetting(ctx, tx, MaintenanceKey, m)
	})
	if err != nil {
		return Token{}, "", err
	}
	t, _, err := s.Token(ctx, id)
	return t, secret, err
}

// maintenanceTx runs f in a transaction of a writable store.
func (s *Store) maintenanceTx(ctx context.Context, f func(tx *sql.Tx) error) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: maintenance: %w", err)
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return fmt.Errorf("store: maintenance: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: maintenance: %w", err)
	}
	return nil
}

// clearMaintenance ends m's sessions and removes the setting.
func (s *Store) clearMaintenance(ctx context.Context, tx *sql.Tx, m Maintenance) (int, error) {
	ended, err := s.endMaintenanceSessions(ctx, tx, m)
	if err != nil {
		return 0, err
	}
	now := s.nowText()
	_, err = tx.ExecContext(ctx, `UPDATE settings SET deleted_at = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1 WHERE key = ? AND deleted_at IS NULL`,
		now, now, s.nodeID, MaintenanceKey)
	return ended, err
}

// endMaintenanceSessions revokes the sessions m names that still are, and
// counts them.
func (s *Store) endMaintenanceSessions(ctx context.Context, tx *sql.Tx, m Maintenance) (int, error) {
	n := 0
	for _, uuid := range m.Sessions {
		var id int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM tokens WHERE uuid = ? AND kind = ? AND deleted_at IS NULL`, uuid, TokenSession).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if _, err := s.revokeToken(ctx, tx, id); err != nil {
			return 0, err
		}
		n++
	}
	return n, nil
}
