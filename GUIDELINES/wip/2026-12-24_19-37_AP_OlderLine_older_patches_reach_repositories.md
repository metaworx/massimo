# AP OlderLine v1.1: Older patches reach repositories

## TL;DR

A release of an older line publishes F-Droid, apt and the site, without
taking anything newer offline, and `main` cannot break that line's runs
unnoticed.

- site: tag's workflow and tree → `main`'s (PRs #884, #882, open)
- F-Droid and site on an older-line release: skipped → published
- scripts there: tag's → newest release's, at its signed commit
- newer release without an index: F-Droid skips, apt fails
- apt: index picked by asset time; overlapping runs fail, not overwrite
- `site.yml` on `main`: guarded interface for 0.18
- `release/<flavour>`, Homebrew: unchanged; `maint/0.17`: untouched
- all on `main` before the next 0.18 tag

### Blocks

1. Site from `main` (PRs #884, #882).
2. Choosing the newer release's scripts.
3. apt: asset time and overlapping runs; site for an older line.
4. Contract tests and documentation.

## Analysis

- `packaging/newer-release.sh` counts any newer version tag, pre-releases
  included. Then `release.yml` makes no F-Droid repository and skips `Site`.
  apt still gets an index, online with the next site deploy.
- Both repositories list all published releases, so an older line's run
  holds the newer builds too; only its scripts and pages are older.
- Fault seen 2026-12-24: the site job of v0.18.1-alpha.1 deployed with that
  line's `site.yml`, and `fdroid/rolling/repo/` went 404.
- GitHub refuses a whole run whose call passes an input, or grants less
  than the permissions, that the called workflow has:
  `main`'s `site.yml` is an interface of 0.18.
- The scripts find keys, certificates and texts from their own location,
  so a whole second checkout is consistent; `packaging/` alone is not.
- A published release is no trust anchor: anything with `contents: write`
  may create a tag. The release key's signature is one.
- `newest_fdroid_index` sorts by the asset's time.
  `--apt-index newest` takes the commit's date: a patch committed before a
  newer release and published after it drops out of apt on a rebuild.
- `apt/publish.sh` lists the releases once; a run that lists before another
  publishes and attaches after it writes a newer-looking, older index.
  F-Droid is safe: `sign.sh` lists again and refuses a mismatch.
- `maint/0.17` skips its site deploy while any newer tag exists.

## Implementation Plan

Branch: `maint/0.18`, merged up to `main` with each pull request.
A change to `build.sh` or `site.yml` acts only once it is on `main`.

### Block 1: site from `main` (PRs #884, #882)

1. `site.yml`: input `ref` for its checkout; on `main` first (#884).
2. `release.yml`: `Site` calls `site.yml@main` with `ref: main` (#882).
3. Upward merge of #882: correct `packaging/README.md` on `main`, which
   says a 0.18 release deploys its own tree.

`site.yml@main` is fixed when the run starts, `ref: main` when the job
runs; the next deploy from `main` repairs a difference.

Verification: `go test ./packaging/`; CI on both pull requests.
The call from a tag is first exercised by the next 0.18 release.

### Block 2: choosing the newer release's scripts

One script, used by `apt-build`, `fdroid-index` and `fdroid-sign`, each
after its `wait-for-job.sh`:

1. List with `gh api --paginate`; a failed listing fails.
2. No newer numbered release: the run's own tree.
3. Else the newest newer release that carries the job's index asset.
   None carries it: F-Droid skips with a warning, apt fails.
4. Verify its `massimo-release.json` with the run's own
   `internal/update/release-key.pem`; require `.tag` to match and `.commit`
   to be 40 hex characters.
5. Check out that commit into `newer-line/`, `persist-credentials: false`;
   name tag and commit in the job summary.
6. Scripts, `requirements.txt` and certificate checks come from there;
   `wait-for-job.sh` stays the run's own.
7. `fdroid-index` records its commit in its artifact; `fdroid-sign` chooses
   and verifies for itself and fails where they differ, outside its
   `continue-on-error` steps.
8. Remove `fdroid-index`'s skip for a newer release.

Verification: tests with a fake `gh api`: none newer; newer; newer without
asset; wrong `.tag`; missing or bad signature; bad `.commit`; failed
listing; the two F-Droid jobs disagreeing; script, certificate and
requirements paths under `newer-line/`.

### Block 3: apt and the site

1. `packaging/site/build.sh` picks the apt index by asset time;
   a failed listing exits 1, "no release carries one" stays exit 3.
2. `apt-build` lists the numbered releases again before attaching the
   index, and fails if the set changed.
3. `Site` drops `newest != 'false'`; the `newest` output goes.
   The "Look for a newer release" step stays for `NEWER_OF_FLAVOUR`.

Verification: `packaging/apt/test.sh`'s stub extended to `gh api` and to
one index per tag; an older commit published later; a release appearing
during the run; a workflow test of the condition.

### Block 4: contract tests and documentation

1. On `main`, a committed list of what 0.18 relies on, tested there:
   - `site.yml`: inputs `ref`, `apt-artifact`, `fdroid-artifact`, no new
     required one, jobs within `contents: read`, `pages: write`,
     `id-token: write`;
   - scripts: the options 0.18 passes; `GH_TOKEN`, `FDROID`,
     `FDROID_KS_PASS`, `APT_KEY_PASSPHRASE`, `ANDROID_HOME`; JDK 17,
     build-tools 36.0.0, `apt-ftparchive`, the imported gpg key, Go;
     outputs `site/apt`, `fdroid-out`, `fdroid-signed/fdroid/repo`.
2. `site.yml`'s header and `packaging/README.md`: an input is added on
   `main` before a caller passes it.
3. Correct what becomes false: `README.md`, `packaging/README.md`,
   `release.yml`'s comments and notice, `newer-release.sh`'s header.
   Say to approve one release run at a time.

Verification: `go test ./packaging/`, `actionlint` in CI, the guidelines
check.

## Open points

- Restricting who creates `v*` tags is a repository setting of the owner's.
- First real run: the first 0.18 release after a 0.19 tag.

## Proposed commit message

For Blocks 2 to 4; Block 1's are its pull requests'.

```
fix(release): An older line's release reaches F-Droid and apt

A patch of an older line made no F-Droid repository once a newer pre-release was tagged. Its repositories are now made with the newest release's scripts, at the commit its signed manifest names, and the apt index of a rebuild is the one made last.

Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- v1.1: a review of the plan and Block 1: `site.yml` as an interface with
  its test; newer release without an index; overlapping apt runs; one
  selection script, chosen after the wait; test stubs; merge order.
- v1.0: first revision, after a review of the design.
