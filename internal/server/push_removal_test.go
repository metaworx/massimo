// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push/pushtest"
	"go.metaworx.ch/massimo/internal/store"
)

// A caller without the capability notifications removes a push
// subscription of its own, made with its session or key, with the key
// its session was made from or with the session made from its key, and
// is answered 404 for any other: a user whose role lost the capability,
// an integration whose maximum lacks it, preferences kept, through it
// for the user it acts as and without the header. The subscription it
// may not remove is still sent to; listing and subscribing still need
// the capability, and a user with it removes any of hers. Each removal
// is an audit row (AP SubscriptionRemoval, D1-A to D3-A; notifications
// where preferences was, AP IntegrationLeftovers, D7-C).
func TestOwnPushSubscriptionRemovedWithoutNotifications(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	st := s.opts.Store
	ctx := t.Context()
	svc := pushtest.New(t, nil)
	subscribe := func(token, path string, headers map[string]string) int64 {
		t.Helper()
		rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, token, svc.Subscription(path, path), headers)
		var v pushView
		if json.Unmarshal(rec.Body.Bytes(), &v); rec.Code != 201 || v.ID == 0 {
			t.Fatalf("subscribe %s: %d %s", path, rec.Code, rec.Body.String())
		}
		return v.ID
	}
	var removals []string // each DELETE's audit row, in order: its target and result
	remove := func(what, token string, id int64, headers map[string]string, want int) {
		t.Helper()
		rec := sendFromWith(s, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(id, 10), lan, token, "", headers)
		switch {
		case rec.Code != want:
			t.Errorf("%s: %d %s, want %d", what, rec.Code, rec.Body.String(), want)
		case want == 404 && errorOf(rec.Body.String()) != fmt.Sprintf("no subscription %d of yours", id):
			t.Errorf("%s: %s", what, rec.Body.String())
		}
		result := store.ResultOK
		if want != 200 {
			result = store.ResultFailed
		}
		removals = append(removals, fmt.Sprintf("push:%d %s", id, result))
	}
	kept := func(id int64) bool {
		t.Helper()
		_, ok, err := st.PushSubscription(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	roleOf := func(name, role string) {
		t.Helper()
		if _, err := st.UpdateUser(ctx, name, func(u *store.User) error { u.Role = role; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	// stillRefused: the list and a subscription are refused for want of
	// notifications, by the refusal's status, code, parameters and text (AP
	// SubscriptionRemoval, D6-A): a regular user's names the capability in
	// its parameters, as TestNotificationsRoutes checks it, and a call with
	// an integration's key is answered forbidden with the same text
	// (authorize), as TestNotificationsThroughIntegrationFollowItsChain
	// reads it.
	type refusal struct{ code, params string }
	ofUser, ofIntegration := refusal{"capability_required", `{"capability":"notifications"}`}, refusal{"forbidden", ""}
	stillRefused := func(what, token string, headers map[string]string, want refusal) {
		t.Helper()
		for _, m := range []string{"GET", "POST"} {
			rec := sendFromWith(s, m, "/api/v1/me/push", lan, token, svc.Subscription("/send/refused", ""), headers)
			if !isRefusal(rec.Code, rec.Body.String(), 403, want.code, want.params, `capability "notifications" required`) {
				t.Errorf("%s, %s: %d %s, want 403 %s for notifications", what, m, rec.Code, rec.Body.String(), want.code)
			}
		}
	}

	// A viewer subscribes with a key, with the session made from it and
	// with a second key, and is made a guest.
	bob := userToken(t, st, "bob", store.RoleViewer)
	rec := sendFrom(s, "POST", "/api/v1/login/key", lan, bob, `{"label": "phone"}`)
	var session struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &session); rec.Code != 200 || session.Token == "" {
		t.Fatalf("the key's session: %d %s", rec.Code, rec.Body.String())
	}
	u, _, err := st.User(ctx, "bob")
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := st.AddToken(ctx, u.ID, store.TokenAPI, "laptop", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	byKey := subscribe(bob, "/send/bob-key", nil)
	bySession := subscribe(session.Token, "/send/bob-session", nil)
	bySecond := subscribe(second, "/send/bob-second", nil)
	roleOf("bob", store.RoleGuest)
	stillRefused("bob a guest, with the session", session.Token, nil, ofUser)
	remove("the session, the second key's", session.Token, bySecond, nil, 404)
	if !kept(bySecond) {
		t.Fatal("the second key's subscription went with the session's refused removal")
	}
	remove("the session, its key's", session.Token, byKey, nil, 200)
	remove("the key, its session's", bob, bySession, nil, 200)
	remove("the second key, its own", second, bySecond, nil, 200)
	if kept(byKey) || kept(bySession) || kept(bySecond) {
		t.Fatal("bob's subscriptions kept after their removal")
	}

	// An integration whose user is linked to anna, whose chain then
	// lacks notifications, at anna made a guest and at its maximum: its
	// subscription for anna and its own without the header, not anna's
	// own browser's.
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications", "setpoint", "lock"})
	anna := linkedToAnna(t, s, key, i)
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	h := as(haAnna, LevelControl)
	forAnna := subscribe(key, "/send/ha-anna", h)
	annasOwn := subscribe(annaKey, "/send/anna", nil)
	itsOwn := subscribe(key, "/send/ha", nil)
	roleOf("anna", store.RoleGuest)
	stillRefused("through the integration, anna a guest", key, h, ofIntegration)
	remove("through the integration, anna a guest, her own", key, annasOwn, h, 404)
	remove("through the integration, anna a guest, its own for her", key, forAnna, h, 200)
	roleOf("anna", store.RoleManager)
	forAnna = subscribe(key, "/send/ha-anna", h)
	if rec := sendFrom(s, "PUT", "/api/v1/integrations/"+i.UUID, lan, "secret", `{"max_caps": ["read", "preferences", "setpoint", "lock"]}`); rec.Code != 200 {
		t.Fatalf("the maximum: %d %s", rec.Code, rec.Body.String())
	}
	stillRefused("through the integration", key, h, ofIntegration)
	stillRefused("the integration without the header", key, nil, ofIntegration)
	remove("through the integration, anna's own", key, annasOwn, h, 404)
	remove("through the integration, its own for anna", key, forAnna, h, 200)
	remove("the integration without the header, its own", key, itsOwn, nil, 200)
	s.webPush.Deliver(ctx, anna.ID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v9.9.9"}, Time: time.Now(), URL: "/"})
	if got := svc.Received(); len(got) != 1 || got[0].Err != nil || got[0].Path != "/send/anna" {
		t.Fatalf("anna's notification: %+v, want one, to her own browser's", got)
	}

	// Anna, a manager, removes any of hers, as before.
	_, annaSecond, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "laptop", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	remove("anna, her second key's", annaKey, subscribe(annaSecond, "/send/anna-laptop", nil), nil, 200)
	remove("anna, her own", annaKey, annasOwn, nil, 200)

	var got []string
	for _, r := range auditRows(t, ts, "secret", "?limit=100") {
		if r.Action == "push.unsubscribe" {
			got = append(got, r.Target+" "+r.Result)
		}
	}
	slices.Reverse(got) // the audit lists the newest first
	if !slices.Equal(got, removals) {
		t.Errorf("the audit's removals: %v, want %v", got, removals)
	}
}
