#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Every relative link and anchor of the tracked documents resolves, every
image one names is there, and the committed screenshots are the screenshot
run's.

  links.py [--root DIR]   check the repository (exit 0 clean, 1 findings)
  links.py --self-test    check this script against a throwaway repository

Read: every tracked .md, and the site's pages packaging/site/*.html. In a
.md: [text](target) and <img>/<a> attributes and reference definitions,
outside fenced code, code spans and HTML comments. A target is a tracked
file or directory; a relative one starts at the file's directory, one with
a leading / at the root, and a fragment's (docs/fragments/,
GUIDELINES/project/_*.md), which is copied into documents at the root, at
the root too. An anchor on a .md or .html target is one of its ids, a
.md's by GitHub's rule, which the site's pages are built with (common.py).

Read too, of the ref main alone and resolved against this tree: GitHub's
.../massimo/blob/main/PATH and tree/main/PATH, its front page's anchors
.../massimo#ANCHOR (README.md), and the site's own
https://massimo.metaworx.ch/... pages and anchors. A site page's /x is
packaging/site/x, /fdroid/ is fdroid.html. The landing page's relative
docs/X.html is the document docs/X.md, built beside it. /docs/ and /apt/
are built by the site build and not looked for here (site.py check does
the documents).

A link to main (blob/main, tree/main, raw/main, or HEAD for main) is
refused in the landing page (packaging/site/index.html) and in
docs/fragments/, which a release's own pages show: ALLOWED lists the links
there today, until AP ReaderDocs, Block 14 maps them into the channel. An
entry no file holds any more is a finding. fdroid.html's are not refused:
build.sh makes that page from main's tree alone, not per channel.

Not read: other hosts' links, another ref of this repository's, a link in
a .yaml or in code, a link with a {{placeholder}}, an autolink or a bare
address, and an anchor on a file that is neither .md nor .html; a title in
parentheses, a label without a definition, a target with a space outside
<...>, a site page's href in single quotes or none, its srcset, and
packaging/app-host/, which is another host's site.
A tracked .md or site page that is not UTF-8 text is a finding.

Images: a target that ends in .png, .svg, .gif, .jpg, .jpeg or .webp is held
like any link, and so is one behind GitHub's raw address of main
(.../massimo/raw/main/PATH, raw.githubusercontent.com/metaworx/massimo/main/PATH).
The PNGs of docs/screenshots/ are those tools/ui-test/screenshots.py takes
(its SETS; of the source only the assignments HEADER, PAGES, WIDE and SETS
and the functions name and all_names are run, not the script): one it takes
that is not committed is a finding, and so is one committed that it does not
take, which its next run would delete; a set those cannot give is a finding.

Held too, where the tree has tools/install-test/blocks.py: every block of
commands of the Linux install pages is one that script classifies, and one
no scenario runs is unchanged (its classify(), with no Docker); --self-test
runs that script's self-test.
Skipped: GUIDELINES/shared/ (the guidelines' own), GUIDELINES/wip/ (plans,
which name what is to come), third_party/ and internal/server/ui/vendor/.
"""

import argparse
import ast
import html
import importlib.util
import os
import posixpath
import re
import sys
import tempfile
from urllib.parse import unquote

sys.dont_write_bytecode = True
import common  # noqa: E402

REPO = 'https://github.com/metaworx/massimo'
SITE = 'https://massimo.metaworx.ch'
LANDING = 'packaging/site/index.html'
MAIN_LINK = re.compile(r'https://github\.com/metaworx/massimo/(?:blob|tree|raw)/(?:main|HEAD)/[^\s"\'<>)\]]*')
ALLOWED = {
    LANDING: (
        REPO + '/blob/main/LICENSE',
    ),
}

IMAGE = re.compile(r'\.(png|svg|gif|jpe?g|webp)$', re.I)
RAW = re.compile(r'https://(?:github\.com/metaworx/massimo/raw|raw\.githubusercontent\.com/metaworx/massimo)/(?:refs/heads/)?(?:main|HEAD)/(.*)$')
SHOTS = 'tools/ui-test/screenshots.py'
SHOTS_DIR = 'docs/screenshots/'
BLOCKS = 'tools/install-test/blocks.py'
INLINE = re.compile(r'\]\(\s*(<[^<>\n]*>|[^()\s]*(?:\([^()\s]*\)[^()\s]*)*)(?:\s+(?:"[^"]*"|\'[^\']*\'))?\s*\)')
REFERENCE = re.compile(r'^\s{0,3}\[(?!\^)[^\]]+\]:\s*(<[^<>]*>|\S+)')
ATTR = re.compile(r'<[a-zA-Z][^<>]*?\s(?:href|src)="([^"]*)"')
HTML_ATTR = re.compile(r'(?<=\s)(?:href|src)="([^"]*)"')
IDS = re.compile(r'\sid="([^"]*)"')


def is_fragment(path):
    return path.startswith('docs/fragments/') or (
        path.startswith('GUIDELINES/project/') and posixpath.basename(path).startswith('_'))


def md_links(text):
    """(line, target) of every link of a markdown text."""
    lines = common.prose_lines(text)
    joined = '\n'.join(lines)
    # Code spans and comments may run over lines: blank them, keeping the
    # newlines, a paragraph at a time.
    def blank(m):
        return re.sub(r'[^\n]', ' ', m.group(0))

    joined = re.sub(r'<!--.*?-->', blank, joined, flags=re.S)
    joined = re.sub(r'(?<!`)(`+)(?!`)((?:(?!\n[ \t]*\n).)+?)(?<!`)\1(?!`)', blank, joined, flags=re.S)
    found = []
    for regex in (INLINE, ATTR):
        for m in regex.finditer(joined):
            found.append((joined.count('\n', 0, m.start(1)) + 1, m.group(1).strip('<>')))
    for n, line in enumerate(joined.split('\n'), 1):
        m = REFERENCE.match(line)
        if m:
            found.append((n, m.group(1).strip('<>')))
    return sorted(found)


def html_links(text):
    text = re.sub(r'<!--.*?-->', lambda m: re.sub(r'[^\n]', ' ', m.group(0)), text, flags=re.S)
    return [(text.count('\n', 0, m.start()) + 1, html.unescape(m.group(1)))
            for m in HTML_ATTR.finditer(text)]


class Tree:
    def __init__(self, root):
        self.root = root
        self.files = set(common.tracked(root))
        self.dirs = {''}
        for p in self.files:
            d = posixpath.dirname(p)
            while d and d not in self.dirs:
                self.dirs.add(d)
                d = posixpath.dirname(d)
        self._ids = {}

    def ids(self, path):
        if path not in self._ids:
            text = common.read(self.root, path) or ''
            if path.endswith('.md'):
                self._ids[path] = common.anchors(text)
            else:
                self._ids[path] = {html.unescape(i) for i in IDS.findall(text)}
        return self._ids[path]

    def resolve(self, path, anchor):
        """Why path#anchor, from the root, does not resolve, or None."""
        path = path.rstrip('/')
        if path == '.':
            path = ''
        if path not in self.files:
            if path not in self.dirs:
                return 'no such tracked file'
            # GitHub shows a directory's README under its listing.
            path = posixpath.join(path, 'README.md')
            if anchor and path not in self.files:
                return 'no such anchor'
        if not anchor or not path.endswith(('.md', '.html')):
            return None
        if anchor in self.ids(path):
            return None
        return 'no heading or id gives the anchor #%s in %s' % (anchor, path)


def site_page(path):
    """The tracked file behind a path of the built site, from its root; None
    where the site build makes it from something else."""
    path = path.lstrip('/')
    if path.startswith(('docs/', 'apt/')) or path in ('fdroid/repo', 'fdroid/rolling/repo'):
        return None
    if path in ('', 'index.html'):
        return LANDING
    if path in ('fdroid', 'fdroid/', 'fdroid/index.html'):
        return 'packaging/site/fdroid.html'
    if path.startswith('fdroid/') and path.count('/') == 1:
        path = path[len('fdroid/'):]
    return 'packaging/site/' + path


def check_link(tree, source, target):
    """Why the link target of the file source is broken, or None."""
    if '{{' in target or not target:
        return None
    link, _, anchor = target.partition('#')
    link = link.split('?', 1)[0]
    anchor = unquote(anchor)
    m = re.match(re.escape(REPO) + r'/(?:blob|tree)/main/(.*)$', link) or RAW.match(link)
    if m:
        return tree.resolve(unquote(m.group(1)), anchor)
    if link.rstrip('/') == REPO:
        return tree.resolve('README.md', anchor) if anchor else None
    site = source.startswith('packaging/site/')
    if link == SITE or link.startswith(SITE + '/'):
        page = site_page(link[len(SITE):])
        return tree.resolve(page, anchor) if page else None
    if re.match(r'^[a-z][a-z0-9+.-]*:', link) or link.startswith('//'):
        return None
    link = unquote(link)
    if not link:
        return tree.resolve(source, anchor)
    if site:
        if link.startswith('/'):
            page = site_page(link)
            return tree.resolve(page, anchor) if page else None
        # A document's page, relative: site.py builds it beside each
        # channel's home from that commit's .md.
        if source == LANDING and link.startswith('docs/') and link.endswith('.html'):
            return tree.resolve(link[:-len('.html')] + '.md', anchor)
        base = 'packaging/site'
    elif link.startswith('/'):
        base, link = '', link.lstrip('/')
    else:
        base = '' if is_fragment(source) else posixpath.dirname(source)
    path = posixpath.normpath(posixpath.join(base, link))
    if path == '..' or path.startswith('../'):
        return 'climbs above the repository'
    return tree.resolve(path, anchor)


def screenshot_set(text):
    """The names screenshots.py takes and the line its SETS stands on, from
    the assignments and the two functions that make them; None where the
    source has no such set."""
    wanted = {'HEADER', 'PAGES', 'WIDE', 'SETS', 'name', 'all_names'}
    body, line = [], 0
    for node in ast.parse(text).body:
        names = ([node.name] if isinstance(node, ast.FunctionDef) else
                 [t.id for t in node.targets if isinstance(t, ast.Name)] if isinstance(node, ast.Assign) else [])
        if wanted.intersection(names):
            body.append(node)
            if 'SETS' in names:
                line = node.lineno
    if not line:
        return None
    scope = {}
    exec(compile(ast.Module(body=body, type_ignores=[]), SHOTS, 'exec'), scope)
    return scope['all_names'](), line


def check_screenshots(tree):
    """The committed pictures against the set the screenshot run takes."""
    if SHOTS not in tree.files:
        return []
    try:
        got = screenshot_set(common.read(tree.root, SHOTS) or '')
    except Exception as err:  # what the source's lines raise is theirs
        return ['%s:1: the set of pictures cannot be read (%s: %s): SETS and the functions that name them may use only HEADER, PAGES, WIDE and each other; or say in tools/doccheck/links.py where the set now stands'
                % (SHOTS, type(err).__name__, err)]
    if got is None:
        return ['%s:1: no SETS of pictures; say in tools/doccheck/links.py where the set now stands' % SHOTS]
    names, line = got
    taken = {SHOTS_DIR + n for n in names}
    committed = {p for p in tree.files if p.startswith(SHOTS_DIR) and p.endswith('.png')}
    return (['%s:%d: the set takes %s, which is not committed: run `make ui-screenshots` and commit it' % (SHOTS, line, p)
             for p in sorted(taken - committed)]
            + ['%s:1: %s does not take this picture, and its next run deletes it: add it to SETS or remove the file'
               % (p, SHOTS) for p in sorted(committed - taken)])


def install_test():
    """The install test's blocks.py, which stands beside this script's
    directory."""
    path = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'install-test', 'blocks.py')
    spec = importlib.util.spec_from_file_location('install_blocks', path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def check(root):
    tree = Tree(root)
    findings, used = [], set()
    for source in sorted(tree.files):
        if common.skipped(source):
            continue
        page = source.startswith('packaging/site/') and source.endswith('.html')
        if not (source.endswith('.md') or page):
            continue
        text = common.read(root, source)
        if text is None:
            findings.append('%s:1: cannot be read as UTF-8 text, so its links are not checked' % source)
            continue
        links = html_links(text) if page else md_links(text)
        for line, target in links:
            why = check_link(tree, source, target)
            if why:
                fix = ''
                if IMAGE.search(target.split('#')[0].split('?')[0]):
                    fix = ': commit the picture or correct the name; `make ui-screenshots` takes those of docs/screenshots/'
                findings.append('%s:%d: %s: %s%s' % (source, line, target, why, fix))
        if source == LANDING or source.startswith('docs/fragments/'):
            for n, raw in enumerate(text.split('\n'), 1):
                for url in MAIN_LINK.findall(raw):
                    if url in ALLOWED.get(source, ()):
                        used.add((source, url))
                    else:
                        findings.append('%s:%d: %s: a link to main, which a release\'s page would show' % (source, n, url))
    findings += check_screenshots(tree)
    if BLOCKS in tree.files:
        findings += install_test().classify(root)[1]
    for source, urls in ALLOWED.items():
        for url in urls:
            if source in tree.files and (source, url) not in used:
                findings.append('%s:1: %s: allowed in tools/doccheck/links.py and no longer there; take it out' % (source, url))
    return findings


def self_test():
    ok = REPO + '/blob/main/LICENSE'
    good = {
        'README.md': '# Top\n\n## A `b_c`, and (d)!\n\n## Twice\n\n## Twice\n\n'
                     '[a](docs/x.md#one-two) [b](#a-b_c-and-d) [c](#twice-1) [d](docs/) [e](/docs/x.md)\n'
                     '`[not](nowhere.md)`\n\n```\n[not](nowhere.md)\n```\n<!-- [not](nowhere.md) -->\n'
                     '[ref]: docs/x.md\n',
        'docs/x.md': '# X\n\nOne two\n-------\n\n[up](../README.md#top) [self](#one-two)\n'
                     '[gh](%s/blob/main/docs/x.md#x) [front](%s#top)\n' % (REPO, REPO),
        'docs/fragments/_f.md': '[r](README.md)\n',
        'LICENSE': 'x\n',
        LANDING: '<h2 id="s">S</h2><a href="#s">s</a> <a href="/site.css">c</a> <a href="/docs/x">d</a>\n'
                 '<a href="docs/x.html#one-two">p</a>\n'
                 + ''.join('<a href="%s">l</a>\n' % u for u in ALLOWED[LANDING]),
        'packaging/site/site.css': 'x\n',
        'docs/screenshots/rooms-1100-light-en.png': 'x\n',
        SHOTS: 'HEADER = "@header"\nPAGES = {"rooms": None}\nWIDE = list(PAGES)\n'
               'SETS = [(1100, "light", "en", WIDE)]\n\n\n'
               'def name(page, width, theme, lang):\n    return f"{page}-{width}-{theme}-{lang}.png"\n\n\n'
               'def all_names():\n    return [name(p, w, t, g) for w, t, g, ps in SETS for p in ps]\n',
    }
    assert ok in ALLOWED[LANDING]
    broken = [
        ('README.md', '[x](nowhere.md)', 'no such tracked file'),
        ('README.md', '[x](docs/x.md#nowhere)', 'no heading or id'),
        ('README.md', '<img src="docs/none.png">', 'no such tracked file'),
        ('docs/x.md', '[x](#nowhere)', 'no heading or id'),
        ('docs/x.md', '[x](%s/blob/main/docs/none.md)' % REPO, 'no such tracked file'),
        ('docs/x.md', '[x](%s#nowhere)' % REPO, 'no heading or id'),
        (LANDING, '<a href="%s/#nowhere">x</a>' % SITE, 'no heading or id'),
        (LANDING, '<a href="%s/blob/main/docs/x.md">x</a>' % REPO, 'link to main'),
        (LANDING, '<a href="docs/nowhere.html">x</a>', 'no such tracked file'),
        (LANDING, '<a href="docs/x.html#nowhere">x</a>', 'no heading or id'),
        ('docs/fragments/_f.md', '[x](%s/blob/main/docs/x.md)' % REPO, 'link to main'),
        ('docs/fragments/_f.md', '[x](%s/tree/main/docs)' % REPO, 'link to main'),
        ('docs/fragments/_f.md', '[x](%s/raw/HEAD/LICENSE)' % REPO, 'link to main'),
        ('README.md', '![x](docs/screenshots/none.png)', 'commit the picture'),
        ('README.md', '[x](%s/raw/main/docs/none.svg)' % REPO, 'commit the picture'),
        ('docs/x.md', '<img src="https://raw.githubusercontent.com/metaworx/massimo/main/docs/none.gif">', 'commit the picture'),
        ('README.md', '```x``` is code\n[x](nowhere.md)', 'no such tracked file'),
        ('README.md', '```\n<a id="in-code"></a>\n```\n[x](#in-code)', 'no heading or id'),
    ]
    with common.decoy(), tempfile.TemporaryDirectory() as d:
        common.fixture(d, good)
        found = check(d)
        assert not found, found
        # An untracked file changes nothing.
        with open(os.path.join(d, 'new.md'), 'w') as f:
            f.write('[x](nowhere.md)\n')
        assert not check(d)
        for path, plant, why in broken:
            full = os.path.join(d, path)
            with open(full, 'w', encoding='utf-8') as f:
                f.write(good[path] + plant + '\n')
            found = check(d)
            # The fault stands on the last line planted.
            at = '%s:%d:' % (path, good[path].count('\n') + plant.count('\n') + 1)
            assert len(found) == 1 and why in found[0] and found[0].startswith(at), (plant, found)
            with open(full, 'w', encoding='utf-8') as f:
                f.write(good[path])
        with open(os.path.join(d, LANDING), 'w', encoding='utf-8') as f:
            f.write(good[LANDING].replace('<a href="%s">l</a>\n' % ok, ''))
        found = check(d)
        assert len(found) == 1 and 'take it out' in found[0], found
        with open(os.path.join(d, LANDING), 'w', encoding='utf-8') as f:
            f.write(good[LANDING])
        shot = 'docs/screenshots/rooms-1100-light-en.png'
        common.git(['-C', d, 'mv', shot, 'docs/screenshots/other.png'], check=True)
        found = check(d)
        assert any(f.startswith('%s:4: the set takes %s' % (SHOTS, shot)) for f in found), found
        assert any(f.startswith('docs/screenshots/other.png:1: ') and 'remove the file' in f for f in found), found
        common.git(['-C', d, 'mv', 'docs/screenshots/other.png', shot], check=True)
        with open(os.path.join(d, SHOTS), 'w', encoding='utf-8') as f:
            f.write(good[SHOTS].replace('"en", WIDE)', '"en", WIDE + EXTRA)'))
        found = check(d)
        assert len(found) == 1 and found[0].startswith(SHOTS + ':1: ') and 'NameError' in found[0], found
        with open(os.path.join(d, SHOTS), 'w', encoding='utf-8') as f:
            f.write(good[SHOTS])
        with open(os.path.join(d, 'docs/x.md'), 'wb') as f:
            f.write(b'[x](nowhere.md) \xe9\n')
        found = check(d)
        assert any(f.startswith('docs/x.md:1: cannot be read') for f in found), found
    print('links.py: self-test passed (%d planted faults)' % (len(broken) + 5))
    return install_test().self_test()


def main():
    p = argparse.ArgumentParser(prog='links.py', description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--root', default='.')
    p.add_argument('--self-test', action='store_true')
    a = p.parse_args()
    if a.self_test:
        return self_test()
    findings = check(common.git_root(a.root))
    for f in findings:
        print(f)
    return 1 if findings else 0


if __name__ == '__main__':
    sys.exit(main())
