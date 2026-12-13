#!/usr/bin/env bash
# The version of a build, from git's version tags and the release line the
# commit builds for (packaging/README.md, "Versions"); the one place the
# naming lives: the Makefile's VERSION, the rolling builds in build.yml, the
# Android app's versionName (app-version.sh), the Homebrew formula's version
# (homebrew/render.sh accepts it) and the site's channels (site/build.sh) take
# it from here.
#
#   version.sh [<commit>]            the version of a build of the commit (HEAD,
#                                    its changed tree marked -dirty)
#   version.sh base-tag [<commit>]   the version tag that build counts from
#   version.sh check [<branch>]      the line file is valid and fits the
#                                    branch: silent where it does, else 1 with
#                                    the reason
#
# The base is a version tag, vX.Y.Z or vX.Y.Z-<label>.N, and the name is git
# describe's of it, as the Makefile always had it: the tag, and behind it,
# for a build between tags, the commits since it and the commit (-3-g1a2b3c4),
# then -dirty. The base is the nearest tag of the build's own release line
# (below) where one is reachable, even where a tag of another line is nearer,
# which a merge upward brings in (v0.18.0 merged into main, whose line is 0.19
# and which holds v0.19.0-alpha.1): the name then does not fall behind the one
# the branch had before the merge. Where the line has no tag yet, the base is
# describe's nearest tag. A commit that is a tag, or one without the line
# file, keeps describe's name.
#
# The line file, packaging/line, names the release line the branch builds
# for, X.Y: the first line that is not blank or a comment, as the guidelines'
# changelog.sh release-line reads it (COMMIT.md 5.6). Where that line is
# above the base tag's, main having moved on to the next line before its
# first tag, the build is named for the line it is built for instead,
# v<line>.0-0.dev-<n>-g<commit>: <n> counts every commit the build holds, which
# only grows (describe's own count drops when a merge brings a tag in), and
# 0.dev sorts below every pre-release of the line (internal/update), above
# everything of the lines before it. Its Debian version is
# <line>.0~0.dev+<n>.g<commit>, below the line's first alpha and above the
# last release of the line before. The line file is read from the commit
# described, not from the tree; a shallow clone, whose commits cannot be
# counted, and a commit without a valid line file keep describe's name.
#
# base-tag is the tag the name is of, for the Android versionCode
# (app-version.sh): the commit's own, the nearest of its line's, or the
# nearest there is, in that order; nothing and 1 where no version tag is.
#
# check holds the file to the branch: on maint/X.Y it says X.Y, on main it is
# above the line of every maint/X.Y branch origin has (make freeze pushes the
# branch and the next line together), and for any other branch it is valid
# alone. In CI the branch is the base of a pull request, else the pushed ref.
#
# Written for bash 3.2 too, macOS's.
set -euo pipefail

TAG_GLOB='v[0-9]*.[0-9]*.[0-9]*'
LINE_FILE='packaging/line'
LINE_RE='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
# What the line file's rule trims: spaces, tabs and carriage returns.
WS=$' \t\r'
BOM=$'\357\273\277'

usage() {
	echo "usage: version.sh [<commit>] | base-tag [<commit>] | check [<branch>]" >&2
	exit 2
}

die() {
	echo "version.sh: $*" >&2
	exit 1
}

# line_of: the release line a file on stdin says, X.Y, printed; 1 and
# nothing where it does not. The rule is changelog.sh release-line's: the
# first line that, trimmed, is not blank and does not start with #, a UTF-8
# byte order mark opening the file not being part of it; it must be X.Y, each
# number 0 or without a leading zero, and no line after it is read.
line_of() {
	local line first=1
	while IFS= read -r line || [ -n "$line" ]; do
		if [ "$first" = 1 ]; then
			line=${line#"$BOM"}
			first=0
		fi
		line=${line#"${line%%[!"$WS"]*}"}
		line=${line%"${line##*[!"$WS"]}"}
		case "$line" in '' | '#'*) continue ;; esac
		[[ $line =~ $LINE_RE ]] || return 1
		printf '%s\n' "$line"
		return 0
	done
	return 1
}

# above <a> <b>: whether line a is above line b, by major then minor.
above() {
	local am an bm bn
	IFS=. read -r am an <<<"$1"
	IFS=. read -r bm bn <<<"$2"
	[ "$am" -gt "$bm" ] || { [ "$am" -eq "$bm" ] && [ "$an" -gt "$bn" ]; }
}

# line_at <commit>: the release line the commit's line file says, X.Y,
# or nothing: a commit without the file or without a valid line in it, and a
# shallow clone, whose commits cannot be counted, are alike to the name.
line_at() {
	[ "$(git rev-parse --is-shallow-repository 2>/dev/null)" != true ] || return 0
	git cat-file blob "$1:$LINE_FILE" 2>/dev/null | line_of || true
}

# own_glob <line>: git's pattern for the version tags of a line, v0.19.[0-9]*.
# The dot after the minor keeps the tags of v0.190.0 out of the line 0.19.
own_glob() { printf 'v%s.[0-9]*' "$1"; }

# The version of a build of <commit>, or of HEAD and the tree it has.
print_version() {
	local commit=${1:-HEAD} desc own line sha dirty base count tm tn
	local at=(--dirty)
	[ -z "${1:-}" ] || at=("$1")
	desc=$(git describe --tags --match "$TAG_GLOB" --always "${at[@]}")
	# The line file of the commit, and not of the tree.
	line=$(line_at "$commit")
	if [ -z "$line" ]; then
		printf '%s\n' "$desc"
		return
	fi
	# A commit that is a tag, with -dirty where the tree has changed.
	if [[ $desc == v* ]] && ! [[ $desc =~ -[0-9]+-g[0-9a-f]+(-dirty)?$ ]]; then
		printf '%s\n' "$desc"
		return
	fi
	# The nearest tag of the line, where there is one, though another line's
	# is nearer (a merge upward brought it in).
	if own=$(git describe --tags --match "$(own_glob "$line")" "${at[@]}" 2>/dev/null); then
		printf '%s\n' "$own"
		return
	fi
	if [[ $desc =~ ^(.+)-([0-9]+)-g([0-9a-f]+)(-dirty)?$ ]] && [[ ${BASH_REMATCH[1]} == v* ]]; then
		base=${BASH_REMATCH[1]}
		sha=${BASH_REMATCH[3]}
		dirty=${BASH_REMATCH[4]}
		[[ $base =~ ^v([0-9]+)\.([0-9]+)\. ]] || {
			printf '%s\n' "$desc"
			return
		}
		tm=${BASH_REMATCH[1]} tn=${BASH_REMATCH[2]}
	else
		# No version tag at all: the base is 0.0, and describe gave the commit.
		[[ $desc =~ ^([0-9a-f]+)(-dirty)?$ ]] || {
			printf '%s\n' "$desc"
			return
		}
		sha=${BASH_REMATCH[1]}
		dirty=${BASH_REMATCH[2]}
		tm=0 tn=0
	fi
	if ! above "$line" "$tm.$tn"; then
		printf '%s\n' "$desc"
		return
	fi
	count=$(git rev-list --count "$commit")
	printf 'v%s.0-0.dev-%s-g%s%s\n' "$line" "$count" "$sha" "$dirty"
}

# base_tag [<commit>]: the version tag a build of the commit counts from,
# chosen as print_version chooses it: the commit's own where it is one, else
# the nearest of its line's, else the nearest there is.
base_tag() {
	local commit=${1:-HEAD} line tag
	if tag=$(git describe --tags --exact-match --match "$TAG_GLOB" "$commit" 2>/dev/null); then
		printf '%s\n' "$tag"
		return
	fi
	line=$(line_at "$commit")
	if [ -n "$line" ] && tag=$(git describe --tags --abbrev=0 --match "$(own_glob "$line")" "$commit" 2>/dev/null); then
		printf '%s\n' "$tag"
		return
	fi
	tag=$(git describe --tags --abbrev=0 --match "$TAG_GLOB" "$commit" 2>/dev/null) ||
		die "no version tag in the history of $commit"
	printf '%s\n' "$tag"
}

# check [<branch>]: the line file of the tree, and the branch's rule.
check() {
	local branch=${1:-} top line frozen heads max="" ref l
	top=$(git rev-parse --show-toplevel) || exit 1
	[ -f "$top/$LINE_FILE" ] || die "$LINE_FILE is missing: it names the release line the branch builds for (COMMIT.md 5.6)"
	line=$(line_of <"$top/$LINE_FILE") ||
		die "$LINE_FILE does not say a release line: its first line that is not blank or a comment is X.Y, as 0.17"
	[ -n "$branch" ] || branch=$(git symbolic-ref -q --short HEAD || true)
	case "$branch" in
	maint/*)
		frozen=${branch#maint/}
		if [[ $frozen =~ $LINE_RE ]]; then
			[ "$line" = "$frozen" ] || die "$LINE_FILE says $line, and $branch is the branch of the line $frozen: it says $frozen there"
		fi
		;;
	main)
		heads=$(git ls-remote --heads origin 'refs/heads/maint/*') ||
			die "the branches of origin cannot be read, to hold $LINE_FILE above the lines frozen"
		while read -r _ ref; do
			l=${ref#refs/heads/maint/}
			[[ $l =~ $LINE_RE ]] || continue
			if [ -z "$max" ] || above "$l" "$max"; then max=$l; fi
		done <<<"$heads"
		if [ -n "$max" ] && ! above "$line" "$max"; then
			die "$LINE_FILE says $line on main, and origin has maint/$max: main builds the line after the newest one frozen"
		fi
		;;
	esac
}

case "${1:-}" in
check)
	[ "$#" -le 2 ] || usage
	check "${2:-}"
	;;
base-tag)
	[ "$#" -le 2 ] || usage
	base_tag "${2:-}"
	;;
-*) usage ;;
*)
	[ "$#" -le 1 ] || usage
	print_version "${1:-}"
	;;
esac
