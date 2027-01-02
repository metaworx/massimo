// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// roleSets are the default roles' capabilities as docs/store.md section
// 6 seeds them; owner has every one.
var roleSets = map[string][]string{
	store.RoleManager:     {"read", "preferences", "notifications", "setpoint", "lock", "configure", "rename", "structure", "pair", "discover", "backup", "restore", "repair", "guests", "restart", "integrations", "backup.retry", "units.read", "units.control"},
	store.RoleOperator:    {"read", "preferences", "notifications", "setpoint", "lock", "configure", "discover", "backup", "units.read", "units.control"},
	store.RoleGuest:       {"read", "setpoint", "units.read"},
	store.RoleViewer:      {"read", "preferences", "notifications", "units.read"},
	store.RoleIntegration: integrationCeiling,
}

// storeOptions are the options of a server over a store in dir with a
// bootstrap token: discovery answers at once, so a run of every route
// stays quick. The password's asks are off (asksOff; AP KeyLife, D40-A),
// as these tests predate them; askingOptions turns them on.
func storeOptions(t *testing.T, dir, token string) Options {
	t.Helper()
	return storeOptionsAt(t, dir, token, nil)
}

// askingOptions are storeOptions with the password's asks on, as every
// server serve builds has them (asks.go; AP KeyLife v1.3, Block 9).
func askingOptions(t *testing.T, dir, token string) Options {
	t.Helper()
	o := storeOptions(t, dir, token)
	o.asksOff = false
	return o
}

// proofFor is a proof of the password of the user of id userID, as the
// sign-in with the purpose proof gives it (issueProof), for the header
// ProofHeader of a request that asks; good once, for 5 minutes of the
// server's ask clock.
func proofFor(t *testing.T, s *Server, userID int64) string {
	t.Helper()
	state, ok, err := s.opts.Store.CurrentPasswordState(t.Context(), userID)
	if err != nil || !ok {
		t.Fatal("no user to prove:", ok, err)
	}
	proof, _ := s.logins.issueProof(userID, state, s.askNow())
	if proof == "" {
		t.Fatal("no proof issued")
	}
	return proof
}

// storeOptionsAt is storeOptions with the store's clock now (nil for the
// real one; storekit.OpenAt), for a test that moves the store's days on:
// an API key's idle limit (AP KeyLife, Block 3).
func storeOptionsAt(t *testing.T, dir, token string, now func() time.Time) Options {
	t.Helper()
	st := storekit.OpenAt(t, dir, now)
	// The fake Cube has a row, as a served Cube has in production, so
	// that the audit can name it; the runtime itself comes from Cubes.
	if _, ok, _ := st.Cube(t.Context(), "KEQ0000100"); !ok {
		if _, err := st.AddCube(t.Context(), store.Cube{Serial: "KEQ0000100", Configured: true, Source: store.SourceEnv}, 0); err != nil {
			t.Fatal(err)
		}
	}
	return Options{Store: st, Token: token, DiscoveryAddr: "127.0.0.1:0", DiscoveryTargets: []string{"127.0.0.1:9"}, DiscoveryWait: 20 * time.Millisecond,
		pushClient: loopbackOnly, pushRetry: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond, 10 * time.Millisecond}, asksOff: true}
}

// userToken adds a user with a role and returns an API key of it.
func userToken(t *testing.T, st *store.Store, name, role string) string {
	t.Helper()
	secret, _ := keyWithPassword(t, st, name, role, "")
	return secret
}

// signedIn returns a session of the user name as a sign-in by a password
// or a provider makes it, made from no key: the bearer that may keep a
// key from the idle limit, which an API key and a session made from one
// may not (AP KeyLife, D9-A, D15-A).
func signedIn(t *testing.T, st *store.Store, name string) string {
	t.Helper()
	u, ok, err := st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	_, secret, err := st.AddToken(t.Context(), u.ID, store.TokenSession, "Firefox", time.Now().Add(SessionLifetime))
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// keySession returns a session made from the API key keyID, as
// POST /api/v1/login/key makes it (its key_id): it counts as the key for
// that key's life (AP KeyLife, D9-A).
func keySession(t *testing.T, st *store.Store, keyID int64) string {
	t.Helper()
	_, secret, err := st.AddKeySession(t.Context(), keyID, "phone", time.Now().Add(SessionLifetime))
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// endToken puts a token's end a second into the past, as a key's end
// date does once it has passed (AP KeyLife, Block 2): TouchToken moves a
// token's end to the one it is given, with a use at the same moment.
func endToken(t *testing.T, st *store.Store, id int64) {
	t.Helper()
	if err := st.TouchToken(t.Context(), id, "", time.Now().Add(-time.Second), ""); err != nil {
		t.Fatal(err)
	}
}

// callAPI sends a request with a token and a body and returns the status
// and the body, through testkit.Request: the token's header only where
// token is not "", the content type only where there is a body. The body
// of an event stream that answers 200 is not read: the path says whether
// it is one, and the answer's headers are all that is waited for.
func callAPI(t *testing.T, ts *httptest.Server, method, path, token, body string) (int, string) {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutEmptyToken()}
	if body == "" {
		opts = append(opts, testkit.WithoutContentType())
	}
	if p, _, _ := strings.Cut(path, "?"); !strings.HasSuffix(p, "/events") {
		resp, text := testkit.Request(t, ts.URL, method, path, token, body, opts...)
		return resp.StatusCode, text
	}
	resp, _ := testkit.Request(t, ts.URL, method, path, token, body, append(opts, testkit.OpenBody())...)
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return resp.StatusCode, ""
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s %s: reading the answer's body: %v", method, path, err)
	}
	return resp.StatusCode, string(b)
}

// errorOf reads the error of a JSON error body.
func errorOf(body string) string {
	var e struct {
		Error string `json:"error"`
	}
	json.Unmarshal([]byte(body), &e)
	return e.Error
}

// fillRoute puts test values into a route pattern. A placeholder it knows
// has a value that exists for no one (an id, a uuid, a code) or a name the
// rigs have: the sweeps want the handler's answer to a call, not an effect.
// {id} is 6 and an apartment's {id} its key casa; the table of the route
// modes (route_modes_test.go) takes a value of its own for the ids of the
// own account's tokens, which the sweep must never end.
func fillRoute(path string) string {
	if strings.Contains(path, "/apartments/{id}") {
		path = strings.Replace(path, "{id}", "casa", 1)
	}
	r := strings.NewReplacer("{sn}", "KEQ0000100", "{source_key}", "boiler", "{rf}", "0a010d", "{id}", "6", "{name}", "someone", "{key}", "night", "{tid}", "1", "{cmd}", "01a28c24-0000-7000-8000-000000000005",
		"{uuid}", "01a28c24-0000-7000-8000-000000000000", "{lang}", "en", "{item}", "field:mode", "{target}", "01a28c24-0000-7000-8000-000000000001", "{code}", "NOCODE",
		"{stay}", "01a28c24-0000-7000-8000-000000000002", "{room_uid}", "01a28c24-0000-7000-8000-000000000003", "{device_uid}", "01a28c24-0000-7000-8000-000000000004",
		"{unit_uid}", "01a28c24-0000-7000-8000-000000000006")
	return r.Replace(path)
}

// mustFillRoute is fillRoute that fails where a placeholder is left: a route
// whose placeholder has no value yet says so, and where to add it.
func mustFillRoute(t *testing.T, path string) string {
	t.Helper()
	out := fillRoute(path)
	if i := strings.Index(out, "{"); i >= 0 {
		t.Errorf("route %s: no value for %s in fillRoute (capabilities_test.go)", path, out[i:strings.Index(out[i:], "}")+i+1])
	}
	return out
}

// MASSIMO_API_TOKEN bootstraps the owner, follows the file at later
// starts, and a key of the owner's own survives all that.
func TestBootstrapThroughServer(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	r := startServer(t, withOptions(storeOptions(t, dir, "secret")))
	ts, s := r.ts, r.s
	if s.AuthMode() != "users" {
		t.Fatalf("mode %s", s.AuthMode())
	}
	for _, c := range []struct {
		token string
		want  int
	}{{"secret", 200}, {"", 401}, {"wrong", 401}} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", c.token, ""); code != c.want {
			t.Fatalf("token %q: %d, want %d", c.token, code, c.want)
		}
	}
	users, _ := s.opts.Store.Users(t.Context())
	if len(users) != 1 || users[0].Name != store.BootstrapUser || users[0].Role != store.RoleOwner {
		t.Fatalf("users %+v", users)
	}
	_, own, _ := s.opts.Store.AddToken(t.Context(), users[0].ID, store.TokenAPI, "Loxone", time.Time{})
	tk := ticketFor(t, ts, "secret", "KEQ0000100")
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+tk, "", ""); code != 200 {
		t.Fatalf("stream with a ticket: %d", code)
	}
	r.stop()
	s.opts.Store.Close()

	// The file's token changed: the old key is revoked, the new one works.
	r = startServer(t, withOptions(storeOptions(t, dir, "other")))
	ts, s = r.ts, r.s
	for _, c := range []struct {
		token string
		want  int
	}{{"secret", 401}, {"other", 200}, {own, 200}} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", c.token, ""); code != c.want {
			t.Fatalf("after the change, token %q: %d, want %d", c.token, code, c.want)
		}
	}
	r.stop()
	s.opts.Store.Close()

	// The variable removed: its key is revoked, the user's own key stays,
	// and the API still needs a token.
	ts = startServer(t, withOptions(storeOptions(t, dir, ""))).ts
	for _, c := range []struct {
		token string
		want  int
	}{{"other", 401}, {"", 401}, {own, 200}} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", c.token, ""); code != c.want {
			t.Fatalf("after the removal, token %q: %d, want %d", c.token, code, c.want)
		}
	}
}

// A store without users is open; the first user closes it.
func TestOpenMode(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	ts, s := r.ts, r.s
	if s.AuthMode() != "open" {
		t.Fatalf("mode %s", s.AuthMode())
	}
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", "", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("open server: %d", code)
	}
	tok := userToken(t, s.opts.Store, "anna", store.RoleViewer)
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", "", ""); code != 401 {
		t.Fatalf("after the first user, without a token: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", tok, ""); code != 200 || s.AuthMode() != "users" {
		t.Fatalf("after the first user, with one: %d %s", code, s.AuthMode())
	}
}

// Each default role against each route: the registered capability
// decides, and nothing else answers 403 with that message.
func TestRolesAgainstRoutes(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := rg.ts, rg.s
	routes := registeredRoutes(t)
	// Removing the Cube late, so that the other routes still find it, and
	// the role's token revoking itself last, so that it still calls them.
	rank := func(r route) int {
		switch {
		case r.method == "DELETE" && r.path == "/api/v1/me/token":
			return 2
		case r.method == "DELETE" && r.path == "/api/v1/cubes/{sn}":
			return 1
		}
		return 0
	}
	sort.SliceStable(routes, func(i, j int) bool { return rank(routes[i]) < rank(routes[j]) })
	// The guest role is scoped, whatever its stays: its routes answer by their
	// scope mode, not by their capability, and TestRouteModes walks them (AP
	// Apartments v1.5, Block 10, part 10e). None of the others is scoped.
	roles := []string{store.RoleViewer, store.RoleIntegration, store.RoleOperator, store.RoleManager, store.RoleOwner}
	for _, role := range roles {
		tok := userToken(t, s.opts.Store, "u-"+role, role)
		has := map[string]bool{}
		for _, c := range roleSets[role] {
			has[c] = true
		}
		for _, r := range routes {
			if profileTwin(r.method + " " + r.path) {
				// A twin is walked against its original by
				// TestProfileTwinsAnswerAsTheirOriginals, not here: it runs on the
				// caller's own user, so the sweep's {id}=6 ends or rekeys the role's
				// own token in the middle of the sweep, and the original's answers on
				// the own name are not "any" (POST and PUT identities answer 403 to
				// a caller that does not hold users, selfOK being false).
				continue
			}
			body := ""
			if r.method == "PUT" || r.method == "POST" {
				body = "{}"
			}
			if r.method == "POST" && r.path == "/api/v1/users" {
				body = `{"role":"guest"}` // what a guests holder may create; the empty name fails after the gate
			}
			if r.method == "POST" && r.path == "/api/v1/integrations/{uuid}/approve" {
				body = `{"max_caps":[]}` // the whole maximum, the default, is given only by one who has all of it
			}
			code, text := callAPI(t, ts, r.method, fillRoute(r.path), tok, body)
			refused := code == 403 && strings.Contains(text, "capability")
			// The users routes admit a guests holder too; the handlers narrow.
			// A route of capOwner admits the owner alone.
			want := role == store.RoleOwner || has[r.capability] || r.capability == capNone || r.capability == capAny || r.capability == "users" && has["guests"]
			// An apartment's route of the Cube route's capability needs apartments
			// beside it (apartment_view.go): the first of the two the role lacks is named.
			missing := r.capability
			if strings.HasPrefix(r.path, "/api/v1/apartments/") && r.capability != "apartments" {
				if want && !has["apartments"] && role != store.RoleOwner {
					want = false
				}
				if has[r.capability] {
					missing = "apartments"
				}
			}
			if strings.Contains(r.path, "/users/{name}/stays") {
				// the stay routes are guests' for a scoped maker (TestRouteModes), and an
				// unscoped caller needs apartments, as before a maker held them (9e)
				want, missing = has["apartments"] || role == store.RoleOwner, "apartments"
			}
			if r.path == "/api/v1/invitations" && has["guests"] {
				// an unscoped caller invites with apartments beside guests, as
				// on the stay routes (stayCapability)
				want, missing = has["apartments"] || role == store.RoleOwner, "apartments"
			}
			if r.capability == capOwner {
				refused = code == 403 && errorOf(text) == ownerOnly && refusalHas(t, text, "capability_owner_only", "null")
				if want != !refused {
					t.Errorf("%s: %s %s answered %d %s, want the owner's alone", role, r.method, r.path, code, text)
				}
				continue
			}
			if want && refused {
				t.Errorf("%s: %s %s refused: %s", role, r.method, r.path, text)
			}
			if !want && !refused {
				t.Errorf("%s: %s %s answered %d %s, want 403 for %q", role, r.method, r.path, code, text, missing)
			}
			if !want && (errorOf(text) != `capability "`+missing+`" required` || answerCode(text) != "capability_required") {
				t.Errorf("%s: %s %s: message %q", role, r.method, r.path, text)
			}
		}
	}
}

// A move needs structure and a rename needs rename, on the one route.
func TestMoveNeedsStructure(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	st.AddRole(t.Context(), store.Role{Key: "mover", Capabilities: []string{"read", "structure"}}, 0)
	st.AddRole(t.Context(), store.Role{Key: "namer", Capabilities: []string{"read", "rename"}}, 0)
	mover := userToken(t, st, "mover", "mover")
	namer := userToken(t, st, "namer", "namer")
	op := userToken(t, st, "op", store.RoleOperator)
	path := "/api/v1/cubes/KEQ0000100/devices/0a010d"
	for _, c := range []struct {
		who, token, body, want string
	}{
		{"operator", op, `{"room_id":6}`, "rename"},
		{"operator", op, `{"name":"x"}`, "rename"},
		{"mover", mover, `{"name":"x"}`, "rename"},
		{"mover", mover, `{"room_id":6}`, ""},
		{"namer", namer, `{"room_id":6}`, "structure"},
		{"namer", namer, `{"name":"x"}`, ""},
		{"namer", namer, `{"name":"x","room_id":6}`, "structure"},
	} {
		code, text := callAPI(t, ts, "PUT", path, c.token, c.body)
		if c.want == "" && code == 403 || c.want != "" && !isRefusal(code, text, 403, "capability_required", `{"capability":"`+c.want+`"}`, `capability "`+c.want+`" required`) {
			t.Errorf("%s with %s: %d %s, want refused for %q", c.who, c.body, code, text, c.want)
		}
	}
}

// The copy of the room's settings after a move needs configure as well:
// a role with structure alone is refused before anything is sent, and
// moves without the copy. Room 2's 0a0109 has a valid state, so that
// the room has a configuration to copy (RoomMajority.D9).
func TestCopyNeedsConfigure(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")),
		changeGreeting(func(lines []cube.Message) []cube.Message {
			return withValidStates(t, lines, map[cube.RFAddress]float64{0x0a0109: 21})
		}))
	fc, ts, s := r.fc, r.ts, r.s
	st := s.opts.Store
	st.AddRole(t.Context(), store.Role{Key: "mover", Capabilities: []string{"read", "structure"}}, 0)
	mover := userToken(t, st, "mover", "mover")
	path := "/api/v1/cubes/KEQ0000100/devices/0a010d"
	if code, text := callAPI(t, ts, "PUT", path, mover, `{"room_id":1}`); !isRefusal(code, text, 403, "capability_required", `{"capability":"configure"}`, `capability "configure" required`) {
		t.Fatalf("a move with the copy and without configure: %d %s", code, text)
	}
	if got := cubewatch.Lines(fc).Since(0, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent before the refusal: %v", got)
	}
	if code, text := callAPI(t, ts, "PUT", path, mover, `{"room_id":1,"copy":false}`); code != 200 || strings.Contains(text, "copied") {
		t.Fatalf("a move without the copy: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", path, "secret", `{"room_id":2}`); code != 200 || !strings.Contains(text, "copied") {
		t.Fatalf("the owner's move into room 2, with the copy: %d %s", code, text)
	}
}

// A created role, a disabled capability, a disabled role, a disabled or
// expired user, and a revoked or expired token.
func TestRoleRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	setpoint := "/api/v1/cubes/KEQ0000100/rooms/6/setpoint"
	lock := "/api/v1/cubes/KEQ0000100/devices/0a010d/lock"
	if _, err := st.AddRole(ctx, store.Role{Key: "night", Capabilities: []string{"read", "setpoint"}}, 0); err != nil {
		t.Fatal(err)
	}
	night := userToken(t, st, "n", "night")
	if code, _ := callAPI(t, ts, "PUT", setpoint, night, `{"mode":"auto"}`); code != 200 {
		t.Fatalf("created role's setpoint: %d", code)
	}
	if code, _ := callAPI(t, ts, "PUT", lock, night, `{"locked":true}`); code != 403 {
		t.Fatalf("created role's lock: %d", code)
	}

	op := userToken(t, st, "op", store.RoleOperator)
	st.SetCapabilityDisabled(ctx, "setpoint", true, 0)
	if code, text := callAPI(t, ts, "PUT", setpoint, op, `{"mode":"auto"}`); code != 403 {
		t.Fatalf("disabled capability: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "PUT", setpoint, "secret", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("owner with a disabled capability: %d", code)
	}
	st.SetCapabilityDisabled(ctx, "setpoint", false, 0)
	if code, _ := callAPI(t, ts, "PUT", setpoint, op, `{"mode":"auto"}`); code != 200 {
		t.Fatalf("capability enabled again: %d", code)
	}

	st.SetRoleDisabled(ctx, store.RoleOperator, true, 0)
	if code, text := callAPI(t, ts, "GET", "/api/v1/cubes", op, ""); code != 403 || !strings.Contains(text, "role operator is disabled") {
		t.Fatalf("disabled role: %d %s", code, text)
	}
	st.SetRoleDisabled(ctx, store.RoleOperator, false, 0)

	st.UpdateUser(ctx, "op", func(u *store.User) error { u.Disabled = true; return nil }, 0)
	if code, text := callAPI(t, ts, "GET", "/api/v1/cubes", op, ""); code != 403 || !strings.Contains(text, "disabled") {
		t.Fatalf("disabled user: %d %s", code, text)
	}
	st.UpdateUser(ctx, "op", func(u *store.User) error { u.Disabled = false; return nil }, 0)

	guest := userToken(t, st, "g", store.RoleGuest)
	st.UpdateUser(ctx, "g", func(u *store.User) error { u.ExpiresAt = time.Now().Add(time.Hour); return nil }, 0)
	// a guest is scoped: it reads its own account, not the Cubes (route modes)
	if code, _ := callAPI(t, ts, "GET", "/api/v1/me", guest, ""); code != 200 {
		t.Fatalf("guest before the end: %d", code)
	}
	st.UpdateUser(ctx, "g", func(u *store.User) error { u.ExpiresAt = time.Now().Add(-time.Minute); return nil }, 0)
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", guest, ""); code != 403 || !strings.Contains(text, "expired") {
		t.Fatalf("guest past the end: %d %s", code, text)
	}

	// A disabled user's refusal is not a failed check, a revoked token's is.
	u, _, _ := st.User(ctx, "op")
	list, _ := st.Tokens(ctx, u.ID)
	st.RevokeToken(ctx, list[0].ID)
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", op, ""); code != 401 {
		t.Fatalf("revoked token: %d", code)
	}
	_, expired, _ := st.AddToken(ctx, u.ID, store.TokenSession, "old", time.Now().Add(-time.Minute))
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", expired, ""); code != 401 {
		t.Fatalf("expired session: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/healthz", "", ""); code != 200 {
		t.Fatalf("healthz: %d", code)
	}
}

// The lockout counters are in the store, so a restart of the server
// does not clear them.
func TestLockoutSurvivesRestart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	opts := storeOptions(t, dir, "secret")
	opts.AuthFailures = 3
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	for i := 0; i < 3; i++ {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", "wrong", ""); code != 401 {
			t.Fatalf("failure %d: %d", i+1, code)
		}
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", "secret", ""); code != 429 {
		t.Fatalf("after the limit: %d", code)
	}
	r.stop()
	s.opts.Store.Close()
	opts = storeOptions(t, dir, "secret")
	opts.AuthFailures = 3
	ts = startServer(t, withOptions(opts)).ts
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", "secret", ""); code != 429 {
		t.Fatalf("after the restart: %d", code)
	}
}

// The page's copies of the server's lists of capabilities are the
// server's: CAPABILITIES of login.js, whose classes hide what a
// capability alone allows, is capabilities in its order, and
// INTEGRATION_CEILING of the integrations' part, the switches of an
// integration's maximum, is integrationCeiling in its order; and every
// capability has its text, cap.<capability>, which names its switch and
// which t() would otherwise show as the key (AP IntegrationLeftovers,
// Block 4).
func TestPageCapabilitiesAreTheServers(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("ui/i18n/en.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]string
	if err := json.Unmarshal(b, &texts); err != nil {
		t.Fatal(err)
	}
	for _, c := range capabilities {
		if texts["cap."+c] == "" {
			t.Errorf("ui/i18n/en.json has no text cap.%s", c)
		}
	}
	quoted := regexp.MustCompile(`"([^"]*)"`)
	for _, c := range []struct {
		file, name string
		want       []string
	}{
		{"ui/login.js", "CAPABILITIES", capabilities},
		{"ui/src/integrations/store.ts", "INTEGRATION_CEILING", integrationCeiling},
		{"ui/src/admin/sendProviders.ts", "ADMIN_CAPS", adminCapabilities},
	} {
		b, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		list := regexp.MustCompile(`(?s)\b` + c.name + ` = \[(.*?)\];`).FindSubmatch(b)
		if list == nil {
			t.Errorf("%s has no %s", c.file, c.name)
			continue
		}
		var got []string
		for _, q := range quoted.FindAllSubmatch(list[1], -1) {
			got = append(got, string(q[1]))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %s %v, the server's %v", c.file, c.name, got, c.want)
		}
	}
}
