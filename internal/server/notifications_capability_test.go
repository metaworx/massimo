// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The routes of being notified need notifications, those of one's
// settings preferences, and neither the other (AP IntegrationLeftovers,
// D7-C, D14-A): a viewer whose role loses notifications is refused the
// list and the making of her subscriptions and the rules of what notifies
// her, PUT, PATCH and DELETE …/me/preferences/notify, 403 naming notifications,
// keeps her settings, and removes only a subscription of her own key, as
// a caller without notifications does (AP SubscriptionRemoval, D1-A); a
// role with notifications and without preferences is the other way round,
// its rules kept by the handler of every key, which refuses a document
// the rules cannot read and audits the write; a guest has neither. Each
// reads its rules.
func TestNotificationsRoutes(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	st := s.opts.Store
	ctx := t.Context()
	if _, err := st.AddRole(ctx, store.Role{Key: "told", Capabilities: []string{"read", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	viewer := userToken(t, st, "vera", store.RoleViewer)
	told := userToken(t, st, "toni", "told")
	guest := userToken(t, st, "gus", store.RoleGuest)
	vera, _, err := st.User(ctx, "vera")
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := st.AddToken(ctx, vera.ID, store.TokenAPI, "vera's laptop", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	subs := map[string]int64{}
	for name, token := range map[string]string{"phone": viewer, "laptop": second} {
		code, text := callAPI(t, ts, "POST", "/api/v1/me/push", token, subscription(t, "https://push.example.net/send/vera-"+name, name))
		subs[name] = subscribed(t, "vera's "+name, code, text).ID
	}
	if _, err := st.UpdateRole(ctx, store.RoleViewer, func(r *store.Role) error { r.Capabilities = []string{"read", "preferences"}; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, token string
		id          int64
		want        int
	}{{"the laptop's with the phone's key", viewer, subs["laptop"], 404}, {"the laptop's with its own", second, subs["laptop"], 200}} {
		if code, text := callAPI(t, ts, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(c.id, 10), c.token, ""); code != c.want {
			t.Errorf("vera without notifications removes %s: %d %s, want %d", c.what, code, text, c.want)
		}
	}
	for _, who := range []struct {
		name, user, token string
		holds             map[string]bool
	}{
		{"the viewer without notifications", "vera", viewer, map[string]bool{"preferences": true}},
		{"a role with notifications alone", "toni", told, map[string]bool{"notifications": true}},
		{"the guest", "gus", guest, map[string]bool{}},
	} {
		for _, r := range []struct{ method, path, body, needs string }{
			{"GET", "/api/v1/me/push", "", "notifications"},
			{"POST", "/api/v1/me/push", subscription(t, "https://push.example.net/send/"+who.user, ""), "notifications"},
			{"PUT", "/api/v1/me/preferences/notify", `{"frost": {"on": false}}`, "notifications"},
			{"PATCH", "/api/v1/me/preferences/notify", `{"frost": {"on": false}}`, "notifications"},
			{"DELETE", "/api/v1/me/preferences/notify", "", "notifications"},
			{"PUT", "/api/v1/me/preferences/ui", `{"poll": 20}`, "preferences"},
			{"PATCH", "/api/v1/me/preferences/ui", `{"poll": 30}`, "preferences"},
			{"DELETE", "/api/v1/me/preferences/ui", "", "preferences"},
		} {
			code, text := callAPI(t, ts, r.method, r.path, who.token, r.body)
			switch {
			case who.holds[r.needs] && (code < 200 || code > 201):
				t.Errorf("%s: %s %s: %d %s", who.name, r.method, r.path, code, text)
			case !who.holds[r.needs] && !isRefusal(code, text, 403, "capability_required", `{"capability":"`+r.needs+`"}`, `capability "`+r.needs+`" required`):
				t.Errorf("%s: %s %s: %d %s, want refused for %s", who.name, r.method, r.path, code, text, r.needs)
			}
		}
	}

	// Reading one's rules needs a signed-in user alone: none set, 404.
	for name, token := range map[string]string{"vera": viewer, "toni": told, "gus": guest} {
		if code, text := callAPI(t, ts, "GET", "/api/v1/me/preferences/notify", token, ""); code != 404 || answerCode(text) != "preference_unknown" {
			t.Errorf("%s reads its rules: %d %s", name, code, text)
		}
	}
	const rules = `{"frost": {"on": false}}`
	if code, text := callAPI(t, ts, "PUT", "/api/v1/me/preferences/notify", told, rules); code != 200 {
		t.Fatalf("the rules: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me/preferences/notify", told, ""); code != 200 || !jsonEqual(t, text, rules) {
		t.Errorf("the rules kept: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/me/preferences/notify", told, `{"nope": {"on": true}}`); code != 400 || answerCode(text) != "preference_value_bad" {
		t.Errorf("rules the rules cannot read: %d %s", code, text)
	}
	var sets []string
	for _, r := range auditRows(t, ts, "secret", "?limit=100") {
		if strings.HasPrefix(r.Action, "preference.") && r.Target != "preference:ui" {
			sets = append(sets, r.User+" "+r.Action+" "+r.Target+" "+r.Result)
		}
	}
	slices.Reverse(sets) // the audit lists the newest first
	want := []string{
		"vera preference.set preference:notify refused", "vera preference.change preference:notify refused", "vera preference.delete preference:notify refused",
		"toni preference.set preference:notify ok", "toni preference.change preference:notify ok", "toni preference.delete preference:notify ok",
		"gus preference.set preference:notify refused", "gus preference.change preference:notify refused", "gus preference.delete preference:notify refused",
		"toni preference.set preference:notify ok", "toni preference.set preference:notify failed",
	}
	if !slices.Equal(sets, want) {
		t.Errorf("the audit of the rules' writes:\n%s\nwant\n%s", strings.Join(sets, "\n"), strings.Join(want, "\n"))
	}
}

// jsonEqual reports whether two JSON documents hold the same value.
func jsonEqual(t *testing.T, a, b string) bool {
	t.Helper()
	var x, y any
	return json.Unmarshal([]byte(a), &x) == nil && json.Unmarshal([]byte(b), &y) == nil && mustJSON(t, x) == mustJSON(t, y)
}

// A user is told only while her role holds notifications (AP
// IntegrationLeftovers, D9-A). By Web Push a viewer's own subscription is
// sent to, then not once her role loses it, and again once it is back.
// A notification for her while she lacks it reaches nothing: no line of
// the log, not her event stream, whose first notification is the one
// after it came back, no push and no embedding app's deliverer; nor one
// while she is past her end date, as a guest is, and the next once it is
// gone reaches each (D37-A). While notifications is switched off for
// every role, nobody but the owner is told.
func TestNotificationsNeedTheCapability(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(slog.LevelInfo)
	var mu sync.Mutex
	var local []string
	opts.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := n.Values["version"].(string); ok && n.Kind == notify.KindUpdate {
			local = append(local, v)
		}
	})}
	rg := startServer(t, withOptions(opts))
	ts, s := rg.ts, rg.s
	// Her stream asks for her only when the test has it ask, so that it
	// stays open while she is past her end.
	rg.keepAliveByTest()
	st := s.opts.Store
	ctx := t.Context()
	key := userToken(t, st, "vera", store.RoleViewer)
	vera, ok, err := st.User(ctx, "vera")
	if err != nil || !ok {
		t.Fatalf("vera: %v %v", ok, err)
	}
	owner, ok, err := st.User(ctx, store.BootstrapUser)
	if err != nil || !ok {
		t.Fatalf("the owner: %v %v", ok, err)
	}
	svc := pushService(t, ts)
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", key, svc.Subscription("/send/vera", "vera's phone"))
	subscribed(t, "vera's subscription", code, text)
	code, text = callAPI(t, ts, "POST", "/api/v1/me/push", "secret", svc.Subscription("/send/owner", "the owner's phone"))
	subscribed(t, "the owner's subscription", code, text)
	stream := openStream(t, ts, key)
	viewerHolds := func(caps ...string) {
		t.Helper()
		if _, err := st.UpdateRole(ctx, store.RoleViewer, func(r *store.Role) error { r.Capabilities = caps; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	update := func(version string) {
		s.deliverNotification(vera.ID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": version}, Time: time.Now(), URL: "/"})
	}
	pushed := func() []string {
		t.Helper()
		var out []string
		for _, got := range svc.Received() {
			var n notify.Notification
			if err := json.Unmarshal(got.Message, &n); err != nil {
				t.Fatalf("the push to %s: %v", got.Path, err)
			}
			if v, ok := n.Values["version"].(string); ok && v != "v9.9.9" {
				out = append(out, got.Path+" "+v)
			}
		}
		return out
	}
	vs := func(want ...string) []string { return want }

	if got := deliveredTo(t, s, svc, vera.ID); !slices.Equal(got, vs("/send/vera")) {
		t.Errorf("delivered to vera, a viewer: %v", got)
	}
	viewerHolds("read", "preferences")
	if got := deliveredTo(t, s, svc, vera.ID); len(got) != 0 {
		t.Errorf("delivered to vera, her role without notifications: %v", got)
	}

	at := logs.Mark()
	update("v1")
	viewerHolds("read", "preferences", "notifications")
	update("v2")
	isUpdate := func(e testkit.Event) bool {
		return e.Kind == "notification" && notificationOf(e).Kind == notify.KindUpdate
	}
	ev, next := stream.Await(t, 0, "an update on vera's stream", isUpdate)
	if n := notificationOf(ev); n.Values["version"] != "v2" {
		t.Errorf("the first update on vera's stream: %+v", n)
	}
	// Both deliveries are over: the log's line is written before the
	// deliverers start, and the first one started none.
	if n := len(logs.Since(at, func(r testkit.Record) bool { return r.Msg == "notification" && r.Attrs["user"] == "vera" })); n != 1 {
		t.Errorf("the log's notification lines for vera: %d, want the one of v2", n)
	}
	testkit.Eventually(t, "v2 pushed and handed to the embedding app", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(local) == 1 && len(pushed()) == 1
	})
	if got := pushed(); !slices.Equal(got, vs("/send/vera v2")) || !slices.Equal(local, vs("v2")) {
		t.Errorf("the pushes %v and the embedding app's %v, want v2 alone", got, local)
	}
	if got := deliveredTo(t, s, svc, vera.ID); !slices.Equal(got, vs("/send/vera")) {
		t.Errorf("delivered to vera, notifications back: %v", got)
	}

	// Past her end date, v3 reaches nothing, as v1 did; v4, once the end
	// is gone, reaches each way.
	ends := func(end time.Time) {
		t.Helper()
		if _, err := st.UpdateUser(ctx, "vera", func(u *store.User) error { u.ExpiresAt = end; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	at = logs.Mark()
	ends(time.Now().Add(-time.Minute))
	update("v3")
	ends(time.Time{})
	update("v4")
	if ev, _ := stream.Await(t, next, "the next update on vera's stream", isUpdate); notificationOf(ev).Values["version"] != "v4" {
		t.Errorf("the update on vera's stream after her end: %+v", notificationOf(ev))
	}
	if n := len(logs.Since(at, func(r testkit.Record) bool { return r.Msg == "notification" && r.Attrs["user"] == "vera" })); n != 1 {
		t.Errorf("the log's notification lines for vera since her end: %d, want the one of v4", n)
	}
	testkit.Eventually(t, "v4 pushed and handed to the embedding app", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(local) == 2 && len(pushed()) == 2
	})
	if got := pushed(); !slices.Equal(got, vs("/send/vera v2", "/send/vera v4")) || !slices.Equal(local, vs("v2", "v4")) {
		t.Errorf("the pushes %v and the embedding app's %v, want v2 and v4", got, local)
	}

	if err := st.SetCapabilityDisabled(ctx, "notifications", true, 0); err != nil {
		t.Fatal(err)
	}
	if got := deliveredTo(t, s, svc, vera.ID); len(got) != 0 {
		t.Errorf("delivered to vera, notifications switched off: %v", got)
	}
	if got := deliveredTo(t, s, svc, owner.ID); !slices.Equal(got, vs("/send/owner")) {
		t.Errorf("delivered to the owner, notifications switched off: %v", got)
	}
}

// Through an integration, being told follows the chain of its calls (AP
// IntegrationLeftovers, D9-A, D13-A): a call at view holds notifications
// and subscribes for the linked user. While the integration's maximum
// holds notifications, a notification reaches that subscription and the
// integration's own, a stream through it for the linked user and its own
// stream; with the maximum narrowed to read and preferences, none of
// them: the subscription for the linked user passed over and kept, and
// the integration's own neither logged nor handed to Web Push, its user
// being told nothing (D33-A), and kept too; its list, its subscribing
// and its rules are refused, while the linked user's own subscription
// and stream are told as before; with notifications back, all of them
// again.
func TestNotificationsThroughIntegrationFollowItsChain(t *testing.T) {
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
	for _, level := range []string{LevelView, LevelControl} {
		if me := actsAs(t, s, key, haAnna, level); !slices.Contains(me.Capabilities, "notifications") {
			t.Errorf("a call at %s: %v", level, me.Capabilities)
		}
	}
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	svc := pushService(t, ts)
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", annaKey, svc.Subscription("/send/own", "anna's phone"))
	own := subscribed(t, "anna's own subscription", code, text)
	rec := sendFromWith(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/ha", "through Home Assistant"), as(haAnna, LevelView))
	through := subscribed(t, "the subscription through the integration at view", rec.Code, rec.Body.String())
	rec = sendFrom(s, "POST", "/api/v1/me/push", lan, key, svc.Subscription("/send/integration", "Home Assistant"))
	itsOwn := subscribed(t, "the integration's own subscription", rec.Code, rec.Body.String())
	maximum := func(caps string) {
		t.Helper()
		if rec := sendFrom(s, "PUT", "/api/v1/integrations/"+i.UUID, lan, "secret", `{"max_caps":`+caps+`}`); rec.Code != 200 {
			t.Fatalf("the maximum %s: %d %s", caps, rec.Code, rec.Body.String())
		}
	}
	const delivered, passed = "push delivered", "push passed over: its subscription may not be sent to now"
	// told hands an update to anna and to the integration's own user, as
	// the rules do, with event streams opened since the last change of the
	// maximum, which a stream through the integration takes when it
	// opens: anna's own, one through the integration for her and the
	// integration's own. Each stream through the integration gets it where
	// chain says, and so does each subscription made with the
	// integration's key, whose push, on a goroutine of its own, is a line
	// of the push's log; anna's own get it all along. Where chain says not,
	// the integration's own user is told nothing: no notification line,
	// written before any deliverer starts, so none of its push either.
	marks := 0
	told := func(what string, chain bool) {
		t.Helper()
		mine := openStream(t, ts, annaKey)
		bound := map[string]*testkit.Watch[testkit.Event]{
			"through the integration for anna": openStreamWith(t, ts, key, as(haAnna, LevelView)),
			"the integration's own":            openStream(t, ts, key),
		}
		at := logs.Mark()
		for _, user := range []int64{anna.ID, i.UserID} {
			s.deliverNotification(user, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v2"}, Time: time.Now(), URL: "/"})
		}
		mine.Await(t, 0, what+": the update on anna's own stream", testkit.Kind("notification"))
		// A test event after the notifications ends a check that they did
		// not come: sent to the streams at once, they would have come before.
		marks++
		mark(s.cubes["keq0000100"], marks)
		for name, w := range bound {
			if chain {
				w.Await(t, 0, what+": the update on the stream "+name, testkit.Kind("notification"))
			} else {
				w.Never(t, 0, what+": a notification on the stream "+name, testkit.Kind("notification"), w.Seen(0, testkit.Kind("test")))
			}
		}
		want := map[bool]string{true: delivered, false: passed}[chain]
		outcome := func(sub pushView) func(testkit.Record) bool {
			id := strconv.FormatInt(sub.ID, 10)
			return func(r testkit.Record) bool {
				return r.Attrs["subscription"] == id && (r.Msg == delivered || r.Msg == passed)
			}
		}
		subs := []struct {
			sub  pushView
			want string
		}{{own, delivered}, {through, want}, {itsOwn, delivered}}
		if !chain {
			subs = subs[:2] // the integration's own, below
		}
		for _, c := range subs {
			got, _ := logs.Await(t, at, what+": the outcome of the update for "+c.sub.Label, outcome(c.sub))
			if got.Msg != c.want {
				t.Errorf("%s: the update to %s: %q, want %q", what, c.sub.Label, got.Msg, c.want)
			}
		}
		if !chain {
			logs.HasNot(t, at, what+": the notification line of the integration's own user", func(r testkit.Record) bool {
				return r.Msg == "notification" && r.Attrs["user"] == i.UUID+":"
			})
			logs.HasNot(t, at, what+": the outcome of the update for "+itsOwn.Label, outcome(itsOwn))
		}
	}
	told("its maximum holding notifications", true)

	maximum(`["read","preferences"]`)
	for _, c := range []struct {
		what, method, path, body string
		headers                  map[string]string
	}{
		{"the list for anna", "GET", "/api/v1/me/push", "", as(haAnna, LevelView)},
		{"a subscription for anna", "POST", "/api/v1/me/push", svc.Subscription("/send/ha-again", ""), as(haAnna, LevelView)},
		{"anna's rules", "PUT", "/api/v1/me/preferences/notify", `{"frost": {"on": false}}`, as(haAnna, LevelView)},
		{"its own list", "GET", "/api/v1/me/push", "", nil},
	} {
		rec := sendFromWith(s, c.method, c.path, lan, key, c.body, c.headers)
		if rec.Code != 403 || errorOf(rec.Body.String()) != `capability "notifications" required` {
			t.Errorf("%s: %d %s", c.what, rec.Code, rec.Body.String())
		}
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me/push", annaKey, ""); code != 200 {
		t.Errorf("anna's own list: %d %s", code, text)
	}
	told("its maximum without notifications", false)

	maximum(`["read","preferences","notifications"]`)
	told("notifications back in its maximum", true)
	if subs, err := st.PushSubscriptions(ctx, 0); err != nil || len(subs) != 3 {
		t.Errorf("the subscriptions: %+v %v", subs, err)
	}
}

// An event stream through an integration takes what its chain holds
// again at each keep-alive, not only as it opens (AP IntegrationLeftovers,
// D19-A, D35-A): with streams open all along, one through the integration
// for the linked user at view, the integration's own and the linked
// user's own, an update reaches all three; once the maximum is narrowed
// to read and preferences and each stream has had its keep-alive, all
// three stay, and the next update reaches neither stream through the
// integration while the linked user's own gets it; with notifications
// back and a keep-alive, all three again.
func TestStreamThroughIntegrationTakesItsChainAtAKeepAlive(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	r.keepAliveByTest()
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, s, key, i)
	_, annaKey, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	mine := openStream(t, ts, annaKey)
	bound := map[string]eventStream{
		"through the integration for anna": openStreamWith(t, ts, key, as(haAnna, LevelView)),
		"the integration's own":            openStream(t, ts, key),
	}
	all := []eventStream{mine, bound["through the integration for anna"], bound["the integration's own"]}
	maximum := func(caps string) {
		t.Helper()
		if rec := sendFrom(s, "PUT", "/api/v1/integrations/"+i.UUID, lan, "secret", `{"max_caps":`+caps+`}`); rec.Code != 200 {
			t.Fatalf("the maximum %s: %d %s", caps, rec.Code, rec.Body.String())
		}
	}
	// told hands an update to anna and to the integration's own user, as
	// the rules do: anna's own stream gets it, and each stream through the
	// integration where chain says. A test event after the notifications
	// ends a check that they did not come: sent to the streams at once,
	// they would have come before.
	marks := 0
	told := func(what string, chain bool) {
		t.Helper()
		at := map[eventStream]testkit.Cursor{}
		for _, w := range all {
			at[w] = w.Mark()
		}
		for _, user := range []int64{anna.ID, i.UserID} {
			s.deliverNotification(user, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v2"}, Time: time.Now(), URL: "/"})
		}
		mine.Await(t, at[mine], what+": the update on anna's own stream", testkit.Kind("notification"))
		marks++
		mark(s.cubes["keq0000100"], marks)
		for name, w := range bound {
			if chain {
				w.Await(t, at[w], what+": the update on the stream "+name, testkit.Kind("notification"))
			} else {
				w.Never(t, at[w], what+": a notification on the stream "+name, testkit.Kind("notification"), w.Seen(at[w], testkit.Kind("test")))
			}
		}
	}
	told("its maximum holding notifications", true)

	maximum(`["read","preferences"]`)
	r.keepAlive("the maximum narrowed to read and preferences", all, nil)
	told("its maximum without notifications, after a keep-alive", false)

	maximum(`["read","preferences","notifications"]`)
	r.keepAlive("notifications back in the maximum", all, nil)
	told("notifications back, after a keep-alive", true)
}

// A notification for an integration's own user, or for the user of one
// of its identities linked to nobody, is logged and handed to an app that
// embeds the server only where a call of that user would be told it but
// for its key and its level (AP IntegrationLeftovers, D33-A, D36-A):
// while everything holds, both are; neither while the integration is
// disabled or its maximum lacks notifications or read, which its event
// stream and its push need (admittedNow), nor while the integration's
// own user, the holder of its key, is disabled, past its end, of a
// disabled role or of a role without notifications, as a call of either
// then would not be; the identity's user alone not while it is so
// itself; each undone, both again. server_backup_failed never, the role
// integration holding no backup.retry.
func TestNotificationsToAnIntegrationsUserFollowItsChain(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(slog.LevelInfo)
	var mu sync.Mutex
	local := map[int64][]string{} // what the embedding app took, by user: the kind and the version
	opts.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
		mu.Lock()
		defer mu.Unlock()
		v, _ := n.Values["version"].(string)
		local[user] = append(local[user], strings.TrimSpace(n.Kind+" "+v))
	})}
	s := startServer(t, withOptions(opts)).s
	st := s.opts.Store
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	actsAs(t, s, key, haBruno, LevelControl)
	own, ok, err := st.UserByID(ctx, i.UserID)
	if err != nil || !ok {
		t.Fatalf("the integration's own user: %v %v", ok, err)
	}
	bruno, ok, err := st.User(ctx, i.UUID+":"+haBruno)
	if err != nil || !ok {
		t.Fatalf("the integration's unlinked user: %v %v", ok, err)
	}

	// told hands each of the two an update of a version of its own and a
	// server_backup_failed, as the rules do, and checks whom the log
	// names, its line written before any deliverer starts, and what the
	// embedding app takes, waited for where it is told.
	versions := 0
	type toldTo struct {
		u    store.User
		want bool
	}
	told := func(what string, toOwn, toBruno bool) {
		t.Helper()
		versions++
		v := "v" + strconv.Itoa(versions)
		at := logs.Mark()
		for _, u := range []store.User{own, bruno} {
			s.deliverNotification(u.ID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": v}, Time: time.Now(), URL: "/"})
			s.deliverNotification(u.ID, notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": "make"}, Time: time.Now(), URL: "/"})
		}
		took := func(u store.User, kind string) bool {
			mu.Lock()
			defer mu.Unlock()
			return slices.Contains(local[u.ID], kind)
		}
		users := []toldTo{{own, toOwn}, {bruno, toBruno}}
		for _, c := range users {
			var kinds []string
			for _, r := range logs.Since(at, func(r testkit.Record) bool { return r.Msg == "notification" && r.Attrs["user"] == c.u.Name }) {
				kinds = append(kinds, r.Attrs["kind"])
			}
			if want := map[bool][]string{true: {notify.KindUpdate}}[c.want]; !slices.Equal(kinds, want) {
				t.Errorf("%s: the log's notification lines for %s: %v, want %v", what, c.u.Name, kinds, want)
			}
			if c.want {
				testkit.Eventually(t, what+": the update handed to the embedding app for "+c.u.Name, func() bool { return took(c.u, notify.KindUpdate+" "+v) })
			}
		}
		for _, c := range users {
			if got := took(c.u, notify.KindUpdate+" "+v); got != c.want {
				t.Errorf("%s: the update handed to the embedding app for %s: %v, want %v", what, c.u.Name, got, c.want)
			}
			if took(c.u, notify.KindServerBackupFailed) {
				t.Errorf("%s: server_backup_failed handed to the embedding app for %s", what, c.u.Name)
			}
		}
	}
	put := func(path, body string) {
		t.Helper()
		if rec := sendFrom(s, "PUT", path, lan, "secret", body); rec.Code != 200 {
			t.Fatalf("PUT %s %s: %d %s", path, body, rec.Code, rec.Body.String())
		}
	}
	change := func(u store.User, f func(*store.User)) {
		t.Helper()
		if _, err := st.UpdateUser(ctx, u.Name, func(v *store.User) error { f(v); return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	viewer := func(caps ...string) {
		t.Helper()
		if _, err := st.UpdateRole(ctx, store.RoleViewer, func(r *store.Role) error { r.Capabilities = caps; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	// state puts u in the state how names, or with on false takes it back:
	// of a role, as a viewer while the role viewer is so, and of its own
	// role again after.
	state := func(u store.User, how string, on bool) {
		t.Helper()
		role := u.Role
		if on {
			role = store.RoleViewer
		}
		switch how {
		case "disabled":
			change(u, func(v *store.User) { v.Disabled = on })
		case "past its end":
			end := time.Time{}
			if on {
				end = time.Now().Add(-time.Minute)
			}
			change(u, func(v *store.User) { v.ExpiresAt = end })
		case "of a disabled role":
			change(u, func(v *store.User) { v.Role = role })
			if err := st.SetRoleDisabled(ctx, store.RoleViewer, on, 0); err != nil {
				t.Fatal(err)
			}
		case "of a role without notifications":
			change(u, func(v *store.User) { v.Role = role })
			if on {
				viewer("read", "preferences")
			} else {
				viewer("read", "preferences", "notifications")
			}
		}
	}

	told("everything holding", true, true)
	for _, c := range []struct{ what, do, undo string }{
		{"the integration disabled", `{"state":"disabled"}`, `{"state":"active"}`},
		{"its maximum without notifications", `{"max_caps":["read","preferences"]}`, `{"max_caps":["read","preferences","notifications"]}`},
		{"its maximum without read", `{"max_caps":["notifications"]}`, `{"max_caps":["read","preferences","notifications"]}`},
	} {
		put("/api/v1/integrations/"+i.UUID, c.do)
		told(c.what, false, false)
		put("/api/v1/integrations/"+i.UUID, c.undo)
		told(c.what+", undone", true, true)
	}
	for _, how := range []string{"disabled", "past its end", "of a disabled role", "of a role without notifications"} {
		// The holder of the key: no call of either user then.
		state(own, how, true)
		told("its own user "+how, false, false)
		state(own, how, false)
		told("its own user "+how+", undone", true, true)
		state(bruno, how, true)
		told("the identity's user "+how, true, false)
		state(bruno, how, false)
		told("the identity's user "+how+", undone", true, true)
	}
}

// A stream that resumes is replayed a notification of the ring only
// where its user is still told it, as a delivery asks (AP
// IntegrationLeftovers, D9-A): a viewer's page that reconnects after her
// role lost notifications gets none of those published before, the
// ring's other events still; once the capability is back, them again.
// A kind only the holders of a capability get, server_backup_failed, is
// replayed only while she holds that one too: not once her role lost
// backup.retry alone, again once it is back.
func TestNotificationReplayedWhileTold(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	key := userToken(t, st, "vera", store.RoleViewer)
	vera, ok, err := st.User(ctx, "vera")
	if err != nil || !ok {
		t.Fatalf("vera: %v %v", ok, err)
	}
	rt := s.cubes["keq0000100"]
	head := func() string {
		rt.subsMu.Lock()
		defer rt.subsMu.Unlock()
		return rt.streamID(rt.seq)
	}
	from := head()
	s.deliverNotification(vera.ID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v2"}, Time: time.Now(), URL: "/"})
	mark(rt, 1)
	viewerHolds := func(caps ...string) {
		t.Helper()
		if _, err := st.UpdateRole(ctx, store.RoleViewer, func(r *store.Role) error { r.Capabilities = caps; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	resumed := func(from string) *testkit.Watch[testkit.Event] {
		t.Helper()
		return openStreamAt(t, ts, "?last_event_id="+from, key, nil)
	}

	viewerHolds("read", "preferences")
	// The ring's events come in their order, before anything new: the
	// test event after the notification ends the check.
	w := resumed(from)
	w.Never(t, 0, "the notification replayed without notifications", testkit.Kind("notification"), w.Seen(0, testkit.Kind("test")))

	viewerHolds("read", "preferences", "notifications")
	w = resumed(from)
	ev, after := w.Await(t, 0, "the notification replayed with notifications", testkit.Kind("notification"))
	if n := notificationOf(ev); n.Kind != notify.KindUpdate || n.Values["version"] != "v2" {
		t.Errorf("the notification replayed: %+v", n)
	}
	w.Await(t, after, "the test event after it", testkit.Kind("test"))

	viewerHolds("read", "preferences", "notifications", "backup.retry")
	from = head()
	s.deliverNotification(vera.ID, notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": "make"}, Time: time.Now(), URL: "/"})
	mark(rt, 2)
	viewerHolds("read", "preferences", "notifications")
	w = resumed(from)
	w.Never(t, 0, "server_backup_failed replayed without backup.retry", testkit.Kind("notification"), w.Seen(0, testkit.Kind("test")))

	viewerHolds("read", "preferences", "notifications", "backup.retry")
	w = resumed(from)
	ev, after = w.Await(t, 0, "server_backup_failed replayed with backup.retry", testkit.Kind("notification"))
	if n := notificationOf(ev); n.Kind != notify.KindServerBackupFailed {
		t.Errorf("the notification replayed: %+v", n)
	}
	w.Await(t, after, "the test event after it", testkit.Kind("test"))
}

// The check of a notification's user fails closed: a store it cannot
// read tells nobody and says so in one Error line of the push's log,
// where the user cannot be read, where her role's capabilities cannot,
// and for an integration's own user where its integration cannot (D33-A);
// a delivery the server's stop cuts off tells nobody and says nothing
// (AP IntegrationLeftovers, D9-A).
func TestNotifiableFailsClosed(t *testing.T) {
	t.Parallel()
	logger, logs := testkit.LogWatch(nil)
	st := storekit.Open(t, "")
	// As New makes it: the server's own lines are source server.
	s := &Server{opts: Options{Store: st, Logger: logger}, log: logger.With("source", "server")}
	vera, err := st.AddUser(t.Context(), store.User{Name: "vera", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	i, _ := registerHA(t, st, []string{"read", "preferences", "notifications"})
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if s.notifiable(stopped, vera.ID, notify.KindUpdate) {
		t.Error("told by a delivery cut off")
	}
	if !s.notifiable(t.Context(), i.UserID, notify.KindUpdate) {
		t.Fatal("the integration's own user not told while its chain holds")
	}
	// The integration's own user reads, its integration does not.
	raw := storekit.Raw(t, st)
	if _, err := raw.ExecContext(t.Context(), `ALTER TABLE integrations RENAME TO integrations_away`); err != nil {
		t.Fatal(err)
	}
	if s.notifiable(t.Context(), i.UserID, notify.KindUpdate) {
		t.Error("the integration's own user told by a store whose integrations cannot be read")
	}
	if _, err := raw.ExecContext(t.Context(), `ALTER TABLE integrations_away RENAME TO integrations`); err != nil {
		t.Fatal(err)
	}
	// The user reads, her role's capabilities do not.
	if _, err := raw.ExecContext(t.Context(), `DROP TABLE role_capabilities`); err != nil {
		t.Fatal(err)
	}
	if s.notifiable(t.Context(), vera.ID, notify.KindUpdate) {
		t.Error("told by a store whose capabilities cannot be read")
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if s.notifiable(t.Context(), vera.ID, notify.KindUpdate) {
		t.Error("told by a store that cannot be read")
	}
	lines := logs.Since(0, testkit.MsgAt(slog.LevelError, "push: the user of a notification not read; nobody is told"))
	if len(lines) != 3 {
		t.Fatalf("the Error lines: %+v, want one for each failed read", lines)
	}
	for n, l := range lines {
		id := strconv.FormatInt(vera.ID, 10)
		if n == 0 {
			id = strconv.FormatInt(i.UserID, 10)
		}
		if l.Attrs["source"] != "push" || l.Attrs["user"] != id || l.Attrs["kind"] != notify.KindUpdate {
			t.Errorf("Error line %d: %+v", n+1, l)
		}
	}
	if err := lines[0].Attrs["error"]; err == "" || !strings.Contains(err, "integrations") {
		t.Errorf("the first line's error, of the integration's read: %q", err)
	}
	if err := lines[1].Attrs["error"]; err == "" || !strings.Contains(err, "role_capabilities") {
		t.Errorf("the second line's error, of the capabilities' read: %q", err)
	}
}
