# NOTE CommonPasswords v1.1: how the run went

## The clause the terms leave unsettled

Have I Been Pwned's Terms of Use lift "the third-party, resale and Permitted
Purpose restrictions" for Pwned Passwords by name,
and not the one against reproducing or distributing "our Services or HIBP Data".
It is read as a rule against interfering with the service,
which a list of cut hashes inside a program does not do (AccessEnds.D29-E).
`third_party/pwned-passwords/NOTICE` quotes it.
Both pages read the same on 2026-12-09 as the plan quotes them.

## Deviations

- The list's code is in `internal/password/common.go`, not `password.go`.
- The credits' entry is `pwned-passwords`:
  a name with a space breaks `massimo credits`' table.
- `.gitignore` lets `internal/password/common.bin` through its rule for `*.bin`.
- `MASSIMO_COMMON_PASSWORDS` is exempted from the redaction of secrets,
  which its name would otherwise take it for.
- System info's warning says "common passwords are accepted",
  not that any password of the length is taken: the names are still refused.
- Where SHA-1 is not to be had (`GODEBUG=fips140=only`),
  the list counts as off, and the start warns.

## Left open

- Under `GODEBUG=fips140=only` System info's warning names the switch alone as
  the cause.
- No test takes the submit's path for a browser without `requestSubmit`.
- The server never sees a password set through OPAQUE:
  where the page goes on without the list, after 5 s or a failed fetch,
  a common password can be set (AccessEnds.D27-A, as decided).
