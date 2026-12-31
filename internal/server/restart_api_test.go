// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/update"
)

// restartCounter is a RestartOptions.Restart that counts its calls and
// fails with err.
type restartCounter struct {
	calls atomic.Int32
	err   error
}

func (c *restartCounter) restart() error {
	c.calls.Add(1)
	return c.err
}

// sameRefusals reports whether two lists of refusals say the same, each
// with the same settings, code and params.
func sameRefusals(a, b []Refusal) bool {
	return slices.EqualFunc(a, b, func(x, y Refusal) bool {
		return slices.Equal(x.Settings, y.Settings) && x.Error == y.Error && x.Code == y.Code && reflect.DeepEqual(x.Params, y.Params)
	})
}

// Every refusal of the start's checks the server knows has a code of its
// own. NewRefusal keeps a refusal's English text and gives it the code
// and params of a *StartCheckError, as ParseTrustedProxies' is, or of a
// refusal of the settings file's text (env.FileError), line 1 for a file
// that is UTF-16 as a whole, else of its cause, as of a settings file the
// server may not read, and none for an error of no kind known, as of a
// read of the file that failed for none (AP ErrorCauses, D2-A, D6-A).
func TestNewRefusal(t *testing.T) {
	t.Parallel()
	seen := map[*errCode]bool{}
	for check := StartLogFormat; check <= StartLANAddress; check++ {
		if c := startCheckCodes[check]; c == nil || seen[c] {
			t.Errorf("the start's refusal %d has no code of its own", check)
		} else {
			seen[c] = true
		}
	}
	if len(startCheckCodes) != len(seen) {
		t.Errorf("%d codes of the start's refusals, %d refusals", len(startCheckCodes), len(seen))
	}
	_, proxy := ParseTrustedProxies("127.0.0.1 proxy.example.net")
	denied := &fs.PathError{Op: "open", Path: "/etc/massimo/env", Err: fs.ErrPermission}
	unread := &env.FileError{Path: "/etc/massimo/env", Line: 1, Err: errors.New("read /etc/massimo/env: is a directory")}
	// file is a refusal of the settings file's text with the code, as
	// err says it, at line.
	file := func(err error, code string, line int) Refusal {
		return Refusal{Error: err.Error(), Code: code, Params: map[string]any{"path": "/etc/massimo/env", "line": line}}
	}
	notKeyValue := &env.FileError{Path: "/etc/massimo/env", Line: 3, Err: env.ErrNotKeyValue}
	utf16 := &env.FileError{Path: "/etc/massimo/env", Err: env.ErrUTF16}
	utf16Line := &env.FileError{Path: "/etc/massimo/env", Line: 4, Err: env.ErrUTF16}
	tooLong := &env.FileError{Path: "/etc/massimo/env", Line: 5, Err: bufio.ErrTooLong}
	mismatch := errors.New("tls: private key does not match public key")
	badPEM := errors.New("tls: failed to find any PEM data in key input")
	// pair is the refusal of a certificate and a key that do not load, as
	// err says it, with the code.
	pair := func(err error, code string) Refusal {
		return Refusal{Error: err.Error(), Code: code, Params: map[string]any{"cert_variable": "MASSIMO_TLS_CERT",
			"key_variable": "MASSIMO_TLS_KEY", "detail": err.Error()}}
	}
	for _, c := range []struct {
		what     string
		settings []string
		err      error
		want     Refusal
	}{
		{"a trusted proxy", []string{"MASSIMO_TRUSTED_PROXIES"}, proxy, Refusal{Settings: []string{"MASSIMO_TRUSTED_PROXIES"},
			Error: `-trusted-proxies or MASSIMO_TRUSTED_PROXIES: "proxy.example.net" is neither an address nor a CIDR`,
			Code:  "start_trusted_proxy_bad", Params: map[string]any{"variable": "MASSIMO_TRUSTED_PROXIES", "value": "proxy.example.net"}}},
		{"a settings file not permitted", nil, denied, Refusal{Error: denied.Error(), Code: "permission_denied",
			Params: map[string]any{"path": "/etc/massimo/env", "detail": denied.Error()}}},
		{"a line that is not KEY=VALUE", nil, notKeyValue, file(notKeyValue, "settings_file_not_key_value", 3)},
		{"a UTF-16 file", nil, utf16, file(utf16, "settings_file_encoding", 1)},
		{"a UTF-16 line", nil, utf16Line, file(utf16Line, "settings_file_encoding", 4)},
		{"a line too long", nil, tooLong, file(tooLong, "settings_file_line_too_long", 5)},
		{"a key that is not the certificate's", nil, &StartCheckError{Check: StartTLSKeyMismatch, Err: mismatch}, pair(mismatch, "start_tls_key_mismatch")},
		{"a pair that does not load", nil, &StartCheckError{Check: StartTLSPairUnusable, Err: badPEM}, pair(badPEM, "start_tls_pair_unusable")},
		{"a read of the file that failed", nil, unread, Refusal{Error: unread.Error()}},
		{"an error of no kind known", nil, errors.New("something else"), Refusal{Error: "something else"}},
	} {
		if got := NewRefusal(c.settings, c.err); !sameRefusals([]Refusal{got}, []Refusal{c.want}) {
			t.Errorf("%s: %#v, want %#v", c.what, got, c.want)
		}
	}
}

// GET /api/v1/restart answers each refusal of the next start with its
// code and params, a nested reason's among them, as they were set: a
// change of the caller's afterwards changes nothing of them.
func TestRestartRefusedCodes(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	r := startServer(t, quiet(), withOptions(opts))
	ts, s := r.ts, r.s
	const text = "tls: stat MASSIMO_TLS_KEY: no such file or directory"
	params := func() map[string]any {
		return map[string]any{"variable": "MASSIMO_TLS_KEY", "reason": map[string]any{"error": text, "code": "file_missing",
			"params": map[string]any{"path": "MASSIMO_TLS_KEY", "detail": text}}}
	}
	given := params()
	s.SetRefused([]Refusal{{Settings: []string{"MASSIMO_TLS_KEY"}, Error: text, Code: "start_file_unusable", Params: given}})
	given["variable"] = "changed"
	given["reason"].(map[string]any)["params"].(map[string]any)["path"] = "changed"
	want := []Refusal{{Settings: []string{"MASSIMO_TLS_KEY"}, Error: text, Code: "start_file_unusable", Params: params()}}
	code, body := callAPI(t, ts, "GET", "/api/v1/restart", "secret", "")
	if v := testkit.DecodeJSON[restartView](t, body); code != 200 || !sameRefusals(v.Refused, want) {
		t.Fatalf("GET /api/v1/restart: %d %s", code, body)
	}
}

// With users, a holder of restart restarts the server once, though the
// next start refuses a setting (AP ReloadChecks, D8-B): the answer is
// 202, the restart is asked for, the request is an audit row and an
// acknowledged command, its retry is replayed, a second one is refused
// while the first is under way, and the Cube is sent nothing.
func TestRestartRoutes(t *testing.T) {
	t.Parallel()
	c := &restartCounter{}
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.Restart = RestartOptions{By: "systemd", Restart: c.restart}
	r := startServer(t, withOptions(opts))
	fc, ts, s := r.fc, r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	st := s.opts.Store
	manager := userToken(t, st, "manager1", store.RoleManager)
	operator := userToken(t, st, "operator1", store.RoleOperator)
	path := "/api/v1/restart"
	code, text := callAPI(t, ts, "GET", path, "secret", "")
	if v := testkit.DecodeJSON[restartView](t, text); code != 200 || !v.Available || v.By != "systemd" || v.Blocked != "" {
		t.Fatalf("GET as owner: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", path, manager, ""); code != 200 || !testkit.DecodeJSON[restartView](t, text).Available {
		t.Fatalf("GET as manager: %d %s", code, text)
	}
	for _, m := range []string{"GET", "POST"} {
		if code, text := callAPI(t, ts, m, path, operator, "{}"); code != 403 || errorOf(text) != `capability "restart" required` {
			t.Fatalf("%s as operator: %d %s", m, code, text)
		}
		if code, text := callAPI(t, ts, m, path, "", "{}"); code != 401 {
			t.Fatalf("%s without a key: %d %s", m, code, text)
		}
	}
	// What the next start refuses blocks nothing.
	refused := []Refusal{{Settings: []string{"MASSIMO_HSTS"}, Error: `-hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more`}}
	s.SetRefused(refused)
	if code, text := callAPI(t, ts, "GET", path, manager, ""); code != 200 || !testkit.DecodeJSON[restartView](t, text).Available || !sameRefusals(testkit.DecodeJSON[restartView](t, text).Refused, refused) {
		t.Fatalf("GET with a setting refused: %d %s", code, text)
	}
	received := cubewatch.Lines(fc)
	before := received.Mark()
	headers := map[string]string{"Idempotency-Key": "restart-1"}
	resp, text := callWith(t, ts, "POST", path, manager, "{}", headers)
	var answer struct {
		OK bool   `json:"ok"`
		By string `json:"by"`
	}
	if json.Unmarshal([]byte(text), &answer); resp.StatusCode != 202 || !answer.OK || answer.By != "systemd" {
		t.Fatalf("POST as manager: %d %s", resp.StatusCode, text)
	}
	if n := c.calls.Load(); n != 1 {
		t.Fatalf("restart asked %d times", n)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "server.restart" || rows[0].User != "manager1" {
		t.Fatalf("audit %+v", rows)
	}
	if cmd := commandOfRow(t, ts, "secret", rows[0]); cmd.Action != "server.restart" || cmd.State != store.StateAcknowledged || cmd.Status != 202 {
		t.Fatalf("the restart's command %+v", cmd)
	}
	if resp, text := callWith(t, ts, "POST", path, manager, "{}", headers); resp.StatusCode != 202 || resp.Header.Get("Idempotent-Replayed") != "true" || c.calls.Load() != 1 {
		t.Fatalf("the retry: %d %s, %d restarts", resp.StatusCode, text, c.calls.Load())
	}
	if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 409 || errorOf(text) != "a restart is under way" || !refusalHas(t, text, "restart_under_way", "null") {
		t.Fatalf("a second restart: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", path, "secret", ""); code != 200 || testkit.DecodeJSON[restartView](t, text).Available || testkit.DecodeJSON[restartView](t, text).Blocked != "a restart is under way" {
		t.Fatalf("GET during the restart: %d %s", code, text)
	}
	if got := received.Since(before, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("the restart sent the Cube %v", got)
	}
}

// update and reboot each include restart (AP StartConfiguration, D37,
// D39-A): a role with update alone, and one with reboot alone, reads
// GET /api/v1/restart as a holder of restart does, restarts the server,
// reads the settings file again and reads a Cube again, whose one line
// is the quit; GET /api/v1/me lists restart beside it, and the roles'
// sets stay as stored. reboot does not include update (D40-A), nor
// update reboot, and a role with neither is refused all of restart's.
func TestUpdateAndRebootIncludeRestart(t *testing.T) {
	t.Parallel()
	c := &restartCounter{}
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.Restart = RestartOptions{By: "systemd", Restart: c.restart}
	r := startServer(t, quiet(), withOptions(opts))
	ts, s := r.ts, r.s
	st := s.opts.Store
	for _, role := range []store.Role{
		{Key: "updater", Capabilities: []string{"read", "update"}},
		{Key: "rebooter", Capabilities: []string{"read", "reboot"}},
		{Key: "restarter", Capabilities: []string{"read", "restart"}},
		{Key: "reader", Capabilities: []string{"read", "settings"}},
	} {
		if _, err := st.AddRole(t.Context(), role, 0); err != nil {
			t.Fatal(err)
		}
	}
	tokens := map[string]string{}
	for _, role := range []string{"updater", "rebooter", "restarter", "reader"} {
		tokens[role] = userToken(t, st, role+"1", role)
	}
	s.SetReloader("/etc/massimo/env", func(context.Context) (ReloadResult, error) {
		return ReloadResult{Changed: []string{}, Pending: []string{}, Refused: []Refusal{}, ReadAt: time.Now()}, nil
	})
	s.SetSettingsRead(time.Date(2026, 11, 8, 19, 52, 0, 0, time.UTC))
	s.SetPendingRestart([]string{"MASSIMO_HSTS"})
	refused := []Refusal{{Settings: []string{"MASSIMO_HSTS"}, Error: `-hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more`}}
	s.SetRefused(refused)
	path := "/api/v1/restart"
	code, want := callAPI(t, ts, "GET", path, tokens["restarter"], "")
	if v := testkit.DecodeJSON[restartView](t, want); code != 200 || !v.Available || v.Blocked != "" || v.By != "systemd" || v.File == "" || v.ReadAt == nil || len(v.Pending) != 1 || !sameRefusals(v.Refused, refused) {
		t.Fatalf("GET with restart: %d %s", code, want)
	}
	refresh := "/api/v1/cubes/KEQ0000100/refresh"
	for _, who := range []struct {
		role, own string
		me        []string
	}{{"updater", "update", []string{"read", "restart", "update"}}, {"rebooter", "reboot", []string{"read", "reboot", "restart"}}} {
		tok := tokens[who.role]
		if code, text := callAPI(t, ts, "GET", path, tok, ""); code != 200 || text != want {
			t.Errorf("GET with %s alone: %d %s, want restart's %s", who.own, code, text, want)
		}
		code, text := callAPI(t, ts, "GET", "/api/v1/me", tok, "")
		var me struct {
			Capabilities []string `json:"capabilities"`
		}
		json.Unmarshal([]byte(text), &me)
		if code != 200 || !slices.Equal(me.Capabilities, who.me) {
			t.Errorf("GET /api/v1/me with %s alone: %d %v, want %v", who.own, code, me.Capabilities, who.me)
		}
		if code, text := callAPI(t, ts, "POST", "/api/v1/reload", tok, ""); code != 200 {
			t.Errorf("reload with %s alone: %d %s", who.own, code, text)
		}
		sent := r.lines.Mark()
		if code, text := callAPI(t, ts, "POST", refresh, tok, ""); code != 200 {
			t.Errorf("refresh with %s alone: %d %s", who.own, code, text)
		} else {
			testkit.Eventually(t, "the quit", func() bool { return r.lines.Count(sent, nil) > 0 })
			if got := cubewatch.Strings(r.lines.Since(sent, nil)); !slices.Equal(got, []string{"q:"}) {
				t.Errorf("the refresh with %s alone sent %q, want only the quit", who.own, got)
			}
		}
		calls := c.calls.Load()
		if code, text := callAPI(t, ts, "POST", path, tok, "{}"); code != 202 || c.calls.Load() != calls+1 {
			t.Errorf("POST with %s alone: %d %s, %d restarts", who.own, code, text, c.calls.Load()-calls)
		}
		s.restartGate.asked.Store(false) // the next one restarts again
		s.noteStop("")
	}
	for _, rt := range []struct{ method, path string }{{"GET", path}, {"POST", path}, {"POST", "/api/v1/reload"}, {"POST", refresh}} {
		if code, text := callAPI(t, ts, rt.method, rt.path, tokens["reader"], "{}"); code != 403 || errorOf(text) != `capability "restart" required` {
			t.Errorf("%s %s with neither: %d %s", rt.method, rt.path, code, text)
		}
	}
	for _, m := range []string{"POST", "PUT"} {
		p := map[string]string{"POST": "/api/v1/update", "PUT": "/api/v1/update/answer"}[m]
		if code, text := callAPI(t, ts, m, p, tokens["rebooter"], "{}"); code != 403 || errorOf(text) != `capability "update" required` {
			t.Errorf("%s %s with reboot alone: %d %s", m, p, code, text)
		}
	}
	for _, m := range []string{"GET", "POST", "DELETE"} {
		if code, text := callAPI(t, ts, m, "/api/v1/reboot", tokens["updater"], "{}"); code != 403 || errorOf(text) != `capability "reboot" required` {
			t.Errorf("%s /api/v1/reboot with update alone: %d %s", m, code, text)
		}
	}
	// The stored sets are as saved: the include is taken at the check.
	_, text := callAPI(t, ts, "GET", "/api/v1/roles", "secret", "")
	var list struct {
		Roles []roleView `json:"roles"`
	}
	json.Unmarshal([]byte(text), &list)
	stored := map[string][]string{}
	for _, ro := range list.Roles {
		stored[ro.Key] = ro.Capabilities
	}
	if !slices.Equal(stored["updater"], []string{"read", "update"}) || !slices.Equal(stored["rebooter"], []string{"read", "reboot"}) {
		t.Errorf("the roles' stored sets: updater %v, rebooter %v", stored["updater"], stored["rebooter"])
	}
	if n := c.calls.Load(); n != 2 {
		t.Errorf("restart asked %d times, want 2", n)
	}
}

// A capability disabled for every role is not included: with restart
// off, a holder of update or of reboot is refused restart's checks as a
// holder of restart is, and GET /api/v1/me lists no restart; on again,
// they pass. The owner, whom it does not bind, still restarts.
func TestDisabledRestartIsNotIncluded(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.Restart = RestartOptions{By: "systemd", Restart: (&restartCounter{}).restart}
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, r.s.opts.Store
	for _, role := range []store.Role{
		{Key: "updater", Capabilities: []string{"read", "update"}},
		{Key: "rebooter", Capabilities: []string{"read", "reboot"}},
	} {
		if _, err := st.AddRole(t.Context(), role, 0); err != nil {
			t.Fatal(err)
		}
	}
	tokens := map[string]string{
		"update":  userToken(t, st, "updater1", "updater"),
		"reboot":  userToken(t, st, "rebooter1", "rebooter"),
		"restart": userToken(t, st, "manager1", store.RoleManager),
	}
	lists := func(tok, c string) bool {
		_, text := callAPI(t, ts, "GET", "/api/v1/me", tok, "")
		var me struct {
			Capabilities []string `json:"capabilities"`
		}
		json.Unmarshal([]byte(text), &me)
		return slices.Contains(me.Capabilities, c)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/capabilities/restart", "secret", `{"disabled":true}`); code != 200 {
		t.Fatalf("restart disabled: %d %s", code, text)
	}
	for who, tok := range tokens {
		for _, m := range []string{"GET", "POST"} {
			if code, text := callAPI(t, ts, m, "/api/v1/restart", tok, "{}"); code != 403 || errorOf(text) != `capability "restart" required` {
				t.Errorf("%s /api/v1/restart with %s, restart disabled: %d %s", m, who, code, text)
			}
		}
		if lists(tok, "restart") {
			t.Errorf("GET /api/v1/me with %s lists restart while it is disabled", who)
		}
	}
	if !lists(tokens["update"], "update") || !lists(tokens["reboot"], "reboot") {
		t.Error("restart disabled took update or reboot with it")
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/restart", "secret", ""); code != 200 {
		t.Errorf("GET as owner, restart disabled: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/capabilities/restart", "secret", `{"disabled":false}`); code != 200 {
		t.Fatalf("restart enabled: %d %s", code, text)
	}
	for who, tok := range tokens {
		if code, text := callAPI(t, ts, "GET", "/api/v1/restart", tok, ""); code != 200 || !lists(tok, "restart") {
			t.Errorf("GET /api/v1/restart with %s, restart enabled again: %d %s", who, code, text)
		}
	}
}

// The include is taken on what an integration's bounds leave: with update
// in its maximum and restart not, its key and the user it acts for at
// admin pass restart's check, and GET /api/v1/me lists it; at control,
// whose level leaves no update, the user does not; with restart disabled
// for every role, neither the key nor the user passes it, and GET
// /api/v1/me lists update alone; with reboot it is the same, and update
// stays refused; with neither, restart is refused.
func TestIncludeAfterTheIntegrationsBounds(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := r.ts, r.s.opts.Store
	i, key := registerHA(t, st, []string{"read", "update"})
	path := "/api/v1/restart"
	get := func(h map[string]string) (int, string) {
		resp, text := callWith(t, ts, "GET", path, key, "", h)
		return resp.StatusCode, text
	}
	me := func(h map[string]string) []string {
		_, text := callWith(t, ts, "GET", "/api/v1/me", key, "", h)
		var v struct {
			Capabilities []string `json:"capabilities"`
		}
		json.Unmarshal([]byte(text), &v)
		return v.Capabilities
	}
	for _, h := range []map[string]string{nil, as(haAnna, LevelAdmin)} {
		if code, text := get(h); code != 200 {
			t.Errorf("GET with update in the maximum, %v: %d %s", h, code, text)
		}
		if got := me(h); !slices.Equal(got, []string{"read", "restart", "update"}) {
			t.Errorf("GET /api/v1/me with update in the maximum, %v: %v", h, got)
		}
	}
	if code, text := get(as(haAnna, LevelControl)); code != 403 || errorOf(text) != `capability "restart" required` {
		t.Errorf("GET at control, which leaves no update: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/capabilities/restart", "secret", `{"disabled":true}`); code != 200 {
		t.Fatalf("restart disabled: %d %s", code, text)
	}
	for _, h := range []map[string]string{nil, as(haAnna, LevelAdmin)} {
		for _, m := range []string{"GET", "POST"} {
			if resp, text := callWith(t, ts, m, path, key, "{}", h); resp.StatusCode != 403 || errorOf(text) != `capability "restart" required` {
				t.Errorf("%s with update in the maximum, restart disabled, %v: %d %s", m, h, resp.StatusCode, text)
			}
		}
		if got := me(h); !slices.Equal(got, []string{"read", "update"}) {
			t.Errorf("GET /api/v1/me with update in the maximum, restart disabled, %v: %v", h, got)
		}
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/capabilities/restart", "secret", `{"disabled":false}`); code != 200 {
		t.Fatalf("restart enabled: %d %s", code, text)
	}
	setMax := func(caps []string) {
		t.Helper()
		if _, err := st.SetIntegration(t.Context(), i.UUID, func(i *store.Integration) error { i.MaxCaps = caps; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	setMax([]string{"read", "reboot"})
	for _, h := range []map[string]string{nil, as(haAnna, LevelAdmin)} {
		if code, text := get(h); code != 200 {
			t.Errorf("GET with reboot in the maximum, %v: %d %s", h, code, text)
		}
		if resp, text := callWith(t, ts, "POST", "/api/v1/update", key, "{}", h); resp.StatusCode != 403 || errorOf(text) != `capability "update" required` {
			t.Errorf("POST /api/v1/update with reboot in the maximum, %v: %d %s", h, resp.StatusCode, text)
		}
	}
	setMax([]string{"read"})
	for _, h := range []map[string]string{nil, as(haAnna, LevelAdmin)} {
		if code, text := get(h); code != 403 || errorOf(text) != `capability "restart" required` {
			t.Errorf("GET with neither in the maximum, %v: %d %s", h, code, text)
		}
		if got := me(h); !slices.Equal(got, []string{"read"}) {
			t.Errorf("GET /api/v1/me with neither in the maximum, %v: %v", h, got)
		}
	}
}

// The includes name known capabilities, one step each (what an included
// capability includes is not taken, so none includes again); update and
// reboot include restart, and reboot not update (D40-A); the web UI's
// CAP_INCLUDES (ui/src/model/cap.ts), which shows them, is the same.
func TestIncludes(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join("ui", "src", "model", "cap.ts"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`CAP_INCLUDES: Record<string, string\[\]> = \{([^}]*)\}`).FindSubmatch(src)
	if m == nil {
		t.Fatal("ui/src/model/cap.ts has no CAP_INCLUDES")
	}
	ui := map[string][]string{}
	for _, e := range regexp.MustCompile(`"?([a-z.]+)"?: \[([^\]]*)\]`).FindAllSubmatch(m[1], -1) {
		for _, c := range regexp.MustCompile(`"([a-z.]+)"`).FindAllSubmatch(e[2], -1) {
			ui[string(e[1])] = append(ui[string(e[1])], string(c[1]))
		}
	}
	if !maps.EqualFunc(ui, includes, slices.Equal) {
		t.Errorf("the web UI's CAP_INCLUDES %v, the server's includes %v", ui, includes)
	}
	for holder, more := range includes {
		if !validCapability(holder) {
			t.Errorf("%q includes, but is no capability", holder)
		}
		for _, c := range more {
			if !validCapability(c) || c == holder {
				t.Errorf("%q includes %q", holder, c)
			}
			if _, again := includes[c]; again {
				t.Errorf("%q includes %q, which includes again", holder, c)
			}
		}
	}
	if !slices.Equal(includes["update"], []string{"restart"}) || !slices.Equal(includes["reboot"], []string{"restart"}) {
		t.Errorf("includes %v, want update and reboot to include restart alone", includes)
	}
	if !slices.Equal(includes["cubes"], []string{"discover"}) {
		t.Errorf("includes %v, want cubes to include discover", includes)
	}
}

// Without a service manager that starts the server again, while an
// update runs, and when the restart cannot be started, the API says why
// and restarts nothing. Each cause cmd/massimo names has its code and
// its English as before the codes, in GET's blocked and blocked_code as
// the POST meets them (AP BlockedCauses, D4-A); a cause it does not name
// is restart_unavailable with its own text, and none restart_unavailable
// with the code's.
func TestRestartBlocked(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	ts := startServer(t, withOptions(opts)).ts
	path := "/api/v1/restart"
	code, text := callAPI(t, ts, "GET", path, "secret", "")
	if v := testkit.DecodeJSON[restartView](t, text); code != 200 || v.Available || v.By != "" || v.Blocked != "no service manager would start this server again" || v.BlockedCode != "restart_unavailable" {
		t.Fatalf("no restart configured: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 409 || errorOf(text) != "no service manager would start this server again" ||
		!refusalHas(t, text, "restart_unavailable", "null") {
		t.Fatalf("POST without a restart: %d %s", code, text)
	}

	for _, c := range []struct {
		name       string
		blocked    error
		code, text string
	}{
		{"switched off", ErrRestartSwitchedOff, "restart_switched_off", "the restart is switched off (-restart off)"},
		{"no service manager", ErrRestartNoServiceManager, "restart_no_service_manager",
			"no service manager would start this server again (in a terminal, or under one massimo does not know: -restart exit if it restarts serve)"},
		{"a job object", ErrRestartJobObject, "restart_job_object",
			"the server runs in a job object that would end massimo service restart with it; restart the service from an administrator prompt (massimo service restart)"},
		{"a cause not named", errors.New("the restart is held for a reason of its own"), "restart_unavailable", "the restart is held for a reason of its own"},
		{"no cause", nil, "restart_unavailable", "no service manager would start this server again"},
	} {
		opts := storeOptions(t, t.TempDir(), "secret")
		opts.Restart = RestartOptions{Blocked: c.blocked, Restart: func() error { t.Error("restarted"); return nil }}
		ts := startServer(t, withOptions(opts)).ts
		code, text := callAPI(t, ts, "GET", path, "secret", "")
		if v := testkit.DecodeJSON[restartView](t, text); code != 200 || v.Available || v.By != "" || v.Blocked != c.text || v.BlockedCode != c.code || v.BlockedParams != nil {
			t.Errorf("GET, %s: %d %s; want blocked %q, %s", c.name, code, text, c.text, c.code)
		}
		if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 409 || errorOf(text) != c.text || !refusalHas(t, text, c.code, "null") {
			t.Errorf("POST, %s: %d %s; want 409 %q, %s", c.name, code, text, c.text, c.code)
		}
	}

	status := filepath.Join(t.TempDir(), "status.json")
	if err := update.WriteStatus(status, update.Status{State: "installing", To: "v0.1.0-alpha.10", Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	c := &restartCounter{}
	opts = storeOptions(t, t.TempDir(), "secret")
	opts.Restart = RestartOptions{By: "launchd", Restart: c.restart}
	opts.Update = UpdateOptions{Status: status}
	ts = startServer(t, withOptions(opts)).ts
	if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 409 || errorOf(text) != "an update is running, and it restarts the server itself" || c.calls.Load() != 0 ||
		!refusalHas(t, text, "update_running", "null") {
		t.Fatalf("during an update: %d %s", code, text)
	}

	c = &restartCounter{err: errors.New("start C:\\Program Files\\Massimo\\massimo.exe: access denied")}
	opts = storeOptions(t, t.TempDir(), "secret")
	opts.Restart = RestartOptions{By: "windows", Restart: c.restart}
	ts = startServer(t, withOptions(opts)).ts
	for i := 1; i <= 2; i++ {
		if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 500 || !strings.Contains(errorOf(text), "access denied") || c.calls.Load() != int32(i) {
			t.Fatalf("a restart that fails, %d: %d %s", i, code, text)
		}
	}
}

// An open server restarts only for a request from the box itself: a
// loopback peer without a forwarding header. Anyone else, the LAN and a
// reverse proxy's client, is refused with the reason, and another
// site's page is refused before that; through a proxy it does not
// trust, the open server answers nothing at all.
func TestRestartOpenServer(t *testing.T) {
	t.Parallel()
	c := &restartCounter{}
	opts := storeOptions(t, t.TempDir(), "")
	opts.Restart = RestartOptions{By: "exit", Restart: c.restart}
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	trusted, err := ParseTrustedProxies("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	opts = storeOptions(t, t.TempDir(), "")
	opts.Restart = RestartOptions{By: "exit", Restart: c.restart}
	opts.TrustedProxies = trusted
	proxied := startServer(t, withOptions(opts)).ts
	path := "/api/v1/restart"
	for _, h := range []map[string]string{{"X-Forwarded-For": "192.168.1.20"}, {"X-Real-IP": "192.168.1.20"}, {"Forwarded": "for=192.168.1.20"}} {
		for _, m := range []string{"GET", "POST"} {
			if code, text := sendWith(t, ts, m, path, "{}", h); code != 403 || errorOf(text) != openRefused {
				t.Errorf("%s %v, a proxy not trusted: %d %s", m, h, code, text)
			}
		}
		if code, text := sendWith(t, proxied, "GET", path, "", h); code != 200 || testkit.DecodeJSON[restartView](t, text).Available || testkit.DecodeJSON[restartView](t, text).Blocked != openRestartRefused {
			t.Errorf("GET %v, a trusted proxy: %d %s", h, code, text)
		}
		if code, text := sendWith(t, proxied, "POST", path, "{}", h); code != 403 || errorOf(text) != openRestartRefused || !refusalHas(t, text, "restart_open", "null") {
			t.Errorf("POST %v, a trusted proxy: %d %s", h, code, text)
		}
	}
	if code, text := sendWith(t, ts, "POST", path, "{}", map[string]string{"Sec-Fetch-Site": "cross-site", "Content-Type": "text/plain"}); code != 403 || errorOf(text) != "cross-origin request refused" {
		t.Errorf("another site's page: %d %s", code, text)
	}
	req := httptest.NewRequest("POST", path, strings.NewReader("{}"))
	req.RemoteAddr = "192.168.1.20:50000"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 403 || errorOf(rec.Body.String()) != openRestartRefused || !refusalHas(t, rec.Body.String(), "restart_open", "null") {
		t.Errorf("from the LAN: %d %s", rec.Code, rec.Body.String())
	}
	if c.calls.Load() != 0 {
		t.Fatalf("restarted %d times by refused requests", c.calls.Load())
	}
	if code, text := sendWith(t, ts, "POST", path, "{}", nil); code != 202 || c.calls.Load() != 1 {
		t.Fatalf("from the box: %d %s", code, text)
	}
}

// A request from the box itself has a loopback peer and no forwarding
// header.
func TestFromTheBox(t *testing.T) {
	t.Parallel()
	for addr, want := range map[string]bool{"127.0.0.1:5000": true, "[::1]:5000": true, "[::ffff:127.0.0.1]:5000": true, "127.0.0.53:5000": true,
		"192.168.1.20:5000": false, "10.0.0.1:5000": false, "[fe80::1]:5000": false, "nonsense": false} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = addr
		if got := fromTheBox(r); got != want {
			t.Errorf("%s: %v", addr, got)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	if fromTheBox(r) {
		t.Error("a proxied request counted as the box's")
	}
}

// POST /api/v1/reload reads the settings file again through what
// cmd/massimo hands the server: for a holder of restart it answers what
// changed, what waits for the next start and what that start refuses,
// GET /api/v1/restart then names the file, when it was read and what the
// next start refuses, the restart still offered (AP ReloadChecks, D8-B),
// the request is an audit row and no command, and the Cube is sent
// nothing; a read that finds nothing refused clears it from GET. Without
// restart it is refused, and a server without a reloader says it reads
// no file.
func TestReloadRoute(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	r := startServer(t, withOptions(opts))
	fc, ts, s := r.fc, r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	st := s.opts.Store
	manager := userToken(t, st, "manager1", store.RoleManager)
	operator := userToken(t, st, "operator1", store.RoleOperator)
	path := "/api/v1/reload"
	if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 409 || errorOf(text) != "this server reads no settings file" || !refusalHas(t, text, "reload_no_settings_file", "null") {
		t.Fatalf("without a reloader: %d %s", code, text)
	}
	at := time.Date(2026, 11, 8, 19, 52, 0, 0, time.UTC)
	calls := 0
	// What cmd/massimo's reload finds the next start refuses, and keeps.
	refused := []Refusal{{Settings: []string{"MASSIMO_HSTS"}, Error: `-hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more`}}
	s.SetReloader("/etc/massimo/env", func(context.Context) (ReloadResult, error) {
		calls++
		s.SetSettingsRead(at)
		s.SetRefused(refused)
		return ReloadResult{Changed: []string{"MASSIMO_LISTEN", "MASSIMO_HSTS"}, Pending: []string{"MASSIMO_HSTS", "MASSIMO_LISTEN"}, Refused: refused, ReadAt: at}, nil
	})
	received := cubewatch.Lines(fc)
	before := received.Mark()
	code, text := callAPI(t, ts, "POST", path, manager, "{}")
	var res ReloadResult
	if err := json.Unmarshal([]byte(text), &res); err != nil || code != 200 || calls != 1 ||
		strings.Join(res.Changed, ",") != "MASSIMO_LISTEN,MASSIMO_HSTS" || strings.Join(res.Pending, ",") != "MASSIMO_HSTS,MASSIMO_LISTEN" ||
		!sameRefusals(res.Refused, refused) || !res.ReadAt.Equal(at) {
		t.Fatalf("POST as manager: %d %s (%d calls)", code, text, calls)
	}
	_, text = callAPI(t, ts, "GET", "/api/v1/restart", "secret", "")
	if v := testkit.DecodeJSON[restartView](t, text); v.File != "/etc/massimo/env" || v.ReadAt == nil || !v.ReadAt.Equal(at) || !sameRefusals(v.Refused, refused) {
		t.Fatalf("GET /api/v1/restart: %s", text)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "server.reload" || rows[0].User != "manager1" {
		t.Fatalf("audit %+v", rows)
	}
	if code, text := callAPI(t, ts, "POST", path, operator, "{}"); code != 403 || errorOf(text) != `capability "restart" required` {
		t.Fatalf("as operator: %d %s", code, text)
	}
	// A good read clears it: GET then has none at all.
	s.SetReloader("/etc/massimo/env", func(context.Context) (ReloadResult, error) {
		s.SetRefused([]Refusal{})
		return ReloadResult{Changed: []string{"MASSIMO_HSTS"}, Pending: []string{"MASSIMO_LISTEN"}, Refused: []Refusal{}, ReadAt: at}, nil
	})
	if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 200 || !strings.Contains(text, `"refused": []`) {
		t.Fatalf("a good read: %d %s", code, text)
	}
	if _, text := callAPI(t, ts, "GET", "/api/v1/restart", "secret", ""); strings.Contains(text, "refused") {
		t.Fatalf("GET /api/v1/restart after a good read: %s", text)
	}
	// A read that fails: 500, its error the reason, with the code of the
	// file's refusal where it is one, and the text alone where the server
	// knows no kind of it (AP ErrorCauses, D6-A).
	for _, c := range []struct {
		err    error
		params string
	}{
		{errors.New("permission denied"), `{"reason":{"error":"permission denied"}}`},
		{&env.FileError{Path: "/etc/massimo/env", Line: 3, Err: env.ErrNotKeyValue},
			`{"reason":{"code":"settings_file_not_key_value","error":"/etc/massimo/env:3: expected KEY=VALUE",` +
				`"params":{"line":3,"path":"/etc/massimo/env"}}}`},
	} {
		s.SetReloader("/etc/massimo/env", func(context.Context) (ReloadResult, error) {
			return ReloadResult{}, c.err
		})
		if code, text := callAPI(t, ts, "POST", path, "secret", "{}"); code != 500 || errorOf(text) != "reading the settings file: "+c.err.Error() ||
			!refusalHas(t, text, "settings_reload_failed", c.params) {
			t.Fatalf("a file that cannot be read: %d %s", code, text)
		}
	}
	if got := received.Since(before, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("the reload sent the Cube %v", got)
	}
}
