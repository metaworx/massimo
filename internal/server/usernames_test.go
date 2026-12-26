// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Login names (AP Apartments v1.6, Block 14): their length and signs on
// the users' routes, the setting auth.user_names with its lookup, faked
// here, and the names that exist left as they are.

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// mailDNS is the resolver of these tests: a domain that begins with "mx"
// has an MX, "null" a null MX, "slow" no answer in time, "hold" none until
// released, "deaf" none until released whatever its context says (as Go's
// LookupMX on Windows), any other none at all.
type mailDNS struct {
	mu    sync.Mutex
	asked []string
	hold  chan struct{}
}

func (d *mailDNS) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	d.mu.Lock()
	d.asked = append(d.asked, name)
	d.mu.Unlock()
	switch {
	case strings.HasPrefix(name, "deaf"):
		<-d.hold
		return []*net.MX{{Host: "mail." + name}}, nil
	case strings.HasPrefix(name, "mx"):
		return []*net.MX{{Host: "mail." + name}}, nil
	case strings.HasPrefix(name, "null"):
		return []*net.MX{{Host: "."}}, nil
	case strings.HasPrefix(name, "slow"):
		return nil, &net.DNSError{Err: "timeout", IsTimeout: true}
	case strings.HasPrefix(name, "hold"):
		select {
		case <-d.hold:
		case <-ctx.Done():
		}
		return []*net.MX{{Host: "mail." + name}}, nil
	}
	return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
}

func (d *mailDNS) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
}

func (d *mailDNS) names() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.asked)
}

func setUserNames(t *testing.T, st *store.Store, level string) {
	t.Helper()
	if err := st.SetSetting(t.Context(), store.UserNamesKey, level); err != nil {
		t.Fatal(err)
	}
}

// statusAndCode is the status and code of an answer.
func statusAndCode(status int, text string) (int, string) {
	var e struct{ Code string }
	json.Unmarshal([]byte(text), &e)
	return status, e.Code
}

// Names of 1, 64, 254 characters with + and ' go through the users' routes
// and the log's user=; 255 are refused.
func TestLoginNameLengths(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	long := func(n int) string { return "o'b+" + strings.Repeat("a", n-4) }
	for _, name := range []string{"q", long(64), long(254), "o'brien+flat@example.invalid"} {
		body, _ := json.Marshal(map[string]string{"name": name})
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", "secret", string(body)); code != 201 {
			t.Fatalf("%d characters: %d %s", len(name), code, text)
		}
		code, text := callAPI(t, r.ts, "GET", "/api/v1/users/"+url.PathEscape(name), "secret", "")
		var u userView
		if json.Unmarshal([]byte(text), &u); code != 200 || u.Name != name {
			t.Errorf("GET of %d characters: %d %s", len(name), code, text)
		}
		for _, path := range []string{"/api/v1/log?user=", "/api/v1/audit?user="} {
			if code, text := callAPI(t, r.ts, "GET", path+url.QueryEscape(name), "secret", ""); code != 200 {
				t.Errorf("%s of %d characters: %d %s", path, len(name), code, text)
			}
		}
		if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/users/"+url.PathEscape(name), "secret", ""); code != 204 && code != 200 {
			t.Errorf("DELETE of %d characters: %d %s", len(name), code, text)
		}
	}
	body, _ := json.Marshal(map[string]string{"name": long(255)})
	if code, c := statusAndCode(callAPI(t, r.ts, "POST", "/api/v1/users", "secret", string(body))); code != 400 || c != "user_name_bad" {
		t.Errorf("255 characters: %d %s", code, c)
	}
}

// The three values of auth.user_names at POST /api/v1/users, with the mark
// in the users' answers and the names that exist left alone: they sign in
// at every level.
func TestUserNamesSetting(t *testing.T) {
	t.Parallel()
	dns := &mailDNS{}
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.MailResolver = dns
	r := startServer(t, quiet(), withLog(nil), withOptions(opts))
	st := opts.Store
	keyWithPassword(t, st, "old", store.RoleViewer, "p-pass-0042")
	post := func(name string) (int, string) {
		return statusAndCode(callAPI(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"`+name+`"}`))
	}
	marks := func() map[string]bool {
		code, text := callAPI(t, r.ts, "GET", "/api/v1/users", "secret", "")
		var list []userView
		if err := json.Unmarshal([]byte(text), &list); err != nil || code != 200 {
			t.Fatalf("list: %d %s", code, text)
		}
		out := map[string]bool{}
		for _, u := range list {
			out[u.Name] = u.NameRefused
		}
		return out
	}
	for _, c := range []struct {
		level, name, code string
		status            int
	}{
		{"any", "plain1", "", 201},
		{"any", "a@nowhere.invalid", "", 201},
		{"email", "plain2", "user_name_not_email", 400},
		{"email", "a@localhost", "user_name_not_email", 400},
		{"email", "b@nowhere.invalid", "", 201},
		{"email_mx", "plain3", "user_name_not_email", 400},
		{"email_mx", "c@mx.invalid", "", 201},
		{"email_mx", "d@nowhere.invalid", "user_name_no_mail_domain", 400},
		{"email_mx", "e@null.invalid", "user_name_no_mail_domain", 400},
		{"email_mx", "f@slow.invalid", "user_name_lookup_unanswered", 503},
		{"email_mx", "c@mx.invalid", "user_exists", 409},
	} {
		setUserNames(t, st, c.level)
		if status, code := post(c.name); status != c.status || code != c.code {
			t.Errorf("%s %s: %d %q, want %d %q", c.level, c.name, status, code, c.status, c.code)
		}
		if status, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"old","password":"p-pass-0042"}`); status != 200 {
			t.Errorf("%s: the old name signs in no more: %d %s", c.level, status, text)
		}
	}
	// Looked up for the addresses that could be made alone: not for a name
	// refused by its form, taken, or at a level without a lookup.
	if got := dns.names(); !slices.Equal(got, []string{"mx.invalid.", "nowhere.invalid.", "null.invalid.", "slow.invalid."}) {
		t.Errorf("looked up %q", got)
	}
	r.log.Has(t, testkit.Cursor(0), "the refused domain's line",
		testkit.Msg("api: a user's name refused: its domain takes no mail", "domain", "nowhere.invalid"))
	// A role that is none is refused before DNS is asked.
	before := len(dns.names())
	if status, code := statusAndCode(callAPI(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"g@mx.invalid","role":"nobody"}`)); status != 400 || code != "role_not_found" {
		t.Errorf("no role: %d %s", status, code)
	}
	if len(dns.names()) != before {
		t.Error("looked up for a role that is none")
	}
	resp, _ := testkit.Request(t, r.ts.URL, "POST", "/api/v1/users", "secret", `{"name":"f@slow.invalid"}`)
	if resp.StatusCode != 503 || resp.Header.Get("Retry-After") == "" {
		t.Errorf("unanswered: %d, Retry-After %q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}

	// The mark is by the form alone, never on the bootstrap owner, and none
	// where the setting is any.
	if err := func() error {
		_, err := st.AddUser(t.Context(), store.User{Name: store.BootstrapUser + "2", Role: store.RoleOwner}, "", 0)
		return err
	}(); err != nil {
		t.Fatal(err)
	}
	setUserNames(t, st, "email_mx")
	before = len(dns.names())
	got := marks()
	for name, want := range map[string]bool{"old": true, "plain1": true, "a@nowhere.invalid": false, store.BootstrapUser: false, store.BootstrapUser + "2": true} {
		if m, ok := got[name]; !ok || m != want {
			t.Errorf("mark of %s: %v (listed %v), want %v", name, m, ok, want)
		}
	}
	if len(dns.names()) != before {
		t.Error("the list looked up a name")
	}
	setUserNames(t, st, "any")
	for name, m := range marks() {
		if m {
			t.Errorf("any marks %s", name)
		}
	}
}

// The setting is a choice as announce is.
func TestUserNamesSettingValues(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	value := func() settingView {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/settings", "secret", "")
		var all map[string]settingView
		json.Unmarshal([]byte(text), &all)
		return all[store.UserNamesKey]
	}
	if v := value(); v.Value != "any" || v.Default != "any" || v.Set || v.Applies != "now" {
		t.Errorf("by default: %+v", v)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"auth.user_names":"email_mx"}`); code != 200 || value().Value != "email_mx" {
		t.Errorf("set: %d %s", code, text)
	}
	if status, code := statusAndCode(callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"auth.user_names":"mail"}`)); status != 400 || code != "setting_choice_bad" {
		t.Errorf("another value: %d %s", status, code)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"auth.user_names":null}`); code != 200 || value().Value != "any" {
		t.Errorf("null: %d %s", code, text)
	}
}

// An invitation makes a name too: the guest it makes is held to the
// setting, one that exists is not.
func TestUserNamesInvitation(t *testing.T) {
	t.Parallel()
	dns := &mailDNS{}
	r := newInviteRig(t, func(o *Options) { o.MailResolver = dns })
	r.invite1(t, "kim", 201, nil)
	setUserNames(t, r.st, "email_mx")
	if a := r.invite1(t, "bert", 400, nil); a.Code != "user_name_not_email" || r.hasUser(t, "bert") {
		t.Errorf("no address: %s", a.text)
	}
	if a := r.invite1(t, "bert@nowhere.invalid", 400, nil); a.Code != "user_name_no_mail_domain" || r.hasUser(t, "bert@nowhere.invalid") {
		t.Errorf("no mail: %s", a.text)
	}
	if a := r.invite1(t, "bert@slow.invalid", 503, nil); a.Code != "user_name_lookup_unanswered" || r.hasUser(t, "bert@slow.invalid") {
		t.Errorf("unanswered: %s", a.text)
	}
	r.invite1(t, "bert@mx.invalid", 201, nil)
	before := len(dns.names())
	r.invite1(t, "kim", 200, nil) // it exists: left as it is, nothing looked up
	if len(dns.names()) != before {
		t.Error("a name that exists was looked up")
	}
}

// probedDNS is a mailDNS that calls probe within each lookup.
type probedDNS struct {
	mailDNS
	probe func()
}

func (d *probedDNS) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	d.probe()
	return d.mailDNS.LookupMX(ctx, name)
}

// The lookup of an invitation runs outside factorMu, which every sign-in
// with a second factor takes: a DNS that is slow holds none of them up.
func TestUserNamesInvitationLock(t *testing.T) {
	t.Parallel()
	var r inviteRig
	var free atomic.Bool
	dns := &probedDNS{}
	dns.probe = func() {
		if r.s.factorMu.TryLock() {
			r.s.factorMu.Unlock()
			free.Store(true)
		}
	}
	r = newInviteRig(t, func(o *Options) { o.MailResolver = dns })
	setUserNames(t, r.st, "email_mx")
	r.invite1(t, "bert@mx.invalid", 201, nil)
	if len(dns.names()) != 1 || !free.Load() {
		t.Errorf("looked up %q, factorMu free meanwhile: %t", dns.names(), free.Load())
	}
}

// What bounds the lookups: one user's in a minute, and those under way at
// once, over all of them, none waiting.
func TestMailGate(t *testing.T) {
	t.Parallel()
	var g mailGate
	now := time.Now()
	for i := range mailLookupsEach {
		wait, done := g.enter(7, now)
		if done == nil {
			t.Fatalf("lookup %d refused for %d s", i, wait)
		}
		done()
	}
	if wait, done := g.enter(7, now.Add(time.Second)); done != nil || wait < 59 || wait > 60 {
		t.Errorf("one more: %d s, %v", wait, done != nil)
	}
	if _, done := g.enter(8, now); done == nil {
		t.Error("another user is refused")
	} else {
		done()
	}
	if _, done := g.enter(7, now.Add(mailLookupWindow)); done == nil {
		t.Error("refused a minute later")
	} else {
		done()
	}
	var held []func()
	for range mailLookupsAtOnce {
		_, done := g.enter(0, now)
		held = append(held, done)
	}
	if wait, done := g.enter(0, now); done != nil || wait <= 0 {
		t.Errorf("one more than at once: %d s, %v", wait, done != nil)
	}
	held[0]()
	if _, done := g.enter(0, now); done == nil {
		t.Error("refused after a place was freed")
	}

	// one at a time for a user, whatever its minute's count
	var one mailGate
	_, done := one.enter(7, now)
	if wait, again := one.enter(7, now); again != nil || wait <= 0 {
		t.Errorf("a second at once of one user: %d s, %v", wait, again != nil)
	}
	done()
	if _, again := one.enter(7, now); again == nil {
		t.Error("refused after its own ended")
	}
}

// A user a provider creates is named by its verified e-mail where the
// setting asks an address; an address that is taken, that is none or whose
// domain takes no mail makes no user, and nothing is suffixed.
func TestOIDCUserNames(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	f.methods = []string{"client_secret_post"}
	opts := storeOptions(t, t.TempDir(), "secret")
	dns := &mailDNS{}
	opts.MailResolver, opts.AuthFailures = dns, 1000
	r := startServer(t, quiet(), withOptions(opts))
	st := opts.Store
	if _, err := st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret,
		Enabled: true, AutoCreate: true, AutoRole: store.RoleGuest}, 0); err != nil {
		t.Fatal(err)
	}
	as := func(sub, email string) oidcRun {
		return f.signIn(t, r.ts, "cloud", map[string]any{"sub": sub, "email": email, "email_verified": true, "preferred_username": "Pia + Co"})
	}
	if name := signedInAs(t, r.ts, as("s0", "pia@mx.invalid")); name != "pia-+-co" {
		t.Errorf("any: %q", name)
	}
	if _, err := st.AddUser(t.Context(), store.User{Name: "taken@mx.invalid"}, "", 0); err != nil {
		t.Fatal(err)
	}
	setUserNames(t, st, "email_mx")
	if name := signedInAs(t, r.ts, as("s0", "pia@mx.invalid")); name != "pia-+-co" {
		t.Errorf("a user that exists: %q", name)
	}
	if name := signedInAs(t, r.ts, as("s1", "Anna+Flat@mx.invalid")); name != "anna+flat@mx.invalid" {
		t.Errorf("an address: %q", name)
	}
	users := func() int {
		u, err := st.Users(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return len(u)
	}
	before := users()
	for email, want := range map[string]string{
		"taken@mx.invalid":    "oidc-error=refused",
		"bert@localhost":      "oidc-error=refused",
		"\u212aim@mx.invalid": "oidc-error=refused", // the Kelvin sign folds to k
	} {
		if run := as("s9", email); run.fragment != want {
			t.Errorf("%s: %s, want %s", email, run.fragment, want)
		}
	}
	if n := users(); n != before {
		t.Errorf("%d users made", n-before)
	}
	// Under email_mx too no domain is looked up: the provider has verified
	// the mailbox, whatever DNS says of it.
	for sub, email := range map[string]string{"s2": "bert@null.invalid", "s3": "bert@slow.invalid"} {
		if name := signedInAs(t, r.ts, as(sub, email)); name != email {
			t.Errorf("%s: %q", email, name)
		}
	}
	if got := dns.names(); got != nil {
		t.Errorf("looked up %q", got)
	}
}

// The lookups' places through the route: one of a user at a time, four over
// all, and each held until the resolver has returned, though the request
// that asked was answered before.
func TestUserNamesLookupPlaces(t *testing.T) {
	t.Parallel()
	dns := &mailDNS{hold: make(chan struct{})}
	release := sync.OnceFunc(func() { close(dns.hold) })
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.MailResolver = dns
	r := startServer(t, quiet(), withOptions(opts))
	t.Cleanup(release)
	var keys []string
	for _, name := range []string{"k1", "k2", "k3", "k4", "k5"} {
		key, _ := keyWithPassword(t, opts.Store, name, store.RoleOwner, "p-pass-0042")
		keys = append(keys, key)
	}
	setUserNames(t, opts.Store, "email_mx")
	post := func(key, name string) (int, string) {
		return statusAndCode(callAPI(t, r.ts, "POST", "/api/v1/users", key, `{"name":"`+name+`"}`))
	}
	var wg sync.WaitGroup
	for i, key := range keys[:4] {
		wg.Go(func() {
			resp, text, err := testkit.TryRequest(r.ts.URL, "POST", "/api/v1/users", key, `{"name":"a@deaf`+strconv.Itoa(i)+`.invalid"}`)
			if err != nil {
				t.Error(err)
				return
			}
			if status, code := statusAndCode(resp.StatusCode, text); status != 503 || code != "user_name_lookup_unanswered" {
				t.Errorf("a resolver that ignores its context: %d %s", status, code)
			}
		})
	}
	wg.Wait()
	for what, key := range map[string]string{"the same user": keys[0], "a fifth": keys[4]} {
		resp, text := testkit.Request(t, r.ts.URL, "POST", "/api/v1/users", key, `{"name":"b@mx.invalid"}`)
		if resp.StatusCode != 503 || resp.Header.Get("Retry-After") == "" {
			t.Errorf("%s while the resolver is out: %d %s", what, resp.StatusCode, text)
		}
	}
	if got := dns.names(); len(got) != 4 {
		t.Errorf("looked up %q", got)
	}
	release()
	testkit.Eventually(t, "a place after the resolver returned", func() bool {
		status, _ := post(keys[0], "c@mx.invalid")
		return status == 201
	})
}

// An integration's user is made under the setting and carries no mark.
func TestUserNamesIntegration(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	setUserNames(t, st, "email")
	i, key := registerHA(t, st, []string{"read"})
	actsAs(t, r.s, key, haAnna, LevelView)
	own := ownUserOf(t, st, i, haAnna)
	code, text := callAPI(t, r.ts, "GET", "/api/v1/users", "secret", "")
	var list []userView
	if err := json.Unmarshal([]byte(text), &list); err != nil || code != 200 {
		t.Fatalf("list: %d %s", code, text)
	}
	at := slices.IndexFunc(list, func(u userView) bool { return u.Name == own.Name })
	if at < 0 || list[at].NameRefused || store.EmailName(own.Name) {
		t.Errorf("the integration's user %q: %s", own.Name, text)
	}
}

// A scoped maker sees the mark on the users it made.
func TestUserNamesScopedMaker(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	setUserNames(t, m.s.opts.Store, "email")
	code, text := callAPI(t, m.ts, "GET", "/api/v1/users", m.miaKey, "")
	var list []userView
	if err := json.Unmarshal([]byte(text), &list); err != nil || code != 200 || len(list) != 2 {
		t.Fatalf("list: %d %s", code, text)
	}
	for _, u := range list {
		if !u.NameRefused {
			t.Errorf("%s is not marked", u.Name)
		}
	}
}

// A name that is none, or no address where one is asked, is refused before
// the password is weighed or asked for.
func TestUserNamesBeforePassword(t *testing.T) {
	t.Parallel()
	opts := askingOptions(t, t.TempDir(), "secret")
	r := startServer(t, quiet(), withOptions(opts))
	_, olga := keyWithPassword(t, opts.Store, "olga", store.RoleOwner, "p-pass-0042")
	_, session, err := opts.Store.AddSession(t.Context(), olga.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	setUserNames(t, opts.Store, "email")
	for body, want := range map[string]string{
		`{"name":"a@example.invalid","password":"good-qvzk-0042"}`: "password_needed",
		`{"name":"a b","password":"x"}`:                            "user_name_bad",
		`{"name":"anna","password":"x"}`:                           "user_name_not_email",
		`{"name":"anna","password":"good-qvzk-0042"}`:              "user_name_not_email",
	} {
		if _, code := statusAndCode(callAPI(t, r.ts, "POST", "/api/v1/users", session, body)); code != want {
			t.Errorf("%s: %s, want %s", body, code, want)
		}
	}
}
