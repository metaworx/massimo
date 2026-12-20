# NOTE UiCleanup v1.2: block 8 deviations

What Block 8 does that the plan does not say, or says otherwise,
what it leaves to the owner,
what it found and leaves open,
and what could not be tried.

## Where the work went differently

- **The House tile is a card (`h3`), and Rooms has a title of its own for the screen reader.**
  The plan contradicts itself: its table of the headers today puts the house among the page titles (`h2`),
  and its list of cards and tiles puts the house, the room tiles and Devices without a room among the cards.
  A page whose first title below the product's `h1` is an `h3` skips a level, and the House tile is not always there
  (`rooms.js` hides it for a Cube without a thermostat).
  Built so: the House tile, the room tiles and Devices without a room are `h3`, looking as the `h2` they were,
  and Rooms has `h2#rooms-title`, the class `visually-hidden`, the text of the Rooms button's name (`nav.roomsTitle`, no new text),
  shown and hidden with the page (it is in the tiles view's `shows`, `chrome/pages.ts`).
  It stands before the home notice (`#home-notice`, the reason a page is empty), so that a screen reader that jumps to the Rooms heading passes no reason.
  The owner decides this one; see "Waiting for the owner".
- **The focus a line in no card gives back skips every visually hidden title.**
  `shared/result.tsx` took the page's first `h1`, `h2` or `h3` drawn, which on Rooms would be the hidden one;
  it takes the first that is not of the class `visually-hidden`, and so does the lookup of a card's own title.
  The test of that fallback (`test_a_line_in_no_card_gives_the_focus_to_its_control_else_to_the_first_heading`) says the same in its selector.
- **The app's Servers `h2` stays an `h2`, "Run the server on this phone" is an `h3`.**
  `servers-h` is the app's page's own title, only for a screen reader, in the place of the page links; the phone card is a card.
  The plan's "the app's server tile" is the phone card: the app has no other tile with a head, and a server's row is no heading.
- **"On this network" (the Add page's title) stays an `h3` with its own look, 0.95 rem and weight 600.**
  The plan has the remaining plain titles take `Caption`, and the brief listed this one among them.
  The Add page is a card without a head, so this is its only title, below the page's `h2`: as a caption (`h4`) it would skip the card level.
  So "one look for a level" has an exception no test sees: the test compares the looks of groups and captions, not of cards,
  and the cards have two sizes anyway (below).
  The two titles of a server's Info in the app (Server and Certificate) are captions; the fold of the app link in the same panel stays what it is.
- **The repair box's title is a muted `GroupTitle`, with the box's Close in its `end` slot.**
  It was a bold title in a head of its own (`.repair-head`, `.repair-title`), now gone from the style sheet;
  the box has its own border, so its first title has no line above it (`.repair-box > .group-title`).
  The names of the entries are captions, `h5` (class `repair-name` kept for the tests): the one place where a caption stands under a group.
- **Integrations' "Waiting for approval" and "Seen on the LAN" are groups, the users inside a panel are captions (`h4`, not `h5`).**
  The panels do not stand under "Waiting" (the requests come first, the registered integrations after),
  so a panel's users are under the card's own title.
- **The help of the messages has six captions, not six plain `h4`s.**
  The box keeps its own `h3` title and is a dialog, walked as an outline of its own; its sections take the caption's look,
  0.9 rem and weight 600 where they were 0.95 rem.
- **The cards keep their two sizes.**
  A section card's title is 1.08 rem and a tile's 1.1 rem; the plan keeps the cards' titles of today and says the tiles look as today, so none was changed.
- **A tile's `h3` has a rule of its own** (`.tile-head:not(.section-head) h3`, and `h3.house-title`, `.room-name-btn:hover h3`),
  which gives it what `.tile-head h2` gave the `h2` before, so that the card heads (`.section-head h3`) keep theirs.
- **Margins stay with the context, the look with the class.**
  `.caption` is size, weight and no line; the places the old plain titles had (the room configuration, the choices, the day copy, Integrations, the help)
  keep their margins in rules by context. The plain scripts write the same `h4.caption`.

## What the review found, and what was done

A read-only review of the pushed work found one defect and two small things.
Commit "fix(ui): Cube settings' repairs follow a card title, and Rooms' title comes before its notice" fixes them.

- **Cube settings skipped from `h2` to `h4` while the Cube's repairs were open.**
  The page draws the Cube's panel in no card, straight under the page's `h2`, and nothing in the panel is a heading,
  so the repair box's group title (an `h4`, an `h3` before this block) followed the `h2`.
  The walk of the first commit opened a room's repairs only, never the Cube's.
  Now the panel has a card's title for the screen reader alone: `h3.cube-page-name`, `visually-hidden`, the Cube's name as the panel names it
  (the name, else the serial), drawn right before the panel and only where the page shows a Cube
  (not in System settings' list, whose panel is in the Cubes card, and not where no Cube is chosen).
  The outline is then the product's `h1`, "Cube settings" `h2`, the Cube `h3`, Repairs `h4`, the entries `h5`.
  The walk now opens the Cube's repairs on Cube settings and under Cubes, and walks Rooms and Cube settings without a Cube, and the sign-in card;
  a test says the title is one, an `h3`, before the panel, the Cube's name, and none elsewhere.
  Every other place where a group or a caption can stand under an `h2` with no card was looked for in the sources
  (every `GroupTitle`, `Caption` and plain heading of `src/`, the partials and the plain scripts); the Cube's panel was the only one.
- **A group's line:** `docs/ui.md` said a group's first title in a box has no line above it; that holds only for Notifications' first group,
  the repair box's title and a column's group row. The docs say so, and `tools/ui-test/README.md` says `h4.group-title`.
- **Rooms' `h2` was after the home notice** in reading order: moved before it (above).

## Waiting for the owner

**The House tile: a card (`h3`) with a hidden Rooms `h2`, or the page's `h2` itself.**
Recommended: as built, a card with the hidden Rooms `h2`.
The tile is a card by what it is (a head, a body, a mode switch), the plan's own list of cards names it,
and the page has its `h2` in every state, also where the House tile is not shown.
The alternative is the plan's table taken literally: the House tile stays an `h2`.
Then Rooms has no `h2` where the House tile is hidden, and its room tiles (`h3`) skip from the `h1` to an `h3` there.
If the owner wants it, what changes: `House.tsx` and the style rules go back to `h2`, the hidden `h2#rooms-title` and its place in the tiles view's `shows` go
(the filter in `shared/result.tsx` stays, for the Cube settings' title), and `test_headings.py` loses the state without the House tile
(or accepts the skip there) together with the selectors of `HEADINGS` and `test_room_updates.py` that name `h3.house-title`.
The text and the look do not change either way.

## Found and left open

- **A heading inside a button.**
  The room tiles' title is an `h3` inside the `button.room-name-btn` (it was an `h2` there before).
  By ARIA a button's children are presentational, so a screen reader may not list that title as a heading at all;
  whether TalkBack and NVDA do is not known. It predates this block; the walk counts it, as the browser's accessibility tree is not read.
- **`checkVisibility` outside Chromium.**
  The walk takes a heading as shown by `checkVisibility` with `visibilityProperty` and `contentVisibilityAuto`;
  the suite is Chromium's alone, so how another engine counts a visually hidden title or a closed fold is not tried.
- A heading of a dialog is a page apart (its own outline), so the sign-in card's `h3` and the help's are not read against the page's:
  the rule "no level skipped" holds inside each outline.

## What could not be tried

- A real phone and the app's WebView; the instrumented Android tests are compiled, not run.
- Firefox and Safari.
- A real screen reader: the tests read the elements and the levels, and axe's `heading-order`, not a heading list or an announcement.
- German, French and Polish long titles at 390 px: the screenshots before and after are English only.
- The first-run setup card (the sign-in card with another title) and a Cube in error were not walked as states of their own;
  Rooms without a Cube, Cube settings without a Cube and the sign-in card were.
- The whole UI suite, which is CI's: the files that read the changed titles, panel and notice were run in the four cases.
