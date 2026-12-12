# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""My profile explains its controls (AP Oidc v1.2, Block 11): an ⓘ
for each group, the display name, the password, the sessions and keys
and, with a sign-in provider, the linked accounts, each labelled and
opening its explanation below the group; the sessions and keys' and the
linked accounts' at the right end of the title, their text under the
title (AP Dropdowns v1.3, Blocks 8 and 11), the others behind the group's
last button."""
from conftest import URL, api_call
from helpers import named_buttons, show_view, wait_rooms, FakeProvider, OIDC_CLIENT_ID, OIDC_SECRET

KEYS = ["profileName", "profilePassword", "profileTokens", "profileLinked"]


def test_profile_help(page, case):
    key = f"help-{case.width}-{case.lang}"
    provider = FakeProvider(f"help-{case.width}-{case.lang}@example.com")
    api_call("POST", "api/v1/providers", {"key": key, "name": "Help", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    try:
        page.goto(URL)
        wait_rooms(page)
        show_view(page, "profile")
        page.locator("#profile-name form").wait_for(state="visible")
        named_buttons(page, "My profile with its help")
        for k in KEYS:
            btn = page.locator(f".help-btn[aria-controls^='help-{k}-']")
            assert btn.count() == 1, f"one ⓘ for {k}"
            titled = k in ("profileTokens", "profileLinked")
            assert btn.locator("xpath=ancestor::h3[contains(@class, 'group-title')]").count() == (1 if titled else 0), \
                f"{k}: the ⓘ in the title's row of Sessions and keys and of Linked accounts alone"
            if k == "profilePassword":
                page.locator("#me-password summary").click()
            text = page.locator("#" + btn.get_attribute("aria-controls"))
            assert text.is_hidden(), f"{k}: hidden until asked for"
            btn.click()
            assert text.is_visible() and text.inner_text() == page.evaluate(f"t('help.{k}')"), f"{k}: its explanation"
            assert btn.get_attribute("aria-expanded") == "true"
            btn.click()
            assert text.is_hidden(), f"{k}: closed again"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
        provider.close()
