// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// A phone's bound key sending a body that takes minutes is judged by its
// signature as of the request's arrival, not refused clock_off.
func TestHeldBodyOfABoundKey(t *testing.T) {
	t.Parallel()
	var later atomic.Int64
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.proofClock = func() time.Time { return proofAt.Add(time.Duration(later.Load())) }
	r := startServer(t, quiet(), withOptions(opts))
	anna, err := opts.Store.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOwner}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	ph := newTestPhone(t)
	key, secret := boundKey(t, opts.Store, anna.ID, "phone", ph)
	status, body := sendLate(t, r.ts, "POST", "/api/v1/users", secret, `{"name":"bert","role":"viewer"}`,
		func() { later.Store(int64(5 * time.Minute)) },
		func(req *http.Request) { req.Header.Set(keyProofHeader, ph.request(key.ID, proofAt)) })
	if status != 201 {
		t.Errorf("the request: %d %s", status, body)
	}
}
