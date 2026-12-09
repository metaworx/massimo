// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// userAgent names the tool, and nothing of the project or of anybody.
	userAgent = "pwnedtop"
	// allRanges is every prefix of five hex digits.
	allRanges = 1 << 20
	// maxBody is more than any range is: about 2,000 lines, 100 KB.
	maxBody = 8 << 20
	// maxRetryAfter is the longest a server's Retry-After is waited for.
	maxRetryAfter = time.Minute
)

// hash is a password's SHA-1.
type hash [sha1.Size]byte

// source is where the ranges are read from, and how patiently.
type source struct {
	base   string   // a range's address without its prefix
	ranges []string // the prefixes to read; nil is all of them
	// tries is how many wrong answers a range may give (an MD5 that
	// differs, a line that is not one) before the run stops.
	tries int
	// patience is how long a range is asked for again while it fails in a
	// way that passes (passing) before the run stops.
	patience time.Duration
	timeout  time.Duration // of one request
	// backoff is the wait after a first failure, doubled after each
	// further one, up to maxBackoff.
	backoff, maxBackoff time.Duration
	progress            time.Duration // how often the progress is printed
}

// pwnedPasswords is the range API, all of it. A network or a server that
// is out is waited for half an hour, so that a long scan is not lost to it;
// wrong answers are given up on after a few minutes.
func pwnedPasswords() source {
	return source{
		base:       "https://api.pwnedpasswords.com/range/",
		tries:      10,
		patience:   30 * time.Minute,
		timeout:    30 * time.Second,
		backoff:    500 * time.Millisecond,
		maxBackoff: time.Minute,
		progress:   30 * time.Second,
	}
}

// passing is a failure that is likely to pass by itself: no connection, no
// answer in time, one cut off, a server that is busy or broken.
type passing struct {
	err   error
	after time.Duration // the wait the server asked for, or 0
}

func (p *passing) Error() string { return p.err.Error() }
func (p *passing) Unwrap() error { return p.err }

// count is how many ranges the source has.
func (s source) count() int {
	if s.ranges != nil {
		return len(s.ranges)
	}
	return allRanges
}

// name is the prefix of the i-th range.
func (s source) name(i int) string {
	if s.ranges != nil {
		return s.ranges[i]
	}
	return fmt.Sprintf("%05X", i)
}

// result is what a whole scan found.
type result struct {
	top     *topList
	seen    int64 // the entries of all ranges
	leftOut int64 // those of them the short list holds
}

// scanner is a scan under way, shared by its workers.
type scanner struct {
	src    source
	short  *shortList // nil without -short-list
	client *http.Client

	read, seen, leftOut, retries, received atomic.Int64
	lastFailure                            atomic.Pointer[string]

	mu  sync.Mutex // guards top
	top *topList
}

// scan reads every range of src with o.workers workers and keeps the
// commonest. The first range that is given up on stops the scan.
func scan(ctx context.Context, src source, o options, short *shortList, stderr io.Writer) (result, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = o.workers
	transport.MaxIdleConnsPerHost = o.workers
	// An HTTP/2 connection that has gone silent is found out and replaced,
	// instead of taking one try after the other with it.
	transport.HTTP2 = &http.HTTP2Config{SendPingTimeout: 15 * time.Second, PingTimeout: 15 * time.Second}
	defer transport.CloseIdleConnections()

	// The slack is for hashes that are one when cut (topList.cut).
	s := &scanner{src: src, short: short, client: &http.Client{Transport: transport}, top: newTopList(o.n + o.n/100 + 100)}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	next := make(chan int)
	var workers sync.WaitGroup
	for range o.workers {
		workers.Add(1)
		go func() {
			defer workers.Done()
			var w worker
			for i := range next {
				if err := s.readRange(ctx, src.name(i), &w); err != nil {
					cancel(err) // the first cause is the one kept
					return
				}
			}
		}()
	}

	done := make(chan struct{})
	var reporter sync.WaitGroup
	reporter.Add(1)
	go func() {
		defer reporter.Done()
		s.report(done, stderr)
	}()

feed:
	for i := range src.count() {
		select {
		case next <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(next)
	workers.Wait()
	close(done)
	reporter.Wait()

	if err := context.Cause(ctx); err != nil {
		return result{}, err
	}
	// Never write a list from less than all of it.
	if got := s.read.Load(); got != int64(src.count()) {
		return result{}, fmt.Errorf("%d of %d ranges read", got, src.count())
	}
	return result{top: s.top, seen: s.seen.Load(), leftOut: s.leftOut.Load()}, nil
}

// report prints the progress now and then, until done is closed.
func (s *scanner) report(done <-chan struct{}, w io.Writer) {
	tick := time.NewTicker(s.src.progress)
	defer tick.Stop()
	start := time.Now()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
		}
		read, total := s.read.Load(), int64(s.src.count())
		left := "unknown"
		if read > 0 {
			left = time.Duration(float64(time.Since(start)) / float64(read) * float64(total-read)).Round(time.Second).String()
		}
		fmt.Fprintf(w, "pwnedtop: %d of %d ranges (%.1f %%), %d entries, %.2f GB unpacked, %d retries, %s so far, about %s left\n",
			read, total, 100*float64(read)/float64(total), s.seen.Load(), float64(s.received.Load())/1e9,
			s.retries.Load(), time.Since(start).Round(time.Second), left)
		// Why it is waiting, where it is.
		if f := s.lastFailure.Swap(nil); f != nil {
			fmt.Fprintf(w, "pwnedtop: the last failure since: %s\n", *f)
		}
	}
}

// entry is a line of a range: a hash and how often its password was seen.
type entry struct {
	hash  hash
	count uint64
}

// worker is what one worker uses again from range to range.
type worker struct {
	body    bytes.Buffer
	entries []entry
}

// readRange reads one range, trying again after a failure, and takes its
// entries in.
func (s *scanner) readRange(ctx context.Context, name string, w *worker) error {
	wait := s.src.backoff
	wrong := 0
	var failing time.Time // since when it has failed in a way that passes
	for try := 1; ; try++ {
		err := s.fetch(ctx, name, w)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			break
		}
		// Between half of the wait and all of it, so that the workers an
		// outage stopped together do not all come back together.
		pause := wait/2 + rand.N(wait/2+1)
		var p *passing
		if errors.As(err, &p) {
			if failing.IsZero() {
				failing = time.Now()
			}
			if d := time.Since(failing); d >= s.src.patience {
				return fmt.Errorf("range %s: still failing after %s and %d tries, the last: %w", name, d.Round(time.Second), try, err)
			}
			pause = max(pause, p.after)
		} else if wrong++; wrong >= s.src.tries {
			return fmt.Errorf("range %s: %d wrong answers, the last: %w", name, wrong, err)
		}
		s.retries.Add(1)
		failure := fmt.Sprintf("range %s: %v", name, err)
		s.lastFailure.Store(&failure)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
		wait = min(2*wait, s.src.maxBackoff)
	}

	var short []hash
	if s.short != nil {
		short = s.short.inRange(w.entries[0].hash)
	}
	var leftOut int64
	s.mu.Lock()
	for _, e := range w.entries {
		if contains(short, e.hash) {
			leftOut++
			continue
		}
		s.top.add(e)
	}
	s.mu.Unlock()
	s.seen.Add(int64(len(w.entries)))
	s.leftOut.Add(leftOut)
	s.received.Add(int64(w.body.Len()))
	s.read.Add(1)
	return nil
}

// fetch asks for a range once, holds the answer to its Content-MD5 and
// parses it into w.entries. A failure likely to pass is a *passing.
//
// The request names no Accept-Encoding, so that Go's transport asks for
// gzip and unpacks the answer itself: the API's Content-MD5 is the base64
// of the MD5 of the bytes unpacked, the same with gzip and without.
func (s *scanner) fetch(ctx context.Context, name string, w *worker) error {
	ctx, cancel := context.WithTimeout(ctx, s.src.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.src.base+name, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := s.client.Do(req)
	if err != nil {
		return &passing{err: err}
	}
	defer resp.Body.Close()
	if code := resp.StatusCode; code != http.StatusOK {
		// Read to its end, a short answer leaves the connection usable.
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		err := fmt.Errorf("status %s", resp.Status)
		if code != http.StatusRequestTimeout && code != http.StatusTooManyRequests && code < 500 {
			return err
		}
		p := &passing{err: err}
		if sec, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && sec > 0 {
			p.after = min(time.Duration(min(sec, 3600))*time.Second, maxRetryAfter)
		}
		return p
	}
	w.body.Reset()
	if _, err := w.body.ReadFrom(io.LimitReader(resp.Body, maxBody+1)); err != nil {
		return &passing{err: fmt.Errorf("read: %w", err)}
	}
	if w.body.Len() > maxBody {
		return fmt.Errorf("an answer of more than %d bytes", maxBody)
	}
	sum := md5.Sum(w.body.Bytes())
	if want, got := resp.Header.Get("Content-MD5"), base64.StdEncoding.EncodeToString(sum[:]); want != got {
		return fmt.Errorf("Content-MD5 %q, the answer's is %q", want, got)
	}
	w.entries, err = parseRange(w.entries[:0], name, w.body.Bytes())
	return err
}

// parseRange appends to entries the lines of a range's answer,
// "<35 hex>:<count>", separated by CRLF. A count of 0 is padding, no
// entry. An answer without an entry is an error: no range is empty.
func parseRange(entries []entry, name string, body []byte) ([]entry, error) {
	var digits [2 * sha1.Size]byte
	if copy(digits[:], name) != 5 {
		return entries, fmt.Errorf("a prefix of %d digits", len(name))
	}
	for n := 1; len(body) > 0; n++ {
		var line []byte
		line, body, _ = bytes.Cut(body, []byte("\n"))
		line = bytes.TrimSuffix(line, []byte("\r"))
		var e entry
		err := errors.New("not <35 hex>:<count>")
		if len(line) > 36 && line[35] == ':' {
			copy(digits[5:], line[:35])
			if _, err = hex.Decode(e.hash[:], digits[:]); err == nil {
				e.count, err = strconv.ParseUint(string(line[36:]), 10, 64)
			}
		}
		if err != nil {
			return entries, fmt.Errorf("line %d: %w", n, err)
		}
		if e.count > 0 {
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		return entries, errors.New("an answer without an entry")
	}
	return entries, nil
}
