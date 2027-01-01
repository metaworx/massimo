# EVAL PrefsSync: a redesign of the preferences sync?

Of 2026-12-26, before the decision; D was taken (PageLeftovers.D13-D, Block 10).

For PageLeftovers.D13, on
[AP PageLeftovers v1.5](2026-12-25_05-13_AP_PageLeftovers_small_faults_of_the_page.md),
Block 9 (#1001). `ui/` is `internal/server/ui/`; line numbers are `main`'s.
Nothing was changed; the page was not run in a browser (section 6).

## 1. TL;DR

- Root cause: a save goes out under the token the page holds,
  but is judged by the user the page last read. For a moment at each sign-in
  the two are of different people, and no send checks that.
- A redesign from scratch is not warranted now: it rewrites most of about
  390 lines of code that three reviews just settled, for two rare orderings.
- Its one decisive rule fits into the present code as a small block:
  **no save goes while the page has not read who the token is** (option D).
- **Recommended: D.** It closes the remaining ordering
  and a second one that the plan names. A is sound if nothing more is wanted.

## 2. The root cause

That what waits is not bound to its user is half of it, and Block 9 mended
that half: `prefsSync.who` names whose the saves are (`ui/login.js:1097-1128`).
What is left is the other side of the comparison.
`dropOthers` compares with `state.me`, the user last read;
the server goes by `state.token`, which `apiRequest` adds (`ui/app.js`).
The card sets the token first and reads who it is after
(`ui/src/signin/Card.tsx:234-249`, `finishSignIn` and `settleSignIn`,
`ui/login.js:520-539`, `751-774`).
Until that read answers, "same user" is judged of the one who left.
The page already keeps which token `state.me` was read with (`meToken`,
`ui/login.js:80-82`, `236-241`); no save asks it.

Two further traits made each fix open the next ordering:

- A waiting save is only a key, `ui` or `schemes`. Its content is taken from
  the browser's storage as it is sent (`preferenceBody`, `:1182`),
  so a key that outlives a sign-out sends an emptied list.
- A change can wait in five places: `prefsSync.keys`, the card's `held.prefs`,
  a read under way, `heldNow`, and the browser's `massimo.held`.
  Each way out (push, hidden page, Log out, card closed, sign-in)
  moves it by its own code, so a new rule must be repeated in each.

## 3. What a redesign would be (option C)

**State.** One outbox, of one user, and one identity:

- `identity`: `{token, me}`, set as one value when `/me` answers,
  and null from the moment a token is set or dropped.
- `outbox`: `{who, base, changes, said}`: the server's last known values,
  the changes by name as `{from, to, at}`, and its own "not saved" line.

**Invariants**, for a reviewer to check:

1. A change not yet saved is in the outbox and nowhere else.
2. A save takes its token and its user from one `identity`;
   without one, nothing is sent.
3. A save goes only where `identity` is `outbox.who`.
4. Its body is `base` with `changes`, never the browser's storage.
5. At most one save of a preference is out at a time.
6. A change leaves by one of four ends: the server took it, it was judged,
   it was taken back and said, or it went with its user.

**Functions.** `note(change)`, `send()` (the only one that sends;
the push, the hidden page and Log out call it), `take(answer)` (a read: a new
`base`, the changes laid over it), `identify(me)` (keeps, judges or discards
the outbox), `keep()` and `restore()` for a page that is left.
The sign-in card would hold nothing and know nothing of settings.

**The faults**, and what makes each impossible:

| Fault | Impossible by |
|---|---|
| Hidden page loses a scheme silently | 1, 6: a failed send leaves it in the outbox |
| Scheme sent while nobody is known | 2 |
| Retry under the open card goes to another user | 2, 3: the card's time has no identity |
| Emptied schemes after a sign-out | 4, and the outbox goes with its user |
| Next user reads "Settings not saved" | the line is the outbox's, and goes with it |
| Card closed before `/me` answers (remaining) | 2: closing the card sends nothing |

Two saves of one preference that overtake each other ("Not in this plan")
would be covered too, by 5.

**A check at the server.** `PUT …/me/preferences/{key}` stores for the
session's user and cannot tell whom the page meant
(`internal/server/me_api.go:112-153`). A header naming the user,
refused with `409` where the session is another's, would stop a wrong save
whatever the page does. It is helpful, not needed, with invariant 2,
and does not help against an emptied list or a lost change.
Cost: a header and an error code in the API on a maintenance line,
its text in six languages, Go tests, `docs/api-v1.md`,
and the page's handling of the refusal.

## 4. The smaller design (option D)

Invariant 2 alone, in the present code, with the state it has:

- `whoKnown()`: true where the page holds no token, or where `state.me` is set
  and was read with the token held (`meToken`).
- `takeScheduledKey` and `flushPreferences` take nothing where it is false;
  the key stays, and the read after the sign-in judges or drops it, as now.
- The rules' save (`ui/src/notify/send.ts:131-155`) asks it too:
  it is held by the same card and has the same gap, which Block 9 leaves.
- `settleSignIn` notes the token as read where it finds the same user,
  so that a closed card does not stop that user's later saves.

With no token a save goes as today, to be refused and said.
It closes the remaining ordering and the one before it in "What stays"
(nobody known, a save due before `/me` answers), without a word to the card.
What it leaves: a same user whose card closed early has the held changes sent
at the next read of the settings, not at once.

## 5. Size and risk

| | C, redesign | D, one rule |
|---|---|---|
| Code | about 250 of 390 lines (without comments) in `login.js`, plus seams in `app.js`, `theme.js`, `notify/send.ts` | about 10 to 15 lines, comments beside |
| Tests | about 57 uses of the sync's inner names in 7 files under `tools/ui-test/`; about 10 new tests | 3 new: card closed, nobody known, a rule's save |
| Documents | `docs/ui.md` "sign-in" passage rewritten | one sentence there goes, two points of Block 9's "What stays" |
| Review | three passes again, at least | one, on the orderings |

The figures for C are estimates.

**Lines.** The fault is on `maint/0.19`, so by PageLeftovers.D1-B D lands there
and is merged through `maint/0.20`, frozen for its release, into `main`,
as Block 9 was. `login.js` differs between 0.19 and `main` by one comment only.
C should not touch a frozen line: it would go to `main` alone,
against D1-B, and 0.19 and 0.20 would keep the ordering.

**What C could break that works now:** the 12-hour and "superseded" rules
and their notice; a change refused with a `401` going back to its old value;
changes kept by an older page under `massimo.held`; a scheme sent before the
setting that chooses it; the hidden page in the app without a key proof;
a first sign-in handing the browser's settings to a server that has none.

## 6. What was tried

`login.js` alone was run in Node with stand-ins for the page and the server,
a copy as it is and copies with B and D (not in the repository):

| Ordering | Now | B | D |
|---|---|---|---|
| Card closed, another user signed in, `/me` still out | both saves go to the other user | none | none |
| Nobody known before, another signs in, `/me` out over a second | both go | both go | none |
| The same user, card not closed | sent after the read | same | same |
| The same user, card closed | sent at once | kept for the next read | kept for the next read |
| Card dismissed without a sign-in | refused and said | same | same |

This shows the logic, not the browser: D's tests still have to be written.
The rules' part of D was read in the code, not run.
Where it happens, the other user's settings and schemes on the server
are replaced as a whole. No button or key of the card closes it then,
so the first row needs a script or a future way to close the card;
the second needs a read of who is in to have failed just before.

## 7. Options for PageLeftovers.D13

- **D (recommended).** Nothing is sent while the page has not read who the token
  is: a small block on `maint/0.19`, merged up. It closes both orderings and the
  rules' gap, however a card comes to be closed.
- **A.** Leave it, named in the plan. No cost and no risk now;
  a later way to close the card would make it real, with nothing to warn of it.
- **B.** The card drops what it held when closed after a sign-in.
  As small as D, but it guards one way only: with nobody known before,
  the save still goes.
- **C.** The redesign of section 3, on `main` only. The cleanest result,
  at the price of rewriting settled code.
  Worth it once the sync must change anyway, such as for another preference.
- **E.** The server's check alone. It protects the other user's data from any
  page, but adds to the API on a maintenance line.

Why D and not C: the missing comparison is what puts one user's data into
another's account, and it costs a dozen lines. D does not gather the scattered
state: a later change of the sync can still lose a change, as Block 9's did.
