// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/serverbackup"
)

// store inspect prints the files a backup holds from its manifest alone:
// a backup of the build before the key file always holds opaque.key and
// node.key, one since holds identity.key only with the option; what the
// manifest says is checked against the payload when the backup is opened.
func TestPrintManifestFiles(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		what  string
		files serverbackup.Files
		want  []string
		not   []string
	}{
		{"the build before", serverbackup.Files{Env: true}, []string{"massimo.db, opaque.key and node.key (the key file of the build before), env"}, []string{"identity.key"}},
		{"with the option", serverbackup.Files{Layout: 2, Key: true}, []string{"files:       massimo.db, identity.key (the key file)"}, []string{"opaque.key", "node.key"}},
		{"without it", serverbackup.Files{Layout: 2}, []string{"files:       massimo.db\n"}, []string{"key"}},
	} {
		var out bytes.Buffer
		printManifest(&out, "x.zip", serverbackup.Manifest{Files: c.files})
		text := out.String()
		line := text[strings.Index(text, "files:"):]
		line = line[:strings.Index(line, "\n")+1]
		for _, w := range c.want {
			if !strings.Contains(text, w) {
				t.Errorf("%s: %q lacks %q", c.what, line, w)
			}
		}
		for _, n := range c.not {
			if strings.Contains(line, n) {
				t.Errorf("%s: %q holds %q", c.what, line, n)
			}
		}
	}
}
