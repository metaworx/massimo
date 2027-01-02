# Testing the web UI (v1.78.0)

The kit of the web UI's tests comes first:
what a test does about the page's own reads and its stream,
with the helpers of `tools/ui-test/` for each (section 1),
and the guard of the page's parts (section 2).
Every suite of the project, the rules of a steady test and the kit by pattern
are the front page, [docs/testing.md](testing.md);
how the suite runs and what each test checks,
[tools/ui-test/README.md](../tools/ui-test/README.md).

Then, apart from the kit, the evaluation of 2026-11-06
of a Cypress suite for the web UI against the alternatives (sections 3 to 9):
what the Playwright smoke test covered then and what it could not do well,
what Cypress would give and what it would cost,
the other runners on the same footing,
how each would take a fixed set of screenshots,
a recommendation with the steps to get there,
and the questions left for the owner.
Of sections 3 to 9, what section 8 marks as done is in place
(the suite in pytest, run by CI); the rest is the evaluation as written.
Their figures were measured on 2026-11-06 on the development machine (WSL 2)
and on the CI runs of that day, unless a section says otherwise.

## 1. The page's own reads and its stream

### The kit's names

Every public function, class and fixture of the suite's two kit files,
`tools/ui-test/helpers.py` and `conftest.py`,
their public constants (names in capitals),
and the public methods of their classes (as `Class.method`),
a line each or several names to a line:
the name, what it is for,
and the title of its entry below where it has one.
Pytest's hooks (`pytest_*`) and names with a leading underscore are left out.
Before a test file or a helper writes something of its own,
it looks here ("The authors' rule", `docs/testing.md`):
the closest name is extended, not copied.
The idioms guard fails where a name has no line here or a line names one that is gone,
and says which line to add or remove (`tools/ui-test/idioms/kitindex_test.go`).

**helpers.py, the scale and the waits**

- `parse_scale`:
  the value of `UI_TEST_SCALE` as a number, 1 where it is empty.
  ("The scale")
- `scaled`:
  seconds times the scale.
  ("The scale")
- `scaled_ms`:
  seconds, scaled, in milliseconds, for a Playwright timeout.
  ("The scale")
- `look_ms`:
  the timeout of a Playwright call within a look of a wait.
- `LookThrew`:
  the error of a wait that looks again and gave up with its last look thrown.
- `looked`:
  one look of such a wait, its result or its error.
- `gave_up`:
  the `LookThrew` of a wait of a given name.
- `NotHeld`:
  what `wait_until` returns where it gave up, false, its `repr` the last value.
- `wait_until`:
  polls a page expression for a scaled time;
  one that gives up says the last value it saw.
- `settled`:
  looks until a condition holds of what it saw,
  without a page too (`None`), looks `every` so many seconds apart.
- `fixed_read`:
  waits until a control is read-only and returns its line.
  ("A setting read, not a control disabled")
- `pause_clock`:
  Playwright's clock paused at the page's now plus a few milliseconds.
- `scroll_settled`:
  waits until the page has not scrolled for ten animation frames.
- `scrolled_to`:
  scrolls to a position at once and waits until the page rests there.
- `scroll_at_rest`:
  `scroll_settled` for a page whose clock is paused:
  waits until four looks 100 ms apart at the page's scroll, or a scroller's, agree.
- `animations_done`:
  waits until the transitions and animations under an element have ended,
  before a test reads the style a change leads to;
  those of what `but` names are not waited for.
  ("A style read after a change")
- `hold_transitions`, `transitions_at`:
  hold the transitions that start under an element where they start, and put
  them at a fraction of their time, so that what follows a moving thing is read
  in the middle of its move, with no real time counting.
  ("A style read after a change")
- `toasts_placed`:
  waits until every message at the page's foot is drawn and placed
  and the column's transitions and animations have ended
  (the time line's, which starts anew at each tick, are not waited for),
  before a test reads a card's box or colour, its rendered text,
  or whether it shows;
  on a page whose clock is paused too, and on one without the column.
  ("axe, with a message on the page", "A message's words, not its rendered text")
- `toasts_at_rest`:
  waits until the messages are placed (`toasts_placed`), nothing moves
  and none is guarded or shielded: the store's own state, never slept.
  ("axe, with a message on the page")
- `axe_results`:
  runs axe-core once the messages at the foot are at rest,
  with their times held meanwhile:
  the one way a test runs axe (the idioms guard counts `Axe()` in a test file).
  ("axe, with a message on the page")
- `ApiReads`:
  the page's requests to the server that have no answer yet.
- `api_reads`:
  the `ApiReads` of a page.
- `page_defaults`:
  the defaults every page of a context gets, popups among them.
- `control`:
  asks the fake Cube's control, such as its radio budget or a dropped connection.
- `budget_of`:
  the fake Cube reports a share of its radio budget used, and the server has read it.
- `plan_of`:
  a stubbed plan of a settings run for some rooms.
- `run_of`:
  a stubbed settings run of some rooms in a state.
- `focus_awaited`:
  the focus on an element that matches a selector, waited for.
- `run_over`:
  no settings run of a Cube goes; one left is aborted and waited for.
- `stream_event`:
  an event dispatched on the page's open stream as the server would send it.
- `reread`:
  an event of a Cube's values, and the read it asks, waited for.
- `answered`:
  waits until the page's reads have all answered and none starts.
  ("The page's reads all answered")
- `load_cubes`:
  a load of the Cubes' list as the poll makes it.
- `scroll_width`:
  the page's width with what sticks out of it.
- `named_buttons`:
  every button of the page has an accessible name.
- `ax_name`:
  the accessible name Chromium gives an element, as a screen reader is told it,
  its accessible description, or whether the tree leaves it out (`what`:
  `"description"`, `"ignored"`).
- `lacking_tooltip`:
  the icon-only buttons and summaries the page shows now, each with the page's
  tooltip (`data-tip`), a name and no `title`, and what is wrong with any that has not
  ("The tooltip of an icon-only button").
- `heading_levels`:
  the headings the page shows now, each of its kind of title by the headers'
  model (the product's, a page's, a card's, a group's, a caption), with what is wrong
  with a title that is not the element of its level, a heading of no level of
  the model, and a level skipped in the page's outline or a dialog's
  ("The levels of the page's headings").
- `found_text`:
  the text of the found-Cubes line in a language.
- `open_found`:
  opens the Cubes' fold of what was found on the network.
- `update_json`:
  the answer of `GET /api/v1/update` with the update helper in a given state.
- `used_ticket_first`:
  a route handler that gives the first ticket request a used ticket.
- `hold`:
  holds the requests of a method to a pattern until the test lets them go.
  ("The page's read after one of its own", "A held write")
- `unhold`:
  the cleanup of a route that holds writes.
  ("A held write")
- `wait_held`:
  waits until a number of requests are held.
  ("The request itself")
- `sent_requests`:
  the page's requests of a method that match a pattern.
  ("The request itself")
- `stream_tickets`:
  the stream tickets the page asks for from now on.
  ("The page's start after a sign-in")
- `started_again`:
  waits until the page's start after a sign-in is over.
  ("The page's start after a sign-in")
- `taken`:
  the response a block's action brings, waited for.
  ("The answer taken")
- `request_taken`:
  `taken` for the page's request of a method whose URL ends with a path.

**helpers.py, a held request let go**

- `page_limit`:
  how long the page waits for a request's answer before it gives up.
- `released`:
  lets a held request go and waits until the page has taken it.
  ("A held request let go")
- `answer_all`:
  every held write answered with a stub,
  and a sign of the page that it took them awaited where wanted.
  ("The near-copies of helpers")
- `PollHold`:
  the page's poll as `held_poll` holds it.
  ("The poll held")
- `held_poll`:
  the page's poll held for a with block.
  ("The poll held")

**helpers.py, a write taken and the read after it refused**

- `refuse_the_read`:
  refuses the page's reads of a path with a 503 that says words,
  all of them or the first few,
  for the read after a write that went through.
- `assert_saved_but_not_read`:
  the line says the change's text,
  then that the list cannot be loaded and why, as a success;
  the line by its id, or by its selector where it has none.
- `capability_switch`:
  a capability's switch in a role's panel or an integration's maximum,
  by its key.
- `DRAWN_FROM`, `drawn_from`:
  the values of a field in the objects the page's parts are drawn from,
  a store's entries among them,
  for what the page holds of an answer and no element says.

**helpers.py, a timed state held**

- `held_timers`:
  the page's timed states held for a with block.
  ("A timed state held")
- `start_pushed`:
  whether the server holds the settings the page pushed.
  ("Whether the server holds the user's settings")
- `pushes_done`:
  waits until no push of the settings waits or is under way.

**helpers.py, the stream held**

- `held_stream`:
  the server's events held at the page's listeners for a with block.
  ("The stream held")

**helpers.py, what the page reads and what its stream brings**

- `report_to`:
  has `safe_route` add what a route handler raised to a list.
- `report`:
  a route handler's problem, for the guard.
- `safe_route`:
  `page.route` with a handler that lets a request go on its failure.
  ("One safe route")
- `Refusal`:
  a route that answers the next `armed` requests of a method to a pattern with
  an error status (401 by default), the others going to the server: a write
  the server does not take, and the one after it that it does.
  ("A save the server does not take")
- `stub_for_life`:
  a pattern answered for the page's whole life, its route never removed.
  ("A stub for the page's whole life")
- `route_matches`:
  whether a route's pattern matches a URL.
- `configured_only`:
  the Cubes' list without the Cubes found on the network.
- `found_only`:
  the Cubes' list with the found Cubes alone.
- `Reads`:
  the page's own reads answered with the server's data as the test changes it.
  ("The page's reads answered")
- `reads_of`:
  the `Reads` of a page, made at the first call.
  ("The page's reads answered")
- `Stream`:
  the page's event stream as the page took it.
  ("The stream watched")
- `describe_event`:
  an event of the stream in a few words.
- `wait_log_live`:
  waits until the log takes the stream's state events.
  ("The log live")
- `no_lines`:
  a page of the log without a line.
- `isolate_log`:
  has the log hold the test's own lines alone.
  ("A log of the test's own lines")
- `own_id`:
  an id of the test's own, new at each call.
  ("An id of the test's own")
- `undo`:
  a cleanup's step, naming what it undoes.
- `cleanup`:
  runs every step of a cleanup in turn and reports each failure.
- `busy_state`:
  a button's disabled, turning and busy state.
- `assert_busy`:
  the button is off, turns and is `aria-busy`.
- `css_hidden`:
  whether the page's style hides an element.
- `grant_clipboard`:
  the page's origin may read and write the clipboard.
  ("A copy checked")
- `copies`:
  the shared Copy with its icon, checked;
  with `keeps_text` a text that keeps its own text as its accessible name
  (the connect page's fingerprints, named by their tooltip).
  ("A copy checked")
- `icon_after_last_line`:
  whether the copy icon follows the text's last line.
  ("A copy checked")
- `look_at_cube`:
  a look at a Cube as a card's row makes it: the Cube seen last (`seeCube`),
  its card opened and brought into view.
- `pick_page_cube`:
  Cube settings' choice in the title row opened and a Cube chosen.
- `search_for_cubes`, `search_done`, `SEARCH_BUTTON`:
  System settings → Cubes' button **Search for new Cubes…** pressed,
  and the wait until the search is over.
- `key_of`, `make_apartment`, `apartment_with_rooms`:
  an apartment key of the case's own (the cases of a file share one server),
  an apartment made by the API and removed once the pages are closed,
  and one that holds every room of the set's Cube (its key, uid and those rooms).
- `GuestSet`, `GuestSet.stay`, `GuestSet.uid`, `GuestSet.page`:
  what a test of a user limited to apartments starts from:
  apartments, each with a room of the set's Cube,
  and a guest (or a user of the role given);
  a stay of it in one of them, by its number, that apartment's uid,
  and the user's own page, signed in, its start over.
- `Stay`, `Stay.end`, `Stay.remove`, `Stay.run`:
  a user's stay in an apartment, written to the set's store;
  ended in the past, taken away again, and the statement that writes there.
- `GUEST_PASSWORD`, `guest_session`:
  the password of a guest the test makes, and a session of such a user by it.
- `LONG_AGO`, `LONG_OVER`:
  the start and the end of a stay long over, local times of an apartment.
- `APARTMENT_ITEM`, `CUBES_ITEM`:
  the selectors of the apartments' choice's entries,
  an apartment's by its value and the one that leads back to the Cubes.
- `apartment_item`, `choose_apartment`, `show_cubes`, `apartment_tile`:
  the apartments' choice's entry of an apartment by its uid;
  the apartment chosen, as a user does, once the choice lists it,
  with the page showing its rooms;
  the way back to the Cubes' cards by the choice's first entry;
  a room's tile in the apartment's view by the room's uid (its `data-id` there).
- `dots_button`:
  the button ⋯ of a row, or of what else has one such menu;
  with `own`, of the menu of the element itself, in its head or directly in it,
  where it holds others (a panel's head and its rows').
- `choose_dots`:
  opens a ⋯ menu and chooses an item of it; with `own`, as `dots_button`'s.
- `confirm_settled`:
  answers a form's question Yes and waits until the question is gone,
  which is when the form has taken what it sent as its own;
  a choice made after the result line but before that is dropped.
- `card_dots`:
  the button ⋯ in the head of a section card, by the card's id;
  with an item's selector, the menu opened first and the item chosen
  (Add a user…, Add a role…, Add a provider…, Look again).
- `question_box`:
  the question open, the floating box of the shared parts.
- `open_main_menu`:
  the main menu opened, as a user does.
- `press_watched`:
  presses a key and watches what the page does with it.
- `press_prevented`:
  presses a key and says whether the page prevented it.
- `open_by_key`:
  a menu opened by a key.
- `click_aside`:
  a click in the page's margin.
- `open_personal_page`:
  the personal page, opened from the main menu.
- `sign_out`:
  sign out at the top of the personal page.
- `controls_reached`:
  the sign-in card showing all it holds.
- `assert_login_card_centred`:
  the sign-in card is in the middle of the window.
- `same_box`:
  the sign-in card is where it was and as tall.
- `centred_across`:
  the card is in the middle across a measure.
- `assert_login_card_placed`:
  the sign-in card is where the signed-out page places it.
- `assert_login_row`:
  the sign-in card's row is on one line.
- `stub_me`:
  the page signed in with given capabilities.
- `show_view`:
  a view of the main area, opened as a user opens it.
- `show_view_again`:
  the view shown already, shown again by the page's own call, no click.
  ("A view shown again, without a click")
- `open_cube_panel`:
  System settings, Cubes, with the fake Cube's panel open.

**helpers.py, the same element**

- `mark`:
  marks the element of each selector.
  ("The same element")
- `replaced`:
  the selectors whose element is not the marked one.
  ("The same element")
- `same_and_open`:
  whether a fold is the marked element and open.
  ("The same element")
- `focus_in_turn`:
  clicks an element and reports whether focus went in turn.
  ("The same element")
- `frames`:
  two frames and a task, for a part drawn again.
  ("The same element")

**helpers.py, a value typed and committed**

- `commit_field`:
  types a value into a field and commits it once.
  ("A value typed and committed once")

**helpers.py, the sliding switch**

- `slide_choice`:
  the option of a sliding switch (`ui/src/shared/slide.tsx`) tapped,
  and the value chosen.
- `slide_look`:
  a sliding switch as it is drawn:
  whether its filled part is measured and glides,
  how far that part is from the chosen label,
  the labels not whole and the rows they take.

**helpers.py, the bubble**

- `bubble`:
  the page's bubble while it shows.
- `bubble_at`:
  where the bubble saying a text shows against an element
  (`under a modal dialog, outside it` where the top layer hides it,
  or the password's dialog, which is modal without it, lies over it).
- `wait_bubble_at`:
  waits until the bubble says a text above or below an element,
  and, while a modal dialog is open, inside it.
- `wait_bubble_foot`:
  waits until the bubble says a text at its foot.

**helpers.py, the tooltip**

- `tooltip`:
  the page's tooltip while it shows (`shared/tooltip.tsx`).
- `tooltip_at`:
  where the tooltip shows against an element, "above" or "below" it
  (inside the window, centred on it where the window lets it, in its modal dialog),
  its text the element's `data-tip`.
- `tip_of`:
  the text of an element's tooltip, its `data-tip`.

**helpers.py, one moment**

- `HEAD_ROW`, `ends_by_menu`:
  a head row (a panel's, a Cube's, a device's) against its ⋯:
  nothing of it over ⋯,
  its badges beside ⋯ or under it and ending where it does.
- `boxes`:
  the boxes of several targets read at one moment.
  ("One moment for several boxes")
- `assert_over_rooms`:
  a notice at the top of the page lies over the first room,
  the two boxes read at one moment and looked at until they hold.
  ("One moment for several boxes")

**helpers.py, a fold**

- `toggle_fold`:
  a fold opened or closed by its summary, its toggle event taken.
  ("A fold opened")
- `open_fold`:
  a fold open.
  ("A fold opened")
- `close_fold`:
  a fold closed.
  ("A fold opened")
- `open_details`:
  a `<details>` of a locator opened by its summary.
- `open_system_panel`:
  System settings shown and a panel of its lists open, a user's, a role's,
  a provider's or an integration's.

**helpers.py, the page's start**

- `wait_started`:
  waits until the page's start is over.
  ("The page's start")
- `wait_rooms`:
  waits until the page shows its room tiles.
  ("The page's start")
- `burst_in`:
  waits until the stream just opened has brought its states.
  ("The page's start")
- `message_line`:
  the text of the page's message line, empty while it is hidden.
  ("A save the server does not take")

**helpers.py, the sign-in**

- `fresh`:
  a browser context of its own with the token and nothing else.
- `rule_row`:
  the row of a kind's rule on Notifications.
- `sign_in`:
  the card's sign-in by password or key, the one way a test signs in,
  with the wait the test needs after it.
  ("The sign-in")
- `HIDE_PAGE`:
  the script that hides the page as a tab gone to the background does,
  and takes the pretence back.
  ("The sign-in")
- `expire`:
  the session taken as expired, the sign-in asked for.
  ("The sign-in")
- `sign_out_asked`:
  sign out, through the leaving dialog where a form has changes.
  ("The sign-in")
- `sign_off`:
  the session ended by a sign-out or as expired, then the operator signed in.
  ("The sign-in")
- `sessions_of`:
  the ids of a user's live sessions at the server.
  ("The sign-in")
- `DIALOG_OPEN`:
  the page script that says the sign-in card is open.
  ("The helpers the test files shared")
- `LEAVING_DIALOG`:
  the selector of the leaving dialog.
  ("The helpers the test files shared")

**helpers.py, the users and keys a test makes**

- `password_user`:
  a user made anew with a password and no second factor, of version 1 until
  its first sign-in.
- `remove_user`:
  a user the test made, gone again.
  ("The near-copies of helpers")
- `remove_role`:
  a role the test made, gone again.
- `revoke_keys`:
  the operator's API keys with a label, or labelled with a prefix, revoked.
  ("The near-copies of helpers")

**helpers.py, a second factor**

- `FACTOR_PASSWORD`:
  the password of the users a test gives a second factor.
- `totp_code`:
  the code an authenticator app shows for a secret, now or steps from now.
- `wrong_totp`:
  six digits the server does not take now.
- `factor_user`:
  a user made anew with a second factor, its secret and recovery codes.
- `opaque_factor_user`:
  `factor_user`, its password then of version 2 (the app's proof needs it),
  the factor's current code spent.
- `confirm_factor`:
  the first code of a secret a session asked for, the step before now's, sent
  again once with a new code where a step passed meanwhile (a 403): the retry
  of `enrol_factor`, for a test that sends the code itself.
- `enrol_factor`:
  a user's second factor turned on through its session, with the step retry
  (`confirm_factor`).
- `code_user`:
  a user made anew with a one-time code in place of a password, and the code.
- `code_factor_user`:
  `code_user` with a second factor on too (AP AppPages, Block 13 (D25-A)): its
  secret, its recovery codes, the session it holds and its current one-time code.
- `one_time_code_for`:
  a one-time code the owner makes for a user (Prepare 2FA…, by the API: a
  signed-in person's to make, not a key's), the user's password and sessions
  kept; with `reset`, the user's second factor reset and the code the reset gives.
- `new_code_shown`:
  the next one-time code a page shows once, read and marked kept.
- `open_add_user`:
  Add a user… chosen in the Users card's ⋯, and **Password** chosen in "Signs
  in with" (the select starts at One-time code where the page is signed in
  with a session).
- `fill_pair`:
  a new password's pair filled with one value, the field and, where it is
  shown, its repetition (`<id>-again`).

**helpers.py, the password asked again**

- `assert_password_kept`:
  the dialog's field after a wrong password, or the one whose code's step
  ended: kept, masked, selected, its eye (where the page has one) offering to
  show it, the next key replacing it.
- `proofs_of`:
  the requests a page sends to a path with the password's proof.
- `answer_ask`:
  answers the password dialog for a user.
- `ask_from`:
  opens the password dialog from a control of the page's own and waits until it is open,
  its field visible and the form's late focus landed.
  ("The password dialog settled")

**helpers.py, a page of its own**

- `me_route`:
  `GET /api/v1/me` answered by a function.
  ("The near-copies of helpers")
- `own_page`:
  the one starter of a page of its own, bare or loaded,
  with who is in stubbed, in the app, under the clock,
  the owner's key or another as its token (`owner_page`),
  the app's bridge and a Connect page's (`server_page`).
  ("The near-copies of helpers")
- `stub_creation`:
  the first owner's creation stubbed in the page.
  ("The near-copies of helpers")

**helpers.py, the page set up, a request told**

- `expert`:
  expert mode for this page alone.
  ("The near-copies of helpers")
- `is_read`:
  a test of a request by the end of its path, for `expect_request`.
  ("The near-copies of helpers")

**helpers.py, the repairs' routes**

- `repair_nothing`:
  the preview of a repair with nothing to send.
- `RepairStub`:
  the repairs' routes.
  ("The repairs' routes")
- `LifeStub`:
  the device lives' radio routes, restore and replace,
  answered as `RepairStub` answers a repair's.
  ("The repairs' routes")
- `life_candidate`:
  a life a device may replace, as `GET …/predecessors` lists it, with its state.
- `LivesStub`:
  a device's lives and the lives it may replace, `GET …/lives` and `GET …/predecessors`,
  answered from the test's lists, with the paths of the reads kept in `asked`.
  It is no `RepairStub`: that one answers a radio route's preview and run
  under one pattern, by the route's last part,
  and these two are lists of a device that a test changes between its steps.
- `LivesStub.answer`:
  the route of the two reads.
- `LivesStub.close`:
  the route answered by the server again.
- `stub_unstored_detail`:
  GET of the detail of a device only a test's stub names,
  answered 200 with no life, as for a device whose life the store does not keep yet;
  the server's own 404 would be written to the console, which the guard fails,
  and the card's life prompts and a row's menu read it.
  No existing helper could be extended:
  `stub_for_life` answers every method, and this one passes the others on.
- `stub_life_detail`:
  a device's detail answered with its life changed (`restorable`, a uuid)
  or taken away (`lost`), the page reading it again.
  `stub_for_life` could not be extended for it:
  it answers a fixed text, and this keeps the rest of the server's own detail,
  which it fetches and changes.

**helpers.py, a state event per device**

- `state_events`:
  a state event per device, as the stream sends them.

**helpers.py, the log's own lines**

- `log_event`:
  the log's event number n, a hello of the Cube unless told otherwise,
  with the fields the keywords give.
- `log_lines`:
  the test's lines, oldest first.
- `StubLog`:
  answers the log's reads from the test's lines.
- `stub_log_command`:
  the test's command's detail.

**helpers.py, the log's open alerts**

- `alerts_after`:
  the page's reads of the log's alerts after a floor.
- `AlertsStub`:
  the log's alerts and their settling answered.
  ("The log's open alerts answered")

**helpers.py, the first owner's card**

- `OPEN_SERVER`:
  who is in on an open server that still asks for its first owner.
  ("The helpers the test files shared")
- `IN_FIELD`:
  the page script that says whether the focus is in a field.
  ("The helpers the test files shared")
- `OWNER_APP`:
  the login status of the app's bridge on a server that asks for the first owner.
  ("The helpers the test files shared")
- `buttons_wrapped`:
  the first owner's buttons whose text takes more than one line.
  ("The helpers the test files shared")
- `requests_noted`:
  the requests of a method to a path, as `own_page` noted them.
  ("The helpers the test files shared")
- `owner_card`:
  the card open with the first owner's form.
  ("The helpers the test files shared")
- `card_turned`:
  the card turned to the sign-in, the password's way and its form.
  ("The helpers the test files shared")
- `each_language`:
  a check run with each of four languages chosen in the card.
  ("The helpers the test files shared")
- `dice_pressed`:
  the dice beside the first owner's password pressed.
  ("The helpers the test files shared")
- `mismatch_said_once`:
  a submit whose two passwords differ has said so once.
  ("The helpers the test files shared")

**helpers.py, the integrations the pages show**

- `menu_mark`:
  the tone of ☰'s mark, empty for none.
  ("The helpers the test files shared")
- `stub_integrations`:
  the integrations' routes answered with a request and an integration.
  ("The helpers the test files shared")
- `ON_BEHALF_HEADER`:
  the header an integration sends for the user it acts for.
  ("The helpers the test files shared")
- `GUARD_IG`:
  the uuid of the guard's integration.
  ("The helpers the test files shared")
- `GUARD_REQ`:
  the uuid of the guard's integration request.
  ("The helpers the test files shared")
- `IG_STUB`:
  the guard's integration as the list gives it.
  ("The helpers the test files shared")
- `REQ_STUB`:
  the guard's integration request as the list gives it.
  ("The helpers the test files shared")
- `IG_USER`:
  the integration's user the guard's integration has.
  ("The helpers the test files shared")
- `INTEGRATION_UUID`:
  the uuid of the integration the Users tests stub.
  ("The helpers the test files shared")
- `PHONE_USER`:
  the name of an integration's user behind a phone.
  ("The helpers the test files shared")
- `INTEGRATION_USERS`:
  the users an integration has, as the Users list gives them.
  ("The helpers the test files shared")
- `stub_integration_users`:
  the sessions, keys and identities of those users answered with none,
  for the page's whole life.
  ("A stub for the page's whole life")

**helpers.py, a heating unit's source**

- `FakeUnitSource`:
  an integration's side of its heating units, with its own key.
  ("A heating unit's source")
- `FakeUnitSource.call`:
  a request of the source's own.
  ("A heating unit's source")
- `FakeUnitSource.put`:
  puts a unit, its description and its state, and returns its id.
  ("A heating unit's source")
- `FakeUnitSource.patch`:
  a state patch; a `None` takes a value back.
  ("A heating unit's source")
- `FakeUnitSource.delete`:
  removes a unit.
  ("A heating unit's source")
- `FakeUnitSource.source_keys`:
  the source's keys of its units.
  ("A heating unit's source")
- `FakeUnitSource.delete_units`:
  removes every unit of the source's.
  ("A heating unit's source")
- `FakeUnitSource.expect_refusal`:
  said before the server is made to shut the source out.
  ("A heating unit's source")
- `FakeUnitSource.connect`:
  opens the units' stream, anew where it has ended,
  and starts the signs of life.
  ("A heating unit's source")
- `FakeUnitSource.silence`:
  no request any more, the stream left open.
  ("A heating unit's source")
- `FakeUnitSource.drop`:
  closes the stream and makes no request any more.
  ("A heating unit's source")
- `FakeUnitSource.command`:
  the next command the stream brought.
  ("A heating unit's source")
- `FakeUnitSource.confirm`:
  confirms a command as done or refused.
  ("A heating unit's source")
- `FakeUnitSource.close`:
  removes the units, drops the stream, raises what its threads met.
  ("A heating unit's source")
- `UNIT_DESCRIPTION`:
  the description `put` takes where the test gives none.
  ("A heating unit's source")
- `UNIT_VALUES`:
  its values.
  ("A heating unit's source")
- `UNIT_BEAT_SECONDS`:
  the seconds between the source's signs of life.
  ("A heating unit's source")

**helpers.py, a setting saved, a list's rows**

- `saved_line`:
  the line of a save, naming a value as its list names it.
  ("The helpers the test files shared")
- `row_top`:
  the top of a list's row from the page's top,
  first measured after `answered(page)` where a later measure is compared with it.
  ("The helpers the test files shared"; "The page's reads all answered")
- `settings_change`:
  a match of `Stream.wait` for the change event of a PUT of the settings.
  ("The helpers the test files shared")
- `switch_off_asks`:
  a switch saved at once that asks before it turns off, from on to off and back:
  the question and its text, Cancel, the keyboard (Space, Tab to Yes, Enter),
  the PUT bodies and the lines of a save (the proxy's two switches,
  `test_proxy_switch.py`).
  ("The helpers the test files shared")

**helpers.py, the log's open alerts' route**

- `alerts_route`:
  the log's open alerts answered as the test says at each request.
  ("The helpers the test files shared")

**helpers.py, the reported devices of the batteries**

- `ROOMS_ANY`:
  the page's read of a Cube's rooms.
  ("The helpers the test files shared")
- `Device`:
  a reported thermostat of the rooms, its level and flag told by the test.
  ("The helpers the test files shared")

**helpers.py, the notifications' page**

- `FAKE_PUSH`:
  the init script that gives the page a push service.
  ("The helpers the test files shared")
- `reload_with`:
  the page loaded again with an init script before its own.
  ("The helpers the test files shared")
- `WINDOW_ROW`:
  the selector of the window rule's number field.
  ("The helpers the test files shared")
- `notify_shown`:
  Notifications shown, its rules and devices read.
  ("The helpers the test files shared")
- `STALE_ROW`:
  the selector of the device_stale rule's switch.
  ("The helpers the test files shared")
- `notify_puts`:
  the page's PATCHes of the notify preference from now on.
  ("The helpers the test files shared")
- `flip_stale`:
  the device_stale rule's switch flipped without the click's waits.
  ("The helpers the test files shared")

**helpers.py, the OIDC provider**

- `OIDC_CLIENT_ID`:
  the client id the fake provider takes.
  ("The helpers the test files shared")
- `OIDC_SECRET`:
  the client secret the fake provider takes.
  ("The helpers the test files shared")
- `FakeProvider`:
  an OIDC provider that signs in whoever comes.
  ("The helpers the test files shared")
- `back_at_page`:
  whether a navigation is the page's again, back from a sign-in provider.

**helpers.py, the password's eye and reopened card**

- `EYE_STATE`:
  the page script that reads an eye and its field's state.
  ("The helpers the test files shared")
- `eye_of`:
  the eye of a password field.
  ("The helpers the test files shared")
- `say_reveal`:
  `/healthz` answers `password_reveal` as the server's setting would.
  ("The helpers the test files shared")
- `reopen`:
  the sign-in card closed and opened anew, as a later refusal opens it.
  ("The helpers the test files shared")

**helpers.py, the password's rule**

- `PASSWORD_CASES`:
  the path of the password rule's test cases.
  ("The helpers the test files shared")
- `WATCH_LINE`:
  the page script that watches the line under a field.
  ("The helpers the test files shared")
- `SAME_LINE`:
  the page script that says two fields share one line.
  ("The helpers the test files shared")
- `rule_line`:
  what the line under a password field shows.
  ("The helpers the test files shared")
- `STUB_REGISTER`:
  the page script that stubs the password's registration.
  ("The helpers the test files shared")
- `REAL_REGISTER`:
  the page script that puts the real registration back.
  ("The helpers the test files shared")
- `user_writes`:
  the requests other than GET the page sends to the users from now on.
  ("The helpers the test files shared")

**helpers.py, the reboot and restart pages**

- `REBOOT_AVAILABLE`:
  the answer for a reboot that is available.
  ("The helpers the test files shared")
- `iso_in`:
  the time some seconds from now, as the server writes it.
  ("The helpers the test files shared")
- `RebootStub`:
  the reboot's route: a GET answered, a POST or a DELETE kept.
  ("The helpers the test files shared")
- `reboot_text`:
  the text of the Reboot card.
  ("The helpers the test files shared")
- `RESTART_AVAILABLE`:
  the answer for a restart that is available.
  ("The helpers the test files shared")
- `RESTART_BLOCKED`:
  the answer for a server no service manager would start again.
  ("The helpers the test files shared")
- `stub_restart`:
  `GET /api/v1/restart` answered (a text, or a function that gives one),
  a POST counted and answered 202.
  ("The helpers the test files shared")
- `settings_read`:
  a `settings_read` event at a level, as the stream brings it.
  ("The helpers the test files shared")
- `RESTART_UNPARSED`:
  the answer for an environment file that does not parse.
  ("The helpers the test files shared")

**helpers.py, a room's problems on its tile head**

- `open_problem_list`:
  the tile head's problem list opened, again where a redraw closed it.
  ("The helpers the test files shared")
- `change_room`:
  a change of the rooms read that applies a function to one room.
  ("The helpers the test files shared")
- `sign_icons`:
  the icons of a problems' summary, each by its symbols.
  ("The helpers the test files shared")
- `cube_problem_icons`:
  the icons of the Cube problems' pill, each by its symbols.
  ("The helpers the test files shared")
- `cubes_restored`:
  the server's own list of Cubes again, after a stubbed one.
  ("The helpers the test files shared")
- `bridge_calls`:
  the calls the page made to the app's bridge, or those of one name.
  ("The helpers the test files shared")
- `bridge_proofs`:
  the fake phone's signatures from now on, while the page runs.
  ("The phone's signature held")
- `held_proof_window`:
  the page's clock held in one signing window for a with block.
  ("The phone's signature held")
- `head_problem_icons`:
  the icons of a tile head's problems, by their symbols.
  ("The helpers the test files shared")
- `head_shows`:
  waits until a tile head's problems show the icons wanted.
  ("The helpers the test files shared")

**helpers.py, a room's tile and its configuration**

- `AUTO_TILE`:
  the selector of a room tile with an RT or WT, whose AUTO is not greyed.
  ("The helpers the test files shared")
- `first_tile`:
  the first tile with a thermostat and its selector.
  ("The helpers the test files shared")
- `save_state`:
  Save's state: off, primary, busy, the class of its sign.
  ("The helpers the test files shared")
- `wait_save`:
  waits until Save is in a state.
  ("The helpers the test files shared")
- `in_tile`:
  a selector in a room's tile.
  ("The helpers the test files shared")
- `first_thermostat_room`:
  the first room with a thermostat, its id and name.
  ("The helpers the test files shared")
- `tell_next`:
  the next switch point of a room's week programme and the Cube's clock,
  as its programme's read tells them from then on.
- `config_tab`:
  a tile's configuration open on a tab, its first form.
  ("The helpers the test files shared")
- `vwt_room`:
  the first room with a virtual wall thermostat,
  its id, name and the thermostat's API path.
- `open_vwt`:
  a room's device list open on its virtual wall thermostat's settings,
  their form.

**helpers.py, the server backups' page**

- `BACKUPS_CARD`:
  the selector of the server backups' card.
  ("The helpers the test files shared")
- `BACKUP_KEYS_API`:
  the path of the server backups' keys.
  ("The helpers the test files shared")
- `BACKUP_TARGETS_API`:
  the path of the server backups' targets.
  ("The helpers the test files shared")
- `BACKUPS_API`:
  the path of the server backups.
  ("The helpers the test files shared")
- `BACKUPS_KEEP`:
  the retention a target is made with.
  ("The helpers the test files shared")
- `data_path`:
  a path in the set's data directory.
  ("The helpers the test files shared")
- `page_text`:
  a text of the page's language, with its arguments.
  ("The helpers the test files shared")
- `maintenance`:
  `massimo maintenance on|off` against the set's store.
- `maintenance_shown`:
  Maintenance shown again, so that the card reads what the API changed.
  ("The helpers the test files shared")

**helpers.py, the sign-out's page of the next user**

- `nothing_busy`:
  nothing of the next user's page waits on the user's request before.
  ("The helpers the test files shared")
- `UNLISTED_DEVICE`:
  a device without a room, as the list gives it.
  ("The helpers the test files shared")
- `unlisted_row`:
  rooms with a device without a room, `GET …/devices` answered.
  ("The helpers the test files shared")

**helpers.py, the system information's texts**

- `INFO_PENDING`:
  the text of a system information being read, by language.
  ("The helpers the test files shared")
- `INFO_UNREAD`:
  the text of a system information that could not be read, by language.
  ("The helpers the test files shared")

**helpers.py, a page long enough to scroll**

- `long_page`:
  a page made long enough to scroll several screens.
  ("The helpers the test files shared")

**helpers.py, the update's channel**

- `channel_routes`:
  the update's route and the update channel's setting stubbed.
  ("The helpers the test files shared")
- `unroute_channel`:
  the routes `channel_routes` set, taken off.
  ("The helpers the test files shared")

**conftest.py, the cases and the run**

- `Case`:
  one width and one language.
- `Watch`:
  what the page did that a test or the guard looks at afterwards.
- `case_id`:
  a case's id, such as `1100-en`.
- `chosen_cases`:
  the cases `UI_TEST_CASES` names.
- `case`:
  the fixture of each case.
- `env_number`:
  a whole number from the environment.
- `ui_test_repeat`:
  the fixture of the repeat a test runs as.
- `shuffled`:
  the items in a seed's order.
- `file_shards`:
  each test file and its shard.
- `shard_of`:
  the shard a collected test belongs to.
- `deselect_shard`:
  the tests of the other shards deselected.
- `deselect_cases`:
  a test runs only in the cases its mark names.
- `calls_pause_at`:
  the lines of a module that call a clock's `pause_at`.
- `DirectPause`:
  a test module that pauses the clock itself, which fails.
- `browser_context_args`:
  the fixture of a case's context arguments.
- `new_context`:
  the fixture of contexts whose sign-ins are ended.
- `watch`:
  the fixture of the page's `Watch`.

**conftest.py, the server's API and the Cube**

- `api_open`:
  urllib's request of the test's own to the server's API.
- `password_proof`:
  a proof of a user's password.
- `api_call`:
  a request to the server's API from the test itself.
- `newest_connected`:
  the id of the newest connected event in the Cube's log.
- `cube_entry`:
  the set's Cube as the Cubes' list gives it.
- `writes_on_their_way`:
  the writes to the Cube whose devices do not show them yet.
- `writes_shown`:
  no write is on its way when the fake Cube is reset.
- `reset_cube`:
  the fake Cube back to its greeting.
- `server_as_found`:
  what the API shows of the server that a test file may not change.
  ("A test file leaves the server as it found it")
- `server_left`:
  fails where the server shows otherwise than found.
  ("A test file leaves the server as it found it")
- `window_limits_kept`:
  the window limits put back to the kit's.
- `known_cube`:
  the fixture that starts each test file from the recorded Cube.
  ("A test file starts from the recorded Cube")

**conftest.py, sign-ins, sessions and settings**

- `address_failures`:
  the failed checks the store counts against an address.
- `settle_failed_sign_ins`:
  settles every failed sign-in the server holds open.
  ("A test's failed sign-ins settled")
- `failed_sign_ins_settled`:
  the fixture that settles them after every test.
  ("A test's failed sign-ins settled")
- `failed_checks_forgotten`:
  the fixture that forgets the failed checks of a context without the token.
- `live_sessions`:
  the sessions the server holds.
- `pairing_clean`, `pairing_settled`:
  the fixture, and the helper behind it, that leave the fake Cube with no
  pairing running and its pairing device (`0abcde`) not on the server,
  before and after a test that pairs.
- `ended_sessions`:
  the fixture that ends a test's sign-ins.
  ("A test's sessions ended")
- `clear_preferences`:
  the token's user's settings cleared on the server.
  ("The warnings seen")
- `server_holds_settings`:
  sets whether the server holds the token's user's settings.
  ("Whether the server holds the user's settings")
- `token_user`:
  the name of the test token's user.
- `fresh_session`:
  the token of a new session of the test token's user.
- `owner_password`:
  the fixture that gives the token's user its password.

**conftest.py, the page and its guard**

- `page`:
  the fixture of the page loaded with the token and its room tiles shown.
- `reads`:
  the fixture of the page's `Reads`.
  ("The page's reads answered")
- `stream`:
  the fixture of the page's `Stream`.
  ("The stream watched")
- `Guard`:
  the checks every test ends with.
- `guard`:
  the fixture of the guard.
- `after_pages`:
  the fixture that takes a user or a Cube off the server once the test's pages are closed.
  ("Data removed under the page")
- `column`:
  the fixture of the page with its clock paused and the pointer off the column
  of messages, for the tests of the messages at the foot.

**helpers.py, small helpers of many tests**

- `setting`:
  a setting as `GET /api/v1/settings` gives it.
- `offer_languages`:
  the label languages (`labels.languages`) listed for a test of the name fields,
  set through the API and given to the page's `state.me` as the Maintenance row does;
  it returns the step that puts them back, for `cleanup` or `after_pages`.
- `days_ahead`:
  a day so many days from the page's today at a time, as a date and time field holds it.
- `has_focus`:
  whether the element of a selector has the focus, at one look,
  or with `seconds` once it has come within them (`settled`):
  the focus a part gives in the drawing that follows a press or a key,
  such as the one Escape or Cancel gives back to the button that asked.
- `x_room`:
  what the × of a result line takes: its size, and the line's height and the
  top of each box under it with the ×, with a spacer of its width and no height
  and with it away, read at one look.
  ("A result line's ×")
- `assert_error_x`:
  the shown error line of a dialog or a form has its ×, named Close,
  24 px to press, making nothing taller, and it took the focus from nobody;
  with `field` or `back` its × is then pressed and the focus is back there.
  ("A result line's ×")
- `css_colour`:
  a colour variable of the page's style, as a computed colour,
  for what a test reads with `getComputedStyle`.
  ("A result line's ×")
- `assert_error_colour`:
  the shown error line is in the colour of an ordinary result line's error,
  read in the same page, in light and in dark, and with `dialog` axe finds
  nothing in the dialog in either.
  ("A result line's ×")
- `close_result`:
  a result line's × pressed and the line closed, waited for as the page
  closes it, and where `focus` is named the focus given back to it.
  ("A result line's ×")
- `press_house`:
  a command for a whole Cube in the head of its card,
  by its badge's menu below 900 px, else by its button.
- `open_house`:
  the House panel opened with AUTO.
- `toast_gone`:
  waits until no message is shown at the page's foot.
- `toast_says`:
  waits until a message at the foot has the text of a key in the page's language,
  by the page's text, which a card has before it is drawn.
  ("A message's words, not its rendered text")
- `wait_toast`:
  waits until a message says a text, an error or not and of a kind where given,
  and returns what it says (`ToastWords`), read at the same look,
  since a message read goes by itself;
  by the page's text, which a card has before it is drawn.
  ("A message's words, not its rendered text")
- `ToastWords`:
  what a message says, as `wait_toast` returns it:
  a `str` of its words, title and text together,
  with its `heading`, its `text`, the labels of its buttons (`actions`) and its `kind`.
  ("A message's words, not its rendered text")
- `close_toasts`:
  closes every message by its ×, which at 390 px covers what is under it,
  those that lie hidden in the pile too, pressing again for a card
  that has just come or moved and ignores a press for a second.
- `toast_unguarded`:
  waits until no message is guarded or shielded, on a page whose clock runs:
  a card that has just come or moved has its buttons off for a second.
- `reading_ms`:
  how long reading a text takes at a speed, as `autoMs` of the page has it.
- `show_toast`:
  raises a message as a caller does (`showToast`), with the options given.
- `toast_cards`:
  the messages at the foot with a text in them, as a locator;
  those that are leaving are not among them.
- `toast_stay`:
  raises a message that stays until it is closed.
- `toast_settle`:
  waits until every message is drawn and placed and the column is calm,
  on a page whose clock is paused (`toast_calm`).
- `toast_pile`:
  raises one message of each kind given, the first the pile's front card,
  and puts the others into the pile by "hide previews" (or leaves them as
  previews with `fold` false); returns the texts in the order of the pile.
- `toast_look`:
  what the column of messages holds,
  as the store tells it (`MassimoParts.toast.inspect()`):
  each card's state (waiting, preview, in the pile hidden or in front),
  the time it has counted, whether it is guarded or shielded,
  whether something moves, whether less motion is asked for (`less`,
  as the store follows the system's setting),
  and whether the pile is open (`open`);
  each card too whether the app took it back while the pile was open
  (`resolved`) and whether it flashes (`flash`).
- `toast_card`:
  the look of the card whose text starts with a text, none where it is gone.
- `toast_aside`:
  waits until the column has stepped aside for a question box
  (or come back, with `aside` false) and checks that a message that has a time
  is still in the store, which a question drops nothing of;
  the message is raised by `show_toast` and held by `held_timers(page, "toast")`.
  ("A timed state held")
- `motion`:
  emulates the system's setting for motion and waits until the store follows it
  (see "A setting the page follows by an event").
- `toast_open`:
  waits until the store says the pile is open (or closed, with `want` false)
  and the column is drawn and placed there, the card's flash included;
  it reads the store, so the clock may be paused.
- `toast_box`:
  the box of the card whose text starts with a text,
  once the column is placed (`toasts_placed`).
- `click_in`:
  a mouse click at a share of a box's width and height,
  where a locator's click would wait for frames that a paused clock does not run.
- `touch_drag`, `touch_lift`:
  a finger put down, dragged and lifted through the browser's own touch events
  (`Input.dispatchTouchEvent`), as a mouse drag would select text instead;
  a hold is run on the paused clock before the first move,
  and with `lift` false the finger stays down until `touch_lift`.
- `toast_calm`:
  runs the paused clock on until nothing of the column moves
  and no card is guarded or shielded,
  and then waits until its transitions have ended too (`toasts_placed`).
- `toast_counted`:
  runs the paused clock on until a card is gone and returns the time it counted,
  which is the store's own: what moves and what is guarded counts nothing,
  so a test reads the time from here and not from the clock it ran.
- `clipboard_holds`:
  waits until the clipboard holds a value, what a copy just pressed put there.

**conftest.py, the integrations the pages show**

- `raw_call`:
  a request without the test's token, the integration's own.
  ("The helpers the test files shared")
- `case_ended`:
  the case's request refused or its integration revoked.
  ("The helpers the test files shared")
- `keys_only_page`:
  a page of its own signed in with a key of a user made anew.
  ("The helpers the test files shared")
- `status_with`:
  the status the server answers `GET /api/v1/me` with for a bearer.
  ("The helpers the test files shared")

**conftest.py, the notifications' page**

- `forget_rules`:
  the owner's stored notify preference deleted.
  ("The helpers the test files shared")

**conftest.py, the OIDC provider**

- `provider`:
  the fixture of a `FakeProvider` for the case, stopped at the test's end.
  ("The helpers the test files shared")

**conftest.py, a heating unit's source**

- `unit_integration`:
  the fixture of the key of an integration of the file's own, registered once.
  ("A heating unit's source")
- `unit_source`:
  the fixture of a connected `FakeUnitSource` of that key,
  its units removed at the test's end.
  ("A heating unit's source")

**conftest.py, the preferences on the server**

- `server_ui`:
  the owner's ui preference on the server.
  ("The helpers the test files shared")
- `server_pref`:
  the owner's preference of a key on the server.
- `wait_server`:
  waits until the server's ui preference satisfies a check.
  ("The helpers the test files shared")
- `operator_key`:
  an API key of the operator, for the test's own calls, and its id.
  ("The helpers the test files shared")
- `clear_user`:
  a user's preferences removed by its own token.
  ("The helpers the test files shared")

**conftest.py, the server backups' page**

- `backup_ids`:
  the uuids of the server backups the server lists.
  ("The helpers the test files shared")
- `backups_cleaned`:
  no server backup, target or key left on the server.
  ("The helpers the test files shared")
- `backup_key_made`:
  a classic key made and confirmed through the API.
  ("The helpers the test files shared")
- `sftp_target`:
  an SFTP target added through the API, its host a port where nothing listens.
  ("The helpers the test files shared")

**helpers.py, the constants**

- `OWNER_PASSWORD`, `OPERATOR_PASSWORD`:
  the passwords of the test's owner and operator.
- `TOAST`:
  a message's card at the page's foot, the newest first.
- `CHARS_PER_SECOND`:
  the characters a second each reading speed reads.
- `FAKE_BRIDGE`:
  the script that gives a page the app's bridge.
  ("The near-copies of helpers")
- `OPEN`, `SEARCHING`, `FOUND_N`, `STALE`, `ECO_BUTTON`, `CONTRAST_SCHEME`,
  `SAVED`, `HEX_LABEL`, `HEX_BAD`, `NAME_BAD`, `NAME_TAKEN`, `KEY_COPY`,
  `NOT_A_SCHEME`, `CHANGES`, `PANEL_TEXTS`: the page's texts the tests look for,
  by language.
- `USED`:
  a ticket the server has used.
- `FOUND2`:
  a Cube found on the network, as the Cubes' list gives it.
- `SCALE`:
  the value of `UI_TEST_SCALE`.
  ("The scale")
- `PAGE_SECONDS`, `LOOK_SECONDS`, `START_SECONDS`: the default waits of a page,
  of a look and of the page's start, before the scale.
- `QUIET_JS`:
  the page script that waits for the page's reads to rest.
- `TAKEN_KIT`, `PAGE_KIT`:
  the page scripts of `taken` and of the stream's record.
- `STATE_ACCESS`: the one place where a test reads or writes the rooms
  of the Cube (or apartment) shown, `state.rooms`, `state.unlisted`
  and `state.roomsOf`;
  the page keeps them per Cube (`roomsOfCube`).
  `page_defaults` gives it to every context.
  An event a test dispatches without a `cube_serial` is one of that Cube,
  but for the kinds the server writes itself (`SERVER_KINDS`).
- `answer_invented_cube`: the reads of the rooms and the devices
  of a Cube a test invented in the page's list of Cubes, answered empty,
  since the page reads every Cube it lists.
- `PAGE_LIMIT`, `CLEAR_POLL`, `HOLD_TIMED`, `END_TIMED`, `HOLD_STREAM`,
  `RELEASE_STREAM`, `TIMED`, `CLOCK`: what the holds of the poll,
  the timers and the stream run in the page, and the timers' kinds.
- `CUBES`, `ROOMS`, `ROOMS_READ`: the routes of the Cubes' and the rooms' reads,
  and the rooms' read as a URL.
- `LOG_PROBE`, `CUBE_LOG`, `LOG_ALERTS`: what the log's tests look for:
  the page's probe, the Cube log's and the alerts' URLs.
- `ICON_PLACE`, `KEY_WATCH`, `KEY_TRAIL`, `KEY_DONE`, `KEY_QUIET`:
  the scripts and selectors of the copy icon,
  the watched keys.
- `LOGIN_CARD`, `LOGIN_CARD_LOOK`, `LOGIN_BOX`:
  the page scripts that measure the sign-in card.
- `VIEWER`, `VIEW_BUTTON`, `VIEW_MENU`, `VIEW_CARD`, `VIEW_SECTION`,
  `CUBE_PANEL`, `CUBE_PAGE_PANEL`, `CUBE_CLOCK`: the viewer's `/me` answer,
  the selectors of the views, the Cube's panel on its own page and the route
  of its clock command.
- `FIELD_CHANGES`, `BUBBLE`, `BUBBLE_STATUS`, `BUBBLE_AT`, `BUBBLE_FOOT`,
  `BOXES`, `FOLD_TOGGLE`, `ANIMATIONS_DONE`: the page scripts of `commit_field`,
  the bubble, `boxes`, the folds and `animations_done`.
- `HOLD_TRANSITIONS`, `TRANSITIONS_AT`: the page scripts of `hold_transitions`
  and `transitions_at`.
- `TOOLTIP`, `TOOLTIP_AT`, `ICON_ONLY`: the page scripts of `tooltip`,
  `tooltip_at` and `lacking_tooltip`.
- `HEADINGS`, `HEADING_LEVEL`: the page script of `heading_levels`, and the level
  each kind of title has.
- `PROOF_HEADER`, `ASK_OPEN`:
  the header of a password's proof and the selector of the dialog that asks.
- `ASKED_FROM`:
  the page script that opens the password dialog from a control of the page's own,
  which `ask_from` runs.
- `REPAIR_BUDGET`:
  the budget a repair's preview shows.
- `STATE_EVENTS_JS`:
  the page script of `state_events`.
- `LOG_BASE`, `LOG_FIRST`, `LOG_CMD`, `LOG_CMD_LINE`, `LOG_TEXT_LINE`,
  `LOG_ALERT_A`, `LOG_ALERT_B`, `LOG_CMD_DETAIL`: the test log's time,
  first id and the ids and detail of its command and alert lines.

**helpers.py, the methods**

- `ApiReads.page`, `ApiReads.pending`, `ApiReads.answered`: the page,
  its reads without an answer, and the wait until they have one.
  ("The page's reads all answered")
- `PollHold.again`:
  holds the poll again where the page has started it anew.
  ("The poll held")
- `Reads.page`, `Reads.change`, `Reads.clear`: the page,
  a path's answer changed by a function,
  and the path answered by the server alone again.
  ("The page's reads answered")
- `Reads.keep`:
  a device kept as the test told it.
  ("What the reads keep")
- `Reads.device`, `Reads.room`:
  the entry of a device or a room in the rooms' read with fields set.
  ("What a test tells of a device or a room")
- `Reads.age`:
  how old the values of a room's devices are.
  ("How old the values are")
- `Reads.cube`, `Reads.found`: the server's entry of a Cube,
  and a Cube found on the network, in the Cubes' list.
- `Stream.mark`, `Stream.since`, `Stream.wait`: the number of events so far,
  the events since a mark, and the wait for an event of a kind.
  ("The stream watched")
- `Refusal.handle`: the route's handler, which counts a request and refuses it
  while it is armed.
  ("A save the server does not take")
- `RepairStub.handle`, `RepairStub.close`: the repairs' route handler,
  and the routes answered by the server again.
  ("The repairs' routes")
- `StubLog.answer`, `StubLog.off`:
  the log's reads answered from the test's lines, and no more.
- `AlertsStub.answer`, `AlertsStub.off`: the alerts' routes answered,
  and no more.
  ("The log's open alerts answered")
- `Device.told`:
  the device's level and flag told to the page's reads.
  ("The helpers the test files shared")
- `Device.open`:
  the device's tile with its device list open.
  ("The helpers the test files shared")
- `Device.press`:
  New batteries chosen in the row's menu ⋯.
  ("The helpers the test files shared")
- `Device.shows`:
  waits until the row offers New batteries or not.
  ("The helpers the test files shared")
- `FakeProvider.close`:
  the provider stopped.
  ("The helpers the test files shared")
- `RebootStub.handle`:
  the route's handler.
  ("The helpers the test files shared")
- `RebootStub.close`:
  the route taken off.
  ("The helpers the test files shared")

**conftest.py, the constants**

- `URL`, `TOKEN`, `CONTROL`: the server's address,
  the test token and the fake Cube's control address.
- `LOCALE`, `HEIGHT`, `CASES`: the languages,
  the window's height and the cases' widths and languages.
- `HOST_NOISE`:
  the host's console lines the guard lets pass.
  ("The host's console lines")
- `REPEAT`, `SHUFFLE`, `SHARD`, `BAD_CASES`, `SHARDED_BY_TEST`:
  the run's stash keys and the files whose tests go to the shards one by one.
- `SHARDS`:
  the number of shards CI runs each case in.
- `API_SECONDS`, `RESET_SECONDS`, `SHOWN_SECONDS`: the waits of the API calls,
  the Cube's reset and the writes shown, before the scale.
- `CUBE`:
  the serial of the fake Cube.
- `LEFT_FOR_GOOD`, `WINDOW_LIMITS`: what a test file may leave in the server,
  and the window limits the kit puts back.
- `SETTINGS_DEFAULTS`:
  the settings the server holds for a user who has set none.

**conftest.py, the methods**

- `DirectPause.collect`:
  the collection of a module that pauses the clock itself, which fails.
- `Guard.verify`:
  the checks every test ends with.

**helpers.py, two Cubes with the same room numbers**

- `TWO_FIRST`:
  the first Cube's serial, the fake Cube's.
- `TWO_SECOND`:
  the second Cube's, which never connects.
- `TWO_OTHER`:
  what the second Cube's rooms are named with.
- `EMPTY_ROOM`:
  a room without devices, which the menu offers to delete.
- `NO_READ`:
  no read of a Cube's rooms is under way or waiting.
- `TwoCubes`:
  the two Cubes as the test answers them, every write noted.
- `TwoCubes.handle`:
  the route: a write noted and answered or held, a read answered for its Cube.
- `TwoCubes.json`:
  a route answered with a body.
- `TwoCubes.answer`:
  a write answered ok.
- `TwoCubes.release`:
  the oldest held write answered.
- `TwoCubes.refuse`:
  the oldest held write refused.
- `TwoCubes.refuse_route`:
  a route refused with a status.
- `TwoCubes.fail_read_of_second`:
  the second Cube chosen, its first room read refused.
- `TwoCubes.event`:
  an event of the open stream, as the server would send it.
- `TwoCubes.release_first`:
  the held read of the first Cube's rooms answered.
- `TwoCubes.release_reads`:
  the held reads of the second Cube's rooms answered.
- `TwoCubes.rooms`:
  the first Cube's rooms with a radiator thermostat.
- `TwoCubes.name`:
  the first Cube's name.
- `TwoCubes.choose_second`:
  the second Cube looked at, its card opened,
  and with `fold` the first's closed.
- `TwoCubes.fold_first`:
  the first Cube's card closed.
- `TwoCubes.wrote`:
  so many writes waited for.
- `TwoCubes.all_first`:
  asserts that every write named the first Cube.
- `connect_second`:
  the second Cube of `TwoCubes` answered as connected, and the Cubes read.
- `cube_card`:
  the card of a Cube on Home.
- `shown_order`:
  the Cubes of Home's cards, in the order they stand.

**conftest.py, two Cubes with the same room numbers**

- `cubes`:
  the second Cube added for the test, both Cubes' rooms answered by it (`TwoCubes`),
  and removed again.

**helpers.py, the pages of all rooms (house/)**

- `house_choices`:
  the choices the tab's selection holds.
- `with_wall`:
  a room answered with wall thermostats beside its radiator thermostat.
- `stub_config_plan`:
  the plan of a choice answered by the test,
  for a thermostat or a Cube the server cannot plan.
- `planning`:
  the answer of the next plan the page asks.
- `said_n`:
  a plural text of the page's language.
- `loads_one`:
  the page told that it follows one Cube at a time.
- `unserved`:
  a Cube gone from the Cubes' list.

**conftest.py, two Cubes with the same room numbers**

- `two_cubes`:
  a second Cube for the pages of all rooms.

### The entries

The page takes its data anew at every read: its poll (every 10 s by default,
`startPolling` in `app.js`) reads the Cubes,
the server's health and the log's alerts,
and events and actions start reads of their own (`loadCubes()`, `loadRooms()`,
`refresh()`).
Data a test put into the page alone is gone at the next one,
and a line of the server's comes into the log among the test's.
The suite's helpers for it are in `tools/ui-test/helpers.py` (AP TestInfrastructure,
Block 7):

- **The page's reads answered** (`Reads`, the fixture `reads`):
  what a test tells it is in the server's answer from then on,
  every GET of the path answered with the server's JSON as the test changes it,
  until the test clears it or its page closes;
  other methods go on to the test's other routes or the server.
  `reads.cube(serial, **fields)` puts fields into a Cube's entry of `GET /api/v1/cubes`,
  in place of those told before; `reads.found(cube)` lists a found Cube,
  once per serial; `reads.change(pattern, fn)` changes any read;
  `reads.clear(pattern)` ends it.
  The test then shows it by a read of the page's own (`loadCubes()`),
  and the page's poll keeps it.
  An event a test gives the page whose data a server's read would hold is told
  to `reads` as well, so that the page's next read keeps it:
  a device that joined by `pairingJoined` is in the pairing's read from then on
  (`test_pairing_updates.py`, `joined`),
  where a read after the event took it back:
  with a pairing read right after the event,
  the device told to the page alone was gone in three runs of three,
  and told to `reads` too stayed in three.
  A test does not set `state.cubes`,
  `state.found` or `state.version` in the page: the next poll takes them back,
  and a version other than the server's makes the page reload.
  A test that holds the poll and writes a field of a Cube writes `state.cubes` whole,
  as the page's loads do, never the field in place,
  which the page may not draw again (`test_header.py`'s `SET_READ`).
  A read of the page's own on its way when the test tells `reads` and puts
  the same into the page is answered as the server has it,
  since its route was taken before the tell,
  and draws the server's data over the test's,
  with no read after it to bring them back:
  Rooms shown from another page reads the rooms (`homeShown` of `app.js`),
  so a test that puts data into the tiles right after `show_view(page, "tiles")`
  waits for the page's reads first (`answered`).
  `test_icon_choice.py`'s `test_the_choice_in_my_settings` failed so at 390-de
  in the soak of 2026-12-07 (AP SteadyTests v1.12, Block 57);
  the sweep found no other test that shows Rooms and then puts data in.
- **The poll held** (`with held_poll(page):`):
  a test that measures what the page does by itself,
  a count of its drawings or times that stand still,
  holds the page's poll while it measures,
  since a poll draws again and brings new times,
  so that what it measures does not depend on the poll's period:
  the drawings of an unsaved form (`test_unsaved.py`)
  and the pile's times (`test_header.py`).
  The hold clears the poll's timer and starts the poll again at its end.
  Whatever calls `startPolling()` meanwhile ends the hold unseen:
  `applySettings()` (a setting changed, expert mode, a sign-in),
  the poll's field, a sign-out, Rooms shown from another page;
  so the hold fails at its end where the timer is no longer the one it cleared.
  A block that shows Rooms from another page holds the poll again after it
  with the hold it is given (`with held_poll(page) as poll:`, `poll.again()`),
  which says whether the page started it anew (AP ServerLimits, D17-A;
  `test_shell_updates.py`).
  What a poll itself draws the test counts for one poll of its own (`poll(false)`),
  once every request it started has been answered (`answered`).
- **A timed state held** (`with held_timers(page, *kinds):`, AP SteadyTests,
  Block 13):
  a test that checks a state the page takes back on a timer of its own,
  or that must come before a timer of the page's, holds it while it checks,
  rather than fitting its steps into the timer,
  which a slow runner or the retry's trace outlasts:
  "Copied" on a copy control (`copied`, 1400 ms, `copied()` of `components.js`),
  which a copy,
  the page shown again and its reads did not fit in (`test_maint_updates.py`);
  the messages at the foot (`toast`, at most 15 s;
  the hold holds every message's time, and at its end takes away those that have one),
  checked after an axe run (`test_notifications.py`); the settings' push (`push`,
  a second after a change or a dismissed sign-in,
  `schedulePreferences` of `login.js`),
  which a test's later read must come before (`test_sign_in_resend.py`).
  The page sets its timer as always and an observer clears it at once,
  so nothing else of the page stops: a later copy, a × on a message,
  a sign-in that takes the push go as they do;
  at the end what was held goes at once, as its timer would have by then.
  A look right after the wait that saw a state, within its time, holds nothing,
  nor a check of the fade itself.
  The hold is within one document:
  a block whose page was loaded anew fails at its end.
  The parts' clock is held the same way (`held_timers(page, *CLOCK)`,
  the kinds `minute` and `window`, AP SteadyTests v1.5, Block 32)
  by a test that counts what the page draws by itself:
  the page's minute, a minute after the last from the page's load on,
  which the ages and the log's time range follow,
  and an open window's warning and alert times,
  at which every problem list that names the window is drawn again,
  the tiles', the header's and a Cube's,
  since each reads the window's state (`windowNow` of `shared/clock.ts`).
  The fake Cube's window contact is open from the set's start,
  so its times come 5 and 10 minutes after it, into whichever test runs then:
  `test_unsaved.py`'s virtual thermostat drew its disk three times
  in its second of nothing after a poll (1100-en, 2026-11-29).
  The minute, which its reporter took for the cause, draws the ages alone,
  a part of their own, and passed three runs of three raised in that second;
  the window's time put 200 ms on, so that the page's own timer raised it there,
  failed the old test three of three with the same line,
  and passed the new three.
  The parts hold their own timers, out of the kit's reach
  (`MassimoParts.clock.hold` and `.release`):
  a timer runs, and its raise is noted, not made, until the hold's end,
  which makes it once; `MassimoParts.minute()` still raises the minute at once.
  Of the six counts in the suite of what the page draws across a stretch of time,
  in four files, only that test's three met either:
  `test_header.py`'s times that stand still, closed,
  `test_password_rule.py`'s line and `test_log_updates.py`'s lines are drawn by neither.
- **The stream held** (`with held_stream(page):`,
  AP SteadyTests v1.10, Block 52):
  a test that counts what the page draws or reads by itself
  holds the server's events at the page's listeners while it counts,
  since the server sends events of its own at a moment the test does not choose,
  which the page draws or reads on as it should.
  A configuration write has the server read the device's C line again 15,
  45, 105, 225 and 345 s after it (`internal/server/followup.go`),
  and each re-read is a `config` event of the device, changed or not,
  into whichever test runs then, a later file's too:
  the fake Cube's reset between files ends none of them.
  `test_pairing.py`'s copy of the room's settings into a device it pairs
  writes the presets of Wohnzimmer's radiator thermostat as well;
  a re-read's event drew Wohnzimmer's tile,
  the virtual thermostat's form and its disk with it,
  in `test_unsaved.py`'s second of nothing after a poll (1100-en,
  2026-12-05, `config 0a010a`).
  Drawing on the event is right:
  the page takes the device's entry the event brings.
  A plant, a week programme written to that thermostat with its own values
  and that second made 20 s, so that the first re-read falls into it,
  failed the old test three of three with the same line,
  and passed the new three;
  a reconnect of the server's in `test_shell_updates.py`'s count
  of Rooms shown again failed the old three of three, four reads,
  and passed the new three.
  A second source: the structure check's "done" line,
  two minutes after a pairing or a removal,
  and a list of a full page, the log's newest 200,
  which a live line lifts past what a reload brings:
  `test_log_filters` counted 201 lines and got 200 back
  (the soak of 2026-12-09, 1100-de; AP SteadyTests v2.4, Block 15).
  The stream stays open, and every event is recorded as it comes (`Stream`,
  its `held` true until it is handed on);
  events a test dispatches, `wait_log_live`'s probes among them,
  go as they do.
  At the end the held events go to the page's listeners at once, in order,
  but those of a stream the page closed meanwhile (`held` "dropped"),
  so a count is taken inside the block.
  The hold is within one document:
  a block whose page was loaded anew fails at its end.
  The counts that take it: `test_unsaved.py`'s drawings,
  `test_log.py`'s lines of the log in `test_log_filters`,
  `test_data_updates.py`'s reads of each source,
  and `test_shell_updates.py`'s reads of each page shown,
  of Rooms shown from another page or again, and of the poll after it,
  which a metadata, mismatch, unconfirmed or hello event would add to.
  `test_shell_updates.py`'s count of the start's reads holds nothing:
  its window is a reload, a document of its own.
- **The phone's signature held**
  (`with held_proof_window(page) as slot:`, `bridge_proofs(page, *answers)`,
  AP SteadyTests v2.13, Block 30):
  a page in the app signs its requests with the phone's signature,
  which serves one window of 30 seconds,
  and asks the phone again once that window has passed (`keyProofHeader` of `app.js`).
  A test that gives the page signatures of its own,
  or checks what the phone is asked, holds the page's clock while it does,
  15 s into a window, `Date.now` alone, so that no window ends in the block.
  `bridge_proofs` gives the fake phone (`fake_bridge.js`) its answers from then on,
  in turn, the last one repeated,
  and drops the signature the page keeps, so that its next request asks:
  `w: "now"` signs the window of the moment it is asked,
  and a window the test works out from `slot` is for the held clock alone.
  A test never writes its own `window.massimo.proof` in the fake's place.
  `test_a_clock_off_asks_the_app_to_learn_the_clock_and_sends_once_more`
  worked its window out once,
  and failed where one ended before its second request,
  which the page rightly refuses to sign with the old one,
  with an error that has no status and no code (on #616, 390-en, 2026-12-10).
  The page's clock moved on by 30 s before that request
  failed the old test with the same line, and passed the new.
  The sweep found no other test with a window worked out once;
  the three of `test_key_proof.py` that held the clock by hand take the hold.
- **Whether the server holds the user's settings**
  (`server_holds_settings(holds, token=None, schemes=(), **values)` of `conftest.py`,
  AP SteadyTests v1.1, D14-A, and v1.2, Block 19):
  a sign-in and a page's load take the settings and the list of colour schemes
  the server holds for the user,
  and hand a server that holds none the browser's a second later
  (`loadPreferences` of `login.js`),
  so what the page shows after either, and what it pushes, can depend on which.
  The page fixture leaves it to the page:
  the server holds none of the token's user's (`clear_preferences`)
  until the page's start pushes the browser's a second later,
  and a push of a step before may land before a later load's read or after it.
  A test whose outcome depends on it sets it, through the API,
  at the moment that decides:
  with `holds` the preference `ui`,
  `values` over the page's defaults (`SETTINGS_DEFAULTS`),
  and the preference `schemes`, the list of the `schemes` given
  (`massimo-scheme/1` documents), empty by default;
  without it neither; another user's with that user's `token`.
  That moment is one where no push of the page's own changes it after:
  while the page is signed out, before the sign-in a 401 opened,
  or right before a reload, where the push sent as the page is left carries
  the values the test expects.
  Where the outcome must hold in both, the test is parametrised over `holds`,
  as a settings change and a colour scheme that met a 401 are,
  which the page sends in neither;
  a choice kept in the browser across a reload is read with none on the server
  (`test_icon_choice.py`),
  the poll a test counts by with it, at 10 s, the operator's (`test_login.py`)
  and the first owner's page's (`test_first_owner.py`), whose sign-in or start
  takes the server's (AP SteadyTests v1.6, Block 37),
  the operator's language with it (`test_shell_updates.py`),
  and the owner's first push after another user's 401 with none
  (`test_sign_in_resend.py`).
  A test that needs the start's push behind it,
  since it compares two readings of what the server holds
  or counts a change of its own as a push of its own,
  waits for it with `start_pushed(page)` of `helpers.py` (AP SteadyTests v1.10,
  Block 49):
  no push waits, and the page knows what the server holds.
  A wait only for no push waiting (`!prefsSync.timer`)
  holds already while the push is on its way.
  On a server that held none, the push adds a preference to the users' rows,
  which a restore's plan counts:
  `test_server_restore.py`'s two plans, the test's and the dialog's,
  gave 53 and 54 rows of the server's to go
  where the push came between them (the soak of 2026-12-01);
  the start's push put 2.5 s late and a pause of 3 s after the test's plan
  failed the old test three of three with that line,
  and passed the new three.
- **The same element** (`mark`, `replaced`, `frames` of `helpers.py`):
  a test that holds that data takes nothing from the user marks the elements
  of its selectors, lets the data come, waits two frames and a task,
  and asks which selectors no longer find the element it marked
  (`test_pairing_updates.py`, `test_repair_updates.py`).
- **One moment for several boxes** (`boxes(page, *targets)`, AP SteadyTests,
  Block 13):
  a check that compares where elements are reads their boxes at one moment,
  in one `page.evaluate`, not with a `bounding_box()` each:
  the page may draw between two calls,
  as the server's poll drew a device's values above the pairing form between the
  form's two reads, and the limit, read second,
  came out 78 px below the box it sits above (`test_pairing.py`).
  Each target, a selector or a `Locator`, is found as `bounding_box()` finds it,
  one element, waited for, and its box is the one `bounding_box()` gives,
  `None` for an element not drawn;
  where one was drawn anew between its finding and the read, all are read again.
  A box compared with nothing else the page draws,
  the place of a click or the window's width, is read alone.
  Where the page may still be drawing as the test reads (after a click,
  an animation, a list drawn above, a sign-in or a redraw of a list),
  the read is the look of `settled`, repeated until it holds
  (`ok, got = settled(page, lambda: boxes(page, a, b), lambda g: g[0]["y"] < g[1]["y"])`;
  `under_dots` of `test_cube_menu.py`):
  one `boxes` call is one moment, not a still layout.
  `assert_over_rooms(page, target)` is that look for a notice above the rooms.
  The idioms guard fails two `bounding_box()` reads of different elements
  whose results are used together outside such a look (`separate_boxes.txt`,
  "The old idioms counted").
- **A result line's ×** (`x_room`, `assert_error_x` of `helpers.py`;
  AP UiCleanup, Block 6):
  the × of a result line (`shared/result.tsx`) makes nothing taller:
  a line with it is as tall as one with a spacer of its width and no height,
  and the buttons under an error in a dialog or a form are as far down.
  Its width is room taken, which a text that fills the line gives up
  by wrapping one line sooner (at 390 px a long error does),
  so the comparison with no × at all holds only for a text that does not
  fill the line (`test_result_line.py`),
  and the one of a dialog's error is with the width kept.
  `x_room` reads the line's height and the top of each box asked for
  in one `page.evaluate`, with the ×, with it made a spacer
  (not seen, its width, no height) and with it away, and puts it back,
  so that the page cannot draw between the reads.
  `assert_error_x` is what a dialog's error test says after it has seen
  the error: the × is there, named Close by its label and its tooltip,
  24 px to press, makes nothing taller,
  and the focus is not in the line and,
  where the test names the field, still in it.
  The error comes up with the focus in its field or on the button pressed,
  and the line, which has no focus of its own, leaves it there.
  With `field`, or `back` for a control the × gives the focus to that is
  not where it is now, it presses the × then and asks for the focus there:
  a wrong code has emptied its field, as the user may a password's, and so
  turned the submit button off, the control last used, which the focus
  cannot go back to,
  so a form's error names its field (`useError`'s `set(text, field)`),
  and a line whose control is gone or comes after it finds it when the × is
  pressed (`Outcome.from` as a function).
  `close_result` is the other half where a test only closes a line:
  it presses the × and waits for the line to be closed,
  gone from the page, hidden, or emptied where it is kept,
  never a click and a wait written out again.
  `assert_error_colour` is what a test says of the colour of an error line
  (AP UiCleanup, Block 6): an error that carries the class `bad` has the
  colour of an ordinary result line's error, not the text's.
  It is read in the same page, from `p.cubes-msg.bad` set beside the line
  for the reading and taken away, in light and in dark in turn
  (the theme put back), so that no colour is written into the test,
  and the reading means something: the same probe without `bad`
  is the text's colour, which must differ from it.
  Each class a result line is drawn with has its own `.bad` rule in the
  style sheet: a line of a new class is given one, and the test of the flow
  that shows it a call of this helper.
- **The repairs' routes** (`RepairStub` of `helpers.py`, by `safe_route`):
  a test's previews by repair, or a function of the query,
  and with `runs` the runs kept and answered;
  the guard's without, so that a run meets its refusal.
  `LifeStub` is the same for a device's life restore and replacement
  (`…/life/restore`, `…/life/replace`, AP Apartments v1.4, Block 3),
  a subclass that changes the pattern alone, since those routes are not under `/repair/`.
  `state_events` sends a state event per device as the server does,
  the script the guard's round sends too (`STATE_EVENTS_JS`).
- **What each source reads** (`test_data_updates.py`):
  on every page, shown and come to rest with the poll held,
  each data source and the stream's events that make the page read are applied once,
  and the requests they cause, of every method, path by path, are its `TABLE`,
  taken on the page before the data became signals (AP UiParts, Block 15):
  a part's effect that read again at each write of the data it follows fails it.
  What each showing of a page reads is `test_shell_updates.py`'s.
- **What the reads keep** (`reads.keep(rf)`, AP ServerTraffic, D3-A):
  a device's data told through the rooms' read lasts until the server's next
  `state` or `config` event of the device, which brings it as the server has it
  and starts no read;
  the server sends them by itself, at its poll after an earlier test's write
  and at a follow-up's re-read of a C line, when no test can time them.
  With `keep`, the page reads its rooms again after each such event of the server's,
  once its own listeners have drawn it,
  so that what the test told is drawn again.
  Until that read is answered the server's data stay drawn,
  so a check of what was told waits for it (`wait_until`, `wait_for`)
  and does not look once (`test_new_batteries.py`, `Device.shows`).
  `PAGE_KIT` does it on every stream of the page, a reopened one too;
  an event a test dispatches is not the server's and starts no read,
  so a test that counts the rooms' reads after its own events still can
  (`test_room_marks.py`).
  It holds within one document, as a mark does,
  and `reads.clear` of the rooms' read forgets it.
  A test takes it where it tells a device through the rooms' read
  and then checks what it told while the server may speak:
  `test_confirm.py`, `test_room_marks.py`, `test_new_batteries.py`.
  Nothing keeps a device's state applied in the page alone,
  by `updateDevice` or a dispatched `state` event:
  it lasts until the rooms are loaded again.
  The poll does not load them while the stream is open,
  but the events that start a load do (`connected`, `metadata`,
  `unconfirmed` and others), among them those the server sends by itself.
- **What a test tells of a device or a room** (`reads.device(rf, **fields)`,
  `reads.room(rid, **fields)`, AP ToldData, D2-A): a device's fields,
  those of its `state` among them, or a room entry's, its presets,
  its `thermostat` and its virtual wall thermostat's `sources`,
  are in the rooms' read (`ROOMS`) from then on,
  each in place of its value told before, and a `None` takes a field out.
  `reads.device(rf, like=…)` tells of a device the server does not list,
  a twin or a wall thermostat:
  a copy of the server's entry of `like`, at the end of its room's devices
  or of those of the room `room_id` names.
  Both keep what they tell (`keep`):
  the device, or the room's thermostats and its virtual wall thermostat,
  so that it comes back after the server's own events of them
  and after any read of the page's own.
  The page shows it at its next read:
  the test reads the rooms (`loadRooms()`),
  or puts the same into the page itself where that is the event under test,
  and a check after it waits:
  `wait_until`, or `settled(page, look, ok)` where a look takes several calls
  (`test_room_marks.py`'s `Told`, `test_rooms.py`).
  A read that the patterns of several changes match takes each of them,
  so a test's own change under another spelling of the pattern goes with them
  (Playwright runs the later of two routes alone).
- **How old the values are** (`reads.age(rid, seconds, already=False)`,
  AP SteadyTests v1.1, Block 14):
  the server received the fake Cube's values when it connected,
  at its set's start, and the page counts their age from then,
  so an age grows with the run,
  "≥ 7 Min." in a short one and "≥ 17 Min." in a long one,
  and with it the width of what shows it.
  A test whose look depends on an age, its text or the width it takes,
  tells it: every value of the room's devices and of its virtual wall
  thermostat received `seconds` before the page's now,
  in the rooms' read (`reads.device`, the devices kept),
  and with `already` a value that was there when the server connected,
  which the page marks "≥",
  by the Cube's `observed_since` (`reads.cube`, beside its other fields told).
  It starts the page's reads and returns the age as the page says it,
  which the test's look waits for, a look at a time (`settled`),
  since a server's own event of a device draws the server's age
  until keep's read is answered:
  `test_rooms.py`'s device list, at two digits and the longest of each unit,
  `test_room_more.py`'s holiday tile, at two digits as a server's are all day,
  and `test_an_age_moves_on_with_the_minute`'s age an hour on,
  which says the same from two days on.
  A whole run with every age at its widest found no other test that depends on one.
  A test that tells the rooms' read a device's times itself
  tells its `received` the same way (`test_stale_and_expert`'s 30 hours).
- **A fold opened** (`open_fold`, `close_fold`, `toggle_fold` of `helpers.py`):
  a `<details>` fold's `toggle` event comes in a task of its own after the click,
  and a part that starts anew at it drops what the test did inside the fold before it:
  `#me-password` and `.user-panel` start their password fields anew.
  The helpers click the fold's summary and take that event,
  and the part's drawing after it, before the test acts inside the fold;
  a click that toggles nothing fails within seconds (`FOLD_TOGGLE`),
  not at the test's end.
- **axe, with a message on the page**
  (`axe_results`, `toasts_placed` and `toasts_at_rest` of `helpers.py`,
  AP UiCleanup, Block 10):
  axe reads the colour an element has at that moment,
  and a card at the page's foot has other colours than its own
  while it fades in (the entry, 0.3 s, a Web Animation)
  or has its buttons dimmed for the second after it came or moved.
  The card's time, `--muted` on the card, is 5.4 to 1 (light) and 5.8 to 1 (dark),
  and CI read it as 3.5, 3.2 and 4.2 to 1:
  `assert_axe` of `test_connect.py` ran at once, as `wait_toast` saw the text,
  and the colour it read was the card's own
  blended with the page's at an opacity of 0.80, 0.74 and 0.89.
  At rest every text of the column is over 4.5 to 1 in both sets,
  at 1100 and 390 px
  (`test_every_text_of_the_column_has_its_contrast_at_rest`).
  The wait is in one place:
  `axe_results` is the one way a test runs axe
  (the idioms guard fails an `Axe()` in a test file, `axe_run.txt`),
  and `assert_axe` of `test_connect.py` and of `test_notifications.py` call it.
  It waits, by the page's own state, until no card waits to be placed,
  nothing moves and none is guarded or shielded (`toasts_at_rest`),
  and then until the column's CSS transitions and animations have ended
  (`toasts_placed`: `animations_done` under `#toasts`,
  but for the time line, whose width starts anew at each tick of the page's clock),
  and it holds the messages' times while axe runs, so that none goes meanwhile.
  `toasts_placed` is the wait before a card's box is read as well:
  the box of a card the store has just placed is a frame on its way.
  With `arrivals_wait` a card that waits to come in,
  held back by the pointer, is not waited for.
  `toast_calm`, for a page whose clock is paused, ends in the same wait.
  A page without the column is at rest;
  a page whose clock is paused never ends a guard,
  so that a test that runs axe there runs the clock on first (`toast_calm`).
  `test_a_card_is_read_by_axe_only_once_it_has_come_in` holds the entry half way,
  as a slow runner does for a moment (`HOLD_ENTRY`:
  the page's `Element.prototype.animate` pauses each animation at its middle
  until the test lets it go),
  and shows that the card is neither at rest nor placed meanwhile
  and that axe finds nothing once it is let go.
- **A message's words, not its rendered text**
  (`wait_toast`, `ToastWords`, `toast_says` and `toasts_placed` of `helpers.py`,
  the idioms list `toast_text.txt`, AP UiCleanup, Block 10):
  a message is added as a card that waits (`waiting`, the store's word)
  until it is drawn and measured, and its cell is hidden meanwhile
  (`.toast-cell.waiting { visibility: hidden; }`):
  for the first frames of every new card,
  and for as long as the pointer on a preview holds arrivals back.
  The card's text is in the page from the moment the card is,
  but what is rendered of a hidden element is none:
  Playwright's `inner_text()` reads `''` of it and `is_visible()` is false.
  `wait_toast` and `toast_says` find the card by its text in the page
  and return as soon as it is there;
  `test_profile_failure_in_the_toast[390-en]` read the card's text by `inner_text()` after that
  and had `''` on CI, where the line said `owner: the store is busy`,
  and passed on its retry, which fails the run on purpose.
  A test takes a card's words from where they are,
  `wait_toast`'s `ToastWords` (the `str` of the whole message,
  with `heading`, `text`, `actions` and `kind`), by the page's text:
  no card need be drawn for it, so that it waits for nothing longer.
  Where a test checks how a card looks, its box, its colour,
  whether it shows or its rendered whitespace,
  it waits for `toasts_placed` first, which returns once every card is drawn
  (`arrivals_wait=True` where an arrival is held back on purpose).
  That a message is not there is read by the page's text too
  (`toast_cards(page, text).count()`, `toast_gone`):
  a card not drawn yet is a message said.
  The idioms guard counts the `inner_text` of a card's part in a test file,
  so that every read of what a card says goes through `wait_toast`,
  a locator's `wait_for()` before it or not.
  The sweep of `tools/ui-test` for the shape found `test_users.py`
  (`test_profile_failure_in_the_toast`), `test_discover.py`
  (`test_search_held_then_answered`), `test_first_owner.py`
  (`test_the_owner_is_told_what_was_set_up`:
  the words, and its Show's look after `toasts_placed`)
  and `test_connect.py` (`test_connect_ca_server_asks_no_certificate_question`,
  which read `#toasts` as rendered for a text that is not to be there,
  and so passed on `''`)
  at risk, and `test_battery_words.py`, `test_notifications.py` and `test_toasts.py`
  safe (a locator's `wait_for()` first), moved onto `wait_toast` for the one way;
  the column's own tests (`test_toast_column.py`, `test_toast_pile.py`)
  read after `toast_settle`, `toast_pile` or `toasts_placed`.
  `test_a_new_card_has_its_words_before_it_has_rendered_text` reads the first look at a card
  in the page's own task, where its text is there and its rendered text is none,
  and `test_a_card_held_back_has_its_words_and_is_drawn_when_it_comes`
  holds an arrival back by the pointer on a preview, where `wait_toast` has the words,
  the rendered text is none, `toasts_placed` does not return,
  and does once the pointer is off;
  a `wait_toast` that reads the rendered text, or a `toasts_placed` that does not wait,
  fails the second, and the style sheet without `visibility: hidden` fails both.
- **A setting the page follows by an event** (`motion` of `helpers.py`,
  `LATE_MEDIA` of `test_toast_column.py`, AP UiCleanup, Block 10):
  the page follows the system's setting for motion
  (`matchMedia('(prefers-reduced-motion: reduce)')` of the messages' store) by
  the browser's `change` event, which comes in a frame of its own,
  not on Playwright's paused clock.
  A test that read the page right after `page.emulate_media`
  and `page.clock.run_for(100)` read what it was before when the frame came late:
  `test_the_line_goes_in_quarters_with_less_motion_followed_live` failed on it in CI,
  the line at 0.75, a quarter, with the setting back to no preference.
  A test waits for what it checks.
  `motion` waits until the store says it follows the setting (`less` of `toast_look`),
  and the line is read at looks that run the clock on by a tick (`settled`).
  `LATE_MEDIA` is an init script (`reload_with`)
  that gives the page's `change` listeners their events 1.5 s late,
  by an animation's end, which runs in the browser's own time.
  The test runs both ways, `at once` and `late`,
  and the late one fails a test that reads at once.
  It stands in for the browser's lateness only, and the page's own code is not changed.
  The other places of the suite that emulate a media setting wait for what they check already:
  `test_appearance.py` for the page's `blink-on` class,
  `test_second_factor.py` through `settled`,
  and `test_dots.py` reads a style that the CSS takes from the media query at
  once.
- **A finger and a smooth scroll on a paused clock** (`touch_drag`,
  `touch_lift`, `toast_open`, `click_in`, `motion` of `helpers.py`,
  `test_toast_pile.py`, AP UiCleanup, Block 11):
  a mouse drag selects text and never swipes,
  so a swipe is sent as the browser's own touch events
  (`Input.dispatchTouchEvent`),
  which the page takes as a finger's (pointer events with `pointerType` touch);
  the page's gestures read the time by `performance.now()`,
  which the paused clock holds,
  so that a hold of half a second is `page.clock.run_for` before the first move
  and takes no real time.
  A scroll the page asks for smooth runs in the browser's own time,
  not on the page's clock,
  and a read the moment after the press is a place on its way:
  a test that reads where the scroll ends emulates less motion first (`motion`),
  which makes the column's scroll at once, and waits for what it checks;
  one test lets the scroll run,
  and waits until the column stands where the instant one ended.
  The page's own smooth scroll, by Page Down or by the wheel,
  is waited to its end before the next key, wheel or script's scroll,
  by `scroll_at_rest` where the clock is paused,
  as `scroll_settled` counts frames, which a paused clock never runs:
  one that comes while it runs is lost to it, as measured:
  a wheel up to 60 ms after Page Down was lost 17 times of 18.
  The open pile's own animations (the card's flash, its ring,
  its move in the column) end before a box is read (`toast_open`, `toast_box`:
  `toasts_placed`),
  and a click at a place that a locator would wait on frames for is `click_in`.
  A finger put down on a card again while it springs back from a swipe
  (its `translate` has a transition) may miss it,
  so a test waits for `toasts_placed` between two swipes.
  A finger's scroll is read once three looks 100 ms apart agree (`settled`),
  not by a pause, and a test that says a finger scrolls nothing drags on the
  part of the page it names with the page scrolled away from its top,
  so that both ways of the finger could move it.
  Preact moves keyed nodes by `moveBefore` where the browser has it,
  which keeps the focus, and the test browser has it;
  a test of the path of a browser without it deletes
  `Element.prototype.moveBefore` by an init script
  (`own_page(..., init=...)`).
  Timers the page set (the wheel's bounce lets go after 150 ms)
  run when the test runs the clock on, never by themselves.
- **A box that takes the whole window** (`test_toast_help.py`, AP UiCleanup,
  Block 13):
  the help of the messages lies over its "?"
  where fewer than 240 px are free above it,
  so a test that checks it makes the window short
  with `page.set_viewport_size`.
  The box is placed by the browser's own `resize` event,
  which comes in a frame of its own,
  so the test waits for what it checks
  (`settled` on the box's place, then `toasts_placed`),
  never for `innerHeight` alone or a pause.
  That every time stands while the help is open is read from the store
  (`help` and `counting` of `toast_look`, a card's `elapsed` after the paused
  clock has run on), not from a line's look;
  the pointer is moved off the card first, as the pointer resting on the
  front card's cell holds its time too, and a focus on the "?" holds it as
  long as the pointer or a finger moves, so a test that closes the help by a
  press goes on to move the mouse and checks that the front card counts
  (`counted_by_the_moving_mouse` of the file), never blurs the focus first.
  There the box draws a "?" of its own at the place of the bar's, which is
  `inert` meanwhile: the test compares the two rects to a px (`short_window`
  and `in_place` of the file), the computed look and the aria of both, and
  reads that one only is told to a screen reader from the browser's tree
  (`ax_name` with `"ignored"`), since Playwright's role queries do not leave an
  inert element out.
  The press by the mouse and by Enter or Space on the box's "?" are told apart
  as above (the front card counts on after the first; the focus is on the bar's
  "?" after the second).
  The app's Back is `MassimoParts.closeTop()` in the page
  (`test_back_closes_the_help_as_escape_does`, with and without room above).
  A Tab from the box's last control leaves the page, where no focus event
  reaches it, so the test leaves the box by Shift+Tab.
  The text's numbers and words are compared with what the page's own `t()` and
  `fmtNum` give, and the six languages' texts are compared with each other
  from the language files, with no page.
  The contrast test (axe) takes the `page` fixture, not `column`:
  axe-core's own timers never fire on a paused clock.
- **A style read after a change** (`animations_done` of `helpers.py`,
  AP Dropdowns v1.3, Block 8):
  a style that a CSS transition leads to, read the moment after the change,
  is the transition's first frame, the value from before:
  a click that was waited for (`toggle_fold`) has not waited for it.
  A chevron's turn (`.foldable > summary::before`, 0.15 s) read after the click
  was the one it had closed on a loaded runner,
  and `test_group_title.py` failed on it once on CI, passing on the retry.
  `animations_done` waits, within the page, for the finite animations
  under the element, its pseudo-elements' and its descendants' among them,
  to end (`getAnimations({subtree: true})`, which first brings the style up to date,
  so that the transition the change has just started is among them),
  and returns whether they had, for an `assert`;
  endless ones, the blink and the busy spinner, are not waited for,
  nor those of what its `but` names.
  A test reads a computed style that a change leads to after it,
  never straight after the click;
  a style that no transition leads to is read at once.
  What follows a thing that moves by a transition, as the help's box follows
  the bar frame by frame (`requestAnimationFrame`), is read in the middle of
  the move: `hold_transitions(page, sel)` pauses each transition that starts
  under `sel` as its `transitionrun` is dispatched, before a frame of it is
  drawn, so that it moves by no real time,
  and `transitions_at(page, fraction)` puts every one held at that fraction of
  its time and returns how many there are (the browser applies the easing);
  the frames are the paused clock's, run one at a time by `page.clock.run_for`,
  so that no wait counts on the host's speed
  (`test_the_box_follows_the_bar_frame_by_frame_while_the_bar_moves` of
  `test_toast_help.py`, which the loop of `requestAnimationFrame` taken out of
  `toasthelp.tsx`, with only `transitionend` left, fails).
  The page's clock fakes `requestAnimationFrame`, so that no frame runs
  between the calls: a frame is one `run_for(16)`.
- **A value typed and committed once** (`commit_field(field, value, keep_focus=False)`
  of `helpers.py`, AP SteadyTests v1.4, Block 23):
  a field the page saves or pushes at its `change`, as a person leaves it,
  is typed with Playwright's `fill`, which sends input events and no change,
  and committed with one change, the browser's own:
  the field left (`blur`),
  or with `keep_focus` Enter, which commits it without leaving it,
  after which leaving it sends none.
  A change the test dispatches after a fill (`dispatch_event("change")`)
  is a second one for the same value:
  the browser still sends its own once the field loses the focus,
  at the test's next click or where the page moves the focus,
  and the page saves or pushes the value again.
  So in `test_sign_in_resend.py` the sign-in card took the focus from My settings' poll,
  whose push had met the 401,
  and the field's blur set 37 again and scheduled a second push of the settings,
  which `test_dismissed_then_a_later_sign_in` had come to need without saying so:
  its later sign-in held that push and sent it on (1100-en, 2026-11-29).
  The test schedules the push it needs itself now.
  The helper counts the field's change events from before the fill to the commit,
  by a listener of the window's in the capture phase,
  and fails on any count but one:
  none where the field held the value already, two where another came with it.
  A field in a form takes no `keep_focus`, since its Enter submits the form.
  A fill and a `press("Tab")`, or a fill and a `blur()`, commit once as well;
  a change event without an input, as a password manager's fill sends it,
  is a test of its own (`test_password_names.py`, `test_password_rule.py`).
- **A copy checked** (`grant_clipboard`, `copies`,
  `icon_after_last_line` of `helpers.py`, AP KeyLife, Block 1):
  `grant_clipboard` lets the page's origin read and write the clipboard,
  and empties it;
  `copies(page, sel, value, name)` checks a shared `Copy` with its icon,
  `sel` its text and the icon the button right after it:
  a button to the keyboard, it and its icon named `name`,
  which does not tell `value`, and a click on it,
  Enter and Space on it and a click on its icon, each copying `value`,
  the clipboard emptied before each;
  `icon_after_last_line` says whether its icon follows the text's last line,
  the lines measured by a range over the text,
  which gives them where a flex item made the text a block,
  too (`test_users.py`, `test_settings.py`).
- **The tooltip of an icon-only button** (`tooltip`, `tooltip_at`, `tip_of`,
  `lacking_tooltip`, `ax_name` of `helpers.py`, AP UiCleanup, Block 9;
  `test_tooltip.py`, and a test of the same name on the connect page,
  the sign-in card and the week programme editor):
  the tooltip is the page's own box (`shared/tooltip.tsx`),
  shown by the page's timers
  (0.4 s after a real move of the mouse, 0.5 s of a held finger),
  so that a test runs under the clock:
  `@pytest.mark.clock`, `pause_clock`, the mouse moved onto the button,
  `page.clock.run_for`;
  a touch test marks `browser_context_args(has_touch=True)` and touches through
  the browser's own (`Input.dispatchTouchEvent`),
  the page's clock running its timer.
  `tooltip(page)` gives the box while it shows, `tooltip_at(page, sel)` says
  "above" or "below" the button of `sel`, inside the window and, in a modal dialog, in it,
  its text the button's `data-tip`;
  `lacking_tooltip(page, where)` looks at every icon-only button and summary
  the page shows now and names what has no `data-tip`, no name, a `title` of the
  browser's beside it, or a tip that is neither its description nor its name.
  A test of a button reads its tooltip from `data-tip`, never from `title`.
  The browser's own hover follows a scroll a moment after it
  (`:hover` waited for with `wait_until`), and its scroll event comes with its next frame.
- **The levels of the page's headings** (`heading_levels`, `HEADINGS`,
  `HEADING_LEVEL` of `helpers.py`, AP UiCleanup, Block 8; `test_headings.py`,
  and the help of the messages in `test_toast_help.py`):
  the headers have four levels (`docs/ui-internals.md`, "Headers and their levels"),
  and `heading_levels(page, where)` is the one walk of them:
  it reads every heading the page draws now, in the order of the page
  (a heading in a closed fold or not drawn is left out, one that only a screen
  reader meets is not), takes each for its kind by the page's own classes
  and places (the product's `h1`, a page's `h2`, a card's `h3`, a group's `.group-title`,
  a caption's `.caption`; a dialog's, a panel's and the scheme editor's own are
  a page apart or stay what they are), and answers what it saw (a dict a heading:
  kind, tag, level, text and its look, for a test that compares the looks of a kind)
  and what is wrong with it:
  a title that is not the element of its level (a caption is an `h4`, an `h5`
  inside a box of `group_boxes`, the repair box; in a room's tile a group's title
  and a caption are each a level lower), a heading of no kind (a new plain
  `h4` fails here until it takes `GroupTitle` or `Caption`), a first heading
  of the page that is not its `h1`, and a level that rises by more than one
  within the page's outline or a dialog's, where a level may fall by any steps.
  `test_headings.py` walks the states that show each kind
  (a Cube's card open and closed, a room's configuration and repairs,
  every page of the main area with a user's and an integration's panel open and
  the update's history, the Cube's repairs open on Cube settings, where the panel
  stands in no card, and under Cubes, the sign-in card, the first owner's card,
  a Cube in error, the app's page with a
  server's Info) and, in each,
  runs axe's own rule of the order beside it:
  `axe_results(page, options={"runOnly": {"type": "rule", "values": ["heading-order"]}})`.
  A test of a new title walks it there and not by a selector of its own.
  `test_long_headings_fit_at_390` takes the same states
  (`main_states`, `cube_in_error_states`) and checks in German, French and
  Polish that each heading ends within the window and is not cut.
- **The stream watched** (`Stream`, the fixture `stream`):
  every page of the page fixture has `PAGE_KIT` before its own scripts,
  which records each event the page's listeners take,
the server's and the test's, in order,
  with how many times the page handed it to the log (`MassimoParts.log.event`).
  `stream.mark()` says "from now on";
  `stream.wait(what, kind, match=…, mark=…, server=…)` returns the first match
  from the mark and skips the rest,
  and on a timeout says what did come since the mark.
  A mark holds within one document.
- **A log of the test's own lines** (`isolate_log(page, reads)`):
  the lines of the events the server sends are kept out of the log
  (the page's other work on them goes on),
  and the log's reads of the Cube are answered with no line,
  so that the log starts empty and `.first` of a kind is the test's;
  a test that answers the log's reads itself gives no `reads`.
- **The log live** (`wait_log_live(page)`):
  the page leaves a stream's first 1.5 s out of the log,
  the burst of states a connection starts with,
  and only for `state` events.
  A probe that the log never shows is sent until the page hands one on to the log,
  in place of a fixed wait of 1.6 s.
- **The log's open alerts answered** (`AlertsStub(page, alerts)` of `helpers.py`,
  AP OpenAlerts, Block 3):
  `GET /api/v1/log/alerts` and `POST …/{id}/settle` answered from the test's alerts
  as the server answers them, in place of the server's own:
  each alert a dict of the answer's fields,
  with `seen`, `settle` and `line` (its event as `GET /api/v1/log` lists it)
  as the test gives them;
  without `seen=true` the seen ones are left out and none says `seen`,
  without `lines=true` none has its line;
  a settle takes an alert with `settle` out of the list,
  and refuses one without (409) and an id not listed (404),
  each with its code, its params and the server's English error.
  With `limit` it answers by the page, a device's flag on the first alone;
  `pending` and `unread` set to `True` are the answers of a server
  that works the alerts out, and of one that found none as far as it read.
  `level` is the worst of all of them.
  `limit=<n>` answers pages of that many, by the request's `before`,
  with `more` and `next_before`,
  and `pending` set to True the answer of a server that works the alerts out
  (AP AlertsStored).
  The test changes the list as it goes, and the page shows it at its next read
  (`MassimoParts.log.loadAlerts()`, the poll);
  `asked` keeps the reads' addresses, `settled` the ids settled,
  and `off()` ends it.
  A server set has no alert of a kind a person settles to give,
  and its own alerts change with the run (`test_log_alerts.py`).
- **One safe route** (`safe_route(page, pattern, handler)`):
  on Playwright's error in a handler the request is aborted:
  where the page closed with it on its way or it was answered already,
  the abort fails too and nothing more happens;
  where the page still waited for it,
  as when the server did not answer `route.fetch()`,
  the abort goes to the guard, which fails the test.
  Anything else the handler raises goes to the guard as well,
  and the request is aborted.
  The guard's problems are printed as they come,
  and a test that fails first carries them in its report.
  A request is answered already where the handler took it up
  while the page's last route went (`page.unroute`, `unhold`):
  Playwright then lets the request through itself,
  and the handler's own answer after it was "Route is already handled!",
  raised at the test's next step (AP SteadyTests v1.17, Block 65, D73-A).
  So every route of the suite is `safe_route`'s,
  the kit's own (`hold`, the ticket's of `used_ticket`) and the tests',
  but for a context's route set before its page opens.
  A removal of one such route takes what `safe_route` returned
  (`page.unroute(pattern, routed)`, `unhold`'s handler),
  or the pattern alone:
  the function handed to it was never routed itself,
  and a removal by it removes nothing and leaves the route on the page;
  `test_settings.py` fails on such a removal anywhere in the suite.
  A `stub_for_life` route, a stub of what the server does not have,
  is not removed at all ("A stub for the page's whole life");
  the three `test_integrations.py` stubs of `GET integrations/{GUARD_IG}`
  still remove theirs, and wait with `taken`.
- **A save the server does not take** (`Refusal`, `message_line` of
  `helpers.py`):
  `Refusal(page, pattern, method, armed=1, answer=None, match=None,
  status=401, error="unauthorized", watch=None)` is a `safe_route` that
  counts the requests of the method in `sent` and answers the next `armed`
  of them with the status and `{"error": …}`, the others going to the server
  or to the test's `answer`; the test sets `armed` again for the next ones it
  wants refused, and `match` narrows which requests count.
  A refusal that is not a 401 is written to the console by the browser, which
  the guard fails unless the test lists it: `watch` does.
  The page says the error as the server worded it,
  and `message_line(page)` reads what it says on the message line, `""` while
  that line is hidden, which `settled` waits on.
  A failed save's line and what takes it back (AP UiCleanup, D127-A) are read
  so in `test_preferences.py` and `test_log_alerts.py`,
  where the next push or mark is the one that works:
  a take-back is read once the page has taken the answer (the store's own
  state, or `frames(page)` after the response), never after a fixed time.
  The refusals of a 401 (`test_sign_in_resend.py`) are the same class.
- **A stub for the page's whole life** (`stub_for_life`,
  `stub_integration_users` of `helpers.py`):
  a stub of what the server does not have,
  an integration's user and its keys,
  is a `safe_route` that the test never removes.
  The page and its context are the test's own, one each and closed after it,
  once its guard has looked (`page` and `new_context` of `conftest.py`
  are function scoped), and the route goes with them.
  `stub_for_life(page, pattern, answer="[]", status=200, handler=None)`
  answers a pattern with a JSON text or a value, or by a handler of the test's;
  `stub_integration_users(page, handler=None)` is it for the sessions,
  keys and identities of the users `INTEGRATION_USERS` lists
  (`/api/v1/users/{INTEGRATION_UUID}…/`), the stub of `test_folds.py`,
  `test_group_title.py` and `test_users.py`'s tests of those users.
  A route removed in the test's `finally` is removed while the page may
  still ask for what it answers,
  and the server, which has no such user, answers that with a 404,
  which the browser writes to the console and the guard fails.
  A user's panel that is open reads its keys and identities as it opens,
  a frame after the click, and again at every read of the users
  (`reads` of `admin/store.ts`): System settings shown again, which
  `open_system_panel` does for each panel it opens, or a change made in
  My profile or in Integrations.
  The panel stays drawn, hidden, when the test moves on to Rooms,
  until a read of the users lacks its user,
  and no wait of the test ends those reads:
  `open_system_panel` returns at the click, and the panel's box is there
  before its read is sent.
  A wait that ends the reads before the removal does not cover it either:
  `answered` waits for the reads that start within its quiet time,
  not for one the page starts later.
  `test_new_api_key_is_a_closed_fold_at_the_top` removed its stub 10 ms
  (1100-de) and 48 ms (390-de) after the panel's own read was sent,
  as the timeline of 2026-12-12 shows, and failed on CI in 390-de and 390-en
  with one console line, a 404, and nothing else;
  with the server's answer to `GET /api/v1/login/providers`,
  the last read of `loadUsers`, after which the open panels read again,
  0.9 s late, it failed the same way in both of its runs
  and named the phone user's `…/tokens`,
  and the same test with the stub kept passed.
  The sweep took the seven tests that stub those users:
  `test_folds.py`'s, `test_group_title.py`'s and five of `test_users.py`,
  those that close their panels before they end among them,
  so that all seven are alike.
  The three tests of `test_integrations.py` that stub
  `GET /api/v1/integrations/{GUARD_IG}` and remove the route in their `finally`
  are the same class:
  the integration's panel reads its details as it opens and at each showing of
  System settings.
  They wait for their last read with `taken` before they end,
  which keeps the margin, and stay as they are.
  A test that wants the server's own answer back takes a route of its own,
  closes the panel that reads it, calls `answered(page)`,
  and only then removes the route by what `safe_route` returned:
  a panel left open reads again at every `reads.value++`,
  and `answered` does not cover a read the page starts later.
- **The guard's console line** (`conftest.py`'s page fixture):
  a console error the guard fails on names the URL the browser reports
  for the line (for a failed load, the resource),
  `console: <text> (<path and query>)`, Chromium's own location of the line
  and no host or port:
  a refused request of the page's says which one it was,
  where the text alone, "Failed to load resource: the server responded with a
  status of 404", did not.
  For a `console.error` of the page's own code the location is the script
  that logged it (`/app.js`), not a resource.
  The path and query only, and the five filters of `test_admin_updates.py`
  drop the problems that hold `"status of 500"` or `"status of 403"`,
  the text of the failed load, so that an id, a time or a ticket in the
  path or query cannot hide another error.
  `test_connect.py` keeps its own console handlers, which add the text
  without the location.
- **The host's console lines** (`HOST_NOISE` of `conftest.py`,
  AP SteadyTests, Block 18):
  the guard does not count a console error of the host's as the page's.
  Chromium fails the requests in flight with `net::ERR_NETWORK_CHANGED`
  whenever an address of the host's network changes,
  as another session's Docker network comes or goes, loopback requests too,
  and neither Playwright nor Chromium documents a launch option against it.
  A test that fails meanwhile carries the lines in its report.
- **Waits and cleanups:**
  a wait that returns whether it was met is asserted where it is called
  (`assert wait_until(…)`, `assert scroll_settled(…)`, `assert wait_held(…)`),
  so that a timeout fails there and not three steps later;
  a `wait_until` that gives up returns a false `NotHeld`, not `False`,
  whose `repr`, which pytest shows for the failed assert,
  says the last value the expression gave, cut at 150 characters,
  and the wait's seconds, so it is never compared with `False`;
  a look of a wait that looks again which throws,
  as a read of an element the page has not drawn yet does,
  is a look that does not hold (`looked`, AP SteadyTests v2.3, Block 9):
  `wait_until`, `settled`, `fixed_read`, `Stream.wait`, `ApiReads.answered`
  and the bubble's waits look again,
  and where their last look threw, they raise `LookThrew` with its error
  rather than return what they saw,
  so that an expression with a typo still fails with its JavaScript error,
  after the wait's seconds;
  a closed page and an expression that does not parse (a `SyntaxError`)
  fail at once, and a name not defined is looked at again,
  since a script the page loads later may define it;
  a cleanup's step is `undo(what, call)`,
  which takes a 404 (or the statuses given) for nothing to undo
  and fails the test on anything else, naming what it could not undo;
  `cleanup(*steps)` runs every step of a cleanup, one that fails among them,
  and raises the first error once all have run.
- **A second ask on the same page** (`reboot_says` of `test_error_texts.py`):
  a helper that answers a route,
  shows the view and reads what the page drew names what it waits for,
  the text of that answer, in a parameter with no default;
  a second ask on one page waits for what its own answer says,
  never for what any answer says.
  A wait that the first answer already meets (the reboot's last failure,
  `includes('exit status 1')`, a list's `length > 0`, a view's visibility,
  which `show_view` waits for alone) returns before the page draws the second answer,
  and the read that follows it has the first's text:
  `test_kept_errors_in_the_page_language[1100-de]` failed so on CI, 2026-12-12,
  its second answer's text expected and the first's read.
  With the second answer drawn 1.5 s late,
  the old helper failed the test in 1100-en and 1100-de,
  and with `want` given for both asks it passed in both.
  The sweep of `tools/ui-test` for the shape found that one: `restart_says`,
  `software_says`, `wait_state`, `msg_is`, `keys_msg_is`,
  `values_are` and `rows` name their text or count,
  `refused_line` waits for a text other than the one before its ask,
  `press` for a value other than the old one,
  `wait_toast` for the text of its own,
  `close_toasts` between two asks of the same text,
  a copy empties the clipboard before each (`test_copy.py`, `test_connect.py`),
  and `wait_held` on one list is asked again after `answer_all`
  or `release_settings` emptied it.
  A new helper of this shape takes its text as a required parameter.
- **A view shown again, without a click** (`show_view_again` of `helpers.py`,
  `test_the_restart_question_goes_when_the_restart_is_not_offered`):
  a question that floats from its button (the restart's, the reboot's,
  Update's) is closed by any click outside it (`popup.ts`),
  and `show_view`, which clicks ☰ and its entry, is such a click.
  A test that shows the page again, to have it read its answers anew,
  and then waits for "the question gone",
  waits for a state that held at the click, before the answer was drawn:
  the wait returns at once, and the check after it
  reads the page before the stub's answer has come.
  `show_view_again(page, view)` calls the page's own `showView`
  (the `viewshown` event its loaders read again at) and clicks nothing,
  so that the question can only go with the answer.
  The wait is then for all of what the answer draws, in one look:
  the question gone and the button given up (the class `hidden`),
  and the reason, or Take the reboot back, in its place.
  The page draws them in one synchronous step,
  and the failure's text reads the same parts when the wait gave up.
  With the answer drawn 0.6 s late (a script that wraps the page's `fetch`,
  for the proof alone), the old restart and reboot tests failed
  ("the reason in its place", "the reboot that waits") in 390-de,
  and the new ones passed in it.
  The sweep of `tools/ui-test` for a script's `showView` in a test
  that has a question open found four:
  the restart and the reboot tests of `test_maint_updates.py`,
  `test_software_keeps_a_selection_and_its_question_through_a_load`
  and `test_maintenance_keeps_what_it_holds_through_its_reads`,
  which had the raw call and take the helper.
  The other calls of the form (a page a role may not open,
  a page left and come back to, a card's own form)
  are about the change of page itself and keep theirs.
- **The password dialog settled** (`ask_from` of `helpers.py`, `ASKED_FROM`,
  `test_password_ask.py`):
  the dialog that `MassimoParts.askPassword` opens is open,
  its field visible and focused, at the draw that opens it:
  `dialog.show()` gives the field the focus there.
  The form's `useEffect` (`passwordask.tsx`) gives it the focus again,
  and a passive effect runs after the next animation frame and a task
  (Preact's `afterPaint`), so that it lands a frame after the dialog is open;
  no signal shows that it ran, since its focus changes nothing
  on a field that has the focus already.
  A test that moves the focus to a node outside the dialog
  right after the open (a node an extension adds to the body)
  and then reads it can meet that second focus between its own and its read
  on a loaded runner:
  `test_an_escape_from_a_node_of_the_body_leaves_the_dialog` failed so on CI
  (`assert 'password-ask-input' == 'ext-field'`, 1100-en and 390-de,
  2026-12-18; both passed in the retry).
  `ask_from(page, user)` opens the dialog from a control of the page's own,
  `#ask-opener`, which has the focus and keeps the answer in `window.__answer`,
  waits until the dialog is open and its field visible,
  and then for the draws that carry the late focus (`frames`), never for a time.
  The four tests of `test_password_ask.py` that open the dialog this way take it
  (the modal and top-layer look, the browser's close request,
  the Escape from a node of the body, the Escape over a later dialog).
  The other tests that ask for a password only fill the field,
  click, or press a key that the dialog hears wherever the focus is,
  or wait until the field has the focus (`answer_ask`, `wait_until`),
  so the late focus lands on the field they use or on the document, harmless.
  The page's own late focus stays as it is:
  the contract has a part focus in a layout effect,
  and a change of the part is a decision of its own.
- **The scale** (`scaled(seconds)`, `UI_TEST_SCALE`, AP SteadyTests, Block 3):
  each wait of the suite lasts its seconds times `UI_TEST_SCALE`,
  a positive number,
  as `MASSIMO_TEST_SCALE` does for the Go tests:
  the kit's `wait_until`, `settled`, `wait_held`, `scroll_settled`,
  `animations_done`, `Stream.wait`, `ApiReads.answered`, `wait_log_live`,
  the folds' helpers and
  the page fixture's waits for the tiles and the stream,
  and every Playwright call and request of a test's own (AP SteadyTests v1.9,
  Block 46, D41-A):
  - a call that states no time takes the page's default,
    5 s (`PAGE_SECONDS`) scaled: an action's element, a locator's `wait_for`,
    `wait_for_selector`, `expect_request`, `expect_response`,
    `goto` and `reload`.
    `page_defaults(context)` gives it to every page of a context at the page's start,
    popups among them, and counts its reads (`ApiReads`);
    `new_context` of `conftest.py` does so for every context of the suite,
    the page fixture's among them.
    It is the page's default, not the context's,
    which `route.fetch` would take too and so keeps Playwright's 30 s;
  - a longer wait states its seconds, `timeout=scaled_ms(10)`,
    and a call within a look of `settled` takes `look_ms()`, 1 s scaled,
    so that an element drawn anew meanwhile fails that look rather than
    waiting out the page's default (`open_details` opens a list within such a look);
  - the page's start after a load, a reload or a sign-in of a test's own is
    `wait_rooms(page)` ("The page's start");
  - a request of a test's own to the server or the fake Cube's control goes
    through `api_call` or `api_open` of `conftest.py`, 5 s scaled where it
    states no seconds;
  - a loop of a test's own is one of the kit's waits: `settled` for a look,
    one that answers the held routes or moves the page's clock on among them,
    `wait_held` for requests;
  - a page script that gives up takes its time from the test (`scaled_ms`),
    as `QUIET_JS`, `toggle_fold`, `POLL_ENDS` (`test_log.py`) and `SHOWN_FOR`
    (`test_copy.py`) do.

  So a call site gives the time a thing takes on an unhurried machine,
  and a slow or loaded runner sets more.
  Where it is not set, `run.sh` takes the host's load per core,
  by the Go kit's rule (AP SteadyTests, Block 33; [docs/testing.md](testing.md),
  "The scale"): the one-minute load average over the CPUs where that is above 1,
  to the hundredth and at most 8, and 1 otherwise or where it cannot be read;
  a value given wins,
  and the run's first line names the scale and where it came from.
  CI sets 1 (`ci.yml`, `ui-soak.yml`).
  A run beside other sessions' suites waited at scale 1 before,
  and a wait that held on an idle host timed out (AP SteadyTests v1.5,
  Block 32).
  `run.sh` refuses a scale that is not a positive number,
  and its retry, which runs with the trace,
  runs at four times the scale given:
  with the trace, a test's set-up took up to 3.8 times as long (2026-11-26).
  A window that waits for nothing to come is not scaled:
  `ApiReads.answered`'s quiet time, `scroll_settled`'s still frames,
  a fixed `wait_for_timeout`, the looks for something that must not come;
  nor a delay that a test plants,
  nor a time of the page under test that a test sets.
  The idioms guard counts a literal timeout of 1000 ms or more and a deadline
  of a test's own on the host's clock ("The old idioms counted").
  Before Block 46 a `timeout=` handed to Playwright took no scale:
  162 lines of 36 files of the suite stated `timeout=10000`,
  and a slow runner at scale 2 waited 10 s at them as an idle one did.
  With the page's request for what changed between two backups
  (`test_backups_of_a_cube_not_served`) sent 12 s late at scale 2,
  the old test failed three runs of three at its 10 s,
  and again in the retry at scale 8;
  the new one passed three of three (1100-en, 2026-12-05).
- **The page's start** (`wait_started`, `wait_rooms`, AP SteadyTests, Block 3):
  the page fixture and `own_page(…, token=True, ready="started")`,
  and a test with `wait_rooms(page)` after a load,
  a reload or a sign-in of its own (v1.9, Block 46),
  wait 30 s (scaled) for the room tiles,
  longer than the page's own limit of a read (`API_WAIT_MS`, 20 s):
  a read the server answers late is the page's to give up,
  and the page then says so on its message line.
  On a timeout the failure names the API reads still open (`ApiReads`)
  and the message line, so that it says which read the start waited for.
  What a reload brings is waited for too,
  not looked at once when the page is shown:
  the page's start goes on after it (`test_header.py`).
- **The stream's burst** (`burst_in`):
  a stream opened without a cursor starts with a state per device,
  which the page takes up over what a read started meanwhile answers.
  The page fixture, `own_page(…, ready="started")`,
  `reload_with` and `started_again` therefore wait,
  after `state.eventsOpen`, until `eventsLast` holds every Cube with devices:
  the server gives the cursor's id with the last state of each Cube,
  and a Cube without devices has neither.
  `test_a_device_box_keeps_what_is_typed` failed so once in CI:
  a name its own route gave was drawn over by the burst's.
- **The page's start after a sign-in** (`started_again`, `stream_tickets`,
  AP SteadyTests v2.8, Block 24):
  a test that checks what the reads after a sign-in of its own bring,
  the user's settings or the notice of the changes not saved,
  takes the stream's tickets (`stream_tickets`) before the sign-in
  and waits with `started_again` for a ticket asked for after it and the stream open.
  The page asks for that ticket last,
  once who is in and the settings are read and applied (`login.js`,
  `afterLogin`, `loadMeAndPreferences`).
  `state.eventsOpen` alone is no such moment where the session ended on a running page:
  its stream stays open behind the sign-in card,
  and the wait returns before the settings are read.
  `test_a_kept_change_gives_way` read the notice so on the same page,
  "the notice: []", three times in CI on 2026-12-09;
  with the settings' read after the sign-in held back 1.5 s,
  its same-page cases failed three runs of three so,
  and with `started_again` all four passed three of three (1100-en, 2026-12-10).
  `sign_in` takes it ("The sign-in").
- **The sign-in** (`sign_in`, `expire`, `sign_out_asked`, `sign_off`,
  `sessions_of`, AP TestHelpers v1.1, Block 4):
  one helper signs in, where six had grown
  (`test_login.py` and `test_sign_in_resend.py` had their own)
  and about forty tests filled the card by hand.
  `sign_in(page, user, password)` takes the card's password way,
  `sign_in(page, key=True)` its API key's way
  (`key=True` is the suite's owner key, a string another key).
  It waits for the card open first,
  takes the stream's tickets (`stream_tickets`) before the submit,
  and waits after it as `wait` says:
  - `"rooms"`, the default: the card closed,
    the page's start over (`started_again`) and the room tiles (`wait_rooms`),
    the page a test goes on from;
  - `"started"`: the card closed and the start over, without the tiles,
    for a page the sign-in leaves on another view (the log, Notifications);
  - `"scoped"`: the card closed and the start of a user bounded by a stay
    over (`own_page`'s `ready="scoped"`), without tiles or a Cube stream,
    for a guest with no stay;
  - `None`: the submit alone, for a sign-in that is refused,
    one whose request the test holds,
    or a wait of the test's own,
    as `started_again(page, seen, before + 1)` where a ticket refused before
    is asked again (`test_stream_ticket_waits_for_the_sign_in`).

  A test of the card itself (the keep slider, the eye, the busy state,
  what a refusal keeps) fills and submits by hand
  and says why in a comment.
  A new way to sign in extends `sign_in`, and no test fills the card
  for a sign-in of its own.
  There is no fixed pause after it.
  The old one waited a second after the stream opened (`wait_for_timeout(1000)`),
  so that a second start would have asked by then,
  and stood in for the wait that `state.eventsOpen` could not give
  on a page whose session ended while it ran.
  A test that counted on that second waits for what it checks:
  `test_sign_in_starts_the_page_once` for `answered`,
  the reads of the start answered and none begun,
  `test_a_rule_changed_just_before_sign_out_is_sent_first`
  and `test_a_rule_changed_before_another_users_sign_in_is_dropped`
  for the rule's second passing at once (`page.clock.run_for`)
  and the answer of a PUT, had there been one,
  `test_integrations.py` and `test_unsaved.py` for `started_again`,
  whose ticket the page asks last, and for `answered`.
  `expire` asks for the sign-in with a session the server does not know,
  `sign_out_asked` signs out through the leaving dialog where it asks,
  `sign_off(page, how)` ends the session as `how` says,
  `"sign-out"` or any other, expired,
  and signs the operator in, the tiles shown,
  `sessions_of(user)` reads a user's live sessions from the server.
- **The near-copies of helpers** (`remove_user`, `revoke_keys`, `answer_all`,
  `own_page`, `me_route`, `stub_creation`, `expert`, `is_read`, `FAKE_BRIDGE`,
  AP TestHelpers v1.1, Block 5):
  each had two or more copies in the test files, alike and not the same,
  and each is one helper now, the general form, the caller's need an option.
  - `remove_user(name)`:
    the user gone again, none being fine;
    `test_failed_sign_ins.py`'s `removed` was it too.
  - `revoke_keys(label, exact=False)`:
    the operator's keys whose label starts with `label`,
    or with `exact` whose label is `label` (what `test_admin_updates.py`'s `revoke` did).
  - `answer_all(held, body="{}", status=200, page=None, until=None, why=…)`:
    the held routes fulfilled with a stub, a body that is no string sent as JSON;
    with `until`, a script of the page awaited after it
    (the tile of `test_room_more.py` no longer turning).
    It is `answer_all`, not `answer`,
    since the test files name a route handler `answer` in 25 places
    and the guard of local definitions would take each for a copy.
  - `own_page(new_context, guard, watch, me=…)`:
    the starters of a page of its own, `owner_page` and `server_page` among them.
    Without `me`, a bare page, not loaded, without a token (`new_page`, `own_page`);
    with `me` (a dict, a function, or None for the server's own answer),
    the owner's key as its token, who is in stubbed from the start, and the page loaded
    (`start_page`), at `url`, in the app with `app`, under the clock with `clock`,
    with a script of `init`, and options for the context after them.
    `token` says the key without `me`,
    and `"first"` at the first load alone (`leaving_page`);
    `ready="card"` loads the page and waits for the sign-in card (`fresh_page`),
    `ready="started"` for the tiles and the stream;
    a string `token` is another key, with `ready="started"` as `owner_page` had it.
    `bridge` is the whole configuration of the app's bridge (the Connect page),
    `bridge_token` and `more` the server's configuration with `app`,
    `address` an addition to the url,
    `fresh_preferences` the server's preferences cleared first (`server_page`).
    A starter that stays in a test has a comment that says what `own_page` lacks for it.
    `page.requests` notes the requests in every case.
  - `stub_creation(page, posts=None, stage=None)`:
    the creation stubbed;
    `posts` takes the URLs of the POSTs,
    `stage` has its `"me"` set to None at the first.
  - `expert(page, on=True)`, `is_read(end, method="GET")`:
    the superset of the two each had; `me_route` and `FAKE_BRIDGE` came with `own_page`.

  A caller that needs more extends the helper with an option, and writes no copy.
- **The helpers the test files shared** (AP TestHelpers v1.1, Block 6):
  test files imported 173 names from one another,
  so that running one test file imported the other test module with it,
  its fixtures and its module-level state.
  Every helper, constant and class so shared is in `helpers.py` now,
  or in `conftest.py` where it calls the server's API (`api_call`, `URL`),
  under a name of its own, the test files taking it from there.
  The groups of the index are the families:
  the first owner's card, the integrations the pages show,
  the notifications' page, the OIDC provider,
  the password's eye and its rule,
  the preferences on the server, the server backups' page,
  the reboot and restart pages, a room's problems on its tile head,
  a room's tile and its configuration, and the small ones.
  - Names that were too short for a kit got the page's or the test's word:
    `sent` is `requests_noted`, `text`, `rule_words`, `said` and `t` are `page_text`,
    `clean` is `backups_cleaned`,
    `OPEN` of the first owner's card is `OPEN_SERVER` (the kit's `OPEN` is the page's words),
    `CARD` and its kin are `BACKUPS_CARD`, `BACKUPS_API` and so on,
    the two `TILE`, the two `AVAILABLE` and the `ROUTE` took the page's name.
    A name that another test file defines for a thing of its own
    (`first_room` of `test_pairing.py`) is not the kit's:
    `cfg_room` of `test_unsaved.py` is `first_thermostat_room`,
    and `head_icons` of `test_rooms.py` is `head_problem_icons`.
  - Two constants were the kit's already:
    `DIALOG_OPEN` of the first owner's tests and `DIALOG` of `test_unsaved.py`
    are the sign-in card's and the leaving dialog's
    (`DIALOG_OPEN`, `LEAVING_DIALOG`, once private to `helpers.py`).
  - `provider`, the OIDC fixture, is `conftest.py`'s,
    where pytest finds it by name for every file that asks for it,
    and `FakeProvider` and its constants are `helpers.py`'s.
  - Merged into one:
    `open_tab` and `config_tab` are `config_tab(tile, tab)`,
    `restart_route` of `test_maint_updates.py` and the inline restart handlers are `stub_restart`
    (its answer may be a function that gives one at each read),
    `calls` of `test_connect.py` is `bridge_calls` and `restored` of `test_cube_problems.py` is `cubes_restored`,
    `summary_icons` is `cube_problem_icons` and `head_icons` of `test_confirm.py` is `head_problem_icons`,
    both on `sign_icons`, and `push_read` is `request_taken`.
  - A helper that only one file uses stays in that file.
  The list of imports from another test file, `cross_imports.txt`, is empty,
  and the guard fails a new one.

- **The page's reads all answered** (`answered(page, held=…)`, AP SteadyTests,
  Block 4): the one wait for a page that has read all it reads now,
  before a test counts what an action read ("one read",
  "nothing read") or checks what the answers drew: every read of the page's own,
  to the API and to `/healthz`, has its answer,
  but those of the routes the test holds (`held`,
  a list it may add to meanwhile),
  and for 200 ms none has started or ended and the page's height stood still.
  A read the page starts only after another has answered,
  the next of a burst (`shared/burst.ts`),
  the next of the page's start (`app.js`, `init`) or a load an answer sets off,
  comes within those 200 ms and is waited for in turn.
  The waits before it did not follow one:
  a request of the test's own that overtakes the page's
  (`test_maint_updates.py`'s `fetch('healthz')`) returns before the next read starts,
  and `ApiReads.answered`,
  which looked at the reads in flight at the start and the end of its quiet time,
  let a read start and end inside it;
  of four reads chained 150 ms after each other's answer,
  they returned after none and after one,
  the new wait after all four (three runs each, 1100-en, 2026-11-26).
  It reads the `ApiReads` that `page_defaults` makes for every page at its start
  (`api_reads`), measures its quiet time from the test,
  so that a page under a paused clock is waited for too,
  and fails naming the reads still open;
  the 200 ms are not scaled, its ceiling is.
  `ApiReads.answered` is the same wait, for a test that makes its own.

  A row whose top a later measure is compared with (`row_top`) is measured after it,
  on Maintenance too:
  the Software update card draws its channel and automatic rows
  only once two reads have answered, the versions and then the settings,
  the second sent when the first has answered (`onView("maint")` of `software/index.tsx`),
  and a wait for a value that the Limits card's or the Cube intervals' own read brings
  returns before the second.
  The rows push every row below them down by their height, 194 px on CI,
  so that a row measured before them was that far above where it stood after:
  `test_a_saved_line_names_its_value_and_fades` failed on CI,
  1100-en, 2026-12-25, and passed on the repeat:
  "the alert's row still while the save runs: 1913.65625 after 1719.875",
  and `test_the_default_comes_first_and_is_sent_as_null` measured its row the same way.
  With the versions' read held until after the first measure both fail at once,
  and with `answered(page)` before it both pass with that read answered late.

  A page that is scrolled is waited for too, where its cards grow as their reads answer:
  the personal page's draw in three waves after ☰ → Personal settings,
  the settings' and the user's reads, then the providers', then the keys' and identities',
  each sent when the one before has answered,
  and the page is 325 px taller at 390 px by their answers.
  A page scrolled before they have drawn is moved on by the browser's scroll anchoring,
  by what grew above its view (300 to 424 at 390 px), and stays there,
  so that a wait for `scrollY === 300` ran its five seconds out:
  `test_a_menu_in_the_header_leaves_the_page` failed on CI, 390-en, 2026-12-26,
  "the sections menu under its button: the page scrolled", and passed on the repeat.
  Its wait looks every 200 ms, and its first look comes before the scroll event
  that sets the header's class, so that the next look is the one that sees the page moved.
  With the page's reads answered 60 ms late (a route) the old test failed with that line,
  with 100 ms late on "the page stays where it was" (424),
  and with `overflow-anchor: none` as a rule of the style sheet the page stayed at 300,
  as it grew;
  the new test, which waits for the reads (`answered`) before it scrolls (`scrolled_to`)
  and names the scroll and the class where it fails,
  passed with the reads on time and 60, 100, 150 and 400 ms late.

  A read that the page's document had open when the main frame got a new document,
  by `page.goto` (one that loads from the network, not `about:blank`),
  `page.reload()` or a link, is forgotten, not waited for.
  Playwright says neither `requestfinished` nor `requestfailed`
  of a request that the unload cut off (Playwright 1.64, Chromium 156):
  of a PUT the server took 0.3 s or 2 s to answer, in 20 runs of 20,
  and of one a route holds as well,
  where it says `requestfinished` of one the server answered at once,
  in 20 of 20.
  `ApiReads` kept such a read open for good, and `answered` gave up on it:
  the page's debounced PUT of the user's settings (`schedulePreferences` of `login.js`,
  a second after a change) was unanswered when
  `test_a_closed_panel_reads_no_identities` went to the page again,
  and failed "still open PUT …/me/preferences/ui" (1100-en on CI, 2026-12-12).
  The page's pagehide request, which `flushPreferences` sends with `keepalive`,
  gives no Playwright event at all and is not involved.
  - `ApiReads` forgets what is open at the main frame's `framenavigated` that
    follows a request for a document of that frame,
    and it counts the new document's reads from then on:
    the first of them comes after that event (400 navigations in a row,
    an init script's the earliest possible, and a route on the page).
    A hash change and `history.pushState` are `framenavigated` as well,
    ask for no document, and forget nothing:
    a read of the same document is in flight still.
    A request for a document that brings none ends without a commit:
    its response says so (a 204 or 205, a `Content-Disposition: attachment`),
    or it fails with `net::ERR_ABORTED` (a type the browser downloads, a zip),
    and its mark is dropped then,
    so that a hash change after it forgets nothing either.
    It is not dropped at the end of the request:
    the order measured is the response, the commit, then the end,
    which nothing guarantees for a small document,
    and a mark dropped at an early end would leave the reads of the left document open.
    A request that fails with the error page in its place (a refused address)
    keeps its mark, and the page's reads are forgotten with the error page;
    a redirect's next request, or another goto, takes the mark's place.
    A navigation request whose frame Playwright does not have yet
    is no request of the main frame:
    `request.frame` raises for a popup's first.
    A `goto` to `about:blank` or a `data:` URL sends no request:
    its reads wait for the next navigation that loads from the network,
    whose commit forgets them.
  - A test needs nothing of its own for it:
    `answered(page)` after `page.goto` or a reload is right as it was,
    and no test waits for the push, holds it (`held_timers(page, "push")`)
    or filters the reads still open to get past one that a navigation left.
    A test that checks what such a request did at the server asks the server (`api_call`),
    not the page's reads.
  - `test_api_reads.py` is the kit's own test of it,
    on a page of its own at a host that does not exist,
    whose PUT is held (`hold`): for a goto to another address,
    to the same one and a reload,
    the held PUT of the left document is gone from the reads,
    and the new document's first read is open until it is answered;
    a hash and `history.pushState` keep a read open,
    and so does a hash change after a request for a 204, a 205,
    a download or a zip.
    A route cannot make a document end before it commits,
    so that order is replayed to the listeners with stand-ins,
    as is a request whose frame is not available.
    On `ApiReads` as it was,
    the six navigation cases failed with the line of CI.
- **The request itself** (`wait_held`, `sent_requests`, AP SteadyTests,
  Block 13): a check of what a request carried,
  or that a write was not sent again, waits for the request,
  not for what the page draws before it sends it, nor for a fixed pause:
  the automatic update's window comes up before its setting's PUT (`test_update.py`),
  and the page pushes its settings a second after a sign-in where the server
  held none of the user's or a push waited for the sign-in,
  after the stream is open,
  the moment a test of a sign-in ends at otherwise (`test_sign_in_resend.py`);
  a request a test stubs reaches its stub before the test goes on and its route goes,
  or it reaches the server (`test_admin_updates.py`'s restores).
  `wait_held(page, sent, n=…)` waits until the list holds n requests:
  one a route of the test's fills as it answers (`hold`, a stub's own list),
  or `sent_requests(page, method, pattern)`,
  the page's requests as it sends them,
  for one that no route of the test's notes.
  A list a route fills is read after the wait, not after Playwright's
  `request` event of it, which comes before the route runs.
- **The answer taken** (`taken(page, predicate)`, AP SteadyTests v1.1,
  Block 13): a check of what an answer drew, or that it drew nothing,
  and a step the answer must come before,
  wait until the page has read the answer's body, not for the answer alone:
  Playwright's `expect_response` returns once the answer's head has come,
  and `.finished()` once its body has, on Playwright's side;
  the page reads the body later and goes on with it in that turn (`app.js`,
  `apiRequest`), its parts drawing what it brings.
  So a test's next step overtook it:
  `test_pairing_updates.py` told the page a device that joined right after the
  answer of a pairing read, the page then took that answer,
  which listed the devices without it,
  and the device was gone before Playwright looked (1100-de on CI, 2026-11-28;
  it passed in the retry).
  With the page reading that answer's body 150 ms after its head and the test
  looking 300 ms after the join,
  the old wait failed three runs of three and `taken` passed three (1100-de,
  2026-11-28).
  `taken` is `expect_response` for a block, with its answer as `.value`,
  and at the block's end a wait until the page has read that answer's body:
  `TAKEN_KIT`, run at the block's start,
  wraps `Response`'s body methods in the document,
  each noting its answer's URL once the body is read,
  or failed to parse, which the page's code then catches,
  before the page's code that awaited it goes on in the same turn,
  so that what the answer draws is drawn by the test's next call (a part's
  effect after it by `frames`).
  An answer of the same URL whose body the page reads after the block began counts too.
  It holds within one document.
  Every test that waited for an answer as the page having it takes it,
  `.finished()` and `frames` ("its body read by the page too") among them:
  `test_admin_updates.py`, `test_integrations.py`, `test_log_updates.py`,
  `test_login.py`, `test_maint_updates.py`, `test_pairing_updates.py`,
  `test_personal_updates.py`, `test_sign_out_late.py` and `test_system_info.py`.
  A test that waits for what the answer drew (`wait_until`,
  a locator's `wait_for`) or for the page's reads (`answered`) needs none,
  nor one that reads the answer itself (`.value.json()`).
- **A held request let go** (`released(page, route, fallback=False, read=True, **answer)`,
  AP SteadyTests v1.5, Block 32):
  a request the test holds goes on to the server (`continue_`),
  to the test's next route (`fallback`) or with the test's own answer (`fulfill`),
  and the test then waits until the page has taken that answer,
  as `taken` does, before a check of what it drew, of what it did not draw,
  of what the server holds after it, or a cleanup that must come after it.
  The release alone returns once the browser has the request on its way,
  and a look right after it, or half a second's pause,
  saw the page before the answer.
  It waits as long as the page waits for the answer,
  its own limit (`waitOf` of `app.js`, 20 s for most requests), scaled,
  not Playwright's default of 5 s:
  `test_limits.py`'s rows let go each PUT of the settings inside `expect_response`'s 5 s,
  and failed once beside three `go vet` runs,
  its retry at four times the scale passing (2026-11-29).
  The server answering the page's PUT 6 s late failed the old test
  three runs of three at that wait, and passed the new three;
  the page sending its PUT 6 s late fails it as well, at `wait_held`,
  before any release, which is the scale's to cover (`UI_TEST_SCALE`).
  Its answer is that very request's (`r.request == route.request`),
  and with `read` the page's read of its body after it (`TAKEN_KIT`);
  `read=False` for a body the page does not read.
  The sweep took 42 releases in 13 files onto it:
  the 39 on to the server or to the test's next route
  inside a `taken` or an `expect_response` that waited for that answer
  by Playwright's default, 16 of them in `test_limits.py`
  (two of them answer with the test's own in a branch, which goes with them),
  and three with no wait or half a second's,
  the focus after a switch's save (`test_admin_updates.py`),
  a pairing's read (`test_cubes.py`) and French's table that does not parse
  (`test_settings.py`).
  `test_sign_out_late.py`'s and `test_stream.py`'s own `let_go` take it too
  (AP SteadyTests v1.6, Block 38):
  the first answers with the test's body, then waits for the drawing and
  that nothing waits; the second fetches the server's ticket first,
  which it returns;
  `test_log_updates.py`'s `Held.let_go` took it already.
  A release with the test's own answer inside `taken` is answered at once,
  and keeps it;
  a release followed by a wait for what its answer drew (`wait_until`,
  a locator's `wait_for`, `answered`) waits as the suite's other checks do,
  as does one inside a `taken` that waits for a later request;
  and a release in a cleanup checks nothing.
- **A held write** (`unhold`, AP SteadyTests v1.9, Block 50):
  a route that held writes is removed with `unhold(page, pattern, held)`
  in the test's `finally`, not with `page.unroute`,
  which lets a held request through:
  a write a failing test had held would reach the server
  and stay stored there for the tests after it.
  `unhold` aborts each write in `held` that the test did not answer,
  with no console error, then removes the route;
  a held read is let through.
  The route keeps what it holds, in `held` (`hold` does):
  a handler that counts a write and drops its route leaves `unhold` nothing to abort,
  and the removal lets the write through;
  where another route of the test's answers the reads,
  it hands the write on with `route.fallback()` to the `hold` beneath it
  (`test_update.py`, AP SteadyTests v1.11, Block 55).
  Where the read and the write have one address,
  as a device's configuration and its removal have,
  both are held by `hold`, the write's second and with `fallback=True`,
  which hands every other method to the read's beneath it;
  `unhold` of that address removes both (`test_shell_updates.py`,
  AP SteadyTests v2.14, Block 31).
  A route a test never removes needs none of it:
  the context's close at the test's end aborts what it holds.
- **A setting read, not a control disabled**
  (`fixed_read(page, sel, by)`, AP SteadyTests v1.12, Block 56):
  a control saved at once is disabled until the settings are read (`useSetOnceRead`,
  Block 50),
  so a wait for its `disabled` passes before the read,
  and its line read then is the one from before it:
  `test_announce_fixed` read the generic hint at 1100-de and 390-de
  in the soak of 2026-12-07.
  A test of a control that a flag or a variable makes read-only waits with `fixed_read`,
  until the control is disabled and its line
  (the element its `aria-describedby` names) names what decides,
  and gets that line;
  a control that is open waits for what only the read draws:
  its value (`'default'` of a list of steps, never the blank),
  its list's steps, none before it (`read` of `test_cube_intervals.py`),
  or its line's words of the run.
  The sweep found the three tests of a control a flag decides,
  in `test_announce_setting.py`, `test_limits.py` and `test_cube_intervals.py`
  (the poll's and the search's);
  no other test takes a control's `disabled`,
  or a switch's position that is its blank (`useSetOnceRead`'s `blank`),
  for the sign of the read.
  The settings' read held back by 1.5 s in the page, at 1100-en:
  the old announcement's and thresholds' tests failed three runs of three,
  the intervals', which waited for the line already, passed;
  the four new ones passed three of three.
- **The page's read after one of its own** (`hold`'s `after`,
  AP SteadyTests v1.15, Block 63):
  `hold(page, pattern, method, held, sent, after=n)` lets the first n
  requests of the method go through, neither held nor counted,
  and holds those after them,
  for a test that holds a read the page makes after one it lets through.
  A sign-in no longer makes such a pair (AP SteadyTests v1.16, Block 64, D71-A):
  it reads who is in once, before its card closes,
  the key's way with the key itself,
  and a start that waited for the card takes that read;
  a test of that order holds every read of who is in after the submit and checks
  the card open while the first is held (`test_login.py`,
  `test_the_card_closes_once_who_is_in_is_read`).
- **Nothing came, against an end:**
  a check that an action brought nothing has an end of its own,
  not a fixed wait that a slow runner outlasts:
  a read the page sends after the action through the same route,
  which a request the action sends before it waits for anything comes before
  (`test_backup.py`: its POST goes out in the click,
  before the first `await` of `whileBusy`);
  the page's own state that says nothing waits to be sent,
  a timer it has not set (`test_preferences.py`);
  a count of the requests the action started, taken once its answer is drawn
  (`test_users.py`);
  or a timer of the page's own that is due after the one it rules out (`test_header.py`).
- **The test's own line:**
  a line of the server's that the test's action made is found by what the
  stream's event names, its command's number,
  not by `.first` of its kind:
  the log holds the server's earlier lines of that kind,
  the four cases' among them (`test_log.py`).
- **The old idioms counted** (`tools/ui-test/idioms/`, AP SteadyTests, Block 4):
  a Go test, as `tools/identifiers` is, so that `go test ./...` fails a new use,
  counts per test file four ways of doing what the kit does once:
  a fixed pause (`.wait_for_timeout(`), which outlasts nothing on a slow runner
  and waits for nothing in particular;
  a plain route (`.route(` of a page or a context, not `safe_route`),
  which races the page that closes with a request on its way;
  a file's own definition of a name `helpers.py` defines at its top level,
  a function or a class, a copy that drifts from the kit's;
  and a fill followed by a change event of the test's own,
  `dispatch_event` of `"change"` or a page script's `new Event("change")`
  on the fill's line or its next line of code,
  or a `dispatch_event` of `"change"` on the same locator expression
  later in the same function, other statements between,
  before another fill or a `commit_field` of it (AP SteadyTests v1.6, Block 39),
  a second change for one value, the field's blur sending the browser's own
  (`commit_field`, above).
  Two more count a wait that takes no scale ("The scale";
  AP SteadyTests v1.9, Block 46):
  a literal timeout of 1000 ms or more, a `timeout=` or a
  `set_default_timeout` in milliseconds or `urlopen`'s in seconds,
  in every Python file of the suite, the kit's among them,
  and a deadline of a test file's own on the host's clock,
  a name set to `time.time()` or `time.monotonic()` and a time more,
  or a `while` that runs while less than a time has passed since.
  Each has its list beside the test, a file and its count a line:
  `wait_for_timeout.txt`, `page_route.txt`,
  `kit_names.txt`, `fill_change.txt`,
  `literal_timeout.txt` and `deadline.txt`, the last two empty,
  `literal_timeout.txt` saying what stays unscaled on purpose.
  A count may fall and may not rise.
  Above its listed one, none listed being 0, the test fails,
  naming what to use instead and this section; below it, the test fails too,
  asking for the line to be lowered to the new count in the same commit,
  so that the count cannot rise back to it, and taken out at 0;
  a line of a file that is gone is taken out.
  So a list holds what the files had when the guard came,
  120 fixed pauses in 34 files, 177 plain routes in 45 and no copy (2026-11-26),
  and falls as files move onto the kit.
  The plain routes went onto `safe_route` with v1.17, Block 65:
  `page_route.txt` keeps the two context routes of `test_tls.py` (2026-12-09).
  The fills followed by a change came with AP SteadyTests v1.4, Block 23:
  11 in 4 files, which went onto `commit_field` in the same commit,
  so their list is empty (2026-11-29);
  the wider count found none more (2026-12-04).
  The waits that take no scale came with v1.9, Block 46:
  the suite had 306 literal timeouts in 44 files,
  its pages' default of 5 s among them,
  and 12 deadlines in 8 test files;
  all went onto the kit in the same commit,
  and with them the loops that counted their looks, such as
  `for _ in range(25)` with a pause,
  and the times that page scripts gave up after (2026-12-05).
  One more counts a user or a Cube removed in a `finally`,
  where the page is still open ("Data removed under the page"):
  its list, `removal_in_finally.txt`, is empty.
  One more counts `Axe()` made in a test file (AP UiCleanup, Block 10):
  its list, `axe_run.txt`, is empty ("axe, with a message on the page").
  One more counts the rendered text of a message's card,
  `inner_text` of a selector of the messages at the page's foot
  or of a part of a card, in a test file:
  its list, `toast_text.txt`, is empty ("A message's words, not its rendered text").
  One more counts the boxes of two elements read apart (2026-12-25):
  in one function of a Python file of the suite, the kit's among them,
  two `bounding_box()` reads of different locator expressions
  whose results are used together,
  in one statement, or by two names that one statement uses both
  (an assertion with an `and` of two separate checks included).
  A test reads them with `boxes(page, a, b)` ("One moment for several boxes"),
  inside `settled(page, lambda: boxes(page, a, b), ok)`
  where the layout may still be moving.
  Not counted:
  a read inside a `settled(…)` look, its `lambda`
  or a function given to `settled` by its name, or inside a `boxes(…)` call;
  two reads of the same expression, a box before and after an action;
  a box read alone against a fixed expectation or for a click;
  a `bounding_box()` beside a rect that an `evaluate` gave;
  and a function that pauses the page's clock (`pause_clock`,
  or the `column` fixture, which calls it),
  where no timer and no frame of the page's runs between two calls:
  the tests of the column of messages read so.
  Its list, `separate_boxes.txt`, is empty;
  the failure names each function by the line of its first read.
  A helper several files need goes into `helpers.py` under a name of its own,
  and a file's helper that only shares a name with one of the kit's takes another;
  the files' copies went so before the guard came:
  `loaded` of `test_cube_updates.py` and `test_header_updates.py` is `load_cubes`,
  their `mark` the kit's, with `same_and_open`;
  `stub_me`, `open_cube_panel`, `same_box` and `scrolled_to` are the kit's,
  and `test_open_banner.py`'s `stub_me`, another thing, is `stub_mode`.
  A constant is not counted: a test file's `ROOMS` or `STALE` is another thing
  than the kit's of the same name.
  `go test ./tools/ui-test/idioms` runs it alone.
- **A helper taken from a test file, or copied** (`cross_imports.txt`, `copies.txt`,
  AP TestHelpers v1.1, Block 3): the same test refuses two more ways
  of sharing a helper that is not the kit's.
  A test file that imports a name, a helper, a constant or a class,
  from another test file (`from test_x import a, b`,
  in brackets or continued, at any indentation, inside a function too)
  is counted per importing file, each name as often as it is imported,
  against `cross_imports.txt`, a file and its count a line:
  running one test file then imports another test module with it,
  its fixtures and its module-level state.
  And two functions of two different Python files of the suite, test files and kit alike,
  that are no tests are a copy:
  with the docstring and the comments dropped and the blanks reduced,
  two bodies are a copy, whatever the names, if they are equal;
  or if they have four lines or more each
  and are 90 % alike over their lines
  (twice the longest common subsequence over the sum of the lines);
  or, where the lines are not alike, if they have 60 characters or more each
  and are 90 % alike over their characters, the lines joined,
  which finds a short helper that changed a name or a status.
  A copy is listed in `copies.txt`, a line a pair,
  `function file function file  reason`, in either order, the reason after two blanks;
  a pair that is not listed fails the test,
  and so does a listed pair that is no copy any longer,
  until its line is taken out in the same commit.
  A name alone proves nothing
  (on `maint/0.18`, 41 names are defined in more than one Python file of the suite,
  most of them unrelated),
  so it is checked against the kit only, as above.
  Both lists start with what the suite had when the guard came
  (224 names imported in 40 files, 26 pairs: 2026-12-10);
  a line of `copies.txt` says why its pair is only alike;
  they only fall.
  The imports are counted in the kit's files too, which take none from a test file.
  A new line is not added to get past the test:
  the writer extends the helper that exists,
  or moves it to `helpers.py` or `conftest.py` under a name of its own and documents it here;
  a pair that only looks alike, its bodies sharing a frame,
  is listed with the reason why it is another thing.
  The failure names the rule and where the kits are listed:
  `docs/testing.md`, "The authors' rule" and "The kit", and this section.
- **The page's state written** (`state_writes.txt`, AP SteadyTests, Block 6):
  the same test counts per test file the writes of the page's state in its page scripts,
  against a list of its own that falls as the others do:
  a field of `app.js`'s `state` assigned (`state.x = …`, `state.x.y += …`,
  `state.x[k] = …`), incremented or decremented, deleted,
  changed in place by an array's method (`state.x.push(…)`),
  or the state or a field of it as `Object.assign`'s target.
  A read (`state.x === …`) is none,
  nor a field of another object's state (`themeState`,
  `MassimoParts.log.state`), nor a Python dict named `state`.
  Data put into the page alone lasts until its next read or event (above,
  "The page's reads answered"):
  a test tells the page's reads what it wants shown,
  through `Reads` (`reads.cube`, `reads.device`, `reads.room`, `reads.change`),
  or the fake Cube, and its failure says so and points here.
  The list held 39 writes in 13 files when it came (2026-11-26),
  20 of them expert mode turned on or off for the page alone (`state.settings.expert`).
- **The server sets** run without the server's poll of the fake Cube (`serve -poll 0`,
  AP SteadyTests, Block 5, D4-A):
  the server sends its fake Cube no line of its own between a test's steps,
  and learns what the fake holds only where it connects or a test asks (below).
  With the poll, every 10 s, the device list and the events it brought
  fell into whichever test ran then.
  So the poll's interval in Maintenance is read-only in a UI run,
  set by `-poll`, Off (`test_cube_intervals.py`),
  and a test that chooses an interval chooses the refresh's.
  Their fake Cube keeps its clock at the run's time (`-clock`,
  AP ClockWakeup v1.1, Block 3), so that their servers find its clock right:
  with the greeting's own, weeks old,
  the warning would stand on every Cube panel.
  Their fake Cube has every memory slot free (`-free-slots 50`,
  AP ServerTraffic, D1-A):
  with the fake's default of one radiogram pending,
  the server reconnected to read its budget two minutes after every write,
  and the reconnect's burst,
  `metadata`, a `config` event per device and `connected`,
  took back what a test had told and read the page's data again,
  in whichever test ran then.
  A test that wants a reconnect plants one (`POST …/cubes/<serial>/refresh`);
  the structure checks' reconnect, twelve minutes after a change,
  and the refresh every six hours stay, and fall outside one test's time.
  So do the follow-up's re-reads of a C line after a configuration write,
  up to 345 s after it, which do fall into later tests, a later file's too,
  each a `config` event of the device:
  a count of what the page draws or reads holds the stream (`held_stream`,
  above).
  What changes is their age:
  every value's, counted from the set's start (`reads.age`, above).
  The window contact's window is open from the start (`greeting.txt`),
  and with the server's default limits it counted as open long five minutes
  after its set started, and as open too long after ten,
  times that came in whichever test ran then:
  every problem list that names the window drawn again,
  the Cube's problems listing MEQ0000001 from then on.
  So the kit gives every test file the longest limits the server takes,
  24 hours each (`WINDOW_LIMITS`, `window_limits_kept` of `conftest.py`,
  AP SteadyTests v1.6, Block 37),
  and no window's time comes within a run:
  `known_cube` sets them before its note of the server,
  and again after the file's last test, before its check,
  as it puts the fake Cube back to its greeting,
  sending nothing where the server holds them already.
  That is the narrowest place that covers every test:
  the page draws the times the server's reads give it (`warn_at`, `alert_at`),
  and the Cube's problems are the server's,
  so a hold in the page (`held_timers`) would leave the server's,
  and the limits set once by `run.sh` would not come back after a file that changed them.
  A test that checks a warning sets its own times: through the API,
  as `test_limits.py` does,
  whose cleanup puts the window's back to the kit's and the others to their defaults,
  or through the page's reads (`test_rooms.py`'s `window_times`).
  Planted in `test_unsaved.py`'s count without its clock held,
  a warning 1 s into the count failed the old kit three runs of three,
  and passed the new three.
  They take no automatic backup during the run:
  a Cube without a backup gets one a minute after the start,
  whatever `backups.auto_min` and `backups.auto_max` say (`internal/server/backups.go`),
  so `run.sh` takes one by hand as soon as each set is up.
  With it the Cube is clean,
  and an automatic backup waits for a change of its configuration and then
  `backups.auto_min`, 60 minutes;
  a test that deletes the newest backup leaves the one taken at the start,
  so the Cube does not count as one without a backup.
  This is quiet, not off: no setting or flag of `serve` turns them off.
- **A test file starts from the recorded Cube** (`known_cube`, `conftest.py`,
  AP SteadyTests, Block 5):
  before a file's first test the worker's fake Cube goes back to the greeting
  it started with (`greeting.txt`) through its control's `POST /reset`
  (`massimo dev fakecube -control`, on a port of its own, `UI_TEST_CONTROL_PORT`):
  its devices, their states, its rooms and M lines,
  no device joined by pairing,
  and nothing an earlier file sent applied after the reset.
  The reset drops the server's connection;
  the fixture waits until the server has connected again and read the greeting,
  a `connected` event in the Cube's log newer than the one before the reset,
  and the Cube listed connected,
  for 15 s, scaled; on a timeout it names what it waited for and what it saw.
  A reset took 1.4 to 1.9 s (2026-11-26, six files),
  most of it the server's wait of a second before it connects again.
  So no earlier file's write, pairing or room list reaches a file,
  whichever worker runs it after whichever file.
  Before the reset, and after a file's last test,
  no write is on its way (`writes_shown`):
  where the server still waits for a device to show a write (a device's or a
  room's `confirmation`), the fixture reads the Cube again (`POST …/refresh`),
  whose greeting shows what the fake applied at once,
  and waits until none is left, for 20 s, scaled; one still on its way fails,
  naming the device or the room and the write's fields.
  Without the poll a setpoint is shown only at a connect,
  and a reset that came first would take it back:
  the server would count it as not confirmed five minutes later
  and send a room's setpoint again, into a later file.
  No file of the suite left one (2026-11-26, 1100-en, 75 files);
  a planted file that ended with a setpoint on its way
  left it pending into the next file without the refresh, and none with it.
  Within a file the tests share the fake Cube, the four cases among them:
  a test that changes the fake still puts it back.
  What the server keeps in its store, users, settings, backups,
  the reset does not touch: a file leaves them as it found them,
  which a check after its last test holds (below).
- **A test that needs a read asks for it:**
  where a test needs the server to read what the fake Cube now holds,
  a write the fake applied, it asks:
  `POST …/cubes/<serial>/refresh` reconnects and reads the whole greeting,
  the device list among it, and answers once the server has it;
  the page then learns of it by the events of the reconnect.
  No test waited for the server's poll when the suite first ran without it (2026-11-26,
  1100-en): the five that failed chose the poll's interval,
  which `-poll` makes read-only, and choose the refresh's now.
- **The warnings seen** (`clear_preferences`, `conftest.py`, AP SteadyTests,
  Block 11):
  before every page of the page fixture the token's user's preferences go,
  its settings of the page, its schemes,
  its notification rules, its marks of the log,
  what it hid of failed sign-ins,
  so that a test starts from the defaults as a fresh browser does,
  and then every warning of the log the server holds is marked seen
  (`PUT /api/v1/me/preferences/log.seen`, `all` the newest alert's id).
  A warning stays until a later event or a person settles it (`docs/api-v1.md`,
  `GET /api/v1/log/alerts`): a `login_failed` until a person settles it,
  which the kit does after every test (below).
  Unseen, it put the amber mark on ☰ for every later page of the worker,
  whose few pixels widened the header,
  and the tests of ☰'s marks and of the header's folding failed on it
  in whichever file came after one of those:
  21 of the 33 failures of the soak's first run (2026-11-26).
  A seen alert stays open, and keeps ☰'s count and mark until it is settled
  (AP OpenAlerts, D2-B):
  so the page fixture also answers its page's reads of the alerts of its server
  without those up to that id (`alerts_after(page, floor, server)` of `helpers.py`),
  the server's answer with the rest and their worst level.
  A warning a test makes once its page has loaded is newer, and shows;
  a test that reads the log's alerts answers them itself (`alerts_route`,
  `AlertsStub`), with ids above the server's, and its route answers first.
- **A test's failed sign-ins settled** (`failed_sign_ins_settled`,
  `settle_failed_sign_ins`, `conftest.py`, AP FailedSignIns v1.0, Block 2):
  a refused sign-in stays open until a person settles it,
  and the page tells the user of the name of it,
  in a notice at the top of every page (`docs/use/web-log.md`,
  "Failed sign-ins on one's own name").
  The tests that refuse a sign-in on purpose do it on the operator's name too
  (`test_login.py`, `test_sign_in_updates.py`, `test_password_eye.py`),
  so every later page of the worker signed in as the operator
  would start with that notice over its rooms.
  After every test, with a token, every failed sign-in the server holds open,
  seen or not, is settled by that token (`POST /api/v1/log/alerts/{id}/settle`),
  whoever's name it is on.
  Within a test its own attempts stay:
  a test that signs in after a wrong password meets the notice,
  and one that wants attempts to look at makes them
  on a user of its own (`test_failed_sign_ins.py`).
  `failed_checks_forgotten` asks for the fixture,
  so that it is torn down after that one:
  its requests with the token, which forget the address's failed checks,
  hide none from that check.
- **An id of the test's own** (`own_id(what)` of `helpers.py`, AP SteadyTests,
  Block 11): 32 hex digits, new at each call,
  `what` hex-encoded first (at most 8 bytes, for a reader of the server's log),
  then random ones,
  for what a test makes on the shared server that no API removes,
  so that its next run, a repeat on the same server among them,
  makes its own and meets nothing the last run left.
  An integration is only disabled at its end (`DELETE …/integrations/{uuid}`),
  its users, links and maximum kept,
  and a request from the same installation joins it:
  `test_register_and_link` took its installation id and its user's id there from
  the case alone,
  so its next repeat on the server found the integration of the one before,
  disabled,
  and waited in vain for a new one's panel (8 of the 33 failures of the soak's first run,
  2026-11-26).
  Every test that registers an integration takes its installation id from `own_id`,
  and the ids of its users there (`test_integrations.py`, `test_users.py`,
  `test_admin_updates.py`'s `made_integrations`),
  and `test_notifications.py`'s push endpoint, which it removes, is one too.
  A name the test removes at its end, a user's or a provider's,
  may stay one of the case's.
  The server takes ten integration requests from an address in ten minutes,
  in its memory, and each set has its server.
  In each case three tests make one
  (`test_integrations.py`'s register and link,
  `test_admin_updates.py`'s approval followed across pages,
  `test_users.py`'s holder of `integrations`),
  `test_integrations.py`'s approval that asks for the password makes one more
  in 1100-en and 390-de,
  and each file that takes `unit_integration` makes one a run of pytest,
  whatever its tests and cases.
  With two such files (`test_unit_source.py` and `test_heating_card.py`),
  one run of the four cases makes sixteen
  and the soak, one case with each test three times, eleven,
  or fourteen in 1100-en and 390-de;
  more than ten of them on one server within ten minutes meet the 429.
  A CI job of one case and one shard stays below ten on each server.
  A soak that runs both files on one server within ten minutes can meet the 429;
  where it does, the fixture goes to one integration per worker.
  `run.sh`'s retry adds one for each of these tests it runs again,
  and one for a file of `unit_integration` of which it runs a test again.
  So the tests of the heating card stay in one or two files.
- **Data removed under the page** (`after_pages`, `conftest.py`; `answered`):
  a user or a Cube taken off the server while a page still shows it may be read once more,
  and the answer is a 404,
  which the browser writes to the console, so that the guard fails the test.
  An open user's panel in System settings → Users
  reads the user's keys and identities again after every change made in that page,
  and the page reads the data of every Cube it knows.
  A removal in a test's `finally` races those reads,
  which a wait for one of them does not end.
  So a test hands the removal to the fixture:
  `after_pages(lambda: remove_user(name))`,
  several steps in one call in their order, a user before its role.
  The steps run as `cleanup` runs them,
  once the test's pages are closed, those of its own contexts too:
  the fixture `guard` asks for `after_pages`,
  so that it is set up before any page and torn down after them all.
  A test that removes such a thing and then looks at the page
  (a user gone by another client, one Cube less in the header)
  calls `answered(page)` first, so that no read is on its way,
  and removes it in its body;
  where its `finally` has to take it too, it hands `after_pages` an `undo`.
  Roles, providers and server backups the page reads as lists alone,
  so their removal cannot give such a 404.
  It failed in CI on 2026-12-10 (`test_a_closed_panel_reads_no_identities`):
  its wait for the reads of a save ended on the read the panel sends as it opens,
  and its cleanup removed the users with the save's reads on their way.
  `go test ./tools/ui-test/idioms` fails a user or a Cube removed in a `finally`
  (`removal_in_finally.txt`);
  a removal in the middle of a test
  it cannot tell from one before the page shows anything.
- **A test's sessions ended** (`ended_sessions`, `conftest.py`, AP SteadyTests,
  Block 11): a sign-in makes a session on the server,
  in a context of the test's own (`new_context`, `own_page`) or in its page,
  and a context that closes without a sign-out leaves it there,
  for whichever test the worker runs next.
  After every test the sessions it made are ended
  (`DELETE /api/v1/users/{name}/tokens/{id}`, as `undo`),
  those of every user but an integration's:
  the fixture notes them before the test
  and ends the new ones once its contexts have closed,
  set up before them all, the page's too,
  since pytest sets up a conftest's autouse fixtures in the order of their names
  and `ended_sessions` comes before `guard`, which loads the page.
  A key the test makes is the test's to revoke,
  as is anything else it makes (below).
  74 tests in 23 files left one (1100-en, 2026-11-27),
  each a sign-in it checks, a sign-out late or a page after a 401 among them.
- **A test file leaves the server as it found it**
  (`server_as_found`, `server_left`, `LEFT_FOR_GOOD` of `conftest.py`,
  AP SteadyTests, Block 11, D11-A):
  the four cases and the files of a worker share its server,
  so what one file left met whichever file ran next there,
  a test's repeat among them.
  After the fake Cube's reset, before a file's first test,
  `known_cube` notes what the API shows of the server:
  its users, but those of an integration that is disabled,
  with their sessions and keys and their identities;
  the roles, by their capabilities, whether disabled and their names;
  the providers; the integrations and the requests waiting, but those disabled;
  the settings' stored values; the Cubes configured;
  the token's user's push subscriptions;
  and whether the set's Cube pairs,
  since a pairing left running ends by its timer, in a later file,
  with a `pairing_ended` event.
  After the file's last test, beside the check of the writes on their way,
  it reads them again,
  and a file where they differ fails at its last test's tear-down,
  naming each: added, removed, or changed, with what it was and is.
  A test undoes what it made, in its `finally`, with `undo` and `cleanup`,
  a user or a Cube through `after_pages` ("Data removed under the page"),
  and the kit what several do alike: `ended_sessions` the sessions,
  `clear_preferences` the token's user's preferences.
  What no API takes back is not counted,
  each in `LEFT_FOR_GOOD` with its reason:
  - the log's lines;
  - the log's warnings, which `clear_preferences` marks seen before every page (above);
  - an integration registered, disabled at its end,
    with its users and its role's count of them:
    a test registers it with an installation of its own (`own_id`, above);
  - a Cube a search found, which stays found while it answers a search,
    as the fake Cube does at every one:
    a test that needs none found tells its page's reads (`configured_only`);
  - the token's user's preferences,
    which the page fixture removes before every page.
  The sweep that made the list ran the whole suite once,
  1100-en shuffled by the soak's seed 45895569993,
  with a probe of the same reads before and after every test (2026-11-27):
  74 tests left a session, ten a warning, three a disabled integration,
  one a found Cube, and none a user, a setting, a role, a provider,
  an identity, a Cube configured, a push subscription or a running pairing.
  A planted file that adds a user and leaves it fails at its tear-down,
  naming the user.
  The second server of a set, of a Cube that is not connected, is not checked.
- **A heating unit's source** (`FakeUnitSource`, `helpers.py`;
  the fixtures `unit_source` and `unit_integration`, `conftest.py`;
  AP HeatSource v1.3, Block 6):
  a unit exists only where a registered integration puts it,
  is connected only while that integration holds the units' stream open
  and has made a request within 90 s,
  and a command to it waits for that integration's confirmation.
  A test of the units takes `unit_source`, which does the integration's side
  with its own key:

  ```python
  unit = unit_source.put()               # UNIT_DESCRIPTION, UNIT_VALUES
  …                                      # the page, or the API, sets a field
  command = unit_source.command()        # waits for the unit_command event
  unit_source.confirm(command)           # or ok=False, error="…"; or not at all: pending
  unit_source.patch(key, {"mode": "Heating", "outside": None})
  unit_source.drop()                     # not connected at once; connect() brings it back
  ```

  - The page a test takes is loaded before the test's body, by `guard`,
    so before `put()`:
    a test of a page reloads it after `put()`,
    or relies on the page finding a first unit by itself.

  - The fixture's source is connected, and a thread makes a request every
    `UNIT_BEAT_SECONDS`, so that no test keeps it alive.
    The threads make requests of their own and touch no page:
    Playwright's calls stay in the test's thread.
  - `drop()` forgets the commands the stream brought
    and `command()` did not take:
    the server sends none twice,
    so `command()` after `connect()` returns what the new stream brings.
  - A stream the server ends fails the test at its end,
    as does a second sign of life in a row that fails
    (one alone is within the server's 90 s).
    A test that has the server shut the source out,
    its integration disabled or the maintenance mode on,
    says `expect_refusal()` first,
    puts the server back before it ends,
    in a `finally`,
    and calls `connect()` where it goes on with the source:
    while the server refuses the source's requests,
    its units cannot be removed.
    A test that revokes the integration is not one this source serves:
    its key is gone for good, and its units stay.
  - A unit reads as not connected at once after `drop()`,
    and only 90 s after the last request after `silence()`,
    a `put`, `patch`, `delete` or `confirm` of the test's own included;
    the server refuses commands 15 s later (`unit_not_connected`)
    and takes them until then, to deliver them when the source is back.
    Both times are the server's own and no scale changes them,
    so a test that waits for them waits in one case
    (`test_unit_source.py`: about 16 s).
  - The units are removed once the test's pages are closed (`after_pages`),
    before the integration is revoked at the file's end:
    a disabled integration's units stay, unavailable, and no one can remove them.
  - One integration serves a file, whatever its tests and cases,
    and the tests that take it stay in one or two files,
    since the server takes ten registration requests
    of an address in ten minutes
    ("An id of the test's own").
    `put` gives each unit a source key of its own where the test names none,
    so that the log's limit of lines per source key meets no later test.

## 2. The guard of the page's parts

The page's regions are parts that are built once and updated in place (AP UiParts),
which draw from the page's data as signals.
`tools/ui-test/test_parts_guard.py` is the check that holds them to it:
data that comes in with nothing changed takes nothing away from what the user holds.
It knows nothing of a part,
so a region drawn anew fails it without a test of its own.
It runs in two of the suite's four cases,
1100 px in English and 390 px in German: each width and each language once.
In the other two its tests are deselected as the suite is collected,
by the mark `cases` that `GUARD_CASES` gives the file (`conftest.py`),
so that none loads a page only to be skipped:
the 28 skips of 1100-de took 42 s of the guard's worker, under load,
before the mark (AP TestSpeed, D9-A).

### What it checks

The file's table, `REGIONS`, cuts the page into its regions:
the header's problems list and ☰ with the facts, Cube settings' choice of the Cube,
the home notice, the room tiles, a tile's configuration, a card's summary,
the devices without a room, the Cubes list, Cube settings, pairing,
users, roles, capabilities, providers, integrations, apartments, backups, the log,
software update, maintenance, system info, my settings, appearance,
notifications, my profile, the page's chrome, the sign-in dialog,
the first owner's form in it with its step that keeps the server open,
the notice of failed sign-ins on one's own name (AP FailedSignIns),
the notice of the changes a sign-in did not save (AP SteadyTests v2.5, Block 18),
the open server's warning and Users on a server without users (AP FirstOwner),
and ↑.
Each has the CSS selectors of its containers,
what inside them belongs to another region,
and its views: how a user brings it on screen and opens what it has to open,
such as a tile's ⋯ and More menus, its problems list, its holiday form,
a device list with the virtual thermostat's settings in expert mode,
each configuration tab, a Cube's panel, the pairing form,
a user's panel with the new user's form, the scheme editor.

In each view, around each data source applied with the data as it was (`poll(false)`,
`loadCubes()`, `loadRooms()`, `refresh()`,
a `state` event per device on the page's `EventSource` as the server sends it,
`MassimoParts.log.loadAlerts()`, the page's minute (`MassimoParts.minute()`),
the log's `MassimoParts.log.poll()`, the settings applied again,
`applyStoredSettings()`, and who is in read again, `loadMe()`,
every one in every region, since every part follows the data it reads,
UiParts D221), and around the region's own (`Region.sources`):
the header's check for an update, `MassimoParts.software.load(false)`,
the page shown again, the `viewshown` event its loaders take,
and the stream's server events of the kinds a region follows,
dispatched on the page's stream,
a forward guard for the three regions (the plain page read nothing for these events),
after each of which the guard waits until the page's requests have answered,
and a round whose requests had not answered within 5 s fails with that as its reason,
with the timer's own poll stopped:

1. **Identity:**
   every element a user can hold that the region shows (a button, a field,
   a select, a summary, a link, a `details`,
   anything with a `tabindex`) is the same element, still in the document;
2. **Open:**
   every `details` that was open is open;
3. **Typed:**
   every field that takes text, a number,
   a date or a time holds the value typed into it, valid for its type;
4. **Focus:**
   the element of the region that had the focus has it;

and 1 to 3 once more after the focus has left the region,
where a redraw put off while the user was in it comes.
Typing sets the value and sends an `input` event, as a key does;
no `change` event, no Enter, no click on a button, so nothing is saved.
A failure names the region, the view, the data source,
the check and the element, by its path from the nearest ancestor with an id.

The guard sends nothing:
every request to the API other than a GET is refused and fails the test,
so nothing reaches the fake Cube and nothing changes in the server's store.
Two things the page itself does as it loads are not the guard's:
its first sync of the settings to the server,
which it schedules because conftest removed them, is dropped;
and the event stream's ticket of a page loaded during a view (the home notice's,
on the second server) is let through and named in the test's output.

### How the regions came to pass it

While the regions moved, a list, `NOT_MOVED`, named those not yet moved that
failed the guard, each with a line on what it lost, and skipped them;
it went with the move's end (AP UiParts, Block 15).
On 2026-11-15 it held the room tiles, a tile's configuration, the House tile,
the Cubes list and Cube settings,
which lose what the user holds at a state event,
a rooms reload or a poll (Cube settings its head's problem pill,
which the fixture's open window brings once it is five minutes old),
and the three regions the fixture cannot show:
the header's problems list (the fixture's Cube has nothing wrong the header
lists before that time, and a test cannot set it),
the devices without a room (one joins only through pairing,
a write to the Cube) and the sign-in dialog (a page without a token loads no
data while it is open).
The other regions passed although none had moved:
they are filled in place, or drawn again only by the user's own action,
which the guard does not apply.
The Cubes list and Cube settings left the list with their move to parts (AP UiParts,
Block 5), the header's problems list with the header's (Block 6),
with a view of the list open,
the room tiles and the House tile with theirs (Block 7).
The devices without a room left it with the rooms too:
their view answers `GET …/devices` with the server's answer and one device
without a room (`UNLISTED_STUB`), and opens its form that puts it into a room.
The sign-in left it last (Block 14):
its views open its card on a page signed in, as a 401 opens it,
and its sources are a second `askLogin`, the providers read again,
the language drawn again and who is in read again; the first owner's form,
a region of its own, shows by a stub of `GET /api/v1/me`.
The list was empty since.
A tile's configuration left it with its own move (Block 8), in a view per tab;
before, a data event filled it again, but while the focus was in it,
and once the focus left, the fill put off came: every element was new,
and what was typed and not yet taken by a `change` event was gone.
Since the fixture has nothing in a Cube's problem list from the start and
finds no Cube without a search, which is a POST, their views answer
`GET /api/v1/cubes` with the server's answer and, the same at every load,
a device with a low battery, a line of the settings file that differs, an
address found elsewhere, a proxy that does not listen, and a Cube and a
Massimo proxy found (`CUBES_STUB`, `FOUND_STUB`): a region whose fixture
lacks what it shows can be given it so, with GETs alone.
The pairing's second view does so for a pairing that runs (AP UiParts, Block 9):
`GET …/pairing` answers it as running for ten minutes more,
with a device that joined (`JOINED_STUB`), whose form holds a room chosen,
since a pairing starts only by a POST.
The repairs' views, a room's box under its tile, a device's under its row
and the Cube's in its panel, each with a question open,
answer every `GET …/repair/…` with a preview that has something to send (`REPAIR_STUB`,
by `RepairStub`),
a listing's as of a device the Cube's list lacks,
so that the device's box asks for its name;
a run is a POST, which the guard refuses.
System settings' lists (AP UiParts, Block 10) are checked with a panel open,
every field of its form typed,
a question asked in its place and the new item's form beside it:
a user's Remove asking; a provider's panel,
`GET /api/v1/providers` answered with one provider off (`PROVIDER_STUB`),
since the fixture has none;
a request and an integration with a user and the choice of whom it acts as,
and an installation seen on the LAN with Register's address asked for,
the integrations' reads answered so (`REQ_STUB`, `IG_STUB`, `IG_USER`,
`FOUND_IG`); a kept backup's Delete asking on Cube settings,
run.sh's backup taken by hand.
These views passed on the page before the move as well, since none of the
guard's sources draws the lists again: from now on they guard that a poll, a
state event or a reload of the Cubes and the rooms leaves them as they were,
and a comment beside each says so;
the reads of their own (an action in another panel, the list read again,
the page shown again) are `test_admin_updates.py`'s.
Software update (AP UiParts,
Block 12) is checked with Update asking in the section and the channel's choice above it,
the focus on it,
`GET /api/v1/update` answered with an update offered (`UPDATE_STUB`),
around the header's check and Maintenance shown again as well;
it passed on the page before the move too, as its comment says,
since `update.js` filled it in place but for a select's options and the last
updates' lines, which nobody holds: what it lost is `test_maint_updates.py`'s.
Maintenance is checked with the restart asking in its row and a delay typed for
the reboot,
`GET /api/v1/restart` and `GET /api/v1/reboot` answered as on a box with a
service manager (`RESTART_STUB`, `REBOOT_STUB`),
around Maintenance shown again as well;
it passed on the page before the move too:
`maintenance.js` lost the focus of a setting while it saved,
which `test_maint_updates.py` shows.
System info is checked with its folds open,
the credits' and Preact's licence among them,
around the page shown again as well, which failed on the page before the move:
`system-info.js` made the version's and the proxies' copy icons and the proxy's
link anew at each read.
My profile (AP UiParts,
Block 13) is checked around the personal page shown again as well,
which failed on the page before the move:
`profile.js` made the display name's form and the sessions and keys anew at each show.
My settings are checked around the settings applied again as well,
as when the user's arrive from the server at a sign-in (`applyStoredSettings()`),
which failed on the page before the move:
`applySettings` set the poll typed back; the Appearance card too,
with the scheme editor open, which failed as well:
`applyAppearance` made the editor anew.
Notifications are checked around the personal page shown again,
which failed on the page before the move:
`notify.js` made the rules and the devices anew.
The page's chrome (AP UiParts, Block 14) is checked with ☰ open,
the focus on an entry, and with the personal page's sections menu open,
the focus on an item, each around who is in read again as well (`loadMe()`),
as at a sign-in; the personal page's failed on the page before the move,
where `pageBar` emptied the menu at every read of who is in.
System settings' sections menu open,
and a card folded and opened again, the focus on its fold,
passed on the page before the move too, where nothing drew a card's head again.
The log (AP UiParts, Block 11) is two regions here: its section with its head,
checked as it is and with the kind's choice in focus,
which passed on the page before the move too,
where nothing built the head again; and its lines, `#log-lines`,
which no round types into (the search typed filters every line out),
checked with the log's reads of the Cube answered with the log's lines of
`helpers.py` (`StubLog`, which `test_log_updates.py` uses too),
two of them problems not yet seen (`GET /api/v1/log/alerts` answered so) and a
command's line with its detail: a problem's Mark seen in focus,
and the command's detail open with the focus on its button;
both failed on the page before the move,
where `loadRooms()` and `refresh()` built every line again.
Its stubs are taken away once its views are done (`Region.after`).

### A region that changes

A block that changes a region, or adds one,
adds a view where the part has something to open that the table does not open yet,
and corrects the region's selectors where the part changed them;
a new region gets its line in `REGIONS`.
One region alone runs with
`PYTEST_ADDOPTS='test_parts_guard.py -k <region>' make ui-test`.
The guard bites: with the room tiles and the Cubes list checked,
it failed on the page of 2026-11-15,
the tiles at every state event and rooms reload,
the Cubes list's closed panels at every poll.

## 3. What the smoke test does today

`make ui-test` runs `tools/ui-test/run.sh`,
which builds `massimo`, starts the fake Cube with `tools/ui-test/greeting.txt`
(discovery answered on a loopback port),
starts `massimo serve` against it with the API token `ui-test-token`,
both in an empty temporary directory under `env -i`,
waits until the server reports the Cube connected,
and runs the pytest suite (`tools/ui-test/test_*.py`) with Playwright for Python and Chromium.
`tools/ui-test/README.md` lists what the tests check.

### Coverage

The script runs four times, at 1100 and 390 px, in English and German,
each in a browser context of its own against the one server.
Each run goes through, in order: the tiles, a device list,
every configuration tab, the log and the settings;
the update section greyed while the helper installs (a stubbed `GET /api/v1/update`);
the event stream opened with tickets only, after a refused ticket;
the open-window badge and the stale warning,
through state events applied in the page; discovery (held,
answered by the fake Cube, a stubbed 503) and a live `cube_found`;
Settings → Cubes (a name saved and taken back from the settings file,
hidden devices, a found Cube added and removed);
a state event's changes in the log; and Settings → Appearance (schemes,
the dark mode, the editor, export and import of a scheme file).
Every run fails on a console error, a page error or a horizontal scroll.

On 2026-11-06 a run printed 404 `ok` lines and no failure
(the brief that asked for this document counted 336, before the latest checks),
and `make ui-test` took 49 s from start to end, the Go build included.
The installation it needs: a virtual environment of 80 MB (Playwright 1.64.1,
71 MB of it,
which bundles its own Node driver) and Chromium in `~/.cache/ms-playwright`,
238 MB, plus 154 MB for the headless shell.

How it reaches into the page:

- **Stubbed routes** with `page.route`:
  the first `POST …/events/ticket` gets a used ticket,
  the discovery request is held and released, or answered 503,
  and `GET /api/v1/update` answers the helper's states.
- **Events** are injected into the page's real `EventSource`:
  `state.events.dispatchEvent(new MessageEvent("cube_found", …))`,
  or the page's `updateDevice()` is called with a changed device,
  because the fake Cube does not change its states and so the server never sends one.
- **The page's state** is read with `page.evaluate("state.eventsOpen")` and the like.
  `state` is a top-level `const` in a classic script:
  it is in the page's global scope but not a property of `window`.
  Playwright evaluates through the DevTools protocol,
  which the page's Content-Security-Policy does not apply to;
  `page.wait_for_function` with a string does not work under that policy,
  so the script polls from Python (`wait_until`).
- **The token** is put into `localStorage` before the page loads (`add_init_script`).
- **The language** comes from the browser context's locale.

### What it cannot do well

- **One script, one long path.**
  The 404 checks are lines in seven functions that run in order on one page.
  A timeout ends the rest of that run,
  which reports one failure for many checks, and no check can be run on its own.
  A check depends on what an earlier one left behind:
  the four runs share one server,
  so `cubes()` puts every name and hidden device back.
- **No fixtures.**
  Each run builds its context by hand in the main loop,
  the console filter is a closure with the run's lists,
  and the strings per language are dictionaries at the top.
  A new panel (pairing, backup and restore) means a new function,
  appended to the path and to the module docstring.
- **No component isolation.**
  Nothing renders one tile or one panel with data of its own;
  every check goes through the whole page against the server.
- **Nothing kept on failure.**
  A failing check prints `FAIL` and a line; there is no trace,
  no screenshot and no video, so a failure on another machine is retold,
  not shown.
- **Python next to Go and JavaScript.**
  The project's code is Go and plain JavaScript; the test is the only Python,
  with its own setup (the Mint box needs `get-pip.py`,
  `tools/ui-test/README.md`).
- **Not in CI.**
  `GUIDELINES/project/CI.md` section 2 leaves it to the developer's machine,
  and `run.sh` exits 0 where Playwright is missing,
  so a pull request whose author has no venv is not tested at all.
- **Two of six languages.**
  French, Italian, Dutch and Polish are never loaded by a test.

What it does well, and what any replacement has to keep:
the real page with its real CSP against the real server and the fake Cube,
started per run and isolated from `.env`;
the stream with its single-use tickets; two widths and two languages;
a run of under a minute.

## 4. What a Cypress suite would give

### End-to-end tests

Cypress would run specs against the same setup:
`run.sh` (or the `start-server-and-test` package) starts the fake Cube and the server,
and `cypress run` visits `http://127.0.0.1:8119/`.
The owner's Nextcloud app does the same against a running Nextcloud
(`metaworx/file_checksum_search`, `cypress.config.cjs`, `tests/e2e/`),
with `cypress-io/github-action` waiting on the URL.
Specs per area (`tiles.cy.js`, `stream.cy.js`, `cubes.cy.js`,
`appearance.cy.js`, …) would replace the seven functions,
each with its own `beforeEach`, and each runnable on its own with `--spec`.

### Component tests

Cypress component testing does not fit this UI.
It mounts a component through a framework adapter (React, Vue, Angular, Svelte)
and serves the spec through a bundler's dev server (Vite or webpack);
both are configured as `component.devServer`.
The UI has neither: eight classic scripts that share globals (`state`, `$`, `t`,
`renderRooms`, `updateDevice`) and are loaded in order by `index.html`,
with no `export` and no `import`.
A custom dev server could serve a page that loads those scripts and calls
`renderRooms()` with fixture data,
but that page would be a second `index.html` that has to be kept in step with
the real one, it would need Vite or a hand-written server in `node_modules`,
and it would run without the server's CSP.
The same isolation is reached more cheaply in an end-to-end run:
answer every `/api/v1/…` call from fixtures (`cy.intercept` or `page.route`)
so that the real page renders data the test chose, without the server.
Pure functions (`fmtTemp`, the language fallback,
the scheme import's validation) can be tested in the page with an evaluate,
as the smoke test does.

### Fixtures and intercepts

`cy.intercept` covers every stub the smoke test has:
`cy.intercept({ method: "POST", url: "**/events/ticket", times: 1 }, { ticket: USED })`
for the refused ticket, a `statusCode: 503` body for the refused search,
a handler that holds the discovery request until a promise resolves,
and fixtures in `cypress/fixtures/*.json` for the update states.
Spying on the stream's request (`cy.intercept("GET", "**/events?*")`)
records its URLs as the smoke test's `request` listener does.

### Debugging

The interactive runner shows every command with the DOM before and after it
(the time-travel debugger), which is the quickest way to write a check.
`cypress run` takes a screenshot at a failing step and can record a video per spec;
the owner's project keeps the screenshots as an artifact and switches video off.

### The owner's familiarity

The owner writes and reads Cypress specs already,
and has a CI action for them (`.github/actions/cypress-run`:
the binary cached by version, `cypress-io/github-action` with `install: false`,
screenshots uploaded on failure).
That project's lessons carry over:
build state per spec, `invoke()` rather than `then()` for rendered text,
text-free selectors where the text is not the point.
It also shows where the owner draws the line: its component tests are Vitest,
not Cypress.

### What it costs

- **A Node toolchain in the repository**:
  `package.json`, `package-lock.json`, a `.gitignore` entry for `node_modules`,
  a Node version to pin (`.nvmrc`),
  and Dependabot or by-hand updates of the lockfile.
  Today the repository has none, and the contract says the UI has no build step;
  a test-only `package.json` keeps that true but is a second dependency manager.
- **The binary**:
  `cypress` 16.2.1 is 4.7 MB on npm,
  and its install script downloads the Electron-based binary into `~/.cache/Cypress`:
  361 MB unpacked for 15.20.0 on this machine,
  about 240 MB to download as the owner's action measures it.
- **A browser on the runner**:
  Electron comes with the binary; `ubuntu-latest` has Chrome,
  which the owner's action selects.
- **A CI job** like the owner's: checkout, Go,
  `npm ci` with `CYPRESS_INSTALL_BINARY=0`, the cached binary,
  `make` the servers, `cypress run`, screenshots on failure.
  The owner's job takes 8 to 10 minutes, of which Cypress 6.5 to 9.5,
  but most of that is Nextcloud;
  this UI's 404 checks take 40 s in Playwright, and Cypress adds a start-up of
  about 10 to 20 s and runs specs one after the other.
  A fair estimate is 3 to 4 minutes for the job, cache warm.
- **Keeping it green in six languages and two widths**:
  Cypress has no projects; the matrix is a loop in each spec or a run per
  combination (`--config viewportWidth=390 --env lang=de`).
  The browser's language is fixed per launch (`--lang`,
  as the owner's config does),
  so a language per test means overriding `navigator.languages` in
  `onBeforeLoad` or setting the page's own language setting in `localStorage`.
- **Duplication**:
  until every check is moved,
  the smoke test and the suite test the same page twice,
  in two languages of test code.

### What Cypress makes harder here

- **The CSP.**
  Cypress runs the page in an iframe of its runner and, by default,
  removes the `Content-Security-Policy` header,
  which carries `frame-ancestors 'none'` (`internal/server/ui.go`) and would
  forbid that iframe.
  `experimentalCspAllowList` keeps some directives,
  but not the ones that would stop the runner.
  The page would then be tested without the policy it ships with,
  and the smoke test's checks that matter under it (the scheme export as a `blob:` link,
  no `eval`) would pass for the wrong reason.
- **The page's state.**
  `cy.window().its("state")` finds nothing: `state` is a `const`,
  not on `window`.
  Reading it needs `win.eval("state")`,
  which works only because the CSP is gone,
  or a hook in `app.js` that exposes it for tests.
- **The event stream.**
  See section 6.

## 5. The alternatives

### Keep and extend the Python Playwright test

Move `smoke.py` to pytest with `pytest-playwright`:

- **Structure**:
  a test function per check group (`test_tiles`, `test_stream`, `test_cubes`,
  …), in files per area, each runnable with `-k`.
- **Fixtures** in `conftest.py`:
  a session fixture that does what `run.sh` does (build,
  start the fake Cube and the server under `env -i`, wait, stop),
  a `page` fixture with the token, the locale and the viewport,
  an autouse fixture that fails a test on a console error,
  a page error or a horizontal scroll;
  `pytest.mark.parametrize` over the widths and the languages.
- **Traces, screenshots and video on failure**:
  `--tracing retain-on-failure --screenshot only-on-failure --video retain-on-failure`
  are options of `pytest-playwright`;
  the trace opens with `playwright show-trace` or at trace.playwright.dev,
  with every action, the DOM, the network and the console.
- **Parallel**:
  `pytest-xdist` with a server per worker, on ports of its own,
  so that no test has to put things back for the next.
- **CI**:
  a job with `actions/setup-python`,
  `pip install -r tools/ui-test/requirements.txt`,
  `python -m playwright install --with-deps chromium` (the browsers cached by version),
  or the `mcr.microsoft.com/playwright/python` container of the pinned version.

Cost: nothing new in the repository but `pytest` and `pytest-playwright` in
`requirements.txt`; the 404 checks move almost line for line,
since the calls stay the same.
It stays Python.

### Move to Playwright Test in JavaScript

`@playwright/test` (1.65.0;
`playwright-core` is 14 MB unpacked) with the same Chromium:

- the test runner with fixtures (test- and worker-scoped),
  `projects` for the widths and languages (a 2 × 6 matrix is twelve lines of config),
  workers in parallel by default, retries,
  and an HTML report with the traces in it;
- `webServer` in the config starts commands and waits for a URL,
  or a worker fixture starts a server per worker;
- `expect(locator).toHaveText()` and the other web-first assertions retry by themselves,
  where the smoke test polls;
- `toHaveScreenshot()` for visual comparisons, built in (section 7);
- the UI mode (`npx playwright test --ui`) with a time-travel view much like Cypress's,
  and `codegen` to record a first draft of a test.

Cost: the same Node toolchain as Cypress (`package.json`, the lockfile,
`node_modules`), without Cypress's binary:
the browsers are the 392 MB the Python setup already has.
The tests would be in the UI's own language.
The 404 checks are rewritten, not moved, which is the most work of the three
after Cypress.

### Both Cypress and Playwright

Cypress for the flows the owner writes by hand and debugs in its runner,
Playwright for what Cypress cannot do (the CSP, a top-level page,
the locale per context).
This costs both toolchains, two CI jobs and two places to look for a check,
for a UI of ten files.
It is not worth it here.

## 6. The project's needs, runner by runner

| Need | Python Playwright | Playwright Test (JS) | Cypress |
|------|-------------------|----------------------|---------|
| Fake Cube and server per run | session fixture or `run.sh`; per worker with `pytest-xdist` | `webServer` or a worker fixture | outside the runner (`run.sh`, `start-server-and-test`) or `cy.task`; specs run one after the other |
| Event stream (SSE) | dispatch on the page's `EventSource`, as today | the same | the same, through `win.eval` or a test hook |
| CSP without inline scripts | enforced: the page is top-level with its real header | enforced | removed by default; `frame-ancestors 'none'` cannot stay |
| Single-use tickets | `page.route`, first call only | `page.route` with `times: 1` | `cy.intercept` with `times: 1` |
| Token in `localStorage` | `add_init_script` | `addInitScript` or `storageState` | `onBeforeLoad` |
| Six languages | `locale` per context, parametrized | `locale` per project | `--lang` per launch, or `navigator.languages` overridden per test |
| Two widths | `viewport` per context, parametrized | `viewport` per project | `cy.viewport()` per test |
| Hardware-free | `env -i` in the launcher | the same | the same; `CYPRESS_*` variables only |
| Trace or video on failure | `pytest-playwright` options | built in, in the HTML report | screenshots and video built in; the time-travel only in the interactive runner |
| Component isolation | every API route from fixtures | the same; component testing needs a framework | the same; component testing needs a framework and a bundler |
| New toolchain | none (pytest) | Node, `package.json` | Node, `package.json`, a 361 MB binary |

### The event stream

The page opens `GET /api/v1/cubes/{serial}/events?ticket=…` as an `EventSource`.
No runner can push events into a stream it intercepts:

- `page.route` (both Playwrights) and `cy.intercept` answer with a whole body.
  A body of `event: state\ndata: {…}\n\n` lines reaches the page,
  but the response then ends, the page's `onerror` closes the stream,
  and it opens a new one with a new ticket after 2 s.
  That is useful for the reconnect itself and nothing else.
- Playwright's `routeWebSocket` is for WebSockets, not server-sent events.
- `cy.intercept` with a response handler (`req.continue((res) => …)`) waits for
  the whole response, which a stream never finishes;
  only a spy without a handler lets the stream through.

So all three do what the smoke test does: let the real stream open
(its URL and ticket are recorded and checked),
and inject events by dispatching a `MessageEvent` on the page's `EventSource`,
which runs the page's own listeners.
In Playwright that is an evaluate in the page's global scope;
in Cypress it needs `state.events`, which section 4 says how to reach.
A truer test would have the server send the event:
a control port on the fake Cube that changes a device's state,
so that the server sends a real `state` event through the real stream.
That is a change to `massimo dev fakecube`, open question 3.

### The work ahead

The UI work in docs/roadmap.md and GUIDELINES/wip/HANDOVER.md adds,
in the order given there:
the pairing panel (a `paired` event and `…/pairing` routes),
backup and restore (an upload, a plan with its cost, a run with progress),
the notice when the server is gone, and later users and a login.
Each needs stubbed routes and events, which all three runners do the same way;
the server-lost notice needs the server stopped under a running page,
which a fixture that owns the server process does most simply
(a session fixture in pytest, a worker fixture in Playwright Test);
the login needs a context per user,
which Playwright's `storageState` and pytest fixtures give directly.

## 7. Screenshots as a product of the test run

The owner's Nextcloud app takes its store screenshots with a spec,
`tests/e2e/screenshots.cy.js`:
it runs only with `CYPRESS_capture=1`, puts the instance into one known state,
takes each capture under the name of the file it replaces,
and an `after:screenshot` hook in `cypress.config.cjs` moves it into `docs/Screenshots/`;
`scripts/slideshow.sh` then builds the store's animated GIF from them with ImageMagick
(each shot fitted to 940 × 700 on a 960 × 720 canvas, 3.5 s a frame, every frame
whole and opaque, checked with `identify` before the target is replaced).
A separate session is adding a screenshot job for Massimo with the existing
Python Playwright setup;
this section compares the runners and does not depend on that work.

### The set

The pages: the rooms, a device list, the configuration tabs, the log,
the settings, the appearance editor and Settings → Cubes; in light and dark,
at 1100 and 390 px, in English and German.
Seven pages, two modes, two widths and two languages make 56 pictures,
more where each configuration tab is a picture of its own.

### Reproducible data

The fake Cube's greeting fixes the rooms, devices and states.
What still moves from run to run:

- **Times**:
  the ages next to values, the Cube clock in the header,
  the server's start time in expert mode, the found Cube's `found_at`.
  Playwright's clock (`page.clock.set_fixed_time()` in Python,
  `page.clock.setFixedTime()` in JavaScript) fixes `Date` while timers still run,
  so polling goes on.
  Cypress's `cy.clock(now, ["Date"])` does the same when limited to `Date`.
  What the server reports (its start time) is masked
  (Playwright's `mask` option of `screenshot`) or answered from a fixture.
- **The serial and address**:
  the fixture's placeholders only, as everywhere.
- **Fonts and rendering**:
  the same Chromium version and the same system fonts give the same pixels.
  Taken on different machines, every picture changes;
  taken only in CI (or in the Playwright container),
  they change only when the UI does.

### Light and dark

Playwright sets `color_scheme="dark"` per context, which the page's
`prefers-color-scheme` query follows (`theme.js`).
Cypress has no option for it; in Chrome it takes a DevTools command
(`Emulation.setEmulatedMedia` through `Cypress.automation`).
In all three the page's own setting is simpler and tests the page's path:
`massimo.theme` set to `dark` in `localStorage` before the load.

### How each runner takes them

- **Python Playwright**:
  a test or script that walks the pages and calls
  `page.screenshot(path=…, full_page=…)` or `locator.screenshot()` for a panel,
  one context per mode, width and language.
  No hook is needed: the path is chosen at the call.
- **Playwright Test**:
  the same calls in a project of its own (`grep: /@screenshots/` or a separate config),
  the matrix from `projects`;
  `toHaveScreenshot()` could later compare against the committed set and fail on
  an unintended change (visual regression), with thresholds for anti-aliasing.
- **Cypress**:
  `cy.screenshot(name, { capture: "viewport" })`,
  saved under `cypress/screenshots/<spec>/` and moved by an `after:screenshot` hook,
  as the owner's config does.
  The headless window must be at least as large as the viewport,
  or the capture is scaled down (the owner's config sets the window to 1600 × 1000
  for that reason).
  Visual comparison needs a plugin.

### Where they are kept

- **Committed under `docs/screenshots/`**:
  a small set for README.md and docs/use/screenshots.md, in English, light and dark,
  at the two widths: eight to twelve pictures.
  A PNG of these pages should be 50 to 200 KB (an estimate),
  so the set is 1 to 2 MB, and every retake adds that to the history;
  so the set is retaken when the UI changes, not on every run.
- **A CI artifact**:
  the whole matrix of every run, kept for the artifact's retention,
  for review of a UI pull request without checking it out.
- **Both** is the recommendation: the artifact always, the committed set by hand
  (a `make ui-screenshots` target) when a pull request changes what it shows.

### A slideshow

An animated GIF for the README needs the frames of one size:
the 1100 px shots fitted to a canvas as the owner's script does,
the 390 px ones either in a slideshow of their own or two side by side on one frame.
ImageMagick's `convert` (or `magick`) is what `slideshow.sh` uses;
`ffmpeg`, which Playwright downloads for its videos, could do the same.
The owner's script carries over almost unchanged,
with the frame list from a file instead of `appinfo/info.xml`.
A video of a walk through the page is an alternative:
Playwright records one per context (`record_video_dir`),
and Cypress one per spec.

## 8. Recommendation

Keep Playwright, move the smoke test to pytest with `pytest-playwright`,
and run it in CI; do not adopt Cypress for this UI.
Cypress would bring the owner's familiar runner, but here it would test the page
without its CSP, reach the page's state only around that, add a Node toolchain
and a 361 MB binary, and change nothing about the event stream,
which every runner can only inject into.
Playwright Test in JavaScript is the better runner,
and the step to take once the repository gets a Node toolchain for another reason
(a linter for the UI's JavaScript, for example; open question 1);
the pytest structure moves to it test by test.

### Steps

Steps 1 and 2 are done (2026-11-06): `tools/ui-test/` is a pytest suite,
and CI's Screenshots job runs it with `UI_TEST_REQUIRED=1`
and uploads the traces of a failure, in place of a job of its own.

1. **First pull request, `test(ui-test)`**:
   `tools/ui-test/` as a pytest suite.
   `conftest.py` with the server fixture (what `run.sh` does now,
   `env -i` included),
   the page fixture parametrized over 1100 and 390 px and English and German,
   the autouse guard for console errors, page errors and horizontal scroll,
   and traces, screenshots and video retained on failure.
   The checks of `smoke.py` move into test files by area, none dropped;
   `smoke.py` goes in the same pull request, so nothing is tested twice.
   `requirements.txt` pins `playwright`, `pytest` and `pytest-playwright`;
   `make ui-test` stays the entry point and still says so and exits 0 without Playwright,
   unless `UI_TEST_REQUIRED=1`.
   `tools/ui-test/README.md` and the contract's test gate say how to run one test.
2. **Second pull request, `ci(workflows)`**:
   a job "Web UI" in `ci.yml`: `ubuntu-latest`, `actions/setup-go`,
   `actions/setup-python`, `pip install -r tools/ui-test/requirements.txt`,
   the browsers from `actions/cache` keyed on the Playwright version,
   `python -m playwright install --with-deps chromium`,
   `UI_TEST_REQUIRED=1 make ui-test`,
   and `actions/upload-artifact` of the traces and screenshots on failure.
   GUIDELINES/project/CI.md sections 2 and 3 say why it runs and what it needs;
   the `.github/` change takes a CHANGELOG bullet.
   Since 2026-11-06 the Screenshots job runs in Microsoft's Playwright image instead,
   with no `actions/setup-python`, browser cache or `playwright install`
   (GUIDELINES/project/CI.md section 3), and a job of its own would do the same.
3. **Third**:
   the four machine-translated languages,
   a short pass at 390 px each (the page loads in its language,
   every configuration tab and settings section opens,
   no console error and no horizontal scroll), where texts are longest.
4. **Then**:
   the screenshot set of section 7 on the same fixtures (the separate session's job,
   moved under the pytest fixtures where it is not there already),
   and a server per worker with `pytest-xdist` once the suite takes more than a minute.

### What it costs

- **A developer's day**:
  the first pull request is about one day (404 checks to move,
  mostly mechanically, and the fixtures);
  the CI job two to three hours with its iterations;
  the four languages two hours.
  The same suite in Cypress would be three to five days:
  every check rewritten in its chained, asynchronous style,
  the CSP and `state` worked around, the server started outside the runner,
  and the `package.json` set up.
  In Playwright Test, two to three days.
- **CI minutes**:
  the job is estimated at 2.5 to 3.5 minutes (Go build about 40 s,
  Python and the cached Chromium about 40 s,
  `--with-deps` system packages about 30 s, the suite about 45 s).
  It runs in parallel with the others, and the longest job, "Vet and test",
  took 4 min 47 s on 2026-11-06, so the wall time of a CI run does not grow.
  The repository is public, so GitHub's standard runners cost no paid minutes.
- **On the developer's machine**:
  the venv and browsers already installed stay (80 MB and 392 MB);
  `pytest-playwright` adds under 1 MB.

## 9. Open questions for the owner

1. Is a Node toolchain (`package.json`, a lockfile,
   `node_modules` ignored) acceptable in the repository at all,
   for tests or for a linter of the UI's JavaScript?
   If yes, Playwright Test in JavaScript is the next step after the pytest suite;
   if no, the pytest suite is where the UI tests stay.
2. Should the "Web UI" job be required for merging from the start,
   or advisory for a few weeks while it proves stable?
3. Should the fake Cube get a control port that changes a device's state,
   so that a test sees a real `state` event through the real stream
   instead of one dispatched in the page?
4. May `app.js` expose `state` for tests (for example `window.massimoState`),
   or should tests keep reaching it through an evaluate in the page's scope?
5. Should all six languages run the whole suite, or English and German the whole
   and the other four the short pass of step 3?
6. The committed screenshots: which pictures, at which widths and modes,
   retaken by hand or by a workflow that opens a pull request,
   and is a slideshow GIF wanted for README.md?
7. Is visual regression (a pull request failing on a changed picture) wanted,
   which would favour Playwright Test's `toHaveScreenshot()`?
