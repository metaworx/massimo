# AP OlderLine v1.0: Older patches reach repositories

## TL;DR

A release of an older line publishes F-Droid, apt and the site, without
taking anything newer offline.

- site: tag's workflow and tree → `main`'s (PRs #884, #882, open)
- site on an older-line release: skipped → deployed
- F-Droid on an older-line release: skipped → published
- scripts there: tag's → newest release's, at its signed commit
- apt index on a rebuild: by commit date → by asset time
- `release/<flavour>`, Homebrew: unchanged
- lines: `maint/0.18` → `main`; `maint/0.17` untouched
- needed before the next 0.18 release

### Blocks

1. Site from `main` (PRs #884, #882).
2. F-Droid and apt with the newest release's scripts.
3. apt index by asset time; site deploys for an older line.
4. Contract test and documentation.

## Analysis

- `packaging/newer-release.sh` counts any newer version tag, pre-releases
  included. Then `release.yml` makes no F-Droid repository and skips `Site`.
  apt still gets an index, online with the next site deploy.
- Both repositories list all published releases, so an older line's run
  holds the newer builds too; only its scripts and pages are older.
- Fault seen 2026-12-24: the site job of v0.18.1-alpha.1, the newest tag,
  deployed with that line's `site.yml`, and
  `fdroid/rolling/repo/` went 404.
- The scripts find keys, certificates and texts from their own location,
  so a whole second checkout is consistent; `packaging/` alone is not.
- A published release is no trust anchor: tags may be created by anything
  with `contents: write`. The release key's signature is one.
- `newest_fdroid_index` sorts by the asset's time.
  `--apt-index newest` takes `gh release list`'s order, the commit's date:
  a patch committed before a newer release and published after it
  drops out of apt on a later rebuild.
- `maint/0.17` skips its site deploy while any newer tag exists.

## Implementation Plan

### Block 1: site from `main` (PRs #884, #882)

Built; part of this plan's review.

1. `site.yml`: input `ref` for its checkout; on `main` first (PR #884),
   since GitHub refuses a run that passes an input the called workflow
   lacks.
2. `release.yml`: `Site` calls `site.yml@main` with `ref: main`.

Verification: `go test ./packaging/`, CI on both PRs; #884 merges first.
The call from a tag is first exercised by the next 0.18 release.

### Block 2: the newest release's scripts

In `apt-build`, `fdroid-index` and `fdroid-sign`:

1. Candidate: the newest release newer than `$TAG` that carries the job's
   index asset (`gh release list --limit 200`, `newer-release.sh`).
2. Verify its `massimo-release.json` with the run's own
   `internal/update/release-key.pem`; require `.tag` to match.
3. Check out its `.commit` into `newer-line/`,
   `persist-credentials: false`; name tag and commit in the job summary.
4. Run scripts, `requirements.txt` and certificate checks from there;
   `wait-for-job.sh` stays the run's own.
5. No candidate: the run's own tree. A failed listing or a bad signature
   fails the job.
6. Remove `fdroid-index`'s skip for a newer release.

Verification: workflow tests with a fake `gh`: none newer, newer, bad
signature, failed listing.

### Block 3: apt and the site

1. `packaging/site/build.sh` picks the apt index by asset time.
2. `Site` drops `newest != 'false'`; the `newest` output goes.
   The "Look for a newer release" step stays for `NEWER_OF_FLAVOUR`.

Verification: `build.sh`'s test with an older commit published later;
a workflow test of the condition.

### Block 4: contract and documentation

1. A committed list of the calls 0.18 makes (options, `FDROID`,
   `FDROID_KS_PASS`, `APT_KEY_PASSPHRASE`, output paths, build-tools
   36.0.0), tested against `main`'s scripts.
2. `packaging/README.md`: what an older line publishes; approve one
   release run at a time.

Verification: `go test ./packaging/`, `actionlint` in CI, the guidelines
check.

## Open points

- Restricting who creates `v*` tags is a repository setting of the owner's.
- First real run: the first 0.18 release after a 0.19 tag.

## Proposed commit message

For Blocks 2 to 4; Block 1's is PR #882's.

```
fix(release): An older line's release reaches F-Droid and apt

A patch of an older line made no F-Droid repository once a newer pre-release was tagged. Its repositories are now made with the newest release's scripts, at the commit its signed manifest names, and the apt index of a rebuild is the one made last.

Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- v1.0: first revision, after a review of the design.
