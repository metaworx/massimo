// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/webdav"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// The kinds' answer carries a field's warning, WebDAV's url warning of
// plain http; a WebDAV target is added with its password apart, tested,
// and shown without it.
func TestServerBackupWebDAVKind(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	var kinds []kindView
	if code := getJSON(t, r.ts, "secret", "/api/v1/server-backup-targets/kinds", &kinds); code != http.StatusOK {
		t.Fatalf("kinds: %d", code)
	}
	var dav kindView
	for _, k := range kinds {
		switch k.Name {
		case serverbackup.KindWebDAV:
			dav = k
		case serverbackup.KindLocal:
			if k.Fields[0].Warn != "" {
				t.Fatalf("local warns: %+v", k)
			}
		}
	}
	if f := dav.Fields; dav.Secret != "password" || len(f) != 3 || f[0].Key != "url" || f[0].Warn == "" || f[1].Key != "user" || f[1].Warn != "" || f[2].Type != "secret" {
		t.Fatalf("webdav %+v", dav)
	}

	const pass = "lemon-tree-17"
	h := &webdav.Handler{Prefix: "/dav", FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if u, p, ok := req.BasicAuth(); !ok || u != "massimo" || p != pass {
			http.Error(w, "who are you", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, req)
	}))
	t.Cleanup(srv.Close)
	body, _ := json.Marshal(map[string]any{"name": "NAS", "kind": "webdav", "config": map[string]string{"url": srv.URL + "/dav/massimo", "user": "massimo"}, "secret": pass})
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", string(body))
	if code != http.StatusCreated || strings.Contains(text, pass) || strings.Contains(text, "scan_error") {
		t.Fatalf("added: %d %s", code, text)
	}
	var added struct {
		Target struct {
			UUID      string `json:"uuid"`
			HasSecret bool   `json:"has_secret"`
		} `json:"target"`
	}
	if err := json.Unmarshal([]byte(text), &added); err != nil || !added.Target.HasSecret {
		t.Fatalf("added %s %v", text, err)
	}
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets/"+added.Target.UUID+"/test", "secret", "")
	var tested struct {
		OK bool `json:"ok"`
	}
	if json.Unmarshal([]byte(text), &tested); code != http.StatusOK || !tested.OK {
		t.Fatalf("test: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "GET", "/api/v1/server-backup-targets", "secret", "")
	var list []struct {
		Kind      string `json:"kind"`
		HasSecret bool   `json:"has_secret"`
	}
	if json.Unmarshal([]byte(text), &list); code != http.StatusOK || strings.Contains(text, pass) || len(list) != 1 || list[0].Kind != "webdav" || !list[0].HasSecret {
		t.Fatalf("list: %d %s", code, text)
	}
}

// The kinds' answer offers Nextcloud, its server warned of in plain
// http; a Nextcloud target whose server is a folder's path alone is
// refused as it is added, with the code of settings not taken and an
// example, and one of a server's address is added, read and tested
// under remote.php/dav/files.
func TestServerBackupNextcloudKind(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC))
	var kinds []kindView
	getJSON(t, r.ts, "secret", "/api/v1/server-backup-targets/kinds", &kinds)
	var nc kindView
	for _, k := range kinds {
		if k.Name == serverbackup.KindNextcloud {
			nc = k
		}
	}
	if f := nc.Fields; nc.Secret != "password" || len(f) != 4 || f[0].Key != "server" || f[0].Warn == "" || f[2].Key != "folder" || f[2].Default != "Massimo" {
		t.Fatalf("nextcloud %+v", nc)
	}

	const pass = "lemon-tree-17"
	fsys := webdav.NewMemFS()
	h := &webdav.Handler{Prefix: "/cloud", FileSystem: fsys, LockSystem: webdav.NewMemLS()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if u, p, ok := req.BasicAuth(); !ok || u != "anna" || p != pass {
			http.Error(w, "who are you", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, req)
	}))
	t.Cleanup(srv.Close)
	add := func(server string) (int, string) {
		body, _ := json.Marshal(map[string]any{"name": "Cloud", "kind": "nextcloud", "config": map[string]string{"server": server, "user": "anna", "folder": "Backups"}, "secret": pass})
		return callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", string(body))
	}
	code, text := add("/remote.php/dav/files/anna/Backups")
	var refused struct {
		Code string `json:"code"`
	}
	if json.Unmarshal([]byte(text), &refused); code != http.StatusBadRequest || refused.Code != "backup_target_settings_bad" ||
		!strings.Contains(errorOf(text), "such as https://cloud.example.com") {
		t.Fatalf("a folder's path alone: %d %s", code, text)
	}
	code, text = add(srv.URL + "/cloud")
	var added struct {
		Target struct {
			UUID string `json:"uuid"`
		} `json:"target"`
	}
	if json.Unmarshal([]byte(text), &added); code != http.StatusCreated || strings.Contains(text, "scan_error") || strings.Contains(text, pass) {
		t.Fatalf("added: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets/"+added.Target.UUID+"/test", "secret", "")
	if code != http.StatusOK || !strings.Contains(text, `"ok": true`) {
		t.Fatalf("test: %d %s", code, text)
	}
	if fi, err := fsys.Stat(t.Context(), "/remote.php/dav/files/anna/Backups"); err != nil || !fi.IsDir() {
		t.Fatalf("the folder in the user's files: %v %v", fi, err)
	}
}

// A change to the settings of a target with a secret field that would
// send the secret elsewhere needs it again in the same request (D26-A):
// another scheme, host or port of a WebDAV URL or of a Nextcloud server,
// another SMB host or domain, given as domain or as DOMAIN\user; else
// one who may change targets but never sees a secret could send it to a
// server of their own with the target's test. The refusal names the
// fields, with its code. A new folder, user, share or schedule keeps the
// secret, and an S3 target's, which signs and is never sent, stays
// whatever changes.
func TestServerBackupSecretFollowsConfig(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	def, _ := json.Marshal(serverbackup.DefaultPolicy)
	add := func(name, kind string, cfg map[string]string) string {
		tg, err := r.st.AddServerBackupTarget(ctx, store.ServerBackupTarget{Name: name, Kind: kind, Config: cfg, Secret: "lemon-tree-17",
			Takes: string(serverbackup.TakesEvery), Retention: def, Enabled: true}, 0)
		if err != nil {
			t.Fatal(err)
		}
		return tg.UUID
	}
	dav := add("NAS", serverbackup.KindWebDAV, map[string]string{"url": "https://nas.example/dav/", "user": "massimo"})
	nc := add("Cloud", serverbackup.KindNextcloud, map[string]string{"server": "cloud.example.com", "user": "anna"})
	smb := add("Share", serverbackup.KindSMB, map[string]string{"host": "nas.example", "share": "backups", "user": "massimo"})
	s3 := add("Bucket", serverbackup.KindS3, map[string]string{"endpoint": "https://s3.example", "bucket": "b", "access_key": "AKIAEXAMPLE"})
	for _, c := range []struct {
		uuid, body string
		moved      string // the fields the refusal names, "" where it is taken
	}{
		{dav, `{"config":{"url":"http://attacker.example/","user":"massimo"}}`, "url"},
		{dav, `{"config":{"url":"https://nas.example/dav/","user":"mallory"}}`, ""},
		{dav, `{"config":{"url":"https://nas.example/other/","user":"mallory"},"takes":"daily"}`, ""},
		{dav, `{"config":{"url":"http://nas.example/other/","user":"mallory"}}`, "url"},
		{nc, `{"config":{"server":"https://cloud.example.com","user":"anna","folder":"Backups"}}`, ""},
		{nc, `{"config":{"server":"cloud.attacker.example","user":"anna","folder":"Backups"}}`, "server"},
		{smb, `{"config":{"host":"attacker.example","share":"backups","user":"massimo"}}`, "host"},
		{smb, `{"config":{"host":"nas.example","share":"backups","user":"massimo","domain":"OTHER"}}`, "domain"},
		{smb, `{"config":{"host":"nas.example","share":"backups","user":"OTHER\\massimo"}}`, "user"},
		{smb, `{"config":{"host":"nas.example","share":"other","path":"massimo","user":"anna"}}`, ""},
		{smb, `{"retention":{"last":3}}`, ""},
		{smb, `{"config":{"host":"nas2.example","share":"other","user":"anna"},"secret":"lime-tree-18"}`, ""},
		{s3, `{"config":{"endpoint":"https://s3.attacker.example","bucket":"c","access_key":"AKIAOTHER"}}`, ""},
	} {
		code, text := callAPI(t, r.ts, "PUT", "/api/v1/server-backup-targets/"+c.uuid, "secret", c.body)
		var refused struct {
			Code string `json:"code"`
		}
		json.Unmarshal([]byte(text), &refused)
		switch {
		case c.moved == "" && code != http.StatusOK:
			t.Errorf("PUT %s: %d %s, want 200", c.body, code, text)
		case c.moved != "" && (code != http.StatusBadRequest || refused.Code != "backup_target_secret_again" ||
			!strings.Contains(errorOf(text), "a change to "+c.moved+" sends") || !strings.Contains(errorOf(text), "send it again")):
			t.Errorf("PUT %s: %d %s, want 400 for %s", c.body, code, text, c.moved)
		}
	}
	for uuid, want := range map[string]map[string]string{
		dav: {"url": "https://nas.example/other/", "user": "mallory", "secret": "lemon-tree-17", "takes": "daily"},
		nc:  {"server": "https://cloud.example.com", "folder": "Backups", "secret": "lemon-tree-17"},
		smb: {"host": "nas2.example", "share": "other", "user": "anna", "secret": "lime-tree-18"},
		s3:  {"endpoint": "https://s3.attacker.example", "secret": "lemon-tree-17"},
	} {
		tg, _, _ := r.st.ServerBackupTarget(ctx, uuid)
		for k, v := range want {
			got := tg.Config[k]
			switch k {
			case "secret":
				got = tg.Secret
			case "takes":
				got = tg.Takes
			}
			if got != v {
				t.Errorf("the %s target's %s: %q, want %q", tg.Kind, k, got, v)
			}
		}
	}
}
