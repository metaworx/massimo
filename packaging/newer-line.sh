#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# newer-line.sh <tag> <index asset>: whose scripts the release <tag> makes a
# repository with (release.yml's apt-build, fdroid-index and fdroid-sign).
# A repository holds every release, so an older line's run that made one with
# its own scripts would publish it, as the newest index, without what a newer
# line's scripts know of. It prints, for $GITHUB_OUTPUT:
#
#   state=own    no newer numbered release is published: the run's own tree
#   state=newer  the scripts of the newest newer release that carries
#                <index asset>, at the commit its signed manifest names
#   state=none   newer releases are published and none carries the asset
#
# then dir= (where those scripts are: ".", or newer-line, where the workflow
# checks commit= out), commit= and tag=, the last two empty but for newer.
#
# A published release is no trust anchor, since anything with contents: write
# may make one: the manifest, massimo-release.json, must be signed by the
# release key of the run's own tree, name the release's tag and a full commit.
# A listing or a download that fails, and a manifest that does not check out,
# are exit 1. Needs GH_TOKEN, GITHUB_REPOSITORY, gh, jq, openssl and dpkg.
set -euo pipefail

die() {
	echo "::error::newer-line.sh: $*" >&2
	exit 1
}

[ $# -eq 2 ] || { echo "usage: newer-line.sh <tag> <index asset>" >&2; exit 2; }
tag=$1 asset=$2
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
key=$here/../internal/update/release-key.pem

answer() { # <state> <dir> <commit> <tag> <summary>
	printf 'state=%s\ndir=%s\ncommit=%s\ntag=%s\n' "$1" "$2" "$3" "$4"
	[ -z "${GITHUB_STEP_SUMMARY:-}" ] || printf '%s\n' "$5" >>"$GITHUB_STEP_SUMMARY"
}

rows=$("$here/numbered-releases.sh") || die "the releases are not listed"
tags=$(jq -r .tag <<<"$rows")
newest=$("$here/newer-release.sh" "$tag" <<<"$tags")
if [ -z "$newest" ]; then
	answer own . "" "" "Scripts: the run's own (${tag} is the newest release)."
	exit 0
fi
with=$(jq -r --arg a "$asset" 'select(any(.assets[]; .name == $a)) | .tag' <<<"$rows")
chosen=$("$here/newer-release.sh" "$tag" <<<"$with")
if [ -z "$chosen" ]; then
	echo "newer-line.sh: ${newest} is newer than ${tag}, and no newer release carries ${asset}" >&2
	answer none . "" "" "No scripts: ${newest} is newer than ${tag}, and no newer release carries ${asset}."
	exit 0
fi

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
for name in massimo-release.json massimo-release.json.sig; do
	url=$(jq -r --arg t "$chosen" --arg n "$name" 'select(.tag == $t) | .assets[] | select(.name == $n) | .url' <<<"$rows")
	[ -n "$url" ] || die "${chosen} has no ${name}"
	gh api -H 'Accept: application/octet-stream' "$url" >"$work/$name" || die "${chosen}'s ${name} is not downloaded"
done
base64 -d "$work/massimo-release.json.sig" >"$work/sig.bin" 2>/dev/null || die "${chosen}'s signature is no base64"
openssl pkeyutl -verify -pubin -inkey "$key" -rawin -in "$work/massimo-release.json" \
	-sigfile "$work/sig.bin" >/dev/null 2>&1 || die "${chosen}'s manifest is not signed by the release key"
named=$(jq -er '.tag | strings' "$work/massimo-release.json") || die "${chosen}'s manifest names no tag"
[ "$named" = "$chosen" ] || die "${chosen}'s manifest is ${named}'s"
commit=$(jq -er '.commit | strings' "$work/massimo-release.json") || die "${chosen}'s manifest names no commit"
[[ $commit =~ ^[0-9a-f]{40}$ ]] || die "${chosen}'s manifest names no full commit"
answer newer newer-line "$commit" "$chosen" "Scripts: ${chosen}'s, commit ${commit}."
