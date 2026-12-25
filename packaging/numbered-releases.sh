#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# numbered-releases.sh [--tags]: the published releases of $GITHUB_REPOSITORY
# that a numbered version tag names (not a draft, not release/devel), one
# JSON object a line: its tag and its assets' names and API URLs. With
# --tags, the tags alone, sorted, for a run that compares two listings
# (release.yml's apt-build). A listing that fails is exit 1 and prints
# nothing. Needs GH_TOKEN, gh and jq.
set -euo pipefail

mode=${1:-}
case "$#:$mode" in 0: | 1:--tags) ;; *) echo "usage: numbered-releases.sh [--tags]" >&2; exit 2 ;; esac
repo=${GITHUB_REPOSITORY:?}
rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not)
	| select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$"))
	| {tag: .tag_name, assets: [.assets[] | {name, url}]}') || {
	echo "numbered-releases.sh: the releases of $repo are not listed" >&2
	exit 1
}
if [ "$mode" = --tags ]; then
	jq -r .tag <<<"$rows" | LC_ALL=C sort
else
	printf '%s\n' "$rows"
fi
