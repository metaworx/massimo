# AP UnsavedMarks v1.1: marks for unsaved settings

## TL;DR

A settings form keeps what is changed in it until it is saved or reset,
and the page says where changes are unsaved.
It is built once, in the shared parts,
and every settings form with a Save has it:
all five blocks are built and merged.

- a draft → kept by a key, outlives its form;
  forgotten at sign-out and when what it belongs to is gone
- Save: clean, plain and off → changed, accent → unsaved,
  amber sign → saving → failed, red sign, or saved, the check
- unsaved → on leaving the form, or 60 s after the last change
- Save paired with Reset, Cancel or both
- the nearest pill → a disk naming the part; a click opens it
- settings without a pill → one in their section; the menu → a sign
- leaving the page with unsaved forms → the browser's prompt, then the
  page's dialog with the list; at sign-out the dialog asks first (D8-A, D9-A)
- plain forms, commands and settings saved at once → unchanged
- Block 5's last part reached main with AP UiParts' Block 13;
  retirement is the owner's word

### Blocks

1. Mechanics: the drafts' store, the forms' registry, Save's states,
   Reset, the pill's item, the icon; first user Cube settings - built, merged
2. Rooms: the virtual thermostat's settings, the row's and the tile's pill -
   built, merged
3. Leaving: the question on leaving the page and at sign-out, with the list -
   built, merged
4. RoomConfig: a room's configuration, with AP UiParts' Block 8 - built,
   merged
5. Sections: a section's pill and the menu's sign,
   with AP UiParts' Blocks 10 and 13 - built, merged

## Discussion

### What is decided

The owner, 2026-11-16, at the gate of AP UiParts' Block 7,
where the proposal was made (D184 there);
the numbers are that plan's and are cited so:

- **UiParts.D184-A.**
  Block 7 went out as it was; this plan keeps what is typed, for every form.
- **What is typed survives its form's closing,**
  until it is saved, reset or the page is left.
- **UiParts.D186-A.**
  Amber comes when the form is left with unsaved changes -
  closed, or the focus gone elsewhere - and 60 s after the last change.
- **UiParts.D187-A.**
  The parts only, each region as it becomes one:
  Cube settings and the virtual thermostat first,
  a room's configuration with AP UiParts' Block 8.
- **UiParts.D188.**
  Settings without a pill near them, as System settings and My settings,
  get a pill in their section, and a sign in the header's menu as well.
- **UiParts.D189-A.**
  Any failed save turns the sign red, also a value the server refused.
  A save that went through, a Reset or a Cancel clears it.
- **After a save** the sign is the OK check.
- **Save is paired** with a Reset, back to the stored values, or a Cancel,
  back to the stored values and the settings closed where that applies, or both;
  the form decides.
- **The signs stand before the button's text.**

The owner, later that day, on the findings:

- **Save, clean:**
  off, no sign, no accent colour.
  **Save, changed:** no sign, the accent colour.
- **Leaving:**
  while a form is unsaved and the user closes or leaves the page,
  a dialog asks for confirmation, with a list of the unsaved forms,
  each of which can be clicked.
- **The other UI plans are on hold** and wait for AP UiParts' Block 7 and for
  this plan.
  So the change to the shared problem list is this plan's to make.
- **`PLAN++`.**
  No gate had stated a scope for it, so it runs this plan's blocks only:
  no block's branch is pushed, no pull request opened and nothing retired
  without the owner's word.

### Decided in the writing

Each as recommended, and each small enough to change afterwards:

- **D1-A.
  When a draft is forgotten** (the owner's question).
  When what it belongs to is gone from the server: its Cube removed,
  its room or its device deleted.
  And at sign-out.
  - Not when the Cube is disconnected: it is still there,
    and a save then fails, red, until it is back.
  - Not when another Cube is chosen: the drafts stay, each with its Cube,
    and that Cube's entry in the header's list shows the disk.
- **D2-A.
  How long the check stays.**
  It fades with the result line, after 5 s, and Save is clean again.
  A form opened an hour later then shows no check from before.
- **D3-A.
  A click on the pill's item** opens the part it names and puts the focus into
  it.
- **D4-A.
  How the signs are drawn.**
  On Save: the page's warning mark, amber; its cross, red; its check.
  In a pill: the disk as a sign with the corner mark,
  as the cog and the log have theirs,
  so that the state reads without its colour.
- **D5-A.
  A refused value** shows as the red sign and the message line.
  Its field is not outlined: the API names no field.
  That would be a plan of its own.
- **D6-A.
  Settings saved at once,** as the preferences and the switches of Maintenance,
  have no Save and get nothing.
- **D7-A.
  Saving while the server is not reached** is a failed save, red.
  The page when the server is gone (`docs/roadmap.md`,
  item 5) is not part of this plan.

### Decided before Block 3

The owner, 2026-11-16,
on the two points the plan left open (NOTE UnsavedMarks v1.0:
decisions on leaving):

- **D8-A.**
  On closing, reloading or leaving the page while a form is unsaved,
  the browser's own prompt asks; a browser allows nothing else there.
  Where the user stays, the page then shows its dialog with the list of the
  unsaved forms, each of which opens its form when clicked.
  At sign-out, where the page itself drops the drafts,
  its own dialog with the list asks first.
  (B, the browser's prompt alone with the dialog at sign-out, and C,
  no prompt on leaving, were the other ways.)
- **D9-A.**
  Moving inside the page, to another of its pages or to another Cube,
  asks nothing: the drafts are kept,
  and the pill, the section and the menu's sign say where they are.
  (B, the dialog asking there too, was the other way.)

Block 3 no longer waited.

### What stays as it is

- The plain forms, until their region is a part.
- A command is no setting: the House panel, the holiday form
  and the tile's stepped setpoint keep their own ways.
- The "changed meanwhile" notice of a draft.

## Analysis

The findings this plan rests on are
`wip/2026-11-16_18-16_ANALYSIS_UnsavedMarks_findings.md`:
every settings form with its buttons and its nearest pill,
what each shared part lacks, the pills and sections,
how a save fails, the icon, the tests, and the cut.
What bears on the blocks:

- **A draft is the component's state today** (`useDraft`,
  `ui/src/shared/field.tsx`) and goes with its form.
  A Cube's panel keeps its typing only while it is folded,
  not from the list to the page.
- **`FormFooter` has one look for Save** and no Reset.
  The turning ring of a running request comes after the text.
- **An entry of the problem list cannot be clicked,**
  and it has no kind for "unsaved".
  Block 6's NOTE of AP UiParts named the same change for the header.
- **The guard types and then moves the focus out.**
  That turns a form amber:
  it has to take the sign as a child of the same button,
  and clear the drafts between its views.
- **A section's badge box is emptied at every call** of `sectionBadges`;
  a part's pill needs a place of its own beside it.
  The header's menu is plain and has one mark, the log's.
- **Block 8 of AP UiParts** removes the tile's waiting for the focus,
  the event amber uses, and moves the forms with the most to lose:
  a room's configuration drops its edit when it closes.

## Implementation Plan

As a block of AP UiParts is run:
a sub-agent on Opus 5.5 builds it in the session's worktree, without a commit;
a second reader checks it for reuse against the later regions' plain code;
the commits are made from recorded trees.
The reuse rule of the contract holds:
what is not about a region is a shared part, a region writes no copy of one,
and nothing is written without a user.
Each block is one pull request, pushed and opened at the owner's word.
Block 1 is cut from Block 7's branch of AP UiParts while that is not on main.

### Block 1: Mechanics

- **`ui/src/shared/forms.ts`,** knowing no region:
  - the drafts' store: a place by a form's key and a field,
    holding the draft and the stored value it started from;
    forgetting by a key's beginning;
  - the registry of forms with unsaved changes, as a signal:
    key, the part's name as a text key with its arguments, state,
    the error, and how to open it;
  - a form's hook: its state, the leaving of the focus,
    the 60 s after the last change, `save`, `reset` and `cancel`.
- **`useDraft`** takes a place and behaves as today without one.
- **`FormFooter`:**
  Save by its state - clean, plain and off; changed, accent; unsaved,
  the amber sign; saving, the ring; failed, the red sign; saved, the check,
  for 5 s - the sign a child before the text; Reset beside Cancel.
- **The problem list:**
  an entry with an action, drawn as a button,
  and the kind `unsaved` with its disk.
- **The icon:**
  the disk as a symbol and as a sign with the corner marks.
- **The texts,** in all six languages.
- **Cube settings,** the first user: its drafts by the Cube's serial,
  kept from the list to the page; Reset; the item in the panel head's pill
  and in the header's entry of the Cube, which opens the panel.
- **Forgetting:**
  at sign-out and when a Cube is removed.
- **The guard** takes the sign and clears the drafts between its views.
- **Tests,** `tools/ui-test/test_unsaved.py`:
  the states one after another, the 60 s shortened,
  a save not reached and a save refused, Reset,
  the pill's item and its click, the typing kept from the list to the page.
- **Documents:**
  `docs/ui.md`, "How the page is built" and "Cube settings";
  a CHANGELOG fragment.

**Verification:**
`make ui`, gofmt, `go vet` for the three platforms, `go test ./...`,
`make ui-check`, the guidelines' checks;
the touched UI test files in all four cases, the guard among them;
the new test fails on the page before the change.

#### How it went

NOTE UnsavedMarks v1.0: how Block 1 went.
Built and merged.

What it made:

- `ui/src/shared/forms.ts`:
  the drafts' store by a form's key, the forms with changes not saved,
  and a form's hook with its state, its save and its Reset.
- `useDraft` with a place, and `FormFooter` with Save's look and Reset.
- The problem list: an item with an action, and the kind `unsaved`.
- The disk, as a symbol and as a sign with the corner marks.
- Cube settings, the first user:
  what is typed is kept, Save shows its state, Reset stands beside it,
  and the Cube's problem lists show the disk, which opens the settings.
- `tools/ui-test/test_unsaved.py`, and a marker `clock` of `conftest.py`
  for a test that moves the page's clock.

Decisions.
The owner, 2026-11-17: each block of this plan, when it is done,
is pushed and gets its pull request.
Made in the run, each as its builder recommended,
and small enough to change afterwards:

- **D10-A.**
  After a save the check on the button fades after 5 s;
  the message in the Cubes' message line stays,
  as every message there did before.
  One runner writes that line, and a second one for saves alone
  could wipe the other's text.
- **D11-A.**
  A key typed in a form marked unsaved makes it changed again:
  the amber sign and the disk go until the form is left again or a minute has
  passed.
  A failed save stays red.
  A form with nothing left to send is clean, also after a failed save.

Different from the plan:

1. A sub-agent on Opus 5.5 wrote it in the session's own worktree,
   without a commit,
   and reworked eight points after a second reader had checked it;
   the commits were made from recorded trees.
   It stood still overnight and once more when the session restarted,
   and was woken to finish.
2. Two commits: the shared parts; Cube settings.
3. The guard is unchanged.
   It passes with the new code as it is:
   it needs neither to accept the sign nor to clear the drafts between its
   views.
4. The 60 s are not a setting.
   A test moves the page's clock with Playwright's,
   which has to be installed before the page's scripts run:
   the marker `clock` does that.
5. The action is an item's, not an entry's:
   the disk is one badge inside a Cube's entry.
6. The list of forms holds the changed ones too,
   not the unsaved and failed alone, for Block 3:
   a form changed and still focused is not unsaved when the page is closed.
   The pill leaves them out.
7. The list keeps no error text.
   The shared runner says only whether a request was taken;
   the error is in the message line.
   Named as a gap.
8. The time a success stays shown moved from the rooms' script to
   `components.js`, since a shared part reads it now.
9. The focus after a click on the disk asks whether the form is
   shown by a check every browser has; the first one written is missing
   in Safari before 17.4.
10. The part's name in the item is the text Cube settings has already;
    no new one was added for it.

What the second reading found,
three faults that later blocks would have built on, all corrected:

- A drawing without end, waiting for Block 2.
  The list was set again at every drawing of an unsaved form,
  because how to open it was compared as a function.
  A pill on the row that holds its form would have drawn the form,
  which would have set the list, which would have drawn the pill.
  The list now carries one function per form for its whole life.
- A Cancel that resets and closes marked the form unsaved,
  since Reset left it counted as changed until its next drawing.
- The question on leaving could not see a form still being typed in.

For the blocks that use it:

- One form hook per form element.
  A form of tabs takes a key per tab under its owner's key;
  that also gives a section its beginning of a key.
- A form whose stored values load later takes no place before they have loaded,
  or its draft starts from a placeholder.
  The virtual thermostat's settings are such a form.
- A part that reads the unsaved forms also reads its region's counter.
  A part that reads a signal is drawn again only for that signal:
  the Cube panel's head missed a Cube changed in place until it did.
- An item's action closes the list, as every button in a menu does.
- A region forgets its forms after a load that succeeded,
  never at a drawing: a failed load must forget nothing.
- `form-reset` and `form-cancel` are the footer's two classes,
  the same in every form; a test selects by them and the form's place.

What verified it:

- The new test on the page before the change:
  all six of its tests failed, in the builder's run; they pass after it.
- One test cannot fail on the old code yet:
  the one for a form taken away after a Reset or a save.
  A Cube's form taken away is drawn again at once, in its other place.
  It bites from Block 2 on.
- Reuse: a second reader against the plain forms of the later blocks;
  eight points reworked.
- Before the merge of main:
  `make ui`, gofmt, `go vet` for linux, windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make ui-check`,
  the types' `-check` and the guidelines' twelve checks pass;
  twelve UI test files in all four cases, 448 passed and 60 skipped,
  in the builder's run and in the session's.
- After the merge of main: the same, and `make cross`;
  fourteen UI test files in all four cases, the guard among them:
  508 passed and 60 skipped, none failed.
- Not run: the whole UI suite, which is CI's; `make race`; `make lan-test`.

### Block 2: Rooms

- **The virtual thermostat's two settings:**
  their drafts by the room (as built: key `rooms:<serial>:<id>:vwt`),
  kept when the device list closes; Save off while nothing is changed; Reset.
- **The item** in the device row's pill and in the tile's;
  its click opens the device list at the row.
- **Forgetting:**
  when the room or the device is gone.
- **Tests:**
  the settings typed, the list closed and opened; the tile's pill and its click.
- **Documents:**
  `docs/ui.md`, "Rooms"; a CHANGELOG fragment.

**Verification:**
as for Block 1, with the rooms' test files.

#### How it went

NOTE UnsavedMarks v1.0: how Block 2 went.
Built and merged.

What it made:

- The virtual thermostat's two settings keep what is typed:
  when the device list closes and opens, when the rooms load again,
  when a device reports and while another Cube is chosen.
  Save shows the form's state, and Reset stands beside it.
- The disk while they are unsaved or a save failed:
  in the device row's pill, in the tile's,
  and under the Cube in the header's list and in its panel's head.
  Its click, from any page, chooses the Cube, shows the rooms,
  opens the device list and puts the focus into the settings.
- In the shared parts: a place says what stored value its draft holds;
  `hasChanges` says whether a form has changes; a field can be off.

Decisions, made in the run and small enough to change afterwards:

- **D12.**
  A room form's disk shows under its Cube, on every page,
  and opens the form from anywhere.
  The builder had left it on the rooms page alone.
  It follows from D9-A: moving to another page or Cube asks nothing
  because the pills say where the unsaved settings are.
- **D13.**
  A form whose stored values load later, and that has its drafts already,
  draws from them at once; one that has none yet keeps its fields off
  until the values have come, and says so where they cannot be read.
  As first built, what was typed before the values came was dropped,
  and a list opened again showed other values for a moment.
- **D14-A.**
  Outside expert mode the disk shows all the same,
  and the virtual thermostat's row shows while its settings have changes;
  saved or reset, it is an expert's row again.
  Nothing switches expert mode on.

Different from the plan:

1. A sub-agent on Opus 5.5, without a commit, and a rework of eight points
   after a second reader; the commits were made from recorded trees.
2. Two commits: what the shared parts gained; the settings.
3. The drafts are kept by the room, where the plan said by the device:
   a save that changes the radio address keeps the form.
   The key is `rooms:<serial>:<id>:vwt`;
   a room's configuration takes keys beside it, under the room's.
4. A room's forms are not under the Cube's key.
   The Cube's entry lists them beside its own;
   a Cube that is no longer served forgets both.
5. Forgetting has a call of its own, after the rooms' load,
   and only for a Cube that is connected with its greeting:
   before its first greeting the server answers the rooms' load with nothing,
   which the page reads as no rooms.
   Not connected, a Cube forgets no draft and keeps the rooms last seen.
6. A room hidden in Cube settings is no longer in the load's answer,
   and its forms are forgotten.
7. After a save the form shows what was sent,
   also where the stored values cannot be fetched again.
8. The row's key is the room's, not the radio address:
   saving a new address builds nothing again.
9. No drawing for expert mode was needed once D14-A was taken;
   a plain function written for it went again.

For the blocks that use it:

- A room's forms in the tile's pill are listed through the virtual
  thermostat's device entry today.
  A configuration tab needs an entry of the room, and one list of the
  room's forms that does not name the virtual thermostat twice.
- A tab's open calls the configuration's own opening with its tab;
  this form's open closes the configuration.
- A form's open has to work from anywhere:
  the header calls it, and the list on leaving the page will.
  What it needs after a load is kept as a request and carried out by the
  call after the load.
- A disconnect in a test is the Cube's `connected` set to false in
  the page with an empty answer for its rooms; no real one is made.

What verified it:

- The new tests on the page before the change:
  all nine failed, in the builder's run; they pass after it.
- That drawing settles: a test counts the drawings of the form and its pills
  while the form is unsaved and both disks show.
  With Block 1's fault put back on purpose the page froze and the test hung,
  in the builder's run.
- Reuse: a second reader against the configuration's tabs;
  eight points reworked.
- Before the merge of main: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `MASSIMO_ENV_FILE=/dev/null go test ./...`,
  `make ui-check`, the types' `-check` and the guidelines' twelve checks pass;
  UI tests in all four cases: thirteen test files in the builder's run,
  532 passed and 60 skipped; fourteen in the session's,
  540 passed and 60 skipped.
- After the merge of main: the same, and `make cross`;
  fourteen UI test files in all four cases, the guard among them:
  556 passed and 60 skipped, none failed.
- Not run: the whole UI suite, which is CI's; `make race`; `make lan-test`.

### Block 3: Leaving

Waited for D8 and D9, decided before it (D8-A, D9-A).

- **On closing, reloading or leaving the page** while a form is unsaved:
  as D8-A decides.
- **A dialog with the list** of the unsaved forms, a shared part,
  each item opening its form.
- **Sign-out** asks first, with the list.
- **Tests:**
  the prompt asked for and not asked for; the list; sign-out.
- **Documents:**
  `docs/ui.md`; a CHANGELOG fragment.

**Verification:**
as for Block 1.

#### How it went

NOTE UnsavedMarks v1.0: how Block 3 went.
Built and merged.

What it made:

- The browser's prompt on closing, reloading or leaving the page
  while a settings form has changes not saved.
- The page's dialog, where the user stays:
  the forms with changes, each a button that opens its form.
- The same dialog at a sign-out, which drops the drafts:
  Stay, or the button that signs out.
- In the shared parts: `FormsDialog`; the forms with changes as items;
  every changed form counted as left.
- A region of its own, `ui/src/leaving/`, for the dialog.

Decisions, made in the run and small enough to change afterwards:

- **D15-A.**
  Closing the dialog puts the focus back where it was.
- **D16-A.**
  A click on a form in the sign-out's dialog opens the form and does not sign
  out.
- **D17.**
  The browser asks for every form with changes:
  the one still being typed in and the one being saved too,
  not only those marked unsaved, as D8-A is worded.
  Each of them would be lost.
- **D18.**
  The dialog comes a second after the browser's prompt.
  A browser does not tell the page how its prompt was answered,
  and a page that is left runs on until the next one comes:
  shown at once, the dialog appeared on a page that was leaving.
  Where the next page takes longer than a second it still does, briefly.
- **D19.**
  Where the last form is saved while the sign-out's question is open,
  the sign-out goes on.
- **D20.**
  After a session has expired, the sign-in keeps the drafts for the same
  user and forgets them all where another user signs in.

Different from the plan:

1. A sub-agent on Opus 5.5, without a commit, and a rework of eight points
   after a second reader; the commits were made from recorded trees.
2. Two commits: the shared dialog and what the forms' list gained;
   the region and its users.
3. Who mounts the dialog.
   A region of its own with a place of its own at the end of the page:
   the page's chrome is plain until AP UiParts' Block 14,
   and no region imports another.
   It belongs with the chrome once that moves.
4. The page's own reload for a newer server waits while a form has changes.
   It would have raised the browser's prompt with nobody having done anything.
   The server's sign shows the newer version meanwhile,
   and the reload follows at the first poll after the form is saved or reset.
5. The prompt's listeners are there only while a form has changes.
   A page that always listens can lose the browser's back and forward cache.
   They are added by an effect of the list itself, not of a part:
   a part's effect came a frame late,
   and a reload right after typing was missed.
6. The page hidden takes a stay's dialog back,
   so that a page kept for the back button comes back without it.
7. "Forget key" asks as Sign out does, under its own name.

For the blocks that use it:

- `FormsDialog` is the forms' list with a title, not the page's modal.
  A later modal takes its shell out:
  opening on a property, the focus, the closing.
- Block 5 needs the worse state of several forms, failed over unsaved,
  from the forms' list; it was not there yet.
- A test of the browser's prompt first gives the page a click:
  without one a browser shows no prompt whatever the page does.
  The first test written for "nothing asks" could not fail for that reason.
- A test waits until the form is listed before it leaves the page:
  a form is listed after its next drawing.

Defects found outside the block, not fixed:

- A request that met an expired session is sent again after the sign-in,
  whoever signs in.
  A save typed by one user can so be sent under another's key.
  It was so before this plan.
- A sign-in through a provider leaves the page,
  so the browser's prompt asks there too;
  staying then shows the dialog above the sign-in,
  and its forms cannot be shown while signed out.

What verified it:

- The new tests on the page before the change:
  four of the first five failed, and five of the ten after the rework
  failed on the block as first built, in the builder's runs.
- What a headless browser cannot show: the prompt as a person sees it.
  The tests answer the browser's dialog event.
- Reuse: a second reader; eight points reworked.
- Main was merged before the block was built,
  and had not moved when it was done.
  On that tree: `make ui`, gofmt, `go vet` for linux, windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make cross`, `make ui-check`,
  the types' `-check` and the guidelines' twelve checks pass.
- UI tests in all four cases: eleven test files in the builder's run,
  536 passed and 60 skipped; thirteen in the session's,
  576 passed and 60 skipped.
  None failed.
- Not run: the whole UI suite, which is CI's; `make race`; `make lan-test`.

### Block 4: RoomConfig

Inside Block 8 of AP UiParts, or directly after it.

- **Each tab of a room's configuration but Copy**
  (D21) is a form with a key of its own;
  closing the configuration keeps its edit.
- **Cancel** resets and closes; the programme keeps its own resets.
- **The item** in the tile's pill opens the tab it names.

**Verification:**
as for a region of AP UiParts, with Block 1's test extended to a tab.

#### How it went

NOTE UnsavedMarks v1.0: how Block 4 went.
Built with AP UiParts' Block 8, whose NOTE says how that block went; merged.

What it made:

- Four tabs of a room's configuration are settings forms:
  Room, Temperatures, Week programme, and on the Devices tab
  the radiator settings and a form per device.
  Their keys are `cfgFormKey(serial, id, form)`,
  `rooms:<serial>:<id>:cfg:<form>`,
  beside the virtual thermostat's `:vwt` under the room's key, the form `room`,
  `temps`, `program`, `valves` or `device:<radio address>`.
- What is typed stays from one tab to another and when the configuration closes;
  opened again it shows the tab it was on.
- Save by its state, Reset beside it, and Cancel, which resets and closes;
  the week programme keeps its own resets,
  and its draft is the programme kept in its form's place.
- The disk in the room's own entry of the tile's pill and under the Cube,
  "Living room, Temperatures: not saved"; its click, from any page,
  opens the tab with the focus in the form (`openForm`,
  by `openRoom` of `store.ts`, which `openSettings` uses too).
- Forgetting as Block 2 forgets the virtual thermostat's,
  and a device's form also when the room no longer has the device.
- `tools/ui-test/test_unsaved.py`:
  Block 1's test extended to a tab, and the cases of the decisions below.

Decisions, taken in the run under the owner's `EXEC++`,
each the owner's to change:

- **D21.**
  The Copy tab is a command, not a settings form:
  no marks, no disk, no question on leaving.
  So the plan's "A command is no setting" has it,
  against this block's "each tab".
  What it copies stays chosen across a close.
- **D22.**
  After a copy that went through the rooms chosen are cleared,
  and what is copied stays as it was set.
- **D23.**
  A write the Cube discarded, or that failed in part,
  is a failed save and stays red:
  only what was taken counts as stored (from UiParts.D189-A).
  The plain code took the values sent as stored either way.

Different from the plan:

1. A sub-agent on Opus 5.5, without a commit,
   and a rework of eleven points after a second reader;
   the commits were made from recorded trees.
2. One commit, after UiParts' Block 8's two.
3. The room's own entry of the tile's pill lists the configuration's forms
   (`cfgFormKey(serial, id)`), so the virtual thermostat's are listed once,
   under its own entry.
4. The Copy tab is no form (D21), where the plan made every tab one.
5. An edit in the week programme is a change of its form,
   so the minute starts again and an unsaved form is changed again (D11-A).
6. The session was interrupted on 2026-11-18 in the middle of the rework
   and went on on 2026-11-20.

For Block 5:

- A configuration's forms are keyed under the room's,
  so a section's prefix works for a room as it does for a Cube.
- The worse state of several forms was still not in the forms' list.
- A command, as the Copy tab and the House panel, registers no form.

What verified it:

- The new tests on the page before the change:
  they failed, also the four written in the rework on the tree before it;
  they pass after it.
- Before the merge of main: the checks of UiParts' Block 8 pass;
  twelve UI test files in all four cases: 506 passed and 58 skipped,
  none failed.
- After the merge of main:
  the same checks and nineteen UI test files in all four cases:
  662 passed and 2 skipped, none failed.
- Not run: the whole UI suite, which is CI's; `make race`; `make lan-test`.

### Block 5: Sections

With Blocks 10 and 13 of AP UiParts, as their forms become parts.

- **A place for a part's pill** in each section's head of System settings,
  and in the cards of My settings, which have none.
- **The header's menu:**
  the unsaved sign, joined with the log's mark as the worse of the two,
  and a mark on the menu's item that leads there.

**Verification:**
as for a region of AP UiParts.

#### How it went

NOTE UnsavedMarks v1.0: how block 5 began;
NOTE UnsavedMarks v1.0: how block 5 ended.
Built with AP UiParts' Blocks 10 and 13, whose NOTEs say how those blocks went
(NOTE UiParts v1.0: how Block 10 went; NOTE UiParts v1.0: how Block 13 went);
merged, the last part with UiParts' Block 13.

Block 5 began with UiParts' Block 10 and ended with its Block 13.

Done with UiParts' Block 10, in the step "fix(ui):
The settings lists keep a panel's draft":
the pills of System settings' sections and the header's menu.
Left then, and done with UiParts' Block 13, in the steps "fix(ui):
My profile keeps what is typed" and "fix(ui):
The appearance and the scheme editor keep an edit":
the cards of Personal settings, which had no place for a pill,
and the menu's item that leads there.

How the marks are placed:

- A region of its own, `ui/src/chrome/`, drawn once as `parts.js` loads,
  since the chrome is plain until UiParts' Block 14 and the log's mark until
  Block 11.
- Places the plain chrome leaves alone, each a `part-slot`:
  - a section's pill in its `span.section-pill`, beside the plain badges,
    which `sectionBadges` empties without touching the pill's place;
  - a menu item's disk in its `span.menu-item-mark`;
  - the hamburger's mark in `#nav-menu-mark`.
- `data-forms` names the beginnings of the keys of the forms a place shows:
  a section's its list's (`users`, `roles`, `providers`, `integrations`),
  with its name's text key in `data-title`;
  System settings' item `users roles providers integrations`;
  Cube settings' item `cube` (D24).
- `unsavedTone` of `shared/forms.ts` gives the worse state of the forms under
  those keys: `bad` after a failed save, else `warn`, else nothing.
- The hamburger's mark is the worse of the log's and the forms' of every menu
  item:
  `renderLogSign` of `log.js` hands the log's count and tone to
  `MassimoParts.chrome.log`; its name and tooltip say both.
- An item of a pill names the form and opens it with the focus in it,
  from any page, its card unfolded first where it is folded.
- On Personal settings the pills are each a `span.section-pill.part-slot` in
  a card's head: My profile's with `data-forms="profile"`,
  and My settings', `#prefs`, with `data-forms="scheme"`,
  the scheme editor being in its Appearance card.
  The menu's item `#menu-me` has a `span.menu-item-mark.part-slot` with
  `data-forms="profile scheme"`; the hamburger joins it with the other items'
  marks and the log's.
  A pill's item opens its form in sight from any page:
  the card unfolded, the focus in the form.

Which forms have marks:

- With marks, each a settings form with Save, Reset and the disk: a user's,
  an identity's change (under its user's key), a role's, a provider's,
  an integration's name and an integration's maximum; and, on Personal settings,
  the display name, the own password and the scheme editor.
- Without, and why:
  - the forms that add a user, a role or a provider are commands (D26);
  - an integration user's Acts as is a command, though it keeps its draft (D25);
  - the switches saved at once have no Save, as D6-A has it:
    the password sign-in, a capability for every role,
    whether integrations may ask, an integration's Enabled;
  - Backup and restore holds commands alone, so its section has no pill,
    and neither has Capabilities for every role,
    whose switches are saved at once;
  - My settings' rows and the Appearance choices are saved at once (D6-A);
  - the notification rules are saved a second after the last change
    and have no Save (D27);
  - the link's confirmation in My profile is a command.

Decisions, taken in the run under the owner's `EXEC++`,
each the owner's to change:

- **D24.**
  The hamburger and the menu's Cube settings item also mark Cube settings'
  unsaved forms, since D9-A has the pill,
  the section and the menu's sign say it.
  The item gets a disk of its own with `data-forms="cube"`,
  and the hamburger joins it as it joins the others.
  A room's form on the Rooms page has no item in the hamburger, Rooms being a
  header button, and gets no mark there.
- **D25.**
  An integration user's Acts as keeps its draft and gets no marks:
  Link also takes a proposal the select already shows,
  so it cannot be off while nothing is changed; it is a command.
- **D26.**
  The new item's forms, a user's, a role's and a provider's, are commands:
  no marks and no question on leaving, as D21 has the Copy tab.
- **D27.**
  A notification rule has no Save and gets no marks, as D6-A has it,
  so the Notifications card has no pill.
  The block's brief had named it among the forms.
  The other way: a rule as a form with marks,
  which would need a Save the card does not have.
- **D28.**
  A new password typed in My profile is a changed form:
  the marks, and the question on leaving,
  as System settings' user form has them.
  The current password alone is not,
  since a password manager may fill it in.
  The forms' store holds only that it changed and a way to empty it,
  never the text.
  The other way: any field of the password's form,
  the current password's too, counting as a change.

What is not marked, across the plan:

- A room's form on the Rooms page has no item in the hamburger,
  Rooms being a header button,
  so it is marked in the tile and the Cube's entry alone, as D24 leaves it.
- Settings saved at once, wherever they are,
  have no Save and get nothing (D6-A).
- Commands, the forms that add a user, a role or a provider,
  an integration user's Acts as, and the link's confirmation,
  get no marks (D25, D26).

For Block 13 (as handed on, and done there):
a `span.section-pill.part-slot` in each card's head with its `data-forms` and
`data-title`; `#menu-me` with a `span.menu-item-mark.part-slot`;
what is shown or typed once, a new password, one's current one,
a key just made, is a part's own state, never a draft (UiParts' NOTE).

What verified it:

- The tests of the marks are in `test_admin_updates.py`:
  the pill, the hamburger and System settings' disk, failed and joined with
  the log's warning; Cube settings' disk on the hamburger (D24);
  a pill's item unfolding its card.
  The counts are in NOTE UiParts v1.0: how Block 10 went.
- In `test_personal_updates.py`: My profile's pill,
  the hamburger and Personal settings' disk, the pill's item unfolding the card;
  a new password marking its form and Reset emptying it,
  a current one alone marking nothing;
  the scheme editor's colour left unsaved marking the pill,
  the hamburger and Personal settings,
  the pill's item bringing the editor back from a folded card,
  Reset clearing them; Save as and Enter saving only a change.
  The counts are in NOTE UiParts v1.0: how Block 13 went.

With this, every section of the plan's Block 5 is built:
System settings and Cube settings with UiParts' Block 10 (D24 to D26),
Personal settings with Block 13.
Every settings form with a Save on the page has marks.
All five blocks are built;
the block's last part reaches main with UiParts' Block 13.
Its retirement is the owner's word, and was not claimed.

## Proposed commit messages

- The plan: `chore(aps): +UnsavedMarks v1.0, +ANALYSIS UnsavedMarks`
- Block 1:
  `feat(ui/shared): A settings form keeps its changes and marks them unsaved`,
  `feat(ui/cubes): Cube settings keep what is typed and say that it is unsaved`
- Block 2:
  `feat(ui/rooms): The virtual thermostat's settings keep what is typed and say that it is unsaved`
- Block 3: `feat(ui): Leaving the page with unsaved settings asks first`
- Block 4:
  `feat(ui/rooms): A room's configuration keeps its edit and marks it unsaved`
- Block 5:
  `feat(ui): A section and the menu say where settings are unsaved`

## Change History

- v1.0 (2026-11-16): first revision, by `PLAN++`,
  from the owner's proposal at D184 of AP UiParts' Block 7,
  with UiParts.D186-A, D187-A, D188 and D189-A as the owner chose,
  the owner's three points on the findings,
  D1-A to D7-A as recommended, and D8 and D9 open.
- v1.1 (2026-11-28): every NOTE folded in at the owner's word before the
  retirement: NOTE UnsavedMarks v1.0: decisions on leaving;
  NOTE UnsavedMarks v1.0: how Block 1 went; NOTE UnsavedMarks v1.0:
  how Block 2 went; NOTE UnsavedMarks v1.0: how Block 3 went;
  NOTE UnsavedMarks v1.0: how block 4 went; NOTE UnsavedMarks v1.0:
  how block 5 began; NOTE UnsavedMarks v1.0: how block 5 ended.
