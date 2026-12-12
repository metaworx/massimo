# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The menu ⋯ (ui/src/shared/dots.tsx; AP Dropdowns, Block 5). A row of a
user's sessions and keys reads top down: its kind and id with ⋯ at the right
end of that line, its name, what else it says, when it was last used, and a
line after it. ⋯ holds what the row offers, in a user's panel and in My
profile: Change…, New secret and Revoke for an API key, Revoke alone for a
session, and the settings file's key has no ⋯. A Cube backup's row has ⋯ at
the right of its first line, holding Download, Restore…, Compare with the one
before and Delete, and turns while one of them runs. The arrow keys move
between the items, of a room tile's ⋯ too, Escape gives the focus back to ⋯,
and so does a choice. Its button is filled with the grey of the section
heads and outlined by the line, a step toward the text colour hovered or
open, in the light set and the dark (AP Dropdowns v1.3, Block 7)."""
from conftest import api_call, backup_key_made, backups_cleaned
from helpers import (BACKUPS_API, BACKUPS_KEEP, BACKUP_TARGETS_API, choose_dots, data_path, dots_button, first_thermostat_room, has_focus, hold, in_tile,
                     named_buttons, open_by_key, revoke_keys, scroll_width, settled, show_view, undo, unhold, wait_held, wait_until)

SERIAL = "KEQ0000100"
BOX = "#cube-backup .backup-box"
OPERATOR = ".user-panel[data-name='operator']"

# A key's row: where its parts lie against each other, and the line after it.
ROW = """(li) => {
  const at = (s) => li.querySelector(s).getBoundingClientRect();
  const row = li.getBoundingClientRect(), what = at('.token-what'), dots = at('.token-menu > summary'), name = at('.token-label');
  const details = at('.token-details'), used = at('.token-used'), line = getComputedStyle(li);
  return {
    order: [what, name, details, used].every((r, i, all) => !i || r.top >= all[i - 1].bottom - 1) && used.bottom <= row.bottom,
    dotsRight: Math.abs(dots.right - row.right) < 1.5,
    dotsFirst: dots.top < name.top && dots.left >= what.right - 1,
    line: line.borderBottomStyle === 'solid' && parseFloat(line.borderBottomWidth) >= 1,
    details: li.querySelector('.token-details').textContent,
  };
}"""

# A backup's row: ⋯ at the right end, level with the first thing its first line says.
BACKUP_ROW = """(row) => {
  const r = row.getBoundingClientRect(), dots = row.querySelector('.backup-menu > summary').getBoundingClientRect();
  const when = row.querySelector('.backup-when').getBoundingClientRect(), head = row.querySelector('.backup-head').getBoundingClientRect();
  return { right: Math.abs(dots.right - r.right) < 1.5, level: Math.abs((dots.top + dots.bottom) / 2 - (when.top + when.bottom) / 2) < 6,
           beside: dots.left >= head.right - 1 };
}"""

# ⋯'s fill, text and border as the page computes them, with what the
# page's variables make of them: a probe element takes each colour as the
# browser serialises it, so that the two compare as strings whichever form
# (rgb(), color()) it uses.
FILL = """(button) => {
  const probe = document.createElement('i');
  document.body.append(probe);
  const as = (prop, css) => { probe.style[prop] = css; return getComputedStyle(probe)[prop]; };
  const style = getComputedStyle(button);
  const got = {
    fill: style.backgroundColor,
    head: as('backgroundColor', 'var(--card-head)'),
    mixed: as('backgroundColor', 'color-mix(in srgb, var(--card-head) 85%, var(--fg))'),
    ink: style.color,
    fg: as('color', 'var(--fg)'),
    line: as('backgroundColor', 'var(--line)'),
    borders: ['Top', 'Right', 'Bottom', 'Left'].map((s) => [style['border' + s + 'Width'], style['border' + s + 'Style'], style['border' + s + 'Color']].join(' ')),
  };
  probe.remove();
  return got;
}"""


def offers(page, row, keys):
    """⋯ of row opened by its click holds the texts of keys, in their order,
    and nothing else; Escape closes it, the focus back on ⋯."""
    button = dots_button(row)
    button.click()
    items = row.locator("details.dots .menu-items button")
    items.first.wait_for(state="visible")
    got, want = items.all_inner_texts(), page.evaluate("(keys) => keys.map((k) => t(k))", keys)
    assert got == want, f"the menu holds {want}, not {got}"
    page.keyboard.press("Escape")
    items.first.wait_for(state="hidden")
    assert button.evaluate("(b) => b === document.activeElement"), "Escape gives the focus back to ⋯"


def hangs_from(page, button, box, what):
    """The box lies under ⋯, button, its right edge in line with the button's;
    where the window lacks the room for that to the left, as at 390 px for a
    box as wide as the window lets it be, it starts 16 px from its left."""
    def look():
        return button.bounding_box(), box.bounding_box()

    def placed(got):
        dots, r = got
        left = max(16, dots["x"] + dots["width"] - r["width"])
        return r["y"] >= dots["y"] + dots["height"] - 1 and abs(r["x"] - left) <= 1

    ok, got = settled(page, look, placed)
    assert ok, f"{what}: under ⋯, their right edges in line: {got}"


def test_a_keys_row_reads_top_down(page, case):
    """An API key with an end date and held to addresses: its kind and id with
    ⋯ at the right end of that line, its name under them, then when it ends
    and where from, "last used" last, and a line after the row; at 390 px in
    every language too."""
    prefix = f"ui-test-dots-row-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens",
                   {"label": prefix + "phone", "expires_at": "2031-02-03T12:30:00Z", "allowed_from": ["192.0.2.0/24"]})
    try:
        show_view(page, "system")
        page.locator(OPERATOR + " > summary").click()
        row = page.locator(f"{OPERATOR} .user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        assert row.locator(".token-label").inner_text() == prefix + "phone", "its name on a line of its own"
        langs = ("en", "de", "fr", "it", "nl", "pl") if case.width == 390 else (case.lang,)
        for lang in langs:
            page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
            got = row.evaluate(ROW)
            assert got["order"], f"{lang}: kind, name, details and last used, top down: {got}"
            assert got["dotsRight"] and got["dotsFirst"], f"{lang}: ⋯ at the right end of the first line: {got}"
            assert got["line"], f"{lang}: a line after the row: {got}"
            ends, only = page.evaluate("[t('users.keyEnds', { date: '|' }).split('|')[0], t('users.keyOnlyFrom', { list: '192.0.2.0/24' })]")
            # made by the key it was made with, then when it ends, then where from
            parts = got["details"].split(" · ")
            assert len(parts) == 3 and parts[1].startswith(ends) and parts[2] == only, f"{lang}: made by, ends, only from: {got['details']!r}"
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
        assert dots_button(row).get_attribute("aria-label") == page.evaluate("(l) => t('users.menuLabel', { label: l })", prefix + "phone"), \
            "⋯ named after the key"
        named_buttons(page, "System settings → Users, the rows")
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_a_rows_menu_holds_what_the_row_offers(page, case, after_pages):
    """A live API key's ⋯ holds Change…, New secret and Revoke, a session's
    Revoke alone, in a user's panel; in My profile the same of a key of one's
    own, and the settings file's key has no ⋯. The arrow keys move between
    the items; the Revoke they reach asks under ⋯, the focus on its action,
    and Escape there gives the focus back to ⋯. Chosen by a click it does the
    same. The question and Change…'s form end where ⋯ does."""
    prefix = f"ui-test-dots-menu-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "key"})
    session = f"session-of-{prefix}"  # out of the prefix: it goes with its key
    api_call("POST", "api/v1/login/key", {"label": session}, token=key["token"])
    own = api_call("POST", "api/v1/users/owner/tokens", {"label": prefix + "own"})
    after_pages(lambda: undo("the owner's key", lambda: api_call("DELETE", "api/v1/users/owner/tokens/%d" % own["id"])))
    all_three = ["users.changeKey", "users.newSecret", "users.revoke"]
    try:
        show_view(page, "system")
        page.locator(OPERATOR + " > summary").click()
        row = page.locator(f"{OPERATOR} .user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        offers(page, row, all_three)
        offers(page, page.locator(OPERATOR + " .user-tokens li", has_text=session), ["users.revoke"])

        show_view(page, "profile")
        mine = page.locator(f"#profile-tokens li[data-id='{own['id']}']")
        mine.wait_for()
        offers(page, mine, all_three)
        file_key = api_call("GET", "api/v1/me")["token"]["id"]
        held = page.locator(f"#profile-tokens li[data-id='{file_key}']")
        assert held.locator(".token-settings").is_visible() and held.locator("details").count() == 0, "the settings file's key has no ⋯"

        sel = f"#profile-tokens li[data-id='{own['id']}'] details.dots"
        open_by_key(page, sel, "ArrowDown", sel + " .change-key")
        for key_pressed, item in (("ArrowDown", ".new-secret"), ("ArrowDown", ".revoke-token"), ("ArrowDown", ".change-key"), ("ArrowUp", ".revoke-token")):
            page.keyboard.press(key_pressed)
            assert has_focus(page, f"{sel} {item}"), f"{key_pressed} reaches {item}"
        box = mine.locator(".confirm-box")
        for how, choose in (("by the keys", lambda: page.keyboard.press("Enter")), ("by a click", lambda: choose_dots(mine, ".revoke-token"))):
            choose()
            box.wait_for()
            assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), f"Revoke {how}: the focus on the action"
            hangs_from(page, dots_button(mine), box, f"Revoke {how}")
            page.keyboard.press("Escape")
            box.wait_for(state="detached")
            assert has_focus(page, sel + " > summary"), "Escape gives the focus back to ⋯"

        choose_dots(mine, ".change-key")
        form = mine.locator(".float", has=page.locator("form.token-change"))
        form.wait_for()
        hangs_from(page, dots_button(mine), form, "Change…'s form")
        page.keyboard.press("Escape")
        form.wait_for(state="hidden")
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_a_backups_row_menu(page, case):
    """A Cube backup's row has ⋯ at the right of its first line, holding
    Download, Restore…, Compare with the one before and Delete. While the
    comparison is read ⋯ turns and its item is off; the choice gave the focus
    back to ⋯. Delete asks under ⋯, ending where it does, the focus on its
    action, and Cancel gives the focus back to ⋯."""
    taken = [api_call("POST", f"api/v1/cubes/{SERIAL}/backups", {})["id"] for _ in range(2)]
    held = []
    diff = f"**/api/v1/cubes/{SERIAL}/backups/*/diff*"
    try:
        show_view(page, "cube")
        newest = f"{BOX} .backups-list .backup-row:first-child"
        row = page.locator(newest)
        row.wait_for()
        got = row.evaluate(BACKUP_ROW)
        assert all(got.values()), f"⋯ at the right end of the first line: {got}"
        offers(page, row, ["backup.downloadOne", "backup.restore", "backup.compare", "action.delete"])
        named_buttons(page, "a Cube backup's row")
        assert scroll_width(page) <= case.width, "no horizontal scroll"

        hold(page, diff, "GET", held, [])
        choose_dots(row, ".backup-row-compare")
        assert wait_held(page, held), "the comparison asked for"
        button = dots_button(row)
        assert button.get_attribute("aria-busy") == "true", "⋯ turns"
        assert row.locator(".backup-row-compare").is_disabled(), "its item off"
        assert has_focus(page, newest + " .backup-menu > summary"), "the focus back on ⋯"
        held.pop().fallback()
        row.locator(".backup-diff").wait_for()
        assert wait_until(page, f"!document.querySelector('{newest} .backup-menu > summary').hasAttribute('aria-busy')", 5), "⋯ rests"

        choose_dots(row, ".backup-row-delete")
        box = row.locator(".confirm-box")
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "Delete: the focus on the action"
        hangs_from(page, button, box, "Delete")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, newest + " .backup-menu > summary"), "Cancel gives the focus back to ⋯"
    finally:
        unhold(page, diff, held)
        for bid in taken:
            undo(f"the backup {bid}", lambda bid=bid: api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{bid}"))
    show_view(page, "tiles")


def test_a_room_tiles_menu_takes_the_arrow_keys(page, case):
    """A room tile's ⋯ opens by ArrowDown, the focus on Boost, and the arrow
    keys move between the items shown, round at the ends; Escape gives the
    focus back to ⋯."""
    room = first_thermostat_room(page)
    sel = in_tile(room, ".tile-head > details.dots")
    open_by_key(page, sel, "ArrowDown", sel + " .menu-boost")
    for key, item in (("ArrowDown", ".menu-lock"), ("ArrowUp", ".menu-boost"), ("ArrowUp", ".menu-repair"), ("ArrowDown", ".menu-boost")):
        page.keyboard.press(key)
        assert has_focus(page, f"{sel} {item}"), f"{key} reaches {item}"
    page.keyboard.press("Escape")
    assert wait_until(page, f"!document.querySelector(\"{sel}\").open", 5), "Escape closes it"
    assert has_focus(page, sel + " > summary"), "the focus back on ⋯"


def fills(page, button, where):
    """⋯, button, of where, in the light set and in the dark: its fill is
    --card-head and its border 1 px solid --line on every side, its text
    --fg; hovered, and open with the mouse away, its fill is the one mix of
    --card-head and --fg and differs from --card-head, the border still
    --line. --card-head differs between the two sets, so that both were
    taken."""
    heads = {}
    for mode in ("light", "dark"):
        page.emulate_media(color_scheme=mode)
        at = f"{where}, the {mode} set"
        page.mouse.move(0, 0)
        rest = button.evaluate(FILL)
        heads[mode] = rest["head"]
        assert rest["fill"] == rest["head"], f"{at}: filled with --card-head: {rest}"
        assert rest["borders"] == [f"1px solid {rest['line']}"] * 4, f"{at}: 1 px of --line on its four sides: {rest}"
        assert rest["ink"] == rest["fg"], f"{at}: its text --fg: {rest}"
        button.hover()
        hovered = button.evaluate(FILL)
        assert hovered["fill"] == hovered["mixed"] != hovered["head"], f"{at}: hovered, the mix of --card-head and --fg: {hovered}"
        assert hovered["borders"] == rest["borders"], f"{at}: hovered, the border is the line: {hovered}"
        button.click()
        page.mouse.move(0, 0)
        assert button.evaluate("(b) => b.parentElement.open"), f"{at}: ⋯ opened"
        opened = button.evaluate(FILL)
        assert opened["fill"] == opened["mixed"] != opened["head"], f"{at}: open, the mix of --card-head and --fg: {opened}"
        assert opened["borders"] == rest["borders"], f"{at}: open, the border is the line: {opened}"
        page.keyboard.press("Escape")
        ok, _ = settled(page, lambda: button.evaluate("(b) => b.parentElement.open"), lambda is_open: not is_open)
        assert ok, f"{at}: Escape closes it"
    assert heads["light"] != heads["dark"], f"{where}: the light and the dark set both taken: {heads}"


def test_the_dots_button_is_filled_with_the_grey_of_the_heads(page, case):
    """On a room tile's head, a key's row, a Cube backup's row and a server
    backup's head ⋯ is filled with --card-head and outlined by --line,
    hovered or open a step toward --fg of it, in the light and the dark
    set."""
    prefix = f"ui-test-dots-fill-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    backups_cleaned()
    backup_key_made()
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "key"})
    target = {"name": "Here", "kind": "local", "config": {"path": data_path(f"dots-fill-{case.width}-{case.lang}")}, "retention": BACKUPS_KEEP}
    api_call("POST", BACKUP_TARGETS_API, target)
    server_backup = api_call("POST", BACKUPS_API, {"target": "Here"})["backup"]
    taken = api_call("POST", f"api/v1/cubes/{SERIAL}/backups", {})["id"]
    try:
        room = first_thermostat_room(page)
        fills(page, page.locator(in_tile(room, ".tile-head > details.dots > summary")), "a room tile's head")

        show_view(page, "system")
        page.locator(OPERATOR + " > summary").click()
        row = page.locator(f"{OPERATOR} .user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        fills(page, dots_button(row), "a key's row")

        show_view(page, "cube")
        backup = page.locator(f"{BOX} .backups-list .backup-row:first-child")
        backup.wait_for()
        fills(page, dots_button(backup), "a Cube backup's row")

        show_view(page, "maint")
        fold = page.locator(f".sb-backup[data-uuid='{server_backup['uuid']}']")
        fold.wait_for()
        fills(page, fold.locator(":scope > summary .sb-backup-menu > summary"), "a server backup's head")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.emulate_media(color_scheme="light")
        revoke_keys(prefix)
        undo(f"the backup {taken}", lambda: api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{taken}"))
        backups_cleaned()
    show_view(page, "tiles")
