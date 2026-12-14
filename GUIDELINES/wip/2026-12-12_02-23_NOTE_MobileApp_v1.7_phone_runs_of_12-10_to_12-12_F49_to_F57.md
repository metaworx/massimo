# NOTE MobileApp v1.7: phone runs of 12-10 to 12-12 F49 to F57

Two phone runs were made on the owner's phone against a rig.
This NOTE holds what they found, what the owner decided,
and where each decision is built.
It carries all of it until the plan's next revision folds it in
(the earlier NOTE of 2026-12-10 carries D161-C the same way).
The next free decision number is D196.

## The rig

- `serve` processes on the same computer,
  reached from the phone through `adb reverse`: A with a fake Cube, B,
  and C (an old build); in the second run D, a new store with no owner,
  stood in for C.
- Both runs used the app built from `main`;
  the servers were the same build.
- Through `adb reverse` every request comes from the computer's own address,
  so a check that needs another address cannot be made on the rig.

## Run 1: Block 22's phone check (2026-12-10 to 2026-12-11)

- Steps 1, 3, 4, 5, 6, 7 and 9 passed.
- Step 2 was not possible on the rig (every request has one address).
- Step 8 was skipped, as recommended, and the owner did not object.

Findings and decisions:

- F49: a Store login from the Login tab, more than 5 minutes after the password,
  showed the raw 403 text `password_needed` (KeyLife D30-A).
  D162-A: Store login asks for the password in the page's dialog
  and sends it again with the password proof.
  Built in PR #629 into `maint/0.18`, merged up into `main`.
- F50: where another server answers at a saved server's address,
  the app said "not reachable".
  D163-A: the Certificate tab becomes Info,
  with the server's version and id and its certificate.
  D164-C: a row says "another server answers here";
  Info shows the saved id and the new one;
  Connection takes on the new server only after its new id is typed.
  Built in PR #631.
- F51: a bound login that was kept left the password's session behind.
  D165-A: after a bound login is kept,
  the password's session is traded for a session of its key.
  D166-A: a trade that failed is owed and made at the next opening.
  Built in PR #630.
- D167-A: no Renew of a bound key the server refused;
  Turn off and Store login do that work.
- D168-A: a password's session beside a login kept bound is owed the trade.
  D169-C: a fingerprint login ends every other session the app holds
  or noted at that server, of any user;
  another user's session is not owed a prompt;
  other devices' sessions stay.
  Built in PR #639.
- F52: a tap with about 8 dp or more of finger travel becomes a scroll and no click.
  This is Android's touch slop, which the WebView takes;
  taps up to about 7.6 dp all clicked (measured from raw touches).
  D185-A: no change.
  (The owner first answered "D170-A";
  D170 to D184 already belonged to the "Android app" session,
  so the answer is recorded as D185-A.)
- D186-A: this NOTE was held for the next MobileApp pull request,
  which is the one that carries it.

## Run 2: the older phone checks, Blocks 19 to 21, and the v1.6 fixes (2026-12-11 to 2026-12-12)

The app came from `main` (the `release/devel` release carries no APK).

Block 19:

- Steps 1, 2, 3, 5, 6, 7 and 8 passed.
  In step 2 the audit showed the session that Exit dropped
  ended by its code 12 s after the next start;
  it was a fingerprint session, the login being kept.
  In step 5 the tabs' marks stood at their corners and the toast at the
  settings' width.
  In step 6 the pinned fingerprint showed with A stopped.
- Step 4 failed: F53 below.
- Step 9's first half (Show in My profile with A just stopped) could not be set
  up on the rig: the button stands only beside a key the phone left valid,
  and since Block 21's revoke codes such a key ends at the next contact,
  so none was left anywhere.
  Its second half passed: a tap on A's row just after the stop: the list stays,
  A not reachable, the reason said ("connection closed" rather than refused,
  which is `adb reverse`'s doing).

Block 20:

- Steps 1, 2, 3, 4, 5, 6, 7 and 8 passed.
  In step 1 the list's and A's ☰ showed the copy's word readable
  beside the system's clipboard preview.
  Step 3 ran on D.
- At step 4 the owner asked a question: D191-A below.
- Step 8 passed, and brought F56.
- Step 9 (D117-A) passed in substance:
  adding A again took the removed entry's key and session into A's new entry,
  and its first contact posted their codes at once (`taken` in the app's store,
  no removed entry left).
  So the lines "left, waiting" were never on the screen:
  adding A is itself the first contact.
  A first try was spoilt by a ↻ before the re-add,
  which posted the codes through the removed entry;
  that try served as Block 21's step 7.

Block 21 (the steps the emulator could only stand in for):

- Step 1 passed (F47): the password's session ended by its code 8 s after the
  app was swiped away.
- Step 3 passed (F43): Turn off with A down; A back, ↻:
  the key ended by its code, and its session with it, with no sign-in.
- Step 5 passed: A frozen, "signed in as" grey, the session line's words,
  Sign out; thawed, ↻: ended by its code.
- Step 7 passed: ↻ in place of the app's restart.

The v1.6 fixes:

- D121-A, discovery on the home Wi-Fi, passed:
  it shows only the servers not already added.
- D120-A, the app's pages as before, passed.

Findings and decisions of run 2:

- F53: with App settings open and ☰ opened over them,
  the first Back closes ☰ and the second leaves the app.
  The cause is read from the code and not traced:
  after a Back the page pushes its history entry again without a user activation,
  Chromium's history intervention marks the entry before it skippable,
  `canGoBack()` turns false, and the app's Back callback is disabled.
  D187-A: the app's Back asks the page over the bridge;
  the page tells the app ahead of time whether anything is open
  (for the predictive back gesture);
  a browser keeps the history entries.
  D188-A: AP AppPages builds it (its v1.1, replacing its Block 3's Back design).
  D187-A also closes the open item "a second Back while the question of a
  server's settings with changes shows leaves the app" (left open by the runs,
  Block 19): it now goes with D187-A.
- F54: a request whose client had gone (A thawed after a freeze) logged 21
  `level=ERROR` lines in one millisecond ("api: token not resolved", "api:
  lockout not read", "api: users not counted", 7 each, each "context canceled").
  Nothing was stored, so no alert came.
  D189-A: such a request is logged at debug,
  a real store failure stays at error.
  Built in this pull request: one helper, `logFailed`,
  used at the authentication's and the sign-in's store reads and writes (the
  token's resolution, the user count, the lockout,
  the ended tokens, the token's and key's use, the session touch,
  the login note).
- F55: a session's label from a User-Agent was cut at 64 bytes in the middle of a word
  (in Revoke's question it read "…Mozilla/5.0 (L").
  D190-B:
  (a) a label too long is cut at a space and ends with "…",
  never inside a character, the whole within 64 bytes;
  a first word longer than that is cut between characters;
  (b) the app's password sign-ins send the app's short label,
  as its fingerprint logins already did.
  Built in this pull request.
  The page sends the part of the User-Agent before the WebView's own,
  in the app only, on the password, OPAQUE and one-time code sign-ins;
  a browser's sessions are labelled from the User-Agent, cut as in (a).
  No new bridge call and no new contract version.
- The owner's question at Block 20 step 4.
  D191-A: while the eye shows the new password,
  the repetition is hidden and not required;
  hidden again, it comes back empty and required.
  D192-B: AP AppPages builds it (the owner's answer read "292b",
  taken as D192-B).
- F56: the sign-in card's ☰ version row does not copy (the signed-in ☰'s does).
  D193-A: the version row always copies,
  and the app list's row moves onto the same part.
  AP AppPages builds it.
- F57: `massimo tls show` was plain prose in the sign-in card's self-signed hint
  (`header.selfSigned`) and in the app's trust sheet (`connect.fpCompare`).
  D194-D (A with the owner's addition, so a new letter):
  the command is drawn as code and copies itself,
  as the first owner's card's command does.
  Built in this pull request:
  a `{command}` placeholder in every language's text,
  filled with the page's copyable code, inside the sentence;
  the trust sheet's change is small and local,
  because AP AppPages will rework that sheet's fingerprint rows.
- D195-A, the owner's answer to the review of D190-B:
  the app's provider sign-in sends the app's short label too,
  as its password and one-time code sign-ins do.
  Built in this pull request,
  in the page's call that finishes the provider's sign-in.

## Where each decision is built

| Decision | Built in |
|---|---|
| D162-A | PR #629 |
| D163-A, D164-C | PR #631 |
| D165-A, D166-A | PR #630 |
| D167-A | no change: Turn off and Store login do that work |
| D168-A, D169-C | PR #639 |
| D185-A | no change |
| D186-A | this NOTE, in this pull request |
| D189-A, D190-B, D194-D, D195-A | this pull request |
| D187-A, D188-A, D191-A, D192-B, D193-A | AP AppPages, not built yet |

## Open

- AP AppPages owns D187-A, D191-A and D193-A, with D188-A and D192-B;
  the second Back in the question of a server's settings with changes goes with D187-A.
- Block 22's step 2 (a request from another address) cannot be made on the rig;
  step 8 was skipped.
- Block 19's step 9, first half,
  was not set up (no key left valid after a stop).
- F53's cause is read from the code and has not been traced on the phone.
- The plan's text for the decisions above is folded in at its next revision.
