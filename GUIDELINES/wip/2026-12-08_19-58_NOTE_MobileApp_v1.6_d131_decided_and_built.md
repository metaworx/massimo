# NOTE MobileApp v1.6: D131, decided and built

The owner's `EXEC as recommended` of 2026-12-08 on D131-A,
found by D130-A's review (`wip/2026-12-08_18-14_NOTE_MobileApp_v1.6_how_d130_went.md`).
It came with the word to write no NOTE for a single decision before the build:
the decision went into the PR text, and this NOTE follows at the end.
A Sonnet builder built the fix; an Opus review read it before its push.
No test ran locally; CI's run was the test.
It is one small pull request from `main`, for 0.18,
merged as #584 once its CI was green.

- D131-A as decided:
  a check returns before `KeysLeft.revoke` when the session held
  is no longer the token the check asked with,
  so it sends no list or revoke request with a replaced token.
- The review found no MUST; its eight SHOULDs are all taken (below).
- One new decision is open with the owner: D132.

## D131-A: a check of a replaced session sends no revoke (#584)

- `Sessions.look`'s record-writing step yields whether the token is still held.
  When it is not, `look` returns right after that step,
  before `learnKeyId` and `KeysLeft.revoke`.
- Two choices of the builder's, both confirmed by the review:
  - The answer is `Look(user(s))`:
    what the last check found of the session held now (null till that one is checked),
    with no revoked ids, not the replaced session's user.
    `setToken` reads only the revoked ids and `openKept` ignores the answer;
    the list's check sets the badge, the Sign out line and the Store login
    from the answer.
    On `main`, a check in flight across a Sign out answered the signed-out user
    and put the badge back; now it answers null.
    Cost: a same-user replacement can drop the badge until the new session's check lands.
  - `learnKeyId` is skipped too:
    it learns nothing of the login from a session no longer held.
    The check of the one held now learns it.
- The JVM test
  `SessionsTest.aCheckWhoseSessionWasReplacedMeanwhileSendsNothingWithItsToken`
  holds the old token's `GET /api/v1/me` open, replaces the session, lets it go,
  and checks that the old token sent only the question and its logout,
  and that the noted session stays.
  By reading, it fails on the earlier `Sessions`.
- `FakeServer` now answers each request on its own thread,
  so a held answer no longer blocks the others.
  The review found no test that relied on one-at-a-time answers.
- docs/app.md (`session(id, url)` and the revoke codes section) and a CHANGELOG fragment.
- Taken from the review:
  - the PR text's order and two wrong reasons in it;
  - the docs row's dangling clause;
  - the revoke codes paragraph names Sign out, Turn off and Remove too;
  - the `learnKeyId` comment's reason;
  - the CHANGELOG wording;
  - a stale test comment;
  - FakeServer's pool shut down on close,
    and its DELETE check-and-add made one step;
  - the new test's `finally` and message.
- Known limit, not fixed:
  a replacement after the held-check still lets the list
  and each revoke go out with the old token.
  The only effect is a 401 on the check's own request:
  `KeysLeft` stops on a refusal without dropping an entry,
  and the old session's own id is the token in use,
  so its logout cannot be refused.
  Closing it fully would put network I/O under the lock.

## CI

- The first run was green:
  the Android app job, the emulator suite, Vet and test, Race, armv6,
  Guidelines and CodeQL all passed.
- No failure came from `main` this time.

## Found by the review, open with the owner

- **D132**, from the review, outside D131-A and older than it:
  `look`'s error paths miss the same rule (Sessions.kt around 299-306).
  - In this race the likeliest error is the old token's whoami refused (401)
    because its logout came first.
    That path answers null even when the session held now was already checked.
  - The `Failed` (5xx) path removes the check's record unconditionally,
    which can wipe the new session's record.
  - Fix: answer `user(s)` when the token is no longer held,
    and remove the record only when it still is.
