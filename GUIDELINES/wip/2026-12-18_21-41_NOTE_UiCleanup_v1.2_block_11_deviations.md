# NOTE UiCleanup v1.2: block 11 deviations

What Block 11 does that the plan does not say, or says otherwise,
what it asks the owner,
what it found and leaves open,
what could not be tried,
and what it leaves to Block 13.

## Waiting for the owner

**The Tab order of the open pile is the screen's, not the order of arrival.**
The plan says that Tab reaches a card, a button or a link in it,
and says nothing of the order once a card was sent to the back
or moved on by itself.
Left in the order of arrival,
the first Tab into an open pile could land on an older card in the middle of the column,
and Tab and the keys Up and Down (the screen's order) would disagree
(WCAG 2.4.3, focus order).
The open pile therefore puts the cells in the page in its own order,
the front card with its bar at the foot first and then up,
and puts them back in the order of arrival as it closes.
Only a pile whose order differs from the order of arrival moves a cell.
Preact moves a cell with `moveBefore` where the browser has it
(current Chromium), which keeps the focus, and should keep a selection,
an animation and a pointer capture in it.
A browser without `moveBefore` (an older Chromium, any other that has not got it yet)
moves it by `insertBefore`, and a node that is moved lets go of the focus there,
with a `focusout` that has no related target.
Two things answer for that path:
the column says that it is being drawn (`holdFocus` and `drawing` of `toastinput.ts`),
so that the `focusout` is no Tab that leaves the pile,
and the control that held the focus gets it back.
On that path a text selection inside a cell that moves is lost too,
and so is an entry animation still running in it; neither is tried.
That path is covered only by the test that deletes `moveBefore` by an init script,
`test_the_pile_stays_open_when_the_browser_moves_the_focused_cell_by_insert_before`
(Chromium without `moveBefore`; no Firefox or Safari was run),
and the focus-restoring branch of `holdFocus` has no other test:
in the test browser, which has `moveBefore`, nothing moves the focus.
Recommendation: keep it.
If it is dropped, `toasts.tsx` sorts the cells by arrival again
(`byRank` goes, and with it the restoring branch of `holdFocus` and `drawing`;
`holdFocus` stays for what it hands over),
`docs/ui.md` says again that the Tab order is the order of arrival
(the first stop of an open pile is then the card that arrived first,
after a card was sent to the back not the front card),
and `test_tab_goes_through_the_open_pile_in_the_order_of_the_screen_from_its_foot_up`
and the test of the `insertBefore` path go.

## Where the work went differently

- Clear all's box is a `Float` of the class `toast-clear`, not a `ConfirmBox`:
  the column steps aside for every `.float.confirm-box` (`toastover.ts`),
  and the column has to stay in view while the box asks.
  `style.css` gives the box the pointer events that the column's layer takes away.
- At 390 px, and wherever the box is wider than the room to the left of its button
  less the margin (German: 329 px),
  `Float`'s own rule moves the box in just far enough (left edge 16 px),
  so it is not right-aligned with Clear all there,
  which is not the bar's last button (the toggle is);
  at 1100 px it is right-aligned.
- A column that is not taller than the window bounces only where the wheel goes past its foot,
  since it has no top end to pull.
  The plan says a column taller than the window bounces at both ends.
- The open column has `overflow-anchor: none`:
  with scroll anchoring on, a card that came at the top moved the cards in view by 8 px.
- Over the dimmed page every card has a 1 px ring of the card's colour,
  so that the gray edge of an information card reads against it.
- The dim of the layer is the reference page's, 0.5 and 0.75 in the dark,
  a little stronger than a dialog's backdrop (0.45):
  the pile is a mode of the whole page, and its cards have to stand out against it.
- `icon-basket-open` is a new symbol of both sprites,
  the pile's basket with its chevron turned over, which
  `third_party/tab-stash-icons/MASSIMO.md` says;
  `connect.html` also gets `icon-up`,
  since the scroll arrows are shared and the app's connect page bundles its own sprite.
- A card closed in the open pile does not slide off: its place closes up at once.
  The plan says only that the others come down.
- While a question box is open the column steps aside, hidden, with the pile open as it was,
  and the pile's keys and wheel stand off meanwhile,
  so that they are the box's and the page's.
  The plan's "steps aside, nothing is dropped" is kept:
  the pile is where it was when the question has gone.
- **Hide previews** stands before the cards in the page's order,
  so that Tab reaches it first, from before the column,
  and not after the previews it hides.
- The wheel's listener (it may cancel the page's scroll) is on the window only while the pile is open.
  A card's listener for a touch that moves stays for the card's life:
  one added once the finger is down is not asked by the browser whether it cancels,
  so it would stop nothing.
- A finger dragged on Clear all's foot or on a scroll arrow scrolls nothing behind it (`touch-action: none`),
  and on the box's rows or title it pans the box's body where that has more than it shows
  (a low window), without the page behind moving, at the body's ends neither.
  Panning is turned back on below a scroller,
  so `touch-action: none` on the box as a whole would not hold for its rows;
  the body is a scroller with `overscroll-behavior: contain`.
  These claims are tried with real touch drags in the test browser only (see below);
  the wheel over the box's head or foot scrolls neither the column nor the page.
- A message that is shown again under its key after what showed it took it back in the open pile
  has a promise of its own: the new handle's `done` is pending until the message ends,
  where the first was settled by the take-back.
- **Hide previews**, pressed by the keyboard, goes with the previews it hid,
  and the focus goes on to the front card's bar (send to the back, else the toggle)
  before it would go back to where it was before the column.
- Where the control that holds the focus goes or hides as the column is drawn
  (the toggle of a lone card's pile, which the bar leaves as the pile closes;
  Clear all's button when it clears the last messages),
  the focus goes to the element outside that had it before it came into the column,
  where that is in the page still, else it is let go of, on the page.
- Shift+Tab into a closed pile with no previews enters at the front card,
  the only card the closed column lets Tab reach,
  and the cards above it are reached by Tab and the keys.
- The test kit moves `settle`, `stay`, `box`, `piled` and the fixture `column`
  of `test_toast_column.py` to `helpers.py` and `conftest.py`
  (`toast_settle`, `toast_stay`, `toast_box`, `toast_pile`, `column`), with `motion`,
  since the copies guard refuses a second copy in the new test file,
  and adds `toast_open`, `click_in`, `touch_drag` and `touch_lift`.
- `test_toasts.py` selects a card's word by a drag:
  a double click now opens the pile by its first click, and a lone card then moves for the bar.

## Found and left open

- The reference page has no bounce at the ends (`overscroll-behavior: none`) and the plan asks for it;
  it is built as the plan says.
- The tapped card keeps the height it had on the screen as far as it then shows in full, as the plan says,
  so the front card can lie under the bar or below the window, and the arrow down shows it.

## What could not be tried

- A real finger on a phone:
  the swipe and the finger claims for Clear all's box and the scroll arrows
  (foot and arrows scroll nothing behind them, the body pans, the page never moves)
  are proven by real touch drags in the test browser's touch emulation, in windows of 330 px
  and of the case's height; on a phone they rest on that and on the computed styles.
- The `insertBefore` path of the cells' move as a whole, in Firefox and Safari:
  only Chromium without `moveBefore` is tried, by the one test that deletes it,
  and the focus-restoring branch of `holdFocus` is covered by that test alone.
- The `focusout` guard (`drawing`) was removed once as untested;
  it is back, with that test, which fails without it.
- A phone's WebView, Firefox and Safari.
- A real screen reader: the tests read the attributes, not an announcement.
- The wheel's bounce on real hardware (a smooth wheel, a touchpad):
  the tests send wheel events through the browser's input.
- The instrumented Android tests are compiled, not run.

## Left to Block 13

The help (the **?**) at the bar's left end, which names the press of 0.5 s (`PRESS_MS`).

## Merging

This branch and #796 (the tests read a message's text by `wait_toast`) both edit `docs/ui-testing.md`.
Whichever merges second merges `main` first.
