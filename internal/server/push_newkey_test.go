// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// After a new key the first start sends each browser one last
// notification with the old push key and forgets that key; a browser of
// the user's finds its renewal by the digest of its address, with its
// label, until it has subscribed again (the owner's decision of
// 2026-12-16, D48-A).
func TestPushAfterNewKey(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dir := t.TempDir()
	opts := storeOptions(t, dir, "secret")
	r := startServer(t, withOptions(opts))
	// a push service that takes only what the key before the new one signs
	svc := pushService(t, r.ts)
	_, text := callAPI(t, r.ts, "GET", "/api/v1/push/vapid", "secret", "")
	old := text
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", "secret", svc.Subscription("/send/desk", "desk")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	r.stop()
	opts.Store.Close()

	alone, err := store.OpenAlone(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(ctx); err != nil {
		t.Fatal(err)
	}
	alone.Close()

	opts = storeOptions(t, dir, "secret")
	r = startServer(t, withOptions(opts))
	testkit.Eventually(t, "the last notification", func() bool { return len(svc.Received()) == 1 })
	got := svc.Received()[0]
	var n struct{ Kind, URL string }
	if got.Err != nil || json.Unmarshal(got.Message, &n) != nil || n.Kind != "push_renew" || n.URL != "" || got.Path != "/send/desk" {
		t.Fatalf("the last notification: %v %s %s", got.Err, got.Path, got.Message)
	}
	if _, ok, err := opts.Store.Setting(ctx, store.RetiredPushKey); err != nil || ok {
		t.Errorf("the old push key is kept: %v %v", ok, err)
	}
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/push/vapid", "secret", ""); text == old {
		t.Error("the push key did not change")
	}
	id := store.PushRenewalID(svc.URL + "/send/desk")
	code, text := callAPI(t, r.ts, "GET", "/api/v1/me/push/renewals", "secret", "")
	if code != 200 || !strings.Contains(text, id) || !strings.Contains(text, `"desk"`) || strings.Contains(text, svc.URL) {
		t.Fatalf("renewals: %d %s", code, text)
	}
	// subscribed again in its place
	fresh := pushService(t, r.ts)
	body := strings.TrimSuffix(fresh.Subscription("/send/again", "desk"), "}") + `,"replaces":"` + id + `"}`
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", "secret", body); code != 201 {
		t.Fatalf("subscribe again: %d %s", code, text)
	}
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/me/push/renewals", "secret", ""); strings.TrimSpace(text) != "[]" {
		t.Errorf("the renewal stays: %s", text)
	}
	// the next start sends nothing
	r.stop()
	opts.Store.Close()
	again := startServer(t, withOptions(storeOptions(t, dir, "secret")))
	again.stop()
	if len(svc.Received()) != 1 {
		t.Errorf("%d notifications to the old subscription", len(svc.Received()))
	}
}
