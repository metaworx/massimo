# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The menu ⋯ in a section card's head (ui/src/chrome/Cards.tsx, shared/
card.ts cardMenu; AP Dropdowns v1.4, Block 18): Add a user…, Add a role…,
Add a provider… and Look again, which were buttons at the end of their
cards. The ⋯ is the head's right-most item, the help's ? left of it, at
390 px at the head's top right, and the badges and the pill are not pushed
out; it is named after the card; each item is there for who may do what its
button did, and a card with no item has no ⋯. An item opens the card's fold,
then the form, the focus in its first field, also where the form is shown
already; the form's Cancel and Create give the focus back to the card's ⋯,
which stays while the form is shown, and a provider that Yes removes, the
last one, leaves the focus there. Look again turns the ⋯ while it looks and
its line stays under the found installations."""
import json

import pytest

from conftest import api_call
from helpers import (card_dots, choose_dots, dots_button, frames, hold, named_buttons, open_system_panel, reads_of, scroll_width, show_view, stub_me, undo,
                     wait_held, wait_until)

# The ⋯ in the head of the card of an id.
CARD_DOTS = "#%s .section-menu > details.dots > summary"

# A card's head: how the ⋯ lies against it, and the ? and the badges. ⋯ ends where the head's padding does, as its right-most item, its top is the
# title's, the ? is left of it, and nothing of the head is outside it.
HEAD = """(id) => {
  const head = document.querySelector('#' + id + ' > .section-head');
  const h = head.getBoundingClientRect(), pad = parseFloat(getComputedStyle(head).paddingRight);
  const dots = head.querySelector(':scope > .section-menu > details.dots > summary').getBoundingClientRect();
  const help = head.querySelector(':scope > [data-help] .help-btn').getBoundingClientRect();
  const title = head.querySelector(':scope > h3').getBoundingClientRect();
  const shown = [...head.children].filter((e) => !e.classList.contains('help-text') && e.getClientRects().length);
  const rect = (sel) => { const e = head.querySelector(sel); return e && e.getClientRects().length ? e.getBoundingClientRect() : null; };
  const badges = rect(':scope > .section-badges'), pill = rect(':scope > .section-pill > .problems');
  return { right: h.right - pad - dots.right, apart: dots.left - help.right, top: Math.abs(dots.top - title.top),
           inside: shown.every((e) => { const r = e.getBoundingClientRect(); return r.left >= h.left - 0.5 && r.right <= h.right + 0.5; }),
           last: shown[shown.length - 1].classList.contains('section-menu'), wide: head.scrollWidth <= head.clientWidth + 1,
           badges: badges && { in: badges.right <= h.right + 0.5 && badges.left >= h.left - 0.5, before: badges.right <= help.left + 0.5, under: badges.top >= title.bottom - 1 },
           pill: pill && { in: pill.right <= help.left + 0.5 && pill.left >= h.left, top: Math.abs(pill.top - title.top) } };
}"""

# What the card's ⋯ holds as a user sees it: the texts of its items, [] for a card shown with no ⋯, null for a card that is not shown.
HELD = """(id) => {
  const card = document.getElementById(id);
  if (!card || card.offsetParent === null) return null;
  return [...card.querySelectorAll(':scope > .section-head > .section-menu > details.dots .menu-items button')].map((b) => b.textContent);
}"""

CARDS = ("sys-users", "sys-roles", "sys-providers", "sys-integrations")


def looks(body):
    """The LAN's answer as a server that looks gives it, with nothing found."""
    return dict(body or {}, looks=True, found=[])


def looking(page):
    """The test server does not look on the LAN: its answer is read as looking, with nothing found, for Look again."""
    reads_of(page).change("**/api/v1/integrations/found*", looks)


def title_of(page, card):
    """The text of a card's title."""
    return page.locator(f"#{card} .section-title").inner_text()


def test_a_cards_menu_ends_its_head_with_the_help_left_of_it(page, case):
    """The four cards' ⋯ is the head's right-most item, its ? left of it,
    ⋯ at the top of the head, named after the card, and nothing sticks out of
    the head or the page, with the badges and, where the Users card holds an
    unsaved form, its pill beside them. Escape gives the focus back to ⋯."""
    looking(page)
    show_view(page, "system")
    for card in CARDS:
        page.locator(CARD_DOTS % card).wait_for()
        got = page.evaluate(HEAD, card)
        assert got["last"] and got["inside"] and got["wide"], f"{card}: ⋯ the right-most item, nothing outside the head: {got}"
        assert abs(got["right"]) < 1.5 and got["apart"] >= 0 and got["top"] < 8, f"{card}: ⋯ at the head's right end, the ? left of it: {got}"
        if got["badges"]:
            assert got["badges"]["in"] and (got["badges"]["under"] if case.width < 481 else got["badges"]["before"]), f"{card}: the badges not pushed out: {got}"
        label = page.evaluate("(k) => t('card.menuLabel', { title: t(k) })", {"sys-users": "users.title", "sys-roles": "roles.title",
                                                                             "sys-providers": "providers.title", "sys-integrations": "integrations.title"}[card])
        assert page.locator(CARD_DOTS % card).get_attribute("aria-label") == label, f"{card}: ⋯ is named after the card"
        assert title_of(page, card) in label, f"{card}: the card's title in the name"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "System settings, the cards' ⋯")

    # Users' pill beside the badges: an unsaved form left
    panel = open_system_panel(page, ".user-panel[data-name='operator']")
    panel.locator("input[name=display_name]").fill(f"typed {case.width}")
    card_dots(page, "sys-users").focus()
    assert wait_until(page, "!!document.querySelector('#sys-users .section-pill .problems')", 5), "the card's pill shows the unsaved form"
    got = page.evaluate(HEAD, "sys-users")
    assert got["pill"] and got["pill"]["in"] and got["pill"]["top"] < 8, f"the pill left of the ?, in the first row: {got}"
    assert got["last"] and got["inside"] and abs(got["right"]) < 1.5 and got["badges"]["in"], f"⋯ still right-most with the pill: {got}"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the pill"
    panel.locator(".form-reset").click()
    assert wait_until(page, "!document.querySelector('#sys-users .section-pill .problems')", 5), "Reset: no pill"
    panel.locator("> summary").click()

    # Escape gives the focus back to ⋯
    dots = card_dots(page, "sys-roles")
    dots.click()
    page.locator("#role-add").wait_for(state="visible")
    page.keyboard.press("Escape")
    page.locator("#role-add").wait_for(state="hidden")
    assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-roles"), 5), "Escape gives the focus back to ⋯"
    show_view(page, "tiles")


def test_each_item_is_there_for_who_may_do_what_its_button_did(page, case):
    """With the capabilities a role holds (the page signed in with them, the
    server's answer stubbed by stub_me): Add a user… for users or guests, not
    for integrations alone, which still sees the Users card, with no ⋯; Add a
    role… for roles; Add a provider… for auth; Look again for integrations,
    where the server looks; none where the role holds none of them, whose
    cards are not shown, and so no ⋯."""
    looking(page)
    show_view(page, "system")
    words = {k: page.evaluate("(k) => t(k)", k) for k in ("users.add", "roles.add", "providers.add", "integrations.lookAgain")}
    assert words["users.add"].endswith("…") and words["roles.add"].endswith("…") and words["providers.add"].endswith("…"), f"the items that open a form end in …: {words}"
    assert not words["integrations.lookAgain"].endswith("…"), "Look again acts at once"
    cases = (
        (["read", "users"], {"sys-users": [words["users.add"]]}),
        (["read", "guests"], {"sys-users": [words["users.add"]]}),
        (["read", "integrations"], {"sys-users": [], "sys-integrations": [words["integrations.lookAgain"]]}),
        (["read", "roles"], {"sys-roles": [words["roles.add"]]}),
        (["read", "auth"], {"sys-providers": [words["providers.add"]]}),
        (["read"], {}),
    )
    try:
        for caps, want in cases:
            stub_me(page, caps)
            for card in CARDS:
                ok = wait_until(page, "JSON.stringify((%s)(%r)) === %r" % (HELD, card, json.dumps(want.get(card), ensure_ascii=False)), 5)
                assert ok, f"{caps}: the ⋯ of {card} holds {page.evaluate(HELD, card)}, not {want.get(card)}"
            page.unroute("**/api/v1/me")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


# Each list's card, its item, its form's place and the form's first and a later field.
ADDS = {"user": ("sys-users", "#user-add", "#user-new", "name", "display_name"), "role": ("sys-roles", "#role-add", "#role-new", "key", "name"),
        "provider": ("sys-providers", "#provider-add", "#provider-new", "key", "issuer")}


@pytest.mark.parametrize("what", list(ADDS))
def test_an_item_opens_the_fold_and_the_form_with_the_focus_in_its_first_field(page, case, what):
    """Add a user…, Add a role… or Add a provider…, chosen from the ⋯ of a
    card that is folded: the card opens (and stays open in this browser),
    the form is shown and has the focus in its first field (the page
    scrolls to the field as a focus does, which takes a long list's head out of
    view, as the Add button's did). Chosen again with a later field typed in,
    the form stays as it is and the focus goes to its first field. Cancel gives
    the focus back to the card's ⋯, which was there all the time."""
    card, item, box, first, later = ADDS[what]
    show_view(page, "system")
    fold = page.locator(f"#{card} .section-fold")
    fold.wait_for()
    if fold.get_attribute("aria-expanded") == "true":
        fold.click()
    assert fold.get_attribute("aria-expanded") == "false", "the card folded"
    assert page.locator(CARD_DOTS % card).is_visible(), "the card's ⋯ is shown while it is folded"
    card_dots(page, card, item)
    form = page.locator(box)
    form.locator(f"[name={first}]").wait_for(state="visible")
    assert fold.get_attribute("aria-expanded") == "true", "the item opened the card"
    assert page.evaluate("document.activeElement.name") == first and page.evaluate("(b) => !!document.activeElement.closest(b)", box), "the focus in the first field"
    assert page.locator(item).count() == 1 and card_dots(page, card).is_visible(), "the item and ⋯ stay while the form is shown"
    form.locator(f"[name={later}]").fill("typed")
    card_dots(page, card, item)
    assert wait_until(page, "document.activeElement.name === %r" % first, 5), "chosen again, the focus goes to the first field"
    assert form.locator(f"[name={later}]").input_value() == "typed", "and what is typed stays"
    assert page.locator(box + " form").count() == 1, "one form"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    form.locator(".form-cancel").click()
    assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % card), 5), "Cancel gives the focus back to the card's ⋯"
    assert page.locator(box + " form").count() == 0, "the form closed"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_create_gives_the_focus_back_to_the_cards_menu(page, case):
    """A role made from Add a role…'s form: Create sends it, the form goes and
    the focus is on the card's ⋯; Add a user…'s form closed by Cancel gives it
    back there too, and a keyboard user opens the same form from ⋯ with
    ArrowDown and Enter."""
    key = f"cm{case.width}{case.lang}"
    undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    try:
        show_view(page, "system")
        card_dots(page, "sys-roles", "#role-add")
        form = page.locator("#role-new form")
        form.locator("[name=key]").fill(key)
        form.locator("button[type=submit]").click()
        assert wait_until(page, "!document.querySelector('#role-new form')", 10), "the form closed once the role is made"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-roles"), 5), "Create gives the focus to the card's ⋯"
        page.locator(f".role-panel[data-key='{key}']").wait_for()

        # by the keys: ⋯ focused, ArrowDown opens it on its item, Enter chooses it
        dots_button(page.locator("#sys-users .section-menu")).focus()
        page.keyboard.press("ArrowDown")
        assert wait_until(page, "document.activeElement.id === 'user-add'", 5), "ArrowDown opens ⋯ on Add a user…"
        page.keyboard.press("Enter")
        page.locator("#user-new [name=name]").wait_for(state="visible")
        assert wait_until(page, "document.activeElement.name === 'name' && !!document.activeElement.closest('#user-new')", 5), "Enter shows the form, the focus in it"
        page.locator("#user-new .form-cancel").click()
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-users"), 5), "Cancel gives the focus back to ⋯"
    finally:
        undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    show_view(page, "tiles")


def test_the_last_provider_removed_leaves_the_focus_on_the_cards_menu(page, case):
    """A provider that Yes removes, the only one, with the form of a new
    one shown: the focus is on the card's ⋯, not on a button that is gone
    (test_head_dots.py has the neighbour's ⋯ where there is one). The list
    the page reads holds this provider alone, whatever another test of the
    server has made meanwhile, so that it is the last."""
    key = f"cm{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    api_call("POST", "api/v1/providers", {"key": key, "name": "Card menu", "issuer": "https://issuer.example.org", "client_id": "x", "enabled": False})
    reads_of(page).change("**/api/v1/providers", lambda body: [p for p in body or [] if p["key"] == key])
    try:
        show_view(page, "system")
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.wait_for()
        assert page.locator(".provider-panel").count() == 1, "this provider is the only one in the list"
        card_dots(page, "sys-providers", "#provider-add")
        page.locator("#provider-new input").first.wait_for(state="visible")
        choose_dots(panel, ".remove-provider", own=True)
        panel.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{key}']\")", 5), "the provider removed"
        assert page.locator(".provider-panel").count() == 0, "none is left"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-providers"), 5), "the focus on the card's ⋯"
    finally:
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def test_look_again_turns_the_menu_and_its_line_stays_in_the_card(page, case):
    """Look again is an item of Integrations' ⋯: while the look at the LAN
    runs, held here, ⋯ turns (busy, aria-busy) and a second choice sends
    nothing more; once it has answered ⋯ is still, and the line that says how
    many were found is under the found installations, in the card's body."""
    looking(page)
    show_view(page, "system")
    card_dots(page, "sys-integrations").wait_for()
    held, sent = [], []
    hold(page, "**/api/v1/integrations/found*", "GET", held, sent)
    try:
        dots = card_dots(page, "sys-integrations", "#integrations-look")
        assert wait_held(page, held, 10), "the look held"
        assert dots.evaluate("(b) => b.classList.contains('busy') && b.getAttribute('aria-busy') === 'true'"), "⋯ turns while the look runs"
        card_dots(page, "sys-integrations", "#integrations-look")
        frames(page)
        assert len(held) == 1, f"a second choice sends nothing: {len(held)} held"
        route = held.pop()
        route.fulfill(status=200, content_type="application/json", body='{"found": [], "looks": true}')
        assert wait_until(page, "!document.querySelector(%r).classList.contains('busy')" % (CARD_DOTS % "sys-integrations"), 10), "⋯ still once it has answered"
        assert wait_until(page, "document.getElementById('integrations-msg').textContent === tn('integrations.lookDone', 0)", 10), "the line says how it went"
        assert page.locator("#sys-integrations-body #integrations-msg").count() == 1, "the line is in the card's body"
        assert page.locator("#sys-integrations .section-head #integrations-msg").count() == 0, "not in its head"
    finally:
        for route in held:
            route.continue_()
        page.unroute("**/api/v1/integrations/found*")
    show_view(page, "tiles")
