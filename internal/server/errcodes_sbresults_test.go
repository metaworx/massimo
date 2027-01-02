// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// sbResult gives an error of the server's backups its code: a refusal's,
// the catalogue's own, an SFTP host's key, the kind's, the cause's, a job
// broken off, and none to one of no kind known (AP ErrorCauses, D3-A).
func TestServerBackupResults(t *testing.T) {
	t.Parallel()
	_, tape := (&serverbackup.Catalogue{}).Open(store.ServerBackupTarget{Name: "tape", Kind: "tape"})
	_, lost := (&serverbackup.Catalogue{}).Open(store.ServerBackupTarget{Name: "nas", Kind: serverbackup.KindWebDAV, SecretLost: true})
	for _, tc := range []struct {
		err    error
		code   string
		params map[string]any
	}{
		{fmt.Errorf("serverbackup: no target took the backup: %w", serverbackup.ErrNoKey), "server_backup_no_key", nil},
		{serverbackup.ErrCopiesBrokenOff, "server_backup_copies_broken_off", nil},
		{serverbackup.ErrMissingAtScan, "backup_copy_missing_at_scan", nil},
		{serverbackup.ErrMissingAtCheck, "backup_copy_missing_at_check", nil},
		{serverbackup.ErrNoIdentityKey, "server_restore_no_identity_key", nil},
		{store.ErrKeyReplaced, "server_restore_key_replaced", nil},
		{store.ErrRestoreKeyHeld, "server_restore_key_waits", nil},
		{store.ErrKeyMismatch, "server_restore_key_wrong", nil},
		{serverbackup.ErrNoEnvFile, "server_restore_no_env_file", nil},
		{serverbackup.ErrNoEnvPlace, "server_restore_no_env_place", nil},
		{serverbackup.ErrNoTLSFiles, "server_restore_no_tls_files", nil},
		{fmt.Errorf("%w: a row", store.ErrRestoreNoOwner), "server_restore_no_owner", nil},
		{fmt.Errorf("%w: a role", store.ErrRestoreAccountsRole), "server_restore_accounts_role", nil},
		{tape, "backup_target_kind_unknown", map[string]any{"kind": "tape"}},
		{lost, "backup_target_secret_lost", map[string]any{"target": "nas"}},
		{&serverbackup.HostKeyError{Type: "ssh-ed25519", Fingerprint: "SHA256:x"}, "backup_target_host_key_unconfirmed",
			map[string]any{"key_type": "ssh-ed25519", "key": "SHA256:x"}},
		{&serverbackup.HostKeyError{Type: "ssh-ed25519", Fingerprint: "SHA256:x", Pinned: "SHA256:y"}, "backup_target_host_key_changed",
			map[string]any{"key_type": "ssh-ed25519", "key": "SHA256:x", "pinned": "SHA256:y"}},
		{fmt.Errorf("serverbackup: %w", context.Canceled), "server_backup_timed_out", nil},
		{context.DeadlineExceeded, "timed_out", map[string]any{"detail": "context deadline exceeded"}},
		{errors.New("something else"), "", nil},
	} {
		f := sbResult(tc.err)
		if f.Error != tc.err.Error() || f.Code != tc.code || !reflect.DeepEqual(f.Params, tc.params) {
			t.Errorf("sbResult(%v) = %+v, want %s %v", tc.err, f, tc.code, tc.params)
		}
		if code, params := ServerBackupFailure(tc.err); code != f.Code || !reflect.DeepEqual(params, f.Params) {
			t.Errorf("ServerBackupFailure(%v) = %s %v", tc.err, code, params)
		}
	}
	// a restore refused for a role answers 409, not sbFail's 502
	var he *httpError
	if err := restoreFail(fmt.Errorf("%w: a role", store.ErrRestoreAccountsRole)); !errors.As(err, &he) ||
		he.status != http.StatusConflict || he.body()["code"] != "server_restore_accounts_role" {
		t.Errorf("restoreFail of a role: %+v", err)
	}
	if f := sbResult(nil); !reflect.DeepEqual(f, failure{}) {
		t.Errorf("sbResult(nil) = %+v", f)
	}
	cut := paramsWithoutDirs(map[string]any{"path": "/var/lib/massimo/backups", "status": 7,
		"reason": map[string]any{"error": "open /srv/a/b.zip: gone", "params": map[string]any{"path": "/srv/a/b.zip"}}})
	if want := (map[string]any{"path": "…/backups", "status": 7,
		"reason": map[string]any{"error": "open …/b.zip: gone", "params": map[string]any{"path": "…/b.zip"}}}); !reflect.DeepEqual(cut, want) {
		t.Errorf("paramsWithoutDirs: %v", cut)
	}
}

// The server's backups answer their errors with their codes (AP
// ErrorCauses, D3-A): a restore's plan and refusal of a TLS file with no
// place, and of users without a restart; a copy's, a job step's, a
// retry's and the log's line of a file gone, its path cut for a reader
// without backup.server; a copy a check finds missing; and a target's
// test and the scan at its add.
func TestServerBackupResultCodes(t *testing.T) {
	t.Parallel()
	cert := filepath.Join(t.TempDir(), "cert.pem")
	if err := os.WriteFile(cert, []byte("a certificate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, keyFile := startSBWith(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC), func(o *Options) {
		o.BackupTLSFiles = func() []serverbackup.TLSFile {
			return []serverbackup.TLSFile{{Path: cert, Role: serverbackup.RoleTLSCert}}
		}
	})
	ctx := t.Context()
	if _, err := r.st.AddRole(ctx, store.Role{Key: "retrier", Capabilities: []string{"read", "backup.retry"}}, 0); err != nil {
		t.Fatal(err)
	}
	retrier := userToken(t, r.st, "r", "retrier")
	call := func(token, method, path, body string, want int) map[string]any {
		t.Helper()
		code, text := callAPI(t, r.ts, method, path, token, body)
		if code != want {
			t.Fatalf("%s %s %s: %d %s, want %d", method, path, body, code, text, want)
		}
		var v map[string]any
		json.Unmarshal([]byte(text), &v)
		return v
	}
	made := call("secret", "POST", "/api/v1/server-backups", "", 201)["backup"].(map[string]any)
	id := made["uuid"].(string)
	base := "/api/v1/server-backups/" + id

	restore := func(scope string, tls bool) string {
		return string(jsonBody(map[string]any{"key_file": string(keyFile), "scopes": []string{scope}, "tls": tls}))
	}
	plan := call("secret", "POST", base+"/restore/plan", restore("settings", true), 200)
	for _, field := range []string{"refused", "tls_refused"} {
		params, _ := plan[field+"_params"].(map[string]any)
		if plan[field+"_code"] != "server_restore_no_tls_place" || params["role"] != string(serverbackup.RoleTLSCert) || params["file"] == "" {
			t.Errorf("the plan's %s: %v %v", field, plan[field+"_code"], params)
		}
	}
	if v := call("secret", "POST", base+"/restore", restore("settings", true), 502); v["code"] != "server_restore_no_tls_place" {
		t.Errorf("a restore of a TLS file without a place: %v", v)
	}
	plan = call("secret", "POST", base+"/restore/plan", restore("users", false), 200)
	restart := plan["restart"].(map[string]any)
	params, _ := plan["refused_params"].(map[string]any)
	reason, _ := params["reason"].(map[string]any)
	if plan["refused_code"] != "server_restore_needs_restart" || restart["blocked_code"] == nil || reason["code"] != restart["blocked_code"] {
		t.Errorf("the plan without a restart: %v %v %v", plan["refused_code"], params, restart)
	}

	call("secret", "POST", "/api/v1/server-backup-targets", `{"name":"second","kind":"local","config":{"path":"second"}}`, 201)
	bs := r.backups(t)
	file := filepath.Join(r.st.Dir(), "backups", bs[0].Copies[0].Path)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	call("secret", "PUT", base+"/copies/second", "", 502)
	secondCopy := func(token string) map[string]any {
		t.Helper()
		var list struct {
			Backups []struct {
				Copies []map[string]any `json:"copies"`
			} `json:"backups"`
		}
		getJSON(t, r.ts, token, "/api/v1/server-backups", &list)
		for _, c := range list.Backups[0].Copies {
			if c["target_name"] == "second" {
				return c
			}
		}
		t.Fatalf("no copy on second: %+v", list)
		return nil
	}
	path := func(v map[string]any) string {
		p, _ := v["params"].(map[string]any)
		s, _ := p["path"].(string)
		return s
	}
	if c := secondCopy("secret"); c["code"] != "file_missing" || !strings.HasSuffix(path(c), bs[0].Copies[0].Path) || strings.HasPrefix(path(c), "…") {
		t.Errorf("the copy to the owner: %v", c)
	}
	if c := secondCopy(retrier); c["code"] != "file_missing" || path(c) != "…/"+bs[0].Copies[0].Path {
		t.Errorf("the copy to the retrier: %v", c)
	}
	step := call(retrier, "POST", base+"/retry", "", 200)["steps"].([]any)[0].(map[string]any)
	if step["ok"] != false || step["code"] != "file_missing" || path(step) != "…/"+bs[0].Copies[0].Path {
		t.Errorf("the retry's step: %v", step)
	}
	testkit.Eventually(t, "the log's line of the file gone", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=server_backup", "secret", "")
		return strings.Contains(text, `"code": "file_missing"`)
	})
	checked := call("secret", "POST", base+"/check", `{"target":"local"}`, 200)
	if step := checked["steps"].([]any)[0].(map[string]any); step["code"] != "file_missing" {
		t.Errorf("the check's step: %v", step)
	}
	for _, c := range checked["backup"].(map[string]any)["copies"].([]any) {
		if c := c.(map[string]any); c["target_name"] == "local" && c["code"] != "backup_copy_missing_at_check" {
			t.Errorf("the copy checked: %v", c)
		}
	}

	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	t.Cleanup(refusing.Close)
	added := call("secret", "POST", "/api/v1/server-backup-targets",
		`{"name":"dav","kind":"webdav","config":{"url":"`+refusing.URL+`/dav/","user":"massimo"},"secret":"placeholder"}`, 201)
	if scan, _ := added["scan_error_params"].(map[string]any); added["scan_error_code"] != "sign_in_refused" || scan["detail"] != added["scan_error"] {
		t.Errorf("the add's scan: %v", added)
	}
	dav := added["target"].(map[string]any)["uuid"].(string)
	tested := call("secret", "POST", "/api/v1/server-backup-targets/"+dav+"/test", "", 200)
	if p, _ := tested["params"].(map[string]any); tested["ok"] != false || tested["code"] != "sign_in_refused" || p["detail"] != tested["error"] {
		t.Errorf("the test: %v", tested)
	}

	settings := call("secret", "POST", base+"/restore/plan", restore("settings", false), 409)
	if settings["code"] != "server_backup_no_copy" {
		t.Errorf("a plan without a copy: %v", settings)
	}
}
