// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import "testing"

// A one-time code, only digits, is found where its digits stand alone and
// nowhere else: not as part of a longer number, such as the fraction of a
// time, a unix time or an id, where six digits at random are found now and
// then, and so a test that looks for a code by chance fails once in many
// runs.
func TestHoldsSecretDigitsAreFoundAlone(t *testing.T) {
	t.Parallel()
	const stamp = `{"kind":"login","time":"2026-12-27T00:10:58.499873275+01:00","id":1766850123456}`
	for _, c := range []struct{ what, text, secret string }{
		{"a code inside a longer number, its start", "id 1234567 end", "123456"},
		{"a code inside a longer number, its end", "id 9123456 end", "123456"},
		{"a code inside a longer number, its middle", "id 91234567 end", "123456"},
		{"a code at the text's start, in a longer number", "1234567 end", "123456"},
		{"a code at the text's end, in a longer number", "id 9123456", "123456"},
		{"two codes in a row are one longer number", "id 123456123456 end", "123456"},
		{"the fraction of a time, its first window", stamp, "499873"},
		{"the fraction of a time, its second window", stamp, "998732"},
		{"the fraction of a time, its third window", stamp, "987327"},
		{"the fraction of a time, its last window", stamp, "873275"},
		{"a unix time in milliseconds", stamp, "850123"},
		{"no code at all", "nothing here", "123456"},
		{"an empty text", "", "123456"},
	} {
		if HoldsSecret(c.text, c.secret) {
			t.Errorf("%s: %q found in %q", c.what, c.secret, c.text)
		}
	}
}

// A code that stands alone is found wherever it stands: in a JSON field, as
// a pair of a line, between spaces, at both ends of the text, as the whole
// text, and again after a place where it was part of a longer number.
func TestHoldsSecretADigitCodeAloneIsFound(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ what, text string }{
		{"a JSON field", `{"user":"anna","code":"123456"}`},
		{"a pair of a line", "login failed code=123456 remote=127.0.0.1"},
		{"a pair at the line's end", "login failed code=123456"},
		{"between spaces", "the code 123456 was sent"},
		{"at the text's start", "123456 was sent"},
		{"at the text's end", "sent was 123456"},
		{"the whole text", "123456"},
		{"after a newline and before one", "a\n123456\nb"},
		{"beside letters", "a123456b"},
		{"after a sign", "-123456"},
		{"after a point", "58.123456+01:00"},
		{"in a quoted pair", `"123456"`},
		{"after a longer number that holds it", "id 1234567 and 123456"},
		{"before a longer number that holds it", "123456 and id 1234567"},
		{"between two longer numbers", "9123456 and 123456 and 1234569"},
	} {
		if !HoldsSecret(c.text, "123456") {
			t.Errorf("%s: the code is not found in %q", c.what, c.text)
		}
	}
}

// A secret that is not only digits is found wherever it stands, in a longer
// run of digits and letters too: a token, a code with a dash, a secret of
// base32, a password with digits in it. Plain containment is right for
// them, since the chance that such a secret is in a text is nil.
func TestHoldsSecretOthersAreFoundAnywhere(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ what, text, secret string }{
		{"a token inside letters", "xtok-9f3a1y", "tok-9f3a1"},
		{"a code with a dash inside letters", "a12345-67890b", "12345-67890"},
		{"a code with a dash inside digits", "9812345-678901", "12345-67890"},
		{"a secret of digits with a letter, inside digits", "91a234569", "1a2345"},
		{"a digit code with a sign, inside digits", "9-1234569", "-123456"},
		{"a code in quotes inside a longer run of quotes", `x""123456""y`, `"123456"`},
		{"a secret that is the whole text", "tok-9f3a1", "tok-9f3a1"},
		{"a code with a space", "the secret 123 456 here", "123 456"},
	} {
		if !HoldsSecret(c.text, c.secret) {
			t.Errorf("%s: %q is not found in %q", c.what, c.secret, c.text)
		}
	}
	if HoldsSecret("a text without it", "tok-9f3a1") {
		t.Error("a secret that is not there is found")
	}
	if HoldsSecret("", "tok-9f3a1") {
		t.Error("a secret is found in an empty text")
	}
}

// An empty secret is found in every text, the empty one too, as
// strings.Contains has it: a test whose secret was not given fails, and
// does not pass for a check that looked for nothing.
func TestHoldsSecretEmptyIsFoundEverywhere(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"", "x", "123456", `{"code":"123456"}`} {
		if !HoldsSecret(text, "") {
			t.Errorf("an empty secret is not found in %q", text)
		}
	}
}
