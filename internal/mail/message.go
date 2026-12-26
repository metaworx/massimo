// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package mail

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ErrBadAddress is the error of an address that is not one bare ASCII
// address, such as user@example.org.
var ErrBadAddress = errors.New("mail: not a bare ASCII e-mail address")

// ErrBadMessageID is the error of a Message-ID that is not <left@domain>.
var ErrBadMessageID = errors.New("mail: not a Message-ID")

// messageIDRE is a Message-ID in printable ASCII, angle brackets and all.
var messageIDRE = regexp.MustCompile(`^<[!-;=?A-~]+@[!-;=?A-~]+>$`)

// maxMessageID keeps a Message-ID's header line within SMTP's 998 octets.
const maxMessageID = 900

// The longest name and subject, in characters: what is longer is cut, so
// that no header line outgrows what SMTP takes (998 octets).
const (
	maxName    = 100
	maxSubject = 200
)

// foldAt is the length a header line is folded before, where it has a space.
const foldAt = 76

// A Message is one plain text mail to one recipient.
type Message struct {
	FromName  string    // the sender's name; empty for none
	From      string    // the sender's address
	ReplyTo   string    // where replies go; empty for none
	ToName    string    // the recipient's name; empty for none
	To        string    // the recipient's address
	Subject   string    // the subject
	Body      string    // the text, UTF-8, lines ended by "\n"
	MessageID string    // as NewMessageID makes it; empty for a new one
	Date      time.Time // when written; zero for now
}

// CheckAddress returns ErrBadAddress unless v is one bare ASCII address
// with no name and no angle brackets, of at most 254 bytes.
func CheckAddress(v string) error {
	if len(v) > 254 {
		return fmt.Errorf("%w: longer than 254 bytes", ErrBadAddress)
	}
	for i := range len(v) {
		if v[i] <= ' ' || v[i] >= 0x7f {
			return ErrBadAddress
		}
	}
	a, err := mail.ParseAddress(v)
	if err != nil || a.Name != "" || a.Address != v {
		return ErrBadAddress
	}
	return nil
}

// maxLocalPart is SMTP's limit of an address's local part, in bytes.
const maxLocalPart = 64

// userLabel is a label of a mail domain: letters, digits and hyphens, no
// hyphen at an edge, 63 bytes at most.
var userLabel = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)

// CheckUserAddress is CheckAddress held to what a person's address is: a
// domain of two labels or more of a host name's letters, digits and hyphens,
// the last starting with a letter (so no IP address in any writing and no
// address literal), and a local part of 64 bytes at most with no % and no !,
// by which an old relay would pass a mail on to another address. The sender
// and the test mail's recipient, which may be of a smarthost's own network,
// keep CheckAddress.
func CheckUserAddress(v string) error {
	if err := CheckAddress(v); err != nil {
		return err
	}
	at := strings.LastIndexByte(v, '@')
	local, domain := v[:at], v[at+1:]
	if len(local) > maxLocalPart || strings.ContainsAny(local, "%!") {
		return fmt.Errorf("%w: its local part", ErrBadAddress)
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 || slices.ContainsFunc(labels, func(l string) bool { return !userLabel.MatchString(l) }) {
		return fmt.Errorf("%w: its domain", ErrBadAddress)
	}
	if c := labels[len(labels)-1][0] | 0x20; c < 'a' || c > 'z' {
		return fmt.Errorf("%w: its domain", ErrBadAddress)
	}
	return nil
}

// Mask returns an address as a log shows it: the first character of its
// local part and its domain, such as u***@example.org. A string with no
// local part and domain is all stars.
func Mask(addr string) string {
	at := strings.LastIndexByte(addr, '@')
	if at < 1 {
		return "***"
	}
	local := strings.TrimPrefix(addr[:at], `"`)
	r, _ := utf8.DecodeRuneInString(local)
	if local == "" {
		return "***" + addr[at:]
	}
	return string(r) + "***" + addr[at:]
}

// addressRE finds an address inside a line of text: a local part, quoted
// or of anything but the separators of a reply, an at sign and a domain.
var addressRE = regexp.MustCompile(`(?:"[^"]*"|[^\s<>()\[\]",;:@\\]+)@(?:\[[^\]]*\]|[^\s<>()\[\]",;:@'\\]+)`)

// maskText masks every address inside a text.
func maskText(s string) string { return addressRE.ReplaceAllStringFunc(s, Mask) }

// NewMessageID returns a Message-ID of its own in the domain of the sender's
// address, never the host's name, with its angle brackets.
func NewMessageID(sender string) (string, error) {
	if err := CheckAddress(sender); err != nil {
		return "", fmt.Errorf("mail: message id: %w", err)
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("mail: message id: %w", err)
	}
	return "<" + hex.EncodeToString(b) + "@" + domainOf(sender) + ">", nil
}

// domainOf is what follows the last at sign of an address.
func domainOf(addr string) string { return addr[strings.LastIndexByte(addr, '@')+1:] }

// OneLine makes a header's value of s, and a name in a body's: a CR, an LF or a tab is a space,
// other control and format characters (U+202E among them) and bytes that are
// not UTF-8 are dropped, and what is past most characters is cut.
func OneLine(s string, most int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n' || r == '\t' || r == '\u2028' || r == '\u2029':
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	if utf8.RuneCountInString(s) > most {
		s = string([]rune(s)[:most])
	}
	return strings.TrimSpace(s)
}

// header writes one header field, folded at spaces.
func header(w *bytes.Buffer, name, value string) {
	line := name + ":"
	for i, word := range strings.Split(value, " ") {
		if i > 0 && len(line)+1+len(word) > foldAt && strings.TrimSpace(line) != "" {
			w.WriteString(line + "\r\n")
			line = ""
		}
		line += " " + word
	}
	w.WriteString(line + "\r\n")
}

// address is a header's address: the name encoded as needed, or none.
func address(name, addr string) string {
	if name = OneLine(name, maxName); name == "" {
		return "<" + addr + ">"
	}
	return (&mail.Address{Name: name, Address: addr}).String()
}

// bytes is the message as DATA takes it, its addresses checked. A
// Message-ID and a Date it does not name are made.
func (m Message) bytes() ([]byte, error) {
	for _, a := range []struct{ what, addr string }{{"sender", m.From}, {"recipient", m.To}, {"reply", m.ReplyTo}} {
		if a.what == "reply" && a.addr == "" {
			continue
		}
		if err := CheckAddress(a.addr); err != nil {
			return nil, fmt.Errorf("mail: %s address: %w", a.what, err)
		}
	}
	id := m.MessageID
	if id != "" && (len(id) > maxMessageID || !messageIDRE.MatchString(id)) {
		return nil, ErrBadMessageID
	}
	if id == "" {
		var err error
		if id, err = NewMessageID(m.From); err != nil {
			return nil, err
		}
	}
	date := m.Date
	if date.IsZero() {
		date = time.Now()
	}
	var w bytes.Buffer
	header(&w, "Date", date.Format(time.RFC1123Z))
	header(&w, "From", address(m.FromName, m.From))
	header(&w, "To", address(m.ToName, m.To))
	if m.ReplyTo != "" {
		header(&w, "Reply-To", address("", m.ReplyTo))
	}
	header(&w, "Subject", mime.QEncoding.Encode("utf-8", OneLine(m.Subject, maxSubject)))
	header(&w, "Message-ID", id)
	header(&w, "Auto-Submitted", "auto-generated")
	header(&w, "MIME-Version", "1.0")
	header(&w, "Content-Type", "text/plain; charset=utf-8")
	header(&w, "Content-Transfer-Encoding", "quoted-printable")
	w.WriteString("\r\n")
	q := quotedprintable.NewWriter(&w)
	if _, err := q.Write([]byte(m.Body)); err != nil {
		return nil, fmt.Errorf("mail: body: %w", err)
	}
	if err := q.Close(); err != nil {
		return nil, fmt.Errorf("mail: body: %w", err)
	}
	return w.Bytes(), nil
}
