# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page's calls on the signed-in user's own account go to
/api/v1/me/profile/…, none to /api/v1/users/{name}/… (AP Apartments v1.5,
Block 10, part 10c; docs/api-v1.md, "Your own profile"): My profile (its
record, sessions and keys, identities and their link, second factor), the
unlock's factor set-up and the sign-in's password change, by the upgrade of a
password of version 1, in My profile and in the dialog of the first password.
System settings → Users, which calls on other users' names too, keeps
/users/{name} for another's name and moves the signed-in user's own panel.
Each test reads what the page sent from page.requests, the requests the page
really made."""
import re
from urllib.parse import urlsplit

from conftest import api_call, fresh_session, keys_only_page
from helpers import (FACTOR_PASSWORD, back_at_page, factor_user, password_user, OIDC_CLIENT_ID, OIDC_SECRET, choose_dots, open_fold, own_page, remove_user, show_view, sign_in, stub_for_life, toast_says,
                     totp_code, wait_until)

PROFILE = "/api/v1/me/profile"


def calls_of(page, name):
    """What the page has sent on the account of name, as (method, path) pairs: the paths under /me/profile, with that prefix cut off
    ("" for the record itself), and the paths under /users/{name}, in the case it was sent (the server compares names in lower case)."""
    mine, users = [], []
    below = re.compile(r"/api/v1/users/" + re.escape(name) + r"(/.*)?", re.IGNORECASE)
    for method, url in page.requests:
        path = urlsplit(url).path
        if path == PROFILE or path.startswith(PROFILE + "/"):
            mine.append((method, path[len(PROFILE):]))
        elif below.fullmatch(path):
            users.append((method, path))
    return mine, users


def sent(page, name, *wanted):
    """Asserts that the page sent every (method, regular expression of the path under /me/profile) of wanted, and nothing on name's
    account under /users."""
    mine, users = calls_of(page, name)
    for method, tail in wanted:
        assert any(m == method and re.fullmatch(tail, p) for m, p in mine), f"no {method} {PROFILE}{tail} among {mine}"
    assert not users, f"the page called its own account under /users: {users}"


def unique(case, what):
    return f"own-{what}-{case.width}-{case.lang}"


def test_my_profile_sends_its_record_and_keys_through_me_profile(new_context, case, watch, guard, after_pages):
    """My profile reads its record, sessions, keys and identities, saves the display name, makes a key, gives it a new secret and revokes
    it, all through /me/profile; the sign-in's upgrade before it, too."""
    name = unique(case, "record")
    try:
        password_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        page.locator("#profile-tokens li[data-id]").first.wait_for()
        page.locator("#profile-display-name").fill("Own Path")
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE)) as saved:
            page.locator("#profile-name .profile-form button[type=submit]").click()
        assert saved.value.status == 200, "the display name is saved"
        open_fold(page, "#profile-tokens .key-new")
        page.locator("#profile-tokens input[name=label]").fill("own-path-key")
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith(PROFILE + "/tokens")) as made:
            page.locator("#profile-tokens .create-key").click()
        key = made.value.json()["id"]
        row = page.locator(f"#profile-tokens li[data-id='{key}']")
        row.wait_for()
        choose_dots(row, ".new-secret")
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith(f"{PROFILE}/tokens/{key}/rekey")):
            row.locator(".confirm-yes").click()
        choose_dots(row, ".revoke-token")
        with page.expect_response(lambda r: r.request.method == "DELETE" and r.url.endswith(f"{PROFILE}/tokens/{key}")):
            row.locator(".confirm-yes").click()
        sent(page, name, ("GET", ""), ("PUT", ""), ("GET", "/tokens"), ("GET", "/identities"), ("POST", "/tokens"),
             ("POST", rf"/tokens/{key}/rekey"), ("DELETE", rf"/tokens/{key}"), ("POST", "/register"))
    finally:
        after_pages(lambda: remove_user(name))


def owner_page(new_context, guard, watch):
    """A page of its own with a session of the owner's, its password just entered (fresh_session), so that a change that asks for it
    asks nothing; a sign-in of the page by the password would upgrade the owner's, which the suite takes by version 1."""
    return own_page(new_context, guard, watch, token=fresh_session(), ready="started")


def test_the_link_and_the_identities_go_through_me_profile(new_context, case, watch, guard, provider):
    """Link in My profile starts at the provider through /me/profile, reads the link come back, stores it and lists the identities; a
    second link is cancelled, and the identity removed, all there."""
    key = f"ownlink-{case.width}-{case.lang}"
    # its addresses not counted: else the link of an account that could give the owner a first address asks for the password
    api_call("POST", "api/v1/providers", {"key": key, "name": "Own " + case.lang, "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET,
                                          "email_counts": False})
    try:
        page = owner_page(new_context, guard, watch)
        me = page.evaluate("state.me.user.name")
        show_view(page, "profile")
        button = page.locator(f"#profile-identities .profile-link-buttons button[data-provider='{key}']")
        button.wait_for(state="visible")
        with page.expect_navigation(url=back_at_page):
            button.click()
        confirm = page.locator("#profile-identities .link-confirm")
        confirm.wait_for(state="visible")
        confirm.locator(".confirm-link").click()
        row = page.locator("#profile-identities .user-identities li[data-id]").filter(has_text="Own " + case.lang)
        row.wait_for(state="visible")
        with page.expect_navigation(url=back_at_page):
            choose_dots(row, ".link-again")
        confirm.wait_for(state="visible")
        confirm.locator(".cancel-link").click()
        assert wait_until(page, "document.getElementById('profile-msg').textContent === t('profile.linkCancelled')", 5), "cancelled"
        row.wait_for(state="visible")
        choose_dots(row, ".remove-identity")
        row.locator(".confirm-yes").click()
        row.wait_for(state="detached")
        sent(page, me, ("GET", "/identities"), ("POST", rf"/identities/link/{key}"), ("GET", r"/identities/link/pending/[^/]+"),
             ("POST", r"/identities/link/pending/[^/]+"), ("DELETE", r"/identities/link/pending/[^/]+"), ("DELETE", r"/identities/\d+"))
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")


def test_the_second_factor_goes_through_me_profile(new_context, case, watch, guard, after_pages):
    """Turn on (the secret, the first code), New recovery codes, the provider switch and Turn off in My profile send to
    /me/profile/second-factor."""
    name = unique(case, "factor")
    account = [{"provider": "example", "subject": "ui-test", "created_at": "2026-12-01T10:00:00Z"}]
    try:
        password_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        stub_for_life(page, f"**{PROFILE}/identities", account)
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        page.locator("#me-factor-title").click()
        page.locator("#me-factor-on").click()
        page.locator(".factor-qr").wait_for()
        secret = page.locator("#me-factor-secret").inner_text()
        page.locator("#me-factor-code").fill(totp_code(secret))
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE + "/second-factor")):
            page.locator(".factor-form button[type=submit]").click()
        page.locator(".factor-code-list li").first.wait_for()
        codes = page.locator(".factor-code-list li").all_inner_texts()
        page.locator(".factor-kept").click()
        page.locator("#me-factor-off").wait_for()
        page.locator(".factor-provider .switch").click()
        page.locator("#me-factor-again").fill(codes[0])
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE + "/second-factor/provider")):
            page.locator(".factor-provider-ask .confirm-yes").click()
        page.locator("#me-factor-renew").click()
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith(PROFILE + "/second-factor/recovery")):
            page.locator(".factor-renew .confirm-yes").click()
        page.locator(".factor-kept").click()
        page.locator("#me-factor-off").click()
        with page.expect_response(lambda r: r.request.method == "DELETE" and r.url.endswith(PROFILE + "/second-factor")):
            page.locator(".factor-off .confirm-yes").click()
        sent(page, name, ("GET", "/second-factor"), ("POST", "/second-factor"), ("PUT", "/second-factor"), ("PUT", "/second-factor/provider"),
             ("POST", "/second-factor/recovery"), ("DELETE", "/second-factor"))
    finally:
        after_pages(lambda: remove_user(name))


def test_the_unlocks_factor_set_up_goes_through_me_profile(new_context, case, watch, guard, after_pages):
    """The dialog that sets a factor up from the notice of a missing one asks for the secret (POST) and sends the first code (PUT) through
    /me/profile/second-factor."""
    name = unique(case, "unlock")
    try:
        password_user(name)
        page = own_page(new_context, guard, watch, ready="card")

        def needs_a_factor(route):
            answer = route.fetch()
            body = answer.json()
            if body.get("user"):
                body["user"]["second_factor_required"] = True
            route.fulfill(response=answer, json=body)

        stub_for_life(page, "**/api/v1/me", handler=needs_a_factor)
        sign_in(page, name, FACTOR_PASSWORD)
        page.locator("#factor-missing-setup").click()
        dialog = page.locator("dialog.unlock-ask[open]")
        dialog.locator(".unlock-setup").click()
        page.locator(".factor-qr").wait_for()
        page.locator("#unlock-factor-code").fill(totp_code(page.locator("#unlock-factor-secret").inner_text()))
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE + "/second-factor")):
            dialog.locator(".factor-form button[type=submit]").click()
        page.locator(".factor-code-list li").first.wait_for()
        sent(page, name, ("POST", "/second-factor"), ("PUT", "/second-factor"))
    finally:
        after_pages(lambda: remove_user(name))


def test_the_upgrade_of_an_old_password_goes_through_me_profile(new_context, case, watch, guard, after_pages):
    """A user whose password the server hashes is upgraded at its sign-in: the registration (POST …/register) and the record (PUT) go to
    /me/profile, by the token of the sign-in that the page does not hold yet."""
    name = unique(case, "old")
    try:
        password_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        assert api_call("GET", f"api/v1/users/{name}")["auth_version"] == 2, "upgraded"
        sent(page, name, ("POST", "/register"), ("PUT", ""))
    finally:
        after_pages(lambda: remove_user(name))


def test_the_password_change_in_my_profile_goes_through_me_profile(new_context, case, watch, guard, after_pages):
    """Change password in My profile registers the new one (POST …/register) and sends it (PUT) to /me/profile."""
    name = unique(case, "change")
    try:
        password_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        page.requests.clear()  # the upgrade at the sign-in is another test's
        show_view(page, "profile")
        page.locator("#me-password summary").click()
        page.locator("#me-current").fill(FACTOR_PASSWORD)
        page.locator("#me-new").fill("amber-window-kettle")
        page.locator("#me-again").fill("amber-window-kettle")
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE)):
            page.locator("#me-password-form button[type=submit]").click()
        assert toast_says(page, "me.passwordChanged"), "changed"
        sent(page, name, ("POST", "/register"), ("PUT", ""))
    finally:
        after_pages(lambda: remove_user(name))


def test_the_first_password_in_its_dialog_goes_through_me_profile(new_context, case, watch, guard, after_pages):
    """A user with keys only, asked for a first password in the password's dialog (way first), registers it and sends it to
    /me/profile."""
    name = unique(case, "first")
    try:
        page = keys_only_page(new_context, guard, watch, name)
        page.evaluate("(name) => { MassimoParts.askPassword({ user: name, way: 'first' }); }", name)
        page.locator("#password-ask-new").fill("amber-window-kettle")
        page.locator("#password-ask-again").fill("amber-window-kettle")
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(PROFILE)):
            page.locator("dialog.password-ask button[type=submit]").click()
        sent(page, name, ("POST", "/register"), ("PUT", ""))
    finally:
        after_pages(lambda: remove_user(name))


def one_call(page, method, path, act):
    """act run with the page's next request of method to path (a regular expression, whole) waited for; its response."""
    with page.expect_response(lambda r: r.request.method == method and re.fullmatch(path, urlsplit(r.url).path)) as got:
        act()
    return got.value


def account_changes(page, panel, base, key, provider, case):
    """What System settings → Users sends from a user's panel on that user's account, each call waited for at base (its path up to the
    tail): the display name saved, an identity assigned, changed and removed, a key given a new secret and changed."""
    one_call(page, "PUT", base, lambda: (panel.locator("input[name=display_name]").fill("Users " + case.lang), panel.locator("form button[type=submit]").first.click()))
    panel.locator("select[name=provider]").select_option(provider)
    panel.locator("input[name=account]").first.fill(f"users-{case.width}{case.lang}@example.org")
    added = one_call(page, "POST", base + "/identities", lambda: panel.locator(".add-identity").click())
    row = panel.locator(f".user-identities li[data-id='{added.json()['id']}']")
    row.wait_for()
    choose_dots(row, ".change-identity")
    row.locator(".identity-change input[name=account]").fill(f"changed-{case.width}{case.lang}@example.org")
    one_call(page, "PUT", rf"{base}/identities/\d+", lambda: row.locator(".identity-change button[type=submit]").click())
    row = panel.locator(f".user-identities li[data-id='{added.json()['id']}']")
    choose_dots(row, ".remove-identity")
    one_call(page, "DELETE", rf"{base}/identities/\d+", lambda: row.locator(".confirm-yes").click())
    krow = panel.locator(f".user-tokens li[data-id='{key}']")
    krow.wait_for()
    choose_dots(krow, ".new-secret")
    one_call(page, "POST", rf"{base}/tokens/{key}/rekey", lambda: krow.locator(".confirm-yes").click())
    krow = panel.locator(f".user-tokens li[data-id='{key}']")
    choose_dots(krow, ".change-key")
    krow.locator(".token-from-input").fill("192.0.2.10")
    one_call(page, "PUT", rf"{base}/tokens/{key}", lambda: krow.locator("form.token-change button[type=submit]").click())


def test_users_card_moves_its_own_name_and_keeps_another(new_context, case, watch, guard, provider, after_pages):
    """System settings → Users, signed in as an owner-role user: its own panel sends the display name, an identity's assignment, change
    and removal, a key's new secret and change to /me/profile; another user's panel sends the same, and resets its second factor and makes
    it a one-time code, to /users/{name}."""
    me, other, another = unique(case, "usersme"), unique(case, "usersother"), unique(case, "userscode")
    pkey = f"ownusers{case.width}{case.lang}"
    # its addresses not counted: else one's own assignment could give a first address and asks for the password
    api_call("POST", "api/v1/providers", {"key": pkey, "name": "Quiet", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET,
                                          "email_counts": False})
    try:
        password_user(me, role="owner")
        factor_user(other)
        password_user(another)
        after_pages(lambda: remove_user(me), lambda: remove_user(other), lambda: remove_user(another))
        mine = api_call("POST", f"api/v1/users/{me}/tokens", {"label": "own-users-key"})["id"]
        theirs = api_call("POST", f"api/v1/users/{other}/tokens", {"label": "other-users-key"})["id"]
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, me, FACTOR_PASSWORD)
        show_view(page, "system")
        for who, base, key in ((me, "/api/v1/me/profile", mine), (other, f"/api/v1/users/{other}", theirs)):
            panel = page.locator(f".user-panel[data-name='{who}']")
            panel.wait_for()
            panel.locator("> summary").click()
            account_changes(page, panel, base, key, pkey, case)
        coder = page.locator(f".user-panel[data-name='{another}']")
        coder.locator("> summary").click()
        one_call(page, "POST", rf"/api/v1/users/{another}/second-factor/code", lambda: choose_dots(coder, ".make-code", own=True))
        page.locator(".new-code-value").wait_for()
        page.locator(".new-code-kept").click()
        panel = page.locator(f".user-panel[data-name='{other}']")
        choose_dots(panel, ".reset-second", own=True)
        one_call(page, "DELETE", rf"/api/v1/users/{other}/second-factor", lambda: panel.locator(".confirm-yes").first.click())
        page.locator(".new-code-value").wait_for()
        page.locator(".new-code-kept").click()
        _, own_users = calls_of(page, me)
        assert not own_users, f"the own panel called /users/{me}: {own_users}"
    finally:
        api_call("DELETE", f"api/v1/providers/{pkey}")
