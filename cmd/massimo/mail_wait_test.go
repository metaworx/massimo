// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"testing"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A password the command line writes waits for nothing, and ends a wait
// that runs (AP Mail v1.0, Block 11).
func TestUserCommandsStartNoMailWait(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	st := storekit.Open(t, dir)
	// a server that has had its way in
	if _, err := st.AddUser(ctx, store.User{Name: "root", Role: store.RoleOwner}, "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	check := func(what, name string) {
		t.Helper()
		u, ok, err := st.User(ctx, name)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		if at, err := st.PasswordMailFrom(ctx, u.ID); err != nil || !at.IsZero() {
			t.Errorf("%s: %v %v", what, at, err)
		}
	}
	// waiting gives name a password by another's hand, which waits
	waiting := func(name string) {
		t.Helper()
		if err := st.SetPassword(ctx, name, "a placeholder 2", 0); err != nil {
			t.Fatal(err)
		}
	}
	run := func(input string, args ...string) {
		t.Helper()
		if out, err := runUserWith(t, input, args...); err != nil {
			t.Fatal(out, err)
		}
	}
	run("a-long-secret-1\n", "add", "anna", "-role", "owner", "-password-stdin")
	check("user add", "anna")
	waiting("anna")
	run("a-long-secret-2\n", "passwd", "anna", "-password-stdin")
	check("user passwd", "anna")
	waiting("anna")
	run("a-long-secret-3\n", "rename", "anna", "berta", "-password-stdin")
	check("user rename", "berta")
}
