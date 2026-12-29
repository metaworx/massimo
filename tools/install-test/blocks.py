#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The Linux install blocks of the install pages, as test.sh runs them
(AP ReaderDocs, Block 15).

  blocks.py [--root DIR] --list                  the blocks and what each is for
  blocks.py [--root DIR] --out DIR --tag vX.Y.Z  the scripts of each scenario
  blocks.py --self-test                          check this script

The blocks are read from the pages themselves, never copied here: every
```bash block of PAGES, the fragment a page includes read in the fragment
(docs/fragments/_apt-sources.md), not in the generated copy. BLOCKS names
each by a text only that block holds, and says which scenario runs it or
why none does. A block no entry matches, and an entry that matches no
block or two, is a finding, so that a new or changed block is noticed.

In a block that runs, only these are replaced: <tag> and <version> by the
release under test, <name> by a user's name, the architecture by amd64.
Every other line runs as written, so a placeholder left is a finding.

A scenario is a container of its own. Its online part has the network, for
the downloads and apt; its offline part has none, and holds every line that
runs massimo, so that no server of the test reaches a LAN. Each command
keeps its page and line, which the failure names.
"""

import argparse
import os
import re
import shlex
import sys
import tempfile

PAGES = ('docs/install/linux.md', 'docs/install/debian.md')
FRAGMENT = 'docs/fragments/_apt-sources.md'
LINUX, DEBIAN = PAGES
USER = 'anna'

# (page, a text only the block holds, the scenarios that run it or None, why not)
BLOCKS = [
    (LINUX, '-listen 127.0.0.1:8099\n', ('try', 'service'), ''),
    (LINUX, 'massimo-linux-arm64 install -dry-run', ('service',), ''),
    (LINUX, 'user add <name> -role owner', ('service',), ''),
    (LINUX, 'massimo update -restart massimo.service', None, 'follows the journal and never ends'),
    (LINUX, 'massimo_<version>_arm64.deb', None, 'the same lines as in debian.md, which run'),
    (LINUX, 'massimo install -remove', ('service',), ''),
    (LINUX, 'massimo-linux-armv6 install', ('armv6',), ''),
    (LINUX, 'infomaniak.sh', None, 'a DNS account and a public name'),
    (LINUX, 'cloudflare.sh', None, 'a DNS account and a public name'),
    (LINUX, 'acme.sh $A', None, 'a certificate authority and a public name'),
    (LINUX, 'make linux-armv6', None, 'builds from the source and copies to a Pi'),
    (LINUX, 'sudo useradd --system', None, 'the files of the block before, which needs a build'),
    (LINUX, 'sudoedit /etc/massimo/env', None, 'opens an editor'),
    (LINUX, 'nmcli', None, 'the network manager of a box'),
    (LINUX, 'cube status -sn <serial>', None, 'a Cube'),
    (LINUX, 'systemctl enable --now massimo-update.path', None, 'belongs to Install by hand'),
    (LINUX, 'curl --cacert massimo-ca.crt', None, 'a server with TLS and a Cube'),
    (DEBIAN, 'apt install ./massimo_<version>_arm64.deb', ('deb',), ''),
    (DEBIAN, '/usr/bin/massimo user add', ('deb',), ''),
    (DEBIAN, 'Dpkg::Options::=--force-confold', ('apt',), ''),
    (DEBIAN, 'store downgrade -to <N>', None, 'needs an earlier release chosen by hand'),
    (DEBIAN, 'metaworx.github.io/massimo/apt', None, 'rewrites a source of the old address'),
    (FRAGMENT, 'massimo.sources', ('apt',), ''),
]
# The scenarios, each with what is checked after its blocks.
SCENARIOS = {
    'try': 'the server answers',
    'service': 'the service starts, answers and is removed',
    'armv6': 'the binary of the block is installed',
    'deb': 'the package is installed and its service starts',
    'apt': 'the package of the repository is installed and not started',
}
ORDER = {  # the blocks of a scenario, in the order the pages give them
    'try': ['-listen 127.0.0.1:8099\n'],
    'service': ['-listen 127.0.0.1:8099\n', 'massimo-linux-arm64 install -dry-run',
                'user add <name> -role owner', 'massimo install -remove'],
    'armv6': ['massimo-linux-armv6 install'],
    'deb': ['apt install ./massimo_<version>_arm64.deb', '/usr/bin/massimo user add'],
    'apt': ['massimo.sources', 'Dpkg::Options::=--force-confold'],
}
# A line that runs massimo: the rest of its block is the offline part.
RUNS = re.compile(r'(^|[;&|]\s*)(sudo\s+(-u\s+\S+\s+)?)?(\./massimo\S*|/usr/(local/)?bin/massimo|massimo)\s')
HEALTH = 'curl -fsS -o /dev/null http://127.0.0.1:8099/healthz'
WAIT = 'wait_for %s' % shlex.quote(HEALTH)


def read(root, path):
    with open(os.path.join(root, path), encoding='utf-8') as f:
        return f.read().replace('\r\n', '\n')


def bash_blocks(text):
    """(line, [command lines]) of every ```bash block: line is that of the
    first command. A block in a generated partial is left to its fragment."""
    out, block, generated = [], None, False
    for n, line in enumerate(text.split('\n'), 1):
        if line.startswith('<!-- BEGIN GENERATED PARTIAL'):
            generated = True
        elif line.startswith('<!-- END GENERATED PARTIAL'):
            generated = False
        elif generated:
            continue
        elif block is None:
            if re.match(r'\s*```bash\s*$', line):
                block = (n + 1, [], len(line) - len(line.lstrip()))
        elif line.strip() == '```':
            out.append((block[0], block[1]))
            block = None
        else:
            block[1].append(line[block[2]:] if line[:block[2]].isspace() else line)
    return out


def classify(root):
    """{(page, key): (line, lines)} of the entries of BLOCKS, and the
    findings."""
    found, findings = {}, []
    for page in PAGES + (FRAGMENT,):
        for line, lines in bash_blocks(read(root, page)):
            body = '\n'.join(lines) + '\n'
            hits = [e for e in BLOCKS if e[0] == page and e[1] in body]
            # The most particular text decides where one holds another's.
            hits = [e for e in hits if not any(e[1] != o[1] and e[1] in o[1] for o in hits)]
            if len(hits) != 1:
                findings.append('%s:%d: a bash block %s: say in tools/install-test/blocks.py (BLOCKS) which scenario runs it, or why none does'
                                % (page, line, 'no entry names' if not hits else 'two entries name'))
                continue
            key = (page, hits[0][1])
            # The same lines twice are one block, classified once.
            if key in found and found[key][1] != lines:
                findings.append('%s:%d: a second block holds %r: give each entry of BLOCKS a text of its own' % (page, line, hits[0][1]))
            found.setdefault(key, (line, lines))
    for page, key, scenarios, _ in BLOCKS:
        if (page, key) not in found:
            findings.append('%s:1: no bash block holds %r: the block was changed or removed; correct its entry in tools/install-test/blocks.py'
                            % (page, key))
    return found, findings


def substitute(line, tag):
    version = tag[1:].replace('-', '.').replace('~', '.')
    line = line.replace('<tag>', tag).replace('<version>', version).replace('<name>', USER)
    return re.sub(r'(massimo-linux-|_)(arm64|armv6)\b', r'\1amd64', line)


def commands(lines, first, tag):
    """(line number, command) with continuation lines and here-documents
    kept as one command."""
    out, i = [], 0
    while i < len(lines):
        number, cmd = first + i, lines[i]
        here = re.search(r"<<-?\s*'?(\w+)'?", cmd)
        if here:
            while i + 1 < len(lines) and lines[i] != here.group(1):
                i += 1
                cmd += '\n' + lines[i]
        else:
            while cmd.endswith('\\') and i + 1 < len(lines):
                i += 1
                cmd += '\n' + lines[i]
        i += 1
        if cmd.strip() and not cmd.lstrip().startswith('#'):
            out.append((number, substitute(cmd, tag)))
    return out


def step(page, number, cmd, run=None):
    """A command with the place it stands, which the failure names."""
    return 'at=%s\n%s\n' % (shlex.quote('%s:%d' % (page, number)), run or cmd)


def adapted(cmd):
    """What a command needs to run without a terminal or an end, the command
    itself unchanged: a server in the background until it answers, a
    password typed at a pty."""
    if re.search(r'(^|/)massimo\S* serve\b', cmd):
        return '%s &\nserver=$!\n%s\nkill "$server"\nwait "$server" || true' % (cmd, WAIT)
    if re.search(r'\buser add\b', cmd):
        return 'typed %s' % shlex.quote(cmd)
    if re.match(r'sudo systemctl start massimo\b', cmd):
        return '%s\n%s' % (cmd, WAIT)
    return cmd


CHECKS = {
    'try': '',
    'service': 'test ! -e /usr/local/bin/massimo\n! systemctl is-active -q massimo\n',
    'armv6': 'test -x /usr/local/bin/massimo\n',
    'deb': 'test -x /usr/bin/massimo\nsystemctl is-active -q massimo\n',
    'apt': 'test -x /usr/bin/massimo\n! systemctl is-active -q massimo\n'
           'test "$(dpkg-query -W -f=\'${Version}\' massimo)" = "$(cat /want-version)"\n',
}


def build(root, tag):
    """{scenario: (online script, offline script)} and the findings."""
    found, findings = classify(root)
    if findings:
        return {}, findings
    out = {}
    for scenario, keys in ORDER.items():
        online, offline, split = [], [], False
        for key in keys:
            (page, _), (first, lines) = next((k, v) for k, v in found.items() if k[1] == key)
            for number, cmd in commands(lines, first, tag):
                # The try's own download is all a later scenario takes of it.
                if scenario == 'service' and key == keys[0] and RUNS.search(cmd):
                    continue
                left = re.search(r'<[A-Za-z][\w -]*>', cmd)
                if left:
                    findings.append('%s:%d: %r keeps the placeholder %s: the test fills <tag>, <version> and <name> alone'
                                    % (page, number, cmd, left.group()))
                split = split or bool(RUNS.search(cmd))
                (offline if split else online).append(step(page, number, cmd, adapted(cmd)))
        out[scenario] = (''.join(online), ''.join(offline) + CHECKS[scenario])
    return out, findings


def self_test():
    with tempfile.TemporaryDirectory() as d:
        def page(path, text):
            os.makedirs(os.path.dirname(os.path.join(d, path)), exist_ok=True)
            with open(os.path.join(d, path), 'w', encoding='utf-8') as f:
                f.write(text)

        def pages(extra=''):
            for path in PAGES + (FRAGMENT,):
                text = '# X\n'
                for p, key, _, _ in BLOCKS:
                    if p == path:
                        text += '\n```bash\necho %s\n```\n' % key.strip('\n') if not key.endswith('\n') else '\n```bash\nrun %s```\n' % key
                if path == DEBIAN:
                    text += '<!-- BEGIN GENERATED PARTIAL x -->\n```bash\nnot read\n```\n<!-- END GENERATED PARTIAL x -->\n'
                page(path, text + (extra if path == LINUX else ''))

        pages()
        _, findings = classify(d)
        assert not findings, findings
        pages('\n```bash\nmassimo frobnicate\n```\n')
        _, findings = classify(d)
        assert len(findings) == 1 and findings[0].startswith(LINUX + ':') and 'no entry names' in findings[0], findings
        pages()
        text = read(d, DEBIAN).replace('store downgrade -to <N>', 'store shrink')
        page(DEBIAN, text)
        _, findings = classify(d)
        assert any('was changed or removed' in f for f in findings), findings
        assert substitute('a/<tag>/massimo_<version>_arm64.deb massimo-linux-armv6 <name>', 'v1.2.3-alpha.4') == \
            'a/v1.2.3-alpha.4/massimo_1.2.3.alpha.4_amd64.deb massimo-linux-amd64 ' + USER
        got = commands(['a \\', '  b', "tee <<'EOF'", '# x', 'EOF', '# no', 'c'], 10, 'v1.0.0')
        assert got == [(10, 'a \\\n  b'), (12, "tee <<'EOF'\n# x\nEOF"), (16, 'c')], got
        assert RUNS.search('sudo ./massimo-linux-amd64 install') and RUNS.search('sudo -u _massimo /usr/bin/massimo user add x')
        assert not RUNS.search('sudo apt install ./massimo_1_amd64.deb') and not RUNS.search('chmod +x massimo-linux-amd64')
    print('blocks.py: self-test passed')
    return 0


def main():
    p = argparse.ArgumentParser(prog='blocks.py', description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--root', default='.')
    p.add_argument('--list', action='store_true')
    p.add_argument('--out')
    p.add_argument('--tag')
    p.add_argument('--self-test', action='store_true')
    a = p.parse_args()
    if a.self_test:
        return self_test()
    found, findings = classify(a.root)
    if a.list:
        for page, key, scenarios, why in BLOCKS:
            if (page, key) in found:
                print('%s:%d: %s' % (page, found[(page, key)][0],
                                     'runs in ' + ', '.join(scenarios) if scenarios else 'not run: ' + why))
    if a.out and not findings:
        if not a.tag:
            p.error('--out needs --tag')
        scripts, findings = build(a.root, a.tag)
        for scenario, (online, offline) in scripts.items():
            for part, text in (('online', online), ('offline', offline)):
                with open(os.path.join(a.out, '%s.%s.sh' % (scenario, part)), 'w', encoding='utf-8') as f:
                    f.write(text)
    for f in findings:
        print(f)
    return 1 if findings else 0


if __name__ == '__main__':
    sys.exit(main())
