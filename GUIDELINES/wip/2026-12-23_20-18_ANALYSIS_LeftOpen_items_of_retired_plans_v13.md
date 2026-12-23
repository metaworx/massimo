# ANALYSIS LeftOpen v13: what retired plans left open, and what open plans carried here

This revision, of 2026-12-23, takes what AP UiCleanup leaves open as it retires,
at the owner's word of that day
("EXEC retire UiCleanup and carry the tests over to a LeftOpen document"):
what the plan records as tried by nobody
(D132-A, the "Not tried" lines of its Blocks 14 and 15,
and Block 10's long press),
two more checks its text leaves open
(D120-A's look on a real phone, and Block 9's note on `aria-description`),
two loose ends,
and three more points its text names:
the undecided tidying of the card heads and help buttons,
a tooltip that cannot be hovered,
and three tests that failed once.
The owner said that day that most of it has already been run in browsers
and on phones, without naming which, so every check is carried.
Not carried: the four instrumented Android tests,
which passed in CI's three Android emulator jobs on #863;
an emulator covers no check on a real phone.
It adds ten items under "The owner's checks by hand",
two under "Tests" and five under "The web UI",
and the plan's decisions that code, tests and documents cite by their bare number
to the item "Decisions and test labels cited without their plan".
The two loose ends, the tooltip and the help's defect were checked on `main`
by reading;
the rest is taken from the plan's text
and, for the card heads, from the evaluation named there.
Every item of the twelfth revision is carried as it stood, not checked again.
It replaces the twelfth revision, which stays until the owner removes it.
The twelfth revision, of 2026-12-21, took the points AP ClockWakeup carried as it
retired, at the owner's word of 2026-12-21 (`EXEC as recommended`,
D20-A to D24-A of its retirement gate):
the plan's gate had five open points, carried as four items,
the last holding two, checked on `main` by reading.
The first: Block 5's estimate of a device's clock, never checked on real data,
since no device of the Cubes it was read from was in auto mode.
The second: the button "Wake up" on hardware for a wall thermostat,
a window contact and an eco button.
The third: whether the radiator thermostats of a room with a wall thermostat
switch the programme's points by their own clocks or follow it.
The fourth and fifth, one item: what a silent device costs "Set the clocks"
while the Cube still holds its state, and the room test's second reading,
+0, which nothing explains.
The plan's decisions that code and documents cite by their bare number
were added to the item "Decisions and test labels cited without their plan".
Every item of the eleventh revision was carried as it stood, not checked again.
It replaced the eleventh revision, which stays until the owner removes it.
The eleventh revision, of 2026-12-20, took the two points AP UnscaledWaits carried
as it retired, at the owner's word of 2026-12-19 (D5-A and D7-A of its gate):
the plan's gate had five open decisions,
two are carried here, checked on `main` by reading,
read at "merge(UiCleanup/Block-11): The message pile opens to show every message,
with a swipe and Clear all (#813)", and three are dropped.
The first carried: five sites of the tests that stay written by hand
although the plan's analyses name a change for each.
The second carried: one parser for the two guards of the comment
`Built by hand, not through <helper>: <reason>`.
The first dropped: two waits inside the scripts that
`tools/app-emulator/scripts_test.go` writes,
a limit the guard documents (`docs/testing.md`, "Still written by hand").
The second: the sites the guard finds on the two lines below `main` and not on it,
six on `maint/0.18` and sixteen lines in nine files on `maint/0.17`
(counted before the merges of #800 and #819 into that line, and not since);
a merge upward keeps `main`'s text where `main` changed the line,
and `TestUnscaledWaits` fails at the merge that brings a hand wait
without its comment.
The third: two nits of the review of the merge of `maint/0.17` into `maint/0.18`
(#821), a comment in `tools/app-emulator/scripts_test.go`
and a missing row of the helper table of `docs/testing.md`,
both in the code of other pull requests.
Every item of the tenth revision was carried as it stood, not checked again.
It replaced the tenth revision, which stays until the owner removes it.
The tenth revision, of 2026-12-19, took the one point AP RequestHelpers left open
as it retired, at the owner's word of that day:
the plan's gate had three open points,
and the first was carried, checked on `maint/0.18` and on `main` by reading.
The second and the third were dropped.
The second: the failure text of `callAPI`'s read of an `/events` body
names the path and not the whole URL, a nit.
The third: the sites of a test's own client, which no form of the guard reads,
a limit the guard documents (`tools/helpers/doc.go`, `docs/testing.md`).
Every item of the ninth revision was carried as it stood, not checked again.
It replaced the ninth revision, which stays until the owner removes it.
The ninth revision, of 2026-12-10,
took what AP SteadyTests still held as it retired,
at the owner's word
(D118-B, "Fix the three", on what was left before the retirement):
the eight tests it watched, all still in the suite,
which got a home there, and eight more points,
taken from the plan's text and not checked again.
Where an item of the eighth revision spoke of a block of that plan
as not yet on `main`, it said then that it was there;
nothing else of the eighth revision was checked again.
It replaces the eighth revision, which stays until the owner removes it.
The eighth revision, of 2026-12-10, added the point AP SteadyTests carried
at the owner's word (D86-A on its v2.1 gate)
and two changes for CI's speed it weighed and did not make,
checked on `main` that day by reading;
every item of the seventh revision is carried as it stood, not checked again.
It replaces the seventh revision, which stays until the owner removes it.
The seventh revision, of 2026-12-08, added three proposals of AP RadioHealth's run
that the plan never took in, carried here at the owner's word
("Yes, LeftOpen v7", in the session that ran the plan),
checked on `main` that day,
read at "merge: maint/0.17 into main, with SteadyTests v1.14";
every item of the sixth revision is carried as it stood, not checked again.
It replaces the sixth revision, which stays until the owner removes it.
The sixth revision, of 2026-12-07, added the one point AP SteadyTests carried
here at the owner's word (D60-A on its v1.11 completion gate),
checked on `main` that day,
read at "chore(aps): +NOTE ErrorCauses v1.0, how the run went".
The fifth revision, of 2026-12-06, added the six points AP SteadyTests carried
here at the owner's word (D52-A on its v1.9 completion gate),
checked on `main` that day.
The fourth revision, of 2026-12-05, added the one point AP ChangeRaces carried
here at the owner's word (D16-A, after its Block 6),
checked on `main` that day.
The third revision, of 2026-12-04, added the two points AP SteadyTests carried
here at the owner's word (D42-A on its v1.7 completion gate),
checked on `main` that day.

Two retirements left open items behind.
On 2026-11-28 the owner retired AP UiParts, AP UnsavedMarks, AP LogCursor,
AP FirstOwner and AP LinkedRemoval:
"note the open items into a new ANALYSIS if there's anything left from the plans
to be retired."
On 2026-11-29 the owner asked to "evaluate the other open plans and check if
they're still in active development or stale. if the latter,
compact and retire them the same way as before,
extending the ANALYSIS with the open points"; eleven were stale and retire:
AP Packaging, AP HookDeps, AP SiteOnly, AP RoomApi, AP IntegrationUsers,
AP StoreRaise, AP SignInResend, AP LegacyLogs, AP RadioHealth,
AP DeviceUnPairingFix and AP RoomConfirm, with AP RefreshBatteries' two files,
retired on `main` on 2026-11-26 and left on `maint/0.17`.
Their plans, NOTEs and analyses go with the retirement;
the second revision, of 2026-11-29,
kept what of all of them was still open on `main`,
read at "chore(aps): +NOTE IntegrationLeftovers v1.0, gate decisions".
It replaced the first revision, of 2026-11-28;
every item of that one is here, checked on `main` on 2026-11-29.
No plan rests on it yet:
a plan that takes an item restates it in its own words,
so that nothing here has to be cited.
LinkedRemoval's D3-A and D5-A are AP IntegrationLeftovers' and are not repeated here.

`ui/` stands for `internal/server/ui/`.
Each item says what it is, where it came from, what is true on `main`,
and where it could go, with whose it is.

## The web UI

- **The certificate's line says "expired" where an ACME certificate is not issued yet.**
  From AP UiParts, NOTE "how block 6 went" ("likely, not verified").
  Confirmed by reading:
  before the first certificate the ACME and DNS-01 sources give a status
  without an end (`internal/certs/acme.go:90`, `internal/certs/dns01.go:105`),
  `/healthz` sends it as it is (`internal/server/server.go:1479`),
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
  (`docs/api-v1-openapi.yaml:6641-6648`), so `ui/src/api.d.ts` lacks it too.
  Home: roadmap item 12; nobody's yet.
- **Shared pieces still made in two or three places,** kept as "Known gaps" in
  `docs/ui.md:3886-3912`, "for the blocks that meet them":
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
  but two codes of about 200 name their field (`config_valve_pct_invalid`,
  `internal/server/errcodes_rooms.go:39`; `temp_invalid`,
  `internal/server/errcodes_passed.go:44`);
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
- **A restore plan's notes are English only.**
  From AP ChangeRaces, NOTE "how block 6 went" (the note on the time server).
  Read on `main` on 2026-12-05:
  where the Cube's NTP servers could not be read, a restore's plan says
  "the cube's NTP servers were not read (…); they are not compared",
  with the error's English text (`internal/server/restore_api.go:306`);
  the plan's other notes are written the same way
  (`internal/backup/plan.go:80-514`), its `Notes` a list of strings without codes
  (`internal/backup/plan.go:31`),
  which the page shows as they come (`ui/src/backups/Backups.tsx:133`).
  AP ErrorCauses names no field of them.
  Home: codes for the plan's notes, said in the page's language,
  a piece of work of its own; nobody's yet.
- **A change in My settings made before the server's preferences come is
  overwritten by their answer.**
  From AP SteadyTests v1.9, NOTE "how the run went"
  ("Found, for the completion gate", 7), carried by D52-A.
  Read on `main` on 2026-12-06, not tried in a browser:
  the page's start applies the browser's stored copy (`loadSettings`,
  `ui/app.js:195-201`, called at `:1322`),
  and `loadPreferences` reads the server's afterwards (`ui/login.js:846-873`,
  called at `:288` at a start and at `:645` after a sign-in);
  no control of My settings is held meanwhile
  (`ui/src/prefs/Settings.tsx` and `Appearance.tsx` give none `disabled`).
  Where the server holds the user's settings,
  the answer writes each over the browser's and applies it (`:862-872`),
  and its colour schemes likewise (`:856-858`).
  A change made before that sets the browser's copy and schedules a push a
  second later (`setSetting`, `ui/app.js:222-233`; `PREFS_DELAY`,
  `ui/login.js:730`);
  a push still waiting when the answer comes sends what the answer wrote
  (`:814`), so that the change is lost,
  and one already sent may leave the page showing the older value.
  A setting kept on this device alone is not overwritten (`readSetting`,
  `ui/app.js:186-193`).
  By the same reading, a push held across a sign-in of the same user is
  scheduled again (`resumePushes`,
  `ui/login.js:310-313`) before the preferences are read,
  and meets the same where that read answers within the second.
  AP SteadyTests' Block 50 (#557, merged since) leaves it so.
  The notification rules have both guards:
  disabled until their first read (`ui/src/notify/Notify.tsx:66`),
  and a change waiting kept through a read (`ui/src/notify/send.ts:91`).
  Home: what such a change should do is a choice of its own,
  such as the controls held until the answer, or the change kept over it;
  the owner's; nobody's yet.
- **Where a switch's setting is not read, the page does not say so.**
  From the same NOTE, 8, carried by D52-A with the item above.
  The NOTE speaks of the page as Block 50 leaves it,
  a control disabled until its value is read,
  and, where the read fails, until the page is shown again;
  Block 50 (#557) is on `main` since.
  Read before it was, on 2026-12-06:
  three switches were enabled while unread and stayed so
  where the read fails: **Password sign-in**, drawn off,
  **Show password button**, drawn on (`ui/src/admin/Users.tsx:321-329`),
  and **Integrations may ask to be registered**,
  drawn off (`ui/src/integrations/Integrations.tsx:410`, `:424`).
  The announcement and the Cube intervals, these with no choice,
  are enabled while unread too (`ui/src/maintenance/Maintenance.tsx:53-65`,
  `:93`; `ui/src/shared/steps.tsx:96-102`),
  which the same NOTE's finding 11 leaves to #557's upward merge.
  The three switches are read after their cards' lists
  (`ui/src/integrations/index.tsx:32-34`, `ui/src/admin/index.tsx:56-61`),
  so that a failing list read skips their read.
  The card's message line then gives the list read's error
  (`integrations/index.tsx:34`, `admin/index.tsx:61`), nothing of the switches;
  a failing read of the settings themselves says nothing at all
  (`ui/src/integrations/store.ts:231-242`, `ui/src/admin/sendUsers.ts:193-208`).
  Home: since Block 50 disables them, that is safe,
  and a message where a read fails is a choice about the page;
  the owner's; nobody's yet.
- **Small leftovers in the code,** each the next change of its file's:
  - two parts look up the skeleton's message lines by id, left and named as D223
    (`ui/src/cubes/send.ts:21`, `ui/src/rooms/Unlisted.tsx:34`;
    AP UiParts, NOTEs "how block 14 began" and "how block 15 went");
  - `base()` of `ui/app.js:258-260` writes a Cube's API path itself,
    where `cubePath` (`ui/src/shared/path.ts:14`) was made for it
    (NOTE "how block 9 went");
  - `serverSkew` is declared in `ui/src/plain/app.d.ts:105`
    and defined in `ui/header.js:58` (NOTE "how block 12 went");
  - the previews' ids `icon-window-preview` and `icon-radio-preview` have no user
    (`ui/src/prefs/Appearance.tsx:79`, `:83`; NOTE "how block 13 went");
  - the leaving dialog's header still gives the plain chrome as its reason for a
    region of its own (`ui/src/leaving/index.tsx:15-17`),
    where `docs/ui.md:4356-4359` says it is no part of the chrome (AP
    UnsavedMarks, NOTE "how Block 3 went", difference 3).
- **A failed hiding of the failed sign-ins' notice is not taken back by a later
  one that works.**
  From AP UiCleanup v1.4, Block 15 (D127-A), which took a failed save's line back
  for the settings and the log's marks and left this one.
  Read on `main` on 2026-12-23: `hideAttempts` and `dismissReset`
  (`ui/src/signin/failed.ts:184`, `:251`) say `signins.hideFailed` on the message
  line with `showMessage` and drop what it returns,
  so that a later hiding that works leaves the line standing.
  Home: the next change of `failed.ts`, keeping what `showMessage` returns and
  calling it once a save works, as `pushPreferences` of `ui/login.js` does;
  nobody's yet.
- **`hideToast()` has no caller but the tests.**
  From AP UiCleanup v1.4, Block 14 (D133-A), which took out the four calls of the
  app's connect page and left the function;
  whether it goes was not decided.
  Read on `main` on 2026-12-23: it is defined in `ui/components.js:255`,
  named in a comment of `ui/src/plain/components.d.ts` and in `docs/ui.md`,
  and tested in `tools/ui-test/test_toasts.py`;
  no page script calls it.
  Home: the next change of the messages, to keep it or to delete it with its
  tests and its documents; nobody's yet.
- **The oldest WebView the app's pages can work in is recorded here only.**
  From AP UiCleanup v1.4 (D132-A):
  `Array.prototype.at`, the CSS `translate` property and `inert` are used with no
  fallback (Chromium 92, 104 and 102),
  and the shared code already needs `dialog:modal` (Chromium 105),
  so that the column of the messages did not raise the floor.
  Taken from the plan; the versions were not checked again.
  Home: roadmap item 19, a check of the browser at the page's load; nobody's yet.
- **Whether the card heads and the help buttons are tidied, in a plan of its
  own, is undecided.**
  From AP UiCleanup v1.4 ("Not in this plan").
  An evaluation of 2026-12-16 about UI components looked at it:
  the card heads are hand-written copies, wired by several script passes,
  and the help "?" has two makers;
  it recommended one help button, then a part for a card's frame,
  the small shared parts and a test that guards them,
  as a plan of its own after UiCleanup's Block 9.
  One defect it read from the two makers is there on `main` on 2026-12-23,
  by reading, not tried:
  a head of `ui/partials/cube-page.html` and one of `ui/partials/backup.html`
  share the help key `backup`,
  and `helpParts` of `ui/app.js` (`:1059-1077`) keeps "open" by that key
  and shows it on its own button alone,
  so that after the "?" of one is opened the first click on the other's does
  nothing.
  Home: the owner's word on a plan; nobody's yet.
- **A tooltip cannot be hovered.**
  From AP UiCleanup v1.4, Block 9, left as it is at its review:
  moving the mouse onto the tooltip takes it away,
  so that WCAG 1.4.13's "hoverable" is not met,
  while "dismissable" and "persistent" are.
  Read on `main` on 2026-12-23: `mouseMoved` of `ui/src/shared/tooltip.tsx` takes
  a hover's tip away as the mouse moves off its button, onto the tip too.
  Home: the next change of the tooltip; nobody's yet.

## Sign-in and the first owner

- **A sign-in through a provider after a `401` leaves the page while drafts are kept:**
  the browser's prompt asks there too,
  and staying shows the leaving dialog above the sign-in,
  whose forms cannot be shown while signed out.
  From AP UnsavedMarks, NOTE "how Block 3 went" ("Not fixed").
  Still so, kept as a known gap in `docs/ui.md:3909-3912`.
  Home: a change of the leaving dialog or of the provider's sign-in;
  nobody's yet.
- **The sign-in card would open again by itself, were it ever dismissable.**
  From AP SteadyTests v2, Block 3, tried on 2026-12-09 in a browser and on an emulator:
  no control a user has dismisses a plain sign-in card,
  but one closed by script sends the settings change it held,
  meets a `401` and opens again,
  the change taken back and said "not sent"
  (`resumePushes` in `ui/login.js`, `notSent` in `ui/app.js`).
  Not tried: Chrome's back gesture on an Android phone.
  Home: whoever makes the card dismissable;
  the gesture, a check on the owner's phone; nobody's yet.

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
  (`internal/server/server.go:888`),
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
  AP IntegrationLeftovers' Block 2 makes a delivery ask `stillAdmitted`,
  and does not take this.
  Home: AP IntegrationLeftovers, should it take it, else roadmap item 12;
  nobody's yet.
- **The link route's `404` for a target removed between its lookup and its write**
  has a store test (`TestLinkToARemovedUser`) and no route test:
  only a race reaches it.
  From AP LinkedRemoval, NOTE "how block 1 went" ("Seen and left").
  `putIntegrationUser` (`internal/server/integrations_api.go:448`) is unchanged
  since.
  Home: the next change of `putIntegrationUser`; nobody's yet.

## The radio and the Cube

- **Two findings of the original software's logs are missing from
  `docs/cube-protocol.md`.**
  From AP LegacyLogs' protocol findings (N2, and "the factory fallback",
  both in its proposed text).
  Byte 5's 0x04, seen only with the error flag (0x0c, 0x0e, 0x1e),
  is only in the comment at `internal/protocol/cube/devicelist.go:21`;
  that a Cube with DHCP on and no lease answers discovery from 192.168.0.222/16
  and refuses TCP from another subnet (2026-02-12) is stated in
  `docs/api-v1.md:2571-2573`, which cites `docs/cube-protocol.md` for it,
  where only the stored fallback is (`:985-986`).
  Home: a `docs(cube)` commit; nobody's yet.
- **The window contact's state bits are read differently from the original software.**
  From AP LegacyLogs' protocol findings, "Open, not decidable from the data".
  Massimo reads bit 0x02 of byte 6 (`internal/protocol/cube/devicelist.go:101`);
  the original software counts bits 0-1 at 1 or 2 as open,
  so the two differ at 1 and 3; `docs/cube-protocol.md` does not say so.
  Home: a line in the protocol notes' open questions,
  a contact's raw entries to settle it; nobody's yet.
- **`docs/api-v1.md` still gives 24 hours as the stale threshold of both
  thermostat types.**
  From AP LegacyLogs, Block 10 (D136-A).
  `docs/api-v1.md:3257-3258` says "for radiator and wall thermostats,
  `stale: true` once that is more than 24 hours ago",
  where the code (`internal/view/view.go:288-289`) and the same document
  (`:2870-2873`, `:3284-3286`) give 50 hours for radiator thermostats.
  Home: roadmap item 12; nobody's yet.
- **The automatic re-link of a room whose link error lasts is not built.**
  From AP RadioHealth, Block 13 (D157-B).
  Its condition is half met:
  the re-link ran on one of the owner's Cubes on 2026-11-16,
  every radiogram accepted and the slots back within 6 minutes,
  but the radiator thermostat behind the trouble kept failing its wakeups,
  "a re-link mends links,
  not a weak radio path" (`docs/cube-protocol.md:1272-1281`);
  there was no spare-Cube run.
  Home: the owner's word, after the spare-Cube run; nobody's yet.
- **A repair's preview still counts 1.25 % a radiogram and nothing for a wakeup.**
  From AP RadioHealth, D184-A ("until the spare-Cube run measures it").
  `internal/server/restore_api.go:48`, `internal/server/repair_api.go:105-106`,
  `docs/api-v1.md:4620`;
  measured since on the test Cube (2026-11-26 and 27,
  `docs/cube-protocol.md:1366-1372`): a wakeup about 3 points,
  a radiogram within its minute 0 to 1, one to a sleeping device 8 to 11;
  no repair's own cost was recorded.
  Home: nobody's yet.
- **The guided re-pair that keeps a device's name,
  room and configuration is not built.**
  From AP DeviceUnPairingFix, Block 4 (D168-A).
  No route, panel action or text for it in `internal/` or `docs/`:
  a device is re-paired by hand, removed and then paired, as D159-A keeps it.
  Home: the owner's word; nobody's yet.

- **Protocol lines are still built by hand outside `internal/protocol/cube`.**
  From AP SteadyTests v1.7, NOTE "how the run went" ("Found outside the plan"),
  carried by D42-A.
  On `main` on 2026-12-04:
  the proxy's virtual Cube rewrites a client's `s:` payload
  and builds the `s:` message itself
  (`internal/proxy/virtual.go:208`, `:228`),
  and `massimo legacy` builds a radiogram line,
  its op code taken from the original software's log,
  and the `m:00,` line (`cmd/massimo/legacy.go`, `derivedLANLine`);
  the contract asks for protocol bytes in `internal/protocol/cube` alone.
  Home: a `refactor(cube)` commit; nobody's yet.
- **The bare `f:` read has no recorded form in `docs/cube-protocol.md`.**
  From the same, D42-A.
  `cube.CmdGetNTP` sends it, and the server, its restore
  and `massimo backup` use it;
  the notes name `f:` only for the NTP servers a Cube is told
  (`docs/cube-protocol.md`, "Commands in the reply are ignored").
  Home: a line in the protocol notes with a captured reply; nobody's yet.
- **A state event handled late can take the place of the device's first report
  after an automatic reset.**
  From AP SteadyTests v1.9, NOTE "how the run went"
  ("Found, for the completion gate", 12),
  met through `TestErrorWatchBack` failing on armv6;
  the NOTE proposed to carry it to AP RadioHealth, which is retired,
  and D52-A carries it here.
  Read on `main` on 2026-12-06, not run:
  the pump builds an event's changes from the snapshot as it is when it handles
  the event (`internal/server/server.go:1198-1218`),
  and `watchErrors` reads the entry and its time there too
  (`internal/server/errorwatch.go:228`, `:237`).
  An entry counts as read before the Cube's answer to the `r:`
  only where it has not changed since that answer (`:290`,
  kept at `internal/server/autoreset.go:164-165`).
  So a report from before the answer, handled after a poll changed the entry,
  is noted as the first report after the reset (`errorwatch.go:293-296`);
  a flag found back later is logged with `next_report` false (`:306-307`),
  and the log reads "communication error back N min after the automatic reset"
  where it would read "… at the device's next report, N min after …"
  (`ui/src/log/text.ts:485`, `ui/i18n/en.json:1464-1465`).
  The warning, its alert and the hold are as they would be
  (`errorwatch.go:297-307`).
  It needs the pump to lag by seconds.
  No product code was changed;
  the test's own fix came to `main` with AP SteadyTests' Blocks 33 to 44 (#544).
  Home: the next change of the error watch; nobody's yet.
- **After a restart the error watch no longer knows that a device has reported
  since its automatic reset.**
  From the same NOTE, 13 ("from reading only"),
  proposed for AP RadioHealth with the item above,
  and carried here the same way.
  Read on `main` on 2026-12-06:
  the reset a device last reported after is held in memory alone (`reported`,
  `internal/server/errorwatch.go:106`, set at `:294-295`);
  `seedErrorWatch` takes the last warning, its reset, the hold and the runs of
  the flags from the log (`:509-576`), not that,
  while the reset itself is read back (`seedResets`,
  `internal/server/autoreset.go:190`).
  So after a restart within a day of a reset that has had no flag-back warning
  yet, the first report handled counts as the first after the reset again,
  and a flag back at it is logged with `next_report` true,
  though the device may have reported without it before the restart.
  Home: with the item above; nobody's yet.

- **No repair re-links a single device.**
  From AP RadioHealth, D205-A, proposed on 2026-11-16 after the owner had
  moved an RT into an empty room and back on one of the owner's Cubes,
  and never taken into a revision (the owner: "let's wait for the repair
  turn").
  D205-A: the radiograms of such a move, sent in place, with no room-list
  write and no temporary room: the RT's unlink half, read back until done,
  then its link half and its group again,
  as one repair "Re-link this device", previewed like the others;
  AP RadioHealth's Block 13 (above) would use it for the member whose link
  error lasts.
  On `main` a device's repairs are `config`, `place` and `list`
  (`docs/api-v1.md:5322-5324`), and only a room is re-linked
  (`…/rooms/{id}/repair/relink` and `unlink-relink`, `:5320-5321`).
  Home: a plan of the repairs, with Block 13's item; nobody's yet.
- **No repair sets an RT or a WT to its room's state.**
  From AP RadioHealth's run, 2026-11-16: a moved RT came out in auto while
  the room's other RT and its WT were in manual,
  and only the room checks' automatic re-send set it, half an hour later;
  "Re-send the configuration" (`…/devices/{rf}/repair/config`) sends the
  temperatures and the week programme, not the mode and the setpoint.
  Proposed then and not taken in: a repair "Set to the room's state",
  the state in the room checks' order (Massimo's setpoint within 15 minutes,
  else what most of the room's RTs and WTs show, else the WT's),
  as one room command, offered among a room's repairs and a disagreeing
  device's, previewed.
  RoomMajority.D15-A has since made a move keep the room's state from before
  it (`docs/api-v1.md:5323`), which removes that night's cause, not the need.
  Home: with the item above; nobody's yet.
- **One device that never shows a write keeps the room checks off its room.**
  From AP RadioHealth, Block 8 (D199-A), seen in its review on 2026-11-16
  and never taken in.
  The room checks leave a room out while `rt.roomConfirmation(room)` is not
  nil (`internal/server/drift.go:761`, `leftOutConfirming` at `:697`),
  and an unconfirmed write stays open until its devices show it or a newer
  write of the same kind replaces it (`docs/api-v1.md:4403-4404`),
  held in memory only.
  So a device that never answers keeps its room out of the checks until a
  restart of `serve` or a newer write.
  Proposed then: leave a room out only while a write is pending,
  or while Block 8's re-send of it has not ended.
  Home: the room checks; nobody's yet.

## The store

- **Two texts still say that `proxy_virtual` is kept apart from the Cube's row.**
  From AP StoreRaise, Block 3 (migration 0024 made it the row's column).
  `docs/api-v1.md:2796-2799` ("kept apart from the Cube's row and off by default")
  and the field's comment at `internal/server/cubes_api.go:47`;
  the option is the row's column since 0024 (`docs/store.md:444`, `:909-912`,
  `internal/server/proxy_virtual.go:17-21`).
  Home: roadmap item 12, a line in each; nobody's yet.
- **A Cube added as new or restored names nobody in `updated_by`,
  and a restored one keeps its remover's.**
  From AP StoreRaise, Block 2,
  and NOTE StoreRaise v1.2 "how blocks 1 and 2 went" ("`AddCube` has none (Block
  5 reworks it)"); Block 5 did not add it.
  `AddCube` writes `updated_by` neither in its insert nor in its restore
  (`internal/store/cubes.go:182-197`), where `RemoveCube` sets it (`:332`)
  and `UpdateCube` takes `by` (`:276`);
  `POST /api/v1/cubes` reaches `AddCube` for a serial with removed rows
  (`internal/server/cubes_api.go:203`, `:214`).
  Home: roadmap item 12, `AddCube` taking `by` with a test; nobody's yet.
- **The copies `massimo.db.before-<version>` and `massimo.db.before-downgrade-<version>`
  are never removed, and no document says when they may go.**
  From AP StoreRaise's analysis ("The docs say when it may go").
  The store makes the first before a raise
  (`internal/store/migrate.go:433-441`),
  a downgrade the second (`internal/store/downgrade.go:236-240`);
  `docs/store.md:1229-1233`,
  `:1254-1258` and `packaging/README.md:938-952` name them as the way back,
  and nothing says when to delete them;
  a box keeps the store's size of before 0024 for good, on a Pi on its SD card.
  Home: `docs/store.md` section 8 and `packaging/README.md` ("The store"),
  or a prune of its own; nobody's yet.
- **The schema's other names, put off for a later raise, have no home.**
  From AP StoreRaise, "Not in this plan", and its analysis, finding 14.
  `cubes.first_seen` (`docs/store.md:452`),
  `auth_failures.window_start` and `locked_until` (`:574-576`) beside the `*_at` names,
  `enabled` (`:593`, `:668`) beside `disabled` (`:395`),
  `log.device` (`:501`) beside `rf_address`, and the backups' other columns;
  `docs/store.md` section 11 ("Future improvements") names none of them.
  Home: `docs/store.md` section 11,
  "with the next migration that makes the table again anyway"; nobody's yet.
- **`feat/apartments` changes `restore.go`,
  which AP SteadyTests' Block 49 fixes.**
  From AP SteadyTests v1.9, NOTE "how the run went"
  ("Found, for the completion gate", 6), carried by D52-A to that branch's work.
  Read on 2026-12-06, the branch not checked out:
  its one change to `internal/store/restore.go` is a line in the restore's scopes,
  its new table `devices` under the Cubes' scope (`:211` there;
  "feat(store): Devices and their lives, room and life on log rows").
  Block 49's fixes came to `main` since (#566).
  Read before they did: `Restore` still ran its pragma,
  its attach and its transaction on the request's context
  (`internal/store/restore.go:392`, `:396`, `:400`),
  and its four queries that search by two `IN` lists are as they were (`:914`,
  `:917`, `:976`, `:978`).
  The new table's rows have an id and a uuid of their own (`identified`,
  `:497-500`), so that the first two of those queries will run for it too.
  `main` has not changed the file since the branch last merged `main`,
  and a merge preview of the two conflicts in
  `internal/store/migrations/store.sql` alone;
  the branch also numbers its migration 0106,
  which `main` has since given to `0106_token_secret_at.sql`.
  `restore.go` is not on `maint/0.17`.
  Home: the next merge of `main` into `feat/apartments`
  that brings Block 49's fixes, where none has yet; AP Apartments' work.

## Packaging and the site

- **Six of AP Packaging's blocks wait for a condition,**
  and roadmap item 3 names each without it:
  - Windows code signing (Block 4, D5, D23-A):
    SignPath Foundation once its Reputation field has something to name (the
    site with its download and privacy pages is live;
    a thread or two where MAX! users are, FHEM, LoxBerry, ioBroker, openHAB;
    some stars and links from outside, none yet),
    its application under a name a search finds, such as "Massimo,
    a server for eQ-3 MAX!
    Cubes"; declined, or no answer two months after it,
    Certum's open-source certificate in the cloud, 49 EUR a year,
    in a job of its own under `signing`;
    with it the README's "Code signing policy" section SignPath asks for,
    the Authenticode signature checked in the sign job before the manifest,
    and the Windows CI job checking the newest release's signature;
    today the binaries are unsigned and `README.md:355-357` describes
    SmartScreen's dialog; the application and the threads are the owner's;
  - the rpm (Block 5, D8): a request from a dnf box;
    nfpm gives one with a second target (`packaging/nfpm.yaml` builds the deb alone);
  - the MSI and winget (Block 6, D6): a beta or stable channel,
    with `massimo install -service-only`, `wingetcreate` in `publish.yml`,
    the registry's `DisplayVersion` written again after a self-update,
    and a Scoop bucket after winget if anyone asks;
  - the container image (Block 8, D8): a NAS user;
    a multi-arch `FROM scratch` image on ghcr.io, `--network host`,
    the marker `image`;
  - the LoxBerry plugin (Block 9, D8): a LoxBerry user;
    a thin wrapper around the deb;
  - the notarized `.pkg` with a cask (Block 10, D8): Mac users off Homebrew;
    the Apple Developer Program at 99 USD a year, a macOS job, five secrets;
    roadmap item 9 names macOS notarization too.

  Home: roadmap item 3, with each condition written into it; the owner's.
- **The site says nothing of the apps,
  and their listings name nothing of the site.**
  From AP Packaging's Analysis ("What the apps take from it"), D10,
  and NOTE Packaging v1.1 "block 11 site".
  `packaging/site/index.html` has no line for the apps;
  `packaging/site/privacy.html` is in English and German,
  "As of 9 November 2026",
  and describes the apps' push as AP MobileApp's Block 11 plans it,
  not built yet; the site has no `.well-known/` for App Links;
  AP MobileApp's Blocks 5,
  6 and 9 (the stores) name neither the privacy page as the listings' policy,
  nor the apps' line, the other four languages or `.well-known/`.
  Home: AP MobileApp, Blocks 5, 6, 9 and 11; nobody's yet.
- **The release notes' install line names neither the apt repository nor the tap.**
  From AP Packaging's analysis of packages, signing and channels, section 6.2.
  `.github/workflows/release.yml:173` names `massimo update` and
  `apt install ./massimo_<version>_<arch>.deb`,
  not `sudo apt install massimo` nor `brew install metaworx/massimo/massimo-alpha`.
  Home: roadmap item 12; nobody's yet.

## The pipeline

- **The pipeline's site and verdict paths have no standing test.**
  From AP SiteOnly, Blocks 1, 5, 6 and 9,
  each verified by hand on `main`'s real runs; D74-A, D76-A, D77-A, D81-A.
  `packaging/code-result.sh` has one Go test, `TestCodeResultUnrun`
  (`packaging/ci_retry_test.go:692`), for a job no runner took;
  its fake `gh` answers every run completed and no Tested status (`:607-631`),
  so the wait for a run still going (`code-result.sh:167-180`),
  the record where no run gives a verdict, a carried verdict and `CODE_CHECK=1`
  are tested by nothing;
  What to test's site answer is inline in `ci.yml` and tested by nothing either.
  Home: the next change of `code-result.sh` or of What to test's site check;
  nobody's yet.
- **The Debian jobs test packages they build themselves,
  not the ones that ship.**
  From AP SteadyTests v2, Block 7:
  `ci.yml`'s `deb` job runs `make packages` of its own.
  Installing the build job's would test what ships
  and save about 4 runner minutes on `main`;
  the wall time stays, and the build job does not run on pull requests,
  so two paths would be needed.
  Home: the next change of the `deb` job; nobody's yet.
- **The Android emulator suite runs in one job of about 11 min.**
  From AP SteadyTests v2, Blocks 7 and 22:
  since the UI cases run in two halves each, it is CI's longest job.
  Two jobs would cost a second emulator boot
  and one more of the 20 jobs the account runs at once.
  Home: the next change for CI's speed; nobody's yet.
- **The armv6 tests' way without 32-bit has run only where it was forced.**
  From AP SteadyTests v2, Block 27 (#625):
  `packaging/arm32-probe.sh` tries CI's ARM machine,
  and where it runs no 32-bit programs the tests run under `qemu-arm`.
  Forced once, the job passed in 8 min 10 s,
  against 1 min 57 s on the machine itself.
  No machine that really runs none had taken the job by 2026-12-10,
  and that such machines caused the failures that led to the block
  is inferred from their errors, not shown.
  Home: the job's next "exec format error",
  or its first run that says it emulates; nobody's yet.
- **The macOS job was cancelled twice, at 15 and 17 minutes.**
  From AP SteadyTests v2, Block 7, found on the way:
  in the runs 48333249275 and 48321613591 of 2026-12-09,
  probably at its time limit; the logs were not read.
  Home: the job's next cancel; nobody's yet.

## Tests

- **A stop test keeps a pause of 100 ms.**
  From AP SteadyTests v2, Block 8, carried by D86-A:
  `TestServiceStopClosesTheStore` sleeps after `fc.Close()`
  (`cmd/massimo/serve_stop_windows_test.go:108`).
  It has not been seen failing.
  Home: a second sighting of a stop test's flake; nobody's yet.
- **Why a stop test failed once on macOS is not shown.**
  From AP SteadyTests v2, Block 8 (#595):
  `TestServeAnswersRequestInFlightAtStop` got no answer
  in one macOS job of 2026-12-09 (run 48200866947).
  Two causes fit: the test's fixed sleeps,
  or a write to the store slower than the stop's grace of 5 s,
  which would be the product's.
  The test now waits for the server's own signs and logs its times;
  1200 runs under load before the change and 1200 after saw no failure.
  Home: its next failure, whose logged times say where the time went;
  nobody's yet.

- **Five UI tests failed now and then, and no plan names them;**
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
    not until Playwright has it";
  - `test_search_held_then_answered` (`test_discover.py:42`,
    its last check at `:99`),
    now and then on its first pass at 1100-en (AP LegacyLogs,
    NOTE "how block 14 went", older than the block).

  Home: a fix once the nightly soak (`.github/workflows/ui-soak.yml`)
  or a run of CI shows one that comes back; nobody's yet.
- **Two more UI tests failed on a second local pass,
  at lines timed by a clock.**
  From AP SteadyTests v1.9, NOTE "how the run went"
  ("Found, for the completion gate", 10), carried by D52-A:
  `test_revoke_ends_after_the_limit`
  and `test_leaving_dialog_shows_a_failed_form_and_closes_itself` failed on a
  second local pass over used servers, with video and trace,
  ahead of the cleanups Block 50 changes, and passed in first passes,
  alone and in CI; possibly flaky on slow runs.
  The NOTE names no line.
  On `main` on 2026-12-06 both are there (`tools/ui-test/test_users.py:1347`,
  `test_unsaved.py:1276`),
  their cleanups still `page.unroute` (`test_users.py:1391`;
  `test_unsaved.py:1306`).
  By reading, not reproduced:
  both run under Playwright's clock, installed and not paused
  (`tools/ui-test/conftest.py:766-767`; `test_users.py:1346`,
  `test_unsaved.py:45`).
  In the first, real time counts beside `run_for(19_000)`,
  so that its check before the page's limit of about 20 seconds
  has about a second to spare (`test_users.py:1379-1383`).
  The second waits for Save and for the browser's prompt in loops of 25 looks
  200 ms apart,
  which `UI_TEST_SCALE` does not lengthen (`test_unsaved.py:77-80`,
  `:1099-1102`).
  AP SteadyTests' Block 46, on `main` since (#571),
  takes the suite's waits to that scale;
  whether the two still have those margins was not looked at again.
  Home: a fix once the nightly soak or a run of CI shows one; nobody's yet.
- **The count of the reads at the page's start can take a server event.**
  From AP SteadyTests v1.10, NOTE "how the run went"
  ("Found, for the completion gate", 2), carried by D60-A:
  `test_the_start_reads_the_rooms_once`
  (`tools/ui-test/test_shell_updates.py:221`)
  counts the reads of the rooms and the devices across a reload,
  and a `metadata` or `connected` event of the server's meanwhile adds a read.
  The helper that holds the server's events during a count, `held_stream`
  (AP SteadyTests' Block 52, on `main` since, #571), cannot span a reload.
  By reading; not seen to fail.
  Home: a fix once the nightly soak or a run of CI shows it; nobody's yet.
- **Two failures seen once were not reproduced.**
  From AP SteadyTests v2, Block 2, run on 2026-12-09:
  `test_the_card_empties_its_secrets_after_a_sign_in`
  (`tools/ui-test/test_login.py`) at 390-de in the soak of 2026-11-29,
  "the card opened again" not within 5 s,
  whose cause may be gone since the page and the test changed (v1's Block 64);
  and `test_a_desktop_keeps_the_focus_and_no_move` (`test_sign_in_updates.py`)
  at 1100-de-app, "page errors at load" in a local run, no log kept.
  Each then passed 30 runs of 30.
  Home: a second sighting; nobody's yet.
- **Two proposals on the UI tests' waits were left.**
  From AP SteadyTests v2, Block 6, which advised against moving the suite's waits
  to Playwright's `expect`:
  that a wait that gives up says the last value it saw,
  where `wait_until` (`tools/ui-test/helpers.py`) returns false alone
  and `settled` returns the value;
  and that `expect` be allowed in new tests only.
  Home: the next change of the kit's waits; nobody's yet.
- **No test shows that a typed password or secret is never a draft.**
  From AP UiParts, NOTE "how block 10 went" (difference 10).
  The rule is a comment (`ui/src/shared/field.tsx:218-224`);
  the sign-out tests check only that a password typed is gone after the sign-out
  (`tools/ui-test/test_admin_updates.py:194-203`),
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
- **A request helper fails the test from a goroutine the test started.**
  From AP RequestHelpers v1.0, Blocks 1 to 5,
  carried at the owner's word of 2026-12-19:
  `testkit.Request` (`internal/testkit/request.go`) calls `t.Fatalf`
  where a request cannot be sent or an answer's body cannot be read,
  and so does each helper of `internal/server`'s tests built on it,
  `callWith`, `getJSON`, `callAPI`, `do` and `postBackup` among them.
  `t.Fatalf` ends only the goroutine that calls it,
  and the test's own goroutine goes on;
  `go vet`'s `testinggoroutine` check reports a direct call alone:
  in a scratch test,
  a `go` literal that called a helper that called `t.Fatalf` got no report.
  It was so before the plan,
  where `do` and `postBackup` called `t.Fatal` on a request that could not be sent.
  The plan added the failure on a body that cannot be read,
  and `testkit.TryRequest`, which takes no test and returns the error,
  for a goroutine other than the test's.
  `docs/testing.md`, "The requests of a server test", says so,
  and `cubes_race_test.go` and `update_api_test.go` use it.
  Read on `maint/0.18` (every `go` literal, `Go` call of a wait group
  and `AfterFunc` of the test files, for a call of a helper that reaches
  `testkit.Request`), these tests still call one from a goroutine of their own:
  `TestConcurrentAddsIntoOneRoom`, `TestRemoveAndAddAtOnce`
  and `TestCopyTakesANewerSetpoint` (`do`, in `config_api_test.go`),
  `TestConcurrentAddCube` (`do`, `cubes_race_test.go`),
  `TestUnconfirmedRoomCommandNotResent` (`do`, `resend_test.go`),
  and `TestRestoreHoldsTheStructureLockWhileItRuns` (`do`)
  and `TestRestoreWaitsForTheStructureLock` (`postBackup`),
  both in `restore_api_test.go`;
  `main` has two more, `TestCubeClockWaitsForTheDutyCycle` and
  `TestWakeupWaitsForTheHolds` (`do`).
  Where such a request fails, the test is marked failed;
  its own goroutine goes on.
  In four of them it waits for the goroutine's answer with a bare receive,
  until `go test`'s timeout.
  `getJSON` in `TestLogAfterReadsABurstOnce` (`logafter_test.go`)
  and `state` of `update_backup_test.go` are on the test's own goroutine.
  The scan does not see a callback that a server or a fake Cube runs:
  `TestUpdateTakesABackupFirst`'s `onStart` calls `beforeUpdate`,
  which calls `t.Fatal`, on the update's own goroutine.
  Home: the goroutines above send through `testkit.TryRequest`
  and the test judges the error where it waits,
  or a guard beside `tools/helpers/requests_test.go`
  finds a `go` literal that calls a helper reaching `testkit.Request`;
  nobody's yet.
- **Five sites of the tests stay written by hand, and a change would harden each.**
  From AP UnscaledWaits v1.0, Block 4, carried at the owner's word of 2026-12-19:
  a wait that stays by a literal carries the comment
  `// Built by hand, not through <helper>: <reason>`,
  and `TestUnscaledWaits` of `tools/helpers` fails one without it.
  These five stay although the plan's analyses name a change for each;
  the comment at each says why the wait stays, and not what the change would be:
  - `TestSendReturnsWithTheReplyApplied`
    (`internal/cubelan/client_test.go:459`, the pause at `:469-472`):
    the hook's pause stands in for a slow apply,
    and a stall of the runner only makes the test prove less;
    a `Gate` in `beforeApply` (`internal/cubelan/client.go:145`)
    would make the check exact;
  - `TestPortsKeep` (`internal/testkit/ports_test.go:80`, the sleep at `:96-99`):
    nothing shows that the accept goroutine is blocked;
    an Accept counter in the kit's `keptListener`
    (`internal/testkit/ports.go:137`) would show it;
  - `graceFromEachLoss` (`internal/proxy/proxy_test.go:501`, the wait at `:562-566`):
    the first loss's grace, armed by the read the test learnt of,
    runs out before the second loss, a pace against the watch's timer
    that the scale does not give;
    a clock option of the proxy would remove the pace;
  - `TestUpdatePostsOneAtATime` (`internal/server/update_api_test.go:501`,
    the sleep at `:510-513`):
    the fake helper's work of 200 ms lets the second POST overlap the first's start,
    and a slow runner makes the overlap rarer, never a failure;
    `Scale` on that work would strengthen the overlap the test checks;
  - `refused` (`internal/cubelan/fakecube/oneclient_test.go:34`,
    the read's deadline at `:40-42`):
    where the port is refused the read of 300 ms is waited out in full,
    and a slow runner only proves less;
    scaling it would be safe and would harden the case where the Cube is served.

  Home: a change to each test; nobody's yet.
- **The two guards of the comment `Built by hand` read it with a parser each.**
  From AP UnscaledWaits v1.0, Block 4, carried at the owner's word of 2026-12-19:
  the guard of AP RequestHelpers
  (`tools/helpers/requests_test.go`, `commentProblem` at `:199`)
  and `TestUnscaledWaits` (`tools/helpers/unscaled_test.go`,
  `parseBuiltByHand` at `:57`, its pattern `builtByHandRE` at `:40`)
  read the one form `// Built by hand, not through <helper>: <reason>`
  by different rules.
  The first takes a helper of `internal/testkit` or of the same test package,
  a reason that is not empty, and the comment directly above the site;
  the second takes any function or method the module declares,
  a reason of three words or more,
  and the comment on the line of the site or the line above.
  A comment that names a helper of the kit or of its package,
  with three words or more, directly above, satisfies both.
  `tools/helpers/doc.go` says that each guard reads the form with a parser of its own,
  and the two rows of the guards' table in `docs/testing.md` give the rules.
  The plan did not build one parser for both:
  it would change the rules of the RequestHelpers guard, which merged first.
  Home: a plan of its own, at the owner's word; nobody's yet.
- **Long headings, two states and another engine were not tried against the
  header levels.**
  From AP UiCleanup v1.4, Block 8 (D132-A); none needs a device:
  how long German, French and Polish headings stand at 390 px
  (Block 8's screenshots were English only);
  the first-run setup card and a Cube in error as states of the walk of the
  headings (`tools/ui-test/test_headings.py`);
  and how an engine other than Chromium counts a visually hidden title or a
  closed fold (`checkVisibility`).
  Home: the next change of `test_headings.py` or of its screenshots;
  nobody's yet.
- **Three UI tests failed once under load.**
  From AP UiCleanup v1.4 ("Open points"), which left them to the flaky-test work.
  While its Blocks 5 and 6 were built,
  each failed once on a host at a load of about 25 and passed on the retry:
  `test_refresh_now_after_a_late_poll[390-en-expired]`
  (`tools/ui-test/test_sign_out_late.py:391`),
  `test_a_change_the_sign_in_holds_is_sent_after_it[390-de-reload]`
  (`tools/ui-test/test_sign_in_resend.py:592`)
  and `test_a_mark_asks_whoever_makes_it_first[1100-en]`
  (`tools/ui-test/test_second_factor.py:1737`).
  Whether they were fixed since was not checked.
  Home: the flaky-test work, at their next failure; nobody's yet.

## The owner's checks by hand

Each sends nothing to a real Cube without the owner's go;
roadmap item 1 lists the hardware checks,
and each item says whether it holds it.

- **Two changes of the server have not been seen on a real Cube.**
  From AP SteadyTests v2, Block 5 (D111-B, D114-A), which saw the third:
  that a write arriving while its device is re-read keeps all its re-reads,
  15, 45, 105, 225 and 345 s after it (v1's Block 59),
  which takes two writes timed into a re-read;
  and that nothing is sent again to a room while its structure change is checked,
  before the log's `structure` line, "done" or "not_confirmed" (v1's Block 62),
  which takes a device removed, placed or moved.
  Home: the owner's; roadmap item 1, step 4, watches the re-reads,
  and names neither.
- **The browser's prompt when a page with a form not saved is left,** as a
  person sees it in Chrome, Firefox and Safari, and the dialog after staying:
  a headless browser cannot show the prompt,
  and the tests answer its event alone.
  From AP UnsavedMarks, NOTE "how Block 3 went".
  Home: roadmap item 1, step 5 (the UI on the boxes).
- **The original software through the proxy with `proxy_virtual` on.**
  From AP RoomApi, Block 8 and D7-A.
  The option is off by default (`docs/store.md:444`)
  and stays off "until the test with the original software has passed"
  (`docs/proxy.md:204-205`); nobody has run, from the original software with the
  option on, the greeting, a setpoint, a programme, a configuration,
  a move of a radiator thermostat into a room with a virtual wall thermostat,
  a rename and a metadata write,
  nor checked that nothing it sends reaches a device it would not reach without it;
  once it passes, the option defaults to on (D7-A).
  Home: roadmap item 1, step 4,
  which is older than the virtual wall thermostat and names no option:
  it does not hold this until it does.
- **A boost from auto, and its return to auto.**
  From AP RoomApi, Block 9 ("Once from auto");
  the one hardware run started from manual,
  and both devices went back to manual (`docs/cube-protocol.md:654-668`),
  from which `docs/api-v1.md:3668` and `:3690-3696` generalise ("then back to
  the mode they had").
  Home: the owner's, one radio write; roadmap item 1 does not hold it.
- **The formula with `brew services` on a real Mac.**
  From AP Packaging, Block 3, and NOTE Packaging v1.1 "apt upgrade check".
  CI's macOS job builds, tests and checks the formula on every run
  (`GUIDELINES/project/CI.md:121`), and the tap holds `massimo-alpha.rb`.
  Home: roadmap item 1, step 7.
- **The boxes on the old apt address.**
  From AP Packaging, Block 11, and NOTE Packaging v1.1 "block 11 site".
  The old address answers `301` to `https://massimo.metaworx.ch/apt/…`,
  so apt follows it today;
  `packaging/README.md:701-718` ("Moving from the old address") keeps the edit
  by hand recommended, since the redirect is GitHub's and undocumented;
  nothing tracked says that the sources line was edited on each of the owner's
  three Pis, nor that `sudo apt update` lists the suite on one after the edit.
  Home: the owner's; roadmap items 1 and 13 do not hold it.
- **The store's raise timed on a Raspberry Pi.**
  From AP StoreRaise, Block 3, and NOTE StoreRaise v1.2 "how block 3 went".
  `docs/store.md:1214-1218` gives a desktop's 2.0 s up and 2.2 s down for 500 000
  log rows, "not measured on a Raspberry Pi yet"
  (`TestRaiseTimes` with `MASSIMO_STORE_RAISE_ROWS`).
  Home: the owner's; roadmap item 1 does not hold it.
- **The rollback's store downgrade on macOS.**
  From NOTE StoreRaise v1.2 "how blocks 1 and 2 went" ("macOS not tried on a Mac").
  The rollback stops the service with `install.StopLaunchd` and brings it back
  with `RestartLaunchd` (`cmd/massimo/update_store.go:43`,
  `cmd/massimo/update.go:329`, `internal/install/darwin.go:551-580`);
  CI's macOS job rolls back between binaries of one `min_reader`
  (`.github/workflows/platforms.yml:450-526`), never reaching the downgrade.
  Home: the owner's, on a Mac, at the next raise of `min_reader` at the latest;
  roadmap item 1, step 7, does not hold it.
- **Whether an idle radiator thermostat's daily report follows its
  decalcification hour or noon.**
  From AP LegacyLogs (T132; D132 was never decided,
  D132-A advised not to run it).
  `docs/cube-protocol.md:332` says it is open; every device watched had 12:00.
  Home: the owner's, one radiator thermostat's decalcification hour moved,
  about 6 % duty; roadmap item 1 does not hold it.
- **How long a battery flag flickers before it stays.**
  From AP LegacyLogs (T133, the owner's question in D137).
  `docs/cube-protocol.md:372-373` says no device was seen going from flickering
  to steady;
  `docs/api-v1.md:3237-3238` says a radiator thermostat flickers "days before it
  stays".
  Home: a read-only look at the owner's server's store, on the owner's word.
- **"Unlink all and re-link" on hardware.**
  From AP RadioHealth, Block 12 ("its spare-Cube run to come").
  The repair is still marked untested (`internal/server/repair_api.go:614`,
  `docs/api-v1.md:4630`); the hardware day of 2026-11-16 ran the re-link,
  not this.
  Home: the owner's, on the spare Cube; roadmap item 1 does not hold it.
- **A removal through Massimo, read back on hardware.**
  From AP DeviceUnPairingFix, Block 5, item 2.
  `docs/cube-protocol.md:823-824` says Massimo's removal with the original software's
  sequence is *unverified*; the original's own removal of 2026-11-15 is the one
  recorded (`:1227-1245`).
  Home: roadmap item 1, step 3, which holds it ("`t:` on a device that answers",
  the assumptions marked unverified).
- **A move through Massimo, read back on hardware.**
  From AP DeviceUnPairingFix, Block 5, item 1.
  The two moves of 2026-11-16 ran before AP FakeGroup's Block 4 changed the move,
  and one failed its 0x23 (`docs/cube-protocol.md:1282-1297`);
  the move now names the C line's room and wakes the device itself (`:621-641`),
  and a device's wakeup right after its room's is *unverified* (`:640-641`).
  Home: AP FakeGroup, Block 4's verification for the C line; a room setpoint,
  a partner's wheel turn and a window contact's check beyond it are the owner's,
  which roadmap item 1 does not hold.
- **A wall thermostat's C line after a 0x12, its boost settings.**
  From AP RoomConfirm, NOTE "how the run went", difference 10
  ("a false 'not confirmed' would show it").
  `docs/cube-protocol.md:688-696` says a wall thermostat's C line took a 0x11 within
  15 s and "0x12 to a wall thermostat was not tried";
  the room's confirmation compares a wall thermostat's boost all the same.
  Home: the owner's; roadmap item 1 does not hold it.
- **Block 5's device clock estimate has not been checked on real data.**
  From AP ClockWakeup, Block 5 and D14-A.
  A device's clock is estimated on `main` from the times its setpoint changes
  at its programme's switch points in auto mode
  (`internal/devclock/devclock.go`, `internal/server/device_clock.go`),
  and tested with the fake Cube and recorded states only.
  It needs a Cube whose devices are in auto mode:
  five household Cubes read for 2026-12-02 to 12-09 had every radiator
  thermostat and wall thermostat in manual mode at its frost setting,
  so there was no switch point to estimate from;
  a device without an estimate shows only that its clock is not known.
  Home: the owner's, on a Cube with devices in auto mode;
  roadmap item 1 does not hold it.
- **"Wake up" on hardware for a wall thermostat, a window contact and an eco
  button.**
  From AP ClockWakeup, Block 2 and D15-A.
  The button is offered for every device type on `main`, since the `z:` line
  is the same for each, and what it does on these three is not known.
  Roadmap item 1 already holds the window contact's and the eco button's part:
  "a hardware check of whether a window sensor or an eco button hears a
  wakeup, its room's (`z:1e,G,<room>`) or its own (`z:1e,D,<rf>`), and of a
  room's wakeup in a room whose master is 000000 with a device in it".
  The wall thermostat's part is new here.
  Home: the owner's; roadmap item 1 for the window contact and the eco
  button, nothing yet for the wall thermostat.
- **Whether radiator thermostats in a room with a wall thermostat switch by
  their own clocks or follow the wall thermostat.**
  From AP ClockWakeup, Block 5 and D22-A.
  `docs/cube-protocol.md` keeps the question open
  (grep "follow the wall thermostat"): do the radiator thermostats of such a
  room switch the programme's points by their own clocks, or follow the wall
  thermostat?
  The estimate of a device's clock takes each device's changes as its own
  clock's; a radiator thermostat that follows would show the wall
  thermostat's clock instead.
  The document keeps the question; this item is the check that answers it,
  in a room with both in auto mode.
  Home: the owner's, with the check of Block 5's estimate above;
  roadmap item 1 does not hold it.
- **A silent device's cost to "Set the clocks" while the Cube still holds its
  state.**
  From AP ClockWakeup, Block 3, D23-A with D24-A.
  The test: take the batteries out of one radiator thermostat, no restart,
  then "Set the clocks", and read the duty cycle before and after.
  With it, the room test's second reading is to be explained:
  the same 6 answering devices in 3 rooms, four radiator thermostats in one
  room and two alone, cost +4 and then +0, and the +0 is not explained.
  On `main` since #777 the estimate is 1 point of the duty cycle per device
  that answers and 3 per silent one (`internal/server/cube_clock.go`,
  `clockEstimate`); it comes within 1 point below and 6 above the seven
  readings recorded in `docs/cube-protocol.md`, "The Cube's clock pushed to
  its devices".
  A measurement can change those two figures.
  Home: the owner's, one battery pulled and one push, on the test Cube;
  roadmap item 1 does not hold it.
- **A long press on a message card, on a real phone.**
  From AP UiCleanup v1.4 (D132-A).
  A finger or a pen held on a card is to bring no system menu
  (D97-A; `ui/src/shared/toastinput.ts`, and on iOS
  `-webkit-touch-callout: none`), and a link in a card keeps its menu.
  The tests read that `contextmenu` is prevented, and Chromium drops the property.
  Not tried in the app's WebView nor in a phone's browser:
  that no menu comes, and whether the long press still selects the card's text.
  In the app, this check and the plan's others need a build made since #845,
  the plan's last pull request.
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **A long press on an icon-only button.**
  From AP UiCleanup v1.4 (D132-A).
  The button's tooltip is to show after a hold of 0.5 s, without the system's
  menu (`ui/src/shared/tooltip.tsx`).
  Not tried on a real phone, where the system's long press comes at about 0.4 s,
  before the hold ends.
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **A swipe on a message card.**
  From AP UiCleanup v1.4 (D132-A, D81-A).
  A card swiped to the right by a finger closes past a third of its width,
  and short of that springs back.
  Tried with touch drags in the test browser only.
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **A finger dragged on "Clear messages?" or on a scroll arrow of the open
  pile.**
  From AP UiCleanup v1.4 (D132-A).
  A drag on the foot of the box, or on an arrow, scrolls nothing behind it;
  on the box's rows or title it moves the box's body,
  where that holds more than it shows, and not the page.
  Tried with touch drags in the test browser only.
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **The help of the messages, by finger.**
  From AP UiCleanup v1.4 (D132-A, D123-A).
  In the box the "?" of the pile's bar opens, a finger scrolls the text,
  and where the box takes the whole window a tap on its own "?" closes it.
  Not tried on a phone.
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **The × of a result line at a phone's width.**
  From AP UiCleanup v1.4 (D120-A), which keeps it "until a real phone shows a
  problem": at 390 px the × may wrap alone onto one more line.
  Not looked at on a phone.
  Where it is a problem, the fix noted is to keep room for the × beside the text
  (padding on `.result-closable`, the × at the top right).
  Home: the owner's, on a phone; roadmap item 1 does not hold it.
- **A wheel's bounce at the ends of the open pile.**
  From AP UiCleanup v1.4 (D132-A).
  With a touchpad or a smooth wheel, a pile taller than the window is to bounce
  at both ends, a lower one only where the wheel goes past its foot.
  The tests send wheel events through the browser's input only.
  Home: the owner's, in a desktop browser; roadmap item 1 does not hold it.
- **The open pile by keyboard in Firefox and Safari.**
  From AP UiCleanup v1.4 (D132-A, D122-A).
  Tab and the arrow keys through the open pile are to keep the focus on its
  control, visibly, as cards move.
  A browser without `moveBefore` takes the `insertBefore` path,
  tried in Chromium without it alone,
  and how another engine shows the focus a script gives (`:focus-visible`)
  was not seen.
  Home: the owner's, in Firefox and in Safari; roadmap item 1 does not hold it.
- **The help box and a box that Tab closes, by keyboard in Firefox and Safari.**
  From AP UiCleanup v1.4 (D132-A, D129-A, and Block 15's "Not tried").
  The help box's body is to scroll by keyboard,
  and Tab past the last control of a box that closes so
  (the help, the list of a room tile's SET) is to close it,
  also where the focus goes on into the browser's own controls.
  The test reads the key and the box, not the browser's chrome.
  Home: the owner's, in Firefox and in Safari; roadmap item 1 does not hold it.
- **What a screen reader says.**
  From AP UiCleanup v1.4 (D132-A, and Block 14's "Not tried"),
  with TalkBack and with NVDA:
  the announcements of the column of messages;
  a result line's, whose role sits on its text;
  a field's limit, which is in the page only while a value is out of range;
  the "Clear messages?" box, which is not to be read as a new message,
  on the app's connect page too;
  and whether a room tile's `h3` inside its button is listed as a heading
  (ARIA calls a button's children presentational).
  From Block 9's review, with VoiceOver in Safari:
  whether an icon button's `aria-description` is read.
  The tests read these as attributes only.
  Home: the owner's, a phone with TalkBack, a computer with NVDA
  and an Apple device with VoiceOver;
  roadmap item 1 does not hold it.

## What the retirements leave behind

- **`docs/proxy.md:204-205` waits for "AP RoomApi, Block 8".**
  The option `proxy_virtual` "is off until the test with the original software has
  passed (AP RoomApi, Block 8)": the plan is gone, its check is above.
  Home: the retirement, naming roadmap item 1 or the check above in its place.
- **Decisions and test labels cited without their plan.**
  Code and documents that stay name a retired plan's decision by its bare number,
  which loses its owner with the plan:
  AP RadioHealth's in `docs/ui.md`, `docs/api-v1.md`,
  `docs/cube-protocol.md:724` (D181) and `:1208` (D182-A), and
  `internal/notify/rules.go:160` (D180-B);
  "(D167)" at `internal/cubeio/repair.go:169`, AP DeviceUnPairingFix's,
  which RoomMajority.D9 replaced;
  AP StoreRaise's in `docs/store.md` (D11-A at `:458`, D20-B at `:714`);
  and AP LegacyLogs' test labels T130, T131, T134 and T135
  in `docs/api-v1.md:4622` and in `internal/server/confirm.go:10-18`,
  `confirm_config.go:8`, `repair_api.go:110`, `structure.go:9`,
  `internal/engine/queue.go:637` and `internal/cubeio/rooms.go:20`,
  whose findings `docs/cube-protocol.md` has by date alone.
  AP ClockWakeup's: D19-D at `internal/server/cube_clock.go:25`, `:60`
  and `:116`, `internal/server/cube_clock_test.go:287` and `:340`,
  `internal/server/server.go:2113` and `internal/server/ui/src/cubes/Actions.tsx:62`;
  D16-A, partly as "(v1.2, D16-A)", at `internal/server/cube_clock.go:265`,
  `internal/engine/queue.go:100` and `:490`,
  `internal/engine/queue_holds_test.go:142`,
  `internal/server/ui/src/cubes/Actions.tsx:20` and `:66`
  and `tools/ui-test/test_cube_clock.py:9`;
  D9-A at `internal/devclock/devclock.go:65`,
  `internal/server/settings_api.go:497` and `internal/server/device_clock_test.go:289`;
  D10-A at `internal/server/device_clock_test.go:189`.
  AP UiCleanup's, by file:
  `docs/testing.md` D107-A (`:432`);
  `docs/ui.md` D90-A (`:916`), D105-C and D104-A (`:999`), D81-A (`:1060`),
  D86-A (`:1070`), D94-A and D90-A (`:1095`), D107-A (`:1251`);
  `internal/server/ui/login.js` D127-A (`:973`);
  `internal/server/ui/style.css` D97-A (`:3035`);
  `internal/server/ui/src/profile/Profile.tsx` D67-A (`:126`);
  in `internal/server/ui/src/shared/`:
  `toast.ts` D85-A (`:53`), D81-A (`:97`);
  `toastcard.tsx` D97-A (`:27`), D96-A (`:74`);
  `toastconst.ts` D115-A (`:16`), D75-E (`:23`), D106-A (`:26`),
  D94-A (`:68`), D81-A (`:87`);
  `toastgesture.ts` D104-A (`:136`), D105-C (`:247`), D81-A (`:273`);
  `toasthelp.tsx` D90-A (`:15`);
  `toastinput.ts` D115-A (`:14`), D105-C (`:30`);
  `toastlayout.ts` D88-A (`:14`, `:21`);
  `toastscroll.ts` D95-A (`:233`);
  `toaststore.ts` D79-A (`:21`, `:289`), D91-A (`:21`),
  D90-A (`:23`, `:300`, `:302`, `:779`, `:791`), D108-A (`:145`),
  D98-A (`:161`), D96-A (`:166`), D95-A (`:168`, `:1182`), D106-A (`:204`),
  D109-A (`:477`), D86-A (`:1286`);
  and in `tools/ui-test/`:
  `test_toast_column.py` D80-A (`:57`), D90-A (`:136`), D81-A (`:1066`);
  `test_toast_help.py` D90-A (`:276`), D115-A (`:301`);
  `test_toast_pile.py` D105-C (`:213`);
  `test_toasts.py` D115-A (`:162`);
  `test_update.py` D128-A (`:257`).
  The D104-A of `docs/ui.md:2725`, of
  `internal/server/ui/src/profile/send.ts` and of `tools/ui-test/test_users.py`
  is AP MobileApp's, not UiCleanup's.
  RadioHealth.D188 and DeviceUnPairingFix.D167 written with their plan's name
  stay readable, each beside the RoomMajority rule that changed it.
  Home: the retirement, writing each as `<Name>.D<n>` or the finding's date,
  or the next change of each file; nobody's yet.
- **Roadmap entries the retired plans answer.**
  Item 2 (the owner's packaging steps) is done as a whole:
  the ruleset's required All tests passed needs the job `deb`,
  and the tap has been pushed at every release; item 3 names AP Packaging,
  as `GUIDELINES/wip/HANDOVER.md:39` does; item 7's tail,
  "the DNS hooks checking for `curl` and `jq` … (HookDeps)", is done (#181);
  item 12's "the stale threshold once real data shows what fits" is answered by
  AP LegacyLogs' Block 10 (50 h and 24 h), the threshold now being two settings;
  item 6 reads as built by AP ServerLimits,
  which stays and prunes it at its own retirement.
  Home: the retirement, for items 2, 3, 7 and 12 and the handover's line.

- **A rule of the upward merges stands in no tracked document.**
  From AP SteadyTests ("What v1 leaves in force"):
  `main`'s tree guards (`go test ./tools/ui-test/idioms/`)
  run on the merged tree before an upward merge is pushed,
  since the merge can bring tests of `maint` under rules only `main` has.
  Home: `GUIDELINES/project/CI.md`, at its next change; nobody's yet.

## Weighed and found settled

From the first retirement, checked again on `main` today: none of its open items
was settled since, and none of these came open again.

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
  choosing rooms (Block 7): `Select`'s `row={false}` (`docs/ui.md:3769`),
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
  (`ui/src/software/store.ts:533`, `ui/src/maintenance/store.ts:864`);
- D202, the plain `serverEvent` (Block 12): `MassimoParts.serverEvent`,
  `update.js` gone;
- `logout` without a time limit (Block 13):
  every request ends at `waitOf`'s limit (`ui/app.js:266-331`, AP MobileApp,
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
  (`ui/src/signin/Owner.tsx:223`, `:263`);
- `tiles.js`' fallback for a room's name (Block 11): `roomName`, one copy
  (`ui/src/model/device.ts:129-131`);
- a rooms load answered for the Cube before (Block 15):
  dropped (`ui/app.js:954`);
- the certificate's line and the leaving dialog outside the guard (Block 15):
  no region by design (`tools/ui-test/test_parts_guard.py:34-37`);
- the analysis of the redraws: its two defects of Cube settings are tested
  (`tools/ui-test/test_cube_updates.py:66`, `:105`),
  its check that build and update agree was decided away (D124-A),
  and D122-D, Preact, made the rest of its proposals moot;
- the analysis of the room tile: D130, the guard types, is the guard's check 3
  (`test_parts_guard.py:22-23`).

AP UnsavedMarks:

- a write sent again under another user's sign-in (Block 3): "SignInResend:
  a write that met an expired session is not sent again after a sign-in (#353)";
- the leaving dialog with the chrome (Block 3):
  a region of its own, no part of the chrome (`docs/ui.md:4356-4359`);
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
  their users do not count (AP LooseEnds, D1; `docs/ui.md:304-305`);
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

From the second retirement, each plan's candidates weighed and found done,
by the pull requests named, or taken elsewhere:

- AP Packaging (13): the ruleset's Debian checks (All tests passed needs `deb`),
  the apt key, its secrets and Pages, the tap and its deploy key,
  the package's start and restart on a real box, Block 7 (AP AptUpdate, #128),
  Block 11's check after a release, the domain's verification,
  one install text for the page and the README, the hooks' tools (AP HookDeps,
  #181), the toolchain in the manifest, the build provenance,
  and a reflow warning;
  the Pi moved to the package is recorded by no tracked document,
  only reported done;
- AP HookDeps (6): both blocks (#181): the hooks' check for `curl` and `jq`,
  `Suggests:` in the package, the providers through an ACME client;
  roadmap item 7's tail; the install warning, roadmap item 12 (AuthWarning);
- AP SiteOnly (7): all nine blocks (#199, #214, #269, #280, #284, #299),
  as `GUIDELINES/project/CI.md` describes them, Block 2's check by a real run of
  2026-11-27;
- AP RoomApi (6): every block but 8 (#197 to #210), the `features` map,
  a queue command meeting `ErrBusy`, the pump's data race,
  the slow-scroll test's setup,
  `proxy_virtual` in the Cube's row (AP StoreRaise),
  the thermostats in a release;
- AP IntegrationUsers (7): Blocks 1 to 8 (#235 to #244, #322);
  the attach's key collection and the chain not reaching push subscriptions are
  AP IntegrationLeftovers' Blocks 3, 1 and 2;
  integration users on an open server (AP LooseEnds, D1);
  the owner's checks on the Pi, Home Assistant registered and seen on the LAN,
  a real Home Assistant's first call with it;
  two plain scripts declaring one name ("test(server/ui):
  Fail on a top-level name two scripts of a page declare"); the chat's D23,
  D29 and D32, built in AP StoreRaise's Blocks 3 and 4;
- AP StoreRaise (10): Blocks 1 to 5 (#321, #323, #335, #338, #339, #343),
  documented in `docs/store.md:705-715` and `:913-918`; two tests' faults fixed;
  a down part for every migration; root never opening the store;
  the title from `display_name`; `proxy_virtual`'s table gone;
- AP SignInResend (1): its one block (#353);
  the late `401` of an earlier sign-in, "fix(ui):
  A 401 of an earlier sign-in opens no second card,
  and a session a sign-in replaces is ended";
- AP LegacyLogs (11): Blocks 1 to 4, 6 to 14 (#286, #290, #291, #295, #303),
  Block 15 as AP RoomConfirm (#316),
  its docs corrections in `docs/cube-protocol.md`, T133's duty window,
  K7 (AP ClockWakeup, Block 1), K8, the found Cube in another network,
  the discovery test's ports, a test's count, the docs pull request #283,
  and roadmap item 12's stale threshold (above);
- AP RadioHealth (11): Blocks 1 to 12 and 14 (#309, #311 to #313, #315, #317,
  #318, #327, #328), the re-link's first run, the repairs' log line (#330),
  a test's flake under `-race`, the review's bug, the analyses' questions, the
  FrameType list, byte 4 after `r:`, D113 (#283) and D116 (#317);
- AP DeviceUnPairingFix (6): Blocks 1 to 3 (#300, #302),
  the shared addressee for room commands,
  D167 and D169-A's order (now RoomMajority.D9),
  the failed 0x23 of 2026-11-16 (AP FakeGroup, Block 4),
  `t:` and the factory reset;
- AP RoomConfirm (5): Blocks 1 to 3 (#316) and their hardware check by the L entry
  and the C line, LegacyLogs' Block 15, its overlap with RadioHealth's Block 8,
  and the suite CI has run since.

Weighed and left out, as no item:

- decisions taken and not asked back: AP UiParts D223 (its sites are above),
  D124-A; AP UnsavedMarks D24 (a room's form without an item in ☰)
  and "the changed meanwhile notice stays";
  AP FirstOwner D19 to D45, D33-A (the address table's rows by reading) and
  D35-B (what goes on behind a card);
  AP LogCursor D4-A, D7-A and D10-A, the last since reversed;
  AP LinkedRemoval's choices and a remade user's role (AccessEnds.D54-A);
  AP HookDeps D14-A and D15-A; and the eleven plans' other decisions,
  each in force as its blocks built it;
- documented and accepted:
  the window of an older version's process (`docs/store.md:1624-1628`);
  the address check's odd spellings, the same origin each (`docs/ui.md`,
  "as the browser reads it"); `state.device`'s two writers (`docs/ui.md:3417`);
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

From the retirement of AP SteadyTests, on 2026-12-10,
decided and not asked back, or kept in a document that stays:

- the notice of the changes not saved writes "6.5 °C" in German too (D112);
- no lighter trace for the nightly soak (D113-A);
- jobs queue where two branches are pushed together,
  at the account's 20 jobs at once (D95-A);
- AP EmulatorRuns' D5-A is not revisited:
  SystemUI's kill loop follows the host's load, and the AVD keeps 2 CPUs;
- a settings change refused with a `401` and reported "not sent"
  is not sent later (`docs/ui.md`);
- a pattern found in one test is looked for in the others,
  and its fix is a documented helper of the kit (`docs/testing.md`).
