// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command pwnedtop makes the list of the commonest passwords: it reads
// every range of Have I Been Pwned's Pwned Passwords range API and writes
// the N hashes with the highest counts, each SHA-1 cut to its first
// bytes, sorted, one after the other with nothing between them
// (AP CommonPasswords, Block 1; README.md). With -short-list, the hashes
// of that clear-text file's passwords too short to be set are left out.
// A maintainer runs it once; it is not part of the program.
//
//	go run ./tools/pwnedtop -o common.bin [-short-list passwords.txt]
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"go.metaworx.ch/massimo/internal/password"
)

const (
	// maxN is the most entries -n takes: the heap is held in memory.
	maxN = 10_000_000
	// minBytes is the shortest cut -bytes takes: of shorter ones so many
	// are the same that the scan could end without N different ones.
	minBytes = 4
)

// options are what the flags say.
type options struct {
	n, bytes, workers int
	out, shortList    string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// The first Ctrl-C stops the scan; a second one ends the process.
	context.AfterFunc(ctx, stop)
	err := run(ctx, os.Args[1:], pwnedPasswords(), os.Stdout, os.Stderr)
	stop()
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(os.Stderr, "pwnedtop: interrupted; nothing written")
		os.Exit(130)
	default:
		fmt.Fprintln(os.Stderr, "pwnedtop:", err)
		os.Exit(1)
	}
}

// parse reads the flags.
func parse(args []string, stderr io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("pwnedtop", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.n, "n", 10_000, "how many of the commonest to write")
	fs.IntVar(&o.bytes, "bytes", 5, "how many bytes of each SHA-1 to write, 4 to 20")
	fs.StringVar(&o.out, "o", "", "the file to write (required)")
	fs.IntVar(&o.workers, "workers", 64, "how many ranges to fetch at a time, 1 to 512")
	fs.StringVar(&o.shortList, "short-list", "", fmt.Sprintf(
		"a file of passwords in clear text, one a line: those of fewer than %d characters are left out", password.MinLength))
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	switch {
	case fs.NArg() > 0:
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	case o.out == "":
		return o, errors.New("-o, the file to write, is missing")
	case o.n < 1 || o.n > maxN:
		return o, fmt.Errorf("-n %d: from 1 to %d", o.n, maxN)
	case o.bytes < minBytes || o.bytes > 20:
		return o, fmt.Errorf("-bytes %d: from %d to 20", o.bytes, minBytes)
	case o.workers < 1 || o.workers > 512:
		return o, fmt.Errorf("-workers %d: from 1 to 512", o.workers)
	}
	return o, nil
}

// run is the command: the flags read, the short list read, every range of
// src scanned, the file written, and what was done printed to stdout.
// The progress goes to stderr. On an error nothing is written, but for a
// finished list that o.out would not take, which is saved aside.
func run(ctx context.Context, args []string, src source, stdout, stderr io.Writer) error {
	o, err := parse(args, stderr)
	if err != nil {
		return err
	}
	// Found out now, not after the scan.
	if err := writable(o.out); err != nil {
		return err
	}
	var short *shortList
	if o.shortList != "" {
		if short, err = readShortList(o.shortList); err != nil {
			return fmt.Errorf("short list: %w", err)
		}
		fmt.Fprintf(stderr, "pwnedtop: short list read: %d lines, %d of them short\n", short.lines, short.short)
	}

	start := time.Now()
	res, err := scan(ctx, src, o, short, stderr)
	if err != nil {
		return err
	}
	data, nth, err := res.top.cut(o.n, o.bytes)
	if err != nil {
		return err
	}
	file, writeErr := o.out, writeFile(o.out, data)
	if writeErr != nil {
		// The scan is not to be lost to this.
		if file, err = saveAside(data); err != nil {
			return errors.Join(writeErr, fmt.Errorf("save the list aside: %w", err))
		}
		writeErr = fmt.Errorf("%w; the list is saved in %s", writeErr, file)
	}

	fmt.Fprintf(stdout, "date: %s\n", start.UTC().Format("2006-01-02"))
	fmt.Fprintf(stdout, "ranges read: %d\n", src.count())
	fmt.Fprintf(stdout, "entries seen: %d\n", res.seen)
	if short != nil {
		fmt.Fprintf(stdout, "short list's SHA-256: %x\n", short.sum)
		fmt.Fprintf(stdout, "short list's lines: %d\n", short.lines)
		fmt.Fprintf(stdout, "of them short: %d\n", short.short)
		fmt.Fprintf(stdout, "entries left out: %d\n", res.leftOut)
	}
	fmt.Fprintf(stdout, "entries written: %d, of %d bytes each\n", o.n, o.bytes)
	fmt.Fprintf(stdout, "count of the N-th (N = %d): %d\n", o.n, nth)
	fmt.Fprintf(stdout, "file's SHA-256: %x\n", sha256.Sum256(data))
	fmt.Fprintf(stdout, "file: %s\n", file)
	fmt.Fprintf(stdout, "took: %s\n", time.Since(start).Round(time.Second))
	return writeErr
}

// saveAside writes data to a new file in the temporary directory and gives
// its name.
func saveAside(data []byte) (string, error) {
	f, err := os.CreateTemp("", "pwnedtop-*.bin")
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return "", err
	}
	return f.Name(), nil
}

// writable reports why path could not be written: it is a directory, or no
// file can be made beside it.
func writable(path string) error {
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return fmt.Errorf("-o %s: is a directory", path)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".pwnedtop-*")
	if err != nil {
		return fmt.Errorf("-o %s: %w", path, err)
	}
	f.Close()
	if err := os.Remove(f.Name()); err != nil {
		return fmt.Errorf("-o %s: %w", path, err)
	}
	return nil
}

// writeFile writes data to path atomically: into a file beside it, which
// then takes its name.
func writeFile(path string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".pwnedtop-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
			err = fmt.Errorf("write %s: %w", path, err)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	// A temporary file is its owner's alone; this one is a file like any.
	if err = os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
