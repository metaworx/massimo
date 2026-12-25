# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A browser takes its session to the home address (AP ServerTrust, Block
14, D46-B, D52-A): the link "Open at home address" carries the session's
handover token and the user's name after the # (header.js homeLink), and
the page it opens reads them away, has the box check the token, asks
"Continue as <name>?" where the box would take it (else it says why not,
with a title of its own; AP ServerTrust, Block 20), and on Continue alone
exchanges the token (login.js takeHandover, ui/src/signin/Handover.tsx).

The suite's server is on the loopback in plain HTTP, where no exchange is
taken (server/handover_api.go, which Go's tests hold), so the check and the
exchange are stubbed, the exchange's answer a real session of a user of the
suite."""
import datetime
import json
import urllib.error
import urllib.parse

import pytest

from conftest import CUBE, URL, api_call, fresh_session, token_user
from helpers import (OPERATOR_PASSWORD, answered, apartment_tile, make_apartment, own_id, own_page, remove_user, safe_route, settled, show_view, sign_in,
                     wait_held, wait_until)

HOME = "https://box.example.invalid:62910/"
ITEM = "#cube-problems .problems-list .server-item"
ASK = "#handover-ask dialog[open]"
EXCHANGE = "**/api/v1/login/handover"
CHECK = "**/api/v1/login/handover/check"
DISCARD = "**/api/v1/login/handover/discard"
ISSUE = "**/api/v1/me/handover"
ME = "**/api/v1/me"
SAID = "#login-providers-error"
LAN = {"link": "", "qr": "", "addresses": [], "lan": [HOME], "proxy_lan": []}
TOKEN_KEPT = "JSON.parse(localStorage.getItem('massimo.handover') || 'null')"


def a_session():
    """A new session of the token's user, as the exchange answers it, and
    the user's name."""
    name = token_user()
    return {"token": fresh_session(), "user": {"name": name}}, name


def answered_with(page, session, sent, fail=0):
    """The exchange answered with session, its bodies noted in sent; the
    first fail requests get no answer."""
    def answer(route):
        sent.append(route.request.post_data_json)
        if len(sent) <= fail:
            return route.abort("aborted")
        route.fulfill(status=200, content_type="application/json", body=json.dumps(session))
    safe_route(page, EXCHANGE, answer)


def alive(token):
    """Whether the server still takes a session."""
    try:
        api_call("GET", "api/v1/me", token=token)
        return True
    except urllib.error.HTTPError as e:
        assert e.code == 401, e
        return False


def checks(page, status=204, code=None):
    """The check of the link's token answered, its bodies noted in the list
    returned: 204, the exchange would take it; a refusal with code; or, with
    status None, no answer at all."""
    sent = []

    def answer(route):
        sent.append(route.request.post_data_json)
        if status is None:
            return route.abort("aborted")
        if status == 204:
            return route.fulfill(status=204)
        route.fulfill(status=status, content_type="application/json", body=json.dumps({"error": "refused", "code": code}))
    safe_route(page, CHECK, answer)
    return sent


def opened(new_context, guard, watch, token=False):
    """A page of its own, not loaded yet, with token as its own, whose link's
    token the box's check takes (checks answers otherwise)."""
    page = own_page(new_context, guard, watch, token=token)
    checks(page)
    return page


def discards(page):
    """The discard answered, its bodies noted in the list returned."""
    sent = []

    def answer(route):
        sent.append(route.request.post_data_json)
        route.fulfill(status=204)
    safe_route(page, DISCARD, answer)
    return sent


def link(user):
    return URL + "#handover=abc123&user=" + urllib.parse.quote(user)


def dialog_title(page, user):
    return page.evaluate("(u) => t('handover.title', { name: u })", user)


def refused_title(page):
    """The dialog's title once it says a refusal, which names no user."""
    title = page.evaluate("t('handover.refused')")
    assert title and title != "handover.refused", "the page has the words"
    return title


@pytest.mark.fresh_session
def test_link_carries_token_on_the_click_alone(page, case, watch):
    """The page holds its session's handover token once it knows an address
    at home; no request and no link carries it before the click, which opens
    a new tab with the token and the user's name after the #; the old page
    keeps both its session and the token, and takes a new one at the server's
    next answer."""
    name = page.evaluate("state.me.user.name")
    answer = {"link": "", "qr": "", "addresses": [], "lan": [HOME], "proxy_lan": []}
    safe_route(page, "**/api/v1/app-link", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(answer)))
    page.evaluate("() => { window.__opened = []; window.open = (...a) => { window.__opened.push(a); return null; }; }")
    requests = []
    page.on("request", lambda r: requests.append(r.url))
    try:
        page.evaluate("serverReached(false); serverReached(true)")  # the address read anew, as once back
        assert wait_until(page, TOKEN_KEPT + " !== null", 5), "a token at once"
        token = page.evaluate(TOKEN_KEPT + ".token")
        session = page.evaluate("state.token")
        watch.expected.append(("/healthz", 503))  # the server gone is the test's
        safe_route(page, "**/healthz", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "gone"}'))
        page.evaluate("checkVersion()")
        assert wait_until(page, "document.querySelector('.pile').dataset.server === 'down'", 5), "gone"
        assert page.evaluate("window.__opened") == [] and not [u for u in requests if token in u or u.startswith(HOME)], "nothing sent without a click"
        page.evaluate("window.scrollTo({top: 0, behavior: 'instant'})")
        page.locator("#cube-problems .problems-sum").click()
        page.locator(ITEM).click()
        url, target, features = page.evaluate("window.__opened[0]")
        assert (target, features) == ("_blank", "noopener,noreferrer"), "a new tab without a hold"
        assert url == f"{HOME}#handover={token}&user={name}", "the token and the name after the #"
        assert page.evaluate("state.token") == session and page.evaluate(TOKEN_KEPT + ".token") == token, "the old page keeps both"
        page.unroute("**/healthz")
        page.evaluate("checkVersion()")  # the server answers again: a new token, the link having carried the old one
        assert wait_until(page, TOKEN_KEPT + ".token !== " + json.dumps(token), 5), "a new token after an attempt"
    finally:
        page.unroute("**/healthz")
        page.unroute("**/api/v1/app-link")
        page.evaluate("checkVersion()")
        show_view(page, "tiles")


def test_the_new_page_asks_before_the_exchange(new_context, case, watch, guard):
    """The link's fragment is read away before anything else starts, and the
    page has the box check the token and asks "Continue as <name>?" with
    nothing exchanged; Cancel discards the token, exchanges nothing and shows
    the sign-in."""
    page = opened(new_context, guard, watch)
    sent, discarded, checked = [], discards(page), checks(page)
    answered_with(page, {}, sent)
    page.goto(link("operator"))
    page.locator(ASK).wait_for()
    assert checked == [{"token": "abc123"}] and not sent, "checked before the question, nothing exchanged"
    assert page.evaluate("location.hash") == "" and "abc123" not in page.url, "the fragment is gone"
    assert page.locator(ASK + " h3").inner_text() == dialog_title(page, "operator")
    assert page.evaluate("handedOver") is None
    page.locator(ASK + " .handover-cancel").click()
    page.locator("#login-dialog[open]").wait_for()
    assert wait_held(page, discarded), "the token discarded"
    assert discarded == [{"token": "abc123"}] and not sent, "nothing exchanged"


def test_continue_takes_the_session(new_context, case, watch, guard):
    """Continue exchanges the token and the page is signed in as the user,
    the session this browser had ended."""
    had = fresh_session()
    made, name = a_session()
    page = opened(new_context, guard, watch, token=had)
    sent, discarded = [], discards(page)
    answered_with(page, made, sent)
    page.goto(link(name))
    page.locator(ASK).wait_for()
    assert not sent, "asked first, also with a session"
    page.locator(ASK + " .handover-continue").click()
    page.locator(ASK).wait_for(state="hidden")
    assert wait_until(page, "state.me && state.me.user && state.me.user.name === " + json.dumps(name), 10), "signed in"
    assert page.evaluate("state.token") == made["token"] and sent == [{"token": "abc123"}]
    assert wait_until(page, "localStorage.getItem('massimo.token') === " + json.dumps(made["token"]), 5)
    assert settled(page, lambda: alive(had), lambda up: not up)[0], "the session it replaced is ended"
    assert not discarded, "a token taken is not discarded"


def test_another_name_is_ended(new_context, case, watch, guard):
    """Where the server answers another user than the link says, the new
    session is ended, and the dialog says the handover no longer works."""
    made, _ = a_session()
    page = opened(new_context, guard, watch)
    sent = []
    answered_with(page, made, sent)
    page.goto(link("guest"))
    page.locator(ASK).wait_for()
    page.locator(ASK + " .handover-continue").click()
    said = page.locator(ASK + " .handover-error")
    said.filter(has_text=page.evaluate("t('err.handover_gone')")).wait_for()
    assert page.locator(ASK + " h3").inner_text() == refused_title(page), "not under the question's title"
    assert page.locator(ASK + " .handover-continue").count() == 0, "nothing to try again"
    assert settled(page, lambda: alive(made["token"]), lambda up: not up)[0], "the session of the other name is ended"
    page.locator(ASK + " .handover-close").click()
    page.locator("#login-dialog[open]").wait_for()
    assert page.evaluate("localStorage.getItem('massimo.token')") is None


def test_a_gone_token_shows_the_sign_in(new_context, case, watch, guard):
    """A token replaced, used or ended: the dialog says so, and the sign-in
    follows."""
    page = opened(new_context, guard, watch)
    watch.expected.append(("/api/v1/login/handover", 401))
    safe_route(page, EXCHANGE, lambda route: route.fulfill(
        status=401, content_type="application/json", body='{"error": "gone", "code": "handover_gone"}'))
    page.goto(link("operator"))
    page.locator(ASK).wait_for()
    page.locator(ASK + " .handover-continue").click()
    page.locator(ASK + " .handover-error").filter(has_text=page.evaluate("t('err.handover_gone')")).wait_for()
    assert page.locator(ASK + " h3").inner_text() == refused_title(page), "not under the question's title"
    page.locator(ASK + " .handover-close").click()
    page.locator("#login-dialog[open]").wait_for()


@pytest.mark.parametrize("status, code, discard", [
    (401, "handover_gone", False),
    (403, "handover_not_home", False),
    (429, "address_locked_out", True),
])
def test_a_refused_link_is_not_asked_about(new_context, case, watch, guard, status, code, discard):
    """A link the box's check refuses asks nothing: the dialog says why, with
    a title of its own, and Close leads to the sign-in. Nothing is exchanged,
    and the token is discarded only where the box might still take it."""
    page = opened(new_context, guard, watch)
    sent, discarded = [], discards(page)
    answered_with(page, {}, sent)
    checks(page, status, code)
    watch.expected.append(("/api/v1/login/handover/check", status))
    page.goto(link("operator"))
    page.locator(ASK).wait_for()
    assert page.locator(ASK + " h3").inner_text() == refused_title(page)
    said = page.locator(ASK + " .handover-error").inner_text()
    assert said == page.evaluate("(k) => t(k)", "err." + code), "why"
    assert page.locator(ASK + " .handover-continue").count() == 0 and page.locator(ASK + " .handover-cancel").count() == 0, "no question"
    page.locator(ASK + " .handover-close").click()
    page.locator("#login-dialog[open]").wait_for()
    if discard:
        assert wait_held(page, discarded) and discarded == [{"token": "abc123"}]
    else:
        answered(page)
        assert not discarded, "nothing to discard"
    assert not sent, "nothing exchanged"


def test_a_check_without_an_answer_asks(new_context, case, watch, guard):
    """A check that got no answer says nothing of the link: the question is
    asked, and the exchange has the last word."""
    made, name = a_session()
    page = opened(new_context, guard, watch)
    sent = []
    answered_with(page, made, sent)
    checked = checks(page, None)
    page.goto(link(name))
    page.locator(ASK).wait_for()
    assert checked and page.locator(ASK + " h3").inner_text() == dialog_title(page, name)
    page.locator(ASK + " .handover-continue").click()
    page.locator(ASK).wait_for(state="hidden")
    assert wait_until(page, "state.me && state.me.user && state.me.user.name === " + json.dumps(name), 10), "signed in"


def test_a_time_out_may_be_tried_again(new_context, case, watch, guard):
    """An exchange without an answer is said in the dialog, which stays, the
    token good for another try."""
    made, name = a_session()
    page = opened(new_context, guard, watch)
    sent = []
    answered_with(page, made, sent, fail=1)
    page.goto(link(name))
    page.locator(ASK).wait_for()
    page.locator(ASK + " .handover-continue").click()
    assert wait_until(page, "document.querySelector('.handover-error').textContent !== ''", 5), "said in the dialog"
    page.locator(ASK + " .handover-continue").click()
    page.locator(ASK).wait_for(state="hidden")
    assert wait_until(page, "state.me && state.me.user && state.me.user.name === " + json.dumps(name), 10)
    assert sent == [{"token": "abc123"}] * 2


def test_cancel_after_no_answer_discards(new_context, case, watch, guard):
    """Cancel after a try without an answer discards the token too."""
    page = opened(new_context, guard, watch)
    sent, discarded = [], discards(page)
    answered_with(page, {}, sent, fail=1)
    page.goto(link("operator"))
    page.locator(ASK).wait_for()
    page.locator(ASK + " .handover-continue").click()
    assert wait_until(page, "document.querySelector('.handover-error').textContent !== ''", 5), "said in the dialog"
    page.locator(ASK + " .handover-cancel").click()
    page.locator("#login-dialog[open]").wait_for()
    assert wait_held(page, discarded) and discarded == [{"token": "abc123"}]


@pytest.mark.fresh_session
def test_an_older_answer_replaces_nothing(page, case, watch):
    """An answer that ends no later than the token kept for the session is
    one the box has replaced since, another tab's: it is not stored. A
    password the page sets drops the token, which the box has emptied."""
    answer = {}
    asked = []

    def issue(route):
        asked.append(route.request.url)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))

    def keep(token, hours):
        ends = datetime.datetime.now(datetime.UTC) + datetime.timedelta(hours=hours)
        answer.update(token=token, expires_at=ends.isoformat())
        before = len(asked)
        page.evaluate("homeLink()")  # a link has carried the token kept: a new one is asked for
        page.evaluate("keepHandover()")
        assert wait_held(page, asked, n=before + 1), "asked for"
        answered(page)
        return page.evaluate(TOKEN_KEPT + ".token")

    safe_route(page, ISSUE, issue)
    safe_route(page, "**/api/v1/app-link", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(LAN)))
    safe_route(page, "**/api/v1/users/someone", lambda route: route.fulfill(status=200, content_type="application/json", body="{}"))
    answer.update(token="aa", expires_at=(datetime.datetime.now(datetime.UTC) + datetime.timedelta(hours=4)).isoformat())
    try:
        page.evaluate("serverReached(false); serverReached(true)")
        assert wait_until(page, TOKEN_KEPT + " !== null", 5), "a token"
        assert keep("bb", 3) == "aa", "an earlier end is stored over nothing"
        assert keep("cc", 5) == "cc", "a later end replaces"
        answer.update(token="dd", expires_at=(datetime.datetime.now(datetime.UTC) + datetime.timedelta(hours=4)).isoformat())
        page.evaluate("apiRequest('PUT', 'api/v1/users/someone', { record: 'r' })")
        assert page.evaluate("readStored('massimo.handover')") is None or page.evaluate(TOKEN_KEPT + ".token") == "dd", "dropped"
    finally:
        page.unroute("**/api/v1/app-link")


def refused_with(page, code):
    """GET /api/v1/me refused 401 with code, for as long as the route stands:
    the box's answer to a session its exchange took over at the home address
    (session_moved) or to one that merely ended (token_wrong). The tokens it
    saw, as a list of the Authorization headers."""
    seen = []

    def answer(route):
        seen.append(route.request.headers.get("authorization"))
        route.fulfill(status=401, content_type="application/json", body=json.dumps({"error": "wrong", "code": code}))
    safe_route(page, ME, answer)
    return seen


def card_dismissed(page):
    """Waits until the page has met the card's closing: the dialog's close
    event comes a frame after its close, and until the page hears it the
    sign-in stands as asked (login.js, askLogin returns the promise of the
    one running), so that a read refused before then opens no card. The
    dismissal takes the class signed-out off the body."""
    assert wait_until(page, "!document.body.classList.contains('signed-out')", 5), "the page met the card's closing"


def asked_again(page):
    """A read of who is in, which is refused and so opens the sign-in; its
    refusal is the page's to meet, not the test's."""
    page.evaluate("() => { api('GET', 'api/v1/me').catch(() => {}); }")


def test_a_moved_session_says_so_once(new_context, case, watch, guard):
    """The old page, whose session an exchange took over at the home address
    (the box answers its token 401 session_moved), drops the token and opens
    the sign-in with the words that say so, in the page's language, under
    the card's providers' line; the card opened again says nothing of it,
    and a refusal of a token the page no longer holds opens no second one
    (AP ServerTrust, Block 17, D63-A)."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    held = page.evaluate("state.token")
    watch.expected.append(("/api/v1/me", 401))
    seen = refused_with(page, "session_moved")
    asked_again(page)
    page.locator("#login-dialog[open]").wait_for()
    said = page.locator(SAID)
    said.wait_for()
    moved = page.evaluate("t('err.session_moved')")
    assert moved and moved != "err.session_moved", "the page has the words"
    assert said.inner_text() == moved, "said on the card"
    assert page.evaluate("state.token") is None and page.evaluate("localStorage.getItem('massimo.token')") is None, "the token dropped"
    assert seen == ["Bearer " + held], "the refusal was of the page's own token"
    # said once: the card dismissed and opened anew, by a plain 401, says nothing
    page.evaluate("document.getElementById('login-dialog').close()")
    page.locator("#login-dialog[open]").wait_for(state="hidden")
    card_dismissed(page)
    page.unroute(ME)
    refused_with(page, "token_wrong")
    asked_again(page)
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator(SAID).is_hidden() and page.locator(SAID).inner_text() == "", "nothing said again"
    page.unroute(ME)


def test_an_ended_session_says_nothing_of_a_move(new_context, case, watch, guard):
    """A session that merely ended (the box answers token_wrong) opens the
    sign-in as before, with no line about a handover; and a session_moved of
    a request that carried another token than the page holds now drops
    nothing and says nothing (it is an earlier sign-in's)."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    watch.expected.append(("/api/v1/me", 401))
    refused_with(page, "token_wrong")
    asked_again(page)
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator(SAID).is_hidden() and page.locator(SAID).inner_text() == "", "no word of a move"
    assert page.evaluate("state.token") is None, "the token dropped"
    page.unroute(ME)
    # a request sent with a token that is not the page's: its refusal is no sign-out
    sign_in(page, "operator", OPERATOR_PASSWORD)
    now = page.evaluate("state.token")
    refused_with(page, "session_moved")
    page.evaluate("() => { apiRequest('GET', 'api/v1/me', undefined, { token: 'an-earlier-token' }).catch((e) => { window.__earlier = e.sentWith; }); }")
    assert wait_until(page, "window.__earlier === 'an-earlier-token'", 5), "refused"
    assert page.evaluate("state.token") == now and not page.locator("#login-dialog[open]").count(), "the page keeps its session and shows no card"
    page.unroute(ME)


@pytest.mark.parametrize("way", ["read", "raw read", "write"])
def test_a_moved_session_says_so_by_every_request(new_context, case, watch, guard, way):
    """The words are said once however the refused request was made: a read
    by api(), a read by apiRaw() (a file's download), and a write, which is
    not sent again and fails as not sent (notSent) with the card opened."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    pattern, call = {
        "read": (ME, "api('GET', 'api/v1/me')"),
        "raw read": (ME, "apiRaw('GET', 'api/v1/me')"),
        "write": (ISSUE, "api('POST', 'api/v1/me/handover', {})"),
    }[way]
    watch.expected.append((pattern.replace("**", ""), 401))
    watch.expected.append(("/api/v1/me", 401))  # the plain refusal that follows
    seen = []

    def answer(route):
        seen.append(route.request.headers.get("authorization"))
        route.fulfill(status=401, content_type="application/json", body='{"error": "wrong", "code": "session_moved"}')
    held = page.evaluate("state.token")
    safe_route(page, pattern, answer)
    page.evaluate("() => { " + call + ".catch(() => {}); }")
    page.locator("#login-dialog[open]").wait_for()
    page.locator(SAID).wait_for()
    assert page.locator(SAID).inner_text() == page.evaluate("t('err.session_moved')"), "said on the card"
    assert page.evaluate("state.token") is None, "the token dropped"
    assert seen and set(seen) == {"Bearer " + held}, "the refusal was of the page's own token"
    # said once: a card dismissed and opened again says nothing
    page.evaluate("document.getElementById('login-dialog').close()")
    page.locator("#login-dialog[open]").wait_for(state="hidden")
    card_dismissed(page)
    page.unroute(pattern)
    refused_with(page, "token_wrong")
    asked_again(page)
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator(SAID).is_hidden(), "nothing said again"
    page.unroute(ME)


def test_a_guest_takes_its_session_home(new_context, case, watch, guard, after_pages):
    """A guest's page reads where the box is at home and holds a handover
    token as anyone's does (AP Apartments v1.5, D67-C): while the server is
    gone its pile offers Open at home address, the page at home asks
    "Continue as <name>?" and shows the guest's apartment, and the old page's
    sign-in card says that the session was taken over."""
    key, uid = make_apartment(case, after_pages)
    room = next(r["room_uid"] for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") if r.get("room_uid"))
    api_call("PUT", f"api/v1/apartments/{key}/rooms/{room}")
    name, password = "gst-" + own_id()[:12], "quiet-harbour-attempt"
    api_call("POST", "api/v1/users", {"name": name, "role": "guest", "password": password})
    after_pages(lambda: remove_user(name))
    api_call("POST", f"api/v1/apartments/{key}/users/{name}/stays", {"ends_local": "2099-07-19T11:00"})  # from now on
    # the session the stubbed exchange answers, had first: the page's own sign-in stores the password anew, which api/v1/login does not take
    made = api_call("POST", "api/v1/login", {"user": name, "password": password, "label": "ui-test"})["token"]
    old = own_page(new_context, guard, watch)
    old.goto(URL)
    sign_in(old, name, password, wait="scoped")
    safe_route(old, "**/api/v1/app-link", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(LAN)))
    old.evaluate("() => { window.__opened = []; window.open = (...a) => { window.__opened.push(a); return null; }; }")
    old.evaluate("serverReached(false); serverReached(true)")  # the address read anew, as once back
    assert wait_until(old, TOKEN_KEPT + " !== null", 5), "the guest's session has a token"
    token = old.evaluate(TOKEN_KEPT + ".token")
    watch.expected.append(("/healthz", 503))  # the server gone is the test's
    safe_route(old, "**/healthz", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "gone"}'))
    old.evaluate("checkVersion()")
    assert wait_until(old, "document.querySelector('.pile').dataset.server === 'down'", 5), "gone"
    old.evaluate("window.scrollTo({top: 0, behavior: 'instant'})")
    old.locator("#cube-problems .problems-sum").click()
    old.locator(ITEM).click()
    url = old.evaluate("window.__opened[0][0]")
    assert url == f"{HOME}#handover={token}&user={name}", "the guest's token and name after the #"
    # the page at home, the server's own in the home address's place
    page = opened(new_context, guard, watch)
    sent, checked = [], checks(page)
    answered_with(page, {"token": made, "user": {"name": name}}, sent)
    page.goto(URL + url[len(HOME):])
    page.locator(ASK).wait_for()
    assert page.locator(ASK + " h3").inner_text() == dialog_title(page, name)
    page.locator(ASK + " .handover-continue").click()
    page.locator(ASK).wait_for(state="hidden")
    assert wait_until(page, f"state.apt && state.apt.uid === {uid!r} && state.roomsOf === 'apt:' + state.apt.uid", 15), "the guest is in its apartment"
    apartment_tile(page, room).wait_for()
    assert checked == sent == [{"token": token}]
    # the old page, once the server answers again, learns that its session was taken over
    old.unroute("**/healthz")
    old.evaluate("checkVersion()")
    watch.expected.append(("/api/v1/me", 401))
    refused_with(old, "session_moved")
    asked_again(old)
    old.locator("#login-dialog[open]").wait_for()
    old.locator(SAID).wait_for()
    assert old.locator(SAID).inner_text() == old.evaluate("t('err.session_moved')"), "said on the card"
    assert old.evaluate("state.token") is None, "the token dropped"
