// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

// The server's port speaks TLS and plain HTTP (AP ServerTrust v1.1,
// Block 5, D7-A, D8-B): the first byte of a connection tells which. TLS
// is handed to net/http as a *tls.Conn, so that r.TLS and HTTP/2 are its
// own, with the certificate by the name asked (certs.ByName); plain HTTP
// is served as it comes, and who gets an answer there is the server's to
// say (server.Options.PlainHTTP). The listener of MASSIMO_TLS_HTTP and
// the connections to the Cubes are not this port's.

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
)

// tlsRecord is the first byte of a TLS connection: the content type of a
// handshake record. No HTTP method starts with it.
const tlsRecord = 0x16

// firstByteWait is how long a connection has to send its first byte
// before it is closed, and headerWait how long it then has for its TLS
// handshake, and each request for its header. Neither bounds a request's
// body or its answer, so an event stream stays open.
const (
	firstByteWait = time.Minute
	headerWait    = time.Minute
)

// portListener accepts on a listener and hands each connection on as TLS
// or as plain, by its first byte. The byte is read beside Accept, so that
// a connection that sends nothing holds up no other.
type portListener struct {
	net.Listener
	src *certs.ByName
	// config is the server's tls.Config, read at each connection: once
	// Serve runs, it holds what net/http added for HTTP/2.
	config func() *tls.Config
	wait   time.Duration

	accepted chan acceptedConn
	done     chan struct{}
	start    sync.Once
	stop     sync.Once
	mu       sync.Mutex
	pending  map[net.Conn]struct{} // still waiting for their first byte
}

type acceptedConn struct {
	conn net.Conn
	err  error
}

// newPortListener is ln as the server's port, whose certificate src
// chooses.
func newPortListener(ln net.Listener, src *certs.ByName, config func() *tls.Config) *portListener {
	return &portListener{Listener: ln, src: src, config: config, wait: firstByteWait,
		accepted: make(chan acceptedConn), done: make(chan struct{}), pending: map[net.Conn]struct{}{}}
}

// Accept is the next connection that has sent its first byte.
func (l *portListener) Accept() (net.Conn, error) {
	l.start.Do(func() { go l.acceptLoop() })
	select {
	case a := <-l.accepted:
		return a.conn, a.err
	case <-l.done:
		return nil, net.ErrClosed
	}
}

// Close closes the listener and the connections still waiting.
func (l *portListener) Close() error {
	var err error
	l.stop.Do(func() {
		close(l.done)
		err = l.Listener.Close()
		l.mu.Lock()
		defer l.mu.Unlock()
		for c := range l.pending {
			c.Close()
		}
	})
	return err
}

// acceptLoop takes connections off the listener until it is closed; its
// errors go to Accept, whose caller waits out the temporary ones.
func (l *portListener) acceptLoop() {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			select {
			case l.accepted <- acceptedConn{err: err}:
			case <-l.done:
				return
			}
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		if !l.keep(c) {
			c.Close()
			return
		}
		go l.tell(c)
	}
}

// keep notes a connection that is waiting; false once the listener is
// closed.
func (l *portListener) keep(c net.Conn) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	select {
	case <-l.done:
		return false
	default:
	}
	l.pending[c] = struct{}{}
	return true
}

// tell reads a connection's first byte and hands it on as what it is.
func (l *portListener) tell(c net.Conn) {
	var b [1]byte
	err := c.SetReadDeadline(time.Now().Add(l.wait))
	if err == nil {
		_, err = io.ReadFull(c, b[:])
	}
	if err == nil {
		err = c.SetReadDeadline(time.Time{})
	}
	l.mu.Lock()
	delete(l.pending, c)
	l.mu.Unlock()
	if err != nil {
		c.Close()
		return
	}
	pc := &peekedConn{Conn: c, first: []byte{b[0]}}
	var conn net.Conn = pc
	if b[0] == tlsRecord {
		pc.record = &certs.Record{}
		conn = tls.Server(pc, l.src.ConnConfig(l.config(), pc.record))
	}
	select {
	case l.accepted <- acceptedConn{conn: conn}:
	case <-l.done:
		c.Close()
	}
}

// peekedConn is a connection whose first byte was read and is given
// again.
type peekedConn struct {
	net.Conn
	first  []byte
	record *certs.Record // of a TLS connection
}

// Read gives the byte read before, then the connection's.
func (c *peekedConn) Read(p []byte) (int, error) {
	if len(c.first) > 0 && len(p) > 0 {
		n := copy(p, c.first)
		c.first = c.first[n:]
		return n, nil
	}
	return c.Conn.Read(p)
}

// CloseWrite ends the sending side where the connection can, which
// net/http does before it closes one.
func (c *peekedConn) CloseWrite() error {
	if w, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return w.CloseWrite()
	}
	return errors.ErrUnsupported
}

// connContext puts a TLS connection's record of its certificate into the
// context of its requests (http.Server.ConnContext).
func connContext(ctx context.Context, c net.Conn) context.Context {
	if tc, ok := c.(*tls.Conn); ok {
		if pc, ok := tc.NetConn().(*peekedConn); ok {
			return certs.WithRecord(ctx, pc.record)
		}
	}
	return ctx
}

// portServer is the http.Server of the server's port and its listener on
// ln, for handler with the certificates of src.
func portServer(ln net.Listener, src *certs.ByName, handler http.Handler) (*http.Server, net.Listener) {
	hs := &http.Server{Handler: handler, TLSConfig: certs.Config(src), ConnContext: connContext, ReadHeaderTimeout: headerWait}
	return hs, newPortListener(ln, src, func() *tls.Config { return hs.TLSConfig })
}
