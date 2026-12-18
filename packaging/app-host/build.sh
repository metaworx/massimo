#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Builds the pages of the app's host, https://app.massimo.metaworx.ch
# (packaging/README.md, "The app's host"): the files of this directory that
# are the host's, and /.well-known/assetlinks.json, made from the signing
# certificates the host names. Run by the publishing workflow of the host's
# repository, metaworx/massimo-app-host (.github/workflows/publish.yml), from
# a commit of this repository's main; nothing here publishes anything.
#
# The fingerprints in assetlinks.json come from three places and are never
# made up: the certificates of the app key and the rolling key
# (app/android/signing, read with openssl), fingerprints.txt, and --fingerprint.
# A build fails, and writes nothing, where a certificate or the Google Play
# fingerprint is missing, or a fingerprint is no SHA-256 of a certificate:
# an empty one, a word, a placeholder, or a value of one repeated byte.
set -euo pipefail

usage() {
	cat >&2 <<'EOF2'
usage: build.sh --out <dir> [--fingerprint <name>=<sha256>]... [--without <name>]...
                [--signing <dir>] [--fingerprints <file>]

  --out <dir>          the pages; it must not exist yet
  --fingerprint n=fp   the SHA-256 fingerprint of a signing certificate, 32 bytes
                       in hex with or without colons; n is play or fdroid and
                       takes the place of fingerprints.txt's entry of that name
  --without <name>     publish without app, rolling or play: an explicit choice,
                       never a default (fdroid is left out unless it is given)
  --signing <dir>      where app-cert.pem and rolling-cert.pem are
                       (default app/android/signing)
  --fingerprints <f>   the entries of fingerprints.txt's form (default
                       packaging/app-host/fingerprints.txt)

Exit 0 built, 1 failed, 2 usage.
EOF2
	exit 2
}

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
out=""
signing=$root/app/android/signing
entries=$here/fingerprints.txt
declare -A fingerprint=()
declare -A without=()
declare -A given=()
while [ $# -gt 0 ]; do
	case "$1" in
	--out) out=${2-}; shift 2 || usage ;;
	--fingerprint)
		[ -n "${2-}" ] || usage
		case "$2" in *=*) ;; *) usage ;; esac
		given[${2%%=*}]=${2#*=}
		shift 2
		;;
	--without) without[${2-}]=1; shift 2 || usage ;;
	--signing) signing=${2-}; shift 2 || usage ;;
	--fingerprints) entries=${2-}; shift 2 || usage ;;
	-h | --help) usage ;;
	*) echo "build.sh: unknown argument $1" >&2; usage ;;
	esac
done
[ -n "$out" ] || usage
for n in "${!without[@]}"; do
	case "$n" in app | rolling | play) ;; *) echo "build.sh: --without $n: app, rolling or play" >&2; exit 2 ;; esac
done
if [ -e "$out" ]; then
	echo "build.sh: $out exists" >&2
	exit 2
fi

fail() {
	echo "build.sh: $*" >&2
	exit 1
}

# normalize prints a fingerprint as Android writes one, 32 upper-case hex
# bytes with colons; it fails for a value that is none, or a placeholder.
normalize() { # <name> <value>
	local name=$1 value=$2 hex bytes distinct
	hex=$(printf '%s' "$value" | tr -d ':' | tr 'a-f' 'A-F')
	if ! [[ "$hex" =~ ^[0-9A-F]{64}$ ]]; then
		fail "the fingerprint of $name is no SHA-256 (64 hex digits, colons allowed): \"$value\""
	fi
	bytes=$(printf '%s' "$hex" | fold -w2)
	distinct=$(printf '%s\n' "$bytes" | sort -u | wc -l)
	if [ "$distinct" -lt 8 ]; then
		fail "the fingerprint of $name is a placeholder, not a certificate's: \"$value\""
	fi
	printf '%s\n' "$bytes" | paste -sd: -
}

# certfp prints the SHA-256 fingerprint of a PEM certificate.
certfp() { # <file>
	local line
	[ -s "$1" ] || fail "no certificate $1: until it is there, the host cannot name its key"
	line=$(openssl x509 -in "$1" -noout -fingerprint -sha256) || fail "$1 is no certificate"
	normalize "$1" "${line#*=}"
}

# The entries of fingerprints.txt, then --fingerprint over them.
if [ -f "$entries" ]; then
	while read -r name value extra; do
		case "$name" in '' | '#'*) continue ;; esac
		[ -z "$extra" ] || fail "$entries: \"$name\" is followed by more than one value"
		fingerprint[$name]=$value
	done <"$entries"
fi
for name in "${!given[@]}"; do fingerprint[$name]=${given[$name]}; done
for name in "${!fingerprint[@]}"; do
	case "$name" in play | fdroid) ;; *) fail "no fingerprint named $name: play or fdroid" ;; esac
done

# release lists the fingerprints of the package ch.metaworx.massimo, nightly
# those of ch.metaworx.massimo.nightly: the app key, Play's key, F-Droid's.
release=()
nightly=()
if [ -z "${without[app]-}" ]; then release+=("$(certfp "$signing/app-cert.pem")"); fi
if [ -z "${without[rolling]-}" ]; then nightly+=("$(certfp "$signing/rolling-cert.pem")"); fi
if [ -z "${without[play]-}" ]; then
	[ -n "${fingerprint[play]-}" ] ||
		fail "no fingerprint of Google Play's app signing key: put it in fingerprints.txt or give --fingerprint play=<sha256> (or --without play to publish without Play's installs)"
	release+=("$(normalize play "${fingerprint[play]}")")
	play_fp=${release[${#release[@]} - 1]}
fi
if [ -n "${fingerprint[fdroid]-}" ]; then release+=("$(normalize fdroid "${fingerprint[fdroid]}")"); fi
# The upload key signs the bundle Play takes and no phone sees it; the
# Console shows its fingerprint beside the app signing key's, so that one a
# slip puts in. It is compared where its certificate is at hand.
if [ -f "$signing/upload-cert.pem" ]; then
	upload=$(certfp "$signing/upload-cert.pem")
	if [ "${play_fp-}" = "$upload" ]; then
		fail "the fingerprint of play is the upload key's, which no phone sees: take the app signing key's from the Play Console"
	fi
	if [ -n "${fingerprint[fdroid]-}" ] && [ "${release[${#release[@]} - 1]}" = "$upload" ]; then
		fail "the fingerprint of fdroid is the upload key's, which no phone sees"
	fi
fi
[ ${#release[@]} -gt 0 ] || [ ${#nightly[@]} -gt 0 ] || fail "no certificate left to name"

# statement prints one statement of the file, for a package and its fingerprints.
statement() { # <package> <fingerprint>...
	local package=$1 fp sep=""
	shift
	printf '  {\n    "relation": ["delegate_permission/common.handle_all_urls"],\n'
	printf '    "target": {\n      "namespace": "android_app",\n      "package_name": "%s",\n      "sha256_cert_fingerprints": [' "$package"
	for fp in "$@"; do
		printf '%s\n        "%s"' "$sep" "$fp"
		sep=","
	done
	printf '\n      ]\n    }\n  }'
}

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
site=$work/site
mkdir -p "$site/.well-known"
for f in index.html add.html add.js app-host.css privacy.html CNAME .nojekyll; do
	cp "$here/$f" "$site/$f"
done
{
	printf '[\n'
	sep=""
	if [ ${#release[@]} -gt 0 ]; then
		printf '%s' "$sep"
		statement ch.metaworx.massimo "${release[@]}"
		sep=$',\n'
	fi
	if [ ${#nightly[@]} -gt 0 ]; then
		printf '%s' "$sep"
		statement ch.metaworx.massimo.nightly "${nightly[@]}"
	fi
	printf '\n]\n'
} >"$site/.well-known/assetlinks.json"

mkdir -p "$(dirname "$out")"
mv "$site" "$out"
echo "build.sh: $out holds the app's host ($((${#release[@]} + ${#nightly[@]})) fingerprints)"
