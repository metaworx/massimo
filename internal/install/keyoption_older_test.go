// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"strings"
	"testing"
)

// The warning that an install without the option prints says that any
// backup made before still holds the key file (D28-A).
func TestKeyOptionWarningSaysOlderBackupsHoldTheKey(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"any backup made before still holds the key file", "the box's future CA included", "whoever can open one", "a new key"} {
		if !strings.Contains(keyOptionWarning, want) {
			t.Errorf("the warning lacks %q: %s", want, keyOptionWarning)
		}
	}
}
