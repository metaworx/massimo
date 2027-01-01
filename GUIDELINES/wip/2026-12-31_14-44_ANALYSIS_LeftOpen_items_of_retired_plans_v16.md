# ANALYSIS LeftOpen v16: what no plan took of what retired plans left open

This revision, of 2026-12-31,
is the fifteenth with one item more, OWN-29,
from the retirement of AP ProxyLimits.
The other items were not verified again.

The fifteenth revision, of 2026-12-30, with what 2026-12-31 added,
holds only what no plan took of what retired plans left open.
For the fourteenth revision, on 2026-12-25,
every item of the thirteenth was verified
against `main` and the released lines, by reading,
and the owner decided ("PLAN+ as recommended")
that the open code, document and test items go to four new plans
(AP ServerLeftovers, AP PageLeftovers, AP DocLeftovers, AP TestLeftovers,
each restating its items in its own words),
that some go to the roadmap,
and that some are done, obsolete or dropped.
The fifteenth replaces the fourteenth.
The fourteenth is removed on `maint/0.19`,
the lowest release line that carries it, in a change of its own;
until then it stays beside the later ones.

Changes against the fourteenth:

- RAD-8 is settled and dropped: the `f:` reply is captured.
- UI-13 left the roadmap's item 19, gone above `maint/0.19`:
  after two tests in old browsers it is in AP PageLeftovers' Block 12
  (PageLeftovers.D15-A).
- RAD-14 and RET-5 are new.
- Corrected: RAD-4's and PKG-1's roadmap items are written on `main`;
  CI-2's clause is in roadmap item 12;
  UI-10d's preview ids stay;
  the decisions of RAD-13, TST-8 and TST-11 are taken;
  RAD-8's line is written;
  AP HomePage's Block 8 is not built yet.

The other items were not verified again;
their line numbers are those of 2026-12-25.

Each remaining item has a label, in bold, that it keeps for good
and that is never used again,
so that a session can name one (the owner's decision of 2026-12-25).

The document began with two retirements.
On 2026-11-28 the owner retired AP UiParts, AP UnsavedMarks, AP LogCursor,
AP FirstOwner and AP LinkedRemoval,
and on 2026-11-29 eleven stale plans, among them AP Packaging, AP RoomApi,
AP LegacyLogs, AP RadioHealth and AP RoomConfirm.
Later retirements added to it,
among them AP SteadyTests, AP ClockWakeup and AP UiCleanup.

`ui/` stands for `internal/server/ui/`.

## The owner's checks by hand

For the session "Run Hardware/Owner tests" and the owner.
Nothing is sent to a real Cube without the owner's go.
"Roadmap" says whether `docs/roadmap.md` item 1 or 12 holds the check.

### A real Cube, with radio writes

- **OWN-1.** Two changes of the server not seen on a real Cube.
  From AP SteadyTests.
  Do: time two writes so that the second arrives
  while the first's re-read runs;
  and remove, place or move a device.
  Settles: the log shows all five re-reads, 15, 45, 105, 225 and 345 s
  after the write (`internal/server/followup.go:43`);
  and nothing is sent again to that room before the log's `structure` line,
  "done" or "not_confirmed" (`internal/server/structure.go:37`, `:191`).
  Roadmap: item 1, step 4, watches the re-reads and names neither.
- **OWN-3.** The original software through the proxy with `proxy_virtual` on,
  on the test Cube if possible.
  From AP RoomApi (RoomApi.D7-A).
  Do, from the original software with the option on: connect,
  send a setpoint, a programme and a configuration,
  move an RT into a room with a virtual WT, rename, write metadata.
  Settles: each works, and nothing reaches a device
  that it would not reach with the option off.
  Then the option defaults to on, a code change for a session.
  Today it is off by default (`docs/store.md:501`; `docs/proxy.md:219-220`).
  Roadmap: item 1, step 4, goes through the proxy and names no option.
- **OWN-4.** A boost from auto, and its return to auto.
  From AP RoomApi.
  Do: one room in auto, one boost, wait out the boost time.
  Settles: the devices show auto again.
  Today the one hardware run started from manual
  (`docs/cube-protocol.md:845-858`),
  and `docs/api-v1.md:6238` says "back to the mode they had".
  Roadmap: no.
- **OWN-14.** A WT's C line after a 0x12, its boost settings.
  From AP RoomConfirm.
  Do: change a WT's boost setting by one 0x12
  and read its C line at the next re-read.
  Settles: the new value is there;
  else the room's confirmation gives a false "not confirmed".
  Today `docs/cube-protocol.md:887` says "0x12 to a wall thermostat was not
  tried"; a 0x11 was.
  The hardware trial of AP HouseSettings, Block 3, is a chance.
  Roadmap: no.
- **OWN-16.** "Wake up" for a WT, a window contact and an eco button.
  From AP ClockWakeup.
  Do: wake each, then send something it would show.
  Settles: it takes it at once.
  Today the button is offered for every device type
  and no record shows the effect on these three.
  Roadmap: item 12 holds the window contact and the eco button;
  nothing holds the WT.
- **OWN-17.** Whether RTs in a room with a WT switch by their own clocks
  or follow the WT.
  From AP ClockWakeup.
  Do: a room with a WT and an RT in auto,
  their clocks apart if possible;
  watch whose switch time the RT follows.
  Settles: the open question in `docs/cube-protocol.md:1771-1774`.
  Do it with OWN-15.
  Roadmap: no.

### The spare or test Cube

- **OWN-11.** "Unlink all and re-link" on hardware.
  From AP RadioHealth.
  Do: on a room with partners, run the repair
  (about twice a re-link's duty cycle).
  Settles: it runs through and the partners set each other's setpoints again;
  then `untested` goes
  (`internal/server/repair_api.go:642`, `docs/api-v1.md:7303`).
  Roadmap: not by name.
- **OWN-12.** A removal through Massimo of a device with partners.
  From AP DeviceUnPairingFix.
  Done on 2026-12-10 for a device alone in its room;
  open for one with partners, whose unlink lines are still *unverified*
  (`docs/cube-protocol.md:1012-1030`).
  Do: remove, through Massimo, an RT that has partners in its room.
  Settles: it leaves the next greeting, no member is flagged
  and the device is factory-reset.
  Roadmap: item 1, step 3.
- **OWN-13.** A move through Massimo, what is left of it.
  From AP DeviceUnPairingFix.
  The C line and the room setpoint were seen on 2026-12-09.
  Open: a partner's wheel turn and a window contact
  after Massimo's own move,
  and whether a device's wakeup right after its room's
  keeps the room's wakeup for the others
  (*unverified*, `docs/cube-protocol.md:805-806`).
  Do: move a device through Massimo into a room with a partner
  and a window contact, turn the partner's wheel, open the window.
  Settles: the moved device follows both.
  Roadmap: item 1, step 3, holds the *unverified* mark.
- **OWN-18.** What a silent device costs "Set the clocks"
  while the Cube holds its state.
  From AP ClockWakeup.
  Do: pull one RT's batteries, no restart, "Set the clocks",
  and read the duty cycle before and after.
  Settles: the estimate of 1 point for an answering device and 3 for a silent
  one (`internal/server/cube_clock.go:117`, `clockEstimate`),
  and perhaps the unexplained second reading of +0
  (`docs/cube-protocol.md:595-602`).
  Roadmap: no.
- **RAD-4.** A room's re-link with a lasting link error.
  From AP RadioHealth.
  Do: on the spare Cube, run a room re-link on a room
  whose link error lasts, before any automatic re-link is planned.
  Settles: whether an automatic re-link is worth building.
  The one run, on the owner's Cube, mended the links
  but not a weak radio path (`docs/cube-protocol.md:1541-1548`).
  Roadmap: item 28, on `main`, holds the feature.
- **OWN-29.** A factory reset of a real Cube.
  From AP ProxyLimits.
  Never tried on one, neither through a reset window opened for a proxy client
  nor from Maintenance.
  Do: only on a Cube whose rooms, devices and programmes may be lost,
  after a backup: send it `a:` each of the two ways.
  Settles: what `a:` does in the Cube and whether it answers `A:`,
  on which the window closes and Massimo reports the reset accepted
  (the fake Cube answers it by assumption).
  Roadmap: no.

### A read only

- **OWN-6.** The three Pis' apt sources line.
  From AP Packaging.
  Do: on each Pi, look at the sources line;
  where it has the old address, run the edit of "Moving from the old address"
  (`packaging/README.md:763-781`) and `sudo apt update`.
  Settles: the line names `massimo.metaworx.ch/apt` and the suite is listed.
  A session could read the file over ssh, on the owner's word.
  Roadmap: no.
- **OWN-15.** The device clock estimate on real data.
  From AP ClockWakeup.
  Do: on a Cube whose devices are in auto, with programmes that switch,
  read the estimate after a day.
  Settles: estimates appear and agree with the clock a WT shows.
  Today the estimate is built
  (`internal/devclock/devclock.go`, `internal/server/device_clock.go`)
  and tested with the fake Cube and recorded states only.
  Putting devices into auto is a radio write.
  Roadmap: no.
- **RAD-2.** A window contact's raw entries, open and closed.
  From AP LegacyLogs.
  Do: collect a contact's raw L entries with the window open and closed.
  Settles: how its state bits read.
  Massimo reads bit 0x02 (`internal/protocol/cube/devicelist.go:101`);
  the original software counts bits 0 and 1 at 1 or 2 as open.
  Roadmap: no.
### A phone

The checks of the messages need a build made since #845,
in the app and in the phone's browser.
AP AppPages' round of phone checks could take OWN-19 to OWN-23.

- **OWN-19.** A long press on a message card.
  From AP UiCleanup (UiCleanup.D132-A).
  Do: hold a finger on a card, also one with a link.
  Settles: no system menu comes, a link keeps its menu;
  note whether text gets selected
  (`ui/src/shared/toastinput.ts:133-135`, `ui/style.css:303`).
  Roadmap: no.
- **OWN-20.** A long press on an icon-only button.
  From AP UiCleanup.
  Do: hold the button.
  Settles: the tooltip shows at 0.5 s, no system menu comes,
  and the release does not press
  (`ui/src/shared/tooltip.tsx:28-32`, `:56`).
  Roadmap: no.
- **OWN-21.** A swipe on a message card.
  From AP UiCleanup.
  Do: swipe a card to the right, past a third of its width and short of it.
  Settles: past a third it closes, short of it it springs back.
  Built by #813, tried with touch drags in the test browser only.
  Roadmap: no.
- **OWN-22.** A finger dragged on "Clear messages?"
  or on a scroll arrow of the open pile.
  From AP UiCleanup.
  Do: drag on the box's foot, on an arrow,
  and on the rows or title of a tall box.
  Settles: nothing behind scrolls;
  on the rows of a tall box the box's body scrolls, not the page.
  Roadmap: no.
- **OWN-23.** The help of the messages, by finger.
  From AP UiCleanup.
  Do: open the "?" of the pile's bar, scroll by finger,
  and where the box fills the window, tap its own "?".
  Settles: the text scrolls and the tap closes the box.
  Roadmap: no.
- **SI-2.** Chrome's back gesture on an Android phone, on a sign-in card.
  From AP SteadyTests.
  Do: on a sign-in card shown after a `401`, in the browser and in the app,
  use the back gesture.
  Settles: whether the card closes and opens again.
  Today no control dismisses a plain sign-in card
  (`ui/login.js`, about line 670);
  a card closed by script sends the held change,
  meets a `401` and opens again (`resumePushes`, `ui/app.js` `notSent`).
  Roadmap: no.

### A desktop browser other than Chromium, or with a touchpad

- **OWN-2.** The browser's prompt on leaving an unsaved form,
  in Chrome, Firefox and Safari (Safari needs a Mac).
  From AP UnsavedMarks.
  Do: change a field, do not save, close or reload the tab,
  then choose to stay.
  Settles: the prompt shows, and after "stay" the page says
  "Settings not saved" (`docs/ui.md:645`).
  Today the tests answer the event only
  (`ui/src/leaving/index.tsx:59-132`, `tools/ui-test/test_unsaved.py`).
  Roadmap: no; item 1, step 5, names no prompt.
- **OWN-25.** A wheel's bounce at the ends of the open pile.
  From AP UiCleanup.
  Do: with a touchpad or smooth wheel, wheel at both ends
  of a tall pile and of a low one.
  Settles: a tall pile bounces at both ends, a low one only past its foot.
  The tests send synthetic wheel events only.
  Roadmap: no.
- **OWN-26.** The open pile by keyboard in Firefox and Safari.
  From AP UiCleanup.
  Do: Tab and the arrow keys through the open pile.
  Settles: the focus stays on its control, visibly, as cards move.
  A browser without `moveBefore` takes another path
  (`ui/src/shared/toastinput.ts:63`, `toastgesture.ts:255`).
  A session could run the pile's tests in Playwright's Firefox and WebKit,
  if installed; the look stays the owner's.
  Roadmap: no.
- **OWN-27.** The help box and a box that Tab closes, by keyboard
  in Firefox and Safari.
  From AP UiCleanup.
  Do: scroll the help box by keyboard,
  and Tab past the last control of the help box
  and of a room tile's SET list, on into the browser's own controls.
  Settles: the body scrolls and each box closes.
  Roadmap: no.

### A screen reader

- **OWN-28.** What a screen reader says: TalkBack, NVDA, VoiceOver.
  From AP UiCleanup.
  Do: have it read the column of messages, a result line,
  a field's out-of-range limit,
  "Clear messages?" (also on the app's connect page),
  the heading list with a room tile's `h3` inside its button,
  and an icon button's `aria-description` (`ui/src/shared/icon.tsx:100-102`).
  Settles: each is said as the page means it;
  "Clear messages?" is not read as a new message.
  The tests read the attributes only.
  AP Dropdowns' open point 1 asks the same of its boxes: one sitting.
  Roadmap: no.

### A Mac

- **OWN-5.** The formula with `brew services` on a real Mac.
  From AP Packaging.
  Do: install from the tap, `brew services start massimo-alpha`.
  Settles: the page answers, also after a restart of the service
  and after an update.
  The Mac VM may serve, on the owner's word,
  though it is not the real Mac the check asks for.
  Roadmap: item 1, step 7.
- **OWN-8.** The rollback's store downgrade on macOS.
  From AP StoreRaise.
  **The check's own limit has passed:**
  it was due at the next raise of `min_reader` at the latest,
  migration 0202 raised it in v0.19.0-alpha.1,
  and no run on a Mac is recorded.
  Do: install a 0.19 or later build, `update -rollback` to a 0.18 build.
  Settles: the service stops, the store is downgraded with its copy written,
  and the older server starts
  (`cmd/massimo/update_store.go:43`, `cmd/massimo/update.go:329`).
  CI's macOS job rolls back without forcing a downgrade, by reading.
  The Mac VM may serve, on the owner's word.
  Roadmap: no.

### Errands and reading

- **PKG-1.** The SignPath Foundation application and the threads.
  From AP Packaging.
  Do: post a thread or two where MAX! users are
  (FHEM, LoxBerry, ioBroker, openHAB),
  then apply to SignPath under a name a search finds;
  some stars and links from outside help its "Reputation" field.
  Declined, or no answer after two months: Certum's open-source certificate.
  Settles: the application is in, or the reason it waits is noted.
  Nothing tracked records either.
  The roadmap's item 3, on `main`, carries the conditions.
- **PKG-2.** Read the privacy page's new paragraphs
  before a release carries them,
  which AP MobileApp's "Left open" also names.
  Settles: the owner has read them, in English and German
  (`packaging/site/privacy.html`).
  The plan's half of this label is under "For open plans".

## Tests seen failing once

- **TST-F.** For the session "Fix flaky tests", at a next sighting;
  nothing to plan until one comes back.
  All exist; none was run for this.
  Line numbers are those of 2026-12-25.
  - TST-2: `TestServeAnswersRequestInFlightAtStop`
    (`cmd/massimo/serve_stop_test.go:292`) got no answer once on macOS.
    It now waits for the server's signs and logs their times;
    the product's 5 s grace at stop still stands.
  - TST-3a: `test_the_choice_in_my_settings` (`test_icon_choice.py:127`),
    a menu click timed out beside a cross-compile;
    nothing since aims at that.
  - TST-3b: `test_the_session_end_forgets_system_info`
    (`test_maint_updates.py:1140`), failed in a run at load 60.
    Its weak spot is gone.
  - TST-3c: `test_leaving_with_a_changed_form_asks` (`test_unsaved.py:1087`),
    same run; its waits are scaled now, on `maint/0.17` not.
  - TST-3d: `test_users_on_an_open_server_list_an_integrations_users`
    (`test_ways.py:335`), same run; the waits are scaled.
  - TST-3e: `test_search_held_then_answered` (`test_discover.py`),
    now and then on its first pass at 1100-en.
    **The weak spot stands:** a fixed wait of 2.5 s before its last check
    (`:95-100`); waiting for the last read of System settings would replace it.
  - TST-4a: `test_revoke_ends_after_the_limit` (`test_users.py:1541-1542`),
    failed on a second local pass.
    **The weak spot stands:** the clock is installed and not paused,
    about 1 s of margin; `pause_clock` before the click would mend it.
  - TST-5: `test_the_start_reads_the_rooms_once`
    (`test_shell_updates.py:225`), not seen to fail.
    **The weak spot stands:** a server event across the reload adds a read.
  - TST-6: two tests.
    `test_the_card_empties_its_secrets_after_a_sign_in` (`test_login.py:902`):
    "the card opened again" not within 5 s, once in a soak;
    its cause may be gone.
    `test_a_desktop_keeps_the_focus_and_no_move`
    (`test_sign_in_updates.py:396`): page errors at load, once, no log.
  - TST-14: three tests failed once each at a load of about 25
    and passed on the retry:
    `test_refresh_now_after_a_late_poll[390-en-expired]`
    (`test_sign_out_late.py:391`),
    `test_a_change_the_sign_in_holds_is_sent_after_it[390-de-reload]`
    (`test_sign_in_resend.py:592`) and
    `test_a_mark_asks_whoever_makes_it_first[1100-en]`
    (`test_second_factor.py:1737`).
    No commit since aims at their cause.

  The UI test files are in `tools/ui-test/`.

## Open in the code

For a session; nobody has these yet.

- **RAD-14.** Late setpoints the server forgets.
  From AP ServerLeftovers (ServerLeftovers.D11-A).
  Late setpoints are forgotten at a restart,
  and the oldest past the cap of remembered writes:
  the room checks may then send to such a room again.
  Do: a plan of its own;
  it needs a rule for writes replaced without a log line.
  Settles: the room checks send nothing past a late setpoint,
  also after a restart and past the cap.
  Roadmap: no.
- **RET-5.** A decision cited without its plan.
  From AP RadioHealth; the decision is RadioHealth.D199-A,
  one lost room command, one extra write.
  AP MobileApp has a D199-A of its own.
  `internal/server/drift.go` and `internal/server/resend.go`,
  and `resend_test.go` beside them, cite it as "D199-A" in comments;
  the files' first comments name AP RadioHealth,
  and few of the citations do.
  Do: name the plan at those comments,
  and the same plan's other bare numbers there
  (D162-A, D188, D193-B, D203-A).
  Settles: each says which plan's D199-A it means.
  Roadmap: no.

## For open plans

- **PKG-2.** The site says little of the apps,
  and their listings name nothing of the site.
  From AP Packaging.
  For the session of AP MobileApp, at its next revision:
  its store blocks name no privacy page as the listings' policy,
  and the privacy page describes the apps' push as built,
  while the plan's push block is not.
  Nor does a store block name a line on the site for Google Play
  or the App Store (its documents block names store links in `README.md`),
  or the listings' other four languages:
  it asks for English and German at least,
  and the privacy page and the store texts have only those two.
  Done: the site has its Android line (`packaging/site/index.html:75-77`).
  Obsolete: `.well-known/` is on the app's host.

## Where the rest went

One line per label or group.
A title is given the first time.

Into AP ServerLeftovers, Blocks 1 to 6 in this order:

- STO-2, a Cube added or restored names nobody in `updated_by`.
- INT-1, an unreadable store ends a stream or ticket without a line;
  LOG-2, an unknown log level stored as info.
- LOG-3, a box that starts at 1970 gives its ring small ids.
- RAD-9, a late state event taken as the first report after a reset;
  RAD-10, the error watch forgets "has reported" at a restart.
- RAD-5, a repair's preview counts no wakeup.
- RAD-13, one silent device keeps the room checks off its room;
  narrower than the item asked:
  past an unconfirmed setpoint write the checks warn and send nothing,
  and only other late writes stop holding them off
  (ServerLeftovers.D8-D, D9-A, the owner's decisions).

Into AP PageLeftovers, Blocks 1 to 7 in this order:

- UI-6, a certificate reading clears the next user's flag.
- LOG-1, Older does not wait for a read on under way.
- UI-11, a failed hiding of the sign-ins' notice is not taken back.
- UI-8, a change in My settings overwritten by the preferences' answer,
  what is left of it.
- UI-15, a tooltip cannot be hovered.
- UI-9, an unread switch says nothing, what is left of it.
- UI-10c, `serverSkew` declared in the wrong `.d.ts`;
  UI-10d, two preview ids: they stay, since a UI test reads them;
  UI-10e, the leaving dialog's stale header comment;
  UI-12, `hideToast()` without a caller;
  UI-5, the virtual WT's address field indented.

Into AP PageLeftovers, Block 12, not built yet:

- UI-13, the oldest WebView the pages work in (UiCleanup.D132-A).
  It left roadmap item 19 with AP BrowserCheck (#925, #1011).
  Tested in old browsers on 2026-12-30 and 31:
  AP PageLeftovers, Analysis, "The oldest browser".
  PageLeftovers.D15-A: Chromium 105 is to be recorded as the oldest
  supported once a run confirms it, with no fallback code,
  and the warning says what will not work.

Into AP DocLeftovers:

- Block 1: UI-2, the OpenAPI `Budget` lacks `max_memory_slots`;
  RAD-3, the documents say 24 hours stale for both thermostats;
  STO-1, two texts keep `proxy_virtual` apart from the Cube's row;
  RAD-1, two findings missing from `docs/cube-protocol.md`;
  RAD-2's line in the open questions;
  STO-3, no word when the `massimo.db.before-*` copies may go;
  RET-1, `docs/proxy.md` waits for a retired plan;
  PKG-3, the release notes' install line;
  and RAD-8's line, written on 2026-12-30.
- Block 2: the roadmap changes below;
  RET-4, the upward merges' guard rule in no document;
  UI-3c, `apiUntil` beside `time.ts`, and UI-3f, the modal's shell,
  as lines of `docs/ui.md` that are stale;
  STO-4, the schema's other names without a home.
- Block 3: RET-2, decisions and test labels cited without their plan:
  the listed sites, and the same plans' other bare numbers
  in the files it edits, not every bare number on `main`.

Into AP TestLeftovers:

- Block 1: TST-10, a request helper fails a test from a started goroutine.
- Block 2: TST-11, five sites of the tests written by hand: four of them;
  `graceFromEachLoss` keeps its wait (TestLeftovers.D3-A).
- Block 3: TST-8, no test that a password is never a draft,
  held by the field's type and not by a UI test
  (TestLeftovers.D4-D);
  TST-9a, the channel's read after its own change;
  TST-9c, the log's "who" choice, what is left of it;
  TST-9d, every sign's `<symbol>`;
  TST-9e, the log routes' query parameters.
- Block 4: CI-1, the pipeline's site and verdict paths, what is left of it.
- Block 5: TST-13, headings in long languages and two states;
  TST-7, a wait that gives up does not say the last value.

Onto the roadmap, written by AP DocLeftovers' Block 2:

- item 3: PKG-1's conditions of the six packaging blocks;
- item 8: UI-7, a restore plan's notes English only;
- item 12: CI-2, the Debian jobs test packages they build themselves;
- item 20: RAD-7, protocol lines built outside `internal/protocol/cube`;
- new item 28, Repairs: RAD-11, no repair re-links one device;
  RAD-12, no repair sets an RT or WT to its room's state;
  RAD-4, the automatic re-link; RAD-6, the guided re-pair;
- new item 29: UI-4, a refused value outlines no field;
- new item 30, one help button and a part for a card's frame:
  UI-14, the tidying of card heads and help buttons;
- removed as answered: item 2, item 7's tail about the DNS hooks,
  and item 12's clause about the stale threshold,
  which was RET-3, roadmap entries the retired plans answer.

Into AP HomePage's Block 8, not built yet:

- UI-10b, `base()` writes the Cube path itself.

Done since:

- RAD-8, one bare `f:` read's reply: captured on 2026-12-30
  from one of the owner's Cubes, firmware 1.1.3, with no radio,
  and written into `docs/cube-protocol.md` (AP DocLeftovers, Block 1).
- UI-3c: "refactor(ui): The plain builders nobody calls are gone".
- UI-3f: "feat(ui): The owner restores a server backup from its card".
- UI-8's main part: "fix(ui): A change held at the sign-in gives way to a newer
  value and to 12 hours, and the page says so".
- UI-9's announcement and intervals: "fix(ui): The announcement, the intervals
  and the Limits card wait until their value is read".
- UI-14's defect, the two backup help buttons: #871.
- STO-5, `feat/apartments` and `restore.go`:
  the branch holds `main`'s fixes.
- CI-3, the emulator suite in one job: "ci(emulator): The Android emulator job
  runs its test classes in three parallel legs".
- TST-1, the stop test's 100 ms pause: "test(waits): The hand-written waits of
  the 0.17 line's tests go to the kit's Eventually, Within and Never".
- TST-4b, the leaving dialog's timed margin:
  "test(ui-test): The UI suite's waits follow UI_TEST_SCALE".
- TST-9b, a waiting rule sent after a sign-in: "fix(ui): A settings change the
  sign-in card holds is sent by the same user's next sign-in".
- CI-1's two tested paths: "test(packaging): What to test on a pull request,
  and a nightly pick whose listings fail, are tested" and
  "ci(packaging): The Tested status has one definition, in the library".
- OWN-10, how long a battery flag flickers: "docs(protocol): A battery flag
  flickers hourly and longer before it stays".
- The done half of OWN-12: recorded in `docs/cube-protocol.md`
  since 'fix(api): "Set the clocks" estimates a point per device that answers,
  three per silent one'.
- The done half of OWN-13: "docs(protocol): Moves on the test Cube,
  a device's own room, masters of 000000".

Obsolete:

- UI-1, the certificate line says "expired" before an ACME certificate:
  since "feat(serve): The server's port always speaks TLS, and plain HTTP is
  for loopback and trusted proxies", no page gets an answer with a zero end
  time.
- PKG-2's `.well-known/` for App Links: it is on the app's host.

Dropped at the owner's word:

- UI-3a, device type and identifiers drawn twice;
  UI-3b, a Cube's rooms read three ways;
  UI-3d, a room write's outcome worded in three places;
  UI-3e, a failed save's error not handed to its form's item;
  SI-1, a provider sign-in after a `401` with drafts kept:
  `docs/ui.md`'s "Known gaps" holds them.
- UI-10a, two parts look up message lines by id:
  UiParts.D223 decided it.
- SI-2's code part, the card reopening once dismissable:
  latent while the card cannot be dismissed.
- INT-2, no route test for the link route's `404`: a test of a race,
  of low value, and the store test exists.
- CI-4, the armv6 way without 32-bit ran only where forced:
  it waits for an event, and nothing is to build.
- CI-5, the macOS job cancelled twice:
  its limit was and is 30 minutes, so the guess was wrong.
- TST-12, two parsers for "Built by hand": both rules are documented.
- OWN-7, the store's raise timed on a Pi:
  it measures a raise that boxes have done.
- OWN-9, an idle RT's report at the decalcification hour or noon:
  the plan that raised it advised against running it.
- OWN-24, the × of a result line at 390 px:
  kept until a real phone shows a problem.

The thirteenth revision's section of points weighed and found settled
is not carried; it stays there, and in git.
