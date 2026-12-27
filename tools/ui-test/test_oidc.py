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
import json
from urllib.parse import urlsplit

import pytest

from conftest import URL, api_call
from helpers import (back_at_page, card_dots, safe_route, OPERATOR_PASSWORD, OWNER_PASSWORD, answer_ask, choose_dots, dots_button, frames, named_buttons, proofs_of, released, remove_user, scaled_ms,
                     show_view, scroll_width, undo, wait_held, wait_rooms, wait_until, sign_in, OIDC_CLIENT_ID, OIDC_SECRET, own_page, DIALOG_OPEN, ASK_OPEN)


@pytest.mark.fresh_session
def test_sign_in_through_a_provider(page, case, new_context, provider, after_pages):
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
        card_dots(page, "sys-providers", "#provider-add")
        form = page.locator("#provider-new form")
        form.locator("[name=key]").fill(key)
        form.locator("[name=name]").fill("Fake " + case.lang)
        form.locator("[name=issuer]").fill(provider.issuer)
        form.locator("[name=client_id]").fill(OIDC_CLIENT_ID)
        form.locator("[name=client_secret]").fill(OIDC_SECRET)
        assert not form.locator("[name=auto_role]").is_visible(), "the role shows only while it creates users"
        named_buttons(page, "the provider's form")
        form.locator("button[type=submit]").click()
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.wait_for(state="visible")
        assert panel.get_attribute("open") is not None, "the provider added is open"
        assert OIDC_SECRET not in page.content(), "the secret is never shown"

        # its user's identity, in System settings → Users
        page.goto(URL)  # the providers read again for the users' panels
        wait_rooms(page)
        show_view(page, "system")
        user_panel = page.locator(f".user-panel[data-name='{user}']")
        user_panel.locator("> summary").click()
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
        after_pages(lambda: remove_user(user))
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))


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
        card_dots(page, "sys-providers", "#provider-add")
        form = page.locator("#provider-new form")
        form.locator("[name=key]").fill(key)
        form.locator("[name=name]").fill("Asked " + case.lang)
        form.locator("[name=issuer]").fill(provider.issuer)
        form.locator("[name=client_id]").fill(OIDC_CLIENT_ID)
        form.locator("[name=client_secret]").fill(OIDC_SECRET)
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
    ctx = new_context()  # not own_page: this helper has no guard or watch to give it
    try:
        other = ctx.new_page()
        other.goto(URL)
        assert wait_until(other, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        button = other.locator(f"#login-providers button[data-provider='{key}']")
        button.wait_for(state="visible")
        assert name in button.inner_text(), "the button names the provider"
        with other.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            button.click()
        wait_rooms(other)
        assert other.evaluate("state.me && state.me.user && state.me.user.name") == user, "signed in as the user"
        assert "#oidc" not in other.url, "the code is gone from the address"
    finally:
        ctx.close()


@pytest.mark.fresh_session
def test_assign_by_user_id(page, case, new_context, provider, after_pages):
    """The owner assigns the user id at the provider, which signs in at
    once (AP Oidc v1.1, Block 6). The page holds a session of the owner's,
    its password just entered (fresh_session), so that nothing is asked
    (AP KeyLife v1.3, Block 10)."""
    key = f"byid-{case.width}-{case.lang}"
    user = f"byid-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer"})
    api_call("POST", "api/v1/providers", {"key": key, "name": "By id", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    try:
        page.goto(URL)  # the providers read again for the users' panels
        wait_rooms(page)
        show_view(page, "system")
        user_panel = page.locator(f".user-panel[data-name='{user}']")
        user_panel.locator("> summary").click()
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
        choose_dots(row, ".change-identity")
        field = row.locator(".identity-change input[name=account]")
        assert field.input_value() == "a-typo", "the change starts from the user id"
        field.fill("sub-" + provider.email)
        row.locator(".identity-change button[type=submit]").click()
        assert wait_until(page, f"(document.querySelector(\".user-panel[data-name='{user}'] .user-identities li[data-id]\") || {{}}).textContent?.includes('sub-')", 5), \
            "the user id changed"
        sign_in_through(new_context, key, user, "By id")
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
        after_pages(lambda: remove_user(user))


def test_a_refused_account(new_context, case, guard, watch, provider):
    """An account the server does not know comes back to the card, which
    says so."""
    key = f"nobody-{case.width}-{case.lang}"
    api_call("POST", "api/v1/providers", {"key": key, "name": "Nobody", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    try:
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        with page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            page.locator(f"#login-providers button[data-provider='{key}']").click()
        assert wait_until(page, "!document.getElementById('login-providers-error').classList.contains('hidden')", 10), \
            "the card says why, under the providers' buttons"
        assert page.evaluate("document.getElementById('login-providers-error').textContent") == page.evaluate("t('login.oidcError.refused')"), \
            "the account is not known here"
        assert page.locator("#login-error").is_hidden(), "the password form's line stays empty"
        assert "#oidc" not in page.url, "the reason is gone from the address"
        page.context.close()
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")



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
    api_call("POST", "api/v1/providers", {"key": key, "name": "Late", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    start = f"**/api/v1/login/oidc/{key}"
    try:
        page = own_page(new_context, guard, watch)
        held = []
        # a navigation to the provider answered with no content, so that the page stays for the test's end
        safe_route(page, provider.issuer + "/**", lambda route: route.fulfill(status=204))
        safe_route(page, start, lambda route: held.append(route))
        page.goto(URL)
        page.evaluate(WATCH_NAVIGATION)
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in card"
        button = page.locator(f"#login-providers button[data-provider='{key}']")
        button.wait_for(state="visible")
        busy = f"document.querySelector(\"#login-providers button[data-provider='{key}']\").classList.contains('busy')"

        # signed in by the password meanwhile: the card closed on the same opening, the button turning still
        button.click()
        assert wait_held(page, held), "the provider's start, held"
        sign_in(page, "operator", OPERATOR_PASSWORD)  # signed in with the password, the page started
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
    api_call("POST", "api/v1/providers", {"key": key, "name": "Stays", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    try:
        page = own_page(new_context, guard, watch)
        stopped = []

        def stop(route):
            stopped.append(route.request.url)
            route.abort("aborted")  # the navigation stopped, the page left standing

        safe_route(page, provider.issuer + "/**", stop)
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
        sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)  # the test's own wait follows: who is in
        assert wait_until(page, "!!state.me && !!state.me.user && state.me.user.name === 'operator'", 10), "the password signs in"
        assert page.evaluate("state.token") == page.evaluate("localStorage.getItem('massimo.token')") and page.evaluate("state.me.token.kind") == "session", \
            "with its session the page's token"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


@pytest.mark.fresh_session
def test_link_from_my_profile(page, case, watch, provider):
    """The signed-in user links its own account in My profile (AP Oidc v1.1,
    Block 7): Link goes to the provider and back to My profile, which says
    so and lists the account with what the provider said. The page holds a
    session of the owner's, its password just entered (fresh_session), so
    that the start asks nothing (AP KeyLife v1.3, Block 9); the owner has
    no e-mail address, which this account would give it, so the
    confirmation asks for the password itself (AP Mail v1.0, Block 6)."""
    key = f"link-{case.width}-{case.lang}"
    name = "Link " + case.lang
    api_call("POST", "api/v1/providers", {"key": key, "name": name, "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    try:
        page.goto(URL)  # the providers read again
        wait_rooms(page)
        show_view(page, "profile")
        pending = []
        page.on("request", lambda r: pending.append(r.url) if "/identities/link/pending/" in r.url else None)
        button = page.locator(f"#profile-identities .profile-link-buttons button[data-provider='{key}']")
        button.wait_for(state="visible")
        assert button.inner_text() == page.evaluate(f"t('profile.link', {{name: {name!r}}})"), "Link names the provider"
        named_buttons(page, "My profile with linked accounts")
        with page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            button.click()
        # back in My profile: the account shown before it is stored
        confirm = page.locator("#profile-identities .link-confirm")
        confirm.wait_for(state="visible", timeout=scaled_ms(10))
        assert page.evaluate("MassimoParts.pages.shown()") == "me", "the personal page"
        assert page.evaluate("location.hash") == "#profile", "at My profile"
        assert provider.email in confirm.inner_text(), "the account's e-mail"
        assert page.evaluate("document.activeElement && document.activeElement.classList.contains('link-confirm-title')"), "the question has the focus"
        me = page.evaluate("state.me.user.name")
        assert not any(i["provider"] == key for i in api_call("GET", f"api/v1/users/{me}/identities")), "nothing stored yet"
        named_buttons(page, "the link's confirmation")
        assert address_of(me) == "", "no address yet"
        watch.expected.append((urlsplit(pending[0]).path, 403))  # the ask is the test's
        confirm.locator(".confirm-link").click()
        answer_ask(page, me, OWNER_PASSWORD)
        assert wait_until(page, "!document.getElementById('profile-msg').classList.contains('hidden')", 10), \
            "My profile says how it went"
        assert page.evaluate("document.getElementById('profile-msg').textContent") == page.evaluate(f"t('profile.linkDone', {{name: {name!r}}})"), \
            "the account is linked"
        assert page.url.endswith("#profile"), "the fragment is My profile's again"
        row = page.locator("#profile-identities .user-identities li[data-id]").filter(has_text=name)
        row.wait_for(state="visible")
        assert provider.email in row.inner_text(), "by its e-mail"
        assert page.evaluate("t('users.identityLastUsed')") in row.locator(".identity-details").inner_text(), "with its last sign-in"
        assert row.locator(".change-identity").count() == 0, "a user does not change its own, it links again"
        assert page.locator(f"#profile-identities .profile-link-buttons button[data-provider='{key}']").count() == 0, "no Link under the list for a linked provider"
        dots_button(row).click()
        again = row.locator(f"button.link-again[data-provider='{key}']")
        assert again.inner_text() == page.evaluate(f"t('profile.linkAgain', {{name: {name!r}}})"), "Link again, in the row's ⋯"
        assert row.locator(".menu-items button").evaluate_all("(bs) => bs.map((b) => b.className)") == ["link-again", "remove-identity"], "before Remove"
        page.keyboard.press("Escape")
        # again, cancelled: nothing stored
        with page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            choose_dots(row, ".link-again")
        confirm.wait_for(state="visible", timeout=scaled_ms(10))
        confirm.locator(".cancel-link").click()
        assert wait_until(page, "document.getElementById('profile-msg').textContent === t('profile.linkCancelled')", 5), "nothing was linked"
        assert confirm.count() == 0, "the confirmation is gone"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


def test_groups_admitted(page, new_context, case, provider, after_pages):
    """A provider that admits only some groups (AP Oidc v1.1, Block 8):
    its form shows them, and an account in none of them comes back to the
    card, which says so."""
    key = f"groups-{case.width}-{case.lang}"
    user = f"groups-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": user, "role": "viewer"})
    api_call("POST", "api/v1/providers", {"key": key, "name": "Groups", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET,
                                          "allowed_groups": ["family", "admins"]})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "subject": "sub-" + provider.email})
    try:
        page.goto(URL)
        wait_rooms(page)
        show_view(page, "system")
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.locator("> summary").click()
        assert panel.locator("[name=allowed_groups]").input_value() == "family, admins", "the groups admitted"
        assert panel.locator("[name=groups_claim]").input_value() == "groups", "the claim, by default"

        ctx = new_context()  # not own_page: a second page beside the test's `page`, which the guard follows
        other = ctx.new_page()
        other.goto(URL)
        assert wait_until(other, "document.getElementById('login-dialog').open", 5), "the sign-in card"
        with other.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
            other.locator(f"#login-providers button[data-provider='{key}']").click()
        assert wait_until(other, "!document.getElementById('login-providers-error').classList.contains('hidden')", 10), "the card says why"
        assert other.evaluate("document.getElementById('login-providers-error').textContent") == other.evaluate("t('login.oidcError.group')"), \
            "in none of the groups"
        ctx.close()
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
        after_pages(lambda: remove_user(user))


# --- unlinking an account an e-mail address stands on (AP Mail v1.0, Block 6) ---

USER_PASSWORD = "linked-pass-1"


def vouched_user(new_context, case, provider, after_pages, what, password=USER_PASSWORD):
    """A user, with password unless it is None, with two linked accounts:
    one at a provider it has signed in through, which confirmed the
    provider's e-mail as its address, and one by an e-mail no sign-in used
    yet; its name and the two providers' keys."""
    user = f"{what}-{case.width}-{case.lang}"
    keys = [f"{what}a{case.width}{case.lang}", f"{what}b{case.width}{case.lang}"]
    made = {"name": user, "role": "viewer"}
    if password:
        made["password"] = password
    after_pages(lambda: remove_user(user))
    undo(f"the user {user}", lambda: api_call("DELETE", "api/v1/users/" + user))
    api_call("POST", "api/v1/users", made)
    for n, key in enumerate(keys):
        after_pages(lambda key=key: undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}")))
        undo(f"the provider {key}", lambda key=key: api_call("DELETE", f"api/v1/providers/{key}"))
        api_call("POST", "api/v1/providers", {"key": key, "name": "Vouch " + "AB"[n], "issuer": provider.issuer,
                                              "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": keys[0], "subject": "sub-" + provider.email})
    sign_in_through(new_context, keys[0], user, "Vouch A")
    # the second bound, so that the first is not the user's last way in
    second = {"subject": "other-" + provider.email} if not password else {"email": "other@example.org"}
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": keys[1], **second})
    assert address_of(user) == provider.email, "the sign-in confirmed the provider's address"
    return user, keys


def address_of(user):
    """The user's confirmed address, as the owner reads it, "" for none."""
    return api_call("GET", "api/v1/users/" + user).get("email", "")


def account_path(base, user, key):
    """The path of the user's account at the provider key, under base."""
    got = [i["id"] for i in api_call("GET", f"api/v1/users/{user}/identities") if i["provider"] == key]
    return f"{base}/identities/{got[0]}"


def linked(page, user, key):
    """Whether the user still has an account at the provider key."""
    return any(i["provider"] == key for i in api_call("GET", f"api/v1/users/{user}/identities"))


def account_row(box, name):
    return box.locator("li[data-id]").filter(has_text=name)


def kept_of(user):
    """The user's removed address that still receives notices, "" for none."""
    return api_call("GET", "api/v1/users/" + user).get("email_kept", "")


def switch_of(box, name):
    """The switch name of the question or confirmation in box, and its label."""
    return box.locator(f"input[name={name}]"), box.locator(f"label.switch:has(input[name={name}])")


def kept_line(box):
    """A question with the address switch says what a kept address waits for."""
    line = box.locator(".kept-address-waits")
    assert line.inner_text().strip() == box.page.evaluate("t('users.keptAddressWaits')"), line.inner_text()


def unlink(row, keep=False, address=None):
    """The row's Remove, and Yes to its question. Where the account holds
    address, the question has its switch, on, which keep turns off."""
    choose_dots(row, ".remove-identity")
    box, label = switch_of(row.locator(".confirm-box"), "remove_address")
    if address is None:
        row.locator(".confirm-yes").wait_for(state="visible")
        assert box.count() == 0, "no switch where no address stands on the account"
    else:
        assert box.is_checked(), "the address goes too, unless switched off"
        assert address in label.inner_text(), f"named: {label.inner_text()}"
        kept_line(row.locator(".confirm-box"))
        if keep:
            label.click()
            assert not box.is_checked(), "switched off"
    row.locator(".confirm-yes").click()


def test_unlinking_where_an_address_goes_asks_the_password(new_context, case, watch, guard, provider, after_pages):
    """In My profile, the account no address stands on is removed as any.
    The one whose provider confirmed the address asks the password in the
    page's dialog: cancelled, the account and the address stay; the password
    given, the removal is sent once more with its proof, and both go."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "unl")
    watch.expected.append((account_path("/api/v1/me/profile", user, keys[0]), 403))  # the asks are the test's
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, user, USER_PASSWORD)
    sent = proofs_of(page, "/api/v1/me/profile/identities/", "DELETE")
    show_view(page, "profile")
    box = page.locator("#profile-identities .user-identities-box")
    vouching, other = account_row(box, "Vouch A"), account_row(box, "Vouch B")
    unlink(other)
    other.wait_for(state="detached")
    assert [proof for _, proof in sent] == [False] and page.locator("dialog.password-ask[open]").count() == 0, f"nothing asked: {sent}"
    assert not linked(page, user, keys[1]) and address_of(user) == provider.email, "removed, the address kept"

    unlink(vouching, address=provider.email)
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the dialog"
    page.locator("dialog.password-ask .form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 5), "cancelled"
    assert wait_until(page, "document.getElementById('profile-msg').textContent.includes(t('err.password_needed', {user: state.me.user.name, way: 'password'}))", 5), \
        "the refusal said"
    assert linked(page, user, keys[0]) and address_of(user) == provider.email, "cancelled: account and address stay"

    del sent[:]
    unlink(vouching, address=provider.email)
    answer_ask(page, user, USER_PASSWORD)
    vouching.wait_for(state="detached")
    assert [proof for _, proof in sent] == [False, True], f"sent once more, that one alone with the proof: {sent}"
    assert not linked(page, user, keys[0]) and address_of(user) == "" and kept_of(user) == provider.email, "account gone, address removed"


def test_unlinking_keeps_the_address_when_switched_off(new_context, case, watch, guard, provider, after_pages):
    """With the question's switch off, the account goes and the address
    stays the user's own; the password is asked all the same."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "keep")
    watch.expected.append((account_path("/api/v1/me/profile", user, keys[0]) + "?remove_address=false", 403))  # the ask is the test's
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, user, USER_PASSWORD)
    show_view(page, "profile")
    row = account_row(page.locator("#profile-identities .user-identities-box"), "Vouch A")
    unlink(row, keep=True, address=provider.email)
    answer_ask(page, user, USER_PASSWORD)
    row.wait_for(state="detached")
    assert not linked(page, user, keys[0]) and address_of(user) == provider.email and kept_of(user) == "", "the address kept"


def test_linking_in_its_place_asks_the_password(new_context, case, watch, guard, provider, after_pages):
    """Link again that brings another account at the provider takes the
    address the one before confirmed: the confirmation asks the password,
    and with it the link is stored."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "rel")
    page = own_page(new_context, guard, watch, ready="card")
    sign_in(page, user, USER_PASSWORD)
    show_view(page, "profile")
    provider.email = "new-" + provider.email
    row = account_row(page.locator("#profile-identities .user-identities-box"), "Vouch A")
    with page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
        choose_dots(row, ".link-again")
    confirm = page.locator("#profile-identities .link-confirm")
    confirm.wait_for(state="visible", timeout=scaled_ms(10))
    box, label = switch_of(confirm, "remove_address")
    assert box.is_checked() and provider.email.removeprefix("new-") in label.inner_text(), "the address before goes too, unless switched off"
    kept_line(confirm)
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    confirm.locator(".confirm-link").click()
    answer_ask(page, user, USER_PASSWORD)
    assert wait_until(page, "document.getElementById('profile-msg').textContent === t('profile.linkDone', {name: 'Vouch A'})", 10), "linked"
    confirm.wait_for(state="detached")
    subjects = [i["subject"] for i in api_call("GET", f"api/v1/users/{user}/identities") if i["provider"] == keys[0]]
    assert subjects == ["sub-" + provider.email] and address_of(user) == "", f"the other account in its place, the address gone: {subjects}"


def test_unlinking_without_a_password_says_why(new_context, case, watch, guard, provider, after_pages):
    """A user who has no password, signed in through the provider, cannot
    remove the account its address stands on: My profile says that a
    password is to be set first, and the account stays."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "npw", password=None)
    watch.expected.append((account_path("/api/v1/me/profile", user, keys[0]), 403))  # the refusal is the test's
    page = own_page(new_context, guard, watch, ready="card")
    with page.expect_navigation(url=back_at_page, timeout=scaled_ms(10)):
        page.locator(f"#login-providers button[data-provider='{keys[0]}']").click()
    wait_rooms(page)
    show_view(page, "profile")
    row = account_row(page.locator("#profile-identities .user-identities-box"), "Vouch A")
    unlink(row, address=provider.email)
    assert wait_until(page, "document.getElementById('profile-msg').textContent.includes(t('err.email_needs_password'))", 5), \
        "the refusal said"
    assert page.locator("dialog.password-ask[open]").count() == 0, "no password to ask"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    row.wait_for(state="visible")
    assert linked(page, user, keys[0]) and address_of(user) == provider.email, "account and address stay"


def test_a_managers_unlink_asks_the_password(page, new_context, case, watch, provider, after_pages):
    """In a user's panel under System settings, removing the account the
    user's address stands on asks the manager's password, and with it both
    go."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "mgr")
    watch.expected.append((account_path(f"/api/v1/users/{user}", user, keys[0]) + "?remove_address=true", 403))  # the ask is the test's
    sent = proofs_of(page, f"/api/v1/users/{user}/identities/", "DELETE")
    page.goto(URL)  # the providers and the users read again
    wait_rooms(page)
    show_view(page, "system")
    panel = page.locator(f".user-panel[data-name='{user}']")
    panel.locator("> summary").click()
    row = account_row(panel.locator(".user-identities-box"), "Vouch A")
    unlink(row, address=provider.email)
    answer_ask(page, "owner", OWNER_PASSWORD)
    row.wait_for(state="detached")
    assert [proof for _, proof in sent] == [False, True], f"sent once more, that one alone with the proof: {sent}"
    assert not linked(page, user, keys[0]) and address_of(user) == "" and kept_of(user) == provider.email, "account gone, address removed"
    show_view(page, "tiles")


@pytest.mark.fresh_session
@pytest.mark.parametrize("action,remove", [("save", False), ("delete", True)], ids=["switched-off-kept", "removed-too"])
def test_a_provider_action_asks_whether_the_addresses_go(page, new_context, case, watch, provider, after_pages, action, remove):
    """Switching off that a provider's e-mail counts and saving, and
    removing the provider, ask first, with a switch for the addresses it
    confirmed, off: kept, they stay the users' own; switched on, they are
    removed. A provider no address stands on has no switch."""
    user, keys = vouched_user(new_context, case, provider, after_pages, "pa" + action)
    page.goto(URL)  # the providers read again
    wait_rooms(page)
    show_view(page, "system")
    other = page.locator(f".provider-panel[data-key='{keys[1]}']")
    other.locator("> summary").click()
    choose_dots(other.locator("> summary"), ".remove-provider")
    other.locator(".confirm-yes").wait_for(state="visible")
    assert other.locator("input[name=remove_addresses]").count() == 0, "nothing stands on it"
    other.locator(".confirm-no").click()

    panel = page.locator(f".provider-panel[data-key='{keys[0]}']")
    panel.locator("> summary").click()
    if action == "save":
        panel.locator("label.switch:has(input[name=email_counts])").click()
        panel.locator(".provider-form button[type=submit]").click()
    else:
        choose_dots(panel.locator("> summary"), ".remove-provider")
    box, label = switch_of(panel.locator(".confirm-box"), "remove_addresses")
    label.wait_for(state="visible")
    assert not box.is_checked(), "off: the addresses stay unless asked"
    assert label.inner_text().strip() == page.evaluate("tn('providers.removeAddresses', 1)"), "one address, counted"
    kept_line(panel.locator(".confirm-box"))
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    if remove:
        label.click()
        assert box.is_checked(), "switched on"
    method = "PUT" if action == "save" else "DELETE"
    with page.expect_response(lambda r: r.request.method == method and f"/api/v1/providers/{keys[0]}" in r.url) as answered:
        panel.locator(".confirm-yes").click()
    assert answered.value.ok, answered.value.status
    wanted = ("", provider.email) if remove else (provider.email, "")
    assert (address_of(user), kept_of(user)) == wanted, "the address as the switch said"
    show_view(page, "tiles")
