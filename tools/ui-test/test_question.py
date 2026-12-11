# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A question before an action (ui/src/shared/question.tsx; AP Dropdowns,
Block 3). It floats under the button that asked, nothing over it, with
the focus on Cancel, and opening it moves none of the buttons around it,
on Cube settings and on a device's form; there the Repairs box opens
under the whole row of actions. Its answers stay in view where its
content scrolls, and in a modal dialog, whose edge would cut it off, it
floats past that edge. While Yes is being sent nothing closes it but a
sign-out. Revoke asks, and so does Forget key, in ☰ and at the top of the
personal page, and none does anything at Cancel. A key's Change… closed by
a tap outside comes back as typed, until Cancel; while its Save is sent
its box stays and New secret and Revoke are off."""
from conftest import api_call
from helpers import (DIALOG_OPEN, LEAVING_DIALOG, answered, click_aside, config_tab, first_thermostat_room, frames, hold, in_tile,
                     open_main_menu, open_personal_page, own_page, safe_route, scroll_width, sent_requests, settled, show_view, sign_out, undo,
                     unhold, wait_held, wait_until)

PAGE_PANEL = "#cube-page .cube-panel[data-serial='KEQ0000100']"
CLOCK = "**/api/v1/cubes/KEQ0000100/clock"

# Where each button of an element lies, against the element's own top left,
# so that what the page draws above it moves nothing here; those of a box
# that floats and of the repairs left out.
PLACES = """(at) => {
  const o = at.getBoundingClientRect();
  return [...at.querySelectorAll("button, summary")].filter((b) => b.getClientRects().length && !b.closest(".float, .repair-box"))
    .map((b) => { const r = b.getBoundingClientRect();
      return [b.textContent.trim(), Math.round(r.left - o.left), Math.round(r.top - o.top), Math.round(r.width), Math.round(r.height)]; });
}"""

# Whether the open question is what a tap meets at its corners, its middle
# and each of its answers: nothing paints over it, and nothing cuts it off.
UNCOVERED = """() => {
  const box = document.querySelector(".float.confirm-box"), r = box.getBoundingClientRect();
  const points = [[r.left + 4, r.top + 4], [r.right - 4, r.top + 4], [r.left + 4, r.bottom - 4], [r.right - 4, r.bottom - 4],
    [(r.left + r.right) / 2, (r.top + r.bottom) / 2]];
  for (const b of box.querySelectorAll(".float-foot button")) {
    const q = b.getBoundingClientRect();
    points.push([(q.left + q.right) / 2, (q.top + q.bottom) / 2]);
  }
  return points.every(([x, y]) => box.contains(document.elementFromPoint(x, y)));
}"""

# A long list put between a question's text and its answers, as its caller's
# content would be, and the box placed again.
LONG_CONTENT = """() => {
  const list = document.createElement("div");
  list.style.height = "3000px";
  document.querySelector(".float.confirm-box .float-body").appendChild(list);
  window.dispatchEvent(new Event("resize"));
}"""


# Whether an element is in the window with nothing over its middle.
SEEN = """(e) => { const r = e.getBoundingClientRect();
  return r.top >= 0 && r.bottom <= innerHeight && e.contains(document.elementFromPoint((r.left + r.right) / 2, (r.top + r.bottom) / 2)); }"""


def question(page):
    """The question open, one at a time."""
    return page.locator(".float.confirm-box")


def focus_comes(page, locator, what):
    """The element of locator gets the focus."""
    ok, _ = settled(page, lambda: locator.evaluate("(e) => e === document.activeElement"), bool)
    assert ok, what


def asks_in_place(page, case, around, button, what):
    """The button's press opens its question under it, uncovered, the focus
    on Cancel, and moves no button of around; Escape closes it, the focus
    back on the button."""
    button.scroll_into_view_if_needed()
    answered(page)
    before = around.evaluate(PLACES)
    button.click()
    box = question(page)
    box.wait_for(state="visible")
    focus_comes(page, box.locator(".confirm-no"), f"{what}: the focus on Cancel")
    assert around.evaluate(PLACES) == before, f"{what}: no button moves: {before}, then {around.evaluate(PLACES)}"
    assert button.is_visible(), f"{what}: the button that asked stays"
    ok, got = settled(page, lambda: (button.bounding_box(), box.bounding_box()), lambda g: g[1]["y"] >= g[0]["y"] + g[0]["height"] - 1)
    assert ok, f"{what}: under its button: {got}"
    ok, _ = settled(page, lambda: page.evaluate(UNCOVERED), bool)
    assert ok, f"{what}: nothing over the question or cutting it off"
    assert scroll_width(page) <= case.width, f"{what}: no horizontal scroll"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    focus_comes(page, button, f"{what}: Escape gives the focus back")
    assert around.evaluate(PLACES) == before, f"{what}: nor does closing it move one"


def own_key(after_pages, label):
    """An API key of the page's user, labelled label, revoked once the test's
    page is closed."""
    def revoke():
        for tk in api_call("GET", "api/v1/users/owner/tokens") or []:
            if tk.get("label") == label:
                undo(f"the key {label}", lambda tk=tk: api_call("DELETE", "api/v1/users/owner/tokens/%d" % tk["id"]))
    revoke()  # one a run before left
    after_pages(revoke)
    return api_call("POST", "api/v1/users/owner/tokens", {"label": label})


def test_a_question_on_cube_settings_moves_no_button(page, case):
    """Set the clocks, Reboot and, where the panel has it, Remove ask under
    their button, and the row of actions stays as it is."""
    show_view(page, "cube")
    row = page.locator(PAGE_PANEL + " .cube-actions")
    row.wait_for(state="visible")
    for sel, what in ((".cube-clock-btn", "Set the clocks"), (".cube-reboot-btn", "Reboot")):
        asks_in_place(page, case, row, row.locator(sel), what)
    show_view(page, "system")
    panel = page.locator("#cubes-list .cube-panel[data-serial='KEQ0000100']")
    if panel.get_attribute("open") is None:
        panel.locator(":scope > summary .cube-head-who").click()
    row = panel.locator(".cube-actions")
    row.wait_for(state="visible")
    asks_in_place(page, case, row, row.locator(".remove-cube"), "Remove")
    show_view(page, "tiles")


def test_the_repairs_open_under_the_whole_row(page, case):
    """On Cube settings the repairs' box opens under every button of the
    Cube's actions, none of which moves."""
    show_view(page, "cube")
    row = page.locator(PAGE_PANEL + " .cube-actions")
    row.wait_for(state="visible")
    button = row.locator(".cube-repair .repair-open")
    button.scroll_into_view_if_needed()
    answered(page)
    before = row.evaluate(PLACES)
    button.click()
    box = row.locator(".repair-box")
    box.wait_for(state="visible")
    answered(page)
    assert row.evaluate(PLACES) == before, f"no button moves: {before}, then {row.evaluate(PLACES)}"
    below = max(top + height for _, _, top, _, height in before)
    top = box.evaluate("(b) => b.getBoundingClientRect().top - b.closest('.cube-actions').getBoundingClientRect().top")
    assert top >= below - 1, f"the box under the whole row: at {top}, the buttons end at {below}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    button.click()
    box.wait_for(state="hidden")
    show_view(page, "tiles")


def test_a_question_on_a_devices_form_moves_no_button(page, case):
    """Remove from the Cube asks under its button and a move under Send;
    Cancel and a click outside leave the new room chosen, which Reset takes
    back; nothing is sent."""
    removed = sent_requests(page, "DELETE", "**/devices/**")
    written = sent_requests(page, "PUT", "**/devices/**")
    room = first_thermostat_room(page)
    tile = page.locator(in_tile(room))
    config_tab(tile, "devices")
    form = tile.locator(".cfg-device").first
    form.wait_for(state="visible")
    asks_in_place(page, case, form, form.locator(".remove-device"), "Remove from the Cube")
    select = form.locator("select[name=room_id]")
    here = select.input_value()
    other = next(v for v in select.locator("option").evaluate_all("(os) => os.map((o) => o.value)") if v != here)
    select.select_option(other)
    send = form.locator("button[type=submit]")
    asks_in_place(page, case, form, send, "a move")
    assert select.input_value() == other, "Escape leaves the new room chosen"
    send.click()
    question(page).locator(".confirm-no").click()
    assert select.input_value() == other, "and so does Cancel"
    send.click()
    question(page).wait_for(state="visible")
    click_aside(page)
    question(page).wait_for(state="detached")
    assert select.input_value() == other, "and a click outside"
    form.locator(".form-reset").click()
    ok, got = settled(page, select.input_value, lambda v: v == here)
    assert ok, f"Reset puts the room back: {got}"
    frames(page)
    assert removed == [] and written == [], "nothing sent"


def test_the_answers_stay_in_view_where_the_content_scrolls(page, case):
    """Content too long for the window scrolls between the question's text
    and its answers, which stay in view."""
    show_view(page, "cube")
    button = page.locator(PAGE_PANEL + " .cube-reboot-btn")
    button.click()
    box = question(page)
    box.wait_for(state="visible")
    page.evaluate(LONG_CONTENT)
    ok, got = settled(page, lambda: box.evaluate("""(b) => {
      const body = b.querySelector(".float-body"), foot = b.querySelector(".float-foot").getBoundingClientRect();
      return { scrolls: body.scrollHeight > body.clientHeight + 1, foot: foot.bottom, window: innerHeight };
    }"""), lambda g: g["scrolls"] and g["foot"] <= g["window"])
    assert ok, f"the content scrolls, the answers in the window: {got}"
    assert page.evaluate(UNCOVERED), "and can be pressed"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    show_view(page, "tiles")


def test_only_a_sign_out_closes_a_question_while_yes_is_sent(new_context, case, watch, guard):
    """From Yes's press until its answer both answers are off, and Escape, a
    click outside and a change of page leave the question; a sign-out takes
    it."""
    page = own_page(new_context, guard, watch, token=True, ready="started")  # the requests the sign-out leaves are refused
    held, sent = [], []
    hold(page, CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        page.locator(PAGE_PANEL + " .cube-clock-btn").click()
        box = question(page)
        box.locator(".confirm-yes").click()
        assert wait_held(page, held), "Yes sends"
        assert box.locator(".confirm-no").is_disabled() and box.locator(".confirm-yes").is_disabled(), "both answers off"
        page.keyboard.press("Escape")
        click_aside(page)
        frames(page)
        assert box.is_visible(), "Escape and a click outside leave it"
        show_view(page, "tiles")
        show_view(page, "cube")
        box.wait_for(state="visible")
        sign_out(page)
        assert wait_until(page, DIALOG_OPEN, 5), "signed out"
        assert question(page).count() == 0, "the sign-out takes the question"
    finally:
        unhold(page, CLOCK, held)


def test_revoke_asks_and_sends_nothing_at_cancel(page, case, after_pages):
    """Revoke asks under its button, naming the key; Cancel sends nothing,
    Yes revokes."""
    label = f"ui-test-ask-{case.width}-{case.lang}"
    key = own_key(after_pages, label)
    sent = sent_requests(page, "DELETE", "**/api/v1/users/owner/tokens/*")
    show_view(page, "profile")
    row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
    row.wait_for()
    revoke = row.locator(".revoke-token")
    asks_in_place(page, case, row, revoke, "Revoke")
    revoke.click()
    box = question(page)
    assert box.locator(".confirm-text").inner_text() == page.evaluate("(l) => t('users.revokeAsk', {label: l})", label), "what it ends"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    frames(page)
    assert sent == [], f"nothing sent: {[r.url for r in sent]}"
    revoke.click()
    box.locator(".confirm-yes").click()
    row.wait_for(state="detached")
    assert [r.url.rsplit("/", 1)[1] for r in sent] == [str(key["id"])], "one DELETE, at Yes"
    show_view(page, "tiles")


def test_a_keys_change_closed_outside_comes_back_as_typed(page, case, after_pages):
    """A tap outside Change…'s box, or Escape, closes it and keeps what was
    typed, and the dialog before a sign-out lists the form and opens it;
    Cancel drops it. Save stays in view as what is typed makes the form
    longer."""
    label = f"ui-test-keep-{case.width}-{case.lang}"
    key = own_key(after_pages, label)
    sent = sent_requests(page, "PUT", "**/api/v1/users/owner/tokens/*")
    show_view(page, "profile")
    row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
    row.wait_for()
    change = row.locator(".change-key")
    form = row.locator("form.token-change")
    addresses = form.locator("input[name=allowed_from]")
    change.click()
    form.wait_for(state="visible")
    addresses.fill("192.0.2.10")  # the switch for managing users comes under it
    assert scroll_width(page) <= case.width, "no horizontal scroll with the box"
    ok, _ = settled(page, lambda: form.locator("button[type=submit]").evaluate(SEEN), bool)
    assert ok, "Save in view, nothing over it"
    click_aside(page)
    form.wait_for(state="hidden")
    assert change.get_attribute("aria-expanded") == "false", "closed"
    change.click()
    form.wait_for(state="visible")
    assert addresses.input_value() == "192.0.2.10", "as typed"
    page.keyboard.press("Escape")
    form.wait_for(state="hidden")
    focus_comes(page, change, "Escape gives the focus back to Change…")
    sign_out(page)
    listed = page.locator(LEAVING_DIALOG + " .dialog-form", has_text=label)
    listed.wait_for(state="visible")
    listed.click()
    form.wait_for(state="visible")
    assert addresses.input_value() == "192.0.2.10", "the dialog opens it as typed"
    form.locator(".form-cancel").click()
    form.wait_for(state="hidden")
    change.click()
    form.wait_for(state="visible")
    assert addresses.input_value() == "", "Cancel drops it"
    form.locator(".form-cancel").click()
    assert sent == [], "nothing sent"
    show_view(page, "tiles")


def test_a_keys_change_stays_while_it_saves(page, case, after_pages):
    """While Change…'s Save is sent, a press of Change… leaves the box open,
    and New secret and Revoke are off, so that no second box opens beside
    it; the save failed, the box is still there with what was typed, and
    they are on again."""
    key = own_key(after_pages, f"ui-test-saving-{case.width}-{case.lang}")
    url = f"**/api/v1/users/owner/tokens/{key['id']}"
    held, sent = [], []
    hold(page, url, "PUT", held, sent)
    try:
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
        row.wait_for()
        change, form = row.locator(".change-key"), row.locator("form.token-change")
        others = row.locator(".new-secret, .revoke-token")
        change.click()
        addresses = form.locator("input[name=allowed_from]")
        addresses.fill("192.0.2.10")
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "Save sends"
        change.click()
        frames(page)
        assert form.is_visible() and change.get_attribute("aria-expanded") == "true", "the box stays"
        assert others.count() == 2 and all(b.is_disabled() for b in others.all()), "New secret and Revoke off"
        held[0].abort("aborted")  # the code Chromium writes no console error for
        ok, _ = settled(page, lambda: all(b.is_enabled() for b in others.all()), bool)
        assert ok, "on again once it has failed"
        assert form.is_visible() and addresses.input_value() == "192.0.2.10", "the box says so, with what was typed"
        form.locator(".form-cancel").click()
        form.wait_for(state="hidden")
    finally:
        unhold(page, url, held)
    show_view(page, "tiles")


def test_a_question_in_a_modal_dialog_is_seen_whole(page, case):
    """The question about a password that could not be checked, under the
    button of the first password's dialog, at that dialog's lower edge: it
    floats past the edge, which would cut it off, and the dialog gets
    nothing to scroll; in a window too low to hold it under its button, it
    is moved up into the window."""
    safe_route(page, "**/ui/common-passwords.bin", lambda route: route.abort("aborted"))
    page.evaluate("() => { MassimoParts.askPassword({ user: 'question-dialog', way: 'first' }); }")
    for field in ("#password-ask-new", "#password-ask-again"):
        page.locator(field).fill("mxtqvzlp")
    dialog = page.locator("dialog.password-ask")
    dialog.locator("button[type=submit]").click()
    box = question(page)
    box.locator(".pw-ask-retry:not(.busy)").wait_for()
    ok, _ = settled(page, lambda: page.evaluate(UNCOVERED), bool)
    assert ok, "nothing over the question or cutting it off"
    assert box.bounding_box()["y"] + box.bounding_box()["height"] > dialog.bounding_box()["y"] + dialog.bounding_box()["height"], "past the dialog's edge"
    assert dialog.evaluate("(d) => d.scrollHeight <= d.clientHeight"), "the dialog has nothing to scroll"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.set_viewport_size({"width": case.width, "height": 480})
    ok, _ = settled(page, lambda: page.evaluate(UNCOVERED) and box.bounding_box()["y"] + box.bounding_box()["height"] <= 480, bool)
    assert ok, "in a low window it is moved up into it"
    box.locator(".pw-ask-cancel").click()
    box.wait_for(state="detached")
    dialog.locator(".form-cancel").click()
    dialog.wait_for(state="hidden")


def test_forget_key_on_the_personal_page_asks(new_context, case, watch, guard):
    """Forget key at the top of the personal page asks under its button, as
    ☰'s does; Cancel keeps the key, Yes forgets it."""
    page = own_page(new_context, guard, watch, token="first", ready="started")  # the requests the sign-out leaves are refused
    open_personal_page(page)
    forget = page.locator("#logout-btn")
    forget.wait_for(state="visible")
    asks_in_place(page, case, page.locator(".page-bar:has(#logout-btn)"), forget, "Forget key")
    forget.click()
    box = question(page)
    assert box.locator(".confirm-text").inner_text() == page.evaluate("t('me.forgetKeyAsk')"), "what it does"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert page.evaluate("!!localStorage.getItem('massimo.token')"), "the key kept"
    forget.click()
    box.locator(".confirm-yes").click()
    assert wait_until(page, DIALOG_OPEN, 5), "signed out"
    assert not page.evaluate("localStorage.getItem('massimo.token')"), "the key forgotten"


def test_forget_key_in_the_main_menu_asks(new_context, case, watch, guard):
    """☰'s Forget key asks under ☰; Cancel keeps the key, Yes forgets it."""
    page = own_page(new_context, guard, watch, token="first", ready="started")  # the requests the sign-out leaves are refused
    menu = page.locator("#nav-menu > summary")
    open_main_menu(page)
    page.locator("#menu-logout").click()
    box = question(page)
    box.wait_for(state="visible")
    assert box.locator(".confirm-text").inner_text() == page.evaluate("t('me.forgetKeyAsk')"), "what it does"
    ok, _ = settled(page, lambda: page.evaluate(UNCOVERED), bool)
    assert ok, "nothing over the question"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    focus_comes(page, menu, "the focus back on ☰")
    assert page.evaluate("!!localStorage.getItem('massimo.token')"), "the key kept"
    open_main_menu(page)
    page.locator("#menu-logout").click()
    box.locator(".confirm-yes").click()
    assert wait_until(page, DIALOG_OPEN, 5), "signed out"
    assert not page.evaluate("localStorage.getItem('massimo.token')"), "the key forgotten"
