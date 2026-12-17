# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The week programme editor, <massimo-week-program> (week-program.js;
AP HomeAssistant v1.0, Block 3): the days edited together, "only this
day", the copy to other days, the resets, the 13 switch points and the
day's bar. Nothing is sent: each test leaves the editor with Cancel, and
the fake Cube's programme stays as the other tests expect it."""
from helpers import lacking_tooltip, safe_route, wait_until, first_tile, config_tab

DAYS = ["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"]


def day_button(tile, day):
    """The day's button in the row of days to edit."""
    return tile.locator(".prog-days button[data-day=%s]" % day)


def marked(tile, cls):
    """The days whose button in the row of days to edit has the class."""
    return [d for d in DAYS if cls in (day_button(tile, d).get_attribute("class") or "").split()]


def bump_first_temp(tile):
    """Changes the first switch point's temperature by half a degree."""
    temp = tile.locator(".prog-point input[type=number]").first
    was = float(temp.input_value())
    temp.fill("%g" % (was + 0.5 if was < 30 else was - 0.5))
    temp.press("Tab")


def only_on(tile):
    """Turns the "Only {day}" switch on, by its label, as a user does."""
    tile.locator("massimo-week-program label.switch").click()
    assert tile.locator("massimo-week-program label.switch input[type=checkbox]").is_checked(), "only is on"


def leave(tile):
    """Leaves the editor without sending."""
    tile.locator(".config-tabs .close").click()


def test_week_program_is_the_element(page, case):
    """The programme tab is the element, its parts in the form."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    editor = tile.locator(".config-body form massimo-week-program")
    assert editor.count() == 1, "the tab holds one <massimo-week-program>"
    for part in (".prog-days", ".prog-bar", ".prog-points", ".day-copy", ".prog-note"):
        assert editor.locator(part).count() == 1, f"the editor draws {part}"
    assert tile.locator(".config-body form .actions .prog-reset-day").count() == 1, "the resets are in the form's footer"
    seen, wrong = lacking_tooltip(page, "the programme tab")
    assert not wrong, "the − and + of a switch point have the page's tooltip, not a title (AP UiCleanup, Block 9):\n" + "\n".join(wrong)
    assert any(at.startswith("button.step.small") for at in seen), f"the switch points' − and + were looked at: {seen}"
    leave(tile)


def test_an_edit_goes_to_every_day_edited_together(page, case):
    """A day's click selects every day with the same programme; an edit
    then changes them all, and Reset all puts them back."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    day_button(tile, "monday").click()
    together = marked(tile, "selected")
    assert "monday" in together, "the edited day is among the selected"
    assert marked(tile, "editing") == ["monday"], "Monday is the day edited"
    bump_first_temp(tile)
    assert wait_until(page, "!!document.querySelector('.prog-days .day.dirty')", 5), "the edit marks days changed"
    assert marked(tile, "dirty") == together, "every day edited together changed"
    tile.locator(".prog-reset-all").click()
    assert marked(tile, "dirty") == [], "Reset all puts every day back"
    leave(tile)


def test_only_this_day_sets_the_day_apart(page, case):
    """With "Only {day}" on, an edit changes the day alone, which leaves
    the selection; Reset day puts it back."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    day_button(tile, "monday").click()
    only_on(tile)
    bump_first_temp(tile)
    assert wait_until(page, "!!document.querySelector('.prog-days .day.dirty')", 5), "the edit marks the day changed"
    assert marked(tile, "dirty") == ["monday"], "only Monday changed"
    assert marked(tile, "selected") == ["monday"], "Monday alone is selected"
    reset_day = tile.locator(".prog-reset-day")
    assert reset_day.is_enabled(), "Reset day is on for a changed day"
    reset_day.click()
    assert marked(tile, "dirty") == [], "Reset day puts the day back"
    assert reset_day.is_disabled(), "and turns itself off"
    leave(tile)


def test_copy_gives_a_day_the_edited_programme(page, case):
    """A day ticked in the copy section and copied gets the edited day's
    programme: it is changed too, and with "only" on it stays apart."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    day_button(tile, "monday").click()
    only_on(tile)
    bump_first_temp(tile)
    assert wait_until(page, "!!document.querySelector('.prog-days .day.dirty')", 5), "Monday changed"
    copy_days = tile.locator(".day-copy .day-bar.week button")
    tuesday = copy_days.nth(DAYS.index("tuesday"))
    assert tuesday.is_enabled(), "Tuesday, now different, can be ticked"
    tuesday.click()
    assert "chosen" in tile.locator(".day-copy .day-bar.week button").nth(1).get_attribute("class"), "Tuesday is ticked"
    tile.locator(".day-copy .day.copy").click()
    assert marked(tile, "dirty") == ["monday", "tuesday"], "Tuesday got Monday's programme"
    assert marked(tile, "selected") == ["monday"], "with only on, Tuesday stays apart"
    tile.locator(".prog-reset-all").click()
    leave(tile)


def test_a_day_holds_thirteen_switch_points(page, case):
    """+ adds a switch point until a day has 13, then it is gone; the bar
    has a segment per point."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    rows = tile.locator(".prog-point")
    assert tile.locator(".prog-bar .prog-seg").count() == rows.count(), "a segment per point"
    for _ in range(13):
        if rows.count() >= 13:
            break
        tile.locator(".prog-point").last.locator("button.step").click()
    assert rows.count() == 13, "13 switch points"
    assert tile.locator(".prog-point").last.locator("button.step").count() == 0, "no + at 13"
    assert tile.locator(".prog-bar .prog-seg").count() == 13, "the bar has 13 segments"
    tile.locator(".prog-reset-all").click()
    leave(tile)


def test_a_programme_changed_elsewhere_is_not_overwritten(page, case, watch):
    """Send names the tag of the programme loaded (If-Match); a 412, the
    programme changed elsewhere, sends nothing and keeps the edits, and
    its button loads the current programme. The 412 is the browser's
    stand-in for the server's, so that the fake Cube's programme stays."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    seen = {}
    watch.expected.append(("/program", 412))

    def refuse(route):
        seen["if_match"] = route.request.headers.get("if-match", "")
        route.fulfill(status=412, content_type="application/json",
                      body='{"error": "changed", "etag": "pchanged"}')

    safe_route(page, "**/rooms/*/program", lambda route: refuse(route) if route.request.method == "PUT" else route.continue_())
    try:
        day_button(tile, "monday").click()
        bump_first_temp(tile)
        tile.locator(".config-body form button[type=submit]").first.click()
        reload = tile.locator(".config-body .prog-reload")
        reload.wait_for()
        assert seen.get("if_match", "").startswith('"p'), "Send names the loaded programme's tag"
        assert marked(tile, "dirty"), "the edits stay until the reload"
        reload.click()
        assert wait_until(page, "!document.querySelector('.prog-days .day.dirty')", 5), "the reload drops the edits"
    finally:
        page.unroute("**/rooms/*/program")
    leave(tile)


def test_a_segment_at_off(page, case):
    """A switch point at 4.5 °C: its segment of the day's bar says OFF, as
    the devices' displays show it, its tooltip too, and the field keeps
    the number (AP RoomMajority, D14-A)."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    day_button(tile, "monday").click()
    times = tile.locator(".prog-point input[type=time]")
    until = times.first.input_value() if times.count() else "24:00"
    minutes = int(until[:2]) * 60 + int(until[3:5])
    temp = tile.locator(".prog-point input[type=number]").first
    temp.fill("4.5")
    temp.press("Tab")
    assert wait_until(page, "(document.querySelector('.room .prog-bar .prog-seg') || {}).title?.endsWith(': OFF')", 5), \
        f"the segment's tooltip: {tile.locator('.prog-bar .prog-seg').first.get_attribute('title')!r}"
    label = tile.locator(".prog-bar .prog-seg").first.inner_text()
    assert label == ("OFF" if minutes >= 120 else ""), f"its label, where it is wide enough ({minutes} min): {label!r}"
    assert tile.locator(".prog-point input[type=number]").first.input_value() == "4.5", "the field keeps the number"
    tile.locator(".prog-reset-all").click()
    leave(tile)


def test_a_programme_that_cannot_be_read_is_not_offered(page, case, watch):
    """A week programme whose read fails (a 500) is not shown as a flat
    week: the Program and Copy tabs say so, the editor is not drawn,
    "Week programme" is off on Copy, and nothing is sent."""
    tile, _ = first_tile(page)
    watch.expected.append(("/program", 500))
    sent = []

    def answer(route):
        if route.request.method == "GET":
            route.fulfill(status=500, content_type="application/json", body='{"error": "boom"}')
            return
        sent.append(route.request.method)
        route.continue_()

    safe_route(page, "**/rooms/*/program", answer)
    try:
        line = page.evaluate("t('prog.cannotLoad', {error: ''})").strip()
        config_tab(tile, "program")
        text = tile.locator(".config-body form .tile-result.bad").inner_text()
        assert text.startswith(line), f"the Program tab says the programme could not be read: {text!r}"
        assert tile.locator("massimo-week-program").count() == 0, "no editor is drawn"
        assert tile.locator(".config-body form button[type=submit]").is_disabled(), "Send is off"
        config_tab(tile, "copy")
        text = tile.locator(".config-body form .tile-result.bad").inner_text()
        assert text.startswith(line), f"the Copy tab says so too: {text!r}"
        program = tile.locator(".config-body .choices").nth(1).locator("input[type=checkbox]").nth(1)
        assert program.is_disabled() and not program.is_checked(), "the week programme is not offered"
        assert sent == [], f"nothing is written to the programme: {sent}"
    finally:
        page.unroute("**/rooms/*/program")
    leave(tile)
