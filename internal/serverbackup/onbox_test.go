// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A restore on the box starts no wait for the mail settings, so nothing but
// the command's direct restore may say it is one (AP Mail v1.0, Block 11):
// these are all the places in the code that set OnBox.
func TestOnlyTheCommandRestoresOnTheBox(t *testing.T) {
	t.Parallel()
	sets := regexp.MustCompile(`\bOnBox(:|\s*=[^=])\s*[\w.]+`)
	got := map[string]string{}
	for _, dir := range []string{"../../cmd", "../../internal", "../../app"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			text, err := os.ReadFile(path)
			for _, m := range sets.FindAllString(string(text), -1) {
				got[filepath.ToSlash(strings.TrimPrefix(path, "../../"))] += m + ";"
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]string{
		"cmd/massimo/serverrestore.go":     "OnBox: true;",
		"internal/serverbackup/restore.go": "OnBox: o.OnBox;",
	}
	if !maps.Equal(got, want) {
		t.Errorf("OnBox is set in %v, want %v", got, want)
	}
}
