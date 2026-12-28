// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Account mail's settings and its test mail (GET and PUT /api/v1/mail, POST
// /api/v1/mail/test; AP Mail v1.0, Block 2; docs/api-v1.md). The routes are
// the owner's alone (capMail): whoever sets the smarthost reads every link
// mailed. The password is written and never answered; it is stored sealed
// and goes only to the server it was entered for (store.SetMail). No
// password and no recipient's address is in an audit row, a command row or
// a log line.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/store"
)

const (
	// mailTestBurst test mails are taken within mailTestWindow.
	mailTestBurst  = 5
	mailTestWindow = 10 * time.Minute
	// mailTestPerDay is the most test mails a server tries within a day,
	// counted in the outbox.
	mailTestPerDay = 20
	// mailTestTimeout bounds each step of a test mail, and
	// mailTestFinalTimeout the wait for the smarthost to take it.
	mailTestTimeout      = 15 * time.Second
	mailTestFinalTimeout = 30 * time.Second
	// mailTestDeadline bounds the whole send; the page waits 75 s (waitOf).
	mailTestDeadline = 60 * time.Second
	// maxMailBody is the longest body of the mail routes, a CA
	// certificate or two included.
	maxMailBody = 64 << 10
	maxMailCA   = 32 << 10
	maxMailLine = 255 // a host, a user, a password
	maxMailName = 100
	maxPerLimit = 100_000
	// maxResetExcluded is the most roles the reset leaves out.
	maxResetExcluded = 100
)

// mailView is the mail settings as GET and PUT /api/v1/mail answer them.
type mailView struct {
	On       bool   `json:"on"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Mode     string `json:"mode"`
	User     string `json:"user"`
	CA       string `json:"ca"`
	FromName string `json:"from_name"`
	From     string `json:"from"`
	ReplyTo  string `json:"reply_to"`
	PerHour  int    `json:"per_hour"`
	PerDay   int    `json:"per_day"`
	// Reset is the switch of the password reset by mail, ResetExcluded the
	// roles the owner left out, and ResetRoles the roles to choose from.
	Reset         bool        `json:"reset"`
	ResetExcluded []string    `json:"reset_excluded"`
	ResetRoles    []resetRole `json:"reset_roles"`
	// SecurityNotices is the switch of the security notices, apart from On.
	SecurityNotices bool `json:"security_notices"`
	// OffByRestore says that a restore of the users switched mail off and
	// nobody has answered it; Waiting is how many mails wait for that.
	OffByRestore bool `json:"off_by_restore"`
	Waiting      int  `json:"waiting"`
	// Password is none, set or lost (it does not open); never the password.
	Password string `json:"password"`
	// PublicURL is the https address mailed links go to, "" where the
	// server has none and so mails no link (AP Mail v1.0, Block 5).
	PublicURL string `json:"public_url"`
}

// resetRole is a role as the settings of the reset show it: Always says
// that no reset ever goes to its users (D21).
type resetRole struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Always bool   `json:"always"`
}

// mailRequest is the body of PUT /api/v1/mail: a field left out keeps what
// is stored; password "" removes the stored one.
type mailRequest struct {
	On       *bool   `json:"on"`
	Host     *string `json:"host"`
	Port     *int    `json:"port"`
	Mode     *string `json:"mode"`
	User     *string `json:"user"`
	CA       *string `json:"ca"`
	FromName *string `json:"from_name"`
	From     *string `json:"from"`
	ReplyTo  *string `json:"reply_to"`
	PerHour  *int    `json:"per_hour"`
	PerDay   *int    `json:"per_day"`
	Password *string `json:"password"`
	// SecurityNotices switches the security notices.
	SecurityNotices *bool `json:"security_notices"`
	// Reset switches the password reset by mail; ResetExcluded is the whole
	// list of the roles left out of it.
	Reset         *bool     `json:"reset"`
	ResetExcluded *[]string `json:"reset_excluded"`
}

// mailTestRequest is the body of POST /api/v1/mail/test: the recipient, and
// nothing that names a server.
type mailTestRequest struct {
	To string `json:"to"`
}

// mailTestView is how a test mail went: ok, or the step it stopped at, with
// the reply's code and first line where the smarthost answered.
type mailTestView struct {
	OK    bool   `json:"ok"`
	Stage string `json:"stage,omitempty"`
	Code  int    `json:"code,omitempty"`
	Line  string `json:"line,omitempty"`
}

func (s *Server) viewMail(ctx context.Context, m store.Mail, secret store.MailSecret) (mailView, error) {
	restored, err := s.opts.Store.MailRestore(ctx)
	if err != nil {
		return mailView{}, fail(http.StatusInternalServerError, "%v", err)
	}
	v := mailView{SecurityNotices: !m.NoticesOff, OffByRestore: restored.Off && m.Ready(), PublicURL: s.mailPublicURL(), On: m.On, Host: m.Host, Port: m.Port, Mode: m.Mode, User: m.User, CA: m.CA, FromName: m.FromName,
		From: m.From, ReplyTo: m.ReplyTo, PerHour: m.PerHour, PerDay: m.PerDay, Password: "none"}
	v.Reset, v.ResetExcluded = m.Reset, append([]string{}, m.ResetExcluded...)
	roles, err := s.opts.Store.Roles(ctx)
	if err != nil {
		return mailView{}, fail(http.StatusInternalServerError, "%v", err)
	}
	v.ResetRoles = []resetRole{}
	for _, r := range roles {
		if r.Key != store.RoleIntegration {
			v.ResetRoles = append(v.ResetRoles, resetRole{Key: r.Key, Name: r.Name, Always: resetAlwaysExcluded(r)})
		}
	}
	switch {
	case secret.Lost:
		v.Password = "lost"
	case secret.Set:
		v.Password = "set"
	}
	// a hold of mail that is not set up shows nothing, and holds
	if restored.Off {
		v.On = false
	}
	if v.OffByRestore {
		rows, err := s.opts.Store.QueuedMail(ctx)
		if err != nil {
			return mailView{}, fail(http.StatusInternalServerError, "%v", err)
		}
		v.Waiting = len(rows)
	}
	return v, nil
}

// decodeMail reads a body of the mail routes into v: known fields alone,
// refused without a word of the body.
func decodeMail(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMailBody))
	dec.DisallowUnknownFields()
	// nothing may follow the object: what the audit keeps is the whole body
	if err := dec.Decode(v); err != nil || dec.Decode(&json.RawMessage{}) != io.EOF {
		return fail(http.StatusBadRequest, "bad body: a JSON object of the fields of docs/api-v1.md is wanted")
	}
	return nil
}

// getMail handles GET /api/v1/mail.
func (s *Server) getMail(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	m, secret, err := st.Mail(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	return s.writeMail(w, r, m, secret)
}

// writeMail answers the settings as stored.
func (s *Server) writeMail(w http.ResponseWriter, r *http.Request, m store.Mail, secret store.MailSecret) error {
	v, err := s.viewMail(r.Context(), m, secret)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// postMailDismiss handles POST /api/v1/mail/dismiss: the warning that a
// restore switched mail off is dismissed, and mail stays switched off as any
// other.
func (s *Server) postMailDismiss(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	// it ends the hold, which asks the password itself
	if err := s.asksItself(w, r, st); err != nil {
		return err
	}
	s.settleMu.Lock()
	err = s.dismissRestore(r)
	s.settleMu.Unlock()
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	m, secret, err := st.Mail(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	return s.writeMail(w, r, m, secret)
}

// dismissRestore ends a restore's hold of mail with mail switched off. The
// caller holds s.settleMu.
func (s *Server) dismissRestore(r *http.Request) error {
	st := s.opts.Store
	ctx := context.WithoutCancel(r.Context())
	restored, err := st.MailRestore(ctx)
	if err != nil || !restored.Off {
		return err
	}
	// off first: a later restore of the settings may have brought it on
	if _, _, err := st.SetMail(ctx, func(m *store.Mail) error { m.On = false; return nil }, nil, byOf(r)); err != nil {
		return err
	}
	if _, err := st.LiftMailRestore(ctx, s.mailClock().Now(), byOf(r)); err != nil {
		return err
	}
	s.logMail(mailStateDismissed, "info")
	// the owners are told at the lift: the notice waits for mail to be on
	by := s.requestBy(r)
	by.always, by.outcome = true, outcomeOff
	s.tellOwnersBy(r, noticeMailChanged, by)
	s.mailChanged()
	s.log.Info("mail stays off: the restore's warning dismissed", "remote", s.clientIP(r))
	return nil
}

// firstPasswordHold is how long a user who had no password waits before
// the one it got counts for the changes that the password itself makes.
const firstPasswordHold = 24 * time.Hour

// asksItself is asks for a change that the password itself, or a proof of
// it, has to make: a session's mark is not enough, a user without a
// password makes none, and nor does one whose first password is newer than
// firstPasswordHold, which is refused before the password is asked, so that
// no proof is spent and no attempt counted.
func (s *Server) asksItself(w http.ResponseWriter, r *http.Request, st *store.Store) error {
	if s.unasked(r) {
		return nil
	}
	p := principalOf(r)
	if !p.user.HasPassword {
		return refuse(http.StatusForbidden, codeMailNeedsPassword)
	}
	first, err := st.PasswordFirstSetAt(r.Context(), p.user.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !first.IsZero() {
		if from := first.Add(firstPasswordHold); s.askNow().Before(from) {
			return refuse(http.StatusForbidden, codeMailPasswordTooNew, from.UTC().Format(time.RFC3339))
		}
	}
	_, err = s.provesOwn(w, r, st, p.user, userRequest{})
	return err
}

// errMailChangedUnder is a write of the mail settings refused because they
// changed since the request was asked for no password.
var errMailChangedUnder = errors.New("the mail settings changed under the request")

// limitLowered reports whether m sends less mail an hour or a day than old
// does, which holds back the links that others wait for.
func limitLowered(old, m store.Mail) bool { return m.PerHour < old.PerHour || m.PerDay < old.PerDay }

// resetWidens reports whether m turns the reset on, or takes a role that
// still exists back into it.
func resetWidens(old, m store.Mail, gone func(string) bool) bool {
	return m.Reset && !old.Reset || slices.ContainsFunc(old.ResetExcluded, func(key string) bool {
		return !gone(key) && !slices.Contains(m.ResetExcluded, key)
	})
}

// apply puts the request's fields into m, each checked, a refusal naming
// the field and never its value.
func (q mailRequest) apply(m *store.Mail) error {
	bad := func(field string) error { return refuse(http.StatusBadRequest, codeMailBadValue, field) }
	// line is one line of at most most bytes, with no control character.
	line := func(v string, most int) bool {
		return len(v) <= most && !strings.ContainsFunc(v, unicode.IsControl)
	}
	if q.On != nil {
		m.On = *q.On
	}
	if q.SecurityNotices != nil {
		m.NoticesOff = !*q.SecurityNotices
	}
	if q.Reset != nil {
		m.Reset = *q.Reset
	}
	if q.ResetExcluded != nil {
		list := slices.Clone(*q.ResetExcluded)
		slices.Sort(list)
		if list = slices.Compact(list); len(list) > maxResetExcluded || slices.ContainsFunc(list, func(k string) bool { return !line(k, maxMailName) || k == "" }) {
			return bad("reset_excluded")
		}
		m.ResetExcluded = list
	}
	if q.Host != nil {
		v := strings.TrimSpace(*q.Host)
		if !line(v, maxMailLine) || strings.ContainsAny(v, " /@?#") {
			return bad("host")
		}
		m.Host = v
	}
	if q.Port != nil {
		if *q.Port < 1 || *q.Port > 65535 {
			return bad("port")
		}
		m.Port = *q.Port
	}
	if q.Mode != nil {
		switch mail.Mode(*q.Mode) {
		case mail.ModeSTARTTLS, mail.ModeTLS, mail.ModePlain:
			m.Mode = *q.Mode
		default:
			return bad("mode")
		}
	}
	if q.User != nil {
		v := strings.TrimSpace(*q.User)
		if !line(v, maxMailLine) {
			return bad("user")
		}
		m.User = v
	}
	if q.CA != nil {
		v, err := mail.CanonicalCA(*q.CA)
		if len(*q.CA) > maxMailCA || err != nil {
			return bad("ca")
		}
		m.CA = v
	}
	if q.FromName != nil {
		v := strings.TrimSpace(*q.FromName)
		if !line(v, maxMailName) {
			return bad("from_name")
		}
		m.FromName = v
	}
	for _, a := range []struct {
		name string
		from *string
		to   *string
	}{{"from", q.From, &m.From}, {"reply_to", q.ReplyTo, &m.ReplyTo}} {
		if a.from == nil {
			continue
		}
		v := strings.TrimSpace(*a.from)
		if v != "" && mail.CheckAddress(v) != nil {
			return bad(a.name)
		}
		*a.to = v
	}
	for _, l := range []struct {
		name string
		from *int
		to   *int
	}{{"per_hour", q.PerHour, &m.PerHour}, {"per_day", q.PerDay, &m.PerDay}} {
		if l.from == nil {
			continue
		}
		if *l.from < 1 || *l.from > maxPerLimit {
			return bad(l.name)
		}
		*l.to = *l.from
	}
	return nil
}

// putMail handles PUT /api/v1/mail.
func (s *Server) putMail(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req mailRequest
	if err := decodeMail(w, r, &req); err != nil {
		return err
	}
	if req.Password != nil && len(*req.Password) > maxMailLine {
		return refuse(http.StatusBadRequest, codeMailBadValue, "password")
	}
	// checked before anything is asked, so that no password proof is spent on
	// a request that fails; the store applies it again to what it reads
	m, before, err := st.Mail(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	old, was := m, m.NoticesOff
	if err := req.apply(&m); err != nil {
		return err
	}
	roles, err := st.Roles(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	exists := func(key string) bool {
		return slices.ContainsFunc(roles, func(x store.Role) bool { return x.Key == key })
	}
	gone := func(key string) bool { return !exists(key) }
	// a key left from a role that is gone is dropped; a new unknown one is
	// refused
	for _, key := range m.ResetExcluded {
		if gone(key) && !slices.Contains(old.ResetExcluded, key) {
			return refuse(http.StatusBadRequest, codeMailBadValue, "reset_excluded")
		}
	}
	m.ResetExcluded = slices.DeleteFunc(slices.Clone(m.ResetExcluded), gone)
	left := slices.DeleteFunc(slices.Clone(old.ResetExcluded), gone)
	restored, err := st.MailRestore(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// what asks the password itself or a proof of it, never a session's
	// mark, so that a user without a password does none of it: whoever sets
	// where mail goes reads every link mailed, and whoever silences it is
	// not seen. So does the reset turned on, or a role taken back into it,
	// and a limit lowered. A password sent asks whatever it is: passing the
	// stored one on a mark would say that it was guessed
	widens := resetWidens(old, m, gone)
	redirects := m.Redirected(old) || req.Password != nil && (*req.Password != before.Password || before.Lost)
	silenced := old.On && !m.On
	muted := !was && m.NoticesOff
	// switching mail on answers a restore's hold
	lifts := restored.Off && req.On != nil && *req.On
	own := redirects || silenced || muted || lifts || widens || limitLowered(old, m) || req.Password != nil
	if own {
		if err := s.asksItself(w, r, st); err != nil {
			return err
		}
	} else if err := s.asks(r, askGive); err != nil {
		return err
	}
	// every change of how mail goes or whom it names, and switching it off,
	// is told the owners by the settings of before, whatever the switch of
	// the notices says; else their last notice is queued before that switch
	// takes effect
	same := m
	same.On, same.NoticesOff = old.On, old.NoticesOff
	// the reset's own settings change nothing of how mail goes
	same.Reset, same.ResetExcluded = old.Reset, old.ResetExcluded
	changed := !reflect.DeepEqual(same, old) || redirects
	// the reset switched, or the roles it leaves out, has a notice of its own
	resetChanged := m.Reset != old.Reset || !slices.Equal(m.ResetExcluded, left)
	// what the password was proved for is told however many notices the
	// day has had
	by := s.requestBy(r)
	by.always = own
	if old.Ready() && (silenced || changed || resetChanged || lifts) {
		var told []ownerNotice
		if silenced || changed || lifts {
			n := by
			if silenced {
				n.outcome = outcomeOff
			}
			told = append(told, ownerNotice{noticeMailChanged, n})
		}
		if resetChanged {
			n := by
			n.outcome = outcomeReset
			told = append(told, ownerNotice{noticeMailChanged, n})
		}
		if muted {
			told = append(told, ownerNotice{noticeNoticesOff, by})
		}
		// a restore's hold sends nothing until it is lifted
		s.tellOwnersOfMail(r, told, old, before, lifts || old.On && !restored.Off)
	} else if muted {
		s.tellOwnersBy(r, noticeNoticesOff, by)
	}
	m, secret, err := st.SetMail(r.Context(), func(m *store.Mail) error {
		cur := *m
		if err := req.apply(m); err != nil {
			return err
		}
		// the settings changed since they were read, and the request now
		// changes what it was not asked the password for
		if !own && !s.unasked(r) && (m.Redirected(cur) || cur.On && !m.On || !cur.NoticesOff && m.NoticesOff ||
			limitLowered(cur, *m) || resetWidens(cur, *m, gone)) {
			return errMailChangedUnder
		}
		m.ResetExcluded = slices.DeleteFunc(m.ResetExcluded, gone)
		return nil
	}, req.Password, byOf(r))
	// asked here, not within the write: the ask reads the store, whose one
	// connection the write holds
	if errors.Is(err, errMailChangedUnder) {
		return s.passwordNeeded(r.Context(), principalOf(r).user)
	}
	if err != nil {
		var he *httpError
		if errors.As(err, &he) {
			return err
		}
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// what is stored, whatever the body looked like, and a body too long for
	// the row (a CA certificate) is not missed
	password := "none"
	switch {
	case req.Password != nil && *req.Password != "":
		password = "set"
	case secret.Lost:
		password = "lost"
	case secret.Set:
		password = "kept"
	case before.Set:
		password = "cleared"
	}
	if was && !m.NoticesOff {
		s.tellOwnersBy(r, noticeNoticesOn, by)
	}
	// switching mail on answers a restore's hold; a hold that came after the
	// request was read stays, since no password was asked for lifting it
	if req.On != nil && *req.On && (lifts || s.unasked(r)) {
		s.settleMu.Lock()
		lifted, err := st.LiftMailRestore(context.WithoutCancel(r.Context()), s.mailClock().Now(), byOf(r))
		if lifted {
			s.logMail(mailStateSwitchedOn, "info")
		}
		s.settleMu.Unlock()
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		// a hold of mail that was not set up is told once it is
		if lifted && !old.Ready() {
			s.tellOwnersBy(r, noticeMailChanged, by)
		}
	}
	s.mailChanged() // a paused outbox tries at once
	auditDetail(r, map[string]any{"mail": map[string]any{"on": m.On, "host": m.Host, "port": m.Port, "mode": m.Mode,
		"user": m.User, "from": m.From, "reply_to": m.ReplyTo, "ca_sha256": caFingerprint(m.CA), "password": password, "security_notices": !m.NoticesOff,
		"reset": m.Reset, "reset_excluded": m.ResetExcluded}})
	s.log.Info("mail settings changed", "on", m.On, "host", m.Host, "port", m.Port, "mode", m.Mode, "remote", s.clientIP(r))
	return s.writeMail(w, r, m, secret)
}

// caFingerprint is the SHA-256 of the certificates of a canonical CA text,
// "" for none.
func caFingerprint(text string) string {
	if text == "" {
		return ""
	}
	h := sha256.New()
	for rest := []byte(text); ; {
		block, after := pem.Decode(rest)
		if block == nil {
			break
		}
		h.Write(block.Bytes)
		rest = after
	}
	return hex.EncodeToString(h.Sum(nil))
}

// mailClient is the client of the stored settings and password.
func (s *Server) mailClient(m store.Mail, secret store.MailSecret) *mail.Client {
	c := &mail.Client{Host: m.Host, Port: m.Port, Mode: mail.Mode(m.Mode), User: m.User, CA: m.CA,
		Timeout: mailTestTimeout, FinalTimeout: mailTestFinalTimeout, Logger: s.log}
	if m.User != "" {
		c.Password = secret.Password
	}
	return c
}

// postMailTest handles POST /api/v1/mail/test: one mail by the stored
// settings to the address typed, switched on or not, so that the settings
// can be tried before they are used.
func (s *Server) postMailTest(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req mailTestRequest
	if err := decodeMail(w, r, &req); err != nil {
		return err
	}
	to := strings.TrimSpace(req.To)
	if mail.CheckAddress(to) != nil {
		return refuse(http.StatusBadRequest, codeMailAddressBad)
	}
	m, secret, err := st.Mail(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	switch {
	case !m.Ready():
		return refuse(http.StatusConflict, codeMailNotSetUp)
	case m.User != "" && secret.Lost:
		return refuse(http.StatusConflict, codeMailPasswordLost)
	case m.User != "" && !secret.Set:
		return refuse(http.StatusConflict, codeMailPasswordMissing)
	}
	id, err := mail.NewMessageID(m.From)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// the asker tries its own set-up: the mail is in its language, by what
	// the store holds of it, not by the request's header
	subject, text, err := s.mailText(r.Context(), principalOf(r).userID(), kindTestMail, nil)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	msg := mail.Message{FromName: m.FromName, From: m.From, ReplyTo: m.ReplyTo, To: to, Subject: subject, Body: text, MessageID: id}
	row, err := s.admitTestMail(context.WithoutCancel(r.Context()), m, id)
	if err != nil {
		return err
	}
	// a send begun is not cut short by a client that leaves, but ends within
	// mailTestDeadline, before the page gives up
	ctx, cancel := s.mailSendContext(context.WithoutCancel(r.Context()), s.mailDeadline)
	defer cancel()
	err = s.mailClient(m, secret).Send(ctx, "", msg)
	out := mailTestView{OK: err == nil}
	var refusal *mail.Refusal
	switch {
	case err == nil:
		s.log.Info("test mail sent", "to", mail.Mask(to), "remote", s.clientIP(r))
	case errors.As(err, &refusal):
		out.Stage, out.Code = string(refusal.Stage), refusal.Code
		// a line that is no reply of the smarthost's may say what is behind
		// the port named, and goes to the log alone
		if refusal.Code != 0 {
			out.Line = refusal.Line
		}
		if refusal.Code != 0 {
			s.log.Warn("test mail not sent", "to", mail.Mask(to), "stage", refusal.Stage, "code", refusal.Code, "line", refusal.Line)
		} else {
			s.log.Warn("test mail not sent", "to", mail.Mask(to), "stage", refusal.Stage, "code", refusal.Code)
			s.log.Debug("test mail not sent", "line", refusal.Line)
		}
	default:
		s.testMailFailed(r.Context(), row)
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !out.OK {
		s.testMailFailed(r.Context(), row)
	}
	detail := map[string]any{"sent": out.OK}
	if !out.OK {
		detail["stage"], detail["code"] = out.Stage, strconv.Itoa(out.Code)
	}
	auditDetail(r, detail)
	writeJSON(w, http.StatusOK, out)
	return nil
}

// admitTestMail takes a test mail by the settings m, or refuses it: where the
// server tried mailTestPerDay within a day, where the hour or the day of the
// server's limits has no room for it beside the mails sent and those due, and
// past mailTestBurst within mailTestWindow. A test mail taken is recorded as
// sent ahead of its send, whose row is returned: where that cannot be
// written, on a read-only store too, no test mail is sent.
func (s *Server) admitTestMail(ctx context.Context, m store.Mail, messageID string) (int64, error) {
	s.testMailMu.Lock()
	defer s.testMailMu.Unlock()
	st := s.opts.Store
	now := s.mailClock().Now()
	after := func(free time.Time) int { return int(free.Sub(now)/time.Second) + 1 }
	day := now.Add(-24 * time.Hour)
	tried, err := st.MailOfKindSince(ctx, kindTestMail, day)
	if err != nil {
		return 0, fail(http.StatusInternalServerError, "%v", err)
	}
	if len(tried) >= mailTestPerDay {
		return 0, withRetryAfter(refuse(http.StatusTooManyRequests, codeMailTestDay), after(tried[len(tried)-mailTestPerDay].Created.Add(24*time.Hour)))
	}
	sent, err := st.SentMailSince(ctx, day)
	if err != nil {
		return 0, fail(http.StatusInternalServerError, "%v", err)
	}
	due, err := st.MailDue(ctx, now)
	if err != nil {
		return 0, fail(http.StatusInternalServerError, "%v", err)
	}
	for _, row := range due {
		row.SentAt = now
		sent = append(sent, row)
	}
	if free := budgetFree(store.MailNormal, sent, m, now); !free.IsZero() {
		return 0, withRetryAfter(refuse(http.StatusTooManyRequests, codeMailTestBudget), after(free))
	}
	if !s.mailTests.allow("", time.Now()) {
		return 0, withRetryAfter(refuse(http.StatusTooManyRequests, codeMailTestLimit), int(mailTestWindow/time.Second))
	}
	row, err := st.MailSentAhead(ctx, messageID, kindTestMail, mailKinds[kindTestMail].class, now)
	if err != nil {
		return 0, fail(http.StatusInternalServerError, "%v", err)
	}
	return row, nil
}

// testMailFailed takes a test mail that did not go out of the limits of mails
// sent; row is that of admitTestMail.
func (s *Server) testMailFailed(ctx context.Context, row int64) {
	if err := s.opts.Store.MailNotSent(context.WithoutCancel(ctx), row, s.mailClock().Now()); err != nil {
		s.log.Warn("test mail counted although not sent", "error", err)
	}
}
