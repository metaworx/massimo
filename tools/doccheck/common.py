# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""What links.py and headings.py share: the tracked files, a markdown
file's headings and anchors, and a throwaway repository for --self-test.

The anchors are GitHub's: the slug is md_html.py's github_slug() of the
guidelines' submodule, the one rule packaging/site/site.py's pages are
built with (md_html.py --anchors github), so a link that passes here
resolves on GitHub and on the site alike.
"""

import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
SHARED = os.path.join(HERE, '..', '..', 'GUIDELINES', 'shared', 'tools')

# Never read as sources: other people's trees, the guidelines' submodule
# (not this project's to correct) and the plans and their NOTEs, which
# name what a change replaces and what it will add, and go when the plan
# retires (tools/identifiers leaves them out too).
SKIPPED = (
    'GUIDELINES/shared/',
    'GUIDELINES/wip/',
    'third_party/',
    'internal/server/ui/vendor/',
)
FENCE = re.compile(r'^\s*(`{3,}|~{3,})')
ATX = re.compile(r'^\s{0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$')
SETEXT = re.compile(r'^\s{0,3}(=+|-{2,})[ \t]*$')
CODE_SPAN = re.compile(r'(`+)((?:(?!\1).)+)\1')
HTML_ID = re.compile(r'<a\s+(?:id|name)="([^"]+)"')


def git_root(start='.'):
    run = subprocess.run(['git', '-C', start, 'rev-parse', '--show-toplevel'],
                         capture_output=True, text=True)
    if run.returncode != 0:
        sys.exit('%s: not a git checkout' % start)
    return run.stdout.strip()


def tracked(root):
    """Every tracked path, a submodule's files included."""
    run = subprocess.run(['git', '-C', root, 'ls-files', '-z', '--recurse-submodules'],
                         capture_output=True, text=True, check=True)
    return [p for p in run.stdout.split('\0') if p]


def skipped(path):
    return path.startswith(SKIPPED)


def read(root, path):
    """The text of a tracked file; None where it is not there or not text."""
    try:
        with open(os.path.join(root, path), 'rb') as f:
            data = f.read()
        if b'\0' in data[:8000]:
            return None
        return data.decode('utf-8')
    except (OSError, UnicodeDecodeError):
        return None


def prose_lines(text):
    """A markdown text's lines with those of fenced code blanked."""
    out, fence = [], None
    for line in text.split('\n'):
        m = FENCE.match(re.sub(r'^(\s{0,3}>)+ ?', '', line))
        if m:
            mark = m.group(1)
            if fence is None:
                fence = mark
            elif mark[0] == fence[0] and len(mark) >= len(fence):
                fence = None
            out.append('')
        else:
            out.append('' if fence else line)
    return out


def title_text(raw):
    """A heading's text as the slug is made from: links and images as their
    text, emphasis marks gone, a code span's content as written."""
    spans = []

    def keep(m):
        spans.append(m.group(2).strip())
        return '\x01%d\x01' % (len(spans) - 1)

    s = CODE_SPAN.sub(keep, raw)
    s = re.sub(r'!\[[^\]]*\]\([^)]*\)', '', s)
    s = re.sub(r'\[((?:[^\[\]]|\[[^\]]*\])*)\]\([^)]*\)', r'\1', s)
    s = re.sub(r'\*+', '', s)
    s = re.sub(r'(?<!\w)_+|_+(?!\w)', '', s)
    s = re.sub(r'\\([\\`*_\[\]<>()#.!-])', r'\1', s)
    return re.sub('\x01(\\d+)\x01', lambda m: spans[int(m.group(1))], s).strip()


def headings(text):
    """A markdown text's headings, as title_text gives them, in order."""
    out, prev = [], ''
    for line in prose_lines(text):
        line = re.sub(r'^(\s{0,3}>)+ ?', '', line)
        m = ATX.match(line)
        if m:
            out.append(title_text(m.group(1)))
            prev = ''
            continue
        if SETEXT.match(line) and prev.strip() and not re.match(r'^\s*([-*+>|#]|\d+\.\s|<)', prev):
            out.append(title_text(prev.strip()))
        prev = line
    return out


LEAD = re.compile(r'^(?:(?:[-*+]|\d+\.)[ \t]+)?\*\*((?:(?!\*\*|\n[ \t]*\n).)+?)\*\*', re.M | re.S)


def lead_ins(text):
    """The bold names a markdown text's paragraphs and top-level list items
    begin with, which have no anchor but are cited by name."""
    body = '\n'.join(re.sub(r'^(\s{0,3}>)+ ?', '', line) for line in prose_lines(text))
    return [title_text(' '.join(m.group(1).split())) for m in LEAD.finditer(body)]


_slug = None


def slug(title):
    global _slug
    if _slug is None:
        sys.dont_write_bytecode = True
        sys.path.insert(0, SHARED)
        try:
            import md_html
        except ImportError as err:
            sys.exit('doccheck: no md_html.py in %s (the guidelines submodule): %s' % (SHARED, err))
        _slug = md_html.github_slug()
        if _slug is None:
            sys.exit('doccheck: no github-slugger in the guidelines submodule')
    return _slug(title)


def anchors(text):
    """The ids a markdown file's page has: each heading's slug, -1, -2 after
    a repeat as github-slugger numbers them, and any <a id="">."""
    ids = set()
    for title in headings(text):
        base = slug(title)
        s, n = base, 0
        while s in ids:
            n += 1
            s = '%s-%d' % (base, n)
        ids.add(s)
    ids.update(HTML_ID.findall(text))
    return ids


def fixture(directory, files):
    """A throwaway repository with the files given, tracked, for --self-test."""
    subprocess.run(['git', 'init', '-q', directory], check=True)
    for path, text in files.items():
        full = os.path.join(directory, path)
        os.makedirs(os.path.dirname(full), exist_ok=True)
        with open(full, 'w', encoding='utf-8') as f:
            f.write(text)
    subprocess.run(['git', '-C', directory, 'add', '-A'], check=True)
