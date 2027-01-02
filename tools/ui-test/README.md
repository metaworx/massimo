# Web UI tests and screenshots

`make ui-test` runs `run.sh`.
The script:

1. builds massimo, the page's parts first (`make ui`);
2. starts a server set for each of four pytest-xdist workers (`UI_TEST_WORKERS`,
   default 4), each set: the fake Cube (`massimo dev fakecube`),
   which also answers discovery and has a device that joins pairing mode
   (`-pair 0a010d,0abcde,TEQ0000001`: a copy of the radiator thermostat 0a010d,
   two seconds after `n:`, again after it was removed), with `greeting.txt`,
   which is the protocol fixture from internal/protocol/cube/testdata plus an
   `L:` line with device states (measured temperatures included),
   a window contact, "Fenster Kind 1", that reports an open window,
   and an eco button, "Eco-Taster Kind 2" (0a010e, `test_rooms.py`),
   each with its `C:` line as a Cube sends one for every device,
   and its control (`-control`) on a loopback port of its own,
   which resets it before each test file (`conftest.py`, `known_cube`);
   `massimo serve` against the fake Cube,
   with the API token `ui-test-token` and without its poll of the Cube (`-poll 0`,
   `docs/ui-testing.md` section 1);
   the Cube comes from `MASSIMO_CUBE_KEQ0000100_ADDRESS` and `_NAME` ("Fake Cube"),
   which the server seeds into its store,
   `massimo.db` in the set's temporary directory; and the second server,
   of a Cube that is not connected (`test_home.py`), also with `-poll 0`;
3. waits until every program of every set says it listens on its own port
   and every server is connected to its fake Cube,
   and stops if one of them has stopped meanwhile:
   a server of another run on one of the ports would answer the same token;
   for the suite, it then takes a backup of each set's Cube by hand:
   a Cube without a backup gets one by itself a minute after the start,
   and one with a backup gets none during the run while its configuration
   stays as it was (an automatic backup waits 60 minutes after a change);
4. runs the pytest suite in this directory with `pytest-playwright` (Chromium),
   in the workers, a file's tests together in one worker (`--dist loadfile`),
   handing worker `gw<n>` set n's page address in `UI_TEST_URL`,
   the token in `UI_TEST_TOKEN`, the server's log in `UI_TEST_SERVE_LOG`
   and the fake Cube's control in `UI_TEST_CONTROL_URL`
   (`conftest.py` takes them from `UI_TEST_URL_<n>` and the others).

Set 0 runs on loopback ports of its own:
the fake Cube on 62919 (`UI_TEST_CUBE_PORT`) with its discovery on 23919
(`UI_TEST_DISCOVERY_PORT`) and its control on 63019 (`UI_TEST_CONTROL_PORT`,
the fake Cube's + 100),
the server on 8119 (`UI_TEST_API_PORT`) and the second server on 8120
(`UI_TEST_DOWN_PORT`, the server's + 1).
Set n takes the fake Cube's three ports + n and the servers' two + 2n,
so another session running the suite at the same time needs ports further apart
than twice its workers, and a fake Cube's port 100 away from another's control.
The programs run in empty temporary directories without the caller's environment,
so a `.env` or `MASSIMO_*` variables can't point them at real hardware.
The servers make no server backup for the night's run they missed
(`serve -backup-catch-up=false`): a fresh store has missed every one,
and a backup made five minutes after the start would join the server backups'
list in the middle of a test, moving what its clicks aim at.
All are stopped at the end.

`UI_TEST_WORKERS=1` runs the suite in one process against one set,
as before the workers; so does a machine without pytest-xdist,
which `run.sh` says.

When Playwright, pytest or pytest-playwright is missing,
`make ui-test` says so and exits 0;
with `UI_TEST_REQUIRED=1`, which CI sets, it exits 1 instead,
as it does without pytest-xdist and more than one worker.

## Running all, one file, one test

```sh
make ui-test                                          # the whole suite
PYTEST_ADDOPTS='-k cubes' make ui-test                # the tests whose names match
PYTEST_ADDOPTS='-k "hidden and 390-de"' make ui-test  # one test in one case
UI_TEST_CASES=390-en,390-de make ui-test              # some cases; a CI job runs one
UI_TEST_CASES=390-en UI_TEST_SHARD=2 make ui-test     # one case's second shard, as a CI job
tools/ui-test/run.sh smoke test_log.py                # one file
tools/ui-test/run.sh smoke 'test_log.py::test_log_changes[1100-en-chromium]' -x
UI_TEST_WORKERS=1 make ui-test                        # in one process
KEEP=1 make ui-test                                   # the work directory kept
UI_TEST_SCALE=2 make ui-test                          # every wait twice as long
UI_TEST_REPEAT=3 UI_TEST_SHUFFLE=42 make ui-test      # each test 3 times, in seed 42's order
PYTEST_ADDOPTS='test_parts_guard.py' make ui-test    # the parts' guard alone
PYTEST_ADDOPTS='test_parts_guard.py -k rooms' make ui-test  # the guard of one region
```

`PYTEST_ADDOPTS` is pytest's own;
`run.sh smoke` hands the arguments after it to pytest,
whose working directory is `tools/ui-test/`, so files are named from there.
A test's id carries its case: `1100-en`, `390-en`, `1100-de`, `390-de`,
then the browser, and under `UI_TEST_REPEAT` its repeat (below).

pytest-playwright keeps a failed test's screenshot in `tools/ui-test/results/`,
one directory per test (gitignored).
`run.sh` empties `results/` at the start of every run of the suite,
so that what it holds is always the last run's,
also of one that stopped before its first test,
and a passing run leaves it empty (AP CleanRuns, D3-A).
A run whose tests failed also keeps each set's `serve.log` and `fakecube.log`
in `tools/ui-test/results/logs/set<n>/`, copied at its end, after the retry,
so that they hold both passes,
before its cleanup removes the temporary directory that held them;
a passing run leaves none.
They say what the servers did meanwhile, a reconnect of their own among it,
which a screenshot does not show (AP ServerTraffic, D4-A),
and hold only the suite's test data:
the server redacts keys and tokens in its log.
The first pass records no trace and no video:
the trace's DOM snapshots make every step slower,
840 ms instead of 14 for a step in System settings at 1100 px,
and slow every wait with it;
the video took a quarter of a second of every test's set-up and tear-down:
1100-en took 250 s with it and 218 without, in four workers,
on 2026-11-19 (AP TestSpeed, D8-A).
When tests fail, `run.sh` runs them once more with both
(`--last-failed --video retain-on-failure --tracing retain-on-failure`,
the same arguments), at four times the scale (below),
and keeps the screenshot, the video and the trace of each that fails again
in `tools/ui-test/results/retry/`;
it says whether they failed again, and the run fails either way:
a test that passes only the second time is flaky, not fixed.
`PYTEST_ADDOPTS='--video retain-on-failure' make ui-test`
records the first pass's videos as well.
The first pass ends with its 20 slowest phases,
each a test's set-up, call or tear-down (`--durations=20`),
in CI's UI jobs' logs too, so that a run shows where its time went;
`PYTEST_ADDOPTS='--durations=0'` lists them all;
the retry lists none of its own.
`python -m playwright show-trace <trace.zip>` replays a trace step by step,
with the page's DOM, console and network at every step.

`UI_TEST_SCALE` stretches every wait of the suite:
each wait of `helpers.py`, every page's default timeout,
each time a test states (`scaled_ms`) and each request of a test's own
(`api_call`) lasts its seconds times the scale,
a positive number,
as `MASSIMO_TEST_SCALE` does for the Go tests.
Where it is not set, `run.sh` takes the host's load per core,
the one-minute load average over the CPUs where that is above 1,
to the hundredth and at most 8, and 1 otherwise,
by the Go kit's rule (`docs/testing.md`, "The scale");
the run's first line names the scale and where it came from,
and CI sets 1.
A slow machine sets more;
`run.sh` refuses a value that is not a positive number.
Its retry runs at four times the scale given,
since the trace and the video slow the page as well: a test's set-up,
which loads the page, took up to 3.8 times as long with them as without,
a test's call twice as long at the median (1100-en, three files, 2026-11-26).
A window that waits for nothing to come is not scaled (`docs/ui-testing.md`,
section 1, "The scale").

`TEST_NICE` is the run's niceness, so that a local run gives way to the
host's normal work (`docs/testing.md`, "The suites"):
10 where it is not set, 0 where `CI` is set, as GitHub sets it,
and 0 runs at normal priority.
`run.sh` takes it itself, whether `make ui-test` starts it or not:
where it runs below that niceness it starts itself again under `nice`, once,
and its servers, fake Cubes, pytest and Chromium inherit it;
it keeps a higher niceness it was started with,
and the run's first line names the niceness and where it came from
(`niceness 10 (TEST_NICE unset)`).

`UI_TEST_REPEAT=<n>` runs every test n times,
each repeat a test of its own, its id ending in `1of<n>` to `<n>of<n>`
(`test_scroll.py::test_slow_scroll_goes_down[1100-en-chromium-2of3]`),
so that `--last-failed` and the workers tell them apart.
`UI_TEST_SHUFFLE=<seed>` orders the tests by the seed,
a whole number, which the run's header prints with the repeat:
the files by a hash of the seed and each file's name,
a file's tests together, by one of the seed and each test's id.
A test's place depends on its own name alone,
so the same seed with the same tests and cases gives the same order,
and one file, a `-k` or the retry's `--last-failed`
keeps the order it had in the whole run.
The workers (`--dist loadfile`) are handed whole files
in that order (`run.sh` passes `--no-loadscope-reorder`,
which pytest-xdist 3.8 has; without it they take the largest file first),
and each runs a file's tests in it;
which worker takes which file still depends on when each is free.
Without a seed the order is pytest's, the files' and their tests' own.
A value that is not a whole number, or a repeat of 0, stops the run.
No plugin is needed: `conftest.py` parametrizes and sorts the tests itself.
`UI_TEST_SHARD=1`, `2` or `3` runs a third of the tests, as CI's jobs do,
three a case (AP SteadyTests, Block 22; `SHARDS` in `conftest.py`),
the other shards deselected:
the test files dealt out the longest first, by their lines,
each to the shard with the fewest lines so far,
the lowest where several have as many,
and the tests of a file of `SHARDED_BY_TEST` (`conftest.py`), the parts guard's,
one by one, by the index of their region modulo 3.
A shard depends on the files alone, never on what a run selects,
so a `-k`, a file named or the retry's `--last-failed`
finds each test in the shard it ran in,
and a new file goes to one of them.
`test_shards.py` collects the suite whole and as each shard, in all four cases,
and fails where a test is in more than one shard or in none;
it also holds `.github/workflows/ci.yml`'s matrix (`shard: [ 1, 2, 3 ]`)
and its job names' "/3" to `SHARDS`,
and that a run stops where `UI_TEST_SHARD` is out of range or no number,
or the old `UI_TEST_HALF`, which nothing reads any more, is set;
it runs in 1100-en alone.
Any other value stops the run.
`UI_TEST_JUNIT=<file>`, from the caller's directory,
has the first pass write its JUnit XML report there (`--junitxml`),
and the retry its own beside it, the name's `.xml` turned into `.retry.xml`;
each test's carries the property `worker`, the pytest-xdist worker,
`gw<n>`, whose server set it ran against (`conftest.py`).
The UI soak (`.github/workflows/ui-soak.yml`, `GUIDELINES/project/CI.md`,
section 2) runs every test three times, shuffled, in each case,
and lists in each job's summary the tests that failed in a repeat,
each with its case, how many of its runs failed,
and each failed run's worker and what the retry did with it, on which worker,
from those reports (`soak_summary.py <junit.xml> [<title>]`; AP SteadyTests,
Blocks 8 and 11):
a test that fails on one worker alone met what an earlier file left on its server,
and a retry lands on whichever worker is free.

The run's sets, its `massimo` and the servers' logs and stores are in its work directory,
`massimo-ui-test.XXXXXX` under `TMPDIR` (`/tmp` where it is not set),
which holds the run's PID in `pid` and goes at the run's end.
A run that was killed, whose cleanup did not run, leaves its own behind;
a later run removes each of the user's whose run is gone and that is older than a day,
never one in use, so that another checkout's run keeps its own.
`KEEP=1` keeps the run's work directory, passed or failed,
with a file `kept` in it from the start, which the later runs leave alone,
and prints its path; it is then removed by hand (AP CleanRuns, D4-A).
`tools/workdir/workdir.sh`, which the emulator suite shares,
makes, sweeps and keeps it (`tools/workdir/README.md`; AP EmulatorRuns, D3-B).

## The fixtures

`conftest.py` holds them:

- `case`:
  every test runs four times, at 1100 and 390 px,
  in English and in German (from the browser context's locale);
- the mark `cases`, with case ids such as `1100-en`:
  the test runs in those cases alone,
  and is deselected in the others as the suite is collected,
  before a fixture loads a page for it (AP TestSpeed, D9-A),
  as `test_parts_guard.py` is;
  an id that is not a case fails the marked test in every case;
- `page`:
  a browser context of its own per test and case (pytest-playwright's `context`,
  with `browser_context_args` set from `case`),
  the token put into `localStorage` before the page loads,
  the page loaded with its room tiles and its event stream open;
  it waits 30 s for the tiles (`helpers.wait_rooms`, scaled),
  longer than the page's own limit of a read, 20 s,
  so that a late read fails as the page fails it;
  on a timeout it names the API reads still open and the page's message line;
  its default timeout, as every page's of a context of the suite, is 5 s,
  scaled (`helpers.page_defaults`);
- `watch`:
  what the page did, for a test or the guard to look at: the stream requests,
  the used ticket handed out, console and page errors,
  and in `expected` the refusals a test causes on purpose (the URL's end,
  the status);
- `guard` (autouse): a test fails on a console error, a page error,
  or a horizontal scroll left at its end;
  the refused stream of the stream test, the stubbed 503 of the discovery
  and what a test lists in `watch.expected` are expected;
- the marker `used_ticket`: the page's first stream gets a used ticket,
  which the server refuses with 401,
  and the page is handed over before the stream is open again;
- the marker `clock`: Playwright's clock installed before the page's scripts,
  its time flowing as the real one,
  which the test moves on (`page.clock.run_for`, `page.clock.fast_forward`);
  a test sets the page's wall time with `page.clock.set_system_time` and an
  aware `datetime`,
  which moves `Date` alone and runs no timer (a float would be taken as seconds
  and multiplied by 1000, as with `pause_at`);
  a test pauses it with `helpers.pause_clock(page)` alone,
  at the page's now and 50 ms on (and further on where that is past once the call arrives,
  as under a trace):
  at the pause Playwright runs once every timer due up to its time,
  a pending animation frame among them,
  and after it no timer and no frame of the page's comes until the test runs it,
  so that nothing due later than the pause has run;
  the helper hands Python's `pause_at` seconds, which it takes,
  where the page's `Date.now()` is milliseconds: given those,
  the clock jumped millennia ahead and fired every timer of the page's at once,
  its poll and its stream's renewal among them;
  a test module that calls `clock.pause_at` itself fails its collection with the
  helper's name (`conftest.py`), where the call is written `….clock.pause_at(`,
  not through another name for the clock;
- the owner's password, `OWNER_PASSWORD` of `helpers.py` (AP KeyLife v1.3,
  D41-A): `run.sh` sets it through the API on both servers of every set,
  before it adds the users below,
  while the store has had no way in and the first password is not asked;
  the session-scoped autouse fixture `owner_password` sets it on a server
  started by hand where the owner has none, and stops the run where it cannot;
  `api_call` answers a `403 password_needed` with a proof (`POST api/v1/login`
  with `"purpose": "proof"`) of `password`, the owner's for the suite's token,
  and sends the request once more with `X-Massimo-Password-Proof`;
- the users `run.sh` adds to every set by `massimo user add`,
  after the owner's password:
  `operator` (password `op-password`, `OPERATOR_PASSWORD`),
  `guest1` (`visit-pass`) and `viewer1`, a viewer with a password,
  the user whose `/me` `stub_me` answers,
  so that the personal page of a test that stubs a capability set
  reads a user the store holds (AP IntegrationLeftovers, D38-A);
- the mark `fresh_session`: the page holds a session of the owner's
  signed in by its password (`POST api/v1/login`) in place of the key,
  so that a change that gives access made in the page within five minutes
  is not asked for the password; `ended_sessions` ends it after the test;
  a test that saves a change of a key, of the idle limit or of its own sign-in
  in the page with the key is asked, as a pasted key is at every such change;
- the mark `browser_context_args`, pytest-playwright's own:
  the test's context gets those arguments on top of the case's viewport and locale,
  `timezone_id` for a page in a zone of the test's own (`test_room_updates.py`,
  in `Europe/Zurich`);
- `failed_sign_ins_settled` (autouse): after every test,
  the failed sign-ins the server holds open are settled with the token,
  so that the notice of a wrong password one test typed
  stands over no later page of that user (`docs/ui-testing.md`, section 1);
- `failed_checks_forgotten` (autouse): after a test that opened a context
  without the token (`new_context`), one request with the token forgets the
  failed token checks its pages counted against 127.0.0.1;
  after every test, the set's store (`massimo.db` beside `UI_TEST_SERVE_LOG`)
  has none counted against an address, or the test errors at teardown;
- `ended_sessions` (autouse): after every test,
  the sessions on the server that it made,
  by a sign-in in a context of its own or in its page,
  are ended (`docs/ui-testing.md`, section 1);
- `after_pages`:
  takes the steps that remove a user or a Cube the test made
  and runs them once the test's pages are closed,
  `after_pages(lambda: remove_user(name))`,
  so that no read of a page meets a 404 for what is gone (`docs/ui-testing.md`,
  section 1);
- `reads`:
  the page's own reads answered with the server's data and what the test put in
  (`helpers.Reads`),
  so that the page's poll and the reads that events and actions start keep it:
  `reads.cube(serial, **fields)`, `reads.found(cube)`,
  `reads.change(pattern, fn)` and `reads.clear(pattern)`,
  and `reads.age(rid, seconds, already)`, how old a room's values are;
- `stream`:
  the page's event stream as the page took it, from a mark (`helpers.Stream`):
  `stream.mark()`, `stream.wait(what, kind, …)`,
  which on a timeout says what came since the mark, and `stream.since(mark)`.

`conftest.py` also holds `api_call`, a request of the test's own to the API,
`clear_preferences`, which the page fixture calls,
and `server_holds_settings(holds, token=None, schemes=(), **values)`,
which sets whether the server holds a user's settings and colour schemes,
the page fixture's user's unless a token is given:
with `holds` the preference `ui`, the values given over the page's defaults,
and the preference `schemes`, the list of the schemes given, empty by default;
without it neither (AP SteadyTests v1.1, D14-A, and v1.2, Block 19).
A sign-in and a page's load take what it holds, and hand a server that holds
none the browser's, so a test whose outcome depends on which sets it
(`docs/ui-testing.md`, section 1).

The page fixture puts `helpers.PAGE_KIT` into the page before its own scripts:
it records the events the page's listeners take, for `stream`,
and lets `isolate_log` and `wait_log_live` work on the log;
the page's code is not changed.
`docs/ui-testing.md`, section 1, says when a test needs which.

`fake_bridge.js` is the app's bridge for `test_connect.py`,
`window.massimo` as docs/app.md describes it,
recording every call in `window.__fakeBridge.calls`.

`helpers.py` holds the texts the tests expect in both languages,
the stubbed answers, `wait_until`, `named_buttons` and `found_text`,
`scroll_settled`, which waits for a smooth scroll to end
before a test scrolls on its own
(Chromium's compositor can undo an instant scroll sent during it),
`animations_done`, which waits for the transitions under an element to end
before a test reads the style they lead to,
`open_main_menu` (the header's ☰) and `sign_out` (on the personal page),
and `show_view`, which opens a page as a user does:
Rooms, the log and System settings with their header button,
or the log and System settings from ☰ on a narrow screen,
My profile and My settings from ☰'s Personal settings.
It also holds what the fixtures `reads` and `stream` are made of,
and `isolate_log` (the log holds the test's own lines alone),
`AlertsStub` (the log's open alerts and their settle answered from the test's list,
as the server answers them),
`alerts_after` (the page fixture's reads of the alerts,
without those an earlier test left),
`wait_log_live` (the log takes the stream's state events:
in place of a fixed wait of 1.6 s),
`safe_route` (the one route handler that lets go a request the page no longer waits for,
and reports to the guard any other error and a request it had to abort),
`undo` (a cleanup's step that says what it could not undo),
`own_id` (an id of the test's own, new at each call,
for what it makes that no API removes),
`taken` (Playwright's `expect_response` for a block,
and a wait at its end until the page has read that answer's body too,
with `TAKEN_KIT`), `released` (a request the test holds let go, by `continue_`,
`fallback` or its own answer, and its answer taken by the page,
waited for as long as the page waits for it, `waitOf` of `app.js`,
not Playwright's default of 5 s) and `cleanup` (every step of a cleanup runs,
the first error raised at the end).
What several test files did alike is there too:
`load_cubes` (a load of the Cubes' list, its reads answered),
`same_and_open` (a list that `mark` marked, still the same and open),
`stub_me` (the page signed in as `viewer1` with given capabilities),
`open_cube_panel` (the fake Cube's panel in System settings, open),
`same_box` (the sign-in card where it was, by `LOGIN_BOX`),
`scrolled_to` (the window scrolled at once, and at rest),
`commit_field` (a value typed into a field and committed with one change,
as a person's leaving the field sends it, where four files dispatched a
second one after the fill, `test_notifications.py`'s `set_value` among them),
`open_by_key` (a closed menu opened by a key on its summary,
the key's default prevented, so that the page did not scroll,
and the focus moved once, to the element given),
`press_watched` (a key's press watched from the window:
whether its default was prevented,
and each element that took the focus until the page settled,
so that a focus given twice, a task apart, shows,
looked at from here as `wait_until` does,
so that it returns under a paused clock;
`press_prevented` the first alone),
and `click_aside` (a click in the page's margin, outside every menu).

The four cases share the one server of a worker,
so a test that changes the server's store puts it back,
and a file that leaves it otherwise than it found it fails at its last test's tear-down,
naming what it left (`known_cube`, `server_left`; `docs/ui-testing.md`,
section 1); what a test stores in the browser goes with its context.
So do the files of a worker, in whatever order the scheduler gives them,
and the API's lockout is the server's too:
a page without the token counts a failed token check with every request,
and ten within a minute, a wrong password among them,
lock the address out for five minutes (429),
hence `failed_checks_forgotten`.

## What the tests check

- `test_rooms.py`:
  the page loads with room tiles and the right language;
  a tile's device list and its configuration open,
  every configuration tab shows, and the configuration closes;
  the room with the open window shows "Open" on its tile, and only that room,
  and the badge goes when a state event closes the window;
  the measured temperature shows its age;
  after a state event makes the first room's thermostat 30 hours old and stale,
  the tile warns, the temperature is greyed,
  and the device list shows the stale badge and the values' ages,
  with the type, the radio address, the exact times
  and the server's start time in expert mode;
  at 320 to 390 px, with a wide font's letters too,
  the longest values of an RT, a WT and the virtual WT stay in their row,
  Set and Actual under the others at 320 px;
  a state event while a device's name is typed in the configuration keeps every key,
  and the tile is the one it was, also once the focus has left;
  a switch point's time typed part by part keeps the focus,
  marks the day as changed, and Send right after it sends the time (stubbed).
- `test_room_unset.py`, a room without an RT or WT (AP Dropdowns, Block 1),
  its devices taken out of the page's read of the rooms,
  one room left empty and one with its window contact alone:
  the card keeps IS – and SET –,
  its stepper, SET's list, AUTO, MANU and MORE greyed,
  each saying why in a tip by a click, Enter or Space, nothing sent,
  and MORE's menu not opening by the arrow keys either;
  Delete, in the empty room's ⋯, asks with the focus on its action;
  the configuration greys the tabs it cannot use, a rename still works,
  a role without `rename` reads the reason in the tabs' place,
  a tab left on that is no longer available gives way,
  its result line with it,
  but not that of the write that removed the last device,
  one with unsaved changes stays until they are reset and sends none of them;
  what is open or waits on a card closes as the room loses its last thermostat,
  nothing sent;
  the tip follows its button and goes when a thermostat comes back;
  a room with an RT or WT greys nothing.
- `test_header.py`:
  the Log button's symbol is a sheet, taller than wide;
  the 👤 menu names the owner by the suite's key and offers Forget key,
  fits the window, and closes on Escape, on a click outside and on a choice,
  My settings opening the settings;
  on an open server (`/me` stubbed) it says so, without Sign out;
  a room's ⋯ and 👤 are one open at a time;
  each page puts its name into the address, back and forward move between them,
  and a reload opens the log and My profile again with the header in view;
  System settings in a viewer's address (`/me` stubbed) shows Rooms;
  at 1100 px the header is one line in its order, the brand, the time with ↻,
  the connection, 🏠 👤 📄 ⚙;
  at 390 px 🏠 👤 ☰,
  and ☰ opens the log and System settings and is highlighted on them.
- `test_home.py`:
  Rooms on the second server, whose Cube sits at a closed port,
  says that the Cube is not connected, the address the server tries,
  that no data has come and what to check,
  and its button opens System settings → Cubes; with the Cube list stubbed,
  it says that no Cube is configured,
  and for a Cube that dropped after its rooms loaded it stands above the rooms,
  with when the last data came.
- `test_header_updates.py`, the header as parts (AP UiParts, Block 6),
  the Cubes' list stubbed:
  every Cube's problem list, open, stays the same element and open through
  a poll and lists the device with a problem the poll brought;
  Cube settings' choice of the Cube, open, stays open with the focus on the Cube shown
  and shows the Cube's new name the poll brought.
- `test_room_updates.py`, the room tiles as parts (AP UiParts, Block 7),
  each case of the fresh look's probe a test,
  with a state event or a reload of the rooms between: More,
  ⋯ and a problem list stay open; the focus stays on +, also after Enter on it,
  and on a device's ⋯ and its Lock item, its menu staying open;
  a text selected stays selected;
  a failed write's result line stays;
  the holiday form's temperature typed and its focus stay,
  also through a reload; the device list stays open;
  the virtual thermostat's address typed stays;
  a name typed in the configuration stays, also once the focus has left;
  a click on + counts with a state event or a reload between its press and its release,
  and from the configuration; the tile is the element it was;
  a new setpoint is shown;
  in the House panel a room unticked and the focus on its checkbox stay through
  a reload of the rooms.
  Seventeen of them failed on the page before the move.
  With them are the House tile's tests: its name, the Cube's;
  its form's one choice (AP RoomsPage v1.0, Block 7), what each choice
  offers and its defaults, the date hidden while Permanently,
  a typed temperature and end kept, a past end forgotten;
  its lowest and highest; a room renamed or removed followed;
  and tomorrow morning, the default end of the House form's Until and of
  a room's holiday form, on the evening before the spring change of the
  clocks and just after midnight on the day of the autumn one,
  the page in `Europe/Zurich` under Playwright's clock.
- `test_pairing_updates.py`, a Cube's pairing as a part (AP UiParts, Block 9),
  `GET …/pairing` answered as running with a device that joined,
  and with the second from its paired event on:
  the joined device's form, its name and room, the countdown and Stop
  stay the elements they were, with what is typed and the focus,
  through the countdown, a pairing event, another device that joins
  and a reload of the Cubes;
  on Cube settings the time typed and its focus stay through a pairing event and a reload.
  Both failed on the page before the move.
  After a sign-out, and for another user signed in after an expired session,
  the joined device's form holds nothing typed, no request of the pairing goes
  while the sign-in is asked, and the Cube's rooms are asked for again
  before the form offers any.
- `test_repair_updates.py`, the repairs as parts (AP UiParts, Block 9),
  the repairs' routes stubbed with a preview:
  a device's box, its listing's name typed and its question open,
  with the focus in the name, stays the elements it was with Repair…
  through a state event, a reload of the rooms and a rename of the device;
  the Cube's box with its question open stays, the focus on No,
  through a rename of the Cube by a poll;
  a box with its question open is gone after a sign-out
  and for another user signed in after an expired session.
  Both failed on the page before the move.
- `test_admin_updates.py`, System settings' lists as parts (AP UiParts,
  Block 10, with AP UnsavedMarks, Block 5): a user's, a role's,
  a provider's and an integration's fields typed and not saved,
  and the new item's forms,
  stay the elements they were with what is typed (and the focus,
  through a reload) through a save in another panel,
  the list read again and System settings shown again; the form left,
  the section's pill shows its disk,
  which opens the panel with the focus in the form,
  ☰ the mark and its System settings the disk,
  red after a failed save and the worse of it and the log's warning;
  Reset clears them; a user gone from the server forgets its form; a new user's,
  role's and provider's form takes the focus in its first field as it is drawn,
  and what is typed at once in a later field stays there,
  under the paused clock; a capability refused for every role shows as stored;
  a Cube settings draft marks ☰ and its Cube settings (D24);
  a pill's item unfolds a folded card and puts the focus in the form; a user's,
  a role's and a provider's Remove asking stays and removes that item alone;
  a key made is gone at the next read;
  a capability's switch keeps the focus while it saves;
  an identity's Change closes when saved and is forgotten with the identity;
  an approval is followed across pages and not while its card is folded;
  "Integrations may ask" keeps the focus;
  the integrations are forgotten at a sign-out and for another user after a 401,
  and a list that answers late shows nothing; a restore's Send asks a warning
  first (AP Dropdowns v1.3, Block 14), on Cube settings and in Maintenance's
  fold: Escape and Cancel give Send the focus, an Enter held down presses
  nothing, Yes sends once with Send staying off meanwhile, the plan's title has
  the focus once it is taken, a refusal leaves the plan, a file's plan asks too,
  and says that the Cube's settings are kept first as a backup only where its
  list is read and the server keeps one (a list that answers 503 has no such
  line), and a plan that goes takes its question; a running restore stays in sight,
  a plan goes with its backup, a plan that answers late shows nothing,
  and the backups are forgotten for another user after a 401;
  a backup's Delete asking and the format chosen stay,
  and a restore shown on Cube settings shows in Maintenance's fold,
  Cube backups'; after a sign-out,
  and for another user signed in after an expired session, nothing typed,
  no list, no key made and no restore shown is left.
  The users, roles, providers, integrations and backups it makes it removes.
  The server takes ten registration requests of integrations per address in ten minutes.
  In each case `test_integrations.py`'s register and link,
  `test_admin_updates.py`'s followed approval
  and `test_users.py`'s holder of `integrations` make a real one each,
  `test_integrations.py`'s approval that asks for the password one more in its two cases,
  and `test_unit_source.py` one for all its cases;
  the other integrations tests answer their reads with stubs.
  The four cases make fifteen over the run's servers,
  so a run in one worker, or one repeated within ten minutes,
  can meet the limit
  (429) until the ten minutes have passed or the servers are started anew
  (`docs/ui-testing.md`, "An id of the test's own").
- `test_unit_source.py`, the kit's source of heating units
  (`docs/ui-testing.md`, "A heating unit's source"), through the API alone:
  its unit is listed, connected and available with the values put,
  a value taken back with `null` is gone,
  a set and an action reach it as commands, one confirmed, one refused
  with the source's text, and one left pending ends with the unit's removal;
  in one case, after its stream is dropped the unit is not connected,
  a command is still taken, 15 s later refused,
  and once the source is back the command taken meanwhile reaches it;
  in one case each, a silent source stays connected for the while
  and starts its signs of life again on the same stream,
  and a source whose integration is disabled and enabled again
  is brought back by `connect()` on a stream anew.
- `test_maint_updates.py`, Maintenance and System info as parts (AP UiParts,
  Block 12), `GET /api/v1/update` stubbed, nothing installed,
  restarted or rebooted: Software update keeps a line selected,
  Update's question and its buttons through the header's check and Maintenance
  shown again; a newer release takes the question back;
  the channel stays on and keeps the focus while it saves; a sign-out,
  and another user signed in after an expired session,
  end the reading while the helper works and take the question back,
  and a reading that answers late starts nothing; while Maintenance is shown,
  a resync of the stream shows the newer release, Rooms shown reading nothing,
  a burst of events reads once and once after it,
  a burst left by its page makes no second read,
  an update asked for elsewhere is followed with its grace and takes the question back,
  a refused request leaves the reading its buttons,
  an old update event starts no reading,
  the helper's reading takes no event's read,
  the channel's own change event reads nothing behind its back,
  a question taken back leaves a focus elsewhere where it was,
  the next user is followed again,
  and a read asked for before the session ended is not made;
  an interval stays on and keeps the focus while it saves;
  the delay typed and the restart's question stay the elements they were through
  Maintenance shown again;
  the restart's question goes where the restart is no longer offered,
  the reboot's where a reboot waits;
  the session's end ends the following of a restart,
  a /healthz that answers late saying nothing,
  and forgets the delay typed and the questions;
  a setting set elsewhere shows while Maintenance is shown,
  Rooms reading nothing; a resync reads the restart's row once,
  nothing for Rooms, nothing while this page follows its restart;
  an interval's own change event reads nothing behind its back;
  another setting changed during the own PUT is read after it;
  the settings file read again shows what waits with nothing read;
  a read at warn reads what the next start refuses,
  one at info takes it away with nothing read;
  a reboot event keeps this page's wait, which follows at its time;
  an event keeps the restart's question and the delay,
  and takes the reboot's back where a reboot waits;
  System info keeps a text selected through a certificate's reading and a copy's "Copied",
  its folds and its copy icons through the page shown again;
  the session's end forgets its facts and the settings in effect,
  and a reading that answers late shows nothing;
  a resync reads the facts and the settings in effect once while it is shown,
  nothing for Rooms; a Cube changed reads the facts;
  a resync that finds the certificate being read reads it anew,
  also after the readings gave up;
  the session's end between two readings reads no more.
- `test_personal_updates.py`, Personal settings as parts (AP UiParts, Block 13,
  with AP UnsavedMarks, Block 5):
  My profile's display name and a new password typed stay the elements they were
  with what is typed through the personal page shown again, nothing sent;
  the display name left unsaved shows the card's pill,
  which unfolds the card with the focus in the form,
  ☰'s mark and its Personal settings' disk, and Reset clears them;
  a password typed marks its form changed and Reset empties it;
  after a sign-out, and for another user signed in after an expired session,
  nothing typed is left, and a read of the user that answers late draws nothing;
  in the app (fake_bridge.js) a linked account is named by its provider's name,
  and a current password filled in alone is no change;
  My settings' poll being typed stays, the element it was with the focus,
  when the user's settings arrive, and is saved as it is left;
  the scheme editor's name and a hex value half typed stay with the focus when
  the settings arrive, and Close drops the draft;
  a colour changed and left shows My settings' pill,
  which brings the editor back into sight from a folded card,
  ☰'s mark and Personal settings' disk, and Reset clears them; after a sign-out,
  and for another user after a 401, no scheme is being edited;
  Save as and Enter in the name save only a change (D204),
  and another scheme chosen or an import drops the draft;
  a notification's delay refused on its field stays,
  the element it was with its mark and the focus,
  and the name of this device typed too, through the personal page shown again,
  nothing sent; after a sign-out, and for another user after a 401,
  the name typed is gone,
  and a read of the devices that answers late draws nothing;
  a rule changed just before Sign out is sent once, under the owner's token,
  and nothing for the operator after it (D205),
  and one changed before another user's sign-in after a 401 is not sent;
  a read that finds a change waiting keeps it and sends it;
  the rules are off until the first read has answered.
- `test_data_updates.py`, the page's data as signals (AP UiParts, Block 15):
  on every page with a row, the log and Rooms,
  each data source applied once (the poll, the loads, the reload,
  a state event per device, the log's sign, the ages' minute, who is in,
  the settings and the language applied again) reads under `/api/v1/` what it
  read on the page before the data became signals, path for path:
  no part reads again because the data it draws from were written.
- `test_shell_updates.py`, the page's chrome as parts (AP UiParts, Block 14):
  every page with a row and Rooms, shown in turn twice with the poll held,
  read under `/api/v1/` what the page before the pages' store read at each showing,
  path for path, and nothing more at a change of page,
  but Rooms,
  which polls, its rooms with it,
  and starts the poll anew (AP ServerLimits, D17-A);
  Rooms shown from Maintenance, by its button and by back,
  polls once,
  the Cubes, the log's alerts, the version, the rooms and the devices,
  starts the poll anew,
  and names a room as the rooms' read renamed it meanwhile;
  under the paused clock Rooms shown polls at once, none comes at the old pace,
  and the next a whole interval after it;
  Rooms' button while Rooms is shown reads nothing and leaves the poll,
  and the page's start reads the rooms once;
  System settings reads the roles once where their answer comes last
  (AP SteadyTests v2.11, Block 28),
  the user list's role choice taking the read under way and offering what it answers,
  or the default roles where it fails;
  Maintenance, Cube settings and My profile,
  shown again while the kinds of server backup target,
  the Cube's devices or the sign-in providers are still being read,
  ask for them once;
  a thermostat's row drawn again while its device's configuration is being read
  asks for it once (AP SteadyTests v2.12, Block 29);
  an offset saved while that read is unanswered is what the device list shows
  afterwards, the old answer neither shown nor kept,
  whether it comes before the new one or after it;
  the same where the thermostat is removed meanwhile
  and the rooms still have it,
  and where a virtual wall thermostat's settings are saved while they are read
  (AP SteadyTests v2.14, Block 31);
  two loads of the Cubes that overlap ask for the Cube's daylight-saving rules once,
  a connected Cube without any is asked once,
  and a read that failed, or a Cube the server has not read yet, is asked again;
  Personal settings shown while a sign-out waits for the signed-out language's
  table reads nothing of My profile, and the page ends signed out;
  in that wait the rooms are gone, the stream closed, the poll stopped,
  the personal row says nobody and the tiles are shown (D211);
  the personal page's sections menu, an item in focus,
  stays the element it was through who is in read again and the language applied again;
  after changes of page in both orders of the rows,
  the cards' scroll margin is the shown row's height and an item of the sections
  menu brings its card's head to rest below the row.
- `test_sign_in_updates.py`, the sign-in as parts (AP UiParts, Block 14):
  in the app,
  Create the owner turns until the app has answered whether it kept the login
  and the card has closed, and a second submit meanwhile creates nothing;
  a name and a password typed, the focus, a refusal and the way chosen stay,
  the same elements, through a second 401, the providers read again,
  a change of language and who is in read again;
  the fields are emptied at an opening alone, never at the closing;
  the fingerprint's button keeps the user's name at a change of language,
  and stays the same element, turning,
  while the system's prompt is open and the status and the language change;
  the fingerprint's button is off while the password signs in,
  and from its press until its answer the card is working, both ways' Sign in,
  both Cancels and Select server off;
  a fingerprint's session that comes once the page signed out behind the card is
  ended at the server and kept by nobody,
  and a late refusal says nothing in a later opening,
  the app's status read again (AP AccessEnds, Block 1).
- `test_sign_out_late.py`, an answer that comes after a sign-out (AP UiParts,
  Block 14, D212): the search for Cubes,
  the House's writes to every room and in Eco, a pairing's Start,
  Cube settings' Save, a device removed and one put into a room,
  and a room's copy to others, each held,
  the session ended by a sign-out or as expired, the operator signed in,
  then answered: nothing of it is drawn, said, sent or started.
- `test_mail_link.py`, the page of a link from a mail (AP Mail, Block 5):
  the token leaves the address, opening does nothing, the button does it once,
  an open link holds the reload for a new version back,
  and an unknown token is refused; the routes of a real link are stubbed.
- `test_stream.py`:
  the event stream opens with tickets only, never with the token,
  and after a refused stream (the test hands out a used ticket first,
  which the server answers with 401) the page opens it again with a new ticket;
  the events that make the page load again leave no failed load uncaught.
- `test_server_time_zone.py`, System settings → Maintenance, Time zone (AP Apartments
  v1.4, Block 4, D51-E): the server's zone as a field with the browser's zone names as
  its list, saved when left with its line naming the zone, the warning notice for a zone
  that names no place (UTC) and none for a named one, the server's alert raised by the
  change to UTC and settled by the change to a named zone, and an unknown name refused in
  the page's language.
- `test_name_field.py`, the name fields' translations
  (AP Apartments v1.4, Block 6, D20-A):
  the Maintenance row Languages for names (a checkbox per language, saved at once, kept in
  the fixed order and given to the page), the empty list (no globe, no read), and the
  shared name field of a room, a device, an apartment and a role: the globe "Translations:
  n of m", its rows by the keyboard, a save writing the name first and then each changed
  label, a label refused by the server (the name kept, the draft kept, the form failed),
  Reset and Cancel dropping the drafts, an emptied row refused, and Delete asking first,
  Escape closing the question with the focus back on Delete.
- `test_apartment_scope.py`, the page of a guest a stay bounds (AP Apartments v1.4,
  Block 9, part 9f): its apartments from `me.scope` with no read of the list of
  apartments, the landing in the one it has, the choice among several, the notice
  of no current stay with the next stay's start, My stays, the timer at
  `scope_until` (a `me` shortened by the test, the stay ended in the store, no clock
  moved) and a stream's end reading who is in; a holder of `apartments` unchanged.
- `test_apartments.py`, System settings → Apartments (AP Apartments v1.4, Block 4):
  the card is shown to a holder of `apartments` alone, after Integrations;
  an apartment added from the card's ⋯ (a key taken is said), renamed and
  re-keyed, and removed by ⋯ after a warning question under it; a room of the
  set's Cube put in by the room picker, whose groups are the Cubes by name,
  and taken out, and a room of a second Cube (its rooms and the put stubbed)
  sent by its uid; a lost room said on the card's head and body until it is taken
  out; the stays of a user, one of each state, read top down with ⋯ at the end
  of the first line and their items in order, every stay part greyed with its
  reason (the form's fields off, the times 15:00 and 11:00, the apartment's zone
  named, Add stay and the items showing the reason in a tip and asking nothing),
  and no request that changes anything sent while the guard stands; the
  stays' local times shown and sent as typed (`starts_local`, no zone
  arithmetic), the apartment form's optional zone field (own zone or the
  server's in the placeholder, saved as `time_zone`), and the warning under it
  where the answer carries `time_zone_mismatch` (AP Apartments v1.4, Block 4,
  D51-E).
- `test_api_reads.py`, the kit's count of the page's reads (`ApiReads`,
  `answered`), on a page of the test's own at a host that does not exist,
  whose PUTs are held:
  a read the page's document left open when `page.goto` (to another address
  or the same one, from the network, not `about:blank`) or a reload gave it
  a new document is forgotten,
  the new document's first read is open until it is answered,
  and a hash change or `history.pushState` keeps a read open,
  after a request for a 204, a 205, a download or a zip as well;
  the order of a document that ends before it commits is replayed with stand-ins.
  It runs in 1100-en alone (the mark `cases`).
- `test_discover.py`:
  **Search for new Cubes…** on System settings → Cubes shows "Searching…"
  until the server answers,
  then lists the Cube the fake Cube announces in discovery (KEQ0000000,
  not configured) with its DHCP flag,
  with its env lines under the header and its `cube_found` in the log;
  an injected `cube_found` event adds another one live;
  a refused search (a stubbed 503) shows the server's message.
  The fake Cube answers discovery on loopback (`-discovery`,
  `UI_TEST_DISCOVERY_PORT`, 23919),
  and the server asks it there (`-discover-target`)
  from a discovery socket on a free loopback port (`-discover-listen 127.0.0.1:0`),
  so no set needs UDP 23272, which another program may hold.
- `test_cube_seen.py`, Cube settings' and the log's choice of the Cube
  (AP HomePage, Block 8), two Cubes answered by the test: a save goes to the
  Cube shown, also one under way as another is chosen, what is typed stays
  with its Cube, and the log lists the Cubes by name.
- `test_cubes.py`, System settings → Cubes:
  a new name is saved and shown in the Cube's card,
  the settings file's name is offered as a differing line and "Take the file's
  value" brings it back;
  hiding the devices of the last room takes its tile away and showing them again
  brings it back; the found Cube KEQ0000000, its DHCP flag shown,
  is added and removed again (the test searches first where nothing was found yet),
  Remove, in the panel's menu ⋯, asks under it,
  and Cancel takes the question back, the focus on ⋯;
  a redraw of the open panel asks for nothing again,
  so the focus stays in the pairing form being typed in
  (the test holds a request for the pairing until it has typed);
  Hide and Show again keep the name and the proxy address typed in the form;
  Cube settings' choice of the Cube, with a second Cube listed, closed
  opens at ArrowDown, Alt+ArrowDown, Alt+ArrowUp and F4, the page not
  scrolling, the focus on the Cube shown.
- `test_proxy_switch.py`, the proxy's two switches (AP Apartments v1.4,
  Block 8), stubbed,
  since the suite's server runs `-proxy off` and every proxy is fixed there:
  a Cube's own, above its form, and the server's, on the Cubes card,
  each saved at once;
  turning it off asks (the question names the clients cut off),
  Cancel sends nothing, the keyboard answers it,
  the PUT body is the one field, turning it on asks nothing,
  and turning it back on while it asks takes the question back;
  Enter on the Cube's switch does not save a changed name;
  a refused save (403, 500) says so and the switch is back;
  disabled with the flag's name and what runs under `proxy_fixed_by`
  and `fixed_by`; the stopped state's texts,
  the Cube's panel following the server's switch;
  the server's switch following a change event;
  the Cube's switch hidden without `cubes`, the server's without `settings`.
- `test_menu_keys.py`, the menus' arrow keys (`menuArrows`) on a menu the test builds:
  they pass over an item hidden by visibility and one without a box,
  a list and a field in the menu keep their own,
  and a menu with no item on opens at ArrowDown, the focus on its summary,
  where the arrow keys then scroll nothing;
  the kit's watch of a key returns with Playwright's clock paused.
- `test_dots.py`, the menu **⋯** (AP Dropdowns, Block 5):
  an API key's row reads top down, ⋯ at the right of its first line
  and a line after it, at 390 px in all six languages;
  its ⋯ holds Change…, New secret and Revoke, a session's Revoke alone,
  in a user's panel and in My profile, and the settings file's key has none;
  a Cube backup's ⋯ holds Download, Restore…, Compare with the one before and Delete,
  turns while the comparison is read (the test holds the request),
  and Delete asks under it;
  Revoke's and Delete's questions have the focus on their action,
  and they and Change…'s form end where ⋯ does,
  or start 16 px from the window's left where it lacks the room;
  the arrow keys move between the items, of a room tile's ⋯ too,
  and Escape gives the focus back to ⋯;
  on a room tile's head, a key's row, a Cube backup's row
  and a server backup's head (made onto a local target the test adds)
  ⋯ is filled with `--card-head` and outlined by 1 px of `--line`;
  hovered, or open with the mouse away,
  it is filled with a mix of `--card-head` and `--fg`,
  in the light and the dark set
  (Playwright's colour scheme; AP Dropdowns v1.3, Block 7);
  and the ⋯ of Block 11: a linked account's row, in My profile
  (Link again, Remove; Link under the list for a provider with no account,
  ⓘ in the title's row) and in a user's panel (Change…, Remove, Change…'s form
  floating from ⋯ and giving the focus back), a row that goes while its menu
  is open, an account's or a device's, and the focus it leaves (next row's ⋯,
  else the title; the card's head where the group goes with its last
  account), Your devices'
  Remove (no question, ⋯ turning, the test holds the request) and Appearance's
  ⋯ (Customise… reading Close the editor, Import… opening the file choice of
  the input beside ⋯, the preview row last), which sits in the column's cell
  of the title row, centred above the switches,
  the cell with half the rows' tint, the title alone in the first cell
  and the Tab key reaching ⋯ from it;
  and, for a guest's page with no column,
  flush right in the row without a tint (AP Dropdowns v1.3, D27-B).
- `test_group_title.py`, section titles and one fold (Dropdowns v1.3, Block 8):
  each title of a section inside a card is an `h4.group-title` of one size,
  weight and colour, in My profile (Sessions and keys, Linked accounts),
  a user's panel, an integration's user, Notifications,
  My settings' Appearance (its title alone in the first cell, its ⋯ in the column's cell),
  and Server backups, the old classes gone;
  Sessions and keys has its ⓘ at the right end of the title's row,
  its text under the title, and the heading is named by its text alone;
  the title takes the focus by script and is no stop of the Tab key;
  the session's tag "this device" is on its row,
  and a key named by the address is marked and in view;
  Change password and Second factor (2FA) are the foldable,
  with the chevron and their ids, opened and closed by a click,
  and opened by the address, the state kept as the page reads again.
- `test_folds.py`, New API key and a role's Capabilities as folds
  (Dropdowns v1.3, Block 9): New API key is a closed foldable at the top of
  Sessions and keys, in My profile and a user's panel, none for an integration's
  user; the key just made, or a new secret, shows once above the fold and
  outside it, Create key closes the fold again with the focus on the box's Copy,
  and a refusal leaves it open with what was typed; the state is kept per user
  through a redraw; a role's Capabilities is a closed foldable counting what the
  role holds, the new role's form keeping its grid, opened by a changed switch,
  by a change made meanwhile, by the pill and by the unsaved dialog, and not
  closed by Reset.
- `test_head_dots.py`, the menu **⋯** in the head of a provider's, a role's
  and an integration's panel (Dropdowns v1.3, Block 10):
  ⋯ at the head's top right, at 390 px without a horizontal scroll,
  the head's own part in the column before it,
  and no Remove, Disable or Revoke left in the form or at the panel's end;
  a provider's ⋯ holds Remove;
  a role's Disable or Enable and Remove, the owner's none,
  a built-in role's Disable alone,
  a holder of `roles` without `roles.disable` seeing neither on a built-in role;
  an integration's Revoke, a request keeping Refuse beside Approve;
  an item opens a closed panel and asks under ⋯
  (Revoke reads the integration's users first);
  Cancel and Escape give the focus back to ⋯;
  Enter on the question presses its action once,
  a held-down Enter that opened it presses nothing;
  Disable asks, as a warning, only where the role has users, Enable never,
  and the question of who would need a second factor (stubbed) floats from ⋯;
  a panel that Yes removes,
  or that goes while its menu is open (the page shown again),
  leaves the focus on the next panel's ⋯,
  or on the card's ⋯, which holds Add a provider (Dropdowns v1.4, Block 18),
  or on the card's title, which is where an integration's goes,
  the card's ⋯ staying while the new provider's form is shown;
  a Disable question's Yes acts on the role it asked about,
  disabled elsewhere meanwhile it still sends disabled;
  a choice in the menu replaces the question that is shown;
  Save and Reset are off while a Disable from the menu is sent.
- `test_card_menu.py`, the menu **⋯** in a section card's head (Dropdowns v1.4,
  Block 18): Add a user…, Add a role…, Add a provider… and Look again are items of
  it, where the cards had buttons at their ends:
  ⋯ the head's right-most item, the ? left of it, at its top right at 390 px,
  named after the card, nothing outside the head or the page and the badges and
  Users' pill (an unsaved form left) not pushed out; Escape gives ⋯ the focus;
  each item for the capabilities its button had (`/me` stubbed), the three
  that open a form ending in …, none with none of them and then no ⋯;
  an item chosen from a folded card opens it, shows the form with the focus in its
  first field, chosen again with a later field typed in it moves the focus to the
  first and keeps what is typed, ⋯ and its item staying while the form is shown;
  Cancel and Create (a role made) give ⋯ the focus, and ArrowDown and Enter on ⋯
  open the same form; the last provider that Yes removes leaves the focus on the
  card's ⋯; Look again, with the LAN's answer held, turns ⋯, a second choice sends
  nothing, and its line stays in the card's body.
- `test_more_dots.py`, the menu **⋯** on more lists (Dropdowns v1.3, Block 13):
  a user's panel (Remove; Reset password…, Prepare 2FA… and Reset 2FA…
  for a page signed in with a session, in test_reset_password.py,
  test_users.py and test_second_factor.py), a server backup target's
  (Test, Remove), a key's (Remove), a room's device rows (Lock, Repair…,
  New batteries in test_new_batteries.py), a device without a room (Lock,
  Repair…, Put into a room…, Remove from the Cube) and a device of a room's
  settings (Remove from the Cube):
  ⋯ at the top right of the head or row, at 390 px without a horizontal scroll,
  the head's own part in the column before it, no button left where the items were;
  an item that asks does it under ⋯, Cancel and Escape give ⋯ the focus and send
  nothing, a held-down Enter that opened the question presses nothing; a panel or
  row that Yes removes, or that goes while its menu is open, leaves the focus on a
  neighbour's ⋯, or on the list's Add button or the section's way out, never on the
  page's body; Test sends one request, is off while the target's form holds
  changes and is described by the line that says save first; Lock sends one
  request, Repair… is marked while its box is open; a role without lock and repair
  has no ⋯ on a device row, one without structure none in a room's settings;
  Put into a room… takes Put and Remove out while its form is open.
- `test_cube_menu.py`, a Cube's actions in the menu ⋯ of its panel's head
  (Dropdowns v1.3, Block 12), on Cube settings and in System settings → Cubes alike:
  ⋯ right of the problems pill, which is the last item of the name's box,
  the head's right-most item at its top right,
  at 390 px without a horizontal scroll, holding Pair a device, Set the clocks,
  Refresh the Cube, Repair…, a separator, Reboot the Cube and Remove in that order,
  no row of buttons in the body, and a click in its box or on its separator
  folding nothing;
  a role that holds some of them (`/me` stubbed) sees those, the separator only
  between two groups that both show, and none sees no ⋯;
  Set the clocks, Reboot and Remove ask under ⋯ with the list's fold as it was,
  a click in the question folds nothing, Cancel and Escape give ⋯ the focus and
  send nothing, a held-down Enter that opened a question presses nothing and Enter
  presses its action once (the request held, never sent on), and Space on an
  answer, which sits in the panel's summary, presses it and folds nothing;
  Pair a device opens the panel and the form with the focus in the time, is off
  while the form or a run shows (the pairing's routes stubbed, nothing reaches the
  fake Cube), and Cancel, Stop and a run that ends by itself give ⋯ the focus,
  except where the user clicked on plain text of the page meanwhile, which then keeps it;
  Repair… opens its box in the body, is marked current meanwhile, Close and the
  item itself close it, the focus on ⋯, and a folded panel with the box open shows
  it again from the item; Refresh turns ⋯ and its item until its answer, which
  the test holds; a second Cube that Remove takes away, or that goes while its
  menu is open, leaves the focus on the next Cube's ⋯, and on Cube settings on the
  title row's Cube choice;
  a Cube with several problems (Dropdowns v1.4, Block 15):
  at 390 px with a long name the pile does not fit beside the name, serial
  and radio budget and is on a line of its own under them, right-aligned,
  its right edge left of ⋯'s left edge,
  ⋯ the right-most item at the head's top, no horizontal scroll,
  its list inside the window and not over ⋯;
  at 1100 px the pile stays on the name's line, at the box's right end.
- `test_settings.py`:
  My settings and System settings open, each alone, with their parts;
  with the Cube's panel open in System settings,
  English and then German chosen in My settings redraw its labels,
  cloned from a template, in that language, and the panel stays open;
  French chosen and German before French has come,
  French failing afterwards shows no error on the German page;
  My profile's Save is off until the display name differs,
  turns while it is sent (the test holds the PUT) and stores it;
  My profile lists the own keys, the suite's among them,
  and Create key and Revoke work there;
  a viewer (`/me` stubbed) has no ⚙, and System settings open as it signs in
  gives way to Rooms;
  the kit's `hold` lets be a request that the page's last route,
  removed meanwhile, has let through already (its handler met on purpose);
  no file of the suite removes a route by the function it handed to `safe_route`,
  whose removal would remove nothing (a check of the files, in one case).
- `test_backup.py`, Cube settings → Backup and restore and Maintenance → Cube backups
  against the fake Cube's store:
  the Cube's backup downloads as YAML,
  one taken by hand shows in the list as "by hand" and downloads,
  its plan says the Cube holds it already,
  it compares with the one before when there is one, and it is deleted again;
  a role with `backup` alone (`/me` stubbed) has Maintenance with Cube backups
  and no System settings.
- `test_users.py`, System settings → Users and Roles as the owner:
  **Reset 2FA…** of a user who has one asks first and takes it away,
  badge and button with it;
  the owner and the operator the runner creates (`massimo user add operator`,
  password `op-password`) are listed with the operator's tokens,
  and the six default roles with the operator's ten capabilities,
  `notifications` among them;
  in the operator's open panel, Create key shows the new key,
  loads the tokens once and lists each once, and sends one POST per click,
  and the test revokes its keys again;
  a guest made with an end date that has seconds is saved without the end date
  when its display name alone changes, and Save without a change sends nothing;
  a user's Remove asks in the panel, Keep gives the focus back to Remove,
  and a double click on Yes sends one DELETE and says it worked;
  a Revoke the server never answers turns until the page's limit, under
  Playwright's clock, and then says that no answer came;
  every row of the sessions and keys shows its id, inside its list at
  390 px in six languages, and so do My profile's.
- `test_failed_sign_ins.py`, the notice of the failed sign-ins on one's own name
  (AP FailedSignIns v1.0, Block 2), each test on a user of its own:
  after a sign-in it lists each attempt with its time and address,
  over the rooms, and goes at a sign-out;
  of seven the newest five are listed and two counted,
  **That was me** settles one,
  the next older one appearing and the focus in its place,
  and one settled elsewhere meanwhile is refused, said, and goes too;
  **Hide** hides those shown, kept as the preference `signins.hidden`
  for a viewer and in the browser for a guest:
  loaded anew no notice shows, not even for a moment,
  and a newer attempt shows alone;
  a **Hide** the server does not take is said on the message line;
  a user without attempts has no notice;
  **Change password** opens My profile with the focus in the current password.
- `test_login.py`, in a fresh browser context without the stored token:
  the sign-in dialog opens in the middle of the window, its title centred,
  refuses a wrong password, signs in as the operator,
  who sees the tiles and Maintenance's Cube backups but no System settings,
  and is named in the 👤 menu,
  whose Sign out brings the dialog back and forgets the token;
  a sign-in at the page's start, and again after Sign out, starts the page once:
  one stream ticket and one read of `/me` each;
  the row "Password | API key" with the card's ☰ at its end is on one line,
  each button's text on one line,
  its group named "Sign in with" for a screen reader alone;
  a browser has no Cancel;
  a sign-in on a running page that replaces the session held signs that session
  out at the server with its own token,
  and a key replaced is not (`test_a_replaced_session_ends`);
  a tab whose session another tab's sign-in replaced leaves that tab's stored
  token alone at its 401;
  an answer of the password's way or of the API key's that comes once another
  way has signed in or set its token, once the card was closed and opened anew,
  or once the page signed out behind the card, makes no token,
  says nothing and takes no focus,
  a late password's session signed out at the server,
  and Sign in is ready in a card opened anew (AP AccessEnds, Block 1);
  My profile opened at `#profile?key=<id>` (`test_profile_marks_a_key`) marks
  that key and scrolls a row below the first screen into view,
  marks nothing for an id that is not one of the user's keys,
  and nothing once the address or the page shown changes.
- `test_password_ask.py`, the password asked again (AP KeyLife v1.3, Block 9):
  with the suite's key a key's change is asked in the password dialog,
  a wrong password said there,
  the right one sending the change once more with its proof,
  and the next change asked again; with the password sign-in off,
  the owner's password of the old kind is said to be changed in My profile first;
  a page marked `fresh_session` changes unasked;
  in the app a page leaving the screen sends `DELETE api/v1/me/password-mark`;
  a user with keys alone is told who can give it a password;
  the bodies of the password, the provider and none lead with one line,
  "This change requires your authorization." (`passwordAsk.lead`), a `p` of its
  own above the one text and outside it, and the first password's, the code's
  and the second step's draw none, the texts that came with it in the six
  languages (AP Dropdowns v1.4, Block 16);
  the dialog is modal without the browser's top layer (AP Dropdowns, Block 20):
  opened with `show()`, not `:modal`, `aria-modal`, a backdrop element as large
  as the window that a click leaves alone, the page's content (`#page-root`)
  inert and the body never, Tab staying out of the page, a body node with
  an extension's z-index shown over it and clicked, Escape closing it
  wherever the focus is, not while held, the focus given back; over a modal
  dialog of the top layer it is one too, one opened over it after keeps its
  Escape, and the sign-in card it opens over is inert;
  the browser's close request, the Back of a phone's browser, closes it and
  leaves a held one, an Escape from a body node leaves it, and a click on its
  backdrop closes no box that floats under it.
- `test_error_lines.py`, the errors that dialogs and forms drew by hand
  (AP UiCleanup, Block 6):
  the password dialog's line stands empty in the accessibility tree,
  with its alert role and no room, until an error is said in it;
  a wrong password is said in the error colour, in light and in dark,
  with a × that moves neither its buttons
  nor the focus from the field, axe finds nothing in either,
  the × closes it and gives the focus back to the field the wrong password
  emptied, and the same words said again are a line again;
  the first password's refusal before it asks is the same.
  The other errors of dialogs and forms are checked with `assert_error_x`
  and, for their colour, `assert_error_colour`
  where their tests make them (`test_second_factor.py`,
  `test_server_restore.py`, `test_new_box.py`, `test_keep_open.py`,
  `test_repair.py`, `test_update.py`, `test_admin_updates.py`,
  `test_connect.py`).
- `test_second_factor.py`, the second factor (AP SecondFactor v1.4),
  its codes computed by the test from the user's secret:
  after the password the sign-in card asks for the code in the form's place,
  a wrong one said with the tries left, the right one signing in;
  **Back**, a recovery code, the third wrong code and a step too old,
  the clocks' notice, a code answered after the card moved on,
  whose session is ended; the code asked in the password's dialog and,
  for My profile's Change password, in a dialog of its own;
  with the password sign-in off, Change password of an old-kind password
  sending the code beside the current one;
  the card's measures with the step in six languages;
  My profile turns the factor on, a wrong first code refused,
  the other sessions and keys ended and the ten recovery codes shown once
  and copied; new recovery codes; **Turn off**;
  the Second factor header's badge (AP UiCleanup, Block 12):
  none without a factor and where none is needed,
  "required" where one is needed, "active" where it is on,
  following turning it on and off without a reload and the six languages;
  a code the password's dialog took said to be used;
  a secret that took too long starting again.
- `test_password_eye.py`, the password fields' eye (AP MobileApp, D84-A):
  the sign-in's password and My profile's current one have it,
  and a new password typed twice, the first owner's, My profile's, Add a
  user's and a user's Reset password…'s,
  has one for both, on its first field (Block 20),
  which turns the field, or the two, to text and back with the value,
  the caret and the focus kept, by a click and by the keyboard,
  labelled Show password and Hide password and pressed while it shows;
  an API key's field has none; the password hidden again at the submit,
  at the card's next opening and when My profile's fold or a user's Reset
  password… box opens again,
  the field drawn, in a browser and in the app;
  System settings → Users' switch writes `auth.password_reveal` (stubbed)
  and the page's fields follow at once,
  a password shown before hidden and staying so when the eye comes back;
  no eye while `/healthz` is held, and none once it says off,
  the browser's own hidden on every field;
  the box is the field's frame, with its border, its ring and its red,
  and the dice and the eye are in the flow beside the input, so that a
  password manager's icon at the input's right edge, which a probe stands in
  for, sits clear of them (AP Dropdowns v1.4, Block 16).
- `test_reset_password.py`, **Reset password…** in a user's ⋯ and Add a user's
  pair (Dropdowns v1.4, Block 17): the item is offered for another user on a
  page signed in with a session, never for oneself, an integration's user or on
  a page signed in with a key; the box floats from ⋯ inside the window at
  390 px, with the focus in the password, Escape keeps what is typed and Cancel
  takes it away, both giving the focus back to ⋯; **Password** with the pair's
  Save off until it is acceptable, one eye for both, the line of two that
  differ, one PUT; the password asked once and not again within five minutes;
  **One-time code** says what happens (the password stops working only for a
  user who has one), sends at once, shows the code once, ends the password and
  the session; **Key only – removes the password** is offered to a holder of
  `users`, never to a manager, for a user with a password (Dropdowns v1.6,
  Block 17, D56-D), asks first in a warning that names what goes, the password,
  the second factor, a pending code, and that the sessions end and the keys
  stay (Dropdowns v1.7, Block 21, D63-B), Cancel and Escape sending nothing,
  then sends an empty password, ends the sessions, keeps the keys
  and takes the second factor and a pending one-time code with the password;
  its hint adds that a sign-in through a provider stays where the user has one,
  and the focus is in the choice where the box opens again with it chosen;
  Add a user starts at One-time code, takes the pair, refuses
  two that differ and both empty, has Key only, which asks nothing, and the new
  user's form has no password, its Save and Reset working; a press of the dice
  in the box and in My profile shows the pair as the eye does, a key keeping it
  shown and the eye hiding both and emptying the repetition (D62-A).
- `test_sign_in_resend.py`,
  a request that meets an expired session (AP SignInResend),
  its 401 answered by a route: a write is never sent again after the sign-in,
  whoever signs in, it fails at once and says so where its result shows,
  also once the page is back, a setpoint, a backup's file,
  a Cube's and a role's Save,
  a settings change on the page's message line and a deletion among them;
  a settings change so refused goes back to the value that held and is not sent
  after the sign-in,
  whether or not the server holds the user's settings then (AP SteadyTests v1.1,
  D14-A); a read is sent again, and the stream's ticket waits for the sign-in;
  a stepped setpoint is dropped as the sign-in opens;
  another user sees and sends nothing of the first one's;
  and a read sent while the card is open,
  its 401 held back until the sign-in has answered and the card has closed,
  opens no second card and is sent again with the new session,
  the only one the sign-in left at the server (AP MobileApp, F36),
  and a write so held, by `api()` and by `apiRaw`, fails as not sent,
  no card opening.
- `test_maintenance.py`, the maintenance mode (AP IncidentTools, Block 3):
  switched on by `massimo maintenance on` (`helpers.maintenance`),
  the card takes the sign-in's place and the session is kept,
  a wrong key is refused, the key enters under the banner,
  Switch off brings the kept session's page back,
  a signed-out page gets its sign-in card back by itself,
  and the connect page lists the server as in maintenance.
  In the key's session the settings a browser holds for its guest or user
  stay as they were, and a change there is neither kept nor sent.
- `test_first_owner.py`, the first owner in the sign-in card (AP FirstOwner),
  `/api/v1/me` stubbed as an open server:
  the card opens at the page's start with the first owner's form,
  no way to sign in, no provider, ☰ there, the name in focus,
  nothing of the page read behind it;
  Skip for now shows the open page with its banner, and a reload asks again;
  no card where the server is kept open, has no store, or has users;
  Create the owner turns until the card has closed,
  Skip for now and Cancel off meanwhile, a second submit creates nothing,
  one read of `/me` from the click to the page, a toast says it,
  with the login not kept in the app;
  a card closed while it turns starts the page once,
  and the late end leaves a later sign-in open; the passwords' mismatch first,
  said once, under Again (AP MobileApp, D118-A),
  the name checked 2 s after the last keystroke under the paused clock;
  a 401 or a 409 turns the card to the sign-in, nothing carried over,
  no write said not sent after the sign-in;
  a page left open learns of an owner made elsewhere from its stream's ticket refused,
  with the card shown and after Skip, the password's way chosen;
  the card no wider than the window, each button's text on one line,
  in a browser and in the app, at 390 px in six languages,
  before a press of the dice and after one,
  centred where it fits the room the window leaves it (868 of 900 px) and,
  where it is taller, at its top with the page scrolling to its end,
  the card showing all it holds,
  each control inside it and in view at some scroll (the sign-in card's tests
  keep it centred and within its room);
  on a phone of 640 px it starts at the top and scrolls;
  over plain HTTP in the app no sign-in's notice;
  on a touch screen no field in focus.
- `test_keep_open.py`, keeping a server without users open (AP FirstOwner,
  Block 3), `/api/v1/me` and the setting's write stubbed:
  Keep it open… shows the confirmation in the form's place, the card not moved,
  the owner's warning first, this page's address, the field in focus;
  Confirm off for every other address and on for this page's, typed or pasted,
  also reached as localhost; Enter with another address sends nothing;
  Back keeps what was typed;
  Confirm sends the setting once and the page starts once,
  a reload asks no more; a 401 or a 409 turns the card to the sign-in,
  a 403 or a network failure is said;
  on a touch screen the warning takes the focus;
  no Keep it open… where the server is kept open;
  the switch in System settings → Users turns it off once and stays off for that showing,
  and a refusal leaves it on; turned off, the card offers Keep it open… again,
  and kept open from it the switch is back;
  after a turn the card's ways out are on; the measures in six languages,
  before a press of the dice in the form and after one, as the form's,
  and the address copied in a browser and in the app without the clipboard's API.
- `test_ways.py`, the ways to the first owner on a running page (AP FirstOwner,
  Block 4), `/api/v1/me` stubbed: the banner's Create the owner…,
  ☰'s and Users' each open the card, the page behind it still (no poll,
  no stream) and Back to the page starts both again,
  the focus back on what opened it, nothing skipped; Hide hides the warning,
  kept after a reload, forgotten once the server has users,
  for that page alone where the storage refuses; no buttons without a store;
  ☰'s entries on an open server and with users;
  a hidden warning and ☰ to Create, the same page shown again;
  Users' section on an open server, and the owner listed after Create there;
  a setpoint under way lands; a refusal during Create does not turn the card,
  a read waits and a write is said not sent;
  the turn on a running page drops a stepped setpoint and another user's sign-in
  forgets the open page; no stream behind the card;
  a refusal during a Create that fails turns the card then;
  a half-typed form stays through the card; a refused read forgets the hiding;
  a storage that throws at the read;
  the warning's buttons at 390 px in six languages.
- `test_preferences.py`, the settings that follow the user:
  the poll and the scheme set in one browser reach the server and a fresh
  browser with the same token,
  the mode kept "only on this device" stays in its browser and the user's
  applies again when the switch is off; the guest the runner creates (`guest1`,
  password `visit-pass`) has no switches,
  and its poll stays in the browser, none sent;
  the operator's poll and scheme, changed just before Sign out,
  reach the operator's account and leave the browser,
  and the owner signing in next with its key gets neither;
  a scheme deleted in one browser stays deleted when another that had it loads.
  Where the page came to know nobody (a failed read of who is in, a reload,
  another tab, a Log out), the owner or the guest signing in next gets none
  of the operator's theme, poll or colour scheme, on the page before the
  settings are read, in the browser or on the server;
  the operator's own return keeps them.
  Two tabs of two users keep to their own on the page, in the browser and
  on the server; a change held by the sign-in card goes with its own value,
  also over a reload, and nothing another tab wrote with it;
  a language and a mode chosen on the card after a Sign out stay;
  what another tab of the same user stored, a setting or a scheme, is
  neither sent nor deleted with a change the card holds.
  After a failed read, a change takes its baseline from the user's own
  values, not another tab's user's; a change a read left to a second card
  goes once that card is dismissed with a session held.
  Since the four cases share the server,
  the page fixture removes the token's user's preferences before every page,
  marks every warning of the log seen,
  and leaves those out of its page's reads of the alerts (`docs/ui-testing.md`,
  section 1).
- `test_log.py`:
  the log opens, and a state event with changes shows what changed;
  `state` chosen as the kind shows only state events,
  the seven devices' at least, a device chosen shows only its events,
  all again shows the lines of before,
  and Older is offered as the page's size says,
  nothing older after a page shorter than 200 (with all events);
  with the server's answers stubbed, Older, under the lines,
  puts a page at the bottom, the view staying where it was,
  until a short page ends the paging,
  and where the server answers 409 to the newest line's id,
  it loads the log again, no line twice and none of the log before,
  also not after another choice took its place;
  under All Cubes a poll asks after the newest line's id,
  a 409 to it loads the log again once, each line once and none missing,
  a burst of 250 comes in one poll, the newest 20 shown,
  a backlog of more than ten pages loads the log again,
  on a server that ignores `after=` the poll ends,
  and adds no line from before the range,
  and a second poll asks nothing while one is on its way;
  with the page's `api()` holding the log's requests until the test answers them,
  an Older answer after Clear is dropped,
  a Cube switch takes the device chosen back to all,
  2200 lines stay when a live event comes,
  past 2000 lines without Older the oldest go from the lines and the view alike,
  and the error line shows with a kind chosen;
  a live event that comes while a page is held follows the page, once,
  also when the page holds it already; Clear is off with nothing chosen,
  and after a kind and a text sets them back and asks for every kind and device;
  the lines read newest first, a live event comes in on top,
  and a view scrolled down keeps its place;
  the last 20 events are the range at first, asked for without a time,
  without Older, and keep the newest 20 as live events come;
  the last hour asks since an hour ago and pages back within it,
  a line out of the hour goes at the minute's check,
  and with all events a line of another day shows its date; the range,
  the kind and the device chosen are in the address, in place of its entry,
  and a reload asks for them again, Clear takes the kind and the device out,
  and back from another page and the log's button keep the range;
  a link with them in another order opens the log with them,
  the address in its own order,
  and an address typed in its place shows its choices;
  unknown values and a device the Cube does not have leave a plain `#log`,
  and the log is asked for every device.
- `test_log_updates.py`, the log as a part (AP UiParts, Block 11),
  its reads of the Cube answered by the test (`StubLog`):
  a command's detail open with the focus on its button,
  a selection of text in a line,
  and the focus on a problem's Mark seen while another line's level changes stay
  the elements they were, the detail open, through a new line,
  every line drawn again, the rooms read again,
  the log loaded again and its problems read again;
  the search typed and a kind chosen stay through a new line, a load,
  another page and back (a forward guard);
  a choice's options stay the elements they were, with the focus,
  through the rooms and the Cubes read again;
  with a page of 200 lines a new line adds one element and removes none,
  every line drawn again and a load of the same events add and remove none;
  a line that came live keeps its element, with the focus,
  when a load brings it;
  the log shown while nobody is known, the page's read of who is in failed,
  reads no users, and reads them once when who is in is read.
- `test_pairing.py`, pairing and removal:
  in System settings → Cubes, Pair a device with 5 seconds,
  the fake Cube's device joins with its serial,
  is named and put into the first room with the copy on,
  the row says so and the end of pairing is said;
  the server's log has the pairing and the copy;
  in the room's Devices tab, Remove from the Cube asks and removes it,
  and the room is as before.
  A device paired through the API while the page was not looking is listed under
  Devices without a room, where Remove asks and Keep takes it back,
  and Put into a room… with the copy off puts it into a room,
  the log without a copy;
  another is removed from there.
  With the role of a manager (`/me` stubbed: `pair` without `cubes`),
  the Cube's menu ⋯ holds Pair a device alone,
  and with `no-pair` too System settings → Cubes is gone.
  Each test stops pairing and removes the device at its start and end.
- `test_appearance.py`, My settings → Appearance:
  a scheme changes the computed `--bg`, the dark mode sets `data-theme`,
  the editor applies a colour live, grades the contrast
  and keeps a saved scheme in the browser;
  its hex fields take `ff0000` without the `#`, widen `#ABC` to `#aabbcc`
  and refuse `nope` with the colour kept,
  its badge column comes first so the colour inputs line up;
  Export downloads the scheme document,
  Import reads it back with a missing token filled from the default
  and an unknown one dropped,
  and a file that is not a scheme shows a message.
- `test_update.py`, ☰ → Maintenance → Software update:
  both buttons are greyed while the update helper installs (a stubbed
  `GET /api/v1/update`) and come back when it is done;
  Update asks in the page with the version,
  and Cancel takes the question back without a request.
- `test_connect.py`, the apps' connect page (`ui/connect.html`, docs/app.md),
  with `fake_bridge.js` as the app's bridge,
  put into the page by `add_init_script` and answering from a configuration the
  test gives it, which it may change while the page runs:
  each server shows what its probe found (on the LAN, remote, not reachable),
  a tap opens it at the address found with `open(id, url)` alone,
  one opening at a time, and one that does not answer says so;
  a server's row draws its icon as decorative, `aria-hidden` with no role,
  name or tooltip and yet drawn, so that its button's name begins with the
  server's name (Dropdowns v1.5, Block 19, D60-A);
  a server with a kept login has the sign-in icon, labelled,
  which opens it with `{signIn: true}`,
  and a key refused at a tap is said and gone;
  an address typed is probed by HTTPS first and added;
  over plain HTTP only where `http://` was typed, after a question,
  and never from the found list, whose plain rows have the badge "http",
  as a server reached over plain HTTP has in the list,
  Info saying there that it is not private;
  a plain address that redirects to `https://` on the same host is saved
  as that, typed `http://` or not,
  and one to another host is said as a redirect;
  a found row is the name, the badge and the address at the left
  and Add at the right, the address one line where it fits;
  a private one as the LAN address;
  what is not an address says so and plain HTTP outside the home network is warned of;
  a new self-signed one with no box CA opens the comparison,
  which only the server's link or fingerprint answers, a part or another's
  refused and nothing the server showed in the page,
  a new one that a box CA signed opens the sign-in sheet,
  where the fake bridge carries the two messages of OPAQUE to the test's
  own server, so that the password opens a real answer
  (each refusal's words, no other way once the answer opened,
  the drop of an unfinished start, the sheet held while the check runs,
  the second factor, the switch, and a link's other way),
  and a changed certificate shows the old and the new fingerprint before the server opens;
  the list's ☰, closed, opens at ArrowDown and Alt+ArrowDown,
  the focus on Add server…;
  a server's settings open from ⚙ and a long press, save the biometric switch,
  and Remove server, on a line of its own under Cancel and Save after a rule,
  with what it does, asks in place;
  discovery offers a server not in the list and moves a saved one's LAN address;
  the card of the server on the phone starts and stops it; Turn off,
  Forget all and Remove say what they revoked,
  their toasts naming the keys that stay valid, left or on the phone alone;
  Remove turns a kept login off first;
  a key left shows in its server's settings with Show in My profile,
  off while the server does not answer,
  which opens `<address>#profile?key=<id>`, Remove warns of it,
  and a session found there takes its line away; a session left,
  as the bridge's version 5 keeps one, shows in its server's settings,
  Sign out without an answer leaves one,
  Remove signs out first and warns of one left and names it;
  a slow Save or Remove closes only its own server's settings:
  another server's, opened while the Save runs or open before the Remove,
  stay open;
  the found list holds one row to an address and one to a server,
  and its Add adds what the row shows;
  a server's sign-out runs once at a time and Sign out of all excludes it,
  the Sign out drawn meanwhile busy;
  while a row's ⋯ runs an action every item that would start another is off,
  its own choice closing the ⋯ and its call made once,
  and a question asked from the ⋯ goes as the ⋯ is opened;
  a Save, Sign out or Forget login that fails once its panel has closed
  is said in a toast naming the server,
  as is a Save or Sign out that fails while another page than the list is shown,
  and a failed Remove, which has no line;
  a fingerprint sheet whose part throws or whose dialog does not open
  ends its ask with nothing trusted, the sheet that waited opening;
  closed or replaced settings keep no record of a line's failure;
  Sign out of all and Forget all that work take a failure line back
  as the action itself does;
  a browser without the bridge sees the line saying the page is the app's;
  and the server's page in the app takes its token from the bridge,
  keeps none in the browser, and hands a sign-in and a sign-out to the bridge;
  its sign-in card has Cancel left of each Sign in and of Create the owner,
  and "Select server" last in its ☰, each calling `connect()`;
  with a login kept,
  the row with the fingerprint is on one line at 390 px in all six languages,
  the card centred,
  and the fingerprint's spinner turns inside its button in the icon's place;
  the card names its server above its title, in the app alone,
  with the name once where it is the address
  and an ⓘ on the address's line for the instance id and the fingerprint,
  each copied with a tap and by its icon,
  fitting the card at 390 px in all six languages (and in `test_keep_open.py` on
  the first owner's steps);
  ☰ in the app has App settings and This server's settings before Select server,
  none with "…", between two rules, each calling the bridge,
  fitting ☰ in all six languages,
  and the connect page opens a server's settings from `#settings=<id>`;
  Sign out on a server's page shows the app's list (Block 20);
  My profile in the app tags the key the phone keeps "this device's key",
  by `login.status()`'s `key_id`,
  and reads its keys once the sign-in's revoke is done,
  a key it revoked not marked but named in a toast;
  a server's settings name the kept login's key by its id;
  a Save or Sign out that fails on a settings tab
  that is not shown goes to the toast naming the server,
  the hidden line staying empty,
  and a failed Store login, held in the bridge,
  is said where its panel has closed, the closed line empty,
  its refusal in plain words after the server's name (D48-A);
  a failure line of Sign out, Forget login and Store login goes
  once the same action works, the ⋯'s runs among them,
  another action's message on the line left alone,
  and another server's line too (D49-A);
  a failed Store login's line goes as well once a Sign out of its server
  works, from the panel or the ⋯, or Sign out of all, Login not shown,
  and stays where another server's Sign out does,
  or where the Sign out fails, its failure in the toast (D51-A);
  behind the password dialog the page's content, the toast in it, is inert
  (AP Dropdowns, Block 20);
  the lines of the page's own code are result lines (AP UiCleanup, Block 5):
  a refused save of App settings has a × and stays until it is closed,
  a save that works and leaving App settings take it back,
  the line under the address that is not one has neither × nor end,
  a server's refused Store login has its ×,
  the search's state and the status of the server on the phone are neutral
  lines of a state (neither green nor red, no × and no end, taken back where
  there is nothing to say), and a server's settings let go of their line as
  they close or give way to another's. axe-core
  (`axe-playwright-python`) finds no violation on the connect page in each state
  the tests open.
- `test_connect_logic.py`, the connect page's logic (`ui/src/connect/`),
  its functions that touch neither the page nor the bridge,
  called by name in the page on `fake_bridge.js`,
  in tables of rows, each its arguments, the `conn` fields it reads
  and the answer expected, so that a failure names the row:
  AP ServerTrust's rules first (`plainOutside`, `plainHTTP`, `hasCA`,
  `probeState`, `rowMenuState`, `caNotGoneOn`, `firstPage`),
  then the addresses, the servers (`savedAt` among them),
  a server's settings and the words.
  The answers are today's, quirks included (AP AppPages v2.1, Block 23;
  those of the functions the maintenance lines changed, theirs, v2.2, Block 34);
  they hold the logic through its move into typed modules.
- `test_notifications.py`, 👤 → Notifications:
  the rules show their defaults, a delay and a switch changed reach the
  owner's preference `notify`, a delay out of bounds is refused, and the page
  reads them back;
  this browser turned on and off against a fake `pushManager`,
  put into the page by `add_init_script` and a reload,
  since a headless browser has no push service:
  the worker registered beside the page and told the language,
  the subscription posted with its name and marked in the list,
  and removed at the server and in the browser;
  another device removed by its Remove;
  the toast of a notification from the stream and from the service worker,
  shown once;
  a guest's page, which says why it has none,
  naming the capability `notifications`,
  as does a role with `preferences` and without it (`/me` stubbed);
  a role with `notifications` and without `preferences` has every rule but the
  server backup's, its change sent to `…/me/preferences/notify`,
  and the settings kept in the browser;
  the server backup's rule offered only with `backup.retry`;
  and a browser without push;
  and the page's own `sw.js` taking a push that Chromium's DevTools deliver:
  the page's toast while the page is in front, and, made to see no window,
  the system's notification in the language the page told it.
  The subscriptions go to the loopback's discard port, so that a notification
  the server decides meanwhile reaches no network,
  and each test removes what it made.
  axe-core finds no violation on the page in each of its states.
- `test_parts_guard.py`, the guard of the page's parts (AP UiParts, Block 3;
  `docs/ui-testing.md`, section 2):
  for every region of the page in its table (`REGIONS`: its containers,
  and its views, which open its menus, panels and forms),
  around each data source (`SOURCES`: `poll(false)`, `loadCubes()`,
  `loadRooms()`, `refresh()`,
  a state event per device on the page's `EventSource`,
  `MassimoParts.log.loadAlerts()`, `MassimoParts.minute()`,
  `MassimoParts.log.poll()`, `applyStoredSettings()`, `loadMe()`),
  with the data as it was: every element a user can hold is the same element,
  every open `details` open, every text, number,
  date or time field holds what was typed into it, the focus where it was,
  and the first three again once the focus has left;
  every region of the page is checked,
  the list of those not moved gone with AP UiParts' Block 15;
  every request but a GET is refused and fails the test,
  so nothing reaches the fake Cube or the store.
  It runs in two of the four cases, 1100 px in English and 390 px in German,
  each width and each language once,
  and is deselected in the other two (`GUARD_CASES`, the mark `cases`).
- Every button on every page the tests open has an accessible name (its text,
  `aria-label`, `aria-labelledby` or `title`),
  and the pages have no horizontal scroll where the tests look for one.

Nothing is sent to the fake Cube but by `test_pairing.py`,
whose pairing, links, copy and removal it answers and forgets again;
the Cube changes of the other tests go to the server's store only.
The state events are applied in the page (`updateDevice`, or dispatched on the
page's `EventSource`), since the fake Cube does not change its states.
The tests reach the page's `state` through `page.evaluate`:
it is a top-level `const` of `app.js`, in the page's global scope,
and nothing is put on `window` for them.

## Screenshots

`make ui-screenshots` runs `run.sh screenshots`:
the same start-up, then `screenshots.py` in place of the suite.
It takes a fixed set of PNGs into `docs/screenshots/`,
named `<page>-<width>-<theme>-<lang>.png` and listed in one place,
`SETS` in the script: the Rooms page, a tile's device list,
the configuration's tabs Temperatures, Devices, Week programme and Copy,
the House panel, the log, the 👤 menu, Cube settings' choice open, My profile,
My settings, Notifications, the Appearance editor, Cube settings,
System settings, Maintenance,
System info with the store and the settings in effect (fixed answers,
as is its machine: the run's temporary directory, ports and host differ),
System settings → Cubes and ☰ open,
at 1100 px in light and dark (`data-theme`), in English; the Rooms page, ☰ open,
Cube settings' choice open, My settings, Cube settings, System settings,
Maintenance and System info also at 390 px,
and the Rooms page in German as well.
A shot is framed by its subject, set beside each page in `PAGES`:
the viewport (1100 × 800,
at phone width 390 × 844) where the page is the subject (the Rooms page,
the log, every phone shot), and the one element where one element is (a tile,
the House panel, a settings page or one of its sections,
the header with the found Cube), whole however tall, with 12 CSS px around it,
so that the sizes differ from shot to shot.
The PNGs it took before are removed first.

The set is retaken at every change of the UI, as the suite is run,
and committed with it.
It comes out the same on every run, byte for byte on one machine:
the page's clock is fixed and the server's times,
its answers' Date header among them,
are replaced by fixed ones on the way to the page,
the time zone is Europe/Zurich, the event stream is a stub that sends nothing,
the first room's thermostat is made 30 hours old and stale,
the log's rows stand in the order of the server's own times
with the automatic backup left out,
the page's own address is shown as `http://massimo.home.arpa:8099`,
the version (in the log's line of the server's start too), the Software section,
the fake Cube's address,
System info's machine and a found Cube are fixed answers,
and Chromium rasters every tile whole (`--disable-partial-raster`):
by default it rasters again only the part of a tile that changed,
and an anti-aliased edge rastered in part comes out a level of 255 off the same
edge rastered whole,
so a few shots of every run changed on the header's rounded buttons.
Another machine's fonts give other pixels.
Nothing is compared: a shot that cannot be taken fails the run,
a changed picture does not.
`tools/doccheck/links.py`, in CI's Guidelines job, holds every picture
a document names to a committed file,
and the committed PNGs to the names in `SETS`.

`slideshow.sh` makes `docs/screenshots/slideshow.gif` from the main set (1100 px, light,
English) in its order, which it takes from `screenshots.py --list`:
every frame shrunk, never enlarged, to fit, centred,
whole and opaque on an 880 × 640 canvas, 3 seconds each, looping.
It needs ImageMagick;
`slideshow.sh --help` says the rest.
It lives here, next to what takes the pictures,
because the repository keeps its developer tools under `tools/`.

CI runs the suite (with `UI_TEST_REQUIRED=1`) in three jobs per case,
each with a third of its tests (`UI_TEST_SHARD`, above),
"UI test (1100-en, 1/3)" to "UI test (390-de, 3/3)",
and takes the set in a job of its own beside them, "UI test (screenshots)",
on every push to `main` and every pull request that changes the UI's paths,
in Microsoft's Playwright image,
and uploads the PNGs as the artifact `ui-screenshots` (`GUIDELINES/project/CI.md`);
when a shard's step fails it also uploads `tools/ui-test/results/`,
the failed tests' screenshots, the retry's screenshots, videos and traces,
and the servers' logs,
as the artifact `ui-test-results-<case>-<shard>`.
It does not make the slideshow, which needs ImageMagick:
`slideshow.sh` is run where the set is taken, and the GIF committed with it.

## Setup

`run.sh` uses `tools/ui-test/.venv/bin/python` when it exists, else `python3`;
`UI_TEST_PYTHON` picks another interpreter.

On a usual Linux or macOS:

```sh
python3 -m venv tools/ui-test/.venv
tools/ui-test/.venv/bin/pip install -r tools/ui-test/requirements.txt
tools/ui-test/.venv/bin/python -m playwright install chromium
```

On the Mint box (and other Debian/Ubuntu systems without `python3-venv`),
`python3 -m venv` fails because `ensurepip` is missing.
Without root, make the environment without pip and bootstrap pip into it:

```sh
python3 -m venv --without-pip tools/ui-test/.venv
curl -sSfo /tmp/get-pip.py https://bootstrap.pypa.io/get-pip.py
tools/ui-test/.venv/bin/python /tmp/get-pip.py
tools/ui-test/.venv/bin/pip install -r tools/ui-test/requirements.txt
tools/ui-test/.venv/bin/python -m playwright install chromium
```

With root, `sudo apt install python3-venv` makes the usual way work.
If Chromium reports missing system libraries,
`sudo tools/ui-test/.venv/bin/python -m playwright install-deps chromium` installs them.
Node is not needed.

## Notes for writing more tests

- The page's Content Security Policy forbids `eval`,
  so `page.wait_for_function` with a string fails.
  Wait with locators, or poll `page.evaluate` from Python.
- Several tiles have the same buttons,
  so scope locators to one tile (`page.locator(".room").first`) and,
  inside a configuration, to `.config-body`.
- A test's page has no routes but the ones the test sets,
  and a page without routes stops intercepting:
  a request held in a route handler is released (`route.continue_()`)
  before its route is removed, or Playwright lets it through itself.
  A route that held writes is removed with `unhold(page, pattern, held)`,
  which aborts those not answered,
  so that a failing test stores nothing.
- A test starts on a fresh page, so it opens what it needs (the settings,
  a panel) and does not rely on an earlier test;
  what it changes on the server it puts back,
  a user or a Cube through the fixture `after_pages`, once its pages are closed;
  a step of the cleanup that may find nothing to undo goes through `undo`,
  never a `try` that swallows its error, so that a step that fails says so,
  and a cleanup of several steps through `cleanup`, so that a failed step
  leaves no later one undone.
- Data a test puts into the page goes through the fixture `reads`,
  not into `state`:
  the page's poll and the reads that events start take `state` back.
  An event a test gives the page whose data a server's read would hold,
  a device that joined by `pairingJoined`, is told to `reads` too,
  so that the page's next read keeps it (`test_pairing_updates.py`).
  A route handler of the test's is routed with `safe_route`,
  never with a plain `page.route` and never wrapped in `try`/`except Exception`:
  a handler that takes up a request while the page's last route goes
  answers one that Playwright has let through already.
- A test of the log that sends events opens the log, calls
  `isolate_log(page, reads)` and `wait_log_live(page)`, then sends them;
  a test that waits for an event the server sends marks the stream before
  its action and waits with `stream.wait`,
  and finds the event's line by what the event names, not by `.first`.
- `go test ./...` counts per test file its fixed pauses (`wait_for_timeout`),
  its plain routes (`.route(`, not `safe_route`),
  its own definitions of a name `helpers.py` defines, its page scripts'
  writes of the page's `state`, its fills followed by a change event of
  its own (not `commit_field`), its deadlines of its own on the host's clock,
  the users and Cubes it removes in a `finally` (not `after_pages`)
  and the boxes of two elements it reads apart (two `bounding_box()` reads
  of different expressions whose results are used together, not `boxes()`),
  and per file of the suite its literal timeouts of 1000 ms or more,
  against the lists in `idioms/`,
  which may only fall: a new one fails it, and so does one taken out,
  until its line there is lowered in the same commit (`docs/ui-testing.md`,
  section 1, "The old idioms counted" and "The page's state written").
  It counts too the names a test file imports from another test file,
  and fails two functions of two files of the suite that are copies of each
  other (`cross_imports.txt`, `copies.txt`; "A helper taken from a test file,
  or copied"): a helper several files need goes into `helpers.py` or `conftest.py`.
  It holds the index of the kit's names (`docs/ui-testing.md`, section 1)
  to the public functions, classes, fixtures and constants of `helpers.py`
  and `conftest.py` and the methods of their classes (`kitindex_test.go`):
  a name without its line, or a line of one gone, fails,
  and the failure says which line to add or take out.
- A wait that returns whether it was met is asserted where it is called.
- A value typed into a field the page saves or pushes at its `change`
  is typed and committed with `commit_field(field, value)` of `helpers.py`,
  which fills the field and leaves it, and fails unless one change came;
  `keep_focus=True` commits it by Enter and keeps the focus there.
  A change dispatched after a fill is a second one for the same value:
  the field's blur sends the browser's own later,
  at the next click or where the page moves the focus (`docs/ui-testing.md`,
  section 1, "A value typed and committed once").
- What a test's look depends on does not grow with the run:
  a look at the values' ages, their text or their width,
  tells them (`reads.age`),
  since the page counts them from the server's start,
  and a long run's ages have two digits where a short one's have one.
- A test states no time as a number and writes no wait loop of its own:
  a Playwright call takes the page's default, a longer one `scaled_ms`,
  a look's within `settled` `look_ms`, the page's start `wait_rooms`,
  and a loop is one of the kit's waits,
  so that `UI_TEST_SCALE` stretches every one;
  a window that waits for nothing to come does not take it (`docs/ui-testing.md`,
  section 1, "The scale").
- A check that compares where elements are reads their boxes at one moment,
  with `boxes(page, …)` of `helpers.py`, not with a `bounding_box()` each:
  the page may draw between two calls (`docs/ui-testing.md`, section 1);
  where the layout may still be moving,
  inside `settled(page, lambda: boxes(page, …), ok)`.
  The idioms guard fails two separate reads whose results are used together.
- A check of what a request carried waits for the request itself
  (`wait_held` on the route's list, or on `sent_requests` for the page's own),
  not for what the page draws before it sends it.
- A check of what an answer drew, or that it drew nothing,
  and a step that answer must come before,
  wait until the page has read the answer's body (`with taken(page, predicate):`
  of `helpers.py`), not for Playwright's `expect_response` alone,
  nor its `.finished()` with frames:
  the page goes on with an answer after Playwright has it (`docs/ui-testing.md`,
  section 1, "The answer taken").
  A request the test holds is let go with `released(page, route)` of `helpers.py`,
  which waits until the page has taken that answer,
  as long as the page waits for it, before the test checks what it drew,
  what the server holds after it,
  or cleans up what it must come before (`docs/ui-testing.md`, section 1,
  "A held request let go").
- A state the page takes back on a timer of its own, "Copied" or the toast,
  is held while a test checks it after more than one look
  (`with held_timers(page, "copied"):`), not raced.
- A test whose outcome depends on whether the server holds the user's settings
  or colour schemes at a sign-in or a load sets it
  (`server_holds_settings` of `conftest.py`),
  while the page is signed out or right before the load,
  rather than taking what the page's own pushes or an earlier test left;
  where the outcome must hold in both, it is parametrised over both.
- What a reload or a click brings is waited for,
  not looked at once right after another wait:
  the page goes on after the moment the first wait saw (`test_header.py`,
  the reload of the log).
- A count of what an action read, or a check of what the answers drew,
  waits with `answered(page)` of `helpers.py` until the page's reads have all answered,
  a read the page starts only after another's answer among them;
  the routes the test holds are given as `held` (`docs/ui-testing.md`,
  section 1, "The page's reads all answered").
- "Nothing came" is checked against an end, not after a fixed wait:
  a read sent after the action through the same route,
  the page's state that says nothing waits,
  a count of what the action started,
  or a timer of the page's own due after the one it rules out (`docs/ui-testing.md`,
  section 1).
- A test that measures what the page does by itself,
  its drawings or times that stand still,
  holds the page's poll meanwhile (`with held_poll(page):`),
  which fails where something started it again;
  a block that shows Rooms from another page, which starts it anew,
  holds it again after it (`poll.again()` of `with held_poll(page) as poll:`).
  A count of what the page draws holds the parts' clock too
  (`with held_timers(page, *CLOCK):`): the page's minute,
  and an open window's warning and alert times,
  5 and 10 minutes after the set's start,
  at which every problem list that names the window is drawn again,
  whichever test runs then (`test_unsaved.py`, AP SteadyTests v1.5, Block 32).
  A count of what the page draws or reads holds the server's events too
  (`with held_stream(page):`): a follow-up's re-read of a C line,
  up to 345 s after a configuration write, an earlier file's among them,
  is a `config` event that draws the device's room again (`test_unsaved.py`,
  AP SteadyTests v1.10, Block 52).
