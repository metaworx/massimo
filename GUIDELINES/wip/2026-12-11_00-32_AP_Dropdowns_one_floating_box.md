# AP Dropdowns v1.2: One floating box everywhere

## TL;DR

Menus, confirmations and the "Change" forms of the web UI become one box
that floats from its button, and a room without a radiator or wall
thermostat greys out what needs one and says why.

- room without RT or WT: every tab offered, card blank → what cannot work
  greyed, the reason in a tooltip; card keeps IS — and SET —
- menus, popups, in-page questions → one floating base: page scrolls to
  make room, then the box scrolls inside
- 29 confirmations that push the page around → float from their button;
  "Keep" → "Cancel"
- Revoke and four other removals → ask first
- confirmations all alike, Cancel focused → normal, warning or error,
  buttons white, amber or accent; Enter takes the action
- "Change" in My profile → floats, keeps what was typed
- rows of sessions and keys: one wrapping line with buttons → name on the
  second line, last use last, buttons in a ⋯ menu
- rows of Cube backups: buttons → the same ⋯, now a shared part
- the app → carries the same components, so its build runs the bundler;
  its pages are another session's

### Blocks

1. A room without a radiator or wall thermostat (done)
2. The floating box, and the menus on it (built)
3. Confirmations and the "Change" forms (built)
4. Kinds of confirmations and of buttons
5. The ⋯ menu, on sessions, keys and Cube backups
6. The components in the app

Five pull requests into `main`: Block 1; Blocks 2 and 3; Block 4, on top of
them and merged with them; Block 5; Block 6.

## Discussion

### What the owner asked for

On 2026-12-10: in a room without a real device, its settings should still
allow renaming, with "Temperatures", "Devices", "Week programme" and "Copy"
hidden or disabled.
Such a room holds Massimo's virtual wall thermostat alone: its card is
blank and its settings show all five tabs.

On that gate the owner added, with screenshots:

- on a device's form, "Remove from the Cube" stays below its own
  confirmation;
- on Cube settings, a confirmation breaks the row of buttons;
- whether "Keep" should be "Cancel", and whether a confirmation could fold
  out of its button as a menu does;
- Revoke in My profile should ask, and in the app turning a login off and
  "Sign out of all" should ask, and the certificate's SHA-256 fingerprint
  should be copiable;
- one base component with any content, and on it a menu, a confirmation
  and the "Change…" form.

On 2026-12-11, for a further block ahead of the app's:

- in the list of a user's sessions and keys, under System settings → Users
  and in Personal settings → My profile: the name on a row's second line,
  "last used" at the row's end, a small line after the row, and at the right
  end of the first line a three-dot menu, as in a room tile's header, for
  Change…, New secret and Revoke, each with its dialog;
- the same menu, a component of its own on the new floating box, for the
  rows of Cube backups too, as Server backups have it.

The owner's sketch of a row:

```text
API KEY  #12  [this device]                            ⋯
Phone app
ends 1 Mar 2027 · only from 192.0.2.0/24
last used from 192.0.2.10, 3 min ago
---------------------------------------------------------
```

Later that day, with Blocks 2 and 3 built:

- the confirmation should be marked as normal, warning or error, by a flag
  or by parts derived from it;
- its buttons should have a type, normal, default or escape, and a colour:
  white for normal, amber for warning, the accent for default;
- "Use it anyway", for a password that could not be checked against the
  common ones, should be a warning button on a warning dialog;
- all this should be in before session "SecondFactor" is told, as it will
  use it.

### What is decided

The owner, 2026-12-10 and 2026-12-11:

- **D1-A.** What cannot work in such a room is greyed, not hidden.
- **D2-A.** A room with devices but no RT or WT: Temperatures, Week
  programme and Copy are greyed, Devices stays.
- **D3-C.** A confirmation floats from its button, as a menu does.
- **D4-A.** "Cancel" instead of "Keep".
- **D5-A.** The card keeps its IS — and SET — placeholders, with AUTO,
  MANU and MORE greyed. The reason is in a tooltip that a click or a tap
  opens, on those buttons and on the greyed tabs alike.
- **D6-A.** Every confirmation floats, and this plan lists them.
- **D7-C.** The "Change…" form floats too. A tap outside closes it and
  keeps what was typed.
- **D8-B.** The menus are built on the same base.
- **D9-A.** The app's pages are changed by session "MobileApp, Block 8"
  once the components are merged, its ☰ moved to them as the rest of that
  page is.
  On 2026-12-11 the owner held the message: nothing is sent to that session
  until they say so.
- **D10-A.** The app carries the new components and uses them for its
  confirmations; the rest of its page moves later, under a plan of its own.
- **D11-A.** A box that does not fit below its button first scrolls the
  page, at most until the button is at the top, and only then scrolls
  inside itself. It is as wide as it needs, up to the whole page.
- **D12-A.** Beyond the three the owner named (Revoke, a login turned off,
  Sign out of all), four removals ask too, since what they drop has to be
  set up again by hand: a linked sign-in account, a colour scheme, an
  integration user's password, and the API key that "Forget key" drops from
  the browser.
  A notification device and the app's sign-out of one server do not:
  turning notifications on, or signing in, brings them back.
- **D13-A.** Blocks 2 and 3 get a pull request of their own, and what
  follows them starts once it is merged.
  The agent merges it once CI is green, then tells session "SecondFactor"
  that it is merged.
  That session can build on them sooner, and the app's build changes cannot
  hold them up.
  D16-C changes this for Block 4, which is built before the merge: the
  merge and the message wait for it.
- **D14-A.** The ⋯ menu, now Block 5, gets a pull request of its own, after
  Blocks 2 to 4 are merged and before the app's block, so that
  "SecondFactor" does not wait for it.
  The agent does not merge it.
- **D15-C.** Enter presses the default button, which is always the action,
  on a warning too.
  Not taken: Cancel on warnings and errors (A), or on every confirmation, as
  Block 3 built it (B).
- **D16-C.** The kinds of confirmations and buttons are built next, before
  the ⋯ menu, in a pull request of their own on top of that of Blocks 2
  and 3.
  The agent merges the two together once CI is green, and only then tells
  "SecondFactor".
  Not taken: in the ⋯ menu's pull request (A), or in one of their own after
  it (B) or after Blocks 2 and 3 are merged (D).

This plan reads D7-C as both "Change" buttons of My profile, a key's and a
linked account's.
As discussed with the owner, the dialog of Change… in a key's row is its
form, with Cancel and Save; those of New secret and Revoke ask a question.

## Analysis

All paths are under `internal/server/ui/` unless they say otherwise;
line numbers are those of 2026-12-11, before Block 1.

### A room without a radiator or wall thermostat

- The page takes the virtual wall thermostat out of a room's devices
  (`splitVirtual`, `app.js:1234`), so `room.devices` holds real devices
  alone.
- `src/rooms/Config.tsx:58` offers all five tabs to every room.
- `src/rooms/Tile.tsx:315` hides the setpoint row and `:338` the mode
  buttons where the room has no RT or WT, which leaves the card blank.
- A rename needs no RT or WT: it writes the Cube's room list.
- The Devices tab cannot add a device. One arrives by pairing or by a move
  from another room, so greying the tab in an empty room blocks nothing.
- `firstTab` (`src/rooms/configuration.ts:104`) answers Temperatures to a
  role that may not rename, which such a room may not offer.
- The card's buttons are switched off with `disabled`, which swallows the
  tap that should show a reason. `Tip` (`src/shared/tip.tsx`) draws a
  button of its own and cannot be put on one that is there.
- The server needs no change.

### Floating today

Three things float or should, each its own way:

| What | Where | Placement |
|---|---|---|
| Menus, nine in the web UI | `src/shared/menu.tsx` on `dropdown`, `placeMenu`, `menuArrows` of `components.js` | under the button, height capped, scrolls inside |
| Popups: tips, a tile's list of temperatures | `src/shared/popup.ts` | under the button, or upward |
| Confirmations | `Question`, `src/shared/question.tsx` | not floating: in the page, mostly in place of the buttons that asked |

None scrolls the page.
A button in the pinned header or page bar does not move with the page,
so its box can only scroll inside.
The header gets smaller once the page has scrolled
(`src/chrome/scroll.ts`), which changes the space a box has.
`components.js` places and closes every menu of the page with listeners of
its own, and the app page's ☰ calls those functions directly.
About twenty UI test files find a menu by its markup, and about as many
find a confirmation inside the row it was asked from.

The two layouts the owner showed come from the in-page question:
on Cube settings it takes its button's place in a wrapping row at full
width, so the buttons after it drop below; on a device's form it is drawn
above buttons that stay.
The Cube's Repairs box widens its place in the same row and leaves "Remove"
beside it.

### The confirmations

Asking today in the web UI, paths under `src/`, each with the kind Block 4
gives it:

| # | Place | Asks about | Opens from | No today | Code | Kind |
|---|---|---|---|---|---|---|
| 1 | Room tile | delete an empty room | the ⋯ menu | Keep | `rooms/Tile.tsx:268` | warning |
| 2 | Room settings, Devices | move a device | Send | Keep | `rooms/ConfigDevices.tsx:186` | normal |
| 3 | Room settings, Devices | remove a device from the Cube | Remove from the Cube | Keep | `rooms/ConfigDevices.tsx:198` | warning |
| 4 | Devices without a room | remove a device from the Cube | Remove from the Cube | Keep | `rooms/Unlisted.tsx:92` | warning |
| 5 | Cube settings | set the clocks | Set the clocks | Cancel | `cubes/Actions.tsx:77` | normal |
| 6 | Cube settings | reboot the Cube | Reboot the Cube | Cancel | `cubes/Actions.tsx:109` | warning |
| 7 | Cube settings | remove the Cube | Remove | Keep | `cubes/Actions.tsx:128` | warning |
| 8 | Repairs | run a repair | the repair's button | Cancel | `shared/repair.tsx:426` | by the repair |
| 9 | Repairs | unlink all and re-link | Continue, in 28 | Cancel | `shared/repair.tsx:433` | warning |
| 10 | Cube backups | delete a backup | Delete | Cancel | `backups/Backups.tsx:81` | warning |
| 11 | Server backups | delete one target's copy | the copy's menu | Cancel | `serverbackups/Backups.tsx:170` | warning |
| 12 | Server backups | delete a backup | the backup's menu | Cancel | `serverbackups/Backups.tsx:250` | warning |
| 13 | Server backups | remove a target | Remove | Keep | `serverbackups/Targets.tsx:433` | warning |
| 14 | Server backups | remove a key | Remove | Keep | `serverbackups/Keys.tsx:128` | warning |
| 15 | Sign-in card | start a new box from a backup | its start button | Cancel | `signin/FromBackup.tsx:434` | warning |
| 16 | Users | remove a user | Remove | Keep | `admin/Users.tsx:227` | warning |
| 17 | Users | reset a user's second factor | its reset button | Keep | `admin/Users.tsx:216` | warning |
| 18 | Roles | remove a role | Remove | Keep | `admin/Roles.tsx:110` | warning |
| 19 | Sign-in providers | remove a provider | Remove | Keep | `admin/Providers.tsx:147` | warning |
| 20 | My profile, Users | give a key a new secret | New secret | Cancel | `shared/tokens.tsx:381` | warning |
| 21 | Integrations | refuse a request | Refuse | Keep | `integrations/Integrations.tsx:163` | warning |
| 22 | Integrations | revoke an integration's key | Revoke | Keep | `integrations/Integrations.tsx:357` | warning |
| 23 | Software update | update the server | Update | Cancel | `software/Software.tsx:331` | warning |
| 24 | Automatic update's question, in a banner and on the Software card | update now | its button | Cancel | `software/Ask.tsx:77` | warning |
| 25 | Maintenance | restart the server | Restart | Cancel | `maintenance/Maintenance.tsx:174` | warning |
| 26 | Maintenance | reboot the host | Reboot | Cancel | `maintenance/Maintenance.tsx:231` | warning |
| 27 | Limits | keep something for a shorter time | a list, not a button | Cancel | `shared/steps.tsx:107` | warning |
| 28 | Repairs | the warning before unlink all and re-link | the repair's button | Cancel | `shared/repair.tsx:466` | warning |
| 29 | Forms that set a password | use a password that could not be checked | Save | Cancel, beside Try again | `shared/password.tsx:216` | warning |

A confirmation is a warning where its action removes, ends, restarts or
overwrites something, or goes against advice, and normal where nothing is
lost.
An error is for a failure, and none of these is one.
A move (2) is normal: nothing is lost, and the owner was shown it as the
example of a normal confirmation.
8 asks for seven repairs.
It is a warning for "Re-send the configuration", which overwrites the
device's own settings, and for "Place in its listed room", which takes the
device out of the room it is in.
It is normal for the others: the two resets of communication errors, naming
the room's master, re-linking, which only adds, and listing a device where
the Cube has it.

Asking today on the app's page (`connect.js`):

| # | Asks about | Opens from | No today | Code | Kind |
|---|---|---|---|---|---|
| A1 | remove a server | Remove | Cancel | `connect.js:760` | warning |
| A2 | turn off every stored login | the ☰ | Cancel | `connect.js:1618` | warning |
| A3 | discard a server's unsaved settings | leaving them | Stay | `connect.js:687` | warning |

Asking nothing today:

| # | Place | Does | Code | This plan |
|---|---|---|---|---|
| N1 | My profile, Users | revoke a key or a session | `src/shared/tokens.tsx:376` | asks |
| N2 | App, a server's login | turn the stored login off | `connect.js:965` | asks, by "MobileApp, Block 8" |
| N3 | App, the ☰ | sign out of all | `connect.js:1809` | asks, by "MobileApp, Block 8" |
| N4 | My profile, Users | remove a linked sign-in account | `src/shared/identities.tsx:142` | asks (D12-A) |
| N5 | Appearance | delete a colour scheme | `src/prefs/Editor.tsx:182` | asks (D12-A) |
| N6 | Users | remove an integration user's password | `src/admin/Users.tsx:199` | asks (D12-A) |
| N7 | Notifications | remove a device | `src/notify/Notify.tsx:88` | as it is (D12-A) |
| N8 | App, a server | sign out | `connect.js:960` | as it is (D12-A) |
| N9 | The ☰, and the top row of Personal settings, signed in with an API key | forget the key | `src/chrome/Menu.tsx:150`; `#logout-btn`, `src/chrome/Bar.tsx` | asks, in both places (D12-A) |

Each of these that asks is a warning.

Not confirmations, and left as they are:

- the dialogs: unsaved changes when leaving, restoring a backup, the
  password or code asked for, and the app's password and certificate sheets;
- forms that ask for a proof of their own: turning the second factor off or
  making new recovery codes asks for a code, Keep it open for the address;
- previews with a Send of their own, which stay in the page: a Cube
  backup's restore plan, and the Repairs box with its list and results;
- the account about to be linked, shown with its details when the sign-in
  provider sends the user back (`src/profile/Profile.tsx:186`);
- what is undone at once: Sign out in the web UI's ☰, stopping a pairing,
  cancelling a planned reboot, turning notifications off on this device.

### The rows of sessions, keys and Cube backups

As the code is with Blocks 2 and 3:

- One part draws a user's sessions and keys, `Tokens`
  (`src/shared/tokens.tsx`): in a user's panel under Users, in My profile,
  and, without a new key's fields, for an integration's user (`listOnly`).
- A row is one wrapping line: kind, id, tag, name, from key, made by, last
  used, the key's end, only from, bound to a phone, and at its end the
  buttons, or for the settings file's key the words that say where it is
  changed.
- Change…, New secret and Revoke are each offered by a rule of their own;
  only the settings file's key has none of the three.
- A Cube backup's row (`src/backups/Backups.tsx`), on Cube settings and in
  Maintenance's Cube backups, has up to four buttons: Download, Restore… (a
  Cube that is served), Compare with the one before (where there is one) and
  Delete; Restore… and Delete need `restore`.
  From 760 px they stand at the row's right.
- Two places have a ⋯ menu, each making its own of `Dropdown`: a room
  tile's header (`RoomMenu`, `src/rooms/Tile.tsx`) and a server backup's
  head (`BackupMenu`, `src/serverbackups/Backups.tsx`).
  Only the second moves through its items by the arrow keys.
- AP SecondFactor's pull request 660, open on 2026-12-11, touches neither
  list.
  It and Block 5 both change `style.css`, the language files,
  `test_parts_guard.py` and `test_second_factor.py`:
  whoever merges second adapts those.

### The app

- The app's page is `connect.html` with `connect.js`, plain scripts. It
  already loads the texts and `components.js`.
- Its build copies the web UI's files and leaves the components' bundle out
  (`BundleUi`, `app/android/app/build.gradle.kts`); it copies what is there
  and says nothing of what is missing.
- `tools/uibundle` writes one bundle, the web page's.
- Neither CI's Android job nor the release's app job runs the bundler, and
  the check that the APK is the same at two paths builds one of them from a
  `git archive`, which holds no bundle.
- A change under `src/` runs no Android job
  (`.github/workflows/ci.yml:394`).

## Implementation Plan

Each block is built by a Sonnet sub-agent on a branch from `origin/main`
(Block 4 on a branch from that of Blocks 2 and 3),
and an Opus sub-agent reviews its diff before the push.
Every block carries its texts in all six languages, its part of
`docs/ui.md`, and a CHANGELOG fragment.
Commits are signed, cite `AP Dropdowns v<X.Y>, Block <n>`, the revision
current when the block ran, and end with `Assisted-by:` alone.
Locally the new and changed UI test files run, in the four cases;
the whole suite is CI's.

Five pull requests go into `main`:

- Block 1;
- Blocks 2 and 3 (D13-A);
- Block 4, on top of Blocks 2 and 3: the agent merges the two together once
  CI is green, and only then tells session "SecondFactor" that they are
  merged (D13-A, D16-C);
- Block 5, started once those are merged, which the agent does not merge
  (D14-A);
- Block 6.

### Block 1: A room without a radiator or wall thermostat

1. One function says why a room cannot be set: no device
   (`room.devices` empty), or devices but no RT or WT.
2. A shared part gives a button that is already there a tip, on
   `src/shared/popup.ts`.
3. A tab (`src/shared/tabs.tsx`) can be unavailable with a reason: greyed,
   `aria-disabled` and not `disabled`, which would swallow the tap; a click,
   a tap, Enter or Space shows the reason in that tip.
4. The settings (`src/rooms/Config.tsx`): with no device, Temperatures,
   Devices, Week programme and Copy are unavailable (D1-A); with devices but
   no RT or WT, Temperatures, Week programme and Copy (D2-A).
5. The settings open on the first tab available, also where the tab they
   were left on no longer is. A tab holding unsaved changes stays available,
   so that they can be reset.
   Where no tab is available (an empty room seen by a role that may not
   rename), the reason stands in their place.
6. The card (`src/rooms/Tile.tsx`) keeps its setpoint row, IS — and SET —,
   and its mode buttons. The stepper, SET's list, AUTO, MANU and MORE are
   greyed with `aria-disabled`, send nothing and show the same tip (D5-A);
   MORE's menu does not open, by a tap or by the arrow keys.
   The ⋯ menu stays as it is.
7. Two reasons, in six languages:
   "This room has no device yet. Add one to set its temperatures and
   programme." and "This room has no thermostat. Add one to set its
   temperatures and programme."

**Verification:** a UI test with an empty room and a room holding a window
contact alone: the tabs, the tip by click and by keyboard, a rename that
works, the card; a room with an RT or WT unchanged. `make ui-check`.

### Block 2: The floating box, and the menus on it

1. A shared part, a button and a box with any content, on
   `src/shared/popup.ts`: one open at a time; Escape, a click outside and a
   sign-out close it; Escape gives the focus back to the button.
2. Its place (D11-A): under the button, as wide as its content up to the
   window less its margins. Where it does not fit below, the page scrolls
   until it does, at most until the button is at the top, just under the
   header and page bar as they are after that scroll; only then the box
   scrolls inside. Under a button in the header or page bar the page does
   not scroll. No box opens upward any more.
3. The menus (`Dropdown` and `Picker`, `src/shared/menu.tsx`) are built on
   it, keeping their markup, classes, arrow keys and the close at a choice,
   so that the nine menus and the tests that find them stand.
4. The base alone places and closes them: what `components.js` does for
   every `details.menu` is left to the app page's ☰ until that page moves
   (D9-A), and `src/header/fold.ts` places through the base.
5. Tips and the list of temperatures take the same placement.

**Verification:** a UI test of the place at both widths: a button low in the
window scrolls the page and the whole box shows; a box taller than the
window scrolls inside; a header menu leaves the page where it is. The test
files that open menus or tips, among them `test_menu_fit.py`,
`test_scroll.py` and `test_room_marks.py`, which expects a list that opens
upward. `make ui-check`.

### Block 3: Confirmations and the "Change" forms

1. `Question` becomes the floating box's confirmation. Each of 1 to 29
   opens it from the button that asked (D3-C), which stays where it is,
   also where today the question takes its place or a form's footer.
   The box stays in its region's markup, beside its button.
   - 1, 11 and 12, asked from a menu: from the menu's button.
   - 27, which follows a list's choice: under the list, the focus staying
     on the list.
   - 24, whose button is in two places: only where it was pressed.
   - 28, then 9: one box, which changes its question.
   - 29 keeps its third answer, Try again; Cancel has the focus there too
     (item 2).
     This replaces the wording of the retired AP CommonPasswords that made
     Try again the default; CommonPasswords.D13-C itself says nothing about
     the focus.
2. Cancel has the focus when it opens (until Block 4, D15-C).
   Escape, a click outside and a change
   of page are Cancel, also for the questions that stay open across pages
   today (23 to 27). While Yes is being sent nothing closes it but a
   sign-out, and the buttons of its form are off. Where the box scrolls
   inside, the text scrolls and the answers stay in view.
   One thing is built against Block 2's "no box opens upward": a box inside
   a modal dialog floats past the dialog's edge, and in a window too low to
   hold it under its button it moves up over the button.
3. Cancel of a device's move (2) leaves the new room chosen, where "Keep"
   puts the old one back, so that a click outside discards nothing; the
   form's Reset undoes it.
4. "Cancel" in place of "Keep" (D4-A); the text `action.keep` goes from the
   six languages.
5. Revoke asks (N1), saying for this device's key or session that it signs
   out. N4 to N6 and N9 ask too (D12-A), N9 in both its places, ☰ and the
   top row of Personal settings.
6. "Change…" of a key (`KeyChange`, `src/shared/tokens.tsx`) and "Change"
   of a linked account (`src/shared/identities.tsx`) open in the floating
   box. A tap outside closes it and keeps what was typed until Cancel or a
   save (D7-C). The key's form forgets its fields when closed today: they
   move into a form (`useForm`), as the linked account's are, so that
   reopening shows them and the unsaved-changes dialog lists them.
7. On Cube settings the Repairs box opens under the whole row of buttons,
   which stays as it is.

**Verification:** UI tests of each region touched, and the older ones
changed where they expect the asking button to be gone (among them
`test_cube_clock.py`, `test_cubes.py`, `test_reboot.py`); one that opening
a confirmation moves none of the buttons around it, on Cube settings and on
a device's form; Revoke asks, and sends nothing at Cancel; a key's
"Change…" closed by a tap outside comes back as typed. `make ui-check`.

### Block 4: Kinds of confirmations and of buttons

1. `Question` (`src/shared/question.tsx`) takes a kind, a flag rather than
   parts derived from it: normal, where its caller names none, warning or
   error.
   A warning carries an amber mark, an error a red one.
2. Each button of the box has a type (default, escape or normal) and a
   colour: white (normal), amber (warning) or the accent (default).
   The kind fills both in:
   - Cancel is the escape button, white;
   - the action is the default button, in the accent on a normal
     confirmation and on an error, in amber on a warning.
3. The default button has the focus when the box opens, so that Enter
   presses it (D15-C); this replaces "Cancel has the focus" of Block 3.
   A held-down Enter that opened the box does not press it too, nor does
   one that pressed Continue (28) go on to answer 9.
   Escape, a click outside and a change of page press the escape button.
   Where the focus stays on a list while the box is open (27), it still does.
4. 29 (`src/shared/password.tsx`) is a warning with three buttons: Cancel
   (escape, white), Use it anyway (normal, amber) and Try again (default,
   accent).
5. Every confirmation gets its kind, as "The confirmations" lists them.
6. `docs/ui.md`, on what `Question` takes and where the focus goes; a
   CHANGELOG fragment.

**Verification:** UI tests, in the four cases:

- a normal confirmation (5) and a warning (6): the mark or none, the
  buttons' colours, the focus on the action, which Enter presses; Escape and
  a click outside send nothing;
- a box opened by a held-down Enter stays open and sends nothing;
- 29: its mark and three buttons, and Enter tries again;
- 28, then 9: the focus on the action of each; 27: the focus stays on the
  list.

The test files that expect the focus on Cancel today, found by `grep`,
change with it: `test_maint_updates.py`, `test_password_rule.py`,
`test_question.py`, `test_repair.py`, `test_update.py` and `test_users.py`.
`make ui-check`.

### Block 5: The ⋯ menu, on sessions, keys and Cube backups

1. The ⋯ menu becomes a shared part of its own, `src/shared/dots.tsx`, a
   `Dropdown` and so on the floating box: the button ⋯, named after what it
   acts on; the arrow keys between its items; the button turning while a
   request sent from it runs; a question or a form that an item opens
   floats from ⋯ and gives it the focus back.
   Where it would hold nothing, there is no ⋯.
   It gets its row in `docs/ui.md` ("How the page is built").
2. The two places that have such a menu today use it, a room tile's header
   (`src/rooms/Tile.tsx`) and a server backup's head
   (`src/serverbackups/Backups.tsx`): the same items, under the classes
   they have, so that the tests that find them stand.
   The room tile's gets the arrow keys with it.
3. A row of sessions and keys (`src/shared/tokens.tsx`, and so in all three
   places) reads as the owner's sketch, top down:
   - the kind, the id, the tag ("this device" and its like), and ⋯ at the
     right end;
   - the name;
   - the other details: from key, made by, ends, only from, bound to a
     phone, from the settings file, each with what it says today (the
     badges and a refused request among them);
   - "last used …" or "never used", last.

   A thin line follows each row.
4. The row's ⋯ holds Change…, New secret and Revoke, each only where its
   button is offered today, and off while that button would be; the
   settings file's key, which has none of them, has no ⋯.
   Change… opens its form, with Cancel and Save, in the floating box under
   ⋯, and keeps what was typed as before (D7-C).
   New secret and Revoke ask first, as Blocks 3 and 4 built it, under ⋯.
5. A Cube backup's row (`src/backups/Backups.tsx`): Download, Restore…,
   Compare with the one before and Delete move into ⋯ at the right end of
   its first line, each only where offered today, Restore… off while a
   restore of that Cube runs.
   Delete still asks (10), under ⋯.
6. `style.css`: the rows' new layout; the rules of the buttons go.
7. The names of the new ⋯ buttons in the six languages; both lists' rows in
   `docs/ui.md`; a CHANGELOG fragment.

**Verification:** UI tests, in the four cases:

- a key's row: its lines in this order, ⋯ at the right of the first, the
  line after it;
- ⋯ holds what the row's buttons were, in a user's panel, in My profile and
  for an integration's user, and the settings file's key has none;
- Change…, New secret and Revoke work from it;
- a Cube backup's ⋯ holds what its row offered, on a served Cube and on one
  not served, and each item works;
- the room tile's menu and a server backup's work as before.

The test files that press these buttons today, found by `grep`, change with
it: `test_admin_updates.py`, `test_backup.py`, `test_connect.py`,
`test_parts_guard.py`, `test_password_ask.py`, `test_question.py`,
`test_second_factor.py`, `test_settings.py`, `test_sign_in_resend.py` and
`test_users.py`.
`make ui-check`.

### Block 6: The components in the app

1. `tools/uibundle` writes a second bundle for the app's page: the floating
   box, the confirmation and what they need, no region of the web page.
2. The app's plain page gets a handle to it, as the web page's scripts have
   `window.MassimoParts`: open a confirmation from an element.
3. `connect.html` loads it, and the app's build carries it. `BundleUi`
   fails where the bundle is missing, so that no APK goes out without it.
4. CI builds it before Gradle: Go and `make ui` in `ci.yml`'s Android job,
   in both trees of the same-APK check, and in `build.yml`'s app job.
   The What-to-test filter counts `src/shared/` and `tools/uibundle/` as
   the app's.
5. `docs/app.md`, `docs/ui.md`, `app/README.md` (which says the page needs
   no `make ui`) and `GUIDELINES/project/CI.md`.

**Verification:** a UI test of the app's page that opens a confirmation
through the handle; the APK holds the bundle; CI's Android jobs, the
same-APK check among them, and the emulator job pass.

### The app's pages, handed on

Not built under this plan. For session "MobileApp, Block 8", sent only on
the owner's word, to start once Block 6 is merged:

- ask before a login is turned off (N2) and before "Sign out of all" (N3);
- float the confirmations the page has (A1 to A3), and give each of the
  five its kind, warning;
- make the certificate's SHA-256 fingerprint copiable on a server's Info
  page (this one needs nothing from this plan);
- move the page's ☰ to the shared components, as the rest of the page is to
  move under a plan of its own (D10-A);
- note that building the app, also for F-Droid, needs Go and `make ui` once
  Block 6 is in.

## Proposed commit messages

- The plan: `chore(aps): +Dropdowns v1.2`
- Block 1: `feat(ui): A room without an RT or WT greys out what needs one,
  and says why`
- Block 2: `feat(ui): Menus and tips are one floating box that scrolls into
  view`
- Block 3: `feat(ui): Confirmations float from their button, and Revoke asks
  first`
- Block 4: `feat(ui): A confirmation shows whether it warns, and Enter
  presses its default button`
- Block 5: `feat(ui): A key's row reads top down, and its actions and a Cube
  backup's are in a ⋯ menu`
- Block 6: `build(app): The app carries the shared floating box and its
  confirmation`

## Change History

- v1.0 (2026-12-11): first revision, by `PLAN+`, with D1 to D11 decided and
  D12 open; reviewed by an Opus sub-agent before its commit, and its
  findings worked in.
- v1.1 (2026-12-11): by `PLAN++ D14-A`, with D12-A (decided by
  `EXEC++ D12-A`), D13-A and D14-A; Block 1 done, Blocks 2 and 3 built;
  Block 4 added, the ⋯ menu on the rows of sessions, keys and Cube backups,
  the app's block now Block 5; as Block 3 was built, "Forget key" asks in
  both its places (N9), confirmation 29 gives Cancel the focus, and a box
  in a modal dialog may move up over its button.
- v1.2 (2026-12-11): by `PLAN++`, with D15-C and D16-C; Block 4 added,
  kinds of confirmations and of buttons, with a kind for every
  confirmation; the default button gets the focus that Cancel had, and Try
  again is 29's default; Block 4 is merged together with Blocks 2 and 3,
  and "SecondFactor" told after that; the ⋯ menu's block is now Block 5,
  the app's Block 6.
