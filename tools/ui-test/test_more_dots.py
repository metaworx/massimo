# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The menu ⋯ on more lists (ui/src/shared/dots.tsx; AP Dropdowns v1.3,
Block 13, D33-F): a user's panel (Reset password…, Prepare 2FA…,
Reset 2FA…, Remove the password, Remove; the first three are offered to a
page signed in with a session, which test_users.py, test_second_factor.py
and test_reset_password.py choose), a server backup target's (Test, Remove) and
key's (Remove), a room's device rows (New batteries, Lock or Unlock,
Repair…), a device without a room (Put into a room…, Remove from the Cube,
Repair…) and a device of a room's settings (Remove from the Cube). ⋯ is at the
top right of the head or row, at 390 px too, with no horizontal scroll; each
item asks where its button did: the question floats from ⋯, Cancel and Escape
give the focus back to it, and a held-down Enter that opened the question
presses nothing; a row that goes with the focus in it leaves it on the next
row's ⋯, the one before's or the list's own way out (shared/handover.ts); a
role without a capability does not see the item, and a row with no item has no
⋯. Test is off while the target's form holds changes, the line that says save
first describing it."""
import json

from conftest import api_call, backup_key_made, backups_cleaned, sftp_target
from helpers import (BACKUP_KEYS_API, OPERATOR_PASSWORD, answered, choose_dots, dots_button, first_thermostat_room, frames,
                     has_focus, in_tile, named_buttons, reads_of, remove_user, safe_route, scaled_ms, scroll_width, sent_requests, settled, show_view, stub_me, unlisted_row,
                     wait_until)

# ⋯ at the top right of its row: its right edge in line with the row's, its top at the row's. A fold's head is its summary, where ⋯ is the third column
# of the grid (FoldHead), the head's own part a row that ⋯ lies over the top right of, nothing of it under ⋯'s box.
AT_TOP_RIGHT = """([sel, panel]) => {
  const row = document.querySelector(sel), at = row && (panel ? row.querySelector(':scope > summary') : row);
  const d = at && at.querySelector(':scope > details.dots > summary');
  if (!d) return null;
  const r = at.getBoundingClientRect(), b = d.getBoundingClientRect();
  const kids = panel ? [...at.querySelector(':scope > .panel-head').children].map((c) => c.getBoundingClientRect()) : [];
  return { right: Math.abs(r.right - b.right), top: Math.abs(r.top - b.top), head: kids.every((k) => !k.width || k.right <= b.left + 0.5 || k.top >= b.bottom - 0.5) };
}"""

# The ⋯ the focus is to go to as the item of sel goes (shared/handover.ts): that of its next sibling of its kind, else the one before's; kept in
# window.__expect, null where neither has one.
EXPECT = """([sel, dots]) => {
  const row = document.querySelector(sel);
  const mine = (n) => (n && n.localName === row.localName && n.classList.contains(row.classList[0]) ? n.querySelector(dots) : null);
  window.__expect = mine(row.nextElementSibling) || mine(row.previousElementSibling) || null;
  return !!window.__expect;
}"""

PANEL_DOTS = ":scope > summary > details.dots > summary"
GOES_TO_NEIGHBOUR = "!window.__expect || document.activeElement === window.__expect"


def at_top_right(page, case, sel, what, panel=False):
    """⋯ at the top right of the row or head of sel (a panel's, with panel), and the page without a horizontal scroll."""
    got = page.evaluate(AT_TOP_RIGHT, [sel, panel])
    assert got, f"{what}: has a ⋯"
    assert got["right"] < 1.5 and got["top"] < 3 and got["head"], f"{what}: ⋯ top right: {got}"
    assert scroll_width(page) <= case.width, f"{what}: no horizontal scroll"


def holds(page, at, want, own=False):
    """The ⋯ of at, opened, holds the items whose texts are the keys want, in their order, and nothing else; Escape closes it, the focus back on ⋯."""
    button = dots_button(at, own)
    button.click()
    items = button.locator("xpath=..").locator(".menu-items button")
    items.first.wait_for(state="visible")
    texts = page.evaluate("(keys) => keys.map((k) => t(k))", want)
    assert items.all_inner_texts() == texts, f"the menu holds {texts}, not {items.all_inner_texts()}"
    page.keyboard.press("Escape")
    items.first.wait_for(state="hidden")
    assert button.evaluate("(b) => b === document.activeElement"), "Escape gives the focus back to ⋯"


def asks_from_dots(page, case, at, item, dots, what, own=False):
    """item chosen in the ⋯ of at (dots is its selector): the question opens in at, under ⋯, with the focus on its action; Cancel and Escape each close
    it and give the focus back to ⋯. The question's locator, closed again."""
    box = at.locator(".confirm-box")
    for how in ("Cancel", "Escape"):
        choose_dots(at, item, own)
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), f"{what}: the focus on the action"
        assert box.evaluate("(b, d) => b.getBoundingClientRect().top >= document.querySelector(d).getBoundingClientRect().bottom - 1", dots), \
            f"{what}: the question under ⋯"
        assert scroll_width(page) <= case.width, f"{what}: no horizontal scroll with the question"
        if how == "Cancel":
            box.locator(".confirm-no").click()
        else:
            page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert has_focus(page, dots, 3), f"{what}: {how} gives the focus back to ⋯"
    return box


def asked_by_keys(page, dots, cls, box, sent, what):
    """The item cls of the ⋯ (dots) reached by the keys and chosen with Enter held down: the question that opens presses nothing, though the key is
    still down for its repeat; the question stays, the focus on its action, and nothing is sent."""
    page.locator(dots).focus()
    for _ in range(8):
        page.keyboard.press("ArrowDown")
        if page.evaluate("(c) => document.activeElement.classList.contains(c)", cls):
            break
    assert page.evaluate("(c) => document.activeElement.classList.contains(c)", cls), f"{what}: the keys reach the item"
    page.keyboard.down("Enter")
    box.wait_for()
    assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), f"{what}: the question has the focus on its action"
    page.keyboard.down("Enter")  # the key still held: a repeat
    page.keyboard.up("Enter")
    frames(page)
    assert sent == [] and box.is_visible(), f"{what}: a held Enter presses nothing: {sent}"


def paths(requests):
    """The paths in the API of the requests sent_requests collected."""
    return [r.url.split("/api/v1", 1)[1] for r in requests]


def make_users(*names):
    """A viewer with a password for each name, gone first where a run before left it."""
    for name in names:
        remove_user(name)
        api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": OPERATOR_PASSWORD})


# --- a user's panel ------------------------------------------------------------------------------------------------------

def test_a_users_menu_holds_its_actions(page, case, after_pages):
    """Two users with a password, on a page signed in with a key, which
    offers no code and no reset: ⋯ top right of each head holding Remove, which
    the form has no more. Remove from a closed panel opens it and asks under ⋯; Cancel and
    Escape give the focus back to ⋯; a held-down Enter that opened the question
    presses nothing; Yes sends one DELETE and the focus goes to a neighbour's
    ⋯."""
    first, second = f"mu-{case.width}-{case.lang}-a", f"mu-{case.width}-{case.lang}-b"
    make_users(first, second)
    after_pages(lambda: remove_user(first), lambda: remove_user(second))
    deletes = sent_requests(page, "DELETE", "**/api/v1/users/*")
    show_view(page, "system")
    one, two = (page.locator(f".user-panel[data-name='{n}']") for n in (first, second))
    one.wait_for()
    two.wait_for()
    for n, panel in ((first, one), (second, two)):
        at_top_right(page, case, f".user-panel[data-name='{n}']", f"the user {n}", panel=True)
        assert panel.locator(".user-form .remove-user, .user-form .make-code, .user-form .reset-password").count() == 0, "none in the form's footer"
        assert not panel.evaluate("(d) => d.open"), "the panel is folded"
    holds(page, one, ["users.remove"], own=True)
    assert one.locator(".make-code, .reset-password, .reset-second").count() == 0, "a page signed in with a key has no code, no password reset and no 2FA reset to offer"
    assert not one.evaluate("(d) => d.open"), "a click in the menu does not open the panel"
    named_buttons(page, "the users' list")

    dots = f".user-panel[data-name='{first}'] > summary > details.dots > summary"
    box = asks_from_dots(page, case, one, ".remove-user", dots, "Remove user", own=True)
    assert one.evaluate("(d) => d.open"), "the item opens the panel"
    assert deletes == [], f"nothing sent by Cancel or Escape: {deletes}"
    asked_by_keys(page, dots, "remove-user", box, deletes, "Remove user")
    # Enter on its action sends once; the panel gone, the focus on a neighbour's ⋯
    page.evaluate(EXPECT, [f".user-panel[data-name='{first}']", PANEL_DOTS])
    page.keyboard.press("Enter")
    assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{first}']\")", 5), "the user removed"
    assert paths(deletes) == [f"/users/{first}"], f"one DELETE: {deletes}"
    assert wait_until(page, GOES_TO_NEIGHBOUR, 5), "the focus on a neighbour's ⋯"
    assert page.evaluate("document.activeElement !== document.body"), "not on the page's body"
    show_view(page, "tiles")


def test_a_user_that_goes_with_its_menu_open_leaves_the_focus_on_a_neighbour(page, case, after_pages):
    """The ⋯ of a user's head open, the user removed at the server and the list
    read again: the panel and its menu are gone and the focus is on a
    neighbour's ⋯."""
    first, second = f"mg-{case.width}-{case.lang}-a", f"mg-{case.width}-{case.lang}-b"
    make_users(first, second)
    after_pages(lambda: remove_user(first), lambda: remove_user(second))
    show_view(page, "system")
    one = page.locator(f".user-panel[data-name='{first}']")
    one.wait_for()
    page.locator(f".user-panel[data-name='{second}']").wait_for()
    dots_button(one, own=True).click()
    one.locator(":scope > summary .menu-items button").first.wait_for(state="visible")
    page.evaluate(EXPECT, [f".user-panel[data-name='{first}']", PANEL_DOTS])
    api_call("DELETE", f"api/v1/users/{first}")
    page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
    assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{first}']\")", 5), "the panel is gone"
    answered(page)
    assert page.locator("details.menu[open]").count() == 0, "no menu is left open"
    assert wait_until(page, GOES_TO_NEIGHBOUR, 5), "the focus on a neighbour's ⋯"
    show_view(page, "tiles")


# --- server backup targets and keys --------------------------------------------------------------------------------------

def test_a_targets_menu_holds_test_and_remove(page, case):
    """Two targets: ⋯ top right of each head, holding Test and Remove, none
    of them in the form. Test sends one POST …/test and says it in the panel's
    line; it is off, the line that says save first describing it, while the
    form holds changes, and on again once it is saved. Remove asks under ⋯,
    Cancel and Escape give the focus back to it, a held Enter that opened the
    question presses nothing, Yes sends one DELETE and the focus goes to the
    other target's ⋯, or, the last gone, to Add a target."""
    backups_cleaned()
    first, second = f"Menu {case.width} {case.lang} a", f"Menu {case.width} {case.lang} b"
    one_id, two_id = sftp_target(first)["uuid"], sftp_target(second)["uuid"]
    tests = []
    deletes = sent_requests(page, "DELETE", "**/api/v1/server-backup-targets/*")

    def tested(route):
        tests.append(route.request.url)
        route.fulfill(status=200, content_type="application/json", body=json.dumps({"ok": True}))

    safe_route(page, "**/api/v1/server-backup-targets/*/test", tested)
    try:
        show_view(page, "maint")
        one, two = (page.locator(f".sb-target[data-uuid='{u}']") for u in (one_id, two_id))
        one.wait_for(timeout=scaled_ms(10))
        two.wait_for(timeout=scaled_ms(10))
        for u, panel in ((one_id, one), (two_id, two)):
            at_top_right(page, case, f".sb-target[data-uuid='{u}']", f"the target {u}", panel=True)
            assert panel.locator(".sb-target-form .sb-target-test, .sb-target-form .sb-target-remove").count() == 0, "none in the form"
        holds(page, one, ["serverbackup.target.test", "serverbackup.target.remove"], own=True)
        named_buttons(page, "the targets' list")

        # Test: one POST, said in the panel, which the item opens
        choose_dots(one, ".sb-target-test", own=True)
        assert wait_until(page, f"document.querySelector(\".sb-target[data-uuid='{one_id}'] .sb-target-msg\").textContent !== ''", 10), "the panel says the result"
        assert len(tests) == 1 and one_id in tests[0], f"one test: {tests}"
        assert one.evaluate("(d) => d.open"), "the item opens the panel"

        # Test off while the form holds changes, the line saying why describing it
        item = one.locator(".sb-target-test")
        assert item.is_enabled() and one.locator(f"#sb-target-{one_id}-save-first").count() == 0, "nothing changed: Test on"
        one.locator(f"#sb-target-{one_id}-field-host").fill("127.0.0.9")
        one.locator(f"#sb-target-{one_id}-save-first").wait_for()
        assert item.is_disabled(), "changed: Test off"
        assert item.get_attribute("aria-describedby") == f"sb-target-{one_id}-save-first", "the line describes it"
        one.locator("button[type=submit]").click()
        assert wait_until(page, f"!document.querySelector('#sb-target-{one_id}-save-first')", 10) and item.is_enabled(), "saved: Test on"

        # Remove asks under ⋯
        dots = f".sb-target[data-uuid='{two_id}'] > summary > details.dots > summary"
        box = asks_from_dots(page, case, two, ".sb-target-remove", dots, "Remove target", own=True)
        assert deletes == [], f"nothing sent by Cancel or Escape: {deletes}"
        asked_by_keys(page, dots, "sb-target-remove", box, deletes, "Remove target")
        page.evaluate(EXPECT, [f".sb-target[data-uuid='{two_id}']", PANEL_DOTS])
        page.keyboard.press("Enter")
        assert wait_until(page, f"!document.querySelector(\".sb-target[data-uuid='{two_id}']\")", 10), "the target removed"
        assert paths(deletes) == [f"/server-backup-targets/{two_id}"], f"one DELETE: {deletes}"
        assert wait_until(page, GOES_TO_NEIGHBOUR, 5), "the focus on the other target's ⋯"
        # the last one: Add a target takes the focus
        choose_dots(one, ".sb-target-remove", own=True)
        one.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".sb-target[data-uuid='{one_id}']\")", 10), "the last target removed"
        assert wait_until(page, "document.activeElement === document.getElementById('sb-target-add')", 5), "the focus on Add a target"
    finally:
        page.unroute("**/api/v1/server-backup-targets/*/test")
        backups_cleaned()
    show_view(page, "tiles")


def test_a_keys_menu_holds_remove(page, case):
    """Two keys: ⋯ at the top right of each key's first line, holding Remove
    for the owner, which the key's row has no more as a button. Remove asks
    under ⋯; Cancel and Escape give the focus back to it; a held Enter that
    opened the question presses nothing; Yes sends one DELETE and the focus
    goes to the other key's ⋯."""
    backups_cleaned()
    backup_key_made()
    made = api_call("POST", BACKUP_KEYS_API, {"label": "second", "make": "classic"})
    api_call("POST", f"{BACKUP_KEYS_API}/{made['key']['uuid']}/confirm", {"last_six": made["identity"][-6:]})
    deletes = sent_requests(page, "DELETE", "**/api/v1/server-backup-keys/*")
    try:
        show_view(page, "maint")
        keys = page.locator(".sb-key")
        keys.nth(1).wait_for(timeout=scaled_ms(10))
        uuids = keys.evaluate_all("(ks) => ks.map((k) => k.dataset.uuid)")
        for u in uuids:
            at_top_right(page, case, f".sb-key[data-uuid='{u}'] > .sb-row-head", f"the key {u}")
            assert page.locator(f".sb-key[data-uuid='{u}'] .sb-key-label-form .sb-key-remove").count() == 0, "none in the label's form"
        key = page.locator(f".sb-key[data-uuid='{uuids[0]}']")
        holds(page, key, ["serverbackup.key.remove"])
        named_buttons(page, "the keys' list")
        dots = f".sb-key[data-uuid='{uuids[0]}'] > .sb-row-head > details.dots > summary"
        box = asks_from_dots(page, case, key, ".sb-key-remove", dots, "Remove key")
        assert deletes == [], f"nothing sent by Cancel or Escape: {deletes}"
        asked_by_keys(page, dots, "sb-key-remove", box, deletes, "Remove key")
        page.evaluate(EXPECT, [f".sb-key[data-uuid='{uuids[0]}']", ":scope > .sb-row-head > details.dots > summary"])
        page.keyboard.press("Enter")
        assert wait_until(page, f"!document.querySelector(\".sb-key[data-uuid='{uuids[0]}']\")", 10), "the key removed"
        assert paths(deletes) == [f"/server-backup-keys/{uuids[0]}"], f"one DELETE: {deletes}"
        assert wait_until(page, GOES_TO_NEIGHBOUR, 5), "the focus on the other key's ⋯"
        assert page.evaluate("document.activeElement !== document.body"), "not on the page's body"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


# --- the devices of a room's tile ------------------------------------------------------------------------------------------

LOCK = "**/api/v1/cubes/*/devices/*/lock"


def test_a_device_rows_menu_holds_lock_and_repair(page, case):
    """A room's device row: ⋯ at the top right of its first line, at 390 px
    too, holding Lock or Unlock and Setpoint changes for an RT or WT and
    Repair…, its buttons gone from the row's end; Lock sends one PUT; Repair…
    opens the repairs box and is marked current while it is open. A role with
    lock alone has Lock, Setpoint changes and the life history, which every
    role reads, one with neither Setpoint changes and the life history."""
    room = first_thermostat_room(page)
    tile = in_tile(room)
    page.locator(tile + " .tile-info").click()
    row = page.locator(tile + " .devices .device:not(.virtual)").filter(has=page.locator(".device-lock")).first
    row.wait_for(state="visible")
    sel = f"{tile} .devices .device[data-rf='{row.get_attribute('data-rf')}']"
    locks = []

    def locked(route):
        locks.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps({}))

    safe_route(page, LOCK, locked)
    try:
        at_top_right(page, case, sel + " > .device-head", "the device's head")
        assert row.locator(".device-actions").count() == 0, "no row of buttons at the end"
        assert page.evaluate("(sel) => document.querySelector(sel + ' .device-name').getBoundingClientRect().right <= "
                             "document.querySelector(sel + ' > .device-head > details.dots').getBoundingClientRect().left + 1", sel), \
            "the name in the column before ⋯"
        named_buttons(page, "a device row with its menu")
        names = row.locator(".menu-items button").evaluate_all("(bs) => bs.map((b) => b.className.split(' ')[0])")
        assert names[-6:] == ["device-lock", "menu-setpoints", "repair-open", "life-replace-open", "life-restore-open", "life-history-open"], \
            f"Lock, Setpoint changes, Repair…, then the lives' items (after New batteries where offered): {names}"
        choose_dots(row, ".device-lock")
        ok, got = settled(page, lambda: len(locks), lambda n: n >= 1, 5)
        assert ok, f"the lock request is sent: {got}"
        frames(page)
        assert len(locks) == 1 and "locked" in locks[0], f"one lock request: {locks}"
        choose_dots(row, ".repair-open")
        row.locator(".repair-box").first.wait_for(state="visible")
        assert row.locator(".repair-open").get_attribute("aria-current") == "true", "Repair… marked current while its box is open"
        choose_dots(row, ".repair-open")
        row.locator(".repair-box").first.wait_for(state="detached")
        assert row.locator(".repair-open").get_attribute("aria-current") is None, "and not marked once it is closed"
        # a role with lock alone: no Repair…; with neither, Setpoint changes and the life history, for every role
        stub_me(page, ["read", "preferences", "setpoint", "lock"])
        assert wait_until(page, "!document.querySelector(%r)" % (sel + " .repair-open"), 5), "no repair: no Repair…"
        assert row.locator(".device-lock").count() == 1, "Lock stays"
        page.unroute("**/api/v1/me")
        stub_me(page, ["read", "preferences", "setpoint"])
        assert wait_until(page, "!document.querySelector(%r)" % (sel + " .device-lock"), 5), "no lock: no Lock"
        names = page.locator(sel + " .menu-items button").evaluate_all("(bs) => bs.map((b) => b.className.split(' ')[0])")
        assert names == ["menu-setpoints", "life-history-open"], names
    finally:
        page.unroute("**/api/v1/me")
        page.unroute(LOCK)
        page.evaluate("loadMe()")
        page.locator(tile + " .tile-info").click()


# --- a device without a room -----------------------------------------------------------------------------------------------

def test_a_devices_menu_without_a_room_holds_put_remove_and_repair(page, case, reads):
    """A device without a room: its row's ⋯ at the top right holds Lock,
    Setpoint changes, Repair…, the lives' three items, Put into a room… and Remove from the Cube, none left as a button. Put opens
    its form and takes the items it replaces out, Cancel gives the focus back
    to ⋯. Remove asks under ⋯, Cancel and Escape give the focus back to it and
    nothing is sent; Yes sends one DELETE, the device gone, and the focus is
    not on the page's body."""
    gone = []
    row = unlisted_row(page)

    def removed(route):
        if route.request.method != "DELETE":
            route.fallback()
            return
        gone.append(route.request.url)
        reads.change("**/api/v1/cubes/*/devices?devices=real", lambda devices: [d for d in (devices or []) if d.get("rf_address") != "0a0f01"])
        route.fulfill(status=200, content_type="application/json", body="{}")

    safe_route(page, "**/api/v1/cubes/*/devices/*", removed)
    try:
        at_top_right(page, case, ".unlisted .device[data-rf='0a0f01'] > .device-head", "the device without a room")
        assert row.locator(".put-open, .remove-device").evaluate_all("(bs) => bs.every((b) => b.closest('.menu-items'))"), "Put and Remove only in the menu"
        holds(page, row, ["device.lock", "setpoints.title", "repair.open", "life.replaceOpen", "life.restoreOpen", "life.historyOpen", "pairing.putOpen", "device.remove"])
        named_buttons(page, "the devices without a room")
        # Put into a room…: the form, and the items it replaces gone while it is open
        choose_dots(row, ".put-open")
        form = row.locator("form.pair-device-form")
        form.wait_for(state="visible")
        assert row.locator(".put-open").count() == 0 and row.locator(".remove-device").count() == 0, "Put and Remove go while the form is open"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the form"
        form.locator(".form-cancel").click()
        form.wait_for(state="detached")
        dots = ".unlisted .device[data-rf='0a0f01'] > .device-head > details.dots > summary"
        assert has_focus(page, dots, 3), "Cancel gives the focus back to ⋯"
        # Remove asks under ⋯
        asks_from_dots(page, case, row, ".remove-device", dots, "Remove from the Cube")
        assert gone == [], f"nothing sent by Cancel or Escape: {gone}"
        choose_dots(row, ".remove-device")
        row.locator(".confirm-yes").click()
        assert wait_until(page, "!document.querySelector(\".unlisted .device[data-rf='0a0f01']\")", 10), "the device removed"
        assert len(gone) == 1, f"one DELETE: {gone}"
        assert wait_until(page, "document.activeElement !== document.body", 5), "the focus not on the page's body"
    finally:
        page.unroute("**/api/v1/cubes/*/devices/*")
        reads_of(page).clear("**/api/v1/cubes/*/devices?devices=real")
        page.evaluate("loadRooms()")


# --- a device of a room's settings -----------------------------------------------------------------------------------------

def test_a_settings_devices_menu_holds_remove_from_the_cube(page, case):
    """A device of a room's settings, Devices tab: ⋯ at the top right of its
    head, holding Remove from the Cube, which the form's footer has no more
    (Send stays). Remove asks under ⋯; Cancel and Escape give the focus back to
    it and nothing is sent. A role without structure sees no item and no ⋯."""
    removed = []
    page.on("request", lambda r: removed.append(r.url) if r.method == "DELETE" and "/devices/" in r.url else None)
    room = first_thermostat_room(page)
    tile = page.locator(in_tile(room))
    tile.locator(".tile-cog").click()
    tile.locator(".config-tabs [role=tab][data-tab=devices]").click()
    form = tile.locator(".cfg-device").first
    form.wait_for(state="visible")
    main = f"{in_tile(room)} .config-body .cfg-device .device-main"
    try:
        at_top_right(page, case, main, "the device's head")
        assert form.locator(".remove-device").evaluate_all("(bs) => bs.every((b) => b.closest('.menu-items'))"), "Remove only in the menu"
        assert form.locator("button[type=submit]").count() == 1, "Send stays"
        holds(page, form, ["device.remove"])
        named_buttons(page, "a device of the room's settings")
        dots = f"{main} > details.dots > summary"
        asks_from_dots(page, case, form, ".remove-device", dots, "Remove from the Cube")
        assert removed == [], f"nothing sent by Cancel or Escape: {removed}"
        stub_me(page, ["read", "preferences", "setpoint", "configure"])
        assert wait_until(page, "!document.querySelector(%r)" % (main + " > details.dots"), 5), "no structure: no ⋯"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
        tile.locator(".config-tabs .close").click()
