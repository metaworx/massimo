// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strconv"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// prefixes reads addresses and ranges for a test, an address as a range
// of its whole length.
func prefixes(t *testing.T, entries ...string) []netip.Prefix {
	t.Helper()
	l, err := parseAllowedFrom(entries)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// heldKey makes an API key of the user id held to the addresses given,
// and returns it with its secret.
func heldKey(t *testing.T, st *store.Store, userID int64, label string, from ...string) (store.Token, string) {
	t.Helper()
	tok, secret, err := st.AddKey(t.Context(), userID, store.KeyOptions{Label: label, AllowedFrom: prefixes(t, from...)})
	if err != nil {
		t.Fatal(err)
	}
	return tok, secret
}

// An API key held to addresses (AP KeyLife v1.3, Block 11; D25-A,
// D44-A): from an allowed peer it is let in; from another, 401
// token_wrong as a token that ended is (AP MobileApp v1.7, Block 22,
// D150-F), counted as no guess and its use not written, the key's row
// taking the address and the time of the refusal; a
// request forwarded through a peer that is no trusted proxy is refused,
// its peer allowed or not; its session follows the key's list, narrowed
// at once; a key it makes takes its list, or one within it, a wider one
// 403 key_from_wider; a list that does not read 400 key_from_bad; PUT
// sets and clears it; and a key without a list is let in as before.
func TestKeyFromAddress(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.AuthFailures = 3
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	me := func(what, bearer string, headers map[string]string, want int, wantCode string) {
		t.Helper()
		resp, text := callWith(t, ts, "GET", "/api/v1/me", bearer, "", headers)
		if resp.StatusCode != want || answerCode(text) != wantCode {
			t.Errorf("%s: %d %s, want %d %q", what, resp.StatusCode, text, want, wantCode)
		}
	}

	here, hereSecret := heldKey(t, st, anna.ID, "here", "127.0.0.1")
	me("a key held to the peer's address", hereSecret, nil, 200, "")
	_, plain := heldKey(t, st, anna.ID, "plain")
	me("a key without a list", plain, nil, 200, "")
	away, awaySecret := heldKey(t, st, anna.ID, "away", "192.0.2.0/24", "2001:db8::/32")
	for range 5 {
		me("a key from an address not in its list", awaySecret, nil, 401, "token_wrong")
	}
	if row := keyRefusalRow(t, st, away.ID); !row.LastUsedAt.IsZero() {
		t.Errorf("the refused key's use written: %v", row.LastUsedAt)
	} else if row.RefusedFrom != "127.0.0.1" || row.RefusedAt.IsZero() {
		t.Errorf("the refused key's row: refused from %q at %v, want 127.0.0.1 and a time", row.RefusedFrom, row.RefusedAt)
	}
	if row, _, err := st.Token(ctx, here.ID); err != nil || row.RefusedFrom != "" || !row.RefusedAt.IsZero() {
		t.Errorf("a key not refused: refused from %q at %v %v, want none", row.RefusedFrom, row.RefusedAt, err)
	}
	me("a key let in after the refusals: none counted as a guess", hereSecret, nil, 200, "")
	me("a request forwarded through a peer that is no trusted proxy", hereSecret, map[string]string{"X-Forwarded-For": "127.0.0.1"}, 401, "token_wrong")
	me("a key without a list, forwarded", plain, map[string]string{"X-Forwarded-For": "198.51.100.1"}, 200, "")

	// Its session follows the key's list, narrowed at once.
	session := keySession(t, st, here.ID)
	me("the session of a key held to the peer's address", session, nil, 200, "")
	awaySession := keySession(t, st, away.ID)
	me("the session of a key held elsewhere", awaySession, nil, 401, "token_wrong")
	narrowed := prefixes(t, "192.0.2.1")
	if _, err := st.SetTokenLife(ctx, here.ID, store.TokenLife{AllowedFrom: &narrowed}); err != nil {
		t.Fatal(err)
	}
	me("the session once its key's list is narrowed", session, nil, 401, "token_wrong")
	me("the key once its list is narrowed", hereSecret, nil, 401, "token_wrong")
	back := prefixes(t, "127.0.0.0/8")
	if _, err := st.SetTokenLife(ctx, here.ID, store.TokenLife{AllowedFrom: &back}); err != nil {
		t.Fatal(err)
	}
	me("the key once its list holds the peer again", hereSecret, nil, 200, "")

	// A key it makes takes its list, or one within it.
	tokens := "/api/v1/users/anna/tokens"
	code, text := callAPI(t, ts, "POST", tokens, hereSecret, `{"label":"heir"}`)
	var made struct {
		ID          int64    `json:"id"`
		AllowedFrom []string `json:"allowed_from"`
	}
	if json.Unmarshal([]byte(text), &made); code != 201 || !slices.Equal(made.AllowedFrom, []string{"127.0.0.0/8"}) {
		t.Errorf("a key made by a key held to addresses: %d %s, want its list", code, text)
	}
	code, text = callAPI(t, ts, "POST", tokens, session, `{"label":"from the session","allowed_from":["127.0.0.1"]}`)
	if json.Unmarshal([]byte(text), &made); code != 201 || !slices.Equal(made.AllowedFrom, []string{"127.0.0.1/32"}) {
		t.Errorf("a key within the list, made by the key's session: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "POST", tokens, hereSecret, `{"label":"wider","allowed_from":["127.0.0.1","192.0.2.0/24"]}`)
	if code != 403 || answerCode(text) != "key_from_wider" {
		t.Errorf("a key beyond the maker's list: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "POST", tokens, plain, `{"label":"from a key anywhere"}`)
	var anywhere tokenView
	if json.Unmarshal([]byte(text), &anywhere); code != 201 || anywhere.AllowedFrom != nil {
		t.Errorf("a key made by a key without a list: %d %s, want none", code, text)
	}
	for _, bad := range []string{`["not an address"]`, `["192.0.2.1%eth0"]`, `["192.0.2.300"]`} {
		code, text = callAPI(t, ts, "POST", tokens, "secret", `{"label":"bad","allowed_from":`+bad+`}`)
		if code != 400 || answerCode(text) != "key_from_bad" {
			t.Errorf("allowed_from %s: %d %s, want 400 key_from_bad", bad, code, text)
		}
	}
	if code, text = callAPI(t, ts, "POST", tokens, "secret", `{"label":"every","allowed_from":["0.0.0.0/0"]}`); code != 400 {
		t.Errorf("a range of every address: %d %s, want 400", code, text)
	}
	many := make([]string, maxAllowedFrom+1)
	for i := range many {
		many[i] = "192.0.2." + strconv.Itoa(i+1)
	}
	body, _ := json.Marshal(map[string]any{"label": "many", "allowed_from": many})
	if code, text = callAPI(t, ts, "POST", tokens, "secret", string(body)); code != 400 {
		t.Errorf("%d entries: %d %s, want 400", len(many), code, text)
	}

	// PUT sets and clears it; the list says it.
	path := tokens + "/" + strconv.FormatInt(away.ID, 10)
	var view tokenView
	code, text = callAPI(t, ts, "PUT", path, "secret", `{"allowed_from":["127.0.0.1", "2001:db8::1"]}`)
	if json.Unmarshal([]byte(text), &view); code != 200 || !slices.Equal(view.AllowedFrom, []string{"127.0.0.1/32", "2001:db8::1/128"}) {
		t.Errorf("PUT allowed_from: %d %s", code, text)
	}
	me("the key let in once its list holds the peer", awaySecret, nil, 200, "")
	code, text = callAPI(t, ts, "PUT", path, "secret", `{"allowed_from":[]}`)
	var cleared tokenView
	if json.Unmarshal([]byte(text), &cleared); code != 200 || cleared.AllowedFrom != nil {
		t.Errorf("PUT allowed_from []: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "GET", tokens, "secret", "")
	var list []tokenView
	if json.Unmarshal([]byte(text), &list); code != 200 {
		t.Fatalf("the list: %d %s", code, text)
	}
	for _, v := range list {
		switch v.ID {
		case here.ID:
			if !slices.Equal(v.AllowedFrom, []string{"127.0.0.0/8"}) {
				t.Errorf("the list's key held to addresses: %+v", v)
			}
		case away.ID:
			if v.AllowedFrom != nil {
				t.Errorf("the list's key let in from anywhere again: %+v", v)
			}
		}
	}
}

// Behind a trusted proxy the client it names decides (AP KeyLife v1.3,
// Block 11, D25-A): a key held to it is let in, one held elsewhere
// refused; and a stream ticket taken at an allowed address opens no
// stream from another (D44-A).
func TestKeyFromBehindProxy(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.TrustedProxies = prefixes(t, "127.0.0.1")
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	anna, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, secret := heldKey(t, st, anna.ID, "behind the proxy", "192.0.2.7")
	via := func(client string) map[string]string { return map[string]string{"X-Forwarded-For": client} }
	if resp, text := callWith(t, ts, "GET", "/api/v1/me", secret, "", via("192.0.2.7")); resp.StatusCode != 200 {
		t.Errorf("the client the trusted proxy names, allowed: %d %s", resp.StatusCode, text)
	}
	if resp, text := callWith(t, ts, "GET", "/api/v1/me", secret, "", via("198.51.100.1")); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("another client through the trusted proxy: %d %s", resp.StatusCode, text)
	}
	if resp, text := callWith(t, ts, "GET", "/api/v1/me", secret, "", nil); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the trusted proxy itself, naming no client: %d %s", resp.StatusCode, text)
	}

	ticket := ticketForWith(t, ts, secret, "KEQ0000100", via("192.0.2.7"))
	events := "/api/v1/cubes/KEQ0000100/events?ticket=" + ticket
	// callWith sends "Bearer " for no token, which the server takes for a
	// guess and so redeems no ticket: the redeem sends no Authorization.
	redeem := via("198.51.100.1")
	redeem["Authorization"] = ""
	if resp, text := callWith(t, ts, "GET", events, "", "", redeem); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("a ticket taken at an allowed address, redeemed elsewhere: %d %s", resp.StatusCode, text)
	}
}

// Behind trusted proxies a key held to addresses takes the client the
// proxies name only where their headers agree (AP KeyLife v1.3, Block 11,
// D25-A): a proxy that writes X-Real-IP alone and passes the client's own
// X-Forwarded-For on is refused, also with a list naming the proxy and an
// X-Forwarded-For entry that is no address, while clientIP, which the
// lockout and the audit read, is as before; the nginx pair of
// docs/reverse-proxy.md is let in, and so is a chain whose X-Real-IP is a
// trusted hop; an IPv4-mapped peer is read as IPv4; Forwarded alone names
// no client.
func TestKeyFromForwarded(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.TrustedProxies = prefixes(t, "192.0.2.1", "192.0.2.2")
	s := startServer(t, quiet(), withOptions(opts)).s
	client := store.Token{ID: 7, AllowedFrom: prefixes(t, "198.51.100.7")}
	proxy := store.Token{ID: 8, AllowedFrom: prefixes(t, "192.0.2.1")}
	for _, c := range []struct {
		what    string
		tok     store.Token
		peer    string
		headers map[string]string
		ip      string // clientIP, as before
		ok      bool
	}{
		{"X-Real-IP alone, the client's X-Forwarded-For passed on", client, "192.0.2.1:4000",
			map[string]string{"X-Real-IP": "203.0.113.9", "X-Forwarded-For": "198.51.100.7"}, "198.51.100.7", false},
		{"a list naming the proxy, an X-Forwarded-For entry that is no address", proxy, "192.0.2.1:4000",
			map[string]string{"X-Real-IP": "203.0.113.9", "X-Forwarded-For": "not an address"}, "192.0.2.1", false},
		{"the nginx pair, a client's own X-Forwarded-For before it", client, "192.0.2.1:4000",
			map[string]string{"X-Real-IP": "198.51.100.7", "X-Forwarded-For": "203.0.113.5, 198.51.100.7"}, "198.51.100.7", true},
		{"a chain whose X-Real-IP is a trusted hop", client, "192.0.2.1:4000",
			map[string]string{"X-Real-IP": "192.0.2.2", "X-Forwarded-For": "198.51.100.7, 192.0.2.2"}, "198.51.100.7", true},
		{"X-Real-IP alone, no X-Forwarded-For", client, "192.0.2.1:4000",
			map[string]string{"X-Real-IP": "198.51.100.7"}, "198.51.100.7", true},
		{"an IPv4-mapped peer", client, "[::ffff:198.51.100.7]:4000", nil, "198.51.100.7", true},
		{"an IPv4-mapped peer not in the list", proxy, "[::ffff:198.51.100.7]:4000", nil, "198.51.100.7", false},
		{"Forwarded alone through a trusted proxy", client, "192.0.2.1:4000",
			map[string]string{"Forwarded": "for=198.51.100.7"}, "192.0.2.1", false},
		{"Forwarded through a peer that is no trusted proxy", client, "198.51.100.7:4000",
			map[string]string{"Forwarded": "for=198.51.100.7"}, "198.51.100.7", false},
	} {
		r := httptest.NewRequest("GET", "/api/v1/me", nil)
		r.RemoteAddr = c.peer
		for k, v := range c.headers {
			r.Header.Set(k, v)
		}
		if ip := s.clientIP(r); ip != c.ip {
			t.Errorf("%s: clientIP %s, want %s", c.what, ip, c.ip)
		}
		err := s.keyFromRefused(t.Context(), c.tok, s.fromOf(r))
		if c.ok && err != nil || !c.ok && !errors.Is(err, errRefusedKey) {
			t.Errorf("%s: %v, want let in %v", c.what, err, c.ok)
		}
	}
}

// A key held to addresses holds its streams to them too (AP KeyLife v1.3,
// Block 11, D44-A): a stream opened by the header, by a ticket and by the
// deprecated ?token= ends at the keep-alive after its list is narrowed past
// the stream's address, another key's goes on; ?token= of a key held
// elsewhere opens none; and a new secret keeps the key's list.
func TestKeyFromStream(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	r.keepAliveByTest()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	here, hereSecret := heldKey(t, st, anna.ID, "here", "127.0.0.1")
	_, plain := heldKey(t, st, anna.ID, "plain")
	_, awaySecret := heldKey(t, st, anna.ID, "away", "192.0.2.0/24")

	events := "/api/v1/cubes/KEQ0000100/events?token="
	noBearer := map[string]string{"Authorization": ""}
	if resp, text := callWith(t, ts, "GET", events+awaySecret, "", "", noBearer); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("?token= of a key held elsewhere: %d %s", resp.StatusCode, text)
	}
	byHeader := openStream(t, ts, hereSecret)
	byTicket := openTicketStream(t, ts, ticketFor(t, ts, hereSecret, "KEQ0000100"))
	byQuery := openStreamAt(t, ts, "?token="+hereSecret, "", nil)
	stays := openStream(t, ts, plain)
	r.keepAlive("a key held to the peer's address", []eventStream{byHeader, byTicket, byQuery, stays}, nil)
	narrowed := prefixes(t, "192.0.2.1")
	if _, err := st.SetTokenLife(ctx, here.ID, store.TokenLife{AllowedFrom: &narrowed}); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("its list narrowed past the peer", []eventStream{stays}, []eventStream{byHeader, byTicket, byQuery})

	// A new secret keeps the list: refused here, as the old one was.
	path := "/api/v1/users/anna/tokens/" + strconv.FormatInt(here.ID, 10) + "/rekey"
	code, text := callAPI(t, ts, "POST", path, "secret", "")
	var rekeyed struct {
		Token       string   `json:"token"`
		AllowedFrom []string `json:"allowed_from"`
	}
	if json.Unmarshal([]byte(text), &rekeyed); code != 200 || !slices.Equal(rekeyed.AllowedFrom, []string{"192.0.2.1/32"}) {
		t.Fatalf("a new secret: %d %s, want the list kept", code, text)
	}
	if row, _, err := st.Token(ctx, here.ID); err != nil || !slices.Equal(prefixStrings(row.AllowedFrom), []string{"192.0.2.1/32"}) {
		t.Errorf("the key's list after a new secret: %v %v", row.AllowedFrom, err)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", rekeyed.Token, ""); code != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the new secret from outside the list: %d %s", code, text)
	}
}

// -trusted-proxies reads an address with a zone without it, as before
// AP KeyLife v1.3; a key's list refuses one (TestKeyFromAddress).
func TestTrustedProxyZone(t *testing.T) {
	t.Parallel()
	got, err := ParseTrustedProxies("fe80::1%eth0, 192.0.2.1")
	if err != nil || len(got) != 2 || got[0] != netip.MustParsePrefix("fe80::1/128") {
		t.Errorf("a zoned trusted proxy: %v %v", got, err)
	}
	if _, err := parseAllowedFrom([]string{"fe80::1%eth0"}); err == nil {
		t.Error("a zoned address in a key's list read")
	}
}

// An integration's approval with key_from_request holds the key it
// collects to the address its request came from (AP KeyLife v1.3, Block
// 11, D25-A, D44-A): the view says key_from, the key is refused from any
// other; a request whose address is not known is 400.
func TestIntegrationKeyFrom(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	req, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa", InstanceID: haInstance, Remote: "192.0.2.50"}, "ABCDEF")
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+req.UUID+"/approve", "secret", `{"max_caps":["read"],"key_from_request":true}`)
	var v integrationView
	if json.Unmarshal([]byte(text), &v); code != 200 || !slices.Equal(v.KeyFrom, []string{"192.0.2.50/32"}) {
		t.Fatalf("the approval held to the request's address: %d %s", code, text)
	}
	key, _, err := st.CollectIntegrationKey(ctx, req.UUID, "ABCDEF")
	if err != nil {
		t.Fatal(err)
	}
	tok, ok, err := st.TokenByHash(ctx, store.HashToken(key))
	if err != nil || !ok || !slices.Equal(prefixStrings(tok.AllowedFrom), []string{"192.0.2.50/32"}) {
		t.Fatalf("the collected key: %+v %v %v", tok.AllowedFrom, ok, err)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", key, ""); code != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the integration's key from another address: %d %s", code, text)
	}

	unknown, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Elsewhere", InstanceID: "bbbbbbbb0123456789abcdef01234567"}, "GHIJKL")
	if err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+unknown.UUID+"/approve", "secret", `{"key_from_request":true}`); code != 400 {
		t.Errorf("a request whose address is not known: %d %s", code, text)
	}
	if still, ok, err := st.IntegrationByUUID(ctx, unknown.UUID); err != nil || !ok || still.State != store.IntegrationPending {
		t.Errorf("the request whose address is not known, after the refusal: %+v %v %v, want still pending", still.State, ok, err)
	}
	code, text = callAPI(t, ts, "POST", "/api/v1/integrations/"+unknown.UUID+"/approve", "secret", `{}`)
	var plain integrationView
	if json.Unmarshal([]byte(text), &plain); code != 200 || plain.KeyFrom != nil {
		t.Errorf("an approval without key_from_request: %d %s", code, text)
	}

	// An integration's key held to the peer: a ticket taken there; its
	// list narrowed past the peer, it is refused acting for a user, and
	// the ticket opens no stream.
	const near = "cccccccc0123456789abcdef01234567"
	local, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Near", InstanceID: near, Remote: "127.0.0.1"}, "MNPQRS")
	if err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/integrations/"+local.UUID+"/approve", "secret", `{"max_caps":["read"],"key_from_request":true}`); code != 200 {
		t.Fatalf("the approval held to the peer: %d %s", code, text)
	}
	nearKey, _, err := st.CollectIntegrationKey(ctx, local.UUID, "MNPQRS")
	if err != nil {
		t.Fatal(err)
	}
	ticket := ticketFor(t, ts, nearKey, "KEQ0000100")
	nearTok, _, err := st.TokenByHash(ctx, store.HashToken(nearKey))
	if err != nil {
		t.Fatal(err)
	}
	narrowed := prefixes(t, "192.0.2.60")
	if _, err := st.SetTokenLife(ctx, nearTok.ID, store.TokenLife{AllowedFrom: &narrowed}); err != nil {
		t.Fatal(err)
	}
	if resp, text := callWith(t, ts, "GET", "/api/v1/me", nearKey, "", asFrom(haAnna, LevelControl, near)); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the integration's key acting for a user from outside its list: %d %s", resp.StatusCode, text)
	}
	redeem := map[string]string{"Authorization": ""}
	if resp, text := callWith(t, ts, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+ticket, "", "", redeem); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the integration's ticket redeemed from outside its list: %d %s", resp.StatusCode, text)
	}
}
