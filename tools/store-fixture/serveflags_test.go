// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package storefixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestServeFlagsKeepDiscoveryOnLoopback runs serve_flags, under the
// pipefail make.sh sets, against a massimo whose serve -h lists the
// flags and exits 2 as the real one does: the dump's serve must get
// every discovery flag, or it searches the LAN and a real Cube's
// identifiers land in the dump (2026-12-09).
func TestServeFlagsKeepDiscoveryOnLoopback(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "massimo")
	help := "Usage of serve:\n  -discover-interval duration\n    \thow often\n  -discover-listen string\n    \tthe socket\n  -discover-target value\n    \twhere\n  -update-status string\n    \tfile\n  -proxy value\n"
	script := "#!/bin/sh\ncat <<'EOF'\n" + help + "EOF\nexit 2\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("bash", "-c",
		`set -euo pipefail; . serve-flags.sh; serve_flags "$1" 1111 2222 /x/status.json; printf '%s\n' "${flags[@]}"`,
		"bash", fake).CombinedOutput()
	if err != nil {
		t.Fatalf("serve_flags: %v\n%s", err, out)
	}
	got := strings.Fields(string(out))
	want := []string{"-proxy", "off", "-listen", "127.0.0.1:1111", "-discover-target", "127.0.0.1:2222",
		"-discover-interval", "0", "-discover-listen", "127.0.0.1:0", "-update-status", "/x/status.json"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("flags = %q, want %q", got, want)
	}
}
