// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"log/slog"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// callerNotRead matches the line of a caller of a stream or a push who is
// refused because the store could not be read.
var callerNotRead = testkit.MsgAt(slog.LevelError, "api: the caller of a stream or a push not read; it is refused")

// admissionServer is a server with users whose log is watched, and the
// principal of the key given, as a stream holds it.
func admissionServer(t *testing.T, key func(*store.Store) string) (*rig, *principal) {
	t.Helper()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")), withLog(slog.LevelInfo), quiet())
	p, err := r.s.resolve(t.Context(), modeUsers, key(r.s.opts.Store), clientFrom{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r, p
}

// A caller refused because the store cannot be read is said in the log.
func TestAdmissionSaysTheStoreNotRead(t *testing.T) {
	t.Parallel()
	r, p := admissionServer(t, func(st *store.Store) string { return userToken(t, st, "anna", store.RoleOperator) })
	r.stop()
	r.s.opts.Store.Close()
	m := r.log.Mark()
	if _, ok := r.s.admittedNow(t.Context(), p); ok {
		t.Fatal("admitted on a closed store")
	}
	r.log.Has(t, m, "the line of the caller not read", callerNotRead)
}

// The same of a call through an integration, and of the user it acts for.
func TestIntegrationAdmissionSaysTheStoreNotRead(t *testing.T) {
	t.Parallel()
	var integ store.Integration
	r, np := admissionServer(t, func(st *store.Store) (key string) {
		integ, key = registerHA(t, st, []string{"read"})
		return key
	})
	r.stop()
	r.s.opts.Store.Close()
	m := r.log.Mark()
	if _, ok := r.s.stillActsFor(t.Context(), np, np, time.Now(), "read"); ok {
		t.Fatal("admitted on a closed store")
	}
	r.log.Has(t, m, "the line of the caller not read", callerNotRead)

	m = r.log.Mark()
	id := &store.IntegrationIdentity{RealUserID: np.user.ID}
	if _, refused := r.s.actingFor(t.Context(), np, np.caps, &integ, id, LevelView, time.Now()); refused == nil {
		t.Fatal("acting on a closed store")
	}
	r.log.Has(t, m, "the line of the user not read",
		testkit.MsgAt(slog.LevelError, "api: a call through an integration is refused, its user or role not read"))
}

// A refusal for a reason of the caller's own is no error of ours.
func TestAdmissionRefusesWithoutALine(t *testing.T) {
	t.Parallel()
	r, p := admissionServer(t, func(st *store.Store) string { return userToken(t, st, "anna", store.RoleOperator) })
	if _, err := r.s.opts.Store.RevokeToken(t.Context(), p.token.ID); err != nil {
		t.Fatal(err)
	}
	m := r.log.Mark()
	if _, ok := r.s.admittedNow(t.Context(), p); ok {
		t.Fatal("admitted with a revoked token")
	}
	r.log.HasNot(t, m, "a line of a caller not read", callerNotRead)
}
