// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// The text of a key file named for a restore (identity_key) is held for
// the request alone: no audit row of the restore routes holds it, a
// refused one included, nor any line of the log, nor the answers; and a
// text that is no key file is refused without being repeated. The plan of
// a new box's restore carries the keys too.
func TestIdentityKeyIsKeptByNothing(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	var restarts atomic.Int32
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { restarts.Add(1); return nil }}
	st := o.Store
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	keyFile := string(k.File(time.Now()))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	id := made.Backup.UUID

	good := string(store.EncodeIdentityKey(st.IdentityKeyBytes()))
	secret := base64.StdEncoding.EncodeToString(st.IdentityKeyBytes())[:40]
	const bad = "SENTINEL-NOT-A-KEY-FILE-0123456789"
	var answers []string
	call := func(path string, body map[string]any, want int) {
		t.Helper()
		b, _ := json.Marshal(body)
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+path, "secret", string(b))
		if code != want {
			t.Fatalf("POST …%s: %d %s, want %d", path, code, text, want)
		}
		answers = append(answers, text)
	}
	call("/restore/plan", map[string]any{"key_file": keyFile, "identity_key": bad}, 400)
	call("/restore", map[string]any{"key_file": keyFile, "identity_key": bad, "scopes": []string{"settings"}}, 400)
	call("/restore/plan", map[string]any{"key_file": keyFile, "identity_key": good, "scopes": []string{"users"}}, 200)
	call("/restore", map[string]any{"key_file": keyFile, "identity_key": good, "scopes": []string{"settings"}}, 200)

	if err := st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	rows, _ := st.AuditList(t.Context(), time.Time{}, 1000, "")
	restores := 0
	for _, a := range rows {
		d := string(a.Detail)
		if strings.Contains(d, secret) || strings.Contains(d, bad) {
			t.Fatalf("an audit row holds the key file's text: %s %s", a.Action, d)
		}
		if strings.HasPrefix(a.Action, "serverbackup.restore") {
			restores++
		}
	}
	if restores == 0 {
		t.Error("no audit row of a restore to check")
	}
	for _, rec := range r.log.Since(0, nil) {
		if strings.Contains(rec.Line, secret) || strings.Contains(rec.Line, bad) {
			t.Fatalf("a log line holds the key file's text: %s", rec.Line)
		}
	}
	for _, a := range answers {
		if strings.Contains(a, secret) || strings.Contains(a, bad) {
			t.Fatalf("an answer repeats the key file's text: %s", a)
		}
	}
}
