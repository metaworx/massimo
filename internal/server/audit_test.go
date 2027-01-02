// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// auditRows reads GET /api/v1/audit with a query.
func auditRows(t *testing.T, ts *httptest.Server, token, query string) []auditView {
	t.Helper()
	code, text := callAPI(t, ts, "GET", "/api/v1/audit"+query, token, "")
	if code != 200 {
		t.Fatalf("audit: %d %s", code, text)
	}
	var rows []auditView
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func detailOf(t *testing.T, row auditView) map[string]any {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(row.Detail, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// Every route that changes something names an action and leaves a row
// with the caller, the Cube, the target and how it went; the reads and
// the stream ticket leave none.
func TestAuditOfEveryWrite(t *testing.T) {
	t.Parallel()
	// a mailed link's redeem has a row of its own where it succeeds alone:
	// the reset link's act here does nothing
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.PublicURL = linkPublic
	opts.linkKinds = map[string]linkKind{store.LinkReset: {life: time.Hour, act: func(*Server, context.Context, *sql.Tx, store.MailLink) error { return nil }}}
	rg := startServer(t, withOptions(opts))
	ts := rg.ts
	// A read and the stream ticket leave no row.
	callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/rooms", "secret", "")
	ticketFor(t, ts, "secret", "KEQ0000100")
	if n := len(auditRows(t, ts, "secret", "?limit=1000")); n != 0 {
		t.Fatalf("a read or a ticket left a row: %d", n)
	}
	routes := registeredRoutes(t)
	sort.SliceStable(routes, func(i, j int) bool {
		di, dj := routes[i].method == "DELETE" && routes[i].path == "/api/v1/cubes/{sn}", routes[j].method == "DELETE" && routes[j].path == "/api/v1/cubes/{sn}"
		return !di && dj
	})
	for _, r := range routes {
		action, ok := actions[r.method+" "+r.path]
		if r.method == "GET" {
			if ok {
				t.Errorf("GET %s has an audit action", r.path)
			}
			continue
		}
		if !ok {
			t.Errorf("%s %s has no audit action", r.method, r.path)
			continue
		}
		bearer := "secret"
		if r.method == "DELETE" && r.path == "/api/v1/me/token" {
			// it revokes its bearer: a key of the bootstrap user's own, not the test's
			code, text := callAPI(t, ts, "POST", "/api/v1/users/"+store.BootstrapUser+"/tokens", "secret", `{"label":"revokes itself"}`)
			var key struct {
				Token string `json:"token"`
			}
			if json.Unmarshal([]byte(text), &key); code != 201 || key.Token == "" {
				t.Fatalf("a key to revoke itself: %d %s", code, text)
			}
			bearer = key.Token
		}
		before := len(auditRows(t, ts, "secret", "?limit=1000"))
		body, want := "{}", action
		switch {
		case r.method == "POST" && r.path == "/api/v1/users":
			body = `{"role":"guest"}`
		case r.method == "POST" && r.path == "/api/v1/password-reset":
			// only a request that is looked up has a row
			body = `{"name":"nobody"}`
		case r.path == "/api/v1/login":
			body, want = `{"user":"nobody","password":"x"}`, "login.failed"
		case r.path == "/api/v1/tokens/revoke":
			// a code that matches nothing is no row of its own: the code of
			// a key of the bootstrap user's own, which it revokes
			code, text := callAPI(t, ts, "POST", "/api/v1/users/"+store.BootstrapUser+"/tokens", "secret", `{"label":"revoked by its code"}`)
			var key struct {
				Token string `json:"token"`
			}
			if json.Unmarshal([]byte(text), &key); code != 201 || key.Token == "" {
				t.Fatalf("a key to revoke by its code: %d %s", code, text)
			}
			before = len(auditRows(t, ts, "secret", "?limit=1000"))
			body = `{"code":"` + store.RevokeCode(key.Token) + `"}`
		case r.path == "/api/v1/mail-links/redeem":
			// a refused redeem is no row of its own: a link that is redeemed
			_, user := keyWithPassword(t, rg.s.opts.Store, "linked", store.RoleViewer, "linked's password 1")
			link, err := rg.s.newMailLink(t.Context(), store.LinkReset, user.ID, "linked@example.org", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			before = len(auditRows(t, ts, "secret", "?limit=1000"))
			body = `{"token":"` + strings.TrimPrefix(link, linkPublic+"#mail=") + `","purpose":"reset"}`
		}
		code, _ := callAPI(t, ts, r.method, fillRoute(r.path), bearer, body)
		rows := auditRows(t, ts, "secret", "?limit=1000")
		if action == "" {
			if len(rows) != before {
				t.Errorf("%s %s left a row", r.method, r.path)
			}
			continue
		}
		if len(rows) != before+1 {
			t.Errorf("%s %s: %d rows, want %d", r.method, r.path, len(rows), before+1)
			continue
		}
		row := rows[0]
		result := store.ResultFailed
		switch {
		case code < 300:
			result = store.ResultOK
		case code == 401 || code == 403 || code == 429:
			result = store.ResultRefused
		}
		if row.Action != want || row.Result != result || row.Remote != "127.0.0.1" {
			t.Errorf("%s %s (%d): row %+v, want action %s result %s", r.method, r.path, code, row, want, result)
		}
		// The sign-ins, the maintenance key's entry, an integration's registration
		// request, a revoke by code and a mailed link's redeem have no caller yet,
		// whatever token they carry; the login
		// by key is its key's user's.
		anonymous := r.path == "/api/v1/login" || strings.HasPrefix(r.path, "/api/v1/login/") && r.path != "/api/v1/login/key" ||
			strings.HasPrefix(r.path, "/api/v1/integrations/requests") || r.path == "/api/v1/tokens/revoke" || r.path == "/api/v1/mail-links/redeem" || r.path == "/api/v1/password-reset" || r.path == "/api/v1/maintenance/enter"
		if !anonymous && row.User != store.BootstrapUser || anonymous && row.User != "" {
			t.Errorf("%s %s: user %q", r.method, r.path, row.User)
		}
		if strings.Contains(r.path, "{sn}") && row.Cube != "KEQ0000100" {
			t.Errorf("%s %s: cube %q", r.method, r.path, row.Cube)
		}
		d := detailOf(t, row)
		// a unit's action is recorded without its key (recordedPath)
		recorded := strings.Replace(r.path, "/actions/{key}", "/actions/…", 1)
		if d["method"] != r.method || d["path"] != fillRoute(recorded) || d["status"] != float64(code) {
			t.Errorf("%s %s: detail %v", r.method, r.path, d)
		}
		if code >= 400 && d["error"] == nil {
			t.Errorf("%s %s: no error in the detail of a %d", r.method, r.path, code)
		}
	}
}

// The rows' targets, the refused ones, the secrets removed, and the
// listing's filters.
func TestAuditDetails(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	st := s.opts.Store
	viewer := userToken(t, st, "vi", store.RoleViewer)
	callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", "secret", `{"mode":"auto"}`)
	callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0A010D/lock", "secret", `{"locked":false}`)
	callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", viewer, `{"mode":"auto"}`)
	callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"Zed","password":"zed-pass-1","role":"viewer"}`)
	callAPI(t, ts, "POST", "/api/v1/roles", "secret", `{"key":"night"}`)
	callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"Zed","password":"wrong"}`)
	callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"zed","password":"zed-pass-1"}`)
	callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", "secret", `{"mode":"turbo"}`)
	rows := auditRows(t, ts, "secret", "")
	if len(rows) != 8 {
		t.Fatalf("%d rows", len(rows))
	}
	for i, want := range []struct {
		action, user, target, result string
	}{
		{"setpoint", store.BootstrapUser, "room:6", store.ResultFailed},
		{"login", "", "user:zed", store.ResultOK},
		{"login.failed", "", "user:zed", store.ResultRefused},
		{"role.add", store.BootstrapUser, "role:night", store.ResultOK},
		{"user.add", store.BootstrapUser, "user:zed", store.ResultOK},
		{"setpoint", "vi", "room:6", store.ResultRefused},
		{"device.lock", store.BootstrapUser, "device:MEQ0000106", store.ResultOK}, // by serial, the path's radio address resolved
		{"setpoint", store.BootstrapUser, "room:6", store.ResultOK},
	} {
		r := rows[i]
		if r.Action != want.action || r.User != want.user || r.Target != want.target || r.Result != want.result {
			t.Errorf("row %d: %+v, want %+v", i, r, want)
		}
	}
	d := detailOf(t, rows[4])
	body, _ := d["body"].(map[string]any)
	if body["password"] != "…" || body["name"] != "Zed" || d["bytes"] == nil {
		t.Fatalf("user.add detail %v", d)
	}
	if d := detailOf(t, rows[0]); !strings.Contains(d["error"].(string), "boost") {
		t.Fatalf("failed setpoint detail %v", d)
	}
	if d := detailOf(t, rows[5]); !strings.Contains(d["error"].(string), "capability") {
		t.Fatalf("refused setpoint detail %v", d)
	}
	if mine := auditRows(t, ts, "secret", "?user=vi"); len(mine) != 1 || mine[0].Action != "setpoint" {
		t.Fatalf("by user: %+v", mine)
	}
	if page := auditRows(t, ts, "secret", "?limit=2"); len(page) != 2 || page[0].ID != rows[0].ID {
		t.Fatalf("limit: %+v", page)
	}
	if older := auditRows(t, ts, "secret", "?before="+rows[0].Time.UTC().Format(time.RFC3339Nano)); len(older) != 7 || older[0].ID != rows[1].ID {
		t.Fatalf("before: %d rows", len(older))
	}
	for _, q := range []string{"?before=yesterday", "?limit=0", "?limit=1001"} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/audit"+q, "secret", ""); code != 400 {
			t.Errorf("%s: %d", q, code)
		}
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/audit", viewer, ""); code != 403 {
		t.Fatalf("a viewer reads the audit: %d", code)
	}
	// A server without a store audits nothing and has no audit route.
	legacy := startServer(t, withOptions(Options{Token: "secret"})).ts
	if code, _ := callAPI(t, legacy, "GET", "/api/v1/audit", "secret", ""); code != 503 {
		t.Fatalf("audit without a store: %d", code)
	}
}

// countingBody counts the bytes the server reads of a request body.
type countingBody struct {
	r io.Reader
	n *atomic.Int64
}

func (b countingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.n.Add(int64(n))
	return n, err
}

func (b countingBody) Close() error { return nil }

// Requests refused before anyone is known, without a token, with a
// wrong one or from a locked-out address, leave one audit row per
// address and minute with their count, written when the minute ends (here:
// when the server stops), and none of their bodies is read. Only the
// wrong tokens count toward the lockout: the tenth, the twentieth
// request, locks the address out for the last ten.
func TestRefusedRequestsAuditedPerMinute(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	rg := startServer(t, withOptions(opts), withCubes())
	s := rg.s
	var read atomic.Int64
	body := strings.Repeat(`{"mode":"auto"}`, 1000)
	codes := map[int]int{}
	for i := 0; i < 30; i++ {
		r := httptest.NewRequest("PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", countingBody{strings.NewReader(body), &read})
		r.RemoteAddr = "192.0.2.10:4321"
		if i%2 == 1 {
			r.Header.Set("Authorization", "Bearer wrong")
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		codes[w.Code]++
	}
	if codes[401] != 20 || codes[429] != 10 {
		t.Fatalf("answers %v, want twenty 401 and ten 429", codes)
	}
	if n := read.Load(); n != 0 {
		t.Errorf("%d bytes of refused bodies read", n)
	}
	// A refusal's row is written as its minute ends, by the request that
	// comes after it or by the stop, never before: none yet.
	if rows, _ := opts.Store.AuditList(t.Context(), time.Time{}, 100, ""); len(rows) != 0 {
		t.Errorf("%d audit rows within the minute, want none until it ends", len(rows))
	}
	rg.stop()
	rows, err := opts.Store.AuditList(t.Context(), time.Time{}, 100, "")
	if err != nil || len(rows) != 1 {
		t.Fatalf("%d audit rows, want one: %v", len(rows), err)
	}
	row := rows[0]
	var d map[string]any
	json.Unmarshal(row.Detail, &d)
	statuses, _ := d["statuses"].(map[string]any)
	if row.Result != store.ResultRefused || row.Remote != "192.0.2.10" || row.Action != "setpoint" || row.Cube != "KEQ0000100" || row.EffectiveUserID != 0 ||
		d["count"] != float64(30) || statuses["401"] != float64(20) || statuses["429"] != float64(10) || d["body"] != nil || d["bytes"] != nil {
		t.Fatalf("row %+v, detail %v", row, d)
	}
}

// A row of refused requests is written at the address's next refusal
// after its minute, and when more addresses are open than the limit,
// the oldest first.
func TestRefusalAuditWindows(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 11, 7, 8, 0, 0, 0, time.UTC))
	var written []refusal
	var mu sync.Mutex
	ra := newRefusalAudit(func(f refusal) { mu.Lock(); written = append(written, f); mu.Unlock() })
	ra.now, ra.max = clock.Now, 2
	defer ra.close()
	rows := func() []refusal {
		mu.Lock()
		defer mu.Unlock()
		return append([]refusal(nil), written...)
	}
	open := func() int {
		ra.mu.Lock()
		defer ra.mu.Unlock()
		return len(ra.open)
	}
	r := httptest.NewRequest("POST", "/api/v1/users", nil)
	for i := 0; i < 3; i++ {
		ra.note(r, "POST /api/v1/users", "user.add", "192.0.2.10", 401)
	}
	clock.Add(refusalWindow)
	ra.note(r, "POST /api/v1/users", "user.add", "192.0.2.10", 429)
	if got := rows(); len(got) != 1 || got[0].count != 3 || got[0].status != 401 || got[0].remote != "192.0.2.10" {
		t.Fatalf("after the minute: %+v", got)
	}
	// Each address a second later than the one before, so that the
	// oldest is one.
	clock.Add(time.Second)
	ra.note(r, "POST /api/v1/users", "user.add", "192.0.2.11", 401)
	clock.Add(time.Second)
	ra.note(r, "POST /api/v1/users", "user.add", "192.0.2.12", 401) // a third address: the oldest goes
	if got := rows(); len(got) != 2 || got[1].remote != "192.0.2.10" || got[1].count != 1 || got[1].status != 429 || open() != 2 {
		t.Fatalf("over the limit: %+v, %d open", got, open())
	}
}

// A secret field spelt with other capitals is the field all the same, as
// encoding/json reads it, and its value is in no row, at any depth.
func TestAuditRedactsSecretKeyInAnyCase(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`"s3cret"`, `["s3cret"]`, `12`, `null`} {
		if got := redacted([]byte(body)); got != nil {
			t.Errorf("no object, kept: %s", got)
		}
	}
	got := string(redacted([]byte(`{"PassWord":"a-1","name":"n","list":[{"TOKEN":"b-2"}],"Also":"c-3"}`), "also"))
	for _, secret := range []string{"a-1", "b-2", "c-3"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q in %s", secret, got)
		}
	}
	if !strings.Contains(got, `"name":"n"`) {
		t.Errorf("a field that is none went: %s", got)
	}
}

// The server reads a field's name in any letter case, the long s for s
// among them, and the audit's rows and the log keep a secret spelt so no
// more than one spelt as documented.
func TestASecretSpeltInOtherLettersIsKeptNowhere(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := rg.ts, rg.s.opts.Store
	const added, changed, wrong = "placeholder-added-1", "placeholder-changed-2", "placeholder-wrong-3"
	if code, text := callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"cara","role":"viewer","Password":"`+added+`"}`); code != 201 {
		t.Fatalf("the user added: %d %s", code, text)
	}
	signIn := func(want int, field, password string) {
		t.Helper()
		if code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"cara","`+field+`":"`+password+`"}`); code != want {
			t.Fatalf("sign-in with %s: %d %s", field, code, text)
		}
	}
	signIn(200, "pa\u017f\u017fword", added)
	signIn(401, "PassWord", wrong)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/cara", "secret", `{"PASSWORD":"`+changed+`"}`); code != 200 {
		t.Fatalf("the password changed: %d %s", code, text)
	}
	signIn(200, "PASSWORD", changed)
	var audit string
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, audit = callAPI(t, ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(audit, `"/api/v1/login"`) >= 3 && strings.Contains(audit, `"/api/v1/users/cara"`)
	})
	if err := st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, log := callAPI(t, ts, "GET", "/api/v1/log?limit=200", "secret", "")
	everything := storeText(t, st)
	for _, secret := range []string{added, changed, wrong} {
		for where, text := range map[string]string{"the audit": audit, "the log": log, "the store": everything} {
			if strings.Contains(text, secret) {
				t.Errorf("%q is in %s", secret, where)
			}
		}
	}
}

// A secret field's name is matched as encoding/json matches it to a field:
// in any letter case, the long s for s and the Kelvin sign for k. A route's
// own secret is one there alone.
func TestRedactionMatchesNamesAsDecodingDoes(t *testing.T) {
	t.Parallel()
	body := []byte(`{"Password":"zz1","pa\u017f\u017fword":"zz2","to\u212aen":"zz3","a":[{"CLIENT_SECRET":"zz4"}],"endpoint":"kept1","auth":"kept2"}`)
	if got := string(redacted(body)); strings.Contains(got, "zz") || !strings.Contains(got, "kept1") || !strings.Contains(got, "kept2") {
		t.Errorf("redacted %s", got)
	}
	linking := []byte(`{"CONFIRM":"zz1","Pending":"zz2","reque\u017ft":"zz3"}`)
	if got := string(redacted(linking, routeSecrets["POST /api/v1/login/second"]...)); strings.Contains(got, "zz") {
		t.Errorf("an account's link at its first sign-in redacted %s", got)
	}
	got := string(redacted([]byte(`{"ENDPOINT":"zz1","Keys":{"Auth":"zz2","P256DH":"zz3"}}`), routeSecrets["POST /api/v1/me/push"]...))
	if strings.Contains(got, "zz") {
		t.Errorf("a push subscription redacted %s", got)
	}
}
