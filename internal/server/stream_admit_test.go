// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// openStream opens a Cube's event stream with the token, "" for none,
// and returns the watch of what it sends, which ends with the stream.
func openStream(t *testing.T, ts *httptest.Server, token string) *testkit.Watch[testkit.Event] {
	t.Helper()
	return openStreamWith(t, ts, token, nil)
}

// openStreamWith is openStream with the headers given, such as an
// integration's X-MassimoHA-On-Behalf-Of (as, onbehalf_test.go).
func openStreamWith(t *testing.T, ts *httptest.Server, token string, headers map[string]string) *testkit.Watch[testkit.Event] {
	t.Helper()
	return openStreamAt(t, ts, "", token, headers)
}

// openTicketStream opens the stream with a ticket (ticketFor), without a
// token or a header, as the page does.
func openTicketStream(t *testing.T, ts *httptest.Server, ticket string) *testkit.Watch[testkit.Event] {
	t.Helper()
	return openStreamAt(t, ts, "?ticket="+ticket, "", nil)
}

// lateTicket redeems a ticket for KEQ0000100's stream that the test took
// before what it did since, and fails unless the stream refuses it with
// 401. The tickets' clock stands (rig.tickets), so the refusal is for
// what the test did, never for the ticket's age, however long the run
// took; a stream the ticket opened all the same is closed at its headers.
func (r *rig) lateTicket(ticket, what string) {
	r.t.Helper()
	if resp := send(r.t, "GET", r.ts.URL+"/api/v1/cubes/KEQ0000100/events?ticket="+ticket, ""); resp.StatusCode != 401 {
		r.t.Errorf("%s: %d, want 401", what, resp.StatusCode)
	}
}

// openStreamAt is openStreamWith with the query given, "" for none.
func openStreamAt(t *testing.T, ts *httptest.Server, query, token string, headers map[string]string) *testkit.Watch[testkit.Event] {
	t.Helper()
	return openCubeStream(t, ts, "KEQ0000100", query, token, headers)
}

// openCubeStream is openStreamAt of the Cube of the serial sn
// (openEventStream).
func openCubeStream(t *testing.T, ts *httptest.Server, sn, query, token string, headers map[string]string) *testkit.Watch[testkit.Event] {
	t.Helper()
	return openEventStream(t, ts, "/api/v1/cubes/"+sn+"/events"+query, token, headers)
}

// openEventStream opens the event stream of path, its query included. It
// sends through testkit.Request, with the body left open for the watch, the
// token's header only where token is not "" and no content type.
func openEventStream(t *testing.T, ts *httptest.Server, path, token string, headers map[string]string) *testkit.Watch[testkit.Event] {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.OpenBody(), testkit.WithHeaders(headers), testkit.WithoutEmptyToken()}
	resp, _ := testkit.Request(t, ts.URL, "GET", path, token, "", opts...)
	if resp.StatusCode != 200 {
		resp.Body.Close()
		t.Fatalf("stream: %d", resp.StatusCode)
	}
	return testkit.StreamWatch(t, resp.Body)
}

// isKeepAlive matches the stream's keep-alive comment.
func isKeepAlive(e testkit.Event) bool { return e.Kind == "" && e.Comment == "keep-alive" }

// eventStream is the watch of an event stream the test opened
// (openStream), as keepAlive takes it.
type eventStream = *testkit.Watch[testkit.Event]

// keepAliveByTest makes the event streams opened from now on ask
// whether their caller is still let in only when the test has them ask
// (keepAlive): their own keep-alive an hour, so that no check of theirs
// runs between the test's steps.
func (r *rig) keepAliveByTest() { r.s.streamKeepAlive.Store(int64(time.Hour)) }

// keepAlive has every event stream of the server ask at once whether its
// caller is still let in, as each does at its keep-alive
// (Server.streamNudge), and waits for each stream given to answer: a
// keep-alive from each of stays, whose caller is let in, and the end of
// each of ends, whose caller is not, ended by the server, not cut, with
// no keep-alive. Each answer is waited for from the call, after what the
// test changed, so that one from before says nothing; every stream the
// test holds open is given, so that none still answers an earlier call.
// A stream's own keep-alive asks the same, every 30 ms in the tests
// before (AP SteadyTests, Block 31): five streams' checks then kept the
// store's one connection busy, and on a loaded runner their keep-alives
// came seconds apart. what names the moment in a failure.
func (r *rig) keepAlive(what string, stays, ends []eventStream) {
	r.t.Helper()
	marks := make(map[eventStream]testkit.Cursor, len(stays)+len(ends))
	for _, w := range append(slices.Clone(stays), ends...) {
		marks[w] = w.Mark()
	}
	r.s.streamNudge.nudge()
	for i, w := range stays {
		w.Await(r.t, marks[w], fmt.Sprintf("the keep-alive of stream %d of those that stay, %s", i+1, what), isKeepAlive)
	}
	for i, w := range ends {
		testkit.Eventually(r.t, fmt.Sprintf("the end of stream %d of those that end, %s", i+1, what), w.Ended)
		if w.Err() != nil {
			r.t.Fatalf("stream %d of those that end, %s, was cut, not ended: %v", i+1, what, w.Err())
		}
		w.HasNot(r.t, marks[w], fmt.Sprintf("a keep-alive of stream %d of those that end, %s", i+1, what), isKeepAlive)
	}
}

// An event stream asks at each keep-alive whether its caller would be
// let in now: one opened on an open server ends once a user exists, one
// opened with a key ends once the key is revoked, one opened with a
// key's session once the key is past its end, and one whose caller is
// still allowed goes on.
func TestStreamEndsWhenItsCallerIsNotLetIn(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	ts, s := r.ts, r.s
	r.keepAliveByTest()
	st := s.opts.Store
	open := openStream(t, ts, "")
	r.keepAlive("on the open server", []eventStream{open}, nil)
	if _, err := st.AddUser(t.Context(), store.User{Name: "owner1", Role: store.RoleOwner}, "placeholder-pass", 0); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("at the open server's first user", nil, []eventStream{open})

	viewer := userToken(t, st, "viewer1", store.RoleViewer)
	operator := userToken(t, st, "operator1", store.RoleOperator)
	stays := openStream(t, ts, operator)
	revoked := openStream(t, ts, viewer)
	toks, err := st.Tokens(t.Context(), mustUser(t, st, "viewer1").ID)
	if err != nil || len(toks) != 1 {
		t.Fatalf("the viewer's tokens: %v %v", toks, err)
	}
	if _, err := st.RevokeToken(t.Context(), toks[0].ID); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("after the revocation: a caller still allowed, a revoked key", []eventStream{stays}, []eventStream{revoked})

	// One opened with a session made from a key ends once the key is past
	// its end (AP KeyLife, Block 2).
	key := userToken(t, st, "viewer2", store.RoleViewer)
	code, text := callAPI(t, ts, "POST", "/api/v1/login/key", key, "")
	var made struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(text), &made); err != nil || code != 200 || made.Token == "" {
		t.Fatalf("a session from the key: %d %s %v", code, text, err)
	}
	ofKey := openStream(t, ts, made.Token)
	r.keepAlive("before the key's end: a caller still allowed, the key's session", []eventStream{stays, ofKey}, nil)
	keyID := int64(0)
	toks, err = st.Tokens(t.Context(), mustUser(t, st, "viewer2").ID)
	for _, tk := range toks {
		if tk.Kind == store.TokenAPI {
			keyID = tk.ID
		}
	}
	if err != nil || keyID == 0 {
		t.Fatalf("the key of viewer2: %+v %v", toks, err)
	}
	endToken(t, st, keyID)
	r.keepAlive("at the key's end: a caller still allowed, the key's session", []eventStream{stays}, []eventStream{ofKey})
}

// A stream opened with a key's old secret ends at the key's new secret
// (AP KeyLife, Block 5), as at a revoke, though the key keeps its id: one
// opened by the Bearer header and one opened with a ticket taken with the
// old secret; a ticket taken with it and redeemed after the new secret
// opens none, 401 counted toward no lockout, as the redemption asks the
// caller again (stillAdmitted, AP LinkedRemoval). A stream of another key
// goes on, and the new secret opens one.
func TestStreamEndsAtANewSecret(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	ts, s := r.ts, r.s
	r.keepAliveByTest()
	st := s.opts.Store
	old := userToken(t, st, "viewer1", store.RoleViewer)
	other := userToken(t, st, "viewer2", store.RoleViewer)
	key, ok, err := st.TokenByHash(t.Context(), store.HashToken(old))
	if err != nil || !ok {
		t.Fatalf("the key: %v %v", ok, err)
	}
	byBearer := openStream(t, ts, old)
	byTicket := openTicketStream(t, ts, ticketFor(t, ts, old, "KEQ0000100"))
	later := ticketFor(t, ts, old, "KEQ0000100")
	stays := openStream(t, ts, other)
	r.keepAlive("before the new secret: by the header, by a ticket, another key's", []eventStream{byBearer, byTicket, stays}, nil)
	_, secret, err := st.RekeyToken(t.Context(), key.ID, true, false)
	if err != nil {
		t.Fatal(err)
	}
	// the streams of the old secret end, by the header and by a ticket
	r.keepAlive("after the new secret", []eventStream{stays}, []eventStream{byBearer, byTicket})
	r.lateTicket(later, "a ticket taken with the old secret, redeemed after the new one")
	if keys, err := st.Lockout(DefaultAuthFailures, DefaultAuthWindow, DefaultAuthLockout).Keys(t.Context()); err != nil || len(keys) != 0 {
		t.Errorf("the late ticket counted toward a lockout: %v %v", keys, err)
	}
	r.keepAlive("another key's stream, and one opened with the new secret", []eventStream{stays, openStream(t, ts, secret)}, nil)
}

func mustUser(t *testing.T, st *store.Store, name string) store.User {
	t.Helper()
	u, ok, err := st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u
}

// Without a store, a stream opened with the one token ends once the
// settings file gives the server another (SetToken).
func TestLegacyStreamEndsWithItsToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(Options{Token: "secret"}))
	ts, s := r.ts, r.s
	r.keepAliveByTest()
	evs := openStream(t, ts, "secret")
	r.keepAlive("with the token", []eventStream{evs}, nil)
	if err := s.SetToken(t.Context(), "placeholder-token-2"); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("at a new token", nil, []eventStream{evs})
}
