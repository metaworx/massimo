# NOTE UiCleanup v1.2: block 10 deviations

What Block 10 does that the plan does not say, or says otherwise,
what it asks the owner,
what it found and leaves open,
and what it leaves to Blocks 11 and 13.

## Waiting for the owner

A card that arrives is guarded for 1 s, like a card the page moved:
its **×**, answers and links are dimmed and do nothing.
The plan names only the cards the page moved.
The test page the block was built from does the same for an arrival,
and a card that has just come is the one a quick second press would dismiss unread.
Recommendation: keep it.
If it is dropped, one place changes:
`watch()` in `src/shared/toaststore.ts` guards a card that had no place before,
and that branch goes,
with the tests that wait for an arrival's guard (`toast_unguarded`, `toast_calm` before a press)
and the sentence in `docs/ui.md` under **Holding**.

## Where the work went differently

- Two layers stand behind the column's gaps,
  one for the whole column and one in the front card's cell,
  where the test page has two placed by the script.
  Both let no click through; neither opens the pile (Block 11).
- Every cell of the column is a `PileFront`,
  and only the front card's has the frames and the bar,
  so that a card keeps its element, its focus and its selection
  when it becomes the front card.
- **Hide previews** has a symbol of its own, `icon-previews-hide`
  (the Tab Stash chevron drawn twice),
  a fourth after the three of D82-A,
  in both sprites.
- A card comes in by a Web Animations API animation, not a class,
  so that Preact's own rendering is not disturbed.
- "Nothing counts while a card moves" is the store's own window
  (`moveUntil`, worked out from the durations of `toastconst.ts`),
  not a measure of the browser's transitions,
  which cannot be read under Playwright's fake clock.
  The style sheet repeats none of the durations and curves:
  the column sets them from `DURATIONS` and `CURVES`,
  and a test reads that the sheet's rule for the column holds none.
- A single preview may stand over the limit,
  shrunk to its least text, where the pile with its bar and frames
  already takes most of 25 % of a short window.
  While two or more previews stand, the limit pushes them into the pile.
- A held front card does not step up for the bar until it is let go,
  like its step to the left:
  a preview whose time is up goes into the pile,
  the bar waits.
  The plan says only that the held card stays where it is.
- A message that arrives while a preview is held waits
  even where it would fit above the held one:
  step 3 of "The three flows" reads so,
  and the first build let it in when it fitted.
- A card is told once to a screen reader:
  a card that waits to arrive or lies hidden in the pile is `aria-hidden` on its cell,
  and one that comes forward again has no live role
  (the polite region would tell it again);
  a message put under its key again is told anew.
  The plan does not say how a hidden card is kept from a screen reader.
- `MassimoParts.toast` carries `fractions` and `durations`
  besides `create`, `clear`, `hold` and `inspect`,
  so that a test may set the ladder's fall fraction (D81-A)
  and read the durations the style sheet takes.
- New files the plan does not name:
  `toastlayout.ts` (where each card stands, a pure function),
  `toastinput.ts` (the pointer, the touch and the focus),
  `toastover.ts` (the column in the top layer's dialog, or aside for a question box)
  and `toastsign.tsx` (the signs of the five kinds).
- `connect.js` is unchanged:
  `toastover.ts` finds a modal dialog of the top layer by itself,
  so the connect page's boxes need no call.
- New helpers of the test kit: `show_toast`, `toast_cards`, `toast_look`,
  `toast_card`, `toast_calm`, `toast_counted` and `toast_unguarded`,
  listed in `docs/ui-testing.md`.
  The tests of `test_toasts.py` about a scrolling list are replaced
  by the limit and shrink cases of `test_toast_column.py`.
- The "Shown in full" setting is the thirteenth row of My settings,
  and `test_preferences.py` counts it.

## Found and left open

- `Array.prototype.at`, the CSS `translate` property and the `inert` attribute
  are used as they are, without a fallback.
  They need Chromium 92, 104 and 102,
  and the shared code on `main` already needs `dialog:modal` (Chromium 105),
  so the app's WebView floor is not raised.
- What a screen reader says of the column is not tried with a real reader:
  the tests read the attributes (`aria-hidden`, the role, what comes into sight and when),
  not an announcement.
- Not tried at all, as no phone or other browser was at hand:
  a real finger's long press and `-webkit-touch-callout: none`
  (Chromium drops the property; the test reads that `contextmenu` is prevented),
  a phone's WebView, Firefox and Safari.
  The instrumented Android tests are compiled, not run.

## Left to Blocks 11 and 13

- Block 11: the open pile and its toggle,
  a tap, a click or the keyboard on a card or the layer behind the gaps,
  the swipe and `SWIPE_COMMIT_FRACTION`,
  **Clear all** (`icon-basket-clear`) and the pile button (`icon-basket-pile`),
  `Float.above`, and a card the keyboard reaches opening the pile.
- Block 13: the help (the **?**), which names the press of 0.5 s (`PRESS_MS`).
- The 0.25 s a mouse keeps what it held through a gap is built here (`CROSS_MS`),
  because holding is this block's.
