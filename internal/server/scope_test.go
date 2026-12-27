// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The scope on a principal (scope.go; AP Apartments v1.4, Block 9, part
// 9b): who is scoped, what a scoped principal keeps of its capabilities,
// that it is read at the call's own now by every place that builds a
// principal, and that a scope that cannot be read refuses. The stays are
// made through the store, since the stay routes answer 501 until Block 12.

// scopeRig is a server on a store whose clock, and the server's, the test
// moves; an apartment casa with a room of a second Cube and another,
// villa, with a second room; and a scope read that notes its time and
// fails where the test says.
type scopeRig struct {
	*rig
	clock *testkit.Clock
	rooms []store.Room // casa's is [0], villa's [1]

	mu       sync.Mutex
	nows     []time.Time
	fails    error
	failUser int64 // reads of this user fail, others not (0: none)
	failFor  error
}

// scopeWide is a role that holds the kept capabilities and others beside them,
// among them update, which includes restart.
var scopeWide = []string{"read", "setpoint", "lock", "configure", "preferences", "guests", "notifications", "rename", "structure", "pair", "apartments",
	"users", "passwords", "update", "backup.retry", "units.read", "units.control"}

func startScope(t *testing.T) *scopeRig {
	t.Helper()
	sr := &scopeRig{clock: testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))}
	opts := storeOptionsAt(t, t.TempDir(), "secret", sr.clock.Now)
	opts.clock = kitClock{sr.clock}
	opts.scopeRead = sr.read
	sr.rig = startServer(t, withOptions(opts))
	st, ctx := sr.s.opts.Store, t.Context()
	cube, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000200", Configured: true, Name: "second"})
	if err != nil {
		t.Fatal(err)
	}
	if sr.rooms, err = st.SyncRooms(ctx, cube.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	for i, key := range []string{"casa", "villa"} {
		if _, err := st.AddApartment(ctx, store.Apartment{Key: key, Name: key}, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := st.AddApartmentRoom(ctx, key, sr.rooms[i].UUID, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.AddRole(ctx, store.Role{Key: "wide", Capabilities: scopeWide}, 0); err != nil {
		t.Fatal(err)
	}
	return sr
}

// read is the server's read of a scope, noting its time.
func (r *scopeRig) read(ctx context.Context, u store.User, now time.Time) (*store.Scope, error) {
	r.mu.Lock()
	r.nows = append(r.nows, now)
	fails := r.fails
	if r.failUser != 0 && u.ID == r.failUser {
		fails = r.failFor
	}
	r.mu.Unlock()
	if fails != nil {
		return nil, fails
	}
	return r.s.opts.Store.ScopeOf(ctx, u, now)
}

// failWith makes every read of a scope fail with err, none for nil.
func (r *scopeRig) failWith(err error) {
	r.mu.Lock()
	r.fails = err
	r.mu.Unlock()
}

// failUserWith makes the reads of the scope of one user fail with err, the
// others' not; 0 clears it.
func (r *scopeRig) failUserWith(id int64, err error) {
	r.mu.Lock()
	r.failUser, r.failFor = id, err
	r.mu.Unlock()
}

// lastNow is the time of the last read, and clears the notes.
func (r *scopeRig) lastNow(t *testing.T) time.Time {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.nows) == 0 {
		t.Fatal("no scope was read")
	}
	at := r.nows[len(r.nows)-1]
	r.nows = nil
	return at
}

// local is the local date-time h hours from the clock in the server's zone.
func (r *scopeRig) local(h float64) string {
	return r.clock.Now().Add(time.Duration(h * float64(time.Hour))).In(zurich).Format(store.LocalLayout)
}

// user adds a user of the role, made by the user by (0 for none).
func (r *scopeRig) user(t *testing.T, name, role string, by int64) store.User {
	t.Helper()
	u, err := r.s.opts.Store.AddUser(t.Context(), store.User{Name: name, Role: role}, "", by)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// stay puts the user into the apartment from h1 hours from now to h2, "" for
// an open end (a negative end is the clock's: use endAt).
func (r *scopeRig) stay(t *testing.T, apt, who string, from float64, to *float64) store.Stay {
	t.Helper()
	st := r.s.opts.Store
	ends, past := "", to != nil && *to <= 0
	if past {
		// the store refuses a stay that ends in the past: it is made to end
		// ahead and the row is moved back, as a clock that ran on would have
		ends = r.local(1)
	} else if to != nil {
		ends = r.local(*to)
	}
	s, err := st.AddStay(t.Context(), apt, who, r.local(from), ends, 0)
	if err != nil {
		t.Fatal(err)
	}
	if past {
		if _, err := storekit.Raw(t, st).ExecContext(t.Context(), `UPDATE apartment_users SET ends_local = ? WHERE uuid = ?`, r.local(*to), s.ID); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func fh(h float64) *float64 { return &h }

// key is an API key of the user, the session a browser's.
func (r *scopeRig) key(t *testing.T, u store.User) string {
	t.Helper()
	_, secret, err := r.s.opts.Store.AddToken(t.Context(), u.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

func (r *scopeRig) session(t *testing.T, u store.User) string {
	t.Helper()
	_, secret, err := r.s.opts.Store.AddSession(t.Context(), u.ID, "browser", r.clock.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// principal is the principal of the token as the server resolves it now.
func (r *scopeRig) principal(t *testing.T, secret string) *principal {
	t.Helper()
	tok, ok, err := r.s.opts.Store.TokenByHash(t.Context(), store.HashToken(secret))
	if err != nil || !ok {
		t.Fatalf("the token: %v %v", ok, err)
	}
	p, err := r.s.principalFor(t.Context(), tok, r.s.now())
	if err != nil {
		t.Fatalf("principalFor: %v", err)
	}
	return p
}

func heldList(p *principal) []string {
	return slices.Sorted(slices.Values(heldCaps(p.caps, p.off)))
}

func sorted(list ...string) []string { return slices.Sorted(slices.Values(list)) }

// kept is the role's set less what D4-A drops.
func kept(role []string) []string {
	var out []string
	for _, c := range role {
		if slices.Contains(scopeKept, c) {
			out = append(out, c)
		}
	}
	return sorted(out...)
}

// What D4-A drops is exactly what scopeKept leaves out, and what is kept
// includes nothing that is dropped, so that the drop can leave p.caps alone.
func TestScopeKeptIncludesNothingDropped(t *testing.T) {
	t.Parallel()
	for _, c := range scopeKept {
		if !validCapability(c) {
			t.Errorf("%s is no capability", c)
		}
		for _, inc := range includes[c] {
			t.Errorf("a kept capability %s includes %s", c, inc)
		}
	}
	want := sorted("read", "setpoint", "lock", "configure", "preferences", "guests", "notifications", "units.read", "units.control")
	if got := sorted(scopeKept...); !slices.Equal(got, want) {
		t.Errorf("kept %v, want %v", got, want)
	}
}

// A scoped principal keeps the heating units' two where its role holds them
// (AP HeatSource), and gets none where it does not.
func TestScopedPrincipalKeepsUnits(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	for _, c := range []struct {
		name, role    string
		read, control bool
	}{
		{"holds both", "wide", true, true},
		{"the guest role", store.RoleGuest, true, false},
	} {
		u := r.user(t, "u-"+c.role, c.role, 0)
		r.stay(t, "casa", u.Name, -1, fh(1))
		p := r.principal(t, r.key(t, u))
		if !p.scoped() || p.has("units.read") != c.read || p.has("units.control") != c.control {
			t.Errorf("%s: scoped %v, holds %v", c.name, p.scoped(), heldList(p))
		}
	}
}

// The plan's table at the principal: roles, scoped or not, the maker chain,
// the clock's edges and a limited session.
func TestScopedPrincipal(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	casa, villa := []string{r.rooms[0].UUID}, []string{r.rooms[1].UUID}
	keptWide := kept(scopeWide)

	// a role that holds a capability that needs a second factor, and one the
	// scope drops
	if _, err := r.s.opts.Store.AddRole(t.Context(), store.Role{Key: "marked", Capabilities: []string{"read", "guests", "users", "update"}}, 0); err != nil {
		t.Fatal(err)
	}
	requireFactor(t, r.s.opts.Store, "guests", "users")

	type row struct {
		name  string
		role  string
		setup func(u store.User)
		rooms []string // nil: unscoped; []string{}: scoped, empty
		held  []string
	}
	empty := []string{}
	rows := []row{
		{"a role that is no guest's, with no stay: unscoped", "wide", func(store.User) {}, nil, sorted(append(slices.Clone(scopeWide), "restart")...)},
		{"the guest role with no stay: the empty set, not unscoped", store.RoleGuest, func(store.User) {}, empty, sorted("read", "setpoint", "units.read")},
		{"a stay holding now", "wide", func(u store.User) { r.stay(t, "casa", u.Name, -1, fh(1)) }, casa, keptWide},
		{"an open end", "wide", func(u store.User) { r.stay(t, "villa", u.Name, -1, nil) }, villa, keptWide},
		{"a stay to come only: scoped, empty", "wide", func(u store.User) { r.stay(t, "casa", u.Name, 2, fh(3)) }, empty, keptWide},
		{"a stay past only: scoped, empty", "wide", func(u store.User) { r.stay(t, "casa", u.Name, -3, fh(-1)) }, empty, keptWide},
		{"a gap between two stays", "wide", func(u store.User) {
			r.stay(t, "casa", u.Name, -5, fh(-3))
			r.stay(t, "villa", u.Name, 3, fh(5))
		}, empty, keptWide},
		{"two stays at once: both apartments' rooms", "wide", func(u store.User) {
			r.stay(t, "casa", u.Name, -1, fh(1))
			r.stay(t, "villa", u.Name, -1, fh(1))
		}, sorted(append(slices.Clone(casa), villa...)...), keptWide},
		{"a stay ending exactly now is past", "wide", func(u store.User) { r.stay(t, "casa", u.Name, -2, fh(0)) }, empty, keptWide},
		{"the guest role in an apartment", store.RoleGuest, func(u store.User) { r.stay(t, "casa", u.Name, -1, fh(1)) }, casa, sorted("read", "setpoint", "units.read")},
	}
	for i, c := range rows {
		t.Run(c.name, func(t *testing.T) {
			u := r.user(t, fmt.Sprintf("u%d", i), c.role, 0)
			c.setup(u)
			p := r.principal(t, r.key(t, u))
			if c.rooms == nil {
				if p.scope != nil || p.scoped() {
					t.Fatalf("scoped: %+v", p.scope)
				}
			} else {
				if p.scope == nil || !p.scoped() {
					t.Fatal("not scoped")
				}
				if !slices.Equal(p.scope.Rooms, c.rooms) {
					t.Errorf("rooms %v, want %v", p.scope.Rooms, c.rooms)
				}
			}
			if got := heldList(p); !slices.Equal(got, c.held) {
				t.Errorf("holds %v, want %v", got, c.held)
			}
			if c.rooms != nil {
				for _, dropped := range []string{"rename", "structure", "pair", "apartments", "users", "passwords", "update", "restart", "backup.retry"} {
					if p.has(dropped) {
						t.Errorf("a scoped principal holds %s", dropped)
					}
				}
			}
		})
	}

	t.Run("a maker's users are bound by its scope", func(t *testing.T) {
		mk := r.user(t, "maker", "wide", 0)
		r.stay(t, "casa", mk.Name, -1, fh(1))
		kid := r.user(t, "kid", "wide", mk.ID)
		grand := r.user(t, "grand", "wide", kid.ID)
		for _, u := range []store.User{mk, kid, grand} {
			p := r.principal(t, r.key(t, u))
			if p.scope == nil || !slices.Equal(p.scope.Rooms, casa) || !slices.Equal(heldList(p), keptWide) {
				t.Errorf("%s: %+v %v", u.Name, p.scope, heldList(p))
			}
		}
		// a stay of its own bounds the made user further, never wider
		r.stay(t, "villa", kid.Name, -1, fh(1))
		if p := r.principal(t, r.key(t, kid)); p.scope == nil || len(p.scope.Rooms) != 0 {
			t.Errorf("a stay of another apartment than the maker's: %+v", p.scope)
		}
		// the maker's stay ends: the made have none, and none is written
		r.clock.Add(2 * time.Hour)
		for _, u := range []store.User{mk, grand} {
			if p := r.principal(t, r.key(t, u)); p.scope == nil || len(p.scope.Rooms) != 0 {
				t.Errorf("%s after the maker's end: %+v", u.Name, p.scope)
			}
		}
		r.clock.Add(-2 * time.Hour)
	})

	t.Run("a manager put into an apartment after making users: no bound", func(t *testing.T) {
		mk := r.user(t, "late", "wide", 0)
		kid := r.user(t, "latekid", "wide", mk.ID)
		r.stay(t, "casa", mk.Name, -1, fh(1))
		if p := r.principal(t, r.key(t, kid)); p.scope != nil {
			t.Errorf("bound by a maker that was not scoped: %+v", p.scope)
		}
		if p := r.principal(t, r.key(t, mk)); p.scope == nil {
			t.Error("the maker is not scoped")
		}
	})

	t.Run("a removed maker leaves its users the scope it had", func(t *testing.T) {
		mk := r.user(t, "gone", "wide", 0)
		r.stay(t, "villa", mk.Name, -1, fh(1))
		kid := r.user(t, "gonekid", "wide", mk.ID)
		if err := r.s.opts.Store.DeleteUser(t.Context(), mk.Name, 0); err != nil {
			t.Fatal(err)
		}
		if p := r.principal(t, r.key(t, kid)); p.scope == nil || !slices.Equal(p.scope.Rooms, villa) || !slices.Equal(heldList(p), keptWide) {
			t.Errorf("after the maker's removal: %+v %v", p.scope, heldList(p))
		}
	})

	t.Run("a limited and scoped session", func(t *testing.T) {
		scoped := r.user(t, "limscoped", "marked", 0)
		r.stay(t, "casa", scoped.Name, -1, fh(1))
		plain := r.user(t, "limplain", "marked", 0)
		// the scope drops users and update first, so the session is told it
		// lacks guests alone; the unscoped one lacks every marked one
		sp := r.principal(t, r.session(t, scoped))
		if !sp.limited || !sp.scoped() {
			t.Fatalf("limited %v scoped %v", sp.limited, sp.scoped())
		}
		if got := sorted(slices.Collect(maps.Keys(sp.withheld))...); !slices.Equal(got, []string{"guests"}) {
			t.Errorf("a limited, scoped session lacks %v, want guests alone", got)
		}
		if got := heldList(sp); !slices.Equal(got, []string{"read"}) {
			t.Errorf("holds %v", got)
		}
		pp := r.principal(t, r.session(t, plain))
		if got := sorted(slices.Collect(maps.Keys(pp.withheld))...); !slices.Equal(got, []string{"guests", "users"}) {
			t.Errorf("a limited session lacks %v, want guests and users", got)
		}
		// a key is never limited, and keeps the guests the scope keeps
		kp := r.principal(t, r.key(t, scoped))
		if kp.limited || !kp.has("guests") || kp.has("users") {
			t.Errorf("the key: limited %v, holds %v", kp.limited, heldList(kp))
		}
	})
}

// me lists what a scoped user holds, from the role and the scope, as the
// request's principal has it, on the sign-in's too; an integration's call
// lists what its chain leaves, the linked user's scope taken.
func TestScopedMeAndIntegrationLink(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	scoped := r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	plain := r.user(t, "plain", "wide", 0)
	meOf := func(bearer string, h map[string]string) meView {
		t.Helper()
		rec := sendFromWith(r.s, "GET", "/api/v1/me", lan, bearer, "", h)
		var me meView
		if json.Unmarshal(rec.Body.Bytes(), &me); rec.Code != 200 {
			t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
		}
		return me
	}
	if got, want := sorted(meOf(r.key(t, scoped), nil).Capabilities...), kept(scopeWide); !slices.Equal(got, want) {
		t.Errorf("a scoped user's me: %v, want %v", got, want)
	}
	if got := meOf(r.key(t, plain), nil).Capabilities; !slices.Contains(got, "restart") || !slices.Contains(got, "rename") {
		t.Errorf("an unscoped user's me: %v", got)
	}
	// a session's me, limited and scoped: the held set drops first
	if got := meOf(r.session(t, scoped), nil).Capabilities; slices.Contains(got, "rename") || !slices.Contains(got, "setpoint") {
		t.Errorf("a scoped session's me: %v", got)
	}

	// the chain: an integration whose user is linked to the scoped user
	i, key := registerHA(t, st, []string{"read", "setpoint", "rename", "structure", "update", "restart"})
	other := r.user(t, "other", "wide", 0)
	linked := func(id string, to store.User) {
		t.Helper()
		if me := actsAs(t, r.s, key, id, LevelAdmin); me.ActsFor == nil {
			t.Fatalf("%s: %+v", id, me)
		}
		if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+id, lan, "secret", `{"user":"`+to.Name+`"}`); rec.Code != 200 {
			t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
		}
	}
	linked(haAnna, scoped)
	linked(haBruno, other)
	chain := actsAs(t, r.s, key, haAnna, LevelAdmin)
	if got := sorted(chain.Capabilities...); !slices.Equal(got, sorted("read", "setpoint")) {
		t.Errorf("a call for a scoped linked user: %v", got)
	}
	if got := actsAs(t, r.s, key, haBruno, LevelAdmin).Capabilities; !slices.Contains(got, "rename") || !slices.Contains(got, "restart") {
		t.Errorf("a call for an unscoped linked user: %v", got)
	}
	// the integration's own key stays unscoped
	if got := meOf(key, nil).Capabilities; !slices.Contains(got, "rename") {
		t.Errorf("the integration's own key: %v", got)
	}
	// the stream's principal of the call carries the scope of the user it acts as
	rec := sendFromWith(r.s, "GET", "/api/v1/me", lan, key, "", as(haAnna, LevelAdmin))
	var via meView
	if json.Unmarshal(rec.Body.Bytes(), &via); rec.Code != 200 || via.ActsFor == nil || via.ActsFor.ID != haAnna || via.User == nil || via.User.Name != "scoped" {
		t.Fatalf("the call: %d %s", rec.Code, rec.Body.String())
	}
	if got := sorted(via.Capabilities...); !slices.Equal(got, sorted("read", "setpoint")) {
		t.Errorf("the call's me: %v", got)
	}
}

// admittedNow, stillActsFor and admitPush read the scope at the call's own
// now: the server's clock, never the wall's, so that a test (and Block 11's
// timer) can move it; admittedNow gives the scope of that moment.
func TestScopeIsKeptAtTheCallsNow(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	casa, villa := []string{r.rooms[0].UUID}, []string{r.rooms[1].UUID}
	if _, err := st.AddRole(t.Context(), store.Role{Key: "pusher", Capabilities: []string{"read", "notifications", "backup.retry"}}, 0); err != nil {
		t.Fatal(err)
	}
	anna := r.user(t, "anna", "pusher", 0)
	r.stay(t, "casa", anna.Name, -1, fh(1))
	secret := r.key(t, anna)
	// the request: resolve reads at the server's time, which is not the wall's
	// (a route that reads no scope of its own: me reads one more; a scoped user
	// has no /cubes route since the route modes, so the call is its preferences')
	r.clock.Add(30 * time.Minute)
	if rec := sendFrom(r.s, "GET", "/api/v1/me/preferences", lan, secret, ""); rec.Code != 200 {
		t.Fatalf("preferences: %d", rec.Code)
	}
	if len(r.nows) != 1 {
		t.Errorf("a request read %d scopes, want 1", len(r.nows))
	}
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("a request read the scope at %v, the clock is %v", at, r.clock.Now())
	}
	r.clock.Add(-30 * time.Minute)

	// admittedNow, before and after the stay's end
	p := r.principal(t, secret)
	r.lastNow(t)
	np, ok := r.s.admittedNow(t.Context(), p)
	if !ok || !slices.Equal(np.scope.Rooms, casa) {
		t.Fatalf("admittedNow now: %v %+v", ok, np)
	}
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("admittedNow read at %v, the clock is %v", at, r.clock.Now())
	}
	r.clock.Add(2 * time.Hour)
	np, ok = r.s.admittedNow(t.Context(), p)
	if !ok || np.scope == nil || len(np.scope.Rooms) != 0 {
		t.Fatalf("admittedNow after the end: %v %+v", ok, np)
	}
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("admittedNow read at %v, the clock is %v", at, r.clock.Now())
	}
	r.clock.Add(-2 * time.Hour)

	// admitPush: a scoped holder is sent what needs notifications only
	subscribePush(t, r.ts, "anna", secret)
	subs, err := st.PushSubscriptions(t.Context(), anna.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	r.lastNow(t)
	failed := notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": "x"}, Time: r.clock.Now(), URL: "/"}
	// the user's own account's: under AP Apartments v1.5, Block 11 a scoped user is told of its rooms
	// and its own account, not of a Cube (no room)
	told := notify.Notification{Kind: notify.KindSecondFactor, Time: r.clock.Now(), URL: "/"}
	if !r.s.admitPush(t.Context(), subs[0], told) {
		t.Error("a scoped user keeps notifications (D54-A)")
	}
	if r.s.admitPush(t.Context(), subs[0], failed) {
		t.Error("a scoped user is sent a kind that needs a capability the scope drops")
	}
	r.clock.Add(time.Hour)
	r.s.admitPush(t.Context(), subs[0], told)
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("admitPush read at %v, the clock is %v", at, r.clock.Now())
	}
	r.clock.Add(-time.Hour)
	// the same role without a stay is sent both
	bob := r.user(t, "bob", "pusher", 0)
	bobKey := r.key(t, bob)
	subscribePush(t, r.ts, "bob", bobKey)
	bsubs, err := st.PushSubscriptions(t.Context(), bob.ID)
	if err != nil || len(bsubs) != 1 {
		t.Fatalf("subscriptions: %v %v", bsubs, err)
	}
	if !r.s.admitPush(t.Context(), bsubs[0], failed) {
		t.Error("an unscoped holder is not sent the kind")
	}

	// stillActsFor: a call through an integration for a linked, scoped user
	i, key := registerHA(t, st, []string{"read", "setpoint"})
	carl := r.user(t, "carl", "wide", 0)
	r.stay(t, "villa", carl.Name, -1, fh(1))
	actsAs(t, r.s, key, haAnna, LevelControl)
	if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, lan, "secret", `{"user":"carl"}`); rec.Code != 200 {
		t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(OnBehalfHeader, as(haAnna, LevelControl)[OnBehalfHeader])
	acting, no := r.s.integrationPrincipal(t.Context(), req, r.principal(t, key))
	if no != nil || acting.scope == nil || !slices.Equal(acting.scope.Rooms, villa) {
		t.Fatalf("the call: %+v %+v", no, acting)
	}
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("the call read at %v, the clock is %v", at, r.clock.Now())
	}
	np, ok = r.s.admittedNow(t.Context(), acting)
	if !ok || np.scope == nil || !slices.Equal(np.scope.Rooms, villa) {
		t.Fatalf("stillActsFor now: %v %+v", ok, np)
	}
	r.lastNow(t)
	r.clock.Add(2 * time.Hour)
	np, ok = r.s.admittedNow(t.Context(), acting)
	if !ok || np.scope == nil || len(np.scope.Rooms) != 0 || !np.scoped() {
		t.Fatalf("stillActsFor after the end: %v %+v", ok, np)
	}
	if at := r.lastNow(t); !at.Equal(r.clock.Now()) {
		t.Errorf("stillActsFor read at %v, the clock is %v", at, r.clock.Now())
	}
}

// A scope that cannot be read refuses: a request is 500, or 401 where the
// user is gone, a call through an integration the same, a stream's caller is
// not let in, a push is not sent, and no principal is unscoped for it.
func TestScopeReadErrorRefuses(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	plain := r.user(t, "plain", "wide", 0)
	plainKey := r.key(t, plain)
	scoped := r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	scopedKey := r.key(t, scoped)
	tok, _, _ := st.TokenByHash(t.Context(), store.HashToken(plainKey))
	p := r.principal(t, plainKey)
	subscribePush(t, r.ts, "plain", plainKey)
	subs, err := st.PushSubscriptions(t.Context(), plain.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	i, haKey := registerHA(t, st, []string{"read", "setpoint"})
	actsAs(t, r.s, haKey, haAnna, LevelControl)
	if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, lan, "secret", `{"user":"plain"}`); rec.Code != 200 {
		t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
	}

	for _, c := range []struct {
		name   string
		err    error
		status int
	}{
		{"a store that fails", errors.New("disk gone"), 500},
		{"a user that is gone", fmt.Errorf("%w: 1", store.ErrNoUser), 401},
	} {
		t.Run(c.name, func(t *testing.T) {
			r.failWith(c.err)
			defer r.failWith(nil)
			for _, key := range []string{plainKey, scopedKey} {
				for _, path := range []string{"/api/v1/me", "/api/v1/cubes"} {
					if rec := sendFrom(r.s, "GET", path, lan, key, ""); rec.Code != c.status {
						t.Errorf("GET %s: %d %s, want %d", path, rec.Code, rec.Body.String(), c.status)
					}
				}
			}
			if rec := sendFromWith(r.s, "GET", "/api/v1/me", lan, haKey, "", as(haAnna, LevelControl)); rec.Code != c.status {
				t.Errorf("through an integration: %d %s, want %d", rec.Code, rec.Body.String(), c.status)
			}
			if _, err := r.s.principalFor(t.Context(), tok, r.s.now()); err == nil {
				t.Error("a principal came of a scope that was not read")
			}
			if _, ok := r.s.admittedNow(t.Context(), p); ok {
				t.Error("admittedNow lets a caller in whose scope is not read")
			}
			if r.s.admitPush(t.Context(), subs[0], notify.Notification{Kind: notify.KindCubeOffline, Time: r.clock.Now(), URL: "/"}) {
				t.Error("a push is sent where the scope is not read")
			}
		})
	}
	// and with the read back, the same calls are let in
	if rec := sendFrom(r.s, "GET", "/api/v1/me", lan, plainKey, ""); rec.Code != 200 {
		t.Errorf("after: %d", rec.Code)
	}
}

// A stream ends at its next keep-alive where its caller's scope is not the
// one it opened with, by a write; one opened with a ticket carries the scope
// of its redeem, not of the ticket's issue; an unscoped caller's stream goes
// on. A scoped caller's stream is its apartment's: the route modes close a
// Cube's to it (AP Apartments v1.5, Block 10, part 10e).
func TestStreamEndsWhenItsScopeChanges(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	r.keepAliveByTest()
	guest := r.user(t, "gina", store.RoleGuest, 0)
	guestKey := r.key(t, guest)
	other := r.user(t, "gus", store.RoleGuest, 0)
	otherKey := r.key(t, other)
	plain := r.user(t, "viv", store.RoleViewer, 0)
	plainKey := r.key(t, plain)
	// each guest is in an apartment, which its stream is of
	r.stay(t, "casa", guest.Name, -1, fh(1))
	gusStay := r.stay(t, "villa", other.Name, -1, fh(1))

	byKey := openAptStream(t, r.ts, "casa", guestKey, "", "")
	unscoped := openStream(t, r.ts, plainKey)
	untouched := openAptStream(t, r.ts, "villa", otherKey, "", "")
	// a ticket is taken now and redeemed after gus's scope changed
	code, ticket := aptTicket(t, r.ts, otherKey, "villa")
	if code != 200 {
		t.Fatalf("gus's ticket: %d", code)
	}
	r.keepAlive("nothing changed", []eventStream{byKey, unscoped, untouched}, nil)

	// a write that changes gina's scope: a second stay holding now
	r.stay(t, "villa", guest.Name, -1, fh(1))
	r.keepAlive("gina's second stay began", []eventStream{unscoped, untouched}, []eventStream{byKey})

	// gus is put in a second apartment before the ticket is redeemed: the
	// stream the ticket opens has the scope of its redeem and so goes on, and
	// the one opened before the write ends
	r.stay(t, "casa", other.Name, -1, fh(1))
	byTicket := openAptStream(t, r.ts, "villa", "", "?ticket="+ticket, "")
	r.keepAlive("the ticket's stream carries the scope of its redeem", []eventStream{unscoped, byTicket}, []eventStream{untouched})

	// the end of a stay by a write: gus's stay of villa is ended
	if _, _, err := st.EndStay(t.Context(), "villa", other.Name, gusStay.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("gus's stay of villa was ended", []eventStream{unscoped}, []eventStream{byTicket})
}

// The rank rule of a scoped principal counts its role's set less what the
// scope drops, and a limited one less what needs its factor too: the
// capabilities it does not hold in the scope are none it can outrank, nor
// that a second factor would lift.
func TestScopedRankRule(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	for key, caps := range map[string][]string{
		"rn":     {"read", "rename"},
		"g1":     {"read", "guests"},
		"u1":     {"read", "users"},
		"marked": {"read", "guests", "users", "update"},
	} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	requireFactor(t, st, "guests", "users")
	access := func(p *principal) access { return r.s.accessOf(t.Context(), p, "someone") }

	plain, scoped := r.user(t, "plain", "wide", 0), r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	if a := access(r.principal(t, r.key(t, plain))); !a.ranks("rn") || !a.ranks(store.RoleGuest) {
		t.Error("an unscoped holder does not outrank a role it holds the capabilities of")
	}
	if a := access(r.principal(t, r.key(t, scoped))); a.ranks("rn") || !a.ranks(store.RoleGuest) || a.ranks("u1") {
		t.Errorf("a scoped holder: rn %v, guest %v, u1 %v", a.ranks("rn"), a.ranks(store.RoleGuest), a.ranks("u1"))
	}

	limited, limitedScoped := r.user(t, "lim", "marked", 0), r.user(t, "limscoped", "marked", 0)
	r.stay(t, "casa", limitedScoped.Name, -1, fh(1))
	la := access(r.principal(t, r.session(t, limited)))
	if la.ranks("g1") || la.lifts("g1") != "guests" || la.lifts("u1") != "users" {
		t.Errorf("a limited session: ranks %v, lifts %q %q", la.ranks("g1"), la.lifts("g1"), la.lifts("u1"))
	}
	sa := access(r.principal(t, r.session(t, limitedScoped)))
	if sa.ranks("g1") || sa.lifts("g1") != "guests" || sa.lifts("u1") != "" || sa.ranks("u1") {
		t.Errorf("a limited, scoped session: ranks g1 %v, lifts %q %q", sa.ranks("g1"), sa.lifts("g1"), sa.lifts("u1"))
	}
}

// Notifications are decided by the capabilities a user holds in its scope,
// as the API's calls are: a scoped user whose role holds what a kind needs
// is not told it, in the log's push, on its stream, in a replay, nor through
// the deliverers; an unscoped user of the same role is; and a scope that is
// not read tells nobody.
func TestScopedUserIsToldOnlyWhatItsScopeKeeps(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	r.keepAliveByTest()
	st := r.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "pusher", Capabilities: []string{"read", "notifications", "backup.retry"}}, 0); err != nil {
		t.Fatal(err)
	}
	anna, bob := r.user(t, "anna", "pusher", 0), r.user(t, "bob", "pusher", 0)
	r.stay(t, "casa", anna.Name, -1, fh(1))
	failed, offline, paired := notify.KindServerBackupFailed, notify.KindCubeOffline, notify.KindPaired
	for _, c := range []struct {
		who  store.User
		kind string
		want bool
	}{{anna, failed, false}, {anna, offline, true}, {bob, failed, true}, {bob, offline, true}} {
		if got := r.s.notifiable(t.Context(), c.who.ID, c.kind); got != c.want {
			t.Errorf("%s told %s: %v, want %v", c.who.Name, c.kind, got, c.want)
		}
	}
	if got := r.s.toldKinds(t.Context(), anna.ID); got[failed] || !got[""] {
		t.Errorf("anna's replay is told %v", got)
	}
	if got := r.s.toldKinds(t.Context(), bob.ID); !got[failed] {
		t.Errorf("bob's replay is told %v", got)
	}
	// the stream: bob's, unscoped, is told on the Cube's; anna's is her
	// apartment's, which carries the notifications of its rooms (AP Apartments
	// v1.5, Block 11, item 5), the Cube's being closed to her (route modes)
	vue := r.s.runtimeOfSerial("KEQ0000100").roomInfo()
	if _, err := st.AddApartment(t.Context(), store.Apartment{Key: "vue", Name: "vue"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, n := range []uint8{1, 2} {
		if _, err := st.AddApartmentRoom(t.Context(), "vue", vue[n].UID, 0); err != nil {
			t.Fatal(err)
		}
	}
	r.stay(t, "vue", anna.Name, -1, fh(1))
	bStream := openStream(t, r.ts, r.key(t, bob))
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100/events?ticket=nope", r.key(t, anna), ""); !muxNotFound(code, text) {
		t.Errorf("anna's Cube stream: %d %s", code, text)
	}
	aStream := openAptStream(t, r.ts, "vue", r.key(t, anna), "", "")
	bmark, amark := bStream.Mark(), aStream.Mark()
	n := func(kind string) notify.Notification {
		room := 1
		if kind == offline || kind == paired {
			room = 0 // a Cube's: of no room
		}
		return notify.Notification{Kind: kind, Cube: "KEQ0000100", Room: room, Values: map[string]any{"step": "x"}, Time: r.clock.Now(), URL: "/"}
	}
	kept := notify.KindWindowOpen
	r.s.deliverNotification(anna.ID, n(failed))  // a kind the scope drops
	r.s.deliverNotification(bob.ID, n(failed))   // bob's role holds it
	r.s.deliverNotification(anna.ID, n(paired))  // a kind of no room, and no Cube kind: not told
	r.s.deliverNotification(anna.ID, n(offline)) // a Cube that holds her rooms: told (AP Apartments v1.5, Block 11, D63-B)
	r.s.deliverNotification(anna.ID, n(kept))
	bStream.Await(t, bmark, "bob's notification", testkit.Kind("notification"))
	if n := bStream.Count(bmark, testkit.Kind("notification")); n != 1 {
		t.Errorf("bob's stream got %d notifications, want the one", n)
	}
	aStream.Await(t, amark, "anna's kept notification", testkit.Kind("notification"))
	// a keep-alive anna's stream must send comes after any notification sent
	// before it, so the count below is read once they would have arrived
	r.keepAlive("anna's stream after the deliveries", []eventStream{aStream, bStream}, nil)
	var told []string
	for _, e := range aStream.Since(amark, testkit.Kind("notification")) {
		told = append(told, notificationOf(e).Kind)
	}
	if !slices.Equal(told, []string{offline, kept}) {
		t.Errorf("anna's apartment stream was told %v, want the Cube's kind and the kept kind", told)
	}
	if r.s.scopeToldTo(t.Context(), anna.ID, n(paired)) || !r.s.scopeToldTo(t.Context(), bob.ID, n(paired)) || !r.s.scopeToldTo(t.Context(), anna.ID, n(offline)) {
		t.Error("a Cube's notification: anna is told a kind that is not hers, or bob is not, or anna is not told a Cube offline")
	}
	// a scope that is not read tells nobody
	r.failWith(errors.New("disk gone"))
	defer r.failWith(nil)
	if r.s.notifiable(t.Context(), bob.ID, offline) || slices.Contains(slices.Collect(maps.Values(r.s.toldKinds(t.Context(), bob.ID))), true) {
		t.Error("a user whose scope is not read is told")
	}
}

// An owner is never scoped: the role owner is refused a user that is, and
// one that is both (a restore made it) holds no owner-only route nor the
// owner's settings.
func TestScopedOwnerFailsClosed(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	pre := r.user(t, "pre", "wide", 0)
	r.stay(t, "casa", pre.Name, -1, fh(1))
	rec := sendFrom(r.s, "PUT", "/api/v1/users/pre", lan, "secret", `{"role":"owner"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"code": "owner_unscoped"`) {
		t.Fatalf("a scoped user made owner: %d %s", rec.Code, rec.Body.String())
	}
	if u, _, _ := st.User(t.Context(), "pre"); u.Role != "wide" {
		t.Errorf("the role changed to %s", u.Role)
	}
	// an unscoped one may be made owner
	free := r.user(t, "free", "wide", 0)
	if rec := sendFrom(r.s, "PUT", "/api/v1/users/free", lan, "secret", `{"role":"owner"}`); rec.Code != 200 {
		t.Fatalf("an unscoped user made owner: %d %s", rec.Code, rec.Body.String())
	}
	// what a restore can make: an owner with a stay
	if _, err := st.UpdateUser(t.Context(), "pre", func(u *store.User) error { u.Role = store.RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	key := r.key(t, pre)
	p := r.principal(t, key)
	req := httptest.NewRequest("GET", "/", nil)
	if !p.scoped() || r.s.allowed(p, capOwner, req) || isOwner(p) {
		t.Errorf("a scoped owner: scoped %v, owner route %v, isOwner %v", p.scoped(), r.s.allowed(p, capOwner, req), isOwner(p))
	}
	// the route modes close the route before the capability: the mux's 404 (the
	// owner-only branch of allowed stays as a defence, which a scoped principal
	// no longer reaches)
	if rec := sendFrom(r.s, "GET", "/api/v1/server-backup-keys", lan, key, ""); !muxNotFound(rec.Code, rec.Body.String()) {
		t.Errorf("an owner-only route as a scoped owner: %d %s", rec.Code, rec.Body.String())
	}
	fp := r.principal(t, r.key(t, free))
	if !r.s.allowed(fp, capOwner, req) || !isOwner(fp) {
		t.Error("an unscoped owner lost the owner's routes")
	}
}

// A call through an integration is held to the intersection of the scopes of
// the user it acts as, the integration's own user for the identity and the
// key's: an integration's user with a guest role limits the call to nothing
// whoever it is linked to, and a linked scoped user limits it to its own.
func TestIntegrationCallTakesTheIntersection(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	casa := []string{r.rooms[0].UUID}
	i, key := registerHA(t, st, []string{"read", "setpoint", "configure", "rename"})
	actsAs(t, r.s, key, haAnna, LevelAdmin)
	actsAs(t, r.s, key, haBruno, LevelAdmin)
	ownOf := func(subject string) store.User { t.Helper(); return ownUserOf(t, st, i, subject) }
	link := func(subject, to string) {
		t.Helper()
		if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+subject, lan, "secret", `{"user":"`+to+`"}`); rec.Code != 200 {
			t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
		}
	}
	acting := func(subject string) *principal {
		t.Helper()
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set(OnBehalfHeader, as(subject, LevelAdmin)[OnBehalfHeader])
		q, no := r.s.integrationPrincipal(t.Context(), req, r.principal(t, key))
		if no != nil {
			t.Fatalf("the call for %s: %+v", subject, no)
		}
		return q
	}
	plain := r.user(t, "plain", "wide", 0)
	link(haAnna, plain.Name)
	if q := acting(haAnna); q.scope != nil || !q.has("rename") {
		t.Fatalf("unscoped, linked to an unscoped user: %+v %v", q.scope, heldList(q))
	}
	// the integration's own user for the identity takes the guest role
	own := ownOf(haAnna)
	if _, err := st.UpdateUser(t.Context(), own.Name, func(u *store.User) error { u.Role = store.RoleGuest; return nil }, 0); err != nil {
		t.Skipf("the store refuses the role guest for an integration's user: %v", err)
	}
	q := acting(haAnna)
	if !q.scoped() || len(q.scope.Rooms) != 0 || q.has("rename") {
		t.Errorf("a guest role on the integration's user, linked to an unscoped user: scope %+v holds %v", q.scope, heldList(q))
	}
	// a linked, scoped user in an apartment, the own user unscoped
	scoped := r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	link(haBruno, scoped.Name)
	if q := acting(haBruno); !q.scoped() || !slices.Equal(q.scope.Rooms, casa) || q.has("rename") || !q.has("setpoint") {
		t.Errorf("linked to a scoped user: %+v %v", q.scope, heldList(q))
	}
	// both scoped: the intersection of a guest's rooms and the linked user's
	own = ownOf(haBruno)
	if _, err := st.UpdateUser(t.Context(), own.Name, func(u *store.User) error { u.Role = store.RoleGuest; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if q := acting(haBruno); !q.scoped() || len(q.scope.Rooms) != 0 {
		t.Errorf("a guest role on the own user and a scoped linked user: %+v", q.scope)
	}
	if q := acting(haBruno); q.has("rename") {
		t.Error("rename kept")
	}
}

// Only the linked user's scope fails to read: the call through the
// integration is refused, as the call of the key's user with its own is when
// that one fails; a linked user that is gone is a 500, not a 401.
func TestActingForRefusesOnTheLinkedUsersScope(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	i, key := registerHA(t, st, []string{"read", "setpoint"})
	actsAs(t, r.s, key, haAnna, LevelControl)
	linked := r.user(t, "linked", "wide", 0)
	if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, lan, "secret", `{"user":"linked"}`); rec.Code != 200 {
		t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
	}
	call := func() *httptest.ResponseRecorder {
		return sendFromWith(r.s, "GET", "/api/v1/cubes", lan, key, "", as(haAnna, LevelControl))
	}
	if rec := call(); rec.Code != 200 {
		t.Fatalf("before: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range []struct {
		err  error
		code int
	}{{errors.New("disk gone"), 500}, {fmt.Errorf("%w: 1", store.ErrNoUser), 500}} {
		r.failUserWith(linked.ID, c.err)
		if rec := call(); rec.Code != c.code {
			t.Errorf("the linked user's scope fails with %v: %d %s, want %d", c.err, rec.Code, rec.Body.String(), c.code)
		}
		// the key's own read goes on: the linked user's own key is refused as well
		if rec := sendFrom(r.s, "GET", "/api/v1/cubes", lan, key, ""); rec.Code != 200 {
			t.Errorf("the key alone: %d", rec.Code)
		}
	}
	r.failUserWith(0, nil)
	if rec := call(); rec.Code != 200 {
		t.Errorf("after: %d %s", rec.Code, rec.Body.String())
	}
	// the key's user gone: 401 with the token's code, on every path
	r.failWith(fmt.Errorf("%w: 1", store.ErrNoUser))
	defer r.failWith(nil)
	for _, h := range []map[string]string{nil, as(haAnna, LevelControl)} {
		if rec := sendFromWith(r.s, "GET", "/api/v1/cubes", lan, key, "", h); rec.Code != 401 || !strings.Contains(rec.Body.String(), `"code": "token_wrong"`) {
			t.Errorf("the key's user gone (%v): %d %s", h != nil, rec.Code, rec.Body.String())
		}
	}
}

// A stream also ends where its caller goes from no scope to one, and a
// scoped caller's Cube stream is closed to it as long as it is scoped: a
// first stay closes it (the route modes, AP Apartments v1.5, Block 10, part
// 10e), a coming stay's deletion leaves a scoped caller's apartment stream as
// it was, and a scoped caller's apartment stream ends where it becomes
// unscoped, which opens the Cube's stream again.
func TestStreamEndsWhenAScopeComesAndGoes(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	r.keepAliveByTest()
	viewer := r.user(t, "vera", store.RoleViewer, 0)
	other := r.user(t, "otto", store.RoleViewer, 0)
	vs, ovs := openStream(t, r.ts, r.key(t, viewer)), openStream(t, r.ts, r.key(t, other))
	r.keepAlive("nothing changed", []eventStream{vs, ovs}, nil)
	// a first stay, to come: unscoped to scoped with the empty set
	later := r.stay(t, "casa", viewer.Name, 5, fh(6))
	r.keepAlive("vera's first stay", []eventStream{ovs}, []eventStream{vs})
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100/events", r.key(t, viewer), ""); !muxNotFound(code, text) {
		t.Errorf("a scoped caller's Cube stream: %d %s", code, text)
	}
	// a stay holding now, in villa: its apartment's stream, which the coming
	// stay's deletion leaves as it is (the scope is the same set)
	now := r.stay(t, "villa", viewer.Name, -1, fh(1))
	as := openAptStream(t, r.ts, "villa", r.key(t, viewer), "", "")
	if _, deleted, err := st.EndStay(t.Context(), "casa", viewer.Name, later.ID, false, 0); err != nil || !deleted {
		t.Fatalf("the stay deleted: %v %v", deleted, err)
	}
	r.keepAlive("the coming stay was deleted", []eventStream{as, ovs}, nil)
	// its stay's row gone and the flag cleared, both before one keep-alive: from a
	// scope to none (a row held, or the flag, keeps it scoped), so the apartment
	// stream ends
	if _, err := storekit.Raw(t, st).ExecContext(t.Context(), `DELETE FROM apartment_users WHERE uuid = ?`, now.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ClearScoped(t.Context(), viewer.Name, 0); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("vera went from scoped to unscoped", []eventStream{ovs}, []eventStream{as})
	// and the Cube's stream is open to it again
	vs = openStream(t, r.ts, r.key(t, viewer))
	r.keepAlive("vera's flag was cleared", []eventStream{vs, ovs}, nil)
}
