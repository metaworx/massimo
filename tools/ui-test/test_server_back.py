# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The web page's side of the app's Back on a server's page (AP AppPages
v1.4, Block 15; F1 to F3): the app runs `MassimoParts.closeTop()` in the page
shown, and the page closes the box opened last as Escape does, the ☰, a
question and a modal dialog among them, answering whether there was one. With
nothing open it answers false; a held box counts as found and stays; the
browser's own page is unchanged by it."""
from helpers import (ASK_OPEN, CUBE_CLOCK, CUBE_PAGE_PANEL, choose_dots, frames, hold, open_main_menu, own_page, question_box, show_view, unhold,
                     wait_held, wait_until)

CLOSE_TOP = "() => MassimoParts.closeTop()"


def test_nothing_open_answers_false(page, case):
    """With nothing open on the page, closeTop answers false and closes nothing."""
    assert page.evaluate(CLOSE_TOP) is False, "nothing open"
    assert page.evaluate("!document.getElementById('nav-menu').open"), "☰ stays closed"


def test_the_menu_closes_with_the_focus_on_its_button(page, case):
    """With ☰ open closeTop closes it, answers true, and the focus is on
    ☰'s button; a second call finds nothing."""
    menu = open_main_menu(page)
    assert page.evaluate(CLOSE_TOP) is True, "☰ was open"
    assert wait_until(page, "!document.getElementById('nav-menu').open", 5), "☰ closed"
    assert wait_until(page, "document.activeElement === document.querySelector('#nav-menu > summary')", 5), "the focus on ☰'s button"
    assert menu.get_attribute("open") is None
    assert page.evaluate(CLOSE_TOP) is False, "nothing left"


def test_a_question_closes_and_the_page_stays(page, case):
    """With a question open (Forget key, in ☰) closeTop closes the box,
    answers true, and the page stays signed in."""
    open_main_menu(page)
    page.locator("#menu-logout").click()
    box = question_box(page)
    box.wait_for(state="visible")
    assert page.evaluate(CLOSE_TOP) is True, "the question was open"
    box.wait_for(state="detached")
    assert not page.evaluate("document.getElementById('login-dialog').open"), "not signed out"
    assert page.evaluate(CLOSE_TOP) is False, "nothing left"


def test_a_modal_dialog_closes(page, case):
    """With a modal dialog that joined the stack open (the password's ask)
    closeTop closes it and answers true."""
    page.evaluate("""() => {
      window.__answer = 'waiting';
      MassimoParts.askPassword({ user: 'operator', way: 'password' }).then((a) => { window.__answer = a; });
    }""")
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    assert page.evaluate(CLOSE_TOP) is True, "the dialog was open"
    assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "the dialog closed, asked none"
    assert page.evaluate(CLOSE_TOP) is False, "nothing left"


def test_a_held_box_answers_true_and_stays(page, case):
    """A question whose Yes is on its way is held: closeTop answers true
    (Back found it) and the box stays."""
    held, sent = [], []
    hold(page, CUBE_CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        choose_dots(page.locator(CUBE_PAGE_PANEL), ".cube-clock-btn", own=True)
        box = question_box(page)
        box.locator(".confirm-yes").click()
        assert wait_held(page, held), "Yes sends"
        assert page.evaluate(CLOSE_TOP) is True, "the held box counts as found"
        frames(page)
        assert box.is_visible(), "and stays"
    finally:
        unhold(page, CUBE_CLOCK, held)


def test_the_sign_in_cards_menu_closes(new_context, case, watch, guard):
    """On the sign-in card, with its ☰ open (F1: the app's Back left the
    server with it open), closeTop closes it and answers true; a second call
    finds nothing."""
    page = own_page(new_context, guard, watch, ready="card")
    page.locator("#login-ways .login-way[data-way='password']").click()
    page.locator("#login-menu > summary").click()
    page.locator("#login-lang").wait_for(state="visible")
    assert page.evaluate(CLOSE_TOP) is True, "the card's ☰ was open"
    assert wait_until(page, "!document.getElementById('login-menu').open", 5), "the card's ☰ closed"
    assert page.evaluate(CLOSE_TOP) is False, "nothing left"
