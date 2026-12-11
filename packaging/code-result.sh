#!/usr/bin/env bash
# The verdict on the code of a run that tests none (ci.yml's Code result,
# GUIDELINES/project/CI.md section 2): where What to test answers
# code=false, the change is documents alone and the code is that of the
# commit before it, so the last run that tested that code holds the verdict.
# Nothing is run again: a known red is carried, never retried.
#
# It walks main's first parents from HEAD^1 (a push's commits before it, a
# pull request's base) while a commit holds HEAD's code: no path differs but
# those [ci] untested and [ci] site name in GUIDELINES/config.ini, as What to
# test's site check compares. For each such commit, newest first, it reads
# ci.yml's push runs on it, a tag's among them (this run left out), and of
# each run the code jobs the latest attempt lists (a re-run lists every job,
# the jobs it leaves alone copied): all but What to test, Guidelines, Site,
# Code result, All tests passed, Deploy site and the called Build and
# Release.
# An earlier attempt is read only for a failure of a name the latest one
# shares; a name of an earlier attempt alone, such as the raw name of a
# matrix job skipped or cancelled before it started there, is left out
# (AP LatestAttempt, D1-A).
#   - a run still going: it waits for it (CODE_DEADLINE seconds, 3600);
#   - a cancelled run (main's group keeps one run waiting, so a push
#     replaces the run before it that has not started), a run in which Code
#     result ran (a verdict carried, so the walk goes on to the run that made
#     it, whose latest attempt holds a re-run's result), and a run whose code
#     jobs were all skipped: no verdict;
#   - a code job that failed, timed out or was cancelled: red, but for a
#     job of UNRUN_JOBS that no runner took (cancelled with no runner and
#     no step), which says nothing of the code (AP TestSpeed, D16-A): a
#     push to main counts it as not run, unless its last run that a runner
#     took, in an earlier attempt, did not pass: a re-run that no runner
#     took does not hide a failure (the jobs of every attempt are read);
#   - else green: the code jobs passed.
# Where no run on a commit gives a verdict and none carried one, its record
# does, read where What to test reads it: the Tested status on the commit,
# then on a merge's second parent, the pull request's head. Green, written
# by this workflow and opening with HEAD's fingerprint: green. Else the walk
# goes on.
# The walk ends red at a commit with other code, after CODE_WALK commits
# (100) or where the history ends: no run tested this code.
#
# Red exits 1 on a push and 0 with a warning on a pull request, which adds
# no code of its own; green exits 0. The summary names the run either way.
#
# CODE_CHECK=1 asks What to test's question before the run (AP SiteOnly,
# D81-A): is this code's verdict known? It waits for nothing and writes no
# summary. Exit 0: a run gave a verdict, green or red, or one is still
# going, which Code result will wait for; the run tests no code. Exit 1:
# no run tested this code, a merge whose run main's group cancelled while
# it waited among them; the run tests it. Exit 2: the history or the API
# could not be read; the run tests it too.
# Needs a full history, the guidelines (fingerprint.sh), GH_TOKEN with actions: read and statuses: read, and
# GITHUB_REPOSITORY; GITHUB_RUN_ID, GITHUB_EVENT_NAME and
# GITHUB_STEP_SUMMARY where GitHub sets them; UNRUN_JOBS, ci.yml's JSON
# object whose names are those jobs, optional. CODE_HEAD (HEAD) names the
# commit to judge, for a test by hand.
set -euo pipefail
# shellcheck source=packaging/ci-lib.sh
. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh"

head="$(git rev-parse --verify "${CODE_HEAD:-HEAD}^{commit}")"
deadline="${CODE_DEADLINE:-3600}"
walk="${CODE_WALK:-100}"
event="${GITHUB_EVENT_NAME:-push}"
repo="${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}"
self="${GITHUB_RUN_ID:-}"
cfg=GUIDELINES/config.ini
fpsh=GUIDELINES/shared/tools/fingerprint.sh
check="${CODE_CHECK:-}"
unrun_jobs="${UNRUN_JOBS:-}"
end=$((SECONDS + deadline))

# The verdict, said once: on stdout, in the summary, and as the exit code.
# Asked as a check, a verdict is known whatever its colour.
verdict() { # <green|red> <message>
	echo "$2"
	[ -z "$check" ] || exit 0
	if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
		{
			if [ "$1" = green ]; then echo "### The code passed"; else echo "### The code did not pass"; fi
			echo
			echo "$2"
		} >>"$GITHUB_STEP_SUMMARY"
	fi
	[ "$1" = green ] && exit 0
	if [ "$event" = pull_request ]; then
		echo "::warning::${2} The pull request changes documents alone, so it fails nothing here; main stays red until code fixes it."
		exit 0
	fi
	echo "::error::${2}"
	exit 1
}

# No run tested this code: red, or asked as a check, exit 1.
unknown() { # <message>
	if [ -n "$check" ]; then echo "$1"; exit 1; fi
	verdict red "$1"
}

# What could not be read: red, or asked as a check, exit 2.
unreadable() { # <message>
	if [ -n "$check" ]; then echo "$1"; exit 2; fi
	verdict red "$1"
}

# The paths that are not code, as exclusions; a value with pathspec magic
# cannot be negated by a prefix, so the code cannot be compared.
skip=()
while IFS= read -r p; do
	[ -n "$p" ] || continue
	case "$p" in :*) unreadable "${cfg} has a [ci] value with pathspec magic (${p}): the code cannot be compared." ;; esac
	skip+=(":!${p}")
done < <(git config -f "$cfg" --get-all ci.untested || true; git config -f "$cfg" --get-all ci.site || true)

# A run's jobs, one "<conclusion>\t<name>" a line, of the names the latest
# attempt (the highest run_attempt) lists, as it left each: "not taken" for
# a job cancelled with no runner and no step, "earlier <conclusion>" for one
# no runner took whose last run that a runner took, in an earlier attempt,
# did not pass. A name no job of the latest attempt carries is left out.
jobs_of() { # <run id>
	ci_run_jobs "$1" all |
		jq -rs '
			def state: if .status != "completed" then .status
				elif .conclusion == "cancelled" and (.runner_name // "") == "" and (.steps // [] | length) == 0 then "not taken"
				else .conclusion // "no conclusion" end;
			map(select((.name | type) == "string")) as $all
			| ([$all[] | .run_attempt // 1] | max) as $latest
			| ([$all[] | select((.run_attempt // 1) == $latest) | .name]) as $names
			| $all | group_by(.name)[] | select(.[0].name | IN($names[]))
			| sort_by(.run_attempt // 1)
			| (last | state) as $now
			| ([.[] | state | select(. != "not taken" and . != "skipped")] | last // "success") as $ran
			| "\(if $now == "not taken" and ($ran | IN("success", "neutral") | not) then "earlier \($ran)" else $now end)\t\(.[0].name)"'
}

# Whether a job no runner took says nothing of the code: one of UNRUN_JOBS.
unrun_job() { # <name>
	[ -n "$unrun_jobs" ] && jq -e --arg n "$1" 'type == "object" and has($n)' <<<"$unrun_jobs" >/dev/null 2>&1
}

# Whether a job is one of the code's: every job but the gate, the checks of
# documents, this one, the verdict and what follows it.
is_code_job() { # <name>
	case "$1" in
	"What to test" | Guidelines | Site | "Code result" | "All tests passed" | "Deploy site") return 1 ;;
	Build | "Build / "* | Release | "Release / "*) return 1 ;;
	# A job skipped, or cancelled before it started, shows the text of its
	# name expression, not the name it evaluates to (AP BranchCI, D2-A):
	# the verdict job and Guidelines then carry the manual run's name quoted
	# inside it, whatever GitHub makes of the rest.
	*"'All tests passed (manual run)'"* | *"'Guidelines (manual run)'"*) return 1 ;;
	esac
	return 0
}

# The run that wrote a commit's Tested status, where it is green, written by
# this workflow and for HEAD's code: the fingerprint opens its description.
tested_by() { # <sha>
	local line
	[ -n "$fp" ] || return 1
	line="$(gh api "repos/${repo}/commits/${1}/statuses?per_page=100" \
		--jq '[.[] | select(.context == "Tested")][0] | select(.state == "success" and .creator.login == "github-actions[bot]") | "\(.description) \(.target_url)"' 2>/dev/null || true)"
	[ "${line%% *}" = "$fp" ] || return 1
	echo "${line##* }"
}

# HEAD's code, as What to test fingerprints it; none, and no record counts.
fp="$("$fpsh" -q fingerprint "$head" 2>/dev/null)" || fp=""
[ -n "$fp" ] || echo "code-result: no fingerprint of ${head:0:12}; the Tested records are not read"

commit="$(git rev-parse --verify --quiet "${head}^1^{commit}")" ||
	unknown "${head:0:12} has no parent: no run tested its code."
n=0
while :; do
	git diff --quiet "$commit" "$head" -- . "${skip[@]}" ||
		unknown "No run tested this code: the walk reached ${commit:0:12}, which holds other code, without a verdict."
	carried_any=false
	runs="$(gh api "repos/${repo}/actions/workflows/ci.yml/runs?head_sha=${commit}&event=push&per_page=100" \
		--jq '.workflow_runs[] | "\(.id)\t\(.html_url)"')" ||
		unreadable "The runs on ${commit:0:12} could not be read."
	while IFS=$'\t' read -r id url; do
		{ [ -n "$id" ] && [ "$id" != "$self" ]; } || continue
		while :; do
			info="$(gh api "repos/${repo}/actions/runs/${id}" --jq '"\(.status) \(.conclusion // "-")"')" ||
				info="unreadable -"
			status="${info% *}" conclusion="${info#* }"
			[ "$status" != completed ] || break
			if [ -n "$check" ]; then
				echo "Run ${url} on ${commit:0:12} is ${status}: Code result will wait for its verdict."
				exit 0
			fi
			[ "$SECONDS" -lt "$end" ] ||
				verdict red "Run ${url} on ${commit:0:12} did not finish within ${deadline} s."
			echo "code-result: run ${id} on ${commit:0:12} is ${status}; waiting"
			sleep 20
		done
		[ "$conclusion" != cancelled ] || { echo "code-result: run ${id} was cancelled; no verdict"; continue; }
		jobs="$(jobs_of "$id")" || unreadable "The jobs of run ${url} could not be read."
		carried=false passed=false bad=""
		while IFS=$'\t' read -r c name; do
			[ -n "$name" ] || continue
			if [ "$name" = "Code result" ]; then
				[ "$c" = skipped ] || carried=true
				continue
			fi
			is_code_job "$name" || continue
			case "$c" in
			success) passed=true ;;
			skipped | neutral) ;;
			"not taken") unrun_job "$name" || bad="${bad}${bad:+, }${name} (cancelled before a runner took it)" ;;
			"earlier "*) bad="${bad}${bad:+, }${name} (${c#earlier } in an earlier attempt, no runner since)" ;;
			*) bad="${bad}${bad:+, }${name} (${c})" ;;
			esac
		done <<<"$jobs"
		if [ "$carried" = true ]; then
			echo "code-result: run ${id} carried a verdict; on to the run that made it"
			carried_any=true
			continue
		fi
		[ -z "$bad" ] || verdict red "The code failed in run ${url} on ${commit:0:12}: ${bad}."
		[ "$passed" = true ] && verdict green "The code passed in run ${url} on ${commit:0:12}."
		echo "code-result: run ${id} tested no code; no verdict"
	done <<<"$runs"
	if [ "$carried_any" = false ]; then
		for sha in "$commit" $(git rev-parse --verify --quiet "${commit}^2^{commit}" || true); do
			by="$(tested_by "$sha")" &&
				verdict green "The code passed earlier: ${commit:0:12}'s runs gave no verdict, and the Tested status on ${sha:0:12}, written by ${by}, holds this code's fingerprint."
		done
		echo "code-result: no Tested record on ${commit:0:12} for this code"
	fi
	n=$((n + 1))
	[ "$n" -lt "$walk" ] || unknown "No run tested this code within ${walk} commits."
	commit="$(git rev-parse --verify --quiet "${commit}^1^{commit}")" ||
		unknown "No run tested this code: the history ends."
done
