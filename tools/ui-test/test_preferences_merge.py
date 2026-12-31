# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Two browsers of one user (docs/use/web-account.md, "My settings"): a browser tab sends
what was changed in it and nothing else, so that what another browser or
tab stored meanwhile stays, for each setting, each colour scheme and each
notification rule; after a push it holds and shows what the server has.
Browser a is the page, b a second context; both are the token's user,
the owner, whose preferences the page fixture removes before every
page."""
import json

import pytest
from conftest import TOKEN, URL, api_call, clear_preferences, clear_user, operator_key, server_pref, forget_rules
from helpers import (HIDE_PAGE, OPERATOR_PASSWORD, frames, fresh, held_timers, hold, own_page, released, rule_row, safe_route, scaled_ms,
                     sent_requests, settled, show_view, sign_in, sign_out, unhold, wait_held, wait_rooms, wait_until)

UI = "**/api/v1/me/preferences/ui"
SCHEME_PREF = "**/api/v1/me/preferences/schemes"
RULES = "**/api/v1/me/preferences/notify"
ALL = "**/api/v1/me/preferences"

SETTING = "([k, v]) => { setSetting(k, v); applySettings(); }"
ADD = """([name, bg]) => {
  const d = schemeById('massimo');
  putCustomScheme(name, Object.assign({}, d.light, { bg }), Object.assign({}, d.dark, { bg }));
}"""
REMOVE = "(name) => { themeState.custom = themeState.custom.filter((c) => c.name !== name); storeCustomSchemes(name); }"
SCHEMES = "themeState.custom.map((c) => c.name + ' ' + c.light.bg).sort()"


def server_schemes():
    """The server's schemes as SCHEMES gives a page's."""
    return sorted(s["name"] + " " + s["light"]["bg"] for s in (server_pref("schemes") or {}).get("schemes") or [])


def wait_pref(page, key, check, what):
    """Waits until the server's preference satisfies check, a page's
    writes waiting a second for the next, and returns it."""
    ok, doc = settled(page, lambda: server_pref(key) or {}, check, 10)
    assert ok, f"{what}: the server has {doc}"
    return doc


def two(page, new_context):
    """Browser b, opened once a has handed the server its settings."""
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "a hands the server its settings")
    settle(page)
    return fresh(new_context)


def change_setting(page, key, value):
    page.evaluate(SETTING, [key, value])


def holds(page, what, **want):
    """The page's settings in effect are those of want."""
    for k, v in want.items():
        assert wait_until(page, f"state.settings.{k} === {json.dumps(v)}", 5), \
            f"{what}: {k} is {page.evaluate('state.settings.' + k)!r}, not {v!r}"


def hold_answers(page, pattern, method, held):
    """The requests of method to pattern reach the server at once, and
    their answers wait in held, each as (route, answer), until the test
    hands them over (answer_held)."""
    def handle(route):
        if route.request.method == method:
            held.append((route, route.fetch()))
        else:
            route.continue_()

    safe_route(page, pattern, handle)


def answer_held(held, i=0):
    route, answer = held[i]
    route.fulfill(response=answer)


def settle(page):
    """Waits until no push waits or is under way."""
    assert wait_until(page, "!prefsSync.timer && !prefsSync.keys.size && !prefsSync.sending.ui.length && "
                            "!prefsSync.sending.schemes.length", 5), "the pushes are done"


def reload(page):
    page.reload()
    wait_rooms(page)


def test_a_setting_of_another_browser_stays(page, new_context, case):
    """b sets the poll, then a, open since before, the clock: the server
    has both, a shows b's poll after its own push, and both after a
    reload of either."""
    other = two(page, new_context)
    change_setting(other, "poll", 30)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "b's poll")
    change_setting(page, "clock", "cube")
    wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube", "a's clock")
    assert server_pref("ui")["poll"] == 30, "b's poll stays on the server"
    holds(page, "a after its push", poll=30, clock="cube")
    for p, name in ((page, "a"), (other, "b")):
        reload(p)
        holds(p, name + " reloaded", poll=30, clock="cube")
    other.context.close()


def test_the_push_at_leaving(page, new_context, case):
    """a changes a setting and is left within the second the change waits:
    what it sends as it goes puts back nothing of b's. Hidden but not
    gone, it takes the answer."""
    other = two(page, new_context)
    change_setting(other, "poll", 30)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "b's poll")
    with held_timers(page, "push"):
        change_setting(page, "clock", "cube")
        page.evaluate("window.dispatchEvent(new Event('pagehide'))")
        wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube", "a's clock, sent as the page hid")
    assert server_pref("ui")["poll"] == 30, "b's poll stays"
    holds(page, "a, still there", poll=30, clock="cube")
    change_setting(other, "expert", True)
    wait_pref(page, "ui", lambda ui: ui.get("expert") is True, "b's expert switch")
    # another page of the server's, so that the leaving is a page's own
    safe_route(page, "**/elsewhere", lambda route: route.fulfill(content_type="text/html", body='<link rel="icon" href="data:,">'))
    change_setting(page, "blink", "off")
    page.goto(URL + "elsewhere")  # gone for good, within the second
    wait_pref(other, "ui", lambda ui: ui.get("blink") == "off", "a's blinking, sent as the page was left")
    assert server_pref("ui")["poll"] == 30 and server_pref("ui")["expert"] is True, f"b's stay: {server_pref('ui')}"
    other.context.close()


def test_the_push_at_sign_out(page, new_context, case):
    """Sign out sends what was changed in the browser alone, under its
    token. The browser that signs out is the second, open since before
    the first one's change."""
    other = two(page, new_context)
    change_setting(page, "poll", 30)
    page.evaluate(ADD, ["Of a", "#112233"])
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "a's poll")
    wait_pref(page, "schemes", lambda d: d.get("schemes"), "a's scheme")
    show_view(other, "prefs")
    with held_timers(other, "push"):
        change_setting(other, "clock", "cube")
        other.evaluate(ADD, ["Of b", "#445566"])
        sign_out(other)
        wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube", "b's clock, sent at sign-out")
        wait_pref(page, "schemes", lambda d: len(d.get("schemes") or []) == 2, "b's scheme beside a's")
    assert server_pref("ui")["poll"] == 30, "a's poll stays"
    other.context.close()


def test_the_order_of_the_cards_of_two_browsers(page, new_context, case):
    """The order of the cards, a list, goes whole and only where it was
    changed: a tab left open does not put back the order another browser
    stored, and takes it at its next save."""
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the settings handed over")
    settle(page)
    sent = sent_requests(page, "PATCH", UI)
    change_setting(page, "order", ["B", "A"])
    wait_pref(page, "ui", lambda ui: ui.get("order") == ["B", "A"], "the order")
    settle(page)
    api_call("PATCH", "api/v1/me/preferences/ui", {"order": ["C", "B", "A"]})
    change_setting(page, "poll", 20)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "the poll")
    settle(page)
    assert [p.post_data_json for p in sent] == [{"order": ["B", "A"]}, {"poll": 20}], [p.post_data_json for p in sent]
    assert server_pref("ui")["order"] == ["C", "B", "A"], "the other browser's order stays"
    assert wait_until(page, "state.settings.order.join() === 'C,B,A'", 5), \
        f"the order taken from the server: {page.evaluate('state.settings.order')}"


def test_schemes_of_two_browsers(page, new_context, case):
    """Schemes added, changed and removed in b and a, by name: neither
    push takes away the other's, nor brings back one removed; a setting
    that names a scheme a does not have yet is shown with it."""
    try:
        other = two(page, new_context)
        other.evaluate(ADD, ["One", "#111111"])
        other.evaluate(ADD, ["Two", "#222222"])
        wait_pref(page, "schemes", lambda d: len(d.get("schemes") or []) == 2, "b's schemes")
        page.evaluate(ADD, ["Three", "#333333"])
        wait_pref(page, "schemes", lambda d: len(d.get("schemes") or []) == 3, "a's added to b's")
        assert wait_until(page, f"{SCHEMES}.join() === 'One #111111,Three #333333,Two #222222'", 5), \
            f"a shows them all after its push: {page.evaluate(SCHEMES)}"
        reload(other)
        other.evaluate(REMOVE, "One")
        other.evaluate(ADD, ["Two", "#2a2a2a"])
        wait_pref(page, "schemes", lambda d: len(d.get("schemes") or []) == 2, "b's removal")
        page.evaluate(ADD, ["Four", "#444444"])  # a has One and the old Two still
        want = ["Four #444444", "Three #333333", "Two #2a2a2a"]
        wait_pref(page, "schemes", lambda d: any(s["name"] == "Four" for s in d.get("schemes") or []), "a's fourth")
        assert server_schemes() == want, "One stays removed, Two changed"
        assert wait_until(page, f"{SCHEMES}.join() === {','.join(want)!r}", 5), f"a shows that: {page.evaluate(SCHEMES)}"
        reload(other)
        assert other.evaluate(SCHEMES) == want

        other.evaluate(ADD, ["Five", "#555555"])
        change_setting(other, "scheme", "custom:Five")
        wait_pref(page, "ui", lambda ui: ui.get("scheme") == "custom:Five", "b's choice")
        wait_pref(page, "schemes", lambda d: any(s["name"] == "Five" for s in d.get("schemes") or []), "b's fifth")
        change_setting(page, "clock", "cube")
        holds(page, "a after a push of its settings", scheme="custom:Five", clock="cube")
        other.context.close()
    finally:
        clear_preferences()


def test_an_older_server_loses_nothing(page, new_context, case, watch):
    """A server from before PATCH answers 405 and changes nothing: the
    line says that the page wants reloading, the change stays in the
    browser and goes with the next save."""
    other = two(page, new_context)
    change_setting(other, "expert", True)
    wait_pref(page, "ui", lambda ui: ui.get("expert") is True, "b's expert switch")
    watch.expected.append(("/me/preferences/ui", 405))
    refused = []

    def older(route):
        if route.request.method == "GET":
            route.continue_()
        else:
            refused.append(route.request.method)
            route.fulfill(status=405, content_type="text/plain", body="Method Not Allowed\n")

    safe_route(page, UI, older)
    before = server_pref("ui")
    change_setting(page, "poll", 20)
    assert wait_held(page, refused), "the push"
    reload_text = page.evaluate("t('prefs.saveFailed', { error: t('server.reload') })")
    assert wait_until(page, f"document.getElementById('message').textContent.includes({json.dumps(reload_text)})", 5), \
        "the line says so"
    assert refused == ["PATCH"] and server_pref("ui") == before, f"nothing changed: {refused}, {server_pref('ui')}"
    holds(page, "a", poll=20)
    page.unroute(UI)
    change_setting(page, "clock", "cube")
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20 and ui.get("clock") == "cube", "both, with the next save")
    assert server_pref("ui")["expert"] is True
    other.context.close()


def test_a_held_answer_and_the_same_setting_elsewhere(page, new_context, case):
    """b changes the setting a saved while a's answer is on its way; a's
    next save, of another setting, leaves b's."""
    other = two(page, new_context)
    held = []
    hold_answers(page, UI, "PATCH", held)
    change_setting(page, "poll", 20)
    assert wait_held(page, held), "a's push"
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "a's poll")
    change_setting(other, "poll", 30)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "b's poll")
    answer_held(held)
    settle(page)
    page.unroute(UI)
    change_setting(page, "clock", "cube")
    wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube", "a's clock")
    assert server_pref("ui")["poll"] == 30, "b's poll stays"
    holds(page, "a", poll=30, clock="cube")
    other.context.close()


def test_two_tabs_of_one_browser(page, context, case):
    """Two tabs share the browser's storage and not what was changed: one
    does not delete the scheme the other added, does not send the other's
    setting, and sends its own though the other took it out of the
    storage, as a sign-out there does."""
    try:
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the settings handed over")
        settle(page)
        tab = context.new_page()
        tab.set_default_timeout(scaled_ms(5))
        tab.goto(URL)
        wait_rooms(tab)
        assert wait_until(tab, "!document.body.classList.contains('no-sync')", 5)
        tab.evaluate(ADD, ["Of the second", "#111111"])
        wait_pref(page, "schemes", lambda d: d.get("schemes"), "the second tab's scheme")
        page.evaluate(ADD, ["Of the first", "#222222"])
        wait_pref(page, "schemes", lambda d: any(s["name"] == "Of the first" for s in d.get("schemes") or []), "the first's")
        assert server_schemes() == ["Of the first #222222", "Of the second #111111"], "both stay"

        with held_timers(page, "push"):
            change_setting(page, "clock", "cube")
            change_setting(tab, "poll", 30)
            wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "the second tab's poll")
        wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube", "the first tab's clock")
        assert server_pref("ui")["poll"] == 30, "the second tab's poll stays"

        with held_timers(page, "push"):
            change_setting(page, "poll", 40)
            tab.evaluate("localStorage.removeItem('massimo.poll')")
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 40, "the first tab's poll, not what the storage holds")
        tab.close()
    finally:
        clear_preferences()


def test_one_push_at_a_time(page, new_context, case):
    """A push under way: what is changed meanwhile waits for its answer
    and goes then, a setting taken back among it; the browser keeps it over
    the answer."""
    other = two(page, new_context)
    change_setting(other, "expert", True)
    wait_pref(page, "ui", lambda ui: ui.get("expert") is True, "b's expert switch")
    held, sent = [], []
    hold(page, UI, "PATCH", held, sent)
    try:
        change_setting(page, "poll", 20)
        assert wait_held(page, held), "the poll's push"
        change_setting(page, "clock", "cube")
        change_setting(page, "poll", 10)
        assert not wait_held(page, held, n=2, seconds=2), f"no push beside the one under way: {sent}"
        held[0].continue_()
        assert wait_held(page, held, n=2), "the next, once the first is answered"
        assert sent == [{"poll": 20}, {"poll": 10, "clock": "cube"}], f"what was changed, each once: {sent}"
        holds(page, "a after the first answer", poll=10, clock="cube", expert=True)
        held[1].continue_()
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 10 and ui.get("clock") == "cube", "the later changes")
    finally:
        unhold(page, UI, held)
    assert server_pref("ui")["expert"] is True, "b's stays"
    other.context.close()


def test_a_scheme_and_a_rule_changed_during_a_push(page, new_context, case):
    """The answer to a push does not put back a scheme or a rule changed
    while it was on its way, and the change is sent after it."""
    try:
        two(page, new_context).context.close()
        held = []
        hold_answers(page, SCHEME_PREF, "PATCH", held)
        page.evaluate(ADD, ["Mine", "#111111"])
        assert wait_held(page, held), "the scheme's push"
        page.evaluate(ADD, ["Mine", "#222222"])
        answer_held(held)
        assert wait_held(page, held, n=2), "the second push"
        assert page.evaluate(SCHEMES) == ["Mine #222222"], "the answer to the first does not put the old colour back"
        answer_held(held, 1)
        settle(page)
        assert server_schemes() == ["Mine #222222"]
        page.unroute(SCHEME_PREF)

        show_view(page, "notify")
        assert wait_until(page, "!document.querySelector('#notify-rules input').disabled", 5), "the rules read"
        rules = []
        hold_answers(page, RULES, "PATCH", rules)
        rule_row(page, "frost").locator(".switch").click()
        assert wait_held(page, rules), "the rule's save"
        rule_row(page, "frost").locator(".switch").click()
        assert not wait_held(page, rules, n=2, seconds=2), "no save beside the one under way"
        answer_held(rules)
        assert wait_held(page, rules, n=2), "the second save"
        assert box(page, "frost").is_checked(), "the answer to the first does not switch it back"
        answer_held(rules, 1)
        wait_pref(page, "notify", lambda r: r.get("frost", {}).get("on") is True, "the rule as it is")
    finally:
        clear_preferences()


def test_a_read_during_a_push(page, new_context, case):
    """The settings read while a push is under way, and a read that the
    push at leaving overtook, put no older value back."""
    two(page, new_context).context.close()
    held, sent = [], []
    hold(page, UI, "PATCH", held, sent)
    try:
        change_setting(page, "poll", 20)
        assert wait_held(page, held), "the push, not yet at the server"
        page.evaluate("loadPreferences()")
        holds(page, "read while under way", poll=20)
        held[0].continue_()
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "the poll")
        settle(page)
    finally:
        unhold(page, UI, held)

    reads = []
    once = []

    def first_read_waits(route):
        if route.request.method == "GET" and not once:
            once.append(1)
            reads.append((route, route.fetch()))
        else:
            route.continue_()

    safe_route(page, ALL, first_read_waits)
    page.evaluate("() => { window.__read = loadPreferences(); }")
    assert wait_held(page, reads), "the read, answered by the server before the push"
    change_setting(page, "poll", 30)
    page.evaluate(HIDE_PAGE)  # a push of its own would wait for the read
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "the poll pushed")
    assert wait_until(page, "!prefsSync.changed.ui.size", 5), "its answer taken"
    answer_held(reads)
    page.evaluate("() => window.__read")
    holds(page, "after the overtaken read", poll=30)


def test_a_read_judges_nothing_the_push_at_leaving_took(page, case):
    """A change waits as a read starts, another browser having stored a
    newer value, and the page is hidden: the push at leaving sends the
    change, and the read, answered from before it, judges it no longer:
    nothing is told as not saved."""
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the settings handed over")
    settle(page)
    reads = []
    hold_answers(page, ALL, "GET", reads)
    change_setting(page, "poll", 30)
    api_call("PATCH", "api/v1/me/preferences/ui", {"poll": 23})
    page.evaluate("() => { window.__read = loadPreferences(); }")
    assert wait_held(page, reads), "the read, answered by the server before the push"
    page.evaluate(HIDE_PAGE)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 30, "the push at leaving")
    assert wait_until(page, "!prefsSync.changed.ui.size", 5), "its answer taken"
    answer_held(reads)
    page.evaluate("() => window.__read")
    holds(page, "after the read", poll=30)
    frames(page)
    assert not page.locator("#kept-changes").is_visible(), "nothing is told as not saved"
    assert server_pref("ui")["poll"] == 30


def test_the_marks_go_with_their_user(page, case, watch, guard):
    """A change that could not be sent is forgotten with its user: at Sign
    out, and where another signs in after a session ended."""
    op, op_id = operator_key()
    try:
        clear_user(op)
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the settings handed over")
        settle(page)
        sent = []

        def fails(route):
            if route.request.method != "PATCH":
                route.continue_()
                return
            sent.append(route.request.post_data_json)
            if route.request.post_data_json.get("poll") == 37:
                route.abort("aborted")
            else:
                route.continue_()

        safe_route(page, UI, fails)
        change_setting(page, "poll", 37)
        assert wait_held(page, sent), "the push, which fails"
        settle(page)
        assert page.evaluate("[...prefsSync.changed.ui]") == [["poll", 37]], "kept for the next save"
        watch.expected += [("/me?again=1", 401), ("/api/v1/me", 401)]  # the session ended, and the page asking who is in
        safe_route(page, "**/api/v1/me?again=1",
                   lambda route: route.fulfill(status=401, content_type="application/json", body='{"error":"unauthorized"}'))
        page.evaluate("() => { api('GET', 'api/v1/me?again=1').catch(() => {}); }")
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the session ended"
        page.unroute("**/api/v1/me?again=1")
        sign_in(page, user="operator", password=OPERATOR_PASSWORD, wait="started")
        assert wait_until(page, "state.me && state.me.user && state.me.user.name === 'operator'", 10)
        assert page.evaluate("prefsSync.changed.ui.size") == 0, "another user: the marks are gone"
        change_setting(page, "clock", "cube")
        settle(page)
        assert (api_call("GET", "api/v1/me/preferences", token=op) or {}).get("ui", {}).get("poll") != 37

        change_setting(page, "poll", 37)
        assert wait_held(page, sent, n=len(sent) + 1)
        sign_out(page)
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "signed out"
        assert page.evaluate("prefsSync.changed.ui.size + prefsSync.sending.ui.length") == 0, "signed out: the marks are gone"
    finally:
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)
        clear_preferences()


def test_two_browsers_hand_over_to_a_server_with_nothing(new_context, case):
    """Both find the server without a document and send theirs whole: the
    schemes of both are there."""
    clear_preferences()
    pages, held = [], []
    try:
        for i, name in enumerate(("Of one", "Of two")):
            ctx = new_context()
            scheme = json.dumps([{"name": name, "light": {"bg": f"#{i + 1}{i + 1}{i + 1}111"}, "dark": {"bg": "#000000"}}])
            ctx.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r}); "
                                f"localStorage.setItem('massimo.schemes', {scheme!r});")
            page = ctx.new_page()
            page.set_default_timeout(scaled_ms(5))
            waiting, sent = [], []
            hold(page, SCHEME_PREF, "PATCH", waiting, sent)
            page.goto(URL)
            assert wait_held(page, waiting, seconds=10), "it hands its schemes over"
            pages.append(page)
            held.append(waiting)
        for page, waiting in zip(pages, held):
            waiting[0].continue_()
            settle(page)
        assert [s.split()[0:2] for s in server_schemes()] == [["Of", "one"], ["Of", "two"]], server_schemes()
    finally:
        for page in pages:
            page.context.close()
        clear_preferences()


def test_the_push_at_leaving_beside_one_under_way(page, new_context, case):
    """The page is left while a push is under way and another change waits:
    what goes as it leaves holds both."""
    two(page, new_context).context.close()
    held, sent = [], []
    hold(page, UI, "PATCH", held, sent)
    try:
        change_setting(page, "poll", 20)
        assert wait_held(page, held), "the push under way"
        change_setting(page, "clock", "cube")
        page.evaluate("window.dispatchEvent(new Event('pagehide'))")
        assert wait_held(page, held, n=2), "the push at leaving, beside it"
        assert sent[1] == {"poll": 20, "clock": "cube"}, sent
        held[1].continue_()
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 20 and ui.get("clock") == "cube", "both")
    finally:
        unhold(page, UI, held)


LEAVE = "window.dispatchEvent(new Event('pagehide'))"  # the page lives on


def test_leaving_beside_a_push_keeps_the_newer_value(page, new_context, case):
    """A setting changed again while its push is under way, and the page
    hidden: it stays as changed, whichever answer comes first."""
    two(page, new_context).context.close()
    held = []
    hold_answers(page, UI, "PATCH", held)
    change_setting(page, "poll", 20)
    assert wait_held(page, held), "the push of 20"
    change_setting(page, "poll", 30)
    page.evaluate(LEAVE)
    assert wait_held(page, held, n=2), "the push at leaving"
    answer_held(held, 1)
    assert wait_until(page, "!prefsSync.changed.ui.size", 5), "its answer taken"
    holds(page, "with the older push still under way", poll=30)
    answer_held(held, 0)
    settle(page)
    holds(page, "after the older answer", poll=30)
    assert server_pref("ui")["poll"] == 30


def test_a_failed_push_at_leaving_keeps_the_change(page, new_context, case, watch):
    """A push at leaving refused with 401 says nothing and loses nothing:
    the next push sends the change."""
    two(page, new_context).context.close()
    watch.expected.append(("/me/preferences/ui", 401))
    sent = []

    def first_refused(route):
        if route.request.method != "PATCH":
            route.continue_()
            return
        sent.append(route.request.post_data_json)
        if len(sent) == 1:
            route.fulfill(status=401, content_type="application/json", body='{"error":"unauthorized"}')
        else:
            route.continue_()

    safe_route(page, UI, first_refused)
    with held_timers(page, "push"):
        change_setting(page, "poll", 20)
        page.evaluate(LEAVE)
        assert wait_held(page, sent), "the push at leaving"
        frames(page)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "sent by the next push")
    holds(page, "a", poll=20)


def test_nothing_is_flushed_behind_the_sign_in(page, new_context, case, watch):
    """The page hidden while the sign-in card is open sends nothing; the
    change waits and goes after the sign-in."""
    two(page, new_context).context.close()
    watch.expected += [("/me?again=1", 401), ("/api/v1/me", 401)]
    sent = sent_requests(page, "PATCH", UI)
    safe_route(page, "**/api/v1/me?again=1",
               lambda route: route.fulfill(status=401, content_type="application/json", body='{"error":"unauthorized"}'))
    page.evaluate("() => { setSetting('poll', 20); api('GET', 'api/v1/me?again=1').catch(() => {}); }")
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the sign-in opens"
    page.evaluate(LEAVE)
    assert not wait_held(page, sent, seconds=1), "nothing is sent behind the card"
    page.unroute("**/api/v1/me?again=1")
    sign_in(page, key=True, wait="started")
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "sent after the sign-in")


def test_an_unanswered_push_at_leaving_blocks_nothing(page, new_context, case):
    two(page, new_context).context.close()
    held = []

    def first_never_answered(route):
        if route.request.method == "PATCH" and not held:
            held.append(route)
        else:
            route.continue_()

    safe_route(page, UI, first_never_answered)
    try:
        with held_timers(page, "push"):
            change_setting(page, "poll", 20)
            page.evaluate(LEAVE)
            assert wait_held(page, held), "the push at leaving"
        change_setting(page, "clock", "cube")
        wait_pref(page, "ui", lambda ui: ui.get("clock") == "cube" and ui.get("poll") == 20, "the next pushes go")
    finally:
        unhold(page, UI, held)


CHANGE_AND_END = """([frost, stale]) => {
  const d = schemeById('massimo');
  const scheme = (bg) => putCustomScheme('Mine', Object.assign({}, d.light, { bg }), Object.assign({}, d.dark, { bg }));
  const flip = (kind) => document.querySelector(`#notify-rules .notify-row[data-kind=${kind}] .switch`).click();
  setSetting('poll', 41);
  setSetting('poll', 10);
  setSetting('clock', 'cube');
  scheme('#222222');
  scheme('#111111');
  flip(frost);
  flip(frost);
  flip(stale);
  setToken('expired-session');
  loadMe();
}"""


@pytest.mark.parametrize("how", ["same-page", "reload"])
def test_a_value_set_back_is_not_sent_after_the_sign_in(new_context, case, watch, guard, how):
    """A setting, a scheme and a rule changed and changed back within the
    second, beside a setting and a rule changed, and the session ended: the
    sign-in of the same user sends the two changes, once, and nothing of
    what was set back, over the newer values the server has meanwhile."""
    # a page that starts with the token the browser kept: the reloaded one asks for the sign-in
    page = own_page(new_context, guard, watch, token="first", ready="started", fresh_preferences=True)
    try:
        wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the settings handed over")
        page.evaluate(ADD, ["Mine", "#111111"])
        wait_pref(page, "schemes", lambda d: d.get("schemes"), "the scheme")
        settle(page)
        show_view(page, "notify")
        assert wait_until(page, "!document.querySelector('#notify-rules input').disabled", 5), "the rules read"
        watch.expected += [("/api/v1/me", 401)]
        ui, schemes, rules = (sent_requests(page, "PATCH", p) for p in (UI, SCHEME_PREF, RULES))
        page.evaluate(CHANGE_AND_END, ["frost", "device_stale"])
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the sign-in opens"
        doc = server_pref("schemes")
        theirs = dict(doc["schemes"][0], light=dict(doc["schemes"][0]["light"], bg="#333333"))
        api_call("PATCH", "api/v1/me/preferences/ui", {"poll": 23})
        api_call("PATCH", "api/v1/me/preferences/schemes", {"format": "massimo-schemes/1", "schemes": {"Mine": theirs}})
        api_call("PATCH", "api/v1/me/preferences/notify", {"frost": {"on": True, "below_c": 5}})
        if how == "reload":
            page.reload()
            assert wait_until(page, "document.getElementById('login-dialog').open", 10), "the reloaded page asks"
        sign_in(page, key=True, wait="started")
        wait_pref(page, "ui", lambda u: u.get("clock") == "cube", "the held setting")
        wait_pref(page, "notify", lambda r: r.get("device_stale", {}).get("on"), "the held rule")
        settle(page)
        assert not wait_held(page, rules, n=2, seconds=2), "the rules sent once"
        assert [p.post_data_json for p in ui] == [{"clock": "cube"}], [p.post_data_json for p in ui]
        assert not schemes, [p.post_data_json for p in schemes]
        assert [list(p.post_data_json) for p in rules] == [["device_stale"]], [p.post_data_json for p in rules]
        assert server_pref("ui")["poll"] == 23, "the newer poll stays"
        assert server_schemes() == ["Mine #333333"], "the newer scheme stays"
        assert server_pref("notify")["frost"]["below_c"] == 5, "the newer rule stays"
    finally:
        page.context.close()
        forget_rules()
        clear_preferences()


@pytest.mark.parametrize("change", ["kept", "set back"])
def test_a_change_waiting_on_the_first_read_gives_way(page, new_context, case, change):
    """A setting changed while no read has answered, on a browser that keeps
    another value than the server: the read that the push makes first judges
    it superseded, and it is not sent; nor is one set back meanwhile."""
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the fixture's page is done")
    settle(page)
    api_call("PATCH", "api/v1/me/preferences/ui", {"poll": 23})
    context = new_context()
    context.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r}); localStorage.setItem('massimo.poll', '10');")
    other = context.new_page()
    other.set_default_timeout(scaled_ms(5))
    reads, writes = [], sent_requests(other, "PATCH", UI)

    def first_fails(route):
        if route.request.method == "GET" and not reads:
            reads.append(route.request.url)
            route.abort("aborted")
        else:
            route.continue_()

    safe_route(other, ALL, first_fails)
    try:
        other.goto(URL)
        assert wait_held(other, reads, seconds=10), "the first read, which fails"
        assert wait_until(other, "!!state.me && !prefsSync.read", 5)
        other.evaluate("(back) => { setSetting('poll', 41); if (back) setSetting('poll', 10); }", change == "set back")
        assert wait_until(other, "state.settings.poll === 23", 5), "the read takes the server's"
        settle(other)
        assert not wait_held(other, writes, seconds=2), f"nothing is sent: {[p.post_data_json for p in writes]}"
        assert server_pref("ui")["poll"] == 23
    finally:
        context.close()
        clear_preferences()


@pytest.mark.parametrize("first", ["held", "failed"])
def test_nothing_is_sent_before_the_first_read(page, new_context, case, first):
    """A server without a document is sent no part of one: not while the
    first read of the settings is under way, nor after it failed, where the
    next change reads again and then hands the settings over whole."""
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 10, "the fixture's page is done")
    settle(page)
    clear_preferences()
    context = new_context()
    context.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r});")
    other = context.new_page()
    other.set_default_timeout(scaled_ms(5))
    reads, writes = [], sent_requests(other, "PATCH", UI)

    def read(route):
        if route.request.method != "GET":
            route.continue_()
        elif first == "held":
            reads.append(route)
        else:
            reads.append(route.request.url)
            route.abort("aborted")

    safe_route(other, ALL, read)
    try:
        other.goto(URL)
        assert wait_held(other, reads, seconds=10), "the first read"
        change_setting(other, "poll", 20)
        assert not wait_held(other, writes, seconds=2), f"nothing is sent: {writes}"
        assert not server_pref("ui"), "no partial document"
        other.unroute(ALL)  # a held read goes on with it
        if first == "failed":
            change_setting(other, "clock", "cube")
        doc = wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "handed over once read")
        assert {"poll", "expert", "clock", "lang", "theme", "scheme"} <= set(doc), f"whole: {doc}"
    finally:
        context.close()
        clear_preferences()


def test_only_on_this_device_stays(page, new_context, case):
    """A mode kept for this device stays in effect though another browser
    changed the user's, which this one keeps and does not send back."""
    other = two(page, new_context)
    page.evaluate("setDeviceOnly('theme', true)")
    change_setting(page, "theme", "dark")
    change_setting(other, "theme", "light")
    wait_pref(page, "ui", lambda ui: ui.get("theme") == "light", "b's mode")
    change_setting(page, "poll", 20)
    wait_pref(page, "ui", lambda ui: ui.get("poll") == 20, "a's poll")
    assert wait_until(page, "localStorage.getItem('massimo.theme') === 'light'", 5), "the user's mode taken"
    holds(page, "a", theme="dark")
    assert server_pref("ui")["theme"] == "light"
    page.evaluate("setDeviceOnly('theme', false)")
    holds(page, "a, the switch off", theme="light")
    other.context.close()


def box(page, kind):
    return rule_row(page, kind).locator("input[type=checkbox]")


def test_notification_rules_of_two_browsers(page, new_context, case):
    """A rule switched in b, then another in a, open since before: both
    hold, on the server and in a."""
    try:
        other = two(page, new_context)
        show_view(page, "notify")
        show_view(other, "notify")
        assert wait_until(page, "!document.querySelector('#notify-rules input').disabled", 5), "a read the rules"
        assert wait_until(other, "!document.querySelector('#notify-rules input').disabled", 5), "b read the rules"
        rule_row(other, "frost").locator(".switch").click()
        wait_pref(page, "notify", lambda r: r.get("frost", {}).get("on") is False, "b's frost off")
        rule_row(page, "device_stale").locator(".switch").click()
        wait_pref(page, "notify", lambda r: r.get("device_stale", {}).get("on"), "a's stale device")
        assert server_pref("notify")["frost"]["on"] is False, "b's stays"
        assert wait_until(page, "!document.querySelector('.notify-row[data-kind=frost] input').checked", 5), \
            "a shows b's after its save"
        assert box(page, "device_stale").is_checked()
        # as the second browser is signed out, within the second the change waits
        rule_row(page, "paired").locator(".switch").click()
        wait_pref(page, "notify", lambda r: r.get("paired", {}).get("on"), "a's paired")
        # switched and signed out in one turn, so that Sign out is what sends it
        other.evaluate("() => { document.querySelector('.notify-row[data-kind=update] .switch').click(); logout(); }")
        rules = wait_pref(page, "notify", lambda r: r.get("update", {}).get("on"), "b's, sent at sign-out")
        assert rules["paired"]["on"] is True and rules["frost"]["on"] is False, f"a's stay: {rules}"
        other.context.close()
    finally:
        clear_preferences()


def test_a_rule_read_during_a_save_that_fails(page, new_context, case):
    """A rule switched on, the page read again while its save is under way,
    the save failing: the switch stays and the next save sends it."""
    try:
        two(page, new_context).context.close()
        show_view(page, "notify")
        assert wait_until(page, "!document.querySelector('#notify-rules input').disabled", 5), "the rules read"
        assert not box(page, "device_stale").is_checked()
        held, sent = [], []
        hold(page, RULES, "PATCH", held, sent)
        rule_row(page, "device_stale").locator(".switch").click()
        assert wait_held(page, held), "the save"
        show_view(page, "prefs")
        with page.expect_response(lambda r: r.url.endswith("/api/v1/me/preferences")):
            show_view(page, "notify")
        frames(page)
        assert box(page, "device_stale").is_checked(), "read during the save: the switch stays"
        held[0].abort("aborted")
        frames(page)
        page.unroute(RULES)
        rule_row(page, "paired").locator(".switch").click()
        wait_pref(page, "notify", lambda r: r.get("paired", {}).get("on") and r.get("device_stale", {}).get("on"),
                    "the failed one goes with the next")
    finally:
        clear_preferences()


def test_a_rule_read_that_a_save_overtook(page, new_context, case):
    """The rules read before a save and answered after it do not put the
    old switch back."""
    try:
        two(page, new_context).context.close()
        show_view(page, "notify")
        assert wait_until(page, "!document.querySelector('#notify-rules input').disabled", 5), "the rules read"
        show_view(page, "prefs")
        reads = []

        def first_read_waits(route):
            if route.request.method == "GET" and not reads:
                reads.append((route, route.fetch()))
            else:
                route.continue_()

        safe_route(page, ALL, first_read_waits)
        show_view(page, "notify")
        assert wait_held(page, reads), "the read, answered by the server before the save"
        with page.expect_response(lambda r: r.request.method == "PATCH"):
            rule_row(page, "device_stale").locator(".switch").click()
        frames(page)
        released(page, reads[0][0], response=reads[0][1])
        frames(page)
        assert box(page, "device_stale").is_checked(), "the switch stays"
    finally:
        clear_preferences()
