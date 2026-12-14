// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"reflect"
	"testing"
)

// The known answers of the key file's derivations (AP ServerTrust v1.1,
// Block 2), read by these tests and later by the app's: a fixed fake key
// file, the CA key's public key and the signing key's, and a signature
// of a fixed text, which Ed25519 makes the same every time.
const identityVectorFile = "testdata/identity_key_vector.json"

// identityVector is testdata/identity_key_vector.json.
type identityVector struct {
	Note string `json:"note"`
	// KeyHex is the 96 bytes of the fake key file; KeyFile its text.
	KeyHex  string `json:"key_hex"`
	KeyFile string `json:"key_file"`
	CA      struct {
		Label      string   `json:"label"`
		Labels     []string `json:"retry_labels"`
		Rule       string   `json:"retry_rule"`
		HKDFHex    string   `json:"hkdf_hex"`
		PrivateHex string   `json:"private_hex"`
		PublicSPKI string   `json:"public_spki_der_base64"`
		Print      string   `json:"fingerprint"`
	} `json:"ca"`
	Signing struct {
		Label     string `json:"label"`
		SeedHex   string `json:"seed_hex"`
		Public    string `json:"public_base64"`
		Print     string `json:"fingerprint"`
		Text      string `json:"text"`
		Signature string `json:"signature_base64"`
	} `json:"signing"`
	Opaque struct {
		PublicHex string `json:"public_hex"`
		Print     string `json:"fingerprint"`
	} `json:"opaque"`
	// Certificates are what the CA key makes, internal/certs' to check
	// (TestServerTrustVector); kept as they are, and last in the file.
	Certificates json.RawMessage `json:"certificates,omitempty"`
}

// vectorText is the text the vector's signature is of.
const vectorText = "massimo identity vector v1: a fixed text"

// fakeKeyBytes are the 96 bytes of the vector's key file: made up, no
// secret of any box, and saying so in its own bytes. The first 32 are a
// ristretto255 scalar (the last byte below 0x10, so that the number is
// under the group's order), the other 64 the seed.
func fakeKeyBytes() []byte {
	b := make([]byte, IdentityKeyLen)
	copy(b, "FAKE-TEST-KEY-NOT-A-SECRET")
	b[31] = 0x01
	copy(b[32:], "FAKE TEST SEED, NOT A SECRET OF ANY BOX; ONLY FOR THE KNOWN-ANSWER TESTS.")
	return b
}

// vectorOf computes the vector's answers from the key bytes, as the
// vector file is made and as the Go code derives.
func vectorOf(t *testing.T, key []byte) identityVector {
	t.Helper()
	ks, err := DeriveKeys(key)
	if err != nil {
		t.Fatal(err)
	}
	var v identityVector
	v.Note = "FAKE TEST KEY, NOT A SECRET OF ANY BOX: the known answers of the key file's derivations (docs/store.md, \"The key file\"). " +
		"The CA key is HKDF-SHA256 (no salt) of the 96 key bytes with the info label and 32 bytes of output, read as a P-256 scalar; " +
		"where the 32 bytes are no scalar from 1 to the order less one, the next label is tried, the label with a space and its number after it (retry_labels), from 1. " +
		"The signing key is the Ed25519 key of the seed HKDF-SHA256 gives with its label. The key file's text is a PEM block of 96 bytes."
	v.KeyHex = hex.EncodeToString(key)
	v.KeyFile = string(EncodeIdentityKey(key))
	raw, err := hkdf.Key(sha256.New, key, nil, caLabel, 32)
	if err != nil {
		t.Fatal(err)
	}
	v.CA.Label, v.CA.Rule = caLabel, "try the label, then the label and \" 1\", \" 2\", and on, up to 64 tries"
	v.CA.Labels = []string{caLabelN(1), caLabelN(2)}
	v.CA.HKDFHex = hex.EncodeToString(raw)
	v.CA.PrivateHex = hex.EncodeToString(ks.CA.D.FillBytes(make([]byte, 32)))
	der, err := ks.CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	v.CA.PublicSPKI, v.CA.Print = base64.StdEncoding.EncodeToString(der), Fingerprint(der)
	seed, err := hkdf.Key(sha256.New, key, nil, signingLabel, 32)
	if err != nil {
		t.Fatal(err)
	}
	v.Signing.Label, v.Signing.SeedHex = signingLabel, hex.EncodeToString(seed)
	pub := ks.SigningPublic()
	v.Signing.Public, v.Signing.Print = base64.StdEncoding.EncodeToString(pub), Fingerprint(pub)
	v.Signing.Text = vectorText
	v.Signing.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(ks.Signing, []byte(vectorText)))
	v.Opaque.PublicHex, v.Opaque.Print = hex.EncodeToString(ks.opaquePublic), Fingerprint(ks.opaquePublic)
	return v
}

// The derivations give the vector's answers, the vector's key file is
// the fake one, its signature verifies under the public key it names, and
// a change of one byte of the key changes every key. With
// MASSIMO_WRITE_IDENTITY_VECTOR=1 the file is written again from the
// derivations, which a deliberate change of them needs.
func TestIdentityKeyVector(t *testing.T) {
	t.Parallel()
	key := fakeKeyBytes()
	if os.Getenv("MASSIMO_WRITE_IDENTITY_VECTOR") == "1" {
		v := vectorOf(t, key)
		var old identityVector
		if b, err := os.ReadFile(identityVectorFile); err == nil {
			if err := json.Unmarshal(b, &old); err != nil {
				t.Fatal(err)
			}
		}
		v.Certificates = old.Certificates
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(identityVectorFile, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(identityVectorFile)
	if err != nil {
		t.Fatal(err)
	}
	var want identityVector
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	got := vectorOf(t, key)
	got.Certificates = want.Certificates
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the derivations changed: got\n%+v\nvector\n%+v", got, want)
	}
	parsed, err := ParseIdentityKey([]byte(want.KeyFile))
	if err != nil || hex.EncodeToString(parsed) != want.KeyHex {
		t.Fatalf("the vector's key file: %v", err)
	}
	if parsed[31] > 0x0f || string(parsed[:4]) != "FAKE" {
		t.Error("the vector's key file is not the obvious fake one")
	}
	pub, _ := base64.StdEncoding.DecodeString(want.Signing.Public)
	sig, _ := base64.StdEncoding.DecodeString(want.Signing.Signature)
	if !ed25519.Verify(pub, []byte(want.Signing.Text), sig) {
		t.Error("the vector's signature does not verify")
	}
	if want.CA.Label != "massimo identity ca v1" || want.Signing.Label != "massimo identity signing v1" {
		t.Errorf("the labels: %q %q", want.CA.Label, want.Signing.Label)
	}

	other := fakeKeyBytes()
	other[95] ^= 1
	if o := vectorOf(t, other); o.CA.PublicSPKI == want.CA.PublicSPKI || o.Signing.Public == want.Signing.Public {
		t.Error("another key file gave the same keys")
	}
	// the derived keys are the file's alone: the OPAQUE public key is the
	// file's scalar's, the same whatever the labels
	if want.Opaque.PublicHex == "" || want.Opaque.Print != Fingerprint(mustHex(t, want.Opaque.PublicHex)) {
		t.Errorf("the OPAQUE public key: %+v", want.Opaque)
	}
}

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The CA key's label retry: the first label is no scalar of the group
// (zero, or the order itself, or above), the next is taken, its label
// the first's with a space and its number; the keys of the first tries
// that are scalars are used as they come.
func TestDeriveCARetry(t *testing.T) {
	t.Parallel()
	order := elliptic.P256().Params().N
	good := make([]byte, 32)
	good[31] = 0x07
	for _, tc := range []struct {
		name string
		bad  [][]byte // the 32 bytes of each try before the good one
	}{
		{"a first try that is zero", [][]byte{make([]byte, 32)}},
		{"a first try that is the order", [][]byte{order.FillBytes(make([]byte, 32))}},
		{"two tries above the order", [][]byte{new(big.Int).Add(order, big.NewInt(5)).FillBytes(make([]byte, 32)),
			{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}}},
		{"none", nil},
	} {
		var asked []string
		k, err := deriveCA(func(label string) ([]byte, error) {
			asked = append(asked, label)
			if n := len(asked) - 1; n < len(tc.bad) {
				return tc.bad[n], nil
			}
			return good, nil
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(asked) != len(tc.bad)+1 || asked[0] != "massimo identity ca v1" {
			t.Fatalf("%s: asked %q", tc.name, asked)
		}
		for n, label := range asked {
			if want := caLabelN(n); label != want {
				t.Errorf("%s: try %d asked %q, want %q", tc.name, n, label, want)
			}
		}
		if len(asked) > 1 && asked[1] != "massimo identity ca v1 1" {
			t.Errorf("%s: the second label %q", tc.name, asked[1])
		}
		if k.D.Cmp(big.NewInt(7)) != 0 {
			t.Errorf("%s: the key %v", tc.name, k.D)
		}
	}
	// never a scalar: refused after the tries
	if _, err := deriveCA(func(string) ([]byte, error) { return make([]byte, 32), nil }); err == nil {
		t.Error("a key out of range every time was taken")
	}
	// the source's own error is the answer
	boom := errors.New("boom")
	if _, err := deriveCA(func(string) ([]byte, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Errorf("a failing source: %v", err)
	}
}
