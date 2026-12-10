# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The rule of a new password in the page (AP PasswordRules, Block 2;
ui/src/shared/password.tsx): 8 to 64 code points, as internal/password
holds it in Go, none of the commonest (AP CommonPasswords: the server's
list, fetched at the first key in a new password's field and asked
through the page's own SHA-1, ui/src/shared/sha1.ts), its cases
(testdata/cases.json) answered alike through
MassimoParts.passwordProblem. A form says first what it refuses without
the list (D14-B), an empty current password and a user name of spaces alone
among it; else a submit waits for the list; without it,
or before /healthz has said whether the server refuses such, the user is
asked: try again, use it anyway or cancel (D13-C); closed, or left for
another page, a form asks nothing until it is submitted again; with the server's switch off the
list is not asked and nothing is. The page's five forms that set a password,
the first owner's, My profile's Set a password and Change password, and
in System settings → Users the adding of a user and a user's panel,
say under the new password while it is typed what it lacks, in a line
that is the field's description, a status region written only when what
it says changes, with a sign beside the words, its place kept so that
the form's other rows stay where they are; the hint, with its own sign,
while the field is empty. A submit the rule refuses, also by Enter in
the field, sends nothing: the line says that it was refused, the field
is marked invalid and has the focus, and the form's own message line
says nothing of it; the next key brings the line back to what the
password is, and once it can be set nothing on the page says otherwise.
The rule's refusal comes before the mismatch. 8 characters are taken.
An empty field where it means unchanged or keys only is not checked; the
upgrade of a version-1 user at its sign-in registers the password it
signed in with, of any length (the sign-in's own wrong passwords, of
five characters, are test_login.py's)."""
import json
import os

import pytest

from conftest import TOKEN, api_call
from helpers import OPERATOR_PASSWORD, frames, safe_route, scroll_width, show_view, sign_out, wait_held, wait_until
from test_first_owner import OPEN, mismatch_said_once, owner_card, sent, start_page, stub_creation
from test_login import sign_in
from test_password_eye import fresh_page
from test_unsaved import DIALOG as LEAVING
from test_users import keys_only_page, remove_user

CASES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "internal", "password", "testdata", "cases.json")

SHORT = "mxtqvzl"  # seven letters, refused
FINE = "mxtqvzlp"  # eight, the fewest taken
LONG = "a" * 65
COMMON = "PassWord1"  # not on the list as typed, only once lower-cased

LIST = "**/ui/common-passwords.bin"

# The field's description as it stands: the line it names, its role, its
# text, the sign beside the words (the symbol of its icon), the line's
# height, whether the field is marked invalid; and the top of the row
# after the field's, which the line must not move.
LINE = """(id) => {
  const f = document.getElementById(id);
  const d = f.getAttribute('aria-describedby');
  const l = d ? document.getElementById(d) : null;
  const row = f.closest('.field');
  const next = row && row.nextElementSibling;
  if (!l) return {id: d, line: false};
  const use = l.querySelector('use');
  return {id: d, line: true, role: l.getAttribute('role'), text: l.textContent, sign: use ? use.getAttribute('href') : null,
          invalid: f.getAttribute('aria-invalid'),
          height: Math.round(l.getBoundingClientRect().height), next: next ? Math.round(next.getBoundingClientRect().top) : null};
}"""

# From now on, a count of what is written into the line, or into its
# parent's list of children (window.__lineWrites), and the line's element
# itself, which must stay the same one (window.__lineEl).
WATCH_LINE = """(id) => {
  window.__lineWrites = 0;
  const l = document.getElementById(document.getElementById(id).getAttribute('aria-describedby'));
  window.__lineEl = l;
  if (window.__lineWatch) window.__lineWatch.disconnect();
  window.__lineWatch = new MutationObserver((records) => { window.__lineWrites += records.length; });
  window.__lineWatch.observe(l, {childList: true, characterData: true, subtree: true});
  window.__lineWatch.observe(l.parentElement, {childList: true});
}"""
SAME_LINE = "(id) => document.getElementById(document.getElementById(id).getAttribute('aria-describedby')) === window.__lineEl"

# Whether any of the words is shown on the page (innerText leaves out the
# line's hidden texts, which hold its place).
SHOWN = "(ws) => ws.filter((w) => document.body.innerText.includes(w))"


def words(page, key):
    return page.evaluate("(k) => t(k)", key)


def line(page, field):
    return page.evaluate(LINE, field)


def check_line(page, field):
    """The field's line while it is typed in: the hint with its sign while
    empty, too short with its sign, fine with its own, too long; the row
    after the field's where it was at each; a ninth and a tenth character
    write nothing into the line, which stays the same element; the field
    left empty."""
    f = page.locator("#" + field)
    f.fill("")
    frames(page)
    s = line(page, field)
    assert s["line"] and s["id"] == field + "-rule", f"{field}: described by its rule's line: {s}"
    assert s["role"] == "status", f"{field}: the line is a status region: {s}"
    assert s["text"] == words(page, "password.hint") and s["sign"] == "#icon-info", f"{field}: empty, the hint with its sign: {s}"
    seen = [s]
    page.evaluate(WATCH_LINE, field)
    for value, key, sign in ((SHORT, "password.tooShort", "#mark-warn"), (FINE, "password.fine", "#icon-check"),
                             (LONG, "password.tooLong", "#mark-warn")):
        f.fill(value)
        frames(page)
        s = line(page, field)
        assert s["text"] == words(page, key) and s["sign"] == sign, f"{field}: {len(value)} characters, {key} with its sign: {s}"
        seen.append(s)
    assert page.evaluate(SAME_LINE, field), f"{field}: the line is the same element through its changes"
    assert len({(x["height"], x["next"]) for x in seen}) == 1, f"{field}: the line keeps its place, the next row unmoved: {seen}"
    f.fill(FINE)
    frames(page)
    page.evaluate(WATCH_LINE, field)
    f.press_sequentially("ab")
    frames(page)
    assert f.input_value() == FINE + "ab", f"{field}: typed on"
    assert page.evaluate("window.__lineWrites") == 0, f"{field}: a ninth and a tenth character write nothing into the line"
    assert page.evaluate(SAME_LINE, field), f"{field}: and leave it the same element"
    assert line(page, field)["text"] == words(page, "password.fine"), f"{field}: still fine"
    page.evaluate("() => { window.__lineWatch.disconnect(); }")
    f.fill("")
    frames(page)


def check_refusal(page, field, msg=None):
    """Seven characters typed (and Again, where the form has one, left as
    it is): Enter in the field, where the focus is already, is refused,
    seen and heard: the line says that it was refused, with its sign, the
    field is marked invalid and keeps the focus, and the form's message
    line, msg, says nothing of it. An eighth character brings the line to
    a password that can be set, and nothing on the page says it is too
    short."""
    f = page.locator("#" + field)
    f.fill(SHORT)
    f.focus()
    f.press("Enter")
    frames(page)
    s = line(page, field)
    assert s["text"] == words(page, "password.refusedShort") and s["sign"] == "#mark-warn", f"{field}: the refusal said under the field: {s}"
    assert s["invalid"] == "true", f"{field}: marked invalid: {s}"
    assert page.evaluate("document.activeElement.id") == field, f"{field}: the focus in the field"
    if msg:
        assert page.evaluate("(sel) => document.querySelector(sel).textContent", msg) == "", f"{field}: the form's line says nothing of it"
    f.press_sequentially("x")
    frames(page)
    s = line(page, field)
    assert s["text"] == words(page, "password.fine") and s["invalid"] is None, f"{field}: an eighth character, it can be set: {s}"
    too = page.evaluate(SHOWN, [words(page, k) for k in ("password.tooShort", "password.refusedShort")])
    assert not too, f"{field}: nothing on the page says it is too short: {too}"


def check_common(page, field, msg=None):
    """PassWord1 typed: the line says that it is a common password, with a
    warning's sign, once the list has come; Enter in the field is refused,
    the line saying so, the field marked invalid and in focus, the form's
    message line, msg, saying nothing; the field left empty."""
    f = page.locator("#" + field)
    f.fill(COMMON)
    assert wait_until(page, f"document.getElementById('{field}-rule').textContent === t('password.common')", 5), \
        f"{field}: a common password: {line(page, field)}"
    assert line(page, field)["sign"] == "#mark-warn", f"{field}: with the warning's sign"
    f.focus()
    f.press("Enter")
    frames(page)
    s = line(page, field)
    assert s["text"] == words(page, "password.refusedCommon") and s["invalid"] == "true", f"{field}: refused as common: {s}"
    assert page.evaluate("document.activeElement.id") == field, f"{field}: the focus in the field"
    if msg:
        assert page.evaluate("(sel) => document.querySelector(sel).textContent", msg) == "", f"{field}: the form's line says nothing of it"
    f.fill("")
    frames(page)


def check_reset(page, field, reset):
    """Refused, then the form's Reset: the field emptied is no longer
    marked, and its line is the hint again."""
    f = page.locator("#" + field)
    f.fill(SHORT)
    f.focus()
    f.press("Enter")
    frames(page)
    assert line(page, field)["invalid"] == "true", f"{field}: refused"
    page.locator(reset).click()
    frames(page)
    s = line(page, field)
    assert f.input_value() == "" and s["invalid"] is None and s["text"] == words(page, "password.hint"), \
        f"{field}: emptied by Reset, not marked, the hint: {s}"


# registerPassword of login.js replaced by one that notes the password it
# is given and answers a record the server is not asked for; the real one
# kept, to be put back.
STUB_REGISTER = """() => {
  window.__registered = [];
  if (!window.__realRegister) window.__realRegister = registerPassword;
  registerPassword = async (name, password) => { window.__registered.push(password); return { record: "r", ksf: "m=19456,t=2,p=1" }; };
}"""
REAL_REGISTER = "() => { if (window.__realRegister) { registerPassword = window.__realRegister; delete window.__realRegister; } }"


def writes(page):
    """The requests other than GET the page sends from now on to the users'
    routes and the sign-in's, as (method, URL), and the function that stops
    counting them; the page's own pushes of its preferences are no
    password's."""
    out = []

    def note(r):
        if r.method != "GET" and ("/api/v1/users" in r.url or "/api/v1/login" in r.url):
            out.append((r.method, r.url))
    page.on("request", note)
    return out, lambda: page.remove_listener("request", note)


def test_the_page_answers_each_case_as_go(page, case):
    """Every case of internal/password/testdata/cases.json, given to the
    page's rule through its handle with its context words, once the list
    of common passwords is loaded, gets Go's answer, and every text of
    its hashes the same SHA-1 from the page's own; a case answered otherwise fails by its why. Where the two
    could count apart, the file holds no case: a lone surrogate counts
    one in JavaScript and cannot be in a Go string (JSON turns it into
    U+FFFD, also one), and bytes that are not UTF-8 count one each in Go
    and cannot be in a JavaScript string; neither reaches the other side,
    since the page sends no password but an OPAQUE record (TextEncoder
    turning a lone surrogate into U+FFFD) and Go checks only the command
    line's and the API's plain passwords. Fails on the page before: there
    was no rule, and no handle."""
    with open(CASES, encoding="utf-8") as f:
        file = json.load(f)
    cases, hashes = file["cases"], file["hashes"]
    assert len(cases) >= 10 and len(hashes) >= 5, f"the cases read: {len(cases)}, the hashes: {len(hashes)}"
    sums = page.evaluate("""(hashes) => hashes.map((h) => {
      const sha1 = window.MassimoParts.sha1Hex;
      return typeof sha1 === 'function' ? sha1(h.text) : 'no handle';
    })""", hashes)
    differ = [f"{h['why']}: {s}, Go's {h['sha1']}" for h, s in zip(hashes, sums) if s != h["sha1"]]
    assert not differ, "the page's SHA-1 differs from Go's:\n" + "\n".join(differ)
    assert page.evaluate("typeof window.MassimoParts.commonPasswords") == "function", "no handle of the list"
    page.evaluate("async () => { await window.MassimoParts.commonPasswords(); }")
    answers = page.evaluate("""(cases) => cases.map((c) => {
      const p = window.MassimoParts.passwordProblem;
      return typeof p === 'function' ? (p(c.password, c.context) || 'ok') : 'no handle';
    })""", cases)
    wrong = [f"{c['why']}: {a!r}, Go's {c['answer']!r}" for c, a in zip(cases, answers) if a != c["answer"]]
    assert not wrong, "the page answers otherwise than Go:\n" + "\n".join(wrong)


def test_the_first_owners_form(new_context, case, watch, guard):
    """The first owner's form: its line under Password; a refusal by
    Enter; the rule's refusal before the mismatch, the two fields
    differing and too short; a fill that fires no input event (a password
    manager's) brought into the line at the submit and by its change
    event; eight characters create the owner."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    check_line(page, "setup-password")
    made = []
    stub_creation(page, made)
    page.locator("#setup-user").fill("owner")
    page.locator("#setup-again").fill("other-pass")
    check_common(page, "setup-password", "#setup-msg")
    check_refusal(page, "setup-password", "#setup-msg")
    submit = page.locator("#setup-form button[type=submit]")
    page.locator("#setup-password").fill(SHORT)
    submit.click()
    frames(page)
    assert line(page, "setup-password")["text"] == words(page, "password.refusedShort"), "differing and too short: too short first"
    assert page.locator("#setup-msg").inner_text() == "", "and not the mismatch"
    assert page.evaluate("document.activeElement.id") == "setup-password", "the focus in Password"
    page.locator("#setup-password").fill(FINE)
    submit.click()
    mismatch_said_once(page, "setup-again", "#setup-msg", "then the mismatch")
    # a fill without an input event: the line is brought up to date at the submit, and by a change event
    page.locator("#setup-password").fill("")
    page.locator("#setup-user").focus()
    frames(page)
    page.evaluate("(v) => { document.getElementById('setup-password').value = v; document.getElementById('setup-form').requestSubmit(); }", SHORT)
    frames(page)
    assert line(page, "setup-password")["text"] == words(page, "password.refusedShort"), "a silent fill: the submit reads it"
    page.evaluate("(v) => { const f = document.getElementById('setup-password'); f.value = v; f.dispatchEvent(new Event('change', {bubbles: true})); }", FINE)
    frames(page)
    assert line(page, "setup-password")["text"] == words(page, "password.fine"), "a change event: the line follows"
    assert not made and not sent(page, "POST", "/register"), "nothing sent"
    # refused, then a fill without an event that passes: the submit goes through, the mark and Refused gone with it
    page.locator("#setup-password").fill(SHORT)
    submit.click()
    frames(page)
    assert line(page, "setup-password")["invalid"] == "true", "refused again"
    # the sign-in after the creation held, so that the card stays while the line is read
    page.evaluate("(token) => { signIn = () => new Promise((res) => { window.__letSignIn = () => res({ token }); }); }", TOKEN)
    after = page.evaluate("""async (v) => {
      for (const id of ['setup-password', 'setup-again']) document.getElementById(id).value = v;
      document.getElementById('setup-form').requestSubmit();
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
      const f = document.getElementById('setup-password');
      return {invalid: f.getAttribute('aria-invalid'), text: document.getElementById('setup-password-rule').textContent};
    }""", FINE)
    assert after["invalid"] is None and after["text"] == words(page, "password.fine"), f"a silent fill that passes: not marked, fine: {after}"
    assert wait_until(page, "typeof window.__letSignIn === 'function'", 5), "the creation reached its sign-in"
    page.evaluate("() => { window.__letSignIn(); }")
    assert wait_until(page, "!document.getElementById('login-dialog').open", 10), "eight characters create the owner"
    assert len(made) == 1, f"created once: {made}"


def submit_profile(page, new, again):
    """My profile's form sent with new and again; a current password asked
    and still empty is filled too, with one nothing here sends."""
    current = page.locator("#me-current")
    if current.is_visible() and not current.input_value():
        current.fill(OPERATOR_PASSWORD)
    page.locator("#me-new").fill(new)
    page.locator("#me-again").fill(again)
    page.locator("#me-password-form button[type=submit]").click()


def check_profile(page, name):
    """My profile's form open: its line under the new password; a refusal
    by Enter; the two differing and too short refused by the rule first;
    eight are registered and sent (the PUT stubbed, so that the user's
    password stays)."""
    if not page.locator("#me-password").evaluate("(d) => d.open"):
        page.locator("#me-password-title").click()
    page.locator("#me-new").wait_for(state="visible")
    check_line(page, "me-new")
    put = []

    def user(route):
        if route.request.method != "PUT":
            return route.continue_()
        put.append(json.loads(route.request.post_data or "{}"))
        route.fulfill(status=200, content_type="application/json", body="{}")
    safe_route(page, f"**/api/v1/users/{name}", user)
    page.evaluate(STUB_REGISTER)
    out, stop = writes(page)
    try:
        check_reset(page, "me-new", "#me-password-form .form-reset")
        if page.locator("#me-current").is_visible():
            page.locator("#me-current").fill(OPERATOR_PASSWORD)  # Reset empties the current one too
        page.locator("#me-again").fill(SHORT + "x")
        check_common(page, "me-new", "#me-password-msg")
        check_refusal(page, "me-new", "#me-password-msg")
        submit_profile(page, SHORT, SHORT + "x")
        frames(page)
        assert line(page, "me-new")["text"] == words(page, "password.refusedShort"), "differing and too short: too short first"
        assert page.locator("#me-password-msg").inner_text() == "", "and not the mismatch"
        assert page.evaluate("document.activeElement.id") == "me-new", "the focus in the new password"
        assert not out and page.evaluate("window.__registered") == [], f"nothing registered, nothing sent: {out}"
        submit_profile(page, FINE, FINE + "x")
        mismatch_said_once(page, "me-again", "#me-password-msg", "then the mismatch")
        # the repetition left empty has no line under it that says so: the form's line says it, once
        submit_profile(page, FINE, "")
        assert wait_until(page, "document.getElementById('me-password-msg').textContent === t('setup.mismatch')", 3), "an empty repetition"
        assert page.evaluate("document.getElementById('me-again-problem').textContent") == "", "said once, on the form's line"
        submit_profile(page, FINE, FINE)
        assert wait_until(page, "document.getElementById('me-password-msg').classList.contains('ok')", 10), "eight characters are saved"
        assert page.evaluate("window.__registered") == [FINE] and len(put) == 1 and put[0].get("record") == "r", f"registered and sent: {put}"
    finally:
        stop()
        page.evaluate(REAL_REGISTER)
        page.unroute(f"**/api/v1/users/{name}")


def test_my_profiles_set_a_password(new_context, case, watch, guard):
    """My profile of a user with keys only (test_users.keys_only_page):
    Set a password."""
    name = f"rulekeys-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        assert page.evaluate("state.me.user && !state.me.user.has_password"), "the user has keys only"
        show_view(page, "profile")
        check_profile(page, name)
    finally:
        remove_user(name)


def test_my_profiles_change_password(new_context, case, watch, guard):
    """My profile of the operator, with a password: Change password, the
    current one typed."""
    page = fresh_page(new_context, guard, watch)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    if not page.locator("#me-password").evaluate("(d) => d.open"):
        page.locator("#me-password-title").click()
    page.locator("#me-current").fill(OPERATOR_PASSWORD)
    check_profile(page, "operator")


@pytest.mark.fresh_session
def test_adding_a_user(page, case):
    """Add a user: its password's line; a refusal by Enter, then by Create
    with the focus elsewhere, which puts it in the field; eight characters
    create the user, its creation the only one sent, so that the refusals
    before it sent nothing; an empty password is a user with keys only,
    not checked. The page holds a session of the owner's, its password
    just entered (fresh_session), so that nothing is asked (AP KeyLife
    v1.3, Block 10)."""
    names = [f"rule-{case.width}-{case.lang}", f"rule-keys-{case.width}-{case.lang}"]
    for n in names:
        remove_user(n)
    show_view(page, "system")
    out, stop = writes(page)
    try:
        page.locator("#user-add").click()
        page.locator("#user-new-password").wait_for(state="visible")
        check_line(page, "user-new-password")
        page.locator("#user-new input[name=name]").fill(names[0])
        check_common(page, "user-new-password")
        check_refusal(page, "user-new-password")
        page.locator("#user-new-password").fill(SHORT)
        page.locator("#user-new input[name=name]").focus()
        page.locator("#user-new button[type=submit]").click()
        frames(page)
        assert page.evaluate("document.activeElement.id") == "user-new-password", "the focus in the password"
        assert line(page, "user-new-password")["text"] == words(page, "password.refusedShort"), "the line says it was refused"
        page.locator("#user-new-password").fill(FINE)
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith("/api/v1/users")):
            page.locator("#user-new button[type=submit]").click()
        assert wait_until(page, "!document.querySelector('#user-new form')", 10), "eight characters create the user"
        assert [m for m, u in out if u.endswith("/api/v1/users")] == ["POST"] and len([u for _, u in out if u.endswith("/register")]) == 1, \
            f"one creation, one registration: the refusals sent nothing: {out}"
        user = api_call("GET", f"api/v1/users/{names[0]}")
        assert user["has_password"] and user["auth_version"] == 2, f"with its password: {user}"
        page.locator("#user-add").click()
        page.locator("#user-new input[name=name]").fill(names[1])
        page.locator("#user-new button[type=submit]").click()
        assert wait_until(page, "!document.querySelector('#user-new form')", 10), "an empty password: a user with keys only"
        assert not api_call("GET", f"api/v1/users/{names[1]}")["has_password"], "without a password"
    finally:
        stop()
        for n in names:
            remove_user(n)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_users_panel(page, case):
    """A user's panel: its new password's line; a refusal by Enter, then by
    Save with the focus elsewhere, which puts it in the field; eight
    characters saved, the only PUT sent, so that the refusals before it
    sent nothing; an empty field leaves the password unchanged and is not
    checked. The page holds a session of the owner's, its password just
    entered (fresh_session), so that nothing is asked (AP KeyLife v1.3,
    Block 10)."""
    name = f"rule-panel-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    field = f"user-{name}-password"
    out, stop = writes(page)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("summary").click()
        page.locator("#" + field).wait_for(state="visible")
        check_line(page, field)
        save = panel.locator("form button[type=submit]")
        check_reset(page, field, ".user-panel[data-name='%s'] form .form-reset" % name)
        check_common(page, field)
        check_refusal(page, field)
        page.locator("#" + field).fill(SHORT)
        panel.locator("input[name=display_name]").focus()
        save.click()
        frames(page)
        assert page.evaluate("document.activeElement.id") == field, "the focus in the password"
        page.locator("#" + field).fill(FINE)
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith(f"/users/{name}/tokens")):
            save.click()
        puts = [u for m, u in out if m == "PUT"]
        registered = [u for m, u in out if u.endswith("/register")]
        assert len(puts) == 1 and len(registered) == 1, f"one registration, one PUT: the refusals sent nothing: {out}"
        assert api_call("GET", f"api/v1/users/{name}")["auth_version"] == 2, "eight characters saved, registered by OPAQUE"
        page.locator("#" + field).fill("")
        panel.locator("input[name=display_name]").fill("Ruled")
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith(f"/users/{name}/tokens")):
            save.click()
        user = api_call("GET", f"api/v1/users/{name}")
        assert user["display_name"] == "Ruled" and user["has_password"], f"an empty field: unchanged, not checked: {user}"
    finally:
        stop()
        remove_user(name)
    show_view(page, "tiles")


def new_user(page, name):
    """Add a user open, its name typed."""
    show_view(page, "system")
    page.locator("#user-add").click()
    page.locator("#user-new input[name=name]").fill(name)


def stub_adding(page):
    """The adding of a user stubbed: the registration in the page, and
    POST /api/v1/users, noted in the list returned and answered 201."""
    posts = []

    def users(route):
        if route.request.method != "POST":
            return route.continue_()
        posts.append(json.loads(route.request.post_data or "{}"))
        route.fulfill(status=201, content_type="application/json", body="{}")
    safe_route(page, "**/api/v1/users", users)
    page.evaluate(STUB_REGISTER)
    return posts


@pytest.mark.fresh_session
def test_a_submit_waits_for_the_list(page, case):
    """The list of common passwords held back: it is asked for at the
    first key in the new password's field; Create then sends nothing until
    the list has come, and is then refused, the line saying so and the
    focus in the field. Fails on the page before: no list, and Create
    sends PassWord1 at once."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-held-{case.width}-{case.lang}")
    posts = stub_adding(page)
    assert not held, "nothing fetched before a key in the field"
    page.locator("#user-new-password").fill(COMMON)
    assert wait_held(page, held), "the list asked for at the first key"
    page.locator("#user-new button[type=submit]").click()
    frames(page)
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent while the list is on its way: {posts}"
    held[0].continue_()
    assert wait_until(page, "document.getElementById('user-new-password-rule').textContent === t('password.refusedCommon')", 5), \
        f"then refused: {line(page, 'user-new-password')}"
    assert page.evaluate("document.activeElement.id") == "user-new-password", "the focus in the field"
    frames(page)
    assert not posts and page.evaluate("window.__registered") == [], f"and nothing sent: {posts}"
    assert len(held) == 1, f"the list fetched once: {len(held)}"
    # a password the list does not hold: sent
    page.locator("#user-new-password").fill(FINE)
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "a password not on the list adds the user"
    assert page.evaluate("window.__registered") == [FINE] and len(posts) == 1, f"sent once: {posts}"
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_submit_held_by_the_list_goes_through(page, case):
    """A submit that waited for the list and finds the password not on it
    is sent once, without a second press."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-late-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill(FINE)
    assert wait_held(page, held), "the list asked for"
    page.locator("#user-new button[type=submit]").click()
    page.locator("#user-new button[type=submit]").click()
    frames(page)
    assert not posts, f"held: {posts}"
    held[0].continue_()
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "added once the list has come"
    assert page.evaluate("window.__registered") == [FINE] and len(posts) == 1, f"sent once for two presses: {posts}"
    page.unroute(LIST)
    show_view(page, "tiles")


ASK = ".pw-ask"
# Whether the focus is on the element the selector given finds.
FOCUSED = "(sel) => document.activeElement === document.querySelector(sel)"


def asked(page, form, seconds=5):
    """Waits for the question in form, that the password could not be
    checked, and checks it: its words, its three answers in their order,
    the focus on Try again, the default, which the words describe, and
    nothing overflowing the page."""
    q = page.locator(f"{form} {ASK}")
    assert wait_until(page, f'!!document.querySelector("{form} .pw-ask-retry:not(.busy)")', seconds), f"{form}: the question"
    frames(page)
    assert q.locator(".pw-ask-text").inner_text() == words(page, "password.unchecked"), f"{form}: what it says"
    buttons = q.locator("button").all_inner_texts()
    assert [b.strip() for b in buttons] == [words(page, k) for k in ("password.tryAgain", "password.useAnyway", "action.cancel")], \
        f"{form}: its three answers: {buttons}"
    assert page.evaluate(FOCUSED, f"{form} .pw-ask-retry"), f"{form}: the focus on Try again"
    described = q.locator(".pw-ask-retry").evaluate("(b) => document.getElementById(b.getAttribute('aria-describedby'))?.textContent")
    assert described == words(page, "password.unchecked"), f"{form}: Try again described by the words: {described!r}"
    assert scroll_width(page) <= page.viewport_size["width"], f"{form}: no horizontal scroll with the question"
    return q


def not_asked(page, form):
    """The question gone from form, once the page has drawn."""
    assert wait_until(page, f'!document.querySelector("{form} {ASK}")', 5), f"{form}: no question left"


def failing_list(page):
    """The list's fetch failing from now on; its tries, in the list
    returned."""
    tries = []

    def fail(route):
        tries.append(route.request.url)
        route.abort("aborted")  # the code Chromium writes no console error for
    safe_route(page, LIST, fail)
    return tries


def sent_once(page, posts, password):
    """The user added: the password registered and posted once."""
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "the user added"
    assert page.evaluate("window.__registered") == [password] and len(posts) == 1, f"sent once: {posts}"


@pytest.mark.fresh_session
def test_a_list_that_cannot_be_had(page, case):
    """The list's fetch fails: the page still says too short and a name, and
    refuses a short password without a question. A password that passes
    the rest is not sent but asked about (AP CommonPasswords, D13-C):
    Cancel leaves the form as typed, nothing sent; Enter in the field asks
    again; Try again, by the keyboard, fetches anew and, failing, asks
    again; Use it anyway sends it. Fails on the page before: sent at once,
    with a warning in the console alone."""
    tries = failing_list(page)
    new_user(page, f"rule-nolist-{case.width}-{case.lang}")
    posts = stub_adding(page)
    f = page.locator("#user-new-password")
    for value, key in ((SHORT, "password.tooShort"), ("my-massimo-1", "password.context"), (COMMON, "password.fine")):
        f.fill(value)
        frames(page)
        assert line(page, "user-new-password")["text"] == words(page, key), f"{value} without the list: {line(page, 'user-new-password')}"
    assert wait_held(page, tries, n=2), f"a fetch that failed is tried again: {len(tries)}"
    submit = page.locator("#user-new button[type=submit]")
    f.fill(SHORT)
    submit.click()
    frames(page)
    assert line(page, "user-new-password")["text"] == words(page, "password.refusedShort") and page.locator(ASK).count() == 0, \
        "a short password is refused, nothing asked"
    f.fill(COMMON)
    submit.click()
    q = asked(page, "#user-new")
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent: {posts}"
    q.locator(".pw-ask-cancel").click()
    not_asked(page, "#user-new")
    assert f.input_value() == COMMON, "Cancel leaves the form as typed"
    assert page.evaluate(FOCUSED, "#user-new button[type=submit]"), "the focus on Create again"
    assert not posts, f"Cancel sends nothing: {posts}"
    f.focus()
    f.press("Enter")
    asked(page, "#user-new")
    before = len(tries)
    page.keyboard.press("Enter")  # Try again, which has the focus
    assert wait_held(page, tries, n=before + 1), "Try again fetches the list anew"
    asked(page, "#user-new")
    assert not posts, f"failed again: nothing sent: {posts}"
    page.keyboard.press("Tab")
    assert page.evaluate(FOCUSED, "#user-new .pw-ask-use"), "Tab goes on to Use it anyway"
    page.keyboard.press("Enter")
    sent_once(page, posts, COMMON)
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_try_again_that_gets_the_list(page, case):
    """Asked, then Try again with the list to be had: the password is
    checked against it, PassWord1 refused in its line and nothing sent; and
    a password it does not hold is sent."""
    failing_list(page)
    new_user(page, f"rule-again-{case.width}-{case.lang}")
    posts = stub_adding(page)
    f = page.locator("#user-new-password")
    f.fill(COMMON)
    page.locator("#user-new button[type=submit]").click()
    q = asked(page, "#user-new")
    page.unroute(LIST)
    q.locator(".pw-ask-retry").click()
    assert wait_until(page, "document.getElementById('user-new-password-rule').textContent === t('password.refusedCommon')", 5), \
        f"checked, then refused: {line(page, 'user-new-password')}"
    not_asked(page, "#user-new")
    assert page.evaluate("document.activeElement.id") == "user-new-password", "the focus in the field"
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent: {posts}"
    f.fill(FINE)
    page.locator("#user-new button[type=submit]").click()
    sent_once(page, posts, FINE)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_list_held_past_the_wait(page, case):
    """The list's fetch unanswered: after the page's wait of 5 s the
    question comes, nothing sent. A change of the password takes it back,
    since it asked about another; Cancel leaves the form as typed; Try
    again sends a new request, whose list refuses PassWord1. Fails on the
    page before: the form was sent after the 5 s."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-slow-{case.width}-{case.lang}")
    posts = stub_adding(page)
    f = page.locator("#user-new-password")
    submit = page.locator("#user-new button[type=submit]")
    f.fill(COMMON)
    assert wait_held(page, held), "the list asked for"
    submit.click()
    asked(page, "#user-new", seconds=10)
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent: {posts}"
    f.fill(COMMON + "x")
    not_asked(page, "#user-new")
    f.fill(COMMON)
    submit.click()
    q = asked(page, "#user-new", seconds=10)
    q.locator(".pw-ask-cancel").click()
    not_asked(page, "#user-new")
    assert f.input_value() == COMMON and not posts, f"Cancel: as typed, nothing sent: {posts}"
    submit.click()
    q = asked(page, "#user-new", seconds=10)
    before = len(held)
    q.locator(".pw-ask-retry").click()
    assert wait_held(page, held, n=before + 1), f"Try again sends a new request: {len(held)}"
    held[-1].continue_()
    assert wait_until(page, "document.getElementById('user-new-password-rule').textContent === t('password.refusedCommon')", 5), \
        f"the list had: refused: {line(page, 'user-new-password')}"
    not_asked(page, "#user-new")
    assert not posts, f"nothing sent: {posts}"
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_use_it_anyway_while_the_list_is_held(page, case):
    """The list's fetch unanswered past the wait, then Use it anyway: sent
    once."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-anyway-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill(COMMON)
    page.locator("#user-new button[type=submit]").click()
    q = asked(page, "#user-new", seconds=10)
    q.locator(".pw-ask-use").click()
    sent_once(page, posts, COMMON)
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_password_changed_and_submitted_while_it_waits(page, case):
    """The list held back, Create, then another password typed and Create
    again while the first still waits: the second is held in its place and,
    once the list has come, sent, once. Fails on the page before: the
    second submit did nothing and the first was dropped, so that nothing
    was sent and nothing asked."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-changed-{case.width}-{case.lang}")
    posts = stub_adding(page)
    f = page.locator("#user-new-password")
    submit = page.locator("#user-new button[type=submit]")
    f.fill(FINE)
    assert wait_held(page, held), "the list asked for"
    submit.click()
    frames(page)
    f.fill(FINE + "x")
    submit.click()
    frames(page)
    assert not posts, f"held: {posts}"
    held[0].continue_()
    sent_once(page, posts, FINE + "x")
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_the_list_that_comes_while_asked(page, case):
    """The list answered only after the question has come: the page checks
    the password as a Try again that got it would, the question gone,
    PassWord1 refused in its line and nothing sent; a password the list
    does not hold is sent. Fails on the page before: the question stayed,
    saying that the password could not be checked, beside a line that had
    checked it."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-comes-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill(COMMON)
    assert wait_held(page, held), "the list asked for"
    page.locator("#user-new button[type=submit]").click()
    asked(page, "#user-new", seconds=10)
    held[0].continue_()
    not_asked(page, "#user-new")
    assert wait_until(page, "document.getElementById('user-new-password-rule').textContent === t('password.refusedCommon')", 5), \
        f"checked, then refused: {line(page, 'user-new-password')}"
    assert page.evaluate("document.activeElement.id") == "user-new-password", "the focus in the field"
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent: {posts}"
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_the_list_that_comes_while_asked_sends(page, case):
    """As above with a password the list does not hold: sent once, without
    an answer to the question."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-sends-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill(FINE)
    assert wait_held(page, held), "the list asked for"
    page.locator("#user-new button[type=submit]").click()
    asked(page, "#user-new", seconds=10)
    held[0].continue_()
    sent_once(page, posts, FINE)
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_escape_answers_cancel(page, case):
    """In the dialog of the server's first password, Escape on the question
    is Cancel and leaves the dialog open, also while a Try again runs:
    its button keeps the focus while busy, and a press of it meanwhile
    sends no other request. Fails on the page before: the busy button was
    disabled, the focus went to the page, and Escape closed the dialog."""
    held = []
    safe_route(page, LIST, held.append)
    out, stop = writes(page)
    form = "dialog.password-ask"
    page.evaluate("() => { MassimoParts.askPassword({ user: 'rule-escape', way: 'first' }); }")
    page.locator("#password-ask-new").fill(FINE)
    page.locator("#password-ask-again").fill(FINE)
    submit = page.locator(f"{form} button[type=submit]")
    submit.click()
    asked(page, form, seconds=10)
    page.keyboard.press("Escape")
    not_asked(page, form)
    assert page.locator(form).is_visible(), "the dialog stays open"
    assert page.evaluate(FOCUSED, f"{form} button[type=submit]"), "the focus on the submit button"
    submit.click()
    asked(page, form, seconds=10)
    before = len(held)
    page.keyboard.press("Enter")  # Try again, which has the focus
    assert wait_held(page, held, n=before + 1), "Try again sends a request"
    frames(page)
    assert page.locator(f"{form} .pw-ask-retry").get_attribute("aria-busy") == "true", "busy while it runs"
    assert page.evaluate(FOCUSED, f"{form} .pw-ask-retry"), "the focus stays on it"
    page.keyboard.press("Enter")
    frames(page)
    assert len(held) == before + 1, f"a press while busy sends nothing: {len(held)}"
    page.keyboard.press("Escape")
    not_asked(page, form)
    frames(page)
    assert page.locator(form).is_visible(), "the dialog stays open"
    page.locator(f"{form} .actions .form-cancel").click()
    stop()
    assert not out, f"nothing sent: {out}"
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_the_other_forms_ask_too(page, case):
    """With the list's fetch failing, a user's panel, My profile's form and
    the dialog of the server's first password ask as Add a user does,
    sending nothing; the first owner's form is
    test_before_healthz_has_answered's."""
    name = f"rule-asks-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    failing_list(page)
    out, stop = writes(page)
    try:
        show_view(page, "system")
        panel = f".user-panel[data-name={name}]"
        page.locator(panel).wait_for()
        page.locator(f"{panel} summary").click()
        page.locator(f"#user-{name}-password").fill(FINE)
        page.locator(f"{panel} form button[type=submit]").click()
        asked(page, panel).locator(".pw-ask-cancel").click()
        not_asked(page, panel)
        page.locator(f"{panel} form .form-reset").click()
        show_view(page, "profile")
        if not page.locator("#me-password").evaluate("(d) => d.open"):
            page.locator("#me-password-title").click()
        submit_profile(page, FINE, FINE)
        asked(page, "#me-password-form").locator(".pw-ask-cancel").click()
        not_asked(page, "#me-password-form")
        page.locator("#me-password-form .form-reset").click()
        page.evaluate("(user) => { MassimoParts.askPassword({ user, way: 'first' }); }", name)
        page.locator("#password-ask-new").fill(FINE)
        page.locator("#password-ask-again").fill(FINE)
        page.locator("dialog.password-ask button[type=submit]").click()
        asked(page, "dialog.password-ask").locator(".pw-ask-cancel").click()
        not_asked(page, "dialog.password-ask")
        page.locator("dialog.password-ask .actions .form-cancel").click()
        assert not out, f"nothing sent: {out}"
    finally:
        stop()
        remove_user(name)
    page.unroute(LIST)
    show_view(page, "tiles")


def refused_without_asking(page, form, said, what):
    """form has said a refusal of its own, the expression said true, and
    asks nothing."""
    assert wait_until(page, said, 3), f"{what}: the form's refusal"
    frames(page)
    assert page.locator(f"{form} {ASK}").count() == 0, f"{what}: nothing asked"


def rule_says(field, key):
    """The expression that the line under field says the text of key."""
    return f"document.getElementById('{field}-rule').textContent === t('{key}')"


def msg_says(selector, key):
    """The expression that the element selector finds says the text of
    key."""
    return f"document.querySelector('{selector}').textContent === t('{key}')"


MINE = "my-massimo-1"  # long enough, and refused for the server's name
DIALOG = "dialog.password-ask"


def ask_first_password(page, user):
    """The dialog of the server's first password, for user."""
    page.evaluate("(user) => { MassimoParts.askPassword({ user, way: 'first' }); }", user)
    page.locator("#password-ask-new").wait_for(state="visible")


def submit_first_password(page, new, again):
    page.locator("#password-ask-new").fill(new)
    page.locator("#password-ask-again").fill(again)
    page.locator(f"{DIALOG} button[type=submit]").click()


def open_profile_password(page):
    show_view(page, "profile")
    if not page.locator("#me-password").evaluate("(d) => d.open"):
        page.locator("#me-password-title").click()
    page.locator("#me-new").wait_for(state="visible")


def open_panel(page, name):
    """System settings → Users, the panel of name open; its selector."""
    show_view(page, "system")
    panel = f".user-panel[data-name='{name}']"
    page.locator(panel).wait_for()
    if not page.locator(panel).evaluate("(d) => d.open"):
        page.locator(f"{panel} > summary").click()
    page.locator(f"#user-{name}-password").wait_for(state="visible")
    return panel


@pytest.mark.fresh_session
def test_a_refusal_of_the_forms_own_comes_before_the_question(page, case):
    """With the list's fetch failing, a form that would refuse what is
    typed whatever the list said says so and asks nothing (AP
    CommonPasswords, D14-B): Add a user a bad user name and the server's
    name in the password; a user's panel the latter; My profile and the
    dialog of the server's first password also two passwords that differ
    and a repetition left empty; the first owner's form is
    test_the_first_owners_form_refuses_before_it_asks's. A refusal said
    before is gone from the form's line once the form asks. Fails on the
    page before: the question came, and the refusal only after Use it
    anyway."""
    name = f"rule-first-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    failing_list(page)
    out, stop = writes(page)
    try:
        new_user(page, "No such name!")
        page.locator("#user-new-password").fill(FINE)
        create = page.locator("#user-new button[type=submit]")
        create.click()
        refused_without_asking(page, "#user-new", msg_says("#user-new-name-msg", "users.nameBad"), "Add a user, a bad name")
        page.locator("#user-new input[name=name]").fill(name + "-new")
        page.locator("#user-new-password").fill(MINE)
        create.click()
        refused_without_asking(page, "#user-new", rule_says("user-new-password", "password.refusedContext"), "Add a user, the server's name")
        page.locator("#user-new .form-cancel").click()

        panel = open_panel(page, name)
        page.locator(f"#user-{name}-password").fill(MINE)
        page.locator(f"{panel} form button[type=submit]").click()
        refused_without_asking(page, panel, rule_says(f"user-{name}-password", "password.refusedContext"), "a user's panel")
        page.locator(f"{panel} form .form-reset").click()

        open_profile_password(page)
        form = "#me-password-form"
        submit_profile(page, MINE, MINE)
        refused_without_asking(page, form, rule_says("me-new", "password.refusedContext"), "My profile, the server's name")
        submit_profile(page, FINE, FINE + "x")
        refused_without_asking(page, form, msg_says("#me-again-problem", "setup.mismatch"), "My profile, two that differ")
        submit_profile(page, FINE, "")
        refused_without_asking(page, form, msg_says("#me-password-msg", "setup.mismatch"), "My profile, no repetition")
        submit_profile(page, FINE, FINE)
        asked(page, form)
        assert page.locator("#me-password-msg").inner_text() == "", "the refusal before gone as the form asks"
        page.locator(f"{form} .pw-ask-cancel").click()
        page.locator(f"{form} .form-reset").click()

        ask_first_password(page, name)
        submit_first_password(page, MINE, MINE)
        refused_without_asking(page, DIALOG, rule_says("password-ask-new", "password.refusedContext"), "the dialog, the server's name")
        submit_first_password(page, FINE, FINE + "x")
        refused_without_asking(page, DIALOG, msg_says("#password-ask-again-problem", "setup.mismatch"), "the dialog, two that differ")
        submit_first_password(page, FINE, "")
        refused_without_asking(page, DIALOG, msg_says(f"{DIALOG} .password-ask-error", "setup.mismatch"), "the dialog, no repetition")
        submit_first_password(page, FINE, FINE)
        asked(page, DIALOG)
        assert page.locator(f"{DIALOG} .password-ask-error").inner_text() == "", "the refusal before gone as the dialog asks"
        page.locator(f"{DIALOG} .actions .form-cancel").click()
        assert not out, f"nothing sent: {out}"
    finally:
        stop()
        remove_user(name)
    page.unroute(LIST)
    show_view(page, "tiles")


def test_the_first_owners_form_refuses_before_it_asks(new_context, case, watch, guard):
    """The first owner's form with the list's fetch failing: a bad user
    name, a blank one, the server's name in the password and two passwords
    that differ are each said, nothing asked; then it asks. Fails on the
    page before: the question came first."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    failing_list(page)
    made = []
    stub_creation(page, made)

    def create(name, password, again):
        page.locator("#setup-user").fill(name)
        page.locator("#setup-password").fill(password)
        page.locator("#setup-again").fill(again)
        page.locator("#setup-form button[type=submit]").click()
    create("No such name!", FINE, FINE)
    refused_without_asking(page, "#setup-form", msg_says("#setup-name-msg", "users.nameBad"), "a bad name")
    create(" ", FINE, FINE)
    refused_without_asking(page, "#setup-form", msg_says("#setup-msg", "login.missing"), "a blank name")
    create("owner", MINE, MINE)
    refused_without_asking(page, "#setup-form", rule_says("setup-password", "password.refusedContext"), "the server's name")
    create("owner", FINE, FINE + "x")
    refused_without_asking(page, "#setup-form", msg_says("#setup-again-problem", "setup.mismatch"), "two that differ")
    create("owner", FINE, FINE)
    asked(page, "#setup-form")
    assert not made, f"nothing sent: {made}"


@pytest.mark.fresh_session
def test_a_form_made_wrong_while_it_asks(page, case):
    """Asked, then the repetition changed so that the two differ, which
    leaves the question standing: Use it anyway, Try again and Enter in the
    field each say the mismatch, take the question away and send
    nothing."""
    failing_list(page)
    out, stop = writes(page)
    ask_first_password(page, "rule-wrong")
    again = page.locator("#password-ask-again")
    differ = msg_says("#password-ask-again-problem", "setup.mismatch")
    for answer in (".pw-ask-use", ".pw-ask-retry", None):
        submit_first_password(page, FINE, FINE)
        asked(page, DIALOG)
        again.fill(FINE + "x")
        frames(page)
        assert page.locator(f"{DIALOG} {ASK}").count() == 1, "the question stands: it is about the new password"
        if answer:
            page.locator(f"{DIALOG} {answer}").click()
        else:
            again.press("Enter")
        not_asked(page, DIALOG)
        assert wait_until(page, differ, 3), f"{answer or 'Enter'}: the mismatch said"
        assert wait_until(page, "document.activeElement.id === 'password-ask-again'", 3), f"{answer or 'Enter'}: the focus in the repetition"
    page.locator(f"{DIALOG} .actions .form-cancel").click()
    stop()
    assert not out, f"nothing sent: {out}"
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_refusal_that_takes_no_field_keeps_the_focus_in_the_form(page, case):
    """My profile asked, then the repetition emptied, which the form's
    line says without a field taking the focus: Try again says it, takes
    the question away and gives the focus to Save, nothing sent. Fails on
    the page before: the focus went to the page with the button that had
    it."""
    failing_list(page)
    out, stop = writes(page)
    form = "#me-password-form"
    open_profile_password(page)
    submit_profile(page, FINE, FINE)
    asked(page, form)
    page.locator("#me-again").fill("")
    page.locator(f"{form} .pw-ask-retry").click()
    not_asked(page, form)
    assert wait_until(page, msg_says("#me-password-msg", "setup.mismatch"), 3), "the mismatch said"
    frames(page)
    assert page.evaluate(FOCUSED, f"{form} button[type=submit]"), \
        f"the focus on Save: {page.evaluate('document.activeElement.outerHTML.slice(0, 80)')}"
    page.locator(f"{form} .form-reset").click()
    stop()
    assert not out, f"nothing sent: {out}"
    page.unroute(LIST)
    show_view(page, "tiles")


def not_asked_until_submitted(page, form, submit, what):
    """form, opened again, shows no question; submitted, it asks."""
    frames(page)
    assert page.locator(f"{form} {ASK}").count() == 0, f"{what}: opened again, nothing asked"
    submit()
    asked(page, form)


@pytest.mark.fresh_session
def test_a_form_closed_while_it_asks(page, case):
    """A form closed while it asks (Add a user's Cancel, the dialog's, a
    user's panel and My profile's Change password folded): nothing is
    sent, and opened again it asks nothing until it is submitted."""
    name = f"rule-closed-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    failing_list(page)
    out, stop = writes(page)
    try:
        def add():
            page.locator("#user-new-password").fill(FINE)
            page.locator("#user-new button[type=submit]").click()
        new_user(page, name + "-new")
        add()
        asked(page, "#user-new")
        page.locator("#user-new .form-cancel").click()
        new_user(page, name + "-new")
        not_asked_until_submitted(page, "#user-new", add, "Add a user")
        page.locator("#user-new .form-cancel").click()

        def first():
            submit_first_password(page, FINE, FINE)
        ask_first_password(page, name)
        first()
        asked(page, DIALOG)
        page.locator(f"{DIALOG} .actions .form-cancel").click()
        ask_first_password(page, name)
        not_asked_until_submitted(page, DIALOG, first, "the dialog")
        page.locator(f"{DIALOG} .actions .form-cancel").click()

        panel = open_panel(page, name)
        save = page.locator(f"{panel} form button[type=submit]")
        page.locator(f"#user-{name}-password").fill(FINE)
        save.click()
        asked(page, panel)
        page.locator(f"{panel} > summary").click()
        frames(page)
        open_panel(page, name)
        not_asked_until_submitted(page, panel, save.click, "a user's panel")
        page.locator(f"{panel} .pw-ask-cancel").click()
        page.locator(f"{panel} form .form-reset").click()

        form = "#me-password-form"
        open_profile_password(page)
        submit_profile(page, FINE, FINE)
        asked(page, form)
        page.locator("#me-password-title").click()
        frames(page)
        open_profile_password(page)
        not_asked_until_submitted(page, form, page.locator(f"{form} button[type=submit]").click, "My profile")
        page.locator(f"{form} .pw-ask-cancel").click()
        page.locator(f"{form} .form-reset").click()
        assert not out, f"nothing sent: {out}"
    finally:
        stop()
        remove_user(name)
    page.unroute(LIST)
    show_view(page, "tiles")


def test_the_first_owners_form_closed_while_it_asks(new_context, case, watch, guard):
    """The first owner's form skipped while it asks, then opened again:
    nothing sent, and nothing asked until it is submitted."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    failing_list(page)
    made = []
    stub_creation(page, made)

    def create():
        page.locator("#setup-user").fill("owner")
        for field in ("#setup-password", "#setup-again"):
            page.locator(field).fill(FINE)
        page.locator("#setup-form button[type=submit]").click()
    create()
    asked(page, "#setup-form")
    page.locator("#setup-skip").click()
    assert wait_until(page, "!document.getElementById('login-dialog').open", 5), "the card closed"
    page.evaluate("() => { askLogin('owner'); }")
    owner_card(page)
    not_asked_until_submitted(page, "#setup-form", create, "the first owner's form")
    assert not made, f"nothing sent: {made}"


def test_signed_out_while_it_asks(new_context, case, watch, guard):
    """Signed out while My profile's form, then Add a user, asks: nothing
    is sent, and after signing in again the form opened asks nothing until
    it is submitted. A manager of the test's own, signed in by its
    password."""
    name = f"rule-out-{case.width}-{case.lang}"
    password = "fixed-pw-01"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "manager", "password": password})
    try:
        page = fresh_page(new_context, guard, watch)
        sign_in(page, name, password)
        failing_list(page)

        def profile():
            page.locator("#me-current").fill(password)
            submit_profile(page, FINE, FINE)

        def add():
            page.locator("#user-new-password").fill(FINE)
            page.locator("#user-new button[type=submit]").click()
        for form, opened, submit in (("#me-password-form", lambda: open_profile_password(page), profile),
                                     ("#user-new", lambda: new_user(page, name + "-new"), add)):
            opened()
            submit()
            asked(page, form)
            out, stop = writes(page)
            sign_out(page)
            page.locator(f"{LEAVING} .dialog-go").click()  # what is typed is unsaved: signed out all the same
            assert wait_until(page, "document.getElementById('login-dialog').open", 5), f"{form}: signed out"
            frames(page)
            assert page.locator(ASK).count() == 0, f"{form}: no question left"
            stop()
            assert not [u for _, u in out if "/api/v1/users" in u], f"{form}: nothing sent: {out}"
            sign_in(page, name, password)
            opened()
            not_asked_until_submitted(page, form, submit, f"{form}, signed in again")
            page.locator(f"{form} .pw-ask-cancel").click()
            show_view(page, "tiles")
    finally:
        remove_user(name)


@pytest.mark.fresh_session
def test_add_a_user_refuses_a_name_of_spaces(page, case):
    """Add a user with a user name of spaces alone, which the browser takes
    as filled and the server refuses: the name's line says the rule, the
    focus in the name, nothing asked and nothing sent, with a password and
    without; the line stays as the field is left. Fails on the page before:
    with a password it asked about it, without one it sent the user."""
    failing_list(page)
    new_user(page, "   ")
    posts = stub_adding(page)
    out, stop = writes(page)
    create = page.locator("#user-new button[type=submit]")
    said = msg_says("#user-new-name-msg", "users.nameBad")
    for password in (FINE, ""):
        page.locator("#user-new-password").fill(password)
        create.click()
        refused_without_asking(page, "#user-new", said, f"a name of spaces, password {password!r}")
        assert page.evaluate("document.activeElement.id") == "user-new-name", "the focus in the name"
    page.locator("#user-new-password").focus()
    frames(page)
    assert page.evaluate(said), "the line stays as the field is left"
    stop()
    assert not out and not posts, f"nothing sent: {out} {posts}"
    page.locator("#user-new .form-cancel").click()
    page.unroute(LIST)
    show_view(page, "tiles")


def test_an_empty_current_password_is_refused_in_the_page(new_context, case, watch, guard):
    """My profile's Change password and one's own user panel with the
    current password left empty: the form says that it is needed, the focus
    in it, nothing asked about the list and nothing sent; filled, it asks;
    emptied while it asks, Use it anyway says it again. A manager of the
    test's own, who does not manage its own user and so gives the current
    password in both. Fails on the page before: the question came, and the
    server alone refused."""
    name = f"rule-current-{case.width}-{case.lang}"
    password = "fixed-pw-01"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "manager", "password": password})
    try:
        page = fresh_page(new_context, guard, watch)
        sign_in(page, name, password)
        failing_list(page)
        out, stop = writes(page)

        def check(form, field, msg, submit):
            said = msg_says(msg, "users.currentPasswordNeeded")
            submit()
            refused_without_asking(page, form, said, f"{form}, no current password")
            assert page.evaluate("document.activeElement.id") == field, f"{form}: the focus in the current password"
            page.locator("#" + field).fill(password)
            submit()
            asked(page, form)
            assert not page.evaluate(said), f"{form}: the refusal before gone as the form asks"
            page.locator("#" + field).fill("")
            page.locator(f"{form} .pw-ask-use").click()
            not_asked(page, form)
            refused_without_asking(page, form, said, f"{form}, emptied while asked")
            assert page.evaluate("document.activeElement.id") == field, f"{form}: the focus in the current password again"
            page.locator(f"{form} .form-reset").click()

        open_profile_password(page)

        def profile():
            page.locator("#me-new").fill(FINE)
            page.locator("#me-again").fill(FINE)
            page.locator("#me-password-form button[type=submit]").click()
        check("#me-password-form", "me-current", "#me-password-msg", profile)
        panel = open_panel(page, name)

        def own():
            page.locator(f"#user-{name}-password").fill(FINE)
            page.locator(f"{panel} form button[type=submit]").click()
        check(panel, f"user-{name}-current_password", "#users-msg", own)
        stop()
        assert not [u for _, u in out if "/api/v1/" in u], f"nothing sent: {out}"
    finally:
        remove_user(name)


@pytest.mark.fresh_session
def test_a_form_left_for_another_page_while_it_asks(page, case):
    """Another page of the app opened while a form asks (Add a user, a
    user's panel, My profile's Change password), and back: the question is
    gone, nothing sent, the form as typed, and it asks again once it is
    submitted. Fails on the page before: the question stood."""
    name = f"rule-left-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    failing_list(page)
    out, stop = writes(page)
    try:
        def left(form, field, back, submit):
            submit()
            asked(page, form)
            show_view(page, "tiles")
            back()
            frames(page)
            assert page.locator(f"#{field}").input_value() == FINE, f"{form}: as typed"
            not_asked_until_submitted(page, form, submit, f"{form}, left and back")
            page.locator(f"{form} .pw-ask-cancel").click()

        def add():
            page.locator("#user-new button[type=submit]").click()
        new_user(page, name + "-new")
        page.locator("#user-new-password").fill(FINE)
        left("#user-new", "user-new-password", lambda: show_view(page, "system"), add)
        page.locator("#user-new .form-cancel").click()

        panel = open_panel(page, name)
        page.locator(f"#user-{name}-password").fill(FINE)
        left(panel, f"user-{name}-password", lambda: open_panel(page, name), page.locator(f"{panel} form button[type=submit]").click)
        page.locator(f"{panel} form .form-reset").click()

        form = "#me-password-form"
        open_profile_password(page)
        submit_profile(page, FINE, FINE)
        asked(page, form)
        page.locator(f"{form} .pw-ask-cancel").click()
        left(form, "me-new", lambda: open_profile_password(page), page.locator(f"{form} button[type=submit]").click)
        page.locator(f"{form} .form-reset").click()
        assert not out, f"nothing sent: {out}"
    finally:
        stop()
        remove_user(name)
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_form_left_while_it_waits_for_the_list(page, case):
    """The list held back, Create, then another page and back before it has
    come: the submit is dropped, so that the list, once there, sends nothing
    and nothing is asked; Create then sends. Fails on the page before: the
    user was added as the list came."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-away-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill(FINE)
    assert wait_held(page, held), "the list asked for"
    create = page.locator("#user-new button[type=submit]")
    create.click()
    frames(page)
    show_view(page, "tiles")
    show_view(page, "system")
    held[0].continue_()
    page.evaluate("() => MassimoParts.commonPasswords().then(() => {})")
    frames(page)
    assert not posts and page.evaluate("window.__registered") == [], f"nothing sent: {posts}"
    assert page.locator(ASK).count() == 0, "nothing asked"
    create.click()
    sent_once(page, posts, FINE)
    page.unroute(LIST)
    show_view(page, "tiles")


def test_before_healthz_has_answered(new_context, case, watch, guard):
    """The first owner's form while /healthz has not answered: the page
    does not know whether the server refuses common passwords, so Create
    waits and then asks; Try again, with /healthz and the list to be had,
    checks and refuses PassWord1. Fails on the page before: it created the
    owner at once, unchecked."""
    health = []
    let = []

    def holding(**kwargs):
        context = new_context(**kwargs)
        safe_route(context, "**/healthz", lambda route: route.continue_() if let else health.append(route))
        return context
    page = start_page(holding, guard, watch, OPEN)
    owner_card(page)
    made = []
    stub_creation(page, made)
    page.locator("#setup-user").fill("owner")
    for field in ("#setup-password", "#setup-again"):
        page.locator(field).fill(COMMON)
    assert wait_held(page, health), "/healthz asked and held"
    page.locator("#setup-form button[type=submit]").click()
    q = asked(page, "#setup-form", seconds=10)
    assert not made, f"nothing sent: {made}"
    let.append(True)
    q.locator(".pw-ask-retry").click()
    assert wait_until(page, "document.getElementById('setup-password-rule').textContent === t('password.refusedCommon')", 10), \
        f"checked, then refused: {line(page, 'setup-password')}"
    not_asked(page, "#setup-form")
    assert not made, f"nothing sent: {made}"


@pytest.mark.fresh_session
def test_a_browser_without_request_submit(page, case):
    """A browser without requestSubmit (an older Safari): a submit that
    waited for the list is sent all the same, once, by the event its
    handler hears (AP CommonPasswords, D12-B)."""
    held = []
    safe_route(page, LIST, held.append)
    new_user(page, f"rule-old-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.evaluate("() => { delete HTMLFormElement.prototype.requestSubmit; }")
    assert page.evaluate("!document.querySelector('#user-new form').requestSubmit"), "no requestSubmit"
    page.locator("#user-new-password").fill(FINE)
    assert wait_held(page, held), "the list asked for"
    page.locator("#user-new button[type=submit]").click()
    frames(page)
    assert not posts, f"held: {posts}"
    held[0].continue_()
    sent_once(page, posts, FINE)
    page.unroute(LIST)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_the_list_turned_off(page, case):
    """With the server's switch off, as /healthz says it, the page asks
    for no list, takes password1 and asks the user nothing."""
    fetched = []
    page.on("request", lambda r: fetched.append(r.url) if r.url.endswith("/ui/common-passwords.bin") else None)

    def health(route):
        answer = route.fetch()
        route.fulfill(response=answer, json=dict(answer.json(), common_passwords=False))
    safe_route(page, "**/healthz", health)
    page.evaluate("async () => { await checkVersion(); }")
    new_user(page, f"rule-off-{case.width}-{case.lang}")
    posts = stub_adding(page)
    page.locator("#user-new-password").fill("password1")
    frames(page)
    assert line(page, "user-new-password")["text"] == words(page, "password.fine"), f"taken: {line(page, 'user-new-password')}"
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "and sent"
    assert len(posts) == 1 and not fetched, f"no list asked for: {fetched}"
    assert page.locator(ASK).count() == 0, "and no question"
    page.unroute("**/healthz")
    show_view(page, "tiles")


def test_the_upgrade_at_the_sign_in_takes_a_short_password(page, case):
    """A version-1 user's upgrade (upgradePassword, login.js) registers the
    very password it is given, two characters too, and sends it: the page
    holds no rule there (D7-A). It is called as signIn calls it after a
    password sign-in that answers an upgrade, not through a sign-in: the
    server makes no version-1 user with a short password any more, and a
    sign-in by OPAQUE that is not finished holds the test's address for
    the other tests' sign-ins. So a rule placed in signIn, before it calls
    upgradePassword, would not be caught here; that the server takes the
    short password there is TestOpaqueUpgrade's. The PUT is stubbed, so
    that the user stays as it was. A forward guard."""
    name = f"rule-v1-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "fixed-pw-01"})
    put = []

    def user(route):
        if route.request.method != "PUT":
            return route.continue_()
        put.append(json.loads(route.request.post_data or "{}"))
        route.fulfill(status=200, content_type="application/json", body="{}")
    safe_route(page, f"**/api/v1/users/{name}", user)
    try:
        version = page.evaluate("""async ([name, token]) => {
          const session = { token, upgrade: "proof", user: { name, auth_version: 1 } };
          await upgradePassword(session, "ab");
          return session.user.auth_version;
        }""", [name, TOKEN])
        assert version == 2 and len(put) == 1 and put[0].get("record") and put[0].get("proof") == "proof", \
            f"the short password registered and sent: {version}, {put}"
    finally:
        page.unroute(f"**/api/v1/users/{name}")
        remove_user(name)
