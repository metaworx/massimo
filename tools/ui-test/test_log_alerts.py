# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The log's button by the log's open alerts (AP LogAlerts, AP
OpenAlerts): plain without one, amber with a triangle for a warning, red
with a cross for an error, also ☰'s log entry, until every one is
settled; ☰ and the entry count them, "2/5" unseen of open, ☰ in one badge
after its sign (AP FailedSignIns, D3-A). An unseen alert's line is
highlighted with its mark and Mark seen, Mark shown as seen marks the
lines shown, and opening the log marks nothing. Open alerts lists them,
the seen ones plain, through the other choices; Show all alerts shows
them all, under this Cube the Cubes choice points to the others, and
Settle settles one that nothing else settles. Older open alerts than the
page read are counted with a "+" and come with And older ones, and while
the server works the alerts out the sign stays (AP AlertsStored). GET
/api/v1/log/alerts is stubbed, with lines of the real log where the log
shows them, and its settle with AlertsStub."""
import json
from datetime import datetime, timedelta, timezone

from conftest import api_call
from helpers import AlertsStub, answered, frames, message_line, named_buttons, Refusal, scroll_width, settled, show_view, undo, wait_until, alerts_route


# ☰'s Log entry's sign in a tone, as wait_until takes it
SIGN_TONE = "document.querySelector('#menu-log svg').getAttribute('class').includes('tone-%s')"


# ☰'s badge as it is drawn: how many ☰ has; its parts in their order; the
# counts on ☰ outside it; whether the sign and the count stand side by side
# inside it; whether it reaches past ☰'s lower right corner; and whether it
# stays below the drawings of ☰'s lines and of 🏠 beside ☰.
BADGE = """() => {
  const menu = document.querySelector('#nav-menu > summary');
  const badges = menu.querySelectorAll('.menu-badge');
  const badge = badges[0];
  const box = (e) => e.getBoundingClientRect();
  const b = box(badge), m = box(menu), s = box(badge.querySelector('.mark-sign')), c = box(badge.querySelector('.menu-count'));
  return {
    badges: badges.length,
    parts: [...badge.children].map((e) => ['mark-sign', 'menu-count'].find((n) => e.classList.contains(n)) || e.tagName),
    outside: [...menu.querySelectorAll('.menu-count')].filter((e) => !badge.contains(e)).length,
    side: s.right <= c.left && [s, c].every((r) => r.left >= b.left && r.right <= b.right && r.top >= b.top && r.bottom <= b.bottom),
    corner: b.right > m.right && b.bottom > m.bottom,
    below: [menu.querySelector(':scope > svg use'), document.querySelector('#view-tiles use')].every((e) => b.top >= box(e).bottom),
  };
}"""
# BADGE of a badge as it should be.
ONE_BADGE = {"badges": 1, "parts": ["mark-sign", "menu-count"], "outside": 0, "side": True, "corner": True, "below": True}


def sign(page, selector):
    """The classes and the symbols of a button's icon."""
    return page.evaluate("""(sel) => {
        const svg = document.querySelector(sel + ' svg');
        return {cls: svg.getAttribute('class'), uses: [...svg.querySelectorAll('use')].map((u) => u.getAttribute('href'))};
    }""", selector)


def test_log_sign_by_level(page):
    """No alert: the plain log in ☰'s entry, no badge on ☰. A warning:
    amber with the triangle, the count in the entry's name and ☰'s, ☰ with
    the amber mark. An error: red with the cross."""
    alerts = []
    alerts_route(page, alerts)
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        s = sign(page, "#menu-log")
        assert "tone-" not in s["cls"] and s["uses"] == ["#icon-log"], f"no problem: the plain log ({s})"
        assert page.locator("#nav-menu > summary .menu-badge").count() == 0, "no badge on ☰"
        alerts.append({"id": 900001, "kind": "disconnected", "level": "warn", "cube_serial": "KEQ0000100", "time": "2026-11-14T20:00:00Z"})
        page.evaluate("MassimoParts.log.loadAlerts()")
        # ☰ is a part (AP UiParts, Block 14), drawn after the alerts are read: waited for by what changed
        assert wait_until(page, SIGN_TONE % "warn", 3), "the entry turns amber"
        s = sign(page, "#menu-log")
        assert "tone-warn" in s["cls"] and s["uses"] == ["#icon-log-small", "#mark-corner-warn"], f"a warning: amber, the triangle ({s})"
        count = page.evaluate("tn('nav.logUnseen', 1, {unseen: 1})")
        assert page.locator("#menu-log").get_attribute("aria-label") == count, "the count named"
        assert page.locator("#nav-menu > summary .menu-count").text_content() == "1/1", "☰ counts it, unseen of open"
        assert count in (page.locator("#nav-menu > summary").get_attribute("aria-label") or ""), "in ☰'s name too"
        assert "tone-warn" in (page.locator("#nav-menu > summary .mark-sign").get_attribute("class") or ""), "☰ with the amber mark"
        alerts.append({"id": 900002, "kind": "restart", "level": "error", "time": "2026-11-14T20:01:00Z"})
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, SIGN_TONE % "bad", 3), "the entry turns red"
        s = sign(page, "#menu-log")
        assert "tone-bad" in s["cls"] and s["uses"] == ["#icon-log-small", "#mark-corner-x"], f"an error: red, the cross ({s})"
    finally:
        page.unroute("**/api/v1/log/alerts*")


def test_menu_sign_and_count_share_one_badge(page, case):
    """☰'s sign and the log's count stand in one badge at its bottom
    corner, the sign first, and no count on ☰ outside it (AP
    FailedSignIns, D3-A): on the card's colour with a border, on the
    filled ☰ too, below the drawings of ☰'s lines and of 🏠 beside it; so
    a long count, which grows to the left, and neither scrolls the page
    sideways. A number above 99 reads "99+" in the badge and whole at the
    Log entry (D15-A)."""
    alerts = [{"id": 900201, "kind": "restart", "level": "error", "time": "2026-11-14T20:01:00Z"},
              {"id": 900200, "kind": "disconnected", "level": "warn", "cube_serial": "KEQ0000100", "time": "2026-11-14T20:00:00Z"}]
    alerts_route(page, alerts)
    badge = page.locator("#nav-menu > summary .menu-badge")
    look = "(e) => [getComputedStyle(e).backgroundColor, getComputedStyle(e).borderTopStyle]"
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '2/2'", 3), f"☰: {menu_counts(page)}"
        assert page.evaluate(BADGE) == ONE_BADGE, f"one badge, the sign first: {page.evaluate(BADGE)}"
        card = page.evaluate("""() => { const p = document.createElement('div'); p.style.background = 'var(--card)';
          document.body.appendChild(p); const c = getComputedStyle(p).backgroundColor; p.remove(); return c; }""")
        assert badge.evaluate(look) == [card, "solid"], f"on the card's colour with a border: {badge.evaluate(look)}, card {card}"
        show_view(page, "log")
        assert wait_until(page, "document.querySelector('#nav-menu > summary').classList.contains('active')", 3), "☰ filled on the log"
        assert badge.evaluate(look) == [card, "solid"], f"so on the filled ☰: {badge.evaluate(look)}, card {card}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        alerts.extend({"id": 900300 + n, "kind": "restart", "level": "warn", "time": "2026-11-14T19:00:00Z"} for n in range(118))
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '99+/99+'", 3), f"☰: {menu_counts(page)}"
        assert menu_counts(page)["entry"] == "120/120", f"whole at the Log entry: {menu_counts(page)}"
        assert page.evaluate(BADGE) == ONE_BADGE, f"a long count in the badge, below the drawings: {page.evaluate(BADGE)}"
        assert scroll_width(page) <= case.width, "no horizontal scroll with a long count"
    finally:
        page.unroute("**/api/v1/log/alerts*")
    show_view(page, "tiles")


def two_open_lines(page):
    """The log shown and two of its lines with ids made the open alerts that
    GET /api/v1/log/alerts says (alerts_route): a warning, the newer, and an
    error, the older; returns the older id, the newer id, the list of alerts
    the route serves and the list of its questions."""
    show_view(page, "log")
    assert wait_until(page, "MassimoParts.log.state.lines.filter((l) => l.id && MassimoParts.log.matches(l)).length >= 2", 10), "two lines with ids"
    ids = page.evaluate("MassimoParts.log.state.lines.filter((l) => l.id && MassimoParts.log.matches(l)).slice(-2).map((l) => l.id)")
    older, newer = min(ids), max(ids)
    alerts = [{"id": newer, "kind": "state", "level": "warn", "time": "2026-11-14T20:01:00Z"},
              {"id": older, "kind": "restart", "level": "error", "time": "2026-11-14T20:00:00Z"}]
    return older, newer, alerts, alerts_route(page, alerts)


def test_log_marks(page):
    """Two lines of the log are open alerts, a warning and an error: both
    are highlighted, the error red. Opening the log and asking again marks
    nothing. Mark seen on the error leaves the warning highlighted, and
    the mark is kept; Mark shown as seen marks the warning's line too, one
    by one, and then reads Show all alerts. The entry stays red while the
    error is open, seen or not (D2-B); every question asks for the seen
    ones too, after no id."""
    puts = []
    page.on("request", lambda r: puts.append(r.url) if r.method == "PUT" and "log.seen" in r.url else None)
    older, newer, alerts, asked = two_open_lines(page)
    # the mark of all the page started with: the page fixture marks seen
    # every warning an earlier test left on the server (clear_preferences)
    floor = page.evaluate("MassimoParts.log.alerts.seen.all")
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert page.locator("#log-lines .log-line.log-alert").count() == 2, "both lines highlighted"
        error_row = page.locator("#log-lines .log-line[data-id='%d']" % older)
        assert "log-alert-bad" in error_row.get_attribute("class") and error_row.locator(".mark-sign").count() == 1, "the error red, its mark"
        assert page.locator("#log-seen-all").is_visible() and page.locator("#log-seen-all").inner_text().strip() == page.evaluate("t('log.markShownSeen')"), \
            "Mark shown as seen"

        show_view(page, "tiles")
        show_view(page, "log")
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert page.locator("#log-lines .log-line.log-alert").count() == 2 and not puts, "opening the log marks nothing"

        synced = page.evaluate("canSync()")
        if synced:
            with page.expect_response(lambda r: "log.seen" in r.url and r.request.method == "PUT"):
                error_row.locator(".log-mark").click()
            assert (api_call("GET", "api/v1/me/preferences/log.seen") or {}).get("lines") == [older], "the user's preference keeps the mark"
        else:
            error_row.locator(".log-mark").click()
            assert json.loads(page.evaluate("localStorage.getItem('massimo.log.seen')"))["lines"] == [older], "the browser keeps the mark"
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line.log-alert').length === 1", 5), "the error's line marked"
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '1/2'", 3), "one unseen of two open"
        assert page.evaluate(SIGN_TONE % "bad"), "the entry red while the error is open, seen or not"
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert page.locator("#log-lines .log-line.log-alert").count() == 1, "marked, it stays marked"

        page.locator("#log-seen-all").click()
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line.log-alert').length === 0", 5), "every line shown marked"
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '2'", 3), "both open, both seen"
        assert page.evaluate(SIGN_TONE % "bad"), "the entry red until they are settled"
        assert page.locator("#log-seen-all").inner_text().strip() == page.evaluate("t('log.showAllAlerts')"), "then Show all alerts"
        assert page.evaluate("MassimoParts.log.alerts.seen") == {"all": floor, "lines": [older, newer]}, \
            "each line marked, not all: the mark of all where the page found it"
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert page.locator("#log-lines .log-line.log-alert").count() == 0, "marked, they stay marked"
        assert "seen=true" in asked[-1] and "after=" not in asked[-1], f"asked for the seen ones too, after no id ({asked[-1]})"
    finally:
        page.unroute("**/api/v1/log/alerts*")
    show_view(page, "tiles")


def failed_mark(page, watch):
    """A mark the server does not keep: the log's two open alerts, the error
    marked and its save refused (one PUT of a Refusal, the saves after it go
    to the server), the message line saying so (log.markFailed)."""
    two_open_lines(page)
    assert page.evaluate("canSync()"), "the owner's marks are kept on the server"
    page.evaluate("MassimoParts.log.loadAlerts()")
    Refusal(page, "**/api/v1/me/preferences/log.seen", "PUT", status=500, error="disk full", watch=watch)
    said = page.evaluate("t('log.markFailed', { error: 'disk full' })")
    page.locator("#log-lines .log-line.log-alert-bad .log-mark").click()
    ok, got = settled(page, lambda: message_line(page), lambda got: got == said)
    assert ok, f"the failed save said {got!r}, not {said!r}"


def test_a_failed_save_of_the_marks_is_taken_back_by_a_later_one_that_works(page, watch):
    """A mark the server does not keep says so on the message line, where it
    stays; a later save of the marks that works takes that line back (AP
    UiCleanup, D127-A)."""
    try:
        failed_mark(page, watch)
        page.locator("#log-seen-all").click()
        ok, got = settled(page, lambda: message_line(page), lambda got: got == "")
        assert ok, f"the later save that works took the failure's line back: the line says {got!r}"
    finally:
        page.unroute("**/api/v1/log/alerts*")
        page.unroute("**/api/v1/me/preferences/log.seen")
    show_view(page, "tiles")


def test_a_save_of_the_marks_that_works_leaves_another_message_on_the_line(page, watch):
    """The message line is shared: after a failed save, another message it is
    given stays when a later save of the marks works; only the failure's own
    line is taken back (AP UiCleanup, D127-A)."""
    other = "Another thing failed."
    try:
        failed_mark(page, watch)
        page.evaluate("(text) => { showMessage(text, false); }", other)
        assert message_line(page) == other, "another message took the line"
        with page.expect_response(lambda r: "log.seen" in r.url and r.request.method == "PUT" and r.status == 200):
            page.locator("#log-seen-all").click()
        frames(page)
        assert message_line(page) == other, "a save that works left it alone"
    finally:
        page.unroute("**/api/v1/log/alerts*")
        page.unroute("**/api/v1/me/preferences/log.seen")
    show_view(page, "tiles")


# --- Open alerts (AP OpenAlerts, Block 3) ---------------------------------

# The test's alerts: ids above the server's, a minute apart, the newest
# last; each with its line as GET /api/v1/log lists it (AlertsStub).
OPEN_FIRST = 980000
SECOND_CUBE = "KEQ0000200"
REMOTE = "192.0.2.10:52000"  # a LAN client of the proxy, a documentation address


def open_alert(n, kind, cube, level="warn", seen=False, settle=False):
    """The test's alert n of kind, of the Cube cube ("" for the server's
    own), with its line; seen and settle as the server would say them."""
    at = (datetime.now(timezone.utc).replace(microsecond=0) - timedelta(minutes=30 - n)).strftime("%Y-%m-%dT%H:%M:%SZ")
    source = {"proxy_discarded": "proxy", "disconnected": "cube", "open_setup": "system", "restart": "system"}[kind]
    summary = {"proxy_discarded": {"remote": REMOTE, "duty_pct": 3}, "disconnected": {}, "open_setup": {"user": "anna", "role": "owner"},
               "restart": {}}[kind]
    line = {"id": OPEN_FIRST + n, "kind": kind, "source": source, "level": level, "time": at, "summary": summary}
    a = {"id": OPEN_FIRST + n, "kind": kind, "level": level, "time": at, "seen": seen, "line": line}
    if cube:
        line["cube_serial"] = a["cube_serial"] = cube
    if settle:
        a["settle"] = True
    return a


def row_of(a):
    """The selector of an alert's line in the log."""
    return "#log-lines .log-line[data-id='%d']" % a["id"]


def choose_open(page):
    """The log shown with the level Open alerts chosen, as a user chooses it."""
    show_view(page, "log")
    page.locator("#log-level").select_option("open")
    assert wait_until(page, "MassimoParts.log.state.level === 'open' && !MassimoParts.log.state.loading", 5), "Open alerts chosen"


def drawn_ids(page):
    """The ids of the lines the log draws, newest first."""
    return page.evaluate("[...document.querySelectorAll('#log-lines .log-line')].map((e) => Number(e.dataset.id || 0))")


def menu_counts(page):
    """☰'s count, its Log entry's count and the entry's name for a screen
    reader; "" for a count not there."""
    return page.evaluate("""() => {
      const text = (sel) => { const e = document.querySelector(sel); return e ? e.textContent.trim() : ''; };
      return { menu: text('#nav-menu > summary .menu-count'), entry: text('#menu-log .menu-count'),
               aria: document.getElementById('menu-log').getAttribute('aria-label') || '' };
    }""")


def test_open_alerts_list_the_seen_plain(page):
    """Open alerts draws the open alerts' lines alone, newest first: an
    unseen one highlighted with Mark seen, a seen one plain, the server's
    own beside this Cube's while there is one Cube; the range choice and
    Older are hidden, and the address says it. Clear goes back to info
    and the log's own lines."""
    cube = page.evaluate("state.serial")
    unseen = open_alert(3, "proxy_discarded", cube, settle=True)
    seen = open_alert(2, "disconnected", cube, seen=True)
    server = open_alert(1, "open_setup", "", settle=True)
    stub = AlertsStub(page, [unseen, seen, server])
    try:
        choose_open(page)
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 3", 5), f"the three alerts' lines: {drawn_ids(page)}"
        assert drawn_ids(page) == [unseen["id"], seen["id"], server["id"]], f"newest first, nothing else: {drawn_ids(page)}"
        assert any("lines=true" in u and "seen=true" in u for u in stub.asked), f"asked for every open alert with its line: {stub.asked}"
        hi = page.locator(row_of(unseen))
        assert "log-alert" in hi.get_attribute("class") and hi.locator(".log-mark").count() == 1, "the unseen one highlighted, with Mark seen"
        plain = page.locator(row_of(seen))
        assert "log-alert" not in plain.get_attribute("class") and plain.locator(".log-mark").count() == 0, "the seen one plain"
        assert page.locator("#log-range").is_hidden() and page.locator(".log-older").is_hidden(), "no range choice, no Older"
        assert "level=open" in page.evaluate("location.hash"), "Open alerts in the address"
        named_buttons(page, "the log's open alerts")
        page.locator("#log-clear").click()
        assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "Clear: info again"
        assert page.locator("#log-range").is_visible(), "the range choice back"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    show_view(page, "tiles")


def test_menu_counts_unseen_and_open(page):
    """☰ and its Log entry read "1/2" for one unseen of two open alerts,
    said "1 unseen of 2 open alerts"; "2" once Mark seen took the unseen
    one, said "2 open alerts"; and nothing once both are settled, ☰ then
    without its badge."""
    cube = page.evaluate("state.serial")
    a = open_alert(2, "proxy_discarded", cube, settle=True)
    b = open_alert(1, "open_setup", "", seen=True, settle=True)
    stub = AlertsStub(page, [a, b])
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        unseen_words = page.evaluate("tn('nav.logUnseen', 2, {unseen: 1})")
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '1/2'", 3), f"☰ reads 1/2: {menu_counts(page)}"
        assert menu_counts(page) == {"menu": "1/2", "entry": "1/2", "aria": unseen_words}, f"the entry the same: {menu_counts(page)}"
        assert unseen_words in (page.locator("#nav-menu > summary").get_attribute("aria-label") or ""), "said in ☰'s name"
        choose_open(page)
        page.locator(row_of(a) + " .log-mark").click()
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '2'", 3), f"☰ reads 2: {menu_counts(page)}"
        assert menu_counts(page) == {"menu": "2", "entry": "2", "aria": page.evaluate("tn('nav.logOpen', 2)")}, f"the entry the same: {menu_counts(page)}"
        assert page.locator(row_of(a)).count() == 1, "a seen alert stays among the open ones"
        for x in (a, b):
            page.locator(row_of(x) + " .log-settle").click()
            assert wait_until(page, "!document.querySelector(%s)" % json.dumps(row_of(x)), 5), f"{x['kind']} settled"
        assert stub.settled == [a["id"], b["id"]], f"both settled: {stub.settled}"
        assert wait_until(page, "!document.querySelector('#nav-menu > summary .menu-count')", 3), f"no count on ☰: {menu_counts(page)}"
        assert menu_counts(page) == {"menu": "", "entry": "", "aria": ""}, f"nor on the entry: {menu_counts(page)}"
        assert page.locator("#nav-menu > summary .menu-badge").count() == 0, "no badge on ☰"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    show_view(page, "tiles")


def test_mark_shown_then_show_all_alerts(page):
    """Under Open alerts with a kind chosen, Mark shown as seen marks the
    alerts shown alone: another kind's stays unseen. With no unseen one
    shown, the button reads Show all alerts, which sets Open alerts and
    All Cubes and clears the kind; then the other kind's alert is shown,
    and the button reads Mark shown as seen again."""
    cube = page.evaluate("state.serial")
    a = open_alert(2, "proxy_discarded", cube, settle=True)
    b = open_alert(1, "open_setup", "", settle=True)
    stub = AlertsStub(page, [a, b])
    button = page.locator("#log-seen-all")
    try:
        choose_open(page)
        page.locator("#log-kind").select_option("proxy_discarded")
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 1", 5), f"the kind's alert alone: {drawn_ids(page)}"
        assert button.inner_text().strip() == page.evaluate("t('log.markShownSeen')"), f"Mark shown as seen: {button.inner_text()!r}"
        button.click()
        assert wait_until(page, "!document.querySelector('#log-lines .log-line.log-alert')", 5), "the shown alert marked"
        seen = page.evaluate("Object.fromEntries(MassimoParts.log.alerts.list.map((x) => [x.id, x.seen]))")
        assert seen == {str(a["id"]): True, str(b["id"]): False}, f"the other kind's alert unseen: {seen}"
        assert wait_until(page, "document.querySelector('#nav-menu > summary .menu-count')?.textContent === '1/2'", 3), f"☰: {menu_counts(page)}"
        assert button.inner_text().strip() == page.evaluate("t('log.showAllAlerts')"), f"then Show all alerts: {button.inner_text()!r}"
        button.click()
        assert wait_until(page, "MassimoParts.log.state.level === 'open' && MassimoParts.log.state.cubes === 'all' && MassimoParts.log.state.kind === ''", 5), \
            "Open alerts, All Cubes, every kind"
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 2", 5), f"both alerts: {drawn_ids(page)}"
        assert page.locator("#log-kind").input_value() == "", "the kind choice cleared"
        assert button.inner_text().strip() == page.evaluate("t('log.markShownSeen')"), "the other kind's alert shown, unseen: Mark shown as seen"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    show_view(page, "tiles")


def test_this_cube_points_to_the_others(page, case, after_pages):
    """Two Cubes, Open alerts under this Cube, the alerts another Cube's
    and the server's: this Cube's lines alone are drawn, none; the Cubes
    choice turns amber, its All Cubes option says "all Cubes (2 more)",
    and the lines give way to "Check all Cubes for more alerts" with a
    button, which sets All Cubes: both alerts drawn, the choice plain
    again. The second Cube never connects."""
    other = open_alert(2, "disconnected", SECOND_CUBE)
    server = open_alert(1, "open_setup", "", settle=True)
    stub = AlertsStub(page, [other, server])
    api_call("POST", "api/v1/cubes", {"serial": SECOND_CUBE, "address": "127.0.0.1:9", "name": "Second"})
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.length === 2", 5), "two Cubes"
        choose_open(page)
        choice = page.locator("#log-cubes")
        assert wait_until(page, "document.getElementById('log-cubes').value === state.serial", 5) and choice.is_visible(), "this Cube chosen"
        assert wait_until(page, "!!document.querySelector('#log-lines .log-check-all')", 5), "the empty view"
        assert page.locator("#log-lines .log-line").count() == 0, "none of this Cube's"
        view = page.locator("#log-lines .log-check-all")
        assert page.evaluate("t('log.checkAllCubes')") in view.inner_text(), f"its text: {view.inner_text()!r}"
        assert "log-cubes-more" in (choice.get_attribute("class") or ""), "the Cubes choice amber"
        amber = page.evaluate("""() => { const p = document.createElement('div'); p.style.color = 'var(--warn-mark)';
          document.body.appendChild(p); const c = getComputedStyle(p).color; p.remove(); return c; }""")
        assert choice.evaluate("(e) => getComputedStyle(e).borderTopColor") == amber, "in the warnings' colour"
        assert choice.locator("option[value='all']").inner_text() == page.evaluate("t('log.allCubesMore', {n: 2})"), "all Cubes (2 more)"
        view.locator("button").click()
        assert wait_until(page, "MassimoParts.log.state.cubes === 'all' && document.querySelectorAll('#log-lines .log-line').length === 2", 5), \
            f"All Cubes: both alerts ({drawn_ids(page)})"
        assert "log-cubes-more" not in (choice.get_attribute("class") or ""), "the choice plain again"
        assert choice.locator("option[value='all']").inner_text() == page.evaluate("t('log.allCubes')"), "all Cubes"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        stub.off()
        answered(page)  # nothing of the second Cube's still being read as it goes
        api_call("DELETE", f"api/v1/cubes/{SECOND_CUBE}")
        page.evaluate("loadCubes()")
        page.evaluate("MassimoParts.log.loadAlerts()")
    finally:
        after_pages(lambda: undo(f"the Cube {SECOND_CUBE}", lambda: api_call("DELETE", f"api/v1/cubes/{SECOND_CUBE}")))
        stub.off()
    page.locator("#log-clear").click()
    assert wait_until(page, "state.cubes.length === 1", 5), "one Cube again"
    show_view(page, "tiles")


def test_older_open_alerts_come_by_the_page(page):
    """Where older open alerts follow the page read, ☰ and its Log entry
    count with a "+", said "more than", in the worst of them all's tone;
    Open alerts offers And older ones, which reads the next page under the
    first, and a poll keeps both; at the end it is hidden and the count
    whole. An alert of the second page is settled like any other."""
    cube = page.evaluate("state.serial")
    alerts = [open_alert(5, "proxy_discarded", cube, settle=True), open_alert(4, "disconnected", cube, seen=True),
              open_alert(3, "proxy_discarded", cube, settle=True), open_alert(2, "open_setup", "", settle=True), open_alert(1, "restart", "", level="error")]
    ids = [a["id"] for a in alerts]
    stub = AlertsStub(page, list(alerts), limit=2)
    older = page.locator("#log-older")
    try:
        choose_open(page)
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 2", 5), f"the first page: {drawn_ids(page)}"
        want = page.evaluate("t('nav.logUnseenMore', { unseen: 1, n: 2 })")
        assert menu_counts(page) == {"menu": "1/2+", "entry": "1/2+", "aria": want}, f"more than counted: {menu_counts(page)}"
        assert "tone-bad" in sign(page, "#menu-log")["cls"], "the tone of the error on a page not read"
        assert older.is_visible() and older.inner_text() == page.evaluate("t('log.olderAlerts')"), "And older ones"
        named_buttons(page, "the log's open alerts with older ones")
        older.click()
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 4", 5), f"the second page under the first: {drawn_ids(page)}"
        assert drawn_ids(page) == ids[:4] and menu_counts(page)["menu"] == "3/4+", f"{drawn_ids(page)} {menu_counts(page)}"
        assert f"before={ids[1]}" in stub.asked[-1], f"by the answer's cursor: {stub.asked[-1]}"
        page.evaluate("MassimoParts.log.loadAlerts()")
        frames(page)
        assert drawn_ids(page) == ids[:4], f"a poll keeps the pages read: {drawn_ids(page)}"
        page.locator(row_of(alerts[2]) + " .log-settle").click()
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(row_of(alerts[2])), 5), "settled, it leaves"
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 4", 5), f"the last moves up: {drawn_ids(page)}"
        assert older.is_hidden() and menu_counts(page)["menu"] == "3/4", f"no older ones, the count whole: {menu_counts(page)}"
        page.locator("#log-clear").click()
        assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "info again"
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, "document.querySelector('#menu-log .menu-count').textContent.trim() === '1/2+'", 5), "one page again"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    show_view(page, "tiles")


def test_the_pages_of_open_alerts_are_one_list_by_age(page):
    """A device's flag is on the first page whatever its age: with the
    second page read, its line stands below the newer lines of that page,
    not above them."""
    cube = page.evaluate("state.serial")
    alerts = [open_alert(n, "proxy_discarded", cube, settle=True) for n in (6, 5, 4, 3)]
    flag = open_alert(1, "disconnected", cube)
    flag["flag"] = "error"
    ids = [a["id"] for a in alerts]
    stub = AlertsStub(page, [*alerts, flag], limit=2)
    try:
        choose_open(page)
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 3", 5), f"the first page: {drawn_ids(page)}"
        assert drawn_ids(page) == [*ids[:2], flag["id"]], f"the flag last: {drawn_ids(page)}"
        page.locator("#log-older").click()
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 5", 5), f"both pages: {drawn_ids(page)}"
        assert drawn_ids(page) == [*ids, flag["id"]], f"newest first over both: {drawn_ids(page)}"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "info again"
    show_view(page, "tiles")


def test_an_empty_page_with_older_alerts_shows_the_sign(page):
    """Where the server lists none as far as it read and older ones follow,
    ☰ and its Log entry show the warning's sign and "0+", said in words;
    Open alerts offers the older ones and lists them."""
    a = open_alert(1, "proxy_discarded", page.evaluate("state.serial"), settle=True)
    stub = AlertsStub(page, [a])
    stub.unread = True
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, SIGN_TONE % "warn", 5), f"the sign: {sign(page, '#menu-log')}"
        assert menu_counts(page) == {"menu": "0+", "entry": "0+", "aria": page.evaluate("t('nav.logOlder')")}, f"none counted, more to come: {menu_counts(page)}"
        choose_open(page)
        page.locator("#log-older").click()
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 1", 5), f"the older one: {drawn_ids(page)}"
        assert drawn_ids(page) == [a["id"]] and menu_counts(page)["menu"] == "1/1", f"counted: {menu_counts(page)}"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "info again"
    show_view(page, "tiles")


def test_pending_alerts_keep_the_sign(page):
    """While the server works the alerts out, ☰'s sign and count stay as
    they were, and Open alerts says so and keeps its lines; the next
    answer takes the words away and brings the alerts."""
    cube = page.evaluate("state.serial")
    a, b = open_alert(2, "proxy_discarded", cube, settle=True), open_alert(1, "open_setup", "", settle=True)
    stub = AlertsStub(page, [b])
    words = page.locator("#log-pending")
    try:
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, SIGN_TONE % "warn", 5) and menu_counts(page)["menu"] == "1/1", f"one alert: {menu_counts(page)}"
        stub.pending = True
        choose_open(page)
        assert words.is_visible() and words.inner_text() == page.evaluate("t('log.alertsPending')"), "Open alerts says that they are worked out"
        assert "tone-warn" in sign(page, "#menu-log")["cls"] and menu_counts(page)["menu"] == "1/1", f"the sign as it was: {menu_counts(page)}"
        assert scroll_width(page) <= page.evaluate("window.innerWidth"), "no wider than the window"
        stub.pending, stub.alerts = False, [a, b]
        page.evaluate("MassimoParts.log.loadAlerts()")
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 2", 5), f"both: {drawn_ids(page)}"
        assert words.count() == 0 and menu_counts(page)["menu"] == "2/2", "the words gone, both counted"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "info again"
    show_view(page, "tiles")


def test_settle_takes_an_alert_out(page):
    """Settle on an alert's line, by the keyboard: the alert is settled
    and leaves Open alerts, the focus on the next line's Settle, after
    the last to the search; a disconnect's line has no Settle. A settled
    line names the alert's line and kind, and who settled it."""
    cube = page.evaluate("state.serial")
    a = open_alert(3, "proxy_discarded", cube, settle=True)
    c = open_alert(2, "open_setup", "", seen=True, settle=True)
    d = open_alert(1, "disconnected", cube)
    stub = AlertsStub(page, [a, c, d])
    try:
        choose_open(page)
        assert wait_until(page, "document.querySelectorAll('#log-lines .log-line').length === 3", 5), f"the three alerts: {drawn_ids(page)}"
        assert page.locator(row_of(d) + " .log-settle").count() == 0 and page.locator(row_of(d) + " .log-mark").count() == 1, \
            "a disconnect: Mark seen, no Settle"
        assert page.locator(row_of(c) + " .log-settle").count() == 1, "a seen alert can be settled too"
        page.locator(row_of(a) + " .log-settle").focus()
        page.keyboard.press("Enter")
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(row_of(a)), 5), "settled, it leaves Open alerts"
        assert stub.settled == [a["id"]], f"the settle sent: {stub.settled}"
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(row_of(c) + " .log-settle"), 5), \
            "the focus on the next line's Settle"
        page.keyboard.press("Enter")
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(row_of(c)), 5), "the second settled"
        assert wait_until(page, "document.activeElement === document.getElementById('log-filter')", 5), "the last one's: the search"
        assert drawn_ids(page) == [d["id"]], f"the disconnect stays: {drawn_ids(page)}"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
    page.locator("#log-clear").click()
    assert wait_until(page, "MassimoParts.log.state.level === 'info' && !MassimoParts.log.state.loading", 5), "info again"
    page.evaluate("""(id) => MassimoParts.log.event({ kind: 'settled', source: 'system', level: 'info', time: new Date().toISOString(),
      summary: { line: id, kind: 'proxy_discarded' }, by: { name: 'anna', display_name: 'Anna' } })""", a["id"])
    want = page.evaluate("""(id) => t('log.by', { text: t('log.sum.settled', { line: id, kind: t('log.kind.proxy_discarded') }), name: 'Anna' })""", a["id"])
    first = page.locator("#log-lines .log-line.kind-settled").first
    assert first.locator(".log-text").inner_text() == want, f"the settled line's text: {first.locator('.log-text').inner_text()!r}"
    show_view(page, "tiles")
