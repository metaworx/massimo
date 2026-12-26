// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Discovery of Cubes on the LAN. serve holds the discovery port for its
// proxies' answers, and the Cubes answer to that port, so a run goes
// through the proxy responder's socket, or through a socket of its own
// when serve answers no discovery. The answers of serve's own proxies
// come back as well and are left out: an answer from one of this host's
// addresses with one of serve's serials. A Cube that is not configured
// is listed as found while it answers: from its first answer to the end
// of the first complete run it does not answer. cubeFound and cubeGone
// are the one place each where a Cube becomes found and gone. One
// configured by serial only follows the address it answers from. A call
// of the API gets a run begun after it; the discovery loop shares a run
// going. A lost Cube is searched for at the loss and while it lasts
// (searchLost), since it may have taken another address.

import (
	"cmp"
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/netif"
	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/sharedport"
	"go.metaworx.ch/massimo/internal/store"
)

// Defaults of discovery.
const (
	// DefaultDiscoveryWait is how long a run waits for answers.
	DefaultDiscoveryWait = 3 * time.Second
	// addressRetry is how often discovery runs while a Cube configured by
	// serial has no address yet, or a Cube searchLost takes is lost; the
	// default of Options.AddressRetry.
	addressRetry = time.Minute
)

// foundHost is a massimo server announced on the LAN (announce.Found),
// as a found entry names it.
type foundHost struct {
	Name string `json:"name"` // the instance name, its host's
	URL  string `json:"url"`  // where its API and page are, the announcement's url
}

// foundState is where a found Cube stands with discovery, in memory
// only.
type foundState int

const (
	// foundLoaded is a Cube read from the store at the start that this
	// process has not heard yet: not listed, and not announced when it
	// answers, since it was found before.
	foundLoaded foundState = iota
	// foundPresent is a Cube that answered the latest complete run, or
	// the run going.
	foundPresent
	// foundGone is a Cube that did not answer the latest complete run:
	// not listed, and announced again when it answers.
	foundGone
)

// foundCube is a Cube that answered discovery.
type foundCube struct {
	Serial    string `json:"serial"`
	Address   string `json:"address"` // the IP it answered from
	MAC       string `json:"mac,omitempty"`
	RFAddress string `json:"rf_address"`
	Firmware  string `json:"firmware"`
	// DHCP says whether the Cube takes its address by DHCP, from its
	// answer to c in this process's latest discovery that had one; nil
	// until then. It is kept in memory only, not in the store.
	DHCP *bool `json:"dhcp,omitempty"`
	// Gateway, Netmask and DNS are the addresses the Cube uses, from its
	// answer to N in this process's latest discovery that had one; kept
	// in memory only, as DHCP.
	Gateway string   `json:"gateway,omitempty"`
	Netmask string   `json:"netmask,omitempty"`
	DNS     []string `json:"dns,omitempty"`
	// Proxies are the other addresses that answered for the Cube's
	// serial in the latest run, massimo proxies (docs/proxy.md); in
	// memory only.
	Proxies []string `json:"proxies,omitempty"`
	// Kind is what the entry's own answer came from (ownOf): a Cube, a
	// massimo proxy, or unknown; a copy takes an unknown one at an
	// announced server's address for a proxy (describeFound).
	Kind cubelan.Kind `json:"kind"`
	// Serves is, on a proxy's copy, the serial of the Cube with its radio
	// address, served here or found; "" where none is known.
	Serves string `json:"serves,omitempty"`
	// Host is, on a copy, the massimo server that serves the entry: the
	// one at a proxy's address, or, for a Cube, the one a proxy of it
	// runs on; from the servers announced at the latest run, nil where
	// none matched.
	Host *foundHost `json:"host,omitempty"`
	// Configured says whether the server serves the Cube when the copy
	// is handed out. It is set on the copies only, never kept on the
	// entry, since a Cube is added and removed without discovery
	// hearing it: a flag kept from the last answer, or from the store at
	// the start, listed a removed Cube as configured.
	Configured bool `json:"configured"`
	// OtherNetwork says, on the copies as Configured, that a Cube's
	// address lies in none of this host's networks (hostnets.go
	// otherNetwork): a Cube without a DHCP lease, on 192.168.0.222, or
	// with a static address of another network. Never on a proxy.
	OtherNetwork bool `json:"other_network,omitempty"`
	// Removed are, on the copies of a Cube that is not configured, the
	// removed rows of its serial in the store, newest first: what adding
	// it can restore (D11-A); absent where there are none.
	Removed []removedCube `json:"removed,omitempty"`
	// Backups counts, on the copies GET /api/v1/cubes lists, the backups
	// the store keeps of the serial's row, which its routes still reach
	// while no runtime serves it (backups_api.go); absent elsewhere, as
	// in the answer of a discovery.
	Backups  *int      `json:"backups,omitempty"`
	FoundAt  time.Time `json:"found_at"`
	LastSeen time.Time `json:"last_seen"`
	// state is the entry's: kept on the map's entry, and in a copy only
	// as it was when copied.
	state foundState
	// elsewhere is the host of a Cube with a fixed address that the
	// latest run's answers for it did not come from, the Cube's own or a
	// proxy's there, "" where they did or the Cube follows discovery;
	// elsewhereFound is the address the Cube answered from instead, and
	// elsewhereSince when the run that first found it so was
	// (noteElsewhere). In memory only, as state.
	elsewhere, elsewhereFound string
	elsewhereSince            time.Time
}

// removedCube is a removed row of a found Cube's serial, as the found
// entry lists it: POST /api/v1/cubes restores it by its uuid.
type removedCube struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	RemovedAt time.Time `json:"removed_at"`
}

// removedOf lists the removed rows of a serial, newest first; none
// without a store, or where it cannot be read.
func (s *Server) removedOf(serial string) []removedCube {
	if s.opts.Store == nil {
		return nil
	}
	rows, err := s.opts.Store.RemovedCubes(context.Background(), serial)
	if err != nil {
		s.log.Warn("store: removed cubes not read", "serial", serial, "error", err)
		return nil
	}
	var out []removedCube
	for _, r := range rows {
		out = append(out, removedCube{UUID: r.UUID, Name: r.Name, RemovedAt: r.RemovedAt})
	}
	return out
}

// discoveryRun is one run of discovery; callers that come while it
// runs share its result.
type discoveryRun struct {
	done  chan struct{}
	ranAt time.Time
	found []foundCube
	err   error
}

// errNoDiscoverySocket is the error of a run without the discovery port.
var errNoDiscoverySocket = errors.New("the discovery port is in use by another program")

// discoveryNetwork is the network of serve's discovery sockets: "udp",
// dual-stack on the wildcard address. Windows and Linux give a unicast
// datagram on a shared port to an IPv4 socket on it before a dual-stack
// one, whichever was bound first (Linux: with SO_REUSEPORT, which
// sharedport sets), so another program's IPv4 socket on the discovery
// port, such as the original software's while it searches, gets the
// Cubes' answers, and serve gets them whenever it is alone. An IPv4
// address, as -discover-listen gives, opens IPv4, and so does a host
// without IPv6.
const discoveryNetwork = "udp"

// discoveryAddr is the local address of a discovery socket of its own.
func (s *Server) discoveryAddr() string {
	if s.opts.DiscoveryAddr != "" {
		return s.opts.DiscoveryAddr
	}
	return ":" + strconv.Itoa(cubelan.DiscoveryPort)
}

// discoveryTargets are where a request goes.
func (s *Server) discoveryTargets() []*net.UDPAddr {
	if len(s.opts.DiscoveryTargets) == 0 {
		return cubelan.DiscoveryTargets()
	}
	var out []*net.UDPAddr
	for _, t := range s.opts.DiscoveryTargets {
		if a, err := net.ResolveUDPAddr("udp4", t); err == nil {
			out = append(out, a)
		}
	}
	return out
}

// runtimes returns every configured Cube once.
func (s *Server) runtimes() []*runtime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*runtime
	seen := map[*runtime]bool{}
	for _, key := range s.order {
		if rt := s.cubes[key]; !seen[rt] {
			seen[rt] = true
			out = append(out, rt)
		}
	}
	return out
}

// configured returns the runtime of a serial, or nil.
func (s *Server) configured(serial string) *runtime {
	for _, rt := range s.runtimes() {
		if strings.EqualFold(rt.cubeSerial(), serial) || strings.EqualFold(rt.config().Serial, serial) {
			return rt
		}
	}
	return nil
}

// ownAnswer reports whether an answer is one of this server's proxies':
// from one of this host's addresses with a configured Cube's serial, or,
// from any address, with a serial of its own that one of its proxies
// answers with (proxySerial). An answer a Cube gave (cubelan.KindCube: N
// or c answered, eQ-3's MAC, the bootloader) is none, from wherever it
// came: a proxy answers the identify request alone, and a fake Cube on
// this host, served, is still heard. A configured Cube's serial from
// elsewhere is left in: the Cube itself, or another server's proxy of
// it, which the Cube may follow.
func (s *Server) ownAnswer(d cubelan.Discovered, local map[string]bool) bool {
	if d.Kind == cubelan.KindCube {
		return false
	}
	if s.configured(d.Serial) != nil {
		return local[d.IP.String()]
	}
	return s.proxySerial(d.Serial)
}

// proxySerial reports whether one of this server's proxies answers
// discovery with serial: a proxy running now, whenever it started (a Cube
// added or changed through the API has one serve did not start with), or
// a configured Cube's proxy, which may be starting again.
func (s *Server) proxySerial(serial string) bool {
	if serial == "" {
		return false
	}
	s.proxyMu.Lock()
	for _, pr := range s.proxies {
		if strings.EqualFold(pr.pl.DiscoverySerial, serial) {
			s.proxyMu.Unlock()
			return true
		}
	}
	s.proxyMu.Unlock()
	for _, rt := range s.runtimes() {
		if strings.EqualFold(rt.config().ProxySerial, serial) {
			return true
		}
	}
	return false
}

// localIPs are this host's addresses.
func localIPs() map[string]bool {
	out := map[string]bool{}
	addrs, _ := netif.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			out[n.IP.String()] = true
		}
	}
	return out
}

// discover runs one discovery and records what it found. A caller that
// comes while a run is going waits for it and gets its result: the
// discovery loop, whose runs need not begin after it asks.
func (s *Server) discover(ctx context.Context) (*discoveryRun, error) {
	s.discMu.Lock()
	run := s.discRun
	if run == nil {
		run = s.startRun(nil)
	}
	s.discMu.Unlock()
	return waitRun(ctx, run)
}

// discoverAfter is discover for a caller that wants a run begun after
// its call, the API's: a run going sent its requests before the call,
// and does not hear a Cube plugged in or moved just before it. While a
// run is going it waits for the run after it, which starts as that one
// ends and which every such caller that came meanwhile shares.
func (s *Server) discoverAfter(ctx context.Context) (*discoveryRun, error) {
	s.discMu.Lock()
	var run *discoveryRun
	switch {
	case s.discRun == nil:
		run = s.startRun(nil)
	case s.discNext != nil:
		run = s.discNext
	default:
		run = &discoveryRun{done: make(chan struct{})}
		s.discNext = run
	}
	s.discMu.Unlock()
	return waitRun(ctx, run)
}

// startRun starts run as the run going, a new one where it is nil, and
// returns it; its end starts the run waiting after it (discNext). discMu
// is held.
func (s *Server) startRun(run *discoveryRun) *discoveryRun {
	if run == nil {
		run = &discoveryRun{done: make(chan struct{})}
	}
	run.ranAt = time.Now()
	s.discRun = run
	s.mu.RLock()
	runCtx := s.ctx
	s.mu.RUnlock()
	if runCtx == nil {
		runCtx = context.Background()
	}
	go func() {
		// Not tied to a caller's request: others may be waiting.
		run.found, run.err = s.discoverOnce(runCtx)
		s.discMu.Lock()
		s.discRun = nil
		if next := s.discNext; next != nil {
			s.discNext = nil
			s.startRun(next)
		}
		s.discMu.Unlock()
		close(run.done)
	}()
	return run
}

// waitRun waits for run to end, or for ctx.
func waitRun(ctx context.Context, run *discoveryRun) (*discoveryRun, error) {
	select {
	case <-run.done:
		return run, run.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// discoverOnce is one run.
func (s *Server) discoverOnce(ctx context.Context) ([]foundCube, error) {
	wait := s.opts.DiscoveryWait
	if wait <= 0 {
		wait = DefaultDiscoveryWait
	}
	s.mu.RLock()
	r := s.responder
	s.mu.RUnlock()
	if r == nil {
		// serve answers no discovery: a socket of its own for this run, on
		// the discovery port if it is free, since the Cubes answer to it;
		// shared and dual-stack, as the responder's is (ensureResponder).
		pc, err := sharedport.ListenPacket(discoveryNetwork, s.discoveryAddr())
		if err != nil {
			// The Cubes answer to this port only; another one finds none.
			s.log.Warn("discovery port in use, no discovery", "port", cubelan.DiscoveryPort, "error", err)
			return nil, errNoDiscoverySocket
		}
		rctx, cancel := context.WithCancel(ctx)
		defer cancel()
		r = proxy.NewResponder(s.partLog("proxy", nil))
		go r.Serve(rctx, pc)
	}
	browsed := s.browseServers(ctx, wait)
	answers, err := r.Discover(ctx, cubelan.SearchOptions{Targets: s.discoveryTargets(), Wait: wait, LateWait: s.opts.discoveryLate, MAC: s.opts.LookupMAC})
	<-browsed
	// Another program on this host searched meanwhile and got the Cubes'
	// answers from then on: the run lists what it heard, and settles
	// nothing, as one cut short does.
	shared := errors.Is(err, proxy.ErrSearchShared)
	if shared {
		s.log.Info("discovery run cut short: another program on this host searched for Cubes meanwhile")
		err = nil
	}
	if err != nil && len(answers) == 0 {
		return nil, err
	}
	local := localIPs()
	now := time.Now()
	// A serial can come from several addresses, the Cube's own and a
	// proxy's: the run's answers are taken per serial, in the order the
	// serials came.
	groups := map[string][]cubelan.Discovered{}
	var serials []string
	for _, d := range answers {
		if s.ownAnswer(d, local) {
			continue
		}
		serial := strings.ToUpper(strings.TrimSpace(d.Serial))
		if _, ok := groups[serial]; !ok {
			serials = append(serials, serial)
		}
		groups[serial] = append(groups[serial], d)
	}
	var out []foundCube
	answered := map[string]bool{}
	for _, serial := range serials {
		f := s.noteSerial(ctx, groups[serial], now)
		answered[f.Serial] = true
		out = append(out, f)
	}
	if err == nil && !shared {
		// A complete run: who did not answer it is gone. One cut short
		// cannot tell a Cube gone from one not heard yet.
		s.settle(answered)
	}
	return out, nil
}

// browseServers asks for the massimo servers announced on the LAN while
// a run waits for the Cubes' answers, as long, and keeps them for
// describeFound; the channel closes when it is done. Without
// Options.BrowseServers it asks nothing, and the servers stay none; a
// failed look keeps the last.
func (s *Server) browseServers(ctx context.Context, wait time.Duration) <-chan struct{} {
	done := make(chan struct{})
	if s.opts.BrowseServers == nil {
		close(done)
		return done
	}
	var unicast []net.IP
	if len(s.opts.DiscoveryTargets) > 0 {
		for _, t := range s.discoveryTargets() {
			unicast = append(unicast, t.IP)
		}
	}
	go func() {
		defer close(done)
		found, err := s.opts.BrowseServers(ctx, wait, unicast...)
		if err != nil {
			s.log.Debug("discovery: servers not looked for", "error", err)
			return
		}
		s.foundMu.Lock()
		s.servers = found
		s.foundMu.Unlock()
	}()
	return done
}

// describeFound completes copies of found entries for the API: an
// unknown entry at an announced server's address is a proxy, as massimo
// discover marks it; a proxy names the Cube with its radio address
// (Serves); a proxy names the server at its address, and a Cube the
// server one of its proxies runs on (Host); a Cube says whether its
// address lies outside this host's networks (OtherNetwork), and one that
// is not configured lists the removed rows of its serial (Removed). It
// runs without foundMu held.
func (s *Server) describeFound(list []foundCube) {
	if len(list) == 0 {
		return
	}
	cubeAt := map[string]string{} // radio address → the Cube's serial
	for _, rt := range s.runtimes() {
		if h := rt.client.Snapshot().Hello(); h != nil {
			cubeAt[h.RFAddress.String()] = rt.cubeSerial()
		}
	}
	s.foundMu.Lock()
	servers := s.servers
	var present []foundCube
	for _, f := range s.found {
		if f.state == foundPresent {
			present = append(present, *f)
		}
	}
	s.foundMu.Unlock()
	hostAt := func(addr string) *foundHost {
		ip := net.ParseIP(addr)
		if ip == nil {
			return nil
		}
		for _, srv := range servers {
			if srv.Has(ip) {
				return serverHost(srv)
			}
		}
		return nil
	}
	kindOf := func(f foundCube) cubelan.Kind {
		if f.Kind != cubelan.KindCube && f.Kind != cubelan.KindProxy && hostAt(f.Address) != nil {
			return cubelan.KindProxy
		}
		return f.Kind
	}
	// The server serving each radio address: a proxy's at its own
	// address, or at another address answering with a Cube's serial.
	proxyHost := map[string]*foundHost{}
	for _, f := range present {
		if kindOf(f) == cubelan.KindCube {
			cubeAt[f.RFAddress] = cmp.Or(cubeAt[f.RFAddress], f.Serial)
		} else if h := hostAt(f.Address); h != nil && proxyHost[f.RFAddress] == nil {
			proxyHost[f.RFAddress] = h
		}
		for _, a := range f.Proxies {
			if h := hostAt(a); h != nil && proxyHost[f.RFAddress] == nil {
				proxyHost[f.RFAddress] = h
			}
		}
	}
	nets := s.hostNetworks()
	for i := range list {
		f := &list[i]
		f.Kind = kindOf(*f)
		f.Serves, f.Host, f.Removed = "", nil, nil
		f.OtherNetwork = f.Kind != cubelan.KindProxy && otherNetwork(nets, f.Address)
		if f.Kind == cubelan.KindProxy {
			f.Serves = cubeAt[f.RFAddress]
			f.Host = hostAt(f.Address)
			continue
		}
		f.Host = proxyHost[f.RFAddress]
		if !f.Configured {
			f.Removed = s.removedOf(f.Serial)
		}
	}
}

// serverHost is how a found entry names an announced server: its
// instance name, else its host's first label, and the url its
// announcement gives, else its own address.
func serverHost(srv announce.Found) *foundHost {
	name := srv.Name
	if name == "" {
		name, _, _ = strings.Cut(srv.Host, ".")
	}
	url := srv.TXT["url"]
	if url == "" {
		scheme := "http"
		if srv.TLS {
			scheme = "https"
		}
		url = scheme + "://" + srv.Address()
	}
	return &foundHost{Name: name, URL: url}
}

// note records one answer, as noteSerial does a run's answers of one
// serial.
func (s *Server) note(ctx context.Context, d cubelan.Discovered, now time.Time) foundCube {
	return s.noteSerial(ctx, []cubelan.Discovered{d}, now)
}

// noteSerial records a run's answers of one serial, in the order they
// came: a Cube new to the server, or back after a run it did not answer,
// is found (cubeFound); the entry and the store's row take the Cube's own
// answer (ownOf); a configured Cube follows its address when it was
// configured by serial only, at most one move a run (followAddress). A
// found Cube at a new address is the change of f.Address here.
func (s *Server) noteSerial(ctx context.Context, answers []cubelan.Discovered, now time.Time) foundCube {
	d := ownOf(answers)
	serial := strings.ToUpper(strings.TrimSpace(d.Serial))
	rt := s.configured(serial)
	s.foundMu.Lock()
	f, known := s.found[serial]
	if !known {
		f = &foundCube{Serial: serial, FoundAt: now}
		s.found[serial] = f
	}
	arrived := !known || f.state == foundGone
	f.state = foundPresent
	f.Address, f.RFAddress, f.Firmware, f.LastSeen = d.IP.String(), d.RFAddress.String(), d.Firmware, now
	f.Kind = d.Kind
	if d.MAC != "" {
		f.MAC = d.MAC
	}
	if d.DHCP != nil {
		dhcp := *d.DHCP
		f.DHCP = &dhcp
	}
	if d.Gateway != nil || d.Netmask != nil {
		f.Gateway, f.Netmask, f.DNS = ipString(d.Gateway), ipString(d.Netmask), nil
		for _, ip := range d.DNS {
			f.DNS = append(f.DNS, ip.String())
		}
	}
	f.Proxies = nil
	for _, a := range answers {
		if a.IP.String() != f.Address {
			f.Proxies = append(f.Proxies, a.IP.String())
		}
	}
	cp := *f
	cp.Configured = rt != nil
	s.foundMu.Unlock()
	if s.opts.Store != nil {
		if _, _, err := s.opts.Store.NoteDiscovered(ctx, store.Discovered{Serial: serial, Address: cp.Address, MAC: cp.MAC, RFAddress: cp.RFAddress, Firmware: cp.Firmware, At: now}); err != nil {
			s.log.Warn("store: found cube not recorded", "serial", serial, "error", err)
		}
	}

	if arrived {
		s.cubeFound(cp)
	}
	if rt == nil {
		return cp
	}
	host, _, _ := net.SplitHostPort(rt.client.Address())
	for _, a := range answers {
		if a.Kind != cubelan.KindProxy && a.IP.String() == host {
			// The Cube itself answers at its client's address: a
			// connection that does not come is refused (Client.Link).
			rt.client.Heard()
			break
		}
	}
	if cfg := rt.config(); cfg.Addr != "" && !cfg.FollowDiscovery {
		s.noteElsewhere(serial, cfg.Addr, host, cp.Address, answers, now)
		return cp
	}
	s.noteElsewhere(serial, "", "", "", nil, now)
	to := followAddress(host, answers)
	if to == "" || to == host {
		return cp
	}
	had := host != ""
	port := cubelan.CubePort
	if s.opts.CubePort != 0 {
		port = s.opts.CubePort
	}
	if rt.client.SetAddress(net.JoinHostPort(to, strconv.Itoa(port))) {
		rt.emit(event{Kind: "address_changed", Source: "cube", Serial: serial, Time: now, Summary: map[string]any{"from": host, "to": to}})
		if had {
			// Connected, or trying, to the old address: reconnect now.
			go rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityNormal, Reconnect: true, Moved: true}).Wait(ctx)
		}
	}
	return cp
}

// ownOf picks the Cube's own answer among a serial's: the first the
// search took for a Cube's, else the first it could not tell, else the
// first, a proxy's.
func ownOf(answers []cubelan.Discovered) cubelan.Discovered {
	for _, kind := range []cubelan.Kind{cubelan.KindCube, cubelan.KindUnknown} {
		for _, d := range answers {
			if d.Kind == kind {
				return d
			}
		}
	}
	return answers[0]
}

// ipString is ip's text, "" for none.
func ipString(ip net.IP) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}

// answeredFrom reports whether one of answers came from host.
func answeredFrom(answers []cubelan.Discovered, host string) bool {
	for _, d := range answers {
		if d.IP.String() == host {
			return true
		}
	}
	return false
}

// noteElsewhere records whether a Cube with a fixed address, configured
// and connecting at host, answered a run from elsewhere: from neither
// host nor a proxy there (answeredFrom), at found instead. It warns once,
// where that is new or the Cube answers at another address than before,
// and logs the runs that repeat it at Debug; host "" (a Cube that follows
// discovery) or a host that answered clears it.
func (s *Server) noteElsewhere(serial, configured, host, found string, answers []cubelan.Discovered, now time.Time) {
	away := host != "" && net.ParseIP(host) != nil && !answeredFrom(answers, host)
	s.foundMu.Lock()
	f := s.found[serial]
	if f == nil {
		s.foundMu.Unlock()
		return
	}
	repeat := away && f.elsewhere == host && f.elsewhereFound == found
	switch {
	case !away:
		f.elsewhere, f.elsewhereFound, f.elsewhereSince = "", "", time.Time{}
	case !repeat:
		f.elsewhere, f.elsewhereFound, f.elsewhereSince = host, found, now
	}
	s.foundMu.Unlock()
	const msg = "cube answers discovery from another address than configured"
	switch {
	case repeat:
		s.log.Debug(msg, "serial", serial, "configured", configured, "found", found)
	case away:
		s.log.Warn(msg, "serial", serial, "configured", configured, "found", found)
	}
}

// addressElsewhere is a Cube with a fixed address that answers
// discovery at another one (cubeView.FoundElsewhere).
type addressElsewhere struct {
	// Address is where the Cube answers, with the configured address's
	// port: the address a PUT takes to connect there.
	Address    string    `json:"address"`
	Configured string    `json:"configured"`
	Since      time.Time `json:"since"`
}

// foundElsewhere is f's addressElsewhere for a Cube configured as cfg
// and connecting at addr, nil where the Cube is not present, follows
// discovery, or answered the latest run at addr's host.
func foundElsewhere(f foundCube, cfg CubeConfig, addr string) *addressElsewhere {
	if f.state != foundPresent || f.elsewhere == "" || cfg.Addr == "" || cfg.FollowDiscovery {
		return nil
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host != f.elsewhere {
		return nil
	}
	return &addressElsewhere{Address: net.JoinHostPort(f.elsewhereFound, port), Configured: cfg.Addr, Since: f.elsewhereSince}
}

// followAddress is where a Cube followed by discovery goes, given the
// run's answers of its serial and the address it has, "" for none yet:
// that address while it is among them, else the first proxy's, since a
// proxy answers only while its serve holds the Cube and the Cube's one
// LAN slot is then taken, else the Cube's own. An answer the search
// could not tell is taken only by a Cube without an address; "" keeps
// what it has.
func followAddress(current string, answers []cubelan.Discovered) string {
	if current != "" && answeredFrom(answers, current) {
		return current
	}
	for _, kind := range []cubelan.Kind{cubelan.KindProxy, cubelan.KindCube} {
		for _, d := range answers {
			if d.Kind == kind {
				return d.IP.String()
			}
		}
	}
	if current == "" {
		return answers[0].IP.String()
	}
	return ""
}

// settle ends a complete run, answered holding the serials that
// answered it: a Cube that answered the run before and not this one is
// gone (cubeGone), and one read from the store that this process has
// not heard is gone without a word, or a Cube gone long ago would be
// reported at every start.
func (s *Server) settle(answered map[string]bool) {
	var gone []foundCube
	s.foundMu.Lock()
	for serial, f := range s.found {
		if answered[serial] {
			continue
		}
		if f.state == foundPresent {
			gone = append(gone, *f)
		}
		f.state = foundGone
	}
	s.foundMu.Unlock()
	sort.Slice(gone, func(i, j int) bool { return gone[i].Serial < gone[j].Serial })
	for _, f := range gone {
		f.Configured = s.configured(f.Serial) != nil
		s.cubeGone(f)
	}
}

// cubeFound is the one place where a Cube becomes found: new to the
// server, or back after a complete run it did not answer. One that is
// not configured is logged and announced, an event of the server's, kept
// once and sent on every Cube's stream (cube_found), saying whether its
// address lies outside this host's networks, as a listing does. It runs
// without foundMu held.
func (s *Server) cubeFound(f foundCube) {
	if f.Configured {
		return
	}
	f.OtherNetwork = f.Kind != cubelan.KindProxy && otherNetwork(s.hostNetworks(), f.Address)
	if f.Kind != cubelan.KindProxy {
		f.Removed = s.removedOf(f.Serial)
	}
	s.logServer(event{Kind: "cube_found", Source: "cube", Serial: f.Serial, Cube: &f, Time: f.LastSeen})
	s.pushNotify(notify.Event{Kind: "cube_found", Cube: f.Serial, Values: map[string]any{"address": f.Address}, Time: f.LastSeen})
}

// cubeGone is the one place where a Cube becomes gone: it answered the
// run before and not the latest complete one. One that is not
// configured leaves the found list, and is logged; its row in the store
// keeps when it was last seen. It runs without foundMu held.
func (s *Server) cubeGone(f foundCube) {
	if f.Configured {
		return
	}
	s.logServer(event{Kind: "cube_gone", Source: "cube", Serial: f.Serial, Cube: &f, Time: time.Now()})
}

// unconfigured lists the Cubes found but not configured, by serial:
// those that answered the latest complete run, or the run going.
func (s *Server) unconfigured() []foundCube {
	s.foundMu.Lock()
	var out []foundCube
	for _, f := range s.found {
		if f.state == foundPresent && s.configured(f.Serial) == nil {
			c := *f
			c.Configured = false
			out = append(out, c)
		}
	}
	s.foundMu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Serial < out[j].Serial })
	s.describeFound(out)
	return out
}

// foundInfo returns what discovery knows about a configured Cube.
func (s *Server) foundInfo(serial string) (foundCube, bool) {
	s.foundMu.Lock()
	defer s.foundMu.Unlock()
	f, ok := s.found[strings.ToUpper(serial)]
	if !ok {
		return foundCube{}, false
	}
	return *f, true
}

// searchLost reports whether a Cube is searched for while its
// connection is lost: one following discovery, which only discovery can
// move, and any where periodic discovery is on, where a fixed address
// that moved is warned of (noteSerial). Without an interval, discovery
// runs on request only, but for the Cubes only it can connect.
func (s *Server) searchLost(rt *runtime) bool {
	cfg := rt.config()
	return cfg.Addr == "" || cfg.FollowDiscovery || s.opts.DiscoverInterval > 0
}

// needSearch reports whether a Cube needs discovery now: one without an
// address, or one searchLost takes that is lost.
func (s *Server) needSearch() bool {
	for _, rt := range s.runtimes() {
		if rt.client.Address() == "" || rt.client.Lost() && s.searchLost(rt) {
			return true
		}
	}
	return false
}

// discoveryLoop runs discovery at the start and every DiscoverInterval,
// every AddressRetry (a minute) while needSearch, and when wakeDiscovery
// asks: a Cube added without an address, or one lost (pump); it is the
// only periodic discovery.
func (s *Server) discoveryLoop(ctx context.Context) {
	retry := s.opts.AddressRetry
	if retry <= 0 {
		retry = addressRetry
	}
	// next < 0 waits for wakeDiscovery only: no periodic discovery and
	// no Cube in need of it.
	next := time.Duration(0)
	if s.opts.DiscoverInterval <= 0 && !s.needSearch() {
		next = -1
	}
	for {
		var tick <-chan time.Time
		if next >= 0 {
			tick = time.After(next)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick:
		case <-s.discWake:
		}
		if _, err := s.discover(ctx); err != nil && ctx.Err() == nil {
			s.log.Warn("discovery failed", "error", err)
		}
		switch {
		case s.needSearch():
			// One run a minute for every Cube without an address or lost
			// together.
			next = retry
		case s.opts.DiscoverInterval > 0:
			next = s.opts.DiscoverInterval
		default:
			next = -1
		}
	}
}

// wakeDiscovery runs the discovery loop now, for a Cube added or changed
// without an address, or one lost; the loop then repeats every
// AddressRetry while needSearch.
func (s *Server) wakeDiscovery() {
	select {
	case s.discWake <- struct{}{}:
	default: // a run is asked for already
	}
}

// postDiscover handles POST /api/v1/cubes/discover: one run now, or the
// one after the run going (discoverAfter); the answer lists every Cube
// that answered, configured or not. A served Cube that is not connected
// is then dialled at once (DialNow), whether it answered or not.
func (s *Server) postDiscover(w http.ResponseWriter, r *http.Request) error {
	run, err := s.discoverAfter(r.Context())
	if errors.Is(err, errNoDiscoverySocket) {
		return refuseSaying(http.StatusServiceUnavailable, "discovery: "+err.Error(), codeDiscoveryPortTaken)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "discovery: %v", err)
	}
	for _, rt := range s.runtimes() {
		rt.client.DialNow()
	}
	found := slices.Clone(run.found)
	if found == nil {
		found = []foundCube{}
	}
	s.describeFound(found)
	writeJSON(w, http.StatusOK, map[string]any{"ran_at": run.ranAt, "found": found})
	return nil
}
