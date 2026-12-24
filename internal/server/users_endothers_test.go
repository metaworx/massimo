// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// endRig is a secondRig whose log the test reads, with mod set on its
// options.
func endRig(t *testing.T, mod ...func(*Options)) secondRig {
	t.Helper()
	c := newAskClock()
	opts := askingOptions(t, t.TempDir(), "secret")
	opts.askClock = c.now
	opts.AuthFailures = 1000
	for _, m := range mod {
		m(&opts)
	}
	return secondRig{rig: startServer(t, quiet(), withLog(nil), withOptions(opts)), opts: opts, st: opts.Store, clock: c}
}

// endTokens are the three tokens of a user's other devices: a session, a
// key, and the calling session.
type endTokens struct{ other, key, caller string }

// endTokensOf makes them for a user of the rig.
func endTokensOf(t *testing.T, r secondRig, name string) endTokens {
	t.Helper()
	return endTokens{other: signedIn(t, r.st, name), key: userKeyOf(t, r.st, name), caller: signedIn(t, r.st, name)}
}

// endIDs are the ids of an endTokens' tokens.
type endIDs struct{ other, key, caller int64 }

// ids reads them.
func (e endTokens) ids(t *testing.T, r secondRig) endIDs {
	t.Helper()
	id := func(secret string) int64 {
		tok, ok, err := r.st.TokenByHash(t.Context(), store.HashToken(secret))
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return tok.ID
	}
	return endIDs{other: id(e.other), key: id(e.key), caller: id(e.caller)}
}

// alive says, for each of the tokens, whether /api/v1/me lets it in.
func (e endTokens) alive(t *testing.T, r secondRig) (other, key, caller bool) {
	t.Helper()
	ok := func(token string) bool {
		code, _ := callAPI(t, r.ts, "GET", "/api/v1/me", token, "")
		return code == 200
	}
	return ok(e.other), ok(e.key), ok(e.caller)
}

// endedOf reads the answer's ended and end_failed.
func endedOf(text string) (ended []int64, has, failed bool) {
	var got struct {
		Ended     *[]int64 `json:"ended"`
		EndFailed bool     `json:"end_failed"`
	}
	json.Unmarshal([]byte(text), &got)
	if got.Ended != nil {
		ended, has = *got.Ended, true
	}
	return ended, has, got.EndFailed
}

const (
	endNewPassword = "placeholder-pass-9"
	endOwnPath     = "/api/v1/users/anna"
)

// endOwn is an own password change with the current password, more being
// further fields of the body.
func endOwn(more string) string {
	return `{"password":"` + endNewPassword + `","current_password":"` + secondPassword + `"` + more + `}`
}

// A user's own new password with end_others ends the user's other sessions
// and API keys and keeps the calling session; the new password stands, the
// answer names the ids ended, and one Info line says how many, with no
// secret (AP ServerTrust, Block 18, D70-A).
func TestOwnPasswordEndsOthers(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	mark := r.log.Mark()
	ids := e.ids(t, r)
	// what was entered on each session: the ended ones forget it, the kept one keeps it
	now := r.s.askNow()
	for _, id := range []int64{ids.other, ids.caller} {
		r.s.marks.mark(id, now, store.PasswordState{})
		r.s.codeMarks.mark(id, now, store.PasswordState{})
	}
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(`,"end_others":true`))
	if code != 200 {
		t.Fatalf("the change: %d %s", code, text)
	}
	ended, has, failed := endedOf(text)
	if want := []int64{ids.other, ids.key}; !has || failed || !slices.Equal(ended, want) {
		t.Errorf("ended %v (named %v), failed %v, want %v: %s", ended, has, failed, want, text)
	}
	at := r.s.askNow()
	if _, _, ok := r.s.marks.until(ids.other, at); ok {
		t.Error("the ended session keeps the password's mark")
	}
	if _, _, ok := r.s.codeMarks.until(ids.other, at); ok {
		t.Error("the ended session keeps the code's mark")
	}
	if _, _, ok := r.s.marks.until(ids.caller, at); !ok {
		t.Error("the calling session lost the password's mark")
	}
	if _, _, ok := r.s.codeMarks.until(ids.caller, at); !ok {
		t.Error("the calling session lost the code's mark")
	}
	if u := decodeUserView(text); u.Name != "anna" || !u.HasPassword {
		t.Errorf("the answer is not the user's view: %s", text)
	}
	if other, key, caller := e.alive(t, r); other || key || !caller {
		t.Errorf("after: other session %v, key %v, calling session %v", other, key, caller)
	}
	if err := r.st.CheckPassword(t.Context(), "anna", endNewPassword); err != nil {
		t.Errorf("the new password: %v", err)
	}
	const line = "own password set, other sessions and keys ended"
	lines := r.log.Since(mark, func(rec testkit.Record) bool { return rec.Msg == line })
	if len(lines) != 1 {
		t.Fatalf("%d lines of %q", len(lines), line)
	}
	l := lines[0]
	if l.Level != slog.LevelInfo || !strings.Contains(l.Line, "user=anna") || !strings.Contains(l.Line, "ended=2") || !strings.Contains(l.Line, "remote=") {
		t.Errorf("the line: %s", l.Line)
	}
	for _, secret := range []string{e.other, e.key, e.caller, endNewPassword, secondPassword} {
		if strings.Contains(l.Line, secret) {
			t.Errorf("the line holds a secret: %s", l.Line)
		}
	}
}

// Without end_others, or with it false, an own password change ends
// nothing, as before.
func TestOwnPasswordEndsNothingUnasked(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	for _, more := range []string{``, `,"end_others":false`} {
		e := endTokensOf(t, r, "anna")
		code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(more))
		if code != 200 {
			t.Fatalf("the change %q: %d %s", more, code, text)
		}
		if _, has, failed := endedOf(text); has || failed {
			t.Errorf("%q: the answer speaks of ending: %s", more, text)
		}
		if other, key, caller := e.alive(t, r); !other || !key || !caller {
			t.Errorf("%q: other session %v, key %v, calling session %v", more, other, key, caller)
		}
		if err := r.st.SetPassword(t.Context(), "anna", secondPassword, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// end_others goes with one's own new password alone: on another user's
// password, on a request that sets none, on one's own password removed and on
// a user added it is 400, refused before anything is written and never
// ignored.
func TestEndOthersRefusedWhereItDoesNotBelong(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	r.withPassword(t, "bert", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	owner := "secret"
	for what, c := range map[string]struct{ method, path, token, body string }{
		"another's password":     {"PUT", "/api/v1/users/bert", owner, `{"password":"` + endNewPassword + `","end_others":true}`},
		"no password":            {"PUT", endOwnPath, e.caller, `{"display_name":"Anna S.","end_others":true}`},
		"one's own, removed":     {"PUT", endOwnPath, e.caller, `{"password":"","end_others":true}`},
		"a user added":           {"POST", "/api/v1/users", owner, `{"name":"cora","role":"viewer","password":"` + endNewPassword + `","end_others":true}`},
		"another's, by a record": {"PUT", "/api/v1/users/bert", owner, `{"record":"AAAA","ksf":"` + store.OpaqueKSF + `","end_others":true}`},
	} {
		code, text := callAPI(t, r.ts, c.method, c.path, c.token, c.body)
		if code != 400 || !strings.Contains(text, "end_others") {
			t.Errorf("%s: %d %s", what, code, text)
		}
	}
	if code, _ := callAPI(t, r.ts, "GET", "/api/v1/users/cora", owner, ""); code != 404 {
		t.Errorf("the user added with end_others: %d", code)
	}
	if u, _, _ := r.st.User(t.Context(), "anna"); u.DisplayName == "Anna S." {
		t.Error("the display name of a refused request is written")
	}
	for _, name := range []string{"anna", "bert"} {
		if err := r.st.CheckPassword(t.Context(), name, secondPassword); err != nil {
			t.Errorf("the password of %s changed: %v", name, err)
		}
	}
	if other, key, caller := e.alive(t, r); !other || !key || !caller {
		t.Errorf("a refused request ended something: other session %v, key %v, calling session %v", other, key, caller)
	}
}

// A call of an API key that changes its own user's password with end_others
// keeps that key and ends the user's sessions and the other keys, as the
// second factor's setup does.
func TestOwnPasswordByKeyKeepsTheKey(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.key, endOwn(`,"end_others":true`))
	if code != 200 {
		t.Fatalf("the change by a key: %d %s", code, text)
	}
	if ended, _, failed := endedOf(text); len(ended) != 2 || failed {
		t.Errorf("ended %v, failed %v", ended, failed)
	}
	if other, key, caller := e.alive(t, r); other || !key || caller {
		t.Errorf("after: other session %v, the calling key %v, another session %v", other, key, caller)
	}
}

// Where the others cannot be ended once the password is stored, the
// password stands and the answer says end_failed, with no ids and with 200.
func TestOwnPasswordEndFailedKeepsThePassword(t *testing.T) {
	t.Parallel()
	var r secondRig
	var callerID int64
	r = endRig(t, func(o *Options) {
		// the calling session is gone between the two steps: the store then
		// knows no token to keep, and ends nothing
		o.ownPasswordStored = func(string) {
			if _, err := r.st.RevokeToken(t.Context(), callerID); err != nil {
				t.Error(err)
			}
		}
	})
	r.withPassword(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	tok, ok, err := r.st.TokenByHash(t.Context(), store.HashToken(e.caller))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	callerID = tok.ID
	mark := r.log.Mark()
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(`,"end_others":true`))
	if code != 200 {
		t.Fatalf("the change: %d %s", code, text)
	}
	if ended, has, failed := endedOf(text); has || len(ended) != 0 || !failed {
		t.Errorf("ended %v (named %v), failed %v: %s", ended, has, failed, text)
	}
	if err := r.st.CheckPassword(t.Context(), "anna", endNewPassword); err != nil {
		t.Errorf("the new password does not stand: %v", err)
	}
	if other, key, _ := e.alive(t, r); !other || !key {
		t.Errorf("a failed ending ended: other session %v, key %v", other, key)
	}
	if n := r.log.Count(mark, func(rec testkit.Record) bool { return rec.Msg == "own password set, other sessions and keys ended" }); n != 0 {
		t.Errorf("%d lines that say the others were ended", n)
	}
	if n := r.log.Count(mark, func(rec testkit.Record) bool {
		return rec.Level == slog.LevelError && strings.Contains(rec.Msg, "not ended")
	}); n != 1 {
		t.Errorf("%d error lines, want 1", n)
	}
}

// The second factor's code beside the current password comes first: a
// change refused for its code ends nothing, and one that takes it ends the
// others and keeps the session that made it.
func TestOwnPasswordEndsOthersWithAFactor(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(`,"end_others":true`))
	if code != 403 || !strings.Contains(text, "2fa_code_needed") {
		t.Fatalf("without the code: %d %s", code, text)
	}
	if other, key, caller := e.alive(t, r); !other || !key || !caller {
		t.Errorf("a refused change ended something: other session %v, key %v, calling session %v", other, key, caller)
	}
	code, text = callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(`,"end_others":true,"code":"`+r.code(0)+`"`))
	if code != 200 {
		t.Fatalf("with the code: %d %s", code, text)
	}
	if ended, _, _ := endedOf(text); len(ended) != 2 {
		t.Errorf("ended %v", ended)
	}
	if other, key, caller := e.alive(t, r); other || key || !caller {
		t.Errorf("after: other session %v, key %v, calling session %v", other, key, caller)
	}
}

// The OPAQUE path: a password of version 2 set as a record takes end_others
// as the plain one does, and the new password signs in.
func TestOwnOpaqueRecordEndsOthers(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	rec := opaqueRecord(t, r.ts, e.caller, "anna", "opaque-new-1")
	body := `{"record":"` + rec + `","ksf":"` + store.OpaqueKSF + `","current_password":"` + secondPassword + `","end_others":true}`
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, body)
	if code != 200 {
		t.Fatalf("the change: %d %s", code, text)
	}
	if ended, _, failed := endedOf(text); len(ended) != 2 || failed {
		t.Errorf("ended %v, failed %v", ended, failed)
	}
	if other, key, caller := e.alive(t, r); other || key || !caller {
		t.Errorf("after: other session %v, key %v, calling session %v", other, key, caller)
	}
	if _, code, body := opaqueSignIn(t, r.ts, "anna", "opaque-new-1", ""); code != 200 {
		t.Errorf("the new password signs in: %d %s", code, body)
	}
}

// A change made from a session that was made from an API key keeps that key
// and the session, and ends the user's other sessions and keys.
func TestOwnPasswordBySessionOfAKeyKeepsItsKey(t *testing.T) {
	t.Parallel()
	r := endRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	code, body := callAPI(t, r.ts, "POST", "/api/v1/login/key", e.key, `{}`)
	var in struct{ Token string }
	json.Unmarshal([]byte(body), &in)
	if code != 200 || in.Token == "" {
		t.Fatalf("a session of the key: %d %s", code, body)
	}
	other := userKeyOf(t, r.st, "anna")
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, in.Token, endOwn(`,"end_others":true`))
	if code != 200 {
		t.Fatalf("the change: %d %s", code, text)
	}
	ok := func(token string) bool {
		c, _ := callAPI(t, r.ts, "GET", "/api/v1/me", token, "")
		return c == 200
	}
	if !ok(in.Token) || !ok(e.key) {
		t.Errorf("the calling session %v, its key %v: both stay", ok(in.Token), ok(e.key))
	}
	if ok(e.other) || ok(e.caller) || ok(other) {
		t.Errorf("another session %v, a third %v, another key %v: all end", ok(e.other), ok(e.caller), ok(other))
	}
}

// A sign-in begun with the old password does not finish once a new one is
// stored, and a proof of the old one is void: neither can be a session or a
// change that the ending of the others does not see (AP ServerTrust,
// Block 18, the attacker's review, R1). It holds for every password change,
// with end_others or without.
func TestPasswordChangeVoidsTheOldPasswordsSignIns(t *testing.T) {
	t.Parallel()
	for _, end := range []bool{true, false} {
		r := endRig(t)
		r.withPassword(t, "anna", store.RoleOperator)
		e := endTokensOf(t, r, "anna")
		const oldPw, newPw = "opaque-old-1", "opaque-new-2"
		if err := r.st.SetPasswordOpaque(t.Context(), "anna", oldPw, 0); err != nil {
			t.Fatal(err)
		}
		proof := func() string {
			_, code, body := opaqueSignIn(t, r.ts, "anna", oldPw, purposeProof)
			var p struct{ Proof string }
			json.Unmarshal([]byte(body), &p)
			if code != 200 || p.Proof == "" {
				t.Fatal(code, body)
			}
			return p.Proof
		}
		thiefProof, ownerProof := proof(), proof()
		rec := opaqueRecord(t, r.ts, e.caller, "anna", newPw)
		// started with the old password, finished after the change
		c := opaqueClient(t)
		ke1, err := c.GenerateKE1([]byte(oldPw))
		if err != nil {
			t.Fatal(err)
		}
		code, body := callAPI(t, r.ts, "POST", "/api/v1/login/start", "", `{"user":"anna","ke1":"`+opaqueB64.EncodeToString(ke1.Serialize())+`"}`)
		if code != 200 {
			t.Fatal(code, body)
		}
		var st loginStarted
		json.Unmarshal([]byte(body), &st)
		b, _ := opaqueB64.DecodeString(st.KE2)
		ke2, err := c.Deserialize.KE2(b)
		if err != nil {
			t.Fatal(err)
		}
		ke3, _, _, err := c.GenerateKE3(ke2, nil, nil, opaqueOptions(t))
		if err != nil {
			t.Fatal(err)
		}
		more := ""
		if end {
			more = `,"end_others":true`
		}
		code, body = callAPI(t, r.ts, "PUT", endOwnPath, e.caller, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`","proof":"`+ownerProof+`"`+more+`}`)
		if code != 200 {
			t.Fatalf("end_others %v, the change: %d %s", end, code, body)
		}
		code, body = callAPI(t, r.ts, "POST", "/api/v1/login/finish", "", `{"login":"`+st.Login+`","ke3":"`+opaqueB64.EncodeToString(ke3.Serialize())+`"}`)
		if code == 200 || strings.Contains(body, `"token"`) {
			t.Errorf("end_others %v: the sign-in begun with the old password finished: %d %s", end, code, body)
		}
		rec = opaqueRecord(t, r.ts, e.caller, "anna", "thief-pass-3")
		code, _ = callAPI(t, r.ts, "PUT", endOwnPath, e.caller, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`","proof":"`+thiefProof+`"}`)
		if code != 403 {
			t.Errorf("end_others %v: a proof of the old password was taken: %d", end, code)
		}
		if _, code, _ := opaqueSignIn(t, r.ts, "anna", newPw, ""); code != 200 {
			t.Errorf("end_others %v: the new password signs in: %d", end, code)
		}
	}
}
