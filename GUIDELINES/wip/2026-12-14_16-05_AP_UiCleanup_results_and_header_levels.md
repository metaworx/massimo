# AP UiCleanup v1.4: Result lines, stacked toasts, headers

## TL;DR

Every result the web UI shows goes through one component, toasts stack as a
ladder of previews over a pile (the owner's model J),
Change password says when the password was set,
headers follow one model of levels
and every icon-only button has a tooltip.
Blocks 1 to 14 are merged (2026-12-14 to 2026-12-21); one small block, 15, is
built after them.

- a message stays as long as reading it takes, 2 to 15 s; errors and questions
  stay (D68-J); a "Cube offline" until the Cube is back (D101-C), for every Cube
  (D125-B)
- five kinds, an open pile with keys; messages lie on top of boxes (D112-B)
- four header levels as shared parts (D70-A)
- v1.3: eight NOTEs folded, D118-A to D133-A recorded
- Block 14 → Clear all's box quiet for a screen reader (D126-A), and the app's
  questions drop no message (D133-A)
- v1.4: four points that v1.3 carried are built in Block 15 (D134-A): a failed
  save takes itself back after a later success (D127-A), `#update-backup` is a
  `Result` (D128-A), Tab from the help box's last control closes the box
  (D129-A), and the box's following of the bar is tested frame by frame
  (D130-A)
- carried at retirement: D132-A

### Blocks

1. The store and the API keep the date a password was set (merged, #745)
2. My profile: the date beside Change password, a toast and a closed section
   (merged, #749)
3. One result component, and every result line is it (merged, #751)
4. Toasts: one model, five kinds, a stacked list, and the time rules
   (merged, #774)
5. The lines the plain scripts write (merged, #812)
6. Errors drawn by hand (merged, #801)
7. States and hints drawn by hand (merged, #811)
8. One level model for headers (merged, #833)
9. A tooltip on every icon-only button (merged, #778)
10. The toast column: previews over a pile, its front card and bar (merged, #782)
11. The open pile, the gestures and Clear all (merged, #813)
12. The Second factor header says whether it is active or required
    (merged, #776)
13. The help about the messages (merged, #826)
14. Clear all's box is quiet for a screen reader, and the app's questions drop no
    message (merged, #840)
15. Four small points built: a failed save takes itself back, `#update-backup`
    is a `Result`, Tab leaves the help box, and the box follows the bar frame by
    frame under test (built)

## Discussion

### What the owner asked for

Of Integrations' three plain titles (Dropdowns.D37-C):
"they should go on a list for an AP UI cleanup & consistency,
so that a clear structure of levels, groups and their headers is established
and used everywhere".

On 2026-12-14, with "PLAN+ UI Cleanup":

> `> Change password`
> * add a batch [badge] showing the date of the last change
> * once the password is changed:
>   * show a toast
>   * close the `<details>` section
> * which begs the question if it's confirmation message should be *below*
>   the `<details>` section, or in it's `summary`.
>
> general: confirmations are never going a way.
> should we make a double-tap on the message make it go away?

And on how confirmations go away:
"EVAL A+B with 30 seconds. make it a shared component with a flag for the x
and a flag for the timeout (0|undefined=no timeout, -1 = auto = depending on
length as you suggested). use this one component for every result shown in the
entire UI."

And on a new toast while an error toast stands (D72, 2026-12-14),
in place of the recommended replacing:
"could the 'stack' or rather shift like on Nextcloud server interface [...]:
so if toast start at the bottom, a new toast would push the existing toasts up.
Maybe with the third then being a stack, so that it only shows like multiple
card but only the latest visible. maybe we could do a test page for this.
toasts who expire or are closed (x) disappear and the next comes down
(from the stack)."

The test page followed (`GUIDELINES/temp/toast-stack/index.html`, a throw-away
page, git-ignored, not product code).
The owner tried it in rounds from 2026-12-14 to 2026-12-16,
chose model J and set its rules, which the Analysis states as this plan's own
spec ("The toast as specified").
The page is a reference for behaviour, not the spec:
where it and this plan differ, the plan holds.

### What is decided

- **D67-A.** Once the section closes, the confirmation is neither below it nor
  in its title: a toast says it, and the new date badge is what remains.
  Not taken: D67-B, a line in the title beside the badge;
  D67-C, a line below the section.
  Built in Block 2.
- **D68-E.** One shared component, with a flag for the × and one for the
  timeout: 0 or nothing is no timeout, -1 is automatic.
  It is D68-A (success lines go by themselves, errors stay) and D68-B (an × on
  each line) together.
  Not taken: D68-C, a double tap on the message (nobody finds it, it is often
  the phone's zoom gesture, and it has no keyboard way);
  D68-D, every success line stays 30 s and nothing uses the automatic time.
  Built in Block 3; its automatic time is replaced by D68-J.
- **D68-F.** The automatic time was a base plus 1 s per 12 characters of the
  text, at most 30 s, in place of D68-E's 10 s base.
  Decided on 2026-12-15 with a base of 5 s;
  on the test page that proved too long for a short message.
  Replaced by D68-J.
- **D68-J. A message stays as long as reading it takes** (the owner's,
  2026-12-16).
  The time is the number of characters of its title, text and links divided by
  the reading speed, at least 2 s and at most 15 s, with no base and no head
  start.
  The reading speed is a user setting: fast 18, medium 12 (the default) or slow
  8 characters a second.
  The count is in proportion, not in full twelves.
  One global function (`autoMs`, Block 4) gives the time to result lines and
  toasts alike.
  A success, warning or info goes to the pile if its reading time is over 10 s,
  else it leaves for good.
  By its kind an error or a question never times out (D116-A): its turn at the
  front of the pile is 15 s, then it goes to the back.
  The 5 s that a preview bound for the pile counts is unchanged.
  A card has its full time again when it becomes the pile's first.
  Not taken: D68-F's base of 5 s; the other bases offered for it, 3 s (D68-G),
  2 s (D68-H) and 0 s (D68-I); a head start.
- **D69-A.** Built in this plan; Dropdowns ended with its Blocks 20 and 21,
  both merged (#747, #746).
  Not taken: D69-B, a Block 22 of Dropdowns.
- **D70-A. Four levels of headers: page, card, group and caption** (the table
  under "The level model"), built as common components in `src/shared/`;
  the card heads stay in the HTML partials.
  Not taken: D70-B, three levels; D70-C, only Integrations' three titles made to
  match.
- **D71-A.** Only My profile shows the date of the password;
  the API carries it for every user, so it can be shown later.
  Not taken: D71-B, a user's panel shows it too.
- **D72-C.** Toasts stack, each with its ×, in place of the recommended D72-A
  (a newer result replaces a standing error) and D72-B (any newer toast
  replaces it).
  Decided on 2026-12-14 and specified by D76-J, D79-A to D82-A and D83-B to
  D98-A.
- **D73-A. A badge on the Second factor header in My profile**, active or
  required (the owner's phone finding F9; Block 12).
  Not taken: D73-B, SecondFactor's session builds it;
  D73-C, an own small pull request.
- **D75-E. My settings gets three rows**, each with its "only on this device"
  switch: **Shown in full**, how much of the window's height the toasts above
  the pile may take (25, 40 or 60 %, default 40 %);
  **Messages stay until closed** (default off);
  and **Reading speed** (fast, medium or slow, default medium).
  D75-C offered "none" too; model J's pile gives it no meaning, so it is
  dropped.
  Not taken: D75-A, only "Shown in full"; D75-B, also the toasts' place;
  D75-C, the two rows with "none".
- **D76-J.** Model J is the one: every arrival is a preview above a pile;
  the pile's oldest card stands in front and the others behind it, and a card
  that has had its time as a preview goes to the pile's back.
  Not taken: D76-K, one clock for the oldest timed message and no preview time;
  D76-H, dropped by the owner as too complicated;
  D76-G, which J replaces (G without the 5 s preview);
  the test page's "as before" model;
  and D76-A to D76-F, the first readings of when a toast's time starts,
  which J's rules and D78-A replace.
- **D77-A.** The newest stays above the pile a fixed 5 s, then goes to the back
  of the pile: carried by J, whose preview it is for every arrival.
  The condition it was taken with, "only where the limit is none", falls away:
  J has no collapsed mode of its own, and D75-E has no "none".
  Not taken: D77-B, only the pile shows.
- **D78-A.** A question, a toast with a button that does something, is treated
  as an error: it never times out, and after its turn at the front of the pile
  (15 s since D68-J) it goes to the back.
  A caller may give it a time (D116-A).
  So the toasts with Show (Cubes found; the warning that the server is still
  open) no longer go after 8 or 30 s.
- **D79-A. The count of a toast's time** (the owner's, 2026-12-15).
  A toast whose reading time is up to 10 s, and that is no error and no
  question, counts only once it is the lowest preview, its full time, and then
  leaves for good.
  Any other toast, a longer one, an error or a question, is bound for the pile
  and runs its own 5 s from its arrival;
  its line shows only once it is the lowest preview,
  and when its 5 s are used up it goes into the pile when the ladder falls.
  A card that becomes the pile's first restarts at its FULL time
  (an error's or a question's turn: 15 s since D68-J).
  A card's own time runs only while the card is visible and never while it is
  held: hidden pile cards and waiting arrivals do not count.
  Not taken: "only the lowest preview counts"; "the first card into an empty
  pile keeps what is left of its time" (withdrawn on 2026-12-15).
- **D80-A. The line of a time** (the owner's, 2026-12-15).
  A line is blue only while its time runs; a stopped one (held, the front card
  waiting, a card moving) is gray;
  a preview that waits only because the pile is one card, which is counting,
  shows no line.
  Not taken: blue always; a stopped line not drawn.
- **D81-A. The ladder's fall and the swipe** (the owner's, 2026-12-15).
  The cards above a leaving card fall after it has gone a third of its way, and
  a swipe commits at a third of the card's width:
  two named constants (`LADDER_FALL_FRACTION`, `SWIPE_COMMIT_FRACTION`, both
  1/3), kept in one small object, `FRACTIONS`, so that a test can set others;
  not settings.
  Only a swipe to the right removes a card.
  Not taken: half; at once; a setting for either;
  a swipe down or to the left (a drag on a card must not stop the page from
  scrolling).
- **D82-A. The icons of the bar** (the owner's, 2026-12-15).
  Three baskets from Tab Stash's icons (MPL 2.0, its notice kept):
  the one-line basket moves the front card to the back of the pile, drawn with
  an up and a down arrow;
  the three-line basket opens and closes the pile, its chevron flipped to open;
  Clear all is the basket with a raised X.
  Not taken: a bin for Clear all; "^" and "v" chevrons side by side.
- **D83-B. A tooltip on every icon-only button** (the owner's, 2026-12-16).
  It is in the general icon button, not in the toasts:
  it shows on hover, on keyboard focus and on a tap that is held, above the
  button, and its text is the button's `title` where it has one, else its
  accessible name.
  It replaces D83-A, whose text was always the accessible name.
  Not taken: D83-A; native titles alone, as `IconButton` has today.
- **D84-A. The front card, its bar and the pile's frames** (the owner's,
  2026-12-15; kept as built on 2026-12-16, the frames at the card's height).
  The pile's front card and its bar stand in one wrapper,
  `PileFront({ behind, card, bar })`, as two adjacent boxes of one width and one
  left edge, 4 px apart; they do not look like one card.
  The card keeps its tone; the bar has a 4 px gray left border and is 42 px high
  with a mouse, 50 px with touch.
  The hidden pile cards are frames the wrapper draws from `behind`, at most two
  tone names, not raw colours, stepped up and to the right behind the card at
  the card's height, each with a left mark in its tone.
  The bar is a slot of the wrapper: nothing is relayed through it.
  The wrapper owns the swipe, which drags the card box only (the bar and the
  frames stay), and the layer behind the card and the frames, which ends at the
  card's foot: a tap on the card, the gap or a frame opens the pile, and a tap on
  a bar button does only its own job.
  Not taken: a separate counter card; the one-card look;
  the "stash one" button left of the card's ×;
  the pile's looks A to C, which the owner tried and dropped;
  frames at the height of the whole wrapper.
- **D85-A. The toast's handle and its store** (the owner's, 2026-12-15).
  `createToast(...)` returns a handle per toast: `id`; an optional `key`, where
  a repeated key updates the toast and makes no second; `state` (`waiting`,
  `preview`, `pileHidden`, `pileVisible`, `gone`); `startTime` and the running
  time it has accumulated; `cancel()`; `replace()`, in the interface and
  documented but not implemented; and a `done` result that says why the toast
  is gone.
  The queue, the countdown plan, settling, seating, arranging and the height
  limit are one store apart from the handle and the components that draw it.
  Not taken: nothing was named.
- **D86-A. Clear all** (the owner's, 2026-12-15).
  A floating box (`Float`) with a checkbox for each kind present (D92-A),
  right-aligned just above its button; it needs `Float` and `popup.ts` to open
  above.
  Not taken: a box under the button, `popup.ts`'s place today
  (it opens above because the pile is at the foot).
- **D87-A. Copying a message** (the owner's, 2026-12-15).
  Only the icon copies: `CopyPair`, one around the message, one around each
  `<code>` of it; a click on the text copies nothing and the text stays
  selectable for parts.
  Not taken: `Copy`, whose text copies on a click.
- **D88-A. Where the column sits** (the owner's, 2026-12-15, settled with no
  setting on 2026-12-16).
  At the foot of the page only, newest on top.
  The layout is written direction-neutral, one parameter, so that a column at
  the top right can follow when there is a need.
  Not taken: a top-right option now, built or as a setting.
- **D89-A. One code** (the owner's, 2026-12-15).
  The real build consolidates the test page's code with shared components and
  generalized APIs: a helper is extended, not copied, always towards the
  general case, and the one that first needs a shared part that is missing
  writes it under `ui/src/shared/` with its row in `docs/ui.md`
  (`GUIDELINES/shared/CODE_STYLE.md` §3 and the project contract's "The web
  UI").
  Not taken: the test page's code carried over as it is.
- **D90-A. Nothing counts while a card moves** (the owner's, 2026-12-16).
  No time runs while any card is moving (arriving, leaving, a swipe or a drag,
  the ladder's fall, a card sent to the back, the pile opening or closing);
  the lines are gray meanwhile.
  All times stand while the help is open.
  Not taken: nothing was named.
- **D91-A. The front card waits for the lowest preview** (the owner's,
  2026-12-16).
  While the lowest preview counts, the front card's time stands, whether that
  preview leaves for good or goes into the pile.
  One exception: with exactly one card in the pile and a short leaving preview,
  the front card counts and the preview waits.
  Not taken: a preview bound for the pile counting beside the front card, as
  the test page did before its round 21.
- **D92-A. Five kinds** (the owner's, 2026-12-16), in this order where they
  are listed: error (`--bad`), question (`--accent`, blue like its button),
  warning (`--warn-mark`), success (`--ok`) and info (`--muted`).
  No new colour token.
  A notification is no kind of its own: it takes the kind of what it reports.
  A warning and an info message are timed like a success.
  Not taken: a kind of their own for notifications.
- **D93-A. The counter bar** (the owner's, 2026-12-16).
  It shows when the pile holds two or more cards, or while the pile is open
  (a lone card too); no room is reserved for it.
  Closed it counts the pile's cards, open all cards, one count per kind;
  where the width is short, two-digit counts go under their sign.
  Its buttons: "?" help at its left end (only in the bar), send the front card
  to the back (closed only), open or close, and Clear all (open only).
  Not taken: room kept for the bar; a "?" outside the bar.
- **D94-A. A help box about the messages** (the owner's, 2026-12-16).
  A floating box above the bar, the app's `HelpButton` and `Float` opened
  upward, its text in the six languages, formatted with icons, scrolling inside
  where it is higher than the room.
  Its structure and English text are under "The help".
  Not taken: nothing was named.
- **D95-A. The open pile** (the owner's, 2026-12-16), as under "The open pile":
  a tap on any card, a lone one too, opens it; the tapped card keeps its
  vertical place on the screen and flashes; the bar stays at the foot; scroll
  arrows; a tap in a gap flashes the two neighbours.
  Not taken: a swipe to the left that holds a card.
- **D96-A. Less motion** (the owner's, 2026-12-16).
  Where the system asks for less motion, the time line steps down in quarters;
  no setting of its own.
  Not taken: a countdown in seconds; a setting.
- **D97-A. No long-press menu on the cards** (the owner's, 2026-12-16).
  A finger or a pen held on a card gets no context menu; a right-click and the
  keyboard's menu key are unchanged; a link keeps its menu.
  Not taken: nothing was named.
- **D98-A. The "back to top" button moves up** (the owner's, 2026-12-16).
  The web page's button sits where the column is: while the column holds
  messages, it moves up above it.
  Not taken: nothing was named.

The open points of v1.1, answered by the owner on 2026-12-16:

- **D99-A. The kinds that are judgments**, as "The toast's call sites", with the
  list of `say`'s outcomes, gives them.
  Not taken: D99-B, by today's tones only.
- **D100-A. The two toasts with Show are questions**, as D78-A says.
  Not taken: D100-B, the still-open warning an amber warning with its button.
- **D101-C. A "Cube offline" stays until the Cube is back** (the owner's).
  The notification kinds are as the table under "Kinds", and `cube_offline` is a
  warning that does not time out: it stays until the Cube is back, when it is
  taken back with `cancel()` and "Cube back" shows as a success.
  "Cube back" can be switched off (`internal/notify/rules.go` sends it only
  where it is on), so the page also takes the warning back when it sees the Cube
  connected.
  Not taken: D101-A, a warning timed as any other; D101-B, an error.
- **D102-A. A notification takes the time of its kind**, as any message.
  Not taken: D102-B, a notification keeps 10 s.
- **D103-A. The arrows of the open pile are labelled** "Scroll up" and "Scroll
  down".
  Not taken: D103-B, the test page's "Newer messages" and "Older messages".
- **D104-A. Keys in the open pile** (the owner's): Up and Down move by one card,
  Page Up and Page Down by one page, Home and End to the ends.
  With the pile closed they keep their usual meaning.
  Not taken: nothing was named.
- **D105-C. The keyboard opens the pile** (the owner's): when Tab or Shift+Tab
  would reach any card, the pile opens.
  The keyboard's focus only, not a click's.
  Tabbing past the last one leaves and closes it, Escape closes it and puts the
  focus back: no keyboard trap.
  Not taken: D105-A, a card in the tab order and Enter opening the pile;
  D105-B, only its buttons.
- **D106-A. The app's own page takes the defaults**: medium, not staying until
  closed, 40 %.
  Not taken: D106-B, the settings of the server open in the app.
- **D107-A. Question boxes and the toast**: until Block 10 the calls before four
  questions of `connect.js` drop only the messages that have a time; from
  Block 10 the column steps aside while a question box is open and drops
  nothing; only a sign-out drops all.
  Block 10 built the column's step aside and left the four calls, which
  Block 14 took out (D133-A).
  Not taken: D107-B, they drop everything, as today.
- **D108-A. `cancel()` is built, `replace()` only declared.**
  Not taken: nothing was named.
- **D109-A. A repeated key starts the time anew**; the card stays where it is.
  Not taken: nothing was named.
- **D110-A. No release is cut between Blocks 4 and 10**; if one is wanted,
  Block 4's list gets a limit of its own for that time.
  It ended with Block 10's merge.
  Not taken: nothing was named.
- **D111-A. A call made before the parts have loaded is kept** until they are
  there.
  Not taken: nothing was named.
- **D112-B. Messages are on top of boxes** (Block 10): of the password box, and
  of a box in the browser's top layer.
  The question boxes are the exception (D107-A).
  Accepted: on a phone a message may cover a box's buttons until closed.
  Not taken: D112-A, a message lies under the password box until it closes.
- **D113-B. A text may carry tags** (the owner's): only `b`, `i`, `code` and
  `br`, without attributes, not full HTML, read only from the app's own
  translated texts.
  Not taken: D113-A, a message as a string or a list of strings and `{ code }`
  parts.
- **D114-A. Where a tooltip has no room above, it opens under its button.**
  Not taken: nothing was named.
- **D115-A. The readings of the plan's author and of the page's builder are
  built as written**: pointing at "hide previews" holds the ladder; a resting
  focus holds as a resting mouse does (30 s); a text selected in a card stops
  that card; a preview counts when the front card has no time.
  A card that the keyboard reaches opens the pile instead (D105-C), so the
  resting focus is that of the column's buttons, of a card focused by a click or
  by the app, and of Block 4's list.
  Not taken: nothing was named.
- **D116-A. A caller can give a message's time** (Block 4): 0 it stays, -1 by
  its length, even for an error or a question; left out, by its kind; any other
  number the milliseconds, as `Result`'s `timeout` has it.
  "Messages stay until closed" wins over -1.
  Not taken: no caller names a time (v1.1).
- **D117-A. Buttons and links** (Block 4): a message takes a list of buttons and
  a list of links, left of the ×, wrapping onto a new line where they do not
  fit; a button does its own thing and closes the message, a link opens and
  leaves it; by convention at most two buttons; a button makes the message a
  question, a link alone does not.
  Not taken: one `action`, as today.

Settled with no setting (the owner's, 2026-12-16): the pile is at the foot
(D88-A), the guard after a move the page makes by itself is 1 s, and there is
one count per kind (D93-A).
The pile's frames stand at the card's height (D84-A).

What the blocks raised while they were built, answered by the owner and
recorded in v1.3 from the NOTEs of Blocks 4 to 13:

- **D118-A. An arriving card is guarded for 1 s** (the owner's, 2026-12-18:
  "Keep it").
  A card that arrives is guarded like a card the page moved:
  its ×, its answers and its links are dimmed and do nothing for 1 s,
  so that a quick second press does not dismiss, unread, the card that has just
  come.
  v1.2 named only the cards the page moved;
  Block 10 built the arrival's guard as the test page has it, and asked.
  Not taken: to drop it (one branch of `watch()` in `toaststore.ts` goes, with
  the tests that wait for an arrival's guard).
- **D119-A. What takes the page's own lines back** (Block 5; the owner's,
  2026-12-18 and 19: "Confirm all four recommendations").
  On `main` a read that worked hid the message line whatever it said,
  so a success, an error and a state were all gone at the next read;
  the plan's table says a success goes by its time, an error stays until its ×
  and a state has neither, and names no wipe.
  So the lines go as the table says, and only these take one back by name:
  a read that works takes back a state ("cannot load") and a write that was not
  sent (`takeBackStale` in `app.js`), and `changeLanguage()` takes back a state;
  a sign-out, and another user's sign-in after a 401, take back every line the
  plain scripts wrote (`forgetLines` of `components.js`);
  a Cube chosen takes back the message line, as before, since it is about the
  Cube left.
  A read that works and the stream's reconnect or resync leave a success or an
  error until its time or its × takes it away.
  Not taken: `takeBackStale` hiding the message line whatever it says, as
  `main` did.
- **D120-A. A result line's × may wrap alone onto one more line at 390 px**
  (Block 6; the same words).
  The × is Block 3's: inline after the text, 24 px wide with a 4 px margin,
  with no height of its own.
  A text that fills its last line gives up that width by wrapping the × onto a
  line of its own (the restore's refusal shows it at 390 px);
  for a longer text the × costs one line of the dialog.
  It stays so until a real phone shows a problem.
  The fix then reserves the × beside the text (padding on `.result-closable`,
  the × at the top right), which also moves it away from a short text.
  Not taken: that fix now.
- **D121-A. The error lines of dialogs and forms have the error colour**
  (Block 6; the same words).
  `.password-ask-error`, `.second-error` and `.unlock-error` carried the class
  `bad` but no rule coloured them, so they stood in the text's colour where
  `.sb-restore-dialog p.bad`, `.repair-result.bad` and `.cubes-msg.bad` are red.
  Each now has a `.bad` rule in `--bad`, so that the themes and the colour
  schemes follow it;
  the same gap was found in six more lines and each is given its rule:
  `login-code-error`, `login-keep-failed-text`, `keep-open-msg`, `new-box-msg`,
  `restore-result` and `repair-name-note`.
  Two lines that carry `bad` keep their own colours:
  `new-box-refused`, which stands in a notice with the notice's pair of colours,
  and `update-ask-said`, which is the warning's amber.
  Not taken: nothing was named.
- **D122-A. The open pile's Tab order is the screen's** (Block 11; the same
  words).
  The plan says Tab reaches a card, a button or a link in it, and says nothing
  of the order once a card was sent to the back or moved on by itself.
  In the order of arrival the first Tab into an open pile could land on an older
  card in the middle of the column, and Tab and the keys Up and Down (the
  screen's order) would disagree (WCAG 2.4.3, focus order).
  So the open pile puts the cells in the page in its own order, the front card
  with its bar at the foot first and then up, and puts them back in the order of
  arrival as it closes;
  only a pile whose order differs from the order of arrival moves a cell.
  Preact moves a cell with `moveBefore` where the browser has it, which keeps
  the focus;
  by `insertBefore`, a node that is moved lets go of the focus with a `focusout`
  that has no related target:
  the column then says that it is being drawn (`holdFocus` and `drawing` of
  `toastinput.ts`), so that the `focusout` is no Tab that leaves the pile,
  and the control that held the focus gets it back.
  Only Chromium without `moveBefore` is tried (D132-A).
  Not taken: Tab in the order of arrival (`byRank` goes, with the restoring
  branch of `holdFocus` and `drawing`, and `docs/ui.md` says so again).
- **D123-A. The "?" is pushed in where the help takes the whole window**
  (Block 13; the owner's own idea, 2026-12-20: "Build pushed-in ?").
  The plan names no close control for the help's box, and says that where less
  than 240 px are free above the bar (`HELP_ROOM`) the box takes the whole
  window, over the "?":
  there "the ? again" is gone, and a phone browser has no Escape,
  so the way out was a tap in the 16 px strip around the box.
  The owner chose none of the three options the NOTE put (keep it, a × in the
  box's head, the same × always) but this:
  the "?" stays where it is and the box draws its own, pressed, in the same
  place, so that pressing it closes the box.
  It is a deviation from the plan's whole-window close control.
  Built so, only where the box takes the whole window; with room above the bar
  the box draws none:
  - `popup.ts` tells the part after every placing whether the box took the whole
    window (`Floating.placed`, `Float`'s `placed`), and the box then draws a
    `HelpButton` of its own in the pressed look (`active`,
    `aria-expanded="true"`, the same name, tooltip and `aria-controls`),
    fixed in the window where the bar's button is, to a px;
    it is in the box's foot, after the body, so that Tab from the body reaches
    it, and the focus on it does not close the box.
    The bar's button lies in the front card's cell, which is below the box's
    layer and cannot be raised, which is why the box draws its own.
  - The bar's "?" is `inert` while the box has one of its own, not
    `aria-hidden`, which leaves a button in the Tab order:
    one "?" is reached and one told at any moment, set at once, so that the
    focus which Escape and Back give to the bar's "?" finds it ready.
    The box has a gutter at its left, a button and a gap wide, so that no text
    runs under the "?".
  - A press by the mouse or a finger on the box's "?" closes the box and leaves
    the focus on none; Enter or Space on it, a click without a pointer, closes it
    and gives the focus to the bar's "?", as Escape does.
    The focus that rested on the bar's "?" as the window was made short goes to
    the box's, and back as it is made high.
  - **Back.** In the app, Back and the swipe gesture run
    `MassimoParts.closeTop()` in the page, which closes the box opened last as
    Escape does, the help among them, with room above the bar and without.
    In a phone browser boxes push no history entry, so Back does not close the
    help: it goes to the previous page, and that page change closes every open
    box (`dismissPopups`) or, on the first page, leaves the site.
    This holds for every box of the page, not only the help.

  Not taken: to keep the box as v1.2 had it; a × in the box's head; the same ×
  always.
- **D124-A. The House tile stays a card, with a hidden Rooms title** (Block 8;
  the owner's, 2026-12-20: "Keep as built").
  The plan contradicted itself: its table of the headers put the house among
  the page titles (`h2`), and its list of cards put the house, the room tiles
  and "Devices without a room" among the cards.
  A page whose first title under the product's `h1` is an `h3` skips a level,
  and the House tile is not always there (`rooms.js` hides it for a Cube
  without a thermostat).
  Built so: the House tile, the room tiles and Devices without a room are `h3`,
  looking as the `h2` they were;
  Rooms has `h2#rooms-title`, class `visually-hidden`, with the text of the
  Rooms button's name (`nav.roomsTitle`), shown and hidden with the page,
  before the home notice (`#home-notice`, the reason a page is empty).
  Not taken: the House tile as the page's `h2` itself, where Rooms would have no
  `h2` while the tile is not shown, and its room tiles would skip from the `h1`
  to an `h3`.

The open points of v1.2, and those the NOTEs found.
D125-B is the owner's answer of 2026-12-16, recorded here;
D126-A to D132-A were confirmed as recommended on 2026-12-21
("Confirm all recommendations"), each re-read against `main` that day;
D133-A is the owner's answer of the same day to the finding of Block 10's text;
D134-A is the owner's later word of the same day that four of them are built.

- **D125-B. "Cube offline" and "Cube back" for a Cube that is not shown**
  (v1.2's open point 20; the owner's, 2026-12-16; built in Block 4, #774).
  The server sends a user's notification of any Cube on every event stream the
  user has open (`streamNotification` in `internal/server/push_api.go`,
  `docs/api-v1.md`), so that the page shows both for every Cube.
  A notification about a Cube that is not shown names that Cube in its title,
  where its text does not and the user has more than one Cube;
  Web Push texts are unchanged.
  The plan recommended A, the warning going by the read of the Cubes alone.
  The point is closed.
  Not taken: D125-A, no server change.
- **D126-A. Clear all's box is quiet for a screen reader.**
  The box (Block 11) lies in the column's polite live region and has no `quiet`
  (Block 13's `Float` property), so a screen reader may read its text as it
  opens;
  the help's box has it.
  Re-read: `toastclear.tsx` drew its `Float` without `quiet`.
  Built in Block 14.
  Not taken: to leave it.
- **D127-A. `prefs.saveFailed` and `log.markFailed` stay up after a later
  success.**
  They stay on the message line after a later push of the same thing
  succeeds.
  They did so before Block 5: only a read took the line back, and a read is rare
  (a sign-in, a Cube chosen, the stream's reconnect).
  Re-read: `login.js` and `src/log/alerts.ts` still say them with
  `showMessage`, as an error of the page's own, which stays until its × or a
  sign-out takes it away.
  Carried at retirement by v1.3; taken up in Block 15 (D134-A).
  Built in Block 15: what `showMessage` returns takes that message back, only
  while the line still says it.
- **D128-A. `#update-backup` is a hand-drawn paragraph, not a `Result`.**
  It is in `Software.tsx` and in no table of the plan;
  `test_error_texts.py` reads it as a plain paragraph, the other two lines of
  Software as result lines.
  Re-read: still a `<p id="update-backup" class="muted small">`.
  Carried at retirement by v1.3; taken up in Block 15 (D134-A).
  Built in Block 15: a `StateLine`, read as a result line by the tests.
- **D129-A. Tab from the help box's last control leaves the page.**
  The browser's own controls take the focus, and no focus event reaches the
  page, so `Float`'s `leave` cannot close the box then:
  it stays open until the focus comes back and moves, or a press.
  The test leaves the box by Shift+Tab, which stays in the page.
  Carried at retirement by v1.3; taken up in Block 15 (D134-A).
  Built in Block 15: a Tab without Shift on the box's last control closes it.
- **D130-A. The box's frame-by-frame following of the bar is untested.**
  The help's box follows the bar frame by frame while the bar moves by a
  transition (about 350 ms), by `requestAnimationFrame`, and once more at
  `transitionend`.
  Only the last is tested
  (`test_a_front_card_the_app_takes_back_while_the_help_is_open_leaves_the_box_by_its_button`
  fails without it):
  the tests' paused clock fakes `requestAnimationFrame` too,
  so the frames in between do not run.
  Carried at retirement by v1.3; taken up in Block 15 (D134-A), the test first.
  Built in Block 15: the transition is held at a fraction of its time, and the
  box was found to follow the bar by the frames already.
- **D131-A. `push_renew` has a row under "Kinds".**
  It is info (a Web Push alone; its text says to open the page), by the rule for
  a kind the page does not know.
  The row is in the table under "Kinds" since v1.3;
  `notify.js` needs no change.
- **D132-A. Not tried by anyone** (carried at retirement, to the owner's phone
  checks and to CI's Android jobs):
  - a real phone and the app's WebView: a finger's long press and
    `-webkit-touch-callout: none` (D97-A; Chromium drops the property, the test
    reads that `contextmenu` is prevented), the swipe, the finger claims of Clear
    all's box and of the scroll arrows, a finger scrolling in the help's box,
    a tap on the box's own "?", and a smooth wheel's or a touchpad's bounce
    (the tests send wheel events through the browser's input);
    whether the system's long press at about 0.4 s comes before the tooltip's
    0.5 s hold;
  - Firefox and Safari: the `insertBefore` path of D122-A, the `tabindex` on the
    help box's body, `:focus-visible` after a script's focus, and how another
    engine counts a visually hidden title or a closed fold (`checkVisibility`,
    Block 8's walk);
  - a real screen reader, whose announcements the tests read as attributes
    (`aria-hidden`, the roles, `aria-live`, `aria-expanded`): the column, the
    role that now sits on a result line's text span, a field's limit that is not
    in the page while the value is in range, and a room tile's `h3` inside its
    `button.room-name-btn`, whose children ARIA calls presentational (whether
    TalkBack and NVDA list it as a heading is not known; it predates Block 8);
  - German, French and Polish long titles at 390 px (Block 8's screenshots are
    English only), the first-run setup card and a Cube in error as states of
    the heading walk;
  - the four instrumented Android tests, which the builders compiled and none
    ran: CI's Android job runs them.
  What is known of the WebView's floor: `Array.prototype.at`, the CSS
  `translate` property and `inert` are used with no fallback (Chromium 92, 104
  and 102), and the shared code already needs `dialog:modal` (Chromium 105),
  so Block 10 does not raise it.
- **D133-A. The app's connect page drops nothing before its questions** (the
  owner's, 2026-12-21: "EXEC 14 with it").
  `connect.js` called `hideToast()` before four of its questions, Sign out of
  all, Forget all, Forget login and Remove server, which took away every message
  that has a time;
  D107-A says the column steps aside for a question box and drops nothing, and
  Block 10 built that for the connect page too (the bundle mounts the same
  column, `toastover.ts` finds the boxes by their class), but left the four
  calls, as its text said.
  Shown on the connect page (Block 14): with the calls in, the column was aside
  at the first question and the message that has a time was gone;
  with the calls out, the column is aside for each of the four boxes and the
  message is in the store while each is open and after it closes;
  with any one of the four put back alone, it is gone.
  So the four calls go, with the comments that said why (a message would cover
  the box on a phone: the column is aside, so none does).
  `hideToast()` itself stays, with its tests and its docs: no script calls it
  now, and whether it goes is not decided here.
  Not taken: the four calls stay, carried at retirement.
- **D134-A. Four of the carried points are built, in one small Block 15** (the
  owner's, 2026-12-21: "PLAN++ 15 with D130", after the evaluation that D127-A,
  D128-A and D129-A are small and that D130-A can be tested).
  D127-A, D128-A, D129-A and D130-A stop being "carried at retirement"; their
  texts above stay as the finding of each.
  Built so, in one block:
  - D128-A: `#update-backup` becomes the shared line of a hint or a state
    (`StateLine`), as Block 7 drew the other two lines of Software;
  - D127-A: a failed save's line on the message line is taken back by a later
    save of the same thing that works, and by no other: what `showMessage` says
    can be taken back by what it returned, and only while the line still says
    it, since the line is shared; `pushPreferences` of `login.js` and
    `saveLogSeen` of `src/log/alerts.ts` use it;
  - D129-A: a Tab without Shift on the last control of a box with `leave`
    closes the box (`popup.ts`), the Tab going on as it does;
  - D130-A: a test of the box's following of the bar by the frames, with the
    bar's transition paused at a fraction of its time.
  D130-A was tried first: a paused transition holds the bar where the test
  reads it, and the test depends on no time, so it is built;
  the box already followed the bar, so the code is not changed for it.
  Had it not, it would not have been built, the code not changed for it, the
  reason said, and it would have stayed carried.
  D132-A stays carried: it needs a phone, a WebView, other browsers, a screen
  reader and a finger.
  Not taken: all four stay carried at retirement; D127-A to D129-A built
  and D130-A carried without trying it.

D74 is Dropdowns' (the follow-up of its Block 21), not this plan's.

The flags, shown to the owner, who did not object:

| What the line is | × | Timeout |
|---|---|---|
| a success, a warning, an info message | on | automatic (D68-J) |
| an error | on | none: it stays |
| a field's hint, "cannot load", "Restarting…" (a state, not a result) | off | none |
| a toast with a result | on | as for success or error |
| a toast with a button that does something (D78-A) | on | none: it stays |
| a "Cube offline" notification (D101-C) | on | none: until the Cube is back |

A notification's toast takes its kind's time (D102-A),
but a "Cube offline", which stays until the Cube is back (D101-C).
A caller may give another time (D116-A).
Room tiles' success lines last the automatic time and have the ×.
The component pauses its time while the pointer or the keyboard focus is on the
line, keeps a closed line closed when the page draws again,
and gives the focus back to the control that caused the line when × is pressed.
The tick on a Save button and the "Copied" bubble are no result lines and stay
as they are.

With D67 the owner was told, and did not object:
no date of a password change was stored, so the badge needed a new column and
a migration, set wherever a password is set;
an existing account shows no badge until its next change.

**Not in this plan:** whether tidying the card heads and help buttons gets a
plan of its own is undecided
(the evaluation of 2026-12-16 about UI components, in `GUIDELINES/messages/`).

### Open decisions

None.
The open point 20 of v1.2 is closed (D125-B), and the points the NOTEs found
are decided (D126-A to D134-A):
D126-A and D133-A are built in Block 14 (#840), D131-A is done in v1.3,
D127-A to D130-A are built in Block 15 (D134-A), and D132-A is carried at
retirement (under "Open points").

## Analysis

Read on `origin/main` of 2026-12-21,
"fix(ci): The app's jobs run for a change to any source of the connect page's bundle (#836)";
v1.2 read it of 2026-12-16.
Paths below are under `internal/server/ui/` where they start with `src/` or
name a page file.

### What Blocks 1 to 3 left on `main`

- **The password's date (Block 1, #745).**
  `users.password_changed_at`, migration `0203_password_changed_at`
  (`docs/store.md`: the table of every writer of a password and what it does to
  the date), carried by `GET /api/v1/me` and the users routes, only with a
  password.
  Nothing more of it is open.
- **My profile (Block 2, #749).**
  The badge "changed {date}" in Change password's summary; a change taken says
  "Password set." or "Password changed." in a toast and closes the section,
  a refusal stays in the open section's line.
  Block 12 added a second badge, on Second factor.
- **The result component (Block 3, #751, and its follow-up "A result line's time
  runs only while the line can be seen").**
  `src/shared/result.tsx`, `Result`, its row in `docs/ui.md`.
  What Blocks 4 and 5 rely on:
  the time run and "closed" are kept with the outcome object, so a redraw or
  another place neither restarts the time nor brings a closed line back;
  the time counts only while the line can be seen (`checkVisibility`, looked at
  every quarter second) and stands while the pointer or the focus is on it;
  × gives the focus back to the control that caused the line (`lastUsed`);
  `ResultLine` takes the flags from the outcome: a success has × and the
  automatic time, an error × and none, a state or a hint neither.
  Its automatic time was `msOf` with `AUTO_MS` 10 s: Block 4 replaced it with
  D68-J's one function for lines and toasts (`autoMs` in `src/shared/time.ts`).
- **The time of a message after D68-J** is its characters divided by the
  reading speed, at least 2 s and at most 15 s.
  At medium, 40 characters stay 3.3 s and 120 characters 10 s; the longest
  outcome that has a time, `connect.loginOffLeft` (a warning toast of the app;
  243 characters in German, English 211, French 236, Italian 234, Dutch 229,
  Polish 241), stays 15 s at medium and slow, and 11.7 to 13.5 s at fast.

### Result lines

The 48 `ResultLine` uses moved in Block 3, and the lines drawn by hand moved in
Blocks 5 to 7, so that every result the UI shows is `Result` or `ResultLine`.
The classes: **S** a success (× and the automatic time), **E** an error or a
refusal (× and no time), **St** a state and **H** a field's hint (neither).

- **The plain scripts' lines** (Block 5): `#message` (S a room deleted, E, St
  "cannot load"), `#cubes-msg` and `#cube-page-msg` (S, E), `#unlisted-msg` (S,
  E; its 5 s fade is gone), and on the app's page `#add-msg` (H), `#app-msg` (E),
  `p.server-msg` of a server's panel (E), and `#found-state` and `#core-status`
  (St), which the first plan gave to Block 7.
- **Errors drawn by hand** (Block 6): the password box, the second factor box
  and forms, My profile's factor forms, the unlock dialog, the sign-in card, the
  restore dialogs, the repair box and Software's update question.
- **States and hints** (Block 7): failed loads, a stored backup's own error,
  restart and progress lines, a field's hint and the rule under a password.
- **No result lines**, and left as they are:
  the lasting warnings (`Notice`, `.notice`, `#home-notice`,
  the warnings about a choice in Restore, Targets and keys, the app's
  `#add-warn`), the Save button's tick, the "Copied" bubble,
  and `#boot-error`, which shows where the parts may not have loaded;
  and `#update-backup` of Software, a hand-drawn paragraph that no table of the
  plan named (D128-A), which Block 15 drew as a state line.

### The toast's call sites

Before Block 4 the page had one toast, `#toast`, drawn by plain code,
a newer toast taking the place of the one shown.
Block 4 replaced it with the list `#toasts` and, in `components.js`,
`showToast(text, { title, kind, buttons, links, timeout })`,
a thin wrapper of `MassimoParts.toast.create` that returns the handle and keeps
a call made before the parts have loaded until they are there (D111-A);
`hideToast()` takes away the messages that have a time (no script has called it
since Block 14), `clearToasts()` every message (`login.js`' sign-out).

The nine `showToast(` call sites and the kind each takes (D92-A, D99-A, D100-A):

| # | Call site | Kind | Time |
|---|---|---|---|
| 1 | `connect.js`, `say` (41 callers; app) | error where it was `bad`, else success, warning or info (below) | errors stay, others by reading time |
| 2 | `src/header/send.ts`, `discoverCubes`, the answer: Cubes found, with Show for who may open Cubes | question | stays until answered or closed (D78-A) |
| 2 | the same call: none found, or found without the right to Show | info | reading time |
| 3 | `src/header/send.ts`, `discoverCubes`, the failure | error | stays |
| 4 | `src/profile/send.ts`, `runner`, a failure of My profile | error | stays; a later change that succeeds takes it back |
| 5 | `src/profile/send.ts`, `passwordRunner`, "Password set." or "Password changed." (Block 2) | success | reading time |
| 6 | `src/profile/index.tsx`, the `onView("me")` handler, a key revoked at sign-in | info | reading time |
| 7 | `src/signin/Owner.tsx`, `doneToast`, setup done | success; warning where it says the login by fingerprint was not kept | reading time |
| 8 | `src/signin/Owner.tsx`, `doneToast`, the server is still open | question | stays until answered or closed (D78-A) |
| 9 | `notify.js`, `notifyToast`, a notification | by what it reports (under "Kinds") | by its kind (D102-A); a "Cube offline" stays (D101-C) |

`connect.js`' `say` is one of them with 41 callers.
Rows 1, 2 and 6 to 8 hold judgments about the kind (D99-A, D100-A).

`say`'s outcomes that are neither a plain success nor an error:

- **info**, as the app finishes by itself later: `connect.signedOutPending`,
  `connect.signedOutLocal`, `connect.loginOffPending`, and a removal that only
  waits for the server (`connect.removedPending`);
  also a removal where the app ends what is left by itself and nothing is
  refused or listed, although its answer lists the waiting keys and sessions
  (Block 4: the first plan's two rules for that outcome overlapped);
- **warning**, as a key or a session stays valid or listed and the user may
  act: `connect.loginOffLeft`, `connect.loginOffLocal`,
  `connect.forgotAllPhone` with keys left or listed, and a removal with keys
  left, refused or listed, or sessions not ended;
- **success**: every other.

### The toast as specified

The owner set these rules on the test page between 2026-12-15 and 2026-12-16
(model J, up to the page's round 21) and wants no further test page:
what is built is checked on the app itself.
Blocks 4, 10, 11 and 13 built them;
where one built otherwise, the text below says so or the block's text does.
Where two statements differed, the later one holds.
A statement that is a reading of the plan's author or of the page's builder,
not the owner's word, says so.
Times and sizes are named constants in one place, not settings, but for the
three settings of D75-E and D81-A's two fractions.

#### Kinds

There are five (D92-A), listed in this order: **error**, **question** (a toast
with a button that does something), **warning**, **success** and **info**.
Each has a colour token of its own for the card's edge and the frames, and a
sign of its own (a shape): error an octagon with "!", question a circle with
"?", warning a triangle with "!", success a tick, info a rounded square with
"i".
The colours are `--bad`, `--accent`, `--warn-mark`, `--ok` and `--muted`, no new
token; all must read in light and dark, also the gray edge of an info card over
the dimmed page of the open pile.
In the graphite scheme the accent is gray: there the sign tells question from
info (on a card, the question's button does).
Texts say "question", never "action".
A button makes a message a question, whatever kind its caller names; a link
alone does not (D117-A).

A notification is no kind of its own: it takes the kind of what it reports.
The kinds the server sends (`internal/notify/notify.go`) map so:

| Notification | Kind |
|---|---|
| `cube_offline` | warning, and it stays until the Cube is back (D101-C) |
| `cube_online` | success |
| `window_open`, `battery_low`, `battery_weak`, `frost` | warning |
| `device_stale` | warning (D101-C) |
| `device_error` | error |
| `server_backup_failed` | error |
| `paired` | success |
| `cube_found`, `update` | info |
| `push_renew` (a Web Push alone; its text says to open the page) | info (D131-A) |
| `second_factor`: `wrong_code`, `recovery_used`, `codes_closed`, `off`, `reset`, `unlocked`, an event the page does not know | warning (D101-C) |
| `second_factor`: `on`, `renewed` | success (D101-C) |
| `second_factor`: `code` | info (D101-C) |
| a kind the page does not know | info |

The map sits beside `notifyToast` in `notify.js`.

#### Layout

At the foot of the page, bottom right, 16 px from the window's edges, in one
card width (up to 380 px, less on a narrow window so that the two steps fit).

- Closed, from the foot up: the pile's front card with its bar; behind the card
  up to two hidden pile cards as frames, at the card's height, each stepped 6 px
  up and to the right, with a left mark in its tone; then the previews, newest
  on top, 8 px apart;
  then the "hide previews" button above the topmost preview, right-aligned.
- A closed pile of two cards keeps room for one frame only.
- The backmost card and the previews stand at the page margin, so the front
  card stands 6 px to the left of it for every hidden card (at most two) and
  moves back as the pile shrinks; a card the user is on keeps its side.
- Open: every card left-aligned in one column, the front card at its foot, the
  bar below it at the foot of the window; all gaps are equal (8 px).
- A single card, or the lowest card where there is no pile, carries no bar.
- The web page's "back to top" button (`.icon-btn.to-top`, bottom right) sits
  where the column is: while the column holds messages it moves up above the
  column (D98-A).
- The page's size values are a starting point (36 px to press and a bar of
  42 px, 44 px and 50 px on a coarse pointer); the app's own rules hold where
  they differ (24 px at the least, Block 3).

#### Over boxes (D112-B)

The column lies on top of every box, but for question boxes.

- Above the password box: the column is outside `#page-root`, the part that box
  makes inert, and above its layer.
- Over a box in the browser's top layer (Restore a backup, the second factor
  box, the app's connect boxes, and `FormsDialog` by the same rule): the column
  moves into the open dialog, the topmost one where two are open, since outside
  a modal dialog everything is inert.
  It goes back when the dialog closes.
  Checked in Chromium on 2026-12-16: a popover shown above a modal dialog from
  outside it gets no click, one moved into the dialog does.
- While a question box is open the column steps aside and drops nothing
  (D107-A).
- Accepted: on a phone a message may cover a box's buttons until it is closed.

#### The front card and its bar (D84-A, D93-A)

`PileFront({ behind, card, bar })` draws the front card and the bar as two
adjacent boxes of one width and the same left edge, 4 px apart, each with its own
border: the card keeps its kind's edge, the bar has a 4 px gray left border and
is a slot, nothing passes through the wrapper.
The bar is 42 px high with a mouse (36 px buttons) and 50 px with touch (44 px
buttons).
The frames of the hidden cards are drawn from `behind`, an array of at most two
kind names, each with a left mark in its kind's colour.
The wrapper owns the layer behind the card and the frames, which ends at the
card's foot, and the swipe, which drags the card box only;
the bar and the frames stay where they are.

The bar shows when the pile holds two or more cards, or while the pile is open,
with a lone card too.
It takes room only then; none is reserved.
From left to right it holds:

- "?", the help (only in the bar);
- the counts, a sign and a number for each kind present, of the pile's cards
  while closed (not of the previews, not of a card that still waits to arrive),
  of all cards while open;
  where the width is short, a two-digit number goes under its sign;
- "send the front card to the back" (the one-line basket with an up and a down
  arrow), only while closed, off with nothing behind the front card;
  or "Clear all", only while open;
- at its right end the pile's toggle (the three-line basket, its chevron
  flipped to open).

A card's × stands bottom right on its row, and only buttons and links stand
left of it.

#### The card

A created date-time, small and gray, above the text (in the page's language);
an optional title in bold; the text; the buttons and links left of the ×;
an edge in the kind's colour (the app's variables, not the page's own palette).
The text can be selected.
Only the copy icon copies (D87-A): `CopyPair` around the message and around each
`<code>` of it, which its tags give.
A finger or a pen held on a card gets no context menu; a right-click and the
keyboard's menu key are unchanged; a link keeps its menu (D97-A);
on iOS `-webkit-touch-callout: none` does the same.

**Buttons and links (D117-A).**
A message takes a list of buttons and a list of links.
They stand left of the × and wrap onto a new line where they do not fit.
A button does its own thing and closes the message;
a link opens and leaves it.
By convention a message has at most two buttons.
A button makes it a question; a link alone does not.

**Tags (D113-B).**
A text may carry `b`, `i`, `code` and `br`, without attributes, and no other
HTML.
Tags are read only from the app's own translated texts, before names are filled
in;
a plain string (a server's error, a name, a notification's content) is never
read for tags.
Anything not on the list shows as written, so `users.keyShown`, with its
`<key>`, and `serverbackup.restore.filesText`, with its `<name>`, stay as they
are.
Tags do not count in the reading time and are not copied;
`br` copies as a new line.

#### Time

- A message's **reading time** is the number of characters of its title, text
  and links, tags not counted, divided by the user's reading speed (fast 18,
  medium 12, slow 8 characters a second), in proportion, at least 2 s and at
  most 15 s (D68-J).
  At medium, a text of up to 24 characters stays 2 s, one of 60 characters 5 s,
  one of 180 or more 15 s.
  The time is read when the message is added: a change of the speed touches the
  messages added after it.
- By its kind, an error or a question has no time (it never times out), and a
  success, warning or info has its reading time.
  A caller may give another (D116-A): 0 it stays, -1 its reading time, for an
  error or a question too, any other number the milliseconds.
  With **Messages stay until closed** no message has a time, whatever its caller
  gave; a result line keeps its time (the setting is for messages, and its help
  says so).
  In the rules below, "a success, warning or info" stands for every message that
  has a time, and "an error or a question" for every message that has none (the
  author's reading).
- A new toast is a preview above the pile.
  A success, warning or info whose time is up to 10 s (at medium, a reading time
  of up to 120 characters) *leaves for good* after it counts down its full time
  as the lowest preview.
  Any other toast is *bound for the pile*: it runs its own 5 s from its arrival
  (D79-A), and goes into the pile, at its back, once those are used up and the
  ladder falls.
- The pile's front card: a success, warning or info counts its full time from
  the moment it becomes the pile's first (a card that becomes the first restarts
  at its FULL time), and leaves for good at the end, off to the right;
  an error or a question takes its turn of 15 s and then goes to the back,
  always circling, with a second card behind it; alone it stays.
- While the lowest preview counts, the front card's time stands, whether that
  preview leaves for good or goes into the pile (D91-A).
  With exactly one card in the pile and a short leaving preview, the front card
  counts and the preview waits; where the front card has no time, the preview
  counts (a reading).
  With no pile the preview counts.
  A preview bound for the pile counts its 5 s also while it is not the lowest.
- A card's own time starts once it is visible and runs only while it is not on
  hold; hidden pile cards and waiting arrivals do not count.
- No time runs while any card moves: arriving, leaving, a swipe or a drag, the
  ladder's fall, a card sent to the back, the pile opening or closing
  (D90-A).
- All times stand in the open pile and while the help is open.
- The line along a card's bottom edge shows the time: solid where the card is
  gone at its end, dashed where it moves on (a preview bound for the pile; an
  error or a question always); blue only while it runs, gray while it stands,
  also while a card moves (D80-A, D90-A);
  none for a preview that waits only because the pile is one counting card,
  and none for a preview's line before it is the lowest.
  Where the system asks for less motion, the line steps down in quarters (full,
  three quarters, half, one quarter), and follows a change of the system's
  setting at once (D96-A).
- The ladder falls after the leaving card has gone a third of its way
  (D81-A); where the user closes a card the next is there at once.
  With less motion asked for, there is no wait and no slide.
- Result lines use the same global function and the same speed (D68-J):
  a success line stays its text's time, 2 to 15 s; an error line stays.

#### Holding

The mouse over a card, a press held, the focus.
From Block 11 a card that the keyboard reaches opens the pile instead, where all
times stand (D105-C).

- Holding a preview stops it and every newer one, and the front card;
  a lower counting preview finishes;
  the ladder never shifts (the held card stays where it is, newer ones stand on
  it); new arrivals wait without room (state `waiting`).
- Holding the front card stops its time and the count of a preview that would
  leave for good.
  A held front card does not step up for the bar until it is let go:
  a preview whose time is up goes into the pile, and the bar waits.
- A resting mouse holds for at most 30 s since it last moved; the same for the
  focus (a reading).
  Pointing at "hide previews" holds the ladder (a reading).
  Text selected in a card stops that card alone (the builder's reading, not
  objected to).
- A mouse that moves through a gap of the column keeps what it held for a
  moment (0.25 s on the page).
- Release: the ladder drops and the counts go on.

#### Guards

For 1 s after a move the page makes by itself (a new card pushes the previews
down, a time runs out, a card goes in or out of the pile) the buttons of the
cards that moved, and their swipe, do nothing and look dimmed;
never in the open pile, and never after the user's own close, swipe or answer.
A card that arrives is guarded the same 1 s (D118-A):
its ×, its answers and its links are dimmed and do nothing.
For 0.5 s after an error or a question moves into the place of a card the user
just cleared (× or swipe or answer, pile closed), its × and answers are off,
so that a quick second press does not dismiss it unread.
For 0.5 s after "hide previews" changes its place, it does nothing
(longer where the page moved it).

#### The height limit

"Shown in full" is 25, 40 or 60 % of the window's height, default 40 % (D75-E).
It covers the whole column: the front card and its bar, the frames, the
previews and "hide previews".
Over it, the lowest preview goes into the pile before its time; while a card is
held nothing is pushed out, and the column may pass the limit.
A single preview may stand over the limit, shrunk to its least text, where the
pile with its bar and frames already takes most of 25 % of a short window;
while two or more previews stand, the limit pushes them into the pile.
If one preview and the front card are still over it, their texts shrink,
the longer first down to the other's length, then both alike, to the least of
a timestamp, a text of a row and a half, and the buttons' row;
the shrunk text scrolls inside the card and fades at its foot;
a card under the pointer keeps its size.
The open pile shows every text in full.

#### Gestures

A tap or click on a card (a lone one too), the gap between card and bar, a
frame, the bar's toggle or the layer behind the column's gaps opens the pile,
and in the open pile closes it again (D95-A);
it does not where it is a hold (0.5 s), a drag, a swipe, a text selection, the
second click of a double click, or a press on a button or a link (a bar button
does only its own job).
A swipe to the right, by a finger or a pen (a mouse drag selects text), moves
the card box with the finger (not the bar or the frames), closes it at a third of
its width (`SWIPE_COMMIT_FRACTION`) and else lets it spring back (D81-A).
The layer behind the gaps lets no click or selection reach the page,
holds nothing under a hovering pointer, and lets a finger that drags there
scroll the page.

#### The open pile

- Every card in one column in pile order (not time order): the front card at
  the foot, then the cards behind it in queue order, then the previews;
  the page behind is dimmed.
  The bar stays at the foot; the front card scrolls with the column, which
  fades at its foot (12 px on the page).
- Cards show all their text; no time lines; nothing is guarded.
- The tapped card keeps its vertical place on the screen, even if most of the
  pile is then off the screen, and flashes about 1 s (a steady outline where
  less motion is asked for).
  A tap in a gap flashes the two neighbours, and the nearer keeps its place.
- While cards are hidden above or below, a scroll arrow stands at that end, in
  the look of the "back to top" button.
  A press scrolls one page, with one card of overlap, and to the end where less
  is left.
  A tap where an arrow just vanished is ignored for 1 s.
- Scrolling beside the column scrolls it, never the page; a column taller than
  the window bounces at both ends, one that is not taller only where the wheel
  goes past its foot; a new toast appears at its top and the cards in view do
  not move.
- Escape, a tap outside and the toggle close it; the keyboard opens it too
  (below).

#### The keyboard (D105-C, D104-A)

- When Tab or Shift+Tab would reach a card, or a button or link in it, the pile
  opens, a lone card's too; the focus stays on it, and the card keeps its place
  as a tapped one does (the author's reading).
  A focus that a click or the app gives opens nothing.
- The open pile's Tab order is the screen's (D122-A): the front card with its
  bar at the foot first, then up, as Up and Down go.
- "Hide previews" stands before the cards in the page's order, so that Tab
  reaches it first and not after the previews it hides.
  Shift+Tab into a closed pile with no previews enters at the front card.
- Tab past the last stop of the pile, or Shift+Tab before its first, leaves and
  closes it.
  Escape closes it and puts the focus back where it was before it came into the
  column.
  There is no keyboard trap.
- In the open pile Up and Down move by one card, Page Up and Page Down by one
  page, Home and End to the ends; the focus goes with them (the author's
  reading).
  In a box opened from the bar the keys are that box's.
- With the pile closed the keys keep their usual meaning.
- The closed column's own buttons ("hide previews", "send to the back", the
  toggle, "?") can be reached and pressed by the keyboard without first reaching
  a card.

#### Clear all (D86-A)

A `Float` box (class `toast-clear`, not a `ConfirmBox`: the column steps aside
for those) above the button, right-aligned with it where the room allows
(at 390 px, and wherever the box is wider than the room left of its button,
`Float` moves it in just far enough, its left edge 16 px from the window's),
with a checkbox for each kind present, in the order of D92-A, each with its sign
and its count ("2 errors"); the box's title asks "Clear messages?".
Checked by default: every kind but questions, unless only questions are there.
Its button says how many it clears ("Clear 5 messages") and is off with none.
Cancel, Escape and a press outside close it and leave the pile as it is;
the focus goes back to the button that opened it.

#### The help (D94-A)

"?" at the left end of the bar opens a box above the bar, their left edges in
line: the app's `HelpButton`'s button and a `Float` opened upward.
The box stays inside the window, up to the room above the bar (the whole window
where less than 240 px are free), scrolls inside, follows the bar and closes
with it.
While it is open all times stand.
Where it takes the whole window it draws its own pressed "?" over the bar's,
which is `inert` meanwhile (D123-A).
Escape, a press outside and, in the app, Back close it, and so does a focus that
leaves it by Tab or Shift+Tab (`Float`'s `leave`; the focus is not given back).
The focus goes back to the bar's "?" only by the keyboard:
a press by the mouse or a finger leaves it on none,
since a focus in the front card's cell would hold that card's time.
Its text is in the six languages, formatted with the signs of the kinds, the
line's looks and the bar's icons.
The numbers in it (30 s, 0.5 s, 1 s, 15 s, 40 %) come from the constants and
the settings, so that a change of one changes the text.
The English text, the headings in bold
(the lines on "Cube offline", on Tab and on the keys are the author's wording
for D101-C, D104-A and D105-C):

**About these messages**

**Kinds of message** (a sign beside each):

- **Error**: something went wrong.
- **Question**: you are asked to act. Its button is the answer.
- **Warning**: something needs your attention.
- **Success**: something worked.
- **Info**: something to know.

A notification is one of these, by what it reports.

**How long they stay** (the owner's own words):

New messages first show above the pile.
A success, warning or info with a short text then disappears for good.
Longer ones, errors and questions queue in the pile at the bottom.
A "Cube offline" is queued too: it stays until the Cube is back.

At the front of the queue a message's time starts again: a success, warning or
info leaves after its full reading time, errors and questions go to the back of
the queue.
Point at a message, click or tap it to stop the time and read.

With "Messages stay until closed", in their place:

Messages are set to stay until closed.
New ones first show above the pile, then queue in the pile at the bottom.
None disappears by itself.

Point at a message, click or tap it to read.

**What you can do** (each with the means, grouped by action):

- **Stop the time and read** (the grey line):
  point at it with the mouse (a resting mouse holds 30 s at most);
  reach it with the keyboard;
  tap and hold it (0.5 s or longer opens nothing);
  select its text.
  Holding one above the pile also stops the newer ones and the pile.
- **See all messages** (the open icon):
  click or tap a message: it stays in place and flashes;
  reach a message with Tab;
  again, Escape or a click outside closes the pile.
  In the open pile, Up and Down move by a message, Page Up and Page Down by a
  page, Home and End to the ends.
- **Close a message** (× and an arrow to the right):
  its ×;
  swipe it right with finger or pen, past a third of its width.
- **Answer a question** (a sample "Show" button):
  its button, which closes it too.
- **Learn a button's name**: point at it or hold it.

Buttons are dimmed and do nothing for 1 s after messages move by themselves.

**The time line** (a sample beside each):

- **Solid**: the message disappears when the line runs out.
- **Dashed**: the message then moves on, into the pile or to the back of it.
- **Grey**: the time stands.

Then, only where the system asks for less motion:
"Your system asks for less motion, so the line steps down in quarters."
And always: "All times stand while a message is moving, while the pile is open
and while this help is open."

**The pile** (a sample of the frames and of the counts):

- A bar sits under the front message once two messages lie in the pile, and at
  the foot while the pile is open.
  Frames behind the front message, 2 at most, stand for hidden ones, in the
  colours of their kinds.
- The bar counts the messages in the pile by kind.
  With the pile open, it counts all.
- Newer messages wait above the pile.
  As many as fit in 40 % of the window's height show there in full.
  The rest go into the pile.
- While the lowest message above the pile counts down, the front of the pile
  waits.
  With only one message in the pile, a short one above waits for it instead.
- Errors and questions take turns.
  After 15 s at the front, one goes to the back, if others wait behind it.

**The buttons** (each beside its icon):

- Open or close this help.
- Put the front message at the back of the pile.
- Open the pile and see all messages.
- Close the pile.
- In the open pile: clear messages. You choose which kinds.
- Move the newer messages into the pile.
- In the open pile: scroll up or down.

#### What the app does with a toast it holds

The app may withdraw a toast by key with `cancel()`;
`replace()` is only declared (D85-A, D108-A).
The author's proposal, not objected to: a held card waits for its release, and
in the open pile the card stays, marked *resolved*, until it is closed.

**A "Cube offline" (D101-C)** has the key of its Cube and no time.
It is taken back by `cancel()` when its Cube is back: on the `cube_online`
notification, which then shows "Cube back" as a success, and on each read of
the Cubes that lists the Cube connected, since that notice can be switched off
and one sent while the page had no stream may be lost,
or that no longer lists the Cube among those the server serves (a removed Cube
sends no "Cube back"); a read that failed leaves it.
The event stream carries the notifications of every Cube (D125-B), so the page
hears both for a Cube it does not show.

### The three flows

**A new toast arrives** (`createToast`).

1. The call makes a handle in state `waiting`;
   a call with the key of a toast that is there updates that toast instead and
   starts its time anew (D109-A).
2. The pile is open: the toast stands at the top of the column, the cards in
   view do not move, no time runs; closed again, the column is seated anew.
3. Closed, and a preview is held: the toast waits, without room, until the
   release.
4. Otherwise it appears as the topmost preview and the cards below keep order;
   the cards the page moved are guarded.
5. If the column is over the height limit, the lowest preview goes into the
   pile; if the front card and one preview are still over it, their texts
   shrink.
6. By its kind and its reading time it counts as under "Time": a short success,
   warning or info waits to be the lowest preview; any other runs its own 5 s
   now.

**The lowest preview** (the oldest preview, just above the pile).

1. It counts, and its line shows; while it counts, the front card's time stands
   (D91-A).
   With one card in the pile and a short leaving preview, the front card counts
   instead and the preview waits.
2. A held lowest preview stops, and every newer one with it.
3. A toast bound for the pile shows its line once it is the lowest, dashed; its
   own 5 s began at its arrival.
4. When its time is up it leaves (leaves for good: it slides off; the ladder
   falls after a third of its way) or is due for the pile.
5. A toast due for the pile moves in only when the ladder falls, never because
   the card below merely starts to leave.
6. The next preview is now the lowest; if it is a short toast its full time
   begins now.

**A card arrives in the pile** (its time as a preview used up, "hide previews",
the height limit, "send to the back").

1. It takes the pile's back place (the next number of the queue).
2. If the pile was empty it is now the front card and restarts at its full time
   (an error or a question: its 15 s turn), counting only while visible, not
   held and while nothing moves.
3. Otherwise it is hidden behind; the frames show at most two cards behind the
   front.
4. When the front card's time ends: a success, warning or info leaves for good,
   off to the right, and the pile's next card becomes the first, restarting at
   its full time; an error or a question goes to the back after 15 s if another
   card is in the pile.
5. The cards the page moved are guarded 1 s; a "send to the back" or a "hide
   previews" of the user guards nothing.
6. The count of the bar follows each of these, and the bar comes or goes with
   the second card of the pile.

### Facts that still bear on the toast

What the blocks found about the page and the app, which a later change to the
column meets again:

- **The events carry every Cube's notifications** (D125-B).
  The page's event stream is one Cube's (`connectEvents`), but the server sends
  a user's notification of any Cube on every stream that user has open
  (`streamNotification`), so the page hears "Cube offline" and "Cube back" for a
  Cube it does not show, and by Web Push where this browser gets it.
  The read of the Cubes (`loadCubes`: the poll, every `settings.poll` seconds,
  10 by default and 2 to 3600, and the events that call it) still takes the
  warning back where "Cube back" is switched off or was lost.
- **The boxes.**
  The password box (`PageModal`) makes `#page-root` inert, and the column stands
  outside it (D112-B).
  Restore a backup and the second factor box (`Modal`), `FormsDialog` and the
  app's fingerprint, move and link boxes are in the browser's top layer, where
  everything outside the dialog is inert, so the column stands in the topmost
  one (`toastover.ts`, which finds such a dialog by itself: `connect.js` needs no
  call for it).
  The question boxes (`Question`, `MassimoParts.confirm`) are floats under a
  button, not dialogs, and the column steps aside for them (D107-A).
- **The connect page** bundles `src/shared/` (`tools/uibundle`): a shared part
  calls no global of the web page's scripts but those that page loads
  (`i18n.js`, `components.js`); the guard refuses the build otherwise.
  It has no My settings, so its messages take the defaults (D106-A).
  CI's `changes` step starts the Android jobs for `src/shared/`, the connect
  page's own sources and the page's plain files (`connect.html`, `connect.js`,
  `components.js`, `style.css`, the i18n files);
  a change of `index.html`, `partials/` or other files of `src/` does not
  (`gh workflow run ci.yml --ref <branch>` then).
- **The tests that read the toast** read the cards of `#toasts`;
  the four instrumented tests (`AddLinkTest.kt`, `CodesTest.kt`, `ListTest.kt`
  and `ServerCaTest.kt`) were changed in Block 4, and run in CI's Android job
  alone (D132-A).
- **Touch.**
  Selecting text by a long press on a touch screen, and what Android does with a
  long press, are unverified (D97-A, D132-A).

### The level model (D70-A)

| Level | What it titles | Element | Look |
|---|---|---|---|
| Page | a page | `h2` | the page bar's title |
| Card | a section of the page that folds or stands alone, a tile included | `h3` | the cards' titles of today |
| Group | a titled part of a card | `h4` | today's group title: muted, 1rem, 600, a line above |
| Caption | a small title over a list or a set of fields, in a group, a panel or a form | `h4`, inside a group `h5` | one look: 0.9rem, 600, no line |

No level is skipped, and each level has one look.
The levels are built as common components in `src/shared/`: `GroupTitle` for a
group's title and `Caption` (`caption.tsx`) for a caption; a card's title stays
the `h3` of its HTML partial.
Folds' summaries, panels' names and row labels stay what they are.
A dialog keeps its title and its step titles;
a caption inside it takes the caption's look.

As built in Block 8 (#833), where a page differed from the model:

1. Group titles are `h4`, one look: Notifications' three, Sessions and keys,
   Linked accounts, Appearance's columns, the server backups' Backups, Targets
   and Keys, Integrations' "Waiting for approval" and "Seen on the LAN",
   Update history, and the repair box's title (a muted `GroupTitle` with the
   box's Close in its `end` slot, no line above it).
2. Captions are `h4` with one look (0.9 rem, 600, no line), `h5` inside a group:
   the repair box's entries are `h5`, the users inside an Integrations panel
   `h4` (the panels do not stand under "Waiting"), the help's six sections
   captions.
3. The House tile, the room tiles, "Devices without a room" and the app's
   "Run the server on this phone" are cards (`h3`), looking as the `h2` they
   were;
   a tile's `h3` has a rule of its own, which the card heads keep apart from.
   Rooms has a hidden `h2#rooms-title` (D124-A), and Cube settings a hidden
   `h3.cube-page-name`, the Cube's name, before the Cube's panel, which is drawn
   in no card, so that its repairs follow a card title.
4. The app's Servers `h2` stays an `h2` (the app's page's own title, for a screen
   reader); "On this network", the Add page's only title, stays an `h3` with its
   own look (0.95 rem, 600), since as a caption (an `h4`) it would skip the card
   level; "Server" and "Certificate" in a server's Info are captions.
5. The cards keep their two sizes, a section card's title 1.08 rem and a tile's
   1.1 rem, as before.
6. A dialog, the help's included, is an outline of its own: the rule "no level
   skipped" holds inside each outline.
7. The focus a line in no card gives back skips every `visually-hidden` title,
   and so does the lookup of a card's own title (`shared/result.tsx`).
8. Margins stay with the context, the look with the class: `.caption` is size,
   weight and no line; the plain scripts write the same `h4.caption`.

## Implementation Plan

Each block is one pull request into `main`, built by a Sonnet sub-agent on a
branch from `origin/main`, with the blocks it needs merged;
an Opus sub-agent reviews its diff before the push.
Every block carries its texts in all six languages
(`internal/server/ui/i18n/` en, de, fr, it, nl, pl; a plural key has `.one` and
`.other`, Polish also `.few` and `.many`), its part of the documentation and,
where a user sees a change, a fragment under `CHANGELOG.d/0.19/`
(`<Heading>/claude-uicleanup-<slug>.md`, one bullet of at most three lines).
Commits are signed, cite `AP UiCleanup v<X.Y>, Block <n>` and end with
`Assisted-by:` alone.
Locally the focused Go tests and the new and changed UI test files run, at
`nice -n 10`, the latter in the four cases (390 and 1100 px, English and
German); the whole suites are CI's.
Where a block touches `src/`, its verification includes `make ui`,
`make ui-check`, `go test ./tools/ui-test/idioms/`,
`go test -run 'TestUI|TestParallelOrListed' ./internal/server/`,
and CI's Android job where `src/shared/` changed
(`gh workflow run ci.yml --ref <branch>` where `changes` would not start it:
"Facts that still bear on the toast").
A UI test never waits a fixed time: it moves the page's clock
(`pause_clock`, `page.clock.run_for`, `@pytest.mark.clock`) and waits for a
state (`wait_until`, `animations_done`, `settled`, `frames`), as
`tools/ui-test/test_result_line.py` does;
`go test ./tools/ui-test/idioms/` refuses `wait_for_timeout`.
Third-party code never enters the page but through `third_party/<name>/` with
its licence and note, and `make credits`.
The names this plan gives to new files, symbols, icons, ids and text keys
(`toast.ts`, `icon-basket-one`, `toast.region`, `toastStay` and the like) are
proposals: a builder may take better ones, and says so in the pull request.

### Block 1: The store and the API keep the date a password was set

Merged on 2026-12-14 (#745); the text below is what it did.
Changed `internal/store/` (the migration and its down part and `store.sql`
under `migrations/`, `users.go`, `opaque.go`, `codepassword.go`),
`internal/server/` (`login_api.go`, `opaque_api.go`, `users_api.go`),
`docs/store.md`, `docs/api-v1.md`, `docs/api-v1-openapi.yaml`
and the generated `src/api.d.ts`.

1. Migration `0203_password_changed_at.sql`: the column, `-- min_reader: 202`;
   `0203_password_changed_at.down.sql` drops it.
2. Every writer of the password's table sets, clears or leaves the date as
   "The password's date" of v1.0 said; `store.User` reads it.
3. The upgrade's `PUT` leaves the date.
4. `password_changed_at` in `userView`, the OpenAPI schema, `docs/api-v1.md`
   and `src/api.d.ts`.
5. `docs/store.md`; fragment `Added/claude-uicleanup-password-date-api.md`.

**Verification** (done): a store test for each writer, a server test, the
migration tests, `TestStoreSQL` and the check of `tools/apitypes`.

### Block 2: My profile: the date beside Change password, a toast and a closed section

Merged on 2026-12-14 (#749).
Changed `src/profile/Profile.tsx` and `send.ts`, `src/shared/time.ts`
(a date without a time), the six language files, `docs/ui.md` ("My profile")
and one UI test file.

1. The badge in the fold's summary, none without a date.
2. A change taken: a toast ("Password set." or "Password changed."), the
   section closes, its fields are empty, the focus goes to its title.
3. A change refused: the line in the open section.
4. `me.passwordChangedOn`, "changed {date}", in six languages; fragment
   `Added/claude-uicleanup-password-date.md`.

**Verification** (done): `test_password_date.py` in four cases.
Block 4 moved its toast to the new model; Block 12 added a second badge.

### Block 3: One result component, and every result line is it

Merged on 2026-12-14 (#751).
Changed `src/shared/result.tsx` (new), `badge.tsx`, `action.ts`,
`question.tsx`, `src/rooms/index.tsx`, `Devices.tsx`, `Unlisted.tsx`,
`rooms.js`, the sources of the 48 uses, `style.css`, `docs/ui.md` and UI
tests.

1. `Result`; `ResultLine` takes its flags from the outcome; `Outcome` gets
   `state`; `MassimoParts.rooms.result` passes the mark on for "waiting".
2. The states and hints are marked; `fader`, the runners' `fade` and their uses
   go.
3. Fragment `Changed/claude-uicleanup-result-lines.md`.

**Verification** (done): `test_result_line.py` in four cases with the page's
clock; the tests that pinned 5 s say the new time.
Block 4 replaced its automatic time (D68-J).

### Block 4: Toasts: one model, five kinds, a stacked list, and the time rules

Merged on 2026-12-17 (#774), with the server change of D125-B.
It built the one reading time (`autoMs` in `src/shared/time.ts`, the speed from
a host the web page registers, medium in the app's page),
the handle (`createToast`: `id`, `key`, `state`, `cancel()`, `done`, and
`replace()` declared and failing loudly),
the five kinds with buttons and links (`showToast(text, { title, kind, buttons,
links, timeout })`, `say(text, { kind, server })`, `notify.js`' map),
the store, the card and a plain list (`#toasts`, replacing `#toast`; Block 10
replaced the list with the column), tags (`tTags` in `i18n.js`), the callers
(`showToast` a thin wrapper, `hideToast()`, `clearToasts()`, "Cube offline" with
`timeout: 0` and the key `cube_offline|<serial>`), the settings "Messages stay
until closed" (`toastStay`) and "Reading speed" (`readingSpeed`), and
`MassimoParts.toast`; the four instrumented tests read the cards of `#toasts`.

Differs from the plan:

- The server sends a user's notification of any Cube on every event stream the
  user has open (D125-B), and one about a Cube that is not shown names that Cube
  in its title where its text does not and the user has more than one Cube.
- A "Cube offline" message also goes when a read of the Cubes no longer lists
  its Cube among the served ones, so that a removed Cube leaves no message for
  ever; a failed read leaves it.
- Removing a server says info where the app ends what is left by itself and
  nothing is refused or listed (the plan's two rules for that outcome overlapped).
- "Messages stay until closed" holds messages, not result lines; its help says
  so.
- A failure of My profile takes its message back when a later change succeeds.
- Result lines and messages share their countdown in `src/shared/countdown.ts`,
  a part the plan did not name.
- `push_renew`, new on `main` since v1.2, shows as info (D131-A).

**Verification** (done): `tools/ui-test/test_toasts.py` in four cases, the files
that touch toasts green, `make ui`, `make ui-check`, the idioms and server tests.

### Block 5: The lines the plain scripts write

Merged on 2026-12-19 (#812).
It built `showResult` handing the element to `MassimoParts.result` (`resultIn`,
`resultOut` and `dropResult`; the app's bundle has fourteen entries with them),
the flags of the table's elements, and the taking back of the lines as D119-A
says.

Differs from the plan:

- `showResult(el, text, ok, state, from, plain)` and `showMessage(text, ok,
  state)` take `state` (a state or a hint: no ×, no end), `from` (the control
  that caused the line, so that the × gives the focus back as for a
  `ResultLine`) and `plain` (a state with neither the green nor the red of a
  result); the plan says only "a mark for a state or a hint".
- The element the script owns is the host of the line: `resultIn` draws the
  text and the × inside it, keeping its id, classes and `.textContent`, and the
  element's `role` goes to the text, as `Result` gives it;
  before the parts have run, `showResult` writes as it did.
  `Result` and `resultIn` share `useLife` and `useTime`.
- The × of a line in no card, the message line, gives the focus to the control
  that caused it only where that control is drawn, else to the first heading of
  `main` that is drawn, and to `main` where there is none, never to the body.
- `#found-state` and `#core-status` are converted here, not in Block 7: a plain
  script reaches a result line only through `MassimoParts.result`.
- `#cubes-msg` and `#cube-page-msg` take no state: the Cubes' runner says only
  successes and errors.
- App settings' line goes by its ×, by the next save that works and by leaving
  App settings (the documents said it stays until closed).
- `forgetLines()` of `components.js`, over the lines `showResult` shows, is
  called by `forgetSession`: the review found that after a sign-out the next
  user saw the first one's error or success, the time of which stood still while
  the page was hidden.

**Verification** (done): the UI tests of the lines in four cases, among them
`test_cannot_load_has_no_close_and_a_read_that_works_takes_it_back` (an error
stays through a read) and
`test_the_next_user_sees_none_of_the_lines_of_the_one_before`, which the
mutation that leaves `forgetLines` out fails.

### Block 6: Errors drawn by hand

Merged on 2026-12-19 (#801).
Each hand-drawn error of the plan's table became `Result` with × and no time,
keeping its id, classes and `role="alert"`;
a line that stands empty until needed keeps its element and role (`kept`).

Differs from the plan:

- The × can wrap alone onto one more line at 390 px (D120-A), and the error
  lines have the error colour (D121-A).
- Two lines that explain a pending choice get a ×, as the table says:
  `login-keep-failed-text` (the app could not keep the login) and
  `repair-refused` ("Not now: ..." in the place of Run…).
  Closing one hides the reason and leaves the rest of its box as it was;
  `login-keep-failed-text` is drawn without `kept`, as its box is hidden while
  there is no failure.
- The restore refusal's × closes the whole refusal, the line and the rows it
  lists as missing (`closedOf`), and the wrapper keeps its `role="alert"`
  while it stands.
- A repair's success line goes by itself after its reading time, as the table's
  "S, E" says; it stood until the box was closed before.
- The update question's answer (`update-ask-said`) is a block paragraph under the
  buttons, with a margin of 4 px above in the banner, no longer an inline span.
- `Outcome.from` may be a function, and `useError().setError(text, field)` names
  the field: the × gives the focus back to the control that caused the line,
  by default the control last used, the submit button, and after a wrong code
  the field is emptied and the submit is off, so the focus fell to the card's
  heading.
  `outcomeOf` (`action.ts`, the backups' local `endOf` promoted) keeps one
  `Outcome` per state object, and `useError` (`badge.tsx`) is the error state of
  a form or a dialog.
  This changes Block 3's `result.tsx` and `action.ts`.
- The test kit gains `x_room`, `assert_error_x`, `close_result` and
  `assert_error_colour`.

**Verification** (done): the tests of these dialogs and forms, and the error
colour and the × read in the four cases, with axe on the password dialog, the
sign-in card and the unlock dialog.

### Block 7: States and hints drawn by hand

Merged on 2026-12-19 (#811).
Each hand-drawn state or hint of the plan's table became `Result` with neither
× nor time; a failed load with a button keeps it beside the text.

Differs from the plan:

- `Result` always put `ok` or `bad` into its class, and a state or a hint is
  neither (`.cubes-msg.ok` and `.pw-rule-line.ok` are style rules, so such a
  line would turn green);
  some were a list's `<li>` or a `<span>` in a line of text or a row.
  So `Result` takes two properties more, `plain` (no `ok` or `bad`) and `as`
  (`p` by default, `li` or `span`), and its `cls` is optional;
  `StateLine` in `badge.tsx` is the `Result` of a state;
  `Result` draws its element with `h`.
- Every converted line says its `role` on its text, `.result-text`, as every
  result line does.
- A field's limit has no text in the page while the value is in its range, as
  every result line; its `aria-describedby` names it only while the value is over.
- The app's `#found-state` and `#core-status` were taken by Block 5.
- `#update-backup` was not converted (D128-A; Block 15 converted it).

**Verification** (done): `make ui-screenshots` of the pages concerned, the same
byte for byte, 59 of 59, and nine failed-load scenes in the four cases; a
recorder took each converted line's computed style, box and markup on `main` and
on the branch, with no difference; one new test in `test_result_line.py`, which
three mutations fail.

### Block 8: One level model for headers

Merged on 2026-12-21 (#833).
It built `GroupTitle` as the group's `h4` and `Caption` (`caption.tsx`, new) as
the caption's, used by the Preact parts and written alike by the plain scripts;
the groups and captions of "The level model", and `docs/ui.md`'s section
"Headers and their levels".
The headers as built are under "The level model".

Differs from the plan:

- The plan contradicted itself on the House tile; D124-A, and the focus
  fallback that skips a hidden title.
- The repair box's title and entries, "On this network", the app's Servers and
  phone tile, and the help's sections are as under "The level model", items 1 to
  4.
- A read-only review of the pushed work found Cube settings skipping from `h2` to
  `h4` while the Cube's repairs were open: the page draws the Cube's panel in no
  card, so the panel gets a card's title for the screen reader alone,
  `h3.cube-page-name`.
  The walk of the first commit opened a room's repairs only, never the Cube's.
- A group's first title in a box has no line above it only in Notifications' first
  group, the repair box's title and a column's group row;
  `docs/ui.md` and `tools/ui-test/README.md` say so.
- Rooms' `h2` stands before the home notice in reading order.

**Verification** (done): `tools/ui-test/test_headings.py` in four cases (no level
skipped, every card's title an `h3`, every group's an `h4`; Rooms and Cube
settings without a Cube, and the sign-in card, are walked too), the tests that
read the changed titles, and screenshots before and after (English only).

### Block 9: A tooltip on every icon-only button

Merged on 2026-12-17 (#778).
Built as planned: `tooltip.tsx` shows an element's `data-tip` 0.4 s after a real
mouse move, at once on keyboard focus and after a 0.5 s hold on touch;
`IconButton`, `iconButton()`, `Dropdown`'s `icon` and `PageLinks` set `data-tip`
and no `title`, and eleven hand-built icon buttons now use `IconButton` or
`iconButton()`; the tests that read an icon button's `title` read `data-tip`.
Where the plan left a choice, the tooltip is centred on its button, "no room
above" means less than 16 px between the button's top and the window's, and a
title's wording is kept as `aria-description`.
Left as they are, from the review (the pull request's text):
the tooltip is not hoverable (moving the mouse onto it takes it away), so WCAG
1.4.13's "hoverable" is not met, while "dismissable" and "persistent" are;
`aria-description` is read by Chromium and not surely by Safari;
any scroll cancels a hover that has not yet shown its tip.

**Verification** (done): `tools/ui-test/test_tooltip.py` in four cases, which
also crawls the pages for an icon-only button without a tip, and the tests that
read an icon button's tip.

### Block 10: The toast column: previews over a pile, its front card and bar

Merged on 2026-12-18 (#782).
It built the column of "The toast as specified" with the pile closed:
the states and the time plan, the layout from one function, `PileFront` and the
bar, holding, the guards and the height limit, the ladder's fall, no long-press
menu, the icons (`third_party/tab-stash-icons/`), the setting "Shown in full"
(`toastShown`, the thirteenth row of My settings), "back to top" above the
column, and messages on top of boxes.

Differs from the plan:

- A card that arrives is guarded for 1 s (D118-A).
- Two layers stand behind the column's gaps, one for the whole column and one in
  the front card's cell; both let no click through.
- Every cell of the column is a `PileFront`, and only the front card's has the
  frames and the bar, so that a card keeps its element, its focus and its
  selection when it becomes the front card.
- "Hide previews" has a symbol of its own, `icon-previews-hide` (the Tab Stash
  chevron drawn twice), a fourth after the three of D82-A, in both sprites.
- A card comes in by a Web Animations API animation, not a class.
- "Nothing counts while a card moves" is the store's own window (`moveUntil`,
  worked out from the durations of `toastconst.ts`), not a measure of the
  browser's transitions, which cannot be read under the test's fake clock;
  the style sheet repeats none of the durations and curves (the column sets them
  from `DURATIONS` and `CURVES`, and a test reads that the sheet's rule holds
  none).
- A single preview may stand over the limit, shrunk to its least text; a held
  front card does not step up for the bar until it is let go; a message that
  arrives while a preview is held waits even where it would fit above the held
  one (the first build let it in).
- A card is told once to a screen reader: a card that waits to arrive or lies
  hidden in the pile is `aria-hidden` on its cell, and one that comes forward
  again has no live role; a message put under its key again is told anew.
- `MassimoParts.toast` carries `fractions` and `durations` besides `create`,
  `clear`, `hold` and `inspect`, so that a test may set the ladder's fall
  fraction (D81-A) and read the durations the style sheet takes.
- New files the plan did not name: `toastlayout.ts` (where each card stands, a
  pure function), `toastinput.ts` (the pointer, the touch and the focus),
  `toastover.ts` (the column in the top layer's dialog, or aside for a question
  box) and `toastsign.tsx` (the signs of the five kinds).
- `connect.js` was left unchanged: `toastover.ts` finds a modal dialog by itself.
  Its four `hideToast()` calls before the app's questions stayed, so there the
  messages that have a time still went before a question, where D107-A says the
  column drops nothing; Block 14 took them out (D133-A).
- The test kit gains `show_toast`, `toast_cards`, `toast_look`, `toast_card`,
  `toast_calm`, `toast_counted` and `toast_unguarded`; `test_toasts.py`'s tests
  of a scrolling list are replaced by the limit and shrink cases of
  `test_toast_column.py`.

**Verification** (done): `tools/ui-test/test_toast_column.py` in four cases and
the property test with a random use of `createToast`, the files that touch
toasts, `make ui`, `make ui-check`, `make credits`, the idioms and server tests.
The check on the owner's phone, whether a long press still selects a card's text
(D97-A), is carried (D132-A).

### Block 11: The open pile, the gestures and Clear all

Merged on 2026-12-19 (#813).
It built the open pile as a mode of the column, the tap and the keyboard, the
scroll arrows, the swipe, and Clear all, as "The toast as specified" says.

Differs from the plan:

- The Tab order is the screen's (D122-A).
- Clear all's box is a `Float` of the class `toast-clear`, not a `ConfirmBox`:
  the column steps aside for every `.float.confirm-box`, and the column has to
  stay in view while the box asks; `style.css` gives the box the pointer events
  that the column's layer takes away.
  At 390 px, and wherever the box is wider than the room left of its button less
  the margin (German: 329 px), `Float`'s own rule moves the box in just far
  enough (left edge 16 px), so it is not right-aligned there; at 1100 px it is.
- A column that is not taller than the window bounces only where the wheel goes
  past its foot, since it has no top end to pull.
- The open column has `overflow-anchor: none` (with scroll anchoring on, a card
  that came at the top moved the cards in view by 8 px).
- Over the dimmed page every card has a 1 px ring of the card's colour, so that
  the gray edge of an information card reads against it;
  the dim is the reference page's, 0.5 and 0.75 in the dark, a little stronger
  than a dialog's backdrop (0.45).
- `icon-basket-open` is a new symbol of both sprites (the pile's basket with its
  chevron turned over), and `connect.html` gets `icon-up`, since the scroll
  arrows are shared and the app's connect page bundles its own sprite.
- A card closed in the open pile does not slide off: its place closes up at once.
- While a question box is open the column steps aside, hidden, with the pile open
  as it was, and the pile's keys and wheel stand off meanwhile.
- "Hide previews" stands before the cards in the page's order, so that Tab
  reaches it first; pressed by the keyboard it goes with the previews it hid, and
  the focus goes on to the front card's bar (send to the back, else the toggle).
- Where the control that holds the focus goes or hides as the column is drawn
  (the toggle of a lone card's pile, Clear all's button when it clears the last
  messages), the focus goes to the element outside that had it before it came
  into the column, where that is in the page still, else it is let go of.
  Shift+Tab into a closed pile with no previews enters at the front card.
- The wheel's listener is on the window only while the pile is open; a card's
  listener for a touch that moves stays for the card's life (one added once the
  finger is down is not asked by the browser whether it cancels).
- A finger dragged on Clear all's foot or on a scroll arrow scrolls nothing
  behind it (`touch-action: none`), and on the box's rows or title it pans the
  box's body where that has more than it shows, without the page behind moving;
  the body is a scroller with `overscroll-behavior: contain`.
  These claims are tried with real touch drags in the test browser only.
- A message shown again under its key after what showed it was taken back in the
  open pile has a promise of its own: the new handle's `done` is pending until
  the message ends.
- The test kit moves `settle`, `stay`, `box`, `piled` and the fixture `column`
  of `test_toast_column.py` to `helpers.py` and `conftest.py` (`toast_settle`,
  `toast_stay`, `toast_box`, `toast_pile`, `column`), with `motion`, and gains
  `toast_open`, `click_in`, `touch_drag` and `touch_lift`;
  `test_toasts.py` selects a card's word by a drag, since a double click now
  opens the pile by its first click.

**Verification** (done): `tools/ui-test/test_toast_pile.py` in four cases, with
real touch drags in the test browser for the swipe and the finger claims,
`make ui`, `make ui-check`, the idioms and server tests.

### Block 12: The Second factor header says whether it is active or required

Merged on 2026-12-17 (#776).
Built as planned (D73-A): "active" is a green outlined badge and "required" an
amber one led by the warning triangle, so that it reads without its colour (the
plan's two kinds were proposals); the badge shows with the fold closed and
follows turning the factor on and off without a reload.

**Verification** (done): `tools/ui-test/test_second_factor.py` in four cases.

### Block 13: The help about the messages

Merged on 2026-12-20 (#826).
It built the "?" at the bar's left end (`HelpButton`, extended with a `box`, a
`HelpFloat`), the box (`toasthelp.tsx`: a `Float` above the button, the signs,
samples and icons as drawn elements, six sections, its numbers from
`toastconst.ts` and the settings, in the six languages), and `Float`'s new
`whole`, `scrolls`, `quiet`, `leave` and `placed` (and `Floating`'s `whole` and
`placed`, `popup.ts`): the plan's "the whole window where less than 240 px are
free" needed a rule in the placing, not one of the style sheet alone;
`scrolls` puts the body in the Tab order, since a text without a control cannot
be scrolled by the keyboard else, and `quiet` is `aria-live="off"`, as `#toasts`
is a polite live region.

Differs from the plan:

- The "?" is pushed in where the box takes the whole window, and what Back does
  (D123-A).
- The focus goes back to the "?" only by the keyboard: Escape gives it to the
  "?" (`popup.ts`, as for every box), a press by the mouse or a finger gives it
  to none, since a focus in a card's cell holds that card's time for as long as
  the pointer or a finger moves (`frozen` and `focusedNode`, D115-A) and the
  front card would never count again.
  A read-only reviewer found it.
- The box closes where the focus leaves it by Tab or Shift+Tab (`Float`'s
  `leave`), which the plan does not say:
  the box is no modal and every time stands while it is open, so a focus that
  went on to the page would leave the box over the column.
  A focus in the box as the bar goes returns to the element outside the column
  that had it before, by `holdFocus`.
- z-index 800, not Clear all's 6: the help lies over the closed column too,
  whose cells have 500 and up (600 and up in the full layout, `toastlayout.ts`),
  and "hide previews" 700.
- The samples in the help have classes of their own, `toast-help-*`, and are
  `aria-hidden`: tests count and read `.toast-card`, `.toast-chip`,
  `.toast-clock` and `.toast-strip` under `#toasts`, and a sample is none of
  those.
- `Tagged` (the renderer of a message's tags) moved from `toastcard.tsx` to
  `toasttagged.tsx`, so that `toasthelp.tsx` can draw tagged texts without an
  import cycle.
- The bar's Tab order starts at the "?" (the help, the stash, then the toggle).
- The contrast test (axe) takes the `page` fixture, whose clock runs:
  axe-core's own timers never fire on a paused clock;
  the file has no screenshot helper, as the copies guard refuses a copy of
  `shoot()`.
- Found and left open: Clear all's box has no `quiet` (D126-A, Block 14);
  Tab from the box's last control leaves the page (D129-A, built in Block 15);
  the frame-by-frame following of the bar is untested (D130-A, tested in
  Block 15).

**Verification** (done): `tools/ui-test/test_toast_help.py` in four cases, which
reads the accessibility tree for the one "?" (`ax_name` with `"ignored"`),
`make ui`, `make ui-check`, the idioms and server tests.

### Block 14: Clear all's box is quiet, and the app's questions drop no message

D126-A and D133-A.
Waits for nothing (Block 13 is merged).
Base `origin/main`.
Merged on 2026-12-21 (#840), the pull request that carried v1.3.
Changes `src/shared/toastclear.tsx`, `connect.js` (the app's connect page),
a comment of `components.js`, `docs/ui.md`, `tools/ui-test/test_toast_pile.py`,
`tools/ui-test/test_connect.py` and the test kit (`tools/ui-test/helpers.py`,
`docs/ui-testing.md`, `docs/testing.md`).

1. `ClearBox`'s `Float` gets `quiet`, as the help's box has it:
   the column is a polite live region and the box opens in it,
   so that a screen reader would read the box's text as it opens.
2. `docs/ui.md`: Clear all's text says the box is `aria-live="off"` (`quiet`),
   as the help's is, the help's sentence says it of both, and the `ClearBox` row
   names it.
3. `connect.js`: the four `hideToast()` calls (`signOutAll`, `turnOff`,
   `forgetAll`, `askRemove`) and the comments of three of them are deleted,
   nothing else in the file (D133-A).
   The column already steps aside for the page's boxes: the connect page's
   bundle mounts the same column, and `toastover.ts` looks for any shown
   `.float.confirm-box`, which `MassimoParts.confirm` draws.
   `hideToast()` is left in `components.js`, with its tests in `test_toasts.py`
   and its docs; its comment there and the sentence of `docs/ui.md` no longer say
   that a question calls it.
   No script calls it now;
   `components.js`, a comment of `src/plain/components.d.ts`, `docs/ui.md` and
   `test_toasts.py` still name it.
4. The test kit gains `toast_aside(page, text, aside=True)`: it waits until the
   column has stepped aside for a question box (or come back) and checks that a
   message that has a time is in the store all the while;
   `docs/ui-testing.md` names it in section 1 and `docs/testing.md` twice.
5. No fragment: the column and its pile are unreleased (0.19), and the bullets
   of `Added/claude-uicleanup-toast-column.md`, `Added/claude-uicleanup-toast-pile.md`
   and `Changed/claude-apppages-ask-first.md` say nothing of what a question
   does to a message, so they stay accurate;
   each commit says so (`GUIDELINES/shared/COMMIT.md` §5.2).

**Verification** (done)

- `test_clear_alls_box_is_quiet_for_a_screen_reader` in `test_toast_pile.py`, in
  four cases: Clear all's box in the open pile lies in the column's polite live
  region, says `aria-live="off"`, as `test_toast_help.py` reads it of the help's
  box, and has the focus on Cancel;
  with `quiet` taken out of the block it fails (four of four).
- `test_connect_questions_leave_the_messages_alone` in `test_connect.py`, in
  four cases: on the connect page a message that has a time (held by
  `held_timers`) is in the store while each of the four boxes is open, the
  column aside, and after Escape closes it, the column back;
  with the four calls as they were it fails at the first question, and with any
  one of the four put back alone it fails (four of four each).
  It is one test and not four extended ones, which would have put the same lines
  into each question's test.
- Run in four cases, 2 workers: `test_toast_pile.py`, `test_toast_help.py`,
  `test_toasts.py`, `test_connect.py`, `test_toast_column.py`,
  `test_headings.py`, `test_copy.py` and `test_password_suggest.py`
  (the files that touch the box, the messages, the connect page or `aria-live`):
  1078 passed (132, 122, 88, 448, 148, 16, 32 and 92 in that order).
- `make ui`, `make ui-check`, the idioms, `tools/helpers`, `tools/uibundle` and
  server tests, and the instrumented Android tests compiled
  (`:app:compileFossDebugAndroidTestKotlin`; they run in CI's Android job alone).
- Not tried: a real screen reader reading the box as it opens, and TalkBack on
  the app's connect page (D132-A); the tests read the attribute and the store.

### Block 15: Four small points built

D134-A, which took up D127-A, D128-A, D129-A and D130-A.
Waited for nothing (Block 14 was merged).
Base `origin/main`.
Built on 2026-12-21 in four commits after the plan's revision, one for each
point, in the order below; its pull request is not open.
Changed `src/software/Software.tsx`, `components.js` and `app.js` (with the
declarations `src/plain/components.d.ts` and `src/plain/app.d.ts`), `login.js`,
`src/log/alerts.ts`, `src/shared/popup.ts` and a comment of
`src/shared/float.tsx`, `docs/ui.md`, `tools/ui-test/test_error_texts.py`,
`test_update.py`, `test_preferences.py`, `test_log_alerts.py`,
`test_failed_sign_ins.py`, `test_sign_in_resend.py`, `test_toast_help.py`
and the test kit (`tools/ui-test/helpers.py`, `docs/ui-testing.md`,
`docs/testing.md`).

1. D128-A: `#update-backup` in `Software.tsx` is a `StateLine`
   (`id="update-backup"`, `cls="muted small"`, no `kept`), as the helper's line
   beside it is, no longer a hand-drawn `<p class="muted small">`.
   It keeps its id, its classes and its place, and is hidden while it has no
   text, as before (the line's own `hidden` class);
   its text now sits in the line's `.result-text`, the line having neither × nor
   time.
   `software_says` of `test_error_texts.py` reads the three lines of Software
   alike (its `lined` flag is gone), and `test_update_backup_line` of
   `test_update.py` reads the shape too: a paragraph with the two classes, one
   `.result-text`, no `.result-x`, and `hidden` where the server sends no
   backup.
   Before and after, at 390 and 1100 px in English and German,
   the line's box, margins, font and colour, read by a throwaway test (not
   committed), are the same, and the screenshots of its panel are the same byte
   for byte: no pixel differs.
2. D127-A: what `showResult` of `components.js` says is taken back by what it
   returns (`() => void`), and `showMessage` of `app.js` returns it;
   that call takes its text back only while the line still says that call's text
   (a `WeakMap` of the line's element to the call that said what it says now;
   the × or the time clears it), so that another message shown meanwhile on the
   shared line stays, and a line closed or replaced is left alone.
   `pushPreferences` of `login.js` keeps the one of each preference's failure
   (`prefsSync.failed`) and calls it once a push of that preference works, and
   `saveLogSeen` of `src/log/alerts.ts` does so for the log's marks.
   This is a take-back named by the message it takes back, beside the page's
   own taking back of lines (D119-A: `takeBackState`, `forgetLines`).
   No text is new.
   The test kit: `Refusal`, which `test_sign_in_resend.py` had as a class of its
   own, moved into `helpers.py` and takes a `status`, an `error` and a `watch`
   (a refusal that is not a 401 is a console error that the guard lists as
   expected), and `message_line(page)` is the message line's text, `""` while it
   is hidden; `test_failed_sign_ins.py` and `test_sign_in_resend.py` use them;
   `docs/ui-testing.md` (section 1, and the topic "A save the server does not
   take") and `docs/testing.md` name them.
3. D129-A: in the capture-phase keydown listener of `popup.ts`, where Escape is
   seen, a Tab without Shift, Ctrl, Alt or Meta on the last control that a box
   with `leave` holds (`lastTabbable`: the last one that Tab stops at and that
   is shown, enabled and not inert) closes the box, the Tab going on as it does;
   Shift+Tab off the first control is the focus event's, as before.
   No box without `leave` is touched, and no property of `Float` is new.
   A `Float`'s foot, its own "?", lies inside the box and is its last control
   where it has one, so that the Tab that closes such a box is the one pressed
   on the "?".
   The comments of `popup.ts` and `float.tsx` and three places of `docs/ui.md`
   say so.
4. D130-A: feasible, and built as a test.
   `hold_transitions(page, selector)` of the kit pauses every CSS transition
   that starts under the element as its `transitionrun` event is dispatched,
   in the same task and before a frame of it is drawn, and
   `transitions_at(page, fraction)` sets them to a fraction of their time
   through the Web Animations API (`HOLD_TRANSITIONS`, `TRANSITIONS_AT`);
   `docs/ui-testing.md` and `docs/testing.md` name them, with what follows a
   thing that moves by a transition.
   `test_the_box_follows_the_bar_frame_by_frame_while_the_bar_moves` in
   `test_toast_help.py` opens the help, holds the transitions, has the app take
   the front card back, reads the bar's place at 0 (where it steps in from), and
   at 30 and at 70 per cent, with the clock run by one frame each time, reads
   that the bar is on its way (more than 4 px from its start), that the box's
   left edge is within half a pixel of the "?" and that the box's foot is 2 to 8
   px above the bar;
   the transition does not end while it is held, and nothing waits for real time.
   Found: the box already followed the bar by the frames (the gap measured about
   4 px at both fractions, the "?" at (33.2, 843.8) and (32.1, 844.9) against
   (38, 839) at its start), so the code is not changed for it.
5. A fragment for D127-A alone: `CHANGELOG.d/0.19/Fixed/claude-uicleanup-failed-save-line.md`,
   since a failed save of the settings or of the log's marks stayed on the line
   after a later save worked also in 0.18, where the line was the page's own;
   none for D128-A (the same look), D129-A and D130-A (the help's box is
   unreleased in 0.19, and a test changes no behaviour);
   each commit says which (`GUIDELINES/shared/COMMIT.md` §5.2).

**Verification** (done)

- A test for each point, in four cases (390 and 1100 px, English and German),
  each failed by a mutation, which was put back after it:
  - D128-A: `test_software_errors_by_cause` and `test_update_backup_line` take
    the shape and the hidden class; with the paragraph put back they fail (8 of
    8);
  - D127-A: `test_a_failed_push_of_the_settings_is_taken_back_by_a_later_one_that_works`
    (`test_preferences.py`: the push fails, the next works and the line is gone,
    fails again, another message is shown on the line, the next works and the
    other message stays) and, in `test_log_alerts.py`,
    `test_a_failed_save_of_the_marks_is_taken_back_by_a_later_one_that_works` and
    `test_a_save_of_the_marks_that_works_leaves_another_message_on_the_line`;
    with the identity check of the handle left out, 8 of 8 fail (the
    preferences' and the log's "another message stays"), with `showMessage`'s
    return left out 8 of 8 fail (the preferences' and the log's "taken back");
    they wait for the page's own state (`prefsSync.held`, `settled`, `frames`),
    never a fixed time;
  - D129-A: `test_tab_from_the_last_control_of_the_box_closes_it_where_it_leaves_the_page`
    and `test_tab_goes_on_inside_the_box_to_its_own_question_mark_and_from_there_closes_it`
    in `test_toast_help.py`; with the Tab call taken out of `pressed` they fail
    (8 of 8);
  - D130-A: the test of item 4; with the first `requestAnimationFrame` follow of
    `toasthelp.tsx` taken out, the `transitionend` one kept, it fails (4 of 4:
    the box 4.76 px off the "?" at 30 per cent).
- Run in four cases, 2 workers, at a low priority:
  `test_error_texts.py` (36 cases), `test_update.py` (112),
  `test_maint_updates.py` (196), `test_toast_help.py` (134),
  `test_toast_pile.py` (132), `test_toast_column.py` (148),
  `test_toasts.py` (88), `test_headings.py` (16), `test_preferences.py` (28),
  `test_log_alerts.py` (40), `test_failed_sign_ins.py` (28),
  `test_result_line.py` (84) and `test_sign_in_resend.py` (104):
  1146 passed.
  Then the branch was rebased onto `origin/main`, which had merged AppPages'
  Block 33 (#841), and the files that touch what the block changed were run
  again, with `test_connect.py` (484 cases), since the connect page bundles
  `popup.ts` and `components.js`:
  `test_toast_help.py`, `test_toast_pile.py`, `test_toast_column.py`,
  `test_toasts.py`, `test_preferences.py`, `test_log_alerts.py`,
  `test_failed_sign_ins.py`, `test_error_texts.py`, `test_update.py` and
  `test_connect.py`: 1230 passed.
- `make ui`, `make ui-check` (Biome, 249 files, no fixes), the idioms,
  `tools/helpers`, `tools/uibundle` and the server tests: all well.
  The instrumented Android tests compile
  (`:app:compileFossDebugAndroidTestKotlin`; they run in CI's Android job alone).
  `GUIDELINES/shared/tools/check` is well on the final tree.
- Not tried: a Tab out of the page into a real browser's own controls (the test
  reads the keydown and the box, not the browser's chrome), a phone and the app's
  WebView, Firefox and Safari, a screen reader (D132-A);
  `signins.hideFailed`, another failed save's line of the page, is left as it is.

### Build order and bases

| Order | Block | Base |
|---|---|---|
| done | 1, 2, 3 | merged (#745, #749, #751) |
| done | 4, 9, 12 | merged (#774, #778, #776) |
| done | 5, 6, 7 | merged (#812, #801, #811) |
| done | 10, 11, 13 | merged (#782, #813, #826) |
| done | 8, 14 | merged (#833, #840) |
| 1 | 15 | `origin/main` |

Block 15 is the last block of the plan.
It changes `src/shared/popup.ts`, `components.js` and `login.js`, which the app
bundles or shares, so CI's Android job runs for it.
Nothing but the plan's retirement is left after it, which waits for the owner's
word (`GUIDELINES/shared/COMMIT.md` §6); the carried points go into the next
revision of the LeftOpen analysis then.
No release is cut by this plan.

### Who is told

Once, when Block 15's building starts, one message
(the messages for the earlier blocks are not recorded as sent):

- AppPages' session: the app's connect page bundles `src/shared/` and loads
  `components.js`, and Block 15 changes `popup.ts` of `src/shared/` (a Tab on a
  box's last control closes it) and `showResult` of `components.js` (it returns
  what takes its line back).

AP ServerTrust's Blocks 8 and 10 are merged (#764, #768), so no block of this
plan waits for them.

### Open points

None is a question.
Open point 20 of v1.2 is closed: B, built in Block 4 (D125-B).

**Carried at retirement.**
It goes into the next revision of the LeftOpen analysis when the plan
retires, and is not built or decided again by this plan:

- D132-A: what nobody has tried, on a phone, in the app's WebView, in Firefox and
  Safari, with a screen reader and with a finger, to the owner's phone checks
  and CI's Android jobs.

D127-A to D130-A, carried by v1.3, are built in Block 15 (D134-A).

**Carried from v1.0**, no question:
after a rollback to a binary of 202 and back, the date can be older than the
password (accepted in Block 1; no action);
a password set before this release has no date until it is changed;
the app shows Blocks 3 to 15 only with a new build of it;
Dropdowns' open point 16, "AP UI cleanup & consistency", is answered by this
plan, its own plan being left as it is.

Flakes seen while Blocks 5 and 6 were built belong to the "Fix flaky tests"
work, not to this plan:
`test_refresh_now_after_a_late_poll[390-en-expired]` and
`test_a_change_the_sign_in_holds_is_sent_after_it[390-de-reload]`, and
`test_second_factor.py::test_a_mark_asks_whoever_makes_it_first[1100-en]`,
each failed once on a host at a load of about 25 and passed on the retry.

## Proposed commit messages

- The plan: `chore(aps): +UiCleanup v1.4`
- Block 15, `#update-backup`: `refactor(ui): Software's backup line is a state line`
- Block 15, a failed save: `fix(ui): A failed save takes its line back after a later success`
- Block 15, the help box: `fix(ui): Tab from the help box's last control closes it`
- Block 15, the box's following: `test(ui): The help box follows the bar frame by frame`

The merged blocks' messages are in git.
Block 15's pull request title is `merge(UiCleanup/Block-15):` and a headline,
at most 101 characters in all:
`merge(UiCleanup/Block-15): A failed save takes itself back and Tab leaves the help box`.

## Change History

- v1.0 (2026-12-14): the first revision, by `PLAN+` "UI Cleanup".
  It takes up the owner's request for Change password, the question how
  confirmations go away (D67-A, D68-E, D69-A taken) and the list carried by
  Dropdowns.D37-C.
  Open: D70, D71, D72.
- v1.1 (2026-12-16): by `PLAN+`, after Blocks 1 to 3 merged (#745, #749, #751)
  and the owner tried the toast test page in rounds, the last of them round 21.
  It folds the NOTE "NOTE UiCleanup v1.0: toasts stack" (D72-C) and takes the
  decisions D68-J, D70-A, D71-A, D72-C (specified), D73-A, D75-E, D76-J, D77-A,
  D78-A, D79-A to D82-A, D83-B and D84-A to D98-A: the time a message stays and
  what stops it, the five kinds, the front card and its counter bar, the help,
  the open pile, the tooltip, the levels of headers and the badge on Second
  factor.
  Block 4 is reshaped (the model, the kinds, a stacked list, the time rules);
  Blocks 9 to 13 are added: the tooltip, the closed column, the open pile, the
  badge and the help, because the front card, bar and icons have no caller
  before the column, the column is too large for one pull request and the help
  describes what the column and the open pile build.
  Blocks 5 to 8 are as before, their bases updated (Dropdowns' Blocks 20 and 21
  merged) and Block 8 built as shared parts.
  Open: the open points above.
- v1.2 (2026-12-16): by `PLAN++`, after the owner answered every open point of
  v1.1: D99-A to D117-A.
  New against v1.1: a "Cube offline" stays until the Cube is back (D101-C);
  keys in the open pile, and a card that the keyboard reaches opens it (D104-A,
  D105-C); messages lie on top of boxes (D112-B); a text may carry a few tags
  (D113-B); a caller can give a time (D116-A); lists of buttons and of links
  (D117-A).
  Blocks 4 and 9 to 11 are amended; no block is added or renumbered.
  Open: one new question (a Cube that is not shown).
- v1.3 (2026-12-21): by `PLAN+` ("PLAN+ after block 8"), after Block 8 merged
  (#833), the last of Blocks 1 to 13.
  It folds the eight NOTEs of v1.2, whose files are removed:
  "NOTE UiCleanup v1.2: block 4 deviations",
  "NOTE UiCleanup v1.2: block 5 deviations",
  "NOTE UiCleanup v1.2: block 6 deviations",
  "NOTE UiCleanup v1.2: block 7 deviations",
  "NOTE UiCleanup v1.2: block 8 deviations",
  "NOTE UiCleanup v1.2: block 10 deviations",
  "NOTE UiCleanup v1.2: block 11 deviations" and
  "NOTE UiCleanup v1.2: block 13 deviations".
  It records D118-A to D133-A:
  the guard of an arriving card kept (D118-A);
  the four confirmations of Blocks 5, 6 and 11 (D119-A to D122-A);
  the pushed-in "?" and what Back does (D123-A);
  the House tile as built (D124-A);
  and the open points of v1.2 and of the NOTEs:
  point 20 answered B and built in Block 4 (D125-B),
  Clear all's box made quiet in a new Block 14 (D126-A),
  `push_renew`'s row under "Kinds" (D131-A),
  five points carried at retirement (D127-A to D130-A, D132-A),
  and the owner's answer to the finding of Block 10's text, that the app's
  connect page drops nothing before its questions (D133-A).
  Blocks 4 to 13 say what was built, with the pull request of the merge;
  Block 14 is added and built, its second part being D133-A.
  The text that only narrated what git holds is cut:
  the inventories of the lines and headers drawn by hand, the table of the
  parts, how the toast work was cut, what the real build took from the test page,
  the builders' facts, the table of the Dropdowns blocks, and the proposed
  commit messages of the merged blocks.
  Open: nothing is asked; five points are carried at retirement.
- v1.4 (2026-12-21): by `PLAN++` ("PLAN++ 15 with D130"), after Block 14 merged
  (#840).
  It records D134-A: the four points that v1.3 carried at retirement, D127-A
  (a failed save takes itself back after a later success), D128-A
  (`#update-backup` as a `Result`), D129-A (Tab from the help box's last control
  closes the box) and D130-A (the box's following of the bar tested frame by
  frame, the test tried first), are built in one small Block 15.
  Block 14 is marked merged; Block 15 is added, with what was built and how it
  was checked, and D127-A to D130-A say "Built in Block 15";
  D132-A stays the one point carried at retirement.
  Open: nothing is asked.
