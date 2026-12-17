#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Checks an unsigned F-Droid index before sign.sh signs it (AP MobileApp
v2.0, Block 23, "Made without the key, signed with nothing else").

The index was made by a job that runs fdroidserver and its Python packages,
which should not run beside a key; this runs in the job that holds the key,
with the standard library alone, and trusts nothing the first job made. It
holds the index to what the release's signed SHA256SUMS say and to what a
client could be made to do with it:

  - entry.json names index-v2.json, with the sum and the size it has, and
    no diffs, which would name files this does not look at;
  - the index lists the one package and exactly the APKs of the list given
    (--apks: path, SHA-256, URL, whose sums sign.sh has taken from the
    releases' signed SHA256SUMS), each file there with the sum the list and
    the index name, signed by the one certificate given (--signer);
  - index-v1.json lists the same, and so does nothing else;
  - neither index names a mirror or another address than the repository's,
    and index-v1.json asks a client to install or uninstall nothing.

What is not held: the texts, the icons and the other metadata of the app,
which a bad first job can spoil but which install nothing.

usage: check-index.py --repo <dir> --apks <apks.tsv> --signer <sha256 of the app certificate>
                      --address <repository URL> [--package <name>]

Exit 0 where it holds, 1 and each finding on standard error where it does not,
2 for a wrong call.
"""

import argparse
import hashlib
import json
import os
import re
import sys

NAME_RE = re.compile(r"^[A-Za-z0-9._-]+\.apk$")
SUM_RE = re.compile(r"^[0-9a-f]{64}$")


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def load(path, errors):
    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
    except (OSError, ValueError) as e:
        errors.append("%s: %s" % (os.path.basename(path), e))
        return None
    if not isinstance(data, dict):
        errors.append("%s is no JSON object" % os.path.basename(path))
        return None
    return data


def read_list(path, errors):
    """The APK list: file name -> SHA-256, each checked against its file."""
    listed = {}
    with open(path, encoding="utf-8") as f:
        for line in f.read().splitlines():
            fields = line.split("\t")
            if len(fields) != 3:
                errors.append("apks.tsv: a line without three fields: %r" % line)
                continue
            name, total, _url = fields
            if not NAME_RE.match(name):
                errors.append("apks.tsv: %r is no APK name of the repository" % name)
            elif not SUM_RE.match(total):
                errors.append("apks.tsv: %r has no SHA-256" % name)
            elif name in listed:
                errors.append("apks.tsv: %s twice" % name)
            else:
                listed[name] = total
    return listed


def check(repo, apks, signer, address, package):
    errors = []
    listed = read_list(apks, errors)
    if not listed:
        errors.append("apks.tsv lists no APK")
    sizes = {}
    for name, total in listed.items():
        path = os.path.join(repo, name)
        if not os.path.isfile(path) or os.path.islink(path):
            errors.append("%s is not in the repository" % name)
        elif sha256(path) != total:
            errors.append("%s is not the APK the list names by its sum" % name)
        else:
            sizes[name] = os.path.getsize(path)

    entry = load(os.path.join(repo, "entry.json"), errors)
    v2 = v1 = None
    if entry is not None:
        index = entry.get("index")
        if not isinstance(index, dict) or index.get("name") != "/index-v2.json":
            errors.append("entry.json names %r, not /index-v2.json" % (index,))
        else:
            path = os.path.join(repo, "index-v2.json")
            if not os.path.isfile(path) or os.path.islink(path):
                errors.append("index-v2.json is missing")
            elif sha256(path) != index.get("sha256") or os.path.getsize(path) != index.get("size"):
                errors.append("index-v2.json is not the file entry.json names by its sum and size")
            else:
                v2 = load(path, errors)
        if entry.get("diffs") not in ({}, None):
            errors.append("entry.json names diffs, which are not checked")
    v1 = load(os.path.join(repo, "index-v1.json"), errors)

    if v2 is not None:
        repo2 = v2.get("repo")
        if not isinstance(repo2, dict) or repo2.get("address") != address or "mirrors" in repo2:
            errors.append("index-v2.json: the repository's address is not %s, or it names a mirror" % address)
        packages = v2.get("packages")
        if not isinstance(packages, dict) or list(packages) != [package]:
            errors.append("index-v2.json holds %r, not %s alone" % (list(packages) if isinstance(packages, dict) else packages, package))
        else:
            versions = packages[package].get("versions") if isinstance(packages[package], dict) else None
            found = {}
            if not isinstance(versions, dict):
                errors.append("index-v2.json has no versions")
                versions = {}
            for key, version in versions.items():
                f = version.get("file") if isinstance(version, dict) else None
                if not isinstance(f, dict) or not isinstance(f.get("name"), str) or not f["name"].startswith("/"):
                    errors.append("index-v2.json: a version without a file")
                    continue
                name = f["name"][1:]
                found[name] = f.get("sha256")
                if listed.get(name) is None or f.get("sha256") != listed[name] or key != listed[name]:
                    errors.append("index-v2.json: %s is not an APK of the list, or has another sum" % name)
                elif f.get("size") != sizes.get(name):
                    errors.append("index-v2.json: %s has another size than the file" % name)
                manifest = version.get("manifest")
                signers = manifest.get("signer") if isinstance(manifest, dict) else None
                if not isinstance(signers, dict) or signers.get("sha256") != [signer]:
                    errors.append("index-v2.json: %s is not signed by the one certificate of the app" % name)
            if set(found) != set(listed):
                errors.append("index-v2.json lists %s, the list %s" % (sorted(found), sorted(listed)))

    if v1 is not None:
        repo1 = v1.get("repo")
        if not isinstance(repo1, dict) or repo1.get("address") != address or "mirrors" in repo1:
            errors.append("index-v1.json: the repository's address is not %s, or it names a mirror" % address)
        if v1.get("requests") != {"install": [], "uninstall": []}:
            errors.append("index-v1.json asks a client to install or uninstall something")
        apps = v1.get("apps")
        if not isinstance(apps, list) or [a.get("packageName") for a in apps if isinstance(a, dict)] != [package]:
            errors.append("index-v1.json has apps other than %s" % package)
        packages = v1.get("packages")
        if not isinstance(packages, dict) or list(packages) != [package]:
            errors.append("index-v1.json holds packages other than %s" % package)
        else:
            found = {}
            for p in packages[package]:
                name = p.get("apkName") if isinstance(p, dict) else None
                found[name] = p.get("hash") if isinstance(p, dict) else None
                if (
                    listed.get(name) is None
                    or p.get("hash") != listed[name]
                    or p.get("hashType") != "sha256"
                    or p.get("packageName") != package
                    or p.get("signer") != signer
                ):
                    errors.append("index-v1.json: %s is not an APK of the list, or has another sum or signer" % name)
            if set(found) != set(listed):
                errors.append("index-v1.json lists %s, the list %s" % (sorted(found, key=str), sorted(listed)))
    return errors


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    p.add_argument("--repo", required=True)
    p.add_argument("--apks", required=True)
    p.add_argument("--signer", required=True)
    p.add_argument("--address", required=True)
    p.add_argument("--package", default="ch.metaworx.massimo")
    a = p.parse_args()
    if not SUM_RE.match(a.signer):
        print("check-index: --signer is no SHA-256", file=sys.stderr)
        return 2
    errors = check(a.repo, a.apks, a.signer, a.address, a.package)
    for e in errors:
        print("check-index: " + e, file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
