// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"log/slog"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

const (
	testUser     = "sender@example.org"
	testPassword = "correct-horse-battery" // a placeholder
)

// client is a client of the fake s, which it verifies by s's certificate.
func client(s *smtpfake.Server, mode Mode) *Client {
	return &Client{Host: "localhost", Port: s.Port(), Mode: mode, User: testUser, Password: testPassword, CA: s.CA()}
}

// message is a mail from the sender to a recipient.
func message() Message {
	return Message{FromName: "Massimo", From: "massimo@example.org", To: "user@example.org", Subject: "Hello", Body: "One line.\n"}
}

// refused sends and returns the Refusal the send must end with.
func refused(t *testing.T, ctx context.Context, c *Client) *Refusal {
	t.Helper()
	err := c.Send(ctx, "", message())
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("Send: %v, want a refusal", err)
	}
	return r
}

func checkRefusal(t *testing.T, r *Refusal, stage Stage, code int, kind Kind) {
	t.Helper()
	if r.Stage != stage || r.Code != code || r.Kind() != kind {
		t.Errorf("refusal %v (%s): stage %s code %d, want stage %s code %d kind %s", r, r.Kind(), r.Stage, r.Code, stage, code, kind)
	}
}

func TestSend(t *testing.T) {
	for _, c := range []struct {
		name       string
		mode       Mode
		mechanisms []string
		auth       string
	}{
		{"STARTTLS and PLAIN", ModeSTARTTLS, []string{"PLAIN", "LOGIN"}, "AUTH PLAIN "},
		{"STARTTLS and LOGIN", ModeSTARTTLS, []string{"LOGIN"}, "AUTH LOGIN"},
		{"implicit TLS and PLAIN", ModeTLS, []string{"PLAIN"}, "AUTH PLAIN "},
		{"implicit TLS and LOGIN", ModeTLS, []string{"login"}, "AUTH LOGIN"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := smtpfake.Start(t, smtpfake.Options{ImplicitTLS: c.mode == ModeTLS, Mechanisms: c.mechanisms, User: testUser, Password: testPassword})
			if err := client(s, c.mode).Send(t.Context(), "", message()); err != nil {
				t.Fatal(err)
			}
			got := s.Messages()
			if len(got) != 1 || got[0].From != "massimo@example.org" || len(got[0].To) != 1 || got[0].To[0] != "user@example.org" || !got[0].TLS {
				t.Fatalf("messages %+v", got)
			}
			s.Lines.Has(t, 0, c.auth, func(l string) bool { return strings.HasPrefix(l, c.auth) })
			s.Lines.Has(t, 0, "QUIT", func(l string) bool { return l == "QUIT" })
		})
	}
}

func TestSendPlainOnLoopback(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{NoSTARTTLS: true})
	c := client(s, ModePlain)
	c.Host, c.CA = "127.0.0.1", ""
	if err := c.Send(t.Context(), "", message()); err != nil {
		t.Fatal(err)
	}
	if got := s.Messages(); len(got) != 1 || got[0].TLS {
		t.Fatalf("messages %+v", got)
	}
}

// elsewhere is a connection that says it goes to another address.
type elsewhere struct {
	net.Conn
	addr net.Addr
}

func (e elsewhere) RemoteAddr() net.Addr { return e.addr }

// Plain mode is judged by where the connection goes, not by the host's name:
// localhost resolving elsewhere sends nothing.
func TestPlainRefusedElsewhere(t *testing.T) {
	for _, host := range []string{"localhost", "127.0.0.1"} {
		t.Run(host, func(t *testing.T) {
			s := smtpfake.Start(t, smtpfake.Options{NoSTARTTLS: true})
			c := client(s, ModePlain)
			c.Host = host
			c.dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
				conn, err := (&net.Dialer{}).DialContext(ctx, network, addr)
				return elsewhere{conn, &net.TCPAddr{IP: net.ParseIP("192.0.2.7"), Port: s.Port()}}, err
			}
			checkRefusal(t, refused(t, t.Context(), c), StageConnect, 0, ConfigFault)
			if n := s.Lines.Count(0, nil); n != 0 {
				t.Errorf("%d lines sent", n)
			}
		})
	}
}

func TestLoopback(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:25": true, "127.5.5.5:25": true, "[::1]:25": true, "[::ffff:127.0.0.1]:25": true,
		"192.0.2.1:25": false, "[2001:db8::1]:25": false, "[::ffff:192.0.2.1]:25": false, "0.0.0.0:25": false,
	} {
		a, err := net.ResolveTCPAddr("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		if got := loopback(a); got != want {
			t.Errorf("loopback(%s) = %t, want %t", addr, got, want)
		}
	}
}

func TestSTARTTLSRequired(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{NoSTARTTLS: true})
	checkRefusal(t, refused(t, t.Context(), client(s, ModeSTARTTLS)), StageSTARTTLS, 0, ConfigFault)
	s.Lines.HasNot(t, 0, "a line past EHLO", func(l string) bool { return !strings.HasPrefix(l, "EHLO") && l != "QUIT" })
}

func TestCertificate(t *testing.T) {
	for _, mode := range []Mode{ModeSTARTTLS, ModeTLS} {
		t.Run(string(mode), func(t *testing.T) {
			for _, c := range []struct {
				name  string
				maxal uint16
				set   func(*Client)
			}{
				{"unknown certificate", 0, func(c *Client) { c.CA = "" }},
				{"another host name", 0, func(c *Client) { c.Host = "127.0.0.1" }},
				{"TLS 1.1", tls.VersionTLS11, func(*Client) {}},
				{"CA is no certificate", 0, func(c *Client) { c.CA = "not a certificate" }},
			} {
				t.Run(c.name, func(t *testing.T) {
					s := smtpfake.Start(t, smtpfake.Options{ImplicitTLS: mode == ModeTLS, MaxTLS: c.maxal})
					cl := client(s, mode)
					c.set(cl)
					r := refused(t, t.Context(), cl)
					stage := StageTLS
					if c.name == "CA is no certificate" {
						stage = StageConnect
					}
					checkRefusal(t, r, stage, 0, ConfigFault)
					s.Lines.HasNot(t, 0, "AUTH or MAIL", func(l string) bool { return strings.HasPrefix(l, "AUTH") || strings.HasPrefix(l, "MAIL") })
				})
			}
		})
	}
}

func TestRefusalStages(t *testing.T) {
	for _, c := range []struct {
		step  smtpfake.Step
		reply string
		stage Stage
		code  int
		kind  Kind
	}{
		{smtpfake.Greeting, "554 no service", StageGreeting, 554, ConfigFault},
		{smtpfake.Greeting, "421 busy", StageGreeting, 421, Temporary},
		{smtpfake.EHLO, "550 who are you", StageEHLO, 550, ConfigFault},
		{smtpfake.EHLO, "451 later", StageEHLO, 451, Temporary},
		{smtpfake.STARTTLS, "501 no", StageSTARTTLS, 501, ConfigFault},
		{smtpfake.STARTTLS, "454 not now", StageSTARTTLS, 454, Temporary},
		{smtpfake.AUTH, "535 5.7.8 bad credentials", StageAUTH, 535, ConfigFault},
		{smtpfake.AUTH, "454 4.7.0 later", StageAUTH, 454, Temporary},
		{smtpfake.MAIL, "553 sender refused", StageMAIL, 553, ConfigFault},
		{smtpfake.MAIL, "451 later", StageMAIL, 451, Temporary},
		{smtpfake.RCPT, "550 5.1.1 no such user", StageRCPT, 550, MailFault},
		{smtpfake.RCPT, "450 mailbox busy", StageRCPT, 450, Temporary},
		{smtpfake.DATA, "554 no", StageDATA, 554, MailFault},
		{smtpfake.DATA, "451 later", StageDATA, 451, Temporary},
		{smtpfake.End, "552 too much", StageDATA, 552, MailFault},
		{smtpfake.End, "452 full", StageDATA, 452, Temporary},
	} {
		t.Run(string(c.step)+" "+c.reply[:3], func(t *testing.T) {
			replies := map[smtpfake.Step]string{c.step: c.reply}
			if c.step == smtpfake.EHLO {
				replies[smtpfake.HELO] = c.reply
			}
			s := smtpfake.Start(t, smtpfake.Options{Replies: replies})
			r := refused(t, t.Context(), client(s, ModeSTARTTLS))
			checkRefusal(t, r, c.stage, c.code, c.kind)
			if r.Line != c.reply[4:] {
				t.Errorf("line %q, want %q", r.Line, c.reply[4:])
			}
			if len(s.Messages()) != 0 {
				t.Error("a message was taken")
			}
			quit := func(l string) bool { return l == "QUIT" }
			if c.stage == StageGreeting {
				s.Lines.HasNot(t, 0, "QUIT", quit)
			} else {
				s.Lines.Has(t, 0, "QUIT", quit)
			}
		})
	}
}

func TestAuthRefused(t *testing.T) {
	t.Run("wrong password", func(t *testing.T) {
		s := smtpfake.Start(t, smtpfake.Options{User: testUser, Password: "another"})
		checkRefusal(t, refused(t, t.Context(), client(s, ModeSTARTTLS)), StageAUTH, 535, ConfigFault)
	})
	t.Run("no mechanism offered", func(t *testing.T) {
		s := smtpfake.Start(t, smtpfake.Options{Mechanisms: []string{}})
		checkRefusal(t, refused(t, t.Context(), client(s, ModeSTARTTLS)), StageAUTH, 0, ConfigFault)
	})
	t.Run("no user, no AUTH", func(t *testing.T) {
		s := smtpfake.Start(t, smtpfake.Options{Mechanisms: []string{}})
		c := client(s, ModeSTARTTLS)
		c.User, c.Password = "", ""
		if err := c.Send(t.Context(), "", message()); err != nil {
			t.Fatal(err)
		}
		s.Lines.HasNot(t, 0, "AUTH", func(l string) bool { return strings.HasPrefix(l, "AUTH") })
	})
}

func TestConnectRefused(t *testing.T) {
	_, port, err := net.SplitHostPort(testkit.RefusedAddr(t))
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{Host: "127.0.0.1", Port: n, Mode: ModePlain}
	checkRefusal(t, refused(t, t.Context(), c), StageConnect, 0, Temporary)
}

// A server that stops answering ends a send at the step's deadline.
func TestDeadline(t *testing.T) {
	for _, c := range []struct {
		step  smtpfake.Step
		stage Stage
	}{
		{smtpfake.Greeting, StageGreeting},
		{smtpfake.EHLO, StageEHLO},
		{smtpfake.STARTTLS, StageSTARTTLS},
		{smtpfake.AUTH, StageAUTH},
		{smtpfake.MAIL, StageMAIL},
		{smtpfake.RCPT, StageRCPT},
		{smtpfake.DATA, StageDATA},
		{smtpfake.End, StageDATA},
	} {
		t.Run(string(c.step), func(t *testing.T) {
			s := smtpfake.Start(t, smtpfake.Options{Hold: c.step})
			testkit.Cleanup(t, s.Gate.Hold())
			cl := client(s, ModeSTARTTLS)
			cl.Timeout = testkit.Scale(300 * time.Millisecond)
			if c.step == smtpfake.End {
				// The final reply has a timeout of its own.
				cl.FinalTimeout, cl.Timeout = cl.Timeout, 0
			}
			r := refused(t, t.Context(), cl)
			checkRefusal(t, r, c.stage, 0, Temporary)
			if !errors.Is(r, os.ErrDeadlineExceeded) {
				t.Errorf("%v is no deadline passed", r)
			}
		})
	}
}

// The reply to the final dot is waited for past the step's timeout, until
// the context ends.
func TestFinalReplyOutlastsSteps(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{Hold: smtpfake.End})
	testkit.Cleanup(t, s.Gate.Hold())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := client(s, ModeSTARTTLS)
	c.Timeout = testkit.Scale(time.Second)
	done := make(chan error, 1)
	go func() { done <- c.Send(ctx, "", message()) }()
	s.Gate.Held(t, "the final reply held")
	held := time.Now()
	testkit.Never(t, "the send ended", func() bool { return len(done) > 0 }, func() bool { return time.Since(held) > c.Timeout*3/2 })
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Send: %v, want the context's end", err)
	}
}

// Each step has its own time: a send longer than one step's timeout passes.
func TestStepsTimedSeparately(t *testing.T) {
	timeout := testkit.Scale(time.Second)
	s := smtpfake.Start(t, smtpfake.Options{Delay: timeout / 5})
	c := client(s, ModeSTARTTLS)
	c.Timeout, c.FinalTimeout = timeout, timeout
	start := time.Now()
	if err := c.Send(t.Context(), "", message()); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took <= timeout {
		t.Errorf("the send took %s, within one step's %s", took, timeout)
	}
}

// silent is a client of a listener that takes a connection and says nothing.
func silent(t *testing.T) *Client {
	t.Helper()
	port := testkit.Listen(t).Addr().(*net.TCPAddr).Port
	return &Client{Host: "127.0.0.1", Port: port, Mode: ModeTLS, Timeout: testkit.Scale(300 * time.Millisecond)}
}

func TestHandshakeDeadline(t *testing.T) {
	checkRefusal(t, refused(t, t.Context(), silent(t)), StageTLS, 0, Temporary)
}

// A connection cut at the handshake is tried again; what is no TLS is the
// settings' fault.
func TestHandshakeFailure(t *testing.T) {
	for _, mode := range []Mode{ModeSTARTTLS, ModeTLS} {
		t.Run(string(mode)+" dropped", func(t *testing.T) {
			s := smtpfake.Start(t, smtpfake.Options{ImplicitTLS: mode == ModeTLS, DropTLS: true})
			checkRefusal(t, refused(t, t.Context(), client(s, mode)), StageTLS, 0, Temporary)
		})
	}
	t.Run("a server that speaks in clear", func(t *testing.T) {
		s := smtpfake.Start(t, smtpfake.Options{})
		r := refused(t, t.Context(), client(s, ModeTLS))
		checkRefusal(t, r, StageTLS, 0, ConfigFault)
		var header tls.RecordHeaderError
		if !errors.As(r, &header) {
			t.Errorf("%v is no record header's error", r)
		}
	})
}

func TestEndlessReply(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.Greeting: "220 " + strings.Repeat("x", 2*readLimit)}})
	r := refused(t, t.Context(), client(s, ModeSTARTTLS))
	checkRefusal(t, r, StageGreeting, 0, Temporary)
	if !errors.Is(r, errTooLong) {
		t.Errorf("%v is not the read limit", r)
	}
}

// A 4xx to EHLO is temporary even where HELO is then taken; a server that
// knows no EHLO offers no STARTTLS.
func TestEHLOFallback(t *testing.T) {
	for _, c := range []struct {
		reply string
		stage Stage
		code  int
		kind  Kind
	}{
		{"451 later", StageEHLO, 451, Temporary},
		{"502 not implemented", StageSTARTTLS, 0, ConfigFault},
	} {
		s := smtpfake.Start(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.EHLO: c.reply}})
		checkRefusal(t, refused(t, t.Context(), client(s, ModeSTARTTLS)), c.stage, c.code, c.kind)
		s.Lines.Has(t, 0, "HELO", func(l string) bool { return strings.HasPrefix(l, "HELO ") })
	}
}

// The envelope asks for no SMTPUTF8, offered or not.
func TestNoSMTPUTF8(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{Extensions: []string{"SMTPUTF8"}})
	if err := client(s, ModeSTARTTLS).Send(t.Context(), "", message()); err != nil {
		t.Fatal(err)
	}
	mail := s.Lines.Since(0, func(l string) bool { return strings.HasPrefix(l, "MAIL") })
	if len(mail) != 1 || mail[0] != "MAIL FROM:<massimo@example.org>" {
		t.Errorf("sent %q", mail)
	}
}

func TestDots(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	m := message()
	m.Body = "a\n.\nb\n.x\n..\n"
	if err := client(s, ModeSTARTTLS).Send(t.Context(), "", m); err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(s.Messages()[0].Data, "\r\n\r\n")
	if want := "a\r\n.\r\nb\r\n.x\r\n..\r\n"; body != want {
		t.Errorf("body %q, want %q", body, want)
	}
}

// No password goes over a connection that is neither TLS nor the plain
// mode's.
func TestAuthNeedsSafety(t *testing.T) {
	for _, a := range []smtp.Auth{&plainAuth{password: testPassword}, &loginAuth{password: testPassword}} {
		if _, first, err := a.Start(&smtp.ServerInfo{}); err == nil || first != nil {
			t.Errorf("%T gave %q, %v", a, first, err)
		}
		if _, _, err := a.Start(&smtp.ServerInfo{TLS: true}); err != nil {
			t.Errorf("%T over TLS: %v", a, err)
		}
	}
}

func TestTLSConfig(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	c := client(s, ModeSTARTTLS)
	cfg := c.tlsConfig()
	if cfg.MinVersion != tls.VersionTLS12 || cfg.ServerName != "localhost" || cfg.InsecureSkipVerify {
		t.Errorf("config: %+v", cfg)
	}
	system, err := x509.SystemCertPool()
	if err != nil {
		t.Skipf("no system roots here: %v", err)
	}
	system.AppendCertsFromPEM([]byte(c.CA))
	alone := x509.NewCertPool()
	alone.AppendCertsFromPEM([]byte(c.CA))
	if !cfg.RootCAs.Equal(system) || cfg.RootCAs.Equal(alone) {
		t.Error("the CA does not add to the system's roots")
	}
}

func TestCheck(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	if err := client(s, ModeSTARTTLS).Check(); err != nil {
		t.Fatal(err)
	}
	if err := CheckCA(""); err != nil {
		t.Error(err)
	}
	if CheckCA("not a certificate") == nil {
		t.Error("CheckCA took what is no certificate")
	}
	for name, set := range map[string]func(*Client){
		"mode": func(c *Client) { c.Mode = "ssl" },
		"host": func(c *Client) { c.Host = "" },
		"port": func(c *Client) { c.Port = 0 },
		"CA":   func(c *Client) { c.CA = "not a certificate" },
		"EHLO": func(c *Client) { c.Hello = "a\r\nRSET" },
	} {
		c := client(s, ModeSTARTTLS)
		set(c)
		if c.Check() == nil {
			t.Errorf("%s: passed", name)
		}
		checkRefusal(t, refused(t, t.Context(), c), StageConnect, 0, ConfigFault)
	}
	if n := s.Lines.Count(0, nil); n != 0 {
		t.Errorf("%d lines sent", n)
	}
}

func TestAuthNeedsTLS(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{AuthNeedsTLS: true, User: testUser, Password: testPassword})
	if err := client(s, ModeSTARTTLS).Send(t.Context(), "", message()); err != nil {
		t.Fatal(err)
	}
	c := client(s, ModePlain)
	c.Host, c.CA = "127.0.0.1", ""
	checkRefusal(t, refused(t, t.Context(), c), StageAUTH, 0, ConfigFault)
}

func TestCancel(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{Hold: smtpfake.MAIL})
	testkit.Cleanup(t, s.Gate.Hold())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := client(s, ModeSTARTTLS)
	done := make(chan error, 1)
	go func() { done <- c.Send(ctx, "", message()) }()
	s.Gate.Held(t, "the MAIL reply held")
	cancel()
	err := <-done
	var r *Refusal
	if !errors.As(err, &r) || r.Kind() != Temporary || !errors.Is(err, context.Canceled) {
		t.Fatalf("Send: %v, want a temporary refusal by the context", err)
	}
}

func TestEnvelopeSender(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	if err := client(s, ModeSTARTTLS).Send(t.Context(), "bounce+1@example.org", message()); err != nil {
		t.Fatal(err)
	}
	got := s.Messages()[0]
	if got.From != "bounce+1@example.org" || !strings.Contains(got.Data, "From: \"Massimo\" <massimo@example.org>\r\n") {
		t.Errorf("envelope %q, data %q", got.From, got.Data)
	}
}

func TestBadAddressSendsNothing(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	c := client(s, ModeSTARTTLS)
	for _, v := range []string{"user@example.org>\r\nRCPT TO:<x@example.org", "Name <user@example.org>", "usér@example.org"} {
		m := message()
		m.To = v
		if err := c.Send(t.Context(), "", m); !errors.Is(err, ErrBadAddress) {
			t.Errorf("recipient %q: %v", v, err)
		}
		if err := c.Send(t.Context(), v, message()); !errors.Is(err, ErrBadAddress) {
			t.Errorf("sender %q: %v", v, err)
		}
	}
	if n := s.Lines.Count(0, nil); n != 0 {
		t.Errorf("%d lines sent", n)
	}
}

// The Debug log holds no password, in any form AUTH sends it, no body and no
// unmasked address, neither in the conversation nor in a refusal that echoes
// them.
func TestDebugLog(t *testing.T) {
	plain := base64.StdEncoding.EncodeToString([]byte("\x00" + testUser + "\x00" + testPassword))
	b64 := base64.StdEncoding.EncodeToString([]byte(testPassword))
	secrets := []string{testPassword, b64, plain, "AUTH PLAIN", "AUTH LOGIN", "a secret body", "user@example.org", "massimo@example.org", "sender@example.org"}
	for _, c := range []struct {
		name    string
		options smtpfake.Options
		want    string
	}{
		{"sent", smtpfake.Options{}, "RCPT TO:<u***@example.org>"},
		{"sent by LOGIN", smtpfake.Options{Mechanisms: []string{"LOGIN"}}, "MAIL FROM:<m***@example.org>"},
		{"AUTH echoes", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.AUTH: "535 bad " + testPassword + " " + b64 + " " + plain + " for " + testUser}}, "s***@example.org"},
		{"RCPT echoes", smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: `550 <user@example.org>: "massimo"@example.org user@example.org, sorry`}}, "<u***@example.org>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := smtpfake.Start(t, c.options)
			var buf bytes.Buffer
			cl := client(s, ModeSTARTTLS)
			cl.Logger = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			m := message()
			m.Body = "a secret body\n"
			text := ""
			if err := cl.Send(t.Context(), "", m); err != nil {
				text = err.Error()
			}
			all := buf.String() + text
			for _, v := range secrets {
				if strings.Contains(all, v) {
					t.Errorf("%q in %s", v, all)
				}
			}
			if !strings.Contains(all, c.want) {
				t.Errorf("no %q in %s", c.want, all)
			}
		})
	}
}

func TestLongReplyCut(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: "550 " + strings.Repeat("é", 300)}})
	r := refused(t, t.Context(), client(s, ModeSTARTTLS))
	if len(r.Line) > maxLine || r.Line != strings.Repeat("é", maxLine/2) {
		t.Errorf("line of %d bytes: %q", len(r.Line), r.Line)
	}
}

// The Message-ID and EHLO name the sender's domain, never the host.
func TestNoHostName(t *testing.T) {
	s := smtpfake.Start(t, smtpfake.Options{})
	m := message()
	m.From = "massimo@massimo.example.org"
	if err := client(s, ModeSTARTTLS).Send(t.Context(), "", m); err != nil {
		t.Fatal(err)
	}
	s.Lines.Has(t, 0, "EHLO", func(l string) bool { return l == "EHLO massimo.example.org" })
	s.Lines.HasNot(t, 0, "another EHLO", func(l string) bool { return strings.HasPrefix(l, "EHLO ") && l != "EHLO massimo.example.org" })
	id := headerOf(t, s.Messages()[0].Data).Get("Message-Id")
	if !strings.HasSuffix(id, "@massimo.example.org>") {
		t.Errorf("Message-ID %q", id)
	}
}

func BenchmarkSend(b *testing.B) {
	s := smtpfake.Start(b, smtpfake.Options{User: testUser, Password: testPassword})
	c, m := client(s, ModeSTARTTLS), message()
	for b.Loop() {
		if err := c.Send(b.Context(), "", m); err != nil {
			b.Fatal(err)
		}
	}
}

// A CA text is kept as certificates alone, written anew; any other block, a
// broken one and a text without one are refused.
func TestCanonicalCA(t *testing.T) {
	t.Parallel()
	ca := smtpfake.Start(t, smtpfake.Options{}).CA()
	want := strings.TrimSpace(ca)
	for _, text := range []string{ca, "a comment\n" + ca + "\n\n", strings.ReplaceAll(ca, "\n", "\r\n")} {
		if got, err := CanonicalCA(text); err != nil || got != want {
			t.Errorf("%.40q: %v\n%s", text, err, got)
		}
	}
	if got, err := CanonicalCA(ca + ca); err != nil || got != want+"\n"+want {
		t.Errorf("two: %v", err)
	}
	if got, err := CanonicalCA(" \n"); err != nil || got != "" {
		t.Errorf("empty: %q %v", got, err)
	}
	key := "-----BEGIN PRIVATE KEY-----\nc2VjcmV0\n-----END PRIVATE KEY-----\n"
	for _, text := range []string{"text", key, ca + key, key + ca, ca + "-----BEGIN CERTIFICATE-----\nbroken", "-----BEGIN CERTIFICATE-----\nc2VjcmV0\n-----END CERTIFICATE-----\n"} {
		if got, err := CanonicalCA(text); err == nil || got != "" {
			t.Errorf("%.60q taken: %q", text, got)
		}
	}
}
