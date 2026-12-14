// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The warning of a new key file says nothing of older backups, in the log
// line, the audit row and the backups' answer: its keys derive from the
// new file, which no backup made before holds.
func TestKeyFileWarningOfANewKeySaysNothingOfOlderBackups(t *testing.T) {
	t.Parallel()
	r := keyFileRig(t, true)
	if _, err := r.st.RaiseKeyWarning(t.Context(), store.OccasionNewKey); err != nil {
		t.Fatal(err)
	}
	r.s.tellKeyFile(t.Context(), store.OccasionNewKey)
	said := r.log.Since(0, testkit.MsgAt(slog.LevelWarn, keyFileNewKeyMessage, "kind", "key_file", "occasion", store.OccasionNewKey))
	if len(said) != 1 {
		t.Fatalf("serve's line: %v", r.log.Since(0, nil))
	}
	if strings.Contains(keyFileNewKeyMessage, "backup made before") {
		t.Errorf("the line of a new key: %s", keyFileNewKeyMessage)
	}
	var list struct {
		KeyFile keyFileView `json:"key_file"`
	}
	if code := getJSON(t, r.ts, "secret", "/api/v1/server-backups", &list); code != 200 || !list.KeyFile.Warning || list.KeyFile.Occasion != store.OccasionNewKey || list.KeyFile.Note != "" {
		t.Errorf("the backups' answer: %d %+v", code, list.KeyFile)
	}
	rows, err := r.st.AuditList(t.Context(), time.Time{}, 1000, "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range rows {
		if a.Action == actionKeyFileWarning && strings.Contains(string(a.Detail), store.OccasionNewKey) {
			found = true
			if strings.Contains(string(a.Detail), "note") {
				t.Errorf("the audit row of a new key: %s", a.Detail)
			}
		}
	}
	if !found {
		t.Error("no audit row of the new key")
	}
}
