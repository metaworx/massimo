# AP UiCleanup v1.2: Result lines, stacked toasts, headers

## TL;DR

Every result the web UI shows goes through one component, toasts stack as a
ladder of previews over a pile (the owner's model J),
Change password says when the password was set,
headers follow one model of levels
and every icon-only button has a tooltip.

- Blocks 1 to 3 merged on 2026-12-14 (#745, #749, #751)
- a message stays as long as reading it takes, 2 to 15 s, at a speed the user
  sets (D68-J); errors and questions stay, a "Cube offline" until the Cube is
  back (D101-C); no time runs while a card moves (D90-A)
- five kinds, buttons and links, keys in the open pile; messages lie on top of
  boxes (D112-B)
- four header levels as shared parts (D70-A); a badge on Second factor
  (D73-A, Block 12)
- v1.1's questions are answered (D99-A to D117-A); one new one is open

### Blocks

1. The store and the API keep the date a password was set (merged, #745)
2. My profile: the date beside Change password, a toast and a closed section
   (merged, #749)
3. One result component, and every result line is it (merged, #751)
4. Toasts: one model, five kinds, a stacked list, and the time rules
5. The lines the plain scripts write
6. Errors drawn by hand
7. States and hints drawn by hand
8. One level model for headers
9. A tooltip on every icon-only button
10. The toast column: previews over a pile, its front card and bar
11. The open pile, the gestures and Clear all
12. The Second factor header says whether it is active or required
13. The help about the messages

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
  One global function gives the time to result lines and toasts alike;
  `Result` on `main` counts full twelves and changes with it.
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

- **D99-A. The kinds that are judgments**, as "Toasts today" and the list of
  `say`'s outcomes give them.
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
  Not taken: D107-B, they drop everything, as today.
- **D108-A. `cancel()` is built, `replace()` only declared.**
  Not taken: nothing was named.
- **D109-A. A repeated key starts the time anew**; the card stays where it is.
  Not taken: nothing was named.
- **D110-A. No release is cut between Blocks 4 and 10**; if one is wanted,
  Block 4's list gets a limit of its own for that time.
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

None of v1.1's: D68 (the time), D70 (the levels) and D73 (the badge) are
decided, and D99-A to D117-A answer its open points, above.
One new question is under "Open points", with a recommendation.

## Analysis

Read on `origin/main` of 2026-12-16,
"merge(ServerTrust/Block-10): A link, and its code, adds a server without a
fingerprint to compare (#768)".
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
  Block 12 adds a second badge, on Second factor.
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
  The automatic time there is `msOf` with `AUTO_MS` 10 s: D68-J replaces it in
  Block 4, with one function for lines and toasts.
- **The time of a message after D68-J** is its characters divided by the
  reading speed, at least 2 s and at most 15 s.
  At medium, 40 characters stay 3.3 s and 120 characters 10 s; the longest
  outcome that has a time, `connect.loginOffLeft` (a warning toast of the app;
  243 characters in German, English 211, French 236, Italian 234, Dutch 229,
  Polish 241), stays 15 s at medium and slow, and 11.7 to 13.5 s at fast.
  Today a success line stays 10 s and 1 s per full 12 characters, at most 30 s:
  every success line goes sooner.

### Result lines still drawn by hand

The 48 `ResultLine` uses moved in Block 3 (the table of them was v1.0's
inventory and is not repeated).
What is left:
classes **S** a success, **E** an error or a refusal (both × and, for S, the
automatic time), **St** a state, **H** a field's hint (both neither).

**Written by the plain scripts** (Block 5):

| Element | Written by | Class |
|---|---|---|
| `#message` | `app.js`, `rooms.js`, `login.js`, `src/signin/failed.ts`, `src/log/alerts.ts`, `src/log/store.ts`, the unlisted runner where its tile is hidden | S (room deleted), E, St (cannot load) |
| `#cubes-msg`, `#cube-page-msg` | the runner of `src/cubes/send.ts` | S, E |
| `#unlisted-msg` | the runner of `src/rooms/Unlisted.tsx`; 5 s fade goes | S, E |
| `#add-msg` (app) | `connect.js` | H |
| `#app-msg` (app) | `connect.js` | E |
| `p.server-msg` of a server's panel (app) | `connect.js` `lineOf` | E |

**Drawn by hand** (Blocks 6 and 7):

| Place | Class | Block |
|---|---|---|
| `src/shared/passwordask.tsx:252, 315, 359, 427` | E | 6 |
| `src/shared/second.tsx:292, 349, 383, 428` | E | 6 |
| `src/profile/Factor.tsx:88, 122`; `src/shared/factor.tsx:113` | E | 6 |
| `src/signin/Unlock.tsx:261, 282` | E | 6 |
| `src/signin/Card.tsx:404`; `src/signin/FromBackup.tsx:505` | E | 6 |
| `src/serverbackups/Restore.tsx:57, 261` | E | 6 |
| `src/shared/repair.tsx:363, 425` | S, E | 6 |
| `src/software/Ask.tsx:83` | E | 6 |
| failed loads: `src/rooms/Config.tsx:211, 259, 315`; `src/sysinfo/SysInfo.tsx:289`; `src/sysinfo/Credits.tsx:108`; `src/sysinfo/AppLink.tsx:26` (with its Retry button); `src/serverbackups/Card.tsx:61`; `src/shared/tokens.tsx:666`; `src/shared/identities.tsx:367` | St | 7 |
| a stored backup's own error: `src/serverbackups/Backups.tsx:161, 292` | St | 7 |
| restart and progress: `#sb-restart` (`Card.tsx:65`), `#sb-restore-restart` (`Restore.tsx:244`), Maintenance's restart, `#reboot-text` and `#settings-file-text`, Software's `#update-text` and `#update-helper`, the pairing countdown (`Pairing.tsx:110`), `#notify-device-state`, the app's `#found-state` and `#core-status` | St | 7 |
| hints: `src/shared/field.tsx:142`; `src/shared/password.tsx:624, 1146` | H | 7 |

The line numbers are those of the `origin/main` named above;
each block's builder finds them by the names.

**No result lines**, and left as they are:
the lasting warnings (`Notice`, `.notice`, `#home-notice`,
the warnings about a choice in Restore, Targets and keys, the app's
`#add-warn`), the Save button's tick, the "Copied" bubble,
and `#boot-error`, which shows where the parts may not have loaded.

### Toasts today

The page has one toast, `#toast` (`partials/toast.html`, and a copy of its
markup in `connect.html`), drawn by plain code:
`showToast(text, { title, ms, tone, action })` and `hideToast()` of
`components.js`, with `toastState = { timer, action }`, typed in
`src/plain/components.d.ts`.
A newer toast takes the place of the one shown.
Its CSS is `.toast` in `style.css` (fixed at the foot, right 16 px, up to
380 px wide, never taller than the window, text scrolled inside it);
`body.signed-out #toast` hides it.
The tones are the accent edge by default, `warn` and `bad`: no green and no
gray.
Since Dropdowns' Block 20 it is inside `#page-root`, which is inert while the
password box is open.

| # | Call site | Today | Kind (D92-A) | Then |
|---|---|---|---|---|
| 1 | `connect.js`, `say` (41 callers; app) | 10 s, `bad` edge where `bad` | error where `bad`, else success, warning or info (below) | errors stay, others by reading time |
| 2 | `src/header/send.ts`, `discoverCubes`, the answer: Cubes found, with Show for who may open Cubes | 8 s, Show | question | stays until answered or closed (D78-A) |
| 2 | the same call: none found, or found without the right to Show | 8 s | info | reading time |
| 3 | `src/header/send.ts`, `discoverCubes`, the failure | 15 s, `bad` | error | stays |
| 4 | `src/profile/send.ts`, `runner`, a failure of My profile | 10 s, `bad` | error | stays |
| 5 | `src/profile/send.ts`, `passwordRunner`, "Password set." or "Password changed." (Block 2) | 10 s | success | reading time |
| 6 | `src/profile/index.tsx`, the `onView("me")` handler, a key revoked at sign-in | 10 s | info | reading time |
| 7 | `src/signin/Owner.tsx`, `doneToast`, setup done | 10 s | success; warning where it says the login by fingerprint was not kept | reading time |
| 8 | `src/signin/Owner.tsx`, `doneToast`, the server is still open | 30 s, Show, `warn` | question | stays until answered or closed (D78-A) |
| 9 | `notify.js`, `notifyToast`, a notification | 10 s | by what it reports (under "Kinds") | by its kind (D102-A); a "Cube offline" stays (D101-C) |

That is nine `showToast(` call sites in six files, where the first notes spoke
of eight; `connect.js`' `say` is one of them with 41 callers, and Block 2 added
the fifth.
Rows 1, 2 and 6 to 8 hold judgments about the kind (D99-A, D100-A).

`say`'s outcomes that are neither a plain success nor an error:

- **info**, as the app finishes by itself later: `connect.signedOutPending`,
  `connect.signedOutLocal`, `connect.loginOffPending`, and a removal that only
  waits for the server (`connect.removedPending`);
- **warning**, as a key or a session stays valid or listed and the user may
  act: `connect.loginOffLeft`, `connect.loginOffLocal`,
  `connect.forgotAllPhone` with keys left or listed, and a removal with keys
  left, refused or listed, or sessions not ended;
- **success**: every other.

Five `hideToast()` calls of `connect.js` and one of `login.js` (sign-out) take
the toast back:
the connect page's probe takes back the toast "does not answer" once the server
answers (`conn.toastServer`), and four calls clear it before a question that
would reach the foot of the window (Sign out everywhere, Turn off the login by
fingerprint, Forget all logins, Remove).
Tests that call `showToast` or read the toast (`#toast`, `#toast-body`,
`#toast-title`, `#toast-close`, `#toast-action`):
`test_battery_words.py`, `test_connect.py`, `test_copy.py`, `test_discover.py`,
`test_first_owner.py`, `test_notifications.py`, `test_opaque.py`,
`test_password_date.py`, `test_password_rule.py`, `test_password_suggest.py`,
`test_second_factor.py`, `test_sign_in_updates.py`, `test_sign_out_late.py`,
`test_users.py`, `helpers.py` (`toast_gone`, `toast_says`, `held_timers`'s
`toast`), `idioms/copies.txt`, and `fake_bridge.js` in a comment;
and the instrumented tests `AddLinkTest.kt`, `CodesTest.kt`, `ListTest.kt` and
`ServerCaTest.kt` under
`app/android/app/src/androidTest/kotlin/ch/metaworx/massimo/`.

### The toast as specified

The owner set these rules on the test page between 2026-12-15 and 2026-12-16
(model J, up to the page's round 21) and wants no further test page:
what is built is checked on the app itself.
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
  gave.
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
  the window bounces at both ends; a new toast appears at its top and the cards
  in view do not move.
- Escape, a tap outside and the toggle close it; the keyboard opens it too
  (below).

#### The keyboard (D105-C, D104-A)

- When Tab or Shift+Tab would reach a card, or a button or link in it, the pile
  opens, a lone card's too; the focus stays on it, and the card keeps its place
  as a tapped one does (the author's reading).
  A focus that a click or the app gives opens nothing.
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

A `Float` box above the button, right-aligned with it, with a checkbox for each
kind present, in the order of D92-A, each with its sign and its count ("2
errors"); the box's title asks "Clear messages?".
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
notification, which then shows "Cube back" as a success, and, that notice being
one that can be switched off, on each read of the Cubes that lists the Cube
connected.
The read covers every Cube of the user; the event stream does not
("Facts that bear on the toast blocks").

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

### The parts, and where each lives

The names are the builders' to choose; the places are shared parts
(`src/shared/`, which knows no region), the plain scripts, or an existing part
extended.

| Part | Lives in | New or existing |
|---|---|---|
| `createToast`, the handle's type, the reasons it is done | `src/shared/toast.ts` | new (D85-A) |
| the store: the queue, `clear`, hold and release, the plan of times, settling, seating, arranging, the height limit, the guards | `src/shared/toaststore.ts`, with its constants in one file | new |
| the reading time | one `autoMs` in `src/shared/time.ts`, taken by `result.tsx` and the store; the speed from a host the web page registers, as `helpHost` of `help.tsx` | existing (`msOf` of `result.tsx`) extended, D68-J |
| the kinds: their order, colour token and sign | `src/shared/toastkinds.ts`; the notification's kind in `notify.js` | new (D92-A) |
| the card (text, `CopyPair`, ×, buttons and links, date-time, kind, the time line) | `src/shared/toastcard.tsx` | new; uses `IconButton`, `CopyPair`, `fmtWhen` |
| the list (Block 4) and the column (Block 10) and its mount | `src/shared/toasts.tsx`, mounted by `index.ts` and `connect.tsx` into `#toasts` | new |
| `PileFront`, the bar | `src/shared/pilefront.tsx`, `toastbar.tsx` | new (D84-A, D93-A) |
| the tooltip | `src/shared/tooltip.tsx`, used by `IconButton` and `iconButton()` | new, with its reason below |
| the open-above place | `popup.ts` (`above`), then `Float`'s property | existing, extended |
| Clear all's box and its checkboxes | `Float` with `Choices` (`look: "check"`) | existing, extended where a row needs a sign and a count |
| the help box | `src/shared/toasthelp.tsx`, on the button of `HelpButton` and a `Float` | new (D94-A); `help.tsx` extended for a box in place of its `HelpText` |
| the copy icons | `CopyPair` of `copy.tsx` | existing |
| the three settings | `prefs/Settings.tsx` (`DevRow`, `Select`, `Switch`), `SETTING_KEYS`, `SETTING_LABELS`, `SETTING_STORE`, `validSetting` and `storedSettings` of `app.js`, `docs/ui.md` "My settings" | existing, extended |
| the icons | symbols in the sprite of `index.html` and `connect.html`; `third_party/tab-stash-icons/` with its licence and note; `internal/credits/credits.json` by `make credits` | new |
| the tags of a translated text | `i18n.js`, beside `tNodes` (a proposal) | new (D113-B) |
| the column's place over boxes | `src/shared/toasts.tsx`, as `showBubble` places its bubble | new (D112-B) |
| `showToast`, `hideToast` | `components.js`, `src/plain/components.d.ts` | existing, a thin wrapper (D85-A); the plain scripts reach the parts as `MassimoParts.toast` |

**Why a new tooltip.**
`Tip` is a click-open box with a label's explanation; `useTipOn` the same for
buttons that cannot be used; `Float` a box under a button.
All three are boxes of `popup.ts`'s stack: one open at a time, closed by a click
outside and by Back, closing the menus.
A tooltip is none of these: it must not close a menu, nor be closed by one, nor
count in Back.
It uses `popup.ts`'s place, which gains an above option, and not its stack.
The reason goes into the tooltip's comment (CODE_STYLE §3).

### What the real build takes from the test page, and what it leaves

The test page (about 2,900 lines of markup, style and script at its round 21) is
the reference for what each rule does; this plan stands without it.
The real build must do all that the rules above say, and these things the page
shows:

- the height limit, which the page works out three ways (`fitting`, `fits`,
  `shares`): one function;
- the test for "this card is held", written three times: one;
- the guard and the shield, and the hide button's own guard: one mechanism;
- the place of a card, spread over `waiting`, `piled`, `pos`, `due`, `spot`, and
  classes: one state, `state` of the handle derived from it;
- the wait before the ladder falls, which the page re-derives from the CSS
  transition's progress in script: named durations the style and the store share,
  and reduced motion gives a wait of none, as it does on the page;
- the test for "a card is moving", which the page asks its running animations
  for every 100 ms: the store knows its own moves and halts the times itself (a
  proposal);
- the tooltip and the Clear all box each placing a floating box of their own: the
  app has `popup.ts` and `Float`;
- about twenty `open` branches: the open pile is a mode of the column, not a
  second code path through each function;
- the card moved by a swipe: no fling at its end (the browser would take the next
  tap to stop it);
- the heir of the focus: a card closed with the focus on it hands the focus to
  the card that takes its place, else to the pile's front card.

What it must leave:

- `innerHTML` (the page writes its signs and help so; `TestUINoHTMLInjection`
  refuses it): the signs are sprite symbols or JSX;
- the page's own colours and variables: the app's (`--card`, `--line`,
  `--accent`, `--bad`, `--warn-mark`, `--ok`, `--muted`), no new colour token;
- the page's panel of settings: every setting of it but D75-E's three is a
  constant;
- the page's buttons that add messages, and its text.

Two places where the page and the app differ:
the page counts a time by its own characters, `Result` on `main` counts full
twelves and 10 s more: one global function, in proportion (D68-J);
and the page labels its scroll arrows "Newer messages" and "Older messages",
which cards sent to the back make wrong (D103-A).

### Facts that bear on the toast blocks

- **The tests that read `#toast`.**
  `CodesTest.kt` reads `#toast`, its `hidden` class and its text, and
  `#profile-tokens li.token-marked`; `ListTest.kt`, `AddLinkTest.kt` and
  `ServerCaTest.kt` read the toast's `hidden` class and text.
  Block 4 names what replaces them (the cards of `#toasts`) to MobileApp,
  or keeps the answers its tests need.
- **CI's `changes` step** (`.github/workflows/ci.yml`).
  `app=true` for `app/`, `src/shared/`, `src/connect.tsx`, `tools/uibundle/`,
  `third_party/preact/`, the app's scripts and workflows, and every file under
  `internal/server/ui/` but `index.html`, `partials/`, `src/` (other than the two
  above), `parts.js` and `vendor/`.
  So `connect.html`, `connect.js`, `components.js`, `style.css` and the i18n
  files start the Android jobs; a block that changed only `partials/toast.html`,
  `index.html` or other files of `src/` would not:
  then `gh workflow run ci.yml --ref <branch>`, or tell MobileApp what
  replaces the tests.
- **The boxes.**
  `#toast` is inside `#page-root` (Dropdowns' Block 20), which the password box
  (`PageModal`) makes inert: Block 10 takes the column out of it (D112-B).
  Restore a backup and the second factor box (`Modal`), `FormsDialog` and the
  app's fingerprint, move and link boxes are in the browser's top layer, where
  everything outside the dialog is inert;
  `showBubble` already puts its bubble into such a dialog.
  The question boxes (`Question`, `MassimoParts.confirm`) are floats under a
  button, not dialogs.
- **The events cover the shown Cube alone.**
  The page's event stream is one Cube's (`connectEvents`), and the server sends
  a Cube's notification on that Cube's streams (`streamNotification`).
  So for a Cube that is not shown the page hears neither `connected` nor "Cube
  offline" or "Cube back", but by Web Push (the service worker's message) where
  this browser gets it.
  The read of the Cubes (`loadCubes`: the poll, every `settings.poll` seconds,
  10 by default and 2 to 3600, and the events that call it) lists every Cube of
  the user with `connected`, so it is what covers them all (D101-C):
  for a Cube not shown the warning goes up to a poll interval late.
- **The keyboard.**
  The test page opens a lone card by a tap, and has no keyboard way to do it;
  the real build gives a keyboard way to every action a tap has (D105-C).
- **Touch.**
  Selecting text by a long press on a touch screen is unverified, also with the
  context menu off (D97-A);
  the phone is untested, and Android may cancel a long press;
  the app's WebView too.
- **The connect page** bundles `src/shared/` (`tools/uibundle`): a shared part
  calls no global of the web page's scripts but those that page loads
  (`i18n.js`, `components.js`); the guard refuses the build otherwise.
  It has no My settings, so its messages take the defaults (D106-A).
- **Before the parts have loaded** a call of `showToast` has no column:
  `parts.js` and `connect-parts.js` load after the plain scripts and before
  their pages start, so no caller of today runs earlier (to be checked in
  Block 4);
  `showToast` keeps a call made early until they are there (D111-A).

### How the toast work is cut

The toast work is five blocks (4, 9, 10, 11 and 13), where v1.0 had one (4).
A first cut would be Block 4 for the model, Block 9 for the shared parts and
Block 10 for the column.
That stands in its order, with these changes, each for a reason:

- **Block 4 has a view.**
  A model with nothing that draws it cannot be run or tested, and the nine
  call sites of `showToast` need something to show them.
  So Block 4 carries the card and a plain list of cards, one above another,
  each counting its own time.
  The card and the store stay; Block 10 replaces the list with the column.
  Between the two the list has no limit on how many show (D110-A).
- **Block 9 is the tooltip and the open-above place alone.**
  They reach every icon-only button of the app and have a caller at once; the
  bar's buttons and the wrapper have none before the column.
  `PileFront`, the bar and the icons go with the column (Block 10), where they
  are drawn: a shared part with no caller is dead code on `main` and cannot be
  tested but by a fixture page.
  Blocks 4 and 9 are independent and may be built together.
- **The column is two blocks.**
  Block 10 is the closed column: the ladder, the pile with its front card and
  bar, the plan of times, holding, the guards, the height limit and the setting
  that belongs to it.
  Block 11 is the open pile, the gestures and Clear all.
  The test page's column is some 1,850 lines of script (the builder's
  estimate of its round 15): one pull request for all of it could not be
  reviewed, and the open pile (the scrolling column, the layer behind it, the
  rubber band) is its own piece that nothing in the closed column needs.
- **The help is Block 13.**
  Its text in six languages is one piece to review, it describes what Blocks 10
  and 11 build and needs `Float`'s above place, which Block 11 adds.

### Headers today, by level

| What | Element today | Where |
|---|---|---|
| The product's name | `h1` | both top bars |
| A page's title | `h2` | `src/chrome/Bar.tsx`, `src/log/Log.tsx`, the house (`src/rooms/House.tsx`), the app's Servers |
| A card's title, with its fold button | `h3` | the 12 card partials, My profile, My settings, Notifications |
| A tile's title | `h2`, the page title's level | room tiles (`src/rooms/Tile.tsx`), "Devices without a room", the app's "Run the server on this phone" |
| A section of the app's page | `h3` | "On this network" |
| A group's title (`GroupTitle`, muted, a line above) | `h3`, the card's own level | Notifications (3), Sessions and keys, Linked accounts, Appearance's columns, the server backups' Backups, Targets and Keys |
| A plain title | `h4`, in several looks | Integrations (users, waiting, found), Update history, the radiators and devices of a room's configuration, a choice list beside All and None, the week program's day copy, the app's server panel (2) |
| The repair box and its entries | `h3`, `h4` | `src/shared/repair.tsx` |
| No header | a fold's summary (Change password, Second factor, New API key, a role's Capabilities, the app's link in System info and in the app's server panel), a panel's name, a row's label (`p.action-title`) | |

A dialog, the scheme editor, the app's server panel and the sign-in card are
each a page of their own, with their own titles.

Page by page:

| Page | Cards and tiles | Groups, titles and folds inside |
|---|---|---|
| Rooms | the house, the room tiles, "Devices without a room" | a tile's configuration (radiators, devices, the copy's choice lists, the week program), the repair box |
| Log | the log's one tile | none |
| My pages | My profile, My settings, Notifications | groups: Sessions and keys, Linked accounts, Appearance's columns, Notifications' three; folds: Change password, Second factor, New API key |
| System settings | Cubes, Users, Sign-in providers, Integrations, Roles, Capabilities | Integrations' three plain titles; in a user's panel Sessions and keys and Linked accounts; the repair box; a role's Capabilities fold |
| Maintenance | Software update, Maintenance, Limits, Server backups, Cube backups | Update history; the groups Backups, Targets, Keys; a restore's steps |
| Cube settings | the Cube's panel, Cube backups | the repair box |
| System info | one tile without a head | folds: Add to the Android app, Store, Configuration, Credits |
| The app's page | "On this network", "Run the server on this phone" | the server panel's "Server" and "Certificate", and its fold of the app link |

### The level model (D70-A)

| Level | What it titles | Element | Look |
|---|---|---|---|
| Page | a page | `h2` | the page bar's title |
| Card | a section of the page that folds or stands alone, a tile included | `h3` | the cards' titles of today |
| Group | a titled part of a card | `h4` | today's group title: muted, 1rem, 600, a line above |
| Caption | a small title over a list or a set of fields, in a group, a panel or a form | `h4`, inside a group `h5` | one look: 0.9rem, 600, no line |

No level is skipped, and each level has one look.
The levels are built as common components in `src/shared/`: `GroupTitle` for a
group's title and a new one for a caption; a card's title stays the `h3` of its
HTML partial.
Folds' summaries, panels' names and row labels stay what they are.
A dialog keeps its title and its step titles;
a caption inside it takes the caption's look.

Where today's pages differ:

1. Group titles are `h3`, the card's level.
2. Integrations: "Waiting" and "Found" stand in the card, so they are groups;
   the users inside a panel are a caption.
3. Update history stands in its card: a group.
4. The repair box stands inside a card (Cubes, a room tile):
   its title is a group, its entries' names captions.
5. Captions have several looks.
6. Room tiles, "Devices without a room" and the app's server tile are `h2`:
   they are cards.

### Dropdowns' Blocks 20 and 21, and the app

Both are merged (#747, #746), so no block of this plan waits for them.
What they left that matters here: the password box leaves the browser's top layer
(`PageModal`, `#page-root` inert while it is open), and `#toast` sits inside
`#page-root` until Block 10 (D112-B).

| Block here | Shared files | The app's page changes |
|---|---|---|
| 4 | `components.js`, `i18n.js`, `connect.js`, `connect.html`, `style.css`, `src/shared/` | yes |
| 5 | `components.js`, `connect.js`, `src/shared/` | yes |
| 6 | `shared/passwordask.tsx` | yes |
| 7 | `shared/password.tsx` | yes |
| 8 | `connect.html`, `connect.js`, `src/shared/` | yes |
| 9 | `shared/icon.tsx`, `shared/menu.tsx`, `shared/popup.ts`, `components.js`, `connect.js`, `style.css` | yes |
| 10 | `src/shared/`, `connect.html`, `connect.js`, `style.css`, the sprite | yes |
| 11 | `shared/float.tsx`, `shared/popup.ts`, `src/shared/`, `style.css` | yes |
| 12 | `profile/Factor.tsx` | no |
| 13 | `shared/help.tsx`, `src/shared/`, `style.css` | yes |

The app bundles `src/shared/` through `src/connect.tsx`
(`tools/uibundle/guard.go`, run by `make ui`),
so what Blocks 3 to 13 change reaches the app with its next build.
AP ServerTrust's Blocks 8 and 10, which changed `connect.js` and the app's
page, are merged (#764, #768).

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
"Facts that bear on the toast blocks").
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
Block 4 moves its toast to the new model; Block 12 adds a second badge.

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
Block 4 replaces its automatic time (D68-J).

### Block 4: Toasts: one model, five kinds, a stacked list, and the time rules

Block 3 and Dropdowns' Blocks 20 and 21 are merged.
Base `origin/main`.
Changes `src/shared/toast.ts`, `toaststore.ts`, `toastconst.ts`,
`toastkinds.ts`, `toastcard.tsx` and `toasts.tsx` (new), `src/shared/time.ts`,
`result.tsx`, `src/index.ts`, `src/connect.tsx`, `components.js`,
`src/plain/components.d.ts`, `partials/toast.html`, `connect.html`,
`connect.js`, `login.js`, `notify.js`, `app.js`, `style.css`,
`src/header/send.ts`, `src/profile/send.ts`, `src/profile/index.tsx`,
`src/signin/Owner.tsx`, `src/prefs/Settings.tsx`, `i18n.js`,
the six language files, `docs/ui.md`, `docs/app.md`, `docs/ui-testing.md`,
`app/android/app/src/androidTest/kotlin/ch/metaworx/massimo/AddLinkTest.kt`,
`CodesTest.kt`, `ListTest.kt` and `ServerCaTest.kt`, and the UI tests.

1. **One time (D68-J).** `autoMs(text)` in `src/shared/time.ts`: the characters
   of the text (a toast's: its title, text and links, tags not counted) divided
   by the reading speed, in proportion, at least 2 s and at most 15 s.
   The speed is a host the web page registers, as `helpHost` of `help.tsx`
   does, medium where none is registered (the app's page).
   `result.tsx`'s `msOf` calls it and `AUTO_MS`, `AUTO_STEP_MS`, `AUTO_CHARS`,
   `AUTO_MAX_MS` go from there; `test_result_line.py`'s `stays()` and
   `test_limits.py` take the new time from one place.
2. **The handle.** `createToast(...)` as D85-A: `id`, optional `key` (a repeated
   key updates the toast, makes no second and starts its time anew, D109-A),
   `state`, `startTime` and the running time gathered, `cancel()`,
   `replace()` declared in the interface and documented as not built (it fails
   loudly, not silently, when called),
   and `done`, a result that says why the toast is gone (closed, timed out,
   answered, cancelled, cleared).
3. **The kinds (D92-A), buttons, links and the time (D117-A, D116-A).** A
   toast's kind is error, question (it has a button: D78-A, whatever kind its
   caller names), warning, success or info.
   `showToast(text, { title, kind, buttons, links, timeout })` replaces `tone`,
   `ms` and `action`: `buttons` a list of `{ label, run }`, `links` a list of
   `{ label, href }` (the shapes are proposals); `timeout` 0, -1, milliseconds
   or left out, as under "Time".
   `say(text, { kind, server })` of `connect.js` replaces `bad`;
   `notify.js` maps a notification to its kind, the table of "Kinds";
   every call site takes the kind of the table under "Toasts today".
4. **The store**, apart from the handle and the components that draw it
   (D85-A): the queue, the time plan, hold and release, `clear`, with its
   times and sizes named in `toastconst.ts`.
   Block 4 uses the states `preview` and `gone`; the type declares them all.
   A toast's own time counts only while its card can be seen and no hold is
   on it; a time of none (an error, a question or a caller's 0, or any with
   "Messages stay until closed") never ends.
5. **The view.** `#toasts` (a region, `aria-label` `toast.region`) replaces
   `#toast` in `partials/toast.html` and `connect.html`;
   `toasts.tsx` draws the cards as a plain list, the oldest at the foot,
   newer ones above, each counting its own time;
   `toastcard.tsx` draws the card as under "The card" (created date-time by
   `fmtWhen`, optional title, the text with `CopyPair` around the whole of it
   and around each `<code>`, the buttons and links left of the ×, wrapping
   where they do not fit, ×, an edge in the kind's colour;
   `role="alert"` for an error and a question, `role="status"` for the rest:
   a proposal).
   **Tags (D113-B).** A reader of a translated text (`tTags(key, params)`
   beside `tNodes` in `i18n.js`, a proposal) turns `<b>`, `<i>`, `<code>` and
   `<br>` into parts before the names are filled in;
   `showToast` takes a string or those parts, and never reads a string for tags.
   Anything else shows as written;
   tags count nothing in the reading time and are not copied, `<br>` copies as a
   new line;
   each `<code>` has its own copy icon;
   the parts are drawn as elements, never by `innerHTML`.
   The old `.toast` rules and `body.signed-out #toast` go; `#toasts` is hidden
   when signed out, and its cards fit a window of 390 px.
6. **The callers.** `showToast` of `components.js` stays, as a thin wrapper
   that calls `MassimoParts.toast.create` and returns the handle, and keeps a
   call made before the parts have loaded until they are there (D111-A).
   Of today's callers only the "Cube offline" notification gives a time.
   `hideToast()` drops only the messages that have a time (D107-A);
   a new `clearToasts()` drops all, for `login.js`' sign-out;
   `connect.js` keeps the handle of the toast "does not answer" in
   `conn.toast` and takes it back by `cancel()`.
   My profile's failure in line and toast closes as one.
   **"Cube offline" (D101-C).** `notify.js` raises it with `timeout: 0` and the
   key `cube_offline|<serial>`, and takes it back by `cancel()`: on the Cube's
   `cube_online` notification, and on each read of the Cubes (`loadCubes` of
   `app.js`) that lists the Cube connected.
   That covers every Cube of the user, where the event stream covers the shown
   one alone ("Facts that bear on the toast blocks").
7. **The settings (D75-E).** "Messages stay until closed" (`toastStay`) and
   "Reading speed" (`readingSpeed`: `fast`, `medium`, `slow`) in
   `SETTING_KEYS`, `SETTING_LABELS`, `SETTING_STORE` and `validSetting` of
   `app.js`; a `Switch` and a `Select` in a `DevRow` each, with their helps, in
   `src/prefs/Settings.tsx`.
   The server keeps them in the preferences' opaque `ui` object as it does the
   others, so no Go changes.
8. **`MassimoParts.toast`** is registered in `src/index.ts` and
   `src/connect.tsx` (the app's bundle then has twelve entries instead of
   eleven: `docs/ui.md` and `docs/app.md` say so).
9. **The tests that read the toast.** `held_timers(page, "toast")` follows the
   store (hold and release of the store's clocks, not `toastState.timer`),
   `toast_gone` and `toast_says` read the cards of `#toasts`;
   the four instrumented tests read the cards of `#toasts` where they read
   `#toast`, its `hidden` class and its text;
   the files of "Toasts today" follow.
10. **Texts**: `toast.region` ("Messages"), `toast.messageWhat` ("the
    message", for `copy.what`), `settings.toastStay` ("Messages stay until
    closed"), `help.toastStay`, `settings.readingSpeed` ("Reading speed"),
    `settings.readingSpeed.fast|medium|slow` ("Fast", "Medium", "Slow"),
    `help.readingSpeed`; the × is `action.close`.
11. **Docs**: `docs/ui.md`: a new section "Toasts" (the model, the kinds, the
    times, buttons, links and tags), the rows of the shared parts (`toast`,
    `toastkinds`, `toastcard`, `toasts`), "How the page is built" (the skeleton,
    the bundle's entries),
    "My settings" (the two rows), and the places that give a time
    (the passages naming 8 s, 10 s, 15 s and 30 s); `docs/app.md` (the app's
    toast); `docs/ui-testing.md` (the helpers).
12. Fragments `Changed/claude-uicleanup-toasts.md` ("A message stays as long as
    reading it takes, an error and a question until closed, a \"Cube offline\"
    until the Cube is back, and messages stack, each in its kind's colour.") and
    `Added/claude-uicleanup-toast-settings.md` ("My settings: Messages stay
    until closed, and Reading speed.").

**Verification**

- `tools/ui-test/test_toasts.py`, in four cases, with the page's clock:
  at each reading speed a success goes after its text's time and not before,
  never before 2 s or after 15 s; an error and a question stay and close by ×;
  each kind's edge has its token's colour, in light and dark; a notification of
  each kind of the table takes it; two toasts stand one above the other, each
  with its own time; the pointer and the focus hold a card's time; × gives the
  focus back; a repeated key updates the card and starts its time anew;
  `cancel()` takes back the connect page's "does not answer"; with "Messages
  stay until closed" a success stays, one with `timeout` -1 too; `timeout` 0
  keeps a success and -1 times an error; a message with two buttons and a link
  wraps them left of the × at 390 px, a button runs and closes it, the link
  leaves it, and a link alone makes no question; a translated text with each tag
  (one the test puts into the table) draws it and counts and copies without it,
  `<br>` as a new line, and a plain string with the same shows it as written; a
  "Cube offline" stays past any time and goes when a read of the Cubes lists its
  Cube connected, a Cube that is not shown among them, with "Cube back" on (a
  success follows) and off; sign-out leaves no toast for the next user; a card
  copies its message and each `<code>` by its icon, and a click on the text
  copies nothing; the text can be selected.
- The files that touch toasts (list under "Toasts today") stay green.
- `make ui`, `make ui-check`, the idioms and server tests named above, and
  CI's Android job (the four instrumented tests).

### Block 5: The lines the plain scripts write

After Block 4 (both change `components.js`); Block 3 and Dropdowns' Block 20
are merged.
Changes `components.js`, `src/shared/result.tsx`, `src/index.ts`,
`src/connect.tsx`, `app.js`, `rooms.js`, `connect.js`, `docs/ui.md` and
UI tests.

1. `showResult` hands the element to `MassimoParts.result` (an entry this block
   adds in `src/index.ts` and `src/connect.tsx`; the app's bundle then has
   thirteen entries), with a mark for a state or a hint;
   before the parts have loaded it writes as today.
2. The seven elements of the first table get their flags.
3. `app.js` still takes back its "not sent" lines,
   and a line closed leaves that list.
4. Fragment `Changed/claude-uicleanup-page-lines.md`.

**Verification**

- UI tests: a deleted room's line goes; a failed one stays and closes;
  "cannot load" has no ×; a reconnect still drops "not sent";
  on the app's page a failed save stays.

### Block 6: Errors drawn by hand

Waits for nothing (Block 3 and Dropdowns' Block 20 are merged).
Changes the files of the table's Block 6 rows.

1. Each becomes `Result` with × and no time,
   keeping its id, classes and `role="alert"`.
2. Where a line stands empty in the page until it is needed, it stays so
   (`kept`).
3. Fragment `Changed/claude-uicleanup-error-lines.md`: "Errors have a ×."

**Verification**

- The tests of these dialogs and forms stay green;
  the four cases show a × on a dialog's error that neither moves its buttons
  nor takes the dialog's focus from its fields.

### Block 7: States and hints drawn by hand

Waits for nothing (Block 3 and Dropdowns' Block 21 are merged).
Changes the files of the table's Block 7 rows.

1. Each becomes `Result` with neither × nor time; a failed load with a button
   (System info's app link) keeps it beside the text, as a child of `Result`.
2. No look and no behaviour changes; no text, no fragment.

**Verification**

- `make ui-screenshots` of the pages concerned show no difference;
  the existing UI tests stay green.

### Block 8: One level model for headers

D70-A is decided (Dropdowns' Block 20 is merged).
Changes `src/shared/grouptitle.tsx`, `caption.tsx` (new), `repair.tsx`,
`choices.tsx`, `src/integrations/Integrations.tsx`,
`src/software/Software.tsx`, `src/rooms/Tile.tsx` and `ConfigDevices.tsx`,
`week-program.js`, `partials/unlisted.html`, `connect.html`, `connect.js`,
`style.css`, `docs/ui.md` (a new section, "Headers and their levels") and UI
tests.

1. **The parts (D70-A).** `GroupTitle` is the group's, an `h4`; a new shared
   `Caption` is the caption's, `h4`, inside a group `h5`.
   The Preact parts use them; the plain scripts (`week-program.js`,
   `connect.js`) write the same element and class.
   The card heads stay in the HTML partials.
2. "Waiting", "Found", "Update history" and the repair box's title are
   `GroupTitle`s.
3. One look for captions; the remaining plain titles take the part.
4. The tiles of the Rooms page and the app's server tile are `h3`,
   looking as today.
5. Fragment `Changed/claude-uicleanup-headers.md`.

**Verification**

- `tools/ui-test/test_headings.py`, in four cases: on every page no level is
  skipped, every card's title is an `h3` and every group's an `h4`.
- The tests that look for `h3.group-title` or `#update-history h4` follow.
- Screenshots of System settings, My profile, Rooms and the app's page.

### Block 9: A tooltip on every icon-only button

Waits for nothing; independent of Block 4, and both may be built at once
(each merges `main` if the other went first: they share `src/shared/`,
`style.css`, `components.js` and `docs/ui.md`).
Changes `src/shared/tooltip.tsx` (new), `icon.tsx`, `menu.tsx`, `popup.ts`,
`src/index.ts`, `src/connect.tsx`, `components.js`, `connect.js`, the
icon-only buttons the inventory below finds, `style.css`, `docs/ui.md`,
`docs/ui-testing.md`, `tools/ui-test/helpers.py`,
`tools/ui-test/idioms/copies.txt` and UI tests.

1. **The part.** `tooltip.tsx` mounts once (in `src/index.ts` and
   `src/connect.tsx`, as a part with no region) and listens on the document,
   so that a button of the plain scripts and one of Preact are served alike:
   it shows the text of an element's `data-tip` in one `role="tooltip"` box,
   `aria-hidden` (the button's own accessible name is what a screen reader
   reads).
   It shows on hover 0.4 s after a real mouse move onto the button (not when
   the page scrolled under a still mouse), at once on keyboard focus
   (`:focus-visible`), and on touch after a 0.5 s hold, and the release of
   a hold that showed the tip does not press the button.
   It goes on leaving, blur, Escape, a press and a scroll.
   Its text is the button's `title` where it has one, else its accessible name
   (D83-B); seven buttons have a `title` of their own today, worded otherwise
   than their name (six `IconButton`s, and the help button `app.js` makes).
2. **Its place.** Above the button, kept inside the window's sides, by
   `popup.ts`: its placing function gains an `above` option and is exported
   for a box that is not in the popup stack (the tooltip must not close a
   menu or count in Back).
   Where there is no room above (a header's button) it opens under the button
   (D114-A).
   In a dialog of the top layer the tip is drawn in that dialog, as `showBubble`
   draws its bubble, or it would lie under the dialog.
   `Floating.above` and `Float`'s property come with Block 11, which is the
   first to use them.
   `popup.ts`'s comment "No box opens upward, but one in a modal dialog" says
   what it then is.
3. **Why not `Tip`, `useTipOn` or `Float`.** They are click-open boxes in the
   popup stack, one open at a time and closing menus; a tooltip is none of
   these (CODE_STYLE §3: the reason in the new part's comment).
4. **The button.** `IconButton` sets `data-tip`, the `title` if given else the
   label, and no native `title`; where a title's wording differs from the name,
   the button keeps it for a screen reader as `aria-description`
   (a proposal).
   `iconButton()` of `components.js`, the `summary` of `menu.tsx`'s
   `Dropdown` and the plain scripts' hand-built icon-only buttons
   (`connect.js`' `server-close` among them) set the attribute the same way.
   The inventory: the builder lists every `<button>` and `<summary>` without a
   visible text (`IconButton`'s eight uses, `iconButton()`'s one use in
   `app.js`, the ☰ and ⋯ menu buttons and a `Picker`'s summary that shows only
   an icon, the copy icons, `copyLabel` and `copyIcon` of `components.js`,
   which set a `title`, the × buttons, a grep of `aria-label` in `src/` and
   `aria:` in the plain scripts), moves each to `IconButton` or `iconButton()`
   where it is hand-built, and puts the list into the pull request.
5. **Tests that read the title.** `helpers.py`'s `copies` (name, title and
   `aria-label` equal), `idioms/copies.txt` and the tests that read
   `title` of an icon button follow: they read `data-tip`.
6. **Docs**: `docs/ui.md` (the tooltip's row in the shared parts; "Menus and
   tips": how it differs from `Tip`), `docs/ui-testing.md` (a helper that
   reads a button's tooltip).
7. Fragment `Added/claude-uicleanup-tooltips.md`: "Every icon-only button
   shows a tooltip naming it, on hover, on keyboard focus and on a long
   press."
8. No new text: the names and titles exist.

**Verification**

- `tools/ui-test/test_tooltip.py`, in four cases, with the page's clock:
  hover shows after 0.4 s of a real mouse move and not on a still one;
  keyboard focus shows it at once and blur hides it; Escape hides it;
  its text is the button's `title` where it has one, else its accessible name,
  a menu's summary button among them; it stands above the button and inside
  the window at 390 px, and under it for a button at the window's top; on a
  button in a modal dialog it shows above the dialog;
  on a touch context a 0.5 s hold shows it and the release does not press the
  button, a short tap presses it; opening a menu and the tooltip do not close
  each other.
- The tests that read `title` follow; `make ui`, `make ui-check`, the idioms
  and server tests, and CI's Android job.

### Block 10: The toast column: previews over a pile, its front card and bar

After Blocks 4 and 9.
Changes `src/shared/toaststore.ts`, `toastconst.ts`, `toastcard.tsx` and
`toasts.tsx`, `src/shared/pilefront.tsx` and `toastbar.tsx` (new),
`partials/toast.html`, `index.html` and `connect.html` (the icon symbols and
the column's place), `connect.js`, `third_party/tab-stash-icons/`
(new), `internal/credits/credits.json`, `src/prefs/Settings.tsx`, `app.js`,
`style.css`, the six language files, `docs/ui.md`, `docs/ui-testing.md` and
UI tests.
This replaces Block 4's plain list by the column of "The toast as specified"
with the pile closed.

1. **States and plan.** The store moves a toast through `waiting`, `preview`,
   `pileHidden`, `pileVisible` and `gone`, by the three flows;
   the time plan is the one place that says which countdown runs
   (D79-A, D80-A, D90-A, D91-A); a card that becomes the pile's first restarts
   at its full time; a hidden card and a waiting arrival count nothing;
   while a card moves nothing counts.
2. **The column** is drawn by `toasts.tsx` from one layout function whose
   direction is one parameter (D88-A; only the foot is built): the front
   card with its bar, the frames at the card's height, the previews 8 px apart,
   "hide previews"; a closed pile of two cards keeps room for one frame only.
   **Over boxes (D112-B, D107-A),** as under "Over boxes": `#toasts` leaves
   `#page-root` on both pages and lies above the password box's layer
   (`.page-backdrop`, `dialog.page-modal`);
   while a dialog of the top layer is open the column stands in the topmost
   one, one that does not join `popup.ts`'s stack too (`FormsDialog`, those of
   `connect.js`), goes back when it closes and is never left in a dialog that
   leaves the page;
   while a question box is open it steps aside.
   Times and sizes are named constants in `toastconst.ts`: the preview's 5 s,
   the 10 s of reading time that splits short from pile-bound, the 15 s turn,
   the 0.5 s hold, the 1 s guard, the 0.5 s shield, the 0.25 s crossing,
   `GAP`, `STEP`, `EDGES`, and the object `FRACTIONS = {
   LADDER_FALL_FRACTION: 1 / 3, SWIPE_COMMIT_FRACTION: 1 / 3 }` (D81-A), which
   a test may set.
3. **The front card and bar.** `PileFront({ behind, card, bar })` as under "The
   front card and its bar" (D84-A): two adjacent boxes of one width and left
   edge, 4 px apart, the card with its kind, the bar 42 px (50 px on touch)
   with a 4 px gray left border, the frames drawn from `behind` (at most two
   kind names, a left mark each), the bar a slot.
   The bar shows from two cards in the pile, takes no room before that
   (D93-A) and holds the counts, one per kind (a two-digit number under its
   sign where the width is short), "send to the back" and, over the previews,
   "hide previews"; the pile's toggle and Clear all come with Block 11, "?"
   with Block 13.
   The wrapper owns the layer behind the card and the frames, which ends at the
   card's foot, and the guard of the front card and of "send to the back"; the
   time line sits along the card's bottom edge.
   The counts' signs are sprite symbols or JSX, never `innerHTML`.
4. **Holding, the guards and the height limit** as specified: one function
   for "this card is held", one for the guard, one for the limit and the
   shrink; the shrunk text scrolls and fades.
5. **The fall of the ladder** after a third of the leaving card's way
   (`FRACTIONS.LADDER_FALL_FRACTION`), the wait derived from the transition
   itself through one named duration both the style and the store use;
   with less motion asked for no wait, no slide, and the line in quarters,
   followed live (D96-A).
6. **No long-press menu** (D97-A): the cards prevent `contextmenu` from a
   touch or a pen pointer, not from a mouse or the keyboard, and not on a link;
   `-webkit-touch-callout: none` on the card.
7. **The icons** (D82-A): the symbols `icon-basket-one` (one line, up and
   down arrows) and `icon-basket-pile` (three lines, chevron) from Tab Stash's
   `icons/stash-one.svg` and `stash.svg`, and `icon-basket-clear` (the basket
   with a raised X); `third_party/tab-stash-icons/LICENSE` and `MASSIMO.md` as
   `third_party/tabler-icons/` has (source, licence MPL 2.0, what was changed),
   then `make credits`.
8. **The setting "Shown in full"** (D75-E): key `toastShown` (`25`, `40`,
   `60`, default `40`) as Block 4's settings are wired, a `Select` in a
   `DevRow`.
9. **The "back to top" button** (D98-A): the store gives the column's height to
   the page's style, and `.icon-btn.to-top` stands above it while the column
   holds messages.
10. **Texts**: `toast.count.error.one|other`,
    `toast.count.question.one|other`, `toast.count.warning.one|other`,
    `toast.count.success.one|other`, `toast.count.info.one|other` (Polish also
    `.few|.many`), `toast.stashOne` ("Send the front message to the back"),
    `toast.hidePreviews` ("Hide previews"), `settings.toastShown` ("Shown in
    full"), `settings.toastShownPct` ("{pct} % of the window"),
    `help.toastShown`.
11. **Docs**: `docs/ui.md` ("Toasts": the column, the times and the plan, the
    rows of `PileFront` and the bar, "My settings"), `docs/ui-testing.md`.
12. Fragment `Added/claude-uicleanup-toast-column.md`: "Messages show as a few
    previews over a pile that counts them by kind, and lie on top of boxes."

**Verification**

- `tools/ui-test/test_toast_column.py`, in four cases, written anew from the
  rules above (the test page's own check suites are the builder's scratch and
  not in the repository; they are a model for what to check):
  a short success counts its full time as the lowest preview and leaves, and at
  each speed the reading time of 10 s splits short from pile-bound; a longer one
  and an error run 5 s and then fall into the pile; the front card's time
  stands while the lowest preview counts, but for one pile card and a short
  preview; no time runs while a card moves; the line is solid or dashed, blue
  or gray, none while a preview waits for a counting front card, and in
  quarters with less motion; a card that becomes the pile's first restarts at
  its full time; a held preview holds every newer one and the front card, and
  new arrivals wait; the guards dim and disable for 1 s and 0.5 s and never
  after the user's own action; the limit pushes the lowest preview into the
  pile at 25, 40 and 60 %, shrinks the texts, and a held card is not pushed
  out; `PileFront` is two adjacent boxes of one width and left edge, 4 px
  apart, the bar 42 px with a mouse and 50 px with touch, at most two frames
  each with a kind mark; the bar from two pile cards, none before, its counts;
  "send to the back" and "hide previews"; a `contextmenu` from a touch pointer
  is prevented, from a mouse or on a link not; "back to top" stands above the
  column; with the password box open a message raised then closes by its ×, and
  so with Restore a backup open and, on the app's page, with a connect box open,
  and a message left there is still there once the box has closed; with a
  question box open the column is not shown, and it returns.
- A property test with a random use of `createToast`, hold, release, close and
  the clock holds the invariants: every toast in exactly one state, the counts
  equal the cards, nothing counts while a card moves.
- The ladder's fall is waited for with `animations_done` and the store's state,
  not a time (CSS transitions do not run under the page's fake clock).
- `make ui`, `make ui-check`, the idioms and server tests, `make credits`
  (the tests of `internal/credits` and `tools/credits` pass), and CI's Android
  job.
- On the owner's phone, with the real build: whether a long press still selects
  a card's text (D97-A).

### Block 11: The open pile, the gestures and Clear all

After Block 10.
Changes `src/shared/toaststore.ts`, `toasts.tsx`, `toastcard.tsx`,
`toastbar.tsx`, `float.tsx`, `popup.ts`, `choices.tsx` (where a checkbox row
needs a sign and a count), `style.css`, the six language files, `docs/ui.md`,
`docs/ui-testing.md` and UI tests.

1. **The open pile** (D95-A; a mode of the column, not a second code path):
   the cards in pile order, the front card at the foot, the layer behind them,
   the dimmed page, the bar at the foot, all gaps equal, the scroll that stays
   in the column and bounces at both ends, new toasts at the top with the cards
   in view unmoved; Escape, a tap outside and the toggle close it; no time
   runs.
2. **The tap**: a tap or click on a card (a lone one too), the gap, a frame or
   the layer opens it, the tapped card keeps its vertical place and flashes
   about 1 s (a steady outline with less motion); a tap in a gap flashes the two
   neighbours and the nearer keeps its place; in the open pile a tap closes it.
   A hold, a drag, a swipe, a selection, a double click's second click or a
   press on a button or link do none of this (a bar button does only its own
   job).
   The toggle is a button, reachable and pressed by the keyboard.
3. **The keyboard (D105-C, D104-A)**, as under "The keyboard": a card reached by
   Tab or Shift+Tab opens the pile, a focus by a click or by the app does not;
   Tab past the pile's ends leaves and closes it, Escape closes it and puts the
   focus back;
   Up, Down, Page Up, Page Down, Home and End move through the open pile and
   keep their usual meaning while it is closed;
   the closed column's buttons stay reachable without reaching a card.
4. **The scroll arrows**: while cards are hidden above or below, an arrow at
   that end in the look of the "back to top" button; a press scrolls one page
   with one card of overlap, to the end where less is left; a tap where an arrow
   just vanished is ignored for 1 s.
5. **The swipe** (D81-A): to the right, by finger or pen, the card box follows
   (the bar and the frames stay), goes at `FRACTIONS.SWIPE_COMMIT_FRACTION` (a
   third) of its width and else springs back; the page's vertical scroll
   still works (`touch-action`); no other direction does anything.
6. **Clear all** (D86-A): the basket with a raised X in the bar, only while the
   pile is open, opens a `Float` box above it, right-aligned, with a `Choices`
   (`look: "check"`) row for each kind present (sign, name, count), in the order
   of D92-A;
   `Floating` and `Float` gain `above`, in a dialog too (`inWindow`); the box's
   button says "Clear N messages", is off with none checked, and the box has
   Cancel.
   Closing it by Cancel, Escape or a press outside leaves the pile; the
   focus returns to the button that opened it.
7. **`cancel()` of a toast in the open pile** leaves the card, marked
   "resolved", until it is closed (a proposal).
8. **Texts**: `toast.pile.open` ("Open all messages"), `toast.pile.close`
   ("Close the pile"), `toast.scrollUp` ("Scroll up"), `toast.scrollDown`
   ("Scroll down") (D103-A), `toast.clearAll` ("Clear all"),
   `toast.clear.title` ("Clear messages?"), `toast.clear.yes.one|other`
   ("Clear {n} message" / "Clear {n} messages", Polish also `.few|.many`),
   `toast.resolved` ("Resolved"); Cancel is `action.cancel`.
9. **Docs** and fragment `Added/claude-uicleanup-toast-pile.md`: "The message
   pile opens to show every message, by a tap or the keyboard, a swipe to the
   right closes one, and Clear all asks which kinds to clear."

**Verification**

- `tools/ui-test/test_toast_pile.py`, in four cases: open and close by tap (a
  lone card too), toggle, Escape and a tap outside; Tab and Shift+Tab into the
  column open it, a click's focus does not, Tab past the end closes it, Escape
  closes it with the focus back where it was; the keys move by a card, by a page
  and to the ends, and scroll the page while the pile is closed; the closed
  column's buttons are pressed by the keyboard without opening it; the tapped
  card keeps its place and flashes; a gap tap flashes two; the arrows show
  while cards are hidden, a press moves a page, a tap where one vanished does
  nothing for 1 s;
  a selection and a button press do not toggle; a swipe to the right closes at
  a third and springs back before (driven by touch events through the browser's
  protocol, since a mouse drag selects text), a swipe down or left does
  nothing; the page does not scroll under the column; a new toast stands at the
  top and the cards in view stay; Clear all's box is above its button,
  right-aligned and inside the window at 390 and 1100 px, with every kind
  present checked but questions (and the questions checked when only they are
  there), the count on its button right, Cancel leaving everything, the focus
  coming back.
- A screenshot of the open pile with one card of each kind, in light and dark,
  in the default and the graphite scheme, looked at: the gray edge of the info
  card reads over the dimmed page in both.
- `make ui`, `make ui-check`, the idioms and server tests, and CI's Android
  job.

### Block 12: The Second factor header says whether it is active or required

D73-A. Waits for nothing (Blocks 1 to 3 are merged).
Base `origin/main`.
Changes `src/profile/Factor.tsx`, the six language files, `docs/ui.md`
("My profile") and `tools/ui-test/test_second_factor.py`.

1. The card's summary (`Foldable` `#me-factor`) gets a `Badge` beside its title,
   as Change password's summary has one (`Profile.tsx`):
   "active" where the user has a second factor (`u.second_factor`, kind `ok`),
   "required" where the user has to set one up and has none
   (`factorMissing(u)`, kind `warn`), no badge else (the two kinds are
   proposals).
2. The notice above the card (`#me-factor-required`) and the reset line under it
   (`FactorResetLine`, SecondFactor's Block 32) stay as they are.
3. **Texts**: `factor.badgeActive` ("active") and `factor.badgeRequired`
   ("required") in six languages.
4. **Docs**: `docs/ui.md`; fragment `Added/claude-uicleanup-factor-badge.md`:
   "My profile says on the Second factor header whether it is active or
   required."

**Verification**

- `test_second_factor.py` in four cases: no badge for a user without and not
  required, "required" for one who has to set it up, "active" once it is on,
  and the badge follows turning it off without a reload.
- `make ui`, `make ui-check`, the idioms and server tests.

### Block 13: The help about the messages

After Block 11.
Base `origin/main`.
Changes `src/shared/toasthelp.tsx` (new), `toastbar.tsx`, `help.tsx`,
`style.css`, the six language files, `docs/ui.md`, `docs/ui-testing.md` and UI
tests.

1. **The button** (D94-A): "?" at the left end of the bar, the button of
   `HelpButton`, extended so that it can open a box in place of its
   `HelpText`.
2. **The box**: a `Float` above the button, left edges in line, inside the
   window, the room above the bar (the whole window where less than 240 px are
   free), scrolling inside; it follows the bar and closes with it;
   Escape and a press outside close it and the focus goes back; all times stand
   while it is open (D90-A).
3. **The text** of "The help": its headings, the signs of the kinds, samples of
   the line and the bar's icons, the same sprite symbols as the buttons; its
   numbers from the constants and the settings; no `innerHTML`.
4. **Texts**: `toast.help.*`, in six languages; the text for "Messages stay
   until closed" and the line about less motion only where they apply.
5. **Docs**: `docs/ui.md` ("Toasts": the help); fragment
   `Added/claude-uicleanup-toast-help.md`: "A \"?\" in the messages' bar explains
   the messages and their buttons."

**Verification**

- `tools/ui-test/test_toast_help.py`, in four cases: "?" only in the bar; the
  box above it, inside the window at 390 and 1100 px, scrolling inside;
  Escape and a press outside close it, the focus back; times stand while it is
  open; the text follows the language, "Messages stay until closed", the height
  setting and less motion.
- `make ui`, `make ui-check`, the idioms and server tests, and CI's Android
  job.

### Build order and bases

| Order | Block | Base |
|---|---|---|
| done | 1, 2, 3 | merged (#745, #749, #751) |
| 1 | 4 | `origin/main` |
| 1 | 9 | `origin/main`, independent of 4; the second to merge merges `main` |
| 1 | 12 | `origin/main`, independent of the others |
| 2 | 5 | `origin/main` with Block 4 (both change `components.js`) |
| 2 | 6, 7 | `origin/main`; free now that Dropdowns' Blocks 20 and 21 are merged |
| 3 | 10 | `origin/main` with Blocks 4 and 9 |
| 4 | 11 | `origin/main` with Block 10 |
| 5 | 13 | `origin/main` with Block 11 |
| 6 | 8 | `origin/main`; shares `connect.html`, `connect.js` and `style.css` |

A block that shares a file with one still open merges `main` after it:
Blocks 6 and 12 share `profile/Factor.tsx`.
No release is cut between Blocks 4 and 10 (D110-A): until Block 10 the list
shows every message without a limit.
Nor before Block 11 without the owner's word: until then the pile cannot be
opened.

### Who is told

Once, when the next block's building starts, one message each
(the messages of v1.0 are not recorded as sent):

- session "MobileApp, Block 8", whose plan asks to be told before the server
  page's shared code changes (`src/shared/`, `src/profile/`, `src/signin/`,
  `components.js`, `login.js`, `app.js`); Block 4 also changes the `#toast`
  that four instrumented tests read;
- AppPages' session: the app's connect page and its bundle change
  (Blocks 3 to 13).

AP ServerTrust's Blocks 8 and 10 are merged (#764, #768), so no block of this
plan waits for them.

### Open points

One question, new in v1.2, with its recommendation first.
It can be taken before Block 4 is merged.

20. **"Cube offline" and "Cube back" for a Cube that is not shown.**
    The page's stream is the shown Cube's, so it hears them for another Cube by
    Web Push alone ("Facts that bear on the toast blocks").
    - **A (recommended).** As today: this plan changes no server code for it;
      the warning, where it shows, goes by the read of the Cubes.
    - **B.** The server sends a user's notification of any Cube on every stream
      the user has open (`streamNotification`, with `docs/api-v1.md`), in Block 4,
      so that the page shows both for every Cube.

**Carried from v1.0**, no question:
after a rollback to a binary of 202 and back, the date can be older than the
password (accepted in Block 1; no action);
a password set before this release has no date until it is changed;
the app shows Blocks 3 to 13 only with a new build of it;
Dropdowns' open point 16, "AP UI cleanup & consistency", is answered by this
plan, its own plan being left as it is.

## Proposed commit messages

- The plan: `chore(aps): +UiCleanup v1.2`
- Block 4: `feat(ui): Toasts stack, an error stays, and a message's time fits
  its text`
- Block 5: `feat(ui): The page's own result lines are the shared one`
- Block 6: `feat(ui): An error in a dialog or form can be closed`
- Block 7: `refactor(ui): States and hints are the shared result line`
- Block 8: `refactor(ui): Cards, groups and captions have one level each`
- Block 9: `feat(ui): Every icon-only button shows its name in a tooltip`
- Block 10: `feat(ui): Toasts stand as a ladder of previews over a pile`
- Block 11: `feat(ui): The toast pile opens, a swipe closes a card, and Clear all
  asks first`
- Block 12: `feat(ui): The Second factor header says whether it is active or
  required`
- Block 13: `feat(ui): A help box in the messages' bar explains them`

Blocks 1 to 3 were committed as v1.0 proposed.
Each pull request's title is `merge(UiCleanup/Block-<n>):` and the headline of
its block's commit, at most 101 characters in all.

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
