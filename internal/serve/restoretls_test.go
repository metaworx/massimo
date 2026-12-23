// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"crypto/ecdsa"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The TLS files of another box's backup, restored over the API on a
// server that cannot restart itself, do not stay served: by the restore's
// answer the handshake shows a certificate of this server's own CA, which
// an app pins and a sign-in's check names (found in the review of AP
// AppPages v2.2, Block 31).
func TestRestoreTLSKeepsOwnCA(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	o := TLS{Mode: "self-signed"}

	// The other box's backup, with its certificate and key (-key-in-backups).
	other := storekit.Open(t, "")
	if _, err := sourceFor(o, "127.0.0.1:0", other.Dir(), boxIdentity{key: other.CAKey(), node: other.NodeID()}); err != nil {
		t.Fatal(err)
	}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	k.Recipient.Label = "safe"
	files := BackupTLSFiles(o, other.Dir(), true)
	if len(files) != 2 {
		t.Fatalf("the other box's TLS files: %v", files)
	}
	backup := filepath.Join(t.TempDir(), "backup.zip")
	if _, err := serverbackup.Write(t.Context(), serverbackup.Inputs{Store: other, TLSFiles: files, Trigger: serverbackup.TriggerManual},
		[]serverbackup.Recipient{k.Recipient}, backup); err != nil {
		t.Fatal(err)
	}

	inst, _ := openChecked(t, t.TempDir(), o)
	st := inst.Store()
	if _, err := st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "safe", Recipient: k.Recipient.Line,
		Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	ownCA := func(when string) {
		t.Helper()
		ca := boxCAOf(getChecked(t, inst, "").TLS.PeerCertificates)
		if ca == nil {
			t.Fatalf("%s: no box CA in the chain", when)
		}
		if key, ok := ca.PublicKey.(*ecdsa.PublicKey); !ok || !key.Equal(&st.CAKey().PublicKey) {
			t.Errorf("%s: the handshake shows %s, not this server's CA", when, ca.Subject.CommonName)
		}
	}
	ownCA("before the restore")
	if _, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOwner}, checkedPassword, 0); err != nil {
		t.Fatal(err)
	}

	client := (&port{addr: inst.Addr()}).client("", nil)
	client.Timeout = 0 // the test's context bounds the restore, which takes a backup first
	token := ""        // the owner's session, once signed in: a fresh one, so that nothing more is asked
	// Built by hand, not through testkit.Request, which has not the client's TLS configuration.
	post := func(path, contentType string, body io.Reader, want int) string {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+inst.Addr()+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", contentType)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("POST %s: %d %s %v, want %d", path, resp.StatusCode, b, err, want)
		}
		return string(b)
	}
	var session struct{ Token string }
	login := post("/api/v1/login", "application/json", strings.NewReader(`{"user":"anna","password":"`+checkedPassword+`"}`), http.StatusOK)
	if err := json.Unmarshal([]byte(login), &session); err != nil {
		t.Fatal(err)
	}
	token = session.Token
	zip, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	var uploaded struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	if err := json.Unmarshal([]byte(post("/api/v1/server-backups/upload", "application/zip", strings.NewReader(string(zip)), http.StatusCreated)), &uploaded); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"key_file": string(k.File(time.Now())), "scopes": []string{}, "tls": true})
	if err != nil {
		t.Fatal(err)
	}
	answer := post("/api/v1/server-backups/"+uploaded.Backup.UUID+"/restore", "application/json", strings.NewReader(string(body)), http.StatusOK)
	if !strings.Contains(answer, `"started": false`) || !strings.Contains(answer, `"tls-cert"`) {
		t.Fatalf("the restore: %s", answer)
	}
	ownCA("after the restore")
}
