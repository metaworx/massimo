# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The settings that follow the user (docs/ui.md, "Settings"): the
token's user, the owner, keeps them on the server, and a fresh browser
signed in with the same token takes them; a setting kept for this device
only stays in its browser; a guest (run.sh creates guest1, password
visit-pass) has no switches and keeps its settings in the browser. The
page fixture removes the owner's preferences before every page."""
import json

import pytest

from conftest import TOKEN, URL, api_call, clear_preferences, clear_user, operator_key, wait_server
from helpers import (OPERATOR_PASSWORD, answered, commit_field, frames, hold, message_line, pause_clock, Refusal, released, sent_requests, settled, show_view, sign_out,
                     slide_choice, wait_held, wait_rooms, wait_until, sign_in, own_page)


def fresh(new_context):
    """A browser context of its own with the token and nothing else."""
    ctx = new_context()  # not own_page: this helper has no guard or watch to give it
    ctx.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    page = ctx.new_page()
    page.goto(URL)
    wait_rooms(page)
    return page


def test_settings_follow_the_user(page, new_context, case):
    """The poll and the scheme set in one browser are on the server and
    in a fresh one; the mode kept for this device only is not."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow the owner"
    ui = wait_server(page, lambda ui: ui.get("poll") == 10)
    assert ui is not None and ui["poll"] == 10, "the first page hands its settings to the server"
    show_view(page, "prefs")
    switches = page.locator("input[data-device-only]")
    assert switches.count() == 13, "a switch under each of the thirteen settings"
    assert switches.first.get_attribute("aria-label"), "the switch is named for its row"
    commit_field(page.locator("#poll-input"), "30")
    page.locator("#scheme-select").select_option("contrast")
    page.locator("input[data-device-only=theme]").check(force=True)
    slide_choice(page.locator("#theme-select"), "dark")
    ui = wait_server(page, lambda ui: ui.get("poll") == 30 and ui.get("scheme") == "contrast")
    assert ui["poll"] == 30 and ui["scheme"] == "contrast", "the poll and the scheme are on the server"
    assert ui["theme"] == "system", "the mode kept for this device stays off the server"
    assert json.loads(page.evaluate("localStorage.getItem('massimo.device')")) == {"theme": "dark"}, "this device's mode in the browser"

    other = fresh(new_context)
    assert wait_until(other, "state.settings.poll === 30 && state.settings.scheme === 'contrast'", 5), "a fresh browser takes the user's settings"
    assert other.evaluate("state.settings.theme") == "system", "but not the other device's mode"
    assert other.evaluate("localStorage.getItem('massimo.scheme')") == "contrast", "the browser keeps the user's values as its cache"
    other.context.close()

    # Off again, the user's mode applies on this device too.
    page.locator("input[data-device-only=theme]").uncheck(force=True)
    assert wait_until(page, "state.settings.theme === 'system'", 5), "the user's mode applies again"
    assert page.evaluate("localStorage.getItem('massimo.device')") is None, "nothing kept for this device"


def test_guest_keeps_settings_in_the_browser(new_context, case, watch, guard):
    """A guest signs in, has no switches and no note, and a change of its
    poll stays in the browser: no write of the settings waits for the
    server (the page sends one a second after a change, from a timer it
    has not set) and none was sent."""
    clear_preferences()
    page = own_page(new_context, guard, watch)
    writes = []
    page.on("request", lambda r: writes.append(f"{r.method} {r.url}") if r.method != "GET" and "/me/preferences" in r.url else None)
    page.goto(URL)
    sign_in(page, "guest1", "visit-pass", wait="scoped")  # no stay: no room tile (Apartments v1.5, Block 10, part 10a)
    assert page.evaluate("document.body.classList.contains('no-sync')"), "a guest's settings do not follow it"
    show_view(page, "prefs")
    assert not page.locator("input[data-device-only=poll]").is_visible(), "no switches for a guest"
    commit_field(page.locator("#poll-input"), "45")
    assert wait_until(page, "localStorage.getItem('massimo.poll') === '45'", 5), "the guest's poll in the browser"
    speed = page.locator("#reading-speed-select")
    assert slide_choice(speed, "slow") == "slow" and page.evaluate("localStorage.getItem('massimo.readingSpeed')") == "slow", "and its sliding switch's"
    assert page.evaluate("prefsSync.timer === null && prefsSync.keys.size === 0"), "no write of the settings waits for the server"
    assert not writes, f"none was sent: {writes}"


def test_log_out_leaves_nothing_for_the_next_user(new_context, case, watch, guard):
    """Log out sends a change still waiting under the user's own token,
    then the browser forgets the user's settings and schemes: the next to
    sign in, the owner with its key, neither sees them nor gets them into
    its account. What is kept for this device only stays."""
    op, op_id = operator_key()
    try:
        clear_user(op)
        clear_preferences()
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the operator's settings follow it"
        show_view(page, "prefs")
        page.locator("input[data-device-only=clock]").check(force=True)
        commit_field(page.locator("#poll-input"), "37")
        page.evaluate("putCustomScheme('Operator only', schemeById('massimo').light, schemeById('massimo').dark)")
        sign_out(page)  # within the second the change waits
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "Sign out brings the dialog back"
        assert page.evaluate("localStorage.getItem('massimo.poll')") is None, "the operator's poll is forgotten"
        assert page.evaluate("localStorage.getItem('massimo.schemes')") is None, "the operator's schemes are forgotten"
        assert json.loads(page.evaluate("localStorage.getItem('massimo.device')") or "{}") == {"clock": "browser"}, \
            "what is kept for this device stays"
        sign_in(page, key=True)
        assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow it"
        page.wait_for_timeout(2000)  # the page's writes, a second after a change
        owner = api_call("GET", "api/v1/me/preferences") or {}
        assert (owner.get("ui") or {}).get("poll") != 37, "the operator's poll did not reach the owner"
        assert not any(s.get("name") == "Operator only" for s in (owner.get("schemes") or {}).get("schemes") or []), \
            "the operator's scheme did not reach the owner"
        assert page.evaluate("state.settings.poll") != 37 and not page.evaluate("themeState.custom.some((c) => c.name === 'Operator only')"), \
            "the owner does not see them"
        mine = api_call("GET", "api/v1/me/preferences", token=op) or {}
        assert (mine.get("ui") or {}).get("poll") == 37, "the change made just before Log out is the operator's on the server"
        assert any(s.get("name") == "Operator only" for s in (mine.get("schemes") or {}).get("schemes") or []), \
            "and so is the scheme"
    finally:
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)
        clear_preferences()


def server_schemes():
    """The names of the owner's schemes on the server, None for none."""
    doc = (api_call("GET", "api/v1/me/preferences") or {}).get("schemes")
    return None if doc is None else [s.get("name") for s in doc.get("schemes") or []]


def test_a_deleted_scheme_stays_deleted(page, new_context, case):
    """Once the server has the user's list of schemes it is the list: a
    scheme deleted in one browser does not come back from another that
    still has it, at that browser's next load."""
    try:
        page.evaluate("putCustomScheme('Shared', schemeById('massimo').light, schemeById('massimo').dark)")
        ok, got = settled(page, server_schemes, lambda names: "Shared" in (names or []))
        assert ok, f"the scheme reaches the server ({got})"
        other = fresh(new_context)
        assert wait_until(other, "themeState.custom.some((c) => c.name === 'Shared')", 5), "another browser takes it"
        page.evaluate("themeState.custom = themeState.custom.filter((c) => c.name !== 'Shared'); storeCustomSchemes();")
        ok, got = settled(page, server_schemes, lambda names: names == [])
        assert ok, f"the deletion reaches the server ({got})"
        other.reload()
        wait_rooms(other)
        other.wait_for_timeout(2000)  # a push of the old list would have come by now
        assert server_schemes() == [], "the other browser does not bring it back"
        assert not other.evaluate("themeState.custom.some((c) => c.name === 'Shared')"), "and drops it itself"
        other.context.close()
    finally:
        clear_preferences()


def test_device_column(page, case):
    """My settings: every "only on this device" switch in one column at
    the right end of its row, headed at the top, its tooltip naming its
    setting; the page at most 640 px wide. The rows with a cell are thirteen,
    each with its switch: the poll, the expert view, the clock, the language,
    the messages staying, the reading speed and the share shown in full of My settings, and
    Appearance's mode, colour scheme, blinking signs and three icons. Appearance's row of buttons, which had an empty cell, is
    gone: its Customise…, Export and Import… are in the ⋯ of the group's
    title row (AP Dropdowns v1.3, Block 11), the title row and the heading
    having no cell of this class."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow the owner"
    show_view(page, "prefs")
    cells = page.evaluate("""[...document.querySelectorAll('#prefs .dev-row > .dev-cell')]
        .map((c) => [Math.round(c.getBoundingClientRect().left), Math.round(c.getBoundingClientRect().right)])""")
    assert len(cells) == 13 and len({c[0] for c in cells}) == 1, f"one column, a cell per row ({cells})"
    assert page.locator("#prefs .dev-row > .dev-cell input[data-device-only]").count() == 13, "each of the thirteen cells holds its switch"
    head = page.evaluate("document.querySelector('#prefs .dev-colhead').getBoundingClientRect().left")
    assert round(head) == cells[0][0], "the column headed at the top"
    body = page.evaluate("document.querySelector('#prefs .settings-body').getBoundingClientRect().right "
                         "- parseFloat(getComputedStyle(document.querySelector('#prefs .settings-body')).paddingRight)")
    assert abs(cells[0][1] - body) <= 1, "at the right end of the rows"
    for sw in page.locator("#prefs input[data-device-only]").all():
        title = sw.evaluate("(i) => i.closest('label').title")
        assert title and title == sw.get_attribute("aria-label"), f"the tooltip names the setting ({title!r})"
    assert page.evaluate("document.getElementById('prefs').getBoundingClientRect().width") <= 640, "My settings at most 640 px"
    show_view(page, "tiles")


@pytest.mark.clock
def test_the_poll_field_sets_the_pace(page, case):
    """My settings' poll, changed while the poll runs, starts it again at
    the new pace: under the paused clock, 4 s typed, the page reads the
    Cubes in each of the next two 4.1 s, which the pace before, 10 s,
    cannot (AP LooseEnds, Block 3). A forward guard: the field restarted
    the poll on the page before too; it fails where the field restarts
    nothing."""
    cubes = lambda r: r.method == "GET" and r.url.split("?")[0].endswith("/api/v1/cubes")  # noqa: E731
    show_view(page, "prefs")
    assert page.evaluate("!!state.pollTimer && state.settings.poll === 10"), "the poll runs at 10 s"
    pause_clock(page)
    try:
        commit_field(page.locator("#poll-input"), "4")
        assert wait_until(page, "state.settings.poll === 4", 5), "4 s taken"
        for _ in range(2):
            with page.expect_request(cubes):
                page.clock.run_for(4100)
    finally:
        page.clock.resume()
        commit_field(page.locator("#poll-input"), "10")
        show_view(page, "tiles")


def test_a_failed_push_of_the_settings_is_taken_back_by_a_later_one_that_works(page, watch):
    """A push of the settings that the server does not take says so on the
    message line, where it stays; a later push of them that works takes
    that line back, and only that one: another message the shared line has
    been given meanwhile stays (AP UiCleanup, D127-A). The first page hands
    its settings to the server first, then every push after it is the
    test's; a push is taken once the page holds what the server took."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow the owner"
    assert wait_server(page, lambda ui: ui.get("poll") == 10), "the first page hands its settings to the server"
    show_view(page, "prefs")
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PUT", armed=0, status=500, error="disk full", watch=watch)
    said = page.evaluate("t('prefs.saveFailed', { error: 'disk full' })")
    other = "Another thing failed."

    def pushed(poll):
        assert wait_until(page, f"!!prefsSync.held.ui && prefsSync.held.ui.poll === {poll}", 5), f"the push of {poll} taken: {refusal.sent}"

    def fails(poll):
        refusal.armed = 1
        commit_field(page.locator("#poll-input"), str(poll))
        ok, got = settled(page, lambda: message_line(page), lambda got: got == said)
        assert ok, f"the failed push of {poll} said {got!r}, not {said!r}"

    def works(poll):
        refusal.armed = 0
        commit_field(page.locator("#poll-input"), str(poll))
        pushed(poll)
        frames(page)

    fails(31)
    works(32)
    assert message_line(page) == "", "the later push that works took the failure's line back"
    fails(33)
    page.evaluate("(text) => { showMessage(text, false); }", other)
    assert message_line(page) == other, "another message took the line"
    works(34)
    assert message_line(page) == other, "a push that works leaves another message alone"


@pytest.mark.clock
def test_a_switch_goes_back_where_the_push_is_refused_as_not_sent(page, watch):
    """A sliding switch shows what holds: a push of its choice that meets a 401 is taken back, and the switch with it."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow the owner"
    assert wait_server(page, lambda ui: ui.get("poll") == 10), "the first page hands its settings to the server"
    show_view(page, "prefs")
    speed = page.locator("#reading-speed-select")
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PUT", watch=watch)
    pause_clock(page)  # the push waits a second of the page's clock: what is chosen is read before it goes, however long the host takes
    assert slide_choice(speed, "slow") == "slow" and not refusal.sent
    page.clock.run_for(1100)
    assert wait_until(page, "state.settings.readingSpeed === 'medium'", 5), f"taken back: {refusal.sent}"
    assert slide_choice(speed) == "medium", "and the switch with it"


# --- a change made while the settings are read (AP PageLeftovers, Block 4)


class ReadsHeld:
    """My settings shown, the server holding the page's settings, the
    page's clock paused and its reads of the preferences held from now on:
    read() has the page read them once more, answer(n) lets the nth go with
    the preferences as they were here, but for the settings and the schemes
    given."""

    def __init__(self, page):
        self.page, self.held, self.sent = page, [], []
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        self.before = api_call("GET", "api/v1/me/preferences")
        show_view(page, "prefs")
        hold(page, "**/api/v1/me/preferences", "GET", self.held, self.sent)
        self.pushes = sent_requests(page, "PUT", "**/api/v1/me/preferences/ui")
        pause_clock(page)

    def read(self):
        n = len(self.held)
        self.page.evaluate("() => { loadPreferences(); }")
        assert wait_held(self.page, self.held, n=n + 1), "the settings asked for"

    def answer(self, n, schemes=None, **ui):
        body = dict(self.before, ui=dict(self.before["ui"], **ui))
        if schemes is not None:
            body["schemes"] = {"format": "massimo-schemes/1", "schemes": schemes}
        released(self.page, self.held[n], status=200, content_type="application/json", body=json.dumps(body))

    def waited(self, what):
        """A push's second passed, and nothing sent: a push waits."""
        self.page.clock.run_for(2000)
        answered(self.page, held=self.held)
        assert not self.pushes, f"{what}: no push while the settings are read ({[p.post_data_json for p in self.pushes]})"

    def sends(self, **ui):
        """The second passed: the server gets the settings given."""
        self.page.clock.run_for(2000)
        got = wait_server(self.page, lambda got: all(got.get(k) == v for k, v in ui.items()))
        assert got and all(got.get(k) == v for k, v in ui.items()), f"the server gets {ui}, not {got}"


def shows_poll(page, poll):
    assert page.evaluate("state.settings.poll") == poll and page.locator("#poll-input").input_value() == str(poll), \
        f"the page keeps the poll {poll}: {page.evaluate('state.settings.poll')}"


@pytest.mark.clock
def test_a_change_made_while_the_settings_are_read_is_kept(page, case):
    """The poll typed while the page reads the server's settings is not
    pushed meanwhile, is laid over the answer and then sent; another
    setting is the server's. Typed before the read and again during it,
    against an answer that holds a third value, the last value is kept
    and nothing is told as not saved."""
    reads = ReadsHeld(page)
    reads.read()
    commit_field(page.locator("#poll-input"), "31")
    reads.waited("typed")
    reads.answer(0, readingSpeed="slow")
    shows_poll(page, 31)
    assert page.evaluate("state.settings.readingSpeed") == "slow", "another setting is the server's"
    reads.sends(poll=31, readingSpeed="slow")

    commit_field(page.locator("#poll-input"), "32")
    reads.pushes.clear()
    reads.read()
    commit_field(page.locator("#poll-input"), "33")
    reads.answer(1, poll=23)
    shows_poll(page, 33)
    assert page.locator("#kept-changes").is_hidden(), "nothing told as not saved"
    reads.sends(poll=33)


@pytest.mark.clock
def test_a_failed_read_keeps_no_value_that_was_changed_again(page, case, watch):
    """A change waiting and the same setting changed again while the read is
    out, and the read fails: the first value is not kept for a later
    sign-in, and the server gets the second."""
    watch.expected.append(("/api/v1/me/preferences", 500))
    reads = ReadsHeld(page)
    commit_field(page.locator("#poll-input"), "31")
    reads.read()
    commit_field(page.locator("#poll-input"), "33")
    released(page, reads.held[0], status=500, content_type="application/json", body=json.dumps({"error": "disk full"}))
    assert page.evaluate("localStorage.getItem('massimo.held')") is None, "the first value is not kept"
    reads.sends(poll=33)


@pytest.mark.clock
def test_a_language_table_that_does_not_come_holds_no_push(page, case):
    """The server's settings name another language, whose table does not
    come: the read is over all the same, and a change made then is sent."""
    reads = ReadsHeld(page)
    tables, asked = [], []
    hold(page, "**/ui/i18n/fr.json", "GET", tables, asked)
    reads.read()
    reads.answer(0, lang="fr")
    assert wait_held(page, tables), "the table asked for"
    try:
        page.evaluate("setSetting('poll', 31)")
        reads.sends(poll=31)
    finally:
        for route in tables:
            route.continue_()


@pytest.mark.clock
def test_an_overtaken_read_of_the_settings_takes_nothing(page, case):
    """Of two reads under way the newer answers first: the older's answer,
    after it, changes nothing."""
    reads = ReadsHeld(page)
    reads.read()
    reads.read()
    reads.answer(1, poll=23)
    reads.answer(0, poll=55)
    shows_poll(page, 23)
    assert page.evaluate("prefsSync.held.ui.poll") == 23, "the newer's holds"
    reads.page.clock.run_for(2000)
    answered(page, held=reads.held)
    assert not [p.post_data_json for p in reads.pushes if p.post_data_json.get("poll") == 55], "nothing of the older's is sent"


@pytest.mark.clock
def test_a_newer_read_takes_over_what_the_older_held(page, case):
    """A read takes a sign-in's held change to judge, and the poll is typed
    while it is out; a second read follows. The older answers first: it
    takes nothing, and no push goes while the newer is out. The newer sends
    the held change and keeps the typed poll, and tells of nothing as not
    saved."""
    reads = ReadsHeld(page)
    # what a sign-in on the page leaves for the read that follows it (settleSignIn)
    page.evaluate("() => { heldNow = { who: whoIs(state.me), ui: { readingSpeed: { from: 'medium', to: 'slow', at: Date.now() } } }; }")
    reads.read()
    commit_field(page.locator("#poll-input"), "35")
    reads.waited("the first read out")  # the push now waits, begun before the second read
    reads.read()
    reads.answer(0, poll=55)
    shows_poll(page, 35)
    reads.waited("the newer read still out")
    reads.answer(1, poll=23)
    shows_poll(page, 35)
    assert page.evaluate("state.settings.readingSpeed") == "slow", "the held change the older read had taken over"
    assert page.locator("#kept-changes").is_hidden(), "nothing told as not saved"
    reads.sends(poll=35, readingSpeed="slow")


@pytest.mark.clock
def test_a_change_a_newer_read_took_over_is_judged_once(page, case):
    """The older of two reads still out, the newer finds a sign-in's held
    change superseded and says so; a third read, begun after the notice was
    closed, does not judge it again from what the older one held."""
    reads = ReadsHeld(page)
    page.evaluate("() => { heldNow = { who: whoIs(state.me), ui: { readingSpeed: { from: 'medium', to: 'slow', at: Date.now() } } }; }")
    reads.read()
    reads.read()
    reads.answer(1, readingSpeed="fast")
    notice = page.locator("#kept-changes")
    notice.wait_for(state="visible")
    notice.locator("button").click()
    assert notice.is_hidden(), "the notice closed"
    reads.read()
    reads.answer(2, readingSpeed="fast")
    assert notice.is_hidden(), "the change is not judged again"


@pytest.mark.clock
def test_a_scheme_made_while_the_settings_are_read_is_kept(page, case):
    """A colour scheme stored while the page reads the server's settings,
    whose list lacks it, is in the page after the answer and then on the
    server."""
    reads = ReadsHeld(page)
    reads.read()
    name = f"Read {case.width}-{case.lang}"
    page.evaluate("(n) => { const d = schemeDoc(schemeById('massimo')); putCustomScheme(n, d.light, d.dark); }", name)
    reads.answer(0, schemes=[])
    assert page.evaluate("themeState.custom.map((c) => c.name)") == [name], "the scheme in the page"
    page.clock.run_for(2000)
    names = lambda: [c["name"] for c in ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []]
    ok, got = settled(page, names, lambda got: got == [name])
    assert ok, f"the scheme on the server: {got}"


# --- a colour scheme that waits behind the settings' save (AP PageLeftovers, Block 9)

SCHEME_STORED = """([n, bg]) => { const d = schemeDoc(schemeById('massimo'));
  putCustomScheme(n, bg ? { ...d.light, bg } : d.light, d.dark); }"""


def server_scheme_colours():
    """The user's colour schemes as the server holds them, each (name, light background)."""
    schemes = ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []
    return [(s["name"], s["light"]["bg"].lower()) for s in schemes]


def settings_save_held(reads, name):
    """The poll typed and a colour scheme stored, and the settings' save held
    on its way to the server, the scheme's waiting behind it: the held routes
    and the page's saves of the schemes, a list that grows."""
    page = reads.page
    held, sent = [], []
    hold(page, "**/api/v1/me/preferences/ui", "PUT", held, sent)
    schemes = sent_requests(page, "PUT", "**/api/v1/me/preferences/schemes")
    commit_field(page.locator("#poll-input"), "31")
    page.evaluate(SCHEME_STORED, [name, None])
    page.clock.run_for(2000)
    assert wait_held(page, held), "the settings' save is out"
    assert not schemes, "the scheme's waits behind it"
    return held, schemes


@pytest.mark.clock
def test_a_scheme_waiting_behind_the_settings_save_survives_a_read(page, case):
    """A read of the settings begun while the settings' save is out, the
    scheme's waiting behind it, and answered with the preferences as they
    were: the scheme is in the page and then on the server."""
    reads = ReadsHeld(page)
    name = f"Behind {case.width}-{case.lang}"
    saves, schemes = settings_save_held(reads, name)
    reads.read()
    reads.answer(0, schemes=[])
    assert page.evaluate("themeState.custom.map((c) => c.name)") == [name], "the scheme in the page"
    released(page, saves[0])
    page.clock.run_for(2000)
    ok, got = settled(page, server_scheme_colours, lambda got: [n for n, _ in got] == [name])
    assert ok, f"the scheme on the server: {got}"


@pytest.mark.clock
def test_a_scheme_changed_while_the_settings_save_is_out_goes_once(page, case):
    """A colour scheme changed again while the settings' save is out, past
    the change's own second: the server gets its newest colours, once."""
    reads = ReadsHeld(page)
    name = f"Once {case.width}-{case.lang}"
    saves, schemes = settings_save_held(reads, name)
    page.evaluate(SCHEME_STORED, [name, "#445566"])
    page.clock.run_for(2000)
    assert wait_held(page, schemes), "the changed scheme sent"
    released(page, saves[0])
    page.clock.run_for(2000)
    answered(page, held=reads.held)
    assert [[s["light"]["bg"] for s in p.post_data_json["schemes"]] for p in schemes] == [["#445566"]], "the newest colours, once"
    ok, got = settled(page, server_scheme_colours, lambda got: got == [(name, "#445566")])
    assert ok, f"the scheme on the server: {got}"


@pytest.mark.clock
def test_a_page_hidden_while_the_settings_save_is_out_sends_the_scheme(page, case):
    """The page hidden while the settings' save is out: the scheme that waits
    behind it goes at once, without waiting for that save."""
    reads = ReadsHeld(page)
    name = f"Hidden {case.width}-{case.lang}"
    saves, schemes = settings_save_held(reads, name)
    page.evaluate("""() => { Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
      document.dispatchEvent(new Event('visibilitychange')); }""")
    assert wait_held(page, schemes), "the scheme sent as the page is hidden"
    ok, got = settled(page, server_scheme_colours, lambda got: [n for n, _ in got] == [name])
    assert ok, f"the scheme on the server, the settings' save still out: {got}"
    released(page, saves[0])
    page.clock.run_for(2000)
    answered(page, held=reads.held)
    assert len(schemes) == 1, f"and not sent again: {len(schemes)}"


@pytest.mark.clock
def test_a_scheme_whose_send_fails_as_the_page_is_hidden_is_sent_again(page, case, watch):
    """The scheme that waits behind the settings' save goes as the page is
    hidden, and the server does not take it; the page lives on: the scheme
    is sent again and reaches the server."""
    reads = ReadsHeld(page)
    name = f"Again {case.width}-{case.lang}"
    saves, schemes = settings_save_held(reads, name)
    refusal = Refusal(page, "**/api/v1/me/preferences/schemes", "PUT", status=500, error="disk full", watch=watch)
    page.evaluate("""() => { Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
      document.dispatchEvent(new Event('visibilitychange')); }""")
    assert wait_held(page, refusal.sent), "the scheme sent as the page is hidden, and refused"
    answered(page, held=reads.held + saves)
    page.evaluate("() => { delete document.visibilityState; document.dispatchEvent(new Event('visibilitychange')); }")
    page.clock.run_for(2000)
    ok, got = settled(page, server_scheme_colours, lambda got: [n for n, _ in got] == [name])
    assert ok, f"the scheme sent again, on the server: {got}"
    assert len(schemes) == 2, f"sent once more: {len(schemes)}"
    released(page, saves[0])
    page.clock.run_for(2000)
    answered(page, held=reads.held)
    assert len(schemes) == 2, f"and no more: {len(schemes)}"


@pytest.mark.clock
def test_a_scheme_stays_waiting_where_a_hidden_app_cannot_send_it(new_context, case, watch, guard):
    """In the app with no key proof kept, the page hidden while the
    settings' save is out sends nothing, and the scheme that waits behind it
    stays waiting: it goes after that save."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}},
                    more={"proofs": [{"w": "now", "s": "c2lnbmF0dXJl", "off": 0}]}, fresh_preferences=True)
    page.reload()
    wait_rooms(page)
    reads = ReadsHeld(page)
    name = f"Kept {case.width}-{case.lang}"
    saves, schemes = settings_save_held(reads, name)
    page.evaluate("""() => { keyProof = null; // no proof kept: a request as the page hides cannot wait for the app's
      Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
      document.dispatchEvent(new Event('visibilitychange')); }""")
    assert page.evaluate("keyProofBound() && !keyProofHide()"), "the app has no proof to send with"
    assert page.evaluate("[...prefsSync.keys].join()") == "schemes", "the scheme stays waiting"
    released(page, saves[0])
    page.clock.run_for(2000)
    ok, got = settled(page, server_scheme_colours, lambda got: [n for n, _ in got] == [name])
    assert ok, f"the scheme on the server: {got}"
    page.context.close()
