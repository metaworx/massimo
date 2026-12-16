# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → Maintenance, Time zone (AP Apartments v1.4, Block 4,
D51-E), as the owner: the server's time zone setting (server.time_zone) is
a text field with the zone names the browser knows as its list, saved when
the field is left, its line naming the zone; a zone that names no place
(UTC, an offset, GMT, Etc/…, CET) shows a warning notice, a named one
takes it away; an unknown name is refused in the page's language; and the
server's log alert for such a zone is raised by the change and settles
itself when a named zone is set. Each case puts the setting back."""
import json

from conftest import api_call
from helpers import named_buttons, saved_line, scroll_width, setting, show_view, wait_until

KEY = "server.time_zone"


def alerts():
    """The open alerts of the time zone's warning, as GET /api/v1/log/alerts gives them."""
    got = api_call("GET", "api/v1/log/alerts") or []
    return [a for a in (got.get("alerts", got) if isinstance(got, dict) else got) if a.get("kind") == "time_zone"]


def test_the_zone_is_saved_and_warned_of(page, case, watch):
    """The field shows the stored zone, with a list of names; a named zone
    is saved with its line naming it and no warning; UTC is saved with the
    warning notice, the server's alert raised, and Europe/Zurich takes the
    notice and settles the alert; an unknown name is refused in the page's
    language and the setting stays."""
    watch.expected.append(("/api/v1/settings", 400))  # the unknown name is the test's
    was = setting(KEY).get("value") or ""
    try:
        api_call("PUT", "api/v1/settings", {KEY: "Europe/Zurich"})
        show_view(page, "maint")
        field = page.locator("#server-zone")
        assert wait_until(page, "document.querySelector('#server-zone').value === 'Europe/Zurich'", 5), "the stored zone shown"
        assert field.is_enabled(), "read, so open"
        assert field.get_attribute("aria-describedby") == "server-zone-text", "described by its line"
        assert page.evaluate("document.querySelector('#server-zone').list.options.length") > 50, "the names the browser knows are offered"
        assert page.locator("#server-zone-warn").count() == 0, "a named zone: no warning"

        field.fill("Asia/Tokyo")
        field.press("Enter")
        said = saved_line(page, "Asia/Tokyo")
        assert wait_until(page, "document.querySelector('#server-zone-msg').textContent === %s" % json.dumps(said), 5), "the line names the zone"
        assert setting(KEY).get("value") == "Asia/Tokyo", "stored"
        assert page.locator("#server-zone-warn").count() == 0, "still named"

        field.fill("UTC")
        field.press("Enter")
        assert wait_until(page, "!!document.querySelector('#server-zone-warn')", 5), "UTC: the warning notice"
        assert page.locator("#server-zone-warn").inner_text() == page.evaluate("t('maint.zoneUnnamed')"), "its text"
        assert setting(KEY).get("value") == "UTC", "stored"
        assert len(alerts()) == 1, f"the server's alert raised once: {alerts()}"

        field.fill("Europe/Zurich")
        field.press("Enter")
        assert wait_until(page, "!document.querySelector('#server-zone-warn')", 5), "a named zone takes the notice away"
        assert alerts() == [], "and the alert settles itself"

        # emptied, the field sends null: the server writes the system's own zone
        field.fill("Asia/Tokyo")
        field.press("Enter")
        assert wait_until(page, "document.querySelector('#server-zone-msg').textContent.includes('Asia/Tokyo')", 5), "a zone of its own"
        system = setting(KEY).get("default")
        assert system, "the system's zone is the default"
        field.fill("")
        field.press("Enter")
        said = saved_line(page, system)
        assert wait_until(page, "document.querySelector('#server-zone-msg').textContent === %s" % json.dumps(said), 5), "the line names the system's zone"
        assert setting(KEY).get("value") == system, "the system's zone stored, not the old value"
        assert wait_until(page, "document.querySelector('#server-zone').value === %s" % json.dumps(system), 5), "and shown"

        field.fill("Mars/Olympus")
        field.press("Enter")
        bad = page.evaluate("([k, a]) => t(k, a)", ["err.setting_zone_bad", {"key": KEY, "zone": "Mars/Olympus"}])
        assert wait_until(page, "document.querySelector('#server-zone-msg').textContent.includes(%s)" % json.dumps(bad), 5), "refused in the page's language"
        assert setting(KEY).get("value") == system, "the setting stays"
        named_buttons(page, "System settings → Maintenance, Time zone")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        api_call("PUT", "api/v1/settings", {KEY: was or None})
        show_view(page, "tiles")
