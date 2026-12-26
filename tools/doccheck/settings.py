#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Every MASSIMO_* setting the program reads has a row in the configuration
page, and every row names a setting it reads.

  settings.py [--root DIR]   check the repository (exit 0 clean, 1 findings)
  settings.py --self-test    check this script against a throwaway repository

Read by the program: a string of the tracked Go files under cmd/ and
internal/, tests and internal/testkit/ left out, that is a whole MASSIMO_*
name ("MASSIMO_LOG"). Strings joined by + count as one, "MASSIMO_" + "LOG";
so does env.Prefix + "NAME", and Prefix + "NAME" in internal/env/, which is
MASSIMO_CUBE_NAME. Comments are left out, as are names inside a longer
string (a message, "MASSIMO_REBOOT=on").

The rows: the lines of docs/admin/configuration.md that begin a table row,
"| `MASSIMO_X` |", each MASSIMO_* name of the first cell; a line in a code
fence or an HTML comment is none. A per-Cube form,
MASSIMO_CUBE_<SERIAL>_NAME, is the row of MASSIMO_CUBE_NAME. A name with
two rows is a finding.

EXCEPTIONS lists, by exact name, the names the code holds that have no row,
each with its reason. An entry the code does not hold, or that has a row, is
a finding.

Not read, so not checked: what only tests, CI, the packaging scripts and the
units read (MASSIMO_TEST_*, the signing keys, MASSIMO_HEALTH of the update
unit); the Go code under app/; a name put together in another way (with a
variable, fmt or a constant for one of its parts); and the text of a row.
A name the code holds counts as read, also where only a constant or
env.Known's list holds it, so a row can outlive its reader there.
"""

import argparse
import os
import re
import sys
import tempfile

sys.dont_write_bytecode = True
import common  # noqa: E402

PAGE = 'docs/admin/configuration.md'
ENV = 'internal/env/env.go'
EXCEPTIONS = {
    'MASSIMO_APP_CONTRACT_MIN': "serve's hidden -app-contract-min, for a test server",
    'MASSIMO_UPDATE_API': 'another GitHub API for the update tests',
    'MASSIMO_CUBE_KEY': 'no longer read; only named as ignored',
    'MASSIMO_CUBE_IV': 'no longer read; only named as ignored',
}
NAME = re.compile(r'MASSIMO_[A-Z0-9_]*[A-Z0-9]')
# A comment or a string, whichever begins first: a comment mark inside a
# string is the string's, a quote inside a comment the comment's. A rune is
# matched so that '"' opens no string.
TOKEN = re.compile(r'//[^\n]*|/\*.*?\*/|"(?:[^"\\\n]|\\.)*"|`[^`]*`|\'(?:[^\'\\\n]|\\.)+\'', re.S)
PREFIX = re.compile(r'\benv\.Prefix\b|(?<![.\w])Prefix\b')
PLUS = re.compile(r'\s*\+\s*')
ENV_DIR = 'internal/env/'
CUBE = 'MASSIMO_CUBE_'
ROW = re.compile(r'^\|([^|]*)\|')
SERIAL = '<SERIAL>_'


def reads(root, files):
    """name -> (path, line) of its first string in the program's Go files."""
    found = {}
    for path in sorted(files):
        if not (path.startswith(('cmd/', 'internal/')) and path.endswith('.go')):
            continue
        if path.endswith('_test.go') or path.startswith('internal/testkit/'):
            continue
        text = common.read(root, path)
        if text is None:
            continue
        # The code with comments and strings blanked, and each string's
        # value and place.
        parts, code, last = [], [], 0
        for m in TOKEN.finditer(text):
            token = m.group(0)
            code.append(text[last:m.start()] + re.sub(r'[^\n]', ' ', token))
            last = m.end()
            if token[0] in '"`':
                parts.append((m.start(), m.end(), token[1:-1]))
        code.append(text[last:])
        code = ''.join(code)
        for m in PREFIX.finditer(code):
            if m.group(0).startswith('env.') or path.startswith(ENV_DIR):
                parts.append((m.start(), m.end(), CUBE))
        parts.sort()
        # Strings joined by +: between two of them the code holds that alone.
        joined = []
        for begin, stop, value in parts:
            if joined and PLUS.fullmatch(code[joined[-1][1]:begin]) and '+' in text[joined[-1][1]:begin]:
                joined[-1] = (joined[-1][0], stop, joined[-1][2] + value)
            else:
                joined.append((begin, stop, value))
        for at, _, value in joined:
            if NAME.fullmatch(value):
                found.setdefault(value, (path, text.count('\n', 0, at) + 1))
    return found


def rows(text):
    """name -> the lines of the table rows of the page that name it."""
    found = {}
    prose = re.sub(r'<!--.*?-->', lambda m: re.sub(r'[^\n]', ' ', m.group(0)),
                   '\n'.join(common.prose_lines(text)), flags=re.S)
    for n, line in enumerate(prose.split('\n'), 1):
        m = ROW.match(line)
        if not m:
            continue
        for name in re.findall(r'`(MASSIMO_[^`]*)`', m.group(1)):
            found.setdefault(name.replace(SERIAL, ''), []).append(n)
    return found


def check(root):
    files = common.tracked(root)
    text = common.read(root, PAGE) if PAGE in files else None
    if text is None:
        return ['%s:1: is not there as a tracked UTF-8 file, so no setting is checked' % PAGE]
    read, row = reads(root, files), rows(text)
    findings = []
    for name, (path, line) in sorted(read.items()):
        if name not in row and name not in EXCEPTIONS:
            findings.append('%s:%d: %s: read by the program, and no row in %s' % (path, line, name, PAGE))
    for name, lines in sorted(row.items()):
        if name not in read:
            findings.append('%s:%d: %s: has a row, and the program does not read it' % (PAGE, lines[0], name))
        for line in lines[1:]:
            findings.append('%s:%d: %s: a second row, the first on line %d' % (PAGE, line, name, lines[0]))
    # A removed name is named by env.go's Prefix + "KEY", so it counts as
    # held.
    for name in sorted(EXCEPTIONS):
        if name not in read:
            findings.append('tools/doccheck/settings.py:1: %s: excepted, and the program does not hold it; take it out' % name)
        elif name in row:
            findings.append('tools/doccheck/settings.py:1: %s: excepted, and has a row; take it out' % name)
    return findings


def self_test():
    env = ('package env\n\nconst (\n\tPrefix = "MASSIMO_CUBE_"\n\tKey = Prefix + "KEY"\n\tIV = Prefix + "IV"\n'
           '\tName = Prefix + "NAME"\n\t// Old = Prefix + "OLD" is "MASSIMO_COMMENTED"\n'
           '\tContract = "MASSIMO_APP_CONTRACT_MIN"\n\tAPI = "MASSIMO_UPDATE_API"\n)\n')
    good = {
        ENV: env,
        'cmd/x/main.go': 'package main\n\nvar q = \'"\'\nvar a = os.Getenv("MASSIMO_LOG") // "MASSIMO_GONE"\n'
                         'var m = "MASSIMO_REBOOT=on is needed"\nvar u = "http://x" /* "MASSIMO_BLOCK" */\n',
        'cmd/x/main_test.go': 'package main\n\nvar t = "MASSIMO_TEST_ONLY"\n',
        'internal/testkit/k.go': 'package testkit\n\nconst s = "MASSIMO_TEST_SCALE"\n',
        PAGE: '# C\n\n| Variable | Meaning |\n|---|---|\n| `MASSIMO_LOG` | the file, as `MASSIMO_OTHER` |\n'
              '| `MASSIMO_CUBE_<SERIAL>_NAME` | a name |\n\n```\n| `MASSIMO_FENCED` | no row |\n```\n',
    }
    planted = [
        ('cmd/x/main.go', 'var b = os.Getenv("MASSIMO_PLANTED")\n', 'no row', 'cmd/x/main.go:7:'),
        (ENV, 'const P = Prefix + "PLANTED"\n', 'no row', ENV + ':12:'),
        ('cmd/x/main.go', 'var b = os.Getenv("MASSIMO_" +\n\t"PLANTED")\n', 'no row', 'cmd/x/main.go:7:'),
        ('cmd/x/main.go', 'var b = os.Getenv(env.Prefix + "PLANTED")\n', 'MASSIMO_CUBE_PLANTED: read', 'cmd/x/main.go:7:'),
        (PAGE, '\n| `MASSIMO_PLANTED` | x |\n', 'does not read it', PAGE + ':12:'),
        (PAGE, '\n| `MASSIMO_LOG` | again |\n', 'a second row', PAGE + ':12:'),
        (PAGE, '\n| `MASSIMO_UPDATE_API` | x |\n', 'has a row; take it out', 'tools/doccheck/settings.py:1:'),
    ]
    with common.decoy(), tempfile.TemporaryDirectory() as d:
        common.fixture(d, good)
        found = check(d)
        assert not found, found
        for path, plant, why, at in planted:
            full = os.path.join(d, path)
            with open(full, 'w', encoding='utf-8') as f:
                f.write(good[path] + plant)
            found = check(d)
            assert len(found) == 1 and why in found[0] and found[0].startswith(at), (plant, found)
            with open(full, 'w', encoding='utf-8') as f:
                f.write(good[path])
        # A row in an HTML comment is none, and a comment between two
        # strings joins nothing.
        with open(os.path.join(d, PAGE), 'w', encoding='utf-8') as f:
            f.write(good[PAGE].replace('| `MASSIMO_LOG` | the file, as `MASSIMO_OTHER` |',
                                       '<!--\n| `MASSIMO_LOG` | hidden |\n-->'))
        found = check(d)
        assert len(found) == 1 and 'MASSIMO_LOG: read' in found[0], found
        with open(os.path.join(d, PAGE), 'w', encoding='utf-8') as f:
            f.write(good[PAGE])
        with open(os.path.join(d, ENV), 'w', encoding='utf-8') as f:
            f.write(env.replace('\tAPI = "MASSIMO_UPDATE_API"\n', ''))
        found = check(d)
        assert len(found) == 1 and 'does not hold it' in found[0], found
    print('settings.py: self-test passed (%d planted faults)' % (len(planted) + 2))
    return 0


def main():
    p = argparse.ArgumentParser(prog='settings.py', description=__doc__,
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
