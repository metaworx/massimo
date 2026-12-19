// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// The address the announcement names (ProxiedURL) is taken from the request
// of a caller who holds settings alone. A proxy that passes a client's
// Forwarded header on, or keeps the client's value first in X-Forwarded-Host,
// would otherwise let any signed-in user, a viewer too, choose the host the
// box announces on the LAN. A holder of settings can change the server's
// settings anyway, so the rule gives up no one's reach; reading only what the
// proxy itself sets (the last of a list, Forwarded only beside no
// X-Forwarded-*) would give a chained proxy's inner address and cannot tell a
// client's lone Forwarded from a proxy's, so the caller's capability is the
// bound.
func TestProxiedURLOfSettingsHoldersOnly(t *testing.T) {
	t.Parallel()
	trusted, err := ParseTrustedProxies("127.0.0.1,::1")
	if err != nil {
		t.Fatal(err)
	}
	forged := "https://forged.example.invalid"
	for name, headers := range map[string]map[string]string{
		// The proxy sets nothing of its own, the client's header passes.
		"Forwarded alone": {"Forwarded": "proto=https;host=forged.example.invalid"},
		// The proxy sets X-Forwarded-* correctly but passes Forwarded on,
		// which is read before them.
		"Forwarded over the proxy's own": {
			"X-Forwarded-Proto": "https", "X-Forwarded-Host": "massimo.example.net",
			"Forwarded": "proto=https;host=forged.example.invalid",
		},
		// The proxy appends to X-Forwarded-Host, the client's value stays first.
		"first of X-Forwarded-Host": {
			"X-Forwarded-Proto": "https", "X-Forwarded-Host": "forged.example.invalid, massimo.example.net",
		},
	} {
		for _, role := range []string{store.RoleViewer, store.RoleGuest, store.RoleOperator, store.RoleManager, store.RoleOwner} {
			t.Run(name+"/"+role, func(t *testing.T) {
				t.Parallel()
				r := startServer(t, stored(), withOptions(Options{TrustedProxies: trusted}))
				token := userToken(t, r.st, "caller", role)
				// Whether the role holds settings is read from the route that
				// asks for it, so that the test follows the roles' defaults.
				var settings map[string]any
				holds := getJSON(t, r.ts, token, "/api/v1/settings", &settings) == http.StatusOK
				// The address is noted in the handler, before the answer, and
				// the store's write is synchronous: after the answer nothing
				// is left to wait for, so a "not set" read here is the
				// product's, not a race's. The status shows the request was
				// admitted, so that a refusal cannot pass for a fix.
				resp, _ := callWith(t, r.ts, http.MethodGet, "/api/v1/me", token, "", headers)
				if resp.StatusCode != http.StatusOK {
					t.Fatalf("GET /api/v1/me of a %s: %d", role, resp.StatusCode)
				}
				got := r.s.ProxiedURL()
				stored, _ := r.st.SettingString(t.Context(), store.ProxiedURLKey)
				want := ""
				if holds {
					want = forged
				}
				if got != want || stored != want {
					t.Errorf("a %s (settings %v) set the address to %q, stored %q; want %q", role, holds, got, stored, want)
				}
				// The two ends of the table are fixed, so that it cannot go
				// vacuous with the roles' defaults.
				if role == store.RoleViewer && holds || role == store.RoleOwner && !holds {
					t.Errorf("a %s holds settings: %v", role, holds)
				}
			})
		}
	}
}
