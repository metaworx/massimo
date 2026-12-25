# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The guest's side of an invitation (AP Apartments v1.6, Block 15): the
link's fragment #invite=<code>&user=<name> is read away at once, fills the
sign-in's one-time code and sends nothing until the button is pressed; a
user signed in is asked first; after the right code the password step says
who invited the guest and to which apartments.

The step's "invitation" is answered by the test itself, over the server's
own answer, so that the test holds before and after the server answers
it."""
import json
import urllib.parse

import pytest

from conftest import URL, api_call, fresh_session, token_user
from helpers import (LEAVING_DIALOG, OPEN_SERVER, OWNER_PASSWORD, bridge_calls, choose_dots, code_user, expert, make_apartment, named_buttons, open_vwt,
                     own_page, remove_user, safe_route, scroll_width, settled, show_view, undo, vwt_room, wait_until)

CODE_FORM = "#login-code-form"
NAME = "#login-code-user"
CODE = "#login-one-time"
SUBMIT = CODE_FORM + " button[type=submit]"
ASK = "#invitation-ask .confirm-box"
INVITED = ".second-invited"
APARTMENTS = [{"key": "a1", "name": "Casa Rossa"}, {"key": "a2", "name": "Dachwohnung " + "Sehrlangerapartmentname" * 3}]
LONG_BY = "Olga Wilhelmina Annemarie Vandenbroucke-Oosterhuizen" + "x" * 30


def user_name(case, what):
    """A user's name of this test and case."""
    return f"inv-{what}-{case.width}-{case.lang}"


def fragment(code, user):
    """The link's fragment; code None for the link of a guest who signs in by
    password already."""
    named = "user=" + urllib.parse.quote(user, safe="")
    return "#" + named if code is None else "#invite=" + code + "&" + named


def open_link(page, address):
    """A link opened on a page that runs."""
    page.evaluate("(h) => { location.hash = h; }", address)


def watched(page):
    """Every request of the page from now on, its URL, body and headers as one
    text each."""
    seen = []
    page.on("request", lambda r: seen.append(f"{r.url} {r.post_data or ''} {json.dumps(r.headers)}"))
    return seen


def kept(page):
    """What the page keeps of an invitation outside its fields: the address,
    the storage and the held object."""
    return page.evaluate("JSON.stringify([location.href, {...localStorage}, {...sessionStorage}, invited])")


def values(page):
    return page.locator(NAME).input_value(), page.locator(CODE).input_value()


def on_the_code_way(page):
    page.locator("#login-dialog[open]").wait_for()
    page.locator(NAME).wait_for()
    assert page.locator("#login-ways [data-way='code']").get_attribute("aria-pressed") == "true", "the way by a one-time code"


def answering(page, invitation):
    """The first step of a sign-in by a one-time code answered by the server,
    with invitation put in its place (None: the key taken away)."""
    def answer(route):
        response = route.fetch()
        body = response.json()
        body.pop("invitation", None)
        if invitation is not None:
            body["invitation"] = invitation
        route.fulfill(response=response, json=body)
    safe_route(page, "**/api/v1/login/code", answer)


def opened_at(new_context, guard, watch, address, size=None, **kwargs):
    """A page of its own, without a token, loaded at the address, of the size
    given where one is."""
    page = own_page(new_context, guard, watch, **kwargs)
    if size:
        page.set_viewport_size(size)
    seen = watched(page)
    page.goto(URL + address)
    return page, seen


def test_a_link_fills_the_card_and_sends_nothing(new_context, case, watch, guard, after_pages):
    """Name and code filled on the one-time code's way; the address clean at
    once, the code in no storage and in no request until the button."""
    name = user_name(case, "fill")
    try:
        code = code_user(name, "guest")
        page, seen = opened_at(new_context, guard, watch, fragment(code, name) + "&evil=1")
        on_the_code_way(page)
        assert values(page) == (name, code)
        page.locator("#login-ways [data-way='password']").click()
        assert page.locator("#login-user").input_value() == name, "the name in the password's way too"
        page.locator("#login-ways [data-way='code']").click()
        assert values(page) == (name, code)
        assert page.url.rstrip("/") == URL.rstrip("/") and page.evaluate("location.hash") == "", "the address is clean"
        assert code not in kept(page), "kept in the fields alone"
        assert settled(page, lambda: page.evaluate("state.me === null && !loadingNow()"), bool)[0]
        assert not [s for s in seen if code in s], f"nothing carries the code before the button: {seen}"
        assert not [s for s in seen if "/api/v1/login/code" in s], "and no sign-in was sent"
        answering(page, {"by": LONG_BY, "apartments": APARTMENTS})
        page.locator(SUBMIT).click()
        page.locator("#login-code-again").wait_for()
        sent = [s for s in seen if code in s]
        assert len(sent) == 1 and "/api/v1/login/code" in sent[0], f"the code goes with the button, once: {sent}"
    finally:
        after_pages(lambda: remove_user(name))


@pytest.mark.parametrize("invitation", ["apartments", "none", "empty"])
def test_the_password_step_says_who_invited(new_context, case, watch, guard, after_pages, invitation):
    """The step names the maker and the apartments, as text; without
    invitation it reads as before, with an empty list without apartments."""
    name = user_name(case, "step")
    by = "<b>Olga</b>"
    sent = {"apartments": {"by": by, "apartments": APARTMENTS}, "none": None, "empty": {"by": by, "apartments": []}}[invitation]
    try:
        code = code_user(name, "guest")
        page, _ = opened_at(new_context, guard, watch, fragment(code, name))
        on_the_code_way(page)
        answering(page, sent)
        page.locator(SUBMIT).click()
        page.locator("#login-code-again").wait_for()
        focused = "document.activeElement && document.activeElement.classList.contains('second-invited')"
        if sent is None:
            assert page.locator(INVITED).count() == 0
            assert page.evaluate("document.activeElement.id") == "login-code", "the focus on the password"
        else:
            assert page.evaluate(focused), "who invited said before the password field"
            key = "second.invitedTo" if sent["apartments"] else "second.invitedBy"
            assert page.locator(INVITED + " p").inner_text() == page.evaluate("([k, n]) => t(k, {name: n})", [key, by])
            assert page.locator(INVITED + " li").all_inner_texts() == [a["name"] for a in sent["apartments"]]
            assert page.locator(INVITED + " b").count() == 0, "text, never markup"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "the password step of an invitation")
    finally:
        after_pages(lambda: remove_user(name))


@pytest.mark.parametrize("scheme", ["light", "dark"])
def test_the_step_fits_a_phone(new_context, case, watch, guard, after_pages, tmp_path, scheme):
    """A long maker's name and many long apartments at 390 px wrap inside the
    card, the buttons reached by scrolling the page."""
    name = user_name(case, "narrow-" + scheme)
    many = [{"key": f"a{i}", "name": f"Ferienwohnung{'unterdemdach' * 3} {i}"} for i in range(1, 13)]
    try:
        code = code_user(name, "guest")
        page, _ = opened_at(new_context, guard, watch, fragment(code, name), size={"width": 390, "height": 844}, color_scheme=scheme)
        on_the_code_way(page)
        answering(page, {"by": LONG_BY, "apartments": many})
        page.locator(SUBMIT).click()
        page.locator("#login-code-again").wait_for()
        assert page.locator(INVITED + " li").count() == len(many)
        assert scroll_width(page) <= 390, "no horizontal scroll"
        box = page.locator("#login-dialog").bounding_box()
        for li in page.locator(INVITED + " li").all():
            at = li.bounding_box()
            assert at["x"] >= box["x"] and at["x"] + at["width"] <= box["x"] + box["width"] + 1, "inside the card"
        button = page.locator("#login-second button[type=submit]")
        button.scroll_into_view_if_needed()
        at = button.bounding_box()
        assert at["y"] >= 0 and at["y"] + at["height"] <= 844, "the page scrolls to the button, the card being taller than the window"
        page.screenshot(path=str(tmp_path / f"invited-{scheme}.png"), full_page=True)
    finally:
        after_pages(lambda: remove_user(name))


def test_a_link_without_a_code_fills_the_name(new_context, case, watch, guard):
    """#invite=&user=<name> fills the name alone."""
    page, seen = opened_at(new_context, guard, watch, "#invite=&user=anna")
    on_the_code_way(page)
    assert values(page) == ("anna", "")
    assert page.evaluate("location.hash") == ""
    assert not [s for s in seen if "/api/v1/login/code" in s], "nothing sent"


@pytest.mark.parametrize("address", [
    "#invite=abcde-fghij",
    "#invite=abcde-fghij&user=",
    "#invite=abcde-fghij&user=two%20words",
    "#invite=abcde-fghij&user=" + "a" * 300,
    "#invite=abcde-fghij&user=%3Cimg%20src=x%20onerror=alert(1)%3E",
    "#invite=abcde-fghij&user=call(0800)!",
    "#invite=abcde-fghij&user=-anna",
    "#user=call%3Anow",
])
def test_a_malformed_link_is_ignored(new_context, case, watch, guard, address):
    """A value of no such form fills nothing and says nothing; the address is
    clean all the same."""
    page, _ = opened_at(new_context, guard, watch, address)
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator("#login-ways [data-way='password']").get_attribute("aria-pressed") == "true", "the card as ever"
    assert values(page) == ("", "") and page.locator("#login-user").input_value() == ""
    assert page.evaluate("location.hash") == "" and "abcde-fghij" not in kept(page)
    assert page.locator("#login-providers-error").inner_text() == "" and page.locator("#login-error").inner_text() == "", "no error echoes it"


def test_a_malformed_code_leaves_the_name(new_context, case, watch, guard):
    """A code of no such form is ignored, the name filled."""
    page, _ = opened_at(new_context, guard, watch, "#invite=%3Cb%3E&user=anna")
    on_the_code_way(page)
    assert values(page) == ("anna", "")


def test_a_link_opened_on_a_card_shown_fills_it(new_context, case, watch, guard):
    """A link opened on a page that runs, its card open: the card takes it, the
    address clean, and Back brings no code back."""
    page, seen = opened_at(new_context, guard, watch, "")
    page.locator("#login-dialog[open]").wait_for()
    page.locator("#login-user").fill("somebody")
    open_link(page, fragment("abcde-fghij", "anna"))
    on_the_code_way(page)
    assert values(page) == ("anna", "abcde-fghij")
    assert page.evaluate("location.hash") == "" and "abcde-fghij" not in kept(page)
    page.go_back()
    assert "abcde-fghij" not in page.url
    assert not [s for s in seen if "abcde-fghij" in s]


def signed_in_page(new_context, guard, watch, address="", **kwargs):
    """A page of its own signed in as the owner with a session of its own,
    loaded at the address."""
    token = fresh_session()
    page = own_page(new_context, guard, watch, token=token, ready="started", address=address, **kwargs)
    return page, token


def question_of(page):
    page.locator(ASK).wait_for()
    name = page.evaluate("state.me.user.display_name || state.me.user.name")
    assert page.locator(ASK + " .confirm-text").inner_text() == page.evaluate("(n) => t('invite.ask', {name: n})", name)
    assert page.locator(ASK + " .confirm-no").evaluate("(e) => e === document.activeElement"), "Enter signs nobody out"


@pytest.mark.parametrize("how", ["start", "running"])
def test_signed_in_no_keeps_the_session_and_forgets(new_context, case, watch, guard, how):
    """Signed in, at the start and on a running page: the page asks; No keeps
    the session and drops the code."""
    address = fragment("abcde-fghij", "anna")
    page, token = signed_in_page(new_context, guard, watch, address if how == "start" else "")
    seen = watched(page)
    if how == "running":
        open_link(page, address)
    question_of(page)
    assert page.evaluate("location.hash") == ""
    assert scroll_width(page) <= case.width
    page.locator(ASK + " .confirm-no").click()
    page.locator(ASK).wait_for(state="detached")
    assert page.evaluate("state.token") == token and page.evaluate("state.me.user.name") is not None
    assert page.evaluate("invited") is None and "abcde-fghij" not in kept(page)
    assert not page.locator("#login-dialog[open]").count()
    assert not [s for s in seen if "abcde-fghij" in s]


def test_signed_in_yes_signs_out_and_fills_the_card(new_context, case, watch, guard):
    """Yes ends the session and the card takes the invitation."""
    page, _ = signed_in_page(new_context, guard, watch, fragment("abcde-fghij", "anna"))
    question_of(page)
    page.locator(ASK + " .confirm-yes").click()
    on_the_code_way(page)
    assert values(page) == ("anna", "abcde-fghij")
    assert page.evaluate("state.token") is None
    assert "abcde-fghij" not in kept(page)


def test_in_the_app_yes_shows_the_card(new_context, case, watch, guard):
    """In the app, a sign-out goes to its server list, but an invitation
    accepted shows this server's card, to take it."""
    page = own_page(new_context, guard, watch, app={"can": False}, ready="started")
    open_link(page, fragment("abcde-fghij", "anna"))
    page.locator(ASK).wait_for()
    page.locator(ASK + " .confirm-yes").click()
    on_the_code_way(page)
    assert values(page) == ("anna", "abcde-fghij")
    assert not bridge_calls(page, "connect"), "not to the app's list"


@pytest.mark.parametrize("mode", ["none", "open"])
def test_a_server_without_a_sign_in_forgets_it(new_context, case, watch, guard, mode):
    """A server that asks nobody to sign in has no account an invitation could
    be for: no question, no card with the code, and the address clean."""
    page = own_page(new_context, guard, watch, me={"mode": mode}, address=fragment("abcde-fghij", "anna"))
    assert wait_until(page, "state.me && !loadingNow() && invited === null", 10)
    assert page.evaluate("location.hash") == ""
    assert not page.locator(ASK).count() and not page.locator("#login-dialog[open]").count()
    assert "abcde-fghij" not in kept(page)


def test_a_link_of_a_password_guest_fills_the_password_way(new_context, case, watch, guard):
    """#user=<name> opens the password's way with the name, no code; the name
    normalised as the server does it."""
    page, seen = opened_at(new_context, guard, watch, "#user=%20Anna%20&evil=1")
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator("#login-ways [data-way='password']").get_attribute("aria-pressed") == "true"
    assert page.locator("#login-user").input_value() == "anna"
    assert page.locator(CODE).input_value() == "" and page.evaluate("location.hash") == ""
    if not page.evaluate("matchMedia('(pointer: coarse)').matches"):
        assert page.evaluate("document.activeElement.id") == "login-password", "the password left to type"
    page.locator("#login-ways [data-way='code']").click()
    assert values(page) == ("anna", ""), "the name in the code's way too"
    assert not [s for s in seen if "/api/v1/login/start" in s or "/api/v1/login/code" in s], "nothing sent"


def test_two_links_in_turn_leave_the_latest(new_context, case, watch, guard):
    """A second link takes the first one's place, a code of the first gone."""
    page, _ = opened_at(new_context, guard, watch, "")
    page.locator("#login-dialog[open]").wait_for()
    open_link(page, fragment("abcde-fghij", "anna"))
    on_the_code_way(page)
    assert values(page) == ("anna", "abcde-fghij")
    open_link(page, fragment(None, "bruno"))
    assert wait_until(page, "document.getElementById('login-user').value === 'bruno'", 5)
    assert page.locator(CODE).input_value() == "" and page.locator(NAME).input_value() == "bruno"


def test_two_links_while_asked_leave_the_latest(new_context, case, watch, guard):
    """A second link while the question stands: Yes takes the latest."""
    page, _ = signed_in_page(new_context, guard, watch, fragment("abcde-fghij", "anna"))
    question_of(page)
    open_link(page, fragment("klmno-pqrst", "bruno"))
    assert page.locator(ASK).count() == 1
    page.locator(ASK + " .confirm-yes").click()
    on_the_code_way(page)
    assert values(page) == ("bruno", "klmno-pqrst")


@pytest.mark.parametrize("how", ["start", "running"])
@pytest.mark.parametrize("code", ["abcde-fghij", None])
def test_the_invited_user_signed_in_is_not_asked(new_context, case, watch, guard, how, code):
    """A link for the user signed in already, in any case of its letters,
    is forgotten without a question."""
    address = fragment(code, token_user().upper())
    page, _ = signed_in_page(new_context, guard, watch, address if how == "start" else "")
    if how == "running":
        open_link(page, address)
    assert wait_until(page, "invited === null && location.hash === ''", 5)
    # the question would come a task later: one more of the page's own has passed
    page.evaluate("() => new Promise((done) => setTimeout(done))")
    assert page.locator(ASK).count() == 0


@pytest.mark.parametrize("place", ["me", "#prefs", "#log?range=1h"])
def test_no_leaves_the_page_where_it_was(new_context, case, watch, guard, place):
    """A link opened on a page other than Rooms keeps it and its address, and
    No leaves it so."""
    page, _ = signed_in_page(new_context, guard, watch)
    view = "log" if place.startswith("#log") else "me"
    if place == "me":
        show_view(page, "me")
    else:
        open_link(page, place)
    assert wait_until(page, "MassimoParts.pages.shown() === '" + view + "'", 5)
    before = page.evaluate("location.hash")
    assert before if place == "me" else before == place
    open_link(page, fragment("abcde-fghij", "anna"))
    question_of(page)
    assert page.evaluate("[location.hash, MassimoParts.pages.shown()]") == [before, view]
    page.locator(ASK + " .confirm-no").click()
    page.locator(ASK).wait_for(state="detached")
    assert page.evaluate("[location.hash, MassimoParts.pages.shown()]") == [before, view]


def unknown_at_start(new_context, guard, watch, address):
    """A page whose start cannot read who is in; (the page, the route to take
    away)."""
    watch.expected.append(("/api/v1/me", 503))
    page = own_page(new_context, guard, watch, token=fresh_session())
    routed = safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "gone"}'))
    page.goto(URL + address)
    assert wait_until(page, "!loadingNow() && pageStarted", 15)
    return page, routed


def test_who_is_in_unknown_asks_once_known(new_context, case, watch, guard):
    """Where the start ends without knowing who is in, the question comes with
    the read that says it."""
    page, routed = unknown_at_start(new_context, guard, watch, fragment("abcde-fghij", "anna"))
    assert page.locator(ASK).count() == 0
    page.unroute("**/api/v1/me", routed)
    page.evaluate("() => loadMe()")
    page.locator(ASK).wait_for()


def test_a_sign_out_forgets_an_invitation_held(new_context, case, watch, guard):
    """An invitation still held is forgotten at an ordinary sign-out, whose
    card takes nothing."""
    page, routed = unknown_at_start(new_context, guard, watch, fragment("abcde-fghij", "anna"))
    assert page.evaluate("invited !== null")
    page.unroute("**/api/v1/me", routed)
    page.evaluate("() => { logout(); }")
    page.locator("#login-dialog[open]").wait_for()
    assert page.evaluate("invited") is None
    assert page.locator("#login-user").input_value() == "" and values(page) == ("", "")


def test_the_question_goes_with_its_session(new_context, case, watch, guard):
    """A session that ends while the question stands: the card opens, takes the
    invitation, and the question is gone."""
    page, _ = signed_in_page(new_context, guard, watch, fragment("abcde-fghij", "anna"))
    question_of(page)
    watch.expected.append(("/api/v1/me", 401))
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=401, content_type="application/json", body='{"error": "over"}'))
    page.evaluate("() => { api('GET', 'api/v1/me').catch(() => {}); }")
    on_the_code_way(page)
    page.locator(ASK).wait_for(state="detached")
    assert values(page) == ("anna", "abcde-fghij")


def test_stay_in_the_unsaved_dialog_forgets(new_context, case, watch, guard):
    """Sign out and accept, with settings not saved: the page's dialog asks, and
    Stay keeps the session and forgets the invitation."""
    page, token = signed_in_page(new_context, guard, watch)
    expert(page)
    form = open_vwt(page, vwt_room(page))
    form.locator("input[name=rf_address]").fill("0f0f0f")
    open_link(page, fragment("abcde-fghij", "anna"))
    page.locator(ASK + " .confirm-yes").click()
    page.locator(LEAVING_DIALOG + " .dialog-stay").click()
    assert wait_until(page, "invited === null", 5)
    assert page.evaluate("state.token") == token and not page.locator("#login-dialog[open]").count()


@pytest.mark.parametrize("then", ["go", "stay"])
def test_a_read_during_an_accepted_sign_out_asks_nothing(new_context, case, watch, guard, then):
    """While the dialog for unsaved settings holds the sign-out, a read of who is
    in asks no second question: going on fills the card, Stay leaves nothing."""
    page, token = signed_in_page(new_context, guard, watch)
    expert(page)
    form = open_vwt(page, vwt_room(page))
    form.locator("input[name=rf_address]").fill("0f0f0f")
    open_link(page, fragment("abcde-fghij", "anna"))
    page.locator(ASK + " .confirm-yes").click()
    page.locator(LEAVING_DIALOG + " .dialog-stay").wait_for()
    page.locator(ASK).wait_for(state="detached")
    # the question would come a task after the read
    page.evaluate("async () => { await loadMe(); await new Promise((done) => setTimeout(done)); }")
    assert page.locator(ASK).count() == 0
    if then == "stay":
        page.locator(LEAVING_DIALOG + " .dialog-stay").click()
        assert wait_until(page, "invited === null && !accepting", 5)
        assert page.evaluate("state.token") == token and page.locator(ASK).count() == 0
    else:
        page.locator(LEAVING_DIALOG + " .dialog-go").click()
        on_the_code_way(page)
        assert values(page) == ("anna", "abcde-fghij")


def test_a_link_during_a_step_is_dropped(new_context, case, watch, guard, after_pages):
    """A link opened while a sign-in waits in a step leaves the step, which may
    show codes once, and is forgotten."""
    name = user_name(case, "during")
    try:
        code = code_user(name, "guest")
        page, _ = opened_at(new_context, guard, watch, fragment(code, name))
        on_the_code_way(page)
        page.locator(SUBMIT).click()
        page.locator("#login-code-again").wait_for()
        open_link(page, fragment("abcde-fghij", "anna"))
        assert wait_until(page, "invited === null && location.hash === ''", 5)
        assert page.locator("#login-code-again").is_visible() and page.locator(NAME).input_value() == name
    finally:
        after_pages(lambda: remove_user(name))


def test_the_first_owners_card_takes_no_invitation(new_context, case, watch, guard):
    """A server with no owner yet has no account an invitation could be for."""
    page = own_page(new_context, guard, watch, me=OPEN_SERVER, address=fragment("abcde-fghij", "anna"))
    page.locator("#setup").wait_for()
    assert wait_until(page, "invited === null", 5)
    assert page.locator(NAME).input_value() == "" and page.locator(CODE).input_value() == ""
    open_link(page, fragment("abcde-fghij", "anna"))
    assert wait_until(page, "invited === null && location.hash === ''", 5)
    assert page.locator(CODE).input_value() == ""


def test_in_the_app_revoking_ones_own_key_goes_to_the_servers(new_context, case, watch, guard, after_pages):
    """Revoking the key the page is signed in with, in the app, forgets it as
    Sign out does: the app's list shows."""
    name = user_name(case, "ownkey")
    try:
        code_user(name, "operator")
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test-own"})
        page = own_page(new_context, guard, watch, app={"can": False}, bridge_token=key["token"], ready="started")
        show_view(page, "profile")
        row = f"#profile-tokens .user-tokens li[data-id='{key['id']}']"
        page.locator(row).wait_for()
        choose_dots(page.locator(row), ".revoke-token")
        page.locator(row + " .confirm-box .confirm-yes").click()
        assert settled(page, lambda: bool(bridge_calls(page, "connect")), bool)[0], "to the app's list"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_servers_invitation_reaches_the_step(new_context, case, watch, guard, after_pages):
    """The whole way against the server: an invitation made, its code, and the
    step naming who invited and the apartment."""
    name = user_name(case, "real")
    key, _ = make_apartment(case, after_pages, "inv", "Casa Invitata")
    undo(f"the user {name}", lambda: api_call("DELETE", "api/v1/users/" + name))
    try:
        owner = api_call("POST", "api/v1/login", {"user": "owner", "password": OWNER_PASSWORD, "label": "ui-test-invite"})["token"]
        made = api_call("POST", "api/v1/invitations", {"name": name, "apartments": [{"key": key}]}, token=owner, password=OWNER_PASSWORD)
        api_call("POST", "api/v1/logout", token=owner)
        page, _ = opened_at(new_context, guard, watch, fragment(made["setup_code"], name))
        on_the_code_way(page)
        page.locator(SUBMIT).click()
        page.locator("#login-code-again").wait_for()
        assert page.locator(INVITED + " li").all_inner_texts() == ["Casa Invitata"]
        assert "owner" in page.locator(INVITED + " p").inner_text()
    finally:
        after_pages(lambda: remove_user(name))
