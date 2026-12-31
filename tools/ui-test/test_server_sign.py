# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The server's sign, first in the header's pile (ui/src/header/Pile.tsx,
ServerSign.tsx): connected, an update out, a new version running and the
server gone, each its icon in its colour, named in the pile's label; what
the state offers to do is the second item of the pile's list."""
import json

from helpers import bridge_calls, bridge_proofs, has_focus, own_page, safe_route, show_view, wait_until

SUM = "#cube-problems .problems-sum"
ITEM = "#cube-problems .problems-list .server-item"


def sign(page):
    """The sign's state, its icon and the pile's label."""
    return (page.locator(".pile").get_attribute("data-server"), page.locator(SUM + " .server-icon use").get_attribute("href"),
            page.locator(SUM).get_attribute("aria-label"))


def colour(page, var):
    """A colour variable of the page's style, as a computed colour."""
    return page.evaluate("""(v) => { const p = document.createElement('i'); p.style.color = 'var(' + v + ')';
      document.body.appendChild(p); const c = getComputedStyle(p).color; p.remove(); return c; }""", var)


def open_list(page):
    """Opens the pile's list, the header whole."""
    page.evaluate("window.scrollTo({top: 0, behavior: 'instant'})")
    page.locator(SUM).click()
    page.locator("#cube-problems .problems-list").wait_for(state="visible")


def test_server_connected_and_update(page, case):
    """Connected: the plug in green, first in the pill, the label opening
    with it; the list offers nothing but Refresh now. An update out, for
    the owner who may install it: a blue "i", the label naming the
    version; the list's second item opens Software update."""
    state, icon, label = sign(page)
    assert (state, icon) == ("up", "#icon-plug-on") and label.startswith(page.evaluate("t('server.up')")), f"connected ({label})"
    first = page.locator(SUM + " > svg").first
    assert "server-icon" in (first.get_attribute("class") or ""), "the sign first in the pill"
    assert first.evaluate("(e) => getComputedStyle(e).color") == colour(page, "--ok"), "in green"
    open_list(page)
    assert page.locator(ITEM).count() == 0, "nothing offered while connected"
    page.keyboard.press("Escape")
    real = page.evaluate("api('GET', 'api/v1/update')")
    out = dict(real, available=True, latest="v9.9.9")
    safe_route(page, "**/api/v1/update*", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(out)))
    try:
        page.evaluate("state.updateAt = 0; updateDue()")
        assert wait_until(page, "document.querySelector('.pile').dataset.server === 'info'", 5), "an update out"
        state, icon, label = sign(page)
        assert icon == "#icon-info" and "v9.9.9" in label, f"a blue i, the version named ({label})"
        open_list(page)
        items = page.locator("#cube-problems .problems-list > button")
        assert items.nth(1).get_attribute("class").find("server-item") >= 0 and "v9.9.9" in items.nth(1).inner_text(), \
            "the list's second item, Software update with the version"
        page.locator(ITEM).click()
        page.locator("#sys-software").wait_for(state="visible")
        assert page.evaluate("MassimoParts.pages.isShown('maint')"), "it opens Software update"
    finally:
        page.unroute("**/api/v1/update*")
        page.evaluate("MassimoParts.software.load(false)")  # the server's own answer again, which draws the sign
        show_view(page, "tiles")


def test_server_new_version(page, case):
    """The server runs another version while something is open: an amber
    triangle that blinks, and the list's second item reloads the page."""
    show_view(page, "prefs")  # something open: no reload by itself
    real = page.evaluate("api('GET', 'healthz')")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json",
                                                         body=json.dumps(dict(real, version="massimo v9.9.9-test"))))
    page.evaluate("checkVersion()")
    assert wait_until(page, "document.querySelector('.pile').dataset.server === 'new'", 5), "a new version"
    state, icon, label = sign(page)
    assert icon == "#mark-warn" and label.startswith(page.evaluate("t('server.new')")), f"a triangle ({label})"
    blink = page.evaluate("getComputedStyle(document.querySelector('#cube-problems .server-icon use.mark')).animationName")
    assert blink == "markblink", "the triangle blinks"
    open_list(page)
    assert page.locator(ITEM).inner_text().strip() == page.evaluate("t('server.reload')"), "the reload offered"
    with page.expect_navigation():
        page.locator(ITEM).click()
    page.unroute("**/healthz")


def test_server_gone(page, case, watch):
    """The server gone: the open plug, the pill filled red, the plug
    blinking, the page's other signs greyed, the Cube seen last's age still
    shown, as the server last told it; back at the next answer."""
    watch.expected.append(("/healthz", 503))
    page.evaluate("""() => {
      const r = state.rooms.find((r) => r.devices.some((d) => d.type === "shutter_contact"));
      const d = JSON.parse(JSON.stringify(r.devices.find((d) => d.type === "shutter_contact")));
      d.state.window_open = true;
      updateDevice(d, state.serial);
    }""")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=503, body="gone"))
    try:
        page.evaluate("checkVersion()")
        assert wait_until(page, "document.querySelector('.pile').dataset.server === 'down'", 5), "gone"
        state, icon, label = sign(page)
        assert icon == "#icon-plug-off" and str(page.evaluate("state.settings.poll")) in label, f"the open plug, the retry named ({label})"
        assert page.evaluate(f"getComputedStyle(document.querySelector('{SUM}')).backgroundColor") == colour(page, "--fill-bad"), \
            "the pill filled red"
        assert page.evaluate("getComputedStyle(document.querySelector('#cube-problems .server-icon')).animationName") == "markblink", "it blinks"
        assert "grayscale" not in page.evaluate("getComputedStyle(document.querySelector('#cube-problems .server-icon')).filter"), \
            "the plug itself in colour"
        assert "grayscale" in page.evaluate("getComputedStyle(document.querySelector('main .problems-sum')).filter"), "the other signs greyed"
    finally:
        page.unroute("**/healthz")
    page.evaluate("checkVersion()")
    assert wait_until(page, "document.querySelector('.pile').dataset.server === 'up'", 5), "back at the next answer"
    assert not page.evaluate("document.body.classList.contains('server-down')"), "the signs in colour again"


def test_server_home_address(page, case, watch):
    """The server gone while the box's address at home is known: the list's
    second item opens it in a new tab that keeps no hold of the page; none
    where the server names none but the page's own (AP ServerTrust, Block
    13). The address is read where the server is back, not by the poll."""
    own = page.evaluate("location.origin + '/'")
    link = {"link": "", "qr": "", "addresses": [], "lan": [own, "https://box.example.invalid:62910/"], "proxy_lan": []}
    safe_route(page, "**/api/v1/app-link", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(link)))
    page.evaluate("() => { window.__opened = []; window.open = (...a) => { window.__opened.push(a); return null; }; }")
    try:
        page.evaluate("serverReached(false); serverReached(true)")  # read anew, as once back
        assert wait_until(page, "state.homeAddress === 'https://box.example.invalid:62910/'", 5), "the first that is not the page's own"
        watch.expected.append(("/healthz", 503))  # the refusal is the test's
        safe_route(page, "**/healthz", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "gone"}'))
        page.evaluate("checkVersion()")
        assert wait_until(page, "document.querySelector('.pile').dataset.server === 'down'", 5), "gone"
        open_list(page)
        item = page.locator(ITEM)
        assert item.count() == 1 and "box.example.invalid:62910" in item.inner_text(), "the item, its host"
        item.click()
        assert page.evaluate("window.__opened") == [["https://box.example.invalid:62910/", "_blank", "noopener,noreferrer"]]
        page.unroute("**/healthz")
        link["lan"] = [own]
        page.evaluate("checkVersion()")  # back: read again, and none named but the page's own
        assert wait_until(page, "state.homeAddress === ''", 5), "read again, none named"
    finally:
        page.unroute("**/healthz")
        page.unroute("**/api/v1/app-link")
        page.evaluate("checkVersion()")
        show_view(page, "tiles")


BACK_TO_LIST = {"en": "Back to the server list", "de": "Zurück zur Serverliste"}


def server_gone(page, watch):
    """The server answers the page's version check no more, until the route
    is taken away; the sign shows it."""
    watch.expected.append(("/healthz", 503))  # the refusal is the test's
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "gone"}'))
    page.evaluate("checkVersion()")
    assert wait_until(page, "document.querySelector('.pile').dataset.server === 'down'", 5), "gone"


def test_server_gone_in_the_app_offers_the_server_list(new_context, case, watch, guard):
    """In the app, while the server cannot be reached, the pile's list
    offers the way back to the app's servers, which calls connect() once,
    also where the app could not sign the request; none while the server
    answers (AP AppPages v2.2, Block 30, D53-A)."""
    signed = {"w": "now", "s": "c2lnbmF0dXJl", "off": 0}
    page = own_page(new_context, guard, watch, app={}, more={"proofs": [signed]}, ready="started")
    open_list(page)
    assert page.locator(ITEM).count() == 0, "nothing offered while the server answers"
    page.keyboard.press("Escape")
    server_gone(page, watch)
    open_list(page)
    item = page.locator(ITEM)
    assert item.count() == 1, "the way back is offered"
    assert item.inner_text() == BACK_TO_LIST[case.lang], f"its words: {item.inner_text()!r}"
    assert item.locator("use").get_attribute("href") == "#icon-servers", "with the icon of the list's entry in ☰"
    item.click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'connect')", 3), "connect() is called"
    assert len(bridge_calls(page, "connect")) == 1, "once"
    # the app's refusal to sign the request is a way out of the page too
    page.unroute("**/healthz")
    bridge_proofs(page, "error:locked")  # a locked phone: the next request is not sent
    page.evaluate("checkVersion()")
    open_list(page)
    offered = page.evaluate("(sel) => [state.cannotSign !== '', state.serverDown, document.querySelectorAll(sel).length]", ITEM)
    assert offered == [True, True, 1], f"the way back where the app could not sign: {offered}"
    page.keyboard.press("Escape")
    bridge_proofs(page, signed)  # unlocked
    page.evaluate("checkVersion()")
    assert wait_until(page, "document.querySelector('.pile').dataset.server === 'up'", 5), "back"
    open_list(page)
    assert page.locator(ITEM).count() == 0, "gone once the server answers"
    assert len(bridge_calls(page, "connect")) == 1


def test_server_list_by_keyboard(new_context, case, watch, guard):
    """The way back to the server list is reached and taken by the keyboard,
    in the pile's list after Refresh now (AP AppPages v2.2, Block 30)."""
    page = own_page(new_context, guard, watch, app={}, ready="started")
    server_gone(page, watch)
    page.locator(SUM).focus()
    page.keyboard.press("Enter")
    page.locator(ITEM).wait_for(state="visible")
    page.keyboard.press("Tab")
    assert has_focus(page, "#cube-problems .problems-list .refresh-now"), "Refresh now first"
    page.keyboard.press("Tab")
    assert has_focus(page, ITEM), "then the way back"
    page.keyboard.press("Enter")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'connect')", 3), "connect() is called"
    assert len(bridge_calls(page, "connect")) == 1, "once"


def test_server_gone_in_a_browser_offers_no_list(page, case, watch):
    """In a browser, which has no list of servers, a server gone offers no
    way back to one: with the box's address at home known the one item is
    "Open at home address", without one there is none (AP AppPages v2.2,
    Block 30)."""
    own = page.evaluate("location.origin + '/'")
    link = {"link": "", "qr": "", "addresses": [], "lan": [own], "proxy_lan": []}
    safe_route(page, "**/api/v1/app-link", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(link)))
    try:
        for home, items in (("", 0), ("https://box.example.invalid:62910/", 1)):
            link["lan"] = [own, home] if home else [own]
            page.evaluate("serverReached(false); serverReached(true)")  # read anew, as once back
            assert wait_until(page, f"state.homeAddress === '{home}'", 5), f"the address at home: {home!r}"
            server_gone(page, watch)
            open_list(page)
            item = page.locator(ITEM)
            assert item.count() == items, f"{items} item with the address at home {home!r}"
            if items:
                assert item.locator("use").get_attribute("href") == "#icon-house" and "box.example.invalid:62910" in item.inner_text(), \
                    f"Open at home address, not the list: {item.inner_text()!r}"
            page.keyboard.press("Escape")
            page.unroute("**/healthz")
            page.evaluate("checkVersion()")
            assert wait_until(page, "document.querySelector('.pile').dataset.server === 'up'", 5), "back"
    finally:
        page.unroute("**/healthz")
        page.unroute("**/api/v1/app-link")
        page.evaluate("serverReached(false); serverReached(true)")
        show_view(page, "tiles")
