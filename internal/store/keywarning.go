// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The state of the warning that the key file is not in backups (AP
// ServerTrust v1.1, Block 2, D20-D; internal/server/keyfile.go raises
// it in the log). The state is the box's own, the setting keys.warning,
// which no restore replaces: whether the warning is open, the occasion
// that opened it, when it was raised and when settled. The occasions
// are four; each raises the warning once, and it stays settled across
// restarts until one of them comes again.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// The occasions of the warning.
const (
	// OccasionFirstStart is the first start without the start option on
	// a store that has a backup or a backup configuration.
	OccasionFirstStart = "first_start"
	// OccasionFirstConfig is the first backup configuration made on a
	// box that starts without the option.
	OccasionFirstConfig = "first_config"
	// OccasionOptionGone is a start without the option after a start
	// that had it.
	OccasionOptionGone = "option_gone"
	// OccasionNewKey is a new key file (NewKey), a new file to keep.
	OccasionNewKey = "new_key"
)

// KeyWarning is the state of the warning.
type KeyWarning struct {
	// Open is a warning raised and not settled.
	Open bool `json:"open"`
	// Occasion is what raised it last, one of the Occasion constants.
	Occasion string `json:"occasion,omitempty"`
	// Pending is a warning raised in the store, by a command that runs
	// with the server stopped (NewKey), whose log line the server
	// writes at its next start.
	Pending bool      `json:"pending,omitempty"`
	Raised  time.Time `json:"raised,omitempty"`
	Settled time.Time `json:"settled,omitempty"`
}

// KeyWarning returns the state of the warning; the zero state where it
// was never raised.
func (s *Store) KeyWarning(ctx context.Context) (KeyWarning, error) {
	raw, ok, err := s.Setting(ctx, KeyWarningKey)
	if err != nil || !ok {
		return KeyWarning{}, err
	}
	var w KeyWarning
	if err := json.Unmarshal(raw, &w); err != nil {
		return KeyWarning{}, fmt.Errorf("store: %s: %w", KeyWarningKey, err)
	}
	return w, nil
}

// RaiseKeyWarning opens the warning for an occasion, and reports whether
// it did: a warning that is open already stays as it is, one line for
// the occasions that run into each other, but a new key (OccasionNewKey)
// is a new file to keep and opens it again. The log line is the
// server's, at its start (Pending); a command with the server stopped
// calls this, or writes the state itself (NewKey).
func (s *Store) RaiseKeyWarning(ctx context.Context, occasion string) (bool, error) {
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	w, err := s.KeyWarning(ctx)
	if err != nil {
		return false, err
	}
	if w.Open && occasion != OccasionNewKey {
		return false, nil
	}
	w.Open, w.Occasion, w.Pending, w.Raised = true, occasion, true, s.now().UTC()
	return true, s.SetSetting(ctx, KeyWarningKey, w)
}

// KeyWarningLogged says that the server has written the log line of the
// pending warning.
func (s *Store) KeyWarningLogged(ctx context.Context) error {
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	w, err := s.KeyWarning(ctx)
	if err != nil || !w.Pending {
		return err
	}
	w.Pending = false
	return s.SetSetting(ctx, KeyWarningKey, w)
}

// SettleKeyWarning settles the warning, and reports whether one was
// open.
func (s *Store) SettleKeyWarning(ctx context.Context) (bool, error) {
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	w, err := s.KeyWarning(ctx)
	if err != nil || !w.Open {
		return false, err
	}
	w.Open, w.Pending, w.Settled = false, false, s.now().UTC()
	return true, s.SetSetting(ctx, KeyWarningKey, w)
}
