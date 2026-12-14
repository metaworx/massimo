// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestCutLabel: a label too long is cut at a word boundary with an
// ellipsis, never inside a character, and stays within maxLabel bytes
// (AP MobileApp, D190-B).
func TestCutLabel(t *testing.T) {
	t.Parallel()
	ua := "Mozilla/5.0 (Linux; Android 14; Pixel) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Mobile Safari/537.36"
	exactly := strings.Repeat("a", maxLabel-1) + "b"
	room := strings.Repeat("a", maxLabel-len(ellipsis))
	cases := []struct{ name, in, want string }{
		{"short", "Firefox on the laptop", "Firefox on the laptop"},
		{"exactly at the limit", exactly, exactly},
		{"one over, one word", exactly + "c", room + ellipsis},
		{"ascii at a word", ua, "Mozilla/5.0 (Linux; Android 14; Pixel) AppleWebKit/537.36" + ellipsis},
		{"a space just where the head ends", room + " tail and more", room + ellipsis},
		{"a space just past the room", strings.Repeat("a", 62) + " bcd", strings.Repeat("a", 61) + ellipsis},
		{"a short head falls back to the character cut", "ab " + strings.Repeat("c", 80), "ab " + strings.Repeat("c", 58) + ellipsis},
	}
	for _, c := range cases {
		got := cutLabel(c.in)
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if len(got) > maxLabel {
			t.Errorf("%s: %d bytes, over %d", c.name, len(got), maxLabel)
		}
	}
	// Multibyte: no cut inside a character, the result valid UTF-8.
	for _, in := range []string{
		strings.Repeat("é", 100),
		strings.Repeat("é", 25) + " " + strings.Repeat("é", 25),
		strings.Repeat("日本", 40),
		"x" + strings.Repeat("日", 40),
	} {
		got := cutLabel(in)
		if !utf8.ValidString(got) || len(got) > maxLabel || !strings.HasSuffix(got, ellipsis) {
			t.Errorf("%q: got %q (%d bytes)", in, got, len(got))
		}
	}
	if got := cutLabel(strings.Repeat("é", 25) + " " + strings.Repeat("é", 25)); got != strings.Repeat("é", 25)+ellipsis {
		t.Errorf("multibyte words: got %q", got)
	}
}

// TestSessionLabel: the label asked for wins, else the User-Agent, both cut.
func TestSessionLabel(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("User-Agent", "Massimo/0.18.0 (Android 17; Model) "+strings.Repeat("Mozilla ", 20))
	if got := sessionLabel(r, " Massimo/0.18.0 (Android 17; Model) "); got != "Massimo/0.18.0 (Android 17; Model)" {
		t.Errorf("asked: %q", got)
	}
	if got := sessionLabel(r, "   Firefox on the laptop  "); got != "Firefox on the laptop" {
		t.Errorf("asked, with spaces: %q", got)
	}
	got := sessionLabel(r, "")
	if !strings.HasSuffix(got, "Mozilla"+ellipsis) || len(got) > maxLabel {
		t.Errorf("from the User-Agent: %q", got)
	}
}

// TestSessionLabelFromTheUserAgent: the User-Agent is trimmed as the label
// asked for is, and a blank one gives no label, as an empty one does.
func TestSessionLabelFromTheUserAgent(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ ua, want string }{
		{"   Mozilla/5.0 (X11)  ", "Mozilla/5.0 (X11)"},
		{"      ", ""},
		{"", ""},
		{"  " + strings.Repeat("word ", 20), strings.Repeat("word ", 11) + "word" + ellipsis},
	} {
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("User-Agent", c.ua)
		if got := sessionLabel(r, "  "); got != c.want {
			t.Errorf("User-Agent %q: got %q, want %q", c.ua, got, c.want)
		}
	}
}
