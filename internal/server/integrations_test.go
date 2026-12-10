// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The role integration in the store is the ceiling the server knows; no
// regular user is given it, through the API or by a change of role.
func TestIntegrationRoleIsTheCeiling(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	r, ok, err := s.opts.Store.Role(t.Context(), store.RoleIntegration)
	if err != nil || !ok {
		t.Fatal(err)
	}
	want := slices.Clone(integrationCeiling)
	slices.Sort(want)
	if !slices.Equal(r.Capabilities, want) {
		t.Fatalf("the store's integration %v, the server's ceiling %v", r.Capabilities, want)
	}
	for _, c := range []string{"users", "passwords", "roles", "roles.disable", "capabilities", "auth", "integrations"} {
		if slices.Contains(integrationCeiling, c) {
			t.Errorf("the ceiling holds %s", c)
		}
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"ha","role":"integration"}`); !isRefusal(code, text, 403, "role_integration_only", "",
		"the role integration is an integration's and its users' alone") {
		t.Fatalf("a user with the role integration: %d %s", code, text)
	}
	callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"anna","role":"viewer"}`)
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/users/anna", "secret", `{"role":"integration"}`); code != 403 {
		t.Fatalf("anna given the role integration: %d", code)
	}
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/roles/integration", "secret", `{"capabilities":["read"]}`); code < 400 {
		t.Fatalf("the role integration changed: %d", code)
	}
}

// An integration asks without a key, the owner approves it with its
// maximum, and the integration collects its key with its code; revoked,
// the key is refused.
func TestIntegrationRegistrationRoutes(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	body := `{"kind":"homeassistant","name":"Casa Esempio","instance_id":"0123456789ABCDEF0123456789abcdef","url":"http://ha:8123","version":"2026.11.1"}`
	code, text := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "", body)
	if code != 201 {
		t.Fatalf("request: %d %s", code, text)
	}
	var req struct{ ID, Code string }
	decodeInto(t, text, &req)
	if len(req.Code) != 6 || req.ID == "" {
		t.Fatalf("request %+v", req)
	}
	collect := "/api/v1/integrations/requests/" + req.ID + "?code=" + req.Code
	if code, _ := callAPI(t, ts, "GET", collect, "", ""); code != 202 {
		t.Fatalf("collect while waiting: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/integrations/requests/"+req.ID+"?code=XXXXXX", "", ""); code != 404 {
		t.Fatalf("a wrong code: %d", code)
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/integrations", "secret", "")
	if code != 200 || !strings.Contains(text, `"request_code": "`+req.Code+`"`) || !strings.Contains(text, `"state": "pending"`) {
		t.Fatalf("the list: %d %s", code, text)
	}
	approve := "/api/v1/integrations/" + req.ID + "/approve"
	if code, _ := callAPI(t, ts, "POST", approve, "secret", `{"max_caps":["read","users"]}`); code != 400 {
		t.Fatalf("a maximum beyond the role integration: %d", code)
	}
	if code, text := callAPI(t, ts, "POST", approve, "secret", `{"max_caps":["read","setpoint"]}`); code != 200 || !strings.Contains(text, `"key": "`+req.ID+`"`) {
		t.Fatalf("approve: %d %s", code, text)
	}
	// Approved, its key not collected: the integration says until when it may be.
	var waiting struct {
		RequestExpires string `json:"request_expires"`
		RequestCode    string `json:"request_code"`
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/integrations/"+req.ID, "secret", "")
	decodeInto(t, text, &waiting)
	if code != 200 || waiting.RequestExpires == "" || waiting.RequestCode != "" {
		t.Fatalf("approved, not collected: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "GET", collect, "", "")
	var got struct{ Key string }
	decodeInto(t, text, &got)
	if code != 200 || len(got.Key) != 64 {
		t.Fatalf("collect: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", got.Key, ""); code != 200 || !strings.Contains(text, `"`+req.ID+`"`) {
		t.Fatalf("the key: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "GET", collect, "", ""); code != 410 {
		t.Fatalf("collect after the key's use: %d", code)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/integrations/"+req.ID, "secret", ""); code != 200 || strings.Contains(text, "request_expires") {
		t.Fatalf("collected, still an expiry: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "DELETE", "/api/v1/integrations/"+req.ID, "secret", ""); code != 200 {
		t.Fatalf("revoke: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/me", got.Key, ""); code != 401 {
		t.Fatalf("the revoked key: %d", code)
	}

	// The setting off refuses requests; an address asking too often waits.
	if err := s.opts.Store.SetSetting(t.Context(), store.IntegrationRequestsKey, false); err != nil {
		t.Fatal(err)
	}
	if code, _ := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "", body); code != 403 {
		t.Fatalf("with the setting off: %d", code)
	}
	s.opts.Store.SetSetting(t.Context(), store.IntegrationRequestsKey, true)
	limited := 0
	for n := 0; n < requestBurst+1; n++ {
		if code, _ := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "", body); code == 429 {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("no request refused for its address")
	}
}

// A request from a new installation attached to an integration whose
// key was used, active, switched off, or for one of its users: from the
// approval on no key of the old installation lets anything in, 401 with
// the header and without, a stream ticket it took before included; and
// the new installation collects its key as a new integration does, again
// while it is unused, 410 once it is used, and acts for the
// integration's users, kept: the same own user, and a user its old key
// acted for the same user (AP IntegrationLeftovers, D5-A). Fails where
// the attach left the old key alive: the collection answered 410, the
// old key 200, the switched-off integration's too, refused 403 while it
// was.
func TestAttachCollectsWhereTheOldKeyWasUsed(t *testing.T) {
	t.Parallel()
	const newer = "abcdef0123456789abcdef0123456789"
	for _, before := range []string{"active", "switched off", "for one of its users"} {
		t.Run(before, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
			ts, st := r.ts, r.s.opts.Store
			i, old := registerHA(t, st, []string{"read", "preferences", "notifications"})
			var used map[string]string
			if before == "for one of its users" {
				used = as(haAnna, LevelView)
			}
			if resp, text := callWith(t, ts, "GET", "/api/v1/me", old, "", used); resp.StatusCode != 200 {
				t.Fatalf("the old key used: %d %s", resp.StatusCode, text)
			}
			ticket := ticketFor(t, ts, old, "KEQ0000100")
			if before == "switched off" {
				if code, text := callAPI(t, ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"state":"disabled"}`); code != 200 {
					t.Fatalf("switched off: %d %s", code, text)
				}
				if code, text := callAPI(t, ts, "GET", "/api/v1/me", old, ""); code != 403 {
					t.Fatalf("the old key while switched off: %d %s", code, text)
				}
			}
			userName := i.UUID + ":" + haAnna
			was, existed, _ := st.User(t.Context(), userName)
			code, text := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "",
				`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"`+newer+`","url":"http://ha:8123","version":"2026.11.2"}`)
			var req struct{ ID, Code string }
			if decodeInto(t, text, &req); code != 201 {
				t.Fatalf("the new installation's request: %d %s", code, text)
			}
			if code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+req.ID+"/approve", "secret", `{"attach":"`+i.UUID+`"}`); code != 200 {
				t.Fatalf("the attach: %d %s", code, text)
			}
			for what, h := range map[string]map[string]string{"without the header": nil, "for a user": as(haAnna, LevelView), "from the new installation": asFrom(haAnna, LevelView, newer)} {
				if resp, text := callWith(t, ts, "GET", "/api/v1/me", old, "", h); resp.StatusCode != 401 {
					t.Errorf("the old key %s after the approval: %d %s", what, resp.StatusCode, text)
				}
			}
			r.lateTicket(ticket, "a ticket the old key took, after the approval")

			collect := "/api/v1/integrations/requests/" + req.ID + "?code=" + req.Code
			key := func() string {
				t.Helper()
				code, text := callAPI(t, ts, "GET", collect, "", "")
				var got struct{ Key string }
				if decodeInto(t, text, &got); code != 200 || len(got.Key) != 64 {
					t.Fatalf("the collection after the attach: %d %s", code, text)
				}
				return got.Key
			}
			first := key()
			second := key()
			if code, _ := callAPI(t, ts, "GET", "/api/v1/me", first, ""); code != 401 {
				t.Errorf("the first key collected, after the second: %d", code)
			}
			resp, text := callWith(t, ts, "GET", "/api/v1/me", second, "", asFrom(haAnna, LevelView, newer))
			var me meView
			if json.Unmarshal([]byte(text), &me); resp.StatusCode != 200 || me.User == nil || me.User.Name != userName {
				t.Fatalf("the new key for the integration's user: %d %s", resp.StatusCode, text)
			}
			if now, _, _ := st.User(t.Context(), userName); existed != (before == "for one of its users") || existed && now.ID != was.ID {
				t.Errorf("the integration's user, %v before the attach: %d, after it %d", existed, was.ID, now.ID)
			}
			if tok, ok, _ := st.TokenByHash(t.Context(), store.HashToken(second)); !ok || tok.UserID != i.UserID {
				t.Errorf("the new key's user: %d, the integration's own %d", tok.UserID, i.UserID)
			}
			if code, text := callAPI(t, ts, "GET", collect, "", ""); code != 410 {
				t.Errorf("the collection after the new key's use: %d %s", code, text)
			}
			if code, _ := callAPI(t, ts, "GET", "/api/v1/me", old, ""); code != 401 {
				t.Errorf("the old key after the collection: %d", code)
			}
		})
	}
}

// An attach and a revoke leave, beside their own row of the audit, a row
// token.revoke for each key they revoked, with that row's user, time,
// address and token, result ok, its target the key and in its detail the
// cause, the integration, the key and its heirs, with the Info line token
// revoked (AP IntegrationLeftovers, D29-A, D39-A): the attach the old
// key, used; the revoke the key the attached request collected, with a
// key it made. An approval refused writes none, for want of the password
// on a server that asks, for a request no longer pending and for one
// whose address is not known with key_from_request, and neither does a
// revoke after the keys went.
func TestRevokedKeysAudited(t *testing.T) {
	t.Parallel()
	opts := askingOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(slog.LevelInfo)
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	owner, ok, err := st.User(ctx, store.BootstrapUser)
	if err != nil || !ok {
		t.Fatalf("the owner: %v %v", ok, err)
	}
	i, old := registerHA(t, st, []string{"read", "preferences", "notifications"})
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", old, ""); code != 200 {
		t.Fatalf("the old key used: %d %s", code, text)
	}
	oldKey, _, _ := st.TokenByHash(ctx, store.HashToken(old))
	request := func(instance string) (id, code string) {
		t.Helper()
		status, text := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "",
			`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"`+instance+`","url":"http://ha:8123","version":"2026.11.2"}`)
		var req struct{ ID, Code string }
		if decodeInto(t, text, &req); status != 201 {
			t.Fatalf("a request: %d %s", status, text)
		}
		return req.ID, req.Code
	}
	approve := func(id, body string, proved bool) (int, string) {
		t.Helper()
		h := map[string]string{}
		if proved {
			h[ProofHeader] = proofFor(t, s, owner.ID)
		}
		resp, text := callWith(t, ts, "POST", "/api/v1/integrations/"+id+"/approve", "secret", body, h)
		return resp.StatusCode, text
	}
	revokes := func() []auditView { return revokeRows(t, ts) }
	attach := `{"attach":"` + i.UUID + `"}`

	id, _ := request("abcdef0123456789abcdef0123456789")
	if code, text := approve(id, attach, false); code != 403 || answerCode(text) != "password_needed" {
		t.Fatalf("the attach without the password: %d %s", code, text)
	}
	refused, _ := request("bcdef0123456789abcdef0123456789a")
	if code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+refused+"/refuse", "secret", ""); code != 200 {
		t.Fatalf("the refusal: %d %s", code, text)
	}
	if code, text := approve(refused, attach, true); code == 200 {
		t.Fatalf("the attach of a request refused: %d %s", code, text)
	}
	// A request whose address the store does not know, as one written
	// before requests kept it.
	unknown, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Esempio", InstanceID: "cdef0123456789abcdef0123456789ab"}, "U1U1U1")
	if err != nil {
		t.Fatal(err)
	}
	if code, text := approve(unknown.UUID, `{"attach":"`+i.UUID+`","key_from_request":true}`, true); code != 400 {
		t.Fatalf("the attach held to an unknown address: %d %s", code, text)
	}
	if rows := revokes(); len(rows) != 0 {
		t.Fatalf("token.revoke rows of approvals refused: %+v", rows)
	}
	if _, alive, _ := st.TokenAlive(ctx, oldKey.ID); !alive {
		t.Fatal("the old key revoked by an approval refused")
	}

	// row checks the newest row token.revoke (wantRevokeRow) and its Info
	// line.
	row := func(what string, key store.Token, cause string, heirs ...int64) {
		t.Helper()
		wantRevokeRow(t, ts, what, key, cause, i.UUID, store.ResultOK, heirs...)
		logs.Await(t, 0, what+": the Info line", func(r testkit.Record) bool {
			return r.Msg == "token revoked" && r.Attrs["token"] == strconv.FormatInt(key.ID, 10) && r.Attrs["cause"] == cause && r.Attrs["integration"] == i.UUID
		})
	}
	id, code := request("abcdef0123456789abcdef0123456789")
	if status, text := approve(id, attach, true); status != 200 {
		t.Fatalf("the attach: %d %s", status, text)
	}
	if rows := revokes(); len(rows) != 1 {
		t.Fatalf("the rows token.revoke of the attach: %+v, want the old key's", rows)
	}
	row("the attach", oldKey, "integration.approve")

	status, text := callAPI(t, ts, "GET", "/api/v1/integrations/requests/"+id+"?code="+code, "", "")
	var got struct{ Key string }
	if decodeInto(t, text, &got); status != 200 || got.Key == "" {
		t.Fatalf("the attached request's key: %d %s", status, text)
	}
	collected, _, _ := st.TokenByHash(ctx, store.HashToken(got.Key))
	guest, err := st.AddUser(ctx, store.User{Name: "gus", Role: store.RoleGuest}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	heir, _, err := st.AddKey(ctx, guest.ID, store.KeyOptions{Label: "made with the collected key", MadeBy: collected.ID})
	if err != nil {
		t.Fatal(err)
	}
	if status, text := callAPI(t, ts, "DELETE", "/api/v1/integrations/"+i.UUID, "secret", ""); status != 200 {
		t.Fatalf("the revoke: %d %s", status, text)
	}
	if rows := revokes(); len(rows) != 2 {
		t.Fatalf("the rows token.revoke after the revoke: %+v, want the attach's and the collected key's", rows)
	}
	row("the revoke", collected, "integration.revoke", heir.ID)
	if status, text := callAPI(t, ts, "DELETE", "/api/v1/integrations/"+i.UUID, "secret", ""); status != 200 {
		t.Fatalf("the revoke again: %d %s", status, text)
	}
	if rows := revokes(); len(rows) != 2 {
		t.Errorf("the rows token.revoke after a revoke without a live key: %+v", rows)
	}
}

// revokeRows are the audit's rows token.revoke, the newest first.
func revokeRows(t *testing.T, ts *httptest.Server) []auditView {
	t.Helper()
	var out []auditView
	for _, row := range auditRows(t, ts, "secret", "?limit=1000") {
		if row.Action == "token.revoke" {
			out = append(out, row)
		}
	}
	return out
}

// wantRevokeRow checks the newest row token.revoke of the audit: the
// key's, its result ok and its detail the cause, the integration, the key
// and the heirs given; and beside it the row of the request that revoked
// the key, the newest of the action cause, of the result given, whose
// time, address and token it has, by the owner (AP IntegrationLeftovers,
// D39-A).
func wantRevokeRow(t *testing.T, ts *httptest.Server, what string, key store.Token, cause, integration, result string, heirs ...int64) {
	t.Helper()
	var got, own *auditView
	for _, row := range auditRows(t, ts, "secret", "?limit=1000") {
		switch {
		case got == nil && row.Action == "token.revoke":
			got = &row
		case own == nil && row.Action == cause:
			own = &row
		}
	}
	if got == nil || own == nil {
		t.Fatalf("%s: a row token.revoke %v and the request's row %v, want both", what, got != nil, own != nil)
	}
	text := func(r *auditView) string {
		return fmt.Sprintf("%s %s %s by %s at %s from %s with token %d, %s", r.Action, r.Target, r.Result, r.User, r.Time.Format(time.RFC3339Nano), r.Remote, r.TokenID,
			strings.Join(strings.Fields(string(r.Detail)), " "))
	}
	d := detailOf(t, *got)
	want := map[string]any{"cause": cause, "integration": integration,
		"key": map[string]any{"id": float64(key.ID), "uuid": key.UUID, "name": key.Label}, "heirs": []any{}}
	for _, h := range heirs {
		want["heirs"] = append(want["heirs"].([]any), float64(h))
	}
	if got.Target != "token:"+strconv.FormatInt(key.ID, 10) || got.User != store.BootstrapUser || got.Result != store.ResultOK || mustJSON(t, d) != mustJSON(t, want) {
		t.Errorf("%s: the row %s, want the target token:%d by %s, ok, %s", what, text(got), key.ID, store.BootstrapUser, mustJSON(t, want))
	}
	if own.Result != result || !got.Time.Equal(own.Time) || got.Remote != own.Remote || got.Remote == "" || got.TokenID != own.TokenID || got.TokenID == 0 {
		t.Errorf("%s: the row %s beside the request's %s, want its time, address and token, the request %s", what, text(got), text(own), result)
	}
}

// Where the store's read after the commit of an attach or a revoke fails,
// the request is answered with an error, and the keys it revoked, gone
// all the same, are each a row token.revoke beside its own (AP
// IntegrationLeftovers, D29-A): a trigger makes the integration's row
// unreadable, its version text, at the change of its state, which the
// commit keeps. Fails where the handler answered the error before it
// wrote the rows.
func TestRevokedKeysAuditedWhereTheReadAfterTheCommitFails(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := r.ts, r.s.opts.Store
	ctx := t.Context()
	i, old := registerHA(t, st, []string{"read", "preferences", "notifications"})
	oldKey, _, _ := st.TokenByHash(ctx, store.HashToken(old))
	unreadable := func(on bool) {
		t.Helper()
		q := `DROP TRIGGER unreadable; UPDATE integrations SET version = 1 WHERE version = 'x'`
		if on {
			q = `CREATE TRIGGER unreadable AFTER UPDATE OF state ON integrations BEGIN UPDATE integrations SET version = 'x' WHERE id = NEW.id; END`
		}
		if _, err := storekit.Raw(t, st).ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	code, text := callAPI(t, ts, "POST", "/api/v1/integrations/requests", "",
		`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"abcdef0123456789abcdef0123456789","url":"http://ha:8123","version":"2026.11.2"}`)
	var req struct{ ID, Code string }
	if decodeInto(t, text, &req); code != 201 {
		t.Fatalf("a request: %d %s", code, text)
	}

	unreadable(true)
	if code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+req.ID+"/approve", "secret", `{"attach":"`+i.UUID+`"}`); code != 500 {
		t.Fatalf("the attach, its read after the commit failing: %d %s", code, text)
	}
	wantRevokeRow(t, ts, "the attach", oldKey, "integration.approve", i.UUID, store.ResultFailed)
	unreadable(false)
	code, text = callAPI(t, ts, "GET", "/api/v1/integrations/requests/"+req.ID+"?code="+req.Code, "", "")
	var got struct{ Key string }
	if decodeInto(t, text, &got); code != 200 || got.Key == "" {
		t.Fatalf("the attached request's key: %d %s", code, text)
	}
	collected, _, _ := st.TokenByHash(ctx, store.HashToken(got.Key))
	unreadable(true)
	if code, text := callAPI(t, ts, "DELETE", "/api/v1/integrations/"+i.UUID, "secret", ""); code != 500 {
		t.Fatalf("the revoke, its read after the commit failing: %d %s", code, text)
	}
	wantRevokeRow(t, ts, "the revoke", collected, "integration.revoke", i.UUID, store.ResultFailed)
	if rows := revokeRows(t, ts); len(rows) != 2 {
		t.Errorf("the rows token.revoke: %+v, want the two keys'", rows)
	}
}

// decodeInto reads a JSON answer into v.
func decodeInto(t *testing.T, text string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
}

// The owner links two of an integration's users to one Massimo user,
// proposed by name: their calls then act as that user, within its role
// (the chain's third link), and the users list shows the links; unlinked,
// the integration's user acts as itself again.
func TestIntegrationLinking(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet())
	ts, st := r.ts, r.st
	ctx := t.Context()
	i, key := registerHA(t, st, []string{"read", "setpoint", "lock"})
	owner := userToken(t, st, "boss", store.RoleOwner)
	manager := userToken(t, st, "mgr", store.RoleManager)
	anna, err := st.AddUser(ctx, store.User{Name: "anna", DisplayName: "Anna", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	phone := map[string]string{OnBehalfHeader: "id=" + haBruno + "; level=control; name=\"Anna's phone\"; instance=" + haInstance}
	setpoint := "/api/v1/cubes/KEQ0000100/rooms/2/setpoint"
	for _, h := range []map[string]string{as(haAnna, LevelControl), phone} {
		if resp, text := callWith(t, ts, "PUT", setpoint, key, `{"mode":"auto"}`, h); resp.StatusCode != 200 {
			t.Fatalf("a setpoint before the link: %d %s", resp.StatusCode, text)
		}
	}
	base := "/api/v1/integrations/" + i.UUID + "/users"
	// A link gives the integration's user the Massimo user's rights, and
	// asks for the password (AP KeyLife v1.3, Block 10): the owner's
	// links carry a proof of its own.
	boss, _, _ := st.User(ctx, "boss")
	link := func(token, path, body string) (int, string) {
		t.Helper()
		h := map[string]string{}
		if token == owner {
			h[ProofHeader] = proofFor(t, r.s, boss.ID)
		}
		resp, text := callWith(t, ts, "PUT", path, token, body, h)
		return resp.StatusCode, text
	}
	var got integrationView
	code, text := callAPI(t, ts, "GET", "/api/v1/integrations/"+i.UUID, owner, "")
	decodeInto(t, text, &got)
	users := got.Users
	if code != 200 || got.Key != i.UUID || len(users) != 3 || users[0].ID != "system" || users[1].Name != "Anna" || users[1].Proposal != "anna" || users[2].Proposal != "" {
		t.Fatalf("the users %d %s", code, text)
	}

	for _, sub := range []string{haAnna, haBruno} {
		if code, text := link(owner, base+"/"+sub, `{"user":"anna"}`); code != 200 || !strings.Contains(text, `"linked": true`) {
			t.Fatalf("link %s: %d %s", sub, code, text)
		}
	}
	if rows := auditRows(t, ts, owner, "?limit=1"); len(rows) == 0 || rows[0].Action != "integration.link" || rows[0].Target != "integration:"+i.UUID {
		t.Fatalf("the audit %+v", rows)
	}
	// Anna is a viewer: no setpoint through the integration either.
	for _, h := range []map[string]string{as(haAnna, LevelControl), phone} {
		if resp, _ := callWith(t, ts, "PUT", setpoint, key, `{"mode":"auto"}`, h); resp.StatusCode != 403 {
			t.Fatalf("a setpoint after the link: %d", resp.StatusCode)
		}
	}
	if resp, text := callWith(t, ts, "GET", "/api/v1/me", key, "", phone); resp.StatusCode != 200 || !strings.Contains(text, `"name": "anna"`) || strings.Contains(text, `"setpoint"`) {
		t.Fatalf("me, linked: %d %s", resp.StatusCode, text)
	}
	var list []userView
	_, text = callAPI(t, ts, "GET", "/api/v1/users", owner, "")
	decodeInto(t, text, &list)
	for _, u := range list {
		switch {
		case u.Name == "anna" && len(u.Links) != 2:
			t.Fatalf("anna's links %+v", u.Links)
		case u.Name == i.UUID+":" && (u.Integration == nil || u.Integration.ID != ""):
			t.Fatalf("the integration's user %+v", u.Integration)
		case u.Name == i.UUID+":"+haAnna && (u.Integration == nil || u.Integration.LinkedTo != "anna" || u.Integration.ID != haAnna):
			t.Fatalf("Anna's integration user %+v", u.Integration)
		}
	}

	// Refused: the system user, an integration's user, a user the caller
	// does not outrank, a user unknown.
	for _, c := range []struct {
		name, token, sub, body string
		status                 int
	}{
		{"system", owner, "system", `{"user":"anna"}`, 400},
		{"an integration's user", owner, haAnna, `{"user":"` + i.UUID + `:` + haBruno + `"}`, 400},
		{"the owner by a manager", manager, haAnna, `{"user":"boss"}`, 403},
		{"nobody", owner, haAnna, `{"user":"nobody"}`, 404},
		{"an unknown id", owner, "cccccccc11112222333344445555cccc", `{"user":"anna"}`, 404},
	} {
		if code, text := link(c.token, base+"/"+c.sub, c.body); code != c.status {
			t.Fatalf("%s: %d %s", c.name, code, text)
		}
	}

	if code, text := callAPI(t, ts, "PUT", base+"/"+haAnna, owner, `{"user":null}`); code != 200 || !strings.Contains(text, `"linked": false`) {
		t.Fatalf("unlink: %d %s", code, text)
	}
	if resp, text := callWith(t, ts, "PUT", setpoint, key, `{"mode":"auto"}`, as(haAnna, LevelControl)); resp.StatusCode != 200 {
		t.Fatalf("a setpoint after the unlink: %d %s", resp.StatusCode, text)
	}
	_ = anna
}

// The installations seen on the LAN are listed with the integration of
// their id, and an integration whose id was seen is marked; the switch
// for the requests is a setting.
func TestFoundIntegrations(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet())
	ts, s, st := r.ts, r.s, r.st
	owner := userToken(t, st, "boss", store.RoleOwner)
	var got struct {
		Found []FoundIntegration `json:"found"`
		Looks bool               `json:"looks"`
	}
	code, text := callAPI(t, ts, "GET", "/api/v1/integrations/found?refresh=1", owner, "")
	decodeInto(t, text, &got)
	if code != 200 || got.Looks || len(got.Found) != 0 {
		t.Fatalf("without a look at the LAN: %d %s", code, text)
	}
	i, _ := registerHA(t, st, nil)
	s.opts.FindIntegrations = func(context.Context) ([]FoundIntegration, error) {
		return []FoundIntegration{
			{Kind: store.KindHomeAssistant, Name: "Casa Esempio", InstanceID: haInstance, Address: "192.0.2.20"},
			{Kind: store.KindHomeAssistant, Name: "Next door", InstanceID: "fedcba9876543210fedcba9876543210", Address: "192.0.2.30"},
		}, nil
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/integrations/found?refresh=1", owner, "")
	decodeInto(t, text, &got)
	if code != 200 || !got.Looks || len(got.Found) != 2 || got.Found[0].Integration != i.UUID || got.Found[1].Integration != "" {
		t.Fatalf("found %d %s", code, text)
	}
	var list []integrationView
	_, text = callAPI(t, ts, "GET", "/api/v1/integrations", owner, "")
	decodeInto(t, text, &list)
	if len(list) != 1 || !list[0].Seen {
		t.Fatalf("not marked seen: %s", text)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/settings", owner, ""); code != 200 || !strings.Contains(text, `"`+store.IntegrationRequestsKey+`"`) {
		t.Fatalf("the setting %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/settings", owner, `{"`+store.IntegrationRequestsKey+`": false}`); code != 200 || st.IntegrationRequests(t.Context()) {
		t.Fatalf("switched off: %d %s", code, text)
	}
}

// Where the server does not look on the LAN, the found answer says why
// (AP LookReason): what decided at the start wins, a setting that
// announces at the next start waits for the restart, then the setting
// off, then auto on the loopback.
func TestFoundIntegrationsWhyNot(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet())
	ts, s, st := r.ts, r.s, r.st
	owner := userToken(t, st, "boss", store.RoleOwner)
	for _, c := range []struct {
		name, stored, fixedBy string
		loopback              bool
		why, value            string
	}{
		{"auto on the loopback", "", "", true, "loopback", "auto"},
		{"auto stored on the loopback", "auto", "", true, "loopback", "auto"},
		{"off", "off", "", false, "off", "off"},
		{"off on the loopback", "off", "", true, "off", "off"},
		{"on, waiting", "on", "", true, "restart", "on"},
		{"auto off the loopback, waiting", "auto", "", false, "restart", "auto"},
		{"nothing stored off the loopback", "", "", false, "restart", "auto"},
		{"the variable", "on", "MASSIMO_ANNOUNCE", false, "fixed", "on"},
		{"the flag", "", "-announce", true, "fixed", "auto"},
	} {
		if c.stored == "" {
			if err := st.DeleteSetting(t.Context(), store.AnnounceKey); err != nil {
				t.Fatal(err)
			}
		} else if err := st.SetSetting(t.Context(), store.AnnounceKey, c.stored); err != nil {
			t.Fatal(err)
		}
		s.opts.Announce = AnnounceState{FixedBy: c.fixedBy, Loopback: c.loopback}
		var got struct {
			Looks    bool        `json:"looks"`
			Announce *notLooking `json:"announce"`
		}
		code, text := callAPI(t, ts, "GET", "/api/v1/integrations/found", owner, "")
		decodeInto(t, text, &got)
		want := notLooking{Value: c.value, InEffect: "off", FixedBy: c.fixedBy, Why: c.why}
		if code != 200 || got.Looks || got.Announce == nil || *got.Announce != want {
			t.Errorf("%s: %d %s, want %+v", c.name, code, text, want)
		}
	}
	s.opts.FindIntegrations = func(context.Context) ([]FoundIntegration, error) { return nil, nil }
	if code, text := callAPI(t, ts, "GET", "/api/v1/integrations/found", owner, ""); code != 200 || strings.Contains(text, `"announce"`) {
		t.Fatalf("a server that looks says no reason: %d %s", code, text)
	}
}
