// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/webdav"
)

// The kind is registered with its server, user, folder and app
// password, the server warned of in plain http; its folder is Massimo
// where none is given, and a server that names no server is refused as
// it is checked, not as the target is read.
func TestNextcloudKind(t *testing.T) {
	t.Parallel()
	k, ok := KindOf(KindNextcloud)
	if !ok || len(k.Fields) != 4 {
		t.Fatalf("nextcloud %+v %v", k, ok)
	}
	server, user, folder, pass := k.Fields[0], k.Fields[1], k.Fields[2], k.Fields[3]
	if server.Key != "server" || !server.Required || server.Warn != davURLWarn || user.Key != "user" || !user.Required ||
		folder.Key != "folder" || folder.Required || folder.Default != "Massimo" || pass.Key != "password" || pass.Type != FieldSecret || !pass.Required {
		t.Fatalf("fields %+v", k.Fields)
	}
	cfg, err := k.Check(map[string]string{"server": " cloud.example.com ", "user": "anna"}, true)
	if err != nil || cfg["folder"] != "Massimo" {
		t.Fatalf("check %v %v", cfg, err)
	}
	tgt, err := k.New(cfg, []byte(davPass))
	if err != nil {
		t.Fatal(err)
	}
	if w := tgt.(*WebDAV); w.base.String() != "https://cloud.example.com/remote.php/dav/files/anna/Massimo/" || w.user != "anna" || w.pass != davPass {
		t.Fatalf("made %v %s", w.base, w.user)
	}
	for v, want := range map[string]string{
		"/remote.php/dav/files/anna/Backups":                   "names no server",
		"https://cloud.example.com/remote.php/dav/files/anna/": "the server's address alone, such as https://cloud.example.com",
	} {
		if _, err := k.Check(map[string]string{"server": v, "user": "anna"}, true); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("server %q: %v, want %q", v, err, want)
		}
	}
	// WebDAV's own URL is checked as it is added too, and its error asks for the whole URL
	dav, _ := KindOf(KindWebDAV)
	if _, err := dav.Check(map[string]string{"url": "https:///remote.php/dav/files/anna/Backups", "user": "anna"}, true); err == nil ||
		!strings.Contains(err.Error(), "names no server: give the folder's whole URL, such as https://") {
		t.Errorf("a WebDAV URL without a server: %v", err)
	}
}

// The URL is the server's address with its path, then
// remote.php/dav/files/, the user and the folder, each part escaped; an
// address that is no server's alone or whose path has a ".", a ".." or
// an empty part, a user that is "." or "..", or that a path or basic
// authentication cannot carry, and a folder that is none are refused:
// none of them reaches the user's folder.
func TestNextcloudURL(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ server, user, folder, want string }{
		{"cloud.example.com", "anna", "Massimo", "https://cloud.example.com/remote.php/dav/files/anna/Massimo/"},
		{"https://cloud.example.com/", "anna", "/Backups/Massimo/", "https://cloud.example.com/remote.php/dav/files/anna/Backups/Massimo/"},
		{"HTTP://nas.local:8080/nextcloud", "anna", "Massimo", "http://nas.local:8080/nextcloud/remote.php/dav/files/anna/Massimo/"},
		{"https://example.com/my cloud/", "anna maria", "Back ups/50% & more?#",
			"https://example.com/my%20cloud/remote.php/dav/files/anna%20maria/Back%20ups/50%25%20&%20more%3F%23/"},
		{"cloud.example.com", "anna@example.com", "Massimo", "https://cloud.example.com/remote.php/dav/files/anna@example.com/Massimo/"},
	} {
		got, err := NextcloudURL(c.server, c.user, c.folder)
		if err != nil || got != c.want {
			t.Errorf("%q %q %q: %s %v, want %s", c.server, c.user, c.folder, got, err, c.want)
			continue
		}
		// the WebDAV client reads it back as the same folder
		if w, err := NewWebDAV(got, c.user, nil); err != nil || w.base.String() != c.want {
			t.Errorf("%s read back: %v %v", got, w, err)
		}
	}
	for _, c := range []struct{ server, user, folder string }{
		{"", "anna", "Massimo"},
		{"ftp://cloud.example.com", "anna", "Massimo"},
		{"https://anna:pw@cloud.example.com", "anna", "Massimo"},
		{"https://cloud.example.com/?a=b", "anna", "Massimo"},
		{"https://cloud.example.com/#x", "anna", "Massimo"},
		{"https://cloud.example.com/remote.php", "anna", "Massimo"},
		{"https://cloud example.com", "anna", "Massimo"},
		{"https://example.com/a/../nextcloud", "anna", "Massimo"},
		{"https://example.com/./nextcloud", "anna", "Massimo"},
		{"https://example.com/nextcloud/..", "anna", "Massimo"},
		{"https://example.com/%2e%2e/nextcloud", "anna", "Massimo"},
		{"https://example.com//nextcloud", "anna", "Massimo"},
		{"https://example.com/nextcloud//", "anna", "Massimo"},
		{"https://example.com//", "anna", "Massimo"},
		{"cloud.example.com", ".", "Massimo"},
		{"cloud.example.com", "..", "Massimo"},
		{"cloud.example.com", "", "Massimo"},
		{"cloud.example.com", "an/na", "Massimo"},
		{"cloud.example.com", `an\na`, "Massimo"},
		{"cloud.example.com", "an:na", "Massimo"},
		{"cloud.example.com", "anna", ""},
		{"cloud.example.com", "anna", "/"},
		{"cloud.example.com", "anna", ".."},
		{"cloud.example.com", "anna", "Backups/../other"},
		{"cloud.example.com", "anna", "./Backups"},
	} {
		if got, err := NextcloudURL(c.server, c.user, c.folder); err == nil {
			t.Errorf("%q %q %q taken: %s", c.server, c.user, c.folder, got)
		}
	}
}

// A Nextcloud target served under a path of its own, its user and its
// folder needing escapes, is reached under remote.php/dav/files: its
// test, a copy put, listed, read by a range and deleted, the file in
// the user's folder on the server.
func TestNextcloudRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	const user, folder = "anna maria", "Back ups/50% & more"
	fsys := webdav.NewMemFS()
	dav := &webdav.Handler{Prefix: "/cloud", FileSystem: fsys, LockSystem: webdav.NewMemLS()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != user || p != davPass {
			http.Error(w, "who are you", http.StatusUnauthorized)
			return
		}
		dav.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	k, _ := KindOf(KindNextcloud)
	cfg, err := k.Check(map[string]string{"server": srv.URL + "/cloud", "user": user, "folder": folder}, true)
	if err != nil {
		t.Fatal(err)
	}
	tgt, err := k.New(cfg, []byte(davPass))
	if err != nil {
		t.Fatal(err)
	}
	if err := tgt.Check(ctx); err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte("massimo "), 1000)
	if err := tgt.Put(ctx, "a.zip", bytes.NewReader(data), int64(len(data))); err != nil {
		t.Fatal(err)
	}
	const dir = "/remote.php/dav/files/anna maria/Back ups/50% & more"
	if fi, err := fsys.Stat(ctx, dir+"/a.zip"); err != nil || fi.Size() != int64(len(data)) {
		t.Fatalf("on the server: %v %v", fi, err)
	}
	list, err := tgt.List(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "a.zip" || list[0].Size != int64(len(data)) {
		t.Fatalf("list %+v %v", list, err)
	}
	f, n, err := tgt.Open(ctx, "a.zip")
	if err != nil || n != int64(len(data)) {
		t.Fatalf("open %d %v", n, err)
	}
	got, err := io.ReadAll(io.NewSectionReader(f, 0, n))
	f.Close()
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read %d bytes %v", len(got), err)
	}
	if err := tgt.Delete(ctx, "a.zip"); err != nil {
		t.Fatal(err)
	}
	if _, err := fsys.Stat(ctx, dir+"/a.zip"); !os.IsNotExist(err) {
		t.Fatalf("after the delete: %v", err)
	}
	bad, err := k.New(cfg, []byte("wrong"))
	if err != nil {
		t.Fatal(err)
	}
	if err := bad.Check(ctx); err == nil || strings.Contains(err.Error(), "wrong") {
		t.Fatalf("a wrong password: %v", err)
	}
}
