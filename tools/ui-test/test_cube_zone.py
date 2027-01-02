# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A Cube's time-zone rules (AP Apartments v1.6, D75-A): the row of its facts
(the Cube's config), the notice of its panel where they differ from the
server's zone (time_zone_mismatch), and Correct the rules, for a role with
cubes, which asks first and sends POST …/time-zone. The server's answers are
stubbed, the Cube's in GET /api/v1/cubes (reads) and the POST's by a held
route, so that nothing reaches the fake Cube; the route has its Go tests."""
import json

from helpers import (CUBES, answer_all, assert_busy, dots_button, has_focus, hold, isolate_log, named_buttons, scroll_width, show_view, stub_me, unhold,
                     wait_held, wait_log_live, wait_until)

ZONE_ROUTE = "**/api/v1/cubes/*/time-zone"
PANEL = ".cube-panel[data-serial='KEQ0000100']"
PAGE_PANEL = "#cube-page " + PANEL
BUTTON = PAGE_PANEL + " .cube-zone-fix .correct-rules"
ZONE = "Europe/Zurich"
BUDGET = {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "2026-11-03T19:51:00Z"}
WINTER = {"name": "CET", "month": 10, "weekday": 0, "hour": 3, "offset_seconds": 3600}
SUMMER = {"name": "CEST", "month": 3, "weekday": 0, "hour": 2, "offset_seconds": 7200}
DONE = {"ok": True, "accepted": True, "line": "v:x", "time_zone": ZONE, "tz_winter": WINTER, "tz_summer": SUMMER, "shift_s": 0, "budget": BUDGET}
# a difference to come, which ends, one that holds to the end, and one that holds now
LATER = {"time_zone": ZONE, "from": "2036-03-30T00:00:00+01:00", "from_local": "2036-03-30T00:00", "until": "2036-03-30T02:00:00+01:00",
         "ahead_s": 3600, "correctable": True}
OPEN = {k: v for k, v in LATER.items() if k != "until"}
NOW = dict(OPEN, **{"from": "2026-01-01T00:00:00+01:00", "from_local": "2026-01-01T00:00"})


def lines(page):
    """The facts' Time zone rules, its lines."""
    return page.locator(PAGE_PANEL + " .cube-info [data-fact=zone-rules]").inner_text().split("\n")


def shown_cube(page, reads, **fields):
    """Cube settings with the fake Cube's panel, its entry in the Cubes' list
    with fields."""
    reads.cube("KEQ0000100", **fields)
    show_view(page, "cube")
    page.evaluate("loadCubes()")
    page.locator(PAGE_PANEL).wait_for(state="visible")
    return page.locator(PAGE_PANEL)


def from_text(page, local):
    """A local date and time as the page shows a stay's."""
    return page.evaluate("(l) => new Intl.DateTimeFormat(i18n.lang, {year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',"
                         " minute: '2-digit', hour12: false, timeZone: 'UTC'}).format(new Date(l + ':00Z'))", local)


def notice_says(page, want):
    """Whether the panel's zone notice says want, waited for."""
    return wait_until(page, "(document.querySelector(%s) || {}).textContent === %s"
                      % (json.dumps(PAGE_PANEL + " .cube-zone-state .notice"), json.dumps(want)), 5)


def difference(page, key, m, **args):
    """The page's sentence of key for the difference m, by one hour ahead or
    behind, its from and its span as the page words them."""
    return page.evaluate("([k, a]) => t(k, Object.assign({by: fmtUnit(1, 'hour'), zone: 'Europe/Zurich', span: fmtUnit(2, 'hour')}, a))",
                         [key, dict(args, **{"from": from_text(page, m["from_local"])})])


def test_the_rules_in_the_facts(page, case, reads):
    """The facts have Time zone rules after the clock: summer's line, then
    winter's, the month and weekday in the page's language; one line where
    the zone has no summer time, half an hour's offset said; "–" before the
    greeting brought them."""
    try:
        shown_cube(page, reads, config={"tz_winter": WINTER, "tz_summer": SUMMER})
        want = {"en": ["Summer time: last Sunday, March, 02:00 (CEST, UTC+2)", "Winter time: last Sunday, October, 03:00 (CET, UTC+1)"],
                "de": ["Sommerzeit: letzter Sonntag, März, 02:00 (CEST, UTC+2)", "Winterzeit: letzter Sonntag, Oktober, 03:00 (CET, UTC+1)"]}
        want = want.get(page.evaluate("i18n.lang"))
        assert want, "the run's language has its expected lines"
        assert wait_until(page, "document.querySelectorAll(%s).length === 2" % json.dumps(PAGE_PANEL + " [data-fact=zone-rules] .zone-rule"), 5)
        assert lines(page) == want, f"summer's line, then winter's: {lines(page)}"
        assert page.locator(PAGE_PANEL + " .cube-info [data-fact]").evaluate_all("(all) => all.map((e) => e.dataset.fact)").index("zone-rules") == \
            page.locator(PAGE_PANEL + " .cube-info [data-fact]").evaluate_all("(all) => all.map((e) => e.dataset.fact)").index("clock") + 1, "after the clock"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the rules"
        same = {"name": "IST", "month": 3, "weekday": 0, "hour": 2, "offset_seconds": 19800}
        west = {"name": "EST", "month": 11, "weekday": 0, "hour": 2, "offset_seconds": -18000}
        # where a rule names no month, whichever, winter's offset holds
        for config, name, offset in (({"tz_winter": same, "tz_summer": same}, "IST", "UTC+5:30"),
                                     ({"tz_winter": same, "tz_summer": dict(SUMMER, month=0)}, "IST", "UTC+5:30"),
                                     ({"tz_winter": dict(same, month=0), "tz_summer": SUMMER}, "IST", "UTC+5:30"),
                                     ({"tz_winter": west, "tz_summer": west}, "EST", "UTC-5")):
            reads.cube("KEQ0000100", config=config)
            page.evaluate("loadCubes()")
            one = page.evaluate("([n, o]) => t('cubes.ruleNone', {name: n, offset: o})", [name, offset])
            assert wait_until(page, "document.querySelectorAll(%s).length === 1" % json.dumps(PAGE_PANEL + " [data-fact=zone-rules] .zone-rule"), 5)
            assert wait_until(page, "document.querySelector(%s).textContent === %s" % (json.dumps(PAGE_PANEL + " [data-fact=zone-rules]"), json.dumps(one)), 5), \
                f"one line of winter's, no summer time: {lines(page)}"
        reads.cube("KEQ0000100", config=None)
        page.evaluate("loadCubes()")
        assert wait_until(page, "document.querySelector(%s).textContent === '–'" % json.dumps(PAGE_PANEL + " [data-fact=zone-rules]"), 5), "– before the greeting"
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_the_notice_of_other_rules(page, case, reads):
    """With time_zone_mismatch the panel says how the Cube's clock will be or
    is off and what follows: when and for how long, from when on where it
    holds to the end, now where it began; behind as ahead; that Massimo knows
    no rules for a Cube in the zone, with no button then; and the notice
    goes once a read of the Cubes has none."""
    try:
        shown_cube(page, reads, time_zone_mismatch=LATER)
        cases = [(LATER, "cubes.zoneAheadLater"), (OPEN, "cubes.zoneAheadOpen"), (NOW, "cubes.zoneAheadNow"),
                 (dict(LATER, ahead_s=-3600), "cubes.zoneBehindLater"), (dict(OPEN, ahead_s=-3600), "cubes.zoneBehindOpen"),
                 (dict(NOW, ahead_s=-3600), "cubes.zoneBehindNow")]
        for m, key in cases:
            reads.cube("KEQ0000100", time_zone_mismatch=m)
            page.evaluate("loadCubes()")
            want = difference(page, key, m)
            assert notice_says(page, want), f"{key}: {want!r}"
            assert page.locator(BUTTON).count() == 1, "with the button"
            assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
        reads.cube("KEQ0000100", time_zone_mismatch=dict(LATER, correctable=False))
        page.evaluate("loadCubes()")
        want = difference(page, "cubes.zoneAheadLater", LATER) + " " + page.evaluate("t('cubes.zoneUnfit', {zone: 'Europe/Zurich'})")
        assert notice_says(page, want), f"not correctable: {want!r}"
        assert page.locator(BUTTON).count() == 0, "no button where Massimo knows no rules for the zone"
        # the server's own answer may say one too, of the fake Cube's rules
        reads.cube("KEQ0000100", time_zone_mismatch=None)
        page.evaluate("loadCubes()")
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(PAGE_PANEL + " .cube-zone-state .notice"), 5), "the notice gone"
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_correct_the_rules(page, case, reads, watch):
    """Correct the rules asks first, under the button, naming the Cube and
    the zone; Cancel sends nothing; Yes sends POST …/time-zone with no body,
    turning until the answer; the message line says the Cube took the rules,
    with what its clock moves by where it does, that it did not take them, or
    the server's refusal. The notice stays until a read of the Cubes."""
    watch.expected.append(("/time-zone", 502))  # the refusal below
    held, sent = [], []
    hold(page, ZONE_ROUTE, "POST", held, sent)
    try:
        panel = shown_cube(page, reads, time_zone_mismatch=LATER)
        page.locator(BUTTON).wait_for()
        assert page.locator(BUTTON).inner_text() == page.evaluate("t('cubes.rulesCorrect')"), "says what it does"
        page.locator(BUTTON).click()
        box = panel.locator(".confirm-box")
        want = page.evaluate("t('cubes.rulesConfirm', {serial: 'KEQ0000100', zone: 'Europe/Zurich'})")
        assert box.locator(".confirm-text").inner_text() == want, "the question names the Cube and the zone"
        assert "KEQ0000100" in want and ZONE in want, want
        assert box.locator(".confirm-yes").inner_text() == page.evaluate("t('cubes.rulesCorrect')"), "Yes says what it does"
        named_buttons(page, "Correct the rules' question")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        assert panel.locator(".confirm-box").count() == 0 and has_focus(page, BUTTON), "Cancel takes it back, the focus on the button"
        assert not sent, "and sends nothing"

        def yes(answer, status=200):
            page.locator(BUTTON).click()
            panel.locator(".confirm-box .confirm-yes").click()
            assert wait_held(page, held), "Yes sends the POST"
            assert held[0].request.url.endswith("/api/v1/cubes/KEQ0000100/time-zone") and held[0].request.post_data is None, "to the route, no body"
            assert_busy(page, PAGE_PANEL + " .confirm-box .confirm-yes", "Yes")
            answer_all(held, answer, status)

        def says(want, kind):
            assert wait_until(page, "document.getElementById('cube-page-msg').textContent === %s" % json.dumps(want), 5), f"the line: {want!r}"
            assert kind in (page.locator("#cube-page-msg").get_attribute("class") or ""), kind
            assert wait_until(page, "!document.querySelector(%s)" % json.dumps(PAGE_PANEL + " .confirm-box"), 5), "the question gone"

        taken = page.evaluate("t('cubes.rulesTaken', {serial: 'KEQ0000100', zone: 'Europe/Zurich'})")
        yes(DONE)
        says(taken, "ok")
        assert page.locator(PAGE_PANEL + " .cube-zone-state .notice").count() == 1, "the notice stays until the Cube is read again without it"
        yes(dict(DONE, shift_s=-3600))
        says(taken + " " + page.evaluate("t('cubes.rulesShift', {by: fmtUnit(1, 'hour')})"), "ok")
        yes(dict(DONE, accepted=False))
        says(page.evaluate("t('cubes.failed', {serial: 'KEQ0000100', error: t('cubes.rulesNotTaken')})"), "bad")
        yes({"error": "the Cube is not reachable"}, 502)
        says(page.evaluate("t('cubes.failed', {serial: 'KEQ0000100', error: 'the Cube is not reachable'})"), "bad")
    finally:
        unhold(page, ZONE_ROUTE, held)
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


LOG_SAYS = {
    "en": "Cube's time zone rules corrected KEQ0000000: time zone rules winter GMT → winter CET, by Anna",
    "de": "Zeitzonenregeln des Cubes korrigiert KEQ0000000: Zeitzonenregeln winter GMT → winter CET, durch Anna",
}


def test_the_log_says_the_rules_were_corrected(page, case, reads):
    """The correction's change line names what was done and what changed,
    from and to, as the server keeps them."""
    show_view(page, "log")
    isolate_log(page, reads)
    wait_log_live(page)
    page.evaluate("""() => state.events.dispatchEvent(new MessageEvent("change", { data: JSON.stringify({
      kind: "change", source: "config", level: "info", time: new Date().toISOString(),
      summary: { action: "cube.time_zone", target: "cube:KEQ0000000", changes: { time_zone_rules: { from: "winter GMT", to: "winter CET" } } },
      by: { name: "anna", display_name: "Anna" } }) }))""")
    assert wait_until(page, "document.querySelectorAll('#log-lines .log-line.kind-change').length > 0", 5), "the change line"
    text = page.locator("#log-lines .log-line.kind-change").first.locator(".log-text").inner_text()
    assert text == LOG_SAYS[case.lang], f"the change: {text}"
    show_view(page, "tiles")


def test_the_button_gone_takes_its_question_and_gives_the_focus_to_the_head(page, case, reads):
    """Where a read of the Cubes takes the mismatch away while Correct the
    rules has the focus or asks, the panel's head takes the focus, which
    would else be on the page's body, and the question is closed: it does not
    come back with a mismatch that comes again. A focus elsewhere stays."""
    head = PAGE_PANEL + " > summary"

    def differs(m):
        reads.cube("KEQ0000100", time_zone_mismatch=m)
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(%s) === %s" % (json.dumps(BUTTON), json.dumps(bool(m))), 5), "the button as the read says"

    try:
        panel = shown_cube(page, reads, time_zone_mismatch=LATER)
        page.locator(BUTTON).focus()
        differs(None)
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(head), 5), "the focus on the panel's head"
        differs(LATER)
        page.locator(BUTTON).click()
        panel.locator(".confirm-box").wait_for()
        differs(None)
        assert panel.locator(".confirm-box").count() == 0, "the question goes with the button"
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(head), 5), "the focus on the panel's head"
        differs(LATER)
        assert panel.locator(".confirm-box").count() == 0, "and does not come back by itself"
        name = page.locator(PAGE_PANEL + " [name=name]")
        name.focus()
        differs(None)
        assert has_focus(page, PAGE_PANEL + " [name=name]"), "a focus elsewhere stays"
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_the_servers_refusals_and_a_cube_gone_meanwhile(page, case, reads, watch):
    """The line words the route's 409s by their codes; an answer for a Cube
    removed while the request ran breaks nothing."""
    watch.expected.append(("/time-zone", 409))
    held, sent = [], []
    hold(page, ZONE_ROUTE, "POST", held, sent)
    try:
        panel = shown_cube(page, reads, time_zone_mismatch=LATER)
        for code in ("cube_zone_not_named", "cube_zone_unfit"):
            page.locator(BUTTON).click()
            panel.locator(".confirm-box .confirm-yes").click()
            assert wait_held(page, held), "Yes sends the POST"
            answer_all(held, {"error": "refused", "code": code, "params": {"zone": "UTC"}}, 409)
            want = page.evaluate("(c) => t('cubes.failed', {serial: 'KEQ0000100', error: t('err.' + c, {zone: 'UTC'})})", code)
            assert wait_until(page, "document.getElementById('cube-page-msg').textContent === %s" % json.dumps(want), 5), f"{code}: {want!r}"
        page.locator(BUTTON).click()
        panel.locator(".confirm-box .confirm-yes").click()
        assert wait_held(page, held), "Yes sends the POST"
        reads.change(CUBES, lambda body: [])
        page.evaluate("loadCubes()")
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(PAGE_PANEL), 5), "the Cube gone"
        answer_all(held, DONE)
        want = page.evaluate("t('cubes.rulesTaken', {serial: 'KEQ0000100', zone: 'Europe/Zurich'})")
        assert wait_until(page, "document.getElementById('cube-page-msg').textContent.includes(%s)" % json.dumps(want), 5), "and said to have taken them"
    finally:
        unhold(page, ZONE_ROUTE, held)
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_correcting_the_rules_needs_cubes(page, case, reads):
    """A role without cubes sees the notice and no button."""
    stub_me(page, ["read", "preferences", "restart", "pair"])
    try:
        assert wait_until(page, "document.body.classList.contains('no-cubes')", 5), "no cubes"
        panel = shown_cube(page, reads, time_zone_mismatch=LATER)
        assert notice_says(page, difference(page, "cubes.zoneAheadLater", LATER)), "the notice"
        assert panel.locator(".cube-zone-fix button").count() == 0, "no button without cubes"
        dots_button(panel, own=True)  # the panel is otherwise as it is
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
        assert wait_until(page, "!document.body.classList.contains('no-cubes')", 5), "the owner's again"
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")
