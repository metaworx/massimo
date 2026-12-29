// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/credits"
	"go.metaworx.ch/massimo/internal/password"
)

// The web UI: HTML, CSS and plain JavaScript, and the page's parts,
// TypeScript that make ui bundles from ui/src/ into ui/parts.js, and for
// the apps' connect page into ui/connect-parts.js (tools/uibundle,
// docs/ui.md). git does not keep the bundles: they are named here, so
// that a build without one stops with its name. The UI is
// served at / (the page, assembled from index.html and the partials at
// start) and /ui/ (the files, the translations under /ui/i18n/, Massimo's
// mark under /ui/brand/, which make ui-brand writes from tools/brand,
// the vendored OPAQUE client under /ui/vendor/, ui/vendor/README.md, the
// credits and licences at /ui/credits.json, internal/credits, EFF's
// long word list a suggested password draws from, /ui/words-en.txt,
// third_party/eff-wordlist/, and the list of common passwords a new one
// is held to, /ui/common-passwords.bin, internal/password) and
// talks to the API; beside the page, /sw.js is its service worker, whose
// scope is the page's, /manifest.webmanifest makes it installable, and
// /favicon.ico is where browsers look for an icon. /ui/connect.html is the
// apps' connect page, a page of its own (docs/app.md).
//
//go:embed ui/index.html ui/boot.js ui/browser-probe.js ui/browser-check.js ui/connect.html ui/i18n.js ui/components.js ui/app.js ui/header.js ui/home.js ui/rooms.js ui/tiles.js ui/week-program.js ui/config.js ui/login.js ui/providers.js ui/theme.js ui/notify.js ui/notifytext.js ui/sw.js ui/manifest.webmanifest ui/style.css ui/i18n/*.json ui/brand/*.svg ui/brand/*.css ui/brand/*.png ui/brand/*.ico ui/partials/*.html ui/vendor/opaque.js ui/vendor/opaque.LICENSE ui/words-en.txt ui/parts.js ui/connect-parts.js
var uiFiles embed.FS

// uiPartials are the frames of the page's skeleton in ui/partials/, a
// file per feature, by the marker of index.html they replace
// (<!-- partials: system -->), in their order there: the header, My
// settings' notes, the section cards of System settings (in two markers:
// before and in the cards that flow in two columns), the cards of
// Maintenance (the server's own first, the Limits card after them, then
// its backups beside the Cubes' backups), System info's card, the Cube
// page, the devices without a room and the toast,
// each named for what it holds and saying which script or part uses it.
// A frame that would be one element, the place a part draws into, is in
// index.html itself.
var uiPartials = []struct {
	marker string
	files  []string
}{
	{"header", []string{"header.html"}},
	{"prefs", []string{"page.html"}},
	{"system", []string{"cubes.html"}},
	{"system-flow", []string{"users.html", "providers.html", "mail.html", "integrations.html", "apartments.html", "roles.html", "capabilities.html"}},
	{"maint", []string{"software.html", "maintenance.html", "limits.html", "server-backups.html", "backup.html"}},
	{"info", []string{"system-info.html"}},
	{"cube-page", []string{"cube-page.html"}},
	{"unlisted", []string{"unlisted.html"}},
	{"toast", []string{"toast.html"}},
}

// uiPage assembles the page: index.html, the skeleton, with each marker
// line replaced by its partials, every line of them indented as the
// marker is. A marker that is missing or there twice, or a partial that
// is missing, is an error.
func uiPage(files fs.FS) ([]byte, error) {
	page, err := fs.ReadFile(files, "index.html")
	if err != nil {
		return nil, err
	}
	for _, p := range uiPartials {
		marker := []byte("<!-- partials: " + p.marker + " -->")
		if n := bytes.Count(page, marker); n != 1 {
			return nil, fmt.Errorf("index.html: %d markers %s, want 1", n, marker)
		}
		at := bytes.Index(page, marker)
		start := bytes.LastIndexByte(page[:at], '\n') + 1
		indent := page[start:at]
		if len(bytes.TrimLeft(indent, " \t")) != 0 {
			return nil, fmt.Errorf("index.html: marker %s not on a line of its own", marker)
		}
		end := at + len(marker)
		if i := bytes.IndexByte(page[end:], '\n'); i >= 0 {
			end += i + 1
		} else {
			end = len(page)
		}
		var b bytes.Buffer
		for _, name := range p.files {
			part, err := fs.ReadFile(files, "partials/"+name)
			if err != nil {
				return nil, err
			}
			for _, line := range bytes.SplitAfter(part, []byte("\n")) {
				if len(bytes.TrimSpace(line)) > 0 {
					b.Write(indent)
				}
				b.Write(line)
			}
			if len(part) > 0 && part[len(part)-1] != '\n' {
				b.WriteByte('\n')
			}
		}
		page = slices.Concat(page[:start], b.Bytes(), page[end:])
	}
	return page, nil
}

// uiLanguageFile is the name of a translation file: a language code.
var uiLanguageFile = regexp.MustCompile(`^[a-z][a-z]\.json$`)

// uiRoutes registers the page and its files. The page is assembled once
// (uiPage); index.html and the partials are not served on their own.
// The token check applies to /api only; the files are public, the API
// behind them is not. Every file carries an ETag of the server version and its name, so that the
// browser, which revalidates each (no-cache), gets a 304 instead of the
// file again while the server version stays.
func (s *Server) uiRoutes(mux *http.ServeMux) {
	sub, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		panic(err)
	}
	page, err := uiPage(sub)
	if err != nil {
		panic(err)
	}
	version := uiETagVersion(s.opts.Version, s.started)
	cache := func(w http.ResponseWriter, name string) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", `"`+version+"/"+name+`"`)
	}
	serve := func(w http.ResponseWriter, r *http.Request, name string) {
		if st, err := fs.Stat(sub, name); err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		cache(w, name)
		http.ServeFileFS(w, r, sub, name)
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		cache(w, "index.html")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(page))
	})
	mux.HandleFunc("GET /ui/{file}", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		name := r.PathValue("file")
		if name == "index.html" || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		serve(w, r, name)
	})
	// The service worker beside the page, so that its scope is the
	// page's, and the manifest, whose relative addresses resolve there.
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		serve(w, r, "sw.js")
	})
	mux.HandleFunc("GET /manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		w.Header().Set("Content-Type", "application/manifest+json")
		serve(w, r, "manifest.webmanifest")
	})
	// Massimo's mark: an SVG is an image with a style of its own (the
	// favicon's dark rule), which the page's policy would refuse it; an
	// image runs no script. Go's table has no .ico.
	brand := func(w http.ResponseWriter, r *http.Request, name string) {
		securityHeaders(w)
		switch path.Ext(name) {
		case ".svg":
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		}
		serve(w, r, "brand/"+name)
	}
	mux.HandleFunc("GET /ui/brand/{file}", func(w http.ResponseWriter, r *http.Request) {
		brand(w, r, r.PathValue("file"))
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		brand(w, r, "favicon.ico")
	})
	// The credits and licences of what the binary includes, which System
	// info shows (internal/credits): the embedded list, a file as the
	// others are.
	// Its ETag holds its digest too (creditsDigest): a server of the same
	// version built with another Go or other modules serves another list.
	mux.HandleFunc("GET /ui/credits.json", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		cache(w, "credits.json/"+creditsDigest())
		http.ServeContent(w, r, "credits.json", time.Time{}, bytes.NewReader(credits.JSON()))
	})
	// The list of common passwords, the bytes the server checks a new
	// password against (password.Common), which the page asks alike; the
	// first owner's form has no token. Its ETag holds the list's digest.
	mux.HandleFunc("GET /ui/common-passwords.bin", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		cache(w, "common-passwords.bin/"+commonDigest())
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, r, "common-passwords.bin", time.Time{}, bytes.NewReader(password.Common()))
	})
	mux.HandleFunc("GET /ui/vendor/{file}", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		serve(w, r, "vendor/"+r.PathValue("file"))
	})
	mux.HandleFunc("GET /ui/i18n/{lang}", func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		name := r.PathValue("lang")
		if !uiLanguageFile.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		serve(w, r, "i18n/"+name)
	})
}

// creditsDigest is the start of the SHA-256 of the credits as the server
// serves them, in hex, which their ETag holds: they carry the versions of
// Go and of the modules the binary was built with (internal/credits).
var creditsDigest = sync.OnceValue(func() string {
	sum := sha256.Sum256(credits.JSON())
	return hex.EncodeToString(sum[:8])
})

// commonDigest is the start of the SHA-256 of the list of common
// passwords, in hex, which its ETag holds.
var commonDigest = sync.OnceValue(func() string {
	sum := sha256.Sum256(password.Common())
	return hex.EncodeToString(sum[:8])
})

// uiETagVersion is the version part of the UI files' ETags: the server
// version without the "massimo" in front and the build details after it,
// in the characters an ETag may hold. A build from a modified tree
// ("-dirty") can differ from another of the same version, so its files
// are told apart by the time the server started as well.
func uiETagVersion(v string, started time.Time) string {
	f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(v), "massimo "))
	short := "dev"
	if len(f) > 0 {
		short = f[0]
	}
	if short == "dev" || strings.Contains(short, "dirty") {
		short += "+" + strconv.FormatInt(started.UnixNano(), 36)
	}
	return etagChars(short)
}

// etagChars is s in the characters an ETag may hold, '_' for the others.
func etagChars(s string) string {
	return strings.Map(func(c rune) rune {
		if c <= ' ' || c == '"' || c == 0x7f || c > 0x7e {
			return '_'
		}
		return c
	}, s)
}

// securityHeaders restricts the page to its own origin: scripts, styles
// and requests only from the server itself, no framing, no MIME sniffing.
// WebAssembly is allowed to compile, which the vendored OPAQUE client
// needs ('wasm-unsafe-eval' allows that and no eval of JavaScript); the
// service worker and the manifest are the server's own as well.
func securityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' data:; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}
