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

## Decisions not carried out in this run

- **D32-A: the clock learnt from a plain answer's `Date` is dropped for `http://`.**
  `KeyProof.note` takes the server's clock from every answer's `Date`.
  A forged `Date` at a plain address makes the phone sign a window of the
  attacker's choosing, and `t` and `d` are unsigned,
  so he can collect the signature of a window to come and replay it later with a
  token he saw.
  The decision: `note` ignores a plain origin,
  and `offsetMs` for a plain origin takes the offset of the same server's
  `https://` address, else 0.
  A phone clock over 30 seconds off, never seen at `https://`,
  then gets `clock_off` at a plain address, in words, with no self-correction.
  It is a follow-up block on `main`, not part of this merge.

## Findings left open

- **The connect page's row menu still draws the fingerprint icon for a
  home-network `http://` server.**
  `rowMenuState` in `connect.js` maps the opening rule with `plainOutside`,
  but the app's tap now opens the card with no prompt at every `http://` address.
  For the block that follows on the connect page.
