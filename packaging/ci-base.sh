#!/usr/bin/env bash
# The base of a manual run of ci.yml (AP BranchCI; GUIDELINES/project/CI.md,
# section 2): the branch the run's HEAD would be merged into, as the closest
# of origin/main and the origin/maint/* branches, so that the commit-message
# check of Guidelines reads the branch's own commits, base..HEAD, and not
# those a maintenance branch holds that main has not yet received.
#
# Closest is the fewest commits in <branch>..HEAD (git rev-list --count);
# origin/main wins a tie. Prints that branch's name, origin/ included. Fails
# with a message on stderr where the repository has none of them, as a clone
# that did not fetch every branch.
set -euo pipefail

best="" bestn=""
consider() { # <ref>
	local n
	git rev-parse --verify --quiet "refs/remotes/$1^{commit}" >/dev/null || return 0
	n="$(git rev-list --count "refs/remotes/$1..HEAD")"
	if [ -z "$bestn" ] || [ "$n" -lt "$bestn" ]; then
		best="$1" bestn="$n"
	fi
}

# main first, so that a tie keeps it: only a smaller count replaces it.
consider origin/main
while IFS= read -r ref; do
	consider "$ref"
done < <(git for-each-ref --format='%(refname:strip=2)' 'refs/remotes/origin/maint/*' | sort -V)

if [ -z "$best" ]; then
	echo "ci-base.sh: no origin/main and no origin/maint/* in this repository: the checkout must hold every branch (fetch-depth: 0)." >&2
	exit 1
fi
echo "$best"
