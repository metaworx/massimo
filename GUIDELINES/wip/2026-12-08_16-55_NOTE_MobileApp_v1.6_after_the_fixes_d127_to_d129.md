# NOTE MobileApp v1.6: after the fixes D127 to D129

The owner's answer at the completion gate of D127-A, D128-A and D129-A,
on 2026-12-08, was `EXEC as recommended`.
The one decision comes from D127-A's review
(`wip/2026-12-06_01-37_NOTE_MobileApp_v1.6_how_d127_to_d129_went.md`,
"Found by the reviews, open with the owner").
It is built in a small pull request of its own, from `main`, for 0.18,
by a Sonnet builder with an Opus review.
The builder runs no test locally, only what compiles or lints;
CI's run is the test.

## D130-A: no check revokes a session while its sign-out runs

D127-A ends a replaced session before the new session's check.
A check on another thread can still come between them:
a probe, a network change, the pull-down or ↻, or a second sign-in.
It revokes the sessions left by their ids (`KeysLeft.revoke`),
the old one among them, while that session's logout is in flight;
the server then refuses the logout.
D126-A's `Leaving` marks keep a code post off such a session,
but `KeysLeft` does not read them.

- `KeysLeft.revoke` skips a session left whose code is marked as leaving,
  through the same `Leaving` the code posts read.
- The session stays noted: where its logout fails, the next check revokes it.
- JVM tests: a check while a sign-out runs leaves that session alone,
  and the next check after a failed logout revokes it.

Branch `claude/mobile-revoke-skips-leaving`.
