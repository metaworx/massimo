// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// seenRequest is what the observer's server read of a request.
type seenRequest struct {
	Method string
	Path   string // the path and the query, as the request line has them
	Body   string
	Host   string
	Header http.Header // each header the server read; a key is absent where none came
}

// observer is a server that tells what it saw: a request to any path but
// /stream is answered with a seenRequest as JSON, and one to /stream with
// an event stream that opens with the seenRequest as an event, then sends
// what the test puts on next until it is closed, or the client goes. Each
// request's seenRequest is also on seen (the first 16), before the
// answer's headers; a stream's handler's end is on ended.
type observer struct {
	url   string
	seen  chan seenRequest
	next  chan string
	ended chan struct{}
}

// observe starts an observer, which the test's end closes.
func observe(t *testing.T) *observer {
	t.Helper()
	o := &observer{seen: make(chan seenRequest, 16), next: make(chan string), ended: make(chan struct{}, 16)}
	ts := httptest.NewServer(http.HandlerFunc(o.serve))
	t.Cleanup(ts.Close)
	o.url = ts.URL
	return o
}

func (o *observer) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s := seenRequest{Method: r.Method, Path: r.URL.RequestURI(), Body: string(body), Host: r.Host, Header: r.Header}
	select {
	case o.seen <- s:
	default:
	}
	if r.URL.Path != "/stream" {
		w.Header().Set("X-Seen", "yes")
		json.NewEncoder(w).Encode(s)
		return
	}
	defer func() { o.ended <- struct{}{} }()
	w.Header().Set("Content-Type", "text/event-stream")
	j, _ := json.Marshal(s)
	fmt.Fprintf(w, "event: seen\ndata: %s\n\n", j)
	fl := w.(http.Flusher)
	fl.Flush()
	for {
		select {
		case ev, ok := <-o.next:
			if !ok {
				return
			}
			fmt.Fprint(w, ev)
			fl.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// handlerEnded is whether a stream's handler has ended, for Eventually.
func (o *observer) handlerEnded() bool {
	select {
	case <-o.ended:
		return true
	default:
		return false
	}
}

// push sends the stream's handler an event, and fails where it takes none
// within the wait, scaled.
func (o *observer) push(t *testing.T, ev string) {
	t.Helper()
	d := Scale(Wait)
	select {
	case o.next <- ev:
	case <-time.After(d):
		t.Fatalf("the stream's handler took no event to send: %s", TimedOut(d))
	}
}

// Request sends what callWith sends and what the options change, and
// the server sees it so, in one case each: the token and the content
// type by default; an empty token as the header "Bearer", where none is
// no header at all; the test's headers over both defaults, an empty
// Authorization among them; an empty token that sends none where
// WithoutEmptyToken is set, a token that is not empty that still goes,
// and WithoutToken, Raw and the test's own Authorization over it; no
// content type alone, with the token's default kept, an empty token's
// included; the raw mode with neither; the later of two WithHeaders over
// the earlier. A case that is exact also has the set of headers the
// server read, but Go's own, as the case says. The answer's status,
// headers and text come back, the body closed.
func TestRequest(t *testing.T) {
	t.Parallel()
	jsonType, plainType := []string{"application/json"}, []string{"text/plain;charset=UTF-8"}
	hdr := func(kv ...string) map[string]string {
		m := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	// the headers Go's client adds to every request, which no case asks for
	goOwn := []string{"User-Agent", "Accept-Encoding", "Content-Length"}
	for _, c := range []struct {
		name  string
		token string
		opts  []RequestOption
		want  map[string][]string // what the server read of each header; nil: none came
		exact bool                // the server read these headers, those with a value in want, and no others but Go's own
	}{
		{"a token and the json content type", "k", nil,
			map[string][]string{"Authorization": {"Bearer k"}, "Content-Type": jsonType}, true},
		// the header's value is "Bearer " and the wire drops the blank: the
		// server reads the bare word, as it does of callWith's
		{"an empty token sends Bearer", "", nil,
			map[string][]string{"Authorization": {"Bearer"}, "Content-Type": jsonType}, true},
		{"no token sends no Authorization, and keeps the content type", "k", []RequestOption{WithoutToken()},
			map[string][]string{"Authorization": nil, "Content-Type": jsonType}, true},
		{"an empty token sends no Authorization where WithoutEmptyToken is set", "", []RequestOption{WithoutEmptyToken()},
			map[string][]string{"Authorization": nil, "Content-Type": jsonType}, true},
		{"a token that is not empty is sent where WithoutEmptyToken is set", "k", []RequestOption{WithoutEmptyToken()},
			map[string][]string{"Authorization": {"Bearer k"}, "Content-Type": jsonType}, true},
		{"an Authorization of the test's goes over WithoutEmptyToken", "", []RequestOption{WithoutEmptyToken(), WithHeaders(hdr("Authorization", "x"))},
			map[string][]string{"Authorization": {"x"}, "Content-Type": jsonType}, true},
		{"WithoutToken wins over WithoutEmptyToken for a token that is not empty", "k", []RequestOption{WithoutEmptyToken(), WithoutToken()},
			map[string][]string{"Authorization": nil, "Content-Type": jsonType}, true},
		{"Raw wins over WithoutEmptyToken", "k", []RequestOption{WithoutEmptyToken(), Raw()},
			map[string][]string{"Authorization": nil, "Content-Type": nil}, true},
		{"no content type keeps the token's header", "k", []RequestOption{WithoutContentType()},
			map[string][]string{"Authorization": {"Bearer k"}, "Content-Type": nil}, true},
		{"no content type still sends Bearer for an empty token", "", []RequestOption{WithoutContentType()},
			map[string][]string{"Authorization": {"Bearer"}, "Content-Type": nil}, true},
		{"no content type and no token send neither", "k", []RequestOption{WithoutContentType(), WithoutToken()},
			map[string][]string{"Authorization": nil, "Content-Type": nil}, true},
		{"the test's headers over the defaults", "k", []RequestOption{WithHeaders(hdr("Authorization", "Bearer other", "Content-Type", "text/plain;charset=UTF-8", "X-Test", "1"))},
			map[string][]string{"Authorization": {"Bearer other"}, "Content-Type": plainType, "X-Test": {"1"}}, true},
		{"an empty Authorization header is sent with no value", "k", []RequestOption{WithHeaders(hdr("Authorization", ""))},
			map[string][]string{"Authorization": {""}, "Content-Type": jsonType}, true},
		{"a header of the test's over no token", "k", []RequestOption{WithoutToken(), WithHeaders(hdr("Authorization", "Bearer own"))},
			map[string][]string{"Authorization": {"Bearer own"}, "Content-Type": jsonType}, true},
		{"a content type of the test's over no content type", "k", []RequestOption{WithoutContentType(), WithHeaders(hdr("Content-Type", "text/plain;charset=UTF-8"))},
			map[string][]string{"Authorization": {"Bearer k"}, "Content-Type": plainType}, true},
		{"raw sends neither default", "k", []RequestOption{Raw()},
			map[string][]string{"Authorization": nil, "Content-Type": nil}, true},
		{"raw sends the test's headers and nothing else", "k", []RequestOption{Raw(), WithHeaders(hdr("Content-Type", "text/plain;charset=UTF-8", "X-Test", "1"))},
			map[string][]string{"Authorization": nil, "Content-Type": plainType, "X-Test": {"1"}}, true},
		{"the later of two sets of headers wins", "k", []RequestOption{WithHeaders(hdr("X-Test", "1", "X-Other", "a")), WithHeaders(hdr("X-Test", "2"))},
			map[string][]string{"X-Test": {"2"}, "X-Other": {"a"}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			o := observe(t)
			resp, text := Request(t, o.url, "POST", "/api/v1/x?q=1", c.token, `{"a":1}`, c.opts...)
			if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Seen") != "yes" {
				t.Fatalf("answered %s with %v", resp.Status, resp.Header)
			}
			got := DecodeJSON[seenRequest](t, text)
			if got.Method != "POST" || got.Path != "/api/v1/x?q=1" || got.Body != `{"a":1}` {
				t.Errorf("the server read %s %s with %q", got.Method, got.Path, got.Body)
			}
			for k, want := range c.want {
				have, ok := got.Header[k]
				if (want == nil && ok) || (want != nil && !slices.Equal(have, want)) {
					t.Errorf("%s: the server read %q, want %q (none: %v)", k, have, want, want == nil)
				}
			}
			if c.exact {
				var read, want []string
				for k := range got.Header {
					if !slices.Contains(goOwn, k) {
						read = append(read, k)
					}
				}
				for k, v := range c.want {
					if v != nil {
						want = append(want, k)
					}
				}
				slices.Sort(read)
				slices.Sort(want)
				if !slices.Equal(read, want) {
					t.Errorf("the server read the headers %q, want exactly %q besides Go's own", read, want)
				}
			}
		})
	}
}

// The raw mode is WithoutToken and WithoutContentType together, whatever
// their order: the server reads the same headers of the three.
func TestRequestRawIsNoTokenAndNoContentType(t *testing.T) {
	t.Parallel()
	own := WithHeaders(map[string]string{"X-Test": "1"})
	var reads []http.Header
	for _, opts := range [][]RequestOption{
		{Raw(), own},
		{WithoutToken(), WithoutContentType(), own},
		{WithoutContentType(), WithoutToken(), own},
	} {
		_, text := Request(t, observe(t).url, "POST", "/x", "k", "b", opts...)
		reads = append(reads, DecodeJSON[seenRequest](t, text).Header)
	}
	if _, ok := reads[0]["X-Test"]; !ok {
		t.Fatalf("the raw mode sent no header of the test's: %v", reads[0])
	}
	for i, h := range reads[1:] {
		if !maps.EqualFunc(reads[0], h, slices.Equal) {
			t.Errorf("without the token and the content type, the order %d: the server read %v, as raw's %v", i+1, h, reads[0])
		}
	}
}

// WithClient sends through the client given: a server under a certificate
// of its own is reached through its client, and not without it.
func TestRequestWithClient(t *testing.T) {
	t.Parallel()
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "own") }))
	t.Cleanup(ts.Close)
	if _, text := Request(t, ts.URL, "GET", "/", "k", "", WithClient(ts.Client())); text != "own" {
		t.Fatalf("through the server's client: %q", text)
	}
	if _, _, err := TryRequest(ts.URL, "GET", "/", "k", ""); err == nil {
		t.Fatal("the default client took a certificate it does not know")
	}
}

// The Host override reaches the server as the request's host, and a Host
// key of the headers does not: Go's client sends the request's Host field,
// which net/http documents as "for client requests, Host optionally
// overrides the Host header to send", and leaves a key of the headers map
// out. Set with both, the override is what the server sees. The pull
// request's CI runs this on every platform.
func TestRequestHost(t *testing.T) {
	t.Parallel()
	o := observe(t)
	own := strings.TrimPrefix(o.url, "http://")
	const named = "kitchen.example.org:8443"
	ignored := WithHeaders(map[string]string{"Host": "ignored.example"})
	for _, c := range []struct {
		name string
		opts []RequestOption
		want string
	}{
		{"the address the request goes to, by default", nil, own},
		{"a Host key of the headers alone changes nothing", []RequestOption{ignored}, own},
		{"the override", []RequestOption{WithHost(named)}, named},
		{"the override beside a Host key of the headers", []RequestOption{ignored, WithHost(named)}, named},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, text := Request(t, o.url, "GET", "/", "k", "", c.opts...)
			if got := DecodeJSON[seenRequest](t, text).Host; got != c.want {
				t.Errorf("the server read the host %q, want %q", got, c.want)
			}
		})
	}
}

// A headers-only request returns with the status and the headers of an
// event stream that has not ended, its body unread and closed, and what it
// sent is the defaults': the call did not wait for the stream's end,
// which nothing here brings, and the connection is closed behind it, so
// that the stream's handler ends.
func TestRequestHeadersOnly(t *testing.T) {
	t.Parallel()
	o := observe(t)
	resp, text := Request(t, o.url, "GET", "/stream", "k", "", HeadersOnly())
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Errorf("answered %s with %v", resp.Status, resp.Header)
	}
	if text != "" {
		t.Errorf("the text %q of an unread body", text)
	}
	if _, err := resp.Body.Read(make([]byte, 1)); err == nil {
		t.Error("the body is open: a read of it succeeded")
	}
	if s := <-o.seen; !slices.Equal(s.Header["Authorization"], []string{"Bearer k"}) || !slices.Equal(s.Header["Content-Type"], []string{"application/json"}) {
		t.Errorf("the server read the headers %v", s.Header)
	}
	Eventually(t, "the stream's handler to end, its connection closed", o.handlerEnded)
}

// A headers-only request whose headers do not come in time fails with the
// wait named, and the context's deadline stays in the error chain, for
// errors.Is. The test takes the path that Request and TryRequest take, with
// a wait of its own on the request's configuration in place of the 5 s
// that HeadersOnly sets, so that it waits for nothing: a server that holds
// the answer, and a wait of 20 ms, scaled.
func TestRequestHeadersOnlyTimeout(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(ts.Close)
	t.Cleanup(func() { close(release) }) // before the server's close, which waits for the handler
	c := newRequestConfig([]RequestOption{HeadersOnly()})
	c.wait = 20 * time.Millisecond
	resp, text, err := c.send(ts.URL, "GET", "/hold", "k", "")
	if resp != nil || text != "" {
		t.Errorf("an answer %v, %q to a request whose headers did not come", resp, text)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the error %v does not wrap context.DeadlineExceeded", err)
	}
	want := "GET " + ts.URL + "/hold: " + TimedOut(Scale(c.wait)) + " waiting for the answer's headers: context deadline exceeded"
	if err == nil || err.Error() != want {
		t.Errorf("the error %v, want %q", err, want)
	}
}

// An open-body request hands the stream on open, its text "", and its
// context outlives the call: the test reads the stream through
// StreamWatch, as the helpers that open one do, the first event is the
// request as the server saw it, and an event sent after the call returned
// arrives.
func TestRequestOpenBody(t *testing.T) {
	t.Parallel()
	o := observe(t)
	resp, text := Request(t, o.url, "GET", "/stream", "k", "", OpenBody(), WithHeaders(map[string]string{"Last-Event-ID": "7"}))
	if resp.StatusCode != http.StatusOK || text != "" {
		t.Fatalf("answered %s with the text %q", resp.Status, text)
	}
	w := StreamWatch(t, resp.Body)
	first, _ := w.Await(t, 0, "the request's own event", Kind("seen"))
	got := DecodeJSON[seenRequest](t, first.Data)
	if !slices.Equal(got.Header["Authorization"], []string{"Bearer k"}) || !slices.Equal(got.Header["Last-Event-Id"], []string{"7"}) {
		t.Errorf("the server read the headers %v", got.Header)
	}
	m := w.Mark()
	o.push(t, "event: later\ndata: 2\n\n")
	w.Await(t, m, "an event after the call returned", Kind("later", "2"))
}

// A stream a test opens with OpenBody and never closes is closed at the
// test's end, and the stream's handler ends: the response does not leak.
func TestRequestOpenBodyClosedAtTheEnd(t *testing.T) {
	t.Parallel()
	o := observe(t)
	t.Run("opens a stream and leaves it", func(t *testing.T) {
		resp, _ := Request(t, o.url, "GET", "/stream", "", "", OpenBody())
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("answered %s", resp.Status)
		}
	})
	Eventually(t, "the handler of the stream the subtest left to end", o.handlerEnded)
}

// A request that cannot be sent, and an answer whose body breaks off,
// fail the test through a recording testing.TB, which Request takes, with
// the request's method and URL in the failure; TryRequest returns the same
// error, and the response and the text so far with a body's.
func TestRequestFailures(t *testing.T) {
	t.Parallel()
	dead := "http://" + RefusedAddr(t)
	f := FailureOf(t, func(tb testing.TB) { Request(tb, dead, "PUT", "/api/v1/x", "k", "{}") })
	if want := "request PUT " + dead + "/api/v1/x: "; !strings.HasPrefix(f, want) {
		t.Errorf("failed %q, want it to begin %q", f, want)
	}

	cut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10")
		io.WriteString(w, "abc")
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler) // the answer's body ends before its length
	}))
	t.Cleanup(cut.Close)
	f = FailureOf(t, func(tb testing.TB) { Request(tb, cut.URL, "GET", "/cut", "k", "") })
	if want := "request GET " + cut.URL + "/cut: reading the answer's body: "; !strings.HasPrefix(f, want) {
		t.Errorf("a body that breaks off failed %q, want it to begin %q", f, want)
	}
	resp, text, err := TryRequest(cut.URL, "GET", "/cut", "k", "")
	if err == nil || resp == nil || resp.StatusCode != http.StatusOK || text != "abc" {
		t.Errorf("a body that breaks off: %v, %v, %q; want the response, %q and an error", resp, err, text, "abc")
	}
}

// TryRequest takes no test, so that a goroutine of the test's may call
// it: it returns the answer's text, and for a request that cannot be sent
// the error, with the method and the URL, and no response; the calls of
// several goroutines at once (under -race too) each return their own.
// It cannot fail a test, having none to fail: the proof of that is its
// signature, which the compiler holds, and the error it returns.
func TestTryRequest(t *testing.T) {
	t.Parallel()
	o := observe(t)
	resp, text, err := TryRequest(o.url, "POST", "/x", "k", "b", WithHeaders(map[string]string{"X-Test": "1"}))
	if got := DecodeJSON[seenRequest](t, text); err != nil || resp.StatusCode != http.StatusOK || got.Body != "b" || got.Header.Get("X-Test") != "1" {
		t.Errorf("the answer: %v, %v, %+v", resp, err, got)
	}

	dead := "http://" + RefusedAddr(t)
	deadResp, _, deadErr := TryRequest(dead, "GET", "/x", "k", "")
	if deadResp != nil || deadErr == nil || !strings.HasPrefix(deadErr.Error(), "GET "+dead+"/x: ") {
		t.Errorf("a request that cannot be sent: %v, %v", deadResp, deadErr)
	}
	if _, _, err := TryRequest(o.url, "BAD METHOD", "/x", "k", ""); err == nil || !strings.Contains(err.Error(), "BAD METHOD "+o.url+"/x: ") {
		t.Errorf("a request that cannot be made: %v", err)
	}

	var wg sync.WaitGroup
	errs, texts := make([]error, 8), make([]string, 8)
	for i := range errs {
		wg.Go(func() {
			base := o.url
			if i%2 == 1 {
				base = dead
			}
			_, texts[i], errs[i] = TryRequest(base, "GET", fmt.Sprintf("/g%d", i), "k", "")
		})
	}
	wg.Wait()
	for i := range errs {
		if toDead := i%2 == 1; toDead != (errs[i] != nil) {
			t.Errorf("goroutine %d, to the dead address %v: the error %v, the text %q", i, toDead, errs[i], texts[i])
		} else if !toDead && DecodeJSON[seenRequest](t, texts[i]).Path != fmt.Sprintf("/g%d", i) {
			t.Errorf("goroutine %d read the text %q", i, texts[i])
		}
	}
}
