# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings' lists follow the data in place (AP UiParts, Block 10):
a draft typed in one panel stays, the element it was with what is typed
and the focus, through an action in another panel and a reload of the
list, and so does the new item's form; what a user's settings form holds
not saved shows as the disk in the section's pill, which opens it, and on
☰ and its System settings, the worse of it and the log's (AP UnsavedMarks,
Block 5); a user gone from the server forgets its form. At a sign-out,
and for another user signed in after an expired session, nothing typed,
no list and no key shown once is left. A Cube restore's Send asks a
warning first (AP Dropdowns v1.3, Block 14). The users the tests make are
removed again, and nothing typed is saved."""
import json
import re

import pytest

from conftest import URL, api_call, case_ended, raw_call
from helpers import (assert_error_colour, close_result, fill_pair, open_add_user, OPERATOR_PASSWORD, focus_in_turn, frames, has_focus, hold, mark, own_id, pause_clock, reads_of, released, replaced, safe_route,
                     scaled_ms, sent_requests, settled, show_view, sign_out, undo, unhold, wait_held, wait_rooms, wait_until, sign_in, expire, sign_out_asked, VIEWER,
                     choose_dots, click_aside, dots_button, open_fold, open_system_panel, scroll_width,
                     sign_off, remove_user, revoke_keys, IG_STUB, LEAVING_DIALOG, OIDC_CLIENT_ID, OIDC_SECRET, REQ_STUB, alerts_route, menu_mark,
                     stub_integrations, own_page, request_taken, remove_role, answered, card_dots)

OP = ".user-panel[data-name='operator']"


def make_user(name):
    """A viewer the test makes, gone first where a run before left it."""
    undo(f"the user {name}", lambda: api_call("DELETE", "api/v1/users/" + name))
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "admin-pass-1"})


def reload_users(page):
    """The list read again, as a change made in My profile does (MassimoParts.users.load)."""
    page.evaluate("MassimoParts.users.load()")
    frames(page)


def leave(page):
    """The focus out of the form, onto the section's ⋯, which holds Add a user: the form is left."""
    card_dots(page, "sys-users").focus()
    frames(page)


def test_a_users_draft_stays_through_another_panel_and_a_reload(page, case, after_pages):
    """The operator's display name typed and its role chosen, not saved:
    a save in another user's panel and a reload of the list keep the
    operator's panel, its fields and Save the elements they were, with
    what is typed; the focus in the field stays through the reload. The
    new user's form, with a name typed, stays too."""
    other = f"adm-{case.width}-{case.lang}"
    make_user(other)
    try:
        panel = open_system_panel(page, OP)
        name = panel.locator("input[name=display_name]")
        typed = f"typed {case.width}"
        name.fill(typed)
        panel.locator("select[name=role]").select_option("guest")
        open_add_user(page)
        page.locator("#user-new input[name=name]").fill("not-sent")
        sels = [OP + " input[name=display_name]", OP + " select[name=role]", OP + " button[type=submit]", "#user-new input[name=name]"]
        mark(page, sels)
        name.focus()
        reload_users(page)
        assert replaced(page, sels) == [], f"the same elements after a reload: {replaced(page, sels)}"
        assert page.evaluate("document.activeElement.name") == "display_name", "the focus where it was"
        assert name.input_value() == typed and panel.locator("select[name=role]").input_value() == "guest", "what is typed kept"
        mine = open_system_panel(page, f".user-panel[data-name='{other}']")
        mine.locator("input[name=display_name]").fill("Saved here")
        mine.locator("button[type=submit]").click()
        assert wait_until(page, "document.getElementById('users-msg').classList.contains('ok')", 5), "the other user saved"
        assert wait_until(page, f"document.querySelector(\".user-panel[data-name='{other}'] > summary .panel-name\").textContent === 'Saved here'",
                          5), "and shown under its new name"
        assert replaced(page, sels) == [], f"the same elements after a save in another panel: {replaced(page, sels)}"
        assert name.input_value() == typed and page.locator("#user-new input[name=name]").input_value() == "not-sent", "what is typed kept"
        panel.locator(".form-reset").click()
        stored = (api_call("GET", "api/v1/users/operator") or {}).get("display_name") or ""
        assert name.input_value() == stored, "Reset takes the stored name back"
        page.locator("#user-new .form-cancel").click()
    finally:
        after_pages(lambda: remove_user(other))
    show_view(page, "tiles")


def test_a_users_pill_and_the_menu_say_unsaved(page, case, watch):
    """The operator's display name typed and the form left: the section's
    pill shows the disk naming the user, ☰ the amber mark, alone on its
    badge's disc, and its System settings the disk; the pill's item opens
    the panel, closed meanwhile, with the focus in the form. A save that
    fails turns all three red, and a warning of the log beside it leaves ☰
    red; Reset clears them, and the log's warning alone leaves ☰ amber."""
    alerts = []
    alerts_route(page, alerts)
    page.evaluate("MassimoParts.log.loadAlerts()")
    panel = open_system_panel(page, OP)
    name = panel.locator("input[name=display_name]")
    name.fill("Unsaved name")
    leave(page)
    pill = page.locator("#sys-users .section-pill .problems")
    assert wait_until(page, "!!document.querySelector('#sys-users .section-pill .problems')", 5), "the section's pill"
    want = page.evaluate("(n) => t('form.unsavedItem', {form: t('users.formName', {name: n})})",
                         page.locator(OP + " > summary .panel-name").inner_text())
    menu = "#nav-menu > summary .mark-sign"
    item = "#menu-system .menu-unsaved"
    assert "tone-warn" in (page.locator(menu).get_attribute("class") or ""), "☰ amber"
    disc = page.locator("#nav-menu > summary .menu-badge").evaluate("(b) => [b.children.length, b.offsetWidth, b.offsetHeight]")
    assert disc == [1, 18, 18], f"nothing counted: the badge the sign's disc: {disc}"
    assert "tone-warn" in (page.locator(item).get_attribute("class") or ""), "System settings with the disk"
    assert page.evaluate("t('problem.unsaved')") in (page.locator("#nav-menu > summary").get_attribute("aria-label") or ""), "said in ☰'s name"
    panel.locator("> summary").click()
    assert not panel.evaluate("(d) => d.open"), "the panel closed"
    pill.locator("summary").click()
    action = pill.locator(".problem-action")
    assert action.inner_text().strip() == want, f"the item names the form: {action.inner_text()!r}"
    action.click()
    assert wait_until(page, "document.querySelector(%r).open" % OP, 5), "the item opens the panel"
    assert wait_until(page, "document.activeElement && document.activeElement.closest(%r)" % (OP + " form"), 5), "the focus in its form"
    assert name.input_value() == "Unsaved name", "what is typed kept"

    safe_route(page, "**/api/v1/users/operator", lambda r: r.fulfill(status=500, content_type="application/json", body='{"error":"refused"}')
               if r.request.method == "PUT" else r.continue_())
    try:
        panel.locator("button[type=submit]").click()
        assert wait_until(page, "document.querySelector(%r)?.classList.contains('tone-bad')" % menu, 5), "a failed save: ☰ red"
        assert "tone-bad" in (page.locator(item).get_attribute("class") or ""), "and System settings' disk"
        alerts.append({"id": 900101, "kind": "disconnected", "level": "warn", "cube_serial": "KEQ0000100", "time": "2026-11-14T20:00:00Z"})
        page.evaluate("MassimoParts.log.loadAlerts()")
        frames(page)
        assert "tone-bad" in (page.locator(menu).get_attribute("class") or ""), "the worse of the two: red"
    finally:
        page.unroute("**/api/v1/users/operator")
    watch.problems[:] = [p for p in watch.problems if "status of 500" not in p]
    panel.locator(".form-reset").click()
    assert wait_until(page, "!document.querySelector('#sys-users .section-pill .problems')", 5), "Reset: no pill"
    assert page.locator(item).count() == 0, "no disk on System settings"
    assert "tone-warn" in (page.locator(menu).get_attribute("class") or ""), "☰ amber for the log alone"
    alerts.clear()
    page.evaluate("MassimoParts.log.loadAlerts()")
    assert wait_until(page, "!document.querySelector(%r)" % menu, 5), "nothing on ☰"
    show_view(page, "tiles")


def test_a_user_gone_forgets_its_form(page, case, after_pages):
    """A user removed by another client while its form holds a change: the
    next load of the list drops its panel and its disk."""
    other = f"gone-{case.width}-{case.lang}"
    make_user(other)
    try:
        panel = open_system_panel(page, f".user-panel[data-name='{other}']")
        panel.locator("input[name=display_name]").fill("Typed and gone")
        leave(page)
        assert wait_until(page, "!!document.querySelector('#sys-users .section-pill .problems')", 5), "its disk"
        answered(page)  # the open panel's reads over before its user goes
        remove_user(other)
        reload_users(page)
        assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{other}']\")", 5), "its panel gone"
        assert wait_until(page, "!document.querySelector('#sys-users .section-pill .problems')", 5), "and its disk"
        assert not page.evaluate("MassimoParts.leaving.changes()"), "nothing left to lose"
    finally:
        after_pages(lambda: remove_user(other))
    show_view(page, "tiles")


def type_everything(page, label):
    """In the operator's panel a display name typed and a key made, which
    the page shows once, and the new user's form with a name and a new
    password typed twice (the page holds a key, which has no Reset
    password…); the key's text."""
    panel = open_system_panel(page, OP)
    panel.locator("input[name=display_name]").fill("Typed by the first")
    open_fold(page, OP + " .key-new")
    panel.locator("input[name=label]").fill(label)
    panel.locator(".create-key").click()
    assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % (OP + " .user-key-box"), 5), "the key shown"
    key = panel.locator(".user-key").inner_text().strip()
    assert key, "a key"
    open_add_user(page)
    page.locator("#user-new input[name=name]").fill("typed-new-user")
    fill_pair(page, "user-new-password", "secret-of-the-first")
    return key


def nothing_left(page, key):
    """Nothing of the first user's lists in the page: no panel, no form,
    nothing typed, not the key."""
    frames(page)
    html = page.evaluate("document.body.innerHTML")
    for what in ("Typed by the first", "typed-new-user", key):
        assert what not in html, f"{what!r} is gone"
    assert page.evaluate("[...document.querySelectorAll('input')].every((i) => i.value !== 'secret-of-the-first')"), "the password typed is gone"
    assert page.locator(".user-panel").count() == 0 and page.locator("#user-new form").count() == 0, "no list, no new user's form"
    assert not page.evaluate("MassimoParts.leaving.changes()"), "no draft"


def test_sign_out_forgets_the_users(new_context, case, watch, guard):
    """The owner's page with a display name and a password typed, a key
    shown once and the new user's form: Sign out, and the operator signed
    in finds none of it."""
    label = f"ui-test-signout-{case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, token=True, ready="started")
    try:
        key = type_everything(page, label)
        sign_out(page)
        assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks first"
        page.locator(LEAVING_DIALOG + " .dialog-go").click()
        sign_in(page, "operator", OPERATOR_PASSWORD)
        nothing_left(page, key)
    finally:
        revoke_keys(label, exact=True)


def test_another_user_after_a_401_finds_no_users(new_context, case, watch, guard):
    """The same, the session taken as expired: the operator signed in
    instead finds none of it."""
    label = f"ui-test-expired-{case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, token=True, ready="started")
    try:
        key = type_everything(page, label)
        expire(page)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        nothing_left(page, key)
    finally:
        revoke_keys(label, exact=True)


ROLE_OP = ".role-panel[data-key='operator']"


def make_role(key):
    """A role the test makes with read alone, gone first where a run before left it."""
    remove_role(key)
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})


def test_a_roles_draft_stays_through_another_panel_and_a_reload(page, case):
    """The operator role's name typed and a capability switched, not saved:
    a save in another role's panel and System settings shown again keep
    the panel, its fields and Save the elements they were, with what is
    changed; the form left, the section's pill shows its disk; Reset
    clears it. The new role's form, with a key typed, stays too."""
    other = f"adm{case.width}{case.lang}"
    make_role(other)
    try:
        panel = open_system_panel(page, ROLE_OP)
        panel.locator("input[name=name]").fill("Typed role")
        open_fold(page, ROLE_OP + " .role-caps-fold")
        switch = panel.locator(".cap-grid .switch").last
        was = switch.locator("input").is_checked()
        switch.click()
        card_dots(page, "sys-roles", "#role-add")
        page.locator("#role-new input[name=key]").fill("notsent")
        sels = [ROLE_OP + " input[name=name]", ROLE_OP + " .cap-grid .switch:last-child input", ROLE_OP + " button[type=submit]", "#role-new input[name=key]"]
        mark(page, sels)
        mine = open_system_panel(page, f".role-panel[data-key='{other}']")
        mine.locator("input[name=name]").fill("Saved role")
        mine.locator("button[type=submit]").click()
        assert wait_until(page, "document.getElementById('roles-msg').classList.contains('ok')", 5), "the other role saved"
        show_view(page, "tiles")
        show_view(page, "system")
        assert wait_until(page, f"document.querySelector(\".role-panel[data-key='{other}'] > summary .panel-name\").textContent === 'Saved role'", 5), \
            "the other role under its new name"
        assert replaced(page, sels) == [], f"the same elements: {replaced(page, sels)}"
        assert panel.locator("input[name=name]").input_value() == "Typed role", "the name typed kept"
        assert switch.locator("input").is_checked() != was, "the capability switched kept"
        assert page.locator("#role-new input[name=key]").input_value() == "notsent", "the new role's key kept"
        assert wait_until(page, "!!document.querySelector('#sys-roles .section-pill .problems')", 5), "the roles' pill shows its disk"
        panel.locator(".form-reset").click()
        assert switch.locator("input").is_checked() == was, "Reset takes the stored set back"
        assert wait_until(page, "!document.querySelector('#sys-roles .section-pill .problems')", 5), "and the pill goes"
        page.locator("#role-new .form-cancel").click()
    finally:
        remove_role(other)
    show_view(page, "tiles")


def test_a_capability_refused_shows_it_as_stored(page, case, watch):
    """A capability switched for every role, its PUT refused: the switch
    shows the user's position while the request runs and the capability as
    stored after it, and the roles' line says why. Nothing is stored."""
    held, sent = [], []
    safe_route(page, "**/api/v1/capabilities/*", lambda r: (sent.append(r), held.append(r)))
    try:
        show_view(page, "system")
        switch = page.locator("#caps-list .cap-on").first
        switch.wait_for()
        was = switch.locator("input").is_checked()
        switch.click()
        assert wait_held(page, held) and len(sent) == 1, "the PUT is sent"
        assert switch.locator("input").is_checked() != was, "the user's position while it runs"
        held[0].fulfill(status=403, content_type="application/json", body='{"error":"refused here"}')
        assert wait_until(page, "document.getElementById('roles-msg').classList.contains('bad')", 5), "the roles' line says it failed"
        assert switch.locator("input").is_enabled() and switch.locator("input").is_checked() == was, "shown as stored"
    finally:
        unhold(page, "**/api/v1/capabilities/*", held)
    watch.problems[:] = [p for p in watch.problems if "status of 403" not in p]
    show_view(page, "tiles")


def test_a_providers_draft_stays_and_its_secret_is_kept_nowhere(page, case):
    """A provider made off by the test: its name and a client secret typed
    in its panel, not saved, stay through System settings shown again,
    the elements they were; the form left, the section's pill shows its
    disk; Reset clears both."""
    key = f"adm{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    api_call("POST", "api/v1/providers", {"key": key, "name": "Admin test", "issuer": "https://issuer.example.org", "client_id": "x", "enabled": False})
    sel = f".provider-panel[data-key='{key}']"
    try:
        panel = open_system_panel(page, sel)
        panel.locator("input[name=name]").fill("Typed provider")
        panel.locator("input[name=client_secret]").fill("secret-typed-here")
        sels = [sel + " input[name=name]", sel + " input[name=client_secret]", sel + " button[type=submit]"]
        mark(page, sels)
        card_dots(page, "sys-providers").focus()
        show_view(page, "tiles")
        show_view(page, "system")
        assert wait_until(page, "!!document.querySelector('#sys-providers .section-pill .problems')", 5), "the providers' pill shows its disk"
        assert replaced(page, sels) == [], f"the same elements: {replaced(page, sels)}"
        assert panel.locator("input[name=name]").input_value() == "Typed provider", "the name typed kept"
        assert panel.locator("input[name=client_secret]").input_value() == "secret-typed-here", "the secret typed kept in its field"
        panel.locator(".form-reset").click()
        assert panel.locator("input[name=client_secret]").input_value() == "", "Reset clears the secret"
        assert wait_until(page, "!document.querySelector('#sys-providers .section-pill .problems')", 5), "and the pill goes"
    finally:
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


# Each list's Add: its card, its item in the card's ⋯, its form's place, the form's first field and a later one.
ADDERS = {"user": ("sys-users", "#user-add", "#user-new", "name", "password"), "role": ("sys-roles", "#role-add", "#role-new", "key", "name"),
          "provider": ("sys-providers", "#provider-add", "#provider-new", "key", "issuer")}


@pytest.mark.clock
@pytest.mark.parametrize("what", list(ADDERS))
def test_a_new_items_form_keeps_the_focus_where_it_is_typed_in(page, case, what):
    """Add a user, a role or a provider, chosen in the card's ⋯: the form
    takes the focus in its first field as it is drawn, not a frame later; what is typed in a later
    field at once, before the page's next frame, stays there, and so do the
    focus and what is typed next. Under the paused clock, the page's next
    frame comes when the test runs it, after the typing: a slow page's late
    frame took the focus back to the first field, and the rest of what was
    typed went there (a provider's issuer into its key, a new user's
    password into its name; CI, 2026-11-21)."""
    card, add, box, first, later = ADDERS[what]
    show_view(page, "system")
    card_dots(page, card).click()  # the menu open before the clock stops, its item chosen under the stopped clock
    page.locator(add).wait_for(state="visible")
    pause_clock(page)
    try:
        page.locator(add).click()
        form = page.locator(box)
        drawn = page.evaluate("(b) => document.activeElement.closest(b) ? document.activeElement.name : null", box)
        form.locator(f"[name={later}]").fill("typed")
        page.clock.run_for(200)  # the page's next frames, and their tasks
        assert page.evaluate("document.activeElement.name") == later, "the focus stays in the field typed in"
        page.keyboard.type("-on")
        assert form.locator(f"[name={later}]").input_value() == "typed-on", "what is typed next goes on there"
        assert form.locator(f"[name={first}]").input_value() == "", "and nothing into the first field"
        assert drawn == first, f"the form took the focus in its first field as it was drawn, not {drawn}"
    finally:
        page.clock.resume()
        page.locator(box + " .form-cancel").click()
    assert wait_until(page, f"document.activeElement === document.querySelector('#{card} .section-menu > details.dots > summary')", 5), \
        "Cancel gives the focus back to the card's ⋯"
    show_view(page, "tiles")


def test_an_integrations_drafts_stay_and_a_request_keeps_its_choice(page, case):
    """An integration's name typed and a capability of its maximum switched,
    and a request's maximum narrowed, none of it sent: Look again and
    System settings shown again keep the panels, their fields and their
    buttons the elements they were, with what is typed and chosen; the
    forms left, the section's pill shows their disks; Reset clears them.
    The fixture's server does not look on the LAN, so GET …/found is
    answered as looking, with nothing found, and Look again is there.
    The request and the integration are stubbed (stub_integrations):
    nothing is registered."""
    reads_of(page).change("**/api/v1/integrations/found*", lambda body: dict(body or {}, looks=True, found=[]))
    made = stub_integrations(page)
    try:
        show_view(page, "system")
        sel = f".integration-panel[data-uuid='{made[0]}']"
        req = f".integration-request[data-uuid='{made[1]}']"
        panel = open_system_panel(page, sel)
        panel.locator(f"#integration-name-{made[0]}").fill("Typed integration")
        cap = panel.locator(".integration-max .switch").last
        was = cap.locator("input").is_checked()
        cap.click()
        request = page.locator(req)
        request.locator(".switch").first.click()
        sels = [f"#integration-name-{made[0]}", sel + " .integration-max .switch:last-child input", sel + " .integration-max button[type=submit]",
                req + " .switch:first-child input", req + " .approve-integration"]
        mark(page, sels)
        card_dots(page, "sys-integrations", "#integrations-look")
        assert wait_until(page, "!document.querySelector('#sys-integrations .section-menu > details.dots > summary').classList.contains('busy')", 10), "looked again"
        show_view(page, "tiles")
        show_view(page, "system")
        assert wait_until(page, "!!document.querySelector('#sys-integrations .section-pill .problems')", 5), "the section's pill shows the disks"
        assert replaced(page, sels) == [], f"the same elements: {replaced(page, sels)}"
        assert page.locator(f"#integration-name-{made[0]}").input_value() == "Typed integration", "the name typed kept"
        assert cap.locator("input").is_checked() != was, "the maximum switched kept"
        assert not request.locator(".switch").first.locator("input").is_checked(), "the request's choice kept"
        for form in ("form.integration-name", "form.integration-max"):
            panel.locator(form + " .form-reset").click()
        assert wait_until(page, "!document.querySelector('#sys-integrations .section-pill .problems')", 5), "Reset: no pill"
    finally:
        page.unroute(f"**/api/v1/integrations/{made[0]}")
    show_view(page, "tiles")


def cap_switch(form, label):
    """The switch of a capability in form, by its label."""
    return form.locator(".switch").filter(has=form.page.locator(".switch-label", has_text=re.compile("^" + re.escape(label) + "$")))


def test_an_integrations_maximum_holds_restart_with_update_or_reboot(page, case, watch):
    """A request's maximum and an integration's: restart on, off and with
    why while update or reboot is on, since each includes it, and free
    again with them off; Approve and Save the maximum send the maximum as
    switched, without what is held alone. The request and the
    integration are stubbed (stub_integrations, the request's own read
    too), the approval answered 409: nothing is registered or stored."""
    reads_of(page).change("**/api/v1/integrations/found*", lambda body: dict(body or {}, looks=True, found=[]))
    made = stub_integrations(page)
    safe_route(page, f"**/api/v1/integrations/{made[1]}", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(REQ_STUB)))
    watch.expected.append((f"/api/v1/integrations/{made[1]}/approve", 409))
    approved = []

    def approve(route):
        approved.append(route.request.post_data_json)
        route.fulfill(status=409, content_type="application/json", body=json.dumps({"error": "held by the test"}))
    safe_route(page, f"**/api/v1/integrations/{made[1]}/approve", approve)
    puts, reread = [], []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/api/v1/integrations/" + made[0]) else None)
    # the save's read of the list, and of the open panel's integration, before its stub goes
    page.on("response", lambda r: reread.append(r.url) if puts and r.request.method == "GET" and r.url.endswith("/api/v1/integrations/" + made[0]) else None)
    try:
        show_view(page, "system")
        update, restart, reboot, why = page.evaluate("[t('cap.update'), t('cap.restart'), t('cap.reboot'), t('cap.included')]")
        request = page.locator(f".integration-request[data-uuid='{made[1]}']")
        request.wait_for()
        sw = cap_switch(request, restart)
        box = sw.locator("input")
        # A request's maximum is the whole ceiling at first: restart held by both.
        assert box.is_checked() and box.is_disabled() and sw.locator(".flag").inner_text() == why, "restart on, off and with why"
        cap_switch(request, update).click()
        assert box.is_checked() and box.is_disabled(), "still held by reboot"
        cap_switch(request, reboot).click()
        assert box.is_checked() and box.is_enabled() and sw.locator(".flag").count() == 0, "free, as chosen"
        sw.click()
        assert not box.is_checked(), "switched off"
        cap_switch(request, update).click()
        assert box.is_checked() and box.is_disabled(), "held again by update"
        request.locator(".approve-integration").click()
        assert wait_held(page, approved), "the approval sent"
        sent = approved[0]["max_caps"]
        assert "update" in sent and "read" in sent and "restart" not in sent and "reboot" not in sent, f"the approval's maximum as switched: {sent}"

        panel = open_system_panel(page, f".integration-panel[data-uuid='{made[0]}']")
        form = panel.locator("form.integration-max")
        sw = cap_switch(form, restart)
        box = sw.locator("input")
        assert IG_STUB["max_caps"] == ["read", "setpoint"], "the stub's maximum holds neither"
        for holder in (update, reboot):
            assert not box.is_checked() and box.is_enabled() and sw.locator(".flag").count() == 0, "restart off and free, as stored"
            cap_switch(form, holder).click()
            assert box.is_checked() and box.is_disabled() and sw.locator(".flag").inner_text() == why, f"restart on, off and with why, {holder} on"
            cap_switch(form, holder).click()
        assert not box.is_checked() and box.is_enabled(), "free again with both off"
        cap_switch(form, update).click()
        form.locator("button[type=submit]").click()
        assert wait_held(page, puts), "the maximum sent"
        assert [sorted(p["max_caps"]) for p in puts] == [["read", "setpoint", "update"]], f"sent {puts}"
        assert wait_held(page, reread), "the integration read again after the save"
    finally:
        page.unroute(f"**/api/v1/integrations/{made[0]}")
        page.unroute(f"**/api/v1/integrations/{made[1]}")
    show_view(page, "tiles")


SERIAL = "KEQ0000100"
CUBE_BOX = "#cube-backup .backup-box"


def take_backup():
    """A backup taken by hand for the test; its id."""
    return api_call("POST", f"api/v1/cubes/{SERIAL}/backups", {})["id"]


def drop_backup(bid):
    undo(f"the backup {bid}", lambda: api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{bid}"))


def first_row(page, where):
    """The box's first row once its list is shown; a manual backup taken last is the newest."""
    row = page.locator(f"{where} .backups-list .backup-row").first
    row.wait_for(timeout=scaled_ms(10))
    return row


def test_a_backup_box_keeps_its_question(page, case):
    """On Cube settings a backup's Delete asking and the format chosen: the
    list read again keeps the question, the row's buttons and the choice
    the elements they were (backup.js drew the list again and dropped the
    question); a change of page takes the question back (AP Dropdowns
    v1.0), the row's menu and the choice staying. A restore's
    plan asked for there shows in Maintenance's fold of the same Cube
    (Cube backups) as well, as backup.js had it too, and Cancel takes it
    away in both.
    Nothing is deleted or restored."""
    bid = take_backup()
    try:
        show_view(page, "cube")
        row = first_row(page, CUBE_BOX)
        page.locator(CUBE_BOX + " .backup-bar select").select_option("json")
        choose_dots(row, ".backup-row-delete")
        row.locator(".confirm-box").wait_for()
        sels = [CUBE_BOX + " .backup-row .confirm-no", CUBE_BOX + " .backup-row .backup-menu > summary", CUBE_BOX + " .backup-row .backup-menu button",
                CUBE_BOX + " .backup-bar select"]
        mark(page, sels)
        page.evaluate("MassimoParts.backups.cubeChanged()")  # the list read again, the page not left
        answered(page)
        frames(page)
        assert replaced(page, sels) == [], f"the same elements: {replaced(page, sels)}"
        assert page.locator(CUBE_BOX + " .backup-bar select").input_value() == "json", "the format kept"
        show_view(page, "tiles")
        show_view(page, "cube")
        first_row(page, CUBE_BOX)
        frames(page)
        assert row.locator(".confirm-box").count() == 0, "a change of page takes the question back"
        assert replaced(page, sels[1:]) == [], f"the row's menu and the choice stay: {replaced(page, sels[1:])}"
        choose_dots(row, ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan").wait_for(timeout=scaled_ms(10))
        show_view(page, "maint")
        fold = page.locator(f"#backups-cubes > .backup-fold[data-serial='{SERIAL}']")
        if not fold.evaluate("(d) => d.open"):
            fold.locator("> summary").click()
        fold.locator(".restore-plan").wait_for()
        fold.locator(".restore-actions button").first.click()
        assert wait_until(page, "!document.querySelector('.restore-plan')", 5), "Cancel takes the plan away in both"
    finally:
        drop_backup(bid)
    show_view(page, "tiles")


def test_sign_out_forgets_the_backups(new_context, case, watch, guard):
    """A restore's plan shown on Cube settings and a box's message: Sign
    out, and the operator signed in finds no plan and no list of the
    owner's."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    bid = take_backup()
    try:
        show_view(page, "cube")
        row = first_row(page, CUBE_BOX)
        choose_dots(row, ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan").wait_for(timeout=scaled_ms(10))
        sign_out(page)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        frames(page)
        assert page.locator(".restore-plan").count() == 0, "no plan"
        assert page.locator(".backup-row").count() == 0, "no list"
    finally:
        drop_backup(bid)


# --- the rework after the second reading -----------------------------------


def test_cube_settings_unsaved_mark_the_menu(page, case):
    """UnsavedMarks D24: a Cube's name typed on Cube settings and the form
    left, Rooms shown: ☰ carries the amber mark and its Cube settings the
    disk; Reset clears both."""
    show_view(page, "cube")
    field = page.locator("#cube-page-body .cube-form input[name=name]")
    field.fill("Typed Cube name")
    # the focus on Reset is still inside the form: nothing is left yet; Rooms
    # shown hides Cube settings, which takes the focus out of the form: left
    page.locator("#cube-page-body .cube-form .form-reset").focus()
    show_view(page, "tiles")
    assert wait_until(page, "!!document.querySelector('#menu-cube .menu-unsaved.tone-warn')", 5), "Cube settings with the disk"
    assert menu_mark(page) == "tone-warn", "☰ amber"
    show_view(page, "cube")
    page.locator("#cube-page-body .cube-form .form-reset").click()
    assert wait_until(page, "!document.querySelector('#menu-cube .menu-unsaved')", 5), "Reset: no disk"
    assert menu_mark(page) == "", "nothing on ☰"
    show_view(page, "tiles")


def test_the_pill_opens_a_folded_card(page, case):
    """A1: the operator's display name typed and left, the card folded,
    Rooms and System settings shown again: the pill's item unfolds the
    card and opens the panel with the focus in its form."""
    panel = open_system_panel(page, OP)
    name = panel.locator("input[name=display_name]")
    name.fill("Typed and folded")
    leave(page)
    page.locator("#sys-users .section-fold").click()
    assert wait_until(page, "document.getElementById('sys-users').classList.contains('folded')", 5), "the card folded"
    show_view(page, "tiles")
    show_view(page, "system")
    pill = page.locator("#sys-users .section-pill .problems")
    pill.locator("summary").click()
    pill.locator(".problem-action").click()
    assert wait_until(page, "!document.getElementById('sys-users').classList.contains('folded')", 5), "the card unfolded"
    assert wait_until(page, "document.activeElement && document.activeElement.closest(%r)" % (OP + " form"), 5), "the focus in its form"
    assert name.is_visible() and name.input_value() == "Typed and folded", "in sight, what is typed kept"
    panel.locator(".form-reset").click()
    show_view(page, "tiles")


def press_remove(panel, remove_sel, menu):
    """The panel's Remove pressed: the button in its form's footer, or, with
    menu, its item in the menu ⋯ of its head (a role's, a provider's; AP
    Dropdowns v1.3, Block 10)."""
    if menu:
        choose_dots(panel, remove_sel, own=True)
    else:
        panel.locator(remove_sel).click()


def remove_question(page, panel, remove_sel, other_save, reload, menu=False):
    """An item's Remove asking: it stays through a save in another panel and
    the list read again; System settings left, it is taken back (AP
    Dropdowns v1.0); asked again, its Yes is there. With menu its Remove is
    an item of the menu ⋯ of the panel's head."""
    press_remove(panel, remove_sel, menu)
    panel.locator(".confirm-box").wait_for()
    mark(page, [".confirm-box .confirm-yes"])
    other_save()
    reload()
    frames(page)
    assert panel.locator(".confirm-box").is_visible(), "the question stays"
    assert replaced(page, [".confirm-box .confirm-yes"]) == [], "the same question"
    show_view(page, "tiles")
    show_view(page, "system")
    frames(page)
    assert panel.locator(".confirm-box").count() == 0, "a change of page takes it back"
    press_remove(panel, remove_sel, menu)
    panel.locator(".confirm-box").wait_for()


def submit_quietly(field):
    """The field's form sent without a click, which would close an open
    question."""
    field.evaluate("(e) => { e.form.requestSubmit(); }")


def deletes_of(page, sent):
    page.on("request", lambda r: sent.append(r.url) if r.method == "DELETE" else None)


def test_a_users_remove_question_stays_and_removes_that_user(page, case, after_pages):
    """A4: a user's Remove asking stays through a save in another panel and
    a reload, and goes with a change of page; asked again, its Yes sends
    that user's DELETE and nothing else."""
    victim, other = f"rmq-{case.width}-{case.lang}", f"rmo-{case.width}-{case.lang}"
    make_user(victim)
    make_user(other)
    sent = []
    try:
        panel = open_system_panel(page, f".user-panel[data-name='{victim}']")
        mine = open_system_panel(page, f".user-panel[data-name='{other}']")

        def save_other():
            mine.locator("input[name=display_name]").fill("Saved meanwhile")
            submit_quietly(mine.locator("input[name=display_name]"))
            assert wait_until(page, "document.getElementById('users-msg').classList.contains('ok')", 5), "the other saved"

        remove_question(page, panel, ".remove-user", save_other, lambda: reload_users(page), menu=True)
        deletes_of(page, sent)
        panel.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{victim}']\")", 5), "the user removed"
        assert [u for u in sent if "/users/" in u] == [URL.rstrip("/") + f"/api/v1/users/{victim}"], f"its DELETE alone: {sent}"
    finally:
        after_pages(lambda: remove_user(victim), lambda: remove_user(other))
    show_view(page, "tiles")


def test_a_roles_remove_question_stays_and_removes_that_role(page, case):
    """A4: a role's Remove asking, the same."""
    victim, other = f"rmq{case.width}{case.lang}", f"rmo{case.width}{case.lang}"
    make_role(victim)
    make_role(other)
    sent = []
    try:
        panel = open_system_panel(page, f".role-panel[data-key='{victim}']")
        mine = open_system_panel(page, f".role-panel[data-key='{other}']")

        def save_other():
            mine.locator("input[name=name]").fill("Saved meanwhile")
            submit_quietly(mine.locator("input[name=name]"))
            assert wait_until(page, "document.getElementById('roles-msg').classList.contains('ok')", 5), "the other saved"

        remove_question(page, panel, ".remove-role", save_other, lambda: None, menu=True)
        deletes_of(page, sent)
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith("/api/v1/roles")):  # the list read after the DELETE
            panel.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".role-panel[data-key='{victim}']\")", 5), "the role removed"
        assert [u for u in sent if "/roles/" in u] == [URL.rstrip("/") + f"/api/v1/roles/{victim}"], f"its DELETE alone: {sent}"
    finally:
        remove_role(victim)
        remove_role(other)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_providers_remove_question_stays_and_removes_that_provider(page, case):
    """A4: a provider's Remove asking, the same; providers made off. The
    page holds a session of the owner's, its password just entered
    (fresh_session), so that the other provider's change is not asked (AP
    KeyLife v1.3, Block 10)."""
    victim, other = f"rmq{case.width}{case.lang}", f"rmo{case.width}{case.lang}"
    for k in (victim, other):
        undo(f"the provider {k}", lambda k=k: api_call("DELETE", f"api/v1/providers/{k}"))
        api_call("POST", "api/v1/providers", {"key": k, "name": k, "issuer": "https://issuer.example.org", "client_id": "x", "enabled": False})
    sent = []
    try:
        panel = open_system_panel(page, f".provider-panel[data-key='{victim}']")
        mine = open_system_panel(page, f".provider-panel[data-key='{other}']")

        def save_other():
            mine.locator("input[name=name]").fill("Saved meanwhile")
            submit_quietly(mine.locator("input[name=name]"))
            assert wait_until(page, "document.getElementById('providers-msg').classList.contains('ok')", 5), "the other saved"

        remove_question(page, panel, ".remove-provider", save_other, lambda: None, menu=True)
        deletes_of(page, sent)
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith("/api/v1/providers")):  # the list read after the DELETE
            panel.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{victim}']\")", 5), "the provider removed"
        assert [u for u in sent if "/providers/" in u] == [URL.rstrip("/") + f"/api/v1/providers/{victim}"], f"its DELETE alone: {sent}"
    finally:
        for k in (victim, other):
            undo(f"the provider {k}", lambda k=k: api_call("DELETE", f"api/v1/providers/{k}"))
    show_view(page, "tiles")


def test_a_remove_question_goes_with_its_user(page, case, after_pages):
    """C2: a user's Remove asking, the user removed by another client: the
    list read again drops the panel, and no question and no Yes is left."""
    victim = f"rmg-{case.width}-{case.lang}"
    make_user(victim)
    try:
        panel = open_system_panel(page, f".user-panel[data-name='{victim}']")
        choose_dots(panel, ".remove-user", own=True)
        panel.locator(".confirm-box").wait_for()
        answered(page)  # the open panel's reads over before its user goes
        remove_user(victim)
        reload_users(page)
        assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{victim}']\")", 5), "its panel gone"
        assert page.locator("#sys-users-body .confirm-box, #sys-users-body .confirm-yes").count() == 0, "no question, no Yes"
    finally:
        after_pages(lambda: remove_user(victim))
    show_view(page, "tiles")


def test_a_key_made_is_gone_at_the_next_read(page, case):
    """A12: a key just made shows once: the panel closed and opened again,
    which reads the keys again, shows it no more."""
    label = f"ui-test-once-{case.width}-{case.lang}"
    revoke_keys(label, exact=True)
    try:
        panel = open_system_panel(page, OP)
        open_fold(page, OP + " .key-new")
        panel.locator("input[name=label]").fill(label)
        panel.locator(".create-key").click()
        box = OP + " .user-key-box"
        assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % box, 5), "the key shown"
        panel.locator("> summary").click()
        panel.locator("> summary").click()
        assert wait_until(page, "document.querySelector(%r).classList.contains('hidden')" % box, 5), "gone at the next read"
        assert not panel.locator(".user-key").inner_text().strip(), "its text too"
    finally:
        revoke_keys(label, exact=True)
    show_view(page, "tiles")


def switch_saved_at_once(page, switch, pattern):
    """A switch saved at once, enabled once its setting is read, its PUT
    held: Space shows the user's position while it runs and keeps the focus
    on the switch; a second Space sends nothing and changes nothing shown;
    refused, the stored position again, the focus still on the switch."""
    held, sent = [], []
    hold(page, pattern, "PUT", held, sent)
    try:
        box = switch.locator("input")
        assert settled(page, box.is_enabled, bool)[0], "the switch enabled, its setting read"
        was = box.is_checked()
        box.focus()
        page.keyboard.press("Space")
        assert wait_held(page, held), "the PUT is sent"
        frames(page)
        assert box.is_checked() != was, "the user's position while it runs"
        assert box.evaluate("(e) => e === document.activeElement"), "the focus stays on the switch"
        page.keyboard.press("Space")
        frames(page)
        assert box.is_checked() != was and len(sent) == 1, f"a second press sends nothing and changes nothing shown: {len(sent)}"
        held[0].fulfill(status=403, content_type="application/json", body='{"error":"refused here"}')
        assert wait_until(page, f"document.activeElement && document.activeElement.checked === {str(was).lower()}", 5), "refused: as stored"
        assert box.evaluate("(e) => e === document.activeElement"), "the focus still on the switch"
    finally:
        unhold(page, pattern, held)


def test_a_capability_switch_keeps_the_focus(page, case, watch):
    """A5, B4: a capability for every role, refused: the position shown
    while it runs, the focus kept, the stored one after it. Nothing is
    stored."""
    show_view(page, "system")
    cap = page.locator("#caps-list .cap-on").first
    cap.wait_for()
    switch_saved_at_once(page, cap, "**/api/v1/capabilities/*")
    watch.problems[:] = [p for p in watch.problems if "status of 403" not in p]
    show_view(page, "tiles")


def test_two_capabilities_switched_while_one_saves(page, case, watch):
    """C3: two capabilities switched one after the other while the first's
    PUT is held: both PUTs go out and both positions hold; refused, both
    show as stored again. Nothing is stored."""
    held, sent = [], []
    hold(page, "**/api/v1/capabilities/*", "PUT", held, sent)
    try:
        show_view(page, "system")
        first, second = page.locator("#caps-list .cap-on").nth(0), page.locator("#caps-list .cap-on").nth(1)
        first.wait_for()
        was = [first.locator("input").is_checked(), second.locator("input").is_checked()]
        first.click()
        assert wait_held(page, held), "the first PUT is sent"
        with page.expect_request(lambda r: r.method == "PUT" and "/capabilities/" in r.url):
            second.click()
        frames(page)
        assert len(held) == 2, f"both PUTs go out: {len(held)}"
        assert [first.locator("input").is_checked(), second.locator("input").is_checked()] == [not was[0], not was[1]], "both positions hold"
        for r in held:
            r.fulfill(status=403, content_type="application/json", body='{"error":"refused here"}')
        assert wait_until(page, "(() => { const s = document.querySelectorAll('#caps-list .cap-on input'); return s[0].checked === %s && s[1].checked === %s; })()"
                          % (str(was[0]).lower(), str(was[1]).lower()), 5), "refused: both as stored"
    finally:
        unhold(page, "**/api/v1/capabilities/*", held)
    watch.problems[:] = [p for p in watch.problems if "status of 403" not in p]
    show_view(page, "tiles")


def test_an_identity_form_goes_with_its_provider(page, case, provider, after_pages):
    """C4: a draft in an identity's Change form, its provider removed in
    Sign-in providers: no pill, nothing on ☰."""
    user, key = f"idp-{case.width}-{case.lang}", f"idp{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    make_user(user)
    api_call("POST", "api/v1/providers", {"key": key, "name": "Gone", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "email": f"gone-{case.width}{case.lang}@example.org"})
    try:
        page.goto(URL)  # the enabled providers read again
        wait_rooms(page)
        panel = open_system_panel(page, f".user-panel[data-name='{user}']")
        row = panel.locator(".user-identities li[data-id]")
        row.wait_for()
        choose_dots(row, ".change-identity")
        row.locator(".identity-change input[name=account]").fill("draft@example.org")
        leave(page)
        assert wait_until(page, "!!document.querySelector('#sys-users .section-pill .problems')", 5), "the pill names it"
        prov = open_system_panel(page, f".provider-panel[data-key='{key}']")
        choose_dots(prov, ".remove-provider", own=True)
        prov.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{key}']\")", 5), "the provider removed"
        assert wait_until(page, "!document.querySelector('#sys-users .section-pill .problems')", 5), "no pill"
        assert menu_mark(page) == "", "nothing on ☰"
    finally:
        after_pages(lambda: remove_user(user))
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def test_a_closed_panel_reads_no_identities(page, case, provider, after_pages):
    """D3: a user's panel with an identity opened and closed again, no
    draft in its forms: a change in another panel sends no GET of its
    identities."""
    user, other, key = f"idq-{case.width}-{case.lang}", f"ido-{case.width}-{case.lang}", f"idq{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    make_user(user)
    make_user(other)
    api_call("POST", "api/v1/providers", {"key": key, "name": "Quiet", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "email": f"quiet-{case.width}{case.lang}@example.org"})
    gets = []
    try:
        page.goto(URL)  # the enabled providers read again
        wait_rooms(page)
        panel = open_system_panel(page, f".user-panel[data-name='{user}']")
        panel.locator(".user-identities li[data-id]").wait_for()
        panel.locator("> summary").click()
        page.on("request", lambda r: gets.append(r.url) if r.method == "GET" and r.url.endswith(f"/users/{user}/identities") else None)
        mine = open_system_panel(page, f".user-panel[data-name='{other}']")
        mine.locator("input[name=display_name]").fill("Saved elsewhere")
        answered(page)  # the reads of the panel as it opened, which are not the change's
        with request_taken(page, f"/users/{other}/identities"):  # the change's reads
            mine.locator("button[type=submit]").click()
        answered(page)  # and every other read the change set off
        assert gets == [], f"no read of the closed panel's identities: {gets}"
    finally:
        after_pages(lambda: remove_user(user), lambda: remove_user(other))
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def test_integrations_may_ask_keeps_the_focus(page, case, watch):
    """B4: "Integrations may ask", refused: the same."""
    show_view(page, "system")
    asks = page.locator("#sys-integrations-body .switch").first
    asks.wait_for()
    switch_saved_at_once(page, asks, "**/api/v1/settings")
    watch.problems[:] = [p for p in watch.problems if "status of 403" not in p]
    show_view(page, "tiles")


def test_a_held_write_stops_at_the_cleanup(page, case):
    """unhold, the kit's cleanup of a route that held writes (AP
    SteadyTests v1.9, D47-A): a write the test did not answer is aborted
    and stores nothing, where page.unroute alone lets it through to the
    server; one the test answered is passed over."""
    pattern, key = "**/api/v1/settings", "integrations.requests"
    send = "() => { window.__puts = window.__puts || []; api('PUT', 'api/v1/settings', {'%s': false}).then(() => window.__puts.push('taken'), () => window.__puts.push('failed')); }" % key
    api_call("PUT", "api/v1/settings", {key: None})
    held, sent = [], []
    try:
        hold(page, pattern, "PUT", held, sent)
        try:
            page.evaluate(send)
            page.evaluate(send)
            assert wait_held(page, held, n=2), "both writes held"
            held[0].fulfill(status=200, content_type="application/json", body="{}")
        finally:
            unhold(page, pattern, held)
        assert wait_until(page, "(window.__puts || []).slice().sort().join() === 'failed,taken'", 5), "the one answered taken, the other aborted"
        assert api_call("GET", "api/v1/settings")[key].get("value") != "false", "nothing stored"
    finally:
        api_call("PUT", "api/v1/settings", {key: None})


@pytest.mark.parametrize("view, controls", [
    ("system", {"integration-requests": "integrations.requests", "password-login": "auth.password_login",
                "password-reveal": "auth.password_reveal"}),
    ("maint", {"announce-mode": "announce", "interval-poll": "poll_interval", "interval-refresh": "refresh_interval",
               "interval-discover": "discover_interval", "interval-duty": "duty_wait",
               "limit-window-warn": "window_warn_after", "limit-window-alert": "window_alert_after", "limit-stale": "stale_after",
               "limit-stale-wall": "stale_after_wall", "limit-log-keep": "log.keep_days", "limit-audit-keep": "audit.keep_days",
               "limit-commands-keep": "commands.keep_days"}),
])
def test_a_setting_saved_at_once_waits_for_its_read(page, case, view, controls):
    """AP SteadyTests v1.9, D47-A: a setting saved at once whose stored
    value is read after its control is drawn is disabled until a read has
    given it: whether integrations may ask, the password sign-in and the
    password fields' eye; the announcement (useSetRow), the Cube intervals
    and the Limits card's rows (StepSelect; v1.10, the upward merge). Every
    read of the settings is held while the controls are looked at; read,
    each is enabled but where a flag of the server decides, and a press on
    it meanwhile sends nothing. Fails on the page before, where each was
    enabled with a position that was not read."""
    held = []
    ids = list(controls)
    disabled = "(ids) => ids.map((id) => { const e = document.getElementById(id); return e && e.disabled; })"
    hold(page, "**/api/v1/settings", "GET", held, [])
    try:
        show_view(page, view)
        assert wait_held(page, held), "the settings asked for"
        for i in ids:
            page.locator("#" + i).wait_for(state="attached")
        frames(page)
        assert page.evaluate(disabled, ids) == [True] * len(ids), f"drawn, their settings not read: each disabled ({ids})"
        puts = sent_requests(page, "PUT", "**/api/v1/settings")
        for i in ids:
            box = page.locator("#" + i)
            # a switch is pressed at its label, as the user does; a list at itself
            (box.locator("xpath=ancestor::label[1]") if box.get_attribute("type") == "checkbox" else box).click(force=True)
        frames(page)
        assert puts == [], f"a press on a control not read sends nothing: {[r.post_data_json for r in puts]}"
        for route in held:
            route.continue_()
    finally:
        page.unroute("**/api/v1/settings")  # lets a read held since through
    stored = api_call("GET", "api/v1/settings")
    fixed = [bool(stored.get(key, {}).get("fixed_by")) for key in controls.values()]
    assert settled(page, lambda: page.evaluate(disabled, ids), lambda got: got == fixed)[0], \
        f"read: each enabled but where a flag decides ({dict(zip(ids, fixed))})"
    if view == "system":
        for i, key in controls.items():
            assert page.locator("#" + i).is_checked() == (stored.get(key, {}).get("value") != "false"), f"{i} shows {key} as stored"
    else:
        assert page.locator("#announce-mode").input_value() == (stored["announce"].get("value") or "auto"), "the announcement as stored"
        assert all(page.locator("#" + i).input_value() for i in ids[1:]), "each interval shows its value"
    show_view(page, "tiles")


@pytest.mark.clock
@pytest.mark.fresh_session
def test_an_identitys_change(page, case, provider, after_pages):
    """A2, A3: an identity at an enabled provider, its Change typed and
    left: the pill names it; saved with another e-mail, the form closes;
    changed again and the identity removed, nothing names it any more:
    no pill, no mark on ☰, nothing for the leaving dialog. The page holds
    a session of the owner's, its password just entered (fresh_session),
    so that the change of the identity is not asked (AP KeyLife v1.3,
    Block 10)."""
    user, key = f"idc-{case.width}-{case.lang}", f"idc{case.width}{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    make_user(user)
    api_call("POST", "api/v1/providers", {"key": key, "name": "Ident", "issuer": provider.issuer, "client_id": OIDC_CLIENT_ID, "client_secret": OIDC_SECRET})
    api_call("POST", f"api/v1/users/{user}/identities", {"provider": key, "email": f"first-{case.width}{case.lang}@example.org"})
    try:
        page.goto(URL)  # the enabled providers read again
        wait_rooms(page)
        panel = open_system_panel(page, f".user-panel[data-name='{user}']")
        row = panel.locator(".user-identities li[data-id]")
        row.wait_for()
        choose_dots(row, ".change-identity")
        field = row.locator(".identity-change input[name=account]")
        field.fill(f"second-{case.width}{case.lang}@example.org")
        held, sent = [], []
        url = f"**/api/v1/users/{user}/identities/*"
        hold(page, url, "PUT", held, sent)
        try:
            row.locator(".identity-change button[type=submit]").click()
            assert wait_held(page, held), "Save sends"
            assert dots_button(row).get_attribute("aria-busy") == "true", "⋯ turns while the change is sent"
            dots_button(row).click()
            row.locator(".change-identity").click()
            frames(page)
            assert row.locator(".identity-change").is_visible(), "while it saves, Change… leaves the box open"
            assert row.locator(".remove-identity").is_disabled(), "and Remove is off, no second box beside it"
            held[0].continue_()
            row.locator(".identity-change").wait_for(state="hidden")  # saved, the box closes
        finally:
            unhold(page, url, held)
        assert row.locator(".remove-identity").is_enabled(), "Remove on again"
        choose_dots(row, ".change-identity")
        sel = f".user-panel[data-name='{user}'] .user-identities li[data-id]"
        # the clock paused: the page's next frame comes only when the test runs it, so that
        # a focus given a frame late, in an effect, is not there yet when Enter is pressed
        pause_clock(page)
        try:
            back = focus_in_turn(page, sel + " .identity-change .form-cancel", sel + " .identity-menu > summary")
            page.keyboard.press("Enter")  # at once, before the next frame: ⋯, where the focus is, opens its menu
            opened = page.evaluate("(s) => document.querySelector(s)?.open === true", sel + " .identity-menu")
            page.clock.run_for(200)
        finally:
            page.clock.resume()
        assert back, "Cancel gives the focus back to ⋯ in the drawing that shows it"
        assert opened, "Enter at once opens ⋯'s menu: the focus was on it before the next frame"
        row.locator(".change-identity").click()
        row.locator(".identity-change input[name=account]").fill("third@example.org")
        leave(page)
        assert wait_until(page, "!!document.querySelector('#sys-users .section-pill .problems')", 5), "the pill names it"
        choose_dots(row, ".remove-identity")
        asked = page.evaluate("([e, p]) => t('users.identityRemoveAsk', { email: e, provider: p })", ["second-%d%s@example.org" % (case.width, case.lang), "Ident"])
        assert row.locator(".confirm-box .confirm-text").inner_text() == asked, "Remove asks, naming the account"
        row.locator(".confirm-box .confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".user-panel[data-name='{user}'] .user-identities li[data-id]\")", 5), "removed"
        assert wait_until(page, "!document.querySelector('#sys-users .section-pill .problems')", 5), "no pill"
        assert menu_mark(page) == "", "nothing on ☰"
        assert not page.evaluate("MassimoParts.leaving.changes()"), "nothing for the leaving dialog"
    finally:
        after_pages(lambda: remove_user(user))
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def made_integrations(case, n=1):
    """Requests the test makes, the first approved; their uuids. Each has
    an installation of its own (own_id): an integration revoked at the
    end stays, disabled, and a request from its installation, the next
    run's, would join it."""
    made = []
    for k in range(n):
        status, req = raw_call("POST", "api/v1/integrations/requests",
                               {"kind": "homeassistant", "name": f"Rw {k} {case.width} {case.lang}",
                                "instance_id": own_id(f"rw{k}{case.width}{case.lang}"),
                                "url": "http://192.0.2.33:8123", "version": "2026.11.1"})
        assert status == 201, "the request is taken"
        made.append((req["id"], req["code"]))
    api_call("POST", f"api/v1/integrations/{made[0][0]}/approve", {"max_caps": ["read"]})
    return made


@pytest.mark.clock
def test_an_approval_is_followed_across_pages_and_not_while_folded(page, case):
    """B1: an approval whose key waits: the card folded, no GET of it goes
    while the page's clock is run on past the readings' pace (3 s in their
    first minute); Rooms shown and System settings again, unfolded, the key
    collected meanwhile is said."""
    made = made_integrations(case)
    uuid, code = made[0]
    gets = []
    page.on("request", lambda r: gets.append(r.url) if r.method == "GET" and r.url.endswith(f"/integrations/{uuid}") else None)
    try:
        show_view(page, "system")
        page.locator(f".integration-panel[data-uuid='{uuid}'] .integration-key-waiting").wait_for(state="attached")
        page.locator("#sys-integrations .section-fold").click()
        assert wait_until(page, "document.getElementById('sys-integrations').classList.contains('folded')", 5), "the card folded"
        before = len(gets)
        page.clock.run_for(5000)  # past the reading's next tick
        frames(page)
        assert len(gets) == before, f"no reading while folded: {gets[before:]}"
        show_view(page, "tiles")
        status, key = raw_call("GET", f"api/v1/integrations/requests/{uuid}?code={code}")
        assert status == 200 and key["key"], "the key collected"
        show_view(page, "system")
        page.locator("#sys-integrations .section-fold").click()
        want = page.evaluate("(n) => t('integrations.collected', {name: n})", f"Rw 0 {case.width} {case.lang}")
        assert wait_until(page, f"!document.querySelector(\".integration-panel[data-uuid='{uuid}'] .integration-key-waiting\")", 10), \
            "the panel follows the collection"
        assert wait_until(page, f"document.getElementById('integrations-msg').textContent === {json.dumps(want)}", 10), "and says so"
    finally:
        case_ended(uuid)
        page.evaluate("localStorage.removeItem('massimo.fold.sys-integrations')")
    show_view(page, "tiles")


def integrations_typed(page, case):
    """A request's choice narrowed, an integration's name typed and its
    panel open with its users; the uuids."""
    made = stub_integrations(page)
    show_view(page, "system")
    panel = open_system_panel(page, f".integration-panel[data-uuid='{made[0]}']")
    panel.locator(f"#integration-name-{made[0]}").fill("Typed by the first")
    page.locator(f".integration-request[data-uuid='{made[1]}'] .switch").first.click()


def integrations_gone(page):
    frames(page)
    assert page.locator(".integration-panel, .integration-request").count() == 0, "no integration, no request"
    assert page.locator("#sys-integrations .section-badges").inner_text().strip() == "", "the card's counts cleared"


def test_sign_out_forgets_the_integrations(new_context, case, watch, guard):
    """B2: Sign out, and the operator signed in finds no integration, no
    request, nothing typed and no counts."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    integrations_typed(page, case)
    sign_out_asked(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    integrations_gone(page)


def test_another_user_after_a_401_finds_no_integrations(new_context, case, watch, guard):
    """B2: the same, the session taken as expired."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    integrations_typed(page, case)
    expire(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    integrations_gone(page)


def test_another_user_after_a_401_finds_no_backups(new_context, case, watch, guard):
    """B2: a restore's plan shown, the session taken as expired: the
    operator signed in finds no plan and no list."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    bid = take_backup()
    try:
        show_view(page, "cube")
        choose_dots(first_row(page, CUBE_BOX), ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan").wait_for(timeout=scaled_ms(10))
        expire(page)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        frames(page)
        assert page.locator(".restore-plan").count() == 0 and page.locator(".backup-row").count() == 0, "no plan, no list"
    finally:
        drop_backup(bid)


@pytest.mark.parametrize("how", ["sign-out", "expired"])
def test_a_late_list_of_integrations_reaches_nothing_of_the_next_user(new_context, case, watch, guard, how):
    """B3: the integrations' list read again and held while the session
    ends; let go once the operator is in, it shows nothing of the first
    user."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    made = stub_integrations(page)
    lists = []
    try:
        show_view(page, "system")
        page.locator(f".integration-request[data-uuid='{made[1]}']").wait_for()
        hold(page, "**/api/v1/integrations", "GET", lists, [])
        show_view(page, "tiles")
        show_view(page, "system")
        assert wait_held(page, lists), "the list asked for"
        sign_off(page, how)
        for r in lists:
            released(page, r, fallback=True)  # to the stub's answer, which holds the first user's integrations
        frames(page)
        assert page.locator(".integration-request, .integration-panel").count() == 0, "no integration of the first"
    finally:
        page.unroute("**/api/v1/integrations")


@pytest.mark.parametrize("how", ["sign-out", "expired"])
def test_a_late_plan_reaches_nothing_of_the_next_user(new_context, case, watch, guard, how):
    """B3: a restore's plan asked for and held while the session ends; let
    go once the operator is in, it shows nothing."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    bid = take_backup()
    plans = []
    try:
        show_view(page, "cube")
        hold(page, "**/restore/plan*", "POST", plans, [])
        choose_dots(first_row(page, CUBE_BOX), ".backup-row-restore")
        assert wait_held(page, plans), "the plan asked for"
        sign_off(page, how)
        for r in plans:
            released(page, r)
        frames(page)
        assert page.locator(".restore-plan").count() == 0, "no plan"
    finally:
        unhold(page, "**/restore/plan*", plans)
        drop_backup(bid)


PLAN = {"plan": "rw-plan", "steps": [{"what": "set the name", "radio": False}], "notes": [], "radio_commands": 0, "duty_cost_pct": 0,
        "budget": {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-11-15T10:00:00Z"}}


def test_a_running_restore_stays_in_sight(page, case):
    """B5: a restore sent and running (its steps come on the stream): its
    Cube's Restore… and Restore from file… are off in both places, so no
    plan replaces it; once it is done they are on again. The plan and the
    restore are stubbed: nothing is restored."""
    bid = take_backup()
    safe_route(page, "**/restore/plan*", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(PLAN)))
    restores = []

    def restore(route):
        restores.append(route.request.url)
        route.fulfill(status=202, content_type="application/json", body='{"id":"rw-run"}')
    safe_route(page, f"**/cubes/{SERIAL}/restore?*", restore)
    try:
        show_view(page, "cube")
        choose_dots(first_row(page, CUBE_BOX), ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan .restore-actions button.primary").click()
        page.locator(CUBE_BOX + " .restore-plan .confirm-yes").click()  # Send asks first (AP Dropdowns v1.3, Block 14)
        assert wait_held(page, restores), "the restore sent to its stub, before the test goes on and its route goes"
        page.evaluate("(s) => MassimoParts.backups.restoreEvent({kind: 'restore_step', cube: s, restore: {id: 'rw-run', step: 1, ok: true}})", SERIAL)
        frames(page)
        assert page.locator(CUBE_BOX + " .restore-file").is_disabled(), "Restore from file… off"
        assert first_row(page, CUBE_BOX).locator(".backup-row-restore").is_disabled(), "Restore… off"
        show_view(page, "maint")
        fold = page.locator(f"#backups-cubes > .backup-fold[data-serial='{SERIAL}']")
        if not fold.evaluate("(d) => d.open"):
            fold.locator("> summary").click()
        assert fold.locator(".restore-file").is_disabled(), "off in Cube backups too"
        page.evaluate("(s) => MassimoParts.backups.restoreEvent({kind: 'restore_done', cube: s, restore: {id: 'rw-run', ok: true, state: 'done', sent: 1}})", SERIAL)
        assert wait_until(page, f"!document.querySelector(\"#backups-cubes > .backup-fold[data-serial='{SERIAL}'] .restore-file\").disabled", 5), "on again"
        fold.locator(".restore-actions button").first.click()
    finally:
        page.unroute("**/restore/plan*")
        page.unroute(f"**/cubes/{SERIAL}/restore?*")
        drop_backup(bid)
    show_view(page, "tiles")


def test_a_restore_unseen_at_a_resync(page, case):
    """C11: a restore sent and running, its end lost: a resync of the stream
    (dispatched on the page's stream as the server sends one) shows it as
    one whose end the page did not see, and its Restore buttons are back.
    The plan and the restore are stubbed: nothing is restored."""
    bid = take_backup()
    safe_route(page, "**/restore/plan*", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(PLAN)))
    restores = []

    def restore(route):
        restores.append(route.request.url)
        route.fulfill(status=202, content_type="application/json", body='{"id":"rw-lost"}')
    safe_route(page, f"**/cubes/{SERIAL}/restore?*", restore)
    try:
        show_view(page, "cube")
        choose_dots(first_row(page, CUBE_BOX), ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan .restore-actions button.primary").click()
        page.locator(CUBE_BOX + " .restore-plan .confirm-yes").click()  # Send asks first (AP Dropdowns v1.3, Block 14)
        assert wait_held(page, restores), "the restore sent to its stub, before the test goes on and its route goes"
        page.evaluate("(s) => MassimoParts.backups.restoreEvent({kind: 'restore_step', cube: s, restore: {id: 'rw-lost', step: 1, ok: true}})", SERIAL)
        assert wait_until(page, f"document.querySelector('{CUBE_BOX} .restore-file').disabled", 5), "running: Restore from file… off"
        page.evaluate("() => state.events.dispatchEvent(new MessageEvent('resync', { data: '{}' }))")
        want = page.evaluate("t('restore.unseen')")
        assert wait_until(page, f"document.querySelector('{CUBE_BOX} .restore-result')?.textContent === {json.dumps(want)}", 5), "its end not seen, said"
        assert page.locator(CUBE_BOX + " .restore-file").is_enabled(), "Restore from file… back"
        assert first_row(page, CUBE_BOX).locator(".backup-row-restore").is_enabled(), "Restore… back"
        assert_error_colour(page, CUBE_BOX + " .restore-result")
        # the run's end is one outcome: closed by its ×, it stays closed where Cube backups draws the plan
        close_result(page, CUBE_BOX + " .restore-result")
        show_view(page, "maint")
        fold = page.locator(FOLD)
        if not fold.evaluate("(d) => d.open"):
            fold.locator("> summary").click()
        assert fold.locator(".restore-result").count() == 1 and not fold.locator(".restore-result").is_visible(), "closed there too"
        show_view(page, "cube")
        page.locator(CUBE_BOX + " .restore-actions button").first.click()
    finally:
        page.unroute("**/restore/plan*")
        page.unroute(f"**/cubes/{SERIAL}/restore?*")
        drop_backup(bid)
    show_view(page, "tiles")


RESTORE = f"**/cubes/{SERIAL}/restore?*"
FOLD = f"#backups-cubes > .backup-fold[data-serial='{SERIAL}']"
# A plan's Send, the question it asks and its Yes, under the plan's selector.
SEND = " .restore-actions > button.primary"
ASKED = " .restore-actions .float.confirm-box"
YES = ASKED + " .confirm-yes"


def stub_plan(page, plan=PLAN):
    """The plan asked for answered with plan: nothing is planned."""
    safe_route(page, "**/restore/plan*", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(plan)))


def open_plan(page, where):
    """A stored backup's plan shown in the box of where, "cube" (Cube
    settings) or "maint" (Maintenance's fold of the Cube); the plan's selector."""
    if where == "cube":
        show_view(page, "cube")
        box = CUBE_BOX
    else:
        show_view(page, "maint")
        open_fold(page, FOLD)
        box = FOLD + " .backup-box"
    choose_dots(first_row(page, box), ".backup-row-restore")
    page.locator(box + " .restore-plan").wait_for(timeout=scaled_ms(10))
    return box + " .restore-plan"


def end_restore(page, plan, rid):
    """The restore of id rid ends, as the stream says, and its plan is closed."""
    page.evaluate("(a) => MassimoParts.backups.restoreEvent({kind: 'restore_done', cube: a[0], restore: {id: a[1], ok: true, state: 'done', sent: 1}})",
                  [SERIAL, rid])
    page.locator(plan + " .restore-actions button").first.click()
    assert wait_until(page, "!document.querySelector('.restore-plan')", 5), "the plan closed"


@pytest.mark.parametrize("where", ["cube", "maint"])
def test_send_asks_before_a_restore_goes(page, case, where):
    """B14 (AP Dropdowns v1.3, D35-A): a stored backup's plan on Cube
    settings and in Maintenance's fold alike: Send asks a warning under it,
    named as Send is, saying what the commands change, and sends nothing;
    Escape and Cancel give Send the focus, and a click outside sends
    nothing; an Enter held down that opened it presses nothing; Yes, which
    Enter presses, sends the restore once, Send staying in the page, off,
    while it is sent; once it is taken the question and Send go, the plan
    stays and its title has the focus. The plan and the restore are stubbed:
    nothing is restored."""
    bid = take_backup()
    held, sent = [], []
    stub_plan(page)
    hold(page, RESTORE, "POST", held, sent)
    try:
        plan = open_plan(page, where)
        send, box = page.locator(plan + SEND), page.locator(plan + ASKED)
        label = page.evaluate("(n) => tn('restore.send', n)", 1)
        assert send.inner_text() == label and sent == [], "Send names its commands and has sent none"
        send.click()
        box.wait_for(state="visible")
        assert has_focus(page, plan + YES, 5), "the focus on Yes"
        assert box.locator(".confirm-yes").inner_text() == label, "Yes is named as Send is"
        assert box.evaluate("(b) => b.classList.contains('confirm-warning')"), "a warning"
        want = page.evaluate("(n) => tn('restore.askStored', n) + ' ' + t('restore.askKept')", 1)
        assert box.locator(".confirm-text").inner_text() == want, "it says what the commands change and that the Cube's backup is kept first"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert has_focus(page, plan + SEND, 5), "Escape gives Send the focus"
        send.click()
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, plan + SEND, 5), "Cancel gives Send the focus"
        send.click()
        box.wait_for(state="visible")
        click_aside(page)
        box.wait_for(state="detached")
        frames(page)
        assert sent == [] and page.locator(plan).count() == 1, f"a click outside sends nothing, the plan stays: {sent}"
        send.focus()
        page.keyboard.down("Enter")
        box.wait_for(state="visible")
        assert has_focus(page, plan + YES, 5), "the focus on Yes again"
        for _ in range(3):
            page.keyboard.down("Enter")  # held: the key repeats
        page.keyboard.up("Enter")
        frames(page)
        assert sent == [] and box.is_visible(), f"the held Enter presses nothing: {sent}"
        page.keyboard.press("Enter")
        assert wait_held(page, held), "Enter presses Yes"
        page.keyboard.press("Enter")
        frames(page)
        assert len(sent) == 1, f"once: {sent}"
        assert send.count() == 1 and send.is_disabled() and box.is_visible(), "Send stays, off, and the question with it, while it is sent"
        released(page, held[0], status=202, content_type="application/json", body='{"id":"rw-ask"}')
        box.wait_for(state="detached")
        assert send.count() == 0 and page.locator(plan + " .restore-steps li").count() == 1, "Send goes, the plan stays"
        assert has_focus(page, plan + " .restore-title", 5), "the plan's title has the focus"
        end_restore(page, plan, "rw-ask")
    finally:
        unhold(page, RESTORE, held)
        page.unroute("**/restore/plan*")
        drop_backup(bid)
    show_view(page, "tiles")


def test_a_refused_restore_leaves_its_plan(page, case, watch):
    """B14: a restore the server refuses (its plan changed): the question
    goes, the plan stays with its steps, the box says it was not sent, and
    Send is back with the focus and asks again. The plan and the restore
    are stubbed: nothing is restored."""
    bid = take_backup()
    sent = []

    def refuse(route):
        sent.append(route.request.url)
        route.fulfill(status=409, content_type="application/json", body=json.dumps({"error": "plan changed", "code": "restore_plan_changed"}))
    stub_plan(page)
    safe_route(page, RESTORE, refuse)
    watch.expected.append((f"/restore?plan=rw-plan&backup={bid}", 409))  # the refusal is the test's
    try:
        plan = open_plan(page, "cube")
        send, box = page.locator(plan + SEND), page.locator(plan + ASKED)
        send.click()
        box.locator(".confirm-yes").click()
        assert wait_held(page, sent), "the restore sent to its stub"
        box.wait_for(state="detached")
        want = page.evaluate("t('restore.refused', { error: t('err.restore_plan_changed') })")
        assert wait_until(page, f"document.querySelector('{CUBE_BOX} .backup-msg')?.textContent === {json.dumps(want)}", 5), "it says it was not sent"
        assert page.locator(plan + " .restore-steps li").count() == 1 and send.is_enabled(), "the plan stays, with Send"
        assert has_focus(page, plan + SEND, 5), "Send has the focus"
        send.click()
        box.wait_for(state="visible")
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert len(sent) == 1, f"nothing more sent: {sent}"
        page.locator(plan + " .restore-actions button").first.click()
    finally:
        page.unroute("**/restore/plan*")
        page.unroute(RESTORE)
        drop_backup(bid)
    show_view(page, "tiles")


def test_a_files_restore_asks_too(page, case):
    """B14: Restore from file…, its plan of two steps: Send asks, in the
    words of a file, and Yes sends the file's own body once. The plan and
    the restore are stubbed: nothing is restored."""
    held, sent = [], []
    stub_plan(page, {**PLAN, "steps": [{"what": "set the name", "radio": False}, {"what": "set a week programme", "radio": False}]})
    hold(page, RESTORE, "POST", held, sent)
    try:
        show_view(page, "cube")
        page.locator(CUBE_BOX + " input[type=file]").set_input_files(files=[{"name": "backup.json", "mimeType": "application/json", "buffer": b"{}"}])
        plan = CUBE_BOX + " .restore-plan"
        page.locator(plan).wait_for(timeout=scaled_ms(10))
        send, box = page.locator(plan + SEND), page.locator(plan + ASKED)
        label = page.evaluate("(n) => tn('restore.send', n)", 2)
        assert send.inner_text() == label and sent == [], "Send names its two commands and has sent none"
        send.click()
        box.wait_for(state="visible")
        want = page.evaluate("(n) => tn('restore.askFile', n) + ' ' + t('restore.askKept')", 2)
        assert box.locator(".confirm-text").inner_text() == want, "it speaks of the file, and of the Cube's backup kept first"
        box.locator(".confirm-yes").click()
        assert wait_held(page, held), "Yes sends"
        assert sent == [{}], f"the file's body, once: {sent}"
        released(page, held[0], status=202, content_type="application/json", body='{"id":"rw-file"}')
        box.wait_for(state="detached")
        end_restore(page, plan, "rw-file")
    finally:
        unhold(page, RESTORE, held)
        page.unroute("**/restore/plan*")
    show_view(page, "tiles")


def test_no_backup_is_promised_where_the_server_keeps_none(page, case, watch):
    """B14: a Cube the server keeps no backups of (its list answers 503, as
    a Cube without a row in the store's does): Restore from file… plans and
    its Send asks, but the question says nothing of the Cube's settings
    kept first as a backup, as none is. The list and the plan are stubbed:
    nothing is restored."""
    pattern = f"**/cubes/{SERIAL}/backups"

    def no_list(route):
        if route.request.method == "GET":
            route.fulfill(status=503, content_type="application/json", body=json.dumps({"error": "no row in the store"}))
        else:
            route.continue_()
    watch.expected.append((f"/cubes/{SERIAL}/backups", 503))  # the refusal is the test's
    safe_route(page, pattern, no_list)
    stub_plan(page)
    try:
        show_view(page, "cube")
        page.evaluate("MassimoParts.backups.cubeChanged()")  # the list read again, whatever the page read before
        assert wait_until(page, f"document.querySelector('{CUBE_BOX} .backups-list')?.textContent.includes(t('backup.noHistory'))", 10), "the Cube has no history"
        page.locator(CUBE_BOX + " input[type=file]").set_input_files(files=[{"name": "backup.json", "mimeType": "application/json", "buffer": b"{}"}])
        plan = CUBE_BOX + " .restore-plan"
        page.locator(plan).wait_for(timeout=scaled_ms(10))
        box = page.locator(plan + ASKED)
        page.locator(plan + SEND).click()
        box.wait_for(state="visible")
        want = page.evaluate("(n) => tn('restore.askFile', n)", 1)
        assert box.locator(".confirm-text").inner_text() == want, "the question says what the commands change and no backup kept first"
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        page.locator(plan + " .restore-actions button").first.click()
    finally:
        page.unroute(pattern)
        page.unroute("**/restore/plan*")
    show_view(page, "tiles")


def test_a_plan_that_goes_takes_its_question(page, case):
    """B14: a plan asking whose backup is deleted elsewhere: the list read
    again closes the plan and its question with it, and the next plan
    comes up without one. The plan is stubbed: nothing is restored."""
    first, newest = take_backup(), take_backup()
    stub_plan(page)
    try:
        plan = open_plan(page, "cube")
        page.locator(plan + SEND).click()
        page.locator(plan + ASKED).wait_for(state="visible")
        api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{newest}")
        page.evaluate("MassimoParts.backups.cubeChanged()")
        assert wait_until(page, "!document.querySelector('.restore-plan')", 10), "the plan closed"
        assert page.locator(".float.confirm-box").count() == 0, "and its question"
        answered(page)
        plan = open_plan(page, "cube")
        frames(page)
        assert page.locator(plan + ASKED).count() == 0 and page.locator(plan + SEND).is_enabled(), "the next plan has Send and no question"
        page.locator(plan + " .restore-actions button").first.click()
    finally:
        page.unroute("**/restore/plan*")
        drop_backup(newest)
        drop_backup(first)
    show_view(page, "tiles")


def test_a_plan_goes_with_its_backup(page, case):
    """B6: a stored backup's plan shown, the backup deleted elsewhere: the
    next load of the list closes the plan."""
    bid = take_backup()
    try:
        show_view(page, "cube")
        choose_dots(first_row(page, CUBE_BOX), ".backup-row-restore")
        page.locator(CUBE_BOX + " .restore-plan").wait_for(timeout=scaled_ms(10))
        api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{bid}")
        show_view(page, "tiles")
        show_view(page, "cube")
        assert wait_until(page, "!document.querySelector('.restore-plan')", 10), "the plan closed"
    finally:
        drop_backup(bid)
    show_view(page, "tiles")


@pytest.mark.parametrize("how", ["session", "key"])
def test_own_panel_says_this_device_and_revoke_signs_out(new_context, case, watch, guard, how, after_pages):
    """Main's "this device" (AP MobileApp, Block 13) in the part: one's own
    panel in System settings → Users marks the token the page is signed
    in with "this device", and, for a session made from a key, that key
    "its key"; Revoke on this device signs out: a session as Sign out
    ends it, a key revoked first (DELETE), then forgotten."""
    name = "selfkeys"
    undo(f"the user {name}", lambda: api_call("DELETE", "api/v1/users/" + name))
    api_call("POST", "api/v1/users", {"name": name, "role": "owner", "password": "admin-pass-1"})
    try:
        made = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "phone"})
        key = made["token"]
        token = key if how == "key" else api_call("POST", "api/v1/login/key", {"label": "ui-test"}, token=key)["token"]
        page = own_page(new_context, guard, watch, token=token, ready="started")
        mine = page.evaluate("state.me.token")
        panel = open_system_panel(page, f".user-panel[data-name='{name}']")
        row = panel.locator(".user-tokens li.token-current")
        row.wait_for()
        assert row.get_attribute("data-id") == str(mine["id"]), "this device is the token in use"
        assert page.evaluate("t('users.thisDevice')") in row.inner_text(), "named so"
        assert panel.locator(".user-tokens li.token-current").count() == 1, "once"
        its = panel.locator(".user-tokens li.token-its-key")
        if how == "session":
            assert its.count() == 1 and its.get_attribute("data-id") == str(mine["key_id"]), "the key it was made from"
            assert page.evaluate("t('users.itsKey')") in its.inner_text(), "named so"
        else:
            assert its.count() == 0, "a key is no key's"
        deletes, logouts = [], []
        page.on("request", lambda r: deletes.append(r.url) if r.method == "DELETE" and "/tokens/" in r.url else None)
        page.on("request", lambda r: logouts.append(r.url) if r.method == "POST" and r.url.endswith("/api/v1/logout") else None)
        choose_dots(row, ".revoke-token")
        asked = page.evaluate("(l) => t('users.revokeAskOwn', { label: l })", "phone" if how == "key" else "ui-test")
        assert row.locator(".confirm-box .confirm-text").inner_text() == asked, "Revoke asks, saying that it signs out here"
        row.locator(".confirm-box .confirm-yes").click()
        assert wait_until(page, "document.getElementById('login-dialog').open", 10), "signed out"
        assert page.evaluate("state.token") is None, "the token forgotten"
        left = [tk["id"] for tk in api_call("GET", f"api/v1/users/{name}/tokens") or []]
        assert mine["id"] not in left, "the token in use is gone"
        if how == "session":
            assert (len(deletes), len(logouts)) == (0, 1), f"Sign out's request alone: {deletes}, {logouts}"
            assert mine["key_id"] in left, "its key stays"
        else:
            assert (len(deletes), len(logouts)) == (1, 0), f"the key revoked, no session to end: {deletes}, {logouts}"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_new_users_role_follows_who_is_in(page, case):
    """New user's form open, who is in read again as a role that may add
    guests alone: the role offered is the guest's, and the choice shows it
    (Create sends it). Fails on the page before, where the role was read
    once as the form opened: the choice showed nothing and Create sent the
    viewer's."""
    show_view(page, "system")
    open_add_user(page)
    role = page.locator("#user-new select[name=role]")
    role.wait_for()
    assert role.input_value() == "viewer", "the viewer at first"
    try:
        page.evaluate("() => { state.me = { ...state.me, mode: 'users', capabilities: CAPABILITIES.filter((c) => c !== 'users').concat(['guests']) }; }")
        assert wait_until(page, "[...document.querySelectorAll('#user-new select[name=role] option')].map((o) => o.value).join() === 'guest'", 5), \
            "the guest's role alone offered"
        assert role.input_value() == "guest", "and chosen"
        # no guest role to give: said, with no Create
        me = dict(VIEWER, capabilities=["read", "guests"], guest_roles=[])
        safe_route(page, "**/api/v1/me", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(me)))
        page.evaluate("loadMe()")
        none = page.locator("#user-new .user-new-none")
        none.wait_for()
        assert none.inner_text() == page.evaluate("() => t('users.noGuestRole')"), "said"
        assert page.locator("#user-new button[type=submit]").count() == 0, "no Create"
    finally:
        page.locator("#user-new .form-cancel").click()
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")
