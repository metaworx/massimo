# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""What links.py, headings.py and settings.py share: the tracked files, a markdown
file's headings and anchors, and throwaway repositories for --self-test.
git is run without the caller's GIT_* variables.

The anchors are the site's: a document is parsed with the converter of the
guidelines' submodule that packaging/site/site.py's pages are built with
(md_html.py --anchors github, GitHub's rule for a slug), after site.py's own
without_comments(), so that a check and the site read the same headings.
"""

import contextlib
import importlib.util
import os
import re
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
SHARED = os.path.join(HERE, '..', '..', 'GUIDELINES', 'shared', 'tools')
SITE_PY = os.path.join(HERE, '..', '..', 'packaging', 'site', 'site.py')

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
# A backtick fence's info string holds no backtick (CommonMark): a line that
# begins with ```inline``` code opens none.
FENCE = re.compile(r'^\s*(`{3,}(?!.*`)|~{3,})')
ATX = re.compile(r'^\s{0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$')
SETEXT = re.compile(r'^\s{0,3}(=+|-{2,})[ \t]*$')
CODE_SPAN = re.compile(r'(`+)((?:(?!\1).)+)\1')


def git(args, **kwargs):
    """git, without any GIT_* variable of the caller's. A git hook has
    GIT_DIR and GIT_INDEX_FILE set, which would turn a self-test's commands
    on the calling clone, and make the checks list another index than that
    of the tree they read."""
    env = {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}
    return subprocess.run(['git'] + args, env=env, **kwargs)


def git_root(start='.'):
    run = git(['-C', start, 'rev-parse', '--show-toplevel'], capture_output=True, text=True)
    if run.returncode != 0:
        sys.exit('%s: not a git checkout' % start)
    return run.stdout.strip()


def tracked(root):
    """Every tracked path, a submodule's files included."""
    run = git(['-C', root, 'ls-files', '-z', '--recurse-submodules'],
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


_site = None


def site_reader():
    """The converter the site's pages are made with and site.py's
    without_comments(), which it runs first; exit 2 where either cannot be
    had: there is no other reading of a document to fall back to."""
    global _site
    if _site is None:
        sys.dont_write_bytecode = True
        sys.path.insert(0, SHARED)
        try:
            import md_html
            spec = importlib.util.spec_from_file_location('massimo_site', SITE_PY)
            site = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(site)
            # None where it cannot be built, its reason printed.
            md = md_html.converter('github')
        except (ImportError, OSError) as err:
            print('doccheck: the site\'s converter cannot be loaded: %s' % err, file=sys.stderr)
            md = None
        if md is None:
            print('doccheck: the anchors need %s, of the guidelines submodule, and %s' % (
                os.path.normpath(os.path.join(SHARED, 'md_html.py')), os.path.normpath(SITE_PY)), file=sys.stderr)
            sys.exit(2)
        _site = md, site.without_comments
    return _site


def anchors(text):
    """The ids of the headings on the site's page of a markdown file, as the
    site's own converter gives them. md_html.py shows raw HTML as text, so a
    tag's id or name gives none."""
    md, without_comments = site_reader()
    return {t.attrGet('id') for t in md.parse(without_comments(text)) if t.type == 'heading_open'}


def fixture(directory, files):
    """A throwaway repository with the files given, tracked, for --self-test."""
    git(['init', '-q', directory], check=True)
    for path, text in files.items():
        full = os.path.join(directory, path)
        os.makedirs(os.path.dirname(full), exist_ok=True)
        with open(full, 'w', encoding='utf-8') as f:
            f.write(text)
    git(['-C', directory, 'add', '-A'], check=True)


@contextlib.contextmanager
def decoy():
    """For --self-test: GIT_DIR and GIT_INDEX_FILE, as a git hook has them,
    set to a second throwaway repository, which must stay as it was."""
    with tempfile.TemporaryDirectory() as d:
        fixture(d, {'kept.md': 'kept\n'})
        index = os.path.join(d, '.git', 'index')

        def state():
            with open(index, 'rb') as f:
                return f.read(), git(['-C', d, 'count-objects', '-v'],
                                     capture_output=True, check=True).stdout

        before = state()
        saved = {k: os.environ.get(k) for k in ('GIT_DIR', 'GIT_INDEX_FILE')}
        os.environ.update(GIT_DIR=os.path.join(d, '.git'), GIT_INDEX_FILE=index)
        try:
            yield
            assert state() == before, 'the self-test changed the repository GIT_DIR named'
        finally:
            for k, v in saved.items():
                if v is None:
                    os.environ.pop(k, None)
                else:
                    os.environ[k] = v
