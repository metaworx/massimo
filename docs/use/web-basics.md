# Menus, messages and the header

What the pages of the web UI share: menus and tips,
questions before an action, the messages, the header, and the apps.

## Menus and tips

A menu, a tip and a room tile's list of temperatures float over the page,
under the button that opens them,
as wide as their content, up to the window less 16 px at each side
(AP Dropdowns v1.0, D11-A).
Where one does not fit below its button,
the page scrolls until it does,
at most until the button is at the top,
just under the header and a page's row under it;
only then does it scroll in itself, the page not taking the scroll over.
One that grows while it is open, so that it would end below the window,
scrolls the page on in the same way.
One under a button in the header or in a page's row, which stay at the top,
leaves the page where it is.
None opens above its button
(the tooltip below is no box of this stack),
but in a dialog that lies over the page, whose edge would cut it off:
there a box floats past that edge,
and moves up where the window is too low to hold it under its button.
One is open at a time,
but the one another is opened from inside, and one waiting for what it has sent,
stay open.
A tap or a click outside it, Escape, a change of page and a sign-out close it,
Escape giving the focus back to its button;
where a dialog lies over it, Escape and a click in the dialog are the dialog's.

The tooltip of an icon-only button is none of these
(AP UiCleanup, Block 9; D83-B, D114-A;
`Tooltip`, mounted by `mountTooltip` of `shared/tooltip.tsx` in each page's entry point):
one box that shows the `data-tip` of a button or a summary that shows an icon
or a character and no word, a ☰ and a ⋯ among them:
its title where it has one, else its name.
It shows 0.4 s after a real move of the mouse onto the button
(a page that scrolls under a still mouse moves nothing),
at once on the keyboard's focus (`:focus-visible`),
and on a touch screen after a hold of 0.5 s,
whose release is no press of the button.
A tip that the mouse showed can be hovered:
it stays while the mouse is on the button, on the tip
or in the gap between them,
and a press on the tip presses nothing and takes the tip away,
so that a second press reaches what it covered.
It goes with the mouse leaving the button and the tip, the focus leaving it, Escape,
a press elsewhere, Enter or Space, a scroll that moves the button, a resize
and the button being hidden or in a fold that closes;
none of these is taken from the page:
Escape still closes a menu, and the tooltip neither closes a menu
nor counts for the app's Back.
The focus that a menu gives back to its button as Escape closes it
shows no tooltip: after an Escape none shows for a focus
until Escape is released, another key is pressed or a press comes.
A button that is hidden has none to show.
On a touch screen a finger down on such a button keeps the browser's own
long-press menu away (Android 12 and later send it at about 0.4 s,
before the hold of 0.5 s, and it would cancel the touch),
and the style sheet starts no callout or selection there.
It lies above its button, centred on it, 16 px inside the window's sides at most,
and under the button where it would start less than 16 px from the window's top
(the header's buttons);
for a button in a modal dialog it lies in that dialog, as the bubble does.
Such a button has no `title`, which the browser would show as a second tooltip
and not on a phone, but `data-tip`, and `aria-description` where its text
says more than its name, so that a screen reader keeps what the title told it
(`tipAttrs` of `shared/icon.tsx`;
`iconButton` and `button`'s `icon` option of `components.js`).
A button with a word keeps its `title`.

## Questions before an action

An action that cannot easily be taken back asks first (AP Dropdowns v1.0, D3-C).
The question floats under the button that asked, as a menu's list does
(above), and the button stays where it is, as does everything around it.
One asked from a menu floats under the menu's button.
It lines up with its button's right edge,
and moves right just far enough where the window lacks the room to its left,
as do the **Change** forms of an API key and of a linked sign-in account.
It says what the action does and offers **Cancel**
and the answer that goes on, named after the action,
which has the focus as the question comes, so that Enter goes on
(AP Dropdowns v1.2, D15-C).
A question that comes only once the server has answered,
as Software update's does,
leaves the focus where you have gone meanwhile,
so that what you type there answers nothing.
An Enter held down answers nothing:
it takes a press of its own, also at the second of two questions in a row.
Nor does the second click of a double click.
Escape, a tap or a click outside it and a change of page are Cancel.
While that answer is being sent, the question stays, both answers off,
and so are the other buttons of its form; only a sign-out closes it then.
Where it does not fit the window, its text scrolls and the answers stay in view.
Two questions differ: the one about a shorter time under Maintenance's Limits
floats under its list, which keeps the focus, and the one about a password that
could not be checked has a third answer, **Try again**, which has the focus.

A question shows what it is, **Cancel** white on each:

| Kind | Mark | The answer that goes on | Asked where |
|---|---|---|---|
| normal | none | the accent colour | nothing is lost: setting a Cube's clocks, moving a device to another room, a repair that only resets or adds, a replacement of a device whose life has ended already |
| warning | amber triangle | amber | the action removes, ends, restarts or overwrites something, or goes against advice: every other question, a Cube restore's commands among them |
| error | red cross | the accent colour | a failure; nothing asks one yet |

The amber and the red are the colour scheme's warning and error colours.

The mark is hidden from a screen reader, which is told the kind in words
(AP Dropdowns v1.2, Block 4):
the name it reads as the question opens starts with the word of the kind,
**Warning:** or **Error:** in the page's language, and then the question's text.
The word is said once and first, and is not drawn;
a normal question has none, and its name is its text.
What a question shows under its text is not touched by it.

## Toasts

A message at the page's foot says what became of something the user did,
or what the server tells
(`showToast` of `components.js`, over `shared/toast.ts`; AP UiCleanup, D85-A).
It has a kind, which colours its left edge:

| Kind | Edge | What it is for |
|---|---|---|
| error | red | something failed |
| question | the accent | it offers a button |
| warning | amber | something needs a look |
| success | green | something was done |
| info | grey | something to know |

An error and a question stay until they are closed,
and a screen reader is told of them at once;
the others go once they are read, and it is told politely.
A card is told once, as it first comes into sight:
a card that waits to arrive or lies hidden in the pile
is hidden from a screen reader (`aria-hidden` on its cell),
and one that comes forward again has no live role, so that it is not told again;
a message put under its key again is told anew.
The reading time is that of the title, the text and the links' labels,
at 8, 12 or 18 characters a second as **Reading speed** under My settings says
(12 on the apps' connect page, which has no settings),
at least 2 s and at most 15 s (`autoMs`, `shared/time.ts`);
the line that says how an action went takes the same
([Signs, texts and buttons](../ui-internals.md#signs-texts-and-buttons)).
With **Messages stay until closed** no message has a time.
A caller may give one: `timeout` 0 stays, -1 is the reading time,
even for an error or a question, any other number the milliseconds.

### The column

Messages show as a few previews over a pile (AP UiCleanup, Block 10;
the open pile, its gestures and Clear all are Block 11's, "The open pile").
Every arrival is a preview, shown in full above the pile, the newest on top,
8 px apart; the pile holds the others, as a queue, and its front card stands
at the foot with a bar under it once two cards lie in the pile.
Behind the front card up to two frames stand for the hidden cards,
each stepped 6 px up and to the right, with the colour of its card's kind
at its left edge; the front card stands 6 px to the left of the margin for
every hidden card, and keeps its side while the user is on it.
Above the topmost preview stands **Hide previews**,
which puts them into the pile.
A lone card is the pile's front card, with no bar while the pile is closed.

`#toasts` is 16 px from the window's foot and side, outside `#page-root`
(the password box makes that inert), above the password box's layer;
while a dialog of the browser's top layer is open (Restore a backup, the
second factor box, the apps' connect boxes, `FormsDialog`) the column stands
in the topmost one, and goes back when it closes (`toastover.ts`).
While a question box is open it steps aside and drops nothing, and no time
runs.
The web page's "back to top" button stands above the column while it holds
messages (`--toasts-h` on the document element).

**The times.** A success, warning or info message whose reading time is 10 s
or less is short: it counts its full time as the lowest preview and is gone.
Any other, an error and a question too, is bound for the pile: it runs its own
5 s from its arrival and then falls into the pile, each counting its own
5 s. Of the previews that will be gone only the lowest counts down, and the
front card's time stands while the lowest preview counts, so that two cards
never run out at once; only where the pile is one card and the lowest preview
is short does the preview wait and the front card count. A card that becomes
the pile's first restarts at its full time: a success or a warning its reading
time, an error or a question its turn of 15 s, after which it goes to the back
of the pile where others lie behind it. A hidden card and a card waiting to
arrive count nothing, and **no time runs while a card moves**, while the page's
window is hidden, while the column steps aside or **while the help is open**
(UiCleanup.D90-A, `setHelp` of `toaststore.ts`: every time stands,
none runs on in the background; `plan` is the one place that says which time
runs). A line along each card's foot shows the time it has left:
solid where the card is gone at its end, dashed where it moves on (into the pile
or to the back), blue while it runs and gray while it stands,
none for the preview that waits for the counting front card;
with less motion asked for it goes in quarters, followed live.

**Holding.** The mouse resting on a card (at most 30 s since it last moved),
the keyboard's focus in it, a finger or a pen pressing it and a text selected in
it stop that card's time alone; the mouse on **Hide previews** holds the ladder.
A preview that is held holds every newer one and the front card,
and arrivals wait without room (state `waiting`), where they would fit too,
until it is let go;
a held card keeps its size and its place
(a held front card takes the bar's room, or gives it back, once it is let go),
and a mouse that moves through a gap keeps what it held for 0.25 s.
A card that moves by itself (the page, not the user) is guarded for 1 s,
and so is a card that has just arrived:
its **×**, answers and links are dimmed and do nothing; a card that stays
and comes into the place of a card the user just cleared is shielded for 0.5 s,
and **Hide previews** is off for 0.5 s after it moved, 1 s where the page moved
it. The user's own action never guards what it moves.

**The limit** (My settings, **Shown in full**: 25, 40 or 60 % of the window's
height, 40 by default; 40 on the connect page) covers the whole column: the
lowest preview is pushed into the pile while the column is taller, a held card
is not pushed out, and where the front card and one preview alone are too
tall their texts shrink, the longer first down to the other's length, then both
alike, none below a line and a half; a shrunk text scrolls inside its card and
fades at its foot.

**The ladder.** When a preview leaves (closed, its time out, or into the pile)
the cards above it fall once it has gone a third of its way
(`FRACTIONS.LADDER_FALL_FRACTION`, a test may set it): the wait is derived from
the durations and curves of `toastconst.ts`, which the style sheet reads as
custom properties on `#toasts` too, so that style and store cannot drift.
With less motion asked for there is no wait and no slide.

A card has no long-press menu where it is touched or pressed by a pen:
`contextmenu` from a touch or pen pointer is prevented, never from a mouse or
the keyboard and never on a link, and `-webkit-touch-callout: none` stands on
the card.

### The open pile

The pile opens (AP UiCleanup, D95-A,
Block 11) as every card in one column in the pile's order, not the time order:
the front card at the foot, the cards behind it in their queue,
then the previews, the oldest first, so the newest stands on top;
every card shows all its text and has no time line, nothing is guarded,
no time runs, and the page behind is dimmed.
The bar stays at the foot, 8 px under the lowest card; every gap is 8 px.
It is a **mode of the column**, not a second one:
`#toasts` gets the class `open`,
the cells are the same elements (a card keeps its focus,
its selection and its pointer's hold), each in the flow of `.toast-view`,
a column that scrolls from its foot (`column-reverse`) by the browser,
so that the scroll stays in the column, the page behind never scrolls,
and a message that comes stands at the top and moves none in view;
`#toasts.still` keeps anything from sliding while the mode changes.
At the column's ends it bounces.
Where cards lie beyond its foot it fades there (12 px).

**Opening.**
A tap or a click on a card,
a gap between cards (it flashes the two on its sides,
the nearer keeping its place), a frame, the bar or the layer behind opens it,
a lone card's too;
the card tapped keeps the height it had on the screen as far as it then shows in
full (a card higher than the window shows its top), has the focus,
and flashes about a second (`FLASH_MS`;
a steady outline where less motion is asked for).
In the open pile a tap anywhere closes it,
and so do Escape and the toggle in the bar, which is a button:
**Open all messages** (the basket with its chevron turned up) or **Close the
pile**.
Nothing opens or closes it where the press was a hold (`PRESS_MS`), a drag,
a swipe, a text selection, the second click of a double click,
within a third of a second of the user closing a card with its ×,
or on a button, a link or a field (the bar's buttons do only their own job).

**The keyboard**
(UiCleanup.D105-C, UiCleanup.D104-A).
**Hide previews** comes first in the page's order, then the front card's bar,
so its buttons (send to the back,
the toggle) and **Hide previews** can be reached and pressed without reaching a
card.
A card's own control (its ×, a copy icon,
its buttons and links) that Tab or Shift+Tab reaches opens the pile,
a lone card's too; the focus stays on it and the card keeps its place;
a focus a click or the page gives opens nothing.
Tab past the open pile's last stop, or Shift+Tab before its first,
leaves it and closes it;
Escape closes it and puts the focus back where it was before it entered the
column.
In the open pile Up and Down go by one card, Page Up and Page Down by one page,
Home and End to the ends, the focus with them; closed,
these keys keep their usual meaning,
and in a box opened from the bar they are the box's.
The Tab order is the cells' order in the page: while the pile is closed the
order of arrival (the cards that lie hidden are not reached),
in the open pile the order of the screen from its foot up (the front card with
its bar first, then the cards behind it in their queue, then the previews),
which a card sent to the back or one that moved on has left behind the
order of arrival;
Tab goes up the pile, Shift+Tab down.
The cells take that order as the pile opens and the order of arrival again as it
closes.
Preact moves a cell with `moveBefore` where the browser has it, which keeps the
focus; a browser without it (an older Chromium, any other that has not got it
yet) moves it by `insertBefore`, and a node that is moved lets go of the focus
there, with a `focusout` that has no related target.
The column then says that it is being drawn (`holdFocus`, `drawing`), so that
this is no Tab that leaves the pile, and gives the focus back to the control
that held it.
The closed column can be entered at the cards that show only, so Shift+Tab into
a pile with no previews enters at its front card, and the cards above it are
reached by Tab and the keys.
Where the control that holds the focus goes or is hidden meanwhile (the toggle
of a lone card's pile, which the bar leaves as the pile closes, and Clear all's
button, when the clear closes the pile with the last messages), the focus goes
to the element outside that had it before it entered the column, where that is
in the page still, else it is let go of, on the page (`body`), and never stays
on what is gone (`holdFocus`).
**Hide previews**, pressed by the keyboard, goes with the previews it hid, and
the focus goes on to the front card's bar (send to the back, else the toggle)
before it would go back to where it was.
While a question box is open the column steps aside, hidden, with the pile open
as it was and nothing dropped; the pile's keys and its wheel stand off, so that
they are the box's and the page's, and it has them again when the question has
gone.
The wheel's listener, which may cancel a scroll, is on the window only while
the pile is open.

**Scroll arrows.**
While cards lie beyond the column's top or its foot an arrow in the look of the
"back to top" button stands at that end (**Scroll up**, **Scroll down**);
a press scrolls one page with one card of overlap (to the end where less is
left).
A tap where an arrow has just gone does nothing for a second (`GONE_MS`),
as it would hit the card under it.

**Swipe**
(UiCleanup.D81-A).
A finger or a pen (a mouse drag selects text) drags a card to the right:
the card's box follows, the bar and the frames stay,
and past a third of its width (`FRACTIONS.SWIPE_COMMIT_FRACTION`) it closes,
else it springs back;
`touch-action: pan-y pinch-zoom` keeps the page's vertical scroll,
and no other direction does anything.
A hold of half a second is a selection, not a swipe.

**Clear all**
(UiCleanup.D86-A).
While the pile is open the bar's second button,
the basket with a cross (`icon-basket-clear`), opens a `Float` box above it,
right-aligned, **Clear messages?**, with a checkbox for each kind present,
in the order of the kinds, each with its sign and count ("2 errors").
Every kind is checked but questions, unless only questions are there;
the box's button says **Clear N messages** and is off with none checked;
**Cancel**,
Escape and a press outside close the box and leave the pile as it is,
the focus back on the button that opened it.
The pile stays open after a clear and closes with the last card.
The box is no `confirm-box`: the column does not step aside for it.
The column is a live region, so the box says `aria-live="off"` (`quiet`),
as the help's does, and the focus (on Cancel) gives a screen reader the box.
A finger dragged on the box's foot or on a scroll arrow (`touch-action: none`)
scrolls nothing behind it, and on the box's rows or its title it pans the box's
body where that has more than it shows (a low window), the page behind
never moving with it, at the body's ends neither (the body is a scroller with
`overscroll-behavior: contain`; panning is turned back on below a scroller, so
`touch-action: none` on the box as a whole would not hold there).
The wheel turned over the box's parts scrolls neither the column nor the page.
`Float` and `Floating` take `above` for it (also in a modal dialog, `inWindow`),
and `Choices` rows in the check look carry a sign (`ChoiceMore.sign`).

**The help**
(UiCleanup.D94-A, UiCleanup.D90-A).
The bar's first button, at its left end, is the **?**
(`HelpButton` of `help.tsx` with a `box`, named after "the messages",
its tooltip **About these messages**).
It opens a `Float` box (`HelpBox` of `toasthelp.tsx`, `role="dialog"`,
named by its title) above it, `above` and left-aligned:
its left edge is in line with the button's and its right edge is the column's.
It is no taller than the room above the bar,
and where that room is under 240 px (`HELP_ROOM`)
it takes the whole window, 16 px inside it at the top and the foot,
over the button (`Floating.whole`, `Float`'s `whole`).
There the **?** is pushed into the box (the owner's decision, 2026-12-20):
`popup.ts` tells the part after every placing whether the box took the whole
window (`Floating.placed`, `Float`'s `placed`),
and the box then draws a **?** of its own, a `HelpButton` in the pressed look
(`active`, `aria-expanded="true"`, the same name, tooltip and `aria-controls`),
fixed in the window at the place of the bar's, to a px
(`seat` of `toasthelp.tsx`, which reads the bar's button each time the box
is placed, so that it follows the bar's moves and the window's resizes),
in the box's foot, after its body in the Tab order.
The bar's own **?** stays under the box, whose layer (z-index 800)
the front card's cell cannot rise above, and is `inert`
while the box has one of its own:
it is out of the Tab order and of the accessibility tree,
so that one **?** only is reached and told at any moment
(`inert` of `HelpFloat`; set at once by an effect on `helpCovers`,
so that the focus Escape gives back to the bar's **?** finds it ready).
The box has a gutter at its left, the button and a gap wide, in that case,
so that no text runs under the button.
A press on the box's **?** closes the box as the bar's does:
by Enter or Space the focus goes to the bar's **?** as Escape gives it,
by the mouse or a finger to none (`pushedIn`;
a click with no pointer, `detail` 0, is the keyboard's).
A focus that rested on the bar's **?** as the window was made short
goes to the box's, and back as it is made high.
With room above the bar the box draws none.
Its text scrolls inside, its body in the Tab order (`scrolls`)
and the first to take the focus as it opens,
so that the arrows and Page Up and Down scroll it;
the wheel and a finger scroll nothing behind it.
The box is the column's own, drawn beside it as Clear all's box is,
and is no card and no result line:
no test that counts cards finds a sample of it.
Nothing of it is drawn while it is closed.
The column is a live region, so the box says `aria-live="off"` (`quiet`),
as Clear all's does, and the focus gives a screen reader the text.
The box follows the bar through every place it takes
(a resize, the front card stepping in),
shuts as the bar goes
(the last messages gone, the pile closed with nothing in it),
and shuts by the **?** again, by Escape, by a press outside
and by the focus leaving it (Tab or Shift+Tab: the box is no modal,
and no time runs while it is open, so it must not stay behind the focus;
`Float`'s `leave`);
a Tab without Shift on the box's last control closes it as well,
where that Tab goes on to the browser's own controls and no focus event
reaches the page (`popup.ts`).
Escape gives the focus back to the **?** (`popup.ts`), and so does Back
in the app (`MassimoParts.closeTop()`, which closes the box as Escape does:
the focus goes to the **?** where it was in the box);
a press by the mouse or a finger gives it to none,
as the **?** is in the front card's cell and a focus there holds that card's
time for as long as the pointer moves,
and the focus that left by Tab is not taken back.
As the bar goes with the focus in the box,
the focus returns to the element outside the column that had it before,
else it falls to the page
(`holdFocus` of `toastinput.ts`: the box is in the column, as the other
controls that go with the bar are).
A press that takes the box back is no tap on the column:
it never opens the pile.
The text is in six sections,
most with samples drawn as elements
(`aria-hidden`, classes of their own, `toast-help-*`).
A list with samples is a grid, its first column as wide as its widest sample
and 44 px at least: the label of the **Show** sample is wider than 44 px in
every language, and would run into the text beside it in a column of 44 px.
The first is the kinds, each with its sign.
The next is how long messages stay,
of which two texts follow the setting **Messages stay until closed**.
Then what the user can do:
hold a message by the mouse, the keyboard, a finger held for
the half second of `PRESS_MS`, or a selection;
open the pile; close a message by its × or a swipe; answer a question;
read a button's name;
and the second of `GUARD_MS` that dims the buttons after a move.
Then the time line (solid, dashed, gray),
with the line about less motion only while the system asks for less.
Then the pile: the bar and its counts,
the number of messages shown in full from **Shown in full**,
the front card waiting for the lowest message above it,
and the turn of `ROUND_MS`.
Last each button of the bar with its own symbol.
The numbers come from the constants and the settings,
so that a change of one changes the text.

**`cancel()` of a message in the open pile** (what showed it took it back)
leaves its card, marked **Resolved**, its buttons off (its × is not: it closes
the card), until it is closed; the handle's `done` resolves at once, and the card
goes when the pile closes.
A message shown again under the same key meanwhile is live again: the mark
goes, its buttons are on, and the pile's close leaves it; its handle's `done`
is a new, pending one (the first was settled by the take-back).

| Part | What it is |
|---|---|
| `PileFront({ behind, card, bar })` | The wrapper of a card (`pilefront.tsx`): the card and its bar as two adjacent boxes of one width and left edge, 4 px apart; `behind` is at most two kind names, a frame with that kind's left mark for each (drawn by `PileFrames`, `pileframes.tsx`); the layer behind the card and the frames, which lets no click through; every cell of the column is one, only the front card's has frames and a bar |
| `ToastBar` (`toastbar.tsx`) | The bar: 42 px high with a mouse (36 px buttons), 50 px with touch (44 px), a 4 px gray left edge; the help **?** at its left end; one count per kind with its sign, said in words to a screen reader, closer together and then each number under its sign where the width is short; "send the front message to the back" (`icon-basket-one`, off while nothing lies behind or the front card has just moved) while closed, "Clear all" (`icon-basket-clear`) while open, and at its right end the toggle (`icon-basket-open` to open, `icon-basket-pile` to close) |
| `toastgesture.ts` | The taps, the keys and the swipe of the column: `mountGestures` (once, on `#toasts`), `swipeable` (each card) |
| `toastscroll.ts` | The open column's scroll: the arrows, a page's move, the card that keeps its place as the pile opens, the bounce at its ends |
| `ClearBox` (`toastclear.tsx`) | The box of Clear all: a `Float` above its button, `quiet`, with a `Choices` in the check look |
| `HelpBox` (`toasthelp.tsx`) | The box of the **?** in the bar: a `Float` above its button, left-aligned, `whole` under 240 px of room, `scrolls`, `quiet`, `leave`; where it takes the whole window, a **?** of its own in the pressed look in its foot, fixed where the bar's is (`placed`, `seat`), the bar's `inert` meanwhile; its sections, samples and numbers |
| `ToastSign` (`toastsign.tsx`) | The sign of a kind, drawn as elements: octagon, circle, triangle, tick, rounded square |
| `layout` (`toastlayout.ts`) | Where each card stands, one function with the direction as its parameter (only the foot is built) |
| `toastinput.ts` | What the mouse, the focus and the fingers are doing |

The icons of the bar are Tab Stash's basket (MPL 2.0,
`third_party/tab-stash-icons/`): `icon-basket-one`, `icon-basket-pile` and
`icon-basket-clear` of the sprite in `index.html` and `connect.html`,
`icon-basket-open` (`icon-basket-pile` with its chevron turned over), and the
chevron twice, `icon-previews-hide`, of "Hide previews".

Messages stack in the order they come; a card has when it came,
its title where it has one, the text,
a copy icon for the whole and one for each code,
and its **×** at the bottom right, beside the text;
a card with buttons or links has them in a row of their own below the text,
left of the **×**, wrapping where they do not fit.
**×** closes it;
the focus it held goes back to where it was,
or from the keyboard to the card below it, else above.
A button does its own thing and takes the message away;
a link opens in a tab of its own and leaves it.
A caller gives at most two buttons (a convention, not checked),
and a message with a button is a question whatever kind it names.
A message put under a key already shown takes that one's place,
its time whole again.

A translated text may carry four tags, `<b>`, `<i>`, `<code>` and `<br>`,
without attributes.
`tTags(key, params)` of `i18n.js` reads them before the names are filled in,
so that a name that looks like a tag shows as written;
a plain string is never read for tags, and anything else shows as written.
Tags count nothing in the reading time and are not copied,
and a `<br>` copies as a new line.

`showToast` returns the message's handle: its `id` and `key`,
`state` (`waiting`, `preview`, `pileHidden`, `pileVisible` or `gone`),
`startTime` and `elapsed`, `cancel()`,
which takes it away (in the open pile it leaves the card marked "Resolved" until
the pile closes), `done`, which resolves with why it went (closed, timed out,
answered, cancelled or cleared), and `replace()`, declared and not built:
it throws.
`clearToasts()`, at a sign-out, takes away every message.
A question box takes none away: the column steps aside for it and drops
nothing, on the app's connect page as on the server's (UiCleanup.D107-A).

## Header

The header's row has Massimo's logo at the left,
the M as tall as the page buttons; at the right, the pile,
a pill that starts with the server's sign and shows every Cube's problems;
the Cube choice,
the cube in the colour of the server's link to it and the chosen Cube's name;
then the house, **Home**, and **☰**, the menu of every other page,
the Cube choice as near to them as they are to each other.
They all end on one line, the logo's baseline and the buttons' lower edge.
Where the row is short, it folds step by step, as far as it must:
first the logo becomes its M, the M with the clock in its V;
then the Cube choice becomes a button with the cube alone,
whose tooltip names the chosen Cube and which opens the same list;
then the pile goes to a row of its own under them, at the left.
The M stays at every width.
The row is measured as if ↑ were there,
so that scrolling never changes how it folds.
What sticks out of the row while it is measured is cut off,
so that the page never becomes wider than the screen for that moment.

The logo lies over the word "Massimo", which a screen reader reads:
the word shows until the drawing has come (`ui/brand/brand.svg`,
made by `make ui-brand`, `tools/brand/README.md`),
and stays where it never does.
The drawing has no margin: its bottom edge is the letters' baseline,
which the pile and the buttons end on.
Its colours follow the light or dark mode chosen, its letters the page's text.
The sign-in card, with the form that creates the first owner in it,
and the apps' connect page show the logo too, the card's larger,
above its title.

The header stays at the top while the page scrolls.
Scrolled, it keeps its rows as they are, the logo too,
and the lines under them go until the page is back at its top,
expert mode's line of the Cube's radio budget apart.
The compacted header has **↑**, back to the top, first of the page buttons:
↑ ⌂ ☰.

- **Cube**:
  a menu that chooses the Cube when the server has several,
  or an apartment, for who may see one
  ([Apartments and guests](web-apartments.md)).
  Closed it shows the cube in the colour of how the server stands with the Cube,
  then the chosen Cube's name (its serial where it has none):
  green while connected,
  amber while its lost connection is held open or it reboots,
  red while it holds the server's old connection, another client has it,
  or it is gone; its tooltip adds the serial, the address and the link in words,
  and the pile shows the link's sign with its mark where it is not connected (see
  [Signs, texts and buttons](../ui-internals.md#signs-texts-and-buttons)).
  A user who is limited to apartments sees no Cube in the choice
  ([Apartments and guests](web-apartments.md)).
  Open, the Cubes are in the order of their cards (see [Rooms](web-rooms.md#rooms)),
  each with the cube, its name, its sign after it, always,
  then an icon for each kind of problem it has (the radio, a battery,
  a window open too long, a device's link and,
  for one who may change the settings, the cog,
  and the disk while the Cube's settings or the settings of one of its rooms'
  virtual wall thermostats are unsaved or a save of them failed),
  each in its worst colour, and under it its serial and address,
  the list as wide as they need; the arrow keys move between them.
  Closed, it opens at Alt+ArrowDown, Alt+ArrowUp and F4 too,
  as a browser's list, and at ArrowDown, as every menu,
  the focus on the chosen Cube,
  and the page does not scroll (AP ServerLimits, D16-A);
  open, it keeps a menu's keys:
  ArrowDown and ArrowUp move between its entries that can be chosen,
  the Cubes, the Cubes found, the search and, in the app, Select server,
  Alt+ArrowUp as ArrowUp, and Escape closes it, but F4 and Alt+ArrowUp do not.
  Wherever a Cube is named with its sign, the cube is before its name,
  in the text's colour, and the sign after it;
  a blue cube is the sign of the Cubes found and not served.
  Open, it stays open when data comes in, the focus where it was,
  and shows what came: a Cube's new name, a problem, a Cube found.
  In the app the list ends with **Select server**, which shows the app's
  servers (docs/app.md).
  The search's entry, **Search for new Cubes…**,
  asks the server to look for Cubes on the LAN (about two seconds;
  the server also looks every 30 minutes by itself),
  and reads **Searching…** meanwhile.
  What it found shows in a message at the page's foot ("Toasts"):
  the number of Cubes found and not set up,
  with **Show**, for a role that may add Cubes,
  which opens them in System settings and stays until closed;
  or that none was found;
  a failed search as an error, with the server's reason.
  Where the search went well and only the list cannot be read after it,
  the message says what was found all the same,
  then why the list cannot be loaded,
  with **Show** only where the list as it stood holds one of the Cubes found.
  Cubes it finds but does not serve are listed in the choice under "Found,
  not configured",
  as long as they answer: one that a search or the server's own look no
  longer hears leaves the list at the page's next poll.
  For a role that may add Cubes, a found Cube in the choice
  opens System settings with **Cubes** in view and its found list open,
  which lists them with **Add** and the lines for the server's settings file;
  for others the choice's entries cannot be chosen.
  A Cube the server finds by itself appears without reloading the page,
  and in the log.
- **The pile**, before the Cube choice:
  a pill that starts with the server's sign (below),
  then a green check where nothing is wrong on any Cube; where something is,
  an icon per kind (a Cube's link, the radio, a battery, a window open too long,
  the settings),
  and, first, your own second factor where you need one and have none, or the
  session has yet to give it: two keys, or the icon chosen under Appearance,
  in amber, one part of it blinking.
  The pill opens a list, whatever is wrong or not.
  Its first item is **Refresh now**,
  which asks the server for the current state now,
  turns while it asks and leaves the list open; under it, a row each,
  a label and its time, the times right-aligned: **Server replied**,
  how long ago the server last answered the page
  (when a Cube was last read is in its card's ⋯, below),
  each "14 sec ago" in the page's language with its time of day as its tooltip,
  and **Current time** in the browser's time zone; they move on each second.
  While the server's sign offers something to do,
  that is the list's second item: **Software update** with the version,
  the reload for the server's new version,
  or, while the server cannot be reached,
  **Back to the server list** in the app and **Open at home address** in a browser.
  The second factor is listed first, under your name,
  as **Set up your second factor** or **Enter code**, which open its dialog
  (see
  [The second factor's warning
  and its dialog](web-log.md#the-second-factors-warning-and-its-dialog)).
  Then the list says that nothing is wrong,
  or it lists every Cube with a problem as a heading,
  the cube before its name and its sign after it, its link's badge,
  and under it its devices with a problem as "Room › Device" with their badges;
  for one who may change the settings, **Settings**:
  a Cube proxy that does not listen, a settings file that differs,
  a Cube that discovery finds at another address than its fixed one.
  What discovery found and the server does not serve has the pill's last icon,
  a cube in the accent's blue with their number in a corner badge,
  as information rather than a problem, and its list's last group,
  **Found on the network**: "not set up",
  for a role that may add Cubes with a link to System settings → Cubes,
  and under it each Cube and Massimo proxy with its address,
  for a proxy the Cube it serves, and the Massimo server serving it,
  its name a link to the address its announcement on the network gives.
  A window open briefly is not listed: it is a state, not a problem.
  Its list is as wide as its entries need, up to the page's width, and,
  as every menu of the page,
  has a border a little stronger than a card's and a shadow,
  in dark mode a faint light glow, and opens inside the window,
  no higher than the room below it, and scrolls in itself, not the page; open,
  it stays inside the window as its pill moves,
  when the pill grows with the problems that come or the row folds.
  An open list stays open when data comes in, and follows it:
  a problem that comes is listed, one that goes leaves the list,
  until nothing is left to list and the list says so,
  the green check in the pill.
- **The version** is ☰'s first row, short and small, after Massimo's icon,
  its copy icon at the row's end, a rule under it;
  its tooltip is the whole version, "(server version)",
  and a click on it or on its icon copies the whole version and closes ☰,
  the focus back on ☰'s button;
  "Copied" shows at the window's foot,
  since a bubble above the row would go with ☰ (AP MobileApp, Block 20, D115-D).
  While the sign-in's card is open there is no header:
  the version is at the card's foot and first in its ☰.
  The Cube's clock is in the Cube's facts, under System settings → **Cubes**:
  the Cube tells it when the server connects, to the minute,
  and the page moves it on from then;
  a clock that was off by 90 s or more says by how much ("3 min ahead").
- **⌂** shows the home page, **Cubes**, the header's one page button;
  where an apartment is shown, and for a user limited to apartments,
  it is titled **Apartments**.
- **☰** holds every other page, at every width,
  each for the roles that may open it and with the icon of its page: **Log**;
  **Cube settings**, the chosen Cube's, for a role with `cubes` or with `pair`,
  **System settings**, for a role with one of its capabilities, **Maintenance**,
  for those and a role with `backup`, `settings`, `update`,
  `restart` or `reboot`,
  and **System info**, for every role with `read`; **Personal settings**,
  its tooltip naming whose they are, by display name and login;
  a rule, then in the app **App settings** and **This server's settings**,
  which show the app's own page with its App settings,
  or that server's settings open (docs/app.md; AP MobileApp, D73-A):
  the server's page neither reads nor saves them,
  each shown where the app has its call,
  and **Select server**, back to the app's servers,
  none of the three with "…", since each only opens a page (D96-A),
  and a rule after them;
  and **Sign out** (Forget key for an API key or the token, which asks first,
  under ☰; none on an open server),
  or on a server without users where the owner can be created from here **Create
  the owner…**, which opens the sign-in card with its form (FirstOwner D9),
  in the accent and bold, as the personal page's button.
  In a browser, without the app's three, the two rules draw as one,
  and no rule stands at ☰'s end where nothing follows it (Block 20).
  In the app **Sign out** shows the app's list once the session is ended and forgotten,
  in place of that server's sign-in card;
  where the app does not take the page there, the card shows, as in a browser.
  It is highlighted while one of its pages is shown, as a page button is,
  that page's entry marked current.
  While the log holds an open alert,
  a warning or an error not yet settled (see [Log](web-log.md#log)),
  ☰ carries one badge at its bottom corner (AP FailedSignIns, D3-A):
  an amber triangle or a red cross, and straight after it the log's count;
  the sheet of its Log entry turns amber or red, both named with the count.
  The badge is on the card's colour with a border,
  so that it shows on the highlighted ☰ too.
  An unsaved or failed form behind one of ☰'s entries gives ☰ the sign as well,
  the worse of the two;
  with no count the badge is the sign alone, on a disc.
  It hangs below ☰'s lines, and a long count grows to the left,
  under the icon of the button beside ☰;
  a number above 99 reads "99+" there.
  Open, it stays open when data comes in and when who is in is read again,
  the focus where it was.
  Closed, it opens at ArrowDown and Alt+ArrowDown too,
  the focus on its first entry, and the page does not scroll;
  open, the arrow keys move between its entries, round at the ends,
  and Escape closes it, the focus back on ☰ (AP ServerLimits, D16-A).
  The version row's copy text and icon are not entries: Tab reaches them,
  the arrow keys do not.
- The settings pages, Cube settings, System settings,
  Maintenance and System info, each have a row kept under the header, and in it,
  in the title's place, a button for each of them the role may open,
  with its icon and its name, always in this order,
  so that each keeps its place; the page shown is filled,
  and a click on it opens nothing.
  Below 900 px the buttons show their icon alone but for the page shown,
  which is as wide on every page,
  so that the buttons after it keep their places too: the longest of the names,
  as far as the row leaves room beside the sections menu's place,
  kept on every page; a longer name ends in "…".
  A role that may open one of them alone sees its title there, and no button.
- The page shown is in the address, Rooms without one: `#log`,
  `#me` (Personal settings, or at a card `#profile`, `#prefs` and `#notify`;
  `#profile?key=<id>` marks a key, `#profile?password` opens Change password
  and `#profile?factor` sets a second factor up,
  see [My profile](web-account.md#my-profile)), `#cube` (Cube settings),
  `#system` (System settings),
  `#maintenance` (Maintenance) and `#info` (System info),
  so that a reload opens it again,
  the browser's back and forward move between the pages,
  and an address can be kept as a bookmark.
  The log's range, kind and device follow its page,
  as in `#log?range=today&kind=state&device=MEQ0000101` (see [Log](web-log.md#log)).
  A page the role may not open shows Rooms instead.
- Each page comes back at the place it was left,
  by its button and by back and forward alike;
  a page opened for the first time starts at its top.
- **The home page** shown from another page,
  by its button, by back and forward or by the address,
  and by the page itself,
  for a room's form left unsaved, opened by its item from another page,
  or in place of a page the role may no longer open,
  polls at once, the rooms with it, as **Refresh now** does,
  so that the header and the tiles show what the server holds now,
  also what no event of the stream tells,
  and the poll starts anew,
  its next run a whole interval later (AP ServerLimits, D17-A).
  The house chosen while Rooms is shown reads nothing:
  the tiles follow the stream while they are shown,
  and **Refresh now** is the read asked for.
  Nor does the page's start, which reads the rooms anyway,
  nor a page signed out or asking for a sign-in, whose sign-in reads them.
- **↑**, round and filled in the accent's blue at the bottom right,
  shows on every page once it is a screen down,
  and another ↑ in the compacted header, first of the page buttons;
  each takes the page back to its top,
  the focus on the page's sections menu where it has one.
- **The server's sign**, first in the pile's pill,
  its state named first in the pill's label:
  the plug in green while the server answers;
  a blue "i" while an update is out,
  for one who may install it or choose its channel,
  a holder of `update` or `settings` (the list's second item opens Software update);
  an amber triangle, blinking, once the server runs a new version
  (the list's second item reloads the page);
  the open plug, blinking, the pill filled red, after a poll without an answer:
  the page's other signs are greyed, their state not known,
  and the page tries again at every poll,
  as **Refresh now** does at once.
  In the app the list's second item is then **Back to the server list**,
  with the icon of ☰'s **Select server**,
  which calls `connect()` (docs/app.md);
  it stands for every way the server is out of reach,
  the app's refusal to sign the request among them.
  The connect page probes each server and searches the network as it loads,
  and takes there, or asks for, a saved server's new address on the LAN
  where its rules allow
  (AP AppPages v2.2, Block 30, D53-A).
  In a browser the list's second item is then **Open at home address**,
  the box's address at home (the first `https://` one of `lan` of
  `GET /api/v1/app-link` that is not the page's own,
  read at the page's start, at a sign-in and once the server is back,
  its host under the label),
  in a new tab without a hold on this one, which stays;
  none where the server names no address of another origin than the page's.
  Where the page signed in with a password, a code or a provider,
  the link carries the session's handover token and the user's name
  after the `#`, on the click alone
  (see
  [A session taken
  to the home address](web-start.md#a-session-taken-to-the-home-address));
  else the new origin asks for its own sign-in.
  After an update the page reloads by itself only when nothing is open:
  no setting being edited, no panel and none of the settings pages.
- In expert mode a line under the first shows the chosen Cube's name,
  how long ago it was read and the server replied, as under Refresh now,
  its duty cycle, free slots and radiograms pending,
  and the commands queued while there are any.
  The server's facts are in ☰ → **System info**,
  the Cube's in its panel under System settings → **Cubes**.
- With a certificate of the server's own, signed by the box's CA
  (`massimo server run -tls self-signed`) or by itself,
  the browser warned once, and a line under the header,
  and in the sign-in dialog, asks to compare the SHA-256 fingerprint in
  the browser's certificate details with the one `massimo tls show` prints on the box,
  or the server's log, before signing in.
  The command is drawn as code and copies itself, with its icon,
  inside the sentence, here and in the app's trust sheet.
  The page shows no fingerprint itself:
  it comes over the very connection in question,
  and a man in the middle would pass the server's along, or rewrite it.
  In the apps neither line asks for the comparison:
  the app pinned the certificate or the box's CA when the server was added
  (`docs/app.md`).
  Through a reverse proxy neither line shows:
  `/healthz` says nothing of the box's certificate there
  (`docs/api-v1.md`, "GET /healthz"; a proxy that adds no forwarding header
  and is not named as trusted is not told from a browser).
- A certificate that ends within two weeks, or one the server could not
  get from Let's Encrypt yet, is a warning in the same line.
  The duty cycle and the free memory slots limit how many radio commands the
  Cube can send.

## The app is older than the server needs

In the app (a bridge whose `massimo.version` is a number; none in a browser),
the server's page compares that number with the `app_contract.min` of the
`/healthz` answer `checkVersion` reads at each look (AP AppPages v1.4, Block
22, D30-F), and while the number is below it a note, `This app is older than
this server needs. Update the app; until then some things may not work.`,
stays at the top of the page (`#app-old-slot`, `header/AppOld.tsx`, the shared
`Notice`, `role="note"`): no Hide, and nothing is blocked.
The page is hidden while signed out, so the sign-in card draws the same note
(`#login-app-old`, `signin/Card.tsx`) from the same signal (`appMin`,
`appOld` of `shared/app.ts`, set by `MassimoParts.chrome.appMin`); an app
before this check ignores the field at its list, and the page still says it.
The field only shows the message: the unsigned `/healthz` allows, loosens and
hides nothing.

## In the apps

The Android app (docs/app.md) opens on a page of its own,
`ui/connect.html`, or on the server marked **Open at start**.
What the app's list of servers holds, its ☰, adding a server,
a server's settings, the app's settings and what Back does there,
is in [app-servers.md](app-servers.md),
and how the page works inside in [app.md](../app.md#the-connect-page).
In the app's list, the badge with the user signed in at a server
is grey while the server answers at neither address
(a look still running keeps what the last one found).
Under **Login** in a server's settings, the line of **Sign out**
says, while the server does not answer, that Sign out ends the
session there the next time the app reaches the server,
and the line of a key or a session whose revoke code waits
says that it ends the next time the app reaches the server
(docs/app.md, "The revoke codes").
The toasts of Sign out, Forget login and Remove that left a code say so.

A server's page in the app is this page,
except that the app keeps its session in place of the browser,
behind the phone's fingerprint or PIN where the server's settings in the app ask for it,
the sign-in card names the server above its title,
☰ has **App settings**, **This server's settings** and **Select server**,
which show the app's page,
the first two with App settings or that server's settings open,
and **Sign out** shows the app's list (AP MobileApp, Block 20).
