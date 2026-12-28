// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The maintenance mode (AP IncidentTools v1.0, Blocks 1 and 2) over what
// AP Apartments adds: each test fails where the one gate does not reach it.

import (
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The apartment routes, a scoped user's and a keeper's, the co-guest and
// invitation routes and their ticket answer 503; a ticket of before opens
// nothing, and the open apartment streams end, the guest's and the
// keeper's, with the streams of all Cubes.
func TestMaintenanceShutsTheApartments(t *testing.T) {
	t.Parallel()
	v := startViewRigWith(t, nil, func(o *Options) { o.maintenanceEvery = quickMaintenance })
	v.keepAliveByTest() // no stream ends at a keep-alive of its own
	guest, token := v.guest(t, "gast", store.RoleGuest, 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	_, ticket := v.aptTicketFor(t, token, "casa")
	_, early := v.aptTicketFor(t, token, "casa")
	_, keepers := v.aptTicketFor(t, v.keeper, "casa")
	streams := map[string]aptStream{
		"of the guest":  v.openApt(t, "", "?ticket="+ticket, ""),
		"of the keeper": v.openApt(t, v.keeper, "", ""),
		"by ticket":     v.openApt(t, "", "?ticket="+keepers, ""),
	}
	maintenanceOn(t, v.st, "")
	for what, w := range streams {
		testkit.Eventually(t, "the end of the stream "+what, w.Ended)
	}
	for _, c := range []struct{ method, path, bearer, body string }{
		{"GET", "/api/v1/apartments/casa/events?ticket=" + early, "", ""},
		{"POST", "/api/v1/apartments/casa/events/ticket", token, ""},
		{"GET", "/api/v1/apartments/casa/rooms", token, ""},
		{"GET", "/api/v1/apartments/casa/rooms", v.keeper, ""},
		{"PUT", "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1] + "/setpoint", token, `{}`},
		{"GET", "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1] + "/program", token, ""},
		{"POST", "/api/v1/apartments/casa/users/" + guest.Name + "/stays", token, `{}`},
		{"GET", "/api/v1/me/stays", token, ""},
		{"POST", "/api/v1/invitations", token, `{}`},
		{"GET", "/api/v1/login/providers", "", ""},
		{"POST", "/api/v1/login/oidc/cloud", "", `{}`},
		{"GET", "/api/v1/login/oidc/callback", "", ""},
		{"POST", "/api/v1/login/oidc/finish", "", `{}`},
		{"POST", "/api/v1/login/second", "", `{}`},
	} {
		status, body := callAPI(t, v.ts, c.method, c.path, c.bearer, c.body)
		wantShut(t, c.method+" "+c.path, status, body)
	}
}

// An invited guest's sign-in under way ends at the mode, by a password as
// by a provider, with nothing spent; off, it goes through.
func TestMaintenanceHoldsAnInvitedGuestsSignIn(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	code := r.invite1(t, "anna", 201, nil).SetupCode
	step := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	maintenanceOn(t, r.st, "")
	for what, a := range map[string]secondAnswer{"a password": r.choose(t, step, typed), "a provider": r.link(t, step, confirm)} {
		wantShut(t, what, a.status, a.text)
	}
	r.untouched(t, "anna", code)
	maintenanceEnds(t, r.st)
	r.wantSession(t, "after the mode", r.link(t, step, confirm), false)
}

// A Cube's own proxy switch (0404) opens nothing while the mode holds the
// proxies shut, and what it says is what holds once the mode is off.
func TestMaintenanceAndACubesProxySwitch(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{maintenanceEvery: quickMaintenance})
	listeningAt(t, r, "KEQ0000100", r.addr)
	maintenanceOn(t, r.st, "")
	noneListening(t, r, "KEQ0000100")
	rt := r.s.runtimeOfSerial("KEQ0000100")
	switched := func(on bool) {
		rt.setConfig(func(c *CubeConfig) { c.ProxyOff = !on })
		r.s.applyProxySwitches(rt)
	}
	switched(false)
	switched(true)
	if l := r.listeningOf("KEQ0000100"); len(l) != 0 {
		t.Fatalf("a switch opened a listener in the mode: %v", l)
	}
	maintenanceEnds(t, r.st)
	listeningAt(t, r, "KEQ0000100", r.addr)

	maintenanceOn(t, r.st, "")
	noneListening(t, r, "KEQ0000100")
	switched(false)
	maintenanceEnds(t, r.st)
	testkit.Eventually(t, "the tick to see the mode off", func() bool { return !proxiesShutNow(r.s) })
	if l := r.listeningOf("KEQ0000100"); len(l) != 0 {
		t.Errorf("a listener switched off in the mode listens after it: %v", l)
	}
}

// A step begun before the mode and answered with a maintenance session is
// refused before anything is written: a session of the key's makes no
// password, linked account or session.
func TestMaintenanceSessionEndsNoSignInStep(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	code := r.invite1(t, "anna", 201, nil).SetupCode
	step := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	maintenanceOn(t, r.st, "owner")
	status, session, body := enterMaintenance(t, r.ts, theMaintenanceKey)
	if status != 200 {
		t.Fatalf("enter: %d %s", status, body)
	}
	for what, answer := range map[string]string{
		"a provider": `{"pending":"` + step.Pending + `","confirm":"` + confirm + `","link":true}`,
		"a password": `{"pending":"` + step.Pending + `","password":"` + typed["password"].(string) + `"}`,
	} {
		status, body := callAPI(t, r.ts, "POST", "/api/v1/login/second", session, answer)
		if status != 403 || maintenanceCodeOf(body) != "maintenance_session" {
			t.Errorf("%s: %d %s, want 403 maintenance_session", what, status, body)
		}
	}
	r.untouched(t, "anna", code)
	if keys, err := r.st.Tokens(t.Context(), r.user(t, "anna").ID); err != nil || len(keys) != 0 {
		t.Errorf("sessions of anna: %d %v", len(keys), err)
	}
	maintenanceEnds(t, r.st)
	r.wantSession(t, "after the mode", r.link(t, step, confirm), false)
}

// The shared-LAN alert says that the LAN reaches the Cubes: it is not
// raised while the mode holds the listeners closed, comes once they are
// open again, and one told before the mode is not told a second time.
func TestMaintenanceHoldsTheSharedLANAlert(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, func(o *Options) { o.maintenanceEvery = quickMaintenance }))
	listeningAt(t, r.proxySwitchRig, "KEQ0000100", r.addr)
	maintenanceOn(t, r.st, "")
	noneListening(t, r.proxySwitchRig, "KEQ0000100")
	r.stay("bob", -1, nil)
	r.read(proxyAlertClock)
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("raised over closed listeners: %+v", got)
	}
	maintenanceEnds(t, r.st)
	listeningAt(t, r.proxySwitchRig, "KEQ0000100", r.addr)
	r.read(proxyAlertClock)
	if got := r.raised(); len(got) != 1 {
		t.Fatalf("after the mode: %d lines", len(got))
	}
	maintenanceOn(t, r.st, "")
	noneListening(t, r.proxySwitchRig, "KEQ0000100")
	r.read(proxyAlertClock)
	maintenanceEnds(t, r.st)
	listeningAt(t, r.proxySwitchRig, "KEQ0000100", r.addr)
	r.read(proxyAlertClock)
	if len(r.raised()) != 1 || len(r.lines("settled")) != 0 {
		t.Errorf("over a mode: %d lines, %d settled", len(r.raised()), len(r.lines("settled")))
	}
}
