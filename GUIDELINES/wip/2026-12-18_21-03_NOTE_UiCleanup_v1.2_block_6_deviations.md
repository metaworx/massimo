# NOTE UiCleanup v1.2: block 6 deviations

What Block 6 does that the plan does not say, or says otherwise,
what the owner decided about it,
what it did not check,
and what to know when it is merged beside Blocks 5 and 7.

## Decided by the owner

- **The × can wrap alone onto one more line at 390 px.**
  The × is Block 3's: inline after the text, 24 px wide with a 4 px margin, no height of its own.
  A text that fills its last line gives up that width by wrapping the × onto a line of its own.
  The restore's refusal shows it at 390 px.
  The plan's check says the × moves no buttons;
  that holds for a text that does not fill its line,
  and for a longer one the × costs one line of the dialog.
  The tests compare a line with a spacer of the ×'s width and no height (`x_room`),
  so they show that the × makes nothing taller by itself, not that a line never wraps.
  Block 3's CSS is untouched.
  The fix would reserve the × beside the text
  (padding on `.result-closable`, the × placed at the top right),
  which also moves it away from a short text.
  The owner confirmed: keep it as it is until a real phone shows a problem.
- **The error lines have the error colour.**
  `.password-ask-error`, `.second-error` and `.unlock-error` carried the class `bad`
  but no rule coloured them, so they stood in the text's colour,
  where `.sb-restore-dialog p.bad`, `.repair-result.bad` and `.cubes-msg.bad` are red.
  The owner confirmed the rule, and it is built:
  the commit `fix(ui): The errors of dialogs and forms are in the error colour (UiCleanup Block 6)`
  gives each class a `.bad` rule in `--bad`, the token the other lines use,
  so that the light and the dark theme and the colour schemes follow it.
  The same gap was found in six more lines, each given its rule:
  `login-code-error`, `login-keep-failed-text`, `keep-open-msg`, `new-box-msg`,
  `restore-result` (a Cube's restore that was not seen to its end) and `repair-name-note`.
  Two lines that carry `bad` keep their own colours:
  the new box's refusal (`new-box-refused`), which stands in a notice with the notice's pair of colours,
  and the update question's answer (`update-ask-said`), which is the warning's amber.
  `assert_error_colour` of the test kit reads each line's colour
  against an ordinary result line's error in the same page, in light and in dark,
  and axe finds nothing in either in the password's dialog, the sign-in card
  (its second step and its one-time code) and the unlock dialog;
  it is called where each flow shows its error.

## Where the work went differently

- Main's AppPages Block 17 says a code the server took a moment ago was used,
  in the code's form, where it said it was wrong.
  That line is said through `useStep`, so it has the × and the focus back in the field like the wrong code's;
  the two new cases of `test_second_factor.py` that say it check this,
  one of them for the line said late, once the app's bridge has answered.
  Nothing else that main brought since draws an error by hand.
- Two lines that explain a pending choice get a × as the plan's table says:
  `login-keep-failed-text` (the app could not keep the login)
  and `repair-refused` ("Not now: ..." in the place of Run…).
  Closing one hides the reason and leaves the rest of its box as it was.
- The restore refusal's × closes the whole refusal,
  the line and the rows it lists as missing (`closedOf`),
  and the wrapper `.sb-restore-refused` keeps its `role="alert"` while it stands.
- A repair's success line goes by itself after its reading time,
  as the table's "S, E" says;
  it stood until the box was closed before.
  The CHANGELOG fragment says so.
- The update question's `-said` was an inline span after the buttons.
  It is a block paragraph under them now, with the class `update-ask-said`
  and a margin of 4 px above in the banner.
  In Software update the card's own rule for its paragraphs (`.settings .update p`)
  gives it 4 px above and below, which is left as the card's size for its lines.
  The test reads both margins and that each box grows by the line and the margin above, no more.
- `login-keep-failed-text` is drawn without `kept`.
  Its box is hidden while there is no failure,
  so the line need not stand empty for the alert,
  and a closed line leaves no gap above Skip and Try again.
  The other lines that stood empty until needed
  (the password dialog, the second step's forms, My profile's factor forms, the unlock dialog)
  keep their element and role with `kept`, empty, with no margin
  (the three `:empty { display: none }` rules became `:not(.bad) { margin: 0 }`).
- `outcomeOf` (`action.ts`) is the backups' local `endOf`, promoted:
  one `Outcome` per state object, so that a × and a time kept with it survive a new drawing.
  `useError` (`badge.tsx`) is the error state of a form or a dialog.
  `backups/Backups.tsx` uses `outcomeOf` now.
- New helpers of the test kit: `x_room`, `assert_error_x` and `close_result`,
  listed in `docs/ui-testing.md` and `docs/testing.md`.
  `close_result` replaced the hand-written "press the × and wait" sequences
  in `test_result_line.py` and `test_admin_updates.py`;
  `test_users.py` keeps its own, which closes a message's × and a line's × alike.
- **`Outcome.from` may be a function, and `useError().setError(text, field)`.**
  This changes Block 3's files:
  `result.tsx` (the type of `Life.from` and the one call that reads it)
  and `action.ts` (the type of `Outcome.from`).
  The reason: the × gives the focus back to the control that caused the line,
  by default the control last used, the submit button.
  After a wrong code the field is emptied and the submit is off,
  and the focus cannot go back to it: it fell to the card's heading,
  and a keyboard user had to Tab back into the field.
  Every form now names its field,
  and a line whose control is gone or drawn after it finds it when the × is pressed:
  the restore's refusal (the step's next button),
  its error line (the done step's heading)
  and the "login not kept" line (Try again).
  The mutation checks that took each of these away fell to the dialog's or card's title,
  and the tests caught each one.
  Existing callers of `Outcome.from` are unchanged.
- The password dialog no longer empties its field after a wrong password (AppPages Block 16, on `main`);
  its line names the field all the same, and the test empties the field itself
  to reach the case of an off submit.
- The runs used the control port 23801 (`UI_TEST_CONTROL_PORT`),
  to stay inside the ports assigned to this block.

## What is not checked

- A real phone, the app's WebView, Firefox and Safari:
  every test ran in Chromium.
- A real screen reader: only axe on the password dialog with its error (no violations),
  and the tests' reads of the roles and the focus.
- The instrumented Android tests are compiled, not run;
  no Kotlin or Java source reads these ids or classes.
- The whole UI suite is left to CI;
  the touched UI test files and those that read what changed ran in the four cases
  (390 and 1100 px, English and German).

## One flake seen

`test_second_factor.py::test_a_mark_asks_whoever_makes_it_first[1100-en]` failed once
at `(state.me.withheld || []).length > 0` ("the session limited", 10 s),
in a run that shared the host with other test runs at a load of about 25.
It passed on the retry and alone (9 s), and in the next full run.
Block 6 touches neither the test nor what it reads (`state.me.withheld`).
The cause is not found and the failure was not reproduced.
Earlier, in a run stopped under the same load,
unrelated tests of the same file and of `test_password_rule.py` failed and passed again.
It is for the "Fix flaky tests" work, not for this block.

## Merging beside Blocks 5 and 7

- Block 5 merges first.
  Its refactor of `result.tsx` conflicts with this branch's change of `Life.from` there,
  and the test imports of `helpers.py` and the test files that both touch need a look.
- This block and Block 7 then merge in either order, with trivial conflicts:
  the import line of `Restore.tsx`,
  `badge.tsx` where `useError` and Block 7's `StateLine` both follow `ResultLine`,
  and adjacent rows of `docs/ui.md`.
