// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package password

import (
	"bytes"
	"crypto/fips140"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// testCase is one case of testdata/cases.json (the package comment).
type testCase struct {
	Password string   `json:"password"`
	Context  []string `json:"context"`
	Answer   string   `json:"answer"`
	Why      string   `json:"why"`
}

// hostCase is one host of testdata/cases.json (the package comment).
type hostCase struct {
	Host string `json:"host"`
	Word string `json:"word"`
	Why  string `json:"why"`
}

// hashCase is one text of testdata/cases.json's hashes (the package
// comment).
type hashCase struct {
	Text string `json:"text"`
	SHA1 string `json:"sha1"`
	Why  string `json:"why"`
}

// answers are the answers cases.json names, by their error.
var answers = map[string]error{"ok": nil, "too_short": ErrTooShort, "too_long": ErrTooLong, "context": ErrContext, "common": ErrCommon}

// casesFile is testdata/cases.json.
type casesFile struct {
	Cases  []testCase `json:"cases"`
	Hosts  []hostCase `json:"hosts"`
	Hashes []hashCase `json:"hashes"`
}

func readFile(t *testing.T) casesFile {
	t.Helper()
	b, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var f casesFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		t.Fatalf("cases.json: %v", err)
	}
	if len(f.Cases) == 0 || len(f.Hosts) == 0 || len(f.Hashes) == 0 {
		t.Fatalf("cases.json has %d cases, %d hosts and %d hashes", len(f.Cases), len(f.Hosts), len(f.Hashes))
	}
	return f
}

func readCases(t *testing.T) []testCase {
	t.Helper()
	return readFile(t).Cases
}

// TestCases checks every case of cases.json: the answer it names, for
// the reason it gives.
func TestCases(t *testing.T) {
	for _, c := range readCases(t) {
		want, ok := answers[c.Answer]
		if !ok {
			t.Fatalf("%q: unknown answer %q", c.Why, c.Answer)
		}
		if c.Why == "" || c.Context == nil {
			t.Fatalf("%q: a case has a why and a context, if empty", c.Password)
		}
		if err := Check(c.Password, c.Context...); !errors.Is(err, want) || (want == nil) != (err == nil) {
			t.Errorf("%s: Check(%q) = %v, want %v", c.Why, c.Password, err, want)
		}
	}
}

// TestCasesCountCodePoints holds cases.json to what it is for: at each
// edge of the rule (7, 8, 64 and 65 code points) a password in ASCII,
// one of letters of two bytes, whose bytes answer otherwise, and one
// beyond the basic plane, whose UTF-16 units answer otherwise, so that a
// check counting either fails.
func TestCasesCountCodePoints(t *testing.T) {
	have := map[string]bool{}
	for _, c := range readCases(t) {
		n := utf8.RuneCountInString(c.Password)
		kind := "ascii"
		switch {
		case len(utf16.Encode([]rune(c.Password))) != n:
			kind = "utf16"
		case len(c.Password) != n:
			kind = "bytes"
		}
		have[fmt.Sprintf("%d %s %s", n, kind, c.Answer)] = true
	}
	for _, e := range []struct {
		n      int
		answer string
	}{{MinLength - 1, "too_short"}, {MinLength, "ok"}, {MaxLength, "ok"}, {MaxLength + 1, "too_long"}} {
		for _, kind := range []string{"ascii", "bytes", "utf16"} {
			if k := fmt.Sprintf("%d %s %s", e.n, kind, e.answer); !have[k] {
				t.Errorf("cases.json has no case %q", k)
			}
		}
	}
}

// TestHosts checks every host of cases.json: the server's name
// HostWord takes of it, for the reason it gives.
func TestHosts(t *testing.T) {
	for _, h := range readFile(t).Hosts {
		if h.Why == "" {
			t.Fatalf("%q: a host has a why", h.Host)
		}
		if got := HostWord(h.Host); got != h.Word {
			t.Errorf("%s: HostWord(%q) = %q, want %q", h.Why, h.Host, got, h.Word)
		}
	}
}

// TestCasesHoldTheContext holds cases.json to what the context's cases
// are for: a case of each answer of the rule, and for the words both a
// password refused and its near one taken, so that a check that refuses
// every password with a name given, or none, fails.
func TestCasesHoldTheContext(t *testing.T) {
	have := map[string]int{}
	for _, c := range readCases(t) {
		if len(c.Context) > 0 {
			have["named "+c.Answer]++
		}
		have[c.Answer]++
	}
	for _, k := range []string{"ok", "too_short", "too_long", "common", "context", "named ok", "named common", "named context"} {
		if have[k] == 0 {
			t.Errorf("cases.json has no case %q", k)
		}
	}
}

// TestErrorTexts holds the errors to the rule's numbers: they are what
// a client of the API and the command line read; the context's names no
// word of it.
func TestErrorTexts(t *testing.T) {
	if ErrTooShort.Error() != "password: at least 8 characters" || ErrTooLong.Error() != "password: at most 64 characters" {
		t.Fatalf("the texts: %q, %q", ErrTooShort, ErrTooLong)
	}
	if ErrContext.Error() != "password: contains the user's or the server's name" {
		t.Fatalf("the context's text: %q", ErrContext)
	}
	if ErrCommon.Error() != "password: a common password" {
		t.Fatalf("the common password's text: %q", ErrCommon)
	}
}

// TestContextNotUTF8 checks that a password or a name with bytes that
// are not UTF-8 is checked without a panic, its bad bytes no letter.
func TestContextNotUTF8(t *testing.T) {
	if err := Check("\xffanna\xfe-river", "\xffAnna"); !errors.Is(err, ErrContext) {
		t.Fatalf("anna between bad bytes: %v", err)
	}
	if err := Check("\xff\xfe\xfd\xfc\xfb\xfa\xf9\xf8", "\xff\xfe\xfd\xfc"); err != nil {
		t.Fatalf("a name of bad bytes is no word: %v", err)
	}
}

// TestNotUTF8 checks that bytes that are not UTF-8 count one each and
// do not panic.
func TestNotUTF8(t *testing.T) {
	if err := Check("\xff\xfe\xfd\xfc\xfb\xfa\xf9"); !errors.Is(err, ErrTooShort) {
		t.Fatalf("seven bad bytes: %v", err)
	}
	if err := Check("\xff\xfe\xfd\xfc\xfb\xfa\xf9\xf8"); err != nil {
		t.Fatalf("eight bad bytes: %v", err)
	}
}

// The committed list of common passwords, as tools/pwnedtop wrote it:
// its SHA-256, its entries and the day of the scan, which
// third_party/pwned-passwords/MASSIMO.md names too. A new scan changes
// all three.
const (
	commonSHA256  = "1250efdb1039c45c1cdb2c69023eb88ce783f4d3e608309d9caa0fe15a276f07"
	commonEntries = 10000
	commonScanned = "2026-12-09"
)

// TestCommonList pins the list the binary holds: the bytes of the scan,
// which cannot be had again, 10,000 entries of 5 bytes, strictly
// ascending, which the binary search needs, and its note saying so.
func TestCommonList(t *testing.T) {
	list := Common()
	if sum := sha256.Sum256(list); hex.EncodeToString(sum[:]) != commonSHA256 {
		t.Errorf("common.bin has the SHA-256 %x, want %s", sum, commonSHA256)
	}
	if len(list) != commonEntries*cut {
		t.Fatalf("common.bin has %d bytes, want %d entries of %d", len(list), commonEntries, cut)
	}
	for i := cut; i < len(list); i += cut {
		if bytes.Compare(list[i-cut:i], list[i:i+cut]) >= 0 {
			t.Fatalf("common.bin: the entry %d does not come after the one before", i/cut)
		}
	}
	note, err := os.ReadFile("../../third_party/pwned-passwords/MASSIMO.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{commonSHA256, "10,000", commonScanned} {
		if !strings.Contains(string(note), want) {
			t.Errorf("third_party/pwned-passwords/MASSIMO.md does not name %q", want)
		}
	}
}

// TestHashes checks the SHA-1 the list is asked with against every text
// of cases.json's hashes, which the page's own SHA-1 is held to as well.
func TestHashes(t *testing.T) {
	for _, h := range readFile(t).Hashes {
		if h.Why == "" {
			t.Fatalf("%q: a hash has a why", h.Text)
		}
		if got := digest(h.Text); hex.EncodeToString(got) != h.SHA1 {
			t.Errorf("%s: digest(%q) = %x, want %s", h.Why, h.Text, got, h.SHA1)
		}
	}
}

// TestCommonUnderFIPSOnly runs this test again in a process of its own
// under GODEBUG=fips140=only, where Go refuses SHA-1 but for the lookup's
// own hash (digest): the list is on and a common password is refused,
// with no panic, and enforcement is on again afterwards.
func TestCommonUnderFIPSOnly(t *testing.T) {
	const child = "MASSIMO_TEST_FIPS_ONLY"
	if os.Getenv(child) == "" {
		// The armv6 job runs the test binary under QEMU, which cannot
		// start a copy of it by itself.
		if testing.Short() {
			t.Skip("runs the test binary")
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestCommonUnderFIPSOnly$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1", "GODEBUG=fips140=only")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: TestCommonUnderFIPSOnly") {
			t.Fatalf("under fips140=only: %v\n%s", err, out)
		}
		return
	}
	if !fips140.Enforced() {
		t.Fatal("fips140=only is not enforced")
	}
	if !CommonOn() {
		t.Error("CommonOn false, want the list on")
	}
	for _, pw := range []string{"password1", "PassWord1"} {
		if err := Check(pw); !errors.Is(err, ErrCommon) {
			t.Errorf("Check(%s) = %v, want %v", pw, err, ErrCommon)
		}
	}
	if !fips140.Enforced() {
		t.Error("enforcement is off after a lookup")
	}
}

// TestCommonOff checks the switch: with the list off, a common password
// is taken, the rest of the rule holds, and the list is still there to
// serve; on again, it is refused.
func TestCommonOff(t *testing.T) {
	if !CommonOn() {
		t.Fatal("the list is not on by default")
	}
	UseCommon(false)
	defer UseCommon(true)
	if err := Check("password1"); err != nil || CommonOn() {
		t.Errorf("off: Check(password1) = %v, CommonOn %v", err, CommonOn())
	}
	if err := Check("seven-7"); !errors.Is(err, ErrTooShort) {
		t.Errorf("off, seven characters: %v", err)
	}
	if err := Check("my-massimo-1"); !errors.Is(err, ErrContext) {
		t.Errorf("off, a name: %v", err)
	}
	if len(Common()) == 0 {
		t.Error("off: no list")
	}
	UseCommon(true)
	if err := Check("password1"); !errors.Is(err, ErrCommon) {
		t.Errorf("on again: %v", err)
	}
}
