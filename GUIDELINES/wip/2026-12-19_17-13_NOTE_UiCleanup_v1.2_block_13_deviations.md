# NOTE UiCleanup v1.2: block 13 deviations

What Block 13 does that the plan does not say, or says otherwise,
what it asks the owner,
what it found and leaves open,
and what could not be tried.

## Decided by the owner

**The ? stays at its place and is pushed into the box where the box covers it** (the owner's own idea, 2026-12-20).
The plan names no close control, and says that where less than 240 px are free above the bar (`HELP_ROOM`) the box takes the whole window,
over the **?**: there "the **?** again" is gone, and on a phone browser, which has no Escape,
the way out was a tap in the 16 px strip around the box, which a user will not look for.
The owner chose neither of the three options this note put (keep, a × in the head, the same × always) but this:
the **?** stays where it is and the box draws its own, pressed, in the same place,
so that pressing it closes the box.
This is a deviation of the plan, the owner's decision.
Built so, only where the box takes the whole window; with room above the bar the box draws none:

- `popup.ts` tells the part after every placing whether the box took the whole window (`Floating.placed`, `Float`'s `placed`),
  and the box then draws a `HelpButton` of its own in the pressed look (`active`, `aria-expanded="true"`, the same name, tooltip and `aria-controls`),
  fixed in the window where the bar's button is, to a px.
  It is read from the bar's button at every placing, which the box already gets frame by frame while the bar moves and at each resize,
  so it follows the bar and the window.
  The bar's button lies in the front card's cell, which is below the box's layer and cannot be raised, which is why the box draws its own.
- It is in the box's foot, after the body, so Tab from the body reaches it, and the focus on it does not close the box (it is in the box).
- The box has a gutter at its left, the button and a gap wide, in that case, so that no text runs under it;
  the samples keep their width of 44 px, also at 390 px.
- **The bar's button is `inert` while the box has one of its own,** not `aria-hidden`:
  `aria-hidden` alone leaves a button in the Tab order, and `inert` takes it out of the Tab order and the accessibility tree,
  so that one **?** is reached and one told at any moment (the test reads Chromium's accessibility tree, `ax_name` with `"ignored"`;
  Playwright's role queries do not leave an inert element out).
  It is set at once, not at the next drawing, so that the focus which Escape and Back give to the bar's **?** finds it ready.
- A press by the mouse or a finger on the box's **?** closes the box and leaves the focus on none (as for every press, above);
  Enter or Space on it, a click without a pointer, closes it and gives the focus to the bar's **?**, as Escape does.
  The focus that rested on the bar's **?** as the window was made short goes to the box's, and back as it is made high.

**Back.**
In the Android app Back and the swipe gesture run `MassimoParts.closeTop()` in the page, which closes the box opened last as Escape does:
the focus goes to the **?** where it was in the box, so that the front card can stay held until the last touch is 30 s old, as for Escape above.
The help is closed by it, with room above the bar and without (a test for each).
In a phone browser boxes push no history entry, so Back does not close the help:
it goes to the previous page, and that page change closes every open box (`dismissPopups`) or, on the first page, leaves the site.
This holds for every box of the page, not only the help.

## Where the work went differently

- **The focus goes back to the ? only by the keyboard.**
  The plan says that Escape and a press outside close the box and "the focus goes back".
  Built so, a press by the mouse or a finger put the focus on the **?**,
  which stands in the front card's cell,
  and a focus in a card's cell holds that card's time for as long as the pointer or a finger moves
  (`frozen` and `focusedNode`, D115-A: "used" is renewed by every move):
  the front card then never counted again.
  The column's own rule is the same (`holdFocus`: "a press by the mouse leaves no focus on the column, which would hold the time of its cards").
  So Escape gives the focus to the **?** (`popup.ts`, as for every box),
  and a press by the mouse or a finger gives it to none;
  a press on a control leaves it on that control.
  The store is untouched.
  A read-only reviewer found it.
- **The box closes where the focus leaves it** (Tab or Shift+Tab: `Float`'s new `leave`), not in the plan.
  The box is no modal, every time stands while it is open (D90-A),
  and a focus that went on to the page would leave the box over the column and the times held until Escape or a click.
  The focus is not taken back then.
- A focus in the box as the bar goes returns to the element outside the column that had it before,
  by `holdFocus`, since the box is in the column; a test holds it.
- The "?" is in the front card's cell: a pointer or a focus resting on it holds that card's time, as on every control of the bar.
  After Escape from a box opened by the mouse the focus is on the **?** all the same (`popup.ts` gives it to the button of a box it closes by Escape),
  and holds the front card while the pointer moves, until the focus leaves.
  The plan's rule is kept; it is the keyboard's own focus.
- **z-index 800**, not Clear all's 6: the cells of the open pile have z-index 0, so that 6 is enough there,
  but the help lies over the closed column too, whose cells have 500 and up (600 and up in the full layout, `toastlayout.ts`),
  and "hide previews" 700.
  At 6 the box lay under the front card; a test asks which element is at a point of the box.
- The samples in the help (the signs, the time lines, the pile with its frames and counts, the bar's icons) have classes of their own, `toast-help-*`,
  and not `.toast-card`, `.toast-chip`, `.toast-clock` or `.toast-strip`:
  tests count and read those under `#toasts`, and a sample is no card, count, line or bar of the column.
  They are drawn as elements and are `aria-hidden`.
- The "?" is the app's `HelpButton` with a new `box` (a `HelpFloat`: open, toggle, button ref, tooltip, class) in place of an explanation.
  `Float` gained `whole`, `scrolls`, `quiet`, `leave` and `placed`, and `Floating` `whole` and `placed` (`popup.ts`):
  the plan's "the whole window where less than 240 px are free" needed a rule in the placing, not a rule of the style sheet alone;
  `scrolls` puts the body in the Tab order (a text without a control cannot be scrolled by the keyboard else, in a browser that does not make a scroller focusable itself);
  `quiet` is `aria-live="off"`, as `#toasts` is a polite live region and would read the text out as the box opens.
- `Tagged` (the renderer of a message's tags) moved from `toastcard.tsx` to `toasttagged.tsx`,
  so that `toasthelp.tsx` can draw tagged texts without an import cycle through `toastgesture.ts`.
- The bar's Tab order starts at the **?**:
  `test_the_closed_columns_buttons_work_by_the_keyboard_without_opening_the_pile` of Block 11's `test_toast_pile.py`
  now expects the help, then the stash, then the toggle.
- The text has six sections (kinds, how long they stay, what you can do, the time line, the pile, the buttons).
  Its numbers come from `toastconst.ts` and the settings (`messagesStay`, `shownPercent` of the store); the text for "Messages stay until closed" and the line about less motion come only where they apply.
  Texts are in all six languages, the key set held equal and the places to fill compared by a test.
- The contrast test (axe) takes the `page` fixture, whose clock runs:
  axe-core's own timers never fire on a paused clock and the test hangs.
  The other tests of the file use `column`, as the toast tests do.
- The file has no screenshot helper: the copies guard refuses `shoot()` of `test_toast_pile.py` as a copy,
  and moving it into the kit was left out of this block.

## Found and left open

- Clear all's box (Block 11) is also in the polite live region and has no `quiet`:
  a screen reader may read its text as it opens.
  Not changed here.
- A Tab from the box's last control (its own **?** where it has one, else its body) leaves the page for the browser's own controls,
  where no focus event reaches the page, so `leave` cannot close the box then:
  it stays open until the focus comes back and moves, or a press.
  The test leaves the box by Shift+Tab, which stays in the page.
- The box follows the bar frame by frame while the bar moves by a transition (about 350 ms),
  by `requestAnimationFrame`, and once more at `transitionend`.
  Only the last is tested (`test_a_front_card_the_app_takes_back_while_the_help_is_open_leaves_the_box_by_its_button`
  fails without it):
  the tests' paused clock fakes `requestAnimationFrame` too, so the frames in between do not run.

## What could not be tried

- A real phone and the app's WebView.
- Firefox and Safari: the `tabindex` on the box's body is asserted, not tried where it matters;
  `:focus-visible` after a script's focus differs between browsers.
- A real screen reader: the tests read `aria-live`, `aria-labelledby` and `aria-expanded`, not an announcement.
- A finger scrolling inside the box: only the wheel and the keys are tried.
- A finger's tap on the box's own **?**: the press is tried by the mouse (a click with a pointer, `detail` above 0), which a tap sends alike;
  no touch emulation or phone was used for it.
- The instrumented Android tests are compiled, not run.
- `test_parts_guard.py` and `test_halves.py` were started, and stopped after ten minutes with no failure;
  none of the files this block changes is read by them.
