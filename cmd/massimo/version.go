// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// version is set at build time by the Makefile from packaging/version.sh,
// which yields what `git describe --tags --always --dirty` does, taken off
// the nearest tag of the branch's own release line where it has one: exactly
// the tag when HEAD is tagged (v0.1.0), the tag plus distance and commit
// hash otherwise (v0.1.0-3-g1a2b3c4), and a -dirty suffix when the working
// tree has uncommitted changes. Where the release line of packaging/line
// is above the tag's, the build is named for the line instead
// (v0.2.0-0.dev-42-g1a2b3c4). Without the Makefile, the version is derived
// from the VCS information Go records in the binary (hash and modified
// flag).
var version = ""

func versionString() string {
	return fmt.Sprintf("massimo %s (%s, %s/%s)", buildVersion(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

// buildVersion is the version alone, such as v0.12.0, as versionString
// begins with it.
func buildVersion() string {
	v := version
	if v == "" {
		v = "v0.0.0-dev"
		if bi, ok := debug.ReadBuildInfo(); ok {
			var rev, modified string
			for _, s := range bi.Settings {
				switch s.Key {
				case "vcs.revision":
					rev = s.Value
				case "vcs.modified":
					if s.Value == "true" {
						modified = "-dirty"
					}
				}
			}
			if rev != "" {
				v += "+" + rev[:min(12, len(rev))] + modified
			}
		}
	}
	return strings.TrimSpace(v)
}
