#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Every cited heading, <document>.md, "Heading", names a heading that exists.

  headings.py [--root DIR]   check the repository (exit 0 clean, 1 findings)
  headings.py --list         print every citation read, then check
  headings.py --self-test    check this script against a throwaway repository

Read, in every tracked text file, code and documents alike: a path ending in
.md, then, in any of these forms, a quoted heading:

  docs/x.md, "H"          a comma            docs/x.md "H"       none
  docs/x.md, “H”          curly quotes, „H“ and « H » too
  docs/x.md, \\"H\\"        escaped quotes
  (docs/x.md, "H")        parentheses        docs/x.md ("H")
  [docs/x.md](x.md), "H"  a link first, its target the document
  `docs/x.md`, "H"        in backticks       docs/x.md's "H"
  docs/x.md, section 2, "H"                  also "step 3," and a date
  docs/x.md says "H"                        also "says under"
  docs/x.md, "H"; "I" and "J"                more than one heading
  and any of them over two lines or more, the comment marks of the second
  line (//, #, *, --, ;, >) left out; a blank line ends a citation.

The document is the file of that name beside the citing one, else from the
root (a fragment's from the root; a bare README.md is the root's, under
tools/ the one beside). A heading is compared without its number ("2. ",
"3.1 "), its backticks, emphasis and links, case as written; its part before
a ": " names it too, and so does a bold lead-in, a paragraph or list item
that begins **Name** at the margin (not one nested in a list), which the
documents cite as they cite a heading. A heading's part before a " (" or a
"?" names it too, each route of a heading that lists several does, and a
"…" in a citation stands for any text ("GET …/events").

Not read, so not checked: a heading named before its document ("H" in x.md),
with other words between (x.md gains "H"), after a colon (a sentence
quoted from the document), a variable ("$x"), in single quotes or without
quotes at all, a section by number alone, a heading of the
citing file named without its path, a citation split by a string's + or \\n,
and one of a document that is not tracked and whose path does not start in
a tracked directory (a bare or an example name). A heading's #anchor is
links.py's to check.
Skipped: GUIDELINES/shared/ (the guidelines' own), GUIDELINES/wip/ (plans),
third_party/, internal/server/ui/vendor/, CHANGELOG.md (history, which
keeps the headings of its day), the recorded databases of releases
(internal/store/testdata/releases/), the generated AGENTS.md,
GUIDELINES/README.md and api.d.ts (their sources are read), and this
directory, whose tests hold wrong citations.
"""

import argparse
import os
import posixpath
import re
import sys
import tempfile

sys.dont_write_bytecode = True
import common  # noqa: E402

SKIP = ('CHANGELOG.md', 'AGENTS.md', 'GUIDELINES/README.md', 'internal/server/ui/src/api.d.ts')
SKIP_DIRS = ('tools/doccheck/', 'internal/store/testdata/releases/')
# A citation of a document this branch does not hold, on purpose: (citing
# file, document). One no longer made is a finding.
ELSEWHERE = {
    ('docs/roadmap.md', 'docs/firmware-extraction.md'): 'on the branch archive/portal',
}
MARK = re.compile(r'^[ \t]*(?:(?://+|#+|--|;+|>+|\*(?!\*))(?:[ \t]+|$))*')
DOC = re.compile(r'(?<![\w.-])(?P<doc>(?:[\w.-]*/)*[\w.-]*\w\.md)(?![\w-])')
QUOTE = r'(?:\\"|"|“|„|«)'
# From the document to its first heading: what closes the document's name,
# then a space or an opening parenthesis, which a closing quote of a string
# has not.
SEP = re.compile(r'''(?:\#[\w-]+)?[`*_]{0,2}(?:['’]s)?(?:\),|,)?(?:[ \t]+says)?
                     (?:[ \t]*\(|[ \t]+)[ \t]*
                     (?:(?:in[ ])?(?:sections?|steps?)[ ]\d+(?:\.\d+)*(?:[ ]and[ ]\d+(?:\.\d+)*)?,[ ]*)?
                     (?:\d{4}-\d{2}-\d{2},[ ]*)?
                     (?:under[ ])?(?=''' + QUOTE + ')', re.X)
QUOTED = re.compile(r'(?:\\"(?P<e>[^"\n\0]{1,120}?)\\"'
                    r'|"(?P<s>[^"\n\0]{1,120}?)(?<!\\)"'
                    r'|“(?P<c>[^”\0]{1,120}?)”'
                    r'|„(?P<g>[^“”\0]{1,120}?)[“”]'
                    r'|«[\s\xa0\u202f]*(?P<f>[^»\0]{1,120}?)[\s\xa0\u202f]*»)')
NEXT = re.compile(r'[ \t]*(?:;|,?[ ]and)[ \t]*(?=' + QUOTE + ')')
NUMBER = re.compile(r'^\d+(?:\.\d+)*\.?[ \t]+')


def joined(text):
    """The text as one line, comment marks left out, a blank line as NUL,
    and the offset at which each of its lines starts."""
    parts, starts, at = [], [], 0
    for line in text.split('\n'):
        body = MARK.sub('', line).strip()
        starts.append(at)
        part = (body if body else '\0') + ' '
        # A path broken after a slash goes on without a space.
        if body.endswith('/'):
            part = body
        parts.append(part)
        at += len(part)
    return ''.join(parts), starts


def line_of(starts, at):
    lo, hi = 0, len(starts)
    while hi - lo > 1:
        mid = (lo + hi) // 2
        lo, hi = (mid, hi) if starts[mid] <= at else (lo, mid)
    return lo + 1


def citations(text):
    """(line, document, heading) of every citation."""
    one, starts = joined(text)
    for m in DOC.finditer(one):
        sep = SEP.match(one, m.end())
        if not sep:
            continue
        at = sep.end()
        while True:
            q = QUOTED.match(one, at)
            if not q:
                break
            cited = next(g for g in q.groups() if g is not None)
            if cited.startswith('$'):
                break
            yield line_of(starts, m.start()), m.group('doc'), ' '.join(cited.split())
            more = NEXT.match(one, q.end())
            if not more:
                break
            at = more.end()


def plain(title):
    title = ' '.join(NUMBER.sub('', title.replace('`', '').replace('\\"', '"')).split())
    return title[1:-1] if len(title) > 1 and title[0] == title[-1] == '"' else title


ROUTE = re.compile(r'(?:GET|POST|PUT|PATCH|DELETE) ')


def names(title):
    """What names the heading or lead-in title."""
    whole = plain(title)
    found = {whole}
    for part in (whole.split(': ', 1)[0], whole.split(' (', 1)[0]):
        found.add(part)
    if ROUTE.match(whole):
        # "GET /a?b=: ...", "GET /a, POST /a": each route names it.
        for route in [whole] + re.split(r', (?=[A-Z/])', whole):
            found.add(route.split('?', 1)[0].split(': ', 1)[0])
    return found | {n.rstrip('.,:') for n in found}


def names_heading(cited, have):
    want = plain(cited)
    if '…' in want and want.strip('… '):
        wild = re.compile('.*'.join(map(re.escape, want.split('…'))))
        return any(wild.fullmatch(name) for name in have)
    return want in have or want.rstrip('.,') in have


class Tree:
    def __init__(self, root):
        self.root = root
        self.files = set(common.tracked(root))
        self.tops = {p.split('/', 1)[0] for p in self.files if '/' in p}
        self._headings = {}

    def document(self, source, doc):
        """The tracked document a citation means; the path it was read as
        where it should be there and is not; None where it cannot be told."""
        here = posixpath.dirname(source)
        if source.startswith('docs/fragments/'):
            here = ''
        paths = [posixpath.normpath(posixpath.join(here, doc)), posixpath.normpath(doc.lstrip('/'))]
        # A bare README.md is the root's; under tools/ the one beside.
        if doc == 'README.md' and not source.startswith('tools/'):
            paths.reverse()
        for path in paths:
            if path in self.files:
                return path
        if '/' in doc and doc.split('/', 1)[0] in self.tops:
            return doc
        return None

    def headings(self, path):
        if path not in self._headings:
            text = common.read(self.root, path) or ''
            found = set()
            for title in common.headings(text) + common.lead_ins(text):
                found |= names(title)
            self._headings[path] = found
        return self._headings[path]


def check(root, listing=None):
    tree = Tree(root)
    findings, used = [], set()
    for source in sorted(tree.files):
        if common.skipped(source) or source in SKIP or source.startswith(SKIP_DIRS):
            continue
        text = common.read(root, source)
        if text is None or '.md' not in text:
            continue
        for line, doc, cited in citations(text):
            path = tree.document(source, doc)
            if path is None:
                continue
            if listing is not None:
                listing.append('%s:%d: %s, "%s"' % (source, line, path, cited))
            if (source, path) in ELSEWHERE and path not in tree.files:
                used.add((source, path))
                continue
            if path not in tree.files:
                findings.append('%s:%d: %s, "%s": no such tracked document' % (source, line, doc, cited))
                continue
            if source.endswith(('.yaml', '.yml')):
                cited = cited.replace("''", "'")
            if not names_heading(cited, tree.headings(path)):
                findings.append('%s:%d: %s, "%s": no such heading in %s' % (source, line, doc, cited, path))
    for source, doc in sorted(ELSEWHERE):
        if source in tree.files and (source, doc) not in used:
            findings.append('%s:1: %s: excused in tools/doccheck/headings.py and no longer cited; take it out' % (source, doc))
    return findings


def self_test():
    good = {
        'docs/x.md': '# Title\n\n## 2. The `make` of it\n\n### How a test waits\n\n```\n## In code\n```\n',
        'docs/y.md': '# Y\n',
        'README.md': '# Root\n\n## Server\n',
        'tools/t/README.md': '# T\n\n## Beside\n',
        'code.go': '// x\n',
        'docs/fragments/_f.md': 'see docs/x.md, "Title"\n',
    }
    # The forms, each as it cites a right and a wrong heading; H stands for it.
    forms = (
        '// docs/x.md, "H"',
        '// docs/x.md "H"',
        '"a": "see docs/x.md, “H”"',
        '"a": "siehe docs/x.md, „H“"',
        '"a": "voir docs/x.md, « H »"',
        't.Error("see docs/x.md, \\"H\\"")',
        '// (docs/x.md, "H")',
        '// docs/x.md ("H")',
        '[x.md](docs/x.md), "H"',
        '[the file](docs/x.md#how-a-test-waits), "H"',
        '`docs/x.md`, "H"',
        "docs/x.md's \"H\"",
        '// docs/x.md, section 2, "H"',
        '// docs/x.md, "Title"; "H"',
        '// docs/x.md,\n// "H"',
        '# see docs/x.md, "H',
        '  * (docs/x.md,\n  * "H")',
        '-- docs/x.md, section 2,\n-- "H"',
        '// docs/x.md says under "H"',
        '// docs/x.md, 2026-11-15, "H"',
    )
    with tempfile.TemporaryDirectory() as d:
        common.fixture(d, good)
        source = os.path.join(d, 'code.go')

        def run(text):
            with open(source, 'w', encoding='utf-8') as f:
                f.write(text + '\n')
            return check(d)

        planted = 0
        for form in forms:
            if form.endswith('"H'):
                # The heading itself over two lines.
                right = form[:-1] + 'How a test\n# waits"'
                wrong = form[:-1] + 'How a test\n# fails"'
            else:
                right = form.replace('H', 'How a test waits')
                wrong = form.replace('H', 'No such')
            assert not run(right), (right, run(right))
            found = run(wrong)
            assert len(found) == 1 and 'no such heading' in found[0] and found[0].startswith('code.go:'), (wrong, found)
            planted += 1
        assert not run('// docs/x.md, "The make of it"')
        assert run('// docs/x.md, "In code"')
        found = run('// docs/gone.md, "Title"')
        assert len(found) == 1 and 'no such tracked document' in found[0], found
        # What is not read.
        for text in ('x("docs/x.md", "No such")', '// elsewhere.md, "No such"', '// docs/x.md\n\n// "No such"',
                     '// docs/x.md gains "No such"', '// docs/x.md: "No such"'):
            assert not run(text), text
        run('')
        with open(os.path.join(d, 'tools/t/a.sh'), 'w') as f:
            f.write('# README.md, "Beside"\n')
        common.fixture(d, {})
        assert not check(d), check(d)
        # An untracked file changes nothing.
        with open(os.path.join(d, 'new.go'), 'w') as f:
            f.write('// docs/x.md, "No such"\n')
        assert not check(d)
    print('headings.py: self-test passed (%d forms, each with a planted wrong heading)' % planted)
    return 0


def main():
    p = argparse.ArgumentParser(prog='headings.py', description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--root', default='.')
    p.add_argument('--list', action='store_true')
    p.add_argument('--self-test', action='store_true')
    a = p.parse_args()
    if a.self_test:
        return self_test()
    listing = [] if a.list else None
    findings = check(common.git_root(a.root), listing)
    for line in (listing or []) + findings:
        print(line)
    return 1 if findings else 0


if __name__ == '__main__':
    sys.exit(main())
