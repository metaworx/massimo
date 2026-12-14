# AP Dropdowns v1.7: One floating box everywhere

## TL;DR

Menus, confirmations and the "Change" forms of the web UI are one box that
floats from its button, and the buttons of lists are in ⋯ menus: Blocks 1 to
19, merged.
v1.7 takes the password box out of the browser's top layer, so that a password
manager works in it (Block 20), and finishes Key only and the dice (Block 21).

- password box: `showModal()` → a fixed box with its own backdrop, the page
  behind it `inert` (D66-A); the top layer, not `inert`, is what stopped the
  password manager's icon and list
- dice → presses the eye, the pair is shown (D62-A); Key only → a warning
  first (D63-B) and the reset's finding where it takes a factor (D64-A);
  Linked accounts' "?" explains what they are (D36-A)
- answered: D36-A, D37-C (and a carried "AP UI cleanup & consistency"),
  D38-A; merged: D60-A (#727), D61-A (in #722)
- AP SecondFactor: one correction line once Block 21 merges (D64-A)
- open: D22, D65 (the app's WebView, on the phone, with Block 20 built)

### Blocks

1. A room without a radiator or wall thermostat (built, #659)
2. The floating box, and the menus on it (built, #661)
3. Confirmations and the "Change" forms (built, #661)
4. Kinds of confirmations and of buttons (built, #662, #685)
5. The ⋯ menu, on sessions, keys and Cube backups (built, #676)
6. The components in the app (built, #678, #684)
7. The ⋯ button's fill (built, #691)
8. Section titles and one fold (built, #696)
9. New API key and Capabilities are folds (built, #697)
10. ⋯ in the head of Providers, Roles and Integrations (built, #699)
11. ⋯ on Linked accounts, Your devices and Appearance (built, #698, #711)
12. A Cube's actions in a ⋯ in its head (built, #700, #712)
13. ⋯ on more lists: Users, backup targets and keys, device rows (built, #707)
14. A Cube restore asks before it sends (built, #692)
15. A Cube head's problem pile wraps beside its name (built, #721)
16. The password field's look, and the password box's text (built, #719)
17. Reset password…, Key only, Add user with the pair, Reset 2FA… and
    Prepare 2FA… (built, #722)
18. The card menu: Add a user…, Add a role…, Add a provider…, Look again
    (built, #720)
19. A list row's head is one shared part (built, #723)
20. The password box leaves the browser's top layer
21. The dice shows the pair, Key only asks first and writes its finding, and
    Linked accounts' help says what they are

Blocks 1 to 19 are built and merged.
Blocks 20 and 21 are one pull request each ("Build order and bases").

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
were put open then and are answered below (2026-12-13).

On 2026-12-12, with Blocks 7 to 14 merged, a further round, in short:

- the ⋯ the right-most item of every head and row: the Cube's head and
  Appearance's title row were the two places it was not (D27-B, D28-B, built
  and merged);
- on a phone the Cube head's problem pile takes about 80 px beside the 35 px
  ⋯, and the name's column shrinks to about 130 px; an `orientation` for the
  pile was proposed, then a device row's badges were shown, which "shift on a
  line of their own if they don't fit between the name and the menu button",
  and that is what the owner wants (D39-E);
- Change password and Second factor (2FA) are in My profile only; System
  settings → Users has an always-open password field in a user's form and no
  2FA section: "set password should go into the user's menu, like creating an
  OTP, and be removed from the user's form" (D41-D, D42-A);
- a "create-password" part, the select Signs in with and the new password
  typed twice with one eye, for Add user and for a new Reset password… box in
  the menu, which replaces One-time code instead of password and the planned
  Set password… (D44-A);
- the administrator's own password entered within the last 5 minutes before
  such a change, which holds already (D44-A);
- Add a user, Add a role, Add a provider and Look again in a menu ⋯ in the
  card's head where the "?" is, the "?" left of it; a section card is static
  markup and no component, and a Card component is for later, only if AppPages
  asks (D45-C);
- plainer titles and items: Show password button, Password sign-in, Reset
  second factor and Create setup code (D46-A to D48-A);
- the password window of 5 minutes, fixed from the entry, should slide
  (D49-A);
- "This change gives access" is wrong where the second factor's mark asks:
  one lead line for all (D50-A);
- a password manager's icon (KeePassXC) lies under our eye and dice, at the
  input's right end (D51-A).

Later on 2026-12-12, with Blocks 15 to 18 in the build, in short:

- D52 and D53, put with v1.4, are answered: for a user with keys only, "add
  'Key-only' to the selection list (optionally invisible if in one context it
  would not make sense - or name it as 'Remove password - key only')"
  (D52-C); of the old warning of One-time code instead of password the owner
  was "not sure what the old warning means but sounds like A is the right
  choice" (D53-A);
- a list row's head is drawn the same way in many places, and the owner's idea
  is "a shared component for list rows ... also used in the Room's tile for the
  devices in the info menu showing an icon, a title, badges, a menu button";
  AP AppPages asked for it for the app's server row (its D27-D), and the owner
  said: "send D27-D to Dropdowns for the implementation of the common part.
  then once merged, you integrate it into the app's page." (D54-A, D55-B).

Late on 2026-12-12, with Block 17 a draft pull request (#722) and its review
read, in short:

- Key only, which Block 17 built as the removal of the password alone, "must
  prune all three: password, 2FA AND OTP" (D56-D);
- whoever may set a user's password may also reset and prepare the user's 2FA:
  "the passwords capability existed before 2FA, exactly with the idea that a
  manager may create guests and help existing users by resetting their
  passwords"; but "a user with only passwords must NOT set a user to Key only,
  they may only reset the password" (D57-C, D56-D);
- "if an owner locks themselves out and there is no other owner, they need the
  sysadmin on the CLI", which is `massimo user totp <name> off`;
- Add a user keeps Key only for a manager with `guests` and `passwords`
  (D58-A);
- "the audit mitigation makes no sense if the user themselves may settle the
  log. only a person with audit may." (D59-A);
- of the hand-off to AP SecondFactor: "message them only once block 17 is
  merged";
- the answer: "D56-D D57-C D58-A PLAN++".

From 2026-12-13 to 2026-12-14, with Blocks 15 to 19 merged, in short:

- AP AppPages found that a list row's icon, drawn with `role="img"` and an
  empty name where none was given, is an axe finding, and that a label given
  becomes the first word of a button's name: an icon with no label is
  decorative (D60-A, #727);
- the review of Key only found that a switched API key of a `users` holder
  could strip a user's second factor and then set a password: Key only follows
  the rule of Reset 2FA (D61-A, built in #722);
- the owner asked what "Linked accounts" means, and found the "?" text framed
  at the Link button: it should say what linked accounts are (D36-A); of the
  three plain titles of Integrations, "they should go on a list for an AP UI
  cleanup & consistency, so that a clear structure of levels, groups and their
  headers is established and used everywhere" (D37-C);
- in the Reset password… box the dice showed the password and left the
  "Again" field visible: it should do what the eye does (D62-A); Key only
  should always ask before it is sent (D63-B), and write the finding that a
  reset writes where it takes a second factor (D64-A);
- the password manager KeePassXC-Browser draws no icon in the real "Confirm
  with your password" box and does not fill from its list: the owner tested 18
  variants of the form, in Chrome and Firefox on Windows and in Firefox on his
  Android phone, and the cause is the browser's top layer ("The password
  manager test of 2026-12-13 and 14", Analysis); the box leaves it (D66-A), and
  on the owner's word, "can we test D66-A on a devel-test build on the phone,
  installed with adb?" (D65).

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

The owner, 2026-12-12.
D20 to D22 settle what the NOTE of v1.2 left open, D23-A to D35-A answer the
request above; D36 to D38, after D35-A, were put open and are answered by
D36-A, D37-C and D38-A below; D27-B and D28-B follow D27-A and D28-A, built
after Blocks 11 and 12.

- **D20.** Where the NOTE of v1.2 goes: moot.
  This revision folds it in (AGENTS.md §5.4), and its file is not carried.
- **D21.** The checks on real browsers and devices: settled in part.
  The owner checked the new components in Firefox and in Chrome on Windows,
  and in Chrome and Firefox on Android, on 2026-12-12, and in Safari on macOS
  later that day, where they passed.
  Not checked: a real screen reader, and a phone's Safari (open point 1).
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
  Superseded by D27-B: the items and the editor's buttons stand, the place
  does not.
- **D27-B.** Appearance's ⋯ is the right-most item of the title row, in the
  column's cell of that row, centred in it above the rows' switches (the
  owner took the first of three mockups); built and merged (#711).
  The title stays alone in the row's first cell, and that cell has half the
  strength of the rows' tint (3.5 % of the accent where the rows' is 7 %), so
  that it reads as the band's end.
  Where the page has no column (My settings with no sync) the cell stays for
  the ⋯, flush right in the row and without the tint.
  Not taken: D27-C, the band's edges only, and D27-D, a faint fill with the
  edges.
- **D28-A.** Cube actions: one ⋯ in the Cube panel's head, left of the
  problems pill, on both pages (Cube settings and the Cubes list).
  Its items, each gated by `can()`: Pair a device, Set the clocks, Refresh
  the Cube, Repair…, then a separator, Reboot the Cube and Remove.
  Pair a device and Repair… open the fold and their box in the body; the
  pairing run's countdown, Stop and joined devices, and the repairs box,
  stay in the body.
  The questions float from ⋯.
  Built last of the first group: it is large.
  Superseded by D28-B as to the place: the items, their gating and their
  questions stand.
- **D28-B.** The Cube's ⋯ is the right-most item of its head, and the
  problems pill is left of it, on both pages, as a room tile's head has them
  (the owner: the ⋯ the right-most item of a row or head, wherever it is);
  built and merged (#712).
  A pill that does not fit beside the name is D39-E's.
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

Raised while the blocks were written, built as their recommended option, A,
and answered by the owner on 2026-12-13 (D36-A, D37-C and D38-A, below).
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

The owner, 2026-12-12, after Blocks 7 to 14 were merged; the letter is the
option the owner took, and "Not taken" names the others that were offered.
Another plan's decision is cited with its plan's name, as PasswordRules.D51-A.

- **D39-E.** A Cube head's problem pile (`.cube-pill`, `cubes/Panel.tsx`)
  moves into `.cube-head-who`, the wrapping flex of the name, the serial and
  the radio budget, with `margin-left: auto`, as a device row's badges are in
  `.device-who` (`.device-badges`, `style.css`):
  - where the pile does not fit beside the name it drops to a line of its own,
    right-aligned, left of the ⋯, which stays the right-most item, top right;
  - in the Cubes list and on Cube settings alike; the grid's column of the
    pile goes;
  - CSS and one move in the markup: no `orientation` prop, no container query,
    no change to `shared/problems.tsx`, none under `src/shared/`, so no
    Android job and no heads-up for it;
  - room tiles stay as they are: the owner has no case where a tile's pile
    does not fit.

  Not taken: D39-A, an `orientation` prop that turns the pile vertical under
  the ⋯, by a container query; D39-B, A with the room tiles; D39-C, a CSS-only
  wrap in the grid, with no prop; D39-D, the tile's pile on a second row,
  floating under the ⋯ (kept in mind should a tile ever show the case).
- **D40-A.** The home of this change is this plan, as v1.4, Block 15 first.
- **D41-D.** Users' password: the password field leaves a user's form in
  System settings → Users.
  The form loses New password and, for one's own user without `manage`, the
  current-password field; Save and Reset keep the display name, the role,
  disabled and the end.
  A user's password is reset in the user's ⋯ (D44-A), one's own in My profile,
  whose fold Change password stays.
  Not taken: D41-A, a closed fold inside the same form; D41-B, a fold with
  its own form and Save; D41-C, leaving it.
- **D42-A.** Users get no "Second factor (2FA)" fold: an administrator cannot
  enrol a factor for another user, Reset 2FA… and the setup code are in the ⋯,
  and the "2FA" badge shows the state.
- **D43-D.** Who does what:
  - this session builds Blocks 15 to 18;
  - the password window (D49-A) belongs to AP SecondFactor, whose session is
    told only once Block 17 is merged;
  - no new plan of "cards as components" now (D45-C defers it);
  - AppPages and MobileApp are told once, before Blocks 16 to 18 are built,
    for `shared/password.tsx`, `shared/passwordask.tsx` and `shared/card.ts` are
    shared parts, and the Android job runs.

  Not taken: D43-A to D43-C, which put the password form's home whole in
  this plan, in SecondFactor's or in a small plan of its own.
- **D44-A.** The reset form is a shared create-password part:
  - the select "Signs in with", Password or One-time code (in place of the
    password; Key only is a third value, D52-C), and, shown for Password,
    `NewPassword` (`shared/password.tsx`):
    the new password and its repetition, ONE eye that shows the first and
    hides the repetition, the dice that suggests;
  - the select exists inline in `NewUser` today (`users.signInWith`,
    `code.label`, `login.password`) and is extracted;
  - used by the New user form and by a new item Reset password… in a user's
    ⋯, which opens it in the floating box, the "Change" form (D7-C), with
    Cancel and Save;
  - Reset password… replaces the item One-time code instead of password
    (`.code-instead`, `users.codeInstead`) and takes the place of the planned
    Set password…; its condition is that item's: another user, never oneself,
    never an integration's user, whose password the signed-in user may set,
    from a session; for oneself there is no item, My profile's fold stays and
    Users' current-password field goes;
  - Create setup code, the code that keeps the password, stays an item of its
    own (D48-A);
  - what PasswordRules.D51-A said of Users' forms, a password typed once, is
    replaced: New user and the new box both type it twice (the user's own
    form has no password field any more, D41-D);
  - the administrator's own password, entered within the last 5 minutes,
    holds already on the server (KeyLife.D17-A and D19-A, `proofTTL`; the
    table of "The password asked again" in `docs/api-v1.md`: `PUT
    users/{name}` with a password asks, `second-factor/code` asks always, from
    a session): no server change, a test only that the form's request asks
    once and not again within 5 minutes.

  Not taken: D44-B, one select of three values, the code in place of the
  password, the code beside it, and the password.
- **D45-C.** The card menu: the slot is built now, a Card component only
  later, if AppPages asks, and it is not planned here:
  - each section card's head gets `span.section-menu` where the "?"
    (`span[data-help]`) is now, and the "?" moves one place left of it, ⋯
    right-most as everywhere;
  - `cardMenu(id, items)`, a signal in `shared/card.ts` like `cardBadges`,
    drawn by `chrome/Cards.tsx` (a `Dots` of `MenuItem`s) into that slot and
    set by the card's region;
  - the items: Users "Add a user…", Roles "Add a role…", Providers "Add a
    provider…" (the `Adder` buttons `user-add`, `role-add` and
    `provider-add` today) and Integrations "Look again" (`BusyButton`
    `integrations-look`; the ⋯ turns while it runs, its result line stays in
    the body);
  - an item opens the card's fold and then the form, the focus in its first
    field; when the form closes the focus goes back to the card's ⋯, which
    replaces the `Adder`'s button as the focus target, in the `leaveTo` and
    `useHandover` fallbacks that name it too;
  - a card with no item has no ⋯.

  Not taken: D45-A, the slot alone; D45-B, a Card component for every card now
  (title, fold, help, badges, menu, content; for section cards, tiles and
  panels), in a plan of its own.
- **D46-A.** `users.passwordReveal`, "Show password button", reads "Eye button
  on password fields"; its hint stays.
  Not taken: D46-B, "Let users show typed passwords".
- **D47-A.** `users.passwordLogin`, "Password sign-in", reads "Accept
  passwords sent to the server".
  `auth.password_login` says whether `POST /api/v1/login` takes a password
  sent to it; off, OPAQUE alone logs in and the password never leaves the
  browser.
  Its hints (`users.passwordLoginHint`, `users.passwordLoginNone`,
  `users.passwordLoginOn`, `users.passwordLoginOff`) are reworded to say so.
  Not taken: D47-B, "Allow clear-text passwords on the API" (true, but it
  suggests no TLS, and the web UI takes the path too); D47-C, "Old password
  sign-in".
- **D48-A.** `users.resetSecond`, "Reset second factor", reads "Reset 2FA…"
  (a user who has a factor), and `users.makeCode`, "Create setup code", reads
  "Prepare 2FA…" (a user who has none).
  The "…" marks an item that opens a box with a choice or a form, as Import…,
  Change…, Repair… and Run… do; a plain Yes or No, as Remove user, has none.
  Prepare 2FA… asks only where a good code exists, else it makes the code at
  once and shows it.
  Not taken: D48-B, "Give 2FA setup code" for the second.
- **D49-A.** The password window slides: today it is 5 minutes fixed from the
  entry of a password (`asks.go`: the mark is set at an entry alone, a passed
  ask does not renew it); it becomes an idle window of 5 minutes, renewed by
  every ask that passed, capped (suggested: 30 minutes from the entry, the
  number settled in SecondFactor's block).
  A second-factor code's freshness (`second_fresh.go`, `codeMarks`) stays
  fixed.
  The home is AP SecondFactor, a block there written by that session; it is
  not built or planned here, and recorded here as a decision and in "Who is
  told".
  Not taken: D49-B, sliding without a cap; D49-C, fixed.
- **D50-A.** The password box's text.
  `PasswordAsk` (`shared/passwordask.tsx`) is one modal with bodies by `way`:
  password, first, provider, code and none.
  It draws one lead line, "This change requires your authorization." (a new
  key, `passwordAsk.lead`), above the bodies of password, provider and none;
  `passwordAsk.text` reads "Enter the password of {user} to confirm.",
  `passwordAsk.providerText` "Sign in again as {user} through your provider;
  then make the change again.", and `passwordAsk.firstText` says "… confirms
  every change that needs authorization" where it says "gives access".
  The first and the code bodies keep their own title and text otherwise.
  The code verified is that the bodies of password (`WithPassword`), provider
  (`WithProvider`, with its text for the app) and none (`WithNone`) get the
  lead, and that the first (`FirstPassword`), the code (`WithOneTimeCode`) and
  the second step's form (`Code`) do not.
  Not taken: D50-B, two texts, the server saying why.
- **D51-A.** The password manager's icon.
  `.pw-box` (`style.css`) becomes the framed wrapper: the border, the
  `:focus-within` ring, the invalid and the disabled looks move to it from the
  input; the input is borderless and shorter; the eye (`button.pw-eye`) and the
  dice (`button.pw-dice`) are its flex neighbours in the flow, none
  `position: absolute`, so that a password manager's icon, which it puts at
  the input's right edge, sits left of them.
  For everyone, no preference.
  The owner checks it with KeePassXC on the pull request, and a test checks the
  geometry.
  Not taken: D51-B, the layout and a preference per user; D51-C, a preference
  alone.

The owner, 2026-12-12, later that day: the answers to D52 and D53, which v1.4
put and built as option A, and two decisions on the list rows' head.
The letter is the option the owner took, a new letter where none of those
offered was.

- **D52-C.** A user with keys only is made by a third value of the select
  "Signs in with" of the create-password part (D44-A), Key only:
  - in New user it reads "Key only", its hint "No password: the user acts
    through API keys only"; Create sends no password, as an empty field did;
  - in the Reset password… box it reads "Key only – removes the password" and
    is offered only for a user who has a password (`has_password`), so that
    where it would make no sense it is not there (the owner: "optionally
    invisible if in one context it would not make sense");
  - Save with it sends `password: ""` through the path of the integration
    user's Remove the password (`unset`, `saveUser(u, { password: "" }, …)`,
    `admin/Users.tsx:430`); the server needed no change for D52-C alone:
    `docs/api-v1.md` says that an empty password removes it, and its table
    "The password asked again" that a removal is never asked; D56-D changed the
    server for what the removal takes, and D63-B asks first;
  - the pair's own refusal of "missing" (`login.missing`) applies to Password
    with both fields empty, with no exception: an empty pair no longer makes a
    user with keys only, Key only does;
  - `users.noPasswordHint` ("empty: a user with keys only"), which only the
    New user form uses, goes.

  Not taken: D52-A, both fields left empty make a user with keys only, the
  pair's refusal of "missing" not applying in New user; D52-B, a user with keys
  only is no longer made in New user, but by removing the password afterwards.
- **D53-A.** The Reset password… select starts at Password, whose Save is off
  until the pair is acceptable, so that nothing that ends a password is one
  click away; with One-time code chosen, the select's hint says what the old
  warning said and Save sends at once, the box being the question:
  - the old warning is `users.codeInsteadConfirm`, the Yes or No question of the
    old item One-time code instead of password: the password stops working,
    the user's sessions end and they sign in with the code shown next;
  - New user's select starts at One-time code, as now (SecondFactor.D111-B).

  Not taken: D53-B, Save with the code chosen asks the old warning first, from
  Save, as the item did.
- **D54-A.** The shared list-row part is built here, as Block 19 of this plan,
  from `main`, beside Blocks 15 to 18:
  - it is AP AppPages' D27-D, the common part of its server row, which the
    owner sent to this plan;
  - once Block 19 is merged, AppPages integrates it into the app's page (its
    Block 14); this plan does not.
- **D55-B.** Block 19's scope is the part and five adopters: the device row's
  head (`rooms/Devices.tsx`, which a room tile's list and the devices without a
  room draw), the device head of Room settings → Devices
  (`rooms/ConfigDevices.tsx`), the server backup keys' row
  (`serverbackups/Keys.tsx`), Notify's devices (`notify/Notify.tsx`) and the
  targets' state row (`TargetState` in `serverbackups/Targets.tsx`, which a
  holder of `backup.retry` without `backup.server` sees and which has no ⋯).

  Not taken: D55-A, the part with the device row and Room settings' device head
  alone; D55-C, the part with the device row alone.

The owner, 2026-12-12, late: "D56-D D57-C D58-A PLAN++", with D59-A and the
timing of a hand-off; the next is D60.
The letter is the option the owner took, a new letter where none of those
offered was.

- **D56-D.** Key only prunes all three, and is `users`' alone:
  - the owner: "'Key only' must prune all three: password, 2FA AND OTP";
  - Key only, the third value of the create-password select (D52-C), takes
    away the user's password, the second factor with its recovery codes and a
    pending one-time code (`setup_codes`), together; the sessions end and the
    API keys stay, as a password removed by someone else does today;
  - it is built in Block 17, in the server and in the UI (its items 7 and 8);
  - on the server, another user's password removed (`PUT /api/v1/users/{name}`
    with `"password": ""`) needs `users` and the rank rule, which is not what
    `mayManage` says (it lets `guests` reach a guest): a holder of `passwords`
    alone and a holder of `guests` are refused, 403 `capability_required`
    naming `users`, and the prune is made in the same store transaction as the
    removal;
  - an integration's user is the exception that keeps its rule: it has no
    factor and no code to prune, and its Remove the password keeps its holders
    and its behaviour;
  - one's own password removed is unchanged and prunes nothing (open point 14);
  - in the UI, the Reset password… box offers Key only for a user who has a
    password and a caller with `users` and rank, and its hint names what goes;
    Save sent at once, with no question, as built (D63-B asks first, Block 21);
  - no `second_factor_reset` warning was written for it, as built (D64-A writes
    it where Key only takes a second factor, Block 21);
  - for a user with a second factor, which it takes away, D61-A adds the rule of
    a reset (Block 17, item 7).

  Not taken:
  - D56-A, superseded by D: Key only prunes all three, built in Block 17 with
    its server change; the select's hint names all three; a user who has a
    second factor or a pending one-time code gets a Yes and No question first,
    because those are not recoverable, and other users save at once (D53-A).
    It did not gate the second-factor prune, so a holder of `passwords` alone
    could strip a user's second factor and then set a password, an account
    takeover through the factor that exists to stop it, and it skipped the
    reset's audit and warning; D (`users` only, the rank rule) closes this by
    construction;
  - D56-B: AP SecondFactor builds the server part first, and Block 17 waits
    for its merge;
  - D56-C: Key only stays password-only, and the existing reset items clear
    the factor and the code first.
- **D57-C.** Whoever may set a user's password may also Reset 2FA… and Prepare
  2FA… for that user:
  - who may set it is `maySetPassword`: `users`, `passwords`, and `guests` for
    a guest it reaches, each with the rank rule; Prepare 2FA… is the code
    without `replaces_password`;
  - today both run under `mayReset` (`internal/server/setupcode_api.go`:
    `users`, the rank rule and a signed-in session that is not limited, AP
    SecondFactor's D79-A), where a one-time code in place of the password
    already runs under `maySetPassword` (`mayGivePasswordCode`);
  - Key only stays `users`' alone (D56-D);
  - the owner's reasons: "the passwords capability existed before 2FA, exactly
    with the idea that a manager may create guests and help existing users by
    resetting their passwords", and "a user with only passwords must NOT set a
    user to Key only, they may only reset the password";
  - the risk is small, and the rank rule is already "same or weaker" (Analysis,
    "Who may do what with a user's password and second factor");
  - it changes AP SecondFactor's rule, so SecondFactor builds it and Dropdowns
    does not: it is a hand-off item ("Who is told").

  Not taken:
  - D57-A, superseded by C: holders of `passwords` also reset a second factor
    for users they outrank, from a signed-in full session, the audit row and
    the warning staying;
  - D57-B: only `users` resets second factors, as in D79-A.
- **D58-A.** In New user, Key only stays offered to a holder of `guests` and
  `passwords` who adds a guest: it makes a user without a password and removes
  nothing.

  Not taken: D58-B, Key only for holders of `users` only, also in New user.
- **D59-A.** Only a holder of `audit` settles a `second_factor_reset` finding:
  - not the user of that name, not `users`, not `guests`, and the user's own
    setting up a new factor no longer settles it: an impersonator who resets a
    second factor receives the setup code, enrols a new factor, and the
    warning would settle itself;
  - the owner: "the audit mitigation makes no sense if the user themselves may
    settle the log. only a person with audit may.";
  - a failed sign-in's rules are not touched: the person of the name settling
    their own is intended (AP FailedSignIns, D11-A);
  - it changes AP SecondFactor's D94-C, so it is a hand-off item too, built
    there and not here;
  - for SecondFactor to settle: whether the user's own banner (`factor_resets`
    of `GET /api/v1/me`) may drop on enrolment while the auditors' alert stays.
- **D49-A, kept.** AP SecondFactor builds the sliding password window; D49-A,
  D57-C and D59-A go to it in ONE message, sent once Block 17 is merged and not
  before.

A user with a second factor can be given a one-time code in place of the
password (`replaces_password`): the sign-in with it asks the second factor
first (AP SecondFactor's D112-A) and then a new password.
Only the plain setup code, Prepare 2FA…, is refused for a user with a second
factor (409 `2fa_exists`; `docs/api-v1.md`, "One-time codes" and "Signing in
with a one-time code").

Block 17's review, by an Opus sub-agent on 2026-12-12, found four things in the
draft pull request (#722), which Block 17 lists as fixes (its item 8):

1. the Reset password… box offers Key only to a holder of `passwords` alone
   (`admin/Users.tsx`, `useCreatePassword({ code: true, keys:
   !!u.has_password, … })`), which D56-D forbids;
2. the box's first-input focus (`Float`'s `focus`, `input:not([disabled])`)
   lands in a hidden password input where One-time code or Key only was chosen
   and the box is opened again after Escape;
3. `users.resetCodeHint` says "The password of {name} stops working…" for a
   user without a password, to whom One-time code is offered all the same;
4. the header comment of `admin/Users.tsx` lacks Key only.

The owner, 2026-12-13 and 2026-12-14, after Blocks 15 to 19 were merged: D36 to
D38 are answered and D60 to D66 are new; the next is D67.
The letter is the option the owner took, a new letter where none of those
offered was.

- **D36-A.** The "?" of Linked accounts is always in the section header, beside
  the title, as Block 11 built it, and its text says what linked accounts are:
  - the owner asked what "Linked accounts" means, and found `help.profileLinked`
    framed at the Link button ("Link signs you in once at the provider; …"): he
    wants a more general explanation;
  - the English text, which Block 21 writes in all six languages: "Linked
    accounts are your accounts at sign-in providers; once linked, you can sign in
    here with them. To link one, press the provider's Link button, sign in there
    and confirm the account that comes back. In an account's ⋯ menu, Link again
    replaces the link and Remove ends it, but never your last way to sign in.";
  - the draft put to the owner had "To link one, sign in at the provider once; its
    account then shows here." for its second sentence, which the flow of
    `profile/Profile.tsx` does not match: "Link {name}" (`profile.link`), under the
    list for a provider with no account, sends the user to the provider; the
    account that comes back is shown in a box, "Link this account at {name}?"
    (`profile.confirm.*`), with Cancel and Link, and "This replaces your link to
    {accounts}" where one is replaced; only Link makes the link (`profile.linkDone`,
    "Your account at {name} is linked: you can sign in with it.");
  - the app's page draws no Link button and no Link again (`appBridge()`), as
    the text of today already says them: the text stays one for both.

  Not taken: D36-B, the "?" only where no button is left behind (D26-A's wording):
  behind the buttons while there are some, in the header when there is none.
- **D37-C.** Integrations' three plain `h4` titles (waiting, found, and the users
  inside a panel) stay as Block 8 built them, and the structure they belong to is
  carried:
  - the owner: "they should go on a list for an AP UI cleanup & consistency, so
    that a clear structure of levels, groups and their headers is established and
    used everywhere";
  - no such list, file or plan exists yet: it is open point 16, and an AP of that
    name is for the owner to ask, these three titles its first item.

  Not taken: D37-A, the titles stay and nothing is carried; D37-B, the shared
  section header.
- **D38-A.** The capabilities grid of the new-role form stays unfolded, as Block 9
  built it.
  Not taken: D38-B, folded like a role's.
- **D60-A.** A list row's icon is decorative unless it has a label; merged (#727,
  "An icon without a label is drawn as decorative"):
  - `RowHead`'s icon span (`shared/listrow.tsx`) carries `role="img"`, `title` and
    `aria-label` only where the caller gives `iconLabel`, else `aria-hidden`;
  - the reason is AP AppPages': the span drew `role="img"` with an empty name
    where none was given, which `axe` reports (`role-img-alt`), and in a row whose
    head is one button a label became the first word of the button's name;
  - the device row still passes its type's name; the app's server row passes none
    and is decorative (`connect.info.server` stays, the Info panel uses it);
  - a test of the server row, which fails on the old code; no CHANGELOG bullet.

  Not taken: D60-B, A, and always decorative where `main="button"`; D60-C, leave
  it; D60-D, the fix in AP AppPages' Block 14 pull request (#724), which merged
  before this one was built.
- **D61-A.** Key only on a user with a second factor goes through the rule of
  Reset 2FA, `mayReset` (AP SecondFactor's D79-A); merged in #722, Block 17 item 7:
  - the review of Block 17 found that Key only asked `users` and the rank rule
    alone, where `mayReset` also refuses an API key used directly, a key switched
    to manage users, the settings file's key, an integration's call and a limited
    session: a switched key of a `users` holder could strip a user's second factor
    with Key only, set a password of its own next, and sign in as the user with
    no code, a takeover from a key that Reset 2FA never allows;
  - a user with no second factor is as before: `users` and the rank rule, so that
    a key still removes such a password.

  Not taken: D61-B, every Key only needs a signed-in session that is not limited;
  D61-C, leave it as it was.
- **D62-A.** The password dice presses the eye, so that the pair is shown as the
  eye shows it (`NewPassword`, `shared/password.tsx`):
  - the owner, on the Reset password… box: the dice shows the password and leaves
    the "Again" field visible, where the eye hides it; he wants the same code path;
  - a press of the dice sets the pair's shown state: the first field shows the
    suggestion, "Again" is hidden and holds it, as after the eye's press;
  - a key typed in the first field keeps the pair shown (today it ends the dice's
    own showing and leaves "Again" visible); the eye then hides both and empties
    "Again", as it does;
  - every dice sits beside a pair: `suggest` is given to a `NewPassword` and to no
    `PasswordField` alone (read 2026-12-14: My profile's change, the first owner's
    form, `CreatePassword` for New user and the Reset box, the password box's first
    password, and the second factor's password step), and the part keeps it so.

  Not taken: D62-B, the dice shows the password and hides "Again", but a key hides
  the suggestion again, as it does now.
- **D63-B.** Key only always asks before it is sent, for an existing user:
  - Save in the Reset password… box, with Key only chosen, asks a confirmation of
    the kind warning (`ConfirmBox`, amber), whose text names what goes: the
    password, the second factor and a pending one-time code where the user has
    them, and that the sessions end and the API keys stay;
  - Add a user's Key only asks nothing: it removes nothing (D58-A);
  - the box with the pair or the code is unchanged (D53-A).

  Not taken: D63-A, ask only where Key only takes a second factor or a pending
  code, since the removal of a password alone never asked; D63-C, no question, the
  hint being the warning (v1.6, open point 11).
- **D64-A.** Key only writes the `second_factor_reset` finding that a reset
  writes, where it takes a second factor, and none where it takes none:
  - the finding is AP SecondFactor's (D94-C), written by its writer
    (`logFactorReset`, `internal/server/systemlog.go`) with the signed-in user's
    name and address, as `resetSecondFactor` calls it; the audit row stays
    `user.update`, with what the removal took on its change line;
  - v1.6's reason for none, that Key only gives no one a way in, holds for the
    removal alone and not for the removal followed by a password set by the same
    `users` holder: that user signs in as the target and enrols a new factor, with
    no finding to say that the old one was taken; the recommendation of open point
    12 was corrected when it was explained to the owner;
  - the finding is the user's notice as well (`factor_resets` of `GET
    /api/v1/me`), and settles by whatever rule AP SecondFactor settles it by
    (D59-A).

  Not taken: D64-B, no finding, as v1.6 says.
- **D65.** How the app's own WebView is tested for the password box, open until it
  is done:
  - the owner has run the form sheet in Firefox on his Android phone himself,
    which is the browser's path and no check of the app: the app is a WebView
    shell with no autofill code of its own, and the phone maker's autofill is
    among what only a phone shows (`app/README.md`);
  - **A (recommended, and what the owner asked for).** The real boxes, on the
    phone, with Block 20 built: the phone rig (`tools/app-phone/rig.sh`, AP
    MobileApp's D196-A) builds the server from Block 20's branch, which embeds the
    web UI, so that the Confirm and the Reset boxes come with that build, installs
    the app with `adb` where it is not there, and the owner uses them with the
    phone's password manager;
  - **B.** An in-app sheet, a debug-only page in the app's assets, a block of this
    plan: only if A shows trouble;
  - **C.** The sheet in the phone's browser over the LAN: done by the owner, as
    said.
- **D66-A.** The password box leaves the browser's top layer, and no other dialog
  does (Block 20):
  - the sheet's variant 16 is the model: a fixed box and a backdrop of its own,
    the page's content behind them `inert`, the box outside the inert part, its
    z-index below the extension's nodes;
  - the shared `Modal` and `FormsDialog` stay as they are, every other dialog
    with them;
  - it works on both of the owner's paths, the extension on the desktop and the
    phone's manager, and keeps the page behind the box locked;
  - one case keeps the old way: a password asked from inside another modal
    dialog, the server restore's, where the box stays in the top layer, above that
    dialog, as a page-bound box would be under it and inert (Block 20, item 5).

  Not taken: D66-B, every modal dialog of the app that way: no other one holds a
  password field, a password manager gains nothing from them, and the native
  modal's focus trap, backdrop and Escape would each have to be kept right again;
  D66-C, leave it as an extension's limit: the icon and the list fail in the one
  box where a password manager is wanted most, and on the phone its fill is
  offered only after another field was filled.

## Analysis

All paths are under `internal/server/ui/` unless they say otherwise;
line numbers are those of 2026-12-11, before Block 1, down to "The app".
That is the analysis of Blocks 1 to 6, built and merged, kept as the record
they rest on.
From "The lists and sections of Blocks 7 to 14" on, the line numbers are
those of `origin/main` on 2026-12-12, after AP AppPages' Block 1 (#688);
that section too is the record Blocks 7 to 14 rest on, built and merged, and
its tables say what the code was before them.
The sections from "Four asks of 2026-12-12" on are read from `origin/main`
on 2026-12-12, after AP AppPages' Block 13 (#716); the last, "Who may do what
with a user's password and second factor", after Blocks 15, 16 and 18 (#721,
#719, #720) and with the branch of Block 17 (#722), and its paths are under
`internal/server/`.
The last, "The password manager test of 2026-12-13 and 14", is the owner's
test and the code of `origin/main` on 2026-12-14, after Blocks 15 to 19.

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
Room settings' Devices footer, looked at again on 2026-12-12, is no list for a
⋯ either: its Reset and Send are the form's own.
All eleven rows are built; "Buttons today" is the state before Blocks 10 to
13, and the Cube row's place for the actions, the body's last row, is the
Cube's head since Block 12.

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
  (`.panel > summary`, `style.css:1103`); a server backup's and a Cube's were
  grids with a cell for ⋯ and for the pill (`style.css:889`, `:799`), and a
  Cube's is still, with the pill left of the ⋯ since D28-B.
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

### Four asks of 2026-12-12

**The problem pile in the Cube head.**

- A Cube's head is a grid, `auto minmax(0,1fr) auto auto` in the Cubes list
  (the chevron, `.cube-head-who`, `.cube-pill`, `.cube-dots`) and
  `minmax(0,1fr) auto auto` on Cube settings (`style.css:819-830`,
  `:844-861`); `Head` in `cubes/Panel.tsx:170-200` draws the name, the pill
  (`<span class="cube-pill"><Problems …/></span>`, `:178`) and the ⋯.
- The pile is `Problems` of `shared/problems.tsx`, shared with a room tile.
  On a 390 px phone with several problems it takes about 80 px beside the 35
  px ⋯, and the name's column is left with about 130 px: a long name wraps
  over three lines.
- A device row's head has what the owner wants:
  `.device-who` is a wrapping flex with `.device-badges` at its end,
  `margin-left: auto` and `justify-content: flex-end`
  (`style.css:1916-1921`); badges that do not fit between the name and the ⋯
  fall to a line of their own, right-aligned, and the ⋯ stays where it is.
- Moving the pile's span into `.cube-head-who` does the same with CSS and
  one move in `cubes/Panel.tsx`; it touches nothing under `src/shared/`, so
  no Android job runs and no one is told.
  The click guard of the head (`keepOpen`, `Panel.tsx:198`) reads the pill
  by its class, `.closest(".cube-pill, .dots")`, and holds.
- The tests that hold the old structure are `test_cube_menu.py`, which finds
  the ⋯ by being the pill's next sibling and compares tops, and
  `test_cubes.py::test_cube_head_pill_top_right`, which asserts the pill is
  right of the name on its line.
  The tests that read `.cube-pill` as a descendant stay.

**The password parts.**

- `PasswordInput` (`shared/password.tsx:693`) draws `span.pw-box.field-control`
  with the input, the dice and the eye.
  The two buttons are `position: absolute` over the input's right end and
  the input has 42 or 80 px of right padding (`style.css:2080-2102`), where
  a password manager puts its own icon: it lies under ours.
  The frame (border, focus outline, invalid) is on the input
  (`style.css:1985-1995`, `:2133`).
  No app test reads the eye's or the dice's position or the frame's class,
  only ids and names (`app/`, `tools/app-emulator`, `tools/app-phone`,
  `test_connect.py`).
- `NewPassword` (`shared/password.tsx:1142`) is the pair with one eye,
  used in My profile, the first owner's setup, the first password of
  `PasswordAsk` and the second factor's forms;
  `newPasswordProblem` (`:547`) refuses an empty pair as `login.missing`.
- The Users panel has the single field twice: the New user form's
  `user-new-password`, beside an inline select "Signs in with" and the hint
  `users.noPasswordHint` (empty: a user with keys only), and a user's form's
  `user-<name>-password` with a `current_password` field shown only to
  oneself without `manage`.
  The user's ⋯ holds Make a one-time code, One-time code instead of password,
  Reset second factor, Remove the password and Remove user.
  The keys `users.makeCode` and `users.resetSecond` are also the Yes buttons
  of the questions of those two items, so an item with a "…" needs its own
  key.
- The server already asks for the administrator's own password within 5
  minutes before a change of another user's password: `PUT users/{name}` with
  a password asks, `second-factor/code` always (the table "The password asked
  again" of `docs/api-v1.md`; KeyLife.D17-A and D19-A).
  `passwordFresh` is `proofTTL`, 5 minutes (`opaque_api.go`), and `asks.go`
  sets the mark at the entry of a password alone, so a passed ask does not
  renew the window: sliding it is a server change, and SecondFactor's.
- `PasswordAsk` (`shared/passwordask.tsx`) is bodies by `way`:
  `WithPassword`, `FirstPassword`, `WithProvider`, `WithOneTimeCode` and
  `WithNone`, each with `<p class="password-ask-text">`.
  `passwordAsk.text` says "This change gives access", which is not true where
  the second factor's mark asks.
  Six tests read `.password-ask-text` as exactly one key's text:
  `test_connect.py:3178`, `:3212` and `:3334`, `test_second_factor.py:721`,
  `helpers.py:2870` and `test_password_ask.py:204`; a lead line in that `p`
  would break them and the app's cases (AppPages draws `PasswordAsk` at its
  Store login), so the lead is an element of its own.

**The card menu.**

- A section card is static markup, 15 of them (12 partials with
  `section-card`, and the profile, prefs and notify cards of `index.html`),
  each a head `h3 > button.section-fold` with `span.section-badges`
  (`margin-left: auto`), `span.section-pill.part-slot` and `span[data-help]`,
  which `initHelpSlots()` in `app.js` fills.
  `shared/card.ts` keeps `cardBadges`, `showCard` and the wiring;
  `chrome/Cards.tsx` draws badges and pills into the slots
  (`.part-slot { display: contents }`, `style.css:215`).
  A region draws its body only; the card, its fold and its head are not a
  component, which the owner asked about.
- Four buttons would be menu items: the `Adder`s `user-add`
  (`admin/Users.tsx:697`), `role-add` (`Roles.tsx:314`) and `provider-add`
  (`Providers.tsx:249`), hidden while the new item's form is open, and
  Integrations' `BusyButton` `integrations-look`
  (`integrations/Integrations.tsx:486`).
  `Adder` is also Server backups' `sb-target-add` and `sb-key-add`, which
  stay (a later look).
- The `Adder`'s button is the focus target of a deleted row's hand-over
  (`leaveTo` at `Users.tsx:393`, `Roles.tsx:248`, `Providers.tsx:217`), so
  the card's ⋯ takes its place there.
- Nine UI test files touch the three `Adder`s (`test_users`,
  `test_admin_updates`, `test_second_factor`, `test_oidc`, `test_ways`,
  `test_folds`, `test_parts_guard`, `test_head_dots` and `helpers`), and
  `test_integrations` and `test_admin_updates` "Look again".

**Other lists.**

- Looked at again on 2026-12-12 with Blocks 13 done: Users, backup targets
  and keys and the device rows have their ⋯; Found Cubes, the scheme
  editor, a server backup's copies, Room settings' Devices footer and the
  week programme have none and need none; the app's server list is AppPages'.

### The ⋯ heads of 2026-12-12

Read from `origin/main` on 2026-12-12, for D54-A and D55-B.
The owner's idea is "a shared component for list rows ... also used in the
Room's tile for the devices in the info menu showing an icon, a title, badges,
a menu button", and AP AppPages' D27-D asks the same for the app's server row.

17 places draw a `Dots` (`shared/dots.tsx`), each with a head of its own.
The line is that of the `<Dots` element; "Block 19" is D55-B's scope.

| Place | Head | Shape | Verdict |
|---|---|---|---|
| `rooms/Devices.tsx:376`, a device row | `div.device-head`: icon, `span.device-who` (name, badges), ⋯; `div.device-sub` under it | (a) | Block 19 |
| `rooms/ConfigDevices.tsx:193`, Room settings → Devices | `form.cfg-device`, `div.device-main`: `span.device-who` (name, type, ids), ⋯ | (a) | Block 19 |
| `serverbackups/Keys.tsx:156`, a server backup key | `li.sb-key`, `div.sb-row-head`: `span.sb-key-what` (name, badges), ⋯ | (a) | Block 19 |
| `notify/Notify.tsx:106`, Your devices | `div.notify-device`: name span, ⋯ and `p.muted.small` in one wrapping flex row, no head element | (b) | Block 19, which gives it a head |
| `shared/identities.tsx:208`, a linked account | `div.identity-head`: `span.identity-what`, then `span.identity-buttons` (Change's Float, ⋯, the question) | (a) | later: a slot before ⋯ for a Float and one after it for questions |
| `shared/tokens.tsx:443`, a session or key | `div.token-head`: `span.token-what`, KeyChange's Float, ⋯, the questions | (a) | later: the same two slots |
| `backups/Backups.tsx:82`, a Cube backup | `div.backup-row`, a grid: `div.backup-head` and ⋯ in two cells | (b) | later: ⋯ as a sibling of the head in a grid |
| `rooms/Tile.tsx:164` (`header.tile-head`, `:324`), a room's tile | `button.room-name-btn` (the title alone), the problem pile outside it, ⋯ | (c) | later: root `header`, the button holding the title alone |
| `rowmenu.tsx:101` with `connect.html` `tpl-server`, the app's server row | `li.server-row`: `button.server-open` (name, address, badges), `span.server-menu-host` | (c) | AP AppPages' Block 14, after Block 19: it renders into a host |
| `admin/Providers.tsx:191`, `admin/Roles.tsx:197`, `admin/Users.tsx:345`, `integrations/Integrations.tsx:311`, `serverbackups/Backups.tsx:207`, `serverbackups/Targets.tsx:524` | `FoldHead` (`shared/fold.tsx`): `span.panel-head` and ⋯ inside the panel's `<summary>` | (d) | never: `FoldHead` is their shared head already |
| `cubes/Actions.tsx:153` with `cubes/Panel.tsx:160` `Head` | the Cube panel's own head, ⋯ inside the `<summary>` | (d) | never |
| `prefs/Appearance.tsx:78` | ⋯ in the title row's cell of a `ColumnGroup`, no row | (e) | never: a menu, not a row |

The five shapes:

- (a) a head `div` of one flex row, `align-items: flex-start`, the ⋯ `flex: none`
  and last, top right whatever wraps: the device row, Room settings' device
  head, a key, a linked account, a session or key;
- (b) the head and the ⋯ siblings of a row: Your devices (no head element),
  Cube backups (grid cells);
- (c) the main area ONE button with the ⋯ beside it, not inside: the app's
  server row, a room's tile;
- (d) a fold panel with the ⋯ inside its `<summary>`: seven places, the six
  `FoldHead` panels and the Cube panel;
- (e) a menu without a row: Appearance.

What the part has to reckon with:

- A `TargetState` row (`serverbackups/Targets.tsx:623`) has the head of shape
  (a) with no ⋯: `div.sb-row-head` holds the name, the kind and the marks, which
  a holder of `backup.retry` without `backup.server` sees in place of the
  panels.
- The ⋯ is the right-most item of a head or row (D27-B, D28-B), and every place
  above states that in its own rules.
- `useHandover` finds a row's ⋯ by a `dots` selector read under the row; five
  are in use: the default `ROW_DOTS` (`:scope details.dots > summary`, Your
  devices and linked accounts), `:scope > .device-head > details.dots > summary`,
  `:scope > .device-main > …`, `:scope > .sb-row-head > …` and the app's
  `:scope > .server-menu-host > …`; a fold panel's (`PANEL_DOTS`) is a sixth.
  `useFocusReturn` is wired by the device row (its repairs box) and by the Cube's
  actions (`cubes/Actions.tsx`), which stay as they are.
- Tests read these classes, found by `grep` of `tools/ui-test/*.py`: `.device`
  in 22 files, 11 of which read its head's parts (`.device-head`,
  `.device-who`, `.device-name`, `.device-badges`, `.device-type-icon`,
  `.device-menu`, `.device-sub`), `.cfg-device` in 11, `.sb-key` in 4,
  `.notify-device` in 4 and `.sb-target-state` in 1; the places that stay as they
  are are read as widely, `.tile-head` in 17 files, `.cube-panel` in 20 and
  `.user-panel` in 19, and 12 files hard-code `summary > details.dots`.
- The app's rows are plain-script DOM: `li.server-row` from `connect.html`'s
  `tpl-server`, filled by `connect.js` (`serverRow`, `fillRow`), with one Preact
  root per row for the ⋯ alone (`rowmenu.tsx`); the Android tests
  (`ListTest.kt`, `EmulatorTest.kt`) read `.server-open` and `.server-menu-btn`.
  A probe's answer redraws the row while its ⋯ may be open or hold the focus.
- The Android bundle's `connect-parts.js` is made from `src/connect.tsx` and
  the 46 files it reaches, among them `shared/dots`, `handover`, `menu`,
  `badge`, `icon`, `problems` and `question` and `rowmenu.tsx`, and not
  `fold`, `tokens` or `identities`.
  `make ui` refuses a bundle in which a web-page global is left
  (`tools/uibundle/guard.go`), so a shared part for the app reads none.

### Who may do what with a user's password and second factor

Read for D56-D, D57-C and D59-A from `origin/main` after Blocks 15, 16 and 18
(#721, #719, #720) and from the branch of Block 17
(`claude/dropdowns-block-17-reset-password`, draft #722), on 2026-12-12.
Paths are under `internal/server/` unless they say otherwise.

What decides who may:

- `access` (`users_api.go:260`) holds the principal's `users` (`all`),
  `guests`, `passwords` and `integrations`, and `outranks`, the rank rule
  (`:283`, built at `:343`): an owner outranks every role, owner included, no
  other role outranks owner, and a role outranks one whose set is part of its
  own, an equal one included: "same or weaker";
- `mayManage(u)` (`:432`): `users`, or `guests` for a guest it reaches, with
  the rank rule, or `integrations` for an integration's user;
- `maySetPassword(u)` (`:440`): `users`, `passwords` or `guests` for a guest it
  reaches, with the rank rule; `integrations` sets none, an integration's user
  having no password of its own (`noWayIn`, `:168`);
- `mayReset` (`setupcode_api.go:30`): `users` with the rank rule, from a
  signed-in session that is not limited (`signedInOnly`, `:47`): a key used
  directly, an integration's call and an open server never (D79-A);
- `mayGivePasswordCode` (`setupcode_api.go:60`): `maySetPassword`, from a
  signed-in session that is not limited, never for an integration's user.

What each action asks of its caller, every yes held to the rank rule:

| Action | Route | `users` | `passwords` | `guests`, a guest | In v1.6 |
|---|---|---|---|---|---|
| Reset password, a pair | `PUT /api/v1/users/{name}` with `password` or `record` | yes | yes | yes | as it is |
| One-time code instead of password | `POST …/second-factor/code` with `replaces_password` (`mayGivePasswordCode`) | yes | yes | yes | as it is |
| Key only, the password removed | `PUT /api/v1/users/{name}` with `"password": ""` | yes | yes | yes | `users` alone, and the second factor and a pending code go with it (D56-D) |
| Reset 2FA | `DELETE …/second-factor`, another's (`mayReset`) | yes | no | no | whoever may set the password (D57-C, AP SecondFactor) |
| Prepare 2FA | `POST …/second-factor/code` with no `replaces_password` (`mayReset`) | yes | no | no | whoever may set the password (D57-C, AP SecondFactor) |

- An integration's user is outside the table: its Remove the password is the
  Key only row for it, `maySetPassword` as today, and the store refuses it a
  factor and a code (`ErrIntegrationUser`), so there is nothing to prune.
- Reset password asks the signed-in user's own password once in 5 minutes
  (`proofTTL`); One-time code instead, Reset 2FA and Prepare 2FA ask it always,
  from a session alone; a password removed never asks ("The password asked
  again", `docs/api-v1.md`).
- Today a holder of `passwords` alone is refused Reset 2FA and Prepare 2FA
  twice: in `targetUser`, where `postFactorCode` takes `needManage` for the
  plain code and `needPassword` for the one in place of the password, and in
  `mayReset`; D57-C changes both, in AP SecondFactor's hand.
- A removal of another's password asks the capability `users` of nobody today:
  `putUser` (`users_api.go:1016`) lets whoever `maySetPassword` through, and
  `SetPassword` with `""` and `RevokeSessions` follow in two transactions
  (`:1211`, `:1215`); the second factor and a pending code stay.
- The `second_factor_reset` warning is written by a reset
  (`resetSecondFactor`, `second_api.go:998`) and by the command line's
  `totp off`, and by no code (`postFactorCode`); `docs/api-v1.md`, "One-time
  codes", says "either" of a reset and a code, a line for AP SecondFactor to
  correct.

The states a user passes through, by what each action does to them (a plain
setup code stays through Reset password, `passwordSet` clearing only a code
that stands in place of the password):

```mermaid
stateDiagram-v2
    direction LR
    state "Password" as P
    state "Password and 2FA" as P2
    state "Password and setup code" as PC
    state "Code instead of password" as C
    state "Code instead, 2FA kept" as C2
    state "Key only" as K
    P --> P : Reset password
    P2 --> P2 : Reset password, the 2FA stays
    PC --> PC : Reset password, the code stays
    P --> C : One-time code instead
    PC --> C : One-time code instead, replacing the code
    P2 --> C2 : One-time code instead, the 2FA stays
    C --> P : the sign-in with the code, a new password
    C2 --> P2 : the sign-in with the code asks the 2FA first, then a new password
    P --> PC : Prepare 2FA
    P2 --> P2 : Prepare 2FA refused, 409 2fa_exists
    P2 --> PC : Reset 2FA
    PC --> P2 : the user enrols a new factor
    P --> K : Key only
    P2 --> K : Key only, the 2FA goes
    PC --> K : Key only, the code goes
    C --> K : Key only, the code goes
    C2 --> K : Key only, the code and the 2FA go
    K --> P : Reset password
    K --> C : One-time code instead
```

- The server takes `"password": ""` in any state; the box offers Key only for a
  user who has a password (D52-C), the first three.
- A user with an account at a sign-in provider signs in through it in every
  state, Key only included: the user view says `has_provider` and no more
  (`users_api.go:674`, `HasIdentity`), the accounts being listed by `GET
  …/users/{name}/identities` (`docs/api-v1.md`, "Users" and "Identities").

The risk of D57-C, and what the rank rule bounds:

- Massimo controls a heating system.
  The worst a user can do, where the install enables it, is restart the host
  or switch the heating.
- A manager who resets the password or the second factor of a same-or-weaker
  user, and then signs in as them, gains no capability: the target's set is
  part of the manager's own, by the rank rule.
  What is left is the impersonation, acting under another's name, which the
  audit rows and D59-A's finding, settled by `audit` alone, answer.
  That is a small risk, and the reason D57-C is taken.
- Key only gives no one-time code and no way in, it only takes ways in away, so
  D79-A's reason for a signed-in session alone (a key used directly must not
  hand out a code) does not apply: Key only asks no more of its bearer than a
  password removed does today, a session or a key.

### The password manager test of 2026-12-13 and 14

The owner tested a password form with the extension KeePassXC-Browser on
2026-12-13 and 14: 18 variants of the form on one sheet, in Chrome and in
Firefox on Windows, and the same sheet in Firefox on his Android phone.
The sheet is a throw-away page of his own, outside the repository, and is not
linked here; what follows is what it showed.
The code facts are those of `origin/main` on 2026-12-14.

- The real "Confirm with your password" box (`PasswordAsk`,
  `shared/passwordask.tsx`) is a modal `<dialog>` opened by `showModal()`
  (`Modal`, `shared/dialog.tsx`): the sheet's variant 9.
  In it the extension's icon does nothing when pressed, and an entry of its list
  fills only by Enter, a click closing the list.
  On the phone the manager offers its fill in that variant only after another
  field was filled.
- The same form works fully on the desktop and on the phone:
  - in a non-modal `<dialog>` opened by `show()` (variant 15);
  - in a modal look with no top layer (variant 16): a backdrop element, a fixed
    box, the rest of the page `inert`, the box outside the inert part;
  - in a plain floating box (variant 11), as the Reset password… box is.
- A `popover="manual"` box (variant 17: top layer, not `inert`) fails on the
  desktop, the list shown and an entry not filling, with no icon; on the phone it
  fills, but it is not modal, and the focus can go to any field behind it.
- So the cause is the top layer, not the page's `inert`:
  - the extension appends its icon and its list to `document.body`, and the top
    layer puts the box above them and takes their clicks;
  - `inert` on the page's own content does no harm while the extension's nodes are
    outside it: 16 is inert and works, 17 is not inert and fails, 9 is both and
    fails.
- The form's markup is sound.
  A hidden read-only username (`autocomplete="username"`) beside the password
  field (`autocomplete="current-password"`, `name="password"`) works (variant 1 is
  variant 4), and so do a visible empty and a visible pre-filled editable one
  (13, 14).
  A visible read-only username is worse (variant 3): the list fills another user's
  password, and the user stays.
  Today's markup stays.
- The extension's own limits, which no markup of ours changes:
  - it draws its icon on the fields in the visible area as the page loads, and on
    those a script inserts, a field out of view waiting for a redetect (zoom out
    and reload showed every field);
  - it drops its icon once another password field was filled by it: in the real
    box the owner had filled a password first, and the icon was gone, which is
    why the missing icon was not the box's markup;
  - it rewrites `autocomplete` to `off` on the password fields it manages, and the
    second field of a pair gets its list and no icon.
- Not tested: the app's own WebView (Chromium, with the platform's autofill and no
  extension; D65); another password manager; Safari; Chrome's own manager beside
  the extension, which was run with the extension off.

## Implementation Plan

Each block is built by a Sonnet sub-agent on a branch from `origin/main`
(Block 4 on a branch from that of Blocks 2 and 3; Blocks 7 to 14 from the
branch "Build order and bases" names; Blocks 15 to 21 from `origin/main`),
and an Opus sub-agent reviews its diff before the push.
Every block carries its texts in all six languages, its part of
`docs/ui.md`, and a CHANGELOG fragment; Block 19 has no text and no fragment,
and says why, and Block 20 has no text.
Commits are signed, cite `AP Dropdowns v<X.Y>, Block <n>`, the revision
current when the block ran, and end with `Assisted-by:` alone.
Locally the new and changed UI test files run, in the four cases;
the whole suite is CI's.

Blocks 1 to 6 were five pull requests by this text and seven as merged,
below.
Blocks 7 to 14 were a pull request into `main` each, which the owner
merged; their text below is as it was planned, with the corrections the
build and its reviews showed (which "What Blocks 7 to 14 became" lists), and
a line under each heading says where it was merged.
Blocks 15 to 19 were a pull request into `main` each, which the owner merged;
their text below is as it was planned but for Block 17's item 7, with the
differences "What Blocks 15 to 19 became" lists.
Blocks 20 and 21 are a pull request into `main` each, which the owner merges;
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

### What Blocks 7 to 14 became

All eight blocks are built and merged into `main`, on 2026-12-11 and
2026-12-12:

- Block 7 (#691), Block 8 (#696), Block 9 (#697), Block 10 (#699), Block 11
  (#698), Block 12 (#700), Block 13 (#707) and Block 14 (#692);
- and two follow-ups, "Appearance's ⋯ in the column's cell of its title
  row" (#711, D27-B) and "A Cube's ⋯ right-most in its head, the pill left
  of it" (#712, D28-B).

Each block's diff was read by an Opus sub-agent before its pull request.
Where the work differs from the blocks' text, which has been corrected where
it said what the code did and not what it was to do:

- **The ⋯ is right-most, always.**
  D27-B and D28-B moved Appearance's ⋯ into the column's cell of its title row,
  half the tint of the rows, and the Cube's ⋯ to the head's right end with the
  pill left of it; D27-A and D28-A's wording of the place is superseded.
- **One hand-over for the focus.**
  Block 13 carries `shared/handover.ts`: `useHandover` is the one way a
  panel, a row or an item that goes gives the focus on (its next sibling's ⋯,
  else the previous one's, else the list's Adder or the card's title), and
  `useFocusReturn` gives it back where a box that held it closes.
  They replace what the fold's `leaveTo` did with its own focus trail, and
  `rowgone.ts` (gone).
- **One question state for a menu of many.**
  `useAskWhat` (`shared/question.tsx`) is one `useAsk` and a `what` in state,
  which RolePanel, the Cube's `useCubeAsk` and Users share; Block 12's text
  of three `useAsk`s sharing ⋯'s button is no longer what the code does.
- **A question's Yes acts on what it asked about** (D25-A, Block 10): a role
  disabled meanwhile is not enabled by a Yes that asked about disabling it;
  Disable sends `disabled: true`.
- **What the fold hides** (Block 9): the capabilities' count includes the
  held switches and follows the draft, the fold opens also on a change made
  meanwhile, and the key just made stays until the next read of the list.
- **Texts** (Block 12): the four notices of the Cube's slots and clock
  (`cubes.slotsFull`, `cubes.slotsLow`, `cubes.clockAhead`,
  `cubes.clockBehind`) said "below"; they say "in the menu ⋯ above" in all six
  languages.
- **Tests the build found beyond the lists** (Block 11): `test_device_column`
  of `test_preferences.py` counted 11 cells where the device column has 10 once
  Appearance's last row is gone, and CI found it; "What every block of 7 to
  21 carries" now says to grep the whole of `tools/ui-test/` for what a part's
  structure, counts or selectors touch.
- **Tests that stood, and tests that changed,** against the lists of the
  blocks: `test_second_factor.py` (Block 10), `test_sign_in_resend.py` (Block
  11) and `test_wakeup.py` (Block 12) stood, though named; `test_users.py`
  changed in Blocks 8 (three lines), 10 (seven) and 11 (two), and
  `test_float.py` and `test_question.py` in Block 12.

What is verified: every block's UI tests, in the four cases, on Chromium;
the PRs' CI, in full, on `main`; the owner's own checks (D21).
The owner checked the new components in Firefox and in Chrome on Windows, and
in Chrome and Firefox on Android, on 2026-12-12 (D21).
Not verified: a real screen reader, and Safari (open point 1).

### What Blocks 15 to 19 became

All five blocks are built and merged into `main`, on 2026-12-12 and 2026-12-13:

- Block 16 (#719), Block 18 (#720), Block 15 (#721), Block 19 (#723) and Block 17
  (#722);
- and one follow-up, "An icon without a label is drawn as decorative" (#727,
  D60-A), of Block 19's part.

Each block's diff was read by an Opus sub-agent, and its findings were fixed
before its pull request was marked ready.
Where the work differs from the blocks' text, which stays as it was written but
for Block 17's item 7:

- **Key only's rule is D61-A's.**
  The text said `users` and the rank rule; the review found that a switched key
  could strip a factor with Key only and set a password next, and the rule is
  `mayKeyOnly`, which asks `mayReset` for a user with a factor (item 7, corrected);
  its refusals are `rankFail`'s, not `manageFail`'s as the text said.
- **One database connection.**
  The store has one (`SetMaxOpenConns(1)`, `docs/store.md`), so a function that a
  store transaction runs reads nothing from the store: a read inside it waits for
  ever, with `factorMu` held and every other request of the store behind it.
  The review found it in Key only's check, which read a role where the user's role
  had moved meanwhile; the roles are read before the transaction, and a moved role
  is refused (`roleMoved`).
  `UpdateUser`'s own closure still reads one for a request that is not Key only
  (`a.mayManage`, `users_api.go`), the same hazard, left as it was.
- **The list row's handle is gone.**
  AP AppPages' Block 14 (#724) took `mountRowHead`, `MassimoParts.rowHead`, the
  part's data path and `test_list_row.py` out again, its server row drawing
  `RowHead` through a part of its own; `RowHead`, `ListRow` and `RowBadge` stay.
  What Block 19's text says of the handle and its test is what was built, then
  removed.
- **The icon** is decorative where it has no label (D60-A, #727).

What is verified: every block's UI tests, in the four cases, on Chromium; the pull
requests' CI, which passed; the owner's check of the Reset password… box with
KeePassXC (open point 6).
Not verified: the app's own WebView with a password manager (D65), a real screen
reader and a phone's Safari (open point 1).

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

### What every block of 7 to 21 carries

- **Texts** in all six languages (`i18n/<lang>.json`), each key beside the
  keys it belongs to, so that two blocks do not meet at the end of a file.
  A ⋯'s button is named after what it acts on, as `users.menuLabel`
  ("Actions of {label}") and `backup.menuLabel` are.
- **Tests**: the new and changed UI test files run locally, in the four
  cases (1100 and 390 px, English and German), and `make ui-check` where a
  part changes; the whole suite is CI's.
  The builder greps `tools/ui-test/` for every test, helper or script that
  reads the structure, the counts or the selectors of the parts it touches,
  and runs those files too (Block 11's CI found a count of cells that the
  list had missed); the two guards, `go test ./tools/ui-test/idioms/` and
  `go test -run 'TestUI|TestParallelOrListed' ./internal/server/`, run
  before the push.
  The tests of the old buttons open the menu first (`choose_dots`), the items
  keeping their classes and ids so that the selectors stand.
  Each place that gets a ⋯ is held to the same checks:
  - ⋯, an item that asks, Escape: the focus is back on ⋯; Enter presses the
    action once, and a held-down Enter that opened the box presses nothing
    (Block 4);
  - a row or panel that goes while its menu is open, by a poll or a change
    from another browser, closes the box and leaves the focus on the next
    row's ⋯, else the previous row's, else the list's Adder or the card's
    title (`useHandover`; from Block 18 on, the card's ⋯ before its title,
    for the three lists that lose their Adder);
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
  at most three lines, not reflowed; Block 19 carries none and says why.
- **Android**: a block that changes a file under `src/shared/` runs CI's
  Android job (`ci.yml`, `appfiles`).
  A shared part written or changed here reads no global of the web page, so
  that AppPages' guard passes if the app's bundle ever takes it.
- **The server and the store**: a function that a store transaction runs reads
  nothing from the store, which has one connection ("What Blocks 15 to 19
  became"); Go tests run focused, at `nice` 10, and the whole suite is CI's.
- **The commit** cites `AP Dropdowns v1.4, Block <n>` for Blocks 15, 16 and 18
  and Block 17's first commit (v1.3 for the built 7 to 14, v1.5 for Block 19),
  `AP Dropdowns v1.6, Block 17` for Block 17's follow-up commits and
  `AP Dropdowns v1.7, Block <n>` for Blocks 20 and 21, and ends with
  `Assisted-by:` alone.

### Block 7: The ⋯ button's fill

Built and merged (#691).
Branched from the plan commit alone.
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
   dark; `--card`, the generic rule's colour, is lighter than `--card-head`
   in the one and darker in the other, a step away from `--fg` in both,
   so that a hovered ⋯ filled with it would lose the fill it has at rest.
   It weighs (0,3,1), more than the generic rule, so it wins wherever both
   match; the border stays `--line`.
3. The focus ring (`:1959`), the busy ring (`summary.busy::after`, `:1966`)
   and the server backup's `line-height` (`:894`) stay.
   Nothing guards the ⋯ against a user's scheme: `CONTRAST_PAIRS` in
   `theme.js` holds no pair of `--card-head` with `--fg` (its pairs are
   background and foreground, accent, the fills and the notices), and the
   user's own schemes edit `--card-head`.
   On a room tile's head, which has that same grey, the ⋯'s border (`--line`
   against `--card-head`) measures about 1.2:1 in the light and the dark set
   (1.18 and 1.17) and 4.6 and 4.9 in the contrast schemes: a faint edge.
4. Docs: the `Dots` row says the fill.

**Verification:** `test_dots.py`, in the four cases, as every block's tests
run: the ⋯'s computed fill is `--card-head` and its border 1 px `--line`, on a
key's row, on a Cube backup's and a server backup's, and on a room tile's
head, in the light and the dark set; hovered and open, its fill is the one
mix of `--card-head` and `--fg`, and differs from `--card-head`, in both
sets.
No part changes.

### Block 8: Section titles and one fold

Built and merged (#696).
Branched from the plan commit alone.
Changed `src/shared/` and `src/profile/`: "Who is told" below.

1. A shared title, in `src/shared/` (its name and file are the builder's,
   its row in `docs/ui.md`): an `h3` of one class, which is not
   `section-title`, the cards' own.
   It has the look of today's `.notify-group`: muted, 1 rem, weight 600, a
   line above, none above the first only where the title heads Notifications
   (`.notify > .group-title:first-child`, `style.css:2785`).
   Sessions and keys, `muted small` today, gets bigger by it.
   It takes the text, an `id`, and `end`, content at the right end of its
   row: a ⓘ, a button.
   A ⋯, a `details`, does not go in `end`: an `h3` takes phrasing content, and
   a `details` is not.
   As built it also gives its text's `id` (a counter id for `aria-labelledby`)
   and a `titleRef`, which `ColumnGroup` and `Identities` pass on.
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
   - Appearance: `ColumnGroup` (`shared/column.tsx`) draws the title alone
     in its first cell, and gives the other cell, the one over the "only on
     this device" column, to what the caller passes as `cell` (D27-B: the ⋯);
   - Backups, Targets and Keys of the server backups (`h4.sb-group-title`;
     the title's bottom padding goes from 6 to 2 px).

   The rules `.notify-group`, `.sb-group-title` and
   `.col-group > span:first-child` go with them, and `.user-tokens-box` and
   `.user-identities-box` lose their `padding-top: 8px` and `border-top`.
   Not replaced: the cards' own titles, `ColumnHead`, and the `h4`s of
   Integrations (waiting, found, users inside a panel), which head lists in a
   card and not the sections the owner named (D37-A); the pull request says
   so.
3. My profile's ⓘ of Sessions and keys (`help="profileTokens"`) moves from
   behind Create key to the title's `end`, its text under the title, so that
   Block 9's fold hides nothing the user needs.
   `Identities` has its own `help` prop beside `end` for Linked accounts'.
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
Found by `grep` for the ids kept: `test_second_factor.py`,
`test_password_rule.py`, `test_password_eye.py`, `test_password_names.py`,
`test_parts_guard.py` (`#me-factor-title`, `#me-password`),
`test_personal_updates.py`, `test_users.py`, `test_profile_help.py`.
Changed in the build: `test_profile_help.py` (the ⓘ in the title),
`test_users.py` (three lines), `helpers.py` (a new kit helper,
`animations_done`, which waits for a transition before a style is read) and
the new `test_group_title.py`; the others stood.
`make ui-check`.

### Block 9: New API key and Capabilities are folds

Built and merged (#697).
Branched from Block 8's branch: it uses the foldable and the title's `end`,
and changes `shared/tokens.tsx`, which Block 8 changes.
Changed `src/shared/tokens.tsx`: "Who is told" below.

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
   The box stays above the fold until the next read of the list.
3. The fold's open state is live and outlives a redraw,
   as `profile.passwordOpen` does, and is reset at sign-out;
   it is kept per user (a user's panel holds one for each).
   What is typed stays the part's own state.
4. A role's Capabilities (`RoleForm`, `src/admin/Roles.tsx:121-125`) is a
   closed `Foldable`: the label, the `Choices` grid and `Meanwhile` are its
   body, its summary the label with how many capabilities the role holds
   (a new plural key, D32-A): the count includes the held switches
   (`capCount` and `includedHint`) and follows the draft, not the stored set.
   The owner role has it too, closed.
   `NewRole` keeps its grid as it is (D38-A): its set is what the form is
   for.
5. It opens by itself where the role's draft of the set differs from the
   stored one, where a change made meanwhile on the server arrives
   (`set.meanwhile`), and where the unsaved dialog or `openRole`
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
`test_sign_in_resend.py` open the fold first (`open_fold`), and about eight
of them had a `> summary` selector that now met the fold's own summary
(the pull request changed 13 test files in all);
`test_parts_guard.py` types into every field shown, which a closed fold's
are not.
Docs besides the common ones: `docs/homeassistant.md`, two lines.
`make ui-check`.

### Block 10: ⋯ in the head of Providers, Roles and Integrations

Built and merged (#699).
Branched from Block 9's branch: Roles is changed by both, and Providers, done
first, sets the pattern for Roles, Integrations, Block 12 and Block 13.
The order inside the block is Providers, Roles, Integrations.

1. The head's ⋯, as the server backup's is (the pattern of "A ⋯ in a fold's
   head"):
   - `FoldHead` takes a `menu`, and one class draws the head as the server
     backup's grid does (`style.css:889-894`): the chevron, the name and
     badges that wrap, ⋯ top right at 390 px as well;
   - `keepFold` goes from `serverbackups/Backups.tsx` to `src/shared/dots.tsx`;
     it takes the click event alone (`keepFold(ev)`), no selector, and the
     server backups use it.
2. Providers (`admin/Providers.tsx`): Remove (`.remove-provider`) goes into ⋯.
   `ask` and its `held` move from `ProviderForm` to `ProviderPanel`; the item
   opens the fold (`ui.open = true`) and asks, the question floating from ⋯
   with its markup in the body.
   While it sends, the form's Save and Reset are held.
   After Yes the panel is gone: the focus goes to the next panel's ⋯, else
   the previous one's, else the Adder (or the card's title).
   The footer keeps Reset and Save.
3. Roles (`admin/Roles.tsx`; D25-A): Disable or Enable (`.disable-role`) and
   Remove (`.remove-role`) go into ⋯, in that order.
   - The owner role has no ⋯; a built-in role, or one with users, has no
     Remove, as today; these conditions are in the markup, and Disable is
     gated by `can("roles.disable")`, not by `needs-roles-disable`.
   - Disable asks, as a warning, where the role has users, saying that they
     are refused until it is enabled again (`roles.disableConfirm`, new);
     Enable never asks.
     A Yes acts on the state its question named: Disable sends `disabled:
     true`, never a toggle read as Yes is pressed.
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
(`revoke-integration`), `test_users.py` (seven lines: the head's measure of
its badges), `test_oidc.py` (one `> summary`),
`test_server_backup_targets.py` (the focus on ⋯), `test_parts_guard.py`.
`test_second_factor.py` drives the roles' forms and stood.
No test pressed Disable or Enable before the new `test_head_dots.py`.
`make ui-check`.

### Block 11: ⋯ on Linked accounts, Your devices and Appearance

Built and merged (#698); Appearance's place was then changed by D27-B (#711).
Branched from Block 8's branch: it needs the title's `end` and
`ColumnGroup`'s, and changes `identities.tsx`, `Notify.tsx` and
`Appearance.tsx`, which Blocks 9 and 10 do not; it runs beside them.
Changed `src/shared/` and `src/profile/`: "Who is told" below.

1. Linked accounts (`shared/identities.tsx`, `Row`; D26-A), in My profile and
   in a manager's Users panel: the row's buttons are a ⋯ at the right end of
   its first line (`.identity-buttons` stays as the wrapper that holds
   Change's box and the ⋯), holding, in this order:
   - Change… (`.change-identity`), only where the caller gives `changes` and
     for an identity no sign-in used yet: its form floats from ⋯, which
     `changeRef` becomes; it closes by Cancel, a tap outside or Escape, no
     second press of the button any more; Remove is off while it saves;
   - Link {name} again (`profile.linkAgain`, `data-provider`), where the
     caller gives a link (My profile's, not in the app), the identity is
     bound and its provider enabled; it turns (`relink.busy`) until the
     POST answers, and stops where the page navigates away
     (`location.assign`); a provider with two bound identities shows it on
     both, one call;
   - Remove (`.remove-identity`), last, asking as it does today.

   The line `Details` after the row stays.
2. `LinkButtons` (`profile/Profile.tsx:212`) keeps "Link {name}" for a
   provider with no bound account, below the list.
   The group's ⓘ (`profileLinked`) is in the title's `end` always (D36-A), so
   that it does not move when the last provider is linked, and the app, which
   has no buttons, has it in the same place; `Identities` gives it by its
   own `help` prop, beside `end`.
   D26-A's own wording, D36-B, leaves it after the buttons while there are
   some and moves it to the title where none is.
3. Your devices (`notify/Notify.tsx`, `Device`): Remove is a ⋯ at the right
   end of the name line, one item, no question (D12-A, unchanged); ⋯ turns
   while it runs.
   The row goes after the read; the focus goes to the next device's ⋯ or the
   section's title.
   Removing this browser's own device still ends its subscription
   (`removeDevice`, `notify/send.ts:289`).
4. Appearance (`prefs/Appearance.tsx`; D27-A, then D27-B): a ⋯ in the title
   row, the right-most item of it, in the column's cell of that row, centred
   above the rows' switches (`ColumnGroup` takes it as `cell`; the title
   stays alone in its first cell; the cell has half the rows' tint, 3.5 %
   against 7 %; without the column, the cell stays for the ⋯, flush right and
   untinted):
   - Customise… (`#scheme-customise`), which toggles the editor: while it is
     open the item reads "Close the editor" (a new key) and carries
     `aria-current`, a menu item having no `aria-expanded`;
   - Export (`#scheme-export`);
   - Import… (`#scheme-import`): the `FileButton`'s input (`#scheme-file`)
     stays in the page outside the menu's list, which is `display:none` while
     closed, and the item's click gives ⋯ the focus first, then opens the file
     choice, and then the menu closes.

   The last row (`DevRow last`, `div.scheme-actions`) goes, the preview row
   of `iconFactor` becoming `last` for the column's rounded foot
   (`.col-last`, `style.css:2617`).
   The editor's Reset, Delete, Close and Save as stay.
   `help.scheme` names the three: still true.

**Verification:** `test_dots.py` gains the rows of Linked accounts (in My
profile and in a manager's panel) and of Your devices, and Appearance's ⋯ in
the column's cell (`test_appearances_menu`, and
`test_appearances_menu_without_the_column`, D27-B); `test_group_title.py` holds
the cell and the title alone in the first one; the file choice opens from
Import… in Chromium (a Playwright file chooser).
Changed, found by `grep`: `test_admin_updates.py` (`remove-identity`,
`change-identity`: Remove off while Change saves, the focus back on ⋯),
`test_oidc.py` (`change-identity`, and `#profile-identities
button[data-provider]` at lines 326 and 352 to 355, the "Link again" text),
`test_personal_updates.py` (no Link in the app; customise, import),
`test_users.py` (two lines: `.profile-link-buttons`), `test_notifications.py`,
`test_appearance.py` (customise, export, import), `test_parts_guard.py`, and
`test_device_column` of `test_preferences.py`, which counts the cells of the
device column and counted 11 where the column has 10 once Appearance's last
row is gone; CI found it, which is why "What every block of 7 to 21 carries"
says to grep `tools/ui-test/` for counts.
`test_sign_in_resend.py` stood.
Docs besides the common ones: the "Linked accounts" bullet of My profile, the
`Identities`, `ColumnGroup` and `FileButton` rows, `help.profileLinked`,
`docs/oidc.md`.
`make ui-check`.

### Block 12: A Cube's actions in a ⋯ in its head

Built and merged (#700); the ⋯'s place was then changed by D28-B (#712).
Branched from Block 10's branch, for the head pattern, `keepFold` and the
grid class it makes; no file in common with Block 11.
Built last of the first group (D34-A): it is large, about 74 lines of tests
in 15 files (counted under "Verification").
Changed `src/shared/`: `repair.tsx` by one export, and `dots.tsx`, which
Block 10 already changed.

1. One ⋯ in `Head` (`cubes/Panel.tsx`), the right-most item of the head, the
   problems pill (`span.cube-pill`) left of it (D28-B; D28-A had it left of
   the pill), on Cube settings and in the Cubes list alike.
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
   Repair… in a Cube that is folded in the list opens the panel and shows an
   open box: it never closes one the user cannot see (`if (!(folded &&
   repairing)) toggleRepair(...)`).
4. The questions of Set the clocks, Reboot and Remove float from ⋯ (D28-A).
   A closed `details` does not draw its body, so their markup is not in the
   body: it is drawn in the head, beside ⋯ (`span.cube-asks`), and one
   `useAskWhat` (one `useAsk` and a `what` in state) holds the three, its
   `ref` ⋯'s button, the head drawing the question `what` names.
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
   After Remove's Yes the panel is gone: the focus goes to the next Cube's ⋯,
   else the previous one's, else the card's title (Block 8's title takes it),
   and on Cube settings to the Cube chooser, `#cube-choice`.
5. `div.cube-actions` of the body goes: `Actions.tsx` is split into the ⋯'s
   items and questions (drawn by `Head`) and what stays in the body.
   Layout, in `style.css`, as it is since D28-B:
   - the head's grid gets a cell: chevron, name, pill, ⋯ (`auto
     minmax(0,1fr) auto auto`), the ⋯ at `grid-column: -2`, the right-most;
     a role that sees no item has no ⋯ and no empty column for it (a
     `:not(:has(> details.dots))` variant of the grid);
   - the `.cube-page` overrides that name columns change with it: the head's
     `grid-template-columns`, `.cube-page .cube-head-who` (column 1),
     `.cube-page .cube-pill` (column 2) and `.cube-page .cube-dots`
     (`-2`); the badges' row (`1 / -1`) and the narrow layout keep their
     place: at 390 px ⋯ is top right, the pill left of it;
   - the classes are `cube-dots` (the ⋯), `cube-asks` (the questions' place
     in the head, `display: contents`) and `cube-work` (the body's one
     element, below);
   - the rules of the row go (`:837-841`: the flex row, the
     `display: contents` of `.cube-pairing`, `.cube-refresh`, `.cube-reboot`,
     `.cube-repair-area` and `.cube-repair`, and the `order` and `flex-basis`
     of the pairing's parts and of the repairs box);
   - `.cube-pairing` and `.cube-repair-area` go into one element of the body,
     `div.cube-work`, which takes the grid area `actions` and the
     row's `border-top` and `padding-top`, and is drawn only while the
     pairing shows a form, a run, a message or a device, or the repairs box
     is open, so that no empty row stays under the facts and the form.
6. The Repair… button of a device row (`RepairButton`, in rooms) is
   untouched here; Block 13 replaces it.
7. The four notices of the Cube's slots and clock that said "below"
   (`cubes.slotsFull`, `cubes.slotsLow`, `cubes.clockAhead`,
   `cubes.clockBehind`) say "in the menu ⋯ above", in the six languages.

**Verification:** a new `test_cube_menu.py`, on both pages: the items in
their order for a role that holds all, and for roles holding some (a role
with only `pair`, one with `restart` and `repair`); no ⋯ and no lone
separator where a role holds none; the pill is left of the ⋯ and the ⋯ is the
head's right-most item (D28-B); the three questions float from ⋯ with the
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
`test_repair.py`, `test_repair_updates.py`, `test_sign_out_late.py` and
`test_system_layout.py`; `test_wakeup.py`, named by this text, stood.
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

Built and merged (#707), on the owner's `EXEC` (D33-F), after Blocks 10 and
12 were merged.
It branched from `main`: it took their head pattern and the Repair… item;
its first step was to read the list again against that tree, which is what
the corrections below say.
Changed `src/shared/`: `handover.ts` (new; `rowgone.ts` gone), `fold.tsx`,
`question.tsx`, `repair.tsx` (`RepairButton` gone), `identities.tsx` and
`menu.tsx`: "Who is told" below.

1. Users (`admin/Users.tsx`): a ⋯ in the user's panel head with Remove user
   (`.remove-user`), Reset second factor (`.reset-second`, its question
   holding the choice of the keys), Make a one-time code (`.make-code`, which
   asks only where a good one exists), Use a code instead of the password
   (`.code-instead`) and Remove the password (`.remove-password`, an
   integration's user), each by the conditions it has now and each asking as
   now.
   The five `useAsk`s go up from `UserForm` to the panel as one `useAskWhat`
   (`shared/question.tsx`: one `useAsk` and a `what` in state, which a role's
   panel and the Cube's `useCubeAsk` share).
   The panel then holds two kinds of ⋯, the head's and its token rows':
   `dots_button(at, own=True)` and `choose_dots(at, item, own=True)` look at
   the container's own (`:scope >`); they are in the kit since Block 10.
2. The server backups' targets (`serverbackups/Targets.tsx`): Test
   (`.sb-target-test`, off while the form holds changes, the "save first"
   line staying and described by it) and Remove, which asks; Trust host key,
   the primary button of its notice, stays.
3. The server backups' keys (`serverbackups/Keys.tsx`): Remove, owner only,
   asks; Confirm, the primary button of a pending key, stays.
4. The rows of the devices without a room (`rooms/Unlisted.tsx`): Put into a
   room…, Remove from the Cube (asks) and Repair…; Lock or Unlock and New
   batteries, which these rows had through the shared `DeviceRow`, are in it
   too.
5. Room settings → Devices (`rooms/ConfigDevices.tsx`): Remove from the Cube,
   which asks, leaves the form's footer for a ⋯ in the device's head; Reset
   and Send stay.
6. The device rows of a room tile (`rooms/Devices.tsx`, `div.device-actions`):
   New batteries where offered, Lock or Unlock for an RT or a WT (the row
   shows no state, the badge does, and it is not used daily) and Repair…,
   which calls Block 12's `toggleRepair`; `RepairButton` no longer exists.
7. One hand-over of the focus, `shared/handover.ts`:
   - `useHandover` is the focus's way out of a row, a panel or an item that
     goes: the next sibling's ⋯, else the previous one's, else what the part
     names (the list's Adder, the card's title; `cardHead`), given after the
     drawing that takes the item away; it replaces what the fold's `leaveTo`
     did with its own focus trail (`leaveTo` stays as the fallback a fold
     gives it), and `rowgone.ts`;
   - `useFocusReturn` gives the focus back to an element where a box that held
     it closes (a repairs box's Close).
8. Every item keeps its class; every ⋯ is gated by `can()` in the markup and
   asks where its button did; the rest of "What every block of 7 to 21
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

Built and merged (#692).
Branched from the plan commit alone: besides texts, tests and docs only
`src/backups/Backups.tsx` changed, and no file under `src/shared/` (D35-A),
so CI's Android job did not run for it.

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
   `tn("restore.send", n)` as today, off only while Yes is sent
   (`disabled={ask.sending.busy}`).
   It is drawn while `n > 0 && (!run || ask.sending.busy)`, so that it is
   still in the page as `sendRestore` sets `run`: a box whose button has
   gone is closed with it (`place()` of `popup.ts`), and the rule that only a
   sign-out closes a box while Yes is sent would not hold.
   Cancel stays under `!run`.
2. `{ask.asking && <Question kind="warning" … />}` beside Send, for a plan
   of a stored backup and of a file alike: Yes is `tn("restore.send", n)`
   again, and `onYes` awaits `sendRestore(place, serial)`, then
   `ask.done()`.
   The text is new keys, in six languages, `restore.askStored` and
   `restore.askFile` with their plurals: that it sends n commands, and what
   they change, the Cube's settings becoming the backup's (or the file's).
   It does not repeat `restore.cost`, which the box shows under the steps;
   where `c.loaded && c.history` holds it adds `restore.askKept`, that the
   Cube's configuration from before is kept first as a backup
   (`before_restore`, `docs/api-v1.md`, "Backups").
   A plan that changes or goes while its question is open takes the question
   back (`useEffect(() => { if (ask.asking) ask.done(false); }, [p])`).
3. The focus goes to elements that take it already, so nothing under
   `src/shared/` changes (`ResultLine` takes no `ref` or `tabIndex`):
   - Cancel, Escape: `ask.done` gives it back to Send; a click outside leaves
     the focus where the click put it;
   - Yes, accepted: `run` stays set and Send goes, so `ask.done` finds its
     button gone and gives the focus to `ask.row`, which the plan's title
     (`p.restore-title`) takes as its `ref`: `useAsk` holds it tabindex
     -1 while it has the focus;
   - Yes, refused: `run` is null again, Send is back and takes the focus,
     the plan and the line `restore.refused` as they were.
4. `docs/ui.md`: the Cube backups text ("sends nothing until Send N
   commands") and the table of "Questions before an action".

**Verification:** `test_backup.py` (line 83: its `.restore-actions button`
`.last` is Cancel, not Send, and stands) and `test_admin_updates.py` (lines
1228 and 1265, `.restore-plan .restore-actions button.primary`): Send asks,
in the Cube settings' box and in Maintenance's alike (`place`); Cancel and
Escape send no request and give Send the focus, a click outside sends none and
leaves the focus where it went; Yes sends it once,
and Enter on it presses it once; Send stays in the page while Yes is sent;
once the request is accepted the focus is on the plan's title; a refused
restore (a stubbed error) leaves the plan, says `restore.refused` and gives
Send the focus; a file's plan asks too.
The tests that press Send now press Yes after it.
`make ui-check`.

### Block 15: A Cube head's problem pile wraps beside its name

Built and merged (#721).
Branches from `origin/main`, on the commit of this revision (D40-A).
CSS and one move in the markup: nothing under `src/shared/` changes, so CI's
Android job does not run for it and nobody is told (D39-E).

The Cube's head has the problem pile in a column of its own beside the
name's, which on a 390 px phone with several problems leaves the name about
130 px.
A device row's head lets its badges drop to a line of their own where they
do not fit beside the name, right-aligned, with the ⋯ staying where it is
(`.device-who` and `.device-badges`, `style.css:1916-1921`); the Cube's head
does the same.

1. `cubes/Panel.tsx`, `Head`: `span.cube-pill` goes inside `span.cube-head-who`,
   after the name, the serial and the radio budget.
   The head's children are then the name's `span`, the ⋯ and the source's
   badges.
   The pile's own `onClick` (`keepPanel`) and the head's guard
   (`keepOpen`, `.closest(".cube-pill, .dots")`) stay as they are.
2. `style.css`, in the head's rules (`:819-830`, `:844-861`):
   - `.cube-pill` loses its cell (`grid-column`, `grid-row`, `align-self`) and
     takes `margin-left: auto`, as `.device-badges` has it, keeping
     `display: inline-flex` and `:empty { display: none }`;
     `.cube-head-who` stays the wrapping flex it is (`gap: 4px 10px`);
   - the grids lose the pile's column: the list's head is chevron, name, ⋯
     (`auto minmax(0,1fr) auto`) and without a ⋯ chevron and name; Cube
     settings' is `minmax(0,1fr) auto` and `minmax(0,1fr)`; the ⋯ stays at
     `grid-column: -2`, `align-self: start`, top right whatever wraps, and
     the source's badges keep their row under both;
   - `.cube-page .cube-pill` goes, `.cube-pill .problems-list { right: 0;
     left: auto }` stays: the list opens under the pile at its right edge.
3. Not changed (D39-E): the room tile's head, `shared/problems.tsx`, and
   anything under `src/shared/`; no `orientation` prop, no container query.
4. Texts: none.
   Docs: `docs/ui.md`, Cubes, in the two places that say where the pill is
   (the head's "serial, radio budget, its pill and, right-most, the menu ⋯"
   and "the head's right-most item, right of the problems pill").
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-15.md`,
   not reflowed:
   "A Cube's problems in its head wrap under its name where they do not fit
   beside it, as a device row's badges do, and the ⋯ stays at the top right."
   Commit: "A Cube head's problem pile wraps beside its name, the ⋯ staying
   right-most" (below).

**Verification:** `test_cube_menu.py` (about lines 81-92): "the pill left of ⋯"
holds by x and not by top: the pile's right edge is left of the ⋯'s left edge,
the ⋯'s right edge is the head's right-most, and the ⋯ is no longer the
pile's next sibling (that line goes); a new case at 390 px with a long Cube
name and several problems (the `reads.cube(…, problems=[…])` fake of
`test_cubes.py`): the pile is on a line of its own under the name, its right
edge left of the ⋯'s left edge, the ⋯ right-most and at the head's top, no
horizontal scroll, and the pile's list opens inside the window; at 1100 px a
pile that fits stays on the name's line, at its right end.
`test_cubes.py::test_cube_head_pill_top_right` (about lines 564-590) asserts
that the pill's left edge is at or past the name's box's right edge and its
top on the name's line, which no longer holds: it is rewritten for the pile
inside the box.
Sixteen sites in ten files click the centre of `.cube-head-who` to fold a
Cube (`helpers.py:2259`, `test_cube_page.py`, `test_cube_menu.py`,
`test_cube_updates.py`, `test_pairing.py`, `test_parts_guard.py`,
`test_repair.py`, `test_repair_updates.py`, `test_system_layout.py`,
`test_ways.py`): with the pile in the box the centre can land on it, which
opens its list and folds nothing; those files are run, and where one fails
the click goes to the serial (`.cube-head-who > .mono`) through one kit
constant, not at each site.
The tests that read `.cube-pill` as a descendant stand (`test_cube_updates.py`,
`test_cubes.py`, `test_parts_guard.py` lines 562 and 637, `test_unsaved.py`):
they are run, in the four cases (390 and 1100 px, English and German), with
the others that grep of `cube-pill`, `cube-head-who` and `.cube-dots` in
`tools/ui-test/` finds.
`go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
./internal/server/`, then `make ui-check`.

### Block 16: The password field's look, and the password box's text

Built and merged (#719).
Branches from `origin/main`, on the commit of this revision.
It ships first of the two password blocks (16 and 17): small, look and words
only, no behaviour.
Changes `src/shared/password.tsx` and `src/shared/passwordask.tsx`, so CI's
Android job runs and the sessions of "Who is told" are told before it is
built.

1. The frame (D51-A), in `style.css` (`:1985-1995`, `:2080-2102`,
   `:2133`):
   - `.pw-box` is the field's frame: the border, the radius, the fill, the
     `:focus-within` ring that `:focus-visible` draws on an input,
     the invalid look (`.pw-box > input[aria-invalid="true"]`, which today
     sets the input's border and outline) and the disabled one move to it,
     as `.pw-box:has(> input[aria-invalid="true"])` and the like;
   - the input inside is borderless, outline-less and shorter, with no
     right padding for the buttons (`.has-eye` 42 px, `.has-dice` 42 and
     80 px go);
   - the eye (`button.pw-eye`) and the dice (`button.pw-dice`) are flex
     neighbours of the input, in the flow, none `position: absolute`, with
     their size, hover, focus ring and 20 px icons as they are;
   - the markup stays `pw-box > input + pw-dice + pw-eye`, the dice before
     the eye, which the tests' `.pw-box:has(> #id) > .pw-eye` read;
   - a password manager's icon, which it draws at the input's right edge,
     then sits left of the dice and the eye (KeePassXC);
   - for everyone, no preference; the owner checks it with KeePassXC on the
     pull request.
   Every password field of the page and of the app draws the part, so all of
   them change: the sign-in card's, My profile's, the first owner's, the
   password box's and Users'.
2. The box's text (D50-A), in `shared/passwordask.tsx`:
   - the bodies of the password (`WithPassword`), of the provider
     (`WithProvider`, with its text for the app) and of none (`WithNone`)
     draw one lead line, `<p class="password-ask-lead">`, a new key
     `passwordAsk.lead`, "This change requires your authorization.", above
     their `p.password-ask-text`, which keeps its one key's text alone;
   - the first body (`FirstPassword`), the code's (`WithOneTimeCode`) and
     the second step's form (`Code`) draw none and keep their own title and
     text;
   - `passwordAsk.text`: "Enter the password of {user} to confirm.";
     `passwordAsk.providerText`: "Sign in again as {user} through your
     provider; then make the change again."; `passwordAsk.firstText`: "This
     server has no password yet. Set the password of {user}: from then on it
     confirms every change that needs authorization."; `providerApp` and
     `noneText` stand;
   - the lead is its own element because six tests read
     `.password-ask-text` as exactly one key's text (below).
3. Texts: the four keys in all six languages (en, de, fr, it, nl, pl): the
   words "gives access" become the language's "needs authorization".
   Docs: the `PasswordInput`, `PasswordField` and `PasswordAsk` rows of
   `docs/ui.md` (`:4936`, `:4965`), where they say the eye is "inside the
   field at its right end".
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-16.md`,
   not reflowed: "The eye and the dice of a password field sit beside its
   input, in one frame, so that a password manager's icon is not under them;
   the password box leads with "This change requires your authorization.""
   Commit: "A password field's eye and dice sit beside its input, and the
   password box leads with one line" (below).

**Verification:**
- Must stay green unchanged, and run: the six reads of `.password-ask-text`
  as one key's text: `tools/ui-test/test_connect.py` at lines 3178
  (`passwordAsk.text`), 3212 (`passwordAsk.providerApp`) and 3334
  (`passwordAsk.codeText`), `tools/ui-test/test_second_factor.py` at 721
  (`says(again, "dialog.password-ask .password-ask-text",
  "passwordAsk.codeText", …)`), `tools/ui-test/helpers.py` at 2870
  (`answer_ask`) and `tools/ui-test/test_password_ask.py` at 204
  (`passwordAsk.noneText`); the lead line is outside that `p`, so they pass
  as they are.
- A new check, in `test_password_ask.py`: the lead, with its key's text, in
  the password, the provider and the none bodies, and none in the first, the
  code and the second step's bodies; the four changed texts; six languages.
- The app tests read no eye or dice position and no frame class, only ids and
  names: a `grep` of `app/`, `tools/app-emulator`, `tools/app-phone` and
  `test_connect.py` for `pw-eye`, `pw-box`, `pw-dice`, `has-eye` and
  `has-dice` finds none, so the look has no app test to adapt.
- Changed: `EYE_STATE` of `helpers.py` (about lines 3784-3796), whose
  `inside` compares the eye's rectangle with the input's (`fr.right - er.right
  < 8`): it compares with the box's, and the input's right edge is left of
  the eye's and the dice's left edges; `test_password_eye.py:303`
  (`outlined`, the input's border colour read red): it reads the box's, and
  the frame draws the focus ring on `:focus-within`.
- Run, and read: `test_password_eye.py` (lines 95, 284, 466, 479, 510-528),
  `test_password_suggest.py` (lines 124, 146, 224, 644-656; line 361, the
  dice before the eye by x, stands), `test_login.py:927`,
  `test_first_owner.py:527`, `helpers.py:3405` and `:3800`, which read
  `.pw-*`; the whole of `tools/ui-test/` is grepped for `pw-` and
  `password-ask`.
- In the four cases; `go test ./tools/ui-test/idioms/` and `go test -run
  'TestUI|TestParallelOrListed' ./internal/server/`; CI's Android job.

### Block 17: Reset password…, Key only, Add user with the pair, Reset 2FA… and Prepare 2FA…

Built and merged (#722): items 1 to 6 as v1.5 had them (the create-password
part, the box, the renames, the pair in Add a user and the tests), then v1.6's
changes to items 1 to 3 and 6 and its items 7 to 9, in follow-up commits of the
same branch, the last of which hold D61-A's rule and the review's fixes.
Its text below is as it was planned but for item 7, which says what was built
(D61-A), and for two things Block 21 changes: Key only asks first (D63-B, item
3) and writes the reset's finding (D64-A, items 7 and 9).
The pull request carried the commits of v1.5 and v1.6, which are on `main`.
Changes `src/shared/` (a new part), `src/admin/` and, from v1.6, the server
(`internal/server/users_api.go`) and the store (`internal/store/`), so CI's
Android job ran; large, with about 96 lines of tests that fill the password
fields of Users.

1. The create-password part (D44-A), in `src/shared/` (built as
   `src/shared/createpassword.tsx`, `CreatePassword` and `useCreatePassword`,
   its row in `docs/ui.md`): the select "Signs in with" (`users.signInWith`,
   whose options say `login.password` and `code.label`, as `NewUser` had it
   inline) and, shown for Password, `NewPassword`: the new password and its
   repetition, one eye, the dice, the rule's line, the pair's mismatch line.
   The caller keeps the state (the choice, the two values) as `NewUser` does;
   the part reads no global of the web page, so that AppPages' guard passes
   if the app's bundle ever takes it.
   The select has three values (D52-C), each of which the caller offers or
   leaves out, and one of which it starts at: One-time code (a signed-in
   session's to give, as now), Password and Key only.
   Key only reads "Key only" in New user, with the hint "No password: the user
   acts through API keys only", and "Key only – removes the password" in the
   Reset password… box, which offers it only for a user who has a password and
   a caller with `users` and rank (D56-D, item 8);
   with it chosen the pair is hidden, as it is with the code.
2. New user (`NewUser`): the inline select and the single field go; the part
   takes their place, with ids kept, `user-new-how` and `user-new-password`,
   the repetition at `user-new-password-again`.
   Create sends the password registered by OPAQUE, or the one-time code, as
   it does; the choice starts at One-time code for a signed-in session, as
   now (SecondFactor.D111-B); Key only makes a user with keys only (D52-C):
   Create sends no password, as an empty field did, and the user has none
   (`has_password` false); Password with both fields empty is refused as the
   pair refuses it (`login.missing`, nothing sent), with no exception.
   The select is drawn for a page signed in with a key too, with Password and
   Key only (it was drawn for a session alone, `signedIn`), so that a user with
   keys only can still be made there.
   Key only stays in New user's select for every caller who may add a user, a
   holder of `guests` and `passwords` adding a guest among them (D58-A): it
   makes a user without a password and removes nothing.
   New user and the Reset password… box are no longer typed once:
   PasswordRules.D51-A is replaced for them (a different D51-A from
   Dropdowns').
3. The user's ⋯ (`UserMenu`, `actionsOf`): the new item Reset password…
   (`.reset-password`, a new key) replaces One-time code instead of password
   (`.code-instead`, `users.codeInstead`) and the planned Set password…:
   - its condition is that item's: another user, never oneself, never an
     integration's, whose password the signed-in user may set (`others &&
     mayPassword(u)`), from a session; for oneself there is no item, My
     profile's Change password stays;
   - it opens the part in the floating box, the "Change" form pattern
     (Dropdowns D7-C), from ⋯, with Cancel and Save, the focus in the first
     field that shows (item 8); Escape and Cancel give ⋯ the focus;
   - Password: Save is off until the pair is acceptable (D53-A) and sends the
     password registered by OPAQUE (`saveUser(u, {}, password, …)`); the
     request asks the signed-in user's own password once through the password
     box (`password_needed`) and not again within the 5 minutes that hold on
     the server already (D44-A: `proofTTL`, KeyLife.D17-A and D19-A; no server
     change);
   - One-time code: its hint says what `users.codeInsteadConfirm` said for a
     user who has a password, and for one who has none only that the sessions
     end and the code signs the user in (item 8); Save sends at once
     (`makeCode(u, true)`), the box being the question (D53-A); the code is
     shown once, as now;
   - Key only – removes the password (D52-C, D56-D), for a user who has a
     password (`has_password`) and a caller with `users` and rank (item 8): its
     hint names what goes, the password, the second factor and a pending
     one-time code, and that the sessions end and the API keys stay, and says
     that a sign-in through a provider stays where the user has one; Save sends
     at once, as with the code, the box being the question, with no Yes or No
     (open point 11, as built; D63-B asks first, Block 21), as `saveUser(u,
     { password: "" }, "", null,
     affected.send)`, the call of the integration user's Remove the password
     (`unset`, `admin/Users.tsx`); nothing is registered by OPAQUE and no
     password box asks, a password removed never being asked (`docs/api-v1.md`,
     "The password asked again"); the server prunes (item 7); the list read
     again, the user has no password and the choice is gone from the box;
   - while it sends, Save and the form's are held and the ⋯ turns; the old
     question's `Which` value `instead` and its Yes (`users.codeInsteadYes`)
     go with it.
4. The user's form (`UserForm`) loses the password and the current-password
   fields (`user-<name>-password`, `user-<name>-current_password`; D41-D);
   the display name, role, disabled and end, Save and Reset stay; `saveUser`
   keeps its signature, the form calling it with no password and no current
   one, the box with the new password; a user's own password is changed in My
   profile alone.
5. Plainer items and switches (D46-A to D48-A):
   - the item Reset second factor reads "Reset 2FA…" and Create setup code
     reads "Prepare 2FA…" (`users.resetSecond` and `users.makeCode` are also
     the Yes buttons of their questions, so the items take keys of their own
     and the Yes buttons keep their words); "Prepare 2FA…" still asks only
     where a good code exists, and else makes the code at once and shows it;
   - the switch `users.passwordReveal`, "Show password button", reads "Eye
     button on password fields"; `users.passwordLogin`, "Password sign-in",
     "Accept passwords sent to the server", with `auth.password_login` and
     `auth.password_reveal`, the ids and the classes unchanged; their hints
     (`users.passwordLoginHint.one` and `.other`, `users.passwordLoginNone`,
     `users.passwordLoginOn`, `users.passwordLoginOff`) say that off, a password
     is not sent to the server any more, OPAQUE alone signs in and the
     password never leaves the browser.
6. Texts in all six languages (en, de, fr, it, nl, pl): the new item's, the
   box's title and its lines, the select's Key only (two labels and two
   hints), the two items' and two switches' titles, the hints; keys left
   unused go from all six files, `users.noPasswordHint` among them (D52-C);
   and from v1.6 `users.keyOnlyRemoveHint` reworded to name what goes, and two
   new keys, `users.keyOnlyRemoveProvider` and `users.resetCodeHintNoPassword`
   (item 8).
   Docs: `docs/ui.md` (the Users text on Reset 2FA…, Prepare 2FA… and Reset
   password…, around lines 3147-3170 of the branch, which says Key only "removes
   the password" and says what goes with it; the two switches; the `UserMenu`
   row; the New user text, around line 3247; the `NewPassword` and
   `CreatePassword` rows), `docs/user-manual.md` and the `help.*` texts that
   name a button that changed.
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-17.md`, not
   reflowed, at most three lines, which the follow-up changes to say it:
   "A user's password is reset from a box in its ⋯ menu that takes the pair, a
   one-time code or Key only, which needs `users` and takes the user's second
   factor and a pending one-time code with the password, and Add a user offers
   the same; Reset 2FA… and Prepare 2FA… and two switches have plainer names."
   Commits: the built one, "Reset a user's password in a box from its menu; Add
   a user takes it twice", and the follow-ups of items 7 and 8 (below).
7. The server (D56-D, D61-A), in commits of their own, `feat(users)` and
   `fix(users)`, before the UI's; this item says what was built, which corrects
   the first draft of its rule (v1.6 had `users` and the rank rule alone):
   - the rule, `mayKeyOnly(r, user, access)` (`internal/server/users_api.go`),
     asked in `putUser` beside the check of `setsPassword && !a.self &&
     !a.maySetPassword(u)` and before any write, of another user's password
     removed (`req.Password != nil && *req.Password == ""`, no record, not
     `a.self`) of a user who is not an integration's (`u.IntegrationID == 0`):
     - a user with no second factor: `users` and the rank rule (`a.all &&
       a.ranks(u.Role)`), else `rankFail`: 403 `capability_required`
       ("capability "users" required"), `capability_needs_2fa` where a second
       factor would lift it, or `role_beyond_yours` and `user_owner_only`, as
       every other refusal of the users routes gives them, through
       `refuseCapability` (`TestCapabilityRefusalsGoThroughOne`); a key still
       removes such a password, as it removes one today;
     - a user with a second factor, which Key only takes away (D61-A): the rule
       of a reset, `mayReset` (AP SecondFactor's D79-A), which wants a signed-in
       session that is not limited: an API key used directly, a key switched to
       manage users, the settings file's key and an integration's call are 403
       `2fa_reset_session`, a limited session 403 `2fa_full_session`;
     - a request that is refused writes nothing, a display name in the same body
       included (`UpdateUser`'s closure asks the rule first);
   - the rule is asked again inside the transaction that writes, of the row as
     it is there: `SetKeyOnly` takes it as a check function, which `keyOnlyOn`
     makes, so that a role changed, or a factor set up, since the request read
     the user is judged then; the function reads nothing from the store (the one
     connection, "What Blocks 15 to 19 became"): the rank rule's roles are read
     before, and a user whose role moved is refused as `roleMoved` says;
   - the write, in the place of `st.SetPassword(…)` there (`:1211`), a new
     store method, `SetKeyOnly(ctx, name, by, check)`, which reports what it took
     (`Pruned{Factor, Code bool}`), in ONE transaction:
     - the removal `SetPassword` makes with `""` (`password_hash = ''`,
       `opaque_record = NULL`, `opaque_ksf = ''`, `auth_version = 1`, the
       version raised), `ErrNoUser` where no row, as `setCredential` has it;
     - `dropFactor` (`internal/store/factors.go:490`: the recovery codes and
       the factor), and `provider_2fa = 0`, as `DropFactor` clears it for a
       factor its user turns off (`:468`): no one-time code follows, as it does
       a reset, to ask it at a provider's sign-in;
     - `DELETE FROM setup_codes WHERE user_id = ?`, as `DeleteUser` pairs it
       with `dropFactor` (`internal/store/users.go:734`);
     - `s.revokeSessions(ctx, tx, userID)`, in place of the handler's
       `RevokeSessions` after the write (`:1215`), so that the sessions end
       with the rest or not at all; API keys stay, as `GivePasswordCode`
       (`internal/store/codepassword.go:101`), the pattern, has it;
   - the handler then does what a reset does for what it takes
     (`resetSecondFactor`, `second_api.go:998`): under `s.factorMu`, the
     sessions' push subscriptions read before the write (`partingPush`) and
     told after it where a factor was dropped (`factorReset`, `by` the
     signed-in user's name), `delete(s.enrolments, u.ID)`,
     `s.logins.dropProofs(u.ID)` as `postFactorCode` has it for the password
     that went, `s.streamNudge.nudge()`, and `tellFactor(u.ID, factorReset, …)`
     where a factor was dropped; no new event, no new notification kind;
   - an integration's user, one's own removal and the command line keep
     `SetPassword` and prune nothing: the holders of an integration's user's
     Remove the password stay (`users_api_test.go:1298`, the manager removes an
     integration's guest's password, a holder of `integrations` does not);
   - no `second_factor_reset` warning was written: `logFactorReset` is not called
     (open point 12; D64-A, Block 21, calls it where a factor was dropped);
   - the audit row stays `user.update`, the route's action, which a removal is
     today.
     `second_factor.reset` (`actionFactorReset`, which a reset and the command
     line's `totp off` write) is the closest existing action to a factor
     dropped, and is not used: this request removes a password, and a row of
     that name reads as a reset with its code and its warning.
     What the prune took goes on the request's change line, `auditChange(r,
     "second_factor", true, false)` and `auditChange(r, "setup_code", true,
     false)` for each that was there, as `settings_api.go:643` and
     `cubes_api.go:352` give what they changed;
   - the answer is the user as today, with `has_password` and `second_factor`
     false and its `may`;
   - docs: `docs/api-v1.md`, the Users text of `PUT` (around line 2268, "an
     empty password removes it": another user's by `users` with the rank rule,
     with the second factor, its recovery codes and a pending one-time code, in
     one step, the sessions ending and the keys staying; `403
     capability_required` for a holder of `passwords` or `guests` alone; one's
     own and an integration's user's remove the password alone), the table of
     capabilities (rows `users`, which gains the removal with its prune, and
     `passwords`, which sets a password and does not remove one, around line
     316) and "One-time codes" (a removal takes a pending code too);
     "The password asked again" and `askRoutes` (`internal/server/asks.go`)
     stay: Key only takes access away and asks nothing, which their rows
     ("a password removed") already say; `docs/store.md`, where "A password set
     by someone else ends the sessions" and the One-time codes bullet say what
     a removal does (the codes' deletion with the password's);
   - Go tests, focused (`go test ./internal/store/ ./internal/server/ -run
     'KeyOnly|RankRule|Asks'`, at nice 10; the whole suite is CI's):
     - a store test: with a factor, its recovery codes and a code, one of
       which stands in place of the password, `SetKeyOnly` takes all three,
       clears `provider_2fa`, ends the sessions and keeps the API keys, in
       one transaction; the same for a user with a password alone (nothing
       pruned, `Pruned` empty) and a user not there (`ErrNoUser`, another
       user's factor and code untouched); and nothing pruned where a later
       statement fails: a test trigger that aborts the `DELETE` of
       `setup_codes` leaves the password, the factor and the sessions as they
       were;
     - API tests, beside `TestRankRule` (`users_api_test.go:778`) and in a file
       of their own: `users` removes another's password and prunes, the
       sessions end and the keys stay; a holder of `passwords` alone and a
       manager of `guests` for a guest are `403 capability_required` naming
       `users`, and nothing changes; a user that outranks the caller is
       `role_beyond_yours`, an owner `user_owner_only`; the request that is
       refused changes no display name; an integration's user's Remove the
       password as before (`users_api_test.go:1298`); one's own removal
       prunes nothing, a user with a factor who removes their password keeps
       the factor; the `asks_routes_test.go` rows (`:175`, `:176`) stand as
       they are;
     - for D61-A (`users_keyonly_test.go`): Key only on a user with a factor by a
       plain key, a switched key, the settings file's key, an integration's call
       and a limited session is refused with nothing changed, and the same keys
       remove the password of a user without one; a full session removes the
       factor; a factor set up between the read and the write cannot be stripped
       by a key (a test hook between the check and the write); the check reads
       nothing in the transaction, a store test with a deadline.
8. The UI (D56-D, D58-A and the review's four fixes), in a commit of its own,
   `fix(ui)`, after the server's:
   - the gate (fix 1): `actionsOf` (`admin/Users.tsx`) gains `keyOnly: others
     && mayManage(u) && can("users") && !!u.has_password`, and `ResetPassword`
     calls `useCreatePassword({ code: true, keys: actionsOf(u).keyOnly, first:
     "password" })` where it has `keys: !!u.has_password` (about line 362).
     Neither `mayManage(u)` nor `can("users")` is enough alone:
     `mayManage` is true for a holder of `guests` of a guest it reaches, and
     `can("users")` knows no rank; the pair is `users` with the rank rule for a
     regular user, as `reset` and `code` of `actionsOf` use it, and `others`
     leaves out oneself, an integration's user and a page signed in with a key.
     `NewUser` keeps `keys: true` (D58-A);
   - the hint of Key only: `users.keyOnlyRemoveHint` reads, in English,
     "Removes the password, the second factor and a pending one-time code of
     {name}; their sessions end, their API keys stay."; where `u.has_provider`,
     `CreatePassword` adds the sentence `users.keyOnlyRemoveProvider`, "A
     sign-in through a provider stays." (open point 13); the part takes `{
     provider }` as a prop for it;
   - the focus (fix 2): `ResetPassword` no longer gives `Float` the selector
     `focus="input:not([disabled])"`, which finds a password input that is
     hidden where One-time code or Key only is chosen;
     a layout effect of `ResetPassword` on `open`, which `float.tsx`'s own
     documentation offers as the second way, puts the focus on the first
     element that shows: the first password field (`pw.passRef`) where Password
     is chosen, else the select (`#user-<name>-how`); `float.tsx` is not
     changed;
   - the hint of One-time code (fix 3): `CreatePassword` takes `{ hasPassword
     }`, and for a user without one the hint is `users.resetCodeHintNoPassword`,
     "Their sessions end, and they sign in with the code shown next.", where
     `users.resetCodeHint` says the password stops working, for a user who has
     one;
   - the header comment of `admin/Users.tsx` (fix 4, lines 18 to 24) says that
     Reset password… opens the choice of a password, typed twice, a one-time
     code in its place or, for a holder of `users`, Key only;
   - texts in the six languages for the three keys; `docs/ui.md` where it says
     Key only "removes the password" (item 6).
9. Not here: D57-C, D59-A and D49-A, which are AP SecondFactor's ("Who is
   told"); the command line, whose commands prune nothing (open point 10); a
   `second_factor_reset` finding for Key only (open point 12, D64-A: Block 21);
   a question before Key only's Save (open point 11, D63-B: Block 21); one's own
   removal (open point 14).

**Verification:** `test_reset_password.py`, built and extended by the
follow-up commits, in four cases:
- Reset password… is offered for another user whose password the signed-in
  user may set, and for none of oneself, an integration's user, nor a page
  signed in with a key; the box floats from ⋯, Escape and Cancel give the
  focus back to ⋯;
- Password: Save is off until the pair is acceptable, one eye shows both, the
  rule and the mismatch line show, and the password box asks the signed-in
  user's password once and not again for a second reset within 5 minutes (a
  test of the form's requests; the password's ask is unchanged);
- One-time code: Save sends at once, the code shows once, the password stops
  working and the user's sessions end; for a user with no password the hint is
  `users.resetCodeHintNoPassword`'s and not `users.resetCodeHint`'s (fix 3);
- Key only – removes the password: offered for a user who has a password and
  for no other, and to a caller with `users` and rank alone: a manager with
  `guests` and `passwords`, as
  `test_users.py::test_manager_sets_passwords_but_not_the_owners` signs in
  (about line 1885), has Reset password… for the operator and no
  `option[value=keys]` in it (the count is 0), where the owner has it;
  Save sends `{"password": ""}` once (after the question of Block 21, D63-B),
  with no password box and no registration, the user's sessions end, the user
  then has no password and the choice is gone from the box; the hint is
  `users.keyOnlyRemoveHint`'s and, for a user with a provider account
  (`has_provider`, made as `test_admin_updates.py` and `test_dots.py` make one,
  by `POST …/identities`), has the provider sentence too; a user with a second
  factor, and another with a pending setup code (Prepare 2FA…), each end with it
  gone, read through `GET /api/v1/users/{name}` (`second_factor` false, no
  `setup_code_expires_at`),
  the sessions ended and the API keys kept (the three coexist only in the
  store's test, where a password, a factor and a code in place of it are made
  by hand);
- the focus (fix 2): with One-time code chosen, then with Key only chosen,
  Escape and open again: the select has the focus (`has_focus`); at first, and
  with Password chosen, the first password field has it;
- Add a user takes the pair, its select starts at One-time code and holds
  Password and Key only too; Key only makes a user with keys only, with no
  password sent and no registration; Password with both fields empty is refused
  with the pair's `login.missing` and sends nothing; a page signed in with a
  key shows the select with Password and Key only; a manager with `guests`
  and `passwords` adding a guest has Key only too, and Create makes a user
  without a password (D58-A); and the user's form has no password field, Save
  and Reset working on the rest;
- the header comment of `admin/Users.tsx` names Key only (a `grep`, fix 4).

The ones that change, found by `grep` of `user-new-password`, `user-new-how`,
`user-<name>-password` and `-current_password`: about 96 lines in
`test_password_rule.py` (54), `test_password_eye.py` (19),
`test_password_suggest.py` (15), `test_users.py` (4),
`test_password_names.py` (3) and `helpers.py` (1); the ids are kept, the
repetition is at `<id>-again`, and a test that filled a user's form's field now
chooses Reset password… first; among them `test_password_rule.py::test_adding_a_user`
(lines 331-374), whose last step makes a user with keys only through an empty
field, which D52-C refuses: it chooses Key only there, and gains the refusal of
an empty Password.
The tests that read the items' classes and texts, found by `grep` of
`reset-second`, `make-code`, `code-instead`, `Create setup code`, `Reset second
factor` and `One-time code instead of password`: `test_users.py` (lines
2125-2223), `test_more_dots.py` (lines 4-5, 140, 143), `test_second_factor.py`
(lines 766 and 778); the ones that read the two switches
(`password-login`, `password-reveal`): `test_password_eye.py`,
`test_admin_updates.py`, `test_opaque.py` and `test_ways.py`.
Every script of `tools/` that makes a user through the page is found by `grep`
too.
`go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
./internal/server/`, then `make ui-check`; CI's Android job.

### Block 18: The card menu: Add a user…, Add a role…, Add a provider…, Look again

Built and merged (#720).
Branches from `origin/main`, on the commit of this revision: independent of
Blocks 16 and 17, meeting Block 17 in `admin/Users.tsx` and the tests of the
Adders, which whoever merges second adapts.
Changes `src/shared/card.ts`, so CI's Android job runs and "Who is told"
applies.

1. The slot (D45-C): each section card's head gets `span.section-menu` where
   the "?" (`span[data-help]`) is now, and the "?" moves one place left of
   it, so that the ⋯ is the head's right-most item; the 12 partials with
   `section-card` and the three of `index.html` (profile, prefs, notify);
   `initHelpSlots()` (`app.js`) keeps filling the "?" and appending its text
   at the end of the parent.
   At 390 px the ⋯ stays at the head's top right.
2. `cardMenu(id, items)` (`shared/card.ts`), a signal as `cardBadges` is, with
   an exported way to unfold a card without scrolling (`foldCard` is private
   and `showCard` scrolls); `chrome/Cards.tsx` (`drawCards()`) draws a `Dots`
   of `MenuItem`s into the slot, named by `card.menuLabel` ("Actions of
   {title}", new), and nothing for a card with no item; the card's region
   sets it, as it sets its badges.
3. The items, each gated as its button was (`can()`, `usersAdmin() !==
   "self"`, `data.looks`):
   - Users "Add a user…" (the `Adder` `user-add`, `admin/Users.tsx:697`),
     Roles "Add a role…" (`role-add`, `Roles.tsx:314`) and Providers "Add a
     provider…" (`provider-add`, `Providers.tsx:249`): the texts `users.add`,
     `roles.add` and `providers.add` with the "…", which only the Adders use;
   - Integrations "Look again" (`integrations.lookAgain`, no "…": it acts at
     once; `BusyButton` `integrations-look`, `Integrations.tsx:486`), where
     the Cube looks; the ⋯ turns while it runs and its result line stays in
     the body.
4. An item opens the card's fold and then the form, the focus in its first
   field; when the form closes the focus goes to the card's ⋯, which replaces
   the Adder's button as the focus target: in the `leaveTo` fallbacks that
   name it (`Users.tsx:393`, `Roles.tsx:248`, `Providers.tsx:217`) and in
   `useHandover`'s.
   The form is drawn where the Adder drew it, shown by the state it has now
   (`adding`); the Adder's button for these three goes.
   `Adder` stays for Server backups' `sb-target-add` and `sb-key-add`, which
   D45-C does not name.
5. Not here (D45-C): a Card component, which AppPages may ask for later.
6. Texts: the three keys with the "…" and `card.menuLabel`, in the six
   languages.
   Docs: `docs/ui.md` (the `cardBadges` row, `:4952`; the `Adder` rows,
   `:4963` and `:5355`; the cards' head text and the four sections),
   `docs/user-manual.md` and the `help.*` texts that name the buttons.
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-18.md`,
   not reflowed: "Add a user, Add a role, Add a provider and Look again are in
   a ⋯ menu in their card's head, where the ? was, which moves left of it."
   Commit: "A card's add buttons and Look again are in a ⋯ menu in its head"
   (below).

**Verification:** a new `test_card_menu.py`, in four cases: the ⋯ at the head's
right end with the "?" left of it, at 390 px too; the items for a role that
holds each capability and none where it holds none, no ⋯ then; an item opens
the fold and the form with the focus in its first field; Cancel and Create give
the card's ⋯ the focus; a user, a role or a provider removed leaves the focus on
a neighbour's ⋯, else the card's ⋯; Look again turns the ⋯ and shows its line;
`test_parts_guard.py`: the ⋯ is made once and updated in place.
The ones that change, found by `grep` of `user-add`, `role-add`, `provider-add`,
`integrations-look` and the texts "Add a user", "Add a role", "Add a provider"
and "Look again": nine files that touch the Adders (`test_users.py`,
`test_admin_updates.py`, `test_second_factor.py`, `test_oidc.py`,
`test_ways.py`, `test_folds.py`, `test_parts_guard.py`, `test_head_dots.py`
and `helpers.py`), `test_integrations.py` (lines 245 and 315) and
`test_admin_updates.py` (lines 394-395) for Look again; one kit helper opens
a card's item, and the kit's index and `docs/ui-testing.md` list it.
`go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
./internal/server/`, then `make ui-check`; CI's Android job.

### Block 19: A list row's head is one shared part

Built and merged (#723); AP AppPages' Block 14 (#724) then took the handle
`MassimoParts.rowHead` out again, with `mountRowHead` and `test_list_row.py`, and
D60-A made an icon with no label decorative (#727): items 1 and "Verification"
below say what was built.
Branches from `origin/main`, on the commits of v1.4 and v1.5 (D54-A), beside
Blocks 15 to 18, none of whose source files it changes ("Build order and
bases").
Adds `src/shared/listrow.tsx` and changes the heads of five rows, so CI's
Android job runs and MobileApp is told when it starts ("Who is told").
A refactor: no row looks or acts differently, and no test changes for a class.

The device row, Room settings' device head, a server backup key's row, a device
of Your devices and a target's state row each draw an icon or not, a title,
badges, a ⋯ and what follows, by markup of their own ("The ⋯ heads of
2026-12-12").
One part draws them, with the ⋯ always the right-most item of the head, as D27-B
and D28-B rule, stated once in its CSS.

1. The part, `src/shared/listrow.tsx` (D54-A), with these names, which the
   builder keeps:
   - `RowHead` is the head alone, which a caller mounts into a host of its own;
     `ListRow` is the root, the `RowHead` and what follows it;
   - the head, left to right: the icon, the who (the title, then the badges),
     the ⋯; under it, in the root, the sub-line; then the root's children;
   - the props of `RowHead`:
     - `icon`, a sprite symbol name, drawn in a `span` of the class `iconCls`
       that carries `iconLabel` as its `title` and `aria-label` and
       `role="img"`; none given, none drawn;
     - `title`, `badges` and `sub`, each a node the caller draws with the
       classes it has today (`span.device-name`, `span.device-badges`,
       `div.device-sub`), which the part places: `title` and `badges` in the
       who, `sub` after the head in the root; `badges` and `sub` may be left out;
     - the ⋯: `items`, the caller's `MenuItem`s, which `Dots` takes as its
       children (none, no ⋯), `label` (its name for a screen reader), `busy`,
       `menuRef` (the ⋯'s button, which the part merges with its own as
       `rooms/Devices.tsx`' `dotsAre` does today), `menuCls` and `menuSummaryCls`
       (`Dots`' `cls` and `summaryCls`);
     - `main`: `"plain"` where not given, or `"button"` with `onOpen`, where the
       icon, the title, the sub-line and the badges sit inside ONE `<button>`
       (its class `openCls`) with the ⋯ beside it, never inside it: the app's
       server row.
       The sub-line is then inside the button too, and so phrasing content;
       no adopter of this block uses it, the part's own test does;
     - the classes of the head and the who, `headCls` and `whoCls`, beside the
       part's own (`list-row-head`, `list-row-who`);
   - the props of `ListRow` besides these: `as` (`"div"` where not given, `"li"`
     or `"form"`), `cls` (the root's classes), `rootRef`, `rootProps` (its other
     attributes: `data-rf`, a form's `onSubmit` and `useForm` props), `dots`
     (the selector of the row's ⋯, read under the row for the hand-over; the
     part's own head's where not given), `fallback` (where the focus goes where
     no sibling can have it) and `focusBack` (true while a box that holds the
     focus is open, a repairs box: the focus goes back to the ⋯ as it turns off);
   - the focus: `ListRow` calls `useHandover(root, { dots, fallback })` and
     `useFocusReturn(focusBack, root, ⋯)`, so that the four `dots` selectors of
     the adopters (`:scope > .device-head > …`, `.device-main`, `.sb-row-head`
     and the default `ROW_DOTS`) become the part's one; a `RowHead` mounted alone
     has no root, and its caller keeps its own hand-over, with its own
     selector (the app's `.server-menu-host`);
   - it reads no global of the web page and imports only from the 46 files that
     `src/connect.tsx` reaches (`./dots`, `./handover`, `./icon`: not `fold`,
     `tokens` or `identities`), so that `connect-parts.js` holds it, and
     nothing else with it, where the app takes it, and `make ui`'s guard
     passes;
   - a redraw is an update in place: every slot keeps its place among its
     parent's children (a slot left out is `null` there, not a shift), so that a
     redraw with new props keeps the DOM nodes, the focus on the ⋯ and an open ⋯;
   - `mountRowHead(host, props)` draws one root into `host` and returns a handle
     with `set(props)` and `destroy()`, as `rowMenu` is mounted; `set` changes a
     signal the root reads, and no prop change remounts: the app mounts one
     Preact root per row and redraws it so, a probe's answer drawing the row
     while its ⋯ is open or holds the focus; `src/connect.tsx` registers it as
     `MassimoParts.rowHead` (one import, one `register`), which the part's own
     test calls and AP AppPages' Block 14 calls for the server row.
2. The adopters, each with the classes, ids and data attributes it has now, so
   that no test changes for a class:

   | Adopter | Root | Head | Icon | Who: title, badges | Sub-line | Follows the head |
   |---|---|---|---|---|---|---|
   | `DeviceRow`, `rooms/Devices.tsx` | `div.device`, `data-rf`, `virtual`, `expert-only` | `div.device-head` | `span.device-type-icon`, the type's name | `span.device-who`: `span.device-name`; `span.device-badges` (the pile, the mismatches, the state's badges) | `div.device-sub.muted.expert-only` | the values, the results, the repairs box, the settings form, the children |
   | `DeviceForm`, `rooms/ConfigDevices.tsx` | `form.cfg-form.cfg-device`, the form's props and `onSubmit` | `div.device-main` | none | `span.device-who`: `span.device-name`; the type and the ids, two `span.muted.expert-only`, as `badges` with no wrapper | none | the notice, the fields, the footer, the questions |
   | `KeyRow`, `serverbackups/Keys.tsx` | `li.sb-key`, `data-uuid` | `div.sb-row-head` | none | `span.sb-key-what`: `span.panel-name`; the kind's and the pending `Badge`, with no wrapper | none | the key's line, the made key, the confirmation, the label's form, the question |
   | `Device`, `notify/Notify.tsx` | `div.notify-device` | new `div.notify-device-head` | none | `span.notify-device-name`: the name; the "this browser" `Badge` | `p.muted.small`, the root's child | none |
   | `TargetState`, `serverbackups/Targets.tsx` | `li.sb-target-state`, `data-uuid` | `div.sb-row-head` | none | new `span.sb-target-what`: `span.panel-name`, the kind, the marks | `p.muted.small` | none; no ⋯, so no `Dots` |

   - what each passes on: the device row its `fallback` (the tile's ⋯,
     `#cube-choice`), its caller's `menuRef` (`Unlisted.tsx`'s question's) and
     `focusBack` for the repairs box it holds; `DeviceForm` `form.props.ref` as
     `rootRef` and `remove.ref` as `menuRef`; `KeyRow` `ask.ref` and its two
     fallbacks (`#sb-key-add`, `#sb-keys-h`); `Device` its title's fallback;
     `TargetState` nothing, as it hands nothing over today;
   - Notify's row gains the head element it lacks: the name and the ⋯ in one flex
     row, the `p` under it, which the wrapping flex row of `.notify-device` drew
     (the name `flex: 1 1 12rem`, the `p` `flex: 1 1 100%`);
     `test_dots.py` at line 361 reads the `p` as the row's child (`:scope > p`)
     and the name's and ⋯'s boxes, and holds;
   - a target's state row gains the who `span` its head lacks, which takes the
     flex wrap `.sb-row-head` has; the one test that reads it counts
     `.sb-target-state[data-uuid]`;
   - `style.css`: the part's rules, in one place beside `.device-head`'s
     (`list-row`, `list-row-head`, `list-row-who`, `list-row-icon`,
     `list-row-open`): the head a flex row, `align-items: flex-start`, the who
     `flex: 1 1 auto; min-width: 0`, the ⋯ `flex: none` and last; the adopters'
     rules for the same (`.device-head`, `.device-who`,
     `.device-head > details.dots, .device-main > details.dots`, `.device-main`,
     `.sb-row-head`, `.sb-key > .sb-row-head`, `.sb-key-what`, `.notify-device`)
     shrink to what is theirs alone, the names' and badges' own looks staying,
     and the root takes no rule of the part's, its looks staying the caller's.
3. Not here, each a later block, and the variant of the part it needs:
   - Identities (`shared/identities.tsx:208`) and Tokens
     (`shared/tokens.tsx:443`): a slot before the ⋯ for a `Float` (Change's box,
     drawn before it so that the ⋯'s list lies over it) and one after it for the
     questions, and the wrapper of the ⋯ with its boxes (Identities'
     `span.identity-buttons`, which Tokens lacks);
   - Cube backups (`backups/Backups.tsx:82`): the ⋯ as a sibling of the head, in
     a grid;
   - the room's tile (`rooms/Tile.tsx:324`): the root a `header`, the main area
     one button that holds the title alone, the badges outside it;
   - the app's server row: AP AppPages' Block 14, once Block 19 is merged: it
     renders into a host, with the badges and the sub-line inside the button
     (`main="button"`), by `connect.js` (`serverRow`, `fillRow`) and
     `rowmenu.tsx`; the Android tests read `.server-open` and
     `.server-menu-btn`;
   - never: the six `FoldHead` panels (Providers, Roles, Users, Integrations,
     Server backups, Targets), whose ⋯ is inside the `<summary>`, `FoldHead`
     being their shared head already and 12 test files hard-coding
     `summary > details.dots`; the Cube panel's own head; Appearance, a menu
     and no row.
4. Texts: none; the part has none of its own, the labels are the callers'.
   Docs: `docs/ui.md`, a row each for `ListRow`, `RowHead` and `mountRowHead`
   in the shared parts' table beside `Dots` (`:4876`), and `Dots`' and
   `useHandover`'s rows where they list the places that draw them;
   `docs/app.md`, the handle `MassimoParts.rowHead(host, props)` beside those of
   `takeOn`, `menu` and `connection`; `tools/ui-test/README.md`, the new test
   file's entry.
   CHANGELOG: none.
   The block changes nothing the release's notes could say, and the bullets of
   Blocks 11 and 13, which name these rows' ⋯, stay accurate (COMMIT.md 5.2);
   the commit says so in its `Key changes:`, as 5.1 asks of an exemption.
   A change the owner would see, found in the build, gets the fragment
   `CHANGELOG.d/Changed/claude-dropdowns-block-19.md`, at most three lines, not
   reflowed, and the commit says what changed.
   Commit: "A list row's head is one shared part, the ⋯ always right-most"
   (below).

**Verification:** the tests of the five rows run as they are, in the four cases
(390 and 1100 px, English and German), a run split by file so that none takes
more than about 10 minutes, the rest being CI's.
They are found by `grep` of `tools/ui-test/` for the classes of the table
(2026-12-12: `.device` in 22 files, 11 of which read the head's parts,
`.cfg-device` in 11, `.sb-key` in 4, `.notify-device` in 4,
`.sb-target-state` in 1), among them `test_more_dots.py`, `test_dots.py`,
`test_head_dots.py` (the ⋯ heads that stay as they are), `test_rooms.py`,
`test_room_updates.py`, `test_room_unset.py`, `test_unsaved.py`,
`test_battery_words.py`, `test_icon_choice.py`, `test_device_clock.py`,
`test_confirm.py`, `test_repair_updates.py`, `test_server_backups.py`,
`test_server_backup_keys.py`, `test_notifications.py`,
`test_personal_updates.py` and `test_parts_guard.py` (the ⋯ made once and
updated in place; its lines 1119 and 1471 read Notify's row).
The checks of "What every block of 7 to 21 carries" hold for the five rows as
before; a test that must change for a class or a count is a finding the builder
says, not a change it makes quietly.
A new `test_list_row.py`, in the four cases, on the connect page, opened as
`test_connect.py`'s `open_connect` does, through
`MassimoParts.rowHead(host, props)`:
- plain: the icon, the title, the badges and the ⋯ in one head, the ⋯ its
  right-most item and at its top right, the badges on a line of their own at
  390 px where they do not fit, and no horizontal scroll;
- `main="button"`: the icon, the title, the sub-line and the badges inside ONE
  button, the ⋯ its next sibling and outside it, right-most with its right edge
  the head's; a click on the button calls `onOpen` once and one on the ⋯
  does not;
- a redraw (`set(props)` with a new title, a badge gone and another come) leaves
  the same DOM nodes (marked before and found after), the focus on the ⋯ and an
  open ⋯ open;
- no item, no ⋯.

`go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
./internal/server/`; `make ui` (both bundles; its guard refuses a web-page
global in `connect-parts.js`) and `go test ./tools/uibundle/`; `make ui-check`;
CI's Android job.

### Block 20: The password box leaves the browser's top layer

Branches from `origin/main`, on the commit of this revision (D66-A).
Changes `src/shared/dialog.tsx`, `src/shared/popup.ts`,
`src/shared/passwordask.tsx`, `style.css` and the two page templates,
`index.html` and `connect.html`, so CI's Android job runs and "Who is told"
applies.
It changes no text and no language file.

The "Confirm with your password" box (`PasswordAsk`) is a modal `<dialog>` opened
by `showModal()`, which the browser puts in its top layer: the icon and the list
that a password manager's extension appends to `document.body` lie under it and
lose their clicks ("The password manager test of 2026-12-13 and 14").
The box stays modal in its look and its behaviour and leaves the top layer; the
shared `Modal` and `FormsDialog` stay `showModal()` for every other dialog.

1. The box: a new modal beside `Modal` in `shared/dialog.tsx` (`PageModal`, its name
   the builder's, with `Modal`'s props), which `PasswordAsk` draws in place of `Modal`
   for all its ways (password, first password, provider, one-time code, none, and
   the second factor's code: one dialog, one look):
   - no `showModal()` and no popover: the element stays a `<dialog
     class="password-ask">`, opened with `show()`, so that the selector
     `dialog.password-ask[open]`, the style sheet and the UI tests' helpers keep
     working;
   - `position: fixed` and centred, kept inside the window, with a scroll of its
     own where it is taller;
   - a z-index high, and below 2147483000: the extension's own nodes sit above that
     and stay on top and clickable.
2. A backdrop, an element of its own, since `::backdrop` is of the top layer alone:
   it covers the window with the dim of `dialog::backdrop` (`style.css:2110`), just
   below the box; a click on it closes nothing, as a native modal's does not.
3. The page's own content is `inert` while the box is open, the box and its backdrop
   outside it:
   - never `inert` on `<body>` or `<html>`, and on no node of `<body>` that the page
     does not own: the nodes that an extension appends there must stay clickable;
   - the two templates are static, with many top-level elements in `<body>` and an
     empty mount, `<div id="password-ask">` (`mounter`, `shared/region.ts`):
     `index.html` has the boot splash, the icon sprite, the header, `<main>`, the
     sign-in card `#login-dialog` and the mounts `#leaving`, `#password-ask` and
     `#unlock-ask`; `connect.html` the header, `<main>`, two `<dialog>`s, the mount
     and the toast;
   - the sound way is the builder's to find and to justify in its report; the best
     is ONE wrapper element round all the page's own content in both templates, the
     overlay mounts such as `#password-ask` outside it, with the `body > …` selectors
     of the style sheet, the tests and the boot and sign-in scripts checked to
     survive it;
   - if that proves far more invasive, the builder says so before it does the heavy
     variant, and reports what it found.
4. Everything `Modal` does is kept:
   - the heading and `aria-labelledby`, with `role="dialog"` and `aria-modal="true"`;
   - the focus on `focusRef` as it opens; `held` (held, Escape and Back leave it
     open); `onClose` on Escape and on Back (`popup.ts`: `joinDialog` and
     `openPopups` take the new box); a close the box makes itself says nothing
     (`lateClose`'s rule);
   - Escape through the box's own key listener, a non-modal dialog getting no
     `cancel` event, and for the topmost box only;
   - the focus given back to the element that had it as the box opened;
   - a float opened inside the box placed right as it is now (`popup.ts`: `modalOf`,
     `under`);
   - the keyboard cannot reach the inert page, as with a native modal: Tab stays in
     the box or leaves to the browser; a screen reader takes the box as modal.
5. A password asked while another modal dialog is open: a server restore asks it
   from inside its own `<dialog>` (`test_server_restore.py`, "a restore asked for the
   password, answered in the page's dialog"), and a native modal dialog makes all
   outside it inert and is painted above everything, a page-bound box included.
   So `PageModal` takes the old way, `showModal()`, where a modal dialog is open as
   it opens (`:modal`), above that dialog, and the new way otherwise; the builder
   lists the dialogs that can be open when a password is asked, tests each way, and
   says so if a simpler one shows.
6. Not changed: the form inside (`WithPassword`'s hidden read-only username, the
   password field and the eye) and its texts: no new text, no change of a language
   file.
   Both pages that have `#password-ask`, `index.html` and `connect.html`, work;
   `src/shared/` is bundled into the Android app (`connect.tsx`), so `make ui`'s
   guard and CI's Android job apply and the connect page is not to break.
7. Docs: `docs/ui.md` and `docs/ui-testing.md`, where the dialogs and the password
   box are described, say that the password box is no top-layer modal, and why, in one
   or two sentences.
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-20.md`, not
   reflowed, at most three lines of at most 73 columns, one bullet:
   - The password box is drawn above the page, not in the browser's top
     layer, so that a password manager's icon and list work in it.
   Commit: "The password box leaves the browser's top layer, so that a password
   manager works in it" (below).

**Verification:** a new UI test file (its name the builder's), in the four cases
(390 and 1100 px, English and German), with the box open: (a) it is not `:modal` and
not in the top layer; (b) the page's content wrapper is `inert`, and `document.body`
and `html` are not; (c) a node the test appends to `body` with z-index 2147483646,
a stand-in for the extension's, stays clickable; (d) Tab does not reach the page
behind; (e) Escape closes it, and does not while it is held; (f) the focus returns
to the opener; (g) the backdrop covers the window, and a click on it closes
nothing; (h) a password asked from inside the server restore's dialog shows the box
above it and answers (item 5).
The test fails on the old code.
Every test file that opens the box runs, found by `grep` of `tools/ui-test/` for
`password-ask` and `answer_ask`, among them `test_password_ask.py`,
`test_second_factor.py`, `test_connect.py`, `test_question.py`,
`test_password_rule.py`, `test_reset_password.py` and, through `answer_ask`,
`test_server_restore.py`; the files that read `body >` selectors or the page's
top-level structure run too.
`go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
./internal/server/`; `make ui` (both bundles; its guard) and `go test
./tools/uibundle/`; `make ui-check`; CI's Android job.
The phone's check of the app's WebView (D65) follows the build and is not this
block's test.

### Block 21: The dice shows the pair, Key only asks first and writes its finding, and Linked accounts' help says what they are

Branches from `origin/main`, on the commit of this revision, beside Block 20, whose
files it does not change (D62-A, D63-B, D64-A, D36-A; "Build order and bases").
Changes `src/shared/password.tsx`, `src/admin/Users.tsx`, the server
(`internal/server/users_api.go`) and the six language files, so CI's Android job runs
and "Who is told" applies; small.
The plan's own corrections, Block 17's item 7, the Build order and D56-D's two
points, are made in this revision and are not this block's work.

1. The dice (D62-A), in `shared/password.tsx`:
   - a press of the dice takes the eye's way: it sets the pair's shown state, so
     that the suggestion shows in the first field, and "Again" is hidden and holds
     the same value, as after the eye's press (`NewPassword`'s `onEye`);
   - a key typed in the first field then keeps the pair shown, "Again" holding what
     is typed, as the pair does while the eye shows it; the eye hides both and
     empties "Again", as it does;
   - the dice's own forced showing (`suggest.shown` and `forced` of `PasswordInput`),
     which left the repetition visible, is replaced by the pair's, where nothing
     else uses it; the line that says a password was suggested, the Copy of each
     suggestion and the rule's line stay as they are;
   - the five places that draw a dice stay as they are, each beside a pair; the
     part's header comments, which say a suggestion's own showing is not the eye's
     (`password.tsx`, the `PasswordInput` and `NewPassword` comments), are corrected.
2. The question (D63-B), in `ResetPassword` (`admin/Users.tsx`):
   - Save with Key only chosen asks first: a `ConfirmBox` of the kind warning that
     floats from Save as every question does (`useAsk` and `Question`: Enter presses
     its default action, Escape and Cancel give Save the focus back, Save is off while
     Yes is sent);
   - its text names what the user has and loses: the password; the second factor
     where `u.second_factor`; a pending one-time code where `setup_code_expires_at`
     is still in the future; and that the sessions end and the API keys stay; its
     Yes names the act;
   - the choices of the pair and of the one-time code send at once, as now (D53-A),
     and Add a user's Key only asks nothing (D58-A);
   - the page says what it knows: the server decides what is taken, and its refusal
     is shown as any refusal is.
3. The finding (D64-A), in `setKeyOnly` (`internal/server/users_api.go`): where
   `Pruned.Factor` is true it calls `s.logFactorReset(u.Name, <the signed-in user>,
   s.clientIP(r))`, as `resetSecondFactor` calls it, once the transaction has
   ended, under `factorMu` and before the sessions are told; where no factor was
   taken, a password alone or a code alone, it writes none, and none is written for
   a refused request or for one's own removal.
   The audit row stays `user.update` with its change line, and the user's notice
   (`tellFactor`) stays.
4. The help text (D36-A): `help.profileLinked`, in en, de, fr, it, nl and pl,
   reads as D36-A says in English; `TestUITranslations` holds the six files to the
   same keys.
5. Texts and docs:
   - the new keys of item 2 in the six languages, and `help.profileLinked`; keys
     left unused go from all six files;
   - `docs/ui.md`: the `NewPassword` and `CreatePassword` rows (the dice, the eye
     and the pair), the Reset password… text (the question before Key only), and the
     Linked accounts text;
   - `docs/api-v1.md`: the Users text of Key only (around line 2322), which says no
     `second_factor_reset` warning is written, and the places that say who writes
     one, the alerts table (the row of `second_factor_reset`, around line 6769) and
     the kinds the server writes (around line 7118): a reset, the command line's
     `totp off`, and Key only where it takes a factor; no other document names the
     finding (AP SecondFactor has no `docs/` file of its own);
   - `docs/user-manual.md` and the `help.*` texts where they name Key only or the
     dice.
   CHANGELOG fragment `CHANGELOG.d/Changed/claude-dropdowns-block-21.md`, not
   reflowed, at most three lines of at most 73 columns, one bullet:
   - The dice of a new password shows it as the eye does. Key only asks
     before it removes a password and, where it takes a second factor,
     writes the warning that a reset writes.
   Commits: "The dice shows the password pair as the eye does, and Key only asks
   before it takes what it takes" and "Key only writes the second factor's reset
   finding where it takes a factor" (below).

**Verification:**
- `test_reset_password.py` (or a new file beside it), in the four cases:
  - the dice pressed in the Reset password… box with Password chosen: the first field
    shows the suggestion as text, "Again" is hidden and holds it, the eye is pressed,
    and Save is on; a key typed in the first field keeps it shown and "Again"
    follows; the eye hides both and "Again" is empty;
  - the same on another place that draws a dice, My profile's Change password;
  - Save with Key only chosen asks the warning: its text names the password alone for
    a user with a password only, and the second factor and the pending code for a user
    who has them, with the sessions and the API keys; Cancel and Escape send nothing and
    give Save the focus; Yes sends `{"password": ""}` once; at 390 px the box is inside
    the window; Add a user's Key only asks nothing;
- a Go test beside the Key only tests (`users_keyonly_test.go`, with the helpers of
  `factor_reset_test.go`; `go test ./internal/server/ -run 'KeyOnly|FactorReset'`, at
  nice 10): Key only by a signed-in `users` holder on a user with a second factor
  writes ONE `second_factor_reset` line, an open alert that names the user and the
  signed-in user, which the user's `GET /api/v1/me` lists in `factor_resets`, and the
  user's notice goes as before; on a user with a password alone and on one with a
  pending code alone it writes none; a refused Key only (a key on a user with a
  factor) writes none, and so does one's own removal;
- `test_profile_help.py` stands (it reads the text from `t()`), and
  `TestUITranslations` holds the six languages to the same keys;
- the tests that read the dice's old showing, found by `grep` of `tools/ui-test/` for
  `pw-dice` and `password-suggest`, among them `test_password_suggest.py` and
  `test_password_eye.py`: one that pinned a key ending the dice's showing, or "Again"
  staying visible, is a finding the builder says and changes;
- `go test ./tools/ui-test/idioms/` and `go test -run 'TestUI|TestParallelOrListed'
  ./internal/server/`, then `make ui-check`; CI's Android job.

### Build order and bases

Blocks 7 to 14, built and merged, branched as D34-A fixed (each branch
carried the commit of v1.3 as an ancestor, which rode with the first block's
pull request):

| Block | Branched from | Why |
|---|---|---|
| 7 | the plan commit | CSS only; meets the others in `style.css` alone |
| 8 | the plan commit | shared parts no other block changes first; meets 7 in `style.css` |
| 9 | Block 8 | uses its foldable and title, and changes `shared/tokens.tsx`, which 8 changes |
| 10 | Block 9 | Roles is changed by both; Providers sets the head pattern |
| 11 | Block 8 | needs the title's `end`; its files are none of 9's or 10's, so it ran beside them |
| 12 | Block 10 | uses its head pattern, `keepFold` and grid class; no file in common with 11 |
| 13 | `main`, once 10 and 12 were merged | took their pattern and the Repair… item; built on `EXEC` |
| 14 | the plan commit | `backups/Backups.tsx` alone; independent, small |

Blocks 15 to 19 were independent as far as their files allowed, and are merged
(#721, #719, #722, #720, #723; AP AppPages' Block 14, #724, merged between them
and is not this plan's); Blocks 20 and 21 are independent of each other:

| Block | Branches from | Why |
|---|---|---|
| 15 | `origin/main`, the plan commit; merged | CSS and `cubes/Panel.tsx`; nothing under `src/shared/` |
| 16 | `origin/main`, the plan commit; merged | `shared/password.tsx`, `shared/passwordask.tsx`, the `.pw-*` rules; small, shipped first |
| 17 | `origin/main`, the plan commit, with the commits of v1.5 and v1.6; merged | needed no part of 16; its follow-up was the server's and the UI's (items 7 and 8), in `internal/server/users_api.go`, `internal/store/` and `admin/Users.tsx` |
| 18 | `origin/main`, the plan commit; merged | `shared/card.ts`, `chrome/Cards.tsx` and the card partials; met 17 in `admin/Users.tsx` |
| 19 | `origin/main`, the plan commits of v1.4 and v1.5; merged | `shared/listrow.tsx` (new), the five rows' files and one line of `connect.tsx`; none of the source files of 15 to 18 |
| 20 | `origin/main`, the plan commit of v1.7 | `shared/dialog.tsx`, `shared/popup.ts`, `shared/passwordask.tsx`, `style.css`, `index.html` and `connect.html`; no source file of 21's |
| 21 | `origin/main`, the plan commit of v1.7 | `shared/password.tsx`, `admin/Users.tsx`, `internal/server/users_api.go` and the six language files; no source file of 20's |

- The commits of v1.4, v1.5 and v1.6 rode with the pull requests of Blocks 16, 19
  and 17 and are on `main`.
  The commit of v1.7 is one local commit that the branches of Blocks 20 and 21
  share as their first: the plan's revision rides with the code and is not pushed
  alone, so whichever block merges first lands it and the other finds it there.
  In the texts of Blocks 20 and 21 "the commit of this revision" is that of v1.7.
- The order of merging is the owner's; Block 20 is built first and on its own, so
  that the phone's check of the app's WebView (D65) can start from its branch;
  Block 21 is built beside it.
  AP SecondFactor's correction line waits for Block 21's merge ("Who is told").
- A branch merges `origin/main` before its pull request (merge, never rebase), and
  so does one whose base has merged.
  Blocks 20 and 21 meet in `docs/ui.md`, `docs/ui-testing.md`,
  `tools/ui-test/README.md` and `tools/ui-test/helpers.py` (Block 20 changes
  `answer_ask` or the box's selectors only if it must, Block 21 the dice's), and
  in `test_reset_password.py`, which asks the administrator's password through the
  box once; whoever merges second adapts what they meet.
- Ports for the local UI runs, each builder checking that they are free (API, Cube
  and discovery): Block 20 63400, 63500 and 63700; Block 21 64400, 64500 and 64700
  (a run takes eight API ports, four of each of the others, and the fake Cubes'
  control ports 100 above the Cube's, all above 61000, since the system's own
  sockets reach 60999, and at most 65535).
- Each block's tests: the files it touches and what `grep` of `tools/ui-test/`
  finds for the structure, counts and selectors of its parts, in the four
  cases (390 and 1100 px, English and German), and the two guards,
  `go test ./tools/ui-test/idioms/` and `go test -run
  'TestUI|TestParallelOrListed' ./internal/server/`; the whole suite is CI's.
- A reviewer reads each diff before its push, as for Blocks 1 to 19.

### Who is told

For Blocks 7 to 14 the orchestrating session told both sessions once, before
Block 7, and nothing per block after that.
For Blocks 15 to 18 it told both once, before Blocks 16 to 18 were built, and
nothing per block after that, for `shared/password.tsx`, `shared/passwordask.tsx`
and `shared/card.ts` are shared parts and CI's Android job runs for them; Block
15 changed nothing under `src/shared/` and told no one; no reply was expected.
For Block 19 it told the MobileApp session once, when Block 19 started, and the
AppPages session once Block 19 was merged, at its request: the pull request's
number and the part's API.
The SecondFactor session was told once Block 17 was merged, on 2026-12-13, in one
message, as the owner said on 2026-12-12: "message them only once block 17 is
merged".
For Blocks 20 and 21 it tells the MobileApp and the AppPages sessions once, in one
message, when the first of them starts, and nothing per block after that, and the
SecondFactor session one correction line once Block 21 is merged.

- Session "MobileApp, Block 8".
  Its plan asks that a session changing the server page's shared code is
  told first: `src/chrome/`, `src/signin/`, `src/shared/`, `src/profile/`,
  `components.js` and `login.js`, and `app.js` or `src/shared/tokens.tsx`.
  Blocks 16 to 21 change files under `src/shared/`; Block 18 also changed
  `src/chrome/` (`Cards.tsx`) and the card partials; Block 20 changes `index.html`,
  `connect.html`, `popup.ts` and `dialog.tsx`; no block changes `src/signin/`,
  `components.js`, `login.js` or `app.js`, the sign-in card's field changing
  through the part's look alone.
  What the app's WebView shows of Blocks 20 and 21: the password box and the
  dice, which the owner's phone check (D65) tries on the phone rig after Block 20
  is built.
  Block 19's part, `src/shared/listrow.tsx`, is drawn by the web page's five rows
  alone: AppPages' Block 14 took its handle out of `connect-parts.js` again.
- The AppPages session, of what its plan and this one share:
  - `shared/passwordask.tsx` is drawn at its Store login: the lead line of
    Block 16 is an element of its own, outside `.password-ask-text`, so that
    its tests that read that `p` as one key's text pass unchanged; Block 20 draws
    the box in a `PageModal` and may put a wrapper into `connect.html` (item 3; the
    `#password-ask` mount stays outside it), and `dialog.password-ask[open]` and
    the box's text and ids stay, so that the same tests pass;
  - `shared/password.tsx`'s eye and dice position and the frame's class are
    read by no test of the app, only ids and names; Block 21 changes what the dice
    does (the pair is shown), not its place or its ids;
  - `shared/card.ts` and the card heads are the web page's: the app's pages
    have no card, and the Card component of D45-C is asked of AppPages first;
  - Block 19's part is its D27-D (D54-A), integrated in its Block 14 (#724).
- The SecondFactor session, told on 2026-12-13, once Block 17 was merged, in ONE
  message of three items, none of which Dropdowns builds or plans, with what Block
  17 had built (D61-A's rule among it) and the rule that a store transaction's
  function reads nothing from the store:
  - the password window of D49-A.
    Today the window is 5 minutes fixed from the entry of a password
    (`asks.go`, `proofTTL` in `opaque_api.go`); the decision is an idle window
    of 5 minutes that every passed ask renews, capped (suggested 30 minutes
    from the entry, the number settled in its block), the second factor's code
    freshness (`second_fresh.go`) staying fixed;
  - D57-C: whoever may set a user's password may also Reset 2FA… and Prepare
    2FA… for that user, Key only staying `users`' alone (D56-D, built in Block
    17).
    The server is `mayReset` and `postFactorCode`'s `needManage` for the plain
    code (`internal/server/setupcode_api.go`, `second_api.go`), where the
    one-time code in place of the password already asks `maySetPassword`;
    `actionsOf`'s `reset` and `code` conditions in `admin/Users.tsx`; the
    "One-time codes" section and the table of capabilities of
    `docs/api-v1.md`, and the tests; the line of that section that says a
    code writes a `second_factor_reset` warning, which the code does not, is
    for it to correct;
  - D59-A: only a holder of `audit` settles a `second_factor_reset` finding,
    not the user of that name, `users` or `guests`, and the user's own setting
    up of a new factor settles nothing: `signInRights` and `signInRightsOf`,
    `settleFactorResets` and `settleLogAlert` in
    `internal/server/logalerts.go`, and the alert table,
    `alert_settle_forbidden` and the text of the warning in `docs/api-v1.md`.
    Left to it: whether the user's own banner (`factor_resets` of `GET
    /api/v1/me`) may drop on enrolment while the auditors' alert stays.
    A failed sign-in's rules are not touched (FailedSignIns.D11-A).

  That message said that Key only writes no `second_factor_reset` finding.
  D64-A changes it: once Block 21 is merged, ONE line to the session corrects it,
  and says that Key only now writes the finding where it takes a factor, by its
  writer `logFactorReset`, so that D59-A's rule of who settles it covers that line
  too.
  Reset password… is only the form that makes the window matter.

### The app's pages, handed on

The app's own pages (`connect.html`, `connect.js`, `connect.tsx`) and the
app's server list are AP AppPages' (v1.3 on `main`, its Blocks 13 and 14 merged
as #716 and #724).
Nothing in Blocks 7 to 19 planned or changed them but one line of `connect.tsx`,
which Block 19 added to register the list row's head (D54-A) and AppPages' Block 14
took out again with the server row's own part.
Block 20 is the one block that may change one of them again, `connect.html`, for
the wrapper round the page's content (item 3), and AppPages is told of it.

## Open points

Each is settled as fix, carry or drop before the plan retires; there is no
retirement while one is open, and none is offered with this revision.

1. **The checks on real browsers and devices** (D21, settled in part).
   The owner checked the new components in Firefox and in Chrome on Windows,
   in Chrome and Firefox on Android and in Safari on macOS (all passed).
   Not checked: a real screen reader, and a phone's Safari.
   Recommended: carry them until the owner has them to hand; no block waits
   on them.
2. **The first nightly's app job** with D19-B's version, which has no bundle
   step of its own (D22, open).
   The job ran in the nightly of 2026-12-11, which started before #684
   merged, with Block 6's first version, which had one, and succeeded.
   Its failure fails no release (`continue-on-error`).
3. **The app's own pages**, with the app's server list: carried to AP
   AppPages (v1.3 on `main`); settled, and nothing for this plan to do.
4. **D36 to D38**: settled on 2026-12-13, D36-A, D37-C and D38-A, all built as
   they are; D36-A's help text is Block 21's, D37-C's cleanup is point 16.
5. **D52 and D53**, answered as D52-C and D53-A: settled; Block 17's text
   follows them, and D56-D, D57-C, D58-A and D59-A, answered 2026-12-12,
   settle what Key only takes and who may use it.
6. **The password manager's icon** (D51-A): settled.
   The owner checked the Reset password… box with KeePassXC and the icon works
   there ("working well"); what failed in the Confirm box was the top layer,
   which D66-A answers (Block 20).
7. **The password window** (D49-A), **who may Reset 2FA… and Prepare 2FA…**
   (D57-C) and **who settles a reset** (D59-A): handed to AP SecondFactor in one
   message on 2026-12-13, once Block 17 was merged; what is left here is one
   correction line after Block 21 (point 12).
8. **Server backups' Adders** (`sb-target-add`, `sb-key-add`), which D45-C
   does not name, and **a Card component**, which D45-C defers until AppPages
   asks: carried, and dropped at the retirement if nothing asks.
   Recommended: carry.
9. **The heads Block 19 leaves** (D55-B): Identities, Tokens, Cube backups, the
   room's tile and the app's server row, each a later block with the variant of
   the part it needs (Block 19, item 3), the server row being AP AppPages'
   Block 14, merged: carried, none planned here, dropped at the retirement if
   nothing asks.
   Recommended: carry.
10. **The command line** (D56-D): settled as carried, with no change: `massimo
    user passwd <name>` sets a password (ends the sessions, keeps the factor) and
    `passwd <name> -code` removes the password and prints a code; `totp <name> off`
    turns the factor off, prints a code to sign in beside the password, and writes
    the audit row and the `second_factor_reset` finding; `add` and `rename` take
    `-no-password` for a user with keys only, and `passwd` has no such flag.
    A sole owner locked out by the second factor is freed by `totp off`, and where
    the password is lost too `passwd -code` follows; a command that does what Key
    only does would have no recovery use, since it leaves no way in.
11. **A question before Key only's Save**: settled, D63-B (Block 21).
    The recommendation of v1.6, none, the hint being the warning, is not taken.
12. **A `second_factor_reset` warning for Key only**: settled, D64-A (Block 21).
    The recommendation of v1.6, none, was wrong: "Key only gives no one a way in"
    holds for the removal alone, not for the removal followed by a password set by
    the same `users` holder, which signs in and enrols a new factor with no
    finding; the owner's question corrected it.
    One line to AP SecondFactor follows Block 21's merge ("Who is told").
13. **The provider's sign-in beside Key only**: settled: the hint says "A sign-in
    through a provider stays." where the user has one, from the boolean
    `has_provider`, and does not name the provider; names would need `GET
    …/users/{name}/identities` on opening the box.
14. **One's own removal** (D56-D): the owner left it blank, so the default stands: a
    user who removes their own password keeps their second factor and pending code,
    as today, and nothing is pruned; the second factor's own turn-off is its own
    button.
    Carried, unchanged, until the owner says otherwise.
15. **The app's WebView and the password box** (D65): open, until the owner has
    tried the real boxes on the phone with a build of Block 20; B, an in-app sheet,
    follows only if that shows trouble.
16. **AP UI cleanup & consistency** (D37-C): carried.
    The owner wants a clear structure of levels, groups and their headers, used
    everywhere; no list, file or plan of it exists yet, and Integrations' three
    plain `h4` titles are its first item.
    Recommended: carry, and write the AP when the owner asks for it.

## Proposed commit messages

- The plan: `chore(aps): +Dropdowns v1.7`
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
- Block 15: `feat(ui): A Cube head's problem pile wraps beside its name, the ⋯
  staying right-most`
- Block 16: `feat(ui): A password field's eye and dice sit beside its input, and
  the password box leads with one line`
- Block 17: `feat(ui): Reset a user's password in a box from its menu; Add a
  user takes it twice`; its follow-ups: `feat(users): A password removed for
  another user takes the second factor and a code with it`, `feat(ui): Reset
  password's Key only is offered to a holder of users and says what it takes`,
  `fix(users): Key only for a user with a second factor needs the signed-in
  session a reset needs` and `fix(users): Key only's rule asked in a transaction
  reads nothing from the store, and guards the display name`
- Block 18: `feat(ui): A card's add buttons and Look again are in a ⋯ menu in
  its head`
- Block 19: `refactor(ui): A list row's head is one shared part, the ⋯ always
  right-most`; its follow-up (D60-A): `fix(ui): An icon without a label is drawn
  as decorative`
- Block 20: `fix(ui): The password box leaves the browser's top layer, so that a
  password manager works in it`
- Block 21: `fix(ui): The dice shows the password pair as the eye does, and Key
  only asks before it takes what it takes` and `feat(users): Key only writes the
  second factor's reset finding where it takes a factor`

Blocks 1 to 19 are merged under these messages.
The messages of Blocks 20 and 21 follow the owner's decisions above; another
answer changes their words.
Block 19's `Key changes:` has the line `- No CHANGELOG bullet:` and says why
(Block 19, item 4).
Pull request titles: `merge(Dropdowns/Block-<n>): <headline>`, at most 101
characters, so that " (#n)" fits in 108: for Block 20 "The password box leaves the
browser's top layer for password managers", for Block 21 "The dice shows the pair,
Key only asks first and writes its finding".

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
- v1.4 (2026-12-12): by `PLAN++`, with the owner's D39-E to D51-A of
  2026-12-12 (the Cube head's pile, the home of this change, a user's
  password and 2FA, the create-password part, the card menu, three plainer
  titles, the password window, the password box's text and the password
  field's frame), D27-B and D28-B (built and merged as #711 and #712, folded
  in, D27-A and D28-A superseded), D21 updated (Safari on macOS passed), and
  D52 and D53 raised, built as their recommended options; Blocks 7 to 14 are
  built and merged (#691, #696, #697, #699, #698, #700, #707, #692), "What
  Blocks 7 to 14 became" lists what differed, and the corrections the reviews
  and the merges showed are in the blocks' text; Blocks 15 to 18 added, the
  Cube head's pile, the password field's look and the password box's text,
  Reset password… with Add user and the 2FA items, and the card menu; D22 and
  D36 to D38 still open, built as option A; no retirement offered.
- v1.5 (2026-12-12): by `PLAN++`, with the owner's D52-C and D53-A (the answers
  to D52 and D53, which v1.4 built as option A: the create-password select
  gains Key only, in the Reset password… box for a user who has a password
  alone, and the old warning of One-time code instead of password is the
  select's hint), D54-A and D55-B (the shared list-row part, AP AppPages'
  D27-D, built here as Block 19 with five adopters); Block 17 follows D52-C
  and D53-A (items 1 to 3 and 6, its tests); the Analysis "The ⋯ heads of
  2026-12-12" is added, the 17 places that draw a ⋯ and the five shapes of their
  heads; Block 19 added, with its place in "Build order and bases", "Who is
  told" and the open points (5 settled, 9 new); D22 and D36 to D38 still open,
  built as option A; no retirement offered.
- v1.6 (2026-12-12): by `PLAN++`, with the owner's D56-D, D57-C and D58-A (Key
  only prunes the password, the second factor and a pending one-time code, and
  is `users`' alone; whoever may set a user's password may also Reset 2FA… and
  Prepare 2FA…; Add a user keeps Key only for `guests`), D59-A (only `audit`
  settles a reset's warning) and the timing of the hand-off to AP SecondFactor
  (one message, once Block 17 is merged); Blocks 15, 16 and 18 are merged
  (#721, #719, #720), Block 17 is the draft #722, Block 19 the draft #723;
  Block 17's text keeps items 1 to 6 as built, changes items 1 to 3 and 6, and
  adds its server (item 7), its UI (item 8, with the review's four fixes) and
  what stays out (item 9); the Analysis "Who may do what with a user's password
  and second factor" is added, with a table and the states a user passes
  through; "Build order and bases", "Who is told", the open points (10 to 14
  new, 5 and 7 changed) and the proposed commit messages follow; D22 and D36 to
  D38 still open, built as option A; no retirement offered.
- v1.7 (2026-12-14): by `PLAN+`, with the owner's D36-A (the "?" of Linked accounts
  in the header, its help text reworded to say what linked accounts are), D37-C (the
  three titles stay, the structure is carried as "AP UI cleanup & consistency") and
  D38-A, D60-A (an icon with no label is decorative, merged as #727), D61-A (Key
  only for a user with a second factor goes through Reset 2FA's rule, built in
  #722), D62-A (the dice presses the eye), D63-B (Key only always asks first), D64-A
  (Key only writes the reset's finding where it takes a factor), D65 (the app's
  WebView is checked on the phone, open) and D66-A (the password box leaves the
  top layer); the owner's password manager test of 2026-12-13 and 14 is in the
  Analysis; Blocks 15 to 19 are merged (#721, #719, #722, #720, #723), "What Blocks
  15 to 19 became" lists what differed, and Block 17's item 7 is corrected to what
  was built (D61-A); Blocks 20 (the password box leaves the top layer) and 21 (the
  dice, the question and the finding of Key only, the Linked accounts' help) added;
  "Build order and bases", "Who is told" (SecondFactor was told on 2026-12-13, one
  correction line follows Block 21), the open points (4, 6, 7, 10 to 13 settled, 14
  carried, 15 and 16 new) and the proposed commit messages follow; D22 and D65 still
  open; no retirement offered.
