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
  docs/x.md, "H"; "I", "J" or "K" and "L"    more than one heading
  [x](x.md "a title"), "H"                   a link with a title
  and any of them over two lines or more, the comment marks of the second
  line (//, #, *, --, ;, >) left out; a blank line ends a citation.

The document is the file of that name beside the citing one, else from the
root (a fragment's from the root; a bare README.md is the root's, under
tools/ the one beside; {{guidelines_root}} is GUIDELINES). A citation of a
document that is not tracked is a finding, a bare or an example name too.

A heading is compared without its number ("2. ", "3.1 "), its backticks,
emphasis and links, case as written, and without a "." "," or ":" at its
end. Its part before a ": ", a " (" or a "?" names it too, each route of a
heading that lists several does, and a "…" in a citation stands for any
text ("GET …/events"). A bold lead-in, a paragraph or list item that begins
**Name** at the margin (not one nested in a list), is cited like a heading
and passes, unless another tracked document has a heading of that name: then
the section may have moved there, and the citation is a finding.

EXCUSED lists, by citing file, document and heading, the citations that are
right as they stand; RELEASED those in released migrations, whose text is
not edited: a heading one cites keeps its name, or is excused there. An
entry no finding needs is a finding.

Not read, so not checked: a heading named before its document ("H" in x.md),
with other words between (x.md gains "H", x.md, see "H", section 5 and "H"),
after a colon or a full stop (a sentence quoted from the document), over 120
characters, in &quot; or single quotes or without quotes at all, after
<code>x.md</code> or x.md.**, a variable ("$x"), a section by number alone,
a heading of the citing file named without its path, and a citation split by
a string's + or \\n. A heading's #anchor is links.py's to check.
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
# The excuses, each by exact citation: (citing file, document, heading) and
# why. One that no finding needs any more is a finding.
EXCUSED = {
    ('docs/roadmap.md', 'docs/firmware-extraction.md', 'Attempt of 2026-11-10'):
        'the document is on the branch archive/portal',
    ('tools/ui-test/helpers.py', 'common.md', 'The focus is given in a layout effect'):
        "a section of the guidelines' TypeScript rules, named by its file name alone",
    ('tools/ui-test/README.md', 'docs/ui-testing.md', 'The scale'):
        'its bold lead-in is meant; docs/testing.md has a heading of the name too',
}
# The same for a citation in a released migration, whose text stores hold
# (schema_version.down_sql) and which is therefore not edited: where its
# heading is renamed, it is excused here. None yet.
RELEASED = {}
PATH_BROKEN = re.compile(r'[\w.}-]/$')
MARK = re.compile(r'^[ \t]*(?:(?://+|#+|--|;+|>+|\*(?!\*))(?:[ \t]+|$))*')
DOC = re.compile(r'(?<![\w.-])(?P<doc>(?:[\w.-]*/)*[\w.-]*\w\.md)(?![\w-])')
QUOTE = r'(?:\\"|"|“|„|«)'
# From the document to its first heading: what closes the document's name,
# then a space or an opening parenthesis, which a closing quote of a string
# has not.
SEP = re.compile(r'''(?:\#[\w-]+)?(?:[ \t]"[^"\n\0]*"(?=\)))?[`*_]{0,2}(?:['’]s)?(?:\),|,)?(?:[ \t]+says)?
                     (?:[ \t]*\(|[ \t]+)[ \t]*
                     (?:(?:in[ ])?(?:sections?|steps?)[ ]\d+(?:\.\d+)*(?:[ ]and[ ]\d+(?:\.\d+)*)?,[ ]*)?
                     (?:\d{4}-\d{2}-\d{2},[ ]*)?
                     (?:under[ ])?(?=''' + QUOTE + ')', re.X)
QUOTED = re.compile(r'(?:\\"(?P<e>[^"\n\0]{1,120}?)\\"'
                    r'|"(?P<s>[^"\n\0]{1,120}?)(?<!\\)"'
                    r'|“(?P<c>[^”\0]{1,120}?)”'
                    r'|„(?P<g>[^“”\0]{1,120}?)[“”]'
                    r'|«[\s\xa0\u202f]*(?P<f>[^»\0]{1,120}?)[\s\xa0\u202f]*»)')
NEXT = re.compile(r'[ \t]*(?:;|,(?:[ ](?:and|or))?|[ ](?:and|or))[ \t]*(?=' + QUOTE + ')')
NUMBER = re.compile(r'^\d+(?:\.\d+)*\.?[ \t]+')


def joined(text):
    """The text as one line, comment marks left out, a blank line as NUL,
    and the offset at which each of its lines starts."""
    parts, starts, at = [], [], 0
    for line in text.split('\n'):
        body = MARK.sub('', line.rstrip('\r')).strip()
        starts.append(at)
        part = (body if body else '\0') + ' '
        # A path broken after a slash goes on without a space.
        if PATH_BROKEN.search(body):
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
        self._headings = {}
        self._leads = {}
        self._where = None

    def document(self, source, doc):
        """The tracked document a citation means, else the name as cited."""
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
        return doc

    def headings(self, path):
        """What names a heading of the document."""
        if path not in self._headings:
            text = common.read(self.root, path) or ''
            self._headings[path] = set().union(*map(names, common.headings(text)), set())
        return self._headings[path]

    def lead_ins(self, path):
        """What names a bold lead-in of the document."""
        if path not in self._leads:
            text = common.read(self.root, path) or ''
            self._leads[path] = set().union(*map(names, common.lead_ins(text)), set())
        return self._leads[path]

    def holders(self, cited, but):
        """The other documents that have a heading of the cited name."""
        if self._where is None:
            self._where = [p for p in sorted(self.files)
                           if p.endswith('.md') and not common.skipped(p) and not skipped_source(p)]
        return [p for p in self._where if p != but and names_heading(cited, self.headings(p))]


def skipped_source(path):
    return path in SKIP or path.startswith(SKIP_DIRS)


def judge(tree, path, cited):
    """Why the citation of the heading cited of the document fails, or None."""
    if path not in tree.files:
        return 'no such tracked document'
    if names_heading(cited, tree.headings(path)):
        return None
    others = tree.holders(cited, path)
    there = ' (a heading of %s)' % ', '.join(others) if others else ''
    if not names_heading(cited, tree.lead_ins(path)):
        return 'no such heading in %s%s' % (path, there)
    if others:
        return 'only a bold lead-in of %s, and a heading of %s: has it moved?' % (path, ', '.join(others))
    return None


def check(root, listing=None):
    tree = Tree(root)
    excuses = dict(EXCUSED)
    excuses.update(RELEASED)
    findings, used = [], set()
    for source in sorted(tree.files):
        if common.skipped(source) or skipped_source(source):
            continue
        text = common.read(root, source)
        if text is None or '.md' not in text:
            continue
        # The contract's placeholder for this project's guidelines.
        text = text.replace('{{guidelines_root}}', 'GUIDELINES')
        for line, doc, cited in citations(text):
            path = tree.document(source, doc)
            if source.endswith(('.yaml', '.yml')):
                cited = cited.replace("''", "'")
            if listing is not None:
                listing.append('%s:%d: %s, "%s"' % (source, line, path, cited))
            why = judge(tree, path, cited)
            if why is None:
                continue
            key = (source, path, cited)
            if key in excuses:
                used.add(key)
            else:
                findings.append('%s:%d: %s, "%s": %s' % (source, line, doc, cited, why))
    for key in sorted(excuses):
        if key[0] in tree.files and key not in used:
            findings.append('%s:1: %s, "%s": excused in tools/doccheck/headings.py and no longer needed; take it out'
                            % key)
    return findings


def self_test():
    good = {
        'docs/x.md': '# Title\n\n## 2. The `make` of it\n\n### How a test waits\n\n```\n## In code\n```\n',
        'docs/y.md': '# Y\n',
        'docs/r.md': '# R\n\n## The part: the rest\n\n## Qualified (so)\n\n## GET /a, POST /b\n\n'
                     '## GET /api/events\n\n**Lead** in.\n\n- **Server** of a list.\n\n  - **Nested** one.\n',
        'GUIDELINES/project/c.md': '# C\n',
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
        '// docs/x.md, "Title", "H"',
        '// docs/x.md, "Title" or "H"',
        '// docs/x.md, "Title", and "H"',
        '[s](docs/x.md "a title"), "H"',
    )
    global EXCUSED, RELEASED
    saved = EXCUSED, RELEASED
    EXCUSED, RELEASED = {}, {}
    with common.decoy(), tempfile.TemporaryDirectory() as d:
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
            assert len(found) == 1 and 'no such heading' in found[0] and found[0].startswith('code.go:1:'), (wrong, found)
            planted += 1
        assert not run('// docs/x.md, "The make of it"')
        assert run('// docs/x.md, "In code"')
        # The line is the document's, after others and with CRLF.
        found = run('//\r\n// docs/x.md,\r\n// "No such"\r')
        assert len(found) == 1 and found[0].startswith('code.go:2:'), found
        # A document that is not there, by a path or a bare name.
        for text in ('// docs/gone.md, "Title"', '// gone.md, "Title"', '// ../gone.md, "Title"'):
            found = run(text)
            assert len(found) == 1 and 'no such tracked document' in found[0], (text, found)
        assert not run('// {{guidelines_root}}/project/c.md, "C"')
        assert run('// {{guidelines_root}}/project/c.md, "No such"')
        # A part of a title, a route of a list, and "...".
        for text in ('"The part"', '"The part: the rest"', '"Qualified"', '"GET /a"', '"POST /b"',
                     '"GET …/events"', '"Lead"'):
            assert not run('// docs/r.md, ' + text), (text, run('// docs/r.md, ' + text))
        for text in ('"GET /c"', '"GET …/none"', '"Nested"'):
            assert run('// docs/r.md, ' + text), text
        # A lead-in alone, where another document has that heading.
        found = run('// docs/r.md, "Server"')
        assert len(found) == 1 and 'has it moved' in found[0] and 'README.md' in found[0], found
        # An excuse, by exact citation, and one no longer needed.
        for table in (EXCUSED, RELEASED):
            table[('code.go', 'docs/x.md', 'No such')] = 'why'
            assert not run('// docs/x.md, "No such"')
            assert len(run('// docs/x.md, "No such either"')) == 2
            found = run('// docs/x.md, "Title"')
            assert len(found) == 1 and 'take it out' in found[0], found
            table.clear()
        # What is not read.
        for text in ('x("docs/x.md", "No such")', '// docs/x.md\n\n// "No such"',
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
    EXCUSED, RELEASED = saved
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
