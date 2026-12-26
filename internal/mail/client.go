// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package mail sends one plain text message through an SMTP smarthost: with
// STARTTLS or implicit TLS and the certificate always verified, or in clear
// to the loopback alone. It holds the client, the message and its limits,
// and knows nothing of HTTP or the store (AP Mail).
package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"net/smtp"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// Mode says how a connection to the smarthost is protected.
type Mode string

// The modes of a connection.
const (
	ModeSTARTTLS Mode = "starttls" // clear, then TLS by STARTTLS, which the server must offer
	ModeTLS      Mode = "tls"      // TLS from the first byte
	ModePlain    Mode = "plain"    // no TLS, to a loopback address only
)

// Stage is the step of a send that a Refusal stopped at.
type Stage string

// The stages of a send.
const (
	StageConnect  Stage = "connect"
	StageGreeting Stage = "greeting"
	StageEHLO     Stage = "EHLO"
	StageSTARTTLS Stage = "STARTTLS"
	StageTLS      Stage = "TLS"
	StageAUTH     Stage = "AUTH"
	StageMAIL     Stage = "MAIL FROM"
	StageRCPT     Stage = "RCPT"
	StageDATA     Stage = "DATA"
)

// Kind says whose fault a Refusal is, and so what a caller does about it.
type Kind int

// The kinds of a Refusal.
const (
	Temporary   Kind = iota // try again later
	MailFault               // this mail is refused for good: a 5xx to RCPT or DATA
	ConfigFault             // the settings or the server's set-up are wrong: no mail will pass
)

// String names the kind.
func (k Kind) String() string {
	switch k {
	case MailFault:
		return "mail"
	case ConfigFault:
		return "configuration"
	}
	return "temporary"
}

// maxLine is the longest first line of a reply a Refusal keeps, in bytes.
const maxLine = 200

// DefaultTimeout is how long each step of a send may take where a Client
// names none.
const DefaultTimeout = 30 * time.Second

// DefaultFinalTimeout is how long the server may take to answer the
// message's final dot where a Client names none: it may still be checking
// the mail it has taken (RFC 5321, 4.5.3.2.6).
const DefaultFinalTimeout = 5 * time.Minute

// quitTimeout is the longest a QUIT after a refusal may take.
const quitTimeout = 5 * time.Second

// readLimit is the most a connection is read, in bytes, so that no server
// makes the client hold an endless reply.
const readLimit = 256 << 10

// A Refusal is the error of a send that did not go through: where it stopped,
// what the server answered, and whose fault it is. Its line holds no
// unmasked address and no password.
type Refusal struct {
	Stage Stage
	Code  int    // the reply's code; 0 where there was no reply
	Line  string // the reply's first line, or what failed; at most 200 bytes
	kind  Kind
	cause error
}

// Kind says whose fault the refusal is.
func (r *Refusal) Kind() Kind { return r.kind }

// Error names the stage, the code and the line.
func (r *Refusal) Error() string {
	if r.Code != 0 {
		return fmt.Sprintf("mail: %s: %d %s", r.Stage, r.Code, r.Line)
	}
	return fmt.Sprintf("mail: %s: %s", r.Stage, r.Line)
}

// Unwrap returns what failed beneath a refusal that is no reply, such as a
// deadline passed or a certificate not verified.
func (r *Refusal) Unwrap() error { return r.cause }

// A Client says how to reach the smarthost. A zero Timeout is
// DefaultTimeout, a zero FinalTimeout DefaultFinalTimeout.
type Client struct {
	Host         string
	Port         int
	Mode         Mode
	User         string // empty for no authentication
	Password     string
	CA           string        // PEM certificates added to the system's roots; empty for none
	Hello        string        // the name said in EHLO; empty for the sender address's domain
	Timeout      time.Duration // of each step
	FinalTimeout time.Duration // of the reply to the message's final dot
	Logger       *slog.Logger  // the conversation at Debug; nil for none

	// dial opens the connection; nil for a net.Dialer's.
	dial func(ctx context.Context, network, addr string) (net.Conn, error)
}

// errConfig marks a failure as the settings' or the server's set-up.
var errConfig = errors.New("configuration")

// configErr is a failure of the configuration, worded as format says.
func configErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errConfig}, args...)...)
}

// Check returns why the connection's settings cannot work: an unknown mode,
// no host or port, a CA that holds no certificate, or an EHLO name with a
// line break. It dials nothing.
func (c *Client) Check() error {
	switch c.Mode {
	case ModeSTARTTLS, ModeTLS, ModePlain:
	default:
		return configErr("unknown mode %q", c.Mode)
	}
	if c.Host == "" || c.Port < 1 || c.Port > 65535 {
		return configErr("no host or port")
	}
	if strings.ContainsAny(c.Hello, "\r\n") {
		return configErr("the EHLO name holds a line break")
	}
	return CheckCA(c.CA)
}

// CheckCA returns an error where text is neither empty nor PEM certificates
// alone (CanonicalCA).
func CheckCA(text string) error {
	_, err := CanonicalCA(text)
	return err
}

// CanonicalCA returns the certificates of text as PEM written anew, "" for an
// empty text, so that the same certificates are always the same string. What
// stands around the blocks is left out. A block of any other type, a private
// key above all, one with headers, one that does not parse as a certificate
// and one that is broken are refused, as is a text with no block: nothing but
// certificates is ever kept.
func CanonicalCA(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	bad := configErr("the CA certificate is to be PEM certificates alone")
	var out []byte
	rest, blocks := []byte(text), 0
	for {
		block, after := pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return "", bad
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return "", bad
		}
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: block.Type, Bytes: block.Bytes})...)
		rest, blocks = after, blocks+1
	}
	// a block pem.Decode passed over is one it could not read
	if blocks == 0 || strings.Count(text, "-----BEGIN") != blocks {
		return "", bad
	}
	return strings.TrimSpace(string(out)), nil
}

// Send sends m to the smarthost, with sender as the envelope's sender, m.From
// where it is empty. An error is a *Refusal, ErrBadAddress for an address
// that is none, or ErrBadMessageID. Once the server has taken the message, a send succeeds,
// whatever follows.
func (c *Client) Send(ctx context.Context, sender string, m Message) error {
	if sender == "" {
		sender = m.From
	}
	if err := CheckAddress(sender); err != nil {
		return fmt.Errorf("mail: envelope sender: %w", err)
	}
	data, err := m.bytes()
	if err != nil {
		return err
	}
	s := &session{c: c, ctx: ctx, timeout: c.Timeout, final: c.FinalTimeout, log: c.Logger}
	if s.timeout <= 0 {
		s.timeout = DefaultTimeout
	}
	if s.final <= 0 {
		s.final = DefaultFinalTimeout
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	return s.send(sender, m, data)
}

// session is one send over one connection.
type session struct {
	c       *Client
	ctx     context.Context
	timeout time.Duration
	final   time.Duration
	log     *slog.Logger
	conn    net.Conn
	smtp    *smtp.Client
}

// step gives the next exchange its deadline and logs the command it sends.
func (s *session) step(command string) {
	s.deadline(s.timeout)
	if command != "" {
		s.log.Debug("smtp", "client", command)
	}
}

// deadline ends the connection's reads and writes d from now.
func (s *session) deadline(d time.Duration) {
	// A connection closed by the context's end fails the exchange itself.
	_ = s.conn.SetDeadline(time.Now().Add(d))
}

// done logs a reply that took the command.
func (s *session) done(code int) { s.log.Debug("smtp", "server", code) }

// cmd sends a line net/smtp would not send as it is, or whose reply code it
// hides, logs it as shown, and reads a reply of the expected code.
func (s *session) cmd(expect int, line, shown string) (int, string, error) {
	s.step(shown)
	id, err := s.smtp.Text.Cmd("%s", line)
	if err != nil {
		return 0, "", err
	}
	s.smtp.Text.StartResponse(id)
	defer s.smtp.Text.EndResponse(id)
	return s.smtp.Text.ReadResponse(expect)
}

func (s *session) send(sender string, m Message, data []byte) error {
	if err := s.c.Check(); err != nil {
		return s.fail(StageConnect, err)
	}
	tlsConfig := s.c.tlsConfig()
	dial := s.c.dial
	if dial == nil {
		dial = (&net.Dialer{Timeout: s.timeout}).DialContext
	}
	addr := net.JoinHostPort(s.c.Host, strconv.Itoa(s.c.Port))
	s.log.Debug("smtp connect", "server", addr, "mode", s.c.Mode)
	dctx, cancel := context.WithTimeout(s.ctx, s.timeout)
	raw, err := dial(dctx, "tcp", addr)
	cancel()
	if err != nil {
		return s.fail(StageConnect, err)
	}
	s.log.Debug("smtp connected", "server", addr)
	defer raw.Close()
	stop := context.AfterFunc(s.ctx, func() { raw.Close() })
	defer stop()
	// Below TLS, so that the handshake is bounded too.
	s.conn = &limited{Conn: raw, left: readLimit}
	// Judged by where the connection goes, whatever the host is named.
	if s.c.Mode == ModePlain && !loopback(raw.RemoteAddr()) {
		return s.fail(StageConnect, configErr("plain text is for a loopback address only"))
	}

	s.step("")
	wire := s.conn
	if s.c.Mode == ModeTLS {
		secured := tls.Client(s.conn, tlsConfig)
		if err := secured.HandshakeContext(s.ctx); err != nil {
			return s.fail(StageTLS, err)
		}
		wire = secured
		s.step("")
	}
	if s.smtp, err = smtp.NewClient(wire, s.c.Host); err != nil {
		return s.fail(StageGreeting, err)
	}
	s.done(220)
	if err := s.transact(tlsConfig, sender, m, data); err != nil {
		s.quitAfter(err)
		return err
	}
	// The message is taken: what QUIT answers changes nothing.
	if code, _, err := s.cmd(221, "QUIT", "QUIT"); err == nil {
		s.done(code)
	}
	return nil
}

// quitAfter says goodbye after a refusal that left the conversation whole: a
// reply, or a fault the client found itself. Its answer changes nothing.
func (s *session) quitAfter(err error) {
	var r *Refusal
	if s.ctx.Err() != nil || !errors.As(err, &r) || r.Code == 0 && !errors.Is(err, errConfig) {
		return
	}
	s.timeout = min(s.timeout, quitTimeout)
	// Where AUTH failed, net/smtp has said it and closed already.
	_, _, _ = s.cmd(221, "QUIT", "QUIT")
}

// transact runs the conversation from EHLO to the reply to the message.
func (s *session) transact(tlsConfig *tls.Config, sender string, m Message, data []byte) error {
	hello := s.c.Hello
	if hello == "" {
		hello = domainOf(m.From)
	}
	s.step("EHLO " + hello)
	if err := s.smtp.Hello(hello); err != nil {
		return s.fail(StageEHLO, err)
	}
	s.done(250)

	if s.c.Mode == ModeSTARTTLS {
		if ok, _ := s.smtp.Extension("STARTTLS"); !ok {
			if err := s.heloOnly(hello, "STARTTLS"); err != nil {
				return err
			}
			return s.fail(StageSTARTTLS, configErr("the server does not offer STARTTLS"))
		}
		s.step("STARTTLS")
		if err := s.smtp.StartTLS(tlsConfig); err != nil {
			// The handshake runs with the EHLO that follows the 220.
			state, secured := s.smtp.TLSConnectionState()
			switch {
			case !secured:
				return s.fail(StageSTARTTLS, err)
			case !state.HandshakeComplete:
				return s.fail(StageTLS, err)
			}
			return s.fail(StageEHLO, err)
		}
		s.done(220)
		s.log.Debug("smtp", "client", "EHLO "+hello)
		s.done(250)
	}

	if s.c.User != "" {
		offered, mechanisms := s.smtp.Extension("AUTH")
		if !offered {
			if err := s.heloOnly(hello, "AUTH"); err != nil {
				return err
			}
		}
		auth, err := s.c.authFor(offered, mechanisms)
		if err != nil {
			return s.fail(StageAUTH, err)
		}
		s.step("") // AUTH's lines are in no log
		if err := s.smtp.Auth(auth); err != nil {
			return s.fail(StageAUTH, err)
		}
	}

	// Not smtp.Client.Mail, which asks for SMTPUTF8 wherever it is offered.
	code, _, err := s.cmd(250, "MAIL FROM:<"+sender+">", "MAIL FROM:<"+Mask(sender)+">")
	if err != nil {
		return s.fail(StageMAIL, err)
	}
	s.done(code)
	if code, _, err = s.cmd(25, "RCPT TO:<"+m.To+">", "RCPT TO:<"+Mask(m.To)+">"); err != nil {
		return s.fail(StageRCPT, err)
	}
	s.done(code)
	s.step("DATA")
	w, err := s.smtp.Data()
	if err != nil {
		return s.fail(StageDATA, err)
	}
	s.done(354)
	s.step("")
	if _, err := w.Write(data); err != nil {
		return s.fail(StageDATA, err)
	}
	s.deadline(s.final)
	if err := w.Close(); err != nil {
		return s.fail(StageDATA, err)
	}
	s.done(250)
	return nil
}

// heloOnly tells a server that lacks an extension from an EHLO that failed
// for now: net/smtp falls back to HELO, which offers nothing, after any
// failed EHLO. It asks again, and returns a temporary refusal unless the
// server refuses EHLO for good or answers it without the extension.
func (s *session) heloOnly(hello, extension string) error {
	_, reply, err := s.cmd(250, "EHLO "+hello, "EHLO "+hello)
	var refused *textproto.Error
	switch {
	case errors.As(err, &refused) && refused.Code >= 500:
		return nil
	case err != nil:
		return s.fail(StageEHLO, err)
	}
	for line := range strings.SplitSeq(reply, "\n") {
		if name, _, _ := strings.Cut(line, " "); strings.EqualFold(name, extension) {
			return s.fail(StageEHLO, errors.New("the server failed an EHLO it then took"))
		}
	}
	return nil
}

// errTooLong is the error of a server that sends more than readLimit.
var errTooLong = errors.New("the server sent more than 256 KiB")

// limited is a connection that is read left bytes far.
type limited struct {
	net.Conn
	left int
}

func (l *limited) Read(p []byte) (int, error) {
	if l.left <= 0 {
		return 0, errTooLong
	}
	n, err := l.Conn.Read(p[:min(len(p), l.left)])
	l.left -= n
	return n, err
}

// loopback reports whether an address is one of the loopback's, a mapped
// IPv4 one among them.
func loopback(a net.Addr) bool {
	ap, err := netip.ParseAddrPort(a.String())
	return err == nil && ap.Addr().Unmap().WithZone("").IsLoopback()
}

// tlsConfig verifies the server's certificate for its host, with TLS 1.2 at
// least, against the system's roots and the CA given, which Check has
// passed.
func (c *Client) tlsConfig() *tls.Config {
	cfg := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}
	if strings.TrimSpace(c.CA) == "" {
		return cfg
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		// The CA alone is trusted then: the check gets stricter, not looser.
		if c.Logger != nil {
			c.Logger.Warn("smtp: the system's certificates cannot be read", "error", err)
		}
		roots = x509.NewCertPool()
	}
	roots.AppendCertsFromPEM([]byte(c.CA))
	cfg.RootCAs = roots
	return cfg
}

// authFor picks the mechanism of those the server offers: PLAIN, else
// LOGIN. Each is a smtp.Auth, the interface another mechanism joins by.
func (c *Client) authFor(offered bool, mechanisms string) (smtp.Auth, error) {
	has := func(name string) bool {
		for _, m := range strings.Fields(mechanisms) {
			if strings.EqualFold(m, name) {
				return true
			}
		}
		return false
	}
	// Plain mode has been held to the loopback by then.
	clear := c.Mode == ModePlain
	switch {
	case offered && has("PLAIN"):
		return &plainAuth{user: c.User, password: c.Password, clear: clear}, nil
	case offered && has("LOGIN"):
		return &loginAuth{user: c.User, password: c.Password, clear: clear}, nil
	}
	return nil, configErr("the server offers neither AUTH PLAIN nor LOGIN")
}

// safeFor refuses to give a password to a connection without TLS, unless
// clear says that it is the plain mode's to the loopback.
func safeFor(server *smtp.ServerInfo, clear bool) error {
	if !server.TLS && !clear {
		return configErr("no password goes over a connection without TLS")
	}
	return nil
}

// plainAuth is AUTH PLAIN (RFC 4616). Unlike smtp.PlainAuth it takes the
// plain mode's loopback whatever the host is named.
type plainAuth struct {
	user, password string
	clear          bool
}

func (a *plainAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if err := safeFor(server, a.clear); err != nil {
		return "", nil, err
	}
	return "PLAIN", []byte("\x00" + a.user + "\x00" + a.password), nil
}

func (a *plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, configErr("the server asks for more than AUTH PLAIN gives")
	}
	return nil, nil
}

// loginAuth is AUTH LOGIN: the server asks for the user, then the password.
type loginAuth struct {
	user, password string
	clear          bool
	asked          int
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if err := safeFor(server, a.clear); err != nil {
		return "", nil, err
	}
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	a.asked++
	switch a.asked {
	case 1:
		return []byte(a.user), nil
	case 2:
		return []byte(a.password), nil
	}
	return nil, configErr("the server asks for more than AUTH LOGIN gives")
}

// fail makes the Refusal of a failure at a stage, and logs it.
func (s *session) fail(stage Stage, err error) error {
	r := &Refusal{Stage: stage}
	var reply *textproto.Error
	var garbled textproto.ProtocolError
	switch {
	case errors.As(err, &reply):
		r.Code = reply.Code
		first, _, _ := strings.Cut(reply.Msg, "\n")
		r.Line = s.clean(first)
	case errors.As(err, &garbled):
		r.Line = s.clean(err.Error())
		r.cause = errors.New(r.Line)
	default:
		r.Line = s.clean(err.Error())
		r.cause = err
	}
	switch {
	case s.ctx.Err() != nil:
		r.kind, r.cause = Temporary, s.ctx.Err()
	case r.Code >= 500 && (stage == StageRCPT || stage == StageDATA):
		r.kind = MailFault
	case r.Code >= 500:
		r.kind = ConfigFault
	case r.Code != 0:
		r.kind = Temporary
	case errors.Is(err, errConfig):
		r.kind = ConfigFault
	case stage == StageTLS && !timedOut(err) && !dropped(err):
		r.kind = ConfigFault
	}
	s.log.Debug("smtp refused", "stage", r.Stage, "code", r.Code, "line", r.Line, "kind", r.kind.String())
	return r
}

// timedOut reports whether err is a deadline passed.
func timedOut(err error) bool {
	var ne net.Error
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) && ne.Timeout()
}

// The errnos Windows gives a connection aborted or reset, which package
// syscall does not name there.
const (
	wsaeConnAborted = syscall.Errno(10053)
	wsaeConnReset   = syscall.Errno(10054)
)

// dropped reports whether err is a connection the other side or the network
// cut off, which says nothing of the settings.
func dropped(err error) bool {
	for _, cut := range []error{io.EOF, io.ErrUnexpectedEOF, syscall.ECONNRESET, syscall.ECONNABORTED, syscall.EPIPE, wsaeConnAborted, wsaeConnReset} {
		if errors.Is(err, cut) {
			return true
		}
	}
	return false
}

// clean makes a line that may be shown: the password, as it is and as AUTH
// sends it, taken out, addresses masked, control characters and bytes that
// are not UTF-8 dropped, at most 200 bytes.
func (s *session) clean(line string) string {
	if p := s.c.Password; p != "" {
		for _, secret := range []string{
			base64.StdEncoding.EncodeToString([]byte("\x00" + s.c.User + "\x00" + p)),
			base64.StdEncoding.EncodeToString([]byte(p)),
			p,
		} {
			line = strings.ReplaceAll(line, secret, "***")
		}
	}
	line = OneLine(maskText(line), len(line)+1)
	if len(line) > maxLine {
		cut := maxLine
		for cut > 0 && !utf8.RuneStart(line[cut]) {
			cut--
		}
		line = line[:cut]
	}
	return line
}
