// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The certificate by the name a caller asks for (AP ServerTrust v1.1,
// Block 5, D7-A): the names of a public certificate (the owner's files,
// or Let's Encrypt's) get that one once it is loaded; every other name,
// an address, and a hello without a name get the box's own, which also
// answers a name of its own list while the public one has no certificate
// for it yet. What one connection showed is recorded on it (Record), for
// HSTS and /healthz.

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

	"golang.org/x/crypto/acme"
)

// Supplied says which names a public certificate is for.
type Supplied interface {
	// Has reports whether name is one of the names it is for, loaded or
	// not: a certificate's own, or those one is asked for.
	Has(name string) bool
	// Covers reports whether the certificate loaded now is for name, so
	// that the box's certificate does not list it.
	Covers(name string) bool
}

// Named is a public certificate's source, which knows the names it is
// for.
type Named interface {
	Source
	Supplied
	// OnChange has f called after a certificate is loaded or changed; f
	// must neither block nor call the source.
	OnChange(f func())
}

// orderer is a source that gets a certificate when a handshake asks for
// one, as ACME's does: Order asks for name's beside the handshake, which
// another certificate answers.
type orderer interface{ Order(name string) }

// ByName is the certificate the server's port presents: the public
// source's for its names, the box's own for everything else.
type ByName struct {
	box    Source
	public Named // nil where there is none
	// One goroutine at a time checks the box's certificate after changes
	// of the public one (checking), and one more check at most waits for it
	// (due). None starts once stopped; busy counts that goroutine and the
	// checks of the box's certificate that Check and CheckAddresses make,
	// which Stop waits for.
	mu                     sync.Mutex
	checking, due, stopped bool
	busy                   sync.WaitGroup
}

// NewByName chooses between box, the box's own certificate, and public,
// which is nil where the server has no public certificate. A change of
// the public one has the box's checked, which leaves it the names that
// one now covers, or takes them back.
func NewByName(box Source, public Named) *ByName {
	b := &ByName{box: box, public: public}
	if public != nil {
		public.OnChange(b.follow)
	}
	return b
}

// follow checks the box's certificate beside the handshake that found the
// public one changed. Changes found while a check runs are answered by one
// more.
func (b *ByName) follow() {
	c, ok := b.box.(Checker)
	if !ok {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stopped {
		return
	}
	b.due = true
	if b.checking {
		return
	}
	b.checking = true
	b.busy.Add(1)
	go func() {
		defer b.busy.Done()
		for b.takeDue() {
			c.Check(time.Now())
		}
	}()
}

// takeDue says whether a check is due, and takes it; where none is, or
// after Stop, the goroutine that asks ends.
func (b *ByName) takeDue() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	due := b.due && !b.stopped
	b.due, b.checking = false, due
	return due
}

// Box is the source of the box's own certificate.
func (b *ByName) Box() Source { return b.box }

// Public is the source of the public certificate, nil where there is none.
func (b *ByName) Public() Named { return b.public }

// pick is the source that answers a hello for name, and whether it is
// the public one. An address is never a public name: a certificate for an
// address is the box's to give. A name of the public certificate that has
// none loaded yet is the box's where its certificate lists it, and the
// public source's otherwise.
func (b *ByName) pick(name string) (Source, bool) {
	switch {
	case b.public == nil || name == "" || net.ParseIP(name) != nil:
	case b.public.Covers(name):
		return b.public, true
	case b.public.Has(name) && !coversName(b.box.Status().Names, name):
		return b.public, true
	}
	return b.box, false
}

// choose is pick for a handshake. The challenge of TLS-ALPN-01 for a name
// the public certificate is for is always the public source's to answer;
// for any other name the hello is as any other, so that a caller cannot
// have the public source work on names of its own choosing. Where the box answers for a name the
// public certificate is for, that one is ordered beside the handshake.
func (b *ByName) choose(hello *tls.ClientHelloInfo) (Source, bool) {
	if len(hello.SupportedProtos) == 1 && hello.SupportedProtos[0] == acme.ALPNProto && slices.Contains(b.NextProtos(), acme.ALPNProto) &&
		b.public.Has(hello.ServerName) {
		return b.public, true
	}
	name := hello.ServerName
	src, public := b.pick(name)
	if o, ok := b.public.(orderer); ok && !public && name != "" && net.ParseIP(name) == nil && b.public.Has(name) {
		o.Order(name)
	}
	return src, public
}

// GetCertificate is tls.Config.GetCertificate.
func (b *ByName) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	src, _ := b.choose(hello)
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

// Names are the server's names, each once: those of both certificates,
// and the box's names that its certificate leaves to the public one, which
// may list them by a wildcard alone.
func (b *ByName) Names() []string {
	names := slices.Clone(b.box.Status().Names)
	if h, ok := b.box.(interface{ Held() []string }); ok {
		names = append(names, Missing(names, h.Held())...)
	}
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

// CheckBox runs the check of the box's certificate alone, none after
// Stop: for a change of its files that is to show at once, without
// waiting on the public certificate's source.
func (b *ByName) CheckBox(now time.Time) {
	if c, ok := b.box.(Checker); ok && b.begin() {
		c.Check(now)
		b.busy.Done()
	}
}

// addressChecker is a box certificate's source that is made again for the
// addresses its host gets (Box).
type addressChecker interface {
	RenewsForAddresses() bool
	CheckAddresses(now time.Time)
}

// CheckAddresses makes the box's certificate again where it lacks an
// address of its host that it is renewed for, none after Stop, which waits
// for one under way.
func (b *ByName) CheckAddresses(now time.Time) {
	if c, ok := b.box.(addressChecker); ok && b.begin() {
		c.CheckAddresses(now)
		b.busy.Done()
	}
}

// Check runs the check of each source that has one, none after Stop.
func (b *ByName) Check(now time.Time) {
	b.CheckBox(now)
	if c, ok := b.public.(Checker); ok && !b.isStopped() {
		c.Check(now)
	}
}

// begin counts a check of the box's certificate that Stop is to wait for;
// false after Stop, when none may start.
func (b *ByName) begin() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stopped {
		return false
	}
	b.busy.Add(1)
	return true
}

func (b *ByName) isStopped() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stopped
}

// Stop ends the checks, for a server that stops: none starts after it,
// and the channel it returns closes once those of the box's certificate
// under way have ended, which write into the data directory. It does not
// wait for the public certificate's, an order of which goes to a
// certificate authority over the network.
func (b *ByName) Stop() <-chan struct{} {
	b.mu.Lock()
	b.stopped = true
	b.mu.Unlock()
	done := make(chan struct{})
	go func() {
		b.busy.Wait()
		close(done)
	}()
	return done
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
// the same kind of certificate, a session never crossing from the box's
// certificate to the public one, or back, and only while that very
// certificate is the one a full handshake would show: what is recorded of
// a connection, and signed for it (Proof), is never a certificate that
// was replaced.
func (b *ByName) ConnConfig(base *tls.Config, rec *Record) *tls.Config {
	cfg := base.Clone()
	// The hello, which UnwrapSession is not given: it says which
	// certificate a full handshake would show this caller.
	var hello *tls.ClientHelloInfo
	cfg.GetConfigForClient = func(h *tls.ClientHelloInfo) (*tls.Config, error) {
		hello = h
		return nil, nil // this configuration
	}
	cfg.GetCertificate = func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		src, public := b.choose(hello)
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
		if src, public := b.pick(cs.ServerName); !ok || public != s.Public || !serves(src, hello, s.Status.Fingerprint) {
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

// serves reports whether the certificate src answers hello with is the
// one of the fingerprint.
func serves(src Source, hello *tls.ClientHelloInfo, fingerprint string) bool {
	if hello == nil {
		return false
	}
	cert, err := src.GetCertificate(hello)
	return err == nil && len(cert.Certificate) > 0 && Fingerprint(cert.Certificate[0]) == fingerprint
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
