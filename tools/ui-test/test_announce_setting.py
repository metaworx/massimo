# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → Maintenance, Announce on the LAN (AP AnnounceSetting
v1.0, Block 2), as the owner: the test server listens on the loopback
without -announce, so the choice is Automatic and the server does not
announce itself. On is stored and waits for the next restart; where
-announce or MASSIMO_ANNOUNCE decides, the choice is read-only and says
so. A save's line names the choice (AP ServerLimits v1.1, Block 4). Each
case puts the setting back."""
import json

from conftest import api_call
from helpers import fixed_read, named_buttons, scroll_width, show_view, wait_until, saved_line, setting


def test_announce_choice(page, case):
    """Automatic at first, the hint, which the list names as its
    description, saying the server does not announce itself; On is
    stored, its line naming it, as high as it was while empty, so that
    the rows below stay where they were, and the hint says it waits for
    the restart."""
    api_call("PUT", "api/v1/settings", {"announce": None})
    try:
        show_view(page, "maint")
        sel = page.locator("#announce-mode")
        now = page.evaluate("t('maint.announceNowOff')")
        assert wait_until(page, "document.querySelector('#announce-text').textContent.endsWith(%s)" % json.dumps(now), 5), \
            "the hint is filled: the server does not announce itself now"
        assert sel.get_attribute("aria-describedby") == "announce-text", "the list described by its hint"
        assert sel.is_enabled() and sel.input_value() == "auto", "Automatic, and the choice open"
        height = "document.querySelector('#announce-msg').getBoundingClientRect().height"
        before, empty = page.locator("#announce-text").inner_text(), page.evaluate(height)
        assert empty > 0, "the empty line keeps its place"
        sel.select_option("on")
        said = saved_line(page, page.evaluate("t('maint.announceOn')"))
        assert wait_until(page, "document.querySelector('#announce-msg').textContent === %s" % json.dumps(said), 5), "the change says it saved On"
        assert "ok" in (page.locator("#announce-msg").get_attribute("class") or ""), "saved"
        assert page.evaluate(height) == empty, f"the line as high as while empty: {page.evaluate(height)}, {empty}"
        assert setting("announce").get("value") == "on", "on stored"
        assert setting("announce").get("in_effect") == "off", "in effect only at the next start"
        after = page.locator("#announce-text").inner_text()
        assert after != before, "the hint says the change waits for the restart"
        named_buttons(page, "System settings → Maintenance")
        assert scroll_width(page) <= case.width, "no horizontal scroll in System settings → Maintenance"
    finally:
        api_call("PUT", "api/v1/settings", {"announce": None})
        show_view(page, "tiles")


def test_announce_fixed(page, case, reads):
    """Where the variable decides, the choice is read-only and names it."""

    def fixed(body):
        if "announce" in body:
            body["announce"]["fixed_by"] = "MASSIMO_ANNOUNCE"
            body["announce"]["in_effect"] = "on"
        return body

    reads.change("**/api/v1/settings", fixed)
    try:
        show_view(page, "maint")
        # disabled before the settings' read too: the hint naming the variable is the read's
        assert fixed_read(page, "#announce-mode", "MASSIMO_ANNOUNCE"), "read-only where the variable decides, the hint naming it"
    finally:
        show_view(page, "tiles")
        reads.clear("**/api/v1/settings")


def test_announce_fixed_by_the_app(page, case, reads):
    """Where the app that carries the server decides (app/core), the choice
    is read-only and says so in a sentence of the page's language: the
    API's "the app" is no flag or variable to name in it."""

    def fixed(body):
        if "announce" in body:
            body["announce"]["fixed_by"] = "the app"
            body["announce"]["in_effect"] = "off"
        return body

    reads.change("**/api/v1/settings", fixed)
    try:
        show_view(page, "maint")
        want = page.evaluate("t('maint.announceFixedByApp') + ' ' + t('maint.announceNowOff')")
        assert wait_until(page, "document.querySelector('#announce-text').textContent === %s" % json.dumps(want), 5), \
            f"the sentence of the app: {page.locator('#announce-text').inner_text()}"
        assert page.locator("#announce-mode").is_disabled(), "no choice"
        assert case.lang == "en" or "the app" not in want, "no English words in another language"
    finally:
        show_view(page, "tiles")
        reads.clear("**/api/v1/settings")
