# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The maker's side of invitations (AP Apartments v1.6, Block 15, part 15c):
Invite a guest… in System settings → Users, the card that shows what was
made, and the guests in the users list. The card is offered to whoever POST
/api/v1/invitations lets in; the one-time code is in the page only while the
card shows it, never in its address, storage or a request; a refusal is said
at the field or the apartment it is about. The invitations, the guests' new
codes and their removal are the server's; the links of a server with a CA and
an https address, the warnings and some refusals are its answers stubbed."""
import json
import os

import pytest

from conftest import CUBE, api_call, fresh_session, token_user
from helpers import (OWNER_PASSWORD, answer_ask, card_dots, choose_dots, hold, key_of, make_apartment, own_id, own_page, page_text, remove_role, remove_user,
                     safe_route, scroll_width, show_view, sign_off, stub_me, unhold, wait_held, wait_until)

JSON = "application/json"
CODE = "abcde-fghij"
# a datetime field half typed: it reads as empty, as one emptied on purpose does
HALF = "(el) => el.validity.badInput && el.value === ''"
APP = "https://app.example.invalid/add#v=1&n=1&ca=AA&a=https%3A%2F%2F192.168.1.5%2F"
LONG = "Casa Esempio delle Rondini sul Lago, secondo piano, lato giardino"

pytestmark = pytest.mark.fresh_session


def open_form(page):
    show_view(page, "system")
    card_dots(page, "sys-users", "#user-invite")
    form = page.locator("form.user-invite")
    form.wait_for()
    return form


def choose(form, key, on=True):
    """The apartment of key chosen (or not), whatever it was."""
    box = form.locator(f".invite-apartment[data-key='{key}'] input[type=checkbox]")
    if box.is_checked() != on:
        form.locator(f".invite-apartment[data-key='{key}'] .invite-apartment-on").click()
    assert box.is_checked() == on


def only(form, *keys):
    """The apartments of keys chosen, and no other the server happens to hold."""
    for key in keys:
        form.locator(f".invite-apartment[data-key='{key}']").wait_for()  # the list is read as the form opens
    for row in form.locator(".invite-apartment").all():
        choose(form, row.get_attribute("data-key"), row.get_attribute("data-key") in keys)


def submit(form, name):
    form.locator("#invite-name").fill(name)
    form.locator(".invite-create").click()


def kept_nowhere(page, code):
    """The code is not in the page's address or storage, and no request holds it."""
    stored = page.evaluate("JSON.stringify([location.href, {...localStorage}, {...sessionStorage}])")
    assert code not in stored, "not in the address or the storage"


def guest_name(after_pages):
    name = "inv-" + own_id()[:12]
    after_pages(lambda: remove_user(name))
    return name


def test_who_is_offered_the_invitation(page, case):
    """A session of a holder of guests and apartments is offered it, one of
    guests without apartments is not, and one without guests neither."""
    show_view(page, "system")
    card_dots(page, "sys-users", None).click()
    assert page.locator("#user-invite").is_visible(), "offered to the owner's session"
    page.keyboard.press("Escape")
    try:
        for caps, offered in ((["read", "users", "guests"], False), (["read", "users", "apartments"], False), (["read", "guests", "apartments"], True)):
            stub_me(page, caps)
            assert wait_until(page, f"document.body.classList.contains('no-users') === {json.dumps('users' not in caps)}", 5)
            card_dots(page, "sys-users", None).click()
            assert wait_until(page, f"!!document.querySelector('#user-invite') === {json.dumps(offered)}", 5), f"{caps}"
            page.keyboard.press("Escape")
            page.unroute("**/api/v1/me")
        stub_me(page, ["read", "users", "guests", "apartments"], withheld=["users"])
        card_dots(page, "sys-users", None).click()
        assert wait_until(page, "!document.querySelector('#user-invite')", 5), "a limited session"
        page.keyboard.press("Escape")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_a_key_is_offered_no_invitation(new_context, guard, watch, case):
    """POST /api/v1/invitations takes a session alone, so a page signed in
    with an API key is offered no button it would be refused."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    show_view(page, "system")
    card_dots(page, "sys-users", None).click()
    page.locator("#user-add").wait_for()
    assert not page.locator("#user-invite").count()


def test_a_guest_is_invited_and_invited_again(page, case, after_pages):
    """The form's dates start at 15:00 and 11:00; Create makes the guest with
    its stay and shows the code; the same name again renews it, saying the old
    code no longer works; Done takes the code off the page."""
    key, _ = make_apartment(case, after_pages, "i", LONG)
    name = guest_name(after_pages)
    form = open_form(page)
    only(form, key)
    row = form.locator(f".invite-apartment[data-key='{key}']")
    assert [row.locator("input[type=time]").nth(i).input_value() for i in (0, 1)] == ["15:00", "11:00"]
    assert form.locator("#invite-role").input_value() == "guest"
    assert form.locator("#invite-life").input_value() == "604800", "7 days at first"
    assert not form.locator("#invite-life option[value=end]").count(), "no end set, no such life"
    row.locator("input[type=date]").nth(0).fill("2099-07-12")
    row.locator("input[type=date]").nth(1).fill("2099-07-19")
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    asked = []
    page.on("request", lambda r: asked.append(r.url + (r.post_data or "")))
    submit(form, name)
    card = page.locator(".invite-card")
    card.wait_for()
    assert card.get_attribute("data-state") == "made"
    assert card.locator(".invite-state").inner_text() == page_text(page, "invite.made", name=name)
    user = api_call("GET", "api/v1/users/" + name)
    assert user["guest_role"] and user["setup_code_expires_at"]
    stays = api_call("GET", "api/v1/apartments/" + key)["stays"]
    assert [(s["starts_local"], s["ends_local"]) for s in stays] == [("2099-07-12T15:00", "2099-07-19T11:00")]
    # the set's server has no https address: the code is shown, or its link without the code is chosen
    if card.locator(".invite-bare").count():
        card.locator(".invite-bare").click()
    code = card.locator(".new-code-value").inner_text()
    assert len(code) == 11
    kept_nowhere(page, code)
    assert not [a for a in asked if code in a], "no request holds the code"
    assert scroll_width(page) <= case.width
    card.locator(".new-code-kept").click()
    assert wait_until(page, "!document.querySelector('.invite-card')", 5)
    assert code not in page.content(), "gone with the card"

    form = open_form(page)
    only(form, key)
    row = form.locator(f".invite-apartment[data-key='{key}']")
    row.locator("input[type=date]").nth(0).fill("2099-07-12")  # the stay it has: the same invitation sent again
    row.locator("input[type=date]").nth(1).fill("2099-07-19")
    submit(form, name)
    card = page.locator(".invite-card")
    card.wait_for()
    assert card.get_attribute("data-state") == "renewed"
    assert card.locator(".invite-state").inner_text() == page_text(page, "invite.renewed", name=name)


def links(state, **more):
    """A stubbed answer of POST /api/v1/invitations with every link."""
    user = {"name": "anna", "role": "guest", "guest_role": True, "disabled": False}
    out = {"state": state, "user": user, "stays": [], "link_bare": APP + "&invite=&user=anna", "direct_bare": "https://192.168.1.5/#invite=&user=anna",
           "direct_own_ca": True, "qr": "data:image/png;base64,iVBORw0KGgo="}
    if state == "existing":
        out.update({"link_bare": APP + "&user=anna", "direct_bare": "https://192.168.1.5/#user=anna"})
    else:
        out.update({"link": APP + "&invite=" + CODE + "&user=anna", "direct": "https://192.168.1.5/#invite=" + CODE + "&user=anna",
                    "setup_code": CODE, "setup_code_expires_at": "2099-01-31T15:00:00Z"})
    out.update(more)
    return out


def answer(page, status, body, sent=None):
    def handle(route):
        if route.request.method != "POST":
            route.continue_()
            return
        if sent is not None:
            sent.append(route.request.post_data_json)
        route.fulfill(status=status, content_type=JSON, body=json.dumps(body))
    safe_route(page, "**/api/v1/invitations", handle)


def test_the_card_links_and_warnings(page, case, after_pages):
    """The links with the code and their mails; Link without the code shows
    those with the name alone, the code beside them and no QR code; a private
    address and the server's own certificate are warned of. A disabled, ended
    guest with a stay that is over, who signs in already, gets the bare links
    alone and no code."""
    key, _ = make_apartment(case, after_pages, "w", "Casa")
    answer(page, 201, links("made"))
    form = open_form(page)
    only(form, key)
    submit(form, "anna")
    card = page.locator(".invite-card")
    card.wait_for()
    link = card.locator(".invite-link[data-kind=app]")
    assert CODE in link.locator(".invite-url").inner_text()
    assert card.locator(".invite-qr").is_visible()
    assert not card.locator(".new-code-value").count(), "the link holds the code"
    assert card.locator(".invite-until").is_visible(), "the code's end is said beside the links"
    show_view(page, "tiles")  # System settings shown blocks a reload by itself
    assert page.evaluate("somethingOpen()"), "a new server version does not reload an open card away"
    show_view(page, "system")
    assert card.locator(".invite-hint").inner_text() == page_text(page, "invite.withCode", name="anna")
    mail = card.locator(".invite-link[data-kind=web] .invite-mail").get_attribute("href")
    assert mail.startswith("mailto:?subject=") and CODE in mail
    for warning in ("private", "ownCa"):
        assert card.locator(f"[data-warning={warning}]").is_visible(), warning
    assert scroll_width(page) <= case.width, "long links wrap"
    kept_nowhere(page, CODE)

    card.locator(".invite-bare").click()
    assert card.locator(".new-code-value").inner_text() == CODE
    assert card.locator(".new-code-copy").is_visible(), "the code has its own Copy"
    assert not card.locator(".invite-qr").count(), "the QR code holds the code"
    for a in card.locator(".invite-url").all():
        assert CODE not in a.inner_text()
    for a in card.locator(".invite-mail").all():
        assert CODE not in a.get_attribute("href")
    assert page.evaluate("document.activeElement.type") == "checkbox", "the switch keeps the focus"
    card.locator(".new-code-kept").click()
    show_view(page, "tiles")
    assert not page.evaluate("somethingOpen()"), "nothing open once the card is closed"
    show_view(page, "system")

    page.unroute("**/api/v1/invitations")
    over = {"state": "past"}
    answer(page, 200, links("existing", stays=[over], user={"name": "anna", "role": "guest", "guest_role": True, "disabled": True, "expires_at": "2000-01-01T00:00:00Z"}))
    form = open_form(page)
    only(form, key)
    submit(form, "anna")
    card.wait_for()
    assert card.locator(".invite-state").inner_text() == page_text(page, "invite.existing", name="anna")
    for warning in ("disabled", "ended", "pastStay"):
        assert card.locator(f"[data-warning={warning}]").is_visible(), warning
    assert not card.locator(".invite-bare").count() and not card.locator(".new-code-value").count()
    assert card.locator(".invite-url").first.inner_text().endswith("&user=anna")
    card.locator(".invite-done").click()

    page.unroute("**/api/v1/invitations")
    answer(page, 201, {"state": "made", "user": {"name": "anna", "role": "guest", "guest_role": True, "disabled": False}, "stays": [],
                       "setup_code": CODE, "setup_code_expires_at": "2099-01-31T15:00:00Z"})
    form = open_form(page)
    only(form, key)
    submit(form, "anna")
    card.wait_for()
    assert card.locator(".new-code-value").inner_text() == CODE, "without a link, name and code"
    assert not card.locator(".invite-link").count() and not card.locator(".invite-bare").count()


def refusals_said(form):
    """The texts of the form's refusal lines that say something."""
    return [t for t in (line.text_content().strip() for line in form.locator(".invite-refused").all()) if t]


def test_refusals_are_said_where_they_belong(page, case, after_pages, watch):
    """By its code: the name's refusals under the name, a stay's at its
    apartment's row, the life's at the life; a 409 that is no taken name is
    not called one."""
    first, uid = make_apartment(case, after_pages, "r1", "Casa")
    second, uid2 = make_apartment(case, after_pages, "r2", "Torre")
    watch.expected.append(("/api/v1/invitations", 409))
    watch.expected.append(("/api/v1/invitations", 400))
    watch.expected.append(("/api/v1/invitations", 503))
    viewer = guest_name(after_pages)
    api_call("POST", "api/v1/users", {"name": viewer, "role": "viewer"})
    form = open_form(page)
    only(form, first)
    submit(form, viewer)
    said = form.locator("#invite-refused-name")
    said.wait_for()
    assert said.inner_text() == page_text(page, "err.invitation_not_guest", user=viewer), "no taken name"

    only(form, first, second)
    form.locator("#invite-name").fill("anna")
    for code, params, status, line in (("stay_overlap", {"user": "anna", "apartment": second}, 409, f"#invite-row-{uid2}"),
                                       ("stay_local_bad", {"field": "apartments[1].starts_local"}, 400, f"#invite-row-{uid2}"),
                                       ("code_life_bad", {"min": 3600, "max": 2592000}, 400, "#invite-life-msg"),
                                       ("stay_outside_yours", {}, 400, "#invite-apartments-msg"),
                                       ("user_exists", {}, 409, "#invite-refused-name"),
                                       ("user_name_not_email", {}, 400, "#invite-refused-name"),
                                       ("user_name_no_mail_domain", {}, 400, "#invite-refused-name"),
                                       ("user_name_lookup_unanswered", {}, 503, "#invite-refused-name")):
        page.unroute("**/api/v1/invitations")
        words = "the server's words for " + code
        answer(page, status, {"error": words, "code": code, "params": params})
        form.locator(".invite-create").click()
        assert wait_until(page, f"(document.querySelector('{line}') || {{}}).textContent !== ''", 5), code
        assert len(refusals_said(form)) == 1, f"{code}: said once: {refusals_said(form)}"
        if line == "#invite-refused-name":
            assert wait_until(page, "document.activeElement.id === 'invite-name'", 3), f"{code}: the focus at the name"
            said_as = page_text(page, "err." + code)  # api() words a code the page has a text for, else gives the server's words
            assert refusals_said(form) == [said_as if said_as != "err." + code else words], f"{code}: the refusal's words"
        if code == "stay_outside_yours":
            assert wait_until(page, "!!document.activeElement.closest('.invite-apartment-on')", 3), "the focus at the first apartment"
        assert form.locator("#invite-name").input_value() == "anna" and form.locator(".invite-apartment input:checked").count() == 2, "the form kept"
    page.unroute("**/api/v1/invitations")

    row = form.locator(f".invite-apartment[data-key='{first}']")
    row.locator("input[type=time]").nth(0).fill("")
    row.locator("input[type=date]").nth(0).fill("2099-07-12")
    sent = []
    answer(page, 201, links("made"), sent)
    form.locator(".invite-create").click()
    assert wait_until(page, f"document.querySelector('#invite-row-{uid}').textContent !== ''", 5), "a date without its time"
    assert not sent, "nothing sent"

    row.locator("input[type=time]").nth(0).fill("15:00")
    row.locator("input[type=date]").nth(1).fill("2099-07-12")  # leaving at 11:00 the day it arrives
    for text in ("invite.endBeforeStart", "invite.endPast"):
        form.locator(".invite-create").click()
        assert wait_until(page, f"document.querySelector('#invite-row-{uid}').textContent === {json.dumps(page_text(page, text))}", 5), text
        assert not sent, "nothing sent"
        row.locator("input[type=date]").nth(0).fill("")
        row.locator("input[type=date]").nth(1).fill("2000-01-02")

    row.locator("input[type=date]").nth(1).fill("")
    form.locator("#invite-expires").focus()
    page.keyboard.type("02")
    assert form.locator("#invite-expires").evaluate(HALF), "the account's end half typed"
    form.locator(".invite-create").click()
    assert wait_until(page, f"document.querySelector('#invite-expires-msg').textContent === {json.dumps(page_text(page, 'users.endBad'))}", 5)
    assert wait_until(page, "document.activeElement.id === 'invite-expires'", 3), "the focus back in the end"
    assert not sent, "a date half typed makes no guest"


def test_a_double_click_invites_once(page, case, after_pages):
    key, _ = make_apartment(case, after_pages, "d", "Casa")
    form = open_form(page)
    only(form, key)
    held, sent = [], []
    hold(page, "**/api/v1/invitations", "POST", held, sent)
    try:
        form.locator("#invite-name").fill("anna")
        form.locator(".invite-create").dblclick()
        wait_held(page, held)
        held[0].fulfill(status=201, content_type=JSON, body=json.dumps(links("made")))
        page.locator(".invite-card").wait_for()
        assert len(sent) == 1, f"sent once: {sent}"
    finally:
        unhold(page, "**/api/v1/invitations", held)


def test_the_password_is_asked_once(page, case, after_pages, watch):
    key, _ = make_apartment(case, after_pages, "p", "Casa")
    watch.expected.append(("/api/v1/invitations", 403))
    user, proofs = token_user(), []

    def handle(route):
        if route.request.method != "POST":
            route.continue_()
            return
        proofs.append(route.request.headers.get("x-massimo-password-proof"))
        if len(proofs) == 1:
            route.fulfill(status=403, content_type=JSON, body=json.dumps(
                {"error": "password needed", "code": "password_needed", "params": {"user": user, "way": "password"}}))
        else:
            route.fulfill(status=201, content_type=JSON, body=json.dumps(links("made")))

    safe_route(page, "**/api/v1/invitations", handle)
    form = open_form(page)
    only(form, key)
    submit(form, "anna")
    answer_ask(page, user, OWNER_PASSWORD)
    page.locator(".invite-card").wait_for()
    assert len(proofs) == 2 and not proofs[0] and proofs[1], f"asked once, then sent with the proof: {proofs}"


@pytest.mark.parametrize("how", ["sign-out", "expired"])
@pytest.mark.parametrize("where", ["form", "panel"])
def test_the_code_goes_with_the_session(page, case, after_pages, watch, where, how):
    """A sign-out, and another user signed in after an expired session, drop
    the card and its code, the form's and the user panel's."""
    if where == "form":
        key, _ = make_apartment(case, after_pages, "g" + how[0], "Casa")
        answer(page, 201, links("made"))
        form = open_form(page)
        only(form, key)
        submit(form, "anna")
        page.locator(".invite-card").wait_for()
        code = CODE
    else:
        name = guest_name(after_pages)
        api_call("POST", "api/v1/users", {"name": name, "role": "guest", "one_time_code": True}, token=fresh_session())
        show_view(page, "system")
        panel = page.locator(f".user-panel[data-name='{name}']")
        panel.wait_for()
        choose_dots(panel, ".new-code-item", own=True)
        page.locator(".confirm-box .confirm-yes").click()
        card = panel.locator(".invite-card")
        card.wait_for()
        if card.locator(".invite-bare").count():
            card.locator(".invite-bare").click()
        code = card.locator(".new-code-value").inner_text()
    # the session that ended, and the page's refresh or its save of the settings that was on its way as it did, or came while the
    # sign-in was asked for
    watch.expected.extend([("/api/v1/me", 401), ("/api/v1/cubes", 401), ("/api/v1/log/alerts?seen=true", 401), ("/api/v1/me/preferences/ui", 401)])
    sign_off(page, how)
    assert not page.locator(".invite-card").count()
    assert code not in page.content(), "the code is gone"


def test_the_life_and_the_end(page, case, after_pages):
    """Until the account ends is offered where an end is set within a code's
    30 days, and sends those; the end goes with the request."""
    key, uid = make_apartment(case, after_pages, "l", "Casa")
    sent = []
    answer(page, 201, links("made"), sent)
    form = open_form(page)
    only(form, key)
    end = page.evaluate("localDateTimeValue(new Date(Date.now() + 3 * 86400000))")
    form.locator("#invite-expires").fill(end)
    form.locator("#invite-life").select_option("end")
    form.locator("#invite-expires").fill("2099-01-01T12:00")
    assert not form.locator("#invite-life option[value=end]").count(), "beyond 30 days a code cannot last so long"
    assert form.locator("#invite-life").input_value() == "604800"
    form.locator("#invite-expires").fill(end)
    form.locator("#invite-life").select_option("end")
    submit(form, "anna")
    page.locator(".invite-card").wait_for()
    assert sent[0]["life"] == 2592000 and sent[0]["role"] == "guest" and sent[0]["expires_at"]
    assert sent[0]["apartments"] == [{"key": uid, "starts_local": None, "ends_local": None}]


def test_the_guests_in_the_users_list(page, case, after_pages, watch):
    """A guest with a code says when it ends; New one-time code… asks, warning
    that the password goes, and shows the code, which a password reset drops;
    Revoke asks and removes an invitation never used, Remove a guest that
    has signed in, the way to keep it said to a holder of apartments alone."""
    name = guest_name(after_pages)
    api_call("POST", "api/v1/users", {"name": name, "role": "guest", "one_time_code": True}, token=fresh_session())
    show_view(page, "system")
    panel = page.locator(f".user-panel[data-name='{name}']")
    panel.wait_for()
    assert panel.locator("summary .flag", has_text=page.evaluate("t('users.codeUntil', {time: ''})").strip()).count() == 1
    choose_dots(panel, ".new-code-item", own=True)
    box = page.locator(".confirm-box.confirm-warning")
    box.wait_for()
    assert box.locator(".confirm-text").inner_text() == page_text(page, "users.newCodeConfirm", name=name)
    before = api_call("GET", "api/v1/users/" + name)["setup_code_expires_at"]
    box.locator(".confirm-no").click()
    assert not page.locator(".invite-card").count() and api_call("GET", "api/v1/users/" + name)["setup_code_expires_at"] == before
    choose_dots(panel, ".new-code-item", own=True)
    page.locator(".confirm-box .confirm-yes").click()
    card = panel.locator(".invite-card")
    card.wait_for()
    assert card.locator(".invite-state").inner_text() == page_text(page, "invite.newCode", name=name)
    if card.locator(".invite-bare").count():
        card.locator(".invite-bare").click()
    code = card.locator(".new-code-value").inner_text()
    kept_nowhere(page, code)
    assert scroll_width(page) <= case.width
    watch.expected.append(("/second-factor/code", 403))
    safe_route(page, "**/second-factor/code", lambda route: route.fulfill(status=403, content_type=JSON, body=json.dumps(
        {"error": "password needed", "code": "password_needed", "params": {"user": token_user(), "way": "password"}})))
    choose_dots(panel, ".new-code-item", own=True)
    page.locator(".confirm-box .confirm-yes").click()
    page.locator("dialog.password-ask .form-cancel").click()
    assert wait_until(page, "!document.querySelector('.confirm-box')", 5), "the question is over"
    assert card.locator(".new-code-value").inner_text() == code, "the code is still good, so its card stays"
    page.unroute("**/second-factor/code")
    choose_dots(panel, ".reset-password", own=True)
    box = panel.locator(".reset-password-box")
    box.locator("[id$='-how']").select_option("code")
    box.locator("button[type=submit]").click()
    page.locator("dialog .new-code-kept").click()  # the reset's code, in its dialog
    assert wait_until(page, "!document.querySelector('.invite-card')", 5), "the reset's code replaces the card's"

    item = panel.locator(".remove-user")
    assert item.text_content() == page_text(page, "users.revoke")
    choose_dots(panel, ".remove-user", own=True)
    box = page.locator(".confirm-box.confirm-warning")
    revoke = page_text(page, "users.revokeConfirm", name=name)
    assert box.locator(".confirm-text").inner_text() == revoke + " " + page_text(page, "users.keepGuest")
    box.locator(".confirm-no").click()
    stub_me(page, ["read", "users", "guests"])
    choose_dots(panel, ".remove-user", own=True)
    assert box.locator(".confirm-text").inner_text() == revoke, "no apartment's card to end the stays on"
    box.locator(".confirm-no").click()
    page.unroute("**/api/v1/me")
    page.evaluate("loadMe()")
    choose_dots(panel, ".remove-user", own=True)
    box.locator(".confirm-yes").click()
    assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{name}']\")", 5)
    assert name not in [u["name"] for u in api_call("GET", "api/v1/users")]

    used = guest_name(after_pages)
    api_call("POST", "api/v1/users", {"name": used, "role": "guest", "password": "quiet-harbour-attempt"})
    api_call("POST", "api/v1/login", {"user": used, "password": "quiet-harbour-attempt", "label": "ui-test"})
    page.reload()
    show_view(page, "system")
    panel = page.locator(f".user-panel[data-name='{used}']")
    panel.wait_for()
    assert panel.locator(".remove-user").text_content() == page_text(page, "users.remove")
    choose_dots(panel, ".remove-user", own=True)
    text = page.locator(".confirm-box.confirm-warning .confirm-text")
    assert text.inner_text() == page_text(page, "users.removeConfirm", name=used) + " " + page_text(page, "users.keepGuest")


def amend_user(page, name, **changes):
    """The list of users as the server gives it, but for name's fields."""
    def handle(route):
        if route.request.method != "GET":
            route.continue_()
            return
        answer = route.fetch()
        users = [dict(u, **changes) if u["name"] == name else u for u in answer.json()]
        route.fulfill(response=answer, json=users)
    safe_route(page, "**/api/v1/users", handle)


@pytest.mark.parametrize("provider", [False, True])
def test_prepare_2fa_of_a_guest_without_a_password(page, case, after_pages, provider):
    """New one-time code… stands in place of Prepare 2FA… for a guest with
    nothing to sign in with but a code; one who signs in at a provider is
    offered both, their codes being different ones."""
    name = guest_name(after_pages)
    api_call("POST", "api/v1/users", {"name": name, "role": "guest", "one_time_code": True}, token=fresh_session())
    amend_user(page, name, has_provider=provider)
    show_view(page, "system")
    panel = page.locator(f".user-panel[data-name='{name}']")
    panel.wait_for()
    assert panel.locator(".new-code-item").count() == 1
    assert panel.locator(".make-code").count() == int(provider)


def test_an_ended_code_leaves_remove(page, case, after_pages):
    """A guest never signed in whose code has ended has no invitation left to
    revoke: the entry is Remove."""
    name = guest_name(after_pages)
    api_call("POST", "api/v1/users", {"name": name, "role": "guest", "one_time_code": True}, token=fresh_session())
    amend_user(page, name, setup_code_expires_at="2000-01-01T00:00:00Z")
    show_view(page, "system")
    panel = page.locator(f".user-panel[data-name='{name}']")
    panel.wait_for()
    assert panel.locator(".remove-user").text_content() == page_text(page, "users.remove")


def test_an_unknown_zone_is_the_servers_to_judge(page, case, after_pages):
    """A time zone the browser does not know holds nothing back: the dates go
    to the server."""
    key, _ = make_apartment(case, after_pages, "z", "Far")

    def far(route):
        if route.request.method != "GET":
            route.continue_()
            return
        real = route.fetch()
        route.fulfill(response=real, json=[dict(a, time_zone="Nowhere/Unknown") if a["key"] == key else a for a in real.json()])

    safe_route(page, "**/api/v1/apartments", far)
    sent = []
    answer(page, 201, links("made"), sent)
    form = open_form(page)
    only(form, key)
    form.locator(f".invite-apartment[data-key='{key}'] input[type=date]").nth(1).fill("2099-07-12")
    submit(form, "anna")
    page.locator(".invite-card").wait_for()
    assert sent[0]["apartments"][0]["ends_local"] == "2099-07-12T11:00"


def test_a_scoped_maker_invites_into_its_own_apartment(new_context, guard, watch, case, after_pages):
    """A guest whose role holds guests is offered its own current apartment
    alone, without apartments, and invites into it."""
    key, _ = make_apartment(case, after_pages, "s", "Stay")
    room = next(r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") if r.get("room_uid"))
    api_call("PUT", f"api/v1/apartments/{key}/rooms/{room['room_uid']}")  # an apartment without a room is not in me.scope
    make_apartment(case, after_pages, "t", "Elsewhere")
    role, maker, password = "host-" + own_id()[:8], guest_name(after_pages), "quiet-harbour-attempt"
    after_pages(lambda: remove_role(role))  # after its user: the removals run in the order made
    api_call("POST", "api/v1/roles", {"key": role, "name": "Host", "capabilities": ["read", "setpoint", "lock", "preferences", "notifications", "guests", "units.read"], "guest": True})
    api_call("POST", "api/v1/users", {"name": maker, "role": role, "password": password})
    api_call("POST", f"api/v1/apartments/{key}/users/{maker}/stays", {"starts_local": "2000-01-01T00:00"})
    session = api_call("POST", "api/v1/login", {"user": maker, "password": password, "label": "ui-test"})["token"]
    page = own_page(new_context, guard, watch, token=session, ready="scoped")
    name = guest_name(after_pages)
    open_form(page)
    form = page.locator("form.user-invite")
    form.locator(".invite-apartment").first.wait_for()
    keys = [r.get_attribute("data-key") for r in form.locator(".invite-apartment").all()]
    assert keys == [key], f"its own apartment alone: {keys}"
    assert form.locator(".invite-apartment input[type=checkbox]").is_checked(), "the only one is chosen"
    assert form.locator("#invite-role").input_value() == "guest"
    form.locator("input[type=date]").nth(0).fill("2099-07-12")  # within its own stay, which has a start
    submit(form, name)
    page.locator(".invite-card").wait_for()
    assert api_call("GET", "api/v1/users/" + name)["guest_role"]


@pytest.mark.parametrize("scheme", ["light", "dark"])
def test_five_apartments_with_long_names(page, case, after_pages, scheme):
    """The form and the card with five apartments and long names stay within
    the window."""
    page.emulate_media(color_scheme=scheme)
    keys = [make_apartment(case, after_pages, "f%d" % i, f"{LONG} {i}")[0] for i in range(5)]
    form = open_form(page)
    only(form, *keys)
    assert scroll_width(page) <= case.width
    shots = os.environ.get("UI_TEST_SHOTS")
    if shots:
        form.screenshot(path=f"{shots}/form-{case.width}-{case.lang}-{scheme}.png")
    answer(page, 201, links("made"))
    submit(form, "a-very-long-login-name-of-a-guest.with.parts@example.invalid")
    card = page.locator(".invite-card")
    card.wait_for()
    assert scroll_width(page) <= case.width
    if shots:
        card.screenshot(path=f"{shots}/card-{case.width}-{case.lang}-{scheme}.png")
        card.locator(".invite-bare").click()
        card.screenshot(path=f"{shots}/bare-{case.width}-{case.lang}-{scheme}.png")
