# NOTE MobileApp v1.7: Block 22 built and merged, D161-C decided

Block 22, sessions bound to the phone, is built and merged.
The owner decided D161 on 2026-12-09 (`EXEC D161-C with 30 seconds base-tolerance`).
This NOTE carries D161-C until the plan's next revision folds it in.

## Block 22 is built and merged

- It is one pull request from `main`, for 0.19,
  merged on 2026-12-09 as #609,
  "merge(MobileApp/Block-22): A session bound to the phone answers only
  with the phone's signature".
- Its commits:
  the server's `feat(api)`, the app's two `feat(app)`,
  a merge of main,
  and three fix and test commits after CI.
- Every decision D147-E to D160-A is built as decided,
  with the changes below.

## D161-C, decided by the owner on 2026-12-09

- The question:
  how the server judges the phone's clock when one signature serves its whole window.
  Under v1.7's text the time was signed and fixed for the window,
  so a phone with an exact clock was refused from 16 s after signing.
- The options:
  - A, judge by the header's window;
  - B, the time unsigned and fresh, 15 s exact;
  - C, the phone signs by the server's clock;
  - D, B with 2 minutes.
- C as decided:
  - the phone signs the window of the server's time,
    which it estimates from each answer's `Date`;
  - the signed text is
    `"massimo key proof v1\n" ‖ purpose ‖ "\n" ‖ window ‖ "\n" ‖ key id`,
    with no time;
    this changes D151-D's signed text;
  - the header is
    `t=<server time estimated>, d=<phone's clock minus server's, logged only>, w=floor((t-30)/30), s=<signature>`,
    with `t` and `d` fresh per request;
  - the tolerance is 30 s, in place of D152-C's 15 s;
    the server takes windows cur-2 to cur,
    so a signature lives at most 90 s;
  - `401 clock_off` when `|t-now| > 30`, answered before the token is read;
    the app then learns the server's time itself over the pinned connection
    (`GET /healthz`) and retries once;
    the page never gives a time;
  - the make proof travels in the body, as `bind_proof`;
  - a reverse proxy may send its own `Date`;
    `docs/reverse-proxy.md` says so.

## Settled in the build and its reviews

- A bound key, at its making and after,
  refuses an address list and the manage-users switch at any value,
  and refuses a new secret (D156-C).
- `login.keep` is refused while a bound login is kept;
  renewing is Turn off, then Store login.
- On a rebind (D155-C) the keep switch is honoured:
  off turns the old login off and ends its key by its revoke code.
  The page's `login.off()` acts only in that case, with a session held.
- A locked phone (Android 9+, `setUnlockedDeviceRequired`)
  fails a request locally and never ends the login.
  Only a lost key does (D153-C).
  A request of a bound session is never sent unsigned.
- The hide's keepalive (KeyLife D38-A's password-mark DELETE)
  goes signed with the previous window's proof while the server still takes it,
  and unsigned for a login that is not bound.
- The store migration is `0200_token_bind`,
  a number given by the release session.
- `key_address_refused` is withdrawn:
  a list now answers `401 token_wrong` (D150-F),
  with a Changed bullet for 0.19.

## Open with the owner

- The phone check, with the next nightly build, at two servers A and B:
  1. At A, Turn off, then Store login:
     the Login section says "Bound to this phone",
     and My profile's key row says "bound to its phone".
  2. Wi-Fi off, mobile data on, A's page open:
     the page goes on, and nothing is asked.
  3. A copy: the session's token read from the WebView on the PC,
     then a request with it by `curl`, answered `401`.
     My profile's row shows the PC's address and the time.
  4. The phone's clock set 3 minutes off by hand:
     the page goes on (D161-C).
     Then set it right again.
  5. The phone locked with A's page open for over a minute, then unlocked:
     the login stays.
  6. At B, a login kept before the update:
     at its first use the password is asked once,
     then the Login section says "Bound to this phone".
     B's audit shows the old key revoked.
  7. A server older than the block:
     Store login keeps the login and says "This server cannot bind the login".
  8. The screen lock turned off and on again:
     A's login is gone;
     a password sign-in plus Store login bind it anew.
  9. `ask` at `start`, then at `logout`:
     the prompt comes at each start as chosen,
     and the binding asks nothing more.
- The plan's Block 22 text and the decisions are folded in at the next revision.
  This NOTE carries D161-C until then.
- The next free number is D162.
