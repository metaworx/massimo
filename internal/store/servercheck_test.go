// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// The value that confirms a server's CA, against the known answer the
// app's tests read too.
func TestServerCheckVector(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/server_check_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Label  string `json:"label"`
		Key    string `json:"key_hex"`
		KE3    string `json:"ke3"`
		NodeID string `json:"node_id"`
		CAKey  string `json:"ca_key"`
		Check  string `json:"check"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	key, err := hex.DecodeString(v.Key)
	if err != nil || len(key) != 64 || v.Label != serverCheckLabel {
		t.Fatalf("the vector: %d bytes of key, label %q, %v", len(key), v.Label, err)
	}
	ke3, err := base64.RawURLEncoding.DecodeString(v.KE3)
	if err != nil || !bytes.Equal(ke3, key) {
		t.Fatalf("ke3 %s is not the key: %v", v.KE3, err)
	}
	if got := serverCheck(ke3, v.NodeID, v.CAKey); got != v.Check || len(got) != 43 {
		t.Errorf("check %s, want %s", got, v.Check)
	}
}

// A start's check is keyed with the KE3 the client makes, over the
// store's node id and CA key; the same start under another CA gives
// another value, and a store without keys gives none.
func TestServerCheck(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	c := newTestClient(t)
	if _, err := s.AddOpaqueUser(ctx, User{Name: "anna"}, c.register(s, "anna", "correct horse"), OpaqueKSF, 0); err != nil {
		t.Fatal(err)
	}
	start, ke3 := newTestClient(t).login(s, "anna", "correct horse")
	got, err := s.ServerCheck(start)
	if err != nil || ke3 == nil {
		t.Fatalf("check: %v, KE2 opened: %t", err, ke3 != nil)
	}
	der, err := s.Keys().CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	h := hmac.New(sha256.New, ke3)
	h.Write([]byte("massimo server check v1\n" + s.NodeID() + "\n" + base64.StdEncoding.EncodeToString(der) + "\n"))
	if want := base64.RawURLEncoding.EncodeToString(h.Sum(nil)); got != want {
		t.Errorf("check %s, want %s", got, want)
	}

	other := open(t, t.TempDir())
	otherDER, err := other.Keys().CAPublicDER()
	if err != nil || bytes.Equal(der, otherDER) {
		t.Fatalf("the other store's CA: %v", err)
	}
	other.nodeID = s.nodeID // the CA alone differs
	if under, err := other.ServerCheck(start); err != nil || under == "" || under == got {
		t.Errorf("the check under another CA: %q, %v", under, err)
	}

	bare, err := OpenReadOnly(s.dir, Options{NoKeys: true, Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bare.Close() })
	if none, err := bare.ServerCheck(start); err != nil || none != "" {
		t.Errorf("the check of a store without keys: %q, %v", none, err)
	}
}
