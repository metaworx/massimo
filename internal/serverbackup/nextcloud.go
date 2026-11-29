// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// The Nextcloud target (AP ServerBackup v1.1, Block 12, D25-A): a folder
// in a Nextcloud user's files, reached by the WebDAV target's client
// (webdav.go), signed in to with an app password. Its URL is made of the
// server's address, the user and the folder,
// <server>/remote.php/dav/files/<user>/<folder>/, each part escaped;
// ownCloud serves its files at the same path.

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// KindNextcloud is the Nextcloud target's kind.
const KindNextcloud = "nextcloud"

// nextcloudFolder is the folder of a Nextcloud target where none is given.
const nextcloudFolder = "Massimo"

// nextcloudExample is a Nextcloud server's address, which an error about
// the server field shows.
const nextcloudExample = "https://cloud.example.com"

func init() {
	Register(Kind{
		Name: KindNextcloud,
		Fields: []Field{
			// the app password goes to the server: a new user or folder keeps it, another server asks for it again (D26-A)
			{Key: "server", Type: FieldText, Required: true, Warn: davURLWarn, Where: WhereURL},
			{Key: "user", Type: FieldText, Required: true},
			{Key: "folder", Type: FieldText, Default: nextcloudFolder},
			{Key: "password", Type: FieldSecret, Required: true},
		},
		New: func(cfg map[string]string, secret []byte) (Target, error) {
			return NewNextcloud(cfg["server"], cfg["user"], cfg["folder"], secret)
		},
		Valid: func(cfg map[string]string) error {
			_, err := NextcloudURL(cfg["server"], cfg["user"], cfg["folder"])
			return err
		},
	})
}

// NewNextcloud returns the target of a folder in the files of user on
// the Nextcloud server at server, signed in to with password, an app
// password: the WebDAV target of NextcloudURL.
func NewNextcloud(server, user, folder string, password []byte) (*WebDAV, error) {
	u, err := NextcloudURL(server, user, folder)
	if err != nil {
		return nil, err
	}
	return NewWebDAV(u, user, password)
}

// NextcloudURL is the WebDAV URL of folder in the files of user on the
// Nextcloud server at server: the server's address, https where it names
// no scheme, with the path it is served under (https://example.com/cloud),
// then remote.php/dav/files/, the user and the folder's parts, each
// escaped as one part of the path. An address with a user, a query, a
// fragment or remote.php in it is refused, the server's address alone
// asked for, and so is one whose path has a ".", a ".." or an empty part
// (//); so is a user that is "." or "..", or has a slash, a backslash or
// a colon, and a folder that is none, or has a "." or ".." part: each
// would reach another folder than the user's.
func NextcloudURL(server, user, folder string) (string, error) {
	s := strings.TrimSpace(server)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	switch {
	case err != nil:
		return "", fmt.Errorf("serverbackup: nextcloud: the server's address does not parse (%w): give it as you open Nextcloud, such as %s", err, nextcloudExample)
	case u.Scheme != "https" && u.Scheme != "http":
		return "", fmt.Errorf("serverbackup: nextcloud: %s:// is no address of a Nextcloud server, want https:// or http://", u.Scheme)
	case u.Host == "":
		return "", fmt.Errorf("serverbackup: nextcloud: the server's address names no server: give it as you open Nextcloud, such as %s", nextcloudExample)
	case u.User != nil:
		return "", errors.New("serverbackup: nextcloud: the user and the password go in their own fields, not in the server's address")
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "":
		return "", errors.New("serverbackup: nextcloud: the server's address has a query or a fragment")
	case strings.Contains(u.Path+"/", "/remote.php/"):
		return "", fmt.Errorf("serverbackup: nextcloud: the server's address alone, such as %s: the folder's path is made of the user and the folder", nextcloudExample)
	case badPath(u.Path):
		return "", fmt.Errorf("serverbackup: nextcloud: the server's address %q: a path without . or .. or // in it, such as https://example.com/nextcloud", server)
	case user == "" || user == "." || user == ".." || strings.ContainsAny(user, `/\:`):
		return "", errors.New(`serverbackup: nextcloud: a user, not . or .., without /, \ or :`)
	}
	var parts []string
	for _, p := range strings.Split(folder, "/") {
		switch p {
		case "":
			continue
		case ".", "..":
			return "", fmt.Errorf("serverbackup: nextcloud: the folder %q: a folder in the user's files, without . or .. in its path", folder)
		}
		parts = append(parts, url.PathEscape(p))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("serverbackup: nextcloud: the folder %q: a folder in the user's files, such as Backups/%s", folder, nextcloudFolder)
	}
	return u.Scheme + "://" + u.Host + strings.TrimSuffix(u.EscapedPath(), "/") + "/remote.php/dav/files/" +
		url.PathEscape(user) + "/" + strings.Join(parts, "/") + "/", nil
}

// badPath reports whether a server's path, as read from its address, has
// a ".", a ".." or an empty part, its one leading and one trailing slash
// aside: "/nextcloud/" is a path, "/a/../b", "/./a" and "//a" are not.
func badPath(p string) bool {
	if p == "" || p == "/" {
		return false
	}
	for _, part := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(p, "/"), "/"), "/") {
		if part == "" || part == "." || part == ".." {
			return true
		}
	}
	return false
}
