// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push/pushtest"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// subscribed is the row of a subscription the request made, which must
// answer 201.
func subscribed(t *testing.T, what string, code int, text string) pushView {
	t.Helper()
	var v pushView
	if err := json.Unmarshal([]byte(text), &v); code != 201 || err != nil || v.ID == 0 {
		t.Fatalf("%s: %d %s", what, code, text)
	}
	return v
}

// deliveredTo delivers a notification of the kind update to the user's
// subscriptions through the server's Web Push, and returns the paths of
// the endpoints at svc it reached, sorted.
func deliveredTo(t *testing.T, s *Server, svc *pushtest.Service, user int64) []string {
	t.Helper()
	before := len(svc.Received())
	s.webPush.Deliver(t.Context(), user, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v9.9.9"}, Time: time.Now(), URL: "/"})
	out := []string{}
	for _, got := range svc.Received()[before:] {
		if got.Err != nil {
			t.Fatalf("the push: %v", got.Err)
		}
		out = append(out, got.Path)
	}
	slices.Sort(out)
	return out
}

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
			i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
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
			if got := listed(); !slices.Equal(got, []string{"anna's phone", "through Home Assistant"}) {
				t.Fatalf("anna's list while linked: %v", got)
			}
			if got := deliveredTo(t, s, svc, anna.ID); !slices.Equal(got, []string{"/send/ha", "/send/own"}) {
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
			if got := deliveredTo(t, s, svc, anna.ID); !slices.Equal(got, []string{"/send/own"}) {
				t.Errorf("delivered to anna once %s: %v", how, got)
			}
			if got := deliveredTo(t, s, svc, bob.ID); len(got) != 0 {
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
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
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
	p := &principal{mode: modeUsers, user: anna, token: tok, caps: map[string]bool{"read": true, "preferences": true, "notifications": true},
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

// A subscription made through an integration for one of its users is sent
// to only while a call of it would be let in now, as its event stream at
// a keep-alive. For the user linked to a Massimo user: nothing while that
// integration's user is disabled, past its end or of a disabled role, the
// linked user is disabled, past its end or of a disabled role, the
// integration is disabled, its maximum lacks read, its own user, the
// holder of its key, is disabled, or another installation id is accepted;
// again once each is undone; at either end a call for her through the
// integration is refused as well. One made for an unlinked user of the
// integration follows the same chain without the link; the integration's
// own, made with its key without the header, follows its key; the linked
// user's own subscription the store's rule and her role's notifications,
// none while her role is disabled (AP IntegrationLeftovers, D9-A;
// docs/api-v1.md, "The subscription"); and one an earlier version made
// through the integration, which names no identity, is never sent to (AP
// IntegrationLeftovers, Block 2; D1-A, D2-A; the ends, D20-A).
func TestPushThroughIntegrationWhileItsCallIsLetIn(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, s, key, i)
	actsAs(t, s, key, haBruno, LevelControl)
	bruno, ok, err := st.User(ctx, i.UUID+":"+haBruno)
	if err != nil || !ok {
		t.Fatalf("the integration's unlinked user: %v %v", ok, err)
	}
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	svc := pushService(t, ts)
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", annaKey, svc.Subscription("/send/own", "anna's phone"))
	subscribed(t, "anna's own subscription", code, text)
	rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/ha", "through Home Assistant"), as(haAnna, LevelView))
	subscribed(t, "the subscription through the integration", rec.Code, rec.Body.String())
	rec = sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/older", "an earlier version's"), as(haAnna, LevelView))
	older := subscribed(t, "the earlier version's subscription", rec.Code, rec.Body.String())
	// As a version before migration 0104 made it: no identity, no
	// installation id.
	if _, err := storekit.Raw(t, st).ExecContext(ctx, `UPDATE push_subscriptions SET identity_id = NULL, instance_id = '' WHERE id = ?`, older.ID); err != nil {
		t.Fatal(err)
	}
	rec = sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/unlinked", "through Home Assistant, unlinked"), as(haBruno, LevelView))
	subscribed(t, "the subscription through the integration for its unlinked user", rec.Code, rec.Body.String())
	rec = sendFrom(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/integration", "Home Assistant"))
	subscribed(t, "the integration's own subscription", rec.Code, rec.Body.String())

	both, own, unlinked, integration, none := []string{"/send/ha", "/send/own"}, []string{"/send/own"}, []string{"/send/unlinked"}, []string{"/send/integration"}, []string{}
	check := func(what string, wantAnna, wantUnlinked, wantIntegration []string) {
		t.Helper()
		for _, c := range []struct {
			whose string
			user  int64
			want  []string
		}{{"anna", anna.ID, wantAnna}, {"the unlinked user", bruno.ID, wantUnlinked}, {"the integration", i.UserID, wantIntegration}} {
			if got := deliveredTo(t, s, svc, c.user); !slices.Equal(got, c.want) {
				t.Errorf("delivered to %s, %s: %v, want %v", c.whose, what, got, c.want)
			}
		}
	}
	check("linked", both, unlinked, integration)

	name := i.UUID + ":" + haAnna
	put := func(path, body string) {
		t.Helper()
		if rec := sendFrom(s, "PUT", path, lan, "secret", body); rec.Code != 200 {
			t.Fatalf("PUT %s %s: %d %s", path, body, rec.Code, rec.Body.String())
		}
	}
	role := func(key string, disabled bool) {
		t.Helper()
		if err := st.SetRoleDisabled(ctx, key, disabled, 0); err != nil {
			t.Fatal(err)
		}
	}
	// ends gives the user who an end date, the zero time for none.
	ends := func(who string, end time.Time) {
		t.Helper()
		if _, err := st.UpdateUser(ctx, who, func(u *store.User) error { u.ExpiresAt = end; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	passed := time.Now().Add(-time.Minute)
	holder := func(disabled bool) {
		t.Helper()
		if _, err := st.UpdateUser(ctx, i.UUID+":", func(u *store.User) error { u.Disabled = disabled; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	accept := func(instance string) {
		t.Helper()
		if rec := sendFromWith(s, "GET", "/api/v1/me", lan, key, "", asFrom(haAnna, LevelView, instance)); rec.Code != 403 || !strings.Contains(rec.Body.String(), `"code": "instance_pending"`) {
			t.Fatalf("a call from %s: %d %s", instance, rec.Code, rec.Body.String())
		}
		if rec := sendFrom(s, "POST", "/api/v1/integrations/"+i.UUID+"/accept-instance", lan, "secret", ""); rec.Code != 200 {
			t.Fatalf("accept %s: %d %s", instance, rec.Code, rec.Body.String())
		}
	}
	// At an end, a call for anna through the integration is refused too,
	// as user_disabled: the store's rule passes over a row of a user past
	// her end on its own, so the push alone would not show the chain's
	// check of the linked user's end (actingFor).
	ended := map[string]bool{"the integration's user past its end": true, "the linked user past its end": true}
	called := func(what string, status int, code string) {
		t.Helper()
		rec := sendFromWith(s, "GET", "/api/v1/me", lan, key, "", as(haAnna, LevelView))
		if rec.Code != status || status != 200 && answerCode(rec.Body.String()) != code {
			t.Errorf("%s: a call for anna through the integration: %d %s, want %d %s", what, rec.Code, rec.Body.String(), status, code)
		}
	}
	for _, c := range []struct {
		what                          string
		do, undo                      func()
		anna, unlinked, ofIntegration []string
	}{
		{"the integration's user disabled", func() { put("/api/v1/users/"+name, `{"disabled":true}`) }, func() { put("/api/v1/users/"+name, `{"disabled":false}`) },
			own, unlinked, integration},
		{"the integration's user past its end", func() { ends(name, passed) }, func() { ends(name, time.Time{}) },
			own, unlinked, integration},
		{"its role disabled", func() { put("/api/v1/users/"+name, `{"role":"viewer"}`); role(store.RoleViewer, true) }, func() { role(store.RoleViewer, false) },
			own, unlinked, integration},
		{"the linked user's role disabled", func() { role(store.RoleManager, true) }, func() { role(store.RoleManager, false) },
			none, unlinked, integration},
		{"the integration disabled", func() { put("/api/v1/integrations/"+i.UUID, `{"state":"disabled"}`) }, func() { put("/api/v1/integrations/"+i.UUID, `{"state":"active"}`) },
			own, none, none},
		{"its maximum without read", func() { put("/api/v1/integrations/"+i.UUID, `{"max_caps":["preferences","notifications"]}`) },
			func() { put("/api/v1/integrations/"+i.UUID, `{"max_caps":["read","preferences","notifications"]}`) }, own, none, none},
		{"the linked user disabled", func() { put("/api/v1/users/anna", `{"disabled":true}`) }, func() { put("/api/v1/users/anna", `{"disabled":false}`) },
			none, unlinked, integration},
		{"the linked user past its end", func() { ends("anna", passed) }, func() { ends("anna", time.Time{}) },
			none, unlinked, integration},
		{"its own user disabled", func() { holder(true) }, func() { holder(false) },
			own, none, none},
		{"another installation accepted", func() { accept("fedcba9876543210fedcba9876543210") }, func() { accept(haInstance) },
			own, none, integration},
	} {
		c.do()
		check(c.what, c.anna, c.unlinked, c.ofIntegration)
		if ended[c.what] {
			called(c.what, 403, "user_disabled")
		}
		c.undo()
		check(c.what+", undone", both, unlinked, integration)
		if ended[c.what] {
			called(c.what+", undone", 200, "")
		}
	}
	if subs, err := st.PushSubscriptions(ctx, 0); err != nil || len(subs) != 5 {
		t.Errorf("the subscriptions after the deliveries: %+v %v", subs, err)
	}
}

// A subscription naming an identity that no longer acts for its user, as
// a binary before migration 0104 left one, is never sent to: one whose
// endpoint such a binary gave another user of the same integration, its
// maker's identity kept, and one naming an identity that such a binary's
// removal of the integration's user made a tombstone, which no next call
// takes. The rows made through the integration for each user are sent to
// (AP IntegrationLeftovers, Block 2).
func TestPushThroughIntegrationOfAnEndedIdentity(t *testing.T) {
	t.Parallel()
	const haCarla = "cccccccc11112222333344445555cccc"
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, s, key, i)
	bob, err := st.AddUser(ctx, store.User{Name: "bob", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []struct{ subject, user string }{{haBruno, "bob"}, {haCarla, "anna"}} {
		actsAs(t, s, key, l.subject, LevelControl)
		if rec := sendFrom(s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+l.subject, lan, "secret", `{"user":"`+l.user+`"}`); rec.Code != 200 {
			t.Fatalf("the link of %s: %d %s", l.subject, rec.Code, rec.Body.String())
		}
	}
	svc := pushService(t, ts)
	through := func(path, subject string) pushView {
		t.Helper()
		rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription(path, "through "+subject[:8]), as(subject, LevelView))
		return subscribed(t, "the subscription "+path, rec.Code, rec.Body.String())
	}
	through("/send/anna", haAnna)
	through("/send/bob", haBruno)
	given := through("/send/given", haAnna)
	through("/send/tomb", haCarla)
	raw := storekit.Raw(t, st)
	if _, err := raw.ExecContext(ctx, `UPDATE push_subscriptions SET user_id = ? WHERE id = ?`, bob.ID, given.ID); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE users SET deleted_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now') WHERE name = ?`,
		`UPDATE user_identities SET deleted_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now') WHERE integration_id = ? AND subject = ?`,
	} {
		args := []any{i.UUID + ":" + haCarla}
		if strings.Contains(q, "user_identities") {
			args = []any{i.ID, haCarla}
		}
		if _, err := raw.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	if subs, err := st.PushSubscriptions(ctx, bob.ID); err != nil || len(subs) != 2 || !slices.ContainsFunc(subs, func(p store.PushSubscription) bool { return p.ID == given.ID && p.IdentityID != 0 }) {
		t.Fatalf("bob's subscriptions, the one given him naming its maker's identity: %+v %v", subs, err)
	}
	if got := deliveredTo(t, s, svc, anna.ID); !slices.Equal(got, []string{"/send/anna"}) {
		t.Errorf("delivered to anna: %v", got)
	}
	if got := deliveredTo(t, s, svc, bob.ID); !slices.Equal(got, []string{"/send/bob"}) {
		t.Errorf("delivered to bob: %v", got)
	}
}

// A notification only the holders of a capability get, server_backup_failed
// for backup.retry, reaches the linked user's own subscription and her
// own event stream, but neither the subscription nor the event stream
// made through the integration for her, whose chain never holds it (the
// role integration's ceiling); a notification for every user reaches
// both (AP IntegrationLeftovers, D4-A).
func TestCapabilityNotificationNotThroughIntegration(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(slog.LevelDebug)
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, s, key, i)
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	svc := pushService(t, ts)
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", annaKey, svc.Subscription("/send/own", "anna's phone"))
	own := subscribed(t, "anna's own subscription", code, text)
	rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/ha", "through Home Assistant"), as(haAnna, LevelView))
	through := subscribed(t, "the subscription through the integration", rec.Code, rec.Body.String())
	mine, theirs := openStream(t, ts, annaKey), openStreamWith(t, ts, key, as(haAnna, LevelView))

	at := logs.Mark()
	s.deliverNotification(anna.ID, notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": "make"}, Time: time.Now(), URL: "/"})
	s.deliverNotification(anna.ID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v9.9.9"}, Time: time.Now(), URL: "/"})

	ev, _ := mine.Await(t, 0, "a notification on anna's own stream", testkit.Kind("notification"))
	if got := notificationOf(ev).Kind; got != notify.KindServerBackupFailed {
		t.Errorf("anna's own stream's first notification: %s", got)
	}
	// Both are published in turn on the Cube's stream: the first one the
	// stream through the integration gets is the update.
	ev, _ = theirs.Await(t, 0, "a notification on the stream through the integration", testkit.Kind("notification"))
	if got := notificationOf(ev).Kind; got != notify.KindUpdate {
		t.Errorf("the stream through the integration got %s first", got)
	}

	// Each subscription's outcome of each notification is a line of the
	// push's log: delivered, or passed over.
	outcome := func(sub pushView, kind string) string {
		t.Helper()
		id := strconv.FormatInt(sub.ID, 10)
		got, _ := logs.Await(t, at, "the outcome of "+kind+" for "+sub.Label, func(r testkit.Record) bool {
			return r.Attrs["subscription"] == id && r.Attrs["kind"] == kind && (r.Msg == "push delivered" || r.Msg == "push passed over: its subscription may not be sent to now")
		})
		return got.Msg
	}
	for _, c := range []struct {
		sub  pushView
		kind string
		want string
	}{
		{own, notify.KindServerBackupFailed, "push delivered"},
		{own, notify.KindUpdate, "push delivered"},
		{through, notify.KindServerBackupFailed, "push passed over: its subscription may not be sent to now"},
		{through, notify.KindUpdate, "push delivered"},
	} {
		if got := outcome(c.sub, c.kind); got != c.want {
			t.Errorf("%s to %s: %q, want %q", c.kind, c.sub.Label, got, c.want)
		}
	}
	var sent []string
	for _, got := range svc.Received() {
		var n notify.Notification
		if err := json.Unmarshal(got.Message, &n); err != nil {
			t.Fatalf("the push to %s: %v", got.Path, err)
		}
		sent = append(sent, got.Path+" "+n.Kind)
	}
	slices.Sort(sent)
	if want := []string{"/send/ha update", "/send/own server_backup_failed", "/send/own update"}; !slices.Equal(sent, want) {
		t.Errorf("the pushes: %v, want %v", sent, want)
	}
}

// The event stream of a caller through no integration gets a
// notification only the holders of a capability get as its user holds
// the capability at the delivery, not as when the stream opened: an
// operator's stream gets no server_backup_failed, and once the operator
// is made a manager, the next one (AP IntegrationLeftovers, D4-A).
func TestCapabilityNotificationOnAStreamOfNoIntegration(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	key := userToken(t, st, "op", store.RoleOperator)
	op, ok, err := st.User(t.Context(), "op")
	if err != nil || !ok {
		t.Fatalf("the operator: %v %v", ok, err)
	}
	stream := openStream(t, ts, key)
	failed := func(step string) {
		s.deliverNotification(op.ID, notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": step}, Time: time.Now(), URL: "/"})
	}
	failed("make")
	if rec := sendFrom(s, "PUT", "/api/v1/users/op", lan, "secret", `{"role":"manager"}`); rec.Code != 200 {
		t.Fatalf("made a manager: %d %s", rec.Code, rec.Body.String())
	}
	failed("copy")
	ev, _ := stream.Await(t, 0, "a notification on the stream", testkit.Kind("notification"))
	if n := notificationOf(ev); n.Kind != notify.KindServerBackupFailed || n.Values["step"] != "copy" {
		t.Errorf("the stream's first notification: %+v", n)
	}
}

// The delivery's check fails closed: a store it cannot read sends nothing
// and says so in one Error line of the push's log; a delivery the
// server's stop cuts off sends nothing and says nothing (AP
// IntegrationLeftovers, Block 2).
func TestAdmitPushFailsClosed(t *testing.T) {
	t.Parallel()
	logger, logs := testkit.LogWatch(nil)
	st := storekit.Open(t, "")
	// As New makes it: the server's own lines are source server.
	s := &Server{opts: Options{Store: st, Logger: logger}, log: logger.With("source", "server")}
	sub := store.PushSubscription{ID: 7, UserID: 1, TokenID: 1}
	n := notify.Notification{Kind: notify.KindUpdate, Time: time.Now()}
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if s.admitPush(stopped, sub, n) {
		t.Error("let through by a delivery cut off")
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if s.admitPush(t.Context(), sub, n) {
		t.Error("let through by a store that cannot be read")
	}
	lines := logs.Since(0, testkit.MsgAt(slog.LevelError, "push: the caller of a subscription not read; it is passed over"))
	if len(lines) != 1 || lines[0].Attrs["source"] != "push" || lines[0].Attrs["subscription"] != "7" {
		t.Errorf("the Error lines: %+v", lines)
	}
}

// A call through an integration for one of its users lists and removes
// only the subscriptions made through that user of the integration:
// neither the linked user's own nor those made through another of the
// integration's users linked to her, whose removal answers 404, as
// another user's does; current marks its own. The linked user's own list
// shows every one of hers, and she removes each (AP IntegrationLeftovers,
// D3-A).
func TestPushThroughIntegrationSeesItsOwn(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, s, key, i)
	actsAs(t, s, key, haBruno, LevelControl)
	if rec := sendFrom(s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haBruno, lan, "secret", `{"user":"anna"}`); rec.Code != 200 {
		t.Fatalf("the link of bruno: %d %s", rec.Code, rec.Body.String())
	}
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", annaKey, subscription(t, "https://push.example.net/send/own", "anna's phone"))
	own := subscribed(t, "anna's own subscription", code, text)
	rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, subscription(t, "https://push.example.net/send/anna", "through anna"), as(haAnna, LevelView))
	viaAnna := subscribed(t, "the subscription through haAnna", rec.Code, rec.Body.String())
	rec = sendFromWith(s, "POST", "/api/v1/me/push", lan, key, subscription(t, "https://push.example.net/send/bruno", "through bruno"), as(haBruno, LevelView))
	viaBruno := subscribed(t, "the subscription through haBruno", rec.Code, rec.Body.String())

	listed := func(what string, list func() (int, string)) []string {
		t.Helper()
		code, text := list()
		var views []pushView
		if err := json.Unmarshal([]byte(text), &views); code != 200 || err != nil {
			t.Fatalf("%s: %d %s", what, code, text)
		}
		out := []string{}
		for _, v := range views {
			out = append(out, v.Label+map[bool]string{true: " (current)"}[v.Current])
		}
		slices.Sort(out)
		return out
	}
	through := func(id string) func() (int, string) {
		return func() (int, string) {
			rec := sendFromWith(s, "GET", "/api/v1/me/push", lan, key, "", as(id, LevelView))
			return rec.Code, rec.Body.String()
		}
	}
	hers := func() (int, string) { return callAPI(t, ts, "GET", "/api/v1/me/push", annaKey, "") }
	if got := listed("the list through haAnna", through(haAnna)); !slices.Equal(got, []string{"through anna (current)"}) {
		t.Errorf("the list through haAnna: %v", got)
	}
	if got := listed("the list through haBruno", through(haBruno)); !slices.Equal(got, []string{"through bruno (current)"}) {
		t.Errorf("the list through haBruno: %v", got)
	}
	if got := listed("anna's own list", hers); !slices.Equal(got, []string{"anna's phone (current)", "through anna", "through bruno"}) {
		t.Errorf("anna's own list: %v", got)
	}
	for _, v := range []pushView{own, viaBruno} {
		rec := sendFromWith(s, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(v.ID, 10), lan, key, "", as(haAnna, LevelView))
		if !isRefusal(rec.Code, rec.Body.String(), 404, "push_subscription_unknown", `{"subscription":`+strconv.FormatInt(v.ID, 10)+`}`, "no subscription "+strconv.FormatInt(v.ID, 10)+" of yours") {
			t.Errorf("%s removed through haAnna: %d %s", v.Label, rec.Code, rec.Body.String())
		}
	}
	if got := listed("anna's own list after the refused removals", hers); !slices.Equal(got, []string{"anna's phone (current)", "through anna", "through bruno"}) {
		t.Errorf("anna's own list after the refused removals: %v", got)
	}
	if rec := sendFromWith(s, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(viaAnna.ID, 10), lan, key, "", as(haAnna, LevelView)); rec.Code != 200 {
		t.Errorf("its own removed through haAnna: %d %s", rec.Code, rec.Body.String())
	}
	if code, text := callAPI(t, ts, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(viaBruno.ID, 10), annaKey, ""); code != 200 {
		t.Errorf("anna removed the one through haBruno: %d %s", code, text)
	}
	if got := listed("anna's own list after the removals", hers); !slices.Equal(got, []string{"anna's phone (current)"}) {
		t.Errorf("anna's own list after the removals: %v", got)
	}
}
