# NOTE ServerTrust v1.1: block 1 on main

Block 1, "The app sends nothing by itself over plain HTTP",
reaches `main` with the upward merge of `maint/0.18`.
Where `main`'s code made the block's wording differ, or a decision waits
for its own block, this NOTE holds it.
The deviations the block already had on `maint/0.18` stay in the NOTE
"NOTE ServerTrust v1.1: block 1 plain http deviations".

## Deviations

- **D31-A (the owner's):
  a bound login's proof goes over plain HTTP for the user's own acts.**
  Block 1's bullet that the app "attaches no key proof over plain" is read as
  "by itself".
  That holds after Block 1:
  the app contacts a plain address only on the user's own act (a tap,
  `setToken`, sign-out, Remove).
  On `main`, a bound login's proof is attached to those requests
  and to the page's `proof()` call as at any other address, and is not withheld.
  What never goes over plain HTTP is the kept key's secret:
  `Origins.keyAllowed` stays the one rule for it, and no key is made there.
  The plan's wording stays as written until a revision.

- **The `plainOutside` uses of `main` became `keyAllowed`.**
  `main`'s Bridge asked `Origins.plainOutside` where the key is meant:
  `login.status`'s `plain` and `rebind`, `login.off`,
  the tap rule (a trade owed and the card),
  `open`'s `rebind` and `owes` (Open at start's trade).
  After the merge they ask `!Origins.keyAllowed`,
  so that a home-network `http://` server with an old login offers no rebind
  that `keep` would then refuse.
  `proofAt` (the password's proof) and the connect page's "not encrypted" badge keep
  `plainOutside`, as Block 1 decided.
  The connect page's row menu follows `plainHTTP`, the page's twin of `keyAllowed`,
  so that its Open icon matches what the tap does.

- **D32-A (the owner's):
  the clock of a plain answer's `Date` is not learnt.**
  Block 1's bullet on `KeyProof.note`,
  carried out as a follow-up on `main`, after the merge:
  `note` ignores an `http://` address,
  and `offsetMs` of one takes what was learnt
  at the same server's `https://` address, else 0.
  "The same server" is the app's entry with its `lan` and `remote`;
  where more than one entry has the `http://` address, none is taken.

## Findings left open

- **A clock over 30 seconds off is not corrected at a plain address
  where nothing was learnt at `https://`.**
  What was learnt is in memory alone, and only `ServerApi`'s answers teach it,
  not the probe's `GET /healthz`,
  so after a start of the app a home `http://` `lan` address
  may be read by the phone's own clock although the server has an `https://` one.
  The texts of `clock_off` still say "Try again",
  and the page's `proof(true)` asks `GET /healthz` there for nothing.
  docs/app.md, "The server's clock", says what the user sees.
