// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What was begun with a password does not outlive it: a sign-in started
// with the old one does not finish, and a proof of it is not taken,
// whoever stored the new one.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const (
	changeOld = "old-password-001"
	changeNew = "new-password-002"
)

// changeRig is a server with the user anna, of version 2 with changeOld.
type changeRig struct {
	ts  *httptest.Server
	st  *store.Store
	dir string
	id  int64
}

func newChangeRig(t *testing.T, with ...func(*Options)) changeRig {
	t.Helper()
	dir := t.TempDir()
	opts := storeOptions(t, dir, "secret")
	opts.AuthFailures = 100
	for _, f := range with {
		f(&opts)
	}
	r := startServer(t, withOptions(opts))
	st := r.s.opts.Store
	u, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPasswordOpaque(t.Context(), "anna", changeOld, 0); err != nil {
		t.Fatal(err)
	}
	return changeRig{ts: r.ts, st: st, dir: dir, id: u.ID}
}

// session is a new session of anna's, made past the sign-in.
func (c changeRig) session(t *testing.T) string {
	t.Helper()
	_, secret, err := c.st.AddToken(t.Context(), c.id, store.TokenSession, "a session", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// sessions counts anna's live sessions.
func (c changeRig) sessions(t *testing.T) int {
	t.Helper()
	all, err := c.st.Tokens(t.Context(), c.id)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, tok := range all {
		if tok.Kind == store.TokenSession {
			n++
		}
	}
	return n
}

// proof is a proof of anna's password, by a sign-in by OPAQUE.
func (c changeRig) proof(t *testing.T, password string) string {
	t.Helper()
	_, code, body := opaqueSignIn(t, c.ts, "anna", password, purposeProof)
	var p struct{ Proof string }
	json.Unmarshal([]byte(body), &p)
	if code != 200 || p.Proof == "" {
		t.Fatalf("a proof: %d %s", code, body)
	}
	return p.Proof
}

// put sends anna's record for password, with what else the body has.
func (c changeRig) put(t *testing.T, token, name, password, extra string) (int, string) {
	t.Helper()
	rec := opaqueRecord(t, c.ts, token, name, password)
	return callAPI(t, c.ts, "PUT", "/api/v1/users/"+name, token, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`"`+extra+`}`)
}

// passwordWriters are the ways anna's password changes. name is what anna
// is called afterwards.
var passwordWriters = []struct {
	what, name string
	change     func(t *testing.T, c changeRig)
}{
	{"one's own, by the API", "anna", func(t *testing.T, c changeRig) {
		t.Helper()
		if code, body := c.put(t, c.session(t), "anna", changeNew, `,"proof":"`+c.proof(t, changeOld)+`"`); code != 200 {
			t.Fatalf("one's own change: %d %s", code, body)
		}
	}},
	{"another's, a record", "anna", func(t *testing.T, c changeRig) {
		t.Helper()
		if code, body := c.put(t, "secret", "anna", changeNew, ""); code != 200 {
			t.Fatalf("the owner's change: %d %s", code, body)
		}
	}},
	{"another's, a plain password", "anna", func(t *testing.T, c changeRig) {
		t.Helper()
		if code, body := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", "secret", `{"password":"`+changeNew+`"}`); code != 200 {
			t.Fatalf("the owner's change: %d %s", code, body)
		}
	}},
	{"removed", "anna", func(t *testing.T, c changeRig) {
		t.Helper()
		if code, body := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", "secret", `{"password":""}`); code != 200 {
			t.Fatalf("the removal: %d %s", code, body)
		}
	}},
	{"another process (massimo user passwd)", "anna", func(t *testing.T, c changeRig) {
		t.Helper()
		if err := storekit.Open(t, c.dir).SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
			t.Fatal(err)
		}
	}},
	// Against a started sign-in this one proves nothing of the password's
	// state: the finish refuses a name that is gone. A proof is the
	// user's, not the name's, and is where it tells.
	{"another process (massimo user rename)", "berta", func(t *testing.T, c changeRig) {
		t.Helper()
		if _, err := storekit.Open(t, c.dir).RenameUser(t.Context(), "anna", "berta", changeNew, 0); err != nil {
			t.Fatal(err)
		}
	}},
}

// A sign-in started with the old password is refused at its finish as a
// wrong password is, and makes no session and no proof.
func TestPasswordChangeEndsStartedSignIns(t *testing.T) {
	t.Parallel()
	for _, w := range passwordWriters {
		for _, purpose := range []string{"", purposeProof} {
			t.Run(w.what+" "+purpose, func(t *testing.T) {
				t.Parallel()
				c := newChangeRig(t)
				// from here on: the start's claim of the address is one
				// sign-in at a time, so the change's own come first
				var proof string
				if w.what == "one's own, by the API" {
					proof = c.proof(t, changeOld)
				}
				_, code, body, finish := opaqueStart(t, c.ts, "anna", changeOld, purpose)
				if code != 200 {
					t.Fatalf("start: %d %s", code, body)
				}
				if proof != "" {
					if code, body := c.put(t, c.session(t), "anna", changeNew, `,"proof":"`+proof+`"`); code != 200 {
						t.Fatalf("one's own change: %d %s", code, body)
					}
				} else {
					w.change(t, c)
				}
				before := c.sessions(t)
				code, body = finish()
				if code != 401 || !strings.Contains(body, "wrong user or password") {
					t.Errorf("the finish with the old password: %d %s", code, body)
				}
				if n := c.sessions(t); n != before {
					t.Errorf("sessions %d, before the finish %d", n, before)
				}
			})
		}
	}
}

// A proof of the old password is not taken once a new one is stored.
func TestPasswordChangeVoidsProofs(t *testing.T) {
	t.Parallel()
	for _, w := range passwordWriters {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			c := newChangeRig(t)
			thief, inHeader := c.proof(t, changeOld), c.proof(t, changeOld)
			w.change(t, c)
			code, body := c.put(t, c.session(t), w.name, "thief-password-3", `,"proof":"`+thief+`"`)
			if code != 403 {
				t.Errorf("a proof of the old password: %d %s", code, body)
			}
			code, answer := askedWith(t, c.ts, "PUT", "/api/v1/users/"+w.name, c.session(t), `{"password":"thief-password-3"}`, inHeader)
			wantAsk(t, "such a proof in the header", code, answer, 403, "password_proof_wrong")
		})
	}
}

// An honest sign-in and proof work: across a change that is not the
// password's, and with the new password right after a change.
func TestSignInsAndProofsStandWithoutAPasswordChange(t *testing.T) {
	t.Parallel()
	c := newChangeRig(t)
	proof := c.proof(t, changeOld)
	_, code, body, finish := opaqueStart(t, c.ts, "anna", changeOld, "")
	if code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}
	if code, body := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", "secret", `{"display_name":"Anna A.","role":"viewer"}`); code != 200 {
		t.Fatalf("another change: %d %s", code, body)
	}
	if code, body := finish(); code != 200 {
		t.Errorf("the finish after another change: %d %s", code, body)
	}
	if code, body := c.put(t, c.session(t), "anna", changeNew, `,"proof":"`+proof+`"`); code != 200 {
		t.Fatalf("the proof after another change: %d %s", code, body)
	}
	if _, code, body := opaqueSignIn(t, c.ts, "anna", changeNew, ""); code != 200 {
		t.Errorf("the new password: %d %s", code, body)
	}
	if code, body := c.put(t, c.session(t), "anna", "third-password-3", `,"proof":"`+c.proof(t, changeNew)+`"`); code != 200 {
		t.Errorf("a proof of the new password: %d %s", code, body)
	}
}

// staleHashRig is a server with anna of version 1 whose hash was made
// with other parameters than a new one's, so that the next password
// sign-in rehashes it, and the store's file past the store.
func staleHashRig(t *testing.T, with ...func(*Options)) (changeRig, func(query string, args ...any)) {
	t.Helper()
	c := newChangeRig(t, with...)
	raw := storekit.Raw(t, c.st)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := raw.ExecContext(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	salt := []byte("0123456789abcdef")
	b64 := base64.RawStdEncoding
	stale := fmt.Sprintf("$argon2id$v=19$m=19456,t=3,p=1$%s$%s", b64.EncodeToString(salt),
		b64.EncodeToString(argon2.IDKey([]byte(changeOld), salt, 3, 19456, 1, 32)))
	exec(`UPDATE users SET password_hash = ?, opaque_record = NULL, opaque_ksf = '', auth_version = 1 WHERE id = ?`, stale, c.id)
	return c, exec
}

// signInByPassword is the password sign-in of version 1, taking over the
// sign-in by OPAQUE the page starts first.
func (c changeRig) signInByPassword(t *testing.T) (int, string) {
	t.Helper()
	started, code, body, _ := opaqueStart(t, c.ts, "anna", changeOld, "")
	if code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}
	return callAPI(t, c.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+changeOld+`","login":"`+started.Login+`"}`)
}

// The rehash of a stale hash at the sign-in is no change of the password:
// the sign-in gets its session, and its upgrade proof is taken.
func TestRehashKeepsTheSignInsProof(t *testing.T) {
	t.Parallel()
	c, _ := staleHashRig(t)
	code, body := c.signInByPassword(t)
	var sess struct{ Token, Upgrade string }
	json.Unmarshal([]byte(body), &sess)
	if code != 200 || sess.Token == "" || sess.Upgrade == "" {
		t.Fatalf("the sign-in that rehashes: %d %s", code, body)
	}
	if code, body := c.put(t, sess.Token, "anna", changeOld, `,"proof":"`+sess.Upgrade+`"`); code != 200 {
		t.Errorf("the upgrade: %d %s", code, body)
	}
}

// A password stored between the password sign-in's check and its session
// refuses the sign-in. The other writer is a trigger that runs with the
// check's rehash, the one write between the two that a test can meet.
func TestPasswordChangeDuringPasswordSignIn(t *testing.T) {
	t.Parallel()
	c, exec := staleHashRig(t)
	exec(`CREATE TRIGGER changed_meanwhile AFTER UPDATE OF password_hash ON users
		WHEN old.password_hash LIKE '%,t=3,%' BEGIN UPDATE users SET password_hash = 'another password''s hash' WHERE id = new.id; END`)
	code, body := c.signInByPassword(t)
	if code != 401 || !strings.Contains(body, "wrong user or password") {
		t.Errorf("a sign-in overtaken by a change: %d %s", code, body)
	}
	if n := c.sessions(t); n != 0 {
		t.Errorf("sessions: %d", n)
	}
}

// meanwhile runs what a test sets, once, where the server is between a
// check of a password and what the check lets happen (Options'
// passwordChecked and signInChecked).
type meanwhile struct{ f atomic.Pointer[func()] }

func (m *meanwhile) set(f func()) { m.f.Store(&f) }

func (m *meanwhile) run(string) {
	if f := m.f.Swap(nil); f != nil {
		(*f)()
	}
}

// ownerSets is the owner's change while a request is under way: a new
// password stored, and the sessions ended. It is called from the request's
// own goroutine.
func (c changeRig) ownerSets(t *testing.T) func() {
	return func() {
		if err := c.st.SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
			t.Error(err)
		}
		if err := c.st.RevokeSessions(t.Context(), c.id); err != nil {
			t.Error(err)
		}
	}
}

// ownersHolds fails where the password is not the owner's new one.
func (c changeRig) ownersHolds(t *testing.T) {
	t.Helper()
	if _, code, body := opaqueSignIn(t, c.ts, "anna", changeNew, purposeProof); code != 200 {
		t.Errorf("the owner's password does not hold: %d %s", code, body)
	}
}

// A change of one's own password that is past its check does not overwrite
// a password stored meanwhile: it is refused as the check would refuse it,
// and writes nothing else it was sent with either.
func TestOwnPasswordWriteOvertaken(t *testing.T) {
	t.Parallel()
	const thief = "thief-password-3"
	record := func(t *testing.T, c changeRig, token string) string {
		return `"record":"` + opaqueRecord(t, c.ts, token, "anna", thief) + `","ksf":"` + store.OpaqueKSF + `"`
	}
	plain := func(*testing.T, changeRig, string) string { return `"password":"` + thief + `"` }
	removal := func(*testing.T, changeRig, string) string { return `"password":""` }
	proof := func(t *testing.T, c changeRig) string { return `,"proof":"` + c.proof(t, changeOld) + `"` }
	current := func(t *testing.T, c changeRig) string {
		t.Helper()
		if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
			t.Fatal(err)
		}
		return `,"current_password":"` + changeOld + `"`
	}
	first := func(t *testing.T, c changeRig) string {
		t.Helper()
		if err := c.st.SetPassword(t.Context(), "anna", "", 0); err != nil {
			t.Fatal(err)
		}
		return ""
	}
	for _, w := range []struct {
		what  string
		check func(t *testing.T, c changeRig) string
		sends func(t *testing.T, c changeRig, token string) string
		says  string
	}{
		{"a proof, a record", proof, record, "proof is wrong"},
		{"a proof, a password", proof, plain, "proof is wrong"},
		{"a proof, the removal", proof, removal, "proof is wrong"},
		{"the current password, a record", current, record, "current_password is wrong"},
		{"the current password, a password", current, plain, "current_password is wrong"},
		{"the first password, a record", first, record, "current_password is wrong"},
		{"the first password, a password", first, plain, "current_password is wrong"},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			var m meanwhile
			c := newChangeRig(t, func(o *Options) { o.passwordChecked = m.run })
			checked := w.check(t, c)
			token := c.session(t)
			body := `{"display_name":"Intruder",` + w.sends(t, c, token) + checked + `}`
			m.set(c.ownerSets(t))
			code, out := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", token, body)
			if code != 403 || !strings.Contains(out, w.says) {
				t.Errorf("the overtaken change: %d %s", code, out)
			}
			c.ownersHolds(t)
			if u, _, err := c.st.User(t.Context(), "anna"); err != nil || u.DisplayName == "Intruder" {
				t.Errorf("the refused change wrote the display name: %q, %v", u.DisplayName, err)
			}
		})
	}
}

// A password sign-in that is past its check makes no session once another
// password is stored: the sessions ended with that change stay all.
func TestPasswordSignInOvertakenAtItsSession(t *testing.T) {
	t.Parallel()
	refused := func(t *testing.T, c changeRig, code int, body string) {
		t.Helper()
		if code != 401 || !strings.Contains(body, "wrong user or password") {
			t.Errorf("the overtaken sign-in: %d %s", code, body)
		}
		if n := c.sessions(t); n != 0 {
			t.Errorf("sessions: %d", n)
		}
	}
	t.Run("by OPAQUE", func(t *testing.T) {
		t.Parallel()
		var m meanwhile
		c := newChangeRig(t, func(o *Options) { o.signInChecked = m.run })
		_, code, body, finish := opaqueStart(t, c.ts, "anna", changeOld, "")
		if code != 200 {
			t.Fatalf("start: %d %s", code, body)
		}
		m.set(c.ownerSets(t))
		code, body = finish()
		refused(t, c, code, body)
	})
	t.Run("by password, taking over a start", func(t *testing.T) {
		t.Parallel()
		var m meanwhile
		c, _ := staleHashRig(t, func(o *Options) { o.signInChecked = m.run })
		m.set(c.ownerSets(t))
		code, body := c.signInByPassword(t)
		refused(t, c, code, body)
	})
	t.Run("by password alone", func(t *testing.T) {
		t.Parallel()
		var m meanwhile
		c := newChangeRig(t, func(o *Options) { o.signInChecked = m.run })
		if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
			t.Fatal(err)
		}
		m.set(c.ownerSets(t))
		code, body := callAPI(t, c.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+changeOld+`"}`)
		refused(t, c, code, body)
	})
}

// asking turns the password's asks on (asks.go).
func asking(o *Options) { o.asksOff = false }

// newKey asks for an API key of anna's by the session token, with proof in
// ProofHeader where one is given: a change that asks for the password.
func (c changeRig) newKey(t *testing.T, token, proof string) (int, string) {
	t.Helper()
	return askedWith(t, c.ts, "POST", "/api/v1/users/anna/tokens", token, `{"label":"x"}`, proof)
}

// An ask does not take a proof of a password changed since it was given,
// and marks no session with it, whichever sign-in gave the proof. The
// writer here ends no session, so that the asking one stands.
func TestAskWithAProofOfAnOutdatedPassword(t *testing.T) {
	t.Parallel()
	version1 := func(t *testing.T, c changeRig) {
		t.Helper()
		if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, w := range []struct {
		what  string
		proof func(t *testing.T, c changeRig) string
	}{
		{"of a sign-in by OPAQUE", func(t *testing.T, c changeRig) string { return c.proof(t, changeOld) }},
		{"of a password sign-in", func(t *testing.T, c changeRig) string {
			t.Helper()
			version1(t, c)
			code, body := callAPI(t, c.ts, "POST", "/api/v1/login", "",
				`{"user":"anna","password":"`+changeOld+`","purpose":"proof"}`)
			var p struct{ Proof string }
			json.Unmarshal([]byte(body), &p)
			if code != 200 || p.Proof == "" {
				t.Fatalf("a proof: %d %s", code, body)
			}
			return p.Proof
		}},
		{"for the upgrade", func(t *testing.T, c changeRig) string {
			t.Helper()
			version1(t, c)
			code, body := c.signInByPassword(t)
			var p struct{ Upgrade string }
			json.Unmarshal([]byte(body), &p)
			if code != 200 || p.Upgrade == "" {
				t.Fatalf("an upgrade proof: %d %s", code, body)
			}
			return p.Upgrade
		}},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			c := newChangeRig(t, asking)
			token := c.session(t)
			proof := w.proof(t, c)
			if err := c.st.SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
				t.Fatal(err)
			}
			code, answer := c.newKey(t, token, proof)
			wantAsk(t, "a key with the old password's proof", code, answer, 403, "password_proof_wrong")
			code, answer = c.newKey(t, token, "")
			wantAsk(t, "the session after it", code, answer, 403, "password_needed")
			code, answer = c.newKey(t, token, c.proof(t, changeNew))
			wantAsk(t, "with the new password's proof", code, answer, 201, "")
		})
	}
}

// ownsAll makes anna an owner: one that holds users, who may set a
// password without the current one and is held to it where one is given.
func (c changeRig) ownsAll(t *testing.T) {
	t.Helper()
	if _, err := c.st.UpdateUser(t.Context(), "anna", func(u *store.User) error {
		u.Role = store.RoleOwner
		return nil
	}, 0); err != nil {
		t.Fatal(err)
	}
}

// A change of one's own password by a holder of users, proved by the old
// password, does not overwrite one stored meanwhile either, and leaves the
// session unmarked: the password it was marked by is gone.
func TestOwnersOwnPasswordWriteOvertaken(t *testing.T) {
	t.Parallel()
	for _, w := range []struct{ what, code string }{
		{"a proof in the body", "password_proof_wrong"},
		{"a proof in the header", "password_proof_wrong"},
		{"the current password", "password_current_wrong"},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			var m meanwhile
			c := newChangeRig(t, asking, func(o *Options) { o.passwordChecked = m.run })
			c.ownsAll(t)
			token := c.session(t)
			body, header := `{"password":"thief-password-3"`, ""
			switch w.what {
			case "a proof in the body":
				body += `,"proof":"` + c.proof(t, changeOld) + `"`
			case "a proof in the header":
				header = c.proof(t, changeOld)
			default:
				if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
					t.Fatal(err)
				}
				body += `,"current_password":"` + changeOld + `"`
			}
			m.set(func() {
				if err := c.st.SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
					t.Error(err)
				}
			})
			code, answer := askedWith(t, c.ts, "PUT", "/api/v1/users/anna", token, body+`}`, header)
			wantAsk(t, "the overtaken change", code, answer, 403, w.code)
			code, answer = c.newKey(t, token, "")
			wantAsk(t, "the session after it", code, answer, 403, "password_needed")
			c.ownersHolds(t)
		})
	}
}

// A holder of users' own change that the fields refuse, the last owner's
// demotion here, leaves the password as it was.
func TestRefusedOwnersChangeKeepsThePassword(t *testing.T) {
	t.Parallel()
	c := newChangeRig(t)
	c.ownsAll(t)
	if _, err := c.st.UpdateUser(t.Context(), store.BootstrapUser, func(u *store.User) error {
		u.Role = store.RoleViewer
		return nil
	}, 0); err != nil {
		t.Fatal(err)
	}
	token := c.session(t)
	code, body := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", token,
		`{"role":"viewer","password":"`+changeNew+`","proof":"`+c.proof(t, changeOld)+`"}`)
	if code == 200 {
		t.Fatalf("the last owner demoted: %d %s", code, body)
	}
	if _, code, body := opaqueSignIn(t, c.ts, "anna", changeOld, purposeProof); code != 200 {
		t.Errorf("the password does not hold after the refused change: %d %s", code, body)
	}
}
