# Builds the massimo binary with the version taken from the nearest git tag
# (semantic versioning: tag releases as vMAJOR.MINOR.PATCH) and the
# flavour it is released as (see internal/update). Only the version tags
# count: the rolling builds' tags (release/devel) are no version. A build
# between tags is git describe's name for it, v0.18.0-alpha.2-3-gabc1234,
# of the nearest tag of the release line of packaging/line where it has one
# (a merge upward may bring in an older line's nearer tag), else of the
# nearest tag, except where the line is above that tag's: then it is named
# for the line, v0.19.0-0.dev-4242-gabc1234 (packaging/version.sh, which the
# Makefile is asked from where it is, so that a make of another directory's
# repository reads that repository's line).

VERSION_SH := $(dir $(lastword $(MAKEFILE_LIST)))packaging/version.sh
VERSION ?= $(shell '$(VERSION_SH)' 2>/dev/null || echo v0.0.0-dev)
# The flavour of a release tag's commit is the tag's pre-release label
# (alpha of v0.12.0-alpha.1), stable for a tag without one; any other
# build is devel, the flavour of the builds of main. release.yml passes
# FLAVOUR itself, and RELEASE, the GitHub release's tag, for a rolling
# build (release/devel).
FLAVOUR ?= $(shell t=$$(git describe --tags --exact-match --match 'v[0-9]*.[0-9]*.[0-9]*' 2>/dev/null); \
	f=$$(printf '%s\n' "$$t" | sed -nE 's/^v[0-9]+\.[0-9]+\.[0-9]+-([a-z][a-z0-9]*)\.[0-9]+$$/\1/p'); \
	if [ -z "$$f" ] && printf '%s\n' "$$t" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$$'; then f=stable; fi; \
	printf '%s' "$${f:-devel}")
RELEASE  ?=
LDFLAGS  = -s -w -X main.version=$(VERSION) -X main.flavour=$(FLAVOUR)
PKG      = ./cmd/massimo
OUT      = dist
# Cross builds are static (no cgo) and do not record the build machine's paths.
CROSS    = CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)"

# Every release binary, as `make build-release` builds them and
# internal/update.AssetName names them.
BINARIES = massimo-linux-amd64 massimo-linux-arm64 massimo-linux-armv7 massimo-linux-armv6 \
           massimo-darwin-amd64 massimo-darwin-arm64 massimo-windows-amd64.exe

# The Debian packages (packaging/README.md, "Debian package"), built from
# the binaries above with nfpm at a pinned version through `go run`;
# NFPM=nfpm uses an installed one. Their version is the tag without its
# v and with ~ for -, so that 0.7.0~alpha.1 sorts before 0.7.0 as dpkg
# compares versions. A build between tags carries what its name adds to the
# tag behind a +, its - as . (0.7.0~alpha.1+3.gabc1234, with .dirty for a
# changed tree), which sorts after the tag it follows and before the
# next; with a ~ it would sort before its own tag, and apt would take a
# box on it back to that release. A build named for a line that has no
# tag yet (0.19.0-0.dev-4242-gabc1234) is 0.19.0~0.dev+4242.gabc1234, the
# same rules at work: below the line's first alpha, above every release of
# the lines before it. nfpm is given that version, not the
# tag; debTag (cmd/massimo/update_apt.go) reads it back, and
# TestDebVersion checks both through `make debver`. The file name writes
# the ~ and the + as dots (DEBFILE, massimo_0.7.0.alpha.1_amd64.deb), the
# name GitHub gives the asset, so that SHA256SUMS and the manifest name
# the files the release holds. armhf holds the armv6 binary, which runs
# on every 32-bit Raspberry Pi OS, the Pi 1 included.
NFPM_VERSION = v2.48.0
NFPM    ?= go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION)
DEBVER   = $(shell echo '$(VERSION)' | sed -E 's/^v//; s/-([0-9]+)-g([0-9a-f]+)-dirty$$/+\1.g\2.dirty/; s/-([0-9]+)-g([0-9a-f]+)$$/+\1.g\2/; s/-dirty$$/+dirty/; s/-/~/g')
DEBFILE  = $(subst +,.,$(subst ~,.,$(DEBVER)))
PACKAGES = massimo_$(DEBFILE)_amd64.deb massimo_$(DEBFILE)_arm64.deb massimo_$(DEBFILE)_armhf.deb
# Reproducible packages: every file in them carries the commit's time.
export SOURCE_DATE_EPOCH ?= $(shell git log -1 --format=%ct 2>/dev/null || date +%s)
# The container the package test runs in (make deb-test).
DEB_IMAGE ?= debian:trixie-slim

.PHONY: all ui ui-check api-types cli-docs credits build test vet race stream-bench test-armv6 test-armv6-qemu fuzz store-bench ui-test ui-screenshots ui-brand lan-test target-test app-emulator-test app-core-android app-core-ios app-ios-project app-ios-drift app-ios-test app-ios-build actionlint windows linux linux-arm64 linux-armv7 linux-armv6 darwin darwin-amd64 darwin-arm64 cross cross-check deb-unit packages debver version deb-test deb-systemd-test apt-test fdroid-test fdroid-rolling-test fdroid-rolling-site-test site build-release release release-files clean clean-tests distclean release-alpha release-beta release-rc release-stable freeze

# Development happens on main; a release is a tag on main, or on the
# maintenance branch maint/<x.y> of its line once that line is frozen
# (make freeze, below), whose label is
# the release's flavour (internal/update): -alpha.N is alpha, -beta.N beta,
# -rc.N rc, and a tag without one stable. Versions: below v1.0.0, and with
# any suffix, a release is a pre-release; below v1.0.0 a minor may break
# things. A new feature or breaking change starts the next minor (BUMP=minor:
# v0.2.0-alpha.1), a fix or iteration counts the suffix up (v0.2.0-alpha.2),
# and a fix of a stable release is the next patch (BUMP=patch).
#
# make release <flavour>, or make release FLAVOUR=<flavour>, cuts one: the
# flavour alpha, beta, rc or stable, from the command line alone, since
# FLAVOUR has the build's as its default; make release-alpha and its
# siblings are names for it. The next tag is packaging/next-version.sh's:
# the newest version any version tag has, or BUMP's next of it, with the
# flavour's next number, or the version itself for stable. It runs on main
# or on a maintenance branch maint/<x.y>, checked out, clean and equal to
# its origin copy. On maint/<x.y> the version tags of x.y and of the lines
# before it alone count, and the next tag must be one of x.y (BUMP=minor
# starts x.y where it has no tag yet); on main a version whose line has a
# maintenance branch on origin is refused, as that line is released there.
# The devel and nightly builds stay main's (release.yml). It fetches that
# branch and the version tags alone: CI moves the rolling tags (release/devel,
# release/nightly) in place, and fetch --tags refuses to move a checkout's
# older copy of one ("would clobber existing tag"); a refspec allows one *
# and no class, so the fetch takes refs/tags/v*, and every match after it
# is strict. First tools/store-fixture/make.sh dumps the store the release
# writes, built from HEAD under the coming tag's name and flavour (the
# release commit changes only the changelog), into
# internal/store/testdata/releases/<tag>.sql, committed on the branch as
# "test(store): The store <tag> writes", so that the tag holds its own dump
# and every later binary's TestMigratesReleasedStores migrates it; the
# release CI refuses a tag without it (docs/store.md, "Migrations"). Then
# packaging/app-version.sh writes app/version.json, the Android app's
# version and versionCode, which counts the release commit to come (AP
# MobileApp, D21-A); it is asked first, so that a version the code cannot
# hold stops the release before anything is written, and checked against
# the tag before the push. Then changelog.sh cuts CHANGELOG.md's
# [Unreleased] into the release's section, with the file as its manifest
# (GUIDELINES/config.ini), makes the chore(release) commit on the branch and
# the signed tag at it with that section as its message; the branch and the
# tag are then pushed atomically, all or nothing, and CI tests the tag and
# releases it (ci.yml calling release.yml), which then fast-forwards the
# branch release/<flavour> to it. It refuses when the branch's head is
# released already, when changelog.sh check finds something and when
# [Unreleased] holds no bullet. DRY=1 runs every step as a dry run: the
# dump and its commit are named, changelog.sh says what it would cut and
# tag, and the push is printed, not made. ASSISTED_BY=agent:model gives the dump's commit and
# the release commit an agent's Assisted-by
# trailer (COMMIT.md 3.3); the owner's own release needs none.
# make release was the build until 2026-11-12 (AP Channels, D42-A): with no
# flavour, or with the build's VERSION or RELEASE, it stops and names
# make build-release, so that a "make release" from before publishes
# nothing.
CHANGELOG_SH = GUIDELINES/shared/tools/changelog.sh
CUT_FLAVOURS = alpha beta rc stable
ifeq ($(firstword $(MAKECMDGOALS)),release)
CUT_WORDS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
ifneq ($(filter $(CUT_FLAVOURS),$(CUT_WORDS)),)
# make release beta: the word is a goal of its own, which does nothing;
# release reads it.
$(filter $(CUT_FLAVOURS),$(CUT_WORDS)):
	@:
endif
endif
release:
	@if [ -n "$(filter command line,$(origin VERSION) $(origin RELEASE))" ]; then \
		echo "release: VERSION and RELEASE are the build's; the build of a release is make build-release" >&2; exit 2; fi; \
	words='$(CUT_WORDS)'; flag='$(if $(filter command line,$(origin FLAVOUR)),$(FLAVOUR))'; \
	set -- $$words; \
	if [ $$# -gt 1 ]; then echo "release: one flavour, not $$words" >&2; exit 2; fi; \
	word=$${1:-}; \
	if [ -n "$$word" ] && [ -n "$$flag" ] && [ "$$word" != "$$flag" ]; then \
		echo "release: $$word or FLAVOUR=$$flag, not both" >&2; exit 2; fi; \
	flavour=$${word:-$$flag}; \
	case "$$flavour" in \
		alpha | beta | rc | stable) ;; \
		"") echo "release: make release <alpha|beta|rc|stable> cuts a release; the build of a release is make build-release" >&2; exit 2 ;; \
		*) echo "release: $$flavour is not a flavour a release is cut as: alpha, beta, rc or stable" >&2; exit 2 ;; \
	esac; \
	branch=$$(git symbolic-ref --quiet --short HEAD) || branch=""; line=""; \
	case "$$branch" in \
		main) ;; \
		maint/*) line=$${branch#maint/}; \
			printf '%s\n' "$$line" | grep -Eqx '(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)' || { \
				echo "release: $$branch is no maintenance branch, which is maint/<x.y>, two numbers" >&2; exit 1; } ;; \
		*) echo "release: check out main or a maintenance branch maint/<x.y> first; the release commit is made on it" >&2; exit 1 ;; \
	esac; \
	git fetch --quiet origin "+refs/heads/$$branch:refs/remotes/origin/$$branch" 'refs/tags/v*:refs/tags/v*' || { \
		echo "release: git fetch origin $$branch 'refs/tags/v*:refs/tags/v*' failed; run it to see why" >&2; exit 1; }; \
	sha=$$(git rev-parse "refs/remotes/origin/$$branch") && \
	if [ -n "$$(git status --porcelain --untracked-files=no)" ]; then \
		echo "release: $$branch has uncommitted changes" >&2; exit 1; fi; \
	if [ "$$(git rev-parse HEAD)" != "$$sha" ]; then \
		echo "release: $$branch is not origin/$$branch ($$sha); pull or push first" >&2; exit 1; fi; \
	if done=$$(git describe --tags --exact-match --match 'v[0-9]*.[0-9]*.[0-9]*' $$sha 2>/dev/null); then \
		echo "release: $$branch ($$sha) is already released as $$done" >&2; exit 1; fi; \
	tags=$$(git tag -l); \
	if [ -n "$$line" ]; then \
		tags=$$(printf '%s\n' "$$tags" | awk -F. -v x="$${line%.*}" -v y="$${line#*.}" \
			'/^v[0-9]+\.[0-9]+\.[0-9]+(-[a-z][a-z0-9]*\.[0-9]+)?$$/ { a = substr($$1, 2) + 0; if (a < x || (a == x && $$2 + 0 <= y)) print }'); fi; \
	next=$$(printf '%s\n' "$$tags" | packaging/next-version.sh $$flavour $(BUMP)) || exit 1; \
	nl=$$(printf '%s\n' "$$next" | sed -E 's/^v([0-9]+\.[0-9]+)\..*/\1/'); \
	if [ -n "$$line" ] && [ "$$nl" != "$$line" ]; then \
		echo "release: $$branch releases $$line alone, not $$next; BUMP=minor starts a line without a tag, the one after the newest" >&2; exit 1; fi; \
	if [ -z "$$line" ] && git ls-remote --exit-code --heads origin "refs/heads/maint/$$nl" >/dev/null 2>&1; then \
		echo "release: $$nl is frozen on maint/$$nl, where its releases are cut; main's next is BUMP=minor's" >&2; exit 1; fi; \
	appcode=$$(packaging/app-version.sh release $$next 2) || { \
		echo "release: the Android app's versionCode cannot hold $$next; nothing written" >&2; exit 1; }; \
	cut="cut $${next#v} --commit --tag create$(if $(ASSISTED_BY), --assisted-by $(ASSISTED_BY))"; \
	$(CHANGELOG_SH) -q check || { \
		echo "release: changelog.sh check finds something; fix it on $$branch first" >&2; exit 1; }; \
	dump=internal/store/testdata/releases/$$next.sql; \
	if [ -n "$(DRY)" ]; then \
		echo "release: would run: tools/store-fixture/make.sh --ref HEAD --flavour $$flavour $$next, and commit $$dump"; \
		echo "release: would write app/version.json: version $${next#v}, versionCode $$appcode"; \
		$(CHANGELOG_SH) $$cut || exit 1; \
		echo "release: would run: git push --atomic origin refs/heads/$$branch refs/tags/$$next"; \
		exit 0; fi; \
	$(CHANGELOG_SH) -q $$cut || { \
		echo "release: changelog.sh refuses to cut $$next; nothing written" >&2; exit 1; }; \
	tools/store-fixture/make.sh --ref HEAD --flavour $$flavour $$next || { \
		echo "release: the store's dump for $$next failed; nothing committed or pushed" >&2; exit 1; }; \
	git add $$dump && timeout 60 git commit -q -m "test(store): The store $$next writes" \
		-m "Made by make release before the release commit: the store massimo $$next writes against the fake Cube, which TestMigratesReleasedStores migrates in every later binary (docs/store.md, Migrations)."$(if $(ASSISTED_BY), -m "Assisted-by: $(ASSISTED_BY)") || { \
		echo "release: the dump's commit failed; nothing pushed; to start over: git reset --keep $$sha" >&2; exit 1; }; \
	dumped=$$(git rev-parse HEAD); \
	packaging/app-version.sh write $$next 1 >/dev/null || { \
		echo "release: app/version.json not written; nothing pushed; to start over: git reset --keep $$sha" >&2; exit 1; }; \
	$(CHANGELOG_SH) $$cut --force || { \
		echo "release: the cut stopped half-way; nothing pushed, see git status and git log -2; to start over: git tag -d $$next; git reset --keep $$sha; git checkout -- app/version.json" >&2; exit 1; }; \
	rel=$$(git rev-parse HEAD) && \
	if [ "$$(git rev-parse $$dumped^)" != "$$sha" ] || [ "$$(git rev-parse $$rel^)" != "$$dumped" ] || [ "$$(git rev-parse "refs/tags/$$next^{commit}" 2>/dev/null)" != "$$rel" ]; then \
		echo "release: the dump's commit, the release commit or $$next is not where it should be; nothing pushed" >&2; exit 1; fi; \
	packaging/app-version.sh check $$next || { \
		echo "release: app/version.json is not $$next's; nothing pushed; to start over: git tag -d $$next; git reset --keep $$sha" >&2; exit 1; }; \
	git push --atomic origin "refs/heads/$$branch" "refs/tags/$$next" || { \
		echo "release: the push failed and published nothing; to start over: git tag -d $$next && git reset --keep $$sha" >&2; exit 1; }; \
	echo "tagged $$next ($$rel) on $$branch; CI tests and releases it, then moves release/$$flavour: https://github.com/metaworx/massimo/actions"; \
	if [ -n "$$line" ]; then echo "release: now merge $$branch upward into main, a merge: commit pushed to main"; fi

# make release-alpha, make release-beta, make release-rc and
# make release-stable: make release with that flavour.
release-alpha release-beta release-rc release-stable:
	@f='$(@:release-%=%)'; flag='$(if $(filter command line,$(origin FLAVOUR)),$(FLAVOUR))'; \
	if [ -n "$$flag" ] && [ "$$flag" != "$$f" ]; then echo "release: $$f or FLAVOUR=$$flag, not both" >&2; exit 2; fi; \
	$(MAKE) --no-print-directory release FLAVOUR=$$f

# make freeze <x.y>, or make freeze FREEZE=<x.y>, is the feature freeze of
# the line x.y (AP MaintBranch, D2-A): the guidelines' changelog.sh freeze
# cuts the maintenance branch maint/<x.y> at main and moves main on to the
# next line, x.(y+1) (packaging/line), in one atomic push, the branch and a
# signed commit of the file on main, made without a checkout (COMMIT.md 5.6).
# Completions and fixes for x.y then target maint/<x.y>, every x.y release
# is cut there (make release), and it is merged upward into main. The line
# is two numbers, as 0.17. It is run on main, checked out and equal to
# origin/main, which the tool checks; it refuses a branch origin has
# already, a version tag of a later line, a bullet waiting in [Unreleased],
# a line file that says another line, and a base that is a frozen line's
# own branch. What it does not look at, this recipe does: that the branch
# is main, and the migration number it prints, the next multiple of 100
# above the last migration the frozen commit holds
# (internal/store/migrations/NNNN_<name>.sql; docs/store.md,
# "Migrations"), so that the line's fixes keep the numbers below it. No
# local ref moves: git pull --ff-only brings main along. DRY=1 runs it as a
# dry run, which reads origin and pushes nothing; ASSISTED_BY=agent:model
# gives the commit an agent's Assisted-by trailer (COMMIT.md 3.3), as for
# make release.
ifeq ($(firstword $(MAKECMDGOALS)),freeze)
FREEZE_WORDS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
# make freeze 0.17: the word is a goal of its own, which does nothing;
# freeze reads it. A word of digits and dots alone, so that no other
# target's recipe is replaced; freeze refuses any other word.
FREEZE_LINES := $(foreach w,$(FREEZE_WORDS),$(if $(subst .,,$(subst 0,,$(subst 1,,$(subst 2,,$(subst 3,,$(subst 4,,$(subst 5,,$(subst 6,,$(subst 7,,$(subst 8,,$(subst 9,,$(w)))))))))))),,$(w)))
ifneq ($(FREEZE_LINES),)
$(FREEZE_LINES):
	@:
endif
endif
freeze:
	@words='$(FREEZE_WORDS)'; flag='$(if $(filter command line,$(origin FREEZE)),$(FREEZE))'; \
	set -- $$words; \
	if [ $$# -gt 1 ]; then echo "freeze: one line, not $$words" >&2; exit 2; fi; \
	word=$${1:-}; \
	if [ -n "$$word" ] && [ -n "$$flag" ] && [ "$$word" != "$$flag" ]; then \
		echo "freeze: $$word or FREEZE=$$flag, not both" >&2; exit 2; fi; \
	line=$${word:-$$flag}; \
	if [ -z "$$line" ]; then echo "freeze: make freeze <x.y> cuts maint/<x.y> at main" >&2; exit 2; fi; \
	printf '%s\n' "$$line" | grep -Eqx '(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)' || { \
		echo "freeze: $$line is no line: two numbers, x.y, as 0.17" >&2; exit 2; }; \
	[ -x '$(CHANGELOG_SH)' ] || { \
		echo "freeze: $(CHANGELOG_SH) is missing; git submodule update --init GUIDELINES/shared" >&2; exit 1; }; \
	branch=$$(git symbolic-ref --quiet --short HEAD) || branch=""; \
	if [ "$$branch" != main ]; then \
		echo "freeze: a line is cut at main, checked out and equal to origin/main; this is $${branch:-a detached HEAD}" >&2; exit 1; fi; \
	$(CHANGELOG_SH) freeze CHANGELOG.md "$$line"$(if $(ASSISTED_BY), --assisted-by $(ASSISTED_BY))$(if $(DRY),, --force) || { rc=$$?; \
		echo "freeze: changelog.sh stopped (exit $$rc), its message above; nothing was pushed" >&2; exit 1; }; \
	next=$${line%.*}.$$(( $${line#*.} + 1 )); \
	last=$$(git ls-tree --name-only HEAD internal/store/migrations/ | sed -nE 's|^internal/store/migrations/([0-9]+)_[^/]*\.sql$$|\1|p' | sort -n | tail -n 1); \
	n=$$(printf '%s\n' "$${last:-0}" | sed -E 's/^0+([0-9])/\1/'); \
	first=$$(printf '%04d' $$(( (n / 100 + 1) * 100 ))); \
	echo "freeze: completions and fixes for $$line target maint/$$line, and every $$line release is cut there (make release); merge it upward into main after each; main $(if $(DRY),would build,builds) $$next from here on"; \
	echo "freeze: main's next store migration is $$first, the last being $${last:-none} (docs/store.md, \"Migrations\")"

all: test build

# The web UI's parts (docs/ui-internals.md, "How the page is built"): the TypeScript
# under internal/server/ui/src/ bundled by esbuild, through its Go API at
# the version tools/uibundle/go.mod pins, a module of its own, into
# internal/server/ui/parts.js and, for the apps' connect page,
# internal/server/ui/connect-parts.js, which the server embeds and git does
# not keep (AP UiParts, D172-A). Every target that compiles Go needs them,
# and names this one; without them the go:embed line of
# internal/server/ui.go stops the build with a bundle's name. The Android
# app's Gradle build runs the bundler itself (app/README.md), with this
# command. go -C runs the bundler from its own module, the same way on
# every platform; it finds the repository above it, and leaves a bundle
# untouched when it would not change. It runs on the build machine,
# whatever GOOS and GOARCH a cross build is given.
ui:
	GOOS= GOARCH= GOARM= go -C tools/uibundle run .

# The parts' types (tsc --noEmit over internal/server/ui/src/, its
# tsconfig.json), then their hooks (biome lint, the two rules of
# tools/ui-check/biome.jsonc), with the TypeScript and the Biome
# tools/ui-check/package-lock.json locks, installed by npm without
# running a package's scripts once per lock file and checkout, in that
# checkout's GUIDELINES/temp/ui-check/ (a worktree's own), by
# tools/ui-check/install.sh, which prints where (AP CleanRuns;
# tools/ui-check/README.md). Needs Node.js and npm; CI's job UI types
# runs it (GUIDELINES/project/CI.md, section 2).
ui-check:
	bin=$$(tools/ui-check/install.sh) && \
		"$$bin/tsc" --noEmit -p internal/server/ui/src && \
		"$$bin/biome" lint --config-path=tools/ui-check --no-errors-on-unmatched internal/server/ui/src

# What the stream of all Cubes costs a server held to one core, against one
# Cube's stream per client (tools/streambench/README.md). Linux, about 17
# minutes.
stream-bench: ui
	GOOS= GOARCH= GOARM= MASSIMO_ENV_FILE=/dev/null go run ./tools/streambench

# The API's shapes as TypeScript for the parts' type check: tools/apitypes
# writes internal/server/ui/src/api.d.ts, one declaration per schema of
# docs/api-v1-openapi.yaml, run again after a change to a schema. git keeps
# the file; go test (tools/apitypes) fails while it is not current, and
# go run ./tools/apitypes -check says so without writing.
api-types:
	GOOS= GOARCH= GOARM= go run ./tools/apitypes

# The generated parts of the command line's page, docs/admin/cli.md: the
# overview, the options and each command's synopsis and flags, from the
# program's table of commands and its flag sets (cmd/massimo). go test
# fails while the page is not current or names what the program does not
# have. The test needs the bundle (ui), which the server embeds.
cli-docs: ui
	GOOS= GOARCH= GOARM= MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '^TestCommandReference$$' ./cmd/massimo/ -args -write-cli-docs

# The credits and licences of everything the binary includes, which
# System info shows: tools/credits writes internal/credits/credits.json
# from the modules go list finds for every platform of cross, Go's own
# LICENSE, third_party/ and the web UI's vendor/, run again after a
# module is added or removed, a licence's text changed, or Go's go line
# or a vendored file changed; not for a module's version alone, which
# the file leaves out and the binary shows as it was built with. git
# keeps the file and the binary embeds it; go test (internal/credits,
# tools/credits) fails while it is not current, and go run
# ./tools/credits -check says so without writing. go list needs the
# bundle (ui), which the server embeds. massimo credits prints the list
# too.
credits: ui
	GOOS= GOARCH= GOARM= go run ./tools/credits

build: ui
	go build -ldflags "$(LDFLAGS)" -o massimo $(PKG)

# The niceness the test targets that run on the host run at (test, race,
# test-armv6, fuzz, and ui-test and ui-screenshots through
# tools/ui-test/run.sh, which takes it itself), so that a local run gives
# way to the host's normal work: 10, where a test still gets about a
# tenth of a core against each busy program, which 19 would starve into
# timeouts; 0 where CI is set (GitHub sets CI=true), since a runner has
# nothing else to run. TEST_NICE=<n> sets it, and 0 runs no nice. The
# emulator (app-emulator-test) stays at normal priority, since a starved
# one makes Android kill SystemUI, and so do the targets whose tests run
# in Docker, where a niceness does not reach (lan-test, deb-test,
# deb-systemd-test, apt-test), or against servers in Docker that would
# keep theirs (target-test) (AP SteadyTests, Block 44,
# D37-A; docs/testing.md, "The suites").
TEST_NICE ?= $(if $(CI),0,10)
NICE = $(if $(filter-out 0,$(TEST_NICE)),nice -n $(TEST_NICE))

# Every package's tests, as the contract's gate runs them: with
# MASSIMO_ENV_FILE=/dev/null, as race and test-armv6 have it, so that a
# test that reads the settings file reads neither a .env where it runs,
# its package's directory, nor the file the caller's environment names,
# the checkout's real hardware (AP SteadyTests, Block 24).
test: ui
	MASSIMO_ENV_FILE=/dev/null $(NICE) go test ./...

vet: ui
	go vet ./...

# The race detector on the packages whose goroutines meet: the server, the
# store, the Cube client, the proxy, the server's wiring, its
# announcement, its notification rules, the command queue, the Cube's
# writes of more than one step, the certificates (the contract's test gate)
# and the server as a library, app/core. The detector slows the tests down, so their waits are twice as
# long (MASSIMO_TEST_SCALE, docs/testing.md). -count=1 runs them again
# where the cache holds a pass; -timeout 30m, three times Go's default,
# since internal/server took up to 988 s under load (AP
# TestInfrastructure, D14-A). TESTFLAGS adds flags to this target and to
# test-armv6, as CI's -json, which packaging/go-test-report.sh reads.
TESTFLAGS ?=
RACEPKGS = ./internal/server ./internal/store ./internal/cubelan ./internal/proxy ./internal/serve ./internal/announce ./internal/notify ./internal/engine ./internal/cubeio ./internal/certs ./app/core

# -race turns on checkptr too, which checks each conversion of an
# unsafe.Pointer to a typed pointer, and its arithmetic, as the code runs; in modernc.org/sqlite, SQLite's C translated to Go,
# that was half the time of opening a fresh store. RACEGCFLAGS turns it
# off for the packages under modernc.org alone: the race detector stays
# on in every package, and checkptr in the module's own and every other
# dependency (AP TestSpeed, D6-A; docs/testing.md, "The race detector").
# Go gives a package the last -gcflags whose pattern matches it, not
# their sum: a -gcflags=all=... in TESTFLAGS replaces this one there,
# and SQLite is checked again, as with RACEGCFLAGS= alone, which passes
# no -gcflags at all. A -gcflags in GOFLAGS comes before this one.
RACEGCFLAGS ?= modernc.org/...=-d=checkptr=0

race: ui
	MASSIMO_ENV_FILE=/dev/null MASSIMO_TEST_SCALE=2 $(NICE) go test -race -count=1 -timeout 30m $(if $(RACEGCFLAGS),'-gcflags=$(RACEGCFLAGS)') $(TESTFLAGS) $(RACEPKGS)

# Every package's tests on 32-bit ARM, the armv6 binary that the armhf
# package ships, run by QEMU as the Raspberry Pi 1's core (ARM1176) with
# -short: qemu-arm from the system (Debian and Ubuntu: qemu-user), no
# binfmt needed. CI's job armv6 runs it so where its machine runs no
# 32-bit ARM programs, and else without QEMU (below), with
# test-armv6-qemu (GUIDELINES/project/CI.md, section 2).
# QEMU runs the tests several times slower than the host, so
# their waits are four times as long (MASSIMO_TEST_SCALE,
# docs/testing.md), and a package has 30 minutes: internal/server's tests
# add up to about 21 with four CPUs under load, past Go's default ten (AP
# TestInfrastructure, D14-A). -count=1 as in make race, which neither
# takes a result from the cache nor leaves one: under -exec go test
# caches none anyway, and CI's job restores a cache (AP TestSpeed, D10-A).
# QEMU_ARM= (empty) runs the test binaries as they are, on a 64-bit ARM
# machine that runs 32-bit ARM programs, which not every one does
# (packaging/arm32-probe.sh tells; AP SteadyTests, Block 27), as CI's job
# armv6 does on such a machine of GitHub's ubuntu-24.04-arm (Block 23):
# internal/server in 59 s against 397 under QEMU on a PC, its waits at the
# scale the caller's environment gives (CI's 1, else the host's load), and
# with the 64-bit core's instructions, so test-armv6-qemu runs beside it.
#
# GODEBUG=asyncpreemptoff=1: the GC scans the frame of a goroutine that async
# preemption stopped conservatively, and on a 32-bit heap the random block
# words of argon2 look like pointers, so dead 19 MiB states are pinned and the
# next goal, twice the live heap, grows past the 4 GB a process has. Without
# async preemption stop-the-world only waits longer on a tight loop. It
# replaces a GODEBUG of the caller's here (CI.md, section 2; AP SteadyTests,
# D137-A).
QEMU_ARM ?= qemu-arm -cpu arm1176
ARMV6_TEST = GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 GODEBUG=asyncpreemptoff=1 MASSIMO_ENV_FILE=/dev/null $(NICE) go test -short -count=1 -timeout 30m $(TESTFLAGS)

test-armv6: ui
	$(if $(QEMU_ARM),MASSIMO_TEST_SCALE=4) $(ARMV6_TEST) $(if $(QEMU_ARM),-exec '$(QEMU_ARM)') ./...

# The Raspberry Pi 1's core's own check beside a test-armv6 run without
# QEMU: an instruction the ARM1176 lacks, which a newer core runs, fails
# only under qemu-arm -cpu arm1176 (QEMU_ARM, or that where it is empty).
# Go's compiler takes GOARM=6 for every package alike, so what can differ
# is the hand-written assembly a test reaches and the code paths the
# runtime picks for the core: ARMV6_QEMU_PKGS are the packages whose
# tests reach the most of it in the least time, 11 to 17 s under QEMU in
# all: internal/certs (crypto/tls, crypto/ecdsa, crypto/x509 and
# math/big, whose assembly is Go's own), internal/testkit/storekit
# (stores opened and written: modernc.org/sqlite, SQLite's C translated
# to Go, the largest body of code the binary holds) and
# internal/protocol/cube (the Cube's lines: base64, binary and the
# protocol's bit work); each runs the runtime's scheduler, atomics and
# garbage collector besides.
ARMV6_QEMU_PKGS = ./internal/certs ./internal/testkit/storekit ./internal/protocol/cube

test-armv6-qemu: ui
	MASSIMO_TEST_SCALE=4 $(ARMV6_TEST) -exec '$(or $(QEMU_ARM),qemu-arm -cpu arm1176)' $(ARMV6_QEMU_PKGS)

# The fuzz targets (Fuzz* in the packages that parse untrusted bytes:
# the Cube's and LAN clients' lines, uploaded backups, stored hashes),
# each for FUZZTIME, one after the other, by tools/fuzz/run.sh; go test
# -fuzz takes one target at a time. A crash leaves its input under the
# package's testdata/fuzz/, which go test then replays as a seed. Go
# 1.26's own -fuzztime deadline, reported as a failure, passes
# (golang/go#75804, GUIDELINES/project/CI.md, section 3).
FUZZTIME ?= 10s
FUZZPKGS = ./internal/protocol/cube ./internal/backup ./internal/store

fuzz: ui
	FUZZTIME=$(FUZZTIME) $(NICE) tools/fuzz/run.sh $(FUZZPKGS)

# Web UI smoke test with Playwright against the fake Cube; skipped when
# Playwright for Python is not installed (tools/ui-test/README.md).
ui-test: ui
	TEST_NICE=$(TEST_NICE) tools/ui-test/run.sh

# The web UI's screenshot set into docs/screenshots/, from the same
# start-up as ui-test; retaken at every change of the UI.
ui-screenshots: ui
	TEST_NICE=$(TEST_NICE) tools/ui-test/run.sh screenshots

# The web UI's brand files into internal/server/ui/brand/, and the Android
# app's icon into app/android/app/src/main/res-brand/: the ui and android
# scopes of tools/brand/make_brand.py in the chosen flavour
# (tools/brand/README.md); its Python environment is made the first time,
# which needs the network.
BRAND_VENV = tools/brand/.venv
ui-brand:
	@test -x $(BRAND_VENV)/bin/python || { python3 -m venv $(BRAND_VENV) && $(BRAND_VENV)/bin/pip install -q -r tools/brand/requirements.txt; }
	$(BRAND_VENV)/bin/python tools/brand/make_brand.py --flavour grayorange --i dot --scope ui --out internal/server/ui/brand --yes
	$(BRAND_VENV)/bin/python tools/brand/make_brand.py --flavour grayorange --scope android --out app/android/app/src/main/res-brand --yes

# Discovery, serve's mDNS announcement and massimo discover on a LAN in
# Docker, against avahi (tools/lan-test/README.md); needs Docker with
# Compose v2.
lan-test: ui
	tools/lan-test/run.sh

# The server backup's targets against real servers in Docker
# (tools/target-test/README.md): the SMB target against Samba, the S3
# target against MinIO, their live tests run with the servers' addresses
# and accounts; needs Docker with Compose v2. The tests build no server,
# so they need no bundle of the web UI.
target-test:
	tools/target-test/run.sh

# The Android app's flows on an emulator (tools/app-emulator/README.md):
# its instrumented tests against two servers on the host, built from this
# tree with the fake Cube, the fingerprint simulated. Needs the Android
# SDK with the pinned emulator and system image (tools/app-emulator/
# sdk.sh) and KVM, and says which is missing before it starts anything;
# CI's job Android emulator runs its two steps, run.sh in its step's shell's
# place (GUIDELINES/project/CI.md, section 2).
app-emulator-test: ui
	tools/app-emulator/run.sh

# The server as a library for the apps, app/core, bound by gomobile
# (golang.org/x/mobile, a tool of go.mod; AP MobileApp v2.0, Block 1;
# docs/app.md, "The core"): app-core-android makes the .aar for Android
# (API 26, the four ABIs unless APP_CORE_ANDROID_TARGETS names fewer),
# app-core-ios the XCFramework for iOS (device and simulator). Both depend
# on ui, since the server embeds the web UI's bundle, and both stop first,
# naming what is missing, where the machine lacks the toolchain: the NDK,
# an SDK platform and a JDK for Android; macOS and Xcode for iOS. gomobile
# and gobind are built from the module's own version into $(APP_CORE_TOOLS),
# which gomobile finds on the PATH.
# -trimpath, -buildvcs=false and an empty build id, with the build
# information left out below, make the .aar the same bytes at any path
# (the job App core compares two); -s -w leave out the symbols as the
# release binaries do. gomobile builds the library in a module of its own,
# which replaces the main module and the two directories of go.mod's
# replace by their absolute paths, and the build information would carry
# them into the library: -X=runtime.modinfo= leaves the build information
# out, so that debug.ReadBuildInfo reports none inside the core. The
# server's credits page (internal/credits) takes the modules' versions
# from it, and so a -X of internal/credits.coreModules hands them over
# instead: path@version pairs, which go list -deps finds for the core and
# for the package of gomobile's that its binding imports (bind/java for
# Android, bind/objc for iOS), the same wherever the library is built.
# That holds for the .aar alone: the iOS XCFramework is not reproducible yet.
# Measured on a Mac, no path is in it, but gomobile writes the framework's
# CFBundleVersion as 0.0.<build time> and the modification time of an ar
# member inside the Mach-O differs by two bytes between builds; AP IosApp's
# Block 10 has to give both a fixed time. The recipes use no feature of GNU Make 4
# and no GNU-only tool, since the iOS one runs on macOS's make 3.81 and sh.
# The add-on "Massimo Server" (app/android/server, :server) carries the
# .aar when it is there, the app itself not (AP MobileApp v2.0, Block 7,
# docs/app.md, "The server on the phone"); the iOS app does not use the
# XCFramework yet.
# Android 15 maps a native library in 16 KB pages, and lint's Aligned16KB
# refuses an app that targets it with a library of 4 KB segments, which
# the NDK's linker makes unless it is told: -extldflags passes
# -z max-page-size=16384 to it, for the Android build alone (an iOS
# framework has no use of the flag).
# APP_CORE_ANDROID_TARGETS are the ABIs the Android bind builds, gomobile's
# -target: android, the default, is the four ABIs, which is the .aar an APK
# ships (44 MB); android/amd64 is the one an x86-64 emulator runs (11 MB,
# about two thirds of the time on a warm cache); a comma lists several
# (android/arm64,android/amd64). Set in the environment or on the command
# line: make APP_CORE_ANDROID_TARGETS=android/amd64 app-core-android.
APP_CORE_PKG   = ./app/core
APP_CORE_TOOLS = $(OUT)/app-core-tools
APP_CORE_AAR   = app/android/core/core.aar
APP_CORE_XCF   = app/ios/Frameworks/Core.xcframework
APP_CORE_ANDROID_TARGETS ?= android
APP_CORE_LDFLAGS = -s -w -buildid= -X=runtime.modinfo=
# A module's version as go list -deps gives it for the credits: the one of
# the module that replaces it where go.mod's replace names a release, else
# the one go.mod requires (a replace by a directory has none of its own).
APP_CORE_MODULE = {{with .Module}}{{if not .Main}}{{.Path}}@{{if .Replace}}{{if .Replace.Version}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}{{else}}{{.Version}}{{end}}{{end}}{{end}}
APP_CORE_MODULES = go list -deps -f '$(APP_CORE_MODULE)' $(APP_CORE_PKG)
# A go list that fails leaves no list: a pipeline's status is its last
# command's, so go list's own is taken in an assignment first and only a
# go list that succeeded goes on (one that failed part-way would hand over a
# part of the modules without a word; make 3.81, macOS's, has no
# .SHELLSTATUS). The empty result is what the bind's $(error) catches.
APP_CORE_MODULES_ANDROID = $(shell m=$$(GOOS=android GOARCH=arm64 CGO_ENABLED=1 $(APP_CORE_MODULES) golang.org/x/mobile/bind/java) && printf '%s\n' "$$m" | grep . | LC_ALL=C sort -u | tr '\n' ',')
APP_CORE_MODULES_IOS = $(shell m=$$(GOOS=ios GOARCH=arm64 CGO_ENABLED=1 $(APP_CORE_MODULES) golang.org/x/mobile/bind/objc) && printf '%s\n' "$$m" | grep . | LC_ALL=C sort -u | tr '\n' ',')
APP_CORE_CREDITS = -X=go.metaworx.ch/massimo/internal/credits.coreModules=
APP_CORE_BIND  = -trimpath -ldflags="$(APP_CORE_LDFLAGS) $(APP_CORE_CREDITS)$(or $(APP_CORE_MODULES_IOS),$(error app-core-ios: go list failed or found no module of the core))"
APP_CORE_ANDROID_BIND = -trimpath -ldflags="$(APP_CORE_LDFLAGS) $(APP_CORE_CREDITS)$(or $(APP_CORE_MODULES_ANDROID),$(error app-core-android: go list failed or found no module of the core)) -extldflags=-Wl,-z,max-page-size=16384"
APP_CORE_BUILD_TOOLS = GOOS= GOARCH= GOARM= go build -o $(APP_CORE_TOOLS)/ golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
# The Android SDK as gomobile finds it (internal/sdkpath in x/mobile):
# ANDROID_HOME, else the default of the system, which is
# ~/Library/Android/sdk on macOS and ~/Android/Sdk elsewhere (on Windows
# gomobile's is ~/AppData/Local/Android/sdk: set ANDROID_HOME there). The
# bind below is given what the check chose, so that both look in one place.
APP_CORE_SDK = sdk="$$ANDROID_HOME"; \
	if [ -z "$$sdk" ]; then \
		if [ "$$(uname -s)" = Darwin ]; then sdk="$$HOME/Library/Android/sdk"; else sdk="$$HOME/Android/Sdk"; fi; fi

app-core-android: ui
	@$(APP_CORE_SDK); \
	ndk="$$ANDROID_NDK_HOME"; \
	if [ -z "$$ndk" ]; then ndk=$$(ls -d "$$sdk"/ndk/*/ 2>/dev/null | tail -n 1); fi; \
	if [ -z "$$ndk" ] || [ ! -d "$$ndk" ]; then \
		echo "app-core-android: no Android NDK: set ANDROID_NDK_HOME, or install one under ANDROID_HOME/ndk/ (ANDROID_HOME is '$$sdk')" >&2; exit 1; fi; \
	if [ -z "$$(ls -d "$$sdk"/platforms/android-*/android.jar 2>/dev/null)" ]; then \
		echo "app-core-android: no Android SDK platform (platforms/android-<n>/android.jar) under ANDROID_HOME '$$sdk', which gomobile compiles the Java against" >&2; exit 1; fi; \
	PATH="$${JAVA_HOME:+$$JAVA_HOME/bin:}$$PATH"; \
	if ! command -v javac >/dev/null 2>&1 || ! command -v jar >/dev/null 2>&1; then \
		echo "app-core-android: no javac and jar, in JAVA_HOME/bin or on the PATH: a JDK (17) is needed for the Java classes of the .aar" >&2; exit 1; fi
	mkdir -p $(dir $(APP_CORE_AAR))
	$(APP_CORE_BUILD_TOOLS)
	@$(APP_CORE_SDK); \
	ANDROID_HOME="$$sdk" PATH="$${JAVA_HOME:+$$JAVA_HOME/bin:}$(CURDIR)/$(APP_CORE_TOOLS):$$PATH" GOFLAGS="-buildvcs=false $$GOFLAGS" \
		$(APP_CORE_TOOLS)/gomobile bind -target $(APP_CORE_ANDROID_TARGETS) -androidapi 26 $(APP_CORE_ANDROID_BIND) -o $(APP_CORE_AAR) $(APP_CORE_PKG)

app-core-ios: ui
	@if [ "$$(uname -s)" != Darwin ]; then \
		echo "app-core-ios: needs macOS with Xcode, to build an XCFramework; this is $$(uname -s)" >&2; exit 1; fi; \
	if ! command -v xcodebuild >/dev/null 2>&1 || ! xcrun --sdk iphoneos --show-sdk-path >/dev/null 2>&1; then \
		echo "app-core-ios: no Xcode with the iPhone SDK: install Xcode and select it (xcode-select -s <Xcode.app>/Contents/Developer); xcrun --sdk iphoneos --show-sdk-path must answer" >&2; exit 1; fi
	mkdir -p $(dir $(APP_CORE_XCF))
	$(APP_CORE_BUILD_TOOLS)
	PATH="$(CURDIR)/$(APP_CORE_TOOLS):$$PATH" GOFLAGS="-buildvcs=false $$GOFLAGS" \
		$(APP_CORE_TOOLS)/gomobile bind -target ios,iossimulator $(APP_CORE_BIND) -o $(APP_CORE_XCF) $(APP_CORE_PKG)

# The iOS app (app/ios; app/README.md, "The iOS app"), on macOS with Xcode
# alone; the scripts are tools/app-ios/'s. app-ios-project writes the Xcode
# project from app/ios/project.yml with the pinned XcodeGen, built from its
# source under APP_IOS_TOOLS the first time; app-ios-drift fails where the
# committed project differs from what project.yml generates; app-ios-test
# runs the package's tests on the Mac itself; app-ios-build builds the app for
# the Simulator from the committed project, its web UI made by the build, to
# APP_IOS_DERIVED. The recipes use no feature of GNU Make 4: macOS's make is
# 3.81.
APP_IOS_TOOLS       ?= $(OUT)/app-ios-tools
APP_IOS_DERIVED     ?= $(OUT)/app-ios-derived
APP_IOS_DESTINATION ?= generic/platform=iOS Simulator
APP_IOS_CHECK = if [ "$$(uname -s)" != Darwin ]; then \
		echo "$@: needs macOS with Xcode; this is $$(uname -s)" >&2; exit 1; fi; \
	if ! command -v xcodebuild >/dev/null 2>&1 || ! xcrun --sdk iphonesimulator --show-sdk-path >/dev/null 2>&1; then \
		echo "$@: no Xcode with the iOS Simulator SDK: install Xcode and select it (xcode-select -s <Xcode.app>/Contents/Developer)" >&2; exit 1; fi

app-ios-project:
	@$(APP_IOS_CHECK)
	APP_IOS_TOOLS="$(APP_IOS_TOOLS)" sh tools/app-ios/generate.sh

app-ios-drift:
	@$(APP_IOS_CHECK)
	APP_IOS_TOOLS="$(APP_IOS_TOOLS)" sh tools/app-ios/drift.sh

app-ios-test:
	@$(APP_IOS_CHECK)
	swift test --package-path app/ios --scratch-path "$(APP_IOS_DERIVED)/swiftpm"

app-ios-build:
	@$(APP_IOS_CHECK)
	xcodebuild -project app/ios/Massimo.xcodeproj -scheme Massimo -configuration Debug \
		-destination '$(APP_IOS_DESTINATION)' -derivedDataPath "$(APP_IOS_DERIVED)" \
		GO="$$(command -v go)" build

# The workflows under .github/workflows/ by actionlint, their run:
# scripts by shellcheck where it is on the PATH. The tool is pinned in a
# module of its own, tools/actionlint/go.mod, kept out of massimo's
# go.mod; go tool builds it once into the build cache (tools/actionlint/
# README.md). CI's job actionlint runs it (GUIDELINES/project/CI.md,
# section 2).
actionlint:
	go tool -modfile=tools/actionlint/go.mod actionlint

# Cross builds; each lands in $(OUT)/, or nowhere for cross-check:
# $(call crossout,<file>) is $(OUT)/<file>, or /dev/null where
# CROSS_DISCARD is set, and go build then compiles and links the binary
# and writes nothing (AP CleanRuns, D2-A).
CROSS_DISCARD ?=
crossout = $(if $(CROSS_DISCARD),/dev/null,$(OUT)/$(1))

windows: ui
	GOOS=windows GOARCH=amd64 $(CROSS) -o $(call crossout,massimo-windows-amd64.exe) $(PKG)

linux: ui
	GOOS=linux GOARCH=amd64 $(CROSS) -o $(call crossout,massimo-linux-amd64) $(PKG)

linux-arm64: ui
	GOOS=linux GOARCH=arm64 $(CROSS) -o $(call crossout,massimo-linux-arm64) $(PKG)

# Raspberry Pi 2/3/4 with a 32-bit OS (LoxBerry on Raspberry Pi OS 32-bit).
linux-armv7: ui
	GOOS=linux GOARCH=arm GOARM=7 $(CROSS) -o $(call crossout,massimo-linux-armv7) $(PKG)

# Raspberry Pi 1 (A, B, B+) and Zero / Zero W: ARMv6 with a hardware FPU.
linux-armv6: ui
	GOOS=linux GOARCH=arm GOARM=6 $(CROSS) -o $(call crossout,massimo-linux-armv6) $(PKG)

# macOS on Intel and on Apple silicon.
darwin-amd64: ui
	GOOS=darwin GOARCH=amd64 $(CROSS) -o $(call crossout,massimo-darwin-amd64) $(PKG)

darwin-arm64: ui
	GOOS=darwin GOARCH=arm64 $(CROSS) -o $(call crossout,massimo-darwin-arm64) $(PKG)

darwin: darwin-amd64 darwin-arm64

cross: linux linux-arm64 linux-armv7 linux-armv6 darwin windows

# Every platform of cross compiled and linked, and no binary written: the
# test gate's check that every platform builds (GUIDELINES/project/
# _CONTRACT.md), which leaves no $(OUT)/ behind; CI's job Vet and test
# runs it (AP CleanRuns, D2-A).
cross-check:
	$(MAKE) --no-print-directory cross CROSS_DISCARD=1

# The store's benchmarks (internal/store/events_bench_test.go) as test
# binaries for the Raspberry Pis, the Pi 5's arm64 and the Pi 1's armv6,
# to run on a copy of a box's store (docs/store.md section 5, "Measuring
# on a box").
store-bench: ui
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go test -c -trimpath -o $(OUT)/store-bench-linux-arm64 ./internal/store
	GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go test -c -trimpath -o $(OUT)/store-bench-linux-armv6 ./internal/store

# The package's unit: the embedded one with the package's binary path and
# without the update helper's flag (packaging/deb/unit.sh).
deb-unit:
	packaging/deb/unit.sh packaging/systemd/massimo.service $(OUT)/deb/massimo.service

# One Debian package per architecture, from the binaries of `make cross`.
packages: linux linux-arm64 linux-armv6 deb-unit
	VERSION=$(DEBVER) NFPM_ARCH=amd64 BINARY=$(OUT)/massimo-linux-amd64 $(NFPM) package -f packaging/nfpm.yaml -p deb -t $(OUT)/massimo_$(DEBFILE)_amd64.deb
	VERSION=$(DEBVER) NFPM_ARCH=arm64 BINARY=$(OUT)/massimo-linux-arm64 $(NFPM) package -f packaging/nfpm.yaml -p deb -t $(OUT)/massimo_$(DEBFILE)_arm64.deb
	VERSION=$(DEBVER) NFPM_ARCH=arm6 BINARY=$(OUT)/massimo-linux-armv6 $(NFPM) package -f packaging/nfpm.yaml -p deb -t $(OUT)/massimo_$(DEBFILE)_armhf.deb

# The amd64 package installed, checked and purged in a Debian container
# (packaging/deb/test.sh); DEB_IMAGE picks the release.
# The package version of VERSION, which TestDebVersion reads.
debver:
	@echo '$(DEBVER)'

# VERSION and FLAVOUR of the commit checked out, which TestMakeVersionTags
# reads in a repository of its own (make -f <this Makefile> version).
version:
	@echo '$(VERSION) $(FLAVOUR)'

deb-test:
	docker run --rm -v "$(CURDIR)/$(OUT):/dist:ro" -v "$(CURDIR)/packaging/deb/test.sh:/test.sh:ro" $(DEB_IMAGE) bash /test.sh

# The amd64 package under a real systemd, each case in a container of its
# own with systemd as its first process (packaging/deb/systemd-test.sh):
# the start, the restart, the upgrade from v0.12.0-alpha.1 with the
# service running; DEB_IMAGE picks the release, OLD_DEB a local copy of
# v0.12.0-alpha.1's package.
deb-systemd-test:
	packaging/deb/systemd-test.sh $(DEB_IMAGE)

# The apt repository built from the packages with a throwaway key and
# installed from in a Debian container (packaging/apt/test.sh).
apt-test:
	packaging/apt/test.sh $(DEB_IMAGE)

# The F-Droid repository made and signed with throwaway keys from the
# releases of a gh of the test's own (packaging/fdroid/test.sh; its head names
# what it needs: a JDK 17, the Android SDK's build-tools, and the network for
# fdroidserver, or FDROID_VENV, a virtual environment that has it). It runs
# on the host, so at TEST_NICE like the Go tests.
fdroid-test:
	$(NICE) packaging/fdroid/test.sh

# The rolling F-Droid repository (the nightly and devel builds' app) made and
# signed the same way from the two rolling releases of a gh of the test's own
# (packaging/fdroid/test-rolling.sh; the same needs as fdroid-test).
fdroid-rolling-test:
	$(NICE) packaging/fdroid/test-rolling.sh

# The site's build with the rolling F-Droid repository beside the numbered one,
# both made and signed with throwaway keys (packaging/fdroid/test-rolling-site.sh;
# the same needs as fdroid-test): the pages, the checks under the rolling
# profile, and what leaves the rolling repository out of the site.
fdroid-rolling-site-test:
	$(NICE) packaging/fdroid/test-rolling-site.sh

# The site's pages and the docs of the commit checked out, without the apt
# repository and the F-Droid repository, into $(OUT)/site, every link checked
# (packaging/site/build.sh; packaging/README.md, "The site"). Serve it to read
# it, the links are root-relative: python3 -m http.server -d $(OUT)/site
site:
	rm -rf $(OUT)/site
	packaging/site/build.sh --out $(OUT)/site --no-apt --no-fdroid --ref main=HEAD

# build-release builds every binary and package and the files a GitHub release
# carries besides them: the build record (packaging/build-record.sh), which
# holds the build's log, SHA256SUMS for people, and the manifest the
# release workflow signs and `massimo update` verifies; SHA256SUMS and the
# manifest list the record, so the signature covers it. Run by the
# workflow with VERSION and FLAVOUR set, and RELEASE for a rolling build;
# locally it shows what a release would hold. The build runs as a sub-make
# through tee, under bash with pipefail, so that its failure still fails
# the release; the command line's VERSION, FLAVOUR and RELEASE reach it.
RECORD = massimo-build.txt
# The binaries and packages build side by side; -Otarget keeps each
# target's output together, so that the record's log reads target by
# target. A make without -O (macOS's 3.81) runs it with RELEASE_JOBS=.
RELEASE_JOBS ?= -j4 -Otarget
build-release: SHELL := bash
build-release: .SHELLFLAGS := -eo pipefail -c
build-release: clean
	mkdir -p $(OUT)
	started=$$(date -u +%Y-%m-%dT%H:%M:%SZ); \
	$(MAKE) --no-print-directory $(RELEASE_JOBS) release-files VERSION='$(VERSION)' FLAVOUR='$(FLAVOUR)' RELEASE='$(RELEASE)' 2>&1 | tee $(OUT)/build.log; \
	VERSION='$(VERSION)' FLAVOUR='$(FLAVOUR)' RELEASE='$(RELEASE)' LDFLAGS='$(LDFLAGS)' BUILD_STARTED="$$started" \
		packaging/build-record.sh $(OUT)/build.log github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION) \
		$(addprefix $(OUT)/,$(BINARIES)) > $(OUT)/$(RECORD)
	rm -f $(OUT)/build.log
	cd $(OUT) && sha256sum $(BINARIES) $(PACKAGES) $(RECORD) > SHA256SUMS
	go run ./internal/update/mkmanifest -tag $(VERSION) -commit $$(git rev-parse HEAD) \
		-flavour $(FLAVOUR) -release '$(RELEASE)' -dir $(OUT) $(BINARIES) $(PACKAGES) $(RECORD) > $(OUT)/massimo-release.json

# The binaries and packages of a release, which `make build-release` logs.
release-files: cross packages

clean:
	rm -rf massimo $(OUT) internal/server/ui/parts.js internal/server/ui/connect-parts.js

# What the test suites leave in the checkout: the UI suite's results/
# (the screenshots, videos and traces of failed tests and the servers'
# logs) and pytest's cache, the emulator suite's results/, and Python's
# __pycache__ under tools/, outside a virtual environment. make clean
# leaves them, since build-release runs it first (AP CleanRuns, D5-A).
clean-tests:
	rm -rf tools/ui-test/results tools/ui-test/.pytest_cache tools/app-emulator/results
	find tools -name .venv -prune -o -name node_modules -prune -o -type d -name __pycache__ -prune -exec rm -rf {} +

# clean and clean-tests, and what make installed into the checkout: the
# type check's GUIDELINES/temp/ui-check/, and tools/ui-check/node_modules
# where npm installed it there (tools/ui-check/README.md), the brand
# generator's Python environment, the app's Gradle builds and the core's
# .aar and XCFramework (make app-core-android, make app-core-ios). Never
# .env, a store, tools/ui-test/.venv, which is made by hand
# (tools/ui-test/README.md), or what every checkout shares: Go's caches,
# npm's and Docker's images (AP CleanRuns, D5-A).
distclean: clean clean-tests
	rm -rf GUIDELINES/temp/ui-check tools/ui-check/node_modules $(BRAND_VENV) app/android/app/build app/android/link/build app/android/server/build app/android/build app/android/.gradle app/android/.kotlin app/android/core app/ios/Frameworks app/ios/.build app/ios/.swiftpm
