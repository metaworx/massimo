// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stubMdHTML stands for the guidelines' md_html.py, which a checkout without
// the submodule does not have: headings with ids, fenced code, and links to a
// listed page as its .html.
const stubMdHTML = `import re, sys
args = sys.argv[1:]
pages = [args[i + 1] for i, a in enumerate(args) if a == '--page']
source = args[args.index('--source') + 1]
import posixpath
def link(m):
    text, url = m.group(1), m.group(2)
    path, sep, frag = url.partition('#')
    full = posixpath.normpath(posixpath.join(posixpath.dirname(source), path))
    if full in pages and path.endswith('.md'):
        url = path[:-3] + '.html' + sep + frag
    return '<a href="%s">%s</a>' % (url, text)
code = False
for line in sys.stdin.read().splitlines():
    if line.startswith('` + "```" + `'):
        print('</code></pre>' if code else '<pre><code>', end='' if not code else '\n')
        code = not code
        continue
    if code:
        print(line)
        continue
    line = re.sub(r'\[([^]]*)\]\(([^)]*)\)', link, line)
    m = re.match(r'(#+) (.*)', line)
    if m:
        ident = re.sub(r'[^a-z0-9]+', '-', m.group(2).lower()).strip('-')
        print('<h%d id="%s">%s</h%d>' % (len(m.group(1)), ident, m.group(2), len(m.group(1))))
    elif line:
        print('<p>%s</p>' % line)
`

const siteCommit = "0123456789abcdef0123456789abcdef01234567"

const siteHome = `<!DOCTYPE html>
<html lang="en"><head>
<title>The home's title</title>
<meta name="description" content="The home's description.">
</head><body>
<header>
<h1>Massimo</h1>
<p>One sentence. <a href="docs/start.md#one">Start here</a></p>
</header>
<main>
<p><picture><source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dark.png"><img src="docs/screenshots/light.png" alt="x"></picture></p>
<h2>Features</h2>
<p><a href="https://github.com/metaworx/massimo/blob/{{REF}}/LICENSE">licence</a>
<a href="https://github.com/metaworx/massimo#what">front</a>
<a href="https://massimo.metaworx.ch/#settings">settings</a></p>
<pre><code>Types: deb
Suites: alpha
Signed-By: /usr/share/keyrings/massimo-archive-keyring.gpg</code></pre>
<h2 id="settings">The first settings</h2>
<p>Text.</p>
</main>
<footer><p>Footer.</p></footer>
</body></html>
`

const siteAptBlock = `<!-- BEGIN GENERATED PARTIAL docs/fragments/_apt-sources.md - do not edit -->
` + "```" + `
Suites: alpha
Signed-By: /usr/share/keyrings/massimo-archive-keyring.gpg
` + "```" + `
<!-- END GENERATED PARTIAL docs/fragments/_apt-sources.md -->
`

// TestSiteHome holds the home page of this checkout to what TestSitePages'
// made-up one cannot: the anchors of the install parts it once held, no
// block of commands, and the opening it shares with the README.
func TestSiteHome(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join("site", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, id := range []string{
		"settings",
		"debian-ubuntu-raspberry-pi-os-the-apt-repository",
		"linux-and-macos-the-binary-as-a-service",
		"macos-homebrew",
		"windows-the-service",
		"android-the-f-droid-repository",
		"from-source",
	} {
		if !strings.Contains(page, ` id="`+id+`"`) {
			t.Errorf("the home page has no id %q, which an old link names", id)
		}
	}
	if strings.Contains(page, "<pre") {
		t.Error("the home page has a block of commands: they are the install pages'")
	}
	opening := "docs/fragments/_opening.md"
	for _, mark := range []string{"BEGIN", "END"} {
		if !strings.Contains(page, "<!-- "+mark+" GENERATED PARTIAL "+opening+" ") {
			t.Errorf("the home page lacks the %s mark of the opening's fragment", mark)
		}
	}
}

// TestSitePages: site.py gives every page a header, the documents by the
// list's groups and "on this page", keeps the landing page's title and
// description, leads its links into the channel, those a fragment writes to
// a .md file included, names the published suites where a document marks the
// place, and sets the channel's apt suite on it and in the documents;
// a tree whose list has no groups and whose home is the older one is built
// all the same, and check passes on both.
func TestSitePages(t *testing.T) {
	t.Parallel()
	python, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs python3")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "md_html.py")
	writeTreeFile(t, stub, []byte(stubMdHTML))
	site := filepath.Join(dir, "site")
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(python, append([]string{"-B", "site/site.py"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("site.py %s: %v\n%s", args[0], err, out)
		}
	}
	build := func(channel string, files map[string]string) {
		t.Helper()
		tree := filepath.Join(dir, "tree-"+channel)
		for name, body := range files {
			writeTreeFile(t, filepath.Join(tree, filepath.FromSlash(name)), []byte(body))
		}
		run("docs", "--tree", tree, "--out", site, "--channel", channel, "--commit", siteCommit,
			"--version", "v0.0.0", "--pin", "pin", "--repo", "metaworx/massimo", "--md-html", stub,
			"--suites", "alpha, devel")
	}
	build("devel", map[string]string{
		"LICENSE":                   "x\n",
		"packaging/site/index.html": siteHome,
		"docs/fragments/_documents.md": "> **Fragment** - x\n\n# The documents\n\n## Start\n\n" +
			"- [docs/start.md](docs/start.md): start\n- [docs/old.md](docs/old.md): the old address\n" +
			"  <!-- site: not listed -->\n\n## Run\n\n- [docs/debian.md](docs/debian.md),\n" +
			"  [docs/api.yaml](docs/api.yaml): run\n",
		"docs/old.md":                "# Old\n",
		"docs/start.md":              "# Start here\n\n## One\n\n## Two\n\n[s](https://massimo.metaworx.ch/#settings)\n",
		"docs/debian.md":             "# Debian (v1.2.3)\n\n<!-- site: suites -->\n\n" + siteAptBlock,
		"docs/api.yaml":              "x\n",
		"docs/screenshots/light.png": "x",
		"docs/screenshots/dark.png":  "x",
	})
	// An older line: no groups, a title that is the project's name alone,
	// its own list of documents on the home.
	build("alpha", map[string]string{
		"LICENSE": "x\n",
		"packaging/site/index.html": "<html><head><title>Massimo</title></head><body><header><h1>Massimo</h1></header>" +
			"<main><h2>Install</h2><p>i</p><h2>Documentation</h2><ul><li>old list</li></ul></main></body></html>",
		"docs/fragments/_documents.md": "# The documents\n\n- [README.md](README.md): what it is, and more\n- [docs/a.md](docs/a.md): y\n",
		"README.md":                    "# Massimo\n",
		"docs/a.md":                    "# A page\n",
	})
	// build.sh puts these beside the pages.
	for _, name := range []string{"site.css", "docs.js"} {
		writeTreeFile(t, filepath.Join(site, name), []byte("x"))
	}
	run("index", "--out", site)
	run("check", "--out", site)

	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(site, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	has := func(name string, want ...string) {
		t.Helper()
		page := read(name)
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Errorf("%s does not hold %q", name, w)
			}
		}
	}
	lacks := func(name, not string) {
		t.Helper()
		if strings.Contains(read(name), not) {
			t.Errorf("%s holds %q", name, not)
		}
	}
	blob := "https://github.com/metaworx/massimo/blob/" + siteCommit + "/"
	has("docs/devel/docs/start.html",
		`<a class="skip" href="#content">`, `<header class="doc-header">`, `<main id="content"`,
		`<nav class="sidebar" id="documents" aria-label="Documents">`,
		"<details open>\n<summary>Start</summary>", "<details>\n<summary>Run</summary>",
		`<li><a href="../docs/start.html" aria-current="page">Start here</a></li>`,
		`<li><a href="../docs/debian.html">Debian</a></li>`, `<a href="`+blob+`docs/api.yaml">api.yaml</a>`,
		`<nav class="toc" aria-label="On this page">`, `<li class="level-1"><a href="#two">Two</a></li>`,
		`href="../index.html#settings"`)
	lacks("docs/devel/docs/debian.html", `aria-label="On this page"`)
	has("docs/devel/docs/debian.html", "Suites: devel\nSigned-By: /usr/share/keyrings/massimo-rolling-archive-keyring.gpg",
		"<p>One suite per update channel: alpha, devel.</p>")
	has("docs/devel/index.html",
		"<title>The home's title</title>", `<meta name="description" content="The home's description.">`,
		"Suites: devel\nSigned-By: /usr/share/keyrings/massimo-rolling-archive-keyring.gpg",
		`href="`+blob+`LICENSE"`, `href="`+blob+`README.md#what"`, `href="#settings"`,
		`<h2 id="features">Features</h2>`, `<body class="doc landing">`, `href="#documentation">All documents`,
		"</ul>\n</details>\n</nav>\n<h2 id=\"features\">", `<a href="#features">Features</a>`,
		`<h2 id="documentation">Documentation</h2>`, `<h3 id="run">Run</h3>`,
		`<li><a href="docs/debian.html">Debian</a></li>`, `<p>Footer.</p>`)
	has("docs/devel/index.html", `<a href="docs/start.html#one">Start here</a>`)
	lacks("docs/devel/index.html", "{{")
	has("docs/alpha/index.html", "<summary>Documents</summary>", `<li><a href="README.html">What it is</a></li>`,
		`<li><a href="docs/a.html">A page</a></li>`)
	lacks("docs/alpha/index.html", "old list")
	// A marked item is built and named in no list.
	read("docs/devel/docs/old.html")
	lacks("docs/devel/index.html", `old.html`)
	lacks("docs/devel/docs/start.html", `old.html`)

	// check refuses a landing page's link that leaves its channel.
	page := read("docs/devel/index.html")
	for _, link := range []string{
		"https://massimo.metaworx.ch/docs/alpha/docs/a.html",
		"/docs/alpha/docs/a.html",
		"../alpha/index.html",
		"https://github.com/metaworx/massimo/blob/maint/0.20/LICENSE",
		"https://github.com/metaworx/massimo/tree/main",
	} {
		file := filepath.Join(site, "docs", "devel", "index.html")
		writeTreeFile(t, file, []byte(page+`<a href="`+link+`">planted</a>`))
		out, err := exec.Command(python, "-B", "site/site.py", "check", "--out", site).CombinedOutput()
		if err == nil || !strings.Contains(string(out), link+": leads out of the channel devel") {
			t.Errorf("check passes %s: %v\n%s", link, err, out)
		}
		writeTreeFile(t, file, []byte(page))
	}
	// The root is the most stable channel's home, its links into that channel.
	has("index.html", "<title>Massimo</title>", `href="docs/alpha/docs/a.html"`)
}

// TestSiteCheckAnchor: the converter writes a link's anchor percent-encoded
// and a heading's id as it is, and check holds the one to the other.
func TestSiteCheckAnchor(t *testing.T) {
	t.Parallel()
	python, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs python3")
	}
	dir := t.TempDir()
	writeTreeFile(t, filepath.Join(dir, "a.html"), []byte(`<h2 id="über-größe">Über Größe</h2>`))
	check := func(anchor string) (string, error) {
		writeTreeFile(t, filepath.Join(dir, "b.html"), []byte(`<a href="a.html#`+anchor+`">a</a>`))
		out, err := exec.Command(python, "-B", "site/site.py", "check", "--out", dir).CombinedOutput()
		return string(out), err
	}
	if out, err := check("%C3%BCber-gr%C3%B6%C3%9Fe"); err != nil {
		t.Errorf("check refuses the anchor of a heading with an umlaut: %v\n%s", err, out)
	}
	if out, err := check("%C3%BCber-nichts"); err == nil || !strings.Contains(out, "no such id") {
		t.Errorf("check passes an anchor no heading has: %v\n%s", err, out)
	}
}
