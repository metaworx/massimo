# shellcheck shell=bash
# What CI's scripts share (AP CILibrary; GUIDELINES/project/CI.md, section
# 2). A script sources it from its own directory; it is never run. Sourcing
# it sets no shell option, checks nothing and runs no command: it defines
# constants, whose names open with CI_, and functions.

# The jobs asked for in a page of a run's listing (D1-C). With filter=all a
# run lists the jobs of every attempt, and GitHub answered the second page
# of 100 of such a run with HTTP 502 after about 10 s, each time it was
# asked (run 48332053039, 252 jobs over 7 attempts, 2026-12-11), so a retry
# would not have helped. Every page of 41 was answered, the slowest in 8.3 s.
CI_JOBS_PER_PAGE=41

# ci_run_jobs <run id> <latest|all>: the run's jobs, one JSON object a
# line: latest gives each job's last run, all its runs in every attempt.
# Every page is read, as a latest attempt alone can hold more jobs than one.
# It is one command, so that its exit status is the function's: set -e does
# not reach into $(…) or the left of ||, where a caller has a handler of its
# own. Needs GH_TOKEN with actions: read, and GITHUB_REPOSITORY.
ci_run_jobs() { # <run id> <latest|all>
	gh api --paginate "repos/${GITHUB_REPOSITORY}/actions/runs/${1}/jobs?filter=${2}&per_page=${CI_JOBS_PER_PAGE}" --jq '.jobs[]'
}
