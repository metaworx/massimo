#!/usr/bin/env bash
# The words of a manual run of ci.yml (AP BranchCI, D1-F;
# GUIDELINES/project/CI.md, section 2): the inputs "only" and "skip" name
# groups of jobs, and this script says which groups the run leaves out.
# What to test calls it on a manual run alone.
#
# Reads ONLY and SKIP from the environment, each a list of words separated
# by blanks (spaces, tabs, newlines), and prints the words left out on one
# line, in the order of WORDS below, separated by single spaces; an empty
# line where nothing is left out.
#   - both empty: nothing is left out, every group runs;
#   - ONLY set: every group but those named is left out;
#   - SKIP set: the groups named are left out;
#   - both set, or a word that is none of WORDS: an error, on stderr, with
#     exit status 1. The caller turns it into a red run with no job run.
# Guidelines always runs, and Fuzz never does on a manual run, so neither
# is a word.
# -f: a word such as * is no pattern for the files here.
set -euo pipefail
set -f

# The groups and what each holds (the job names of ci.yml):
#   go Vet and test; race Race; armv6 armv6 (ARM runner); ui UI test and its
#   screenshots; lan LAN against avahi; targets Backup targets; android
#   Android app and Android emulator; core App core; macos and windows
#   Platforms' jobs; vuln govulncheck; deb Debian package; actionlint;
#   uitypes UI types; site Site.
WORDS=(go race armv6 ui lan targets android core macos windows vuln deb actionlint uitypes site)

only="${ONLY-}"
skip="${SKIP-}"

# split <string>: its words, one a line, none for a blank string.
split() {
	local w
	for w in $1; do
		printf '%s\n' "$w"
	done
}
mapfile -t only_words < <(split "$only")
mapfile -t skip_words < <(split "$skip")

if [ "${#only_words[@]}" -gt 0 ] && [ "${#skip_words[@]}" -gt 0 ]; then
	echo "only and skip are both set (only: ${only_words[*]}; skip: ${skip_words[*]}): name the groups to run, or the groups to leave out, not both." >&2
	exit 1
fi

known() { # <word>
	local k
	for k in "${WORDS[@]}"; do
		[ "$k" != "$1" ] || return 0
	done
	return 1
}
for w in "${only_words[@]}" "${skip_words[@]}"; do
	known "$w" || {
		echo "unknown word '${w}' in only or skip: the words are ${WORDS[*]}." >&2
		exit 1
	}
done

has() { # <word> <list...>
	local w="$1" x
	shift
	for x in "$@"; do
		[ "$x" != "$w" ] || return 0
	done
	return 1
}
left=()
for w in "${WORDS[@]}"; do
	if [ "${#only_words[@]}" -gt 0 ]; then
		has "$w" "${only_words[@]}" || left+=("$w")
	elif [ "${#skip_words[@]}" -gt 0 ]; then
		! has "$w" "${skip_words[@]}" || left+=("$w")
	fi
done
printf '%s\n' "${left[*]-}"
