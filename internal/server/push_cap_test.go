// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"fmt"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A user keeps store.MaxPushSubscriptionsPerUser subscriptions: the next
// new endpoint answers 409 with push_subscriptions_full, a known one
// still updates (200), and another user is not counted.
func TestPushSubscriptionCapRefused(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := rg.ts, rg.s.opts.Store
	const owner = "secret"
	for i := range store.MaxPushSubscriptionsPerUser {
		if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, subscription(t, fmt.Sprintf("https://push.example.net/send/%d", i), "")); code != 201 {
			t.Fatalf("subscription %d: %d %s", i, code, text)
		}
	}
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, subscription(t, "https://push.example.net/send/more", ""))
	if !isRefusal(code, text, 409, "push_subscriptions_full", fmt.Sprintf(`{"limit":%d}`, store.MaxPushSubscriptionsPerUser),
		fmt.Sprintf("you have the most notification subscriptions (%d); remove one first", store.MaxPushSubscriptionsPerUser)) {
		t.Fatalf("one too many: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, subscription(t, "https://push.example.net/send/3", "again")); code != 200 {
		t.Errorf("a known endpoint: %d %s", code, text)
	}
	op := userToken(t, st, "op", store.RoleOperator)
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", op, subscription(t, "https://push.example.net/send/op", "")); code != 201 {
		t.Errorf("another user: %d %s", code, text)
	}
	// Another user's endpoint does not move to a full user.
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, subscription(t, "https://push.example.net/send/op", "")); code != 409 {
		t.Errorf("another user's endpoint moved to a full user: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me/push", op, ""); code != 200 || !strings.Contains(text, "send/op") {
		t.Errorf("the other user's list: %d %s", code, text)
	}
}
