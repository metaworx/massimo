# NOTE MobileApp v1.6: how D130 went

The owner's `EXEC as recommended` of 2026-12-08 on D130-A
(`wip/2026-12-08_16-55_NOTE_MobileApp_v1.6_after_the_fixes_d127_to_d129.md`).
A Sonnet builder built the fix; an Opus review read it before its push.
No test ran locally; CI's run was the test.
It is one small pull request from `main`, for 0.18,
merged as #580 once its CI was green.

- The review found no MUST; its six SHOULDs are all taken (below).
- One failure in CI came from `main`, not from the fix;
  it is fixed in #582 (below).
- One new decision is open with the owner: D131.

## D130-A: a check skips a session whose sign-out runs (#580)

- `KeysLeft` takes the process's shared `Leaving`,
  the same instance as `Sessions` and `Codes`.
- `revoke` skips a session left whose code is marked as leaving.
  The entry stays noted,
  so the next check revokes it where the logout failed.
- Keys left need no such rule:
  `Leaving.add` takes a session's code alone (`Sessions.put`, `signOutWith`,
  `signOutAll`), and Turn off's pending key codes are never marked.
- The review: no window remains between the mark's check and the revoke.
  The check reads the store before it asks `Leaving`,
  and a running sign-out marks before it notes.
  So if the code is not marked, that logout has already answered.
- Known limit, not fixed: a session with no code
  (a held record from before D112-A that no check has seen) is never marked,
  as for `Codes`.
- Taken from the review:
  - a test with a real sign-out running:
    a second fake server answers the check made while the first holds the logout;
  - SessionsTest's `held` and `racing` helpers share one `Checks`,
    so D127-A's tests run under D130-A's rule;
  - two comments corrected (`KeysLeft`, the `Leaving` KDoc);
  - docs/app.md's `session(id, url)` and `unended` rows name the new exception;
  - the CHANGELOG wording.
- CI's Android app job and emulator suite passed on the first run.

## CI and main

- The first run failed only `TestOldIdioms`,
  in "Vet and test" and in the armv6 job.
- The cause was on `main`, from maint/0.17:
  "fix(ui): The log shown before who is in is known gets its who choice"
  set a literal 5000 ms timeout in `tools/ui-test/test_log_updates.py`.
  maint/0.17 lacks the literal-timeout rule; `main` gained it on 2026-12-05.
  The upward merge with SteadyTests Block 63 (#578) brought the line onto `main`.
- At the owner's word, the failure went to the session that owns the code,
  "Fix flaky tests" (AP SteadyTests).
  It removed the line in #582.
- `main` was then merged into the branch,
  and that run was green, CodeQL included.

## Found by the review, open with the owner

- **D131**, from the review:
  a check whose session a `put` replaced while the check was running
  goes on to `KeysLeft.revoke` with the old token (Sessions.kt around 281-289).
  That token's logout may be in flight,
  so the check's own list or revoke request can be refused with 401.
  It cannot refuse the logout, since the old token's id is the token in use.
  One line would close it:
  return before the revoke when the held session is no longer the token the check used.
