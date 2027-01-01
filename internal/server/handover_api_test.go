// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const (
	// homeName is the address the box announces in the tests, homeURL its
	// exchange's, homePeer a browser of the home network and proxyPeer a
	// trusted proxy in it.
	homeName  = "home.example.invalid:62910"
	homeURL   = "https://" + homeName + "/api/v1/login/handover"
	homePeer  = "10.0.0.5:40000"
	proxyPeer = "10.0.0.9:40000"
	// discardURL is the call that ends a token unexchanged, checkURL the
	// one that asks whether the exchange would take it.
	discardURL = homeURL + "/discard"
	checkURL   = homeURL + "/check"
)

// handoverServer is a server that announces homeName, with anna signed in
// by her password.
type handoverServer struct {
	*rig
	st      *store.Store
	anna    store.User
	session string
}

func newHandoverServer(t *testing.T, edits ...func(*Options)) *handoverServer {
	t.Helper()
	opts := askingOptions(t, t.TempDir(), "secret")
	atHomeOf(t, &opts)
	for _, edit := range edits {
		edit(&opts)
	}
	h := &handoverServer{rig: startServer(t, quiet(), withLog(slog.LevelDebug), withOptions(opts)), st: opts.Store}
	var err error
	h.anna, err = h.st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	h.session = passwordSignIn(t, h.ts, "anna", "placeholder-pass-1")
	return h
}

// atHomeOf has a server announce homeName, with a trusted proxy and the
// box's own addresses, homePeer's network around one of them.
func atHomeOf(t *testing.T, opts *Options) {
	t.Helper()
	lan, err := applink.ParseHosts(homeName)
	if err != nil {
		t.Fatal(err)
	}
	opts.LAN = lan
	trusted, err := ParseTrustedProxies("10.0.0.9")
	if err != nil {
		t.Fatal(err)
	}
	opts.TrustedProxies = trusted
	opts.hostNets = func() []*net.IPNet {
		var out []*net.IPNet
		for _, own := range []string{"127.0.0.1/8", "10.0.0.1/24", "fd00::1/64", "fe80::2/64"} {
			ip, n, err := net.ParseCIDR(own)
			if err != nil {
				panic(err)
			}
			out = append(out, &net.IPNet{IP: ip, Mask: n.Mask})
		}
		return out
	}
}

// token asks for the handover token of a session.
func (h *handoverServer) token(t *testing.T, bearer string) string {
	t.Helper()
	code, text := callAPI(t, h.ts, "POST", "/api/v1/me/handover", bearer, "")
	var out struct {
		Token   string    `json:"token"`
		Expires time.Time `json:"expires_at"`
	}
	if json.Unmarshal([]byte(text), &out); code != 200 || out.Token == "" {
		t.Fatalf("handover token: %d %s", code, text)
	}
	if d := time.Until(out.Expires); d < store.HandoverLifetime-time.Minute || d > store.HandoverLifetime {
		t.Errorf("it lives %v", d)
	}
	return out.Token
}

// exchange is a request for the exchange of a token, from peer at url, with
// the name in TLS's SNI that a browser sends for it; a nil edit keeps it as
// it is.
func (h *handoverServer) exchange(token, peer, url string, edit func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, url, strings.NewReader(`{"token":"`+token+`"}`))
	r.RemoteAddr = peer
	if r.TLS != nil {
		r.TLS.ServerName = r.URL.Hostname() // httptest keeps the port in it, which SNI has not
		r.TLS.NegotiatedProtocol = "h2"     // as a browser's handshake ends; atHome refuses none
	}
	r.Header.Set("Content-Type", "application/json")
	if edit != nil {
		edit(r)
	}
	rec := httptest.NewRecorder()
	h.s.Handler().ServeHTTP(rec, r)
	return rec
}

// taken is the session an exchange answered for anna.
func taken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return takenBy(t, rec, "anna")
}

// takenBy is the session an exchange answered for the user name.
func takenBy(t *testing.T, rec *httptest.ResponseRecorder, name string) string {
	t.Helper()
	var out struct {
		Token string `json:"token"`
		User  struct {
			Name string `json:"name"`
		} `json:"user"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != 200 || out.Token == "" || out.User.Name != name {
		t.Fatalf("exchange: %d %s", rec.Code, rec.Body.String())
	}
	return out.Token
}

// The exchange gives a session of the user in the place of the one that
// held the token, with its rights and factor mark alone: the old one ends,
// the new one asks for the password at its first change that gives access
// and gets no handover token. The audit names both sessions and the
// address, and no row or log line holds a token.
func TestHandover(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	old, ok, err := h.st.TokenByHash(t.Context(), store.HashToken(h.session))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	mark := h.log.Mark()
	token := h.token(t, h.session)
	rec := h.exchange(token, homePeer, homeURL, nil)
	made := taken(t, rec)

	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 401 {
		t.Errorf("the old session: %d", code)
	}
	var me meView
	if code := getJSON(t, h.ts, made, "/api/v1/me", &me); code != 200 || me.User.Name != "anna" || me.PasswordUntil != nil {
		t.Errorf("the new session: %d %+v", code, me)
	}
	code, answer := askedWith(t, h.ts, "POST", "/api/v1/users/anna/tokens", made, `{"label":"x"}`, "")
	wantAsk(t, "a change that gives access", code, answer, 403, "password_needed")
	if code, text := callAPI(t, h.ts, "POST", "/api/v1/me/handover", made, ""); code != 403 || answerCode(text) != "handover_refused" {
		t.Errorf("a handover for it: %d %s", code, text)
	}
	tok, ok, err := h.st.TokenByHash(t.Context(), store.HashToken(made))
	if err != nil || !ok || tok.Factor != old.Factor || !strings.HasPrefix(tok.Label, "Moved home from ") || tok.ParentID != 0 {
		t.Errorf("the new session %+v %v %v", tok, ok, err)
	}
	// used up: a try again after a lost answer is refused and counts nothing
	for i := range 30 {
		if rec := h.exchange(token, homePeer, homeURL, nil); rec.Code != 401 || answerCode(rec.Body.String()) != "handover_gone" {
			t.Errorf("again, %d: %d %s", i, rec.Code, rec.Body.String())
			break
		}
	}

	rows, err := h.st.AuditList(t.Context(), time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		for _, secret := range []string{token, made} {
			if strings.Contains(string(row.Detail), secret) || strings.Contains(row.Target, secret) {
				t.Errorf("the audit row %s holds a token: %s", row.Action, row.Detail)
			}
		}
		if row.Action == "session.handover" && row.Result == store.ResultOK {
			found = true
			var d struct {
				From int64 `json:"from_token"`
				To   int64 `json:"to_token"`
			}
			json.Unmarshal(row.Detail, &d)
			if d.From != old.ID || d.To != tok.ID || row.TokenID != old.ID || row.Remote != "10.0.0.5" || row.Target != "user:anna" {
				t.Errorf("the row %+v %s", row, row.Detail)
			}
		}
	}
	if !found {
		t.Error("no audit row of the exchange")
	}
	if h.log.Count(mark, func(r testkit.Record) bool { return r.Msg == "api: session handed over" }) != 1 {
		t.Error("no log line of the exchange")
	}
	for _, r := range h.log.Since(mark, nil) {
		for _, secret := range []string{token, made, h.session} {
			if strings.Contains(r.Line, secret) {
				t.Errorf("a log line holds a token: %s", r.Msg)
			}
		}
	}
}

// notHomeCase is one way a request is not from home: its peer and URL, ""
// for homePeer and homeURL's, an edit of it, and the reason the log gives.
type notHomeCase struct {
	name, peer, url, reason string
	edit                    func(*http.Request)
}

// notHomeCases are the requests the box does not take for one from home.
func notHomeCases() []notHomeCase {
	header := func(name string) notHomeCase {
		return notHomeCase{name: name, reason: "a header a proxy adds", edit: func(r *http.Request) { r.Header.Set(name, "x") }}
	}
	const (
		own     = "the peer is the box's own address"
		noHome  = "the peer is no address of the home network"
		sni     = "the name in SNI is not the Host's"
		host    = "the Host is no home address of the box"
		another = "public.example.invalid"
	)
	return []notHomeCase{
		{name: "the box's own address", peer: "10.0.0.1:40000", reason: own},
		{name: "its own, IPv6", peer: "[fd00::1]:40000", reason: own},
		{name: "its own link-local", peer: "[fe80::2%eth0]:40000", reason: own},
		{name: "another name in SNI", reason: sni, edit: func(r *http.Request) { r.TLS.ServerName = another }},
		{name: "SNI for an address", url: "https://10.0.0.1:62910/api/v1/login/handover", reason: sni,
			edit: func(r *http.Request) { r.TLS.ServerName = another }},
		{name: "the loopback", peer: "127.0.0.1:40000", reason: noHome},
		{name: "the loopback, IPv6", peer: "[::1]:40000", reason: noHome},
		{name: "a public address", peer: "203.0.113.5:40000", reason: noHome},
		{name: "a public address, IPv6", peer: "[2001:db8::5]:40000", reason: noHome},
		{name: "a trusted proxy", peer: proxyPeer, reason: "the peer is a trusted proxy"},
		{name: "without TLS", reason: "no TLS", edit: func(r *http.Request) { r.TLS = nil }},
		{name: "another name", url: "https://other.example.invalid:62910/api/v1/login/handover", reason: host},
		{name: "another port", url: "https://home.example.invalid/api/v1/login/handover", reason: host},
		{name: "the request's own local", url: "https://10.0.0.1:62910/api/v1/login/handover", reason: host},
		header("X-Forwarded-For"), header("X-Forwarded-Proto"), header("X-Forwarded-Host"), header("X-Forwarded-Port"),
		header("X-Real-IP"), header("Forwarded"), header("Cf-Connecting-IP"), header("True-Client-IP"), header("Via"),
	}
}

// at is the case's peer and its URL, path after the exchange's.
func (c notHomeCase) at(path string) (peer, url string) {
	peer, url = c.peer, c.url
	if peer == "" {
		peer = homePeer
	}
	if url == "" {
		url = homeURL
	}
	return peer, url + path
}

// An exchange is taken from the home network alone, straight to the box,
// under one of its announced addresses, and so is the check of a token; a
// refused one uses the token up not, and counts nothing.
func TestHandoverNotHome(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	for _, c := range notHomeCases() {
		for _, path := range []string{"/check", ""} {
			peer, url := c.at(path)
			if rec := h.exchange(token, peer, url, c.edit); rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
				t.Errorf("%s%s: %d %s", c.name, path, rec.Code, rec.Body.String())
			}
		}
	}
	// still good, from a link-local address, the name in SNI in any case
	made := taken(t, h.exchange(token, "[fe80::1%25eth0]:40000", homeURL,
		func(r *http.Request) { r.TLS.ServerName = "HOME.example.invalid" }))
	// and without SNI, as a client of an address sends none
	taken(t, h.exchange(h.token(t, signedIn(t, h.st, "anna")), homePeer, homeURL,
		func(r *http.Request) { r.TLS.ServerName = "" }))
	if made == "" {
		t.Error("no session")
	}
}

// The check answers 204 for a token the exchange would take, and takes it
// not: the session and the token stay as they were, the exchange still
// works, and after it the check answers as a second exchange does. It is
// audited as the exchange is, and no row or line holds a token.
func TestHandoverCheck(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	old, ok, err := h.st.TokenByHash(t.Context(), store.HashToken(h.session))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	token := h.token(t, h.session)
	mark := h.log.Mark()
	for i := range 3 {
		if rec := h.exchange(token, homePeer, checkURL, nil); rec.Code != 204 || rec.Body.Len() != 0 {
			t.Fatalf("check %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 200 {
		t.Errorf("the session after the checks: %d", code)
	}
	made := taken(t, h.exchange(token, homePeer, homeURL, nil))
	if rec := h.exchange(token, homePeer, checkURL, nil); rec.Code != 401 || answerCode(rec.Body.String()) != "handover_gone" {
		t.Errorf("a check of an exchanged one: %d %s", rec.Code, rec.Body.String())
	}

	rows, err := h.st.AuditList(t.Context(), time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	checked, refused := 0, 0
	for _, row := range rows {
		if row.Action != "session.handover_check" {
			continue
		}
		if strings.Contains(string(row.Detail), token) || strings.Contains(row.Target, token) {
			t.Errorf("the audit row holds the token: %s", row.Detail)
		}
		var d struct {
			From int64 `json:"from_token"`
		}
		json.Unmarshal(row.Detail, &d)
		switch row.Result {
		case store.ResultOK:
			checked++
			if d.From != old.ID || row.TokenID != old.ID || row.Remote != "10.0.0.5" || row.Target != "user:anna" {
				t.Errorf("the row %+v %s", row, row.Detail)
			}
		case store.ResultRefused:
			refused++
		}
	}
	if checked != 3 || refused != 1 {
		t.Errorf("%d rows of a check that passed, want 3, and %d refused, want 1", checked, refused)
	}
	for _, r := range h.log.Since(mark, nil) {
		for _, secret := range []string{token, made, h.session} {
			if strings.Contains(r.Line, secret) {
				t.Errorf("a log line holds a token: %s", r.Msg)
			}
		}
	}
}

// What the check refuses, the exchange refuses the same way, with the same
// words: an account that may not be signed in, and a token whose session
// ended, which counts nothing.
func TestHandoverCheckRefusesAsTheExchange(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	same := func(what, token string, code int) {
		t.Helper()
		c, e := h.exchange(token, homePeer, checkURL, nil), h.exchange(token, homePeer, homeURL, nil)
		if c.Code != code || e.Code != code || c.Body.String() != e.Body.String() {
			t.Errorf("%s: the check %d %s, the exchange %d %s", what, c.Code, c.Body.String(), e.Code, e.Body.String())
		}
	}
	ended := h.token(t, h.session)
	if code, text := callAPI(t, h.ts, "POST", "/api/v1/logout", h.session, ""); code != 200 {
		t.Fatalf("logout: %d %s", code, text)
	}
	for range 30 {
		same("an ended one", ended, 401)
	}
	token := h.token(t, signedIn(t, h.st, "anna"))
	if _, err := h.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	c := h.exchange(token, homePeer, checkURL, nil)
	same("a disabled account", token, c.Code)
	if c.Code == 204 {
		t.Error("the check takes a disabled account's token")
	}
}

// A check of a token the box does not know counts against the address as an
// exchange of one does, and a check that passes lifts nothing: a token held
// does not buy guesses.
func TestHandoverCheckCounted(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	locked := false
	for i := range 30 {
		if rec := h.exchange("wrong"+strconv.Itoa(i), homePeer, checkURL, nil); rec.Code == 429 {
			locked = true
			break
		} else if rec.Code != 401 || answerCode(rec.Body.String()) != "handover_gone" {
			t.Fatalf("a wrong one: %d %s", rec.Code, rec.Body.String())
		}
		if rec := h.exchange(token, homePeer, checkURL, nil); rec.Code != 204 && rec.Code != 429 {
			t.Fatalf("the good one: %d %s", rec.Code, rec.Body.String())
		}
	}
	if !locked {
		t.Error("wrong tokens between checks that pass lock nothing out")
	}
	for _, url := range []string{checkURL, homeURL} {
		if rec := h.exchange(token, homePeer, url, nil); rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
			t.Errorf("%s from a locked address: %d %s", url, rec.Code, rec.Body.String())
		}
	}
}

// Each refused exchange, check or discard leaves one line that names why and
// the peer, never the token.
func TestHandoverRefusalsAreLogged(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	// line is the one line of a refusal the action after mark left
	line := func(what string, mark testkit.Cursor, peer, reason string) {
		t.Helper()
		var said []testkit.Record
		for _, r := range h.log.Since(mark, nil) {
			if strings.HasPrefix(r.Msg, "api: handover refused") {
				said = append(said, r)
			}
			if strings.Contains(r.Line, token) {
				t.Errorf("%s: a line holds the token: %s", what, r.Msg)
			}
		}
		host, _, _ := net.SplitHostPort(peer)
		if len(said) != 1 || !strings.HasPrefix(said[0].Msg, "api: handover refused, "+reason) || said[0].Attrs["peer"] != host {
			t.Errorf("%s: want one line %q of %s, got %v", what, reason, host, said)
		}
	}
	for _, c := range notHomeCases() {
		for _, path := range []string{"/check", "", "/discard"} {
			peer, url := c.at(path)
			mark := h.log.Mark()
			h.exchange(token, peer, url, c.edit)
			line(c.name+path, mark, peer, c.reason)
		}
	}
	for _, c := range []struct{ what, token, url, reason string }{
		{"an unknown token", "wrong-token-1", homeURL, "the token is unknown"},
		{"an unknown token, checked", "wrong-token-2", checkURL, "the token is unknown"},
	} {
		mark := h.log.Mark()
		h.exchange(c.token, homePeer, c.url, nil)
		line(c.what, mark, homePeer, c.reason)
	}
	mark := h.log.Mark()
	h.exchange(token, homePeer, homeURL, func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader("{")) })
	line("no token in the body", mark, homePeer, "the body holds no token")

	ended := h.token(t, signedIn(t, h.st, "anna"))
	taken(t, h.exchange(ended, homePeer, homeURL, nil))
	mark = h.log.Mark()
	h.exchange(ended, homePeer, homeURL, nil)
	line("an ended token", mark, homePeer, "the token has ended")

	disabled := h.token(t, signedIn(t, h.st, "anna"))
	if _, err := h.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	mark = h.log.Mark()
	h.exchange(disabled, homePeer, checkURL, nil)
	if n := h.log.Count(mark, func(r testkit.Record) bool { return strings.HasPrefix(r.Msg, "api: handover refused, ") }); n != 1 {
		t.Errorf("a disabled account: %d lines, %v", n, h.log.Since(mark, nil))
	}

	for i := range 30 {
		if h.exchange("guess"+strconv.Itoa(i), "10.0.0.7:40000", homeURL, nil).Code == 429 {
			break
		}
	}
	mark = h.log.Mark()
	h.exchange(token, "10.0.0.7:40000", checkURL, nil)
	line("a locked address", mark, "10.0.0.7:40000", "the address is locked out")
}

// A refusal is said at warn once in five minutes for an address and a
// reason, and at debug otherwise: a request needs no sign-in, so it fills
// no log.
func TestHandoverRefusalsAreSaidSeldomAtWarn(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	mark := h.log.Mark()
	count := func(level slog.Level) int {
		return h.log.Count(mark, func(r testkit.Record) bool {
			return r.Level == level && strings.HasPrefix(r.Msg, "api: handover refused, ")
		})
	}
	for range 3 {
		h.exchange("x", "203.0.113.5:40000", homeURL, nil)
	}
	if w, d := count(slog.LevelWarn), count(slog.LevelDebug); w != 1 || d != 2 {
		t.Errorf("one reason: %d at warn, %d at debug", w, d)
	}
	h.exchange("x", "203.0.113.5:40000", homeURL, func(r *http.Request) { r.Header.Set("Via", "x") })
	h.exchange("x", "203.0.113.6:40000", homeURL, nil)
	if w := count(slog.LevelWarn); w != 3 {
		t.Errorf("another reason and another address: %d at warn, want 3", w)
	}
}

// A handshake that negotiated no protocol is refused as not home, with a log
// line that names it and the peer, whatever the request is: a proxy that ends
// TLS may send no ALPN, a browser sends h2 or http/1.1 (the listener offers
// both, certs.TestConfigNegotiatesALPN). It covers the discard route too, and
// the other refusals are as they were: a trusted proxy and a request with no
// TLS get no such line.
func TestHandoverNoALPN(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	noALPN := func(r *http.Request) { r.TLS.NegotiatedProtocol = "" }
	mark := h.log.Mark()
	// said counts the lines that name no ALPN, of any peer and level;
	// warned those at warn, of the peer given
	said := func() int {
		return h.log.Count(mark, func(r testkit.Record) bool { return strings.Contains(r.Msg, "no ALPN") })
	}
	warned := func(peer string) int {
		return h.log.Count(mark, func(r testkit.Record) bool {
			return r.Level == slog.LevelWarn && strings.Contains(r.Msg, "no ALPN") && r.Attrs["peer"] == peer
		})
	}
	// both routes refuse it; the line is a warning for the first request of
	// an address, a debug line for the later ones within five minutes, and
	// another address gets its own warning
	for i, c := range []struct{ name, peer, url string }{
		{"the exchange", homePeer, homeURL},
		{"the discard route", homePeer, discardURL},
		{"the exchange again", homePeer, homeURL},
		{"another address, the discard route", "10.0.0.6:40000", discardURL},
	} {
		if rec := h.exchange(token, c.peer, c.url, noALPN); rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
			t.Errorf("%s with no ALPN: %d %s", c.name, rec.Code, rec.Body.String())
		}
		if said() != i+1 {
			t.Errorf("%s: no line that names no ALPN: %v", c.name, h.log.Since(mark, nil))
		}
	}
	if warned("10.0.0.5") != 1 || warned("10.0.0.6") != 1 {
		t.Errorf("one warning for each address, the rest at debug: %v", h.log.Since(mark, nil))
	}
	if n := h.log.Count(mark, func(r testkit.Record) bool {
		return strings.Contains(r.Msg, "no ALPN") && r.Level == slog.LevelDebug && r.Attrs["peer"] == "10.0.0.5"
	}); n != 2 {
		t.Errorf("%d debug lines of the first address, want 2: %v", n, h.log.Since(mark, nil))
	}
	// the refusals that came first say nothing of ALPN, whichever the peer
	before := said()
	for name, c := range map[string]struct {
		peer string
		edit func(*http.Request)
	}{
		"a trusted proxy": {peer: proxyPeer, edit: noALPN},
		"no TLS":          {peer: homePeer, edit: func(r *http.Request) { r.TLS = nil }},
		"a public peer":   {peer: "203.0.113.5:40000", edit: noALPN},
	} {
		if rec := h.exchange(token, c.peer, homeURL, c.edit); rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	if said() != before {
		t.Errorf("a refusal that is not the ALPN's names it: %v", h.log.Since(mark, nil))
	}
	// the token was used up by none; h2, http/1.1 and the discard pass
	for _, proto := range []string{"h2", "http/1.1"} {
		made := taken(t, h.exchange(h.token(t, signedIn(t, h.st, "anna")), homePeer, homeURL,
			func(r *http.Request) { r.TLS.NegotiatedProtocol = proto }))
		if made == "" {
			t.Errorf("%s: no session", proto)
		}
	}
	if rec := h.exchange(token, homePeer, discardURL, func(r *http.Request) { r.TLS.NegotiatedProtocol = "http/1.1" }); rec.Code != 204 {
		t.Errorf("discard with http/1.1: %d %s", rec.Code, rec.Body.String())
	}
	if rec := h.exchange(token, homePeer, homeURL, nil); rec.Code != 401 {
		t.Errorf("the token, discarded, then exchanged: %d %s", rec.Code, rec.Body.String())
	}
}

// A refusal of a handover is said at warn once for an address and a reason in
// five minutes, and at most maxTracked of them are kept, so that no one fills
// the log or the memory without a sign-in.
func TestHandoverRefusalsKept(t *testing.T) {
	t.Parallel()
	p := plainRefusals{every: handoverLogEvery}
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	if !p.due("10.0.0.5", at) || p.due("10.0.0.5", at.Add(handoverLogEvery-time.Second)) {
		t.Error("an address is said once in the time")
	}
	if !p.due("10.0.0.6", at.Add(time.Second)) {
		t.Error("another address has its own")
	}
	if !p.due("10.0.0.5", at.Add(handoverLogEvery)) {
		t.Error("said again after the time")
	}
	for i := range 2 * maxTracked {
		p.due("192.0.2."+strconv.Itoa(i), at.Add(time.Hour))
	}
	if len(p.at) > maxTracked {
		t.Errorf("%d addresses kept, at most %d", len(p.at), maxTracked)
	}
}

// On an IPv6 home network the browsers have global addresses of the
// network's prefix: a peer inside a prefix of 64 bits or more of an interface
// of the box is home. One outside it, a shorter prefix, the far end of a /127,
// a /128, an address of 6to4 or Teredo (whatever prefix an interface has
// there), an IPv4-mapped one, the box's own address and a public IPv4 prefix
// of the box are not.
func TestHandoverGlobalIPv6AtHome(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t, func(o *Options) {
		o.hostNets = func() []*net.IPNet {
			var out []*net.IPNet
			for _, own := range []string{
				"127.0.0.1/8", "10.0.0.1/24", "203.0.113.1/24",
				"2001:db8:1::1/64",    // the home network's
				"2001:db8:48::1/48",   // a prefix shorter than a network's: a provider's
				"2001:db8:32::1/32",   // as short
				"2001:db8:ff::1/127",  // a point-to-point link's two ends
				"2001:db8:fe::1/128",  // the box alone
				"2001:0:4136::1/32",   // Teredo's tunnel
				"2002:c000:204::1/16", // 6to4's tunnel
				"2002:c000:205::1/64", // a 6to4 address with a length of a network
			} {
				ip, n, err := net.ParseCIDR(own)
				if err != nil {
					panic(err)
				}
				out = append(out, &net.IPNet{IP: ip, Mask: n.Mask})
			}
			return out
		}
	})
	for name, c := range map[string]struct {
		peer string
		home bool
	}{
		"in the box's prefix":       {peer: "[2001:db8:1::5]:40000", home: true},
		"in the prefix, far inside": {peer: "[2001:db8:1:0:dead:beef:0:7]:40000", home: true},
		"another prefix":            {peer: "[2001:db8:2::5]:40000"},
		"the box's own address":     {peer: "[2001:db8:1::1]:40000"},
		"a /48 of the box's":        {peer: "[2001:db8:48:7::5]:40000"},
		"a /32 of the box's":        {peer: "[2001:db8:32:7::5]:40000"},
		"the far end of a /127":     {peer: "[2001:db8:ff::]:40000"},
		"a /128 of the box's":       {peer: "[2001:db8:fe::2]:40000"},
		"Teredo":                    {peer: "[2001:0:4136:e378::5]:40000"},
		"6to4, a /16":               {peer: "[2002:c000:204::5]:40000"},
		"6to4, a /64":               {peer: "[2002:c000:205::5]:40000"},
		"an IPv4-mapped address":    {peer: "[::ffff:203.0.113.5]:40000"},
		"a public IPv4 prefix":      {peer: "203.0.113.5:40000"},
		"the private one, as ever":  {peer: homePeer, home: true},
	} {
		rec := h.exchange(h.token(t, signedIn(t, h.st, "anna")), c.peer, homeURL, nil)
		if c.home {
			taken(t, rec)
		} else if rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

// Of the interfaces of the box only one that is up and no tunnel is a home
// network's.
func TestHomeInterface(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		flags net.Flags
		home  bool
	}{
		"up":                  {flags: net.FlagUp | net.FlagBroadcast | net.FlagMulticast, home: true},
		"down":                {flags: net.FlagBroadcast},
		"a tunnel":            {flags: net.FlagUp | net.FlagPointToPoint},
		"a tunnel that is up": {flags: net.FlagUp | net.FlagPointToPoint | net.FlagMulticast},
	} {
		if got := homeInterface(c.flags); got != c.home {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// Where the box cannot read its own addresses, it takes no exchange.
func TestHandoverWithoutHostAddresses(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t, func(o *Options) { o.hostNets = func() []*net.IPNet { return nil } })
	rec := h.exchange(h.token(t, h.session), homePeer, homeURL, nil)
	if rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

// The page at home discards a token it does not want: by the token alone,
// from home alone, it ends the token and nothing else, and says nothing
// about one it does not know.
func TestHandoverDiscard(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	if rec := h.exchange(token, "203.0.113.5:40000", discardURL, nil); rec.Code != 403 || answerCode(rec.Body.String()) != "handover_not_home" {
		t.Errorf("not from home: %d %s", rec.Code, rec.Body.String())
	}
	if rec := h.exchange(token, homePeer, discardURL, nil); rec.Code != 204 {
		t.Fatalf("discard: %d %s", rec.Code, rec.Body.String())
	}
	if rec := h.exchange(token, homePeer, homeURL, nil); rec.Code != 401 {
		t.Errorf("discarded, then exchanged: %d %s", rec.Code, rec.Body.String())
	}
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 200 {
		t.Errorf("the session: %d", code)
	}
	for i := range 30 {
		if rec := h.exchange("wrong"+strconv.Itoa(i), homePeer, discardURL, nil); rec.Code != 204 {
			t.Fatalf("an unknown one, %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	// an exchanged one stays known, so that a try again counts nothing
	token = h.token(t, h.session)
	made := taken(t, h.exchange(token, homePeer, homeURL, nil))
	if rec := h.exchange(token, homePeer, discardURL, nil); rec.Code != 204 {
		t.Errorf("discard of an exchanged one: %d %s", rec.Code, rec.Body.String())
	}
	for i := range 30 {
		if rec := h.exchange(token, homePeer, homeURL, nil); rec.Code != 401 {
			t.Fatalf("again, %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", made, ""); code != 200 {
		t.Errorf("the session made: %d", code)
	}
}

// A token is given to a session of a sign-in alone.
func TestHandoverIssue(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	refused := func(what, bearer string, headers map[string]string) {
		t.Helper()
		resp, text := callWith(t, h.ts, "POST", "/api/v1/me/handover", bearer, "", headers)
		if resp.StatusCode != 403 || answerCode(text) != "handover_refused" {
			t.Errorf("%s: %d %s", what, resp.StatusCode, text)
		}
	}
	_, key, err := h.st.AddKey(t.Context(), h.anna.ID, store.KeyOptions{Label: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	refused("an API key", key, nil)
	code, text := callAPI(t, h.ts, "POST", "/api/v1/login/key", key, "")
	var made struct {
		Token string `json:"token"`
	}
	if json.Unmarshal([]byte(text), &made); code != 200 {
		t.Fatalf("login by key: %d %s", code, text)
	}
	refused("a session from a key", made.Token, nil)
	_, haKey := registerHA(t, h.st, []string{"read"})
	refused("an integration's key", haKey, nil)
	refused("an integration's call for a user", haKey, as(haAnna, LevelView))
	// a session that was open before, made without a sign-in's request
	h.token(t, signedIn(t, h.st, "anna"))
}

// A wrong token counts against the address as a wrong bearer does; one
// that ended with its session does not.
func TestHandoverCounted(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	ended := h.token(t, h.session)
	if code, text := callAPI(t, h.ts, "POST", "/api/v1/logout", h.session, ""); code != 200 {
		t.Fatalf("logout: %d %s", code, text)
	}
	for i := range 30 {
		if rec := h.exchange(ended, homePeer, homeURL, nil); rec.Code != 401 {
			t.Fatalf("an ended one, %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	locked := 0
	for i := range 30 {
		rec := h.exchange("wrong"+strconv.Itoa(i), homePeer, homeURL, nil)
		if rec.Code == 429 {
			locked++
		} else if rec.Code != 401 {
			t.Fatalf("a wrong one: %d %s", rec.Code, rec.Body.String())
		}
	}
	if locked == 0 {
		t.Error("wrong tokens lock nothing out")
	}
}

// A body over the limit is refused at each of the three routes, which need no
// sign-in, and the token in it is not looked at: the discard does not end it
// (ANALYSIS ReviewThree H1).
func TestHandoverBodyBounded(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	body := `{"token":"` + token + `"` + strings.Repeat(" ", 64<<10) + `}`
	for _, url := range []string{discardURL, checkURL, homeURL} {
		rec := h.exchange(token, homePeer, url, func(r *http.Request) {
			r.Body = io.NopCloser(strings.NewReader(body))
			r.ContentLength = int64(len(body))
		})
		if rec.Code != 400 {
			t.Errorf("%s: %d %s", url, rec.Code, rec.Body.String())
		}
	}
	if rec := h.exchange(token, homePeer, checkURL, nil); rec.Code != 204 {
		t.Errorf("the token after them: %d %s", rec.Code, rec.Body.String())
	}
}
