#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The site's documentation pages, for packaging/site/build.sh.

  site.py docs  --tree DIR --out DIR --channel NAME --commit SHA --version V
                --pin SHA --repo OWNER/NAME --md-html PATH [--suites LIST] [--strict] [--fdroid]
  site.py index --out DIR
  site.py check --out DIR [--no-docs]

docs: the documents docs/fragments/_documents.md lists, in the tree of one
channel's commit (DIR, as git archive wrote it), each converted by md_html.py
and put in doc.html.in at the same path under OUT/docs/<channel>/, .md
become .html. Each page has a header, a sidebar of the documents by the
list's groups (one group where the list has none) and, from its headings,
"on this page"; the suite in a page's generated block of
docs/fragments/_apt-sources.md is the channel's own, and a line holding
<!-- site: suites --> alone becomes the sentence that names the suites (LIST),
or nothing where there are none. That channel's index.html is its landing page: the home of
the same commit's packaging/site/index.html, the suites (LIST) in place of
its placeholder, the channel's own suite in its apt sources (the rolling
key's file in Signed-By for devel and nightly), its block between
BEGIN FDROID and END FDROID, the link to the page /fdroid/, kept with
--fdroid, where the site has that page, and else left out, then the documents
by title; its title and description are that file's. A link of it to main on
GitHub, or with {{REF}} in place of the branch, goes to the channel's own page
or commit, its relative link to a listed .md file to that file's page, and a
link of any page to an anchor of the site's root goes to that anchor on the
channel's landing page. And
docs/images/ and docs/screenshots/ are copied as they are. A link to any
other file of the repository goes to GitHub at that commit; one to a file
the commit does not have fails. --strict fails where a document under
docs/ is neither in the list nor in UNLISTED, the documents left unlisted
on purpose; without it, that is a warning.

index: OUT/docs/channels.json from the channels docs wrote,
OUT/docs/index.html, which sends a reader to the most stable of them, and
OUT/index.html, the site's root: that channel's landing page, its relative
links and images pointing into docs/<channel>/.

check: every relative or root-relative link and image of every page under
OUT resolves to a file written, and an anchor on a page to an id on it.
A channel's landing page, the root included, links neither a branch on
GitHub nor another channel's documents.
--no-docs is for a site that build.sh built with its --no-docs, as the
shell tests do, never one to deploy: it has no OUT/docs, so a relative link
into docs/, the home's to its documents, is counted and not checked. Every
other link is checked as before. A site that has OUT/docs refuses it.

Exit 0 done, 1 a finding, 2 a usage error.
"""

import argparse
import html
import json
import os
import re
import shutil
import subprocess
import sys
from urllib.parse import unquote

HERE = os.path.dirname(os.path.abspath(__file__))
LIST = 'docs/fragments/_documents.md'
# The documents under docs/ left out of the list on purpose: the test plans
# and the reports of their runs and of measurements, which stay in the
# repository alone.
UNLISTED = (
    'docs/testing-windows.md',
    'docs/testing-writes.md',
    'docs/reports/stream-of-all-cubes-2026-12-25.md',
    'docs/reports/windows-test-2026-11-05.md',
    'docs/reports/write-test-2026-11-05.md',
)
# Most stable first: /docs/ sends a reader to the first one built.
ORDER = ['stable', 'beta', 'alpha', 'nightly', 'devel', 'main']
GUIDELINES = 'https://gitlab.com/metaworx/open-source/mwx-guidelines/-/blob/%s/'
LINK = re.compile(r'\]\(([^)\s#]+)(?:#[^)\s]*)?\)')
FENCE = re.compile(r'^\s{0,3}(`{3,}|~{3,})')


def listed(text):
    """The repository paths the list links, in order, each once."""
    seen = []
    for path in LINK.findall(text):
        if '://' not in path and path not in seen:
            seen.append(path)
    return seen


def without_comments(text):
    """The markdown without its HTML comments outside code: the generated
    blocks' markers and banners, which md_html.py would show as text."""
    out, fence, comment = [], None, False
    for line in text.splitlines(keepends=True):
        if comment:
            comment = '-->' not in line
            continue
        m = FENCE.match(line)
        if m:
            mark = m.group(1)
            if fence is None:
                fence = mark[0]
            elif mark[0] == fence:
                fence = None
        elif fence is None and line.lstrip().startswith('<!--'):
            comment = '-->' not in line
            continue
        out.append(line)
    return ''.join(out)


def dead_links(text, source, tree):
    """The relative links of a document, outside code, whose file is not in
    the tree: on the site they would lead to a 404 at GitHub."""
    dead, fence = [], None
    here = os.path.dirname(source)
    for n, line in enumerate(text.splitlines(), 1):
        m = FENCE.match(line)
        if m:
            mark = m.group(1)[0]
            fence = mark if fence is None else (None if mark == fence else fence)
            continue
        if fence is not None:
            continue
        for path in LINK.findall(re.sub(r'`[^`]*`', '', line)):
            if re.match(r'^[a-z][a-z0-9+.-]*:', path):
                continue
            path = path.split('?', 1)[0]
            rel = path.lstrip('/') if path.startswith('/') else os.path.normpath(os.path.join(here, path))
            if rel.startswith('..') or not os.path.exists(os.path.join(tree, rel)):
                dead.append('%s:%d: %s' % (source, n, path))
    return dead


def title_of(text, fallback):
    for line in text.splitlines():
        if line.startswith('# '):
            return re.sub(r'[`*_]', '', line[2:]).strip()
    return fallback


SECTION = re.compile(r'<(header|main|footer)>(.*?)</\1>', re.S)
SITE_ANCHOR = 'href="https://massimo.metaworx.ch/#'
# The update channels with an apt suite of their own (internal/update's
# Flavours), and the rolling ones, whose suites the rolling key signs.
SUITES = ('devel', 'nightly', 'alpha', 'beta', 'rc', 'stable')
ROLLING = ('devel', 'nightly')
KEYRING = '/usr/share/keyrings/massimo-archive-keyring.gpg'
ROLLING_KEYRING = '/usr/share/keyrings/massimo-rolling-archive-keyring.gpg'


FDROID_BLOCK = re.compile(r'<!-- BEGIN FDROID.*?<!-- END FDROID[^>]*-->\n?', re.S)


# The mark in a document for the published suites: a comment on a line of its
# own, which GitHub does not show.
SUITES_MARK = re.compile(r'^<!-- site: suites -->$', re.M)


def published(suites):
    """The sentence that names the apt repository's suites, "" where the
    build has none."""
    return '' if suites in ('', 'none') else 'One suite per update channel: %s.' % suites


APT_BLOCK = re.compile(r'<!-- BEGIN GENERATED PARTIAL docs/fragments/_apt-sources\.md.*?'
                       r'<!-- END GENERATED PARTIAL docs/fragments/_apt-sources\.md[^>]*-->', re.S)


def own_suite(text, channel):
    """The apt sources in text with the channel's own suite, and for a
    rolling channel the rolling key's file (D39-A); a channel without a
    suite of its own (main) keeps them as they are."""
    if channel not in SUITES:
        return text
    text = re.sub(r'^Suites: [a-z0-9]+$', 'Suites: ' + channel, text, count=1, flags=re.M)
    if channel in ROLLING:
        text = text.replace('Signed-By: ' + KEYRING, 'Signed-By: ' + ROLLING_KEYRING, 1)
    return text


def home_of(tree, suites, channel='', fdroid=False):
    """The home of a build's packaging/site/index.html: the inside of its
    header, main and footer, the suites filled in, the channel's own suite
    in the apt sources (D39-A), the site's own anchors on the page itself,
    and its own list of documents dropped (the page lists them after it);
    None where the build has no home. A channel without a suite of its
    own (main) keeps the sources as they are. The block of the link to the
    page /fdroid/ stays where the site has that page (fdroid), else it goes."""
    try:
        with open(os.path.join(tree, 'packaging/site/index.html'), encoding='utf-8') as f:
            text = f.read()
    except FileNotFoundError:
        return None
    if not fdroid:
        text = FDROID_BLOCK.sub('', text)
    parts = {name: body for name, body in SECTION.findall(text)}
    if 'main' not in parts:
        return None
    main = re.sub(r'<h2>Documentation</h2>.*?(?=<h2|\Z)', '', parts['main'], flags=re.S)
    home = {'header': parts.get('header', ''), 'main': main, 'footer': parts.get('footer', '')}
    for k in home:
        home[k] = home[k].replace('{{SUITES}}', html.escape(suites)).replace(SITE_ANCHOR, 'href="#')
    home['main'] = own_suite(home['main'], channel)
    m = re.search(r'<title>(.*?)</title>', text, re.S)
    home['title'] = m.group(1).strip() if m else 'Massimo'
    m = re.search(r'<meta name="description" content="([^"]*)">', text)
    home['description'] = m.group(1) if m else ''
    return home


def groups_of(lst):
    """The list's groups, [(name, [paths])], in order, each path once: the
    links under each "## " heading, and those above the first one (a list
    without groups) under "Documents"."""
    groups, seen, name = [], not_listed(lst), 'Documents'
    for line in without_comments(lst).splitlines():
        if line.startswith('## '):
            name = line[3:].strip()
            continue
        for path in LINK.findall(line):
            if '://' in path or path in seen:
                continue
            seen.add(path)
            if not groups or groups[-1][0] != name:
                groups.append((name, []))
            groups[-1][1].append(path)
    return groups


def short_title(text, path, lst):
    """A document's title as the lists name it. Where the title is the
    project's name alone, which tells no document from another, it is what
    the list says of it, up to the first colon, comma or semicolon."""
    title = re.sub(r'\s*\(v\d+\.\d+\.\d+\)$', '', title_of(text, path))
    if title != 'Massimo':
        return title
    m = re.search(r'\]\(%s\):\s*([^:,;(]+)' % re.escape(path), lst)
    words = ' '.join(m.group(1).split()) if m else ''
    return words[0].upper() + words[1:] if words else path


# The mark of a list item whose document is built and not named in the
# site's lists: a comment on a line of its own, which GitHub does not show.
NOT_LISTED = '<!-- site: not listed -->'


def not_listed(lst):
    """The paths of the list items that carry the mark."""
    out, item = set(), []
    for line in lst.splitlines():
        if line.startswith(('- ', '#')) or not line.strip():
            item = []
        if line.strip() == NOT_LISTED:
            out.update(item)
        item += LINK.findall(line)
    return out


def with_ids(body):
    """body with an id on each heading of the second and third level that
    has none, made from its words, so that "on this page" can name it."""
    taken = set(IDS.findall(body))

    def add(m):
        level, attrs, text = m.group(1), m.group(2), m.group(3)
        if re.search(r'\sid="', attrs):
            return m.group(0)
        words = html.unescape(re.sub(r'<[^>]*>', '', text)).lower()
        base = re.sub(r'[^\w]+', '-', words).strip('-') or 'section'
        ident, n = base, 0
        while ident in taken:
            n += 1
            ident = '%s-%d' % (base, n)
        taken.add(ident)
        return '<h%s id="%s"%s>%s</h%s>' % (level, ident, attrs, text, level)

    return re.sub(r'<h([23])\b([^>]*)>(.*?)</h\1>', add, body, flags=re.S)


def sidebar(groups, titles, here, depth, blob):
    """The documents by group, a <details> per group, open where it holds
    the page "here"; a file that is no page is linked at GitHub."""
    open_group = next((n for n, paths in groups if here in paths), groups[0][0] if groups else '')
    out = ['<nav class="sidebar" id="documents" aria-label="Documents">']
    for name, paths in groups:
        out.append('<details%s>\n<summary>%s</summary>\n<ul>' % (' open' if name == open_group else '',
                                                               html.escape(name)))
        for p in paths:
            link = '../' * depth + p[:-3] + '.html' if p.endswith('.md') else blob + p
            current = ' aria-current="page"' if p == here else ''
            out.append('<li><a href="%s"%s>%s</a></li>' % (html.escape(link), current, html.escape(titles[p])))
        out.append('</ul>\n</details>')
    out.append('</nav>')
    return '\n'.join(out)


HEADING = re.compile(r'<h([2-4]) id="([^"]*)">(.*?)</h\1>', re.S)
# The most entries "on this page" takes before a deeper level is left out.
MOST = 60


def on_this_page(body):
    """The list of the page's headings: the second level, and each deeper
    one while the list stays within MOST entries; nothing for a page with
    fewer than two."""
    found = [(int(level), ident, html.unescape(re.sub(r'<[^>]*>', '', text)).strip())
             for level, ident, text in HEADING.findall(body)]
    deepest = 2
    while deepest < 4 and len([1 for f in found if f[0] <= deepest + 1]) <= MOST:
        deepest += 1
    found = [f for f in found if f[0] <= deepest]
    if len(found) < 2:
        return ''
    top = min(f[0] for f in found)
    items = ['<li class="level-%d"><a href="#%s">%s</a></li>' % (level - top + 1, ident, html.escape(text))
             for level, ident, text in found]
    return ('<nav class="toc" aria-label="On this page">\n<details%s>\n<summary>On this page</summary>\n<ul>\n%s\n'
            '</ul>\n</details>\n</nav>\n' % (' open' if len(found) <= 8 else '', '\n'.join(items)))


def after_title(body, block):
    """body with block behind its first heading of the first level and the
    paragraph right after it."""
    m = re.search(r'</h1>\s*(<p>.*?</p>\s*)?', body, re.S)
    if m is None:
        return block + body
    return body[:m.end()] + block + body[m.end():]


def anchors_to_home(page, ids, home_link):
    """page with its links to an anchor of the site's root on the channel's
    own landing page (home_link, '' on that page), where it has the id."""
    def into(m):
        return 'href="%s#%s"' % (home_link, m.group(1)) if m.group(1) in ids else m.group(0)

    return re.sub(r'href="https://massimo\.metaworx\.ch/#([^"]*)"', into, page)


def into_channel(page, repo, commit, pages):
    """The landing page's links to main on GitHub, and those written with
    {{REF}}, go to the channel: a listed document to its page, anything else
    to the channel's commit. A relative link to a listed .md file, as a
    fragment's partial writes it, goes to the file's page."""
    base = 'https://github.com/' + repo

    def into(m):
        kind, path, anchor = m.group(1), m.group(2), m.group(3) or ''
        if kind == 'blob' and path in pages:
            return 'href="%s.html%s"' % (path[:-3], anchor)
        return 'href="%s/%s/%s/%s%s"' % (base, kind, commit, path, anchor)

    def to_page(m):
        path = m.group(1)
        return 'href="%s.html%s"' % (path[:-3], m.group(2) or '') if path in pages else m.group(0)

    page = re.sub(r'href="([^"#:]+\.md)(#[^"]*)?"', to_page, page)
    page = re.sub(r'href="%s/(blob|tree|raw)/(?:main|HEAD|\{\{REF\}\})/([^"#]*)(#[^"]*)?"' % re.escape(base),
                  into, page)
    return re.sub(r'href="%s/?(#[^"]*)"' % re.escape(base),
                  lambda m: 'href="%s/blob/%s/README.md%s"' % (base, commit, m.group(1)), page)


def fill(template, values):
    for key, value in values.items():
        template = template.replace('{{%s}}' % key, value)
    return template


def convert(md_html, source, text, pages, pin, repo, commit):
    args = [sys.executable, md_html, '--anchors', 'github', '--source', source]
    for page in pages:
        args += ['--page', page]
    args += ['--url', 'GUIDELINES/shared/=' + GUIDELINES % pin,
             '--url', '=https://github.com/%s/blob/%s/' % (repo, commit)]
    run = subprocess.run(args, input=text, capture_output=True, text=True)
    if run.returncode != 0:
        sys.stderr.write(run.stderr)
        raise SystemExit(1)
    # A flag that opens a table's row is kept whole (site.css).
    return re.sub(r'(<tr>\s*<td[^>]*><code)>-', r'\1 class="flag">-', run.stdout)


def docs(a):
    try:
        with open(os.path.join(a.tree, LIST), encoding='utf-8') as f:
            lst = f.read()
    except FileNotFoundError:
        print('site.py: %s has no %s: no docs for the channel %s' % (a.commit[:12], LIST, a.channel))
        return 0
    paths = listed(lst)
    pages = [p for p in paths if p.endswith('.md')]
    missing = [p for p in paths if not os.path.isfile(os.path.join(a.tree, p))]
    if missing:
        print('site.py: %s names %s, not in %s' % (LIST, ', '.join(missing), a.commit[:12]), file=sys.stderr)
        return 1
    unlisted = []
    for top, dirs, files in os.walk(os.path.join(a.tree, 'docs')):
        dirs[:] = [d for d in dirs if d != 'fragments']
        for name in files:
            rel = os.path.relpath(os.path.join(top, name), a.tree).replace(os.sep, '/')
            if rel.endswith('.md') and rel not in pages and rel not in UNLISTED:
                unlisted.append(rel)
    if unlisted:
        level = 'error' if a.strict else 'warning'
        print('site.py: %s: %s not in %s' % (level, ', '.join(sorted(unlisted)), LIST), file=sys.stderr)
        if a.strict:
            return 1

    with open(os.path.join(HERE, 'doc.html.in'), encoding='utf-8') as f:
        template = f.read()
    base = os.path.join(a.out, 'docs', a.channel)
    home = home_of(a.tree, a.suites, a.channel, a.fdroid)
    # The header's link to the documents: the list, on the landing page.
    anchor = '' if home is None else '#documentation'
    ids = set()
    if home is not None:
        ids = set(IDS.findall(home['main'])) | {'documentation'}
    groups = groups_of(lst)
    titles = {}
    for _, group in groups:
        for p in group:
            titles[p] = os.path.basename(p)
            if p.endswith('.md'):
                with open(os.path.join(a.tree, p), encoding='utf-8') as f:
                    titles[p] = short_title(without_comments(f.read()), p, lst)
    blob = 'https://github.com/%s/blob/%s/' % (a.repo, a.commit)
    ahead = ''
    if a.channel == 'main':
        ahead = ' What is merged into main and not yet released, so ahead of every channel.'

    def write(rel_html, source_md, head, body, footer='', landing=False):
        depth = rel_html.count('/')
        up = '../' * depth
        here = source_md if source_md.endswith('.md') and source_md != LIST else ''
        nav = [('Documentation', up + 'index.html' + anchor)]
        for label, page in (('Install', 'docs/install/overview.md'), ('Troubleshooting', 'docs/troubleshooting.md')):
            if page in pages:
                nav.append((label, up + page[:-3] + '.html'))
        nav.append(('GitHub', 'https://github.com/%s' % a.repo))
        values = {
            'HEAD': head,
            # The landing page lists the documents itself: in a narrow window
            # its sidebar is left out (site.css).
            'CLASS': 'doc landing' if landing else 'doc',
            'DOCUMENTS': '#documentation' if landing else '#documents',
            'NAV': '\n'.join('<a href="%s">%s</a>' % (html.escape(link), label) for label, link in nav),
            'SIDEBAR': sidebar(groups, titles, here, depth, blob) if groups else '',
            'CHANNEL': html.escape(a.channel),
            'PAGE': html.escape(rel_html),
            'VERSION': html.escape(a.version),
            'SOURCE': html.escape('https://github.com/%s/blob/%s/%s' % (a.repo, a.commit, source_md)),
            'SOURCE_NAME': html.escape(source_md),
            'AHEAD': ahead,
        }
        if here:
            body = anchors_to_home(body, ids, up + 'index.html')
        toc = on_this_page(body)
        if landing:
            # Behind the opening paragraphs and the picture, not between them.
            body = re.sub(r'(?=<h2\b)', lambda _: toc, body, count=1)
        else:
            body = after_title(body, toc)
        page = fill(template, values).replace('{{FOOTER}}', footer).replace('{{BODY}}', body)
        target = os.path.join(base, rel_html)
        os.makedirs(os.path.dirname(target), exist_ok=True)
        with open(target, 'w', encoding='utf-8') as f:
            f.write(page)

    dead = []
    for p in pages:
        with open(os.path.join(a.tree, p), encoding='utf-8') as f:
            dead += dead_links(f.read(), p, a.tree)
    if dead:
        for d in dead:
            print('site.py: %s: no such file in %s' % (d, a.commit[:12]), file=sys.stderr)
        return 1

    for p in pages:
        with open(os.path.join(a.tree, p), encoding='utf-8') as f:
            raw = f.read()
        raw = SUITES_MARK.sub(lambda _: published(a.suites), raw)
        text = without_comments(APT_BLOCK.sub(lambda m: own_suite(m.group(0), a.channel), raw))
        body = convert(a.md_html, p, text, pages, a.pin, a.repo, a.commit)
        write(p[:-3] + '.html', p, '<title>%s · Massimo</title>' % html.escape(title_of(text, p)), body)

    # The index: the build's home, then the documents by title, by group.
    listing = []
    for name, group in groups:
        ident = re.sub(r'[^a-z0-9]+', '-', name.lower()).strip('-')
        listing.append('<h3 id="%s">%s</h3>\n<ul>' % (ident, html.escape(name)))
        for p in group:
            link = p[:-3] + '.html' if p.endswith('.md') else blob + p
            listing.append('<li><a href="%s">%s</a></li>' % (html.escape(link), html.escape(titles[p])))
        listing.append('</ul>')
    listing = '\n'.join(listing) + '\n'
    if home is None:
        title = 'Documentation (%s)' % a.channel
        write('index.html', LIST, '<title>%s · Massimo</title>' % html.escape(title),
              '<h1>%s</h1>\n%s' % (html.escape(title), listing))
    else:
        head = '<title>%s</title>' % home['title']
        if home['description']:
            head += '\n<meta name="description" content="%s">' % home['description']
        body = (home['header'].strip() + '\n' + home['main'].strip() + '\n'
                + '<h2 id="documentation">Documentation</h2>\n' + listing)
        body = with_ids(into_channel(body, a.repo, a.commit, pages))
        footer = into_channel(home['footer'].strip(), a.repo, a.commit, pages)
        write('index.html', 'packaging/site/index.html', head, body,
              footer='<footer>\n' + footer + '\n</footer>\n', landing=True)

    for d in ('docs/images', 'docs/screenshots'):
        if os.path.isdir(os.path.join(a.tree, d)):
            shutil.copytree(os.path.join(a.tree, d), os.path.join(base, d), dirs_exist_ok=True)

    with open(os.path.join(base, 'channel.json'), 'w', encoding='utf-8') as f:
        json.dump({'channel': a.channel, 'version': a.version, 'commit': a.commit, 'date': a.date}, f)
    print('site.py: docs/%s: %d pages of %s (%s)' % (a.channel, len(pages) + 1, a.version, a.commit[:12]))
    return 0


def index(a):
    root = os.path.join(a.out, 'docs')
    built = []
    for ch in ORDER:
        try:
            with open(os.path.join(root, ch, 'channel.json'), encoding='utf-8') as f:
                built.append(json.load(f))
        except FileNotFoundError:
            pass
    if not built:
        print('site.py: no channel has docs')
        return 0
    with open(os.path.join(root, 'channels.json'), 'w', encoding='utf-8') as f:
        json.dump(built, f, indent=1)
        f.write('\n')
    first = built[0]['channel']
    target = html.escape('%s/index.html' % first)
    with open(os.path.join(root, 'index.html'), 'w', encoding='utf-8') as f:
        f.write('<!DOCTYPE html>\n<html lang="en">\n<head>\n<meta charset="utf-8">\n'
                '<meta name="viewport" content="width=device-width, initial-scale=1">\n'
                '<meta http-equiv="refresh" content="0; url=%s">\n'
                '<title>Massimo documentation</title>\n'
                '<link rel="stylesheet" href="/site.css">\n</head>\n<body>\n'
                '<p>The documentation of the channel %s: <a href="%s">%s</a>.</p>\n'
                '</body>\n</html>\n' % (target, html.escape(first), target, target))
    # The root: the first channel's landing page, its relative links and
    # images pointing into its directory.
    with open(os.path.join(root, first, 'index.html'), encoding='utf-8') as f:
        page = f.read()

    def into(m):
        link = m.group(2)
        if link.startswith(('#', '/')) or re.match(r'^[a-z][a-z0-9+.-]*:', link):
            return m.group(0)
        return '%s="docs/%s/%s"' % (m.group(1), first, link)

    page = re.sub(r'\b(href|src|srcset)="([^"]*)"', into, page)
    with open(os.path.join(a.out, 'index.html'), 'w', encoding='utf-8') as f:
        f.write(page)
    print('site.py: docs/ and the root send a reader to %s; channels %s'
          % (first, ', '.join(c['channel'] for c in built)))
    return 0


ATTR = re.compile(r'\s(?:href|src|srcset)="([^"]*)"')
IDS = re.compile(r'\sid="([^"]*)"')


def channel_of(out, page):
    """The channel whose landing page the file is, or None: a
    docs/<channel>/index.html, and the root, the first channel's."""
    rel = os.path.relpath(page, out).replace(os.sep, '/')
    m = re.match(r'^docs/([^/]+)/index\.html$', rel)
    if m:
        return m.group(1)
    if rel == 'index.html':
        try:
            with open(os.path.join(out, 'docs', 'channels.json'), encoding='utf-8') as f:
                return json.load(f)[0]['channel']
        except FileNotFoundError:
            return None
    return None


# A branch of this repository on GitHub; a commit and a version tag are not.
BRANCH = re.compile(r'^https://github\.com/metaworx/massimo/(?:blob|tree|raw)/(?![0-9a-f]{40}\b|v\d)')


def leaves(out, page, link, channel):
    """Whether a link of a channel's landing page leads out of the channel:
    to a branch on GitHub, or to another channel's documents on the site."""
    if BRANCH.match(link):
        return True
    link = re.sub(r'^https://massimo\.metaworx\.ch(?=/)', '', link)
    if re.match(r'^[a-z][a-z0-9+.-]*:', link) or link.startswith('//'):
        return False
    path = re.split(r'[?#]', link, maxsplit=1)[0]
    if not path:
        return False
    base = out if path.startswith('/') else os.path.dirname(page)
    target = os.path.relpath(os.path.normpath(os.path.join(base, path.lstrip('/'))), out).replace(os.sep, '/')
    m = re.match(r'^docs/(stable|beta|rc|alpha|nightly|devel|main)(?:/|$)', target)
    return m is not None and m.group(1) != channel


def check(a):
    out = os.path.abspath(a.out)
    documents = os.path.join(out, 'docs')
    if a.no_docs and os.path.exists(documents):
        print('site.py: %s holds the documents: check it without --no-docs' % a.out, file=sys.stderr)
        return 2
    ids = {}
    left = 0

    def ids_of(path):
        if path not in ids:
            with open(path, encoding='utf-8') as f:
                ids[path] = set(html.unescape(i) for i in IDS.findall(f.read()))
        return ids[path]

    broken = []
    for top, _, files in os.walk(out):
        for name in files:
            if not name.endswith('.html'):
                continue
            page = os.path.join(top, name)
            with open(page, encoding='utf-8') as f:
                text = f.read()
            channel = channel_of(out, page)
            for raw in ATTR.findall(text):
                link = html.unescape(raw)
                if channel and leaves(out, page, link, channel):
                    broken.append('%s: %s: leads out of the channel %s' % (os.path.relpath(page, out), link, channel))
                if re.match(r'^[a-z][a-z0-9+.-]*:', link) or link.startswith('//'):
                    continue
                path, _, frag = link.partition('#')
                path = path.split('?', 1)[0]
                if path.startswith('/'):
                    target = os.path.join(out, path.lstrip('/'))
                elif path:
                    target = os.path.normpath(os.path.join(top, path))
                else:
                    target = page
                if os.path.isdir(target):
                    target = os.path.join(target, 'index.html')
                rel = os.path.relpath(page, out)
                if a.no_docs and not path.startswith('/') and target.startswith(documents + os.sep):
                    left += 1
                elif not os.path.isfile(target):
                    broken.append('%s: %s: no such file' % (rel, link))
                elif frag and target.endswith('.html') and unquote(frag) not in ids_of(target):
                    broken.append('%s: %s: no such id' % (rel, link))
    for b in broken:
        print('site.py: %s' % b, file=sys.stderr)
    if broken:
        print('site.py: %d broken link(s)' % len(broken), file=sys.stderr)
        return 1
    but = ', but for %d into docs/, which this site is built without (--no-docs)' % left if left else ''
    print('site.py: every link of the pages under %s resolves%s' % (a.out, but))
    return 0


def main():
    p = argparse.ArgumentParser(prog='site.py', description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest='cmd', required=True)
    d = sub.add_parser('docs')
    for opt in ('tree', 'out', 'channel', 'commit', 'version', 'date', 'pin', 'repo', 'md_html'):
        d.add_argument('--' + opt.replace('_', '-'), required=opt != 'date', default='')
    d.add_argument('--suites', default='none')
    d.add_argument('--strict', action='store_true')
    d.add_argument('--fdroid', action='store_true')
    sub.add_parser('index').add_argument('--out', required=True)
    c = sub.add_parser('check')
    c.add_argument('--out', required=True)
    c.add_argument('--no-docs', action='store_true')
    a = p.parse_args()
    return {'docs': docs, 'index': index, 'check': check}[a.cmd](a)


if __name__ == '__main__':
    sys.exit(main())
