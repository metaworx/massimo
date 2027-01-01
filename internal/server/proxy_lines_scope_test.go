// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The proxy's lines that name a client's address (AP ProxyLimits v1.0: a
// refused connection, a discarded command, a factory reset not passed on) over a scoped user (AP Apartments
// v1.5, Blocks 10d, 11 and 12): they are the Cube's, of no room, and reach
// none, in the log, its alerts, the apartment's stream or a notification.

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

func TestProxyLinesReachNoScopedUser(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	w := v.openApt(t, key, "", "")
	_, _, c := aptBurst(t, w, 0, mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300"))
	const address = "192.0.2.77"
	for _, e := range []proxy.Event{
		{Kind: proxy.EventRefused, Level: slog.LevelWarn, Remote: address + ":5000", Summary: map[string]any{"why": "connections"}},
		{Kind: proxy.EventDiscarded, Level: slog.LevelWarn, Remote: address + ":5000", Summary: map[string]any{"line": "s", "why": "rate"}},
		{Kind: proxy.EventResetRefused, Level: slog.LevelWarn, Remote: address + ":5000", Summary: map[string]any{"why": "closed"}},
	} {
		v.rt.proxyEvent(e)
	}
	// the house reads both, with the address
	testkit.Eventually(t, "the house's log", func() bool {
		_, text := callAPI(t, v.ts, "GET", "/api/v1/log?level=debug&limit=200", "secret", "")
		return strings.Contains(text, "proxy_refused") && strings.Contains(text, "proxy_discarded") && strings.Contains(text, "proxy_reset_refused") && strings.Contains(text, address)
	})
	for _, path := range []string{"/api/v1/log?level=debug&limit=200", "/api/v1/log/alerts?lines=true&seen=true"} {
		code, text := callAPI(t, v.ts, "GET", path, key, "")
		if code != 200 || strings.Contains(text, address) || strings.Contains(text, "proxy_") {
			t.Errorf("%s: %d %s", path, code, text)
		}
	}
	// a line of the guest's room after them ends what the stream may hold
	v.sendAt(clock, 0, 3)
	at, after := w.Await(t, c, "the room's line", func(e testkit.Event) bool { return isEvent(e) && e.Kind == "change" })
	for _, e := range w.Since(c, nil)[:after-c] {
		b, _ := json.Marshal(e)
		if strings.HasPrefix(e.Kind, "proxy_") || strings.Contains(string(b), address) {
			t.Errorf("on the stream: %s (%v)", b, at.Kind)
		}
	}
	sc, err := v.s.scopeOf(t.Context(), gina, clock.Now())
	if err != nil || sc == nil {
		t.Fatalf("gina's scope: %v %v", sc, err)
	}
	for _, kind := range []string{"proxy_refused", "proxy_discarded", "proxy_reset_refused"} {
		if v.s.scopeTold(sc, notify.Notification{Kind: kind, Cube: "KEQ0000100"}) {
			t.Errorf("%s is told to a scoped user", kind)
		}
	}
}

// The audit's lines of the maintenance mode and of the invalidation (AP
// IncidentTools v1.0, Blocks 1 and 4) are the house's: none reaches a
// scoped user, one whose role holds audit included, in the log or its
// alerts.
func TestMaintenanceAndInvalidationLinesReachNoScopedUser(t *testing.T) {
	t.Parallel()
	v, _, _, key := scopedStreamRig(t)
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "warden", Capabilities: []string{"read", "audit"}}, 0); err != nil {
		t.Fatal(err)
	}
	walt, warden := v.guest(t, "walt", "warden", 0)
	v.stayNow(t, v.s.now(), "casa", walt.Name)
	for _, ev := range []store.Event{CommandLineMaintenanceOff(), CommandLineInvalidated(store.Invalidation{Step: store.StepSessions, Sessions: 3}, 0)} {
		if err := v.st.InsertEvent(t.Context(), ev); err != nil {
			t.Fatal(err)
		}
	}
	_, text := callAPI(t, v.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	if !strings.Contains(text, `"invalidated"`) || !strings.Contains(text, `"maintenance"`) {
		t.Fatalf("the house's log: %s", text)
	}
	for _, token := range []string{key, warden} {
		for _, path := range []string{"/api/v1/log?level=debug&limit=200", "/api/v1/log/alerts?lines=true&seen=true"} {
			code, text := callAPI(t, v.ts, "GET", path, token, "")
			if code != 200 || strings.Contains(text, `"invalidated"`) || strings.Contains(text, `"maintenance"`) {
				t.Errorf("%s: %d %s", path, code, text)
			}
		}
	}
}
