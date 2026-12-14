# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The certificate under the header: a self-signed certificate reported
by /healthz (stubbed) brings a notice under the header, and in the
sign-in dialog, asking to compare the browser's fingerprint with the
server's, and shows none itself (System Info names the certificate,
test_system_info.py); one that ends within two weeks is a warning in the
page's language, and nothing shows without one. In the app, with the fake
bridge of fake_bridge.js, neither asks for the comparison: the app pinned
the fingerprint. /healthz is stubbed with the page's own version, so the
page does not reload."""
import json
import time

from conftest import TOKEN, URL, clear_preferences
from helpers import grant_clipboard, safe_route, wait_bubble_at, wait_rooms, wait_until, own_page


SELF_SIGNED = {"source": "self-signed", "names": ["massimo.example.net", "192.0.2.10"], "not_after": "2029-02-08T12:00:00Z",
               "fingerprint": "SHA256:AB:CD:EF:01", "self_signed": True}

# The server's own certificate since its CA signs it: not self-signed, and
# the CA's key named.
CA_SIGNED = dict(SELF_SIGNED, self_signed=False, ca_fingerprint="SHA256:sample")


def stub_health(page, tls):
    """/healthz answers with the page's own version and the given
    certificate, and the header is refreshed."""
    body = json.dumps({"ok": True, "version": page.evaluate("state.version"), "started_at": "2026-11-06T12:00:00Z", "tls": tls})
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json", body=body))
    page.evaluate("poll(true)")


def unstub_health(page):
    page.unroute("**/healthz")
    page.evaluate("poll(true)")
    assert wait_until(page, "document.getElementById('tls-notice').classList.contains('hidden')", 5), "notice gone without TLS"


def test_nothing_without_tls(page):
    assert page.locator("#tls-notice").is_hidden(), "no certificate notice without TLS"


def test_self_signed_notice(page):
    """The notice asks for the comparison in the browser and shows no
    fingerprint: the page comes over the very connection in question. The
    same for a certificate the server's own CA signed."""
    for tls in (SELF_SIGNED, CA_SIGNED):
        stub_health(page, tls)
        assert wait_until(page, "!document.getElementById('tls-notice').classList.contains('hidden')", 5), "self-signed notice"
        assert "massimo tls show" in page.locator("#tls-notice").inner_text(), "the notice names massimo tls show"
        assert "AB:CD:EF:01" not in page.locator("body").inner_text(), "no fingerprint in the page"
        unstub_health(page)


EXPIRES = {"en": "expires in 5 days", "de": "läuft in 5 Tagen ab"}


def in_five_days():
    """The time five days and an hour from now, as /healthz writes it."""
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 5 * 86400 + 3600))


def test_expiry_warning(page, case):
    """A certificate that ends within two weeks is a warning in the
    page's language, without a fingerprint."""
    soon = {"source": "acme", "names": ["massimo.example.net"], "fingerprint": "SHA256:AB:CD:EF:02", "self_signed": False,
            "not_after": in_five_days(),
            "warning": "the certificate expires in 5 days"}
    stub_health(page, soon)
    assert wait_until(page, "!document.getElementById('tls-notice').classList.contains('hidden')", 5), "expiry warning shown"
    assert EXPIRES[case.lang] in page.locator("#tls-notice-text").inner_text(), f"expiry warning in {case.lang}"
    unstub_health(page)


def fulfil_with(body):
    """A route handler answering with the body, as JSON."""
    return lambda route: route.fulfill(status=200, content_type="application/json", body=body)


def test_sign_in_shows_self_signed_notice(new_context, case, watch, guard):
    """Without a token the sign-in dialog opens over the page, and over
    the header's notice: with a self-signed certificate it carries the
    notice itself, before the password; without TLS it does not."""
    for tls, shown in ((SELF_SIGNED, True), (CA_SIGNED, True), (None, False)):
        page = own_page(new_context, guard, watch)  # the case's viewport and locale, without the stored token
        body = json.dumps({"ok": True, "version": "massimo v0.0.0-test", "started_at": "2026-11-06T12:00:00Z", "tls": tls})
        page.context.route("**/healthz", fulfil_with(body))
        page.goto(URL)
        assert wait_until(page, "document.getElementById('login-dialog').open && state.version !== null", 5), \
            "the sign-in dialog opens and /healthz was read"
        notice = page.locator("#login-tls")
        if shown:
            assert wait_until(page, "!document.getElementById('login-tls').classList.contains('hidden')", 5), \
                "the sign-in dialog shows the self-signed notice"
            assert notice.is_visible(), "the notice is visible over the backdrop"
            assert "massimo tls show" in notice.inner_text(), "the notice names massimo tls show"
            assert "AB:CD:EF:01" not in page.locator("#login-dialog").inner_text(), "no fingerprint in the dialog"
        else:
            assert notice.is_hidden(), "no notice in the sign-in dialog without TLS"
        page.context.close()


def test_the_command_is_code_and_copies_inside_the_sentence(new_context, case, watch, guard):
    """massimo tls show in the sign-in dialog's notice is drawn as code and
    copies itself, in the middle of the sentence in every language, with
    the page's bubble (AP MobileApp, D194-D)."""
    page = own_page(new_context, guard, watch)
    body = json.dumps({"ok": True, "version": "massimo v0.0.0-test", "started_at": "2026-11-06T12:00:00Z", "tls": SELF_SIGNED})
    safe_route(page, "**/healthz", fulfil_with(body))
    page.goto(URL)
    assert wait_until(page, "document.getElementById('login-dialog').open && !document.getElementById('login-tls').classList.contains('hidden')", 5), \
        "the sign-in dialog shows the self-signed notice"
    command = page.locator("#login-tls .tls-command")
    assert command.inner_text() == "massimo tls show", "the command is the copyable text"
    assert "monospace" in command.evaluate("(e) => getComputedStyle(e).fontFamily"), "drawn as code"
    assert "massimo tls show" in page.locator("#login-tls").inner_text(), "inside the sentence"
    assert not page.locator("#login-tls").inner_text().strip().startswith("massimo tls show"), "the sentence has words around it"
    grant_clipboard(page)
    command.click()
    assert wait_until(page, "navigator.clipboard.readText().then((t) => t === 'massimo tls show')", 3), "a click copies the command"
    assert wait_bubble_at(page, "#login-tls .tls-command", page.evaluate("t('copy.done')")) in ("above", "below"), "and the page's bubble says so"


def test_app_leaves_out_self_signed_notice(new_context, case, watch, guard):
    """In the app, which pinned the certificate's fingerprint when the
    server was added, the sign-in dialog does not ask to compare it, nor
    does the line under the header, which still warns of a self-signed
    certificate that ends within two weeks, in the page's language. The
    console is not watched: the page's requests without a token are
    refused on purpose, as in test_connect.py."""
    clear_preferences()
    soon = dict(SELF_SIGNED, not_after=in_five_days())
    for token in (None, TOKEN):
        page = own_page(new_context, guard, watch, bridge={"kind": "server", "token": token})
        body = json.dumps({"ok": True, "version": "massimo v0.0.0-test", "started_at": "2026-11-06T12:00:00Z", "tls": soon})
        page.context.route("**/healthz", fulfil_with(body))
        page.goto(URL)
        if token is None:
            assert wait_until(page, "document.getElementById('login-dialog').open && state.version !== null", 5), \
                "the sign-in dialog opens and /healthz was read"
            assert page.locator("#login-tls").is_hidden(), "no comparison asked in the app's sign-in"
        else:
            wait_rooms(page)
            assert wait_until(page, "!document.getElementById('tls-notice').classList.contains('hidden')", 5), \
                "the expiry warning shows"
            text = page.locator("#tls-notice-text").inner_text()
            assert EXPIRES[case.lang] in text, f"the expiry warning in {case.lang}: {text!r}"
            assert "massimo tls show" not in text, f"no comparison asked in the app: {text!r}"
        page.context.close()
