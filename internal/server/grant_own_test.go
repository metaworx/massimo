// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Only capabilities one has are added to a role or an integration (AP
// SecondFactor v1.13, Block 25, D108-C).

import (
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// grantRig is a rig with eve, who edits roles and integrations and has
// read, setpoint and update beside that, but not pair.
func grantRig(t *testing.T) (secondRig, store.User) {
	t.Helper()
	r := newSecondRig(t, passwordNotAsked)
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "editor", Capabilities: []string{"read", "roles", "integrations", "setpoint", "update"}}, 0); err != nil {
		t.Fatal(err)
	}
	return r, r.withPassword(t, "eve", "editor")
}

// roleCaps is what the role of key holds, nil where there is none.
func (r secondRig) roleCaps(t *testing.T, key string) []string {
	t.Helper()
	ro, ok, err := r.st.Role(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return ro.Capabilities
}

func capsBody(caps ...string) string {
	return `{"capabilities":["` + strings.Join(caps, `","`) + `"]}`
}

func TestARoleGetsOnlyWhatOneHas(t *testing.T) {
	t.Parallel()
	r, eve := grantRig(t)
	sess := r.session(t, eve, false)
	key := userKeyOf(t, r.st, "eve")
	for what, bearer := range map[string]string{"a session": sess, "an API key": key} {
		r.wantCode(t, what+" creates a role with more", "POST", "/api/v1/roles", bearer, `{"key":"more","capabilities":["read","pair"]}`, 403, "capability_required")
	}
	if r.roleCaps(t, "more") != nil {
		t.Fatal("the role was made")
	}
	r.wantCode(t, "a role with what one has", "POST", "/api/v1/roles", sess, `{"key":"helper","capabilities":["read","restart"]}`, 201, "")
	r.wantCode(t, "adding what one has", "PUT", "/api/v1/roles/helper", key, capsBody("read", "restart", "setpoint"), 200, "")
	r.wantCode(t, "adding what one has not", "PUT", "/api/v1/roles/helper", sess, capsBody("read", "restart", "setpoint", "pair"), 403, "capability_required")
	r.wantCode(t, "adding it to one's own role", "PUT", "/api/v1/roles/editor", sess, capsBody("read", "roles", "integrations", "setpoint", "update", "pair"), 403, "capability_required")
	if got := r.roleCaps(t, "helper"); slices.Contains(got, "pair") {
		t.Errorf("helper: %v", got)
	}
	if got := r.roleCaps(t, "editor"); slices.Contains(got, "pair") {
		t.Errorf("editor: %v", got)
	}

	// a role that holds more than the caller
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "big", Capabilities: []string{"read", "pair", "rename"}}, 0); err != nil {
		t.Fatal(err)
	}
	r.wantCode(t, "renaming it", "PUT", "/api/v1/roles/big", sess, `{"name":"Big"}`, 200, "")
	r.wantCode(t, "leaving it as it is", "PUT", "/api/v1/roles/big", sess, capsBody("read", "pair", "rename"), 200, "")
	r.wantCode(t, "taking away", "PUT", "/api/v1/roles/big", sess, capsBody("pair"), 200, "")
	r.wantCode(t, "adding beside it what one has", "PUT", "/api/v1/roles/big", sess, capsBody("pair", "setpoint"), 200, "")
	r.wantCode(t, "adding back what was taken", "PUT", "/api/v1/roles/big", sess, capsBody("pair", "setpoint", "rename"), 403, "capability_required")

	r.wantCode(t, "the owner", "PUT", "/api/v1/roles/big", "secret", capsBody("pair", "rename", "reboot"), 200, "")
}

// A limited session gives no marked capability, nor one that includes a
// marked one; a marked session and a key do.
func TestALimitedSessionGivesNoMarkedCapability(t *testing.T) {
	t.Parallel()
	r, eve := grantRig(t)
	olga := r.withPassword(t, "olga", store.RoleOwner)
	requireFactor(t, r.st, "setpoint", "restart")
	limited, passed := r.session(t, eve, false), r.session(t, eve, true)
	r.wantCode(t, "a marked capability", "POST", "/api/v1/roles", limited, `{"key":"helper","capabilities":["setpoint"]}`, 403, "capability_needs_2fa")
	r.wantCode(t, "one that includes a marked one", "POST", "/api/v1/roles", limited, `{"key":"helper","capabilities":["update"]}`, 403, "capability_needs_2fa")
	r.wantCode(t, "an unmarked one", "POST", "/api/v1/roles", limited, `{"key":"helper","capabilities":["read"]}`, 201, "")
	r.wantCode(t, "adding a marked one", "PUT", "/api/v1/roles/helper", limited, capsBody("read", "setpoint"), 403, "capability_needs_2fa")
	r.wantCode(t, "a limited owner", "PUT", "/api/v1/roles/helper", r.session(t, olga, false), capsBody("read", "setpoint"), 403, "capability_needs_2fa")
	r.wantCode(t, "a marked session", "PUT", "/api/v1/roles/helper", passed, capsBody("read", "setpoint", "update"), 200, "")
	r.wantCode(t, "an API key", "POST", "/api/v1/roles", userKeyOf(t, r.st, "eve"), `{"key":"other","capabilities":["setpoint"]}`, 201, "")
}

func TestAnIntegrationGetsOnlyWhatOneHas(t *testing.T) {
	t.Parallel()
	r, eve := grantRig(t)
	sess := r.session(t, eve, false)
	request := func(instance string) string {
		t.Helper()
		status, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/requests", "",
			`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"`+instance+`","url":"http://ha:8123","version":"2026.11.2"}`)
		var req struct{ ID, Code string }
		if testkit.DecodeInto(t, text, &req); status != 201 {
			t.Fatalf("a request: %d %s", status, text)
		}
		return req.ID
	}
	id := request("0123456789abcdef0123456789abcdef")
	path := "/api/v1/integrations/" + id
	state := func() store.Integration {
		t.Helper()
		i, ok, err := r.st.IntegrationByUUID(t.Context(), id)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return i
	}
	r.wantCode(t, "approving with the whole maximum", "POST", path+"/approve", sess, "", 403, "capability_required")
	r.wantCode(t, "approving with more", "POST", path+"/approve", sess, `{"max_caps":["read","pair"]}`, 403, "capability_required")
	if got := state(); got.State != store.IntegrationPending {
		t.Fatalf("approved: %+v", got)
	}
	r.wantCode(t, "approving with what one has", "POST", path+"/approve", sess, `{"max_caps":["read"]}`, 200, "")
	r.wantCode(t, "raising by what one has", "PUT", path, sess, `{"max_caps":["read","setpoint"]}`, 200, "")
	r.wantCode(t, "raising by more", "PUT", path, sess, `{"max_caps":["read","setpoint","pair"]}`, 403, "capability_required")
	r.wantCode(t, "the owner raises", "PUT", path, "secret", `{"max_caps":["read","setpoint","pair"]}`, 200, "")
	r.wantCode(t, "leaving it", "PUT", path, sess, `{"max_caps":["read","setpoint","pair"],"state":"active"}`, 200, "")
	r.wantCode(t, "narrowing", "PUT", path, sess, `{"max_caps":["read","pair"]}`, 200, "")
	r.wantCode(t, "disabling", "PUT", path, sess, `{"state":"disabled"}`, 200, "")
	r.wantCode(t, "making it active again", "PUT", path, sess, `{"state":"active"}`, 403, "capability_required")
	if got := state(); got.State != store.IntegrationDisabled || slices.Contains(got.MaxCaps, "setpoint") {
		t.Fatalf("changed: %+v", got)
	}
	// attached, with the maximum it has
	again := request("fedcba9876543210fedcba9876543210")
	r.wantCode(t, "attaching to it", "POST", "/api/v1/integrations/"+again+"/approve", sess, `{"attach":"`+id+`"}`, 403, "capability_required")
	r.wantCode(t, "active again without the rest", "PUT", path, sess, `{"max_caps":["read"],"state":"active"}`, 200, "")

	r.wantCode(t, "the owner raises again", "PUT", path, "secret", `{"max_caps":["read","pair"]}`, 200, "")
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE integrations SET pending_instance = '00000000000000000000000000000001' WHERE uuid = ?`, id); err != nil {
		t.Fatal(err)
	}
	r.wantCode(t, "accepting another installation", "POST", path+"/accept-instance", sess, "", 403, "capability_required")
	if got := state(); got.PendingInstance == "" {
		t.Fatalf("accepted: %+v", got)
	}
	r.wantCode(t, "the owner accepts", "POST", path+"/accept-instance", "secret", "", 200, "")

	requireFactor(t, r.st, "read")
	r.wantCode(t, "a limited session raising by an unmarked one", "PUT", path, sess, `{"max_caps":["read","pair","setpoint"]}`, 200, "")
	requireFactor(t, r.st, "update")
	r.wantCode(t, "by a marked one", "PUT", path, sess, `{"max_caps":["read","pair","setpoint","update"]}`, 403, "capability_needs_2fa")
}

// flipRig is a rig with eve, who switches roles and capabilities off and on
// and has read and pair beside that, but not rename or setpoint, and the
// role big, which holds those two.
func flipRig(t *testing.T) (secondRig, store.User) {
	t.Helper()
	r := newSecondRig(t, passwordNotAsked)
	for _, ro := range []store.Role{
		{Key: "flipper", Capabilities: []string{"read", "roles.disable", "capabilities", "pair"}},
		{Key: "big", Capabilities: []string{"read", "rename", "setpoint"}},
	} {
		if _, err := r.st.AddRole(t.Context(), ro, 0); err != nil {
			t.Fatal(err)
		}
	}
	return r, r.withPassword(t, "eve", "flipper")
}

func (r secondRig) roleOff(t *testing.T, key string) bool {
	t.Helper()
	ro, ok, err := r.st.Role(t.Context(), key)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return ro.Disabled
}

func (r secondRig) capabilityOff(t *testing.T, key string) bool {
	t.Helper()
	off, err := r.st.DisabledCapabilities(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(off, key)
}

const (
	switchOn  = `{"disabled":false}`
	switchOff = `{"disabled":true}`
)

// A role is switched on only by who has all it holds; anyone who may
// disable it switches it off (D118).
func TestARoleIsSwitchedOnByWhoHasIt(t *testing.T) {
	t.Parallel()
	r, eve := flipRig(t)
	sess := r.session(t, eve, false)
	big := "/api/v1/roles/big/disabled"
	r.wantCode(t, "off", "PUT", big, sess, switchOff, 200, "")
	for what, bearer := range map[string]string{"a session": sess, "an API key": userKeyOf(t, r.st, "eve")} {
		r.wantCode(t, "on by "+what+" that lacks some", "PUT", big, bearer, switchOn, 403, "capability_required")
	}
	if !r.roleOff(t, "big") {
		t.Fatal("switched on")
	}
	r.wantCode(t, "the owner", "PUT", big, "secret", switchOn, 200, "")
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "small", Capabilities: []string{"read", "pair"}}, 0); err != nil {
		t.Fatal(err)
	}
	r.wantCode(t, "a small one off", "PUT", "/api/v1/roles/small/disabled", sess, switchOff, 200, "")
	r.wantCode(t, "and on", "PUT", "/api/v1/roles/small/disabled", sess, switchOn, 200, "")

	requireFactor(t, r.st, "pair")
	limited := r.session(t, eve, false)
	r.wantCode(t, "off by a limited session", "PUT", "/api/v1/roles/small/disabled", limited, switchOff, 200, "")
	r.wantCode(t, "on by a limited session", "PUT", "/api/v1/roles/small/disabled", limited, switchOn, 403, "capability_needs_2fa")
	if !r.roleOff(t, "small") {
		t.Fatal("switched on by a limited session")
	}
}

// A capability is switched on by an owner or by whose role holds it, and by
// no limited session (D118).
func TestACapabilityIsSwitchedOnByWhoHasIt(t *testing.T) {
	t.Parallel()
	r, eve := flipRig(t)
	olga := r.withPassword(t, "olga", store.RoleOwner)
	sess := r.session(t, eve, false)
	r.wantCode(t, "off, one she lacks", "PUT", "/api/v1/capabilities/setpoint", sess, switchOff, 200, "")
	r.wantCode(t, "on again", "PUT", "/api/v1/capabilities/setpoint", sess, switchOn, 403, "capability_required")
	if !r.capabilityOff(t, "setpoint") {
		t.Fatal("switched on")
	}
	r.wantCode(t, "the owner", "PUT", "/api/v1/capabilities/setpoint", r.session(t, olga, false), switchOn, 200, "")
	r.wantCode(t, "off, one she has", "PUT", "/api/v1/capabilities/pair", sess, switchOff, 200, "")
	r.wantCode(t, "on again", "PUT", "/api/v1/capabilities/pair", sess, switchOn, 200, "")

	// marked, a second one too, or eve would need no factor while the first
	// is off, and her session would not be limited
	requireFactor(t, r.st, "pair", "read")
	limited := r.session(t, eve, false)
	r.wantCode(t, "off by a limited session", "PUT", "/api/v1/capabilities/pair", limited, switchOff, 200, "")
	r.wantCode(t, "on by a limited session", "PUT", "/api/v1/capabilities/pair?second_factor=confirmed", limited, switchOn, 403, "2fa_full_session")
	r.wantCode(t, "on by a limited owner", "PUT", "/api/v1/capabilities/pair?second_factor=confirmed", r.session(t, olga, false), switchOn, 403, "2fa_full_session")
	if !r.capabilityOff(t, "pair") {
		t.Fatal("switched on by a limited session")
	}
}

// An integration's user is switched on again, or given a later end, only by
// who has what that gives it: integrations asks no rank of them (D118).
func TestAnIntegrationsUserIsSwitchedOnByWhoHasWhatItGets(t *testing.T) {
	t.Parallel()
	r, eve := grantRig(t)
	sess := r.session(t, eve, false)
	i, _ := registerHA(t, r.st, []string{"read", "pair"})
	if _, err := r.st.IntegrationUser(t.Context(), i, store.IntegrationSeen{Subject: haAnna, Name: "Anna", Level: LevelView}); err != nil {
		t.Fatal(err)
	}
	name := i.UUID + ":" + haAnna
	path := "/api/v1/users/" + name
	off := func() bool {
		t.Helper()
		u, ok, err := r.st.User(t.Context(), name)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return u.Disabled
	}
	r.wantCode(t, "the role integration", "PUT", path, "secret", `{"role":"integration"}`, 200, "")
	r.wantCode(t, "off", "PUT", path, sess, switchOff, 200, "")
	r.wantCode(t, "on, with pair, which eve lacks", "PUT", path, sess, switchOn, 403, "capability_required")
	r.wantCode(t, "on by a later end", "PUT", path, "secret", `{"expires_at":"2000-01-01T00:00:00Z"}`, 200, "")
	r.wantCode(t, "its end removed", "PUT", path, sess, `{"expires_at":null}`, 403, "capability_required")
	if !off() {
		t.Fatal("switched on")
	}
	narrow := "/api/v1/integrations/" + i.UUID
	r.wantCode(t, "the maximum narrowed", "PUT", narrow, "secret", `{"max_caps":["read"]}`, 200, "")
	r.wantCode(t, "on, within what eve has", "PUT", path, sess, switchOn, 200, "")
	if off() {
		t.Fatal("not switched on")
	}
}
