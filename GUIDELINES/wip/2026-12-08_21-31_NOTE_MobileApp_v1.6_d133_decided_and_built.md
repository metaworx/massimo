# NOTE MobileApp v1.6: D133, decided and built

The owner's `EXEC as recommended` of 2026-12-08 on D133-A,
found by D132-A's review
(`wip/2026-12-08_20-55_NOTE_MobileApp_v1.6_d132_decided_and_built.md`).
It came with the word to write no NOTE for a single decision before the build:
the decision went into the PR text, and this NOTE follows at the end.
A Sonnet builder built the fix; an Opus review read it before its push.
No test ran locally; CI's run was the test.
It is one small pull request from `main`, for 0.18,
merged as #588 once its CI was green.

- D133-A as decided:
  three small points in `Sessions`.
  1. After `KeysLeft.revoke`,
     `look` answers `me.user` only while the token is held, else `user(s)`.
  2. `user(s)` reads the record and the held token under one lock.
  3. `look`'s `Refused` and `Failed` catches write nothing after the list's Exit (D91-A)
     and answer null.
- The review found no MUST; its five SHOULDs are all taken (below).
- One new decision is open with the owner: D134.

## D133-A: no replaced user after a check's revoke, nothing written after Exit (#588)

- `look` runs the revoke first, outside the lock,
  then answers `me.user` only while the token is still held, else `user(s)`.
  A session replaced or forgotten during the revoke
  is never answered as the replaced user.
  The revoked ids stay as returned.
- `user(s)` reads both values under the `checked` lock.
  The review found no deadlock risk:
  the order checked, then LoginStore, keeper and TokenStore,
  is already used under that lock in four places, and nothing calls back.
- The `Refused` and `Failed` catches test `stopped()` first.
  Once stopped, they forget and remove nothing and answer null.
  The `Failed` log line still goes to logcat.
  `IOException` needs nothing.
- A refusal after Exit leaves the dead sealed token for the next start.
  Its list check forgets it, with no logout and no `unended` entry,
  as D91-A means ("as a swipe does").
- Three JVM tests, each failing on the earlier code:
  - a check whose session is replaced while `KeysLeft` holds the user's list request
    answers null, not "anna", and its revoked ids stay as returned;
  - a refusal (401) after Exit forgets nothing;
  - a failure (500) after Exit removes no record.
- No test for point 2: there is no seam between the two reads.
- docs/app.md (the `session(id, url)` row and the revoke codes paragraph)
  and a CHANGELOG fragment.
- Taken from the review:
  - the revoke test pins the revoked ids,
    with a comment that the fake keeps a logged-out session alive;
  - two wrong or garbled sentences in the PR text;
  - the commit summary, which was wrong for Exit;
  - "replaced or forgotten" in the docs and the KDoc.

## CI

- The first run was green:
  the Android app job, the emulator suite, Vet and test, Race, armv6,
  Guidelines and CodeQL all passed.

## Found by the review, open with the owner

- **D134**, a check's revoke ignores Exit.
  `look` tests `stopped()` before two steps that still run after an Exit:
  - `learnKeyId`, which writes logins;
  - `KeysLeft.revoke`, which sends the list and each revoke
    and writes the revoked and ended records.
    `KeysLeft` has no `stopped`.
- So an Exit in that window lets requests go out and writes land,
  against D91-A and docs/app.md's `exit()` row ("sends nothing to a server from then on").
  The data stays right; only the "nothing sent" promise breaks.
  The gap dates from D91-A.
- At the owner's word, D134 went to the owner at once, not at the gate,
  and a Sonnet audit looked for the same fault in the whole app.
  Only the check and the code posts test Exit;
  five more places send requests after it:
  Sign out of all, the Turn off, Remove and Forget all runs,
  the code posts for removed servers (probes first) and Remove's code posts.
  A sign-in by fingerprint whose prompt ends at Exit still makes a session at the server
  and leaves it with no record, the one place where data goes wrong.
  Store login (its prompt blocks Exit) and Discovery (no server) are left alone.
- Recommended: one gate where every request goes out,
  `ServerApi.send` and `Prober.one`, given the Exit,
  seen by its callers as a broken connection;
  `look` tests Exit before `learnKeyId` and inside its record step;
  the Forget all and code-post loops end quietly at Exit.
  Exit's own work and its records stay ungated.
