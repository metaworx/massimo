# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The settings that follow the user (docs/use/web-account.md, "Personal settings"): the
token's user, the owner, keeps them on the server, and a fresh browser
signed in with the same token takes them; a setting kept for this device
only stays in its browser; a guest (run.sh creates guest1, password
visit-pass) has no switches and keeps its settings in the browser. The
page fixture removes the owner's preferences before every page."""
import json

import pytest

from conftest import TOKEN, URL, api_call, clear_preferences, clear_user, forget_rules, operator_key, server_holds_settings, wait_server
from helpers import (DIALOG_OPEN, HIDE_PAGE, OPERATOR_PASSWORD, STALE_ROW, answered, commit_field, expire, flip_stale, frames, hold, message_line,
                     notify_puts, notify_shown, pause_clock, Refusal, released, report_to, safe_route, pushes_done, shown_order, sent_requests, settled,
                     show_view, sign_out, slide_choice, start_pushed, wait_held, wait_rooms, wait_until, sign_in, own_page, TWO_FIRST, TWO_SECOND,
                     choose_dots, dots_button, expert, has_focus, mark, replaced, fresh, unhold, GUEST_PASSWORD, own_id, remove_role, remove_user)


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
        page.evaluate("themeState.custom = themeState.custom.filter((c) => c.name !== 'Shared'); storeCustomSchemes('Shared');")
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
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", armed=0, status=500, error="disk full", watch=watch)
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
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", watch=watch)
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
        self.pushes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/ui")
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
    api_call("PATCH", "api/v1/me/preferences/ui", {"readingSpeed": "slow"})  # as the answer says it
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
    hold(page, "**/api/v1/me/preferences/ui", "PATCH", held, sent)
    schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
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
    assert [[s["light"]["bg"] for s in p.post_data_json["schemes"].values()] for p in schemes] == [["#445566"]], "the newest colours, once"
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
    assert wait_held(page, saves, n=2), "the settings' save is out, and its copy sent as the page is hidden"
    for save in list(saves):
        released(page, save)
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
    refusal = Refusal(page, "**/api/v1/me/preferences/schemes", "PATCH", status=500, error="disk full", watch=watch)
    page.evaluate("""() => { Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
      document.dispatchEvent(new Event('visibilitychange')); }""")
    assert wait_held(page, refusal.sent), "the scheme sent as the page is hidden, and refused"
    answered(page, held=reads.held + saves)
    page.evaluate("() => { delete document.visibilityState; document.dispatchEvent(new Event('visibilitychange')); }")
    page.clock.run_for(2000)
    ok, got = settled(page, server_scheme_colours, lambda got: [n for n, _ in got] == [name])
    assert ok, f"the scheme sent again, on the server: {got}"
    assert len(schemes) == 2, f"sent once more: {len(schemes)}"
    assert wait_held(page, saves, n=2), "the settings' save is out, and its copy sent as the page is hidden"
    for save in list(saves):
        released(page, save)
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


# --- no save before the page has read who signed in (AP PageLeftovers, Block 10)

# The page signed in by the suite's key, its settings pushed once, the clock the test's.
AT_WORK = {"token": "first", "clock": True, "ready": "started"}


# Every save of a preference: the settings, the colour schemes and the notification rules.
ALL_SAVES = "**/api/v1/me/preferences/*"


FROST = "#notify-frost-value"
PAIRED = "#notify-rules .notify-row[data-kind=paired] input[type=checkbox]"


def clear_operator(token):
    """The operator's settings, colour schemes and notification rules removed, by a token of its own."""
    clear_user(token)
    api_call("DELETE", "api/v1/me/preferences/notify", token=token)


def who_is_held(page, user, password):
    """The sign-in card's password sign-in of user, the read of who it is
    held on its way, past the second a save waits: the held reads."""
    held, sent = [], []
    hold(page, "**/api/v1/me", "GET", held, sent)
    sign_in(page, user, password, wait=None)
    assert wait_held(page, held), "who is in, still out"
    return held


def closed_card(page):
    """The sign-in card closed by the page's own close, which no button of it does."""
    page.evaluate("() => { document.getElementById('login-dialog').close(); }")
    assert wait_until(page, "!loginPromise", 5), "the card is closed"


def another_requests_401(page):
    """A request of its own meets a 401, which opens the sign-in: a read
    other than of who is in, so that the page still knows its user."""
    Refusal(page, "**/api/v1/me?again=1", "GET")
    page.evaluate("() => { api('GET', 'api/v1/me?again=1').catch(() => {}); }")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"


def second_passed(page, held):
    """A save's second passed, and what it sends has gone."""
    page.clock.run_for(2000)
    answered(page, held=held)


# A rule of the next user's that is not the default.
THEIR_RULES = {"frost": {"on": True, "below_c": 3}}


def nothing_of_the_first(token, name, rules=False):
    """The server holds, for the next user, the settings it was given and no scheme or rule of the first's;
    with rules, the rule it was given (THEIR_RULES) and not the first's."""
    got = api_call("GET", "api/v1/me/preferences", token=token)
    assert got["ui"]["poll"] == 10, f"the next user's poll: {got['ui']}"
    assert [s["name"] for s in got["schemes"]["schemes"]] == [], f"and no scheme of {name}: {got['schemes']}"
    if rules:
        kept = got["notify"]
        assert kept["frost"]["below_c"] == 3 and not kept.get("device_stale", {}).get("on"), f"and their own rules: {kept}"
    else:
        assert "notify" not in got, f"and no rule: {got.get('notify')}"


@pytest.mark.parametrize("ending", ["read", "read-failed-first", "logged-out"])
def test_a_card_closed_before_who_signed_in_is_read_sends_nothing(new_context, case, watch, guard, ending):
    """A poll, a colour scheme and a notification rule held by the sign-in
    card, another user signed in on it and the card closed before the page
    has read who they are: nothing goes under their sign-in, not as the
    page is hidden either, and not where the page's own read of who is in
    then ends without a user. Once who they are is read, the first user's
    changes are dropped; a Log out meanwhile sends none of them (AP
    PageLeftovers, Block 10)."""
    name = f"Closed {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        notify_shown(page)
        pause_clock(page)
        flip_stale(page)
        page.evaluate("setSetting('poll', 41)")
        page.evaluate(SCHEME_STORED, [name, None])
        if ending == "read-failed-first":
            expire(page)  # the read of who is in meets the 401: closed, it ends with nobody known
        else:
            another_requests_401(page)
        saves, rules = sent_requests(page, "PATCH", ALL_SAVES), notify_puts(page)
        reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
        theirs = page.evaluate("state.token")
        server_holds_settings(True, token=theirs)
        closed_card(page)
        page.evaluate(HIDE_PAGE)
        second_passed(page, reads)
        assert not saves and not rules, f"nothing under the next user's sign-in: {[p.url for p in saves]}"
        if ending == "logged-out":
            page.evaluate("() => { logout(); }")
            assert wait_until(page, "!state.token", 5), "logged out"
            second_passed(page, reads)
            assert not saves and not rules, f"a Log out sends none of it: {[p.post_data_json for p in saves]}"
            return
        released(page, reads[0])
        assert wait_until(page, "!prefsSync.keys.size", 5), "the first user's changes are dropped"
        second_passed(page, [])
        assert not saves, f"and not sent: {[p.post_data_json for p in saves]}"
        nothing_of_the_first(theirs, name)
    finally:
        page.context.close()
        if theirs:
            for key in ("ui", "schemes", "notify"):
                api_call("DELETE", "api/v1/me/preferences/" + key, token=theirs)
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("ending", ["second-passed", "logged-out"])
def test_a_save_due_before_who_signed_in_is_read_waits_where_nobody_was_known(new_context, case, watch, guard, ending):
    """A poll, a colour scheme and a notification rule wait when the page
    knows nobody any more, and another user signs in: they come due before
    the page has read who that is, are not sent, and are dropped once that
    is read, the card then showing that user's rules; a Log out before the
    rule's second has passed sends it no more (AP PageLeftovers, Block 10)."""
    name = f"Nobody {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        notify_shown(page)
        pause_clock(page)
        flip_stale(page)
        page.evaluate("setSetting('poll', 41)")
        page.evaluate(SCHEME_STORED, [name, None])
        page.evaluate("() => { takeMe(null); }")  # as a read of who is in that failed leaves it
        expire(page)
        saves = sent_requests(page, "PATCH", ALL_SAVES)
        reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
        theirs = page.evaluate("state.token")
        server_holds_settings(True, token=theirs)
        api_call("PUT", "api/v1/me/preferences/notify", THEIR_RULES, token=theirs)
        second_passed(page, reads)
        assert not saves, f"nothing before who signed in is read: {[p.post_data_json for p in saves]}"
        released(page, reads[0])
        assert wait_until(page, "!!state.me && !!state.me.user && state.me.user.name === 'operator' && !prefsSync.keys.size", 10), \
            "the operator is in, and nothing waits"
        if ending == "logged-out":
            theirs = None  # the Log out ends that session: cleaned with a key of the operator's
            page.evaluate("() => { logout(); }")
            assert wait_until(page, "!state.token", 5), "logged out"
            assert not saves, f"a Log out sends none of it: {[p.post_data_json for p in saves]}"
            return
        second_passed(page, [])
        assert not saves, f"and not sent: {[p.post_data_json for p in saves]}"
        nothing_of_the_first(theirs, name, rules=True)
        assert wait_until(page, f"document.querySelector({FROST!r}).value === '3'", 5), "the card shows the operator's rules"
    finally:
        page.context.close()
        if ending == "logged-out":
            key, kid = operator_key()
            clear_operator(key)
            api_call("DELETE", f"api/v1/users/operator/tokens/{kid}")
        elif theirs:
            clear_operator(theirs)
        forget_rules()
        clear_preferences()


def test_a_rule_changed_where_nobody_was_known_is_saved_for_the_same_user(new_context, case, watch, guard):
    """A notification rule waits when the page knows nobody any more, and
    the same user signs in again: it is saved once the page has read who
    that is (AP PageLeftovers, Block 10)."""
    page = own_page(new_context, guard, watch, clock=True)
    page.goto(URL)
    token = None
    try:
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert start_pushed(page), "the page's start has pushed its settings"
        notify_shown(page)
        pause_clock(page)
        flip_stale(page)
        page.evaluate("() => { takeMe(null); }")
        expire(page)
        rules = notify_puts(page)
        reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
        token = page.evaluate("state.token")
        second_passed(page, reads)
        assert not rules, f"nothing before who signed in is read: {rules}"
        released(page, reads[0])
        page.clock.run_for(2000)
        ok, got = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=token).get("notify") or {},
                          lambda got: got.get("device_stale", {}).get("on") is True)
        assert ok, f"the operator's rule saved: {got}"
    finally:
        page.context.close()
        if token:
            for key in ("ui", "schemes", "notify"):
                api_call("DELETE", "api/v1/me/preferences/" + key, token=token)


def test_a_sign_in_during_a_log_outs_save_gets_none_of_the_rest(new_context, case, watch, guard):
    """A Log out sends the settings and then the colour schemes; another
    user signs in while the first save is out: the schemes do not go under
    that sign-in, and the page says they were not saved (AP PageLeftovers,
    Block 10)."""
    name = f"Out {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        pause_clock(page)
        page.evaluate("setSetting('poll', 41)")
        page.evaluate(SCHEME_STORED, [name, None])
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences/ui", "PATCH", held, sent)
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
        page.evaluate("() => { logout(); }")
        assert wait_held(page, held), "the Log out's first save is out"
        another_requests_401(page)
        who_is_held(page, "operator", OPERATOR_PASSWORD)
        theirs = page.evaluate("state.token")
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert wait_until(page, "!state.token", 5), "the Log out has gone on"
        said = "document.getElementById('message').textContent.includes(t('prefs.saveFailed', { error: t('api.notSent') }))"
        assert wait_until(page, said, 5), f"the page says they were not saved: {message_line(page)!r}"
        assert not schemes, f"the schemes are not sent under the next sign-in: {[p.post_data_json for p in schemes]}"
    finally:
        page.context.close()
        if theirs:
            for key in ("ui", "schemes", "notify"):
                api_call("DELETE", "api/v1/me/preferences/" + key, token=theirs)
        clear_preferences()


def test_a_log_out_says_a_rule_it_could_not_send(new_context, case, watch, guard):
    """A notification rule waits when the page knows nobody any more: a Log
    out sends nothing of it and says it was not saved (AP PageLeftovers,
    Block 10)."""
    page = own_page(new_context, guard, watch, **AT_WORK)
    try:
        notify_shown(page)
        pause_clock(page)
        flip_stale(page)
        page.evaluate("() => { takeMe(null); }")
        rules = notify_puts(page)
        page.evaluate("() => { logout(); }")
        said = "document.getElementById('message').textContent.includes(t('prefs.saveFailed', { error: t('api.notSent') }))"
        assert wait_until(page, said, 5), f"said not saved: {message_line(page)!r}"
        assert not rules, f"and not sent: {rules}"
    finally:
        page.context.close()
        forget_rules()
        clear_preferences()


def test_the_same_users_changes_are_saved_once_read_after_the_card_closed(new_context, case, watch, guard):
    """The same user signs in again and the card is closed before the page
    has read who it is: the held poll waits until then and is saved, and so
    is a later change (AP PageLeftovers, Block 10)."""
    page = own_page(new_context, guard, watch, clock=True)
    page.goto(URL)
    token = None
    try:
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert start_pushed(page), "the page's start has pushed its settings"
        pause_clock(page)
        page.evaluate("setSetting('poll', 41)")
        another_requests_401(page)
        saves = sent_requests(page, "PATCH", ALL_SAVES)
        reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
        token = page.evaluate("state.token")
        closed_card(page)
        second_passed(page, reads)
        assert not saves, f"nothing before who signed in is read: {[p.post_data_json for p in saves]}"
        released(page, reads[0])
        page.clock.run_for(2000)
        ui = lambda: (api_call("GET", "api/v1/me/preferences", token=token) or {}).get("ui") or {}
        ok, got = settled(page, ui, lambda got: got.get("poll") == 41)
        assert ok, f"the held poll saved: {got}"
        page.evaluate("setSetting('poll', 43)")
        page.clock.run_for(2000)
        ok, got = settled(page, ui, lambda got: got.get("poll") == 43)
        assert ok, f"a later change saved too: {got}"
    finally:
        page.context.close()
        if token:
            for key in ("ui", "schemes", "notify"):
                api_call("DELETE", "api/v1/me/preferences/" + key, token=token)


RULES_PREF = "**/api/v1/me/preferences/notify"


def late_answer(page, route, held, **answer):
    """The held write released, or fulfilled with answer, and what the page does with its answer done."""
    with page.expect_event("requestfinished", lambda request: request == route.request):
        released(page, route, **answer)
    page.clock.run_for(2000)
    answered(page, held=held)


def next_user_in(page, watch):
    """A read of who is in fails, the session then ends and the operator
    signs in on the card, all without a new session of the page; the
    operator's token, its poll and rules as it stored them taken."""
    watch.expected.append(("/api/v1/me", 401))
    page.evaluate("() => { takeMe(null); }")
    expire(page)
    reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
    token = page.evaluate("state.token")
    api_call("PATCH", "api/v1/me/preferences/notify", THEIR_RULES, token=token)
    api_call("PATCH", "api/v1/me/preferences/ui", {"poll": 15}, token=token)
    released(page, reads[0])
    theirs = f"state.settings.poll === 15 && document.querySelector({FROST!r}).value === '3'"
    assert wait_until(page, theirs, 10), "the operator's poll and rules"
    return token


@pytest.mark.parametrize("late", ["answered", "failed"])
def test_a_rules_save_answered_after_another_user_is_in_is_not_taken(new_context, case, watch, guard, late):
    """The first user's save of the rules is still out as another user is in
    without a new session: its late answer is not shown to them, and its
    late failure marks nothing for them to send."""
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        notify_shown(page)
        saves = []
        hold(page, RULES_PREF, "PATCH", saves, [])
        flip_stale(page)
        assert wait_held(page, saves), "the first user's save, still out"
        theirs = next_user_in(page, watch)
        if late == "failed":
            watch.expected.append(("/api/v1/me/preferences/notify", 500))
            late_answer(page, saves[0], saves, status=500, content_type="application/json", body='{"error": "disk full"}')
        else:
            late_answer(page, saves[0], saves)
        assert page.locator(FROST).input_value() == "3", "the operator's rules stay shown"
        assert not page.locator(STALE_ROW).is_checked(), "and no rule of the first user's"
        unhold(page, RULES_PREF, saves)
        sent = sent_requests(page, "PATCH", RULES_PREF)
        page.locator(PAIRED).evaluate("(i) => i.click()")
        assert wait_held(page, sent), "the operator's own change saved"
        assert [list(p.post_data_json) for p in sent] == [["paired"]], f"alone: {[p.post_data_json for p in sent]}"
        ok, rules = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=theirs)["notify"],
                            lambda r: r.get("paired", {}).get("on") is True)
        assert ok, f"the change saved: {rules}"
        assert rules["frost"]["below_c"] == 3 and not rules.get("device_stale", {}).get("on"), f"over their own: {rules}"
    finally:
        page.context.close()
        if theirs:
            clear_operator(theirs)
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("what", ["setting", "scheme"])
def test_a_push_at_leaving_answered_after_another_user_is_in_is_not_taken(new_context, case, watch, guard, what):
    """The first user's push at leaving is still out as another user is in
    without a new session: its late answer is not taken into their page."""
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    name = f"First {case.width}-{case.lang}"
    try:
        saves = []
        pref = f"**/api/v1/me/preferences/{'ui' if what == 'setting' else 'schemes'}"
        hold(page, pref, "PATCH", saves, [])
        if what == "setting":
            page.evaluate("setSetting('poll', 41)")
        else:
            page.evaluate("(n) => { const d = schemeById('massimo'); putCustomScheme(n, d.light, d.dark); }", name)
        page.evaluate(HIDE_PAGE)
        assert wait_held(page, saves), "the push at leaving, still out"
        notify_shown(page)
        theirs = next_user_in(page, watch)
        held = "[state.settings.poll, themeState.custom.map((c) => c.name)]"
        before = page.evaluate(held)
        for save in list(saves):
            late_answer(page, save, saves)
        assert page.evaluate(held) == before and before[0] == 15 and name not in before[1], \
            f"the operator's page stays: {before} then {page.evaluate(held)}"
    finally:
        page.context.close()
        if theirs:
            clear_operator(theirs)
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("first,read", [("rule-waits", "answered"), ("none-waits", "answered"), ("rule-waits", "failed"), ("none-waits", "late")])
def test_the_next_users_rules_are_not_written_over(new_context, case, watch, guard, first, read):
    """Another user signs in where the page knew nobody, the first user's
    rules shown, one of them waiting or none: once that user is read, the
    card is off until their rules are, also where that read fails, and a
    change then goes over their own rules; a read of the first user's that
    answers late is dropped (AP PageLeftovers, Block 10)."""
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        notify_shown(page)
        pause_clock(page)
        if first == "rule-waits":
            flip_stale(page)
        old, asked = [], []
        if read == "late":
            api_call("PUT", "api/v1/me/preferences/notify", {"frost": {"on": True, "below_c": 9}})
            hold(page, "**/api/v1/me/preferences", "GET", old, asked)
            page.evaluate("() => { MassimoParts.pages.showView('me'); }")  # shown again, read again
            assert wait_held(page, old), "the first user's rules asked for, still out"
        page.evaluate("() => { takeMe(null); }")
        expire(page)
        reads = who_is_held(page, "operator", OPERATOR_PASSWORD)
        theirs = page.evaluate("state.token")
        api_call("PUT", "api/v1/me/preferences/notify", THEIR_RULES, token=theirs)
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences", "GET", held, sent)
        released(page, reads[0])
        assert wait_held(page, held, n=2), "the page's settings and the rules asked for, still out"
        paired = page.locator(PAIRED)
        assert paired.is_disabled(), "the card is off while the operator's rules are out"
        if read == "failed":
            watch.expected.append(("/api/v1/me/preferences", 500))
            for route in held:
                released(page, route, status=500, content_type="application/json", body='{"error": "disk full"}')
            assert wait_until(page, "document.getElementById('notify-rules').closest('section, main').innerText.includes('disk full')", 5), \
                "the card says the read failed"
            assert paired.is_disabled(), "and stays off"
            return
        for route in held:
            released(page, route)
        assert wait_until(page, f"document.querySelector({FROST!r}).value === '3'", 5), "the operator's rules"
        if old:
            released(page, old[0])  # the first user's read, answered last
            assert page.locator(FROST).input_value() == "3", "the first user's late answer is not taken"
        paired.evaluate("(i) => i.click()")
        page.clock.run_for(2000)
        got = lambda: api_call("GET", "api/v1/me/preferences", token=theirs)["notify"]
        ok, rules = settled(page, got, lambda r: r.get("paired", {}).get("on") is True)
        assert ok, f"the change saved: {rules}"
        assert rules["frost"]["below_c"] == 3 and not rules.get("device_stale", {}).get("on"), f"over the operator's own rules: {rules}"
    finally:
        page.context.close()
        if theirs:
            clear_operator(theirs)
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("who", ["another", "the-same"])
def test_the_line_of_an_unsent_rule_is_its_users(new_context, case, watch, guard, who):
    """The operator changed a setting earlier; the owner then changes only a
    notification rule, which a Log out cannot send, and reads so. The line
    goes once the operator is in, and stays for the owner (AP PageLeftovers,
    Block 10)."""
    server_holds_settings(True)  # the owner's sign-in then pushes nothing of its own
    page = own_page(new_context, guard, watch, clock=True)
    page.goto(URL)
    said = "document.getElementById('message').textContent.includes(t('prefs.saveFailed', { error: t('api.notSent') }))"
    try:
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert start_pushed(page), "the page's start has pushed its settings"
        page.evaluate("setSetting('poll', 41)")
        page.clock.run_for(2000)
        assert start_pushed(page), "the operator's change saved"
        sign_out(page)
        sign_in(page, key=True)
        notify_shown(page)
        pause_clock(page)
        flip_stale(page)
        page.evaluate("() => { takeMe(null); }")
        page.evaluate("() => { logout(); }")
        assert wait_until(page, said, 5), f"said not saved: {message_line(page)!r}"
        page.clock.resume()
        if who == "the-same":
            sign_in(page, key=True, wait="started")
            assert page.evaluate(said), "the owner still reads it"
        else:
            sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
            assert wait_until(page, f"!({said})", 5), f"the operator does not read of the owner's change: {message_line(page)!r}"
    finally:
        page.context.close()
        key, kid = operator_key()
        clear_operator(key)
        api_call("DELETE", f"api/v1/users/operator/tokens/{kid}")
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("who", ["the-same", "another"])
def test_the_card_comes_on_after_its_first_read_met_nobody(new_context, case, watch, guard, who):
    """The card's first read is out as the page comes to know nobody. It
    answers then and the same user signs in, or another signs in before it
    answers: the card comes on, with the rules of who is in (AP
    PageLeftovers, Block 10)."""
    api_call("PUT", "api/v1/me/preferences/notify", {"frost": {"on": True, "below_c": 9}})
    page = own_page(new_context, guard, watch, **AT_WORK)
    theirs = None
    try:
        first = []

        def hold_the_first(route):
            if first or route.request.method != "GET":
                route.continue_()
                return
            first.append(route)
        safe_route(page, "**/api/v1/me/preferences", hold_the_first)
        page.evaluate("() => { MassimoParts.pages.showView('me'); }")
        assert wait_held(page, first), "the rules asked for, still out"
        page.evaluate("() => { takeMe(null); }")
        if who == "the-same":
            released(page, first[0])
        expire(page)
        if who == "the-same":
            sign_in(page, key=True, wait="started")
        else:
            sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
            theirs = page.evaluate("state.token")
            api_call("PUT", "api/v1/me/preferences/notify", THEIR_RULES, token=theirs)
            released(page, first[0])
        below = "9" if who == "the-same" else "3"
        assert wait_until(page, f"document.querySelector({FROST!r}).value === '{below}'", 5), "the rules of who is in"
        assert page.locator(PAIRED).is_enabled(), "the card is on"
    finally:
        page.context.close()
        if theirs:
            clear_operator(theirs)
        forget_rules()
        clear_preferences()


# --- the order of the cards (AP HomePage v1.1, Block 7)


def rows(page):
    return page.locator(".order-list li").evaluate_all("(li) => li.map((x) => x.dataset.cube)")


def test_an_order_set_in_one_browser_shows_in_another(page, new_context, case, cubes):
    """My settings lists the cards with Move up and Move down; the order is
    in the user's ui preference, which a fresh browser takes; "only on this
    device" keeps one of this browser's own."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the owner's settings follow the owner"
    assert start_pushed(page), "what the page's start sends has been sent"
    show_view(page, "prefs")
    assert rows(page) == [TWO_FIRST, TWO_SECOND]
    first = page.locator(f".order-list li[data-cube='{TWO_FIRST}']")
    second = page.locator(f".order-list li[data-cube='{TWO_SECOND}']")
    assert first.locator(".order-up").is_disabled() and second.locator(".order-down").is_disabled(), "off at the ends"
    assert second.locator(".order-up").get_attribute("aria-label") == page.evaluate("t('order.upFor', {name: 'Second'})")
    second.locator(".order-up").click()
    assert rows(page) == [TWO_SECOND, TWO_FIRST]
    assert has_focus(page, f".order-list li[data-cube='{TWO_SECOND}'] .order-down", 5), "the focus stays with the row, on the button that is on"
    assert page.locator(".order-group .order-moved").inner_text() == page.evaluate("t('order.moved', {name: 'Second', n: 1, total: 2})")
    ui = wait_server(page, lambda ui: ui.get("order") == [TWO_SECOND, TWO_FIRST])
    assert ui["order"] == [TWO_SECOND, TWO_FIRST], "on the server"
    pushes_done(page)  # the server has it before the page has taken its push's answer
    assert page.evaluate("settingChanges()") == {}, "nothing held as changed once the server has it"

    other = new_context()  # several cards start closed: no room tile to wait for, so not fresh()
    other.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    other = other.new_page()
    other.goto(URL)
    wait_rooms(other, selector=".cube-card", state="attached")
    assert wait_until(other, f"document.querySelector('#rooms .cube-card').dataset.cube === '{TWO_SECOND}'", 10), "a fresh browser takes it"
    assert start_pushed(other), "the fresh browser knows what the server holds"
    assert other.evaluate("[state.settings.order, prefsSync.held.ui.order]") == [[TWO_SECOND, TWO_FIRST]] * 2, "shows it and holds it"
    other.context.close()

    page.locator("input[data-device-only=order]").check(force=True)
    first.locator(".order-up").click()
    assert rows(page) == [TWO_FIRST, TWO_SECOND]
    assert json.loads(page.evaluate("localStorage.getItem('massimo.device')"))["order"] == [TWO_FIRST, TWO_SECOND]
    assert page.evaluate("prefsSync.timer === null && prefsSync.keys.size === 0"), "no write of the settings waits for the server"
    assert api_call("GET", "api/v1/me/preferences")["ui"]["order"] == [TWO_SECOND, TWO_FIRST], "the user's order stays"
    page.locator("input[data-device-only=order]").uncheck(force=True)
    assert wait_until(page, "document.querySelector('.order-list li').dataset.cube === " + json.dumps(TWO_SECOND), 5), "the user's applies again"


def test_a_refused_push_of_the_order_is_taken_back(page, watch, cubes):
    """A push of the order that meets a 401 goes back to what holds."""
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5)
    assert wait_server(page, lambda ui: ui.get("poll") == 10), "the first page hands its settings to the server"
    show_view(page, "prefs")
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", watch=watch)
    pause_clock(page)
    page.locator(f".order-list li[data-cube='{TWO_SECOND}'] .order-up").click()
    page.clock.run_for(1100)
    assert wait_until(page, "state.settings.order.length === 0", 5), f"taken back: {refusal.sent}"
    page.clock.resume()
    assert wait_until(page, f"document.querySelector('.order-list li').dataset.cube === '{TWO_FIRST}'", 5)


def test_a_user_without_preferences_keeps_the_order_in_the_browser(new_context, case, watch, guard, cubes, after_pages):
    """A user who reads the Cubes and has no preferences on the server (a
    role of the test's own: a guest reads no Cube)."""
    clear_preferences()
    name, role = "rdr-" + own_id()[:12], "reader-" + own_id()[:8]
    api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read"]})
    api_call("POST", "api/v1/users", {"name": name, "role": role, "password": GUEST_PASSWORD})
    after_pages(lambda: (remove_user(name), remove_role(role)))
    page = own_page(new_context, guard, watch)
    writes = []
    page.on("request", lambda r: writes.append(r.url) if r.method != "GET" and "/me/preferences" in r.url else None)
    page.goto(URL)
    sign_in(page, name, GUEST_PASSWORD, wait=None)
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"document.querySelectorAll('.cube-card').length === 2", 10)
    head = page.locator(f".cube-card[data-cube='{TWO_SECOND}'] .cube-card-head")
    dots_button(head).click()
    head.locator(".card-up").click()
    assert wait_until(page, f"localStorage.getItem('massimo.order') === JSON.stringify(['{TWO_SECOND}', '{TWO_FIRST}'])", 5), "in the browser"
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{TWO_SECOND}'", 10), "and after a reload"
    assert page.evaluate("prefsSync.timer === null && prefsSync.keys.size === 0") and not writes, writes
    head = page.locator(f".cube-card[data-cube='{TWO_SECOND}'] .cube-card-head")
    dots_button(head).click()
    head.locator(".card-down").click()
    assert wait_until(page, "document.querySelector('#rooms .order-moved').textContent !== ''", 5), "the move is said"
    sign_out(page)
    sign_in(page, name, GUEST_PASSWORD, wait=None)
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, "document.querySelectorAll('.cube-card').length === 2", 10)
    assert page.locator("#rooms .order-moved").text_content() == "", "nothing of the last sign-in is said, a Cube's name neither"


def test_an_order_on_the_server_that_is_none_is_passed_over(page, cubes):
    """A preference written by another client: only a list of serials is
    taken, one of each; the other settings of the same document apply."""
    assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page's own settings are there first"
    page.evaluate(f"setSetting('order', ['{TWO_SECOND}', '{TWO_FIRST}'])")
    assert wait_server(page, lambda ui: ui.get("order") == [TWO_SECOND, TWO_FIRST])
    held = api_call("GET", "api/v1/me/preferences")["ui"]
    for poll, wrong in enumerate(("text", {"a": 1}, [1, 2], ["", TWO_FIRST], None), start=20):
        api_call("PUT", "api/v1/me/preferences/ui", dict(held, poll=poll, order=wrong))
        page.evaluate("loadPreferences()")
        assert wait_until(page, f"state.settings.poll === {poll}", 5), "read"
        assert page.evaluate("state.settings.order") == [TWO_SECOND, TWO_FIRST], f"{wrong!r} is no order"
        assert shown_order(page) == [TWO_SECOND, TWO_FIRST]
    api_call("PUT", "api/v1/me/preferences/ui", dict(held, order=[TWO_FIRST, TWO_SECOND, TWO_FIRST]))
    page.evaluate("loadPreferences()")
    assert wait_until(page, f"JSON.stringify(state.settings.order) === JSON.stringify(['{TWO_FIRST}', '{TWO_SECOND}'])", 5), "each once"


# What the browser keeps of a user's settings, colour schemes and held changes, and what the page shows of them.
KEPT = """() => ({ poll: state.settings.poll, theme: state.settings.theme, clock: state.settings.clock,
  schemes: themeState.custom.map((c) => c.name), stored: localStorage.getItem('massimo.schemes'),
  storedTheme: localStorage.getItem('massimo.theme'), storedPoll: localStorage.getItem('massimo.poll'),
  storedOrder: localStorage.getItem('massimo.order'),
  held: localStorage.getItem('massimo.held') })"""


@pytest.mark.parametrize("way,who", [("read-failed", "another"), ("reload", "another"), ("other-tab", "another"),
                                     ("log-out", "another"), ("tab-first", "another"), ("read-failed", "guest"), ("read-failed", "the-same"),
                                     ("reload", "the-same"), ("other-tab", "the-same")])
def test_the_browsers_settings_are_their_users(new_context, case, watch, guard, way, who):
    """The operator's theme, poll and colour scheme are in the browser as
    the page comes to know nobody: a read of who is in fails, the page is
    reloaded or another tab loaded once the session has ended, or Log out
    is pressed with nobody known. Another who then signs in, in another tab
    first too, the owner or
    a guest, gets none of them, from the first drawing on, and the owner's
    server none either; the operator's own return keeps them, the change
    still waiting too."""
    name = f"Whose {case.width}-{case.lang}"
    op, op_id = operator_key()
    clear_user(op)
    clear_preferences()
    page = own_page(new_context, guard, watch)
    try:
        page.goto(URL)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert start_pushed(page), "the page's start has pushed its settings"
        page.evaluate("() => { setSetting('theme', 'dark'); setSetting('poll', 41); applySettings(); }")
        page.evaluate(SCHEME_STORED, [name, None])
        page.evaluate("(serial) => { setSetting('order', [serial]); }", TWO_FIRST)
        ok, got = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=op),
                          lambda got: got.get("ui", {}).get("order") == [TWO_FIRST] and got.get("ui", {}).get("poll") == 41 and len(got.get("schemes", {}).get("schemes") or []) == 1)
        assert ok, f"the operator's on the server: {got}"
        watch.expected += [("/api/v1/me", 401), ("/api/v1/logout", 401)]
        tab = page
        if way in ("read-failed", "log-out"):
            if who == "the-same":
                page.evaluate("() => { setSetting('poll', 43); }")  # waits: nobody is known when it comes due
            page.evaluate("() => { takeMe(null); }")
            if way == "read-failed":
                expire(page)
            else:
                page.evaluate("() => { logout(); }")
        elif way == "tab-first":
            page.evaluate("() => { takeMe(null); }")
            second_tab(page, watch, key=True)
            sees_owner(page, "owner")
            expire(page)
        else:
            page.evaluate("() => { localStorage.setItem('massimo.token', 'expired-session'); }")
            if way == "other-tab":
                tab = page.context.new_page()
                tab.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
                tab.goto(URL)
            else:
                page.reload()
        assert wait_until(tab, DIALOG_OPEN, 10), "the sign-in asked for"
        if who == "the-same":
            sign_in(tab, "operator", OPERATOR_PASSWORD, wait="started")
            waited = 43 if way == "read-failed" else 41
            want = f"state.settings.poll === {waited} && state.settings.theme === 'dark' && themeState.custom.length === 1"
            assert wait_until(tab, want, 10), f"the operator's own stay: {tab.evaluate(KEPT)}"
            ok, got = settled(tab, lambda: api_call("GET", "api/v1/me/preferences", token=op),
                              lambda got: got["ui"]["poll"] == waited)
            assert ok and got["ui"]["theme"] == "dark", f"and on the server: {got}"
            assert [s["name"] for s in got["schemes"]["schemes"]] == [name], f"the scheme too: {got}"
            return
        reads = []
        hold(tab, "**/api/v1/me/preferences", "GET", reads, [])
        if who == "guest":
            sign_in(tab, "guest1", "visit-pass", wait=None)
        else:
            sign_in(tab, key=True, wait=None)
        if who == "another":
            assert wait_held(tab, reads), "the next user's settings asked for, still out"
        else:
            assert wait_until(tab, "!!state.me && !!state.me.user && state.me.user.name === 'guest1'", 10), "the guest is in"
        seen = tab.evaluate(KEPT)
        nothing = {"poll": 10, "theme": "system", "clock": "browser", "schemes": [], "stored": None,
                   "storedTheme": None, "storedPoll": None, "storedOrder": None, "held": None}
        assert {**seen, "storedPoll": None if seen["storedPoll"] == "10" else seen["storedPoll"]} == nothing, \
            f"nothing of the operator's before the read is through: {seen}"
        unhold(tab, "**/api/v1/me/preferences", reads)
        if who == "another":
            ok, got = settled(tab, lambda: api_call("GET", "api/v1/me/preferences"), lambda got: "ui" in got)
            assert ok, f"the browser's handed over: {got}"
            assert got["ui"]["poll"] == 10 and got["ui"]["theme"] == "system", f"the defaults, not the operator's: {got}"
            assert not (got.get("schemes") or {}).get("schemes"), f"and no scheme: {got}"
            assert "notify" not in got, f"and no rule: {got}"
            assert tab.evaluate(KEPT)["schemes"] == [], "nor on the page"
    finally:
        page.context.close()
        clear_operator(op)
        api_call("DELETE", f"api/v1/users/operator/tokens/{op_id}")
        clear_preferences()


# What the browser keeps under its owner's name: the name, the mode, the colour schemes and the order of the cards.
STORED = """[localStorage.getItem('massimo.settings.owner'), localStorage.getItem('massimo.theme'),
  JSON.parse(localStorage.getItem('massimo.schemes') || '[]').map((s) => s.name), localStorage.getItem('massimo.order')]"""


def second_tab(page, watch, user=None, password=None, pushed=True, **how):
    """Another tab of the page's browser with someone else signed in on it, the page's own session left as it is."""
    tab = page.context.new_page()
    tab.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    tab.add_init_script("if (!sessionStorage.getItem('ui-test-tab')) {"
                        " sessionStorage.setItem('ui-test-tab', '1'); localStorage.setItem('massimo.token', 'expired-session'); }")
    watch.expected += [("/api/v1/me", 401)]
    tab.goto(URL)
    sign_in(tab, user, password, **{"wait": "started", **how})
    assert not pushed or start_pushed(tab), "the tab's start is through"  # a guest's pushes nothing
    return tab


def sees_owner(page, name):
    """Waits until a tab sees the name another tab wrote, which the browser passes on a moment later."""
    assert wait_until(page, f"localStorage.getItem('massimo.settings.owner') === 'user:{name}'", 5), f"the browser holds {name}'s"


def ui_of(page, token, **want):
    """Waits until the server's settings of a token's user are those of want."""
    ok, got = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=token),
                      lambda got: all(got.get("ui", {}).get(k) == v for k, v in want.items()))
    assert ok, f"the server has {want}: {got.get('ui')}"
    pushes_done(page)  # the answer written into the browser before another tab acts
    return got


@pytest.fixture
def two_users(new_context, case, watch, guard):
    """A page, the operator's key, the operator's settings (dark) and the owner's (light) on the server."""
    op, op_id = operator_key()
    server_holds_settings(True, token=op, theme="dark", poll=41)
    server_holds_settings(True, theme="light", poll=20)
    page = own_page(new_context, guard, watch)
    try:
        page.goto(URL)
        yield page, op
    finally:
        page.context.close()
        clear_operator(op)
        api_call("DELETE", f"api/v1/users/operator/tokens/{op_id}")
        clear_preferences()


def test_two_tabs_of_two_users_keep_to_their_own(two_users, watch):
    """The operator in one tab, the owner signed in in another: each tab
    reads who is in and keeps its own user's settings, and each change,
    each answer and each read of the settings leaves the browser holding
    that user's alone, under their name, and the server each user's own."""
    page, op = two_users
    sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
    assert start_pushed(page)
    page.evaluate(SCHEME_STORED, ["Operators", None])
    page.evaluate("(serial) => { setSetting('order', [serial]); }", TWO_FIRST)
    ui_of(page, op, theme="dark", order=[TWO_FIRST])
    tab = second_tab(page, watch, key=True)
    tab.evaluate(SCHEME_STORED, ["Owners", None])
    tab.evaluate("(serial) => { setSetting('order', [serial]); }", TWO_SECOND)
    ui_of(tab, None, order=[TWO_SECOND])
    sees_owner(page, "owner")
    held = "[state.settings.theme, themeState.custom.map((c) => c.name)]"
    ordered, their_order = json.dumps([TWO_FIRST], separators=(",", ":")), json.dumps([TWO_SECOND], separators=(",", ":"))
    mine, theirs = ["user:operator", "dark", ["Operators"], ordered], ["dark", ["Operators"]]
    owner = tab.evaluate(STORED)
    assert owner[1:] == ["light", ["Owners"], their_order] and owner[0] != mine[0], f"the owner's in the browser: {owner}"
    for p in (page, tab):
        p.evaluate("() => loadMe()")
    assert page.evaluate(held) == theirs, "the operator's page keeps the operator's"
    assert tab.evaluate(held) == ["light", ["Owners"]] and tab.evaluate(STORED) == owner, "and the browser the owner's"

    sees_owner(page, "owner")
    now = page.evaluate(f"() => {{ setSetting('poll', 42); return {STORED}; }}")
    assert now == mine, f"a setting changed: {now}"
    ui_of(page, op, poll=42, theme="dark")
    sees_owner(tab, "operator")
    now = tab.evaluate(f"() => {{ setSetting('poll', 21); return {STORED}; }}")
    assert now == owner, f"and the other tab's: {now}"
    ui_of(tab, None, poll=21, theme="light")
    sees_owner(page, "owner")
    now = page.evaluate(f"() => {{ const d = schemeById('massimo'); putCustomScheme('Second', d.light, d.dark); return {STORED}; }}")
    assert now == ["user:operator", "dark", ["Operators", "Second"], ordered], f"a scheme made: {now}"
    ok, got = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=op),
                      lambda got: len(got["schemes"]["schemes"]) == 2)
    assert ok, f"saved: {got['schemes']}"
    pushes_done(page)

    saves = []
    hold(page, "**/api/v1/me/preferences/ui", "PATCH", saves, [])
    page.evaluate("() => { setSetting('poll', 43); }")
    assert wait_held(page, saves), "the operator's save, still out"
    sees_owner(tab, "operator")
    tab.evaluate("() => { setSetting('poll', 22); }")
    sees_owner(page, "owner")
    released(page, saves[0])
    sees_owner(page, "operator")  # its answer is theirs
    assert page.evaluate(STORED)[1] == "dark"
    sees_owner(tab, "operator")
    tab.evaluate("() => { setSetting('poll', 23); }")
    sees_owner(page, "owner")
    page.evaluate("() => loadPreferences()")
    assert page.evaluate(STORED) == ["user:operator", "dark", ["Operators", "Second"], ordered], "and so is a read"
    assert page.evaluate(held) == ["dark", ["Operators", "Second"]]
    ui_of(tab, None, poll=23, theme="light")
    ui_of(page, op, poll=43, theme="dark")
    assert [s["name"] for s in api_call("GET", "api/v1/me/preferences")["schemes"]["schemes"]] == ["Owners"]


@pytest.mark.parametrize("how", ["same-page", "reload"])
def test_a_held_change_is_sent_with_its_own_value_alone(two_users, watch, how):
    """The owner's poll is held by the sign-in card, also over a reload: it
    is sent after the owner's sign-in. What another tab's user wrote into
    the browser meanwhile is not sent as the owner's change."""
    page, op = two_users
    sign_in(page, key=True, wait="started")
    assert start_pushed(page)
    tab = second_tab(page, watch, "operator", OPERATOR_PASSWORD) if how == "same-page" else None
    watch.expected += [("/api/v1/me", 401)]
    page.evaluate("() => { setSetting('poll', 21); setToken('expired-session'); loadMe(); }")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"
    if tab:
        sees_owner(tab, "owner")
        tab.evaluate("() => { setSetting('clock', 'cube'); }")
        ui_of(tab, op, clock="cube")
    else:
        page.reload()
        assert wait_until(page, DIALOG_OPEN, 10), "asked for again"
    sign_in(page, key=True, wait="started")
    ui_of(page, None, poll=21, theme="light", clock="browser")


@pytest.mark.parametrize("who", ["guest", "nothing-on-the-server"])
def test_what_is_chosen_on_the_card_after_a_sign_out_stays(two_users, who):
    """A language and a mode chosen on the sign-in card after the operator
    signed out are the next one's: a guest's, and the owner's where the
    server holds none of theirs, which takes them."""
    page, _ = two_users
    clear_preferences()
    sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
    assert start_pushed(page)
    sign_out(page)
    assert wait_until(page, DIALOG_OPEN, 5), "signed out"
    page.evaluate("() => { setSetting('lang', 'fr'); setSetting('theme', 'dark'); applySettings(); }")
    if who == "guest":
        sign_in(page, "guest1", "visit-pass", wait="scoped")
    else:
        sign_in(page, key=True, wait="started")
        ui_of(page, None, lang="fr", theme="dark")
    assert page.evaluate("[state.settings.lang, state.settings.theme]") == ["fr", "dark"]


def test_what_another_tab_wrote_after_a_sign_out_is_not_handed_over(two_users, watch):
    """The owner signs out of a tab and the operator signs in in another:
    the owner's next sign-in in the first, on a server that holds nothing of
    theirs, gets none of the operator's."""
    page, _ = two_users
    sign_in(page, key=True, wait="started")
    assert start_pushed(page)
    sign_out(page)
    assert wait_until(page, DIALOG_OPEN, 5), "signed out"
    second_tab(page, watch, "operator", OPERATOR_PASSWORD)
    sees_owner(page, "operator")
    clear_preferences()
    reads = []
    hold(page, "**/api/v1/me/preferences", "GET", reads, [])
    sign_in(page, key=True, wait=None)
    assert wait_held(page, reads), "the owner's settings asked for, still out"
    assert page.evaluate(STORED) == ["user:owner", None, [], None], "nothing of the operator's before the read is through"
    unhold(page, "**/api/v1/me/preferences", reads)
    ui_of(page, None, theme="system", poll=10)


@pytest.mark.parametrize("what", ["setting", "scheme"])
def test_what_another_tab_of_the_user_stored_is_not_sent_with_a_held_change(two_users, watch, what):
    """Another tab of the same user stores a clock, set back elsewhere since,
    or a colour scheme. This tab's own change, a poll or a scheme, waits as
    its session ends and the same user signs in: it alone is sent, and the
    other tab's clock is not brought back nor its scheme deleted."""
    page, _ = two_users
    if what == "scheme":
        api_call("DELETE", "api/v1/me/preferences/schemes")  # no list: the browser's is what holds
    sign_in(page, key=True, wait="started")
    assert start_pushed(page)
    tab = second_tab(page, watch, key=True)
    stored = lambda: (api_call("GET", "api/v1/me/preferences").get("schemes") or {}).get("schemes") or []
    if what == "setting":
        tab.evaluate("() => { setSetting('clock', 'cube'); }")
        ui_of(tab, None, clock="cube")
        api_call("PATCH", "api/v1/me/preferences/ui", {"clock": "browser"})  # set back elsewhere
        assert wait_until(page, "localStorage.getItem('massimo.clock') === 'cube'", 5), "the tab's value in the browser"
        change = "setSetting('poll', 21);"
    else:
        tab.evaluate(SCHEME_STORED, ["Theirs", None])
        ok, got = settled(tab, stored, lambda got: [s["name"] for s in got] == ["Theirs"])
        assert ok, f"the tab's scheme saved: {got}"
        pushes_done(tab)
        assert wait_until(page, "(localStorage.getItem('massimo.schemes') || '').includes('Theirs')", 5), "in the browser"
        change = "const d = schemeById('massimo'); putCustomScheme('Mine', d.light, d.dark);"
    watch.expected += [("/api/v1/me", 401)]
    page.evaluate(f"() => {{ {change} setToken('expired-session'); loadMe(); }}")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"
    sign_in(page, key=True, wait="started")
    pushes_done(page)
    if what == "setting":
        ui_of(page, None, poll=21, clock="browser")
    else:
        ok, got = settled(page, stored, lambda got: "Mine" in [s["name"] for s in got])
        assert ok and sorted(s["name"] for s in got) == ["Mine", "Theirs"], f"both on the server: {got}"


@pytest.mark.parametrize("what", ["setting", "scheme"])
def test_a_baseline_taken_after_another_tab_wrote_is_the_users_own(two_users, watch, what):
    """The operator's read of the settings fails and the server holds no
    settings of theirs; the owner signs in in another tab and changes theirs.
    A change of the operator's then hands over none of the owner's, and a
    scheme made as the session ends is sent after the sign-in, to a server
    that holds a list of theirs."""
    page, op = two_users
    clear_user(op)
    if what == "scheme":
        api_call("PUT", "api/v1/me/preferences/schemes", {"format": "massimo-schemes/1", "schemes": []}, token=op)
    failing = [True]
    safe_route(page, "**/api/v1/me/preferences", lambda route: route.fulfill(
        status=500, content_type="application/json", body='{"error": "disk full"}') if failing else route.fallback())
    watch.expected += [("/api/v1/me/preferences", 500)]
    sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
    tab = second_tab(page, watch, key=True)
    tab.evaluate("() => { setSetting('poll', 20); setSetting('theme', 'dark'); }")
    ui_of(tab, None, poll=20, theme="dark")
    sees_owner(page, "owner")
    assert wait_until(page, "localStorage.getItem('massimo.theme') === 'dark'", 5), "the owner's in the browser"
    failing.clear()
    if what == "setting":
        page.evaluate("() => { setSetting('clock', 'cube'); }")
        ui_of(page, op, clock="cube", poll=10, theme="system")
    else:
        watch.expected += [("/api/v1/me", 401)]
        page.evaluate("() => { const d = schemeById('massimo'); putCustomScheme('Mine', d.light, d.dark);"
                      " setToken('expired-session'); loadMe(); }")
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"
        sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
        ok, got = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=op),
                          lambda got: [s["name"] for s in (got.get("schemes") or {}).get("schemes") or []] == ["Mine"])
        assert ok, f"the scheme sent: {got.get('schemes')}"
        assert got["ui"]["poll"] == 10 and got["ui"]["theme"] == "system", f"and none of the owner's: {got['ui']}"


def test_a_change_a_read_handed_on_goes_as_the_second_card_is_dismissed(two_users, watch):
    """A poll held by the sign-in card, the read after the sign-in still out
    as a second card opens, which the read's answer leaves the poll to: the
    card dismissed with a session held, it is sent, and once."""
    page, _ = two_users
    sign_in(page, key=True, wait="started")
    assert start_pushed(page)
    token = page.evaluate("state.token")
    watch.expected += [("/api/v1/me", 401)]
    page.evaluate("() => { setSetting('poll', 21); setToken('expired-session'); loadMe(); }")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"
    saves = sent_requests(page, "PATCH", "**/api/v1/me/preferences/ui")
    reads = []
    hold(page, "**/api/v1/me/preferences", "GET", reads, [])
    sign_in(page, key=True, wait=None)
    assert wait_held(page, reads), "the sign-in's read, still out"
    expire(page)
    released(page, reads[0])
    unhold(page, "**/api/v1/me/preferences", [])
    assert not saves, "nothing while the second card is open"
    page.evaluate("(t) => { setToken(t); loginPromise.ask.dismiss(); loadMe(); }", token)
    ui_of(page, None, poll=21)
    assert [r.post_data_json for r in saves] == [{"poll": 21}], f"once: {[r.post_data_json for r in saves]}"


# --- the other tabs of the browser -------------------------------------------

# Run in a tab after its own listeners were added: window.turned is true once
# the page's wait for further writes (followOtherTabs of app.js) is over.
AFTER_THE_TAKE = """() => {
  let timer = null;
  window.turned = false;
  addEventListener('storage', () => {
    clearTimeout(timer);
    window.turned = false;
    timer = setTimeout(() => { window.turned = true; }, 100);
  });
}"""


# Nothing of the tab's settings waits to be sent or is out, whose answer
# would write the server's over what a test stores itself.
SENT = "!prefsSync.keys.size && !['ui', 'schemes'].some((k) => prefsSync.sending[k].length)"


def tab_beside(page, watch, rooms=".room"):
    """A second tab of page's browser, started, the writes of its own of the
    settings noted in the list returned beside it."""
    other = page.context.new_page()
    report_to(other, watch.problems)
    other.goto(URL)
    wait_rooms(other, selector=rooms, state="attached")
    answered(other)
    writes = []
    other.on("request", lambda r: writes.append(f"{r.method} {r.url}") if r.method != "GET" and "/me/preferences" in r.url else None)
    other.evaluate(AFTER_THE_TAKE)
    return other, writes


def taken_over(other):
    assert wait_until(other, "window.turned", 5), "the other tab's writes have come and been judged"


def test_the_other_tabs_show_a_change_at_once(page, watch, case):
    """A setting, the language, a colour scheme and a value kept on this
    device only, changed in one tab, show in a second one, which sends and
    writes nothing and keeps the field being typed in; keys written together
    are applied once."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, writes = tab_beside(page, watch)
    show_view(other, "prefs")
    poll = other.locator("#poll-input")
    poll.fill("77")  # typed, not committed: the focus stays
    page.evaluate("() => { window.heard = []; addEventListener('storage', (e) => heard.push(e.key)); }")

    show_view(page, "prefs")
    page.locator("#lang-select").select_option("fr")
    assert wait_until(other, "state.settings.lang === 'fr' && document.documentElement.lang === 'fr'", 5), "the language"
    assert wait_until(other, "document.querySelector('label[for=poll-input]').textContent.includes(t('settings.poll'))", 5), "its texts drawn in it"
    commit_field(page.locator("#poll-input"), "30")
    slide_choice(page.locator("#theme-select"), "dark")
    assert wait_until(other, "state.settings.poll === 30 && document.documentElement.dataset.theme === 'dark'", 5), "the poll and the mode"
    assert poll.input_value() == "77", "what is typed stays"
    assert other.evaluate("document.activeElement.id") == "poll-input", "and the focus"

    page.evaluate("""() => {
      const s = schemeById('massimo');
      chooseScheme(putCustomScheme('Tab scheme', { ...s.light, bg: '#123456' }, { ...s.dark, bg: '#654321' }));
    }""")
    assert wait_until(other, "state.settings.scheme === 'custom:Tab scheme' && document.documentElement.style.getPropertyValue('--bg') === '#654321'", 5), \
        "a scheme made in the first tab, and chosen"

    page.locator("input[data-device-only=clock]").check(force=True)
    page.locator("#clock-select").select_option("cube")
    assert wait_until(other, "state.device.clock === 'cube' && state.settings.clock === 'cube'", 5), "kept on this device only"
    assert other.locator("input[data-device-only=clock]").is_checked(), "its switch too"

    assert wait_until(page, SENT, 5), "the first tab's changes are sent"
    other.evaluate(AFTER_THE_TAKE)
    page.evaluate("localStorage.setItem('massimo.toastStay', '1')")  # a last write of its own, for the takes before to have run
    taken_over(other)
    other.evaluate("() => { window.applied = 0; const apply = applySettings; applySettings = (...a) => { applied++; apply(...a); }; }")
    polls = other.evaluate("state.pollTimer")
    page.evaluate("() => { localStorage.setItem('massimo.expert', '1'); localStorage.setItem('massimo.blink', 'off'); localStorage.setItem('massimo.iconRadio', 'tower'); }")
    assert wait_until(other, "state.settings.expert && state.settings.blink === 'off' && state.settings.iconRadio === 'tower'", 5), "keys written together"
    assert other.evaluate("applied") == 1, "applied once"
    assert other.evaluate("state.pollTimer") == polls, "the poll goes on where its interval stays"
    page.evaluate("localStorage.setItem('massimo.poll', '33')")
    assert wait_until(other, "state.settings.poll === 33", 5), "the poll's interval"
    assert other.evaluate("state.pollTimer") != polls, "starts the poll anew"

    # A change of this tab's own waiting to be sent goes first.
    other.evaluate("prefsSync.keys.add('ui')")
    page.evaluate("localStorage.setItem('massimo.toastShown', '60')")
    taken_over(other)
    assert other.evaluate("state.settings.toastShown") == 40, "not while a change waits"
    other.evaluate("prefsSync.keys.clear()")
    assert wait_until(other, "state.settings.toastShown === 60", 5), "once it has gone"

    assert other.evaluate("prefsSync.timer === null && prefsSync.keys.size === 0"), "no write of the settings waits for the server"
    assert not writes, f"none was sent: {writes}"
    assert page.evaluate("heard") == [], "and the second tab stored nothing the first could answer"


def test_a_guests_other_tab_follows_until_it_signs_out(new_context, case, watch, guard):
    """A guest's settings, which live in the browser alone, show in a second
    tab; signing out there leaves the second tab as it is."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "guest1", "visit-pass", wait="scoped")
    other, writes = tab_beside(page, watch, "#stay-none")
    show_view(page, "prefs")
    commit_field(page.locator("#poll-input"), "45")
    page.locator("#lang-select").select_option("fr")
    assert wait_until(other, "state.settings.poll === 45 && state.settings.lang === 'fr'", 5), "the guest's second tab follows"
    assert not writes, f"nothing is sent: {writes}"
    sign_out(page)
    assert wait_until(page, DIALOG_OPEN, 10), "the first tab signed out"
    page.evaluate("localStorage.setItem('massimo.poll', '50')")  # as the next to use the browser does
    taken_over(other)
    assert other.evaluate("[state.settings.poll, state.settings.lang]") == [45, "fr"], "the second tab keeps what it showed"


def test_a_sign_out_in_one_tab_gives_the_other_neither_defaults_nor_the_next_users(new_context, case, watch, guard):
    """A user's second tab follows the first; the first signing out, which
    takes the settings out of the browser, and another user signing in there
    change nothing in it."""
    op, op_id = operator_key()
    try:
        clear_user(op)
        clear_preferences()
        server_holds_settings(True, lang="de", poll=20)  # the next user's, the owner's
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        held, _ = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=op), lambda p: bool(p and p.get("ui")))
        assert held, "the first tab has handed its settings over"
        other, writes = tab_beside(page, watch)
        show_view(page, "prefs")
        page.locator("#lang-select").select_option("fr")
        commit_field(page.locator("#poll-input"), "45")
        shown = "[state.settings.lang, state.settings.poll]"
        assert wait_until(other, "state.settings.poll === 45 && state.settings.lang === 'fr'", 5), "the second tab follows"
        other.evaluate("clearInterval(state.pollTimer)")  # it has not met its 401: it has not noticed the sign-out
        sign_out(page)
        assert wait_until(page, DIALOG_OPEN, 10), "the first tab signed out"
        assert page.evaluate("localStorage.getItem('massimo.poll')") is None, "the browser forgot the settings"
        taken_over(other)
        assert other.evaluate(shown) == ["fr", 45], "no jump to the defaults"
        sign_in(page, key=True)
        assert wait_until(page, "state.settings.poll === 20 && state.settings.lang === 'de'", 5), "the next user's settings in the first tab"
        taken_over(other)
        assert other.evaluate(shown) == ["fr", 45], "and not in the second"
        assert not writes, f"nothing is sent: {writes}"
    finally:
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)
        clear_preferences()


def test_an_open_scheme_editor_and_menu_stay_as_another_tab_saves(page, watch, case):
    """Another tab saving the scheme an open editor started from: an
    untouched draft starts again from it, an edited one stays. The editor,
    and an open menu with its focus, survive."""
    save = """(bg) => {
      const s = schemeById('massimo');
      chooseScheme(putCustomScheme('Tab scheme', { ...s.light, bg }, s.dark));
    }"""
    page.evaluate(save, "#111111")
    held, _ = settled(page, lambda: api_call("GET", "api/v1/me/preferences"),
                      lambda p: bool(p and p.get("ui", {}).get("scheme") == "custom:Tab scheme" and p.get("schemes")))
    assert held, "the server holds the scheme"
    other, writes = tab_beside(page, watch)
    show_view(other, "prefs")
    choose_dots(other.locator("#appearance .dev-group"), "#scheme-customise")
    colour, save_as = other.locator("#scheme-light-bg-hex"), other.locator("#scheme-editor .scheme-name button")
    assert colour.input_value() == "#111111" and save_as.is_disabled(), "the editor open, nothing to save"

    dots_button(other.locator("#appearance .dev-group")).click()
    other.locator("#scheme-export").focus()
    page.evaluate(save, "#222222")
    assert wait_until(other, "document.getElementById('scheme-light-bg-hex').value === '#222222'", 5), "the untouched draft starts again"
    assert save_as.is_disabled(), "and there is still nothing to save"
    assert other.locator("#scheme-export").is_visible(), "the menu stays open"
    assert other.evaluate("document.activeElement.id") == "scheme-export", "with its focus"
    other.keyboard.press("Escape")

    colour.fill("#333333")
    assert wait_until(other, "themeState.draft.light.bg === '#333333'", 5) and save_as.is_enabled(), "a colour changed here"
    page.evaluate(save, "#444444")
    assert wait_until(other, "schemeById('custom:Tab scheme').light.bg === '#444444'", 5), "the scheme is taken"
    assert colour.input_value() == "#333333" and save_as.is_enabled(), "the edited draft stays"
    assert not writes, f"nothing is sent: {writes}"


def test_what_comes_while_the_sign_in_card_is_open_shows_after_it(new_context, case, watch, guard):
    """A guest's tab shows nothing of what another tab stores while its
    sign-in card is open, and all of it once signed in: the card a page
    starts with, and one that opens on a running page."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    other = page.context.new_page()
    report_to(other, watch.problems)
    other.goto(URL)
    assert wait_until(other, DIALOG_OPEN, 10), "the second tab starts with the card"
    sign_in(page, "guest1", "visit-pass", wait="scoped")
    show_view(page, "prefs")
    commit_field(page.locator("#poll-input"), "45")
    sign_in(other, "guest1", "visit-pass", wait="scoped")
    assert wait_until(other, "state.settings.poll === 45", 5), "what was stored behind the start's card"

    other.evaluate(AFTER_THE_TAKE)
    expire(other)
    page.evaluate("localStorage.setItem('massimo.poll', '55')")
    taken_over(other)
    assert other.evaluate("state.settings.poll") == 45, "nothing while the card is open"
    sign_in(other, "guest1", "visit-pass", wait="scoped")
    assert wait_until(other, "state.settings.poll === 55", 5), "it shows after the sign-in"


# A scheme list another tab stores, the one a tab made not in it.
THEIRS = """() => localStorage.setItem('massimo.schemes',
  JSON.stringify(schemesDocument([{ ...schemeById('massimo'), name: 'Theirs' }]).schemes))"""
NAMES = "themeState.custom.map((c) => c.name)"


@pytest.mark.parametrize("leaving", [False, True], ids=["under-way", "at-leaving"])
def test_another_tabs_list_waits_while_a_push_is_out(page, watch, case, leaving):
    """A scheme just made stays while its push is out, under way or sent as
    the tab is hidden, though another tab stores a list without it."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, _ = tab_beside(page, watch)
    held, sent = [], []
    pattern = "**/api/v1/me/preferences/schemes"
    hold(other, pattern, "PATCH", held, sent)
    try:
        other.evaluate("() => putCustomScheme('Mine', schemeById('massimo').light, schemeById('massimo').dark)")
        if leaving:
            other.evaluate(HIDE_PAGE)
        assert wait_held(other, held), "the push is out"
        assert other.evaluate("[prefsSync.keys.size, prefsSync.sending.schemes.length, prefsSync.leaving.schemes]") == \
            ([0, 0, 1] if leaving else [0, 1, 0])
        page.evaluate(THEIRS)
        taken_over(other)
        assert other.evaluate(NAMES) == ["Mine"], "the scheme does not vanish"
        released(other, held[0])
        page.evaluate("localStorage.setItem('massimo.toastShown', '60')")
        assert wait_until(other, "state.settings.toastShown === 60", 5), "once answered, the tab follows again"
    finally:
        unhold(other, pattern, held)


def test_a_change_another_tab_has_replaced_is_not_sent_after_a_failed_push(page, watch, case):
    """After a push that failed, another tab's newer value shows, and the
    next save sends nothing of the old one over it."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, _ = tab_beside(page, watch)
    refusal = Refusal(other, "**/api/v1/me/preferences/*", "PATCH", armed=2, status=500, error="internal", watch=watch)
    other.evaluate("""() => {
      setSetting('poll', 45);
      putCustomScheme('Mine', schemeById('massimo').light, schemeById('massimo').dark);
    }""")
    marked = "[[...prefsSync.changed.ui.keys()], [...prefsSync.changed.schemes.keys()], prefsSync.keys.size, prefsSync.sending.ui.length + prefsSync.sending.schemes.length]"
    assert wait_until(other, f"JSON.stringify({marked}) === JSON.stringify([['poll'], ['Mine'], 0, 0])", 5), f"both pushes failed: {refusal.sent}"
    page.evaluate("""() => {
      const s = schemeById('massimo');
      putCustomScheme('Mine', { ...s.light, bg: '#222222' }, s.dark);
      putCustomScheme('Theirs', s.light, s.dark);
      setSetting('poll', 50);
    }""")
    shown = "state.settings.poll === 50 && themeState.custom.some((c) => c.name === 'Theirs') && schemeById('custom:Mine').light.bg === '#222222'"
    assert wait_until(other, shown, 5), "the other tab's show"
    assert other.evaluate(marked)[:2] == [[], []], "nothing of the replaced is marked"
    patches = sent_requests(other, "PATCH", "**/api/v1/me/preferences/*")
    other.evaluate("setSetting('toastShown', 60)")
    assert wait_held(other, patches), "the next save"
    assert [p.post_data_json for p in patches] == [{"toastShown": 60}], "sends the new change alone"


def test_a_tab_whose_read_of_the_settings_failed_still_follows(page, watch, case):
    """A change waiting for a read of the settings that failed, which no
    timer sends, does not keep the tab from following the others."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other = page.context.new_page()
    report_to(other, watch.problems)
    refusal = Refusal(other, "**/api/v1/me/preferences", "GET", armed=99, status=500, error="internal", watch=watch)
    other.goto(URL)
    wait_rooms(other)
    other.evaluate("setSetting('expert', true)")
    assert wait_until(other, "!prefsSync.read && prefsSync.keys.size === 1 && prefsSync.timer === null && !prefsReads.size", 10), \
        f"the change waits for a read that failed: {refusal.sent}"
    page.evaluate("localStorage.setItem('massimo.toastShown', '60')")
    assert wait_until(other, "state.settings.toastShown === 60", 5), "it follows all the same"


def test_the_cards_order_set_in_one_tab_moves_them_in_the_others(page, watch, case, cubes):
    """The order of the Cubes' cards, the user's and then this device's,
    moves the cards of a second tab, none drawn anew, the focus staying."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, writes = tab_beside(page, watch, rooms=".cube-card")  # two cards start closed
    cards = [f"#rooms .cube-card[data-cube='{s}']" for s in (TWO_FIRST, TWO_SECOND)]
    assert wait_until(other, "document.querySelectorAll('#rooms .cube-card').length === 2", 10)
    assert shown_order(other) == [TWO_FIRST, TWO_SECOND]
    mark(other, cards)
    other.locator(cards[0] + " .card-fold").focus()
    page.evaluate(f"setSetting('order', ['{TWO_SECOND}', '{TWO_FIRST}'])")
    assert wait_until(other, f"document.querySelector('#rooms .cube-card').dataset.cube === '{TWO_SECOND}'", 5), "the cards move"
    assert replaced(other, cards) == [], "none drawn anew"
    assert has_focus(other, cards[0] + " .card-fold"), "the focus stays"
    page.evaluate(f"() => {{ setDeviceOnly('order', true); setSetting('order', ['{TWO_FIRST}', '{TWO_SECOND}']); }}")
    assert wait_until(other, f"document.querySelector('#rooms .cube-card').dataset.cube === '{TWO_FIRST}' && deviceOnly('order')", 5), \
        "kept on this device only"
    assert has_focus(other, cards[0] + " .card-fold"), "the focus stays"
    assert not writes, f"nothing is sent: {writes}"


# What a tab has marked as changed and not sent, and what the browser holds
# of it: the poll and the colour of the scheme Mine.
OWN = """() => [[...prefsSync.changed.ui.keys()], [...prefsSync.changed.schemes.keys()], storedSettings().poll,
  storedSchemes().find((s) => s.name === 'Mine')?.light.bg || null, prefsSync.keys.size + prefsSync.sending.ui.length + prefsSync.sending.schemes.length]"""
# The scheme Mine made or changed, its light background the colour given.
MINE = "(bg) => { const s = schemeById('massimo'); putCustomScheme('Mine', { ...s.light, bg }, s.dark); }"


def server_colour(name):
    doc = (api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}
    return next((s["light"]["bg"] for s in doc.get("schemes") or [] if s["name"] == name), None)


@pytest.mark.parametrize("how", ["saves", "reloads"])
def test_a_change_not_saved_goes_with_the_next_save_though_another_tab_writes(page, watch, case, how):
    """A setting and a scheme whose save failed stay shown and marked while
    another tab saves something else, or is loaded anew, and both go with
    the next save."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    page.evaluate(MINE, "#333333")  # one the second tab reads from the server as it is loaded
    assert wait_until(page, SENT, 10)
    other, _ = tab_beside(page, watch)
    # The same setting and scheme chosen in the first tab after that, and saved.
    page.evaluate("setSetting('poll', 30)")
    page.evaluate(MINE, "#000000")
    assert wait_until(page, SENT, 10)
    followed = "state.settings.poll === 30 && schemeById('custom:Mine')?.light.bg === '#000000'"
    assert wait_until(other, followed, 5), "the second tab follows"
    refusal = Refusal(other, "**/api/v1/me/preferences/*", "PATCH", armed=2, status=500, error="internal", watch=watch)
    other.evaluate("setSetting('poll', 41)")
    other.evaluate(MINE, "#111111")
    want = [["poll"], ["Mine"], 41, "#111111", 0]
    assert settled(other, lambda: other.evaluate(OWN), want.__eq__)[0], f"both saves failed: {refusal.sent}, {other.evaluate(OWN)}"
    if how == "saves":
        page.evaluate("() => { setSetting('clock', 'cube'); putCustomScheme('Theirs', schemeById('massimo').light, schemeById('massimo').dark); }")
        assert wait_until(page, SENT, 10), "the first tab saved"
        assert wait_until(other, "state.settings.clock === 'cube' && themeState.custom.some((c) => c.name === 'Theirs')", 5), "the second tab follows"
    else:
        page.reload()
        wait_rooms(page)
        # Its read writes the server's values back, which the second tab hears.
        assert wait_until(page, "prefsSync.read", 10), "the first tab has read them"
        other.evaluate("new Promise((done) => setTimeout(done, 500))")
    held, got = settled(other, lambda: other.evaluate(OWN), want.__eq__)
    assert held, f"still marked, and in the browser: {got}"
    assert other.evaluate("state.settings.poll") == 41, "and shown"
    other.evaluate("setSetting('expert', true)")
    other.evaluate("putCustomScheme('Next', schemeById('massimo').light, schemeById('massimo').dark)")
    ui = wait_server(page, lambda ui: ui.get("poll") == 41 and ui.get("expert") is True, 10)
    assert ui and ui["poll"] == 41, "the setting goes with the next save"
    assert settled(page, lambda: server_colour("Mine"), "#111111".__eq__, 10)[0], "and the scheme"


def test_the_later_of_two_tabs_choices_stays(page, watch, case):
    """What a tab has not saved goes where another tab chooses after it, a
    value set back to the server's among them."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    page.evaluate(MINE, "#000000")
    assert wait_until(page, SENT, 10)
    other, _ = tab_beside(page, watch)
    refusal = Refusal(other, "**/api/v1/me/preferences/*", "PATCH", armed=2, status=500, error="internal", watch=watch)
    other.evaluate("() => { setSetting('expert', true); setSetting('toastShown', 60); }")
    other.evaluate(MINE, "#111111")
    failed = "prefsSync.changed.ui.size === 2 && prefsSync.changed.schemes.size === 1"
    assert wait_until(other, failed, 5), f"both saves failed: {refusal.sent}"
    assert wait_until(page, "state.settings.expert && schemeById('custom:Mine').light.bg === '#111111'", 5), "the first tab shows them"
    page.evaluate("setSetting('expert', false)")  # back to what the server holds
    page.evaluate(MINE, "#000000")
    page.evaluate("setSetting('toastShown', 25)")
    assert wait_until(other, "!prefsSync.changed.ui.size && !prefsSync.changed.schemes.size", 5), \
        f"the older marks go: {other.evaluate(OWN)}"
    assert wait_until(page, SENT, 10)
    patches = sent_requests(other, "PATCH", "**/api/v1/me/preferences/*")
    other.evaluate("setSetting('theme', 'dark')")
    assert wait_held(other, patches), "the next save"
    ui = wait_server(page, lambda ui: ui.get("theme") == "dark", 10)
    assert [p.post_data_json for p in patches] == [{"theme": "dark"}], "its new change alone"
    assert ui["expert"] is False and server_colour("Mine") == "#000000", "the later choices stay"


def test_the_earlier_tabs_save_does_not_undo_the_later_choice(page, watch, case):
    """A change still waiting for its second goes where another tab chooses
    after it, though a further change makes this tab save last."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, _ = tab_beside(page, watch)
    other.evaluate("setSetting('poll', 41)")
    other.evaluate(MINE, "#111111")
    page.evaluate("setSetting('poll', 50)")
    page.evaluate(MINE, "#222222")
    other.evaluate("() => { setSetting('theme', 'dark'); putCustomScheme('Next', schemeById('massimo').light, schemeById('massimo').dark); }")
    assert wait_until(other, SENT, 10) and wait_until(page, SENT, 10)
    ui = wait_server(page, lambda ui: ui.get("theme") == "dark", 10)
    assert ui["poll"] == 50 and server_colour("Mine") == "#222222", "the later choices stay"


def test_an_entry_taken_out_of_the_browser_is_no_choice(page, watch, case):
    """A change still waiting for its second is sent though its entries are
    taken out of the browser with no tab saying that it chose."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    page.evaluate("setSetting('poll', 20)")  # not the default, which stands where no entry does
    page.evaluate(MINE, "#000000")
    assert wait_until(page, SENT, 10)
    other, _ = tab_beside(page, watch)
    other.evaluate("setSetting('poll', 41)")
    other.evaluate(MINE, "#111111")
    page.evaluate("() => { localStorage.removeItem('massimo.poll'); localStorage.removeItem('massimo.schemes'); }")
    assert wait_until(other, SENT, 10)
    ui = wait_server(page, lambda ui: ui.get("poll") == 41, 10)
    assert ui["poll"] == 41, "the setting"
    assert settled(page, lambda: server_colour("Mine"), "#111111".__eq__, 10)[0], "and the scheme"


def test_two_tabs_with_changes_not_saved_do_not_put_them_back_in_turn(page, watch, case):
    """Two tabs that each hold another value of a setting as not saved, as
    two choices made at one moment can leave them: one of them puts its own
    back, once."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    one, _ = tab_beside(page, watch)
    two, _ = tab_beside(page, watch)
    for tab, mine in ((one, "true"), (two, "false")):
        tab.evaluate(f"prefsSync.changed.ui.set('expert', {mine})")
    page.evaluate("() => { window.heard = 0; addEventListener('storage', (e) => { if (e.key === 'massimo.expert') heard++; }); }")
    page.evaluate("localStorage.setItem('massimo.expert', '1')")
    assert wait_until(one, "!prefsSync.changed.ui.size", 5), "the one whose value it was gives way"
    page.evaluate("new Promise((done) => setTimeout(done, 500))")
    assert page.evaluate("heard") == 1, f"no tab answers the other: {page.evaluate('heard')} writes"
    assert two.evaluate("[...prefsSync.changed.ui]") == [["expert", False]], "the other keeps its own"


# What a tab shows of the settings and schemes, and what it has marked.
SHOWN = "[state.settings.poll, themeState.custom.map((c) => c.name), [...prefsSync.changed.ui.keys()], [...prefsSync.changed.schemes.keys()]]"


@pytest.mark.parametrize("who", ["user", "guest"])
def test_a_tab_takes_nothing_of_another_users_tab(two_users, watch, who):
    """Beside a tab of the operator's, the owner's or a guest's, signed in
    last: what the operator changes there neither shows in it nor reaches
    what it holds, and ends no change of its own that waits to be saved."""
    page, _ = two_users
    sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
    assert start_pushed(page)
    if who == "guest":
        tab = second_tab(page, watch, "guest1", "visit-pass", pushed=False, wait="scoped")
        refusals, marks = [], [[], []]
    else:
        tab = second_tab(page, watch, key=True)
        refusals = [Refusal(tab, "**/api/v1/me/preferences/*", "PATCH", armed=2, status=500, error="internal", watch=watch)]
        marks = [["poll"], ["Guests"]]
    tab.evaluate("() => { setSetting('poll', 41); putCustomScheme('Guests', schemeById('massimo').light, schemeById('massimo').dark); }")
    held = "themeState.custom.map((c) => c.name)"
    names = tab.evaluate(held)
    want = [41, names, *marks]
    idle = "prefsSync.keys.size + prefsSync.sending.ui.length + prefsSync.sending.schemes.length"
    ok, got = settled(tab, lambda: tab.evaluate(f"{idle} ? null : {SHOWN}"), want.__eq__)
    assert ok, f"the tab's own: {got}, {[r.sent for r in refusals]}"
    # A choice heard while the browser still names this tab's user, as the
    # other's can be before its values are written.
    page.evaluate("() => { chose('ui', 'poll'); chose('schemes', 'Guests'); }")
    tab.evaluate("new Promise((done) => setTimeout(done, 300))")
    assert tab.evaluate(SHOWN) == want, "another user's choice ends no mark"
    tab.evaluate(AFTER_THE_TAKE)
    tab.evaluate("() => { window.heard = []; addEventListener('storage', (e) => heard.push([e.key, e.newValue])); }")
    page.evaluate("() => { setSetting('poll', 42); putCustomScheme('Operators', schemeById('massimo').light, schemeById('massimo').dark); }")
    sees_owner(tab, "operator")
    assert wait_until(tab, "window.turned", 5), "the other tab's writes are heard"
    assert tab.evaluate(SHOWN) == want, "it shows and keeps its own"
    if who == "user":  # the other's values take the place of this user's, under nobody's name meanwhile
        heard = tab.evaluate("heard")
        named = heard.index(["massimo.settings.owner", "user:operator"])
        assert heard[0] == ["massimo.settings.owner", "nobody"], f"nobody's first: {heard}"
        assert "massimo.theme" in [key for key, _ in heard[1:named]], f"named once the values are there: {heard}"
    assert tab.evaluate("localStorage.getItem('massimo.poll')") == "42", "and puts nothing back over the other's"


def test_a_choice_heard_behind_the_sign_in_card_ends_no_mark(page, watch, case):
    """While a tab's sign-in card is open, what another tab chooses leaves
    the tab's marks as they are."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other = tab_beside(page, watch)[0]
    other.evaluate("() => { prefsSync.changed.ui.set('poll', 41); loginPromise = new Promise(() => {}); }")
    other.evaluate(AFTER_THE_TAKE)
    page.evaluate("setSetting('poll', 50)")
    assert wait_until(other, "window.turned", 5), "the other tab's write is heard"
    assert other.evaluate("[...prefsSync.changed.ui]") == [["poll", 41]], "still marked"


def test_what_is_written_under_nobodys_name_is_taken_once_it_is_named(page, watch, case):
    """While the browser names nobody, as it does while one user's values
    replace another's, a tab takes nothing; it looks once a name is there,
    though nothing else is written then."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, _ = tab_beside(page, watch)
    who = page.evaluate("localStorage.getItem('massimo.settings.owner')")
    other.evaluate(AFTER_THE_TAKE)
    page.evaluate("() => { localStorage.setItem('massimo.settings.owner', 'nobody'); localStorage.setItem('massimo.poll', '50'); }")
    assert wait_until(other, "window.turned", 5), "the writes are heard"
    assert other.evaluate("state.settings.poll") == 10, "nothing is taken"
    page.evaluate("(who) => localStorage.setItem('massimo.settings.owner', who)", who)
    assert wait_until(other, "state.settings.poll === 50", 5), "taken once named"


def test_a_choice_made_while_a_save_is_out_outlasts_its_failure(page, watch, case):
    """Another tab's later choice stays, the value that held before among
    them, though the save of the earlier one fails after it."""
    page.evaluate("setSetting('poll', 30)")
    assert wait_server(page, lambda ui: ui.get("poll") == 30)["poll"] == 30
    other, _ = tab_beside(page, watch)
    pattern, held = "**/api/v1/me/preferences/ui", []
    watch.expected += [("/api/v1/me/preferences/ui", 500)]
    hold(other, pattern, "PATCH", held, [])
    try:
        other.evaluate("setSetting('poll', 41)")
        assert wait_held(other, held), "the save, still out"
        assert wait_until(page, "state.settings.poll === 41", 5), "the first tab shows it"
        page.evaluate("setSetting('poll', 30)")  # back to what held
        assert wait_until(page, SENT, 10)
        assert wait_until(other, "!prefsSync.sending.ui.some((marks) => marks.has('poll'))", 5), "the save out gives the name up"
        held.pop(0).fulfill(status=500, content_type="application/json", body='{"error": "internal"}')
    finally:
        unhold(other, pattern, held)
    assert wait_until(other, "!prefsSync.sending.ui.length && state.settings.poll === 30", 5), "the later choice shows"
    patches = sent_requests(other, "PATCH", pattern)
    other.evaluate("setSetting('expert', true)")
    assert wait_held(other, patches), "the next save"
    ui = wait_server(page, lambda ui: ui.get("expert") is True, 10)
    assert [p.post_data_json for p in patches] == [{"expert": True}], "the earlier one is not sent again"
    assert ui["poll"] == 30, "and the later stays"


# The times the page applies its settings from now on, which draws its header anew.
COUNT_DRAWN = "() => { window.drawn = 0; const apply = applySettings; applySettings = (repoll) => { drawn++; apply(repoll); }; }"


def test_a_page_left_alone_after_loading_is_not_drawn_again(page, watch, case):
    """A page no other tab writes beside applies its settings no further once
    loaded: a value it holds and has not stored stays."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    clear_preferences()
    other = page.context.new_page()
    report_to(other, watch.problems)
    pattern, held = "**/api/v1/me/preferences/ui", []
    hold(other, pattern, "PATCH", held, [])
    try:
        other.goto(URL)
        wait_rooms(other)
        assert wait_held(other, held), "the start's own save, still out"
        expert(other)  # in the page's state alone
        other.evaluate(COUNT_DRAWN)
        released(other, held[0])
    finally:
        unhold(other, pattern, held)
    assert wait_until(other, SENT, 10), "the start's saves are through"
    other.evaluate("new Promise((done) => setTimeout(done, 600))")
    assert other.evaluate("[drawn, state.settings.expert, document.body.classList.contains('expert')]") == [0, True, True]


def test_a_take_that_changes_nothing_draws_nothing(page, watch, case):
    """A setting changed in another tab and back again before this one looks
    leaves it holding what it held, and nothing is drawn for it."""
    assert wait_server(page, lambda ui: True) is not None, "the first tab has handed its settings over"
    other, _ = tab_beside(page, watch)
    other.evaluate(COUNT_DRAWN)
    other.evaluate(AFTER_THE_TAKE)
    page.evaluate("() => { setSetting('poll', 45); setSetting('poll', 10); }")
    assert wait_until(other, "window.turned", 5), "the writes are heard"
    assert other.evaluate("[drawn, state.settings.poll]") == [0, 10], "nothing to draw"
    page.evaluate("setSetting('expert', true)")
    assert wait_until(other, "drawn === 1 && state.settings.expert", 5), "drawn for a change"
