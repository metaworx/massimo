// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A code of the factor entered a moment ago (AP SecondFactor v1.12, Block
// 16).

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// fresh reports whether GET /api/v1/me says a code stands for the session.
func (r secondRig) fresh(t *testing.T, bearer string) bool {
	t.Helper()
	return r.me(t, bearer).CodeUntil != nil
}

// Each way to enter a code of the factor on a session counts for five
// minutes: the sign-in's second step, the unlock, a proof of the password
// given with a code; the first code of a factor too
// (TestANewSetupAfterTurningOff).
func TestWhatMakesACodeFresh(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 100 })
	olga, codes := r.withSecond(t, "olga", store.RoleOwner)
	take := func() string {
		next := codes[0]
		codes = codes[1:]
		return next
	}
	stale := func(what, sess string) {
		t.Helper()
		if !r.fresh(t, sess) {
			t.Errorf("%s: no code stands", what)
		}
		r.clock.step(passwordFresh + time.Second)
		if r.fresh(t, sess) {
			t.Errorf("%s: it stands after five minutes", what)
		}
	}
	stale("the sign-in", passedSession(t, r, "olga", take()))

	sess := r.session(t, olga, false)
	if r.fresh(t, sess) {
		t.Fatal("fresh without a code")
	}
	r.unlock(t, sess, take()).want(t, "the unlock", 200, "")
	stale("the unlock", sess)

	step := pendingFor(t, r.ts, "olga", `,"purpose":"proof"`)
	proof := answerSecond(t, r.ts, step.Pending, "recovery", take())
	if proof.Proof == "" {
		t.Fatalf("the proof: %s", proof.text)
	}
	sess = r.session(t, olga, false)
	factorCall(t, r, "POST", factorPath("olga")+"/recovery", sess, "", proof.Proof).want(t, "new codes with a proof that came with a code", 200, "")
	if !r.fresh(t, sess) {
		t.Error("the proof: no code stands")
	}
}

// A password alone, a provider's sign-in and a one-time code count for
// nothing.
func TestWhatMakesNoCodeFresh(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	r := newSecondRig(t, passwordNotAsked)
	anna, _ := r.withSecond(t, "anna", store.RoleViewer)
	if r.fresh(t, providerSession(t, r, idp, anna.ID)) {
		t.Error("fresh by the provider's sign-in")
	}
	vera := r.withPassword(t, "vera", store.RoleViewer)
	pw := signInAs(t, r.ts, "vera", "")
	if pw.Token == "" || r.fresh(t, pw.Token) {
		t.Errorf("fresh by a password: %s", pw.text)
	}
	sess := r.session(t, vera, false)
	r.unlock(t, sess, r.codeFor(t, vera)).want(t, "a one-time code", 200, "")
	if r.fresh(t, sess) {
		t.Error("fresh by a one-time code")
	}
}

// Without a fresh code, turning the factor off, new recovery codes and
// switching it off at the provider sign-in take one in the request; a wrong
// one is counted against the factor, and changes nothing.
func TestAChangeTakesACodeAgain(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked, func(o *Options) { o.AuthFailures = 100 })
	anna, codes := r.withSecond(t, "anna", store.RoleViewer)
	if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
		t.Fatal(err)
	}
	sess := r.session(t, anna, true)
	changes := []struct{ method, path, field string }{
		{"PUT", providerFactorPath("anna"), `"required":false,`},
		{"POST", factorPath("anna") + "/recovery", ""},
		{"DELETE", factorPath("anna"), ""},
	}
	for _, c := range changes {
		bare := ""
		if c.field != "" {
			bare = `{"required":false}`
		}
		factorCall(t, r, c.method, c.path, sess, bare, "").want(t, c.method+" without a code", 403, "2fa_code_needed")
		factorCall(t, r, c.method, c.path, sess, `{`+c.field+`"code":"`+r.wrongCode()+`"}`, "").want(t, c.method+" with a wrong one", 403, "2fa_code_wrong")
	}
	f, has, err := r.st.Factor(t.Context(), anna.ID)
	if err != nil || !has || f.Failures != len(changes) || !providerAsked(t, r, anna) {
		t.Fatalf("after the refusals: %v, %d failures, %v", has, f.Failures, err)
	}
	factorCall(t, r, "PUT", providerFactorPath("anna"), sess, `{"required":false,"code":"`+codes[0]+`"}`, "").want(t, "off at the provider", 200, "")
	// that code stands now
	r.clock.step(passwordFresh - time.Minute)
	a := factorCall(t, r, "POST", factorPath("anna")+"/recovery", sess, "", "")
	a.want(t, "new codes within five minutes", 200, "")
	// a code sent with it is not judged then: the password's question may
	// have taken the same one just before
	factorCall(t, r, "POST", factorPath("anna")+"/recovery", sess, `{"code":"`+codes[0]+`"}`, "").want(t, "with a code used already", 200, "")
	r.clock.step(2 * time.Minute)
	factorCall(t, r, "DELETE", factorPath("anna"), sess, "", "").want(t, "turned off after them", 403, "2fa_code_needed")
	factorCall(t, r, "DELETE", factorPath("anna"), sess, `{"code":"`+r.code(0)+`"}`, "").want(t, "turned off with the app's code", 200, "")
}

// After turning the factor off the session is unmarked, and sets a new one
// up without a one-time code within five minutes, and not after them where
// the user needs a factor.
func TestANewSetupAfterTurningOff(t *testing.T) {
	t.Parallel()
	for _, late := range []bool{false, true} {
		r := limitedRig(t)
		_, codes := r.withSecond(t, "anna", store.RoleOperator)
		sess := passedSession(t, r, "anna", codes[0])
		factorCall(t, r, "DELETE", factorPath("anna"), sess, "", "").want(t, "turned off", 200, "")
		if r.marked(t, sess) {
			t.Fatal("still marked")
		}
		if late {
			r.clock.step(passwordFresh + time.Second)
			factorCall(t, r, "POST", factorPath("anna"), sess, "", "").want(t, "after five minutes", 403, "2fa_setup_code_needed")
			continue
		}
		start := factorCall(t, r, "POST", factorPath("anna"), sess, "", "")
		start.want(t, "within five minutes", 200, "")
		// the first code may come later than the five minutes
		r.clock.step(passwordFresh + time.Second)
		factorCall(t, r, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "its first code", 200, "")
		if !r.fresh(t, sess) {
			t.Error("the first code of a factor does not count")
		}
	}
}

// A wrong code of such a change comes from the user's own session, which is
// asked for the password: no notification tells of it (D89-A).
func TestAWrongCodeOfOnesOwnChangeIsNotPushed(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := newSecondRig(t, passwordNotAsked, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(_ int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, fmt.Sprint(n.Values["event"]))
		})}
	})
	anna, _ := r.withSecond(t, "anna", store.RoleViewer)
	sess := r.session(t, anna, true)
	subscribePush(t, r, "anna", sess)
	factorCall(t, r, "DELETE", factorPath("anna"), sess, `{"code":"`+r.wrongCode()+`"}`, "").want(t, "a wrong code", 403, "2fa_code_wrong")
	factorCall(t, r, "DELETE", factorPath("anna"), sess, `{"code":"`+r.code(0)+`"}`, "").want(t, "the right one", 200, "")
	testkit.Eventually(t, "the turn-off told", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Contains(told, factorOff)
	})
	mu.Lock()
	defer mu.Unlock()
	if slices.Contains(told, factorWrongCode) {
		t.Errorf("told: %v", told)
	}
}
