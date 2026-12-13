#!/usr/bin/env bash
# Whether the files a pull request changes can reach the Debian package jobs
# and Race (AP SteadyTests, D138-A; GUIDELINES/project/CI.md, section 2).
# The job Reach of ci.yml calls it on a pull request that tests code and
# writes its two answers, deb and race, into its outputs; every other run
# leaves both true.
#
# Usage:
#   ci-reach.sh                the changed files on stdin, one repository path
#                              a line, as git diff --no-renames --name-only
#                              gives them; prints deb=<true|false> and
#                              race=<true|false> on stdout, the reasons on
#                              stderr
#   ci-reach.sh prepare <dir>  what the answers are made from, kept in <dir>
#   ci-reach.sh decide <dir>   the answers from a prepared <dir>, the files on
#                              stdin as above
# The last two are the first in halves, for the guard test
# (packaging/ci_reach_test.go), which asks one closure about many lists.
# CI_REACH_ROOT names the checkout to read, the script's own by default.
#
# A job is reached, and its answer true, where some changed file
#   - lies below the directory of a package in the job's closure: the packages
#     the job builds or tests and everything they and their tests import, as
#     `go list -deps -test` gives them. Any file there counts, Go, testdata,
#     what go:embed takes, a sub-directory, a package nested below that the
#     closure lacks (for Race but for the web UI's files that are no Go
#     files, below);
#   - is one of the job's other inputs: go.mod, go.sum, go.work, go.work.sum,
#     a vendor/ at the root, the Makefile, .gitattributes,
#     .github/workflows/ci.yml, .github/actions/, the web UI's directory
#     internal/server/ui/ (for Race but for the files that are no Go files,
#     below), its bundler tools/uibundle/, third_party/ and
#     packaging/ (which holds the files nfpm and the Debian container tests
#     take, Race's report and cache scripts, and a package of both closures,
#     as embed.go is in it). .gitattributes is one because it sets the line
#     endings of the files that are built and embedded, and the export of
#     the tree; .gitignore is none: it decides what git adds and shows, not
#     what a checkout holds or a job builds, and git describe --dirty, which
#     is in the Debian package's version, reads tracked files only;
#   - is named by a Go source of the closure, outside its comment lines, since
#     a test reads files across the repository (internal/server reads
#     docs/api-v1-openapi.yaml): by its path or, if it is no markdown
#     document, by a directory of it of two path components or more, named as
#     a whole (a string that ends in it). A file at the root, with no
#     directory to its name, is named only as a path that climbs to it,
#     "../../README.md": the bare word, as a file's name in a comparison, in
#     a message, at the end of another path (packaging/README.md,
#     preact/LICENSE) or joined to a directory by a string (dir + "/README.md"),
#     names no file of the root. A test that joins the root and a bare
#     "README.md" is missed by that: the rare read, for the many words. A
#     directory is no name for the
#     documents in it: internal/server's test that walks ../../docs is run by
#     Vet and test and armv6 too, which stay unfiltered, and Race adds only
#     the race detector to it, which no document changes. The Go files of
#     packaging/ are left out of those read: packaging/ is an input as a
#     whole, and its tests, which no job but Vet and test runs, name the paths
#     of CI as data, every one of them a name for a file that is no input.
# Everything else does not reach it: a tool no closure package imports and no
# closure source names, a document no closure source names, another
# workflow, a Kotlin file of the app.
#
# The web UI, for Race alone (AP SteadyTests, D139-A). A changed file that
# lies below internal/server/ui/ and is no .go file is no reason for Race: it
# is left out of the list before any rule above is asked of it, so it is no
# file below a package's directory, no input and no file that a Go source
# names. The directory holds the web UI and no Go package: the parts' sources
# (.ts, .tsx), which make ui bundles into the bundle the server embeds, the
# scripts, style sheet, pages and partials the browser runs (.js, .css,
# .html), the texts, images, manifest and vendored script the server embeds
# (.json, .txt, .svg, .png, .ico, .webmanifest, .js) and notes only a test
# reads (a README, licences, the brand's marker .make_brand). Every non-Go
# file there is data, what the Go build embeds, what the browser runs or what
# make ui bundles into the first; none is a Go build input of another kind:
# no go:generate names one, internal/server/ui.go holds the directory's one
# go:embed, and no test of Race's closure is built for -race alone. Race adds
# only the race detector to the Go tests, which watches Go code and its
# goroutines, and no script, style, page or text changes what a race there
# would find. Vet and test run the same Go tests without -race and stay
# unfiltered, so a UI file that breaks a Go test (internal/server's tests read
# and check the UI's files) is still caught there. A .go file below the
# directory, if one is ever added, is Go code and reaches Race as any does,
# and so does a list with a UI file and a Go file, through the Go file. The
# Debian jobs keep counting every file of the directory, since their package
# embeds the web UI. Not asked here, and left as they are: third_party/, where
# vendored scripts lie beside Go packages of both closures (bytemare-ksf,
# rsc-qr) and files that Go tests read, and tools/uibundle/, a module of its
# own that no closure package imports and make ui runs before the Go jobs;
# both still reach both jobs.
#
# The closures. The Debian jobs: the Makefile's PKG as `make packages` builds
# it, for linux/amd64, linux/arm64 and linux/arm (GOARM=6) without cgo, the
# three together; the jobs run no Go test, but the imports of the named
# packages' tests are counted all the same, the cheaper error (go list -test
# adds the tests of the packages it is given, not of those they import). Race:
# the Makefile's RACEPKGS on the runner's linux/amd64 with -race, their tests
# among them. Both are read from the Makefile, never copied, and only where
# the Makefile assigns the variable exactly once, as VAR = value or
# VAR := value at the start of a line, and includes nothing. Anything else
# (a second assignment, +=, ?=, a conditional, target-specific or exported
# one, an include) fails safe: the answer is true for both.
#
# FAIL SAFE: on any doubt both answers are true, the reason on stderr, exit
# status 0: no go on the PATH, a Makefile or a go list that cannot be read,
# an error of go list other than an embed pattern that matches no file (git
# keeps no bundle of the web UI: make ui writes internal/server/ui/parts.js
# and connect-parts.js), an empty closure, no changed file, a path that is
# absolute, quoted, or has a .. or a backslash in it, a half (the closures
# or the decision) that takes more than five minutes. A caller takes an
# answer that is not exactly true or false for true.
#
# The checkout needs Go and its modules (the first go list downloads them);
# it needs no bundle of the web UI and no history.
set -euo pipefail
shopt -s inherit_errexit 2>/dev/null || true

self="${BASH_SOURCE[0]}"
export LC_ALL=C

# The web UI's directory, whose files that are no Go files Race leaves out
# (the header says why).
ui_dir=internal/server/ui/

say() { echo "ci-reach: $*" >&2; }

# The answer where anything is in doubt.
fail_safe() { # <why>
	say "$1: the Debian package jobs and Race are needed."
	echo "deb=true"
	echo "race=true"
}

job_label() { # <deb|race>
	case "$1" in
	deb) echo "the Debian package jobs" ;;
	race) echo "Race" ;;
	esac
}

# ---- The inner halves, which run as `bash $self --inner <half> ...`: a
# failure is the half's exit status, and nothing here needs to catch it. ----

# makefile_value <variable>: its value in the Makefile, where the Makefile
# says it once, as VAR = value or VAR := value at the start of a line, and
# includes nothing, which could say it again. Any other way of assigning it,
# a second line, += ?= a conditional or a target's included, fails.
makefile_value() {
	local var=$1 hits n=0 line v
	if grep -qE '^-?include[[:space:]]' Makefile; then
		say "the Makefile includes another file, which may assign $var"
		return 1
	fi
	# Every line that has the variable on the left of an assignment, a
	# comment aside: its own line, a target's (race: VAR = ...), an exported
	# one, += and the rest.
	hits="$(grep -E "(^|[^A-Za-z0-9_])${var}[[:space:]]*[-+:?!]*=" Makefile | grep -vE '^[[:space:]]*#' || true)"
	while IFS= read -r line; do
		if [ -n "$line" ]; then
			n=$((n + 1))
		fi
	done <<<"$hits"
	if [ "$n" -ne 1 ]; then
		say "the Makefile assigns $var in $n places, and only one plain assignment is read"
		return 1
	fi
	v="$(printf '%s\n' "$hits" | sed -n -E "s/^${var}[[:space:]]*:?=[[:space:]]*//p")"
	# Trailing blanks are no part of the value.
	v="${v%"${v##*[![:space:]]}"}"
	case "$v" in
	"" | *[!A-Za-z0-9_./\ -]*)
		say "the Makefile's $var is not VAR = value at the start of a line, or is empty, or has a character it was not read for: '$v'"
		return 1
		;;
	esac
	printf '%s\n' "$v"
}

# list_dirs <packages...>: the directories of the packages and of all they
# and their tests import, as paths from the root, one a line. The platform is
# the environment's (GOOS, GOARCH, GOARM, CGO_ENABLED).
list_dirs() {
	local out line dir err rel log
	# go's standard error is the modules it downloads on a cold cache, said
	# only where the command fails.
	log="$(mktemp)"
	out="$(GOWORK=off go list -e -deps -test -f '{{.Dir}}|{{with .Error}}{{.Err}}{{end}}' "$@" 2>"$log")" || {
		say "go list failed: $(tail -n 3 "$log" | tr '\n' ' ')"
		rm -f "$log"
		return 1
	}
	rm -f "$log"
	while IFS= read -r line; do
		dir="${line%%|*}" err="${line#*|}"
		if [ -n "$err" ]; then
			# The web UI's bundle is no file of git's; the package that
			# embeds it still lists what it imports.
			case "$err" in
			pattern\ *:\ no\ matching\ files\ found) ;;
			*)
				say "go list: $err"
				return 1
				;;
			esac
		fi
		# A path from the root, "." for the root's own package, nothing for
		# a directory outside the checkout (the standard library, modules).
		if [ "$dir" = "$root_physical" ] || [ "$dir" = "$root_logical" ]; then
			echo "."
			continue
		fi
		for rel in "${dir#"$root_physical"/}" "${dir#"$root_logical"/}"; do
			if [ "$rel" != "$dir" ]; then
				printf '%s\n' "$rel"
				break
			fi
		done
	done <<<"$out"
}

# corpus <dirs file> <out file>: the Go files of the directories without
# their comment lines, which are a note and no name for a file, and without
# those of packaging/ (an input as a whole, the header says why).
corpus() {
	local d
	local -a files
	: >"$2"
	while IFS= read -r d; do
		[ "$d" != packaging ] || continue
		files=("$d"/*.go)
		[ -e "${files[0]}" ] || continue
		sed -E '/^[[:space:]]*\/\//d' "${files[@]}" >>"$2"
	done <"$1"
}

# inner_prepare <dir>: each job's closure, and the corpus of its Go files.
inner_prepare() {
	local dir=$1 job arch pkg racepkgs
	command -v go >/dev/null || {
		say "no go on the PATH"
		return 1
	}
	if [ ! -f go.mod ] || [ ! -f Makefile ]; then
		say "$(pwd) is no checkout of the project: go.mod or the Makefile is missing"
		return 1
	fi
	pkg="$(makefile_value PKG)"
	racepkgs="$(makefile_value RACEPKGS)"
	: >"$dir/deb.raw"
	for arch in amd64 arm64 arm; do
		# shellcheck disable=SC2086 # the Makefile's value is a list of packages
		GOOS=linux GOARCH="$arch" GOARM=6 CGO_ENABLED=0 list_dirs $pkg >>"$dir/deb.raw"
	done
	# shellcheck disable=SC2086 # as above
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 list_dirs -race $racepkgs >"$dir/race.raw"
	for job in deb race; do
		sort -u "$dir/$job.raw" >"$dir/$job.dirs"
		[ -s "$dir/$job.dirs" ] || {
			say "go list gave no package of the repository for $(job_label "$job")"
			return 1
		}
		corpus "$dir/$job.dirs" "$dir/$job.corpus"
	done
	: >"$dir/ok"
}

# re_escape <string>: as a literal in an extended regular expression.
re_escape() {
	# The dot comes after the first bracket: "[." would open a collating symbol.
	printf '%s\n' "$1" | sed -e 's/[].[*^$+?(){}|\\]/\\&/g'
}

# needles <path>: the patterns by which a Go source names the file, or a
# directory of it: the file's path, and for a file that is no markdown
# document the directories above it of two path components or more, named as
# a whole. A file at the root has no directory in its path, and is named only
# by a path that climbs to it (../../README.md), never as a bare word or
# as the tail of a directory's name joined to it (dir + "/README.md").
needles() {
	local p=$1 d esc
	# Assigned first, so that a sed that fails ends the half (errexit).
	esc="$(re_escape "$p")"
	if [[ "$p" != */* ]]; then
		printf '\\.\\./%s([^A-Za-z0-9_-]|$)\n' "$esc"
		return 0
	fi
	printf '(^|[^A-Za-z0-9_-])%s([^A-Za-z0-9_-]|$)\n' "$esc"
	case "$p" in *.md) return 0 ;; esac
	d="$p"
	while [[ "$d" == */* ]]; do
		d="${d%/*}"
		case "$d" in
		*/*)
			esc="$(re_escape "$d")"
			printf '(^|[^A-Za-z0-9_-])%s/?["'"'"'`]\n' "$esc"
			;;
		esac
	done
}

# by_place <dirs file> <list>: the first changed file below a directory of
# the closure or an input of the job, and how, as "<path><TAB><how>"; nothing
# where there is none. The web UI's directory is an input for every job; for
# Race, inner_decide has left its non-Go files out of the list it is given.
by_place() {
	awk -v OFS='\t' '
	FNR == NR { dirs[$0] = 1; next }
	{
		p = $0
		if ("." in dirs) {
			print p, "lies below the root, which holds a package the job builds or tests"
			exit
		}
		if (p == "go.mod" || p == "go.sum" || p == "go.work" || p == "go.work.sum" || p == "Makefile" || p == ".gitattributes" || p == ".github/workflows/ci.yml") {
			print p, "is an input of the job"
			exit
		}
		if (p ~ /^(\.github\/actions|internal\/server\/ui|tools\/uibundle|third_party|packaging|vendor)\//) {
			print p, "is an input of the job"
			exit
		}
		d = p
		while (match(d, /\/[^\/]*$/)) {
			d = substr(d, 1, RSTART - 1)
			if (d in dirs) {
				print p, "lies below " d ", a package the job builds or tests"
				exit
			}
		}
	}' "$1" "$2"
}

# grep_names <patterns file> <corpus>: whether a pattern matches, and a grep
# that failed is no answer.
grep_names() {
	local rc=0
	grep -qE -f "$1" "$2" || rc=$?
	[ "$rc" -le 1 ] || {
		say "grep failed ($rc)"
		return 2
	}
	return "$rc"
}

# by_name <corpus> <list>: the first changed file that a Go source of the
# closure names (needles), and how; nothing where there is none.
by_name() {
	local corpus=$1 list=$2 pats p rc=0
	pats="$(mktemp)"
	while IFS= read -r p; do
		[ -z "$p" ] || needles "$p"
	done <"$list" >"$pats"
	# Most lists name nothing, which one search tells; only a hit is searched
	# for file by file.
	grep_names "$pats" "$corpus" || rc=$?
	case "$rc" in
	0)
		while IFS= read -r p; do
			[ -n "$p" ] || continue
			needles "$p" >"$pats"
			rc=0
			grep_names "$pats" "$corpus" || rc=$?
			case "$rc" in
			0)
				printf '%s\t%s\n' "$p" "is named by a Go file of a package the job builds or tests"
				break
				;;
			1) ;;
			*) return 1 ;;
			esac
		done <"$list"
		;;
	1) ;;
	*) return 1 ;;
	esac
	rm -f "$pats"
}

# check_list <list>: at least one path, and each one that git gives and the
# closure can be compared with.
check_list() {
	local p n=0
	while IFS= read -r p; do
		[ -n "$p" ] || continue
		case "$p" in
		/* | \"* | *\\* | ./* | ../* | */../* | */.. | .. | *$'\t'*)
			say "an unexpected path: $p"
			return 1
			;;
		esac
		n=$((n + 1))
	done <"$1"
	[ "$n" -gt 0 ] || {
		say "no changed file is listed"
		return 1
	}
}

# race_list <list> <out>: the changed files Race looks at, written to <out>:
# the list but for the files below the web UI's directory that are no .go
# files (AP SteadyTests, D139-A). Prints how many it left out.
race_list() {
	: >"$2"
	awk -v ui="$ui_dir" -v out="$2" '
	index($0, ui) == 1 && $0 !~ /\.go$/ { left++; next }
	{ print > out }
	END { close(out); print left + 0 }' "$1"
}

# inner_decide <dir> <list>: the two answers, the reasons on stderr.
inner_decide() {
	local dir=$1 list=$2 job answer hit count seen left
	check_list "$list"
	count="$(grep -c . "$list")"
	for job in deb race; do
		answer=false seen="$list" left=0
		if [ "$job" = race ]; then
			# Applied before every rule of the job, the Debian jobs' list
			# whole: the package embeds the web UI.
			seen="$(mktemp)"
			left="$(race_list "$list" "$seen")"
			# A count that is no number is doubt, and ends the half.
			case "$left" in
			"" | *[!0-9]*)
				say "race_list gave '$left', no count"
				return 1
				;;
			esac
			if [ "$left" -eq "$count" ]; then
				say "$(job_label race): leaves out all $count changed files, which lie below $ui_dir and are no Go files."
			elif [ "$left" -gt 0 ]; then
				say "$(job_label race): leaves out $left of the $count changed files, which lie below $ui_dir and are no Go files."
			fi
		fi
		hit=""
		# What is left of the list for the job: the lines race_list left out
		# are every one a non-blank line (they begin with the directory's
		# name), and count is the list's non-blank lines, so the difference is
		# exactly the non-blank lines of $seen. It is a plain count and not a
		# search of $seen, where an error of grep would read as an empty list
		# and Race would answer false. None left: nothing is left to reach it.
		if [ "$left" -lt "$count" ]; then
			hit="$(by_place "$dir/$job.dirs" "$seen")"
			[ -n "$hit" ] || hit="$(by_name "$dir/$job.corpus" "$seen")"
		fi
		[ "$seen" = "$list" ] || rm -f "$seen"
		if [ -n "$hit" ]; then
			answer=true
			say "$(job_label "$job"): ${hit%%$'\t'*} ${hit#*$'\t'}."
		elif [ "$left" -eq "$count" ]; then
			: # all of them were left out: said above
		elif [ "$left" -gt 0 ]; then
			say "$(job_label "$job"): none of the remaining $((count - left)) changed files reaches what the job builds or tests."
		else
			say "$(job_label "$job"): none of the $count changed files reaches what the job builds or tests."
		fi
		echo "${job}=${answer}"
	done
}

# ---- The halves a caller meets: whatever the inner half does, they answer. ----

# run_inner <args...>: the inner half in a shell of its own, so that errexit
# is the half's whole story, within five minutes where timeout exists.
run_inner() {
	if command -v timeout >/dev/null; then
		timeout 300 bash "$self" --inner "$@"
	else
		bash "$self" --inner "$@"
	fi
}

# valid <output>: exactly the two answers.
valid() {
	case "$1" in
	$'deb=true\nrace=true' | $'deb=true\nrace=false' | $'deb=false\nrace=true' | $'deb=false\nrace=false') return 0 ;;
	esac
	return 1
}

public_prepare() { # <dir>
	run_inner prepare "$1" || {
		rm -f "$1/ok"
		say "no closure could be made"
	}
}

public_decide() { # <dir>, the list on stdin
	local list out
	list="$(mktemp)"
	cat >"$list"
	if [ -f "$1/ok" ] && out="$(run_inner decide "$1" "$list")" && valid "$out"; then
		echo "$out"
	else
		fail_safe "no answer could be made"
	fi
	rm -f "$list"
}

case "${1:-}" in
--inner)
	# The root of the checkout, which the directories of go list are made
	# relative to, as it is named and as it resolves.
	root="${CI_REACH_ROOT:-$(cd "$(dirname "$self")/.." && pwd)}"
	cd "$root"
	root_logical="$(pwd)" root_physical="$(pwd -P)"
	shift
	case "$1" in
	prepare) inner_prepare "$2" ;;
	decide) inner_decide "$2" "$3" ;;
	esac
	;;
prepare)
	# The inner half changes directory: <dir> by its absolute path.
	public_prepare "$(cd "${2:?usage: ci-reach.sh prepare <dir>}" && pwd)"
	;;
decide)
	# A <dir> that is none holds no closure, which public_decide answers for.
	public_decide "$(cd "${2:?usage: ci-reach.sh decide <dir>}" 2>/dev/null && pwd || printf '%s' "$2")"
	;;
"")
	work="$(mktemp -d)"
	trap 'rm -rf "$work"' EXIT
	public_prepare "$work"
	public_decide "$work"
	;;
*)
	echo "usage: ci-reach.sh [prepare <dir> | decide <dir>]" >&2
	exit 2
	;;
esac
