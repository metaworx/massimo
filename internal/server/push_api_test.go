// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/push/pushtest"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// loopbackOnly is the tests' Web Push client: it reaches the loopback
// alone, so that a subscription's endpoint in a test, such as
// push.example.net, never reaches the network.
var loopbackOnly = &http.Client{
	Timeout: testkit.Scale(5 * time.Second),
	Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if ip, perr := netip.ParseAddr(host); err != nil || perr != nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("the tests reach no network: %s", addr)
		}
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// subscription is a browser's PushSubscription.toJSON() for endpoint,
// with keys of its own.
func subscription(t *testing.T, endpoint, label string) string {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	return fmt.Sprintf(`{"endpoint": %q, "expirationTime": null, "keys": {"p256dh": %q, "auth": %q}, "label": %q}`,
		endpoint, base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(auth), label)
}

// pushService is a push service on the loopback that takes the messages
// the server's VAPID key signs, the key read from GET /api/v1/push/vapid
// with the owner's key of storeOptions, secret.
func pushService(t *testing.T, ts *httptest.Server) *pushtest.Service {
	t.Helper()
	_, text := callAPI(t, ts, "GET", "/api/v1/push/vapid", "secret", "")
	var vapid struct{ Key string }
	json.Unmarshal([]byte(text), &vapid)
	kb, _ := base64.RawURLEncoding.DecodeString(vapid.Key)
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), kb)
	if err != nil {
		t.Fatalf("the VAPID key %q: %v", vapid.Key, err)
	}
	return pushtest.New(t, pub)
}

// The VAPID key is made at its first use and kept sealed in the store:
// the same for the next server over it, not among the settings the API
// shows, and made anew where it no longer opens.
func TestVAPIDKey(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	ts := startServer(t, withOptions(opts)).ts
	code, text := callAPI(t, ts, "GET", "/api/v1/push/vapid", "secret", "")
	var v struct {
		Key string `json:"key"`
	}
	json.Unmarshal([]byte(text), &v)
	raw, err := base64.RawURLEncoding.DecodeString(v.Key)
	if code != 200 || err != nil {
		t.Fatalf("vapid: %d %s %v", code, text, err)
	}
	if _, err := ecdh.P256().NewPublicKey(raw); err != nil {
		t.Fatalf("not a P-256 key: %v", err)
	}
	kept, ok, _ := opts.Store.Setting(t.Context(), store.VAPIDKey)
	if !ok || !strings.HasPrefix(string(kept), `"v2:`) || strings.Contains(string(kept), "private") {
		t.Fatalf("not kept sealed in the store: %s", kept)
	}
	again := startServer(t, withOptions(opts)).ts
	if _, text := callAPI(t, again, "GET", "/api/v1/push/vapid", "secret", ""); !strings.Contains(text, v.Key) {
		t.Fatalf("another key for the next server: %s", text)
	}
	if _, text := callAPI(t, ts, "GET", "/api/v1/settings", "secret", ""); strings.Contains(text, "vapid") {
		t.Fatalf("the settings show the key: %s", text)
	}
	// one that no longer opens is made anew (AP SealedSecrets v1.0, D36-A)
	opts.Store.SetSetting(t.Context(), store.VAPIDKey, "v2:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	lost := startServer(t, withOptions(opts)).ts
	if code, text := callAPI(t, lost, "GET", "/api/v1/push/vapid", "secret", ""); code != 200 || strings.Contains(text, v.Key) {
		t.Fatalf("a lost key: %d %s", code, text)
	}
	legacy := startServer(t, withOptions(Options{Token: "secret"})).ts
	if code, _ := callAPI(t, legacy, "GET", "/api/v1/push/vapid", "secret", ""); code != 503 {
		t.Fatalf("without a store: %d", code)
	}
}

// A subscription is the caller's, made with the caller's session or
// key: listed without its keys, the same endpoint again updating it,
// removed by its owner only; the audit has both, and no command.
func TestPushSubscriptionRoutes(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	st := s.opts.Store
	const owner = "secret"
	body := subscription(t, "https://push.example.net/send/a", "Firefox on the phone")
	code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, body)
	var v pushView
	json.Unmarshal([]byte(text), &v)
	if code != 201 || v.ID == 0 || v.Endpoint != "https://push.example.net/send/a" || v.Label != "Firefox on the phone" || !v.Current || v.Failures != 0 || v.LastOKAt != nil || strings.Contains(text, "p256dh") {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "POST", "/api/v1/me/push", owner, subscription(t, "https://push.example.net/send/a", ""))
	var again pushView
	json.Unmarshal([]byte(text), &again)
	if code != 200 || again.ID != v.ID || !strings.HasPrefix(again.Label, "Go-http-client") {
		t.Fatalf("the same endpoint again: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/me/push", owner, "")
	var list []pushView
	json.Unmarshal([]byte(text), &list)
	if code != 200 || len(list) != 1 || list[0].ID != v.ID || !list[0].Current {
		t.Fatalf("list: %d %s", code, text)
	}

	op := userToken(t, st, "op", store.RoleOperator)
	if code, text := callAPI(t, ts, "GET", "/api/v1/me/push", op, ""); code != 200 || strings.TrimSpace(text) != "[]" {
		t.Fatalf("another user's list: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(v.ID, 10), op, ""); code != 404 {
		t.Fatalf("another user removed it: %d", code)
	}
	for _, role := range []string{store.RoleGuest} {
		tok := userToken(t, st, "u-"+role, role)
		if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", tok, subscription(t, "https://push.example.net/send/"+role, "")); !isRefusal(code, text, 403, "capability_required", `{"capability":"notifications"}`, `capability "notifications" required`) {
			t.Errorf("%s subscribed: %d %s", role, code, text)
		}
		// Not its own: 404, as another user's (AP SubscriptionRemoval, D3-A).
		if code, text := callAPI(t, ts, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(v.ID, 10), tok, ""); code != 404 || errorOf(text) != "no subscription "+strconv.FormatInt(v.ID, 10)+" of yours" {
			t.Errorf("%s unsubscribed: %d %s", role, code, text)
		}
	}
	for _, bad := range []string{
		`{`,
		subscription(t, "ftp://push.example.net/a", ""),
		subscription(t, "https:///a", ""),
		`{"endpoint": "https://push.example.net/b", "keys": {"p256dh": "AQID", "auth": "AAAAAAAAAAAAAAAAAAAAAA"}}`,
		strings.Replace(subscription(t, "https://push.example.net/c", ""), `"auth": "`, `"auth": "AA`, 1),
		`{"endpoint": "https://push.example.net/d", "keys": {"p256dh": "` + base64.RawURLEncoding.EncodeToString(append([]byte{4}, make([]byte, 64)...)) + `", "auth": "AAAAAAAAAAAAAAAAAAAAAA"}}`,
	} {
		if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", owner, bad); code != 400 {
			t.Errorf("%s: %d %s", bad, code, text)
		}
	}
	if code, text := callAPI(t, ts, "DELETE", "/api/v1/me/push/"+strconv.FormatInt(v.ID, 10), owner, ""); code != 200 || !strings.Contains(text, `"ok": true`) {
		t.Fatalf("unsubscribe: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "DELETE", "/api/v1/me/push/x", owner, ""); code != 400 {
		t.Fatalf("a bad id: %d", code)
	}
	if _, text := callAPI(t, ts, "GET", "/api/v1/me/push", owner, ""); strings.TrimSpace(text) != "[]" {
		t.Fatalf("after the removal: %s", text)
	}
	// Every row names the subscription its path or its answer names, a
	// refused or failed one too; a subscription that was not made, none.
	seen := map[string]int{}
	for _, r := range auditRows(t, ts, owner, "?limit=100") {
		if !strings.HasPrefix(r.Action, "push.") {
			continue
		}
		seen[r.Action+" "+r.Result]++
		if r.CommandID != 0 {
			t.Errorf("a command of %s: %d", r.Action, r.CommandID)
		}
		want := "push:" + strconv.FormatInt(v.ID, 10)
		switch {
		case r.Action == "push.unsubscribe" && strings.Contains(string(r.Detail), `/api/v1/me/push/x"`):
			want = "push:x"
		case r.Action == "push.subscribe" && r.Result != store.ResultOK:
			want = ""
		}
		if r.Target != want {
			t.Errorf("%s %s: target %q, want %q", r.Action, r.Result, r.Target, want)
		}
	}
	if seen["push.subscribe ok"] != 2 || seen["push.unsubscribe ok"] != 1 || seen["push.unsubscribe refused"] != 0 || seen["push.unsubscribe failed"] != 3 {
		t.Errorf("audit rows: %v", seen)
	}
}

// Neither the audit nor the log keeps what a subscription's sender needs,
// its endpoint and its keys, whether the subscription was made, its names
// spelt in other letter case, or refused, its keys in each other's place.
func TestPushSubscriptionSecretsAreKeptNowhere(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := rg.ts, rg.s.opts.Store
	svc := pushService(t, ts)
	p256dh, auth := svc.Keys()
	body := svc.Subscription("/send/capability", "phone")
	spelt := strings.NewReplacer(`"endpoint"`, `"EndPoint"`, `"keys"`, `"Keys"`, `"auth"`, `"Auth"`, `"p256dh"`, `"P256DH"`).Replace(body)
	swapped := strings.NewReplacer(auth, p256dh, p256dh, auth).Replace(body)
	for want, sent := range map[int]string{201: body, 400: swapped} {
		if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", "secret", sent); code != want {
			t.Fatalf("want %d: %d %s", want, code, text)
		}
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", "secret", spelt); code != 200 {
		t.Fatalf("in other letter case: %d %s", code, text)
	}
	var audit string
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, audit = callAPI(t, ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(audit, `"/api/v1/me/push"`) >= 3
	})
	if err := st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, log := callAPI(t, ts, "GET", "/api/v1/log?limit=200", "secret", "")
	for what, secret := range map[string]string{"the endpoint": "/send/capability", "keys.auth": auth, "keys.p256dh": p256dh} {
		for where, text := range map[string]string{"the audit": audit, "the log": log} {
			if strings.Contains(text, secret) {
				t.Errorf("%s is in %s", what, where)
			}
		}
	}
}

// Without a signed-in user the routes answer 409, without a store 503.
func TestPushWithoutUser(t *testing.T) {
	t.Parallel()
	open := startServer(t, withOptions(storeOptions(t, t.TempDir(), ""))).ts
	for _, m := range []string{"GET", "POST"} {
		if code, text := callAPI(t, open, m, "/api/v1/me/push", "", subscription(t, "https://push.example.net/a", "")); code != 409 || !strings.Contains(text, "no user signed in") {
			t.Errorf("open server %s: %d %s", m, code, text)
		}
	}
	legacy := startServer(t, withOptions(Options{Token: "secret"})).ts
	if code, _ := callAPI(t, legacy, "GET", "/api/v1/me/push", "secret", ""); code != 503 {
		t.Fatalf("no store: %d", code)
	}
}

// The notify preference is read as the rules read it: a document they
// cannot is refused.
func TestNotifyPreferenceChecked(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).ts
	for _, bad := range []string{`{"window_open": {"on": true, "after_min": 0}}`, `{"sunshine": {"on": true}}`, `[]`} {
		if code, text := callAPI(t, ts, "PUT", "/api/v1/me/preferences/notify", "secret", bad); code != 400 {
			t.Errorf("%s: %d %s", bad, code, text)
		}
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/me/preferences/notify", "secret", `{"window_open": {"on": true, "after_min": 15}}`); code != 200 {
		t.Fatalf("a good one: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/me/preferences/ui", "secret", `{"after_min": 0}`); code != 200 {
		t.Fatal("another key is not the rules'")
	}
}

// A device of the fake Cube that reports an error is told to the user
// with a subscription, through the server's events and the rules; a
// user without one is told nothing. (A battery is told only once its
// level changes, after minutes: internal/notify's and battery_test.go's
// tests have it.)
func TestNotificationFromTheCube(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(nil)
	opts.PollInterval = 100 * time.Millisecond
	rg := startServer(t, withOptions(opts))
	fc, ts, s := rg.fc, rg.ts, rg.s
	userToken(t, s.opts.Store, "op", store.RoleOperator)
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", "secret", subscription(t, "https://push.example.net/send/a", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	testkit.Eventually(t, "the cube", func() bool {
		var c cubeView
		return getJSON(t, ts, "secret", "/api/v1/cubes/KEQ0000100", &c) == 200 && c.Connected
	})
	// 0a010d reports manual, 21 °C, valve 30 %; then an error.
	greeting := recorded(t)
	l := greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(l.Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	at := logs.Mark()
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logs.Await(t, at, "the first state", func(r testkit.Record) bool { return r.Attrs["device"] == "0a010d" })
	raw[5] |= 0x08
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logs.Await(t, at, "the notification", testkit.Msg("notification", "kind", "device_error", "cube", "KEQ0000100", "device", "0a010d"))
	if got := logs.Since(0, testkit.Msg("notification")); len(got) != 1 {
		t.Fatalf("%d notifications, want the subscriber's one: %v", len(got), got)
	}
}

// notificationOf reads the notification a stream's notification event
// carries.
func notificationOf(ev testkit.Event) notify.Notification {
	var e struct {
		Notification notify.Notification `json:"notification"`
	}
	json.Unmarshal([]byte(ev.Data), &e)
	return e.Notification
}

// A notification reaches its user by Web Push, encrypted for the
// subscription and signed with the server's VAPID key, on the user's
// own event stream and no one else's, and through the deliverers an app
// embedding the server gives.
func TestNotificationDelivered(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(nil)
	opts.PollInterval = 100 * time.Millisecond
	var mu sync.Mutex
	var local []string
	opts.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
		mu.Lock()
		defer mu.Unlock()
		local = append(local, fmt.Sprintf("%d %s %s", user, n.Kind, n.Device))
	})}
	rg := startServer(t, withOptions(opts))
	fc, ts, s := rg.fc, rg.ts, rg.s
	st := s.opts.Store
	op := userToken(t, st, "op", store.RoleOperator)
	svc := pushService(t, ts)
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", "secret", svc.Subscription("/send/owner", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	testkit.Eventually(t, "the cube", func() bool {
		var c cubeView
		return getJSON(t, ts, "secret", "/api/v1/cubes/KEQ0000100", &c) == 200 && c.Connected
	})
	mine, theirs := openStream(t, ts, "secret"), openStream(t, ts, op)
	// 0a010d reports manual, 21 °C, valve 30 %; then a communication
	// error, a setpoint's radiogram (0x40) having failed.
	greeting := recorded(t)
	l := greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(l.Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	at := logs.Mark()
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logs.Await(t, at, "the first state", func(r testkit.Record) bool { return r.Attrs["device"] == "0a010d" })
	raw[4], raw[5] = byte(cube.RadiogramControlMode), raw[5]|0x08
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})

	ev, _ := mine.Await(t, 0, "a notification on the user's stream", testkit.Kind("notification"), testkit.For(10*time.Second))
	if n := notificationOf(ev); n.Kind != notify.KindDeviceError || n.Cube != "KEQ0000100" || n.Device != "0a010d" {
		t.Fatalf("the stream's notification: %+v", n)
	}
	testkit.Eventually(t, "the push", func() bool { return len(svc.Received()) == 1 })
	got := svc.Received()[0]
	var n notify.Notification
	if got.Err != nil || json.Unmarshal(got.Message, &n) != nil || n.Kind != notify.KindDeviceError || n.Device != "0a010d" || got.Path != "/send/owner" {
		t.Fatalf("the push: %+v %s", got, got.Message)
	}
	// It names the flag and the radiogram that failed (D180-B).
	if v, _ := json.Marshal(n.Values); string(v) != `{"error":true,"failed_radiogram":{"code":64,"name":"ControlMode"},"link_error":false}` {
		t.Fatalf("the push's values: %s", v)
	}
	if h := got.Header; h.Get("TTL") != "86400" || h.Get("Urgency") != "normal" || h.Get("Topic") != "device_error-0a010d" {
		t.Fatalf("the push's headers: %v", h)
	}
	testkit.Eventually(t, "the local deliverer", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(local) == 1
	})
	if !strings.HasSuffix(local[0], " device_error 0a010d") || strings.HasPrefix(local[0], "0 ") {
		t.Fatalf("the local deliverer: %v", local)
	}
	testkit.Eventually(t, "the delivery noted", func() bool {
		_, text := callAPI(t, ts, "GET", "/api/v1/me/push", "secret", "")
		var list []pushView
		json.Unmarshal([]byte(text), &list)
		return len(list) == 1 && list[0].LastOKAt != nil && list[0].Failures == 0
	})
	// A test event after the notification ends the check: the
	// notification, sent to the streams at once, would have come before.
	mark(s.cubes["keq0000100"], 1)
	theirs.Never(t, 0, "a notification on another user's stream", testkit.Kind("notification"), theirs.Seen(0, testkit.Kind("test")))
}

// Every Cube's stream of a user carries each of the user's notifications,
// of that Cube, of another and of none, once (AP UiCleanup, Block 4), so
// that an open page hears of a Cube it is not showing; no stream of
// another user does, nor one through an integration whose chain lacks
// notifications.
func TestNotificationOnEveryCubesStream(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), alsoCube(secondCube))
	ts, s := r.ts, r.s
	st := s.opts.Store
	i, key := registerHA(t, st, []string{"read", "preferences"})
	anna := linkedToAnna(t, s, key, i)
	_, annaKey, err := st.AddToken(t.Context(), anna.ID, store.TokenAPI, "anna's phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	vera := userToken(t, st, "vera", store.RoleViewer)
	cubes := []string{"KEQ0000100", secondCube.Serial}
	var mine, others []eventStream
	for _, sn := range cubes {
		mine = append(mine, openCubeStream(t, ts, sn, "", annaKey, nil))
		others = append(others, openCubeStream(t, ts, sn, "", vera, nil), openCubeStream(t, ts, sn, "", key, as(haAnna, LevelView)))
	}
	for _, n := range []notify.Notification{
		{Kind: notify.KindWindowOpen, Cube: cubes[0], Device: "0a0101", Time: time.Now(), URL: "/"},
		{Kind: notify.KindWindowOpen, Cube: cubes[1], Device: "0a0102", Time: time.Now(), URL: "/"},
		{Kind: notify.KindUpdate, Values: map[string]any{"version": "v2"}, Time: time.Now(), URL: "/"},
	} {
		s.deliverNotification(anna.ID, n)
	}
	// A test event on each Cube's stream ends the check: the notifications,
	// sent to the streams at once, would have come before.
	for _, sn := range cubes {
		mark(runtimeOf(t, s, sn), 1)
	}
	for j, w := range mine {
		w.Await(t, 0, "the end on anna's stream of "+cubes[j], testkit.Kind("test"))
		var got []string
		for _, ev := range w.Since(0, testkit.Kind("notification")) {
			got = append(got, notificationOf(ev).Cube) // none for the update
		}
		if want := []string{cubes[0], cubes[1], ""}; !slices.Equal(got, want) {
			t.Errorf("anna's stream of %s: the notifications of %q, want %q", cubes[j], got, want)
		}
	}
	for _, w := range others {
		w.Never(t, 0, "a notification on a stream that gets none", testkit.Kind("notification"), w.Seen(0, testkit.Kind("test")))
	}
}

// A subscription its push service knows no more is removed at the
// first notification.
func TestNotificationRemovesGoneSubscription(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(nil)
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	svc := pushtest.New(t, nil, http.StatusGone)
	if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", "secret", svc.Subscription("/send/gone", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	subs, err := s.opts.Store.PushSubscriptions(t.Context(), 0)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	s.webPush.Deliver(t.Context(), subs[0].UserID, notify.Notification{Kind: notify.KindUpdate, Values: map[string]any{"version": "v9.9.9"}, Time: time.Now(), URL: "/"})
	if got := svc.Received(); len(got) != 1 || got[0].Err != nil {
		t.Fatalf("the push: %+v", got)
	}
	if _, text := callAPI(t, ts, "GET", "/api/v1/me/push", "secret", ""); strings.TrimSpace(text) != "[]" {
		t.Fatalf("the subscription stayed: %s", text)
	}
	logs.Has(t, 0, "the subscription's removal", testkit.Msg("push subscription removed: its push service knows it no more"))
}
