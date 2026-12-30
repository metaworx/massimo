#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Builds the project's site, https://massimo.metaworx.ch (packaging/README.md,
# "The site"), without a key: the apt repository under apt/, the F-Droid
# repository under fdroid/repo/ with its page fdroid/ and the page at its
# address, fdroid/repo/index.html, the rolling F-Droid repository of the nightly
# app under fdroid/rolling/repo/ with its page at its address and its part of
# the page fdroid/, the pages of packaging/site at the root, and the documentation of every channel under
# docs/<channel>/, made by site.py with the guidelines' md_html.py.
# site.yml runs it for every run of release.yml; make site,
# packaging/apt/test.sh and packaging/fdroid/test.sh run it too. The site has
# no state: every run builds all of it again.
set -euo pipefail

usage() {
	cat >&2 <<'EOF'
usage: build.sh --out <dir> (--apt <dir> | --apt-index <file|newest> | --no-apt)
                (--fdroid <dir> | --fdroid-index <file|newest> | --no-fdroid)
                [--fdroid-cert <pem>] [--fdroid-qr <svg>]
                [--fdroid-rolling <dir> | --fdroid-rolling-index <file|newest>]
                [--fdroid-rolling-cert <pem>] [--fdroid-rolling-qr <svg>]
                [--rolling-index <flavour>=<file>... | --no-rolling]
                [--ref <channel>=<git ref>... | --no-docs] [--strict <channel>] [--repo <owner/name>]

  --out <dir>          the site; it must not exist yet
  --apt <dir>          the numbered suites as publish.sh built them, copied as they are
  --apt-index <file>   the signed index of a release (massimo-apt-index.tar.gz),
                       its pool fetched by pool.tsv and every package checked by its sum;
                       "newest" takes it from the version tag's release whose index was made last
  --rolling-index <f>=<file>
                       the signed index of the rolling suite <f>, repeatable; default the one
                       of each rolling release there is, release/devel and release/nightly.
                       A rolling index that is missing or does not check out leaves its
                       suite out, with a warning: a failed rolling build takes no site offline
  --no-rolling         no rolling suites
  --no-apt             no apt repository: the pages and docs alone, never to be deployed
  --fdroid <dir>       the signed F-Droid repository as sign.sh made it (its fdroid/repo, the APKs in it),
                       checked as an index's tarball is (the files sign.sh writes, the jars, the signed index
                       against every APK and image), and copied as it is to fdroid/repo/; it holds the app and,
                       where a release carries it, the add-on Massimo Server (<app's id>.server)
  --fdroid-index <f>   the signed index of a release (massimo-fdroid-index.tar.gz), checked, its APKs
                       fetched by apks.tsv, which must name the APKs of the signed index one for one,
                       and every one checked by the sum the index names; "newest" takes it from the version tag's
                       release whose index was made last (the index asset's time, not the highest version:
                       F-Droid's app leaves aside an index not newer than the one it has seen). Where no
                       release carries one the site is built without the repository and the exit is 0,
                       since there is nothing to take offline; one that is carried and cannot be had or does
                       not check out fails the build
  --no-fdroid          no F-Droid repository, none of the rolling one either: never to be deployed
  --fdroid-cert <pem>  the repository's certificate (default app/android/signing/fdroid-cert.pem): the jars
                       of the repository must be signed by it, and the page /fdroid/, which a site with the
                       repository has, shows its SHA-256 fingerprint; a site that holds the repository
                       fails without it
  --fdroid-qr <svg>    the page's QR code, drawn once (default packaging/site/fdroid-qr.svg); the page needs it
  --fdroid-rolling <d> the rolling F-Droid repository (the nightly app: its fdroid/repo as sign.sh --kind rolling made it,
                       the APKs in it), checked as the numbered one is, under the rolling profile (its certificate, its package
                       ch.metaworx.massimo.nightly and that app's add-on), and copied to fdroid/rolling/repo/
  --fdroid-rolling-index <f>
                       the signed index of a rolling release (massimo-fdroid-rolling-index.tar.gz), checked the same way, its
                       APKs inside it and held to apks.tsv and to the signed index one for one, no network; "newest" takes
                       the index made last of release/nightly and release/devel. Without one of the two rolling options the
                       site has no rolling repository. A rolling repository that is missing or has a fault of any kind (no
                       release yet, no asset, a check that fails, no certificate committed yet, no numbered repository on
                       the site) is left out with a ::warning:: line and does not change the exit status, as a rolling apt
                       suite is left out: a faulty rolling build takes no site offline. The one exit of 1: the rolling
                       certificate is committed and its QR code is not
  --fdroid-rolling-cert <pem>
                       the rolling repository's certificate (default app/android/signing/fdroid-rolling-cert.pem): its jars
                       must be signed by it, and the page /fdroid/ shows its SHA-256 fingerprint
  --fdroid-rolling-qr <svg>
                       the rolling repository's QR code, drawn once (default packaging/site/fdroid-rolling-qr.svg)
  --ref <ch>=<ref>     the docs of channel <ch> from <ref>, repeatable; default every
                       release/<channel> branch or tag of origin there is, and main=origin/main
  --no-docs            no documentation: the apt repository and the pages alone (the shell tests); the home's
                       links into docs/ lead nowhere: never to be deployed
  --strict <ch>        fail where a document under docs/ of <ch> is missing from
                       docs/fragments/_documents.md and not left unlisted by site.py
                       (default main)
  --repo <o/n>         the GitHub repository (default metaworx/massimo)

A site that holds the F-Droid repository needs the JDK's jarsigner and keytool (JDK 17 or later) on the PATH.
Exit 0 built, 1 failed, 2 usage, 3 no release carries an apt index (nothing written).
EOF
	exit 2
}

root=$(cd "$(dirname "$0")/../.." && pwd)
# The one form of an APK's address and of a numbered tag, as publish.sh writes
# them and sign.sh accepts them.
# shellcheck source=packaging/fdroid/lib.sh
. "$root/packaging/fdroid/lib.sh"
out=""
apt_dir=""
apt_index=""
no_apt=0
fdroid_dir=""
fdroid_index=""
no_fdroid=0
fdroid_cert=""
fdroid_qr=""
fdroid_rolling_dir=""
fdroid_rolling_index=""
fdroid_rolling_cert=""
fdroid_rolling_qr=""
no_rolling=0
rolling_indexes=()
no_docs=0
refs=()
strict=main
repo=metaworx/massimo
while [ $# -gt 0 ]; do
	case "$1" in
	--out) out=$2; shift 2 ;;
	--apt) apt_dir=$2; shift 2 ;;
	--apt-index) apt_index=$2; shift 2 ;;
	--no-apt) no_apt=1; shift ;;
	--fdroid) fdroid_dir=$2; shift 2 ;;
	--fdroid-index) fdroid_index=$2; shift 2 ;;
	--no-fdroid) no_fdroid=1; shift ;;
	--fdroid-cert) fdroid_cert=$2; shift 2 ;;
	--fdroid-qr) fdroid_qr=$2; shift 2 ;;
	--fdroid-rolling) fdroid_rolling_dir=$2; shift 2 ;;
	--fdroid-rolling-index) fdroid_rolling_index=$2; shift 2 ;;
	--fdroid-rolling-cert) fdroid_rolling_cert=$2; shift 2 ;;
	--fdroid-rolling-qr) fdroid_rolling_qr=$2; shift 2 ;;
	--rolling-index) rolling_indexes+=("$2"); shift 2 ;;
	--no-rolling) no_rolling=1; shift ;;
	--ref) refs+=("$2"); shift 2 ;;
	--no-docs) no_docs=1; shift ;;
	--strict) strict=$2; shift 2 ;;
	--repo) repo=$2; shift 2 ;;
	-h | --help) usage ;;
	*) echo "build.sh: unknown argument $1" >&2; usage ;;
	esac
done
modes=$(( (${#apt_dir} > 0) + (${#apt_index} > 0) + no_apt ))
fdroid_modes=$(( (${#fdroid_dir} > 0) + (${#fdroid_index} > 0) + no_fdroid ))
if [ -z "$out" ] || [ "$modes" -ne 1 ] || [ "$fdroid_modes" -ne 1 ] || { [ "$no_docs" = 1 ] && [ ${#refs[@]} -gt 0 ]; } ||
	{ [ "$no_rolling" = 1 ] && [ ${#rolling_indexes[@]} -gt 0 ]; } ||
	{ [ -n "$fdroid_rolling_dir" ] && [ -n "$fdroid_rolling_index" ]; } ||
	{ [ "$no_fdroid" = 1 ] && { [ -n "$fdroid_rolling_dir" ] || [ -n "$fdroid_rolling_index" ]; }; }; then
	usage
fi
if [ -e "$out" ]; then
	echo "build.sh: $out exists" >&2
	exit 2
fi
fdroid_cert=${fdroid_cert:-$root/app/android/signing/fdroid-cert.pem}
fdroid_qr=${fdroid_qr:-$root/packaging/site/fdroid-qr.svg}
fdroid_rolling_cert=${fdroid_rolling_cert:-$root/app/android/signing/fdroid-rolling-cert.pem}
fdroid_rolling_qr=${fdroid_rolling_qr:-$root/packaging/site/fdroid-rolling-qr.svg}
md_html=$root/GUIDELINES/shared/tools/md_html.py
[ "$no_docs" = 1 ] || [ -f "$md_html" ] || {
	echo "build.sh: no $md_html (the guidelines submodule)" >&2
	exit 1
}
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
mkdir -p "$work/site"
site=$work/site

# unpack_index puts an index's apt/ under <dir>, its pool fetched by
# pool.tsv and every package checked by its sum; it fails, saying why, on
# anything that does not check out.
unpack_index() { # <index tarball> <dir>
	local index=$1 dir=$2 path sum url
	mkdir -p "$dir"
	tar -C "$dir" -xzf "$index" apt || return 1
	[ -s "$dir/apt/pool.tsv" ] || {
		echo "build.sh: $index has no apt/pool.tsv" >&2
		return 1
	}
	while IFS=$'\t' read -r path sum url; do
		case "$path" in
		pool/*.deb) ;;
		*) echo "build.sh: pool.tsv names $path, outside the pool" >&2; return 1 ;;
		esac
		case "$path" in *..*) echo "build.sh: pool.tsv names $path" >&2; return 1 ;; esac
		if [ "$url" != included ]; then
			mkdir -p "$dir/apt/$(dirname "$path")"
			curl -fsSL --retry 3 -o "$dir/apt/$path" "$url" || {
				echo "build.sh: $path not fetched from $url" >&2
				return 1
			}
		fi
		[ "$(sha256sum "$dir/apt/$path" | cut -d' ' -f1)" = "$sum" ] || {
			echo "build.sh: $path is not the package the signed index names" >&2
			return 1
		}
	done <"$dir/apt/pool.tsv"
	rm "$dir/apt/pool.tsv"
}

# release_index downloads the index a release carries into <dir>, and
# prints its path; it prints nothing where the release has none.
release_index() { # <tag> <dir>
	local names
	# A failed gh is an error (the build fails); a release without the
	# asset is not.
	names=$(gh release view "$1" --repo "$repo" --json assets --jq '.assets[].name') || {
		echo "build.sh: the assets of $1 not listed" >&2
		return 1
	}
	if printf '%s\n' "$names" | grep -qx massimo-apt-index.tar.gz; then
		mkdir -p "$2"
		gh release download "$1" --repo "$repo" --pattern massimo-apt-index.tar.gz --dir "$2" &&
			printf '%s\n' "$2/massimo-apt-index.tar.gz"
	fi
}

# cert_sha256 prints the SHA-256 of a PEM certificate's DER form in lower
# case, the way apksigner and keytool name a signer; it fails on a file
# that is no certificate.
cert_sha256() { # <pem>
	local sum
	sum=$(openssl x509 -in "$1" -outform DER 2>/dev/null | sha256sum | cut -d' ' -f1) || return 1
	printf '%s\n' "$sum"
}

# The JDK's tools are read in English: what a check looks for in their output,
# "jar verified." and "Signer #1:", is not said so under another locale.
jdk_en=(-J-Duser.language=en -J-Duser.country=US)

# jar_signer prints the SHA-256 of the one signer of a jar, as keytool reads it
# from what Java has verified: the signature of a jar is a signature file and
# the block beside it, which Java pairs by name without regard to case, and a
# block that no signature file goes with is not a signer. It fails where the
# jar has not exactly one signer with one certificate. The file names in the jar
# are not read here: that the jar holds nothing but its signature is jar_holds'.
jar_signer() { # <jar>
	local report sums
	report=$(keytool "${jdk_en[@]}" -printcert -jarfile "$1" 2>&1) || return 1
	[ "$(grep -c '^Signer #[0-9]*:' <<<"$report")" = 1 ] || return 1
	sums=$(sed -n 's/^[[:space:]]*SHA256: //p' <<<"$report" | fd_hex)
	[ "$(grep -c . <<<"$sums")" = 1 ] || return 1
	printf '%s\n' "$sums"
}

# jar_verified says whether jarsigner finds a jar's signature valid: its
# exit status is 0 and it says "jar verified." The certificate is
# self-signed, so no chain is asked for (no -strict). With a second argument,
# "sha1", the one rule that disables SHA1 is lifted for the call: index-v1.jar
# is signed with SHA1 digests and SHA1withRSA, for the clients that read the old
# index, and jarsigner holds that to be weak and disabled, as it is, and still
# exits 0, saying the jar "will be treated as unsigned"; with the rule lifted
# the line is the verdict. entry.jar is signed with SHA-256 and is held to the
# JDK's own rules. The report is read whole, not piped into grep -q, which ends
# jarsigner while it writes.
jar_verified() { # <jar> [sha1]
	local report
	local -a lift=()
	if [ "${2:-}" = sha1 ]; then
		printf 'jdk.jar.disabledAlgorithms=MD2, MD5, RSA keySize < 1024, DSA keySize < 1024\n' >"$work/jar.security"
		lift=(-J-Djava.security.properties="$work/jar.security")
	fi
	report=$(jarsigner "${jdk_en[@]}" "${lift[@]}" -verify "$1" 2>&1) || return 1
	grep -qx 'jar verified\.' <<<"$report"
}

# jar_holds says whether a jar is one plain archive that holds the file <name>
# exactly as <file> is, and nothing else but the files of one signature in
# META-INF/: MANIFEST.MF, one <N>.SF and the one block <N>.RSA, <N>.DSA or <N>.EC
# that goes with it, each named in capitals as the JDK and apksigner write them.
# Any other member refuses, whatever its case: Java reads signature files
# without regard to it.
# One plain archive means: the file begins with a local file header and ends
# with the 22 bytes of the end-of-archive record, no comment after them; the
# central directory ends where that record begins and starts where the record
# says, so no bytes lie before the first entry; and zip64 is not used (these
# jars are small). Java and Python look for the archive in a file by different
# rules, and a file that holds a second archive in its comment, or bytes before
# the first entry, can show each of them another one. Where the file is one
# plain archive, the archive Java verified is the one Python reads.
jar_holds() { # <jar> <file> <name>
	python3 -I - "$1" "$2" "$3" <<'PY'
import re
import struct
import sys
import zipfile

jar, path, name = sys.argv[1:4]
with open(jar, "rb") as f:
    raw = f.read()
if raw[:4] != b"PK\x03\x04" or raw[-22:-18] != b"PK\x05\x06" or raw[-2:] != b"\0\0" or raw[-42:-38] == b"PK\x06\x07":
    sys.exit(1)
disk, start_disk, here, total, cd_size, cd_offset = struct.unpack("<HHHHII", raw[-18:-2])
if disk or start_disk or here != total or cd_offset + cd_size != len(raw) - 22:
    sys.exit(1)
with zipfile.ZipFile(jar) as z:
    if z.start_dir != cd_offset or len(z.infolist()) != total:
        sys.exit(1)
    names = z.namelist()
    meta = sorted(n for n in names if n.startswith("META-INF/"))
    content = [n for n in names if not n.startswith("META-INF/")]
    if content != [name] or z.read(name) != open(path, "rb").read():
        sys.exit(1)
    stems = [m.group(1) for m in (re.fullmatch(r"META-INF/([A-Za-z0-9_-]+)\.SF", n) for n in meta) if m]
    blocks = [m.group(1) for m in (re.fullmatch(r"META-INF/([A-Za-z0-9_-]+)\.(RSA|DSA|EC)", n) for n in meta) if m]
    if len(meta) != 3 or "META-INF/MANIFEST.MF" not in meta or len(stems) != 1 or blocks != stems:
        sys.exit(1)
PY
}

# index_apks says whether index-v2.json is the file the repository's
# entry.json names, by its SHA-256 and its size, and prints the APKs it lists,
# each a name and its SHA-256 on a line (packages, versions, file). entry.json
# is what entry.jar signs, so the sums are the signed ones. The packages of
# the repository's profile, the app ($FD_PACKAGE) and, or not, its add-on
# ($FD_ADDON_PACKAGE), are the only ones either index lists, and index-v1.json,
# which the other jar signs and nothing here ties to index-v2.json, lists the
# same ones: an index of one package (made before the add-on, or with no add-on
# release) and one of two are both served.
index_apks() { # <repository directory>
	python3 -I - "$1" "$FD_PACKAGE" "$FD_ADDON_PACKAGE" <<'PY'
import hashlib
import json
import re
import sys

repo, app, addon = sys.argv[1:4]


def fail(message):
    print("build.sh: " + message, file=sys.stderr)
    sys.exit(1)


try:
    with open(repo + "/entry.json", encoding="utf-8") as f:
        entry = json.load(f)
    with open(repo + "/index-v2.json", "rb") as f:
        raw = f.read()
    index = json.loads(raw)
except (OSError, ValueError) as e:
    fail("entry.json or index-v2.json of the F-Droid repository is not read: %s" % e)
named = entry.get("index") if isinstance(entry, dict) else None
if not isinstance(named, dict) or named.get("name") != "/index-v2.json":
    fail("entry.json does not name /index-v2.json as the index")
if hashlib.sha256(raw).hexdigest() != named.get("sha256") or len(raw) != named.get("size"):
    fail("index-v2.json is not the file the signed entry.json names (its SHA-256 or its size differs)")
packages = index.get("packages") if isinstance(index, dict) else None
if not isinstance(packages, dict):
    fail("index-v2.json lists no packages")
wanted = set(packages)
if wanted not in ({app}, {app, addon}):
    fail("index-v2.json lists the packages %s, not %s alone or with %s" % (", ".join(sorted(packages)) or "none", app, addon))
try:
    with open(repo + "/index-v1.json", encoding="utf-8") as f:
        v1 = json.load(f)
except (OSError, ValueError) as e:
    fail("index-v1.json of the F-Droid repository is not read: %s" % e)
v1_apps = v1.get("apps") if isinstance(v1, dict) else None
v1_packages = v1.get("packages") if isinstance(v1, dict) else None
v1_names = [a.get("packageName") if isinstance(a, dict) else None for a in v1_apps] if isinstance(v1_apps, list) else None
if v1_names is None or not isinstance(v1_packages, dict) or set(v1_packages) != wanted or \
        not all(isinstance(n, str) for n in v1_names) or sorted(v1_names) != sorted(wanted):
    if wanted == {app}:
        fail("index-v1.json does not list the package %s alone" % app)
    fail("index-v1.json does not list the packages %s and %s, as index-v2.json does" % (app, addon))
apks = {}
for package in packages.values():
    versions = package.get("versions") if isinstance(package, dict) else None
    if not isinstance(versions, dict):
        fail("index-v2.json has a package without versions")
    for version in versions.values():
        f = version.get("file") if isinstance(version, dict) else None
        name = f.get("name") if isinstance(f, dict) else None
        total = f.get("sha256") if isinstance(f, dict) else None
        if not isinstance(name, str) or not re.fullmatch(r"/[A-Za-z0-9._-]+\.apk", name) or not isinstance(total, str) or not re.fullmatch(r"[0-9a-f]{64}", total):
            fail("index-v2.json lists a file that is no APK of the repository, or has no SHA-256")
        if name[1:] in apks:
            fail("index-v2.json lists %s twice" % name[1:])
        apks[name[1:]] = total
if not apks:
    fail("index-v2.json lists no APK")
for name in sorted(apks):
    print("%s\t%s" % (name, apks[name]))
PY
}

# check_images says, and fails, where an image of a repository is not one the
# signed index stands for. index-v2.json (which entry.json, and so the jar,
# vouches for) names each image it refers to with its SHA-256 and size: an
# image of that name must be that file. The files that no sum names are the
# ones fdroid update makes besides, and these, and no others, are let through:
# the launcher icon of each version's APK, in icons/ and in each icons-<density>/
# as <package>.<versionCode>.png, for the clients of the old index, where the
# versionCode is one of a version of that package the index lists (no sum exists for these, so
# the bytes are not held, but the file is a PNG, by its first eight bytes, and at
# most 2 MiB); and a copy of an image of the index under the package's own
# directory, as fdroid update leaves the plain name beside the one with the hash
# in it, by its bytes. An image the index does not name and these do not cover
# refuses the repository, as does one whose bytes differ.
# The images the index names and the directory lacks are not asked for: sign.sh
# does not pass on the names fdroid update makes with "=" in them.
check_images() { # <repository directory>
	python3 -I - "$1" "$FD_PACKAGE" "$FD_ADDON_PACKAGE" <<'PY'
import hashlib
import json
import os
import re
import sys

repo, app, addon = sys.argv[1:4]


def fail(message):
    print("build.sh: " + message, file=sys.stderr)
    sys.exit(1)


with open(repo + "/index-v2.json", encoding="utf-8") as f:
    index = json.load(f)
listed = {}
# the versionCodes of each package's versions
codes = {app: set(), addon: set()}


def walk(o):
    if isinstance(o, dict):
        name, total, size = o.get("name"), o.get("sha256"), o.get("size")
        if isinstance(name, str) and name.startswith("/") and not name.endswith(".apk") and isinstance(total, str) and re.fullmatch(r"[0-9a-f]{64}", total) and isinstance(size, int):
            if listed.setdefault(name, (total, size)) != (total, size):
                fail("index-v2.json names %s with two different sums" % name)
        for v in o.values():
            walk(v)
    elif isinstance(o, list):
        for v in o:
            walk(v)


walk(index)
for package, p in index.get("packages", {}).items():
    for v in p.get("versions", {}).values():
        code = v.get("manifest", {}).get("versionCode")
        if isinstance(code, int):
            codes.setdefault(package, set()).add(code)
sums = {total for total, _ in listed.values()}
own = re.compile(r"icons(-[0-9]+)?/(" + re.escape(app) + "|" + re.escape(addon) + r")\.([0-9]+)\.png")
for top, dirs, files in os.walk(repo):
    if top == repo:
        continue
    for f in files:
        path = os.path.join(top, f)
        rel = os.path.relpath(path, repo).replace(os.sep, "/")
        with open(path, "rb") as g:
            raw = g.read()
        total = hashlib.sha256(raw).hexdigest()
        want = listed.get("/" + rel)
        if want is not None:
            if want != (total, len(raw)):
                fail("%s is not the image the signed index names (its SHA-256 or its size differs)" % rel)
            continue
        m = own.fullmatch(rel)
        if m and int(m.group(3)) in codes.get(m.group(2), ()):
            if not raw.startswith(b"\x89PNG\r\n\x1a\n") or len(raw) > 2 * 1024 * 1024:
                fail("%s is not a PNG of at most 2 MiB, which a launcher icon of the index's versions is" % rel)
            continue
        if rel.startswith((app + "/", addon + "/")) and total in sums:
            continue
        fail("%s is an image that the signed index does not name" % rel)
PY
}

# check_fdroid says, and fails, where a directory is not an F-Droid
# repository the site can serve: the five index files, nothing but files and
# the files sign.sh writes into a repository (fdroid_layout), the repository's
# certificate, which must exist, and both jars checked against it: jarsigner
# verifies each signature, keytool reads the jar's one signer from what Java
# verified and it is the certificate, and the jar is one plain archive that
# holds the JSON file beside it, byte for byte, and nothing else; then index-v2.json is the file
# entry.json names, by sum and size, and every image is one the signed index
# names (check_images). With the second argument, "apks", the directory holds
# the APKs too: one or more, each the sum the index names, and no other. It
# leaves the APKs the index lists, a name and a SHA-256 on a line, in
# $work/index-apks.tsv.
check_fdroid() { # <repository directory> [apks]
	local dir=$1 with_apks=${2:-} f want got apk name lift
	local -A index_sum=() seen=()
	for f in entry.json entry.jar index-v1.json index-v1.jar index-v2.json; do
		[ -s "$dir/$f" ] || {
			echo "build.sh: the F-Droid repository has no $f" >&2
			return 1
		}
	done
	if [ -n "$(find "$dir" ! -type f ! -type d -print -quit)" ]; then
		echo "build.sh: the F-Droid repository holds something that is no file" >&2
		return 1
	fi
	if [ -n "$with_apks" ]; then
		[ -n "$(find "$dir" -maxdepth 1 -name '*.apk' -print -quit)" ] || {
			echo "build.sh: the F-Droid repository holds no APK" >&2
			return 1
		}
	fi
	[ -f "$fdroid_cert" ] || {
		echo "build.sh: $fdroid_cert does not exist: a site that serves the F-Droid repository needs the certificate its jars are checked against" >&2
		return 1
	}
	want=$(cert_sha256 "$fdroid_cert") || {
		echo "build.sh: $fdroid_cert is no certificate" >&2
		return 1
	}
	for f in jarsigner keytool; do
		command -v "$f" >/dev/null || {
			echo "build.sh: $f is not on the PATH, so the jars of the F-Droid repository cannot be verified (it is the JDK's; JDK 17 or later)" >&2
			return 1
		}
	done
	fdroid_layout dir "$dir" ${with_apks:+apks} || return 1
	for f in entry index-v1; do
		lift=""
		if [ "$f" = index-v1 ]; then
			lift=sha1
		fi
		jar_verified "$dir/$f.jar" "$lift" || {
			echo "build.sh: $f.jar does not verify (jarsigner -verify)" >&2
			return 1
		}
		got=$(jar_signer "$dir/$f.jar") || got=""
		[ "$got" = "$want" ] || {
			echo "build.sh: $f.jar is not signed by $fdroid_cert (its signer is ${got:-none}, not $want)" >&2
			return 1
		}
		jar_holds "$dir/$f.jar" "$dir/$f.json" "$f.json" || {
			echo "build.sh: $f.jar does not hold the $f.json beside it, byte for byte, and nothing else but one signature, in one plain archive" >&2
			return 1
		}
	done
	index_apks "$dir" >"$work/index-apks.tsv" || return 1
	check_images "$dir" || return 1
	[ -n "$with_apks" ] || return 0
	while IFS=$'\t' read -r name total; do
		index_sum[$name]=$total
	done <"$work/index-apks.tsv"
	for apk in "$dir"/*.apk; do
		name=${apk##*/}
		[ -n "${index_sum[$name]:-}" ] || {
			echo "build.sh: the F-Droid repository holds $name, which the signed index does not list" >&2
			return 1
		}
		[ "$(sha256sum "$apk" | cut -d' ' -f1)" = "${index_sum[$name]}" ] || {
			echo "build.sh: $name is not the APK the signed index names" >&2
			return 1
		}
		seen[$name]=1
	done
	for name in "${!index_sum[@]}"; do
		[ -n "${seen[$name]:-}" ] || {
			echo "build.sh: the signed index lists $name, which the F-Droid repository does not hold" >&2
			return 1
		}
	done
}

# fdroid_layout says whether an index tarball, or a repository directory, holds
# nothing but what sign.sh writes, and says what it holds otherwise. Of a
# tarball (tar <file>), which it reads before anything is extracted: the
# directory fdroid/ with apks.tsv and repo/, and in repo/ what a directory
# holds, plain files and directories alone, and no APK, which apks.tsv lists.
# Of a directory (dir <directory> [apks]): the five index files and the images
# (PNG and JPEG under icons*/ and the packages' directories, in the directories
# sign.sh copies them from), and with "apks" the APKs, plain files at the top
# and nowhere else. A tarball with "apks" (tar <file> apks) is held to the same,
# the APKs in repo/ in it: the rolling repository's index holds them (sign.sh
# --kind rolling), and a numbered one does not, which refuses an APK there.
fdroid_layout() { # tar <index tarball> [apks] | dir <repository directory> [apks]
	python3 -I - "$@" "$FD_PACKAGE" "$FD_ADDON_PACKAGE" <<'PY'
import os
import re
import sys
import tarfile

mode, path = sys.argv[1:3]
app, addon = sys.argv[-2:]
apks_ok = len(sys.argv) > 5 and sys.argv[3] == "apks"
SUB = r"(icons(-[0-9]+)?|" + re.escape(app) + "|" + re.escape(addon) + ")"
REPO_DIRS = re.compile(SUB + r"(/[A-Za-z0-9._-]+)*")
REPO_FILES = [
    re.compile(r"entry\.json|entry\.jar|index-v1\.json|index-v1\.jar|index-v2\.json"),
    re.compile(SUB + r"/[A-Za-z0-9._/-]+\.(png|jpg|jpeg)"),
]
APK = re.compile(r"[A-Za-z0-9._-]+\.apk")


def fail(message):
    print("build.sh: " + message, file=sys.stderr)
    sys.exit(1)


def allowed(rel, is_dir):
    """Whether sign.sh writes rel (relative to the repository) as a file or a directory."""
    if ".." in rel.split("/"):
        return False
    if is_dir:
        return REPO_DIRS.fullmatch(rel) is not None
    if apks_ok and APK.fullmatch(rel):
        return True
    return any(p.fullmatch(rel) for p in REPO_FILES)


if mode == "tar":
    try:
        with tarfile.open(path, "r:gz") as t:
            members = t.getmembers()
    except (OSError, tarfile.TarError) as e:
        fail("%s is no tarball: %s" % (path, e))
    for m in members:
        if not (m.isfile() or m.isdir()):
            fail("%s holds something that is no file (%s)" % (path, m.name))
        if m.name.endswith(".apk") and not apks_ok:
            fail("%s holds APKs, which it only lists (%s)" % (path, m.name))
        if m.name in ("fdroid", "fdroid/repo") and m.isdir() or m.name == "fdroid/apks.tsv" and m.isfile():
            continue
        if not m.name.startswith("fdroid/repo/") or not allowed(m.name[len("fdroid/repo/"):], m.isdir()):
            fail("%s holds %s, which sign.sh does not write into an index" % (path, m.name))
else:
    for top, dirs, files in os.walk(path):
        for name in dirs + files:
            full = os.path.join(top, name)
            rel = os.path.relpath(full, path).replace(os.sep, "/")
            if os.path.islink(full) or not (os.path.isfile(full) or os.path.isdir(full)):
                fail("the F-Droid repository holds something that is no file (%s)" % rel)
            if not allowed(rel, os.path.isdir(full)):
                fail("the F-Droid repository holds %s, which sign.sh does not write into a repository" % rel)
PY
}

# unpack_fdroid puts an index's fdroid/repo under <dir>, its APKs fetched by
# apks.tsv; it fails, saying why, on anything that does not check out. The
# repository is checked first (check_fdroid: the signatures, the index files
# against each other), and then apks.tsv is held to the signed index, one APK
# for one: the same names, each once, the same sums. An APK is fetched from the
# one address a release's APK of its package has (lib.sh's fd_asset_url: this
# repository's release, a numbered tag, massimo-android.apk or, for the add-on,
# massimo-server-android.apk), over https alone, redirects
# included, and checked against the sum the index names. apks.tsv is beside
# repo/, not in it, and so stays out of the site.
# Under the rolling profile (fd_profile rolling) the index holds its APKs, no
# release's address keeps one good (sign.sh): they are in repo/, checked with
# the rest (check_fdroid ... apks: each by the sum the signed index names, no
# other, none missing), apks.tsv gives a path and a sum and no address, and
# nothing is fetched.
unpack_fdroid() { # <index tarball> <dir>
	local index=$1 dir=$2 path sum url tag pkg asset n=0 name apks=""
	local -A index_sum=() listed=()
	if [ "$FD_KIND" = rolling ]; then
		apks=apks
	fi
	mkdir -p "$dir"
	fdroid_layout tar "$index" ${apks:+apks} || return 1
	tar -C "$dir" -xzf "$index" || return 1
	if [ ! -s "$dir/fdroid/apks.tsv" ] || [ ! -d "$dir/fdroid/repo" ]; then
		echo "build.sh: $index has no fdroid/apks.tsv and fdroid/repo" >&2
		return 1
	fi
	check_fdroid "$dir/fdroid/repo" ${apks:+apks} || return 1
	while IFS=$'\t' read -r name sum; do
		index_sum[$name]=$sum
	done <"$work/index-apks.tsv"
	# || [ -n "$path" ]: a last line without its newline is a line too.
	while IFS=$'\t' read -r path sum url || [ -n "$path" ]; do
		[ -n "$path" ] || continue
		[[ "$path" =~ ^[A-Za-z0-9._-]+\.apk$ ]] || {
			echo "build.sh: apks.tsv names $path, no APK of the repository" >&2
			return 1
		}
		[[ "$sum" =~ ^[0-9a-f]{64}$ ]] || {
			echo "build.sh: apks.tsv has no SHA-256 for $path" >&2
			return 1
		}
		[ -z "${listed[$path]:-}" ] || {
			echo "build.sh: apks.tsv names $path twice" >&2
			return 1
		}
		listed[$path]=1
		[ -n "${index_sum[$path]:-}" ] || {
			echo "build.sh: apks.tsv names $path, which the signed index does not list" >&2
			return 1
		}
		[ "$sum" = "${index_sum[$path]}" ] || {
			echo "build.sh: apks.tsv gives $path the SHA-256 $sum, the signed index ${index_sum[$path]}" >&2
			return 1
		}
		if [ -n "$apks" ]; then
			[ -z "$url" ] || {
				echo "build.sh: apks.tsv names the address $url for $path: the rolling index holds its APKs, and none is fetched" >&2
				return 1
			}
			n=$((n + 1))
			continue
		fi
		pkg=$(fd_package_of_apk "$path") || {
			echo "build.sh: apks.tsv names $path, no APK of the repository" >&2
			return 1
		}
		asset=$(fd_asset_name "$pkg")
		tag=${url#"https://github.com/$repo/releases/download/"}
		tag=${tag%"/$asset"}
		{ [[ "$tag" =~ $FD_TAG_RE ]] && [ "$url" = "$(fd_asset_url "$repo" "$tag" "$asset")" ]; } || {
			echo "build.sh: apks.tsv names $url for $path, not the $asset of a numbered release of $repo" >&2
			return 1
		}
		curl -fsSL --retry 3 --proto =https --proto-redir =https -o "$dir/fdroid/repo/$path" "$url" || {
			echo "build.sh: $path not fetched from $url" >&2
			return 1
		}
		[ "$(sha256sum "$dir/fdroid/repo/$path" | cut -d' ' -f1)" = "${index_sum[$path]}" ] || {
			echo "build.sh: $path is not the APK the signed index names" >&2
			return 1
		}
		n=$((n + 1))
	done <"$dir/fdroid/apks.tsv"
	[ "$n" -gt 0 ] || {
		echo "build.sh: apks.tsv lists no APK" >&2
		return 1
	}
	for name in "${!index_sum[@]}"; do
		[ -n "${listed[$name]:-}" ] || {
			echo "build.sh: the signed index lists $name, which apks.tsv does not" >&2
			return 1
		}
	done
}

# newest_index downloads, from the release whose asset of that name was made
# last, that index into <dir>, and prints its path; it prints nothing where no
# release carries one, and fails where the releases are not listed. The
# releases looked at are those whose tag matches <tag regex>, a jq string's
# content; the default is the numbered releases, the version tags.
# The time is the index asset's, not the release's (a release's created_at is
# its commit's date). Not the highest version: a run that attaches an index
# again, an older release's among them, makes it the newest, as F-Droid's app,
# which leaves aside an index not newer than the one it has seen, needs it,
# and as apt's index, which holds every release, is the one made last.
# For the rolling F-Droid repository the releases are the two rolling ones,
# release/nightly and release/devel (rolling_newest, below): the index made
# last of the two wins, whichever flavour it is of, for the same reason.
newest_index() { # <asset> <what> <dir> [<tag regex>]
	local asset=$1 what=$2 dir=$3 rows tag
	local tag_re=${4:-'^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$'}
	# shellcheck disable=SC2016
	# The jq filter is single-quoted on purpose: its $t is jq's, not the shell's.
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("'"$tag_re"'")) | .tag_name as $t | .assets[] | select(.name == "'"$asset"'") | [.created_at, $t] | @tsv') || {
		echo "build.sh: the releases of $repo not listed" >&2
		return 1
	}
	tag=$(printf '%s\n' "$rows" | sort -r | sed -n 1p | cut -f2)
	[ -n "$tag" ] || return 0
	echo "build.sh: the $what of $tag" >&2
	mkdir -p "$dir"
	gh release download "$tag" --repo "$repo" --pattern "$asset" --dir "$dir" >&2 &&
		printf '%s\n' "$dir/$asset"
}

# 1. The apt repository: the numbered suites, from --apt's directory or a
# version tag's index, then each rolling suite from its own build's index,
# added beside them. The packages they share are the same files.
if [ -n "$apt_dir" ]; then
	cp -R "$apt_dir" "$site/apt"
elif [ -n "$apt_index" ]; then
	if [ "$apt_index" = newest ]; then
		apt_index=$(newest_index massimo-apt-index.tar.gz "apt index" "$work/numbered-index") || exit 1
		if [ -z "$apt_index" ]; then
			echo "build.sh: no release carries massimo-apt-index.tar.gz: no site without the apt repository"
			exit 3
		fi
	fi
	unpack_index "$apt_index" "$work/numbered" || exit 1
	mv "$work/numbered/apt" "$site/apt"
fi
if [ "$no_apt" = 0 ] && [ "$no_rolling" = 0 ]; then
	if [ ${#rolling_indexes[@]} -eq 0 ]; then
		for f in devel nightly; do
			rolling_indexes+=("$f=$(release_index "release/$f" "$work/rolling-index-$f" || true)")
		done
	fi
	for spec in "${rolling_indexes[@]}"; do
		f=${spec%%=*} index=${spec#*=}
		case "$f" in devel | nightly) ;; *) echo "build.sh: --rolling-index $spec: devel or nightly" >&2; exit 2 ;; esac
		if [ -z "$index" ] || [ ! -s "$index" ]; then
			echo "::warning::build.sh: no apt index of release/$f: the site has no suite $f"
			continue
		fi
		if ! unpack_index "$index" "$work/rolling-$f" || [ "$(cd "$work/rolling-$f/apt/dists" 2>/dev/null && echo *)" != "$f" ]; then
			echo "::warning::build.sh: the apt index of release/$f does not check out: the site has no suite $f"
			continue
		fi
		# Every file the site lacks: the suite, its snippet and its pool;
		# the keys, the keyring package and the numbered releases' packages
		# it shares with the numbered index stay as they are.
		(cd "$work/rolling-$f/apt" && find . -type f) | while read -r path; do
			if [ ! -e "$site/apt/$path" ]; then
				mkdir -p "$(dirname "$site/apt/$path")"
				cp "$work/rolling-$f/apt/$path" "$site/apt/$path"
			fi
		done
		echo "build.sh: the rolling suite $f"
	done
fi

# 1b. The F-Droid repository: the signed one a release's run has just made,
# or the index of the numbered release whose index was made last, with its
# APKs fetched again. Both are checked (check_fdroid, unpack_fdroid): the
# jars by jarsigner and by the committed certificate, the JSON files in them
# against the ones beside them, the index against entry.json, the APKs against
# the signed index. Where no release carries an index, the site is built
# without the repository and nothing is taken offline; an index that is
# carried and cannot be had or does not check out fails the build, so that
# nothing is deployed: a deploy replaces the whole site, and one without
# fdroid/repo/ would take the repository offline (site.yml).
if [ -n "$fdroid_dir" ]; then
	[ -d "$fdroid_dir" ] || {
		echo "build.sh: $fdroid_dir is no directory" >&2
		exit 1
	}
	check_fdroid "$fdroid_dir" apks || exit 1
	mkdir -p "$site/fdroid"
	cp -R "$fdroid_dir" "$site/fdroid/repo"
elif [ -n "$fdroid_index" ]; then
	if [ "$fdroid_index" = newest ]; then
		fdroid_index=$(newest_index massimo-fdroid-index.tar.gz "F-Droid index" "$work/fdroid-index") || exit 1
		if [ -z "$fdroid_index" ]; then
			echo "::notice::build.sh: no release carries massimo-fdroid-index.tar.gz yet: the site has no F-Droid repository"
		fi
	fi
	if [ -n "$fdroid_index" ]; then
		unpack_fdroid "$fdroid_index" "$work/fdroid" || exit 1
		mkdir -p "$site/fdroid"
		mv "$work/fdroid/fdroid/repo" "$site/fdroid/repo"
	fi
fi

# 1c. The rolling F-Droid repository, fdroid/rolling/repo/: the app
# ch.metaworx.massimo.nightly, from the signed repository a run of
# release.yml has made (--fdroid-rolling) or from the newest rolling release's
# index (--fdroid-rolling-index), and only where one of the two is asked for.
# The checks are 1b's, the same functions under the rolling profile (lib.sh's
# fd_profile): the rolling certificate for the two jars, the one package id
# ch.metaworx.massimo.nightly, the layout, the images and the links, and the
# APKs, which the index tarball holds (no network): each against the sum the
# signed index names and against apks.tsv, one for one.
# The failure policy differs from 1b's: where 1b fails the build, so that a
# deploy never replaces the repository with a site without it, the rolling
# repository is a testing repository, and a fault of any kind (no release yet,
# no index asset, a listing that fails, a check that fails, no certificate
# committed yet, no numbered repository on the site, which the page /fdroid/
# of its address, fingerprints and QR code belongs to) leaves fdroid/rolling/
# out of the site with a ::warning:: line and lets the build go on, with the
# exit status of the rest, as a rolling apt suite is left out: a faulty rolling
# build takes no site offline. The one exit of 1 is a repository's own fault
# and no input's: the certificate is committed and its QR code is not, found
# even where there is no index to serve yet, since the build is the place the
# deploy would find out too late.
rolling_page=0
rolling_fp=""
rolling_app_fp=""
rolling_app_cert=$root/app/android/signing/rolling-cert.pem
# rolling_check <dir|tar> <repository directory | index tarball> <destination>:
# the rolling repository checked and put at <destination>, in a subshell so that
# the profile and the certificate it sets do not stay.
rolling_check() (
	fd_profile rolling
	# shellcheck disable=SC2030  # the subshell is the point: the numbered certificate is the page's below
	fdroid_cert=$fdroid_rolling_cert
	if [ "$1" = dir ]; then
		check_fdroid "$2" apks || return 1
		cp -R "$2" "$3" || return 1
	else
		unpack_fdroid "$2" "$work/fdroid-rolling" || return 1
		mv "$work/fdroid-rolling/fdroid/repo" "$3" || return 1
	fi
)
rolling_newest() (
	fd_profile rolling
	newest_index "$FD_INDEX_ASSET" "rolling F-Droid index" "$work/fdroid-rolling-index" \
		'^release/(nightly|devel)$'
)
if [ -n "$fdroid_rolling_dir" ] || [ -n "$fdroid_rolling_index" ]; then
	if [ -f "$fdroid_rolling_cert" ] && [ ! -s "$fdroid_rolling_qr" ]; then
		echo "build.sh: $fdroid_rolling_cert is committed and the QR code of the rolling repository's page, $fdroid_rolling_qr, is missing; it is drawn once from main's internal/qrcode and committed in the same commit as the certificate (packaging/README.md, \"The F-Droid repository\")" >&2
		exit 1
	fi
	rolling_why=""
	rolling_src=""
	rolling_mode=dir
	if [ ! -d "$site/fdroid/repo" ]; then
		rolling_why="the site has no numbered F-Droid repository, whose page /fdroid/ carries the address, the fingerprints and the QR code of the rolling one"
	elif [ ! -f "$fdroid_rolling_cert" ]; then
		rolling_why="$fdroid_rolling_cert does not exist: the certificate of the rolling repository's key is not committed yet"
	elif ! rolling_fp=$(cert_sha256 "$fdroid_rolling_cert"); then
		rolling_why="$fdroid_rolling_cert is no certificate"
	elif ! rolling_app_fp=$(cert_sha256 "$rolling_app_cert"); then
		rolling_why="$rolling_app_cert is missing or no certificate (the page /fdroid/ names its fingerprint)"
	fi
	rolling_fp=${rolling_fp^^}
	if [ -z "$rolling_why" ]; then
		if [ -n "$fdroid_rolling_dir" ]; then
			rolling_src=$fdroid_rolling_dir
			[ -d "$rolling_src" ] || rolling_why="$rolling_src is no directory"
		else
			rolling_mode=tar
			rolling_src=$fdroid_rolling_index
			if [ "$rolling_src" = newest ]; then
				if rolling_src=$(rolling_newest 2>"$work/rolling.err"); then
					cat "$work/rolling.err" >&2
					[ -n "$rolling_src" ] || rolling_why="no rolling release carries massimo-fdroid-rolling-index.tar.gz yet"
				else
					cat "$work/rolling.err" >&2
					rolling_why="the index of the rolling releases is not had ($(tr '\n' ' ' <"$work/rolling.err" | sed 's/ *$//'))"
				fi
			elif [ ! -s "$rolling_src" ]; then
				rolling_why="$rolling_src is no file"
			fi
		fi
	fi
	if [ -z "$rolling_why" ]; then
		if rolling_check "$rolling_mode" "$rolling_src" "$work/rolling-repo" 2>"$work/rolling.err"; then
			mkdir -p "$site/fdroid/rolling"
			mv "$work/rolling-repo" "$site/fdroid/rolling/repo"
			rolling_page=1
			echo "build.sh: the rolling F-Droid repository"
		else
			cat "$work/rolling.err" >&2
			rolling_why="it does not check out ($(tr '\n' ' ' <"$work/rolling.err" | sed 's/ *$//'))"
		fi
	fi
	if [ "$rolling_page" = 0 ]; then
		echo "::warning::build.sh: the site has no rolling F-Droid repository: $rolling_why"
	fi
fi

# 2. The pages, the suites in place of the home's placeholder.
suites=none
if [ -d "$site/apt/dists" ]; then
	suites=$(find "$site/apt/dists" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort | paste -sd, - | sed 's/,/, /g')
fi
for f in "$root"/packaging/site/*.html "$root"/packaging/site/*.css "$root"/packaging/site/*.js; do
	# fdroid.html, fdroid-repo.html and fdroid-rolling-repo.html are not pages
	# of the root: the pages /fdroid/, /fdroid/repo/ and /fdroid/rolling/repo/ below.
	case "$(basename "$f")" in
	fdroid.html | fdroid-repo.html | fdroid-rolling-repo.html) ;;
	*) cp "$f" "$site/" ;;
	esac
done

# repo_holds <repository directory> <add-on package>: whether the repository
# has an APK of the add-on.
repo_holds() { compgen -G "$1/$2_*.apk" >/dev/null; }

# drop_blocks <marker>...: the sed options that leave out each block between
# BEGIN <marker> and END <marker>, markers and all.
drop_blocks() {
	local marker
	for marker in "$@"; do
		printf -- '-e\n/<!-- BEGIN %s /,/<!-- END %s /d\n' "$marker" "$marker"
	done
}

# The F-Droid repository's page, /fdroid/, the home's link to it and the page
# at the repository's address, /fdroid/repo/, where the site has the repository;
# the certificate, whose fingerprint the page /fdroid/ shows, is there then
# (check_fdroid fails without it), and so must be the QR code, drawn from the
# certificate's fingerprint and committed beside the certificate
# (packaging/README.md, "The F-Droid repository"). A site without the
# repository has none of them. The page /fdroid/ has a part for the rolling
# repository, between BEGIN ROLLING and END ROLLING in each language, with its
# own fingerprints and its QR code: kept where the site has the rolling
# repository (1c), dropped, markers and all, where it has none, so that a site
# without it has the page as it was before there was one. The same pages have a
# part for the add-on, between BEGIN ADDON and END ADDON (the numbered
# repository) and BEGIN NIGHTLY-ADDON and END NIGHTLY-ADDON (the rolling one):
# kept only where that repository holds the add-on's APK, so that no page
# promises an app the repository does not have.
fdroid_page=0
if [ -d "$site/fdroid/repo" ]; then
	# shellcheck disable=SC2031  # fdroid_cert is the numbered certificate here: rolling_check's change stays in its subshell
	fdroid_fp=$(cert_sha256 "$fdroid_cert") || {
		# shellcheck disable=SC2031
		echo "build.sh: $fdroid_cert is no certificate" >&2
		exit 1
	}
	fdroid_fp=${fdroid_fp^^}
	app_cert=$root/app/android/signing/app-cert.pem
	app_fp=$(cert_sha256 "$app_cert") || {
		echo "build.sh: $app_cert is missing or no certificate (the page /fdroid/ names its fingerprint)" >&2
		exit 1
	}
	[ -s "$fdroid_qr" ] || {
		echo "build.sh: the page /fdroid/ needs its QR code, $fdroid_qr, which is missing; it is drawn once from main's internal/qrcode and committed (packaging/README.md, \"The F-Droid repository\")" >&2
		exit 1
	}
	page_sed=(-e "s/{{FINGERPRINT}}/$fdroid_fp/g" -e "s/{{APP_FINGERPRINT}}/$app_fp/g")
	absent=()
	if ! repo_holds "$site/fdroid/repo" "$FD_ADDON_PACKAGE"; then
		absent+=(ADDON)
	fi
	if [ "$rolling_page" = 1 ]; then
		page_sed+=(-e "s/{{ROLLING_FINGERPRINT}}/$rolling_fp/g" -e "s/{{ROLLING_APP_FINGERPRINT}}/$rolling_app_fp/g")
		nightly_addon=$(fd_profile rolling && printf '%s' "$FD_ADDON_PACKAGE")
		if ! repo_holds "$site/fdroid/rolling/repo" "$nightly_addon"; then
			absent+=(NIGHTLY-ADDON)
		fi
	else
		# The nightly add-on's blocks are inside the rolling ones, and go with them.
		page_sed+=(-e '/<!-- BEGIN ROLLING /,/<!-- END ROLLING /d')
	fi
	mapfile -t drop < <(drop_blocks ${absent[@]+"${absent[@]}"})
	page_sed+=(${drop[@]+"${drop[@]}"})
	sed "${page_sed[@]}" "$root/packaging/site/fdroid.html" >"$site/fdroid/index.html"
	if grep -q '{{' "$site/fdroid/index.html"; then
		echo "build.sh: packaging/site/fdroid.html keeps a placeholder" >&2
		exit 1
	fi
	cp "$fdroid_qr" "$site/fdroid/fdroid-qr.svg"
	if [ "$rolling_page" = 1 ]; then
		cp "$fdroid_rolling_qr" "$site/fdroid/fdroid-rolling-qr.svg"
		# The page at the rolling repository's own address: the site's file,
		# written after the checks as the numbered one's is, and none of the
		# repository's (the layout check refuses an index.html of its own).
		mapfile -t drop < <(drop_blocks ${absent[@]+"${absent[@]}"})
		sed -e '' ${drop[@]+"${drop[@]}"} "$root/packaging/site/fdroid-rolling-repo.html" >"$site/fdroid/rolling/repo/index.html"
	fi
	# The page at the repository's own address, in place of a 404 for a browser
	# that opens it. It is the site's file and none of the repository's: it is
	# written here, after check_fdroid has held the repository to the signed
	# index (fdroid_layout among the checks, which refuses an index.html of the
	# repository's own), and is never taken from a directory or a tarball.
	mapfile -t drop < <(drop_blocks ${absent[@]+"${absent[@]}"})
	sed -e '' ${drop[@]+"${drop[@]}"} "$root/packaging/site/fdroid-repo.html" >"$site/fdroid/repo/index.html"
	fdroid_page=1
fi
# The home's block between BEGIN FDROID and END FDROID is the link.
if [ "$fdroid_page" = 1 ]; then
	sed -e "s/{{SUITES}}/$suites/g" -e 's/{{REF}}/main/g' "$root/packaging/site/index.html" >"$site/index.html"
else
	sed -e '/<!-- BEGIN FDROID/,/<!-- END FDROID/d' -e "s/{{SUITES}}/$suites/g" -e 's/{{REF}}/main/g' "$root/packaging/site/index.html" >"$site/index.html"
fi

# 3. The docs of every channel: its commit's tree, as git archive has it.
if [ "$no_docs" = 0 ] && [ ${#refs[@]} -eq 0 ]; then
	for ch in stable beta alpha nightly devel; do
		for ref in "refs/remotes/origin/release/$ch" "refs/tags/release/$ch"; do
			if git -C "$root" rev-parse --verify --quiet "$ref^{commit}" >/dev/null; then
				refs+=("$ch=$ref")
				break
			fi
		done
	done
	if git -C "$root" rev-parse --verify --quiet "refs/remotes/origin/main^{commit}" >/dev/null; then
		refs+=("main=refs/remotes/origin/main")
	else
		refs+=("main=HEAD")
	fi
fi
for spec in ${refs[@]+"${refs[@]}"}; do
	ch=${spec%%=*}
	ref=${spec#*=}
	case "$ch" in
	[a-z]*) ;;
	*) echo "build.sh: --ref $spec: a channel is a lower-case name" >&2; exit 2 ;;
	esac
	case "$ch" in *[!a-z0-9]*) echo "build.sh: --ref $spec: a channel is a lower-case name" >&2; exit 2 ;; esac
	commit=$(git -C "$root" rev-parse --verify "$ref^{commit}")
	# The version the docs name, as a build of the commit is named
	# (packaging/version.sh, run in the repository the commit is of).
	version=$(cd "$root" || exit 1; "$root/packaging/version.sh" "$commit" 2>/dev/null) ||
		version=$(git -C "$root" rev-parse --short "$commit")
	date=$(git -C "$root" show -s --format=%cs "$commit")
	pin=$(git -C "$root" rev-parse "$commit:GUIDELINES/shared")
	tree=$work/tree-$ch
	mkdir -p "$tree"
	git -C "$root" archive "$commit" | tar -C "$tree" -xf -
	args=(--tree "$tree" --out "$site" --channel "$ch" --commit "$commit" --version "$version"
		--date "$date" --pin "$pin" --repo "$repo" --md-html "$md_html" --suites "$suites")
	[ "$ch" = "$strict" ] && args+=(--strict)
	[ "$fdroid_page" = 1 ] && args+=(--fdroid)
	python3 "$root/packaging/site/site.py" docs "${args[@]}"
	rm -rf "${tree:?}"
done
[ "$no_docs" = 1 ] || python3 "$root/packaging/site/site.py" index --out "$site"

# 4. Every link of every page, where the docs are there for the home's to
# point at, then the site where it was asked for.
[ "$no_docs" = 1 ] || python3 "$root/packaging/site/site.py" check --out "$site"
mkdir -p "$(dirname "$out")"
mv "$site" "$out"
fdroid_apks=0
[ ! -d "$out/fdroid/repo" ] || fdroid_apks=$(find "$out/fdroid/repo" -maxdepth 1 -name '*.apk' | wc -l)
rolling_note=""
if [ "$rolling_page" = 1 ]; then
	rolling_note="; rolling F-Droid: $(find "$out/fdroid/rolling/repo" -maxdepth 1 -name '*.apk' | wc -l) APKs"
fi
echo "build.sh: $out holds the site (suites: $suites; F-Droid: $fdroid_apks APKs, page $([ "$fdroid_page" = 1 ] && echo yes || echo no)$rolling_note)"
