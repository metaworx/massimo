// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

var allCaps = []string{"read", "preferences", "notifications", "setpoint", "lock", "configure", "rename", "structure", "pair", "discover", "backup", "restore", "repair", "guests", "users", "passwords", "roles", "roles.disable", "capabilities", "cubes", "settings", "update", "restart", "audit", "backup.server", "backup.retry"}

// Roles are listed with their sets, created, renamed, given another
// set, disabled and removed under the rules of docs/store.md section 6.
func TestRoles(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	roles, err := s.Roles(ctx)
	if err != nil || len(roles) != 6 || roles[0].Key != RoleOwner || roles[5].Key != RoleIntegration || !roles[1].Builtin {
		t.Fatalf("roles %+v %v", roles, err)
	}
	if strings.Join(roles[2].Capabilities, ",") != "backup,configure,discover,lock,notifications,preferences,read,setpoint" {
		t.Fatalf("operator %v", roles[2].Capabilities)
	}
	night, err := s.AddRole(ctx, Role{Key: "Night", Name: "Night shift", Capabilities: []string{"setpoint", "read", "setpoint", " "}}, 0)
	if err != nil || night.Key != "night" || night.Name != "Night shift" || night.Builtin || strings.Join(night.Capabilities, ",") != "read,setpoint" {
		t.Fatalf("add %+v %v", night, err)
	}
	if _, err := s.AddRole(ctx, Role{Key: "night"}, 0); !errors.Is(err, ErrRoleExists) {
		t.Fatalf("add twice: %v", err)
	}
	if _, err := s.AddRole(ctx, Role{Key: "1bad"}, 0); !errors.Is(err, ErrBadRole) {
		t.Fatalf("bad key: %v", err)
	}
	night, err = s.UpdateRole(ctx, "night", func(r *Role) error { r.Name, r.Capabilities = "Nights", []string{"read", "lock"}; return nil }, 0)
	if err != nil || night.Name != "Nights" || strings.Join(night.Capabilities, ",") != "lock,read" || night.Version != 2 {
		t.Fatalf("update %+v %v", night, err)
	}
	if _, err := s.UpdateRole(ctx, RoleOwner, func(*Role) error { return nil }, 0); !errors.Is(err, ErrImmutable) {
		t.Fatalf("update owner: %v", err)
	}
	if err := s.SetRoleDisabled(ctx, RoleOwner, true, 0); !errors.Is(err, ErrImmutable) {
		t.Fatalf("disable owner: %v", err)
	}
	if err := s.DeleteRole(ctx, RoleViewer, 0); !errors.Is(err, ErrImmutable) {
		t.Fatalf("delete a default role: %v", err)
	}
	if err := s.SetRoleDisabled(ctx, "night", true, 0); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := s.Role(ctx, "night"); !r.Disabled {
		t.Fatal("not disabled")
	}
	if err := s.SetRoleDisabled(ctx, "nope", true, 0); !errors.Is(err, ErrNoRole) {
		t.Fatalf("disable unknown: %v", err)
	}
	u, _ := s.AddUser(ctx, User{Name: "n1", Role: "night"}, "", 0)
	if r, _, _ := s.Role(ctx, "night"); r.Users != 1 {
		t.Fatalf("users %d", r.Users)
	}
	if err := s.DeleteRole(ctx, "night", 0); !errors.Is(err, ErrRoleInUse) {
		t.Fatalf("delete in use: %v", err)
	}
	s.DeleteUser(ctx, u.Name, 0)
	if err := s.DeleteRole(ctx, "night", 0); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Role(ctx, "night"); ok {
		t.Fatal("removed role still found")
	}
	if _, err := s.AddUser(ctx, User{Name: "n2", Role: "night"}, "", 0); !errors.Is(err, ErrNoRole) {
		t.Fatalf("user with a removed role: %v", err)
	}
	// The key again: a row of its own, the removed one left as it was
	// (migration 0024).
	back, err := s.AddRole(ctx, Role{Key: "night", Capabilities: []string{"read"}}, 0)
	if err != nil || back.ID == night.ID || back.UUID == night.UUID || back.UUID == "" || back.Disabled || strings.Join(back.Capabilities, ",") != "read" {
		t.Fatalf("added again %+v %v", back, err)
	}
	if _, err := s.AddRole(ctx, Role{Key: "night"}, 0); !errors.Is(err, ErrRoleExists) {
		t.Fatalf("a live role's key: %v", err)
	}
}

// The effective set: everything for owner, nothing for a disabled role,
// the role's set minus the disabled capabilities otherwise, with those
// disabled capabilities beside it, none for owner.
func TestEffective(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	caps, disabled, off, err := s.Effective(ctx, RoleOwner, allCaps)
	if err != nil || off || len(caps) != len(allCaps) || disabled != nil {
		t.Fatalf("owner %v %v %v %v", caps, disabled, off, err)
	}
	if caps, disabled, _, _ := s.Effective(ctx, RoleViewer, allCaps); strings.Join(caps, ",") != "notifications,preferences,read" || len(disabled) != 0 {
		t.Fatalf("viewer %v %v", caps, disabled)
	}
	if err := s.SetCapabilityDisabled(ctx, "pair", true, 0); err != nil {
		t.Fatal(err)
	}
	s.SetCapabilityDisabled(ctx, "pair", true, 0) // twice is fine
	if d, _ := s.DisabledCapabilities(ctx); strings.Join(d, ",") != "pair" {
		t.Fatalf("disabled %v", d)
	}
	if caps, disabled, _, _ := s.Effective(ctx, RoleManager, allCaps); slices.Contains(caps, "pair") || len(caps) != 17 || strings.Join(disabled, ",") != "pair" {
		t.Fatalf("manager without pair %v, disabled %v", caps, disabled)
	}
	if caps, disabled, _, _ := s.Effective(ctx, RoleOwner, allCaps); len(caps) != len(allCaps) || disabled != nil {
		t.Fatal("a disabled capability touched owner")
	}
	s.SetCapabilityDisabled(ctx, "pair", false, 0)
	if caps, _, _, _ := s.Effective(ctx, RoleManager, allCaps); len(caps) != 18 {
		t.Fatalf("manager %v", caps)
	}
	s.SetRoleDisabled(ctx, RoleManager, true, 0)
	if caps, _, off, _ := s.Effective(ctx, RoleManager, allCaps); !off || len(caps) != 0 {
		t.Fatalf("disabled manager %v %v", caps, off)
	}
	if _, _, _, err := s.Effective(ctx, "nope", allCaps); !errors.Is(err, ErrNoRole) {
		t.Fatalf("unknown role: %v", err)
	}
}

// A role may require a second factor (AP SecondFactor, D69-A): the
// owner's, fixed otherwise, among them, the integration's refused, its
// users signing in by no password.
func TestRoleSecondFactor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	for _, key := range []string{RoleOwner, RoleViewer} {
		was, _, _ := s.Role(ctx, key)
		if was.SecondFactor {
			t.Errorf("%s requires one from the start", key)
		}
		if err := s.SetRoleSecondFactor(ctx, key, true, 0); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if r, _, _ := s.Role(ctx, key); !r.SecondFactor || r.Version != was.Version+1 {
			t.Errorf("%s: %+v", key, r)
		}
		if err := s.SetRoleSecondFactor(ctx, key, false, 0); err != nil {
			t.Fatal(err)
		}
		if r, _, _ := s.Role(ctx, key); r.SecondFactor {
			t.Errorf("%s still requires one", key)
		}
	}
	if err := s.SetRoleSecondFactor(ctx, RoleIntegration, true, 0); !errors.Is(err, ErrImmutable) {
		t.Errorf("integration: %v", err)
	}
	if err := s.SetRoleSecondFactor(ctx, "nope", true, 0); !errors.Is(err, ErrNoRole) {
		t.Errorf("unknown: %v", err)
	}
	// A change of the role's name and set keeps the flag.
	s.SetRoleSecondFactor(ctx, RoleViewer, true, 0)
	if r, err := s.UpdateRole(ctx, RoleViewer, func(r *Role) error { r.Name = "Look"; return nil }, 0); err != nil || !r.SecondFactor {
		t.Errorf("after a change: %+v %v", r, err)
	}
}

// A role counts its users who sign in by a password and have no second
// factor, neither one without a password nor a removed one among them, and
// a user says whether its role requires one.
func TestRoleWithoutFactor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	withFactor(t, s, "anna", 0)
	for name, password := range map[string]string{"ben": "violet-harbour-lamp", "cleo": "violet-harbour-lamp", "dora": ""} {
		if _, err := s.AddUser(ctx, User{Name: name, Role: RoleOperator}, password, 0); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if err := s.DeleteUser(ctx, "cleo", 0); err != nil {
		t.Fatal(err)
	}
	if r, _, err := s.Role(ctx, RoleOperator); err != nil || r.WithoutFactor != 1 {
		t.Errorf("without one: %d %v", r.WithoutFactor, err)
	}
	for _, required := range []bool{false, true} {
		if err := s.SetRoleSecondFactor(ctx, RoleOperator, required, 0); err != nil {
			t.Fatal(err)
		}
		if u, _, err := s.User(ctx, "ben"); err != nil || u.RoleRequiresFactor != required {
			t.Errorf("required %v: the user says %v %v", required, u.RoleRequiresFactor, err)
		}
	}
}
