# Massimo — CI Conventions (v1.132.0)
What CI does in this project, for whoever has to change it.
`/AGENTS.md` names this file as the canonical owner of CI conventions,
so a rule that lives only in a workflow YAML — a version pin,
an ordering constraint, a reason a step exists — belongs here as well,
in words.
The pipeline is the source of truth for *what* runs;
this document is the source of truth for *why*.

## Contents

<!-- BEGIN GENERATED CONTENTS - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
1. Where CI Is Defined
2. What Runs, and When
3. The Commands Are the Project's Commands
4. Guideline Gates
5. Secrets and Variables
6. Releases
7. Runner Constraints
8. Dependabot and the Repository's Settings
9. Document Governance
<!-- END GENERATED CONTENTS -->

## 1. Where CI Is Defined

| Platform | Files |
|----------|-------|
| GitHub Actions | `.github/workflows/ci.yml` (a push to `main`, to a maintenance branch `maint/<x.y>` or of a version tag, a pull request, a manual run), `.github/workflows/build.yml` (the release's build, called by ci.yml beside its tests and by nightly.yml), `.github/workflows/release.yml` (signing and publishing, called by ci.yml once its tests have passed and the build is done, and by nightly.yml), `.github/workflows/nightly.yml` (the nightly build, daily at 02:30 UTC and by hand on `main`), `.github/workflows/platforms.yml` (the Windows service and macOS LaunchDaemon jobs, called by ci.yml beside its tests and by nightly.yml before its build), `.github/workflows/retry.yml` (a macOS or Windows job no runner took, run again in a tag's run of ci.yml and in a nightly run, once that run has ended), `.github/workflows/publish.yml` (called by release.yml, or run by hand for a tag), `.github/workflows/caches.yml` (CodeQL's overlay databases of older commits deleted from the Actions caches, every hour), `.github/workflows/ui-soak.yml` (the UI suite, each test three times in a shuffled order, daily at 00:20 UTC, by hand and on a pull request that changes the soak; it gates nothing) |

There is no other platform.

## 2. What Runs, and When

How a run decides what it does, in the order it decides;
the table and the paragraphs below give each step's reasons.

```mermaid
flowchart TD
    start{{"What started the run"}}
    start -->|"a pull request, a push to main or maint/x.y,<br/>a version tag, or a manual run: ci.yml"| relcommit
    start -->|"02:30 UTC or by hand: nightly.yml"| pick
    start -->|"00:20 UTC, by hand or the soak's change: ui-soak.yml"| soak["UI soak: each test three times, shuffled,<br/>in the four cases; red where one failed,<br/>gating nothing"]
    start -->|"a push to a release branch"| idle["Nothing runs"]

    subgraph gate ["ci.yml, What to test: the answers every job reads"]
        relcommit{"A push to main or maint/x.y<br/>of a release commit?"}
        same{"The same code as before?<br/>fingerprint.sh same"}
        siteonly{"The site's documents<br/>and untested ones alone?"}
        known{"On a push: is this code's<br/>verdict known?<br/>code-result.sh"}
        codetrue["code=true"]
        record{"Does the Tested record<br/>before hold this code's<br/>fingerprint?"}
        relcommit -->|no| same
        same -->|"yes: code=false"| known
        same -->|no| siteonly
        siteonly -->|"yes: code=false, site=true"| known
        siteonly -->|no| codetrue
        known -->|"no: test it after all"| codetrue
        codetrue --> record
    end

    relcommit -->|"yes: suite=false"| skipped["Every job skipped, nothing built:<br/>the tag's run tests the commit"]
    known -->|"yes, or a pull request"| docs["Guidelines and Code result,<br/>Site where site=true"]
    record -->|"yes: tested=true"| retest["Guidelines, and what had not passed<br/>for this code: UI test, LAN,<br/>Android app and emulator, Fuzz, macOS, Windows"]
    record -->|no| full["Every test job, Guidelines, Site;<br/>Fuzz on a push only"]
    paths["A pull request runs UI test, LAN, Backup targets, App core,<br/>Android app and emulator, macOS and Windows<br/>only where it touches their paths, no document counting;<br/>Debian package and Race only where it reaches<br/>what they build or test: ci-reach.sh"]
    retest -.- paths
    full -.- paths
    docs --> atp["All tests passed:<br/>green, it writes the Tested record;<br/>a macOS or Windows job no runner took<br/>is not run on a pull request, a manual run<br/>or main, run again by Retry on a tag"]
    retest --> atp
    full --> atp
    atp -->|"green, a push to main, site=true"| deploy["Deploy site"]
    codetrue -->|"a push to main or of a tag:<br/>Build beside the tests"| kind

    subgraph night ["nightly.yml, What to ship, then Platforms"]
        pick{"A commit of main newer than<br/>release/nightly whose suite passed?"}
        ship{"Do the Tested records say macOS<br/>or Windows did not run for its code?"}
        athead{"Is it main's head?"}
        plat["Platforms: that job on main's head,<br/>run again by Retry where no runner came"]
        pick -->|"yes: the newest"| ship
        ship -->|yes| athead
        athead -->|yes| plat
    end
    athead -->|"no: the night is skipped"| skipnight["No nightly build, no site"]

    subgraph build ["build.yml, What to release"]
        kind{"What does the run release?"}
        devel{"Is release/devel at<br/>or after the commit?"}
        nothing["Nothing to release"]
        rdevel["devel: binaries, packages, SHA256SUMS,<br/>manifest, and the nightly app's<br/>and add-on's APKs, unsigned"]
        rtag["the release: the same, and the app's<br/>APK and AAB and the add-on's APK,<br/>unsigned"]
        rnightly["nightly: the same as devel"]
        kind -->|"a push to main"| devel
        kind -->|"a version tag"| rtag
        kind -->|"the nightly build"| rnightly
        devel -->|no| rdevel
        devel -->|yes| nothing
    end
    ship -->|no| kind
    plat -->|"passed; else the night is skipped"| kind
    pick -->|"no, or main's head is a release commit"| nothing

    subgraph rel ["release.yml, signing and publishing"]
        sign["Sign and publish, the app's two jobs,<br/>Homebrew and apt: one approval in signing,<br/>the release key, the release branch moved"]
        rolling["The rolling build: the rolling key in<br/>signing-rolling, its release replaced,<br/>the nightly app's and add-on's<br/>APKs signed"]
        attest["Attest the signed files"]
        site["Site: built and deployed to Pages"]
        sign --> attest
        rolling --> attest
        sign --> site
        rolling --> site
    end

    rtag -->|"once All tests passed"| sign
    rdevel -->|"once All tests passed"| rolling
    rnightly -->|"its suite, and Platforms, passed before"| rolling
    nothing -->|"Site still, but not at a release commit"| site
```

| Trigger | Jobs |
|---------|------|
| push to `main`, pull request (each push to its branch) | Vet and test (gofmt, go vet per platform, go test with `-count=1`, its skipped tests and its slowest tests and packages named in the summary, the three tests that need root once more as root, the store's benchmarks once each with `-short`, `make cross-check`, every platform built and none kept); actionlint (`make actionlint`: the workflows by actionlint, their `run:` scripts by the runner's shellcheck); UI types (`make ui-check`: `tsc --noEmit` over the web UI's parts, `internal/server/ui/src/`, then Biome's two hooks rules over them); Race (`make race`, the race detector on `internal/server`, `internal/store`, `internal/cubelan`, `internal/proxy`, `internal/serve`, `internal/announce`, `internal/notify`, `internal/engine`, `internal/cubeio`, `internal/certs` and `app/core`, `-count=1` and `-timeout 30m`, `checkptr` off for the packages under `modernc.org` alone, its skipped and its slowest tests named in the summary; on a pull request only where a changed file reaches what it tests, as the job Debian and Race reach answers, `packaging/ci-reach.sh`, below, where the web UI's files that are no Go files do not count); armv6 (ARM runner) (every package's tests with `-short`, `-count=1` and `-timeout 30m` on 32-bit ARM, on GitHub's 64-bit ARM runner `ubuntu-24.04-arm`, whose machine `packaging/arm32-probe.sh` tries first: where it runs 32-bit ARM programs, `make test-armv6 QEMU_ARM=` runs them as they are, then `make test-armv6-qemu` the tests of `internal/certs`, `internal/testkit/storekit` and `internal/protocol/cube` under Ubuntu's `qemu-user` as the Raspberry Pi 1's core; where it does not, `make test-armv6` runs every package's under that emulation; the summary says which, and names the skipped and the slowest tests); Fuzz on a push to `main` only (`make fuzz`, every fuzz target for 10 s, a crash's input kept as the artifact `fuzz-crash`, Go 1.26's own deadline passed with a warning); govulncheck for linux and windows; Debian package (`make packages`, run again by `packaging/net-retry.sh` where a network fault cut it, then the amd64 one installed, checked and purged in a trixie and a bookworm container, then under systemd, each case in a container of its own (`make deb-systemd-test`: the first start, the restart, the upgrade from v0.12.0-alpha.1 with the service running), and installed again from an apt repository built with a throwaway key, and on trixie alone the F-Droid repository made and signed with throwaway keys from the releases of a stand-in `gh` and read back with `apksigner` and `jarsigner` (`make fdroid-test`, `packaging/fdroid/test.sh`, on the runner's JDK 17 and Android SDK, with fdroidserver installed from the hashed `packaging/fdroid/requirements.txt` into one virtual environment that the three tests share), then the rolling F-Droid repository the same way from two rolling releases of a stand-in `gh` (`make fdroid-rolling-test`, `packaging/fdroid/test-rolling.sh`), then the site built with both repositories (`make fdroid-rolling-site-test`, `packaging/fdroid/test-rolling-site.sh`), each of the three failing the step by itself; the packages uploaded as the artifact `packages`; on a pull request only where a changed file reaches what it builds, as Race); Platforms (platforms.yml, which nightly.yml calls too, its jobs "Platforms / Windows service" and "Platforms / macOS LaunchDaemon"): Windows service (the unit tests of the update, the installer, the command line, the start's guard among them, discovery, `internal/safefile`, the causes of errors, `internal/cause`, the kit's own tests, `internal/testkit`, and the settings file's parser, `internal/env`; install, run, update from the API and by hand, roll back, remove, on a Windows runner; then a second `serve` announcing itself beside Windows' own mDNS, found by `massimo discover`; on a pull request only when it changes the job's own paths or the announcement's, as the job What to test answers, and not on the merge of a pull request that found it not needed); macOS LaunchDaemon (the unit tests of the update, the installer, the command line, `internal/safefile`, `internal/cause` and the kit's own tests, `internal/testkit`; first `install` on the template's settings, `packaging/launchd/template-test.sh`: the message and its owner line run as printed, a loaded job restarted, a booted-out one left stopped, the web UI's way, the purge; then the same as Windows on a macOS runner, with a self-signed certificate: the service installed with `-tls self-signed`, the health check and the API over `https://`; then the Homebrew formula rendered for a tarball of the checkout, built from source, tested and checked for the marker; then a second `serve` beside Apple's mDNSResponder, found and resolved by `dns-sd`; on a pull request as the Windows job, with its own paths); UI test (the web UI's pytest suite, three jobs per case, each with a third of its tests (`UI_TEST_SHARD`), "UI test (1100-en, 1/3)", "UI test (1100-en, 2/3)" and "UI test (1100-en, 3/3)" to "UI test (390-de, 3/3)", each its shard of its case in four workers, its log naming the 20 slowest phases of the tests; on failure the failed tests' screenshots, and the screenshots, videos and traces of their run once more, as `ui-test-results-<case>-<shard>`; and "UI test (screenshots)", the screenshot set in a job of its own, uploaded as the artifact `ui-screenshots`, the PNGs only; on a pull request only when it changes the UI, its bundler (`tools/uibundle`), the vendored Preact, the server's own Go files but for its tests, the OpenAPI file, its suite, the suites' work-directory helper (`tools/workdir/`) or `ci.yml`, as the job What to test answers); LAN against avahi (`make lan-test`: a second `serve`'s searches finding a fake Cube, losing it with its cable pulled and finding it again, then from a box's proxy too; `serve` beside avahi-daemon, `avahi-browse` and `massimo discover` on a client; a third `serve` following the Cube by its serial to another address after the loss; in Docker; on a pull request only when it changes the announcement, discovery, the shared port, the server's own files, the proxy, the Go module, the LAN test or `ci.yml`, as the job What to test answers, and not on the merge of a pull request that found it not needed); Backup targets (`make target-test`: the server backup's SMB target against Samba with signing and encryption required, and its S3 target against MinIO, in Docker, their live tests run with each server's address and account, a skipped one failing the run; on a pull request only when it changes `internal/serverbackup/`, `tools/target-test/`, the Go module or `ci.yml`, as the job What to test answers, and not for code that passed before, as Vet and test); App core (`make app-core-android`, the core `app/core/` bound by gomobile into an `.aar` in the checkout and in a copy of the tree at another path, the two compared byte for byte, and the checkout's handed on as the artifact `app-core` to the two jobs below; on a pull request only when it changes the core or a source it is built from, as the job What to test answers, and not for code that passed before, as Backup targets, but also wherever Android app and Android emulator run, which need its `.aar`); Android app (`app/version.json` against its tag, Go set up for Gradle, which builds the web UI's bundle itself, the core's `.aar` from App core taken into the tree, the debug build of the app with its unit tests and lint, and of the add-on Massimo Server, which carries the core, the core's library of each ABI listed in the add-on's APK and none in the app's, the release APKs of both built at two paths from the same `.aar` and compared byte for byte, then the AAB, the nightly APK and the add-on's release and nightly APKs signed with a key made for the run; on a pull request only when it changes `app/`, the web UI's files the app bundles, what the app's bundle is made from, the action that builds the bundle in the emulator job (`.github/actions/ui-bundle/`), `packaging/app-*.sh`, `tools/app-emulator/`, the suites' work-directory helper (`tools/workdir/`), `ci.yml`, `build.yml` or `release.yml`, as the job What to test answers, and not on the merge of a pull request that found it not needed); Android emulator (three legs, "Android emulator (1/3)" to "(3/3)", each a runner and an emulator of its own and its own test classes, `tools/app-emulator/legs.txt`, the core's `.aar` from App core taken into the tree before the build; `make app-emulator-test`: the app's instrumented tests on an emulator of the pinned image, KVM given to the runner's user, against two servers on the runner with the fake Cube, the fingerprint simulated, in a step with a time limit of its own, strict: a test skipped or fewer run than the sources declare fail it; its results, the emulator's log, the device's, the servers', the screens of failed tests and Gradle's report and JUnit results, as the artifact `app-emulator-results-<leg>` (`-1` to `-3`), on a failure or a cancellation, and kept seven days on a pass; where Android app runs, its three legs' result, one, counted with Android app's under the Tested record's `app=`); Guidelines (section 4); Site (`packaging/site/build.sh --no-apt --no-fdroid`: the site's pages and the docs of the commit, every link checked, a document under `docs/` that is missing from `docs/fragments/_documents.md`, and that `packaging/site/site.py` does not leave out by name, failing it; never deployed; also for a change to the site's documents alone); Code result, for a change to documents alone only (`packaging/code-result.sh`: the verdict of the last run that tested the code, below) |
| beside the jobs above, on a push | Build (build.yml): What to release decides what the run releases, then every target built without cgo with the Debian packages, the build record, `SHA256SUMS` and the manifest, the provenance attested; for a version tag the Android app's APK and AAB, for the devel and the nightly build the nightly app's APK, and in a job of its own the add-on's APK, unsigned, attested too; nothing signed (section 6) |
| after every job above | All tests passed: fails unless none of them failed or was cancelled, but for a macOS or Windows job no runner took on a pull request, a manual run or a push to `main`, which counts as not run, and names each with its result in its summary, an annotation for each that did not pass, and on a pull request in one comment; a job that passed only on a re-run counts, and is named in a line of the summary, a warning, that comment and, on a pull request, a comment of its own; then, on a push, once Build is done, Release (release.yml): a push to `main` becomes the `devel` build, the GitHub release `release/devel` replaced in place, signed with the rolling key (section 6); then, at every run of release.yml, Site (site.yml): the site built with the signed apt index made last and the docs of every channel, and deployed to GitHub Pages; nothing where no release carries the index yet; for a push to `main` of the site's documents alone, which has no Build and so no Release, Deploy site (site.yml) instead |
| push to a maintenance branch `maint/<x.y>` (`make freeze`, section 6) | every job of the first row, as for a push to `main`, Fuzz included, and a release commit's push runs What to test alone, as on `main`; All tests passed writes the Tested record, but a macOS or Windows job no runner took fails it, as on a tag, since no nightly build follows the branch; no Build and no Release: the `devel` and nightly builds and the site stay `main`'s, and release.yml's Site, which runs for a release of nothing too, would deploy the site from the branch |
| by hand on any branch (`gh workflow run ci.yml --ref <branch>`, `-f only=…`, `-f skip=…`; the paragraph on the manual run, below) | the jobs of the first row, as for a push to `main`, but with no base: What to test answers true for every job, less the groups of jobs the words of `only` and `skip` leave out, and Fuzz never runs; Guidelines reads the commit messages of the branch's own commits (section 4); "Guidelines (manual run)" and "All tests passed (manual run)" are the two checks; no Build, no Release, no Deploy site, no Tested record |
| push to a release branch (`release/alpha`, later `release/beta` and `release/stable`) | nothing: ci.yml listens to `main`, the maintenance branches and the tags; the release moved the branch to a commit ci.yml had tested |
| a version tag | every job above, as for a push to `main`, Build included, a macOS or Windows job no runner took failing it, which Retry runs again; then release.yml: sign the manifest and `SHA256SUMS` with the release key, verify the signatures against the public key compiled into `massimo`, publish the GitHub release; with the app's keys set, sign the Android app and the add-on, add them to the release and their lines to `SHA256SUMS`, sign that again and attest the signed files (section 6); then, with the deploy key set, the Homebrew formula of the release's channel rendered and pushed to the tap (publish.yml, section 6), and, with the apt key set, the apt repository rebuilt from the releases and deployed to GitHub Pages |
| daily at 02:30 UTC, or by hand (`gh workflow run nightly.yml --ref main`) | nightly.yml: What to ship (`packaging/nightly-pick.sh`) picks the newest commit of `main` whose suite passed and that is newer than the one the nightly build carries, and Platforms runs the macOS or Windows job first, on `main`'s head, where the Tested records say the job did not run for its code, the night skipped where that commit is not `main`'s head; once Platforms passed or was not needed (Platforms passed), build.yml, then release.yml: the nightly build, `release/nightly`; nothing where there is no such commit, and nothing, the site included, where Platforms did not pass (section 6). By hand, `dry_run` ships nothing and `platforms` runs both jobs on `main`'s head |
| daily at 00:20 UTC, by hand (`gh workflow run ui-soak.yml --ref main`, `-f repeat=<n>`, `-f seed=<n>`), or a pull request that changes `ui-soak.yml` or `tools/ui-test/soak_summary.py` | ui-soak.yml: the web UI's suite in its four cases, "UI soak (1100-en)", "UI soak (1100-de)", "UI soak (390-en)" and "UI soak (390-de)", each test three times (`UI_TEST_REPEAT`) in the order of a seed (`UI_TEST_SHUFFLE`), the run's id unless one is given; each job's summary lists the tests that failed in a repeat, with their case and how many of their runs failed; red where a test failed once, and no other workflow or check waits for it (below) |
| a tag's run of ci.yml or a nightly run that ended failed | retry.yml: where a macOS or Windows job no runner took is all that failed, the run's failed jobs and those after them run again, about 20 minutes later, at most twice (`packaging/ci-retry.sh`; below) |
| by hand (`gh workflow run publish.yml -f tag=<tag>`) | publish.yml: the formula of a release already out, such as the one published before the tap existed |
| every hour at :23, or by hand (`gh workflow run caches.yml`, `-f dry_run=true` to delete nothing) | caches.yml: CodeQL's overlay databases of all but the three newest commits of `main` deleted from the Actions caches, for each language (`packaging/cache-prune.sh`; section 3) |

**The manual run.**
A branch that is not ready for a pull request gets CI by hand:
`gh workflow run ci.yml --ref <branch>`,
and `gh run watch <id> --exit-status` follows the run it started,
the id being that of the branch's newest manual run:
`gh run list --workflow ci.yml --branch <branch> --event workflow_dispatch --limit 1 --json databaseId --jq '.[0].databaseId'`.
The branch may be any whose `ci.yml` has the trigger (below),
and no pull request is needed.
The run has no base to compare with and no record to read,
so What to test answers true for every job and the run tests all of it,
less what the two inputs leave out.

- **The words.**
  `-f only='go ui'` runs the groups it names,
  and `-f skip='android macos windows'` runs all but the groups it names;
  both empty run everything,
  and both set, or a word that is none of those below,
  fails What to test with every other job skipped, and the run is red
  (`packaging/ci-words.sh`).
  The words are `go` (Vet and test), `race`, `armv6`,
  `ui` (the UI test jobs and the screenshots), `lan`, `targets` (Backup targets),
  `android` (Android app and Android emulator), `core` (App core), `macos`, `windows`,
  `vuln` (govulncheck), `deb`, `actionlint`, `uitypes` (UI types) and `site`.
  Guidelines always runs, and Fuzz never does on a manual run.
  App core runs for the Android jobs too, which cannot do without its `.aar`:
  `only='android'` runs it beside them and `skip='core'` leaves out its own check,
  not the library they are built with;
  `skip='android'` leaves them out and still runs it for its own check,
  and `skip='android core'` leaves out all three
  (`TestCIAppCoreOnAManualRun`).
  The summary of What to test names the groups left out.
- **The names apart.**
  The rulesets of `main` and `maint/*` require "All tests passed" and "Guidelines"
  by name from GitHub Actions on a pull request's head commit.
  A manual run of that commit, which may leave jobs out,
  must not stand in for the pull request's own result, green or red,
  so its two jobs are named "Guidelines (manual run)" and "All tests passed (manual run)",
  and a check of the old names is not satisfied by them.
  A job that was skipped or cancelled before it started shows the text of its name expression,
  never the plain name, so it satisfies no required check either;
  Code result (`packaging/code-result.sh`) knows that text and leaves such a job out.
- **The Guidelines range.**
  A manual run reads the commit messages of the branch's own commits,
  from the closest of `origin/main` and `origin/maint/*` to `HEAD`:
  the branch with the fewest commits in `<branch>..HEAD`, `origin/main` on a tie
  (`packaging/ci-base.sh`; the job's checkout holds every branch).
  Against `origin/main` alone, a branch of `maint/0.18`
  would bring in the maintenance commits `main` has not yet received.
- **The concurrency group.**
  A manual run has a group of its own, `CI-manual-<ref>`,
  so that it never takes the place of a push run of `main` that waits;
  a newer manual run of a branch cancels the older.
- **What it leaves alone.**
  Nothing is built, released or deployed (Fuzz, Build, Release and Deploy site
  name `github.event_name == 'push'`, which a test holds),
  no Tested status is written (that record is a pull request's and a push's),
  and the jobs' own caches (`packaging/go-cache.sh`, the Gradle cache)
  are saved by pushes to `main` alone;
  setup-go's own cache, still on in some jobs,
  saves into the ref's own scope, as on a pull request.
  A macOS or Windows job no runner took counts as not run, as on a pull request.
- **When GitHub offers it.**
  A run uses the `ci.yml` of the ref it runs,
  and `gh workflow run ci.yml --ref <branch>` is accepted for any branch
  whose own `ci.yml` has the trigger, before `main` has it
  (shown by a run of the branch that built it).
  Only the Run button of the Actions page needs the trigger
  in the default branch's `ci.yml`.
  A branch has the trigger once it holds `ci.yml`'s change,
  by a merge of `main` or of `maint/0.18` that has it.

Each commit runs the workflow once:
a push to a pull request's branch runs it as the pull request's,
not a second time as a push,
and the commits `main` receives run it as pushes to `main`.
A release commit runs the suite once, as its tag's:
its push to `main` runs What to test alone (below).
The release waits for the whole suite of the tag's run,
and runs with the tag as its ref,
which is why ci.yml calls release.yml (`workflow_call`)
rather than release.yml listening for ci.yml's end (`workflow_run`):
such a run carries the default branch,
which the `signing` environment does not admit.
The release branches receive only commits already on `main`,
so a push to one runs nothing.
The release is built beside the test jobs (build.yml, ci.yml's Build),
not after them:
the build holds no secret, and nothing is signed until All tests passed,
which Release waits for with the build;
a build whose tests fail is thrown away with the run.
That saves the build's four and a half minutes,
which used to follow the six of the UI suite's job,
the longest test job then (owner, 2026-11-10, AP ParallelBuild).
build.yml's What to release therefore decides at the start of the run;
`rolling` checks the release's commit again just before publishing.
A job after one that can be skipped names a status function in its `if:`:
GitHub otherwise adds `success()`,
which is false while any job up the chain was skipped, not only its own `needs`.
Fuzz is skipped on every pull request, and every job on a release commit's push,
so the test jobs, All tests passed and Release
(`!cancelled() && … && needs.tests.result == 'success'`) name one;
without it the first `devel` build, on 2026-11-10, was skipped.
Every test job waits for What to test, the gate that opens ci.yml:
on a push to `main` or to a maintenance branch of a release commit,
whose summary opens with `chore(release): `,
it answers `suite=false`,
and every job is skipped, All tests passed and Release too.
`make release <flavour>` pushes `main`, or the maintenance branch it runs on,
and the tag atomically, and the branch must equal its `origin` copy before,
so the tag's run tests that very commit;
running the suite on `main` as well tested it twice
and made a `devel` build under the release's own version (owner, 2026-11-10,
as file_checksum_search keeps one run per release).
The nightly build still finds the commit, through its tag's run.
A change to documents no test reads answers `code=false`:
every job but Guidelines is skipped, All tests passed passes,
and `main` makes no devel build,
its binaries being those of the commit before (owner, 2026-11-11, AP DocOnly).
Those documents are `GUIDELINES/wip/**`, `GUIDELINES/project/**`,
the generated `AGENTS.md` and `GUIDELINES/README.md`,
`CHANGELOG.md`, `CHANGELOG.d/**` and `LICENSE`,
declared as `[ci] untested` in `GUIDELINES/config.ini` and rendered into the contract;
`GUIDELINES/shared/tools/fingerprint.sh` refuses a list that names a shipped path
or config.ini itself.
What to test asks it whether the code is the same:
`fingerprint.sh same` of a pull request's base and its merge commit,
or of the commit the branch was at (`github.event.before`) and the one pushed;
a tag is always tested whole,
and the tool's exit 2, an unknown commit included, counts as code.
A release commit is recognised by its role,
as `commit_title.py` reads the summary,
so that `chore(release:<component>)` is one too.

A green run is carried to later commits with the same code (owner, 2026-11-11,
AP TestedTree).
All tests passed, once it has, writes a commit status, context `Tested`,
on the commit the run tested:
a pull request's head,
or the commit pushed to `main` or to a maintenance branch.
It holds `fingerprint.sh fingerprint` of the tree that ran,
a pull request's merge commit in its run,
and whether the UI tests, LAN, Fuzz, the Android app, macOS and Windows
passed for that code (`fp1:<hex> ui=… lan=… fuzz=… app=… mac=… win=…`);
LAN is `unneeded` where What to test answered `lan=false`, a pull request's
filter finding it not needed, and it did not pass,
and so is the Android app where it answered `app=false` (AP MobileApp, D17-A),
and so are macOS and Windows, where it answered `macos=false` or `windows=false`
(AP TestSpeed, D1-A, D2-A).
The Android app passed where both its jobs did, Android app and Android emulator,
the latter with all three of its legs (AP MobileApp, Block 18, D197-B),
the record having no room for a word of its own;
Backup targets, App core, the Debian package jobs and Race have none either (below).
GitHub takes 140 characters for a status's description,
and the record fills them at its longest:
the fingerprint's 68 and the six words' 72,
`ui=false lan=unneeded fuzz=false app=unneeded mac=unneeded win=unneeded`,
which is why macOS and Windows are `mac` and `win` there;
a longer record leaves a warning in the step, which fails nothing,
and a new word needs room made first.
What to test reads the status on the commit the run before tested:
for a pull request its head's first parent,
for a merge into `main` its second parent, the pull request's head.
Where it is green, written by `github-actions[bot]` and its fingerprint the commit's own,
it answers `tested=true`:
the jobs that passed for that code are skipped,
Fuzz, which a pull request never runs,
and the UI tests, LAN, the Android app,
macOS and Windows run where they had not passed,
but for the last four on a push where the record says `unneeded` (owner,
2026-11-15, AP SiteOnly, D78-C; AP TestSpeed, D1-A),
and Guidelines, All tests passed, Build and Release run as always;
the run's own Tested status then carries the record on.
So a branch's retirement after its green run tests nothing again,
nor does its merge into `main`, where `main` moved by documents alone meanwhile;
where `main` moved by code, the merge's fingerprint is new and everything runs.
A fork's pull request has a read-only token and writes no status,
and the step's failure fails nothing.
The same code is not the same environment: a Go patch or a runner image
can change in between, as between two runs of one commit,
and a flaky test that passed is not retried.
A job that failed and passed on a re-run counts as passed here too,
as in Code result's verdict, and leaves a record instead (owner,
2026-11-18, AP TestInfrastructure, D10-A; All tests passed, below).
Other paths stay out of the list because something tests them:
`docs/**`, `README.md` and `CONTRIBUTING.md` (below),
`GUIDELINES/shared` (Site renders with its `md_html.py`,
the rolling notes use its `changelog.sh`),
`.gitattributes` and `.gitignore` (line endings, what `make` counts as dirty),
and `tools/**`.
The Guidelines job runs `tools/identifiers`, `tools/doccheck`
and the command line page's test (section 4) itself,
since those checks read the project's documents too.

A change to the site's documents alone answers `site=true`, and `code=false`
with it (owner, 2026-11-13, AP SiteOnly):
Guidelines and Site run, every other job is skipped,
and a push to `main` makes no devel build but deploys the site,
through Deploy site, once All tests passed has succeeded.
Those documents are `docs/**`, `README.md` and `CONTRIBUTING.md`,
and, since 2026-11-13 (owner, D66-A and D67-A),
the site's own pages in `packaging/site/`, named one by one:
`site.py`, `doc.html.in`, `docs.js`, `site.css` and `privacy.html`,
declared as `[ci] site` in `GUIDELINES/config.ini`,
a key of the project's own that no shared tool reads.
The five pages are excluded from `project.shipped` too,
so a change to them alone owes no CHANGELOG bullet.
`build.sh` and `index.html` stay code, and shipped:
the Debian package job's apt test (`packaging/apt/test.sh`)
builds the site from them with the apt repository,
which no other test does before the deploy;
it copies `site.css` and `privacy.html` as they are, whatever they hold,
and never builds the docs.
A new file under `packaging/site/` is code until it is listed.
Only the Guidelines job and Site read them:
Guidelines with `tools/identifiers`, `tools/doccheck`,
`TestCommandReference` of `cmd/massimo`
and the guidelines' check of README's
generated parts against `docs/fragments/`,
Site by building the docs and checking every link.
One Go test reads one of them too,
`TestOpenAPICoversRoutes` the file `docs/api-v1-openapi.yaml`,
which is in the list all the same (D64-C):
a change to a route changes Go, and runs the test.
A change to the OpenAPI file alone that breaks it passes,
and fails the next run with code instead, which then fixes it.
What to test answers `site` where the code differs from the base,
the one `fingerprint.sh same` compared,
`git diff --quiet <base> HEAD` finds nothing outside the two lists,
and `fingerprint.sh shipped` finds no shipped path among the changes.
An unknown base fails `git diff` and counts as code,
and so does a list value that opens with `:`,
since the library puts `:!` in front of each (`ci_not_code`, below);
a blank value is left out, as `:!` alone would exclude every path.
Deploy site calls `site.yml` as release.yml's Site does for every other push,
in the same `pages` concurrency group.
A change to documents alone tests no code,
and its code is that of the commit before it:
tested there, but not always passed.
So that All tests passed does not stand for code that failed,
which the nightly build would take (owner, 2026-11-14, AP SiteOnly, D68-C),
the job Code result runs where What to test answers `code=false`,
and only there, among All tests passed's needs.
It runs nothing again, since a known result is known (D70-B):
`packaging/code-result.sh` walks `main`'s first parents from `HEAD^1`
while a commit holds the same code,
no path differing but those of `[ci] untested` and `[ci] site`,
and reads ci.yml's push runs on each, a tag's among them,
the jobs the latest attempt lists, so that a failed job re-run green counts
(a re-run lists every job of the run, the jobs it leaves alone copied).
An earlier attempt is read only for a failure of a name the latest one shares;
a name of an earlier attempt alone,
such as the raw name of a matrix job cancelled before it started,
is left out (AP LatestAttempt, D1-A).
A run's code jobs are all but What to test, Guidelines, Site, Code result,
All tests passed, Deploy site and the called Build and Release.
A run still going is waited for, up to an hour (D74-A).
No verdict comes from a cancelled run,
one in which Code result ran (a verdict carried),
and one that ran no code job:
a release commit's push runs nothing, and its tag's run on the same commit
holds the verdict.
A code job that failed, timed out or was cancelled is red, that run named;
otherwise the code passed.
Where no run on a commit gives a verdict and none carried one,
its record does, read where What to test reads it:
the Tested status on the commit, then on a merge's second parent,
the pull request's head;
green and opening with `HEAD`'s fingerprint, the code passed.
`main`'s group keeps one run going and one waiting,
so a push replaces the waiting run before it, which never starts;
the merge it would have tested had passed as its pull request (owner,
2026-11-15, D76-A, D77-A).
Otherwise the walk goes on.
Where the walk reaches a commit with other code, 100 commits
or the end of the history first, no run tested this code, which is red.
On a push, What to test asks that first (owner, 2026-11-15, D81-A):
`CODE_CHECK=1 packaging/code-result.sh` waits for nothing and answers whether a verdict,
of either colour, is known or a run is still going.
Where none is, as after a merge whose run was replaced while it waited and
whose pull request was tested on another base,
it answers `code=true`, and the run tests the code;
so on a push Code result's red is a run that failed.
A pull request is not asked: it adds no code, and its history is shallow.
Red fails Code result on a push, and so All tests passed,
which keeps the nightly build and Deploy site away,
until a change to the code passes or the failed run is re-run green;
on a pull request it is a warning and fails nothing,
since the pull request adds no code of its own (D73-A).
What to test writes its answers into the run's summary as a table (owner,
2026-11-15), each with what it means for the run, below the reasons it gave,
such as the documents alone since a commit or the record it found.
Only an answer of `false` skips a job:
a gate that fails leaves its answers empty, so every job runs,
and All tests passed fails on the gate's result.
The ruleset on `main` requires All tests passed and Guidelines alone,
since 2026-11-11 (owner, D54-A):
a matrix job skipped as a whole reports once, under its unexpanded name
(`govulncheck (${{ matrix.goos }})`),
so a required `govulncheck (linux)` waited forever on pull request #177;
All tests passed counts every job, a skipped one as passed,
and a new job needs only to be among its `needs`.
All tests passed says which job did not pass, and how (owner,
2026-11-14, D1-B, D2-A, D3-A),
since `needs` alone gives results without names
and a job no runner took reads as cancelled:
macOS LaunchDaemon on pull request #225, twice, with no step run.
Its first step reads the run's jobs through the API (`actions: read`),
by display name, matrix jobs expanded,
"cancelled before a runner took it" for a cancelled job with no runner and no step;
it lists them in the job's summary, those that did not pass first,
with an error annotation for each,
and falls back to the `needs`' ids where the API tells nothing.
It leaves out All tests passed itself and the jobs of the workflows the run calls,
Build, Release and Deploy site, which are not among its `needs`:
the API knows a job by its name, not by its id,
so the step names them, and a new job calling a workflow is added there
where it is not among the `needs`; Platforms' jobs are kept, as Platforms is.
On a pull request, a macOS or Windows job that no runner took counts as not run (owner,
2026-11-18, AP TestSpeed, D5-A):
GitHub's macOS runners are few,
and a job that waited for one ended cancelled with no runner and no step
on pull request #225 twice and again on 2026-11-17,
holding a pull request whose code it had nothing to say about.
A push to `main` counts it as not run too (owner, 2026-11-18, D16-A,
the owner's split):
of six runs on 2026-11-17 and 2026-11-18 whose macOS job no runner took,
four were pushes to `main`, where it failed All tests passed,
and so the devel and nightly builds, until the job was re-run.
GitHub gave up on each after about a quarter of an hour in the queue.
The two jobs run in a workflow of their own, platforms.yml (D15-B),
which ci.yml's job Platforms calls,
so the API names them "Platforms / Windows service" and "Platforms / macOS LaunchDaemon",
and the `needs` know only Platforms,
with the two jobs' results together. ci.yml gives those two names with their
caller's id (`UNRUN_JOBS`, in the workflow's `env`);
one of them that the API gives as "cancelled before a runner took it",
its conclusion `cancelled` with no runner and no step,
is named in the summary as "not run, as no runner took it",
with a warning and in the pull request's report where there is one,
and its caller's id is the step's output `unrun`,
where every job of `UNRUN_JOBS` with that id passed,
was skipped or was not taken either,
and the id's result among the `needs` is `abandoned`, `cancelled` or `failure`.
From the second attempt on, the job's runs in the earlier attempts count too:
where its last run that a runner took failed, it fails,
so that a re-run no runner took does not hide a failure,
and so does every such job where the earlier attempts could not be read.
`needs` said `abandoned` for every such job of ci.yml's own that was looked at,
in runs 44125840544, 44148743439, 44150911350, 44151208458 and 44335801523;
what GitHub gives a called workflow's caller for it is not known,
and a caller's result is that of its jobs together,
so the three are let through where the API shows nothing else in the call.
The verdict counts an abandoned,
cancelled or failed caller named there as passed,
on a pull request and a push to `main` alone;
the Tested record then says `mac=false` or `win=false`,
as the job did not pass (`packaging/tested-record.sh`,
from Platforms' outputs `macos` and `windows`, each true where its job passed).
On a pull request the push of the merged tree, reading the record, runs the job,
and a failure there shows on `main`,
where GitHub's failure email reaches whoever pushed;
on `main` the devel build goes on,
and the nightly build runs the job before it ships the code (D15-B, section 6).
A job cancelled once a runner had taken it fails on both,
and so does every such caller where the step did not run or read no jobs,
since only its output lets one through.
The pull request's next run with the same code runs the job again,
where its paths ask for it, as the record does not say it passed.
Code result takes such a job for no verdict on the code (`packaging/code-result.sh`,
from the same `UNRUN_JOBS`),
so that a change to documents after such a push is not red for it;
it reads every attempt's jobs,
and a failure in an earlier attempt that no runner's later run passed is red,
where the latest attempt lists that job's name.
A tag is not spared: its release needs both jobs,
and a job no runner took fails All tests passed there,
in its first attempt as before.
Retry (`retry.yml`, `packaging/ci-retry.sh`;
D16-A) follows a tag's run of ci.yml and a nightly run to their end (`workflow_run`),
as a run cannot re-run itself while it runs:
where every job of the run's first attempt passed or was skipped,
but for jobs of "Platforms / …" that no runner took and the verdict job,
All tests passed or nightly.yml's Platforms passed, which failed for them,
it waits 20 minutes and asks GitHub to re-run the run's failed jobs (`rerun-failed-jobs`,
`actions: write`, its only permission beside reading the script),
which runs them and every job after them, the release among them,
in a new attempt; it then waits for the jobs it re-ran to end,
and where one was again not taken, for the attempt to end,
and does it once more.
It acts on a run's first attempt alone and makes both re-runs from that one job,
so whatever GitHub does with the attempts it starts there are two re-runs at most;
after them, without a runner, it fails with an error, and so does the run:
the tag's release fails, or the night is skipped.
It leaves the run alone where anything else failed or was cancelled,
where the verdict did not fail (as in a run someone cancelled),
and where the run is at another attempt (someone ran it again);
a re-run that leaves out a job it was to take fails with an error naming it,
as GitHub's documentation names failed jobs alone and a job no runner took is cancelled.
The summary of a tag's All tests passed says Retry will run such a job again;
the re-run attempt's names it as passed only on a re-run (below).
It runs from `main`'s copy of the workflow, the script
and the library the script sources (below),
checks out no code of the run, holds no secret,
and passes the event's values through `env` alone.
A pull request can add a workflow of any name, or change one,
so neither the condition nor the script goes by a workflow's name:
both take a run of this repository whose head is this repository's too,
by its workflow's path and its event,
ci.yml's push of a tag, or nightly.yml's schedule or start by hand on `main`;
the script reads that from the run, which must be the event's branch and commit,
at the start and again before each re-run,
checks that the tag is a version tag (`vX.Y.Z`, `vX.Y.Z-<label>`)
at the run's commit and no branch's name,
and refuses any other run with an error,
as it does a run it cannot read after its wait, three tries apart.
Each wait for an attempt ends within an hour (`RETRY_DEADLINE`),
so that both waits and both attempts end within the job's three hours.
On a pull request it keeps one comment (`pull-requests: write`),
starting with `<!-- ci-report -->`:
written at the pull request's first failing run,
then edited by every run, a passing one included,
so a pull request that never fails gets none.
A push to `main` and a tag get the summary and annotations alone;
GitHub's failure email reaches whoever pushed.
A job that failed and passed on a re-run counts as passed, and is named (owner,
2026-11-18, AP TestInfrastructure, D10-A).
A re-run is an attempt of the same run (`github.run_attempt`);
from the second on,
the step reads the jobs of every attempt (`jobs?filter=all`),
and a job whose latest run passed and an earlier one did not
gets a line of the summary with the attempts it did not pass in and the one it passed in,
a warning annotation, and a table in the pull request's report.
An edit of that comment notifies no one, and the owner wants the author told,
so a job whose last run before this attempt did not pass,
which this attempt's re-run then made pass,
gets a comment of its own, starting with `<!-- ci-rerun -->`:
one at each re-run that made a job pass,
and none at a later attempt of a run that had passed already.
A job a re-run leaves alone is carried into the next attempt with its start,
by which a failure carried so counts once.
A push to `main` gets the summary and the warnings alone.
The step is `packaging/ci-report.sh`, its test `packaging/ci_scripts_test.go`
with the API's answers made up and a stand-in for `gh`;
the job checks out the script and the library it sources (below),
which takes `contents: read`,
and a checkout that fails leaves the report undone and fails nothing.
The step fails nothing (`continue-on-error`):
the verdict is the next step's, from `needs`,
and a read-only token, Dependabot's or a fork's,
leaves a warning instead of the comment, in the summary too.
A pipe into `grep` in a step reads to the end (`grep … >/dev/null`,
not `grep -q`):
under `pipefail` a `grep -q` that exits at its match kills a writer still writing,
which failed the macOS job with exit code 141 on 2026-11-10
(`massimo tls show | grep -q`).
Runs share a concurrency group per ref:
a new push to a pull request cancels the run it supersedes,
while a run of `main` is never cancelled,
so every commit of `main` keeps its result.

What CI's scripts share is in `packaging/ci-lib.sh` (owner, 2026-12-11,
AP CILibrary, D2-A), which a script sources from its own directory;
sourcing it sets no shell option and runs nothing.
A run's jobs are listed by its function `ci_run_jobs` alone,
which reads every page, 41 jobs each (`CI_JOBS_PER_PAGE`, D1-C).
GitHub answered the second page of 100 jobs of run 48332053039,
a tag's run with 252 jobs over 7 attempts,
with HTTP 502 after about 10 s, three times in three (2026-12-11),
so a retry would only have met the same page again;
every page of 41 was answered, the slowest in 8.3 s.
That looks like a time limit of GitHub's, which nothing documents,
so the margin is thin, and the number is changed in that one place.
A run's latest attempt alone can pass one page,
a push to `main` listing 43 jobs on 2026-12-11,
so a listing that reads the first page alone misses jobs.
A sparse checkout of a script that sources the library lists the library too:
without it the script fails at its first lines,
and where its step fails nothing, as the report's,
the run stays green with the work undone.
`packaging/ci_lib_test.go` fails a script or workflow that lists a run's jobs by itself,
and a sparse checkout that leaves the library out.
A rule that more than one script applies has one definition there too (D3-A),
so that no two of them can come to read it differently.
Whether no runner took a job is the jq definition `not_taken`,
one of those a script puts before its program (`CI_JQ_DEFS`),
for All tests passed's report, Retry and Code result.
How the last run of a job that a runner took ended is another, `last_ran`,
by which neither the report nor Code result
lets a re-run that no runner took hide a failure.
A commit's `Tested` status is read by `ci_tested_status`,
which takes it only where it is green and written by `github-actions[bot]`,
for What to test, Code result and the nightly build's What to ship.
ci.yml's runs that a push started on a commit are listed by `ci_push_runs`,
up to 100, for Code result and What to ship.
The paths that are not code are read by `ci_not_code`,
for What to test's site check and Code result's walk.

Every job that runs on a runner has a time limit (`timeout-minutes`;
AP TestInfrastructure, Block 9), since GitHub's own is six hours:
about three times its longest run among the 57 runs before 2026-11-18,
ten minutes at least, and above the Go tests' own `-timeout`,
so that Go's timeout fails a hung test with its goroutines in the log
before the job is cut off.
In minutes, the limit and the longest run: What to test, actionlint, UI types,
Guidelines, Site and All tests passed: 10, under 1; LAN against avahi 15, 4.8;
govulncheck 15, 3.5; Backup targets 15, its local runs under 1, the image built,
until it has runs of its own; App core 25, its two builds of the `.aar`,
until it has runs of its own; Fuzz 20, 4.5; the Debian packages 20, 5.6;
Windows service 20, 3.4; Vet and test 30, 7.6,
its `go test` with Go's ten minutes a package; macOS LaunchDaemon 30, 8.1;
Race 40, 9.6, and armv6 (ARM runner) 40,
10.3 under QEMU alone before AP SteadyTests' Block 23
and 8.2 where its machine makes it emulate (Block 27),
both above their `-timeout 30m`;
the UI test jobs a case's shard 20 and the screenshot set's 15,
estimated from a whole case's 12 to 14 before AP SteadyTests' Block 22 until
they have runs of their own, the 20 kept when the halves became thirds;
the UI soak's jobs 90, three times a case's 30,
for each test three times, until they have runs of their own;
the Android app keeps its 45, 7.0, and Code result its 70,
which waits up to an hour for a run still going;
the Android emulator's legs 45 each, the limit of the one job it was before
AP MobileApp's D197-B, the legs estimated to take about 8 to 9 minutes each,
until two weeks of their times (not measured yet)
show how far both may come down, the suite's step 32 of them (below).

The armhf package ships the armv6 binary, which `make cross-check` only builds:
`make test-armv6` runs every package's tests on it,
as `qemu-arm -cpu arm1176` (the Raspberry Pi 1's core) runs each test binary,
without binfmt and without a new action, Ubuntu's `qemu-user` from apt.
`-short` keeps the emulation to a few minutes:
`internal/server` takes the longest, about two minutes on a PC.
In CI it took 245 to 367 s in six runs, up to 61 % of Go's default ten minutes,
and in QEMU with four CPUs under load its tests added up to about 21,
so `make test-armv6` gives a package 30 (owner, 2026-11-17,
AP TestInfrastructure, D14-A).
The emulation's slowness brings out tests that rely on timing,
as it did the store's prune racing a test's fill;
such a test is fixed, not skipped under QEMU.

Under QEMU the job took 8 minutes, `make test-armv6` 445 s of them (2026-12-09),
so armv6 (ARM runner) runs on GitHub's 64-bit ARM runner, `ubuntu-24.04-arm`,
whose Neoverse N2 cores run 32-bit ARM programs as they are (owner, 2026-12-09,
AP SteadyTests, D103-A):
`make test-armv6 QEMU_ARM=` runs the same test binaries without QEMU,
every package's tests, its waits at CI's scale 1.
A trial on 2026-12-09 ran the same 44 packages, all passing,
in 104 s with the build against 445 under QEMU on a PC,
`internal/server` in 59 s against 397;
QEMU on the ARM runner took longer than on a PC, 515 s.
A newer core runs instructions the Pi 1's lacks,
which the compiler leaves out for `GOARM=6` but hand-written assembly or the
runtime's choice for the core could reach,
so `make test-armv6-qemu` then runs a few packages' tests,
11 to 17 s of them, under `qemu-arm -cpu arm1176`.
They are `internal/certs`, with TLS, ECDSA, X.509 and `math/big`,
whose assembly is Go's own;
`internal/testkit/storekit`, whose stores go through `modernc.org/sqlite`,
the largest body of code the binary holds;
and `internal/protocol/cube`, the Cube's lines;
each with the runtime's scheduler, atomics and garbage collector.
The job keeps its id `armv6`, which All tests passed needs,
and its Go cache, whose key carries the runner's CPU (section 3).

Not every machine behind that label runs 32-bit ARM programs:
on 2026-12-10 five runs got one on which every test binary failed with
`exec format error`,
with the image and the Go version of runs that passed,
and a job cannot choose its machine.
So the job tries the one it got (AP SteadyTests, D116-A):
`packaging/arm32-probe.sh` builds a program that does nothing for `GOARM=6` and runs it.
Where it runs, the job is as above.
Where the kernel refuses it with `exec format error`,
`make test-armv6` runs every package's tests under `qemu-arm -cpu arm1176`,
their waits four times as long,
and the short run, a part of them, is left out.
A run so, on a machine made to refuse them, took 8 minutes,
453 s of them the tests and 407 of those `internal/server`'s,
against the 2 minutes of a run on a machine that has them (2026-12-10).
The log and the run's summary say which of the two it was.
A build that fails, or a program that fails in another way, fails the job:
that says nothing about the machine,
and would else move every run to the slower way unnoticed.
The probe runs before `qemu-user` is installed,
since a `binfmt_misc` entry of an emulator would run the program for the machine.
Both ways build the same binaries, so they share the job's Go cache.
Emulating on every machine was not taken,
as it gives up the faster run where the machine has it,
nor running a failed job again by hand (the same decision).

Both ways run the tests with `GODEBUG=asyncpreemptoff=1`,
which the Makefile's `ARMV6_TEST` sets, not the workflow,
so that a `make test-armv6` on a real 32-bit machine runs as CI does.
On 2026-12-12 about five of 13 first attempts of the job died in
`internal/server` of `runtime: out of memory: cannot allocate 20971520-byte block`,
the 4 GB of a 32-bit process gone,
with two to four calls of the password hash, each 19 MiB, in flight.
The GC scans the frame of a goroutine that async preemption stopped conservatively,
and on a 32-bit heap a third of the random words of argon2's blocks look like pointers,
so the dead states are pinned and a GC marks nearly all of them live,
and the next goal, twice the live heap, passes 4 GB.
Without async preemption the runtime waits for a goroutine's next safe point instead,
which only slows a stop-the-world on a tight loop.
The live heap after a GC peaked at 678 to 2004 MB in 13 runs without the setting,
and at 653 to 763 MB in six with it, three on the runner and three under QEMU,
none of them dying.
The setting replaces a `GODEBUG` of the caller's for these two targets.
The owner took it on 2026-12-12 (AP SteadyTests, D137-A).

The web UI smoke test (`make ui-test`) and the screenshot set
(`make ui-screenshots`) run in the UI test jobs,
on the Chromium of Microsoft's Playwright image (section 3).
The slideshow (`tools/ui-test/slideshow.sh`) is built where the set is taken
and committed with it, not in CI,
which would need ImageMagick from apt.
The UI changes are still verified with the smoke test on the developer's
machine before a pull request (the contract's test gate),
and the set committed under `docs/screenshots/` is the one taken there:
the runner's fonts give other pixels,
so the artifact is for looking at,
and nothing compares it with the committed set.

The UI suite's 1504 runs (376 tests on 2026-11-19, each at 1100 and 390 px,
in English and German) run in four jobs, one per case (`UI_TEST_CASES`,
`tools/ui-test/README.md`; owner, 2026-11-18, AP TestSpeed, D7-A),
each in four pytest-xdist workers, one per CPU of the runner,
each worker against a server set of its own.
The four cases took 11 minutes of a 13-minute run in one job (AP UiMatrix),
and in two jobs the 1100 px one, its two cases and the screenshot set,
12.6 minutes on 2026-11-18, every run's longest job.
So each case has a job and a runner of its own,
and the screenshot set, about a minute after the 1100 px suite before,
a fifth job beside them, "UI test (screenshots)":
a run's UI tests take as long as its slowest case,
at the cost of three jobs more a run against GitHub's 20 at a time,
each paying for its container and its build.
A case then took 12 to 14 minutes, 11 of them its tests (2026-12-09),
so each case ran in two jobs, each with half of its tests,
"UI test (1100-en, 1/2)" and "UI test (1100-en, 2/2)" and so on,
at the cost of four jobs more (owner, 2026-12-09, AP SteadyTests, D102-A).
A half then took 11 to 17 minutes on the last pushes to `main`,
15 to 17 in 1100-en, 11 to 16 in the others;
over the last 72 runs that were no push,
a median of 12 to 15 minutes, the longest 19 minutes 56 seconds,
17 of 373 green jobs 18 minutes or more,
and three jobs, all of 1100-en's second half,
cut at the limit of 20 (2026-12-31).
So each case runs in three jobs,
each with a third of its tests (`UI_TEST_SHARD`,
`tools/ui-test/README.md`; owner, 2026-12-31),
"UI test (1100-en, 1/3)" to "UI test (390-de, 3/3)",
the limit staying 20,
at the cost of four jobs more.
The shards are the test files dealt out the longest first, by their lines,
each to the shard with the fewest lines so far,
so that a new file falls into one of them
and `-k` or the retry's `--last-failed` finds each test in its shard.
The parts guard's tests go to the shards one by one,
as `conftest.py`'s `SHARDED_BY_TEST` names them:
together they would hold one worker of a shard
longer than its other three take for the rest.
The number of shards is `SHARDS` in `conftest.py` alone;
`test_shards.py` collects the suite whole and as each shard,
fails where a test is in more than one shard or in none,
and holds the matrix of `ci.yml` (`shard: [ 1, 2, 3 ]`)
and its job names' "/3" to `SHARDS`.
A run that names the old `UI_TEST_HALF` stops, naming `UI_TEST_SHARD`.
The thirteen jobs keep the id `screenshots`,
which All tests passed needs as one: passed where all thirteen passed,
and the Tested record's `ui=` with it.
No required check names a UI test job one by one:
the rulesets require All tests passed and Guidelines alone,
as "The names apart", above, says.
The first pass records no Playwright trace,
whose DOM snapshots made every step slower,
and no video,
which took a quarter of a second of every test's set-up and tear-down,
13 % of a case (D8-A);
the failed tests run once more with both.
The parts guard runs in two of the four cases (`docs/ui-testing.md`, section 2),
and in the other two its tests are deselected at collection
rather than each loading a page to be skipped (D9-A),
so that the 1100-de and 390-en jobs report only the suite's real skips.
A pull request runs the jobs only when it changes `internal/server/ui/`,
`tools/ui-test/`, `tools/workdir/`, `tools/uibundle/`, `third_party/preact/`,
the server's own Go files (`internal/server/*.go`) but for its tests
(`internal/server/*_test.go`),
`docs/api-v1-openapi.yaml` or `.github/workflows/ci.yml`:
the paths the contract asks `make ui-test` for,
the suites' work-directory helper,
which the suite's `run.sh` sources (AP EmulatorRuns, D3-B),
the page's bundler and Preact,
the server the page talks to and the API it reads,
whose change showed on `main` alone before (AP TestInfrastructure, Block 9),
and the jobs' own definition; a server test is not in the binary under test,
and Vet and test and Race run it (D9-A; `TestCIUIGateLeavesOutServerTests`,
`packaging/ci_scripts_test.go`); the OpenAPI file counts beside code only,
since alone it is a site document (section 2, `site=true`).
The jobs then run all four cases,
so that a case it would have left out does not fail first on `main`.
The job What to test answers that from the pull request's merge commit,
whose first parent is the base branch.
The condition sits on the job, not on the workflow's trigger:
All tests passed, the check `main` requires,
counts a job skipped by its `if:` as passed,
while a workflow that a path filter never starts would leave it waiting.
Only an answer of `false` skips the jobs,
so a What to test job that fails runs them rather than letting the pull request
through untested.
A push to `main` runs the job whatever it changes,
so a change elsewhere that breaks the page shows on the merge commit's run.

The UI soak (`ui-soak.yml`; AP SteadyTests, Block 8) runs the suite
so that a flaky test shows on `main` overnight,
not in the pull request of a feature that happens to run beside it.
Its four jobs run the four cases as the UI test jobs do,
in the same image with the same pins (section 3),
but every test three times (`UI_TEST_REPEAT=3`),
each repeat a test of its own,
in the order of a seed (`UI_TEST_SHUFFLE`),
the run's id unless one is given by hand, the same in all four,
which the log's header and the summary name:
the files by a hash of the seed and their names,
each file's tests together by one of the seed and their ids,
and the workers handed the files in that order rather than the largest first
(`tools/ui-test/README.md`).
A test that leans on the one before it, on a file that ran before on its worker,
or on a window a loaded runner overruns,
then fails in some of its repeats.
Each job's summary lists the tests that failed in at least one repeat,
each with its case, how many of its runs failed,
each failed run's worker and what the retry did with it, on which worker,
and the first failure's message,
and the line that runs the case again in the same order (`tools/ui-test/soak_summary.py`,
from the first pass's JUnit report, `UI_TEST_JUNIT`, and the retry's beside it,
`ui-soak-junit.retry.xml`);
a test that fails on one worker alone met what an earlier file left on its server,
and a retry that passed may only have landed on another (AP SteadyTests,
Block 11); a job is red where a test failed once,
whatever its run once more with the trace did, whose screenshots, videos,
traces and the servers' logs it uploads as `ui-soak-results-<case>`,
kept two weeks.
It gates nothing (AP SteadyTests):
no other workflow waits for it, no check requires it,
the Tested record and All tests passed do not read it,
and Retry follows CI and Nightly alone;
it is read as a report, each test it names fixed at its cause.
It runs at 00:20 UTC, so that it ends before nightly.yml's 02:30;
a case's job took 7 to 11 minutes in ci.yml in November 2026,
so the soak's should take about 20 to 35.
A pull request that changes the soak's own files runs it too,
since GitHub starts a workflow by hand only once it is on the default branch;
its check is red where a test failed, and required by nothing.

The LAN job runs `make lan-test` (`tools/lan-test/README.md`):
five hosts in Docker on a bridge network of their own,
a fake Cube with a MAC of eQ-3's prefix,
a searcher, a second `serve` with no Cube that searches through its API,
a box running `serve` beside avahi-daemon, and a client with avahi of its own.
With no proxy on the LAN, the searcher must find the Cube,
lose it at the first search with the Cube's cable pulled (its link down),
and find it again with the cable back;
then, with the box up, list the Cube's serial from the Cube and from the proxy.
It is discovery's only test with each host at an address of its own,
on the real ports;
the Go tests ask a fake Cube on the loopback.
Then `serve` must share UDP 5353 with avahi,
`avahi-browse` resolve it on both hosts,
`massimo discover` list it and mark the proxy but not the Cube,
and its goodbye take it out of the client's avahi.
Last, a follower, a third `serve` with the Cube by its serial alone,
must follow the Cube to another address on the bridge,
searching at the loss with `-discover-interval 0`.
It is the announcement's only test against another implementation on Linux;
the macOS and Windows jobs add Apple's mDNSResponder and Windows' mDNS,
with a second `serve` on every address in a step of their own,
the macOS one as a launchd daemon (section 7).
A pull request runs the job only when it changes the announcement's paths (below),
`internal/proxy/`, `internal/cubelan/`, a file directly in `internal/server/`,
`cmd/massimo/discover.go`, `tools/lan-test/` or `.github/workflows/ci.yml`,
as the job What to test answers, and a push to `main` always,
as the UI test jobs do,
but for the merge of a pull request that found it not needed for the same code (section 2,
`lan=unneeded`; D78-C).
The announcement and discovery share their UDP ports through `internal/sharedport/`,
and the Go module pins `golang.org/x/net`,
whose multicast the announcement uses (owner, 2026-11-15, D79-A);
a change the list misses never runs the job,
since nothing runs it on `main` then.
The server's own files are among them because discovery's runs are decided there
(`discovery.go`, and `server.go` waking a search at a Cube's loss),
which the follower's step checks;
`internal/server/ui/` is not,
since the LAN test never reaches the web UI (owner, 2026-11-15, D1-A).

The filters of the UI test, LAN, Backup targets, App core, Android, macOS and Windows jobs
do not see a markdown document (owner, 2026-12-12, AP SteadyTests, D138-A):
What to test takes the `.md` paths out of the list they read,
so that `app/README.md` or `tools/ui-test/README.md`,
a file of a directory a filter takes whole,
starts no emulator and no UI run.
That list is `git diff --no-renames --name-only`,
so that a renamed file counts under both its names.
No document is an input of those jobs:
no `go:embed` pattern names one,
no job's script reads one (those that name a README do so in a message),
and the Go tests `platforms.yml` runs open none.
The Go tests that read documents run in Vet and test,
which no filter limits.
The web UI's directory is the one exception,
and keeps its documents in the list:
the app's bundle takes what that directory holds
but for the files `BundleUi` names (`app/android/app/build.gradle.kts`),
`vendor/README.md` among them, the only document there now.
This is no copy of `[ci] untested` and `[ci] site` in `GUIDELINES/config.ini`,
which say what is no code at all (`code=false`, above):
`app/README.md` is still code there, and its record is made.
The filters say which jobs a change to code needs.

A pull request runs the Debian package jobs and Race only where a changed file
reaches what they build or test (owner, 2026-12-12, AP SteadyTests, D138-A).
The job Debian and Race reach (`reach`) calls `packaging/ci-reach.sh`
on a pull request that tests code and whose code no Tested record holds,
and writes the script's two answers, `deb` and `race`, as outputs of its own,
with the script's reasons and a row for each in its summary,
in the words of What to test's table.
Race and the Debian package jobs read them (`needs.reach.outputs.race` and `.deb`)
beside the words of a manual run and the other conditions of every job.
A push, a tag and a manual run skip `reach`,
which leaves both outputs empty and both jobs running,
less the manual run's words;
so does a run that tests no code, or whose code a Tested record holds,
where both jobs are skipped anyway.
Only an answer of `false` skips a job:
a `reach` that failed or was skipped has none, and both jobs run.
A `reach` that failed is a failed job of the run,
which All tests passed names and does not take for a pass,
as it does a skipped one.
It is a job of its own so that its Go setup delays those two jobs alone,
and What to test and every other job not at all.
The script reads the packages the jobs run from the `Makefile`,
`PKG` for the Debian jobs and `RACEPKGS` for Race,
and `go list -deps -test` gives each its closure:
the packages and all they and their tests import,
the Debian jobs' for linux on amd64, arm64 and 32-bit ARM,
Race's on amd64 with `-race`, for the files the race detector adds.
A variable is read only where the `Makefile` assigns it exactly once,
as `VAR = value` or `VAR := value` at the start of a line, and includes nothing.
Anything else (a second assignment, `+=`, `?=`,
a target's or an exported one, an `include`) fails safe,
and both answers are true:
Race would test packages the closure does not hold.
A changed file reaches a job where it lies below the directory of one of those packages,
whatever it is (testdata and what `go:embed` takes among them,
and a package nested below one that the closure lacks;
Race but for the web UI's files that are no Go files, below),
where it is one of the job's other inputs:
`go.mod`, `go.sum`, `go.work`, `go.work.sum`,
a `vendor/` at the root, the `Makefile`,
`.gitattributes`, `.github/workflows/ci.yml`, `.github/actions/`,
`internal/server/ui/`, `tools/uibundle/`, `third_party/` and `packaging/`
(`.gitignore` is none: it says what git adds and shows,
not what a checkout holds or a job builds,
and `git describe --dirty`, which is in the Debian package's version,
reads tracked files only);
or where a Go file of the closure names it outside its comment lines:
by its path or, if it is no markdown document,
by a directory of it with two path components or more, named as a whole.
A file at the root has no directory in its path,
and is named only by a path that climbs to it, `"../../README.md"`:
the bare word `README.md` or `LICENSE`, a name in a comparison or a message,
the end of `packaging/README.md` or `preact/LICENSE`
and a directory joined to it (`dir + "/README.md"`) name no file of the root.
A test that joins the root and a bare name is missed by that,
the rare read for the many words.
A directory is no name for the documents in it:
the test of `internal/server` that walks `../../docs` runs in Vet and test and armv6 too,
which stay unfiltered,
and Race adds the race detector to it, which no document changes.
The Go files of `packaging/` are not read for names:
the directory is an input as a whole,
and its tests, which only Vet and test runs, name the paths of CI as data.
A tool no closure package imports, a document no Go file of the closure names,
another workflow and the Android app's files reach neither job.
Race alone differs (owner, 2026-12-13, AP SteadyTests, D139-A):
a changed file below `internal/server/ui/` that is no `.go` file is no reason for Race.
It is taken out of the list before any rule above is asked of it,
so it is no file below a package's directory,
no input and no file a Go file names.
The directory holds the web UI and no Go package:
the parts' sources (`.ts`, `.tsx`), which `make ui` bundles for the server,
what the browser runs (`.js`, `.css`, `.html`),
what the server embeds (`.json`, `.txt`, images, `.webmanifest`),
and notes only a test reads (a README, licences, the brand's marker).
Every non-Go file there is data:
what the Go build embeds, what the browser runs,
or what `make ui` bundles into the first.
None is a Go build input of another kind:
no `go:generate` names one,
`internal/server/ui.go` holds the directory's one `go:embed`,
and no test of Race's closure is built for `-race` alone.
Race adds only the race detector to the Go tests,
which watches Go code and its goroutines,
and no script, style, page or text changes what a race there would find.
Vet and test run the same Go tests without `-race` and stay unfiltered,
so a UI file that breaks a Go test
(`internal/server`'s tests read and check the UI's files) is still caught there.
A `.go` file below the directory, should one be added, is Go code
and reaches Race as any does,
and so does a list with a UI file and a Go file, through the Go file.
The Debian package jobs keep counting every file of the directory,
since their package embeds the web UI.
`third_party/` and `tools/uibundle/` are left as they are,
and reach both jobs:
vendored scripts lie in `third_party/` beside Go packages of both closures
(`bytemare-ksf`, `rsc-qr`) and files that Go tests read
(`internal/server` the Preact and word-list ones,
`internal/password` the pwned-passwords note),
and the bundler is a module of its own that no closure package imports,
which `make ui` runs before the Go jobs.
Vet and test, armv6, govulncheck, actionlint, UI types, Guidelines and Site
are not limited this way, nor are the UI jobs beyond their own filter.
The script fails safe, as a job that only an answer of `false` skips:
a Go that is missing or fails, a Makefile it cannot read,
an error of `go list` but a `go:embed` pattern that matches no file
(git holds no bundle of the web UI: `make ui` writes it),
an empty closure, a list that is empty or holds a path it was not made for,
or a half, the closures or the decision, that takes more than five minutes:
the answer is true for both, with the reason in the job's summary.
The step does the same for a script that fails,
and for any answer but `deb=false` and `race=false`,
and the setup of Go may fail without failing the job:
the script answers true where it finds no Go.
`packaging/ci_reach_test.go` asks the script of the project's own tree,
which needs the Go module cache (CI's is warm for it),
and of a small module of its own.
The job sets up Go for it, `actions/setup-go` pinned as the other jobs pin it
and its own cache off.
Setup-go and the modules `go list` downloads on a cold cache run in `reach` alone:
the Debian package jobs and Race start about 25 to 30 seconds later,
on a pull request that tests code and whose code no Tested record holds,
and nothing else waits.

The Tested record has no word for the two jobs, as for Backup targets:
the status description is full at 140 characters (above).
Where a pull request's reach rule kept them out,
they count as passed with the rest of its run,
and a push whose record holds that code skips them as it skips Vet and test.
That is sound by induction over `main`'s push runs:
the base's jobs passed there (a push runs every job,
or skips the ones its Tested record holds),
and a change that reaches neither job leaves what they build and test as it was,
so they pass with it.
Race and a web UI file that is no Go file are the one exception:
the file changes what some of Race's tests read,
and not the Go code and goroutines the race detector watches,
and Vet and test run those tests on it (above).
It does not rest on the fingerprint:
an equal fingerprint is equal code and not an equal base,
since `main` may have moved by documents no test reads in between.
Where `main` moved by code in between, the merge's fingerprint is new,
and a push runs every job, the reach rule asked of a pull request alone.
What the rule does not find, the residue:
a job already red on the base,
which a pull request that cannot reach it does not run again.
The next pull request that reaches it finds it,
and so does a push of untested code or a tag;
neither job is in the nightly build.
For Race the induction step rests on one premise more than "nothing it tests changed":
that a web UI file cannot change what the race detector finds.
Were one ever to cause a failure that only Race shows,
no push to `main` would show it either,
since the Tested record says passed for that code,
and it would turn up at the next pull request that reaches Race,
which would be blamed for it.
Pull requests that change the UI and nothing else Race reaches are most of them
(21 of the 38 replayed),
so that window is longer than it was.

The Backup targets job runs `make target-test` (`tools/target-test/README.md`;
AP ServerBackup, Block 8):
Samba, its image built from Debian's packages,
with one share that requires signing and encryption,
and MinIO, each on a port of the runner's loopback that Docker picks;
then the live tests of `internal/serverbackup` with their variables set,
`TestSMBLive` and the S3 target's `TestS3Live`.
Go has no SMB server to test against, and an S3 fake proves only our reading
of the protocol;
the Go tests test the targets' logic against fakes,
and this job puts the bytes on servers others use.
A live test skips without its variables, as `go test ./...` runs it,
and here, where each is set, a skip fails the run.
A pull request runs the job only when it changes `internal/serverbackup/`,
`tools/target-test/`, `go.mod` or `go.sum`, which pin the SMB client,
or `.github/workflows/ci.yml`, as the job What to test answers (`target`).
The Tested record has no room for a word of its own (above),
so the job runs where Vet and test does:
on a push of code that had not passed before, and on a tag,
and not where `tested=true`.

The Windows service and macOS LaunchDaemon jobs are gated the same way (owner,
2026-11-18, AP TestSpeed, D1-A, D2-A, D3-A),
since the macOS job was often cancelled for want of a runner,
and both ran for any code that had not passed yet.
A pull request runs each only where it changes the announcement's paths or the job's own;
a push to `main` and a tag always,
but for the merge of a pull request that found the job not needed for the same code
(`mac=unneeded`, `win=unneeded`).
The announcement's paths are one list in What to test (D3-A),
which the LAN, macOS and Windows gates all read,
as each job tests the announcement beside another implementation,
avahi, Apple's mDNSResponder and Windows' mDNS:
`internal/announce/`, `internal/sharedport/`, `internal/serve/`,
which sets the announcement up, `cmd/massimo/serve.go`, its flags,
`go.mod` and `go.sum`, for `golang.org/x/net`.
The macOS job's own paths are those of its steps:
`internal/install/`, `internal/update/`, `internal/safefile/`,
`internal/cause/`, the kit's own files, `internal/testkit/*.go`
(not its `cubewatch/` and `storekit/`, which the job does not test),
the server's update route (`internal/server/update_api*.go`),
which the web UI's update goes through,
the command line's install, update, service, restart and reboot files
(`cmd/massimo/{install,update,service,restart,reboot}*.go`),
`serve_brew*.go`, `serve_packaged*.go`,
every Go file under `cmd/` and `internal/` named `_darwin` or `_other`,
the LaunchDaemons' plists and `template-test.sh` (`packaging/launchd/`),
the Homebrew formula (`packaging/homebrew/`),
`packaging/embed.go` and the settings template `packaging/env.template`,
which install writes,
`.github/workflows/ci.yml` and the jobs' own `.github/workflows/platforms.yml`,
and what sets the job up on its runner,
the UI bundle's action (`.github/actions/`) and its bundler (`tools/uibundle/`).
The Windows job's own paths are the same but for the darwin ones,
`_windows` in place of `_darwin`,
and add discovery, which its unit tests run:
`internal/cubelan/`,
the server's discovery, runtime and update files its `-run` covers
(`internal/server/{discovery,hostnets,runtimes,update_api,update_history}*.go`:
`runtimes.go` opens the shared discovery socket the proxy's responder answers on),
`internal/proxy/proxy.go`, the responder,
which binds a socket to each proxy's address beside that wildcard one,
as Windows binds otherwise than Linux (section 3),
and `cmd/massimo/discover.go`, which its mDNS step asks;
the rest of `internal/proxy/` is not, as the job runs none of its tests.
It adds the start's guard too, `cmd/massimo/startchecks*.go`
and `cmd/massimo/serve_stop_test.go`, which builds the `massimo.exe` it runs,
the other tests that run it there, the notes' and the reload's
(`cmd/massimo/{notes,reload}*.go`),
and the settings file's parser, `internal/env/`,
which Windows reads otherwise (section 3; AP StartConfiguration, D22-A, D23-A);
`TestCIGatesHoldTheWindowsTests` (`packaging/ci_scripts_test.go`) checks them,
and `internal/cause/` with them.
The kit's own files (`internal/testkit/*.go`) are both jobs' paths:
`TestCIGatesHoldTheKit` checks that a change to `refused_unix.go`
runs the macOS job and not the Windows one,
a change to `refused_windows.go` the reverse,
and the files the two share both.
Windows has no packaging of its own beyond `massimo install`.
A Go file named for another system (`_windows`, `_linux`, `_darwin`, `_unix`)
is not built on the platform and does not count for its job;
`_unix` is no file name Go knows,
and holds by the build tag each such file carries.
`TestCIGatesHoldPlatformFiles` (`packaging/ci_scripts_test.go`) runs the two gates
over every Go file under `cmd/` and `internal/` and asks `go/build`:
a file built for darwin or windows and not for linux must pass its job's gate,
since no Linux test builds it,
and a file a gate leaves out by its name must not be built for that platform.
`_other` files are let through on both, as most are built on one of the two,
`internal/cubelan/fakecube/listen_other.go` on both,
which `massimo dev fakecube` runs there.
The platforms' compile errors are caught on every pull request by Vet and test's
`GOOS=darwin` and `GOOS=windows` vet;
the lists are of the paths that hold the platforms' behaviour,
since `cmd/massimo` imports nearly everything,
and a gate on Go dependencies would run the jobs almost always.
A change the lists miss runs neither job until a later run takes it whole:
a push to `main` without such a record, or a tag.
A tag's run reads no record (it has no run before it) and filters no path,
so it runs both jobs, as every job, before any release on a channel.
The nightly build takes the newest commit of `main` whose run had All tests
passed succeed,
so the commit it ships had the two jobs run where its change asked for them,
and where its pull request found them not needed, at the last change that did,
or no runner took one, which its record says;
nightly.yml then runs that job first, on `main`'s head,
and skips the night where the commit is older (section 6, D15-B).

The App core job (AP MobileApp, Block 1) builds the core, `app/core/`,
the server as a library for the apps,
which `make app-core-android` binds with gomobile into `app/android/core/core.aar`
(`-androidapi 26`, the four ABIs, linked with 16 KB pages,
which lint's `Aligned16KB` asks of the add-on that carries it),
with the image's JDK 17 and its NDK (`ANDROID_NDK_HOME`),
once in the checkout and once in a `git archive` of the whole tree at another path
(whose `make ui` makes the bundle there),
and compares the two `.aar` files byte for byte
and lists the class archive and the four `libgojni.so` in it;
on a difference both are the artifact `app-core-repro`.
Once they are the same, the checkout's is the artifact `app-core`,
kept three days (the run's own: a re-run of its failed jobs a day or two later
still finds it), which the jobs Android app and Android emulator take
(AP MobileApp, Block 7, below).
It has no Gradle, no emulator and no cache, and a time limit of 25 minutes.
The NDK is the runner image's and changes with the image,
so the job prints its path and revision in its summary,
beside the `.aar`'s SHA-256 and size:
a build elsewhere with another NDK is not expected to match.
The target builds with `-trimpath`, `-buildid=` and `-buildvcs=false`
and with the Go build information left out (`-X=runtime.modinfo=`),
which gomobile fills with the absolute paths of the tree
that its generated module replaces the module and `third_party/` by,
so that without it the `.so` files differ between two paths;
the core's credits take the modules' versions from a `-X` of their own,
which holds no path (`docs/app.md`, "The core").
The iOS XCFramework (`make app-core-ios`) is built on a Mac and not in CI,
and is not byte-for-byte reproducible yet (Block 9).
A pull request runs the job only where What to test answers `core`:
it changes `app/core/`, the Makefile, `go.mod`, `go.sum` or `ci.yml`,
or what the core is built from that is not `app/`:
the non-test files of the packages `go list -deps ./app/core` names
under `internal/` and `third_party/` (`internal/serve/` and what it imports,
`internal/server/` among them, but not its page `internal/server/ui/`,
which the core embeds and no change of makes the `.aar` differ between two paths),
their embedded files (the store's migrations, `packaging/`'s service files),
and `third_party/bytemare-ksf/` and `third_party/rsc-qr/`,
which `go.mod` replaces.
`TestCICoreGateHoldsTheCoreSources` runs `go list` for android, ios and linux
and holds every such file in the gate,
so a package the server comes to import cannot drift out of it;
a pull request that changes only the tests of those packages,
or a command in `cmd/`, does not run the job.
The Tested record has no room for a word of its own (above),
so the job runs where Vet and test does,
as Backup targets does:
on a push of code that had not passed before, and on a tag,
and not where `tested=true`.
It also runs wherever Android app and Android emulator do,
which take its `.aar`: the job's condition is its own gate
(`core`, not for code that passed before)
or theirs (`app`, not `app_done`),
whatever `core` and `tested` say there,
so that no run of those jobs lacks the file and none is skipped for it
(`TestCIAppCoreRunsWhereTheAndroidJobsDo` runs the three conditions over every
combination of What to test's answers, and `TestCIAppCoreOnAManualRun` over a
manual run's words).
It is a job of its own, not a step of the Android app job (owner, 2026-12-21):
a change to the core's sources needs neither Gradle's build nor an emulator:
App core shows that the Go compiles and binds for Android.
`app/core/`, the API that the add-on's Kotlin calls, is the exception,
since App core cannot see whether that Kotlin still compiles
against what is bound:
a change of it runs Android app too, whose filter holds `app/` (below).
The release of the add-on binds arm64 alone
(`APP_CORE_ANDROID_TARGETS=android/arm64` in `build.yml`, D204-J);
CI keeps the four ABIs, of which the emulator's x86_64 one runs.
That the two Android jobs wait for it costs them its time before they start:
2 min 42 s on 2026-12-21 (run 50838677971), 2 min 27 s of it the two builds,
where Android app took 10 min 32 s and the three legs 8 to 11 min.
The comparison at a second path is what it spends most on,
and the jobs wait for it as they do for the first build;
a job of its own for the comparison, beside them, would take them to about 1 min 15 s,
the job's setup and one build (an estimate; open, AP MobileApp, Block 7).

The Android app job (AP MobileApp,
Block 4) builds `app/android` with the image's JDK 17 and Android SDK (platform 37.0,
build-tools 36.0.0), Gradle through the committed wrapper,
its downloads from the job's cache (section 3).
It checks `app/version.json` against its tag (`packaging/app-version.sh check`),
sets up Go for Gradle (below),
runs `:app:assembleFossDebug :app:testFossDebugUnitTest :app:lintFossDebug`
and `:app:lintNightlyDebug`,
and the same tasks of `:server`, the add-on,
then builds the release APKs of both in the checkout and in a copy at another path
and compares each two byte for byte,
as F-Droid compares its build of a tag with ours;
the copy is a `git archive` of `app/`, `internal/server/ui/`,
`tools/uibundle/` and `third_party/preact/`,
which holds no bundle, so Gradle's bundler runs there too,
and the comparison holds the bundle the same at both paths;
on a difference the APKs are the artifact `app-repro`,
`<name>-here.apk` and `<name>-elsewhere.apk`.
It fails too where the app's release APK does not list `assets/ui/connect-parts.js`.
Go is for the bundle the app carries, `connect-parts.js`,
which git does not keep:
Gradle's task `makeUi` runs the bundler, `make ui`'s command,
before `BundleUi` copies the files, at every build,
so that no build carries a bundle older than its sources (AP Dropdowns,
Block 6).
No step of the job builds it before Gradle,
and `makeUi` stops the build with a message that names Go
and the version in `tools/uibundle/go.mod` where Go is missing or older.
The action `.github/actions/ui-bundle` stays in the emulator job,
which builds the servers too.
Last it builds the AAB, the nightly APK and the add-on's nightly APK
and signs those, the release APK and the add-on's release APK
with a key made for the run (`packaging/app-sign.sh`),
which must match its certificate and must be refused against another one,
so that the release's signing path is proven before a tag needs it.
A pull request runs it only when it changes `app/`,
a file of `internal/server/ui/` the app bundles (all but `index.html`,
`partials/`, `src/`, `parts.js` and `vendor/`,
which `BundleUi` in `app/android/app/build.gradle.kts` leaves out),
what the app's bundle is made from (its entry point `src/connect.tsx`,
the shared parts in `src/shared/`, the bundler in `tools/uibundle/`
and Preact in `third_party/preact/`),
the action that builds the bundle in the emulator job,
`.github/actions/ui-bundle/`, `packaging/app-*.sh`,
the emulator suite's `tools/app-emulator/`,
the suites' work-directory helper `tools/workdir/`, which its `run.sh` sources,
`ci.yml`, `build.yml` or `release.yml`; a push to `main` always,
but for the merge of a pull request that found it not needed (`app=unneeded`),
as LAN (owner, 2026-11-17, D17-A).
The server on the phone is the add-on, Massimo Server
(`:server`, AP MobileApp v2.0, Block 7, D204-J), which carries the core;
the app, the client, carries none.
The job does not bind the core, the job App core (above) does:
the job waits for it (`needs`),
runs only where it has passed (`needs.appcore.result == 'success'`),
and takes its artifact `app-core` into `app/android/core/` before Gradle.
It runs `:server:assembleFossDebug :server:testFossDebugUnitTest :server:lintFossDebug`
and `:server:lintNightlyDebug`,
whose lint reads the `.aar`'s libraries (`Aligned16KB`).
`packaging/app-libs.sh` holds the APKs to the split:
`core` fails an add-on whose APK lacks `libgojni.so` of an ABI named
or holds a native library of another,
and `none` fails an app whose APK or AAB holds `libgojni.so`.
CI's add-on has the four ABIs of the `.aar`.
The release APKs of both are built at the two paths from the same `.aar`
(the copy of the tree at the other path is a `git archive`, which holds none:
the step copies it in),
so that the add-on's, which holds the library, is reproducible too;
one Gradle call at each path builds both,
so that the add-on adds its own tasks and not a second run of Gradle.
The filter holds `app/` and so `app/core/`,
the core's own API, which the add-on's Kotlin calls
and App core cannot check;
the server's packages that the core is built from
are the filter of App core alone:
a change to them runs that job and not this one nor the legs,
since the Kotlin that calls the core is the same,
and the server's own tests check what it does
(`TestCIAndroidAppForTheBoundAPI`).
`build.yml` binds the core for arm64 alone
and holds the release's add-on to it (section 6).

The Android emulator job (AP MobileApp, Block 18, D71-A) runs
`make app-emulator-test` (`tools/app-emulator/README.md`) in three parallel legs,
"Android emulator (1/3)" to "(3/3)" (D197-B):
each on a runner of its own with its own emulator, building and enrolling
the finger as one run does, then running the test classes it names in
`tools/app-emulator/legs.txt` (`legs.sh`, as `APP_EMU_CLASS`);
`TestLegsHoldEveryClass` holds every class in exactly one,
and a new test class is placed there in the same change.
The legs keep the job's id `emulator`,
so that All tests passed reads one result,
passed where all three did, skipped where the job is,
and the Tested record's `app=` counts it as before.
Each leg is the job described next:
the app's instrumented tests on an emulator,
with the add-on "Massimo Server" installed beside the app,
against two servers on the runner built from the tree with the fake Cube,
reached at `127.0.0.1` through `adb reverse`, as the phone rig reaches one,
the fingerprint simulated through the emulator's console.
GitHub's Linux runners have KVM,
and a udev rule gives the runner's user `/dev/kvm`,
which the emulator needs for an x86_64 image.
The emulator and its system image are pinned in `tools/app-emulator/pins.sh`,
Android 14's AOSP image, without Google Play services (AP MobileApp, D122-A):
`tools/app-emulator/sdk.sh fetch` fetches the two archives into a directory
of the run's (`APP_EMU_SDK`), held to the size and the SHA-1 Google's SDK
repository gives, as sdkmanager checks them,
since sdkmanager installs the newest revision alone;
the runner image's SDK, its licences accepted, stays as it is.
Gradle's downloads come from a cache of the job's own (section 3).
The emulator boots without a window, audio or snapshots,
its data wiped, within `APP_EMU_BOOT_TIMEOUT` of the builds' end (420 s here).
An emulator in CI is known to stall at its boot or at a prompt,
so the suite's step has a time limit of its own, 32 minutes inside the job's 45:
GitHub counts a step's limit as a failure and a job's as a cancellation.
The step runs `make app-emulator-test`'s two steps,
`make ui` and `tools/app-emulator/run.sh`,
the script in the shell's place (`exec`),
since the runner signals the step's shell alone at its limit:
`run.sh` gets the signal, stops Gradle and takes the screens and Gradle's
report home before it stops the emulator,
within the seconds the runner gives before it kills what is left.
Gradle passes a run whose tests were skipped, an `assume` among them,
or that ran fewer than declared,
so `run.sh` counts what each of its two Gradle runs ran from the JUnit results
against the tests the sources declare (`tools/app-emulator/tally/`),
and in CI (`CI=true`) fails where one was skipped or not run.
`run.sh` logs how long each of its parts took (AP SteadyTests, D151-F):
the Go build, the servers' start, Gradle's build, the build phase,
the wait for the boot past the builds' end and the enrollment,
and writes them as a table into the step's summary.
Its results are the artifact `app-emulator-results-<leg>`,
`app-emulator-results-1` to `-3`, one a leg:
on a failure or a cancellation,
and on a pass too, kept seven days,
so that a passing run's count and logs can be read;
a case that is flaky is fixed or taken out, not retried in a loop.
The add-on a leg installs carries the core (AP MobileApp, Block 7):
the leg takes the artifact `app-core` of App core (its `needs`) into `app/android/core/`
before `run.sh`, whose Gradle build of the add-on finds the `.aar` there,
as Android app's does.
`run.sh` builds the app, its test APK and the add-on,
signs the add-on a second time with a key made for the run, not the app's
(the test that the app never binds such an add-on),
with `keytool` of the JDK and `apksigner` of the runner image's `build-tools`,
and installs the add-on beside the app before the suite;
the tests are given both APKs.
It is the `.aar` the release is to carry, the four ABIs,
of which the emulator's x86_64 one runs,
and not a second one for `android/amd64` alone (`APP_CORE_ANDROID_TARGETS`, the Makefile):
that bind is 15.6 s against 24 s warm on a developer's machine, 11 MB against 44,
and would be one more bind in App core, which every Android job waits for,
to save the legs the packaging and the install of three more libraries:
Gradle's debug build took 16 to 25 s on a developer's machine
with four ABIs, with one and with no core alike, no difference beyond that spread,
and the APK is 118 MB with four, 5.9 MB without the core, so about 35 MB with one
(measured while the app carried the core; the add-on carries it now).
The leg's build runs beside the emulator's boot, which it had not outlasted
(the wait for the boot past the builds' end took 0 s on 2026-12-21, run 50838677971).
The install of the larger APK has not been measured:
the first runs with the core are what say it.
It runs where Android app runs, What to test's `app` and `app_done`,
the suite's own `tools/app-emulator/` among the paths,
and `tools/workdir/`, the work-directory helper it shares with the UI suite.
Its servers are built from the tree and the suite drives their page,
but a change to the server alone does not run it on a pull request,
the page's `index.html`, `partials/` and the regions under `src/` among it,
which the app does not bundle:
the push to `main` does, and a change to the page that breaks the suite
turns `main` red there.
Adding them to `app` would run both Android jobs at every pull request of the page,
the emulator's estimated 8 to 9 minutes a leg beside the UI tests',
as `app` is one answer for both jobs.
All tests passed needs it, and the Tested record's `app=` is `true` only where
both jobs passed:
the record fills GitHub's 140 characters at its longest,
and a word of its own would need room made first (above).
What the phone check keeps is what an emulator cannot show:
a real fingerprint sensor, the phone maker's autofill, the look.

The actionlint job runs `make actionlint`,
the tool pinned by the `tool` line of `tools/actionlint/go.mod`,
a module of its own (section 8, `tools/actionlint/README.md`),
which `go tool -modfile=…` builds into setup-go's cache,
keyed by that module's `go.sum`.
actionlint checks the workflows' syntax, expressions and job graph,
and hands each `run:` script to the shellcheck it finds on the `PATH`,
the one of GitHub's Ubuntu image;
without one it checks the scripts by nothing,
so a machine without shellcheck passes what CI fails.
A finding that is wrong about the code carries
`# shellcheck disable=SC<n>` with its reason on the line above
(`GUIDELINES/shared/lang/shell/LINTING.md`).
The job runs where Vet and test runs and is among All tests passed's needs,
so the required check covers it (owner, 2026-11-12, AP ActionLint, D61-A).

Hardware is never touched by CI;
the Windows and macOS jobs run against the fake Cube.

## 3. The Commands Are the Project's Commands

CI runs the commands of the contract's facts table (`GUIDELINES/project/_CONTRACT.md`):
`gofmt -l .`, `go vet ./...` for linux, windows and darwin,
`go test ./...`, `make cross-check`, `make actionlint` and `make ui-check`.
`go test` includes `tools/identifiers`,
which fails on a serial, a MAC or a radio address in the tree that is not a
placeholder (the contract, "Secrets and identities").
Where CI differs, and why:

- Every wait of the tests runs at scale 1 (AP SteadyTests, Blocks 28 and 33):
  `ci.yml` sets `MASSIMO_TEST_SCALE` and `UI_TEST_SCALE` to `'1'` in its workflow's `env`,
  for every job, and `ui-soak.yml` sets `UI_TEST_SCALE`.
  Where neither is set, the Go kit and the UI suite's `run.sh` take the host's
  load per core, the rule for a local run beside other runs (`docs/testing.md`,
  "The scale"), and a runner's own load is no reason to wait longer:
  a test that needs more there is one to fix.
  Before, the job Vet and test's `go test ./...` set none and took the load.
  `make race` (2) and `make test-armv6` under QEMU (4) set theirs in the Makefile,
  in their recipes' commands, which the workflow's value does not change;
  the UI retry runs at four times the scale, 4.
  The Platforms jobs on Windows and macOS set none:
  the kit reads the load on Linux alone, so theirs is 1 as well.
- Every job that compiles or tests Go, `build.yml`'s too,
  first runs one shared step, `.github/actions/ui-bundle`,
  right after `actions/setup-go`:
  the web UI's parts, `internal/server/ui/parts.js`,
  which the server embeds and git does not keep (AP UiParts, D172-A),
  so that without it the `go:embed` line of `internal/server/ui.go` stops the build.
  It runs `make ui`'s command written out, `go -C tools/uibundle run .`,
  because the UI test's image has no `make`,
  and the same on the Linux, Windows and macOS runners, under bash.
  The jobs that build the app, Android app and `build.yml`'s,
  run no such step: they set up Go, and Gradle's task `makeUi`
  runs the same command for the connect page's bundle (AP Dropdowns,
  Block 6).
  The make targets a job runs after it build the bundle again,
  which leaves it as it is.
  The macOS job's Homebrew formula is built from `git archive`,
  which holds no bundle: the formula builds it itself (docs/install/macos.md,
  "Homebrew").
- UI types runs `make ui-check`, the type check and then the hooks lint,
  with the runner's Node.js and npm; no action installs them.
  TypeScript and Biome go into the job's checkout's `GUIDELINES/temp/ui-check/`,
  as every checkout keeps its own (`tools/ui-check/README.md`),
  so they are installed at every run, as before.
- `make race` is the contract's recommended `-race`,
  in a Race job of its own beside Vet and test,
  so that neither waits for the other: about 7 minutes in CI,
  up to 9.6 in November 2026, before Block 4 of AP TestSpeed,
  the server's and the store's packages taking the longest.
  It runs with `-count=1`, so that a pass in the cache is not taken for one,
  and `-timeout 30m`: under load `internal/server` took up to 988 s,
  past Go's default ten minutes (owner, 2026-11-17,
  AP TestInfrastructure, D14-A).
  Since 2026-11-18 it covers `internal/engine` (the command queue),
  `internal/cubeio` and `internal/certs` too, whose goroutines meet as well;
  five runs of their tests under `-race` found no race, in 13 s.
  It covers `app/core` as well (AP MobileApp, Block 1),
  the server as a library with its lock, its queue of callbacks
  and the goroutine the server runs on.
  It builds the packages under `modernc.org` with `-d=checkptr=0` (`RACEGCFLAGS`,
  AP TestSpeed, D6-A):
  `-race` turns `checkptr` on, and in SQLite, C translated to Go,
  checking its pointer steps was half the time of opening a fresh store,
  as many of the server's tests and most of the store's do;
  the race detector stays on in every package,
  and `checkptr` in the module's own and in every other dependency,
  as `docs/testing.md` says ("The race detector").
  A `-gcflags` in `TESTFLAGS` whose pattern takes those packages in,
  such as `all=`, replaces it there,
  since Go gives a package the last one that matches.
- Vet and test, Race and armv6 (ARM runner) run their tests with `-json`,
  `go test -json ./...` and `make race`,
  `make test-armv6` or `make test-armv6-qemu` with `TESTFLAGS=-json`,
  into `packaging/go-test-report.sh` (AP TestInfrastructure, Block 9):
  it writes the log while the tests run,
  each package's line and a failed test's output as `go test -v` writes it,
  and then names in the summary each test that skipped,
  with its package and its reason, the test's own lines.
  A skip where the platform has what the test needs (D9-A),
  as the discovery tests' on a port another test held were until Block 8,
  shows there instead of passing unseen.
  It fails nothing: the job's outcome stays go test's,
  which the step's `set -o pipefail` keeps, and the script always exits 0;
  what a passing test prints itself is left out of the log,
  as its `t.Log` lines are.
  A test's output is held until it ends,
  its first 1000 lines and its last 200 at most,
  with the number left out written between them:
  held whole, one test's 80,000 lines took two minutes to read
  and could have held up go test behind the pipe.
  A test that never ends, as one that runs into the `-timeout`,
  comes out at its package's end, its goroutines with it,
  before the package's `FAIL` line.
  A line it cannot read goes to the log as it came;
  should its reading die, the whole stream goes to the log at the end;
  either way the summary says the skips were not read, and names no times.
  After the skips, the summary names the run's 20 slowest tests
  and its 10 slowest packages, from the `Elapsed` of go test's pass and fail
  events (AP TestSpeed, Block 3),
  so that every run shows where its time went and a change to the tests'
  speed shows its saving against an earlier run.
  A test is a top-level one: its time holds its subtests',
  so a subtest would only follow its parent in the list.
  A parent whose subtests run in parallel reports only its own function's time,
  and they would drop out of the list;
  no test here runs its subtests in parallel.
  A package's time is its test binary's own run, beside how many top-level
  tests ended in it;
  go test runs the packages side by side in every job,
  as many at a time as the runner has CPUs, so their times overlap.
  A package whose result came from go test's cache,
  its `ok` line saying `(cached)`, is left out of both tables and counted:
  its tests' times are those of the run that was cached.
  The Windows and macOS jobs' unit tests run as before, without the summary.
- Vet and test, Race, armv6 (ARM runner) and Debian package keep a Go cache each,
  the build's and the modules' (`go env GOCACHE GOMODCACHE`),
  through `packaging/go-cache.sh` and `actions/cache` (AP TestSpeed, D10-A;
  the Debian jobs since AP SteadyTests, D141-D, below),
  with setup-go's own cache off.
  setup-go keeps one cache for every job of a run that uses it,
  keyed by `go.sum`, and the first job to end saves it:
  that was Guidelines, which builds one small package,
  so every job restored 13 MB and compiled everything again,
  Vet and test's `go vet` 95 s and its cross build 204 s of it.
  Guidelines has setup-go's cache off too,
  and so has Android app, which compiles the bundler alone;
  the other jobs keep it,
  and its 13 MB entry stays until the next Go or `go.sum`.
  A job's key is its name (Race's `-race` build, armv6's 32-bit one
  and the Debian jobs' builds of the binary for three architectures are their own),
  the runner's system and CPU, the Go version,
  the hash of `go.sum` and `tools/uibundle/go.sum`
  (the Debian jobs' hash holds the nfpm version as well, below),
  and the ISO week: a new cache each week, and with each new Go or `go.sum`.
  Only a push to `main` saves,
  once every step passed and where it did not find its key:
  a pull request's cache would be its own, which no other run restores,
  and a tag's would only take the quota.
  Every run restores the newest with the same Go and `go.sum`,
  or else the newest with the same Go;
  a pull request restores what `main` saved.
  A go command that builds deletes, once a day,
  the cache's entries last used five days before or more,
  which in a cache saved five days before is all of it:
  a run that saves nothing,
  a push to `main` that found its week's key among them,
  writes the time of that trim as now once the cache is restored (`go-cache.sh hold`),
  so that it builds with all of it,
  and a push to `main` that saves trims as Go does,
  so that what it saves is what `main` used in its last five days.
  Measured on four CPUs on 2026-11-19, with a cache of a day older `main`
  in which every package of the module's own compiled again:
  Vet and test's builds took 342 s without a cache and 56 s with it,
  Race's 70 and 20 s, armv6's 55 and 15 s.
  A week's cache, compressed, was about 0.4 GB for Vet and test
  and 0.2 GB for each of the other two on 2026-11-19,
  the modules' 0.1 GB in each,
  and GitHub keeps a cache seven days after its last use.
  On 2026-12-13 the API listed, for the two `go.sum` of week 50,
  0.74 and 0.96 GB for Vet and test, 0.23 and 0.27 GB for Race
  and 0.22 and 0.27 GB for armv6:
  1.2 to 1.5 GB for each `go.sum` (0.74 + 0.23 + 0.22 = 1.19 GB
  and 0.96 + 0.27 + 0.27 = 1.50 GB), which a new Go or `go.sum` adds again.
- Debian package keeps its Go cache as the three do (AP SteadyTests, D141-D).
  `make packages` builds the binary for amd64, arm64 and 32-bit ARM,
  and runs nfpm three times through
  `go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION)`,
  which fetches nfpm's own modules, none of them in `go.sum`.
  A full run (2026-12-12, run 49027178803) downloaded 80 modules
  in each of the job's two entries, where no other job downloads more than 7:
  govulncheck 7, LAN against avahi 5, Android emulator 5, Android app 2,
  which keep what they have.
  setup-go's cache, which the job kept before, did not help:
  its key is `go.sum` alone, whichever job of a run ends first saves it,
  and that is a light one, so the job restored 131 to 193 MB of it
  and downloaded its modules all the same.
  Of the 400 runs of `ci.yml` from 2026-12-09 to 2026-12-12
  exactly two jobs failed on the network,
  both Debian package jobs, in those downloads.
  - The key is `go-deb-…`, made as the others are,
    but its hash holds the Makefile's `NFPM_VERSION`,
    read from it and never copied, beside the two `go.sum` files:
    a new nfpm is a new cache, as nfpm's modules are in no `go.sum`.
    The other three jobs' hash is of the two files alone, as before,
    so that the caches `main` saved still hit.
    `go-cache.sh` fails the key step where the Makefile has not exactly
    one line `NFPM_VERSION = <version>`, or where the version is not a pinned
    one (`vX.Y.Z`, with a pre-release or build suffix at most):
    `latest` or `$(X)` would make a key that never changes while nfpm does.
    `TestGoCacheDebKey` holds both.
  - The two entries, trixie and bookworm,
    build the same files on the same runner image:
    the image only matters in the container tests, after `make packages`.
    They restore one key, and the trixie entry alone saves it,
    as it alone uploads the packages (`TestGoCacheJobs`).
    Two entries saving would reserve the key together,
    and the later would find it taken:
    `actions/cache/save` (v6.1.0) catches that, logs it and does not fail,
    as the emulator's legs, which all try to save the Gradle cache, rely on;
    one entry spares the second upload and the log line.
    The save is the job's last step, once every step passed.
  - A push to `main` saves, as for the three,
    and the Debian jobs run on one in the runs where Vet and test does:
    their conditions differ from Vet and test's by the Debian reach,
    which a push skips, and a skipped job's answer leaves them running,
    and by the word a manual run leaves out (`,deb,` against `,go,`),
    which only matters for a manual run.
    Of the 60 pushes to `main` from 2026-12-10 to 2026-12-12,
    24 ran Vet and test, Race, armv6 and both Debian entries,
    23 skipped all of them (the pull request's run had tested the same code,
    `tested=true`), and 13 ended cancelled before any job,
    a newer push having taken the group's place.
    The nightly build runs none of these jobs, and build.yml's job
    Binaries and packages restores no cache by design (section 6),
    so no run of either saves one;
    the pushes to `main` alone do, as they did for the other three,
    whose week-50 keys were saved on 2026-12-09 and 2026-12-10,
    the first runs after `go.sum` changed.
    A pull request restores the newest cache of the same Go,
    and so, before a push to `main` has saved the week's key, last week's.
  - The first pull request run of this change finds no `go-deb-` cache
    and downloads as before: it is cold.
    The first push to `main` after the merge whose Debian jobs run saves one,
    and the first run that starts after that restores it.
  - A week's Debian cache is estimated at 0.3 to 0.5 GB,
    with nothing to measure it with before the first save:
    the build cache of three builds of the binary, without tests,
    and of nfpm, and the modules, 80 of them.
    Two weeks, or a new Go, `go.sum` or nfpm, hold 0.6 to 1.0 GB
    of the repository's 10 GB.
    The repository held 10.7 GB in 87 caches on 2026-12-13, past its 10 GB:
    GitHub evicts the least recently used past the limit,
    and this cache adds to it.
- Android app and Android emulator keep a cache each of Gradle's downloads (AP
  SteadyTests, Block 9; the emulator's three legs all try to save it),
  through `packaging/app-gradle-cache.sh` and `actions/cache`:
  the artifacts Gradle fetched (`~/.gradle/caches/modules-2`),
  the journal of when it last used each (`caches/journal-1`) and the wrapper's
  distribution (`wrapper/dists`).
  Without it every run fetched all of them,
  and on `main` after #456 (run 45681849967) Maven Central answered the
  emulator's with 429 Too Many Requests, bouncycastle's BOM and asm among them.
  A job's key is its name (the two run other tasks,
  which fetch other artifacts), the runner's system and CPU,
  the hash of the build's Gradle files (the wrapper's properties,
  the build scripts, the version catalogue), and the ISO week:
  a new cache each week, and with each change to those files.
  It is saved as the Go caches are, by a push to `main` alone,
  once every step passed and where it did not find its key;
  every run restores the newest with the same files, or else the job's newest.
  Gradle prunes it itself at the end of a build (with `--no-daemon`,
  in the foreground): an artifact unused for 30 days, by the journal,
  and the distribution of a Gradle version no longer run;
  so what `main` saves is what the job used in its last 30 days,
  an update's old versions leave it a month later, and, saved each week,
  nothing a run restores and uses is that old.
  Gradle's build cache is not in it:
  the release APK built at two paths keeps its `--no-build-cache`,
  and build.yml's Android app job, which builds the release, restores no cache.
  A job's cache is estimated at 0.4 GB, Gradle's downloads of a local build;
  two weeks of both jobs hold about 1.6 GB.
- The Go jobs that gate run their tests with `-count=1`:
  Vet and test's `go test`, `make race`,
  `make test-armv6` and `make test-armv6-qemu`,
  and the Windows and macOS jobs' unit tests.
  With it go test neither takes a result from the cache nor leaves one there,
  so the caches `main` saves hold builds and no results;
  the platform jobs' setup-go caches, saved before, held their runs' results.
  Without it go test takes a package's pass from a cache where the test binary,
  the files the test opened and the environment it read are the same:
  blind to what a test reads through another program,
  such as `packaging/`'s scripts or `tools/identifiers`' `git ls-files`.
  Under `-exec`, as armv6's QEMU, it caches no result anyway.
- Vet and test runs the three tests that need root once more as root, by name
  (AP TestSpeed, D14-A): `TestOwnerKeptAsRoot` (`internal/safefile`),
  `TestRunsAsTheStoresOwner` (`internal/update`)
  and `TestRollbackStoreRunsAsTheStoresOwner` (`cmd/massimo`),
  what an update does as root to the owners of a file and of the store.
  They skip without root, and so ran in no job before.
  `sudo -E env "PATH=$PATH"` keeps setup-go's Go,
  and the job's `GOCACHE` and `GOMODCACHE` are passed on,
  so that nothing is built again.
  The step fails unless each of the three passed:
  a name that no longer matched would run nothing, and pass.
- CodeQL's default setup,
  which the repository's settings hold and no workflow here (section 8),
  saves an overlay database for each language at every commit of `main` it analyses,
  about 90 MB a commit, restores only the newest whose key has its prefix,
  and deletes none.
  On 2026-11-19 they held 10.0 of the repository's 10.8 GB of Actions caches,
  345 entries of 115 commits;
  past 10 GB, GitHub evicts the least recently used caches,
  the Go jobs' and the macOS and Windows jobs' among them.
  caches.yml runs `packaging/cache-prune.sh` every hour:
  for each key's stem (the key without its commit, run and attempt:
  CodeQL's hash, the language and the CLI's version)
  it keeps the entries of the three newest commits,
  and deletes the rest of `main`'s by their ids, the oldest first.
  It never deletes an entry of another ref, nor one whose key has another form,
  nor any other cache, whatever the API lists;
  the summary counts the entries whose key has another form,
  with a warning where there are any, since CodeQL changing its keys' form
  would leave every entry alone.
  The deletes come a second apart (`PRUNE_PAUSE`),
  as GitHub's secondary rate limits refuse many writes in a row:
  a 429, or a 403 that names a rate limit, ends the run with a notice,
  and the next run deletes the rest;
  another 403 ends it and fails it.
  Its one write permission is `actions`, which deleting a cache needs.
  A dry run on 2026-11-19 named 335 entries, 9.7 GB.
- `make fuzz` runs on a push to `main` only.
  A pull request runs the fuzz targets' seeds in `go test`, the crashes found
  before among them;
  fuzzing finds what it finds by chance, so a pull request's result would
  depend on its luck, and `main` is where a new fault is worth the minutes.
  A crash fails the job and keeps its input as the artifact `fuzz-crash`,
  which goes into the package's `testdata/fuzz/` with its fix.
  A target whose only failure is `context deadline exceeded`,
  with no input written, passes with a warning:
  Go 1.26's fuzzing coordinator reports its own `-fuzztime` deadline that way
  now and then (golang/go#75804),
  which failed the job twice on 2026-11-09, on FuzzLine and on FuzzConfig.
  `tools/fuzz/run.sh` lets it pass only on a toolchain whose `internal/fuzz`
  lacks Go 1.27's fix,
  which it reads from the toolchain's own source rather than its version,
  so the exception ends by itself once CI's Go carries the fix.

- `govulncheck ./...` runs in CI only, per platform with code of its own,
  because a known vulnerability is a reason to fail a build but not a tool
  every developer installs.
- The UI test jobs run what `make ui-test` and `make ui-screenshots` run,
  `tools/ui-test/run.sh` and `run.sh screenshots`,
  in the container `mcr.microsoft.com/playwright/python:v<version>-noble`,
  whose Python takes the place of the venv (`UI_TEST_PYTHON`)
  and which has git and curl but no `make`;
  `actions/setup-go` installs Go inside it.
  The job sets `GOFLAGS=-buildvcs=false`,
  because git there refuses the checkout,
  which belongs to another user than the container's root,
  and the binary under test needs no version stamp.
  The image holds the browsers and their system libraries,
  so the job installs nothing through apt:
  `playwright install --with-deps chromium` on the runner took 60 s on a good run
  and 672 s on a slow one,
  the ImageMagick install for the slideshow up to 246 s,
  the job 2 to 24 minutes.
  The job pins `playwright==<version>` in its pip install,
  on top of `tools/ui-test/requirements.txt`, which keeps its minimum versions,
  because the browsers in the image fit that Playwright version only:
  the image's tag and the pin move together,
  in `ui-soak.yml` as in `ci.yml`, with `GO_VERSION`.
  The jobs set `UI_TEST_REQUIRED=1`,
  so that a missing Playwright, pytest, pytest-playwright or pytest-xdist
  fails the job instead of skipping the tests or running them in one process,
  as `run.sh` does on a developer's machine,
  and a missing Playwright fails the screenshot set's job
  rather than leaving the committed set to be uploaded.
  `run.sh` passes `--durations=20` to the suite's first pass,
  so that the suite's first pass ends with its 20 slowest phases,
  each a test's set-up, call or tear-down (AP TestSpeed, Block 3);
  the retry of the failed tests lists none of its own.
  The UI jobs write no summary: their times are in the log alone.
  When a step of a case's job fails,
  the job uploads `tools/ui-test/results/`,
  where pytest-playwright keeps a failed test's screenshot,
  and under `retry/` its run once more: the screenshot, the video and the trace,
  so that a failure on the runner can be replayed rather than retold.
  The smoke test and the screenshot set run in the image's jobs,
  because Playwright and Chromium are there;
  they are not part of the test gate's job,
  which would then need the image as well.
- The Windows and macOS jobs install the real service on the runner,
  which a developer cannot do on another operating system.
  They use the alpha channel's newest release for the update by hand and a
  stubbed release, signed with a test key, for the rollback.
- The Windows job runs discovery's tests as well,
  `internal/cubelan` and the server's searches:
  Windows binds UDP ports otherwise than Linux,
  and lets a wildcard bind a port that a socket holds on one address,
  which then gets the answers sent to that address;
  a test of `internal/cubelan` that passed on Linux failed there.
- The Windows job runs `internal/env`'s tests as well:
  Windows takes a variable's name in any case,
  so `os.Getenv` finds `MASSIMO_CUBE_keq…_ADDRESS` by its upper-case name,
  and `MASSIMO_X` and `massimo_x` in a settings file are one variable;
  a test of `internal/env` that passed on Linux failed there.
  Its `./cmd/...` runs the start's guard on Windows,
  the built `massimo.exe` once per refused setting,
  its starts in a few seconds, after a build of `massimo.exe`.
- The Windows and macOS jobs run `internal/safefile`'s tests as well:
  what a replaced file keeps is per platform,
  its DACL and the retried rename on Windows,
  its extended attributes on macOS.
- The Windows and macOS jobs run `internal/cause`'s tests as well (AP ErrorCauses):
  the errors of a socket and of a file are the system's own,
  and Windows answers a refused connection or a full disk with errnos
  that package `syscall`'s `ECONNREFUSED` and `ENOSPC` do not match,
  so that only a run there shows them classified.
- The Windows and macOS jobs run the kit's own tests,
  `internal/testkit`, as well:
  the address where a dial is refused (`testkit.RefusedAddr`)
  is held by a socket that each system treats in its own way,
  macOS and the BSDs dropping a SYN at a port that a socket only binds,
  so that a dial times out where Linux and Windows send a reset;
  only a run there shows that the dial is refused.
  The job tests the package alone, not `cubewatch` and `storekit`.
- The Debian package job runs `make packages` and `make deb-test` as a developer does,
  on two Debian releases; `packaging/deb/test.sh` is the one script for both.
  The same job runs `make fdroid-test` once, on trixie:
  it runs on the runner, not in the container,
  and a developer needs a JDK 17, the Android SDK's build-tools,
  and the network for fdroidserver
  (`FDROID_VENV` names a virtual environment that has it;
  the job makes one, installs fdroidserver into it from the hashed requirements
  and gives it to the three tests, so that the install is made once,
  where each test makes its own when it is run alone).
  In the same step it runs `make fdroid-rolling-test`
  (`packaging/fdroid/test-rolling.sh`):
  the rolling F-Droid repository of the nightly app,
  made and signed with throwaway keys from two rolling releases of a `gh` of its own,
  and what `publish.sh` and `sign.sh --kind rolling` refuse,
  a tamper and a drift told apart,
  and a read of the releases that meets one half replaced (a race) read again.
  Then it runs `make fdroid-rolling-site-test`
  (`packaging/fdroid/test-rolling-site.sh`):
  the site built with both repositories,
  and what leaves the rolling one out of it.
  They need what `make fdroid-test` needs, and run one after the other.
  No path filter names them:
  `packaging/` is an input of the job as a whole (`packaging/ci-reach.sh`),
  so a change to `packaging/fdroid/`, `packaging/site/` or the Makefile runs them.
  `internal/qrcode`'s `TestFDroidRollingQRCodeHoldsTheCertificatesLink` runs in Vet and test:
  it requires `packaging/site/fdroid-rolling-qr.svg`
  to hold the link of `app/android/signing/fdroid-rolling-cert.pem`.
  `packaging/rolling_fdroid_test.go` and `packaging/rolling_fdroid_site_test.go`,
  also in Vet and test, pin the rolling jobs' conditions, wiring and scripts
  (section 6), the steps run against stub programs,
  and that the Debian job's step makes one virtual environment for the three tests.
- The Debian package job runs `make packages` through `packaging/net-retry.sh`
  (AP SteadyTests, D141-E), which runs the step again where the network cut it:
  `packaging/net-retry.sh [-n tries] [-w seconds] -- <command>`,
  3 tries and 20 s apart where nothing is said.
  Go never runs a download again (`cmd/go` has no retry in its web or modfetch code),
  and of the 400 runs of `ci.yml` from 2026-12-09 to 2026-12-12
  exactly two jobs failed on the network, both Debian package jobs,
  and both passed when run again:
  on 2026-12-11 (trixie) `go run nfpm` was cut verifying nfpm's modules against
  the checksum database
  (`reading https://sum.golang.org/tile/8/1/950: stream error:
  stream ID 117; INTERNAL_ERROR; received from peer`),
  and on 2026-12-12 (bookworm) the module proxy cut `golang.org/x/net@v0.64.0`'s
  zip in `make linux` (`stream error: stream ID 1; INTERNAL_ERROR`).
  Both lines are the fixtures of `packaging/testdata/net-retry/`.
  The cache above makes such downloads fewer, not none:
  a new week, Go, `go.sum` or nfpm starts cold,
  and `GOPROXY=…|direct` would not have helped on 2026-12-11,
  the checksum database being read directly already.
  - It shows the command's output as it comes and keeps it.
    Where the command fails, it reads that try's output for a network fault:
    none, and it ends at once with the command's own status,
    so that a compile error or a failed test is never run three times;
    one, and, while tries remain, it waits and runs the command again.
    When the tries run out it ends with the status of the last try.
    Each retry is a `::warning::` that names the try and the line that decided,
    and a line in the step's summary,
    `retried N× after a network fault: <line>`;
    giving up says so in an `::error::` and a summary line.
    A retry that passes is no secret either.
  - A network fault is one line that begins with a non-blank
    (a test's log and a tool's continuation lines are indented),
    that, where it begins with a Go source position,
    goes on with a module and its version (`golang.org/x/net@v0.64.0: `),
    which is how `go build` names a package it could not fetch,
    that names a remote address, an `http://` or `https://` URL,
    or begins with curl's `curl: (N) `
    (a host is remote unless it is a loopback or private address,
    a name of one label, or one under `.local`, `.localhost`, `.test`,
    `.invalid`, `.example` or `.internal`),
    and that holds one of the faults in the script's list `FAULTS`,
    the one place the list is kept:
    `stream error: stream ID N; INTERNAL_ERROR`, `TLS handshake timeout`,
    `connection reset by peer` (curl writes it with a capital C),
    `i/o timeout`, `Connection timed out`,
    `unexpected EOF`, `Temporary failure in name resolution` or `resolving`,
    `Could not resolve host`, and `502 Bad Gateway`, `503 Service Unavailable`
    and `504 Gateway Timeout` (Go writes net/http's status name,
    nginx and others `Gateway Time-out`; both count).
    Go's fetch errors come under these as they are:
    `read "https://proxy.golang.org/…": <fault>`,
    `reading https://sum.golang.org/…: <fault>`.
    A compile error, a test that prints `connection reset by peer` as data
    or fails with a server of its own on loopback,
    a checksum mismatch (`SECURITY ERROR`, which a retry must never hide),
    a `404` and a `410` are not network faults,
    and `TestNetRetryFaults` holds each.
    It is a choice for few false retries over few retries:
    the list grows with what the logs show (an HTTP/2 GOAWAY, a bare EOF,
    `server misbehaving`, `network is unreachable`, a refused connection
    and a 500 are not in it until a log shows one),
    and where the script is unsure it does not run again.
  - Only `make packages` goes through it (`TestNetRetryJob`),
    and no script but a build or a download should:
    a test's own output may print such a line as data
    (an unindented one with a remote URL would count),
    and its failure is the point.
    `make packages` can be run again as it is: it builds into `dist/` again,
    with the caches the first try filled.
  - The steps that reach the network and are not covered,
    for the owner to decide later:
    in the Debian jobs, `make deb-test` (Docker pulls the Debian image,
    `apt-get update` and `install` in the container),
    `make deb-systemd-test` (`gh release download` of v0.12.0-alpha.1's package,
    with `curl --retry 3` as its fallback, a `docker build` that runs `apt-get`,
    the image pulled),
    `make apt-test` (the image pulled, `apt-get` in containers,
    and the step's `apt-get install apt-utils`),
    the UI bundle's step (`go -C tools/uibundle run .`, which fetches the
    bundler's few modules, cached since the cache above),
    and the actions' own downloads;
    in govulncheck, `go install golang.org/x/vuln/cmd/govulncheck@v1.9.0`
    and the tool's fetch of the vulnerability database;
    in LAN against avahi, the Dockerfile's `apt-get` and the image pulled;
    in Android emulator, the SDK, the emulator and the system image
    (`sdkmanager`) and Gradle's downloads, which its cache holds in part.

## 4. Guideline Gates

The Guidelines job runs `GUIDELINES/shared/tools/check`,
which runs every check the guidelines have and names them with `check --list`:
the generated documents are current (`sync-docs.sh --check`),
the declared languages match the tree (`detect-languages.sh --check`),
every document version has its revision record (`check-versions.sh`),
the heading numbers, the line breaks (`reflow.sh --check`),
`CHANGELOG.md`'s form and its released sections against their tags (`changelog.sh check`),
the vendored files, and the commit messages.

The job checks out with the submodule and the full history with the tags,
because the changelog check compares the released sections with the tag messages.

Its step Documents runs three scripts of the project's own,
Python's standard library alone,
each first with `--self-test`:
`tools/doccheck/links.py` holds every relative link and anchor
of the tracked documents and the site's pages to a file and a heading
(on a site page written in HTML, an id),
where an id or name in a document's raw HTML is no anchor,
since the site's pages show raw HTML as text,
refuses a link out of the channel in the landing page and `docs/fragments/`
(a branch on GitHub, another channel's `/docs/` on the site),
and refuses a "(since x.y)" above the release line of `packaging/line`,
and it holds every picture a document names to a committed file,
and the committed PNGs of `docs/screenshots/` to the names
`tools/ui-test/screenshots.py` takes (AP ReaderDocs, Block 15),
and it holds the blocks of commands of the Linux install pages
to what `tools/install-test/blocks.py` classifies,
with that script's self-test (the same block);
`tools/doccheck/headings.py` holds every cited heading,
`<document>.md, "Heading"`, in code and documents,
to a heading of a tracked document.
A citation in a released migration is not edited,
since stores hold its text:
a heading it names keeps its name,
or the citation is excused in `headings.py`,
by citing file, document and heading.
`tools/doccheck/settings.py` holds every `MASSIMO_*` setting
the program reads to a row in `docs/admin/configuration.md`,
and every row to a setting the program reads,
but for the names it excepts, each with its reason.
Each script's description says what it does not read.
All read tracked files alone;
the first two take their anchors from `GUIDELINES/shared`'s `md_html.py`,
as the site's pages do;
`links.py` parses each target with that converter,
after `packaging/site/site.py`'s removal of comments,
and needs the submodule and Python 3.10 (exit 2 without).
They are scripts and not Go tests,
so that a change of documents alone stays a cheap run
(AP ReaderDocs, Blocks 7 and 9).
The job ends, after the guidelines' own checks,
with the step Command line's page, a Go test,
`go test -count=1 -run '^TestCommandReference' ./cmd/massimo/`
with `MASSIMO_ENV_FILE=/dev/null` (AP ReaderDocs, Block 16):
the generated regions of the command line's page, `docs/admin/cli.md`,
are what the program's commands and flags give,
and its hand-written command lines name no command, subcommand or flag
the program does not have;
`make cli-docs` rewrites the regions.
The same step runs `TestCommandReferenceDocuments` (AP ReaderDocs, Block 15),
by its name's start:
the `massimo` command lines in the shell blocks of every other tracked document,
`CHANGELOG.md`, `CHANGELOG.d/`, `docs/reports/`, the plans
and vendored files aside,
name commands, subcommands and flags the program has
(`docs/testing.md`, "The suites").
Its failure is annotated with the step's one message,
which names `docs/admin/cli.md`;
the test's own messages above it name the file and the line,
and the test annotates each of them itself.
The step runs here because a change of documents alone runs no Vet and test,
which runs the same tests where code changed.
The program embeds the web UI's bundle,
so the job runs `.github/actions/ui-bundle` before the step.
The modules' download and the build of the test (`go test -c`)
are steps before it,
so that each failure names its own cause:
only the run's says that the page differs, and names `make cli-docs`.
The job keeps no Go cache,
so the test's build of `cmd/massimo` is cold in every run.

The three scripts are on `main` alone,
so a wrong link, citation or missing row made on a maintenance line
shows only in its upward merge.

Its step Release line runs `packaging/version.sh check` with the branch the run is for:
the base of a pull request, else the pushed ref.
The release line file `packaging/line` must exist and say one line, `X.Y`;
on `maint/X.Y` it says `X.Y`,
and on `main` a line above that of every `maint/X.Y` branch `origin` has,
which `make freeze` keeps true by pushing the branch
and the next line together (section 6).
Any other branch is held to a valid file alone.
The same file names the version of a build (`packaging/version.sh`)
and the directory of the changelog's fragments (`CHANGELOG.d/<line>/`).

The commit-message check reads a range,
and the job gives it one on pull requests and on manual runs.
On a pull request it is `base..head` of the pull request, not `..HEAD`,
because on a pull request HEAD is the merge commit GitHub makes for the run,
whose message is not the project's to write.
On a push to `main` the check is given an empty range, `HEAD..HEAD`,
and reads nothing:
the merge commits `main` receives from GitHub do not follow COMMIT.md,
and the pull request's own commits were checked when it was open.
The history before the guidelines were adopted (2026-11-06) does not
follow COMMIT.md either and is not rewritten.
A pull request of Dependabot's is given the empty range too,
since its messages cannot take the project's form (section 8);
every other check runs on it.
A manual run is given the range of the branch's own commits,
from the closest of `origin/main` and `origin/maint/*` to `HEAD`
(`packaging/ci-base.sh`;
section 2, the manual run);
a branch is checked as its pull request would be.
The range is named rather than left out:
without one the check reads every commit not on the remote's default branch
wherever the checkout has an `origin/HEAD`,
and on 2026-11-08 it read a Dependabot pull request's that way.

**The install pages against the last release** are not run by CI
(AP ReaderDocs, Block 15).
`tools/install-test/test.sh` runs the Linux blocks of the install pages
in containers against the newest published release,
by hand, before or after a release is cut
(`docs/testing.md`, "The suites").
A step of CI's for it would download from GitHub and the site
without `packaging/net-retry.sh`,
which `TestNetRetryJob` holds to the Debian job's `make packages` alone,
and its verdict depends on what is published,
not on the change under test.

## 5. Secrets and Variables

| Name | Set where | Used by |
|------|-----------|---------|
| `MASSIMO_RELEASE_KEY` | the `signing` environment on GitHub, usable by version tags only, each run approved by the owner | release.yml's `sign`, to sign the release manifest and `SHA256SUMS`, and `app-publish`, to sign `SHA256SUMS` again with the lines of the app and the add-on; its public half is `internal/update/release-key.pem` |
| `MASSIMO_ROLLING_KEY` | the `signing-rolling` environment, usable by `main` only | release.yml's `rolling`, to sign the manifest and `SHA256SUMS` of a `devel` or `nightly` build; its public half is `internal/update/rolling-key.pem`, which boxes accept for those two flavours alone |
| `ROLLING_TAG_DEPLOY_KEY` | the `signing-rolling` environment; its public half a deploy key with write access, "rolling tags (release.yml)" | release.yml's `rolling`, to move `release/devel` and `release/nightly` to the new build (section 6); without it the token tries |
| `RELEASE_BRANCH_DEPLOY_KEY` | the `signing` environment; its public half a deploy key with write access, "release branches (release.yml)" | release.yml's `sign`, to fast-forward `release/<flavour>` to the published release (section 6); without it the branch stays |
| `HOMEBREW_TAP_DEPLOY_KEY` | the `signing` environment (packaging/README.md, "Homebrew"); a repository secret until 2026-11-11, which any run on any branch could read (D56-A) | publish.yml, called by release.yml's `homebrew` job, to push the formula to `metaworx/homebrew-massimo`; without it the job is skipped |
| `HOMEBREW_ROLLING_TAP_DEPLOY_KEY` | the `signing-rolling` environment; its public half a deploy key with write access on `metaworx/homebrew-massimo-rolling`, "rolling formulae (release.yml)" | release.yml's `rolling`, to push `massimo-devel` or `massimo-nightly` to the rolling tap (packaging/README.md, "Homebrew"); without it the step is skipped with a warning |
| `MASSIMO_APT_KEY`, `MASSIMO_APT_KEY_PASSPHRASE` | the `signing` environment, once the owner has made the key (packaging/README.md, "The apt repository") | release.yml's `apt-build` job, to sign the apt suites; the site's `massimo.asc` is its public half; without them the apt jobs are skipped |
| `MASSIMO_ROLLING_APT_KEY`, `MASSIMO_ROLLING_APT_KEY_PASSPHRASE` | the `signing-rolling` environment (packaging/README.md, "The apt repository") | release.yml's `rolling` job, to sign the apt suite `devel` or `nightly`; its public half is `packaging/apt/rolling-archive-key.asc`, the site's `massimo-rolling.asc`; without them the rolling suite is left off the site |
| `MASSIMO_APP_KEYSTORE`, `MASSIMO_APP_KEYSTORE_PASSWORD` | the `signing` environment, once the owner has made the key (`app/README.md`, "The signing keys") | release.yml's `app-sign`, to sign the Android app's APK and the add-on's, Massimo Server: the app signing key, alias `massimo`, a PKCS#12 keystore in base64; its certificate is `app/android/signing/app-cert.pem`, which the signer must match; without them a release carries no app and no add-on |
| `MASSIMO_FDROID_KEYSTORE`, `MASSIMO_FDROID_KEYSTORE_PASSWORD` | the `signing` environment, once the owner has made the key (`app/README.md`, "The signing keys"; packaging/README.md, "The F-Droid repository") | release.yml's `fdroid-sign`, to sign the index of the project's own F-Droid repository: the repository key, alias `fdroid`, a PKCS#12 keystore in base64, which signs no app; its certificate is `app/android/signing/fdroid-cert.pem`, which the key must match, and whose fingerprint is on the page `/fdroid/` of the site; without them, or without the certificate, the job warns and signs nothing, and the site keeps the repository of the newest index there is |
| `MASSIMO_FDROID_ROLLING_KEYSTORE`, `MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD` | the `signing-rolling` environment, once the owner has made the key (`app/README.md`, "The signing keys"; packaging/README.md, "The rolling F-Droid repository") | release.yml's `fdroid-rolling-sign`, to sign the index of the rolling F-Droid repository: the rolling repository key, alias `fdroid-rolling`, a PKCS#12 keystore in base64, which signs no app; its certificate is `app/android/signing/fdroid-rolling-cert.pem`, which the keystore's must match; without them, or without the certificate, the job warns and signs nothing, and the site has no rolling repository |
| `MASSIMO_APP_UPLOAD_KEYSTORE`, `MASSIMO_APP_UPLOAD_KEYSTORE_PASSWORD` | the `signing` environment, as above | release.yml's `app-sign`, to sign the AAB with Google Play's upload key, alias `upload`; its certificate is `app/android/signing/upload-cert.pem`; without them a release carries the APK and no AAB |
| `MASSIMO_APP_ROLLING_KEYSTORE`, `MASSIMO_APP_ROLLING_KEYSTORE_PASSWORD` | the `signing-rolling` environment, as above | release.yml's `rolling`, to sign the APKs of the devel and of the nightly build, the app's (`ch.metaworx.massimo.nightly`) and the add-on's (`ch.metaworx.massimo.nightly.server`), alias `rolling`; its certificate is `app/android/signing/rolling-cert.pem`; without them those builds carry no app and no add-on |
| `GITHUB_TOKEN` | provided by GitHub | the release jobs to publish, the Windows and macOS jobs as `MASSIMO_GITHUB_TOKEN`, for the release checks against the API's rate limit and the release files through the API |

Never echo any slice of a secret to the log.

## 6. Releases

`make release <flavour>` on `main` or on a maintenance branch `maint/<x.y>` (checked out,
clean, equal to its `origin` copy),
the flavour `alpha`, `beta`, `rc` or `stable`,
cuts `CHANGELOG.md`'s `[Unreleased]` into the section of the next tag,
which `packaging/next-version.sh` names: `vX.Y.Z-<flavour>.N`,
or `vX.Y.Z` for stable, `BUMP=minor` for a feature
and `BUMP=patch` for a fix of a stable release.
First `tools/store-fixture/make.sh` dumps the store the release writes,
built from `HEAD` under the coming tag's name and flavour,
into `internal/store/testdata/releases/<tag>.sql`,
committed on the branch as `test(store): The store <tag> writes` (docs/store.md,
"Migrations");
then `changelog.sh cut --commit --tag create` makes the `chore(release):` commit on it,
and the signed tag at it with the section as its message,
so that the tag holds its own dump, which `sign` checks before it signs.
The branch and the tag are pushed atomically;
the tag's push runs ci.yml, whose last job calls release.yml.
Once the release is published,
`sign` pushes the tag's commit to `release/<flavour>` (`release/alpha`) with the
deploy key `RELEASE_BRANCH_DEPLOY_KEY`:
GitHub refuses `GITHUB_TOKEN` a branch update that changes `.github/workflows/`,
which a release's commits often do.
The ruleset on `release/*` lets only a fast-forward through and no deletion;
the first release makes the branch,
and the old `alpha` goes once `release/alpha` has had its first release.
A tag of the same name is refused, since `release/devel` and
`release/nightly` are tags (section 2).
So a released section and its tag agree from the start, which is what
`changelog.sh check` holds them to in the guidelines job.
`DRY=1` runs every step as a dry run.

At the feature freeze of a line `x.y`, `make freeze <x.y>` (AP MaintBranch,
D2-A) runs the guidelines' `changelog.sh freeze` on `main`:
it cuts the maintenance branch `maint/<x.y>` at `main` and moves the release line file,
`packaging/line`, on `main` to the next line, `x.(y+1)`, in one atomic push
of the branch and of a signed commit made without a checkout (COMMIT.md 5.6).
The tool refuses where the branch exists already,
where a version tag of a later line is out,
where `[Unreleased]` holds a bullet,
where the line file says another line than `x.y`,
and where the base is a frozen line's own branch, a detached HEAD,
or not what `origin` holds;
the recipe refuses a name that is not two numbers and a branch other than `main`,
which the tool does not know of,
and prints where `main`'s next store migration starts,
the next multiple of 100 (docs/store.md, "Migrations").
`DRY=1` is the tool's dry run, which reads origin and pushes nothing.
The Guidelines job holds the line file to its branch (section 4).
Completions and fixes for `x.y` then go to `maint/<x.y>`,
and every `x.y` release is cut there:
`make release` counts the version tags of `x.y` and the lines before it alone,
and refuses a next tag of another line (`BUMP=minor` starts a line that has no tag yet);
on `main` it refuses a version whose line has a maintenance branch.
A fix is evaluated against every line that still releases:
it goes to the lowest line whose code has the fault,
as a pull request into that `maint/<x.y>`,
and is merged upward, line by line, into `main`,
never to `main` first and then backported;
what only `main` has is fixed on `main`,
and the pull request says which lines were checked (`GUIDELINES/project/_CONTRACT.md`,
"Branches and pull requests").
The session that merged into `maint/<x.y>`, or cut a release there,
merges it upward into `main` with a `merge:` commit straight away (D1-A);
before it pushes that commit, `main`'s tree guards run on the merged tree,
`go test ./tools/ui-test/idioms/ ./tools/helpers/`,
since the merge can bring tests of a maintenance line under rules only
`main` has;
plan commits alone are not merged up for their own sake (owner, 2026-12-09;
`GUIDELINES/project/_CONTRACT.md`, "Branches and pull requests").
A push to `maint/<x.y>` runs the suite as a push to `main` does (section 2),
but builds and releases nothing:
the `devel` and nightly builds and the site stay `main`'s.
A tag on `maint/<x.y>` descends from the last release before the freeze,
which `main` held then, so `release/<flavour>` fast-forwards to it;
a release of an older line after a newer one of the same flavour could not,
so an old maintenance branch releases nothing after the next freeze (D3-A).
The `signing` environment admits any version tag, so it needs no change;
the ruleset for `maint/*` (the required checks, no force push, no deletion)
is the owner's.

The flavour of a release (`internal/update`) is the pre-release identifier
of the tag's name (`v0.7.0-alpha.1` is `alpha`), `stable` for a tag without one;
a box on a channel takes its own flavour's releases and every more stable one's.
The `channel:` line of a tag message and the branch holding the commit,
which older tags fell back to, no longer count;
a tag whose commit is neither on `main` nor, for a tag of `x.y`,
on `maint/<x.y>` is refused (build.yml's What to release fetches both).
The GitHub release is created with the tag's commit as its target;
a box reads the flavour from the tag's name to leave a release its channel
does not take unfetched (`internal/update`, `hintedFlavour`);
the name is not signed, the manifest decides,
and `sign` refuses a manifest whose flavour is not the tag's.
The GitHub release's notes are the body of the tag's message,
that section, then a sentence naming the flavour and how to install and verify;
a tag with no body (an old `channel:` line does not count) gets the sentence alone.
A tag whose commit `git describe` does not name is refused.
`build`, and `apt-build`, which holds the apt key, restore no Actions cache
(`setup-go`'s `cache: false`),
and `fdroid-sign` and `fdroid-rolling-sign`, which hold the F-Droid keys,
install no package and restore no cache of any kind:
a cache another run wrote would otherwise reach the release's binaries.
CodeQL's alert 6, cache poisoning by the nightly build's checkout of the commit
`meta` picked, was dismissed as a false positive:
that commit is always one of `main`'s first parents;
`meta` moved to build.yml since, and an alert raised there gets the same answer.
`make build-release` runs the build through `tee`,
four targets at a time (`-j4 -Otarget`, `RELEASE_JOBS`),
each one's output kept together,
and writes the build record,
`massimo-build.txt` (`packaging/build-record.sh`):
the runner and its image,
the toolchain and the `go env` values that shape a build,
the command and its `-ldflags`,
which Go leaves out of a binary built with `-trimpath`,
`go version -m` of every binary and of nfpm, built again for it,
then the whole log.
`SHA256SUMS` and the manifest list it, so the release key's or the rolling
key's signature covers it;
`build` holds no secret, so the log holds none.
`build` then attests the provenance of every file it made,
the manifest and the record included (`actions/attest-build-provenance`,
with `id-token` and `attestations`, which ci.yml's `release` job grants):
a statement signed through Sigstore with the job's OIDC token,
not with the project's keys,
naming the repository, the workflow, the commit and the runner;
`gh attestation verify <file> -R metaworx/massimo` checks one.
Only the signatures are not attested,
since `sign` and `rolling` make them.
It runs in `build`, not beside the keys, which run nothing but openssl and gh.
`sign` and `rolling` sign `SHA256SUMS` as they sign the manifest,
as `SHA256SUMS.sig`, with the release key or the rolling key (AP MobileApp,
D15-D): the manifest is what boxes install from,
`SHA256SUMS` what people check a download with.

The Android app (AP MobileApp, Block 4) is built by build.yml's job of its own,
"Android app", for a version tag, for the devel build and for the nightly build,
unsigned, attested and handed over as the artifact `release-app`,
apart from `release`, whose files `sign` publishes as they are;
a rolling build's APK is the nightly app's, `massimo-android-devel-unsigned.apk`
or `massimo-android-nightly-unsigned.apk` for its build,
at a version that is `packaging/version.sh`'s name for the commit with
`packaging/app-version.sh describe`'s versionCode,
both functions of the commit alone, so that the devel and the nightly build of
one commit make the same version (AP MobileApp, Block 24).
The job runs beside the binaries' job for every push of `main` that builds,
the failing ones too, as the binaries do, and the run throws both away.
It sets up Go, without a cache as the binaries' job does,
and Gradle builds the connect page's bundle itself (AP Dropdowns,
Block 6).
A tag's `app/version.json` must name the tag with the tag's versionCode
(`packaging/app-version.sh check <tag>`), which `make release` wrote:
`app-version.sh release` asks for the code first,
`write` puts the file in the working tree just before the cut,
`changelog.sh cut` commits it in the release commit as the changelog's manifest
(`GUIDELINES/config.ini`), and `check` holds it to the tag before the push.
The versionCode is `MMmmPPbbbb`: the major (at most 20, Play's limit),
the minor and the patch (at most 99),
and the commits since the version's first tag (at most 9999),
the labels without digits of their own (owner, 2026-11-17, D21-A):
`v0.16.0-alpha.1` is 16000000, a build 227 commits on 16000227.
The job's failure fails no release (`continue-on-error`);
the signing jobs then say that the release carries no app.
The add-on, Massimo Server (AP MobileApp v2.0, Block 7, D204-J),
is built by a job of its own, "Android add-on, Massimo Server" (`addon`),
for the same builds as the app's,
so that a failed `gomobile bind` never drops the app.
It binds the core with the runner image's NDK for arm64 alone
(`make APP_CORE_ANDROID_TARGETS=android/arm64 app-core-android`),
assembles `:server:assembleFossRelease` or `:server:assembleNightlyRelease`
by the kind of the build, at the app's version,
holds the APK to native libraries of arm64-v8a alone,
`libgojni.so` among them (`packaging/app-libs.sh core arm64-v8a`),
and hands `massimo-server-android-unsigned.apk`
(`-devel-unsigned`, `-nightly-unsigned` for a rolling build)
over as the artifact `release-addon`, attested.
The app's job holds its APK and AAB to no library of the core
(`app-libs.sh none`).
The add-on's failure fails no release either.
For a version tag, `app-sign` ("Sign the Android app") signs the APK with
`MASSIMO_APP_KEYSTORE` and the AAB with `MASSIMO_APP_UPLOAD_KEYSTORE`
(section 5) through `packaging/app-sign.sh`,
which checks each signer against its certificate in `app/android/signing/`,
and the add-on's APK with the app signing key too,
as `massimo-server-android.apk`, in a step of its own,
so that a missing one leaves the other, with a warning,
and a failed signing of the add-on the app;
it hands them on as the artifact `app-signed`;
`app-publish` ("Publish the Android app") waits for `sign` and `app-sign`
(`packaging/wait-for-job.sh`),
checks the published `SHA256SUMS.sig` against the release key,
adds a line for each file of the app and of the add-on,
dropping an older line of the same name alone,
signs the file again,
and uploads them (`massimo-android.apk`, `massimo-android-play.aab`
and `massimo-server-android.apk`, those that are there),
then `SHA256SUMS` and its signature (D14-A, D20-A).
Both are in `signing` and start beside `sign`,
so the one approval lets them run; `app-publish` runs only sha256sum,
openssl and gh.
The devel and the nightly build's `massimo-android-devel.apk` and
`massimo-android-nightly.apk` are signed inside `rolling`,
with `MASSIMO_APP_ROLLING_KEYSTORE`, before its one publish,
and join the build's files, each with its line in `SHA256SUMS` (D18-A, D19-A,
Block 24); a fault there warns, and the build goes out without it.
The add-on's `massimo-server-android-devel.apk` and `-nightly.apk`
are signed with the same key by a step of their own, and join them the same way.
`attest`, without a key, then attests the files signed in the run
with the `SHA256SUMS` that names them,
for which ci.yml's and nightly.yml's Release grant `attestations`.
The signed manifest names no app or add-on file: boxes do not install them.
Without a key's secrets or its certificate a step warns
and the release carries no app and no add-on;
the owner makes the keys (`app/README.md`).

For a version tag the project's own F-Droid repository is made in two jobs (AP
MobileApp, Block 23; packaging/README.md, "The F-Droid repository"),
the first without a key and the second without fdroidserver:
`fdroid-index` ("Index the F-Droid repository") installs fdroidserver from
`packaging/fdroid/requirements.txt` with its hashes into a virtual environment
and runs `packaging/fdroid/publish.sh`,
which takes the APKs of the releases that D176-E's rule keeps,
checks each against its release's signed `SHA256SUMS`,
and writes the unsigned index; it has no environment and no secret,
and hands the repository on as the artifact `fdroid-index` (one day).
It follows `app-publish` with `needs`
and `if: !cancelled() && needs.app-publish.result == 'success'`,
and does not start beside the signing jobs under their approval:
a job without an environment that waited inside for one of `signing`
(`packaging/wait-for-job.sh`) would poll from the start of the run,
before anyone has approved it.
Its failure fails no release (`continue-on-error`): nothing depends on it
but the next job and the site.
`fdroid-sign` ("Sign the F-Droid repository") is in `signing` with
`MASSIMO_FDROID_KEYSTORE` (section 5),
starts beside `sign` under the one approval and waits inside for "Index the
F-Droid repository" (`packaging/wait-for-job.sh`, 3600 s, `actions: read`);
where that job did not succeed, or its artifact is not to be downloaded
(the download is `continue-on-error`, whatever the wait says of a job that is),
it warns and signs nothing.
`packaging/fdroid/sign.sh` refuses a keystore whose certificate is
not `app/android/signing/fdroid-cert.pem`,
fetches every release's `SHA256SUMS` again and verifies it with the release key,
holds the index to the APK list, and signs `entry.jar` and `index-v1.jar`;
a refusal fails the job.
It also holds the index's timestamps to 7 days into the past and 1 hour into the future.
The job takes an index that is at most about an hour old,
since it waits for "Index the F-Droid repository" for 3600 s at most;
the one late case is the signing job run again alone,
which takes the same artifact (kept one day):
within the day it signs the same index again,
after it the download fails and the job ends green with the warning and signs nothing.
To get an index then, re-run "Index the F-Droid repository" on its own,
then "Sign the F-Droid repository";
the repository goes online with the next deploy of another commit,
since Pages keeps the first deploy of a commit.
The signed index goes onto the release as `massimo-fdroid-index.tar.gz`
(`gh release upload --clobber`, `contents: write`),
from which `site` takes the repository: no artifact is handed to it.
Without the key's two secrets or without the certificate it warns and signs nothing,
as `app-sign` does.

The rolling F-Droid repository, the nightly app's, is made the same way
in two jobs after `rolling`
(AP MobileApp, Block 24; packaging/README.md, "The rolling F-Droid repository"),
for a devel or a nightly build that `rolling` published.
Both have the condition
`!cancelled() && (inputs.kind == 'devel' || inputs.kind == 'nightly')
&& needs.rolling.result == 'success' && needs.rolling.outputs.published == 'true'`.
`rolling` runs for those two kinds alone,
and sets `published` only where its Publish step made or moved the release,
so that a run which found a newer build there,
a `rolling` that failed and a release run leave the repository to another run's jobs.
`fdroid-rolling-index` ("Index the rolling F-Droid repository", `needs: rolling`)
has no environment and no secret and the token `contents: read`.
It runs `packaging/fdroid/publish.sh --kind rolling`,
as `fdroid-index` runs the numbered one,
on the releases `release/nightly` and `release/devel`,
and hands the repository on as the artifact `fdroid-rolling-index` (one day),
the APKs in it:
a rolling release's assets are replaced by the next build,
so that no address of one stays good.
Its failure fails no run (`continue-on-error`),
and without `app/android/signing/fdroid-rolling-cert.pem` it makes nothing.
`fdroid-rolling-sign` ("Sign the rolling F-Droid repository",
`needs: [ rolling, fdroid-rolling-index ]`)
is in `signing-rolling` with `MASSIMO_FDROID_ROLLING_KEYSTORE` (section 5)
and the token `contents: write`, and has no `actions: read`.
It waits for nothing by polling,
because `signing-rolling` has no required reviewers:
`packaging/wait-for-job.sh` serves the one approval of `signing`.
Its condition ignores the index job's result,
so that an index job that failed or was skipped
leaves it to warn that there is no artifact and sign nothing.
`concurrency: group: fdroid-rolling, cancel-in-progress: false` is on this job alone:
GitHub keeps one waiting job per group and cancels an older one for a newer,
so that a group over `rolling` as well could cancel a nightly build's publishing
for a devel build's.
A signing that is cancelled while it waits leaves its index to the next run's,
which is made from the releases as they are.
`packaging/fdroid/sign.sh --kind rolling` trusts nothing of the first job:
each APK against the list, its package, its one signer `rolling-cert.pem`,
its versionCode and versionName, `choose-rolling.sh`'s rule and the index,
then the releases as they are now against their signed `SHA256SUMS`.
It tells two things apart.
A TAMPER, which no honest run makes, fails the job:
an APK, a sum, a signer or a field that is not right,
a `SHA256SUMS` the rolling key did not sign,
a keystore that is not the committed certificate's,
a key, certificate or release key of the numbered repository,
or a certificate issued again over one of their keys,
and an index that is not the releases' with no release file newer than it.
A DRIFT, which is only that the releases moved on since the index was made, warns,
signs nothing and ends with status 0.
Two rules keep the one from passing for the other.
The releases moved on only where one of their files,
a `SHA256SUMS` or an APK of either release,
is newer than the index's own timestamp (`entry.json`'s) less ten minutes for the clocks.
Where none is, the releases are what they were when the index was made,
and an index that does not hold what they carry is a tamper
however genuine each of its builds is:
an older build, the devel build alone while the nightly's is live, a build dropped.
And the other flavour's `rolling` job replaces the files of its release one by one,
outside this job's group,
so that a read can meet a release half replaced
(the new APK with the old `SHA256SUMS`, the new `SHA256SUMS` with the old signature).
A check of the releases that fails is made again once,
after `FDROID_RACE_WAIT` seconds (60),
and fails the job only where it fails again
with the files of the two releases (name, id and time of each)
unchanged since before the first read;
where it passes the second time, or the files changed, it is a drift.
The step reports `signed` only where `sign.sh` wrote the index file,
so that a drift attaches nothing.
The index goes onto the run's own release, `release/devel` or `release/nightly`,
as `massimo-fdroid-rolling-index.tar.gz` (`gh release upload --clobber`),
where `rolling`'s Publish keeps it among the files it does not delete.
The keystore secret is decoded into a directory of its own that the step removes,
and its base64 form is dropped from the environment once decoded,
so that `sign.sh` and the programs it starts do not have it;
the password reaches `sign.sh` as `FDROID_KS_PASS`,
which `sign.sh` takes out of its environment at once.
The numbered repository's job, `fdroid-sign`, is as it was,
and keeps the base64 form in its environment.
`packaging/rolling_fdroid_test.go` evaluates both conditions
(the kind, `rolling`'s result and output, a cancelled run)
and reads the wiring:
`needs`, the environment, the group on the signing job and on no other,
the permissions, the two secrets read by the signing step and by no other,
the artifact's name, the scripts' `--kind rolling`,
and the job `site`'s `needs` and its condition.
It runs the signing steps against a stub `sign.sh` for a signing, a drift and a tamper,
and the stub fails where the keystore's base64 form is in its environment.

Known limits of the rolling repository, as built:

- A numbered release cut from `maint/0.18` or `maint/0.17` deploys the site
  from that line's own tree, which has no rolling support,
  so that the rolling repository and its page are off the site
  until the next devel or nightly run on `main` deploys it again.
  The repository's files on GitHub are untouched in the meantime,
  and F-Droid's app keeps the last index it has.
- A signing job still pending in the group `fdroid-rolling`
  is cancelled where a newer one queues,
  since GitHub keeps one waiting job per group;
  the run can show it as cancelled,
  and the next run's index holds both releases.
- The numbered site stays byte for byte the numbered one in `/fdroid/`
  and in the repository's files.
  The install overview's page carries one sentence about the rolling repository's certificate
  even where the site has no rolling repository.
- Block 23's gaps are open still:
  the index's `minSdkVersion`, `maxSdkVersion`, permissions, `nativecode` and `added`
  are not compared with the APK;
  an index of an older genuine pair of builds is refused as a tamper
  only by the rule above, where no release file is newer than the index.

A push to `main` whose suite passed becomes the `devel` build:
the same `make build-release`,
as the version `packaging/version.sh` calls the commit:
`git describe`'s name (`v0.12.0-alpha.1-37-gabc1234`) off the nearest tag of
`packaging/line`'s own line where it has one (a release of an older line merged
upward may be nearer, and is not the base) or,
where that line has no tag and is above the nearest tag's,
the line's own (`v0.19.0-0.dev-4242-gabc1234`, build.yml's What to release),
with the flavour `devel`,
signed by `rolling` in the `signing-rolling` environment with `MASSIMO_ROLLING_KEY`,
whose public half boxes accept for `devel` and `nightly` alone,
so that a key `main` can reach signs nothing an `alpha` box takes.
It is one GitHub release, `release/devel`, a pre-release replaced in place:
the binaries, packages and sums uploaded over the old ones,
then the manifest and its signature,
so that a box reading the new manifest finds its files already there,
the tag pushed with the deploy key `ROLLING_TAG_DEPLOY_KEY`,
the notes rewritten and the files the new build lacks deleted,
but the apt suite's index and the rolling F-Droid repository's index
(`massimo-apt-index.tar.gz`, `massimo-fdroid-rolling-index.tar.gz`),
which later steps and jobs replace.
The job's output `published` is `true` where its Publish step made or moved the release,
for the jobs that follow a published build.
`GITHUB_TOKEN` moved the tag once and was refused the next time
(`Resource not accessible by integration`, 2026-11-10),
after other merges had changed `main`'s workflow files since the commit;
GitHub keeps the token from some reference updates that touch workflow files,
and a deploy key is not held to that.
Editing a release notifies no watcher, as creating one at every merge would.
Runs of `main` are never cancelled, so an older one can end last:
`meta` and `rolling` each publish only a commit after the one the release names,
and `rolling` runs one at a time per flavour.
GitHub keeps one waiting job per concurrency group,
so a newer push cancels an older push's waiting `rolling` job,
and that run reads "cancelled" though its tests passed;
the nightly build goes by the job "All tests passed", not by the run,
and dropping the rule could interleave two builds' uploads.
`rolling` also checks the flavour against the run's event,
`devel` only for a push to `main`.
The notes name the build, the commits since the previous one,
and `CHANGELOG.md`'s `[Unreleased]` as `changelog.sh preview` writes it,
once the guidelines carry that command (v4.54.0).
Once a day nightly.yml runs build.yml and release.yml for the `nightly` build,
`release/nightly`, replaced in place as `devel` is.
Its first job, What to ship (`packaging/nightly-pick.sh`),
walks `main`'s first parents from the newest,
down to the commit the nightly build carries,
and takes the first whose run of ci.yml (its push, or its tag's)
had "All tests passed" succeed,
so that a red newest commit does not cost a night whose second-last was green
(the owner's rule); it reads the runs with `actions: read`
and the Tested records with `statuses: read`,
and hands the commit to build.yml (its inputs `nightly_sha` and `nightly_site`),
whose What to release reads no runs.
Before the build, the macOS and Windows jobs run on `main`'s head (owner,
2026-11-18, AP TestSpeed, D15-B), through platforms.yml as in ci.yml,
each only where the records say it did not run for the code of the commit to ship:
a push to `main` that no runner took the job on says `false` (section 2, D16-A),
and What to ship reads the commit's record and its first parents' newest first:
`true`, or a record from before `mac=` and `win=` (every run ran both then),
passed; `false` runs the job; `unneeded` goes on to the parent,
whose code the job's is;
a commit without a record goes on where its code is its parent's (documents alone),
passed where it is a release commit whose tag's run passed,
and runs the job otherwise, as the walk's end does;
the commit the nightly build carries, or one before it, passed.
A record that cannot be read counts as none,
so that a failed request never stands for a job that passed:
`gh api` writes an HTTP error's body to stdout,
which, taken for a description, was a record from before `mac=` and `win=`.
The jobs check out what the run checks out, `main`'s head (`github.sha`),
and no commit an input or an output names:
a scheduled run holds the default branch's caches,
and CodeQL took the commit to ship, handed to platforms.yml as an input,
for cache poisoning (12 alerts on pull request #373).
So where a job is needed and the commit to ship is older than `main`'s head,
whose own suite has not passed, the night is skipped:
What to ship's summary and Platforms passed's error say so,
and a night after `main`'s head passes ships.
The build waits for Platforms passed, which fails where Platforms did not pass:
the night is then skipped, the site's deploy with it,
after Retry ran a job no runner took again,
at most twice, about 20 minutes apart (section 2).
By hand, `-f dry_run=true` decides and runs the jobs it asks for and ships nothing,
and `-f platforms=true` runs both on `main`'s head whatever the records say:
together they try Platforms, and Retry where no runner came, without a release.
`rolling` takes `nightly` only from the schedule or by hand on `main`.
Where `main`'s head is a release commit, its version tag at it,
the nightly build builds nothing and deploys no site,
by What to ship's output `site`, `meta`'s and release.yml's input (D55-A):
the tag's run deploys the same commit,
and Pages keeps the first deploy of a commit.
On 2026-11-11 the nightly build started while the release of v0.14.0-alpha.1
waited for its approval, deployed the site with the index of the release before,
and the release's own deploy of the commit reported success and changed nothing,
so that apt did not offer the release until a nightly build of the next commit.
The rolling builds' tags are no versions,
so every `git describe` asks for the version tags alone
(`--match 'v[0-9]*.[0-9]*.[0-9]*'`):
the Makefile's `VERSION` and `FLAVOUR`, `make release`'s check,
and `meta`'s.
Without it, on 2026-11-10 every commit after the first `release/devel` described
as `release/devel-1-g…`, which `make packages` could not name a package by.
A version tag has the full shape, `vX.Y.Z` or `vX.Y.Z-<label>.N`,
and is matched by it, never by `v*` (D43-A, 2026-11-12),
so that a tag such as `verification-test` or `v1.2` is never a release:
a glob, an environment's or a ruleset's rule as `v[0-9]*.[0-9]*.[0-9]*`,
a regular expression as `^v[0-9]+\.[0-9]+\.[0-9]+(-[a-z][a-z0-9]*\.[0-9]+)?$`,
and ci.yml's trigger as `v[0-9]+.[0-9]+.[0-9]+` and `v[0-9]+.[0-9]+.[0-9]+-*`.
A glob cannot refuse a label without its number (`v1.2.3-rc`);
`meta` stops a push of one, since it names no flavour.
A rolling tag moves, so nothing fetches it unforced:
`git fetch --tags` refuses to move a checkout's older copy of one
("would clobber existing tag", 2026-11-10).
`make release` fetches `main` and the version tags alone (`refs/tags/v*`,
the one loose pattern: a refspec allows a single `*` and no class,
and every match after the fetch is strict),
and `git fetch --force origin 'refs/tags/release/*:refs/tags/release/*'`
brings a checkout's own copies up to date.
`packaging/apt/publish.sh` leaves the rolling releases out:
their packages' versions do not sort yet (AptUpdate's DebVersion).
Every release below 1.0.0 is a pre-release on GitHub.
The boxes on the alpha channel (the Raspberry Pi) take a release through
`massimo update` or the web UI;
nothing in CI touches them.
The Homebrew formula is pushed from the same run:
release.yml's `homebrew` job calls publish.yml,
which pushes it once `sign` has published the release.
publish.yml does not listen for `release: published` itself,
because the release is created with the run's own `GITHUB_TOKEN`,
and GitHub starts no workflow for an event that token causes
(only `workflow_dispatch` and `repository_dispatch` are exempt):
until this was moved, the tap was never updated and nothing said so.
A release published before the tap existed gets its formula by hand,
`gh workflow run publish.yml --ref <tag> -f tag=<tag>`,
on the tag since the `signing` environment admits version tags alone,
which renders the formula from the tag's own template
and changes nothing when the tap holds it already.
A release also carries a Debian package per architecture,
and once the apt key is set the `apt-build` job rebuilds the apt repository from
the newest ten releases of every channel (`packaging/apt/publish.sh`,
one suite per channel) and attaches its signed index to the release,
from which `site` takes the repository.
A release asks for the owner's approval once (D57-A, 2026-11-11).
`sign`, `apt-build`, `fdroid-sign` and publish.yml's job each hold a key of `signing`,
and one review lets every job of the run waiting on it then run,
so they start together.
The others wait for "Sign and publish" to succeed (`fdroid-sign`,
for "Index the F-Droid repository", which itself follows `app-publish`),
and stop when it ended otherwise (`packaging/wait-for-job.sh`);
reading the run's jobs takes `actions: read`,
which ci.yml's and nightly.yml's `release` jobs grant.
A listing of them that fails, as at an HTTP 502 or a rate limit,
is asked for again at the next poll, 15 s later,
so that one such answer fails no release:
a listing that keeps failing ends the wait at its deadline, 30 minutes.
With `needs: sign` they reached the environment after it,
and GitHub asked again.
An approval cannot be handed from one job to another,
but by a custom deployment protection rule,
a GitHub App the project would host.
`site` (site.yml, `packaging/site/build.sh`; packaging/README.md, "The site")
runs at every run of release.yml,
after `sign`, `apt-build`, the F-Droid jobs
(the numbered repository's two and the rolling repository's two)
and the rolling build:
it puts the pages of `packaging/site/` at the root and the docs of every
channel under `docs/`, and deploys it to the project's GitHub Pages,
<https://massimo.metaworx.ch> by the custom domain of the repository's Pages settings
(a workflow's deployment needs no `CNAME` file),
one deploy at a time (`concurrency: pages`), none cancelled.
The Pages source must be set to GitHub Actions,
and the `github-pages` environment must allow the version tags,
`v[0-9]*.[0-9]*.[0-9]*`:
GitHub makes it allowing the default branch only,
and a release's deploy runs for its tag;
a box following a suite takes the release through `apt upgrade`.
That index is `massimo-apt-index.tar.gz` with `pool.tsv` (packaging/README.md,
"The apt repository"),
so that a deploy of the site from `main` can serve the repository without the apt key,
which stays with the tags:
every run, a release's included, takes the index made last (by the asset's time,
not the highest version),
downloads the pool by `pool.tsv` and checks every package by its sum,
and deploys nothing where no release carries one yet,
since a site without `apt/` would take the repository offline.
The F-Droid repository goes the same way,
with the other outcome where none is there:
every run, a release's included,
takes the index of the numbered release whose index was made last,
`massimo-fdroid-index.tar.gz`,
downloads each APK by its `apks.tsv` and checks it by its sum
(`--fdroid-index newest`).
`site` waits for the four F-Droid jobs and runs whatever they answer,
so that an F-Droid job that fails as a job, is skipped or signs nothing
stops no deploy of the apt repository or the docs:
the site takes the newest index there is.
A fault that `build.sh` finds in the repository is not such a failure.
`build.sh` tells the two kinds of "no index" apart by listing the releases'
assets: while none carries an index,
the site is built without `fdroid/repo/` and deployed as before,
since nothing is online to take offline; once one does,
an index that cannot be had or does not check out is exit 1,
and nothing is deployed, the apt repository and the docs with it:
that is meant, since a deploy replaces the whole site
and the repository must not go offline unseen.
What `build.sh` checks (packaging/README.md, "The F-Droid repository"):
both jars by `jarsigner -verify` and by `keytool`, whose one signer, read from
what Java verified, is the certificate `app/android/signing/fdroid-cert.pem`,
which must exist,
each jar as one plain archive (no second archive in a comment, no bytes
before the first entry, no zip64),
the JSON file in each jar against the one beside it
and nothing in the jar but one signature, named in capitals,
`index-v2.json` against the sum and the size `entry.json` names,
the files of a directory as those of the tarball, against what `sign.sh` writes,
every image against the signed index (the sum it names, or one of the two kinds
of image `fdroid update` makes besides, the launcher icon of a listed version
being a PNG of at most 2 MiB),
`apks.tsv` against the signed index (the same APKs, each once, the same sums,
each at the one address of its release's app, fetched over https),
and each APK against the sum the signed index names.
The jars are read with `jarsigner` and `keytool`, which the JDK has,
in English whatever the locale:
a site that holds the repository fails without them,
so `site.yml` puts the runner's JDK 17 on the `PATH` as the F-Droid jobs do.
The page `/fdroid/` and the home's link to it are built only where the site has
the repository, which needs the certificate.
So is the page at the repository's own address, `fdroid/repo/index.html`, which
shows a browser that opens the address a short pointer to `/fdroid/`: it is the
site's file and none of the repository's, written after the checks,
and a repository or an index that brings an `index.html` of its own is refused.
The page's QR code, `packaging/site/fdroid-qr.svg`, is committed with the certificate,
and `packaging/fdroid/test.sh`, which CI's Debian package job runs, fails
where the certificate is committed without it.
Every run of the site takes the rolling F-Droid repository the same way and no other:
site.yml passes `--fdroid-rolling-index newest` and hands over no artifact,
since `fdroid-rolling-sign` has attached the index to the build's release before `site` runs.
The index is the newer of the two rolling releases' `massimo-fdroid-rolling-index.tar.gz`,
by the asset's own time.
It is checked with the numbered repository's functions under the rolling profile:
the certificate `fdroid-rolling-cert.pem`, the package `ch.metaworx.massimo.nightly`,
and the APKs inside the tarball,
held to the signed index's sums and to `apks.tsv`, with no network.
It is served at `fdroid/rolling/repo/`, with a page at its address
and a part of the page `/fdroid/`.
The site does not read an APK's signer or versionCode:
that is the signing job's, where `apksigner` and `aapt2` are.
The site holds each APK to the sum the signed index names and to the list.
The failure policy is the rolling apt suites', not the numbered repository's:
a fault of the rolling repository of any kind leaves `fdroid/rolling/` out
with a warning and fails nothing,
so that a faulty rolling build does not take the site offline.
Such a fault is no release or asset yet, a listing that fails, a check that fails,
no certificate yet, or no numbered repository on the site,
whose page carries the rolling one's address, fingerprints and QR code.
Its one exit 1 is the repository's own fault:
`fdroid-rolling-cert.pem` committed without `packaging/site/fdroid-rolling-qr.svg`,
which `packaging/fdroid/test-rolling-site.sh`
and `TestFDroidRollingQRCodeHoldsTheCertificatesLink` of `internal/qrcode` fail on too.
The certificate and the QR code are committed in one commit.

The repository's code reached `main` with the upward merge of `maint/0.18`
(AP MobileApp v2.0, Block 23), before the next 0.18 tag.
A deploy from `main` builds the site with `--fdroid-index newest`
and `--fdroid-rolling-index newest`,
as every run does that is no release:
the devel build, the nightly build, a push of the site's documents alone.
Once a release carries an index,
`fdroid/repo/` is the one of the numbered release whose index was made last,
as the paragraph above has it,
and the site keeps the repository.

## 7. Runner Constraints

- The Windows job's update by hand needs the alpha channel to hold a
  release the runner can download;
  the stubbed release covers the rollback without the network.
- That release may be of a newer line and migrate the store past what
  this line's build opens, so each step that installs it
  goes back with `update -rollback`, which takes the store back too.
- The service manager on Windows gives a binary that never connects 30 s
  (error 1053) before the job's own two-minute health timeout matters;
  a stand-in that exits at once fails in two seconds.
- The Windows job's stage 2 serves its releases locally,
  and the helper then stops the service within about 100 ms of the API's 202;
  so `post_update` sends the second POST, which must be refused,
  on the first's connection from the same curl (`--next`):
  a second curl process started too late once.
  The server's answer to it is less work than the helper needs before the stop,
  so the answer comes first at any runner speed.
  It can meet the helper reading the request,
  whose open handle refuses the request's rename on Windows for a few milliseconds:
  the rename is retried (`internal/update`, `renameRetrying`),
  and the answer is 409.
- The macOS job runs the LaunchDaemons as root on the runner;
  `launchctl` needs the system domain there, not a user's.
- GitHub's macOS runners are few:
  a job can wait for one and end cancelled with no runner and no step,
  after about a quarter of an hour,
  so the job runs on a pull request only where its paths changed,
  a pull request or a push to `main` it never ran on is not held by it,
  and a tag's run and the nightly run have Retry run it again (section 2, D5-A,
  D16-A).
- The macOS job's update from the API installs the newest alpha release,
  which knows no `-tls` until a release with it is cut:
  that server serves plain HTTP, the helper's `https://` health check fails,
  and the job takes its rollback branch, which it accepts.
  Once such a release is out the job takes the other branch by itself.
- `ubuntu-latest` moves to a newer Ubuntu on GitHub's schedule;
  the annotation on every run says when.
- The LAN job needs the runner's Docker with Compose v2,
  and builds the hosts' image, with avahi from Debian's packages, at each run.
- The Backup targets job needs the same,
  builds the Samba image from Debian's packages at each run,
  and pulls MinIO from `pgsty/minio`, the community's fork, pinned at a release:
  MinIO stopped publishing images of its own,
  and `minio/minio` on Docker Hub and Quay refuse an anonymous pull.
- The macOS and Windows jobs' mDNS steps need the runner's own multicast
  to come back to it (the second `serve`'s announcements reach the system's
  responder on the same machine); a runner that filters it fails the step.
- On the macOS runner, macOS's local network privacy refuses the runner's own
  processes every multicast send ("no route to host"),
  and spares launchd daemons:
  the macOS step runs its second `serve` as a launchd daemon in the system domain,
  as `massimo install` runs the service, asks `dns-sd`,
  which talks to mDNSResponder alone, and does not ask `massimo discover`,
  a process of the runner's.
  `dns-sd` is read through a pseudo-terminal of Python's:
  under `script`, what it printed was lost.
- The Debian package job's `deb-test` container has no systemd:
  the unit is enabled through deb-systemd-helper's symlinks and nothing starts.
  `deb-systemd-test` runs the cases that need one in privileged containers,
  systemd their first process, one per case,
  so that no case sees an account another left behind.
  Debian's images ship a `policy-rc.d` that refuses every start and stop,
  which the test's image takes out, as a real box has none;
  `--network none` keeps a running `serve` off the LAN and GitHub.
  v0.12.0-alpha.1's package, the last whose account was `massimo`,
  comes from its release through `gh` with the job's token.
  A build from `main` sorts before it until the next release,
  so its upgrade is a downgrade to dpkg, which runs the same scripts for it.

## 8. Dependabot and the Repository's Settings

`.github/dependabot.yml` has Dependabot propose,
once a month and in one pull request each, the Android app's in two,
the updates of the Go modules the code imports directly,
of the actions the workflows use,
of the Android app's Gradle dependencies and plugins, of actionlint,
of esbuild, which bundles the web UI's parts,
and of the TypeScript that type-checks them.
Its pull requests differ from the project's in two ways, both on purpose:

- Their commit messages, `build(deps): bump …`, carry no `Key changes:` list
  and no `Assisted-by` trailer,
  so the Guidelines job does not read them (section 4).
- They carry no `CHANGELOG.md` bullet,
  though `go.mod`, `app/**` and `.github/**` are shipped paths.
  Whoever merges one adds its updates to a bullet
  `- Dependencies updated: …` under `[Unreleased]`, Changed,
  in a commit of the project's form before the next release is cut,
  so that every release names them.

Every action is pinned to the commit of its release,
with the version as a comment (`actions/checkout@<sha> # v5.1.0`),
so that a moved tag cannot change what runs;
Dependabot updates the pin and the comment together.
A new action is pinned the same way,
its tag's commit from `gh api repos/<owner>/<repo>/git/ref/tags/<tag>`
(an annotated tag points at a tag object; its `object.sha` is the commit).
`github.com/bytemare/ksf` is indirect and replaced by `third_party/bytemare-ksf`,
so Dependabot leaves it alone until a release has the fix.

The Android app's dependencies and its Gradle plugins are pinned in its version catalogue,
`app/android/gradle/libs.versions.toml`,
and its Gradle in the committed wrapper.
The Gradle entry, for `/app/android`,
makes two pull requests (AP MobileApp, D88-A): the build's own tools,
the Gradle wrapper and the Android Gradle Plugin, and the libraries.
One pull request for all of them held a wrapper's update back behind a
library that could not build yet;
where a library needs a newer plugin, the build's pull request is merged first.
A library that asks for a newer `compileSdk` fails the job Android app at
the check of the libraries' metadata.
The level is then raised by hand, in `app/android/app/build.gradle.kts`,
together with the platform the two Android jobs look for (section 2).
The job Android app builds it, tests it and checks that the release APK
is built the same twice (section 2), as F-Droid will,
and the job Android emulator runs its instrumented tests, with the
orchestrator and UiAutomator of the same catalogue.
The emulator and the system image that job runs on are pinned in
`tools/app-emulator/pins.sh`, which no Dependabot entry reads:
they move by hand, the version, the archive's address, its size and its
SHA-1 together (`tools/app-emulator/README.md`, "Pins").

actionlint is pinned by the `tool` line of `tools/actionlint/go.mod`,
a module of its own rather than a `tool` line in massimo's `go.mod`,
so that its modules stay out of the product's module graph,
its `go-modules` group and govulncheck's scan (owner, 2026-11-12, D61-A).
Its Dependabot entry, for `/tools/actionlint`, allows
`github.com/rhysd/actionlint` by name:
the `go.mod` marks a tool's module `// indirect`,
which `dependency-type: direct` would skip.
Its pull request changes `tools/**` alone, which is not shipped,
so it needs no `CHANGELOG.md` bullet.
By hand, the update is `go get -tool github.com/rhysd/actionlint/cmd/actionlint@vX.Y.Z`
and `go mod tidy` in that directory.

esbuild is pinned in a module of its own for the same reason,
`tools/uibundle/go.mod`, the bundler's (`make ui`),
and its Dependabot entry, for `/tools/uibundle`,
allows `github.com/evanw/esbuild` by name, its own dependencies following it.
The type check's TypeScript and the hooks lint's Biome are the npm entry's,
for `/tools/ui-check`,
whose `package.json` names `typescript` and `@biomejs/biome` alone and whose
`package-lock.json` locks them (`make ui-check`).
Both pull requests change `tools/**` alone, and need no `CHANGELOG.md` bullet.
By hand: `go get github.com/evanw/esbuild@vX.Y.Z` and `go mod tidy` in `tools/uibundle`,
`npm install --save-exact --save-dev --ignore-scripts typescript@X.Y.Z`
(or `@biomejs/biome@X.Y.Z`) in `tools/ui-check`.

The repository's own security settings are the owner's,
in its Settings, and need no file here:
code scanning by CodeQL's default setup (Go, JavaScript and TypeScript,
Python, the workflows) on every push to `main`, every pull request and weekly,
secret scanning with push protection,
and Dependabot alerts and security updates.
They are on since 2026-11-08.

A code scanning alert is closed in one of two ways:

- **Fixed**, in a change of the project's form;
  the CodeQL check of its pull request shows the alert fixed there,
  and the alert closes when the change reaches `main`.
- **Dismissed** as "won't fix", with its reason as the comment,
  where the code means what it does and its own comment says why:
  `massimo update`'s health check skips verifying the certificate
  of the box's own address, which a connection to it never leaves.
  A false positive the code cannot be made plainer for is dismissed the same way,
  as "false positive".

## 9. Document Governance

- This document follows the shared governance rules in `GUIDELINES/shared/GOVERNANCE.md`.
