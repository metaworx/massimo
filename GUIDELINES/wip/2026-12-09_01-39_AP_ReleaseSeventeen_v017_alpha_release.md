# AP ReleaseSeventeen v1.0: Release v0.17.0-alpha.1

## TL;DR

Release `v0.17.0-alpha.1` from `maint/0.17`, then merge it upward into `main`.

- changelog: 253 fragments → checked as the net change since `v0.16.0-alpha.1`
- cut: `make release` → store dump, release commit, signed tag, atomic push
- tag's run: pre-release, apt repository, `release/alpha`, Android app
- `main`: `merge:` of `maint/0.17`, main-only guards first

### Blocks

1. Pre-flight and changelog audit.
2. The cut.
3. The release run watched and checked.
4. The upward merge.
5. Retirement, behind its own gate.

## Discussion

The owner decided on 2026-12-09:

- **D1-A.** Nothing else lands in 0.17 first.
- **D2-A.** The agent runs the cut.
- **D3-A.** The release's commits are the ones the Makefile writes,
  with the agent's `Assisted-by` trailer.
- A sub-agent checks in Block 1 that the changelog is the net sum of the changes
  since the last release, as the guidelines ask.

## Analysis

As found on 2026-12-09:

- `maint/0.17` equals its `origin` copy, is an ancestor of `main`
  and is 1160 commits past `v0.16.0-alpha.1`.
- No version tag of 0.17 exists, and no pull request is open.
- CI on the branch's head passed.
- `make release alpha BUMP=minor DRY=1` names `v0.17.0-alpha.1`,
  versionCode 17000000, and gathers 253 fragments.
- The guidelines check passes on the branch.

The owner approves the release run once in the `signing` environment.
The release key and the signing are the owner's and CI's.

## Implementation Plan

### Block 1: Pre-flight and changelog audit

1. A sub-agent reads `CHANGELOG.d/` and the history since `v0.16.0-alpha.1`
   against `GUIDELINES/shared/COMMIT.md` §5, and reports:
   a change without a bullet;
   a bullet for something added and removed again,
   or for a defect that no release carried;
   several bullets for one area; a wrong section; a bullet no longer true.
2. A finding the rule settles is fixed in the fragments,
   in one commit on `maint/0.17`.
   One that needs the owner's judgement is gated.
3. The branch is clean and equal to `origin`,
   "All tests passed" and "Guidelines" passed on its head,
   `make release alpha BUMP=minor DRY=1` passes.

**Verification:** the guidelines check passes, and the three points of step 3 hold.

### Block 2: The cut

On `maint/0.17`:

```bash
make release alpha BUMP=minor ASSISTED_BY=claude-code:claude-sonnet-5-5
```

**Verification:** `origin` holds the branch with
`test(store): The store v0.17.0-alpha.1 writes` and the release commit,
and the signed tag `v0.17.0-alpha.1` at that commit.

### Block 3: The release run watched and checked

The tag's run is watched with `gh run watch`.

**Verification:** the run passed;
the GitHub release is a pre-release with its files, the Android app's included;
the apt repository offers the version;
`release/alpha` is at the tag's commit.

### Block 4: The upward merge

`origin/maint/0.17` is merged into `origin/main` with a `merge:` commit.
A conflict beyond the release's own files is gated.
`go test ./tools/ui-test/idioms/` and the guidelines check run before the push.

**Verification:** `main` holds the tag's commit, its CI passes,
and no released fragment is left in `CHANGELOG.d/`.

### Block 5: Retirement

On the owner's signal, on `maint/0.17`, then merged upward.

**Verification:** `GUIDELINES/shared/tools/check` passes on both branches.

## Proposed commit message

```text
chore(aps): +ReleaseSeventeen v1.0
```

## Change History

- v1.0, 2026-12-09: first revision.
