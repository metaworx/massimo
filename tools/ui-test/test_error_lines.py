# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The errors that dialogs and forms drew by hand are result lines now
(shared/result.tsx; AP UiCleanup v1.2, Block 6): each keeps its element,
its classes and its role, has a × and no time, and where it stood empty in
the page until it was needed it stands so (kept): in the accessibility
tree, empty, taking no room. The × takes no room either: the buttons
under a dialog's error stay where they were, and the error takes the
focus from no field. The password's dialog, wrong, and the dialog of the
server's first password, refused before it asks, are here; the other
dialogs' and forms' errors are checked where their tests make them
(assert_error_x of the kit)."""
import json

from helpers import ASK_OPEN, assert_error_colour, assert_error_x, frames, wait_until

DIALOG = "dialog.password-ask"
LINE = f"{DIALOG} .password-ask-error"
BOXES = [f"{DIALOG} .form-cancel", f"{DIALOG} button[type=submit]"]

# What an empty kept line is: its element drawn and empty, its text's role in the tree, its box without height or margin.
IDLE = """(s) => { const p = document.querySelector(s), text = p.querySelector('.result-text'), css = getComputedStyle(p);
  return {drawn: css.display !== 'none', empty: text.textContent === '' && !p.querySelector('.result-x:not([hidden])'), role: text.getAttribute('role'),
          height: p.getBoundingClientRect().height, margin: css.marginTop + ' ' + css.marginBottom}; }"""


def ask_for(page, way):
    """The password's dialog open, asking for the owner's password by way,
    and settled as ask_from of the kit has it: its field visible and the
    draws done, so that no late draw of the box lands in what a case does
    next; the wait is for the draws, never for a time."""
    page.evaluate("(way) => { MassimoParts.askPassword({ user: 'owner', way }); }", way)
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    page.locator("#password-ask-new" if way == "first" else "#password-ask-input").wait_for(state="visible")
    frames(page)


def said(page, text):
    """Waits until the dialog's error line says text; its words."""
    assert wait_until(page, f"document.querySelector({json.dumps(LINE)}).textContent === {json.dumps(text)}", 5), \
        f"the dialog's error says {text!r}: {page.locator(LINE).text_content()!r}"


def test_a_wrong_password_in_the_dialog_has_a_x(page, case, watch):
    """The dialog's line stands empty before a failure, in the tree with its
    alert role and taking no room; a wrong password is said in it, in the
    error colour, with a × that moves neither its buttons nor the focus
    from the field, and axe finds nothing in the dialog; the × closes it and gives the
    focus back to the field, which the user has emptied, so that Send is
    off and cannot take it; the same words said again are a line again."""
    watch.expected += [("/api/v1/login", 401)]
    ask_for(page, "password")
    idle = page.evaluate(IDLE, LINE)
    assert idle == {"drawn": True, "empty": True, "role": "alert", "height": 0, "margin": "0px 0px"}, f"the empty line, kept: {idle}"
    wrong = page.evaluate("t('login.wrong')")
    for again in (False, True):
        page.locator("#password-ask-input").fill("not-the-password")
        with page.expect_response(lambda r: r.url.endswith("/api/v1/login") and r.status == 401):
            page.locator(f"{DIALOG} button[type=submit]").click()
        said(page, wrong)
        assert page.locator(LINE).get_attribute("class").split() == ["small", "password-ask-error", "bad", "result-closable"], \
            f"its classes: {page.locator(LINE).get_attribute('class')}, the second time too: {again}"
        assert page.locator(LINE + " .result-text").get_attribute("role") == "alert", "its role"
        # a wrong password stays in the field, selected; the user empties it: Send is off, and the control last used cannot take the focus back
        page.locator("#password-ask-input").fill("")
        assert page.locator(f"{DIALOG} button[type=submit]").is_disabled(), "Send is off with the field empty"
        # the error colour, as an ordinary result line's error has it, in light and in dark, and axe finds nothing in the dialog in either
        assert_error_colour(page, LINE, dialog=DIALOG)
        # the × is pressed: the line closes and the focus is back in the field
        assert_error_x(page, LINE, BOXES, field="#password-ask-input")
        assert page.evaluate(IDLE, LINE) == idle, "closed, it is the empty kept line again"
    page.locator(f"{DIALOG} .form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"


def test_a_refusal_of_the_first_password_has_a_x(page, case):
    """The dialog of the server's first password says what it refuses
    before it asks, here a password with no repetition, in the line, which
    has a × that moves neither the buttons nor the focus from the field
    the refusal sent it to, and gives it back there."""
    ask_for(page, "first")
    page.locator("#password-ask-new").fill("a-fine-password-1")
    page.locator("#password-ask-again").fill("")
    page.locator(f"{DIALOG} button[type=submit]").click()
    said(page, page.evaluate("t('setup.mismatch')"))
    assert_error_x(page, LINE, BOXES, field="#password-ask-new")
    assert page.evaluate(IDLE, LINE)["empty"], "closed by its ×, the line is empty again"
    page.locator(f"{DIALOG} .form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
