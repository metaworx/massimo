#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The Linux install blocks of the install pages, as test.sh runs them
(AP ReaderDocs, Block 15).

  blocks.py [--root DIR] --list                  the blocks and what each is for
  blocks.py [--root DIR] --out DIR --tag vX.Y.Z  the scripts of each scenario
  blocks.py --self-test                          check this script

The blocks are read from the pages themselves, never copied here: every
block of PAGES fenced as bash, sh, shell, console or without a language,
the fragment a page includes read in the fragment
(docs/fragments/_apt-sources.md and _service-install.md), not in the
generated copy. BLOCKS names
each by a text only that block holds, and says which scenario runs it or
why none does; a block that none runs is held by a digest of its whole
text. A finding is a block no entry names, an entry that no block or two
differing ones match, and a block that no scenario runs and that changed,
so that its reason is read again. A block that runs may change: it runs as
it then stands. Blocks of other languages (yaml, text) are not commands
and not read. links.py (tools/doccheck), which CI runs, holds the pages to
this and runs the self-test.

In a block that runs, only these are replaced: <tag> and <version> by the
release under test, <name> by a user's name, arm64 and armv6 in an asset's
name by amd64. Every other line runs as written, so a placeholder left is a
finding.

A scenario is a container of its own. Its online part has the network and
holds the block's first lines that are a download or a preparation
(ONLINE, and never PACKAGE); from the first line that is anything else on, all runs without
the network. Before the network goes, the scenario fails where massimo
runs. Each command keeps its page and line, which a failure names.
"""

import argparse
import hashlib
import os
import re
import shlex
import subprocess
import sys
import tempfile

PAGES = ('docs/install/linux.md', 'docs/install/debian.md')
APT = 'docs/fragments/_apt-sources.md'
SERVICE = 'docs/fragments/_service-install.md'
FRAGMENTS = (APT, SERVICE)
LINUX, DEBIAN = PAGES
USER = 'anna'

# (page, a text only the block holds, the scenarios that run it or None, why
# not, and for one that none runs the digest of its text)
BLOCKS = [
    (LINUX, '-listen 127.0.0.1:8099\n', ('try', 'service'), ''),
    (SERVICE, 'massimo-linux-arm64 install -dry-run', ('service',), ''),
    (LINUX, 'user add <name> -role owner', ('service',), ''),
    (LINUX, 'massimo update -restart massimo.service', None,
     'journalctl -f never ends and update needs the network and a newer release; start, stop and status could run and are not scripted', '5389e26668f8'),
    (LINUX, 'massimo_<version>_arm64.deb', None, "debian.md's download and install, which run; the digest makes a change here show", '2ea1b29c5eea'),
    (LINUX, 'massimo install -remove', ('service',), ''),
    (LINUX, 'massimo-linux-armv6 install', ('armv6',), ''),
    (LINUX, 'infomaniak.sh', None, 'a DNS account and a public name', 'b754a93b68a6'),
    (LINUX, 'cloudflare.sh', None, 'a DNS account and a public name', '95431fde77e2'),
    (LINUX, 'acme.sh $A', None, 'a certificate authority and a public name', 'a0fbe53c4552'),
    (LINUX, 'make linux-armv6', None, 'builds from the source and copies to a Pi', '72912d05540c'),
    (LINUX, 'sudo useradd --system', None, 'Install by hand: a release binary would do, not scripted', '952037a07a38'),
    (LINUX, 'sudoedit /etc/massimo/env', None, 'opens an editor', '0f0876403008'),
    (LINUX, 'nmcli', None, 'the network manager of a box', '8666ad12e617'),
    (LINUX, 'cube status -sn <serial>', None, 'the second line needs a Cube; massimo config needs none and is not scripted', 'b5a5fb86a2f8'),
    (LINUX, 'systemctl enable --now massimo-update.path', None, 'belongs to Install by hand', 'b40d9a648b1e'),
    (LINUX, 'curl --cacert massimo-ca.crt', None, 'a server with TLS and a Cube', '80f30ed1616e'),
    (DEBIAN, 'apt install ./massimo_<version>_arm64.deb', ('deb',), ''),
    (DEBIAN, '/usr/bin/massimo user add', ('deb',), ''),
    (DEBIAN, 'Dpkg::Options::=--force-confold', ('apt',), ''),
    (DEBIAN, 'store downgrade -to <N>', None, 'needs an earlier release chosen by hand', '388a2f03f63f'),
    (DEBIAN, 'metaworx.github.io/massimo/apt', None, 'no scenario has a source of the old address for the sed to rewrite; not scripted', 'a8d61a43cd70'),
    (APT, 'massimo.sources', ('apt',), ''),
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
HEALTH = 'curl -fsS -o /dev/null http://127.0.0.1:8099/healthz'
WAIT = 'wait_for %s' % shlex.quote(HEALTH)


def read(root, path):
    with open(os.path.join(root, path), encoding='utf-8') as f:
        return f.read().replace('\r\n', '\n')


# The languages of a block of commands; a block of another is data.
SHELLS = ('', 'bash', 'sh', 'shell', 'console')


def shell_blocks(text):
    """(line, [command lines]) of every fenced block of a shell or without a
    language: line is that of the first command. A block in a generated
    partial is left to its fragment."""
    out, block, generated = [], None, False
    for n, line in enumerate(text.split('\n'), 1):
        if line.startswith('<!-- BEGIN GENERATED PARTIAL'):
            generated = True
        elif line.startswith('<!-- END GENERATED PARTIAL'):
            generated = False
        elif generated:
            continue
        elif block is None:
            m = re.match(r'(\s*)(`{3,}|~{3,})\s*([^\s{`]*)', line)
            if m:
                block = (n + 1, [], len(m.group(1)), m.group(2), m.group(3).lower())
        elif line.strip().startswith(block[3]) and not line.strip().strip(block[3][0]):
            if block[4] in SHELLS:
                out.append((block[0], block[1]))
            block = None
        else:
            block[1].append(line[block[2]:] if line[:block[2]].isspace() else line)
    return out


def digest(body):
    return hashlib.sha256(body.encode('utf-8')).hexdigest()[:12]


def classify(root):
    """{(page, key): (line, lines)} of the entries of BLOCKS, and the
    findings."""
    found, findings = {}, []
    for page in PAGES + FRAGMENTS:
        try:
            text = read(root, page)
        except OSError as err:
            findings.append('%s:1: cannot be read (%s): correct PAGES in tools/install-test/blocks.py' % (page, err.strerror))
            continue
        for line, lines in shell_blocks(text):
            body = '\n'.join(lines) + '\n'
            hits = [e for e in BLOCKS if e[0] == page and e[1] in body]
            # The most particular text decides where one holds another's.
            hits = [e for e in hits if not any(e[1] != o[1] and e[1] in o[1] for o in hits)]
            if len(hits) != 1:
                findings.append('%s:%d: a block of commands %s: say in tools/install-test/blocks.py (BLOCKS) which scenario runs it, or why none does'
                                % (page, line, 'no entry names' if not hits else 'two entries name'))
                continue
            entry = hits[0]
            key = (page, entry[1])
            # The same lines twice are one block, classified once.
            if key in found and found[key][1] != lines:
                findings.append('%s:%d: a second block holds %r: give each entry of BLOCKS a text of its own' % (page, line, entry[1]))
            found.setdefault(key, (line, lines))
            if entry[2] is None and digest(body) != entry[4]:
                findings.append('%s:%d: a block that no scenario runs changed: read its reason in tools/install-test/blocks.py again, then give the entry %r the digest %s'
                                % (page, line, entry[1], digest(body)))
    for entry in BLOCKS:
        if (entry[0], entry[1]) not in found:
            findings.append('%s:1: no block holds %r: the block was changed or removed; correct its entry in tools/install-test/blocks.py'
                            % (entry[0], entry[1]))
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
    """A command with the place it stands, which a failure names. The check
    behind it catches what set -e passes over: a failing `a && b`."""
    return 'at=%s\n%s\n[ $? = 0 ] || fail %s 1\n' % (
        shlex.quote('%s:%d' % (page, number)), run or cmd, shlex.quote(cmd))


# A command that may run with the network: a download or a preparation that
# runs nothing of massimo's. Anything else runs without.
ONLINE = re.compile(r'(sudo )?(curl|sha256sum|chmod|apt|apt-get|tee) ')
# The package of the program from a file starts the service as it is
# installed, so that install runs without the network.
PACKAGE = re.compile(r'(sudo )?apt(-get)? .*\bmassimo_\S*\.deb\b')
SEPARATORS = re.compile(r'&&|\|\||;|\||&(?!&)')


def online(cmd):
    """Whether every part of the command is one of ONLINE's: a here-document
    is judged by its first line, its body being data."""
    lines = cmd.split('\n')
    text = lines[0] if '<<' in lines[0] else ' '.join(line.rstrip('\\') for line in lines)
    text = re.sub(r'\s#.*$', '', text)
    if '$(' in text or '`' in text:
        return False
    return all(ONLINE.match(part.strip() + ' ') and not PACKAGE.match(part.strip())
               for part in SEPARATORS.split(text))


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


def refuse(condition, message):
    """A check that fails where condition holds. Never `! command`: set -e
    and the ERR trap pass over an inverted command."""
    return 'if %s; then echo "FAIL: %s" >&2; exit 1; fi\n' % (condition, message)


CHECKS = {
    'try': '',
    'service': refuse('test -e /usr/local/bin/massimo', '/usr/local/bin/massimo is left after the removal')
               + refuse('systemctl is-active -q massimo', 'the service still runs after the removal'),
    'armv6': 'test -x /usr/local/bin/massimo\n',
    'deb': 'test -x /usr/bin/massimo\nsystemctl is-active -q massimo\n',
    'apt': 'test -x /usr/bin/massimo\n'
           + refuse('systemctl is-active -q massimo', 'massimo runs, where apt must not start it')
           + 'test "$(dpkg-query -W -f=\'${Version}\' massimo)" = "$(cat /want-version)"\n',
}

# What every part starts with. -E: the trap holds in a function too.
PRELUDE = r'''set -Eeuo pipefail
export DEBIAN_FRONTEND=noninteractive
export APT_CONFIG=/apt.conf
at=
fail() {
	echo "FAIL $at: \"$1\" ended with $2 against the release ${RELEASE:-}: correct the block on that line, or the release it describes" >&2
	exit "$2"
}
trap 'fail "$BASH_COMMAND" $?' ERR
wait_for() {
	for _ in $(seq 1 60); do
		if eval "$1" 2>/dev/null; then return 0; fi
		sleep 0.5
	done
	echo "not reached: $1" >&2
	return 1
}
# typed <command>: the command at a terminal, its password typed twice.
typed() {
	{ sleep 1; echo quiet-harbour-17; sleep 1; echo quiet-harbour-17; } |
		script -q -e -c "$1" /dev/null >/dev/null
}
cd "${WORK:-/root}"
'''
# Run between a scenario's two parts, while it still has the network.
GUARD = r'''set -u
if systemctl is-active -q massimo.service 2>/dev/null; then
	echo "FAIL: massimo.service runs while the container has the network" >&2
	exit 1
fi
for c in "${PROC:-/proc}"/[0-9]*/comm; do
	read -r n <"$c" 2>/dev/null || continue
	case $n in massimo*)
		echo "FAIL: a process $n runs while the container has the network" >&2
		exit 1 ;;
	esac
done
'''


def build(root, tag):
    """{scenario: (online script, offline script)} and the findings."""
    found, findings = classify(root)
    if findings:
        return {}, findings
    out = {}
    for scenario, keys in ORDER.items():
        before, after, split = [], [], False
        for key in keys:
            (page, _), (first, lines) = next((k, v) for k, v in found.items() if k[1] == key)
            for number, cmd in commands(lines, first, tag):
                # The try's own download is all a later scenario takes of it.
                if scenario == 'service' and key == keys[0] and not online(cmd):
                    continue
                left = re.search(r'<[A-Za-z][\w -]*>', cmd)
                if left:
                    findings.append('%s:%d: %r keeps the placeholder %s: the test fills <tag>, <version> and <name> alone'
                                    % (page, number, cmd, left.group()))
                split = split or not online(cmd)
                (after if split else before).append(step(page, number, cmd, adapted(cmd)))
        out[scenario] = (''.join(before), ''.join(after) + CHECKS[scenario])
    return out, findings


def bash(script, **env):
    """The script's exit code and output, run by bash."""
    run = subprocess.run(['bash'], input=script, capture_output=True, text=True, env=dict(os.environ, **env))
    return run.returncode, run.stdout + run.stderr


def self_test():
    with tempfile.TemporaryDirectory() as d:
        def page(path, text):
            os.makedirs(os.path.dirname(os.path.join(d, path)), exist_ok=True)
            with open(os.path.join(d, path), 'w', encoding='utf-8') as f:
                f.write(text)

        def body(key):
            return 'run %s' % key if key.endswith('\n') else 'echo %s\n' % key

        def pages(extra=''):
            for path in PAGES + FRAGMENTS:
                text = '# X\n'
                for p, key, *_ in BLOCKS:
                    if p == path:
                        text += '\n```bash\n%s```\n' % body(key)
                if path == DEBIAN:
                    text += '<!-- BEGIN GENERATED PARTIAL x -->\n```bash\nnot read\n```\n<!-- END GENERATED PARTIAL x -->\n'
                    text += '\n```yaml\nnot: read\n```\n'
                page(path, text + (extra if path == LINUX else ''))

        # The entries none runs hold the digests of the real pages: the
        # made-up pages get theirs.
        real = list(BLOCKS)
        BLOCKS[:] = [e if e[2] else e[:4] + (digest(body(e[1])),) for e in real]
        try:
            pages()
            _, findings = classify(d)
            assert not findings, findings
            for fence in ('```bash', '```sh', '```console', '```', '~~~shell'):
                pages('\n%s\nmassimo frobnicate\n%s\n' % (fence, fence[:3]))
                _, findings = classify(d)
                assert len(findings) == 1 and findings[0].startswith(LINUX + ':') and 'no entry names' in findings[0], (fence, findings)
            pages()
            page(DEBIAN, read(d, DEBIAN).replace('store downgrade -to <N>', 'store downgrade -to <N> -yes'))
            _, findings = classify(d)
            assert len(findings) == 1 and findings[0].startswith(DEBIAN + ':') and 'changed: read its reason' in findings[0], findings
            page(DEBIAN, read(d, DEBIAN).replace('store downgrade -to <N> -yes', 'store shrink'))
            _, findings = classify(d)
            assert any('no block holds' in f for f in findings), findings
        finally:
            BLOCKS[:] = real

        # What runs with the network, and what never does.
        for cmd in ('curl -fLO https://x/y', 'sha256sum -c SHA256SUMS', 'chmod +x massimo-linux-amd64',
                    'sudo apt install /tmp/massimo-archive-keyring.deb', 'sudo apt update && sudo apt install massimo',
                    "sudo tee /etc/x <<'EOF'\nmassimo\nEOF", 'apt-get update \\\n  -o A=B'):
            assert online(cmd), cmd
        for cmd in ('sudo systemctl start massimo', 'sudo systemctl enable --now massimo',
                    'sudo -E ./massimo-linux-amd64 install', 'MASSIMO_X=1 ./massimo-linux-amd64 serve',
                    'nohup ./massimo-linux-amd64 serve', 'sudo /root/massimo-linux-amd64 install',
                    './massimo-linux-amd64', 'sudo apt install massimo && sudo systemctl start massimo',
                    'sudo apt install ./massimo_1_amd64.deb', 'apt-get install -y /tmp/massimo_1_amd64.deb',
                    'curl -s https://x | sh', 'curl "$(./massimo version)" x', 'chmod +x a & ./a'):
            assert not online(cmd), cmd

        # A failure names the page and line, in every shape; the checks
        # fail where they must.
        fake = os.path.join(d, 'bin')
        page('bin/systemctl', '#!/bin/sh\nexit ${ACTIVE:-3}\n')
        os.chmod(os.path.join(fake, 'systemctl'), 0o755)
        env = {'PATH': fake + os.pathsep + os.environ['PATH'], 'WORK': d, 'RELEASE': 'v0'}
        for cmd in ('false', 'false && true', 'true && false', 'typed false'):
            run = cmd
            code, out = bash(PRELUDE + step('a.md', 7, cmd, run) + 'echo went on\n', **env)
            assert code != 0 and 'FAIL a.md:7:' in out and 'went on' not in out, (cmd, code, out)
        code, out = bash(PRELUDE + step('a.md', 7, 'true') + 'echo went on\n', **env)
        assert code == 0 and 'went on' in out, out
        started = refuse('systemctl is-active -q massimo', 'massimo runs')
        for text, active, want in ((started + 'test 1 = 1\n', '0', 1), (started, '3', 0)):
            code, out = bash(PRELUDE + text, ACTIVE=active, **env)
            assert code == want and ('FAIL: massimo runs' in out) == bool(want), (active, code, out)
        for name in ('apt', 'service'):
            assert not re.search(r'^\s*!', CHECKS[name], re.M), name
        proc = os.path.join(d, 'proc')
        page('proc/1/comm', 'bash\n')
        assert bash(GUARD, PROC=proc, ACTIVE='3', **env)[0] == 0
        assert bash(GUARD, PROC=proc, ACTIVE='0', **env)[0] == 1
        page('proc/2/comm', 'massimo-linux-a\n')
        code, out = bash(GUARD, PROC=proc, ACTIVE='3', **env)
        assert code == 1 and 'massimo-linux-a' in out, out

        assert substitute('a/<tag>/massimo_<version>_arm64.deb massimo-linux-armv6 <name>', 'v1.2.3-alpha.4') == \
            'a/v1.2.3-alpha.4/massimo_1.2.3.alpha.4_amd64.deb massimo-linux-amd64 ' + USER
        got = commands(['a \\', '  b', "tee <<'EOF'", '# x', 'EOF', '# no', 'c'], 10, 'v1.0.0')
        assert got == [(10, 'a \\\n  b'), (12, "tee <<'EOF'\n# x\nEOF"), (16, 'c')], got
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
        for page, key, scenarios, why, *_ in BLOCKS:
            if (page, key) in found:
                print('%s:%d: %s' % (page, found[(page, key)][0],
                                     'runs in ' + ', '.join(scenarios) if scenarios else 'not run: ' + why))
    if a.out and not findings:
        if not a.tag:
            p.error('--out needs --tag')
        scripts, findings = build(a.root, a.tag)
        for name, text in (('prelude', PRELUDE), ('guard', GUARD)):
            with open(os.path.join(a.out, name + '.sh'), 'w', encoding='utf-8') as f:
                f.write(text)
        for scenario, parts in scripts.items():
            for part, text in zip(('online', 'offline'), parts):
                with open(os.path.join(a.out, '%s.%s.sh' % (scenario, part)), 'w', encoding='utf-8') as f:
                    f.write(text)
    for f in findings:
        print(f)
    return 1 if findings else 0


if __name__ == '__main__':
    sys.exit(main())
