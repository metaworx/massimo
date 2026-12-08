# NOTE MobileApp v1.6: D132, decided and built

The owner's `EXEC as recommended` of 2026-12-08 on D132-A,
found by D131-A's review
(`wip/2026-12-08_19-58_NOTE_MobileApp_v1.6_d131_decided_and_built.md`).
It came with the word to write no NOTE for a single decision before the build:
the decision went into the PR text, and this NOTE follows at the end.
A Sonnet builder built the fix; an Opus review read it before its push.
No test ran locally; CI's run was the test.
It is one small pull request from `main`, for 0.18,
merged as #587 once its CI was green.

- D132-A as decided:
  `Sessions.look`'s error paths follow D131-A's rule.
  - Refused: forget the session only while the token is still held;
    when it is no longer held,
    answer what the last check found of the session held now.
  - Failed: remove the check's record only while the token is still held;
    the same answer.
- The review found no MUST; its five SHOULDs are all taken (below).
- One new decision is open with the owner: D133.

## D132-A: a refused or failed check of a replaced session spares the new one (#587)

- `forgetIf` returns whether it forgot, decided in its one lock step;
  its other callers (`keyOf`, `revokeWithSession`) ignore the result.
- `Refused` answers null when it forgot, else `user(s)`.
  `Failed` (any status but 200 and 401, and a 200 without a user)
  tests and removes in one lock step, with the same answer.
- `IOException` is unchanged: it writes nothing and already answers `user(s)`.
- Three JVM tests:
  - two hold a check's whoami, replace and check the session,
    then answer 401 and 500, and assert which catch ran through the log;
  - one fails a check of a session still held and finds its record removed.
    It passes on the earlier code too;
    it guards the removal that D132-A keeps.
- `FakeServer` gets `answering`, a status for one request by its line.
- docs/app.md (the `session(id, url)` row and the revoke codes paragraph)
  and a CHANGELOG fragment.
- The review confirmed that the answer changes only the list's badge,
  the Sign out line and the Store login:
  `setToken` reads only the revoked ids and `openKept` ignores the answer.
- Taken from the review:
  - a false bullet in the PR text:
    a refusal from `KeysLeft.revoke` never reaches `look`'s catch,
    because `KeysLeft` swallows it, so D131-A's known limit is unchanged;
  - `look`'s KDoc: null till the session held now is checked;
  - "failed" is any other status, not only 5xx;
  - the tests prove which catch ran;
  - the still-held failure test.

## CI

- The first run was green:
  the Android app job, the emulator suite, Vet and test, Race, armv6,
  Guidelines and CodeQL all passed.

## Found by the review, open with the owner

- **D133**, three small points outside D132-A, all in `Sessions`:
  1. In D131-A's known-limit window,
     a replacement after the held-check,
     during `learnKeyId` or `KeysLeft.revoke`,
     the check answers `me.user`, the replaced session's user,
     so the list can show the old user for the new session.
     The window is wide only when entries are left for that user.
     Fix, with no I/O under the lock:
     after the revoke, answer `me.user` only while the token is still held,
     else `user(s)`.
  2. `user(s)` reads the record under the lock but `held(s)` outside it,
     so a put between the two reads can answer the record of the session just replaced.
     The window is microseconds and older than D131.
     Fix: read both under the lock.
  3. If the list's Exit comes during the whoami,
     the `Refused` and `Failed` paths still forget the session or remove its record;
     they do not check `stopped()`, against D91-A's "writes nothing more".
     Harmless for a dead token.
     Fix: check `stopped()` first in both catches.
