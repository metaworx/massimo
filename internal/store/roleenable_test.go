// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"slices"
	"testing"
)

// A role is switched on only where may lets it, asked of the role as the
// write reads it.
func TestSetRoleDisabledIf(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	if _, err := s.AddRole(ctx, Role{Key: "big", Capabilities: []string{"read", "pair"}}, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRoleDisabled(ctx, "big", true, 0); err != nil {
		t.Fatal(err)
	}
	disabled := func() bool {
		t.Helper()
		r, ok, err := s.Role(ctx, "big")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return r.Disabled
	}
	no := errors.New("no")
	var asked []string
	err := s.SetRoleDisabledIf(ctx, "big", false, func(r Role) error {
		asked = r.Capabilities
		return no
	}, 0)
	if !errors.Is(err, no) || !disabled() {
		t.Errorf("refused: %v, disabled %v", err, disabled())
	}
	if !slices.Contains(asked, "pair") {
		t.Errorf("asked of %v", asked)
	}
	if err := s.SetRoleDisabledIf(ctx, "big", false, func(Role) error { return nil }, 0); err != nil || disabled() {
		t.Errorf("let: %v, disabled %v", err, disabled())
	}
	if err := s.SetRoleDisabledIf(ctx, "none", false, func(Role) error { return nil }, 0); !errors.Is(err, ErrNoRole) {
		t.Errorf("no such role: %v", err)
	}
}
