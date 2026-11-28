# ANALYSIS LeftOpen: what the plans retired on 2026-11-28 left open

The owner, 2026-11-28, retiring AP UiParts, AP UnsavedMarks, AP LogCursor,
AP FirstOwner and AP LinkedRemoval:
"note the open items into a new ANALYSIS if there's anything left from the plans
to be retired."
Their plans, NOTEs and analyses go with the retirement;
this file keeps what of them is still open on `main`,
read at "merge: maint/0.17 into main, with SteadyTests v1.3".
No plan rests on it yet:
a plan that takes an item restates it in its own words,
so that nothing here has to be cited.
LinkedRemoval's D3-A (a push subscription made through an integration) and D5-A
(the `410` at a key's collection after an attach) are AP IntegrationLeftovers',
being written now, and are left out here.

`ui/` stands for `internal/server/ui/`.
Each item says what it is, where it came from, what is true on `main`,
and where it could go, with whose it is.

## The web UI

- **The certificate's line says "expired" where an ACME certificate is not issued yet.**
  From AP UiParts, NOTE "how block 6 went" ("likely, not verified").
  Confirmed by reading:
  before the first certificate the ACME and DNS-01 sources give a status
  without an end (`internal/certs/acme.go:90`, `internal/certs/dns01.go:105`),
  `/healthz` sends it as it is (`internal/server/server.go:1473`),
  and `NotAfter` has no `omitzero` (`internal/certs/certs.go:67`),
  so the page gets `0001-01-01T00:00:00Z`;
  `Date.parse` reads that as a time long past,
  `tlsTexts` takes the expired branch (`ui/src/header/Tls.tsx:28-34`),
  and `header.certMissing` ("no certificate yet") never shows;
  System info's `certText` writes that year as the end (`ui/header.js:128-133`).
  Home: roadmap item 12,
  a small fix with its test (the zero time left out by the server,
  or read as none by the page); nobody's yet.
- **The OpenAPI file's `Budget` lacks `max_memory_slots`.**
  From AP UiParts, NOTE "how block 5 went" ("Defects found outside the block").
  The server sends it where known (`internal/cubelan/budget.go:25-27`);
  the schema names `duty_cycle_pct`, `free_memory_slots` and `updated_at` alone
  (`docs/api-v1-openapi.yaml:6617-6624`), so `ui/src/api.d.ts` lacks it too.
  Home: roadmap item 12; nobody's yet.
- **Shared pieces still made in two or three places,** kept as "Known gaps" in
  `docs/ui.md:3786-3812`, "for the blocks that meet them":
  - a device's type and identifiers,
    in a device row and in a joined device's head (AP UiParts,
    NOTEs "how block 7 went" and "how block 9 went");
  - a Cube's rooms read three ways: the pairing's `cubeRooms`,
    the log's `logState.cubeRooms` and `fetchRooms` of `ui/app.js`
    (NOTEs "how block 9 went" and "how block 15 went");
  - the stepped setpoint's end, `apiUntil` of `ui/rooms.js`, beside `time.ts`
    (NOTE "how block 7 went", the `DateTime`'s conversion);
  - a room write's outcome in words,
    built in three places (NOTE "how block 7 went");
  - a failed save's error,
    which `actionRunner`'s `run` does not hand to its form's item in the forms'
    list (AP UnsavedMarks, NOTE "how Block 1 went");
  - the page's modal dialog,
    whose shell is still `FormsDialog`'s (AP UnsavedMarks,
    NOTE "how Block 3 went").

  Home: the block that first needs each, as `docs/ui.md` says; nobody's yet.
- **A value the server refused outlines no field.**
  From AP UnsavedMarks, D5-A ("would be a plan of its own"),
  and its analysis of findings ("A refused value on its field").
  Since AP ErrorCodes a refusal carries a `code` and its `params`,
  but one code of about 200 names its field (`config_valve_pct_invalid`,
  `internal/server/errcodes_rooms.go:39`);
  the page outlines a field only for its own checks (`Limit`,
  `ui/src/shared/field.tsx:119-124`).
  Home: a plan of its own, on ErrorCodes' `params`; the owner's word.
- **The virtual thermostat's address field** sits indented under its label,
  its box a few pixels past the row's right edge.
  From AP UiParts, NOTE "how block 7 went" ("Not fixed").
  No commit since names it;
  the field is now a `TextField` with `wide={false}`
  (`ui/src/rooms/Devices.tsx:274-277`),
  its style the one rule at `ui/style.css:982`;
  not looked at in a browser for this analysis.
  Home: a look at 1100 and 390 px, then roadmap item 12 where it is still so;
  nobody's yet.
- **A certificate reading from before a sign-out can clear the next user's flag.**
  From AP UiParts, NOTE "how block 12 went" ("Seen and left").
  `certRead` sets and clears `cert.reading` without the session's number
  (`ui/src/sysinfo/store.ts:115-121`): at most one overlapping request.
  Home: the next change of System info's store; nobody's yet.
- **Small leftovers in the code,** each the next change of its file's:
  - two parts look up the skeleton's message lines by id, left and named as D223
    (`ui/src/cubes/send.ts:21`, `ui/src/rooms/Unlisted.tsx:34`;
    AP UiParts, NOTEs "how block 14 began" and "how block 15 went");
  - `base()` of `ui/app.js:258-260` writes a Cube's API path itself,
    where `cubePath` (`ui/src/shared/path.ts:13-14`) was made for it
    (NOTE "how block 9 went");
  - `serverSkew` is declared in `ui/src/plain/app.d.ts:105`
    and defined in `ui/header.js:58` (NOTE "how block 12 went");
  - the previews' ids `icon-window-preview` and `icon-radio-preview` have no user
    (`ui/src/prefs/Appearance.tsx:79`, `:83`; NOTE "how block 13 went");
  - the leaving dialog's header still gives the plain chrome as its reason for a
    region of its own (`ui/src/leaving/index.tsx:15-17`),
    where `docs/ui.md:4256-4259` says it is no part of the chrome (AP
    UnsavedMarks, NOTE "how Block 3 went", difference 3).

## Sign-in and the first owner

- **A sign-in through a provider after a `401` leaves the page while drafts are kept:**
  the browser's prompt asks there too,
  and staying shows the leaving dialog above the sign-in,
  whose forms cannot be shown while signed out.
  From AP UnsavedMarks, NOTE "how Block 3 went" ("Not fixed").
  Still so, kept as a known gap in `docs/ui.md:3809-3812`.
  Home: a change of the leaving dialog or of the provider's sign-in;
  nobody's yet.

Of the first owner nothing is open: see the last section.

## The log

- **Older does not wait for a read on under way.**
  From AP UiParts, NOTE "how block 11 went" ("Seen and left").
  `loadOlder` holds back only while a load runs (`ui/src/log/store.ts:359`),
  not while `readOn` runs (`logState.polling`, `:461`),
  the poll under All Cubes or a Cube's read on at a `resync`:
  Older's put-back of the scroll can then be off by the lines the read adds.
  Home: the next change of the log's part; nobody's yet.
- **A level the store does not know is stored as info.**
  From AP LogCursor, NOTE "how the run went" ("Found, not changed", 2).
  `ParseLevel` answers `0, false` for a name it does not know
  (`internal/store/events.go:86-98`), and `0` is `LevelInfo`;
  four callers drop the `false` (`internal/server/log.go:62`, `:450`,
  `internal/server/eventline.go:176`, `internal/server/logalerts.go:242`),
  where the API's `level=` checks it (`log.go:166`).
  The server writes its own levels, so only a misspelt one in the code meets it.
  Home: roadmap item 12; nobody's yet.
- **A box that starts at 1970 gives its rings small ids.**
  From AP LogCursor, NOTE "how the run went" ("Found, not changed", 5).
  The rings' ids start at the server's start in microseconds
  (`internal/server/server.go:882`),
  and `packaging/systemd/massimo.service:9` orders the unit after
  `network-online.target` alone, not `time-sync.target`:
  a Pi without a clock chip that starts before its clock is set
  can give ring ids that equal the store's in the log of every Cube.
  Home: packaging, the owner's word on the unit's order or on another seed;
  nobody's yet.

## Integrations

- **A store that cannot be read ends a stream or refuses a ticket without a line.**
  From AP LinkedRemoval, NOTE "how block 2 went" ("Seen and left":
  "A line for both, at Error, is for a later change of `stillAdmitted`").
  `stillAdmitted` takes a store error as "not let in" and logs nothing
  (`internal/server/auth.go:953-960`),
  at each keep-alive and at a ticket's redemption (`:1085`).
  Home: AP IntegrationLeftovers, should its writer take it,
  else roadmap item 12.
- **The link route's `404` for a target removed between its lookup and its write**
  has a store test (`TestLinkToARemovedUser`) and no route test:
  only a race reaches it.
  From AP LinkedRemoval, NOTE "how block 1 went" ("Seen and left").
  `putIntegrationUser` (`internal/server/integrations_api.go:442-446`) is
  unchanged since.
  Home: the next change of `putIntegrationUser`; nobody's yet.

## Tests

- **Four UI tests failed once under load, and no plan names them;**
  each passed alone and in the next whole run:
  - `test_the_choice_in_my_settings` (`tools/ui-test/test_icon_choice.py:134`),
    1100-en,
    a click on the page menu that timed out beside a cross-compile (AP UiParts,
    NOTE "how block 5 went"); the test changed since for another cause,
    "test(ui-test): A test sets whether the server holds the user's settings";
  - `test_the_session_end_forgets_system_info` (`test_maint_updates.py:1177`),
    `test_leaving_with_a_changed_form_asks` (`test_unsaved.py:1146`)
    and `test_users_on_an_open_server_list_an_integrations_users`
    (`test_ways.py:350`),
    in one whole run at a load of about 60 that the timeout cut (AP
    LinkedRemoval, NOTE "how block 1 went");
    the first waits with `taken` since "test(ui-test):
    A test waits until the page has taken an answer,
    not until Playwright has it".

  Home: AP SteadyTests' nightly soak (its Block 8) shows one that comes back,
  and AP SteadyTests takes it then.
- **No test shows that a typed password or secret is never a draft.**
  From AP UiParts, NOTE "how block 10 went" (difference 10).
  The rule is a comment (`ui/src/shared/field.tsx:218-224`);
  the sign-out tests check only that a password typed is gone after the sign-out
  (`tools/ui-test/test_admin_updates.py:193-203`),
  and nothing reads the forms' drafts while a form is drawn.
  Home: a test beside `tools/ui-test/test_unsaved.py`; nobody's yet.
- **Paths without a test of their own:**
  - the update channel's read remembered while its own change runs
    (`channelMissed`, `ui/src/software/store.ts:106-113`; AP UiParts,
    NOTE "how block 12 went"):
    `test_the_channels_own_change_event_reads_nothing_behind_its_back`
    (`test_maint_updates.py:438`) checks the read held back, not the read after;
  - the same user signing in after an expired session sends a waiting
    notification rule once (`ui/src/notify/send.ts:12`, `:224`;
    NOTE "how block 13 went"):
    `test_a_rule_changed_before_another_users_sign_in_is_dropped`
    (`test_personal_updates.py:568`) covers another user's alone;
  - the log's who choice where nobody signed out before (the first owner made on
    an open server, a key given to a dialog no start waited for;
    NOTE "how block 11 went"): out of the suite's reach then,
    which has an open server's tests now (`test_first_owner.py`,
    `test_open_banner.py`);
  - every sign's `<symbol>` in the page (AP UnsavedMarks' analysis of findings,
    "The icon": "No Go test checks that a symbol exists"):
    `internal/server/ui_test.go:305` checks the brand sprite's two alone;
  - the log routes' documented query parameters against `parseLogQuery`'s keys,
    which AP LogCursor's analysis named as optional:
    `internal/server/openapi_test.go` compares routes and capabilities alone
    (`:61`, `:248`).

  Home: the next change of each part; nobody's yet.

## The owner's checks by hand

- **The browser's prompt when a page with a form not saved is left,** as a
  person sees it in Chrome, Firefox and Safari, and the dialog after staying:
  a headless browser cannot show the prompt,
  and the tests answer its event alone.
  From AP UnsavedMarks, NOTE "how Block 3 went".
  Home: roadmap item 1, step 5 (the UI on the boxes); the owner's.

## Weighed and found settled

AP UiParts:

- the workflows, the Homebrew build and Dependabot's two new entries (Block 2):
  CI's runs since, and Dependabot's update runs of `/tools/uibundle` and
  `/tools/ui-check`, each a success since 2026-11-15;
  the formula on the owner's Mac is roadmap item 1, step 7;
- the guard's cost in a CI job (Block 3): shown by every run since;
  nothing waits on it;
- the 63 answers without a named type (Block 4): the rule of
  `tools/apitypes/README.md` ("The routes' inline schemas … get no names");
- the Cubes list after a sign-out (Block 5):
  `clearCubeData` (`ui/app.js:1032-1042`, called at `ui/login.js:359`);
- the header's coming change (Block 6): AP GlobalMenu, Block 12 (#351),
  and `Problems`' `lead`, `always` and an entry's `action`
  (`ui/src/shared/problems.tsx:41`, `:204`);
- Repair… built again at a rename (Block 7):
  one button whose label follows the name,
  in a row keyed by the radio address (`ui/src/shared/repair.tsx:276-285`,
  `ui/src/rooms/Devices.tsx:358`, `:380`);
- a `Select` beside another control, a `ResultLine` with something after it,
  choosing rooms (Block 7): `Select`'s `row={false}` (`docs/ui.md:3669`),
  and "fix(ui):
  A tile's configuration is no longer built again around the user";
- `TestLogOfEveryCubeWithoutStore`
  (Block 8): "test(server): Four tests wait for what they check,
  not for a fixed time" (AP LooseEnds, Block 5);
- `Limit` for `markRange`, `Question` for `confirmInPlace` (Block 9):
  `markRange` is gone, users and roles are parts,
  and `ui/providers.js` calls no `confirmInPlace`;
- the scroll tests open to the pending notice (Block 10): the UI runs' fake Cube
  has every slot free (`-free-slots 50`, AP ServerTraffic, D1-A,
  `docs/ui-testing.md:494-501`), so the notice that changed the page's height
  no longer comes, and `test_slow_scroll_goes_down` reads the content's movement
  ("test(ui-test): The slow scroll test reads the content's movement");
- `channelMissed` and `owns.*.missed` at a sign-out (Block 12): reset
  (`ui/src/software/store.ts:533`, `ui/src/maintenance/store.ts:658`);
- D202, the plain `serverEvent` (Block 12): `MassimoParts.serverEvent`,
  `update.js` gone;
- `logout` without a time limit (Block 13):
  every request ends at `waitOf`'s limit (`ui/app.js:262-331`, AP MobileApp,
  F32, D82-A);
- `FileButton`'s one caller (Block 13): five callers now;
- the two held-answer tests (Block 13): they wait with `taken` ("test(ui-test):
  A test waits until the page has taken an answer,
  not until Playwright has it");
- the Integrations card's general text and its reads (Blocks 10, 13 and 15):
  "fix(ui): Integrations shows its newest reads and waits for the LAN's answer";
- the phone's checks of the hidden password form and F31 (Block 14):
  AP MobileApp, Block 15's phone check, passed;
- the first owner's form among the rooms, F30 (Block 14): AP FirstOwner;
- the keep switch of the first owner's form (Block 14):
  drawn off and not acted on while the app offers none
  (`ui/src/signin/Owner.tsx:221`, `:261`);
- `tiles.js`' fallback for a room's name (Block 11): `roomName`, one copy
  (`ui/src/model/device.ts:128-130`);
- a rooms load answered for the Cube before (Block 15):
  dropped (`ui/app.js:954`);
- the certificate's line and the leaving dialog outside the guard (Block 15):
  no region by design (`tools/ui-test/test_parts_guard.py:33-36`);
- the analysis of the redraws: its two defects of Cube settings are tested
  (`tools/ui-test/test_cube_updates.py:66`, `:105`),
  its check that build and update agree was decided away (D124-A),
  and D122-D, Preact, made the rest of its proposals moot;
- the analysis of the room tile: D130, the guard types, is the guard's check 3
  (`test_parts_guard.py:21-22`).

AP UnsavedMarks:

- a write sent again under another user's sign-in (Block 3): "SignInResend:
  a write that met an expired session is not sent again after a sign-in (#353)";
- the leaving dialog with the chrome (Block 3):
  a region of its own, no part of the chrome (`docs/ui.md:4256-4259`);
- the chrome's region and the log's mark (Block 5):
  the chrome is parts (AP UiParts, Block 14),
  and the log's mark comes from `ui/src/log/alerts.ts`;
- the page when the server is gone (D7-A): roadmap item 5;
- the plain forms (What stays as it is): every region a part since AP UiParts,
  Block 15;
- the test of a form taken away after a Reset or a save (Block 1):
  it takes the form away in the task of the click (`test_unsaved.py:241-268`),
  where it bites; no planted fault is on record;
- its analysis of findings: built by its five blocks, its rest above.

AP FirstOwner:

- integration users counting as users (D17-A):
  their users do not count (AP LooseEnds, D1; `docs/ui.md:302-303`);
- the phone as its own server (D18-A): AP MobileApp, Block 7, item 2;
- the typed password in the unseen fields (D43-A): "feat(ui):
  The sign-in card empties its secrets after a success" (AP LooseEnds, Block 2);
- `test_a_late_question_of_older_reaches_nothing_of_the_next`:
  "test(ui-test): The late Older test counts the first user's lines alone";
- `TestLogAfterReadsABurstOnce/store`:
  "test(server): Four tests wait for what they check, not for a fixed time".

AP LogCursor:

- a Cube's own view at a `resync` (Found, not changed, 1): AP UiParts, D208,
  "fix(ui): A Cube's log reads on when the stream starts over";
- `TestNewerWriteReplaces`' sleep (Found, not changed, 3): "test(server):
  The newer write's test reads on to the re-send's report" (AP LogEdges,
  Block 3);
- ids given out again after a prune (Found, not changed, 4): AP LogEdges, D5-A,
  the prune keeps the newest row (`docs/store.md:748-759`);
  a restored store's reuse is `docs/store.md` section 11's;
- `test_a_jump_down_stays_where_it_went[1100-en]`
  (Block 1's CI): "test(ui-test):
  The jump test reads the page's end at each jump";
  its cause was the pending notice, not the week programme.

Weighed and left out, as no item:

- decisions taken and not asked back: AP UiParts D223 (its sites are above),
  D124-A; AP UnsavedMarks D24 (a room's form without an item in ☰)
  and "the changed meanwhile notice stays";
  AP FirstOwner D19 to D45, D33-A (the address table's rows by reading) and
  D35-B (what goes on behind a card);
  AP LogCursor D4-A, D7-A and D10-A, the last since reversed;
  AP LinkedRemoval's choices and a remade user's role (AccessEnds.D54-A);
- documented and accepted:
  the window of an older version's process (`docs/store.md:1624-1628`);
  the address check's odd spellings, the same origin each (`docs/ui.md`,
  "as the browser reads it"); `state.device`'s two writers (`docs/ui.md:3328`);
- harmless, as their NOTEs say, not checked again:
  a Yes in the same turn as another browser's `update`,
  which the server refuses; a change read once more through its own event;
  a scheme deleted elsewhere while edited;
  Close right after a refused hex value;
  a failed notification read keeping the rules off until one succeeds;
  `spellcheck` on a password; a cancelled user's late answer and its round trip;
  no virtualising of 5000 lines; ids only tests read;
  older comments naming earlier blocks; `docs/store.md`,
  a design record of its time, naming three scripts that are gone;
  the pending installation's text, which does not name streams;
  `Namer.Current`'s filter; the keep-alive's lag of up to 30 s;
  Safari before 17.4, whose check every browser now has;
- "not run here, left to CI": CI has run every one since;
- the retirements themselves.
