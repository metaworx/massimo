# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System info, the page of ☰ (ui/src/sysinfo/), from GET
/api/v1/system: the server's version and what it was built with, its
start and clock, the certificate (or a proxy's), how it was installed,
the computer, the processors the server uses and the password checks it
runs at once, its full name and the interfaces it listens on, and the
address the server sees this browser at; first as the test server
answers, in a terminal without TLS on the loopback, then stubbed boxes;
the fold of the box's CA, its certificate offered only on the systems
that apply its name limit; and the fold Credits and licences, fetched once from /ui/credits.json
(internal/credits), an answer after the page was left or after a
sign-out changing nothing."""
import base64
import hashlib
import json
import os
import re
import ssl
import time

import pytest

from helpers import (OPERATOR_PASSWORD, answered, frames, hold, page_text, pause_clock, released, safe_route, scroll_width, settled, show_view,
                     sign_off, sign_out, wait_held, wait_until, sign_in, INFO_PENDING, INFO_UNREAD, nothing_busy, own_page)

OTHER = {"en": "Other: by hand, a container or another supervisor",
         "de": "Andere: von Hand, ein Container oder ein anderer Supervisor"}
APT = {"en": "Debian package (apt)", "de": "Debian-Paket (apt)"}
NO_TLS = {"en": "none, plain HTTP", "de": "keins, einfaches HTTP"}
PASSWORDS = {"en": "2 at once, 8 may wait", "de": "2 auf einmal, 8 dürfen warten"}

BOX = {"version": "massimo v0.0.1-test (go1.26.0, linux/arm64)", "started_at": "2026-11-13T08:00:00+01:00",
       "tls": {"source": "self-signed", "names": ["massimo.local"], "not_after": "2027-11-13T08:00:00+01:00",
               "fingerprint": "00", "self_signed": True},
       "install": "apt", "os": "linux", "os_name": "Debian GNU/Linux 13 (trixie)", "arch": "arm64",
       "cpus": 2, "password_slots": 2, "password_queue": 8,
       "hostname": "massimo-box", "client_ip": "192.0.2.20"}


def cell(page, name):
    return page.locator("#info-" + name).inner_text().strip()


def tls_lines(page):
    """The certificate row's lines, where a proxy serves the page."""
    return page.evaluate("[...document.querySelectorAll('#info-tls div')].map((d) => d.textContent.trim())")


def test_system_info_of_the_test_server(page, case):
    """The test server: its version, a start, no certificate, "other" as
    the installation, the computer, and the loopback as this browser's
    address; the card shown, nothing overflowing."""
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-client').textContent !== '–'", 5), "System Info filled"
    short = page.evaluate("state.version.replace(/^massimo\\s+/, '').split(/\\s/)[0]")
    assert cell(page, "version") == short, "the server's version"
    assert cell(page, "started") not in ("", "–"), "when the server started"
    assert cell(page, "tls") == NO_TLS[case.lang], "no certificate without TLS"
    assert cell(page, "install") == OTHER[case.lang], "run from a terminal: other"
    system = page.evaluate("api('GET', 'api/v1/system')")
    assert cell(page, "system").endswith(" · " + system["arch"]), "the operating system and the processor"
    # the processors the server uses, and the password gate's slots, a
    # processor each up to four, and its places, as the server says them
    assert system["cpus"] >= 1 and cell(page, "cpus") == str(system["cpus"]), "the processors the server uses"
    assert system["password_slots"] == min(system["cpus"], 4) and system["password_queue"] == 8, "the gate's slots and places"
    expected = page.evaluate("(p) => t('sysinfo.passwordChecksValue', p)",
                             {"slots": system["password_slots"], "queue": system["password_queue"]})
    assert cell(page, "passwords") == expected, "the password checks at once and the callers that may wait"
    assert cell(page, "host") not in ("", "–"), "the host's name"
    assert page.locator("#info-host strong").count() == 1, "the host's own name bold"
    assert cell(page, "client") == "127.0.0.1", "the address the server sees this browser at"
    assert cell(page, "now") not in ("", "–"), "the server's clock"
    # the API on 127.0.0.1 alone: the loopback's line, its address marked
    assert "127.0.0.1*" in cell(page, "addrs") and page.locator("#info-addrs .sys-note").count() == 1, \
        "the loopback the API listens on, marked and explained"
    assert page.locator("#sys-info").is_visible(), "the tile shown without expert mode"
    assert scroll_width(page) <= case.width, "no horizontal scroll with System Info"
    show_view(page, "tiles")


def test_system_info_app_link(page, case, watch):
    """The fold Add to the Android app (AP ServerTrust, Block 10): read as
    it opens. The test server, on the loopback alone, has no address for a
    phone and says so; a server that has one shows the link, copyable, and
    the picture of its code; a read that fails says why, with Try again."""
    show_view(page, "info")
    page.locator("#app-link-info > summary").click()
    page.locator("#app-link-none").wait_for()
    assert page.locator("#app-link-none").inner_text() == page_text(page, "applink.none")
    assert page.locator("#app-link-qr").count() == 0
    page.locator("#app-link-info > summary").click()

    link = "https://app.massimo.metaworx.ch/add#v=1&n=01999999-0000-7000-8000-000000000001&a=https://heating.example.invalid/&name=box"
    qr = "data:image/svg+xml;base64," + base64.b64encode(
        b'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" width="40" height="40"><rect width="10" height="10"/></svg>').decode()
    failing = [True]

    def handle(route):
        if failing[0]:
            route.fulfill(status=500, content_type="application/json", body=json.dumps({"error": "broken"}))
        else:
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"link": link, "qr": qr, "addresses": ["https://heating.example.invalid/"]}))
    safe_route(page, "**/api/v1/app-link", handle)
    watch.expected.append(("/api/v1/app-link", 500))
    page.locator("#app-link-info > summary").click()
    retry = page.locator("#app-link-retry")
    retry.wait_for()
    failing[0] = False
    retry.click()
    page.locator("#app-link-qr").wait_for()
    assert page.locator("#app-link-qr").get_attribute("alt") == page_text(page, "applink.qrAlt")
    assert page.locator("#app-link-url a").inner_text() == link
    assert page.locator("#app-link-url .copy-icon").count() == 1, "the link copies"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the link"
    show_view(page, "tiles")


def test_system_info_app_link_why(page, case):
    """Where the proxy's certificate is why the server has no address, the
    fold says so (D55-A): several hosts, or a wildcard alone."""
    show_view(page, "info")
    answer = [{"link": "", "qr": "", "addresses": [], "why": "proxy_cert_several"}]

    def handle(route):
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answer[0]))
    safe_route(page, "**/api/v1/app-link", handle)
    page.locator("#app-link-info > summary").click()
    page.locator("#app-link-none").wait_for()
    assert page.locator("#app-link-none").inner_text() == page_text(page, "applink.noneSeveral")
    assert "MASSIMO_PUBLIC_URL" in page.locator("#app-link-none").inner_text()
    page.locator("#app-link-info > summary").click()
    answer[0] = {"link": "", "qr": "", "addresses": [], "why": "proxy_cert_wildcard"}
    page.locator("#app-link-info > summary").click()
    page.wait_for_function(
        "(t) => document.querySelector('#app-link-none')?.textContent === t",
        arg=page_text(page, "applink.noneWildcard"))
    assert scroll_width(page) <= case.width, "no horizontal scroll with the reason"
    page.locator("#app-link-info > summary").click()
    show_view(page, "tiles")


def certificate_print(pem):
    """A PEM certificate's SHA-256 as browsers show it."""
    digest = hashlib.sha256(ssl.PEM_cert_to_DER_cert(pem)).hexdigest().upper()
    return "SHA256:" + ":".join(digest[i:i + 2] for i in range(0, len(digest), 2))


def test_system_info_ca(page, case):
    """The fold of the box's CA (AP ServerTrust, Block 9) of the test
    server: the certificate's and the key's fingerprint and the name limit
    as the server says them, what an installed CA can do, the check against
    massimo tls show, and the download, whose bytes are the CA certificate."""
    show_view(page, "info")
    page.locator("#ca-info > summary").click()
    page.locator("#ca-download").wait_for()
    ca = page.evaluate("api('GET', 'api/v1/system')")["ca"]
    assert page.locator("#ca-fingerprint").inner_text() == ca["fingerprint"], "the certificate's fingerprint"
    assert page.locator("#ca-key-fingerprint").inner_text() == ca["key_fingerprint"], "the key's fingerprint"
    facts = page.locator("#ca-info .kv").inner_text()
    assert ", ".join(ca["names"]) in facts and ", ".join(ca["addresses"]) in facts, f"the name limit ({facts!r})"
    assert page.locator("#ca-can").inner_text() == page_text(page, "sysinfo.caCan"), "what an installed CA can do"
    assert "massimo tls show" in page.locator("#ca-check").inner_text(), "the check on the server"
    link = page.locator("#ca-download")
    assert link.get_attribute("href") == "ca.crt" and link.get_attribute("download") is None, "a plain link"
    with page.expect_download() as started:
        link.click()
    with open(started.value.path(), encoding="ascii") as f:
        pem = f.read()
    assert certificate_print(pem) == ca["fingerprint"], "the download is the CA certificate"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the CA"
    page.locator("#ca-info > summary").click()
    show_view(page, "tiles")


# What a browser says of itself: its user agent and its touch points.
IOS = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) "
MAC = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) "
CHROME = "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"
BROWSERS = (
    ("Windows", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) " + CHROME, 0, "ca-download"),
    ("macOS Safari", MAC + "Version/27.2 Safari/605.1.15", 0, "ca-download"),
    ("desktop Linux", "Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0", 0, "ca-download"),
    ("Safari on iOS 27", IOS + "Version/27.0 Mobile/15E148 Safari/604.1", 5, "ca-ios"),
    ("an iPad as a Mac, iPadOS 27", MAC + "Version/27.0 Safari/605.1.15", 5, "ca-ios"),
    ("Safari on iOS 26", IOS + "Version/26.0 Mobile/15E148 Safari/604.1", 5, "ca-not-here"),
    ("Chrome on iOS", IOS + "CriOS/158.0.0.0 Mobile/15E148 Safari/604.1", 5, "ca-not-here"),
    ("ChromeOS", "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) " + CHROME, 0, "ca-not-here"),
    ("Chrome on Android", "Mozilla/5.0 (Linux; Android 10; K) " + CHROME, 5, "ca-android"),
    ("Firefox on Android", "Mozilla/5.0 (Android 17; Mobile; rv:163.0) Gecko/163.0 Firefox/163.0", 5, "ca-android"),
    ("Android asking for desktop pages", "Mozilla/5.0 (X11; Linux x86_64) " + CHROME, 5, "ca-not-here"),
)
CA = {"fingerprint": "SHA256:" + ":".join(["AB"] * 32), "key_fingerprint": "SHA256:" + "k" * 43, "not_after": "2036-11-13T08:00:00Z",
      "names": ["massimo-box", ".local", "home.arpa", "localhost"], "not_below": [".massimo-box"],
      "addresses": ["10.0.0.0/8", "192.168.0.0/16", "fe80::/10"], "download": True}


def test_system_info_ca_offered_where_its_limit_holds(page, case):
    """The CA's certificate is offered only where its name limit was seen
    applied (D34-C): the facts everywhere, the download on Windows, macOS,
    desktop Linux and Safari on iOS 27, with iOS's own step there; on
    Android the app and no installation; nothing in the app, and behind a
    reverse proxy the server's own address. A server without a CA has no
    fold."""
    box = dict(BOX, ca=dict(CA))
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    summary = page.locator("#ca-info > summary")
    summary.wait_for()

    def opened(shown):
        summary.click()
        page.locator("#" + shown).wait_for()
        assert page.locator("#ca-fingerprint").inner_text() == CA["fingerprint"], "the facts"
        offered = shown in ("ca-download", "ca-ios")
        for name in ("ca-download", "ca-can", "ca-check"):
            assert page.locator("#" + name).count() == (1 if offered else 0), f"{name} with {shown}"
        assert page.locator("#ca-ios").count() == (1 if shown == "ca-ios" else 0), f"iOS's step with {shown}"
        firefox = offered and "Firefox/" in page.evaluate("navigator.userAgent")
        assert page.locator("#ca-firefox").count() == (1 if firefox else 0), f"Firefox's dialog with {shown}"
        assert scroll_width(page) <= case.width, f"no horizontal scroll with {shown}"
        summary.click()
        page.locator("#ca-fingerprint").wait_for(state="detached")

    for name, agent, touch, shown in BROWSERS:
        page.evaluate("""([agent, touch]) => {
            Object.defineProperty(navigator, 'userAgent', {get: () => agent, configurable: true});
            Object.defineProperty(navigator, 'maxTouchPoints', {get: () => touch, configurable: true});
            Object.defineProperty(navigator, 'userAgentData', {get: () => undefined, configurable: true});
        }""", [agent, touch])
        opened(shown)
    page.evaluate("delete navigator.userAgent; delete navigator.maxTouchPoints; delete navigator.userAgentData")
    page.evaluate("window.massimo = {token: () => null, setToken: () => {}}")
    opened("ca-app")
    page.evaluate("delete window.massimo")

    show_view(page, "tiles")
    box["ca"]["download"] = False
    show_view(page, "info")
    summary.click()
    page.locator("#ca-proxied").wait_for()
    assert page.locator("#ca-download").count() == 0, "no download behind a proxy"
    summary.click()
    show_view(page, "tiles")
    del box["ca"]
    show_view(page, "info")
    page.locator("#ca-info").wait_for(state="detached")
    page.unroute("**/api/v1/system")
    show_view(page, "tiles")


def test_system_info_of_a_debian_box(page, case):
    """A stubbed Debian box behind TLS: the version split, the certificate,
    the Debian package, the distribution with the processor, the processors
    the server uses and its password checks at once, a dash for those of a
    server without a store; a package manager the page has no text for is
    named as the server names it."""
    box = dict(BOX)
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-client').textContent === '192.0.2.20'", 5), "System Info filled"
    assert cell(page, "version") == "v0.0.1-test", "the short version"
    assert cell(page, "built") == "go1.26.0, linux/arm64", "what it was built with"
    assert cell(page, "tls").startswith("self-signed · massimo.local · "), "the certificate's source, names and expiry"
    assert cell(page, "install") == APT[case.lang], "the Debian package"
    assert cell(page, "system") == "Debian GNU/Linux 13 (trixie) · arm64", "the distribution and the processor"
    assert cell(page, "cpus") == "2", "the processors the server uses"
    assert cell(page, "passwords") == PASSWORDS[case.lang], "two password checks at once, eight that may wait"
    assert cell(page, "host") == "massimo-box", "the host's name"
    assert scroll_width(page) <= case.width, "no horizontal scroll with a long certificate line"
    show_view(page, "tiles")
    box["install"] = "dnf"
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-install').textContent === 'dnf'", 5), \
        "a package manager without a text, as the server names it"
    # a server without a store runs no password check: no slots, a dash
    show_view(page, "tiles")
    box.update(password_slots=0, password_queue=0)
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-passwords').textContent === '–'", 5), \
        "no password checks without a store: a dash"
    assert cell(page, "cpus") == "2", "the processors are the server's all the same"
    page.unroute("**/api/v1/system")
    show_view(page, "tiles")


PROXIED = {"en": "(proxied)", "de": "(über Proxy)"}
UNTRUSTED = {"en": "not trusted", "de": "nicht vertrauenswürdig"}
AHEAD = {"en": "3 min ahead of this browser", "de": "3 min vor diesem Browser"}
ALL = {"en": "The web interface listens on all of them, port 8099.", "de": "Die Weboberfläche hört auf alle, Port 8099."}


def test_system_details_behind_a_proxy(page, case):
    """A stubbed box behind a trusted proxy: the server's clock three
    minutes ahead, ticking, in its zone; the full name with the host bold;
    an interface a line, the MAC first, the web interface's address marked
    and explained; the proxy's certificate, "(proxied)", with the address
    the proxy serves; then the web interface on every address."""
    now = time.strftime("%Y-%m-%dT%H:%M:%S+00:00", time.gmtime(time.time() + 180))
    box = dict(BOX, tls=None, now=now, time_zone="Europe/Zurich", fqdn="massimo-box.example.net", api_port=8099,
               interfaces=[{"name": "eth0", "mac": "02:00:00:00:00:01", "addresses": [{"ip": "192.0.2.8", "api": True}, {"ip": "192.0.2.31"}]},
                           {"name": "wg0", "addresses": [{"ip": "10.8.0.2"}]}],
               proxy={"proto": "https", "host": "massimo.example.net", "port": 443,
                      "certificate": {"source": "proxy", "names": ["massimo.example.net"], "not_after": "2027-02-10T12:00:00Z",
                                      "fingerprint": "00", "self_signed": False, "issuer": "Example CA", "trusted": False,
                                      "checked_at": "2026-11-13T09:50:02+01:00"}})
    box.pop("tls")
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-client').textContent === '192.0.2.20'", 5), "System Info filled"
    clock = cell(page, "now")
    assert "Europe/Zurich" in clock and AHEAD[case.lang] in clock, f"the server's clock in its zone, ahead ({clock!r})"
    page.wait_for_timeout(1200)
    assert cell(page, "now") != clock, "the clock ticks"
    assert page.locator("#info-host strong").inner_text() == "massimo-box" and cell(page, "host") == "massimo-box.example.net", \
        "the full name, the host bold"
    lines = page.locator("#info-addrs .sys-iface")
    assert lines.count() == 2, "an interface a line"
    assert lines.nth(0).inner_text().split() == ["eth0", "02:00:00:00:00:01", "192.0.2.8*,", "192.0.2.31"], \
        "the name, the MAC, then the addresses, the API's marked"
    assert lines.nth(1).inner_text().split() == ["wg0", "10.8.0.2"], "the name and the addresses where there is no MAC"
    # the start as the clock reads it: to the second, the zone, the uptime
    # after it; both times in this browser's zone on hover
    started = cell(page, "started")
    assert re.search(r"\d\d:\d\d:\d\d Europe/Zurich", started) and started.split("Europe/Zurich", 1)[1].strip(), \
        f"the start to the second, its zone, then the uptime ({started!r})"
    zone = page.evaluate("Intl.DateTimeFormat().resolvedOptions().timeZone")
    for name in ("started", "now"):
        title = page.locator("#info-" + name).get_attribute("title") or ""
        assert zone in title and re.search(r"\d\d:\d\d:\d\d", title), f"the {name} time in this browser's zone on hover ({title!r})"
    assert "8099" in page.locator("#info-addrs .sys-note").inner_text(), "the asterisk explained, with the port"
    cert, served = tls_lines(page)[:2]
    parts = cert.removesuffix(" " + PROXIED[case.lang]).split(" · ")
    assert parts[0] == "massimo.example.net" and parts[2].endswith("Example CA") and parts[3] == UNTRUSTED[case.lang] \
        and cert.endswith(" " + PROXIED[case.lang]), f"the proxy's certificate: names, expiry, issuer, not trusted, proxied ({cert!r})"
    assert served == "https://massimo.example.net", "the address the proxy serves"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the details"
    show_view(page, "tiles")
    box["interfaces"] = [{"name": "eth0", "mac": "02:00:00:00:00:01", "addresses": [{"ip": "192.0.2.8", "api": True}, {"ip": "192.0.2.31", "api": True}]}]
    box["proxy"] = {"proto": "https", "host": "massimo.example.net", "port": 443}
    show_view(page, "info")
    assert wait_until(page, "document.querySelector('#info-addrs .sys-note') && !document.getElementById('info-addrs').textContent.includes('*')", 5), \
        "the web interface everywhere: no asterisk"
    assert page.locator("#info-addrs .sys-note").inner_text() == ALL[case.lang], "the note says so instead"
    cert, served = tls_lines(page)[:2]
    assert cert.endswith(" " + PROXIED[case.lang]) and served == "https://massimo.example.net", \
        "a certificate not read yet, proxied all the same"
    page.unroute("**/api/v1/system")
    show_view(page, "tiles")


def run_reads(page, asked, n, seconds=5):
    """The page's clock moved on, one reading's pace (2 s) at a time,
    until asked has n entries, for seconds (scaled)."""
    def look():
        if len(asked) < n:
            page.clock.run_for(2000)
        return len(asked)

    came, _ = settled(page, look, lambda got: got >= n, seconds)
    return came


@pytest.mark.clock
def test_proxy_certificate_followed(page, case):
    """A proxy's certificate the server has not read yet: "being read…",
    asked for again every 2 s until it is read, then shown; one that stays
    unread, "could not be read" after the last of 15 tries. The address
    the proxy serves is a link to a new window and copies by its icon."""
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    box = dict(BOX, now=time.strftime("%Y-%m-%dT%H:%M:%S+00:00", time.gmtime()), time_zone="UTC", interfaces=[],
               proxy={"proto": "https", "host": "massimo.example.net", "port": 443})
    box.pop("tls")
    read = {"source": "proxy", "names": ["massimo.example.net"], "not_after": "2027-02-10T12:00:00Z", "fingerprint": "00",
            "self_signed": False, "issuer": "Example CA", "trusted": True, "checked_at": "2026-11-13T09:50:02+01:00"}
    asked = []

    def answer(route):
        asked.append(1)
        body = dict(box, proxy=dict(box["proxy"], certificate=read)) if len(asked) >= 3 else box
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
    safe_route(page, "**/api/v1/system", answer)
    try:
        show_view(page, "info")
        assert wait_until(page, "document.getElementById('info-tls').textContent.includes(%r)" % INFO_PENDING[case.lang], 5), \
            "being read… first"
        assert run_reads(page, asked, 3), f"asked for again ({len(asked)})"
        assert wait_until(page, "document.getElementById('info-tls').textContent.includes('Example CA')", 5), \
            "asked for again until read, then shown"
        page.clock.run_for(4000)
        assert len(asked) == 3, f"no more asking once read ({len(asked)})"
        link = page.locator("#info-tls a")
        assert link.get_attribute("href") == "https://massimo.example.net" and link.get_attribute("target") == "_blank", \
            "the address a link to a new window"
        page.evaluate("navigator.clipboard.writeText('')")
        page.locator("#info-tls .copy-icon").click()
        assert wait_until(page, "navigator.clipboard.readText().then((t) => t === 'https://massimo.example.net')", 3), \
            "and copies by its icon"
        show_view(page, "tiles")
        page.unroute("**/api/v1/system")
        asked.clear()
        safe_route(page, "**/api/v1/system", lambda route: (asked.append(1), route.fulfill(status=200, content_type="application/json", body=json.dumps(box))))
        show_view(page, "info")
        assert run_reads(page, asked, 16, 20), f"the first read and 15 tries ({len(asked)})"
        assert wait_until(page, "document.getElementById('info-tls').textContent.includes(%r)" % INFO_UNREAD[case.lang], 5), \
            "could not be read after the last try"
        page.clock.run_for(4000)
        assert len(asked) == 16, f"no more asking after the last try ({len(asked)})"
    finally:
        page.unroute("**/api/v1/system")
        show_view(page, "tiles")


@pytest.mark.clock
def test_a_late_certificate_reading_leaves_the_next_users_alone(new_context, case, watch, guard):
    """A reading of a proxy's certificate from before a sign-out answers
    while the next user's reading is on its way: it leaves that one under
    way, so an event's read starts no readings beside it."""
    page = own_page(new_context, guard, watch, token=True, ready="started", clock=True)
    box = dict(BOX, now=time.strftime("%Y-%m-%dT%H:%M:%S+00:00", time.gmtime()), time_zone="UTC", interfaces=[],
               proxy={"proto": "https", "host": "massimo.example.net", "port": 443})
    box.pop("tls")
    answer = {"status": 200, "content_type": "application/json", "body": json.dumps(box)}
    held, sent = [], []
    hold(page, "**/api/v1/system", "GET", held, sent)
    pause_clock(page)  # a held read keeps its time limit however long the sign-out takes

    def reading(user):
        n = len(held)
        show_view(page, "info")
        assert wait_held(page, held, n=n + 1), f"the {user}'s System info asks for the facts"
        released(page, held[n], **answer)
        page.clock.run_for(2000)
        assert wait_held(page, held, n=n + 2), f"the {user}'s reading of the certificate is on its way"
        return held[n + 1]

    first = reading("owner")
    sign_off(page, "sign-out")
    reading("operator")
    released(page, first, **answer)
    n = len(held)
    page.evaluate("""() => state.events.dispatchEvent(new MessageEvent("change", { data: JSON.stringify({
        kind: "change", summary: { action: "cube.add" }, time: new Date().toISOString() }) }))""")
    assert wait_held(page, held, n=n + 1), "the event's read"
    released(page, held[n], **answer)
    page.clock.run_for(2000)
    answered(page, held=held)
    assert len(sent) == n + 1, f"no reading beside the one on its way ({len(sent)} requests, {n + 1} expected)"


NO_SCHEME = {"en": "The proxy sends no X-Forwarded-Proto", "de": "Der Proxy sendet kein X-Forwarded-Proto"}


def test_proxy_without_a_scheme(page, case):
    """A trusted proxy that names no scheme, as the Raspberry Pi's: the row
    takes the page's own scheme and address, which the browser knows, and
    names the header the proxy does not send."""
    box = dict(BOX, now=time.strftime("%Y-%m-%dT%H:%M:%S+00:00", time.gmtime()), time_zone="UTC", interfaces=[],
               proxy={"host": "massimo.example.net"})
    box.pop("tls")
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-client').textContent === '192.0.2.20'", 5), "System Info filled"
    lines = tls_lines(page)
    origin = page.evaluate("location.protocol + '//' + location.host")
    assert lines[0].endswith(" " + PROXIED[case.lang]) and lines[1] == origin, f"the page's own scheme and address ({lines})"
    assert lines[2].startswith(NO_SCHEME[case.lang]), f"the header the proxy does not send ({lines})"
    page.unroute("**/api/v1/system")
    show_view(page, "tiles")


FAILING = {"serial": "KEQ0000101", "addr": "192.0.2.10:62910", "listening": False,
           "error": "listen tcp 192.0.2.10:62910: bind: cannot assign requested address",
           "since": "2026-11-13T08:00:00+01:00", "next_try": "2026-11-13T08:02:30+01:00", "tries": 9}
PROXIES_BADGE = {"en": "1 proxy not listening", "de": "1 Proxy horcht nicht"}
LISTENING = {"en": "listening", "de": "horcht"}


def test_system_info_cube_proxies(page, case):
    """The Cube proxies' listeners, a line each: one listening, one that
    does not with its error, since when and the next try as its tooltip,
    counted in the page's badge, in its row; none listed, a dash and no
    badge."""
    box = dict(BOX, cube_proxies=[{"serial": "KEQ0000100", "addr": "192.0.2.5:62910", "listening": True}, FAILING])
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    assert wait_until(page, "document.querySelectorAll('#info-proxies .sys-proxy').length === 2", 5), "two listeners listed"
    lines = page.locator("#info-proxies .sys-proxy")
    assert lines.nth(0).inner_text().split() == ["KEQ0000100", "192.0.2.5:62910", LISTENING[case.lang]], "the listening one"
    notice = lines.nth(1).locator(".notice")
    assert notice.count() == 1, "the one that does not listen, as a notice"
    text = notice.inner_text()
    assert "192.0.2.10:62910" in text and "cannot assign requested address" in text, "its address and its error"
    assert notice.locator(".notice-since").count() == 1, "since when"
    assert notice.get_attribute("title"), "the next try as its tooltip"
    assert page.locator("#info-page .section-badges").inner_text().strip() == PROXIES_BADGE[case.lang], "the page's badge"
    assert scroll_width(page) <= case.width, "no horizontal scroll with a long error"
    show_view(page, "tiles")
    box["cube_proxies"] = []
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-proxies').textContent === '–'", 5), "none listed: a dash"
    assert page.locator("#info-page .section-badges .flag").count() == 0, "no badge"
    show_view(page, "tiles")


IN_USE = "listen tcp 192.0.2.10:62910: bind: address already in use"
DIAL = "dial tcp 192.0.2.40:443: connect: connection refused"
HELD_SAID = {"en": "The proxy does not listen on 192.0.2.10:62910: the address 192.0.2.10:62910 is in use already (%s). "
                   "It is tried again until it does." % IN_USE,
             "de": "Der Proxy horcht nicht auf 192.0.2.10:62910: die Adresse 192.0.2.10:62910 ist schon belegt (%s). "
                   "Er wird erneut versucht, bis er horcht." % IN_USE}
REFUSED_SAID = {"en": "not readable: 192.0.2.40:443 refused the connection (%s)" % DIAL,
                "de": "nicht lesbar: 192.0.2.40:443 hat die Verbindung abgelehnt (%s)" % DIAL}
NONE_SAID = {"en": "not readable: the proxy presented no certificate",
             "de": "nicht lesbar: der Proxy hat kein Zertifikat vorgelegt"}


def test_system_info_proxy_errors_by_their_cause(page, case):
    """A Cube proxy's listener that does not listen, and a reverse proxy's
    certificate that was not read, each with the code of its error
    (error_code, error_params): said in the page's language, the English
    error in brackets as the cause's detail, in the page's own frames; a
    proxy that presented no certificate by the server's own code."""
    held = dict(FAILING, error=IN_USE, error_code="address_in_use", error_params={"address": "192.0.2.10:62910", "detail": IN_USE})
    unread = {"trusted": False, "checked_at": "2026-11-13T09:50:02+01:00", "error": DIAL, "error_code": "connection_refused",
              "error_params": {"address": "192.0.2.40:443", "detail": DIAL}}
    proxy = {"proto": "https", "host": "massimo.example.net", "port": 443, "certificate": unread}
    box = dict(BOX, cube_proxies=[held], proxy=proxy)
    box.pop("tls")
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    try:
        show_view(page, "info")
        assert wait_until(page, "document.querySelectorAll('#info-proxies .sys-proxy .notice').length === 1", 5), "the listener's notice"
        notice = page.locator("#info-proxies .sys-proxy .notice").inner_text()
        assert HELD_SAID[case.lang] in notice, f"the listener's error by its cause ({notice!r})"
        cert = tls_lines(page)[0]
        assert cert == REFUSED_SAID[case.lang] + " " + PROXIED[case.lang], f"why the certificate was not read, by its cause ({cert!r})"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the errors by their causes"
        show_view(page, "tiles")
        proxy["certificate"] = {"trusted": False, "checked_at": "2026-11-13T09:50:02+01:00",
                                "error": "the proxy presented no certificate", "error_code": "proxy_no_certificate"}
        show_view(page, "info")
        assert wait_until(page, "document.getElementById('info-tls').textContent.includes(%s)" % json.dumps(NONE_SAID[case.lang]), 5), \
            "no certificate presented, by the server's own code"
    finally:
        page.unroute("**/api/v1/system")
        show_view(page, "tiles")


OPTION = "-common-passwords=off, MASSIMO_COMMON_PASSWORDS=off"


def test_system_info_common_passwords(page, case):
    """The test server holds new passwords to the list of common ones: no
    warning and no badge. A server whose switch turned the list off: a
    line that says so, naming the option and the variable, and the page's
    badge, in its row; nothing overflowing."""
    show_view(page, "info")
    assert wait_until(page, "document.getElementById('info-client').textContent !== '–'", 5), "System Info filled"
    frames(page)
    assert page.locator("#info-common").count() == 0, "the list on: no warning"
    assert page.locator("#info-page .section-badges .flag").count() == 0, "and no badge"
    show_view(page, "tiles")
    box = dict(BOX, common_passwords=False)
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    show_view(page, "info")
    assert wait_until(page, "!!document.getElementById('info-common')", 5), "the list off: the warning"
    said = page.locator("#info-common").inner_text().strip()
    assert said == page.evaluate("(option) => t('sysinfo.commonOff', { option })", OPTION), f"what it says: {said!r}"
    assert "-common-passwords=off" in said and "MASSIMO_COMMON_PASSWORDS=off" in said, "naming the option and the variable"
    assert page.locator("#info-page .section-badges").inner_text().strip() == page.evaluate("t('sysinfo.commonBadge')"), "the page's badge"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the warning"
    page.unroute("**/api/v1/system")
    show_view(page, "tiles")


FIPS_CODES = {"en": "authenticator", "de": "Authenticator"}
FIPS_IF_ENABLED = {"en": "common ones (if enabled)", "de": "häufiger Passwörter zu prüfen (falls aktiviert)"}


def test_system_info_fips_sha1(page, case):
    """A server under GODEBUG=fips140=only (fips_only): a notice for a
    security reviewer, naming the mode, the SHA-1 it uses all the same and
    for what, the authenticator codes and the lookup of common passwords,
    with no badge; none without the field, and still there where the list
    of common passwords is off, since the codes use SHA-1 anyway; nothing
    overflowing. Fails on the page before: no word of the codes, and no
    notice with the list off."""
    box = dict(BOX, common_passwords=True)
    safe_route(page, "**/api/v1/system", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(box)))
    try:
        show_view(page, "info")
        assert wait_until(page, "document.getElementById('info-install').textContent !== '–'", 5), "System Info filled"
        frames(page)
        assert page.locator("#info-fips").count() == 0, "no fips_only: no notice"
        show_view(page, "tiles")
        box["fips_only"] = True
        show_view(page, "info")
        assert wait_until(page, "!!document.getElementById('info-fips')", 5), "fips_only: the notice"
        said = page.locator("#info-fips").inner_text().strip()
        assert said == page.evaluate("t('sysinfo.fipsSha1', { option: 'GODEBUG=fips140=only' })"), f"what it says: {said!r}"
        assert "GODEBUG=fips140=only" in said and "SHA-1" in said, "naming the mode and the hash"
        assert FIPS_CODES[case.lang] in said, f"naming the authenticator codes: {said!r}"
        assert FIPS_IF_ENABLED[case.lang] in said, f"the lookup named as one that may be off: {said!r}"
        assert page.locator("#info-common").count() == 0, "the list on: no warning of it"
        assert page.locator("#info-page .section-badges .flag").count() == 0, "an explanation, no badge"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
        show_view(page, "tiles")
        box["common_passwords"] = False
        show_view(page, "info")
        assert wait_until(page, "!!document.getElementById('info-common')", 5), "the list off: its warning"
        assert page.locator("#info-fips").inner_text().strip() == said, "the list off: the codes use SHA-1 still"
    finally:
        page.unroute("**/api/v1/system")
        show_view(page, "tiles")


CREDITS = "**/ui/credits.json"
CREDITS_FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "internal", "credits", "credits.json")
GO_MOD = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "go.mod")
FAILED = {"en": "The credits could not be loaded: broken", "de": "Die Mitwirkenden konnten nicht geladen werden: broken"}
MODULE = {"en": "Go module", "de": "Go-Modul"}
ELSEWHERE = {"en": "Go module, in another platform's build", "de": "Go-Modul, im Build einer anderen Plattform"}
AMONG = {"en": " and the crates they are built with; their licence texts, collected for Massimo from the crates' archives, are among its files.",
         "de": " und die Crates, mit denen diese gebaut sind; deren Lizenztexte, für Massimo aus den Archiven der Crates gesammelt, stehen unter seinen Dateien."}


def credit_requests(page):
    """The page's requests of the credits, from now on."""
    seen = []
    page.on("request", lambda r: seen.append(r.url) if r.url.split("?")[0].endswith("/ui/credits.json") else None)
    return seen


def toggle_credits(page):
    """Opens or closes the fold Credits and licences, as a user does."""
    page.locator("#credits-info > summary").click()


def entry(page, name):
    """An entry's fold in the credits, by its name."""
    return page.locator(f"#credits-info .credit[data-name='{name}']")


def held_first(page, held):
    """Holds the first request of the credits until the test lets it go,
    and lets every later one through to the server."""
    def handle(route):
        if held:
            route.continue_()
        else:
            held.append(route)
    safe_route(page, CREDITS, handle)


def listed(name):
    """An entry of the committed credits.json, by its name."""
    with open(CREDITS_FILE, encoding="utf-8") as f:
        return next(e for e in json.load(f)["entries"] if e["name"] == name)


def required(module):
    """The version go.mod requires of a module, the one the server is
    built with."""
    with open(GO_MOD, encoding="utf-8") as f:
        return next(line.split()[1] for line in f if line.split()[:1] == [module])


def test_credits_fetched_once(page, case):
    """System info's fold Credits and licences: nothing fetched before it
    opens; at its first opening the list, Massimo first, Preact with its
    version and licence as credits.json has them, its text in a fold of
    its own, as text, in a box that scrolls and that its file's name
    labels; a Go module, golang.org/x/net, at the version go.mod requires,
    which credits.json leaves out and the server fills in as it was built
    with; an entry whose files are under other licences too says so;
    the OPAQUE client, MIT and others, says what it includes, the crates
    those are built with, and that their licence texts, collected for
    Massimo, are among its files, in the page's language,
    and its files are its own licence and its crates' texts, which
    scroll in their box; closed and opened again, and System info left
    and shown again, nothing fetched again. Fails on the page before
    the crates' texts: the OPAQUE client is MIT alone, its one file
    opaque.LICENSE, and their texts not reproduced; and on a server that
    fills in no module's version: golang.org/x/net without one."""
    seen = credit_requests(page)
    show_view(page, "info")
    page.locator("#credits-info > summary").wait_for()
    frames(page)
    assert not seen, "nothing fetched before the fold opens"
    toggle_credits(page)
    preact = entry(page, "preact")
    preact.wait_for()
    assert len(seen) == 1, f"fetched once as it opens: {seen}"
    names = page.evaluate("[...document.querySelectorAll('#credits-info .credit')].map((e) => e.dataset.name)")
    assert names[:2] == ["Massimo", "Go"], f"Massimo first, then Go: {names[:3]}"
    assert {"golang.org/x/crypto", "modernc.org/sqlite", "rsc.io/qr", "@preact/signals", "@tabler/icons", "@serenity-kit/opaque"} <= set(names), \
        "the modules, the vendored packages, the icons and the OPAQUE client"
    assert "pwned-passwords" in names, f"the list of common passwords: {names}"
    assert "public-suffix-list" in names, f"the list the box's CA limit reads: {names}"
    assert entry(page, "pwned-passwords").locator(".credit-licence").inner_text() == page.evaluate("t('credits.seeText')"), \
        "its terms in its text, under no licence named"
    assert str(len(names)) in page.locator("#credits-info-sum").inner_text(), "the number of entries in the fold's head"
    off = page.evaluate("""[...document.querySelectorAll('#credits-info .credit-head')].filter((h) => {
      const beside = h.parentElement.getBoundingClientRect().left + 4;
      return [...h.children].some((c) => [...c.getClientRects()].some((r) => r.left < beside));
    }).map((h) => h.textContent)""")
    assert not off, f"a head that wraps goes on under the name, not under the chevron: {off}"
    broken = page.evaluate("[...document.querySelectorAll('#credits-info .credit-id')].filter((e) => e.getClientRects().length > 1).map((e) => e.textContent)")
    assert not broken, f"a licence's identifier does not break inside itself: {broken}"
    want = listed("preact")
    head = preact.locator("summary").inner_text().split()
    assert head == ["preact", want["version"], want["licence"]], f"Preact's name, version and licence ({head})"
    net = entry(page, "golang.org/x/net").locator("summary").inner_text().split()
    assert net == ["golang.org/x/net", required("golang.org/x/net"), listed("golang.org/x/net")["licence"]], \
        f"a module at the version the server was built with ({net})"
    assert preact.locator("pre").count() == 0, "its text not drawn while its fold is closed"
    preact.locator("summary").click()
    text = preact.locator("pre.credit-text")
    text.first.wait_for()
    assert text.count() == 1 and "Permission is hereby granted, free of charge" in text.inner_text(), "Preact's licence text"
    assert page.evaluate("document.querySelector(\"#credits-info .credit[data-name='preact'] pre\").children.length") == 0, \
        "the text as text"
    assert "third_party/preact/preact" in preact.locator(".credit-origin").inner_text(), "where the repository holds it"
    assert text.evaluate("(e) => document.getElementById(e.getAttribute('aria-labelledby')).textContent") == "LICENSE · MIT", \
        "the box named by its file and that file's licence"
    sqlite = entry(page, "modernc.org/sqlite")
    mixed = page.evaluate("t('credits.mixed', { licence: 'BSD-3-Clause' })")
    assert sqlite.locator(".credit-licence").inner_text() == mixed, "an entry whose files are under other licences too says so"
    opaque = entry(page, "@serenity-kit/opaque")
    includes = opaque.locator(".credit-includes").text_content()
    assert includes == page.evaluate("(what) => t('credits.includes', { what })", listed("@serenity-kit/opaque")["includes"]) \
        and "opaque-ke 4.0.1" in includes and includes.endswith(AMONG[case.lang]), \
        f"what it includes, whose texts are among its files, in the page's words ({includes!r})"
    assert opaque.locator(".credit-licence").inner_text() == page.evaluate("t('credits.mixed', { licence: 'MIT' })"), \
        "the OPAQUE client: MIT, its crates' texts under other licences"
    opaque.locator("summary").click()
    opaque.locator(".credit-file-name").nth(1).wait_for()
    files = opaque.locator(".credit-file-name").evaluate_all("(es) => es.map((e) => e.textContent)")
    assert files == ["opaque.LICENSE · MIT", "opaque.LICENSE-3RD-PARTY · " + page.evaluate("t('credits.seeText')")], \
        f"its own licence, then its crates' texts, known by no one licence ({files})"
    crates = opaque.locator("pre.credit-text").nth(1)
    assert "\n==> opaque-ke 4.0.1 (Apache-2.0 OR MIT) <==\n" in crates.text_content(), "the crates' licence texts, opaque-ke's among them"
    assert crates.evaluate("(e) => e.scrollHeight > e.clientHeight && getComputedStyle(e).overflowY === 'auto'"), \
        "the crates' texts scroll inside their box"
    assert crates.evaluate("(e) => e.scrollWidth <= e.clientWidth"), "their lines wrap inside the box"
    massimo = entry(page, "Massimo")
    massimo.locator("summary").click()
    box = massimo.locator("pre.credit-text")
    assert "GNU AFFERO GENERAL PUBLIC LICENSE" in box.inner_text(), "Massimo's own licence"
    assert box.evaluate("(e) => e.scrollHeight > e.clientHeight && getComputedStyle(e).overflowY === 'auto'"), \
        "a long text scrolls inside its box"
    assert box.evaluate("(e) => e.scrollWidth <= e.clientWidth"), "its lines wrap inside the box"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the licences open"
    toggle_credits(page)
    toggle_credits(page)
    show_view(page, "tiles")
    show_view(page, "info")
    assert entry(page, "preact").locator("pre").first.is_visible(), "the fold and Preact's still open"
    frames(page)
    assert len(seen) == 1, f"fetched once: {seen}"
    show_view(page, "tiles")


def test_credits_module_of_another_build(page, case, reads):
    """A Go module the served list gives no version, as a server built
    for linux gives the modules only the windows and darwin builds link:
    its head without a version, its fold opened says where it comes from,
    a module in another platform's build; a module with its version stays
    a Go module. Fails on the page before: it read "Go module" alone."""
    def unversioned(body):
        for e in body["entries"]:
            if e["name"] == "golang.org/x/net":
                e.pop("version", None)
        return body
    reads.change(CREDITS, unversioned)
    show_view(page, "info")
    toggle_credits(page)
    net = entry(page, "golang.org/x/net")
    net.wait_for()
    head = net.locator("summary").inner_text().split()
    assert head == ["golang.org/x/net", listed("golang.org/x/net")["licence"]], f"no version in its head ({head})"
    for name in ("golang.org/x/net", "golang.org/x/crypto"):
        entry(page, name).locator("summary").click()
        entry(page, name).locator("pre.credit-text").first.wait_for()
    assert net.locator(".credit-origin").inner_text() == ELSEWHERE[case.lang], "a module of another platform's build"
    assert entry(page, "golang.org/x/crypto").locator(".credit-origin").inner_text() == MODULE[case.lang], \
        "a module with its version: a Go module"
    show_view(page, "tiles")


def test_credits_failed_and_tried_again(page, case, watch):
    """A fetch of the credits that fails says why in the fold, with Try
    again; a try that fails again gives the focus back to Try again,
    which lost it while it was off; one that goes through gives it to the
    first entry."""
    watch.expected.append(("/ui/credits.json", 500))
    failing = [True]
    tries = []

    def handle(route):
        tries.append(1)
        if failing[0]:
            route.fulfill(status=500, content_type="text/plain", body="broken")
        else:
            route.continue_()
    safe_route(page, CREDITS, handle)
    show_view(page, "info")
    toggle_credits(page)
    retry = page.locator("#credits-retry")
    retry.wait_for()
    assert page.locator("#credits-info-body .bad").inner_text() == FAILED[case.lang], "why the fetch failed"
    assert page.locator("#credits-info .credit").count() == 0, "no list"
    retry.focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "!document.getElementById('credits-retry').disabled", 5) and len(tries) == 2, "the try failed again"
    frames(page)
    assert page.evaluate("document.activeElement === document.getElementById('credits-retry')"), \
        "Try again has the focus back after a try that failed"
    failing[0] = False
    page.keyboard.press("Enter")
    entry(page, "Massimo").wait_for()
    assert page.evaluate("document.activeElement === document.querySelector('#credits-info .credit > summary')"), \
        "the first entry takes the focus from Try again"
    assert page.locator("#credits-retry").count() == 0, "Try again gone"
    show_view(page, "tiles")


def test_credits_answer_after_leaving(page, case):
    """The credits' answer that comes after the page has left System info
    changes nothing; shown again with the fold open, the page fetches
    them then."""
    held = []
    held_first(page, held)
    seen = credit_requests(page)
    show_view(page, "info")
    toggle_credits(page)
    assert wait_held(page, held), "the fetch is on its way"
    show_view(page, "tiles")
    released(page, held[0])
    frames(page)
    assert page.locator("#credits-info .credit").count() == 0, "the late answer drew nothing"
    show_view(page, "info")
    entry(page, "Massimo").wait_for()
    assert len(seen) == 2, f"fetched again as System info is shown with the fold open: {seen}"
    show_view(page, "tiles")


def test_credits_answer_after_sign_out(new_context, case, watch, guard):
    """The credits' answer of the user before comes while the next user's
    System info, the fold still open, waits for a fetch of its own: it
    changes nothing, and the fetch under way stays the next user's (the
    fold opened again starts none beside it); its answer draws the list.
    Only the session's number tells the two answers apart here."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    held, sent = [], []
    hold(page, CREDITS, "GET", held, sent)
    show_view(page, "info")
    toggle_credits(page)
    assert wait_held(page, held), "the owner's fetch is on its way"
    sign_out(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert page.evaluate("state.me.user.name") == "operator", "the next user is in"
    show_view(page, "info")
    assert wait_held(page, held, n=2), "the operator's System info fetches the credits, the fold still open"
    released(page, held[0])
    frames(page)
    assert page.locator("#credits-info .credit").count() == 0, "the answer of the user before drew nothing"
    toggle_credits(page)
    toggle_credits(page)
    frames(page)
    assert len(sent) == 2, f"the operator's fetch still under way, none beside it: {sent}"
    released(page, held[1])
    entry(page, "Massimo").wait_for()
    nothing_busy(page)
    show_view(page, "tiles")
