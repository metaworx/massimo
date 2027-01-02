# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The apps' connect page, ui/connect.html (docs/app.md), with the fake
bridge of fake_bridge.js in place of an app's adapter, put into the page
by add_init_script as conftest.py puts the token: the server list and
what each probe found, a tap that opens a server, adding by address and
from discovery in the Add card, shown for an empty list or from the
list's ☰, the names a server is shown by, the message saying what an
action came to, the fingerprint sheet of a self-signed certificate and
of a changed one, a server's settings with Open at start and when the
fingerprint is asked, the panel taking the focus, a tap that leaves the
fingerprint to the app and the row's ⋯, Turn off and Forget all with the keys they
leave valid, the sessions the app holds with Sign out and Sign out of
all, a server's Info with its version, its id and its certificate, the
take-on of another server answering at its addresses, App settings with the appearance, the card
of the server on the phone; a confirmation asked through the page's
handle to the shared floating box; a browser without the bridge; and the
server's page taking its token from the bridge and handing it back, its
login by fingerprint and "Select server" (docs/app.md, contract
version 4).
axe-core (axe-playwright-python) finds no violation on the connect page
in each of its states the tests open.

Each test opens a browser context of its own with the case's viewport
and locale (new_context, as test_login.py does); the guard fails it on a
page error, and on a console error on the connect page, which sends
nothing to the server."""
import json
import re
import struct
import urllib.parse
import uuid
import zlib

import pytest

from conftest import TOKEN, URL, api_call, clear_preferences
from helpers import (safe_route, ASK_OPEN, assert_error_colour, assert_error_x, eye_of, assert_password_kept, FACTOR_PASSWORD, code_factor_user, code_user, new_code_shown, opaque_factor_user, remove_user, totp_code, wrong_totp, OPERATOR_PASSWORD, answer_ask, assert_login_card_centred, copies, grant_clipboard, bridge_calls, assert_login_row, cleanup, click_aside,
                     frames, held_timers, lacking_tooltip, tooltip_at, named_buttons, open_by_key, open_personal_page, pause_clock, scaled_ms, settled, boxes, undo, wait_bubble_at, wait_bubble_foot, wait_rooms, wait_until,
                     sign_in, sign_out, own_page, toast_cards, toast_gone, page_text, TOAST, close_toasts, wait_toast, axe_results, show_toast, toast_aside, said_n, show_card)

CONNECT = URL + "ui/connect.html"

# The certificates' fingerprints, as a server writes them; made up, and
# put together here so that no file holds one.
FP1 = "SHA256:" + ":".join(["A1"] * 32)
FP2 = "SHA256:" + ":".join(["B2"] * 32)
NODE1 = "11111111-1111-4111-8111-111111111111"
NODE2 = "22222222-2222-4222-8222-222222222222"
NODE3 = "33333333-3333-4333-8333-333333333333"

HOME_LAN = "http://192.168.1.10:8099/"
HOME_TLS = "https://192.168.1.10:8443/"  # where Store login is offered: no key is made over http:// (AP ServerTrust, D27-A)
HOME_REMOTE = "https://home.example.net/"
CABIN_LAN = "http://192.168.1.40:8099/"
OFFICE_REMOTE = "https://office.example.org/"

STATE = {"en": {"lan": "on the LAN", "remote": "remote", "offline": "not reachable", "cert": "certificate changed"},
         "de": {"lan": "im LAN", "remote": "von außen", "offline": "nicht erreichbar", "cert": "Zertifikat geändert"}}
NO_BRIDGE = {"en": "This page belongs to the Massimo app", "de": "Diese Seite gehört zur Massimo-App"}
FP_TITLE = {"en": "Check the certificate", "de": "Zertifikat prüfen"}
FP_CHANGED = {"en": "The certificate has changed", "de": "Das Zertifikat hat sich geändert"}


def server(sid, name, node, lan="", remote="", fp="", login="", ask="start", start=False, session=None, trusted_at="", unrevoked=None,
           unended=None, login_key=0):
    return {"id": sid, "name": name, "node": node, "lan": lan, "remote": remote, "fp": fp, "login": login, "login_key": login_key, "ask": ask,
            "push": False, "start": start, "session": session, "trusted_at": trusted_at, "unrevoked": unrevoked or [], "unended": unended or []}


def open_connect(new_context, guard, watch, config=None, clock=False):
    """The connect page in a context of its own, with the fake bridge
    answering from config, or without a bridge for None; with clock under
    Playwright's clock, its time flowing until the test pauses it."""
    page = own_page(new_context, guard, watch, bridge=config, clock=clock)

    def on_console(m):
        # a refusal the test lists (watch.expected, as the other pages' guard reads it) is on purpose: the proof's wrong code
        src = m.location.get("url", "")
        listed = m.text.startswith("Failed to load resource") and any(src.endswith(end) and str(status) in m.text for end, status in watch.expected)
        if m.type == "error" and not listed:
            watch.problems.append(f"console: {m.text}")

    page.on("console", on_console)
    page.goto(CONNECT)
    if config is not None:
        page.locator("#servers").wait_for(state="visible")
    return page


def row(page, name):
    return page.locator(".server-row", has=page.locator(".server-name", has_text=name))


def row_item(rw, item):
    """Opens the row's ⋯ (AP AppPages v1.2, Block 12) and gives its item of that name, shown: open, signin, sign-out, forget,
    logins, info, settings or remove."""
    if not rw.locator("details.dots[open]").count():
        rw.locator(".server-menu-btn").click()
    entry = rw.locator(f".server-menu-{item}")
    entry.wait_for(state="visible")
    return entry


def remove_via_menu(inside):
    """Chooses Remove server… in the ⋯ of the row that holds inside, a row or the panel under it: the question floats from the ⋯."""
    row_item(inside.locator("xpath=ancestor-or-self::li[contains(@class, 'server-row')]"), "remove").click()


def open_settings(rw, item="settings"):
    """Opens a server's settings through its row's ⋯: at Connection (the Settings item), Login (logins) or Info (info)."""
    row_item(rw, item).click()


def close_settings(rw):
    """Closes a server's open settings by their ✕, which the cog did by itself (AP AppPages v1.2, Block 12): the question of
    unsaved changes is the page's, not asked here."""
    rw.locator(".server-close").click()
    rw.locator(".server-panel").wait_for(state="detached")


def wait_state(page, name, text):
    """Waits until the server's row shows what its probe found, for 5 s
    (scaled, settled)."""
    badge = row(page, name).locator(".server-open .flag").first
    badge.wait_for()
    shown, last = settled(page, badge.inner_text, lambda got: got == text)
    assert shown, f"{name} shows {text!r}, not {last!r}"


# Every server of the list probed, the latest probe of each answered
# (ui/src/connect/probe.ts probeServer): what the page does once the probes at its
# start have run (sayUnreachable) is done by then.
ALL_PROBED = "conn.servers.length > 0 && conn.servers.every((s) => !!conn.probes[s.id] && conn.probes[s.id].state !== 'probing')"


def probes_started(page, url):
    """How many probes at url the page has asked the fake bridge for."""
    return len([c for c in bridge_calls(page, "probe") if url in c[1]])


def probe_started(page, url, before=0):
    """Waits until the page has asked the fake bridge for a probe at url
    beyond the before it had asked for (probes_started), for 3 s (scaled):
    the bridge notes a probe as it starts."""
    return wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'probe' && c[1].includes({url!r})).length > {before}", 3)


def assert_axe(page, where):
    """axe-core finds no violation on the page as it stands."""
    results = axe_results(page)
    assert results.violations_count == 0, f"axe on {where}:\n{results.generate_report()}"


def menu_entry(page, entry):
    """Opens the Servers card's ☰ and gives its entry of that id, shown."""
    page.locator("#servers-menu > summary").click()
    item = page.locator(f"#servers-menu #{entry}")
    item.wait_for(state="visible")
    return item


def page_link(page, view):
    """The list's page link of that view, "servers", "add" or "app" (AP AppPages v1.1, Block 11)."""
    return page.locator(f"#page-links .page-link[data-view={view}]")


PAGE_SHOWN = {"servers": "#servers-body", "add": "#add", "app": "#app-card"}


def open_page(page, view):
    """Shows a page of the list through its link, and waits until it shows."""
    page_link(page, view).click()
    page.locator(PAGE_SHOWN[view]).wait_for(state="visible")


def open_add(page):
    """Shows the Add card through the Add server link."""
    open_page(page, "add")


def discovers(page):
    """How many searches the page asked for."""
    return len(bridge_calls(page, "discover"))


def test_connect_without_bridge(new_context, case, watch, guard):
    """A browser without the app's bridge sees a line saying the page is
    the app's, in its language, with a link to the web UI at the
    server's root, and none of the app's sections."""
    page = open_connect(new_context, guard, watch)
    note = page.locator("#no-bridge")
    note.wait_for(state="visible")
    assert wait_until(page, f"document.getElementById('no-bridge').textContent.includes({NO_BRIDGE[case.lang]!r})", 5), \
        "the line is in the page's language"
    assert page.locator("#no-bridge a").evaluate("(a) => a.href") == URL, "the link opens the web UI at the server's root"
    for section in ("#servers", "#add", "#app-card", "#core-card"):
        assert not page.locator(section).is_visible(), f"{section} is the app's only"
    assert_axe(page, "the page without the bridge")


def test_connect_list_and_open(new_context, case, watch, guard):
    """The servers show what their probe found: at the LAN address when
    its node answers there, else at the remote one, else not reachable;
    a tap opens a server at the address found, and one that does not
    answer is probed again and said to be unreachable in the toast,
    which a later probe that finds it takes back. Without core in the
    bridge there is no card for the server on the phone."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, remote=HOME_REMOTE),
                    server("s2", "Cabin", NODE2, lan=CABIN_LAN),
                    server("s3", "Office", NODE3, lan="http://192.168.5.2:8099/", remote=OFFICE_REMOTE)],
        "answers": {HOME_LAN: {"node": NODE1}, HOME_REMOTE: {"node": NODE1, "fingerprint": FP1},
                    "http://192.168.5.2:8099/": {"node": NODE1}, OFFICE_REMOTE: {"node": NODE3, "fingerprint": FP2}},
    }
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Cabin", st["offline"])
    wait_state(page, "Office", st["remote"])  # its LAN address answers as another server
    assert row(page, "Office").locator(".server-where").inner_text() == "office.example.org", "the address found is shown"
    probes = bridge_calls(page, "probe")
    assert ["probe", [HOME_LAN, HOME_REMOTE], ""] in probes, f"both addresses probed, the LAN one first: {probes}"
    assert not page.locator("#core-card").is_visible(), "no server on the phone without core"
    assert page.locator("#add").is_hidden(), "a list that is not empty has no Add card until the ☰ asks"
    named_buttons(page, "the connect page")
    assert_axe(page, "the server list")

    row(page, "Home").locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3), "a tap opens the server"
    assert bridge_calls(page, "open") == [["open", "s1", HOME_LAN]], "at the address its probe found"

    before = len(bridge_calls(page, "probe"))
    row(page, "Cabin").locator(".server-open").click()
    wait_toast(page, "Cabin", bad=True)  # a server that does not answer is said to be unreachable
    assert len(bridge_calls(page, "probe")) > before, "and probed again first"
    assert len(bridge_calls(page, "open")) == 1, "it is not opened"
    named_buttons(page, "the toast")
    assert_axe(page, "the toast")

    page.evaluate(f"window.__fakeBridgeConfig.answers[{CABIN_LAN!r}] = {{node: {NODE2!r}}}")
    page.locator("#probe-btn").click()
    wait_state(page, "Cabin", st["lan"])
    assert toast_gone(page), "a probe that finds the server takes the toast back"


def test_connect_open_the_app_did_not_reach(new_context, case, watch, guard):
    """The app checks the address of a server with a CA before it loads a
    page there (contract version 11). Where it does not reach the address,
    open rejects with the code unreached, and the page does as after a page
    that failed to load: it probes the server again and says that it does
    not answer, a probe that finds it taking the toast back. Any other
    refusal is said as it is, and nothing is probed."""
    home = server("s1", "Home", NODE1, lan=HOME_TLS)
    home["ca_fingerprint"] = CA1
    page = open_connect(new_context, guard, watch, {"servers": [home], "answers": {HOME_TLS: {"node": NODE1, "ca": CA1}}})
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    page.evaluate(f"delete window.__fakeBridgeConfig.answers[{HOME_TLS!r}]")
    page.evaluate("window.__fakeBridgeConfig.fails = {open: {error: 'Not reachable: gone', code: 'unreached'}}")
    row(page, "Home").locator(".server-open").click()
    wait_state(page, "Home", st["offline"])
    said = wait_toast(page, page_text(page, "connect.unreachable", name="Home"), bad=True)
    assert "connection refused" in said, "with the probe's reason"
    assert len(bridge_calls(page, "open")) == 1
    page.evaluate(f"window.__fakeBridgeConfig.answers[{HOME_TLS!r}] = {{node: {NODE1!r}, ca: {CA1!r}}}")
    page.locator("#probe-btn").click()
    wait_state(page, "Home", st["lan"])
    assert toast_gone(page), "a probe that finds the server takes the toast back"

    probes = len(bridge_calls(page, "probe"))
    page.evaluate("window.__fakeBridgeConfig.fails = {open: {error: 'did not show that it is the server', code: ''}}")
    row(page, "Home").locator(".server-open").click()
    wait_toast(page, page_text(page, "connect.openFailed", name="Home", error="did not show that it is the server"), bad=True)
    assert len(bridge_calls(page, "probe")) == probes, "nothing probed"


def test_connect_home_address_the_app_learned(new_context, case, watch, guard):
    """A server whose public address does not answer is at its box's address
    in the home network where the app learned one (AP ServerTrust, D45-A):
    the row says it is there, and a tap opens it by that address."""
    home = server("s1", "Home", NODE1, remote=HOME_REMOTE)
    home["ca_fingerprint"] = CA1
    home["home"] = [HOME_TLS]
    page = open_connect(new_context, guard, watch, {"servers": [home], "answers": {HOME_TLS: {"node": NODE1, "ca": CA1}}})
    wait_state(page, "Home", STATE[case.lang]["lan"])
    row(page, "Home").locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3), "a tap opens the server"
    assert bridge_calls(page, "open") == [["open", "s1", HOME_TLS]], "by the learned address, which the app takes on from there"


def test_connect_add_by_address(new_context, case, watch, guard):
    """An address typed is probed at the URLs it may mean, HTTPS first;
    what is not an address says so under the field, and a plain-HTTP URL
    outside the home network is warned of. A plain answer to an address
    typed without http:// adds nothing and is said so; typed with it, the
    server is added after a question, its focus on Cancel, which adds
    nothing and leaves what was typed (AP AppPages v2.2, Block 31,
    D57-A). The server added is a LAN server for a private address."""
    lan = "http://192.168.1.20:8099/"
    page = open_connect(new_context, guard, watch, {"servers": [], "answers": {lan: {"node": NODE2}}})
    assert page_link(page, "add").get_attribute("aria-current") == "page", "an empty list opens at the Add page"
    address = page.locator("#add-address")
    address.fill("not an address!")
    page.locator("#add-form button[type=submit]").click()
    page.locator("#add-msg.bad").wait_for()
    assert page.locator("#add-msg .result-x").count() == 0 and not page.evaluate("document.getElementById('add-msg').classList.contains('result-closable')"), \
        "the line under the field is a hint: no ×"

    address.fill("http://203.0.113.5/")
    assert page.locator("#add-warn").is_visible(), "plain HTTP outside the home network is warned of"
    address.fill("192.168.1.20:8099")
    assert not page.locator("#add-warn").is_visible(), "a private address is not"
    page.locator("#add-form button[type=submit]").click()
    wait_toast(page, page_text(page, "connect.plainFound", address="192.168.1.20:8099"), bad=True)
    assert ["probe", ["https://192.168.1.20:8099/", lan], ""] in bridge_calls(page, "probe"), "HTTPS is tried first"
    assert bridge_calls(page, "save") == [] and page.locator("#move-dialog").is_hidden(), "nothing added and nothing asked"
    assert address.input_value() == "192.168.1.20:8099", "what was typed stays"
    close_toasts(page)

    address.fill(lan)
    page.locator("#add-form button[type=submit]").click()
    ask = page.locator("#move-dialog")
    ask.wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.plainAdd", address="192.168.1.20:8099")
    assert page.locator("#move-title").is_hidden() and ask.get_attribute("aria-labelledby") == "move-text", "the question is its text alone"
    assert page.locator("#move-no").inner_text() == page_text(page, "action.cancel")
    assert page.locator("#move-yes").inner_text() == page_text(page, "connect.plainAddYes")
    assert page.locator("#move-yes").get_attribute("class") == "amber", "it goes against advice"
    assert page.evaluate("document.activeElement.id") == "move-no", "the focus is on the button that does not add"
    assert bridge_calls(page, "save") == [], "nothing saved before the answer"
    assert_axe(page, "the question of plain HTTP")
    page.locator("#move-no").click()
    ask.wait_for(state="hidden")
    assert wait_until(page, "!document.querySelector('#add-form button[type=submit]').disabled", 3), "the Add ends"
    assert bridge_calls(page, "save") == [] and address.input_value() == lan, "Cancel adds nothing and leaves what was typed"
    page.locator("#add-form button[type=submit]").click()
    ask.wait_for(state="visible")
    page.locator("#move-yes").click()
    wait_toast(page, "192.168.1.20:8099")
    assert page.locator("#add-msg").is_hidden(), "the line under the field is taken back"
    saved = bridge_calls(page, "save")[-1][1]
    assert saved["lan"] == lan and saved["remote"] == "" and saved["node"] == NODE2, f"added as a LAN server: {saved}"
    assert saved["start"] is True, "the first server added opens at start (AP MobileApp, D43-A)"
    assert address.input_value() == "", "the address is cleared"
    wait_state(page, "192.168.1.20:8099", STATE[case.lang]["lan"])
    assert not page.locator("#servers-empty").is_visible()
    assert page.locator("#add").is_hidden(), "the Add card closes once a server is added"
    assert page.evaluate("document.activeElement.classList.contains('server-open')"), "and the new server's row takes the focus"


def copy_fingerprint(page, sel, value, key):
    """The fingerprint of sel copies, by a tap and by its copy icon beside
    it (its left edge within 8 px of the text's right edge); the text keeps
    its own text as its accessible name (copies, keeps_text), and the
    icon's name and the text's tooltip are the page's text of key: the
    whole name for connect.fpCopyOld and connect.fpCopyNew, and "Copy"
    with the fact's label for connect.cert.fingerprint (copy.what). Then
    "Copied" shows beside the icon, in the open sheet where there is one
    (wait_bubble_at fails a bubble left under a modal; AP AppPages,
    Block 1)."""
    assert page.locator(sel).inner_text() == value, f"{sel}: the fingerprint's text as it was"
    name = page_text(page, "copy.what", what=page_text(page, key)) if key == "connect.cert.fingerprint" else page_text(page, key)
    copies(page, sel, value, name, keeps_text=True)
    t, i = boxes(page, sel, sel + " + .copy-icon")
    assert 0 <= i["x"] - (t["x"] + t["width"]) <= 8, f"{sel}: its icon beside it, not at the row's end: {t} {i}"
    where = wait_bubble_at(page, sel + " + .copy-icon", page_text(page, "copy.done"))
    assert where in ("above", "below"), f"{sel}: Copied beside its icon: {where}"


def test_connect_fingerprint_sheet(new_context, case, watch, guard):
    """A saved server with no certificate pinned that shows a self-signed one
    opens the fingerprint sheet at a tap: Cancel trusts nothing; Trust pins
    it and the server opens (a new server is asked for its password or its
    fingerprint instead, AP AppPages v2.2, Block 31). When the server's certificate changes, the row says so, and a tap
    shows the old and the new fingerprint, and opens the server once the
    new one is trusted."""
    config = {"servers": [server("s1", "home.example.net", NODE1, remote=HOME_REMOTE)],
              "answers": {HOME_REMOTE: {"node": NODE1, "fingerprint": FP1, "self_signed": True}}}
    page = open_connect(new_context, guard, watch, config)
    grant_clipboard(page)
    dlg = page.locator("#fp-dialog")
    wait_state(page, "home.example.net", STATE[case.lang]["cert"])
    row(page, "home.example.net").locator(".server-open").click()
    dlg.wait_for(state="visible")
    assert page.locator("#fp-title").inner_text() == FP_TITLE[case.lang]
    assert page.locator("#fp-new").inner_text() == FP1, "the sheet shows the server's fingerprint"
    assert not page.locator("#fp-old-row").is_visible(), "and no earlier one"
    command = page.locator("#fp-compare .tls-command")
    assert command.inner_text() == "massimo tls show", "the sheet's command is drawn as copyable code (AP MobileApp, D194-D)"
    assert "monospace" in command.evaluate("(e) => getComputedStyle(e).fontFamily"), "in monospace"
    assert page.locator("#fp-compare").inner_text() != "massimo tls show", "inside its sentence"
    grant_clipboard(page)
    command.click()
    assert wait_until(page, "navigator.clipboard.readText().then((t) => t === 'massimo tls show')", 3), "a click copies the command"
    named_buttons(page, "the fingerprint sheet")
    assert_axe(page, "the fingerprint sheet")
    copy_fingerprint(page, "#fp-new", FP1, "connect.fpCopyNew")
    page.locator("#fp-cancel").click()
    dlg.wait_for(state="hidden")
    assert bridge_calls(page, "trust") == [], "Cancel trusts nothing"

    row(page, "home.example.net").locator(".server-open").click()
    dlg.wait_for(state="visible")
    assert page.locator("#fp-new-label").inner_text() == page_text(page, "connect.fpNew"), "the certificate's label"
    page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3), "the server opens once trusted"
    sid = "s1"
    assert bridge_calls(page, "trust") == [["trust", sid, FP1]], "the fingerprint is pinned"
    wait_state(page, "home.example.net", STATE[case.lang]["remote"])

    page.evaluate(f"window.__fakeBridgeConfig.answers[{HOME_REMOTE!r}].fingerprint = {FP2!r}")
    page.locator("#probe-btn").click()
    wait_state(page, "home.example.net", STATE[case.lang]["cert"])
    row(page, "home.example.net").locator(".server-open").click()
    dlg.wait_for(state="visible")
    assert page.locator("#fp-title").inner_text() == FP_CHANGED[case.lang]
    assert page.locator("#fp-old").inner_text() == FP1 and page.locator("#fp-new").inner_text() == FP2, \
        "the old and the new fingerprint"
    assert_axe(page, "the changed certificate's sheet")
    copy_fingerprint(page, "#fp-old", FP1, "connect.fpCopyOld")
    copy_fingerprint(page, "#fp-new", FP2, "connect.fpCopyNew")
    page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2", 3), "the server opens once trusted"
    assert bridge_calls(page, "trust")[-1] == ["trust", sid, FP2]
    assert bridge_calls(page, "open")[-1] == ["open", sid, HOME_REMOTE]


# the fingerprints of two CA keys, as `massimo tls show` writes one (AP ServerTrust)
CA1 = "SHA256:" + "c" * 43
CA2 = "SHA256:" + "d" * 43


def test_connect_ca_sheet(new_context, case, watch, guard):
    """A certificate that the box's CA signed (AP ServerTrust, D1-A): the
    sheet shows the fingerprint of the CA's key, the one `massimo tls show`
    calls the box CA key, and trusting it trusts the certificate shown, the
    app pinning the CA with it. Server info shows the CA key's fingerprint,
    its name limit and the certificate's. Another CA's certificate asks
    nothing of a server that has a CA: the error alone (D39-D)."""
    config = {"servers": [server("s1", "home.example.net", NODE1, remote=HOME_REMOTE, fp=FP2)],
              "answers": {HOME_REMOTE: {"node": NODE1, "fingerprint": FP1, "self_signed": True, "ca": CA1,
                                        "ca_names": ["local", "home.example.net"], "ca_addresses": ["192.168.0.0/16"],
                                        "ca_excluded": [".co.uk"]}}}
    page = open_connect(new_context, guard, watch, config)
    grant_clipboard(page)
    dlg = page.locator("#fp-dialog")
    wait_state(page, "home.example.net", STATE[case.lang]["cert"])
    row(page, "home.example.net").locator(".server-open").click()
    dlg.wait_for(state="visible")
    assert page.locator("#fp-text").inner_text() == page_text(page, "connect.fpCaChangedText", address="home.example.net")
    assert page.locator("#fp-new-label").inner_text() == page_text(page, "connect.fpCA")
    # The page's language is set at its start; the sheet's texts are read as it is drawn (sheets.tsx), so a sheet asked
    # again after a change of language is in the new one (an open sheet does not follow it, as the page has no way to change it).
    for setting in ("de", "auto"):
        page.locator("#fp-cancel").click()
        dlg.wait_for(state="hidden")
        page.evaluate("async (s) => { await setLanguage(s); applyI18n(document); }", setting)
        row(page, "home.example.net").locator(".server-open").click()
        dlg.wait_for(state="visible")
        assert page.locator("#fp-new-label").inner_text() == page_text(page, "connect.fpCA"), f"the CA key's label in {setting}"
        assert page.locator("#fp-trust").inner_text() == page_text(page, "connect.trust"), f"the button in {setting}"
        if setting == "de":
            assert page.locator("#fp-new-label").inner_text() != "The server's CA key", "German, not English"
    assert page.locator("#fp-new-label").inner_text() == page_text(page, "connect.fpCA"), "still the CA key's label"
    assert page.locator("#fp-new").inner_text() == CA1, "the CA key's fingerprint, not the certificate's"
    assert "box CA key" in page.locator("#fp-compare").inner_text(), "the line of massimo tls show to compare it with"
    assert_axe(page, "the sheet of a certificate under the box's CA")
    copy_fingerprint(page, "#fp-new", CA1, "connect.fpCopyCA")
    page.locator("#fp-trust").click()
    sid = "s1"
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'trust')", 5)
    assert bridge_calls(page, "trust") == [["trust", sid, FP1]], "the certificate trusted, by which the app takes the CA it saw"
    wait_state(page, "home.example.net", STATE[case.lang]["remote"])
    assert sid in page.evaluate("window.__fakeBridge.probeIds"), "a saved server is probed by its id, with the app's own pin"

    panel = settings_of(page, "home.example.net", "info")
    sec = panel.locator(".server-certificate")
    assert sec.locator(".cert-ca").inner_text() == CA1 and sec.locator(".cert-fp").inner_text() == FP1, "the CA's and the certificate's"
    assert sec.locator(".cert-ca-names").inner_text() == "local, home.example.net, 192.168.0.0/16", "what the CA may sign for"
    assert sec.locator(".cert-ca-excluded").inner_text() == ".co.uk"
    assert "2027" in sec.locator(".cert-until").inner_text(), "the certificate's end"
    copy_fingerprint(page, ".server-certificate .cert-ca", CA1, "connect.fpCopyCA")
    assert_axe(page, "the Certificate section of a server with a CA")
    assert not page.evaluate(FITS, ".server-panel .server-certificate, .server-panel .server-certificate *"), "nothing cut"
    close_settings(row(page, "home.example.net"))

    page.evaluate(f"Object.assign(window.__fakeBridgeConfig.answers[{HOME_REMOTE!r}], {{fingerprint: {FP2!r}, ca: {CA2!r}}})")
    page.locator("#probe-btn").click()
    wait_state(page, "home.example.net", STATE[case.lang]["cert"])
    row(page, "home.example.net").locator(".server-open").click()
    wait_toast(page, page_text(page, "connect.caOther", address="home.example.net"), bad=True)
    assert dlg.is_hidden() and bridge_calls(page, "trust") == [["trust", sid, FP1]], "no question, and nothing more trusted"


@pytest.mark.parametrize("ca, said", [({"ca_fingerprint": CA1, "fp": FP1}, "connect.caOther"), ({"ca_learned": True}, "connect.caLearned")],
                         ids=["pinned", "learned"])
def test_connect_ca_server_asks_no_certificate_question(new_context, case, watch, guard, ca, said):
    """A server that has a CA, pinned or learned, asked no certificate
    question when its address shows another CA (AP ServerTrust, D39-D): the
    row says the certificate changed and Server info shows the new one,
    both as information; a tap says the error that the app does not go on,
    with the address, and shows no sheet, trusts nothing, opens nothing.
    Where the CA is confirmed, the error says that the CA is another; where
    the app holds only a key it learned (D40-A), that the certificate at the
    address is not proven to be the server's, which is true of the box's own
    certificate at the LAN address, the same CA or not."""
    home = server("s1", "Home", NODE1, remote=HOME_REMOTE)
    home.update(ca)
    config = {"servers": [home], "answers": {HOME_REMOTE: {"node": NODE1, "fingerprint": FP2, "self_signed": True, "ca": CA2}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["cert"])
    panel = settings_of(page, "Home", "info")
    sec = panel.locator(".server-certificate")
    assert sec.locator(".server-cert-changed").inner_text() == page_text(page, "connect.fpChangedTitle"), "said as information"
    assert sec.locator(".cert-fp-new").inner_text() == CA2, "the new CA key"
    assert sec.locator(".cert-fp-old").count() == (1 if "ca_fingerprint" in ca else 0), "the one trusted until now, where it is known"
    close_settings(row(page, "Home"))

    row(page, "Home").locator(".server-open").click()
    text = page_text(page, said, address="home.example.net")
    other = page_text(page, "connect.caLearned" if said == "connect.caOther" else "connect.caOther", address="home.example.net")
    assert "{address}" not in text and text != page_text(page, said, address="") and text != other, "the address filled into the message"
    wait_toast(page, text, bad=True)
    assert toast_cards(page, other).count() == 0, "not the other error"
    assert page.locator("#fp-dialog").is_hidden() and not page.evaluate("document.getElementById('fp-dialog').open"), "no certificate question"
    assert page.locator("#fp-trust").count() == 0 or page.locator("#fp-trust").is_hidden(), "no Trust"
    assert bridge_calls(page, "trust") == [] and bridge_calls(page, "open") == [] and bridge_calls(page, "save") == [], "nothing trusted, opened or saved"
    assert_axe(page, "the error of another CA")


def test_connect_ca_the_app_holds_is_no_question_either(new_context, case, watch, guard):
    """A server that has a CA in the app, which the list did not show yet:
    where the page asks the question and the app refuses the trust
    (`ca_kept`, D39-D), the same error is said, the list is read again, and
    nothing is trusted or opened."""
    home = server("s1", "Home", NODE1, remote=HOME_REMOTE, fp=FP1, trusted_at="2026-11-20T08:30:00Z")
    config = {"servers": [home], "answers": {HOME_REMOTE: {"node": NODE1, "fingerprint": FP2, "self_signed": True}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["cert"])
    page.evaluate(f"window.__fakeBridge.servers[0].ca_fingerprint = {CA1!r}")  # the app learned it meanwhile
    row(page, "Home").locator(".server-open").click()
    dlg = page.locator("#fp-dialog")
    dlg.wait_for(state="visible")
    page.locator("#fp-trust").click()
    wait_toast(page, page_text(page, "connect.caOther", address="home.example.net"), bad=True)
    assert bridge_calls(page, "trust") == [["trust", "s1", FP2]] and bridge_calls(page, "open") == [], "refused, and nothing opened"
    assert page.evaluate("window.__fakeBridge.servers[0].fp") == FP1, "the certificate trusted stays"
    assert wait_until(page, "conn.servers[0].ca_fingerprint === " + json.dumps(CA1), 3), "the list shows the CA now"
    row(page, "Home").locator(".server-open").click()
    wait_toast(page, page_text(page, "connect.caOther", address="home.example.net"), bad=True)
    assert dlg.is_hidden(), "and from then on no question"


def test_connect_redirected(new_context, case, watch, guard):
    """A server that moved (D25-C): the app's probe answers with the address
    a redirect led to. A redirect that did not move the address for good
    asks, naming both addresses, and the address typed is saved; a saved
    server is opened at the target."""
    old, new = "https://old.example.net/", "https://new.example.net/"
    config = {"servers": [], "answers": {old: {"node": NODE1, "fingerprint": FP1, "self_signed": True, "moved_to": new}}}
    config["answers"][new] = {"node": NODE1, "fingerprint": FP1, "self_signed": True}
    page = open_connect(new_context, guard, watch, config)
    page.locator("#add-address").fill("old.example.net")
    page.locator("#add-form button[type=submit]").click()
    compared(page)
    assert page.locator("#signin-moved").inner_text() == page_text(page, "connect.fpMoved", **{"from": origin(old), "address": origin(new)})
    assert_axe(page, "the comparison of a redirect's target")
    give(page, FP1)
    wait_toast(page, "old.example.net")
    assert ["probe", [old], FP1] in bridge_calls(page, "probe"), "the address typed, probed with the certificate trusted"
    assert bridge_calls(page, "save")[-1][1]["remote"] == old, "after a question the address typed is saved"
    assert bridge_calls(page, "trust")[-1][2:] == [FP1, True], "trusted for the server being added"
    wait_state(page, "old.example.net", STATE[case.lang]["remote"])
    row(page, "old.example.net").locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3), "the server opens"
    assert bridge_calls(page, "open")[-1][2] == new, "at the address the redirect led to, which the app checked"


def test_connect_redirected_later(new_context, case, watch, guard):
    """An address whose own certificate is trusted first and that only then
    redirects, to another host: the redirect is asked about too, and both
    certificates are the server's."""
    old, new = "https://old.example.net/", "https://new.example.net/"
    config = {"servers": [], "answers": {old: {"node": NODE1, "fingerprint": FP1, "self_signed": True}}}
    page = open_connect(new_context, guard, watch, config)
    dlg = page.locator("#fp-dialog")
    page.locator("#add-address").fill(old)
    page.locator("#add-form button[type=submit]").click()
    compared(page)
    # from then on the address answers as its target does, with that certificate
    move = f"Object.assign(window.__fakeBridgeConfig.answers[{old!r}], {{moved_to: {new!r}, fingerprint: {FP2!r}, self_signed: false}})"
    back = f"Object.assign(window.__fakeBridgeConfig.answers[{old!r}], {{moved_to: '', fingerprint: {FP1!r}, self_signed: true}})"
    page.evaluate(move)
    give(page, FP1)
    dlg.wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('#fp-new').innerText === {FP2!r}", 3), "the target's sheet"
    assert page.locator("#fp-title").inner_text() == page_text(page, "connect.movedTitle")
    page.locator("#fp-cancel").click()
    wait_toast(page, page_text(page, "connect.movedNotAdded"), bad=True)
    assert bridge_calls(page, "save") == [], "Cancel adds nothing"

    page.evaluate(back)
    page.locator("#add-form button[type=submit]").click()
    compared(page)
    page.evaluate(move)
    give(page, FP1)
    dlg.wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('#fp-new').innerText === {FP2!r}", 3), "the target's sheet"
    page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'trust').length === 2", 3), "both trusted"
    assert bridge_calls(page, "save")[0][1]["remote"] == old, "the address typed"
    sid = page.evaluate("window.__fakeBridge.servers[0].id")
    assert bridge_calls(page, "trust") == [["trust", sid, FP1, True], ["trust", sid, FP2]]


@pytest.mark.parametrize("redirect", [
    ("http://old.example.net/", "https://old.example.net:8443/", False, True),  # over plain HTTP
    ("https://old.example.net/", "https://new.example.net/", True, True),  # for good, to another host
    ("https://old.example.net/", "https://old.example.net:8443/", False, True),  # a 302
    ("https://old.example.net/", "https://old.example.net:8443/", True, False),  # for good, on the same host
], ids=["plain", "other-host", "temporary", "same-host"])
def test_connect_add_redirected(new_context, case, watch, guard, redirect):
    """At the first contact too (D25-C), with certificates the phone trusts:
    the target's address is saved without a question only where the address
    moved for good on the same host; else the sheet names both and the
    address typed is saved, but for a typed http:// that leads to https://
    on the same host, whose target is saved."""
    old, new, for_good, asks = redirect
    config = {"servers": [], "answers": {old: {"node": NODE1, "fingerprint": FP1, "moved_to": new, "moved_for_good": for_good}}}
    config["answers"][new] = {"node": NODE1, "fingerprint": FP1}
    page = open_connect(new_context, guard, watch, config)
    dlg = page.locator("#fp-dialog")
    page.locator("#add-address").fill(old)
    page.locator("#add-form button[type=submit]").click()
    if asks:
        dlg.wait_for(state="visible")
        moved = page_text(page, "connect.fpMoved", **{"from": origin(old), "address": origin(new)})
        host = new.split("//")[1].rstrip("/")
        assert page.locator("#fp-text").inner_text() == moved + " " + page_text(page, "connect.movedText", address=host)
        assert page.locator("#fp-title").inner_text() == page_text(page, "connect.movedTitle")
        assert_axe(page, "the question of a redirect")
        assert bridge_calls(page, "save") == [], "nothing is saved before the answer"
        page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the server is added"
    saved = bridge_calls(page, "save")[0][1]
    # typed http:// that leads to https:// on the same host: the target is saved (AP AppPages v2.2, Block 31, D57-A)
    stepped = old.startswith("http:")
    assert saved["remote"] == (new if stepped or not asks else old), f"saved: {saved}"
    if not asks:
        assert dlg.is_hidden() and bridge_calls(page, "trust") == [], "no question and nothing to pin"
    elif stepped:
        wait_toast(page, "old.example.net")
        assert page.locator("#move-dialog").is_hidden() and bridge_calls(page, "trust") == [], "no question of plain HTTP, nothing beside"
    else:
        sid = page.evaluate("window.__fakeBridge.servers[0].id")
        assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'trust')", 3), "the target's certificate"
        assert bridge_calls(page, "trust") == [["trust", sid, FP1]], "trusted for that target alone"


def test_connect_settings(new_context, case, watch, guard):
    """A server's settings open under its row from its ⋯ and a long press
    (the context menu) opens the ⋯, the panel taking the focus and not
    its name's field, which would open a phone's keyboard (AP MobileApp,
    F17): when the fingerprint is asked is saved, Open at start is on at
    one server at most (D43-A), the notification switch is there where
    the app has push, a server without a kept login offers no Turn off,
    and Remove server… asks from the ⋯ and forgets the server; the panel
    has no Remove section of its own (AP AppPages v1.2, Block 12, D23-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN, start=True)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "push": True}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    home = row(page, "Home")
    # a long press opens the row's ⋯, where it opened the settings (D18-A)
    home.locator(".server-open").click(button="right")
    home.locator(".server-menu-settings").wait_for(state="visible")
    assert home.locator("details.dots[open]").count() == 1, "the ⋯ is open"
    page.keyboard.press("Escape")
    home.locator(".server-menu-settings").wait_for(state="hidden")
    panel = home.locator(".server-panel")
    assert panel.count() == 0, "a long press opens no panel"
    open_settings(home)
    panel.wait_for(state="visible")
    assert page.evaluate("document.activeElement.classList.contains('server-panel')"), "the panel takes the focus, not a field"
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    assert page.evaluate("document.activeElement === document.querySelector(\".server-row[data-id='s1'] .server-menu-btn\")"), "the focus back on the ⋯"
    open_settings(home)
    panel.wait_for(state="visible")
    assert page.evaluate("document.activeElement.classList.contains('server-panel')"), "the panel takes the focus again"
    assert panel.locator("input[name=push]").count() == 1, "the notification switch, the app having push"
    assert panel.locator("input").first.input_value() == "Home"
    assert not panel.locator("input[name=start]").is_checked(), "Open at start is another server's"
    named_buttons(page, "a server's settings")
    assert_axe(page, "a server's settings")

    assert panel.locator("select[name=ask]").input_value() == "start", "when the app starts, until the user chooses"
    assert panel.locator(".server-login-off").count() == 0 and home.locator(".server-menu-forget").count() == 0, "no kept login, no Turn off"
    panel.locator("select[name=ask]").select_option("return")
    panel.locator("label.switch", has=page.locator("input[name=start]")).locator(".slider").click()
    panel.locator("button[type=submit]").click()
    panel.wait_for(state="detached")
    saved = bridge_calls(page, "save")[-1][1]
    assert saved["ask"] == "return" and saved["id"] == "s1" and saved["lan"] == HOME_LAN and "biometric" not in saved, f"the choice is saved: {saved}"
    assert saved["start"] is True, f"Open at start is saved: {saved}"
    assert page.evaluate("window.__fakeBridge.servers.map((s) => s.start)") == [True, False], "and is off at the other server"
    wait_toast(page, "Home")
    open_settings(row(page, "Cabin"))
    cabin_panel = row(page, "Cabin").locator(".server-panel")
    cabin_panel.wait_for(state="visible")
    assert not cabin_panel.locator("input[name=start]").is_checked(), "the list read again: Cabin no longer opens at start"
    cabin_panel.locator(".server-close").click()
    cabin_panel.wait_for(state="detached")

    open_settings(home)
    close_toasts(page)  # at 390 px it covers the panel's foot
    assert panel.locator("select[name=ask]").input_value() == "return", "and shown as saved"
    assert panel.locator("input[name=start]").is_checked()
    # Remove server is the row's ⋯, not a section of the panel (D23-A)
    assert panel.locator(".server-remove, .server-remove-box, .server-remove-hint").count() == 0, "no Remove section in the panel"
    named_buttons(page, "a server's settings")
    assert_axe(page, "a server's settings")
    remove_via_menu(panel)
    question = page.locator(".float.confirm-box")
    question.wait_for(state="visible")
    assert REMOVE_QUESTION[case.lang] in question.inner_text(), f"its question as before: {question.inner_text()!r}"
    assert panel.locator(".server-connection > .actions button[type=submit]").is_visible(), "asked from the ⋯, the panel stays"
    page.locator(".float.confirm-box .confirm-no").click()
    question.wait_for(state="detached")
    assert page.evaluate("document.activeElement.classList.contains('server-menu-btn')"), "No gives the focus back to the ⋯"
    remove_via_menu(panel)
    page.locator(".confirm-box .confirm-yes").click()
    home.wait_for(state="detached")
    assert bridge_calls(page, "remove") == [["remove", "s1", HOME_LAN]], "at the address the probe chose"
    wait_toast(page, "Home")
    assert page.evaluate("document.activeElement === document.querySelector(\".server-row[data-id='s2'] .server-menu-btn\")"), \
        "the focus goes on to the ⋯ of the row beside"


def ask_yes(page):
    """Answers Yes to the question the page has just asked in the shared
    floating box (Remove server, Forget login, Forget all, Sign out of all)."""
    box = page.locator(".float.confirm-box")
    box.wait_for()
    box.locator(".confirm-yes").click()


REMOVE_QUESTION = {"en": "Remove Home from the app, with its sign-in?", "de": "Home mit seiner Anmeldung aus der App entfernen?"}
SHOW_OFF = {"en": "Off until the server answers", "de": "Aus, bis der Server antwortet"}


def test_connect_discovery(new_context, case, watch, guard):
    """A search lists the servers it finds that are not in the list, and
    one is added from there; a saved server found at another LAN address
    than the one that did not answer takes that address, at Use it of
    the move sheet."""
    moved = "http://192.168.1.11:8099/"
    found = "https://192.168.1.30:8099/"
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN)],
        "answers": {moved: {"node": NODE1}, found: {"node": NODE3}},
        "found": [{"name": "Home", "host": "192.168.1.11", "port": 8099, "node": NODE1, "version": "v0.0.0-test", "tls": False, "fp": ""},
                  {"name": "massimo-box", "host": "192.168.1.30", "port": 8099, "node": NODE3, "version": "v0.0.0-test", "tls": True, "fp": ""}],
    }
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'discover')", 3), "the page searches at its start, for the list too"
    assert bridge_calls(page, "discover") == [["discover", 5000]]
    assert page.locator("#add").is_hidden(), "the Add card waits for the ☰"
    page.locator("#move-dialog").wait_for(state="visible")
    page.locator("#move-yes").click()
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the first search ends"
    open_add(page)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === 2", 3), "the Add card searches as it opens"
    box = page.locator(".found-server", has_text="massimo-box")
    box.wait_for()
    assert page.locator(".found-server").count() == 1, "a saved server is not offered again"
    assert box.locator(".found-where").inner_text() == "192.168.1.30:8099"
    open_page(page, "servers")  # the list is the Servers page's
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert page.evaluate("window.__fakeBridge.servers[0].lan") == moved, "the LAN address that changed is taken"
    assert row(page, "Home").locator(".server-where").inner_text() == "192.168.1.11:8099"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    before = discovers(page)
    open_add(page)
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === {before + 1}", 3), "each opening of the Add page searches"
    box = page.locator(".found-server", has_text="massimo-box")
    box.wait_for()

    box.locator(".found-add").click()
    box.wait_for(state="detached")
    saved = bridge_calls(page, "save")[-1][1]
    assert saved["name"] == "massimo-box" and saved["lan"] == found and saved["node"] == NODE3, f"added from the search: {saved}"
    assert saved["start"] is False, "only the first server opens at start"
    wait_state(page, "massimo-box", STATE[case.lang]["lan"])
    assert page.locator("#add").is_hidden() and page_link(page, "servers").get_attribute("aria-current") == "page", "Servers shows once a server is added"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "its search ends"
    page.locator("#search-btn").click()
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === {before + 3}", 3), "Search again"


NODE4 = "44444444-4444-4444-8444-444444444444"


def advert(name, host, port, node, tls):
    """A service discovery finds at host and port, with TLS or without."""
    return {"name": name, "host": host, "port": port, "node": node, "version": "v0.0.0-test", "tls": tls, "fp": ""}


def test_connect_discovery_moves_never_weaken(new_context, case, watch, guard):
    """A saved server that does not answer at its LAN address takes the
    address discovery found it at only where that keeps it as safe as it
    was: a pinned server moves to an https address that answers with its
    node and its pinned certificate, never to one with another
    certificate, nor from its https LAN address to http; a server with no
    LAN address beside an https remote one never takes an http one, which
    is not even probed (review finding H7)."""
    a_old, a_new = "https://192.168.1.10:8443/", "https://192.168.1.11:8443/"
    b_new = "http://192.168.1.21:8099/"
    c_old, c_new = "https://192.168.1.30:8443/", "http://192.168.1.31:8099/"
    d_old, d_new = "https://192.168.1.40:8443/", "https://192.168.1.41:8443/"
    config = {
        "servers": [server("s1", "Pinned", NODE1, lan=a_old, fp=FP1), server("s2", "Plain", NODE2, remote=HOME_REMOTE),
                    server("s3", "Cabin", NODE3, lan=c_old, fp=FP2), server("s4", "Office", NODE4, lan=d_old, fp=FP2)],
        "answers": {a_new: {"node": NODE1, "fingerprint": FP1, "self_signed": True},
                    HOME_REMOTE: {"node": NODE2},
                    b_new: {"node": NODE2},
                    c_new: {"node": NODE3},
                    d_new: {"node": NODE4, "fingerprint": FP1, "self_signed": True}},
        # the refusals first: by the time the last one moved, the others were decided
        "found": [advert("Office", "192.168.1.41", 8443, NODE4, True), advert("Plain", "192.168.1.21", 8099, NODE2, False),
                  advert("Cabin", "192.168.1.31", 8099, NODE3, False), advert("Pinned", "192.168.1.11", 8443, NODE1, True)],
    }
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, f"window.__fakeBridge.servers[0].lan === {a_new!r}", 5), "the pinned server moves to an https address under its pin"
    assert ["probe", [a_new], FP1] in bridge_calls(page, "probe"), "probed with its pin before the move"
    assert ["probe", [d_new], FP2] in bridge_calls(page, "probe"), "the pinned server is probed with its pin at the address found"
    wait_state(page, "Pinned", STATE[case.lang]["lan"])
    lans = page.evaluate("window.__fakeBridge.servers.map((s) => s.lan)")
    assert lans == [a_new, "", c_old, d_old], f"nothing else moved: {lans}"
    assert [c[1]["id"] for c in bridge_calls(page, "save")] == ["s1"], "and nothing else was saved"
    assert probes_started(page, b_new) == 0, "an http address for a server with an https one is not even probed"
    assert probes_started(page, c_new) == 0, "nor an http one for a pinned server"
    assert bridge_calls(page, "trust") == [], "no certificate is pinned"
    assert page.locator("#move-dialog").is_hidden(), "a pinned server moves without a question, and a refusal asks none"


def test_connect_discovery_moves_plain_lan_beside_https_remote(new_context, case, watch, guard):
    """A server whose LAN address is plain http, beside an https remote
    one, takes the plain address discovery found it at once a probe there
    answers with its node, pinned or not, the probe without the pin, which
    covers only https (the owner's decision of 2026-12-11, review finding
    H7), each at Use it of the move sheet, since no pin proves a plain
    address (H7-move: A): one sheet at a time, the other asked at its next
    probe; one whose probe answers with another node does not move."""
    proxy_old, proxy_new = "http://192.168.1.60:8099/", "http://192.168.1.61:8099/"
    mixed_old, mixed_new = "http://192.168.1.70:8099/", "http://192.168.1.71:8099/"
    other_old, other_new = "http://192.168.1.80:8099/", "http://192.168.1.81:8099/"
    proxy_remote, mixed_remote = "https://proxy.example.net/", "https://mixed.example.net/"
    config = {
        "servers": [server("s1", "Proxy", NODE1, lan=proxy_old, remote=proxy_remote),
                    server("s2", "Mixed", NODE2, lan=mixed_old, remote=mixed_remote, fp=FP1),
                    server("s3", "Other", NODE3, lan=other_old)],
        "answers": {proxy_new: {"node": NODE1}, mixed_new: {"node": NODE2}, other_new: {"node": NODE4},
                    mixed_remote: {"node": NODE2, "fingerprint": FP1, "self_signed": True}},
        # the refusal first: by the time the last one moved, it was decided
        "found": [advert("Other", "192.168.1.81", 8099, NODE3, False), advert("Mixed", "192.168.1.71", 8099, NODE2, False),
                  advert("Proxy", "192.168.1.61", 8099, NODE1, False)],
    }
    page = open_connect(new_context, guard, watch, config)
    sheet = page.locator("#move-dialog")
    sheet.wait_for(state="visible")
    assert page.locator("#move-title").inner_text().startswith("Mixed"), "the pinned one with a plain LAN address is asked for first"
    assert ["probe", [mixed_new], ""] in bridge_calls(page, "probe"), "probed without the pin, which covers only https, before it is asked"
    assert bridge_calls(page, "save") == [], "nothing moved before the tap"
    page.locator("#move-yes").click()
    assert wait_until(page, f"window.__fakeBridge.servers[1].lan === {mixed_new!r}", 5), "a pinned one whose LAN address is plain moves"
    assert page.evaluate("window.__fakeBridge.servers[0].lan") == proxy_old, "the other not moved while the first sheet showed"
    page.locator("#probe-btn").click()  # its next probe asks
    sheet.wait_for(state="visible")
    assert page.locator("#move-title").inner_text().startswith("Proxy")
    page.locator("#move-yes").click()
    assert wait_until(page, f"window.__fakeBridge.servers[0].lan === {proxy_new!r}", 5), "plain at home beside a TLS proxy outside moves"
    assert ["probe", [mixed_new], ""] in bridge_calls(page, "probe"), "probed without the pin, which covers only https"
    assert ["probe", [other_new], ""] in bridge_calls(page, "probe"), "the address found is probed"
    wait_state(page, "Proxy", STATE[case.lang]["lan"])
    lans = page.evaluate("window.__fakeBridge.servers.map((s) => s.lan)")
    assert lans == [proxy_new, mixed_new, other_old], f"another node's answer moves nothing: {lans}"
    assert sorted(c[1]["id"] for c in bridge_calls(page, "save")) == ["s1", "s2"], "and nothing else was saved"
    assert page.evaluate("window.__fakeBridge.servers[1].fp") == FP1, "the pin is kept"
    assert bridge_calls(page, "trust") == [], "no certificate is pinned"


def test_connect_discovery_asks_before_moving(new_context, case, watch, guard):
    """A saved server with no pinned certificate, found at another LAN
    address that answers with its node, is asked for in the move sheet,
    which names it and both addresses, and nothing is saved before the
    tap; Not now saves nothing, and the same address is not asked again
    at the next probe nor the next search, until the page loads again;
    Use it saves it (H7-move: A, review finding H7)."""
    moved = "http://192.168.1.11:8099/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {moved: {"node": NODE1}},
              "found": [advert("Home", "192.168.1.11", 8099, NODE1, False)]}
    page = open_connect(new_context, guard, watch, config)
    sheet = page.locator("#move-dialog")
    sheet.wait_for(state="visible")
    assert "Home" in page.locator("#move-title").inner_text()
    text = page.locator("#move-text").inner_text()
    assert "192.168.1.11:8099" in text and "192.168.1.10:8099" in text, f"both addresses: {text!r}"
    assert ["probe", [moved], ""] in bridge_calls(page, "probe"), "probed before it is asked"
    assert bridge_calls(page, "save") == [], "nothing is saved before the tap"
    assert page.evaluate("document.activeElement.id") == "move-no", "Not now has the focus"
    named_buttons(page, "the move sheet")
    assert_axe(page, "the move sheet")
    page.locator("#move-no").click()
    sheet.wait_for(state="hidden")
    assert bridge_calls(page, "save") == [], "Not now saves nothing"

    asked = probes_started(page, moved)
    before = probes_started(page, HOME_LAN)
    page.locator("#probe-btn").click()
    assert probe_started(page, HOME_LAN, before), "probed again"
    assert wait_until(page, ALL_PROBED, 5)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the first search ends"
    open_add(page)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === 2", 3), "the Add card searches"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "and its search ends"
    assert sheet.is_hidden(), "not asked again"
    assert probes_started(page, moved) == asked, "nor probed there again"
    assert bridge_calls(page, "save") == []

    page.reload()
    sheet.wait_for(state="visible")
    page.locator("#move-yes").click()
    assert wait_until(page, f"window.__fakeBridge.servers[0].lan === {moved!r}", 5), "Use it saves the address found"
    wait_state(page, "Home", STATE[case.lang]["lan"])


KNOWN_NOT_CHANGED = {"en": "is in the list already, and Add changes nothing of it", "de": "ist schon in der Liste, und Hinzufügen ändert nichts daran"}


def add_typed(page, address):
    """Adds the address typed in the Add card."""
    page.locator("#add-address").fill(address)
    page.locator("#add-form button[type=submit]").click()


def test_connect_add_of_a_saved_server_changes_nothing(new_context, case, watch, guard):
    """Add, at an address that answers with a saved server's node,
    changes nothing of that server, neither an address nor its pinned
    certificate, and says so: a self-signed one given by its fingerprint, an
    http address in an empty slot. The one address it takes fills an
    empty slot of a pinned server, where it answers with the server's
    node and its very certificate (review finding M60)."""
    impostor = "https://192.168.1.50:8443/"
    plain = "http://192.168.1.51:8099/"
    cabin_remote = "https://cabin.example.org/"
    cabin_lan = "https://192.168.1.52:8443/"
    config = {
        "servers": [server("s1", "Home", NODE1, remote=HOME_REMOTE), server("s2", "Cabin", NODE3, remote=cabin_remote, fp=FP1)],
        "answers": {HOME_REMOTE: {"node": NODE1},
                    cabin_remote: {"node": NODE3, "fingerprint": FP1, "self_signed": True},
                    impostor: {"node": NODE1, "fingerprint": FP2, "self_signed": True},
                    plain: {"node": NODE1},
                    cabin_lan: {"node": NODE3, "fingerprint": FP1, "self_signed": True}},
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["remote"])
    wait_state(page, "Cabin", STATE[case.lang]["remote"])
    open_add(page)
    dlg = page.locator("#fp-dialog")

    add_typed(page, impostor)
    give(page, FP2)
    said = wait_toast(page, KNOWN_NOT_CHANGED[case.lang], bad=True)
    assert "Home" in said, "the message names the saved server"
    assert HOME_REMOTE in said, "and the address it is saved at, so that a server that squats a node can be seen and removed (D67-A)"
    assert impostor not in said, "not the address the user asked for"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "a certificate compared goes to no saved server"
    close_toasts(page)

    add_typed(page, plain)
    wait_toast(page, KNOWN_NOT_CHANGED[case.lang], bad=True)
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "an http address fills no empty slot"
    close_toasts(page)

    add_typed(page, cabin_lan)
    wait_toast(page, "Cabin")
    assert not dlg.is_visible(), "the certificate pinned for it asks nothing"
    assert ["probe", [cabin_lan], FP1] in bridge_calls(page, "probe"), "probed with the server's own pin"
    assert [c[1]["id"] for c in bridge_calls(page, "save")] == ["s2"], "the pinned server alone takes an address"
    servers = page.evaluate("window.__fakeBridge.servers")
    assert servers[1]["lan"] == cabin_lan and servers[1]["fp"] == FP1, f"into its empty slot, its pin kept: {servers[1]}"
    assert servers[0]["lan"] == "" and servers[0]["fp"] == "", f"the other untouched: {servers[0]}"
    assert bridge_calls(page, "trust") == [], "no certificate is pinned anew"


def service(name, host, node, tls=True, port=8099):
    """A service discovery finds, as the adapter sends it, with TLS unless
    told otherwise: Add takes no plain answer from the found list (AP
    AppPages v2.2, Block 31, D57-A)."""
    return {"name": name, "host": host, "port": port, "node": node, "version": "v0.0.0-test", "tls": tls, "fp": ""}


def hear(page, name, host, node, tls=True, port=8099):
    """A found event, as discovery sends one."""
    page.evaluate("(svc) => window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'found', service: svc } }))",
                  service(name, host, node, tls, port))


def test_connect_found_list_holds_what_is_heard(new_context, case, watch, guard):
    """A row's Add adds the entry the list holds at the tap: a name heard
    again is the one Add sends (AP AppPages v2.2, Block 32, D43-A)."""
    attic = "https://192.168.1.30:8099/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}, attic: {"node": NODE3}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"

    hear(page, "Attic", "192.168.1.30", NODE3)
    row_attic = page.locator(".found-server", has_text="Attic")
    row_attic.wait_for()
    hear(page, "Attic Annex", "192.168.1.30", NODE3)
    page.locator(".found-server", has_text="Attic Annex").wait_for()
    assert page.locator(".found-server").count() == 1
    row_attic.locator(".found-add").click()
    row_attic.wait_for(state="detached")
    saved = bridge_calls(page, "save")[-1][1]
    assert saved["name"] == "Attic Annex" and saved["node"] == NODE3, f"the name heard last is added: {saved}"


def test_connect_found_list_one_row_an_address(new_context, case, watch, guard):
    """Two servers heard at one address leave one row, through several
    drawings, and its Add adds the server it shows (AP AppPages v2.2,
    Block 32, D43-A)."""
    cellar = "https://192.168.1.60:8099/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}, cellar: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    # a server heard at the address another was heard at: one row, the one heard last
    hear(page, "Cellar", "192.168.1.50", NODE2)
    page.locator(".found-server", has_text="Cellar").wait_for()
    hear(page, "Shed", "192.168.1.60", NODE4)
    page.locator(".found-server", has_text="Shed").wait_for()
    hear(page, "Cellar", "192.168.1.60", NODE2)
    for _ in range(3):
        hear(page, "Cellar", "192.168.1.60", NODE2)
        page.locator("#search-btn").click()
        assert wait_until(page, "!document.getElementById('search-btn').disabled", 3)
    assert wait_until(page, "document.querySelectorAll('.found-server').length === 1", 3), \
        f"one row an address: {page.locator('.found-server').all_inner_texts()}"
    shown = page.locator(".found-server")
    assert "Cellar" in shown.inner_text() and "192.168.1.60:8099" in shown.inner_text(), "the server heard last"
    shown.locator(".found-add").click()
    shown.wait_for(state="detached")
    saved = bridge_calls(page, "save")[-1][1]
    assert saved["name"] == "Cellar" and saved["node"] == NODE2 and saved["lan"] == cellar, f"the server shown is added: {saved}"


def test_connect_found_list_drops_a_saved_server(new_context, case, watch, guard):
    """A saved server heard at the address of a found entry takes that
    entry off the list (AP AppPages v2.2, Block 32, D43-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    hear(page, "Shed", "192.168.1.60", NODE3)
    page.locator(".found-server", has_text="Shed").wait_for()
    hear(page, "Home", "192.168.1.60", NODE1)
    assert wait_until(page, "document.querySelectorAll('.found-server').length === 0", 3), "the address is a saved server's now"
    assert page.evaluate("conn.found.length") == 0


def test_connect_found_plain_server_is_not_added(new_context, case, watch, guard):
    """A server announced without TLS has the badge "http" in the found
    list, and its Add adds nothing over plain HTTP: it says to type the
    address with http:// (AP AppPages v2.2, Block 31, D57-A)."""
    shed = "http://192.168.1.60:8099/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}, shed: {"node": NODE3}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    hear(page, "Shed", "192.168.1.60", NODE3, tls=False)
    found = page.locator(".found-server", has_text="Shed")
    found.wait_for()
    badge = found.locator(".flag")
    said = page_text(page, "connect.info.notPrivate")
    assert [badge.get_attribute("title"), badge.locator(".visually-hidden").inner_text().strip()] == [said, said]
    assert badge.inner_text().strip().startswith("http")
    assert_axe(page, "a found server without TLS")
    found.locator(".found-add").click()
    wait_toast(page, page_text(page, "connect.plainFound", address="192.168.1.60:8099"), bad=True)
    assert bridge_calls(page, "save") == [] and page.locator("#move-dialog").is_hidden(), "nothing added and nothing asked"
    assert found.count() == 1, "it stays in the list"


@pytest.mark.parametrize("first", [True, False], ids=["tls_first", "plain_first"])
def test_connect_found_list_keeps_the_tls_announcement(new_context, case, watch, guard, first):
    """An announcement without TLS never replaces one with TLS of the same
    node, in whichever order they come, and one with TLS replaces one
    without (AP AppPages v2.2, Block 31, D57-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    hear(page, "Shed", "192.168.1.60", NODE3, tls=first)
    page.locator(".found-server").wait_for()
    hear(page, "Shed", "192.168.1.60", NODE3, tls=not first)
    assert wait_until(page, "conn.found.length === 1 && conn.found[0].url.startsWith('https:')", 3), "the one with TLS"
    assert page.locator(".found-server").count() == 1
    assert page.locator(".found-server").get_attribute("data-url") == "https://192.168.1.60:8099/"
    assert page.locator(".found-server .flag").count() == 0, "no badge http"


@pytest.mark.parametrize("same_host", [True, False], ids=["same_host", "other_host"])
def test_connect_add_plain_redirect_without_the_scheme(new_context, case, watch, guard, same_host):
    """An address typed without a scheme whose plain answer redirects to
    https:// goes on at the target on the same host, with the target's
    questions, and the https:// address is saved; a redirect to another
    host is not followed, and is said with both addresses (AP AppPages
    v2.2, Block 31, D57-A)."""
    old = "http://old.example.net/"
    new = "https://old.example.net:8443/" if same_host else "https://new.example.net/"
    config = {"servers": [], "answers": {old: {"node": NODE1, "fingerprint": FP1, "moved_to": new}, new: {"node": NODE1, "fingerprint": FP1}}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, "old.example.net")
    if not same_host:
        wait_toast(page, page_text(page, "connect.fpMoved", **{"from": origin(old), "address": origin(new)}), bad=True)
        assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "nothing added"
        assert page.locator("#fp-dialog").is_hidden() and page.locator("#move-dialog").is_hidden(), "and nothing asked"
        return
    dlg = page.locator("#fp-dialog")
    dlg.wait_for(state="visible")
    host = "old.example.net:8443"
    assert page.locator("#fp-text").inner_text() == \
        page_text(page, "connect.fpMoved", **{"from": origin(old), "address": origin(new)}) + " " + page_text(page, "connect.movedText", address=host)
    page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the server is added"
    saved = bridge_calls(page, "save")[0][1]
    assert saved["remote"] == new and saved["lan"] == "", f"the https:// address: {saved}"
    assert page.locator("#move-dialog").is_hidden(), "no question of plain HTTP"
    assert bridge_calls(page, "trust") == [], "nothing trusted beside the address saved"


def test_connect_add_plain_redirect_to_an_untrusted_certificate(new_context, case, watch, guard):
    """An address typed without a scheme whose plain answer redirects to
    https:// on the same host, with a certificate of a box's CA that the
    phone does not trust: the sign-in that confirms it, and the
    https:// address is saved (AP AppPages v2.2, Block 31, D57-A)."""
    old, new = "http://old.example.net/", "https://old.example.net:8443/"
    answer = {"node": NODE1, "fingerprint": FP1, "self_signed": True, "ca": CA1}
    page = open_new_server(new_context, guard, watch, answers={old: dict(answer, moved_to=new), new: answer})
    add_typed(page, "old.example.net")
    page.locator("#signin-dialog").wait_for(state="visible")
    assert bridge_calls(page, "save") == [] and signin_calls(page) == [], "nothing is sent before the answer"
    sign_new(page)
    assert wait_until(page, "window.__fakeBridge.servers.length === 1", 10), "the server is added"
    saved = page.evaluate("window.__fakeBridge.servers[0]")
    assert saved["remote"] == new and saved["lan"] == "", f"the https:// address: {saved}"
    assert bridge_calls(page, "signInStart")[0][1] == new
    assert page.locator("#move-dialog").is_hidden(), "no question of plain HTTP"

def test_connect_add_takes_the_https_answer_over_an_earlier_plain_one(new_context, case, watch, guard):
    """A host typed alone that answers plainly at a usual port and with
    https:// at serve's is added at the https:// address (AP AppPages v2.2,
    Block 31, D57-A)."""
    plain, tls = "http://old.example.net/", "https://old.example.net:8099/"
    config = {"servers": [], "answers": {plain: {"node": NODE1}, tls: {"node": NODE1, "fingerprint": FP1}}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, "old.example.net")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the server is added"
    saved = bridge_calls(page, "save")[0][1]
    assert saved["remote"] == tls, f"the https:// answer: {saved}"
    assert page.locator("#move-dialog").is_hidden() and page.locator("#fp-dialog").is_hidden(), "and nothing asked"


def test_connect_found_server_without_a_node_leaves_the_list(new_context, case, watch, guard):
    """A server found without TLS and without a node, added through its
    redirect to https:// on the same host, leaves the found list (AP
    AppPages v2.2, Block 31, D57-A)."""
    old, new = "http://192.168.1.60:8099/", "https://192.168.1.60:8443/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, old: {"node": NODE3, "fingerprint": FP1, "moved_to": new}, new: {"node": NODE3, "fingerprint": FP1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    hear(page, "Shed", "192.168.1.60", "", tls=False)
    found = page.locator(".found-server", has_text="Shed")
    found.wait_for()
    found.locator(".found-add").click()
    page.locator("#fp-dialog").wait_for(state="visible")
    page.locator("#fp-trust").click()
    found.wait_for(state="detached")
    assert bridge_calls(page, "save")[0][1]["lan"] == new, "at the https:// address"


def test_connect_found_row_columns(new_context, case, watch, guard):
    """A found server's row is two columns, its badge there or not: the name,
    the badge beside or below it, and the address on a line of its own at
    the left, Add at the right, centred on the row's height; the address is
    one line wherever it fits its column (AP AppPages v2.2, Block 31,
    D58-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    rows = [("Shed", "192.168.1.60", NODE2, False), ("Massimo garden house", "192.168.100.160", NODE3, False),
            ("Holiday flat", "massimo-holiday-flat.local", NODE4, False), ("Attic", "192.168.1.20", "", True)]
    for name, host, node, tls in rows:
        hear(page, name, host, node, tls)
        page.locator(".found-server", has_text=name).wait_for()
    for name, host, _, tls in rows:
        m = page.locator(".found-server", has_text=name).evaluate("""(li) => {
            const box = (el) => el.getBoundingClientRect().toJSON();
            const q = (s) => li.querySelector(s);
            const where = q(".found-where");
            const text = document.createRange();
            text.selectNodeContents(where);
            const probe = where.cloneNode(true);
            probe.style.cssText = "position: absolute; white-space: nowrap";
            li.append(probe);
            const natural = probe.getBoundingClientRect().width;
            probe.remove();
            const order = [...li.querySelectorAll(".found-name, .flag, .found-where, .found-add")]
                .map((el) => el.matches(".flag") ? "flag" : [...el.classList].find((c) => c.startsWith("found-")));
            return { row: box(li), column: box(q(".list-row-text")), name: box(q(".found-name")), where: box(where),
                     add: box(q(".found-add")), flag: q(".flag") && box(q(".flag")), lines: text.getClientRects().length, natural, order };
        }""")
        row_, column, shown, where, add, flag = (m[k] for k in ("row", "column", "name", "where", "add", "flag"))
        assert add["left"] >= column["right"] and add["right"] <= row_["right"] + 0.5, f"{name}: Add at the right: {m}"
        assert abs((add["top"] + add["bottom"]) - (row_["top"] + row_["bottom"])) <= 2, f"{name}: Add centred: {m}"
        assert abs(where["left"] - shown["left"]) <= 0.5 and where["top"] >= shown["bottom"] - 0.5, f"{name}: the address below the name: {m}"
        assert m["lines"] == 1 or m["natural"] > column["width"], f"{name}: the address breaks only where it does not fit: {m}"
        assert (flag is None) == tls, f"{name}: the badge: {m}"
        if flag:
            assert where["top"] >= flag["bottom"] - 0.5 and (flag["left"] >= shown["right"] or flag["top"] >= shown["bottom"] - 0.5), f"{name}: the badge by the name: {m}"
        assert m["order"] == ["found-name", *([] if tls else ["flag"]), "found-where", "found-add"], f"{name}: in the order seen: {m['order']}"
        if host.startswith("192."):
            assert m["lines"] == 1, f"{name}: an address with its port is one line: {m}"
    assert_axe(page, "the found list's rows")


def test_connect_row_badge_http(new_context, case, watch, guard):
    """The badge "http" stands where the address found is plain, and where
    no address answers and every saved one is plain; not where one saved is
    https://, and a probe still running keeps what the last one found (AP
    AppPages v2.2, Block 31, D57-A)."""
    quiet, taken = "http://192.168.1.90:8099/", "http://192.168.1.92:8099/"
    servers = [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Quiet", NODE2, lan=quiet),
               server("s3", "Office", NODE3, lan=quiet.replace("90", "91"), remote=OFFICE_REMOTE), server("s4", "Shed", NODE4, lan=taken)]
    # another server answers at Shed's address
    config = {"servers": servers, "answers": {HOME_LAN: {"node": NODE1}, taken: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Quiet", st["offline"])
    wait_state(page, "Office", st["offline"])
    assert_plain_badge(page, "Home", True, "the address found is plain")
    assert_plain_badge(page, "Quiet", True, "no answer, every saved address plain")
    assert_plain_badge(page, "Office", False, "a saved address is https")
    assert_plain_badge(page, "Shed", True, "another server answers, plain")
    assert_axe(page, "rows with the badge http")
    said = page_text(page, "connect.info.notPrivate")
    for name, marked in (("Home", True), ("Quiet", True), ("Office", False), ("Shed", True)):
        panel = settings_of(page, name, "info")
        panel.locator(".server-node, .server-node-old").first.wait_for()
        line = panel.locator(".server-not-private")
        assert (line.all_inner_texts() == [said]) if marked else (line.count() == 0), f"{name}: Server info says it where the badge stands"
        close_settings(row(page, name))
    page.evaluate("() => { window.__fakeBridgeConfig.holdProbe = true; window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } })); }")
    assert wait_until(page, "Object.values(conn.probes).every((p) => p.state === 'probing')", 3), "the probes run"
    assert_plain_badge(page, "Home", True, "while its probe runs")
    assert_plain_badge(page, "Quiet", True, "while its probe runs")
    page.evaluate("window.__fakeBridge.releaseProbes()")


def test_connect_names(new_context, case, watch, guard):
    """A server added by its address is named by it, and its row shows
    the address once; the name discovery hears for its node replaces
    that name, heard before the server is added or after, while a name
    the user gave stays; a server found without a name shows its address
    once."""
    cellar = "https://192.168.1.20:8099/"
    attic = "https://192.168.1.30:8099/"
    config = {"servers": [], "answers": {cellar: {"node": NODE2}, attic: {"node": NODE3}},
              "found": [service("Attic", "192.168.1.30", NODE3), service("", "192.168.1.50", NODE1)]}
    page = open_connect(new_context, guard, watch, config)
    page.locator(".found-server", has_text="Attic").wait_for()
    nameless = page.locator(".found-server", has_text="192.168.1.50:8099")
    nameless.wait_for()
    assert nameless.locator(".found-where").is_hidden(), "a server found without a name shows its address once"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the first search ends"
    address = page.locator("#add-address")
    submit = page.locator("#add-form button[type=submit]")

    address.fill("192.168.1.20:8099")
    submit.click()
    wait_toast(page, "192.168.1.20:8099")
    by_address = row(page, "192.168.1.20:8099")
    by_address.wait_for()
    assert by_address.locator(".server-where").is_hidden(), "a server named by its address shows it once"

    open_add(page)  # closed once the first was added, and searching again
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the Add card's search ends"
    address.fill("192.168.1.30:8099")
    submit.click()
    wait_toast(page, "Attic")
    attic_row = row(page, "Attic")
    attic_row.wait_for()
    assert attic_row.locator(".server-where").inner_text() == "192.168.1.30:8099", "the address beside the name heard"
    assert page.locator(".found-server", has_text="Attic").count() == 0, "and it is no longer offered"

    page.evaluate(f"window.__fakeBridgeConfig.found = [{json.dumps(service('Cellar', '192.168.1.20', NODE2))}]")
    open_add(page)  # its search hears the name
    cellar_row = row(page, "Cellar")
    cellar_row.wait_for(state="attached")  # in the list, the Servers page's, while the Add page shows
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the second search ends"
    open_page(page, "servers")
    assert cellar_row.locator(".server-where").inner_text() == "192.168.1.20:8099"
    assert page.evaluate(f"window.__fakeBridge.servers.find((s) => s.node === {NODE2!r}).name") == "Cellar", "the name is saved"

    open_settings(cellar_row)
    panel = cellar_row.locator(".server-panel")
    panel.locator("input").first.fill("Basement")
    panel.locator("button[type=submit]").click()
    panel.wait_for(state="detached")
    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the Add page's search ends"
    searched = discovers(page)
    page.locator("#search-btn").click()
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === {searched + 1}", 3), "Search again"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the third search ends"
    open_page(page, "servers")
    assert row(page, "Basement").count() == 1 and row(page, "Cellar").count() == 0, "a name the user gave stays"
    assert page.evaluate(f"window.__fakeBridge.servers.find((s) => s.node === {NODE2!r}).name") == "Basement"
    assert_axe(page, "the names")


def test_connect_slow_save_keeps_another_panel(new_context, case, watch, guard):
    """A Save on its way closes its server's settings when it is done, and
    only while they are the open ones: the settings of another server
    opened meanwhile stay open, and show Open at start as the save left it
    (AP AppPages v2.2, Block 32, D42-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN, start=True)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "holdSave": True}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    home = row(page, "Home")
    open_settings(home)
    home.locator(".server-panel input").first.fill("Home sweet")
    flip_start(home)
    home.locator(".server-connection > .actions button[type=submit]").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the save is under way"
    cabin = row(page, "Cabin")
    open_settings(cabin)
    cabin.locator(".server-panel").wait_for()
    assert cabin.locator(".server-panel input[name=start]").is_checked(), "Cabin opens at start"
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, "Home sweet")
    assert page.evaluate("conn.open") == "s2", "the other server's settings are the open ones"
    assert cabin.locator(".server-panel").is_visible(), "and stay open when the save is done"
    assert home.locator(".server-panel").count() == 0, "the first server's are gone"
    assert not cabin.locator(".server-panel input[name=start]").is_checked(), "and Open at start is on at Home now, not here"
    close_settings(cabin)

    # the settings it was made for are closed when they are still the open ones
    page.evaluate("window.__fakeBridgeConfig.holdSave = false")
    open_settings(home)
    home.locator(".server-panel input").first.fill("Home again")
    home.locator(".server-connection > .actions button[type=submit]").click()
    home.locator(".server-panel").wait_for(state="detached")
    assert page.evaluate("conn.open") is None

    # and so are they where they were closed and opened again while it was on its way
    page.evaluate("window.__fakeBridgeConfig.holdSave = true")
    open_settings(home)
    home.locator(".server-panel input").first.fill("Home third")
    home.locator(".server-connection > .actions button[type=submit]").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === 3", 3)
    drop_settings(home)
    open_settings(home)
    home.locator(".server-panel").wait_for()
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, "Home third")
    assert page.evaluate("conn.open") is None and home.locator(".server-panel").count() == 0, "its own settings, opened again, close"


def test_connect_slow_save_keeps_what_was_typed_meanwhile(new_context, case, watch, guard):
    """The settings of another server kept open show Open at start as the
    save left it (it is off there now), but keep what the user typed in
    them while the save was on its way (AP AppPages v2.2, Block 32, D42-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN, start=True)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "holdSave": True}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    home = row(page, "Home")
    open_settings(home)
    flip_start(home)
    home.locator(".server-connection > .actions button[type=submit]").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the save is under way"
    cabin = row(page, "Cabin")
    open_settings(cabin)
    assert cabin.locator(".server-panel input[name=start]").is_checked(), "Cabin opens at start"
    cabin.locator(".server-panel input").first.fill("Cabin typed")
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, "Home")
    assert page.evaluate("conn.open") == "s2"
    assert not cabin.locator(".server-panel input[name=start]").is_checked(), "Open at start is on at Home now, not here"
    assert cabin.locator(".server-panel input").first.input_value() == "Cabin typed", "and what was typed stays"


def test_connect_slow_remove_keeps_another_panel(new_context, case, watch, guard):
    """A removal on its way, started from the row's ⋯, takes its server off
    the list and closes its own settings where they are open, and not those
    of another server that were open before (AP AppPages v2.2, Block 32,
    D45-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "holdRemove": True}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    cabin = settings_of(page, "Cabin")
    remove_via_menu(row(page, "Home"))
    page.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'remove')", 3), "the removal is under way"
    page.evaluate("window.__fakeBridge.answerRemove()")
    row(page, "Home").wait_for(state="detached")
    wait_toast(page, "Home")
    assert cabin.is_visible() and page.evaluate("conn.open") == "s2", "the settings of the other server stay open"
    # the settings of the server removed close with it
    remove_via_menu(row(page, "Cabin"))
    page.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remove').length === 2", 3)
    page.evaluate("window.__fakeBridge.answerRemove()")
    row(page, "Cabin").wait_for(state="detached")
    assert page.evaluate("conn.open") is None and page.locator(".server-panel").count() == 0, "its own settings close with it"


def drop_settings(r):
    """Closes a server's open settings by their ✕, answering Discard where
    they hold changes."""
    r.locator(".server-close").click()
    if r.locator(".server-panel").count() and r.page.locator(".float.confirm-box").count():
        ask_yes(r.page)
    r.locator(".server-panel").wait_for(state="detached")


def flip_start(r):
    """Turns Open at start over in a server's open settings."""
    r.locator(".server-panel label.switch", has=r.page.locator("input[name=start]")).locator(".slider").click()


def save_changed(r):
    """Saves a server's open settings with the name changed, for Save is off
    while the form holds what is kept."""
    close_toasts(r.page)  # at 390 px a message covers the panel's foot
    r.locator(".server-panel input").first.fill("Renamed " + str(r.page.evaluate("Date.now()")))
    r.locator(".server-connection > .actions button[type=submit]").click()


def test_connect_failed_save_is_said_where_its_panel_closed(new_context, case, watch, guard):
    """A Save that fails says so on its panel's line while the panel is the
    open one, and in the toast where another server's settings were opened
    meanwhile (AP AppPages v2.2, Block 32, D46-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "holdSave": True, "saveError": "no room"}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    home = row(page, "Home")
    open_settings(home)
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the save is under way"
    page.evaluate("window.__fakeBridge.answerSave()")
    line = home.locator(".server-connection .server-msg")
    line.wait_for(state="visible")
    assert "no room" in line.inner_text(), f"on the panel's line: {line.inner_text()!r}"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and not in the toast"
    # its panel closed meanwhile: the toast says it
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === 2", 3)
    cabin = row(page, "Cabin")
    open_settings(cabin)
    cabin.locator(".server-panel").wait_for()
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, "Home", bad=True)
    wait_toast(page, "no room", bad=True)
    assert cabin.locator(".server-panel").is_visible(), "the other settings stay open"
    # and where its panel was closed by the ✕, nothing else opened
    close_settings(cabin)
    open_settings(home)
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === 3", 3)
    close_toasts(page)
    drop_settings(home)
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, "Home", bad=True)


def failure_page(new_context, guard, watch, case, **more):
    """The page with Home (a login, a session) and Cabin, a call of Home's
    settings held on its way and answered with an error when the test says
    (AP AppPages v2.2, Block 32, D47-A). It is given once the session checks
    have ended: the one that finds a user reads the list again, which would
    else land in what the test does next; one of an "error:…" reads nothing."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "sessions": {"s1": "anna"}}
    config.update(more)
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    reads = 1 + sum(1 for user in config["sessions"].values() if user and not user.startswith("error:"))
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'servers').length === {reads}", 3), "the list read again"
    # the fake bridge answers servers() by a timer of no time (later, fake_bridge.js): one set now runs after it, and after
    # what the page draws from the answer
    page.evaluate("new Promise((resolve) => setTimeout(resolve))")
    return page


ANSWERS = {"signOut": "SignOut", "forget": "Forget"}
# the line each action says its failure on: Sign out and Forget login under Login (a Remove, from the row's ⋯, has none)
LINES = {"signOut": ".server-login .server-msg", "forget": ".server-login .server-msg"}


def failed_call(page, bridge, start, where):
    """Starts a held call of Home's settings (start) and answers it with the
    error set before: the settings stay open ('line'), the ✕ closes them
    ('close'), other settings are opened meanwhile ('other'), or they are
    closed and opened again ('reopen'). The panel's line the call was made
    from is kept as window.__keptLine."""
    home = row(page, "Home")
    if home.locator(".server-panel").count() == 0:
        open_settings(home)
        home.locator(".server-panel").wait_for()
    n = len(bridge_calls(page, bridge))
    page.evaluate(f"() => {{ window.__keptLine = document.querySelector({LINES[bridge]!r}); }}")
    start(open_section(home.locator(".server-panel"), "login"))
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === {bridge!r}).length === {n + 1}", 3), "the call is under way"
    if where in ("close", "reopen"):
        close_settings(home)
    if where == "reopen":
        open_settings(home)
        home.locator(".server-panel").wait_for()
    elif where == "other":
        # Forget login's question floats till it is answered: it must not cover Cabin's ⋯
        assert not page.evaluate("""() => {
            const b = document.querySelector(".server-row[data-id='s2'] .server-menu-btn").getBoundingClientRect();
            const hit = document.elementFromPoint(b.x + b.width / 2, b.y + b.height / 2);
            return !!(hit && hit.closest(".confirm-box"));
        }"""), "the question does not cover Cabin's ⋯"
        open_settings(row(page, "Cabin"))
        row(page, "Cabin").locator(".server-panel").wait_for()
    page.evaluate(f"window.__fakeBridge.answer{ANSWERS[bridge]}()")


def start_forget(panel):
    """Forget login and Yes to its question."""
    panel.locator(".server-login-off").click()
    ask_yes(panel.page)


FAILURES = [
    ("signOut", lambda p: p.locator(".server-sign-out").click()),
    ("forget", start_forget),
]


@pytest.mark.parametrize("bridge,start", FAILURES, ids=["sign_out", "forget_login"])
def test_connect_failed_action_is_said_where_its_panel_closed(new_context, case, watch, guard, bridge, start):
    """A Sign out or Forget login that fails says so on its panel's line
    while the panel is the open one, and in a toast that names the server
    where the panel was closed by the ✕ or other settings were opened meanwhile;
    no line is written then (AP AppPages v2.2, Block 32, D47-A)."""
    hold = {"signOut": "holdSignOut", "forget": "holdForget"}[bridge]
    page = failure_page(new_context, guard, watch, case, **{hold: True, "fails": {bridge: "boom open"}})
    home = row(page, "Home")
    # the panel stays open: the panel's line, no toast
    failed_call(page, bridge, start, "line")
    line = home.locator(LINES[bridge])
    line.wait_for(state="visible")
    assert "boom open" in line.inner_text(), f"on the panel's line: {line.inner_text()!r}"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and not in the toast"
    page.evaluate(f"() => {{ document.querySelector({LINES[bridge]!r}).textContent = ''; }}")
    # closed by the ✕ meanwhile: the toast names the server, the line the call was made from is not written
    page.evaluate(f"() => {{ window.__fakeBridgeConfig.fails.{bridge} = 'boom cancel'; }}")
    failed_call(page, bridge, start, "close")
    wait_toast(page, "Home", bad=True)
    wait_toast(page, "boom cancel", bad=True)
    assert page.evaluate("window.__keptLine.textContent") == "", "no line written in the closed panel"
    close_toasts(page)
    # other settings opened meanwhile: the toast, and the other panel's line stays empty
    page.evaluate(f"() => {{ window.__fakeBridgeConfig.fails.{bridge} = 'boom other'; }}")
    failed_call(page, bridge, start, "other")
    wait_toast(page, "Home", bad=True)
    wait_toast(page, "boom other", bad=True)
    cabin = row(page, "Cabin")
    assert cabin.locator(".server-panel").is_visible(), "the other settings stay open"
    assert cabin.locator(".server-connection .server-msg").inner_text() == "" and cabin.locator(LINES[bridge]).inner_text() == "", "and its lines stay empty"
    assert page.evaluate("window.__keptLine.textContent") == "", "as the closed one's"
    close_toasts(page)
    # closed by the ✕ and opened again meanwhile: the panel it started from is gone, the toast says it, the new panel's line stays empty
    page.evaluate(f"() => {{ window.__fakeBridgeConfig.fails.{bridge} = 'boom reopen'; }}")
    failed_call(page, bridge, start, "reopen")
    wait_toast(page, "Home", bad=True)
    wait_toast(page, "boom reopen", bad=True)
    assert home.locator(LINES[bridge]).inner_text() == "", "the reopened panel's line stays empty"
    assert page.evaluate("window.__keptLine.textContent") == "", "as the one it started from"


def test_connect_closed_settings_keep_no_failure_line(new_context, case, watch, guard):
    """The record of a failure written on a settings line (conn.lineFailures)
    goes with the panel, closed by its ✕ or replaced by another server's
    settings, so that nothing keeps a panel that is gone (AP AppPages v2.2,
    Block 34)."""
    page = failure_page(new_context, guard, watch, case, fails={"signOut": "boom kept"})
    home = row(page, "Home")

    def fail_on_the_line():
        open_settings(home)
        panel = home.locator(".server-panel")
        panel.wait_for()
        open_section(panel, "login").locator(".server-sign-out").click()
        assert wait_until(page, f"{LINE}.includes('boom kept')", 3), "said on the panel's line"
        assert page.evaluate("conn.lineFailures.size") == 1, "and recorded"

    fail_on_the_line()
    close_settings(home)
    assert page.evaluate("conn.lineFailures.size") == 0, "gone with the closed panel"
    fail_on_the_line()
    open_settings(row(page, "Cabin"))
    row(page, "Cabin").locator(".server-panel").wait_for()
    assert page.evaluate("conn.lineFailures.size") == 0, "gone where another server's settings took its place"


def lose(page, name, url, lang):
    """A probe that changes a server: its address answers no more, a network
    event asks for the probes, and its row says that it is not reachable."""
    page.evaluate("""(url) => { delete window.__fakeBridgeConfig.answers[url];
      window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } })); }""", url)
    wait_state(page, name, STATE[lang]["offline"])
    assert wait_until(page, ALL_PROBED, 5), "the probes answered"


def test_connect_open_question_stays_through_a_redraw(new_context, case, watch, guard):
    """A question open under a server's settings or from its row's ⋯ stays
    open when a probe changes that server: the parts follow the data and are
    patched in place (AP AppPages v2.2, Block 35)."""
    page = failure_page(new_context, guard, watch, case)
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-login-off").click()
    asked(page)
    lose(page, "Home", HOME_LAN, case.lang)
    box = page.locator(".float.confirm-box")
    assert box.count() == 1 and box.is_visible(), "Forget login's question stays"
    pressed_back(page)
    box.wait_for(state="detached")
    close_settings(row(page, "Home"))
    row_item(row(page, "Cabin"), "remove").click()
    asked(page)
    lose(page, "Cabin", CABIN_LAN, case.lang)
    assert box.count() == 1 and box.is_visible(), "Remove's question stays"


def test_connect_focus_and_menu_stay_through_a_redraw(new_context, case, watch, guard):
    """The focus stays on a button of the Login section and in a field of
    Connection, and an open ⋯ stays open, when a probe changes that server
    (AP AppPages v2.2, Block 35)."""
    page = failure_page(new_context, guard, watch, case)
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-sign-out").focus()
    lose(page, "Home", HOME_LAN, case.lang)
    assert page.evaluate("document.activeElement.matches('.server-sign-out')"), "the focus stays on Sign out"

    open_section(panel, "connection")
    field = panel.locator(".server-connection input").first
    field.fill("Typed")
    page.evaluate(f"""() => {{ window.__fakeBridgeConfig.answers[{HOME_LAN!r}] = {{ node: {NODE1!r} }};
      window.dispatchEvent(new CustomEvent('massimo', {{ detail: {{ type: 'network' }} }})); }}""")
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert field.input_value() == "Typed" and field.evaluate("(e) => document.activeElement === e"), "and in the field, with what is typed"

    cabin = row(page, "Cabin")
    cabin.locator(".server-menu-btn").click()
    cabin.locator("details.dots[open]").wait_for()
    lose(page, "Cabin", CABIN_LAN, case.lang)
    assert cabin.locator("details.dots[open]").count() == 1, "the ⋯ stays open"


def test_connect_failure_line_stays_through_a_redraw(new_context, case, watch, guard):
    """A failure said on a settings line stays there, with its record
    (conn.lineFailures), when a probe changes the panel's server (AP AppPages
    v2.2, Block 35)."""
    page = failure_page(new_context, guard, watch, case, fails={"signOut": "boom stays"})
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-sign-out").click()
    assert wait_until(page, f"{LINE}.includes('boom stays')", 3), "said on the panel's line"
    lose(page, "Home", HOME_LAN, case.lang)
    assert panel.locator(".server-login .server-msg").is_visible() and page.evaluate(f"{LINE}.includes('boom stays')"), "the line stays"
    assert page.evaluate("conn.lineFailures.size") == 1, "and its record"


def test_connect_failed_action_is_said_where_its_tab_is_not_shown(new_context, case, watch, guard):
    """A Sign out or a Save that fails says so on its section's line while
    that section is the one shown, and in a toast that names the server
    where the user switched to another tab meanwhile: the line of a tab
    not shown is not written (AP AppPages v2.2, Block 32, D48-A)."""
    page = failure_page(new_context, guard, watch, case, holdSignOut=True, fails={"signOut": "boom shown"}, holdSave=True, saveError="no room shown")
    home = row(page, "Home")
    panel = settings_of(page, "Home", "login")
    login, connection = ".server-login .server-msg", ".server-connection .server-msg"

    # the section stays shown: its line, no toast
    panel.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOut').length === 1", 3), "the sign-out is under way"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    line = panel.locator(login)
    line.wait_for(state="visible")
    assert "boom shown" in line.inner_text(), f"on the section's line: {line.inner_text()!r}"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and not in the toast"
    line.locator("button").click()  # its ×

    # Sign out started on Login, Connection shown meanwhile: the toast, and the hidden line stays empty
    page.evaluate("() => { window.__fakeBridgeConfig.fails.signOut = 'boom hidden'; }")
    panel.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOut').length === 2", 3)
    open_section(panel, "connection")
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, page_text(page, "connect.signOutFailedOf", name="Home", error="boom hidden"), bad=True)
    assert "boom hidden" not in panel.locator(login).text_content(), "the line of the tab not shown is not written"
    assert "boom hidden" not in panel.locator(connection).text_content(), "nor is the one shown"
    close_toasts(page)

    # a Save from Connection, Login shown meanwhile: the same
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === 1", 3), "the save is under way"
    open_section(panel, "login")
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, page_text(page, "connect.saveFailedOf", name="Home", error="no room shown"), bad=True)
    assert "no room shown" not in panel.locator(connection).text_content(), "the line of Connection, not shown, is not written"
    assert panel.locator(".server-section[data-section='login']").is_visible(), "the tab shown stays"
    close_toasts(page)

    # and where Connection stays shown, its line says it
    open_section(panel, "connection")
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === 2", 3)
    page.evaluate("window.__fakeBridge.answerSave()")
    line = panel.locator(connection)
    line.wait_for(state="visible")
    assert "no room shown" in line.inner_text(), f"on Connection's line: {line.inner_text()!r}"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and not in the toast"


def test_connect_failed_action_is_said_where_another_page_is_shown(new_context, case, watch, guard):
    """A Sign out or a Save that fails while another page than the list is
    shown, Add server or Settings, which leaves the server's settings open
    but hidden, says so in a toast that names the server, and writes no
    line (AP AppPages v2.2, Block 32, D48-A)."""
    page = failure_page(new_context, guard, watch, case, holdSignOut=True, fails={"signOut": "boom paged"}, holdSave=True, saveError="no room paged")
    home = row(page, "Home")
    panel = settings_of(page, "Home", "login")
    login, connection = ".server-login .server-msg", ".server-connection .server-msg"

    panel.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3), "the sign-out is under way"
    open_page(page, "add")
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, page_text(page, "connect.signOutFailedOf", name="Home", error="boom paged"), bad=True)
    assert "boom paged" not in panel.locator(login).text_content(), "no line written behind the Add page"
    close_toasts(page)

    open_page(page, "servers")
    open_section(panel, "connection")
    save_changed(home)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the save is under way"
    open_page(page, "app")
    page.evaluate("window.__fakeBridge.answerSave()")
    wait_toast(page, page_text(page, "connect.saveFailedOf", name="Home", error="no room paged"), bad=True)
    assert "no room paged" not in panel.locator(connection).text_content(), "no line written behind Settings"


def store_login_page(new_context, guard, watch, case, **more):
    """The page with Home (a session, an address that answers over HTTPS)
    and Cabin, where Store login of Home can be held on its way (AP AppPages
    v2.2, Block 32, D48-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_TLS, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_TLS: {"node": NODE1, "fingerprint": FP1}, CABIN_LAN: {"node": NODE2}}, "keys": {"s1": {"user": "anna", "id": 61}}}
    config.update(more)
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    return page


def test_connect_failed_store_login_is_said_where_its_panel_closed(new_context, case, watch, guard):
    """A Store login that fails says so on the Login line while its panel is
    the open one, and in a toast that names the server where the ✕ closed
    the panel or other settings were opened meanwhile, the closed line
    staying empty (AP AppPages v2.2, Block 32, D48-A)."""
    page = store_login_page(new_context, guard, watch, case, holdKeep=True, storeLogin=["error:boom keep"])
    home = row(page, "Home")
    login = ".server-login .server-msg"

    def start(panel, n):
        page.evaluate(f"() => {{ window.__keptLine = document.querySelector({login!r}); }}")
        panel.locator(".server-store-login").click()
        assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'keep').length === {n}", 3), "the keep is under way"

    # the panel stays open: the line, no toast
    panel = settings_of(page, "Home", "login")
    start(panel, 1)
    page.evaluate("window.__fakeBridge.answerKeep()")
    line = panel.locator(login)
    line.wait_for(state="visible")
    assert page_text(page, "login.keepError", error="boom keep") in line.inner_text(), f"on the line: {line.inner_text()!r}"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and not in the toast"
    line.locator("button").click()  # its ×

    # closed by the ✕ meanwhile: the toast names the server, the closed line stays empty
    start(panel, 2)
    close_settings(home)
    page.evaluate("window.__fakeBridge.answerKeep()")
    wait_toast(page, page_text(page, "connect.keepFailedOf", name="Home", error="boom keep"), bad=True)
    assert "boom keep" not in page.evaluate("window.__keptLine.textContent"), "no line written in the closed panel"
    close_toasts(page)

    # other settings opened meanwhile: the toast, and the other panel's lines stay empty
    panel = settings_of(page, "Home", "login")
    start(panel, 3)
    cabin = row(page, "Cabin")
    open_settings(cabin)
    cabin.locator(".server-panel").wait_for()
    page.evaluate("window.__fakeBridge.answerKeep()")
    wait_toast(page, page_text(page, "connect.keepFailedOf", name="Home", error="boom keep"), bad=True)
    assert cabin.locator(".server-panel").is_visible(), "the other settings stay open"
    assert "boom keep" not in cabin.locator(".server-panel").text_content() + page.evaluate("window.__keptLine.textContent"), "no line written"


def test_connect_store_login_said_text_is_in_the_toast_with_the_server(new_context, case, watch, guard):
    """A Store login the password's dialog was cancelled for says its
    refusal in plain words (e.said) on the line while the panel is open, and
    after the server's name in a toast where the panel closed meanwhile: a
    Save held from Connection, answered while the dialog shows, closes the
    settings behind it (AP AppPages v2.2, Block 32, D48-A)."""
    user = "anna"
    page = store_login_page(new_context, guard, watch, case, holdSave=True, storeLogin=[{"asked": {"user": user, "way": "password"}}])
    said = page_text(page, "connect.storeLoginAsked", user=user)
    panel = settings_of(page, "Home")
    panel.locator("input").first.fill("Renamed Home")
    panel.locator(".server-connection > .actions button[type=submit]").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the save is under way"
    open_section(panel, "login")
    page.evaluate("() => { window.__keptLine = document.querySelector('.server-login .server-msg'); }")
    panel.locator(".server-store-login").click()
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    # the save answers while the dialog shows: its settings close behind it
    page.evaluate("() => { window.__fakeBridge.answerSave(); }")
    panel.wait_for(state="detached")
    page.locator("dialog.password-ask button.form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 3), "Cancel closes it"
    wait_toast(page, page_text(page, "connect.keepSaidOf", name="Renamed Home", error=said), bad=True)
    assert said not in page.evaluate("window.__keptLine.textContent"), "no line written in the closed panel"
    close_toasts(page)
    # the settings open as before: the text alone on the line
    panel = settings_of(page, "Renamed Home", "login")
    panel.locator(".server-store-login").click()
    assert wait_until(page, ASK_OPEN, 5)
    page.locator("dialog.password-ask button.form-cancel").click()
    assert wait_until(page, f"document.querySelector('.server-login .server-msg').textContent.startsWith({json.dumps(said)})", 3), "the text alone on the line"
    assert page.evaluate(f"!document.querySelector({json.dumps(TOAST)})"), "and no toast"


# what the Login line of the open settings says, "" for nothing
LINE = "((e) => e ? e.textContent : 'no settings open')(document.querySelector('.server-login .server-msg'))"


def line_says(page, text):
    """Waits until the open settings' Login line says text, "" for none."""
    assert wait_until(page, f"{LINE} === {json.dumps(text)}", 5), f"the line says {text!r}, not {page.evaluate(LINE)!r}"


def line_has(page, text):
    """Waits until the open settings' Login line has text in it."""
    assert wait_until(page, f"{LINE}.includes({json.dumps(text)})", 5), f"the line has {text!r}: {page.evaluate(LINE)!r}"


def fails_no_more(page):
    """The bridge's calls to come work."""
    page.evaluate("() => { window.__fakeBridgeConfig.fails = {}; }")


def failed_sign_out(new_context, guard, watch, case):
    """Home's Login section with the line of a Sign out that failed."""
    page = failure_page(new_context, guard, watch, case, fails={"signOut": "boom out"})
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-sign-out").click()
    line_has(page, "boom out")
    return page, panel


def failed_forget(new_context, guard, watch, case):
    """Home's Login section with the line of a Forget login that failed."""
    page = failure_page(new_context, guard, watch, case, fails={"forget": "boom off"})
    panel = settings_of(page, "Home", "login")
    start_forget(panel)
    line_has(page, "boom off")
    return page, panel


def test_connect_failed_sign_out_line_goes_when_sign_out_works(new_context, case, watch, guard):
    """A Sign out that failed says so on the panel's line, and a later
    Sign out of the same server that works takes that line back (AP
    AppPages v2.2, Block 32, D49-A)."""
    page, panel = failed_sign_out(new_context, guard, watch, case)
    fails_no_more(page)
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_sign_out_line_goes_when_the_menus_sign_out_works(new_context, case, watch, guard):
    """A Sign out from the row's ⋯ that works takes the panel's line back
    too, also where Login is not the tab shown (AP AppPages v2.2, Block 32,
    D49-A)."""
    page, panel = failed_sign_out(new_context, guard, watch, case)
    fails_no_more(page)
    open_section(panel, "connection")
    row_item(row(page, "Home"), "sign-out").click()
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_sign_out_line_goes_when_sign_out_of_all_works(new_context, case, watch, guard):
    """Sign out of all that works takes back the open settings' line of a
    failed Sign out (AP AppPages v2.2, Block 32, D49-A)."""
    page, _ = failed_sign_out(new_context, guard, watch, case)
    fails_no_more(page)
    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    wait_toast(page, SIGNED_OUT_ALL[case.lang])
    line_says(page, "")


def test_connect_failed_forget_login_line_goes_when_forget_login_works(new_context, case, watch, guard):
    """A Forget login that failed says so on the panel's line, and a later
    one of the same server that works takes it back (AP AppPages v2.2,
    Block 32, D49-A)."""
    page, panel = failed_forget(new_context, guard, watch, case)
    fails_no_more(page)
    start_forget(panel)
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_forget_login_line_goes_when_the_menus_forget_login_works(new_context, case, watch, guard):
    """A Forget login from the row's ⋯ that works takes the panel's line
    back too (AP AppPages v2.2, Block 32, D49-A)."""
    page, _ = failed_forget(new_context, guard, watch, case)
    fails_no_more(page)
    row_item(row(page, "Home"), "forget").click()
    ask_yes(page)
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_forget_login_line_goes_when_forget_all_works(new_context, case, watch, guard):
    """Forget all that works takes back the open settings' line of a failed
    Forget login (AP AppPages v2.2, Block 32, D49-A)."""
    page, _ = failed_forget(new_context, guard, watch, case)
    fails_no_more(page)
    menu_entry(page, "menu-forget-all").click()
    ask_yes(page)
    wait_toast(page, "")
    assert wait_until(page, "!document.querySelector('.server-login-off')", 5), "the login is off"
    line_says(page, "")


def test_connect_failed_store_login_line_goes_when_store_login_works(new_context, case, watch, guard):
    """A Store login that failed says so on the panel's line, and a later
    one that works takes it back (AP AppPages v2.2, Block 32, D49-A)."""
    page = store_login_page(new_context, guard, watch, case, storeLogin=["error:boom keep", True])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-store-login").click()
    line_has(page, "boom keep")
    panel.locator(".server-store-login").click()
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    line_says(page, "")


def failed_store_login(new_context, guard, watch, case, **more):
    """Home's Login section with the line of a Store login that failed."""
    page = store_login_page(new_context, guard, watch, case, storeLogin=["error:boom keep"], **more)
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-store-login").click()
    line_has(page, page_text(page, "login.keepError", error="boom keep"))
    return page, panel


def test_connect_failed_store_login_line_goes_when_sign_out_works(new_context, case, watch, guard):
    """A failed Store login says "You are signed in, but …": a Sign out of
    the server that works, from the panel, takes the line back (AP AppPages
    v2.2, Block 32, D51-A)."""
    page, panel = failed_store_login(new_context, guard, watch, case)
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_store_login_line_goes_when_the_menus_sign_out_works(new_context, case, watch, guard):
    """So does a Sign out from the row's ⋯ (AP AppPages v2.2, Block 32,
    D51-A)."""
    page, _ = failed_store_login(new_context, guard, watch, case)
    row_item(row(page, "Home"), "sign-out").click()
    wait_toast(page, "Home")
    line_says(page, "")


def test_connect_failed_store_login_line_goes_when_sign_out_of_all_works(new_context, case, watch, guard):
    """So does Sign out of all, also where Login is not the tab shown (AP
    AppPages v2.2, Block 32, D51-A)."""
    page, panel = failed_store_login(new_context, guard, watch, case)
    open_section(panel, "connection")
    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    wait_toast(page, SIGNED_OUT_ALL[case.lang])
    line_says(page, "")


def test_connect_failed_store_login_line_stays_when_sign_out_fails(new_context, case, watch, guard):
    """A Sign out the bridge rejects takes nothing back: the failed Store
    login's line stays, and the Sign out's own failure, started from the row's
    ⋯, is in the toast (AP AppPages v2.2, Block 32, D51-A)."""
    page, _ = failed_store_login(new_context, guard, watch, case, fails={"signOut": "boom still"})
    row_item(row(page, "Home"), "sign-out").click()
    wait_toast(page, page_text(page, "connect.signOutFailedOf", name="Home", error="boom still"), bad=True)
    line_has(page, page_text(page, "login.keepError", error="boom keep"))


def test_connect_failed_store_login_line_stays_when_another_servers_sign_out_works(new_context, case, watch, guard):
    """Another server's Sign out leaves the line of Home's failed Store
    login (AP AppPages v2.2, Block 32, D51-A)."""
    page, _ = failed_store_login(new_context, guard, watch, case,
                                 servers=[server("s1", "Home", NODE1, lan=HOME_TLS, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob")],
                                 sessions={"s1": "anna", "s2": "bob"})
    row_item(row(page, "Cabin"), "sign-out").click()
    wait_toast(page, "Cabin")
    line_has(page, "boom keep")


def test_connect_sign_out_works_leaves_another_actions_message_on_the_line(new_context, case, watch, guard):
    """The Login line is shared by Sign out, Forget login and Store login:
    the message of a Forget login that failed after a Sign out did stays
    when Sign out then works (AP AppPages v2.2, Block 32, D49-A)."""
    page, panel = failed_sign_out(new_context, guard, watch, case)
    page.evaluate("() => { window.__fakeBridgeConfig.fails = { forget: 'boom off' }; }")
    start_forget(panel)
    line_has(page, "boom off")
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    line_has(page, "boom off")


def test_connect_sign_out_works_leaves_another_servers_line(new_context, case, watch, guard):
    """The line of a Sign out that failed for one server stays when another
    server's Sign out, from its row's ⋯, works (AP AppPages v2.2, Block 32,
    D49-A)."""
    page = failure_page(new_context, guard, watch, case, fails={"signOut": "boom out"},
                        servers=[server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob")],
                        sessions={"s1": "anna", "s2": "bob"})
    settings_of(page, "Home", "login").locator(".server-sign-out").click()
    line_has(page, "boom out")
    fails_no_more(page)
    row_item(row(page, "Cabin"), "sign-out").click()
    wait_toast(page, "Cabin")
    line_has(page, "boom out")


# The server on the phone (docs/app.md, contract version 13; AP MobileApp v2.0, Block 7): the card's controls, by id.
CORE_URL = "https://127.0.0.1:8099/"
CORE_NODE = "44444444-4444-4444-8444-444444444444"
CORE_RUNS = {"running": True, "address": "127.0.0.1:8099", "url": CORE_URL}  # what the adapter's status says while the core is up
# what each mode shows beside the radios: the boot switch, the LAN switch, the lost phone's words
CORE_ROWS = {"off": (False, False, False), "foreground": (False, True, True), "permanent": (True, True, True)}


def core_view(page):
    """What the server on the phone's card shows now: the mode checked, whether the modes, its boot row, its LAN row, its two
    hints, the lost phone's words, the way to the server's page, the add-on's download and the setup's line, the lines that
    make the server's owner and set a forgotten password show, the switches' states, and the line of the state."""
    seen = page.evaluate("""() => {
      const shown = (id) => !document.getElementById(id).classList.contains('hidden');
      return {
        mode: [...document.querySelectorAll('#core-modes input')].filter((r) => r.checked).map((r) => r.value),
        modes: shown('core-modes'), get: shown('core-get'), setup: shown('core-setup-row'),
        boot: shown('core-boot-row'), lan: shown('core-lan-row'), notify: shown('core-hint-notify'), battery: shown('core-hint-battery'),
        lost: shown('core-lost'), loopback: shown('core-loopback'), open: shown('core-open'),
        noowner: shown('core-noowner-row'), forgot: shown('core-forgot-row'),
        bootOn: document.getElementById('core-boot').checked, lanOn: document.getElementById('core-lan').checked,
        status: document.getElementById('core-status').textContent,
        off: [...document.querySelectorAll('#core-card input')].every((i) => i.disabled),
      };
    }""")
    return seen


def core_config(**core):
    """A connect page's config with the server on the phone: its status as the fake bridge's defaults leave it (off), and what the
    test names over them."""
    return {"servers": [], "core": core}


def core_says(page, key, **args):
    """Waits until the card's line of the state says key's text in the page's language, for 3 s (scaled)."""
    want = page_text(page, key, **args) if key else ""
    ok, got = settled(page, lambda: core_view(page)["status"], lambda g: g == want, 3)
    assert ok, f"the state says {want!r}, not {got!r}"


def core_calls(page):
    """The calls of the server on the phone the page made, as [name, argument]: the reads leave their argument out."""
    return [c[:2] if c[0] != "core.status" else c[:1] for c in bridge_calls(page) if c[0].startswith("core.")]


def open_core(new_context, guard, watch, config, clock=False):
    """open_connect, with the card of the server on the phone to use: shown on the first page where that has it (Add server,
    the server off), else on the Settings page (D215-A)."""
    page = open_connect(new_context, guard, watch, config, clock=clock)
    assert wait_until(page, "!!document.getElementById('core-status') && !!document.getElementById('core-status').textContent", 3), "the status is read"
    show_card(page)
    return page


def test_connect_core_card_modes(new_context, case, watch, guard):
    """Where the app has the server built in, its card offers the three modes, Off the default: each mode shows its own switches
    and notes and the way to the server's page where the core runs, and a mode chosen is sent to the app at once and drawn from
    the status the app answers (contract version 13)."""
    page = open_connect(new_context, guard, watch, core_config())
    page.locator("#core-card").wait_for(state="visible")
    core_says(page, "connect.coreStopped")
    assert page.locator("#core-notice").inner_text() == page_text(page, "connect.coreText"), \
        "the Cube's one connection, said first"
    assert page.locator("#core-modes").get_attribute("role") == "radiogroup", "the modes are a group, named by the card's title"
    assert [r.get_attribute("value") for r in page.locator("#core-modes input").all()] == ["off", "foreground", "permanent"]
    for mode, key in (("off", "connect.coreModeOff"), ("foreground", "connect.coreModeApp"), ("permanent", "connect.coreModeAlways")):
        assert page.locator(f"label[for='core-mode-{mode}']").inner_text() == page_text(page, key), f"{mode}'s label"
    view = core_view(page)
    assert view["mode"] == ["off"] and (view["boot"], view["lan"], view["lost"], view["open"]) == (False, False, False, False), f"off: {view}"
    assert view["forgot"] and not view["noowner"], "a forgotten password is set again in every mode, off too"
    neutral(page, "#core-status", page_text(page, "connect.coreStopped"))
    named_buttons(page, "the server on the phone")
    assert_axe(page, "the server on the phone, off")

    page.locator("#core-mode-foreground").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    view = core_view(page)
    assert view["mode"] == ["foreground"] and (view["boot"], view["lan"], view["lost"], view["open"]) == (False, True, True, True), f"foreground: {view}"
    neutral(page, "#core-status", page_text(page, "connect.coreRunning", address="127.0.0.1:8099"))
    assert_axe(page, "the server on the phone, while the app is open")

    page.locator("#core-mode-off").click()
    core_says(page, "connect.coreStopped")
    view = core_view(page)
    assert view["mode"] == ["off"] and (view["boot"], view["lan"], view["lost"], view["open"]) == (False, False, False, False), f"off again: {view}"
    assert core_calls(page) == [["core.status"], ["core.setMode", "foreground"], ["core.setMode", "off"]]
    # the page drew from the app's status: the mode the app keeps now is the one shown
    assert page.evaluate("window.__fakeBridge.core.mode") == "off"


def test_connect_core_card_always_asks_first(new_context, case, watch, guard):
    """Always, in the background, is asked about in the shared floating box under the radio before anything is sent: Cancel, Escape
    and a click outside change nothing and send nothing, the mode as it was; Yes sends it, and under it the card shows the boot
    switch; a mode that needs no asking is sent at once, and always from another mode is asked again."""
    page = open_connect(new_context, guard, watch, core_config())
    page.locator("#core-card").wait_for(state="visible")
    core_says(page, "connect.coreStopped")
    box = page.locator(".float.confirm-box")
    always = page.locator("#core-mode-permanent")

    def asked():
        always.click()
        box.wait_for(state="visible")
        assert page.evaluate("document.activeElement.classList.contains('confirm-yes')"), "the question gives its action the focus"

    asked()
    assert box.locator(".confirm-text").inner_text() == page_text(page, "connect.coreAlwaysQuestion")
    assert "Massimo Server" in box.locator(".confirm-text").inner_text(), "the add-on is named: its notification, its battery saving"
    assert box.locator(".confirm-yes").inner_text() == page_text(page, "connect.coreAlwaysYes")
    assert core_calls(page) == [["core.status"]], "nothing sent while it asks"
    assert core_view(page)["mode"] == ["permanent"], "the radio shows what the question is about"
    assert core_view(page)["boot"] is False, "and the card shows what the app has: off"
    width = page.evaluate("document.documentElement.clientWidth")
    # both boxes at one moment, looked at until they hold: the Add page's search may end meanwhile, what it draws above the
    # card moving the radio, and the box follows its button at the page's next frame only
    held, got = settled(page, lambda: boxes(page, box, always),
                        lambda g: g[0]["y"] >= g[1]["y"] + g[1]["height"] - 1 and 0 <= g[0]["x"] and g[0]["x"] + g[0]["width"] <= width, 3)
    assert held, f"the box under the radio and inside the window: {got} {width}"
    named_buttons(page, "the question of Always")
    assert_axe(page, "the question of Always")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert core_view(page)["mode"] == ["off"], "Cancel leaves the mode as it was"
    assert page.evaluate("document.activeElement.id") == "core-mode-off", "the focus on the mode that stands"
    asked()
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert core_view(page)["mode"] == ["off"], "Escape leaves it"
    asked()
    click_aside(page)
    box.wait_for(state="detached")
    assert core_view(page)["mode"] == ["off"], "a click outside leaves it"
    assert core_calls(page) == [["core.status"]], "and nothing was sent"

    asked()
    box.locator(".confirm-yes").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    box.wait_for(state="detached")
    view = core_view(page)
    assert view["mode"] == ["permanent"] and (view["boot"], view["lan"], view["lost"], view["open"]) == (True, True, True, True), f"always: {view}"
    assert core_calls(page) == [["core.status"], ["core.setMode", "permanent"]]
    assert page.evaluate("document.activeElement.id") == "core-mode-permanent", "the focus stays on the mode chosen"
    assert_axe(page, "the server on the phone, always")

    page.locator("#core-mode-foreground").click()
    assert wait_until(page, "window.__fakeBridge.core.mode === 'foreground'", 3)
    assert wait_until(page, "document.getElementById('core-boot-row').classList.contains('hidden')", 3), "the boot switch goes with Always"
    assert page.locator(".float.confirm-box").count() == 0, "a mode that needs no asking asks nothing"
    assert core_view(page)["mode"] == ["foreground"] and core_view(page)["lan"], "its status drawn"
    always.click()
    box.wait_for(state="visible")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert core_view(page)["mode"] == ["foreground"] and core_calls(page)[-1] == ["core.setMode", "foreground"], "always is asked again from another mode"


def test_connect_core_card_switches(new_context, case, watch, guard):
    """Start when the phone starts shows under Always alone and Other devices may connect under While the app is open and Always,
    each as the status says, even where the status keeps a value for the mode that hides it, with the lost phone's words and the
    loopback's under the two modes that run; a switch sends its state as a
    boolean, and a call the app refuses says so in the toast, the switch drawn back."""
    for mode, (boot, lan, lost) in CORE_ROWS.items():
        page = open_core(new_context, guard, watch, core_config(mode=mode, boot=True, lan=True, **(CORE_RUNS if mode != "off" else {})))
        page.locator("#core-card").wait_for(state="visible")
        assert wait_until(page, "document.getElementById('core-status').textContent !== ''", 3)
        view = core_view(page)
        assert (view["mode"], view["boot"], view["lan"], view["lost"]) == ([mode], boot, lan, lost), f"{mode}: {view}"
        assert view["bootOn"] and view["lanOn"], f"{mode}: the switches follow the status"
        assert view["loopback"] == lost and page.locator("#core-lost").is_visible() == lost
        if lost:
            assert page.locator("#core-lost").inner_text() == page_text(page, "connect.coreLost")
            assert "Massimo Server" in page.locator("#core-lost").inner_text(), "where the server's data is, and what removing it loses"
            assert page.locator("#core-loopback").inner_text() == page_text(page, "connect.coreLoopback"), "what any app on the phone may do"
        if lan:
            assert page.locator("#core-lan-hint").inner_text() == page_text(page, "connect.coreLanHint")
        page.context.close()

    page = open_core(new_context, guard, watch, core_config(mode="permanent", **CORE_RUNS))
    page.locator("#core-boot-row").wait_for(state="visible")
    assert not core_view(page)["bootOn"] and not core_view(page)["lanOn"]
    assert_axe(page, "the switches of the server on the phone")
    page.locator("#core-boot-row .switch").click()
    assert wait_until(page, "window.__fakeBridge.core.boot === true", 3)
    assert wait_until(page, "document.getElementById('core-boot').checked && !document.getElementById('core-card').getAttribute('aria-busy').includes('true')", 3)
    page.locator("#core-lan-row .switch").click()
    assert wait_until(page, "window.__fakeBridge.core.lan === true", 3)
    page.locator("#core-lan-row .switch").click()
    assert wait_until(page, "window.__fakeBridge.core.lan === false", 3)
    assert wait_until(page, "!document.getElementById('core-lan').checked && document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3)
    assert core_calls(page) == [["core.status"], ["core.setBoot", True], ["core.setLan", True], ["core.setLan", False]], "booleans, one call for each"
    assert core_view(page)["bootOn"], "the boot switch stayed on"

    # a call the app refuses: its words in the toast, the switch as the status has it
    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { setLan: 'The LAN listener could not start.' }; }")
    page.locator("#core-lan-row .switch").click()
    wait_toast(page, page_text(page, "connect.coreFailed", error="The LAN listener could not start."), bad=True)
    assert wait_until(page, "!document.getElementById('core-lan').checked && document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3)
    assert page.evaluate("window.__fakeBridge.core.lan") is False, "the app kept it off"


def test_connect_core_card_maintenance(new_context, case, watch, guard):
    """The maintenance mode's switch is there where the app's status says `maintenance` and the server has an owner: on asks
    once, in words that say what it shuts, and calls the app only at Yes; off is sent at once; the line of the state says "in
    maintenance" while the mode is on (AP IncidentTools v1.2, Block 12)."""
    for given in ({}, {"maintenance": False, "owner": False}):
        page = open_core(new_context, guard, watch, core_config(**given))
        page.locator("#core-card").wait_for(state="visible")
        core_says(page, "connect.coreStopped")
        assert page.locator("#core-maintenance-row").is_hidden(), f"no switch for {given}"
        page.context.close()

    page = open_core(new_context, guard, watch, core_config(mode="permanent", maintenance=False, **CORE_RUNS))
    row = page.locator("#core-maintenance-row")
    row.wait_for(state="visible")
    switch, box = page.locator("#core-maintenance"), page.locator(".float.confirm-box")
    assert page.locator("#core-maintenance-hint").inner_text() == page_text(page, "connect.coreMaintenanceHint")
    assert not switch.is_checked()

    row.locator(".switch").click()
    assert box.locator(".confirm-text").inner_text() == page_text(page, "connect.coreMaintenanceQuestion")
    assert box.locator(".confirm-yes").inner_text() == page_text(page, "maintMode.on")
    assert core_calls(page) == [["core.status"]], "nothing sent while it asks"
    box.locator(".confirm-no").click()
    assert wait_until(page, "!document.getElementById('core-maintenance').checked", 3), "off again at Cancel"
    assert core_calls(page) == [["core.status"]], "and nothing was sent"

    row.locator(".switch").click()
    box.locator(".confirm-yes").click()
    running = page_text(page, "connect.coreRunning", address="127.0.0.1:8099")
    core_says(page, "connect.coreInMaintenance", state=running)
    assert switch.is_checked()
    assert_axe(page, "the server on the phone in maintenance")

    row.locator(".switch").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert box.count() == 0, "off asks nothing"
    assert not switch.is_checked()
    assert core_calls(page) == [["core.status"], ["core.setMaintenance", True], ["core.status"],
                                ["core.setMaintenance", False], ["core.status"]]

    # a call the app refuses: its words in the toast, the switch as the status has it
    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { setMaintenance: 'The choice could not be kept.' }; }")
    row.locator(".switch").click()
    box.locator(".confirm-yes").click()
    wait_toast(page, page_text(page, "connect.coreFailed", error="The choice could not be kept."), bad=True)
    assert wait_until(page, "!document.getElementById('core-maintenance').checked && document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3)


def test_connect_core_card_hints(new_context, case, watch, guard):
    """Under Always the card says what the phone still lacks, a hint each for a notification permission and a battery exemption the
    status gives as false and none where it gives true or nothing; the other modes say neither, and a `core` event that brings
    the answer of the phone's dialog takes the hint back."""
    states = [({"notifications": False, "battery": False}, (True, True)), ({"notifications": False}, (True, False)),
              ({"battery": False}, (False, True)), ({}, (False, False)), ({"notifications": None, "battery": None}, (False, False))]
    for given, (notify, battery) in states:
        page = open_core(new_context, guard, watch, core_config(mode="permanent", **CORE_RUNS, **given))
        page.locator("#core-boot-row").wait_for(state="visible")
        view = core_view(page)
        assert (view["notify"], view["battery"]) == (notify, battery), f"{given}: {view}"
        if notify:
            assert page.locator("#core-hint-notify").inner_text() == page_text(page, "connect.coreNoNotify")
            assert "Massimo Server" in page.locator("#core-hint-notify").inner_text(), "whose notifications are off"
        if battery:
            assert page.locator("#core-hint-battery").inner_text() == page_text(page, "connect.coreNoBattery")
            assert "Massimo Server" in page.locator("#core-hint-battery").inner_text(), "which app is to be left out"
        assert page.locator("#core-card button").filter(has_text=re.compile("battery|Akku|notif|Benachr", re.I)).count() == 0, "no button for what the adapter asked"
        if given == states[0][0]:
            assert_axe(page, "the hints of the server on the phone")
            page.evaluate("() => { window.__fakeBridge.core.notifications = true; window.__fakeBridge.coreEvent(); }")
            assert wait_until(page, "document.getElementById('core-hint-notify').classList.contains('hidden')", 3), "the permission given, its hint goes"
            assert core_view(page)["battery"], "the battery's stays"
            page.evaluate("() => { window.__fakeBridge.core.battery = true; window.__fakeBridge.coreEvent(); }")
            assert wait_until(page, "document.getElementById('core-hint-battery').classList.contains('hidden')", 3)
        page.context.close()
    for mode in ("off", "foreground"):
        page = open_core(new_context, guard, watch, core_config(mode=mode, notifications=False, battery=False))
        page.locator("#core-card").wait_for(state="visible")
        assert wait_until(page, "document.getElementById('core-status').textContent !== ''", 3)
        assert (core_view(page)["notify"], core_view(page)["battery"]) == (False, False), f"{mode} says neither"
        page.context.close()


def test_connect_core_card_state_line(new_context, case, watch, guard):
    """The line of the state says what the app's status says: starting, running at the host of its URL, stopped with the app's
    own words where the core ended by itself or a start failed, not running otherwise; a `core` event draws the card anew, in
    the colours of the page's own classes, and where the status cannot be read the controls stay off until an event gives one."""
    page = open_connect(new_context, guard, watch, core_config(mode="permanent", starting=True))
    core_says(page, "connect.coreStarting")
    neutral(page, "#core-status", page_text(page, "connect.coreStarting"))
    assert core_view(page)["open"] is False, "no way to a server that is not up"
    # the core came up, with its address under the loopback URL
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { starting: false, running: true, lan: true, address: '0.0.0.0:8099', url: 'https://127.0.0.1:8099/' }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert core_view(page)["open"] is True
    # it stopped by itself, with the app's words
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, address: '', url: '', error: 'The port is taken by another app.' }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreError", error="The port is taken by another app.")
    neutral(page, "#core-status", page_text(page, "connect.coreError", error="The port is taken by another app."))
    view = core_view(page)
    assert view["mode"] == ["permanent"] and view["open"] is False and view["boot"], f"the mode is the user's, kept: {view}"
    # a start under way after the failure: the error is not shown over it
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { starting: true }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreStarting")
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { starting: false, running: false, error: '' }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreStopped")
    assert_axe(page, "the server on the phone, stopped")
    # an event without a status, or with a wrong one, changes nothing
    page.evaluate("() => { window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'core' } })); window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'core', status: 'x' } })); }")
    core_says(page, "connect.coreStopped")

    # the status cannot be read: the controls are off and say so, and an event gives the card its state
    gone = open_connect(new_context, guard, watch, dict(core_config(mode="foreground", **CORE_RUNS), coreFails={"status": "The app has no answer."}))
    gone.locator("#core-card").wait_for(state="visible")
    core_says(gone, "connect.coreUnread", error="The app has no answer.")
    assert core_view(gone)["off"], "no control on while the state is not known"
    gone.evaluate("() => { window.__fakeBridge.coreEvent(); }")
    core_says(gone, "connect.coreRunning", address="127.0.0.1:8099")
    assert not core_view(gone)["off"] and core_view(gone)["mode"] == ["foreground"]


def test_connect_core_card_one_change_at_a_time(new_context, case, watch, guard):
    """While the app answers a change, the card shows the value chosen and another change sends nothing and is drawn back; once
    the app has answered, the card shows what it says."""
    config = dict(core_config(), holdCore=True)
    page = open_core(new_context, guard, watch, config)
    core_says(page, "connect.coreStopped")
    page.locator("#core-mode-foreground").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.setMode')", 3)
    assert page.evaluate("document.getElementById('core-card').getAttribute('aria-busy')") == "true", "the card says it sends"
    assert core_view(page)["mode"] == ["foreground"], "the value chosen shows meanwhile"
    page.locator("#core-mode-off").click()
    assert wait_until(page, "document.getElementById('core-mode-foreground').checked", 3), "a second change is drawn back"
    assert page.locator(".float.confirm-box").count() == 0
    assert core_calls(page) == [["core.status"], ["core.setMode", "foreground"]], "and sends nothing"
    page.evaluate("window.__fakeBridge.answerCore()")
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert page.evaluate("document.getElementById('core-card').getAttribute('aria-busy')") == "false"
    assert core_view(page)["mode"] == ["foreground"]
    # an answer the app refuses: the page shows the state as it was, with the app's words
    page.evaluate("() => { window.__fakeBridgeConfig.holdCore = false; window.__fakeBridgeConfig.coreFails = { setMode: 'Android would not start the service.' }; }")
    page.locator("#core-mode-off").click()
    wait_toast(page, page_text(page, "connect.coreFailed", error="Android would not start the service."), bad=True)
    assert wait_until(page, "document.getElementById('core-mode-foreground').checked", 3), "drawn back to the mode the app holds"
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    # a switch too: the second change of the same switch while the first is sent is drawn back and sends nothing
    page = open_core(new_context, guard, watch, dict(core_config(mode="foreground", **CORE_RUNS), holdCore=True))
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    page.locator("#core-lan-row .switch").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.setLan')", 3)
    assert core_view(page)["lanOn"], "the value chosen shows meanwhile"
    page.locator("#core-lan-row .switch").click()
    assert wait_until(page, "document.getElementById('core-lan').checked", 3), "a second change is drawn back"
    assert [c for c in core_calls(page) if c[0] == "core.setLan"] == [["core.setLan", True]], "and sends nothing"
    page.evaluate("window.__fakeBridge.answerCore()")
    assert wait_until(page, "document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3)
    assert core_view(page)["lanOn"]


def test_connect_core_card_answer_behind_an_event(new_context, case, watch, guard):
    """The answer to a change that an event came ahead of is not drawn: the app takes the answer's status on its own thread and
    posts it later, and the core's event, posted meanwhile, is the newer state, which the card keeps (a mode's answer that says
    starting over the event's running, a switch's answer that says off over the event's on), the card free again to the next
    change."""
    page = open_connect(new_context, guard, watch, dict(core_config(), holdCore=True))
    core_says(page, "connect.coreStopped")
    page.locator("#core-mode-foreground").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.setMode')", 3)
    # the core came up while the call was out: the event says running; the answer, taken before it, says starting
    page.evaluate("window.__fakeBridge.coreEvent()")
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    page.evaluate("window.__fakeBridge.answerCore({ mode: 'foreground', starting: true, running: false, address: '', url: '' })")
    assert wait_until(page, "document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3), "the answer ended the change"
    assert core_view(page)["status"] == page_text(page, "connect.coreRunning", address="127.0.0.1:8099"), "the event's state stands over the answer's"
    assert core_view(page)["mode"] == ["foreground"] and core_view(page)["open"] is True
    # a switch: the event says the LAN is on, the answer taken before it says off
    page.locator("#core-lan-row .switch").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.setLan')", 3)
    page.evaluate("window.__fakeBridge.coreEvent()")
    page.evaluate("window.__fakeBridge.answerCore({ mode: 'foreground', lan: false, running: true, address: '127.0.0.1:8099', url: 'https://127.0.0.1:8099/' })")
    assert wait_until(page, "document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 3)
    assert core_view(page)["lanOn"], "the switch shows the event's on, not the answer's off"
    # nothing is stuck: the next change is sent, and its answer, no event ahead of it, is drawn
    page.locator("#core-mode-off").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'core.setMode').length === 2", 3)
    page.evaluate("window.__fakeBridge.answerCore()")
    core_says(page, "connect.coreStopped")
    assert core_view(page)["mode"] == ["off"]
    assert core_calls(page) == [["core.status"], ["core.setMode", "foreground"], ["core.setLan", True], ["core.setMode", "off"]]
    assert_axe(page, "the server on the phone, after an answer behind an event")


def test_connect_core_card_reads_again_when_shown(new_context, case, watch, guard):
    """The app stops the core of "while the app is open" as the app leaves and starts it as the app returns, which a page that is
    not shown may not be told of by an event: shown again, the card reads the status anew, and a reading that a newer state
    overtook is dropped, the newer state standing; a page that is not shown reads nothing."""
    page = open_connect(new_context, guard, watch, core_config(mode="foreground", **CORE_RUNS))
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    shown = "(v) => { Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => v }); document.dispatchEvent(new Event('visibilitychange')); }"
    # the core stopped while the page was hidden, and no event came
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, address: '', url: '' }); }")
    page.evaluate(shown, "hidden")
    page.evaluate(shown, "visible")
    core_says(page, "connect.coreStopped")
    assert core_calls(page) == [["core.status"], ["core.status"]], "read at the start and when shown, never while hidden"
    # a reading that an event overtakes: the reading answers what was true when it was made, the event comes after it
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: true, address: '127.0.0.1:8099', url: 'https://127.0.0.1:8099/' }); }")
    page.evaluate(shown, "hidden")
    page.evaluate(shown, "visible")
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, address: '', url: '', error: 'The port is taken by another app.' }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreError", error="The port is taken by another app.")
    # the third reading was answered, with the state it was made in; the card still says the newer one
    assert wait_until(page, "window.__fakeBridge.coreAnswered === 3", 3)
    assert core_view(page)["status"] == page_text(page, "connect.coreError", error="The port is taken by another app."), "the overtaken reading was dropped"


def test_connect_core_card_opens_the_phones_server(new_context, case, watch, guard):
    """While the core runs, the card opens the phone's own server through the list's way: the address the status gives is probed
    and saved under the name "This phone" (in the page's language) the first time, and opened as a tap opens a server; the next
    time the saved server is opened, none is added again; where the core does not run there is no way."""
    config = dict(core_config(mode="foreground", **CORE_RUNS), answers={CORE_URL: OWN_BOX})
    page = open_core(new_context, guard, watch, config)
    page.locator("#core-open").wait_for(state="visible")
    assert page.locator("#core-open").inner_text() == page_text(page, "connect.coreOpen")
    show_card(page)
    page.locator("#core-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5)
    name = page_text(page, "connect.coreName")
    saved = page.evaluate("window.__fakeBridge.servers")
    assert [(s["name"], s["lan"], s["node"]) for s in saved] == [(name, CORE_URL, CORE_NODE)], f"added under its name: {saved}"
    assert bridge_calls(page, "open") == [["open", saved[0]["id"], CORE_URL]], "and opened at its address"
    assert row(page, name).count() == 1, "it is in the list"
    assert wait_until(page, "!document.getElementById('core-open').classList.contains('busy')", 3)
    show_card(page)
    page.locator("#core-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2", 5)
    assert len(page.evaluate("window.__fakeBridge.servers")) == 1 and len(bridge_calls(page, "save")) == 1, "the saved server again, nothing added"
    assert_axe(page, "the server on the phone, with its way open")
    # the user's own name for it is kept: the server is found by its address, not by the name
    page.evaluate("() => { window.__fakeBridge.servers[0].name = 'Pocket'; }")
    show_card(page)
    page.locator("#core-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 3", 5)
    assert len(page.evaluate("window.__fakeBridge.servers")) == 1, "found by its address"
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, address: '', url: '' }); window.__fakeBridge.coreEvent(); }")
    assert wait_until(page, "document.getElementById('core-open').classList.contains('hidden')", 3), "no way to a server that does not run"


def test_connect_core_card_adds_the_loopback_alone_unasked(new_context, case, watch, guard):
    """A new server over plain HTTP is added only where typed (AP AppPages v2.2, Block 31, D57-A), but for the phone's own, which
    the card adds at the loopback address unasked: an address of another host that the app gave for it would be refused as one
    found over plain HTTP, nothing added or opened."""
    away = "http://192.0.2.77:8099/"
    config = dict(core_config(mode="foreground", running=True, address="192.0.2.77:8099", url=away), answers={away: {"node": CORE_NODE}})
    page = open_core(new_context, guard, watch, config)
    page.locator("#core-open").click()
    wait_toast(page, page_text(page, "connect.plainFound", address="192.0.2.77:8099"), bad=True)
    assert page.evaluate("window.__fakeBridge.servers") == [] and not bridge_calls(page, "save") and not bridge_calls(page, "open"), "nothing added"
    assert page.locator(".float.confirm-box").count() == 0 and page.locator("#move-dialog[open]").count() == 0, "and nothing asked"


def card_places(page):
    """The card of the server on the phone as the page has it: whether it shows, and where it is."""
    return page.evaluate("""() => {
      const c = document.getElementById('core-card');
      return { cards: document.querySelectorAll('#core-card').length, visible: c.getBoundingClientRect().height > 0,
               place: c.closest('.server-panel') ? 'tab' : c.parentNode.matches('.connect-main') ? 'main' : 'elsewhere' };
    }""")


@pytest.mark.parametrize("mode", ["off", "permanent"])
def test_connect_core_card_places(new_context, case, watch, guard, mode):
    """The card is on Add server while the phone's server is off, on the Settings page in any mode, and on no other page
    (D215-A); there is one of it."""
    running = CORE_RUNS if mode != "off" else {}
    config = dict(core_config(mode=mode, **running), servers=[server("s1", "Home", NODE1, lan=HOME_LAN)], answers={HOME_LAN: {"node": NODE1}})
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
    assert card_places(page) == {"cards": 1, "visible": False, "place": "main"}, "not under the list"
    open_page(page, "add")
    assert card_places(page) == {"cards": 1, "visible": mode == "off", "place": "main"}, "on Add server while the server is not activated"
    open_page(page, "app")
    assert card_places(page) == {"cards": 1, "visible": True, "place": "main"}, "on Settings"
    open_page(page, "servers")
    assert card_places(page) == {"cards": 1, "visible": False, "place": "main"}


def test_connect_core_card_stays_while_a_mode_is_chosen_on_add_server(new_context, case, watch, guard):
    """Whether Add server shows the card is judged as that page is shown, so that a mode chosen there leaves it under the finger;
    shown again, it has none."""
    page = open_connect(new_context, guard, watch, core_config())
    page.locator("#core-card").wait_for(state="visible")
    core_says(page, "connect.coreStopped")
    page.locator("#core-mode-foreground").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert card_places(page)["visible"], "the card stays where the mode was chosen"
    open_page(page, "app")
    open_page(page, "add")
    assert not card_places(page)["visible"], "and is not there once the page is shown again"


def test_connect_core_server_tab(new_context, case, watch, guard):
    """The settings of the phone's own server have a fourth tab, Server, which holds the card (D215-A), one of it; another
    server's have none. Back from the tab closes the panel, which gives the card back before it goes; a question of the card
    is asked in the tab, and Back answers it first."""
    own = server("s1", "This phone", CORE_NODE, lan=CORE_URL)
    other = server("s2", "Home", NODE1, lan=HOME_LAN)
    config = dict(core_config(mode="foreground", **CORE_RUNS), servers=[own, other],
                  answers={CORE_URL: OWN_BOX, HOME_LAN: {"node": NODE1}})
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
    open_settings(row(page, "Home"))
    assert row(page, "Home").locator(".server-tab").count() == 3, "no tab at another server"
    close_settings(row(page, "Home"))
    rw = row(page, "This phone")
    open_settings(rw)
    tab = rw.locator('.server-tab[data-tab="server"]')
    assert tab.inner_text() == page_text(page, "connect.tab.server")
    assert not card_places(page)["visible"], "Connection is shown first"
    tab.click()
    page.locator("#core-card").wait_for(state="visible")
    assert card_places(page) == {"cards": 1, "visible": True, "place": "tab"}
    assert_axe(page, "the settings of the phone's own server, Server")
    page.locator("#core-mode-permanent").click()
    box = page.locator(".float.confirm-box")
    box.wait_for(state="visible")
    pressed_back(page)
    box.wait_for(state="detached")
    assert card_places(page)["place"] == "tab", "the question closes, the panel stays"
    pressed_back(page)
    rw.locator(".server-panel").wait_for(state="detached")
    assert card_places(page) == {"cards": 1, "visible": False, "place": "main"}, "the card left the closing panel"
    open_settings(rw)
    rw.locator('.server-tab[data-tab="server"]').click()
    page.locator("#core-card").wait_for(state="visible")
    open_page(page, "app")
    assert card_places(page) == {"cards": 1, "visible": True, "place": "main"}, "on Settings with the panel left open"
    open_page(page, "servers")
    assert card_places(page) == {"cards": 1, "visible": True, "place": "tab"}, "and back in the tab"
    remove_via_menu(rw.locator(".server-panel"))
    page.locator(".float.confirm-box .confirm-yes").click()
    rw.wait_for(state="detached")
    assert card_places(page) == {"cards": 1, "visible": False, "place": "main"}, "a removed server's panel gives the card back"


def test_connect_core_card_delete_shows_only_where_it_may(new_context, case, watch, guard):
    """Delete the server's data shows where the status says there is data and the mode is off, on Settings, and not on Add
    server (D218-A)."""
    for given, want in (({}, False), ({"deletable": True}, True), ({"deletable": True, "mode": "foreground", **CORE_RUNS}, False)):
        page = open_connect(new_context, guard, watch, core_config(**given))
        assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
        if given.get("mode", "off") == "off":
            page.locator("#core-card").wait_for(state="visible")
            assert page.locator("#core-delete-row").is_hidden(), f"not on Add server: {given}"
        open_page(page, "app")
        assert page.locator("#core-delete-row").is_visible() is want, f"on Settings: {given}"
        page.context.close()


def test_connect_core_server_delete_data(new_context, case, watch, guard):
    """The button asks first, naming what is lost, Cancel focused; Cancel, Escape and Back change nothing, a failure is said in
    the dialog; Delete calls the app, the list is read again without the phone's own entry, and the card says so."""
    own = server("s1", "This phone", CORE_NODE, lan=CORE_URL)
    other = server("s2", "Home", NODE1, lan=HOME_LAN)
    config = dict(core_config(deletable=True, ca=OWN_CA), servers=[own, other], answers={HOME_LAN: {"node": NODE1}})
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
    rw = row(page, "This phone")
    open_settings(rw)
    rw.locator('.server-tab[data-tab="server"]').click()
    button, box = page.locator("#core-delete"), page.locator("dialog.phone-dialog")

    def asked():
        button.click()
        box.wait_for(state="visible")
        assert box.locator("h3").inner_text() == page_text(page, "connect.phoneDeleteTitle")
        assert box.locator("p").first.inner_text() == page_text(page, "connect.phoneDeleteText")
        assert page.evaluate("document.activeElement.classList.contains('form-cancel')"), "Cancel has the focus"

    asked()
    assert_axe(page, "the question of the server's data")
    box.locator(".form-cancel").click()
    box.wait_for(state="detached")
    asked()
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    asked()
    pressed_back(page)
    box.wait_for(state="detached")
    assert core_calls(page) == [["core.status"]], "nothing deleted"
    assert row(page, "This phone").count() == 1
    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { deleteData: 'Massimo Server could not save the choice.' }; }")
    asked()
    box.locator("#phone-delete-yes").click()
    failed = page_text(page, "connect.coreFailed", error="Massimo Server could not save the choice.")
    box.locator(".phone-error", has_text=failed).wait_for()
    page.evaluate("() => { delete window.__fakeBridgeConfig.coreFails; }")
    box.locator("#phone-delete-yes").click()
    box.wait_for(state="detached")
    row(page, "This phone").wait_for(state="detached")
    wait_toast(page, page_text(page, "connect.phoneDeleted"))
    assert core_calls(page)[-1] == ["core.deleteData"]
    assert row(page, "Home").count() == 1, "the other server stays"
    assert card_places(page) == {"cards": 1, "visible": False, "place": "main"}, "the closed panel gave the card back"
    open_page(page, "app")
    assert page.locator("#core-delete-row").is_hidden(), "nothing left to delete"


def test_connect_core_server_delete_data_on_settings_keeps_the_focus(new_context, case, watch, guard):
    """Deleted on the Settings page, where the button goes with the data, the focus is on the card's mode (D218-A); a server
    made anew there may be deleted again."""
    page = open_connect(new_context, guard, watch, core_config(deletable=True))
    assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
    open_page(page, "app")
    page.locator("#core-delete").click()
    page.locator("#phone-delete-yes").click()
    page.locator("dialog.phone-dialog").wait_for(state="detached")
    page.locator("#core-delete-row").wait_for(state="hidden")
    assert wait_until(page, "document.activeElement.id === 'core-mode-off'", 3), "the focus on the mode that stands"
    page.evaluate("async () => { await window.massimo.core.createOwner('anna', 'walnut-river-lantern'); window.__fakeBridge.coreEvent(); }")
    page.locator("#core-delete-row").wait_for(state="visible")


def test_connect_core_server_delete_data_left_behind_reads_the_list_again(new_context, case, watch, guard):
    """A deletion that could not remove all says so in the dialog, and the app forgot its entry all the same: the list is read
    again once the dialog is left."""
    own = server("s1", "This phone", CORE_NODE, lan=CORE_URL)
    page = open_connect(new_context, guard, watch, dict(core_config(deletable=True), servers=[own], coreNotDeleted=True))
    assert wait_until(page, "!!document.getElementById('core-status').textContent", 3)
    open_page(page, "app")
    page.locator("#core-delete").click()
    box = page.locator("dialog.phone-dialog")
    box.locator("#phone-delete-yes").click()
    box.locator(".phone-error", has_text="could not all be deleted").wait_for()
    box.locator(".form-cancel").click()
    box.wait_for(state="detached")
    assert wait_until(page, "conn.servers.length === 0", 3), "the list read again"


def test_connect_core_card_absent_without_core(new_context, case, watch, guard):
    """A bridge without `core`, an app that has not the server built in, shows no card and makes no call of it, whatever else it
    has; a `core` event the page gets all the same changes nothing."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert page.locator("#core-card").is_hidden()
    page.evaluate("() => window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'core', status: { mode: 'permanent', running: true } } }))")
    assert page.locator("#core-card").is_hidden() and core_calls(page) == []
    assert_axe(page, "the list without the server on the phone")


# The ways the add-on app "Massimo Server", which runs the server, can be not fine (docs/app.md, "The server on the phone's
# status"), with the text the card says for each and whether it offers its download.
CORE_ADDON_STATES = (("absent", "connect.coreAbsent", True), ("untrusted", "connect.coreUntrusted", False),
                     ("update_addon", "connect.coreUpdateAddon", True), ("update_app", "connect.coreUpdateApp", False),
                     ("unreachable", "connect.coreUnreachable", False))


def test_connect_core_card_without_the_addon(new_context, case, watch, guard):
    """Where the server's add-on app is not fine (absent, not signed as the app, older or newer than it, not answering) the card says
    which, by name, in place of the state, offers the download where the add-on is to be installed or updated, and shows none of
    the modes, switches, hints or ways that need it; nothing is sent but the reading of the status."""
    for addon, key, get in CORE_ADDON_STATES:
        page = open_connect(new_context, guard, watch, core_config(addon=addon, mode="permanent", **CORE_RUNS))
        page.locator("#core-card").wait_for(state="visible")
        core_says(page, key)
        text = page_text(page, key)
        assert "Massimo Server" in text, f"{addon}: the add-on is named: {text!r}"
        neutral(page, "#core-status", text)
        view = core_view(page)
        assert [view[k] for k in ("modes", "boot", "lan", "notify", "battery", "lost", "loopback", "open", "setup", "noowner", "forgot")] == [False] * 11, f"{addon}: {view}"
        assert not page.locator("#core-mode-off").is_visible() and not page.locator("#core-lan-row").is_visible(), "no mode or switch to choose"
        assert view["get"] == get and page.locator("#core-get").is_visible() == get, f"{addon}: {view}"
        if get:
            assert page.locator("#core-get").inner_text() == page_text(page, "connect.coreGet")
        assert core_calls(page) == [["core.status"]]
        assert_axe(page, f"the server on the phone, the add-on {addon}")
        page.context.close()


def test_connect_core_card_gets_the_addon(new_context, case, watch, guard):
    """Get the add-on asks the app to open the download page, a refusal is said in the app's words, an event that says the add-on
    is there gives the card its modes, and one that says it went takes them back."""
    page = open_connect(new_context, guard, watch, core_config(addon="absent"))
    page.locator("#core-get").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.install')", 3)
    assert wait_until(page, "!document.getElementById('core-get').classList.contains('busy')", 3)
    assert core_calls(page) == [["core.status"], ["core.install"]]
    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { install: 'This build has no download page.' }; }")
    page.locator("#core-get").click()
    wait_toast(page, page_text(page, "connect.coreFailed", error="This build has no download page."), bad=True)
    page.evaluate("() => { window.__fakeBridge.core.addon = 'ok'; window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreStopped")
    view = core_view(page)
    assert view["modes"] and not view["get"] and not view["off"], f"the add-on is there: {view}"
    page.locator("#core-mode-foreground").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    page.evaluate("() => { window.__fakeBridge.core.addon = 'absent'; window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreAbsent")
    view = core_view(page)
    assert not view["modes"] and view["get"] and not view["open"] and not view["lan"], f"and gone again: {view}"


def test_connect_core_card_finishes_the_setup(new_context, case, watch, guard):
    """Always with the add-on's service not on yet (needs_setup) says so beside Finish setting up, which asks the app for the
    add-on's setup; a refusal is said in the app's words, and an event that brings the service takes the line back."""
    page = open_core(new_context, guard, watch, core_config(mode="permanent", needs_setup=True))
    page.locator("#core-setup-row").wait_for(state="visible")
    assert page.locator("#core-setup-row p").inner_text() == page_text(page, "connect.coreSetupText")
    assert "Massimo Server" in page.locator("#core-setup-row p").inner_text()
    assert page.locator("#core-setup").inner_text() == page_text(page, "connect.coreSetup")
    view = core_view(page)
    assert view["modes"] and view["mode"] == ["permanent"] and view["boot"] and not view["get"], f"the rest of the card stands: {view}"
    assert_axe(page, "the server on the phone, to be set up")
    page.locator("#core-setup").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'core.setup')", 3)
    assert wait_until(page, "!document.getElementById('core-setup').classList.contains('busy')", 3)
    assert core_calls(page) == [["core.status"], ["core.setup"]]
    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { setup: 'Massimo Server could not be opened.' }; }")
    page.locator("#core-setup").click()
    wait_toast(page, page_text(page, "connect.coreFailed", error="Massimo Server could not be opened."), bad=True)
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { needs_setup: false, running: true, address: '127.0.0.1:8099', url: 'https://127.0.0.1:8099/' }); window.__fakeBridge.coreEvent(); }")
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert not core_view(page)["setup"] and not page.locator("#core-setup").is_visible(), "set up, nothing to finish"
    # only Always has a setup to finish
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { mode: 'foreground', needs_setup: true }); window.__fakeBridge.coreEvent(); }")
    assert wait_until(page, "document.getElementById('core-mode-foreground').checked", 3)
    assert not core_view(page)["setup"], "the other modes keep nothing of it"


PHONE_PASSWORD = "walnut-river-lantern"


def phone_dialog(page):
    """The dialog of the server on the phone, shown: the owner's or the forgotten password's."""
    box = page.locator("dialog.phone-dialog")
    box.wait_for(state="visible")
    return box


def core_writes(page):
    """The calls that write the server on the phone's users, createOwner and setPassword, that the page asked of the app, with their arguments."""
    return [c for c in bridge_calls(page) if c[0] in ("core.createOwner", "core.setPassword")]


def test_connect_core_card_makes_the_owner_first(new_context, case, watch, guard):
    """A mode that runs the server asks for its owner first, where it has none (AP MobileApp v2.0, Block 7, D205-C): the dialog
    makes the owner with the app's call, and only then is the mode sent, Always asking its question after. Cancel and Escape
    make none and leave the mode off; the name and the pair of passwords are checked in the form, what the app refuses is said
    in the dialog, and no password stays on the page."""
    page = open_connect(new_context, guard, watch, core_config(owner=False))
    page.locator("#core-card").wait_for(state="visible")
    core_says(page, "connect.coreStopped")
    view = core_view(page)
    assert not view["noowner"] and not view["forgot"], f"off without an owner: neither line: {view}"

    page.locator("#core-mode-foreground").click()
    box = phone_dialog(page)
    assert box.locator("h3").inner_text() == page_text(page, "connect.phoneOwnerTitle")
    assert page.evaluate("document.activeElement.id") == "phone-owner-name"
    assert core_view(page)["mode"] == ["foreground"], "the radio shows what the dialog is for"
    assert page.evaluate("document.getElementById('page-root').inert"), "modal"
    assert eye_of(page, "phone-owner-password").is_visible(), "the password can be looked at"
    named_buttons(page, "the server's owner")
    assert_axe(page, "the server's owner")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert wait_until(page, "document.activeElement.id === 'core-mode-off'", 3), "the focus on the mode that stands"
    assert core_view(page)["mode"] == ["off"]
    page.locator("#core-mode-foreground").click()
    box = phone_dialog(page)
    box.locator(".form-cancel").click()
    box.wait_for(state="detached")
    assert core_writes(page) == [] and not bridge_calls(page, "core.setMode"), "and nothing was made or sent"
    assert core_view(page)["mode"] == ["off"]

    page.locator("#core-mode-permanent").click()
    box = phone_dialog(page)
    submit = box.locator("button[type=submit]")
    assert submit.inner_text() == page_text(page, "connect.phoneOwnerMake")
    submit.click()
    assert page.locator("#phone-owner-name-msg").inner_text() == page_text(page, "users.nameBad"), "a name is needed"
    page.locator("#phone-owner-name").fill("anna b")
    submit.click()
    assert page.locator("#phone-owner-name-msg").inner_text() == page_text(page, "users.nameBad")
    page.locator("#phone-owner-name").fill("anna")
    page.locator("#phone-owner-password").fill("short")
    page.locator("#phone-owner-password-again").fill("short")
    submit.click()
    assert page.evaluate("document.activeElement.id") == "phone-owner-password", "the rule's refusal, at the first field"
    page.locator("#phone-owner-password").fill(PHONE_PASSWORD)
    page.locator("#phone-owner-password-again").fill(PHONE_PASSWORD + "x")
    submit.click()
    assert core_writes(page) == [], "nothing was sent while the form refuses"
    page.locator("#phone-owner-password-again").fill(PHONE_PASSWORD)
    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = { createOwner: { refused: 'common' } }; }")
    submit.click()
    ok, got = settled(page, lambda: box.locator(".phone-error").inner_text(), lambda g: g == page_text(page, "password.refusedCommon"), 3)
    assert ok, got
    assert_axe(page, "the server's owner, refused")
    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = { createOwner: { refused: 'bad_name' } }; }")
    submit.click()
    ok, got = settled(page, lambda: box.locator(".phone-error").inner_text(), lambda g: g == page_text(page, "users.nameBad"), 3)
    assert ok, got
    assert page.evaluate("document.activeElement.id") == "phone-owner-name", "the name is what to change"
    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = {}; }")
    submit.click()
    box.wait_for(state="detached")
    question = page.locator(".float.confirm-box")
    question.wait_for(state="visible")
    assert question.locator(".confirm-text").inner_text() == page_text(page, "connect.coreAlwaysQuestion"), "then Always asks"
    assert not bridge_calls(page, "core.setMode"), "nothing sent before the answer"
    question.locator(".confirm-yes").click()
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert core_writes(page) == [["core.createOwner", "anna", PHONE_PASSWORD]] * 3
    assert bridge_calls(page, "core.setMode") == [["core.setMode", "permanent"]]
    view = core_view(page)
    assert view["forgot"] and not view["noowner"] and view["mode"] == ["permanent"], f"an owner now: {view}"
    assert PHONE_PASSWORD not in page.content(), "no password stays on the page"


def test_connect_core_card_owner_of_a_kept_mode(new_context, case, watch, guard):
    """A mode kept without an owner offers to make one beside it; an app that answers that there is one already says so, and
    the card then offers the forgotten password."""
    page = open_core(new_context, guard, watch, core_config(owner=False, mode="foreground"))
    page.locator("#core-noowner-row").wait_for(state="visible")
    assert page.locator("#core-noowner-row p").inner_text() == page_text(page, "connect.coreNoOwner")
    assert not core_view(page)["forgot"]
    assert_axe(page, "the server on the phone without an owner")
    page.locator("#core-owner").click()
    box = phone_dialog(page)
    assert core_view(page)["mode"] == ["foreground"], "the mode stands"
    page.locator("#phone-owner-name").fill("anna")
    page.locator("#phone-owner-password").fill(PHONE_PASSWORD)
    page.locator("#phone-owner-password-again").fill(PHONE_PASSWORD)
    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = { createOwner: { refused: 'owner_exists' } }; }")
    box.locator("button[type=submit]").click()
    ok, got = settled(page, lambda: box.locator(".phone-error").inner_text(), lambda g: g == page_text(page, "connect.phoneOwnerExists"), 3)
    assert ok, got
    box.locator(".form-cancel").click()
    box.wait_for(state="detached")
    assert wait_until(page, "!document.getElementById('core-forgot-row').classList.contains('hidden')", 3)
    assert not core_view(page)["noowner"]
    assert not bridge_calls(page, "core.setMode"), "the mode was never sent"


def make_owner(page, keep=True):
    """Fills the owner's dialog for the user the page's server knows and sends it, the switch that stores the login left on or
    put off."""
    phone_dialog(page)
    page.locator("#phone-owner-name").fill("operator")
    page.locator("#phone-owner-password").fill(OPERATOR_PASSWORD)
    page.locator("#phone-owner-password-again").fill(OPERATOR_PASSWORD)
    if not keep:
        page.locator("label:has(#phone-owner-keep)").click()
    page.locator(".phone-dialog button[type=submit]").click()


def open_unowned(new_context, guard, watch, **more):
    """The connect page on a phone whose server has no owner and is off; once it runs it answers at the loopback."""
    return open_connect(new_context, guard, watch, own_config(core={"owner": False}, **more))


def assert_password_dropped(page):
    """The owner's password went to createOwner alone, and the page holds it nowhere."""
    calls = [c for c in bridge_calls(page) if OPERATOR_PASSWORD in json.dumps(c)]
    assert [c[0] for c in calls] == ["core.createOwner"], f"the password went to createOwner alone: {calls}"
    kept = page.evaluate("JSON.stringify([{...localStorage}, {...sessionStorage}, [...document.querySelectorAll('input')].map((i) => i.value)])")
    assert OPERATOR_PASSWORD not in kept and OPERATOR_PASSWORD not in page.content(), "no password stays on the page"


def test_connect_core_card_owner_login_is_stored(new_context, case, watch, guard):
    """Making the owner stores the login by fingerprint at once (AP MobileApp v2.7, Block 27): the switch is on as the dialog
    opens, and once the server runs "This phone" is added by the sign-in that saves a server pinned and its login kept, with
    no sheet and no page opened."""
    page = open_unowned(new_context, guard, watch)
    page.locator("#core-mode-foreground").click()
    phone_dialog(page)
    assert page.locator("#phone-owner-keep").is_checked(), "on by default"
    assert_axe(page, "the server's owner, with the switch")
    make_owner(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"
    got = page.evaluate("window.__fakeBridge.servers.map((s) => [s.name, s.lan || s.remote, s.session])")
    assert got == [[page_text(page, "connect.coreName"), CORE_URL, "operator"]], got
    sid = page.evaluate("window.__fakeBridge.servers[0].id")
    assert bridge_calls(page, "keep") == [["keep", sid, CORE_URL]]
    assert signin_calls(page) == ["signInStart", "signInFinish"]
    assert bridge_calls(page, "open") == [] and bridge_calls(page, "save") == [], "nothing opened, saved by the sign-in alone"
    assert not page.locator("#signin-dialog").is_visible(), "no sheet"
    assert_password_dropped(page)


def test_connect_core_card_owner_login_switched_off(new_context, case, watch, guard):
    """With the switch off the owner is made and the mode sent, and nothing is signed in or saved."""
    page = open_unowned(new_context, guard, watch)
    page.locator("#core-mode-foreground").click()
    make_owner(page, keep=False)
    core_says(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'probe')", 5)
    assert signin_calls(page) == [] and bridge_calls(page, "keep") == []
    assert page.evaluate("window.__fakeBridge.servers.length") == 0
    assert_password_dropped(page)


def test_connect_core_card_owner_without_a_biometric_has_no_switch(new_context, case, watch, guard):
    """A phone without a strong biometric is offered no stored login."""
    page = open_unowned(new_context, guard, watch, canStrong=False)
    page.locator("#core-mode-foreground").click()
    phone_dialog(page)
    assert page.locator("#phone-owner-keep").count() == 0


@pytest.mark.parametrize("how", ["start", "sign-in", "mode"])
def test_connect_core_card_owner_login_that_cannot_be_stored(new_context, case, watch, guard, how):
    """A start that fails, a sign-in that fails and a mode not taken drop the password and say in one line where the login
    can be stored (AP MobileApp v2.7, Block 27)."""
    more = {"start": {"coreFails": {"setMode": "no start"}}, "sign-in": {"signIn": {"error": {"start": "unreached"}}}, "mode": {}}[how]
    page = open_unowned(new_context, guard, watch, **more)
    if how == "mode":
        page.locator("#core-mode-permanent").click()
        make_owner(page)
        question = page.locator(".float.confirm-box")
        question.wait_for(state="visible")
        question.locator(".confirm-no").click()
    else:
        page.locator("#core-mode-foreground").click()
        make_owner(page)
    wait_toast(page, page_text(page, "connect.phoneLoginLater"))
    assert bridge_calls(page, "keep") == [] and "signInFinish" not in signin_calls(page)
    assert page.evaluate("window.__fakeBridge.servers.length") == 0
    assert_password_dropped(page)


@pytest.mark.parametrize("back", [True, False])
def test_connect_core_card_owner_login_waits_for_the_app_in_front(new_context, case, watch, guard, back):
    """Nothing is signed in while the app says it is not in front, as under Always with the add-on's setup over it; back in
    time the login is stored, else the line says where it can be."""
    page = open_unowned(new_context, guard, watch, holdFront=True)
    create_owner(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'front')", 15), f"asked: {bridge_calls(page)}"
    assert signin_calls(page) == [] and page.locator("#core-open").is_disabled(), "waits, the server's page not offered"
    if not back:
        page.evaluate("() => window.__fakeBridge.answerFront(false)")
        wait_toast(page, page_text(page, "connect.phoneLoginLater"))
        assert signin_calls(page) == [] and bridge_calls(page, "keep") == []
        return
    page.evaluate("() => { window.__fakeBridgeConfig.holdFront = false; window.__fakeBridge.answerFront(true); }")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"
    assert wait_until(page, "!document.getElementById('core-open').disabled", 5)


def test_connect_core_card_owner_login_waits_for_the_page_visible(new_context, case, watch, guard):
    """A page still hidden is waited for, the app in front or not."""
    page = open_unowned(new_context, guard, watch, holdFront=True)
    page.evaluate("""() => {
      window.__shown = 'hidden';
      Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => window.__shown });
    }""")
    create_owner(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'front')", 15), f"asked: {bridge_calls(page)}"
    page.evaluate("() => { window.__fakeBridgeConfig.holdFront = false; window.__fakeBridge.answerFront(true); }")
    frames(page)
    assert signin_calls(page) == [], "not while hidden"
    page.evaluate("() => { window.__shown = 'visible'; document.dispatchEvent(new Event('visibilitychange')); }")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"


def test_connect_core_card_owner_login_holds_the_card(new_context, case, watch, guard):
    """While the owner's login is stored, the mode is not changed and the data is not deleted, and Add server, whose first
    server is being saved, stays with the card under the user (D215-A); the saved "This phone" is under Servers."""
    page = open_unowned(new_context, guard, watch, signIn={"holdFinish": True})
    create_owner(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signInFinish')", 15), f"signing in: {bridge_calls(page)}"
    assert page.locator("#core-card").get_attribute("aria-busy") == "true"
    page.locator("#core-mode-off").click()
    assert core_view(page)["mode"] == ["foreground"], "the mode stands"
    assert bridge_calls(page, "core.setMode") == [["core.setMode", "foreground"]], "Off was not sent"
    assert card_places(page)["visible"], "the card stays"
    # the server off all the same, as by the add-on itself: its data is not deleted under the sign-in
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { mode: 'off', running: false, url: '' }); window.__fakeBridge.coreEvent(); }")
    open_page(page, "app")
    assert page.locator("#core-delete").is_visible() and page.locator("#core-delete").is_disabled()
    open_page(page, "add")
    page.evaluate("() => window.__fakeBridge.answerFinish()")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"
    assert wait_until(page, "document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 5)
    open_page(page, "app")
    assert page.locator("#core-delete").is_enabled(), "and may be deleted after"


def test_connect_core_card_owner_on_add_server_keeps_the_card(new_context, case, watch, guard):
    """Making the owner on Add server saves the first server; the page stays Add server, the card on it (D215-A), and the
    links lead to Servers, which has "This phone"."""
    page = open_unowned(new_context, guard, watch)
    create_owner(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"
    assert wait_until(page, "document.getElementById('core-card').getAttribute('aria-busy') === 'false'", 5)
    assert page.evaluate("pageNow()") == "add" and card_places(page) == {"cards": 1, "visible": True, "place": "main"}
    open_page(page, "servers")
    row(page, page_text(page, "connect.coreName")).wait_for()
    open_page(page, "add")
    assert not card_places(page)["visible"], "shown again, Add server has no card"


def create_owner(page):
    """Chooses a mode on the card and makes the owner, the switch left on."""
    page.locator("#core-mode-foreground").click()
    make_owner(page)


def test_connect_core_card_owner_login_prompt_not_passed(new_context, case, watch, guard):
    """A fingerprint prompt not passed, which keep answers with false, stores nothing and says so; "This phone" stays as the
    sign-in saved it."""
    page = open_unowned(new_context, guard, watch, storeLogin=[False])
    create_owner(page)
    wait_toast(page, page_text(page, "connect.phoneLoginLater"))
    assert len(bridge_calls(page, "keep")) == 1
    assert page.evaluate("window.__fakeBridge.servers.map((s) => s.login)") == [""]
    assert_password_dropped(page)


def test_connect_core_card_owner_sign_in_that_fails_leaves_the_entry_listed(new_context, case, watch, guard):
    """The app saves the server before it signs in: after a sign-in that fails the page reads the list again, so that the
    card opens that entry and adds no second one."""
    page = open_unowned(new_context, guard, watch, signIn={"failed": True})
    create_owner(page)
    wait_toast(page, page_text(page, "connect.phoneLoginLater"))
    assert bridge_calls(page, "keep") == []
    page.locator("#core-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), f"opened: {bridge_calls(page)}"
    sid = page.evaluate("window.__fakeBridge.servers[0].id")
    assert bridge_calls(page, "open") == [["open", sid, CORE_URL]]
    assert page.evaluate("window.__fakeBridge.servers.length") == 1 and bridge_calls(page, "save") == [], "no second entry"


@pytest.mark.parametrize("elsewhere", [False, True])
def test_connect_core_card_owner_login_replaces_the_entry_of_an_earlier_server(new_context, case, watch, guard, elsewhere):
    """An entry an earlier server of this phone left at the loopback, as after the add-on's data was cleared, is removed
    before the sign-in, so that the list has one "This phone"; one that names another address too is the user's to remove."""
    stale = server("s1", "This phone", "55555555-5555-4555-8555-555555555555", lan=CORE_URL, remote="https://box.example.org/" if elsewhere else "",
                   login="anna", session="anna")
    page = open_unowned(new_context, guard, watch, servers=[stale])
    show_card(page)  # the list is the first page, and has no card (D215-A)
    create_owner(page)
    if elsewhere:
        wait_toast(page, page_text(page, "connect.phoneLoginLater"))
        assert bridge_calls(page, "remove") == [] and signin_calls(page) == []
        assert page.evaluate("window.__fakeBridge.servers.map((s) => s.id)") == ["s1"]
        return
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 15), f"kept: {bridge_calls(page)}"
    assert bridge_calls(page, "remove") == [["remove", "s1", ""]]
    got = page.evaluate("window.__fakeBridge.servers.map((s) => [s.node, s.lan || s.remote, s.session])")
    assert got == [[CORE_NODE, CORE_URL, "operator"]], f"one entry, the new server's: {got}"


def test_connect_core_card_forgot_the_password(new_context, case, watch, guard):
    """Forgot the password (AP MobileApp v2.0, Block 7, D206-C) sets a new password of a user of the phone's server, beside the
    words that whoever holds the phone unlocked can: the users listed, the second factor turned off only where asked, the
    one-time code that comes of it shown once and not lost to Escape, and each refusal said in the dialog."""
    page = open_core(new_context, guard, watch, core_config(mode="foreground", **CORE_RUNS))
    row = page.locator("#core-forgot-row")
    row.wait_for(state="visible")
    assert row.locator("p").inner_text() == page_text(page, "connect.coreUnlocked")
    opener = page.locator("#core-forgot")
    assert opener.inner_text() == page_text(page, "connect.coreForgot")

    def opened():
        opener.click()
        box = phone_dialog(page)
        assert wait_until(page, "document.querySelectorAll('#phone-password-user option').length === 2", 3)
        return box

    def typed(box, user="bert"):
        page.locator("#phone-password-user").select_option(user)
        page.locator("#phone-password").fill(PHONE_PASSWORD)
        page.locator("#phone-password-again").fill(PHONE_PASSWORD)
        box.locator("button[type=submit]").click()

    box = opened()
    assert box.locator("h3").inner_text() == page_text(page, "connect.phonePasswordTitle")
    assert page.locator("#phone-password-user option").all_inner_texts() == ["anna", "bert"]
    assert page.locator("#phone-password-user").input_value() == "anna"
    assert not page.locator("#phone-password-factor").is_checked(), "the second factor stays unless asked"
    named_buttons(page, "the forgotten password")
    assert_axe(page, "the forgotten password")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert wait_until(page, "document.activeElement.id === 'core-forgot'", 3), "the focus back at its button"
    assert core_writes(page) == []

    typed(opened())
    page.locator("dialog.phone-dialog").wait_for(state="detached")
    wait_toast(page, page_text(page, "connect.phonePasswordDone", name="bert"))
    assert core_writes(page) == [["core.setPassword", "bert", PHONE_PASSWORD, False]]

    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = { setPassword: { refused: 'no_user' } }; }")
    box = opened()
    typed(box)
    ok, got = settled(page, lambda: box.locator(".phone-error").inner_text(), lambda g: g == page_text(page, "connect.phoneNoUser"), 3)
    assert ok, got
    page.evaluate("() => { window.__fakeBridgeConfig.coreAnswers = { setPassword: { code: 'abcde-fghij', code_expires_at: '2030-01-01T00:00:00Z' } }; }")
    box.locator("label.switch").click()
    box.locator("button[type=submit]").click()
    page.locator(".new-code-value").wait_for()
    assert page.locator(".new-code-value").inner_text() == "abcde-fghij"
    assert box.locator(".new-code-text").inner_text() == page_text(page, "connect.phoneCodeText", name="bert")
    assert_axe(page, "the forgotten password's code")
    page.keyboard.press("Escape")
    assert box.is_visible() and page.locator(".new-code-value").is_visible(), "the code shown once is not lost to Escape"
    assert new_code_shown(page) == "abcde-fghij"
    box.wait_for(state="detached")
    assert core_writes(page)[-1] == ["core.setPassword", "bert", PHONE_PASSWORD, True]
    assert PHONE_PASSWORD not in page.content(), "no password stays on the page"

    page.evaluate("() => { window.__fakeBridgeConfig.coreFails = { users: 'Massimo Server is busy.' }; }")
    opener.click()
    box = phone_dialog(page)
    ok, got = settled(page, lambda: box.locator(".phone-error").inner_text(), lambda g: g == page_text(page, "connect.coreFailed", error="Massimo Server is busy."), 3)
    assert ok, got
    assert box.locator("button[type=submit]").is_disabled(), "no user to set it for"


# The phone's own server (AP MobileApp v2.3): the node above, at the loopback and, with Other devices may connect, at the phone's
# address on the network over TLS under its own CA, which the phone does not trust.
OWN_CA = "SHA256:" + "e" * 43
OWN_IP = "192.168.1.44"
OWN_LAN = f"https://{OWN_IP}:8099/"
OWN_PLAIN = f"http://{OWN_IP}:8099/"  # which the phone's server answers to the phone itself in plain HTTP
OWN_LOOPBACK_TLS = CORE_URL  # the loopback's, over TLS as every address of the phone's server
OWN_STALE = "https://192.168.1.7:8099/"  # an address the phone had before: nothing answers there
OWN_STALE_PLAIN = "http://192.168.1.7:8099/"
OWN_ELSEWHERE = "https://192.168.1.50:8099/"  # the server moved to another box
OWN_BOX = {"node": CORE_NODE, "fingerprint": "SHA256:" + ":".join(["C3"] * 32), "self_signed": True, "ca": OWN_CA}
# another server with the phone's node under its own CA, as one whose backup the phone's was restored from without its key
PI_CA = "SHA256:" + "f" * 43
PI_BOX = dict(OWN_BOX, ca=PI_CA, fingerprint="SHA256:" + ":".join(["D4"] * 32))


def own_config(servers=(), core=None, **config):
    """A connect page on a phone whose own server runs, Other devices may connect: it answers at the loopback and at the phone's
    address on the network, over TLS under its own CA, and in plain HTTP nowhere but as an earlier server did at that address. core names the status's fields where they are not those of a server that runs."""
    status = dict(mode="permanent", lan=True, **CORE_RUNS) if core is None else core
    answers = {CORE_URL: OWN_BOX, OWN_LAN: OWN_BOX, OWN_PLAIN: {"node": CORE_NODE}}
    return dict({"servers": list(servers), "core": status, "answers": answers}, **config)


def own_link():
    """The link of the phone's own server, as its page gives it for another phone."""
    return a_link(node=CORE_NODE, ca=OWN_CA, name="Phone", addresses=(OWN_LAN,))


def own_sheet(page, name=None):
    """Waits for the sheet that says that a server to add is the phone's own, which the app keeps as name ("This phone" in the
    page's language where not given)."""
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-title").inner_text() == page_text(page, "connect.ownTitle")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.ownText", name=name or page_text(page, "connect.coreName"))
    assert page.locator("#move-yes").inner_text() == page_text(page, "connect.ownYes")


def assert_this_phone_opened(page):
    """The phone's server is in the list as "This phone", at the loopback alone, and was opened there."""
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    got = page.evaluate("window.__fakeBridge.servers.map((s) => [s.name, s.lan, s.remote])")
    assert got == [[page_text(page, "connect.coreName"), CORE_URL, ""]], f"one entry, at the loopback: {got}"
    sid = page.evaluate("window.__fakeBridge.servers[0].id")
    assert bridge_calls(page, "open") == [["open", sid, CORE_URL]]
    assert [c[1]["lan"] for c in bridge_calls(page, "save")] == [CORE_URL], "nothing saved at another address"
    assert bridge_calls(page, "trust") == [], "no certificate is trusted"


def old_entry(lan="", remote="", ca="", fp=""):
    """An entry of the phone's own server that an earlier app made at an address that is not the loopback's (v0.20.0-alpha.1),
    under a name of the user's and signed in there."""
    return dict(server("s1", "Kitchen", CORE_NODE, lan=lan, remote=remote, fp=fp, login="anna", session="anna"), ca_fingerprint=ca)


def assert_old_entry_opened(page, at, opens=1):
    """The entry of before is the one opened, at at, which is its LAN address now, its name and sign-in kept: no second entry is
    made, and nothing is trusted anew."""
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === {opens}", 5), "opened"
    got = page.evaluate("window.__fakeBridge.servers.map((s) => [s.id, s.name, s.lan, s.session, s.login])")
    assert got == [["s1", "Kitchen", at, "anna", "anna"]], f"one entry, moved, signed in as before: {got}"
    assert bridge_calls(page, "open")[-1] == ["open", "s1", at]
    assert [(c[1]["id"], c[1]["lan"]) for c in bridge_calls(page, "save")] == [("s1", at)], "the one save is of its address"
    assert bridge_calls(page, "trust") == [], "no certificate is trusted"


def loopback_probes(page):
    """The probes the page has asked the fake bridge for at the phone's own port."""
    return [c for c in bridge_calls(page, "probe") if any("127.0.0.1" in url for url in c[1])]


def test_connect_core_server_is_not_found_on_the_network(new_context, case, watch, guard):
    """Discovery hears the phone's own server at the phone's address on the network, and does not offer it; a server on the same
    phone that is not the add-on's, at another port, is offered and added as before, and one typed that another CA signed is
    confirmed by the password, as any new server is."""
    other, typed = f"https://{OWN_IP}:9000/", f"https://{OWN_IP}:9001/"
    config = own_config()
    config["answers"][other] = {"node": NODE3, "fingerprint": FP1}
    config["answers"][typed] = a_box(node=NODE2, ca=CA2)
    page = open_connect(new_context, guard, watch, config)
    assert probe_started(page, OWN_LOOPBACK_TLS), "the page asks who answers at the address the add-on gave"
    assert ["probe", [CORE_URL], ""] in bridge_calls(page, "probe"), "over TLS, nothing pinned by the page"
    hear(page, "Phone", OWN_IP, CORE_NODE)
    hear(page, "Termux", OWN_IP, NODE3, port=9000)
    page.locator(".found-server", has_text="Termux").wait_for()
    assert wait_until(page, "document.querySelectorAll('.found-server').length === 1", 3), "the phone's own is not offered"
    hear(page, "Phone", OWN_IP, CORE_NODE)
    assert page.evaluate("conn.found.map((f) => f.name)") == ["Termux"], "nor when heard again"
    hear(page, "Phone", OWN_IP, CORE_NODE, port=9000)
    assert page.evaluate("conn.found.map((f) => f.name)") == ["Termux"], "its node claimed at another server's address hides nothing"
    page.locator(".found-add").click()
    wait_toast(page, "Termux")
    assert page.evaluate("window.__fakeBridge.servers.map((s) => [s.name, s.lan])") == [["Termux", other]]
    open_add(page)
    add_typed(page, typed)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#move-dialog").is_hidden() and bridge_calls(page, "open") == [], "not the phone's own"


def test_connect_core_server_heard_before_it_is_known(new_context, case, watch, guard):
    """Discovery may hear the phone's own server before the page knows which it is: what is offered then goes once it is known,
    and a row's Add tapped meanwhile asks to open "This phone" instead of adding the server. A server that did not say who it is
    is asked again at the next status."""
    release = "() => { window.__fakeBridgeConfig.holdProbe = false; window.__fakeBridge.releaseProbes(); }"
    page = open_connect(new_context, guard, watch, own_config(holdProbe=True))
    assert probe_started(page, OWN_LOOPBACK_TLS)
    hear(page, "Phone", OWN_IP, CORE_NODE)
    found = page.locator(".found-server", has_text="Phone")
    found.wait_for()
    page.evaluate(release)
    found.wait_for(state="detached")

    page = open_connect(new_context, guard, watch, own_config(holdProbe=True))
    assert probe_started(page, OWN_LOOPBACK_TLS)
    hear(page, "Phone", OWN_IP, CORE_NODE)
    page.locator(".found-add").click()
    page.evaluate(release)
    own_sheet(page)
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)

    page = open_connect(new_context, guard, watch, own_config(holdProbe=True))
    assert probe_started(page, OWN_LOOPBACK_TLS)
    hear(page, "Phone", OWN_IP, CORE_NODE)
    found = page.locator(".found-server", has_text="Phone")
    found.wait_for()
    # nothing answers at the first question
    page.evaluate("(url) => { window.__fakeBridgeConfig.holdProbe = false; delete window.__fakeBridgeConfig.answers[url]; window.__fakeBridge.releaseProbes(); }", CORE_URL)
    assert found.count() == 1, "not known, so offered"
    page.evaluate("([url, node]) => { window.__fakeBridgeConfig.answers[url] = { node }; window.__fakeBridge.coreEvent(); }", [CORE_URL, CORE_NODE])
    found.wait_for(state="detached")


@pytest.mark.parametrize("typed", [OWN_LAN, f"http://{OWN_IP}:8099", f"{OWN_IP}:8099"], ids=["https", "plain", "host-and-port"])
def test_connect_core_server_typed_opens_this_phone(new_context, case, watch, guard, typed):
    """The phone's own server typed by its address on the network is not added there: the page says why, and Open saves it as
    "This phone" at the loopback, as the card's button does, and opens it; no password is asked at that address."""
    page = open_connect(new_context, guard, watch, own_config())
    add_typed(page, typed)
    own_sheet(page)
    assert_axe(page, "the question of the phone's own server")
    assert page.locator("#signin-dialog").is_hidden() and bridge_calls(page, "save") == [], "nothing asked of it, nothing saved yet"
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)
    assert wait_until(page, "document.getElementById('add-address').value === ''", 3), "the address is done with"


def test_connect_core_server_typed_asks_before_it_opens(new_context, case, watch, guard):
    """Cancel adds nothing and keeps the address typed, and a server that stopped while the question was open is not opened. One
    saved already is named by the name the list has for it, and Open opens that entry, adding nothing."""
    page = open_connect(new_context, guard, watch, own_config())
    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "open") == [], "Cancel adds nothing"
    assert page.locator("#add-address").input_value() == OWN_LAN

    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, address: '', url: '' }); window.__fakeBridge.coreEvent(); }")
    page.locator("#move-yes").click()
    assert wait_until(page, "!document.querySelector('#add-form button[type=submit]').classList.contains('busy')", 3)
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "open") == [], "nothing goes to the port of a server that is off"

    # one that restarts meanwhile, as in "while the app is open" after another app was looked at, is waited for
    page = open_connect(new_context, guard, watch, own_config())
    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { running: false, starting: true, address: '', url: '' }); window.__fakeBridge.coreEvent(); }")
    page.locator("#move-yes").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "open") == []
    page.evaluate("(url) => { Object.assign(window.__fakeBridge.core, { running: true, starting: false, address: '127.0.0.1:8099', url });"
                  " window.__fakeBridge.coreEvent(); }", CORE_URL)
    assert_this_phone_opened(page)

    page = open_connect(new_context, guard, watch, own_config(servers=[server("s1", "Pocket", CORE_NODE, lan=CORE_URL)]))
    wait_state(page, "Pocket", STATE[case.lang]["lan"])
    open_add(page)
    add_typed(page, OWN_LAN)
    own_sheet(page, name="Pocket")
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5)
    assert bridge_calls(page, "open") == [["open", "s1", CORE_URL]]
    assert bridge_calls(page, "save") == [] and len(page.evaluate("window.__fakeBridge.servers")) == 1, "nothing added"


@pytest.mark.parametrize("how", ["typed", "followed"])
def test_connect_core_server_link_opens_this_phone(new_context, case, watch, guard, how):
    """A link of the phone's own server, typed into Add or followed from another app, asks no question of adding it and none of
    its addresses is asked: it asks to open "This phone"."""
    config = own_config(links={LINK: own_link()}, pending=[own_link()] if how == "followed" else [])
    page = open_connect(new_context, guard, watch, config)
    if how == "typed":
        add_typed(page, LINK)
    own_sheet(page)
    assert page.locator("#link-dialog").is_hidden()
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)
    assert probes_started(page, OWN_LAN) == 0, "the link's address is not asked"


def test_connect_core_server_link_while_it_starts(new_context, case, watch, guard):
    """A link of the phone's own server followed from another app before the page was loaded, while the app's coming to the front
    starts the server: the page waits for the start, and never asks whether to add it."""
    config = own_config(core={"mode": "foreground", "lan": True, "starting": True}, pending=[own_link()])
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "window.__fakeBridge.coreAnswered >= 2 && window.__fakeBridge.calls.some((c) => c[0] === 'takeLink')", 3)
    assert page.locator("#link-dialog").is_hidden() and page.locator("#move-dialog").is_hidden()
    page.evaluate("(url) => { Object.assign(window.__fakeBridge.core, { starting: false, running: true, address: '127.0.0.1:8099', url });"
                  " window.__fakeBridge.coreEvent(); }", CORE_URL)
    own_sheet(page)
    assert page.locator("#link-dialog").is_hidden()
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)


@pytest.mark.parametrize("core", [{"mode": "off"}, {"mode": "foreground", "owner": False}, {"addon": "absent"}, {"addon": "untrusted"},
                                  {"addon": "unreachable"}], ids=["off", "no-owner", "no-add-on", "untrusted-add-on", "silent-add-on"])
def test_connect_core_server_that_does_not_run_is_not_asked(new_context, case, watch, guard, core):
    """Where the phone's server does not run, for want of a mode, an owner or the add-on, the page asks nothing at its port, and
    what discovery hears is offered as any server."""
    page = open_connect(new_context, guard, watch, own_config(core=core))
    assert wait_until(page, "window.__fakeBridge.coreAnswered >= 1", 3)
    hear(page, "Phone", OWN_IP, CORE_NODE)
    page.locator(".found-server", has_text="Phone").wait_for()
    assert loopback_probes(page) == []


def test_connect_core_server_started_while_the_page_is_open(new_context, case, watch, guard):
    """A server turned on while the page is open takes the phone's own off the list of those found; turned off again, what is
    announced with its node is offered, since another device may have that node now, and nothing is asked at its port
    meanwhile."""
    page = open_connect(new_context, guard, watch, own_config(core={"mode": "off", "lan": True}))
    hear(page, "Phone", OWN_IP, CORE_NODE)
    found = page.locator(".found-server", has_text="Phone")
    found.wait_for()
    page.locator("#core-mode-foreground").click()
    found.wait_for(state="detached")
    page.locator("#core-mode-off").click()
    # the line says it once the page has the app's answer: the mode checked and the app's own state change at the click
    core_says(page, "connect.coreStopped")
    asked = len(loopback_probes(page))
    hear(page, "Phone", OWN_IP, CORE_NODE)
    found.wait_for()
    assert len(loopback_probes(page)) == asked


@pytest.mark.parametrize("old, at", [({"lan": OWN_STALE, "ca": OWN_CA}, OWN_LOOPBACK_TLS),
                                     ({"lan": OWN_STALE, "fp": OWN_BOX["fingerprint"]}, OWN_LOOPBACK_TLS),
                                     ({"lan": OWN_STALE_PLAIN}, CORE_URL)], ids=["ca", "pin", "plain"])
def test_connect_core_server_card_opens_the_entry_of_an_earlier_address(new_context, case, watch, guard, old, at):
    """The card opens the entry that an earlier app made at the phone's address on the network: brought to the loopback, over TLS
    under its CA or pin and plain where it was kept plain. So it opens with Other devices may connect off, on no network and after
    the phone's address changed, as nothing answers at the address saved."""
    config = own_config(servers=[old_entry(**old)], core=dict(mode="permanent", lan=False, **CORE_RUNS))
    del config["answers"][OWN_LAN], config["answers"][OWN_PLAIN]
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Kitchen", STATE[case.lang]["offline"])
    show_card(page)
    page.locator("#core-open").click()
    assert_old_entry_opened(page, at)
    assert wait_until(page, "!document.getElementById('core-open').classList.contains('busy')", 3)
    show_card(page)
    page.locator("#core-open").click()
    assert_old_entry_opened(page, at, opens=2)


@pytest.mark.parametrize("way", ["link", "typed"])
def test_connect_core_server_link_or_address_opens_the_entry_of_an_earlier_address(new_context, case, watch, guard, way):
    """A link or a typed address of the phone's own server asks to open the entry that an earlier app made of it, under its name,
    and opens that one, instead of saying that the list has it."""
    config = own_config(servers=[old_entry(lan=OWN_LAN, ca=OWN_CA)], pending=[own_link()] if way == "link" else [])
    page = open_connect(new_context, guard, watch, config)
    if way == "typed":
        open_add(page)
        add_typed(page, OWN_LAN)
    own_sheet(page, name="Kitchen")
    assert bridge_calls(page, "save") == [], "nothing changed before the user says so"
    page.locator("#move-yes").click()
    assert_old_entry_opened(page, OWN_LOOPBACK_TLS)
    assert page.locator("#link-dialog").is_hidden()


def test_connect_core_server_entry_by_a_public_name_gets_the_loopback(new_context, case, watch, guard):
    """An entry reached by a public name, under a certificate the system trusts, takes the loopback as its address on the
    network, as the app pins the add-on's key there: the card opens it at the loopback, the public name stays, no second
    entry is made and nothing is trusted."""
    config = own_config(servers=[server("s1", "Kitchen", CORE_NODE, remote=HOME_REMOTE)])
    config["answers"][HOME_REMOTE] = {"node": CORE_NODE, "fingerprint": FP1}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Kitchen", STATE[case.lang]["remote"])
    show_card(page)
    page.locator("#core-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert bridge_calls(page, "open") == [["open", "s1", CORE_URL]]
    assert [(c[1]["id"], c[1]["lan"], c[1]["remote"]) for c in bridge_calls(page, "save")] == [("s1", CORE_URL, HOME_REMOTE)]
    assert bridge_calls(page, "trust") == []
    assert page.evaluate("window.__fakeBridge.servers.map((s) => s.id)") == ["s1"]


def test_connect_core_server_entry_at_the_loopback_is_not_moved_back(new_context, case, watch, guard):
    """An entry at the loopback is not moved to the address at which discovery hears the phone's server, though its row was last
    asked before that server started: it is asked at the loopback first. One that answers there no more, as a server moved to
    another box, is followed as any saved server."""
    config = own_config(servers=[old_entry(lan=OWN_LOOPBACK_TLS, ca=OWN_CA)], core={"mode": "off", "lan": True})
    loopback = {CORE_URL: config["answers"].pop(CORE_URL)}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Kitchen", STATE[case.lang]["offline"])
    page.evaluate("(more) => Object.assign(window.__fakeBridgeConfig.answers, more)", loopback)
    before = probes_started(page, OWN_LOOPBACK_TLS)
    hear(page, "Phone", OWN_IP, CORE_NODE)
    assert probe_started(page, OWN_LOOPBACK_TLS, before), "asked where it is"
    assert probes_started(page, OWN_LAN) == 0 and bridge_calls(page, "save") == [], "and left there"

    config = own_config(servers=[old_entry(lan=OWN_LOOPBACK_TLS, ca=OWN_CA)], core={"mode": "off", "lan": True})
    del config["answers"][CORE_URL]
    config["answers"][OWN_ELSEWHERE] = OWN_BOX
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Kitchen", STATE[case.lang]["offline"])
    hear(page, "Phone", "192.168.1.50", CORE_NODE)
    assert wait_until(page, f"window.__fakeBridge.servers[0].lan === {OWN_ELSEWHERE!r}", 5), "followed to where it answers"


@pytest.mark.parametrize("way", ["card", "link", "typed"])
def test_connect_core_server_entry_of_another_server_is_left(new_context, case, watch, guard, way):
    """An entry of the phone's node under another CA is another server's: the button, a link and a typed address of the phone's
    server neither move nor open it, ask nothing, and say that it is to be removed first, as the app keeps one entry of a node with
    a CA."""
    config = own_config(servers=[old_entry(lan=OWN_ELSEWHERE, ca=PI_CA)], pending=[own_link()] if way == "link" else [])
    config["answers"][OWN_ELSEWHERE] = PI_BOX
    page = open_connect(new_context, guard, watch, config)
    if way == "card":
        wait_state(page, "Kitchen", STATE[case.lang]["lan"])
        show_card(page)
        page.locator("#core-open").click()
    elif way == "typed":
        open_add(page)
        add_typed(page, OWN_LAN)
    wait_toast(page, page_text(page, "connect.ownOther", name="Kitchen"), bad=True)
    assert page.locator("#move-dialog").is_hidden() and page.locator("#link-dialog").is_hidden(), "nothing asked"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "open") == [] and bridge_calls(page, "trust") == []


def test_connect_core_server_of_another_ca_is_not_the_phones(new_context, case, watch, guard):
    """A link that names another CA than the phone's server shows is another server's, whatever node it names: it goes on as any
    server's, to the link's own question."""
    pi = a_link(node=CORE_NODE, ca=PI_CA, name="Pi", addresses=(OWN_ELSEWHERE,))
    config = own_config(pending=[pi])
    config["answers"][OWN_ELSEWHERE] = PI_BOX
    page = open_connect(new_context, guard, watch, config)
    page.locator("#link-dialog").wait_for(state="visible")
    assert page.locator("#move-dialog").is_hidden(), "not asked to open the phone's own"


def test_connect_core_server_entry_changed_while_it_is_asked_keeps_the_change(new_context, case, watch, guard):
    """The entry is saved as the list has it once the loopback answered: a name and a choice changed while it was asked stay."""
    page = open_connect(new_context, guard, watch, own_config(servers=[old_entry(lan=OWN_STALE, ca=OWN_CA)]))
    wait_state(page, "Kitchen", STATE[case.lang]["offline"])
    assert probe_started(page, OWN_LOOPBACK_TLS)
    before = probes_started(page, OWN_LOOPBACK_TLS)
    page.evaluate("window.__fakeBridgeConfig.holdProbe = true")
    show_card(page)
    page.locator("#core-open").click()
    assert probe_started(page, OWN_LOOPBACK_TLS, before), "the entry is asked for at the loopback"
    page.evaluate("() => { conn.servers = conn.servers.map((s) => ({ ...s, name: 'Pocket', ask: 'return' })); }")
    page.evaluate("() => { window.__fakeBridgeConfig.holdProbe = false; window.__fakeBridge.releaseProbes(); }")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    saved = [(c[1]["name"], c[1]["ask"], c[1]["lan"]) for c in bridge_calls(page, "save")]
    assert saved == [("Pocket", "return", OWN_LOOPBACK_TLS)], f"the address alone changed: {saved}"


@pytest.mark.parametrize("ca", [OWN_CA, PI_CA], ids=["own", "another"])
def test_connect_core_server_entry_whose_ca_the_app_just_learned(new_context, case, watch, guard, ca):
    """An entry pinned to a certificate that was renewed since is refused by the record the page holds, which lacks the CA the app
    has learned meanwhile: the list is read again and the entry judged once more, moved under the phone's CA and left as another
    server's under another."""
    old = old_entry(lan=OWN_STALE, fp="SHA256:" + ":".join(["E5"] * 32))
    page = open_connect(new_context, guard, watch, own_config(servers=[old]))
    wait_state(page, "Kitchen", STATE[case.lang]["offline"])
    page.evaluate("(ca) => { window.__fakeBridge.servers[0].ca_fingerprint = ca; }", ca)
    show_card(page)
    page.locator("#core-open").click()
    if ca == OWN_CA:
        assert_old_entry_opened(page, OWN_LOOPBACK_TLS)
    else:
        wait_toast(page, page_text(page, "connect.ownOther", name="Kitchen"), bad=True)
        assert bridge_calls(page, "save") == [] and bridge_calls(page, "open") == []


def test_connect_core_server_link_as_the_app_comes_back(new_context, case, watch, guard):
    """A link followed as the app comes back to the front is judged by the server as it runs now, not by the status of before,
    whose event may still be on its way: the page reads the status anew."""
    page = open_connect(new_context, guard, watch, own_config(core={"mode": "foreground", "lan": True}))
    assert wait_until(page, "window.__fakeBridge.coreAnswered >= 1", 3)
    page.evaluate("([url, link]) => { Object.assign(window.__fakeBridge.core, { running: true, address: '127.0.0.1:8099', url });"
                  " window.__fakeBridge.link(link); }", [CORE_URL, own_link()])
    own_sheet(page)
    assert page.locator("#link-dialog").is_hidden()
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)


def test_connect_core_server_started_while_its_link_is_asked(new_context, case, watch, guard):
    """A server that comes to run while the question of its link is open is judged again once the link's addresses answered,
    before any password: the page asks to open "This phone", and nothing is saved at the link's address."""
    page = open_connect(new_context, guard, watch, own_config(core={"mode": "off", "lan": True}, pending=[own_link()]))
    page.locator("#link-dialog").wait_for(state="visible")
    page.evaluate("(url) => Object.assign(window.__fakeBridge.core, { mode: 'permanent', running: true, address: '127.0.0.1:8099', url })",
                  CORE_URL)
    page.locator("#link-add").click()
    own_sheet(page)
    assert page.locator("#signin-dialog").is_hidden()
    page.locator("#move-yes").click()
    assert_this_phone_opened(page)


def test_connect_core_server_typed_while_it_starts(new_context, case, watch, guard):
    """An address of the phone's own server typed while it starts, when nothing answers there yet, is asked once it runs."""
    config = own_config(core={"mode": "foreground", "lan": True, "starting": True})
    del config["answers"][OWN_LAN]
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, OWN_LAN)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'core.status').length >= 2", 5), "waiting for the start"
    assert probes_started(page, OWN_LAN) == 0
    page.evaluate("([url, lan, box]) => { window.__fakeBridgeConfig.answers[lan] = box; Object.assign(window.__fakeBridge.core,"
                  " { starting: false, running: true, address: '127.0.0.1:8099', url }); window.__fakeBridge.coreEvent(); }",
                  [CORE_URL, OWN_LAN, OWN_BOX])
    own_sheet(page)


def test_connect_core_server_start_that_does_not_end(new_context, case, watch, guard):
    """A start of the phone's server that does not end holds an add up for a limit, once: a followed link says meanwhile that
    it is being checked and is then asked about as any link, and a later add does not wait for that start again."""
    other = "https://192.168.1.60:62910/"
    config = own_config(core={"mode": "foreground", "lan": True, "starting": True}, pending=[a_link()])
    config["answers"].update({LINK_LAN: a_box(), other: a_box(node=NODE3, ca=CA2)})
    page = open_connect(new_context, guard, watch, config, clock=True)
    wait_toast(page, page_text(page, "connect.link.checking"))
    assert page.locator("#link-dialog").is_hidden()
    page.clock.fast_forward("00:16")
    page.locator("#link-dialog").wait_for(state="visible")
    assert toast_gone(page), "the message goes with the wait"
    page.locator("#link-cancel").click()
    page.locator("#link-dialog").wait_for(state="hidden")
    open_add(page)
    asked = page.evaluate("Date.now()")
    add_typed(page, other)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.evaluate("Date.now()") - asked < 14000, "not waited for again"


def test_connect_core_server_ca_asked_again(new_context, case, watch, guard):
    """Where the server's CA did not come with its node, it is asked again, and a CA once known of the server stays: an https
    address on the network is known by the CA alone."""
    config = own_config()
    del config["answers"][OWN_LOOPBACK_TLS]
    page = open_connect(new_context, guard, watch, config)
    assert probe_started(page, OWN_LOOPBACK_TLS)
    page.evaluate("([url, box]) => { window.__fakeBridgeConfig.answers[url] = box; }", [OWN_LOOPBACK_TLS, OWN_BOX])
    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")

    # the server started anew, and its answer names no CA
    page.evaluate("([url, node]) => { window.__fakeBridgeConfig.answers[url] = { node }; Object.assign(window.__fakeBridge.core,"
                  " { running: false, address: '', url: '' }); window.__fakeBridge.coreEvent(); }", [OWN_LOOPBACK_TLS, CORE_NODE])
    page.evaluate("(url) => { Object.assign(window.__fakeBridge.core, { running: true, address: '127.0.0.1:8099', url });"
                  " window.__fakeBridge.coreEvent(); }", CORE_URL)
    add_typed(page, OWN_LAN)
    own_sheet(page)


def test_connect_core_server_asked_twice_is_saved_once(new_context, case, watch, guard):
    """Two questions about the phone's own server, of an address typed and of a link that came meanwhile, both answered with
    Open while the first opening is under way, save "This phone" once."""
    page = open_connect(new_context, guard, watch, own_config(holdSave=True))
    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.evaluate("(link) => window.__fakeBridge.link(link)", own_link())
    assert wait_until(page, "window.sheets.waiting.length === 1", 5)
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 5), "the first opening is under way"
    assert wait_until(page, "window.sheets.waiting.length === 0 && document.getElementById('move-dialog').open", 5)
    page.locator("#move-yes").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert not wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'save').length > 1", 2), "one opening"
    page.evaluate("window.__fakeBridge.answerSave()")
    assert_this_phone_opened(page)


def test_server_page_token_from_bridge(new_context, case, watch, guard):
    """In the app, the server's page takes its token from the bridge and
    keeps none in the browser: signed in with the app's token, Forget key
    hands the app null, a sign-in hands it the new session, and Sign out
    null again. The console is not watched: the page's requests without a
    token are refused on purpose, as in test_login.py."""
    clear_preferences()
    page = own_page(new_context, guard, watch, bridge={'kind': 'server', 'token': TOKEN})
    page.goto(URL)
    wait_rooms(page)
    assert page.evaluate("state.token") == TOKEN, "the page has the app's token"
    assert page.evaluate("localStorage.getItem('massimo.token')") is None, "and the browser keeps none"
    assert bridge_calls(page, "token") == [["token"]], "asked once, at the start"

    sign_out(page)
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "Forget key asks who is there"
    assert bridge_calls(page, "setToken") == [["setToken", None]], "and the app forgets the key"

    sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)  # the test's own waits follow: the app's session, the tiles
    # The rooms are still drawn behind the dialog: the session is waited for.
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'setToken').length >= 2", 10), "the sign-in hands the app its session"
    wait_rooms(page)
    sets = bridge_calls(page, "setToken")
    assert len(sets) == 2 and isinstance(sets[1][1], str) and sets[1][1] not in ("", TOKEN), f"the session goes to the app: {sets}"
    assert page.evaluate("state.token") == sets[1][1]
    assert page.evaluate("localStorage.getItem('massimo.token')") is None, "and not to the browser"

    open_personal_page(page)
    page.locator("#logout-btn").click()
    assert wait_until(page, "document.getElementById('login-dialog').open", 5)
    assert bridge_calls(page, "setToken")[-1] == ["setToken", None], "Sign out forgets the session in the app"


SIGN_IN_ANOTHER = {"en": "Sign in another way…", "de": "Anders anmelden…"}
SIGN_IN_PLAIN = {"en": "Sign in…", "de": "Anmelden…"}
OPEN_AS = {"en": "Open as {user}", "de": "Öffnen als {user}"}


def test_connect_login_by_fingerprint(new_context, case, watch, guard):
    """A tap on a server opens it with open(id, url) alone, the app asking
    for the fingerprint first as its rule says (AP MobileApp, D72-B,
    D74-A); a server with a kept login has Open as its user in its row's
    ⋯, the fingerprint its icon, and Sign in another way…, which opens its
    sign-in card without the prompt (open with {signIn: true}; AP
    AppPages v1.2, Block 12, D21-A). Its settings name the
    user with Turn off, which forgets it at the address the probe chose;
    Forget all stored credentials asks in place and forgets every one. Home
    is at an https:// address, where the fingerprint is asked: at a plain
    one the key goes nowhere and Open as shows no icon (AP ServerTrust, D26-A)."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_TLS, login="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob"),
                    server("s3", "Office", NODE3, remote=OFFICE_REMOTE)],
        "answers": {HOME_TLS: {"node": NODE1, "fingerprint": FP1}, CABIN_LAN: {"node": NODE2}},
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    home, cabin, office = row(page, "Home"), row(page, "Cabin"), row(page, "Office")
    open_as = row_item(home, "open")
    assert open_as.inner_text().strip() == OPEN_AS[case.lang].format(user="anna"), f"Open as the login's user: {open_as.inner_text()!r}"
    assert open_as.locator("use").get_attribute("href") == "#icon-fingerprint", "the fingerprint is asked first"
    button = home.locator(".server-menu-signin")
    assert button.inner_text().strip() == SIGN_IN_ANOTHER[case.lang] and button.locator("use").get_attribute("href") == "#icon-signin"
    page.keyboard.press("Escape")
    other = row_item(office, "signin")
    assert other.inner_text().strip() == SIGN_IN_PLAIN[case.lang], "neither a login nor a session: Sign in…"
    assert office.locator(".server-menu-open, .server-menu-sign-out, .server-menu-forget").count() == 0, "and nothing to open as, sign out or forget"
    page.keyboard.press("Escape")
    assert page.locator("#icon-signin").count() == 1, "the icon is the page's"
    named_buttons(page, "the list with kept logins")
    assert_axe(page, "the list with kept logins")

    home.locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3)
    assert bridge_calls(page, "open") == [["open", "s1", HOME_TLS]], f"a tap leaves the asking to the app: {bridge_calls(page, 'open')}"
    assert wait_until(page, "!conn.opening", 3), "one opening at a time, the first answered"
    row_item(home, "signin").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2", 3)
    assert bridge_calls(page, "open")[-1] == ["open", "s1", HOME_TLS, {"signIn": True}], f"the sign-in card, no prompt: {bridge_calls(page, 'open')}"
    # one opening at a time: a second tap while the app's prompt shows asks nothing
    assert wait_until(page, "!conn.opening", 3)
    page.evaluate("""() => { const b = window.massimo; const open = b.open; window.__open = open;
      b.open = (...a) => new Promise((resolve) => { window.__letOpenGo = () => resolve(open.apply(b, a)); }); }""")
    home.locator(".server-open").click()
    assert wait_until(page, "typeof window.__letOpenGo === 'function'", 3)
    home.locator(".server-open").click()
    page.evaluate("() => { window.__letOpenGo(); }")
    assert wait_until(page, "!conn.opening", 3)
    assert len(bridge_calls(page, "open")) == 3, f"the second tap asked nothing: {bridge_calls(page, 'open')}"
    page.evaluate("() => { window.massimo.open = window.__open; }")

    # Turn off: the fingerprint once, the key revoked at the probed address.
    open_settings(home)
    panel = home.locator(".server-panel")
    panel.wait_for(state="visible")
    open_section(panel, "login")
    assert "anna" in panel.locator(".server-login-kept").inner_text()
    panel.locator(".server-login-off").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forget')", 3)
    assert bridge_calls(page, "forget") == [["forget", "s1", HOME_TLS]]
    wait_toast(page, LOGIN_OFF_DONE[case.lang], kind="success")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-login-kept\")", 3), "the settings drawn again without it"
    assert home.locator(".server-menu-forget").count() == 0 and row_item(home, "signin").inner_text().strip() == SIGN_IN_PLAIN[case.lang], \
        "and the ⋯ without Open as and Forget login…"
    page.keyboard.press("Escape")

    # Forget all, from the ☰ where a login is kept: asked in the card
    # under the list, then every login forgotten.
    assert row_item(cabin, "forget").count() == 1, "Forget login… where a login is kept"
    page.keyboard.press("Escape")
    menu_entry(page, "menu-forget-all").click()
    ask = page.locator(".float.confirm-box")
    ask.wait_for(state="visible")
    assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 3), "the question gives the action the focus"
    named_buttons(page, "Forget all's question")
    assert_axe(page, "Forget all's question")
    ask.locator(".confirm-no").click()
    ask.wait_for(state="detached")
    assert bridge_calls(page, "forgetAll") == [], "No forgets nothing"
    menu_entry(page, "menu-forget-all").click()
    page.locator(".float.confirm-box .confirm-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forgetAll')", 3)
    ask.wait_for(state="detached")
    wait_toast(page, FORGOT_ALL[case.lang], kind="success")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s2'] .server-menu-forget\")", 3), "no login left on Cabin"
    page.locator("#servers-menu > summary").click()
    page.locator("#servers-menu[open]").wait_for()
    assert page.locator("#menu-forget-all").is_hidden(), "no login left, no Forget all"
    page.keyboard.press("Escape")


LOGIN_OFF_DONE = {"en": "The login by fingerprint of Home is forgotten: its key is revoked at the server",
                  "de": "Die Anmeldung mit Fingerabdruck bei Home ist vergessen: ihr Schlüssel ist beim Server widerrufen"}
FORGOT_ALL = {"en": "Every stored login is forgotten, and its key revoked at its server.",
              "de": "Alle gespeicherten Anmeldungen sind vergessen und ihre Schlüssel bei den Servern widerrufen."}
FORGET_ALL_SAYS = {"en": ["Each key is revoked at its server too", "the app signed out there"],
                   "de": ["Jeder Schlüssel wird auch bei seinem Server widerrufen", "die App dort abgemeldet"]}
FORGOT_PHONE = {"en": "Every stored login is forgotten.", "de": "Alle gespeicherten Anmeldungen sind vergessen."}
FORGOT_LEFT_ON = {"en": "The key on Cabin stays valid until the app signs in there again as the same user",
                  "de": "Der Schlüssel bei Cabin bleibt gültig, bis die App sich dort wieder als derselbe Benutzer anmeldet"}
FORGOT_LOCAL_ON = {"en": "The key on Shed is still listed there under My profile", "de": "Der Schlüssel bei Shed steht dort noch unter Mein Profil"}
LOGIN_OFF_LEFT = {"en": "is forgotten on this phone, and the app signed out; its key is still valid at the server",
                  "de": "ist auf diesem Telefon vergessen, und die App ist abgemeldet; ihr Schlüssel gilt beim Server noch"}
KEY_LEFT = {"en": "A key of this phone is still valid here: key {id} of {user}.", "de": "Ein Schlüssel dieses Telefons gilt hier noch: Schlüssel {id} von {user}."}
SHOW_IN_PROFILE = {"en": "Show in My profile", "de": "In Mein Profil zeigen"}
SHOW_KEY = {"en": "Show in My profile, key {id}", "de": "In Mein Profil zeigen, Schlüssel {id}"}
REMOVE_KEYS_LEFT = {"en": "Key 47 of this phone stays valid there", "de": "Schlüssel 47 dieses Telefons bleibt dort gültig"}
REMOVE_LOGIN = {"en": "Its login by fingerprint is forgotten first: its key is revoked at the server where it answers",
                "de": "Die Anmeldung mit Fingerabdruck wird zuerst vergessen: ihr Schlüssel wird beim Server widerrufen, wo er antwortet"}
REMOVED_KEYS = {"en": "Key 50 of this phone is still valid there", "de": "Schlüssel 50 dieses Telefons gilt dort noch"}

NODE4, NODE5, NODE6, NODE7 = ("44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555",
                              "66666666-6666-4666-8666-666666666666", "77777777-7777-4777-8777-777777777777")
BARN_LAN = "http://192.168.1.50:8099/"
SHED_LAN = "http://192.168.1.60:8099/"
SHED_TLS = "https://192.168.1.60:8443/"
ATTIC_LAN = "http://192.168.1.70:8099/"
GARAGE_LAN = "http://192.168.1.80:8099/"


def settings_of(page, name, section=None):
    """Opens a server's settings from its row's ⋯ and gives the panel, with
    section ("login", "info") that section shown, else Connection,
    the first."""
    r = row(page, name)
    open_settings(r, {"login": "logins", "info": "info"}.get(section, "settings"))
    panel = r.locator(".server-panel")
    panel.wait_for(state="visible")
    if section:
        open_section(panel, section)
    return panel


def open_section(panel, key):
    """Shows a section of a server's open settings by its tab (AP
    MobileApp, D111-A) and gives the panel."""
    panel.locator(f".server-tab[data-tab='{key}']").click()
    panel.locator(f".server-section[data-section='{key}']").wait_for(state="visible")
    return panel


def test_connect_keys_left(new_context, case, watch, guard):
    """The keys Turn off, Forget all and Remove could not revoke (AP
    MobileApp, D56-A, D57-A; the bridge's version 4), as the app's Revoker
    leaves them: Turn off that leaves one says so, at an address that
    answers and without one, and the open settings show it at once; Remove
    with a kept login asks to turn it off first and names the key it could
    not revoke; Remove warns of a key left; Forget all's question says each
    key is revoked and the app signed out, and its toast names the servers
    that keep a key, left or on the phone alone, and not one whose key was
    revoked; a server's settings show each key left with its id and user
    and Show in My profile, named for its key, which opens the server's page
    at My profile with the key marked (open with <address>#profile?key=<id>);
    a session found there revokes them, and the line goes."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob"),
                    server("s3", "Office", NODE3, remote=OFFICE_REMOTE, unrevoked=[{"user": "anna", "id": 47}]),
                    server("s4", "Barn", NODE4, lan=BARN_LAN, login="carl"), server("s5", "Shed", NODE5, lan=SHED_LAN, login="dora"),
                    server("s6", "Attic", NODE6, lan=ATTIC_LAN, login="eve"), server("s7", "Garage", NODE7, lan=GARAGE_LAN, login="fay")],
        "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}, OFFICE_REMOTE: {"node": NODE3}, BARN_LAN: {"node": NODE4},
                    GARAGE_LAN: {"node": NODE7}},
        "keys": {"s1": {"user": "anna", "id": 45}, "s2": {"user": "bob", "id": 46}, "s4": {"user": "carl", "id": 48},
                 "s5": {"user": "dora", "id": 0}, "s6": {"user": "eve", "id": 49}, "s7": {"user": "fay", "id": 50}},
        "unrevokable": ["s1", "s2", "s7"],
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Attic", STATE[case.lang]["offline"])

    # Turn off that cannot revoke, at an address that answers: the toast
    # says so, the line comes at once
    panel = settings_of(page, "Home", "login")
    assert panel.locator(".server-key-left").count() == 0, "no key left yet"
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, LOGIN_OFF_LEFT[case.lang], kind="warning")
    line = panel.locator(".server-key-left")
    line.wait_for(state="visible")
    assert KEY_LEFT[case.lang].format(id=45, user="anna") in line.inner_text()
    close_settings(row(page, "Home"))
    close_toasts(page)
    # and at none: Attic does not answer, its key left all the same
    panel = settings_of(page, "Attic", "login")
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, LOGIN_OFF_LEFT[case.lang], kind="warning")
    assert bridge_calls(page, "forget")[-1] == ["forget", "s6", ""]
    panel.locator(".server-key-left").wait_for(state="visible")
    assert KEY_LEFT[case.lang].format(id=49, user="eve") in panel.locator(".server-key-left").inner_text()
    # Show in My profile off while Attic does not answer, its title saying why, on once it answers (AP MobileApp, F33)
    show = panel.locator(".server-key-show")
    assert show.is_disabled() and show.get_attribute("title") == SHOW_OFF[case.lang], f"off, saying why: {show.get_attribute('title')!r}"
    page.evaluate(f"""() => {{ window.__fakeBridgeConfig.answers[{ATTIC_LAN!r}] = {{node: {NODE6!r}}};
      window.dispatchEvent(new CustomEvent('massimo', {{ detail: {{ type: 'network' }} }})); }}""")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s6'] .server-key-show\").disabled", 5), "on once the server answers"
    assert not show.get_attribute("title"), "nothing to say then"
    close_settings(row(page, "Attic"))
    close_toasts(page)

    # Remove with a kept login: turned off first, the key it could not
    # revoke named
    panel = settings_of(page, "Garage")
    remove_via_menu(panel)
    box = page.locator(".confirm-box")
    box.wait_for(state="visible")
    assert REMOVE_LOGIN[case.lang] in box.inner_text(), f"Remove says it forgets the login first: {box.inner_text()!r}"
    box.locator(".confirm-yes").click()
    row(page, "Garage").wait_for(state="detached")
    assert bridge_calls(page, "remove") == [["remove", "s7", GARAGE_LAN]]
    wait_toast(page, REMOVED_KEYS[case.lang], kind="warning")
    close_toasts(page)

    # Remove warns of a key left; No keeps the server
    panel = settings_of(page, "Office", "login")
    assert KEY_LEFT[case.lang].format(id=47, user="anna") in panel.locator(".server-key-left").inner_text()
    open_section(panel, "connection")
    remove_via_menu(panel)
    box = page.locator(".confirm-box")
    box.wait_for(state="visible")
    assert REMOVE_KEYS_LEFT[case.lang] in box.inner_text(), f"Remove warns of the key: {box.inner_text()!r}"
    box.locator(".confirm-no").click()
    assert len(bridge_calls(page, "remove")) == 1, "No keeps it"
    # a session found there revokes the key: the list read again, the line gone
    page.evaluate("() => { window.__fakeBridgeConfig.sessions = { s3: 'anna' }; window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } })); }")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s3'] .server-key-left\")", 5), "the key's line goes"
    close_settings(row(page, "Office"))

    # Forget all: the question says what it does; Cabin's key left, Shed's
    # forgotten on the phone alone (no id, no address), Barn's revoked
    menu_entry(page, "menu-forget-all").click()
    ask = page.locator(".float.confirm-box")
    ask.wait_for(state="visible")
    for said in FORGET_ALL_SAYS[case.lang]:
        assert said in ask.inner_text(), f"the question says {said!r}: {ask.inner_text()!r}"
    ask.locator(".confirm-yes").click()
    ask.wait_for(state="detached")
    text = wait_toast(page, FORGOT_LEFT_ON[case.lang], kind="warning")
    assert FORGOT_PHONE[case.lang] in text and FORGOT_LOCAL_ON[case.lang] in text, f"the toast names both: {text!r}"
    assert "Barn" not in text, f"a revoked key is not named: {text!r}"
    assert bridge_calls(page, "forgetAll") == [["forgetAll"]]
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s2'] .server-menu-forget\")", 3), "no login kept on Cabin now"
    close_toasts(page)

    # Cabin's key left, shown in its settings and in My profile
    panel = settings_of(page, "Cabin", "login")
    line = panel.locator(".server-key-left")
    assert line.count() == 1 and KEY_LEFT[case.lang].format(id=46, user="bob") in line.inner_text()
    show = line.locator(".server-key-show")
    assert show.inner_text() == SHOW_IN_PROFILE[case.lang]
    assert show.get_attribute("aria-label") == SHOW_KEY[case.lang].format(id=46), "named for its key"
    named_buttons(page, "a server's settings with a key left")
    assert_axe(page, "a server's settings with a key left")
    show.click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3)
    assert bridge_calls(page, "open") == [["open", "s2", CABIN_LAN + "#profile?key=46"]], f"My profile with the key marked: {bridge_calls(page, 'open')}"


LOGIN_OFF_LOCAL = {"en": "The login by fingerprint of Home is forgotten on this phone, and the app signed out; its key is still listed at the server under "
                         "My profile, to revoke there.",
                   "de": "Die Anmeldung mit Fingerabdruck bei Home ist auf diesem Telefon vergessen, und die App ist abgemeldet; ihr Schlüssel steht beim "
                         "Server noch unter Mein Profil und lässt sich dort widerrufen."}
REMOVED_REVOKED = {"en": "Cabin removed; its key is revoked at the server, and the app signed out there.",
                   "de": "Cabin entfernt; sein Schlüssel ist beim Server widerrufen, und die App ist dort abgemeldet."}
REMOVED_BOTH = {"en": ["Barn removed.", "Key 48 of this phone is still valid there", "Its login's key is still listed at the server under My profile"],
                "de": ["Barn entfernt.", "Schlüssel 48 dieses Telefons gilt dort noch", "Der Schlüssel seiner Anmeldung steht beim Server noch unter Mein Profil"]}


def removed(page, name):
    """Removes a server from its settings, Yes to the question."""
    panel = settings_of(page, name)
    remove_via_menu(panel)
    page.locator(".confirm-box .confirm-yes").click()
    row(page, name).wait_for(state="detached")


def test_connect_turn_off_and_remove_say_how_the_key_went(new_context, case, watch, guard):
    """What Turn off and Remove say of a login's key (AP MobileApp,
    Block 14): Turn off of a login kept without its key's id that the
    server does not revoke, the key listed at the server alone; Remove of a
    server whose key the server revokes; and Remove of one with an older key
    left whose login's key is listed at the server alone, both said."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob"),
                    server("s4", "Barn", NODE4, lan=BARN_LAN, login="carl", unrevoked=[{"user": "carl", "id": 48}])],
        "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}, BARN_LAN: {"node": NODE4}},
        "keys": {"s1": {"user": "anna", "id": 0}, "s2": {"user": "bob", "id": 46}, "s4": {"user": "carl", "id": 0}},
        "unrevokable": ["s1", "s4"],
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Barn", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, LOGIN_OFF_LOCAL[case.lang], kind="warning")
    assert panel.locator(".server-key-left").count() == 0, "nothing left by an id it does not know"
    close_settings(row(page, "Home"))
    close_toasts(page)
    removed(page, "Cabin")
    wait_toast(page, REMOVED_REVOKED[case.lang], kind="success")
    assert bridge_calls(page, "remove") == [["remove", "s2", CABIN_LAN]]
    close_toasts(page)
    removed(page, "Barn")
    text = wait_toast(page, REMOVED_BOTH[case.lang][0], kind="warning")
    assert all(part in text for part in REMOVED_BOTH[case.lang]), f"both said: {text!r}"


def test_connect_turn_off_key_refused(new_context, case, watch, guard):
    """Turn off of a login whose key the server refuses (`401`, as for a key
    revoked, ended or given a new secret elsewhere; AP MobileApp, D137-A,
    D142-A) says what happened and no more, whether the key's id is known or
    not; the key's id is noted, and the settings show no line for it."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob")],
        "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}},
        "keys": {"s1": {"user": "anna", "id": 45}, "s2": {"user": "bob", "id": 0}},
        "refusing": ["s1", "s2"],
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, page_text(page, "connect.loginOffRefused", name="Home"))
    noted = page.evaluate("window.__fakeBridge.servers.find((s) => s.id === 's1').unrevoked.filter((k) => k.id === 45 && k.refused === true && !k.code).length")
    assert noted == 1, "the key's id is noted as refused, with no code"
    assert panel.locator(".server-key-left").count() == 0, "a refused key shows no line: the app cannot tell whether it lives"
    close_settings(row(page, "Home"))
    close_toasts(page)
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    other = settings_of(page, "Cabin", "login")
    other.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, page_text(page, "connect.loginOffRefused", name="Cabin"))
    assert other.locator(".server-key-left").count() == 0, "nothing noted by an id it does not know"


def test_connect_forget_all_says_nothing_more_of_a_refused_key(new_context, case, watch, guard):
    """Forget all has no sentence of its own for a server whose key the
    server refused, and does not say its key was revoked: its toast is the
    one that says the stored logins are forgotten (AP MobileApp, D142-A)."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")],
        "answers": {HOME_LAN: {"node": NODE1}},
        "keys": {"s1": {"user": "anna", "id": 45}},
        "refusing": ["s1"],
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    menu_entry(page, "menu-forget-all").click()
    ask = page.locator(".float.confirm-box")
    ask.wait_for(state="visible")
    ask.locator(".confirm-yes").click()
    ask.wait_for(state="detached")
    # not "its key revoked at its server": the server refused the key, and the app cannot tell which it was
    text = wait_toast(page, page_text(page, "connect.forgotAllPhone"))
    assert page_text(page, "connect.forgotAll") not in text, f"it does not say the key was revoked: {text!r}"
    assert said_n(page, "connect.forgotKeysLeft", 1, names="Home") not in text, f"not said as a key that stays valid: {text!r}"


def test_connect_remove_says_one_line_of_a_refused_key(new_context, case, watch, guard):
    """Remove's question, for a refused key left, and its toast, for a key
    refused as the login turned off, say one line each: if the key is still
    listed under My profile at the server, revoke it there; a key whose id is
    not known says it without the number (AP MobileApp, D142-A)."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna"),
                    server("s2", "Cabin", NODE2, lan=CABIN_LAN, unrevoked=[{"user": "bob", "id": 47, "refused": True}]),
                    server("s3", "Barn", NODE4, lan=BARN_LAN, login="carl")],
        "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}, BARN_LAN: {"node": NODE4}},
        "keys": {"s1": {"user": "anna", "id": 45}, "s3": {"user": "carl", "id": 0}},
        "refusing": ["s1", "s3"],
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    remove_via_menu(settings_of(page, "Cabin"))
    question = page.locator(".confirm-box").inner_text()
    assert said_n(page, "connect.removeKeysRefused", 1, ids="47", name="Cabin") in question, f"its question: {question!r}"
    page.locator(".confirm-box .confirm-yes").click()
    row(page, "Cabin").wait_for(state="detached")
    close_toasts(page)
    removed(page, "Home")
    text = wait_toast(page, said_n(page, "connect.removedKeysRefused", 1, ids="45", name="Home"), kind="warning")
    assert said_n(page, "connect.removedKeys", 1, ids="45") not in text
    # a refused key whose id is not known says it without the number
    close_toasts(page)
    wait_state(page, "Barn", STATE[case.lang]["lan"])
    removed(page, "Barn")
    wait_toast(page, page_text(page, "connect.removedKeyRefusedUnknown", name="Barn"), kind="warning")


def test_connect_settings_show_no_line_for_a_refused_key(new_context, case, watch, guard):
    """A key left whose own revoke the server refused shows no line in the
    server's settings, as the app cannot tell whether it lives; another key
    left shows its line as before (AP MobileApp, D142-A)."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, unrevoked=[{"user": "anna", "id": 45, "refused": True}, {"user": "anna", "id": 46}])],
        "answers": {HOME_LAN: {"node": NODE1}},
    }
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    lines = panel.locator(".server-key-left")
    lines.first.wait_for(state="visible")
    texts = [lines.nth(i).inner_text() for i in range(lines.count())]
    assert len(texts) == 1 and KEY_LEFT[case.lang].format(id=46, user="anna") in texts[0], f"only the other key has a line: {texts!r}"


def test_connect_login_refused(new_context, case, watch, guard):
    """A kept key the server refused at a tap is forgotten by the app: the
    open says why in the toast, and the list read again loses the row's
    Forget login… and Open as."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}},
              "openLogin": "error:the server no longer takes the kept key"}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    before = len(bridge_calls(page, "servers"))
    row(page, "Home").locator(".server-open").click()
    wait_toast(page, "no longer takes", bad=True)
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-forget\")", 3), "no login kept, no Forget login…"
    assert len(bridge_calls(page, "servers")) > before, "the list read again"


SIGNED_OUT_ALL = {"en": "Signed out of every server", "de": "Bei jedem Server abgemeldet"}
CERT_SELF = {"en": "the certificate itself (self-signed)", "de": "das Zertifikat selbst (selbst signiert)"}


LINK = "https://app.massimo.metaworx.ch/add#v=1&n=" + NODE2
LINK_LAN = "https://192.168.1.60:62910/"
LINK_REMOTE = "https://cabin.example.org/"


def a_link(node=NODE2, ca=CA1, name="Cabin", addresses=(LINK_LAN, LINK_REMOTE)):
    """What the app's readLink answers of a link (Link.kt)."""
    return {"node": node, "ca": ca, "name": name, "addresses": list(addresses)}


def a_box(node=NODE2, ca=CA1):
    """How a box answers at its address: its self-signed certificate, signed by its CA."""
    return {"node": node, "fingerprint": FP1, "self_signed": True, "ca": ca}


def probed_address(page, address):
    """Whether the page probed address."""
    return any(address in c[1] for c in bridge_calls(page, "probe"))


def test_connect_add_by_a_link(new_context, case, watch, guard):
    """A link typed into Add asks first, with the name and the addresses
    as the link gives them, and sends nothing before Add (AP ServerTrust,
    "The link and its code"). Added, no fingerprint is compared, an
    address answering with the link's node and a CA of the link's
    fingerprint, which is then pinned; both addresses are saved, and a
    name of markup stays text."""
    name = "<img src=x onerror=alert(1)>"
    config = {"servers": [], "answers": {LINK_LAN: a_box()}, "links": {LINK: a_link(name=name)}}
    page = open_connect(new_context, guard, watch, config)
    dlg = page.locator("#link-dialog")

    add_typed(page, LINK)
    dlg.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == name
    assert page.locator("#link-name").evaluate("(e) => getComputedStyle(e).overflow") == "hidden", "a name draws nothing over the addresses"
    assert page.locator("#link-addresses li").all_inner_texts() == [LINK_LAN, LINK_REMOTE]
    assert page.locator("#link-dialog img").count() == 0, "the link's name is text"
    assert page.locator("#link-text").inner_text() == page_text(page, "connect.link.text")
    assert_axe(page, "the question of a link")
    assert bridge_calls(page, "probe") == [], "nothing of the link is asked before Add"
    page.locator("#link-cancel").click()
    dlg.wait_for(state="hidden")
    assert bridge_calls(page, "probe") == [] and bridge_calls(page, "save") == [], "Cancel adds nothing"
    assert page.locator("#add-address").input_value() == LINK, "the link stays in the field"

    add_typed(page, LINK)
    dlg.wait_for(state="visible")
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "onerror")
    assert not page.locator("#fp-dialog").is_visible(), "no fingerprint to compare"
    saved = bridge_calls(page, "save")[-1][1]
    assert (saved["name"], saved["node"], saved["lan"], saved["remote"]) == (name, NODE2, LINK_LAN, LINK_REMOTE), saved
    assert bridge_calls(page, "trust")[-1][2:] == [FP1, True], "the certificate, and with it the CA, pinned for the server added"
    assert page.evaluate("window.__fakeBridge.servers[0].ca_fingerprint") == CA1
    assert page.locator("#add-address").input_value() == ""


def other_way(page):
    """Takes "I sign in another way" on the sign-in sheet of a link, and its
    sentence's Add."""
    page.locator("#signin-other").click()
    page.locator("#move-yes").click()


def saved_calls(page, count):
    """The page's save calls once there are count of them (the page's calls are read after the wait on their number)."""
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'save').length === {count}", 5), f"{count} saves"
    return bridge_calls(page, "save")


def test_connect_link_away_from_home_pins_the_key_it_names(new_context, case, watch, guard):
    """A link scanned away from home, where only the public address
    answers over a certificate the phone trusts (AP ServerTrust, the link's
    `ca`): the app proves the key of that address's signed answer is the
    link's before anything is saved, and on a match the server is saved
    with the link's LAN address too and has the key pinned as confirmed,
    which no trust sheet asked."""
    config = {"servers": [], "answers": {LINK_REMOTE: {"node": NODE2}}, "linkKeys": {LINK_REMOTE: CA1}, "links": {LINK: a_link()}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, LINK)
    page.locator("#link-dialog").wait_for(state="visible")
    assert bridge_calls(page, "linkKey") == [], "nothing is asked before Add"
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "Cabin")
    assert not page.locator("#fp-dialog").is_visible(), "no fingerprint to compare"
    saved = saved_calls(page, 1)[-1][1]
    assert (saved["node"], saved["lan"], saved["remote"], saved["link_ca"]) == (NODE2, LINK_LAN, LINK_REMOTE, CA1), saved
    assert bridge_calls(page, "linkKey") == [["linkKey", LINK_REMOTE, NODE2, CA1]], "the address that answered is asked"
    assert bridge_calls(page, "trust") == [], "no certificate is trusted: the key is the link's word"
    assert page.evaluate("window.__fakeBridge.servers[0].ca_fingerprint") == CA1, "pinned as confirmed"


@pytest.mark.parametrize("keys, said", [
    ({LINK_REMOTE: CA2}, "connect.link.caOther"),
    ({LINK_REMOTE: "error:The address did not prove it."}, "connect.link.unshown"),
], ids=["another-key", "not-proven"])
def test_connect_link_away_from_home_refuses_a_key_it_does_not_name(new_context, case, watch, guard, keys, said):
    """The signed answer at the public address carries another key than the
    link's, or proves nothing: the server is not added and nothing of the
    link is saved, its LAN address too, and the page says so in words of its
    own, with the address."""
    config = {"servers": [], "answers": {LINK_REMOTE: {"node": NODE2}}, "linkKeys": keys, "links": {LINK: a_link()}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    wait_toast(page, page_text(page, said, address="cabin.example.org"), bad=True)
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'linkKey').length === 1", 5)
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "nothing is added"
    assert page.evaluate("window.__fakeBridge.servers.length") == 0


def assert_link_added_nothing(page):
    """Nothing of a link is saved or trusted, and no trust question is asked."""
    assert not page.locator("#fp-dialog").is_visible(), "a link never reaches the trust question"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "nothing is added"
    assert page.evaluate("window.__fakeBridge.servers.length") == 0


@pytest.mark.parametrize("ca, answers, said, address", [
    ("", {LINK_REMOTE: {"node": NODE2}}, "connect.link.unshown", None),
    ("", {LINK_LAN: a_box()}, "connect.link.unshown", None),
    (CA1, {LINK_REMOTE: {"node": NODE2}}, "connect.link.unshown", None),
    (CA1, {LINK_LAN: a_box(ca=CA2)}, "connect.link.caOther", "192.168.1.60:62910"),
    (CA1, {LINK_LAN: a_box(node=NODE3)}, "connect.link.unshown", None),
    (CA1, {LINK_LAN: {"node": NODE2, "fingerprint": FP1, "self_signed": True}}, "connect.link.unshown", None),
    (CA1, {}, "connect.noAnswer", "192.168.1.60:62910"),
], ids=["no-ca-public", "no-ca-box", "address-not-asked", "another-ca", "another-node", "no-box-ca", "no-answer"])
def test_connect_link_not_proven_adds_nothing(new_context, case, watch, guard, ca, answers, said, address):
    """A link adds a server only where its `ca` is proven (AP AppPages v2.2,
    Block 31, D55-A): without `ca`, at an address the app does not ask for
    its key, under another CA or node, at a certificate no box CA signed, or
    with no address answering, nothing is added and nothing asked."""
    config = {"servers": [], "answers": answers, "linkKeys": {LINK_REMOTE: CA1} if not ca else {}, "links": {LINK: a_link(ca=ca)}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, LINK)
    if ca:
        page.locator("#link-add").click()
    wait_toast(page, page_text(page, said, address=address) if address else page_text(page, said), bad=True)
    if not ca:
        assert not page.locator("#link-dialog").is_visible(), "a link without `ca` is not asked about"
        assert bridge_calls(page, "probe") == [] and bridge_calls(page, "linkKey") == [], "nothing is asked for a link without `ca`"
    assert_link_added_nothing(page)


def test_connect_link_over_plain_http_adds_nothing(new_context, case, watch, guard):
    """A plain address proves nothing: a link whose only answer is over plain
    HTTP adds nothing (D57-A: plain HTTP only where the user typed it)."""
    plain = "http://192.168.1.60:8099/"
    config = {"servers": [], "answers": {plain: {"node": NODE2}}, "linkKeys": {plain: CA1},
              "links": {LINK: a_link(addresses=(plain,))}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    wait_toast(page, page_text(page, "connect.link.unshown"), bad=True)
    assert_link_added_nothing(page)


def test_connect_link_saves_no_plain_address_beside_a_proven_one(new_context, case, watch, guard):
    """A link with a plain address and an https:// one, both answering with
    its node: the proven one alone is saved, the plain one in no slot
    (D57-A)."""
    plain = "http://192.168.1.60:8099/"
    config = {"servers": [], "answers": {plain: {"node": NODE2}, LINK_REMOTE: {"node": NODE2}}, "linkKeys": {LINK_REMOTE: CA1},
              "links": {LINK: a_link(addresses=(plain, LINK_REMOTE))}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "Cabin")
    saved = saved_calls(page, 1)[-1][1]
    assert (saved["lan"], saved["remote"]) == ("", LINK_REMOTE), saved


def open_new_server(new_context, guard, watch, **more):
    """The connect page with nothing saved and a box at LINK_LAN whose
    certificate only the password can confirm."""
    watch.expected += [("/api/v1/login/finish", 401)]  # a sign-in dropped (64 zero bytes as KE3)
    config = {"servers": [], "answers": {LINK_LAN: a_box()}}
    config.update(more)
    return open_connect(new_context, guard, watch, config)


def sign_new(page, password=OPERATOR_PASSWORD, user="operator"):
    """Fills the sheet's form and presses Enter."""
    page.locator("#signin-dialog").wait_for(state="visible")
    page.locator("#login-user").fill(user)
    page.locator("#login-password").fill(password)
    page.locator("#login-password").press("Enter")


def origin(url):
    """An address without its path, as a redirect is named."""
    u = urllib.parse.urlsplit(url)
    return f"{u.scheme}://{u.netloc}"


def nobody():
    """A name no user has, for a sign-in a test leaves unfinished: the drop
    counts as a failed sign-in of the name, and a shared name would reach
    the server's lockout over the worker's tests."""
    return "nobody-" + uuid.uuid4().hex[:8]


def signin_says(page, text):
    """Waits for the sheet's line to say text."""
    assert wait_until(page, f"(document.querySelector('#login-error') || {{}}).textContent?.includes({json.dumps(text)})", 10), \
        f"the sheet says {text!r}: {page.locator('#signin-dialog').inner_text()!r}"


def signin_calls(page):
    """The sign-in's calls made so far, by name."""
    return [c[0] for c in bridge_calls(page) if c[0].startswith("signIn")]


def assert_unproven_silent(page, what):
    """Nothing the server presented is anywhere in the page before the check."""
    html = page.content()
    for secret in (FP1, CA1):
        assert secret not in html, f"{what}: no fingerprint in the page"


def test_connect_password_confirms_a_new_server(new_context, case, watch, guard):
    """A new server that shows a box CA gets the sign-in sheet, not a
    fingerprint to compare (AP AppPages v2.2, Block 31, D55-A): the right
    password has the app check, save and sign in, and the page opens it. The
    password leaves the page in no call, and nothing of the server is shown
    before the check."""
    page = open_new_server(new_context, guard, watch)
    add_typed(page, LINK_LAN)
    dlg = page.locator("#signin-dialog")
    dlg.wait_for(state="visible")
    assert page.locator("#signin-title").inner_text() == page_text(page, "connect.signin.title")
    assert page.locator("#signin-text").inner_text() == page_text(page, "connect.signin.above", address="192.168.1.60:62910")
    assert page.locator("#signin-moved").count() == 0
    assert page.evaluate("document.activeElement.id") == "login-user", "the focus on the name"
    assert not page.locator("#fp-dialog").is_visible()
    assert_unproven_silent(page, "the form")
    assert_axe(page, "the sign-in that confirms a server")
    sign_new(page)
    wait_toast(page, page_text(page, "connect.added", name="192.168.1.60:62910"))
    dlg.wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 10), "its page is opened"
    assert signin_calls(page) == ["signInStart", "signInFinish"], signin_calls(page)
    assert bridge_calls(page, "signInStart") == [["signInStart", LINK_LAN, "operator", "", ""]]
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [] and bridge_calls(page, "keep") == [], "the app saves it; no login kept"
    assert OPERATOR_PASSWORD not in json.dumps(bridge_calls(page)), "the password is in no call"
    assert page.locator("#login-password").input_value() == "", "the field emptied"


def test_connect_password_confirms_after_a_redirect(new_context, case, watch, guard):
    """A redirect is named with both addresses above the form, and the
    target is what is signed in at."""
    typed, target = "https://cabin.example.org/", "https://box.example.org/"
    page = open_new_server(new_context, guard, watch, answers={typed: {**a_box(), "moved_to": target}})
    add_typed(page, typed)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-moved").inner_text() == page_text(page, "connect.fpMoved", **{"from": origin(typed), "address": origin(target)})
    assert page.locator("#signin-text").inner_text() == page_text(page, "connect.signin.above", address="box.example.org")
    sign_new(page)
    wait_toast(page, "box.example.org")
    assert bridge_calls(page, "signInStart")[0][1] == target


def test_connect_password_that_does_not_open_answers_nothing(new_context, case, watch, guard):
    """A password that does not open the server's answer says both causes,
    saves nothing, drops the start before the next one and empties the field;
    a second try with the right one adds the server."""
    page = open_new_server(new_context, guard, watch)
    add_typed(page, LINK_LAN)
    sign_new(page, "not-the-password")
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    assert signin_calls(page) == ["signInStart", "signInDrop"]
    assert wait_until(page, "document.getElementById('login-password').value === ''", 5), "the field is emptied"
    assert wait_until(page, "document.activeElement.id === 'login-password'", 5), "the focus where it goes on"
    assert page.locator("#signin-other").is_visible(), "another way stays for an address typed"
    assert_unproven_silent(page, "a password that does not open")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    page.locator("#login-password").press("Enter")
    wait_toast(page, "192.168.1.60")
    assert signin_calls(page) == ["signInStart", "signInDrop", "signInStart", "signInFinish"]


@pytest.mark.parametrize("call, code, key", [
    ("start", "busy", "connect.signin.busy"),
    ("start", "unreached", "connect.signin.unreached"),
    ("start", "something_new", "connect.signin.unreached"),
    ("finish", "expired", "connect.signin.unreached"),
    ("finish", "check_failed", "connect.signin.checkFailed"),
    ("finish", "other_server", "connect.signin.otherServer"),
    ("finish", "listed", "connect.signin.unreached"),
], ids=["busy", "unreached", "unknown", "expired", "check-failed", "other-server", "listed-unknown"])
def test_connect_password_refusals_say_their_own_words(new_context, case, watch, guard, call, code, key):
    """Each refusal is told by its code in the page's words, never in the
    app's; after the password opened the answer, no other way is offered."""
    page = open_new_server(new_context, guard, watch, signIn={"error": {call: code}})
    add_typed(page, LINK_LAN)
    sign_new(page)
    signin_says(page, page_text(page, key, address="192.168.1.60:62910"))
    assert "_" not in code or code not in page.locator("#signin-dialog").inner_text(), "the app's message is shown nowhere"
    assert page.locator("#signin-dialog").is_visible()
    assert page.locator("#signin-other").count() == (1 if call == "start" else 0), "no other way once the answer opened"
    assert page.locator("#signin-compare").count() == 0, "no comparison"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == []
    assert not page.locator("#fp-dialog").is_visible()
    assert_unproven_silent(page, code)


@pytest.mark.parametrize("call, code", [("start", "cert_dates"), ("finish", "save_failed")])
def test_connect_password_refusals_say_the_apps_words(new_context, case, watch, guard, call, code):
    """The dates of a certificate are the app's own words, and a failed save
    says the phone's reason."""
    page = open_new_server(new_context, guard, watch, signIn={"error": {call: code}})
    add_typed(page, LINK_LAN)
    sign_new(page)
    said = "the app's text of " + code
    signin_says(page, said if code == "cert_dates" else page_text(page, "connect.saveFailed", error=said))


@pytest.mark.parametrize("answer", [{"ksf": "m=1,t=1,p=1 SERVERWORDS"}, {"ke2": "SERVERWORDS"}], ids=["ksf", "ke2"])
def test_connect_password_shows_no_server_words(new_context, case, watch, guard, answer):
    """A stretching or an answer that is not of the contract's form reads as a
    server that did not answer."""
    page = open_new_server(new_context, guard, watch, signIn=answer)
    add_typed(page, LINK_LAN)
    sign_new(page, user=nobody())
    signin_says(page, page_text(page, "connect.signin.unreached", address="192.168.1.60:62910"))
    assert "SERVERWORDS" not in page.content()


def test_connect_password_ceiling_runs_no_stretching(new_context, case, watch, guard):
    """A server that asks for more stretching than the ceiling has none of it
    run: the start is dropped and the server is confirmed another way."""
    page = open_new_server(new_context, guard, watch, signIn={"ksf": "m=65537,t=4,p=4"})
    add_typed(page, LINK_LAN)
    page.locator("#signin-dialog").wait_for(state="visible")
    page.evaluate("() => { window.stretched = 0; const k = window.keyStretching; window.keyStretching = (x) => { window.stretched++; return k(x); }; }")
    sign_new(page, user=nobody())
    compared(page, "connect.signin.ksf")
    assert page.evaluate("window.stretched") == 0
    assert wait_until(page, "window.__fakeBridge.dropped === 1", 5)
    assert "signInFinish" not in signin_calls(page)


@pytest.mark.parametrize("close", ["cancel", "back"])
def test_connect_password_closed_while_a_start_runs_drops_its_handle(new_context, case, watch, guard, close):
    """Cancel or Back while signInStart runs closes the sheet, and the handle
    is dropped as it comes; nothing is added."""
    page = open_new_server(new_context, guard, watch, signIn={"holdStart": True})
    add_typed(page, LINK_LAN)
    sign_new(page, user=nobody())
    assert wait_until(page, "!!window.__fakeBridge.answerStart", 10)
    signin_says(page, page_text(page, "connect.signin.checking"))
    if close == "cancel":
        page.locator("#signin-cancel").click()
    else:
        page.evaluate("window.__fakeBridge.back()")
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert wait_until(page, "document.getElementById('login-password').value === ''", 5), "the field emptied as the sheet closed"
    page.evaluate("window.__fakeBridge.answerStart()")
    assert wait_until(page, "window.__fakeBridge.dropped === 1", 5), "the handle dropped"
    assert "signInFinish" not in signin_calls(page)
    assert page.evaluate("window.__fakeBridge.servers.length") == 0


def test_connect_password_while_finish_runs_is_held(new_context, case, watch, guard):
    """While signInFinish runs there is no Cancel and Back closes nothing: its
    answer decides. A second Enter starts nothing."""
    page = open_new_server(new_context, guard, watch, signIn={"holdFinish": True})
    add_typed(page, LINK_LAN)
    sign_new(page)
    page.locator("#login-password").press("Enter")
    assert wait_until(page, "!!window.__fakeBridge.answerFinish", 20)
    assert page.locator("#signin-cancel").is_disabled()
    assert page.evaluate("window.__fakeBridge.back()"), "Back reaches the page"
    assert page.locator("#signin-dialog").is_visible(), "and closes nothing"
    assert signin_calls(page) == ["signInStart", "signInFinish"], "one start"
    page.evaluate("window.__fakeBridge.answerFinish()")
    wait_toast(page, "192.168.1.60")
    page.locator("#signin-dialog").wait_for(state="hidden")


@pytest.mark.parametrize("answer, said", [({"failed": True}, "connect.signin.failed"), ({"step": "enrol"}, "connect.signin.factor"),
                                          ({"step": "setup_code"}, "connect.signin.factor")], ids=["failed", "enrol", "setup-code"])
def test_connect_password_sign_in_that_goes_no_further(new_context, case, watch, guard, answer, said):
    """A sign-in that failed after the check, or a step the app does not
    answer: the server is added, the page says so and opens it."""
    page = open_new_server(new_context, guard, watch, signIn=answer)
    add_typed(page, LINK_LAN)
    sign_new(page)
    wait_toast(page, page_text(page, said))
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 10)
    assert page.evaluate("window.__fakeBridge.servers.length") == 1


def test_connect_password_of_a_server_removed_meanwhile_opens_nothing(new_context, case, watch, guard):
    """A server removed from the list while signInFinish ran is not opened."""
    page = open_new_server(new_context, guard, watch, signIn={"removed": True})
    add_typed(page, LINK_LAN)
    sign_new(page)
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'servers').length >= 2", 10), "the list read again"
    assert bridge_calls(page, "open") == []


@pytest.mark.parametrize("switch, strong", [(False, True), (True, True), (False, False)], ids=["off", "on", "no-biometric"])
def test_connect_password_keeps_the_login_by_its_switch(new_context, case, watch, guard, switch, strong):
    """The switch keeps the login by fingerprint after the sign-in, and
    stands only where the phone has one."""
    page = open_new_server(new_context, guard, watch, canStrong=strong)
    add_typed(page, LINK_LAN)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-keep").count() == (1 if strong else 0)
    if switch:
        page.locator("#signin-keep").check(force=True)
    sign_new(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 10)
    assert [c[2] for c in bridge_calls(page, "keep")] == ([LINK_LAN] if switch else [])


def test_connect_password_then_the_second_factor(new_context, case, watch, guard, after_pages):
    """A user with a second factor gives the code in the same sheet: a wrong
    one is said and the field emptied, the right one signs in."""
    name = f"sf-new-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    secret, _ = opaque_factor_user(new_context, guard, watch, name)
    watch.expected += [("/api/v1/login/second", 401)]
    page = open_new_server(new_context, guard, watch)
    add_typed(page, LINK_LAN)
    sign_new(page, FACTOR_PASSWORD, name)
    code = page.locator("#signin-code")
    code.wait_for()
    assert page.locator("#signin-dialog").is_visible()
    code.fill(wrong_totp(secret))
    code.press("Enter")
    page.locator("#signin-dialog .second-error").filter(has_text=re.compile(".")).wait_for()
    code.fill(totp_code(secret, 1))
    code.press("Enter")
    wait_toast(page, "192.168.1.60")
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 10)


def test_connect_password_is_not_asked_for_a_server_the_list_has(new_context, case, watch, guard):
    """An address that shows the CA of a saved server goes the way it goes
    today: no sheet, nothing sent."""
    home = {**server("s1", "Home", NODE2, remote=HOME_REMOTE, fp=FP2), "ca_fingerprint": CA1}
    page = open_new_server(new_context, guard, watch, servers=[home], answers={LINK_LAN: a_box(), HOME_REMOTE: {"node": NODE2}})
    open_add(page)
    add_typed(page, LINK_LAN)
    wait_toast(page, "Home")
    assert not page.locator("#signin-dialog").is_visible() and signin_calls(page) == []


def compared(page, why=None):
    """Waits for the comparison in the sheet, with why it is asked."""
    page.locator("#signin-compare").wait_for(state="visible")
    assert page.locator("#login-form").count() == 0 and not page.locator("#fp-dialog").is_visible()
    if why:
        assert page.locator("#signin-why").inner_text() == page_text(page, why)
    else:
        assert page.locator("#signin-why").count() == 0


def give(page, text):
    """Gives text to the comparison."""
    page.locator("#signin-shown").fill(text)
    page.locator("#signin-shown").press("Enter")


CA_LINK = "massimo:add?v=2&shown"
OTHER_LINK = "massimo:add?v=2&other"
BAD_LINK = "massimo:add?v=2&bad"


@pytest.mark.parametrize("given", [CA1, CA1[len("SHA256:"):], FP1, FP1[len("SHA256:"):].replace(":", "").lower(), "  " + FP1.lower().replace(":", " "), CA_LINK],
                         ids=["ca-key", "ca-key-bare", "certificate", "no-separators", "spaced", "link"])
def test_connect_compare_takes_the_servers_link_or_fingerprint(new_context, case, watch, guard, given):
    """"I sign in another way" asks for the server's link or fingerprint, and
    that text alone adds it (D56-A): the server is pinned and saved, with no
    Trust button and nothing of what it showed in the page before."""
    page = open_new_server(new_context, guard, watch, links={CA_LINK: a_link()})
    add_typed(page, LINK_LAN)
    page.locator("#signin-other").click()
    compared(page)
    said = page.locator("#signin-ask").inner_text()
    assert " ".join(said.split()) == page_text(page, "connect.signin.compare", command="massimo tls show"), said
    assert page.evaluate("document.activeElement.id") == "signin-shown", "the focus in the field"
    assert page.locator("#signin-dialog").get_attribute("aria-labelledby") == "signin-ask"
    assert_unproven_silent(page, "the comparison")
    assert_axe(page, "the comparison")
    assert signin_calls(page) == [], "no sign-in was started"
    give(page, given)
    wait_toast(page, page_text(page, "connect.added", name="192.168.1.60:62910"))
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "trust")[-1][2:] == [FP1, True], "pinned"
    assert bridge_calls(page, "save")[-1][1]["node"] == NODE2


@pytest.mark.parametrize("given", [FP2, CA2, FP1[:len(FP1) // 2], CA1.upper(), OTHER_LINK, BAD_LINK, "yes"],
                         ids=["another-certificate", "another-key", "a-part", "key-of-another-case", "another-link", "newer-link", "words"])
def test_connect_compare_refuses_any_other_text(new_context, case, watch, guard, given):
    """A text that is not the server's is said so with the address alone: the
    server is not added, and nothing of what it showed is in the page."""
    page = open_new_server(new_context, guard, watch, links={OTHER_LINK: a_link(ca=CA2), BAD_LINK: {"error": "newer"}})
    add_typed(page, LINK_LAN)
    page.locator("#signin-other").click()
    give(page, given)
    assert wait_until(page, "!!document.getElementById('signin-mismatch').textContent", 5)
    assert page_text(page, "connect.signin.noMatch", address="192.168.1.60:62910") in page.locator("#signin-mismatch").inner_text()
    assert_unproven_silent(page, "after a mismatch")
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == []
    page.locator("#signin-cancel").click()
    page.locator("#signin-dialog").wait_for(state="hidden")


def test_connect_compare_of_a_server_without_a_box_ca(new_context, case, watch, guard):
    """A new self-signed server with no box CA is compared at once, after a
    redirect with both addresses named; no password is asked."""
    typed, target = "https://cabin.example.org/", "https://box.example.org/"
    page = open_new_server(new_context, guard, watch, answers={typed: {"node": NODE2, "fingerprint": FP1, "self_signed": True, "moved_to": target}})
    add_typed(page, typed)
    compared(page)
    assert page.locator("#signin-moved").inner_text() == page_text(page, "connect.fpMoved", **{"from": origin(typed), "address": origin(target)})
    assert FP1 not in page.content()
    assert signin_calls(page) == []


@pytest.mark.parametrize("code, why", [("no_users", "connect.signin.noUsers"), ("no_box_ca", None)])
def test_connect_start_that_can_check_nothing_asks_the_comparison(new_context, case, watch, guard, code, why):
    """A server without users, or one the app finds no box CA at, is compared,
    a server without users said to be one."""
    page = open_new_server(new_context, guard, watch, signIn={"error": {"start": code}})
    add_typed(page, LINK_LAN)
    sign_new(page)
    compared(page, why)
    assert_unproven_silent(page, code)


def open_link(page):
    """Adds by the link typed into Add, to the sign-in sheet."""
    add_typed(page, LINK)
    page.locator("#link-add").click()
    page.locator("#signin-dialog").wait_for(state="visible")


def cancel_sheet(page):
    page.locator("#signin-cancel").click()
    page.locator("#signin-dialog").wait_for(state="hidden")


@pytest.mark.parametrize("judged", ["check_failed", "expired", "not-opened"])
def test_connect_link_whose_answer_was_judged_offers_no_other_way(new_context, case, watch, guard, judged):
    """Once the server's answer to a link's sign-in was judged, opened or not,
    there is one outcome: the same link offers no other way again (D55-A).
    After a check that failed, the focus is on Cancel."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()},
                           signIn={} if judged == "not-opened" else {"error": {"finish": judged}})
    open_link(page)
    assert page.locator("#signin-other").count() == 1
    if judged == "not-opened":
        sign_new(page, "not-the-password", nobody())
        key = "connect.signin.notOpened"
    else:
        sign_new(page)
        key = "connect.signin.checkFailed" if judged == "check_failed" else "connect.signin.unreached"
    signin_says(page, page_text(page, key, address="192.168.1.60:62910"))
    assert page.locator("#signin-other").count() == 0
    focused = "signin-cancel" if judged == "check_failed" else "login-password"
    assert wait_until(page, f"document.activeElement.id === '{focused}'", 5), "the focus where it goes on"
    cancel_sheet(page)
    open_link(page)
    assert page.locator("#signin-other").count() == 0, "nor when the link is opened again"


def test_connect_password_mistyped_after_a_failed_check_takes_the_focus_back(new_context, case, watch, guard):
    """The focus on Cancel is the failed check's alone: a try after it whose
    password opens nothing puts the focus into the password again."""
    page = open_new_server(new_context, guard, watch, signIn={"error": {"finish": "check_failed"}})
    add_typed(page, LINK_LAN)
    sign_new(page)
    signin_says(page, page_text(page, "connect.signin.checkFailed", address="192.168.1.60:62910"))
    assert wait_until(page, "document.activeElement.id === 'signin-cancel'", 5)
    # by the button, as on a phone: Enter would leave the focus in the field
    page.locator("#login-user").fill(nobody())
    page.locator("#login-password").fill("not-the-password")
    page.locator("#login-form button[type=submit]").click()
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    assert wait_until(page, "document.activeElement.id === 'login-password'", 5)


# what the page keeps of the judged links: each id with the time it was barred at
STORED = "JSON.parse(localStorage.getItem('massimo.barred') || '{}')"
NOT_OPENED = "192.168.1.60:62910"


def judge_wrong(page):
    """A wrong password at the open sign-in sheet of a link, which judges the
    server's answer, and the sheet closed."""
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address=NOT_OPENED))
    cancel_sheet(page)


def offered(page):
    """Opens the link again and says whether its sheet offers another way;
    the sheet is closed again."""
    open_link(page)
    count = page.locator("#signin-other").count()
    cancel_sheet(page)
    return count == 1


@pytest.mark.parametrize("judged", ["not-opened", "check_failed"])
def test_connect_link_judged_is_barred_after_the_app_is_opened_again(new_context, case, watch, guard, judged):
    """The bar is kept on the phone: a new page, as of an app closed and opened
    again, offers no other way either (D59-D)."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()}, signIn={} if judged == "not-opened" else {"error": {"finish": judged}})
    open_link(page)
    if judged == "not-opened":
        judge_wrong(page)
    else:
        sign_new(page)
        signin_says(page, page_text(page, "connect.signin.checkFailed", address=NOT_OPENED))
    context = page.context
    page.close()
    page = context.new_page()
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    page.goto(CONNECT)
    page.locator("#servers").wait_for(state="visible")
    open_add(page)
    assert not offered(page)


def test_connect_link_barred_ends_after_a_day(new_context, case, watch, guard):
    """The bar holds for a day and no longer, on a page left open too."""
    page = open_connect(new_context, guard, watch, {"servers": [], "answers": {LINK_LAN: a_box()}, "links": {LINK: a_link()}}, clock=True)
    watch.expected += [("/api/v1/login/finish", 401)]
    open_add(page)
    open_link(page)
    judge_wrong(page)
    page.clock.fast_forward("23:59:00")
    assert not offered(page), "shortly before the day ends"
    page.clock.fast_forward("01:01")
    assert offered(page), "a day after"


def test_connect_link_barred_later_than_now_ends_a_day_from_now(new_context, case, watch, guard):
    """A time later than the phone's clock, which was set back, counts as now:
    the bar neither ends early nor lasts more than a day from then."""
    page = open_connect(new_context, guard, watch, {"servers": [], "answers": {LINK_LAN: a_box()}, "links": {LINK: a_link()}}, clock=True)
    page.evaluate("([ids, later]) => localStorage.setItem('massimo.barred', JSON.stringify(Object.fromEntries(ids.map((id) => [id, Date.now() + later]))))",
                  [[NODE2, CA1], 10 * 24 * 3600 * 1000])
    page.reload()
    page.locator("#servers").wait_for(state="visible")
    open_add(page)
    assert not offered(page), "it does not end early"
    assert page.evaluate(f"Object.values({STORED}).every((at) => at <= Date.now())"), "kept as now"
    page.clock.fast_forward("24:00:01")
    assert offered(page)


def test_connect_link_barred_a_day_ago_is_dropped_as_the_page_starts(new_context, case, watch, guard):
    """An entry a day old leaves the storage with the page's start, not only
    with the next judged try."""
    page = open_new_server(new_context, guard, watch)
    page.evaluate("([old, fresh]) => localStorage.setItem('massimo.barred', JSON.stringify({[old]: Date.now() - 24 * 3600 * 1000, [fresh]: Date.now()}))",
                  [NODE2, CA1])
    page.reload()
    page.locator("#servers").wait_for(state="visible")
    assert page.evaluate(f"Object.keys({STORED})") == [CA1]


def test_connect_link_judged_again_starts_the_day_anew(new_context, case, watch, guard):
    """Each further judged try bars the link for a day from then."""
    page = open_connect(new_context, guard, watch, {"servers": [], "answers": {LINK_LAN: a_box()}, "links": {LINK: a_link()}}, clock=True)
    watch.expected += [("/api/v1/login/finish", 401)]
    open_add(page)
    open_link(page)
    judge_wrong(page)
    page.clock.fast_forward("10:00:00")
    open_link(page)
    judge_wrong(page)
    page.clock.fast_forward("15:00:00")
    assert not offered(page), "a day after the first try, within a day of the second"


def test_connect_password_comparison_lifts_no_bar(new_context, case, watch, guard):
    """A server added by the comparison, no password at it, keeps the bar of
    its link."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()})
    open_link(page)
    judge_wrong(page)
    before = page.evaluate(STORED)
    assert sorted(before) == sorted([NODE2, CA1])
    add_typed(page, LINK_LAN)
    page.locator("#signin-other").click()
    compared(page)
    give(page, CA1)
    wait_toast(page, "192.168.1.60")
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert page.evaluate(STORED) == before


@pytest.mark.parametrize("other_ca", [False, True], ids=["the-same-ca", "a-link-of-another-ca"])
def test_connect_password_by_address_lifts_the_bar_of_its_server(new_context, case, watch, guard, other_ca):
    """A right password at the server's address adds it and lifts the bar of
    its node and CA key, and of nothing else: a link of the same node that
    names another CA key stays barred (D59-D)."""
    other = "https://192.168.1.77:62910/"
    link = a_link(ca=CA2, addresses=(other,)) if other_ca else a_link()
    page = open_new_server(new_context, guard, watch, links={LINK: link}, answers={LINK_LAN: a_box(), other: a_box(NODE2, CA2)})
    open_link(page)
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.77:62910" if other_ca else NOT_OPENED))
    cancel_sheet(page)
    add_typed(page, LINK_LAN)
    sign_new(page)
    wait_toast(page, "192.168.1.60")
    assert page.evaluate(f"Object.keys({STORED})") == ([CA2] if other_ca else [])
    page.reload()  # the fake bridge's list is empty again: the server removed
    page.locator("#servers").wait_for(state="visible")
    open_add(page)
    assert offered(page) is not other_ca


def test_connect_link_that_added_its_server_is_not_barred(new_context, case, watch, guard):
    """A link whose sign-in added the server offers the other way again, the
    server removed since."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()}, signIn={"removed": True})
    open_link(page)
    sign_new(page)
    page.locator("#signin-dialog").wait_for(state="hidden")
    open_link(page)
    assert page.locator("#signin-other").count() == 1


def test_connect_link_that_waited_behind_a_judged_one_offers_no_other_way(new_context, case, watch, guard):
    """The bar is read as the sheet's turn comes, not as it is asked: a second
    link of the same server, asked while the first's sheet was open."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link(name="First")}, holdProbe=True)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 1", 5)
    page.evaluate("(l) => { window.__fakeBridge.link(l); }", a_link(name="Second"))
    page.locator("#link-dialog").wait_for(state="visible")
    page.locator("#link-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 2", 5)
    page.evaluate("() => { window.__fakeBridgeConfig.holdProbe = false; window.__fakeBridge.releaseProbes(); }")
    assert wait_until(page, "window.sheets.waiting.length === 1 && window.sheets.id === 'signin-dialog'", 5), "the second waits"
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    page.locator("#signin-cancel").click()
    assert wait_until(page, "window.sheets.waiting.length === 0 && window.sheets.id === 'signin-dialog'", 5), "the second's turn"
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-other").count() == 0


@pytest.mark.parametrize("code", ["no_users", "ca_other"])
def test_connect_late_refusal_leaves_the_next_sheet_open(new_context, case, watch, guard, code):
    """A refusal that comes after its sheet was closed does nothing to the
    sheet open by then, and is not told."""
    other = "https://192.168.1.77:62910/"
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()}, answers={LINK_LAN: a_box(), other: a_box(NODE3, CA2)},
                           signIn={"holdStart": True, "error": {"start": code}})
    open_link(page)
    sign_new(page, user=nobody())
    assert wait_until(page, "!!window.__fakeBridge.answerStart", 10)
    cancel_sheet(page)
    add_typed(page, other)
    page.locator("#signin-dialog").wait_for(state="visible")
    page.evaluate("() => window.__fakeBridge.answerStart()")  # resolves once the page has its refusal
    frames(page)
    assert page.locator("#signin-dialog").is_visible() and "192.168.1.77" in page.locator("#signin-text").inner_text()
    assert page.locator("#move-dialog").is_hidden()
    assert page.locator("#toasts .toast-card").count() == 0


@pytest.mark.parametrize("code, key", [("check_failed", "connect.signin.checkFailed"), ("other_server", "connect.signin.otherServer"),
                                       ("save_failed", "connect.saveFailed")])
def test_connect_password_refusal_of_a_sheet_closed_anyway_is_told(new_context, case, watch, guard, code, key):
    """A held sheet the browser closed all the same (Escape twice): what the
    check found is said as a message."""
    page = open_new_server(new_context, guard, watch, signIn={"holdFinish": True, "error": {"finish": code}})
    add_typed(page, LINK_LAN)
    sign_new(page)
    assert wait_until(page, "!!window.__fakeBridge.answerFinish", 20)
    page.evaluate("document.getElementById('signin-dialog').close()")  # what the second Escape does
    page.locator("#signin-dialog").wait_for(state="hidden")
    page.evaluate("() => { window.__fakeBridge.answerFinish(); }")
    wait_toast(page, page_text(page, key, address="192.168.1.60:62910", error="the app's text of save_failed"), bad=True)


@pytest.mark.parametrize("first", ["typed", "link"])
def test_connect_password_opens_no_page_over_a_link_that_came(new_context, case, watch, guard, first):
    """A link that came while the app checked is asked about: the server added
    is shown and said, and its page is not opened."""
    other = "https://192.168.1.77:62910/"
    page = open_new_server(new_context, guard, watch, answers={LINK_LAN: a_box(), other: a_box(NODE3, CA2)}, signIn={"holdFinish": True})
    if first == "typed":
        add_typed(page, LINK_LAN)
    else:
        page.evaluate("(l) => { window.__fakeBridge.link(l); }", a_link())
        page.locator("#link-add").click()
    sign_new(page)
    assert wait_until(page, "!!window.__fakeBridge.answerFinish", 20)
    page.evaluate("(l) => { window.__fakeBridge.link(l); }", a_link(node=NODE3, ca=CA2, name="Second", addresses=(other,)))
    page.evaluate("() => { window.__fakeBridge.answerFinish(); }")
    wait_toast(page, "192.168.1.60" if first == "typed" else "Cabin")
    page.locator("#link-dialog").wait_for(state="visible")
    # the open would come before the add ends: a typed Add's button is free then, and a link's next one is asked only after it
    if first == "typed":
        assert wait_until(page, "!document.querySelector('#add-form button[type=submit]').disabled", 5), "the add ended"
    assert bridge_calls(page, "open") == []


@pytest.mark.parametrize("listed", [None, {"id": "nosuch"}], ids=["no-id", "an-id-the-list-has-not"])
def test_connect_password_listed_without_the_server_says_no_answer(new_context, case, watch, guard, listed):
    home = server("s1", "Home", NODE2, remote=HOME_REMOTE, fp=FP2)
    page = open_new_server(new_context, guard, watch, servers=[home], answers={LINK_LAN: a_box(), HOME_REMOTE: {"node": NODE2}}, signIn={"listed": listed})
    open_add(page)
    add_typed(page, LINK_LAN)
    sign_new(page)
    signin_says(page, page_text(page, "connect.signin.unreached", address="192.168.1.60:62910"))


def test_connect_password_listed_at_a_typed_address_names_the_saved_server(new_context, case, watch, guard):
    """A typed address of a server the list has, found listed by the app
    after the check: the sheet closes and the saved server is named."""
    home = server("s1", "Home", NODE2, remote=HOME_REMOTE, fp=FP2)
    page = open_new_server(new_context, guard, watch, servers=[home], answers={LINK_LAN: a_box(), HOME_REMOTE: {"node": NODE2}})
    open_add(page)
    add_typed(page, LINK_LAN)
    sign_new(page)
    wait_toast(page, page_text(page, "connect.knownNotChanged", name="Home", address=HOME_REMOTE), bad=True)
    page.locator("#signin-dialog").wait_for(state="hidden")
    assert page.evaluate("window.__fakeBridge.servers.length") == 1


def test_connect_password_stretching_of_another_form_is_not_run(new_context, case, watch, guard):
    """The page's own check of the stretching's form, past the app's."""
    page = open_new_server(new_context, guard, watch, signIn={"unfiltered": True, "ksf": "m=1,t=1,p=1,SERVERWORDS"})
    add_typed(page, LINK_LAN)
    page.locator("#signin-dialog").wait_for(state="visible")
    page.evaluate("() => { window.stretched = 0; const k = window.keyStretching; window.keyStretching = (x) => { window.stretched++; return k(x); }; }")
    sign_new(page, user=nobody())
    signin_says(page, page_text(page, "connect.signin.unreached", address="192.168.1.60:62910"))
    assert wait_until(page, "window.__fakeBridge.dropped === 1", 5)
    assert page.evaluate("window.stretched") == 0 and "SERVERWORDS" not in page.content()


def test_connect_redirect_is_named_by_its_addresses_alone(new_context, case, watch, guard):
    """A redirect's path is the server's words: the sign-in, the comparison,
    the trust sheet and the message of a plain redirect name the addresses
    without it."""
    words = "Call-0900-123456-to-finish"
    typed, target = "https://cabin.example.org/", f"https://box.example.org/{words}/"
    trusted, plain = "https://known.example.org/", "http://plain.example.org/"
    page = open_new_server(new_context, guard, watch, answers={typed: {**a_box(), "moved_to": target}, plain: {"node": NODE3, "moved_to": target},
                                                               trusted: {"node": NODE4, "fingerprint": FP2, "moved_to": target}})
    moved = page_text(page, "connect.fpMoved", **{"from": "https://cabin.example.org", "address": "https://box.example.org"})
    add_typed(page, typed)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-moved").inner_text() == moved
    page.locator("#signin-other").click()
    assert page.locator("#signin-moved").inner_text() == moved
    cancel_sheet(page)
    add_typed(page, "plain.example.org")
    wait_toast(page, page_text(page, "connect.fpMoved", **{"from": "http://plain.example.org", "address": "https://box.example.org"}), bad=True)
    add_typed(page, trusted)
    page.locator("#fp-dialog").wait_for(state="visible")
    assert words not in page.locator("#fp-dialog").inner_text()


def test_connect_link_whose_answer_cannot_be_read_offers_no_other_way(new_context, case, watch, guard):
    """An answer of the right form that the password's part cannot read is
    judged too: the same sheet offers no other way."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()}, signIn={"ke2": "A" * 427, "ksf": "m=0,t=0,p=0"})
    open_link(page)
    assert page.locator("#signin-other").count() == 1
    sign_new(page, user=nobody())
    signin_says(page, page_text(page, "connect.signin.unreached", address="192.168.1.60:62910"))
    assert wait_until(page, "window.__fakeBridge.dropped === 1", 5)
    assert page.locator("#signin-other").count() == 0


def test_connect_link_another_way_of_a_link_judged_meanwhile_saves_nothing(new_context, case, watch, guard):
    """A second link of the server whose answer was judged while the first's
    "Only the link says" waited: the first saves nothing either."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link(name="First")}, holdProbe=True)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 1", 5)
    page.evaluate("(l) => { window.__fakeBridge.link(l); }", a_link(name="Second"))
    page.locator("#link-dialog").wait_for(state="visible")
    page.locator("#link-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 2", 5)
    page.evaluate("() => { window.__fakeBridgeConfig.holdProbe = false; window.__fakeBridge.releaseProbes(); }")
    assert wait_until(page, "window.sheets.waiting.length === 1 && window.sheets.id === 'signin-dialog'", 5), "the second waits"
    page.locator("#signin-other").click()
    assert wait_until(page, "window.sheets.waiting.length === 1 && window.sheets.id === 'signin-dialog'", 5), "the second's sheet, the first's question behind it"
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    page.locator("#signin-cancel").click()
    page.locator("#move-dialog").wait_for(state="visible")
    page.locator("#move-yes").click()
    wait_toast(page, page_text(page, "connect.link.unshown"), bad=True)
    assert bridge_calls(page, "save") == []


def test_connect_password_of_a_sheet_closed_anyway_that_succeeds_leaves_the_next(new_context, case, watch, guard):
    """A held sheet the browser closed all the same, then another sheet: the
    check that succeeds adds its server and leaves the other sheet open."""
    other = "https://192.168.1.77:62910/"
    page = open_new_server(new_context, guard, watch, answers={LINK_LAN: a_box(), other: a_box(NODE3, CA2)}, signIn={"holdFinish": True})
    add_typed(page, LINK_LAN)
    sign_new(page)
    assert wait_until(page, "!!window.__fakeBridge.answerFinish", 20)
    page.evaluate("document.getElementById('signin-dialog').close()")  # what the second Escape does
    page.locator("#signin-dialog").wait_for(state="hidden")
    page.evaluate("(l) => { window.__fakeBridge.link(l); }", a_link(node=NODE3, ca=CA2, name="Second", addresses=(other,)))
    page.locator("#link-add").click()
    page.locator("#signin-dialog").wait_for(state="visible")
    page.evaluate("() => { window.__fakeBridge.answerFinish(); }")
    wait_toast(page, "192.168.1.60")
    assert page.locator("#signin-dialog").is_visible() and "192.168.1.77" in page.locator("#signin-text").inner_text()


def test_connect_redirect_of_the_path_alone_names_no_redirect(new_context, case, watch, guard):
    """A redirect to another path of the same address has no two addresses to
    name: the sign-in, the comparison and the trust sheet leave the line out."""
    typed, trusted = "https://cabin.example.org/", "https://known.example.org/"
    page = open_new_server(new_context, guard, watch, answers={typed: {**a_box(), "moved_to": typed + "start/"},
                                                               trusted: {"node": NODE4, "fingerprint": FP2, "moved_to": trusted + "start/"}})
    add_typed(page, typed)
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-moved").count() == 0
    page.locator("#signin-other").click()
    page.locator("#signin-compare").wait_for(state="visible")
    assert page.locator("#signin-moved").count() == 0
    cancel_sheet(page)
    add_typed(page, trusted)
    page.locator("#fp-dialog").wait_for(state="visible")
    assert page.locator("#fp-text").inner_text() == page_text(page, "connect.movedText", address="known.example.org")


def test_connect_link_another_way_pins_as_the_link_says(new_context, case, watch, guard):
    """"I sign in another way" on a link saves what the link says after its
    sentence; Cancel saves nothing. After a password that did not open, a link
    offers no other way, nor does the next link of that server."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()})
    add_typed(page, LINK)
    page.locator("#link-add").click()
    page.locator("#signin-other").click()
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.signin.linkOnly")
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "save") == []

    add_typed(page, LINK)
    page.locator("#link-add").click()
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    assert page.locator("#signin-other").count() == 0
    page.locator("#signin-cancel").click()
    add_typed(page, LINK)
    page.locator("#link-add").click()
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-other").count() == 0, "not offered again in this run"
    assert bridge_calls(page, "save") == []


SELFSIGNED = "https://192.168.1.14:8443/"
SELFSIGNED2 = "https://192.168.1.15:8443/"


def moved_elsewhere(node, fingerprint):
    """An answer that redirected, not for good, over a certificate the phone
    trusts: Add asks about the redirect on the trust sheet, with that
    certificate's fingerprint."""
    return {"node": node, "fingerprint": fingerprint, "moved_to": "https://moved.example.net/"}


def sheet_queue_config():
    """A page with a self-signed address (its trust sheet) and a link's box."""
    return {"servers": [], "answers": {LINK_LAN: a_box(), SELFSIGNED: moved_elsewhere(NODE3, FP2)},
            "links": {LINK: a_link(name="First")}}


def waiting_frames(page, dialog="fp"):
    """How many frames show behind the open sheet of that dialog."""
    return page.evaluate(f"document.querySelectorAll('#{dialog}-wait .toast-strip.on').length")


def pixel_at(page, x, y):
    """The colour (r, g, b) the page paints at the point (x, y) of the window: a screenshot of that pixel."""
    png = page.screenshot(clip={"x": round(x), "y": round(y), "width": 1, "height": 1})
    pos, idat, ctype = 8, b"", 2
    while pos < len(png):
        (n,) = struct.unpack(">I", png[pos:pos + 4])
        kind, data = png[pos + 4:pos + 8], png[pos + 8:pos + 8 + n]
        if kind == b"IHDR":
            ctype = data[9]
        elif kind == b"IDAT":
            idat += data
        pos += 12 + n
    assert ctype in (2, 6), f"an RGB or RGBA screenshot, not colour type {ctype}"
    raw = zlib.decompress(idat)
    return tuple(raw[1:4])  # the first pixel of a row is as it is whatever the row's filter


def assert_frames_peek_out(page, dialog="fp"):
    """The sheet's card, in the flow of the dialog, lies opaque over the
    frames, which show only above it and to its right, in the dialog's
    padding, and nothing of them is painted over the sheet's content: the
    pixel at each block's height, where the frames' left marks would run, is
    the card's colour."""
    geo = page.evaluate(f"""() => {{
        const r = (e) => {{ const b = e.getBoundingClientRect(); return {{l: b.left, t: b.top, r: b.right, b: b.bottom}}; }};
        const card = document.querySelector('#{dialog}-dialog .sheet-card');
        const dlg = document.getElementById('{dialog}-dialog');
        const shown = (e) => e.offsetParent && e.getBoundingClientRect().height > 0;
        return {{card: r(card), bg: getComputedStyle(card).backgroundColor, dlg: r(dlg), vh: innerHeight,
                 strips: [...document.querySelectorAll('#{dialog}-wait .toast-strip.on')].map(r),
                 blocks: [...card.querySelectorAll('h3, p, ul, .fp-row, .actions, .sheet-wait-line')].filter(shown).map(r)}};
    }}""")
    card = geo["card"]
    assert re.fullmatch(r"rgb\(\d+, \d+, \d+\)", geo["bg"]), f"the card is opaque: {geo['bg']}"
    colour = tuple(int(v) for v in re.findall(r"\d+", geo["bg"]))
    assert geo["strips"], "a frame shows"
    for st in geo["strips"]:
        assert st["t"] < card["t"] and st["r"] > card["r"], f"the frame peeks out above and to the right: {st} {card}"
        assert st["l"] >= card["l"] and st["b"] <= card["b"], f"nothing of it beside or under the card: {st} {card}"
        assert st["t"] >= card["t"] - 13 and st["r"] <= card["r"] + 13, "no further out than the dialog's 12 px of room, which clips what lies outside it"
    assert geo["blocks"], "the sheet has content"
    for blk in geo["blocks"]:
        assert blk["l"] >= card["l"] and blk["r"] <= card["r"] and blk["t"] >= card["t"] and blk["b"] <= card["b"], f"the content lies on the card: {blk} {card}"
        mid = (blk["t"] + blk["b"]) / 2
        if geo["dlg"]["t"] + 2 < mid < geo["dlg"]["b"] - 2 and 0 <= mid < geo["vh"]:  # what the dialog shows of a sheet that scrolls
            for dx in (9, 15):  # the near and the far frame's left mark, were they painted over the card
                assert pixel_at(page, card["l"] + dx, mid) == colour, f"the card's colour, no frame over the content, at {dx}, {mid}"


def sheet_extent(page):
    """The trust sheet's measures: the dialog's height, its content's (the card's blocks but the line's host), the line's block (margin and height) and a text line's height."""
    return page.evaluate("""() => {
        const card = document.querySelector('#fp-dialog .sheet-card');
        const host = document.getElementById('fp-wait');
        const line = host.querySelector('.sheet-wait-line');
        const blocks = [...card.children].filter((e) => e !== host);
        return {dialog: document.getElementById('fp-dialog').getBoundingClientRect().height,
                content: blocks.reduce((h, e) => h + e.getBoundingClientRect().height, 0),
                line: host.getBoundingClientRect().height + parseFloat(getComputedStyle(line).marginTop),
                lineHeight: parseFloat(getComputedStyle(document.getElementById('fp-text')).lineHeight) || 24};
    }""")


def test_connect_a_sheet_asked_while_one_is_open_waits(new_context, case, watch, guard):
    """One sheet is open at a time (AP AppPages v2.2, Block 33): a link that
    comes in while the trust sheet is open waits behind it, which shows a
    frame, its steps outside the sheet's face, and a line that says so, a
    polite status; the trust sheet's Cancel opens the link's sheet at once,
    the line gone, and both flows settle: the trust one with its refusal,
    the link's with Add."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    fp, link = page.locator("#fp-dialog"), page.locator("#link-dialog")
    open_add(page)
    add_typed(page, SELFSIGNED)
    fp.wait_for(state="visible")
    line = page.locator("#fp-wait .sheet-wait-line")
    assert waiting_frames(page) == 0 and line.inner_text() == "", "nothing waits yet"
    assert line.get_attribute("role") == "status", "the status is in the tree while it is empty"
    before = sheet_extent(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Second'))})")
    assert wait_until(page, "document.querySelectorAll('#fp-wait .toast-strip.on').length === 1", 5), "a frame behind the sheet"
    assert line.inner_text() == page_text(page, "connect.sheetWaits.one"), line.inner_text()
    assert page.locator("#fp-wait .toast-shadow").get_attribute("aria-hidden") == "true", "the frames are not read"
    assert not link.is_visible() and not page.evaluate("document.getElementById('link-dialog').open"), "one sheet at a time"
    assert page.evaluate("document.querySelectorAll('dialog[open]').length") == 1
    assert_frames_peek_out(page)
    after = sheet_extent(page)
    assert after["dialog"] - before["dialog"] == pytest.approx(12 + after["line"] + after["content"] - before["content"], abs=2), \
        f"the sheet grows by the frames' 12 px above, the line's block under the buttons and the change of its own text: {before} {after}"
    assert 0 <= after["content"] - before["content"] <= 2 * after["lineHeight"] + 1, \
        "the text takes at most two lines more: where the dialog cannot widen (a phone), its column is 12 px narrower"
    assert_axe(page, "the sheet with another waiting")
    page.locator("#fp-cancel").click()
    link.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "Second"
    assert not fp.is_visible()
    assert waiting_frames(page) == 0 and line.inner_text() == "", "the line goes with what waited"
    assert waiting_frames(page, "link") == 0, "nothing waits behind the link's sheet"
    wait_toast(page, page_text(page, "connect.movedNotAdded"), bad=True)  # the trust flow settled: refused
    page.locator("#link-add").click()  # the link's flow settles too
    other_way(page)
    wait_toast(page, "Second")
    assert bridge_calls(page, "save")[-1][1]["name"] == "Second"


def test_connect_two_links_in_a_row_wait_in_order(new_context, case, watch, guard):
    """A link typed and one an intent carries, the second coming while the
    first's sheet is open: the second waits and shows its own name once the
    first is answered, in the order asked; neither flow stays stuck, and the
    page is shown the first page only at the second's turn."""
    config = dict(sheet_queue_config(), servers=[server("s1", "Home", NODE1, lan=HOME_LAN)])
    config["answers"][HOME_LAN] = {"node": NODE1}
    page = open_connect(new_context, guard, watch, config)
    link = page.locator("#link-dialog")
    open_add(page)
    add_typed(page, LINK)
    link.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "First"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Second'))})")
    assert wait_until(page, "document.querySelectorAll('#link-wait .toast-strip.on').length === 1", 5), "a frame behind the first"
    assert page.locator("#link-name").inner_text() == "First", "the open sheet keeps its name while one waits"
    assert page.locator("#add").is_visible(), "the page stays as it is until the link's turn"
    page.locator("#link-cancel").click()
    assert wait_until(page, "document.getElementById('link-name').textContent === 'Second' && document.getElementById('link-dialog').open", 5), "the second opens"
    assert waiting_frames(page, "link") == 0
    assert page.locator("#add").is_hidden(), "the first page at the link's turn"
    assert not probed_address(page, LINK_LAN), "the first, cancelled, sent nothing"
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "Second")
    assert [c[1]["name"] for c in bridge_calls(page, "save")] == ["Second"]


def test_connect_a_link_of_the_box_just_added_asks_nothing_more(new_context, case, watch, guard):
    """A link of a box whose trust sheet was just answered waits behind it;
    that sheet's Trust adds the box, and the link's sheet, which opened as
    the trust sheet closed, answers Add with the message that the server is
    in the list already: no probe of its addresses, no second trust sheet."""
    config = sheet_queue_config()
    config["links"] = {}
    page = open_connect(new_context, guard, watch, config)
    open_add(page)
    add_typed(page, SELFSIGNED)
    page.locator("#fp-dialog").wait_for(state="visible")
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(node=NODE3, name='Same box'))})")
    assert wait_until(page, "document.querySelectorAll('#fp-wait .toast-strip.on').length === 1", 5)
    page.locator("#fp-trust").click()
    wait_toast(page, page_text(page, "connect.added", name="").strip())
    link = page.locator("#link-dialog")
    link.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "Same box"
    link.locator("#link-add").click()
    wait_toast(page, KNOWN_NOT_CHANGED[case.lang], bad=True)
    assert not probed_address(page, LINK_LAN) and not probed_address(page, LINK_REMOTE), "the link's addresses are not asked"
    assert not page.locator("#fp-dialog").is_visible(), "no second trust sheet"
    assert len(bridge_calls(page, "save")) == 1


def test_connect_a_sheet_that_fails_to_show_reaches_its_caller_and_the_queue_goes_on(new_context, case, watch, guard):
    """A link whose sheet cannot be drawn (here: no addresses) fails as it
    did before the queue, in the line the page says a failed save in; the
    sheets asked after it are not stuck behind it."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    page.evaluate(f"window.__fakeBridge.link({json.dumps({'node': NODE3, 'ca': CA1, 'name': 'Broken'})})")
    wait_toast(page, page_text(page, "connect.saveFailed", error="").strip(), bad=True)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='After'))})")
    page.locator("#link-dialog").wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "After"


# BREAK_SHEET makes the fingerprint sheet fail once, the next time it is drawn ("part": a text its part asks for throws)
# or opened ("showModal"); no input of today gets there (AP AppPages v2.2, Block 34).
BREAK_SHEET = """(what) => {
  if (what === 'part') {
    const real = window.t;
    window.t = (key, params) => {
      if (key !== 'connect.fpOld') return real(key, params);
      window.t = real;
      throw new Error('broken sheet');
    };
  } else {
    const real = HTMLDialogElement.prototype.showModal;
    HTMLDialogElement.prototype.showModal = function () {
      if (this.id !== 'fp-dialog') return real.call(this);
      HTMLDialogElement.prototype.showModal = real;
      throw new Error('broken sheet');
    };
  }
}"""


@pytest.mark.parametrize("what", ["part", "showModal"])
def test_connect_a_sheet_that_breaks_ends_its_ask_and_the_queue_goes_on(new_context, case, watch, guard, what):
    """A sheet whose part throws while it draws, or whose dialog does not
    open, rejects its ask as the plain page's did (AP AppPages v2.2, Block 34):
    nothing is trusted or saved, the sheet that waited behind it opens, Back
    closes that one, the Add button is free, and the sheet shows again."""
    second = {"name": "Shed", "host": "192.168.1.15", "port": 8443, "node": NODE4, "version": "v0.0.0-test", "tls": True, "fp": ""}
    config = dict(sheet_queue_config(), found=[second], holdProbe=True)
    config["answers"][SELFSIGNED2] = moved_elsewhere(NODE4, FP1)
    page = open_connect(new_context, guard, watch, config)
    open_add(page)
    page.locator(".found-server", has_text="Shed").wait_for()
    add_typed(page, SELFSIGNED)
    page.locator(".found-server", has_text="Shed").locator(".found-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 2", 5), "both probes are held"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Cabin'))})")
    link, fp = page.locator("#link-dialog"), page.locator("#fp-dialog")
    link.wait_for(state="visible")
    page.evaluate("window.__fakeBridge.releaseProbes()")
    assert wait_until(page, "document.querySelectorAll('#link-wait .toast-strip.on').length === 2", 10), "both trust sheets wait"
    page.evaluate(BREAK_SHEET, what)
    page.locator("#link-cancel").click()
    fp.wait_for(state="visible")
    assert page.locator("#fp-new").inner_text() == FP1, "the first sheet failed, the second is shown"
    assert page.evaluate("sheets.waiting.length") == 0 and page.evaluate("document.querySelectorAll('dialog[open]').length") == 1
    assert wait_until(page, "!document.querySelector('#add-form button[type=submit]').disabled", 3), "the failed ask ended"
    back_open(page)
    pressed_back(page)
    fp.wait_for(state="hidden")
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "a failed sheet is no yes"
    assert wait_until(page, "!sheets.active", 3)
    # the failed ask reaches the caller of inSheets, which catches none, as before the queue
    errors = [p for p in watch.problems if "broken sheet" in p]
    assert len(errors) == 1, f"the ask rejected once: {watch.problems}"
    watch.problems.remove(errors[0])
    page.evaluate("window.__fakeBridgeConfig.holdProbe = false")
    add_typed(page, SELFSIGNED)
    fp.wait_for(state="visible")
    assert page.locator("#fp-new").inner_text() == FP2, "the sheet shows again"


# HALF_BREAK makes the Cancel of a sheet's dialog refuse the focus once, after the dialog has opened; CHILD_BREAK makes a
# child of the fingerprint sheet, the fingerprint itself, throw once while it is drawn, and counts the dialog's openings
# from then on (AP AppPages v2.2, Block 34).
HALF_BREAK = """(id) => {
  const real = HTMLElement.prototype.focus;
  HTMLElement.prototype.focus = function (...args) {
    if (this.id !== id) return real.apply(this, args);
    HTMLElement.prototype.focus = real;
    throw new Error('broken sheet');
  };
}"""
CHILD_BREAK = """() => {
  window.__opened = 0;
  const show = HTMLDialogElement.prototype.showModal;
  HTMLDialogElement.prototype.showModal = function () {
    if (this.id === 'fp-dialog') window.__opened++;
    return show.call(this);
  };
  for (const make of ['createElement', 'createElementNS']) {
    const real = document[make];
    document[make] = function (...args) {
      if (!args.includes('wbr') || window.__broke) return real.apply(this, args);
      window.__broke = true;
      throw new Error('broken sheet');
    };
  }
}"""


def broken_once(watch):
    """Takes the one report of the broken sheet from the guard's problems."""
    errors = [p for p in watch.problems if "broken sheet" in p]
    assert len(errors) == 1, f"the ask rejected once: {watch.problems}"
    watch.problems.remove(errors[0])


def test_connect_a_sheet_that_breaks_half_open_answers_no_later_ask(new_context, case, watch, guard):
    """The fingerprint sheet fails once its dialog is open, a second ask of
    the same sheet waiting (AP AppPages v2.2, Block 34): the first ask ends,
    the second opens and the user answers it, not the close event of the
    failed dialog, which is still on its way."""
    second = {"name": "Shed", "host": "192.168.1.15", "port": 8443, "node": NODE4, "version": "v0.0.0-test", "tls": True, "fp": ""}
    config = dict(sheet_queue_config(), found=[second], holdProbe=True)
    config["answers"][SELFSIGNED2] = moved_elsewhere(NODE4, FP1)
    page = open_connect(new_context, guard, watch, config)
    open_add(page)
    page.locator(".found-server", has_text="Shed").wait_for()
    add_typed(page, SELFSIGNED)
    page.locator(".found-server", has_text="Shed").locator(".found-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 2", 5), "both probes are held"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Cabin'))})")
    link, fp = page.locator("#link-dialog"), page.locator("#fp-dialog")
    link.wait_for(state="visible")
    page.evaluate("window.__fakeBridge.releaseProbes()")
    assert wait_until(page, "document.querySelectorAll('#link-wait .toast-strip.on').length === 2", 10), "both trust sheets wait"
    page.evaluate(HALF_BREAK, "fp-cancel")
    page.locator("#link-cancel").click()
    fp.wait_for(state="visible")
    assert page.locator("#fp-new").inner_text() == FP1, "the first sheet failed, the second is shown"
    assert wait_until(page, "sheets.waiting.length === 0 && sheets.active !== null", 3)
    page.evaluate("new Promise((done) => setTimeout(done, 0))")  # the failed dialog's close event, a task of its own, is past
    assert page.evaluate("sheets.active !== null") and fp.is_visible(), "the late close event answered nothing"
    broken_once(watch)
    page.evaluate("window.__fakeBridgeConfig.holdProbe = false")
    page.locator("#fp-trust").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 3), "the user's answer counts"


def test_connect_a_sheet_that_breaks_half_open_gives_the_focus_back(new_context, case, watch, guard):
    """A dialog that fails once it is open is closed, not only taken off, so
    that the focus goes back to where it was (AP AppPages v2.2, Block 34)."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    open_add(page)
    page.locator("#add-address").focus()
    page.evaluate(HALF_BREAK, "link-cancel")
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Cabin'))})")
    assert wait_until(page, "!sheets.active && !document.querySelector('dialog[open]')", 5), "the ask ended, nothing shown"
    assert page.evaluate("document.activeElement.id") == "add-address", "the focus where it was"


def test_connect_a_sheet_whose_child_breaks_opens_nothing(new_context, case, watch, guard):
    """A child of a sheet that throws while it is drawn fails the sheet, and
    the drawing that goes on opens no dialog for the failed ask (AP AppPages
    v2.2, Block 34)."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    open_add(page)
    page.evaluate(CHILD_BREAK)
    add_typed(page, SELFSIGNED)
    assert wait_until(page, "window.__broke && !sheets.active", 5), "the ask ended"
    page.evaluate("new Promise((done) => setTimeout(done, 0))")
    assert page.evaluate("window.__opened") == 0 and page.locator("dialog[open]").count() == 0, "nothing opened"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "and no yes"
    broken_once(watch)


def test_connect_back_closes_the_open_sheet_and_opens_the_next(new_context, case, watch, guard):
    """Back closes the sheet that is open as its Cancel does, the next that
    waits opening, the app told that something is open until none is, and
    never that nothing is between the two."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    fp, link = page.locator("#fp-dialog"), page.locator("#link-dialog")
    open_add(page)
    add_typed(page, SELFSIGNED)
    fp.wait_for(state="visible")
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Second'))})")
    assert wait_until(page, "document.querySelectorAll('#fp-wait .toast-strip.on').length === 1", 5)
    assert page.evaluate("document.querySelectorAll('dialog[open]').length") == 1, "one sheet open"
    back_open(page)
    pressed_back(page)
    link.wait_for(state="visible")
    assert not fp.is_visible() and page.locator("#link-name").inner_text() == "Second"
    back_open(page)
    wait_toast(page, page_text(page, "connect.movedNotAdded"), bad=True)
    pressed_back(page)
    link.wait_for(state="hidden")
    back_open(page, False)
    told = [c[1] for c in bridge_calls(page, "backOpen")]
    assert told[told.index(True):] == [True, False], f"never nothing open between the two sheets: {told}"
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "both closed as Cancel, nothing added"


def test_connect_two_sheets_wait_behind_a_link(new_context, case, watch, guard):
    """Two trust sheets whose probes answer while a link's sheet is open wait
    behind it: two frames and the line with 2; one is left once the link's is
    closed and the first trust sheet opens, and no pulse then (nothing
    joined)."""
    second = {"name": "Shed", "host": "192.168.1.15", "port": 8443, "node": NODE4, "version": "v0.0.0-test", "tls": True, "fp": ""}
    config = dict(sheet_queue_config(), found=[second], holdProbe=True)
    config["answers"][SELFSIGNED2] = moved_elsewhere(NODE4, FP1)
    page = open_connect(new_context, guard, watch, config)
    open_add(page)
    page.locator(".found-server", has_text="Shed").wait_for()
    add_typed(page, SELFSIGNED)
    page.locator(".found-server", has_text="Shed").locator(".found-add").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'probe').length === 2", 5), "both probes are held"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Cabin'))})")
    link = page.locator("#link-dialog")
    link.wait_for(state="visible")
    page.evaluate("window.__fakeBridge.releaseProbes()")
    assert wait_until(page, "document.querySelectorAll('#link-wait .toast-strip.on').length === 2", 10), "both trust sheets wait: two frames"
    assert page.locator("#link-wait .sheet-wait-line").inner_text() == page.evaluate("tn('connect.sheetWaits', 2)"), "the line says two"
    assert_frames_peek_out(page, "link")
    page.evaluate("window.__starts = []; document.addEventListener('animationstart', (e) => window.__starts.push(e.animationName), true)")
    page.locator("#link-cancel").click()
    page.locator("#fp-dialog").wait_for(state="visible")
    assert waiting_frames(page) == 1, "one is left"
    assert page.locator("#fp-wait .sheet-wait-line").inner_text() == page_text(page, "connect.sheetWaits.one")
    assert "sheet-pulse" not in page.evaluate("window.__starts"), "no pulse as the next sheet opens: nothing joined"


def test_connect_a_waiting_sheet_in_a_short_window_scrolls_with_its_card(new_context, case, watch, guard):
    """In a short window (360 px high, a phone on its side) the open sheet scrolls, and its
    card, in the flow, holds all of it: scrolled to the bottom, the buttons and
    the line are on the card, not on the bare backdrop."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    page.set_viewport_size({"width": case.width, "height": 360})
    page.emulate_media(reduced_motion="reduce")
    open_add(page)
    add_typed(page, SELFSIGNED)
    page.locator("#fp-dialog").wait_for(state="visible")
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Second'))})")
    assert wait_until(page, "document.querySelectorAll('#fp-wait .toast-strip.on').length === 1", 5)
    assert page.evaluate("document.getElementById('fp-dialog').scrollHeight > document.getElementById('fp-dialog').clientHeight"), "the sheet scrolls in this window"
    page.evaluate("document.getElementById('fp-dialog').scrollTop = document.getElementById('fp-dialog').scrollHeight")
    assert_frames_peek_out(page)
    geo = page.evaluate("""() => { const r = (s) => document.querySelector(s).getBoundingClientRect();
        return {card: r('#fp-dialog .sheet-card'), actions: r('#fp-dialog .actions'), line: r('#fp-wait .sheet-wait-line')}; }""")
    assert geo["card"]["bottom"] >= geo["line"]["bottom"] >= geo["actions"]["bottom"] > 0 and geo["card"]["bottom"] <= 360, f"the card holds the buttons and the line: {geo}"


@pytest.mark.parametrize("motion", ["no-preference", "reduce"])
def test_connect_an_ask_that_joins_pulses_the_frames_once(new_context, case, watch, guard, motion):
    """The frames pulse once as an ask joins the queue, and not at all where
    less motion is asked for; no steady blink either way."""
    page = open_connect(new_context, guard, watch, sheet_queue_config())
    page.emulate_media(reduced_motion=motion)
    page.evaluate("window.__pulses = []; document.addEventListener('animationstart', (e) => window.__pulses.push(e.animationName), true);"
                  "document.addEventListener('animationiteration', (e) => window.__pulses.push('again ' + e.animationName), true)")
    open_add(page)
    add_typed(page, SELFSIGNED)
    page.locator("#fp-dialog").wait_for(state="visible")
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Second'))})")
    assert wait_until(page, "document.querySelectorAll('#fp-wait .toast-strip.on').length === 1", 5)
    strip = page.locator("#fp-wait .toast-strip.on")
    if motion == "reduce":
        assert wait_until(page, "!!document.querySelector('#fp-wait .sheet-wait.pulse')", 3), "the pulse is asked for"
        assert strip.evaluate("(e) => getComputedStyle(e).animationName") == "none", "no animation where less motion is asked for"
        assert "sheet-pulse" not in page.evaluate("window.__pulses")
    else:
        assert wait_until(page, "window.__pulses.includes('sheet-pulse')", 3), "the frame pulses as one joins"
        assert strip.evaluate("(e) => getComputedStyle(e).animationIterationCount") == "1", "once"
        assert wait_until(page, "!document.querySelector('#fp-wait .sheet-wait.pulse')", 3), "it ends: no steady blink"
        assert "again sheet-pulse" not in page.evaluate("window.__pulses"), "no second round"


def test_connect_link_changes_nothing_of_a_saved_server(new_context, case, watch, guard):
    """A link of a node the list has changes nothing of that server, not even
    an empty address of it, and says so, nothing asked; one whose address
    answers with a saved node other than the link's adds nothing. A link
    newer than the app, or without a server, says so."""
    cabin = server("s1", "Cabin", NODE3, remote=HOME_REMOTE)
    other = LINK + "&other"
    config = {"servers": [cabin], "answers": {HOME_REMOTE: {"node": NODE3}, LINK_LAN: {"node": NODE3, "fingerprint": FP1}},
              "links": {LINK: a_link(node=NODE3), other: a_link(), "massimo:add?v=2": {"error": "newer"}, "massimo:add": {"error": "bad"}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Cabin", STATE[case.lang]["remote"])
    open_add(page)
    add_typed(page, LINK)
    wait_toast(page, KNOWN_NOT_CHANGED[case.lang], bad=True)
    assert not page.locator("#link-dialog").is_visible()
    assert not probed_address(page, LINK_LAN) and bridge_calls(page, "save") == [], "nothing asked, nothing changed"
    close_toasts(page)

    add_typed(page, other)
    page.locator("#link-add").click()
    wait_toast(page, page_text(page, "connect.link.unshown"), bad=True)
    assert probed_address(page, LINK_LAN) and bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "the address answers with another node than the link's"
    close_toasts(page)

    for text, key in (("massimo:add?v=2", "connect.link.newer"), ("massimo:add", "connect.link.none")):
        add_typed(page, text)
        wait_toast(page, page_text(page, key), bad=True)
        assert not page.locator("#link-dialog").is_visible()
        close_toasts(page)


def test_connect_link_of_an_intent(new_context, case, watch, guard):
    """The link an intent carried is asked about as the page starts, and
    one that arrives later at its event; Back closes the question as Cancel
    does."""
    config = {"servers": [], "answers": {LINK_LAN: a_box()}, "pending": [a_link(name="First")]}
    page = open_connect(new_context, guard, watch, config)
    dlg = page.locator("#link-dialog")
    dlg.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "First"
    assert wait_until(page, "window.__fakeBridge.backOpen === true", 3), "Back has something to close"
    page.evaluate("window.__fakeBridge.back()")
    dlg.wait_for(state="hidden")
    assert bridge_calls(page, "probe") == [] and bridge_calls(page, "save") == []

    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name=''))})")
    dlg.wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "192.168.1.60:62910", "a link without a name: its address"
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "192.168.1.60")
    assert bridge_calls(page, "save")[-1][1]["node"] == NODE2


def test_connect_link_of_an_intent_before_the_last_answer(new_context, case, watch, guard):
    """A link that arrives while the app's answer that none waits is still on
    its way is asked about too: its event finds the asking under way."""
    config = {"servers": [], "answers": {LINK_LAN: a_box()}, "holdNoLink": True}
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "!!window.__fakeBridge.answerNoLink", 5), "the link of an intent asked for"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(name='Late'))})")
    page.evaluate("window.__fakeBridge.answerNoLink()")
    page.locator("#link-dialog").wait_for(state="visible")
    assert page.locator("#link-name").inner_text() == "Late"


def test_connect_link_of_an_intent_waits_for_the_list(new_context, case, watch, guard):
    """A link's event that arrives while the list of servers is still read is
    asked about once the list is there, so that a link of a saved node asks
    nothing and changes nothing."""
    cabin = server("s1", "Cabin", NODE3, remote=HOME_REMOTE)
    config = {"servers": [cabin], "answers": {HOME_REMOTE: {"node": NODE3}}, "serversMs": 1000}
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'servers')", 5), "the list asked for"
    assert page.locator(".server-row").count() == 0, "the list not read yet"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(a_link(node=NODE3))})")
    wait_toast(page, KNOWN_NOT_CHANGED[case.lang], bad=True)
    assert not page.locator("#link-dialog").is_visible(), "no question for a saved node"
    assert bridge_calls(page, "save") == []


def test_connect_add_by_a_link_that_redirects(new_context, case, watch, guard):
    """An https address typed that answers as no server is followed to a
    link, which asks as a link does; one that leads to none says so."""
    short, empty = "https://example.org/cabin", "https://example.org/none"
    config = {"servers": [], "answers": {LINK_LAN: a_box()}, "followed": {short: a_link(), empty: {"error": "empty"}}}
    page = open_connect(new_context, guard, watch, config)
    add_typed(page, short)
    page.locator("#link-dialog").wait_for(state="visible")
    assert not probed_address(page, LINK_LAN), "the link's addresses not before Add"
    page.locator("#link-add").click()
    other_way(page)
    wait_toast(page, "Cabin")
    close_toasts(page)

    open_add(page)
    add_typed(page, empty)
    wait_toast(page, page_text(page, "connect.link.none"), bad=True)
    assert len(bridge_calls(page, "save")) == 1


def test_connect_server_info_shows_the_link(new_context, case, watch, guard):
    """Server info shows the link that adds the server to another phone, with
    its code, in a fold asked for as it opens, where the app holds a session
    at a server that answers (AP ServerTrust, Block 10); without one there is
    no fold, and nothing is asked. A read that fails says why."""
    png = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
    home = server("s1", "Home", NODE1, lan=HOME_LAN, session="operator")
    shed = server("s2", "Shed", NODE2, lan=LINK_LAN, session="operator")
    cabin = server("s3", "Cabin", NODE3, remote=LINK_REMOTE)
    office = server("s4", "Office", NODE4, lan=CABIN_LAN, session="operator")
    config = {"servers": [home, shed, cabin, office],
              "answers": {HOME_LAN: {"node": NODE1}, LINK_LAN: {"node": NODE2}, LINK_REMOTE: {"node": NODE3}, CABIN_LAN: {"node": NODE4}},
              "appLinks": {"s1": {"link": LINK, "qr": png}, "s2": "error:status 403", "s4": {"unsupported": True}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "info")
    fold = panel.locator(".server-app-link-fold")
    fold.locator("summary").wait_for()
    assert bridge_calls(page, "appLink") == [], "not asked before the fold opens"
    fold.locator("summary").click()
    fold.locator(".app-link-qr").wait_for()
    assert bridge_calls(page, "appLink") == [["appLink", "s1", HOME_LAN]]
    assert fold.locator(".app-link-qr").get_attribute("src") == png
    assert fold.locator(".app-link-text").inner_text() == LINK
    assert fold.locator(".copy-icon").count() == 1, "the link copies"
    assert fold.locator("a").count() == 0, "the link is not followed from here"
    assert_axe(page, "the link in Server info")
    close_settings(row(page, "Home"))

    panel = settings_of(page, "Shed", "info")
    panel.locator(".server-app-link-fold summary").click()
    said = panel.locator(".server-app-link-body .warn-text")
    said.wait_for()
    assert said.inner_text() == page_text(page, "applink.failed", error="status 403")
    close_settings(row(page, "Shed"))

    panel = settings_of(page, "Office", "info")
    panel.locator(".server-app-link-fold summary").click()
    none = panel.locator(".server-app-link-body .muted", has_text=page_text(page, "applink.unsupported"))
    none.wait_for()
    assert panel.locator(".server-app-link-body .warn-text").count() == 0, "a server before the link is no failure"
    close_settings(row(page, "Office"))

    panel = settings_of(page, "Cabin", "info")
    panel.locator(".server-certificate").wait_for()
    assert panel.locator(".server-app-link-fold").count() == 0, "no session, no link"


PUBLIC_BOX = "https://box.example.invalid/"
PUBLIC_IDN = "https://xn--bcher-kva.example.invalid/"


def an_offer(address=PUBLIC_BOX, host="box.example.invalid", unicode=""):
    """What the app's remoteOffer answers (PublicOffer, AP ServerTrust v1.4, Block 13, D57-B)."""
    offer = {"address": address, "host": host}
    if unicode:
        offer["unicode"] = unicode
    return offer


def test_connect_offers_the_public_address_once_signed_in(new_context, case, watch, guard):
    """A server added from the LAN has no public address; once signed in, the
    app reads its link and the page asks, in the move sheet, whether to use
    the one public address it lists when away from home, naming the host as
    the app dials it (D57-B). Nothing is saved before Yes; Yes has the app
    save it as the server's remote address, and the sheet's buttons are the
    move sheet's again afterwards; the link is read once for the page load."""
    shed = server("s1", "Shed", NODE2, lan=LINK_LAN, session="operator")
    config = {"servers": [shed], "answers": {LINK_LAN: {"node": NODE2}}, "remoteOffers": {"s1": an_offer()}}
    page = open_connect(new_context, guard, watch, config)
    sheet = page.locator("#move-dialog")
    sheet.wait_for(state="visible")
    assert "Shed" in page.locator("#move-title").inner_text()
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.remoteText", host="box.example.invalid")
    assert page.locator("#move-yes").inner_text() == page_text(page, "connect.remoteYes")
    assert page.locator("#move-no").inner_text() == page_text(page, "connect.remoteNo")
    assert page.evaluate("document.activeElement.id") == "move-no", "No has the focus"
    assert bridge_calls(page, "remoteOffer") == [["remoteOffer", "s1", LINK_LAN]], "the link is read over the address found"
    assert bridge_calls(page, "remoteAnswer") == [] and bridge_calls(page, "save") == [], "nothing is used or saved before Yes"
    assert page.evaluate("window.__fakeBridge.servers[0].remote") == ""
    named_buttons(page, "the public address sheet")
    assert_axe(page, "the public address sheet")
    page.locator("#move-yes").click()
    sheet.wait_for(state="hidden")
    assert wait_until(page, f"window.__fakeBridge.servers[0].remote === {PUBLIC_BOX!r}", 5), "Yes saves the address as the remote one"
    assert bridge_calls(page, "remoteAnswer") == [["remoteAnswer", "s1", PUBLIC_BOX, True, LINK_LAN]]
    assert page.locator("#move-yes").inner_text() == page_text(page, "connect.moveYes"), "the move sheet's words again"
    assert page.locator("#move-no").inner_text() == page_text(page, "connect.moveNo")
    page.locator("#probe-btn").click()
    assert wait_until(page, ALL_PROBED, 5)
    assert len(bridge_calls(page, "remoteOffer")) == 1, "asked once for the page load, and not where the address is saved"
    assert sheet.is_hidden()


def test_connect_public_address_questions_come_one_at_a_time(new_context, case, watch, guard):
    """Two servers with a public address to offer: one question shows, and
    never a second over it or behind it (the move sheet's rule, AP AppPages
    v2.2, Block 33); the other server is asked at a later check, once the
    first is answered, and not again after its own answer."""
    barn_lan = "https://192.168.1.61:62910/"
    barn_box = "https://barn.example.invalid/"
    config = {"servers": [server("s1", "Shed", NODE2, lan=LINK_LAN, session="operator"),
                          server("s2", "Barn", NODE3, lan=barn_lan, session="operator")],
              "answers": {LINK_LAN: {"node": NODE2}, barn_lan: {"node": NODE3}},
              "remoteOffers": {"s1": an_offer(), "s2": an_offer(barn_box, "barn.example.invalid")}}
    page = open_connect(new_context, guard, watch, config)
    sheet = page.locator("#move-dialog")
    sheet.wait_for(state="visible")
    first = "Shed" if "Shed" in page.locator("#move-title").inner_text() else "Barn"
    other = "Barn" if first == "Shed" else "Shed"
    assert page.locator("dialog[open]").count() == 1, "one question shows"
    assert other not in page.locator("#move-title").inner_text()
    assert page.evaluate("sheets.waiting.length") == 0, "the second does not wait behind the first"
    page.locator("#move-yes").click()
    sheet.wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remoteAnswer').length === 1", 5), "the first is answered"
    page.locator("#probe-btn").click()  # the next check asks the other
    sheet.wait_for(state="visible")
    assert other in page.locator("#move-title").inner_text(), "the other server is asked once the first is answered"
    page.locator("#move-no").click()
    sheet.wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remoteAnswer').length === 2", 5), "the other is answered"
    answers = {c[1]: c[3] for c in bridge_calls(page, "remoteAnswer")}
    assert answers == {"s1" if first == "Shed" else "s2": True, "s2" if first == "Shed" else "s1": False}, f"each answered once: {answers}"
    page.locator("#probe-btn").click()
    assert wait_until(page, ALL_PROBED, 5)
    assert sheet.is_hidden() and len(bridge_calls(page, "remoteAnswer")) == 2, "nothing is asked again"


def test_connect_declined_public_address_is_not_asked_again(new_context, case, watch, guard):
    """No keeps the address declined: nothing saved, the sheet gone, and not
    asked at the next check nor, the app having noted it, after the page
    loads again. Escape and Back answer nothing: asked again when the page
    loads again."""
    shed = server("s1", "Shed", NODE2, lan=LINK_LAN, session="operator")
    config = {"servers": [shed], "answers": {LINK_LAN: {"node": NODE2}}, "remoteOffers": {"s1": an_offer()}}
    page = open_connect(new_context, guard, watch, config)
    sheet = page.locator("#move-dialog")
    sheet.wait_for(state="visible")
    page.keyboard.press("Escape")
    sheet.wait_for(state="hidden")
    assert bridge_calls(page, "remoteAnswer") == [], "Escape answers nothing"
    page.reload()
    sheet.wait_for(state="visible")
    page.locator("#move-no").click()
    sheet.wait_for(state="hidden")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remoteAnswer').length === 1", 5), "No is answered"
    assert bridge_calls(page, "remoteAnswer") == [["remoteAnswer", "s1", PUBLIC_BOX, False, LINK_LAN]]
    assert bridge_calls(page, "save") == [] and page.evaluate("window.__fakeBridge.servers[0].remote") == "", "No saves nothing"
    page.locator("#probe-btn").click()
    assert wait_until(page, ALL_PROBED, 5)
    assert len(bridge_calls(page, "remoteOffer")) == 1, "not read again in this page load"
    page.reload()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remoteOffer').length === 1", 5), "the link is read again"
    wait_state(page, "Shed", STATE[case.lang]["lan"])
    assert sheet.is_hidden(), "the address declined is not offered again"
    assert bridge_calls(page, "remoteAnswer") == []


def test_connect_no_question_without_a_public_candidate(new_context, case, watch, guard):
    """No question where the server has a public address already, where the
    app holds no session there, where the link has no address to offer (the
    app answers none) or where reading it fails; the first two are not read
    at all."""
    config = {"servers": [server("s1", "Has", NODE1, lan=LINK_LAN, remote=HOME_REMOTE, session="operator"),
                          server("s2", "Out", NODE2, lan="https://192.168.1.61:62910/", session=None),
                          server("s3", "None", NODE3, lan="https://192.168.1.62:62910/", session="operator"),
                          server("s4", "Fails", "44444444-4444-4444-8444-444444444444", lan="https://192.168.1.63:62910/", session="operator")],
              "answers": {LINK_LAN: {"node": NODE1}, HOME_REMOTE: {"node": NODE1}, "https://192.168.1.61:62910/": {"node": NODE2},
                          "https://192.168.1.62:62910/": {"node": NODE3}, "https://192.168.1.63:62910/": {"node": "44444444-4444-4444-8444-444444444444"}},
              "remoteOffers": {"s1": an_offer(), "s2": an_offer(), "s4": "error:status 403"}}
    page = open_connect(new_context, guard, watch, config)
    for name in ("Has", "Out", "None", "Fails"):
        wait_state(page, name, STATE[case.lang]["lan"])
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'remoteOffer').length === 2", 5)
    asked = sorted(c[1] for c in bridge_calls(page, "remoteOffer"))
    assert asked == ["s3", "s4"], f"the link of a server with a public address, or without a session, is not read: {asked}"
    assert page.locator("#move-dialog").is_hidden()
    assert bridge_calls(page, "remoteAnswer") == [] and bridge_calls(page, "save") == []


def test_connect_public_address_asked_by_its_ascii_name(new_context, case, watch, guard):
    """The question names the host as the app dials it, and where that is a
    name of other scripts in punycode, its own letters beside it."""
    shed = server("s1", "Shed", NODE2, lan=LINK_LAN, session="operator")
    offer = an_offer(PUBLIC_IDN, "xn--bcher-kva.example.invalid", "bücher.example.invalid")
    config = {"servers": [shed], "answers": {LINK_LAN: {"node": NODE2}}, "remoteOffers": {"s1": offer}}
    page = open_connect(new_context, guard, watch, config)
    page.locator("#move-dialog").wait_for(state="visible")
    text = page.locator("#move-text").inner_text()
    assert "xn--bcher-kva.example.invalid" in text and "bücher.example.invalid" in text, f"both forms: {text!r}"
    assert text.startswith(page_text(page, "connect.remoteText", host="xn--bcher-kva.example.invalid")), "the question names the ASCII form first"
    page.locator("#move-yes").click()
    assert wait_until(page, f"window.__fakeBridge.servers[0].remote === {PUBLIC_IDN!r}", 5), "the address saved is the ASCII one"


def test_connect_menu_and_add_card(new_context, case, watch, guard):
    """The Servers card's ☰ (AP MobileApp, F21, F22): Sign out of all,
    Forget all stored credentials only where a login is kept, and neither
    Add server nor App settings, which are page links (AP AppPages v1.1,
    Block 11); closed, it opens at ArrowDown and Alt+ArrowDown too, the
    focus on its first entry, the page not scrolling (AP ServerLimits,
    D16-A). The Add server link shows the Add card, in the place of the
    list, without a title or a ×, and the address field without the focus;
    it searches as it opens, and Servers shows the list again; the last
    server removed leaves the Add card shown."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert page.locator("#add").is_hidden()
    assert [b.get_attribute("data-view") for b in page.locator("#page-links .page-link").all()] == ["servers", "add", "app"], "the three page links"
    assert page_link(page, "servers").get_attribute("aria-current") == "page" and page.locator("#page-links [aria-current]").count() == 1, "Servers is the first page"
    assert page.locator("#probe-btn").is_visible(), "↻ with Servers"
    assert page.locator("#page-links nav").get_attribute("aria-label") == page_text(page, "connect.pages"), "the row is named by the list's pages, not the settings pages"
    menu_entry(page, "menu-sign-out-all")
    assert page.locator("#menu-sign-out-all").is_visible(), "Sign out of all in the ☰"
    assert page.locator("#menu-add, #menu-app, #menu-app-sep").count() == 0, "Add server and App settings are page links, not entries"
    assert page.locator("#menu-forget-all").is_hidden(), "no login kept, no Forget all"
    named_buttons(page, "the list's ☰")
    assert_axe(page, "the list's ☰")
    page.keyboard.press("Escape")
    assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "Escape closes the ☰"
    page.locator("#servers-menu > summary").click()
    page.locator("#menu-sign-out-all").wait_for(state="visible")
    page.mouse.click(3, page.viewport_size["height"] - 3)
    assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "a click outside closes the ☰"
    for key in ("ArrowDown", "Alt+ArrowDown"):
        open_by_key(page, "#servers-menu", key, "#menu-sign-out-all")
        page.keyboard.press("Escape")
        assert wait_until(page, "!document.getElementById('servers-menu').open", 3), f"{key}: Escape closes the ☰"
        assert page.evaluate("document.activeElement === document.querySelector('#servers-menu > summary')"), f"{key}: the focus back on the ☰"
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the start's search ends"
    before = discovers(page)
    open_add(page)
    assert page.evaluate("document.activeElement.id") != "add-address", "the address field takes no focus"
    assert page_link(page, "add").get_attribute("aria-current") == "page" and page_link(page, "servers").get_attribute("aria-current") is None, "the Add link is the page shown"
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'discover').length === {before + 1}", 3), "and searches"
    assert page.locator("#add > .tile-head, #add-close, #add-h").count() == 0, "the Add card has no title and no ×"
    assert page.locator("#servers-body").is_hidden() and page.locator("#probe-btn").is_hidden(), "the list and ↻ go with Servers"
    named_buttons(page, "the Add page")
    assert_axe(page, "the Add page")
    open_page(page, "servers")
    page.locator("#add").wait_for(state="hidden")
    assert page.locator("#probe-btn").is_visible(), "↻ is back with Servers"

    home = row(page, "Home")
    open_settings(home)
    remove_via_menu(home)
    page.locator(".confirm-box .confirm-yes").click()
    page.locator("#add").wait_for(state="visible")
    assert page_link(page, "add").get_attribute("aria-current") == "page", "an empty list opens at the Add page"
    page.locator("#servers-menu > summary").click()
    page.locator("#servers-menu[open]").wait_for()
    assert page.locator("#menu-sign-out-all").is_hidden(), "no server, no Sign out of all"
    page.keyboard.press("Escape")
    open_page(page, "servers")
    assert page.locator("#servers-empty").is_visible(), "the Servers page of an empty list says so"
    # with no server the first page is Add server, which Back shows, from Servers and from Settings
    pressed_back(page)
    page.locator("#add").wait_for(state="visible")
    open_page(page, "app")
    pressed_back(page)
    page.locator("#add").wait_for(state="visible")
    assert page_link(page, "add").get_attribute("aria-current") == "page" and page.locator("#app-card").is_hidden(), "Back from Settings shows Add server"
    assert wait_until(page, "document.activeElement === document.querySelector('#page-links .page-link[data-view=add]')", 3), "and the focus is on the Add link"


def test_connect_sessions(new_context, case, watch, guard):
    """The list marks a server where the app holds a session with its
    user, checked at each probe at the address found (session, AP
    MobileApp, D46-A); one the server refused loses its mark, one not
    checked keeps what the app said. Sign out in a server's settings ends
    it there and keeps what is typed; Sign out of all, in the ☰, ends
    every one."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob"),
                    server("s3", "Office", NODE3, remote=OFFICE_REMOTE, session="carla")],
        "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}},
        "sessions": {"s2": None},
    }
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Cabin", st["lan"])
    wait_state(page, "Office", st["offline"])
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'session').length === 2", 3), "both answering servers checked"
    assert sorted(bridge_calls(page, "session")) == [["session", "s1", HOME_LAN], ["session", "s2", CABIN_LAN]], "at the address the probe found"
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s2'] .session-badge\")", 3), "a session the server refused loses its mark"
    assert "anna" in row(page, "Home").locator(".session-badge").inner_text(), "the user is named"
    assert "carla" in row(page, "Office").locator(".session-badge").inner_text(), "one not checked keeps what the app said"
    named_buttons(page, "the sessions")
    assert_axe(page, "the sessions")

    home = row(page, "Home")
    open_settings(home)
    panel = home.locator(".server-panel")
    panel.wait_for(state="visible")
    panel.locator("input").first.fill("Home sweet")
    open_section(panel, "login")
    line = panel.locator(".server-session")
    line.wait_for()
    assert "anna" in line.inner_text()
    named_buttons(page, "a server's session")
    assert_axe(page, "a server's session")
    line.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    assert bridge_calls(page, "signOut") == [["signOut", "s1", HOME_LAN]], "signed out where the probe found it"
    line.wait_for(state="detached")
    assert home.locator(".session-badge").count() == 0, "and the mark is gone"
    assert panel.locator("input").first.input_value() == "Home sweet", "the settings keep what is typed"
    open_section(panel, "connection")
    assert panel.locator("input").first.input_value() == "Home sweet", "and show it again in Connection"
    panel.locator(".server-close").click()  # unsaved: asked, and Discard closes
    ask_yes(page)
    panel.wait_for(state="detached")

    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOutAll')", 3)
    wait_toast(page, SIGNED_OUT_ALL[case.lang], kind="success")
    assert wait_until(page, "!document.querySelector('.session-badge')", 3), "no mark left"


SIGN_OUT_LAN = "https://192.168.1.10:8443/"


def sign_out_page(new_context, guard, watch, case, **more):
    """The page with Home (a session, a certificate) and Cabin (a session)
    and Home's settings open, a sign-out held on its way, as the bridge
    holds it until answerSignOut() (AP AppPages v2.2, Block 32, D44-A)."""
    cert = {"node": NODE1, "fingerprint": FP1, "self_signed": True, "subject": "CN=massimo.local", "names": ["massimo.local"],
            "not_before": "2026-11-01T12:00:00Z", "not_after": "2027-11-01T12:00:00Z"}
    config = {"servers": [server("s1", "Home", NODE1, lan=SIGN_OUT_LAN, fp=FP1, session="anna", trusted_at="2026-11-20T08:30:00Z"),
                          server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob")],
              "answers": {SIGN_OUT_LAN: cert, CABIN_LAN: {"node": NODE2}}, "sessions": {"s1": "anna", "s2": "bob"}, "holdSignOut": True}
    config.update(more)
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    settings_of(page, "Home", "login")
    row(page, "Home").locator(".server-sign-out").wait_for()
    return page


def redraw_session(page, sid, user):
    """Has the session check of a server answer another user: a network
    event asks for the probes, whose session check the test then waits for,
    so that none is left to land later, and the open settings are drawn
    again, their elements patched in place."""
    page.evaluate(f"""() => {{ window.__fakeBridgeConfig.sessions[{sid!r}] = {user!r};
      window.dispatchEvent(new CustomEvent('massimo', {{ detail: {{ type: 'network' }} }})); }}""")
    page.locator(f".server-row[data-id='{sid}'] .server-session", has_text=user).wait_for()


def redraw_facts(page):
    """Has Home's open Login section drawn again: its session check answers
    another user (redraw_session)."""
    redraw_session(page, "s1", "anne")


def test_connect_sign_out_runs_once(new_context, case, watch, guard):
    """A server's sign-out runs once at a time: its Sign out stays busy
    through a redraw while it runs, a second tap and a second call do not reach the
    bridge, and when it ends the line goes (AP AppPages v2.2, Block 32,
    D44-A)."""
    page = sign_out_page(new_context, guard, watch, case)
    home = row(page, "Home")
    home.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3), "the sign-out is under way"
    redraw_facts(page)
    again = home.locator(".server-sign-out")
    assert again.get_attribute("aria-busy") == "true" and again.is_disabled(), "the Sign out stays busy through the redraw"
    page.evaluate("() => { signOut('s1', null, null); }")  # a tap on the disabled button sends nothing: the call proves the guard
    assert len(bridge_calls(page, "signOut")) == 1, f"one sign-out: {bridge_calls(page, 'signOut')}"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, "Home")
    home.locator(".server-sign-out").wait_for(state="detached")
    assert len(bridge_calls(page, "signOut")) == 1, "and still one"


def test_connect_sign_out_failed_frees_the_button(new_context, case, watch, guard):
    """A sign-out that fails says so, and the Sign out on the page is free
    again, though the section was drawn again while the sign-out ran; the next tap
    reaches the bridge (AP AppPages v2.2, Block 32, D44-A)."""
    page = sign_out_page(new_context, guard, watch, case, fails={"signOut": "no answer"})
    home = row(page, "Home")
    home.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOut').length === 1", 3)
    redraw_facts(page)
    assert home.locator(".server-sign-out").is_disabled(), "the Sign out stays busy through the redraw"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    line = home.locator(".server-login .server-msg")
    line.wait_for(state="visible")
    assert "no answer" in line.inner_text(), f"the failure is said: {line.inner_text()!r}"
    out = home.locator(".server-sign-out")
    assert not out.is_disabled() and out.get_attribute("aria-busy") is None, "free again"
    out.click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOut').length === 2", 3), "the next tap reaches the bridge"
    page.evaluate("window.__fakeBridge.answerSignOut()")


def test_connect_sign_out_busy_in_settings_opened_meanwhile(new_context, case, watch, guard):
    """Settings closed and opened again while a sign-out runs make their Sign
    out busy, and free it when the sign-out has failed (AP AppPages v2.2,
    Block 32, D44-A)."""
    page = sign_out_page(new_context, guard, watch, case, fails={"signOut": "no answer"})
    home = row(page, "Home")
    home.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3), "the sign-out is under way"
    close_settings(home)
    again = settings_of(page, "Home", "login").locator(".server-sign-out")
    assert again.get_attribute("aria-busy") == "true" and again.is_disabled(), "the Sign out made meanwhile is busy"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, "no answer", bad=True)
    assert wait_until(page, "!document.querySelector('.server-sign-out').disabled", 3), "free again"
    assert again.get_attribute("aria-busy") is None


@pytest.mark.parametrize("fails", [False, True], ids=["success", "failure"])
def test_connect_busy_forget_login_stays_busy_through_a_redraw(new_context, case, watch, guard, fails):
    """A Forget login that runs stays busy when a probe changes its server,
    and is freed at the end (AP AppPages v2.2, Block 35)."""
    more = {"fails": {"forget": "boom busy"}} if fails else {}
    page = failure_page(new_context, guard, watch, case, holdForget=True, **more)
    panel = settings_of(page, "Home", "login")
    start_forget(panel)
    button = panel.locator(".server-login-off")
    assert wait_until(page, "document.querySelector('.server-login-off').getAttribute('aria-busy') === 'true'", 3), "under way"
    lose(page, "Home", HOME_LAN, case.lang)
    assert button.get_attribute("aria-busy") == "true" and button.is_disabled(), "busy through the redraw"
    page.evaluate("window.__fakeBridge.answerForget()")
    if fails:
        assert wait_until(page, "!document.querySelector('.server-login-off').disabled", 3), "freed"
        assert button.get_attribute("aria-busy") is None
    else:
        button.wait_for(state="detached")


@pytest.mark.parametrize("fails", [False, True], ids=["success", "failure"])
def test_connect_busy_store_login_stays_busy_through_a_redraw(new_context, case, watch, guard, fails):
    """A Store login that runs stays busy when a probe changes its server;
    at the end it is no longer busy, off where the server does not answer,
    or gone with the login stored (AP AppPages v2.2, Block 35)."""
    more = {"storeLogin": ["error:boom busy"]} if fails else {}
    page = store_login_page(new_context, guard, watch, case, holdKeep=True, **more)
    panel = settings_of(page, "Home", "login")
    button = panel.locator(".server-store-login")
    button.click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 3), "under way"
    lose(page, "Home", HOME_TLS, case.lang)
    assert button.get_attribute("aria-busy") == "true" and button.is_disabled(), "busy through the redraw"
    page.evaluate("window.__fakeBridge.answerKeep()")
    if fails:
        assert wait_until(page, "!document.querySelector('.server-store-login').hasAttribute('aria-busy')", 3), "no longer busy"
        assert button.is_disabled(), "off, as the server does not answer"
    else:
        button.wait_for(state="detached")


@pytest.mark.parametrize("every", [False, True], ids=["sign_out", "sign_out_of_all"])
def test_connect_sign_out_draws_no_session_gone_before_the_list_is_read(new_context, case, watch, guard, every):
    """After a Sign out, and after Sign out of all, the open settings keep
    the session's line until the list is read again, and never say that the
    app holds no session and keeps no login meanwhile (AP AppPages v2.2,
    Block 35)."""
    page = sign_out_page(new_context, guard, watch, case)
    home = row(page, "Home")
    reads = len(bridge_calls(page, "servers"))
    if every:
        menu_entry(page, "menu-sign-out-all").click()
        ask_yes(page)
    else:
        home.locator(".server-sign-out").click()
    page.evaluate("() => { window.__fakeBridgeConfig.holdServers = true; }")
    answer = "answerSignOutAll" if every else "answerSignOut"
    assert wait_until(page, f"!!window.__fakeBridge.{answer}", 3), "the sign-out is under way"
    page.evaluate(f"window.__fakeBridge.{answer}()")
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'servers').length > {reads}", 3), "the list is being read"
    assert home.locator(".server-login-none").count() == 0, "not said to hold no session before the list says so"
    assert home.locator(".server-session").count() == 1, "the session's line stays"
    page.evaluate("() => { window.__fakeBridgeConfig.holdServers = false; window.__fakeBridge.answerServers(); }")
    home.locator(".server-session").wait_for(state="detached")


def test_connect_save_with_open_at_start_flashes_no_kept_value(new_context, case, watch, guard):
    """A Save that turns Open at start on reads the list again; its settings
    are not drawn with the saved values meanwhile, so that no field is said
    to have been changed by the app (AP AppPages v2.2, Block 35)."""
    page = failure_page(new_context, guard, watch, case)
    home = row(page, "Home")
    panel = settings_of(page, "Home", "connection")
    panel.locator(".server-connection input").first.fill("")  # the app names it by its address
    panel.locator(".server-connection input[name=start] + .slider").click()
    reads = len(bridge_calls(page, "servers"))
    page.evaluate("() => { window.__fakeBridgeConfig.holdServers = true; }")
    panel.locator(".server-connection > .actions button[type=submit]").click()
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'servers').length > {reads}", 3), "the list is being read"
    assert page.locator(".field-meanwhile:visible").count() == 0, "nothing said to have changed"
    page.evaluate("() => { window.__fakeBridgeConfig.holdServers = false; window.__fakeBridge.answerServers(); }")
    home.locator(".server-panel").wait_for(state="detached")


def test_connect_sign_out_of_all_draws_sign_out_busy(new_context, case, watch, guard):
    """While Sign out of all runs the open settings' Sign out is busy, also
    through a redraw, and free again when it has failed (AP
    AppPages v2.2, Block 32, D44-A)."""
    page = sign_out_page(new_context, guard, watch, case, fails={"signOutAll": "no answer"})
    cabin = row(page, "Cabin")
    settings_of(page, "Cabin", "login")
    cabin.locator(".server-sign-out").wait_for()
    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOutAll')", 3)
    assert cabin.locator(".server-sign-out").is_disabled(), "busy while Sign out of all runs"
    redraw_session(page, "s2", "bobby")
    again = cabin.locator(".server-sign-out")
    assert again.get_attribute("aria-busy") == "true" and again.is_disabled(), "and through the redraw"
    page.evaluate("window.__fakeBridge.answerSignOutAll()")
    wait_toast(page, "no answer", bad=True)
    assert wait_until(page, "!document.querySelector('.server-sign-out').disabled", 3), "free again"
    assert cabin.locator(".server-sign-out").get_attribute("aria-busy") is None


def arrow_items(page, rw):
    """Opens the row's ⋯ by the keyboard (ArrowDown on its button) and gives
    the classes of the items the arrow keys reach."""
    rw.locator(".server-menu-btn").focus()
    page.keyboard.press("ArrowDown")
    rw.locator("details.dots[open]").wait_for()
    reached = []
    for _ in range(12):
        reached.append(page.evaluate("document.activeElement.className"))
        page.keyboard.press("ArrowDown")
    return reached


# Home's ⋯ while it turns (D52-A, D54-A): each item it holds, with its text's key and whether it is off
TURNING_ITEMS = {
    "open": (None, True),  # Open as anna, a text with a name in it (OPEN_AS)
    "signin": ("connect.signInOther", True),
    "sign-out": ("connect.signOut", True),
    "forget": ("connect.loginOff", True),
    "logins": ("connect.rowLogins", False),
    "info": ("connect.rowInfo", False),
    "settings": ("connect.settings", False),
    "remove": ("connect.removeServerMenu", True),
    "page-log": ("nav.logTitle", True),
    "page-info": ("nav.infoTitle", True),
    "page-me": ("nav.userTitle", True),
}


def turning_page(new_context, guard, watch, case, **more):
    """failure_page with Home's session a viewer's, so that its ⋯ offers the server's pages too."""
    servers = [dict(server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", session="anna"), capabilities=["read"]),
               server("s2", "Cabin", NODE2, lan=CABIN_LAN)]
    return failure_page(new_context, guard, watch, case, servers=servers, **more)


def hold_open(page):
    """Holds every open from now on until the page's window.__openGo(error) is called, "" to let it through;
    window.__opens holds the arguments of each."""
    page.evaluate("""() => { const b = window.massimo; const open = b.open; window.__opens = [];
      b.open = (...a) => new Promise((resolve, reject) => { window.__opens.push(a);
        window.__openGo = (error) => error ? reject(new Error(error)) : resolve(open.apply(b, a)); }); }""")


def menu_items(rw):
    """The row's ⋯, opened: its items in order, {name: (text, off)}."""
    row_item(rw, "settings")
    got = rw.locator(".menu-items > button").evaluate_all("""(bs) => bs.map((b) => [b.className.split(' ').filter((c) => c.startsWith('server-menu-')).pop().slice(12),
      b.querySelector('.menu-item-label').textContent, b.disabled])""")
    return {name: (text, off) for name, text, off in got}


def assert_focus_on_menu(page, what):
    assert wait_until(page, "document.activeElement === document.querySelector(\".server-row[data-id='s1'] .server-menu-btn\")", 3), what


@pytest.mark.parametrize("fails", [False, True], ids=["success", "failure"])
@pytest.mark.parametrize("action", ["signOut", "forget", "open"], ids=["sign_out", "forget_login", "open_as"])
def test_connect_menu_asks_no_second_action_while_it_turns(new_context, case, watch, guard, action, fails):
    """While an action started from a row's ⋯ runs, every item that would
    start a second one is off, the arrow keys passing over them: Open as,
    Sign in, Sign out, Forget login…, Remove server… and the server's pages;
    Logins, Info and Settings stay on. They are on again when the action has
    ended, after a failure too (AP AppPages v2.2, D52-A, D54-A)."""
    more = {{"signOut": "holdSignOut", "forget": "holdForget"}[action]: True} if action != "open" else {}
    if fails and action != "open":
        more["fails"] = {action: "boom turning"}
    page = turning_page(new_context, guard, watch, case, **more)
    home = row(page, "Home")
    if action == "open":
        hold_open(page)
        row_item(home, "open").click()
        assert wait_until(page, "window.__opens.length === 1", 3), "the action is under way"
    else:
        row_item(home, {"signOut": "sign-out", "forget": "forget"}[action]).click()
    # the ⋯ has just closed on its choice: the focus is on its button, or in the question it asks
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] details.dots\").open", 3), "the ⋯ closed on its choice"
    if action == "forget":
        asked(page)
        focus_is(page, "confirm-yes", "the focus is on the question's Yes")
        ask_yes(page)
        assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forget')", 3), "the action is under way"
    else:
        assert_focus_on_menu(page, "the focus is on the ⋯'s button")
    if action == "signOut":
        assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3), "the action is under way"
    want = {name: (OPEN_AS[case.lang].format(user="anna") if key is None else page_text(page, key), off) for name, (key, off) in TURNING_ITEMS.items()}
    if action == "signOut":
        del want["sign-out"]  # not offered while it runs (D44-A)
    assert menu_items(home) == want
    page.keyboard.press("Escape")
    seen = arrow_items(page, home)
    reached = {name for name in TURNING_ITEMS for c in seen if f"server-menu-{name}" in c.split()}
    assert reached == {"logins", "info", "settings"}, f"the arrow keys reach the items that are on: {reached}"
    if action == "open":
        page.evaluate(f"window.__openGo({'boom turning' if fails else ''!r})")
    else:
        page.evaluate(f"window.__fakeBridge.answer{ANSWERS[action]}()")
    if fails:
        wait_toast(page, "boom turning", bad=True)
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-remove\").disabled", 3), "Remove is on again"
    after = menu_items(home)
    assert not [name for name, (_, off) in after.items() if off], f"all on again: {after}"
    if fails or action == "open":
        assert list(after) == list(TURNING_ITEMS), f"and all there: {list(after)}"


@pytest.mark.parametrize("key", ["click", "Enter"])
@pytest.mark.parametrize("item,sent", [("open", ["s1", HOME_LAN]), ("signin", ["s1", HOME_LAN, {"signIn": True}]), ("page-info", ["s1", HOME_LAN + "#info"])],
                         ids=["open_as", "sign_in", "page"])
def test_connect_menu_item_that_goes_off_by_its_own_choice(new_context, case, watch, guard, item, sent, key):
    """An item of a row's ⋯ that starts an action goes off by its own choice:
    the ⋯ closes all the same, the focus going to its button, and the call is
    made, once (AP AppPages v2.2, D54-A)."""
    page = turning_page(new_context, guard, watch, case)
    home = row(page, "Home")
    hold_open(page)
    entry = row_item(home, item)
    if key == "click":
        entry.click()
    else:
        entry.press("Enter")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] details.dots\").open", 3), "the ⋯ closed on its choice"
    assert_focus_on_menu(page, "the focus is on the ⋯'s button")
    assert menu_items(home)[item][1], "the item is off meanwhile"
    page.evaluate("window.__openGo('')")
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-remove\").disabled", 3), "on again"
    assert page.evaluate("window.__opens") == [sent], "called once"


# the ways a row's ⋯ opens: its button clicked, ArrowDown on it, a long press on the row
OPENINGS = {
    "click": lambda page, rw: rw.locator(".server-menu-btn").click(),
    "arrow_down": lambda page, rw: (rw.locator(".server-menu-btn").focus(), page.keyboard.press("ArrowDown")),
    "long_press": lambda page, rw: rw.locator(".server-open").dispatch_event("contextmenu"),
}


@pytest.mark.parametrize("opening", OPENINGS)
@pytest.mark.parametrize("item", ["remove", "forget"])
def test_connect_opening_a_menu_takes_its_question_back(new_context, case, watch, guard, item, opening):
    """A question asked from a row's ⋯ goes as the ⋯ is opened, so that no
    other action of the ⋯ starts while it waits for its answer (AP AppPages
    v2.2, D52-A)."""
    page = failure_page(new_context, guard, watch, case)
    home = row(page, "Home")
    row_item(home, item).click()
    asked(page)
    OPENINGS[opening](page, home)
    home.locator(".server-menu-settings").wait_for(state="visible")
    page.locator(".float.confirm-box").wait_for(state="detached")
    assert bridge_calls(page, item) == [], "answered by nothing"


def test_connect_sign_out_from_the_menu_busies_the_panel(new_context, case, watch, guard):
    """A sign-out started from the row's ⋯ draws the open settings' Sign out
    busy, and none starts while it runs; one started from the panel's Sign
    out draws the ⋯'s item off, which is back where it failed (AP AppPages
    v2.2, Block 32, D44-A)."""
    page = sign_out_page(new_context, guard, watch, case, fails={"signOut": "no answer"})
    home = row(page, "Home")
    row_item(home, "sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3), "the sign-out is under way"
    # the ⋯ closed on the choice, though its item is taken out of it: the redraw comes in a task after the click
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-sign-out\")", 3), "the ⋯'s Sign out is off"
    assert home.locator("details.dots[open]").count() == 0, "and the ⋯ is closed"
    out = home.locator(".server-sign-out")
    assert out.get_attribute("aria-busy") == "true" and out.is_disabled(), "the panel's Sign out is busy"
    page.evaluate("() => { signOut('s1', null, null); }")
    assert len(bridge_calls(page, "signOut")) == 1, "and none starts"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, "Home", bad=True)
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-sign-out\").disabled", 3), "the panel's Sign out is free again"
    close_toasts(page)
    # from the panel's button: the ⋯'s item is off while it runs, and back when it failed
    out.click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOut').length === 2", 3)
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-sign-out\")", 3), "the ⋯'s Sign out is off"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    assert wait_until(page, "document.querySelector('.server-login .server-msg').textContent.includes('no answer')", 3), "said on the panel's line"
    row_item(home, "sign-out")


def test_connect_sign_out_and_sign_out_of_all_exclude_each_other(new_context, case, watch, guard):
    """Sign out of all waits for the sign-outs that run, none starts while
    it runs, and the open settings' Sign out is busy till it ends (AP
    AppPages v2.2, Block 32, D44-A)."""
    page = sign_out_page(new_context, guard, watch, case)
    home = row(page, "Home")
    home.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3)
    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    page.evaluate("() => { signedOutAll(); }")  # a second confirmed one starts nothing
    assert home.locator(".server-sign-out").is_disabled()
    page.evaluate("() => { signOut('s2', null, null); }")
    assert len(bridge_calls(page, "signOut")) == 1 and len(bridge_calls(page, "signOutAll")) == 0, "it waits for the sign-out that runs, and none starts"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'signOutAll').length === 1", 5), "then it runs, once"
    page.evaluate("() => { signOut('s2', null, null); }")
    assert len(bridge_calls(page, "signOut")) == 1, "no sign-out starts while it runs"
    page.evaluate("window.__fakeBridge.answerSignOutAll()")
    wait_toast(page, SIGNED_OUT_ALL[case.lang])
    assert len(bridge_calls(page, "signOutAll")) == 1
    assert wait_until(page, "!document.querySelector('.session-badge')", 3), "no mark left"


SESSION_LEFT = {"en": "A session of this phone is still valid here: session {id} of {user}, ended at the next sign-in as that user.",
                "de": "Eine Sitzung dieses Telefons gilt hier noch: Sitzung {id} von {user}, beendet bei der nächsten Anmeldung als dieser Benutzer."}
REMOVE_SESSIONS_LEFT = {"en": "Session 11 of this phone stays valid there until it ends", "de": "Sitzung 11 dieses Telefons bleibt dort gültig"}
REMOVED_SESSIONS = {"en": "Session 11 of this phone is still valid there until it ends", "de": "Sitzung 11 dieses Telefons gilt dort noch"}
REMOVED = {"en": "Home removed.", "de": "Home entfernt."}
SIGNED_OUT_LOCAL = {"en": "the session is ended there at the next sign-in as that user",
                    "de": "die Sitzung wird dort bei der nächsten Anmeldung als dieser Benutzer beendet"}


def test_connect_sessions_left(new_context, case, watch, guard):
    """The sessions the app forgot without the server ending them (AP
    MobileApp, F39, D70-A; the bridge's version 5): a server's settings
    name each with its id and user; Sign out where the server does not
    answer leaves the session, its line there at once; Remove signs out
    first (F38, D69-A), where the server answers nothing is left, and
    where a session is left its question warns of it and its toast names
    it."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob"),
                    server("s3", "Office", NODE3, remote=OFFICE_REMOTE, unended=[{"user": "carl", "id": 11}])],
        "answers": {HOME_LAN: {"node": NODE1}},
        "sessionIds": {"s1": {"user": "anna", "id": 7}, "s2": {"user": "bob", "id": 9}},
    }
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Cabin", st["offline"])

    panel = settings_of(page, "Office", "login")
    line = panel.locator(".server-session-left")
    assert line.count() == 1 and SESSION_LEFT[case.lang].format(id=11, user="carl") in line.inner_text(), "the session left named"
    named_buttons(page, "a server's settings with a session left")
    assert_axe(page, "a server's settings with a session left")
    close_settings(row(page, "Office"))

    # Sign out with the server not answering: the session left, its line at once
    panel = settings_of(page, "Cabin", "login")
    panel.locator(".server-sign-out").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOut')", 3)
    assert bridge_calls(page, "signOut") == [["signOut", "s2", ""]], "no address that answers"
    wait_toast(page, SIGNED_OUT_LOCAL[case.lang], kind="info")
    panel.locator(".server-session-left").wait_for(state="visible")
    assert SESSION_LEFT[case.lang].format(id=9, user="bob") in panel.locator(".server-session-left").inner_text()
    close_settings(row(page, "Cabin"))
    close_toasts(page)

    # Remove of a server that answers: signed out there first, nothing left
    removed(page, "Home")
    assert bridge_calls(page, "remove") == [["remove", "s1", HOME_LAN]]
    text = wait_toast(page, REMOVED[case.lang], kind="success")
    assert "9" not in text and "7" not in text, f"no session named: {text!r}"
    close_toasts(page)

    # Remove of one with a session left: the question warns, the toast names it
    panel = settings_of(page, "Office")
    remove_via_menu(panel)
    box = page.locator(".confirm-box")
    box.wait_for(state="visible")
    assert REMOVE_SESSIONS_LEFT[case.lang] in box.inner_text(), f"Remove warns of the session: {box.inner_text()!r}"
    box.locator(".confirm-yes").click()
    row(page, "Office").wait_for(state="detached")
    wait_toast(page, REMOVED_SESSIONS[case.lang], kind="warning")


# FITS lists the elements of sel that leave the window or are cut on their line.
FITS = """(sel) => [...document.querySelectorAll(sel)].filter((el) => { const r = el.getBoundingClientRect();
  return r.right > innerWidth + 1 || r.left < -1 || el.scrollWidth > el.clientWidth + 1; }).map((el) => el.className)"""
LANGUAGES = ["en", "de", "fr", "it", "nl", "pl"]


@pytest.mark.parametrize("ca", [{"ca_fingerprint": CA1}, {"ca_learned": True}], ids=["pinned", "learned"])
def test_connect_ca_server_sends_what_it_holds_over_https(new_context, case, watch, guard, ca):
    """A server with a CA, pinned or learned (D37-A), gets nothing the app holds over http://
    (AP ServerTrust, "The app pins the CA"): where its plain LAN address
    answers first, the session's check, Store login, Sign out, Forget login
    and Remove, and the tap that opens it, go to its https:// address. A
    server without a CA keeps the address found for them all."""
    home = server("s1", "Home", NODE1, lan=HOME_LAN, remote=HOME_REMOTE, session="anna")
    home.update(ca)
    config = {"servers": [home, server("s2", "Cabin", NODE2, lan=CABIN_LAN, remote=OFFICE_REMOTE, session="bob")],
              "answers": {HOME_LAN: {"node": NODE1}, HOME_REMOTE: {"node": NODE1, "ca": CA1},
                          CABIN_LAN: {"node": NODE2}, OFFICE_REMOTE: {"node": NODE2}},
              "keys": {"s1": {"user": "anna", "id": 61}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["remote"])
    wait_state(page, "Cabin", st["lan"])
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'session').length === 2", 3), "both checked"
    assert sorted(bridge_calls(page, "session")) == [["session", "s1", HOME_REMOTE], ["session", "s2", CABIN_LAN]]

    panel = settings_of(page, "Home", "login")
    panel.locator(".server-store-login").click()
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    assert bridge_calls(page, "keep") == [["keep", "s1", HOME_REMOTE]]
    close_toasts(page)
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    assert bridge_calls(page, "signOut") == [["signOut", "s1", HOME_REMOTE]]
    close_toasts(page)
    panel.locator(".server-login-off").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forget')", 3)
    assert bridge_calls(page, "forget") == [["forget", "s1", HOME_REMOTE]]
    panel.locator(".server-login-off").wait_for(state="detached")
    close_settings(row(page, "Home"))

    row(page, "Home").locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3)
    assert bridge_calls(page, "open") == [["open", "s1", HOME_REMOTE]], "a tap opens its https:// address"
    removed(page, "Home")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'remove')", 3)
    assert bridge_calls(page, "remove") == [["remove", "s1", HOME_REMOTE]]


def assert_plain_badge(page, name, marked, what=""):
    """The row of the server name has the badge "http", or has none: its
    tooltip, and its name for a screen reader, say that the connection is
    not private (AP AppPages v2.2, Block 31, D57-A)."""
    badge = row(page, name).locator(".server-open .flag", has_text=re.compile(r"^http\b"))
    if not marked:
        assert badge.count() == 0, f"{name}: no badge http {what}"
        return
    badge.wait_for()
    said = page_text(page, "connect.info.notPrivate")
    assert [badge.get_attribute("title"), badge.locator(".visually-hidden").inner_text().strip()] == [said, said], f"{name}: {what}"
    assert "warn" in badge.get_attribute("class").split(), f"{name}: amber {what}"
    button = row(page, name).locator("button.server-open")
    assert button.and_(row(page, name).get_by_role("button", name=re.compile(re.escape(said)))).count() == 1, f"{name}: read out {what}"


@pytest.mark.parametrize("ca", [{"ca_fingerprint": CA1}, {"ca_learned": True}], ids=["pinned", "learned"])
def test_connect_ca_server_is_never_reached_over_plain_http(new_context, case, watch, guard, ca):
    """A server with a CA that answers only over http:// is not reachable,
    and a tap opens nothing (AP ServerTrust, D3-A); a certificate of
    another CA at its https:// address is no question (D39-D), the plain
    answer beside it no matter; no plain announcement moves its LAN address,
    which is not even probed; and Add refuses the step down to http://
    for its node, typed or found. A server without a CA works over plain
    HTTP as before, marked with the badge "http" on its row and not private
    on Server info, in the home network too."""
    found_at = "http://192.168.1.11:8099/"
    home = server("s1", "Home", NODE1, lan=HOME_LAN, remote=HOME_REMOTE)
    office = server("s3", "Office", NODE3, lan="http://192.168.5.2:8099/", remote=OFFICE_REMOTE)
    shed = server("s4", "Shed", NODE4, lan="http://192.168.1.90:8099/")
    for s in (home, office, shed):
        s.update(ca)
    typed = "192.168.1.77"
    config = {"servers": [home, server("s2", "Cabin", NODE2, lan=CABIN_LAN), office, shed],
              "answers": {HOME_LAN: {"node": NODE1}, found_at: {"node": NODE1}, CABIN_LAN: {"node": NODE2}, shed["lan"]: {"node": NODE4},
                          "http://192.168.5.2:8099/": {"node": NODE3}, OFFICE_REMOTE: {"node": NODE3, "fingerprint": FP2, "self_signed": True},
                          f"http://{typed}/": {"node": NODE1}},
              "found": [advert("Home", "192.168.1.11", 8099, NODE1, False)]}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["offline"])
    wait_state(page, "Cabin", st["lan"])
    wait_state(page, "Office", st["cert"])
    assert_plain_badge(page, "Cabin", True, "no CA and plain: marked, at home too")
    for name in ("Home", "Office", "Shed"):
        assert_plain_badge(page, name, False, "a server with a CA")

    row(page, "Home").locator(".server-open").click()
    wait_toast(page, "Home", bad=True)
    assert bridge_calls(page, "open") == [], "not opened over plain HTTP"
    close_toasts(page)

    assert probes_started(page, found_at) == 0, "the address announced is not even probed"
    assert page.evaluate("window.__fakeBridge.servers[0].lan") == HOME_LAN and page.locator("#move-dialog").is_hidden()

    open_add(page)
    add_typed(page, typed)
    wait_toast(page, page_text(page, "connect.knownPlain", name="Home"), bad=True)
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "nothing added"
    close_toasts(page)
    add_typed(page, HOME_LAN)
    wait_toast(page, page_text(page, "connect.knownPlain", name="Home"), bad=True)
    assert bridge_calls(page, "save") == []
    close_toasts(page)

    page_link(page, "servers").click()
    settings_of(page, "Cabin", "info")
    line = row(page, "Cabin").locator(".server-not-private")
    assert line.inner_text() == page_text(page, "connect.info.notPrivate")
    assert_axe(page, "Server info of a server over plain HTTP")
    close_settings(row(page, "Cabin"))
    panel = settings_of(page, "Shed", "info")
    assert panel.locator(".server-cert-none").inner_text() == page_text(page, "connect.certWaiting"), "not said to be reached over plain HTTP"


def test_connect_row_says_what_cannot_work_together(new_context, case, watch, guard):
    """A server whose /healthz names an app_contract.min above the app's
    contract number (massimo.version, 12 here) shows "Update the app" on its
    row, before it is opened, and the same in Server info; one that lacks
    a feature the app needs (a need the test adds: the list begins empty)
    shows "This server is too old for this app" with the feature named;
    one at the number, or with no field, or whose probe fails, shows
    neither; and a tap still opens it (AP AppPages v1.4, Block 22,
    D30-A)."""
    old = {"node": NODE1, "app_min": 13, "features": {"vwt": "1.0"}}
    config = {"contract": 12, "servers": [server("s1", "Newer", NODE1, lan=HOME_LAN), server("s2", "Bare", NODE2, lan=CABIN_LAN),
                          server("s3", "Level", NODE3, lan="http://192.168.5.2:8099/"), server("s4", "Silent", NODE4, lan="http://192.168.6.2:8099/")],
              "answers": {HOME_LAN: old, CABIN_LAN: {"node": NODE2}, "http://192.168.5.2:8099/": {"node": NODE3, "app_min": 12, "features": {"vwt": "1.0"}}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    update, too_old = page_text(page, "connect.state.updateApp"), page_text(page, "connect.state.serverTooOld")
    for name in ("Newer", "Bare", "Level"):
        wait_state(page, name, st["lan"])
    wait_state(page, "Silent", st["offline"])

    def flags(name):
        return row(page, name).locator(".flag").all_inner_texts()

    assert update in flags("Newer") and too_old not in flags("Newer"), f"min above the app's number: {flags('Newer')}"
    for name in ("Bare", "Level", "Silent"):
        assert update not in flags(name) and too_old not in flags(name), f"{name} says neither: {flags(name)}"

    # a feature the app needs, which the list lacks: the app's list of needs begins empty, the test adds one
    page.evaluate("() => { APP_NEEDS.push('vwt'); renderServers(); }")
    assert too_old in flags("Bare") and update not in flags("Bare"), f"a missing feature: {flags('Bare')}"
    for name in ("Newer", "Level", "Silent"):
        assert too_old not in flags(name), f"{name} holds the feature, or none was probed: {flags(name)}"

    # Server info says the same, in words, and the page keeps its axe
    panel = settings_of(page, "Newer", "info")
    assert panel.locator(".server-app-old").inner_text() == page_text(page, "connect.info.updateApp")
    assert panel.locator(".server-too-old").count() == 0
    assert_axe(page, "Server info of a server that needs a newer app")
    close_settings(row(page, "Newer"))
    panel = settings_of(page, "Bare", "info")
    assert panel.locator(".server-too-old").inner_text() == page_text(page, "connect.info.serverTooOld", features="vwt")
    assert panel.locator(".server-app-old").count() == 0
    close_settings(row(page, "Bare"))
    panel = settings_of(page, "Level", "info")
    assert panel.locator(".server-app-old, .server-too-old").count() == 0, "neither at the number"
    close_settings(row(page, "Level"))

    # the message never blocks: a tap opens the server
    row(page, "Newer").locator(".server-open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "the tap opens it"
    assert [c[1] for c in bridge_calls(page, "open")] == ["s1"]


def test_connect_server_down_and_revoke_codes(new_context, case, watch, guard):
    """While a server does not answer (AP MobileApp, F42, D105-A; the
    bridge's version 6, D112-A): the row's "signed in as …" turns grey, and
    the settings' session line says that Sign out ends the session there
    the next time the app reaches the server, over HTTPS and over plain
    HTTP, where the line changes as the server goes down; a probe still
    running keeps what the last one found, the badge as it was and the
    line not drawn again, and the first shows no server down; a key or a session
    left whose revoke code waits says it ends then; the toasts of Sign out,
    Turn off and Remove that left a code say so; a probe that finds the
    server again takes its codes, and their lines go. At 390 px the lines
    fit in the six languages."""
    config = {
        "servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna"),
                    server("s2", "Office", NODE3, remote=OFFICE_REMOTE, session="bob", unrevoked=[{"user": "bob", "id": 12, "pending": True}]),
                    server("s3", "Cabin", NODE2, lan=CABIN_LAN, login="carl", login_key=21)],
        "answers": {HOME_LAN: {"node": NODE1}},
        "sessionIds": {"s1": {"user": "anna", "id": 7}, "s2": {"user": "bob", "id": 9}},
        "keys": {"s3": {"user": "carl", "id": 21}},
        "codes": True,
        "probeMs": 1500,
    }
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    # the first probe, still running, has found nothing yet: no server shown down
    assert wait_until(page, "!!conn.probes.s2 && conn.probes.s2.state === 'probing' && conn.probes.s2.was === undefined", 3), "the first probe running"
    first = row(page, "Office").locator(".session-badge").get_attribute("class")
    assert "fill-ok" in first and "mode" not in first, f"not grey before any probe found the server down: {first}"
    page.evaluate("window.__fakeBridgeConfig.probeMs = 0")
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Office", st["offline"])
    wait_state(page, "Cabin", st["offline"])
    home_badge = row(page, "Home").locator(".session-badge").get_attribute("class")
    office_badge = row(page, "Office").locator(".session-badge").get_attribute("class")
    assert "fill-ok" in home_badge, f"green where the server answers: {home_badge}"
    assert "fill-ok" not in office_badge and "mode" in office_badge, f"grey where it does not: {office_badge}"

    # Office, over HTTPS, down: the session's line and the key pending
    panel = settings_of(page, "Office", "login")
    assert panel.locator(".server-session").inner_text().startswith(page_text(page, "connect.sessionDown", name="bob")), panel.locator(".server-session").inner_text()
    assert page_text(page, "connect.keyPending", id=12, name="bob") in panel.locator(".server-key-left").inner_text()
    named_buttons(page, "a server's settings while it does not answer")
    assert_axe(page, "a server's settings while it does not answer")
    if case.width == 390:
        for lang in LANGUAGES:
            page.evaluate("async (l) => { await setLanguage(l); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); "
                          "showSection(conn.panel, 'login'); }", lang)
            section_shown(page, "login")
            panel = row(page, "Office").locator(".server-panel")
            panel.wait_for(state="visible")
            assert panel.locator(".server-session").inner_text().startswith(page_text(page, "connect.sessionDown", name="bob")), f"in {lang}"
            assert page_text(page, "connect.keyPending", id=12, name="bob") in panel.locator(".server-key-left").inner_text(), f"in {lang}"
            cut = page.evaluate(FITS, ".server-panel .server-fact, .server-row .session-badge")
            assert not cut, f"cut or out of the window in {lang}: {cut}"
        page.evaluate("async () => { await setLanguage('auto'); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); "
                      "showSection(conn.panel, 'login'); }")
        section_shown(page, "login")
        panel = row(page, "Office").locator(".server-panel")
        panel.wait_for(state="visible")

    # Sign out while it does not answer: left with its code, the toast says when it ends
    panel.locator(".server-sign-out").click()
    wait_toast(page, page_text(page, "connect.signedOutPending", name="Office"), kind="info")
    panel.locator(".server-session-left").wait_for(state="visible")
    assert page_text(page, "connect.sessionPending", id=9, name="bob") in panel.locator(".server-session-left").inner_text()
    close_settings(row(page, "Office"))
    close_toasts(page)

    # Home, over plain HTTP, its settings open: a probe still running keeps what the last one found
    panel = settings_of(page, "Home", "login")
    assert panel.locator(".server-session").inner_text().startswith(page_text(page, "connect.sessionLine", name="anna"))
    page.evaluate("document.querySelector('.server-panel .server-session').__kept = true")
    page.evaluate("window.__fakeBridgeConfig.probeMs = 1500")
    page.locator("#probe-btn").click()
    assert wait_until(page, "conn.probes.s1.state === 'probing'", 3), "the probe running"
    assert "fill-ok" in row(page, "Home").locator(".session-badge").get_attribute("class"), "the badge as the last probe found it"
    assert page.evaluate("document.querySelector('.server-panel .server-session').__kept === true"), "the line not drawn again while the probe runs"
    assert panel.locator(".server-session").inner_text().startswith(page_text(page, "connect.sessionLine", name="anna"))
    wait_state(page, "Home", st["lan"])
    assert page.evaluate("document.querySelector('.server-panel .server-session').__kept === true"), "nor once it found the same"
    page.evaluate("window.__fakeBridgeConfig.probeMs = 0")
    # Home goes down: its line says so at the next probe
    page.evaluate(f"delete window.__fakeBridgeConfig.answers[{HOME_LAN!r}]")
    page.locator("#probe-btn").click()
    wait_state(page, "Home", st["offline"])
    assert wait_until(page, f"document.querySelector('.server-panel .server-session').textContent.startsWith({json.dumps(page_text(page, 'connect.sessionDown', name='anna'))})", 5), \
        f"the line of a server down over plain HTTP: {panel.locator('.server-session').inner_text()!r}"
    assert "mode" in row(page, "Home").locator(".session-badge").get_attribute("class")
    close_settings(row(page, "Home"))

    # Turn off while it does not answer: its key left with its code
    panel = settings_of(page, "Cabin", "login")
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, page_text(page, "connect.loginOffPending", name="Cabin"), kind="info")
    close_toasts(page)

    # Office found again: the probe takes its codes, and their lines go
    page.evaluate(f"window.__fakeBridgeConfig.answers[{OFFICE_REMOTE!r}] = {{ node: {NODE3!r} }}")
    page.locator("#probe-btn").click()
    wait_state(page, "Office", st["remote"])
    assert wait_until(page, "conn.servers.find((s) => s.id === 's2').unrevoked.length === 0 && conn.servers.find((s) => s.id === 's2').unended.length === 0", 5), \
        "the entries taken at the probe gone from the list"
    panel = settings_of(page, "Office")
    assert panel.locator(".server-key-left").count() == 0 and panel.locator(".server-session-left").count() == 0, "their lines gone"
    close_settings(row(page, "Office"))

    # Remove of a server whose codes wait: the toast says the app ends them
    removed(page, "Cabin")
    wait_toast(page, page_text(page, "connect.removedPending"), kind="info")


def test_connect_certificate(new_context, case, watch, guard):
    """A server's Certificate, in its Info section (AP MobileApp, D111-A;
    D51-B; D163-A, which keeps what the Certificate section showed), shows in
    place what the certificate's dialog showed: over HTTPS the address in
    use, the subject, the issuer or "self-signed", the names, the validity,
    the fingerprint and since when it is trusted; while the server does not
    answer, the fingerprint pinned and since when, or, where none is pinned,
    that it shows once the server answers; where the certificate changed,
    the one trusted and the new one, said so; while the first probe runs,
    that it shows once the server answers; over plain HTTP, that there is
    none; the dialog and Certificate… are gone. At 390 px nothing of it is
    cut or out of the window in the six languages."""
    lan = "https://192.168.1.10:8443/"
    shed = "https://shed.example.org/"
    barn = "https://192.168.1.50:8443/"
    config = {
        "servers": [server("s1", "Home", NODE1, lan=lan, fp=FP1, trusted_at="2026-11-20T08:30:00Z"), server("s2", "Cabin", NODE2, lan=CABIN_LAN),
                    server("s3", "Office", NODE3, remote=OFFICE_REMOTE, fp=FP2, trusted_at="2026-11-21T09:00:00Z"), server("s4", "Shed", NODE4, remote=shed),
                    server("s5", "Barn", NODE5, lan=barn, fp=FP1, trusted_at="2026-11-20T08:30:00Z")],
        "answers": {lan: {"node": NODE1, "fingerprint": FP1, "self_signed": True, "subject": "CN=massimo.local", "names": ["massimo.local", "192.168.1.10"],
                          "not_before": "2026-11-01T12:00:00Z", "not_after": "2027-11-01T12:00:00Z"},
                    CABIN_LAN: {"node": NODE2}, barn: {"node": NODE5, "fingerprint": FP2, "self_signed": True}},
    }
    page = open_connect(new_context, guard, watch, config)
    grant_clipboard(page)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Cabin", st["lan"])
    wait_state(page, "Office", st["offline"])
    wait_state(page, "Shed", st["offline"])
    wait_state(page, "Barn", st["cert"])
    # the page's dialogs: the fingerprint sheet, the move sheet (H7-move: A), the link's question and the sign-in; the password Store login may ask for is the shared parts', drawn at its first ask
    dialogs = page.locator("dialog").evaluate_all("(ds) => ds.map((d) => d.id)")
    assert page.locator("#cert-dialog").count() == 0 and dialogs == ["fp-dialog", "move-dialog", "link-dialog", "signin-dialog"], f"no certificate's dialog: {dialogs!r}"
    panel = settings_of(page, "Cabin", "info")
    sec = panel.locator(".server-certificate")
    assert sec.inner_text() == page_text(page, "connect.certPlain") and sec.locator(".server-cert").count() == 0, f"plain HTTP: none: {sec.inner_text()!r}"
    close_settings(row(page, "Cabin"))

    panel = settings_of(page, "Home", "info")
    sec = panel.locator(".server-certificate")
    assert panel.locator(".server-cert-open").count() == 0, "no Certificate… any more"
    assert sec.locator(".cert-address").inner_text() == "192.168.1.10:8443", "the address in use"
    assert sec.locator(".cert-subject").inner_text() == "CN=massimo.local"
    assert sec.locator(".cert-issuer").inner_text() == CERT_SELF[case.lang]
    assert sec.locator(".cert-names").inner_text() == "massimo.local, 192.168.1.10"
    assert "2026" in sec.locator(".cert-from").inner_text() and "2027" in sec.locator(".cert-until").inner_text()
    assert sec.locator(".cert-fp").inner_text() == FP1
    copy_fingerprint(page, ".server-certificate .cert-fp", FP1, "connect.cert.fingerprint")
    assert "2026" in sec.locator(".cert-trusted").inner_text(), "since when it is trusted"
    named_buttons(page, "a server's Certificate section")
    assert_axe(page, "a server's Certificate section")
    if case.width == 390:
        for lang in LANGUAGES:
            page.evaluate("async (l) => { await setLanguage(l); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); "
                          "showSection(conn.panel, 'info'); }", lang)
            section_shown(page, "info")
            row(page, "Home").locator(".server-certificate .cert-fp").wait_for(state="visible")
            cut = page.evaluate(FITS, ".server-panel .server-certificate, .server-panel .server-certificate *")
            assert not cut, f"cut or out of the window in {lang}: {cut}"
        page.evaluate("async () => { await setLanguage('auto'); applyI18n(document); }")
    close_settings(row(page, "Home"))

    # the server does not answer: the fingerprint pinned, and since when
    panel = settings_of(page, "Office", "info")
    sec = panel.locator(".server-certificate")
    assert sec.locator(".server-cert-pinned").inner_text() == page_text(page, "connect.certPinned")
    assert sec.locator(".cert-fp").inner_text() == FP2 and "2026" in sec.locator(".cert-trusted").inner_text(), "the pinned fingerprint, since when"
    assert sec.locator(".cert-subject").count() == 0 and sec.locator(".cert-address").count() == 0, "nothing of a probe"
    copy_fingerprint(page, ".server-certificate .cert-fp", FP2, "connect.cert.fingerprint")
    assert_axe(page, "the Certificate section of a server that does not answer")
    close_settings(row(page, "Office"))
    panel = settings_of(page, "Shed", "info")
    assert panel.locator(".server-certificate").inner_text() == page_text(page, "connect.certWaiting"), "none pinned: it shows once the server answers"
    close_settings(row(page, "Shed"))

    # the certificate changed: the one trusted and the new one, said so; nothing of a server that does not answer
    panel = settings_of(page, "Barn", "info")
    sec = panel.locator(".server-certificate")
    assert sec.locator(".server-cert-changed").inner_text() == page_text(page, "connect.fpChangedTitle"), sec.inner_text()
    assert sec.locator(".cert-fp-old").inner_text() == FP1 and sec.locator(".cert-fp-new").inner_text() == FP2, "both fingerprints"
    assert page_text(page, "connect.certPinned") not in sec.inner_text(), "not said to be down"
    copy_fingerprint(page, ".server-certificate .cert-fp-old", FP1, "connect.fpCopyOld")
    copy_fingerprint(page, ".server-certificate .cert-fp-new", FP2, "connect.fpCopyNew")
    assert_axe(page, "the Certificate section of a changed certificate")

    # while the first probe runs: that the certificate shows once the server answers, then the certificate
    slow = open_connect(new_context, guard, watch, dict(config, holdProbe=True))
    assert wait_until(slow, "!!conn.probes.s1 && conn.probes.s1.state === 'probing'", 3)
    panel = settings_of(slow, "Home", "info")
    assert panel.locator(".server-certificate").inner_text() == page_text(slow, "connect.certWaiting"), "waiting, not down"
    slow.evaluate("() => { window.__fakeBridgeConfig.holdProbe = false; window.__fakeBridge.releaseProbes(); }")
    panel.locator(".server-certificate .cert-fp").wait_for(state="visible", timeout=scaled_ms(8))
    assert panel.locator(".server-certificate .cert-fp").inner_text() == FP1
    # a server of plain HTTP alone, no fingerprint pinned: none, also while its first probe runs
    slow = open_connect(new_context, guard, watch, dict(config, holdProbe=True))
    assert wait_until(slow, "!!conn.probes.s2 && conn.probes.s2.state === 'probing'", 3)
    panel = settings_of(slow, "Cabin", "info")
    assert panel.locator(".server-certificate").inner_text() == page_text(slow, "connect.certPlain"), "plain HTTP while the probe runs"


def section_shown(page, key):
    """Waits for the open settings' section key to be the one shown. showSection
    only tells the panel, the part of settingspanel.tsx (AP AppPages v2.1, Block
    27), which hides and shows the sections as it draws, a microtask later."""
    page.wait_for_function("(key) => !!conn.panel && !!conn.panel.querySelector(`.server-section[data-section=\"${key}\"]:not(.hidden)`)", arg=key)


def fits_in_every_language(page, name, section, shown, where):
    """At 390 px: the open settings of the server name, drawn anew in each
    of the six languages with the section shown, show shown, and nothing of
    where is cut or out of the window (FITS); then drawn anew in the page's
    language again."""
    for lang in LANGUAGES:
        page.evaluate("async ([l, key]) => { await setLanguage(l); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); "
                      "showSection(conn.panel, key); }", [lang, section])
        section_shown(page, section)
        row(page, name).locator(shown).wait_for(state="visible")
        cut = page.evaluate(FITS, where)
        assert not cut, f"cut or out of the window in {lang}: {cut}"
    page.evaluate("async (key) => { await setLanguage('auto'); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); "
                  "showSection(conn.panel, key); }", section)
    section_shown(page, section)
    row(page, name).locator(shown).wait_for(state="visible")


def test_connect_info_server(new_context, case, watch, guard):
    """A server's Info section (AP MobileApp v1.7, D163-A): under Server,
    the version the last probe found the server at and its id, the node
    saved for it, each labelled, and under Certificate what the
    Certificate section showed; a probe that finds another version shows
    it; where the server does not answer, its id, and that the version is
    unknown until it answers. At 390 px nothing of it is cut or out of the
    window in the six languages."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1, "version": "0.19.0-test"}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    wait_state(page, "Home", st["lan"])
    wait_state(page, "Cabin", st["offline"])
    panel = settings_of(page, "Home", "info")
    sec = panel.locator(".server-info")
    heads = sec.locator(".server-info-head").all_inner_texts()
    assert heads == [page_text(page, "connect.info.server"), page_text(page, "connect.info.certificate")], f"Server, then Certificate: {heads}"
    labels = sec.locator(".server-node-facts dt").all_inner_texts()
    assert labels == [page_text(page, "connect.info.version"), page_text(page, "connect.info.node")], f"labelled: {labels}"
    assert sec.locator(".server-version").inner_text() == "0.19.0-test", "the version the probe found"
    assert sec.locator(".server-node").inner_text() == NODE1, "the id saved"
    assert sec.locator(".server-node-old").count() == 0 and sec.locator(".server-node-other").count() == 0, "no other server"
    assert sec.locator(".server-certificate").inner_text() == page_text(page, "connect.certPlain"), "the certificate as the section had it"
    named_buttons(page, "a server's Info section")
    assert_axe(page, "a server's Info section")
    if case.width == 390:
        fits_in_every_language(page, "Home", "info", ".server-version", ".server-panel .server-info, .server-panel .server-info *")

    # a probe that finds another version shows it
    page.evaluate("(u) => { window.__fakeBridgeConfig.answers[u].version = '0.19.1-test'; "
                  "window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } })); }", HOME_LAN)
    shown, last = settled(page, sec.locator(".server-version").inner_text, lambda got: got == "0.19.1-test")
    assert shown, f"the version of the last probe: {last!r}"
    close_settings(row(page, "Home"))

    # the server does not answer: its id, the version unknown until it answers
    panel = settings_of(page, "Cabin", "info")
    sec = panel.locator(".server-info")
    assert sec.locator(".server-version").inner_text() == page_text(page, "connect.info.versionUnknown"), "unknown until it answers"
    assert sec.locator(".server-node").inner_text() == NODE2, "the id saved"
    assert_axe(page, "the Info section of a server that does not answer")


def test_connect_another_server_answers(new_context, case, watch, guard):
    """Another server answers at a saved server's address (AP MobileApp
    v1.7, D164-C, F50): its row says so, not that it is not reachable, the
    session's badge grey, and a tap says so in the toast and opens nothing;
    an answer without an id is no server's, and stays not reachable. Info
    shows the id saved and the id of the server answering, each labelled,
    and the version of the one answering. Connection holds the take-on, as
    the sign-in card's Keep it open is built: the warning first, the id to
    copy, a field and Take on, off until the field holds that id exactly,
    spaces at its ends aside, the line under it saying where it differs,
    Enter with another id sending nothing, and no change of Connection's.
    Take on takes the new id (takeNode), the toast says so, the row
    answers, the login, the session and the key left there are gone, Info
    shows the new id, and the certificate pinned stays. A take-on the app
    refuses, the server saved answering again meanwhile, is said under the
    field, nothing taken, and the server probed again. An app before version
    9 shows the ids and no take-on. At 390 px nothing of the take-on is cut
    or out of the window in the six languages."""
    lan = "https://192.168.1.10:8443/"
    config = {"servers": [server("s1", "Home", NODE1, lan=lan, fp=FP1, trusted_at="2026-11-20T08:30:00Z", login="anna", login_key=45, session="anna",
                                 unrevoked=[{"user": "anna", "id": 47}]),
                          server("s2", "Cabin", NODE2, lan=CABIN_LAN), server("s3", "Shed", NODE4, lan=SHED_LAN)],
              "answers": {lan: {"node": NODE3, "version": "0.19.0-other", "fingerprint": FP1, "self_signed": True},
                          CABIN_LAN: {"node": ""}, SHED_LAN: {"node": NODE5}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    other = page_text(page, "connect.state.other")
    wait_state(page, "Home", other)
    wait_state(page, "Shed", other)
    wait_state(page, "Cabin", st["offline"])
    home = row(page, "Home")
    assert st["offline"] not in home.inner_text(), "not said to be not reachable"
    assert "mode" in (home.locator(".session-badge").get_attribute("class") or "").split(), "the session's badge grey"

    # a tap says so, and opens nothing
    home.locator(".server-open").click()
    wait_toast(page, page_text(page, "connect.otherAnswers", name="Home"), bad=True)
    assert bridge_calls(page, "open") == [], "nothing opened"
    close_toasts(page)

    # Info: the id saved and the one answering, labelled, and the version of the one answering
    panel = settings_of(page, "Home", "info")
    facts = panel.locator(".server-node-facts")
    assert facts.locator(".server-node-other").inner_text() == page_text(page, "connect.info.otherAnswers")
    labels = facts.locator("dt").all_inner_texts()
    assert labels == [page_text(page, k) for k in ("connect.info.nodeOld", "connect.info.nodeNew", "connect.info.versionOther")], f"labelled: {labels}"
    assert facts.locator(".server-node-old").inner_text() == NODE1 and facts.locator(".server-node-new").inner_text() == NODE3, "both ids"
    assert facts.locator(".server-version").inner_text() == "0.19.0-other", "the version of the one answering"
    assert_axe(page, "the Info section while another server answers")

    # Connection: the take-on, Take on off until the field holds the id
    open_section(panel, "connection")
    box = panel.locator(".server-take-on")
    box.wait_for(state="visible")
    warning = box.locator(".server-take-on-warning")
    assert warning.inner_text() == page_text(page, "connect.takeOn.warning") and warning.get_attribute("role") == "note", "the warning first"
    assert box.locator(".server-take-on-id .mono").inner_text() == NODE3, "the id to copy"
    field, take, hint = box.locator(".server-take-on-input"), box.locator(".server-take-on-confirm"), box.locator(".field-hint")
    assert take.is_disabled() and hint.is_hidden(), "off while the field is empty"
    for wrong in (NODE1, NODE3[:-1], NODE3 + "3"):
        field.fill(wrong)
        assert take.is_disabled(), f"off for {wrong}"
        assert hint.inner_text() == page_text(page, "connect.takeOn.differs") and field.get_attribute("aria-invalid") == "true", f"said for {wrong}"
    field.press("Enter")
    assert bridge_calls(page, "takeNode") == [], "Enter with another id sends nothing"
    field.fill(NODE3)
    assert not take.is_disabled() and hint.is_hidden() and field.get_attribute("aria-invalid") is None, "on for the id"
    assert panel.locator(".server-connection button[type=submit]").is_disabled() and panel.locator(".server-tab-unsaved").count() == 0, \
        "no change of Connection's"
    named_buttons(page, "the take-on")
    assert_axe(page, "the take-on in Connection")
    if case.width == 390:
        fits_in_every_language(page, "Home", "connection", ".server-take-on", ".server-panel .server-take-on, .server-panel .server-take-on *")

    # Take on: the new id taken, what was bound to the old one gone, the certificate kept
    field.fill(f" {NODE3} ")
    assert not take.is_disabled(), "spaces at its ends aside"
    take.click()
    wait_toast(page, page_text(page, "connect.takeOn.done", name="Home"), kind="success")
    assert bridge_calls(page, "takeNode") == [["takeNode", "s1", NODE3]], "the id of the one answering, taken"
    wait_state(page, "Home", st["lan"])
    box.wait_for(state="hidden")
    assert home.locator(".session-badge").count() == 0 and home.locator(".server-menu-open, .server-menu-forget").count() == 0, "no session, no login"
    open_section(panel, "login")
    assert panel.locator(".server-login-none").is_visible() and panel.locator(".server-key-left").count() == 0, "the login, the session and the key left gone"
    open_section(panel, "info")
    shown, last = settled(page, facts.locator(".server-node").inner_text, lambda got: got == NODE3)
    assert shown, f"Info shows the new id: {last!r}"
    assert facts.locator(".server-node-old").count() == 0 and panel.locator(".server-certificate .cert-fp").inner_text() == FP1, "the certificate kept"
    kept = page.evaluate("window.__fakeBridge.servers.find((s) => s.id === 's1')")
    assert (kept["node"], kept["fp"], kept["lan"], kept["name"]) == (NODE3, FP1, lan, "Home"), f"the same server, the new id: {kept}"
    close_settings(home)

    # a take-on the app refuses: the server saved answers again meanwhile; the probe after it slow, so that the line is
    # seen before the probe finds the server and the take-on goes
    panel = settings_of(page, "Shed")
    box = panel.locator(".server-take-on")
    box.wait_for(state="visible")
    box.locator(".server-take-on-input").fill(NODE5)
    page.evaluate("([u, n]) => { window.__fakeBridgeConfig.answers[u].node = n; window.__fakeBridgeConfig.probeMs = 1500; }", [SHED_LAN, NODE4])
    box.locator(".server-take-on-confirm").click()
    msg = box.locator(".server-take-on-msg")
    msg.wait_for(state="visible")
    assert "nothing to take on" in msg.inner_text() and msg.locator("[role=alert]").count() == 1, msg.inner_text()  # the role is the text's
    wait_state(page, "Shed", st["lan"])
    box.wait_for(state="hidden")
    assert page.evaluate("window.__fakeBridge.servers.find((s) => s.id === 's3').node") == NODE4, "nothing taken"

    # an app before version 9: the ids, no take-on
    old = open_connect(new_context, guard, watch, dict(config, contract=8))
    wait_state(old, "Home", other)
    panel = settings_of(old, "Home")
    assert panel.locator(".server-take-on").is_hidden(), "no take-on"
    open_section(panel, "info")
    assert panel.locator(".server-node-new").inner_text() == NODE3, "the ids shown"


TABS ={"en": ["Connection", "Login", "Info"], "de": ["Verbindung", "Anmeldung", "Info"]}
# the tabs of the open settings on one line, inside the panel, none cut short
TABS_FIT = """() => {
  const panel = document.querySelector('.server-panel').getBoundingClientRect();
  const tabs = [...document.querySelectorAll('.server-panel .server-tab')];
  const tops = new Set(tabs.map((b) => Math.round(b.getBoundingClientRect().top)));
  const cut = tabs.filter((b) => { const l = b.querySelector('.page-link-label'); return l.scrollWidth > l.clientWidth + 1; }).map((b) => b.dataset.tab);
  const out = tabs.filter((b) => { const r = b.getBoundingClientRect(); return r.left < panel.left - 0.5 || r.right > panel.right + 0.5; }).map((b) => b.dataset.tab);
  return {lines: tops.size, cut, out};
}"""


def test_connect_sections(new_context, case, watch, guard):
    """A server's settings in three sections (AP MobileApp, D111-A, D93-A,
    D94-A): a head with the server's name and a labelled ✕; a tab list named
    for a screen reader, Connection, Login and Info (D163-A), each a tab of the
    section it controls, Connection first and shown, the names on one line
    at 390 px in the six languages, none cut short; Save and Cancel off
    until a change and off again when it is undone, Cancel giving the fields
    what is kept again; a switch between the sections keeping what is typed;
    Connection's tab marked while it differs; Login's tab with a dot while a
    key or a session is left there, gone when none is; Login's actions
    without a Save; Back and ✕, each from Login and from Info,
    Connection changed, showing Connection with the question, the focus on
    it; Stay with the field put back meanwhile leaving Save and Cancel off;
    ✕ closing settings without changes."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna", unrevoked=[{"user": "anna", "id": 47}]),
                          server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "sessions": {"s1": "carl"}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home")
    head = panel.locator(".server-panel-head")
    assert head.locator(".server-panel-title").inner_text() == "Home", "the server's name in the head"
    close = head.locator(".server-close")
    assert close.get_attribute("aria-label") == page_text(page, "action.close") and close.get_attribute("data-tip") == page_text(page, "action.close"), "✕ labelled"
    tablist = panel.locator(".server-tabs")
    assert tablist.get_attribute("role") == "tablist" and tablist.get_attribute("aria-label") == page_text(page, "connect.sections")
    tabs = panel.locator(".server-tab")
    assert [tabs.nth(i).locator(".page-link-label").inner_text() for i in range(3)] == TABS[case.lang], "Connection, Login, Info"
    roles = panel.evaluate("""(p) => [...p.querySelectorAll('.server-tab')].map((b) => { const sec = document.getElementById(b.getAttribute('aria-controls'));
      return [b.getAttribute('role'), b.getAttribute('aria-selected'), !!sec && sec.getAttribute('role') === 'tabpanel' && sec.getAttribute('aria-labelledby') === b.id,
              !!sec && !sec.classList.contains('hidden')]; })""")
    assert roles == [["tab", "true", True, True], ["tab", "false", True, False], ["tab", "false", True, False]], f"the roles, Connection shown: {roles}"
    assert "current" in (tabs.nth(0).get_attribute("class") or ""), "Connection's tab filled"
    save, cancel = panel.locator(".server-connection button[type=submit]"), panel.locator(".server-connection .form-cancel")
    assert save.is_disabled() and cancel.is_disabled(), "Save and Cancel off while it holds what is kept"
    login = tabs.nth(1)
    assert login.locator(".server-tab-left").is_visible() and page_text(page, "connect.tab.leftMark") in login.text_content(), "Login's dot, named"
    named_buttons(page, "a server's settings in sections")
    assert_axe(page, "a server's Connection section")
    fit = page.evaluate(TABS_FIT)
    assert fit["lines"] == 1 and not fit["cut"] and not fit["out"], f"the tabs on one line, none cut: {fit}"
    if case.width == 390:
        for lang in LANGUAGES:
            page.evaluate("async (l) => { await setLanguage(l); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); }", lang)
            row(page, "Home").locator(".server-tab").first.wait_for(state="visible")
            fit = page.evaluate(TABS_FIT)
            assert fit["lines"] == 1 and not fit["cut"] and not fit["out"], f"the tabs on one line, none cut in {lang}: {fit}"
        page.evaluate("async () => { await setLanguage('auto'); applyI18n(document); const id = conn.open; toggleSettings(id); toggleSettings(id); }")
        panel.wait_for(state="visible")

    # a change: Save and Cancel on, Connection's tab marked; a switch keeps it; undone: off again
    name = panel.locator(".server-connection input").first
    name.fill("Home sweet")
    assert not save.is_disabled() and not cancel.is_disabled(), "on once it differs"
    mark = tabs.nth(0).locator(".server-tab-unsaved")
    assert mark.count() == 1 and mark.get_attribute("aria-label") == page_text(page, "problem.unsaved"), "Connection's tab marked"
    open_section(panel, "login")
    assert not panel.locator(".server-connection").is_visible(), "one section at a time"
    assert_axe(page, "a server's Login section")
    open_section(panel, "info")
    assert_axe(page, "a server's Info section")
    open_section(panel, "connection")
    assert name.input_value() == "Home sweet", "a switch keeps what is typed"
    name.fill("Home")
    assert save.is_disabled() and cancel.is_disabled() and mark.count() == 0, "off again, unmarked, once it is undone"
    panel.locator(".server-connection select[name=ask]").select_option("logout")
    assert not save.is_disabled()
    cancel.click()
    assert panel.locator(".server-connection select[name=ask]").input_value() == "start" and save.is_disabled() and mark.count() == 0, "Cancel: what is kept again"
    assert panel.is_visible(), "the settings stay open"

    # Login's actions without a Save: Sign out at once, Connection's draft kept
    name.fill("Home sweet")
    open_section(panel, "login")
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    assert bridge_calls(page, "save") == [], "nothing saved"
    assert name.input_value() == "Home sweet" and mark.count() == 1, "Connection's draft and mark kept"
    close_toasts(page)

    # Back and ✕ from Login and from Info, Connection changed: Connection shown with the question, the focus on it
    question = page.locator(".float.confirm-box")
    for key, how in (("login", "back"), ("login", "close"), ("info", "back"), ("info", "close")):
        open_section(panel, key)
        back_open(page)
        if how == "back":
            pressed_back(page)
        else:
            close.click()
        question.wait_for(state="visible")
        assert panel.locator(f".server-section[data-section='{key}']").is_hidden() and panel.locator(".server-connection").is_visible(), \
            f"{how} from {key}: Connection shown"
        assert wait_until(page, "document.activeElement.classList.contains('confirm-no')", 3), f"{how} from {key}: the focus on Stay"
        question.locator(".confirm-no").click()
        question.wait_for(state="detached")
    back_open(page)
    # Stay once the field was put back meanwhile: Save and Cancel off, no mark (the form's draft)
    pressed_back(page)
    question.wait_for(state="visible")
    name.fill("Home")
    question.locator(".confirm-no").click()
    question.wait_for(state="detached")
    assert save.is_disabled() and cancel.is_disabled() and mark.count() == 0, "as kept: off, unmarked"
    name.fill("Home sweet")
    # Discard closes
    open_section(panel, "info")
    close.click()
    question.wait_for(state="visible")
    question.locator(".confirm-yes").click()
    panel.wait_for(state="detached")
    assert bridge_calls(page, "save") == [], "Discard saves nothing"
    back_open(page, False)

    # ✕ without changes closes at once, the focus on the ⋯
    panel = settings_of(page, "Cabin")
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    assert page.evaluate("document.activeElement === document.querySelector(\".server-row[data-id='s2'] .server-menu-btn\")"), "the focus on the ⋯"

    # Login's dot goes with the last key left
    panel = settings_of(page, "Home")
    dot = panel.locator(".server-tab[data-tab='login'] .server-tab-left")
    assert dot.is_visible()
    page.evaluate("() => { window.__fakeBridgeConfig.sessions = { s1: 'anna' }; window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } })); }")
    assert wait_until(page, "document.querySelector(\".server-row[data-id='s1'] .server-tab-left\").classList.contains('hidden')", 5), "no dot once none is left"


def test_every_icon_only_button_of_the_connect_page_has_the_pages_tooltip(new_context, case, watch, guard):
    """On the connect page, in the list, a row's ⋯ and its ✕ of the
    settings, the probe's ↻, the Add and the App pages, a button that
    shows no word has the page's tooltip (data-tip) and no title of the
    browser's, and a name (AP UiCleanup, Block 9; tools/ui-test/test_tooltip.py
    checks the main page)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "sessions": {"s1": "carl"}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    seen, wrong = [], []

    def look(where):
        got, bad = lacking_tooltip(page, where)
        seen.extend(got)
        wrong.extend(bad)
    look("the list")
    settings_of(page, "Home")
    look("a server's settings")
    row(page, "Home").locator(".server-close").click()
    for view in ("add", "app"):
        page_link(page, view).click()
        look(view)
    assert not wrong, "every icon-only button of the connect page has the page's tooltip:\n" + "\n".join(wrong)
    assert any("#probe-btn" in at for at in seen) and any(at.startswith("button.icon-btn.card-close") for at in seen) and any("server-menu-btn" in at for at in seen), \
        f"the page's ↻, ✕ and ⋯ were looked at: {seen}"


def test_connect_appearance_waits_for_the_app(new_context, case, watch, guard):
    """App settings opened before the app has answered what it keeps: the
    appearance is disabled until then, then shows the app's, enabled (AP
    SteadyTests v1.9, D47-A); an app that fails to answer leaves it enabled,
    as the system. Fails on the page before, where it was enabled at once,
    as the system."""
    page = open_connect(new_context, guard, watch, {"holdSettings": True, "settings": {"appearance": "dark"}})
    assert wait_until(page, "!!window.__fakeBridge.answerSettings", 3), "the page asks for the app's settings"
    open_page(page, "app")
    select = page.locator("#app-appearance")
    select.wait_for(state="visible")
    assert select.is_disabled(), "disabled until the app has answered"
    page.evaluate("window.__fakeBridge.answerSettings()")
    assert wait_until(page, "!document.getElementById('app-appearance').disabled", 3), "enabled once it has"
    assert select.input_value() == "dark", "with the app's appearance"
    failing = open_connect(new_context, guard, watch, {"settings": "error:the phone said no"})
    open_page(failing, "app")
    assert wait_until(failing, "!document.getElementById('app-appearance').disabled", 3), "no answer to wait for: enabled"
    assert failing.locator("#app-appearance").input_value() == "system", "as the system"


def test_connect_app_settings(new_context, case, watch, guard):
    """App settings, on the Settings page link (AP MobileApp, D53-A; AP
    AppPages v1.1, Block 11): the appearance the app keeps, as the system
    at first; another is saved in the app and given to the page at once;
    the page loaded again with the page open, as the app does once it took
    another appearance, opens it again; the Servers link closes it, and
    takes the address's note of it; an appearance the app refused is said
    in the page; the card has no title and no ×."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'settings')", 3), "the page reads the app's settings"
    assert page.evaluate("document.documentElement.getAttribute('data-theme')") is None, "as the system"
    open_page(page, "app")
    card = page.locator("#app-card")
    assert page_link(page, "app").get_attribute("aria-current") == "page", "the Settings link is the page shown"
    assert page.locator("#app-card > .tile-head, #app-close, #app-h").count() == 0, "App settings have no title and no ×"
    select = page.locator("#app-appearance")
    assert select.input_value() == "system"
    named_buttons(page, "App settings")
    assert_axe(page, "App settings")
    select.select_option("dark")
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'saveSettings')", 3)
    assert bridge_calls(page, "saveSettings") == [["saveSettings", {"appearance": "dark"}]]
    assert wait_until(page, "document.documentElement.getAttribute('data-theme') === 'dark'", 3), "the page takes it at once"
    assert_axe(page, "App settings in the dark")
    assert page.evaluate("location.hash") == "#app-settings"

    page.reload()
    page.locator("#servers").wait_for(state="visible")
    card.wait_for(state="visible")
    assert wait_until(page, "document.getElementById('app-appearance').value === 'system'", 3), "as the app said after the load"
    page.evaluate("window.__fakeBridgeConfig.saveSettingsError = 'the phone said no'")
    select.select_option("light")
    page.locator("#app-msg.bad").wait_for()
    assert "the phone said no" in page.locator("#app-msg").inner_text()
    assert page.locator("#app-msg .result-x").is_visible(), "a failed save has a ×"
    assert select.input_value() == "system", "the choice as it was"
    open_page(page, "servers")
    card.wait_for(state="hidden")
    assert page.evaluate("location.hash") == ""


def test_connect_a_failed_app_save_stays_until_closed(new_context, case, watch, guard):
    """App settings' line (AP UiCleanup, Block 5): a save the phone refused
    is red, has a × and stays past the longest automatic time; its × closes
    it, a save that works and leaving App settings take it back, and the
    same refusal again is a new line. The line under the Add card's address
    is a hint that has neither × nor end."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config, clock=True)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'settings')", 3), "the page reads the app's settings"
    open_page(page, "app")
    page.evaluate("window.__fakeBridgeConfig.saveSettingsError = 'the phone said no'")
    select = page.locator("#app-appearance")
    line = page.locator("#app-msg")
    select.select_option("light")
    line.locator(".result-x").wait_for(state="visible")
    said = line.inner_text()
    assert "bad" in (line.get_attribute("class") or "") and "the phone said no" in said, f"the refusal, in red: {said!r}"
    assert line.locator(".result-x").get_attribute("aria-label") == page_text(page, "action.close"), "a × named Close"
    pause_clock(page)
    page.clock.run_for(31000)
    assert line.is_visible() and line.inner_text() == said, "an error stays"
    line.locator(".result-x").click()
    line.wait_for(state="hidden")
    select.select_option("light")
    page.clock.run_for(100)  # the fake bridge answers by a timer of the page's clock
    line.wait_for(state="visible")
    assert line.inner_text() == said, "the same refusal again, a new line of the same words"
    # what takes the error back besides its ×: a save that works, and leaving App settings
    page.evaluate("window.__fakeBridgeConfig.saveSettingsError = ''")
    select.select_option("dark")
    page.clock.run_for(100)
    assert wait_until(page, "document.getElementById('app-msg').classList.contains('hidden')", 3), "a save that works takes the error back"
    page.evaluate("window.__fakeBridgeConfig.saveSettingsError = 'the phone said no'")
    select.select_option("system")
    page.clock.run_for(100)
    line.wait_for(state="visible")
    open_page(page, "add")
    assert wait_until(page, "document.getElementById('app-msg').classList.contains('hidden')", 3), "leaving App settings takes the error back"
    page.locator("#add-address").fill("not an address!")
    page.locator("#add-form button[type=submit]").click()
    page.clock.run_for(100)  # the fake bridge reads the link by a timer of the page's clock
    hint = page.locator("#add-msg")
    hint.wait_for(state="visible")
    page.clock.run_for(31000)
    assert hint.is_visible() and hint.locator(".result-x").count() == 0, "a hint stays and has no ×"


def neutral(page, sel, says):
    """The element says says as a state (AP UiCleanup, Block 5): shown, neither
    the green nor the red of a result, no × and no end, its own classes
    kept."""
    got = page.evaluate("(s) => { const e = document.querySelector(s); return { text: e.textContent, classes: [...e.classList] }; }", sel)
    assert got["text"] == says, f"{sel} says {says!r}: {got['text']!r}"
    assert not {"hidden", "ok", "bad", "result-closable"} & set(got["classes"]), f"{sel} is a neutral line: {got['classes']}"
    assert page.locator(sel + " .result-x").count() == 0, f"{sel} has no ×"


def test_connect_the_state_lines_are_neutral_and_stay(new_context, case, watch, guard):
    """The search's state under "On this network" and the status of the
    server on the phone (AP UiCleanup, Block 5), lines of the page's own
    script that keep their elements and their muted classes, are result
    lines of a state: neither green nor red, no × and no end; what they say
    is put anew as the state changes and taken back, the element hidden,
    where there is nothing to say."""
    page = open_connect(new_context, guard, watch, core_config(), clock=True)
    page.locator("#core-card").wait_for(state="visible")
    stopped = page_text(page, "connect.coreStopped")
    assert wait_until(page, f"document.getElementById('core-status').textContent === {json.dumps(stopped)}", 3), "the status says it is stopped"
    neutral(page, "#core-status", stopped)
    pause_clock(page)
    page.clock.run_for(31000)
    neutral(page, "#core-status", stopped)  # no end
    page.locator("#core-mode-foreground").click()
    page.clock.run_for(100)  # the fake bridge answers by a timer of the page's clock
    running = page_text(page, "connect.coreRunning", address="127.0.0.1:8099")
    assert wait_until(page, f"document.getElementById('core-status').textContent === {json.dumps(running)}", 3), "the new state replaces the old"
    neutral(page, "#core-status", running)
    page.clock.resume()

    open_add(page)
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    none = page_text(page, "connect.foundNone")
    assert wait_until(page, f"document.getElementById('found-state').textContent === {json.dumps(none)}", 3), "nothing found, said"
    neutral(page, "#found-state", none)
    assert "muted" in page.locator("#found-state").get_attribute("class"), "its own classes stay"
    pause_clock(page)
    page.clock.run_for(31000)
    neutral(page, "#found-state", none)  # no end
    page.clock.resume()
    page.evaluate(f"window.__fakeBridgeConfig.found = [{json.dumps(service('Attic', '192.168.1.30', NODE3))}]")
    page.locator("#search-btn").click()
    page.locator(".found-server", has_text="Attic").wait_for()
    assert wait_until(page, "!document.getElementById('search-btn').disabled", 3), "the search ends"
    assert wait_until(page, "document.getElementById('found-state').classList.contains('hidden') && document.getElementById('found-state').textContent === ''", 3), \
        "a server found: nothing to say, the line taken back"


def test_connect_a_server_panel_lets_go_of_its_line(new_context, case, watch, guard):
    """A server's settings, closed or left for another server's, let go of
    the line of their login section (AP UiCleanup, Block 5): the line's tree
    is unmounted and the page lists it no more, so that the element that
    went with the panel is kept by no subscription and runs no time."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    left = """() => { const e = window.__line; return { connected: e.isConnected, children: e.children.length,
              listed: failedLines.has(e) || shownLines.has(e) }; }"""
    panel = settings_of(page, "Home", "login")
    page.evaluate("() => { window.__line = document.querySelector('.server-login .server-msg'); showResult(window.__line, 'Not done', false); }")
    panel.locator(".server-msg .result-x").wait_for(state="visible")
    assert page.evaluate("failedLines.has(window.__line)"), "the line is listed while it is said"
    panel = settings_of(page, "Cabin", "login")  # another server's settings: Home's go
    assert page.evaluate(left) == {"connected": False, "children": 0, "listed": False}, "Home's settings let go of their line"
    page.evaluate("() => { window.__line = document.querySelector('.server-login .server-msg'); showResult(window.__line, 'Not done', false); }")
    panel.locator(".server-msg .result-x").wait_for(state="visible")
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    assert page.evaluate(left) == {"connected": False, "children": 0, "listed": False}, "closed settings let go of their line"


SELECT_SERVER = {"en": "Select server", "de": "Server wählen"}
# the sign-in card's title in the suite's two languages and in the four
# others, for the row in each (FR/IT/NL/PL machine-translated)
TITLES = {"en": "Sign in", "de": "Anmelden"}
OTHER_TITLES = {"fr": "Connexion", "it": "Accedi", "nl": "Aanmelden", "pl": "Logowanie"}


def connects(page, n):
    """Whether the page has called the app's connect() n times by now."""
    return wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'connect').length === {n}", 3)


def test_server_page_keeps_the_login(new_context, case, watch, guard):
    """On the sign-in form of a server's page in the app: the switch where
    the phone can and nothing is kept; a sign-in with it on asks the app
    to keep the login, a prompt not passed offers Try again and Sign in
    without it, and the second try keeps it; Cancel, left of each form's
    Sign in, and Select server, last in the card's ☰, go back to the
    app's servers (AP MobileApp, D54-C), as the Cube choice's entry and
    the main ☰'s do once signed in. The console is not watched: the
    page's requests without a token are refused on purpose, as in
    test_login.py."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}, "keep": [False, True]}, bridge_token=None, fresh_preferences=True)
    page.locator("#login-dialog[open]").wait_for()
    page.locator("#login-keep-row").wait_for(state="visible")
    assert page.locator("#login-way-fp").is_hidden(), "nothing kept: no Login by fingerprint"
    assert page.locator("#login-servers").count() == 0, "no Select server at the card's foot"
    cancel = page.locator("#login-cancel")
    assert cancel.is_visible(), "Cancel, the app having its servers"
    assert cancel.evaluate("(b) => b.nextElementSibling.type === 'submit' && b.getBoundingClientRect().right <= b.nextElementSibling.getBoundingClientRect().left"), \
        "left of Sign in"
    named_buttons(page, "the sign-in in the app")
    cancel.click()
    assert connects(page, 1), "Cancel calls the app"
    # the card's ☰, Select server last in it (AP MobileApp, Block 13: F13)
    page.locator("#login-menu summary").click()
    last = page.locator("#login-menu .menu-items > :last-child")
    assert last.get_attribute("id") == "login-menu-servers" and last.is_visible(), "Select server, last in the card's ☰"
    assert last.inner_text().strip() == SELECT_SERVER[case.lang]
    last.click()
    assert connects(page, 2), "the card's ☰ calls the app, as Cancel does"
    if page.locator("#login-menu").get_attribute("open") is not None:
        page.locator("#login-menu summary").click()
    # the API key's form has its Cancel too
    page.locator("#login-ways .login-way[data-way='key']").click()
    page.locator("#login-key-cancel").click()
    assert connects(page, 3), "the API key's Cancel calls the app"
    page.locator("#login-ways .login-way[data-way='password']").click()

    # inline, not sign_in: the keep slider is clicked between the fill and the submit, the card's own
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    page.locator("#login-keep-row .slider").click()
    page.locator("#login-form button[type=submit]").click()
    page.locator("#login-keep-failed").wait_for(state="visible")
    assert bridge_calls(page, "login.keep") == [["login.keep", True]], "the app is asked to keep it, once, a session of a key it binds taken"
    sets = bridge_calls(page, "setToken")
    assert len(sets) == 1 and isinstance(sets[0][1], str), f"the session went to the app first: {sets}"
    assert page.locator("#login-form").is_hidden() and page.locator("#login-keep-retry").is_visible()
    named_buttons(page, "the login not kept")
    assert page.locator("#login-keep-failed-text").get_attribute("class").split() == ["small", "bad", "result-closable"], "the failure is a result line with a ×"
    assert_error_colour(page, "#login-keep-failed-text")
    assert_error_x(page, "#login-keep-failed-text", ["#login-keep-skip", "#login-keep-retry"], field="#login-keep-retry")
    assert page.locator("#login-keep-failed").is_visible() and page.locator("#login-keep-failed-text").is_hidden(), \
        "closed, the card keeps Skip and Try again without the reason, and the empty line has no room"
    page.locator("#login-keep-retry").click()
    wait_rooms(page)
    assert len(bridge_calls(page, "login.keep")) == 2, "Try again asks again"
    assert not page.evaluate("document.getElementById('login-dialog').open"), "and the page is signed in"

    # Signed in: the main ☰ has Select server after Personal settings, App
    # settings and This server's settings, between two rules, Sign out last
    # (AP MobileApp, Block 20).
    page.locator("#nav-menu summary").click()
    servers = page.locator("#menu-servers")
    servers.wait_for(state="visible")
    order = page.evaluate("""() => { const ids = []; let e = document.getElementById('menu-me');
      for (let i = 0; e && i < 7; i++, e = e.nextElementSibling) if (e.getClientRects().length) ids.push(e.id); return ids; }""")
    assert order == ["menu-me", "menu-app-sep", "menu-app-settings", "menu-server-settings", "menu-servers", "menu-out-sep", "menu-logout"], \
        f"the app's two settings, then Select server, between two rules, Sign out last: {order}"
    assert servers.inner_text().strip() == SELECT_SERVER[case.lang], "named as the card's ☰ names it"
    servers.click()
    assert connects(page, 4), "the main ☰'s Select server"


REBIND = {"status": {"can": True, "user": "", "rebind": True, "bound": False, "ask": "start", "plain": False}, "keepAs": "operator"}


def rebind_card(new_context, guard, watch):
    page = own_page(new_context, guard, watch, app=REBIND, bridge_token=None, fresh_preferences=True)
    page.locator("#login-dialog[open]").wait_for()
    page.locator("#login-rebind").wait_for(state="visible")
    return page


def test_server_page_rebinds_a_login_kept_before_binding(new_context, case, watch, guard):
    """A login kept before binding at a server that can bind (login.status's
    rebind, AP MobileApp v1.7, D155-C): the card has no fingerprint, says
    the app keeps a new, bound login after the password, and the switch is
    on by itself; the sign-in asks the app to keep it (login.keep), and
    turns nothing off."""
    page = rebind_card(new_context, guard, watch)
    assert page.locator("#login-way-fp").is_hidden(), "no fingerprint for a login that is to be replaced"
    assert page.locator("#login-keep").is_checked(), "the switch on by itself"
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert len(bridge_calls(page, "login.keep")) == 1, "the new, bound login is kept"
    assert not bridge_calls(page, "login.off"), "and the old one is not turned off by itself"


def test_server_page_rebind_with_the_switch_off_turns_the_old_login_off(new_context, case, watch, guard):
    """The switch off on a rebind: the old login is turned off, its key
    ended (login.off), and nothing is kept (docs/app.md, D155-C)."""
    page = rebind_card(new_context, guard, watch)
    page.locator("#login-keep-row .slider").click()
    assert not page.locator("#login-keep").is_checked()
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert len(bridge_calls(page, "login.off")) == 1, "the old login turned off"
    assert not bridge_calls(page, "login.keep"), "and none kept"


KEY_PROOF = "x-massimo-key-proof"


def test_server_page_takes_the_session_of_a_login_kept_bound(new_context, case, watch, guard):
    """A login kept bound after a password's sign-in (AP MobileApp, D165-A):
    the page asks login.keep to trade (true) and takes the session it
    answers, made from the key, in place of the password's: handed to the
    app by setToken, whose replace ends the password's session at the
    server (D68-A), the proof asked anew though the page was told "not
    bound" a moment before, and the page signed in with no second card.
    The session traded here is a second session of the user's at the
    suite's server, since the fake makes none from a key, and the server
    reads a header of a session not bound as none (test_key_proof.py).
    The console is not watched, as in test_server_page_keeps_the_login."""
    app = {"status": {"can": True, "user": "", "ask": "start", "plain": False}, "keepAs": "operator"}
    page = own_page(new_context, guard, watch, app=app, bridge_token=None, more={"proofs": [{"w": "now", "s": "c2lnbmF0dXJl", "off": 0}]},
                    fresh_preferences=True)
    page.locator("#login-dialog[open]").wait_for()
    traded = page.evaluate("async ([u, p]) => (await signIn(u, p)).token", ["operator", OPERATOR_PASSWORD])
    # the page told "not bound" a moment before, as a request of the password's session is told of a login not yet kept
    page.evaluate("(t) => { window.__fakeBridgeConfig.login.traded = t; keyProof = { none: Date.now() + 30000 }; }", traded)
    seen = []
    page.on("request", lambda r: seen.append((r.headers.get("authorization"), r.headers.get(KEY_PROOF))) if "/api/v1/" in r.url else None)
    page.locator("#login-keep-row .slider").click()
    assert page.locator("#login-keep").is_checked()
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert bridge_calls(page, "login.keep") == [["login.keep", True]], "the app asked to keep the login, a session of its key taken"
    sets = [c[1] for c in bridge_calls(page, "setToken")]
    assert len(sets) == 2 and sets[0] and sets[0] != traded and sets[1] == traded, f"the password's session, then the key's: {len(sets)} calls"
    assert page.evaluate("(t) => state.token === t", traded), "the page holds the key's session"
    assert not page.evaluate("document.getElementById('login-dialog').open"), "no second card"
    code = page.evaluate("(tok) => fetch('api/v1/me', { headers: { Authorization: 'Bearer ' + tok } }).then((r) => r.status)", sets[0])
    assert code == 401, f"the password's session ended at the server: {code}"
    signed = [h for (auth, h) in seen if auth == "Bearer " + traded]
    assert signed and all(signed), "each request of the key's session signed, the proof asked anew"


def test_server_page_sign_out_shows_the_list(new_context, case, watch, guard):
    """Sign out on a server's page in the app, from ☰ and from the
    personal page, ends the session, forgets it in the app, and shows the
    app's list (connect) in place of that server's sign-in card (AP
    MobileApp, Block 20); where the app does not take the page there, its
    connect failing, the card shows, as in a browser (test_main_menu.py)."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}}, bridge_token=None, fresh_preferences=True)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    session = page.evaluate("state.token")
    page.locator("#nav-menu summary").click()
    page.locator("#menu-logout").click()
    assert connects(page, 1), "the app's list"
    assert bridge_calls(page, "setToken")[-1] == ["setToken", None], "the session forgotten in the app"
    names = [c[0] for c in bridge_calls(page)]
    assert names.index("connect") > len(names) - 1 - names[::-1].index("setToken"), f"the list after the app forgot it: {names}"
    # the list asked for, logout returns at once: its promise and a frame later the card would be open
    page.evaluate("() => tokenAnswer()")
    frames(page)
    assert not page.evaluate("document.getElementById('login-dialog').open"), "no sign-in card"
    code = page.evaluate("(tok) => fetch('api/v1/me', { headers: { Authorization: 'Bearer ' + tok } }).then((r) => r.status)", session)
    assert code == 401, f"the session ended at the server: {code}"

    # the personal page's Sign out alike; an app that does not take the page there: the card
    page.evaluate("() => { window.massimo.connect = () => { window.__fakeBridge.calls.push(['connect']); return Promise.reject(new Error('no list')); }; }")
    page.evaluate("() => { askLogin(); }")
    sign_in(page, "operator", OPERATOR_PASSWORD)
    open_personal_page(page)
    page.locator("#logout-btn").click()
    assert connects(page, 2), "the personal page's Sign out asks for the list too"
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "refused: the sign-in card, as in a browser"


def test_server_page_login_by_fingerprint(new_context, case, watch, guard):
    """Where a key is kept, the sign-in's row starts with the fingerprint,
    named with the user's name, the password's form staying the one
    chosen, and the row with it stays on one line, the card centred (AP
    MobileApp, Block 14); it signs the page in at once with the session
    the app made (AP MobileApp, D49); at either width the row is on one line
    in French, Italian, Dutch and Polish as well, chosen in the card's ☰;
    while its login runs, its spinner turns inside the button in the
    icon's place (Block 14: F25); a dismissed prompt leaves the form;
    over plain HTTP outside the home network the form says why it offers
    the password alone."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "operator", "ask": "start", "plain": False}, "fingerprint": TOKEN}, bridge_token=None, fresh_preferences=True)
    page.locator("#login-dialog[open]").wait_for()
    fingerprint = page.locator("#login-way-fp")
    fingerprint.wait_for(state="visible")
    assert "operator" in fingerprint.get_attribute("aria-label"), "named with the user's name"
    assert page.evaluate("document.querySelector('#login-ways .login-way').id") == "login-way-fp", "first in the row"
    assert page.locator("#login-ways .login-way[data-way='password']").get_attribute("aria-pressed") == "true", "Password stays chosen"
    assert_login_row(page, "the sign-in in the app, the fingerprint kept")
    assert_login_card_centred(page, "the sign-in in the app")
    # the row at either width in the other four languages too (the card is never wider than 380px),
    # chosen in the card's ☰, then back to the browser's
    page.locator("#login-menu summary").click()
    for lang, title in OTHER_TITLES.items():
        page.locator("#login-lang").select_option(lang)
        assert wait_until(page, f"document.getElementById('login-title').textContent === {title!r}", 5), f"the card in {lang}"
        assert_login_row(page, f"the sign-in in the app in {lang}")
    page.locator("#login-lang").select_option("auto")
    assert wait_until(page, f"document.getElementById('login-title').textContent === {TITLES[case.lang]!r}", 5), "the browser's language again"
    page.keyboard.press("Escape")
    assert page.locator("#login-form").is_visible()
    assert page.locator("#login-keep-row").is_hidden(), "a key kept: no switch"
    fingerprint.click()
    wait_rooms(page)
    assert bridge_calls(page, "login.fingerprint") == [["login.fingerprint"]]
    assert page.evaluate("state.token") == TOKEN, "signed in with the app's session"
    assert page.evaluate("localStorage.getItem('massimo.token')") is None, "and the browser keeps none"

    plain = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "operator", "ask": "start", "plain": True}}, bridge_token=None, fresh_preferences=True)
    plain.locator("#login-dialog[open]").wait_for()
    plain.locator("#login-fp-plain").wait_for(state="visible")
    assert plain.locator("#login-way-fp").is_hidden() and plain.locator("#login-keep-row").is_hidden(), "plain HTTP: neither"

    dismissed = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "operator", "ask": "start", "plain": False}, "fingerprint": None}, bridge_token=None, fresh_preferences=True)
    button = dismissed.locator("#login-way-fp")
    button.wait_for(state="visible")
    size = button.evaluate("(b) => [b.offsetWidth, b.offsetHeight]")
    # the prompt held open until the test lets it go, so that the spinner
    # can be looked at
    dismissed.evaluate("""() => { const login = window.massimo.login; const answer = login.fingerprint;
      login.fingerprint = () => new Promise((resolve) => { window.__letFingerprintGo = () => resolve(answer.call(login)); }); }""")
    button.click()
    assert wait_until(dismissed, "document.getElementById('login-way-fp').classList.contains('busy')", 3), "the fingerprint's button turns"
    spin = button.evaluate("""(b) => { const ring = getComputedStyle(b, '::after');
      return {size: [b.offsetWidth, b.offsetHeight], icon: getComputedStyle(b.querySelector('svg')).display,
              ring: [parseFloat(ring.width), parseFloat(ring.height)], content: ring.content}; }""")
    assert spin["size"] == size, f"the button keeps its size while it turns: {spin['size']}, not {size}"
    assert spin["icon"] == "none", "the spinner in the icon's place"
    assert spin["content"] != "none" and all(0 < r <= s for r, s in zip(spin["ring"], size)), f"the spinner inside the button: {spin}"
    dismissed.evaluate("() => { window.__letFingerprintGo(); }")
    assert wait_until(dismissed, "window.__fakeBridge.calls.some((c) => c[0] === 'login.fingerprint')", 3)
    assert wait_until(dismissed, "!document.getElementById('login-way-fp').classList.contains('busy')", 3)
    assert button.evaluate("(b) => getComputedStyle(b.querySelector('svg')).display") != "none", "the icon back"
    assert dismissed.evaluate("document.getElementById('login-dialog').open"), "a dismissed prompt leaves the form"


def test_server_page_first_owner_keeps_the_login(new_context, case, watch, guard):
    """In the app, the first owner's form offers the login by fingerprint
    as the sign-in does (AP MobileApp, D42-A): its switch where the phone
    can and nothing is kept, none over plain HTTP; and Cancel left of
    Create the owner, back to the app's servers (D54-C). /api/v1/me is
    stubbed as an open server without users once the page is in."""
    for plain in (False, True):
        page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": plain}}, fresh_preferences=True)
        wait_rooms(page)
        safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body='{"mode": "open", "setup": true}'))
        page.evaluate("loadMe()")
        assert wait_until(page, "!document.getElementById('setup').classList.contains('hidden')", 5), "the first owner's form shows"
        if plain:
            # the form's read of the app's status answered: the bridge answers
            # its reads in turn, so a read of the page's after it ends after it
            page.evaluate("MassimoParts.signIn.readApp()")
            assert page.locator("#setup-keep-row").is_hidden(), "plain HTTP: no switch"
        else:
            page.locator("#setup-keep-row").wait_for(state="visible")
            assert not page.locator("#setup-keep").is_checked(), "off at first"
            named_buttons(page, "the first owner's form in the app")
            cancel = page.locator("#setup-cancel")
            assert cancel.is_visible() and cancel.evaluate("(b) => b.nextElementSibling.type === 'submit'"), "Cancel left of Create the owner"
            cancel.click()
            assert connects(page, 1), "Cancel calls the app"
        page.unroute("**/api/v1/me")


APP_ENTRIES = {"en": ["This server's settings", "App settings"], "de": ["Einstellungen dieses Servers", "App-Einstellungen"]}
LANGS = ("en", "de", "fr", "it", "nl", "pl")

# ☰ inside the window, and the app's entries each on one line (counted by a Range over its label), at the case's width
MENU_FITS = """() => {
  const items = document.querySelector('#nav-menu .menu-items').getBoundingClientRect();
  const vw = document.documentElement.clientWidth;
  const wrapped = [...document.querySelectorAll('#menu-servers, #menu-server-settings, #menu-app-settings')].filter((b) => {
    const tops = new Set();
    for (const n of b.querySelectorAll('.menu-item-label')) {
      const r = document.createRange();
      r.selectNodeContents(n);
      for (const rect of r.getClientRects()) tops.add(Math.round(rect.top));
    }
    return tops.size > 1;
  }).map((b) => b.id);
  return {inside: items.left >= 0 && items.right <= vw, wrapped};
}"""


def test_server_page_menu_app_entries(new_context, case, watch, guard):
    """In the app ☰ has App settings and This server's settings before
    Select server (AP MobileApp, D73-A; Block 20), none with "…" (D96-A),
    each where the bridge has its call, each calling it with nothing of
    the page's: the bridge fills the server in; they fit ☰ at the case's
    width in the six languages; an app before contract version 5 has
    neither."""
    page = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}}, fresh_preferences=True)
    wait_rooms(page)
    page.locator("#nav-menu summary").click()
    entries = [page.locator("#menu-server-settings"), page.locator("#menu-app-settings")]
    for e in entries:
        e.wait_for(state="visible")
    assert [e.inner_text().strip() for e in entries] == APP_ENTRIES[case.lang], "named, without \"…\""
    for lang in LANGS:
        texts = page.evaluate("(l) => fetch('ui/i18n/' + l + '.json').then((r) => r.json()).then((d) => [d['app.selectServer'], d['app.serverSettings'], d['app.appSettings']])", lang)
        assert not any(x.endswith("…") for x in texts), f"no \"…\" in {lang}: {texts}"
    assert [e.locator("svg use").get_attribute("href") for e in entries] == ["#icon-cog", "#icon-sliders"], "with their icons"
    named_buttons(page, "☰ in the app")
    for lang in LANGS:
        page.evaluate(f"() => {{ setSetting('lang', {lang!r}); return changeLanguage({lang!r}).then(applyLanguage); }}")
        assert wait_until(page, f"i18n.lang === {lang!r}", 5), lang
        if page.locator("#nav-menu").get_attribute("open") is None:
            page.locator("#nav-menu summary").click()
        fits = page.evaluate(MENU_FITS)
        assert fits["inside"] and not fits["wrapped"], f"☰ fits in {lang}: {fits}"
    page.evaluate("() => { setSetting('lang', 'auto'); return changeLanguage('auto').then(applyLanguage); }")
    if page.locator("#nav-menu").get_attribute("open") is None:
        page.locator("#nav-menu summary").click()
    entries[0].click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'openServerSettings')", 3), "This server's settings calls the app"
    page.locator("#nav-menu summary").click()
    entries[1].click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'openAppSettings')", 3), "App settings calls the app"
    assert [c for c in bridge_calls(page) if c[0].startswith("open")] == [["openServerSettings"], ["openAppSettings"]], "each once, with no argument"

    # the entries are the bridge's calls, a login by fingerprint configured or not
    plain = own_page(new_context, guard, watch, app={}, more={"login": None}, fresh_preferences=True)
    wait_rooms(plain)
    plain.locator("#nav-menu summary").click()
    plain.locator("#menu-server-settings").wait_for(state="visible")
    assert plain.locator("#menu-app-settings").is_visible(), "both, without the login by fingerprint"

    older = own_page(new_context, guard, watch, app={"status": {"can": True, "user": "", "ask": "start", "plain": False}}, more={"appEntries": False}, fresh_preferences=True)
    wait_rooms(older)
    older.locator("#nav-menu summary").click()
    older.locator("#menu-servers").wait_for(state="visible")
    assert older.locator("#menu-server-settings").is_hidden() and older.locator("#menu-app-settings").is_hidden(), "an app before version 5: neither"


def test_connect_opens_what_the_address_names(new_context, case, watch, guard):
    """The app loads the connect page with #settings=<id> from a server's
    ☰ and with #app-settings (AP MobileApp, D73-A): the page opens that
    server's settings at its start, the panel taking the focus, and takes
    the fragment from the address; an id that is not the list's opens
    nothing; #app-settings opens App settings."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}}
    page = own_page(new_context, guard, watch, bridge=config)
    page.on("console", lambda m: watch.problems.append(f"console: {m.text}") if m.type == "error" else None)
    page.goto(CONNECT + "#settings=s2")
    panel = row(page, "Cabin").locator(".server-panel")
    panel.wait_for(state="visible")
    assert page.evaluate("document.activeElement.classList.contains('server-panel')"), "the panel takes the focus"
    assert page.evaluate("location.hash") == "", "the fragment taken from the address"
    assert row(page, "Home").locator(".server-panel").count() == 0
    page.goto("about:blank")  # a load of its own, not a change of the fragment
    page.goto(CONNECT + "#settings=nope")
    page.locator("#servers").wait_for(state="visible")
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert page.locator(".server-panel").count() == 0 and page.evaluate("location.hash") == "", "an id not in the list opens nothing"
    page.goto("about:blank")
    page.goto(CONNECT + "#app-settings")
    page.locator("#app-card").wait_for(state="visible")
    assert page_link(page, "app").get_attribute("aria-current") == "page", "#app-settings shows the Settings page"
    assert page.locator("#servers-body").is_hidden(), "in the place of the list"


SERVER_MORE = {"en": "About this server", "de": "Über diesen Server"}
SERVER_FACTS = {"en": ["Instance id", "Certificate fingerprint"], "de": ["Instanz-ID", "Fingerabdruck des Zertifikats"]}

SERVER_CA = {"en": "CA key fingerprint", "de": "Fingerabdruck des CA-Schlüssels"}

# the server's line and its facts inside the card, nothing past its padding
LINE_FITS = """() => {
  const card = document.getElementById('login-dialog');
  const cs = getComputedStyle(card);
  const box = card.getBoundingClientRect();
  const left = box.left + parseFloat(cs.paddingLeft) - 0.5;
  const right = box.right - parseFloat(cs.paddingRight) + 0.5;
  const out = [...document.querySelectorAll('#login-server, #login-server *')].filter((e) => {
    const r = e.getBoundingClientRect();
    return r.width && (r.left < left || r.right > right);
  }).map((e) => e.id || e.tagName);
  return {out, wide: card.scrollWidth > card.clientWidth};
}"""


# the ⓘ on the line of the address's last text, right after it: no line breaks between the two (AP MobileApp, Block 20)
INFO_BY_ADDRESS = """() => {
  const a = document.getElementById('login-server-address');
  const i = document.getElementById('login-server-more');
  const r = document.createRange();
  r.selectNodeContents(a);
  const rects = [...r.getClientRects()];
  const last = rects[rects.length - 1];
  const b = i.getBoundingClientRect();
  return b.top < last.bottom && b.bottom > last.top && b.left >= last.right - 0.5 && b.left - last.right < 12;
}"""


def test_server_page_names_its_server(new_context, case, watch, guard):
    """In the app the sign-in card names the server it signs in to (AP
    MobileApp, F31, D62-A), on a line of its own before the title (Block
    20), whose text stays the title's: the server's name and the full
    address the page was opened at, the name once where it is the
    address, with a labelled ⓘ after the address, on its line, that
    shows the instance id and the pinned fingerprint, each copied with a
    tap and by its icon, an empty one left out and the ⓘ too where both
    are, the ⓘ closed again at the next opening; the line and its facts
    fit the card at 390 px in the six languages, the ⓘ on the address's
    line; a browser shows no line."""
    address = URL.rstrip("/")
    status = {"can": True, "user": "", "ask": "start", "plain": False, "server": {"name": "Home", "url": URL, "node": NODE1, "fp": FP1}}
    page = own_page(new_context, guard, watch, app={"status": status}, bridge_token=None, fresh_preferences=True)
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    page.locator("#login-dialog[open]").wait_for()
    line = page.locator("#login-server")
    line.wait_for(state="visible")
    assert page.evaluate("document.getElementById('login-title').previousElementSibling.id") == "login-server", "a line of its own before the title"
    assert page.locator("#login-title").inner_text() == TITLES[case.lang], "the title's text as it was"
    assert page.locator("#login-server-name").inner_text() == "Home"
    assert page.locator("#login-server-address").inner_text() == address, "the full address the page was opened at"
    more = page.locator("#login-server-more")
    assert more.get_attribute("aria-label") == SERVER_MORE[case.lang] and more.get_attribute("aria-expanded") == "false", "the ⓘ, labelled"
    facts = page.locator("#login-server-facts")
    assert facts.is_hidden(), "its facts hidden until asked for"
    assert_login_card_centred(page, "the card naming its server")
    named_buttons(page, "the card naming its server")
    more.click()
    facts.wait_for(state="visible")
    assert more.get_attribute("aria-expanded") == "true"
    assert page.locator("#login-server-facts dt").all_inner_texts() == SERVER_FACTS[case.lang]
    assert page.locator("#login-server-node").inner_text() == NODE1 and page.locator("#login-server-fp").inner_text() == FP1
    for fact, value in (("#login-server-node", NODE1), ("#login-server-fp", FP1)):
        page.evaluate("navigator.clipboard.writeText('')")
        page.locator(fact).click()
        assert wait_until(page, f"navigator.clipboard.readText().then((t) => t === {value!r})", 3), f"{fact} copied with a tap"
        icon = page.locator(f"dd:has(> .copy-pair > {fact}) .copy-icon")
        assert icon.count() == 1 and icon.is_visible(), f"{fact} with its copy icon"
        page.evaluate("navigator.clipboard.writeText('')")
        icon.click()
        assert wait_until(page, f"navigator.clipboard.readText().then((t) => t === {value!r})", 3), f"{fact} copied by its icon"
    fits = page.evaluate(LINE_FITS)
    assert not fits["out"] and not fits["wide"], f"the line and its facts inside the card: {fits}"
    assert page.evaluate(INFO_BY_ADDRESS), "the ⓘ on the address's last line"
    if case.width == 390:
        page.locator("#login-menu summary").click()
        for lang, title in OTHER_TITLES.items():
            page.locator("#login-lang").select_option(lang)
            assert wait_until(page, f"document.getElementById('login-title').textContent === {title!r}", 5), f"the card in {lang}"
            fits = page.evaluate(LINE_FITS)
            assert not fits["out"] and not fits["wide"], f"the line and its facts inside the card in {lang}: {fits}"
            assert page.evaluate(INFO_BY_ADDRESS), f"the ⓘ on the address's last line in {lang}"
        page.locator("#login-lang").select_option("auto")
        assert wait_until(page, f"document.getElementById('login-title').textContent === {TITLES[case.lang]!r}", 5)
        page.keyboard.press("Escape")
    # the next opening: the ⓘ closed again
    page.evaluate("""() => new Promise((done) => { const d = document.getElementById('login-dialog');
      d.addEventListener('close', () => setTimeout(() => { askLogin(); done(); }, 0), { once: true }); d.close(); })""")
    assert wait_until(page, "document.getElementById('login-dialog').open && document.getElementById('login-server-more').getAttribute('aria-expanded') === 'false'", 5), \
        "the ⓘ closed at the next opening"
    assert facts.is_hidden()

    # named by its address: the address once; no fingerprint pinned: its fact left out
    named = own_page(new_context, guard, watch, app={"status": dict(status, server={"name": URL.split("//")[1].rstrip("/"), "url": URL, "node": NODE1, "fp": ""})}, bridge_token=None, fresh_preferences=True)
    named.locator("#login-server").wait_for(state="visible")
    assert named.locator("#login-server-name").count() == 0 and named.locator("#login-server-address").inner_text() == address, "the name once"
    named.locator("#login-server-more").click()
    assert named.locator("#login-server-facts dt").all_inner_texts() == SERVER_FACTS[case.lang][:1], "the fingerprint left out"
    # a server with a pinned CA: the fingerprint of the CA's key, named as that, in the certificate's place (AP ServerTrust)
    under = own_page(new_context, guard, watch, app={"status": dict(status, server=dict(status["server"], ca_fingerprint=CA1))}, bridge_token=None, fresh_preferences=True)
    under.locator("#login-server").wait_for(state="visible")
    under.locator("#login-server-more").click()
    assert under.locator("#login-server-facts dt").all_inner_texts() == [SERVER_FACTS[case.lang][0], SERVER_CA[case.lang]]
    assert under.locator("#login-server-ca").inner_text() == CA1 and under.locator("#login-server-fp").count() == 0, "the CA key, not the certificate"
    fits = under.evaluate(LINE_FITS)
    assert not fits["out"] and not fits["wide"], f"the line and its facts inside the card: {fits}"
    # neither known: no ⓘ
    bare = own_page(new_context, guard, watch, app={"status": dict(status, server={"name": "Home", "url": URL, "node": "", "fp": ""})}, bridge_token=None, fresh_preferences=True)
    bare.locator("#login-server").wait_for(state="visible")
    assert bare.locator("#login-server-more").count() == 0 and bare.locator("#login-server-facts").count() == 0, "no ⓘ"

    # a browser: no line, its address bar names the server
    browser = own_page(new_context, guard, watch)
    browser.goto(URL)
    browser.locator("#login-dialog[open]").wait_for()
    browser.locator("#login-title").wait_for(state="visible")
    assert browser.locator("#login-server").count() == 0, "no line in a browser"


THIS_DEVICE_KEY = {"en": "this device's key", "de": "Schlüssel dieses Geräts"}
THIS_DEVICE = {"en": "this device", "de": "dieses Gerät"}
TOKEN_ID = {"en": "id {id}", "de": "ID {id}"}
REVOKED_AT_SIGN_IN = {"en": "Key {id} is revoked already", "de": "Schlüssel {id} ist schon widerrufen"}


def test_server_page_this_devices_key(new_context, case, watch, guard):
    """My profile in the app after a password sign-in where the phone
    keeps a key of the user's (AP MobileApp, F35, F37; D65-A, D66-A,
    D67-A): that key's row says "this device's key", by login.status()'s
    key_id, the session's "this device", and every row shows its id;
    opened at #profile?key=<id> for a key the sign-in revoked, as the app
    revokes a key left before setToken answers {revoked}, the list is
    read after that revoke, so the key is not listed nor marked, and a
    toast names it. The phone's key offers no New secret, which would
    leave the phone's kept login with the old one, another key of the
    user's does (AP KeyLife, Block 5)."""
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-device-key-{case.width}-{case.lang}"})
    gone = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-left-{case.width}-{case.lang}"})
    other = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-other-key-{case.width}-{case.lang}"})
    made = []  # the sign-in's session, revoked at the end
    try:
        status = {"can": True, "user": "operator", "ask": "start", "plain": False, "key_id": key["id"]}
        page = own_page(new_context, guard, watch, app={"status": status}, bridge_token=None, more={"revokeAtSignIn": {"user": "operator", "ids": [gone["id"]], "ms": 1500}}, address=f"#profile?key={gone['id']}", fresh_preferences=True)
        order = []
        page.on("request", lambda r: order.append(r.method + " " + r.url.split("/api/v1/")[-1]) if "/users/operator/tokens" in r.url or "/me/profile/tokens" in r.url else None)
        sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)  # the test's own waits follow: the toast, the row
        row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
        row.wait_for(timeout=scaled_ms(10))
        wait_toast(page, REVOKED_AT_SIGN_IN[case.lang].format(id=gone['id']), kind="info")
        assert order and order[0] == f"DELETE users/operator/tokens/{gone['id']}", f"the list read after the sign-in's revoke: {order}"
        assert "GET me/profile/tokens" in order[1:], f"the list read through /me/profile: {order}"
        assert page.locator(f"#profile-tokens li[data-id='{gone['id']}']").count() == 0, "the key revoked is not listed"
        assert page.locator("#profile-tokens li.token-marked").count() == 0, "nor marked"
        assert page.evaluate("location.hash") == "#profile", "the key dropped from the address"
        assert "token-device-key" in (row.get_attribute("class") or "") and THIS_DEVICE_KEY[case.lang] in row.inner_text(), \
            f"the phone's key tagged: {row.inner_text()!r}"
        session = page.evaluate("state.me.token.id")
        made.append(session)
        current = page.locator(f"#profile-tokens li[data-id='{session}']")
        assert THIS_DEVICE[case.lang] in current.inner_text() and THIS_DEVICE_KEY[case.lang] not in current.inner_text(), "the session: this device"
        page.locator(f"#profile-tokens li[data-id='{other['id']}']").wait_for()
        assert row.locator(".new-secret").count() == 0, "no New secret on the phone's key"
        assert page.locator(f"#profile-tokens li[data-id='{other['id']}'] .new-secret").count() == 1, "New secret on another key"
        rows = page.evaluate("[...document.querySelectorAll('#profile-tokens li[data-id]')].map((li) => [li.dataset.id, "
                             "(li.querySelector('.token-id') || {}).textContent])")
        assert rows and all(text == TOKEN_ID[case.lang].format(id=i) for i, text in rows), f"every row its id: {rows}"
        named_buttons(page, "My profile in the app")
    finally:
        cleanup(lambda: undo("the device's key", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % key["id"])),
                lambda: undo("the key left", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % gone["id"])),
                lambda: undo("the other key", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % other["id"])),
                *[lambda tid=tid: undo("the session", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % tid)) for tid in made])


def test_server_page_revoked_at_once(new_context, case, watch, guard):
    """D103-A's case of the UI suite (AP MobileApp, F44): My profile opened
    at #profile?key=<id> for a key the sign-in revokes, the bridge's
    setToken answering {revoked: [id]} at once, before My profile reads its
    list: the toast names the key, and the key is not marked."""
    gone = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-left-at-once-{case.width}-{case.lang}"})
    made = []  # the sign-in's session, revoked at the end
    try:
        status = {"can": True, "user": "operator", "ask": "start", "plain": False}
        page = own_page(new_context, guard, watch, app={"status": status}, bridge_token=None, more={"revokeAtSignIn": {"user": "operator", "ids": [gone["id"]], "ms": 0}}, address=f"#profile?key={gone['id']}", fresh_preferences=True)
        sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)  # the test's own waits follow: the toast, the row
        wait_toast(page, REVOKED_AT_SIGN_IN[case.lang].format(id=gone['id']), kind="info", seconds=10)
        page.locator("#profile-tokens li[data-id]").first.wait_for(timeout=scaled_ms(10))
        made.append(page.evaluate("state.me.token.id"))
        assert page.locator(f"#profile-tokens li[data-id='{gone['id']}']").count() == 0, "the key revoked is not listed"
        assert page.locator("#profile-tokens li.token-marked").count() == 0, "nor marked"
    finally:
        cleanup(lambda: undo("the key left", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % gone["id"])),
                *[lambda tid=tid: undo("the session", lambda: api_call("DELETE", "api/v1/users/operator/tokens/%d" % tid)) for tid in made])


LOGIN_KEPT_KEY = {"en": "Login by fingerprint: anna, key 45", "de": "Anmeldung mit Fingerabdruck: anna, Schlüssel 45"}
LOGIN_KEPT = {"en": "Login by fingerprint: bob", "de": "Anmeldung mit Fingerabdruck: bob"}


def test_connect_login_key_id(new_context, case, watch, guard):
    """A server's settings name the kept login's key by its id whenever
    the app knows it (login_key, the bridge's version 5; AP MobileApp,
    D66-A), and not where it does not."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", login_key=45), server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob")],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    assert panel.locator(".server-login-kept").inner_text().startswith(LOGIN_KEPT_KEY[case.lang]), panel.locator(".server-login-kept").inner_text()
    close_settings(row(page, "Home"))
    panel = settings_of(page, "Cabin", "login")
    text = panel.locator(".server-login-kept").inner_text()
    assert text.startswith(LOGIN_KEPT[case.lang]) and "45" not in text, f"no id it does not know: {text!r}"


def test_connect_login_binding(new_context, case, watch, guard):
    """The Login section says whether the kept login is bound to the phone
    (AP MobileApp v1.7, Block 22; the bridge's version 8): "Bound to this
    phone" where it is; "Kept before binding: the next sign-in binds it"
    where it is not and the server can bind (healthz's key_proof, the
    probe's); "This server cannot bind the login" where it is not and the
    server cannot; nothing of it where no login is kept or the server does
    not answer, which would tell nothing. A server whose clock the phone's
    time for it is off from, as the app says (clock_off), shows the offset
    with its sign: ahead, or behind."""
    bound = server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", login_key=45)
    bound["login_bound"] = True
    bound["clock_off"] = 42  # the app's word: the phone's time for the server is ahead
    unbound = server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob", login_key=46)
    unbound["login_bound"] = False
    old = server("s3", "Barn", NODE4, lan=BARN_LAN, login="carla", login_key=47)
    old["login_bound"] = False
    old["clock_off"] = -7  # and behind
    off = server("s4", "Shed", NODE5, lan=SHED_LAN, login="dora", login_key=48)
    off["login_bound"] = False
    plain = server("s5", "Attic", NODE6, lan=ATTIC_LAN)
    config = {"servers": [bound, unbound, old, off, plain],
              "answers": {HOME_LAN: {"node": NODE1, "key_proof": True}, CABIN_LAN: {"node": NODE2, "key_proof": True}, BARN_LAN: {"node": NODE4},
                          ATTIC_LAN: {"node": NODE6, "key_proof": True}}}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    for name in ("Home", "Cabin", "Barn", "Attic"):
        wait_state(page, name, st["lan"])
    wait_state(page, "Shed", st["offline"])

    def lines(name):
        panel = settings_of(page, name, "login")
        got = {c: panel.locator("." + c).count() for c in ("server-login-bound", "server-login-unbound", "server-login-bind-old")}
        text = {c: panel.locator("." + c).inner_text() for c, n in got.items() if n}
        close_settings(row(page, name))
        return text

    assert lines("Home") == {"server-login-bound": page_text(page, "connect.loginBound")}
    assert lines("Cabin") == {"server-login-unbound": page_text(page, "connect.loginUnbound")}
    assert lines("Barn") == {"server-login-bind-old": page_text(page, "connect.bindOld")}
    assert lines("Shed") == {}, "a server that does not answer: nothing known of what it can bind"
    assert lines("Attic") == {}, "no login kept: no line"

    # the phone's time for the server off by what the app says (the bridge's clock_off): its sign says ahead or behind
    panel = settings_of(page, "Home", "login")
    ahead = page_text(page, "connect.clockOff", offset=42, how=page_text(page, "connect.clockAhead"))
    assert panel.locator(".server-clock-off").inner_text() == ahead, panel.locator(".server-clock-off").inner_text()
    close_settings(row(page, "Home"))
    panel = settings_of(page, "Barn", "login")
    behind = page_text(page, "connect.clockOff", offset=7, how=page_text(page, "connect.clockBehind"))
    assert panel.locator(".server-clock-off").inner_text() == behind, panel.locator(".server-clock-off").inner_text()
    named_buttons(page, "a server's settings with the binding")
    assert_axe(page, "a server's settings with the binding")


# --- the list (AP MobileApp, Block 19) ---------------------------------

APP_VERSION = "0.18.0-alpha.1+3.gfb15396"
# the ☰'s entries in order, by id, with the rules between them
MENU_ORDER = ["menu-version", "menu-version-sep", "menu-sign-out-all", "menu-forget-all", "menu-exit"]
MENU_SHOWN = """() => [...document.querySelectorAll('#servers-menu .menu-items > *')].map((e) => e.id || (e.classList.contains('menu-version') ? 'menu-version' : ''))"""
MENU_LABELS = {"en": {"menu-exit": "Exit"}, "de": {"menu-exit": "Beenden"}}
# the list's page links (AP AppPages v1.1, Block 11) inside the Servers card's head, ↻ beside them, none cut: each
# label whole on the page shown, the row not wider than its place
PAGE_LINKS_FIT = """() => {
  const row = document.getElementById('page-links');
  const head = document.querySelector('#servers > .tile-head').getBoundingClientRect();
  const nav = row.querySelector('.page-switch').getBoundingClientRect();
  const label = row.querySelector('.page-link.current .page-link-label');
  const probe = document.getElementById('probe-btn').getBoundingClientRect();
  return {inside: nav.left >= head.left - 0.5 && nav.right <= head.right + 0.5, cut: label.scrollWidth > label.clientWidth + 0.5,
    over: probe.width > 0 && nav.right > probe.left + 0.5, links: row.querySelectorAll('.page-link').length};
}"""
# the open ☰'s list inside the window, nothing of it cut or out of it, and
# the short entry (Exit) on one line, at the case's width
LIST_MENU_FITS = """() => {
  const list = document.querySelector('#servers-menu .menu-items');
  const items = list.getBoundingClientRect();
  const vw = document.documentElement.clientWidth;
  const out = [...list.querySelectorAll('*')].filter((e) => { const r = e.getBoundingClientRect();
    return r.width && (r.left < items.left - 0.5 || r.right > items.right + 0.5); }).map((e) => e.id || e.className.baseVal || e.className);
  const wrapped = [...document.querySelectorAll('#menu-exit > span')].filter((n) => {
    const r = document.createRange();
    r.selectNodeContents(n);
    return new Set([...r.getClientRects()].map((x) => Math.round(x.top))).size > 1;
  }).map((n) => n.parentElement.id);
  return {inside: items.left >= 0 && items.right <= vw && list.scrollWidth <= list.clientWidth, out, wrapped};
}"""


def test_connect_list_menu(new_context, case, watch, guard):
    """The list's ☰ in the header at the logo's right, where a server's page
    has its ☰ (AP MobileApp, D90-A): the app's version first, Massimo's mark
    and the build's version with its copy icon, then a rule, Sign out of
    all, Forget all stored credentials where a login is kept and Exit, and
    neither Add server nor App settings, which are page links (AP AppPages
    v1.1, Block 11); the Servers card's head holds the three links and ↻,
    at 390 px in the six languages without a label cut. A tap on the version copies it whole and closes ☰, the focus
    back on it; Exit calls the app (D91-A); the list fits the window at the
    case's width, each entry on one line, at 390 px in the six languages.
    An app before contract version 7 has neither the version nor Exit."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}}, "appVersion": APP_VERSION}
    page = open_connect(new_context, guard, watch, config)
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    wait_state(page, "Home", STATE[case.lang]["lan"])
    menu = page.locator("#servers-menu")
    assert page.evaluate("document.getElementById('servers-menu').closest('header.connect-top') !== null"), "☰ in the header"
    assert page.evaluate("document.getElementById('list-menu').previousElementSibling.classList.contains('brand')"), "at the logo's right"
    m = page.evaluate("""() => { const b = document.querySelector('.connect-top .brand').getBoundingClientRect();
      const s = document.querySelector('#servers-menu > summary').getBoundingClientRect(); const h = document.querySelector('.connect-top').getBoundingClientRect();
      return {right: s.left >= b.right, end: Math.abs(h.right - s.right) < 2}; }""")
    assert m["right"] and m["end"], f"right of the logo, at the header's end: {m}"
    head = page.locator("#servers .tile-head")
    assert head.locator("button:not(.page-link)").count() == 1 and head.locator("#probe-btn").count() == 1 and head.locator("details").count() == 0, "↻ alone beside the links in the card's head"
    assert head.locator(".page-link").count() == 3, "Servers, Add server and Settings"
    fits = page.evaluate(PAGE_LINKS_FIT)
    assert fits["inside"] and not fits["cut"] and not fits["over"] and fits["links"] == 3, f"the links fit the head at {case.width} px: {fits}"
    assert wait_until(page, "!!document.getElementById('menu-version')", 3), "the version row, the bridge giving it"
    page.locator("#servers-menu > summary").click()
    page.locator("#menu-sign-out-all").wait_for(state="visible")
    assert page.evaluate(MENU_SHOWN) == MENU_ORDER, f"the entries in order: {page.evaluate(MENU_SHOWN)}"
    for entry, label in MENU_LABELS[case.lang].items():
        assert page.locator(f"#{entry}").inner_text().strip() == label, f"{entry}: {page.locator(f'#{entry}').inner_text()!r}"
    row_ = page.locator("#servers-menu .menu-version")
    assert row_.locator("[data-brand] svg").count() == 2, "Massimo's mark before the version"
    assert page.locator("#menu-version").inner_text() == APP_VERSION, "the build's version, whole"
    assert row_.locator(".copy-icon").count() == 1 and page_text(page, "connect.version", version=APP_VERSION) in (row_.locator(".copy-icon").get_attribute("aria-label") or ""), \
        "its copy icon, named"
    named_buttons(page, "the list's ☰")
    assert_axe(page, "the list's ☰")
    fits = page.evaluate(LIST_MENU_FITS)
    assert fits["inside"] and not fits["out"] and not fits["wrapped"], f"☰ fits at {case.width} px: {fits}"
    if case.width == 390:
        for lang in LANGUAGES:
            page.evaluate("async (l) => { await setLanguage(l); applyI18n(document); renderMenu(); }", lang)
            fits = page.evaluate(LIST_MENU_FITS)
            assert fits["inside"] and not fits["out"] and not fits["wrapped"], f"☰ fits in {lang}: {fits}"
            for view in ("servers", "add", "app"):
                page.evaluate("(v) => showPage(v)", view)
                fits = page.evaluate(PAGE_LINKS_FIT)
                assert fits["inside"] and not fits["cut"] and not fits["over"], f"the links fit in {lang}, {view} shown: {fits}"
            page.evaluate("() => showPage(null)")
        page.evaluate("async () => { await setLanguage('auto'); applyI18n(document); renderMenu(); }")

    # the version: a tap copies it whole and closes ☰, the focus back on it, "Copied" at the window's foot, not over
    # the row, which goes with ☰ (AP MobileApp, D115-D)
    done = page_text(page, "copy.done")
    page.evaluate("navigator.clipboard.writeText('')")
    with held_timers(page, "copied"):
        page.locator("#menu-version").click()
        assert wait_until(page, f"navigator.clipboard.readText().then((t) => t === {APP_VERSION!r})", 3), "the version copied, whole"
        assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "☰ closed"
        assert page.evaluate("document.activeElement === document.querySelector('#servers-menu > summary')"), "the focus back on ☰"
        where = wait_bubble_foot(page, done)
        assert where == "foot", f"Copied at the window's foot once ☰ closed: {where}"
    # by its copy icon too
    page.evaluate("navigator.clipboard.writeText('')")
    page.locator("#servers-menu > summary").click()
    with held_timers(page, "copied"):
        row_.locator(".copy-icon").click()
        assert wait_until(page, f"navigator.clipboard.readText().then((t) => t === {APP_VERSION!r})", 3), "the icon copies it"
        assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "and closes ☰"
        where = wait_bubble_foot(page, done)
        assert where == "foot", f"the icon's Copied at the window's foot too: {where}"

    # Exit: the app's call
    page.locator("#servers-menu > summary").click()
    page.locator("#menu-exit").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'exit')", 3), "Exit calls the app"
    assert bridge_calls(page, "exit") == [["exit"]]

    # an app before contract version 7: neither the version nor Exit
    older = open_connect(new_context, guard, watch, dict(config, contract=6))
    wait_state(older, "Home", STATE[case.lang]["lan"])
    older.locator("#servers-menu > summary").click()
    older.locator("#servers-menu[open]").wait_for()
    shown = older.evaluate(MENU_SHOWN)
    assert "menu-version" not in shown and "menu-exit" not in shown and "about" not in [c[0] for c in bridge_calls(older)], f"no version, no Exit: {shown}"
    assert page_link(older, "app").count() == 1, "the Settings link stays, the app having settings from contract version 5"

    # no server and an app before contract version 7: nothing for the ☰ to hold, so it draws no button
    empty = open_connect(new_context, guard, watch, {"servers": [], "contract": 6})
    # the list read and the page drawn: an empty list opens at Add server
    assert wait_until(empty, "conn.menu !== null && !document.getElementById('add').classList.contains('hidden')", 5), "the list read and the page drawn"
    assert empty.locator("#servers-menu, .connect-top summary").count() == 0, "an empty ☰ has no button"


def test_connect_width(new_context, case, watch, guard):
    """The cards take the page's full width, up to a server's page's 1100 px
    (AP MobileApp, D92-A): wider than the 640 px before at 1100, the whole
    page's width at 390, without a scroll to the side."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    m = page.evaluate("""() => { const main = document.querySelector('.connect-main').getBoundingClientRect();
      const card = document.getElementById('servers').getBoundingClientRect(); const body = getComputedStyle(document.body);
      const inner = document.body.clientWidth - parseFloat(body.paddingLeft) - parseFloat(body.paddingRight);
      return {main: main.width, card: card.width, inner, side: document.documentElement.scrollWidth > document.documentElement.clientWidth}; }""")
    assert abs(m["card"] - m["inner"]) < 1 and abs(m["main"] - m["inner"]) < 1, f"the cards at the page's width: {m}"
    if case.width == 1100:
        assert m["card"] > 640, f"wider than 640 px: {m}"
    assert not m["side"], f"no scroll to the side: {m}"


def test_connect_order(new_context, case, watch, guard):
    """The servers in the order of the names shown (AP MobileApp, D95-A), in
    the collation of the page's language, case and accents ignored and
    numbers by their value, a server without a name by its address; one
    renamed takes its place; the order the app keeps them in stays."""
    config = {"servers": [server("s1", "server 10", NODE1, lan=HOME_LAN), server("s2", "Zeta", NODE2, lan=CABIN_LAN),
                          server("s3", "Ärzte", NODE3, lan=BARN_LAN), server("s4", "server 9", NODE4, lan=SHED_LAN),
                          server("s5", "alpha", NODE5, lan=ATTIC_LAN), server("s6", "", NODE6, lan="http://192.168.1.90:8099/")],
              "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "server 10", STATE[case.lang]["lan"])
    names = lambda: page.evaluate("[...document.querySelectorAll('#server-list .server-name')].map((e) => e.textContent)")  # noqa: E731
    assert names() == ["192.168.1.90:8099", "alpha", "Ärzte", "server 9", "server 10", "Zeta"], f"by the names shown: {names()}"
    panel = settings_of(page, "Zeta")
    panel.locator("input").first.fill("Aaron")
    panel.locator("button[type=submit]").click()
    panel.wait_for(state="detached")
    assert wait_until(page, "[...document.querySelectorAll('#server-list .server-name')].map((e) => e.textContent).join('|') === "
                            "'192.168.1.90:8099|Aaron|alpha|Ärzte|server 9|server 10'", 3), f"renamed, in its place: {names()}"
    assert page.evaluate("window.__fakeBridge.servers.map((s) => s.id)") == ["s1", "s2", "s3", "s4", "s5", "s6"], "the app's order as it was"


def back_open(page, want=True):
    """Waits until the page has told the app that something is open (the
    fake bridge's backOpen), or that nothing is."""
    assert wait_until(page, f"window.__fakeBridge.backOpen === {'true' if want else 'false'}", 3), \
        f"the page tells the app that {'something' if want else 'nothing'} is open"


def press_back(page):
    """Presses the phone's Back as the app does (the fake bridge's back()):
    the event back goes to the page where it said something is open, else
    the app is left; returns whether the page was sent the event."""
    return page.evaluate("window.__fakeBridge.back()")


def pressed_back(page):
    """press_back, asserting that the page was sent the event."""
    assert press_back(page), "the app's Back goes to the page: it said something is open"


DISCARD = {"en": "Discard", "de": "Verwerfen"}
STAY = {"en": "Stay", "de": "Bleiben"}


def test_connect_back(new_context, case, watch, guard):
    """Back on the list (AP MobileApp, Block 19; D93-A; AP AppPages v1.1,
    Block 3; MobileApp.D187-A): the page keeps no history entry, and tells
    the app through the bridge, ahead of Back, whether anything is open;
    the app's Back (the fake bridge's back()) then sends the event back,
    which closes the top layer: the open menu, then a page other than the
    first, which Back shows instead (Block 11), else a server's
    settings: ☰, a server's settings, the Add server page, the Settings
    page; a box opened through the handle first, the page under it staying
    (D3-A), a held one
    staying (D13-A), the focus given back as Escape gives it; settings whose
    fields differ from what is kept ask once, in place of Cancel and Save,
    the focus on the question, Stay keeping them, Discard closing them; the
    fingerprint sheet over the Add card closes first, as its Cancel does,
    nothing added; with nothing open Back leaves the app; a panel closed by
    other means, the settings of a server removed among them, tells it."""
    selfsigned = "https://192.168.1.14:8443/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}, selfsigned: moved_elsewhere(NODE3, FP2)}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    start = page.evaluate("history.length")
    back_open(page, False)
    assert not press_back(page) and page.evaluate("window.__fakeBridge.left") == 1, "nothing open: Back leaves the app"

    # ☰, then Back: closed, the focus on its summary
    page.locator("#servers-menu > summary").click()
    back_open(page)
    pressed_back(page)
    assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "Back closes ☰"
    assert page.evaluate("document.activeElement === document.querySelector('#servers-menu > summary')"), "the focus on ☰"
    back_open(page, False)

    # a server's settings, then ☰ over them: Back closes ☰ first, then the settings
    panel = settings_of(page, "Home")
    back_open(page)
    page.locator("#servers-menu > summary").click()
    page.locator("#servers-menu[open]").wait_for()
    pressed_back(page)
    assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "☰ first"
    assert panel.is_visible(), "the settings stay"
    back_open(page)
    pressed_back(page)
    panel.wait_for(state="detached")
    assert page.evaluate("document.activeElement === document.querySelector(\".server-row[data-id='s1'] .server-menu-btn\")"), "the focus on the server's ⋯"
    back_open(page, False)

    # settings with changes: asked once, Stay, Back again, Discard; the page tells something is open all the while
    panel = settings_of(page, "Home")
    panel.locator("input").first.fill("Home sweet")
    pressed_back(page)
    question = page.locator(".float.confirm-box")
    question.wait_for(state="visible")
    assert wait_until(page, "document.activeElement.classList.contains('confirm-no')", 3), "the focus on Stay"
    assert page_text(page, "connect.discardQuestion", name="Home") in question.inner_text()
    assert question.locator(".confirm-yes").inner_text() == DISCARD[case.lang] and question.locator(".confirm-no").inner_text() == STAY[case.lang]
    assert panel.locator("button[type=submit]").count() == 1, "asked under the ✕, Cancel and Save stay"
    assert page.evaluate("window.__fakeBridge.backOpen"), "open while it asks: a second Back does not leave the app"
    named_buttons(page, "the question of settings with changes")
    assert_axe(page, "the question of settings with changes")
    page.locator("#probe-btn").focus()
    pressed_back(page)
    question.wait_for(state="detached")  # a second Back is the question's Stay
    assert panel.is_visible(), "the settings stay"
    assert panel.locator("input").first.input_value() == "Home sweet", "Stay keeps what is typed"
    back_open(page)
    pressed_back(page)
    question.wait_for(state="visible")
    question.locator(".confirm-yes").click()
    panel.wait_for(state="detached")
    assert bridge_calls(page, "save") == [], "Discard saves nothing"
    back_open(page, False)

    # the Add card and App settings
    open_add(page)
    back_open(page)
    pressed_back(page)
    page.locator("#add").wait_for(state="hidden")
    assert page_link(page, "servers").get_attribute("aria-current") == "page" and page.locator("#servers-body").is_visible(), "Back shows Servers"
    back_open(page, False)
    # the fingerprint sheet over the Add card: Back closes the sheet alone, as its Cancel does
    open_add(page)
    page.locator("#add-address").fill(selfsigned)
    page.locator("#add-form button[type=submit]").click()
    page.locator("#fp-dialog").wait_for(state="visible")
    back_open(page)
    pressed_back(page)
    assert wait_until(page, "!document.getElementById('fp-dialog').open", 3), "Back closes the sheet"
    wait_toast(page, page_text(page, "connect.movedNotAdded"), bad=True)
    assert page.locator("#add").is_visible(), "the Add card stays"
    back_open(page)
    assert bridge_calls(page, "save") == [] and bridge_calls(page, "trust") == [], "nothing added"
    pressed_back(page)
    page.locator("#add").wait_for(state="hidden")
    back_open(page, False)
    close_toasts(page)

    # App settings with the ☰ over them: Back, Back, both closed, a third Back leaves the app
    open_page(page, "app")
    back_open(page)
    assert page.evaluate("location.hash") == "#app-settings"
    page.locator("#servers-menu > summary").click()
    page.locator("#servers-menu[open]").wait_for()
    pressed_back(page)
    assert wait_until(page, "!document.getElementById('servers-menu').open", 3), "☰ closed by the first Back"
    assert page.locator("#app-card").is_visible(), "App settings stay"
    back_open(page)
    pressed_back(page)
    page.locator("#app-card").wait_for(state="hidden")
    assert page.evaluate("location.hash") == "", "App settings' fragment gone with them"
    assert page.locator("#servers-body").is_visible(), "Servers shown"
    assert wait_until(page, "document.activeElement === document.querySelector('#page-links .page-link[data-view=servers]')", 3), "the focus on the Servers link after Back from Settings"
    back_open(page, False)
    left = page.evaluate("window.__fakeBridge.left")
    assert not press_back(page) and page.evaluate("window.__fakeBridge.left") == left + 1, "a third Back leaves the app"

    # a box asked through the handle closes alone, the panel under it staying; the focus goes back as Escape gives it
    open_page(page, "app")
    box = page.locator(".float.confirm-box")
    page.locator("#app-appearance").focus()
    page.evaluate(ASK_THROUGH_HANDLE, ["#app-appearance", "warning"])
    box.wait_for()
    assert wait_until(page, "document.activeElement === document.querySelector('.float.confirm-box .confirm-yes')", 3), "the action has the focus"
    assert page.evaluate("MassimoParts.open()") == 1 and page.evaluate("window.__fakeBridge.backOpen"), "the box counts"
    pressed_back(page)
    box.wait_for(state="detached")
    assert page.locator("#app-card").is_visible(), "the panel under the box stays"
    assert page.evaluate("window.__answers") == ["warning no"], "the box's no is told"
    assert page.evaluate("document.activeElement === document.querySelector('#app-appearance')"), "the focus on the control, as Escape gives it"
    back_open(page)
    # a held box (its Yes being sent) stays, and Back does not leave the app
    left = page.evaluate("window.__fakeBridge.left")
    page.evaluate("window.__answers = []")
    page.evaluate(ASK_THROUGH_HANDLE, ["#app-appearance", "warning"])
    box.wait_for()
    page.keyboard.press("Enter")
    assert wait_until(page, "window.__answers.join() === 'warning yes'", 3), "its Yes is sent"
    pressed_back(page)
    frames(page)
    assert box.count() == 1 and page.locator("#app-card").is_visible(), "a held box stays, and the panel under it"
    pressed_back(page)
    assert page.evaluate("window.__fakeBridge.left") == left, "the app stays while the box is held"
    page.evaluate("window.__sent()")
    box.wait_for(state="detached")
    pressed_back(page)
    page.locator("#app-card").wait_for(state="hidden")
    back_open(page, False)

    # closed by other means: the page tells it
    panel = settings_of(page, "Cabin")
    back_open(page)
    close_settings(row(page, "Cabin"))
    panel.wait_for(state="detached")
    back_open(page, False)
    assert row(page, "Home").count() == 1 and page.evaluate("location.pathname").endswith("/ui/connect.html"), "the list stays"
    # the settings of a server removed: told, Back leaves
    panel = settings_of(page, "Cabin")
    back_open(page)
    remove_via_menu(panel)
    ask_yes(page)
    row(page, "Cabin").wait_for(state="detached")
    back_open(page, False)
    assert page.evaluate("conn.panels") == [], "no panel left open"
    assert page.evaluate("history.length") == start, "the page kept no history entry"


def test_connect_back_before_contract_10(new_context, case, watch, guard):
    """An app before contract version 10 has no backOpen: the page tells it
    nothing, opens and closes its menu and panels all the same, and a page
    error would fail the case."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    older = open_connect(new_context, guard, watch, dict(config, contract=9))
    wait_state(older, "Home", STATE[case.lang]["lan"])
    assert older.evaluate("typeof window.massimo.backOpen") == "undefined" and older.evaluate("window.massimo.version") == 9, "a bridge of version 9"
    older.locator("#servers-menu > summary").click()
    older.locator("#servers-menu[open]").wait_for()
    older.locator("#servers-menu > summary").click()
    older.locator("#servers-menu[open]").wait_for(state="detached")
    panel = settings_of(older, "Home")
    assert bridge_calls(older, "backOpen") == [], "nothing told"
    close_settings(row(older, "Home"))
    panel.wait_for(state="detached")
    assert not press_back(older), "no Back reaches the page"
    now = open_connect(new_context, guard, watch, config)
    wait_state(now, "Home", STATE[case.lang]["lan"])
    assert now.evaluate("window.massimo.version") >= 10, "the app's own number, version 10 among it"


STORE_LOGIN = {"en": "Store login", "de": "Anmeldung speichern"}


def test_connect_store_login(new_context, case, watch, guard):
    """Store login in a server's settings (AP MobileApp, Block 19), where the
    app holds a session there and keeps no login: it calls the app's keep
    with the address the probe found, the list read again names the login
    kept and its key, and the toast says it is kept; a prompt not passed
    says nothing is kept; it is off while the server does not answer, and
    at an address of plain HTTP, the home network's included (no key is
    made there, its title saying to use an https:// address), and on a phone
    without a strong biometric enrolled (about's can), its title saying
    why; there is none without a session, with a login kept, or in an app
    before contract version 7."""
    plain = "http://203.0.113.7:8099/"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_TLS, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob", login="bob"),
                          server("s3", "Office", NODE3, remote=OFFICE_REMOTE, session="carla"), server("s4", "Barn", NODE4, lan=BARN_LAN),
                          server("s5", "Shed", NODE5, lan=SHED_TLS, session="dora"), server("s6", "Attic", NODE6, remote=plain, session="eve"),
                          server("s7", "Loft", NODE7, lan=ATTIC_LAN, session="gus")],
              "answers": {HOME_TLS: {"node": NODE1, "fingerprint": FP1}, CABIN_LAN: {"node": NODE2}, BARN_LAN: {"node": NODE4},
                          SHED_TLS: {"node": NODE5, "fingerprint": FP2}, plain: {"node": NODE6}, ATTIC_LAN: {"node": NODE7}},
              "keys": {"s1": {"user": "anna", "id": 61}}, "storeLogin": [True, False]}
    page = open_connect(new_context, guard, watch, config)
    st = STATE[case.lang]
    for name in ("Home", "Cabin", "Barn", "Shed", "Attic", "Loft"):
        wait_state(page, name, st["lan"] if name != "Attic" else st["remote"])
    wait_state(page, "Office", st["offline"])

    panel = settings_of(page, "Home", "login")
    store = panel.locator(".server-store-login")
    assert store.inner_text() == STORE_LOGIN[case.lang] and not store.is_disabled(), "Store login where a session is held and no login kept"
    assert store.get_attribute("title") == page_text(page, "connect.storeLoginTitle"), "its title says what it does"
    named_buttons(page, "a server's settings with Store login")
    assert_axe(page, "a server's settings with Store login")
    store.click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'keep')", 3)
    assert bridge_calls(page, "keep") == [["keep", "s1", HOME_TLS]], "at the address the probe found"
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    kept = panel.locator(".server-login-kept")
    kept.wait_for(state="visible")
    assert kept.inner_text().startswith(page_text(page, "connect.loginKeptKey", name="anna", id=61)), f"the login kept, its key named: {kept.inner_text()!r}"
    assert panel.locator(".server-store-login").count() == 0 and row_item(row(page, "Home"), "forget").is_visible(), "no Store login now, and Forget login… in the ⋯"
    page.keyboard.press("Escape")
    close_settings(row(page, "Home"))
    close_toasts(page)

    # a prompt not passed: nothing kept, said so
    panel = settings_of(page, "Shed", "login")
    panel.locator(".server-store-login").click()
    wait_toast(page, page_text(page, "login.keepFailed"), bad=True)
    assert panel.locator(".server-store-login").is_visible() and panel.locator(".server-login-kept").count() == 0, "nothing kept"
    close_settings(row(page, "Shed"))
    close_toasts(page)

    for name, why in (("Office", "connect.keyLeftShowOff"), ("Attic", "login.fingerprintPlain"), ("Loft", "login.fingerprintPlain")):
        panel = settings_of(page, name, "login")
        store = panel.locator(".server-store-login")
        assert store.is_disabled() and store.get_attribute("title") == page_text(page, why), f"{name}: off, saying why: {store.get_attribute('title')!r}"
        close_settings(row(page, name))
    assert not [c for c in bridge_calls(page, "keep") if c[1] in ("s3", "s6", "s7")], "no key asked for over http:// or where nothing answers"
    for name in ("Cabin", "Barn"):
        panel = settings_of(page, name)
        assert panel.locator(".server-store-login").count() == 0, f"{name}: no Store login"
        close_settings(row(page, name))

    older = open_connect(new_context, guard, watch, dict(config, contract=6))
    wait_state(older, "Home", st["lan"])
    assert settings_of(older, "Home").locator(".server-store-login").count() == 0, "an app before version 7: none"

    # a phone without a strong biometric enrolled: off, its title saying so
    weak = open_connect(new_context, guard, watch, dict(config, canStrong=False))
    wait_state(weak, "Home", st["lan"])
    store = settings_of(weak, "Home", "login").locator(".server-store-login")
    assert wait_until(weak, "document.querySelector('.server-store-login').disabled", 3), "off without a strong biometric"
    assert store.get_attribute("title") == page_text(weak, "connect.storeLoginNoBiometric"), store.get_attribute("title")


def test_connect_store_login_asks_the_password(new_context, case, watch, guard):
    """Store login where the server asks for the password first (403
    password_needed, AP KeyLife v1.3 D30-A; AP MobileApp D162-A): the page
    asks for it in its dialog, as a server's page does; Cancel keeps
    nothing and says the refusal in plain words in the settings, never the
    server's text; a wrong password stays in the field, masked and selected,
    and the right one is typed over it in the same dialog; the password
    given, the page makes its proof by OPAQUE
    against the real server through the bridge's proofStart and
    proofFinish, no request carrying the password, and keeps again with
    the proof, once, and the login is kept. A provider's sign-in, which
    the dialog cannot answer at once, keeps nothing, said so. The
    dialog has its eye where the server's /healthz says so
    (password_reveal; AP AppPages v1.4, Block 18), taken from the
    address the password goes to: on, it shows and reveals the password;
    off, or not probed, none; and where the two addresses answer
    differently, the one used counts."""
    user = "operator"
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_TLS, session=user)], "answers": {HOME_TLS: {"node": NODE1, "fingerprint": FP1, "password_reveal": True}},
              "keys": {"s1": {"user": user, "id": 62}}, "storeLogin": [{"asked": {"user": user, "way": "password"}}]}
    page = open_connect(new_context, guard, watch, config)
    bodies = []
    page.on("request", lambda r: bodies.append(r.post_data or ""))
    wait_state(page, "Home", STATE[case.lang]["lan"])
    ask = page.locator("dialog.password-ask")

    # Cancel: nothing kept, the refusal in plain words
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-store-login").click()
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    assert ask.locator(".password-ask-text").inner_text() == page_text(page, "passwordAsk.text", user=user), "its words name the user"
    assert ask.locator("button[type=submit]").is_disabled(), "Confirm off while the field is empty"
    named_buttons(page, "the password asked in its dialog")
    assert_axe(page, "the password asked in its dialog")
    # the eye, where the server's /healthz says so: it shows the password and hides it again
    eye = eye_of(page, "password-ask-input")
    assert eye.count() == 1, "the eye, the server's setting being on"
    page.locator("#password-ask-input").fill("typed-here")
    eye.click()
    assert page.locator("#password-ask-input").get_attribute("type") == "text", "the eye shows the password"
    eye.click()
    assert page.locator("#password-ask-input").get_attribute("type") == "password", "and hides it again"
    ask.locator("button.form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 3), "Cancel closes it"
    line = panel.locator(".server-login .server-msg")
    said = page_text(page, "connect.storeLoginAsked", user=user)
    assert wait_until(page, f"document.querySelector('.server-login .server-msg').textContent === {json.dumps(said)}", 3), \
        f"the refusal in plain words: {line.inner_text()!r}"
    assert bridge_calls(page, "keep") == [["keep", "s1", HOME_TLS]] and not bridge_calls(page, "proofStart"), "asked once, no proof made"
    assert panel.locator(".server-login-kept").count() == 0 and panel.locator(".server-store-login").is_visible(), "nothing kept"
    assert line.locator(".result-x").is_visible() and "bad" in (line.get_attribute("class") or ""), "the refusal is red and has a ×"
    line.locator(".result-x").click()
    line.wait_for(state="hidden")

    # a wrong password: said in the dialog, which keeps it in the field, masked and selected (AP AppPages v1.4, Block 16), with the
    # eye; the right one typed over it in the same dialog, a second proof within the one ask
    watch.expected += [("/api/v1/login/finish", 401)]
    panel.locator(".server-store-login").click()
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    page.locator("#password-ask-input").fill("not-the-password")
    ask.locator("button[type=submit]").click()
    assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-error').textContent !== ''", 5), "the wrong password said"
    assert page.evaluate(ASK_OPEN), "the dialog stays"
    assert_password_kept(page, "not-the-password", "a wrong password")
    answer_ask(page, user, OPERATOR_PASSWORD)
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    keeps = bridge_calls(page, "keep")
    assert len(keeps) == 3 and keeps[1] == ["keep", "s1", HOME_TLS], f"asked, then kept with the proof: {keeps!r}"
    assert keeps[2][:3] == ["keep", "s1", HOME_TLS] and len(keeps[2]) == 4 and keeps[2][3], "the second keep carries the proof"
    assert bridge_calls(page, "proofStart") == [["proofStart", "s1", HOME_TLS, user]] * 2, "the proof's start at the address the probe found, the wrong one's too"
    assert bridge_calls(page, "proofFinish") == [["proofFinish", "s1", HOME_TLS]] * 2, "and its end"
    assert not any(OPERATOR_PASSWORD in b or "not-the-password" in b for b in bodies), "no request carries a password"
    kept = panel.locator(".server-login-kept")
    kept.wait_for(state="visible")
    assert kept.inner_text().startswith(page_text(page, "connect.loginKeptKey", name=user, id=62)), f"the login kept: {kept.inner_text()!r}"

    # the server's setting off: none; the address the password goes to counts alone
    def eyes(answers, servers=None):
        """Whether the dialog Store login opens has its eye, on a page whose probe found answers; the dialog is cancelled."""
        other = open_connect(new_context, guard, watch, dict(config, answers=answers, servers=servers or config["servers"]))
        wait_state(other, "Home", STATE[case.lang]["lan"] if HOME_TLS in answers else STATE[case.lang]["remote"])
        start_store_login(other, case, settings_of(other, "Home", "login"))
        other.locator("#password-ask-input").wait_for()
        has = eye_of(other, "password-ask-input").count()
        other.locator("dialog.password-ask button.form-cancel").click()
        assert wait_until(other, "!" + ASK_OPEN, 3), "Cancel closes it"
        other.close()
        return has

    mine = {"node": NODE1, "fingerprint": FP1}
    assert eyes({HOME_TLS: dict(mine, password_reveal=False)}) == 0, "off: no eye"
    both = [server("s1", "Home", NODE1, lan=HOME_TLS, remote=HOME_REMOTE, session=user)]
    assert eyes({HOME_TLS: dict(mine, password_reveal=False), HOME_REMOTE: dict(mine, password_reveal=True)}, both) == 0, \
        "the LAN address answering, the password goes there: its own value counts"
    assert eyes({HOME_REMOTE: dict(mine, password_reveal=True)}, both) == 1, "the other address alone answering: its own value, on"
    assert eyes({HOME_TLS: dict(mine, password_reveal=True), HOME_REMOTE: dict(mine, password_reveal=False)}, both) == 1, "the first address's value, on"

    # the eye follows the probe's answer of the address the password goes to alone: never another address's, never one still being asked
    def asked_eye(probe, url, what):
        """Whether the dialog askPassword opens at url has its eye, with the probe of s1 set to probe (JSON); the dialog is cancelled."""
        page.evaluate("() => { conn.probes = {...conn.probes, s1: " + probe + "}; askPassword('s1', " + json.dumps(url) + ", {user: 'operator', way: 'password'}); }")
        assert wait_until(page, ASK_OPEN, 5), f"{what}: the dialog shows"
        page.locator("#password-ask-input").wait_for()
        has = eye_of(page, "password-ask-input").count()
        page.locator("dialog.password-ask button.form-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 3), f"{what}: Cancel closes it"
        return has

    on = json.dumps({"state": "remote", "send": HOME_REMOTE, "reveal": True})
    assert asked_eye(on, HOME_REMOTE, "the address probed") == 1, "the probe's address, on: the eye"
    assert asked_eye(on, HOME_TLS, "another address") == 0, "another address of the server than the one probed: no eye"
    probing = json.dumps({"state": "probing", "was": "lan", "last": {"state": "lan", "url": HOME_TLS, "send": HOME_TLS, "reveal": True}})
    assert asked_eye(probing, HOME_TLS, "a probe running") == 0, "a server not probed now, the answer before stale: no eye"

    # a provider's sign-in: the dialog says how, and keeps nothing
    provider = open_connect(new_context, guard, watch, dict(config, storeLogin=[{"asked": {"user": user, "way": "provider"}}]))
    wait_state(provider, "Home", STATE[case.lang]["lan"])
    panel = settings_of(provider, "Home", "login")
    panel.locator(".server-store-login").click()
    assert wait_until(provider, ASK_OPEN, 5), "the dialog shows"
    ask = provider.locator("dialog.password-ask")
    assert ask.locator(".password-ask-text").inner_text() == page_text(provider, "passwordAsk.providerApp", user=user), "how to sign in again"
    assert not ask.locator("#password-ask-input").count() and not ask.locator("button[type=submit]").count(), "no password field"
    ask.locator("button.form-cancel").click()
    said = page_text(provider, "connect.storeLoginAsked", user=user)
    assert wait_until(provider, f"document.querySelector('.server-login .server-msg').textContent === {json.dumps(said)}", 3), "said so"
    assert bridge_calls(provider, "keep") == [["keep", "s1", HOME_TLS]] and not bridge_calls(provider, "proofStart"), "no proof made"


def store_config(user, held=None, way="password"):
    """The connect page's config for Store login at a server whose session
    is user's, which asks for the password first (way)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_TLS, session=user)], "answers": {HOME_TLS: {"node": NODE1, "fingerprint": FP1}},
              "keys": {"s1": {"user": user, "id": 62}}, "storeLogin": [{"asked": {"user": user, "way": way}}]}
    if held:
        config["held"] = {"s1": held}
    return config


def start_store_login(page, case, opened=None):
    """Home's Store login pressed, from its settings (opened: the panel, where they are open already); the panel."""
    panel = opened
    if panel is None:
        wait_state(page, "Home", STATE[case.lang]["lan"])
        panel = settings_of(page, "Home", "login")
    panel.locator(".server-store-login").click()
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    return panel


def test_connect_password_dialog_leaves_the_page_inert(new_context, case, watch, guard):
    """The connect page's password dialog is modal without the browser's
    top layer too (AP Dropdowns, Block 20): the page's content, one element
    (#page-root), is inert while the dialog shows, the dialog and its
    backdrop outside it, the body and the root never; the column of messages
    stands outside the root (AP UiCleanup, Block 10), so that a message
    raised meanwhile can be read and closed; Cancel gives the page back."""
    page = open_connect(new_context, guard, watch, store_config("operator"))
    start_store_login(page, case)
    got = page.evaluate("""() => {
      const root = document.getElementById('page-root');
      const d = document.querySelector('dialog.password-ask');
      const back = document.querySelector('.page-backdrop');
      return {modal: d.matches(':modal'), inert: root.inert, toast: document.getElementById('toasts').closest('[inert]') === null && !root.contains(document.getElementById('toasts')),
              outside: !root.contains(d) && !!back && !root.contains(back), body: document.body.inert, html: document.documentElement.inert};
    }""")
    assert got == {"modal": False, "inert": True, "toast": True, "outside": True, "body": False, "html": False}, f"the page behind the dialog: {got}"
    page.locator("dialog.password-ask button.form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 3), "Cancel closes it"
    assert wait_until(page, "!document.getElementById('page-root').inert", 3), "and the page is its own again"


def test_connect_store_login_asks_the_second_factor(new_context, case, watch, guard, after_pages):
    """Store login for a user with a second factor (AP AppPages v1.1,
    Block 5): the password is followed by the code's form in the same
    dialog, which the bridge's proofFinish hands the pending step for and
    proofSecond answers; a wrong code is said with its tries left, the field
    emptied, the dialog staying; a right one makes the proof and the login is
    kept, once, with it. A recovery code does as well. After three wrong
    codes the form returns from the code's step with the password in it,
    masked and selected. No request and no
    bridge call carries the password."""
    name = f"sf-store-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    secret, recovery = opaque_factor_user(new_context, guard, watch, name)
    watch.expected += [("/api/v1/login/second", 401)]
    page = open_connect(new_context, guard, watch, store_config(name))
    bodies = []
    page.on("request", lambda r: bodies.append(r.post_data or ""))
    panel = start_store_login(page, case)
    ask = page.locator("dialog.password-ask")
    page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    ask.locator("button[type=submit]").click()
    code = page.locator("#password-ask-code")
    code.wait_for()
    assert not page.locator(".second-skew").count(), "no clock note where the app noted none (skew 0)"
    assert not page.locator("#password-ask-input").count(), "the code in the password's place"
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'password-ask-code'", 5), "the focus in it"
    assert bridge_calls(page, "proofFinish") == [["proofFinish", "s1", HOME_TLS]] and not bridge_calls(page, "proofSecond"), "the step handed on, no code sent yet"
    named_buttons(page, "the code asked in the dialog")
    assert_axe(page, "the code asked in the dialog")

    # a wrong code: said with its tries left, the field emptied, the dialog stays
    code.fill(wrong_totp(secret))
    ask.locator("button[type=submit]").click()
    wrong = page_text(page, "second.wrong", tries=2)
    assert wait_until(page, f"document.querySelector('dialog.password-ask .second-error').textContent === {json.dumps(wrong)}", 5), \
        f"the tries left said: {ask.locator('.second-error').text_content()!r}"
    assert page.evaluate(ASK_OPEN) and code.input_value() == "", "the dialog stays, its field emptied"
    assert not bridge_calls(page, "keep")[1:], "nothing kept yet"

    # the right code: the proof, and the login kept with it
    code.fill(totp_code(secret, 1))
    ask.locator("button[type=submit]").click()
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    keeps = bridge_calls(page, "keep")
    assert len(keeps) == 2 and len(keeps[1]) == 4 and keeps[1][3], f"asked, then kept with the proof: {keeps!r}"
    assert [c[0] for c in bridge_calls(page)].count("proofSecond") == 2, "the wrong code and the right one sent"
    assert not any(FACTOR_PASSWORD in b for b in bodies) and not any(FACTOR_PASSWORD in str(c) for c in bridge_calls(page)), "the password is nowhere sent"
    panel.locator(".server-login-kept").wait_for(state="visible")

    # a recovery code does as well; the server's clock 2 minutes off the phone's, as the app noted it (the step's skew, AP AppPages v1.2,
    # Block 13), is noted in the dialog as a server's page notes it
    off = store_config(name)
    off["skew"] = {"s1": 120000}
    other = open_connect(new_context, guard, watch, off)
    start_store_login(other, case)
    other.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    other.locator("dialog.password-ask button[type=submit]").click()
    other.locator("#password-ask-code").wait_for()
    assert other.locator("dialog.password-ask .second-skew").inner_text() == page_text(other, "second.skew"), "the clock's note shown"
    other.locator("#password-ask-code").fill(recovery[0])
    other.locator("dialog.password-ask button[type=submit]").click()
    wait_toast(other, page_text(other, "connect.storeLoginDone", name="Home"))
    assert len(bridge_calls(other, "keep")) == 2 and bridge_calls(other, "proofSecond"), "kept with the recovery code's proof"

    # Cancel at the code: nothing kept, the refusal in plain words
    near = store_config(name)
    near["skew"] = {"s1": -20000}  # within the 30 s the note allows, whichever way
    third = open_connect(new_context, guard, watch, near)
    panel = start_store_login(third, case)
    third.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    third.locator("dialog.password-ask button[type=submit]").click()
    third.locator("#password-ask-code").wait_for()
    assert not third.locator(".second-skew").count(), "20 s is no note"
    third.locator("dialog.password-ask .second-cancel").click()
    assert wait_until(third, "!" + ASK_OPEN, 3), "Cancel closes the dialog"
    said = page_text(third, "connect.storeLoginAsked", user=name)
    assert wait_until(third, f"document.querySelector('.server-login .server-msg').textContent === {json.dumps(said)}", 3), "said in plain words"
    assert len(bridge_calls(third, "keep")) == 1 and not bridge_calls(third, "proofSecond"), "nothing kept, no code sent"

    # the steps ended by wrong codes: the form comes back from the code's step with the password in it, masked and selected (AP AppPages
    # v1.4, Block 16)
    back = open_connect(new_context, guard, watch, store_config(name))
    start_store_login(back, case)
    back.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    back.locator("dialog.password-ask button[type=submit]").click()
    for _ in range(3):
        back.locator("#password-ask-code").wait_for()
        back.locator("#password-ask-code").fill(wrong_totp(secret))
        with back.expect_response(lambda r: r.url.endswith("/api/v1/login/second") and r.status == 401):
            back.locator("dialog.password-ask button[type=submit]").click()
    back.locator("#password-ask-input").wait_for()
    assert back.evaluate(ASK_OPEN), "the dialog stays, at the password again"
    # no eye: store_config's answers give no password_reveal, which the fake bridge reads as the setting off
    assert_password_kept(back, FACTOR_PASSWORD, "back from the code's step", eye=False)


def test_connect_store_login_says_a_code_taken_is_used(new_context, case, watch, guard, after_pages):
    """AP AppPages v1.4, Block 17 (F6, D31-D): the bridge relays Store
    login's code (proofSecond) and keeps the code the server took; the
    same code sent again within its step, in a second Store login, is
    refused by the server and comes back with `used`, which the dialog
    says as used a moment ago, one try spent; a wrong code sent twice is
    said wrong both times, never used. The fake bridge stands for the
    app's TakenCodes."""
    name = f"sf-taken-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    secret, _ = opaque_factor_user(new_context, guard, watch, name)
    watch.expected += [("/api/v1/login/second", 401)]
    page = open_connect(new_context, guard, watch, store_config(name))
    start_store_login(page, case)
    ask = page.locator("dialog.password-ask")
    code = totp_code(secret, 1)  # the current code is spent by the user's upgrade (opaque_factor_user)
    page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    ask.locator("button[type=submit]").click()
    page.locator("#password-ask-code").fill(code)
    ask.locator("button[type=submit]").click()
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))

    # the dialog asked again for the same server, as a second Store login asks (askPassword of ui/src/connect/password.ts), with the code the server
    # took a moment ago
    page.evaluate("([id, url, params]) => { askPassword(id, url, params); }", ["s1", HOME_TLS, {"user": name, "way": "password"}])
    assert wait_until(page, ASK_OPEN, 5), "the password asked again"
    page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    ask.locator("button[type=submit]").click()
    field = page.locator("#password-ask-code")
    field.fill(code)
    ask.locator("button[type=submit]").click()
    used = page_text(page, "second.used", tries=2)
    assert wait_until(page, f"document.querySelector('dialog.password-ask .second-error').textContent === {json.dumps(used)}", 5), \
        f"used a moment ago, said: {ask.locator('.second-error').text_content()!r}"
    assert page.evaluate(ASK_OPEN) and field.input_value() == "", "the dialog stays, its field emptied"

    # a code the server refused is no code it took: wrong, whatever else was said before
    field.fill(wrong_totp(secret))
    ask.locator("button[type=submit]").click()
    wrong = page_text(page, "second.wrong", tries=1)
    assert wait_until(page, f"document.querySelector('dialog.password-ask .second-error').textContent === {json.dumps(wrong)}", 5), \
        f"wrong, said: {ask.locator('.second-error').text_content()!r}"


def test_connect_store_login_says_a_wrong_code_sent_twice_is_wrong(new_context, case, watch, guard, after_pages):
    """A wrong code sent twice at Store login is said wrong both times,
    never used (AP AppPages v1.4, Block 17, D31-A's line)."""
    name = f"sf-wrongtwice-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    secret, _ = opaque_factor_user(new_context, guard, watch, name)
    watch.expected += [("/api/v1/login/second", 401)]
    page = open_connect(new_context, guard, watch, store_config(name))
    start_store_login(page, case)
    ask = page.locator("dialog.password-ask")
    page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
    ask.locator("button[type=submit]").click()
    field = page.locator("#password-ask-code")
    wrong_code = wrong_totp(secret)
    for tries in (2, 1):
        field.fill(wrong_code)
        ask.locator("button[type=submit]").click()
        wrong = page_text(page, "second.wrong", tries=tries)
        assert wait_until(page, f"document.querySelector('dialog.password-ask .second-error').textContent === {json.dumps(wrong)}", 5), \
            f"wrong, said: {ask.locator('.second-error').text_content()!r}"
        assert not page.locator("dialog.password-ask .second-error", has_text=page_text(page, "second.used", tries=tries)).count()


def test_connect_store_login_shows_the_next_code_once(new_context, case, watch, guard, after_pages):
    """Store login for a user without a password (AP AppPages v1.1, Block
    5; D15-B): the dialog asks for the user's current one-time code, with
    the bridge's oneTimeCode on the session the app holds, which the page
    never sees; the next code is shown once and the login is kept once it
    is marked kept. A user without a second factor is not asked its code."""
    name = f"sf-codes-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    first = api_call("POST", "api/v1/login/code", {"user": name, "code": code_user(name)})
    held = api_call("POST", "api/v1/login/second", {"pending": first["pending"], "new_code": True})
    page = open_connect(new_context, guard, watch, store_config(name, held["token"], "code"))
    bodies = []
    page.on("request", lambda r: bodies.append(r.post_data or ""))
    start_store_login(page, case)
    ask = page.locator("dialog.password-ask")
    assert ask.locator(".password-ask-text").inner_text() == page_text(page, "passwordAsk.codeText", user=name), "its words name the user"
    assert not page.locator("#password-ask-factor").count(), "no second factor: no code of it asked"
    assert [c[:3] for c in bridge_calls(page, "secondFactor")] == [["secondFactor", "s1", HOME_TLS]], "the factor's flag read through the bridge"
    named_buttons(page, "the one-time code asked in the dialog")
    page.locator("#password-ask-one-time").fill(held["setup_code"])
    ask.locator("button[type=submit]").click()
    page.locator(".new-code-value").wait_for()
    assert page.evaluate(ASK_OPEN), "the dialog stays while the code is shown"
    assert len(bridge_calls(page, "keep")) == 1, "nothing kept before the code is kept"
    new_code_shown(page)
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    keeps = bridge_calls(page, "keep")
    assert len(keeps) == 2 and len(keeps[1]) == 4 and keeps[1][3], f"kept with the proof: {keeps!r}"
    assert not any(held["token"] in b for b in bodies) and not any(held["token"] in str(c) for c in bridge_calls(page)), "the session never reaches the page"
    assert [c[:3] for c in bridge_calls(page, "oneTimeCode")] == [["oneTimeCode", "s1", HOME_TLS]], "one call"


def test_connect_store_login_asks_both_the_one_time_code_and_the_factor(new_context, case, watch, guard, after_pages):
    """Store login for a user without a password who has a second factor
    (AP AppPages, Block 13 (D25-A)): the dialog asks the one-time code and the
    factor's code together, and the bridge's oneTimeCode sends both on the
    session the app holds, which the page never sees. The app's code signs
    in, the next one-time code is shown once and the login is kept; a
    recovery code in place of the app's code does as well."""
    name = f"sf-both-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    secret, recovery, held, now = code_factor_user(name)
    page = open_connect(new_context, guard, watch, store_config(name, held, "code"))
    bodies = []
    page.on("request", lambda r: bodies.append(r.post_data or ""))
    start_store_login(page, case)
    ask = page.locator("dialog.password-ask")
    page.locator("#password-ask-factor").wait_for()
    assert ask.locator("#password-ask-one-time").count() == 1, "both ways asked in the one dialog"
    assert [c[:3] for c in bridge_calls(page, "secondFactor")] == [["secondFactor", "s1", HOME_TLS]], "the factor's flag read through the bridge"
    named_buttons(page, "the one-time code and the factor's code asked together")
    assert_axe(page, "the one-time code and the factor's code asked together")
    page.locator("#password-ask-one-time").fill(now)
    page.locator("#password-ask-factor").fill(totp_code(secret))
    ask.locator("button[type=submit]").click()
    page.locator(".new-code-value").wait_for()
    assert len(bridge_calls(page, "keep")) == 1, "nothing kept before the code is kept"
    nxt = new_code_shown(page)
    wait_toast(page, page_text(page, "connect.storeLoginDone", name="Home"))
    calls = bridge_calls(page, "oneTimeCode")
    assert len(calls) == 1 and calls[0][:3] == ["oneTimeCode", "s1", HOME_TLS], "one call"
    keeps = bridge_calls(page, "keep")
    assert len(keeps) == 2 and len(keeps[1]) == 4 and keeps[1][3], f"kept with the proof: {keeps!r}"
    assert not any(held in b for b in bodies) and not any(held in str(c) for c in bridge_calls(page)), "the session never reaches the page"

    # a recovery code in place of the app's, with the next one-time code
    other = open_connect(new_context, guard, watch, store_config(name, held, "code"))
    start_store_login(other, case)
    other.locator("#password-ask-one-time").fill(nxt)
    other.locator("#password-ask-factor").fill(recovery[0])
    other.locator("dialog.password-ask button[type=submit]").click()
    new_code_shown(other)
    wait_toast(other, page_text(other, "connect.storeLoginDone", name="Home"))
    assert len(bridge_calls(other, "keep")) == 2, "kept"


def test_connect_back_with_the_password_dialog(new_context, case, watch, guard, after_pages):
    """Back with the password's dialog open closes it as Cancel does, the
    app staying; with a code shown once, which it holds (D13-A), it leaves
    the dialog open and the app stays, until the code is kept."""
    name = f"sf-back-{case.width}-{case.lang}"
    after_pages(lambda: remove_user(name))
    first = api_call("POST", "api/v1/login/code", {"user": name, "code": code_user(name)})
    held = api_call("POST", "api/v1/login/second", {"pending": first["pending"], "new_code": True})
    page = open_connect(new_context, guard, watch, store_config(name, held["token"], "code"))
    panel = start_store_login(page, case)
    back_open(page)
    assert page.evaluate("MassimoParts.open()") == 1, "the dialog counts as open"
    pressed_back(page)
    assert wait_until(page, "!" + ASK_OPEN, 3), "Back closes the dialog"
    assert wait_until(page, "MassimoParts.open() === 0", 3), "no box left; the settings it was asked in stay, which Back closes next"
    back_open(page)
    said = page_text(page, "connect.storeLoginAsked", user=name)
    assert wait_until(page, f"document.querySelector('.server-login .server-msg').textContent === {json.dumps(said)}", 3), "as Cancel does: said in plain words"
    assert page.evaluate("window.__fakeBridge.left") == 0, "the app stayed"

    # the next code shown is held: Back leaves the dialog open and the app stays
    start_store_login(page, case, panel)
    page.locator("#password-ask-one-time").fill(held["setup_code"])
    page.locator("dialog.password-ask button[type=submit]").click()
    page.locator(".new-code-value").wait_for()
    back_open(page)
    pressed_back(page)
    assert page.evaluate(ASK_OPEN) and page.locator(".new-code-value").is_visible(), "held: the dialog and its code stay"
    back_open(page)
    assert page.evaluate("window.__fakeBridge.left") == 0, "and the app stays"
    new_code_shown(page)
    assert wait_until(page, "!" + ASK_OPEN, 5), "kept, the dialog goes"
    assert wait_until(page, "MassimoParts.open() === 0", 3), "no box left"


def test_connect_pull_down(new_context, case, watch, guard):
    """The list pulled down in the app (the event refresh, contract version
    7): every server checked again, as ↻ does, ↻ turning meanwhile."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)],
              "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    wait_state(page, "Cabin", STATE[case.lang]["offline"])
    page.evaluate(f"window.__fakeBridgeConfig.answers[{CABIN_LAN!r}] = {{node: {NODE2!r}}}; window.__fakeBridgeConfig.probeMs = 800")
    before = len(bridge_calls(page, "probe"))
    page.evaluate("window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'refresh' } }))")
    assert wait_until(page, "document.getElementById('probe-btn').classList.contains('busy')", 3), "↻ turns meanwhile"
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    assert len(bridge_calls(page, "probe")) == before + 2, "every server checked again"
    assert wait_until(page, "!document.getElementById('probe-btn').classList.contains('busy')", 3), "↻ stops"


def test_connect_kept_meanwhile(new_context, case, watch, guard):
    """What the app keeps of a server changing while its settings are open
    (AP MobileApp, D94-A, D93-A): a name discovery heard for a server named
    by its address is taken into the name's field, untouched, as a change of
    the app's, not the user's: Save and Cancel stay off, Connection is not
    marked, Back asks nothing; a field the user changed keeps the change."""
    lan = "http://192.168.1.12:8099/"
    config = {"servers": [server("s1", "192.168.1.12:8099", NODE1, lan=lan)], "answers": {lan: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "192.168.1.12:8099", STATE[case.lang]["lan"])
    settings_of(page, "192.168.1.12:8099")
    panel = page.locator(".server-row[data-id='s1'] .server-panel")  # by its id: its name changes
    back_open(page)
    heard = f"window.dispatchEvent(new CustomEvent('massimo', {{ detail: {{ type: 'found', service: {{ name: '%s', host: '192.168.1.12', port: 8099, node: '{NODE1}', tls: false }} }} }}))"
    page.evaluate(heard % "Kitchen")
    assert wait_until(page, "conn.servers[0].name === 'Kitchen'", 3), "the name heard saved"
    name = panel.locator(".server-connection input").first
    assert wait_until(page, "document.querySelector('.server-connection input').value === 'Kitchen'", 3), "the field takes it"
    save = panel.locator(".server-connection button[type=submit]")
    assert save.is_disabled() and panel.locator(".server-connection .form-cancel").is_disabled(), "Save and Cancel off"
    assert panel.locator(".server-tab-unsaved").count() == 0, "Connection not marked"
    assert panel.locator(".server-panel-title").inner_text() == "Kitchen", "the head named anew"
    pressed_back(page)
    panel.wait_for(state="detached")
    assert bridge_calls(page, "save")[-1][1]["name"] == "Kitchen" and len(bridge_calls(page, "save")) == 1, "nothing written back"

    # a field the user changed keeps the change; the others take what is kept
    settings_of(page, "Kitchen")
    remote = panel.locator(".server-connection input").nth(2)
    remote.fill("https://kitchen.example.net/")
    page.evaluate("keepServer(Object.assign({}, conn.servers[0], { name: 'Pantry' })); renderServers()")
    assert wait_until(page, "document.querySelector('.server-connection input').value === 'Pantry'", 3)
    assert remote.input_value() == "https://kitchen.example.net/", "the user's change kept"
    assert not save.is_disabled() and panel.locator(".server-tab-unsaved").count() == 1, "Connection differs by the user's change"

    # what is kept moving under the user's change is said under the field, with Take theirs (AP AppPages v1.1, Block 8: useDraft)
    page.evaluate("keepServer(Object.assign({}, conn.servers[0], { remote: 'https://pantry.example.net/' })); renderServers()")
    notice = panel.locator(".server-connection .field-meanwhile")
    notice.wait_for(state="visible")
    assert notice.count() == 1 and remote.input_value() == "https://kitchen.example.net/", "the user's change kept, the notice under it"
    said = page_text(page, "connect.keptMeanwhile", value="https://pantry.example.net/")
    assert said in notice.inner_text(), f"the app's words: {notice.inner_text()}"
    assert notice.locator(".take-theirs").inner_text() == page_text(page, "connect.takeKept"), "the app's button"
    notice.locator(".take-theirs").click()
    assert wait_until(page, "document.querySelectorAll('.server-connection input')[2].value === 'https://pantry.example.net/'", 3), "Take theirs"
    assert notice.count() == 0 and save.is_disabled() and panel.locator(".server-tab-unsaved").count() == 0, "as kept again: no notice, Save off, no mark"


def test_connect_unreachable_from_address(new_context, case, watch, guard):
    """The app loads the connect page with #unreachable=<id> where that
    server's page failed to load (AP MobileApp, D108-A, F48; contract
    version 7): the page takes the fragment from the address, probes the
    server at once and says in the toast that it does not answer, with the
    probe's reason, a probe that finds it taking the toast back; an id that
    is not the list's says nothing, and a server that answers now neither."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN), server("s2", "Cabin", NODE2, lan=CABIN_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = own_page(new_context, guard, watch, bridge=config)
    page.on("console", lambda m: watch.problems.append(f"console: {m.text}") if m.type == "error" else None)
    page.goto(CONNECT + "#unreachable=s2")
    wait_state(page, "Cabin", STATE[case.lang]["offline"])
    said = wait_toast(page, page_text(page, "connect.unreachable", name="Cabin"), bad=True)
    assert "connection refused" in said, "with the probe's reason"
    assert page.evaluate("location.hash") == "", "the fragment taken from the address"
    assert bridge_calls(page, "open") == [], "nothing opened"
    assert_axe(page, "the list after a page that failed to load")
    page.evaluate(f"window.__fakeBridgeConfig.answers[{CABIN_LAN!r}] = {{node: {NODE2!r}}}")
    page.locator("#probe-btn").click()
    wait_state(page, "Cabin", STATE[case.lang]["lan"])
    assert toast_gone(page), "a probe that finds it takes the toast back"

    for address in ("#unreachable=nope", "#unreachable=s1"):
        page.goto("about:blank")
        page.goto(CONNECT + address)
        wait_state(page, "Home", STATE[case.lang]["lan"])
        assert wait_until(page, ALL_PROBED, 5), f"{address}: the probes at the start answered"
        assert page.locator(TOAST).count() == 0, f"{address}: nothing said"
        assert page.evaluate("location.hash") == ""

    # a server without a name is named by its address; a newer probe that replaces the first is waited for
    nameless = open_connect(new_context, guard, watch, dict(config, servers=config["servers"] + [server("s3", "", NODE3, lan="http://192.168.1.90:8099/")],
                                                            probeMs=600))
    nameless.goto("about:blank")
    nameless.goto(CONNECT + "#unreachable=s3")
    assert probe_started(nameless, "http://192.168.1.90:8099/"), "the first probe started"
    nameless.evaluate("window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } }))")
    said = wait_toast(nameless, page_text(nameless, "connect.unreachable", name="192.168.1.90:8099"), bad=True)
    # only a finished probe carries its reason: the message came after the newer one, not at the first's end (probed)
    assert "connection refused" in said, f"said once the newer probe answered: {said!r}"


def test_connect_show_in_profile_probes_first(new_context, case, watch, guard):
    """Show in My profile probes the server first (AP MobileApp, D108-A,
    F48): where it answers now, My profile opens with the key marked; where
    it went down since the list's last probe, nothing opens, the toast says
    it does not answer, and the button turns off with its title. Turn off
    and Sign out that the server did not answer probe it again. A newer
    probe that replaces Show's own is waited for, not taken for a server
    that does not answer."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna", unrevoked=[{"user": "anna", "id": 47}]),
                          server("s2", "Cabin", NODE2, lan=CABIN_LAN, login="bob", session="bob")],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}, "sessions": {"s1": "carl", "s2": "bob"}, "keys": {"s2": {"user": "bob", "id": 52}},
              "unrevokable": ["s2"]}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    show = panel.locator(".server-key-show")
    before = len(bridge_calls(page, "probe"))
    show.click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3)
    got = bridge_calls(page)
    probe_at = max(i for i, c in enumerate(got) if c[0] == "probe")
    open_at = next(i for i, c in enumerate(got) if c[0] == "open")
    assert len(bridge_calls(page, "probe")) == before + 1 and probe_at < open_at, f"probed first: {got[-4:]}"
    assert bridge_calls(page, "open") == [["open", "s1", HOME_LAN + "#profile?key=47"]]

    # a newer probe replaces Show's own: waited for, the page opened, no toast
    assert wait_until(page, "!conn.opening", 3)
    page.evaluate("window.__fakeBridgeConfig.probeMs = 600")
    before = probes_started(page, HOME_LAN)
    show.click()
    assert probe_started(page, HOME_LAN, before), "Show's probe started"
    page.evaluate("window.dispatchEvent(new CustomEvent('massimo', { detail: { type: 'network' } }))")
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2", 5), "opened once the newer probe answered"
    assert page.locator(TOAST).count() == 0, "nothing said"
    page.evaluate("window.__fakeBridgeConfig.probeMs = 30")

    # gone since the last probe: nothing opens, the toast says so, the button off
    page.evaluate(f"delete window.__fakeBridgeConfig.answers[{HOME_LAN!r}]")
    assert wait_until(page, "!conn.opening", 3)
    show.click()
    wait_toast(page, page_text(page, "connect.unreachable", name="Home"), bad=True)
    assert len(bridge_calls(page, "open")) == 2, "nothing more opened"
    assert wait_until(page, "document.querySelector(\".server-row[data-id='s1'] .server-key-show\").disabled", 3), "the button off"
    assert show.get_attribute("title") == SHOW_OFF[case.lang], "its title saying why"
    close_settings(row(page, "Home"))
    close_toasts(page)

    # Turn off and Sign out that the server did not answer: probed again
    page.evaluate(f"delete window.__fakeBridgeConfig.answers[{CABIN_LAN!r}]")
    panel = settings_of(page, "Cabin", "login")
    before = probes_started(page, CABIN_LAN)
    panel.locator(".server-login-off").click()
    ask_yes(page)
    wait_toast(page, "Cabin")
    assert probe_started(page, CABIN_LAN, before), "Turn off that the server did not answer probes it again"
    wait_state(page, "Cabin", STATE[case.lang]["offline"])
    close_settings(row(page, "Cabin"))
    close_toasts(page)
    panel = settings_of(page, "Home", "login")
    before = probes_started(page, HOME_LAN)
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    assert probe_started(page, HOME_LAN, before), "Sign out that the server did not answer probes it again"



# Asks through the page's handle, MassimoParts.confirm (ui/src/connect.tsx),
# from the element of a selector, as the page's own script would:
# window.__answers gets each answer the script is told, by the kind asked,
# and what a yes sends has ended once the test calls window.__sent(); a third
# argument adds to the question (no, focusNo).
ASK_THROUGH_HANDLE = """([selector, kind, more]) => {
  window.__answers = window.__answers || [];
  MassimoParts.confirm(document.querySelector(selector), Object.assign({
    kind, text: "Go on?", yes: "Go on",
    onYes: () => { window.__answers.push(kind + " yes"); return new Promise((done) => { window.__sent = done; }); },
    onNo: () => window.__answers.push(kind + " no"),
  }, more || {}));
}"""

# The open question's mark, its symbol and whether the page draws it, null
# for none; and where the box lies against the element of a selector.
ASKED_BOX = """(selector) => {
  const box = document.querySelector(".float.confirm-box"), use = box.querySelector(".confirm-mark use");
  const b = document.querySelector(selector).getBoundingClientRect(), r = box.getBoundingClientRect();
  return {
    mark: use && [use.getAttribute("href"), use.getBBox().width > 0],
    under: r.top >= b.bottom && r.left >= 0 && r.right <= document.documentElement.clientWidth,
    menu: !!box.closest("details"),
  };
}"""


def test_connect_asks_in_the_shared_box(new_context, case, watch, guard):
    """The app's page asks in the shared floating box through its handle,
    MassimoParts.confirm (AP Dropdowns v1.2, Block 6): under the element
    asked from, which stays where it is, a warning with its triangle, an
    error with its cross and a normal question without a mark, the focus
    on the action; Escape, Cancel and a click outside answer no. Enter
    answers yes, and the box stays, asked once, until what the page sends
    has ended. A menu's question is asked from its button, outside the
    menu, and the menu opening takes it back; asked while a menu's item
    has the focus, the action gets it, and asked while the user is
    elsewhere, the focus stays there. A question from a second element
    takes the first one back, which is told no. The other button takes the
    label the page gives (`no`, D4-A) and, with `focusNo`, the focus as the
    box opens (D14-A)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    box = page.locator(".float.confirm-box")
    yes, no = box.locator(".confirm-yes"), box.locator(".confirm-no")
    button = page.locator("#probe-btn")
    place = button.bounding_box()

    def answered_with(*want):
        ok, got = settled(page, lambda: page.evaluate("window.__answers"), lambda got: got == list(want))
        assert ok, f"the page's script is told {list(want)}, not {got}"

    def focus_on(selector, what):
        assert wait_until(page, f"document.activeElement === document.querySelector({selector!r})", 3), what

    def ask(kind, selector="#probe-btn"):
        page.evaluate(ASK_THROUGH_HANDLE, [selector, kind])
        box.wait_for()
        focus_on(".float.confirm-box .confirm-yes", f"{kind}: the action has the focus")

    ask("warning")
    got = page.evaluate(ASKED_BOX, "#probe-btn")
    assert got == {"mark": ["#mark-warn", True], "under": True, "menu": False}, f"a warning, with its triangle, under its button: {got}"
    assert box.get_attribute("role") == "alertdialog"
    assert box.locator(".confirm-text").inner_text().strip() == "Go on?"
    assert yes.inner_text() == "Go on" and no.inner_text() == page_text(page, "action.cancel"), "the action as asked, and Cancel"
    assert button.bounding_box() == place, "the button stays where it was"
    assert_axe(page, "a confirmation")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    focus_on("#probe-btn", "Escape gives the button the focus back")
    answered_with("warning no")

    ask("error")
    got = page.evaluate(ASKED_BOX, "#probe-btn")
    assert got["mark"] == ["#mark-x", True], f"an error, with its cross: {got}"
    no.click()
    box.wait_for(state="detached")
    focus_on("#probe-btn", "Cancel gives the button the focus back")
    answered_with("warning no", "error no")

    ask("normal")
    assert page.evaluate(ASKED_BOX, "#probe-btn")["mark"] is None, "a normal question has no mark"
    click_aside(page)
    box.wait_for(state="detached")
    answered_with("warning no", "error no", "normal no")

    page.evaluate("window.__answers = []")
    ask("warning")
    page.keyboard.press("Enter")
    answered_with("warning yes")
    assert yes.get_attribute("aria-busy") == "true" and no.is_disabled(), "turning while it is sent, Cancel off"
    page.evaluate(ASK_THROUGH_HANDLE, ["#probe-btn", "error"])
    page.keyboard.press("Escape")
    frames(page)
    assert box.count() == 1 and page.evaluate(ASKED_BOX, "#probe-btn")["mark"][0] == "#mark-warn", "the same question, until it is sent"
    page.evaluate("window.__sent()")
    box.wait_for(state="detached")
    focus_on("#probe-btn", "the button has the focus again")
    answered_with("warning yes")
    assert button.bounding_box() == place, "and is where it was"

    summary = "#servers-menu > summary"
    page.evaluate("window.__answers = []")
    page.locator(summary).focus()
    ask("warning", summary)
    got = page.evaluate(ASKED_BOX, summary)
    assert got["under"] and not got["menu"], f"☰'s question under its button, outside the closed menu: {got}"
    page.locator(summary).click()
    box.wait_for(state="detached")
    answered_with("warning no")
    page.keyboard.press("Escape")  # the ☰ closed again

    # as an item's click does: asked with the item focused, in the open menu, which then closes
    page.evaluate("""() => {
      const menu = document.querySelector("#servers-menu");
      menu.open = true;
      const item = menu.querySelector("#menu-exit");
      item.focus();
      MassimoParts.confirm(menu.querySelector("summary"), { text: "Go on?", yes: "Go on", onYes: () => {} });
      menu.open = false;
    }""")
    box.wait_for()
    focus_on(".float.confirm-box .confirm-yes", "asked from a menu's item: the action has the focus")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    focus_on(summary, "and the ☰ gets it back")

    page.evaluate("window.__answers = []")
    page.locator(summary).focus()
    page.evaluate(ASK_THROUGH_HANDLE, ["#probe-btn", "normal"])
    box.wait_for()
    frames(page)
    focus_on(summary, "asked while the user is elsewhere: the focus stays there")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    answered_with("normal no")

    page.evaluate("window.__answers = []")
    button.focus()
    ask("warning")
    page.evaluate(ASK_THROUGH_HANDLE, [summary, "error"])
    answered_with("warning no")
    ok, got = settled(page, box.count, lambda n: n == 1)
    assert ok and page.evaluate(ASKED_BOX, summary)["mark"][0] == "#mark-x", f"the second question alone is open: {got}"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    answered_with("warning no", "error no")

    # D4-A, D14-A: the other button's label, and the focus on it as the box opens
    page.evaluate("window.__answers = []")
    button.focus()
    page.evaluate(ASK_THROUGH_HANDLE, ["#probe-btn", "warning", {"no": "Stay", "focusNo": True}])
    box.wait_for()
    focus_on(".float.confirm-box .confirm-no", "focusNo: the other button has the focus")
    assert no.inner_text() == "Stay" and yes.inner_text() == "Go on", "the label the page gave, the action's as asked"
    assert no.get_attribute("class").split()[0] == "confirm-no" and "primary" not in no.get_attribute("class") and "amber" not in no.get_attribute("class"), \
        "it keeps its white colour and its class"
    assert_axe(page, "a confirmation with a label of its own")
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    focus_on("#probe-btn", "Escape gives the button the focus back")
    answered_with("warning no")
    # without them: Cancel, and the action has the focus (above); Enter on the other button answers no
    page.evaluate("window.__answers = []")
    page.evaluate(ASK_THROUGH_HANDLE, ["#probe-btn", "normal", {"no": "Stay", "focusNo": True}])
    box.wait_for()
    page.keyboard.press("Enter")
    box.wait_for(state="detached")
    answered_with("normal no")


# --- the page's questions in the shared box (AP AppPages v1.1, Block 4) ---

FORGET_LOGIN = {"en": "Forget login…", "de": "Anmeldung vergessen…"}
FORGET_LOGIN_YES = {"en": "Forget login", "de": "Anmeldung vergessen"}
SIGN_OUT_ALL_QUESTION = {"en": "Sign the app out of every server?", "de": "Die App bei jedem Server abmelden?"}


def asked(page, mark="#mark-warn"):
    """The question the page has asked in the shared box, a warning (its
    triangle drawn), the action having the focus unless the test says
    otherwise; returns the box."""
    box = page.locator(".float.confirm-box")
    box.wait_for()
    got = page.evaluate("""() => { const use = document.querySelector(".float.confirm-box .confirm-mark use");
      return use && [use.getAttribute("href"), use.getBBox().width > 0]; }""")
    assert got == [mark, True], f"a warning, with its triangle: {got}"
    assert box.get_attribute("role") == "alertdialog"
    return box


def focus_is(page, cls, what):
    assert wait_until(page, f"document.activeElement.classList.contains({cls!r}) && !!document.activeElement.closest('.float.confirm-box')", 3), what


def test_connect_remove_server_asks_in_a_floating_warning(new_context, case, watch, guard):
    """Remove server… of the row's ⋯ asks in the shared box, a warning
    floating from the ⋯, which stays where it is: the action has the
    focus; No (and Cancel's Escape) keep the server and give the ⋯ the
    focus back, Yes removes it (A1, Dropdowns.D15-C; AP AppPages v1.2,
    Block 12, D23-A, which took Remove out of the settings)."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    home = row(page, "Home")
    dots = home.locator(".server-menu-btn")
    top = "(e) => e.getBoundingClientRect().top + window.scrollY"
    place = dots.evaluate(top)
    remove_via_menu(home)
    box = asked(page)
    assert REMOVE_QUESTION[case.lang] in box.inner_text()
    assert box.locator(".confirm-yes").inner_text() == page_text(page, "connect.remove")
    assert box.locator(".confirm-no").inner_text() == page_text(page, "action.cancel")
    focus_is(page, "confirm-yes", "the action has the focus")
    assert dots.evaluate(top) == place, "the ⋯ stays where it is"
    assert home.locator(".server-panel, .server-remove, .server-remove-box").count() == 0, "nothing drawn in the row but the question's box"
    assert_axe(page, "Remove server's question")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert page.evaluate("document.activeElement.classList.contains('server-menu-btn')"), "No gives the ⋯ the focus"
    assert bridge_calls(page, "remove") == [], "No removes nothing"
    remove_via_menu(home)
    asked(page)
    page.keyboard.press("Escape")
    page.locator(".float.confirm-box").wait_for(state="detached")
    assert bridge_calls(page, "remove") == [] and row(page, "Home").count() == 1, "Escape is No too"
    remove_via_menu(home)
    ask_yes(page)
    row(page, "Home").wait_for(state="detached")
    assert bridge_calls(page, "remove") == [["remove", "s1", HOME_LAN]], "Yes removes it, at the address the probe chose"


def test_connect_forget_all_asks_in_a_floating_warning(new_context, case, watch, guard):
    """Forget all stored credentials asks in the shared box under the ☰,
    a warning with the action focused, in place of the card under the
    list (A2, D17-A): No forgets nothing and gives the ☰ the focus, Yes
    forgets every login."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    assert page.locator("#servers-ask").count() == 0, "the card under the list is gone"
    menu_entry(page, "menu-forget-all").click()
    box = asked(page)
    assert page_text(page, "connect.forgetAllQuestion") in box.inner_text()
    assert box.locator(".confirm-yes").inner_text() == page_text(page, "connect.forgetAll")
    focus_is(page, "confirm-yes", "the action has the focus")
    assert not page.locator("#servers-menu").evaluate("(m) => m.open"), "the ☰ closed, its question outside it"
    assert_axe(page, "Forget all's question")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert page.evaluate("document.activeElement.closest('#servers-menu') !== null"), "No gives the ☰ the focus"
    assert bridge_calls(page, "forgetAll") == [], "No forgets nothing"
    menu_entry(page, "menu-forget-all").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forgetAll')", 3)
    wait_toast(page, FORGOT_ALL[case.lang], kind="success")


def test_connect_sign_out_of_all_asks_first(new_context, case, watch, guard):
    """Sign out of all asks in the shared box under the ☰ (N3, D17-A),
    the action focused: No signs nobody out, Yes signs the app out of
    every server. Sign out of one server asks nothing."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna"), server("s2", "Cabin", NODE2, lan=CABIN_LAN, session="bob")],
              "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    menu_entry(page, "menu-sign-out-all").click()
    box = asked(page)
    assert SIGN_OUT_ALL_QUESTION[case.lang] in box.inner_text()
    assert box.locator(".confirm-yes").inner_text() == page_text(page, "connect.signOutAll")
    focus_is(page, "confirm-yes", "the action has the focus")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert bridge_calls(page, "signOutAll") == [], "No signs nobody out"
    menu_entry(page, "menu-sign-out-all").click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'signOutAll')", 3)
    wait_toast(page, SIGNED_OUT_ALL[case.lang], kind="success")


def test_connect_sign_out_of_one_server_asks_nothing(new_context, case, watch, guard):
    """The app's Sign out of one server in its settings' Login section
    asks nothing, as before (N2): the session ends at once."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, session="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-sign-out").click()
    wait_toast(page, "Home")
    assert page.locator(".float.confirm-box").count() == 0, "no question"
    assert len(bridge_calls(page, "signOut")) == 1, f"signed out: {bridge_calls(page)}"


def test_connect_forget_login_asks_first(new_context, case, watch, guard):
    """The Login section's "Forget login…" (D22-A, in place of Turn off)
    asks in the shared box, a warning under its button naming the server,
    the action focused: No forgets nothing and gives the button the focus,
    Yes forgets the login at the address the probe chose, its toast saying
    "forgotten"."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    off = panel.locator(".server-login-off")
    assert off.inner_text() == FORGET_LOGIN[case.lang], f"named Forget login…: {off.inner_text()!r}"
    top = "(e) => e.getBoundingClientRect().top + window.scrollY"
    place = off.evaluate(top)
    off.click()
    box = asked(page)
    assert page_text(page, "connect.loginOffQuestion", name="Home") in box.inner_text()
    assert box.locator(".confirm-yes").inner_text() == FORGET_LOGIN_YES[case.lang]
    focus_is(page, "confirm-yes", "the action has the focus")
    assert off.evaluate(top) == place, "the button stays where it is"
    assert_axe(page, "Forget login's question")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert page.evaluate("document.activeElement.classList.contains('server-login-off')"), "No gives the button the focus"
    assert bridge_calls(page, "forget") == [], "No forgets nothing"
    off.click()
    ask_yes(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'forget')", 3)
    assert bridge_calls(page, "forget") == [["forget", "s1", HOME_LAN]]
    wait_toast(page, LOGIN_OFF_DONE[case.lang], kind="success")
    assert page.locator(".float.confirm-box").count() == 0, "the question is gone with its answer"


def test_connect_forget_login_question_goes_with_its_button(new_context, case, watch, guard):
    """A redraw of the Login section that removes the "Forget login…"
    button (the login forgotten elsewhere meanwhile) takes its question
    with it; the settings stay open, so the next Back closes them, not a
    box, and then the page tells the app nothing is open."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-login-off").click()
    asked(page)
    back_open(page)
    page.evaluate("""async ([url]) => { await window.massimo.forget('s1', url);
      await loadServers(); renderServers(); }""", [HOME_LAN])
    assert wait_until(page, "!document.querySelector('.server-login-off')", 5), "the button goes with the login"
    page.locator(".float.confirm-box").wait_for(state="detached")
    assert panel.is_visible(), "the settings stay"
    # the panel is still open, so the page still says something is open; a Back closes the settings, not a box
    pressed_back(page)
    panel.wait_for(state="detached")
    back_open(page, False)


def test_connect_questions_leave_the_messages_alone(new_context, case, watch, guard):
    """Each of the page's four questions in the shared box (Sign out of all, Forget all, Remove server, Forget login) has the column of
    messages step aside and drops nothing (AP UiCleanup, D107-A, Block 14): a message that has a time is in the store while the box is open
    and when it closes. The page once cleared the messages that have a time before each question, and took such a message away."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna", session="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    kept = "Kept while asked."
    questions = (
        lambda: menu_entry(page, "menu-sign-out-all").click(),
        lambda: menu_entry(page, "menu-forget-all").click(),
        lambda: remove_via_menu(row(page, "Home")),
        lambda: settings_of(page, "Home", "login").locator(".server-login-off").click(),
    )
    with held_timers(page, "toast"):
        show_toast(page, kept, kind="success")
        for ask in questions:
            ask()
            asked(page)
            toast_aside(page, kept)
            page.keyboard.press("Escape")
            page.locator(".float.confirm-box").wait_for(state="detached")
            toast_aside(page, kept, aside=False)


def test_connect_back_closes_a_question_and_leaves_the_settings(new_context, case, watch, guard):
    """Back closes a question of the shared box as its Cancel does, the
    settings under it staying; a second Back closes the settings."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN, login="anna")], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home", "login")
    panel.locator(".server-login-off").click()
    asked(page)
    back_open(page)
    pressed_back(page)
    page.locator(".float.confirm-box").wait_for(state="detached")
    assert panel.is_visible() and bridge_calls(page, "forget") == [], "the settings stay, nothing forgotten"
    back_open(page)
    pressed_back(page)
    panel.wait_for(state="detached")
    back_open(page, False)


def test_connect_unsaved_settings_ask_with_stay_focused(new_context, case, watch, guard):
    """The settings with changes ask in the shared box under the panel's
    ✕, a warning, Stay its other button and the one with the focus
    (A3, D14-A); Stay and Escape keep the changes, Discard closes the
    settings and saves nothing."""
    config = {"servers": [server("s1", "Home", NODE1, lan=HOME_LAN)], "answers": {HOME_LAN: {"node": NODE1}}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Home", STATE[case.lang]["lan"])
    panel = settings_of(page, "Home")
    name = panel.locator("input").first
    close = panel.locator(".server-close")
    name.fill("Home sweet")
    close.click()
    box = asked(page)
    assert page_text(page, "connect.discardQuestion", name="Home") in box.inner_text()
    assert box.locator(".confirm-yes").inner_text() == DISCARD[case.lang] and box.locator(".confirm-no").inner_text() == STAY[case.lang]
    focus_is(page, "confirm-no", "Stay has the focus, not Discard")
    got = page.evaluate("""() => { const b = document.querySelector('.server-close').getBoundingClientRect(), r = document.querySelector('.float.confirm-box').getBoundingClientRect();
      return r.top >= b.bottom - 1; }""")
    assert got, "the box under the ✕"
    assert panel.locator("button[type=submit]").count() == 1 and panel.locator(".panel.confirm-box").count() == 0, "nothing drawn in place of Save and Cancel"
    assert_axe(page, "the unsaved settings' question")
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert panel.is_visible() and name.input_value() == "Home sweet", "Stay keeps the settings and what is typed"
    assert page.evaluate("document.activeElement.classList.contains('server-close')"), "the focus back on the ✕"
    close.click()
    asked(page)
    page.keyboard.press("Escape")
    page.locator(".float.confirm-box").wait_for(state="detached")
    assert panel.is_visible(), "Escape is Stay"
    close.click()
    ask_yes(page)
    panel.wait_for(state="detached")
    assert bridge_calls(page, "save") == [], "Discard saves nothing"


def test_connect_row_menu_follows_what_the_app_holds(new_context, case, watch, guard):
    """A server's row has a ⋯ (AP AppPages v1.2, Block 12, D18-A, D21-A),
    whose first items follow what the app holds: neither a login nor a
    session, Sign in…; a session alone, Open as its user with the person's
    icon; a login alone, Open as its user with the fingerprint (asked
    first); both, the session's user, the key where a login opens at once
    (the session held, asked at the start), the fingerprint where the
    phone asks (at each return); then Sign in another way…, Sign out
    where a session is held, Forget login… (no icon) where a login is
    kept, and Stored logins, Server info, Settings and Remove server…
    always, in that order, each with its icon."""
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN),
               server("s2", "Bravo", NODE2, lan=CABIN_LAN, session="bob"),
               server("s3", "Charlie", NODE3, remote=OFFICE_REMOTE, login="anna"),
               server("s4", "Delta", "44444444-4444-4444-8444-444444444444", lan="http://192.168.1.44:8099/", login="anna", session="carol"),
               server("s5", "Echo", "55555555-5555-4555-8555-555555555555", lan="http://192.168.1.45:8099/", login="anna", session="dora", ask="return")]
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": {s["lan"]: {"node": s["node"]} for s in servers if s["lan"]}})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])

    def items(name):
        """The row's ⋯ opened: its items' classes in order, the icon each draws (None for a blank place) and its label."""
        rw = row(page, name)
        row_item(rw, "settings")
        got = rw.locator(".menu-items > button").evaluate_all("""(bs) => bs.map((b) => [b.className, b.querySelector('svg use') && b.querySelector('svg use').getAttribute('href'),
          b.querySelector('.menu-item-label').textContent])""")
        page.keyboard.press("Escape")
        rw.locator(".menu-items").wait_for(state="hidden")
        return got

    tail = [["server-menu-logins", "#icon-id", page_text(page, "connect.rowLogins")], ["server-menu-info", "#icon-info", page_text(page, "connect.rowInfo")],
            ["server-menu-settings", "#icon-cog", page_text(page, "connect.settings")], ["server-menu-remove", "#icon-trash", page_text(page, "connect.removeServerMenu")]]
    another = ["server-menu-signin", "#icon-signin", SIGN_IN_ANOTHER[case.lang]]
    out = ["server-menu-sign-out", "#icon-signout", page_text(page, "connect.signOut")]
    forget = ["server-menu-forget", None, page_text(page, "connect.loginOff")]

    def open_as(user, icon):
        return ["server-menu-open", icon, OPEN_AS[case.lang].format(user=user)]
    assert items("Alpha") == [["server-menu-signin", "#icon-signin", SIGN_IN_PLAIN[case.lang]]] + tail, "none: Sign in…"
    assert items("Bravo") == [open_as("bob", "#icon-user"), another, out] + tail, "a session alone: the person"
    assert items("Charlie") == [open_as("anna", "#icon-fingerprint"), another, forget] + tail, "a login alone: the fingerprint, asked first"
    assert items("Delta") == [open_as("carol", "#icon-key"), another, out, forget] + tail, "both: the session's user, the key"
    assert items("Echo") == [open_as("dora", "#icon-fingerprint"), another, out, forget] + tail, "asked at each return: the fingerprint"
    # the ⋯ is named for its server, and every button has a name
    assert row(page, "Delta").locator(".server-menu-btn").get_attribute("aria-label") == page_text(page, "connect.rowMenu", name="Delta")
    named_buttons(page, "the list with a ⋯ on each row")
    row_item(row(page, "Delta"), "settings")
    assert_axe(page, "a row's ⋯ open")
    page.keyboard.press("Escape")

    # each item's action
    row_item(row(page, "Bravo"), "open").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 3)
    assert bridge_calls(page, "open") == [["open", "s2", CABIN_LAN]], "Open as: as a tap on the row opens it"
    assert wait_until(page, "!conn.opening", 3)
    row_item(row(page, "Bravo"), "signin").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2", 3)
    assert bridge_calls(page, "open")[-1] == ["open", "s2", CABIN_LAN, {"signIn": True}], "the sign-in card, no prompt"
    assert wait_until(page, "!conn.opening", 3)
    row_item(row(page, "Alpha"), "signin").click()
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 3", 3)
    assert bridge_calls(page, "open")[-1] == ["open", "s1", HOME_LAN], "Sign in… is the row's tap"
    row_item(row(page, "Bravo"), "sign-out").click()
    wait_toast(page, "Bravo")
    assert bridge_calls(page, "signOut") == [["signOut", "s2", CABIN_LAN]], "Sign out asks nothing, at the address the probe chose"
    assert page.locator(".float.confirm-box").count() == 0
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s2'] .server-menu-sign-out\")", 3), "no session, no Sign out"
    for item, tab in (("logins", "login"), ("info", "info"), ("settings", "connection")):
        open_settings(row(page, "Delta"), item)
        assert row(page, "Delta").locator(f".server-tab[data-tab='{tab}'][aria-selected='true']").count() == 1, f"{item} opens {tab}"
        assert page.evaluate("document.activeElement.classList.contains('server-panel')"), "the panel takes the focus"
    assert row(page, "Delta").locator(".server-panel").count() == 1, "the one panel stays, at another tab"
    assert row(page, "Alpha").locator(".server-panel").count() == 0


def test_connect_row_menu_offers_the_servers_pages(new_context, case, watch, guard):
    """A signed-in server's ⋯ offers the server's pages (AP AppPages v1.4,
    Block 20, F7, D32-A), under its own items and a rule, as the server's ☰
    lists them, in its order, from the capabilities the app's check of the
    session kept (`capabilities` of the server): a viewer sees Log, System
    info and Personal settings, an operator also Maintenance (operators have
    backup), an owner all eight, Week programmes and Room settings with configure; a server whose session was not checked, and
    one with none held, show none (the next test). Each item opens the server at its page
    through the bridge's open, with the icon and the label of the server's
    ☰, and the ⋯ keeps its tooltip and its long press."""
    viewer, operator, owner = ["read"], ["read", "backup"], ["read", "configure", "cubes", "pair", "roles", "backup", "users", "settings"]
    servers = [dict(server("s1", "Alpha", NODE1, lan=HOME_LAN, session="vera"), capabilities=viewer),
               dict(server("s2", "Bravo", NODE2, lan=CABIN_LAN, session="otto"), capabilities=operator),
               dict(server("s3", "Charlie", NODE3, remote=OFFICE_REMOTE, session="olga"), capabilities=owner),
               server("s5", "Echo", NODE5, lan="http://192.168.1.45:8099/")]
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": {s["lan"] or s["remote"]: {"node": s["node"]} for s in servers}})
    for name, where in (("Alpha", "lan"), ("Bravo", "lan"), ("Charlie", "remote"), ("Echo", "lan")):
        wait_state(page, name, STATE[case.lang][where])
    entries = (("log", "#icon-log", "nav.logTitle"), ("programmes", "#icon-week", "programmes.title"),
               ("roomsettings", "#icon-room", "roomsettings.title"), ("cube", "#icon-cube3d", "nav.cubeTitle"), ("system", "#icon-cog", "nav.settingsTitle"),
               ("maint", "#icon-tool", "nav.maintTitle"), ("info", "#icon-info", "nav.infoTitle"), ("me", "#icon-user", "nav.userTitle"))

    def pages(name):
        """The row's ⋯ opened: the server's pages it offers, as [view, icon, label] in order, and whether a rule stands before them."""
        rw = row(page, name)
        row_item(rw, "settings")
        got = rw.locator(".menu-items > button[class*='server-menu-page-']").evaluate_all("""(bs) => bs.map((b) => [b.className.match(/server-menu-page-([a-z]+)/)[1],
          b.querySelector('svg use').getAttribute('href'), b.querySelector('.menu-item-label').textContent])""")
        rule = rw.locator(".menu-items > hr.menu-sep").count()
        page.keyboard.press("Escape")
        rw.locator(".menu-items").wait_for(state="hidden")
        return got, rule

    assert all(page_text(page, key) != key for _, _, key in entries), "each label is a text, not its key"

    def expect(*views):
        return [[v, icon, page_text(page, key)] for v, icon, key in entries if v in views]
    assert pages("Alpha") == (expect("log", "info", "me"), 1), "a viewer: Log, System info, Personal settings"
    assert pages("Bravo") == (expect("log", "maint", "info", "me"), 1), "an operator: Maintenance too, in the server's order"
    assert pages("Charlie") == (expect("log", "programmes", "roomsettings", "cube", "system", "maint", "info", "me"), 1), "an owner: all eight"
    assert pages("Echo") == ([], 0), "signed out: none, and no rule"

    # the ⋯'s own items stay above, in their order, and Block 9's tooltip stays on its summary
    rw = row(page, "Charlie")
    row_item(rw, "settings")
    classes = rw.locator(".menu-items > *").evaluate_all("(es) => es.map((e) => e.tagName === 'HR' ? '-' : e.className.split(' ').filter((c) => c.startsWith('server-menu-')).pop())")
    assert classes[:7] == ["server-menu-open", "server-menu-signin", "server-menu-sign-out", "server-menu-logins", "server-menu-info", "server-menu-settings",
                           "server-menu-remove"], "the ⋯'s own items first"
    assert classes[7] == "-" and classes[8:] == ["server-menu-page-" + v for v, _, _ in entries], "then a rule and the server's pages"
    page.keyboard.press("Escape")
    assert rw.locator(".server-menu-btn").get_attribute("data-tip") == page_text(page, "connect.rowMenu", name="Charlie"), "the tooltip stays"
    assert rw.locator(".server-menu-btn").get_attribute("title") is None

    # each item opens the server at its page, as a tap with that place would
    n = 0
    for view, _, _ in entries:
        row_item(row(page, "Charlie"), "page-" + view).click()
        n += 1
        assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === {n}", 3)
        assert wait_until(page, "!conn.opening", 3)
        hash_ = {"maint": "#maintenance"}.get(view, "#" + view)
        assert bridge_calls(page, "open")[-1] == ["open", "s3", OFFICE_REMOTE + hash_], f"{view} opens the server at {hash_}"
    row_item(row(page, "Alpha"), "page-info").click()
    assert wait_until(page, f"window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === {n + 1}", 3)
    assert bridge_calls(page, "open")[-1] == ["open", "s1", HOME_LAN + "#info"], "a viewer's System info"
    assert wait_until(page, "!conn.opening", 3)
    # the long press on the row still opens the ⋯, whose last items are the pages
    row(page, "Bravo").locator(".server-open").dispatch_event("contextmenu")
    row(page, "Bravo").locator(".server-menu-page-maint").wait_for(state="visible")
    named_buttons(page, "a ⋯ with the server's pages")
    assert_axe(page, "a row's ⋯ with the server's pages")


def test_connect_row_menu_pages_follow_the_sessions_check(new_context, case, watch, guard):
    """A server listed with no session shows no page items before the app's
    check of its session and shows them after it (AP AppPages v1.4, Block 20,
    D32-A): the app has the session and what it may do only once the check
    has answered, so the page reads the list again then, a fresh process's
    first view included; a role changed since the last check shows too, the
    same user being found."""
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN), server("s2", "Bravo", NODE2, lan=CABIN_LAN, session="otto")]
    config = {"servers": servers, "answers": {s["lan"]: {"node": s["node"]} for s in servers}, "sessionMs": 1500,
              "sessions": {"s1": "vera", "s2": "otto"}, "checked": {"s1": ["read"], "s2": ["read", "backup"]}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    assert row(page, "Alpha").locator(".session-badge").count() == 0, "the check has not answered"
    row_item(row(page, "Alpha"), "settings")
    assert row(page, "Alpha").locator(".server-menu-page").count() == 0, "no pages before the check"
    page.keyboard.press("Escape")
    row(page, "Alpha").locator(".session-badge").wait_for()
    labels = lambda name: row(page, name).locator(".server-menu-page .menu-item-label").all_text_contents()
    row_item(row(page, "Alpha"), "settings")
    assert labels("Alpha") == [page_text(page, k) for k in ("nav.logTitle", "nav.infoTitle", "nav.userTitle")], "the viewer's pages after the check"
    page.keyboard.press("Escape")
    # Bravo listed with a session and no capabilities, as a changed role would be: its check brings the list
    assert wait_until(page, "!!conn.servers.find((s) => s.id === 's2').capabilities", 5), "the list read again after the check"
    row_item(row(page, "Bravo"), "settings")
    assert "server-menu-page-maint" in row(page, "Bravo").locator(".server-menu-page").evaluate_all("(bs) => bs.map((b) => b.className).join(' ')"), \
        "the operator's Maintenance after the check"
    assert page.evaluate("window.__fakeBridge.calls.filter((c) => c[0] === 'session').length") == 2, "one check each, none started by the reads"


def test_connect_row_menu_says_how_open_goes_by_the_app(new_context, case, watch, guard):
    """Open as's icon is the app's word (`opening`, within bridge version
    10): a trade owed asks with the key, so the fingerprint; a kept login
    that opens at once, the key; an app before version 10 gives none, and
    the item has a blank place of the icon's width (AP AppPages v1.2,
    Block 12)."""
    servers = [server("s1", "Alpha", NODE1, lan=HOME_TLS, login="anna", session="anna"),
               server("s2", "Bravo", NODE2, lan=CABIN_LAN, login="bob", session="bob")]
    answers = {HOME_TLS: {"node": NODE1, "fingerprint": FP1}, CABIN_LAN: {"node": NODE2}}
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": answers, "owed": {"s1": True}})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    assert row_item(row(page, "Alpha"), "open").locator("use").get_attribute("href") == "#icon-fingerprint", "a trade owed asks first"
    page.keyboard.press("Escape")
    assert row_item(row(page, "Bravo"), "open").locator("use").get_attribute("href") == "#icon-key", "a kept login opens at once"
    page.keyboard.press("Escape")
    older = open_connect(new_context, guard, watch, {"servers": servers, "answers": answers, "contract": 9})
    wait_state(older, "Alpha", STATE[case.lang]["lan"])
    open_as = row_item(row(older, "Alpha"), "open")
    assert open_as.locator("svg").count() == 0 and open_as.locator(".menu-icon-none").count() == 1, "no word from the app: a blank place, no icon"
    assert open_as.inner_text().strip() == OPEN_AS[case.lang].format(user="anna")


def test_connect_row_menu_long_user_name_and_failures(new_context, case, watch, guard):
    """A long user name ends in "…" in Open as, its title the whole name;
    a failure of Sign out, Forget login… or Remove server… from the ⋯ goes
    to the toast, red, the ⋯ turning meanwhile, and the server stays (AP
    AppPages v1.2, Block 12)."""
    user = "a-user-name-that-is-far-too-long-for-a-row"
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN, login="anna", session=user)]
    config = {"servers": servers, "answers": {HOME_LAN: {"node": NODE1}}, "holdSignOut": True,
              "fails": {"signOut": "the server said no", "forget": "the key stays", "remove": "no way"}}
    page = open_connect(new_context, guard, watch, config)
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    alpha = row(page, "Alpha")
    open_as = row_item(alpha, "open")
    shown = open_as.locator(".menu-item-label").inner_text()
    assert shown.endswith("…") and user not in shown and len(shown) < len(OPEN_AS[case.lang]) + len(user), f"cut with …: {shown!r}"
    assert open_as.get_attribute("title") == user, "the whole name in its title"
    page.keyboard.press("Escape")
    row_item(alpha, "sign-out").click()
    alpha.locator(".server-menu-btn.busy").wait_for()
    assert wait_until(page, "!document.querySelector(\".server-row[data-id='s1'] .server-menu-sign-out\")", 3), "the ⋯ draws its Sign out off while it runs"
    page.evaluate("window.__fakeBridge.answerSignOut()")
    wait_toast(page, page_text(page, "connect.signOutFailedOf", name="Alpha", error="the server said no"), bad=True)
    assert len(bridge_calls(page, "signOut")) == 1, "one call"
    assert wait_until(page, "!document.querySelector('.server-row .server-menu-btn.busy')", 3), "and stopped"
    assert wait_until(page, "!!document.querySelector(\".server-row[data-id='s1'] .server-menu-sign-out\")", 3), "and back where it failed"
    close_toasts(page)
    row_item(alpha, "forget").click()
    ask_yes(page)
    wait_toast(page, page_text(page, "connect.loginOffFailedOf", name="Alpha", error="the key stays"), bad=True)
    close_toasts(page)
    remove_via_menu(alpha)
    ask_yes(page)
    wait_toast(page, page_text(page, "connect.removeFailedOf", name="Alpha", error="no way"), bad=True)
    assert row(page, "Alpha").count() == 1, "the server stays"
    assert alpha.locator(".server-panel").count() == 0, "and no settings opened to say it"


def test_connect_row_menu_remove_hands_the_focus_to_the_next_row(new_context, case, watch, guard):
    """Removing the first of three rows gives the focus to the second's ⋯,
    the row beside it where it stood (AP AppPages v1.2, Block 12)."""
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN), server("s2", "Bravo", NODE2, lan=CABIN_LAN), server("s3", "Charlie", NODE3, remote=OFFICE_REMOTE)]
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE2}}})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    remove_via_menu(row(page, "Alpha"))
    ask_yes(page)
    row(page, "Alpha").wait_for(state="detached")
    assert wait_until(page, "document.activeElement === document.querySelector(\".server-row[data-id='s2'] .server-menu-btn\")", 3), "the focus on Bravo's ⋯"


def test_connect_row_head_is_the_shared_list_row(new_context, case, watch, guard):
    """A server's row draws the shared list row's head (AP AppPages, Block
    14, D27-D): one button, class server-open, holding the icon, the name,
    the address under it and the badges, the ⋯ outside it as the head's
    last item; a server named by its address shows it once; and a redraw of
    the row by a probe that answers, while the ⋯ is open, keeps it open
    with the focus on its item."""
    long_name = "A server with a rather long name for the cabin on the hill"
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN, session="bob"), server("s2", "192.168.1.20:8099", NODE2, lan="http://192.168.1.20:8099/"),
               server("s3", long_name, NODE3, lan=CABIN_LAN, session="a-user-with-a-long-name")]
    answers = {HOME_LAN: {"node": NODE1}, "http://192.168.1.20:8099/": {"node": NODE2}, CABIN_LAN: {"node": NODE3}}
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": answers})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    alpha = row(page, "Alpha")
    shape = alpha.evaluate("""(li) => {
      const head = li.querySelector(':scope > .server-head > .list-row-head'), b = head && head.querySelector(':scope > button.server-open.list-row-open');
      const dots = head && head.querySelector(':scope > details.dots'), summary = dots && dots.querySelector(':scope > summary.server-menu-btn');
      return {head: !!head, button: !!b, last: !!dots && head.lastElementChild === dots, outside: !!summary && !b.contains(summary),
        icon: !!b && !!b.querySelector('.list-row-icon use[href="#icon-servers"]'), name: b && b.querySelector('.server-name').textContent,
        where: b && b.querySelector('.server-where').textContent, flags: b ? [...b.querySelectorAll('.flag')].map((f) => f.textContent.trim()) : [],
        session: b ? b.querySelectorAll('.flag.session-badge.fill-ok').length : 0, nested: b ? b.querySelectorAll('summary, details, button, a').length : -1};
    }""")
    assert shape["head"] and shape["button"] and shape["last"] and shape["outside"], f"the shared head, the ⋯ beside the button: {shape}"
    assert shape["icon"] and shape["name"] == "Alpha" and shape["where"] == "192.168.1.10:8099", f"icon, name and address in the button: {shape}"
    assert STATE[case.lang]["lan"] in shape["flags"] and shape["session"] == 1 and shape["nested"] == 0, f"the badges in the button: {shape}"
    wait_state(page, "192.168.1.20:8099", STATE[case.lang]["lan"])
    assert row(page, "192.168.1.20:8099").locator(".server-where").count() == 0, "a server named by its address shows it once"

    # a long name and several badges: the ⋯ stays right-most, as tall as the row, and nothing runs over the row
    wait_state(page, long_name, STATE[case.lang]["lan"])
    fit = row(page, long_name).evaluate("""(li) => {
      const r = (e) => e.getBoundingClientRect(), head = r(li.querySelector('.list-row-head')), dots = r(li.querySelector('.list-row-head > details.dots')),
        b = r(li.querySelector('.server-open')), summary = r(li.querySelector('.server-menu-btn'));
      return {right: Math.abs(dots.right - head.right) < 1, tall: Math.abs(dots.height - head.height) < 1, beside: b.right <= dots.left + 1,
        inside: [...li.querySelectorAll('.server-open *')].every((e) => r(e).right <= b.right + 1), centred: Math.abs((summary.top + summary.bottom) / 2 - (head.top + head.bottom) / 2) < 2};
    }""")
    assert all(fit.values()), f"the ⋯ right-most and as tall as the row, its button centred, the button's content within it: {fit}"

    # a redraw while the ⋯ is open: the same ⋯, still open, the focus on its item
    row_item(alpha, "info").focus()
    page.evaluate("window.__fakeBridgeConfig.probeMs = 600")  # the probe's answer comes late, so that the row is seen probing
    page.evaluate("""() => {
      const d = document.querySelector(".server-row[data-id='s1'] details.dots");
      window.__dots = d; window.__item = d.querySelector('.server-menu-info');
      probeServer(serverById('s1'));
    }""")
    probing = page_text(page, "connect.state.probing")
    assert wait_until(page, f"[...document.querySelectorAll(\".server-row[data-id='s1'] .flag\")].some((f) => f.textContent.includes({probing!r}))", 3), "the row was drawn again, probing"
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    kept = page.evaluate("""() => {
      const d = document.querySelector(".server-row[data-id='s1'] details.dots");
      return {same: d === window.__dots, open: d.open, item: document.activeElement === window.__item && window.__item.isConnected};
    }""")
    assert kept == {"same": True, "open": True, "item": True}, f"a redraw keeps the ⋯ open with the focus on its item: {kept}"
    page.keyboard.press("Escape")


def test_connect_row_dots_sit_inside_the_rows_frame(new_context, case, watch, guard):
    """A server's row has one frame, the head's (AP AppPages v1.4, Block 21,
    F12): the open button and the ⋯ have no border of their own but the
    hairline between them, the ⋯ is the frame's right end and as tall as
    the row's head inside it, at 390 px as at the other widths, with a short
    and a long name; the ⋯ still shows the tooltip above it."""
    long_name = "A server with a rather long name for the cabin on the hill"
    servers = [server("s1", "Alpha", NODE1, lan=HOME_LAN, session="bob"), server("s3", long_name, NODE3, lan=CABIN_LAN, session="a-user-with-a-long-name")]
    answers = {HOME_LAN: {"node": NODE1}, CABIN_LAN: {"node": NODE3}}
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": answers})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    wait_state(page, long_name, STATE[case.lang]["lan"])
    heights = {}
    for name in ("Alpha", long_name):
        heights[name] = row(page, name).locator(".server-head").bounding_box()["height"]
        frame = row(page, name).evaluate("""(li) => {
          const head = li.querySelector(':scope > .server-head'), open = head.querySelector('.server-open'), sum = head.querySelector('.server-menu-btn');
          const h = head.getBoundingClientRect(), s = sum.getBoundingClientRect(), o = open.getBoundingClientRect();
          const w = (e, side) => parseFloat(getComputedStyle(e)['border' + side + 'Width']);
          return {head: ['Top', 'Right', 'Bottom', 'Left'].every((x) => w(head, x) === 1),
            open: ['Top', 'Right', 'Bottom', 'Left'].every((x) => w(open, x) === 0),
            dots: [w(sum, 'Top'), w(sum, 'Right'), w(sum, 'Bottom')].every((x) => x === 0) && w(sum, 'Left') === 1,
            right: Math.abs(s.right - (h.right - 1)) < 1, tall: Math.abs(s.top - (h.top + 1)) < 1 && Math.abs(s.bottom - (h.bottom - 1)) < 1,
            fills: Math.abs(o.left - (h.left + 1)) < 1 && Math.abs(o.right - s.left) < 1 && Math.abs(o.height - s.height) < 1};
        }""")
        assert all(frame.values()), f"{name}: one frame round the head, the ⋯ its right end as tall as the row: {frame}"
    if case.width == 390:
        assert heights[long_name] > heights["Alpha"] + 1, f"the long name wraps and its row is taller, the ⋯ with it: {heights}"
    alpha = row(page, "Alpha")
    alpha.locator(".server-menu-btn").hover()
    assert wait_until(page, "!!document.getElementById('tooltip')", 5), "the ⋯ shows its tooltip"
    assert tooltip_at(page, ".server-row[data-id='s1'] .server-menu-btn") == "above", "the tooltip stands above the ⋯"
    page.mouse.move(0, 0)


def test_connect_row_icon_is_decorative(new_context, case, watch, guard):
    """A server's row draws its icon as decorative (AP Dropdowns v1.5, Block
    19, D60-A): the icon's span is aria-hidden, with no role, aria-label or
    title, so that axe has no image without a name to find and a screen
    reader reads the row's button from the server's name on, not "Server"
    before it; the icon is drawn all the same, in the row's first place."""
    servers = [server("s1", "Alpha", NODE1, lan=HOME_TLS, session="bob")]
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": {HOME_TLS: {"node": NODE1}}})
    wait_state(page, "Alpha", STATE[case.lang]["lan"])
    alpha = row(page, "Alpha")
    icon = alpha.locator("button.server-open > .list-row-icon")
    assert icon.count() == 1, "the row's button holds the icon's span, first"
    attrs = icon.evaluate("(e) => ({hidden: e.getAttribute('aria-hidden'), role: e.getAttribute('role'), label: e.getAttribute('aria-label'), title: e.getAttribute('title')})")
    assert attrs == {"hidden": "true", "role": None, "label": None, "title": None}, f"the icon is decorative: aria-hidden, no role, no name, no tooltip: {attrs}"
    drawn = icon.locator("svg use[href='#icon-servers']").evaluate("(u) => { const b = u.ownerSVGElement.getBoundingClientRect(); return {w: b.width, h: b.height}; }")
    assert drawn["w"] > 0 and drawn["h"] > 0, f"a decorative icon is still drawn: {drawn}"
    # the button's accessible name, as Playwright reads it from the accessibility tree: the server's name first, never the word the icon had
    button = alpha.locator("button.server-open")
    word = page_text(page, "connect.info.server")
    assert button.and_(alpha.get_by_role("button", name=re.compile(r"^Alpha\b"))).count() == 1, "the button's name starts with the server's name"
    assert button.and_(alpha.get_by_role("button", name=re.compile("^" + re.escape(word) + r"\b"))).count() == 0, f"the button's name does not start with {word!r}"
    assert alpha.get_by_role("img").count() == 0, "the row holds no image for a screen reader"
    assert_axe(page, "a server row with a decorative icon")


def test_connect_row_menu_open_has_no_prompt_over_plain_http(new_context, case, watch, guard):
    """Over plain HTTP, the home network's included, a tap sends no key
    (D36-A, AP ServerTrust D26-A): a login opens the card with no prompt, so
    Open as has no icon; a trade opens the page at once, so it shows the
    key (the page maps the app's `opening` by the address its probe chose)."""
    one, two = "http://home.example.net/", "http://cabin.example.net/"
    servers = [server("s1", "Alpha", NODE1, remote=one, login="anna"), server("s2", "Bravo", NODE2, remote=two, login="bob", session="bob"),
               server("s3", "Charlie", NODE3, lan=HOME_LAN, login="carol"), server("s4", "Delta", NODE4, lan=CABIN_LAN, login="dora", session="dora")]
    answers = {one: {"node": NODE1}, two: {"node": NODE2}, HOME_LAN: {"node": NODE3}, CABIN_LAN: {"node": NODE4}}
    page = open_connect(new_context, guard, watch, {"servers": servers, "answers": answers, "owed": {"s2": True, "s4": True}})
    for name, where in (("Alpha", "remote"), ("Bravo", "remote"), ("Charlie", "lan"), ("Delta", "lan")):
        wait_state(page, name, STATE[case.lang][where])
    assert row_item(row(page, "Alpha"), "open").locator("svg").count() == 0, "no prompt comes: no fingerprint"
    page.keyboard.press("Escape")
    assert row_item(row(page, "Bravo"), "open").locator("use").get_attribute("href") == "#icon-key", "a trade owed opens at once there"
    page.keyboard.press("Escape")
    assert row_item(row(page, "Charlie"), "open").locator("svg").count() == 0, "the home network too: no prompt, no fingerprint"
    page.keyboard.press("Escape")
    assert row_item(row(page, "Delta"), "open").locator("use").get_attribute("href") == "#icon-key", "a trade owed opens at once in the home network too"


# An invitation's link (AP Apartments v1.6, Block 16, D70-A): a link with a
# one-time code and a login name.
CODE = "abcde-fgh23"


def an_invitation(invite=CODE, user="anna", **link):
    """What the app's readLink answers of an invitation's link (Link.kt):
    invite None for a link with the name alone."""
    return {**a_link(**link), **({} if invite is None else {"invite": invite}), "user": user}


def at_invitation(invite=CODE, user="anna"):
    """The fragment the page opens an invitation at, in the form it came."""
    return "#" + ("" if invite is None else f"invite={invite}&") + f"user={user}"


def opened_at(page):
    """The addresses the page asked the app to open."""
    return [c[2] for c in bridge_calls(page, "open")]


def heard(page):
    """What the page's console says from here on."""
    said = []
    page.on("console", lambda m: said.append(m.text))
    return said


def assert_code_nowhere(page, said):
    """The one-time code is in no storage, not in the document and in no console message."""
    kept = page.evaluate("JSON.stringify([{...localStorage}, {...sessionStorage}, document.cookie, document.documentElement.outerHTML, "
                         "[...document.querySelectorAll('input')].map((i) => i.value), window.__fakeBridge.servers])")
    assert CODE not in kept, "the code is kept nowhere"
    assert not [m for m in said if CODE in m], "the code is logged nowhere"


def test_connect_invitation_asks_the_last_question_alone_and_opens_at_it(new_context, case, watch, guard):
    """An invitation's link to a new server is proven as any link, and then
    asked "only the link says it is yours" in place of the password sheet;
    the server is saved and opened at #invite=…&user=…, and the code is
    kept and logged nowhere. No at the question saves and opens nothing."""
    page = open_connect(new_context, guard, watch, {"servers": [], "answers": {LINK_LAN: a_box()}})
    said = heard(page)
    give = f"window.__fakeBridge.link({json.dumps(an_invitation())})"
    page.evaluate(give)
    page.locator("#link-dialog").wait_for(state="visible")
    assert page.locator("#link-text").inner_text() == page_text(page, "connect.invite.text", user="anna")
    page.locator("#link-add").click()
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.invite.linkOnly")
    assert not page.locator("#signin-dialog").is_visible(), "no password sheet"
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "save") == [] and opened_at(page) == []

    page.evaluate(give)
    page.locator("#link-add").click()
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [f"{LINK_LAN}#invite={CODE}&user=anna"]
    assert len(bridge_calls(page, "save")) == 1
    assert bridge_calls(page, "signInStart") == [], "nothing signs in"
    assert CODE not in json.dumps(bridge_calls(page, "save")), "the code is no part of what is saved"
    assert_code_nowhere(page, said)


def test_connect_invitation_typed_into_add_leaves_no_code(new_context, case, watch, guard):
    """An invitation's link pasted into Add goes the same way, and the field
    is emptied; a name is percent-encoded in the fragment."""
    user = "a+b@example.invalid"
    config = {"servers": [], "answers": {LINK_LAN: a_box()}, "links": {LINK: an_invitation(user=user)}}
    page = open_connect(new_context, guard, watch, config)
    said = heard(page)
    open_add(page)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [f"{LINK_LAN}#invite={CODE}&user=a%2Bb%40example.invalid"]
    assert wait_until(page, "document.getElementById('add-address').value === ''", 5)
    assert_code_nowhere(page, said)


@pytest.mark.parametrize("invite", [CODE, "", None])
def test_connect_invitation_of_a_saved_server_opens_it(new_context, case, watch, guard, invite):
    """For a server the app has, an invitation asks a question of its own,
    never opening without a tap, and opens that entry at the fragment, at its
    own address, not the link's; Cancel opens nothing."""
    saved = server("s1", "Cabin", NODE2, lan=LINK_REMOTE)
    config = {"servers": [saved], "answers": {LINK_REMOTE: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    said = heard(page)
    give = f"window.__fakeBridge.link({json.dumps(an_invitation(invite=invite))})"
    page.evaluate(give)
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.invite.open", name="Cabin", user="anna")
    assert opened_at(page) == [], "nothing opens without a tap"
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert opened_at(page) == []
    page.evaluate(give)
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [LINK_REMOTE + at_invitation(invite)]
    assert not page.locator("#link-dialog").is_visible()
    assert bridge_calls(page, "save") == [] and not probed_address(page, LINK_LAN), "nothing of the link is asked or saved"
    assert_code_nowhere(page, said)


def test_connect_invitation_of_another_key_than_the_saved_one_is_refused(new_context, case, watch, guard):
    """A saved server's node with another CA key in the link: the code goes to no server."""
    saved = {**server("s1", "Cabin", NODE2, lan=LINK_REMOTE), "ca_fingerprint": CA2}
    config = {"servers": [saved], "answers": {LINK_REMOTE: {"node": NODE2, "ca": CA2}}}
    page = open_connect(new_context, guard, watch, config)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    wait_toast(page, page_text(page, "connect.invite.caOther", name="Cabin"), bad=True)
    assert opened_at(page) == [] and bridge_calls(page, "save") == []


def test_connect_invitation_of_a_judged_server_is_refused(new_context, case, watch, guard):
    """A link whose server's answer was judged and added nothing is barred for
    a day (D59-D), an invitation of it too, which has no sheet to bar."""
    page = open_new_server(new_context, guard, watch, links={LINK: a_link()})
    open_add(page)
    add_typed(page, LINK)
    page.locator("#link-add").click()
    sign_new(page, "not-the-password", nobody())
    signin_says(page, page_text(page, "connect.signin.notOpened", address="192.168.1.60:62910"))
    page.locator("#signin-cancel").click()
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#link-add").click()
    wait_toast(page, page_text(page, "connect.link.unshown"), bad=True)
    assert not page.locator("#move-dialog").is_visible()
    assert bridge_calls(page, "save") == [] and opened_at(page) == []


PLAIN = "http://192.168.1.60:8099/"


def test_connect_invitation_of_a_server_saved_plain_is_refused(new_context, case, watch, guard):
    """A saved server reached without encryption takes no invitation: nothing
    is asked, probed with it or opened, whatever CA key the link names."""
    config = {"servers": [server("s1", "Cabin", NODE2, lan=PLAIN)], "answers": {PLAIN: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    wait_toast(page, page_text(page, "connect.invite.plain", name="Cabin"), bad=True)
    assert opened_at(page) == [] and not page.locator("#move-dialog").is_visible()
    assert not [c for c in bridge_calls(page) if CODE in json.dumps(c)], "no call of the app's has the code"
    assert_code_nowhere(page, said)


def test_connect_invitation_answered_over_plain_is_refused(new_context, case, watch, guard):
    """A server with an https:// address as well, where the plain one alone
    answers: the code does not go over it."""
    saved = server("s1", "Cabin", NODE2, lan=PLAIN, remote=LINK_REMOTE)
    config = {"servers": [saved], "answers": {PLAIN: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#move-yes").click()
    wait_toast(page, page_text(page, "connect.invite.plain", name="Cabin"), bad=True)
    assert opened_at(page) == []


def test_connect_invitation_goes_over_https_where_both_answer(new_context, case, watch, guard):
    """A guest at home, where the plain address answers and the https:// one
    too: the invitation is opened at the latter."""
    saved = server("s1", "Cabin", NODE2, lan=PLAIN, remote=LINK_REMOTE)
    config = {"servers": [saved], "answers": {PLAIN: {"node": NODE2}, LINK_REMOTE: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [LINK_REMOTE + at_invitation()]


def test_connect_invitation_of_another_learned_key_is_refused(new_context, case, watch, guard):
    """A learned CA key, which the page is told of without its fingerprint: the
    app compares the link's and refuses."""
    saved = {**server("s1", "Cabin", NODE2, lan=LINK_REMOTE), "ca_learned": True}
    config = {"servers": [saved], "answers": {LINK_REMOTE: {"node": NODE2}}, "learned": {"s1": CA2}}
    page = open_connect(new_context, guard, watch, config)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#move-yes").click()
    wait_toast(page, page_text(page, "connect.invite.caOther", name="Cabin"), bad=True)
    assert [c[3] for c in bridge_calls(page, "open")] == [{"ca": CA1}], "the app is given the link's key to compare"


def test_connect_invitation_of_a_server_that_does_not_answer(new_context, case, watch, guard):
    """The server is said not to answer, and nothing is opened."""
    config = {"servers": [server("s1", "Cabin", NODE2, lan=LINK_REMOTE)], "answers": {}}
    page = open_connect(new_context, guard, watch, config)
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#move-yes").click()
    wait_toast(page, page_text(page, "connect.unreachable", name="Cabin"), bad=True)
    assert opened_at(page) == []
    assert_code_nowhere(page, said)


def test_connect_invitation_with_the_name_alone(new_context, case, watch, guard):
    """A link with the name alone is a guest's who signs in already: at a new
    server the password sheet as for any link, the name filled in, so that a
    stranger's page is not opened to ask for the password; "I sign in another
    way" asks the link's warning, and the server is opened at #user=…."""
    page = open_new_server(new_context, guard, watch)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation(invite=None))})")
    page.locator("#link-add").click()
    page.locator("#signin-dialog").wait_for(state="visible")
    assert page.locator("#signin-dialog #login-user").input_value() == "anna"
    assert not page.locator("#move-dialog").is_visible() and bridge_calls(page, "save") == [] and opened_at(page) == []
    page.locator("#signin-other").click()
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.signin.linkOnly")
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [f"{LINK_LAN}#user=anna"]


def test_connect_invitation_while_another_server_opens(new_context, case, watch, guard):
    """An invitation that comes while an opening is under way says so, and is
    not dropped in silence."""
    config = {"servers": [server("s1", "Cabin", NODE2, lan=LINK_REMOTE)], "answers": {LINK_REMOTE: {"node": NODE2}}}
    page = open_connect(new_context, guard, watch, config)
    assert wait_until(page, "document.querySelector('.server-row .server-open') !== null", 5)
    # an opening that does not end, as while the phone asks for a fingerprint
    page.evaluate("() => { window.opens = 0; window.massimo.open = () => { window.opens++; return new Promise(() => {}); }; }")
    page.locator(".server-row .server-open").click()
    assert wait_until(page, "window.opens === 1", 10), "the row's opening is under way"
    page.evaluate(f"window.__fakeBridge.link({json.dumps(an_invitation())})")
    page.locator("#move-yes").click()
    wait_toast(page, page_text(page, "connect.invite.busy"), bad=True)
    assert page.evaluate("window.opens") == 1


# An invitation's link to the server on this phone itself.


def own_invitation(invite=CODE):
    """An invitation's link that names the phone's own server."""
    return an_invitation(invite=invite, node=CORE_NODE, ca=OWN_CA, name="Phone", addresses=(OWN_LAN,))


def own_tls_entry():
    """The list's entry of the phone's own server at the loopback over TLS, under its CA."""
    return dict(server("s1", "Kitchen", CORE_NODE, lan=OWN_LOOPBACK_TLS), ca_fingerprint=OWN_CA)


def invitation_sheet(page, name):
    """The question of an invitation of the phone's own server, which the app keeps as name."""
    page.locator("#move-dialog").wait_for(state="visible")
    assert page.locator("#move-text").inner_text() == page_text(page, "connect.invite.open", name=name, user="anna")
    assert page.locator("#move-yes").inner_text() == page_text(page, "connect.invite.yes")


@pytest.mark.parametrize("invite", [CODE, "", None])
def test_connect_core_server_invitation_opens_this_phone_at_it(new_context, case, watch, guard, invite):
    """An invitation's link of the phone's own server, saved at the loopback over TLS, asks whom it signs in and opens the
    server at the invitation's fragment in the form it came, after the tap alone; the link's address is not asked."""
    page = open_connect(new_context, guard, watch, own_config(servers=[own_tls_entry()]))
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(own_invitation(invite))})")
    invitation_sheet(page, "Kitchen")
    assert opened_at(page) == [], "nothing opens without a tap"
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    assert opened_at(page) == [OWN_LOOPBACK_TLS + at_invitation(invite)]
    assert bridge_calls(page, "open")[0][3] == {"ca": OWN_CA}, "the app compares the link's CA key"
    assert page.locator("#link-dialog").is_hidden() and probes_started(page, OWN_LAN) == 0
    assert_code_nowhere(page, said)


@pytest.mark.parametrize("saved", [True, False], ids=["saved", "not-saved"])
def test_connect_core_server_invitation_cancelled(new_context, case, watch, guard, saved):
    """Cancel at the question opens and saves nothing, and the code is kept nowhere."""
    page = open_connect(new_context, guard, watch, own_config(servers=[own_tls_entry()] if saved else []))
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(own_invitation())})")
    invitation_sheet(page, "Kitchen" if saved else page_text(page, "connect.coreName"))
    page.locator("#move-no").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    assert bridge_calls(page, "save") == [] and opened_at(page) == []
    assert_code_nowhere(page, said)


def assert_invitation_opened(page, sid=None):
    """The one opening is at the loopback's address with the invitation's fragment, the link's CA key with it."""
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'open')", 5), "opened"
    sid = sid or page.evaluate("window.__fakeBridge.servers[0].id")
    assert bridge_calls(page, "open") == [["open", sid, CORE_URL + at_invitation(), {"ca": OWN_CA}]]


@pytest.mark.parametrize("saved", [True, False], ids=["saved", "not-saved"])
def test_connect_core_server_invitation_opens_this_phone_over_its_loopback(new_context, case, watch, guard, saved):
    """The usual case: This phone at its plain loopback, saved already or saved now, is opened at the invitation's fragment
    after the tap, since nothing sent there leaves the phone; the code is kept nowhere."""
    entries = [server("s1", "Kitchen", CORE_NODE, lan=CORE_URL)] if saved else []
    page = open_connect(new_context, guard, watch, own_config(servers=entries))
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(own_invitation())})")
    invitation_sheet(page, "Kitchen" if saved else page_text(page, "connect.coreName"))
    assert opened_at(page) == [], "nothing opens without a tap"
    page.locator("#move-yes").click()
    assert_invitation_opened(page)
    assert [c[1]["lan"] for c in bridge_calls(page, "save")] == ([] if saved else [CORE_URL]), "nothing saved at another address"
    assert_code_nowhere(page, said)


@pytest.mark.parametrize("entry", ["lan-alone", "beside-the-loopback"])
def test_connect_core_server_invitation_takes_the_loopback_before_the_network(new_context, case, watch, guard, entry):
    """An entry of the phone's server at a plain address of the network is moved to the loopback, as the card's button does;
    one that has both is opened at the loopback, whichever its probe found first."""
    saved = server("s1", "Kitchen", CORE_NODE, lan=OWN_PLAIN, remote=CORE_URL if entry != "lan-alone" else "")
    page = open_connect(new_context, guard, watch, own_config(servers=[saved]))
    said = heard(page)
    page.evaluate(f"window.__fakeBridge.link({json.dumps(own_invitation())})")
    invitation_sheet(page, "Kitchen")
    page.locator("#move-yes").click()
    assert_invitation_opened(page, "s1")
    assert_code_nowhere(page, said)


def test_connect_core_server_invitation_recognised_by_the_probe(new_context, case, watch, guard):
    """The server comes to run while the link's question is open: judged again after the probes, the page asks the
    invitation's question, and keeps the invitation through it."""
    page = open_connect(new_context, guard, watch, own_config(core={"mode": "off", "lan": True}, pending=[own_invitation()]))
    said = heard(page)
    page.locator("#link-dialog").wait_for(state="visible")
    page.evaluate("(url) => Object.assign(window.__fakeBridge.core, { mode: 'permanent', running: true, address: '127.0.0.1:8099', url })",
                  CORE_URL)
    page.locator("#link-add").click()
    invitation_sheet(page, page_text(page, "connect.coreName"))
    assert page.locator("#signin-dialog").is_hidden()
    page.locator("#move-yes").click()
    assert_invitation_opened(page)
    assert [c[1]["lan"] for c in bridge_calls(page, "save")] == [CORE_URL]
    assert_code_nowhere(page, said)


def test_connect_core_server_invitation_beside_an_opening_shares_the_save(new_context, case, watch, guard):
    """An invitation answered while This phone is being opened for another ask saves it once, and does not take that
    opening, which has no fragment, for its own."""
    page = open_connect(new_context, guard, watch, own_config(holdSave=True))
    name = page_text(page, "connect.coreName")
    add_typed(page, OWN_LAN)
    own_sheet(page)
    page.evaluate("(link) => window.__fakeBridge.link(link)", own_invitation())
    assert wait_until(page, "window.sheets.waiting.length === 1", 5)
    page.locator("#move-yes").click()
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'save')", 5), "the first opening is under way"
    invitation_sheet(page, name)
    page.locator("#move-yes").click()
    page.locator("#move-dialog").wait_for(state="hidden")
    page.evaluate("window.__fakeBridge.answerSave()")
    # which of the two opens first is timing: the invitation's is opened at its fragment, or said to be in the way, as for
    # any server while another opens
    busy = json.dumps(page_text(page, "connect.invite.busy"))
    assert wait_until(page, "window.__fakeBridge.calls.filter((c) => c[0] === 'open').length === 2"
                            f" || document.body.innerText.includes({busy})", 5)
    opens = opened_at(page)
    assert opens[0] == CORE_URL and opens[1:] in ([], [CORE_URL + at_invitation()]), opens
    assert [c[1]["lan"] for c in bridge_calls(page, "save")] == [CORE_URL], "saved once"
