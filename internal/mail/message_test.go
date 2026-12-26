// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package mail

import (
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"slices"
	"strings"
	"testing"
	"time"
)

// headerOf reads the headers of a message's data.
func headerOf(t *testing.T, data string) mail.Header {
	t.Helper()
	m, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return m.Header
}

// read is a message's bytes, its headers, its decoded subject and its body.
func read(t *testing.T, m Message) (string, mail.Header, string, string) {
	t.Helper()
	data, err := m.bytes()
	if err != nil {
		t.Fatal(err)
	}
	got, err := mail.ReadMessage(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(got.Body))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(got.Header.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(data)) {
		if len(line) > 1000 || !strings.HasSuffix(line, "\r\n") {
			t.Errorf("line %q", line)
		}
	}
	return string(data), got.Header, subject, string(body)
}

func TestMessage(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	_, h, subject, body := read(t, Message{FromName: "Jürgen", From: "massimo@example.org", ReplyTo: "reply@example.org",
		ToName: "Zoë Example", To: "user@example.org", Subject: "Grüße aus " + strings.Repeat("Zürich ", 25),
		Body: ".a dot\nÄ long line " + strings.Repeat("x", 200) + " = done\n", Date: at, MessageID: "<id@example.org>"})
	for name, want := range map[string]string{
		"Date": at.Format(time.RFC1123Z), "Reply-To": "<reply@example.org>", "Message-Id": "<id@example.org>",
		"Auto-Submitted": "auto-generated", "Mime-Version": "1.0", "Content-Type": "text/plain; charset=utf-8",
		"Content-Transfer-Encoding": "quoted-printable",
	} {
		if got := h.Get(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]string{"From": "Jürgen <massimo@example.org>", "To": "Zoë Example <user@example.org>"} {
		a, err := h.AddressList(name)
		if err != nil || len(a) != 1 || a[0].Name+" <"+a[0].Address+">" != want {
			t.Errorf("%s: %v %v, want %s", name, a, err, want)
		}
	}
	if want := "Grüße aus " + strings.TrimSpace(strings.Repeat("Zürich ", 25)); subject != want {
		t.Errorf("subject %q", subject)
	}
	if want := ".a dot\r\nÄ long line " + strings.Repeat("x", 200) + " = done\r\n"; body != want {
		t.Errorf("body %q", body)
	}
}

// A subject or a name with CR and LF adds no header.
func TestNoInjectedHeader(t *testing.T) {
	_, plain, _, _ := read(t, Message{From: "massimo@example.org", To: "user@example.org"})
	data, h, subject, _ := read(t, Message{FromName: "a\r\nX-Evil: 1", From: "massimo@example.org", ToName: "b\nBcc: x@example.org\r",
		To: "user@example.org", Subject: "c\r\nBcc: y@example.org\r\n\r\nbody"})
	want := func(h mail.Header) (names []string) {
		for k := range h {
			names = append(names, k)
		}
		slices.Sort(names)
		return names
	}
	if !slices.Equal(want(h), want(plain)) {
		t.Errorf("headers %v, want %v in %q", want(h), want(plain), data)
	}
	if !strings.HasPrefix(subject, "c ") || strings.ContainsAny(subject, "\r\n") {
		t.Errorf("subject %q", subject)
	}
}

func TestLongHeaders(t *testing.T) {
	read(t, Message{FromName: strings.Repeat("n", 5000), From: "massimo@example.org", To: "user@example.org",
		Subject: strings.Repeat("s", 5000)})
}

func TestMessageIDGiven(t *testing.T) {
	long := "<" + strings.Repeat("a", 280) + "@example.org>"
	m := Message{From: "massimo@example.org", To: "user@example.org", MessageID: long}
	if _, h, _, _ := read(t, m); h.Get("Message-Id") != long {
		t.Errorf("Message-ID %q", h.Get("Message-Id"))
	}
	for _, id := range []string{"a@example.org", "<a>", "<a@b> <c@d>", "<a@example.org>\r\nX-Evil: 2",
		"<" + strings.Repeat("a", 900) + "@example.org>"} {
		m.MessageID = id
		if _, err := m.bytes(); !errors.Is(err, ErrBadMessageID) {
			t.Errorf("Message-ID %q: %v", id, err)
		}
	}
}

// A name, a subject and a line of a reply lose the characters that reorder
// or hide text.
func TestNoFormatCharacters(t *testing.T) {
	if got := OneLine("a\u202eb\u200bc\ufeffd", 100); got != "abcd" {
		t.Errorf("%q", got)
	}
}

func TestCheckAddress(t *testing.T) {
	for v, ok := range map[string]bool{
		"user@example.org": true, "a.b+c=d@example.org": true, "user@[192.0.2.1]": true,
		"": false, "user": false, "@example.org": false, "user@": false, "a b@example.org": false,
		`"a b"@example.org`: false, "<user@example.org>": false, "Name <user@example.org>": false,
		"a@example.org,b@example.org": false, "user@exämple.org": false, "user@example.org\r\n": false,
		"a@" + strings.Repeat("b", 260): false,
	} {
		if err := CheckAddress(v); (err == nil) != ok {
			t.Errorf("CheckAddress(%q) = %v", v, err)
		}
	}
}

func TestMask(t *testing.T) {
	for v, want := range map[string]string{
		"user@example.org": "u***@example.org", "ü@example.org": "ü***@example.org", "nothing": "***", "@example.org": "***",
	} {
		if got := Mask(v); got != want {
			t.Errorf("Mask(%q) = %q, want %q", v, got, want)
		}
	}
	for v, want := range map[string]string{
		"to <user@example.org>: no":      "to <u***@example.org>: no",
		"bounce+a=example.org@ex.org no": "b***@ex.org no",
		`"a b"@example.org unknown`:      `a***@example.org unknown`,
		"x@[192.0.2.1], y@example.org.":  "x***@[192.0.2.1], y***@example.org.",
		"no address here":                "no address here",
	} {
		if got := maskText(v); got != want {
			t.Errorf("maskText(%q) = %q, want %q", v, got, want)
		}
	}
}

func TestMessageID(t *testing.T) {
	a, err := NewMessageID("massimo@example.org")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewMessageID("massimo@example.org")
	if err != nil || a == b || !strings.HasSuffix(a, "@example.org>") || !strings.HasPrefix(a, "<") {
		t.Errorf("%q %q %v", a, b, err)
	}
	if _, err := NewMessageID("nobody"); err == nil {
		t.Error("an id for no address")
	}
}

func TestCheckUserAddress(t *testing.T) {
	for v, ok := range map[string]bool{
		"user@example.org": true, "a@sub-1.example.org": true, "a@host.local": true, "a@host.internal": true, "a@example.xn--p1ai": true,
		strings.Repeat("a", 64) + "@example.org": true, "a@" + strings.Repeat("b", 63) + ".org": true,
		"a@[127.0.0.1]": false, "a@127.0.0.1": false, "a@0x7f.0x1": false, "root@localhost": false, "a@x": false,
		"a%b@example.org": false, "a!b@example.org": false, strings.Repeat("a", 65) + "@example.org": false,
		"a@ex%ample.org": false, "a@ex!ample.org": false, "a@example.org/x": false, "a@exa_mple.org": false,
		"a@-example.org": false, "a@example-.org": false, "a@example..org": false, "a@example.org.": false,
		"a@" + strings.Repeat("b", 64) + ".org": false,
	} {
		if err := CheckUserAddress(v); (err == nil) != ok {
			t.Errorf("CheckUserAddress(%q) = %v", v, err)
		}
	}
}

// The reply address is checked as the sender and the recipient are.
func TestMessageReplyToChecked(t *testing.T) {
	t.Parallel()
	for _, reply := range []string{"not an address", "reply@example.org\r\nBcc: other@example.org", "Reply <reply@example.org>"} {
		m := Message{From: "massimo@example.org", To: "user@example.org", ReplyTo: reply, Subject: "s", Body: "b"}
		if _, err := m.bytes(); err == nil {
			t.Errorf("%q taken", reply)
		}
	}
}
