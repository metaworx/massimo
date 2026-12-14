// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/testkit"
)

// hstsDays takes a number of days, 0 or more; "" is a year.
func TestHSTSDays(t *testing.T) {
	t.Parallel()
	for v, want := range map[string]int{"": 365, "0": 0, "30": 30} {
		if n, err := hstsDays(v); err != nil || n != want {
			t.Errorf("hsts %q: %d %v", v, n, err)
		}
	}
	for _, bad := range []string{"-1", "x", "1.5"} {
		if _, err := hstsDays(bad); err == nil || err.Error() != `-hsts or MASSIMO_HSTS "`+bad+`": want a number of days, 0 or more` {
			t.Errorf("hsts %q: %v", bad, err)
		}
	}
}

func TestServeTLSVariablesAreKnown(t *testing.T) {
	t.Parallel()
	for _, k := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, hstsVar, acmeEmailVar, acmeDirectoryVar, tlsHTTPVar, acmeDNSHookVar, trustedProxiesVar, env.PlainHTTP} {
		if !env.Known(k) {
			t.Errorf("%s unknown to massimo config", k)
		}
	}
}

func TestConfigPrintsTLS(t *testing.T) {
	certPath, keyPath, der := testkit.CertPair(t, t.TempDir())
	t.Setenv(tlsVar, "")
	t.Setenv(tlsCertVar, "")
	t.Setenv(tlsKeyVar, "")
	t.Setenv(hstsVar, "")
	t.Setenv(env.PlainHTTP, "")
	t.Setenv(env.DataVar, t.TempDir())
	var out strings.Builder
	printTLS(&out)
	for _, want := range []string{"tls:           off (no public certificate; ", "no certificate in ", "plain http:    this computer and the trusted proxies (MASSIMO_TRUSTED_PROXIES)\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("off: missing %q in:\n%s", want, out.String())
		}
	}
	t.Setenv(env.PlainHTTP, "192.0.2.0/24")
	t.Setenv(tlsCertVar, certPath)
	t.Setenv(tlsKeyVar, keyPath)
	t.Setenv(hstsVar, "0")
	out.Reset()
	printTLS(&out)
	for _, want := range []string{"tls:           files (cert " + certPath, "hsts 0 days", "names localhost; expires ", certs.Fingerprint(der), "self-signed",
		"box cert:      for every other name and address (", ", and 192.0.2.0/24 (MASSIMO_PLAIN_HTTP)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}
