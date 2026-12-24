#!/usr/bin/env bash
# newer-release.sh <tag> [<flavour>]: prints the newest version tag on stdin
# that is newer than <tag>, of <flavour> alone where one is given (stable:
# a tag without a label), and nothing where <tag> is the newest. A release
# of an older line leaves what a newer one has published: the release
# branch and the Homebrew formula (release.yml, publish.yml); newer-line.sh
# asks it whose scripts make the repositories.
# Stdin is tag names or `git ls-remote` lines; other names are passed over.
# Versions sort as apt's do, the flavour's label before the release itself.
set -euo pipefail

usage="usage: newer-release.sh <tag> [<flavour>]"
tag=${1:?$usage}
flavour=${2:-}
newest=${tag#v}
found=""
while read -r line; do
	t=${line##*refs/tags/}
	[[ $t =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-([a-z][a-z0-9]*)\.[0-9]+)?$ ]] || continue
	[ -z "$flavour" ] || [ "${BASH_REMATCH[2]:-stable}" = "$flavour" ] || continue
	v=${t#v}
	if dpkg --compare-versions "${v//-/\~}" gt "${newest//-/\~}"; then
		newest=$v found=$t
	fi
done
[ -z "$found" ] || printf '%s\n' "$found"
