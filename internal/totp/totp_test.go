// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package totp

import (
	"bytes"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// rfcSecret is the secret of RFC 6238's SHA-1 test values (Appendix B).
var rfcSecret = []byte("12345678901234567890")

// rfcRows are RFC 6238 Appendix B's rows for SHA-1: a Unix time and its
// code of eight digits.
var rfcRows = []struct {
	unix int64
	code string
}{
	{59, "94287082"},
	{1111111109, "07081804"},
	{1111111111, "14050471"},
	{1234567890, "89005924"},
	{2000000000, "69279037"},
	{20000000000, "65353130"},
}

// checkRFC compares the codes with RFC 6238's, of eight digits and of the
// six an authenticator app shows, which are the last six of the eight.
func checkRFC(t *testing.T) {
	t.Helper()
	for _, r := range rfcRows {
		step := Step(time.Unix(r.unix, 0))
		if got := code(rfcSecret, step, 8); got != r.code {
			t.Errorf("at %d: the code of eight digits %q, want %q", r.unix, got, r.code)
		}
		if got := Code(rfcSecret, step); got != r.code[2:] {
			t.Errorf("at %d: Code %q, want %q", r.unix, got, r.code[2:])
		}
	}
}

func TestRFC6238(t *testing.T) {
	t.Parallel()
	checkRFC(t)
}

// The codes are computed under GODEBUG=fips140=only too, where Go refuses
// HMAC-SHA-1 but for the one place that asks for it.
func TestCodeUnderFIPSOnly(t *testing.T) {
	if !testkit.UnderFIPSOnly(t) {
		return
	}
	checkRFC(t)
}

// A step is 30 seconds.
func TestStep(t *testing.T) {
	t.Parallel()
	for unix, want := range map[int64]int64{0: 0, 29: 0, 30: 1, 59: 1, 60: 2} {
		if got := Step(time.Unix(unix, 0)); got != want {
			t.Errorf("Step at %d: %d, want %d", unix, got, want)
		}
	}
}

// A code is taken for the step of now, the one before and the one after,
// from the first moment of a step to its last, and for no other.
func TestCheckWindow(t *testing.T) {
	t.Parallel()
	const at = int64(37037037)
	for _, now := range []time.Time{time.Unix(at*30, 0), time.Unix(at*30+29, 999_999_999)} {
		for off := int64(-2); off <= 2; off++ {
			step, ok := Check(rfcSecret, Code(rfcSecret, at+off), now, 0)
			if want := off >= -1 && off <= 1; ok != want {
				t.Errorf("at %v, the code of step %+d: taken %v, want %v", now.Unix(), off, ok, want)
			} else if ok && step != at+off {
				t.Errorf("at %v, the code of step %+d: matched %d, want %d", now.Unix(), off, step, at+off)
			}
		}
	}
}

// A step taken is not taken twice, nor is one before it.
func TestCheckTakesNoStepTwice(t *testing.T) {
	t.Parallel()
	const at = int64(37037037)
	now := time.Unix(at*30+10, 0)
	first, ok := Check(rfcSecret, Code(rfcSecret, at), now, 0)
	if !ok || first != at {
		t.Fatalf("the first time: %d, %v", first, ok)
	}
	for off, want := range map[int64]bool{-1: false, 0: false, 1: true} {
		if _, ok := Check(rfcSecret, Code(rfcSecret, at+off), now, first); ok != want {
			t.Errorf("after step %d, the code of step %+d: taken %v, want %v", first, off, ok, want)
		}
	}
}

// A code is taken as an app shows it or as it is pasted, with spaces,
// tabs or line ends in or around it.
func TestCheckTakesSpacedCode(t *testing.T) {
	t.Parallel()
	now := time.Unix(59, 0)
	for _, entered := range []string{"287 082", " 287082", "287082\n", "\t287 082\r\n"} {
		if step, ok := Check(rfcSecret, entered, now, 0); !ok || step != 1 {
			t.Errorf("%q: %d, %v; want it taken for step 1", entered, step, ok)
		}
	}
}

// What is no code of the secret is refused.
func TestCheckRefuses(t *testing.T) {
	t.Parallel()
	now := time.Unix(59, 0)
	for _, entered := range []string{"", "28708", "2870820", "94287082", "287083", "abcdef", "287-082", "287 08", "28708a", "２８７０８２"} {
		if step, ok := Check(rfcSecret, entered, now, 0); ok {
			t.Errorf("%q: taken for step %d", entered, step)
		}
	}
	if _, ok := Check([]byte("another secret, 20 b"), "287082", now, 0); ok {
		t.Error("another secret's code was taken")
	}
}

// A new secret has 160 bits and is new each time.
func TestNewSecret(t *testing.T) {
	t.Parallel()
	a, b := NewSecret(), NewSecret()
	if len(a) != 20 || len(b) != 20 {
		t.Fatalf("secrets of %d and %d bytes, want 20", len(a), len(b))
	}
	if bytes.Equal(a, b) || bytes.Equal(a, make([]byte, 20)) {
		t.Error("a secret that is not random")
	}
}

func TestGroups(t *testing.T) {
	t.Parallel()
	if got, want := Groups(rfcSecret), "GEZD GNBV GY3T QOJQ GEZD GNBV GY3T QOJQ"; got != want {
		t.Errorf("Groups: %q, want %q", got, want)
	}
	// 16 bytes make 26 characters: no padding, the last group shorter.
	if got, want := Groups(rfcSecret[:16]), "GEZD GNBV GY3T QOJQ GEZD GNBV GY"; got != want {
		t.Errorf("Groups of 16 bytes: %q, want %q", got, want)
	}
}

// The link names Massimo, the user and the server (D68).
func TestURI(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, host, want string }{
		{"anna", "massimo.local", "otpauth://totp/Massimo:anna@massimo.local?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"anna@example.org", "box", "otpauth://totp/Massimo:anna@example.org@box?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"a b?c#d/e%f", "box", "otpauth://totp/Massimo:a%20b%3Fc%23d%2Fe%25f@box?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"anna", "", "otpauth://totp/Massimo:anna?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		// A port is left out, and an address's colons are escaped: the
		// label has the one colon that ends the issuer.
		{"anna", "box:8443", "otpauth://totp/Massimo:anna@box?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"anna", "[fe80::1]:443", "otpauth://totp/Massimo:anna@fe80%3A%3A1?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"anna", "[fe80::1]", "otpauth://totp/Massimo:anna@fe80%3A%3A1?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
		{"anna", "fe80::1", "otpauth://totp/Massimo:anna@fe80%3A%3A1?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Massimo"},
	} {
		if got := URI(rfcSecret, c.name, c.host); got != c.want {
			t.Errorf("URI of %q at %q:\n%s\nwant\n%s", c.name, c.host, got, c.want)
		}
	}
}
