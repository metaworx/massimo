// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"crypto/tls"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
)

// serve -h, and the usage after a flag serve does not know, name the
// variables of the token and the TLS key and print neither's value, from
// the environment or from the settings file.
func TestServeHelpPrintsNoSecret(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	const token, keyPath = "placeholder-token-not-real", "/placeholder/tls-key-not-real.pem"
	lines := []string{tokenVar + "=" + token, env.TLSKey + "=" + keyPath}
	settingsFile := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(settingsFile, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		env  []string
	}{
		{"the environment", append([]string{env.FileVar + "=" + os.DevNull}, lines...)},
		{"the settings file", []string{env.FileVar + "=" + settingsFile}},
	} {
		for _, arg := range []string{"-h", "-no-such-flag"} {
			cmd := exec.Command(builtBinary(t), "-data", t.TempDir(), "serve", arg)
			for _, kv := range os.Environ() {
				if !strings.HasPrefix(kv, "MASSIMO_") {
					cmd.Env = append(cmd.Env, kv)
				}
			}
			cmd.Env = append(cmd.Env, c.env...)
			// Both end with an error, after the usage.
			out, _ := cmd.CombinedOutput()
			for _, want := range []string{"default " + tokenVar, "default " + env.TLSKey} {
				if !strings.Contains(string(out), want) {
					t.Errorf("%s, serve %s: the usage does not say %q:\n%s", c.name, arg, want, out)
				}
			}
			for _, secret := range []string{token, keyPath} {
				if strings.Contains(string(out), secret) {
					t.Errorf("%s, serve %s prints %q:\n%s", c.name, arg, secret, out)
				}
			}
		}
	}
}

// Without -token serve asks for the token of the environment or of the
// settings file; -token given wins over both, and given empty asks for
// none.
func TestServeTakesTheToken(t *testing.T) {
	t.Parallel()
	const token, other = "placeholder-token-1", "placeholder-token-2"
	settingsFile := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(settingsFile, []byte(tokenVar+"="+token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inEnv := []string{tokenVar + "=" + token}
	inFile := []string{env.FileVar + "=" + settingsFile}
	for _, c := range []struct {
		name      string
		env, args []string
		want      string // the token asked for; empty: none
	}{
		{"the environment", inEnv, nil, token},
		{"the settings file", inFile, nil, token},
		{"-token over the environment", inEnv, []string{"-token", other}, other},
		{"-token over the settings file", inFile, []string{"-token", other}, other},
		{`-token "" with the environment`, inEnv, []string{"-token", ""}, ""},
		{`-token "" with the settings file`, inFile, []string{"-token", ""}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := startBuiltServe(t, c.env, c.args...)
			url := "http://" + s.addr + "/api/v1/cubes"
			if c.want == "" {
				if code, text := get(t, url, ""); code != 200 {
					t.Fatalf("without a token: %d %s", code, text)
				}
				return
			}
			if code, text := get(t, url, ""); code != 401 {
				t.Fatalf("without the token: %d %s", code, text)
			}
			if code, text := get(t, url, c.want); code != 200 {
				t.Fatalf("with the token: %d %s", code, text)
			}
		})
	}
}

// Without -tls-key serve takes the key's path from MASSIMO_TLS_KEY.
func TestServeTakesTheTLSKeyFromItsVariable(t *testing.T) {
	t.Parallel()
	certPath, keyPath := certs.SelfSignedPaths(t.TempDir())
	if _, err := certs.Generate(certPath, keyPath, certs.Names("127.0.0.1", nil), time.Now()); err != nil {
		t.Fatal(err)
	}
	s := startBuiltServe(t, []string{env.TLSCert + "=" + certPath, env.TLSKey + "=" + keyPath})
	// The certificate is the test's own, which no client knows.
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	defer client.CloseIdleConnections()
	resp, err := client.Get("https://" + s.addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("over TLS: %d", resp.StatusCode)
	}
}
