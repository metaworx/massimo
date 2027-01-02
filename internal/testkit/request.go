// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// headersWait is how long a headers-only request waits for the answer's
// headers, before the scale.
const headersWait = 5 * time.Second

// bodyMode is what a request does with the answer's body.
type bodyMode int

const (
	wholeBody   bodyMode = iota // read to its end, and closed
	headersOnly                 // not read, closed at once
	openBody                    // not read, handed on open
)

// A RequestOption changes what Request or TryRequest sends, or what they
// do with the answer. Options are applied in order: where two set the same
// header or the same switch, the later wins.
type RequestOption func(*requestConfig)

// requestConfig is what the options of one request have set.
type requestConfig struct {
	headers map[string]string
	host    string
	noToken bool
	noEmpty bool
	noType  bool
	mode    bodyMode
	client  *http.Client  // nil: http.DefaultClient
	wait    time.Duration // a headers-only request's wait for the headers, before the scale
}

// WithHeaders sets the headers h on the request after its defaults, and so
// over them: an Authorization or a Content-Type of the test's replaces the
// default one, and {"Authorization": ""} sends the header with no value.
// A Host key is ignored by Go's client, which sends the request's Host
// field (TestRequestHost shows it): the request's host is set with
// WithHost.
func WithHeaders(h map[string]string) RequestOption {
	return func(c *requestConfig) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		maps.Copy(c.headers, h)
	}
}

// WithHost makes the request's Host header host, as the server reads it
// (r.Host), where the URL's own host is the address the request goes to.
// It sets the request's Host field, which net/http documents for client
// requests as optionally overriding the Host header to send. Go's client
// sends that field and ignores a Host key of the headers map, as
// TestRequestHost shows, so this is the way to set it.
func WithHost(host string) RequestOption {
	return func(c *requestConfig) { c.host = host }
}

// WithoutToken sends no Authorization header at all: not the default
// "Bearer " an empty token sends, nor an empty header; the token argument
// is ignored. The default Content-Type stays (WithoutContentType drops it,
// and Raw drops both).
func WithoutToken() RequestOption {
	return func(c *requestConfig) { c.noToken = true }
}

// WithoutEmptyToken sends the token as "Authorization: Bearer <token>"
// only where it is not empty: an empty token sends no Authorization
// header at all, where the default sends the bare word Bearer, which a
// server counts as a wrong key. It is for a helper whose token may be
// empty to mean none. The other settings of the header go over it:
// WithoutToken and Raw send none for any token, and an Authorization of
// WithHeaders goes over every default, this one included.
func WithoutEmptyToken() RequestOption {
	return func(c *requestConfig) { c.noEmpty = true }
}

// WithoutContentType sends no default Content-Type: the request has one
// only where WithHeaders gives it. The token's default stays, so that an
// empty token still sends the bare word Bearer; a helper that sends an
// Authorization only for a token that is not empty adds WithoutEmptyToken.
func WithoutContentType() RequestOption {
	return func(c *requestConfig) { c.noType = true }
}

// Raw is the raw mode, WithoutToken and WithoutContentType together:
// neither default is set, no Authorization (the token argument is
// ignored) and no Content-Type, so that only the headers of WithHeaders
// go, as a browser's fetch from another page sends a plain request.
func Raw() RequestOption {
	return func(c *requestConfig) { c.noToken, c.noType = true, true }
}

// HeadersOnly makes the request return as soon as the answer's headers
// are in, with its body unread and closed, and the text "": for a route
// whose answer does not end, such as an event stream, where only the
// status and the headers are checked. The wait for the headers is 5 s,
// scaled ("The scale"); the request's context is cancelled once the body
// is closed.
func HeadersOnly() RequestOption {
	return func(c *requestConfig) { c.mode = headersOnly }
}

// OpenBody makes the request return as soon as the answer's headers are
// in, with the body unread and open, and the text "": for a stream the
// test reads, such as an event stream it hands to StreamWatch. The body is
// the caller's to close (Request closes it at the test's end where the
// test has not; TryRequest has no test, and its caller must), and closing
// it cancels the request's context. The request has no deadline of its
// own, as a stream may last the whole test.
func OpenBody() RequestOption {
	return func(c *requestConfig) { c.mode = openBody }
}

// WithClient sends the request through c in place of http.DefaultClient:
// to a server that speaks TLS under a certificate authority of its own,
// which the test's client trusts.
func WithClient(c *http.Client) RequestOption {
	return func(r *requestConfig) { r.client = c }
}

// newRequestConfig is the configuration the options give, in order.
func newRequestConfig(opts []RequestOption) *requestConfig {
	c := &requestConfig{wait: headersWait}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Request sends a request to the server at base, the URL of its root as a
// string (httptest.Server's URL, or "http://" and an address), with
// http.DefaultClient (WithClient), and returns the response and the text of its body.
// It is the kit's general request, which a test of any package takes, and
// on which a helper with defaults of its own can be built.
//
// Its defaults are those of internal/server's callWith:
// "Authorization: Bearer " followed by token, always, so that an empty
// token sends the header with the bare word, which a server counts as a
// wrong key and not as none (WithoutToken sends none); "Content-Type:
// application/json"; the headers of WithHeaders set after both and so over
// them; the whole body read and closed, and the response returned with
// its body closed. A request that cannot be sent, an answer whose body
// cannot be read to its end and a stream that sends no headers within 5 s
// (HeadersOnly) fail the test, with the method and the URL in the failure.
//
// The options change the request: WithHeaders, WithHost, WithoutToken,
// WithoutEmptyToken, WithoutContentType and Raw what it sends, WithClient
// what sends it, HeadersOnly
// and OpenBody what is done with the answer's body. It takes a testing.TB,
// and calls only its Helper, Fatalf and Cleanup, so that a recording test
// (FailureOf) takes its failure; it is called from the test's own
// goroutine. TryRequest is its sibling for any other goroutine.
func Request(t testing.TB, base, method, path, token, body string, opts ...RequestOption) (*http.Response, string) {
	t.Helper()
	c := newRequestConfig(opts)
	resp, text, err := c.send(base, method, path, token, body)
	if err != nil {
		t.Fatalf("request %v", err)
	}
	if c.mode == openBody {
		t.Cleanup(func() { resp.Body.Close() })
	}
	return resp, text
}

// TryRequest is Request that returns its error and takes no test: it
// never fails one, and none of its calls is the test's, so that a
// goroutine other than the test's may call it, a probe in a loop or a
// request that races another, and the test judges the error. The error
// names the method and the URL. With an error from the body's read the
// response and the text so far come back too; with any other, neither.
func TryRequest(base, method, path, token, body string, opts ...RequestOption) (*http.Response, string, error) {
	return newRequestConfig(opts).send(base, method, path, token, body)
}

// send is the request of Request and TryRequest, with its error worded
// once: the method and the URL, then what failed.
func (c *requestConfig) send(base, method, path, token, body string) (*http.Response, string, error) {
	target := base + path
	// the client's own error names the request already, in its way
	unwrapped := func(err error) error {
		var ue *url.Error
		if errors.As(err, &ue) {
			return ue.Err
		}
		return err
	}
	named := func(err error) error {
		return fmt.Errorf("%s %s: %w", method, target, unwrapped(err))
	}
	ctx, cancel, wait := c.context()
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		cancel()
		return nil, "", named(err)
	}
	if !c.noToken && !(c.noEmpty && token == "") {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if !c.noType {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	if c.host != "" {
		req.Host = c.host
	}
	client := http.DefaultClient
	if c.client != nil {
		client = c.client
	}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		if c.mode == headersOnly && errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("%s waiting for the answer's headers: %w", TimedOut(wait), unwrapped(err))
		}
		return nil, "", named(err)
	}
	switch c.mode {
	case headersOnly:
		resp.Body.Close()
		cancel()
		return resp, "", nil
	case openBody:
		resp.Body = cancelBody{resp.Body, cancel}
		return resp, "", nil
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, string(b), named(fmt.Errorf("reading the answer's body: %w", err))
	}
	return resp, string(b), nil
}

// context is the context of the request, its cancel function and, for a
// headers-only request, how long it waits for the headers, scaled: none
// for a request that reads its whole answer, which has no deadline of its
// own, and none to cancel.
func (c *requestConfig) context() (context.Context, context.CancelFunc, time.Duration) {
	switch c.mode {
	case headersOnly:
		wait := Scale(c.wait)
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		return ctx, cancel, wait
	case openBody:
		ctx, cancel := context.WithCancel(context.Background())
		return ctx, cancel, 0
	}
	return context.Background(), func() {}, 0
}

// cancelBody is an open body whose close cancels the request's context,
// so that the request holds nothing once it is closed.
type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

// Close closes the body, and then cancels the request's context.
func (b cancelBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}
