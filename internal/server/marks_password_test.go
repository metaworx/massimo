// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A session's mark is of the password entered on it: it counts only
// while the user still has that password (asks.go).

import (
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const thiefPassword = "thief-password-3"

// owner makes anna an owner.
func (c changeRig) owner(t *testing.T) {
	t.Helper()
	if _, err := c.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Role = store.RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
}

// marked is a session of anna's with a password entered on it: a key is
// made with a proof of password.
func (c changeRig) marked(t *testing.T, password string) string {
	t.Helper()
	session := c.session(t)
	if code, answer := c.newKey(t, session, c.proof(t, password)); code != 201 {
		t.Fatalf("marking a session: %d %s", code, answer)
	}
	return session
}

// until is the session's password_until in GET /api/v1/me.
func (c changeRig) until(t *testing.T, session string) string {
	t.Helper()
	code, body := callAPI(t, c.ts, "GET", "/api/v1/me", session, "")
	var me struct {
		Until string `json:"password_until"`
	}
	if err := json.Unmarshal([]byte(body), &me); err != nil || code != 200 {
		t.Fatalf("me: %d %s", code, body)
	}
	return me.Until
}

// signsIn checks that anna signs in with password.
func (c changeRig) signsIn(t *testing.T, password string) {
	t.Helper()
	if _, code, body := opaqueSignIn(t, c.ts, "anna", password, ""); code != 200 {
		t.Errorf("anna does not sign in with %q: %d %s", password, code, body)
	}
}

// A mark made with a password no longer counts once the user has another,
// whoever stored it, where the session stands.
func TestMarkEndsWithItsPassword(t *testing.T) {
	t.Parallel()
	for _, w := range []struct {
		what, name string
		change     func(t *testing.T, c changeRig)
	}{
		{"one's own, on another session", "anna", func(t *testing.T, c changeRig) {
			t.Helper()
			if code, body := c.put(t, c.session(t), "anna", changeNew, `,"proof":"`+c.proof(t, changeOld)+`"`); code != 200 {
				t.Fatalf("one's own change: %d %s", code, body)
			}
		}},
		{"another process (massimo user passwd)", "anna", func(t *testing.T, c changeRig) {
			t.Helper()
			if err := storekit.Open(t, c.dir).SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
				t.Fatal(err)
			}
		}},
		{"another process (massimo user rename)", "berta", func(t *testing.T, c changeRig) {
			t.Helper()
			if _, err := storekit.Open(t, c.dir).RenameUser(t.Context(), "anna", "berta", changeNew, 0); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			c := newChangeRig(t, asking)
			thief := c.marked(t, changeOld)
			if c.until(t, thief) == "" {
				t.Fatal("the session is not marked")
			}
			w.change(t, c)
			if until := c.until(t, thief); until != "" {
				t.Errorf("password_until after the change: %s", until)
			}
			code, answer := askedWith(t, c.ts, "POST", "/api/v1/users/"+w.name+"/tokens", thief, `{"label":"kept"}`, "")
			wantAsk(t, "a key by the session marked before", code, answer, 403, "password_needed")
		})
	}
}

// The session that changes its own password stays marked, from when the
// password was entered, whatever let the change through.
func TestMarkFollowsOwnChange(t *testing.T) {
	t.Parallel()
	for _, w := range []struct {
		what   string
		marked bool // the session is marked before the change
		extra  func(t *testing.T, c changeRig) string
	}{
		{"with a proof", false, func(t *testing.T, c changeRig) string { return `,"proof":"` + c.proof(t, changeOld) + `"` }},
		{"with the current password", false, func(t *testing.T, c changeRig) string {
			t.Helper()
			// the current password is checked of a version 1 user alone
			if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
				t.Fatal(err)
			}
			return `,"current_password":"` + changeOld + `"`
		}},
		{"by the mark", true, func(*testing.T, changeRig) string { return "" }},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			clock := newAskClock()
			c := newChangeRig(t, asking, func(o *Options) { o.askClock = clock.now })
			c.owner(t)
			session := c.session(t)
			if w.marked {
				session = c.marked(t, changeOld)
			}
			if code, body := c.put(t, session, "anna", changeNew, w.extra(t, c)); code != 200 {
				t.Fatalf("one's own change: %d %s", code, body)
			}
			code, answer := c.newKey(t, session, "")
			wantAsk(t, "a key after the change", code, answer, 201, "")
			// no longer than the entry's five minutes
			clock.step(passwordFresh + time.Second)
			code, answer = c.newKey(t, session, "")
			wantAsk(t, "a key after the mark's time", code, answer, 403, "password_needed")
		})
	}
}

// One's own password write that a mark lets through is refused where the
// password has changed since: before the body came, or between the ask
// and the write.
func TestOwnWriteByAMarkIsConditional(t *testing.T) {
	t.Parallel()
	const victims = "victim-password-9"
	other := func(t *testing.T, c changeRig) {
		if err := c.st.SetPasswordOpaque(t.Context(), "anna", victims, 0); err != nil {
			t.Error(err)
		}
	}
	t.Run("the body held back", func(t *testing.T) {
		t.Parallel()
		c := newChangeRig(t, asking)
		c.owner(t)
		thief := c.marked(t, changeOld)
		status, body := sendLate(t, c.ts, "PUT", "/api/v1/users/anna", thief, `{"password":"`+thiefPassword+`"}`, func() { other(t, c) })
		if status != 403 || answerCode(body) != "password_needed" {
			t.Errorf("the thief's change: %d %s", status, body)
		}
		c.signsIn(t, victims)
	})
	t.Run("between the ask and the write", func(t *testing.T) {
		t.Parallel()
		var change atomic.Pointer[func()]
		c := newChangeRig(t, asking, func(o *Options) {
			o.writeJudged = func() {
				if f := change.Swap(nil); f != nil {
					(*f)()
				}
			}
		})
		c.owner(t)
		thief := c.marked(t, changeOld)
		f := func() { other(t, c) }
		change.Store(&f)
		code, body := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", thief, `{"display_name":"A","password":"`+thiefPassword+`"}`)
		if code != 403 || answerCode(body) != "password_needed" {
			t.Errorf("the thief's change: %d %s", code, body)
		}
		c.signsIn(t, victims)
	})
}

// An upload a mark let in is not kept where the password changed while the
// file came.
func TestUploadAskedByAMarkOfAnOutdatedPassword(t *testing.T) {
	t.Parallel()
	c := newChangeRig(t, asking)
	c.owner(t)
	thief := c.marked(t, changeOld)
	status, body := sendLate(t, c.ts, "POST", "/api/v1/server-backups/upload", thief, "not a backup", func() {
		if err := c.st.SetPasswordOpaque(t.Context(), "anna", changeNew, 0); err != nil {
			t.Error(err)
		}
	})
	if status != 403 || answerCode(body) != "password_needed" {
		t.Errorf("the upload: %d %s", status, body)
	}
}

// markedOfVersion1 moves anna back to version 1 and returns a session of
// hers with that password entered on it.
func (c changeRig) markedOfVersion1(t *testing.T) string {
	t.Helper()
	if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
		t.Fatal(err)
	}
	session := c.session(t)
	code, body := callAPI(t, c.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+changeOld+`","purpose":"proof"}`)
	var p struct{ Proof string }
	json.Unmarshal([]byte(body), &p)
	if code != 200 || p.Proof == "" {
		t.Fatalf("a proof: %d %s", code, body)
	}
	status, answer := c.newKey(t, session, p.Proof)
	wantAsk(t, "marking a session", status, answer, 201, "")
	return session
}

// The upgrade of a stored record at a sign-in gives the user no other
// password: the marks of the other sessions stand.
func TestMarkStandsThroughAnUpgrade(t *testing.T) {
	t.Parallel()
	c := newChangeRig(t, asking)
	c.owner(t)
	other := c.markedOfVersion1(t)
	c.upgrade(t)
	status, answer := c.newKey(t, other, "")
	wantAsk(t, "a key by the other session after the upgrade", status, answer, 201, "")
}

// An upgrade's proof beside a password as typed makes an ordinary change:
// the other sessions' marks end with the old password.
func TestMarkEndsWithATypedPasswordByAnUpgradeProof(t *testing.T) {
	t.Parallel()
	c := newChangeRig(t, asking)
	c.owner(t)
	other := c.markedOfVersion1(t)
	code, body := c.signInByPassword(t)
	var sess struct{ Token, Upgrade string }
	json.Unmarshal([]byte(body), &sess)
	if code != 200 || sess.Upgrade == "" {
		t.Fatalf("the sign-in: %d %s", code, body)
	}
	code, body = callAPI(t, c.ts, "PUT", "/api/v1/users/anna", sess.Token, `{"password":"`+changeNew+`","proof":"`+sess.Upgrade+`"}`)
	if code != 200 {
		t.Fatalf("a typed password with the upgrade's proof: %d %s", code, body)
	}
	status, answer := c.newKey(t, other, "")
	wantAsk(t, "a key by the other session after it", status, answer, 403, "password_needed")
}

// upgrade signs anna, of version 1, in and moves the record to version 2,
// as the page does.
func (c changeRig) upgrade(t *testing.T) {
	t.Helper()
	code, body := c.signInByPassword(t)
	var sess struct{ Token, Upgrade string }
	json.Unmarshal([]byte(body), &sess)
	if code != 200 || sess.Token == "" || sess.Upgrade == "" {
		t.Fatalf("the sign-in: %d %s", code, body)
	}
	if code, body := c.put(t, sess.Token, "anna", changeOld, `,"proof":"`+sess.Upgrade+`"`); code != 200 {
		t.Fatalf("the upgrade: %d %s", code, body)
	}
}
