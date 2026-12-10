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
	for _, k := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, hstsVar, acmeEmailVar, acmeDirectoryVar, tlsHTTPVar, acmeDNSHookVar, trustedProxiesVar} {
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
	var out strings.Builder
	printTLS(&out)
	if out.String() != "tls:           off (serve has no TLS)\n" {
		t.Fatalf("off: %q", out.String())
	}
	t.Setenv(tlsCertVar, certPath)
	t.Setenv(tlsKeyVar, keyPath)
	t.Setenv(hstsVar, "0")
	out.Reset()
	printTLS(&out)
	for _, want := range []string{"tls:           files (cert " + certPath, "hsts 0 days", "names localhost; expires ", certs.Fingerprint(der), "self-signed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}
