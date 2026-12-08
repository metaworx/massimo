# NOTE MobileApp v1.6: D134 to D136, decided and built

The owner's `EXEC as recommended` of 2026-12-08 on D134-A,
found by D133-A's review
(`wip/2026-12-08_21-31_NOTE_MobileApp_v1.6_d133_decided_and_built.md`).
Later the same day, `EXEC as recommended` on D135-A and D136-A,
both found by D134-A's review and put to the owner at once.
The decisions went into the PR text, and this NOTE follows at the end,
at the owner's word.
A Sonnet builder built the fix; an Opus review read it before its push.
No test ran locally; CI's run was the test.
It is one pull request from `main`, for 0.18,
merged as #590 once its CI was green.

- D134-A as decided:
  once the list's Exit is pressed, the app sends nothing to a server (D91-A),
  not even in a run begun before it.
- D135-A as decided:
  a failed undo of Store login's key is noted as left, with its revoke code,
  for every failure but "already gone" (404).
- D136-A as decided:
  a session a fingerprint sign-in answered after Exit stays unrecorded;
  documented, no code.
- The review found one MUST and seven SHOULDs; all are taken (below).

## The audit

- D134 came from D133-A's review.
  At the owner's word it went to the owner at once, not at the gate,
  and a Sonnet audit looked for the same fault in the whole app,
  so that the places found could be fixed in the same run.
- Only the check and the code posts tested Exit.
  Work begun before Exit ran on to the end of its step.
- Besides D134 (the check's `learnKeyId` and `KeysLeft.revoke`),
  five places sent requests after Exit:
  - G1, Sign out of all;
  - G2, the Turn off, Remove and Forget all runs;
  - G3, the code posts for removed servers, which probe first;
  - G4, Remove's code posts;
  - G5, a fingerprint sign-in whose prompt ends at Exit,
    which still minted a session at the server and left it unrecorded: data.
- G7: the check's record write could land just after Exit (cosmetic).
- Store login (G6) and Discovery (G8) were judged not to need a fix.
  The review later found that G6 did (below).

## D134-A: nothing sent after the list's Exit (#590)

- `ServerApi.send` and `Prober.one` take the activity's Exit flag.
  Once stopped, nothing connects:
  - `ServerApi` throws `StoppedIO`, a plain `IOException`,
    never `Refused` or `Failed`;
  - `Prober` answers not ok.
- Callers see a broken connection:
  codes stay for later (`LATER`),
  and the sessions and keys left stay noted.
  Log lines say "after Exit".
- `look` tests Exit inside its record step and before `learnKeyId`.
- The Revoker's runs (Forget all, Turn off, Remove) end quietly at Exit,
  closing the fingerprint prompt's channel and opening no prompt.
  `Codes.postGone` stops before any probe.
  `Codes.removing` keeps its codes.
- Exit's own work is not gated.
  The Exit flag stays per screen,
  so the codes Exit leaves go at the next start.
- Tests:
  - `ServerApi` and `Prober` stopped;
  - a check whose list request is held when Exit comes revokes nothing;
  - Forget all asks no further server;
  - Turn off after Exit sends nothing;
  - no removed server is probed, and Remove keeps its codes;
  - a guard: no key id is learnt.
- No test reaches `look`'s two new stopped tests:
  there is no seam between the whoami's answer and them.
- docs/app.md (the `exit()` row, the checks, the section on turning logins off)
  and a CHANGELOG fragment.

## D135-A and D136-A, from the review

- The review's first run stopped on an API network error and was resumed.
- **The MUST, fixed:**
  the gate also blocked Store login's undo after Exit,
  so a key made just before Exit could stay valid at the server,
  recorded nowhere.
  Now a key whose undo cannot revoke it is noted as left with its revoke code.
  A key made after Exit is noted at once, with no prompt.
- **Seven SHOULDs, all taken:**
  - no fingerprint prompt opens in Turn off after Exit;
  - a test message that overclaimed;
  - the docs say a revoke after Exit "sends nothing more",
    and that its correct writes may still land;
  - a comment's place;
  - stale comments on who reads Exit;
  - a test comment that described a modal prompt as a seam;
  - the PR text on the untested stopped tests.
- **Nit, taken:**
  Sign out of all no longer logs "did not answer" after Exit.
- D135-A:
  - Before: a failed Store login undo was dropped silently, even without Exit,
    leaving a key valid at the server and recorded nowhere.
  - Now: any failure but "already gone" (404) notes the key as left with its code,
    so the next check revokes it.
  - Tests: a 500, a broken connection and a 404.
- D136-A:
  - A fingerprint sign-in whose request was already sent when Exit came
    can leave a session the app does not record.
    Recording it would need its id.
  - It is bounded:
    the next fingerprint sign-in with the same key ends it (D31-A),
    and Turn off, Forget all and Remove end it by revoking the key.
  - Documented in docs/app.md's "After the list's Exit"; no code.

## CI

- The first run was green:
  the Android app job, the emulator suite, Vet and test, Race, armv6,
  Guidelines and CodeQL all passed.

## Open with the owner

None from this run.
