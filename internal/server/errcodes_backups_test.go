// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// sbRefusal is a request to a route of the server's backups or of a new
// box, and the refusal it meets: its status, its code, and its params
// as compact JSON with their keys in order ("null" for none; "" where
// they are a reason, the error of another package, which is not
// compared but must be there).
type sbRefusal struct {
	what, method, path, body string
	status                   int
	code, params             string
}

// check checks the answer of c's request, its status and body.
func (c sbRefusal) check(t *testing.T, status int, body string) {
	t.Helper()
	if c.params != "" {
		refusedWithCode(t, c.what, status, body, c.status, c.code, c.params)
		return
	}
	var m struct {
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	}
	json.Unmarshal([]byte(body), &m)
	if reason, _ := m.Params["reason"].(string); status != c.status || m.Code != c.code || reason == "" || len(m.Params) != 1 {
		t.Errorf("%s: %d %s, want %d %s with its reason", c.what, status, body, c.status, c.code)
	}
}

// The refusals of the server's backups, their targets and keys, and of
// a server's restore, each with its code at its site (AP ErrorCodes,
// Block 7): a backup or a target that is none, by the path's uuid and as
// the catalogue's error; a retry of nothing failed; a backup with a
// copy; a file that is no backup; a target's name and its settings; a
// name taken; a key pasted that is a secret one, one set already, one of
// the other kind; a confirmation without six characters, or of a key
// that is none; a key file that does not read or opens nothing; users
// restored without a restart, the restart's refusal its reason; then no
// key, and a target of a kind this server does not know.
func TestServerBackupRefusalCodes(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	r, keyFile := startSB(t, at)
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != http.StatusCreated {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	id := made.Backup.UUID
	var keys []keyView
	if getJSON(t, r.ts, "secret", "/api/v1/server-backup-keys", &keys); len(keys) != 1 {
		t.Fatalf("the keys %+v", keys)
	}
	pq, err := serverbackup.GenerateKey(serverbackup.KindPostQuantum)
	if err != nil {
		t.Fatal(err)
	}
	other, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	withKey := func(file string, scopes ...string) string {
		b, _ := json.Marshal(map[string]any{"key_file": file, "scopes": scopes})
		return string(b)
	}
	const (
		backups = "/api/v1/server-backups/"
		targets = "/api/v1/server-backup-targets"
		keyPath = "/api/v1/server-backup-keys"
	)
	for _, c := range []sbRefusal{
		{"the file of a backup that is none", "GET", backups + "nope/file", "", 404, "server_backup_unknown", `{"backup":"nope"}`},
		{"a retry of a backup that is none", "POST", backups + "nope/retry", "", 404, "server_backup_unknown", `{"backup":"nope"}`},
		{"a retry of nothing failed", "POST", backups + id + "/retry", "", 409, "server_backup_nothing_to_retry", "null"},
		{"a delete of a backup that is none", "DELETE", backups + "nope", "", 404, "server_backup_not_found", "null"},
		{"a delete of a backup with a copy there", "DELETE", backups + id, "", 409, "server_backup_has_copies", "null"},
		{"a push to a target that is none", "PUT", backups + id + "/copies/nope", "", 404, "backup_target_not_found", "null"},
		{"an upload that is no backup", "POST", backups + "upload", "no zip", 400, "server_backup_not_a_backup", "null"},
		{"a change of a target that is none", "PUT", targets + "/nope", "{}", 404, "backup_target_unknown", `{"target":"nope"}`},
		{"a test of a target that is none", "POST", targets + "/nope/test", "", 404, "backup_target_unknown", `{"target":"nope"}`},
		{"a target without a name", "POST", targets, `{"name":" ","kind":"local"}`, 400, "backup_target_name_bad", `{"max":64}`},
		{"a target's field that is none", "POST", targets, `{"name":"x","kind":"local","config":{"nope":"x"}}`, 400, "backup_target_settings_bad", ""},
		{"a target of a name taken", "POST", targets, `{"name":"` + serverbackup.DefaultLocalName + `","kind":"local"}`, 409, "backup_target_exists", "null"},
		{"a secret key pasted as the public one", "POST", keyPath, `{"recipient":"AGE-SECRET-KEY-1PLACEHOLDER"}`, 400, "server_backup_key_recipient_bad", "null"},
		{"a key set already", "POST", keyPath, `{"recipient":"` + keys[0].Recipient + `"}`, 409, "server_backup_key_exists", "null"},
		{"a key of the other kind", "POST", keyPath, `{"recipient":"` + pq.Recipient.Line + `"}`, 409, "server_backup_key_mixed_kinds", "null"},
		{"a confirmation without six characters", "POST", keyPath + "/nope/confirm", `{"last_six":"ABC"}`, 400, "server_backup_key_last_six", "null"},
		{"a confirmation of a key that is none", "POST", keyPath + "/nope/confirm", `{"last_six":"ABCDEF"}`, 404, "server_backup_key_unknown", "null"},
		{"a delete of a key that is none", "DELETE", keyPath + "/nope", "", 404, "server_backup_key_not_found", "null"},
		{"a key file that does not read", "POST", backups + id + "/restore/plan", withKey("AGE-SECRET-KEY-1NOPE"), 400, "backup_key_file_bad", "null"},
		{"a key that does not open the backup", "POST", backups + id + "/restore/plan", withKey(string(other.File(at))), 422, "server_backup_key_wrong", "null"},
		{"users restored without a restart", "POST", backups + id + "/restore", withKey(string(keyFile), "users"), 409, "server_restore_needs_restart",
			`{"reason":{"code":"restart_unavailable","error":"no service manager would start this server again"}}`},
	} {
		code, text := callAPI(t, r.ts, c.method, c.path, "secret", c.body)
		c.check(t, code, text)
	}

	if err := r.st.DeleteServerBackupKey(t.Context(), keys[0].UUID); err != nil {
		t.Fatal(err)
	}
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	refusedWithCode(t, "a backup without a key", code, text, 409, "server_backup_no_key", "null")

	// A target of a kind a newer Massimo knows, as a restore of its
	// settings may bring.
	tape, err := r.st.AddServerBackupTarget(t.Context(), store.ServerBackupTarget{Name: "tape", Kind: "tape", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	code, text = callAPI(t, r.ts, "PUT", targets+"/"+tape.UUID, "secret", `{"takes":"daily"}`)
	refusedWithCode(t, "a change of a target of a kind unknown", code, text, 409, "backup_target_kind_unknown", `{"kind":"tape"}`)
}

// The refusals of a new box, each with its code at its site (AP
// ErrorCodes, Block 7): a plan before a backup is handed; then, one
// handed, a file that is no backup, a key file that does not read or
// opens nothing, a plan of another backup than the one held, a target's
// field that is none and a name the target does not list; and a plan
// once the backup has waited too long, which says for how many minutes.
func TestNewBoxRefusalCodes(t *testing.T) {
	t.Parallel()
	file, keyFile := oldBoxBackup(t)
	src := t.TempDir()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "massimo-old.zip"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	o := openBoxOptions(t, t.TempDir())
	o.serverBackupClock = kitClock{clock}
	r := startServer(t, withOptions(o))
	const another = "01930000-0000-7000-8000-000000000001"
	plan := func(backup, key string) string {
		return string(jsonBody(map[string]any{"backup": backup, "key_file": key}))
	}
	call := func(c sbRefusal) {
		t.Helper()
		code, text := callAPI(t, r.ts, c.method, c.path, "", c.body)
		c.check(t, code, text)
	}
	call(sbRefusal{"a plan before a backup is handed", "POST", "/api/v1/setup/backup/plan", plan(another, keyFile), 404, "new_box_no_backup", "null"})
	id := handBackup(t, r, file)
	wrong, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	fetch := jsonBody(map[string]any{"kind": "local", "config": map[string]string{"path": src}, "name": "../old-box.zip"})
	for _, c := range []sbRefusal{
		{"an upload that is no backup", "POST", "/api/v1/setup/backup", "no backup", 400, "server_backup_not_a_backup", "null"},
		{"a key file that does not read", "POST", "/api/v1/setup/backup/plan", plan(id, "AGE-SECRET-KEY-1NOPE"), 400, "backup_key_file_bad", "null"},
		{"a key that does not open the backup", "POST", "/api/v1/setup/backup/plan", plan(id, string(wrong.File(time.Now()))), 422, "server_backup_key_wrong", "null"},
		{"a plan of another backup", "POST", "/api/v1/setup/backup/plan", plan(another, keyFile), 409, "new_box_backup_replaced", "null"},
		{"a target's field that is none", "POST", "/api/v1/setup/backup/list", `{"kind":"local","config":{"nope":"x"}}`, 400, "backup_target_settings_bad", ""},
		{"a name the target does not list", "POST", "/api/v1/setup/backup/fetch", string(fetch), 404, "backup_target_no_backup", `{"name":"../old-box.zip"}`},
	} {
		call(c)
	}
	clock.Add(newBoxHeld + time.Minute)
	call(sbRefusal{"a plan past the backup's time", "POST", "/api/v1/setup/backup/plan", plan(id, keyFile), 404, "new_box_backup_expired", `{"minutes":60}`})
}
