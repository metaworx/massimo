#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Which releases the F-Droid repository holds (AP MobileApp v2.0, Block 23,
# D176-E): a pure function of a list of tags, read from the arguments or,
# without any, from standard input, one a line; it prints the chosen tags,
# the newest first. packaging/fdroid/publish.sh calls it, and the test calls
# it with a table of tags.
#
# The list is the tags of the releases that carry one of the repository's
# packages: the app, massimo-android.apk, or, run on its own, the add-on,
# massimo-server-android.apk (beside the app). A release without the package is
# passed over by the caller, so that the rule runs over the releases the
# repository can hold. A line that is no numbered
# release (v1.2, release/devel, release/nightly) is not a tag here.
#
# The rule, in the order versions have in semantic versioning (v0.18.0-alpha.3
# < v0.18.0-beta.1 < v0.18.0-rc.1 < v0.18.0):
#   - a pre-release older than the newest stable release is left out,
#     since F-Droid marks as unstable only what is above the suggested
#     version, and would offer such a one as stable;
#   - of what is left, the newest version of every minor of the current
#     major, which is the newest stable release's, or the highest major
#     while no release is stable, and the newest version of every other
#     major, a higher one included: the first alpha of a new major does not
#     make it the current one, so that the stable line keeps its minors,
#     which a phone with an old Android takes its last fitting version from;
#   - and always the newest stable release itself, the version the
#     repository suggests: where a later patch's pre-release is the newest of
#     its minor, the rule above alone would drop the stable release it
#     follows, and the suggested version would not be in the repository.
set -euo pipefail

if [ "$#" -gt 0 ]; then
	case "$1" in
	-h | --help)
		echo "usage: choose-versions.sh [<tag>...]   (tags on standard input without arguments)" >&2
		exit 2
		;;
	esac
	input=$(printf '%s\n' "$@")
else
	input=$(cat)
fi

re='^v([0-9]+)\.([0-9]+)\.([0-9]+)(-([a-z][a-z0-9]*)\.([0-9]+))?$'
rows=""
while IFS= read -r tag; do
	[[ "$tag" =~ $re ]] || continue
	# A sort key per tag: the three numbers, 1 for a stable release and 0
	# for a pre-release (a pre-release precedes its release), the stage
	# ("-" for none) and its number, then the tag.
	stable=1
	stage=-
	num=0
	if [ -n "${BASH_REMATCH[4]}" ]; then
		stable=0
		stage=${BASH_REMATCH[5]}
		num=$((10#${BASH_REMATCH[6]}))
	fi
	rows+=$(printf '%d %d %d %d %s %d %s' "$((10#${BASH_REMATCH[1]}))" "$((10#${BASH_REMATCH[2]}))" \
		"$((10#${BASH_REMATCH[3]}))" "$stable" "$stage" "$num" "$tag")$'\n'
done <<<"$input"
[ -n "$rows" ] || exit 0

# Newest first. The stage names compare as bytes, as semantic versioning
# has it: alpha, beta, rc.
sorted=$(LC_ALL=C sort -u -k1,1nr -k2,2nr -k3,3nr -k4,4nr -k5,5r -k6,6nr <<<"$rows")

tags=()
majors=()
minors=()
stables=()
while read -r major minor _patch stable _stage _num tag; do
	tags+=("$tag")
	majors+=("$major")
	minors+=("$minor")
	stables+=("$stable")
done <<<"$sorted"

# The newest stable release: the first stable one in the newest-first list.
newest_stable=-1
for i in "${!tags[@]}"; do
	if [ "${stables[$i]}" = 1 ]; then
		newest_stable=$i
		break
	fi
done

# The current major: the newest stable release's, else the highest.
if [ "$newest_stable" -ge 0 ]; then
	current=${majors[$newest_stable]}
else
	current=${majors[0]}
fi

# What is left after the pre-releases older than it go: everything before
# it in the list (newer), it, and the stable releases after it.
declare -A seen=()
chosen=()
for i in "${!tags[@]}"; do
	if [ "$newest_stable" -ge 0 ] && [ "$i" -gt "$newest_stable" ] && [ "${stables[$i]}" = 0 ]; then
		continue
	fi
	if [ "${majors[$i]}" = "$current" ]; then
		key="$current.${minors[$i]}"
	else
		key="${majors[$i]}"
	fi
	if [ -z "${seen[$key]:-}" ]; then
		seen[$key]=1
		chosen+=("$i")
	fi
done

# The newest stable release is in, whatever the rule said.
if [ "$newest_stable" -ge 0 ]; then
	found=0
	for i in "${chosen[@]}"; do
		[ "$i" -ne "$newest_stable" ] || found=1
	done
	[ "$found" = 1 ] || chosen+=("$newest_stable")
fi

# Indices ascending are the newest first.
for i in $(printf '%s\n' "${chosen[@]}" | sort -n); do
	printf '%s\n' "${tags[$i]}"
done
