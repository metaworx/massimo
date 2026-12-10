// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// httpServer runs an HTTP server whose handler is h, and returns its
// address.
func httpServer(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return strings.TrimPrefix(ts.URL, "http://")
}

// A held request is held once the handler reads the body, which Go's
// server tells with its 100 Continue, and it is answered once the rest of
// the body is sent: the handler has the whole body, the method, the path
// and the headers given.
func TestHeldRequest(t *testing.T) {
	reading, done := make(chan struct{}), make(chan struct{})
	addr := httpServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		one := make([]byte, 1)
		io.ReadFull(r.Body, one) // the first read, which Go answers 100 Continue to
		close(reading)
		rest, err := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%s %s|%s|%s%s|%v", r.Method, r.URL.Path, r.Header.Get("Authorization"), one, rest, err)
	})
	req := HoldRequest(t, addr, http.MethodPut, "/api/v1/x", http.Header{"Authorization": {"Bearer k"}}, `{"a": "bcd"}`, 8)
	req.Held()
	// Go's server sends the 100 Continue before the handler's read returns.
	Eventually(t, "the handler to read the body", func() bool {
		select {
		case <-reading:
			return true
		default:
			return false
		}
	})
	select {
	case <-done:
		t.Fatal("the handler finished before the rest of the body was sent")
	default:
	}
	resp := req.Finish("the request")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("answered %s", resp.Status)
	}
	got, _ := io.ReadAll(resp.Body)
	if want := `PUT /api/v1/x|Bearer k|{"a": "bcd"}|<nil>`; string(got) != want {
		t.Fatalf("the handler saw %q, want %q", got, want)
	}
	for _, step := range []string{"head and 8 of 12 body bytes sent", "held by the server (100 Continue)", "rest of the body sent", "answer: 200 OK"} {
		if !strings.Contains(req.m.String(), step) {
			t.Errorf("no moment %q in\n%s", step, req.m)
		}
	}
}

// A server that answers before it reads the body does not hold the
// request, and one that says nothing does not within the wait: Held
// fails, saying which.
func TestHeldRequestNotHeld(t *testing.T) {
	refuse := httpServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no key", http.StatusUnauthorized)
	})
	f := FailureOf(t, func(tb testing.TB) { HoldRequest(tb, refuse, http.MethodPut, "/x", nil, "abcdef", 3).Held() })
	if want := "the server answered 401 Unauthorized before it read the request's body"; !strings.HasPrefix(f, want) {
		t.Errorf("failed %q, want it to begin %q", f, want)
	}

	release := make(chan struct{})
	silent := httpServer(t, func(w http.ResponseWriter, r *http.Request) { <-release })
	t.Cleanup(func() { close(release) }) // before the server's Close, which waits for the handler
	f = FailureOf(t, func(tb testing.TB) {
		HoldRequest(tb, silent, http.MethodPut, "/x", nil, "abcdef", 3).Held(For(20 * time.Millisecond))
	})
	if want := "the server did not hold the request, no 100 Continue: timed out after "; !strings.HasPrefix(f, want) {
		t.Errorf("failed %q, want it to begin %q", f, want)
	}
}

// A server that drops the connection once it holds the request leaves
// the test no answer: Finish fails with the read's error, as "unexpected
// EOF" where a stop ends the process, and the moments say so.
func TestHeldRequestNoAnswer(t *testing.T) {
	addr := httpServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.ReadFull(r.Body, make([]byte, 1))
		panic(http.ErrAbortHandler) // closes the connection without an answer
	})
	var moments *Moments
	f := FailureOf(t, func(tb testing.TB) {
		req := HoldRequest(tb, addr, http.MethodPut, "/x", nil, "abcdef", 3)
		moments = req.m
		req.Held()
		req.Finish("the request in flight at the stop")
	})
	if want := "no answer to the request in flight at the stop: "; !strings.HasPrefix(f, want) || !strings.Contains(f, "EOF") {
		t.Errorf("failed %q, want it to begin %q and name an EOF", f, want)
	}
	if !strings.Contains(moments.String(), "no answer: ") {
		t.Errorf("no moment for the missing answer in\n%s", moments)
	}
}
