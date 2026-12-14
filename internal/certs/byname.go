// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The certificate by the name a caller asks for (AP ServerTrust v1.1,
// Block 5, D7-A): the names of a public certificate (the owner's files,
// or Let's Encrypt's) get that one; every other name, an address, and a
// hello without a name get the box's own. What one connection showed is
// recorded on it (Record), for HSTS and /healthz.

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"slices"
	"strings"
	"sync"
	"time"
)

// Named is a public certificate's source, which knows the names it is
// for.
type Named interface {
	Source
	// Covers reports whether name, a server name a hello asks for, is one
	// of the certificate's.
	Covers(name string) bool
}

// ByName is the certificate the server's port presents: the public
// source's for its names, the box's own for everything else.
type ByName struct {
	box    Source
	public Named // nil where there is none
}

// NewByName chooses between box, the box's own certificate, and public,
// which is nil where the server has no public certificate.
func NewByName(box Source, public Named) *ByName { return &ByName{box: box, public: public} }

// Box is the source of the box's own certificate.
func (b *ByName) Box() Source { return b.box }

// Public is the source of the public certificate, nil where there is none.
func (b *ByName) Public() Named { return b.public }

// pick is the source that answers a hello for name, and whether it is
// the public one. An address is never a public name: a certificate for an
// address is the box's to give.
func (b *ByName) pick(name string) (Source, bool) {
	if b.public != nil && name != "" && net.ParseIP(name) == nil && b.public.Covers(name) {
		return b.public, true
	}
	return b.box, false
}

// GetCertificate is tls.Config.GetCertificate.
func (b *ByName) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	src, _ := b.pick(hello.ServerName)
	return src.GetCertificate(hello)
}

// NextProtos are the public source's own protocols, the ACME
// challenge's.
func (b *ByName) NextProtos() []string {
	if p, ok := b.public.(interface{ NextProtos() []string }); ok {
		return p.NextProtos()
	}
	return nil
}

// Status describes the public certificate, where there is one, else the
// box's own: the one certificate the server's status pages name.
func (b *ByName) Status() Status {
	if b.public != nil {
		return b.public.Status()
	}
	return b.box.Status()
}

// Names are the names of both certificates, each once.
func (b *ByName) Names() []string {
	names := slices.Clone(b.box.Status().Names)
	if b.public != nil {
		names = append(names, Missing(names, b.public.Status().Names)...)
	}
	return names
}

// Statements are the hand-over statements of the box's certificate.
func (b *ByName) Statements() []Statement {
	if s, ok := b.box.(interface{ Statements() []Statement }); ok {
		return s.Statements()
	}
	return nil
}

// Check runs the check of each source that has one.
func (b *ByName) Check(now time.Time) {
	if c, ok := b.box.(Checker); ok {
		c.Check(now)
	}
	if c, ok := b.public.(Checker); ok {
		c.Check(now)
	}
}

// Shown is the certificate one connection showed.
type Shown struct {
	// Public says it is the public certificate, not the box's own.
	Public bool `json:"public"`
	// Status describes the certificate shown.
	Status Status `json:"status"`
}

// Live is what a connection showed, with the warning its source has now.
func (b *ByName) Live(s Shown) Status {
	src := b.box
	if s.Public && b.public != nil {
		src = b.public
	}
	st := s.Status
	st.Warning = src.Status().Warning
	return st
}

// Record holds what one connection showed; the handshake writes it, and
// the requests on the connection read it.
type Record struct {
	mu    sync.Mutex
	shown *Shown
}

// Set records the certificate shown.
func (r *Record) Set(s Shown) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shown = &s
}

// Get is the certificate shown, false before the handshake.
func (r *Record) Get() (Shown, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.shown == nil {
		return Shown{}, false
	}
	return *r.shown, true
}

type recordKey struct{}

// WithRecord is ctx with the record of its connection.
func WithRecord(ctx context.Context, r *Record) context.Context {
	return context.WithValue(ctx, recordKey{}, r)
}

// ShownFrom is the certificate the connection of a request's context
// showed; false for a plain connection.
func ShownFrom(ctx context.Context) (Shown, bool) {
	r, ok := ctx.Value(recordKey{}).(*Record)
	if !ok {
		return Shown{}, false
	}
	return r.Get()
}

// shownMark opens the entry of a session ticket that keeps what was
// shown.
var shownMark = []byte("massimo/shown\x00")

// ConnConfig is base for one connection, whose certificate rec records.
// A resumed session asks for no certificate, so its ticket carries what
// was shown when it was made, and is taken only for a name that is shown
// the same kind of certificate: a session never crosses from the box's
// certificate to the public one, or back.
func (b *ByName) ConnConfig(base *tls.Config, rec *Record) *tls.Config {
	cfg := base.Clone()
	cfg.GetCertificate = func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		src, public := b.pick(hello.ServerName)
		cert, err := src.GetCertificate(hello)
		if err != nil {
			return nil, err
		}
		st := src.Status()
		if leaf, derr := Describe(st.Source, cert); derr == nil {
			st.Names, st.NotAfter, st.Fingerprint, st.SelfSigned = leaf.Names, leaf.NotAfter, leaf.Fingerprint, leaf.SelfSigned
		}
		rec.Set(Shown{Public: public, Status: st})
		return cert, nil
	}
	cfg.WrapSession = func(cs tls.ConnectionState, ss *tls.SessionState) ([]byte, error) {
		if s, ok := rec.Get(); ok {
			j, err := json.Marshal(s)
			if err != nil {
				return nil, err
			}
			ss.Extra = append(ss.Extra, append(slices.Clone(shownMark), j...))
		}
		return base.EncryptTicket(cs, ss)
	}
	cfg.UnwrapSession = func(identity []byte, cs tls.ConnectionState) (*tls.SessionState, error) {
		ss, err := base.DecryptTicket(identity, cs)
		if err != nil || ss == nil {
			return nil, err
		}
		s, ok := shownIn(ss.Extra)
		if _, public := b.pick(cs.ServerName); !ok || public != s.Public {
			return nil, nil // a full handshake, which shows the certificate anew
		}
		// The ticket the resumed connection gets is made from the record,
		// so the entry is not appended a second time to the old one.
		ss.Extra = slices.DeleteFunc(ss.Extra, func(e []byte) bool { return bytes.HasPrefix(e, shownMark) })
		rec.Set(s)
		return ss, nil
	}
	return cfg
}

// shownIn reads what a session ticket keeps of the certificate shown.
func shownIn(extra [][]byte) (Shown, bool) {
	for _, e := range extra {
		if j, ok := bytes.CutPrefix(e, shownMark); ok {
			var s Shown
			if json.Unmarshal(j, &s) == nil {
				return s, true
			}
		}
	}
	return Shown{}, false
}

// coversName reports whether name is one of names, a wildcard covering
// one label, as a certificate's does.
func coversName(names []string, name string) bool {
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	return slices.ContainsFunc(names, func(n string) bool {
		n = strings.TrimSuffix(strings.ToLower(n), ".")
		if rest, ok := strings.CutPrefix(n, "*."); ok {
			label, under, dot := strings.Cut(name, ".")
			return dot && label != "" && under == rest
		}
		return n == name
	})
}
