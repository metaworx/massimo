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
open, in the light set and the dark (AP Dropdowns v1.3, Block 7).
AP Dropdowns v1.3, Block 11: a linked account's row, in My profile and in a
manager's Users panel, has ⋯ at the right end of its first line, holding
Change… (the manager's, for an account no sign-in used yet), Link {name} again
(My profile's, for a bound account at an enabled provider) and Remove, last;
a device of Notifications' Your devices has ⋯ holding Remove, which asks
nothing and turns ⋯ while it runs; Appearance's title row has ⋯ in the column's
cell, its right end, holding Customise…, Export and Import…, flush right where
the settings do not follow the user (AP Dropdowns v1.3, D27-B). A row that goes
gives the focus to the next row's ⋯, else to the section's title."""
import json

from conftest import URL, api_call, backup_key_made, backups_cleaned
from helpers import (BACKUPS_API, BACKUPS_KEEP, BACKUP_TARGETS_API, OIDC_CLIENT_ID, OIDC_SECRET, animations_done, choose_dots, data_path, dots_button,
                     first_thermostat_room, has_focus, hold, in_tile, named_buttons, open_by_key, own_id, own_page, remove_user, revoke_keys, scroll_width,
                     settled, show_view, sign_in, slide_choice, undo, unhold, wait_held, wait_rooms, wait_until)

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
    and nothing else (a key is a page key, or a pair of one and its
    arguments); Escape closes it, the focus back on ⋯."""
    button = dots_button(row)
    button.click()
    items = row.locator("details.dots .menu-items button")
    items.first.wait_for(state="visible")
    got, want = items.all_inner_texts(), page.evaluate("(keys) => keys.map((k) => Array.isArray(k) ? t(k[0], k[1]) : t(k))", keys)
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


# --- AP Dropdowns v1.3, Block 11: linked accounts, devices, Appearance ------------

USER_PANEL = ".user-panel[data-name='%s']"

# A linked account's row: ⋯ at the right end of its first line, whatever that
# line holds, and what the provider said under it.
IDENTITY_ROW = """(li) => {
  const at = (s) => li.querySelector(s).getBoundingClientRect();
  const row = li.getBoundingClientRect(), what = at('.identity-what'), dots = at('.identity-menu > summary'), details = at('.identity-details');
  return {
    dotsRight: Math.abs(dots.right - row.right) < 1.5,
    dotsTop: dots.top - row.top < 6,
    beside: dots.left >= what.right - 1,
    below: details.top >= what.bottom - 1 && details.top >= dots.bottom - 1,
  };
}"""

# A device's row: ⋯ at the right end of the name's line, the facts under it.
DEVICE_ROW = """(row) => {
  const at = (s) => row.querySelector(s).getBoundingClientRect();
  const r = row.getBoundingClientRect(), name = at('.notify-device-name'), dots = at('.notify-device-menu > summary'), facts = at(':scope > p');
  return {
    dotsRight: Math.abs(dots.right - r.right) < 1.5,
    beside: dots.left >= name.right - 1,
    above: dots.bottom <= facts.top + 1,
  };
}"""

PROVIDERS = [{"key": "cloud", "name": "Cloud"}, {"key": "second", "name": "Second"}]

# What a push subscription needs of its keys: made in the page, as test_notifications makes them.
PUSH_KEYS = """async () => {
  const pair = await crypto.subtle.generateKey({ name: "ECDH", namedCurve: "P-256" }, true, ["deriveBits"]);
  const raw = new Uint8Array(await crypto.subtle.exportKey("raw", pair.publicKey));
  const b64 = (b) => btoa(String.fromCharCode(...b)).replace(/\\+/g, "-").replace(/\\//g, "_").replace(/=+$/, "");
  return { p256dh: b64(raw), auth: b64(crypto.getRandomValues(new Uint8Array(16))) };
}"""


def identity(i, provider, email, bound=True, used=True):
    """An identity as the server reads it, at provider, bound or waiting for
    its first sign-in, used by a sign-in or not."""
    got = {"id": i, "provider": provider, "email": email, "subject": f"sub-{i}" if bound else "", "bound": bound, "name": "", "username": "",
           "created_at": "2026-11-20T08:00:00Z"}
    if bound:
        got["bound_at"] = "2026-11-21T08:00:00Z"
    if used:
        got["last_used_at"] = "2026-12-01T08:00:00Z"
    return got


def test_a_linked_accounts_row_menu(page, case, reads):
    """In My profile a linked account's row has ⋯ at the right end of its
    first line, also where the account is long: Link {name} again for a bound
    account at an enabled provider, then Remove, last, and Remove alone for
    an account that waits for its first sign-in or whose provider is not
    enabled; a user changes none of its own. Link {name} stays under the list
    for a provider with no linked account, the group's ⓘ in the title's row.
    Remove asks under ⋯, the focus on its action, and Escape gives it back to
    ⋯. Link again turns ⋯ and its item is off while the link starts. In a
    manager's Users panel the same rows have Change…, first, for an account
    no sign-in used yet, whose form floats from ⋯ and ends where it does, and
    no Link again."""
    long = "a-very-long-account-name-that-wraps-in-the-narrow-window@example.org"
    mine = [identity(9001, "cloud", "mine@example.org"), identity(9002, "second", long, bound=False, used=False), identity(9003, "retired", "old@example.org")]
    theirs = [identity(9101, "cloud", long, bound=False, used=False), identity(9102, "cloud", "used@example.org")]
    reads.change("**/api/v1/login/providers", lambda body: PROVIDERS)
    reads.change("**/api/v1/me/profile/identities", lambda body: mine)
    reads.change("**/api/v1/users/operator/identities", lambda body: theirs)
    remove, link_url = "users.identityRemove", "**/api/v1/me/profile/identities/link/cloud"
    held, sent = [], []
    try:
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
        show_view(page, "profile")
        box = page.locator("#profile-identities .user-identities-box")
        row = lambda i: box.locator(f"li[data-id='{i}']")
        row(9001).wait_for()
        offers(page, row(9001), [["profile.linkAgain", {"name": "Cloud"}], remove])
        offers(page, row(9002), [remove])
        offers(page, row(9003), [remove])
        assert animations_done(page, "#profile-identities"), "the menus' closing is done before the rows are measured"
        for i in (9001, 9002, 9003):
            got = row(i).evaluate(IDENTITY_ROW)
            assert all(got.values()), f"{i}: ⋯ at the right end of the first line, what the provider said under it: {got}"
            assert row(i).locator(".change-identity").count() == 0, f"{i}: a user does not change its own"
        assert row(9003).locator(".identity-provider").inner_text() == "retired", "a provider that is not enabled is named by its key"
        links = box.locator(".profile-link-buttons button[data-provider]")
        assert links.evaluate_all("(bs) => bs.map((b) => b.dataset.provider)") == ["second"], "Link under the list for the provider with no linked account alone"
        assert links.first.inner_text() == page.evaluate("t('profile.link', { name: 'Second' })"), "named by its provider"
        title = box.locator(":scope > h4.group-title")
        asking = title.locator(".help-btn")
        assert asking.count() == 1 and box.locator(".profile-link-buttons .help-btn").count() == 0, "the group's ⓘ in the title's row, not behind the buttons"
        assert title.evaluate("(h, id) => h.nextElementSibling.id === id", asking.get_attribute("aria-controls")), "its text under the title"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "My profile's linked accounts")

        choose_dots(row(9001), ".remove-identity")
        question = row(9001).locator(".confirm-box")
        question.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "Remove asks, the focus on its action"
        hangs_from(page, dots_button(row(9001)), question, "Remove")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        page.keyboard.press("Escape")
        question.wait_for(state="detached")
        assert has_focus(page, "#profile-identities li[data-id='9001'] .identity-menu > summary"), "Escape gives the focus back to ⋯"

        hold(page, link_url, "POST", held, sent)
        choose_dots(row(9001), ".link-again")
        assert wait_held(page, held), "the link starts"
        assert "redirect" in sent[0], f"the page's own address asked for: {sent}"
        assert dots_button(row(9001)).get_attribute("aria-busy") == "true", "⋯ turns while the link starts"
        assert row(9001).locator(".link-again").is_disabled(), "its item off"
        assert has_focus(page, "#profile-identities li[data-id='9001'] .identity-menu > summary"), "the focus back on ⋯"
        held.pop().fulfill(status=200, content_type="application/json", body=json.dumps({"url": page.url}))  # this very address: the page stays
        assert wait_until(page, "!document.querySelector(\"#profile-identities li[data-id='9001'] .identity-menu > summary\").hasAttribute('aria-busy')", 5), "⋯ rests"

        show_view(page, "system")
        panel = page.locator(OPERATOR)
        panel.wait_for()
        if not panel.evaluate("(d) => d.open"):
            panel.locator(":scope > summary").click()
        theirs_row = lambda i: panel.locator(f".user-identities li[data-id='{i}']")
        theirs_row(9101).wait_for()
        offers(page, theirs_row(9101), ["users.identityChange", remove])
        offers(page, theirs_row(9102), [remove])
        assert animations_done(page, OPERATOR), "the panel's opening and the menus' closing are done before the rows are measured"
        for i in (9101, 9102):
            got = theirs_row(i).evaluate(IDENTITY_ROW)
            assert all(got.values()), f"{i}: ⋯ at the right end of the first line: {got}"
            assert theirs_row(i).locator(".link-again").count() == 0, f"{i}: no Link again in a manager's panel"
        assert scroll_width(page) <= case.width, "no horizontal scroll in the panel"
        named_buttons(page, "a user's panel's linked accounts")

        two = theirs_row(9101)
        form = two.locator(".float", has=page.locator("form.identity-change"))
        summary = OPERATOR + " li[data-id='9101'] .identity-menu > summary"
        choose_dots(two, ".change-identity")
        form.wait_for(state="visible")
        hangs_from(page, dots_button(two), form, "Change…'s form")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the form"
        page.keyboard.press("Escape")
        form.wait_for(state="hidden")
        assert has_focus(page, summary), "Escape gives the focus back to ⋯"
        choose_dots(two, ".change-identity")
        form.wait_for(state="visible")
        form.locator(".form-cancel").click()
        form.wait_for(state="hidden")
        assert has_focus(page, summary), "Cancel gives the focus back to ⋯"
    finally:
        unhold(page, link_url, held)
        for pattern in ("**/api/v1/login/providers", "**/api/v1/me/profile/identities", "**/api/v1/users/operator/identities"):
            reads.clear(pattern)
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
    show_view(page, "tiles")


def test_a_linked_account_that_goes_leaves_the_focus_on_the_next_row(page, case, provider, after_pages):
    """A linked account of a user's, in a manager's panel, goes while its menu
    is open (removed in another browser, the list read again): the menu closes
    and the focus is on the next row's ⋯. The next row removed by its own
    Remove and Yes, the focus goes to the section's title."""
    user = f"dots-go-{case.width}-{case.lang}"
    keys = [f"dgoa{case.width}{case.lang}", f"dgob{case.width}{case.lang}"]
    after_pages(lambda: remove_user(user))
    undo(f"the user {user}", lambda: api_call("DELETE", "api/v1/users/" + user))
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer", "password": "admin-pass-1"})
    for n, key in enumerate(keys):
        undo(f"the provider {key}", lambda key=key: api_call("DELETE", f"api/v1/providers/{key}"))
        api_call("POST", "api/v1/providers", {"key": key, "name": "Gone " + "AB"[n], "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
        after_pages(lambda key=key: undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}")))
        api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "email": f"go{n}-{case.width}{case.lang}@example.org"})
    page.goto(URL)  # the enabled providers read again
    wait_rooms(page)
    show_view(page, "system")
    own = USER_PANEL % user
    panel = page.locator(own)
    panel.wait_for()
    panel.locator(":scope > summary").click()
    rows = panel.locator(".user-identities li[data-id]")
    rows.nth(1).wait_for()
    ids = rows.evaluate_all("(ls) => ls.map((l) => l.dataset.id)")
    assert len(ids) == 2, f"two linked accounts: {ids}"
    first, second = (panel.locator(f".user-identities li[data-id='{i}']") for i in ids)
    at = lambda i: f"{own} .user-identities li[data-id='{i}']"

    open_by_key(page, at(ids[0]) + " details.dots", "ArrowDown", at(ids[0]) + " .change-identity")
    api_call("DELETE", f"api/v1/users/{user}/identities/{ids[0]}")
    page.evaluate("MassimoParts.users.load()")
    first.wait_for(state="detached")
    assert page.evaluate("document.querySelectorAll('details.dots[open]').length") == 0, "no menu left open"
    assert page.locator(".menu-items:visible").count() == 0, "and no box of it"
    assert has_focus(page, at(ids[1]) + " .identity-menu > summary"), "the focus on the next row's ⋯"

    choose_dots(second, ".remove-identity")
    question = second.locator(".confirm-box")
    question.wait_for()
    question.locator(".confirm-yes").click()
    second.wait_for(state="detached")
    assert has_focus(page, f"{own} .user-identities-box > h4.group-title"), "the last row gone, the focus on the section's title"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_the_last_linked_account_gone_leaves_the_focus_on_the_cards_head(page, case, provider, reads, after_pages):
    """My profile shows nothing of Linked accounts where the user has none
    and no provider is enabled to link (the page reads none: stubbed), so that
    the box and its title go with the last account: the focus, which its Remove
    and Yes had, stays in the card, on My profile's head button, not on a
    title that is removed after it is given the focus."""
    key = f"dgone{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    after_pages(lambda: undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}")))
    api_call("POST", "api/v1/providers", {"key": key, "name": "Gone", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    me = page.evaluate("state.me.user.name")
    api_call("POST", f"api/v1/users/{me}/identities", {"provider": key, "email": f"last-{case.width}{case.lang}@example.org"})
    reads.change("**/api/v1/login/providers", lambda body: [])
    try:
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
        show_view(page, "profile")
        box = page.locator("#profile-identities .user-identities-box")
        row = box.locator("li[data-id]")
        row.wait_for()
        assert row.locator(".link-again").count() == 0, "no provider enabled: no Link again"
        choose_dots(row, ".remove-identity")
        question = row.locator(".confirm-box")
        question.wait_for()
        question.locator(".confirm-yes").click()
        box.wait_for(state="detached")
        assert page.locator("#profile-identities .user-identities-box").count() == 0, "nothing of Linked accounts is drawn"
        assert page.evaluate("document.activeElement === document.querySelector('#profile .section-fold')"), "the focus on the card's head, which stays"
        assert not [i for i in api_call("GET", f"api/v1/users/{me}/identities") if i["provider"] == key], "the account is removed"
    finally:
        reads.clear("**/api/v1/login/providers")
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
    show_view(page, "tiles")


def two_devices(page, case, after_pages):
    """Two devices of the user's other than this browser, made for the test
    and removed after it, Notifications shown with them; their labels in the
    order the page lists them in."""
    labels = [f"ui-test dots {n} {case.width}-{case.lang}" for n in "AB"]

    def forget():
        for s in api_call("GET", "api/v1/me/push") or []:
            if "/push/ui-test/dots-" in s["endpoint"]:
                api_call("DELETE", f"api/v1/me/push/{s['id']}")

    after_pages(forget)
    made = page.evaluate(PUSH_KEYS)
    for n, label in enumerate(labels):
        api_call("POST", "api/v1/me/push", {"endpoint": f"http://127.0.0.1:9/push/ui-test/dots-{n}-{own_id()}", "keys": made, "label": label})
    show_view(page, "notify")
    page.locator("#notify-devices .notify-device", has_text=labels[0]).wait_for()
    assert page.locator("#notify-devices .notify-device").count() == 2, "the two devices alone"
    names = page.locator("#notify-devices .notify-device-name").all_inner_texts()
    return sorted(labels, key=lambda label: next(i for i, n in enumerate(names) if label in n))


def device_title(page):
    """The title of Your devices."""
    return page.locator("#notify-body > h4.group-title", has_text=page.evaluate("t('notify.devices')"))


def test_a_device_that_goes_leaves_the_focus_on_the_next_row(page, case, after_pages):
    """A device removed in another browser, its menu open, the focus in it,
    and the devices read again (the page shown again, which the test sends
    as the page itself does): the menu closes with its row, and the focus is
    on the next device's ⋯; that one gone as well, with its menu open, it is
    on the title of Your devices."""
    first, second = two_devices(page, case, after_pages)
    device = lambda label: page.locator("#notify-devices .notify-device", has_text=label)

    def goes(label):
        """label's device removed by the API, and the page asked to read the devices again."""
        gone = [s["id"] for s in api_call("GET", "api/v1/me/push") if s["label"] == label]
        api_call("DELETE", f"api/v1/me/push/{gone[0]}")
        page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'me' }))")
        device(label).wait_for(state="detached")

    top = "#notify-devices > .notify-device:first-child"  # the first of those that are left
    open_by_key(page, top + " details.dots", "ArrowDown", top + " .remove-device")
    goes(first)
    assert page.evaluate("document.querySelectorAll('details.dots[open]').length") == 0, "no menu left open"
    assert page.locator(".menu-items:visible").count() == 0, "and no box of it"
    assert dots_button(device(second)).evaluate("(b) => b === document.activeElement"), "the focus on the next device's ⋯"

    open_by_key(page, top + " details.dots", "ArrowDown", top + " .remove-device")
    goes(second)
    assert page.locator(".menu-items:visible").count() == 0, "no box of it"
    assert device_title(page).evaluate("(h) => h === document.activeElement"), "the last device gone, the focus on the section's title"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_a_devices_row_menu(page, case, after_pages):
    """A device of the user's, in Notifications' Your devices, has ⋯ at the
    right end of its name's line, holding Remove alone. It asks nothing, turns
    ⋯ and goes off while it runs, and the row goes once the devices are read
    again, the focus on the next device's ⋯; the last one gone, on the
    section's title."""
    first, second = two_devices(page, case, after_pages)
    device = lambda label: page.locator("#notify-devices .notify-device", has_text=label)
    for label in (first, second):
        offers(page, device(label), ["notify.remove"])
        assert animations_done(page, "#notify-devices"), "the menu's closing is done before the row is measured"
        got = device(label).evaluate(DEVICE_ROW)
        assert all(got.values()), f"⋯ at the right end of the name's line, the facts under it: {got}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "Notifications' devices")

    url = "**/api/v1/me/push/*"
    held, sent = [], []
    hold(page, url, "DELETE", held, sent)
    try:
        choose_dots(device(first), ".remove-device")
        assert wait_held(page, held), "Remove sends"
        assert device(first).locator(".confirm-box").count() == 0, "it asks nothing"
        assert dots_button(device(first)).get_attribute("aria-busy") == "true", "⋯ turns while it runs"
        assert device(first).locator(".remove-device").is_disabled(), "its item off"
        held.pop().continue_()
        device(first).wait_for(state="detached")
        assert dots_button(device(second)).evaluate("(b) => b === document.activeElement"), "the focus on the next device's ⋯"
    finally:
        unhold(page, url, held)
    choose_dots(device(second), ".remove-device")
    device(second).wait_for(state="detached")
    title = page.locator("#notify-body > h4.group-title", has_text=page.evaluate("t('notify.devices')"))
    assert title.evaluate("(h) => h === document.activeElement"), "the last device gone, the focus on the section's title"
    show_view(page, "tiles")


# Appearance's title row (AP Dropdowns v1.3, D27-B): where ⋯ lies against the title, the column's cell and the row's edge, and the cell's
# fill against the two the page's variables make (the rows' 7 %, the title row's half of it); a probe takes each colour as the browser
# serialises it, so that they compare as strings.
TITLE_ROW = """(r) => {
  const box = (e) => e.getBoundingClientRect(), mid = (b) => [(b.left + b.right) / 2, (b.top + b.bottom) / 2];
  const row = box(r), title = r.querySelector(':scope > .group-title'), cell = r.querySelector(':scope > .col-cell');
  const dots = r.querySelector('details.dots > summary'), text = box(title.querySelector('.group-title-text')), c = box(cell), d = box(dots);
  const below = r.nextElementSibling.querySelector(':scope > .col-cell');
  const probe = document.createElement('i');
  document.body.append(probe);
  const as = (css) => { probe.style.backgroundColor = css; return getComputedStyle(probe).backgroundColor; };
  const got = {
    titleAlone: !title.querySelector('details, button, input, .group-title-end') && cell.contains(dots) && !title.contains(dots),
    cellAtEnd: Math.abs(c.right - row.right) < 1.5,
    inCell: d.left >= c.left - 0.5 && d.right <= c.right + 0.5,
    rightMost: [...r.querySelectorAll('*')].every((e) => !e.getClientRects().length || box(e).right <= d.right + 0.5 || e === cell || e.contains(dots)),
    beside: d.left >= text.right - 1,
    level: Math.abs(mid(d)[1] - (text.top + text.bottom) / 2) < 4,
    firstLine: d.top - row.top < 20,
    cellDisplay: getComputedStyle(cell).display,
    fill: getComputedStyle(cell).backgroundColor,
    half: as('color-mix(in srgb, var(--accent) 3.5%, var(--card))'),
    full: as('color-mix(in srgb, var(--accent) 7%, var(--card))'),
    below: getComputedStyle(below).backgroundColor,
    belowDisplay: getComputedStyle(below).display,
    centred: Math.abs(mid(d)[0] - mid(c)[0]) < 1.5,
    aboveSwitches: Math.abs(mid(d)[0] - mid(box(below))[0]) < 1.5,
    flush: Math.abs(d.right - row.right) < 1.5,
    colour: getComputedStyle(dots).color,
    ink: getComputedStyle(document.body).color,
    muted: getComputedStyle(title).color,
  };
  probe.remove();
  return got;
}"""


def test_appearances_menu(page, case):
    """Appearance's title row has ⋯ in the "only on this device" column's
    cell, the row's right end, centred in it above the switches of the rows
    under it, the first cell holding the title alone; the cell's fill is half
    as strong as the rows' cells, which keep theirs (AP Dropdowns v1.3,
    D27-B). ⋯ holds Customise…, Export and Import…, the Tab key reaching it
    from the title. Customise… reads Close the editor, marked current, while the
    editor is open. Import… opens the browser's file choice for the input
    that stays in the page beside ⋯, outside the menu's list, ⋯ keeping the
    focus; the foot of the column is the last choice's row, with no row of
    buttons under it."""
    show_view(page, "prefs")
    row = page.locator("#appearance .dev-group")
    row.wait_for()
    assert animations_done(page, "#appearance"), "the page's showing is done before the row is measured"
    assert not page.evaluate("document.body.classList.contains('no-sync')"), "the settings follow the user, the column is shown"
    got = row.evaluate(TITLE_ROW)
    checks = {k: got[k] for k in ("titleAlone", "cellAtEnd", "inCell", "rightMost", "beside", "level", "firstLine", "centred", "aboveSwitches")}
    assert all(checks.values()), f"⋯ in the column's cell, centred above the switches, the right-most of the title's row: {checks}"
    assert got["cellDisplay"] == "flex" and got["belowDisplay"] == "flex", f"the column's cells are shown: {got}"
    assert got["fill"] == got["half"] and got["below"] == got["full"] != got["half"], f"the title row's cell has half the rows' fill: {got}"
    title = page.locator("#appearance .dev-group > .group-title")
    title.focus()
    page.keyboard.press("Tab")
    assert has_focus(page, "#appearance .dev-group details.dots > summary"), "the Tab key goes from the title to ⋯"
    offers(page, row, ["appearance.customise", "appearance.export", "appearance.import"])
    mode = page.locator("#theme-select")
    try:
        for theme in ("dark", "light"):  # the title row is muted, its ⋯ is not: the text colour of the page, as a row's ⋯ has it
            slide_choice(mode, theme)
            assert animations_done(page, "#appearance"), f"{theme}: the colours' change is done before they are read"
            seen = row.evaluate(TITLE_ROW)
            colours = [seen["colour"], seen["ink"], seen["muted"]]
            assert colours[0] == colours[1] != colours[2], f"{theme}: ⋯ has the page's text colour, not the title's muted one: {colours}"
            assert seen["fill"] == seen["half"] != seen["full"] == seen["below"], f"{theme}: the cell's fill is half the rows': {seen}"
    finally:
        slide_choice(mode, "system")

    editor = page.locator("#scheme-editor")
    item = page.locator("#scheme-customise")
    choose_dots(row, "#scheme-customise")
    editor.wait_for(state="visible")
    assert item.get_attribute("aria-current") == "true" and item.text_content().strip() == page.evaluate("t('appearance.closeEditor')"), \
        "while the editor is open the item closes it and is marked current"
    assert animations_done(page, "#appearance"), "the editor's opening is done before the page is measured"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the editor"
    choose_dots(row, "#scheme-customise")
    editor.wait_for(state="hidden")
    assert item.get_attribute("aria-current") is None and item.text_content().strip() == page.evaluate("t('appearance.customise')"), "Customise… again"

    with page.expect_file_chooser() as chooser:
        choose_dots(row, "#scheme-import")
    assert chooser.value.element.get_attribute("id") == "scheme-file", "the file choice of the input beside ⋯"
    assert has_focus(page, "#appearance .dev-group details.dots > summary"), "⋯ keeps the focus"
    assert row.locator("details.dots #scheme-file").count() == 0 and row.locator("#scheme-file").count() == 1, "the input is outside the menu's list, in the row"

    last = page.locator("#appearance .col-row").last
    assert "col-last" in last.get_attribute("class") and last.locator("#icon-factor-select").count() == 1, "the preview row ends the column"
    assert page.locator("#appearance .scheme-actions").count() == 0, "no row of buttons"
    named_buttons(page, "Appearance")
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_appearances_menu_without_the_column(new_context, case, watch, guard):
    """Where the settings do not follow the user (a guest's page) the column
    is gone, and Appearance's title row keeps its ⋯, flush right in the row
    and without the cell's fill, not hidden with the column's cells: it holds
    its three items still, and the rows under it have no cell shown (AP
    Dropdowns v1.3, D27-B)."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "guest1", "visit-pass", wait="scoped")  # no stay: no room tile (Apartments v1.5, Block 10, part 10a)
    assert page.evaluate("document.body.classList.contains('no-sync')"), "a guest's settings do not follow it"
    show_view(page, "prefs")
    row = page.locator("#appearance .dev-group")
    row.wait_for()
    assert animations_done(page, "#appearance"), "the page's showing is done before the row is measured"
    got = row.evaluate(TITLE_ROW)
    checks = {k: got[k] for k in ("titleAlone", "rightMost", "beside", "level", "firstLine", "flush")}
    assert all(checks.values()), f"⋯ in the title's row, flush right, the right-most: {checks}"
    assert got["cellDisplay"] != "none" and page.locator("#appearance .dev-group details.dots > summary").is_visible(), f"⋯ is shown: {got}"
    assert got["fill"] == "rgba(0, 0, 0, 0)", f"the cell has no fill where the column is gone: {got}"
    assert got["belowDisplay"] == "none", f"the rows' cells are gone: {got}"
    assert page.locator("#appearance .dev-row > .col-cell:visible").count() == 0, "no cell of the column is shown"
    offers(page, row, ["appearance.customise", "appearance.export", "appearance.import"])
    assert scroll_width(page) <= case.width, "no horizontal scroll"
