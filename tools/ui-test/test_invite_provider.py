# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A provider at the password step of the sign-in by a one-time code (AP
Apartments v1.6, Block 18, D37-C, D72-A): "Sign in with <provider>" leaves for
the provider, this tab keeping the step's id in sessionStorage alone; the way
back carries the confirm code or the reason and no id; the account is shown
before it is linked; a failure offers the ways on; another tab, which keeps no
step, sends nothing. The provider is the suite's fake, and each case has a
provider and users of its own."""
import urllib.parse

import pytest

from conftest import URL, api_call
from helpers import (frames, maintenance, OIDC_CLIENT_ID, OIDC_SECRET, back_at_page, code_user, named_buttons, own_page, remove_user, safe_route, scaled_ms, scroll_width, undo,
                     wait_held, wait_until)

CODE_FORM = "#login-code-form"
STEP = "#login-second"
ROW = STEP + " button.second-provider"
STORE = "massimo-invite-step"

# records what the page writes of the step's id, since a page at the provider
# cannot be asked: the id as written, under a key of the test's own
NOTES = """(() => {
  const set = Storage.prototype.setItem;
  Storage.prototype.setItem = function (k, v) {
    if (this === sessionStorage && k === '%s') set.call(localStorage, 't.wrote', (localStorage.getItem('t.wrote') || '') + v + ';');
    return set.call(this, k, v);
  };
})()""" % STORE


class World:
    """A provider and a user with a one-time code, and a page of its own, with
    the requests of it noted."""

    def __init__(self, new_context, case, watch, guard, after_pages, provider, what):
        self.provider = provider
        self.key = f"inv-{what}-{case.width}-{case.lang}"
        self.name = "Cloud " + case.lang
        self.user = f"ip-{what}-{case.width}-{case.lang}"
        api_call("POST", "api/v1/providers", {"key": self.key, "name": self.name, "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID,
                                              "client_secret": OIDC_SECRET})
        after_pages(lambda: undo(f"the provider {self.key}", lambda: api_call("DELETE", f"api/v1/providers/{self.key}")))
        after_pages(lambda: remove_user(self.user))
        self.code = code_user(self.user, "guest")
        self.page = own_page(new_context, guard, watch, init=NOTES)
        self.sent = []
        self.page.on("request", lambda r: self.sent.append((r.url, r.post_data or "")))
        self.urls = []
        self.page.on("framenavigated", lambda f: self.urls.append(f.url) if f == self.page.main_frame else None)

    def at_password_step(self):
        """Signed in by the code, the password step shown."""
        self.page.goto(URL)
        self.page.locator("#login-dialog[open]").wait_for()
        self.page.locator("#login-ways [data-way='code']").click()
        self.page.locator("#login-code-user").fill(self.user)
        self.page.locator("#login-one-time").fill(self.code)
        self.page.locator(CODE_FORM + " button[type=submit]").click()
        self.page.locator(ROW).first.wait_for()

    def button(self):
        return self.page.locator(f"{ROW}[data-provider='{self.key}']")

    def go(self):
        with self.page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            self.button().click()

    def pending(self):
        """The id of the step the page wrote on leaving."""
        return self.page.evaluate("localStorage.getItem('t.wrote')").rstrip(";").split(";")[-1]

    def steps(self):
        """The bodies sent to POST login/second."""
        return [body for url, body in self.sent if url.endswith("/api/v1/login/second")]

    def clean(self, what=""):
        """No way back in the address, and nothing left in the tab's storage."""
        assert self.page.evaluate("location.hash") == "" and "invite-back" not in self.page.url, f"{what}: the address: {self.page.url}"
        assert self.page.evaluate(f"sessionStorage.getItem('{STORE}')") is None, f"{what}: the id is taken"


def signed_in_as(page, name):
    assert wait_until(page, f"!!state.me && !!state.me.user && state.me.user.name === '{name}'", 10), "signed in as the guest"


def test_an_account_links_at_the_password_step(new_context, case, watch, guard, after_pages, provider):
    """The row leaves for the provider with the step's id in this tab's storage
    alone; back, the account is shown and nothing stored; Link signs in."""
    w = World(new_context, case, watch, guard, after_pages, provider, "link")
    w.at_password_step()
    assert w.button().inner_text() == w.page.evaluate("(n) => t('login.with', {name: n})", w.name), "named after the provider"
    assert scroll_width(w.page) <= case.width
    named_buttons(w.page, "the password step with a provider")
    assert w.page.evaluate("sessionStorage.length") == 0, "nothing kept before leaving"

    def confirm_with_claims(route):
        response = route.fetch()
        body = response.json()
        if "account" in body:  # a name with markup, shown as text
            body["account"]["name"] = "<b>Anna</b>"
            body["step"]["invitation"] = {"by": "<i>Olga</i>", "apartments": []}
        route.fulfill(response=response, json=body)

    api_call("POST", f"api/v1/users/{w.user}/identities", {"provider": w.key, "subject": "old-sub"})
    safe_route(w.page, "**/api/v1/login/second", confirm_with_claims)
    w.go()
    w.page.locator(STEP + " .second-confirm").wait_for()
    w.clean("back")
    pending = w.pending()
    assert pending and pending not in " ".join(w.urls) and pending not in " ".join(u for u, _ in w.sent), "the id is in no address"
    title = w.page.locator(STEP + " .link-confirm-title")
    assert title.inner_text() == w.page.evaluate("([a, p, u]) => t('second.linkTitle', {account: a, provider: p, user: u})", [provider.email, w.name, w.user])
    assert w.user in title.inner_text(), "the question names the user"
    assert w.page.locator(STEP + " .link-confirm-replaces").inner_text() == w.page.evaluate("t('profile.confirm.replaces', {accounts: 'old-sub'})")
    assert "<b>Anna</b>" in w.page.locator(STEP + " dl").inner_text() and w.page.locator(STEP + " b").count() == 0, "text, never markup"
    assert w.page.locator(STEP + " .second-invited").inner_text() == w.page.evaluate("t('second.invitedBy', {name: '<i>Olga</i>'})"), "who invited stays"
    assert w.page.evaluate("document.activeElement.classList.contains('second-invited')")
    assert [i["subject"] for i in api_call("GET", f"api/v1/users/{w.user}/identities")] == ["old-sub"], "nothing stored before Link"
    assert scroll_width(w.page) <= case.width
    named_buttons(w.page, "the confirmation at the sign-in")

    # Cancel goes back to the password, the account not linked
    w.page.locator(STEP + " .second-cancel").click()
    w.page.locator("#login-code").wait_for()
    assert w.page.locator(STEP + " .second-for").inner_text() == w.page.evaluate("(u) => t('second.forUser', {user: u})", w.user), "the password names the user"
    w.go()
    w.page.locator(STEP + " .second-link").click()
    signed_in_as(w.page, w.user)
    identities = api_call("GET", f"api/v1/users/{w.user}/identities")
    assert [i["subject"] for i in identities] == ["sub-" + provider.email], identities
    assert w.page.evaluate("sessionStorage.length") == 0
    w.page.go_back()
    assert "invite-back" not in w.page.url, "no way back in the history"


def test_another_tab_sends_nothing(new_context, case, watch, guard, after_pages, provider):
    """The way back in a second context, which keeps no step: one sentence,
    no request; and a reload after the return asks nothing either."""
    w = World(new_context, case, watch, guard, after_pages, provider, "leak")
    w.at_password_step()
    ways = []
    w.page.on("response", lambda r: ways.append(r.headers.get("location", "")) if "/oidc/callback" in r.url else None)
    w.go()
    w.page.locator(STEP + " .second-confirm").wait_for()
    assert len(ways) == 1 and "#invite-back=" in ways[0], ways
    other = own_page(new_context, guard, watch)
    seen = []
    other.on("request", lambda r: seen.append(r.url))
    other.goto(ways[0])
    other.locator("#login-dialog[open]").wait_for()
    said = other.locator("#login-code-error")
    said.wait_for(state="visible")
    assert said.inner_text() == other.evaluate("t('login.providerLost')")
    assert other.evaluate("location.hash") == ""
    assert not [u for u in seen if "/api/v1/login/second" in u], f"nothing sent: {seen}"

    # on a page that runs, the same
    other.evaluate("(h) => { location.hash = h; }", ways[0].split("#", 1)[1])
    assert wait_until(other, "location.hash === ''", 5)
    assert not [u for u in seen if "/api/v1/login/second" in u]

    before = len(w.steps())
    w.page.reload()
    w.page.locator("#login-dialog[open]").wait_for()
    w.page.locator("#login-user").wait_for()
    w.clean("a reload")
    assert len(w.steps()) == before and w.page.locator("#login-second").count() == 0, "a reload asks for no step"


def test_back_at_the_provider_goes_on(new_context, case, watch, guard, after_pages, provider):
    """Back at the provider: the step is read again. A step that is gone says
    so, and that the code was not spent."""
    w = World(new_context, case, watch, guard, after_pages, provider, "back")
    w.at_password_step()
    safe_route(w.page, provider.issuer + "/**", lambda route: route.fulfill(status=200, content_type="text/html", body="<p>the provider</p>"))
    with w.page.expect_navigation(url=lambda u: u.startswith(provider.issuer), timeout=scaled_ms(10)):
        w.button().click()
    w.page.go_back()
    assert w.pending(), "kept on leaving"  # read on the page's own origin
    w.page.locator(ROW).first.wait_for()
    assert wait_until(w.page, "!!document.querySelector('#login-code')", 5), "the password step again"
    w.clean("back")
    assert any('"resume":true' in b for b in w.steps()), w.steps()

    # the step gone meanwhile
    watch.expected.append(("/api/v1/login/second", 401))
    with w.page.expect_navigation(url=lambda u: u.startswith(provider.issuer), timeout=scaled_ms(10)):
        w.button().click()
    safe_route(w.page, "**/api/v1/login/second", lambda route: route.fulfill(status=401, content_type="application/json",
                                                                             body='{"error": "x", "code": "2fa_not_started"}'))
    w.page.go_back()
    said = w.page.locator("#login-code-error")
    said.wait_for(state="visible", timeout=scaled_ms(10))
    assert said.inner_text() == w.page.evaluate("t('login.providerGone')")
    w.clean("a gone step")


def deny(route):
    """The provider's page that sends the browser back refused."""
    q = dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(route.request.url).query))
    route.fulfill(status=302, headers={"Location": q["redirect_uri"] + "?" + urllib.parse.urlencode({"error": "access_denied", "state": q["state"]})})


def test_a_refusal_offers_the_ways_on(new_context, case, watch, guard, after_pages, provider):
    """A refusal brings the step back with its reason, Retry, a password and a
    new code."""
    w = World(new_context, case, watch, guard, after_pages, provider, "deny")
    w.at_password_step()
    routed = safe_route(w.page, provider.issuer + "/authorize**", deny)
    w.go()
    said = w.page.locator(STEP + " .second-why-failed")
    said.wait_for()
    w.clean("refused")
    assert said.inner_text() == w.page.evaluate("t('login.oidcError.denied')")
    named = w.page.evaluate("(n) => t('login.with', {name: n})", w.name)
    assert w.button().inner_text() == named, "refused before the provider is looked up: by its name"
    assert w.page.evaluate("document.activeElement.classList.contains('second-why-failed')")
    assert scroll_width(w.page) <= case.width
    named_buttons(w.page, "the failed way back")

    w.page.locator(STEP + " .second-password").click()
    w.page.locator("#login-code").wait_for()
    w.go()
    said.wait_for()
    w.page.unroute(provider.issuer + "/authorize**", routed)
    w.button().click()
    w.page.locator(STEP + " .second-confirm").wait_for(timeout=scaled_ms(10))
    w.page.locator(STEP + " .second-cancel").click()
    safe_route(w.page, provider.issuer + "/authorize**", deny)
    w.go()
    said.wait_for()
    w.page.locator(STEP + " .second-codes").click()
    w.page.locator(STEP + " .new-code-value").wait_for()


def test_an_account_taken_meanwhile_brings_the_step_back(new_context, case, watch, guard, after_pages, provider):
    """An account another user got between the confirmation and Link is said at
    the password step, read again."""
    w = World(new_context, case, watch, guard, after_pages, provider, "taken")
    other = f"ip-other-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": other, "role": "viewer"})
    after_pages(lambda: remove_user(other))
    w.at_password_step()
    w.go()
    w.page.locator(STEP + " .second-confirm").wait_for()
    api_call("POST", f"api/v1/users/{other}/identities", {"provider": w.key, "subject": "sub-" + provider.email})
    watch.expected.append(("/api/v1/login/second", 409))
    w.page.locator(STEP + " .second-link").click()
    said = w.page.locator(STEP + " .second-why-failed")
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('second.providerTaken')")
    assert w.button().inner_text() == w.page.evaluate("t('second.retry')"), "the one provider, the one that failed"
    assert api_call("GET", f"api/v1/users/{w.user}/identities") == []
    w.go()
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('second.providerTaken')"), "and on the way back"


@pytest.mark.parametrize("how", ["blocked", "app"])
def test_no_rows_where_the_page_cannot_come_back(new_context, case, watch, guard, after_pages, provider, how):
    """A browser that keeps nothing says so in place of the rows; in the app,
    whose way back ends in the browser, there are none."""
    w = World(new_context, case, watch, guard, after_pages, provider, how)
    if how == "blocked":
        w.page.add_init_script("Object.defineProperty(window, 'sessionStorage', {get() { throw new DOMException('blocked', 'SecurityError'); }});")
    else:
        w.page = own_page(new_context, guard, watch, app={"can": False}, bridge_token=None)
    page = w.page
    page.goto(URL)
    page.locator("#login-dialog[open]").wait_for()
    page.locator("#login-ways [data-way='code']").click()
    page.locator("#login-code-user").fill(w.user)
    page.locator("#login-one-time").fill(w.code)
    page.locator(CODE_FORM + " button[type=submit]").click()
    page.locator("#login-code-again").wait_for()
    assert page.locator(ROW).count() == 0
    note = page.locator(STEP + " .second-no-provider")
    if how == "blocked":
        assert note.inner_text() == page.evaluate("t('second.providerStorage')")
    else:
        assert note.count() == 0
        in_app = page.locator(STEP + " .second-in-app")
        assert in_app.inner_text() == page.evaluate("(n) => t('second.providerInApp', {names: n})", w.name)


def test_the_way_back_waits_for_no_later_load(new_context, case, watch, guard, after_pages, provider):
    """An id kept is taken at the next load, whatever that load shows."""
    w = World(new_context, case, watch, guard, after_pages, provider, "kept")
    watch.expected.append(("/api/v1/login/second", 401))
    w.page.goto(URL)
    w.page.locator("#login-dialog[open]").wait_for()
    w.page.evaluate(f"sessionStorage.setItem('{STORE}', 'nothing-of-that-kind')")
    w.page.reload()
    said = w.page.locator("#login-code-error")
    said.wait_for(state="visible")
    assert said.inner_text() == w.page.evaluate("t('login.providerGone')")
    assert w.page.evaluate("sessionStorage.length") == 0
    w.page.reload()
    w.page.locator("#login-user").wait_for()
    assert w.page.locator("#login-code-error").inner_text() == ""


def bogus(route):
    """The provider's page that sends the browser back with a code it never
    gave."""
    q = dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(route.request.url).query))
    route.fulfill(status=302, headers={"Location": q["redirect_uri"] + "?" + urllib.parse.urlencode({"code": "bogus", "state": q["state"]})})


def test_several_providers_and_their_failures(new_context, case, watch, guard, after_pages, provider):
    """Two providers, a row each and no Retry; an account outside the admitted
    groups and a code the provider does not take are said in plain words; a
    provider switched off meanwhile leaves the other under its own name."""
    w = World(new_context, case, watch, guard, after_pages, provider, "many")
    second = f"inv-two-{case.width}-{case.lang}"
    api_call("POST", "api/v1/providers", {"key": second, "name": "Second", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID,
                                          "client_secret": OIDC_SECRET, "allowed_groups": ["family"]})
    after_pages(lambda: undo(f"the provider {second}", lambda: api_call("DELETE", f"api/v1/providers/{second}")))
    w.at_password_step()
    rows = w.page.locator(ROW)
    assert rows.count() == 2
    other = w.page.locator(f"{ROW}[data-provider='{second}']")
    named = w.page.evaluate("t('login.with', {name: 'Second'})")
    assert other.inner_text() == named
    with w.page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
        other.click()
    said = w.page.locator(STEP + " .second-why-failed")
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('login.oidcError.group')")
    assert other.inner_text() == named and rows.count() == 2, "rows by name, no Retry"

    safe_route(w.page, provider.issuer + "/authorize**", bogus)
    api_call("PUT", f"api/v1/providers/{second}", {"enabled": False})
    w.go()
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('second.providerFailed')")
    assert w.button().inner_text() == w.page.evaluate("(n) => t('login.with', {name: n})", w.name), "not known to be the one that failed"


def test_the_id_kept_goes_with_the_step(new_context, case, watch, guard, after_pages, provider):
    """An id kept goes at Back, at the sign-in and at a sign-out; an invitation
    opened in the tab wins over it, and nothing is asked of the step."""
    w = World(new_context, case, watch, guard, after_pages, provider, "goes")
    keep = f"sessionStorage.setItem('{STORE}', 'left-over')"
    kept = f"sessionStorage.getItem('{STORE}')"

    w.at_password_step()
    w.page.evaluate(keep)
    w.page.locator(STEP + " .second-cancel").click()
    assert wait_until(w.page, kept + " === null", 5), "at Back"

    w.page.locator("#login-code-form button[type=submit]").click()
    w.page.locator(ROW).first.wait_for()
    w.page.evaluate(keep)
    w.page.locator(STEP + " .second-codes").click()
    w.page.locator(STEP + " .new-code-kept").click()
    signed_in_as(w.page, w.user)
    assert w.page.evaluate(kept) is None, "at the sign-in"
    w.page.evaluate(keep)
    w.page.evaluate("() => { logout(); }")
    w.page.locator("#login-dialog[open]").wait_for()
    assert wait_until(w.page, kept + " === null", 5), "at the sign-out"

    # a link of an invitation, in a tab that keeps a step
    before = len(w.steps())
    w.page.evaluate(keep)
    w.page.goto("about:blank")
    w.page.goto(URL + "#invite=abcde-fghij&user=somebody")
    w.page.locator("#login-code-user").wait_for()
    assert w.page.locator("#login-code-user").input_value() == "somebody" and w.page.locator("#login-one-time").input_value() == "abcde-fghij"
    w.clean("an invitation")
    assert len(w.steps()) == before and w.page.locator(STEP).count() == 0, "the invitation wins"

    # and one for a guest who signs in by password
    w.page.evaluate(keep)
    w.page.goto("about:blank")
    w.page.goto(URL + "#user=somebody")
    w.page.locator("#login-user").wait_for()
    assert w.page.locator("#login-user").input_value() == "somebody"
    w.clean("a password guest's link")
    assert len(w.steps()) == before and w.page.locator(STEP).count() == 0, "it wins too"


def refusing(page, status, when):
    """login/second answered with status where when(body) holds; the route, to
    take away."""
    def answer(route):
        if when(route.request.post_data_json):
            route.fulfill(status=status, content_type="application/json", body='{"error": "not now"}')
        else:
            route.continue_()
    return safe_route(page, "**/api/v1/login/second", answer)


def test_a_step_left_does_not_come_back_after_the_mode(new_context, case, watch, guard, after_pages, provider):
    """A step read again after a load and then left with Back is not asked
    for by the load at the maintenance mode's end."""
    w = World(new_context, case, watch, guard, after_pages, provider, "left")
    w.at_password_step()
    safe_route(w.page, provider.issuer + "/**", lambda route: route.fulfill(status=200, content_type="text/html", body="<p>the provider</p>"))
    with w.page.expect_navigation(url=lambda u: u.startswith(provider.issuer), timeout=scaled_ms(10)):
        w.button().click()
    w.page.go_back()
    w.page.locator("#login-code").wait_for()
    w.page.locator(STEP + " .second-cancel").click()
    w.page.locator("#login-code-user").wait_for()
    before = len(w.steps())
    w.page.locator("#login-code-user").fill(w.user)
    w.page.locator("#login-one-time").fill(w.code)
    maintenance("on", "-user", "owner")
    try:
        w.page.locator(CODE_FORM + " button[type=submit]").click()
        w.page.locator("#maintenance-form").wait_for(timeout=scaled_ms(25))
        w.page.evaluate("() => { window.notLoadedAnew = true; }")
    finally:
        maintenance("off")
    assert wait_until(w.page, "!window.notLoadedAnew && !!document.querySelector('#login-dialog[open] #login-ways')", 25), "the sign-in card, loaded anew"
    frames(w.page)
    assert w.page.evaluate(f"sessionStorage.getItem('{STORE}')") is None, "no id stored again"
    assert len(w.steps()) == before and w.page.locator("#login-code").count() == 0, "the step is not asked for"


def test_a_passing_failure_keeps_the_step(new_context, case, watch, guard, after_pages, provider):
    """A server failing at the way back, or where a page is shown again from the
    back-forward cache, offers Retry, and the step goes on. A forged code with
    a kept step links nothing."""
    w = World(new_context, case, watch, guard, after_pages, provider, "again")
    watch.expected += [("/api/v1/login/second", 503), ("/api/v1/login/second", 404)]
    w.at_password_step()
    routed = refusing(w.page, 503, lambda body: "confirm" in body)
    w.go()
    retry = w.page.locator("#login-return-retry")
    retry.wait_for()
    w.clean("a 503")
    w.page.unroute("**/api/v1/login/second", routed)
    retry.click()
    w.page.locator(STEP + " .second-confirm").wait_for()
    w.page.locator(STEP + " .second-cancel").click()
    w.page.locator("#login-code").wait_for()

    # shown again from the back-forward cache, the id still kept
    routed = refusing(w.page, 503, lambda body: body.get("resume"))
    w.page.evaluate(f"sessionStorage.setItem('{STORE}', '{w.pending()}')")
    w.page.evaluate("() => { window.dispatchEvent(new PageTransitionEvent('pageshow', {persisted: true})); }")
    again = w.page.locator(STEP + " .second-read-again")
    again.wait_for()
    assert w.page.evaluate("document.activeElement.classList.contains('second-why-failed')"), "why has the focus"
    w.clean("pageshow")
    w.page.unroute("**/api/v1/login/second", routed)
    again.click()
    w.page.locator("#login-code").wait_for()

    # a forged code, in the tab that keeps the step
    safe_route(w.page, provider.issuer + "/**", lambda route: route.fulfill(status=200, content_type="text/html", body="<p>the provider</p>"))
    with w.page.expect_navigation(url=lambda u: u.startswith(provider.issuer), timeout=scaled_ms(10)):
        w.button().click()
    w.page.goto(URL + "#invite-back=forged")
    said = w.page.locator(STEP + " .second-why-failed")
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('second.providerExpired')")
    assert w.page.locator(STEP + " .second-link").count() == 0
    assert api_call("GET", f"api/v1/users/{w.user}/identities") == []


def test_an_account_taken_at_the_set_up_of_a_factor(new_context, case, watch, guard, after_pages, provider):
    """identity_taken from the set-up form that follows Link brings the
    password step back. The set-up is answered by the test: a real one would
    mark a capability for every test of the server."""
    w = World(new_context, case, watch, guard, after_pages, provider, "setup")
    watch.expected.append(("/api/v1/login/second", 409))
    w.at_password_step()

    def answer(route):
        body = route.request.post_data_json
        if body.get("link"):
            route.fulfill(status=200, content_type="application/json", json={
                "second": "enrol", "pending": body["pending"], "expires_at": "2099-01-01T00:00:00Z", "secret": "AAAA BBBB",
                "uri": "otpauth://totp/x", "qr": "data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg'/>"})
        elif body.get("code"):
            route.fulfill(status=409, content_type="application/json", json={"error": "taken", "code": "identity_taken"})
        else:
            route.continue_()

    safe_route(w.page, "**/api/v1/login/second", answer)
    w.go()
    w.page.locator(STEP + " .second-link").click()
    w.page.locator("#login-code").fill("123456")
    w.page.locator(STEP + " button[type=submit]").click()
    said = w.page.locator(STEP + " .second-why-failed")
    said.wait_for()
    assert said.inner_text() == w.page.evaluate("t('second.providerTaken')")
    assert w.button().count() == 1


def test_an_invitation_on_the_page_drops_the_step_kept_for_retry(new_context, case, watch, guard, after_pages, provider):
    """After a failed return, an invitation opened on the running page takes
    Retry away with the step it would read."""
    w = World(new_context, case, watch, guard, after_pages, provider, "drop")
    watch.expected.append(("/api/v1/login/second", 503))
    w.at_password_step()
    refusing(w.page, 503, lambda body: "confirm" in body)
    w.go()
    retry = w.page.locator("#login-return-retry")
    retry.wait_for()
    w.page.evaluate("() => { location.hash = '#invite=abcde-fghij&user=somebody'; }")
    assert wait_until(w.page, "document.getElementById('login-code-user').value === 'somebody'", 5)
    assert retry.count() == 0, "no way back into the other user's step"
