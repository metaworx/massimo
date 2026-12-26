#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Checks an unsigned F-Droid index before sign.sh signs it (AP MobileApp
v2.0, Blocks 23, 24 and 7, "Made without the key, signed with nothing else").

The index was made by a job that runs fdroidserver and its Python packages,
which should not run beside a key; this runs in the job that holds the key,
with the standard library alone, and trusts nothing the first job made. It
holds the index to what the release's signed SHA256SUMS say and to what a
client could be made to do with it:

  - entry.json names index-v2.json, with the sum and the size it has, and
    no diffs, which would name files this does not look at;
  - the index lists the repository's package, and the add-on
    (<package>.server) where the list holds an APK of it, no other, and
    exactly the APKs of the list given, each under the package its name
    <package>_<versionCode>.apk says, which the app's is never missing from
    (--apks: path, SHA-256, and a third field that is not read here: the URL
    of the release's asset in the numbered repository, the build in the
    rolling one; sign.sh has held the sums to the releases' signed
    SHA256SUMS), each file there with the sum the list and the index name,
    signed by the one certificate given (--signer);
  - index-v1.json lists the same, and so does nothing else;
  - neither index names a mirror or another address than the repository's,
    and index-v1.json asks a client to install or uninstall nothing.

  - each version carries the versionCode and versionName of its APK
    (--versions: file name, versionCode and versionName as aapt2 reads
    them, which sign.sh makes), and only the fields an APK alone gives it
    (no source archive, no OBB file, no preferred signer but --signer);
  - the suggested version of each package, F-Droid's CurrentVersionCode, is
    --suggested for the app and --suggested-addon for the add-on: the
    versionCode of its newest stable release (the rolling repository's:
    of the nightly build), or none while there is none: the versions of the
    package above it are marked Beta, in index-v2.json, and no
    other is, and index-v1.json names it as the suggested one (while none is
    suggested, it names the newest version and the index marks none);
  - the timestamps of entry.json and of both indexes lie at most 7 days in
    the past and at most 1 hour in the future, in milliseconds as fdroid
    update writes them: F-Droid's client takes an index as new where
    entry.json's timestamp is above the one it holds, so one dated far in the
    future would leave every later index unread, while one dated in the past
    can only be stale: the job that signs takes the index about an hour after
    it was made (it waits for the job that makes it for 3600 s at most), or up
    to a day after, where it is run again alone within the one day its
    artifact is kept; 7 days leaves room;
  - no index file is a link, and no JSON object of entry.json or an index holds a key twice
    (a reader that takes the first would see another index than the one read here).

What is not held: the texts, the icons and the other metadata of the app,
which a bad first job can spoil but which install nothing.

usage: check-index.py --repo <dir> --apks <apks.tsv> --versions <versions.tsv>
                      --suggested <versionCode or none> [--suggested-addon <versionCode or none>]
                      --signer <sha256 of the app certificate>
                      --address <repository URL> [--kind numbered|rolling] [--package <name>]

The package is the kind's (numbered: ch.metaworx.massimo, rolling:
ch.metaworx.massimo.nightly), and --package names another; the add-on's is
it with .server after it. --suggested-addon is none where it is not given.

Exit 0 where it holds, 1 and each finding on standard error where it does not,
2 for a wrong call.
"""

import argparse
import hashlib
import json
import os
import re
import sys
import time

# The app's package of each kind of repository (lib.sh's profile); the add-on
# Massimo Server's is the app's with this after it.
PACKAGES = {"numbered": "ch.metaworx.massimo", "rolling": "ch.metaworx.massimo.nightly"}
ADDON_SUFFIX = ".server"

NAME_RE = re.compile(r"^[A-Za-z0-9._-]+\.apk$")
SUM_RE = re.compile(r"^[0-9a-f]{64}$")

# A timestamp of an index is milliseconds since the epoch (fdroidserver's
# index.py writes them so). It may lie at most 7 days in the past (the job that
# signs takes the index about an hour after it was made, or up to a day after,
# where it is run again alone within its artifact's one day) and at most 1 hour
# in the future, since a client that has seen such an index takes no index as
# new that is not above it.
PAST_MS = 7 * 24 * 3600 * 1000
FUTURE_MS = 3600 * 1000

# The fields of a version in index-v2.json that fdroidserver 2.4.6 writes
# for an APK alone (index.py, convert_version), without "src", "obbMainFile"
# and "obbPatchFile", which name files besides the APK.
V2_VERSION_KEYS = {"added", "antiFeatures", "file", "manifest", "releaseChannels", "whatsNew"}

# The fields of a package in index-v1.json that fdroidserver 2.4.6 writes
# for an APK alone (update.py, scan_apk_androguard and index.py), without
# "srcname", "obbMainFile", "obbMainFileSha256", "obbPatchFile" and
# "obbPatchFileSha256".
V1_PACKAGE_KEYS = {
    "added",
    "antiFeatures",
    "apkName",
    "features",
    "hash",
    "hashType",
    "maxSdkVersion",
    "minSdkVersion",
    "nativecode",
    "packageName",
    "sig",
    "signer",
    "size",
    "targetSdkVersion",
    "uses-permission",
    "uses-permission-sdk-23",
    "versionCode",
    "versionName",
}


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def no_duplicate_keys(pairs):
    """An object that holds a key twice, at any depth: json takes the last,
    where another reader of the same file (F-Droid's client) may take the first."""
    seen = {}
    for key, value in pairs:
        if key in seen:
            raise ValueError("an object holds the key %r twice" % key)
        seen[key] = value
    return seen


def load(path, errors):
    if os.path.islink(path):
        errors.append("%s is a link" % os.path.basename(path))
        return None
    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f, object_pairs_hook=no_duplicate_keys)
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


def read_versions(path, errors):
    """The versions file: file name -> (versionCode, versionName)."""
    versions = {}
    with open(path, encoding="utf-8") as f:
        for line in f.read().splitlines():
            fields = line.split("\t")
            if len(fields) != 3 or not NAME_RE.match(fields[0]) or not re.match(r"^[0-9]+$", fields[1]):
                errors.append("versions.tsv: a line that is not an APK, its versionCode and versionName: %r" % line)
                continue
            versions[fields[0]] = (int(fields[1]), fields[2])
    return versions


def same_int(a, b):
    return type(a) is int and a == b


def fresh(what, value, now, errors):
    if type(value) is not int or value < now - PAST_MS or value > now + FUTURE_MS:
        errors.append(
            "%s is %r, not within 7 days before and 1 hour after now (%d, in milliseconds since the epoch)" % (what, value, now)
        )


def names_by_package(listed, package, errors):
    """The list's APKs by package: the app's always (an add-on alone is no
    repository), the add-on's where there are any."""
    names = {package: set(), package + ADDON_SUFFIX: set()}
    for name in listed:
        m = re.match(r"^(.+)_[0-9]+\.apk$", name)
        if m is None or m.group(1) not in names:
            errors.append("apks.tsv: %s is no APK of the repository's packages" % name)
        else:
            names[m.group(1)].add(name)
    if not names[package]:
        errors.append("apks.tsv lists no APK of %s" % package)
    return {p: n for p, n in names.items() if n or p == package}


def suggestion(package, names, apk_versions, suggested, errors):
    """What index-v1.json suggests of a package and which versions of it are
    above that: the one --suggested names, or without one the newest."""
    versions = [apk_versions[name] for name in sorted(names) if name in apk_versions]
    if suggested is None:
        return (max(code for code, _name in versions) if versions else None), None
    matches = [vname for code, vname in versions if code == suggested]
    if len(matches) != 1:
        errors.append("the suggested versionCode %d is not that of one APK of %s in the list" % (suggested, package))
        return suggested, None
    return suggested, matches[0]


def check(repo, apks, versions_file, suggested, suggested_addon, signer, address, package, now):
    errors = []
    listed = read_list(apks, errors)
    if not listed:
        errors.append("apks.tsv lists no APK")
    apk_versions = read_versions(versions_file, errors)
    if set(apk_versions) != set(listed):
        errors.append("versions.tsv names %s, the list %s" % (sorted(apk_versions), sorted(listed)))
    names_of = names_by_package(listed, package, errors)
    addon = package + ADDON_SUFFIX
    if suggested_addon is not None and addon not in names_of:
        errors.append("a suggested versionCode of %s is given, and the list holds no APK of it" % addon)
    packages_wanted = sorted(names_of)
    wanted = " and ".join(packages_wanted)
    suggestions = {
        p: suggestion(p, names_of[p], apk_versions, suggested if p == package else suggested_addon, errors)
        for p in packages_wanted
    }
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
        fresh("entry.json's timestamp", entry.get("timestamp"), now, errors)
    v1 = load(os.path.join(repo, "index-v1.json"), errors)

    if v2 is not None:
        repo2 = v2.get("repo")
        if not isinstance(repo2, dict) or repo2.get("address") != address or "mirrors" in repo2:
            errors.append("index-v2.json: the repository's address is not %s, or it names a mirror" % address)
        fresh("index-v2.json's repo.timestamp", repo2.get("timestamp") if isinstance(repo2, dict) else None, now, errors)
        packages = v2.get("packages")
        if not isinstance(packages, dict) or sorted(packages) != packages_wanted:
            alone = " alone" if len(packages_wanted) == 1 else ""
            errors.append("index-v2.json holds %r, not %s%s" % (sorted(packages) if isinstance(packages, dict) else packages, wanted, alone))
        else:
            for p in packages_wanted:
                check_v2_package(p, packages[p], names_of[p], listed, sizes, apk_versions, suggested if p == package else suggested_addon, signer, errors)

    if v1 is not None:
        repo1 = v1.get("repo")
        if not isinstance(repo1, dict) or repo1.get("address") != address or "mirrors" in repo1:
            errors.append("index-v1.json: the repository's address is not %s, or it names a mirror" % address)
        fresh("index-v1.json's repo.timestamp", repo1.get("timestamp") if isinstance(repo1, dict) else None, now, errors)
        if v1.get("requests") != {"install": [], "uninstall": []}:
            errors.append("index-v1.json asks a client to install or uninstall something")
        apps = v1.get("apps")
        if not isinstance(apps, list) or not all(isinstance(a, dict) and isinstance(a.get("packageName"), str) for a in apps) or sorted(a["packageName"] for a in apps) != packages_wanted:
            errors.append("index-v1.json has apps other than %s" % wanted)
        else:
            for app in apps:
                p = app["packageName"]
                suggested_code, suggested_name = suggestions[p]
                if app.get("suggestedVersionCode") != (None if suggested_code is None else str(suggested_code)):
                    errors.append("index-v1.json suggests the versionCode %r of %s, not %s" % (app.get("suggestedVersionCode"), p, suggested_code))
                if app.get("suggestedVersionName") != suggested_name:
                    errors.append("index-v1.json suggests the version name %r of %s, not %r" % (app.get("suggestedVersionName"), p, suggested_name))
        packages = v1.get("packages")
        if not isinstance(packages, dict) or sorted(packages) != packages_wanted:
            errors.append("index-v1.json holds packages other than %s" % wanted)
        else:
            for p in packages_wanted:
                check_v1_package(p, packages[p], names_of[p], listed, apk_versions, signer, errors)
    return errors


def check_v2_package(package, data, names, listed, sizes, apk_versions, suggested, signer, errors):
    """One package of index-v2.json: exactly the list's APKs of it."""
    metadata = data.get("metadata") if isinstance(data, dict) else None
    if isinstance(metadata, dict) and "preferredSigner" in metadata and metadata["preferredSigner"] != signer:
        errors.append("index-v2.json: the preferred signer is %r, not the one certificate of the app" % metadata["preferredSigner"])
    versions = data.get("versions") if isinstance(data, dict) else None
    found = {}
    if not isinstance(versions, dict):
        errors.append("index-v2.json has no versions of %s" % package)
        versions = {}
    for key, version in versions.items():
        f = version.get("file") if isinstance(version, dict) else None
        if not isinstance(f, dict) or not isinstance(f.get("name"), str) or not f["name"].startswith("/"):
            errors.append("index-v2.json: a version without a file")
            continue
        name = f["name"][1:]
        found[name] = f.get("sha256")
        if name not in names or listed.get(name) is None or f.get("sha256") != listed[name] or key != listed[name]:
            errors.append("index-v2.json: %s is not an APK of the list, or has another sum" % name)
        elif f.get("size") != sizes.get(name):
            errors.append("index-v2.json: %s has another size than the file" % name)
        for field in sorted(set(version) - V2_VERSION_KEYS):
            errors.append("index-v2.json: %s has the field %s, which an APK alone does not give a version" % (name, field))
        manifest = version.get("manifest")
        if not isinstance(manifest, dict):
            manifest = {}
        signers = manifest.get("signer")
        if not isinstance(signers, dict) or signers.get("sha256") != [signer]:
            errors.append("index-v2.json: %s is not signed by the one certificate of the app" % name)
        if name in apk_versions:
            code, vname = apk_versions[name]
            if not same_int(manifest.get("versionCode"), code):
                errors.append("index-v2.json: %s has the versionCode %r, the APK has %d" % (name, manifest.get("versionCode"), code))
            if manifest.get("versionName") != vname:
                errors.append("index-v2.json: %s has the versionName %r, the APK has %r" % (name, manifest.get("versionName"), vname))
            # Beta is what is above the suggested version, and nothing else.
            want = ["Beta"] if suggested is not None and code > suggested else None
            if version.get("releaseChannels") != want:
                errors.append(
                    "index-v2.json: %s has the release channels %r, where the suggested version is %s: %r"
                    % (name, version.get("releaseChannels"), "none" if suggested is None else suggested, want)
                )
    if set(found) != names:
        errors.append("index-v2.json lists %s, the list %s" % (sorted(found), sorted(names)))


def check_v1_package(package, entries, names, listed, apk_versions, signer, errors):
    """One package of index-v1.json: exactly the list's APKs of it."""
    found = {}
    if not isinstance(entries, list):
        errors.append("index-v1.json has no packages of %s" % package)
        entries = []
    for p in entries:
        name = p.get("apkName") if isinstance(p, dict) else None
        found[name] = p.get("hash") if isinstance(p, dict) else None
        if isinstance(p, dict):
            for field in sorted(set(p) - V1_PACKAGE_KEYS):
                errors.append("index-v1.json: %s has the field %s, which an APK alone does not give a package" % (name, field))
            if name in apk_versions:
                code, vname = apk_versions[name]
                if not same_int(p.get("versionCode"), code):
                    errors.append("index-v1.json: %s has the versionCode %r, the APK has %d" % (name, p.get("versionCode"), code))
                if p.get("versionName") != vname:
                    errors.append("index-v1.json: %s has the versionName %r, the APK has %r" % (name, p.get("versionName"), vname))
        if (
            name not in names
            or listed.get(name) is None
            or p.get("hash") != listed[name]
            or p.get("hashType") != "sha256"
            or p.get("packageName") != package
            or p.get("signer") != signer
        ):
            errors.append("index-v1.json: %s is not an APK of the list, or has another sum or signer" % name)
    if set(found) != names:
        errors.append("index-v1.json lists %s, the list %s" % (sorted(found, key=str), sorted(names)))


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    p.add_argument("--repo", required=True)
    p.add_argument("--apks", required=True)
    p.add_argument("--versions", required=True)
    p.add_argument("--suggested", required=True)
    p.add_argument("--suggested-addon", default="none")
    p.add_argument("--signer", required=True)
    p.add_argument("--address", required=True)
    p.add_argument("--kind", choices=sorted(PACKAGES), default="numbered")
    p.add_argument("--package")
    a = p.parse_args()
    package = a.package or PACKAGES[a.kind]
    if not SUM_RE.match(a.signer):
        print("check-index: --signer is no SHA-256", file=sys.stderr)
        return 2
    for option, value in (("--suggested", a.suggested), ("--suggested-addon", a.suggested_addon)):
        if value != "none" and not re.match(r"^[0-9]+$", value):
            print("check-index: %s is no versionCode and not none" % option, file=sys.stderr)
            return 2
    suggested = None if a.suggested == "none" else int(a.suggested)
    suggested_addon = None if a.suggested_addon == "none" else int(a.suggested_addon)
    errors = check(a.repo, a.apks, a.versions, suggested, suggested_addon, a.signer, a.address, package, int(time.time() * 1000))
    for e in errors:
        print("check-index: " + e, file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
