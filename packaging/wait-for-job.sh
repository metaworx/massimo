#!/usr/bin/env bash
# Waits for a job of the same workflow run to succeed (release.yml: apt-build
# and the Homebrew job wait for "Sign and publish"). They start beside it,
# so that one approval of the signing environment lets all of them run;
# GitHub asks again for a job that reaches the environment later.
# The job is found by its name, or as "<caller> / <name>" where a workflow
# calls this one, as its latest execution in the run (filter=latest): a
# re-run of a failed follower finds the attempt in which the job succeeded,
# because the job it waits for was not run again, and the list stays one
# job each however often the run was re-run (filter=all grows with every
# attempt, and its pages failed with HTTP 502 once a run held over 100).
# Exits 0 once it has succeeded, 1 once it has ended otherwise in this
# attempt, or after the deadline (seconds, 1800 by default). A listing that
# fails, as at an HTTP 502 or a rate limit, is asked for again at the next
# poll, until the deadline.
# Needs GH_TOKEN with actions: read, GITHUB_REPOSITORY, GITHUB_RUN_ID and
# GITHUB_RUN_ATTEMPT, which GitHub sets.
set -euo pipefail
# shellcheck source=packaging/ci-lib.sh
. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh"

usage() {
	echo "usage: $0 <job name> [<deadline seconds>]" >&2
	exit 2
}

case "$#" in 1 | 2) ;; *) usage ;; esac
job="$1"
deadline="${2:-1800}"
case "$deadline" in '' | *[!0-9]*) usage ;; esac
attempt="${GITHUB_RUN_ATTEMPT:-1}"
end=$((SECONDS + deadline))

while :; do
	# One line per job: attempt, status, conclusion, name. A job that has
	# not ended has no conclusion, written "-": read takes tabs in a row for
	# one, so an empty field would put the name in its place. What a listing
	# that failed printed does not count (ci_run_jobs).
	listed=true
	jobs="$(ci_run_jobs "$GITHUB_RUN_ID" latest |
		jq -r '"\(.run_attempt)\t\(.status)\t\(.conclusion // "-")\t\(.name)"')" ||
		listed=false jobs=""
	seen=""
	while IFS=$'\t' read -r at status conclusion name; do
		[ "$name" = "$job" ] || [ "${name% / "$job"}" != "$name" ] || continue
		[ "$conclusion" != - ] || conclusion=""
		if [ "$conclusion" = success ]; then
			echo "wait-for-job: ${name} succeeded (attempt ${at})"
			exit 0
		fi
		if [ "$at" = "$attempt" ]; then
			seen="${status}${conclusion:+ ($conclusion)}"
			if [ "$status" = completed ]; then
				echo "::error::${name} ended ${conclusion:-without a conclusion}; nothing follows it."
				exit 1
			fi
		fi
	done <<<"$jobs"
	if [ "$SECONDS" -ge "$end" ]; then
		[ "$listed" = true ] || seen="the run's jobs could not be listed"
		echo "::error::${job} did not succeed within ${deadline} s (${seen:-not seen in this run})."
		exit 1
	fi
	if [ "$listed" = true ]; then
		echo "wait-for-job: ${job} is ${seen:-not listed yet}; waiting"
	else
		echo "wait-for-job: the run's jobs could not be listed; trying again"
	fi
	sleep 15
done
