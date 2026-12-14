#!/usr/bin/env bash
# The Go build and module caches of one of CI's heavy Go jobs, Vet and
# test, Race, armv6 (ARM runner) and the Debian package jobs (AP
# TestSpeed, D10-A; AP SteadyTests, D141-D; GUIDELINES/project/CI.md,
# section 3): their paths and keys as the step's outputs for
# actions/cache/restore and actions/cache/save, and whether the run
# saves (save=true: a push to main alone; a pull request's cache would be
# its own, and a tag's would only take the quota).
# A key is the job's name (Race, armv6 and the Debian jobs build
# otherwise than Vet and test), the runner's system and CPU, the Go
# version, the hash of go.sum and tools/uibundle/go.sum, and the ISO
# week: a new cache each week and with each new Go or go.sum, saved by
# the first run of the job on main that does not find it; a run restores
# the newest with the same Go and go.sum, or else the newest with the
# same Go. The Debian jobs' key (deb) also carries the Makefile's
# NFPM_VERSION, in the same hash: nfpm runs through go run at that
# version, and its modules are no part of go.sum. The hash of every
# other job is of the two go.sum files alone, as it was before deb, so
# that their caches still hit. Their sizes: GUIDELINES/project/CI.md,
# section 3.
# A go command that builds trims the build cache once a day of what was
# last used five days before or more; with the restored files' times,
# that was the whole of a cache saved five days before. A run that saves
# nothing (a pull request, a tag, a push to main that found the week's
# key) holds the trim off once the cache is restored (hold), so that it
# builds with all of it; a push to main that saves trims as Go does, so
# that what it saves is what main used in the last five days.
# usage: packaging/go-cache.sh key <job>, then packaging/go-cache.sh hold
# after the restore; in the checkout, after setup-go.
set -euo pipefail

# nfpm_version prints the version of nfpm that the Makefile pins, read
# from its NFPM_VERSION line and never copied. It is an error where the
# Makefile has no such line, or more than one, or one that is not a single
# word, or one whose word is no pinned version (vMAJOR.MINOR.PATCH, with
# a pre-release or build suffix at most): `latest` or `$(X)` would make a
# key that never changes while nfpm does. So the key is never made from
# something else than a version.
nfpm_version() {
	local v
	v="$(sed -n 's/^NFPM_VERSION[[:space:]]*[:?]\{0,1\}=[[:space:]]*//p' Makefile | sed 's/[[:space:]]*$//')"
	case "$v" in
	'' | *[[:space:]]*)
		echo "the Makefile has no single line NFPM_VERSION = <version>: ${v:-none}" >&2
		exit 2
		;;
	esac
	if ! printf '%s\n' "$v" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$'; then
		echo "the Makefile's NFPM_VERSION is no pinned version (vX.Y.Z): ${v}" >&2
		exit 2
	fi
	printf '%s\n' "$v"
}

case "${1:-}" in
key)
	job="${2:?usage: go-cache.sh key <job>}"
	case "$job" in *[!a-z0-9]*)
		echo "a job's name is lower-case letters and digits: ${job}" >&2
		exit 2
		;;
	esac
	# The hash of every job but deb is of the two go.sum files alone. An
	# assignment, so that a Makefile nfpm_version refuses ends the script.
	nfpm=""
	[ "$job" != deb ] || nfpm="$(nfpm_version)"
	sums="$({
		cat go.sum tools/uibundle/go.sum
		[ -z "$nfpm" ] || printf 'nfpm %s\n' "$nfpm"
	} | sha256sum | cut -c1-16)"
	same="go-${job}-${RUNNER_OS:?}-${RUNNER_ARCH:?}-$(go env GOVERSION)-"
	save=false
	[ "${GITHUB_EVENT_NAME:-}:${GITHUB_REF:-}" != push:refs/heads/main ] || save=true
	{
		echo "path<<GO_CACHE_PATHS"
		go env GOCACHE GOMODCACHE
		echo "GO_CACHE_PATHS"
		echo "key=${same}${sums}-$(date -u +%G-W%V)"
		echo "restore-keys<<GO_CACHE_KEYS"
		echo "${same}${sums}-"
		echo "${same}"
		echo "GO_CACHE_KEYS"
		echo "save=${save}"
	} >>"${GITHUB_OUTPUT:?}"
	;;
hold)
	# trim.txt holds the time of Go's last trim, which a restored cache
	# brought from the run that saved it.
	gocache="$(go env GOCACHE)"
	mkdir -p "$gocache"
	date +%s >"${gocache}/trim.txt"
	;;
*)
	echo "usage: go-cache.sh key <job> | hold" >&2
	exit 2
	;;
esac
