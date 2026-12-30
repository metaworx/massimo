// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// theMaintenanceKey is the maintenance key of the tests' mode.
const theMaintenanceKey = "the-maintenance-key-of-a-test"

// maintenanceOn switches the mode on, its key for the user name, "" for a
// mode without a key.
func maintenanceOn(t *testing.T, st *store.Store, name string) {
	t.Helper()
	m := store.Maintenance{Since: time.Now(), By: store.RemoteCLI}
	if name != "" {
		u, ok, err := st.User(t.Context(), name)
		if err != nil || !ok {
			t.Fatalf("user %s: %v %v", name, ok, err)
		}
		m.User, m.KeyHash = u.UUID, store.HashToken(theMaintenanceKey)
	}
	if _, err := st.SetMaintenance(t.Context(), m); err != nil {
		t.Fatal(err)
	}
}

// maintenanceCodeOf is the code of a JSON error body.
func maintenanceCodeOf(body string) string {
	var e struct {
		Code string `json:"code"`
	}
	json.Unmarshal([]byte(body), &e)
	return e.Code
}

// wantShut fails the test unless the mode refused the request.
func wantShut(t *testing.T, what string, status int, body string) {
	t.Helper()
	if status != 503 || maintenanceCodeOf(body) != "maintenance" {
		t.Errorf("%s: %d %s, want 503 maintenance", what, status, body)
	}
}

// enterMaintenance sends a key to the entry and returns the status and
// the session's token.
func enterMaintenance(t *testing.T, ts *httptest.Server, key string) (int, string, string) {
	t.Helper()
	status, body := callAPI(t, ts, "POST", "/api/v1/maintenance/enter", "", `{"key":"`+key+`"}`)
	var a struct {
		Token string `json:"token"`
	}
	json.Unmarshal([]byte(body), &a)
	return status, a.Token, body
}

// Every route of the table answers 503 while the mode is on, whoever
// asks, but for the ones that only close a door and the entry.
func TestMaintenanceShutsEveryRoute(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	key := userToken(t, st, "anna", store.RoleOwner)
	session := signedIn(t, st, "anna")
	maintenanceOn(t, st, "anna")
	open := 0
	for _, rt := range registeredRoutes(t) {
		pattern := rt.method + " " + rt.path
		for _, bearer := range []string{"", key, session, "no-token-of-anyone"} {
			status, body := callAPI(t, r.ts, rt.method, fillRoute(rt.path), bearer, "")
			if maintenanceOpen[pattern] {
				if status == 503 {
					t.Errorf("%s: shut: %s", pattern, body)
				}
				open++
				break
			}
			wantShut(t, pattern, status, body)
		}
	}
	if open != len(maintenanceOpen) {
		t.Errorf("%d of the %d open routes are registered", open, len(maintenanceOpen))
	}
}

// Sessions and keys are refused, not ended; a ticket taken before opens
// no stream; off, all of them work again.
func TestMaintenanceRefusesAndDoesNotEnd(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	key := userToken(t, st, "anna", store.RoleOwner)
	session := signedIn(t, st, "anna")
	ticket := ticketFor(t, r.ts, session, "KEQ0000100")
	maintenanceOn(t, st, "anna")
	for _, bearer := range []string{key, session} {
		status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", bearer, "")
		wantShut(t, "while on", status, body)
	}
	status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+ticket, "", "")
	wantShut(t, "a ticket of before", status, body)
	if _, _, err := st.ClearMaintenance(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, bearer := range []string{key, session} {
		if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", bearer, ""); status != 200 {
			t.Errorf("after off: %d %s", status, body)
		}
	}
}

// The maintenance key opens a session each time it is entered; that
// session is let in and switches the mode off, which ends every session
// the key opened; nobody else switches it off.
func TestMaintenanceKey(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	other := userToken(t, st, "anna", store.RoleOwner)
	if status, _, body := enterMaintenance(t, r.ts, theMaintenanceKey); status != 401 {
		t.Errorf("a key while off: %d %s", status, body)
	}
	maintenanceOn(t, st, "anna")
	status, first, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if status != 200 || first == "" {
		t.Fatalf("enter: %d %s", status, body)
	}
	status, second, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if status != 200 || second == "" || second == first {
		t.Fatalf("enter again: %d %s", status, body)
	}
	for _, bearer := range []string{first, second} {
		if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", bearer, ""); status != 200 {
			t.Errorf("a session of the key: %d %s", status, body)
		}
	}
	m, err := st.Maintenance(t.Context())
	if err != nil || len(m.Sessions) != 2 {
		t.Fatalf("sessions noted: %+v %v", m.Sessions, err)
	}
	// the key itself is in no setting and no audit row
	raw, _, _ := st.Setting(t.Context(), store.MaintenanceKey)
	if strings.Contains(string(raw), theMaintenanceKey) {
		t.Error("the setting holds the key")
	}
	for _, row := range auditRows(t, r.ts, first, "?limit=1000") {
		if strings.Contains(string(row.Detail), theMaintenanceKey) {
			t.Errorf("an audit row holds the key: %s", row.Detail)
		}
	}
	status, body = callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", other, "")
	wantShut(t, "off by another key", status, body)
	status, body = callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", signedIn(t, st, "anna"), "")
	wantShut(t, "off by a session of the key's user that the key did not open", status, body)
	if status, body := callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", "secret", ""); status != 403 {
		t.Errorf("off by the settings file's key: %d %s", status, body)
	}
	if status, body := callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", second, ""); status != 200 {
		t.Fatalf("off: %d %s", status, body)
	}
	for _, bearer := range []string{first, second} {
		if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", bearer, ""); status != 401 {
			t.Errorf("a session of the key after off: %d %s", status, body)
		}
	}
	if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", other, ""); status != 200 {
		t.Errorf("another key after off: %d %s", status, body)
	}
	if status, body := callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", other, ""); status != 403 {
		t.Errorf("off while off: %d %s", status, body)
	}
}

// A session the maintenance key opened makes nothing that outlives the
// mode: no handover, no API key, no sign-in's session.
func TestMaintenanceSessionMakesNothing(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	_, anna := keyWithPassword(t, st, "anna", store.RoleOwner, "anna-pass-1")
	signedIn(t, st, "anna")
	sessions := func() int {
		t.Helper()
		toks, err := st.Tokens(t.Context(), anna.ID)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, tok := range toks {
			if tok.Kind == store.TokenSession && tok.DeletedAt.IsZero() {
				n++
			}
		}
		return n
	}
	before := sessions()
	maintenanceOn(t, st, "anna")
	_, session, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if session == "" {
		t.Fatalf("enter: %s", body)
	}
	refused := func(method, path, body string) {
		t.Helper()
		status, got := callAPI(t, r.ts, method, path, session, body)
		if status != 403 || maintenanceCodeOf(got) != "maintenance_session" {
			t.Errorf("%s %s: %d %s, want 403 maintenance_session", method, path, status, got)
		}
	}
	for pattern, shut := range credentialRoutes {
		if shut {
			method, path, _ := strings.Cut(pattern, " ")
			refused(method, fillRoute(path), "")
		}
	}
	refused("POST", "/api/v1/users/anna/tokens", `{"label":"after"}`)
	refused("POST", "/api/v1/login", `{"user":"anna","password":"anna-pass-1"}`)
	// the password's proof is not a session: it is given
	if status, got := callAPI(t, r.ts, "POST", "/api/v1/login", session, `{"user":"anna","password":"anna-pass-1","purpose":"proof"}`); status != 200 {
		t.Errorf("a proof: %d %s", status, got)
	}
	if status, got := callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", session, ""); status != 200 {
		t.Fatalf("off: %d %s", status, got)
	}
	if n := sessions(); n != before {
		t.Errorf("%d sessions after off, %d before the mode", n, before)
	}
}

// A code step opened before the mode and answered with a session of the
// maintenance key is refused before anything is written: no password, no
// session, and the step and its one-time code serve after the mode.
func TestMaintenanceSessionAnswersNoCodeStep(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	step := r.passwordStepWith(t, "nina", code)
	maintenanceOn(t, r.st, "olga")
	status, session, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if status != 200 {
		t.Fatalf("enter: %d %s", status, body)
	}
	status, body = callAPI(t, r.ts, "POST", "/api/v1/login/second", session,
		`{"pending":"`+step.Pending+`","password":"`+chosenPassword+`"}`)
	if status != 403 || maintenanceCodeOf(body) != "maintenance_session" {
		t.Errorf("the password: %d %s, want 403 maintenance_session", status, body)
	}
	if r.user(t, "nina").HasPassword {
		t.Error("nina has a password")
	}
	if toks, err := r.st.Tokens(t.Context(), nina.ID); err != nil || len(toks) != 0 {
		t.Errorf("sessions of nina: %d %v", len(toks), err)
	}
	if _, right, _, err := r.st.JudgeSetupCode(t.Context(), nina.ID, code, false); err != nil || !right {
		t.Errorf("the code is not usable: %v %v", right, err)
	}
	maintenanceEnds(t, r.st)
	r.wantSession(t, "after the mode", r.choose(t, step, typed), false)
}

// A session of the maintenance key still gets the proof of its own user's
// password through the second factor's step, which a change of that
// user's password or factor asks.
func TestMaintenanceSessionProvesThroughSecondFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "olga", store.RoleOwner)
	maintenanceOn(t, r.st, "olga")
	status, session, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if status != 200 {
		t.Fatalf("enter: %d %s", status, body)
	}
	step := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login", session,
		`{"user":"olga","password":"`+secondPassword+`","purpose":"proof"}`))
	wantPending(t, "the proof", step)
	a := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/second", session,
		`{"pending":"`+step.Pending+`","code":"`+r.code(0)+`"}`))
	if a.status != 200 || a.Proof == "" || a.Token != "" {
		t.Errorf("the code: %d %s, want a proof", a.status, a.text)
	}
}

// Every route whose pattern names a token, a key or a handover says
// whether a session of the maintenance key is refused it.
func TestCredentialRoutesAreClassified(t *testing.T) {
	t.Parallel()
	param := regexp.MustCompile(`\{[^}]*\}`)
	registered := map[string]bool{}
	for _, rt := range registeredRoutes(t) {
		pattern := rt.method + " " + rt.path
		registered[pattern] = true
		path := param.ReplaceAllString(rt.path, "")
		names := strings.Contains(path, "token") || strings.Contains(path, "key") || strings.Contains(path, "handover")
		if _, ok := credentialRoutes[pattern]; names && !ok {
			t.Errorf("%s: not in credentialRoutes (maintenance.go): say whether a maintenance session is refused it", pattern)
		}
	}
	for pattern := range credentialRoutes {
		if !registered[pattern] {
			t.Errorf("%s: in credentialRoutes, not registered", pattern)
		}
	}
}

// Wrong keys count against the address as wrong passwords do.
func TestMaintenanceWrongKeyIsCounted(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	o.AuthFailures = 3
	r := startServer(t, withOptions(o))
	st := r.s.opts.Store
	userToken(t, st, "anna", store.RoleOwner)
	maintenanceOn(t, st, "anna")
	for range 3 {
		if status, _, body := enterMaintenance(t, r.ts, "not-the-key"); status != 401 {
			t.Fatalf("a wrong key: %d %s", status, body)
		}
	}
	if status, _, body := enterMaintenance(t, r.ts, theMaintenanceKey); status != 429 {
		t.Errorf("the key from a locked address: %d %s", status, body)
	}
	// and the locked address is told nothing of the settings file's key
	status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", "secret", "")
	wantShut(t, "the settings file's key, locked", status, body)
}

// Guesses at the settings file's key from the box are counted.
func TestMaintenanceGuessFromTheBoxIsCounted(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	o.AuthFailures = 3
	r := startServer(t, withOptions(o))
	maintenanceOn(t, r.s.opts.Store, "")
	for range 3 {
		status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", "a-guess", "")
		wantShut(t, "a guess", status, body)
	}
	status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", "secret", "")
	wantShut(t, "the key after the guesses", status, body)
}

// The settings file's key is let in from the box itself alone: a loopback
// peer and no header of a proxy's.
func TestMaintenanceSettingsKey(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	proxies, err := ParseTrustedProxies("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	o.TrustedProxies = proxies
	r := startServer(t, withOptions(o))
	st := r.s.opts.Store
	other := userToken(t, st, "anna", store.RoleOwner)
	maintenanceOn(t, st, "anna")
	if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", "secret", ""); status != 200 {
		t.Errorf("from the box: %d %s", status, body)
	}
	status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", other, "")
	wantShut(t, "another key from the box", status, body)
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded", "X-Forwarded-Proto", "Via", "CF-Connecting-IP", "True-Client-IP", "X-Forwarded-Server"} {
		for _, value := range []string{"127.0.0.1", ""} {
			resp, body := testkit.Request(t, r.ts.URL, "GET", "/api/v1/cubes", "secret", "", testkit.WithHeaders(map[string]string{header: value}))
			wantShut(t, header+" "+value, resp.StatusCode, body)
		}
	}
	for _, c := range []struct {
		peer string
		want int
	}{{"127.0.0.1:4000", 200}, {"[::1]:4000", 200}, {"[::ffff:127.0.0.1]:4000", 200}, {"192.0.2.10:4000", 503}, {"192.168.1.20:4000", 503}, {"[2001:db8::1]:4000", 503}, {"@", 503}} {
		// Built by hand, not through testkit.Request: the peer's address is the test's to set
		req := httptest.NewRequest(http.MethodGet, "/api/v1/cubes", nil)
		req.RemoteAddr = c.peer
		req.Header.Set("Authorization", "Bearer secret")
		rec := httptest.NewRecorder()
		r.s.Handler().ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("from %s: %d %s, want %d", c.peer, rec.Code, rec.Body, c.want)
		}
	}
}

// The mode holds on an open server, whose healthz says so while it is on.
func TestMaintenanceOpenServer(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	health := func() bool {
		t.Helper()
		_, body := callAPI(t, r.ts, "GET", "/healthz", "", "")
		var h map[string]any
		if err := json.Unmarshal([]byte(body), &h); err != nil {
			t.Fatal(err)
		}
		on, there := h["maintenance"]
		if there && on != true {
			t.Errorf("healthz: maintenance %v", on)
		}
		return there
	}
	if r.s.AuthMode() != "open" || health() {
		t.Fatalf("mode %s before", r.s.AuthMode())
	}
	maintenanceOn(t, r.s.opts.Store, "")
	for _, c := range [][3]string{{"GET", "/api/v1/cubes", ""}, {"POST", "/api/v1/users", `{"name":"anna","role":"owner"}`}, {"POST", "/api/v1/login", `{"user":"a","password":"b"}`}} {
		status, body := callAPI(t, r.ts, c[0], c[1], "", c[2])
		wantShut(t, c[1], status, body)
	}
	if !health() {
		t.Error("healthz does not say the mode")
	}
	if _, _, err := r.s.opts.Store.ClearMaintenance(t.Context()); err != nil {
		t.Fatal(err)
	}
	if status, body := callAPI(t, r.ts, "GET", "/api/v1/cubes", "", ""); status != 200 || health() {
		t.Errorf("after off: %d %s", status, body)
	}
}

// A start with the mode on writes a warning, an alert that the mode going
// off settles.
func TestMaintenanceStartAlert(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	maintenanceOn(t, o.Store, "")
	r := startServer(t, withOptions(o))
	kinds := func() []string {
		t.Helper()
		status, body := callAPI(t, r.ts, "GET", "/api/v1/log/alerts", "secret", "")
		if status != 200 {
			t.Fatalf("alerts: %d %s", status, body)
		}
		var v logAlertsView
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, a := range v.Alerts {
			out = append(out, a.Kind)
		}
		return out
	}
	if got := kinds(); !slices.Contains(got, "maintenance") {
		t.Fatalf("alerts %v", got)
	}
	if _, _, err := r.s.opts.Store.ClearMaintenance(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := r.s.opts.Store.InsertEvent(t.Context(), CommandLineMaintenanceOff()); err != nil {
		t.Fatal(err)
	}
	if got := kinds(); slices.Contains(got, "maintenance") {
		t.Errorf("alerts after off %v", got)
	}
}

// /healthz says maintenance_key false for a mode without a key on a server
// an app carries, which no key ends; a mode with one says nothing of a key
// there, and a box, whose command line ends its mode, never does (AP
// IncidentTools v1.2, Block 12).
func TestMaintenanceHealthSaysNoKey(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		phone bool
		user  string
		want  bool
	}{
		{"a phone's mode without a key", true, "", true},
		{"a phone's mode with a key", true, "anna", false},
		{"a box's mode without a key", false, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			o := storeOptions(t, t.TempDir(), "")
			o.NoMaintenanceSwitch = c.phone
			r := startServer(t, withOptions(o))
			if c.user != "" {
				userToken(t, r.s.opts.Store, c.user, store.RoleOwner)
			}
			maintenanceOn(t, r.s.opts.Store, c.user)
			_, body := callAPI(t, r.ts, "GET", "/healthz", "", "")
			var h map[string]any
			if err := json.Unmarshal([]byte(body), &h); err != nil {
				t.Fatal(err)
			}
			if got, there := h["maintenance_key"]; h["maintenance"] != true || there != c.want || there && got != false {
				t.Errorf("healthz: %s", body)
			}
		})
	}
}
