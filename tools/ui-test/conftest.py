# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The fixtures of the web UI suite, run by tools/ui-test/run.sh (make
ui-test) against the server and the fake Cube it starts; it hands over
the page's address in UI_TEST_URL and the API token in UI_TEST_TOKEN.
In pytest-xdist's workers, which run.sh starts with a server set each,
worker gw<n> takes set n's addresses, log and fake Cube's control from
UI_TEST_URL_<n>, UI_TEST_DOWN_URL_<n>, UI_TEST_SERVE_LOG_<n> and
UI_TEST_CONTROL_URL_<n> in place of the plain names, before this module
or a test file reads them.

Each test file starts from the recorded Cube (known_cube, autouse for
the module): the worker's fake Cube goes back to the greeting it started
with, and the server has connected to it again and read it, before the
file's first test. The servers run without their poll of the Cube (run.sh,
-poll 0), so nothing of the server's own reaches the fake between a
test's steps. A file also leaves the server as it found it: one that
leaves a user, an integration, a setting or the like otherwise fails at
its last test's tear-down, naming what it left (server_left), but for
what no API takes back (LEFT_FOR_GOOD, with its reasons).

Every test runs four times, at 1100 and 390 px wide and in English and
German, the language from the browser context's locale (`case`, with the
ids 1100-en, 390-en, 1100-de and 390-de); UI_TEST_CASES, comma-separated
ids, runs only those cases, as CI's jobs do, a case each, and
UI_TEST_SHARD, 1 to 3 (SHARDS), a third of the tests, as each of a case's
three jobs does (deselect_shard; every test in exactly one shard,
test_shards.py holds). A test marked
cases (ids) runs in those cases alone: in the others it is deselected as
the suite is collected, before a fixture loads a page for it
(test_parts_guard.py). Each run gets a
browser context of its own from pytest-playwright, with the token in
localStorage before the page loads, and `page` is the page loaded with
its room tiles and its event stream open. The four cases share the one server of a worker,
so a test that changes the server's store puts it back; the settings the page
keeps on the server for the token's user are removed before every page,
and every warning of the log there is marked seen (clear_preferences)
and left out of the page's reads of the alerts (helpers.alerts_after).
Every page of the suite's contexts has the default timeout of
helpers.PAGE_SECONDS from its start (new_context, helpers.page_defaults),
which a wait of Playwright's takes that states no other; that default,
the longer waits a test states in seconds, a request of the test's own
(api_call, api_open) and every wait of helpers.py last their seconds
times UI_TEST_SCALE (helpers.scaled), which run.sh passes on and raises
for its retry.

UI_TEST_REPEAT=<n>, a whole number from 1, runs every collected test n
times, its ids ending in 1of<n> to <n>of<n>; UI_TEST_SHUFFLE=<seed>, a
whole number, orders the collected tests by the seed, which the run's
header prints: the files in the order of a hash of the seed and each
file's name, a file's tests together in that of the seed and each
test's id, so that one file, a -k or a --last-failed keeps the order it
had in the whole run, and the same seed with the same tests gives the
same order. run.sh's workers (--dist loadfile, which hands out whole
files) are handed the files in that order rather than the largest
first, each running a file's tests in it; which worker takes which file
still depends on when each is free. A bad value of either stops the
run. The UI soak (.github/workflows/ui-soak.yml) runs each test three
times, shuffled (AP SteadyTests, Block 8).

The page has helpers.PAGE_KIT before its own scripts, which records
what its event stream brings. The fixture reads answers the page's own
reads with the server's data and what the test put in (helpers.Reads),
and stream watches the page's event stream from a mark (helpers.Stream);
docs/ui-testing.md, section 1, says when a test needs them.

A test marked used_ticket gets a used ticket for its first stream
(`watch.refused`), which the server refuses with a 401; its page is
handed over before the stream opens again.

A test marked clock gets Playwright's clock installed before the page's
scripts run, its time flowing as the real one: the test moves it on with
page.clock.fast_forward, for what the page does after a minute. A test
sets the page's wall time with page.clock.set_system_time and an aware
datetime, which moves Date alone and runs no timer; a float would be
taken as seconds and multiplied by 1000, as with pause_at. A test
pauses it with helpers.pause_clock alone: a test module that calls
clock.pause_at itself fails its collection (pytest_collect_file).

A test marked browser_context_args, pytest-playwright's mark, gets its
context with those arguments on top of the case's viewport and locale:
timezone_id for a page in a zone of the test's own (test_room_updates.py).

test_login.py opens a context of its own, without the token, from
pytest-playwright's new_context with the case's viewport and locale.

A page without the token counts a failed token check against 127.0.0.1
with every API request it sends, and the files of a worker share its
server: ten within a minute, a sign-in's wrong password among them, lock
the address out for five minutes (429). After a test that used
new_context, one request with the token forgets them (the autouse
fixture failed_checks_forgotten); after every test, the set's store,
massimo.db beside UI_TEST_SERVE_LOG, has none counted against an address,
or the test errors at teardown. A sign-in a test makes leaves a session
on the server where its context closes without a sign-out: after every
test the sessions it made are ended (the autouse fixture ended_sessions).
A refused sign-in stays open in the server's log until a person settles
it, and the page tells its user of it: after every test the failed
sign-ins the server holds open are settled (the autouse fixture
failed_sign_ins_settled), so that no later page signed in as that user
shows their notice.

The guard (autouse) fails a test on any console error, page error or a
horizontal scroll left at its end; the refused stream of a used_ticket
test and a stubbed 503 of the discovery are expected, and a console line
of the host's (HOST_NOISE) is not the page's.

pytest-playwright keeps the screenshot of a failed test (pytest.ini)
under the directory run.sh names with --output, tools/ui-test/results/,
and the screenshot, the video and the trace of a failed test that run.sh
runs once more under results/retry/.
"""
import copy
import functools
import hashlib
import io
import json
import os
import re
import sqlite3
import ssl
import time
import tokenize
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

import pytest

_WORKER = os.environ.get("PYTEST_XDIST_WORKER", "")
if _WORKER.startswith("gw"):
    for _name in ("UI_TEST_URL", "UI_TEST_DOWN_URL", "UI_TEST_SERVE_LOG", "UI_TEST_CONTROL_URL"):
        _set = f"{_name}_{_WORKER[2:]}"
        if _set not in os.environ:
            raise RuntimeError(f"worker {_WORKER} has no server set ({_set}): give run.sh UI_TEST_WORKERS rather than pytest -n")
        os.environ[_name] = os.environ[_set]

pytest.register_assert_rewrite("helpers")

from helpers import (EMPTY_ROOM, NO_READ, TWO_FIRST, TWO_SECOND, TwoCubes, expert, wait_until, safe_route, OWNER_PASSWORD, PAGE_KIT, PROOF_HEADER, USED, Stream, alerts_after, burst_in, cleanup, load_cubes, page_defaults, reads_of, report_to,
                     scaled, scroll_width, undo, used_ticket_first, wait_rooms, wait_until, BACKUPS_API, BACKUPS_KEEP, BACKUP_KEYS_API, BACKUP_TARGETS_API,
                     FakeProvider, remove_user, settled, own_page, pause_clock,
                     FakeUnitSource, own_id)

URL = os.environ.get("UI_TEST_URL", "http://127.0.0.1:8119/")
TOKEN = os.environ.get("UI_TEST_TOKEN", "")
LOCALE = {"en": "en-US", "de": "de-DE"}
HEIGHT = 900

# Console errors of the host, not of the page, which the guard does not
# count: Chromium fails the requests in flight with
# net::ERR_NETWORK_CHANGED whenever an address of the host's network
# changes, as another session's Docker network comes or goes, loopback
# requests too, and neither Playwright nor Chromium documents a launch
# option that keeps it from watching for that. A test that fails
# meanwhile carries the lines in its report.
HOST_NOISE = ("net::ERR_NETWORK_CHANGED",)


class Case:
    """One width and one language."""

    def __init__(self, width, lang):
        self.width = width
        self.lang = lang
        self.locale = LOCALE[lang]


class Watch:
    """What the page did that a test or the guard looks at afterwards:
    the stream requests, the used ticket handed out, the problems
    (console errors, page errors) and the host's console lines
    (HOST_NOISE). A test that has the server refuse a request on purpose
    lists it in expected, as (the URL's end, status)."""

    def __init__(self):
        self.streams = []
        self.refused = []
        self.problems = []
        self.expected = []
        self.host = []


CASES = {"1100-en": (1100, "en"), "390-en": (390, "en"), "1100-de": (1100, "de"), "390-de": (390, "de")}


def case_id(p):
    """A case's id, such as 1100-en, from its (width, language)."""
    return f"{p[0]}-{p[1]}"


def chosen_cases():
    """The cases UI_TEST_CASES names, comma-separated ids such as
    1100-en,1100-de, in CASES's order; all four where it names none.
    An unknown id stops the run, so that a typo does not test nothing."""
    names = [n.strip() for n in os.environ.get("UI_TEST_CASES", "").split(",") if n.strip()]
    unknown = [n for n in names if n not in CASES]
    if unknown:
        raise pytest.UsageError(f"UI_TEST_CASES names {', '.join(unknown)}; the cases are {', '.join(CASES)}")
    return [p for n, p in CASES.items() if not names or n in names]


@pytest.fixture(params=chosen_cases(), ids=case_id)
def case(request):
    return Case(*request.param)


# The times each test runs (UI_TEST_REPEAT, 1 where it is not set) and
# the seed of the tests' order (UI_TEST_SHUFFLE, None where it is not
# set), read once by pytest_configure.
REPEAT = pytest.StashKey[int]()
SHUFFLE = pytest.StashKey[int | None]()
# The number of shards CI runs each case in, a job each: the one place
# that says it. ci.yml's matrix (shard: [ 1, 2, 3 ], its job names' "/3")
# mirrors it, which test_shards.py holds.
SHARDS = 3
# The shard of the suite a run takes (UI_TEST_SHARD, 1 to SHARDS; None,
# where it is not set, for the whole), read once by pytest_configure.
SHARD = pytest.StashKey[int | None]()


def env_number(name, least, what):
    """The whole number the environment variable name holds, at least
    least; None where it is not set or empty. Any other value stops the
    run with what the variable takes, before any test runs."""
    value = os.environ.get(name, "")
    if value == "":
        return None
    if not re.fullmatch(r"[0-9]+", value) or int(value) < least:
        raise pytest.UsageError(f"{name} is {what}, not {value!r}")
    return int(value)


def pytest_configure(config):
    """UI_TEST_REPEAT, UI_TEST_SHUFFLE and UI_TEST_SHARD, read and checked
    once, in pytest-xdist's controller first, so that a bad value stops the
    run before its workers start. The old UI_TEST_HALF, which CI's two
    jobs of a case once took, stops it too: a variable that nothing reads
    would run the whole suite where a part was meant."""
    config.stash[REPEAT] = env_number("UI_TEST_REPEAT", 1, "a whole number from 1, the times each test runs") or 1
    config.stash[SHUFFLE] = env_number("UI_TEST_SHUFFLE", 0, "a seed, a whole number such as 42")
    if os.environ.get("UI_TEST_HALF", "") != "":
        raise pytest.UsageError(f"UI_TEST_HALF is gone: the suite runs in {SHARDS} shards, UI_TEST_SHARD=1 to {SHARDS}")
    what = f"1 to {SHARDS}, the shard of the suite to run"
    shard = env_number("UI_TEST_SHARD", 1, what)
    if shard is not None and shard > SHARDS:
        raise pytest.UsageError(f"UI_TEST_SHARD is {what}, not {os.environ['UI_TEST_SHARD']!r}")
    config.stash[SHARD] = shard


def pytest_report_header(config):
    """The repeat and the seed in the run's header, so that a shuffled
    run can be run again in the same order."""
    lines = []
    n = config.stash[REPEAT]
    if n > 1:
        lines.append(f"UI_TEST_REPEAT={n}: each test {n} times, its ids ending in 1of{n} to {n}of{n}")
    seed = config.stash[SHUFFLE]
    if seed is not None:
        lines.append(f"UI_TEST_SHUFFLE={seed}: the files and each file's tests in the seed's order")
    shard = config.stash[SHARD]
    if shard is not None:
        lines.append(f"UI_TEST_SHARD={shard}: shard {shard} of {SHARDS} of the suite's tests, the other shards deselected")
    return lines


@pytest.fixture
def ui_test_repeat(request):
    """The repeat a test runs as, from 1 (UI_TEST_REPEAT)."""
    return request.param


@pytest.hookimpl(trylast=True)
def pytest_generate_tests(metafunc):
    """Under UI_TEST_REPEAT=<n>, every test parametrized n times more,
    after the case and the browser, so that each repeat has an id of its
    own, 1of<n> to <n>of<n>, which --last-failed and xdist tell apart."""
    n = metafunc.config.stash[REPEAT]
    if n > 1:
        metafunc.fixturenames.append("ui_test_repeat")
        metafunc.parametrize("ui_test_repeat", range(1, n + 1), indirect=True, ids=lambda i: f"{i}of{n}")


def shuffled(items, seed):
    """The items in the seed's order: the files, as xdist's loadfile takes
    them (a node id's part before ::), by a hash of the seed and the
    file's name, each file's tests together, by one of the seed and the
    test's id. An item's place depends on its own name alone, so that any
    selection of the items keeps the order it has among them all."""
    def rank(name):
        return hashlib.sha256(f"{seed} {name}".encode()).digest()
    return sorted(items, key=lambda item: (rank(item.nodeid.split("::", 1)[0]), rank(item.nodeid)))


# The message of a mark cases that names no case, kept with its test.
BAD_CASES = pytest.StashKey[str]()


@pytest.hookimpl(trylast=True)
def pytest_collection_modifyitems(config, items):
    """Under UI_TEST_SHUFFLE, the collected tests in the seed's order
    (shuffled), after pytest's own order, which moves a file's tests
    without a browser behind all others (test_parts_guard.py), so that a
    file's tests stay together; then the cases (deselect_cases) and the
    shard (deselect_shard)."""
    seed = config.stash[SHUFFLE]
    if seed is not None:
        items[:] = shuffled(items, seed)
    deselect_cases(config, items)
    deselect_shard(config, items)


# The files whose tests go to the shards one by one, by the index of the
# parameter named, modulo SHARDS, rather than as a whole file: a file
# whose tests together would hold one worker of a shard longer than its
# other three take for the rest. The parts guard took some 480 s of a
# case's 2700 in CI's four workers, on one worker (2026-12-09).
SHARDED_BY_TEST = {"test_parts_guard.py": "region"}


@functools.cache
def file_shards(directory):
    """Each test file of the directory (test_*.py) and its shard, 1 to
    SHARDS: the files dealt out the longest first, by their lines, each to
    the shard with the fewest lines so far, the lowest where several have
    as many; the files of SHARDED_BY_TEST count a SHARDS-th of their lines
    in each. The shards depend on the files alone, never on what a run
    selects, so that a -k, a file named or the retry's --last-failed finds
    each test in the shard it ran in."""
    sizes = {p.name: len(p.read_text(encoding="utf-8").splitlines()) for p in Path(directory).glob("test_*.py")}
    lines = [0.0] * SHARDS
    for name in SHARDED_BY_TEST:
        n = sizes.pop(name, 0)
        lines = [held + n / SHARDS for held in lines]
    shards = {}
    for name in sorted(sizes, key=lambda name: (-sizes[name], name)):
        k = lines.index(min(lines))
        shards[name] = k + 1
        lines[k] += sizes[name]
    return shards


def shard_of(item):
    """The shard a collected test belongs to, 1 to SHARDS (file_shards,
    SHARDED_BY_TEST): every test to exactly one, test_shards.py holds."""
    param = SHARDED_BY_TEST.get(item.path.name)
    indices = getattr(getattr(item, "callspec", None), "indices", {})
    if param in indices:
        return indices[param] % SHARDS + 1
    return file_shards(str(item.path.parent)).get(item.path.name, 1)


def deselect_shard(config, items):
    """Under UI_TEST_SHARD, the tests of the other shards deselected (AP
    SteadyTests, Block 22): CI runs each case in SHARDS jobs, a shard each,
    which take about as long."""
    shard = config.stash[SHARD]
    if shard is None:
        return
    kept, dropped = [], []
    for item in items:
        (kept if shard_of(item) == shard else dropped).append(item)
    if dropped:
        config.hook.pytest_deselected(items=dropped)
        items[:] = kept


def deselect_cases(config, items):
    """A test marked cases runs only in the cases the mark names, ids
    such as 1100-en: in the others it is deselected here, as the suite is
    collected, rather than skipped by a fixture after the autouse guard
    has loaded its page (AP TestSpeed, D9-A): one process's summary counts
    it as deselected, xdist's leaves it out of the items. An id that is not
    a case fails the marked test in every case (pytest_runtest_setup), so
    that a typo does not deselect a test everywhere: an error raised here
    would reach no one under xdist, whose workers' collection then
    differs, and the run ends in an internal error without its cause."""
    kept, dropped = [], []
    for item in items:
        mark = item.get_closest_marker("cases")
        params = getattr(getattr(item, "callspec", None), "params", {})
        if mark is None or "case" not in params:
            kept.append(item)
            continue
        unknown = [n for n in mark.args if n not in CASES]
        if unknown or not mark.args:
            item.stash[BAD_CASES] = (f"the mark cases names {', '.join(unknown) or 'no case'}; "
                                     f"the cases are {', '.join(CASES)}")
            kept.append(item)
            continue
        (kept if case_id(params["case"]) in mark.args else dropped).append(item)
    if dropped:
        config.hook.pytest_deselected(items=dropped)
        items[:] = kept


def calls_pause_at(source):
    """The lines of a module's source that call a clock's pause_at
    themselves (clock.pause_at( in the code, not in a comment or a
    string)."""
    names = [t for t in tokenize.generate_tokens(io.StringIO(source).readline)
             if t.type not in (tokenize.NL, tokenize.NEWLINE, tokenize.INDENT, tokenize.DEDENT, tokenize.COMMENT)]
    return [names[i].start[0] for i in range(len(names) - 3)
            if [t.string for t in names[i:i + 4]] == ["clock", ".", "pause_at", "("]]


class DirectPause(pytest.File):
    """A test module that pauses Playwright's clock itself, which fails
    its collection."""

    def __init__(self, *, lines, **kwargs):
        super().__init__(**kwargs)
        self.lines = lines

    def collect(self):
        raise self.CollectError(
            f"{self.path.name} calls clock.pause_at at line {', '.join(map(str, self.lines))}: "
            "pause the clock with helpers.pause_clock(page), which takes the page's now in seconds")


def pytest_collect_file(file_path, parent):
    """A test module that calls clock.pause_at itself is an error at its
    collection, which names helpers.pause_clock: Python's pause_at takes
    seconds, and the page's Date.now() given it as they are jumped the
    clock millennia ahead. helpers.py alone may call it, and is no test
    module."""
    if file_path.suffix != ".py" or not file_path.name.startswith("test_"):
        return None
    source = file_path.read_text(encoding="utf-8")
    if "pause_at" not in source:
        return None
    lines = calls_pause_at(source)
    return DirectPause.from_parent(parent, path=file_path, lines=lines) if lines else None


@pytest.hookimpl(tryfirst=True)
def pytest_runtest_setup(item):
    """A test whose mark cases names no case fails, before its fixtures
    load a page, with what the mark names. Under pytest-xdist each test
    carries its worker, gw<n>, whose server set it runs against, as the
    property worker of its JUnit report, which the soak's summary names
    (soak_summary.py; AP SteadyTests, Block 11)."""
    if _WORKER:
        item.user_properties.append(("worker", _WORKER))
    if BAD_CASES in item.stash:
        pytest.fail(item.stash[BAD_CASES], pytrace=False)


@pytest.fixture
def browser_context_args(browser_context_args, case):
    return {**browser_context_args, "viewport": {"width": case.width, "height": HEIGHT}, "locale": case.locale}


@pytest.fixture
def new_context(new_context):
    """pytest-playwright's new_context, whose contexts, the context
    fixture's among them, give every page of theirs the suite's default
    timeout and count its reads from its start (helpers.page_defaults)."""
    def made(**kwargs):
        context = new_context(**kwargs)
        page_defaults(context)
        return context
    return made


@pytest.fixture
def watch():
    return Watch()


# How long a request of the test's own may take to be answered, before
# the scale.
API_SECONDS = 5


def api_open(req, seconds=API_SECONDS):
    """urllib's urlopen of a request of the test's own, to the server's API
    or to the fake Cube's control, the server's certificate not checked,
    answered within seconds, scaled (helpers.scaled)."""
    tls = ssl.create_default_context()
    tls.check_hostname, tls.verify_mode = False, ssl.CERT_NONE
    return urllib.request.urlopen(req, timeout=scaled(seconds), context=tls)


def _api_request(method, path, body, headers, seconds):
    """The request of api_call and of password_proof, answered within
    seconds, scaled (api_open); its answer's JSON, None for none."""
    headers = dict(headers)
    data = None
    if body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(URL.rstrip("/") + "/" + path.lstrip("/"), method=method, headers=headers, data=data)
    with api_open(req, seconds) as resp:
        text = resp.read()
    return json.loads(text) if text else None


def password_proof(user, password, seconds=API_SECONDS):
    """A proof of user's password (POST /api/v1/login with the purpose
    proof), good once, for X-Massimo-Password-Proof (docs/api-v1.md, "The
    password asked again"), answered within seconds, scaled."""
    return _api_request("POST", "api/v1/login", {"user": user, "password": password, "purpose": "proof"}, {}, seconds)["proof"]


def _asked_user(err):
    """The user a 403 password_needed asks the password of, None for
    another answer, and the error again with its body unread, for the
    caller's reading."""
    if err.code != 403:
        return None, err
    raw = err.read()
    again = urllib.error.HTTPError(err.url, err.code, err.msg, err.hdrs, io.BytesIO(raw))
    try:
        answer = json.loads(raw)
    except ValueError:
        return None, again
    if not isinstance(answer, dict) or answer.get("code") != "password_needed":
        return None, again
    return (answer.get("params") or {}).get("user"), again


def api_call(method, path, body=None, token=None, seconds=API_SECONDS, password=None, proof=None):
    """A request to the server's API from the test itself, with the test
    token unless another is given, answered within seconds, scaled
    (api_open); the answer's JSON, None for none. A change the server asks the password
    for (403 password_needed, AP KeyLife v1.3, Block 9) is sent once more
    with a proof of it: password, or the owner's, OWNER_PASSWORD, for the
    test token; a token of another's without password, or password "",
    is answered by the refusal, as a page without the password is. A proof
    (of a one-time code, say) goes along at once, in its header."""
    headers = {"Authorization": "Bearer " + (token or TOKEN)}
    if proof:
        headers[PROOF_HEADER] = proof
    if password is None and not token:
        password = OWNER_PASSWORD
    try:
        return _api_request(method, path, body, headers, seconds)
    except urllib.error.HTTPError as e:
        user, again = _asked_user(e)
        if user is None or not password:
            raise again from None
    headers[PROOF_HEADER] = password_proof(user, password, seconds)
    return _api_request(method, path, body, headers, seconds)


def _status(method, path, body=None):
    """The status of a request of api_call, an error's included, within a minute, scaled."""
    try:
        api_call(method, path, body, seconds=60)
        return 200
    except urllib.error.HTTPError as e:
        return e.code


def pairing_settled():
    """No pairing running on the fake Cube and its pairing device, the
    one that joins two seconds after n: (run.sh, -pair), not on the
    server. A removal and a read of the Cube wait for the Cube; what the
    server read of the device, its room among it, goes with the Cube read
    again (serve -poll 0)."""
    cube = "api/v1/cubes/KEQ0000100"
    device = cube + "/devices/0abcde"
    _status("DELETE", cube + "/pairing")
    if _status("GET", device) == 200:
        assert _status("DELETE", device) == 200, "the paired device removed"
        assert _status("POST", cube + "/refresh", {}) == 200, "the Cube read again"


@pytest.fixture
def pairing_clean():
    """The fake Cube's paired device and a pairing running are gone before and after."""
    pairing_settled()
    yield
    pairing_settled()


# The fake Cube's control of the worker's set (massimo dev fakecube -control),
# which run.sh hands over in UI_TEST_CONTROL_URL; "" for a server started
# by hand, whose fake Cube is not reset.
CONTROL = os.environ.get("UI_TEST_CONTROL_URL", "")
# The Cube of the worker's set, the fake's serial (greeting.txt).
CUBE = "KEQ0000100"
# How long a reset may take, before the scale: the server connects again
# a second after the drop (its backoff), and reads the greeting.
RESET_SECONDS = 15
# How long the writes a file left may take to show, before the scale: the
# refresh that shows them reconnects to the Cube and reads its greeting.
SHOWN_SECONDS = 20


def newest_connected():
    """The id of the newest connected event in the set's Cube's log, 0
    for none."""
    events = api_call("GET", f"api/v1/cubes/{CUBE}/log?kind=connected&limit=1") or []
    return events[-1]["id"] if events else 0


def cube_entry():
    """The set's Cube as GET /api/v1/cubes lists it; {} where it lists
    none."""
    return next((c for c in api_call("GET", "api/v1/cubes") or [] if c.get("serial") == CUBE), {})


def writes_on_their_way():
    """The writes to the set's Cube whose devices do not show them yet,
    as the server keeps them (their confirmation, pending or
    unconfirmed, docs/api-v1.md): a line per device and per room, naming
    its fields; empty where there are none."""
    out = []
    for d in api_call("GET", f"api/v1/cubes/{CUBE}/devices") or []:
        c = d.get("confirmation")
        if c:
            out.append(f"device {d.get('rf_address')} ({d.get('name') or 'unlisted'}): "
                       f"{c.get('state')} {', '.join(c.get('fields') or [])}")
    for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") or []:
        c = r.get("confirmation")
        if c:
            out.append(f"room {r.get('id')} ({r.get('name')}): {c.get('state')} {', '.join(c.get('fields') or [])}"
                       f" of {', '.join(c.get('devices') or [])}")
    return out


def writes_shown():
    """No write of a test is on its way when the fake Cube is reset:
    without its poll the server reads the devices' states only at a
    connect, so where one is on its way it reads the Cube again (POST
    …/refresh), whose greeting shows what the fake applied at once, and
    the server has none left. A reset that came first would take the
    write back, and the server would count it as not confirmed five
    minutes later and send a room's setpoint again, into a later file.
    One still on its way after SHOWN_SECONDS, scaled, fails, naming the
    device or the room and the write's fields."""
    left = writes_on_their_way()
    if not left:
        return
    limit = scaled(SHOWN_SECONDS)
    try:
        api_call("POST", f"api/v1/cubes/{CUBE}/refresh", {}, seconds=SHOWN_SECONDS)
    except (OSError, ValueError) as e:  # urllib's errors, a timeout among them
        raise RuntimeError(f"the refresh to show the writes on their way before the fake Cube's reset failed ({e}): "
                           f"{'; '.join(left)}") from e
    deadline = time.monotonic() + limit
    while left:
        if time.monotonic() > deadline:
            raise RuntimeError(f"a write still on its way before the fake Cube's reset, {limit:g} s after the refresh "
                               f"that was to show it: {'; '.join(left)}")
        time.sleep(0.05)
        left = writes_on_their_way()


def reset_cube():
    """The fake Cube back to the greeting it started with (its control's
    POST /reset), and the server connected to it again: the reset drops
    the server's connection, and the server connects again and reads
    the greeting. Done once a connected event newer than the reset is in
    the Cube's log and the Cube is listed connected; a timeout names
    what it waited for and what it saw."""
    before = newest_connected()
    req = urllib.request.Request(CONTROL.rstrip("/") + "/reset", method="POST")
    with api_open(req) as resp:
        if resp.status != 204:
            raise RuntimeError(f"the fake Cube's reset (POST {CONTROL}/reset) answered {resp.status}")
    limit = scaled(RESET_SECONDS)
    deadline = time.monotonic() + limit
    while True:
        newest, entry = newest_connected(), cube_entry()
        link = (entry.get("link") or {}).get("state")
        if newest > before and entry.get("connected") and link == "connected":
            return
        if time.monotonic() > deadline:
            raise RuntimeError(
                f"the fake Cube's reset: the server did not connect to it again and read it within {limit:g} s: "
                f"waited for a connected event in {CUBE}'s log newer than {before} (the newest is {newest}) "
                f"and {CUBE} listed connected (connected {entry.get('connected')}, link {link})")
        time.sleep(0.05)


# What a test file may leave on the worker's server without failing the
# check of what it left (server_left), each with its reason (AP
# SteadyTests, Block 11, D11-A): no API takes it back, or the kit does
# before every page. server_as_found reads none of it.
LEFT_FOR_GOOD = {
    "the log's lines": "the server keeps every line it logs; no API removes one",
    "the log's warnings": "a warning stays until a later event or a person settles it, a login_failed until a "
                          "person does (docs/api-v1.md, GET /api/v1/log/alerts), as failed_sign_ins_settled does after every test; "
                          "clear_preferences marks every one present seen before every page, and the page fixture leaves "
                          "them out of its page's alerts (helpers.alerts_after)",
    "an integration registered, disabled, with its users and its role's count of them": "DELETE …/integrations/{uuid} "
                          "revokes its key and disables it, its users, links and maximum kept for a request from the same "
                          "installation, and no route removes them: a test registers it with an installation of its own "
                          "(helpers.own_id), so that its next run makes another rather than join it",
    "a Cube found by a search": "a Cube the server found stays found while it answers a search, which the fake Cube does at "
                                "every one, and no API forgets it; a test that needs none found tells its page's reads "
                                "(helpers.configured_only)",
    "the token's user's preferences": "the page fixture removes them before every page (clear_preferences)",
}


def server_as_found():
    """What the API shows of the worker's server that a test file may
    leave changed, by kind, each entry by its key with what the check
    compares of it: the users, but an integration's that is disabled,
    with their sessions and keys and their identities; the roles; the
    providers; the apartments; the integrations and the requests waiting, but those
    disabled; the settings' stored values; the Cubes configured; the
    token's user's push subscriptions; and whether the set's Cube pairs.
    What LEFT_FOR_GOOD names is left out."""
    integrations = api_call("GET", "api/v1/integrations") or []
    disabled = {i["uuid"] for i in integrations if i.get("state") == "disabled"}
    found = {"user": {}, "session or key": {}, "identity": {}}
    for u in api_call("GET", "api/v1/users") or []:
        mine = (u.get("integration") or {}).get("uuid")
        if mine in disabled:
            continue
        name = u["name"]
        found["user"][name] = ", ".join(f"{k} {u.get(k)}" for k in ("role", "display_name", "disabled", "has_password", "auth_version",
                                                                   "expires_at"))
        for t in api_call("GET", f"api/v1/users/{_quoted(name)}/tokens") or []:
            found["session or key"][f"{name} #{t['id']}"] = f"{t.get('kind')} {t.get('label', '')}".strip()
        if not mine:
            for i in api_call("GET", f"api/v1/users/{_quoted(name)}/identities") or []:
                found["identity"][f"{name} #{i['id']}"] = f"{i.get('provider')} {i.get('email') or i.get('subject') or ''}".strip()
    found["role"] = {r["key"]: f"capabilities {', '.join(r.get('capabilities') or [])}, disabled {r.get('disabled')}, name {r.get('stored_name', '')}"
                     for r in (api_call("GET", "api/v1/roles") or {}).get("roles", [])}
    found["provider"] = {p["key"]: json.dumps({k: v for k, v in p.items() if k not in ("created_at", "updated_at")}, sort_keys=True)
                         for p in api_call("GET", "api/v1/providers") or []}
    found["integration"] = {i["uuid"]: f"{i.get('state')} {i.get('name')}, max {', '.join(i.get('max_caps') or [])}"
                            for i in integrations if i["uuid"] not in disabled}
    found["apartment"] = {a["key"]: f"{a.get('stored_name', a.get('name'))}, {len(a.get('rooms') or [])} rooms" for a in api_call("GET", "api/v1/apartments") or []}
    found["setting"] = {k: json.dumps(v.get("value")) for k, v in (api_call("GET", "api/v1/settings") or {}).items()}
    found["Cube"] = {c["serial"]: f"{c.get('name')} at {c.get('address')}" for c in api_call("GET", "api/v1/cubes") or [] if c.get("configured")}
    push = api_call("GET", "api/v1/me/push") or []
    found["push subscription"] = {str(p.get("id")): str(p.get("label", "")) for p in (push if isinstance(push, list) else [])}
    try:  # a pairing left running ends by its timer, in a later file, with a pairing_ended event
        found["pairing"] = {CUBE: "running" if (api_call("GET", f"api/v1/cubes/{CUBE}/pairing") or {}).get("active") else "off"}
    except urllib.error.HTTPError as e:
        found["pairing"] = {CUBE: f"not read (HTTP {e.code})"}
    return found


def server_left(before):
    """Fails, naming each, where the worker's server shows otherwise than
    before, a server_as_found of the file's start: what the file added,
    removed or changed, with what it was and is."""
    after = server_as_found()
    left = []
    for kind in before:
        b, a = before[kind], after.get(kind, {})
        left += [f"{kind} {k} added ({a[k]})" for k in sorted(a.keys() - b.keys())]
        left += [f"{kind} {k} removed ({b[k]})" for k in sorted(b.keys() - a.keys())]
        left += [f"{kind} {k} changed from {b[k]} to {a[k]}" for k in sorted(a.keys() & b.keys()) if a[k] != b[k]]
    if left:
        raise RuntimeError("the file leaves the server otherwise than it found it: " + "; ".join(left)
                           + " (what no API takes back is not counted: conftest.py, LEFT_FOR_GOOD)")


# WINDOW_LIMITS are the window limits the kit gives every test file (AP
# SteadyTests, Block 37): the longest the server takes, so that the open
# window contact of the fake Cube's greeting, open from its set's start,
# neither warns nor alerts within a run. With the defaults, 5 and 10 min,
# its times came in whichever test ran then, every problem list naming
# the window drawn again in a test that counted the page's drawings
# (docs/ui-testing.md, section 1, "The server sets").
WINDOW_LIMITS = {"window_warn_after": "24h", "window_alert_after": "24h"}


def window_limits_kept():
    """Puts the window limits of the worker's server to the kit's
    (WINDOW_LIMITS) where it holds others: a test that checks a window's
    warning sets its own, through the API or the page's reads, and this
    takes them back after its file. A server that holds them already is
    sent nothing, so that no file but the worker's first, and one after a
    file that set them, gets the change's line in the log."""
    have = api_call("GET", "api/v1/settings") or {}
    if all((have.get(k) or {}).get("set") and (have.get(k) or {}).get("value") == v for k, v in WINDOW_LIMITS.items()):
        return
    api_call("PUT", "api/v1/settings", WINDOW_LIMITS)


@pytest.fixture(scope="module", autouse=True)
def known_cube():
    """Each test file starts from the recorded Cube and leaves no write
    on its way (AP SteadyTests, Block 5): before its first test the
    worker's fake Cube is reset and the server has read it again
    (reset_cube), so that no earlier file's write, pairing or room list
    reaches it; before the reset, and after the file's last test, every
    write the server waits for its devices to show is shown
    (writes_shown), so that a failure names the file that left it. It
    also leaves the server as it found it (AP SteadyTests, Block 11,
    D11-A): what the API shows of the server's users, integrations,
    settings and the rest (server_as_found) is noted after the reset,
    and after the file's last test the file fails, at that test's
    tear-down, where it shows otherwise, naming what the file left
    (server_left); LEFT_FOR_GOOD lists what is not counted, and why.
    The window limits are the kit's before the note and again before the
    check (window_limits_kept, AP SteadyTests, Block 37), as the fake
    Cube's greeting is, whatever a test of the file set.
    Without the control (UI_TEST_CONTROL_URL) or the token, as against a
    server started by hand, nothing is reset or checked."""
    if not (CONTROL and TOKEN):
        yield
        return
    writes_shown()
    reset_cube()
    window_limits_kept()
    found = server_as_found()
    yield
    cleanup(writes_shown, window_limits_kept, lambda: server_left(found))


def address_failures():
    """The failed checks the set's store counts against an address, as
    (key, count, locked until); None without the store's directory
    (UI_TEST_SERVE_LOG), for a server started by hand."""
    log = os.environ.get("UI_TEST_SERVE_LOG", "")
    if not log:
        return None
    db = sqlite3.connect(f"file:{os.path.join(os.path.dirname(log), 'massimo.db')}?mode=ro", uri=True)
    try:
        return db.execute("SELECT key, count, locked_until FROM auth_failures WHERE key LIKE 'addr:%' ORDER BY key").fetchall()
    finally:
        db.close()


def settle_failed_sign_ins():
    """Settles, with the token, every failed sign-in and every reset of a
    second factor the set's server holds open, the ones marked seen too
    (POST /api/v1/log/alerts/{id}/settle, undo)."""
    alerts = (api_call("GET", "api/v1/log/alerts?seen=true") or {}).get("alerts") or []
    cleanup(*[lambda line=a["id"]: undo(f"the alert of line {line}", lambda: api_call("POST", f"api/v1/log/alerts/{line}/settle"))
              for a in alerts if a.get("kind") in ("login_failed", "second_factor_reset")])


@pytest.fixture(autouse=True)
def failed_sign_ins_settled():
    """After every test, the failed sign-ins the server holds open are
    settled (settle_failed_sign_ins; AP FailedSignIns v1.0, Block 2): a
    failed sign-in stays open until a person settles it, and the page
    tells its user of it, so that one a test provoked, a wrong password
    of the operator's say, would put the notice at the top of every
    later page signed in as that user on the worker. Set up before
    failed_checks_forgotten, which asks for it, this is torn down after
    it, so that its requests with the token, which forget the address's
    failed checks, hide none from that fixture's check. Without the
    token, nothing."""
    yield
    if TOKEN:
        settle_failed_sign_ins()


@pytest.fixture(autouse=True)
def failed_checks_forgotten(request, failed_sign_ins_settled):
    """After a test that opened a context without the token (new_context),
    whose page's requests each counted a failed token check against the
    address, a request with the token forgets them; then, after every
    test, none is left, so that no file brings the next one on its
    worker closer to the lockout. Set up before new_context, this is torn
    down after it, once its contexts are closed."""
    yield
    if TOKEN and "new_context" in request.fixturenames:
        api_call("GET", "api/v1/me")
    left = address_failures()
    assert not left, f"the test leaves failed token checks counted against the address (key, count, locked until): {left}"


def _quoted(name):
    """A user's name as a segment of a path: an integration's users' hold ':'."""
    return urllib.parse.quote(name, safe="")


def live_sessions():
    """The sessions the set's server holds, as (user name, token id), of
    every user but an integration's, which signs in with no session: a
    sign-in's and a key's sign-in's (kind session), not a key."""
    out = set()
    for u in api_call("GET", "api/v1/users") or []:
        if u.get("integration"):
            continue
        for t in api_call("GET", f"api/v1/users/{_quoted(u['name'])}/tokens") or []:
            if t.get("kind") == "session":
                out.add((u["name"], t["id"]))
    return out


@pytest.fixture(autouse=True)
def ended_sessions():
    """A test's sign-in, in a context of its own (new_context, own_page)
    or in its page, leaves its session on the server where the context
    closes without a sign-out, for whichever test the worker runs next:
    after every test the sessions it made are ended (DELETE
    …/users/{name}/tokens/{id}, undo), so that it leaves none (AP
    SteadyTests, Block 11). Set up before the test's contexts, the
    page's among them, this is torn down after them: pytest sets up a
    conftest's autouse fixtures in the order of their names, and this
    one's comes before guard's, which loads the page. Without the token,
    nothing."""
    if not TOKEN:
        yield
        return
    before = live_sessions()
    yield
    cleanup(*[lambda name=name, sid=sid: undo(f"{name}'s session {sid}",
                                              lambda: api_call("DELETE", f"api/v1/users/{_quoted(name)}/tokens/{sid}"))
              for name, sid in sorted(live_sessions() - before)])


def clear_preferences():
    """The token's user keeps the page's settings on the server, and the
    four cases share the server: its preferences are removed before
    every page, its notification rules, its marks of the log and its
    hiding of failed sign-ins among them, so that a test starts from the
    defaults as a fresh browser does. Then every warning of the log the
    server holds is marked seen, log.seen up to the newest alert's id (AP
    SteadyTests, Block 11): a warning stays until a later event or a
    person settles it (a refused sign-in's login_failed until a person
    does, which failed_sign_ins_settled does after every test), and one
    an earlier test left put the amber mark on ☰ for every later page of
    the worker. A warning made once the page has loaded is newer, and
    shows. Since a seen alert stays open and keeps ☰'s count
    and mark (AP OpenAlerts, D2-B), it returns the newest alert's id, 0
    for none, below which the page fixture leaves the alerts out of its
    page's reads (helpers.alerts_after)."""
    if not TOKEN:
        return 0
    for key in ("ui", "schemes", "notify", "log.seen", "signins.hidden"):
        api_call("DELETE", "api/v1/me/preferences/" + key)
    alerts = (api_call("GET", "api/v1/log/alerts") or {}).get("alerts") or []
    if not alerts:
        return 0
    newest = max(a["id"] for a in alerts)
    api_call("PUT", "api/v1/me/preferences/log.seen", {"all": newest, "lines": []})
    return newest


# SETTINGS_DEFAULTS are the page's settings in a browser that keeps none
# (storedSettings() of app.js), the preference ui as the page sends it.
SETTINGS_DEFAULTS = {"poll": 10, "expert": False, "clock": "browser", "lang": "auto", "theme": "system", "scheme": "massimo",
                     "blink": "system", "iconWindow": "sash", "iconRadio": "wifi", "iconFactor": "keys", "toastStay": False, "readingSpeed": "medium", "toastShown": 40, "order": []}


def server_holds_settings(holds, token=None, schemes=(), **values):
    """Sets whether the server holds the settings of the token's user, the
    test token's (the page fixture's user) unless another is given, its
    settings and its colour schemes: with holds, the preference ui with
    values over the page's defaults (SETTINGS_DEFAULTS), and the list of
    the user's schemes, the preference schemes, with the schemes given,
    massimo-scheme/1 documents, none by default; without, neither, as
    clear_preferences leaves them. A sign-in and a page's load take the
    settings and the list of schemes the server holds, and hand a server
    that holds none the browser's (loadPreferences of login.js), so a test
    whose outcome depends on which sets it at the moment that decides,
    rather than taking what the page's own pushes or an earlier test left
    (docs/ui-testing.md, section 1; AP SteadyTests v1.1, D14-A, and v1.2,
    Block 19): while its page is signed out, or before the load, where no
    push of the page's own comes after it."""
    if holds:
        api_call("PUT", "api/v1/me/preferences/ui", {**SETTINGS_DEFAULTS, **values}, token=token)
        api_call("PUT", "api/v1/me/preferences/schemes", {"format": "massimo-schemes/1", "schemes": list(schemes)}, token=token)
    else:
        for key in ("ui", "schemes"):
            api_call("DELETE", "api/v1/me/preferences/" + key, token=token)


def token_user():
    """The name of the test token's user."""
    return api_call("GET", "api/v1/me")["user"]["name"]


def fresh_session():
    """The token of a new session of the test token's user, signed in by
    its password (POST /api/v1/login): one on which the password was just
    entered, which the server does not ask for it for five minutes (AP
    KeyLife v1.3, D17-A)."""
    return _api_request("POST", "api/v1/login", {"user": token_user(), "password": OWNER_PASSWORD, "label": "ui-test"}, {}, 5)["token"]


@pytest.fixture(scope="session", autouse=True)
def owner_password():
    """The test token's user has its password, OWNER_PASSWORD, which
    run.sh sets before it adds a user with a password: one set here
    where it has none, for a server started by hand on a store that has
    had no way in, its first password not asked (AP KeyLife v1.3,
    D23-A, D41-A). A user with another password, or a server that has
    had a way in before its owner, stops the run, saying so. Without the
    token, nothing."""
    if not TOKEN:
        return
    name = token_user()
    user = api_call("GET", f"api/v1/users/{_quoted(name)}")
    if not user.get("has_password"):
        try:
            api_call("PUT", f"api/v1/users/{_quoted(name)}", {"password": OWNER_PASSWORD}, password="")
        except urllib.error.HTTPError as e:
            pytest.exit(f"the token's user {name} has no password, and the server does not take its first one "
                        f"(HTTP {e.code}: {e.read().decode(errors='replace')}): start it on a new store, as run.sh does", returncode=1)
    try:
        password_proof(name, OWNER_PASSWORD)
    except urllib.error.HTTPError as e:
        pytest.exit(f"the token's user {name} signs in by another password than OWNER_PASSWORD (HTTP {e.code}), "
                    "or by one of version 2, which POST /api/v1/login does not take: start the server on a new store, "
                    "as run.sh does", returncode=1)


@pytest.fixture
def column(page):
    """A page with its clock paused and the pointer off the column of messages."""
    page.mouse.move(0, 0)
    pause_clock(page)
    return page


@pytest.fixture
def page(context, case, watch, request):
    """The page loaded, with the token, the room tiles shown
    (helpers.wait_started: 30 s, longer than the page's own limit of a
    read, a timeout naming the reads still open) and, unless the test is
    marked used_ticket, the event stream open and its burst
    of states in (helpers.burst_in); the token's
    user without preferences on the server and every warning of the
    log seen (clear_preferences), and left out of the page's reads of
    the alerts (helpers.alerts_after); marked
    clock, under Playwright's clock. helpers.PAGE_KIT is in it before
    its own scripts, for the fixture stream, isolate_log and
    wait_log_live; what a route of safe_route's raises goes to the
    guard. Marked fresh_session, it holds a session of the
    token's user signed in by its password (OWNER_PASSWORD) in place of
    the token, so that its changes that give access are not asked for
    the password for five minutes (AP KeyLife v1.3, D41-A); the session
    ends after the test (ended_sessions)."""
    floor = clear_preferences()
    token = TOKEN
    if TOKEN and request.node.get_closest_marker("fresh_session") is not None:
        token = fresh_session()
    if token:
        context.add_init_script(f"localStorage.setItem('massimo.token', {token!r})")
    context.add_init_script(PAGE_KIT)
    if request.node.get_closest_marker("clock") is not None:
        context.clock.install()
    page = context.new_page()
    report_to(page, watch.problems)
    used = request.node.get_closest_marker("used_ticket") is not None
    if used:
        safe_route(page, "**/events/ticket", used_ticket_first(watch.refused))

    def on_console(m):
        src = m.location.get("url", "")
        # the refused stream, the refused search and what a test lists are on purpose
        expected = m.text.startswith("Failed to load resource") and (
            (watch.refused and USED in src) or (src.endswith("/cubes/discover") and "503" in m.text)
            or any(src.endswith(end) and str(status) in m.text for end, status in watch.expected))
        if m.type == "error" and any(n in m.text for n in HOST_NOISE):
            watch.host.append(f"console: {m.text}")
        elif m.type == "error" and not expected:
            # the resource's path (Chromium's own location of the line), so that a refused request names itself
            where = urllib.parse.urlsplit(src)
            at = f" ({where.path}{'?' + where.query if where.query else ''})" if where.path else ""
            watch.problems.append(f"console: {m.text}{at}")

    page.on("request", lambda r: watch.streams.append(r.url) if "/events?" in r.url else None)
    page.on("console", on_console)
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    if floor:
        alerts_after(page, floor, URL)
    page.goto(URL)
    wait_rooms(page)
    if not used and not burst_in(page):
        raise RuntimeError("the event stream did not open, or its states did not come")
    return page


@pytest.fixture
def reads(page):
    """The page's own reads answered with the server's data and what the
    test put in (helpers.Reads): the page takes its data anew from its
    poll and from the reads that events and actions start, so a test
    that puts data into the page tells it here, and the page keeps it."""
    return reads_of(page)


@pytest.fixture
def stream(page):
    """The page's event stream as the page took it, from a mark
    (helpers.Stream)."""
    return Stream(page)


class Guard:
    """The checks every test ends with."""

    def __init__(self, page, case, watch):
        self.page = page
        self.case = case
        self.watch = watch

    def verify(self):
        problems = list(self.watch.problems)
        if self.page is not None and not self.page.is_closed() and scroll_width(self.page) > self.case.width:
            problems.append(f"a horizontal scroll at the end: {scroll_width(self.page)} px wide")
        assert not problems, "; ".join(problems)


@pytest.fixture
def after_pages():
    """The steps of a test's cleanup that take data off the server, a user
    or a Cube the test made, run once the test's pages are closed, in the
    order given (cleanup): after_pages(lambda: remove_user(name)), in the
    test's finally or where the data is made. Removed within the test,
    the data goes while the page may still read it: a read under way, or
    one that follows an answer, as an open user's panel reads its keys
    and identities again after a save, then meets a 404, which fails the
    test at the guard. guard asks for this fixture, so that it is set up
    before every context and torn down after them all. A step that fails
    fails the test at its tear-down. No helper of the kit could do this,
    since cleanup, undo and remove_user run where they are called, with
    the page open. For data a test removes and then looks at the page,
    answered of helpers.py comes first (docs/ui-testing.md, section 1,
    "Data removed under the page")."""
    steps = []
    yield lambda *more: steps.extend(more)
    cleanup(*steps)


@pytest.fixture(autouse=True)
def guard(request, case, watch, after_pages):  # noqa: ARG001 - after_pages: set up before the page, torn down after it
    """The page fixture's page; a test that opens its own page without
    it (test_login.py) hands it to the guard itself."""
    page = request.getfixturevalue("page") if "page" in request.fixturenames else None
    return Guard(page, case, watch)


@pytest.hookimpl(wrapper=True)
def pytest_runtest_call(item):
    """The guard's checks run as part of the test, so that a console
    error fails the test itself, and pytest-playwright keeps its
    screenshot and, on run.sh's retry, its video and its trace. A test that
    fails on its own first carries the guard's problems in its report,
    often the cause (a route handler's error, a request that failed)."""
    guard = item.funcargs.get("guard")
    try:
        result = yield
    except BaseException as e:
        if guard is not None and guard.watch.problems:
            e.add_note("the guard's problems meanwhile: " + "; ".join(guard.watch.problems))
        if guard is not None and guard.watch.host:
            e.add_note("the host's console lines meanwhile: " + "; ".join(guard.watch.host))
        raise
    if guard is not None:
        guard.verify()
    return result


# --- the integrations the pages show ---------------------------------------------

def raw_call(method, path, body=None, headers=None):
    """A request without the test token: the integration's own."""
    data = json.dumps(body).encode() if body is not None else None
    h = dict(headers or {})
    if data is not None:
        h["Content-Type"] = "application/json"
    req = urllib.request.Request(URL.rstrip("/") + "/" + path.lstrip("/"), method=method, headers=h, data=data)
    with api_open(req) as resp:
        text = resp.read()
        return resp.status, json.loads(text) if text else None


def case_ended(uuid):
    """The case's request refused, or its integration revoked."""
    for i in api_call("GET", "api/v1/integrations"):
        if i["uuid"] != uuid:
            continue
        if i["state"] == "pending":
            api_call("POST", f"api/v1/integrations/{uuid}/refuse")
        elif i["state"] == "active":
            api_call("DELETE", f"api/v1/integrations/{uuid}")


def keys_only_page(new_context, guard, watch, name):
    """A page of its own signed in with a key of name, an operator made
    anew with keys only, no password (POST /api/v1/users without one): the
    owner of the suite's token has one (OWNER_PASSWORD; AP KeyLife v1.3,
    D41-A). The test removes the user (after_pages, remove_user)."""
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator"})
    key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test"})["token"]
    return own_page(new_context, guard, watch, token=key, ready="started")



def status_with(token):
    """The status the server answers GET /api/v1/me with, token its bearer."""
    try:
        api_call("GET", "api/v1/me", token=token)
    except urllib.error.HTTPError as e:
        return e.code
    return 200


# --- the notifications' page -----------------------------------------------------

def forget_rules():
    """The owner's stored notify preference deleted, so that a test starts from none."""
    undo("the owner's notify preference", lambda: api_call("DELETE", "api/v1/me/preferences/notify"))


# --- a heating unit's source -----------------------------------------------------

@pytest.fixture(scope="module")
def unit_integration(known_cube):  # noqa: ARG001 - set up after it, so torn down before its check of what is left
    """The key of an integration of this file's own, registered, approved
    with read and its key collected: one for the file, since the server
    takes ten registration requests of an address in ten minutes and the
    files of a worker share its server. Its installation is new at each
    run (own_id); at the file's end its units are removed, then it is
    revoked, which leaves it disabled (LEFT_FOR_GOOD)."""
    try:
        status, req = raw_call("POST", "api/v1/integrations/requests",
                               {"kind": "homeassistant", "name": "Fake heat source", "instance_id": own_id("units"),
                                "url": "http://192.0.2.40:8123", "version": "2026.11.1"})
    except urllib.error.HTTPError as e:
        raise AssertionError(f"the unit source's registration request is refused, HTTP {e.code}: the server takes "
                             "ten of an address in ten minutes (docs/ui-testing.md, \"An id of the test's own\")") from e
    assert status == 201, "the unit source's registration request is taken"
    key = None
    try:
        api_call("POST", f"api/v1/integrations/{req['id']}/approve", {"max_caps": ["read"]})
        status, got = raw_call("GET", f"api/v1/integrations/requests/{req['id']}?code={req['code']}")
        assert status == 200 and got["key"], "the unit source's key collected"
        key = got["key"]
        yield key
    finally:
        cleanup(lambda: key and FakeUnitSource(key).delete_units(), lambda: case_ended(req["id"]))


@pytest.fixture
def unit_source(unit_integration, after_pages):
    """A FakeUnitSource of the file's integration, connected; its units are
    removed and it is dropped once the test's pages are closed."""
    source = FakeUnitSource(unit_integration)
    after_pages(source.close)
    source.connect()
    return source


# --- the OIDC provider -----------------------------------------------------------

@pytest.fixture
def provider(case):
    """A FakeProvider whose e-mail is the case's, stopped at the test's end."""
    email = f"oidc-{case.width}-{case.lang}@example.com"
    p = FakeProvider(email)
    yield p
    p.close()


# --- the preferences on the server -----------------------------------------------

def server_ui():
    """The owner's ui preference on the server, None when there is none."""
    return server_pref("ui")


def server_pref(key):
    """The owner's preference of a key on the server, None when there is none."""
    return (api_call("GET", "api/v1/me/preferences") or {}).get(key)


def wait_server(page, check, seconds=5):
    """Waits until the server's ui satisfies check, the page's writes
    being debounced by a second, for seconds (scaled), and returns it as
    last read."""
    _, ui = settled(page, server_ui, lambda ui: ui is not None and check(ui), seconds)
    return ui


def operator_key():
    """An API key of the operator run.sh creates, for the test's own
    calls, and its id: the operator's password is of auth_version 2, which
    signs in by OPAQUE in the browser and not by POST /api/v1/login."""
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": "ui-test preferences"})
    return key["token"], key["id"]


def clear_user(token):
    """A user's preferences removed, by its own token."""
    for key in ("ui", "schemes"):
        api_call("DELETE", "api/v1/me/preferences/" + key, token=token)


# --- the server backups' page ----------------------------------------------------

def backup_ids():
    """The uuids of the server backups the server lists."""
    return {b["uuid"] for b in (api_call("GET", BACKUPS_API) or {}).get("backups") or []}


def backups_cleaned():
    """No server backup, no target and no key on the server: every copy
    deleted, its file with it, so that a backup goes with its last, then
    the targets, then the keys."""
    for b in (api_call("GET", BACKUPS_API) or {}).get("backups") or []:
        for c in b.get("copies") or []:
            try:
                api_call("DELETE", f"{BACKUPS_API}/{b['uuid']}/copies/{c['target']}")
            except urllib.error.HTTPError:
                pass  # gone with the target meanwhile
    for tg in api_call("GET", BACKUP_TARGETS_API) or []:
        api_call("DELETE", f"{BACKUP_TARGETS_API}/{tg['uuid']}")
    for k in api_call("GET", BACKUP_KEYS_API) or []:
        api_call("DELETE", f"{BACKUP_KEYS_API}/{k['uuid']}")


def backup_key_made():
    """A classic key made and confirmed through the API, as the owner."""
    made = api_call("POST", BACKUP_KEYS_API, {"label": "test", "make": "classic"})
    api_call("POST", f"{BACKUP_KEYS_API}/{made['key']['uuid']}/confirm", {"last_six": made["identity"][-6:]})


def sftp_target(name):
    """An SFTP target added through the API, its host a loopback port
    where nothing listens, so that the add's read fails at once; the
    server makes its key. The target, with its public_key."""
    config = {"host": "127.0.0.1", "port": "1", "user": "backup", "path": "massimo"}
    return api_call("POST", BACKUP_TARGETS_API, {"name": name, "kind": "sftp", "config": config, "retention": BACKUPS_KEEP})["target"]


# --- two Cubes with the same room numbers -----------------------------------


@pytest.fixture
def two_cubes(page, after_pages):
    """For the pages of all rooms: a second Cube with the same room numbers, its rooms, values and run the test's: its Monday is 9.5 all day."""
    second_serial = "KEQ0000101"
    first = api_call("GET", "api/v1/cubes/KEQ0000100/rooms?devices=all")
    second = copy.deepcopy(first)
    values = api_call("GET", "api/v1/cubes/KEQ0000100/config")
    for r in values["rooms"]:
        r["name"] = "Second " + r["name"]
        for d in r["devices"]:
            d["program"]["monday"] = [{"temp": 9.5, "until": "24:00"}]
        if r.get("value"):
            r["value"]["program"]["monday"] = [{"temp": 9.5, "until": "24:00"}]
    for r in second:
        r["name"] = "Second " + r["name"]

    def answer(body):
        return lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    base = f"**/api/v1/cubes/{second_serial}"
    safe_route(page, base + "/rooms?devices=all", answer(second))
    safe_route(page, base + "/devices?devices=real", answer([]))
    safe_route(page, base + "/config/run", answer({"state": "none"}))
    safe_route(page, base + "/config", answer(values))
    api_call("POST", "api/v1/cubes", {"serial": second_serial, "address": "127.0.0.1:9", "name": "Second"})
    after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + second_serial))
    load_cubes(page)
    assert wait_until(page, f"roomsOfCube('{second_serial}').length > 0", 20), "the second Cube's rooms"
    return values


@pytest.fixture
def cubes(page, after_pages):
    """The second Cube added, both Cubes' rooms answered by the test."""
    two = TwoCubes(page)
    api_call("POST", "api/v1/cubes", {"serial": TWO_SECOND, "address": "127.0.0.1:9", "name": "Second"})
    routed = safe_route(page, "**/api/v1/cubes/**", two.handle)
    try:
        page.evaluate("async () => { await loadCubes(); await loadRooms(); }")
        assert wait_until(page, f"state.rooms.some((r) => r.id === {EMPTY_ROOM})", 5), "the rooms as the test answers them"
        # the stream ends as a Cube is added; the next one brings every Cube's rooms
        assert wait_until(page, f"cubeFresh('{TWO_SECOND}') && roomsOfCube('{TWO_SECOND}').length > 0 && {NO_READ}", 20), "the second Cube's rooms held"
        yield two
    finally:
        two.holding = False
        for route in two.held:
            route.abort("aborted")
        two.held.clear()
        while two.first_held:
            two.release_first()
        two.release_reads()
        page.evaluate(f"() => {{ if (state.serial !== '{TWO_FIRST}') seeCube('{TWO_FIRST}'); }}")
        wait_until(page, f"state.roomsOf === '{TWO_FIRST}'", 5)
        page.unroute("**/api/v1/cubes/**", routed)
        expert(page, False)
        if not two.removed:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + TWO_SECOND))
