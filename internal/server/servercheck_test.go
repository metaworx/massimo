// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A sign-in's start confirms the server's CA to a client that knows the
// password: its check is keyed with the KE3 the client makes, over the
// node id and the CA key, and the finish with that KE3 goes as before, a
// session or a proof. A name without a record of version 2 is answered in
// the same shape, its KE2 not opening. The answer alone makes no session
// (AP AppPages v2.2, Block 31, D55-A).
func TestOpaqueServerCheck(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := r.ts, r.s.opts.Store
	rec := opaqueRecord(t, ts, "secret", "anna", "correct horse")
	if code, body := callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"anna","record":"`+rec+`","ksf":"`+store.OpaqueKSF+`"}`); code != 201 {
		t.Fatalf("add: %d %s", code, body)
	}
	if _, err := st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleOperator}, "pw", 0); err != nil { // a password of version 1
		t.Fatalf("add: %v", err)
	}
	der, err := x509.MarshalPKIXPublicKey(&st.CAKey().PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	checkOf := func(ke3 []byte) string {
		h := hmac.New(sha256.New, ke3)
		h.Write([]byte("massimo server check v1\n" + st.NodeID() + "\n" + base64.StdEncoding.EncodeToString(der) + "\n"))
		return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
	}

	for _, purpose := range []string{"", purposeProof} {
		started, code, body, finish := opaqueStart(t, ts, "anna", "correct horse", purpose)
		if code != 200 || started.NodeID != st.NodeID() || started.Check != checkOf(started.ke3) {
			t.Fatalf("start, purpose %q: %d %s", purpose, code, body)
		}
		code, body = finish()
		var made struct{ Token, Proof string }
		json.Unmarshal([]byte(body), &made)
		if code != 200 || (made.Token != "") != (purpose == "") || (made.Proof != "") != (purpose == purposeProof) {
			t.Errorf("finish, purpose %q: %d %s", purpose, code, body)
		}
	}

	for _, c := range []struct{ name, password string }{{"nobody", "correct horse"}, {"bert", "pw"}} {
		started, code, body, finish := opaqueStart(t, ts, c.name, c.password, "")
		if code != 200 || started.NodeID != st.NodeID() || len(started.Check) != 43 || started.KSF != store.OpaqueKSF {
			t.Fatalf("%s: %d %s", c.name, code, body)
		}
		if started.ke3[0] != 1 { // the KE3 opaqueStart makes up where KE2 does not open
			t.Errorf("%s: KE2 opened", c.name)
		}
		if code, body := finish(); code != 401 {
			t.Errorf("%s: finish %d %s", c.name, code, body)
		}
	}

	// A relay has the answer and nothing else: neither what it can make of
	// the check nor of KE2 finishes the sign-in.
	sessions := func() string {
		code, body := callAPI(t, ts, "GET", "/api/v1/users/anna/tokens", "secret", "")
		if code != 200 {
			t.Fatalf("anna's tokens: %d %s", code, body)
		}
		return body
	}
	before := sessions()
	for _, guess := range []func(check, ke2 []byte) []byte{
		func(check, _ []byte) []byte { return append(append([]byte{}, check...), check...) },
		func(_, ke2 []byte) []byte { return ke2[len(ke2)-64:] },
	} {
		started, code, body, _ := opaqueStart(t, ts, "anna", "a relay has none", "")
		if code != 200 {
			t.Fatalf("start: %d %s", code, body)
		}
		check, _ := opaqueB64.DecodeString(started.Check)
		ke2, _ := opaqueB64.DecodeString(started.KE2)
		code, body = callAPI(t, ts, "POST", "/api/v1/login/finish", "", `{"login":"`+started.Login+`","ke3":"`+opaqueB64.EncodeToString(guess(check, ke2))+`"}`)
		if code != 401 {
			t.Errorf("a finish made of the answer: %d %s", code, body)
		}
	}
	if after := sessions(); after != before {
		t.Errorf("anna's sessions and keys %s, before %s", after, before)
	}
}
