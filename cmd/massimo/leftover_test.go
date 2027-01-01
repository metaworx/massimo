// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/update"
)

// runBare runs the built massimo in dir with args, and vars added to an
// environment without MASSIMO_ variables; it returns the exit status and
// the two outputs.
func runBare(t *testing.T, dir string, vars []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	// A command that runs on, as fakecube would, is ended.
	ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(30*time.Second))
	defer cancel()
	cmd := exec.CommandContext(ctx, builtBinary(t), args...)
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "MASSIMO_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, vars...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

// runLeftover is runBare with no settings file and the data directory
// data.
func runLeftover(t *testing.T, dir, data string, vars []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	return runBare(t, dir, vars, append([]string{"-env", os.DevNull, "-data", data}, args...)...)
}

// nobodyDialled fails the test where a connection to ln waits or was
// taken before the one the test makes now: the listener accepts in the
// order of the connects.
func nobodyDialled(t *testing.T, ln net.Listener) {
	t.Helper()
	own, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer own.Close()
	first, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if first.RemoteAddr().String() != own.LocalAddr().String() {
		t.Error("the command connected")
	}
}

// A command that takes no further argument refuses what its flags leave
// over before it does anything: the flags after it would be unread.
// Nothing is printed to stdout, written, or connected to.
func TestCommandsRefuseALeftoverArgument(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	// The files the commands are given, apart from the directory they
	// run in.
	given := t.TempDir()
	in := func(name, text string) string {
		p := filepath.Join(given, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	backupFile := in("backup.json", "{}\n")
	jarDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(jarDir, "MaxLocalApp.jar"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	const stray = "extra"
	// ADDR is a listener of the case's own, DIR the directory it runs in.
	for _, c := range []struct {
		command string
		args    []string
	}{
		{"backup", []string{"backup", "-addr", "ADDR", stray, "-out", "DIR/out.json"}},
		{"restore", []string{"restore", "-addr", "ADDR", "-from", backupFile, stray, "-dry-run"}},
		{"watch", []string{"watch", "-addr", "ADDR", stray, "-poll", "0"}},
		{"status", []string{"status", "-addr", "ADDR", stray, "-sn", "KEQ0000000"}},
		{"config", []string{"config", stray, "-sn", "KEQ0000000"}},
		{"discover", []string{"discover", "-addr", "127.0.0.1", "-wait", "10ms", stray, "-json"}},
		{"install", []string{"install", "-root", "DIR", "-no-start", "remove", "-dry-run"}},
		{"legacy", []string{"legacy", "-dir", jarDir, "-java", "DIR/no-java", "-out", "DIR/out.txt", stray, "-all"}},
		{"update", []string{"update", "-request", "REQUEST", "-status", "DIR/status.json", stray, "-yes"}},
		{"fakecube", []string{"fakecube", "-fixture", "rooms", "-listen", "127.0.0.1:0", stray, "-apply=false"}},
		{"tls show", []string{"tls", "show", stray, "-x"}},
		{"decode", []string{"decode", in("lines.txt", ""), stray, "-x"}},
		{"version", []string{"version", stray, "-x"}},
		{"version", []string{"--version", stray}},
		{"version", []string{"-v", stray}},
	} {
		t.Run(c.args[0], func(t *testing.T) {
			t.Parallel()
			dir, data := t.TempDir(), t.TempDir()
			ln := testkit.Listen(t)
			request := filepath.Join(t.TempDir(), "update-request")
			if err := os.WriteFile(request, []byte("stable\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			r := strings.NewReplacer("ADDR", ln.Addr().String(), "DIR", dir, "REQUEST", request)
			args := make([]string, len(c.args))
			for i, a := range c.args {
				args[i] = r.Replace(a)
			}
			want := stray
			if c.command == "install" {
				want = "remove"
			}
			code, stdout, stderr := runLeftover(t, dir, data, []string{update.APIVar + "=http://" + ln.Addr().String()}, args...)
			if line := "error: " + c.command + `: unexpected argument "` + want + "\"\n"; code != 1 || !strings.HasSuffix(stderr, line) {
				t.Errorf("exit %d, stderr %q; want 1 and %q", code, stderr, line)
			}
			if stdout != "" {
				t.Errorf("stdout %q", stdout)
			}
			for _, d := range []string{dir, data} {
				if left, err := os.ReadDir(d); err != nil || len(left) != 0 {
					t.Errorf("written: %v %v", left, err)
				}
			}
			if _, err := os.Stat(request); err != nil {
				t.Errorf("the update request was taken: %v", err)
			}
			nobodyDialled(t, ln)
		})
	}
}

// tls self-signed with an argument left over keeps the certificate there
// is: a new one, without the names after the argument, would have every
// browser ask again.
func TestTLSSelfSignedKeepsTheCertificateOnALeftover(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	data := t.TempDir()
	// The certificate is the box CA's, which derives from the key file.
	if err := os.WriteFile(store.IdentityKeyPath(data), store.EncodeIdentityKey(store.NewIdentityKey()), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runLeftover(t, t.TempDir(), data, nil, "tls", "self-signed"); code != 0 {
		t.Fatalf("the certificate to keep: exit %d, stderr %q", code, stderr)
	}
	certPath, keyPath := certs.BoxPaths(data)
	pair := func() (b []byte) {
		t.Helper()
		for _, p := range []string{certPath, keyPath} {
			f, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			b = append(b, f...)
		}
		return b
	}
	before := pair()
	code, stdout, stderr := runLeftover(t, t.TempDir(), data, nil, "tls", "self-signed", "extra", "-names", "box.example")
	if line := `error: tls self-signed: unexpected argument "extra"` + "\n"; code != 1 || !strings.HasSuffix(stderr, line) {
		t.Errorf("exit %d, stderr %q; want 1 and %q", code, stderr, line)
	}
	if stdout != "" {
		t.Errorf("stdout %q", stdout)
	}
	if !bytes.Equal(before, pair()) {
		t.Error("the certificate pair changed")
	}
}

// cube reads every line before it dials: with one refused, an unknown
// flag among them, the lines before it are not sent either.
func TestCubeSendsNothingWhereALineIsRefused(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	for _, c := range []struct {
		what string
		args []string
		want string
	}{
		{"unknown flag", []string{"l:", "-unknown"}, `"-unknown"`},
		{"unreadable line", []string{"l:", "nonsense"}, `"nonsense"`},
		{"portal value", []string{"l:", "-portal", "maybe"}, "cube: -portal must be"},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			ln := testkit.Listen(t)
			args := append([]string{"cube", "-addr", ln.Addr().String()}, c.args...)
			code, stdout, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil, args...)
			if code != 1 || !strings.Contains(stderr, c.want) {
				t.Errorf("exit %d, stderr %q; want 1 and %q", code, stderr, c.want)
			}
			if stdout != "" {
				t.Errorf("stdout %q", stdout)
			}
			nobodyDialled(t, ln)
		})
	}
}
