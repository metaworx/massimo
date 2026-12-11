#!/usr/bin/env bash
# What the nightly build ships, and whether nightly.yml runs its macOS and
# Windows jobs first: nightly.yml's What to ship (GUIDELINES/project/CI.md,
# sections 2 and 6).
#
# The commit, the output sha: none, and no site (site=false), where
# main's head (GITHUB_SHA) is a release commit, its version tag at it:
# that tag's run builds it and deploys the site at the same commit, and
# Pages keeps the first deploy of a commit (D55-A). Otherwise the newest
# of main's first parents from its head, at most NIGHTLY_WALK (100), down to the commit
# release/nightly carries, whose run of ci.yml (its push, or its tag's)
# had the job All tests passed succeed, so that a red last commit does
# not cost a night whose second-last was green (the owner's rule); none
# where no such commit is newer than the nightly build's.
#
# The macOS and Windows jobs, the outputs macos and windows (AP
# TestSpeed, D15-B): a push to main counts such a job that no runner took
# as not run, and its Tested record says mac=false or win=false (D16-A),
# so the nightly build runs the job before it ships the code: on main's
# head, the commit the run checks out (GITHUB_SHA), and never on one an
# input names, as a scheduled run holds the default branch's caches
# (CodeQL, actions/cache-poisoning). For each job the records of the
# commit and of its first parents, newest first, decide:
#   - true, or a record without the word, written before AP TestSpeed,
#     when every run ran both jobs: it passed for this code;
#   - false: it did not run for this code, and runs;
#   - unneeded: the commit's pull request did not touch the job's paths,
#     so its code for the job is its parent's: on to the parent;
#   - no record: a release commit whose tag's run passed passed, as a tag
#     runs both jobs and fails without them; one whose code is its
#     parent's (fingerprint.sh same: documents alone, which write no
#     record) goes on to the parent; any other commit's job runs;
#   - the commit release/nightly carries, or one before it: it passed,
#     since the nightly build shipped it under this rule, or when a push
#     to main still failed without both jobs;
#   - the walk's end (NIGHTLY_WALK commits, or the history's): it runs.
# Where a job is to run and the commit is not main's head, whose suite
# then has not passed, the night is skipped (D15-B: the jobs run on main's
# head): the output skip says why, sha and the jobs are left empty, and
# nightly.yml's Platforms passed fails with it. PLATFORMS=both runs both
# jobs on main's head whatever the records say (nightly.yml's input
# platforms), and ships the commit where the records do not skip the night.
#
# Needs a full history with the version tags, the guidelines
# (fingerprint.sh, or FPSH), GH_TOKEN with actions: read and statuses:
# read, GITHUB_REPOSITORY, GITHUB_SHA and GITHUB_OUTPUT; GITHUB_STEP_SUMMARY
# where GitHub sets it. NIGHTLY_MAIN (GITHUB_SHA, main's head at the run)
# is where the walk starts.
set -euo pipefail
# shellcheck source=packaging/ci-lib.sh
. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh"

repo="${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}"
head="${GITHUB_SHA:?GITHUB_SHA is not set}"
output="${GITHUB_OUTPUT:?GITHUB_OUTPUT is not set}"
summary="${GITHUB_STEP_SUMMARY:-/dev/null}"
walk="${NIGHTLY_WALK:-100}"
main="${NIGHTLY_MAIN:-$head}"
fpsh="${FPSH:-GUIDELINES/shared/tools/fingerprint.sh}"
force="${PLATFORMS:-}"
case "$walk" in '' | *[!0-9]*) walk=100 ;; esac

# Each reason, for the log and the summary.
why=()
say() { echo "$1"; why+=("$1"); }

# version_tag <commit>: the first version tag at the commit, or nothing.
version_tag() {
	local at
	at="$(git tag --points-at "$1" --list 'v[0-9]*.[0-9]*.[0-9]*')"
	echo "${at%%$'\n'*}"
}

# passed <commit>: whether a run of ci.yml for the commit (its push to
# main, or a tag's) had its job "All tests passed" succeed.
passed() {
	local id ok
	for id in $(gh api "repos/${repo}/actions/workflows/ci.yml/runs?head_sha=$1&event=push&per_page=20" --jq '.workflow_runs[].id' || true); do
		ok="$(ci_run_jobs "$id" latest |
			jq -r 'select(.name == "All tests passed" and .conclusion == "success") | .id' || true)"
		[ -z "$ok" ] || return 0
	done
	return 1
}

# record <commit>: the description of its Tested status, green and written
# by ci.yml's runs; nothing where there is none.
record() {
	gh api "repos/${repo}/commits/${1}/statuses?per_page=100" \
		--jq '[.[] | select(.context == "Tested")][0] | select(.state == "success" and .creator.login == "github-actions[bot]") | .description' 2>/dev/null || true
}

# runs <word> <job>: whether the job runs before the nightly build ships
# $pick, by the records (above); says why.
runs() {
	local word="$1" job="$2" c="$pick" n=0 desc w state tag parent same
	while :; do
		if [ -n "$cur" ] && git merge-base --is-ancestor "$c" "$cur"; then
			say "${job}: the nightly build carries ${c:0:12}'s code for it: not run."
			return 1
		fi
		desc="$(record "$c")"
		if [ -n "$desc" ]; then
			state=""
			for w in $desc; do
				case "$w" in "${word}="*) state="${w#*=}" ;; esac
			done
			case "$state" in
			true)
				say "${job} passed for ${c:0:12}'s code (${word}=true): not run."
				return 1
				;;
			"")
				say "${job}: ${c:0:12}'s record is older than ${word}=, from when every run ran it: not run."
				return 1
				;;
			unneeded) ;;
			*)
				say "${job} did not run for ${c:0:12}'s code (${word}=${state}): it runs."
				return 0
				;;
			esac
		else
			tag="$(version_tag "$c")"
			if [ -n "$tag" ] && passed "$c"; then
				say "${job}: ${c:0:12} is ${tag}, whose run passed, as a tag's does with both jobs alone: not run."
				return 1
			fi
			parent="$(git rev-parse --verify --quiet "${c}^1^{commit}" || true)"
			same=""
			[ -z "$parent" ] || same="$("$fpsh" -q same "$parent" "$c" 2>/dev/null || true)"
			if [ "$same" != true ]; then
				say "${job}: ${c:0:12} has no record and code of its own: it runs."
				return 0
			fi
		fi
		n=$((n + 1))
		c="$(git rev-parse --verify --quiet "${c}^1^{commit}" || true)"
		if [ -z "$c" ] || [ "$n" -ge "$walk" ]; then
			say "${job}: no record within ${n} commit(s) says it passed: it runs."
			return 0
		fi
	done
}

sha="" site=true macos=false windows=false skip="" cur="" pick=""
at="$(version_tag "$head")"
if [ -n "$at" ]; then
	say "main's head is the release commit of ${at}: its own run builds and deploys it; no nightly build, no site."
	site=false
else
	git fetch --quiet --force origin "+refs/tags/release/nightly:refs/tags/release/nightly" 2>/dev/null || true
	cur="$(git rev-parse --verify --quiet "refs/tags/release/nightly^{commit}" || true)"
	commits="$(git rev-list --first-parent --max-count="$walk" "$main")"
	for c in $commits; do
		if [ -n "$cur" ] && git merge-base --is-ancestor "$c" "$cur"; then
			break
		fi
		if passed "$c"; then
			pick="$c"
			break
		fi
	done
	if [ -n "$pick" ]; then
		say "the newest commit of main whose suite passed, after ${cur:0:12}: ${pick:0:12}."
		sha="$pick"
		need=""
		if runs mac "macOS LaunchDaemon"; then macos=true need="macOS LaunchDaemon"; fi
		if runs win "Windows service"; then windows=true need="${need:+${need} and }Windows service"; fi
		if [ -n "$need" ] && [ "$pick" != "$head" ]; then
			skip="No nightly build tonight: ${need} did not pass for the code of ${pick:0:12}, the newest commit of main whose suite passed, and the jobs run on main's head alone, ${head:0:12}, whose suite has not passed; a night after main's head passes ships."
			say "$skip"
			sha="" macos=false windows=false
		fi
	else
		say "no commit of main after ${cur:-the start} has passed its suite: no nightly build."
	fi
fi
if [ "$force" = both ]; then
	say "PLATFORMS=both: both jobs run on main's head, ${head:0:12}, whatever the records say."
	macos=true windows=true
fi

echo "sha=${sha} site=${site} macos=${macos} windows=${windows} skip=${skip:+yes}"
{
	echo "### What to ship"
	echo
	if [ "${#why[@]}" -gt 0 ]; then
		printf -- '- %s\n' "${why[@]}"
		echo
	fi
	echo "| Answer | Value |"
	echo "|--------|-------|"
	echo "| sha | \`${sha:-none}\` |"
	echo "| site | \`${site}\` |"
	echo "| macos | \`${macos}\` |"
	echo "| windows | \`${windows}\` |"
	echo "| skip | ${skip:--} |"
	echo
} >>"$summary"
{
	echo "sha=${sha}"
	echo "site=${site}"
	echo "macos=${macos}"
	echo "windows=${windows}"
	echo "skip=${skip}"
} >>"$output"
