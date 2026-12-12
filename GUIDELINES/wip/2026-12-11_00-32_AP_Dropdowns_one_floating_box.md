# AP Dropdowns v1.3: One floating box everywhere

## TL;DR

Menus, confirmations and the "Change" forms of the web UI are one box that
floats from its button, and a room without an RT or WT greys out what needs
one and says why: Blocks 1 to 6, built and merged on 2026-12-11.
v1.3 puts the buttons of more lists into the same ⋯ menu, gives the section
titles one look and folds what is rarely used.

- ⋯ button: no fill → the grey of the section heads, a thin line
- section titles: five looks → one `h3`; Change password and Second factor
  (2FA) on one shared fold
- New API key, a role's Capabilities → folds
- Providers, Roles, Integrations → ⋯ in the head: Remove, Disable, Revoke
- Linked accounts, Your devices, Appearance → ⋯ on the row or the title
- Cube settings and the Cubes list → one ⋯ in the Cube's head, six actions
- Users, backup targets and keys, device rows → ⋯, planned, built on `EXEC`
- a Cube restore's Send → asks first
- the app's own pages and its server list → AP AppPages, not this plan
- open: D22 (the first nightly's app job) and D36 to D38 (the "?" of Linked
  accounts, Integrations' plain `h4` titles, the new-role form's grid);
  D36 to D38 are built as their recommended option unless the owner says
  otherwise

### Blocks

1. A room without a radiator or wall thermostat (built, #659)
2. The floating box, and the menus on it (built, #661)
3. Confirmations and the "Change" forms (built, #661)
4. Kinds of confirmations and of buttons (built, #662, #685)
5. The ⋯ menu, on sessions, keys and Cube backups (built, #676)
6. The components in the app (built, #678, #684)
7. The ⋯ button's fill
8. Section titles and one fold
9. New API key and Capabilities are folds
10. ⋯ in the head of Providers, Roles and Integrations
11. ⋯ on Linked accounts, Your devices and Appearance
12. A Cube's actions in a ⋯ in its head
13. ⋯ on more lists: Users, backup targets and keys, device rows (planned)
14. A Cube restore asks before it sends

Blocks 1 to 6 went in as seven pull requests.
Blocks 7 to 14 are one each, branched as "Build order and bases" says;
Block 13 is planned and not built until the owner's `EXEC`.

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

The `#12` is the sketch's shorthand, drawn by the agent, and not a change
anyone asked for: the row keeps "id 12", as built.

Later that day, with Blocks 2 and 3 built:

- the confirmation should be marked as normal, warning or error, by a flag
  or by parts derived from it;
- its buttons should have a type, normal, default or escape, and a colour:
  white for normal, amber for warning, the accent for default;
- "Use it anyway", for a password that could not be checked against the
  common ones, should be a warning button on a warning dialog;
- all this should be in before session "SecondFactor" is told, as it will
  use it.

On 2026-12-12, with Blocks 1 to 6 merged, a further round, in the owner's
words:

> Also apply the row-menu to: the integrations and move the buttons under
> the new menu, like you did for the keys. the `Remove` button in `Sign-in
> providers`' list; `Disable` for the `Roles` list; `Revoke` for the
> `Integrations` list; `Remove` and `Link {name} again` for the `Linked
> accounts` list; `Remove` in `Your devices` list; `Customize...`,
> `Export`, `Import...` as an icon of the row of `Appearance` under `My
> settings`; the buttons for cube actions under the `Cube settings` and
> `Cubes` list in `System settings` (left of the warning pile); the
> commands in the cube's backups list; Any other list? Fill the
> triple-dot-menu-button with a gray background (same colour as in the
> section headers, e.g. `My profile`). Create a foldable component based on
> `<details>` used for `Change password` and `Second factor` (here add: `
> (2FA)`) in the user's `My profile` and also wrap: `New API key` (moved to
> the top of `Sessions and keys` [make that title bigger, use an `<H3>`
> element here, and use the same section header for `Linked accounts`,
> `<h3 class="notify-group">On this device</h3>`, `<h3
> class="notify-group">Your devices</h3>`, `<span>Appearance</span>`]);
> `Capabilities` for each role under `Roles`.

What the owner decided on it, after an evaluation of each list, is D23-A to
D35-A below; D20 to D22 settle what the NOTE of v1.2 left open; D36 to D38
are open.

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
- **D17-A.** The app's own pages are handed to session "MobileApp, Block 8".
  D9-A held the message until the owner's word; it went by message on
  2026-12-11, with the shared box, the handle `MassimoParts.confirm`
  (`docs/app.md`, "A confirmation on the connect page") and four gaps:
  - the phone's Back does not close the shared box;
  - the handle's Cancel label is fixed, and the app's "Stay" question (A3)
    needs an option;
  - the ☰ menu is still the page's own, and not a floating box;
  - an F-Droid build needs Go 1.26 or newer (`tools/uibundle/go.mod`) and
    the network for the esbuild module, which is not vendored.

  Since then the app's own pages are AP AppPages' (v1.1 on `main`): it
  takes the first three (its Blocks 3 and 6), and the F-Droid build is
  listed there as the "Android app" session's.
- **D18-A.** A confirmation's kind is heard (#685).
  A warning and an error are named for a screen reader: a hidden word,
  "Warning:" or "Error:", is listed first in the box's accessible name, and
  a normal confirmation is named as before.
  The unlink-relink warning's own text (`repair.unlinkRelinkWarning`) lost
  its leading word in all six languages, so that the word is not said twice;
  a review found the doubling.
- **D19-B.** The app's Gradle build runs the UI bundler itself (#684).
  Block 6's item 4 had CI build the bundle before Gradle, with Go and
  `make ui` in `ci.yml`'s Android job, in both trees of the same-APK check
  and in `build.yml`'s app job. A review found that a local build could ship
  a stale bundle.
  Gradle's task `makeUi` now runs the bundler before `bundleUi<Variant>`, at
  every build, and the separate bundle steps of those jobs are gone; the
  emulator job keeps its own.

This plan reads D7-C as both "Change" buttons of My profile, a key's and a
linked account's.
As discussed with the owner, the dialog of Change… in a key's row is its
form, with Cancel and Save; those of New secret and Revoke ask a question.

The owner, 2026-12-12; the next is D39.
D20 to D22 settle what the NOTE of v1.2 left open, D23-A to D35-A answer the
request above; D36 to D38, after D35-A, are open.

- **D20.** Where the NOTE of v1.2 goes: moot.
  This revision folds it in (AGENTS.md §5.4), and its file is not carried.
- **D21.** The checks on real browsers and devices: settled in part.
  The owner checked the new components in Firefox and in Chrome on Windows,
  and in Chrome and Firefox on Android, on 2026-12-12.
  Not checked: a real screen reader, Safari (open point 1).
- **D22.** The first nightly's app job with D19-B's version, open (open
  point 2):
  - **A (recommended).** Wait for the first scheduled nightly that runs it
    and read its `app` job. The job is `continue-on-error`, a failure fails
    no release, and a failure is a small fix.
  - **B.** Start `nightly.yml` by hand now (`workflow_dispatch`): the job
    is read at once, but the run publishes a nightly build before its
    schedule, and the last nightly, of 2026-12-11, failed at "Release /
    Sign and publish the nightly build" (its app job passed), so a run by
    hand tries that step again.
- **D23-A.** Home: this plan, as v1.3 with Blocks 7 to 14, the NOTE folded
  in.
- **D24-A.** Integrations: Revoke goes into a ⋯ in the panel's head.
  Refuse stays beside Approve: one decision with two answers.
  Accept the new installation, Register, Enabled and Link stay where they
  are.
- **D25-A.** Roles: Disable or Enable and Remove go into a ⋯ in the panel's
  head; the owner role has no ⋯.
  Disable asks, as a warning, where the role has users; Enable never does.
  SecondFactor's confirmation (who would need a factor, and the 409 dialog)
  stays as it is.
  Each item is gated by `can()` in the markup, never by a `needs-*` class
  alone, so that no ⋯ shows empty.
- **D26-A.** Linked accounts: a ⋯ on each row, in My profile and in a
  manager's Users panel:
  - Change… (a manager's, only for an identity no sign-in used yet);
  - Link {name} again (a bound identity whose provider is enabled, not in
    the app);
  - Remove, last, which asks as it does today.

  "Link {name}" for a provider with no linked account stays below the list;
  the group's "?" moves to the section header where no button is left
  behind.
- **D27-A.** Appearance: a ⋯ at the right end of the group's title row, in
  its first cell and not in the "only on this device" cell:
  Customise… (its text shows when the editor is open), Export and Import….
  The editor's own Reset, Delete, Close and Save as stay.
- **D28-A.** Cube actions: one ⋯ in the Cube panel's head, left of the
  problems pill, on both pages (Cube settings and the Cubes list).
  Its items, each gated by `can()`: Pair a device, Set the clocks, Refresh
  the Cube, Repair…, then a separator, Reboot the Cube and Remove.
  Pair a device and Repair… open the fold and their box in the body; the
  pairing run's countdown, Stop and joined devices, and the repairs box,
  stay in the body.
  The questions float from ⋯.
  Built last of the first group: it is large.
- **D29-A.** The Cube backups list: nothing more.
  The rows' ⋯ exists since Block 5, and the bar (Download backup, Take a
  backup now, Restore from file…) stays.
- **D30-A.** The ⋯'s fill: `var(--card-head)` with a 1 px `var(--line)`
  border on every `.dots` summary.
- **D31-A.** New API key is a fold.
  The box of the key just made, shown once, stays above the fold, outside
  it; the fold closes again after Create.
- **D32-A.** A role's Capabilities is a fold, closed.
  It opens by itself where the role's set holds an unsaved change, and where
  the unsaved dialog or `openRole` opens the role.
  Its summary says how many capabilities the role holds.
- **D33-F.** Other lists get a ⋯ too, in Block 13, planned in this revision
  and built on the owner's `EXEC`: Users, the server backups' targets and
  keys, the rows of the devices without a room, Room settings → Devices, and
  the device rows of a room tile.
  Taken on option E, amended: E left Lock or Unlock a button; the owner says
  the row shows no status, the badge does, and it is not used daily, so it
  goes into ⋯ too.
- **D34-A.** The order: Blocks 7 and 8 first; 9 after 8; then 10; 11; 12 last
  of the first group.
  The bases are "Build order and bases" below.
- **D35-A.** A Cube's restore asks in the floating box: the restore plan
  (`PlanBox` in `src/backups/Backups.tsx`: steps, notes, cost) stays, and its
  Send asks a warning question first, for Restore… of a stored backup and
  for Restore from file… alike (Block 14).

Open, raised while the blocks were written and put to the owner with this
revision; each is built as its recommended option, A, unless the owner says
otherwise.
D26-A, D31-A and D32-A stay the owner's words as they were decided.

- **D36.** The "?" of Linked accounts (`profileLinked`), which sits behind
  the "Link {name}" buttons today:
  - **A (recommended).** Always in the section header, beside the title: the
    "?" does not move when the last provider is linked, and the app, which
    has no Link button, has it in the same place.
  - **B.** Only where no button is left behind (D26-A's wording): behind
    the buttons while there are some, in the header when none is.
- **D37.** Integrations' three plain `h4` titles (waiting, found, and the
  users inside a panel):
  - **A (recommended).** Stay as they are in Block 8: they head lists in a
    card and not the sections the owner named.
  - **B.** Take the shared section header.
- **D38.** The capabilities grid of the new-role form (`NewRole`):
  - **A (recommended).** Stays unfolded in Block 9: the set is what that
    form is for, and nothing of it is saved yet.
  - **B.** Folded like a role's, closed, opening when a switch is changed.

## Analysis

All paths are under `internal/server/ui/` unless they say otherwise;
line numbers are those of 2026-12-11, before Block 1, down to "The app".
That is the analysis of Blocks 1 to 6, built and merged, kept as the record
they rest on.
From "The lists and sections of Blocks 7 to 14" on, the line numbers are
those of `origin/main` on 2026-12-12, after AP AppPages' Block 1 (#688).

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

Two more ask from v1.3 on, both warnings:

| # | Place | Asks about | Opens from | Code | Kind |
|---|---|---|---|---|---|
| 30 | Roles | disable a role that has users | its ⋯ (D25-A, Block 10) | `admin/Roles.tsx` | warning |
| 31 | Cube backups | send a restore's commands | the plan's Send (D35-A, Block 14) | `backups/Backups.tsx` | warning |

Not confirmations, and left as they are:

- the dialogs: unsaved changes when leaving, restoring a backup, the
  password or code asked for, and the app's password and certificate sheets;
- forms that ask for a proof of their own: turning the second factor off or
  making new recovery codes asks for a code, Keep it open for the address;
- previews with a Send of their own, which stay in the page: a Cube
  backup's restore plan (its Send asks from Block 14 on, D35-A), and the
  Repairs box with its list and results;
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
- AP SecondFactor's pull request 660, open on 2026-12-11 and merged that
  day, touched neither list.
  It and Block 5 both changed `style.css`, the language files,
  `test_parts_guard.py` and `test_second_factor.py`:
  whoever merged second adapted those.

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

### The lists and sections of Blocks 7 to 14

Read from `origin/main` on 2026-12-12, after AP SecondFactor's pull request
660 and AP AppPages' v1.1 with its Block 1 (#688).

Where each list's buttons are, and what each decision does with them:

| List | Drawn by | Buttons today | Goes into ⋯ | Stays | Block |
|---|---|---|---|---|---|
| Sign-in providers | `admin/Providers.tsx:126,186` | Remove, in the form's footer, asks | Remove | Reset, Save | 10 |
| Roles | `admin/Roles.tsx:82,139` | Disable or Enable, Remove, in the form's footer; Disable asks nothing | both | Reset, Save | 10 |
| Integrations | `integrations/Integrations.tsx:300` | Revoke, in `actions-left`, asks | Revoke | Accept the new installation, Register, Enabled, Link; Refuse and Approve of a request | 10 |
| Linked accounts | `shared/identities.tsx:136,245` | Change and Remove on the row; "Link {name}" and "Link {name} again" under the list, `profile/Profile.tsx:212` | Change…, Link again, Remove | "Link {name}" for a provider with no account; Assign | 11 |
| Your devices | `notify/Notify.tsx:78` | Remove, no question (D12-A) | Remove | Turn on and off of "On this device" | 11 |
| Appearance | `prefs/Appearance.tsx:61,90` | Customise… (a toggle), Export, Import…, in the last row | the three | the editor's Reset, Delete, Close, Save as | 11 |
| Cube actions | `cubes/Panel.tsx:157,199`, `cubes/Actions.tsx:142` | Pair a device, Set the clocks, Refresh, Reboot, Repair…, Remove, in the body's last row | all six | the pairing run, the repairs box | 12 |
| Cube backups | `backups/Backups.tsx` | rows: ⋯ since Block 5; the bar: Download backup, Take a backup now, Restore from file… | nothing more (D29-A) | the bar | none |
| Users | `admin/Users.tsx` | Remove user, Reset second factor, Make a one-time code, Use a code instead of the password, Remove the password | all five | Reset, Save | 13 |
| Server backups: targets, keys | `serverbackups/Targets.tsx:433`, `Keys.tsx:128` | Test, Remove; Remove, Confirm | Test, Remove; Remove | Trust host key; Confirm | 13 |
| Devices: of a room tile, without a room, in Room settings | `rooms/Devices.tsx:351`, `Unlisted.tsx:80`, `ConfigDevices.tsx:195` | New batteries, Lock or Unlock, Repair…; Put into a room…, Remove from the Cube; Remove from the Cube | those | Reset, Send | 13 |

Not lists for a ⋯, and left alone: Found Cubes (Add, Add new, Restore are
primary), the scheme editor's footer, a server backup's copies (a menu that
shows a copy's state, not ⋯), the week programme editor, and the app's
server list (`connect.js`: Remove, Sign out; AP AppPages').

What these changes rest on:

- **A ⋯ can be empty.**
  A role sees a button by CSS: the markup says `needs-<capability>` and the
  page's `no-<capability>` class hides it (`style.css:2409`).
  `can()` (`src/shared/me.ts:95`) is the same answer in the markup.
  `Dots` draws nothing only where it has no child (`toChildArray`,
  `src/shared/dots.tsx:39`), so an item hidden by CSS leaves a ⋯ that opens
  nothing.
  Every item of the new menus is gated in the markup, by `can()` and by the
  conditions its button had, as a server backup's already is (`BackupMenu`,
  `src/serverbackups/Backups.tsx`).
  A separator counts as a child: it is drawn between two groups that both
  hold an item.
- **A ⋯ in a fold's head** has a pattern, a server backup's:
  the menu in the `summary` (`Dots` with `summaryRef` the question's
  button), the question's markup in the body, the item opening the fold
  first (`ui.open = true`), and a click guard that keeps the head from
  folding (`keepFold`, `src/serverbackups/Backups.tsx:182`).
  The question's state (`useAsk`, `useAffected`) lives in the form
  components today and goes up to the panel.
  A fold opened from code does not run its `onToggle`, which reads an
  integration panel's users (`Integrations.tsx:313-317`).
  A Cube's panel differs in two ways: its fold stays closed while a question
  is asked, so the markup cannot be in the body, and on Cube settings the
  summary's own guard (`keepOpen`, `cubes/Panel.tsx:189`) would cancel ⋯'s
  opening (Block 12).
  The heads of Providers, Roles and Integrations are flex rows
  (`.panel > summary`, `style.css:1103`); a server backup's and a Cube's are
  grids with a cell for ⋯ and for the pill (`style.css:889`, `:799`).
  A row that Yes removes needs a place for the focus: the next row's ⋯ or
  the section's title (`DeleteQuestion`, `ask.row`).
- **The ⋯'s look.**
  `Dots` gives the details the classes `menu dots` and the place's;
  nothing styles `.dots` itself.
  `.menu summary` (`style.css:1212`) has no fill, a transparent 1 px border
  and, hovered or open, `border-color: var(--line)` and `background:
  var(--card)` (`:1223`), the rule the ☰, the 👤, the pickers and the
  problems pill share.
  `--card-head` is the grey of every card's and tile's head (`.tile-head`,
  `style.css:1185`; `#eeeeea` and `#2a2a29` in the light and the dark set,
  `style.css:9`, `:36`, `:60`), set by each colour scheme (`theme.js`) and
  edited by the user's own, so a fill with the variable follows the scheme.
  On a room tile's head the ⋯ lies on that same grey: a fill alone would not
  show, a border does.
  `--card` is lighter than `--card-head` in the light set and darker in the
  dark one, so the old hover goes two ways.
- **Section titles have six looks, five of which Block 8 replaces:**

  | Where | Today |
  |---|---|
  | Sessions and keys | `span.muted.small` in `div.user-tokens-box`, `shared/tokens.tsx:605`, also in a user's panel |
  | Linked accounts, and a user's panel's "Sign-in through providers" | `span.muted.small` in `div.user-identities-box`, `shared/identities.tsx:307` |
  | On this device, What notifies you, Your devices | `h3.notify-group`, `notify/Notify.tsx:101,128,130`; `style.css:2729` |
  | Appearance | the first `span` of `div.col-group`, `prefs/Appearance.tsx:61`; `style.css:2618` |
  | Server backups: Backups, Targets, Keys | `h4.sb-group-title`, `style.css:871`, the rule of `.notify-group` again |
  | Integrations: waiting, found, and users inside a panel | a plain `h4`, `integrations/Integrations.tsx:353,442,449`; stays (D37-A) |

  The cards' own titles (`header.tile-head.section-head > h3 >
  button.section-fold > span.section-title`) are `h3` already, so the
  outline is flat and `h3.notify-group` is the precedent.
- **Folds today.**
  `Fold` (`src/shared/fold.tsx`) is the one `details`: the caller keeps
  `open` and hears of the user's own toggles only, which `test_parts_guard.py`
  relies on.
  It draws Change password (`id="me-password"`, `profile/Profile.tsx:158`)
  and Second factor (`id="me-factor"`, `profile/Factor.tsx:312`), with
  `cls=""`, styled by the two rules `#me-password summary` and
  `#me-factor summary` (`style.css:2459`, `:2462`), their state in
  `profile.passwordOpen` and `profile.factorOpen`, which sign-out resets and
  the addresses `#profile?password` and `#profile?factor` set.
  `cls="sys-sub"` already draws a plain fold with a chevron
  (`style.css:591`).
  New API key is no fold: its fields end `Tokens` (`shared/tokens.tsx:616-637`).
  A role's Capabilities is a `span.muted.small` and `div.role-caps`
  (`Choices` and `Meanwhile`) in `RoleForm` (`admin/Roles.tsx:121-125`);
  "Capabilities for every role" is another list, and stays.
- **What a fold must not hide.**
  The key just made is shown once (`div.user-key-box`, also New secret's
  "The new secret of key …"): a fold that closes over it after Create would
  hide the only copy.
  A role's set is part of its form (`form.track`, the unsaved dialog, the
  card's disk mark): closed, the changed switches and the "changed
  meanwhile" notice are out of sight.
- **The test kit.**
  `dots_button(at)` and `choose_dots(at, item)` (`tools/ui-test/helpers.py:1751`,
  `:1758`) take `at` to hold one `details.dots`; a user's panel holds its
  head's ⋯ and its token rows', so Block 13 needs a variant of them that looks
  at the container's own (`:scope >`).
  A kit change is listed in `docs/ui-testing.md`, section 1, and
  `tools/ui-test/README.md`, and the guards (`tools/ui-test/idioms/`,
  `tools/helpers/`) refuse a copy.
- **Where the plans meet.**
  AP MobileApp asks that a session changing the server page's shared code be
  told first: `src/chrome/`, `src/signin/`, `src/shared/`, `src/profile/`,
  `components.js` and `login.js`, and `app.js` or `src/shared/tokens.tsx`.
  The app's WebView shows My profile's Sessions and keys and Linked accounts,
  without the Link buttons.
  Blocks 8 to 12 change files in `src/shared/` and `src/profile/`; none
  changes `src/chrome/`, `src/signin/`, `components.js`, `login.js` or
  `app.js`.
  AP AppPages (v1.1 on `main`, its Block 1 merged as #688) owns the app's own
  pages, `connect.html`, `connect.js` and `connect.tsx`, and the app's server
  list; this plan plans none of it.
  Where its blocks meet files of these:
  - its Block 3 changes `popup.ts` and gives `Question` a `no` label and an
    option that gives the escape button the focus; Blocks 10 to 14 here
    use `Question` and change neither;
  - its Block 12 draws the shared `Dots` in the app, and Block 10 here
    moves `keepFold` into `shared/dots.tsx`: whoever merges second adapts;
  - `connect.html` loads `ui/style.css`, so Block 7's fill reaches the ⋯ the
    app gets from its Block 12;
  - its guard (AppPages D16-A, Block 2) fails the app's build where a part
    the app's bundle takes reads a global of the web page.
    The bundle holds `question`, `float`, `popup`, `icon`, `live` and `region`
    today (`connect.tsx`); its Blocks 5 to 12 add the password dialog, the
    fields, `Dropdown`, `MenuItem`, `VersionRow`, `TypedConfirm`, `Tabs`,
    `KvList` and, in Block 12, `Dots`.
    `fold`, `identities` and `tokens` are not among them, and a shared part
    written here reads no web-page global in any case.

  No other open branch touches these regions; `feat/apartments` and
  `feat/integration-heating-units` meet the language files and `docs/ui.md`
  alone.

## Implementation Plan

Each block is built by a Sonnet sub-agent on a branch from `origin/main`
(Block 4 on a branch from that of Blocks 2 and 3; Blocks 7 to 14 from the
branch "Build order and bases" names),
and an Opus sub-agent reviews its diff before the push.
Every block carries its texts in all six languages, its part of
`docs/ui.md`, and a CHANGELOG fragment.
Commits are signed, cite `AP Dropdowns v<X.Y>, Block <n>`, the revision
current when the block ran, and end with `Assisted-by:` alone.
Locally the new and changed UI test files run, in the four cases;
the whole suite is CI's.

Blocks 1 to 6 were five pull requests by this text and seven as merged,
below.
Blocks 7 to 14 are a pull request into `main` each, which the owner merges;
"Build order and bases" below says which branch each starts from.

### What Blocks 1 to 6 became

All six blocks are built and merged into `main`, on 2026-12-11, by seven
pull requests, where the text of Blocks 1 to 6 names five:

- Block 1 (#659), Blocks 2 and 3 (#661), Block 4 (#662), Block 5 (#676) and
  Block 6 (#678);
- and two follow-ups, "merge(Dropdowns/Block-4): A screen reader hears
  whether a confirmation warns or fails" (#685, D18-A) and
  "merge(Dropdowns/Block-6): The app's build makes its own bundle" (#684,
  D19-B).

Each block's diff was read by an Opus sub-agent before its pull request, and
every must-fix finding was fixed first.
Where the work differs from the blocks' text, which stays as it was written:

- **The merge order.**
  D16-C says Blocks 2 and 3 and Block 4 are merged together; #661 was merged
  before #662, on the owner's word.
- **The right edge, by the owner's `EXEC` on 2026-12-11.**
  Confirmations and the "Change" forms line up with their button's right
  edge.
  - `Float`, `ConfirmBox` and `Question` take `align`, `"right"` where not
    given; where the window lacks the room to the button's left, the box is
    moved right just far enough.
  - `popup.ts` keeps `"left"` for tips and for boxes placed by script that
    name none.
    A tip, or such a box, that does not fit is now moved just far enough to
    be inside, and no longer flipped to the button's other edge.
    Menus stay where the style sheet puts them.
- **Confirmation 29's focus.**
  Block 3 gave Cancel the focus there, replacing the wording of the retired
  AP CommonPasswords that made Try again the default.
  Block 4 makes Try again the default button again, with the focus as the
  question comes (D15-C), so that wording holds again and Block 3's sentence
  no longer does.
- **A question that opens late** takes the focus from no field the user has
  gone to: the default button gets it only where it is still on the button
  that asked, in the box, or where it was as the question was asked.
  The second click of a double click answers none.
  Block 4's text says neither.
- **A confirmation's kind is named** for a screen reader (D18-A), which
  Block 4's text does not say.
- **The app's bundle** is made by Gradle's `makeUi` at every build (D19-B),
  where Block 6's item 4 has CI build it.
  The What to test filter of `ci.yml` counts `src/connect.tsx`,
  `third_party/preact/` and `.github/actions/ui-bundle/` as the app's too,
  where Block 6 names `src/shared/` and `tools/uibundle/`; a review found
  the gap.

What is verified: every block's UI tests, in the four cases, in Chromium
alone; the box's accessible name, read from Chromium's accessibility tree.
The owner checked the new components in Firefox and in Chrome on Windows, and
in Chrome and Firefox on Android, on 2026-12-12 (D21).
Not verified: a real screen reader, and Safari (open point 1).

### Block 1: A room without a radiator or wall thermostat

Built and merged (#659).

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

Built and merged (#661).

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

Built and merged (#661); 29's focus is replaced by Block 4's.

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

Built and merged (#662); a kind is heard (#685, D18-A).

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

Built and merged (#676).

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

Built and merged (#678); item 4 is replaced by D19-B (#684).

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

### What every block of 7 to 14 carries

- **Texts** in all six languages (`i18n/<lang>.json`), each key beside the
  keys it belongs to, so that two blocks do not meet at the end of a file.
  A ⋯'s button is named after what it acts on, as `users.menuLabel`
  ("Actions of {label}") and `backup.menuLabel` are.
- **Tests**: the new and changed UI test files run locally, in the four
  cases (1100 and 390 px, English and German), and `make ui-check` where a
  part changes; the whole suite is CI's.
  The tests of the old buttons open the menu first (`choose_dots`), the items
  keeping their classes and ids so that the selectors stand.
  Each place that gets a ⋯ is held to the same checks:
  - ⋯, an item that asks, Escape: the focus is back on ⋯; Enter presses the
    action once, and a held-down Enter that opened the box presses nothing
    (Block 4);
  - a row or panel that goes while its menu is open, by a poll or a change
    from another browser, closes the box and leaves the focus on the next
    row's ⋯ or the section's title;
  - at 390 px the ⋯ keeps the top right of its head or row, and the page
    has no horizontal scroll;
  - a role without the capability of an item does not see it, and where it
    sees none there is no ⋯;
  - `test_parts_guard.py`: the ⋯, the folds and the titles are made once and
    updated in place, and its `REGIONS` open them.
- **Docs**: the rows of `docs/ui.md`, "How the page is built", that the
  block changes, the section of each place, and `docs/user-manual.md` and
  the `help.*` texts where they name a button that moved.
  A block does not retake `docs/screenshots/`, as Block 5 did not.
- **A CHANGELOG fragment**, `CHANGELOG.d/Changed/claude-dropdowns-block-<n>.md`,
  at most three lines, not reflowed.
- **Android**: a block that changes a file under `src/shared/` runs CI's
  Android job (`ci.yml`, `appfiles`).
  A shared part written or changed here reads no global of the web page, so
  that AppPages' guard passes if the app's bundle ever takes it.
- **The commit** cites `AP Dropdowns v1.3, Block <n>` and ends with
  `Assisted-by:` alone.

### Block 7: The ⋯ button's fill

Branches from the plan commit alone.
CSS only.

1. `style.css`: a rule for `.menu.dots > summary` with `background:
   var(--card-head)` and `border-color: var(--line)`, its 1 px border being
   there already, transparent (D30-A).
   It weighs the same as `.menu summary:hover, .menu[open] summary`
   (`style.css:1223`), (0,2,1), so it goes after that rule.
   The ☰, the 👤, the pickers and the problems pill, which share
   `.menu summary`, stay as they are.
2. One rule for the hover and the open state, a detail of the build and not
   the owner's decision: `.menu.dots > summary:hover, .menu.dots[open] >
   summary` with `background: color-mix(in srgb, var(--card-head) 85%,
   var(--fg))`, a step toward the foreground in the light set and in the
   dark, where `--card`, the generic rule's colour, is lighter than
   `--card-head` in the one and darker in the other.
   It weighs (0,3,1), more than the generic rule, so it wins wherever both
   match; the border stays `--line`.
3. The focus ring (`:1959`), the busy ring (`summary.busy::after`, `:1966`)
   and the server backup's `line-height` (`:894`) stay.
   The ⋯ is read against the fill in every built-in scheme of `theme.js`,
   light and dark, as the user's own schemes edit `--card-head` too.
4. Docs: the `Dots` row says the fill.

**Verification:** `test_dots.py`, in the four cases, as every block's tests
run: the ⋯'s computed fill is `--card-head` and its border 1 px `--line`, on a
key's row, on a Cube backup's and a server backup's, and on a room tile's
head, in the light and the dark set; hovered and open, its fill is the one
mix of `--card-head` and `--fg`, and differs from `--card-head`, in both
sets.
No part changes.

### Block 8: Section titles and one fold

Branches from the plan commit alone.
Changes `src/shared/` and `src/profile/`: "Who is told" below.

1. A shared title, in `src/shared/` (its name and file are the builder's,
   its row in `docs/ui.md`): an `h3` of one class, which is not
   `section-title`, the cards' own.
   It has the look of today's `.notify-group`: muted, 1 rem, weight 600, a
   line above and none above the first.
   Sessions and keys, `muted small` today, gets bigger by it.
   It takes the text, an `id`, and `end`, content at the right end of its
   row (a ⓘ, a ⋯).
   It takes `tabIndex={-1}`, so that it can be given the focus without being
   a stop of the Tab key: Blocks 10 to 13 leave the focus on a section's
   title where the row that held it goes.
2. It replaces:
   - Sessions and keys (`shared/tokens.tsx:605`, also in a user's panel and
     for an integration's user);
   - Linked accounts, and "Sign-in through providers" in a manager's Users
     panel (`shared/identities.tsx:307`);
   - On this device, What notifies you and Your devices
     (`notify/Notify.tsx:101,128,130`);
   - Appearance: `ColumnGroup` (`shared/column.tsx`) draws the title in its
     first cell and keeps the empty cell of the "only on this device"
     column;
   - Backups, Targets and Keys of the server backups (`h4.sb-group-title`).

   The rules `.notify-group`, `.sb-group-title` and
   `.col-group > span:first-child` go with them.
   Not replaced: the cards' own titles, `ColumnHead`, and the `h4`s of
   Integrations (waiting, found, users inside a panel), which head lists in a
   card and not the sections the owner named (D37-A); the pull request says
   so.
3. My profile's ⓘ of Sessions and keys (`help="profileTokens"`) moves from
   behind Create key to the title's `end`, its text under the title, so that
   Block 9's fold hides nothing the user needs.
4. A shared foldable (`Foldable` in `src/shared/fold.tsx`, its row in
   `docs/ui.md`): a `Fold` of one class that draws a plain fold with the
   chevron of `.sys-sub` (`style.css:591`, `:1113`) and a muted summary of
   0.9 rem, which the two id rules `#me-password summary` and
   `#me-factor summary` (`style.css:2459`, `:2462`) draw today.
5. Change password and Second factor draw it.
   Their ids stay (`me-password`, `me-password-title`, `me-factor`,
   `me-factor-title`), and so do `profile.passwordOpen`, `profile.factorOpen`,
   the addresses `#profile?password` and `#profile?factor`, and
   `focusForm(PASSWORD_FORM)`, which tests and links use.
6. "Second factor" becomes "Second factor (2FA)" (`factor.title`), in the six
   languages: "Zweiter Faktor (2FA)", "Second facteur (2FA)", "Secondo fattore
   (2FA)", "Tweede factor (2FA)" and "Drugi składnik (2FA)".
   No test reads the text.

**Verification:** a new `test_group_title.py`: each title is an `h3` of the
class and of one size and weight, in My profile (and a user's panel, and an
integration's user), Notifications, My settings' Appearance and Maintenance's
Server backups; Appearance's title leaves the empty cell empty; the ⓘ of
Sessions and keys opens its text; the foldable opens and closes by a click
and by the address, keeps its state when data comes in, and has the chevron;
the summary reads "Second factor (2FA)"; the title takes the focus by script
(`focus()` gives it the focus) and is not a stop of the Tab key.
Changed with the ids kept, found by `grep`: `test_second_factor.py`,
`test_password_rule.py`, `test_password_eye.py`, `test_password_names.py`,
`test_parts_guard.py` (`#me-factor-title`, `#me-password`),
`test_personal_updates.py`, `test_users.py`, `test_profile_help.py`.
`make ui-check`.

### Block 9: New API key and Capabilities are folds

Branches from Block 8's branch: it uses the foldable and the title's `end`,
and changes `shared/tokens.tsx`, which Block 8 changes.
Changes `src/shared/tokens.tsx`: "Who is told" below.

1. New API key (`Tokens`, `src/shared/tokens.tsx`, not for an integration's
   user, `listOnly`) moves to the top of Sessions and keys, under the
   title, as a closed `Foldable` whose summary is `users.newKey`
   ("New API key", the owner's words).
   Its fields (the label, Keep while unused, Ends, Only from, Manages) and
   Create key are inside; the list follows the fold (D31-A).
   `users.newKey` is the label of the key's label field today
   (`tokens.tsx:620`), so that field takes a new key, `users.keyPurpose`,
   in the six languages, the placeholder `users.keyLabel` ("what the key is
   for") staying: "Purpose", "Zweck", "Usage", "Scopo", "Doel",
   "Przeznaczenie", or better words of the builder's.
   No test reads the label's text.
2. The box of the key just made, shown once (`div.user-key-box`, also New
   secret's "The new secret of key …"), stays above the fold, outside it.
   Create closes the fold again once a key is made, and gives the focus to
   the box's Copy, since the button that had it is gone with the fold;
   a refusal leaves the fold open with what was typed.
3. The fold's open state is live and outlives a redraw,
   as `profile.passwordOpen` does, and is reset at sign-out;
   it is kept per user (a user's panel holds one for each).
   What is typed stays the part's own state.
4. A role's Capabilities (`RoleForm`, `src/admin/Roles.tsx:121-125`) is a
   closed `Foldable`: the label, the `Choices` grid and `Meanwhile` are its
   body, its summary the label with how many capabilities the role holds
   (a new plural key, D32-A).
   The owner role has it too, closed.
   `NewRole` keeps its grid as it is (D38-A): its set is what the form is
   for.
5. It opens by itself where the role's draft of the set differs from the
   stored one, and where the unsaved dialog or `openRole`
   (`Roles.tsx:46`) opens the role.
   The state is live, per role beside `roleUI`'s `open`, reset at sign-out.
   "Capabilities for every role" is another list and stays.

**Verification:** a new `test_folds.py`:

- New API key: closed, at the top, in My profile and in a user's panel, none
  for an integration's user; Create makes a key, which shows once above the
  fold, with the fold closed and the focus on Copy; New secret shows its box
  there too; a refusal keeps the fold open and what was typed;
- Capabilities: closed with the count; a switch changed opens it, a Reset
  does not close it; the unsaved dialog and `openRole` open it; a change made
  meanwhile on the server shows its notice inside the open fold.

Changed, found by `grep`: `test_users.py` (about 32 lines on the fields of
New API key and `.cap-grid`), `test_admin_updates.py`, `test_settings.py`,
`test_personal_updates.py`, `test_second_factor.py`, `test_system_layout.py`,
`test_sign_in_resend.py` open the fold first (`open_fold`);
`test_parts_guard.py` types into every field shown, which a closed fold's
are not.
`make ui-check`.

### Block 10: ⋯ in the head of Providers, Roles and Integrations

Branches from Block 9's branch: Roles is changed by both, and Providers, done
first, sets the pattern for Roles, Integrations, Block 12 and Block 13.
The order inside the block is Providers, Roles, Integrations.

1. The head's ⋯, as the server backup's is (the pattern of "A ⋯ in a fold's
   head"):
   - `FoldHead` takes a `menu`, and one class draws the head as the server
     backup's grid does (`style.css:889-894`): the chevron, the name and
     badges that wrap, ⋯ top right at 390 px as well;
   - `keepFold` goes from `serverbackups/Backups.tsx` to `src/shared/dots.tsx`,
     taking the menu's selector, and the server backups use it.
2. Providers (`admin/Providers.tsx`): Remove (`.remove-provider`) goes into ⋯.
   `ask` and its `held` move from `ProviderForm` to `ProviderPanel`; the item
   opens the fold (`ui.open = true`) and asks, the question floating from ⋯
   with its markup in the body.
   While it sends, the form's Save and Reset are held.
   After Yes the panel is gone: the focus goes to the next panel's ⋯ or the
   Adder.
   The footer keeps Reset and Save.
3. Roles (`admin/Roles.tsx`; D25-A): Disable or Enable (`.disable-role`) and
   Remove (`.remove-role`) go into ⋯, in that order.
   - The owner role has no ⋯; a built-in role, or one with users, has no
     Remove, as today; these conditions are in the markup, and Disable is
     gated by `can("roles.disable")`, not by `needs-roles-disable`.
   - Disable asks, as a warning, where the role has users, saying that they
     are refused until it is enabled again (`roles.disableConfirm`, new);
     Enable never asks.
   - SecondFactor's confirmation (`useAffected`, who would need a factor) and
     the 409 dialog stay as they are; the box floats from ⋯, `sent.current`
     naming the item and `useAffected`'s getter giving ⋯'s button.
   - `ask`, `affected` and `sent` move from `RoleForm` to `RolePanel`; Save
     still sends through `affected.send`.
4. Integrations (`integrations/Integrations.tsx`; D24-A): Revoke
   (`.revoke-integration`) goes into ⋯ in the panel's head, asking as today,
   the integration staying listed, disabled; ⋯ turns while it sends.
   The item opens the fold, since the question's markup is in the body; a
   fold opened from code does not run `onToggle`
   (`Integrations.tsx:313-317`), which reads the panel's users
   (`loadDetails`, a failure said through `msgIn`), so the panel's opening
   becomes one function that `onToggle` and the item both call, and the
   users are read as they are by a click.
   The `actions` row of Revoke goes.
   Refuse stays beside Approve in a request's panel; Accept the new
   installation, Register, Enabled and each user's Link stay where they are.

**Verification:** a new `test_head_dots.py`: ⋯ at the right of each head,
top right at 390 px; Providers: Remove opens the fold, asks, sends nothing
at Cancel, and the focus goes on after Yes; Roles: the owner role has no ⋯, a
built-in role holds Disable alone, Disable asks for a role with users and
not for one without, Enable never, and SecondFactor's question floats from
⋯ (a role that makes users need a factor); a role without `roles.disable`
and with nothing else has no ⋯; Integrations: Revoke asks and the panel stays
listed, Refuse and Approve unchanged; Revoke from a closed panel opens it
and reads its users.
Changed, found by `grep`: `test_admin_updates.py` (`remove-provider`,
`remove-role` through `remove_question`), `test_integrations.py`
(`revoke-integration`), `test_second_factor.py` and `test_users.py`, which
drive the roles' forms, `test_parts_guard.py`.
No test presses Disable or Enable today.
`make ui-check`.

### Block 11: ⋯ on Linked accounts, Your devices and Appearance

Branches from Block 8's branch: it needs the title's `end` and
`ColumnGroup`'s, and changes `identities.tsx`, `Notify.tsx` and
`Appearance.tsx`, which Blocks 9 and 10 do not; it runs beside them.
Changes `src/shared/` and `src/profile/`: "Who is told" below.

1. Linked accounts (`shared/identities.tsx`, `Row`; D26-A), in My profile and
   in a manager's Users panel: the row's buttons (`.identity-buttons`) are a ⋯
   at the right end of its first line, holding, in this order:
   - Change… (`.change-identity`), only where the caller gives `changes` and
     for an identity no sign-in used yet: its form floats from ⋯, which
     `changeRef` becomes; it closes by Cancel, a tap outside or Escape, no
     second press of the button any more; Remove is off while it saves;
   - Link {name} again (`profile.linkAgain`, `data-provider`), where the
     caller gives a link (My profile's, not in the app), the identity is
     bound and its provider enabled; it turns while the page navigates
     away (`startLink`); a provider with two bound identities shows it on
     both, one call;
   - Remove (`.remove-identity`), last, asking as it does today.

   The line `Details` after the row stays.
2. `LinkButtons` (`profile/Profile.tsx:212`) keeps "Link {name}" for a
   provider with no bound account, below the list.
   The group's ⓘ (`profileLinked`) is in the title's `end` always (D36-A), so
   that it does not move when the last provider is linked, and the app, which
   has no buttons, has it in the same place.
   D26-A's own wording, D36-B, leaves it after the buttons while there are
   some and moves it to the title where none is.
3. Your devices (`notify/Notify.tsx`, `Device`): Remove is a ⋯ at the right
   end of the name line, one item, no question (D12-A, unchanged); ⋯ turns
   while it runs.
   The row goes after the read; the focus goes to the next device's ⋯ or the
   section's title.
   Removing this browser's own device still ends its subscription
   (`removeDevice`, `notify/send.ts:289`).
4. Appearance (`prefs/Appearance.tsx`; D27-A): a ⋯ at the right end of the
   title row, in the first cell, not in the empty cell of the "only on this
   device" column (`ColumnGroup` takes it through the title's `end`):
   - Customise… (`#scheme-customise`), which toggles the editor: while it is
     open the item reads "Close the editor" (a new key) and carries
     `aria-current`, a menu item having no `aria-expanded`;
   - Export (`#scheme-export`);
   - Import… (`#scheme-import`): the `FileButton`'s input (`#scheme-file`)
     stays in the page outside the menu's list, which is `display:none` while
     closed, and the item's click opens the file choice, the menu closed and
     ⋯ holding the focus first.

   The last row (`DevRow last`, `div.scheme-actions`) goes, the preview row
   of `iconFactor` becoming `last` for the column's rounded foot
   (`.col-last`, `style.css:2617`).
   The editor's Reset, Delete, Close and Save as stay.
   `help.scheme` names the three: still true.

**Verification:** `test_dots.py` gains the rows of Linked accounts (in My
profile and in a manager's panel) and of Your devices, and Appearance's ⋯ in
the first cell; the file choice opens from Import… in Chromium (a Playwright
file chooser).
Changed, found by `grep`: `test_admin_updates.py` (`remove-identity`,
`change-identity`: Remove off while Change saves, the focus back on ⋯),
`test_oidc.py` (`change-identity`, and `#profile-identities
button[data-provider]` at lines 326 and 352 to 355, the "Link again" text),
`test_personal_updates.py` (no Link in the app; customise, import),
`test_users.py` (Link offered or not), `test_notifications.py`,
`test_appearance.py` (customise, export, import), `test_parts_guard.py`,
`test_sign_in_resend.py`.
Docs besides the common ones: the "Linked accounts" bullet of My profile, the
`Identities`, `ColumnGroup` and `FileButton` rows, `help.profileLinked`,
`docs/oidc.md`.
`make ui-check`.

### Block 12: A Cube's actions in a ⋯ in its head

Branches from Block 10's branch, for the head pattern, `keepFold` and the
grid class it makes; no file in common with Block 11.
Built last of the first group (D34-A): it is large, about 74 lines of tests
in 15 files (counted under "Verification").
Changes `src/shared/`: `repair.tsx` by one export, and `dots.tsx`, which
Block 10 already changes.

1. One ⋯ in `Head` (`cubes/Panel.tsx`), in a cell left of the problems pill
   (`span.cube-pill`), on Cube settings and in the Cubes list alike.
   Its items, each gated by `can()` in the markup and by the conditions the
   button had:
   - Pair a device (`.pair-open`, `can("pair")`);
   - Set the clocks (`.cube-clock-btn`, `can("cubes")`);
   - Refresh the Cube (`.cube-refresh-btn`, `can("restart")`);
   - Repair… (`.repair-open`, `can("repair")`);
   - a separator, drawn where both groups hold an item;
   - Reboot the Cube (`.cube-reboot-btn`, `can("cubes.reboot")`);
   - Remove (`.remove-cube`, `can("cubes")`, only where the Cube's settings
     can be changed).
2. State shows on the items: Pair a device is off while its form or a run
   shows; Refresh turns until the answer; Repair… carries `aria-current`
   while its box is open and toggles it as `RepairButton` does, through
   `toggleRepair`, already exported.
   Whether a scope's box is open is a private signal of `repair.tsx`
   (`boxes`), so that file gains one export, `repairOpen(scope)`, which
   `RepairButton` uses too; nothing else in it changes, and the device rows'
   and rooms' `RepairButton` stay as they are.
3. Pair a device and Repair… open the fold (`cubeUI.of(serial).open`, and
   the loads of a Cube newly opened) and their box in the body: the pairing
   form, the run's countdown and Stop, the devices that joined
   (`.cube-pairing`, which keeps `needs-pair`) and the repairs box
   (`.cube-repair-area`, which keeps `needs-repair`).
   Pair a device's item opens the form and puts the focus into the time
   field: the part's `focus` ref (`Pairing.tsx:62`) goes into the flow's
   state, since the item is no longer in the part.
   With the button gone, the focus needs a place where the area closes, and
   it goes to ⋯, where it was in what closes: after the form's Cancel, after
   Stop, after a run that ends where it was on Stop, and after the repairs
   box's Close (`repair-close`, which calls `toggleRepair`: the Cube's side
   watches `repairOpen` go false while the focus is lost to the page).
4. The questions of Set the clocks, Reboot and Remove float from ⋯ (D28-A).
   A closed `details` does not draw its body, so their markup is not in the
   body: it is drawn in the head, beside ⋯, and the three `useAsk`s share
   ⋯'s button as their `ref`.
   What each click then does to the fold:
   - `keepPanel` (`Panel.tsx:145`) is the problems list's own `onClick`, not a
     guard of the head, and stays as it is.
   - In the Cubes list the head is the fold's `summary` and has no guard: a
     click on ⋯'s own button toggles ⋯ alone, but one on its box's text,
     padding or separator, or on a question's text, would fold the Cube.
     `Dots` takes Block 10's shared `keepFold` as its `onClick`, and a
     question's markup sits in an element with the same guard.
   - On Cube settings (`page`) the summary's `keepOpen` (`Panel.tsx:189`)
     prevents the default of every click outside `.cube-pill`, which would
     cancel ⋯'s own opening: it lets `.dots` through too, and `keepFold` of
     `Dots` keeps its box's clicks from the summary; a question's click needs
     no exemption there, `keepOpen` only keeping the panel open.
   The Cube's fold in the list stays closed while a question is asked.
   After Remove's Yes the panel is gone: the focus goes to the next Cube's ⋯
   or the card's title (Block 8's title takes it).
5. `div.cube-actions` of the body goes: `Actions.tsx` is split into the ⋯'s
   items and questions (drawn by `Head`) and what stays in the body.
   Layout, in `style.css`:
   - the head's grid (`:799-806`) gets a cell, chevron, name, ⋯, pill;
   - the three `.cube-page` overrides that name columns change with it:
     the head's `grid-template-columns` (`:820`), `.cube-page .cube-head-who`
     (`:833`) and `.cube-page .cube-pill` (`:834`), ⋯ taking column 2 and the
     pill column 3 on Cube settings; the badges' row (`:835`, `1 / -1`) and
     the narrow layout keep their place: at 390 px ⋯ and the pill stay top
     right;
   - the rules of the row go (`:837-841`: the flex row, the
     `display: contents` of `.cube-pairing`, `.cube-refresh`, `.cube-reboot`,
     `.cube-repair-area` and `.cube-repair`, and the `order` and `flex-basis`
     of the pairing's parts and of the repairs box);
   - `.cube-pairing` and `.cube-repair-area` go into one element of the body,
     which takes the grid area `actions` (`:789`, `:844`, `:845`) and the
     row's `border-top` and `padding-top`, and is drawn only while the
     pairing shows a form, a run, a message or a device, or the repairs box
     is open, so that no empty row stays under the facts and the form.
6. The Repair… button of a device row (`RepairButton`, in rooms) is
   untouched here.

**Verification:** a new `test_cube_menu.py`, on both pages: the items in
their order for a role that holds all, and for roles holding some (a role
with only `pair`, one with `restart` and `repair`); no ⋯ and no lone
separator where a role holds none; the three questions float from ⋯ with the
list's fold closed, nothing folds by a click in them or in ⋯'s box, and
Escape gives ⋯ the focus; on Cube settings ⋯ opens at a click; Pair a device
opens the fold, the form and the time field, and the focus is on ⋯ after
Cancel and after Stop; Repair… opens its box, marks the item, and the focus
is on ⋯ after Close; Refresh turns.
`test_float.py` and `test_question.py`, which assert where the question floats
and that opening it moves no button, are rewritten, not renamed.
Changed, found by `grep`:
`test_cube_clock.py`, `test_cube_page.py`, `test_cube_updates.py`,
`test_cubes.py`, `test_pairing.py`, `test_pairing_updates.py`,
`test_parts_guard.py` (lines 517, 529, 562), `test_refresh_now.py`,
`test_repair.py`, `test_repair_updates.py`, `test_sign_out_late.py`,
`test_system_layout.py` and `test_wakeup.py`.
`test_reboot.py` is the host's reboot and is not among them.
The count: `grep -rn -E` of the six classes (`pair-open`, `cube-clock-btn`,
`cube-refresh-btn`, `cube-reboot-btn`, `repair-open`, `remove-cube`) over
`tools/ui-test/*.py` finds 62 lines in 15 files (adding up each class's
lines gives 89, which counts a line with two classes twice); the
container's classes (`cube-actions`, `cube-pairing`, `cube-repair-area`,
`cube-repair`) add 21 more lines in the same files, 83 in all, of which 9
are a device's `.repair-open` and stay: about 74 lines change.
Docs besides the common ones: Cube settings, Cubes, and the Cubes region's
prose about `Actions.tsx`.
`make ui-check`.

### Block 13: ⋯ on more lists

Planned in this revision (D33-F) and not built until the owner's `EXEC`.
It branches from `main` once Blocks 10 and 12 are merged: it takes their
head pattern and the Repair… item, and the device rows share `RepairButton`
with Block 12.
Its first step is to read the list again against that tree.

1. Users (`admin/Users.tsx`): a ⋯ in the user's panel head with Remove user
   (`.remove-user`), Reset second factor (`.reset-second`, its question
   holding the choice of the keys), Make a one-time code (`.make-code`, which
   asks only where a good one exists), Use a code instead of the password
   (`.code-instead`) and Remove the password (`.remove-password`, an
   integration's user), each by the conditions it has now and each asking as
   now.
   The five `useAsk`s go up from `UserForm` to the panel.
   The panel then holds two kinds of ⋯, the head's and its token rows':
   `dots_button` and `choose_dots` get a variant that looks at the
   container's own (`:scope >`), listed in the kit's index.
2. The server backups' targets (`serverbackups/Targets.tsx`): Test
   (`.sb-target-test`, off while the form holds changes, the "save first"
   line staying and described by it) and Remove, which asks; Trust host key,
   the primary button of its notice, stays.
3. The server backups' keys (`serverbackups/Keys.tsx`): Remove, owner only,
   asks; Confirm, the primary button of a pending key, stays.
4. The rows of the devices without a room (`rooms/Unlisted.tsx`): Put into a
   room…, Remove from the Cube (asks) and Repair….
5. Room settings → Devices (`rooms/ConfigDevices.tsx`): Remove from the Cube,
   which asks, leaves the form's footer for a ⋯ in the device's head; Reset
   and Send stay.
6. The device rows of a room tile (`rooms/Devices.tsx`, `div.device-actions`):
   New batteries where offered, Lock or Unlock for an RT or a WT (the row
   shows no state, the badge does, and it is not used daily) and Repair….
7. Every item keeps its class; every ⋯ is gated by `can()` in the markup and
   asks where its button did; the rest of "What every block of 7 to 14
   carries" holds.

**Verification:** a new test file per area is the builder's call; the old
tests are found by `grep` of `remove-user`, `reset-second`, `make-code`,
`code-instead`, `remove-password`, `sb-target-test`, `sb-target-remove`,
`sb-key-remove`, `put-open`, `remove-device`, `device-actions`,
`device-lock` and the new-batteries button, among them `test_users.py`,
`test_second_factor.py`, `test_admin_updates.py`,
`test_server_backup_targets.py`, `test_pairing.py`, `test_room_unset.py` and
`test_question.py`.
`make ui-check`.

### Block 14: A Cube restore asks before it sends

Branches from the plan commit alone: besides texts, tests and docs only
`src/backups/Backups.tsx` changes, and no file under `src/shared/` (D35-A),
so CI's Android job does not run for it.

The restore does not ask anywhere today.
Restore… of a stored backup (`planStored`) and Restore from file…
(`planFile`) both show the plan in `PlanBox` (`backups/Backups.tsx:107`):
the steps, the notes and the cost, and a Send, a `BusyButton` that calls
`sendRestore` at once.
`sendRestore` (`backups/store.ts:292`) sets `run` before it sends, and
`PlanBox` draws Send and Cancel only while there is no `run` (`:153`,
`:154`): a button that asks from Send would go with the request, and its
question with it.
A refusal sets `run` back to null, says `restore.refused` and leaves the
plan as it was.
The server backups' restore has a dialog of its own ("Restore now?",
`serverbackups/Restore.tsx`), which stays.

1. `PlanBox` takes a `useAsk<HTMLButtonElement>()`, and Send is the button
   that asks: `ref={ask.ref}`, `onClick={ask.ask}`, its label
   `tn("restore.send", n)` as today, off while a question or its request is
   out.
   It is drawn while there is no `run` or `ask.sending.busy`, so that it is
   still in the page as `sendRestore` sets `run`: a box whose button has
   gone is closed with it (`place()` of `popup.ts`), and the rule that only a
   sign-out closes a box while Yes is sent would not hold.
   Cancel stays under `!run`.
2. `{ask.asking && <Question kind="warning" … />}` beside Send, for a plan
   of a stored backup and of a file alike: Yes is `tn("restore.send", n)`
   again, and `onYes` awaits `sendRestore(place, serial)`, then
   `ask.done()`.
   The text is a new key, in six languages: that it sends n commands, and
   what they change, the Cube's settings becoming the backup's (or the
   file's).
   It does not repeat `restore.cost`, which the box shows under the steps;
   it may say that the Cube's configuration from before is kept first as a
   backup (`before_restore`, `docs/api-v1.md`, "Backups").
3. The focus goes to elements that take it already, so nothing under
   `src/shared/` changes (`ResultLine` takes no `ref` or `tabIndex`):
   - Cancel, Escape: `ask.done` gives it back to Send;
   - Yes, accepted: `run` stays set and Send goes, so `ask.done` finds its
     button gone and gives the focus to `ask.row`, which the plan's title
     (`p.restore-title`) takes as its `ref`: `useAsk` holds it tabindex
     -1 while it has the focus;
   - Yes, refused: `run` is null again, Send is back and takes the focus,
     the plan and the line `restore.refused` as they were.
4. `docs/ui.md`: the Cube backups text ("sends nothing until Send N
   commands") and the table of "Questions before an action".

**Verification:** `test_backup.py` (line 83, Send is the last
`.restore-actions` button) and `test_admin_updates.py` (lines 1228 and 1265,
`.restore-plan .restore-actions button.primary`): Send asks, in the Cube
settings' box and in Maintenance's alike (`place`); Cancel, Escape and a
click outside send no request and give Send the focus; Yes sends it once,
and Enter on it presses it once; Send stays in the page while Yes is sent;
once the request is accepted the focus is on the plan's title; a refused
restore (a stubbed error) leaves the plan, says `restore.refused` and gives
Send the focus; a file's plan asks too.
The tests that press Send now press Yes after it.
`make ui-check`.

### Build order and bases

D34-A fixes the order of the first group.
Each branch carries the commit of this revision as an ancestor: it rides
with the first block's pull request and is not pushed alone.

| Block | Branches from | Why |
|---|---|---|
| 7 | the plan commit | CSS only; meets the others in `style.css` alone |
| 8 | the plan commit | shared parts no other block changes first; meets 7 in `style.css` |
| 9 | Block 8 | uses its foldable and title, and changes `shared/tokens.tsx`, which 8 changes |
| 10 | Block 9 | Roles is changed by both; Providers sets the head pattern |
| 11 | Block 8 | needs the title's `end`; its files (`identities.tsx`, `Notify.tsx`, `Appearance.tsx`) are none of 9's or 10's, so it runs beside them |
| 12 | Block 10 | uses its head pattern, `keepFold` and grid class; no file in common with 11 |
| 13 | `main`, once 10 and 12 are merged | planned; takes their pattern and the Repair… item |
| 14 | the plan commit | `backups/Backups.tsx` alone; independent, small |

- The order of merging is the order of D34-A: 7 and 8, then 9, 10, 11, 12;
  Block 14 at any time, and Block 13 when the owner says `EXEC`.
- Blocks 7, 8 and 14 start together; 9 and 11 start when 8 is built, 10 when
  9 is, and 12 when 10 is.
- A branch merges `origin/main` before its pull request (merge, never
  rebase a stack), and so does one whose base has merged.
  The files that blocks meet are `style.css`, the six language files,
  `docs/ui.md`, `tools/ui-test/README.md` and these test files, by the
  blocks that change them:
  - `test_parts_guard.py`: 8 to 12, and 13;
  - `test_users.py`: 8 to 11, and 13;
  - `test_admin_updates.py`: 9, 10 and 11, and 13;
  - `test_second_factor.py`: 8, 9 and 10, and 13;
  - `test_personal_updates.py`: 8, 9 and 11;
  - `test_sign_in_resend.py`: 9 and 11;
  - `test_dots.py`: 7 and 11;
  - `test_question.py`: 12 and 13.

  Whoever merges second adapts them.
- A reviewer reads each diff before its push, as for Blocks 1 to 6.

### Who is told

The orchestrating session tells both sessions once this revision is
committed, before Block 7 starts, and nothing per block after that; no reply
is expected.

- Session "MobileApp, Block 8".
  Its plan asks that a session changing the server page's shared code is
  told first: `src/chrome/`, `src/signin/`, `src/shared/`, `src/profile/`,
  `components.js` and `login.js`, and `app.js` or `src/shared/tokens.tsx`.
  Blocks 8 to 12 change files under `src/shared/`; Blocks 8 and 11 change
  `src/profile/`; Blocks 8 and 9 change `src/shared/tokens.tsx`; no block
  changes `src/chrome/`, `src/signin/`, `components.js`, `login.js` or
  `app.js`.
- The AppPages session, of what its plan and this one share:
  - Block 7's fill reaches the ⋯ its Block 12 draws, since `connect.html`
    loads `ui/style.css`;
  - Block 10 here and its Block 12 both change `shared/dots.tsx` (Block 10
    moves `keepFold` into it): whoever merges second adapts;
  - the other shared files its blocks change (`popup.ts`, `question.tsx`,
    `menu.tsx`, `tabs.tsx`) are none of this plan's blocks'; `Question` is
    used by Blocks 12 and 14 as it is.

### The app's pages, handed on

The app's own pages (`connect.html`, `connect.js`, `connect.tsx`) and the
app's server list are AP AppPages' (v1.1 on `main`; its Block 1, the
fingerprint's copy, merged as #688).
Nothing in Blocks 7 to 14 plans or changes them, and nothing is left for
this plan to do.

## Open points

Each is settled as fix, carry or drop before the plan retires; there is no
retirement while one is open.

1. **The checks on real browsers and devices** (D21, settled in part).
   The owner checked the new components in Firefox and in Chrome on Windows,
   and in Chrome and Firefox on Android, on 2026-12-12.
   Not checked: a real screen reader, and Safari.
   Recommended: carry them until the owner has them to hand; no block waits
   on them.
2. **The first nightly's app job** with D19-B's version, which has no bundle
   step of its own (D22, open).
   The job ran in the nightly of 2026-12-11, which started before #684
   merged, with Block 6's first version, which had one, and succeeded.
   Its failure fails no release (`continue-on-error`).
3. **The app's own pages**, with the app's server list: carried to AP
   AppPages (v1.1 on `main`); settled, and nothing for this plan to do.
4. **D36 to D38**, put to the owner with this revision: each is built as its
   recommended option, A, unless the owner says otherwise, and is settled
   when the owner answers.

## Proposed commit messages

- The plan: `chore(aps): +Dropdowns v1.3`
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
- Block 7: `feat(ui): The ⋯ button is filled with the grey of the section
  heads`
- Block 8: `feat(ui): Section titles are one heading, and Change password and
  Second factor (2FA) share a fold`
- Block 9: `feat(ui): New API key and a role's Capabilities are folds`
- Block 10: `feat(ui): Remove, Disable and Revoke of a provider, a role and an
  integration are in a ⋯ in its head`
- Block 11: `feat(ui): A linked account's, a device's and Appearance's buttons
  are in a ⋯ menu`
- Block 12: `feat(ui): A Cube's actions are in a ⋯ menu in its head`
- Block 13: `feat(ui): Users, backup targets and keys, and device rows have
  their buttons in a ⋯ menu`
- Block 14: `feat(ui): A Cube's restore asks before it sends its commands`

The messages of Blocks 8, 9 and 11 are for the recommended options of D36 to
D38; another answer changes their words.
Pull request titles: `merge(Dropdowns/Block-<n>): <headline>`.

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
- v1.3 (2026-12-12): by `PLAN++`, with D17-A to D19-B (2026-12-11, from the
  NOTE), D20 to D35 and D36 to D38 (D22 and D36 to D38 open, D36 to D38 built
  as their recommended option unless the owner says otherwise);
  reviewed by an Opus sub-agent before its commit, and its findings worked
  in; NOTE Dropdowns v1.2: built and merged,
  D17-A to D19-B decided, folded in, its file not carried; Blocks 1 to 6 are
  built and merged, what differed in the build and what is verified are in
  "What Blocks 1 to 6 became"; Blocks 7 to 14 added, the ⋯'s fill, section
  titles and one fold, New API key and Capabilities folds, the ⋯ of the
  heads of Providers, Roles and Integrations, of Linked accounts, Your
  devices and Appearance, of the Cube's actions, of more lists (Block 13,
  planned, built on `EXEC`), and a Cube restore that asks; the app's own
  pages and its server list are AP AppPages'; open points added.
