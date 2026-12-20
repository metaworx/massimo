# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A refusal of the server in the page's language (AP ErrorCodes,
Block 1): a room's setpoint refused with the server's own answer, the
owner's case of room_thermostat_unplaced that the Go test
TestRoomThermostatRefusals checks as it is sent
(internal/server/testdata/room_thermostat_unplaced.json), is said on the
room's tile in German at de and in English at en, the room and the
thermostat by their names; a code the page has no text for shows the
server's English error; and neither is put in as markup. The setpoint's
PUT is answered at its route, so that nothing reaches the fake Cube.

An error kept with a result (Block 5), the reboot's blocked and its last
failure and a log line's error, is said by its code alike; one kept
before the codes, by its English text. The restart's blocked,
restart_unavailable and a cause's own code, restart_no_service_manager
(AP BlockedCauses), and the reboot's, the cause reboot_no_service, say
their reason once after the row's own words; so does the Software
page's version line for update_no_health_url, its params as text, and
the generic update_helper_unstartable.

The Software page's errors of GET /api/v1/update (AP ErrorCauses,
Block 2), the release check's and the package source's, a package
manager's reason, a start's and its backup's, are said by their codes,
an error from outside the server by its cause with the English text.

A code's token, a param the code's text names, is said by its own text,
err.<code>.<token>, where the page has one (AP Apartments v1.2, S1 and
T10), each of a list so; one it has none for, as given."""
import json
from pathlib import Path

from helpers import isolate_log, safe_route, show_view, update_json, wait_log_live, wait_until

# Room 2 of greeting.txt, "Büro", whose only thermostat is 0a0109,
# "Radiator Büro": the room and the thermostat of the Go test's answer.
ROOM = 2
TILE = '.room[data-id="%d"]' % ROOM
LINE = TILE + " .tile-result"
SETPOINT = "**/api/v1/cubes/*/rooms/%d/setpoint" % ROOM

UNPLACED = (Path(__file__).resolve().parents[2] / "internal/server/testdata/room_thermostat_unplaced.json").read_text(encoding="utf-8")

SAID = {
    "en": "auto: the Cube has no thermostat in the room Büro: its list has Radiator Büro there, "
          "but the Cube has it in another room or in none; the repair “Place in its listed room” puts it there",
    "de": "auto: der Cube hat kein Thermostat im Raum Büro: seine Liste führt Radiator Büro dort, "
          "der Cube aber in einem anderen Raum oder in keinem; die Reparatur „In den gelisteten Raum setzen“ setzt es dorthin",
}


def refuse_with(page, watch, body):
    """The room's setpoint answered with 409 and body; any other method
    of the route goes on to the server."""
    watch.expected.append(("/rooms/%d/setpoint" % ROOM, 409))
    page.unroute(SETPOINT)
    safe_route(page, SETPOINT, lambda route: route.fulfill(status=409, content_type="application/json", body=body)
               if route.request.method == "PUT" else route.continue_())


def refused_line(page):
    """AUTO pressed on the room's tile; the tile's line once it says the
    failure, a text it did not say before, as text, and how many
    elements its text holds (the line has its × beside it)."""
    before = page.evaluate("(s) => document.querySelector(s)?.textContent || ''", LINE)
    page.locator(TILE + " .mode-auto").click()
    assert wait_until(page, "(() => { const el = document.querySelector(%s); return !!el && el.classList.contains('bad') && el.textContent !== %s; })()"
                      % (json.dumps(LINE), json.dumps(before)), 5), "the tile says it failed"
    return page.evaluate("(s) => { const el = document.querySelector(s); return [el.textContent, el.querySelector('.result-text').children.length]; }", LINE)


def test_refusal_in_the_page_language(page, case, watch):
    """The server's answer of the owner's case, room_thermostat_unplaced,
    is said in the page's language: the room and its thermostat by their
    names, the repair by its label there; as text."""
    try:
        refuse_with(page, watch, UNPLACED)
        text, elements = refused_line(page)
        assert text == SAID[case.lang], f"the tile's line: {text!r}"
        assert elements == 0, "the line is text"
        assert json.loads(UNPLACED)["error"] not in text, "not the server's English"
    finally:
        page.unroute(SETPOINT)


def test_unknown_code_says_the_english_error(page, case, watch):
    """A code the page has no text for shows the server's English error,
    in either language; markup in the error, or in a parameter of a code
    it knows, is shown as the characters it is."""
    try:
        refuse_with(page, watch, json.dumps({"error": "the <b>server</b> refused it", "code": "not_a_code_yet", "params": {"room": ROOM}}))
        text, elements = refused_line(page)
        assert text == "auto: the <b>server</b> refused it", f"the tile's line: {text!r}"
        assert elements == 0, "the error is text"

        refuse_with(page, watch, json.dumps({"error": "room 77 has no thermostat", "code": "room_no_thermostat", "params": {"room": "<i>77</i>"}}))
        text, elements = refused_line(page)
        want = {"en": "auto: the room <i>77</i> has no thermostat", "de": "auto: der Raum <i>77</i> hat kein Thermostat"}[case.lang]
        assert text == want, f"the tile's line: {text!r}"
        assert elements == 0, "the parameter is text"
    finally:
        page.unroute(SETPOINT)


REBOOT = "**/api/v1/reboot"
MISSING = "no reboot helper installed: sudo massimo install -reboot-helper"
KEPT = {
    "en": ("No reboot from here: no reboot helper is installed: on the box, run sudo massimo install -reboot-helper. "
           "The last reboot failed: the reboot failed: exit status 1"),
    "de": ("Von hier aus ist kein Neustart des Computers möglich: kein Neustart-Helfer installiert: auf der Box sudo massimo install "
           "-reboot-helper ausführen. Der letzte Neustart ist fehlgeschlagen: der Neustart ist fehlgeschlagen: exit status 1"),
}
KEPT_BEFORE = {
    "en": "No reboot from here: " + MISSING + ". The last reboot failed: exit status 1",
    "de": "Von hier aus ist kein Neustart des Computers möglich: " + MISSING + ". Der letzte Neustart ist fehlgeschlagen: exit status 1",
}


def reboot_says(page, answer, want):
    """Maintenance's reboot text once GET /api/v1/reboot answers answer:
    once it reads want, or what it reads after waiting for it. want is
    always given: the page is asked again by the same helper (a second
    answer on one page), and a wait for something the first answer's text
    already says, such as its last failure, returns before the page
    draws the second, since show_view only waits for the view; the
    caller's check of the text it gets back says what was wrong."""
    page.unroute(REBOOT)
    safe_route(page, REBOOT, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))
               if route.request.method == "GET" else route.abort())
    show_view(page, "tiles")
    show_view(page, "maint")
    wait_until(page, "(document.getElementById('reboot-text')?.textContent || '') === %s" % json.dumps(want), 5)
    return page.locator("#reboot-text").inner_text()


def test_kept_errors_in_the_page_language(page, case):
    """GET /api/v1/reboot's blocked and its last failure are said by
    their codes, blocked_code and code, in the page's language; kept
    without codes, by their English text."""
    try:
        text = reboot_says(page, {"available": False, "by": "systemd", "blocked": MISSING, "blocked_code": "reboot_no_helper",
                                  "error": "exit status 1", "code": "reboot_failed", "params": {"reason": "exit status 1"}}, KEPT[case.lang])
        assert text == KEPT[case.lang], f"the reboot's text: {text!r}"
        text = reboot_says(page, {"available": False, "by": "systemd", "blocked": MISSING, "error": "exit status 1"}, KEPT_BEFORE[case.lang])
        assert text == KEPT_BEFORE[case.lang], f"the reboot's text without codes: {text!r}"
    finally:
        page.unroute(REBOOT)
        show_view(page, "tiles")


RESTART = "**/api/v1/restart"
NO_MANAGER = "no service manager would start this server again (in a terminal, or under one massimo does not know: -restart exit if it restarts serve)"
# The row's text for each code, the generic one and a cause's own.
RESTART_REFUSED = {
    "restart_unavailable": {
        "en": "No restart from here: no service manager would start the server again.",
        "de": "Von hier aus ist kein Neustart möglich: kein Dienstverwalter würde den Server wieder starten.",
    },
    "restart_no_service_manager": {
        "en": "No restart from here: no service manager would start the server again: "
              "it runs in a terminal, or under one Massimo does not know; "
              "if that one starts it again, set MASSIMO_RESTART=exit in the settings file or start serve with -restart exit.",
        "de": "Von hier aus ist kein Neustart möglich: kein Dienstverwalter würde den Server wieder starten: "
              "er läuft in einem Terminal oder unter einem, den Massimo nicht kennt; "
              "startet dieser ihn wieder, MASSIMO_RESTART=exit in der Einstellungsdatei setzen oder serve mit -restart exit starten.",
    },
}
# The row's own words, which the reason does not say again.
FROM_HERE = {"en": "from here", "de": "von hier"}


# What the next start refuses of the settings, as GET /api/v1/restart says
# it: a value refused, with markup in it, a file of the key that is not
# there, a code of no text, a refusal without a code and the settings
# file's own, which names no setting.
KEY_GONE = "tls: stat MASSIMO_TLS_KEY: no such file or directory"
NOT_LOADED = "tls: failed to find any PEM data in certificate input"
UNPARSED = "/etc/massimo/env:3: expected KEY=VALUE"
NEXT_START = [
    {"settings": ["MASSIMO_HSTS"], "error": '-hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more',
     "code": "start_hsts_bad", "params": {"variable": "MASSIMO_HSTS", "value": "-1"}},
    {"settings": ["MASSIMO_TLS", "MASSIMO_TLS_KEY"], "error": KEY_GONE, "code": "start_file_unusable",
     "params": {"variable": "MASSIMO_TLS_KEY",
                "reason": {"error": KEY_GONE, "code": "file_missing", "params": {"path": "MASSIMO_TLS_KEY", "detail": KEY_GONE}}}},
    {"settings": ["MASSIMO_TRUSTED_PROXIES"],
     "error": '-trusted-proxies or MASSIMO_TRUSTED_PROXIES: "<b>10.0.0.300</b>" is neither an address nor a CIDR',
     "code": "start_trusted_proxy_bad", "params": {"variable": "MASSIMO_TRUSTED_PROXIES", "value": "<b>10.0.0.300</b>"}},
    {"settings": ["MASSIMO_LOG_KEEP"], "error": "a refusal of tomorrow", "code": "start_of_tomorrow", "params": {}},
    {"settings": ["MASSIMO_TLS_CERT"], "error": NOT_LOADED},
    {"error": UNPARSED},
]
# The lines of NEXT_START in the page's language, those without a text of
# theirs as the server worded them.
NEXT_START_SAID = {
    "en": ["MASSIMO_HSTS: MASSIMO_HSTS: “-1” is no number of days; use 0 or more",
           "MASSIMO_TLS, MASSIMO_TLS_KEY: MASSIMO_TLS_KEY: the file cannot be used: MASSIMO_TLS_KEY does not exist (%s)" % KEY_GONE,
           "MASSIMO_TRUSTED_PROXIES: MASSIMO_TRUSTED_PROXIES: “<b>10.0.0.300</b>” is neither an IP address nor an address range (CIDR)",
           "MASSIMO_LOG_KEEP: a refusal of tomorrow",
           "MASSIMO_TLS_CERT: " + NOT_LOADED,
           UNPARSED],
    "de": ["MASSIMO_HSTS: MASSIMO_HSTS: „-1“ ist keine Anzahl von Tagen; 0 oder mehr angeben",
           "MASSIMO_TLS, MASSIMO_TLS_KEY: MASSIMO_TLS_KEY: die Datei lässt sich nicht verwenden: MASSIMO_TLS_KEY gibt es nicht (%s)" % KEY_GONE,
           "MASSIMO_TRUSTED_PROXIES: MASSIMO_TRUSTED_PROXIES: „<b>10.0.0.300</b>“ ist weder eine IP-Adresse noch ein Adressbereich (CIDR)",
           "MASSIMO_LOG_KEEP: a refusal of tomorrow",
           "MASSIMO_TLS_CERT: " + NOT_LOADED,
           UNPARSED],
}


def test_next_start_refusals_in_the_page_language(page, case):
    """What the next start refuses of the settings, GET /api/v1/restart's
    refused, is said under Maintenance's restart a line each, by its code
    in the page's language after the settings it names, a file's cause
    inside it; one of a code without a text, or of none, as the server
    worded it; all of it as text (AP ErrorCauses, D2-A)."""
    answer = {"available": True, "by": "systemd", "refused": NEXT_START}
    try:
        safe_route(page, RESTART, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))
                   if route.request.method == "GET" else route.abort())
        show_view(page, "tiles")
        show_view(page, "maint")
        said = NEXT_START_SAID[case.lang]
        lines = "[...document.querySelectorAll('#restart-refused .restart-refusal')].map((s) => s.textContent)"
        wait_until(page, "JSON.stringify(%s) === JSON.stringify(%s)" % (lines, json.dumps(said)), 5)
        got = page.evaluate("() => " + lines)
        assert got == said, f"what the next start refuses: {got!r}"
        assert page.locator("#restart-refused b").count() == 0, "the values are text"
    finally:
        page.unroute(RESTART)
        show_view(page, "tiles")


def restart_says(page, code, want):
    """Maintenance's restart text once GET /api/v1/restart answers the
    server's English blocked, NO_MANAGER, with code: once it reads want,
    or what it reads after waiting for it, since the generic code's text
    begins the cause's."""
    page.unroute(RESTART)
    answer = {"available": False, "blocked": NO_MANAGER, "blocked_code": code}
    safe_route(page, RESTART, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))
               if route.request.method == "GET" else route.abort())
    show_view(page, "tiles")
    show_view(page, "maint")
    wait_until(page, "(document.getElementById('restart-text')?.textContent || '') === %s" % json.dumps(want), 5)
    return page.locator("#restart-text").inner_text()


def test_restart_refusal_said_once(page, case):
    """GET /api/v1/restart's blocked, restart_unavailable and the cause
    restart_no_service_manager, is said by its code in the page's
    language after the row's own words, which it does not repeat; the
    button stays hidden."""
    try:
        for code, said in RESTART_REFUSED.items():
            text = restart_says(page, code, said[case.lang])
            assert text == said[case.lang], f"the restart's text, {code}: {text!r}"
            assert text.lower().count(FROM_HERE[case.lang]) == 1, f"the row's words once, {code}: {text!r}"
            assert NO_MANAGER not in text, f"not the server's English, {code}"
            assert page.locator("#restart-btn").is_hidden(), f"no button, {code}"
    finally:
        page.unroute(RESTART)
        show_view(page, "tiles")


NO_SERVICE = "only a server the system runs as a service reboots its computer: systemd's, launchd's or the Windows service"
REBOOT_REFUSED = {
    "en": "No reboot from here: only a server the system runs as a service reboots its computer, "
          "under systemd or launchd or as the Windows service; "
          "massimo install sets it up as one (sudo on Linux and macOS, an administrator prompt on Windows).",
    "de": "Von hier aus ist kein Neustart des Computers möglich: nur ein Server, den das System als Dienst ausführt, "
          "startet seinen Computer neu, unter systemd oder launchd oder als Windows-Dienst; massimo install richtet ihn als solchen "
          "ein (unter Linux und macOS mit sudo, unter Windows in einer Eingabeaufforderung als Administrator).",
}
# The reboot row's own refusal, which the reason does not say again.
NO_REBOOT = {"en": "no reboot", "de": "kein neustart"}


def test_reboot_cause_said_once(page, case):
    """GET /api/v1/reboot's blocked of a cause serve names,
    reboot_no_service (AP BlockedCauses), is said by its code in the
    page's language after the row's own words, which it does not repeat;
    the button stays hidden."""
    try:
        want = REBOOT_REFUSED[case.lang]
        text = reboot_says(page, {"available": False, "blocked": NO_SERVICE, "blocked_code": "reboot_no_service"}, want)
        assert text == want, f"the reboot's text: {text!r}"
        assert text.lower().count(FROM_HERE[case.lang]) == 1, f"the row's words once: {text!r}"
        assert text.lower().count(NO_REBOOT[case.lang]) == 1, f"the row's refusal once: {text!r}"
        assert NO_SERVICE not in text, "not the server's English"
        assert page.locator("#reboot-btn").is_hidden(), "no button"
    finally:
        page.unroute(REBOOT)
        show_view(page, "tiles")


LOGGED = {
    "en": "the Cube is not connected yet",
    "de": "der Cube ist noch nicht verbunden",
}


def test_log_line_error_in_the_page_language(page, case, reads):
    """A log line's error is said by its code in the page's language, as
    text; a line kept before the codes says its English error."""
    show_view(page, "log")
    isolate_log(page, reads)
    wait_log_live(page)
    page.evaluate("""() => {
      const now = () => new Date().toISOString();
      const send = (kind, ev) => state.events.dispatchEvent(new MessageEvent(kind, { data: JSON.stringify(ev) }));
      send("backup", { kind: "backup", source: "system", level: "warn", time: now(), summary: { reason: "auto", retry_in: "30m0s" },
        error: "backup: no greeting from the <b>cube</b> yet", code: "cube_not_connected_yet" });
      send("restore_done", { kind: "restore_done", source: "system", level: "warn", time: now(),
        error: "step 1 (names): engine: command <i>discarded</i> by the cube", restore: { id: "r1", steps: 1, ok: false, state: "failed" } });
    }""")
    assert wait_until(page, "document.querySelectorAll('#log-lines .log-line.kind-backup').length > 0 && "
                            "document.querySelectorAll('#log-lines .log-line.kind-restore_done').length > 0", 5), "the two lines"
    backup = page.locator("#log-lines .log-line.kind-backup").first.locator(".log-text")
    done = page.locator("#log-lines .log-line.kind-restore_done").first.locator(".log-text")
    text = backup.inner_text()
    assert text.endswith(LOGGED[case.lang]), f"the backup's line: {text!r}"
    assert "greeting" not in text, "not the server's English"
    text = done.inner_text()
    assert text.endswith("step 1 (names): engine: command <i>discarded</i> by the cube"), f"the line kept before the codes: {text!r}"
    assert backup.evaluate("(el) => el.querySelectorAll('b, i').length") == 0 and done.evaluate("(el) => el.querySelectorAll('b, i').length") == 0, "text"
    show_view(page, "tiles")


UPDATE = "**/api/v1/update*"
# The server's English for a listen address with markup in it, which the
# page shows as the characters it is.
LISTEN = "<b>box</b>:http"
NO_HEALTH = '-listen or MASSIMO_LISTEN: the update helper cannot ask "%s" for /healthz: bad port' % LISTEN
# The blocked sentence of the version line for each code, a cause's with
# its params and the generic one's.
UPDATE_REFUSED = {
    "update_no_health_url": ({"listen": LISTEN, "reason": {"error": "bad port", "code": "listen_port_bad"}}, {
        "en": "Updating from here is not possible: the update helper cannot ask the address " + LISTEN + " for /healthz "
              "(the port is no number from 1 to 65535): set -listen or MASSIMO_LISTEN to host:port or :port.",
        "de": "Von hier aus ist kein Update möglich: der Update-Helfer kann die Adresse " + LISTEN + " nicht nach /healthz fragen "
              "(der Port ist keine Zahl von 1 bis 65535): -listen oder MASSIMO_LISTEN auf Host:Port oder :Port setzen.",
    }),
    "update_helper_unstartable": (None, {
        "en": "Updating from here is not possible: the server cannot start the update helper: update by hand.",
        "de": "Von hier aus ist kein Update möglich: der Server kann den Update-Helfer nicht starten: von Hand aktualisieren.",
    }),
}


def test_update_cause_said_once(page, case):
    """The Software page's version line, where a release is out that this
    box cannot start, says GET /api/v1/update's blocked by its code in
    the page's language after the line's own words, which it does not
    repeat: the cause update_no_health_url (AP BlockedCauses) with the
    address and the reason, as text, and the generic
    update_helper_unstartable. GET is answered at its route, so that
    nothing asks for a release."""
    show_view(page, "maint")
    body = json.loads(update_json("up-to-date", "v0.0.1-test", True))
    body["can_update"] = False
    page.unroute(UPDATE)
    safe_route(page, UPDATE, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
               if route.request.method == "GET" else route.abort())
    try:
        out = page.evaluate("t('update.runningChannel', {version: 'v0.0.0-test', channel: 'alpha'})"
                            " + ' ' + t('update.available', {version: 'v0.0.1-test'})")
        for code, (params, said) in UPDATE_REFUSED.items():
            body.update({"blocked": NO_HEALTH, "blocked_code": code})
            body.pop("blocked_params", None)
            if params:
                body["blocked_params"] = params
            want = out + " " + said[case.lang]
            page.locator("#update-check").click()
            wait_until(page, "(document.getElementById('update-text')?.textContent || '') === %s" % json.dumps(want), 5)
            line = page.locator("#update-text")
            text = line.inner_text()
            assert text == want, f"the version line, {code}: {text!r}"
            assert text.lower().count(FROM_HERE[case.lang]) == 1, f"the line's words once, {code}: {text!r}"
            assert NO_HEALTH not in text, f"not the server's English, {code}"
            assert line.evaluate("(el) => el.querySelector(':scope > .result-text').children.length") == 0, f"the line is text, {code}"
    finally:
        page.unroute(UPDATE)
        show_view(page, "tiles")


# The server's English of GET /api/v1/update's errors: a dial refused,
# with markup in it, which the page shows as the characters it is; an apt
# index answered 503; a request not written; no local target for the
# backup; and brew's reason with a listen address the helper cannot ask.
DIAL = 'Get "https://example.org/releases": dial tcp 192.0.2.1:443: connect: <b>connection</b> refused'
INDEX = "apt index: GET https://massimo.example.invalid/apt/dists/alpha/main/binary-armhf/Packages.gz: 503 Service Unavailable"
REQUEST = "/var/lib/massimo/.update-request"
DENIED = "safefile: open " + REQUEST + ": permission denied"
NO_LOCAL = "serverbackup: no such target: no local target is switched on"
NO_URL = '-listen or MASSIMO_LISTEN: the update helper cannot ask ":0" for /healthz: bad port'
BREW = "managed by brew: brew upgrade massimo-alpha (" + NO_URL + ")"
BREW_PARAMS = {"command": "brew upgrade massimo-alpha", "reason": {
    "error": NO_URL, "code": "update_no_health_url", "params": {"listen": ":0", "reason": {"error": "bad port", "code": "listen_port_bad"}}}}
SOFTWARE = {
    "en": {
        "check": "The release check failed: 192.0.2.1:443 refused the connection (" + DIAL + ").",
        "source": "Cannot read what apt has: the request was answered with HTTP status 503 (" + INDEX + ").",
        "blocked": "Updating from here is not possible: Homebrew installed this server, and the server cannot start an update through "
                   "brew (the update helper cannot ask the address :0 for /healthz (the port is no number from 1 to 65535): "
                   "set -listen or MASSIMO_LISTEN to host:port or :port): update it with brew upgrade massimo-alpha.",
        "backup": "The backup of the server before the update failed: no local target is switched on. "
                  "Update tries again; Update without a backup installs without one.",
        "start": "Update not started: the server is not permitted to access " + REQUEST + " (" + DENIED + ")",
    },
    "de": {
        "check": "Die Suche nach Releases ist fehlgeschlagen: 192.0.2.1:443 hat die Verbindung abgelehnt (" + DIAL + ").",
        "source": "Was apt hat, lässt sich nicht lesen: die Anfrage wurde mit dem HTTP-Status 503 beantwortet (" + INDEX + ").",
        "blocked": "Von hier aus ist kein Update möglich: Homebrew hat diesen Server installiert, und der Server kann kein Update über "
                   "brew starten (der Update-Helfer kann die Adresse :0 nicht nach /healthz fragen (der Port ist keine Zahl von 1 bis "
                   "65535): -listen oder MASSIMO_LISTEN auf Host:Port oder :Port setzen): mit brew upgrade massimo-alpha aktualisieren.",
        "backup": "Das Server-Backup vor dem Update ist fehlgeschlagen: kein lokales Ziel ist eingeschaltet. "
                  "Aktualisieren versucht es erneut; Ohne Backup aktualisieren installiert ohne.",
        "start": "Update nicht gestartet: der Server darf auf " + REQUEST + " nicht zugreifen (" + DENIED + ")",
    },
}


def software_says(page, element, want, lined=True):
    """Check for updates pressed on the Software page; the text of element
    once it reads want, or what it reads after waiting for it, and how
    many elements it holds: those of its text span where it is a result
    line (lined), else of the paragraph itself."""
    page.locator("#update-check").click()
    wait_until(page, "(document.getElementById(%s)?.textContent || '') === %s" % (json.dumps(element), json.dumps(want)), 5)
    return page.evaluate("([id, lined]) => { const el = document.getElementById(id); return [el.textContent, (lined ? el.querySelector(':scope > .result-text') : el).children.length]; }",
                         [element, lined])


def test_software_errors_by_cause(page, case):
    """The Software page says GET /api/v1/update's errors by their codes
    in the page's language, as text: the release check's by its cause,
    the package source's by its cause, a package manager's reason with
    its nested one, the backup's and a start's. GET is answered at its
    route, so that nothing asks for a release."""
    said = SOFTWARE[case.lang]
    show_view(page, "maint")
    plain = json.loads(update_json("up-to-date", "v0.0.1-test", True))
    body = dict(plain)
    page.unroute(UPDATE)
    safe_route(page, UPDATE, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
               if route.request.method == "GET" else route.abort())
    try:
        running = page.evaluate("t('update.runningChannel', {version: 'v0.0.0-test', channel: 'alpha'})")
        apt = running + " " + page.evaluate("t('update.manager', {manager: 'apt'})")
        out = running + " " + page.evaluate("t('update.available', {version: 'v0.0.1-test'})")
        for what, change, element, want in [
            ("the release check", {"check_error": DIAL, "check_error_code": "connection_refused",
                                   "check_error_params": {"address": "192.0.2.1:443", "detail": DIAL}},
             "update-text", running + " " + said["check"]),
            ("the package source", {"manager": "apt", "available": False, "can_update": False, "source_error": INDEX,
                                    "source_error_code": "http_status", "source_error_params": {"status": 503, "detail": INDEX}},
             "update-text", apt + " " + said["source"]),
            ("brew's reason", {"can_update": False, "blocked": BREW, "blocked_code": "update_managed_brew", "blocked_params": BREW_PARAMS},
             "update-text", out + " " + said["blocked"]),
            ("the backup", {"backup": {"state": "failed", "error": NO_LOCAL, "code": "update_no_local_target", "at": "2026-11-27T10:00:00Z"}},
             "update-backup", said["backup"]),
            ("a start", {"start_error": {"error": "asking the update helper: " + DENIED, "code": "permission_denied",
                                         "params": {"path": REQUEST, "detail": DENIED}, "at": "2026-11-27T10:01:00Z"}},
             "update-helper", said["start"]),
        ]:
            body.clear()
            body.update(plain)
            body.update(change)
            # the backup's line (#update-backup) is a plain paragraph, the other two are result lines
            text, elements = software_says(page, element, want, lined=element != "update-backup")
            assert text == want, f"{what}: {text!r}"
            assert elements == 0, f"{what}: the line is text"
    finally:
        page.unroute(UPDATE)
        show_view(page, "tiles")


# A code's tokens, each answer with its text in English and German.
TOKENS = [
    ({"error": "device 0a0204 moved, but its new life was not started: stayed", "code": "device_life_not_started",
      "params": {"device": "0a0204", "reason": "stayed"}},
     {"en": "0a0204 moved, but its new life was not started: it stayed in its room",
      "de": "0a0204 ist umgezogen, aber sein neues Leben wurde nicht begonnen: es blieb in seinem Raum"}),
    ({"error": "the predecessor 0123 is still in the cube's list: give predecessor as one of [room0 remove]",
      "code": "replaces_choice_needed",
      "params": {"uuid": "0123", "choices": ["room0", "remove"]}},
     {"en": "the predecessor 0123 is still in the cube's list; choose one of: out of its room (room 0), off the cube",
      "de": "der Vorgänger 0123 steht noch in der Liste des Cubes; wähle eine Möglichkeit: aus dem Raum nehmen (Raum 0), vom Cube entfernen"}),
    ({"error": "the predecessor 0123 is hidden: there is nothing to choose for it, leave predecessor out",
      "code": "replaces_choice_unused",
      "params": {"uuid": "0123", "state": "hidden"}},
     {"en": "the predecessor 0123 is hidden: there is nothing to choose for it",
      "de": "der Vorgänger 0123 ist ausgeblendet: für ihn gibt es nichts zu wählen"}),
    ({"error": "device 0a0204 moved, but its new life was not started: later", "code": "device_life_not_started",
      "params": {"device": "0a0204", "reason": "later"}},
     {"en": "0a0204 moved, but its new life was not started: later",
      "de": "0a0204 ist umgezogen, aber sein neues Leben wurde nicht begonnen: later"}),
]


def test_token_said_by_its_text(page, case):
    """device_life_not_started's reason stayed, replaces_choice_needed's
    choices and replaces_choice_unused's state are said by their texts,
    err.<code>.<token>, in the page's language, German at de; a token
    without a text, as the server gave it."""
    for answer, said in TOKENS:
        text = page.evaluate("(a) => refusalText(a, '', '')", answer)
        assert text == said[case.lang], f"{answer['code']} {answer['params']}: {text!r}"
