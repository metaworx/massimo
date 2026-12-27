// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package smtpfake is the test kit's fake SMTP server: a smarthost on the
// loopback that speaks as much SMTP as a mail client needs, with STARTTLS
// or implicit TLS over the kit's certificate for localhost, records the
// lines and messages it receives, answers any step as a test says and holds
// one. It is a package of its own since the kit's other fakes speak other
// protocols.
//
// Only test files import the package (testkit's
// TestOnlyTestsImportTheKit). docs/testing.md says how a test waits.
package smtpfake

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"encoding/pem"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// A Step is a point of a conversation at which the server answers.
type Step string

// The steps: the greeting, the replies to the commands, HELO apart from EHLO,
// and End, the reply to the message's final dot.
const (
	Greeting Step = "greeting"
	EHLO     Step = "EHLO"
	HELO     Step = "HELO"
	STARTTLS Step = "STARTTLS"
	AUTH     Step = "AUTH"
	MAIL     Step = "MAIL"
	RCPT     Step = "RCPT"
	DATA     Step = "DATA"
	End      Step = "end"
)

// Options say what the server offers and how it answers. The zero value is
// a server with STARTTLS and AUTH PLAIN and LOGIN that takes any password.
// Where User is set, MAIL is refused 530 before AUTH; RCPT without MAIL and
// DATA without RCPT are refused 503.
type Options struct {
	ImplicitTLS  bool            // TLS from the first byte
	NoSTARTTLS   bool            // no STARTTLS offered
	Mechanisms   []string        // of AUTH; nil for PLAIN and LOGIN, empty for none
	AuthNeedsTLS bool            // AUTH is neither offered nor taken without TLS
	User         string          // what AUTH must give, where not empty
	Password     string          // what AUTH must give with User
	Extensions   []string        // further lines of the EHLO reply, such as "SMTPUTF8"
	MaxTLS       uint16          // the newest TLS version served; 0 for the newest
	DropTLS      bool            // the connection is closed at the TLS handshake
	Replies      map[Step]string // a whole reply line in place of the step's, such as "550 5.1.1 no such user"
	Hold         Step            // the step whose reply waits at the server's Gate
	Delay        time.Duration   // before each reply
}

// A Message is one mail the server took.
type Message struct {
	From string   // the envelope's sender
	To   []string // the envelope's recipients
	Data string   // headers and body, lines ended by "\r\n", the dots unstuffed
	TLS  bool     // received over TLS
}

// A Server is a fake smarthost, open until the test ends.
type Server struct {
	Lines *testkit.Watch[string] // every line received, those of DATA among them
	Gate  testkit.Gate           // holds the step of Options.Hold while the test holds it

	o    Options
	ln   net.Listener
	tls  *tls.Config
	cert string

	mu       sync.Mutex
	replies  map[Step]string // of Options.Replies and SetReply
	messages []Message
	conns    []net.Conn
	closed   bool
	wg       sync.WaitGroup
}

// Start returns a server listening on the loopback, closed at the test's
// end, when what waits at its Gate is let go.
func Start(t testing.TB, o Options) *Server {
	t.Helper()
	certPath, keyPath, der := testkit.CertPair(t, t.TempDir())
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		t.Fatalf("smtpfake: the certificate: %v", err)
	}
	s := &Server{
		Lines:   testkit.NewWatch[string](nil),
		o:       o,
		replies: maps.Clone(o.Replies),
		ln:      testkit.Listen(t),
		cert:    string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		tls:     &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS10, MaxVersion: o.MaxTLS},
	}
	if s.replies == nil {
		s.replies = map[Step]string{}
	}
	if s.o.Mechanisms == nil {
		s.o.Mechanisms = []string{"PLAIN", "LOGIN"}
	}
	s.wg.Add(1)
	go s.accept()
	testkit.Cleanup(t, s.close)
	return s
}

// Port is the port the server listens on. Its certificate is for the name
// localhost, so a client that verifies it connects to that.
func (s *Server) Port() int { return s.ln.Addr().(*net.TCPAddr).Port }

// CA is the server's certificate as PEM text.
func (s *Server) CA() string { return s.cert }

// SetReply changes the reply to a step, from now on; "" for the step's own.
// A test uses it for a smarthost that is put right while the client waits.
func (s *Server) SetReply(step Step, reply string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if reply == "" {
		delete(s.replies, step)
		return
	}
	s.replies[step] = reply
}

// answer is the test's reply to a step, def where it has none.
func (s *Server) answer(step Step, def string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.replies[step]; ok {
		return r
	}
	return def
}

// Messages returns the mails taken so far, in the order taken.
func (s *Server) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.messages)
}

func (s *Server) close() {
	s.mu.Lock()
	s.closed = true
	for _, c := range s.conns {
		c.Close()
	}
	s.mu.Unlock()
	s.ln.Close()
	s.Gate.Open()
	s.wg.Wait()
}

func (s *Server) accept() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			conn.Close()
			return
		}
		s.conns = append(s.conns, conn)
		s.wg.Add(1)
		s.mu.Unlock()
		go s.serve(conn)
	}
}

// peer is one connection's state.
type peer struct {
	s      *Server
	conn   net.Conn
	r      *bufio.Reader
	secure bool
	authed bool
	mailed bool
	from   string
	to     []string
}

func (s *Server) serve(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	p := &peer{s: s, conn: conn}
	if s.o.ImplicitTLS && !p.secureNow() {
		return
	}
	p.r = bufio.NewReader(p.conn)
	if !p.reply(Greeting, "220 smtp.example.org ESMTP") {
		return
	}
	for {
		line, ok := p.read()
		if !ok || !p.command(line) {
			return
		}
	}
}

// secureNow runs the TLS handshake over the connection.
func (p *peer) secureNow() bool {
	if p.s.o.DropTLS {
		// The client's first bytes are read, so that it sees an end, not a
		// reset.
		_, _ = p.conn.Read(make([]byte, 4096))
		return false
	}
	c := tls.Server(p.conn, p.s.tls)
	if err := c.Handshake(); err != nil {
		return false
	}
	p.conn, p.secure = c, true
	return true
}

// read takes a line and feeds it to Lines.
func (p *peer) read() (string, bool) {
	line, err := p.r.ReadString('\n')
	if err != nil {
		return "", false
	}
	line = strings.TrimRight(line, "\r\n")
	p.s.Lines.Add(line)
	return line, true
}

// send writes a reply, which may be of several lines.
func (p *peer) send(text string) bool {
	time.Sleep(p.s.o.Delay)
	_, err := p.conn.Write([]byte(text + "\r\n"))
	return err == nil
}

// reply answers a step with def, or with the test's reply, after the Gate
// where the step is held. It reports whether the step was answered with a
// reply that takes it (2xx or 3xx).
func (p *peer) reply(step Step, def string) bool {
	if p.s.o.Hold == step {
		p.s.Gate.Pass()
	}
	def = p.s.answer(step, def)
	return p.send(def) && (def[0] == '2' || def[0] == '3')
}

// command answers one command; false ends the connection.
func (p *peer) command(line string) bool {
	verb, rest, _ := strings.Cut(line, " ")
	switch strings.ToUpper(verb) {
	case "EHLO":
		lines := []string{"250-smtp.example.org"}
		if !p.s.o.NoSTARTTLS && !p.s.o.ImplicitTLS && !p.secure {
			lines = append(lines, "250-STARTTLS")
		}
		if len(p.s.o.Mechanisms) > 0 && (p.secure || !p.s.o.AuthNeedsTLS) {
			lines = append(lines, "250-AUTH "+strings.Join(p.s.o.Mechanisms, " "))
		}
		for _, e := range p.s.o.Extensions {
			lines = append(lines, "250-"+e)
		}
		lines = append(lines, "250 8BITMIME")
		p.reply(EHLO, strings.Join(lines, "\r\n"))
	case "HELO":
		p.reply(HELO, "250 smtp.example.org")
	case "STARTTLS":
		if p.reply(STARTTLS, "220 go ahead") {
			if !p.secureNow() {
				return false
			}
			p.r = bufio.NewReader(p.conn)
		}
	case "AUTH":
		return p.auth(rest)
	case "MAIL":
		if p.s.o.User != "" && !p.authed {
			p.send("530 5.7.0 authentication required")
		} else if p.reply(MAIL, "250 ok") {
			p.mailed, p.from, p.to = true, path(rest), nil
		}
	case "RCPT":
		if !p.mailed {
			p.send("503 5.5.1 MAIL first")
		} else if p.reply(RCPT, "250 ok") {
			p.to = append(p.to, path(rest))
		}
	case "DATA":
		if len(p.to) == 0 {
			p.send("503 5.5.1 RCPT first")
		} else if p.reply(DATA, "354 end with a dot") {
			return p.data()
		}
	case "QUIT":
		p.send("221 bye")
		return false
	default:
		p.send("502 not implemented")
	}
	return true
}

// path is the address between the angle brackets of a MAIL or RCPT line.
func path(rest string) string {
	_, after, _ := strings.Cut(rest, "<")
	addr, _, _ := strings.Cut(after, ">")
	return addr
}

// auth runs AUTH PLAIN or LOGIN.
func (p *peer) auth(rest string) bool {
	if p.s.o.AuthNeedsTLS && !p.secure {
		p.send("538 5.7.11 encryption required")
		return true
	}
	mech, initial, _ := strings.Cut(rest, " ")
	var user, password string
	decode := func(v string) string {
		b, _ := base64.StdEncoding.DecodeString(v)
		return string(b)
	}
	ask := func(prompt string) (string, bool) {
		if !p.send("334 " + base64.StdEncoding.EncodeToString([]byte(prompt))) {
			return "", false
		}
		line, ok := p.read()
		return decode(line), ok
	}
	var ok bool
	switch strings.ToUpper(mech) {
	case "PLAIN":
		if parts := strings.Split(decode(initial), "\x00"); len(parts) == 3 {
			user, password = parts[1], parts[2]
		}
	case "LOGIN":
		if user, ok = ask("Username:"); !ok {
			return false
		}
		if password, ok = ask("Password:"); !ok {
			return false
		}
	}
	def := "235 ok"
	if p.s.o.User != "" && (user != p.s.o.User || password != p.s.o.Password) {
		def = "535 5.7.8 authentication failed"
	}
	p.authed = p.reply(AUTH, def)
	return true
}

// data reads the message up to its final dot and keeps it where the reply
// takes it.
func (p *peer) data() bool {
	var b strings.Builder
	for {
		line, ok := p.read()
		if !ok {
			return false
		}
		if line == "." {
			break
		}
		b.WriteString(strings.TrimPrefix(line, ".") + "\r\n")
	}
	m := Message{From: p.from, To: p.to, Data: b.String(), TLS: p.secure}
	if p.s.o.Hold == End {
		p.s.Gate.Pass()
	}
	def := "250 ok, queued as " + strconv.Itoa(len(p.s.Messages())+1)
	def = p.s.answer(End, def)
	if def[0] == '2' {
		p.s.mu.Lock()
		p.s.messages = append(p.s.messages, m)
		p.s.mu.Unlock()
	}
	p.mailed, p.to = false, nil
	p.send(def)
	return true
}
