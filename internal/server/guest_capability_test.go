// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The capabilities a guest role may hold (AP Apartments v1.4, D59-A and
// D60-B): scopeKept is the guest set and configure, from the one list.
func TestScopeKeptIsTheGuestSetAndConfigure(t *testing.T) {
	t.Parallel()
	want := append(store.GuestCapabilities(), "configure")
	if !slices.Equal(sorted(scopeKept...), sorted(want...)) {
		t.Errorf("scopeKept %v, want the guest set %v and configure", scopeKept, store.GuestCapabilities())
	}
	if slices.Contains(store.GuestCapabilities(), "configure") {
		t.Error("the guest set holds configure")
	}
	for _, c := range store.GuestCapabilities() {
		if !validCapability(c) {
			t.Errorf("%s is no capability", c)
		}
		for _, inc := range includes[c] {
			t.Errorf("a guest capability %s includes %s", c, inc)
		}
	}
}

// A principal whose role has the guest flag holds no more than the guest
// set, whatever the role's rows say: rows written around the store (a hand
// edit, an old dev store) may hold configure and what a scope drops. A
// resident whose role is no guest role keeps configure.
func TestGuestRolePrincipalDropsWhatTheRowsHold(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	ctx := t.Context()
	raw := storekit.Raw(t, r.s.opts.Store)
	// the built-in guest, with configure and an update written by raw SQL
	for _, c := range []string{"configure", "update"} {
		if _, err := raw.ExecContext(ctx, `INSERT INTO role_capabilities (role_id, capability) SELECT id, ? FROM roles WHERE key = 'guest'`, c); err != nil {
			t.Fatal(err)
		}
	}
	// a created role flagged as a guest role by raw SQL, holding lock and configure
	if _, err := r.s.opts.Store.AddRole(ctx, store.Role{Key: "hand", Capabilities: []string{"read", "lock", "configure", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `UPDATE roles SET guest = 1 WHERE key = 'hand'`); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		role string
		want []string
	}{
		{store.RoleGuest, []string{"read", "setpoint", "units.read"}},
		{"hand", []string{"guests", "lock", "read"}},
	} {
		u := r.user(t, "g-"+c.role, c.role, 0)
		r.stay(t, "casa", u.Name, -1, fh(1))
		p := r.principal(t, r.key(t, u))
		if got := heldList(p); !slices.Equal(got, c.want) {
			t.Errorf("%s holds %v, want %v", c.role, got, c.want)
		}
		if p.has("configure") {
			t.Errorf("%s holds configure", c.role)
		}
	}
	// a role that is no guest role keeps configure under a scope
	if _, err := r.s.opts.Store.AddRole(ctx, store.Role{Key: "resident", Capabilities: []string{"read", "setpoint", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	u := r.user(t, "res", "resident", 0)
	r.stay(t, "casa", u.Name, -1, fh(1))
	p := r.principal(t, r.key(t, u))
	if !p.scoped() || !p.has("configure") {
		t.Errorf("a scoped resident: scoped %v, holds %v", p.scoped(), heldList(p))
	}
}

// A scoped resident whose role is no guest role sets its room's config
// through its apartment's route.
func TestScopedResidentSetsItsRoomConfig(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	gina, key := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	room := v.room["KEQ0000300"][2]
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+room+"/config", key, `{"comfort_temp": 22}`); code != 200 {
		t.Fatalf("a scoped resident's room config: %d %s", code, text)
	}
}

// The roles routes refuse a capability on a guest role with 400
// guest_capability naming it, and take those a guest role may hold; the
// list shows the flag and the guest set.
func TestRolesRoutesHoldTheGuestRule(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	code, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/guest", "secret", `{"capabilities":["read","configure"]}`)
	if code != 400 || answerCode(text) != "guest_capability" {
		t.Fatalf("configure on the guest role: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/guest", "secret", `{"capabilities":["read","update"]}`); code != 400 || answerCode(text) != "guest_capability" {
		t.Errorf("update on the guest role: %d %s", code, text)
	}
	all := `{"capabilities":["read","setpoint","lock","preferences","notifications","guests"]}`
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/guest", "secret", all); code != 200 {
		t.Fatalf("the guest set on the guest role: %d %s", code, text)
	}
	// another role is as before
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/operator", "secret", `{"capabilities":["read","configure"]}`); code != 200 {
		t.Errorf("configure on operator: %d %s", code, text)
	}
	var list struct {
		Roles []struct {
			Key   string `json:"key"`
			Guest bool   `json:"guest"`
		} `json:"roles"`
		Guest []string `json:"guest_capabilities"`
	}
	text2 := ""
	if code, text2 = callAPI(t, r.ts, "GET", "/api/v1/roles", "secret", ""); code != 200 {
		t.Fatal(code, text2)
	}
	if err := json.Unmarshal([]byte(text2), &list); err != nil {
		t.Fatal(err)
	}
	flags := map[string]bool{}
	for _, ro := range list.Roles {
		flags[ro.Key] = ro.Guest
	}
	if !flags["guest"] || flags["operator"] || !slices.Equal(sorted(list.Guest...), sorted(store.GuestCapabilities()...)) {
		t.Errorf("guest flags %v, guest set %v", flags, list.Guest)
	}
}

// rawCapability writes a capability into the rows of a role by raw SQL, as a
// store from before the rule, a hand edit or an old dev store would have it.
func rawCapability(t *testing.T, s *Server, role, capability string) {
	t.Helper()
	if _, err := storekit.Raw(t, s.opts.Store).ExecContext(t.Context(), `INSERT OR IGNORE INTO role_capabilities (role_id, capability) SELECT id, ? FROM roles WHERE key = ?`, capability, role); err != nil {
		t.Fatal(err)
	}
}

// GET /api/v1/me, holds() and the keepScopedFor of an unreadable or empty role
// all cut a guest role to the guest set, whatever its rows hold.
func TestGuestRoleCutAtEveryCallSite(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	ctx := t.Context()
	rawCapability(t, r.s, store.RoleGuest, "configure")
	g := r.user(t, "gme", store.RoleGuest, 0)
	r.stay(t, "casa", g.Name, -1, fh(1))
	key := r.key(t, g)

	// /me
	var me meView
	if code := getJSON(t, r.ts, key, "/api/v1/me", &me); code != 200 {
		t.Fatalf("me: %d", code)
	}
	if slices.Contains(me.Capabilities, "configure") || !slices.Contains(me.Capabilities, "read") {
		t.Errorf("/me lists %v for a guest role whose rows hold configure", me.Capabilities)
	}

	// holds (notifications and pushes)
	if ok, err := r.s.holds(ctx, g, "configure"); err != nil || ok {
		t.Errorf("holds configure for a guest role: %v %v", ok, err)
	}
	if ok, err := r.s.holds(ctx, g, "read"); err != nil || !ok {
		t.Errorf("holds read for a guest role: %v %v", ok, err)
	}
	if _, err := r.s.opts.Store.AddRole(ctx, store.Role{Key: "resident", Capabilities: []string{"read", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	res := r.user(t, "gres", "resident", 0)
	r.stay(t, "casa", res.Name, -1, fh(1))
	if ok, err := r.s.holds(ctx, res, "configure"); err != nil || !ok {
		t.Errorf("holds configure for a scoped resident: %v %v", ok, err)
	}

	// a role that cannot be read, or none, is a guest role: it fails closed
	set := map[string]bool{"read": true, "setpoint": true, "configure": true, "update": true}
	for _, role := range []string{"nosuchrole", ""} {
		got, err := r.s.keepScopedFor(ctx, set, store.User{Name: "x", Role: role})
		if err != nil || got["configure"] || got["update"] || !got["read"] || !got["setpoint"] {
			t.Errorf("role %q: %v %v", role, got, err)
		}
	}
}

// A call through an integration is cut to the guest set where its own user,
// or the user it is linked to, has a guest role.
func TestGuestRoleCutThroughAnIntegration(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	ctx := t.Context()
	rawCapability(t, r.s, store.RoleGuest, "configure")
	guest := r.user(t, "gint", store.RoleGuest, 0)
	wide := r.user(t, "wint", "wide", 0)
	all := setOf(capabilities)
	act := func(own, linked store.User) *principal {
		t.Helper()
		id := store.IntegrationIdentity{RealUserID: own.ID, EffectiveUserID: own.ID}
		if linked.ID != 0 {
			id.EffectiveUserID = linked.ID
		}
		p := &principal{mode: modeUsers, caps: all, off: map[string]bool{}}
		q, refused := r.s.actingFor(ctx, p, all, &store.Integration{}, &id, LevelControl, r.s.now())
		if refused != nil {
			t.Fatalf("actingFor: %+v", refused)
		}
		return q
	}
	for _, c := range []struct {
		what        string
		own, linked store.User
	}{
		{"a guest role's own user", guest, store.User{}},
		{"a guest role's linked user", wide, guest},
		{"a guest role's own user, linked to another", guest, wide},
	} {
		q := act(c.own, c.linked)
		if q.scope == nil || q.has("configure") || !q.has("read") {
			t.Errorf("%s: scoped %v, holds %v", c.what, q.scope != nil, heldList(q))
		}
	}
}

// The rank rule of a scoped maker whose role is a guest role uses the guest
// set: it never outranks a role holding configure, even where its own rows
// were hand-edited to hold it; a resident does.
func TestGuestMakerRank(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	ctx := t.Context()
	st := r.s.opts.Store
	raw := storekit.Raw(t, st)
	for key, caps := range map[string][]string{
		"cfg":   {"read", "configure"},
		"plain": {"read", "setpoint"},
		"host":  {"read", "setpoint", "guests"},
		"res":   {"read", "setpoint", "guests", "configure"},
	} {
		if _, err := st.AddRole(ctx, store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	// "host" becomes a guest role, its rows hand-edited to hold configure too
	if _, err := raw.ExecContext(ctx, `UPDATE roles SET guest = 1 WHERE key = 'host'`); err != nil {
		t.Fatal(err)
	}
	rawCapability(t, r.s, "host", "configure")
	access := func(p *principal) access { return r.s.accessOf(ctx, p, "someone") }

	g := r.user(t, "g", "host", 0)
	r.stay(t, "casa", g.Name, -1, fh(1))
	gp := r.principal(t, r.key(t, g))
	if gp.has("configure") {
		t.Errorf("the guest-role maker holds configure: %v", heldList(gp))
	}
	ga := access(gp)
	if ga.outranks("cfg") {
		t.Error("a guest-role maker (rows hand-edited to configure) outranks a role holding configure")
	}
	if !ga.outranks("plain") {
		t.Error("a guest-role maker does not outrank a role within the guest set")
	}
	// a session too (the limited path: the lifts)
	if gs := access(r.principal(t, r.session(t, g))); gs.outranks("cfg") {
		t.Error("a guest-role maker's session outranks a role holding configure")
	}
	// end to end
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", r.key(t, g), `{"name":"made1","role":"cfg"}`); code != http.StatusForbidden || answerCode(text) != "role_beyond_yours" {
		t.Errorf("a guest-role maker made a user of a role holding configure: %d %s", code, text)
	}
	// a resident keeps configure and outranks
	rr := r.user(t, "rr", "res", 0)
	r.stay(t, "casa", rr.Name, -1, fh(1))
	rp := r.principal(t, r.key(t, rr))
	if !rp.has("configure") || !access(rp).outranks("cfg") {
		t.Errorf("a resident: holds %v, outranks cfg %v", heldList(rp), access(rp).outranks("cfg"))
	}
}

// A guest role's PUT with a capability it cannot hold is refused before the
// password is asked: a session without a recent password gets 400, where a
// change that adds to another role gets 403 password_needed.
func TestGuestRolePutRefusesBeforeAsking(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	own := "/api/v1/users/" + store.BootstrapUser
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":"bolted-gate-1"}`); code != 200 {
		t.Fatalf("the owner's first password: %d %s", code, text)
	}
	sess := passwordSignIn(t, ts, store.BootstrapUser, "bolted-gate-1")
	c.step(passwordFresh)
	if _, err := st.AddRole(t.Context(), store.Role{Key: "plain", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	code, answer := askedWith(t, ts, "PUT", "/api/v1/roles/plain", sess, `{"capabilities":["read","setpoint"]}`, "")
	wantAsk(t, "a capability added to another role", code, answer, 403, "password_needed")
	code, answer = askedWith(t, ts, "PUT", "/api/v1/roles/guest", sess, `{"capabilities":["read","configure"]}`, "")
	wantAsk(t, "configure on the guest role", code, answer, 400, "guest_capability")
}
