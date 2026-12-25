// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package announce

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"go.metaworx.ch/massimo/internal/testkit"
)

// testNode is a node_id of the form the store makes, a UUIDv7.
const testNode = "0190a5d2-0000-7000-8000-000000000001"

// The addresses the tests' responder gives as the host's.
var testAddrs = []net.IP{net.ParseIP("192.0.2.10").To4(), net.ParseIP("2001:db8::10")}

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// heldSockets opens the responder's two sockets, on the wildcard address
// as it opens them, at a port the system chose, and returns the port and
// the responder's listen (options.listen), which hands them on: no other
// program can take the port between the test's choice of it and the
// responder's start, as one can where the test closes a socket for its
// port and the responder opens another. They are plain, not shared as
// the responder's own are (listenShared): the system then chooses a port
// no socket holds, a shared one included, and the tests ask on the
// loopback, which needs no sharing. A family whose socket could not be
// opened, IPv6 on a host without it, fails the listen with its error.
func heldSockets(t *testing.T) (port int, listen func(network string, port int) (net.PacketConn, error)) {
	t.Helper()
	v4, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v4.Close() })
	port = v4.LocalAddr().(*net.UDPAddr).Port
	held, failed := map[string]net.PacketConn{"udp4": v4}, map[string]error{}
	if v6, err := net.ListenUDP("udp6", &net.UDPAddr{Port: port}); err != nil {
		failed["udp6"] = err
	} else {
		t.Cleanup(func() { v6.Close() })
		held["udp6"] = v6
	}
	var mu sync.Mutex
	return port, func(network string, p int) (net.PacketConn, error) {
		mu.Lock()
		defer mu.Unlock()
		if err := failed[network]; err != nil && p == port {
			return nil, err
		}
		pc := held[network]
		if pc == nil || p != port {
			return listenShared(network, p)
		}
		delete(held, network)
		return pc, nil
	}
}

// sink is a socket on the loopback the responder announces to instead
// of the groups.
func sink(t *testing.T) net.PacketConn {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	return pc
}

// startTest starts a responder for svc on a port of its own, announcing
// to the sink.
func startTest(t *testing.T, svc Service, log *slog.Logger) (*Responder, int, net.PacketConn) {
	t.Helper()
	port, listen := heldSockets(t)
	s := sink(t)
	r, err := start(context.Background(), svc, log, options{port: port, listen: listen, sendTo: []net.Addr{s.LocalAddr()}, hostAddrs: func() []net.IP { return testAddrs }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	return r, port, s
}

func testService() Service {
	return Service{Instance: "box.example.lan", Port: 8099, Node: testNode, Version: "v0.12.0"}
}

// query is a legacy unicast query for one name and type.
func query(t *testing.T, id uint16, name string, typ dnsmessage.Type) []byte {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: id})
	b.StartQuestions()
	if err := b.Question(dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: typ, Class: dnsmessage.ClassINET}); err != nil {
		t.Fatal(err)
	}
	msg, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

// send sends msg from a socket of its own to the responder on the loopback
// and returns the socket, which the test closes.
func send(t *testing.T, port int, msg []byte) net.PacketConn {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pc.WriteTo(msg, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}); err != nil {
		pc.Close()
		t.Fatal(err)
	}
	return pc
}

// receive returns the answer that reaches pc within wait, or nil when none
// does.
func receive(t *testing.T, pc net.PacketConn, wait time.Duration) *dnsmessage.Message {
	t.Helper()
	pc.SetReadDeadline(time.Now().Add(wait))
	buf := make([]byte, 9000)
	n, _, err := pc.ReadFrom(buf)
	if err != nil {
		return nil
	}
	var m dnsmessage.Message
	if err := m.Unpack(buf[:n]); err != nil {
		t.Fatal(err)
	}
	return &m
}

// ask sends msg from a port of its own to the responder on the loopback
// and returns the answer, or nil when none comes within wait.
func ask(t *testing.T, port int, msg []byte, wait time.Duration) *dnsmessage.Message {
	t.Helper()
	pc := send(t, port, msg)
	defer pc.Close()
	return receive(t, pc, wait)
}

// byType are a message's records of one type, the answers' and the
// additional ones.
func byType(m *dnsmessage.Message, typ dnsmessage.Type) []dnsmessage.Resource {
	var out []dnsmessage.Resource
	for _, r := range append(append([]dnsmessage.Resource(nil), m.Answers...), m.Additionals...) {
		if r.Header.Type == typ {
			out = append(out, r)
		}
	}
	return out
}

// A legacy unicast PTR question for the service type is answered to its
// port, with its ID and question, the PTR, the SRV, the TXT and the
// addresses, at a TTL of ten seconds at most and without the cache-flush
// bit; a question for the host name gets its addresses, and one about
// another service nothing.
func TestAnnounceAnswersQuery(t *testing.T) {
	_, port, _ := startTest(t, testService(), quietLog())
	m := ask(t, port, query(t, 4711, "_massimo._tcp.local.", dnsmessage.TypePTR), testkit.Scale(5*time.Second))
	if m == nil {
		t.Fatal("no answer")
	}
	if m.ID != 4711 || !m.Response || !m.Authoritative || len(m.Questions) != 1 || m.Questions[0].Name.String() != "_massimo._tcp.local." {
		t.Fatalf("header or question: %+v %+v", m.Header, m.Questions)
	}
	ptr := byType(m, dnsmessage.TypePTR)
	if len(m.Answers) != 1 || len(ptr) != 1 || ptr[0].Body.(*dnsmessage.PTRResource).PTR.String() != "box._massimo._tcp.local." {
		t.Fatalf("answers %+v", m.Answers)
	}
	srv := byType(m, dnsmessage.TypeSRV)
	if len(srv) != 1 || srv[0].Body.(*dnsmessage.SRVResource).Port != 8099 || srv[0].Body.(*dnsmessage.SRVResource).Target.String() != "massimo-00000001.local." {
		t.Fatalf("srv %+v", srv)
	}
	txt := byType(m, dnsmessage.TypeTXT)
	if len(txt) != 1 || !slices.Equal(txt[0].Body.(*dnsmessage.TXTResource).TXT, []string{"node=" + testNode, "v=v0.12.0", "tls=0", "name=box",
		"url=http://massimo-00000001.local:8099", "loc=box", "reg=0", "api=1"}) {
		t.Fatalf("txt %+v", txt)
	}
	a, aaaa := byType(m, dnsmessage.TypeA), byType(m, dnsmessage.TypeAAAA)
	if len(a) != 1 || a[0].Body.(*dnsmessage.AResource).A != [4]byte{192, 0, 2, 10} || len(aaaa) != 1 || !net.IP(aaaa[0].Body.(*dnsmessage.AAAAResource).AAAA[:]).Equal(testAddrs[1]) {
		t.Fatalf("addresses %+v %+v", a, aaaa)
	}
	for _, r := range append(m.Answers, m.Additionals...) {
		if r.Header.TTL > ttlLegacy || r.Header.Class != dnsmessage.ClassINET {
			t.Errorf("%v: ttl %d class %#x", r.Header.Type, r.Header.TTL, uint16(r.Header.Class))
		}
	}

	// A query for another service is sent first, then one that is answered:
	// the responder reads its queries one at a time, in the order they came
	// (a loopback datagram is queued once its send returns), so that once
	// it has answered the second it has looked at the first, and an answer
	// to it would be in its asker's socket by now.
	otherSock := send(t, port, query(t, 2, "_http._tcp.local.", dnsmessage.TypePTR))
	defer otherSock.Close()
	host := ask(t, port, query(t, 1, "MASSIMO-00000001.local.", dnsmessage.TypeA), testkit.Scale(5*time.Second))
	if host == nil || len(host.Answers) != 1 || host.Answers[0].Header.Type != dnsmessage.TypeA {
		t.Fatalf("host name: %+v", host)
	}
	// A short read: it finds an answer already there, and can only prove less.
	if other := receive(t, otherSock, 5*time.Millisecond); other != nil {
		t.Fatalf("answered for another service: %+v", other)
	}
}

// With TLS the TXT record says so and carries the certificate's
// fingerprint as it is at the answer.
func TestAnnounceTLSFingerprint(t *testing.T) {
	svc := testService()
	fp := "AA:BB"
	var mu sync.Mutex
	svc.Fingerprint = func() string { mu.Lock(); defer mu.Unlock(); return fp }
	_, port, _ := startTest(t, svc, quietLog())
	for _, want := range []string{"AA:BB", "CC:DD"} {
		mu.Lock()
		fp = want
		mu.Unlock()
		m := ask(t, port, query(t, 3, "box._massimo._tcp.local.", dnsmessage.TypeTXT), testkit.Scale(5*time.Second))
		if m == nil || len(m.Answers) != 1 {
			t.Fatalf("txt: %+v", m)
		}
		if got := m.Answers[0].Body.(*dnsmessage.TXTResource).TXT; !slices.Contains(got, "tls=1") || !slices.Contains(got, "fp="+want) {
			t.Fatalf("txt %v, want tls=1 and fp=%s", got, want)
		}
	}
}

// The responder announces itself at the start, with the cache-flush bit
// on its unique records, and says goodbye with TTL 0 at Stop.
func TestAnnounceGoodbye(t *testing.T) {
	r, _, s := startTest(t, testService(), quietLog())
	read := func() *dnsmessage.Message {
		s.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
		buf := make([]byte, 9000)
		n, _, err := s.ReadFrom(buf)
		if err != nil {
			t.Fatal(err)
		}
		var m dnsmessage.Message
		if err := m.Unpack(buf[:n]); err != nil {
			t.Fatal(err)
		}
		return &m
	}
	first := read()
	if first.ID != 0 || !first.Response || len(first.Questions) != 0 || len(byType(first, dnsmessage.TypePTR)) != 1 {
		t.Fatalf("announcement %+v", first)
	}
	for _, rr := range first.Answers {
		unique := rr.Header.Type != dnsmessage.TypePTR
		if rr.Header.TTL == 0 || (rr.Header.Class&cacheFlush != 0) != unique {
			t.Errorf("announced %v: ttl %d class %#x", rr.Header.Type, rr.Header.TTL, uint16(rr.Header.Class))
		}
	}
	r.Stop()
	r.Stop() // a second Stop does nothing
	for {
		m := read()
		if ptr := byType(m, dnsmessage.TypePTR); len(ptr) == 1 && ptr[0].Header.TTL == 0 {
			for _, rr := range m.Answers {
				if rr.Header.TTL != 0 {
					t.Errorf("goodbye %v: ttl %d", rr.Header.Type, rr.Header.TTL)
				}
			}
			return
		}
	}
}

// Browse finds the responder by a unicast query, with what its records
// say.
func TestBrowseFindsResponder(t *testing.T) {
	svc := testService()
	svc.Fingerprint = func() string { return "AA:BB" }
	_, port, _ := startTest(t, svc, quietLog())
	found, err := browse(context.Background(), time.Second, ServiceType, []*net.UDPAddr{{IP: net.IPv4(127, 0, 0, 1), Port: port}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("found %+v", found)
	}
	f := found[0]
	if f.Name != "box" || f.Host != "massimo-00000001.local." || f.Port != 8099 || f.Node != testNode || f.Version != "v0.12.0" || !f.TLS || f.Fingerprint != "AA:BB" ||
		!f.From.Equal(net.IPv4(127, 0, 0, 1)) || f.Address() != "127.0.0.1:8099" || !f.Has(testAddrs[0]) || !f.Has(testAddrs[1]) || f.Has(net.ParseIP("192.0.2.11")) {
		t.Fatalf("found %+v", f)
	}
}

// A family whose socket cannot be opened is left out with a line in the
// log; with neither, Start fails and names the cause.
func TestAnnounceWithoutMulticastWarns(t *testing.T) {
	refuse := errors.New("refused for the test")
	log, logged := testkit.LogWatch(nil)
	port, held := heldSockets(t)
	s := sink(t)
	o := options{port: port, sendTo: []net.Addr{s.LocalAddr()}, hostAddrs: func() []net.IP { return testAddrs },
		listen: func(network string, port int) (net.PacketConn, error) {
			if network == "udp6" {
				return nil, refuse
			}
			return held(network, port)
		}}
	r, err := start(context.Background(), testService(), log, o)
	if err != nil {
		t.Fatal(err)
	}
	r.Stop()
	logged.Has(t, 0, "the family not announced, with its error", testkit.Contains("one address family not announced", "refused for the test"))
	o.listen = func(string, int) (net.PacketConn, error) { return nil, refuse }
	if _, err := start(context.Background(), testService(), quietLog(), o); err == nil || !errors.Is(err, refuse) || !strings.Contains(err.Error(), "no mDNS socket") {
		t.Fatalf("no socket: %v", err)
	}
}

// startWaiting starts a responder that asks for the group every
// millisecond and is given none until up is set; tries counts the asking.
func startWaiting(t *testing.T, log *slog.Logger) (r *Responder, s net.PacketConn, up *atomic.Bool, tries *atomic.Int32) {
	t.Helper()
	port, listen := heldSockets(t)
	s, up, tries = sink(t), &atomic.Bool{}, &atomic.Int32{}
	r, err := start(context.Background(), testService(), log, options{port: port, listen: listen, sendTo: []net.Addr{s.LocalAddr()},
		hostAddrs: func() []net.IP { return testAddrs }, retry: time.Millisecond,
		join: func() int {
			tries.Add(1)
			if up.Load() {
				return 1
			}
			return 0
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	return r, s, up, tries
}

// Where no interface takes the group at the start, as before the network
// is up, the responder starts all the same, asks again until one does and
// announces from then on, and logs nothing at its tries.
func TestAnnounceWaitsForANetwork(t *testing.T) {
	log, logged := testkit.LogWatch(slog.LevelDebug)
	r, s, up, tries := startWaiting(t, log)
	testkit.Eventually(t, "the group asked for again and again", func() bool { return tries.Load() > 3 })
	select {
	case <-r.Joined():
		t.Fatal("joined with no interface")
	default:
	}
	// A short read: it finds an announcement already there, and can only prove less.
	if m := receive(t, s, 5*time.Millisecond); m != nil {
		t.Fatalf("announced with no interface: %+v", m)
	}
	up.Store(true)
	select {
	case <-r.Joined():
	case <-time.After(testkit.Scale(5 * time.Second)):
		t.Fatal("not joined once an interface would")
	}
	if m := receive(t, s, testkit.Scale(5*time.Second)); m == nil || len(byType(m, dnsmessage.TypePTR)) != 1 {
		t.Fatalf("not announced: %+v", m)
	}
	if n := logged.Count(0, nil); n != 0 {
		t.Errorf("%d lines logged while waiting", n)
	}
}

// Interfaces come up one after another, as the Wi-Fi's IPv6 link-local
// address does before the IPv4 one of DHCP: the group is asked for on after
// the first took it, and one more that does is announced on at once, not at
// the next round.
func TestAnnounceAnnouncesOnAnInterfaceThatJoinsLater(t *testing.T) {
	log, logged := testkit.LogWatch(slog.LevelDebug)
	var joined, tries atomic.Int32
	joined.Store(1)
	port, listen := heldSockets(t)
	s := sink(t)
	r, err := start(context.Background(), testService(), log, options{port: port, listen: listen, sendTo: []net.Addr{s.LocalAddr()},
		hostAddrs: func() []net.IP { return testAddrs }, retry: time.Millisecond,
		join: func() int { tries.Add(1); return int(joined.Load()) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	announced := func(what string) {
		t.Helper()
		if m := receive(t, s, testkit.Scale(5*time.Second)); m == nil || len(byType(m, dnsmessage.TypePTR)) != 1 {
			t.Fatalf("not announced %s: %+v", what, m)
		}
	}
	announced("at the start")
	announced("a second after the start")
	joined.Store(2)
	announced("once another interface took the group")
	announced("a second after that")
	seen := tries.Load()
	testkit.Eventually(t, "the group asked for on and on", func() bool { return tries.Load() > seen+3 })
	// A short read: the next round is two minutes away, so anything here is one sent for nothing new.
	if m := receive(t, s, 5*time.Millisecond); m != nil {
		t.Fatalf("announced with nothing new: %+v", m)
	}
	if n := logged.Count(0, nil); n != 0 {
		t.Errorf("%d lines logged at the asking", n)
	}
}

// Once the first minutes are over the group is asked for at the
// announcements' rhythm, with nothing joined too, so that a phone away from
// any network does not wake every few seconds.
func TestAnnounceAsksAtTheRoundsRhythmOnceSettled(t *testing.T) {
	var tries atomic.Int32
	port, listen := heldSockets(t)
	r, err := start(context.Background(), testService(), quietLog(), options{port: port, listen: listen, sendTo: []net.Addr{sink(t).LocalAddr()},
		hostAddrs: func() []net.IP { return testAddrs }, settle: -1, retry: time.Hour, interval: time.Millisecond,
		join: func() int { tries.Add(1); return 0 }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	testkit.Eventually(t, "the group asked for every interval", func() bool { return tries.Load() > 3 })
}

// Stop ends the asking while nothing has joined: it returns, and nothing
// is said goodbye to that was never announced.
func TestAnnounceStopsWhileWaiting(t *testing.T) {
	r, s, _, tries := startWaiting(t, quietLog())
	testkit.Eventually(t, "the group asked for again", func() bool { return tries.Load() > 1 })
	r.Stop()
	select {
	case <-r.Joined():
		t.Fatal("joined with no interface")
	default:
	}
	// A short read: a goodbye sent by Stop would be in the socket by now.
	if m := receive(t, s, 5*time.Millisecond); m != nil {
		t.Fatalf("sent with nothing announced: %+v", m)
	}
}

// An interface that refuses the group is logged once for each error, not
// at every try.
func TestAnnounceRefusalLoggedOnce(t *testing.T) {
	log, logged := testkit.LogWatch(slog.LevelDebug)
	r, c := &Responder{log: log}, &conn{refused: map[int]string{}}
	ifi := net.Interface{Index: 7, Name: "test0"}
	for range 3 {
		r.notJoined(c, ifi, errors.New("refused for the test"))
	}
	r.notJoined(c, ifi, errors.New("refused otherwise"))
	if n := logged.Count(0, testkit.Msg("mdns: group not joined", "interface", "test0")); n != 2 {
		t.Errorf("%d lines, want one for each of the two errors", n)
	}
}

// The instance name is the host name's first label, and the SRV target
// the node's last eight hex digits.
func TestNames(t *testing.T) {
	for in, want := range map[string]string{"box.example.lan": "box", "box": "box", "": "massimo", " ": "massimo", strings.Repeat("x", 70): strings.Repeat("x", 63)} {
		if got := InstanceName(in); got != want {
			t.Errorf("InstanceName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := hostLabel(testNode); got != "massimo-00000001" {
		t.Errorf("hostLabel %q", got)
	}
}

// The TXT record's entries for the integrations: the public address and
// the location where given, reg as the switch says at each answer, and an
// entry too long for a TXT string left out.
func TestTXTForIntegrations(t *testing.T) {
	reg := false
	svc := testService()
	svc.Fingerprint = func() string { return "AA:BB" }
	svc.Location, svc.Registration = "Casa Esempio", func() bool { return reg }
	want := []string{"node=" + testNode, "v=v0.12.0", "tls=1", "name=box", "fp=AA:BB", "url=https://massimo-00000001.local:8099", "loc=Casa Esempio", "reg=0", "api=1"}
	if got := txt(svc); !slices.Equal(got, want) {
		t.Fatalf("txt %q", got)
	}
	reg, svc.URL = true, func() string { return "https://massimo.example.net" }
	want[5], want[7] = "url=https://massimo.example.net", "reg=1"
	if got := txt(svc); !slices.Equal(got, want) {
		t.Fatalf("txt %q", got)
	}
	svc.URL = func() string { return "https://massimo.example.net/" + strings.Repeat("x", 250) }
	if got := txt(svc); slices.ContainsFunc(got, func(e string) bool { return strings.HasPrefix(e, "url=") }) {
		t.Fatalf("a long url kept: %q", got)
	}
}

// haResponder answers every query on the loopback with a Home Assistant
// installation's records, as its zeroconf announces them.
func haResponder(t *testing.T) int {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	service := dnsmessage.MustNewName(HomeAssistantType + ".local.")
	instance := dnsmessage.MustNewName("Casa Esempio." + HomeAssistantType + ".local.")
	host := dnsmessage.MustNewName("homeassistant.local.")
	h := func(name dnsmessage.Name, typ dnsmessage.Type) dnsmessage.ResourceHeader {
		return dnsmessage.ResourceHeader{Name: name, Type: typ, Class: dnsmessage.ClassINET, TTL: 10}
	}
	go func() {
		buf := make([]byte, 9000)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var q dnsmessage.Message
			if q.Unpack(buf[:n]) != nil {
				continue
			}
			m := dnsmessage.Message{Header: dnsmessage.Header{ID: q.ID, Response: true, Authoritative: true}, Questions: q.Questions,
				Answers: []dnsmessage.Resource{{Header: h(service, dnsmessage.TypePTR), Body: &dnsmessage.PTRResource{PTR: instance}}},
				Additionals: []dnsmessage.Resource{
					{Header: h(instance, dnsmessage.TypeSRV), Body: &dnsmessage.SRVResource{Target: host, Port: 8123}},
					{Header: h(instance, dnsmessage.TypeTXT), Body: &dnsmessage.TXTResource{TXT: []string{
						"location_name=Casa Esempio", "uuid=0123456789ABCDEF0123456789abcdef", "version=2026.11.1",
						"external_url=", "internal_url=http://192.0.2.20:8123", "base_url=http://192.0.2.20:8123", "requires_api_password=True"}}},
					{Header: h(host, dnsmessage.TypeA), Body: &dnsmessage.AResource{A: [4]byte{192, 0, 2, 20}}},
				}}
			if b, err := m.Pack(); err == nil {
				pc.WriteTo(b, from)
			}
		}
	}()
	return pc.LocalAddr().(*net.UDPAddr).Port
}

// A Home Assistant installation is found with its installation id, its
// location and its address, once although it answers twice.
func TestBrowseHomeAssistant(t *testing.T) {
	port := haResponder(t)
	target := []*net.UDPAddr{{IP: net.IPv4(127, 0, 0, 1), Port: port}}
	found, err := browse(context.Background(), 500*time.Millisecond, HomeAssistantType, append(target, target[0]), false)
	if err != nil || len(found) != 1 {
		t.Fatalf("found %+v %v", found, err)
	}
	if f := found[0]; f.Name != "Casa Esempio" || f.Port != 8123 || f.TXT["uuid"] != "0123456789ABCDEF0123456789abcdef" {
		t.Fatalf("found %+v", f)
	}
	ha := homeAssistants(found)
	if len(ha) != 1 || ha[0].UUID != "0123456789abcdef0123456789abcdef" || ha[0].Location != "Casa Esempio" || ha[0].Version != "2026.11.1" ||
		ha[0].InternalURL != "http://192.0.2.20:8123" || ha[0].ExternalURL != "" {
		t.Fatalf("read %+v", ha)
	}
	// A server's browse does not take Home Assistant's answers.
	if found, _ := browse(context.Background(), 300*time.Millisecond, ServiceType, target, false); len(found) != 0 {
		t.Fatalf("a Home Assistant taken for a server %+v", found)
	}
}
