# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors

"""The label a password sign-in asks for (AP MobileApp, D190-B): in the
app the page sends the app's short agent, the part of the User-Agent before
the WebView's own, so that the server's cut of a long User-Agent does not
leave "Massimo/0.18.0 (Android 17; …Mozilla/5.0 (L" as the session's name;
in a browser it sends none, and the server labels from the User-Agent."""

from conftest import URL
from helpers import OPERATOR_PASSWORD, own_page, safe_route, sign_in

AGENT = "Massimo/0.18.0 (Android 17; Test Phone)"
WEBVIEW = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/120.0.0.0 Mobile Safari/537.36"
KEPT = {"status": {"can": True, "user": "operator", "ask": "start", "plain": False}}


def labels_of_sign_in(page):
    """The label of each sign-in request the page makes, None for a body without one."""
    seen = []

    def noted(request):
        if request.method == "POST" and "/api/v1/login" in request.url:
            try:
                body = request.post_data_json
            except Exception:
                return
            if isinstance(body, dict) and ("password" in body or "ke3" in body):
                seen.append(body.get("label"))

    page.on("request", noted)
    return seen


def test_the_app_sends_its_short_label(new_context, case, watch, guard):
    """The password sign-in in the app names the session with the app's agent alone."""
    page = own_page(new_context, guard, watch, app=KEPT, bridge_token=None, fresh_preferences=True, user_agent=AGENT + " " + WEBVIEW)
    page.locator("#login-dialog[open]").wait_for()
    seen = labels_of_sign_in(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert seen, "a sign-in request was made"
    assert set(seen) == {AGENT}, f"the label asked for is the app's agent, not {seen}"


def test_the_app_sends_its_short_label_with_a_provider(new_context, case, watch, guard):
    """The provider's sign-in coming back to the page in the app sends it
    too (AP MobileApp v1.7, D195-A; the answer is stubbed as a refusal)."""
    page = own_page(new_context, guard, watch, app=KEPT, bridge_token=None, fresh_preferences=True, user_agent=AGENT + " " + WEBVIEW)
    page.locator("#login-dialog[open]").wait_for()
    safe_route(page, "**/api/v1/login/oidc/finish", lambda route: route.fulfill(
        status=401, content_type="application/json", body='{"error":"wrong","code":"token_wrong"}'))
    page.goto("about:blank")
    with page.expect_request("**/api/v1/login/oidc/finish") as sent:
        page.goto(URL + "#oidc=abc123")
    assert sent.value.post_data_json == {"code": "abc123", "label": AGENT}, f"the code and the app's agent: {sent.value.post_data}"


def test_a_browser_sends_no_label(new_context, case, watch, guard):
    """In a browser the page asks for none: the server takes the User-Agent."""
    page = own_page(new_context, guard, watch, user_agent=AGENT + " " + WEBVIEW)
    page.goto(URL)
    seen = labels_of_sign_in(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert seen, "a sign-in request was made"
    assert set(seen) == {None}, f"no label asked for, not {seen}"


def test_the_app_sends_its_short_label_with_a_code(new_context, case, watch, guard):
    """The one-time code's sign-in in the app sends it too (the answer is
    stubbed as a refusal, so that no code is needed)."""
    page = own_page(new_context, guard, watch, app=KEPT, bridge_token=None, fresh_preferences=True, user_agent=AGENT + " " + WEBVIEW)
    page.locator("#login-dialog[open]").wait_for()
    safe_route(page, "**/api/v1/login/code", lambda route: route.fulfill(
        status=401, content_type="application/json", body='{"error":"wrong","code":"token_wrong"}'))
    page.locator("#login-ways .login-way[data-way='code']").click()
    page.locator("#login-code-user").fill("operator")
    page.locator("#login-one-time").fill("0a0101")
    with page.expect_request("**/api/v1/login/code") as sent:
        page.locator("#login-code-form button[type=submit]").click()
    assert sent.value.post_data_json.get("label") == AGENT, f"the label is the app's agent: {sent.value.post_data}"
