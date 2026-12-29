// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Guest roles (AP Apartments v1.6, Block 13): the guest flag of a role set and
// taken away, what holders of guests reach by it, what a role turned either way
// does to the users signed in, the clears of a user's flags held to the row
// judged, and the reserved apartment key.

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// guestRolesOf are the keys of guest_roles in GET /api/v1/me, nil where the
// answer has no such field.
func guestRolesOf(t *testing.T, m makerRig, token string) []string {
	t.Helper()
	code, text := callAPI(t, m.ts, "GET", "/api/v1/me", token, "")
	var me map[string]json.RawMessage
	if code != 200 || json.Unmarshal([]byte(text), &me) != nil {
		t.Fatalf("me: %d %s", code, text)
	}
	raw, ok := me["guest_roles"]
	if !ok {
		return nil
	}
	var list []meGuestRole
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("guest_roles: %v %s", err, raw)
	}
	out := []string{}
	for _, r := range list {
		if r.Name == "" {
			t.Errorf("a guest role without a name: %s", raw)
		}
		out = append(out, r.Key)
	}
	return out
}

// A holder of guests reaches and gives the users of every guest role it
// outranks, and no user of a role without the flag, the built-in guest's
// among them; me names the roles it may give.
func TestGuestsReachFlaggedRolesNotTheName(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	for key, caps := range map[string][]string{"lodger": {"read"}, "beyond": {"read", "lock"}, "off": {"read"}} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Guest: true, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetRoleDisabled(t.Context(), "off", true, 0); err != nil {
		t.Fatal(err)
	}
	m.r().user(t, "lena", "lodger", 0)
	// an unscoped holder of guests that outranks the built-in guest too
	if _, err := st.AddRole(t.Context(), store.Role{Key: "warden", Capabilities: []string{"read", "setpoint", "guests", "units.read"}}, 0); err != nil {
		t.Fatal(err)
	}
	hostess := m.r().key(t, m.r().user(t, "warden", "warden", 0))

	// the second guest role: listed, shown as a guest role, given
	if got := m.names(t, hostess); !slices.Contains(got, "lena") || !slices.Contains(got, "zed") {
		t.Errorf("the list with a second guest role: %v", got)
	}
	code, text := callAPI(t, m.ts, "GET", "/api/v1/users/lena", hostess, "")
	var lena userView
	if code != 200 || json.Unmarshal([]byte(text), &lena) != nil || !lena.GuestRole {
		t.Errorf("lena: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", hostess, `{"name":"lars","role":"lodger"}`); code != 201 || !strings.Contains(text, `"guest_role": true`) {
		t.Errorf("a user of the second guest role: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/zed", hostess, `{"role":"lodger"}`); code != 200 {
		t.Errorf("a guest moved to the second guest role: %d %s", code, text)
	}
	// one it does not outrank is refused
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", hostess, `{"name":"luis","role":"beyond"}`); code != 403 || answerCode(text) != "role_beyond_yours" {
		t.Errorf("a guest role beyond the holder's: %d %s", code, text)
	}
	if got := guestRolesOf(t, m, hostess); !slices.Equal(got, []string{"guest", "lodger"}) {
		t.Errorf("guest_roles of a holder: %v", got)
	}
	if got := guestRolesOf(t, m, m.r().key(t, m.r().user(t, "vera", store.RoleViewer, 0))); got != nil {
		t.Errorf("guest_roles of a viewer: %v", got)
	}

	// the flag taken from the built-in guest: its users are no guests any more
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/roles/guest", "secret", `{"guest":false}`); code != 200 {
		t.Fatalf("the flag off: %d %s", code, text)
	}
	if got := m.names(t, hostess); slices.Contains(got, "dave") {
		t.Errorf("a user of an unflagged role named guest is listed: %v", got)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", hostess, `{"display_name":"D"}`); code != 403 {
		t.Errorf("an unflagged user changed by guests: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", hostess, `{"name":"gus","role":"guest"}`); code != 403 {
		t.Errorf("a user of the unflagged role made by guests: %d %s", code, text)
	}
	if got := guestRolesOf(t, m, hostess); !slices.Equal(got, []string{"lodger"}) {
		t.Errorf("guest_roles after the flag off: %v", got)
	}
}

// The built-in guest holds units.read (AP HeatSource v1.3), so a holder of
// guests makes a user of it only where its own role holds that too.
func TestTheBuiltInGuestAsksUnitsRead(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "warden", Capabilities: []string{"read", "setpoint", "lock", "preferences", "notifications", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	hostess := m.r().key(t, m.r().user(t, "warden", "warden", 0))
	const gus = `{"name":"gus","role":"guest"}`
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", hostess, gus); !isRefusal(code, text, 403, "role_beyond_yours", `{"capability":["units.read"],"role":"guest"}`,
		"the role guest has capabilities yours lacks: units.read") {
		t.Errorf("a guest without units.read: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/roles/warden", "secret", `{"capabilities":["read","setpoint","lock","preferences","notifications","guests","units.read"]}`); code != 200 {
		t.Fatalf("units.read given: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", hostess, gus); code != 201 {
		t.Errorf("a guest with units.read: %d %s", code, text)
	}
}

// A caller without roles is told what it lacks of a guest role alone: of
// another role the answer has the status, code, params and text of one over a
// role that is not there, the role's name aside. A holder of roles is told of
// any role, until roles is switched off (D30-D).
func TestBeyondYoursNamesByWhoMayReadRoles(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	for _, r := range []store.Role{
		{Key: "warden", Capabilities: []string{"read", "guests"}},
		{Key: "reader", Capabilities: []string{"read", "guests", "roles"}},
		{Key: "clerk", Capabilities: []string{"read", "audit"}},
		{Key: "lodge", Guest: true, Capabilities: []string{"read", "lock"}},
	} {
		if _, err := st.AddRole(t.Context(), r, 0); err != nil {
			t.Fatal(err)
		}
	}
	warden := m.r().key(t, m.r().user(t, "warden", "warden", 0))
	reader := m.r().key(t, m.r().user(t, "reader", "reader", 0))
	refused := func(token, role, capability string) {
		t.Helper()
		params, text := `{"role":"`+role+`"}`, "the role "+role+" has capabilities yours lacks"
		if capability != "" {
			params = `{"capability":["` + strings.ReplaceAll(capability, ", ", `","`) + `"],"role":"` + role + `"}`
			text += ": " + capability
		}
		code, out := callAPI(t, m.ts, "POST", "/api/v1/users", token, `{"name":"new1","role":"`+role+`"}`)
		if !isRefusal(code, out, 403, "role_beyond_yours", params, text) {
			t.Errorf("%s: %d %s, want %s", role, code, out, params)
		}
	}
	// an unknown key, a role that is no guest role, built in or not
	for _, role := range []string{"nobody", "manager", "clerk"} {
		refused(warden, role, "")
	}
	refused(warden, "guest", "setpoint, units.read")
	refused(warden, "lodge", "lock")
	refused(reader, "clerk", "audit")
	if err := st.SetCapabilityDisabled(t.Context(), "roles", true, 0); err != nil {
		t.Fatal(err)
	}
	refused(reader, "clerk", "")
}

// A role_beyond_yours names the capabilities of the role that the caller's
// lacks, in the order of capabilities and none besides, on every route that
// answers it (D29-D): a user added, invited, changed or removed, its role
// given, and its one-time code made.
func TestBeyondYoursNamesWhatIsLacked(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	for key, caps := range map[string][]string{
		// a holder of guests that holds two capabilities the guest role lacks
		"warden": {"read", "lock", "guests", "apartments"},
		"pal":    {"read"},
	} {
		if _, err := r.st.AddRole(t.Context(), store.Role{Key: key, Guest: key == "pal", Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	warden, _ := r.withSecond(t, "warden", "warden")
	session := r.session(t, warden, true)
	for _, u := range []store.User{{Name: "gus", Role: store.RoleGuest}, {Name: "pia", Role: "pal"}} {
		if _, err := r.st.AddUser(t.Context(), u, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	const (
		params = `{"capability":["setpoint","units.read"],"role":"guest"}`
		text   = "the role guest has capabilities yours lacks: setpoint, units.read"
	)
	for _, c := range []struct{ what, method, path, body string }{
		{"a user added", "POST", "/api/v1/users", `{"name":"new1","role":"guest"}`},
		{"a user invited", "POST", "/api/v1/invitations", inviting("new2", []map[string]any{entry("a1", 1, 4)}, nil)},
		{"the role given", "PUT", "/api/v1/users/pia", `{"role":"guest"}`},
		{"a guest changed", "PUT", "/api/v1/users/gus", `{"display_name":"G"}`},
		{"a guest removed", "DELETE", "/api/v1/users/gus", ""},
		{"a guest's one-time code", "POST", "/api/v1/users/gus/second-factor/code", `{}`},
	} {
		if code, out := callAPI(t, r.ts, c.method, c.path, session, c.body); !isRefusal(code, out, 403, "role_beyond_yours", params, text) {
			t.Errorf("%s: %d %s", c.what, code, out)
		}
	}
}

// A refusal that cannot name what is lacked, a role that moved while the
// request ran, has no capability parameter.
func TestBeyondYoursWithoutACapability(t *testing.T) {
	t.Parallel()
	status, body := refusalBody(t, roleMoved(store.RoleViewer))
	if !isRefusal(status, body, 403, "role_beyond_yours", `{"role":"viewer"}`, "the role viewer has capabilities yours lacks") {
		t.Errorf("%d %s", status, body)
	}
}

// A scoped guest with guests gives users of guest roles alone, which its own
// scope bounds.
func TestGuestThatInvites(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "friend", Guest: true, Capabilities: []string{"read", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRole(t.Context(), store.Role{Key: "pal", Guest: true, Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	fay := m.r().user(t, "fay", "friend", 0)
	m.r().stay(t, "casa", "fay", -1, fh(10))
	key := m.r().key(t, fay)
	if got := guestRolesOf(t, m, key); !slices.Equal(got, []string{"friend", "pal"}) {
		t.Errorf("guest_roles of a guest that invites: %v", got)
	}
	code, text := callAPI(t, m.ts, "POST", "/api/v1/users", key, `{"name":"pia","role":"pal"}`)
	var pia userView
	if code != 201 || json.Unmarshal([]byte(text), &pia) != nil || !pia.BoundByMaker || !pia.GuestRole {
		t.Errorf("a guest's guest: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", key, `{"name":"ole","role":"viewer"}`); code != 403 {
		t.Errorf("a viewer made by a guest: %d %s", code, text)
	}
}

// The flag is set and taken away by the roles routes, judged with the set on
// the role the request leaves, never on a fixed role.
func TestGuestFlagOfARole(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).ts
	call := func(what, method, path, body string, want int, code string) string {
		t.Helper()
		status, text := callAPI(t, ts, method, path, "secret", body)
		if status != want || answerCode(text) != code {
			t.Errorf("%s: %d %s, want %d %q", what, status, text, want, code)
		}
		return text
	}
	if text := call("a guest role made", "POST", "/api/v1/roles", `{"key":"lodger","capabilities":["read"],"guest":true}`, 201, ""); !strings.Contains(text, `"guest": true`) {
		t.Errorf("made with the flag: %s", text)
	}
	call("made with a capability outside the six", "POST", "/api/v1/roles", `{"key":"bad","capabilities":["read","configure"],"guest":true}`, 400, "guest_capability")
	call("made as owner", "POST", "/api/v1/roles", `{"key":"owner","guest":true}`, 403, "role_immutable")
	call("made as integration", "POST", "/api/v1/roles", `{"key":"integration","guest":true}`, 403, "role_immutable")
	call("the flag on owner", "PUT", "/api/v1/roles/owner", `{"guest":true}`, 403, "role_immutable")
	call("the flag on integration", "PUT", "/api/v1/roles/integration", `{"guest":true}`, 403, "role_immutable")

	call("a plain role", "POST", "/api/v1/roles", `{"key":"night","capabilities":["read","configure"]}`, 201, "")
	call("the flag on a role that holds more", "PUT", "/api/v1/roles/night", `{"guest":true}`, 400, "guest_capability")
	call("the flag and the set of one request", "PUT", "/api/v1/roles/night", `{"guest":true,"capabilities":["read"]}`, 200, "")
	call("a capability outside the six on a guest role", "PUT", "/api/v1/roles/night", `{"capabilities":["read","configure"]}`, 400, "guest_capability")
	call("guests and the six on a guest role", "PUT", "/api/v1/roles/night", `{"capabilities":["read","guests"]}`, 200, "")
	text := call("the flag off and a capability outside on, in one", "PUT", "/api/v1/roles/night", `{"guest":false,"capabilities":["read","configure"]}`, 200, "")
	if !strings.Contains(text, `"guest": false`) || !strings.Contains(text, "configure") {
		t.Errorf("the role left: %s", text)
	}
	call("a role that is not there", "PUT", "/api/v1/roles/nobody", `{"guest":true}`, 404, "role_not_found")
}

// A guest role that holds a capability that needs a second factor limits its
// users at sign-in, with no code of its own.
func TestGuestRoleWithAMarkedCapability(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if err := st.SetCapabilitySecondFactor(t.Context(), "lock", true, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/roles", "secret", `{"key":"locker","capabilities":["read","lock"],"guest":true}`); code != 201 {
		t.Fatalf("the role: %d %s", code, text)
	}
	lea := m.r().user(t, "lea", "locker", 0)
	code, text := callAPI(t, m.ts, "GET", "/api/v1/me", m.r().session(t, lea), "")
	var me meView
	if code != 200 || json.Unmarshal([]byte(text), &me) != nil || !slices.Contains(me.Withheld, "lock") || slices.Contains(me.Capabilities, "lock") {
		t.Errorf("a marked guest role at sign-in: %d %s", code, text)
	}
}

// The flag taken away asks for the password and takes the role's own
// capabilities; turned on it asks nothing.
func TestGuestFlagAsks(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	st := opts.Store
	if err := st.SetPassword(t.Context(), store.BootstrapUser, "placeholder-pass-0", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRole(t.Context(), store.Role{Key: "lodger", Guest: true, Capabilities: []string{"read", "lock"}}, 0); err != nil {
		t.Fatal(err)
	}
	code, answer := askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", "secret", `{"guest":false}`, "")
	wantAsk(t, "the flag off", code, answer, 403, "password_needed")
	owner, _, err := st.User(t.Context(), store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", "secret", `{"guest":false}`, proofFor(t, r.s, owner.ID))
	wantAsk(t, "the flag off, proved", code, answer, 200, "")
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", "secret", `{"guest":true}`, "")
	wantAsk(t, "the flag on", code, answer, 200, "")

	// an editor without the role's capabilities takes no flag away
	if _, err := st.AddRole(t.Context(), store.Role{Key: "editor", Capabilities: []string{"roles", "read"}}, 0); err != nil {
		t.Fatal(err)
	}
	ed, err := st.AddUser(t.Context(), store.User{Name: "eddy", Role: "editor"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, secret, err := st.AddToken(t.Context(), ed.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", secret, `{"guest":false}`, "")
	wantAsk(t, "the flag off without lock", code, answer, 403, "capability_required")
	// nor, holding what the role has, adds with the flag off what it lacks
	if _, err := st.AddRole(t.Context(), store.Role{Key: "locker", Capabilities: []string{"roles", "read", "lock"}}, 0); err != nil {
		t.Fatal(err)
	}
	lou, err := st.AddUser(t.Context(), store.User{Name: "lou", Role: "locker"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, locks, err := st.AddToken(t.Context(), lou.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", locks, `{"guest":false,"capabilities":["read","lock","configure"]}`, "")
	wantAsk(t, "the flag off and configure added", code, answer, 403, "capability_required")
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/roles/lodger", secret, `{"name":"Lodger"}`, "")
	wantAsk(t, "its name", code, answer, 200, "")
}

// The flag turned on narrows the users of the role signed in at once, and taken
// away widens them: over the REST answers, the stream and push. A user with a
// stay stays scoped where the flag goes (D56-A).
func TestGuestFlagReachesTheUsersSignedIn(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	st := v.st
	if _, err := st.AddRole(t.Context(), store.Role{Key: "tenant", Capabilities: []string{"read", "preferences", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	uma, key := v.guest(t, "uma", "tenant", 0)
	una, keyUna := v.guest(t, "una", "tenant", 0)
	v.stayBetween(t, clock, "casa", una.Name, -1, 1)
	svc := pushService(t, v.ts)
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/me/push", key, svc.Subscription("/send/uma", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	subs, err := st.PushSubscriptions(t.Context(), uma.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	room := notify.Notification{Kind: notify.KindWindowOpen, Cube: "KEQ0000100", Room: 1, Serial: "MEQ0000001", Time: clock.Now(), URL: "/"}
	cubes := func(what, token string, open bool) {
		t.Helper()
		code, text := callAPI(t, v.ts, "GET", "/api/v1/cubes", token, "")
		if open && code != 200 || !open && !muxNotFound(code, text) {
			t.Errorf("%s: GET /cubes %d %s", what, code, text)
		}
	}
	flag := func(on bool) {
		t.Helper()
		body := `{"guest":false}`
		if on {
			body = `{"guest":true}`
		}
		if code, text := callAPI(t, v.ts, "PUT", "/api/v1/roles/tenant", "secret", body); code != 200 {
			t.Fatalf("the flag %v: %d %s", on, code, text)
		}
	}
	// without the flag: uma is unscoped, una scoped by the stay
	cubes("uma before", key, true)
	cubes("una before", keyUna, false)
	stream := openCubeStream(t, v.ts, "KEQ0000100", "", key, nil)
	if !v.s.admitPush(t.Context(), subs[0], room) {
		t.Error("the push before the flag is refused")
	}

	flag(true)
	testkit.Eventually(t, "the stream of the house ended", stream.Ended)
	cubes("uma flagged", key, false)
	if v.s.admitPush(t.Context(), subs[0], room) {
		t.Error("a push of the house to a guest without a stay")
	}
	if code, _ := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", key, ""); code != http.StatusNotFound {
		t.Errorf("an apartment of no stay: %d", code)
	}

	flag(false)
	cubes("uma unflagged", key, true)
	cubes("una unflagged, with a stay (D56-A)", keyUna, false)
	wide := openCubeStream(t, v.ts, "KEQ0000100", "", key, nil)
	v.keepAlive("after the flag off", []eventStream{wide}, nil)
	if !v.s.admitPush(t.Context(), subs[0], room) {
		t.Error("the push after the flag off is refused")
	}
}

// A clear of a user's flags is held to the row judged: a user promoted between
// the judgement and the write is not cleared, and a flag gone meanwhile is not
// written into the audit.
func TestClearOfAUserPromotedMeanwhile(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"scoped", "bound_by_maker"} {
		for _, to := range []struct{ role, code string }{{store.RoleOwner, "user_owner_only"}, {store.RoleManager, "role_beyond_yours"}, {"", ""}} {
			var hook func()
			o := storeOptions(t, t.TempDir(), "secret")
			o.writeJudged = func() {
				if hook != nil {
					hook()
				}
			}
			ts := startServer(t, quiet(), withOptions(o)).ts
			st := o.Store
			if _, err := st.AddRole(t.Context(), store.Role{Key: "boss", Capabilities: []string{"users", "read", "preferences", "notifications", "audit", "units.read"}}, 0); err != nil {
				t.Fatal(err)
			}
			boss, err := st.AddUser(t.Context(), store.User{Name: "boss", Role: "boss"}, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			_, key, err := st.AddToken(t.Context(), boss.ID, store.TokenAPI, "test", time.Time{})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := st.AddUser(t.Context(), store.User{Name: "kim", Role: store.RoleViewer}, "", boss.ID); err != nil {
				t.Fatal(err)
			}
			set := func(value int) {
				if _, err := storekit.Raw(t, st).ExecContext(t.Context(), `UPDATE users SET `+field+` = ? WHERE name = 'kim'`, value); err != nil {
					t.Error(err)
				}
			}
			set(1)
			hook = func() {
				if to.role == "" {
					set(0) // cleared meanwhile: no change to write of
					return
				}
				if _, err := st.UpdateUser(t.Context(), "kim", func(u *store.User) error { u.Role = to.role; return nil }, 0); err != nil {
					t.Error(err)
				}
			}
			code, text := callAPI(t, ts, "PUT", "/api/v1/users/kim", key, `{"`+field+`":false}`)
			u, _, err := st.User(t.Context(), "kim")
			if err != nil {
				t.Fatal(err)
			}
			flag := u.Scoped
			if field == "bound_by_maker" {
				flag = u.BoundByMaker
			}
			if to.role != "" {
				if code != 403 || answerCode(text) != to.code || !flag {
					t.Errorf("%s, promoted to %s: %d %s, the flag %v", field, to.role, code, text, flag)
				}
				continue
			}
			if code != 200 || flag {
				t.Errorf("%s, gone meanwhile: %d %s", field, code, text)
			}
			// the line's "set" is what the request sent; "changes" what was done
			for _, row := range storekit.Events(t, st, store.EventQuery{Kind: "change", Server: true, Audit: true, Limit: 100}) {
				var line struct {
					Summary struct {
						Changes map[string]any `json:"changes"`
					} `json:"summary"`
				}
				if err := json.Unmarshal(row.Data, &line); err != nil {
					t.Fatal(err)
				}
				if _, named := line.Summary.Changes[field]; named {
					t.Errorf("%s: the audit names a change not made: %s", field, row.Data)
				}
			}
		}
	}
}

// The apartment key "events" is reserved; an apartment that has it keeps it.
func TestApartmentKeyEventsReserved(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	ts := startServer(t, quiet(), withOptions(o)).ts
	for _, body := range []string{`{"key":"events"}`, `{"key":" Events "}`} {
		if code, text := callAPI(t, ts, "POST", "/api/v1/apartments", "secret", body); code != 400 || answerCode(text) != "apartment_key_reserved" {
			t.Errorf("POST %s: %d %s", body, code, text)
		}
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/apartments", "secret", `{"key":"casa"}`); code != 201 {
		t.Fatalf("casa: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa", "secret", `{"key":"events"}`); code != 400 || answerCode(text) != "apartment_key_reserved" {
		t.Errorf("a key changed to it: %d %s", code, text)
	}
	if _, err := o.Store.AddApartment(t.Context(), store.Apartment{Key: "events"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"key":"events","name":"Old"}`, `{"name":"Older"}`} {
		if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/events", "secret", body); code != 200 {
			t.Errorf("the one that has it, %s: %d %s", body, code, text)
		}
	}
}

// The flag set by another between the read and the write: taking it off is
// judged again, asked, and takes the role's capabilities as they are then.
func TestOvertakenRoleFlag(t *testing.T) {
	t.Parallel()
	setFlag := func(t *testing.T, o overtakenRig, caps ...string) {
		if _, err := o.st.UpdateRole(t.Context(), "tenant", func(ro *store.Role) error {
			ro.Guest, ro.Capabilities = true, caps
			return nil
		}, 0); err != nil {
			t.Error(err)
		}
	}
	rig := func(t *testing.T) overtakenRig {
		o := newOvertakenRig(t)
		if _, err := o.st.AddRole(t.Context(), store.Role{Key: "tenant", Capabilities: []string{"read"}}, 0); err != nil {
			t.Fatal(err)
		}
		return o
	}
	flagged := func(t *testing.T, o overtakenRig) bool {
		ro, _, err := o.st.Role(t.Context(), "tenant")
		if err != nil {
			t.Fatal(err)
		}
		return ro.Guest
	}
	for _, w := range overtakenProofs {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			o := rig(t)
			proof := o.proof(t, w.proof)
			o.m.set(func() { setFlag(t, o, "read") })
			status, code := o.answered(t, "PUT", "/api/v1/roles/tenant", "secret", `{"guest":false}`, proof)
			if w.proof {
				wantAsk(t, "the change", status, code, 200, "")
				// the audit's change is from the row written, not the row read
				wantGuestChange(t, o.st, true, false)
			} else {
				wantAsk(t, "the change", status, code, 403, "password_needed")
			}
			if flagged(t, o) == w.proof {
				t.Errorf("the flag after it: %v", !w.proof)
			}
		})
	}
	t.Run("a capability the caller lacks meanwhile", func(t *testing.T) {
		t.Parallel()
		o := rig(t)
		if _, err := o.st.AddRole(t.Context(), store.Role{Key: "editor", Capabilities: []string{"roles", "read"}}, 0); err != nil {
			t.Fatal(err)
		}
		editor := userToken(t, o.st, "eddy", "editor")
		o.m.set(func() { setFlag(t, o, "read", "setpoint") })
		status, code := o.answered(t, "PUT", "/api/v1/roles/tenant", editor, `{"guest":false}`, "")
		wantAsk(t, "the change", status, code, 403, "capability_required")
		if !flagged(t, o) {
			t.Error("the flag taken off all the same")
		}
	})
	t.Run("a change of the set names no flag", func(t *testing.T) {
		t.Parallel()
		o := rig(t)
		o.m.set(func() { setFlag(t, o, "read", "setpoint") })
		status, code := o.answered(t, "PUT", "/api/v1/roles/tenant", "secret", `{"capabilities":["read"]}`, "")
		wantAsk(t, "the change", status, code, 200, "")
		wantGuestChange(t, o.st)
	})
}

// wantGuestChange checks the changes of "guest" the audit names: none, or
// one from the first value to the second.
func wantGuestChange(t *testing.T, st *store.Store, fromTo ...bool) {
	t.Helper()
	var got []bool
	for _, row := range storekit.Events(t, st, store.EventQuery{Kind: "change", Server: true, Audit: true, Limit: 100}) {
		var line struct {
			Summary struct {
				Changes map[string]struct{ From, To any } `json:"changes"`
			} `json:"summary"`
		}
		if err := json.Unmarshal(row.Data, &line); err != nil {
			t.Fatal(err)
		}
		if c, ok := line.Summary.Changes["guest"]; ok {
			from, _ := c.From.(bool)
			to, _ := c.To.(bool)
			got = append(got, from, to)
		}
	}
	if !slices.Equal(got, fromTo) {
		t.Errorf("the audit's changes of guest: %v, want %v", got, fromTo)
	}
}

// A guest's role made no guest role between the judging of a change and its
// write: the change is judged again, and is not the holder of guests' to make.
func TestOvertakenGuestRoleOfAUser(t *testing.T) {
	t.Parallel()
	o := newOvertakenRig(t)
	for _, r := range []store.Role{
		{Key: "warden", Capabilities: []string{"read", "setpoint", "guests"}},
		{Key: "tenant", Guest: true, Capabilities: []string{"read"}},
	} {
		if _, err := o.st.AddRole(t.Context(), r, 0); err != nil {
			t.Fatal(err)
		}
	}
	warden := userToken(t, o.st, "wanda", "warden")
	o.add(t, "tom", "tenant")
	o.m.set(func() {
		if _, err := o.st.UpdateRole(t.Context(), "tenant", func(ro *store.Role) error { ro.Guest = false; return nil }, 0); err != nil {
			t.Error(err)
		}
	})
	status, code := o.answered(t, "PUT", "/api/v1/users/tom", warden, `{"disabled":true}`, "")
	if status != 403 {
		t.Errorf("the change: %d %s", status, code)
	}
	if u := o.user(t, "tom"); u.Disabled {
		t.Error("written all the same")
	}
}
