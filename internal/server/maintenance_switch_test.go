// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The page's switch of the maintenance mode (POST /api/v1/maintenance/on;
// AP IncidentTools v1.1, Block 10).

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const (
	switchPath     = "/api/v1/maintenance/on"
	switchPassword = "placeholder-pass-1"
)

// switchKey is the maintenance key of an answer of the switch, "" for a
// refusal.
func switchKey(body string) string {
	var a maintenanceOnAnswer
	json.Unmarshal([]byte(body), &a)
	return a.Key
}

// wantOff fails the test unless the mode is off.
func wantOff(t *testing.T, st *store.Store, what string) {
	t.Helper()
	m, err := st.Maintenance(t.Context())
	if err != nil || m.On {
		t.Fatalf("%s: the mode is %+v %v, want off", what, m, err)
	}
}

// switchRig is a server that asks for passwords, with an owner "anna"
// whose session's password was entered just now.
type switchRig struct {
	*rig
	st    *store.Store
	clock *askClock
	dir   string
	anna  store.User
	sess  string
}

func newSwitchRig(t *testing.T, mod ...func(*Options)) switchRig {
	t.Helper()
	c, dir := newAskClock(), t.TempDir()
	opts := askingOptions(t, dir, "secret")
	opts.askClock = c.now
	for _, m := range mod {
		m(&opts)
	}
	r := startServer(t, quiet(), withLog(slog.LevelDebug), withOptions(opts))
	_, anna := keyWithPassword(t, opts.Store, "anna", store.RoleOwner, switchPassword)
	return switchRig{rig: r, st: opts.Store, clock: c, dir: dir, anna: anna, sess: passwordSignIn(t, r.ts, "anna", switchPassword)}
}

// The switch wants an owner's session with the password of the last 5
// minutes: the answer is the key, once, not to be stored; the key lets the
// owner in, whose own session and every other are shut out; its session
// switches off.
func TestMaintenanceSwitchOn(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	other := passwordSignIn(t, r.ts, "anna", switchPassword)
	var me meView
	if code := getJSON(t, r.ts, r.sess, "/api/v1/me", &me); code != 200 || !me.MaintenanceSwitch {
		t.Fatalf("me offers no switch: %d %+v", code, me.MaintenanceSwitch)
	}
	logged := r.log.Mark()
	r.clock.step(passwordFresh)
	status, body := callAPI(t, r.ts, "POST", switchPath, r.sess, `{}`)
	wantAsk(t, "5 minutes later", status, answerCode(body), 403, "password_needed")
	wantOff(t, r.st, "without the password")
	code, got := askedWith(t, r.ts, "POST", switchPath, r.sess, `{}`, "made-up")
	wantAsk(t, "a made-up proof", code, got, 403, "password_proof_wrong")
	wantOff(t, r.st, "with a made-up proof")

	start := time.Now().Add(-time.Second)
	resp, body := callWith(t, r.ts, "POST", switchPath, r.sess, `{}`,
		map[string]string{ProofHeader: proofFor(t, r.s, r.anna.ID), "Idempotency-Key": "switch-1"})
	key := switchKey(body)
	if resp.StatusCode != 200 || key == "" {
		t.Fatalf("switch: %d %s", resp.StatusCode, body)
	}
	if c := resp.Header.Get("Cache-Control"); c != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", c)
	}
	m, err := r.st.Maintenance(t.Context())
	if err != nil || !m.On || m.By != "anna" || m.User != r.anna.UUID || m.KeyHash != store.HashToken(key) || m.KeepProxies || m.Since.Before(start.Truncate(time.Second)) {
		t.Fatalf("the mode: %+v %v", m, err)
	}
	// the same press again, the same Idempotency-Key among it: no key. The
	// mode's own 503 answers before any replay could; what keeps the key out
	// of the commands table (noCommand) is the scan of the store's files
	// below.
	for what, bearer := range map[string]string{"the caller": r.sess, "another session": other} {
		resp, body := callWith(t, r.ts, "POST", switchPath, bearer, `{}`,
			map[string]string{ProofHeader: proofFor(t, r.s, r.anna.ID), "Idempotency-Key": "switch-1"})
		wantShut(t, what, resp.StatusCode, body)
		if switchKey(body) != "" {
			t.Errorf("%s got a key again: %s", what, body)
		}
		status, body := callAPI(t, r.ts, "GET", "/api/v1/me", bearer, "")
		wantShut(t, what+", a read", status, body)
	}
	status, session, body := enterMaintenance(t, r.ts, key)
	if status != 200 || session == "" {
		t.Fatalf("enter: %d %s", status, body)
	}
	var mine meView
	if code := getJSON(t, r.ts, session, "/api/v1/me", &mine); code != 200 || mine.User == nil || mine.User.Name != "anna" || mine.MaintenanceSwitch {
		t.Errorf("the key's session: %d %+v", code, mine)
	}
	// it switches nothing on, and leaves the key as it is
	status, body = callAPI(t, r.ts, "POST", switchPath, session, `{}`)
	wantAsk(t, "the maintenance session", status, answerCode(body), 403, "maintenance_session")
	status, body = callAPI(t, r.ts, "POST", switchPath, "secret", `{}`)
	wantAsk(t, "the settings file's key while on", status, answerCode(body), 403, "maintenance_on_session_only")
	if after, err := r.st.Maintenance(t.Context()); err != nil || after.KeyHash != m.KeyHash {
		t.Errorf("the key was replaced: %v", err)
	}

	// the key is in the answer alone: no row of the audit or of the log,
	// no alert, no line of the server's log, no file of the store
	for _, path := range []string{"/api/v1/audit?limit=1000", "/api/v1/log?limit=1000", "/api/v1/log/alerts"} {
		status, body := callAPI(t, r.ts, "GET", path, session, "")
		if status != 200 || strings.Contains(body, key) {
			t.Errorf("%s: %d, or it holds the key", path, status)
		}
		if !strings.Contains(body, "maintenance") {
			t.Errorf("%s says nothing of the switch: %s", path, body)
		}
	}
	_, lines := callAPI(t, r.ts, "GET", "/api/v1/log?limit=1000", session, "")
	if !strings.Contains(lines, `"by": "anna"`) || !strings.Contains(lines, `"remote"`) {
		t.Errorf("the log does not say who and from where: %s", lines)
	}
	if _, alerts := callAPI(t, r.ts, "GET", "/api/v1/log/alerts", session, ""); !strings.Contains(alerts, `"kind": "maintenance"`) {
		t.Errorf("no alert of the switch: %s", alerts)
	}
	if !strings.Contains(fmt.Sprint(r.log.Since(logged, func(testkit.Record) bool { return true })), "maintenance mode on") {
		t.Error("no line of the switch in the server's log")
	}
	if n := r.log.Count(logged, func(rec testkit.Record) bool { return strings.Contains(fmt.Sprintf("%+v", rec), key) }); n != 0 {
		t.Errorf("%d lines of the server's log hold the key", n)
	}
	if status, body := callAPI(t, r.ts, "POST", "/api/v1/maintenance/off", session, ""); status != 200 {
		t.Fatalf("off: %d %s", status, body)
	}
	files, err := filepath.Glob(filepath.Join(r.dir, "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no files of the store: %v", err)
	}
	for _, f := range files {
		if raw, err := os.ReadFile(f); err == nil && bytes.Contains(raw, []byte(key)) {
			t.Errorf("%s holds the key", filepath.Base(f))
		}
	}
	if status, body := callAPI(t, r.ts, "GET", "/api/v1/me", r.sess, ""); status != 200 {
		t.Errorf("the owner's session after off: %d %s", status, body)
	}
}

// A switch spends the password's mark: once the mode has ended, the same
// session is asked for the password again.
func TestMaintenanceSwitchSpendsMark(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	if status, body := callAPI(t, r.ts, "POST", switchPath, r.sess, `{}`); status != 200 {
		t.Fatalf("switch: %d %s", status, body)
	}
	if _, _, err := r.st.ClearMaintenance(t.Context()); err != nil {
		t.Fatal(err)
	}
	status, body := callAPI(t, r.ts, "POST", switchPath, r.sess, `{}`)
	wantAsk(t, "a second switch", status, answerCode(body), 403, "password_needed")
	wantOff(t, r.st, "without the password again")
	resp, body := callWith(t, r.ts, "POST", switchPath, r.sess, `{}`,
		map[string]string{ProofHeader: proofFor(t, r.s, r.anna.ID)})
	if resp.StatusCode != 200 || switchKey(body) == "" {
		t.Fatalf("with a new proof: %d %s", resp.StatusCode, body)
	}
}

// Who is not an owner's session with the password switches nothing on.
func TestMaintenanceSwitchRefuses(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	st := r.st
	annaKey := userKeyOf(t, st, "anna")
	_, mona := keyWithPassword(t, st, "mona", store.RoleManager, switchPassword)
	_, otto := keyWithPassword(t, st, "otto", store.RoleOperator, switchPassword)
	_, integKey := registerHA(t, st, []string{"read", "setpoint"})
	keys, err := st.Tokens(t.Context(), r.anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	var keyID int64
	for _, k := range keys {
		if k.Kind == store.TokenAPI {
			keyID = k.ID
		}
	}
	for _, c := range []struct {
		what, bearer, body, proof, code string
		status                          int
	}{
		{"no token", "", `{}`, "", "token_wrong", 401},
		{"a manager", passwordSignIn(t, r.ts, "mona", switchPassword), `{}`, proofFor(t, r.s, mona.ID), "capability_owner_only", 403},
		{"an operator", passwordSignIn(t, r.ts, "otto", switchPassword), `{}`, proofFor(t, r.s, otto.ID), "capability_owner_only", 403},
		{"an owner's API key", annaKey, `{}`, proofFor(t, r.s, r.anna.ID), "maintenance_on_session_only", 403},
		{"the settings file's key", "secret", `{}`, "", "maintenance_on_session_only", 403},
		{"an integration", integKey, `{}`, "", "capability_owner_only", 403},
		// a session made from a key has entered no password
		{"a session from a key", keySession(t, st, keyID), `{}`, "", "password_needed", 403},
		{"a session without a password", signedIn(t, st, "anna"), `{}`, "", "password_needed", 403},
		{"another user's proof", signedIn(t, st, "anna"), `{}`, proofFor(t, r.s, mona.ID), "password_proof_wrong", 403},
		{"a field the route does not know", r.sess, `{"keep":true}`, "", "", 400},
	} {
		code, got := askedWith(t, r.ts, "POST", switchPath, c.bearer, c.body, c.proof)
		if code != c.status || c.code != "" && got != c.code {
			t.Errorf("%s: %d %q, want %d %q", c.what, code, got, c.status, c.code)
		}
		wantOff(t, st, c.what)
	}
	resp, body := callWith(t, r.ts, "POST", switchPath, r.sess, `{}`, map[string]string{"Sec-Fetch-Site": "cross-site"})
	wantAsk(t, "another site's page", resp.StatusCode, answerCode(body), 403, "cross_origin_refused")
	resp, body = callWith(t, r.ts, "POST", switchPath, r.sess, `{}`, map[string]string{"Origin": "https://elsewhere.example.com"})
	wantAsk(t, "another origin", resp.StatusCode, answerCode(body), 403, "cross_origin_refused")
	wantOff(t, st, "another site's page")
}

// A server without a signed-in user, and the server on a phone, have no
// switch.
func TestMaintenanceSwitchNotThere(t *testing.T) {
	t.Parallel()
	open := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	status, body := callAPI(t, open.ts, "POST", switchPath, "", `{}`)
	wantAsk(t, "the open server", status, answerCode(body), 403, "capability_owner_only")
	wantOff(t, open.s.opts.Store, "the open server")

	legacy := startServer(t, withOptions(Options{Token: "secret"}))
	status, body = callAPI(t, legacy.ts, "POST", switchPath, "secret", `{}`)
	wantAsk(t, "a server without a store", status, answerCode(body), 403, "capability_owner_only")

	phone := newSwitchRig(t, func(o *Options) { o.NoMaintenanceSwitch = true })
	status, body = callAPI(t, phone.ts, "POST", switchPath, phone.sess, `{}`)
	wantAsk(t, "the phone's server", status, answerCode(body), 403, "maintenance_not_here")
	wantOff(t, phone.st, "the phone's server")
	var me meView
	if code := getJSON(t, phone.ts, phone.sess, "/api/v1/me", &me); code != 200 || me.MaintenanceSwitch {
		t.Errorf("the phone's server offers the switch: %d", code)
	}
}

// Of two switches at once one is answered a key, which stays the mode's.
func TestMaintenanceSwitchOnce(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	sessions := []string{r.sess, passwordSignIn(t, r.ts, "anna", switchPassword), passwordSignIn(t, r.ts, "anna", switchPassword)}
	var mu sync.Mutex
	var keys []string
	var wg sync.WaitGroup
	for _, s := range sessions {
		wg.Go(func() {
			_, body, err := testkit.TryRequest(r.ts.URL, "POST", switchPath, s, `{}`)
			mu.Lock()
			defer mu.Unlock()
			if k := switchKey(body); err == nil && k != "" {
				keys = append(keys, k)
			}
		})
	}
	wg.Wait()
	m, err := r.st.Maintenance(t.Context())
	if err != nil || len(keys) != 1 || m.KeyHash != store.HashToken(keys[0]) {
		t.Errorf("%d keys answered for one mode: %v", len(keys), err)
	}
	// the store refuses it too, whoever got past the wrapper
	if err := r.st.SwitchMaintenanceOn(t.Context(), store.Maintenance{By: "bert"}); !errors.Is(err, store.ErrMaintenanceOn) {
		t.Errorf("a switch while on: %v", err)
	}
}

// keep_proxies keeps the Cube proxies and their clients, as -proxies keep
// does; without it they close.
func TestMaintenanceSwitchProxies(t *testing.T) {
	t.Parallel()
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprint("keep ", keep), func(t *testing.T) {
			t.Parallel()
			ports := &testkit.Ports{}
			addr := ports.Keep(t)
			o := storeOptions(t, t.TempDir(), "")
			o.maintenanceEvery, o.Proxy = quickMaintenance, []ProxyListener{{Addr: addr}}
			r := startServer(t, withOptions(o), listenOn(ports))
			st := r.s.opts.Store
			keyWithPassword(t, st, "anna", store.RoleOwner, switchPassword)
			sess := passwordSignIn(t, r.ts, "anna", switchPassword)
			client, lines := proxyClient(t, addr)
			// a stream ends at the switch, at the tick that reads the mode
			stream := openStream(t, r.ts, sess)
			r.keepAliveByTest()
			if status, body := callAPI(t, r.ts, "POST", switchPath, sess, fmt.Sprintf(`{"keep_proxies":%t}`, keep)); status != 200 {
				t.Fatalf("switch: %d %s", status, body)
			}
			testkit.Eventually(t, "the end of the stream", stream.Ended)
			m, err := st.Maintenance(t.Context())
			if err != nil || m.KeepProxies != keep {
				t.Fatalf("the mode: %+v %v", m, err)
			}
			if !keep {
				testkit.Eventually(t, "the listener closed", func() bool { return ports.Closed(t, addr) })
				return
			}
			// no event says that the tick has left it: many ticks' time
			if testkit.Within(50*quickMaintenance, func() bool { return ports.Closed(t, addr) }) {
				t.Error("a kept proxy was closed")
			}
			client.Write([]byte("l:\r\n"))
			if m, err := lines.Read(); err != nil || m.Type != 'L' {
				t.Errorf("the client of a kept proxy: %v %v", m, err)
			}
		})
	}
}
