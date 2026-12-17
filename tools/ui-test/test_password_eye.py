# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The password fields' eye (AP MobileApp, D84-A; ui/src/shared/password.tsx):
a button at a password field's right end, inside its box, a closed eye
while the password is hidden and an open one while it shows, labelled
Show password and Hide password and pressed while it shows, keyboard
operable; it turns the field's type between password and text, keeping
its value, its caret and its autocomplete; the password hidden again at
each opening of the sign-in card and at the submit. Every password
field has it: the sign-in's, the first owner's and My profile's new
password, one eye for the password and its repetition, which turns both
to text (AP MobileApp, Block 20) and hides the repetition while the
password shows, its value kept equal and empty again once the eye hides
the password (AP AppPages, Block 10), My profile's current one and System
settings → Users' (Add a user's and a user's Reset password…, AP Dropdowns v1.4,
Block 17); an API key's field has none. The repetition of a new
password is outlined in red while it differs, a line under it saying so
(D98-A). The server's
setting auth.password_reveal turns it off, as /healthz says before
anyone signs in: then no field shows the eye, and the browser's own eye
stays hidden; System settings → Users has its switch, and the page's
fields follow it at once. The box is the field's frame, with its border,
its ring and its red, and the dice and the eye are in its flow beside the
input, none over it, so that a password manager's icon at the input's
right edge is not under them (AP Dropdowns v1.4, Block 16, D51-A).
In a browser and in the app (fake_bridge.js).
The console is not watched where the page starts without a token: its
first requests are refused on purpose, as in test_login.py."""
import json

import pytest

from conftest import URL
from helpers import (choose_dots, open_add_user, OPERATOR_PASSWORD, close_fold, frames, named_buttons, open_fold, safe_route, show_view, wait_rooms, wait_until, sign_in,
                     own_page, EYE_STATE, OPEN_SERVER, eye_of, owner_card, reopen, say_reveal, scroll_width, stub_creation, STUB_REGISTER)

SHOW = {"en": "Show password", "de": "Passwort zeigen"}
HIDE = {"en": "Hide password", "de": "Passwort verbergen"}


def state(page, field):
    return page.evaluate(EYE_STATE, field)


def hidden(s, case, what):
    assert s["type"] == "password" and s["pressed"] == "false" and s["label"] == SHOW[case.lang] and s["tip"] == SHOW[case.lang] \
        and s["title"] is None and s["icon"] == "#icon-eye-off", f"{what}: hidden, a closed eye, Show password: {s}"


def shown(s, case, what):
    assert s["type"] == "text" and s["pressed"] == "true" and s["label"] == HIDE[case.lang] and s["icon"] == "#icon-eye", \
        f"{what}: shown, an open eye, Hide password: {s}"


def check_eye(page, case, field, value, pair=None):
    """The field's eye turns it to text and back, the value, the caret and
    the autocomplete kept and the focus in the field, by a click and by
    the keyboard; with pair, the repetition's field, which has no eye of
    its own and turns with it."""
    eye = eye_of(page, field)
    eye.wait_for(state="visible")
    s = state(page, field)
    hidden(s, case, field)
    controls = field + (" " + pair if pair else "")
    assert s["inside"] and s["beside"] and s["controls"] == controls, \
        f"{field}: the eye inside its box at its right end, beside the input, naming what it turns: {s}"
    page.locator("#" + field).fill(value)
    page.locator("#" + field).evaluate("(el) => { el.focus(); el.setSelectionRange(2, 3); }")
    auto = s["autocomplete"]
    eye.click()
    s = state(page, field)
    shown(s, case, field)
    if pair:
        p = state(page, pair)
        assert p["type"] == "text" and not p["eye"], f"{pair}: shown with {field}, no eye of its own: {p}"
    assert s["value"] == value and s["autocomplete"] == auto, f"{field}: the value and the autocomplete kept: {s}"
    assert s["keyboard"] == ["off", "none", "false"], f"{field}: shown as text, the keyboard asked for no correction: {s}"
    assert s["focused"] and s["caret"] == [2, 3], f"{field}: the focus and the caret where they were: {s}"
    eye.click()
    s = state(page, field)
    hidden(s, case, field)
    if pair:
        assert state(page, pair)["type"] == "password", f"{pair}: hidden with {field}"
    assert s["value"] == value and s["focused"] and s["caret"] == [2, 3], f"{field}: back, all kept: {s}"
    # the keyboard: the eye after its field, Space and Enter turn it
    eye.focus()
    page.keyboard.press("Space")
    shown(state(page, field), case, field + " by Space")
    page.keyboard.press("Enter")
    hidden(state(page, field), case, field + " by Enter")


def test_the_sign_in_password_eye(new_context, case, watch, guard):
    """The sign-in's password has its eye, which shows and hides the
    password, keeps what is typed and the caret, and is keyboard
    operable; the API key's field has none; the password is hidden again
    at the submit, a refused one staying in the card, and at the card's
    next opening."""
    page = own_page(new_context, guard, watch, ready="card")
    check_eye(page, case, "login-password", OPERATOR_PASSWORD)
    named_buttons(page, "the sign-in with the eye")
    assert page.evaluate("document.querySelectorAll('#login-form input[type=password]').length") == 1, "one password field in the form"
    assert page.locator("#login-token").evaluate("(el) => !el.closest('.pw-box')"), "an API key's field has no eye"
    eye = eye_of(page, "login-password")
    # hidden again at the submit: a wrong password refused, the card stays
    # inline, not sign_in: the eye is clicked between the fill and the submit, the card's own
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill("wrong-pass")
    eye.click()
    shown(state(page, "login-password"), case, "before the submit")
    page.locator("#login-form button[type=submit]").click()
    assert wait_until(page, "!document.getElementById('login-error').classList.contains('hidden')", 10), "refused"
    hidden(state(page, "login-password"), case, "after the submit")
    # hidden again at the next opening
    eye.click()
    shown(state(page, "login-password"), case, "before the next opening")
    reopen(page)
    hidden(state(page, "login-password"), case, "at the next opening")
    # the sign-in still goes through, the password as typed
    # inline, not sign_in: the eye is clicked between the fill and the submit, the card's own
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    eye.click()
    page.locator("#login-form button[type=submit]").click()
    wait_rooms(page)
    assert page.evaluate("state.me && state.me.user && state.me.user.name") == "operator", "signed in"


def test_the_first_owners_password_eyes(new_context, case, watch, guard):
    """The first owner's password has one eye, which shows and hides the
    password and its repetition together, the repetition drawing none (AP
    MobileApp, Block 20); both hidden again at the next opening."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    assert eye_of(page, "setup-again").count() == 0, "no eye on the repetition"
    page.locator("#setup-again").fill("own-pass")
    check_eye(page, case, "setup-password", "own-pass", pair="setup-again")
    eye_of(page, "setup-password").click()
    assert state(page, "setup-password")["type"] == "text" and state(page, "setup-again")["type"] == "text", "both shown"
    named_buttons(page, "the first owner's form with its eye")
    reopen(page, "owner")
    owner_card(page)
    hidden(state(page, "setup-password"), case, "at the next opening")
    assert state(page, "setup-again")["type"] == "password", "the repetition too"


# The repetition of a new password: whether it is drawn, required, and what it holds.
REPEAT = """(id) => { const f = document.getElementById(id); const r = f.getBoundingClientRect();
  return {drawn: r.width > 0 && r.height > 0 && getComputedStyle(f).visibility !== 'hidden', required: f.required, value: f.value}; }"""


def test_the_repetition_hides_while_the_eye_shows(new_context, case, watch, guard):
    """A new password's repetition is hidden and not required while the
    eye shows the password, and holds its value, copied in the event that
    changes it, so that the pair is submitted as it is, a submit a frame
    after the last key too (AP AppPages, Block 10); the eye closed again,
    it is back empty and required, and a submit is refused until it
    matches. Submitted with the repetition untyped or differing before the
    eye, nothing is sent."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    posts = []
    stub_creation(page, posts)
    submit = page.locator("#setup-form button[type=submit]")
    page.locator("#setup-user").fill("owner")
    page.locator("#setup-password").fill("own-secret-1")
    assert page.evaluate(REPEAT, "setup-again") == {"drawn": True, "required": True, "value": ""}, "drawn, required, empty"
    submit.click()
    frames(page)
    assert posts == [], "the repetition untyped, before the eye: nothing sent"
    page.locator("#setup-again").fill("typed-before")
    submit.click()
    frames(page)
    assert posts == [], "the repetition differing, before the eye: nothing sent"
    eye_of(page, "setup-password").click()
    frames(page)
    assert page.evaluate(REPEAT, "setup-again") == {"drawn": False, "required": False, "value": "own-secret-1"}, \
        "shown: hidden, not required, holding the password"
    page.locator("#setup-password").fill("own-secret-2")
    frames(page)
    assert page.evaluate(REPEAT, "setup-again")["value"] == "own-secret-2", "it follows the password while hidden"
    # the eye closed: back, empty and required; the submit refused until it matches
    eye_of(page, "setup-password").click()
    frames(page)
    assert page.evaluate(REPEAT, "setup-again") == {"drawn": True, "required": True, "value": ""}, "back, required, empty"
    submit.click()
    frames(page)
    assert posts == [], "nothing sent while the repetition is empty"
    page.locator("#setup-again").fill("own-secret-3")
    submit.click()
    frames(page)
    assert posts == [], "nothing sent while it differs"
    page.locator("#setup-again").fill("own-secret-2")
    # shown again, a key and the submit in one task: the pair as it is, sent
    eye_of(page, "setup-password").click()
    assert not page.evaluate(REPEAT, "setup-again")["drawn"], "hidden again"
    page.evaluate("""() => { const f = document.getElementById('setup-password'); f.focus();
      f.value = 'own-secret-4'; f.dispatchEvent(new Event('input', { bubbles: true }));
      document.querySelector('#setup-form button[type=submit]').click(); }""")
    assert wait_until(page, "!document.getElementById('setup-password').form.closest('dialog').open", 10), "the card closes"
    assert len(posts) == 1, f"the pair submitted with the password shown: {posts}"


def test_a_submit_keeps_the_repetition_the_eye_showed(new_context, case, watch, guard):
    """The submit hides the password again, in the capture before the
    form's handler; the repetition comes back then holding the password,
    not emptied, so that a refusal of the server leaves a pair that can be
    sent again (AP AppPages, Block 10)."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    page.evaluate("""() => { registerPassword = async () => ({ record: "r", ksf: "m=19456,t=2,p=1" }); }""")
    safe_route(page, "**/api/v1/users", lambda route: route.fulfill(
        status=500, content_type="application/json", body='{"error":"not now"}'))
    page.locator("#setup-user").fill("owner")
    page.locator("#setup-password").fill("own-secret-1")
    eye_of(page, "setup-password").click()
    page.locator("#setup-form button[type=submit]").click()
    assert wait_until(page, "document.getElementById('setup-msg').textContent.trim() !== ''", 10), "the refusal said"
    frames(page)
    assert state(page, "setup-password")["type"] == "password", "hidden at the submit"
    assert page.evaluate(REPEAT, "setup-again") == {"drawn": True, "required": True, "value": "own-secret-1"}, "back, holding the password"


def test_the_focus_leaves_the_repetition_as_it_hides(new_context, case, watch, guard):
    """The eye keeps the focus where it is; the repetition holding it as
    the eye shows the password hides, so that the focus goes to the first
    field and not nowhere (AP AppPages, Block 10)."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    page.locator("#setup-password").fill("own-secret-1")
    page.locator("#setup-again").fill("own-sec")
    eye_of(page, "setup-password").click()
    frames(page)
    assert not page.evaluate(REPEAT, "setup-again")["drawn"], "hidden"
    assert page.evaluate("document.activeElement && document.activeElement.id") == "setup-password", "the focus in the first field"


def test_my_profile_saves_the_password_shown_with_a_fresh_key(new_context, case, watch, guard):
    """My profile (its fields controlled): the eye shows the password, the
    repetition never typed, a key and Enter at once, the change request
    stubbed: the password registered is the one with the key, the closure
    of the submit having read the repetition equal (AP AppPages, Block
    10)."""
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    page.evaluate(STUB_REGISTER)
    puts = []
    safe_route(page, "**/api/v1/users/operator", lambda route: (puts.append(1), route.fulfill(
        status=200, content_type="application/json", body="{}"))[1] if route.request.method == "PUT" else route.continue_())
    page.locator("#me-current").fill(OPERATOR_PASSWORD)
    page.locator("#me-new").fill("not-set-me-new")
    eye_of(page, "me-new").click()
    page.locator("#me-new").press("x")
    page.keyboard.press("Enter")
    assert wait_until(page, "window.__registered.length > 0", 10), "the change is sent"
    assert page.evaluate("window.__registered") == ["not-set-me-newx"], "with the key, the repetition equal to it"
    assert len(puts) == 1, f"one request: {puts}"


def test_the_repetition_follows_the_eye_in_my_profile(new_context, case, watch, guard):
    """My profile's pair does as the first owner's: submitted with the
    repetition untyped or differing before the eye, the rule or the
    mismatch refuses; the eye shows the password and the repetition hides,
    equal; closed again, the repetition is empty (AP AppPages, Block 10). A
    suggestion shows the pair as the eye does: the repetition hides, equal
    (AP Dropdowns v1.7, Block 21, D62-A)."""
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    save = page.locator("#me-password-form button[type=submit]")
    page.locator("#me-new").fill("not-set-me-new")
    save.click()
    frames(page)
    assert page.evaluate(REPEAT, "me-again")["value"] == "", "untyped: not copied before the eye"
    page.locator("#me-again").fill("not-set-me-other")
    save.click()
    frames(page)
    assert page.evaluate(REPEAT, "me-again")["drawn"], "differing: still drawn, refused"
    eye_of(page, "me-new").click()
    frames(page)
    assert page.evaluate(REPEAT, "me-again") == {"drawn": False, "required": False, "value": "not-set-me-new"}, "shown: hidden, equal"
    page.locator("#me-new").fill("not-set-me-new2")
    frames(page)
    assert page.evaluate(REPEAT, "me-again")["value"] == "not-set-me-new2", "follows the password"
    eye_of(page, "me-new").click()
    frames(page)
    assert page.evaluate(REPEAT, "me-again") == {"drawn": True, "required": False, "value": ""}, "back, empty"
    page.locator(".pw-box:has(> #me-new) > .pw-dice").click()
    assert wait_until(page, "document.getElementById('me-new').type === 'text' && document.getElementById('me-new').value !== ''", 10), "suggested"
    frames(page)
    assert page.evaluate(REPEAT, "me-again") == {"drawn": False, "required": False, "value": page.locator("#me-new").input_value()}, \
        "a suggestion shows the pair as the eye does: the repetition hidden, equal"


# The repetition's look: whether it is marked invalid, its line's text
# where it has one, and whether its box, the field's frame (AP Dropdowns
# v1.4, D51-A), is outlined in the page's red.
AGAIN = """(id) => {
  const f = document.getElementById(id);
  const line = document.getElementById(id + '-problem');
  const bad = getComputedStyle(document.body).getPropertyValue('--bad').trim();
  const probe = document.createElement('span');
  probe.style.color = bad;
  document.body.appendChild(probe);
  const red = getComputedStyle(probe).color;
  probe.remove();
  const frame = getComputedStyle(f.closest('.pw-box'));
  return {invalid: f.getAttribute('aria-invalid'), line: line ? line.textContent : null, described: f.getAttribute('aria-describedby'),
          outlined: frame.borderTopColor === red && frame.outlineColor === red, lineRed: line ? getComputedStyle(line).color === red : null,
          below: line ? Math.round(line.parentElement.getBoundingClientRect().bottom) : null};
}"""


def check_repetition(page, first, again, what):
    """The repetition of a new password outlined in red while it is not
    empty and differs from the first, \"The two passwords differ.\" under
    it, both gone as the two match (D98-A), the line's place kept, so that
    nothing under it moves."""
    mismatch = page.evaluate("t('setup.mismatch')")
    page.locator("#" + first).fill("own-pass-01")
    s = page.evaluate(AGAIN, again)
    assert s["invalid"] is None and s["line"] == "" and not s["outlined"], f"{what}: nothing while the repetition is empty: {s}"
    place = s["below"]
    page.locator("#" + again).fill("own-pass-0")
    s = page.evaluate(AGAIN, again)
    assert s["invalid"] == "true" and s["line"] == mismatch and s["described"] == again + "-problem", f"{what}: marked while it differs: {s}"
    assert s["outlined"] and s["lineRed"], f"{what}: in red: {s}"
    assert s["below"] == place, f"{what}: the line in its place, nothing under it moved: {s['below']} vs {place}"
    page.locator("#" + again).press("1")
    s = page.evaluate(AGAIN, again)
    assert s["invalid"] is None and s["line"] == "" and not s["outlined"] and s["below"] == place, f"{what}: gone as they match, its place kept: {s}"
    page.locator("#" + first).fill("own-pass-02")
    s = page.evaluate(AGAIN, again)
    assert s["invalid"] == "true" and s["line"] == mismatch, f"{what}: a change of the first marks it again: {s}"
    page.locator("#" + again).fill("")
    assert page.evaluate(AGAIN, again)["line"] == "", f"{what}: emptied, nothing"


def test_the_repetition_that_differs(new_context, case, watch, guard):
    """On the first owner's form and My profile's change of password, the
    new password's two users, the repetition is outlined in red while it
    differs from the password, with its line under it, both gone as the two
    match, and none again at the card's next opening."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    check_repetition(page, "setup-password", "setup-again", "the first owner's form")
    page.locator("#setup-password").fill("own-pass-01")
    page.locator("#setup-again").fill("own-pass-0")
    assert page.evaluate(AGAIN, "setup-again")["line"] != ""
    reopen(page, "owner")
    owner_card(page)
    assert page.evaluate(AGAIN, "setup-again")["line"] == "", "none at the next opening"

    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    check_repetition(page, "me-new", "me-again", "My profile")


def test_my_profiles_password_eyes(new_context, case, watch, guard):
    """My profile's change of password, the current one with its eye and
    the new one twice with one eye for both; the values typed kept; a password shown is
    hidden again when the fold is closed and opened, the field drawn, also
    where the two come before the page takes the first, as one toggle
    event, as a loaded page meets them; hidden in the very task that
    opens the fold, before a paint or a read can come between (the CI's).
    Before an eye is pressed, the fold's own toggle event is taken
    (open_fold, close_fold), which starts its password fields anew and
    would hide a password shown before it."""
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    check_eye(page, case, "me-current", "not-set-me-current")
    assert eye_of(page, "me-again").count() == 0, "no eye on the repetition"
    page.locator("#me-again").fill("not-set-me-again")
    check_eye(page, case, "me-new", "not-set-me-new", pair="me-again")
    named_buttons(page, "My profile's password with its eyes")
    eye_of(page, "me-new").click()
    shown(state(page, "me-new"), case, "before the fold closes")
    close_fold(page, "#me-password")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    s = state(page, "me-new")
    hidden(s, case, "the fold closed and opened again")
    assert s["value"] == "not-set-me-new", f"what is typed kept: {s}"
    # closed, then opened: the password hidden in the very task that opens the fold, before it can be painted, not at
    # the toggle event's later task, which a loaded page runs after other work, a paint or the test's read among it
    # (the CI's)
    eye_of(page, "me-new").click()
    shown(state(page, "me-new"), case, "before the fold closes again")
    page.evaluate("() => { document.getElementById('me-password-title').click(); }")
    assert wait_until(page, "!document.getElementById('me-password').open", 3)
    frames(page)
    typed = page.evaluate("""async () => { document.getElementById('me-password-title').click(); await Promise.resolve();
      return [document.getElementById('me-password').open, document.getElementById('me-new').type]; }""")
    assert typed == [True, "password"], f"hidden in the task that opens the fold: {typed}"
    frames(page)
    page.locator("#me-new").wait_for(state="visible")
    hidden(state(page, "me-new"), case, "opened again, drawn")
    # closed and opened before the page takes the first toggle, as a loaded page does: one event, open to open, which
    # hides it all the same
    eye_of(page, "me-new").click()
    shown(state(page, "me-new"), case, "before the fold's double press")
    events = page.evaluate("""() => new Promise((done) => { const d = document.getElementById('me-password'); const log = [];
      d.addEventListener('toggle', (e) => { log.push(e.oldState + '>' + e.newState); setTimeout(() => done(log), 0); }, { once: true });
      const t = document.getElementById('me-password-title'); t.click(); t.click(); })""")
    assert events == ["open>open"], f"one event: {events}"
    frames(page)
    hidden(state(page, "me-new"), case, "closed and opened at once")


# A password field's frame and what sits in it: the box's border and ring,
# the input's own none, each button of the box with its position and its
# rectangle, whether a click at its middle lands on it, and whether a click
# 14 px inside the input's right edge, where a password manager's icon is
# drawn, lands on the input.
FRAME = """(id) => {
  const f = document.getElementById(id), box = f.closest('.pw-box');
  const rect = (el) => { const r = el.getBoundingClientRect(); return {left: r.left, right: r.right, top: r.top, bottom: r.bottom}; };
  const bs = getComputedStyle(box), is = getComputedStyle(f), input = rect(f);
  const hit = (el) => { const r = rect(el); return el.contains(document.elementFromPoint((r.left + r.right) / 2, (r.top + r.bottom) / 2)); };
  return {box: rect(box), input, border: [bs.borderTopWidth, bs.borderTopStyle], inputBorder: is.borderTopWidth, inputOutline: is.outlineStyle,
          ring: [bs.outlineStyle, bs.outlineWidth], position: bs.position,
          buttons: [...box.querySelectorAll(':scope > button')].map((b) => ({cls: b.className, position: getComputedStyle(b).position, rect: rect(b), hit: hit(b)})),
          edge: document.elementFromPoint(input.right - 14, (input.top + input.bottom) / 2) === f};
}"""


def check_frame(page, field, buttons):
    """The password field's box is its frame (AP Dropdowns v1.4, D51-A):
    it has the border and, while the input has the focus, the ring, and
    the input none; the buttons, buttons in their classes' order, are in
    the box's flow after the input, none laid over it, each clear of the
    one before and inside the box, so that what a password manager draws at
    the input's right edge is not under them."""
    page.locator("#" + field).scroll_into_view_if_needed()
    page.locator("#" + field).focus()
    s = page.evaluate(FRAME, field)
    assert s["border"] == ["1px", "solid"] and s["ring"] == ["solid", "2px"], f"{field}: the box draws the frame, its ring with the focus: {s}"
    assert s["inputBorder"] == "0px" and s["inputOutline"] == "none", f"{field}: the input has no border and no ring of its own: {s}"
    assert [b["cls"] for b in s["buttons"]] == buttons, f"{field}: the buttons in the box, in their order: {s['buttons']}"
    box, at = s["box"], s["input"]["right"]
    assert s["input"]["right"] - s["input"]["left"] >= 100, f"{field}: the input keeps room for its words: {s}"
    for b in s["buttons"]:
        r = b["rect"]
        assert b["position"] not in ("absolute", "fixed"), f"{field}: {b['cls']} in the flow, not laid over the input: {b}"
        assert r["left"] >= at - 0.5, f"{field}: {b['cls']} beside the one before it, at the input's right: {s}"
        assert r["top"] >= box["top"] - 0.5 and r["bottom"] <= box["bottom"] + 0.5 and r["right"] <= box["right"] + 0.5, f"{field}: {b['cls']} inside the box: {s}"
        assert b["hit"], f"{field}: a click at the middle of {b['cls']} lands on it: {s}"
        at = r["right"]
    assert s["edge"], f"{field}: a click inside the input's right edge, where a password manager's icon is drawn, lands on the input: {s}"


def test_the_eye_and_the_dice_sit_beside_the_input(new_context, case, watch, guard):
    """A password field's box is its frame and the eye and the dice are its
    flow's, beside the input and none over it, so that a password manager's
    icon at the input's right edge is clear of them (AP Dropdowns v1.4,
    Block 16, D51-A): the sign-in's password, My profile's current one with
    its eye and its new one with the dice before the eye. What an extension
    draws cannot be run here, so the test reads where its icon would be: the
    input's right edge, which no button of ours covers."""
    page = own_page(new_context, guard, watch, ready="card")
    check_frame(page, "login-password", ["pw-eye"])
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    check_frame(page, "me-current", ["pw-eye"])
    check_frame(page, "me-new", ["pw-dice", "pw-eye"])
    assert scroll_width(page) <= case.width, "no horizontal scroll with the frames"


def toggle(page, panel):
    """Opens or closes a fold from its summary by the keyboard (at 390 px a
    click may land after the header has compacted under it, and miss),
    then lets the fold's part take its toggle, so that the next one meets
    it drawn."""
    summary = panel.locator(":scope > summary")
    summary.focus()
    summary.press("Enter")
    frames(page)
    frames(page)


def reset_open(page, panel, name):
    """Reset password… chosen in the ⋯ of the user's panel: its box floats, the password drawn."""
    choose_dots(panel, ".reset-password", own=True)
    page.locator(f"#user-{name}-password").wait_for(state="visible")
    frames(page)


def reset_close(page, name):
    """Escape closes the box, what is typed in it kept, the password no longer in view."""
    page.keyboard.press("Escape")
    page.locator(f"#user-{name}-password").wait_for(state="hidden")
    frames(page)


@pytest.mark.fresh_session
def test_the_users_password_eye_and_its_switch(page, case):
    """System settings → Users: the new user's password has its eye, and so
    does a user's Reset password… box's, a password shown hidden again when
    the box is closed and opened, the field drawn; the switch of the eye, on by default with its line, turned off
    writes auth.password_reveal false and the page's fields lose their eye
    at once, a password shown before hidden, on again brings the eye back,
    the password still hidden (the setting's write stubbed, so that no
    other test meets it)."""
    bodies = []

    def settings(route):
        if route.request.method != "PUT":
            return route.continue_()
        bodies.append(json.loads(route.request.post_data or "{}"))
        route.fulfill(status=200, content_type="application/json", body="{}")
    safe_route(page, "**/api/v1/settings", settings)
    try:
        show_view(page, "system")
        switch = page.locator("#password-reveal")
        switch.wait_for(state="attached")
        assert wait_until(page, "!document.getElementById('password-reveal').disabled", 5), "enabled once its setting is read"
        assert switch.is_checked(), "on by default"
        assert page.locator("#password-reveal-hint").is_visible()
        # a user's Reset password…: the password shown is hidden again as the box closes
        panel = page.locator("details.user-panel[data-name='operator']")
        reset_open(page, panel, "operator")
        check_eye(page, case, "user-operator-password", "new-pass", pair="user-operator-password-again")
        eye_of(page, "user-operator-password").click()
        shown(state(page, "user-operator-password"), case, "before the box closes")
        reset_close(page, "operator")
        # opened again, the field is drawn, its password hidden (a type turned inside the closed box drew nothing)
        reset_open(page, panel, "operator")
        s = state(page, "user-operator-password")
        hidden(s, case, "the box closed and opened again")
        assert s["value"] == "new-pass", f"what is typed kept: {s}"
        page.locator("#user-operator-password").fill("")
        page.locator("#user-operator-password-again").fill("")
        reset_close(page, "operator")
        toggle(page, panel)
        open_add_user(page)
        check_eye(page, case, "user-new-password", "new-pass", pair="user-new-password-again")
        eye_of(page, "user-new-password").click()
        shown(state(page, "user-new-password"), case, "before the switch turns off")
        page.locator("label.switch", has=switch).locator(".slider").click()
        assert wait_until(page, "!document.querySelector('.pw-box:has(> #user-new-password) > .pw-eye')", 5), "off: the field loses its eye at once"
        assert bodies == [{"auth.password_reveal": False}], f"the setting written: {bodies}"
        assert page.locator("#user-new-password").evaluate("(el) => el.type") == "password", "the password shown before is hidden"
        page.locator("label.switch", has=switch).locator(".slider").click()
        eye_of(page, "user-new-password").wait_for(state="visible")
        assert bodies[-1] == {"auth.password_reveal": True}, f"on again: {bodies}"
        hidden(state(page, "user-new-password"), case, "the eye back, the password still hidden")
        # switched off and on while the box holding a password shown is closed: opened again, drawn and hidden
        reset_open(page, panel, "operator")
        page.locator("#user-operator-password").fill("new-pass")
        eye_of(page, "user-operator-password").click()
        reset_close(page, "operator")
        page.locator("label.switch", has=switch).locator(".slider").click()
        assert wait_until(page, "!document.querySelector('.pw-box:has(> #user-new-password) > .pw-eye')", 5)
        page.locator("label.switch", has=switch).locator(".slider").click()
        eye_of(page, "user-new-password").wait_for(state="visible")
        reset_open(page, panel, "operator")
        hidden(state(page, "user-operator-password"), case, "switched off and on while closed, opened again")
        reset_close(page, "operator")
    finally:
        page.unroute("**/api/v1/settings")
        page.evaluate("MassimoParts.chrome.reveal(true)")
        show_view(page, "tiles")


def test_the_eye_switched_off(new_context, case, watch, guard):
    """With auth.password_reveal off, as /healthz says it before anyone
    signs in, the sign-in card's password has no eye from its first
    drawing: none while /healthz has not answered, none once it has said
    off; nor the first owner's two fields; and the browser's own eye
    stays hidden on every field (style.css, for Edge's ::-ms-reveal)."""
    page = own_page(new_context, guard, watch)
    held, hold = [], [True]

    def answer(route):
        r = route.fetch()
        route.fulfill(response=r, json=dict(r.json(), password_reveal=False))

    safe_route(page, "**/healthz", lambda route: held.append(route) if hold[0] else answer(route))
    page.goto(URL)
    page.locator("#login-dialog[open]").wait_for()
    assert wait_until(page, "!!document.getElementById('login-password')", 5)
    assert held, "/healthz held"
    frames(page)
    assert page.locator(".pw-eye").count() == 0, "no eye before /healthz has said"
    hold[0] = False
    while held:
        answer(held.pop())
    assert wait_until(page, "MassimoParts && document.getElementById('login-password')", 5)
    page.wait_for_timeout(500)  # /healthz has answered long since
    assert page.locator(".pw-eye").count() == 0, "no eye once it said off"
    s = state(page, "login-password")
    assert s["type"] == "password" and not s["eye"], f"a password's field: {s}"
    assert page.locator("#login-password").evaluate("(el) => el.closest('.pw-box') && !el.closest('.pw-box').classList.contains('has-eye')"), \
        "the field's box without an eye's room"
    css = page.evaluate("fetch('ui/style.css').then((r) => r.text())")
    assert "input::-ms-reveal, input::-ms-clear { display: none; }" in css, "the browser's own eye hidden on every field"
    owner = own_page(new_context, guard, watch, OPEN_SERVER)
    say_reveal(owner, False)
    owner.reload()
    owner_card(owner)
    owner.wait_for_timeout(500)
    assert owner.locator(".pw-eye").count() == 0, "nor on the first owner's form"


def test_the_eye_in_the_app(new_context, case, watch, guard):
    """In the app the sign-in's password has its eye as in a browser,
    hidden again at the next opening."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}}, bridge_token=None, fresh_preferences=True)
    page.locator("#login-dialog[open]").wait_for()
    check_eye(page, case, "login-password", OPERATOR_PASSWORD)
    eye_of(page, "login-password").click()
    reopen(page)
    hidden(state(page, "login-password"), case, "at the next opening in the app")
