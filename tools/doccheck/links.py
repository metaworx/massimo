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
the root too. An anchor on a .html target is one of its ids. An anchor on
a .md target is a heading's, as the site's own converter reads the document
(common.py; it needs the guidelines' submodule and Python 3.10, and exits 2
without): the site shows a document's raw HTML as text, so an id or name in
one is no target, though GitHub would follow it.

Read too, of the ref main alone and resolved against this tree: GitHub's
.../massimo/blob/main/PATH and tree/main/PATH, its front page's anchors
.../massimo#ANCHOR (README.md), with {{REF}} for main the same (the
landing page's, which the site build fills in), and the site's own
https://massimo.metaworx.ch/... pages and anchors. A site page's /x is
packaging/site/x, /fdroid/ is fdroid.html. The landing page's relative
docs/X.html is the document docs/X.md, built beside it, and any other of
its relative docs/... paths, a screenshot, is that file from the root, which
the site build copies beside it. /docs/ and /apt/
are built by the site build and not looked for here (site.py check does
the documents).

A link out of the channel is refused in the landing page
(packaging/site/index.html) and in docs/fragments/, which a release's own
pages show: blob, tree or raw of main, HEAD, a maint/ or a release/ branch
on GitHub, and /docs/<channel>/ of the site, root-relative or absolute.
site.py gives such a page the channel's own for a relative link and for
{{REF}}. fdroid.html's are not refused: build.sh makes that page from
main's tree alone, not per channel.

A "(since x.y)" above the release line of packaging/line, in a tracked .md or
site page outside code and comments, is a finding: a document marks what it
has, not what a later line brings.

Not read: other hosts' links, another ref of this repository's, a link in
a .yaml or in code, a link with another {{placeholder}}, an autolink or a bare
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
# A link that leaves the channel a page is of: a branch of this repository
# on GitHub ({{REF}} and a version tag are the page's own), or a channel's
# documents on the site, which a relative link reaches in its own channel.
END = r'(?=[/\s"\'<>)\]#?.,;]|$)'
OTHER_CHANNEL = re.compile(
    r'(?:https://github\.com/metaworx/massimo/(?:blob|tree|raw)/(?:main|HEAD|maint/|release/)'
    r'|(?<![\w./}])(?:https://massimo\.metaworx\.ch)?/docs/(?:stable|beta|rc|alpha|nightly|devel|main)' + END + r')'
    r'[^\s"\'<>)\]]*')
REF = '{{REF}}'
LINE = 'packaging/line'
SINCE = re.compile(r'\(since\s+v?(\d+)\.(\d+)(?:\.\d+)?(?=[\s,;:)])[^()]*\)', re.I)

IMAGE = re.compile(r'\.(png|svg|gif|jpe?g|webp)$', re.I)
RAW = re.compile(r'https://(?:github\.com/metaworx/massimo/raw|raw\.githubusercontent\.com/metaworx/massimo)/(?:refs/heads/)?(?:main|HEAD)/(.*)$')
SHOTS = 'tools/ui-test/screenshots.py'
SHOTS_DIR = 'docs/screenshots/'
BLOCKS = 'tools/install-test/blocks.py'
INLINE = re.compile(r'\]\(\s*(<[^<>\n]*>|[^()\s]*(?:\([^()\s]*\)[^()\s]*)*)(?:\s+(?:"[^"]*"|\'[^\']*\'))?\s*\)')
REFERENCE = re.compile(r'^\s{0,3}\[(?!\^)[^\]]+\]:\s*(<[^<>]*>|\S+)')
ATTR = re.compile(r'<[a-zA-Z][^<>]*?\s(?:href|src|srcset)="([^"]*)"')
HTML_ATTR = re.compile(r'(?<=\s)(?:href|src|srcset)="([^"]*)"')
IDS = re.compile(r'\sid="([^"]*)"')
# An id or name in a markdown file's raw HTML, which the site's page lacks.
RAW_ID = re.compile(r'<[a-zA-Z][^<>]*?\s(?:id|name)=["\']([^"\']*)["\']')


def is_fragment(path):
    return path.startswith('docs/fragments/') or (
        path.startswith('GUIDELINES/project/') and posixpath.basename(path).startswith('_'))


def blank(m):
    return re.sub(r'[^\n]', ' ', m.group(0))


def without_code(text):
    """A markdown text with its code and comments blanked, line for line."""
    joined = '\n'.join(common.prose_lines(text))
    # Code spans and comments may run over lines: blank them, keeping the
    # newlines, a paragraph at a time.
    joined = re.sub(r'<!--.*?-->', blank, joined, flags=re.S)
    return re.sub(r'(?<!`)(`+)(?!`)((?:(?!\n[ \t]*\n).)+?)(?<!`)\1(?!`)', blank, joined, flags=re.S)


def md_links(text):
    """(line, target) of every link of a markdown text."""
    joined = without_code(text)
    found = []
    for regex in (INLINE, ATTR):
        for m in regex.finditer(joined):
            found.append((joined.count('\n', 0, m.start(1)) + 1, m.group(1).strip('<>')))
    for n, line in enumerate(joined.split('\n'), 1):
        m = REFERENCE.match(line)
        if m:
            found.append((n, m.group(1).strip('<>')))
    return sorted(found)


def since_above(text, page, line):
    """(line, mark) of every "(since x.y)" above the release line."""
    if page:
        text = re.sub(r'<!--.*?-->|<(pre|code)\b.*?</\1>', blank, text, flags=re.S)
    else:
        text = without_code(text)
    return [(text.count('\n', 0, m.start()) + 1, ' '.join(m.group(0).split()))
            for m in SINCE.finditer(text) if (int(m.group(1)), int(m.group(2))) > line]


def html_links(text):
    text = re.sub(r'<!--.*?-->', blank, text, flags=re.S)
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
        if path.endswith('.html'):
            return 'no heading or id gives the anchor #%s in %s' % (anchor, path)
        if anchor in RAW_ID.findall(without_code(common.read(self.root, path) or '')):
            return ('#%s is an id in raw HTML of %s, which is no link target here (the site shows raw HTML as text): '
                    'link a heading' % (anchor, path))
        return 'no heading gives the anchor #%s in %s' % (anchor, path)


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
    if '{{' in target.replace(REF, '') or not target:
        return None
    link, _, anchor = target.partition('#')
    link = link.split('?', 1)[0]
    anchor = unquote(anchor)
    m = re.match(re.escape(REPO) + r'/(?:blob|tree)/(?:main|\{\{REF\}\})/(.*)$', link) or RAW.match(link)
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
        if source == LANDING and link.startswith('docs/'):
            if link.endswith('.html'):
                return tree.resolve(link[:-len('.html')] + '.md', anchor)
            base = ''
        else:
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
    findings = []
    number = (common.read(root, LINE) or '').strip() if LINE in tree.files else ''
    release = tuple(int(n) for n in number.split('.')) if re.match(r'^\d+\.\d+$', number) else None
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
                for url in OTHER_CHANNEL.findall(raw):
                    findings.append('%s:%d: %s: a link out of the channel, which a release\'s page would show'
                                    % (source, n, url))
        if release:
            for n, mark in since_above(text, page, release):
                findings.append('%s:%d: %s: above this line, %s (%s)' % (source, n, mark, number, LINE))
        elif since_above(text, page, (0, 0)):
            findings.append('%s:1: a "(since x.y)" and no release line in %s to hold it to' % (source, LINE))
    findings += check_screenshots(tree)
    if BLOCKS in tree.files:
        findings += install_test().classify(root)[1]
    return findings


def self_test():
    good = {
        'README.md': '# Top\n\n## A `b_c`, and (d)!\n\n## Twice\n\n## Twice\n\n'
                     '[a](docs/x.md#one-two) [b](#a-b_c-and-d) [c](#twice-1) [d](docs/) [e](/docs/x.md)\n'
                     '`[not](nowhere.md)`\n\n```\n[not](nowhere.md)\n```\n<!-- [not](nowhere.md) -->\n'
                     '[ref]: docs/x.md\n',
        'docs/x.md': '# X\n\nOne two\n-------\n\n[up](../README.md#top) [self](#one-two)\n'
                     '[gh](%s/blob/main/docs/x.md#x) [front](%s#top)\n' % (REPO, REPO),
        'docs/fragments/_f.md': '[r](README.md)\n',
        'LICENSE': 'x\n',
        LINE: '0.21\n',
        'docs/since.md': '# S\n\nOld (since 0.9), this line\'s (since 0.21) and `(since 9.9)`.\n',
        'docs/p.png': 'x\n',
        # Headings as the site's converter reads them, where a reading by line does not.
        'docs/comment.md': '# C\n\n<!--\n```\nx\n``` -->\n\n## Later\n',
        'docs/forms.md': '# F\n\n- ## Listed\n\nOne\nTwo\n===\n\n'
                         '\t## In tab\n\n```\ncode\n```sh\n## In fence\n```\n',
        'docs/forms-good.md': '# G\n\n[a](forms.md#onetwo) [b](forms.md#listed) [c](comment.md#later)\n',
        'docs/raw.md': '# R\n\n<a id="a-id"></a>\n<a name="a-name"></a>\n'
                       '<details id="d-id"></details>\n<h3 id="h-id">H</h3>\n\n'
                       '<!--\n## Kept\n-->\n\n## Kept\n',
        'docs/kept.md': '# K\n\n[k](raw.md#kept) [r](raw.md#r) <a id="own"></a>\n',
        LANDING: '<h2 id="s">S</h2><a href="#s">s</a> <a href="/site.css">c</a> <a href="/docs/x">d</a>\n'
                 '<a href="docs/x.html#one-two">p</a>\n'
                 '<source srcset="docs/p.png"><img src="docs/p.png">\n'
                 '<a href="%s/blob/{{REF}}/LICENSE">l</a>\n' % REPO,
        'packaging/site/site.css': 'x\n',
        'docs/screenshots/rooms-1100-light-en.png': 'x\n',
        SHOTS: 'HEADER = "@header"\nPAGES = {"rooms": None}\nWIDE = list(PAGES)\n'
               'SETS = [(1100, "light", "en", WIDE)]\n\n\n'
               'def name(page, width, theme, lang):\n    return f"{page}-{width}-{theme}-{lang}.png"\n\n\n'
               'def all_names():\n    return [name(p, w, t, g) for w, t, g, ps in SETS for p in ps]\n',
    }
    broken = [
        ('README.md', '[x](nowhere.md)', 'no such tracked file'),
        ('README.md', '[x](docs/x.md#nowhere)', 'no heading'),
        ('README.md', '<img src="docs/none.png">', 'no such tracked file'),
        ('docs/x.md', '[x](#nowhere)', 'no heading'),
        ('docs/x.md', '[x](%s/blob/main/docs/none.md)' % REPO, 'no such tracked file'),
        ('docs/x.md', '[x](%s#nowhere)' % REPO, 'no heading'),
        (LANDING, '<a href="%s/#nowhere">x</a>' % SITE, 'no heading'),
        (LANDING, '<a href="%s/blob/main/docs/x.md">x</a>' % REPO, 'out of the channel'),
        (LANDING, '<a href="docs/nowhere.html">x</a>', 'no such tracked file'),
        (LANDING, '<a href="docs/x.html#nowhere">x</a>', 'no heading'),
        (LANDING, '<img src="docs/none.png">', 'no such tracked file'),
        (LANDING, '<source srcset="docs/none.png">', 'no such tracked file'),
        (LANDING, '<a href="%s/blob/{{REF}}/NONE">x</a>' % REPO, 'no such tracked file'),
        (LANDING, '<a href="%s/docs/main/docs/start.html">x</a>' % SITE, 'out of the channel'),
        (LANDING, '<a href="/docs/main/docs/start.html">x</a>', 'out of the channel'),
        (LANDING, '<a href="%s/blob/maint/0.20/LICENSE">x</a>' % REPO, 'out of the channel'),
        (LANDING, '<a href="%s/tree/main">x</a>' % REPO, 'out of the channel'),
        ('docs/fragments/_f.md', '[x](%s/docs/main/docs/start.html)' % SITE, 'out of the channel'),
        ('docs/fragments/_f.md', '[x](%s/blob/release/alpha/LICENSE)' % REPO, 'out of the channel'),
        ('docs/fragments/_f.md', '[x](%s/tree/main)' % REPO, 'out of the channel'),
        (LANDING, '<p>(since 0.22)</p>', 'above this line'),
        ('docs/since.md', 'New (since 1.0).', 'above this line'),
        ('README.md', 'New (since\nv0.22.1).', 'above this line'),
        ('README.md', 'New (Since 0.22).', 'above this line'),
        ('README.md', 'New (since 0.22, alpha).', 'above this line'),
        ('docs/fragments/_f.md', '[x](%s/blob/main/docs/x.md)' % REPO, 'out of the channel'),
        ('docs/fragments/_f.md', '[x](%s/tree/main/docs)' % REPO, 'out of the channel'),
        ('docs/fragments/_f.md', '[x](%s/raw/HEAD/LICENSE)' % REPO, 'out of the channel'),
        ('README.md', '![x](docs/screenshots/none.png)', 'commit the picture'),
        ('README.md', '[x](%s/raw/main/docs/none.svg)' % REPO, 'commit the picture'),
        ('docs/x.md', '<img src="https://raw.githubusercontent.com/metaworx/massimo/main/docs/none.gif">', 'commit the picture'),
        ('README.md', '```x``` is code\n[x](nowhere.md)', 'no such tracked file'),
        ('README.md', '```\n<a id="in-code"></a>\n```\n[x](#in-code)', 'no heading'),
        ('README.md', '[x](docs/raw.md#a-id)', 'link a heading'),
        ('README.md', '[x](docs/raw.md#a-name)', 'link a heading'),
        ('README.md', '[x](docs/raw.md#d-id)', 'link a heading'),
        ('README.md', '[x](docs/raw.md#h-id)', 'link a heading'),
        ('docs/kept.md', '[x](#own)', 'link a heading'),
        (LANDING, '<a href="docs/raw.html#a-id">x</a>', 'link a heading'),
        ('README.md', '[x](docs/raw.md#kept-1)', 'no heading'),
        ('README.md', '[x](docs/forms.md#in-fence)', 'no heading'),
        ('README.md', '[x](docs/forms.md#in-tab)', 'no heading'),
        ('README.md', '[x](docs/forms.md#two)', 'no heading'),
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
            # The fault stands on the last line planted, a mark on its first.
            last = 0 if plant.startswith('New (since\n') else plant.count('\n')
            at = '%s:%d:' % (path, good[path].count('\n') + last + 1)
            assert len(found) == 1 and why in found[0] and found[0].startswith(at), (plant, found)
            with open(full, 'w', encoding='utf-8') as f:
                f.write(good[path])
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
    print('links.py: self-test passed (%d planted faults)' % (len(broken) + 4))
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
