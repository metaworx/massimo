// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

const (
	mailPass  = "smtp-password-plain-1"
	mailTo    = "recipient@example.org"
	mailRoute = "/api/v1/mail"
	testRoute = "/api/v1/mail/test"
)

// mailBody is the settings that reach the fake smarthost s.
func mailBody(s *smtpfake.Server, password string) string {
	b, _ := json.Marshal(map[string]any{"on": true, "host": "localhost", "port": s.Port(), "mode": "starttls", "user": "massimo",
		"ca": s.CA(), "from": "massimo@example.org", "from_name": "Massimo", "password": password})
	return string(b)
}

// mailCall sends a request of the mail routes and returns its status and body.
func mailCall(t *testing.T, r *rig, method, path, token, body string) (int, mailView, string) {
	t.Helper()
	code, text := callAPI(t, r.ts, method, path, token, body)
	var v mailView
	if code == 200 {
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, text)
		}
	}
	return code, v, text
}

// sendTest sends a test mail to mailTo and returns how it went.
func sendTest(t *testing.T, r *rig) mailTestView {
	t.Helper()
	code, text := callAPI(t, r.ts, "POST", testRoute, "secret", `{"to":"`+mailTo+`"}`)
	var v mailTestView
	if err := json.Unmarshal([]byte(text), &v); code != 200 || err != nil {
		t.Fatalf("test mail: %d %s %v", code, text, err)
	}
	return v
}

// wantNothing fails where the text holds the password or the test mail's
// recipient, plain or as AUTH sends the password.
func wantNothing(t *testing.T, what, text string) {
	t.Helper()
	for _, secret := range []string{mailPass, base64.StdEncoding.EncodeToString([]byte(mailPass)),
		base64.StdEncoding.EncodeToString([]byte("\x00massimo\x00" + mailPass)), mailTo} {
		if strings.Contains(text, secret) {
			t.Errorf("%s holds %q", what, secret)
		}
	}
}

// The round trip of the settings and the test mail against the fake
// smarthost: GET says the password is set and never holds it, and neither
// it nor the recipient is in an audit row, a log line, the store's files or
// a command row.
func TestMailSettingsAndTestMail(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{User: "massimo", Password: mailPass})
	dir := t.TempDir()
	r := startServer(t, withLog(slog.LevelDebug), withOptions(storeOptions(t, dir, "secret")))

	code, v, text := mailCall(t, r, "GET", mailRoute, "secret", "")
	if code != 200 || v.Password != "none" || v.On || v.Port != 587 || v.Mode != "starttls" || v.PerHour != 30 || v.PerDay != 200 {
		t.Fatalf("defaults: %d %s", code, text)
	}
	code, v, text = mailCall(t, r, "PUT", mailRoute, "secret", mailBody(fake, mailPass))
	if code != 200 || v.Password != "set" || !v.On || v.Host != "localhost" || v.CA == "" {
		t.Fatalf("put: %d %s", code, text)
	}
	wantNothing(t, "PUT's answer", text)
	_, v, text = mailCall(t, r, "GET", mailRoute, "secret", "")
	if v.Password != "set" {
		t.Errorf("get: %s", text)
	}
	wantNothing(t, "GET's answer", text)

	// every field left out stays, the password too
	code, v, _ = mailCall(t, r, "PUT", mailRoute, "secret", `{"on":false}`)
	if code != 200 || v.On || v.Password != "set" || v.Host != "localhost" {
		t.Fatalf("a partial change: %d %+v", code, v)
	}
	// the test mail goes by the stored settings, switched off too
	if got := sendTest(t, r); !got.OK || got.Stage != "" || got.Line != "" {
		t.Fatalf("sent: %+v", got)
	}
	msgs := fake.Messages()
	if len(msgs) != 1 || msgs[0].From != "massimo@example.org" || len(msgs[0].To) != 1 || msgs[0].To[0] != mailTo || !msgs[0].TLS ||
		!strings.Contains(msgs[0].Data, "Subject: Massimo test mail") {
		t.Fatalf("messages: %+v", msgs)
	}

	// a key spelt with other capitals is the same field, and no row holds it
	mailCall(t, r, "PUT", mailRoute, "secret", `{"PassWord":"`+mailPass+`"}`)
	mailCall(t, r, "PUT", mailRoute, "secret", `{"password":"`+mailPass+`","port":0}`)
	callAPI(t, r.ts, "POST", testRoute, "secret", `{"To":"`+mailTo+`","host":"mail.example.org"}`)

	rows := auditRows(t, r.ts, "secret", "?limit=100")
	if len(rows) == 0 || rows[0].Action != "mail.test" || !strings.Contains(string(rows[0].Detail), `"…"`) {
		t.Errorf("audit: %+v", rows)
	}
	for _, row := range rows {
		wantNothing(t, "audit row "+row.Action, string(row.Detail)+row.Target)
	}
	_, logged := callAPI(t, r.ts, "GET", "/api/v1/log?limit=1000", "secret", "")
	wantNothing(t, "the log's API", logged)
	for _, rec := range r.log.Since(0, func(testkit.Record) bool { return true }) {
		wantNothing(t, "a log line", rec.Line)
	}
	for _, name := range []string{store.FileName, store.FileName + "-wal"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			wantNothing(t, name, string(b))
		}
	}
}

// A new host, port, mode, user or CA certificate without a new password
// leaves none stored.
func TestMailNewServerForgetsPassword(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{})
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	for _, change := range []string{`{"host":"mail.example.org"}`, `{"port":465}`, `{"mode":"tls"}`, `{"user":"another"}`, `{"ca":""}`} {
		if code, v, text := mailCall(t, r, "PUT", mailRoute, "secret", mailBody(fake, mailPass)); code != 200 || v.Password != "set" {
			t.Fatalf("set up: %d %s", code, text)
		}
		if code, v, text := mailCall(t, r, "PUT", mailRoute, "secret", change); code != 200 || v.Password != "none" {
			t.Errorf("%s: %d %s", change, code, text)
		}
		if code, v, _ := mailCall(t, r, "GET", mailRoute, "secret", ""); code != 200 || v.Password != "none" {
			t.Errorf("%s, stored: %+v", change, v)
		}
	}
}

// The row of a change holds what is stored, whatever the body looked like:
// a CA certificate makes it too long to be kept, and keys spelt twice show
// two values where one is stored. Nothing follows the object.
func TestMailAuditRowHoldsWhatIsStored(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{})
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	// stored returns the settings of the newest row.
	stored := func() map[string]any {
		t.Helper()
		rows := auditRows(t, r.ts, "secret", "?limit=1")
		if len(rows) != 1 || rows[0].Action != "mail.update" {
			t.Fatalf("audit: %+v", rows)
		}
		m, ok := detailOf(t, rows[0])["mail"].(map[string]any)
		if !ok {
			t.Fatalf("no stored settings in %s", rows[0].Detail)
		}
		return m
	}
	put := func(body string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", body); code != 200 {
			t.Fatalf("put %s: %d %s", body, code, text)
		}
	}
	long := strings.Repeat("a comment about this certificate\\n", 200)
	ca, _ := json.Marshal(fake.CA())
	put(`{"host":"one.example.org","password":"p","ca":"` + long + strings.Trim(string(ca), `"`) + `"}`)
	if m := stored(); m["host"] != "one.example.org" || m["password"] != "set" || len(fmt.Sprint(m["ca_sha256"])) != 64 {
		t.Errorf("a long body: %v", m)
	}
	put(`{"on":true}`)
	if m := stored(); m["password"] != "kept" || m["on"] != true {
		t.Errorf("kept: %v", m)
	}
	put(`{"host":"two.example.org","HOST":"three.example.org"}`)
	if m := stored(); m["host"] != "three.example.org" || m["password"] != "cleared" {
		t.Errorf("a key twice: %v", m)
	}
	put(`{"port":25}`)
	if m := stored(); m["password"] != "none" || m["port"] != float64(25) {
		t.Errorf("none: %v", m)
	}
	for _, body := range []string{`{"host":"four.example.org"} {"host":"five.example.org"}`, `{"host":"four.example.org"}x`} {
		if code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", body); code != 400 {
			t.Errorf("%s: %d %s", body, code, text)
		}
	}
	if _, v, _ := mailCall(t, r, "GET", mailRoute, "secret", ""); v.Host != "three.example.org" {
		t.Errorf("stored after trailing data: %q", v.Host)
	}
}

// The CA text is kept as certificates alone, written anew: a private key
// pasted beside one is stored, answered and audited nowhere, and the same
// certificate with other white space is the same server.
func TestMailCAKeptCanonical(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{})
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	key := "-----BEGIN PRIVATE KEY-----\\nc2VjcmV0LWtleS1ieXRlcw==\\n-----END PRIVATE KEY-----\\n"
	quoted := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	for _, ca := range []string{quoted(fake.CA())[:len(quoted(fake.CA()))-1] + key + `"`, `"` + key + `"`,
		quoted(fake.CA())[:len(quoted(fake.CA()))-1] + `-----BEGIN CERTIFICATE-----\\nbroken"`} {
		code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", `{"ca":`+ca+`}`)
		if code != 400 || answerCode(text) != "mail_bad_value" {
			t.Errorf("%.60s: %d %s", ca, code, text)
		}
	}
	for _, row := range auditRows(t, r.ts, "secret", "?limit=100") {
		if strings.Contains(string(row.Detail), "c2VjcmV0") {
			t.Errorf("audit holds the key: %s", row.Detail)
		}
	}
	_, v, text := mailCall(t, r, "PUT", mailRoute, "secret", `{"host":"localhost","password":"p","ca":`+quoted("a note\n"+fake.CA())+`}`)
	want := strings.TrimSpace(fake.CA())
	if v.CA != want || v.Password != "set" {
		t.Fatalf("stored: %s", text)
	}
	spaced := "\n\n  \n" + strings.ReplaceAll(fake.CA(), "\n", "\r\n") + "\n\n"
	if _, v, text = mailCall(t, r, "PUT", mailRoute, "secret", `{"ca":`+quoted(spaced)+`}`); v.CA != want || v.Password != "set" {
		t.Errorf("other white space: %s", text)
	}
}

// A password that does not open, or a settings row written past SetMail, is
// lost: the answer says so and the test mail sends nothing.
func TestMailPasswordLost(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{})
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	mailCall(t, r, "PUT", mailRoute, "secret", mailBody(fake, mailPass))
	m, _, err := r.s.opts.Store.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m.Host = "127.0.0.1"
	if err := r.s.opts.Store.SetSetting(t.Context(), store.MailKey, m); err != nil {
		t.Fatal(err)
	}
	if _, v, text := mailCall(t, r, "GET", mailRoute, "secret", ""); v.Password != "lost" {
		t.Errorf("get: %s", text)
	}
	code, text := callAPI(t, r.ts, "POST", testRoute, "secret", `{"to":"x@example.org"}`)
	if code != 409 || answerCode(text) != "mail_password_lost" || len(fake.Messages()) != 0 {
		t.Errorf("test mail: %d %s", code, text)
	}
	// a change that leaves the password says it is lost, not kept
	mailCall(t, r, "PUT", mailRoute, "secret", `{"on":false}`)
	rows := auditRows(t, r.ts, "secret", "?limit=1")
	if len(rows) != 1 || !strings.Contains(string(rows[0].Detail), `"password": "lost"`) {
		t.Errorf("audit: %+v", rows)
	}
}

// A smarthost that says nothing ends the send within its deadline, the
// stage named and no line; the line of what is no SMTP reply is logged at
// the debug level alone.
func TestMailTestSilentSmarthost(t *testing.T) {
	t.Parallel()
	silent := smtpfake.Start(t, smtpfake.Options{Hold: smtpfake.Greeting})
	testkit.Cleanup(t, silent.Gate.Hold())
	r := startServer(t, withLog(slog.LevelDebug), withOptions(storeOptions(t, t.TempDir(), "secret")))
	// The deadline is the test's to end, once the client has connected and
	// the greeting is held: no time of the test's passes for the dial.
	var bound time.Duration
	var end context.CancelFunc
	r.s.mailSendContext = func(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(parent)
		bound, end = d, cancel
		return ctx, cancel
	}
	mailCall(t, r, "PUT", mailRoute, "secret", mailBody(silent, mailPass))
	sent := make(chan mailTestView, 1)
	go func() {
		var v mailTestView
		rec := sendFrom(r.s, "POST", testRoute, "192.0.2.1:4000", "secret", `{"to":"`+mailTo+`"}`)
		if err := json.Unmarshal(rec.Body.Bytes(), &v); rec.Code != 200 || err != nil {
			t.Errorf("test mail: %d %s %v", rec.Code, rec.Body, err)
		}
		sent <- v
	}()
	silent.Gate.Held(t, "the greeting to be held")
	r.log.Await(t, 0, "the client to have connected", testkit.Msg("smtp connected"))
	end()
	got := <-sent
	if bound != mailTestDeadline {
		t.Errorf("bounded by %s, want %s", bound, mailTestDeadline)
	}
	if got.OK || got.Stage != "greeting" || got.Line != "" {
		t.Errorf("silent: %+v", got)
	}
	warned := false
	for _, rec := range r.log.Since(0, func(rec testkit.Record) bool { return strings.Contains(rec.Line, "test mail not sent") }) {
		if strings.Contains(rec.Line, "stage=greeting") {
			warned = true
			if strings.Contains(rec.Line, "line=") {
				t.Errorf("the line above debug: %s", rec.Line)
			}
		}
	}
	if !warned {
		t.Error("no warning")
	}
}

// The values the server does not take, naming the field.
func TestMailBadValues(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	for field, body := range map[string]string{
		"host": `{"host":"smtp://mail.example.org"}`, "port": `{"port":65536}`, "mode": `{"mode":"ssl"}`, "user": `{"user":"a\nb"}`,
		"ca": `{"ca":"not a certificate"}`, "from_name": `{"from_name":"a\rb"}`, "from": `{"from":"Massimo <massimo@example.org>"}`,
		"reply_to": `{"reply_to":"nobody"}`, "per_hour": `{"per_hour":0}`, "per_day": `{"per_day":-1}`,
		"password": `{"password":"` + strings.Repeat("x", 256) + `"}`,
	} {
		code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", body)
		var e struct {
			Code   string            `json:"code"`
			Params map[string]string `json:"params"`
		}
		if json.Unmarshal([]byte(text), &e); code != 400 || e.Code != "mail_bad_value" || e.Params["field"] != field {
			t.Errorf("%s: %d %s", field, code, text)
		}
	}
	for _, body := range []string{`{"server":"x"}`, `[]`, `{"on":"yes"}`, `{`} {
		if code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", body); code != 400 {
			t.Errorf("%s: %d %s", body, code, text)
		}
	}
}

// The answer of a test mail carries the reply's code and first line where
// the smarthost answered, addresses masked, and no line where it did not:
// a refused connection and a server that speaks no SMTP.
func TestMailTestAnswer(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	put := func(body string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", mailRoute, "secret", body); code != 200 {
			t.Fatalf("put: %d %s", code, text)
		}
	}
	refusing := smtpfake.Start(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.RCPT: "550 5.1.1 " + mailTo + " is unknown here"}})
	put(mailBody(refusing, mailPass))
	got := sendTest(t, r)
	if got.OK || got.Stage != "RCPT" || got.Code != 550 || !strings.Contains(got.Line, "r***@example.org") || strings.Contains(got.Line, mailTo) {
		t.Errorf("refused: %+v", got)
	}
	noise := smtpfake.Start(t, smtpfake.Options{Replies: map[smtpfake.Step]string{smtpfake.Greeting: "hello, this is a banner"}})
	put(mailBody(noise, mailPass))
	if got = sendTest(t, r); got.OK || got.Stage != "greeting" || got.Code != 0 || got.Line != "" {
		t.Errorf("no SMTP: %+v", got)
	}
	_, port, _ := strings.Cut(testkit.RefusedAddr(t), ":")
	n, _ := strconv.Atoi(port)
	put(`{"port":` + strconv.Itoa(n) + `,"user":""}`)
	if got = sendTest(t, r); got.OK || got.Stage != "connect" || got.Line != "" {
		t.Errorf("refused connection: %+v", got)
	}
}

// The test mail names no server, needs a smarthost, a sender and the
// password of a user, takes one plain address, and is limited to 5 in 10
// minutes, refusals before a send not counted.
func TestMailTestLimits(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	fake := smtpfake.Start(t, smtpfake.Options{})
	send := func(body string, code int, refusal string) {
		t.Helper()
		got, text := callAPI(t, r.ts, "POST", testRoute, "secret", body)
		if got != code || refusal != "" && answerCode(text) != refusal {
			t.Errorf("%s: %d %s, want %d %s", body, got, text, code, refusal)
		}
	}
	to := `{"to":"` + mailTo + `"}`
	send(to, 409, "mail_not_set_up")
	mailCall(t, r, "PUT", mailRoute, "secret", mailBody(fake, ""))
	send(to, 409, "mail_password_missing")
	mailCall(t, r, "PUT", mailRoute, "secret", `{"password":"p"}`)
	send(`{"to":"two@example.org, three@example.org"}`, 400, "mail_address_bad")
	send(`{"to":"x@example.org","host":"other.example.org"}`, 400, "")
	send(`{"to":"x@example.org","port":25}`, 400, "")
	for range mailTestBurst {
		send(to, 200, "")
	}
	resp, text := testkit.Request(t, r.ts.URL, "POST", testRoute, "secret", to)
	if resp.StatusCode != 429 || answerCode(text) != "mail_test_limit" || resp.Header.Get("Retry-After") != "600" {
		t.Errorf("the sixth: %d %s %q", resp.StatusCode, text, resp.Header.Get("Retry-After"))
	}
	if n := len(fake.Messages()); n != mailTestBurst {
		t.Errorf("%d mails, want %d", n, mailTestBurst)
	}
}

// The routes are the owner's alone: no other role, no integration, not even
// acting for the owner, and no limited session; a role cannot be given mail.
func TestMailOwnerAlone(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	ctx := t.Context()
	manager := userToken(t, st, "mona", store.RoleManager)
	routes := [][3]string{{"GET", mailRoute, ""}, {"PUT", mailRoute, `{"on":false}`}, {"POST", testRoute, `{"to":"x@example.org"}`}}
	refused := func(what, token string, h map[string]string) {
		t.Helper()
		for _, rt := range routes {
			resp, text := callWith(t, r.ts, rt[0], rt[1], token, rt[2], h)
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("%s: %s %s: %d %s", what, rt[0], rt[1], resp.StatusCode, text)
			}
		}
	}
	refused("a manager", manager, nil)
	integ, key := registerHA(t, st, []string{"read", "setpoint", "guests"})
	refused("an integration", key, nil)
	actsAs(t, r.s, key, haAnna, LevelControl)
	owner, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.LinkIntegrationUser(ctx, integ.ID, haAnna, owner.ID, 0); err != nil {
		t.Fatal(err)
	}
	refused("an integration acting for the owner", key, as(haAnna, LevelControl))

	for _, c := range []struct{ method, path, body string }{
		{"POST", "/api/v1/roles", `{"key":"postman","capabilities":["read","mail"]}`},
		{"PUT", "/api/v1/roles/manager", `{"capabilities":["read","mail"]}`},
	} {
		if code, text := callAPI(t, r.ts, c.method, c.path, "secret", c.body); code != 400 || answerCode(text) != "owner_capability" {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, text)
		}
	}
}

// A limited session of an owner is refused the routes.
func TestMailLimitedSession(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	u, _ := r.withSecond(t, "olga", store.RoleOwner)
	sess := r.session(t, u, false)
	for _, path := range []string{mailRoute, testRoute} {
		method, body := "GET", ""
		if path == testRoute {
			method, body = "POST", `{"to":"x@example.org"}`
		}
		if code, text := callAPI(t, r.ts, method, path, sess, body); code != 403 || answerCode(text) != "2fa_full_session" {
			t.Errorf("%s: %d %s", path, code, text)
		}
	}
}

// The check behind the routes, for the principals no request can make: an
// owner scoped, limited or through an integration, and the modes without
// users, where everyone has every other capability.
func TestMailAllowedPrincipals(t *testing.T) {
	t.Parallel()
	s := &Server{}
	owner := func() *principal {
		return &principal{mode: modeUsers, user: store.User{Role: store.RoleOwner}, caps: map[string]bool{capMail: true}}
	}
	// Built by hand, not through testkit.Request: it is never sent, allowed() alone reads it
	req, err := http.NewRequest("GET", mailRoute, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !s.allowed(owner(), capMail, req) {
		t.Error("an owner is refused")
	}
	for what, change := range map[string]func(*principal){
		"limited":         func(p *principal) { p.limited = true },
		"scoped":          func(p *principal) { p.scope = &store.Scope{} },
		"integration":     func(p *principal) { p.integration = &store.Integration{} },
		"its user":        func(p *principal) { p.user.IntegrationID = 1 },
		"another role":    func(p *principal) { p.user.Role = store.RoleManager },
		"open server":     func(p *principal) { p.mode = modeOpen },
		"token, no users": func(p *principal) { p.mode = modeLegacy },
	} {
		p := owner()
		change(p)
		if s.allowed(p, capMail, req) {
			t.Errorf("%s: admitted", what)
		}
	}
}

// An open server, where everyone may do everything else, refuses the mail
// routes.
func TestMailOpenServer(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	for _, c := range [][3]string{{"GET", mailRoute, ""}, {"PUT", mailRoute, `{"on":true}`}, {"POST", testRoute, `{"to":"x@example.org"}`}} {
		code, text := callAPI(t, r.ts, c[0], c[1], "", c[2])
		if code != 403 || answerCode(text) != "mail_needs_users" {
			t.Errorf("%s %s: %d %s", c[0], c[1], code, text)
		}
	}
	m, _, err := r.s.opts.Store.Mail(t.Context())
	if err != nil || m.On {
		t.Errorf("stored: %+v %v", m, err)
	}
}

// A server with an API token and no users answers as an open one, once the
// token is checked.
func TestMailTokenWithoutUsers(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(Options{Token: "secret"}))
	if code, text := callAPI(t, r.ts, "GET", mailRoute, "secret", ""); code != 403 || answerCode(text) != "mail_needs_users" {
		t.Errorf("with the token: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "GET", mailRoute, "", ""); code != 401 {
		t.Errorf("without it: %d %s", code, text)
	}
}

// PUT asks for the owner's password; the test mail asks for none.
func TestMailAsksPassword(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	own := "/api/v1/users/" + store.BootstrapUser
	if code, text := callAPI(t, r.ts, "PUT", own, "secret", `{"password":"bolted-gate-1"}`); code != 200 {
		t.Fatalf("password: %d %s", code, text)
	}
	owner, _, err := opts.Store.User(t.Context(), store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	sess := passwordSignIn(t, r.ts, store.BootstrapUser, "bolted-gate-1")
	c.step(passwordFresh)
	for _, bearer := range []string{sess, "secret"} {
		code, refusal := askedWith(t, r.ts, "PUT", mailRoute, bearer, `{"on":true}`, "")
		wantAsk(t, "PUT without a proof", code, refusal, 403, "password_needed")
	}
	if m, _, _ := opts.Store.Mail(t.Context()); m.On {
		t.Error("an unasked change was written")
	}
	code, refusal := askedWith(t, r.ts, "PUT", mailRoute, "secret", `{"on":true}`, proofFor(t, r.s, owner.ID))
	wantAsk(t, "PUT with a proof", code, refusal, 200, "")
	code, refusal = askedWith(t, r.ts, "POST", testRoute, sess, `{"to":"x@example.org"}`, "")
	wantAsk(t, "the test mail", code, refusal, 409, "mail_not_set_up")
}
