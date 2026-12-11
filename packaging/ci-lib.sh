# shellcheck shell=bash
# What CI's scripts share (AP CILibrary; GUIDELINES/project/CI.md, section
# 2). A script sources it from its own directory; it is never run. Sourcing
# it sets no shell option, checks nothing and runs no command: it defines
# functions, and constants and what the functions fill, whose names open
# with CI_.

# The jobs asked for in a page of a run's listing (D1-C). With filter=all a
# run lists the jobs of every attempt, and GitHub answered the second page
# of 100 of such a run with HTTP 502 after about 10 s, each time it was
# asked (run 48332053039, 252 jobs over 7 attempts, 2026-12-11), so a retry
# would not have helped. Every page of 41 was answered, the slowest in 8.3 s.
CI_JOBS_PER_PAGE=41

# The jq definitions CI's scripts share, which a script puts before its
# program: jq "${CI_JQ_DEFS}"'…'.
#   not_taken: whether no runner took the job, which then says nothing of
#     the code (AP TestSpeed, D5-A, D16-A): it ended cancelled, with no
#     runner and no step.
#   last_ran: of an array of one job's runs, how the last one that a runner
#     took ended, skipped runs left out: its conclusion, or its status while
#     it has not ended; null where a runner took none. By it a re-run that no
#     runner took does not hide the failure before it (D16-A).
# shellcheck disable=SC2034 # read by the scripts that source this file
CI_JQ_DEFS='
def not_taken: .conclusion == "cancelled" and (.runner_name // "") == "" and (.steps // [] | length) == 0;
def last_ran:
	map(select(.conclusion != "skipped" and (not_taken | not))) | sort_by(.run_attempt // 1) | last
	| if . == null then null elif .status != "completed" then .status else .conclusion // "no conclusion" end;
'

# ci_run_jobs <run id> <latest|all>: the run's jobs, one JSON object a
# line: latest gives each job's last run, all its runs in every attempt.
# Every page is read, as a latest attempt alone can hold more jobs than one.
# It is one command, so that its exit status is the function's: set -e does
# not reach into $(…) or the left of ||, where a caller has a handler of its
# own. Its output counts only where it succeeds: gh writes an HTTP error's
# body to stdout, after the pages it had read. Needs GH_TOKEN with actions:
# read, and GITHUB_REPOSITORY.
ci_run_jobs() { # <run id> <latest|all>
	gh api --paginate "repos/${GITHUB_REPOSITORY}/actions/runs/${1}/jobs?filter=${2}&per_page=${CI_JOBS_PER_PAGE}" --jq '.jobs[]'
}

# ci_tested_status <sha>: the commit's Tested status where it is green and
# written by ci.yml's runs, as github-actions[bot]: "<description><TAB><URL>",
# the URL naming the run that wrote it; else nothing, as where the statuses
# cannot be read, and it succeeds either way. gh api writes an HTTP error's
# body to stdout, so what it printed counts only where it succeeded: taken
# for a description, the body was a record without mac= and win=, which the
# nightly pick reads as both jobs passed. Needs GH_TOKEN with statuses:
# read, and GITHUB_REPOSITORY.
ci_tested_status() { # <sha>
	local status
	status="$(gh api "repos/${GITHUB_REPOSITORY}/commits/${1}/statuses?per_page=100" \
		--jq '[.[] | select(.context == "Tested")][0] | select(.state == "success" and .creator.login == "github-actions[bot]") | "\(.description // "")\t\(.target_url)"' 2>/dev/null)" || return 0
	[ -z "$status" ] || printf '%s\n' "$status"
}

# ci_push_runs <sha>: ci.yml's runs that a push started on the commit, a
# tag's push among them, "<id><TAB><URL>" a line, as GitHub lists them, up
# to 100. Fails where the listing fails, and prints nothing then, so that no
# caller takes the words of an error's body, which gh writes to stdout, for
# runs. Needs GH_TOKEN with actions: read, and GITHUB_REPOSITORY.
ci_push_runs() { # <sha>
	local runs
	runs="$(gh api "repos/${GITHUB_REPOSITORY}/actions/workflows/ci.yml/runs?head_sha=${1}&event=push&per_page=100" \
		--jq '.workflow_runs[] | "\(.id)\t\(.html_url)"')" || return
	[ -z "$runs" ] || printf '%s\n' "$runs"
}

# ci_not_code <config.ini>: the paths that are not code, the values of [ci]
# untested and [ci] site, blank ones left out, into the array CI_NOT_CODE as
# git pathspecs that exclude them. Fails at a value with pathspec magic, one
# that opens with ":", which a prefix cannot negate, and leaves it in
# CI_NOT_CODE_BAD. It fills variables, so it is never called in $(…).
CI_NOT_CODE=()
CI_NOT_CODE_BAD=""
ci_not_code() { # <config.ini>
	local p
	CI_NOT_CODE=() CI_NOT_CODE_BAD=""
	while IFS= read -r p; do
		[ -n "$p" ] || continue
		case "$p" in :*)
			# shellcheck disable=SC2034 # read by the caller
			CI_NOT_CODE_BAD="$p"
			return 1
			;;
		esac
		CI_NOT_CODE+=(":!${p}")
	done < <(git config -f "$1" --get-all ci.untested || true; git config -f "$1" --get-all ci.site || true)
}
