// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
)

// A subscription made through an integration for its user linked to a
// Massimo user keeps the identity the call acted through and the
// installation id it came with, and goes with the end of that link: the
// integration user's removal, an unlink, a link to another user. Then the
// linked user's own list shows her own subscription alone, and a
// delivery to her reaches it alone, where it reached both; the user
// linked anew gets nothing (AP IntegrationLeftovers, Block 1;
// LinkedRemoval.D3-A).
func TestPushSubscriptionEndsWithTheLink(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"removed", "unlinked", "linked anew"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
			ts, s := r.ts, r.s
			st := s.opts.Store
			ctx := t.Context()
			i, key := registerHA(t, st, []string{"read", "preferences"})
			anna := linkedToAnna(t, s, key, i)
			bob, err := st.AddUser(ctx, store.User{Name: "bob", Role: store.RoleOperator}, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
			if err != nil {
				t.Fatal(err)
			}
			svc := pushService(t, ts)
			if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", annaKey, svc.Subscription("/send/own", "anna's phone")); code != 201 {
				t.Fatalf("anna's own subscription: %d %s", code, text)
			}
			if rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/ha", "through Home Assistant"), as(haAnna, LevelView)); rec.Code != 201 {
				t.Fatalf("the subscription through the integration: %d %s", rec.Code, rec.Body.String())
			}

			ids, err := st.IntegrationIdentities(ctx, i.ID)
			at := slices.IndexFunc(ids, func(id store.IntegrationIdentity) bool { return id.Subject == haAnna })
			if err != nil || at < 0 {
				t.Fatalf("the identities %+v %v", ids, err)
			}
			subs, err := st.PushSubscriptions(ctx, anna.ID)
			if err != nil || len(subs) != 2 {
				t.Fatalf("anna's subscriptions %+v %v", subs, err)
			}
			for _, sub := range subs {
				through := sub.Label == "through Home Assistant"
				if through && (sub.IdentityID != ids[at].ID || sub.InstanceID != haInstance) || !through && (sub.IdentityID != 0 || sub.InstanceID != "") {
					t.Fatalf("the row %q: the identity %d, the installation %q; the call's identity %d", sub.Label, sub.IdentityID, sub.InstanceID, ids[at].ID)
				}
			}

			listed := func() []string {
				t.Helper()
				code, text := callAPI(t, ts, "GET", "/api/v1/me/push", annaKey, "")
				var list []pushView
				if err := json.Unmarshal([]byte(text), &list); code != 200 || err != nil {
					t.Fatalf("anna's list: %d %s", code, text)
				}
				var out []string
				for _, v := range list {
					out = append(out, v.Label)
				}
				slices.Sort(out)
				return out
			}
			delivered := func(user int64) []string {
				t.Helper()
				before := len(svc.Received())
				s.webPush.Deliver(ctx, user, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v9.9.9"}, Time: time.Now(), URL: "/"})
				var out []string
				for _, got := range svc.Received()[before:] {
					if got.Err != nil {
						t.Fatalf("the push: %v", got.Err)
					}
					out = append(out, got.Path)
				}
				slices.Sort(out)
				return out
			}
			if got := listed(); !slices.Equal(got, []string{"anna's phone", "through Home Assistant"}) {
				t.Fatalf("anna's list while linked: %v", got)
			}
			if got := delivered(anna.ID); !slices.Equal(got, []string{"/send/ha", "/send/own"}) {
				t.Fatalf("delivered while linked: %v", got)
			}

			method, path, body := "DELETE", "/api/v1/users/"+i.UUID+":"+haAnna, ""
			switch how {
			case "unlinked":
				method, path, body = "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, `{"user":null}`
			case "linked anew":
				method, path, body = "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, `{"user":"bob"}`
			}
			if rec := sendFrom(s, method, path, lan, "secret", body); rec.Code != 200 {
				t.Fatalf("%s: %d %s", how, rec.Code, rec.Body.String())
			}
			if got := listed(); !slices.Equal(got, []string{"anna's phone"}) {
				t.Errorf("anna's list once %s: %v", how, got)
			}
			if got := delivered(anna.ID); !slices.Equal(got, []string{"/send/own"}) {
				t.Errorf("delivered to anna once %s: %v", how, got)
			}
			if got := delivered(bob.ID); len(got) != 0 {
				t.Errorf("delivered to bob once %s: %v", how, got)
			}
		})
	}
}

// A subscription through an integration whose link ends after the call
// was let in, and before the row is written, is refused 403 with
// push_link_ended, and nothing is written: addPush with the principal of
// a call for the linked user, the integration's user unlinked once it
// was made.
func TestPushLinkEndedRefusal(t *testing.T) {
	t.Parallel()
	s := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences"})
	anna := linkedToAnna(t, s, key, i)
	tok, ok, err := st.TokenByHash(ctx, store.HashToken(key))
	if err != nil || !ok {
		t.Fatalf("the integration's key: %v %v", ok, err)
	}
	ids, err := st.IntegrationIdentities(ctx, i.ID)
	at := slices.IndexFunc(ids, func(id store.IntegrationIdentity) bool { return id.Subject == haAnna })
	if err != nil || at < 0 {
		t.Fatalf("the identities %+v %v", ids, err)
	}
	p := &principal{mode: modeUsers, user: anna, token: tok, caps: map[string]bool{"read": true, "preferences": true},
		integration: &i, actsFor: &ids[at], instance: haInstance}
	if _, err := st.LinkIntegrationUser(ctx, i.ID, haAnna, 0, 0); err != nil {
		t.Fatal(err)
	}
	r := withPrincipal(httptest.NewRequest("POST", "/api/v1/me/push", strings.NewReader(subscription(t, "https://push.example.net/send/late", "late"))), p)
	err = s.addPush(httptest.NewRecorder(), r)
	if status, body := refusalBody(t, err); !isRefusal(status, body, 403, "push_link_ended", "",
		"the link of the integration's user ended while the subscription was made; subscribe again") {
		t.Errorf("the subscription once the link ended: %d %s", status, body)
	}
	if subs, err := st.PushSubscriptions(ctx, anna.ID); err != nil || len(subs) != 0 {
		t.Errorf("written: %+v %v", subs, err)
	}
}
