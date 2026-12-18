# NOTE UiCleanup v1.2: block 5 deviations

What Block 5 does that the plan does not say, or says otherwise,
what it asks the owner,
what the review of it found,
what it did not check,
and in what order its branch merges with the others.

## Waiting for the owner

**What takes the page's own lines back.**
On `main`, a read that worked hid the message line (`#message`) whatever it said:
`refresh()` and `changeLanguage()` ended in `classList.add("hidden")`,
and the next sign-in's `refresh()` did the same.
A success, an error and a state were all hidden at the next read.
The plan's table says a success goes by its time,
an error stays until its **×**
and a state has neither,
and it names no wipe.
So the lines now go as the table says,
and the places that take one back by name are these:

- A read that works takes back a state ("cannot load")
  and a write that was not sent
  (`takeBackStale` in `app.js`; the not-sent line waits for the sign-in that the read follows).
  `changeLanguage()` takes back a state.
- A sign-out, and another user's sign-in after a 401,
  take back every line the plain scripts wrote (`forgetLines` in `forgetSession`).
- A Cube chosen (`selectCube`) takes back the message line, as it was before,
  since that line is about the Cube left.
- A read that works and the stream's reconnect or resync leave a success
  or an error of the page's own
  until its time or its **×** takes it away.

Recommendation: accept.
An error that names a room, and the success after a deletion,
are no longer hidden by an unrelated read a second later,
which the table's "an error stays" needs.
If it is not accepted, one place changes:
`takeBackStale` hides the message line whatever it says, as `main` did,
and the test that reads that an error stays through a read
(`test_cannot_load_has_no_close_and_a_read_that_works_takes_it_back`, its last lines)
turns round.

## What the review found, and the fix

The first build took back only the lines that said a write was not sent
when a user was gone (`forgetNotSent`),
and the message line only by a read.
The review saw what that left:
a user's error that names a room ("Delete room …: …") or a success ("Room … deleted")
stayed on the page after a sign-out,
and the next user to sign in on the same browser saw it.
A success's time runs only while its line can be seen,
and the signed-out page hides the main part,
so the time stood still and the next user saw the rest of it.
The same held for the Cubes' lines and the line under the devices without a room,
which nothing took back at a sign-out, on `main` too.

Fixed in this block: `forgetLines()` of `components.js`,
over a set of the lines `showResult` shows (`shownLines`),
called by `forgetSession`.
`forgetNotSent` keeps its narrow job and its test;
its loop finds nothing more in `forgetSession` now,
since `forgetLines` goes first.
The test is `test_the_next_user_sees_none_of_the_lines_of_the_one_before`,
for a sign-out and for an ended session that another user's sign-in follows,
with an error and a success on each of the four lines;
the mutation that leaves `forgetLines` out fails it.

## Where the work went differently

- **More parameters than the plan says.**
  `showResult(el, text, ok, state, from, plain)` and `showMessage(text, ok, state)`
  take `state`, which marks a state or a hint (no **×**, no end),
  `from`, the control that caused the line,
  so that the **×** can give the focus back as it does for a `ResultLine`,
  and `plain`, a state with neither the green nor the red of a result.
  The plan says only "a mark for a state or a hint".
- **The plain element is the host of the line.**
  `resultIn` draws the text and the **×** inside the element the script owns,
  keeping its id and its classes,
  and its `.textContent`, which the tests read;
  the element's `role` goes to the text, as `Result` gives it.
  Before the parts have run, `showResult` writes as it did.
  `Result` and `resultIn` share `useLife` and `useTime` in `result.tsx`;
  the classes of the element are set before the time starts,
  or the first quarter second is lost to the hidden class.
- **A line is let go of.**
  `resultOut` and `dropResult` unmount the tree of a line whose element leaves the page,
  so that a closed server's settings do not keep a subscription and a time running.
  The app's bundle has fourteen entries with it;
  the settings of a server let go of their line as they close
  or give way to another server's.
- **A line in no card.**
  The **×** of a line in no card, the message line,
  gives the focus to the control that caused it only where that control is drawn,
  else to the first heading of `main` that is drawn, and to `main` where there is none,
  never to the body.
  The plan says only "the control, else the card's title",
  and the message line has no card.
- **`#found-state` and `#core-status` are converted here.**
  The plan's table gives them to Block 7,
  but they are lines of the connect page's own script,
  written through `.textContent`,
  and a plain script reaches a result line only through `MassimoParts.result`.
  They are states in the muted colour of their own classes,
  so `resultIn` has a neutral mode, `plain`, named as the `Result` property of Block 7's branch;
  there is no `as` here.
  The text is put in again only when it changes,
  so that a screen reader is not told the same state at every render.
- **`#cubes-msg` and `#cube-page-msg` take no state.**
  The Cubes' runner says only successes and errors, which the table gives them,
  so `cubes.hideBad` stays an error with a **×**,
  taken back by the next valid entry.
- **App settings' line goes at more than its ×.**
  It goes by its **×**,
  by the next save that works and by leaving App settings;
  the documents said it stays until it is closed.
  Both documents say what takes it back now.

## Found and left open

`prefs.saveFailed` and `log.markFailed` stay on the message line
after a later push of the same thing succeeds.
They did so on `main` too:
only a read took the line back there, and a read is rare
(a sign-in, a Cube chosen, the stream's reconnect).
Left as it is.

## What is not checked

- A real phone, the app's WebView, Firefox and Safari:
  every test ran in Chromium.
  The focus fallback of a line in no card is tried in Chromium alone.
- A real screen reader:
  the tests read the attributes and the focus, not an announcement.
  The role of a line that has one (`#core-status`, `#add-msg`, `#found-state`)
  is on the text span now,
  and a state that is put in again only when it changes
  changes how a live region is told of its next text.
- The instrumented Android tests are compiled, not run;
  no Kotlin source reads these ids or classes.
- The whole UI suite is left to CI;
  the touched UI test files and those that read what changed ran in the four cases
  (390 and 1100 px, English and German).

## Two flakes seen

`test_refresh_now_after_a_late_poll[390-en-expired]` and
`test_a_change_the_sign_in_holds_is_sent_after_it[390-de-reload]` failed once
in a run during which the checks of this block (`make ui-check`, the Go tests)
ran beside it on a host at a load of about 25.
Both passed on the retry, and alone in the four cases at the first try.
Block 5 touches neither the tests nor the sign-in they read;
the cause is not found.
It is for the "Fix flaky tests" work, not for this block.

## Merging beside the other blocks

- Block 5 merges first.
  Its `result.tsx` is refactored (`useLife`, `useTime`, `Cross`,
  and a line closes with `</p>`),
  and `resultIn` and `resultOut` are new.
- Block 6 (#801) changes `Life.from` in `result.tsx`
  and some test imports,
  and conflicts with it;
  the `result.tsx` hunk and the imports need a look.
- Block 7 (#811) adds `plain` and `as` to `Result` in `result.tsx`:
  the merge re-applies those two on this structure,
  with a conflict in two hunks of `result.tsx`,
  in the `Result` row of `docs/ui.md`,
  and in `test_result_line.py`, where both add tests at the same place (both stay).
  `plain` here is a second use of the same name on `resultIn`;
  the two meet only in the name.
- Block 11 is independent.
