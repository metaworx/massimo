# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A request that meets an expired session (AP SignInResend): a write is
never sent again after the sign-in, whoever signs in; it fails at once,
the sign-in opens, and the page says so where the action's result shows,
also once it is back. A read is sent again, and the event stream's
ticket waits for the sign-in rather than retrying.

The 401 is answered by a route, once per request armed, so that the
session itself stays valid and no failed token check is counted against
the address; the requests of the route's method and path are counted.
No write reaches the server: each is refused, or answered by the route.

How a test knows that nothing more is coming: the page sends what
waited for a sign-in at the moment the sign-in is in, its card closed
once who is in was read, before its own restart (afterLogin) reads the
rooms and then asks for the stream's ticket. So once the ticket asked for after the sign-in is seen
and the stream is open, a write sent again would have been seen; where
a read waited too, its second request is the moment the write would
have gone with it. The settings are the exception: the page pushes them
a second after the sign-in (schedulePreferences), after the stream is
open, where the server held none of the user's or a push waited for the
sign-in, so a test of a settings change waits for that push itself
(sent_requests, wait_held of helpers.py) before it counts, and sets
which the server holds (server_holds_settings of conftest.py): a
settings change refused goes back to the value that held, and a colour
scheme refused to the schemes that held, and the page sends it in
neither case (AP SteadyTests v1.1, D14-A, and v1.2, Block 19)."""
import json
from datetime import datetime, timezone

import pytest

from conftest import (URL, api_call, clear_preferences, server_holds_settings, token_user, clear_user, forget_rules, operator_key, server_ui,
                      wait_server)
from helpers import (own_id, remove_user, AUTO_TILE, HIDE_PAGE, answered, Refusal, choose_dots, hold, message_line, released, safe_route, OPERATOR_PASSWORD, commit_field, frames, held_timers, open_cube_panel, open_personal_page, pause_clock,
                     sent_requests, settled, show_view, sign_out, start_pushed, started_again, stream_tickets, wait_held, wait_rooms, wait_until,
                     held_proof_window, me_route,
                     sign_in, expire, sessions_of, own_page, STALE_ROW, flip_stale, notify_puts, notify_shown, save_state, wait_save, DIALOG_OPEN)

NOT_SENT = {"en": "not sent, since you were signed out: do it again once signed in",
            "de": "nicht gesendet, da Sie abgemeldet waren: tun Sie es angemeldet noch einmal"}
SERIAL = "KEQ0000100"
CUBE_PATH = "**/api/v1/cubes/" + SERIAL


def ok(route):
    """The route's answer of a write taken, so that nothing reaches the server."""
    route.fulfill(status=200, content_type="application/json", body="{}")


def settings_pushes(page):
    """The page's pushes of its settings, a list that grows (sent_requests)."""
    return sent_requests(page, "PATCH", "**/api/v1/me/preferences/ui")


def shows_not_sent(page, case):
    """Whether the page shows a not-sent text anywhere, as the user sees it."""
    return page.evaluate("(text) => document.body.innerText.includes(text)", NOT_SENT[case.lang])


def nothing_waits(page):
    """Whether no tile holds a stepped setpoint waiting for its time."""
    return page.evaluate("Object.values(state.ui).every((u) => !u.timer && u.pending === null)")


def another_user(after_pages):
    """An operator of the test's own with the password "visit-pass", the other user that signs in where the seeded guest, scoped with
    no stay since Apartments v1.5 Block 10 part 10a, has no room tile to step; removed once the test's pages are closed; its name."""
    name = "resend-" + own_id()[:16]
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": "visit-pass"})
    after_pages(lambda: remove_user(name))
    return name


def test_write_not_sent_again(new_context, case, watch, guard, after_pages):
    """A setpoint that meets a 401 fails at once on its tile, the sign-in
    opens, and a read that met it too waits: signed in again as the same
    user, the read is sent again and the setpoint is not, and the tile
    still says why; once more, signed in as another user, the setpoint is
    not sent either."""
    other = another_user(after_pages)
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    writes = Refusal(page, "**/api/v1/cubes/*/rooms/*/setpoint", "PUT")
    reads = Refusal(page, "**/api/v1/me?again=1", "GET")
    tile = page.locator(".room").first
    tile.locator(".mode-auto").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    assert wait_until(page, "document.querySelector('.room .tile-result')?.textContent.includes(%s)" % json.dumps(NOT_SENT[case.lang]), 5), \
        "the tile says the setpoint was not sent, at once"
    assert not page.evaluate("!!document.querySelector('.room .mode-auto.busy')"), "its button no longer turns"
    page.evaluate("() => { window.readAgain = null; api('GET', 'api/v1/me?again=1').then((m) => { window.readAgain = m.user.name; }); }")
    assert wait_held(page, reads.sent), "the read meets the 401"
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert wait_until(page, "window.readAgain === 'operator'", 5), "the read is sent again and answered"
    assert len(reads.sent) == 2, f"the read is sent once more: {len(reads.sent)}"
    assert len(writes.sent) == 1, f"the setpoint is not sent again by the same user: {len(writes.sent)}"
    assert NOT_SENT[case.lang] in tile.locator(".tile-result").inner_text(), "the tile still says it after the sign-in"

    writes.armed = 1
    tile.locator(".mode-auto").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens again"
    sign_in(page, other, "visit-pass")
    assert page.evaluate("state.me.user.name") == other, "another user"
    assert len(writes.sent) == 2, f"the setpoint is not sent again by another user: {len(writes.sent)}"
    assert not shows_not_sent(page, case), "nothing tells the other user of the first one's setpoint"


def test_stream_ticket_waits_for_the_sign_in(page, case, watch):
    """A ticket that meets a 401 opens the sign-in and waits for it, as a
    read: while it is open no retry of the stream is planned, and the
    stream opens again once the key is in."""
    watch.expected.append(("/events/ticket", 401))
    seen = stream_tickets(page)
    refusal = Refusal(page, "**/events/ticket", "POST")
    page.evaluate("() => { connectEvents(); }")  # not awaited: it waits for the sign-in
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    assert wait_held(page, refusal.sent), "the ticket meets the 401"
    # a ticket that failed at once would have planned the stream's retry (retryEvents)
    assert page.evaluate("eventsTimer === null"), "no retry of the stream planned while the sign-in is open"
    assert len(refusal.sent) == 1, f"no ticket asked for again while the sign-in is open: {len(refusal.sent)}"
    before = len(seen)
    sign_in(page, key=True, wait=None)  # the wait is the test's own: one ticket more than the sign-in's
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the sign-in closed"
    # two tickets: the one that waited, sent again at once, whose stream the page's restart (afterLogin) then
    # closes, and the restart's own (connectEvents), whose stream stays
    started_again(page, seen, before + 1)
    assert page.evaluate("!!state.events && state.events.readyState === EventSource.OPEN"), "the stream is open"


def test_upload_not_sent_again(page, case, watch):
    """A backup's file (apiRaw) that meets a 401 is not sent again after
    the sign-in, and the box says why, also once the page is back."""
    watch.expected.append(("/restore/plan", 401))
    refusal = Refusal(page, "**/restore/plan*", "POST")
    show_view(page, "cube")
    box = page.locator("#cube-backup .backup-box")
    box.scroll_into_view_if_needed()
    box.locator("input[type=file]").set_input_files(files=[{"name": "backup.json", "mimeType": "application/json", "buffer": b"{}"}])
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    msg = "document.querySelector('#cube-backup .backup-msg')"
    said = f"!{msg}.classList.contains('hidden') && {msg}.textContent.includes({json.dumps(NOT_SENT[case.lang])})"
    assert wait_until(page, said, 5), "the box says the file was not sent"
    sign_in(page, key=True, wait="started")
    assert len(refusal.sent) == 1, f"the file is not sent again: {len(refusal.sent)}"
    assert page.evaluate(said), "the box still says it after the sign-in"


def test_cube_save_after_the_sign_in(page, case, watch):
    """Cube settings' Save that meets a 401 is a failed save: the cross
    on Save, the draft kept, the region's line saying why, also after the
    sign-in, and nothing sent again; the next Save sends it once."""
    watch.expected.append(("/cubes/" + SERIAL, 401))
    refusal = Refusal(page, CUBE_PATH, "PUT", answer=ok)
    _, form = open_cube_panel(page)
    field = form.locator("input[name=name]")
    field.fill("Typed before the sign-in")
    form.locator("button[type=submit]").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    wait_save(page, form, [False, True, False, "bad"], "the save that met the 401")
    said = "!document.getElementById('cubes-msg').classList.contains('hidden') && " \
           f"document.getElementById('cubes-msg').textContent.includes({json.dumps(NOT_SENT[case.lang])})"
    assert page.evaluate(said), "the region's line says it was not sent"
    sign_in(page, key=True, wait="started")
    assert len(refusal.sent) == 1, f"the save is not sent again: {len(refusal.sent)}"
    assert field.input_value() == "Typed before the sign-in", "the draft is kept"
    assert save_state(form) == [False, True, False, "bad"], f"still a failed save: {save_state(form)}"
    assert page.evaluate(said), "the region's line still says it after the sign-in"
    with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith("/cubes/" + SERIAL)):
        form.locator("button[type=submit]").click()
    wait_save(page, form, [True, False, False, "ok"], "the save after the sign-in")
    assert len(refusal.sent) == 2, f"the next Save sends it once: {len(refusal.sent)}"


def test_role_save_says_not_sent(page, case, watch):
    """A plain form: a role's Save that meets a 401 says so in the roles'
    line, also once the page is back, and is not sent again."""
    watch.expected.append(("/roles/operator", 401))
    refusal = Refusal(page, "**/api/v1/roles/operator", "PUT", answer=ok)
    show_view(page, "system")
    assert wait_until(page, "document.querySelectorAll('.role-panel').length >= 6", 5), "the roles are listed"
    panel = page.locator(".role-panel[data-key='operator']")
    panel.locator("> summary").click()
    panel.locator("input[name=name]").fill("Operator resend")
    panel.locator("form button[type=submit]").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    said = "!document.getElementById('roles-msg').classList.contains('hidden') && " \
           f"document.getElementById('roles-msg').textContent.includes({json.dumps(NOT_SENT[case.lang])})"
    assert wait_until(page, said, 5), "the roles' line says it was not sent"
    sign_in(page, key=True, wait="started")
    assert len(refusal.sent) == 1, f"the role is not sent again: {len(refusal.sent)}"
    assert page.evaluate(said), "the roles' line still says it after the sign-in"


@pytest.mark.parametrize("holds", [True, False], ids=["server-holds", "server-holds-none"])
def test_message_line_after_the_sign_in(page, case, watch, holds):
    """The page's message line, which the reload after the sign-in clears:
    a settings change whose save meets a 401 says so there, and says it
    again once the page is back. The change goes back as it is refused,
    its field showing the value that holds, and is not sent again (AP
    SteadyTests v1.1, D14-A), whether the server holds the user's
    settings at the sign-in, which the sign-in takes, or holds none, which
    the sign-in hands the browser's (loadPreferences): the test sets which
    (server_holds_settings). Fails on the page before where the server
    holds none: the browser still kept the change, and the sign-in handed
    it over. Only the change's own PUTs are counted: the page's start
    sends the browser's settings to a server without them by itself. The
    field's change is one (commit_field), so the pushes after the refusal
    are the sign-in's alone: one, the browser's, to a server that held
    none, and none to a server that held them, where a change the test
    dispatched once had the field's blur, as the card took the focus, push
    the settings again (AP SteadyTests v1.4, Block 23)."""
    watch.expected.append(("/me/preferences/ui", 401))
    pushes = settings_pushes(page)
    refusal = Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", match=lambda r: (r.post_data_json or {}).get("poll") == 37)
    # the page's start pushes the browser's settings to a server without them a second after it read them: gone before
    # the change, so that the change is a push of its own
    assert start_pushed(page), "the page's start has pushed its settings"
    was = page.evaluate("state.settings.poll")
    shown = f"state.settings.poll === {was} && document.getElementById('poll-input').value === '{was}'"
    show_view(page, "prefs")
    commit_field(page.locator("#poll-input"), "37")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens, a second after the change"
    said = "!document.getElementById('message').classList.contains('hidden') && " \
           f"document.getElementById('message').textContent.includes({json.dumps(NOT_SENT[case.lang])})"
    assert wait_until(page, said, 5), "the message line says it was not sent"
    assert wait_until(page, shown, 5), f"the change goes back as it is refused, its field showing {was}"
    refused = len(pushes)
    server_holds_settings(holds, poll=was)  # the page is signed out: no push of its own reaches the server before the sign-in
    sign_in(page, key=True, wait="started")
    assert page.evaluate(said), "the message line says it again after the sign-in"
    # the sign-in read the settings before the stream opened (afterLogin): what waits to be sent goes, and a server that
    # held none is handed the browser's, a second later, the push the change could go with
    assert wait_until(page, "!prefsSync.timer", 5), "no push of the settings waits"
    ok, ui = settled(page, lambda: (api_call("GET", "api/v1/me/preferences") or {}).get("ui"), lambda ui: ui is not None)
    assert ok, "the server holds the user's settings: kept, or handed over at the sign-in"
    frames(page)
    bodies = [p.post_data_json or {} for p in pushes[refused:]]
    assert ui["poll"] == was, f"the server holds the value that held, not the change: {ui['poll']}, the pushes {bodies}"
    assert page.evaluate(shown), f"the field shows {was} after the sign-in"
    assert all(b.get("poll") != 37 for b in bodies), f"no push after the refusal carries the change: {bodies}"
    assert len(refusal.sent) == 1, f"the change is not sent again: {len(refusal.sent)}, with {bodies}"
    assert len(bodies) == (0 if holds else 1), f"after the refusal only a server that held none is pushed the settings, once: {bodies}"


# A scheme on the page: kept in the browser, chosen, offered by My settings' choice.
SCHEME_ON_PAGE = """(n) => [themeState.custom.some((c) => c.name === n), state.settings.scheme === 'custom:' + n,
  [...document.querySelectorAll('#scheme-select option')].some((o) => o.value === 'custom:' + n)]"""


@pytest.mark.parametrize("holds", [True, False], ids=["server-holds", "server-holds-none"])
def test_a_refused_scheme_goes_back(page, case, watch, tmp_path, holds):
    """A colour scheme imported, kept and chosen, whose push meets a 401,
    goes back as it is refused, as a setting does (AP SteadyTests v1.2,
    Block 19, D19-B): it is no longer kept, chosen or offered, and the page
    is in the colours that held; the page sends it neither with a later
    push nor with the schemes a sign-in hands a server that holds none of
    the user's. The test sets whether the server holds the user's settings
    and schemes at the sign-in (server_holds_settings). Fails on the page
    before: the browser kept the scheme, and where the server held none,
    the sign-in handed it over."""
    name = f"Refused {case.width}-{case.lang}"
    watch.expected.extend([("/me/preferences/schemes", 401), ("/me/preferences/ui", 401)])
    pushes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")

    def carries(r):
        return name in ((r.post_data_json or {}).get("schemes") or {})  # what changed, by name

    refusal = Refusal(page, "**/api/v1/me/preferences/schemes", "PATCH", match=carries)
    # the page's start pushes the browser's settings to a server without them a second after it read them: gone before
    # the change, so that the change is a push of its own
    assert start_pushed(page), "the page's start has pushed its settings"
    bg = "getComputedStyle(document.documentElement).getPropertyValue('--bg').trim()"
    was = page.evaluate(bg)
    doc = page.evaluate("(n) => Object.assign(schemeDoc(schemeById('massimo')), { name: n })", name)
    doc["light"]["bg"] = doc["dark"]["bg"] = "#112233"
    f = tmp_path / "scheme.json"
    f.write_text(json.dumps(doc))
    show_view(page, "prefs")
    page.locator("#scheme-file").set_input_files(str(f))
    assert wait_held(page, refusal.sent), "the scheme's push meets the 401"
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    gone = f"({SCHEME_ON_PAGE})({json.dumps(name)}).every((x) => !x)"
    assert wait_until(page, gone, 5), f"the scheme goes back as it is refused, not kept, chosen or offered: {page.evaluate(SCHEME_ON_PAGE, name)}"
    assert page.evaluate(bg) == was, f"the page in the colours that held: {page.evaluate(bg)}"
    refused = len(pushes)
    server_holds_settings(holds)  # the page is signed out: no push of its own reaches the server before the sign-in
    sign_in(page, key=True, wait="started")
    # the sign-in read the settings and schemes before the stream opened (afterLogin): a server that held none is handed
    # the browser's, a second later, the settings and then the schemes, the push the scheme could go with; no push
    # waits once the last of them is taken (AP PageLeftovers, Block 9)
    assert wait_until(page, "!prefsSync.timer", 5), "no push of the settings waits"
    ok, prefs = settled(page, lambda: api_call("GET", "api/v1/me/preferences") or {}, lambda p: p.get("ui") is not None)
    assert ok, "the server holds the user's settings: kept, or handed over at the sign-in"
    frames(page)
    bodies = [p.post_data_json or {} for p in pushes[refused:]]
    held = [s.get("name") for s in (prefs.get("schemes") or {}).get("schemes") or []]
    assert name not in held, f"the server does not hold the scheme: {held}, the pushes {bodies}"
    on_page = page.evaluate(SCHEME_ON_PAGE, name)
    assert not any(on_page), f"nor does the page keep, choose or offer it: {on_page}"
    assert not any(carries(p) for p in pushes[refused:]), f"no push after the refusal carries the scheme: {bodies}"
    assert len(refusal.sent) == 1, f"the scheme is not sent again: {len(refusal.sent)}, with {bodies}"


def test_stepped_setpoint_dropped_at_the_sign_in(new_context, case, watch, guard, after_pages):
    """A setpoint stepped, which waits two seconds to be sent, when another
    request's 401 opens the sign-in: dropped at once, its tile saying it
    was not sent, and no PUT after a quick sign-in of the same user; the
    same with another user, whose page shows nothing of it. No timer is
    left that could send it: what the tiles hold is read."""
    other = another_user(after_pages)
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    writes = Refusal(page, "**/api/v1/cubes/*/rooms/*/setpoint", "PUT", armed=0, answer=ok)
    reads = Refusal(page, "**/api/v1/me?again=1", "GET", armed=0)
    tile = page.locator(AUTO_TILE).first
    for user, password in (("operator", OPERATOR_PASSWORD), (other, "visit-pass")):
        reads.armed = 1  # the read sent again after the sign-in is answered
        tile.locator(".step-plus").click()
        assert not nothing_waits(page), "the stepped value waits for its time"
        page.evaluate("() => { api('GET', 'api/v1/me?again=1').catch(() => {}); }")
        assert wait_until(page, DIALOG_OPEN, 5), "the read's 401 opens the sign-in"
        assert nothing_waits(page), "the stepped value is dropped as the sign-in opens"
        assert NOT_SENT[case.lang] in tile.locator(".tile-result").inner_text(), "its tile says it was not sent"
        sign_in(page, user, password)
        assert writes.sent == [], f"no setpoint sent after the sign-in of {user}: {writes.sent}"
        tile = page.locator(AUTO_TILE).first
    assert not shows_not_sent(page, case), "the other user sees nothing of it"


def test_another_user_gets_nothing_of_the_first(new_context, case, watch, guard):
    """The operator's setpoint, settings change and own password meet a
    401, each saying it was not sent, on a tile, on the page's message line
    and in a form. The owner signs in with the key, with no settings on
    the server: the page shows none of the three texts, and the owner's
    first settings push carries the defaults, not the operator's poll."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the operator's settings follow it"
    Refusal(page, "**/api/v1/cubes/*/rooms/*/setpoint", "PUT", answer=ok)
    register = Refusal(page, "**/api/v1/me/profile/register", "POST")
    record = Refusal(page, "**/api/v1/me/profile", "PUT", armed=0, answer=ok)
    pushes = settings_pushes(page)
    prefs = Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", match=lambda r: (r.post_data_json or {}).get("poll") == 37)
    page.locator(AUTO_TILE).first.locator(".mode-auto").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the setpoint's 401 opens the sign-in"
    page.evaluate("setSetting('poll', 37)")
    assert wait_held(page, prefs.sent), "the settings push meets the 401"
    page.evaluate("""(current) => {
      for (const [id, v] of [["me-current", current], ["me-new", "not-set-1"], ["me-again", "not-set-1"]]) {
        const el = document.getElementById(id);
        el.value = v;
        el.dispatchEvent(new Event("input", { bubbles: true })); // typed, as a key does: the form's part takes it
      }
    }""", OPERATOR_PASSWORD)
    frames(page)  # the form drawn with what is typed, as before a click
    page.evaluate("() => { document.getElementById('me-password-form').requestSubmit(); }")
    said = "(id) => document.getElementById(id).textContent.includes(%s)" % json.dumps(NOT_SENT[case.lang])
    for where in ("message", "me-password-msg"):
        came, _ = settled(page, lambda: page.evaluate(said, where), bool, 10)
        assert came, f"#{where} says it was not sent"
    assert NOT_SENT[case.lang] in page.locator(".room .tile-result").first.inner_text(), "the tile says it was not sent"
    server_holds_settings(False)  # the owner's, which an earlier test's page pushed: none, so the sign-in hands over this browser's
    pushed = len(pushes)
    sign_in(page, key=True, wait="started")
    assert page.evaluate("state.me.user.name") == "owner", "the owner"
    # the owner's server has no settings: the page sends this browser's, a second after it read them
    assert wait_held(page, pushes, n=pushed + 1), "the owner's first settings push"
    bodies = [p.post_data_json or {} for p in pushes[pushed:]]
    assert all(b.get("poll") != 37 for b in bodies), f"the operator's poll is not pushed to the owner: {bodies}"
    assert len(prefs.sent) == 1, f"the operator's poll is not sent again: {len(prefs.sent)}"
    assert page.evaluate("state.settings.poll") != 37, "the owner does not get the operator's poll"
    assert not shows_not_sent(page, case), "the page tells the owner nothing of the operator's writes"
    assert len(register.sent) == 1 and len(record.sent) == 0, f"the password change is not sent again: {register.sent}, {record.sent}"
    open_personal_page(page)
    assert not page.evaluate(said, "me-password-msg"), "nor the password form"
    clear_preferences()


def test_delete_not_sent_again(page, case, watch):
    """A deletion that meets a 401, a backup's, is not sent again after
    the sign-in, and the backup stays."""
    show_view(page, "cube")
    box = page.locator("#cube-backup .backup-box")
    box.scroll_into_view_if_needed()
    taken = api_call("POST", f"api/v1/cubes/{SERIAL}/backups", {})
    try:
        show_view(page, "tiles")
        show_view(page, "cube")  # the list read again
        bid = taken["id"]
        listed = (api_call("GET", f"api/v1/cubes/{SERIAL}/backups") or {}).get("backups") or []
        assert wait_until(page, f"document.querySelectorAll('#cube-backup .backups-list .backup-row').length === {len(listed)}", 10), \
            "the backup is listed"
        watch.expected.append((f"/backups/{bid}", 401))
        refusal = Refusal(page, f"**/backups/{bid}", "DELETE")
        index = next(i for i, b in enumerate(listed) if b["id"] == bid)
        row = box.locator(".backups-list .backup-row").nth(index)
        choose_dots(row, ".backup-row-delete")
        row.locator(".confirm-yes").click()
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
        msg = "document.querySelector('#cube-backup .backup-msg')"
        assert wait_until(page, f"{msg}.textContent.includes({json.dumps(NOT_SENT[case.lang])})", 5), "the box says it was not sent"
        sign_in(page, key=True, wait="started")
        assert len(refusal.sent) == 1, f"the deletion is not sent again: {len(refusal.sent)}"
        assert any(b["id"] == bid for b in (api_call("GET", f"api/v1/cubes/{SERIAL}/backups") or {}).get("backups") or []), "the backup stays"
    finally:
        api_call("DELETE", f"api/v1/cubes/{SERIAL}/backups/{taken['id']}")


def test_two_tiles_one_sign_in(page, case, watch):
    """Two setpoints on two tiles meet the 401 of one sign-in: each fails
    at once and says so on its tile, and neither is sent again. The 401
    drops the page's token (AP MobileApp, F7), so that its reads until the
    sign-in go without one and are refused too."""
    watch.expected.extend([("/setpoint", 401), ("/api/v1/cubes", 401)])
    writes = Refusal(page, "**/api/v1/cubes/*/rooms/*/setpoint", "PUT", armed=2, answer=ok)
    tiles = page.locator(AUTO_TILE)
    assert tiles.count() >= 2, "two rooms with a thermostat"
    tiles.nth(0).locator(".mode-auto").click()
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
    # the page is hidden behind the sign-in: the second tile's button clicked as the page would be
    page.evaluate("document.querySelectorAll(%s)[1].querySelector('.mode-auto').click()" % json.dumps(AUTO_TILE))
    assert wait_held(page, writes.sent, n=2), f"both setpoints meet the 401: {len(writes.sent)}"
    for i in (0, 1):
        assert wait_until(page, "document.querySelectorAll(%s)[%d].querySelector('.tile-result').textContent.includes(%s)"
                          % (json.dumps(AUTO_TILE), i, json.dumps(NOT_SENT[case.lang])), 5), f"tile {i + 1} says it was not sent"
    sign_in(page, key=True, wait="started")
    assert len(writes.sent) == 2, f"neither is sent again: {len(writes.sent)}"
    for i in (0, 1):
        assert NOT_SENT[case.lang] in tiles.nth(i).locator(".tile-result").inner_text(), f"tile {i + 1} still says it"


def test_late_refusal_of_an_earlier_sign_in(new_context, case, watch, guard):
    """F36 (AP MobileApp, D68-A): a read sent without a token while the
    card is open meets its 401 only once the sign-in has answered and the
    card has closed, as a poll whose answer a slow link held back: no
    second card opens, the read is sent again with the new session and
    answered, and that session is the only one the sign-in left at the
    server."""
    before = sessions_of("operator")
    page = own_page(new_context, guard, watch)
    held, sent = [], []

    def handle(route):
        sent.append(route.request.headers.get("authorization") or "")
        if len(sent) == 1:
            held.append(route)  # its 401 held back until the sign-in is in
        else:
            route.continue_()

    safe_route(page, "**/api/v1/me?late=1", handle)
    page.goto(URL)
    assert wait_until(page, DIALOG_OPEN, 5), "the card opens without a token"
    page.evaluate("""() => {
      window.lateRead = null;
      api('GET', 'api/v1/me?late=1').then((m) => { window.lateRead = m.user.name; }, (e) => { window.lateRead = 'failed: ' + e.message; });
    }""")
    assert wait_held(page, held), "the read is sent while the card is open"
    assert sent == [""], f"without a token: {sent}"
    sign_in(page, "operator", OPERATOR_PASSWORD)  # signed in, the card closed
    held[0].fulfill(status=401, content_type="application/json", body=json.dumps({"error": "unauthorized"}))
    wait_until(page, f"window.lateRead !== null || {DIALOG_OPEN}", 5)
    for _ in range(10):  # a second card would open at the 401
        assert not page.evaluate(DIALOG_OPEN), "no second card"
        page.wait_for_timeout(200)
    assert wait_until(page, "window.lateRead !== null", 5), "the read is answered"
    assert not page.evaluate("document.body.classList.contains('signed-out')"), "the page stays shown"
    assert page.evaluate("window.lateRead") == "operator", f"the read is answered for the new session: {page.evaluate('window.lateRead')}"
    token = page.evaluate("state.token")
    assert sent == ["", "Bearer " + token], "sent again once, with the new session"
    made = sessions_of("operator") - before
    assert made == {page.evaluate("state.me.token.id")}, f"the sign-in's session the only one it left at the server: {made}"
    sign_out(page)


def test_late_refusal_of_a_write(new_context, case, watch, guard):
    """A write sent without a token while the card is open, by api() and
    by apiRaw (a backup's file), whose 401 comes only once the sign-in has
    answered and the card has closed (AP MobileApp, D68-A): each fails as
    not sent, sent once, and no second card opens."""
    page = own_page(new_context, guard, watch)
    held, sent = [], []

    def handle(route):
        sent.append(route.request.method + " " + route.request.url.split("/api/v1/")[-1])
        held.append(route)

    safe_route(page, "**/api/v1/me/preferences/late", handle)
    safe_route(page, "**/restore/plan?late=1", handle)
    page.goto(URL)
    assert wait_until(page, DIALOG_OPEN, 5), "the card opens without a token"
    page.evaluate("""() => {
      window.late = {};
      const said = (k) => [() => { window.late[k] = 'sent'; }, (e) => { window.late[k] = e.message; }];
      api('PUT', 'api/v1/me/preferences/late', {}).then(...said('api'));
      apiRaw('POST', 'api/v1/cubes/KEQ0000100/restore/plan?late=1', '{}', 'application/json').then(...said('raw'));
    }""")
    wait_held(page, held, n=2)
    assert len(held) == 2, f"both writes are sent while the card is open: {sent}"
    sign_in(page, "operator", OPERATOR_PASSWORD)  # signed in, the card closed
    for route in held:
        route.fulfill(status=401, content_type="application/json", body=json.dumps({"error": "unauthorized"}))
    assert wait_until(page, "window.late.api !== undefined && window.late.raw !== undefined", 5), "both answered"
    for _ in range(10):
        assert not page.evaluate(DIALOG_OPEN), "no second card"
        page.wait_for_timeout(200)
    late = page.evaluate("window.late")
    assert late == {"api": NOT_SENT[case.lang], "raw": NOT_SENT[case.lang]}, f"each fails as not sent: {late}"
    assert sorted(sent) == ["POST cubes/KEQ0000100/restore/plan?late=1", "PUT me/preferences/late"], f"each sent once: {sent}"
    sign_out(page)


@pytest.mark.parametrize("holds", [True, False], ids=["server-holds", "server-holds-none"])
def test_dismissed_then_a_later_sign_in(page, case, watch, holds):
    """A settings change whose push meets a 401 says so on the page's
    message line; the sign-in dismissed, the page is back with the line.
    A later read's 401 and its sign-in show nothing of that write again,
    nor send it with the settings' push that sign-in held and sends on
    (AP SteadyTests v1.1, D14-A), whether the server holds the user's
    settings at the sign-in or holds none (server_holds_settings). That
    push is the test's own, a change of another setting after the
    dismissal, the clock's (setSetting, as its choice does): the sign-in
    sends a held push only where it carries a change (AP SteadyTests v2.5,
    Block 18), and the push carries it but not the refused poll. The
    field's change is one (commit_field), its
    push the one the 401 met, and none waits after it, where a change the
    test dispatched once had the field's blur, as the card took the focus,
    push the settings again (AP SteadyTests v1.4, Block 23). Fails on the
    page before where the server holds none."""
    watch.expected.extend([("/me/preferences/ui", 401), ("/me?again=1", 401)])
    pushes = settings_pushes(page)
    Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", match=lambda r: (r.post_data_json or {}).get("poll") == 37)
    reads = Refusal(page, "**/api/v1/me?again=1", "GET")
    show_view(page, "prefs")
    commit_field(page.locator("#poll-input"), "37")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens, a second after the change"
    said = "!document.getElementById('message').classList.contains('hidden') && " \
           f"document.getElementById('message').textContent.includes({json.dumps(NOT_SENT[case.lang])})"
    assert wait_until(page, said, 5), "the message line says it was not sent"
    assert page.evaluate("!prefsSync.timer && loginPromise.ask.held.prefs.length === 0"), \
        "no push of the settings waits, nor does the sign-in hold one: the change was pushed once"
    # the push the later sign-in holds and sends on, the test's own: a change of the clock after the dismissal, which
    # schedules the settings (setSetting of app.js, schedulePreferences of login.js); held until the later read's 401 has
    # opened the sign-in, which takes it, since without a session it would be refused and said not sent anew,
    # opening a sign-in of its own
    with held_timers(page, "push"):
        page.evaluate("document.getElementById('login-dialog').close()")
        assert wait_until(page, "!document.body.classList.contains('signed-out')", 5), "dismissed: the page is back"
        assert page.evaluate(said), "with the line"
        page.evaluate("setSetting('clock', 'cube')")
        page.evaluate("() => { api('GET', 'api/v1/me?again=1').catch(() => {}); }")
        assert wait_until(page, DIALOG_OPEN, 5), "a read's 401 opens the sign-in again"
        assert wait_held(page, reads.sent), "the read meets the 401"
        assert page.evaluate("loginPromise.ask.held.prefs.includes('ui')"), "the read's sign-in holds the settings' push"
    server_holds_settings(holds)  # the page is signed out: no push of its own reaches the server before the sign-in
    pushed = len(pushes)
    sign_in(page, key=True, wait="started")
    assert wait_held(page, pushes, n=pushed + 1), "the settings pushed a second after the sign-in, which could say it again"
    bodies = [p.post_data_json or {} for p in pushes[pushed:]]
    assert all(b.get("poll") != 37 for b in bodies), f"the push after the sign-in does not carry the change: {bodies}"
    assert bodies[-1].get("clock") == "cube", f"it carries the held change of the clock: {bodies}"
    assert len(reads.sent) == 2, f"the read is sent again: {len(reads.sent)}"
    assert not page.evaluate(said), "the message line shows nothing of the write before"


# --- a change the sign-in card holds, and the page left (AP SteadyTests v2.3, Block 11)

HELD_KEY = "massimo.held"


# own_page's options for a page of its own, the owner's key its token at its
# first load alone, under Playwright's clock: a reload after the session ended
# starts with the token the page kept, as a browser's does, where the page
# fixture's token comes back at every load.
LEAVING = {"token": "first", "clock": True, "ready": "started"}


def hold_changes(page):
    """The poll set to 41 and the device_stale rule flipped, the clock
    paused so that neither push's second passes, then the session ended:
    the sign-in card opens and holds both pushes (holdPushes of login.js).
    It answers the rule's state as flipped."""
    notify_shown(page)
    flipped = not page.locator(STALE_ROW).is_checked()
    pause_clock(page)
    try:
        flip_stale(page)
        page.evaluate("setSetting('poll', 41)")  # what My settings' field does
        expire(page)
        assert page.evaluate("loginPromise.ask.held.prefs.includes('ui') && loginPromise.ask.held.notify"), "the card holds both pushes"
    finally:
        page.clock.resume()
    return flipped


def kept(page):
    """What the page keeps of a change held as it was left, None for nothing."""
    return json.loads(page.evaluate(f"localStorage.getItem({HELD_KEY!r})") or "null")


@pytest.mark.parametrize("how", ["reload", "same-page"])
def test_a_change_the_sign_in_holds_is_sent_after_it(new_context, case, watch, guard, how):
    """A settings change and a notification rule's, held by the sign-in
    card as the session ended within their second, are sent by the same
    user's sign-in: after a reload with the card open, from what the page
    kept as it was left (massimo.held: whose they are and the held changes
    alone, each with the value it replaced and its time, no token), and
    on the same page alike; the server holds the
    user's settings meanwhile, one of them changed on another device,
    which stays. Once taken, nothing is kept (AP SteadyTests v2.3,
    Block 11). Fails on the page before: the server's poll won, and a
    reload kept nothing."""
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        puts = notify_puts(page)
        flipped = hold_changes(page)
        server_holds_settings(True, clock="cube")  # changed on another device while the card is open
        if how == "reload":
            page.reload()
            assert wait_until(page, DIALOG_OPEN, 10), "the reloaded page asks for the sign-in"
            mark = kept(page)
            assert mark and mark.get("who") == "user:" + token_user() and set(mark.get("ui") or {}) == {"poll"}, f"what the page kept: {mark}"
            poll = mark["ui"]["poll"]
            assert (poll["from"], poll["to"]) == (10, 41) and isinstance(poll["at"], (int, float)), f"the poll, the value it replaced and its time: {poll}"
            assert set(mark["notify"]) == {"device_stale"} and mark["notify"]["device_stale"]["to"]["on"] is flipped, f"the rule changed alone: {mark}"
            assert set(mark) == {"who", "ui", "notify"}, f"nothing else: {mark}"
        sign_in(page, key=True, wait="started")
        ui = wait_server(page, lambda ui: ui.get("poll") == 41)
        assert ui and ui.get("poll") == 41, f"the held poll sent: {ui}"
        assert ui.get("clock") == "cube", f"the setting changed on another device stays: {ui}"
        assert page.evaluate("state.settings.poll") == 41, "the page shows the held poll"
        assert wait_held(page, puts), "the held rule sent"
        assert puts[-1][1]["device_stale"]["on"] is flipped, f"the rule as flipped: {puts[-1][1]}"
        assert kept(page) is None, "nothing kept once taken"
    finally:
        page.context.close()
        forget_rules()
        clear_preferences()


def test_another_users_sign_in_drops_what_was_held(new_context, case, watch, guard):
    """The page reloaded with the card holding the owner's changes, the
    operator signs in: none of them reaches the operator's account, nor
    shows, the owner's server settings stay as they were, and nothing is
    kept (AP SteadyTests v2.3, Block 11). The operator's server holds no
    settings, so the page hands the operator the browser's, a second after
    the sign-in (loadPreferences). Fails on the page before: the owner's
    poll, which the browser kept, went to the operator."""
    op, op_id = operator_key()
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        clear_user(op)
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        hold_changes(page)
        page.reload()
        assert wait_until(page, DIALOG_OPEN, 10), "the reloaded page asks for the sign-in"
        sign_in(page, "operator", OPERATOR_PASSWORD, wait="started")
        ok, mine = settled(page, lambda: api_call("GET", "api/v1/me/preferences", token=op) or {}, lambda p: "ui" in p, 5)
        assert ok, f"the page hands the operator the browser's settings: {mine}"
        assert mine["ui"].get("poll") != 41, f"the owner's poll did not reach the operator: {mine['ui']}"
        assert "notify" not in mine, f"nor the owner's rules: {mine.get('notify')}"
        assert page.evaluate("state.settings.poll") != 41, "the operator does not see the owner's poll"
        assert kept(page) is None, "nothing kept"
        assert page.locator(KEPT_NOTICE).is_hidden() and told(page) is None, "nor told of (AP SteadyTests v2.5, Block 18)"
        assert (server_ui() or {}).get("poll") == 10, "the owner's server settings as they were"
    finally:
        page.context.close()
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)
        forget_rules()
        clear_preferences()


def test_a_change_said_not_sent_is_not_kept(new_context, case, watch, guard):
    """A settings change whose push meets a 401 is said not sent and goes
    back; the page reloaded with the card open keeps nothing, and the same
    user's sign-in sends nothing of it (AP SteadyTests v1.1, D14-A; v2.3,
    Block 11)."""
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        pushes = []

        def refuse(route):
            if route.request.method != "PATCH":
                route.continue_()
                return
            pushes.append(route.request.post_data_json)
            route.fulfill(status=401, content_type="application/json", body='{"error": "unauthorized"}')
        safe_route(page, "**/api/v1/me/preferences/ui", refuse)
        show_view(page, "prefs")
        commit_field(page.locator("#poll-input"), "37")
        assert wait_until(page, DIALOG_OPEN, 5), "the push's 401 opens the sign-in"
        assert wait_until(page, "state.settings.poll === 10", 5), "the change went back"
        page.unroute("**/api/v1/me/preferences/ui")
        assert [p.get("poll") for p in pushes] == [37], f"the change pushed once: {pushes}"
        page.reload()
        assert wait_until(page, DIALOG_OPEN, 10), "the reloaded page asks for the sign-in"
        assert kept(page) is None, "nothing kept"
        sign_in(page, key=True, wait="started")
        assert page.evaluate("state.settings.poll === 10 && !prefsSync.timer"), "nothing of it waits to be sent"
        assert (server_ui() or {}).get("poll") == 10, "nor did it reach the server"
    finally:
        page.context.close()
        clear_preferences()


# --- a kept change gives way to age and to a newer value (AP SteadyTests v2.5, Block 18)

KEPT_NOTICE = "#kept-changes"
TOLD_KEY = "massimo.kept"


def told(page):
    """What the browser keeps of the notice of the changes not saved, None for nothing."""
    return json.loads(page.evaluate(f"localStorage.getItem({TOLD_KEY!r})") or "null")


def told_lines(page):
    """The notice's lines as shown, each (what, name, why, text)."""
    return page.locator(KEPT_NOTICE + " li").evaluate_all("(lis) => lis.map((li) => [li.dataset.what, li.dataset.name, li.dataset.why, li.textContent])")


def expected_line(page, what, value, why):
    """A notice's line as the page's texts make it, in the page's language."""
    return page.evaluate("([w, v, y]) => t('kept.line', { what: w, value: v, why: t('kept.' + y) })", [what, value, why])


def hours_later(page, hours):
    """The page's wall time moved hours on from its now (Date alone, no timer runs)."""
    now = page.evaluate("Date.now()") / 1000
    page.clock.set_system_time(datetime.fromtimestamp(now + hours * 3600, tz=timezone.utc))


@pytest.mark.parametrize("why", ["superseded", "dropped"])
@pytest.mark.parametrize("how", ["reload", "same-page"])
def test_a_kept_change_gives_way(new_context, case, watch, guard, how, why):
    """A settings change and a notification rule's, held by the sign-in
    card as the session ended, after a reload with the card open and on
    the same page alike, give way at the same user's sign-in (AP
    SteadyTests v2.5, Block 18, D98-C): superseded, the poll changed on
    another device meanwhile, whose value stays, while the rule, which
    nobody changed meanwhile, is sent, over the server's rules, another
    of which was changed there and stays, only the changed one going over
    them; dropped, both more than 12 hours old (the page's clock moved 13
    hours), neither sent nor shown. The notice at the top of the page
    lists each change not saved and why; superseded, its Hide takes it
    away for good, the focus on ☰; dropped, it stays through a reload and
    goes at a sign-out. Fails on the page before: the held poll overwrote
    the newer one and the old changes were sent, and nothing was told."""
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        puts = notify_puts(page)
        flipped = hold_changes(page)
        if why == "superseded":
            server_holds_settings(True, poll=23)  # changed on another device while the card is open
            api_call("PUT", "api/v1/me/preferences/notify", {"frost": {"on": True, "below_c": 5}})  # another rule changed there too
        if how == "reload":
            page.reload()
            assert wait_until(page, DIALOG_OPEN, 10), "the reloaded page asks for the sign-in"
        if why == "dropped":
            hours_later(page, 13)
        sign_in(page, key=True, wait="started")
        lines = told_lines(page)
        poll_line = expected_line(page, page.evaluate("t('settings.poll')"), "41 " + page.evaluate("t('settings.seconds')"), why)
        if why == "superseded":
            assert wait_held(page, puts), "the rule nobody changed meanwhile is sent"
            assert puts[-1][1]["device_stale"]["on"] is flipped, f"the rule as flipped: {puts[-1][1]}"
            assert "frost" not in puts[-1][1], f"only the changed rule is sent: {puts[-1][1]}"
            rules = api_call("GET", "api/v1/me/preferences/notify")
            assert rules["frost"]["below_c"] == 5, f"the rule changed on another device stays: {rules}"
            assert lines == [["setting", "poll", "superseded", poll_line]], f"the notice: {lines}"
            assert page.evaluate("state.settings.poll") == 23, "the page shows the newer poll"
            assert (server_ui() or {}).get("poll") == 23, "the newer poll stays on the server"
            page.locator("#kept-changes-hide").click()
            assert wait_until(page, f"document.querySelector({KEPT_NOTICE!r}).classList.contains('hidden')", 5), "Hide takes the notice away"
            assert page.evaluate("document.activeElement === document.querySelector('#nav-menu > summary')"), "the focus on ☰"
            assert told(page) is None, "and the browser keeps nothing of it"
            page.reload()
            assert wait_until(page, "state.eventsOpen", 10), "the reloaded page has started"
            assert page.locator(KEPT_NOTICE).is_hidden(), "nor does it come back with a reload"
        else:
            rule_line = expected_line(page, page.evaluate("t('notify.device_stale.label')"),
                                      page.evaluate("(on) => t(on ? 'kept.on' : 'kept.off')", flipped), why)
            assert sorted(lines) == sorted([["setting", "poll", "dropped", poll_line], ["rule", "device_stale", "dropped", rule_line]]), f"the notice: {lines}"
            assert page.evaluate("state.settings.poll === 10 && !prefsSync.timer"), "the old poll neither shown nor waiting to be sent"
            assert page.locator(STALE_ROW).is_checked() is not flipped and not puts, f"nor the old rule: {puts}"
            assert (server_ui() or {}).get("poll") == 10, "the server's poll as it was"
            page.reload()
            assert wait_until(page, "state.eventsOpen", 10), "the reloaded page has started"
            assert wait_until(page, f"!document.querySelector({KEPT_NOTICE!r}).classList.contains('hidden')", 10), "the notice stays through a reload"
            assert len(told_lines(page)) == 2, "with both lines"
            sign_out(page)
            assert wait_until(page, f"document.querySelector({KEPT_NOTICE!r}).classList.contains('hidden')", 5), "a sign-out takes it away"
            assert told(page) is None, "and the browser keeps nothing of it"
        assert kept(page) is None, "nothing of the changes kept once judged"
    finally:
        page.context.close()
        forget_rules()
        clear_preferences()


def test_a_change_held_from_a_read_is_judged_by_its_age(new_context, case, watch, guard):
    """The poll changed while the page reads its settings, and that read
    meets a 401: the sign-in card holds the change. The same user signs in
    more than 12 hours later: the change is judged by its age, not laid
    over the read's answer, so that the server's value stays and nothing
    sends the change (AP PageLeftovers, Block 4)."""
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        before = json.dumps(api_call("GET", "api/v1/me/preferences"))
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences", "GET", held, sent)
        pushes = settings_pushes(page)
        watch.expected.append(("/api/v1/me/preferences", 401))
        pause_clock(page)
        try:
            page.evaluate("() => { loadPreferences(); }")
            assert wait_held(page, held), "the settings asked for"
            page.evaluate("setSetting('poll', 41)")
            released(page, held[0], status=401, content_type="application/json", body='{"error": "unauthorized"}')
            assert wait_until(page, DIALOG_OPEN, 5), "the read's 401 opens the sign-in"
        finally:
            page.clock.resume()
        hours_later(page, 13)
        sign_in(page, key=True, wait=None)
        assert wait_held(page, held, n=3), "the read sent again, and the sign-in's own"
        for route in held[1:]:
            released(page, route, status=200, content_type="application/json", body=before)
        ok, lines = settled(page, lambda: told_lines(page), lambda got: [line[1:3] for line in got] == [["poll", "dropped"]])
        assert ok, f"the change told as dropped: {lines}"
        assert page.evaluate("state.settings.poll === 10 && !prefsSync.timer"), "the server's value, and nothing waits to be sent"
        assert [p.post_data_json["poll"] for p in pushes if p.post_data_json.get("poll", 10) != 10] == [], "no push carries the change"
        assert (server_ui() or {}).get("poll") == 10, "the server's poll as it was"
    finally:
        page.context.close()
        clear_preferences()


@pytest.mark.parametrize("ending", ["signed-in", "superseded", "dismissed", "answered-after-dismissal"])
def test_a_change_the_card_holds_survives_a_read_answered_meanwhile(new_context, case, watch, guard, ending):
    """The poll and a colour scheme changed while the page reads its
    settings, and another request meets a 401: the sign-in card takes both
    pushes, and the read, sent while the token was good, answers while the
    card is open, or after it is dismissed. It writes nothing over the two
    changes: the same user's sign-in judges and sends them, or, where the
    server holds other values by then, finds them superseded and says so;
    a card dismissed sends the browser's values, which the server, without a
    session, refuses and the page says were not sent (AP PageLeftovers
    v1.2, Block 4)."""
    name = f"Held {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        assert start_pushed(page), "the page's start has pushed its settings"
        before = api_call("GET", "api/v1/me/preferences")
        before["schemes"] = {"format": "massimo-schemes/1", "schemes": []}
        if ending == "superseded":  # changed on another device: the poll, and a scheme of the same name in other colours
            other = page.evaluate("(n) => { const d = schemeDoc(schemeById('massimo')); return { name: n, light: { ...d.light, bg: '#123456' }, dark: d.dark }; }", name)
            before = dict(before, ui=dict(before["ui"], poll=23), schemes=dict(before["schemes"], schemes=[other]))
        answer = {"status": 200, "content_type": "application/json", "body": json.dumps(before)}
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences", "GET", held, sent)
        pushes = settings_pushes(page)
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")

        def kept_here(what):
            assert page.evaluate("themeState.custom.map((c) => c.name)") == [name], f"{what}: the scheme"
            assert page.evaluate("storedSettings().poll") == 41, f"{what}: the poll"

        def dismiss():
            watch.expected.extend([("/api/v1/me/preferences/ui", 401), ("/api/v1/me/preferences/schemes", 401)])
            page.evaluate("() => { document.getElementById('login-dialog').close(); }")
            assert wait_until(page, "!document.body.classList.contains('signed-out')", 5), "dismissed: the page is back"

        pause_clock(page)
        try:
            page.evaluate("() => { loadPreferences(); }")
            assert wait_held(page, held), "the settings asked for"
            page.evaluate("setSetting('poll', 41)")
            page.evaluate("(n) => { const d = schemeDoc(schemeById('massimo')); putCustomScheme(n, d.light, d.dark); }", name)
            expire(page)  # another request's 401
            assert page.evaluate("loginPromise.ask.held.prefs.slice().sort().join()") == "schemes,ui", "the card holds both pushes"
            if ending != "answered-after-dismissal":
                released(page, held[0], **answer)
                kept_here("the card open")
        finally:
            page.clock.resume()
        if ending == "signed-in":
            sign_in(page, key=True, wait=None)
            assert wait_held(page, held, n=2), "the sign-in's own read"
            released(page, held[1], **answer)
            ok, got = settled(page, server_ui, lambda ui: ui and ui.get("poll") == 41, 10)
            assert ok, f"the held poll sent after the sign-in: {got}"
            kept_here("after the sign-in")
            stored = lambda: [c["name"] for c in ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []]
            ok, got = settled(page, stored, lambda got: got == [name])
            assert ok, f"the held scheme on the server: {got}"
            return
        if ending == "superseded":
            sign_in(page, key=True, wait=None)
            assert wait_held(page, held, n=2), "the sign-in's own read"
            pause_clock(page)
            try:
                released(page, held[1], **answer)
                page.locator(KEPT_NOTICE).wait_for(state="visible")
                got = sorted(line[:3] for line in told_lines(page))
                assert got == [["scheme", name, "superseded"], ["setting", "poll", "superseded"]], f"both told as superseded: {got}"
                assert page.evaluate("state.settings.poll") == 23, "the newer poll stays"
                assert page.evaluate("themeState.custom.map((c) => c.light.bg)") == ["#123456"], "and the newer scheme"
                page.clock.run_for(2000)
                answered(page, held=held)
                assert not [p.post_data_json for p in pushes if p.post_data_json.get("poll") == 41] and not schemes, "neither change sent over the newer"
            finally:
                page.clock.resume()
            return
        dismiss()
        if ending == "answered-after-dismissal":
            released(page, held[0], **answer)
        assert wait_held(page, pushes) and wait_held(page, schemes), "both changes sent once the card is dismissed"
        assert pushes[0].post_data_json["poll"] == 41, f"the browser's poll: {pushes[0].post_data_json}"
        assert list(schemes[0].post_data_json["schemes"]) == [name], f"the browser's scheme: {schemes[0].post_data_json}"
        said = f"document.getElementById('message').textContent.includes(t('prefs.saveFailed', {{ error: '' }}))"
        assert wait_until(page, said, 5), f"the page says it was not saved: {message_line(page)!r}"
    finally:
        page.context.close()
        clear_preferences()


def test_a_held_change_a_read_is_judging_stays_with_the_card(new_context, case, watch, guard):
    """A sign-in's read is out with the poll held from before it, which no
    push waits for, and another request meets a 401. The read answers while
    the card is open: the card holds the poll, and the same user's sign-in
    sends it (AP PageLeftovers v1.2, Block 4)."""
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        before = api_call("GET", "api/v1/me/preferences")
        answer = {"status": 200, "content_type": "application/json", "body": json.dumps(before)}
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences", "GET", held, sent)
        pause_clock(page)
        try:
            # what the sign-in before it leaves for this read (settleSignIn): the browser's poll, and the mark of it
            page.evaluate("() => { noteHeld('ui'); storeUserSetting('poll', 41); applyStoredSettings();"
                          " heldNow = { who: whoIs(state.me), ui: { poll: { from: 10, to: 41, at: Date.now() } } }; loadPreferences(); }")
            assert wait_held(page, held), "the settings asked for"
            expire(page)  # another request's 401
            released(page, held[0], **answer)
        finally:
            page.clock.resume()
        sign_in(page, key=True, wait=None)
        assert wait_held(page, held, n=2), "the sign-in's own read"
        released(page, held[1], **answer)
        ok, got = settled(page, server_ui, lambda ui: ui and ui.get("poll") == 41, 10)
        assert ok, f"the held poll sent after the sign-in: {got}"
        assert page.evaluate("state.settings.poll") == 41, "and in the page"
    finally:
        page.context.close()
        clear_preferences()


@pytest.mark.parametrize("ending", ["signed-in", "dismissed"])
def test_a_scheme_waiting_behind_a_refused_save_stays_with_the_card(new_context, case, watch, guard, ending):
    """The settings' save meets a 401 while a colour scheme waits behind it:
    the sign-in card holds the scheme, which is not sent. The same user's
    sign-in sends it; a card dismissed sends it without a session, which
    the server refuses and the page takes back (AP PageLeftovers, Block 9)."""
    name = f"Behind {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        assert start_pushed(page), "the page's start has pushed its settings"
        Refusal(page, "**/api/v1/me/preferences/ui", "PATCH", watch=watch)
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
        page.evaluate("""(n) => { setSetting('poll', 41); const d = schemeDoc(schemeById('massimo'));
          putCustomScheme(n, d.light, d.dark); }""", name)
        assert wait_until(page, DIALOG_OPEN, 5), "the settings' 401 opens the sign-in"
        assert page.evaluate("loginPromise.ask.held.prefs.join()") == "schemes", "the card holds the scheme's push"
        assert not schemes, "the scheme is not sent"
        assert page.evaluate("themeState.custom.map((c) => c.name)") == [name], "and stays in the page"
        stored = lambda: [c["name"] for c in ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []]
        if ending == "signed-in":
            sign_in(page, key=True, wait="started")
            ok, got = settled(page, stored, lambda got: got == [name])
            assert ok, f"the held scheme on the server: {got}"
            assert page.evaluate("themeState.custom.map((c) => c.name)") == [name], "and in the page"
        else:
            watch.expected.append(("/api/v1/me/preferences/schemes", 401))
            page.evaluate("() => { document.getElementById('login-dialog').close(); }")
            assert wait_held(page, schemes), "sent once the card is dismissed"
            assert wait_until(page, "themeState.custom.length === 0", 5), "refused and taken back"
            said = "document.getElementById('message').textContent.includes(t('prefs.saveFailed', { error: '' }))"
            assert wait_until(page, said, 5), f"the page says it was not saved: {message_line(page)!r}"
            assert stored() == [], "the server holds none"
    finally:
        page.context.close()
        clear_preferences()


def test_a_waiting_scheme_does_not_go_to_the_next_user(new_context, case, watch, guard):
    """The operator's scheme waits behind their settings' save, still out,
    when the page knows nobody any more and another request's 401 opens the
    sign-in, at which the owner signs in: the owner's server and page keep
    the owner's schemes (AP PageLeftovers, Block 9)."""
    theirs, mine = f"Operators {case.width}-{case.lang}", f"Owners {case.width}-{case.lang}"
    stored = lambda: [c["name"] for c in ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []]
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    try:
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the operator's settings follow it"
        assert start_pushed(page), "the page's start has pushed its settings"
        doc = page.evaluate("(n) => Object.assign(schemeDoc(schemeById('massimo')), { name: n })", mine)
        server_holds_settings(True, schemes=[doc])  # the owner's
        held, sent = [], []
        hold(page, "**/api/v1/me/preferences/ui", "PATCH", held, sent)
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
        page.evaluate("""(n) => { setSetting('poll', 41); const d = schemeDoc(schemeById('massimo'));
          putCustomScheme(n, d.light, d.dark); }""", theirs)
        assert wait_held(page, held), "the operator's settings' save is out, the scheme's waiting behind it"
        page.evaluate("() => { takeMe(null); }")  # as a read of who is in that failed leaves it
        expire(page)
        sign_in(page, key=True, wait="started")
        assert page.evaluate("state.me.user.name") == "owner", "the owner"
        released(page, held[0], status=200, content_type="application/json", body="{}")  # the operator's settings stay as they were
        ok, got = settled(page, lambda: page.evaluate("themeState.custom.map((c) => c.name)"), lambda got: got == [mine])
        assert ok, f"the owner's schemes in the page: {got}"
        assert wait_until(page, "!prefsSync.timer && !prefsSync.keys.size", 5), "nothing waits"
        frames(page)
        assert not schemes, f"the operator's scheme is not sent: {[p.post_data_json for p in schemes]}"
        assert stored() == [mine], f"the owner's server keeps the owner's schemes: {stored()}"
    finally:
        page.context.close()
        clear_preferences()


# --- the save a hidden page sends, failing late (AP PageLeftovers, Block 9)

PUT_SCHEME = "(n) => { const d = schemeDoc(schemeById('massimo')); putCustomScheme(n, d.light, d.dark); }"


def scheme_names(token=None):
    """The names of the user's colour schemes as the server holds them, the token's user or the suite's."""
    kept = {"token": token} if token else {}
    return [c["name"] for c in ((api_call("GET", "api/v1/me/preferences", **kept) or {}).get("schemes") or {}).get("schemes") or []]


def flush_held(page, name):
    """A colour scheme stored and the page hidden within the change's second:
    the scheme's save, sent as the page is hidden, held on its way; the held
    routes."""
    held, sent = [], []
    hold(page, "**/api/v1/me/preferences/schemes", "PATCH", held, sent)
    page.evaluate(PUT_SCHEME, name)
    page.evaluate(HIDE_PAGE)
    assert wait_held(page, held), "the scheme sent as the page is hidden"
    return held


def refused_late(page, route):
    released(page, route, read=False, status=500, content_type="application/json", body='{"error": "disk full"}')


@pytest.mark.parametrize("who", ["the-same", "another"])
def test_a_save_of_a_hidden_page_failing_under_the_card_stays_with_it(new_context, case, watch, guard, who):
    """A scheme's save sent as the page was hidden fails while the sign-in
    card is open: the card holds the scheme, which does not go meanwhile.
    The same user's sign-in sends it; another user's, whose /me is still out
    a second on, drops it (AP PageLeftovers, Block 9)."""
    name = f"Late {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **LEAVING)
    theirs = None
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        assert start_pushed(page), "the page's start has pushed its settings"
        saves = flush_held(page, name)
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
        watch.expected.append(("/api/v1/me/preferences/schemes", 500))
        expire(page)  # another request's 401
        pause_clock(page)
        refused_late(page, saves[0])
        page.clock.run_for(2000)  # past the second a push would have waited
        assert not schemes, "nothing goes while the card is open"
        saves.clear()
        page.unroute("**/api/v1/me/preferences/schemes")
        page.clock.resume()
        if who == "the-same":
            sign_in(page, key=True, wait="started")
            ok, got = settled(page, scheme_names, lambda got: got == [name])
            assert ok, f"the scheme on the server after the sign-in: {got}"
            return
        reads, asked = [], []
        hold(page, "**/api/v1/me", "GET", reads, asked)
        sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)
        assert wait_held(page, reads), "who is in, still out"
        theirs = page.evaluate("state.token")
        pause_clock(page)
        page.clock.run_for(2000)
        assert not schemes, f"the owner's scheme is not sent under the operator's sign-in: {[p.post_data_json for p in schemes]}"
        page.clock.resume()
        released(page, reads[0])
        assert wait_until(page, "!!state.me && !!state.me.user && state.me.user.name === 'operator' && !prefsSync.keys.size", 10), "the operator is in"
        assert name not in scheme_names(theirs), "the operator's server has nothing of the owner's"
    finally:
        page.context.close()
        if theirs:
            api_call("DELETE", "api/v1/me/preferences/schemes", token=theirs)
        clear_preferences()


@pytest.mark.parametrize("who", ["the-same", "another"])
def test_a_log_out_past_a_failing_save_empties_nothing_on_the_server(new_context, case, watch, guard, who):
    """A scheme's save sent as the page was hidden fails while a Log out is
    under way: the Log out leaves nothing waiting, so that the same user's
    next sign-in, the page hidden before the settings' read answers, does not
    send an emptied list over the server's schemes. The page says the change
    was not saved, to the same user and not to another (AP PageLeftovers,
    Block 9)."""
    old, new = f"Old {case.width}-{case.lang}", f"New {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, clock=True)
    page.goto(URL)
    token = None
    said = "document.getElementById('message').textContent.includes(t('prefs.saveFailed', { error: t('api.notSent') }))"
    try:
        sign_in(page, "operator", OPERATOR_PASSWORD)
        assert wait_until(page, "!document.body.classList.contains('no-sync')", 5), "the operator's settings follow it"
        assert start_pushed(page), "the page's start has pushed its settings"
        doc = page.evaluate("(n) => Object.assign(schemeDoc(schemeById('massimo')), { name: n })", old)
        server_holds_settings(True, token=page.evaluate("state.token"), schemes=[doc])
        page.reload()
        wait_rooms(page)
        saves = flush_held(page, new)
        watch.expected.append(("/api/v1/me/preferences/schemes", 500))
        logouts, asked = [], []
        hold(page, "**/api/v1/logout", "POST", logouts, asked)
        sign_out(page)
        assert wait_held(page, logouts), "the Log out is under way"
        pause_clock(page)  # what the failure schedules waits until the clock goes on
        refused_late(page, saves[0])
        released(page, logouts[0], read=False)
        line = wait_until(page, said, 10)  # asserted below, after the server's schemes
        saves.clear()
        page.unroute("**/api/v1/me/preferences/schemes")
        page.clock.resume()
        if who == "another":
            sign_in(page, key=True, wait="started")
            assert line, "what the Log out leaves behind is said not saved"
            assert not page.evaluate(said), "the owner does not read of the operator's change"
            return
        schemes = sent_requests(page, "PATCH", "**/api/v1/me/preferences/schemes")
        reads, sent = [], []
        hold(page, "**/api/v1/me/preferences", "GET", reads, sent)
        sign_in(page, "operator", OPERATOR_PASSWORD, wait=None)
        assert wait_held(page, reads), "the settings' read after the sign-in, still out"
        token = page.evaluate("state.token")
        pause_clock(page)
        page.evaluate(HIDE_PAGE)
        page.clock.run_for(2000)
        assert not schemes, f"nothing of the schemes is sent: {[p.post_data_json for p in schemes]}"
        assert scheme_names(token) == [old], f"the server keeps the schemes: {scheme_names(token)}"
        assert line, "what the Log out leaves behind is said not saved"
        assert page.evaluate(said), "the same user still reads it"
        page.clock.resume()
        released(page, reads[0])
    finally:
        page.context.close()
        if token:
            api_call("DELETE", "api/v1/me/preferences/schemes", token=token)
        clear_preferences()


# --- a colour scheme the sign-in card holds, and the page left (AP SteadyTests v2.5, Block 17)

BG = "getComputedStyle(document.documentElement).getPropertyValue('--bg').trim().toLowerCase()"


def server_bg(name):
    """The background of the user's scheme name as the server holds it,
    light and dark, None where it holds no such scheme."""
    schemes = ((api_call("GET", "api/v1/me/preferences") or {}).get("schemes") or {}).get("schemes") or []
    s = next((s for s in schemes if s.get("name") == name), None)
    return s and (s["light"]["bg"].lower(), s["dark"]["bg"].lower())


def test_a_scheme_the_sign_in_holds_is_sent_after_it(new_context, case, watch, guard):
    """A colour scheme of the user's, chosen and held by the server,
    changed within its push's second as the session ends: the sign-in card
    holds the push, the page is reloaded with the card open, and the same
    user's sign-in sends the change. The server then holds the changed
    scheme, and the page shows it. What the browser keeps meanwhile is
    left to the page (AP SteadyTests v2.5, Block 17, D97-A; Block 11 kept
    it). Fails on a page whose sign-in does not take the kept schemes: the
    server's older colours win."""
    name = f"Kept {case.width}-{case.lang}"
    page = own_page(new_context, guard, watch, **LEAVING)
    try:
        assert wait_server(page, lambda ui: ui.get("poll") == 10), "the page hands its settings to the server first"
        doc = page.evaluate("(n) => Object.assign(schemeDoc(schemeById('massimo')), { name: n })", name)
        doc["light"]["bg"] = doc["dark"]["bg"] = "#112233"
        server_holds_settings(True, schemes=[doc], scheme="custom:" + name)
        page.reload()
        wait_rooms(page)
        assert wait_until(page, f"{BG} === '#112233'", 10), f"the page in the server's scheme: {page.evaluate(BG)}"
        light, dark = dict(doc["light"], bg="#445566"), dict(doc["dark"], bg="#445566")
        pause_clock(page)
        try:
            page.evaluate("([n, l, d]) => chooseScheme(putCustomScheme(n, l, d))", [name, light, dark])  # what the editor's save does
            expire(page)
            assert page.evaluate("loginPromise.ask.held.prefs.includes('schemes')"), "the card holds the schemes' push"
        finally:
            page.clock.resume()
        page.reload()
        assert wait_until(page, DIALOG_OPEN, 10), "the reloaded page asks for the sign-in"
        assert server_bg(name) == ("#112233", "#112233"), f"nothing of the change reached the server before the sign-in: {server_bg(name)}"
        sign_in(page, key=True, wait="started")
        ok, bg = settled(page, lambda: server_bg(name), lambda b: b == ("#445566", "#445566"), 5)
        assert ok, f"the changed scheme sent after the sign-in: the server holds {bg}"
        assert wait_until(page, f"{BG} === '#445566'", 5), f"the page shows the changed scheme: {page.evaluate(BG)}"
    finally:
        page.context.close()
        clear_preferences()


# --- a request keeps its sign-in, and who is in its token (AP PageLeftovers, Block 11)

# A write of the page's own, by api and by apiRaw: the route's pattern, the method, and the page's call.
WRITES = {
    "preference": ("**/api/v1/me/preferences/ui?late=1", "PUT", "api('PUT', 'api/v1/me/preferences/ui?late=1', { poll: 77 })"),
    "upload": ("**/api/v1/cubes/*/restore/plan?late=1", "POST",
               "apiRaw('POST', 'api/v1/cubes/%s/restore/plan?late=1', '{}', 'application/json')" % SERIAL),
}
# Why the request would be sent once more: its status and body, and the stub of the dialog that answers it, if any.
AGAIN = {
    "running": (409, {"error": "running", "code": "idempotency_running"}, None),
    "password": (403, {"error": "password", "code": "password_needed", "params": {}}, "askPassword"),
    "unlock": (403, {"error": "second factor", "code": "capability_needs_2fa", "params": {}}, "askUnlock"),
}
SAID = "window.got = null; %s.then(() => { window.got = 'made'; }, (e) => { window.got = e.status + ' ' + e.message; });"


def refused_unsent(page, case, held, sent, running=False, count=1):
    """The held write's end: never sent again after its count sendings, and
    refused as not sent, or, running (the server had it and was doing it),
    as maybe done all the same."""
    ok, got = settled(page, lambda: (len(sent), page.evaluate("window.got")), lambda got: got[0] > count or got[1] is not None, 10)
    assert ok and got[0] == count, f"not sent again, then refused: {got}"
    if running:
        assert got[1] == "0 " + page.evaluate("t('api.noAnswerWrite')"), f"said that it may have been done: {got[1]!r}"
    else:
        assert got[1].startswith("401 ") and NOT_SENT[case.lang] in got[1], f"said not sent: {got[1]!r}"


@pytest.mark.parametrize("why", list(AGAIN))
@pytest.mark.parametrize("write", list(WRITES))
def test_a_request_is_not_sent_again_under_another_sign_in(new_context, case, watch, guard, write, why):
    """A write of the operator's, a preference or a backup's upload, is out
    when another request's 401 opens the sign-in and another user signs in;
    then the server answers that its first sending still runs, or asks for
    the password or the second factor, whose dialog is answered: the write
    is not sent again under the new user's token. It fails as not sent, but
    as maybe done where the server said that it was still running."""
    pattern, method, call = WRITES[write]
    status, body, dialog = AGAIN[why]
    watch.expected.append((pattern.rsplit("/", 1)[1].split("?")[0], status))
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    held, sent = [], []
    hold(page, pattern, method, held, sent)
    page.evaluate("() => { %s }" % (SAID % call))
    assert wait_held(page, held), "the operator's write is out"
    expire(page)
    sign_in(page, "viewer1", "still-pane-3")  # not the guest, who is limited to apartments and has no Cube stream
    if dialog:
        page.evaluate("(d) => { MassimoParts[d] = () => new Promise((done) => { window.answer = done; }); }", dialog)
    released(page, held[0], status=status, content_type="application/json", body=json.dumps(body))
    if dialog:
        assert wait_until(page, "!!window.answer", 5), "the dialog is asked"
        page.evaluate("() => { window.answer({ proof: 'p' }); }")
    refused_unsent(page, case, held, sent, running=why == "running")


def test_a_request_sent_without_a_token_does_not_take_one(new_context, case, watch, guard):
    """A write sent while the page held no token is not sent again with the
    token of the sign-in since; found still running, it may have been done."""
    pattern, method, call = WRITES["preference"]
    watch.expected.append(("ui", 409))
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    held, sent = [], []
    hold(page, pattern, method, held, sent)
    page.evaluate("() => { const token = state.token; setToken(null); %s setToken(token); }" % (SAID % call))
    assert wait_held(page, held), "sent without a token"
    assert "authorization" not in held[0].request.headers, "without one"
    released(page, held[0], status=409, content_type="application/json", body=json.dumps(AGAIN["running"][1]))
    refused_unsent(page, case, held, sent, running=True)


@pytest.mark.parametrize("before", ["first", "after-running", "sent-on"])
@pytest.mark.parametrize("write", list(WRITES))
def test_a_clock_off_write_is_not_sent_again_under_another_token(new_context, case, watch, guard, write, before):
    """A write of a login the app keeps bound to its phone, signed by it, is
    out when the page's token changes; then the server finds the clock off:
    the write is not signed and sent again with the new token. It fails as
    not sent, but as maybe done where a sending before was found still
    running. Sent on, a clock found off while the token is still the same
    sends the write again, every sending under one Idempotency-Key."""
    pattern, method, call = WRITES[write]
    status = {"can": True, "user": "", "ask": "start", "plain": False}
    page = own_page(new_context, guard, watch, app={"status": status}, more={"proofs": [{"w": "now", "s": "c2ln", "off": 0}]},
                    fresh_preferences=True)
    page.reload()
    wait_rooms(page)
    held, sent = [], []
    hold(page, pattern, method, held, sent)
    with held_proof_window(page):
        page.evaluate("() => { %s }" % (SAID % call))
        assert wait_held(page, held), "the write is out"
        assert "x-massimo-key-proof" in held[0].request.headers, "signed by the phone"
        running = {"status": 409, "content_type": "application/json", "body": json.dumps(AGAIN["running"][1])}
        off = {"status": 401, "headers": {"Date": "Wed, 09 Dec 2026 12:00:00 GMT"}, "content_type": "application/json",
               "body": '{"error": "off", "code": "clock_off", "params": {"offset": 90}}'}
        if before != "first":
            released(page, held[0], **running)
            assert wait_held(page, held, n=2), "asked for again"
        if before == "sent-on":
            released(page, held[1], **off)
            assert wait_held(page, held, n=3), "sent again with the clock corrected"
            keys = [route.request.headers.get("idempotency-key") for route in held]
            assert keys[0] and keys == keys[:1] * 3, f"one write, one key: {keys}"
        page.evaluate("() => { setToken('another-session'); }")
        released(page, held[-1], **(running if before == "sent-on" else off))
        refused_unsent(page, case, held, sent, running=before != "first", count={"first": 1, "after-running": 2, "sent-on": 3}[before])


def test_an_answer_of_who_is_in_that_is_no_object_is_read_once(new_context, case, watch, guard):
    """An answer of who is in that is JSON but no object is taken as any
    other, and not read for ever."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    me_route(page, lambda: "odd")
    sent = sent_requests(page, "GET", "**/api/v1/me")
    page.evaluate("() => { window.read = false; loadMe().then(() => { window.read = true; }); }")
    assert wait_until(page, "window.read", 5), f"the read ends: {len(sent)} sent"
    assert len(sent) == 1, f"read once: {len(sent)}"


@pytest.mark.parametrize("answer", ["answered", "refused"])
def test_a_late_read_of_who_is_in_is_not_taken_for_the_new_token(new_context, case, watch, guard, answer):
    """The operator's read of who is in is still out when another request's
    401 opens the sign-in and another user signs in; it answers, or is
    refused, while the sign-in's own read is out: it is not taken for the new
    token, the page reads again, once, and shows the new user."""
    watch.expected.append(("/api/v1/me", 403))
    watch.expected.append(("/preferences/ui", 401))
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    operators = page.evaluate("state.me")
    Refusal(page, "**/api/v1/me/preferences/ui?late=1", "PUT")
    held, sent = [], []
    hold(page, "**/api/v1/me", "GET", held, sent)
    page.evaluate("() => { loadMe(); }")
    assert wait_held(page, held), "the operator's read of who is in is out"
    page.evaluate("() => { %s }" % (SAID % WRITES["preference"][2]))  # its 401 asks for the sign-in
    sign_in(page, "guest1", "visit-pass", wait=None)
    assert wait_held(page, held, n=2), "the sign-in reads who is in"
    token = page.evaluate("state.token")
    if answer == "answered":
        released(page, held[0], status=200, content_type="application/json", body=json.dumps(operators))
    else:
        released(page, held[0], status=403, content_type="application/json", body='{"error": "refused"}')
    assert wait_held(page, held, n=3), "the page reads again"
    assert not page.evaluate("userRead()"), "the operator is not taken for the new token"
    assert held[2].request.headers["authorization"] == "Bearer " + token, "read with the new one"
    released(page, held[2])
    assert page.evaluate("[state.me.user.name, userRead()]") == ["guest1", True], "the new user, with their token"
    released(page, held[1])
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the sign-in closed"
    ok, got = settled(page, lambda: (page.evaluate("state.me && state.me.user.name"), len(sent)), lambda got: got == ("guest1", 3))
    assert ok, f"the new user, and no further read: {got}"
