# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The sign-in through an OpenID Connect provider (AP Oidc v1.0,
Block 4), against a provider the test serves on loopback, which the
server allows over http there: the owner adds the provider in System
settings → Sign-in providers and assigns an e-mail to a user in System
settings → Users; signed out, the card shows the provider's button,
which goes to the provider and back signed in as that user, the identity
then bound. Each case has a provider and a user of its own, removed at
the end."""
import base64
import hashlib
import json
import secrets
import threading
import time
import urllib.parse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

from conftest import URL, api_call
from helpers import OPERATOR_PASSWORD, OWNER_PASSWORD, answer_ask, cleanup, frames, named_buttons, proofs_of, released, show_view, undo, wait_held, wait_until

CLIENT_ID = "massimo-ui-test"
SECRET = "ui-test-secret"


class FakeProvider:
    """A provider that signs in whoever comes, as the e-mail it was
    given, verified: discovery, an authorization endpoint that sends the
    browser straight back with a code, a token endpoint that answers the
    code with an id_token once the client and the PKCE verifier match."""

    def __init__(self, email):
        self.email = email
        self.grants = {}
        provider = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def answer(self, status, body, headers=()):
                data = json.dumps(body).encode()
                self.send_response(status)
                for k, v in headers:
                    self.send_header(k, v)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_GET(self):
                url = urllib.parse.urlsplit(self.path)
                if url.path == "/.well-known/openid-configuration":
                    self.answer(200, {"issuer": provider.issuer, "authorization_endpoint": provider.issuer + "/authorize",
                                      "token_endpoint": provider.issuer + "/token"})
                    return
                if url.path == "/authorize":
                    q = dict(urllib.parse.parse_qsl(url.query))
                    code = secrets.token_urlsafe(16)
                    provider.grants[code] = q
                    back = q["redirect_uri"] + "?" + urllib.parse.urlencode({"code": code, "state": q["state"]})
                    self.send_response(302)
                    self.send_header("Location", back)
                    self.end_headers()
                    return
                self.answer(404, {})

            def do_POST(self):
                form = dict(urllib.parse.parse_qsl(self.rfile.read(int(self.headers["Content-Length"])).decode()))
                auth = self.headers.get("Authorization", "")
                ok_client = auth == "Basic " + base64.b64encode(f"{CLIENT_ID}:{SECRET}".encode()).decode()
                q = provider.grants.pop(form.get("code", ""), None)
                challenge = base64.urlsafe_b64encode(hashlib.sha256(form.get("code_verifier", "").encode()).digest()).rstrip(b"=").decode()
                if not ok_client or not q or q["code_challenge"] != challenge or q["redirect_uri"] != form.get("redirect_uri"):
                    self.answer(400, {"error": "invalid_grant"})
                    return
                claims = {"iss": provider.issuer, "aud": CLIENT_ID, "sub": "sub-" + provider.email, "exp": int(time.time()) + 300,
                          "nonce": q["nonce"], "email": provider.email, "email_verified": True}
                payload = base64.urlsafe_b64encode(json.dumps(claims).encode()).rstrip(b"=").decode()
                self.answer(200, {"access_token": "at", "token_type": "Bearer", "id_token": "eyJhbGciOiJSUzI1NiJ9." + payload + ".c2ln"})

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.issuer = f"http://127.0.0.1:{self.server.server_address[1]}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def close(self):
        self.server.shutdown()


def back_at_page(url):
    """Whether a navigation is the page's again, back from the provider
    (the callback is a redirect, which the browser does not stop at)."""
    return url.startswith(URL.rstrip("/") + "/") and "/api/" not in url


@pytest.fixture
def provider(case):
    email = f"oidc-{case.width}-{case.lang}@example.com"
    p = FakeProvider(email)
    yield p
    p.close()


@pytest.mark.fresh_session
def test_sign_in_through_a_provider(page, case, new_context, provider):
    """The owner adds the provider and assigns the e-mail; signed out,
    its button signs the user in through it. The page holds a session of
    the owner's, its password just entered (fresh_session), so that
    nothing is asked (AP KeyLife v1.3, Block 10)."""
    key = f"fake-{case.width}-{case.lang}"
    user = f"oidc-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer"})
    try:
        show_view(page, "system")
        card = page.locator("#sys-providers")
        assert card.is_visible(), "the owner sees System settings → Sign-in providers"
        assert page.locator("#providers-callback").inner_text() == URL.rstrip("/") + "/api/v1/login/oidc/callback", \
            "the redirect URI to register"
        page.locator("#provider-add").click()
        form = page.locator("#provider-new form")
        form.locator("[name=key]").fill(key)
        form.locator("[name=name]").fill("Fake " + case.lang)
        form.locator("[name=issuer]").fill(provider.issuer)
        form.locator("[name=client_id]").fill(CLIENT_ID)
        form.locator("[name=client_secret]").fill(SECRET)
        assert not form.locator("[name=auto_role]").is_visible(), "the role shows only while it creates users"
        named_buttons(page, "the provider's form")
        form.locator("button[type=submit]").click()
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.wait_for(state="visible")
        assert panel.get_attribute("open") is not None, "the provider added is open"
        assert SECRET not in page.content(), "the secret is never shown"

        # its user's identity, in System settings → Users
        page.goto(URL)  # the providers read again for the users' panels
        page.wait_for_selector(".room", timeout=10000)
        show_view(page, "system")
        user_panel = page.locator(f".user-panel[data-name='{user}']")
        user_panel.locator("summary").click()
        box = user_panel.locator(".user-identities-box")
        box.wait_for(state="visible")
        box.locator("select[name=provider]").select_option(key)
        box.locator("input[name=account]").fill(provider.email.upper())
        box.locator(".add-identity").click()
        assert wait_until(page, f"!!document.querySelector(\".user-panel[data-name='{user}'] .user-identities li[data-id]\")", 5), \
            "the identity is listed"
        row = page.locator(f".user-panel[data-name='{user}'] .user-identities li[data-id]")
        assert provider.email in row.inner_text(), "by its e-mail, lower case"

        # signed out: the card's button, the provider, back signed in
        sign_in_through(new_context, key, user, "Fake " + case.lang)
        identities = api_call("GET", f"api/v1/users/{user}/identities")
        assert len(identities) == 1 and identities[0]["bound"], f"the identity is bound: {identities}"
    finally:
        cleanup(lambda: undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}")),
                lambda: api_call("DELETE", f"api/v1/users/{user}"))


def test_a_provider_added_is_asked(page, case, watch, provider):
    """With the suite's key, a provider added in System settings →
    Sign-in providers' form is a new way in, which the server asks the
    owner's password for (AP KeyLife v1.3, Block 10): Save opens the
    page's dialog, naming the owner; the password given, the POST is sent
    once more, that one alone with the proof, and the provider is added,
    its panel shown. The test removes the provider."""
    key = f"asked-{case.width}-{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    watch.expected.append(("/api/v1/providers", 403))  # the ask is the test's
    posts = proofs_of(page, "/api/v1/providers", "POST")
    try:
        show_view(page, "system")
        page.locator("#provider-add").click()
        form = page.locator("#provider-new form")
        form.locator("[name=key]").fill(key)
        form.locator("[name=name]").fill("Asked " + case.lang)
        form.locator("[name=issuer]").fill(provider.issuer)
        form.locator("[name=client_id]").fill(CLIENT_ID)
        form.locator("[name=client_secret]").fill(SECRET)
        form.locator("button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        page.locator(f".provider-panel[data-key='{key}']").wait_for(state="visible")
        sent = [proof for body, proof in posts if body and body.get("key") == key]
        assert sent == [False, True], f"the POST sent once more, that one alone with the proof: {sent}"
        assert any(p["key"] == key for p in api_call("GET", "api/v1/providers")), "the provider is added"
    finally:
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def sign_in_through(new_context, key, user, name):
    """Signed out: the card's button, the provider, back signed in as
    the user."""
    ctx = new_context()
    try:
        other = ctx.new_page()
        other.set_default_timeout(5000)
        other.goto(URL)
        assert wait_until(other, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        button = other.locator(f"#login-providers button[data-provider='{key}']")
        button.wait_for(state="visible")
        assert name in button.inner_text(), "the button names the provider"
        with other.expect_navigation(url=back_at_page, timeout=10000):
            button.click()
        other.wait_for_selector(".room", timeout=10000)
        assert other.evaluate("state.me && state.me.user && state.me.user.name") == user, "signed in as the user"
        assert "#oidc" not in other.url, "the code is gone from the address"
    finally:
        ctx.close()


@pytest.mark.fresh_session
def test_assign_by_user_id(page, case, new_context, provider):
    """The owner assigns the user id at the provider, which signs in at
    once (AP Oidc v1.1, Block 6). The page holds a session of the owner's,
    its password just entered (fresh_session), so that nothing is asked
    (AP KeyLife v1.3, Block 10)."""
    key = f"byid-{case.width}-{case.lang}"
    user = f"byid-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer"})
    api_call("POST", "api/v1/providers", {"key": key, "name": "By id", "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET})
    try:
        page.goto(URL)  # the providers read again for the users' panels
        page.wait_for_selector(".room", timeout=10000)
        show_view(page, "system")
        user_panel = page.locator(f".user-panel[data-name='{user}']")
        user_panel.locator("summary").click()
        box = user_panel.locator(".user-identities-box")
        box.wait_for(state="visible")
        box.locator("select[name=provider]").select_option(key)
        box.locator("select[name=kind]").select_option("subject")
        assert box.locator(f"label[for='user-identity-account-{user}']").inner_text() == page.evaluate("t('users.identitySubject')"), \
            "the field asks for the user id"
        box.locator("input[name=account]").fill("a-typo")
        box.locator(".add-identity").click()
        assert wait_until(page, f"!!document.querySelector(\".user-panel[data-name='{user}'] .user-identities li[data-id]\")", 5), \
            "the identity is listed"
        row = page.locator(f".user-panel[data-name='{user}'] .user-identities li[data-id]")
        assert "a-typo" in row.inner_text(), "by its user id"
        # changed, while no sign-in used it
        row.locator(".change-identity").click()
        field = row.locator(".identity-change input[name=account]")
        assert field.input_value() == "a-typo", "the change starts from the user id"
        field.fill("sub-" + provider.email)
        row.locator(".identity-change button[type=submit]").click()
        assert wait_until(page, f"(document.querySelector(\".user-panel[data-name='{user}'] .user-identities li[data-id]\") || {{}}).textContent?.includes('sub-')", 5), \
            "the user id changed"
        sign_in_through(new_context, key, user, "By id")
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
        api_call("DELETE", f"api/v1/users/{user}")


def test_a_refused_account(new_context, case, guard, provider):
    """An account the server does not know comes back to the card, which
    says so."""
    key = f"nobody-{case.width}-{case.lang}"
    api_call("POST", "api/v1/providers", {"key": key, "name": "Nobody", "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET})
    try:
        ctx = new_context()
        page = ctx.new_page()
        page.set_default_timeout(5000)
        page.goto(URL)
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        with page.expect_navigation(url=back_at_page, timeout=10000):
            page.locator(f"#login-providers button[data-provider='{key}']").click()
        assert wait_until(page, "!document.getElementById('login-providers-error').classList.contains('hidden')", 10), \
            "the card says why, under the providers' buttons"
        assert page.evaluate("document.getElementById('login-providers-error').textContent") == page.evaluate("t('login.oidcError.refused')"), \
            "the account is not known here"
        assert page.locator("#login-error").is_hidden(), "the password form's line stays empty"
        assert "#oidc" not in page.url, "the reason is gone from the address"
        ctx.close()
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


DIALOG_OPEN = "document.getElementById('login-dialog').open"
# every navigation the page starts, as the Navigation API tells it at once, also one to another origin
WATCH_NAVIGATION = "() => { window.__navigated = []; navigation.addEventListener('navigate', (e) => window.__navigated.push(e.destination.url)); }"


def test_a_late_provider_start_stays_on_the_page(new_context, case, guard, watch, provider):
    """A provider's start held while the password signs in: let go then,
    it leaves the page signed in where it is and starts no navigation to
    the provider; on the running page a start held while the card is
    closed and opened anew, its button ready there meanwhile, starts none
    either, and a refusal so held is said nowhere in the new opening; and
    a start held while the page signs out behind the card starts none
    (AP AccessEnds, Block 1). Fails on the page before: the late start
    left the signed-in page for the provider's."""
    key = f"late-{case.width}-{case.lang}"
    api_call("POST", "api/v1/providers", {"key": key, "name": "Late", "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET})
    start = f"**/api/v1/login/oidc/{key}"
    try:
        page = new_context().new_page()
        guard.page = page
        page.set_default_timeout(5000)
        page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
        held = []
        # a navigation to the provider answered with no content, so that the page stays for the test's end
        page.route(provider.issuer + "/**", lambda route: route.fulfill(status=204))
        page.route(start, lambda route: held.append(route))
        page.goto(URL)
        page.evaluate(WATCH_NAVIGATION)
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in card"
        button = page.locator(f"#login-providers button[data-provider='{key}']")
        button.wait_for(state="visible")
        busy = f"document.querySelector(\"#login-providers button[data-provider='{key}']\").classList.contains('busy')"

        # signed in by the password meanwhile: the card closed on the same opening, the button turning still
        button.click()
        assert wait_held(page, held), "the provider's start, held"
        page.locator("#login-user").fill("operator")
        page.locator("#login-password").fill(OPERATOR_PASSWORD)
        page.locator("#login-form button[type=submit]").click()
        page.wait_for_selector(".room", timeout=10000)
        assert wait_until(page, "state.eventsOpen", 10), "signed in with the password, the page started"
        released(page, held.pop())
        assert wait_until(page, f"!({busy})", 5), "the start answered"
        assert page.evaluate("window.__navigated") == [], "no navigation to the provider"
        assert page.evaluate("state.me && state.me.user && state.me.user.name") == "operator", "the page stays, signed in"

        # the card closed and opened anew: an answer and a refusal of the old opening's start
        for answer in ("start", "refusal"):
            page.evaluate("() => { askLogin(); }")
            assert wait_until(page, DIALOG_OPEN, 5), f"{answer}: the sign-in opens on the running page"
            button.wait_for(state="visible")
            button.click()
            assert wait_held(page, held), f"{answer}: a start held"
            page.evaluate("() => { document.getElementById('login-dialog').close(); }")
            # the dialog's close event, which ends its opening, comes in a task of its own
            assert wait_until(page, f"!({DIALOG_OPEN}) && loginPromise === null", 5), f"{answer}: the card left, its opening ended"
            page.evaluate("() => { askLogin(); }")
            assert wait_until(page, DIALOG_OPEN, 5), f"{answer}: the card opened anew"
            frames(page)
            assert button.evaluate("(b) => !b.disabled && !b.classList.contains('busy')"), f"{answer}: the button ready in the new opening"
            if answer == "start":
                released(page, held.pop())
            else:
                released(page, held.pop(), status=502, content_type="application/json", body=json.dumps({"error": "the provider did not answer"}))
            frames(page)
            assert page.evaluate("window.__navigated") == [], f"{answer}: no navigation to the provider"
            assert page.locator("#login-providers-error").is_hidden(), f"{answer}: nothing said in the new opening"
            page.evaluate("() => { document.getElementById('login-dialog').close(); }")
            assert wait_until(page, f"!({DIALOG_OPEN}) && loginPromise === null", 5), f"{answer}: the card left"

        # signed out behind the card, the same opening open
        page.evaluate("() => { askLogin(); }")
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens on the running page"
        button.wait_for(state="visible")
        button.click()
        assert wait_held(page, held), "a start held"
        page.evaluate("() => { logout(); }")  # not awaited: its start waits for the card
        assert wait_until(page, "state.token === null && state.me === null", 5), "signed out behind the card"
        released(page, held.pop())
        assert wait_until(page, f"!({busy})", 5), "the start answered"
        assert page.evaluate("window.__navigated") == [], "no navigation to the provider after the sign-out"
        page.unroute(start)
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


def test_a_provider_page_that_keeps_the_page_leaves_the_card_open(new_context, case, guard, watch, provider):
    """A provider's start whose navigation is stopped, as Stop or Esc stops
    it while the provider is slow, leaving this page standing: the card
    stays the same opening, and the password then signs in there. Fails
    where the provider's start took the opening: the password's session
    was ended unseen, no token, no line."""
    key = f"stays-{case.width}-{case.lang}"
    api_call("POST", "api/v1/providers", {"key": key, "name": "Stays", "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET})
    try:
        page = new_context().new_page()
        guard.page = page
        page.set_default_timeout(5000)
        page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
        stopped = []

        def stop(route):
            stopped.append(route.request.url)
            route.abort("aborted")  # the navigation stopped, the page left standing

        page.route(provider.issuer + "/**", stop)
        page.goto(URL)
        page.evaluate(WATCH_NAVIGATION)
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in card"
        button = page.locator(f"#login-providers button[data-provider='{key}']")
        button.wait_for(state="visible")
        button.click()
        assert wait_held(page, stopped, 10), "the provider's page asked for, and stopped"
        assert page.evaluate("window.__navigated.length") == 1, "one navigation"
        assert wait_until(page, f"!document.querySelector(\"#login-providers button[data-provider='{key}']\").classList.contains('busy')", 5), \
            "the start ended"
        frames(page)
        assert page.evaluate(DIALOG_OPEN), "the page stays, the card open"
        page.locator("#login-user").fill("operator")
        page.locator("#login-password").fill(OPERATOR_PASSWORD)
        page.locator("#login-form button[type=submit]").click()
        assert wait_until(page, "!!state.me && !!state.me.user && state.me.user.name === 'operator'", 10), "the password signs in"
        assert page.evaluate("state.token") == page.evaluate("localStorage.getItem('massimo.token')") and page.evaluate("state.me.token.kind") == "session", \
            "with its session the page's token"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


@pytest.mark.fresh_session
def test_link_from_my_profile(page, case, provider):
    """The signed-in user links its own account in My profile (AP Oidc v1.1,
    Block 7): Link goes to the provider and back to My profile, which says
    so and lists the account with what the provider said. The page holds a
    session of the owner's, its password just entered (fresh_session), so
    that nothing is asked (AP KeyLife v1.3, Block 9)."""
    key = f"link-{case.width}-{case.lang}"
    name = "Link " + case.lang
    api_call("POST", "api/v1/providers", {"key": key, "name": name, "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET})
    try:
        page.goto(URL)  # the providers read again
        page.wait_for_selector(".room", timeout=10000)
        show_view(page, "profile")
        button = page.locator(f"#profile-identities button[data-provider='{key}']")
        button.wait_for(state="visible")
        assert button.inner_text() == page.evaluate(f"t('profile.link', {{name: {name!r}}})"), "Link names the provider"
        named_buttons(page, "My profile with linked accounts")
        with page.expect_navigation(url=back_at_page, timeout=10000):
            button.click()
        # back in My profile: the account shown before it is stored
        confirm = page.locator("#profile-identities .link-confirm")
        confirm.wait_for(state="visible", timeout=10000)
        assert page.evaluate("MassimoParts.pages.shown()") == "me", "the personal page"
        assert page.evaluate("location.hash") == "#profile", "at My profile"
        assert provider.email in confirm.inner_text(), "the account's e-mail"
        assert page.evaluate("document.activeElement && document.activeElement.classList.contains('link-confirm-title')"), "the question has the focus"
        me = page.evaluate("state.me.user.name")
        assert not any(i["provider"] == key for i in api_call("GET", f"api/v1/users/{me}/identities")), "nothing stored yet"
        named_buttons(page, "the link's confirmation")
        confirm.locator(".confirm-link").click()
        assert wait_until(page, "!document.getElementById('profile-msg').classList.contains('hidden')", 10), \
            "My profile says how it went"
        assert page.evaluate("document.getElementById('profile-msg').textContent") == page.evaluate(f"t('profile.linkDone', {{name: {name!r}}})"), \
            "the account is linked"
        assert page.url.endswith("#profile"), "the fragment is My profile's again"
        row = page.locator("#profile-identities .user-identities li[data-id]").filter(has_text=name)
        row.wait_for(state="visible")
        assert provider.email in row.inner_text(), "by its e-mail"
        assert page.evaluate("t('users.identityLastUsed')") in row.locator(".identity-details").inner_text(), "with its last sign-in"
        assert row.locator(".change-identity").is_hidden(), "a user does not change its own, it links again"
        again = page.locator(f"#profile-identities button[data-provider='{key}']")
        assert again.inner_text() == page.evaluate(f"t('profile.linkAgain', {{name: {name!r}}})"), "Link again"
        # again, cancelled: nothing stored
        with page.expect_navigation(url=back_at_page, timeout=10000):
            again.click()
        confirm.wait_for(state="visible", timeout=10000)
        confirm.locator(".cancel-link").click()
        assert wait_until(page, "document.getElementById('profile-msg').textContent === t('profile.linkCancelled')", 5), "nothing was linked"
        assert confirm.count() == 0, "the confirmation is gone"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


def test_groups_admitted(page, new_context, case, provider):
    """A provider that admits only some groups (AP Oidc v1.1, Block 8):
    its form shows them, and an account in none of them comes back to the
    card, which says so."""
    key = f"groups-{case.width}-{case.lang}"
    user = f"groups-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer"})
    api_call("POST", "api/v1/providers", {"key": key, "name": "Groups", "issuer": provider.issuer, "client_id": CLIENT_ID, "client_secret": SECRET,
                                          "allowed_groups": ["family", "admins"]})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "subject": "sub-" + provider.email})
    try:
        page.goto(URL)
        page.wait_for_selector(".room", timeout=10000)
        show_view(page, "system")
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.locator("summary").click()
        assert panel.locator("[name=allowed_groups]").input_value() == "family, admins", "the groups admitted"
        assert panel.locator("[name=groups_claim]").input_value() == "groups", "the claim, by default"

        ctx = new_context()
        other = ctx.new_page()
        other.set_default_timeout(5000)
        other.goto(URL)
        assert wait_until(other, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        with other.expect_navigation(url=back_at_page, timeout=10000):
            other.locator(f"#login-providers button[data-provider='{key}']").click()
        assert wait_until(other, "!document.getElementById('login-providers-error').classList.contains('hidden')", 10), "the card says why"
        assert other.evaluate("document.getElementById('login-providers-error').textContent") == other.evaluate("t('login.oidcError.group')"), \
            "in none of the groups"
        ctx.close()
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
        api_call("DELETE", f"api/v1/users/{user}")
