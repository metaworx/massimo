# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A question before an action (ui/src/shared/question.tsx; AP Dropdowns,
Blocks 3 and 4). It floats under the button that asked, nothing over it,
with the focus on the action, and opening it moves none of the buttons
around it, from the menu ⋯ of a Cube's head and on a device's form; the
Cube's Repairs box opens in the panel's body, under its facts and settings.
A confirmation is normal, a warning
with an amber mark or an error with a red one, and its buttons are white,
amber or the accent; Enter presses the one with the focus, but an Enter
held down presses nothing, nor does the second click of a double click,
and Escape and a click outside press Cancel. A question asked by Enter in a
field takes the focus from there. A warning and an error are named for a
screen reader with the word of their kind before their text, a normal one
by its text alone.
The question about a password that could not be checked is a warning of
three answers. Its answers stay in view where its
content scrolls, and in a modal dialog, whose edge would cut it off, it
floats past that edge. While Yes is being sent nothing closes it but a
sign-out. Revoke asks, and so does Forget key, in ☰ and at the top of the
personal page, and none does anything at Cancel. A key's Change… closed by
a tap outside comes back as typed, until Cancel; while its Save is sent
its box stays and New secret and Revoke are off."""
import pytest

from conftest import URL, api_call
from helpers import (CUBE_CLOCK, CUBE_PAGE_PANEL, DIALOG_OPEN, LEAVING_DIALOG, answered, ax_name, boxes, choose_dots, click_aside, config_tab, dots_button,
                     first_thermostat_room, frames, hold, in_tile, open_main_menu, open_personal_page, own_page, question_box, safe_route, scroll_width,
                     sent_requests, settled, show_view, sign_out, undo, unhold, wait_held, wait_rooms, wait_until)

REBOOT = "**/api/v1/cubes/KEQ0000100/reboot"
# Forget key's question in the page's bundle, as ☰'s and the personal
# page's are written there: where an error is made up, none being asked yet.
FORGET = 'kind:"warning",text:t("me.forgetKeyAsk")'

# The word that opens the name of a warning and of an error, in the two
# languages of the cases.
KIND_WORDS = {"en": {"warning": "Warning:", "error": "Error:"}, "de": {"warning": "Warnung:", "error": "Fehler:"}}

# How the open question looks: its mark's symbol and colour, each answer's
# class and background, and the colours of the scheme's tokens they are
# drawn with.
LOOKS = """() => {
  const box = document.querySelector(".float.confirm-box"), mark = box.querySelector(".confirm-mark");
  const token = (name) => {
    const e = document.body.appendChild(document.createElement("i"));
    e.style.color = `var(--${name})`;
    const colour = getComputedStyle(e).color;
    e.remove();
    return colour;
  };
  return {
    mark: mark && [mark.querySelector("use").getAttribute("href"), getComputedStyle(mark).color],
    answers: [...box.querySelectorAll(".float-foot button")].map((b) => [b.classList[0], getComputedStyle(b).backgroundColor]),
    tokens: Object.fromEntries(["card", "accent", "warn", "warn-mark", "bad"].map((n) => [n, token(n)])),
  };
}"""
WARNING_MARK = ("#mark-warn", "warn-mark")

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


def focus_comes(page, locator, what):
    """The element of locator gets the focus."""
    ok, _ = settled(page, lambda: locator.evaluate("(e) => e === document.activeElement"), bool)
    assert ok, what


def looks_as(page, what, mark, answers):
    """The open question has the mark given, its symbol and the token of
    its colour, or none (None), and its answers, in their order, each with
    the token of its background."""
    got = page.evaluate(LOOKS)
    colour = got["tokens"]
    want = mark and [mark[0], colour[mark[1]]]
    assert got["mark"] == want, f"{what}: its mark: {got['mark']}, not {want}"
    want = [[cls, colour[token]] for cls, token in answers]
    assert got["answers"] == want, f"{what}: its answers: {got['answers']}, not {want}"


def kind_of(box):
    """What the question in box says it is: normal, warning or error."""
    return box.evaluate("(b) => ['warning', 'error'].find((k) => b.classList.contains('confirm-' + k)) || 'normal'")


def asks_in_place(page, case, around, button, what, kind="warning", press=None):
    """The button's press opens its question, of kind, under it, uncovered,
    the focus on the action, and moves no button of around; Escape closes
    it, the focus back on the button. press, where given, is how the question
    is asked from the button in its place: an item chosen in its menu."""
    button.scroll_into_view_if_needed()
    answered(page)
    before = around.evaluate(PLACES)
    (press or button.click)()
    box = question_box(page)
    box.wait_for(state="visible")
    focus_comes(page, box.locator(".confirm-yes"), f"{what}: the focus on the action")
    assert kind_of(box) == kind, f"{what}: {kind}, not {kind_of(box)}"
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
    """Set the clocks, Reboot and Remove, items of the Cube's menu ⋯, ask
    under ⋯, and the Cube's head stays as it is, on Cube settings and in
    System settings' list, where the panel's fold stays closed."""
    for view, panel in (("cube", page.locator(CUBE_PAGE_PANEL)), ("system", page.locator("#cubes-list .cube-panel[data-serial='KEQ0000100']"))):
        show_view(page, view)
        head = panel.locator(":scope > summary")
        head.wait_for(state="visible")
        for sel, what, kind in ((".cube-clock-btn", "Set the clocks", "normal"), (".cube-reboot-btn", "Reboot", "warning"),
                                (".remove-cube", "Remove", "warning")):
            asks_in_place(page, case, head, dots_button(panel, own=True), what + ", " + view, kind, press=lambda sel=sel, panel=panel: choose_dots(panel, sel, own=True))
        assert (panel.get_attribute("open") is not None) == (view == "cube"), f"{view}: the fold as it was"
    show_view(page, "tiles")


@pytest.mark.parametrize("sel, url, mark, colour", [(".cube-clock-btn", CUBE_CLOCK, None, "accent"), (".cube-reboot-btn", REBOOT, WARNING_MARK, "warn")],
                         ids=["normal", "warning"])
def test_enter_presses_the_action_and_escape_cancels(page, case, sel, url, mark, colour):
    """Set the clocks, where nothing is lost, is normal: no mark, Cancel
    white, the action in the accent. Reboot is a warning: the amber mark
    and an amber action. On both the action has the focus, so that Enter
    presses it (D15-C); Escape and a click outside press Cancel and send
    nothing."""
    held, sent = [], []
    hold(page, url, "POST", held, sent)
    try:
        show_view(page, "cube")
        panel = page.locator(CUBE_PAGE_PANEL)
        choose_dots(panel, sel, own=True)
        box = question_box(page)
        focus_comes(page, box.locator(".confirm-yes"), "the focus on the action")
        looks_as(page, "the question", mark, [("confirm-no", "card"), ("confirm-yes", colour)])
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        choose_dots(panel, sel, own=True)
        box.wait_for(state="visible")
        click_aside(page)
        box.wait_for(state="detached")
        frames(page)
        assert sent == [], f"nothing sent: {sent}"
        choose_dots(panel, sel, own=True)
        focus_comes(page, box.locator(".confirm-yes"), "the focus on the action again")
        page.keyboard.press("Enter")
        assert wait_held(page, held), "Enter presses the action"
        assert len(sent) == 1, f"once: {sent}"
    finally:
        unhold(page, url, held)
    box.wait_for(state="detached")
    show_view(page, "tiles")


def test_an_enter_held_down_does_not_answer(page, case):
    """Enter held down on the menu item that asks opens the question, and
    goes on repeating on its action, which has the focus: nothing is sent
    and the question stays. Enter pressed anew presses the action."""
    held, sent = [], []
    hold(page, REBOOT, "POST", held, sent)
    try:
        show_view(page, "cube")
        dots_button(page.locator(CUBE_PAGE_PANEL), own=True).click()
        page.locator(CUBE_PAGE_PANEL + " .cube-reboot-btn").focus()
        page.keyboard.down("Enter")
        box = question_box(page)
        focus_comes(page, box.locator(".confirm-yes"), "the focus on the action")
        for _ in range(3):
            page.keyboard.down("Enter")  # held: the key repeats
        page.keyboard.up("Enter")
        frames(page)
        assert sent == [] and box.is_visible(), f"the held Enter answers nothing: {sent}"
        page.keyboard.press("Enter")
        assert wait_held(page, held), "pressed anew, it does"
    finally:
        unhold(page, REBOOT, held)
    box.wait_for(state="detached")
    show_view(page, "tiles")


def test_the_second_click_of_a_double_click_does_not_answer(page, case):
    """A click that is the second of a double click presses neither answer:
    in a modal dialog a question moves up over its button, where the second
    click on that button would meet one. A click of its own does."""
    held, sent = [], []
    hold(page, REBOOT, "POST", held, sent)
    try:
        show_view(page, "cube")
        choose_dots(page.locator(CUBE_PAGE_PANEL), ".cube-reboot-btn", own=True)
        box = question_box(page)
        focus_comes(page, box.locator(".confirm-yes"), "the focus on the action")
        for answer in (".confirm-no", ".confirm-yes"):
            at = box.locator(answer).bounding_box()
            page.mouse.move(at["x"] + at["width"] / 2, at["y"] + at["height"] / 2)
            page.mouse.down(click_count=2)
            page.mouse.up(click_count=2)
            frames(page)
            assert box.is_visible() and sent == [], f"{answer} not pressed: {sent}"
        box.locator(".confirm-yes").click()
        assert wait_held(page, held), "a click of its own presses it"
    finally:
        unhold(page, REBOOT, held)
    box.wait_for(state="detached")
    show_view(page, "tiles")


def test_the_password_question_is_a_warning_of_three_answers(page, case):
    """A new password that could not be checked against the common ones:
    the amber mark; Cancel white, Use it anyway amber, as it goes against
    advice, and Try again in the accent, which has the focus, so that
    Enter fetches the list anew."""
    tries = []

    def fail(route):
        tries.append(route.request.url)
        route.abort("aborted")  # the code Chromium writes no console error for
    safe_route(page, "**/ui/common-passwords.bin", fail)
    page.evaluate("() => { MassimoParts.askPassword({ user: 'question-kinds', way: 'first' }); }")
    for field in ("#password-ask-new", "#password-ask-again"):
        page.locator(field).fill("mxtqvzlp")
    dialog = page.locator("dialog.password-ask")
    dialog.locator("button[type=submit]").click()
    box = question_box(page)
    retry = box.locator(".pw-ask-retry:not(.busy)")
    retry.wait_for()
    focus_comes(page, retry, "the focus on Try again")
    looks_as(page, "the password's question", WARNING_MARK, [("pw-ask-cancel", "card"), ("pw-ask-use", "warn"), ("pw-ask-retry", "accent")])
    before = len(tries)
    page.keyboard.press("Enter")
    assert wait_held(page, tries, n=before + 1), "Enter tries again"
    retry.wait_for()
    box.locator(".pw-ask-cancel").click()
    box.wait_for(state="detached")
    dialog.locator(".form-cancel").click()
    dialog.wait_for(state="hidden")


def error_question(new_context, guard, watch):
    """An error, made up from Forget key's question in the page's bundle,
    as nothing asks one yet: a page of its own with the question open,
    asked from ☰'s Sign out; the page and the question."""
    page = own_page(new_context, guard, watch, token="first")
    made = []

    def as_an_error(route):
        code = route.fetch().text()
        made.append(code.count(FORGET))
        route.fulfill(content_type="text/javascript", body=code.replace(FORGET, FORGET.replace("warning", "error")))
    safe_route(page, "**/ui/parts.js", as_an_error)
    page.goto(URL)
    wait_rooms(page)
    assert made and made[0], f"Forget key's question found in the bundle: {made}"
    open_main_menu(page)
    page.locator("#menu-logout").click()
    return page, question_box(page)


def test_an_error_has_a_red_mark(new_context, case, watch, guard):
    """An error, made up from Forget key's question in the page's
    bundle, as nothing asks one yet: the red cross, Cancel white and the
    action, which has the focus, in the accent."""
    page, box = error_question(new_context, guard, watch)
    focus_comes(page, box.locator(".confirm-yes"), "the focus on the action")
    assert kind_of(box) == "error"
    looks_as(page, "an error", ("#mark-x", "bad"), [("confirm-no", "card"), ("confirm-yes", "accent")])
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")


def named_by(page, box, case, kind, what):
    """The open question is named for a screen reader as its kind says, by
    Chromium's accessibility tree: its text alone where it is normal, and
    where it is a warning or an error the word of its kind first and once,
    then the text. The word is not drawn and not part of the text's
    element."""
    text = box.locator(".confirm-text").text_content()
    word = KIND_WORDS[case.lang].get(kind)
    key = {"warning": "question.kindWarning", "error": "question.kindError"}.get(kind)
    name = " ".join((ax_name(page, ".float.confirm-box") or "").split())
    assert name == (word + " " + text if word else text), f"{what}: its name is {name!r}, not {word!r} and then {text!r}"
    if word:
        assert page.evaluate("(k) => t(k)", key) == word, f"{what}: the page's word for it"
        assert name.startswith(word) and name.count(word) == 1, f"{what}: the word first and once: {name!r}"
        assert word not in box.inner_text(), f"{what}: the word is not drawn: {box.inner_text()!r}"
        assert word not in text, f"{what}: the word is no part of the text: {text!r}"


def test_a_warning_is_named_by_its_kind_and_a_normal_question_is_not(page, case):
    """Set the clocks, where nothing is lost, is named by its text alone;
    Reboot, a warning, by "Warning:" and then its text."""
    show_view(page, "cube")
    for sel, kind in ((".cube-clock-btn", "normal"), (".cube-reboot-btn", "warning")):
        choose_dots(page.locator(CUBE_PAGE_PANEL), sel, own=True)
        box = question_box(page)
        focus_comes(page, box.locator(".confirm-yes"), f"{kind}: the focus on the action")
        assert kind_of(box) == kind, f"{kind}, not {kind_of(box)}"
        named_by(page, box, case, kind, kind)
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
    show_view(page, "tiles")


def test_an_error_is_named_by_its_kind(new_context, case, watch, guard):
    """An error, made up as test_an_error_has_a_red_mark does, is named by
    "Error:" and then its text."""
    page, box = error_question(new_context, guard, watch)
    focus_comes(page, box.locator(".confirm-yes"), "the focus on the action")
    assert kind_of(box) == "error"
    named_by(page, box, case, "error", "an error")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")


def test_the_repairs_open_under_the_facts_and_settings(page, case):
    """On Cube settings the repairs' box, opened from the item Repair… of
    ⋯, opens in the panel's body, under its facts and settings, and no
    button of the head moves."""
    show_view(page, "cube")
    panel = page.locator(CUBE_PAGE_PANEL)
    head = panel.locator(":scope > summary")
    head.wait_for(state="visible")
    answered(page)
    before = head.evaluate(PLACES)
    choose_dots(panel, ".repair-open", own=True)
    box = panel.locator(".repair-box")
    box.wait_for(state="visible")
    answered(page)
    assert head.evaluate(PLACES) == before, f"no button moves: {before}, then {head.evaluate(PLACES)}"
    ok, got = settled(page, lambda: page.evaluate("""([info, form, box]) => {
      const r = (s) => document.querySelector(s).getBoundingClientRect();
      return { box: r(box).top, info: r(info).bottom, form: r(form).bottom };
    }""", [CUBE_PAGE_PANEL + " .cube-info", CUBE_PAGE_PANEL + " .cube-form", CUBE_PAGE_PANEL + " .repair-box"]),
                      lambda g: g["box"] >= max(g["info"], g["form"]) - 1)
    assert ok, f"the box under the facts and the settings: {got}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    choose_dots(panel, ".repair-open", own=True)
    box.wait_for(state="detached")
    show_view(page, "tiles")


def test_a_question_on_a_devices_form_moves_no_button(page, case):
    """Remove from the Cube, an item of the device's menu ⋯, asks under ⋯ and a move under Send;
    Cancel and a click outside leave the new room chosen, which Reset takes
    back; nothing is sent."""
    removed = sent_requests(page, "DELETE", "**/devices/**")
    written = sent_requests(page, "PUT", "**/devices/**")
    room = first_thermostat_room(page)
    tile = page.locator(in_tile(room))
    config_tab(tile, "devices")
    form = tile.locator(".cfg-device").first
    form.wait_for(state="visible")
    asks_in_place(page, case, form, dots_button(form), "Remove from the Cube", press=lambda: choose_dots(form, ".remove-device"))
    select = form.locator("select[name=room_id]")
    here = select.input_value()
    other = next(v for v in select.locator("option").evaluate_all("(os) => os.map((o) => o.value)") if v != here)
    select.select_option(other)
    send = form.locator("button[type=submit]")
    asks_in_place(page, case, form, send, "a move", "normal")
    assert select.input_value() == other, "Escape leaves the new room chosen"
    send.click()
    question_box(page).locator(".confirm-no").click()
    assert select.input_value() == other, "and so does Cancel"
    send.click()
    question_box(page).wait_for(state="visible")
    click_aside(page)
    question_box(page).wait_for(state="detached")
    assert select.input_value() == other, "and a click outside"
    form.locator("input[name=name]").press("Enter")  # sends the form: the question takes the focus from the field
    focus_comes(page, question_box(page).locator(".confirm-yes"), "asked by Enter in a field, the focus on the action")
    page.keyboard.press("Escape")
    question_box(page).wait_for(state="detached")
    form.locator(".form-reset").click()
    ok, got = settled(page, select.input_value, lambda v: v == here)
    assert ok, f"Reset puts the room back: {got}"
    frames(page)
    assert removed == [] and written == [], "nothing sent"


def test_the_answers_stay_in_view_where_the_content_scrolls(page, case):
    """Content too long for the window scrolls between the question's text
    and its answers, which stay in view."""
    show_view(page, "cube")
    choose_dots(page.locator(CUBE_PAGE_PANEL), ".cube-reboot-btn", own=True)
    box = question_box(page)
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
    hold(page, CUBE_CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        choose_dots(page.locator(CUBE_PAGE_PANEL), ".cube-clock-btn", own=True)
        box = question_box(page)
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
        assert question_box(page).count() == 0, "the sign-out takes the question"
    finally:
        unhold(page, CUBE_CLOCK, held)


def test_revoke_asks_and_sends_nothing_at_cancel(page, case, after_pages):
    """Revoke, in a key's ⋯, asks under ⋯, naming the key; Cancel sends
    nothing, Yes revokes."""
    label = f"ui-test-ask-{case.width}-{case.lang}"
    key = own_key(after_pages, label)
    sent = sent_requests(page, "DELETE", "**/api/v1/users/owner/tokens/*")
    show_view(page, "profile")
    row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
    row.wait_for()
    def revoke():
        choose_dots(row, ".revoke-token")
    asks_in_place(page, case, row, dots_button(row), "Revoke", press=revoke)
    revoke()
    box = question_box(page)
    assert box.locator(".confirm-text").inner_text() == page.evaluate("(l) => t('users.revokeAsk', {label: l})", label), "what it ends"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    frames(page)
    assert sent == [], f"nothing sent: {[r.url for r in sent]}"
    revoke()
    box.locator(".confirm-yes").click()
    row.wait_for(state="detached")
    assert [r.url.rsplit("/", 1)[1] for r in sent] == [str(key["id"])], "one DELETE, at Yes"
    show_view(page, "tiles")


def test_a_keys_change_closed_outside_comes_back_as_typed(page, case, after_pages):
    """Change…'s box is a dialog named after the key while it is open. A tap
    outside it, or Escape, closes it and keeps what was typed, and the dialog
    before a sign-out lists the form and opens it; Cancel drops it. Save stays
    in view as what is typed makes the form longer."""
    label = f"ui-test-keep-{case.width}-{case.lang}"
    key = own_key(after_pages, label)
    sent = sent_requests(page, "PUT", "**/api/v1/users/owner/tokens/*")
    show_view(page, "profile")
    row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
    row.wait_for()
    dots = dots_button(row)

    def change():
        choose_dots(row, ".change-key")
    form = row.locator("form.token-change")
    addresses = form.locator("input[name=allowed_from]")
    named = page.get_by_role("dialog", name=page.evaluate("(l) => t('users.changeKeyLabel', { label: l })", label), exact=True)
    assert named.count() == 0, "no dialog of the key before it is asked for"
    change()
    named.wait_for(state="visible")
    addresses.fill("192.0.2.10")  # the switch for managing users comes under it
    assert scroll_width(page) <= case.width, "no horizontal scroll with the box"
    ok, _ = settled(page, lambda: form.locator("button[type=submit]").evaluate(SEEN), bool)
    assert ok, "Save in view, nothing over it"
    click_aside(page)
    named.wait_for(state="hidden")
    change()
    form.wait_for(state="visible")
    assert addresses.input_value() == "192.0.2.10", "as typed"
    page.keyboard.press("Escape")
    form.wait_for(state="hidden")
    focus_comes(page, dots, "Escape gives the focus back to ⋯")
    sign_out(page)
    listed = page.locator(LEAVING_DIALOG + " .dialog-form", has_text=label)
    listed.wait_for(state="visible")
    listed.click()
    form.wait_for(state="visible")
    assert addresses.input_value() == "192.0.2.10", "the dialog opens it as typed"
    form.locator(".form-cancel").click()
    form.wait_for(state="hidden")
    change()
    form.wait_for(state="visible")
    assert addresses.input_value() == "", "Cancel drops it"
    form.locator(".form-cancel").click()
    assert sent == [], "nothing sent"
    show_view(page, "tiles")


def test_a_keys_change_stays_while_it_saves(page, case, after_pages):
    """While Change…'s Save is sent, ⋯ turns, its Change… leaves the box
    open, and New secret and Revoke are off, so that no second box opens
    beside it; the save failed, the box is still there with what was typed,
    and they are on again."""
    key = own_key(after_pages, f"ui-test-saving-{case.width}-{case.lang}")
    url = f"**/api/v1/users/owner/tokens/{key['id']}"
    held, sent = [], []
    hold(page, url, "PUT", held, sent)
    try:
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
        row.wait_for()
        form = row.locator("form.token-change")
        others = row.locator(".new-secret, .revoke-token")
        choose_dots(row, ".change-key")
        addresses = form.locator("input[name=allowed_from]")
        addresses.fill("192.0.2.10")
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "Save sends"
        assert dots_button(row).get_attribute("aria-busy") == "true", "⋯ turns while the key's change is sent"
        dots_button(row).click()
        items = row.locator(".menu-items button")
        items.first.wait_for(state="visible")
        ok, _ = settled(page, lambda: all(b.evaluate(SEEN) for b in items.all()), bool)
        assert ok, "⋯ opens over the box: nothing lies over its items"
        row.locator(".change-key").click()
        frames(page)
        assert form.is_visible(), "the box stays"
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
    box = question_box(page)
    box.locator(".pw-ask-retry:not(.busy)").wait_for()
    ok, _ = settled(page, lambda: page.evaluate(UNCOVERED), bool)
    assert ok, "nothing over the question or cutting it off"
    ok, got = settled(page, lambda: boxes(page, box, dialog), lambda g: g[0]["y"] + g[0]["height"] > g[1]["y"] + g[1]["height"])
    assert ok, f"past the dialog's edge: {got}"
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
    box = question_box(page)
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
    box = question_box(page)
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
