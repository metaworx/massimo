// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The /api/v1/me/profile twins (profile_twins.go; AP Apartments v1.5, Block
// 10, part 10b): the 24 routes under /api/v1/users/{name}/ for the caller's
// own account. profileOriginals is the list of what they stand for, the one
// the tests below walk: a route added or removed on either side fails
// TestProfileTwinsAreTheOriginalsButTheDelete until the list follows.

// profileCase is an original of the twins: its route, a body that its
// handler reads and refuses or answers, and the values for the path's
// placeholders after the name.
type profileCase struct {
	route string // "METHOD /api/v1/users/{name}…"
	body  string
}

var profileOriginals = []profileCase{
	{"GET /api/v1/users/{name}", ""},
	{"PUT /api/v1/users/{name}", `{"display_name":"Own"}`},
	{"GET /api/v1/users/{name}/tokens", ""},
	{"POST /api/v1/users/{name}/tokens", `{"label":"k"}`},
	{"PUT /api/v1/users/{name}/tokens/{id}", `{"idle_exempt":false}`},
	{"POST /api/v1/users/{name}/tokens/{id}/rekey", `{}`},
	{"DELETE /api/v1/users/{name}/tokens/{id}", ""},
	{"POST /api/v1/users/{name}/register", `{"request":"AAAA"}`},
	{"POST /api/v1/users/{name}/email/verify", ""},
	{"GET /api/v1/users/{name}/second-factor", ""},
	{"POST /api/v1/users/{name}/second-factor", `{}`},
	{"PUT /api/v1/users/{name}/second-factor", `{"code":"000000"}`},
	{"DELETE /api/v1/users/{name}/second-factor", ""},
	{"POST /api/v1/users/{name}/second-factor/recovery", `{}`},
	{"POST /api/v1/users/{name}/second-factor/code", `{}`},
	{"PUT /api/v1/users/{name}/second-factor/provider", `{"required":true}`},
	{"GET /api/v1/users/{name}/identities", ""},
	{"POST /api/v1/users/{name}/identities", `{}`},
	{"PUT /api/v1/users/{name}/identities/{id}", `{"email":"x@example.net"}`},
	{"DELETE /api/v1/users/{name}/identities/{id}", ""},
	{"POST /api/v1/users/{name}/identities/link/{key}", `{}`},
	{"GET /api/v1/users/{name}/identities/link/pending/{code}", ""},
	{"POST /api/v1/users/{name}/identities/link/pending/{code}", `{}`},
	{"DELETE /api/v1/users/{name}/identities/link/pending/{code}", ""},
}

// twin is the route of the original's twin.
func (c profileCase) twin() string {
	return strings.Replace(c.route, "/api/v1/users/{name}", profilePath, 1)
}

// call is the original's method and path for the user name, or the twin's
// (name ""): the placeholders after it are filled with ids that exist for
// no one.
func (c profileCase) call(name string) (method, path string) {
	route := c.route
	if name == "" {
		route = c.twin()
	}
	method, path, _ = strings.Cut(route, " ")
	path = strings.NewReplacer("{name}", name, "{id}", "999999", "{key}", "nokey", "{code}", "NOCODE").Replace(path)
	return method, path
}

// The twins are exactly the originals under /api/v1/users/{name}/ but the
// user's DELETE, each registered with the capability any, and each has its
// original's audit action and its original's row of the asks' table.
func TestProfileTwinsAreTheOriginalsButTheDelete(t *testing.T) {
	t.Parallel()
	capOf := map[string]string{}
	var twins, originals []string
	for _, r := range registeredRoutes(t) {
		route := r.method + " " + r.path
		capOf[route] = r.capability
		switch {
		case profileTwin(route):
			twins = append(twins, route)
			if r.capability != capAny {
				t.Errorf("%s needs %q, a twin needs %q (docs/api-v1.md, \"Your own profile\")", route, r.capability, capAny)
			}
		case strings.Contains(r.path, "/api/v1/users/{name}") && !strings.Contains(r.path, "/apartments/") && route != "DELETE /api/v1/users/{name}":
			originals = append(originals, route)
		}
	}
	var listed, want []string
	for _, c := range profileOriginals {
		listed = append(listed, c.route)
		want = append(want, c.twin())
	}
	slices.Sort(originals)
	slices.Sort(listed)
	slices.Sort(twins)
	slices.Sort(want)
	if len(profileOriginals) != 24 {
		t.Errorf("%d originals listed, the twins are 24", len(profileOriginals))
	}
	if !slices.Equal(originals, listed) {
		t.Errorf("the routes of /api/v1/users/{name} but the user's DELETE:\n%v\nthe originals the twins' tests walk:\n%v", originals, listed)
	}
	if !slices.Equal(twins, want) {
		t.Errorf("the twins registered:\n%v\nwant:\n%v", twins, want)
	}
	for _, c := range profileOriginals {
		if capOf[c.route] != "users" {
			t.Errorf("%s needs %q: not an original", c.route, capOf[c.route])
		}
		if c.route[:4] == "GET " {
			continue
		}
		if actions[c.twin()] != actions[c.route] {
			t.Errorf("%s has the action %q, its original's is %q", c.twin(), actions[c.twin()], actions[c.route])
		}
		if _, ok := actions[c.twin()]; !ok {
			t.Errorf("%s has no audit action", c.twin())
		}
		var orig, twin []askRoute
		for _, a := range askRoutes {
			switch a.route {
			case c.route:
				orig = append(orig, a)
			case c.twin():
				twin = append(twin, a)
			}
		}
		if len(orig) != 1 || len(twin) != 1 || orig[0].asks != twin[0].asks || orig[0].never != twin[0].never {
			t.Errorf("%s: the ask row is %v, its original's %v", c.twin(), twin, orig)
		}
	}
}

// profileKind is a kind of caller of the own account's routes.
type profileKind struct {
	what   string
	role   string
	factor bool // the user has a second factor
	bearer func(t *testing.T, r secondRig, u store.User) string
}

func profileKinds() []profileKind {
	session := func(passed bool) func(*testing.T, secondRig, store.User) string {
		return func(t *testing.T, r secondRig, u store.User) string { return r.session(t, u, passed) }
	}
	key := func(t *testing.T, r secondRig, u store.User) string {
		_, secret, err := r.st.AddToken(t.Context(), u.ID, store.TokenAPI, "direct", time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}
	// every capability needs the second factor, so a session that has not
	// given it is limited (requireFactor in the test)
	kinds := []profileKind{
		{"a limited session", store.RoleOwner, true, session(false)},
		{"a session that gave its second factor", store.RoleOwner, true, session(true)},
		{"an API key used directly", store.RoleOwner, false, key},
		{"a viewer", store.RoleViewer, false, session(true)},
		{"a guest", store.RoleGuest, false, session(true)},
	}
	// the roles the sweep of the capabilities knows, and one of each
	// capability that opens a route of the users to a caller: users alone
	// is the owner's; passwords and guests are named below
	for _, role := range []string{store.RoleOperator, store.RoleManager, store.RoleIntegration, profileRoles[0].key, profileRoles[1].key, profileRoles[2].key} {
		kinds = append(kinds,
			profileKind{"a session of the role " + role, role, false, session(true)},
			profileKind{"a key of the role " + role, role, false, key})
	}
	return kinds
}

// profileRoles are custom roles that the kinds hold: read alone, with
// passwords, and with guests.
var profileRoles = []struct {
	key  string
	caps []string
}{{"plain", []string{"read"}}, {"pw", []string{"read", "passwords"}}, {"guestsonly", []string{"read", "guests"}}}

// sameAsOriginal calls the original of c on the own name of the user
// original (its bearer) and the twin as the user twin, and fails where the
// status, the code or the shape of the answers differ.
func sameAsOriginal(t *testing.T, ts *httptest.Server, c profileCase, what, name, origBearer, twinBearer string) {
	t.Helper()
	om, op := c.call(name)
	tm, tp := c.call("")
	oc, otext := callAPI(t, ts, om, op, origBearer, c.body)
	tc, ttext := callAPI(t, ts, tm, tp, twinBearer, c.body)
	if oc != tc || answerCode(otext) != answerCode(ttext) || shape(otext) != shape(ttext) {
		t.Errorf("%s, %s: the original answers %d %q (%s), its twin %d %q (%s)", what, c.route, oc, answerCode(otext), otext, tc, answerCode(ttext), ttext)
	}
	if oc >= 500 {
		t.Errorf("%s, %s: %d %s", what, c.route, oc, otext)
	}
}

// A twin answers what its original answers on the caller's own name, status
// and code, for a full session, a key used directly, a limited session, a
// viewer, a guest, an operator, a manager, an integration's user and custom
// roles: two users alike, one calling the original and one the twin, in the
// same steps. TestLimitedSessionOnEveryRoute skips every route of the
// capability any, and TestRolesAgainstRoutes skips the twins, so this keeps
// the limit and the roles for them.
func TestProfileTwinsAnswerAsTheirOriginals(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	// A scoped caller finds the original 404 (the route modes, AP Apartments
	// v1.5, Block 10, part 10e; TestRouteModes has those rows): this walk compares
	// the handlers, so the modes are off on this server, which only a test can do.
	r.s.modesOff.Store(true)
	requireFactor(t, r.st, capabilities...)
	for _, pr := range profileRoles {
		r.role(t, pr.key, pr.caps...)
	}
	for _, k := range profileKinds() {
		t.Run(k.what, func(t *testing.T) {
			users := [2]store.User{}
			bearers := [2]string{}
			for i, who := range []string{"orig", "twin"} {
				name := strings.NewReplacer(" ", "-").Replace(k.what) + "-" + who
				if k.factor {
					users[i], _ = r.withSecond(t, name, k.role)
				} else {
					users[i] = r.withPassword(t, name, k.role)
				}
				bearers[i] = k.bearer(t, r, users[i])
			}
			for _, c := range profileOriginals {
				sameAsOriginal(t, r.ts, c, k.what, users[0].Name, bearers[0], bearers[1])
			}
		})
	}
}

// The same for the scoped callers: a resident (a role that is no guest role,
// with a stay), a maker (a host, with a stay, that holds guests) and a guest
// with a stay.
func TestProfileTwinsAnswerAsTheirOriginalsForScopedCallers(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	// A scoped caller finds the original 404 (the route modes, AP Apartments
	// v1.5, Block 10, part 10e; TestRouteModes has those rows): this walk compares
	// the handlers, so the modes are off on this server, which only a test can do.
	m.s.modesOff.Store(true)
	if _, err := m.s.opts.Store.AddRole(t.Context(), store.Role{Key: "resident", Capabilities: []string{"read", "setpoint", "configure", "preferences"}}, 0); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"resident", "host", store.RoleGuest} {
		var bearers [2]string
		var names [2]string
		for i, who := range []string{"orig", "twin"} {
			u := m.r().user(t, "scoped-"+role+"-"+who, role, 0)
			m.r().stay(t, "casa", u.Name, -1, fh(10))
			names[i], bearers[i] = u.Name, m.r().session(t, u)
		}
		if !m.r().principal(t, bearers[1]).scoped() {
			t.Fatalf("a %s with a stay is not scoped", role)
		}
		for _, c := range profileOriginals {
			sameAsOriginal(t, m.ts, c, "a scoped "+role, names[0], bearers[0], bearers[1])
		}
	}
}

// A twin leaves the audit row and the command row its original leaves, with
// the caller as the target: the action, the user, the target, the result and
// the status, and the command's action, target, state and status.
func TestProfileTwinsLeaveTheirOriginalsRows(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	var kept int
	for _, c := range profileOriginals {
		if c.route[:4] == "GET " {
			continue
		}
		orig := userToken(t, r.st, "o-"+strings.ToLower(strings.NewReplacer(" ", "", "/", "", "{", "", "}", "", "-", "").Replace(c.route)), store.RoleOwner)
		twin := userToken(t, r.st, "t-"+strings.ToLower(strings.NewReplacer(" ", "", "/", "", "{", "", "}", "", "-", "").Replace(c.route)), store.RoleOwner)
		tok, _, _ := r.st.TokenByHash(t.Context(), store.HashToken(orig))
		oname := userNameOf(t, r, tok.UserID)
		tok, _, _ = r.st.TokenByHash(t.Context(), store.HashToken(twin))
		tname := userNameOf(t, r, tok.UserID)

		om, op := c.call(oname)
		tm, tp := c.call("")
		oc, _ := callAPI(t, r.ts, om, op, orig, c.body)
		oRow := auditRows(t, r.ts, "secret", "?limit=1")[0]
		tc, _ := callAPI(t, r.ts, tm, tp, twin, c.body)
		tRow := auditRows(t, r.ts, "secret", "?limit=1")[0]
		kept++
		if actions[c.route] == "" {
			// nothing is kept: the twin writes no row either
			if tRow.ID != oRow.ID || oc != tc {
				t.Errorf("%s: %d, a row %d after its original's %d", c.twin(), tc, tRow.ID, oRow.ID)
			}
			continue
		}
		if oRow.ID == tRow.ID {
			t.Errorf("%s: no row of its own", c.twin())
			continue
		}
		if oc != tc || oRow.Action != tRow.Action || oRow.Result != tRow.Result || oRow.Remote != tRow.Remote {
			t.Errorf("%s: %d %q %s, its original's %d %q %s", c.twin(), tc, tRow.Action, tRow.Result, oc, oRow.Action, oRow.Result)
		}
		if tRow.User != tname || oRow.User != oname {
			t.Errorf("%s: the rows' users %q and %q, want %q and %q", c.twin(), tRow.User, oRow.User, tname, oname)
		}
		if norm(tRow.Target, tname) != norm(oRow.Target, oname) || oRow.Target == "" {
			t.Errorf("%s: target %q, its original's %q", c.twin(), tRow.Target, oRow.Target)
		}
		od, td := detailOf(t, oRow), detailOf(t, tRow)
		if od["status"] != td["status"] || norm(td["error"], tname) != norm(od["error"], oname) || td["path"] != tp || td["method"] != tm {
			t.Errorf("%s: detail %v, its original's %v", c.twin(), td, od)
		}
		if (oRow.CommandID == 0) != (tRow.CommandID == 0) {
			t.Errorf("%s: command %d, its original's %d", c.twin(), tRow.CommandID, oRow.CommandID)
		}
		if oRow.CommandID != 0 && tRow.CommandID != 0 {
			oCmd, _, _ := r.st.Command(t.Context(), oRow.CommandID)
			tCmd, _, _ := r.st.Command(t.Context(), tRow.CommandID)
			if tCmd.Action != oCmd.Action || tCmd.State != oCmd.State || tCmd.Status != oCmd.Status ||
				norm(tCmd.Target, tname) != norm(oCmd.Target, oname) {
				t.Errorf("%s: command %+v, its original's %+v", c.twin(), tCmd, oCmd)
			}
		}
	}
	if kept != 19 {
		t.Errorf("%d writes compared, the twins have 19", kept)
	}
}

// shape is the kind of a JSON answer: its keys if it is an object, the keys
// of its first element if it is a list, so that two users' answers compare
// where their ids, times and names differ.
func shape(text string) string {
	var v any
	if json.Unmarshal([]byte(text), &v) != nil {
		return "text"
	}
	kind := "value"
	if l, ok := v.([]any); ok {
		kind = "list"
		if len(l) == 0 {
			return kind
		}
		v = l[0]
	}
	m, ok := v.(map[string]any)
	if !ok {
		return kind
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return kind + " " + strings.Join(keys, ",")
}

// norm is a text with the user's name and the ids in it taken out, so that
// two users' rows compare.
func norm(v any, name string) string {
	s, _ := v.(string)
	return regexp.MustCompile(`\d+`).ReplaceAllString(strings.ReplaceAll(s, name, "·"), "#")
}

// userNameOf is the name of the user with the id.
func userNameOf(t *testing.T, r secondRig, id int64) string {
	t.Helper()
	us, err := r.st.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range us {
		if u.ID == id {
			return u.Name
		}
	}
	t.Fatalf("no user %d", id)
	return ""
}

// A twin never takes a name from anywhere but the principal: a body or a
// query that names another user is read as the original reads it on the own
// name (PUT: 400, the name is the path's), the ids of another user's keys and
// identities are no ids of the caller's, and another user's account, its
// record, keys, second factor and identities, is the same after every twin.
func TestProfileTwinsNeverTakeAnotherName(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	ctx := t.Context()
	anna := userToken(t, r.st, "anna", store.RoleOwner)
	userToken(t, r.st, "bruno", store.RoleOwner)
	bruno, _, _ := r.st.User(ctx, "bruno")
	if _, err := r.st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://idp.example.net", ClientID: "massimo", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	identity, err := r.st.AddSubjectIdentity(ctx, bruno.ID, "cloud", "sub-bruno", 0)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := r.st.Tokens(ctx, bruno.ID)
	if err != nil || len(tokens) == 0 {
		t.Fatalf("bruno's keys: %v %v", tokens, err)
	}
	snapshot := func() string {
		out := ""
		for _, p := range []string{"", "/tokens", "/second-factor", "/identities"} {
			code, text := callAPI(t, r.ts, "GET", "/api/v1/users/bruno"+p, "secret", "")
			// the use of a key moves its time: only what a twin could change
			var v any
			json.Unmarshal([]byte(text), &v)
			out += strings.Join([]string{p, http.StatusText(code), stripTimes(v)}, "|") + "\n"
		}
		return out
	}
	before := snapshot()
	if !strings.Contains(before, "sub-bruno") && !strings.Contains(before, "cloud") {
		t.Fatalf("bruno has no identity to lose: %s", before)
	}
	// the original, on the own name, with a name of another in the body
	oc, otext := callAPI(t, r.ts, "PUT", "/api/v1/users/anna", anna, `{"name":"bruno","display_name":"Pwned"}`)
	if oc != 400 {
		t.Errorf("the original with a name in its body answers %d %s", oc, otext)
	}
	for _, c := range profileOriginals {
		if c.route[:4] == "GET " {
			continue
		}
		body := c.body
		if strings.HasPrefix(body, "{") && len(body) > 2 {
			body = `{"name":"bruno","user":"bruno",` + body[1:]
		} else if body == "{}" {
			body = `{"name":"bruno","user":"bruno"}`
		}
		method, path := c.call("")
		// another user's ids, where the path has one: the twin looks for them
		// among the caller's own, and finds none
		id, unknown := strconv.FormatInt(tokens[0].ID, 10), "token_unknown"
		if strings.Contains(path, "/identities/") {
			id, unknown = strconv.FormatInt(identity.ID, 10), "identity_not_found"
		}
		path = strings.ReplaceAll(path, "999999", id)
		idRoute := strings.HasSuffix(c.route, "/{id}") && c.route[:4] != "POST"
		if idRoute {
			body = c.body // the id is looked up before a body that names anyone is refused
		}
		for _, q := range []string{"", "?name=bruno", "?user=bruno"} {
			code, text := callAPI(t, r.ts, method, path+q, anna, body)
			if code >= 500 {
				t.Errorf("%s%s: %d %s", c.twin(), q, code, text)
			}
			if idRoute && (code != 404 || answerCode(text) != unknown) {
				t.Errorf("%s%s with bruno's id %s: %d %s, want 404 %s", c.twin(), q, id, code, text, unknown)
			}
			if c.route == "PUT /api/v1/users/{name}" && (code != oc || answerCode(text) != answerCode(otext)) {
				t.Errorf("PUT%s with a name in its body: %d %s, the original's %d %s", q, code, text, oc, otext)
			}
		}
	}
	if after := snapshot(); after != before {
		t.Errorf("bruno's account changed through anna's twins:\n%s\nafter:\n%s", before, after)
	}
	// a read with a name in the query is still anna's own
	if code, text := callAPI(t, r.ts, "GET", profilePath+"?name=bruno", anna, ""); code != 200 || !strings.Contains(text, `"anna"`) || strings.Contains(text, `"bruno"`) {
		t.Errorf("GET with a name in the query: %d %s", code, text)
	}
	// anna's own change goes through, and is hers
	if code, text := callAPI(t, r.ts, "PUT", profilePath+"?name=bruno", anna, `{"display_name":"Anna Own"}`); code != 200 || !strings.Contains(text, "Anna Own") {
		t.Fatalf("anna's own display name: %d %s", code, text)
	}
	if after := snapshot(); after != before {
		t.Errorf("bruno's account changed by anna's display name:\n%s", after)
	}
}

// stripTimes is the value as JSON without the fields that move with a
// call: times and counts of use.
func stripTimes(v any) string {
	var drop func(v any) any
	drop = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			for k, e := range v {
				if strings.HasSuffix(k, "_at") || k == "last_used" || strings.HasPrefix(k, "use") {
					delete(v, k)
					continue
				}
				v[k] = drop(e)
			}
		case []any:
			for i, e := range v {
				v[i] = drop(e)
			}
		}
		return v
	}
	b, _ := json.Marshal(drop(v))
	return string(b)
}

// A guest keeps what the original keeps from it on its own name: no role, no
// end date and no disabling through PUT /me/profile; its display name goes
// through.
func TestProfileTwinGuestCannotChangeItsRoleOrEnd(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	// A scoped caller finds the original 404 (the route modes, AP Apartments
	// v1.5, Block 10, part 10e; TestRouteModes has those rows): this walk compares
	// the handlers, so the modes are off on this server, which only a test can do.
	r.s.modesOff.Store(true)
	guest := userToken(t, r.st, "gast", store.RoleGuest)
	for _, body := range []string{
		`{"role":"owner"}`,
		`{"role":"operator"}`,
		`{"expires_at":"2099-01-01T00:00:00Z"}`,
		`{"disabled":true}`,
	} {
		orig, otext := callAPI(t, r.ts, "PUT", "/api/v1/users/gast", guest, body)
		code, text := callAPI(t, r.ts, "PUT", profilePath, guest, body)
		if code != 403 || answerCode(text) != answerCode(otext) || orig != code {
			t.Errorf("%s through the twin: %d %s, the original's %d %s", body, code, text, orig, otext)
		}
	}
	u, _, _ := r.st.User(t.Context(), "gast")
	if u.Role != store.RoleGuest || u.Disabled || !u.ExpiresAt.IsZero() {
		t.Errorf("the guest after: %+v", u)
	}
	if code, text := callAPI(t, r.ts, "PUT", profilePath, guest, `{"display_name":"Gast"}`); code != 200 {
		t.Errorf("a guest's display name: %d %s", code, text)
	}
}

// A call with no user, an open server's or a server of a token and no store,
// and a call through an integration, its own key's or a linked user's, is
// refused by every twin as an own-account route refuses it, with nothing
// changed; a write leaves its row as refused, with the caller's name as the
// original's row has it where the caller is a user.
func TestProfileTwinsRefuseWhatSelfRefuses(t *testing.T) {
	t.Parallel()
	noUser := func(t *testing.T, r *rig, bearer string) {
		for _, c := range profileOriginals {
			method, path := c.call("")
			code, text := callAPI(t, r.ts, method, path, bearer, c.body)
			if code != 403 || answerCode(text) != "capability_required" {
				t.Errorf("%s with no user: %d %s", c.twin(), code, text)
			}
		}
	}
	t.Run("no user, an open server", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
		if r.s.AuthMode() != "open" {
			t.Fatalf("mode %s", r.s.AuthMode())
		}
		noUser(t, r, "")
	})
	t.Run("no user, a server of a token", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, withCubes(), withOptions(Options{Token: "secret"}))
		if r.s.AuthMode() != "token" {
			t.Fatalf("mode %s", r.s.AuthMode())
		}
		noUser(t, r, "secret")
	})
	t.Run("through an integration", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
		st := r.s.opts.Store
		userToken(t, st, "anna", store.RoleOwner)
		i, key := registerHA(t, st, []string{"read", "setpoint"})
		actsAs(t, r.s, key, haAnna, LevelAdmin)
		if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, lan, "secret", `{"user":"anna"}`); rec.Code != 200 {
			t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
		}
		for what, h := range map[string]map[string]string{"a linked user": as(haAnna, LevelAdmin), "the integration's own key": nil} {
			for _, c := range profileOriginals {
				om, op := c.call("anna")
				tm, tp := c.call("")
				want := sendFromWith(r.s, om, op, lan, key, c.body, h)
				got := sendFromWith(r.s, tm, tp, lan, key, c.body, h)
				if got.Code != 403 {
					t.Errorf("%s, %s: %d %s", what, c.twin(), got.Code, got.Body.String())
				}
				// as the own-name route of the integration's own key and of a
				// linked user is refused through the integration: the plain 403
				if want.Code == 403 && got.Body.String() != want.Body.String() {
					t.Errorf("%s, %s: %s, its original's %s", what, c.twin(), got.Body.String(), want.Body.String())
				}
			}
		}
		u, _, _ := st.User(t.Context(), "anna")
		if u.DisplayName != "" {
			t.Errorf("anna after the integration's calls: %+v", u)
		}
		// the refused calls leave rows: the linked user's with the target of its
		// original's, the integration's own key's with its own id
		var twinTargets, origTargets []string
		for _, row := range auditRows(t, r.ts, "secret", "?limit=1000") {
			if row.Action != "user.update" || row.Result != store.ResultRefused {
				continue
			}
			path := detailOf(t, row)["path"].(string)
			switch {
			case strings.HasSuffix(path, "/me/profile"):
				twinTargets = append(twinTargets, row.Target)
			case strings.HasSuffix(path, "/users/anna"):
				origTargets = append(origTargets, row.Target)
			}
		}
		slices.Sort(twinTargets)
		slices.Sort(origTargets)
		if len(twinTargets) != 2 || len(origTargets) != 2 || !slices.Contains(twinTargets, "user:anna") || slices.Contains(twinTargets, "") {
			t.Errorf("the refused rows of PUT %s have the targets %q, those of its original %q", profilePath, twinTargets, origTargets)
		}
	})
}
