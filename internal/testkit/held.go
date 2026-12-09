// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// answerWait is how long Finish waits for the answer, before the scale:
// a handler that writes to the store, on a runner beside other tests.
const answerWait = 10 * time.Second

// A HeldRequest is a request the test has sent to a server in part, its
// head and the start of its body, and keeps from finishing until the test
// says so: for a test of a server that is stopped, restarted or cut off
// while a request is in flight, which the test then finishes (Finish).
//
// The head asks for a 100 Continue (Expect: 100-continue), which Go's
// server answers when the request's handler first reads the body. The
// answer is the sign that the server holds the request, the one the test
// waits for (Held) before it does what the server must meet with the
// request in flight: a sleep after the head is only a guess that the
// runner has run the server's side by then.
//
// The request's moments, every step the helper took and those the test
// marks (Mark), are logged as the test ends.
type HeldRequest struct {
	t    testing.TB
	conn net.Conn
	br   *bufio.Reader
	rest string
	m    *Moments
}

// HoldRequest sends the head of a request to the server at addr, with
// Content-Length of the whole body and Expect: 100-continue, and the
// first n bytes of body, in one write. header holds the request's other
// headers, such as Authorization; it may be nil. The rest of the body
// waits for Finish. It fails the test where the request cannot be sent.
func HoldRequest(t testing.TB, addr, method, path string, header http.Header, body string, n int) *HeldRequest {
	t.Helper()
	h := &HeldRequest{t: t, rest: body[n:], m: NewMoments(t)}
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	t.Cleanup(func() { conn.Close() })
	h.conn, h.br = conn, bufio.NewReader(conn)
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nHost: %s\r\n", method, path, addr)
	header.Write(&b)
	fmt.Fprintf(&b, "Content-Length: %d\r\nExpect: 100-continue\r\n\r\n%s", len(body), body[:n])
	if _, err := io.WriteString(conn, b.String()); err != nil {
		t.Fatalf("send the head of %s %s and %d bytes of its body: %v", method, path, n, err)
	}
	h.Mark(fmt.Sprintf("head and %d of %d body bytes sent", n, len(body)))
	return h
}

// Mark records that the step what came now, among the request's moments.
func (h *HeldRequest) Mark(what string) { h.m.Mark(what) }

// MarkAt is Mark for a step whose time the test did not take itself,
// such as a log record's.
func (h *HeldRequest) MarkAt(what string, at time.Time) { h.m.MarkAt(what, at) }

// Held waits until the server holds the request: until it has answered
// 100 Continue, which it does as the request's handler reads the body, so
// that it waits for the rest of it. It waits Wait, scaled, and fails the
// test where the server answered otherwise, such as with a refusal before
// it read the body, or not at all within that time. The wait is a read,
// so of the options only For takes effect.
func (h *HeldRequest) Held(opts ...Option) {
	h.t.Helper()
	w := newWait(opts)
	h.conn.SetReadDeadline(time.Now().Add(w.d))
	resp, err := http.ReadResponse(h.br, nil)
	if err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			err = fmt.Errorf("%s", TimedOut(w.d))
		}
		h.Mark("not held: " + err.Error())
		h.t.Fatalf("the server did not hold the request, no 100 Continue: %v", err)
	}
	if resp.StatusCode != http.StatusContinue {
		h.Mark("not held: answered " + resp.Status)
		resp.Body.Close()
		h.t.Fatalf("the server answered %s before it read the request's body, where it was to hold the request", resp.Status)
	}
	h.Mark("held by the server (100 Continue)")
}

// Finish sends the rest of the body and reads the answer, which it waits
// for 10 s, scaled. It fails the test where none comes, saying that there
// was none to what (what names the request: "the request in flight at
// the stop"), with the error the read ended in, such as "unexpected EOF"
// where the server closed the connection. It returns the answer, whose
// body the test closes. Of the options only For takes effect, as in Held.
func (h *HeldRequest) Finish(what string, opts ...Option) *http.Response {
	h.t.Helper()
	w := newWait(append([]Option{For(answerWait)}, opts...))
	_, werr := io.WriteString(h.conn, h.rest)
	h.Mark("rest of the body sent")
	h.conn.SetReadDeadline(time.Now().Add(w.d))
	resp, err := http.ReadResponse(h.br, nil)
	if err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			err = fmt.Errorf("%s", TimedOut(w.d))
		}
		if werr != nil {
			err = fmt.Errorf("%w (the rest of the body: %v)", err, werr)
		}
		h.Mark("no answer: " + err.Error())
		h.t.Fatalf("no answer to %s: %v", what, err)
	}
	h.Mark("answer: " + resp.Status)
	return resp
}
