# NOTE SecondFactor v1.24: one life per code

## Finding

AP SecondFactor, retired, gave every one-time code one life of 7 days.
AP Apartments v1.6, Block 15 (D40-A), changes that rule:
each code has its own.

- Whoever makes a code for another user may ask its life,
  from 1 hour to 30 days: `POST /api/v1/users` with `one_time_code`,
  `POST …/second-factor/code` and `POST /api/v1/invitations`.
  Absent, it is 7 days, as before.
- Every code, those of a reset and of the command line included,
  ends with its account (`users.expires_at`) where that is sooner.
- A code that replaces another does not keep its life.

Single use, the 30 wrong codes that void one, and what a code asks of the
sign-in are unchanged.
`docs/api-v1.md`, "One-time codes".
