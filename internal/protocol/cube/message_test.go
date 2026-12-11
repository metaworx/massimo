// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cube

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// countingReader serves an endless stream of 'x' without a newline and
// counts what was read from it.
type countingReader struct{ n int }

func (c *countingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	c.n += len(p)
	return len(p), nil
}

func TestReadRawLineTooLongStopsReading(t *testing.T) {
	src := &countingReader{}
	_, err := NewReader(src).ReadRaw()
	if !errors.Is(err, ErrLineTooLong) {
		t.Fatalf("err = %v, want ErrLineTooLong", err)
	}
	if limit := MaxLineLength + 64<<10; src.n > limit {
		t.Fatalf("read %d bytes from an endless line, want at most %d", src.n, limit)
	}
}

func TestReadRawLineAtTheLimit(t *testing.T) {
	body := "M:" + strings.Repeat("a", MaxLineLength-2)
	for _, tc := range []struct{ name, in string }{
		{"crlf", body + "\r\nL:x\r\n"},
		{"lf", body + "\nL:x\r\n"},
		{"eof", body},
	} {
		r := NewReader(strings.NewReader(tc.in))
		got, err := r.ReadRaw()
		if err != nil || got != body {
			t.Fatalf("%s: len %d, err %v; want the %d-byte line", tc.name, len(got), err, len(body))
		}
	}
	over := body + "a"
	if _, err := NewReader(strings.NewReader(over + "\r\n")).ReadRaw(); !errors.Is(err, ErrLineTooLong) {
		t.Fatalf("one byte over: err = %v, want ErrLineTooLong", err)
	}
}

func TestReadRawShortLinesAndEOF(t *testing.T) {
	r := NewReader(strings.NewReader("H:a\r\nL:b\r\n"))
	for _, want := range []string{"H:a", "L:b"} {
		if got, err := r.ReadRaw(); err != nil || got != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
	if _, err := r.ReadRaw(); !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want EOF", err)
	}
}
