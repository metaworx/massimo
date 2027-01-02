// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The guard (AP AppPages D16-A): the apps' connect page is not the web
// page, and a shared part that reads a global of the web page's scripts
// (state, api, helpOpen, ...) is a part that breaks there: at load where it
// writes one, else when it is drawn or called. The names the web page's
// scripts declare to the type check, src/plain/<script>.d.ts, are known;
// the connect target's build passes each that the page's own scripts do not
// declare to esbuild as a marker, and a marker left in the bundle refuses
// the build. Nobody keeps a list.

// markerPrefix and markerSuffix make a global's marker: an identifier no
// source has, which Define puts in place of each free use of the global.
const (
	markerPrefix = "__uibundle_page_global_"
	markerSuffix = "__"
)

var (
	// scriptSrc is a script element of a page, with its src.
	scriptSrc = regexp.MustCompile(`<script\s[^>]*?src="([^"]+)"`)
	// declared is a global declared in a plain/*.d.ts, inside its
	// declare global block: a value, not a type.
	declared = regexp.MustCompile(`(?m)^\s*(?:declare\s+)?(?:const|let|var|function|class|enum|namespace)\s+([A-Za-z_$][\w$]*)`)
	// markerUse is a marker in a bundle's text.
	markerUse = regexp.MustCompile(regexp.QuoteMeta(markerPrefix) + `([\w$]+?)` + regexp.QuoteMeta(markerSuffix) + `\b`)
)

// pageScripts are the names, without directory and extension, of the
// scripts the page at pagePath (from root) loads.
func pageScripts(root, pagePath string) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pagePath)))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, m := range scriptSrc.FindAllStringSubmatch(string(b), -1) {
		base := path.Base(m[1])
		names = append(names, strings.TrimSuffix(base, path.Ext(base)))
	}
	return names, nil
}

// pageGlobals are the globals that the page's scripts do not declare and
// the plain scripts do: the names src/plain/*.d.ts declare, minus those of
// the d.ts files of the scripts the page at pagePath loads. Sorted.
func pageGlobals(root, pagePath string) ([]string, error) {
	loaded, err := pageScripts(root, pagePath)
	if err != nil {
		return nil, err
	}
	own := map[string]bool{}
	for _, s := range loaded {
		own[s+".d.ts"] = true
	}
	dir := filepath.Join(root, filepath.FromSlash(path.Dir(pagePath)), "src", "plain")
	files, err := filepath.Glob(filepath.Join(dir, "*.d.ts"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no *.d.ts in %s: the guard has nothing to guard with", dir)
	}
	set := map[string]bool{}
	ours := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		found := declared.FindAllStringSubmatch(string(b), -1)
		if len(found) == 0 {
			return nil, fmt.Errorf("%s declares no global: the guard's pattern found none", f)
		}
		for _, m := range found {
			if own[filepath.Base(f)] {
				ours[m[1]] = true
			} else {
				set[m[1]] = true
			}
		}
	}
	var names []string
	for n := range set {
		if !ours[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names, nil
}

// guardDefines are the markers of names, for esbuild's Define.
func guardDefines(names []string) map[string]string {
	def := make(map[string]string, len(names))
	for _, n := range names {
		m := markerPrefix + n + markerSuffix
		def[n] = m
		// window.x and globalThis.x are the global as well.
		def["window."+n] = m
		def["globalThis."+n] = m
	}
	return def
}

// markersIn are the globals whose markers a bundle's text holds, sorted.
func markersIn(out []byte) []string {
	seen := map[string]bool{}
	for _, m := range markerUse.FindAllSubmatch(out, -1) {
		seen[string(m[1])] = true
	}
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// guardError is the build's refusal for the globals found: each with the
// inputs that have a part in the output and mention it, from the metafile.
func guardError(root string, t target, found []string, metafile string) error {
	var meta struct {
		Outputs map[string]struct {
			Inputs map[string]struct {
				BytesInOutput int `json:"bytesInOutput"`
			} `json:"inputs"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal([]byte(metafile), &meta); err != nil {
		return fmt.Errorf("guard: the metafile: %w", err)
	}
	var inputs []string
	for _, o := range meta.Outputs {
		for in, v := range o.Inputs {
			if v.BytesInOutput > 0 && !strings.HasPrefix(in, "third_party/") {
				inputs = append(inputs, in)
			}
		}
	}
	sort.Strings(inputs)
	src := map[string]string{}
	for _, in := range inputs {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(in))); err == nil {
			src[in] = string(b)
		}
	}
	// A line that imports names the file, not a use: left out.
	importLine := regexp.MustCompile(`(?m)^.*\bfrom\s+["'][^"']*["'].*$`)
	for p, text := range src {
		src[p] = importLine.ReplaceAllString(text, "")
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s takes a global of the web page's scripts, which %s does not load; the files that mention each:\n", t.out, t.page)
	for _, n := range found {
		word := regexp.MustCompile(`(?:^|[^\w$])` + regexp.QuoteMeta(n) + `(?:[^\w$]|$)`)
		var in []string
		for _, p := range inputs {
			if word.MatchString(src[p]) {
				in = append(in, p)
			}
		}
		if len(in) == 0 {
			in = []string{"(no input names it: a part of a vendored file?)"}
		}
		fmt.Fprintf(&sb, "  %s: %s\n", n, strings.Join(in, ", "))
	}
	sb.WriteString("A shared part the app takes reads no such global: move what it needs into shared TS, or reach it through a host the web page registers (docs/ui-internals.md, \"How the page is built\"; tools/uibundle/README.md, \"The guard\").")
	return fmt.Errorf("%s", sb.String())
}
