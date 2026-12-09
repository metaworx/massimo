// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"unicode"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/password"
)

// shortList is what -short-list's file says: the SHA-1s of its passwords
// that are too short to be set, which therefore need no place in the list
// (AP CommonPasswords, D2-D).
type shortList struct {
	sum          [sha256.Size]byte // the file's SHA-256
	lines, short int
	hashes       []hash // sorted, each once; 20 bytes an entry
}

// readShortList reads a file of passwords in clear text, one a line, the
// line's end LF or CRLF. Each line of fewer than password.MinLength code
// points, counted as password.Check counts them (a byte that is not UTF-8
// is one), is hashed as written and lower-cased; an empty line is no
// password and is passed over. The file is read a piece at a time, so that
// neither its size nor a line's matters. A file without a short password
// is an error: it is not the list meant.
func readShortList(path string) (*shortList, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sum := sha256.New()
	r := bufio.NewReaderSize(io.TeeReader(f, sum), 64<<10)
	l := &shortList{}
	for {
		line, err := r.ReadSlice('\n')
		long := false
		// A line that overflows the buffer is far from short: the rest of
		// it is read and dropped.
		for errors.Is(err, bufio.ErrBufferFull) {
			long = true
			_, err = r.ReadSlice('\n')
		}
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		// At the end, what is left is a last line without a line's end.
		if err == io.EOF && len(line) == 0 && !long {
			break
		}
		l.lines++
		if !long {
			if rest, ok := bytes.CutSuffix(line, []byte("\n")); ok {
				line = bytes.TrimSuffix(rest, []byte("\r"))
			}
			if n := utf8.RuneCount(line); n > 0 && n < password.MinLength {
				l.short++
				l.hashes = append(l.hashes, sha1.Sum(line))
				if low := lower(line); !bytes.Equal(low, line) {
					l.hashes = append(l.hashes, sha1.Sum(low))
				}
			}
		}
		if err == io.EOF {
			break
		}
	}
	if l.short == 0 {
		return nil, fmt.Errorf("%s: no line of fewer than %d characters", path, password.MinLength)
	}
	slices.SortFunc(l.hashes, compare)
	l.hashes = slices.Compact(l.hashes)
	sum.Sum(l.sum[:0])
	return l, nil
}

// lower lower-cases b a code point at a time, as password.Check does with
// valid UTF-8. It differs for a byte that is not UTF-8, which stays as it
// is here, so that the line's own bytes are hashed, where password's fold
// makes U+FFFD of it.
func lower(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r == utf8.RuneError && n == 1 {
			out = append(out, b[0])
		} else {
			out = utf8.AppendRune(out, unicode.ToLower(r))
		}
		b = b[n:]
	}
	return out
}

func compare(a, b hash) int { return bytes.Compare(a[:], b[:]) }

// inRange is the part of the list that shares h's range, its first five
// hex digits: a few entries to search, for each of a range's 2,000.
func (l *shortList) inRange(h hash) []hash {
	first := hash{h[0], h[1], h[2] & 0xf0}
	last := first
	last[2] |= 0x0f
	for i := 3; i < len(last); i++ {
		last[i] = 0xff
	}
	from, _ := slices.BinarySearchFunc(l.hashes, first, compare)
	to, found := slices.BinarySearchFunc(l.hashes, last, compare)
	if found {
		to++
	}
	return l.hashes[from:to]
}

// contains reports whether the sorted hashes hold h.
func contains(hashes []hash, h hash) bool {
	_, found := slices.BinarySearchFunc(hashes, h, compare)
	return found
}
