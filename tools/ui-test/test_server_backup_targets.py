# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance → Server backups, the targets' pieces (AP ServerBackup,
Blocks 6 and 7) and Delete of a backup no target holds (Block 4),
against the server run.sh starts, which offers every kind of target:
an SFTP target's key line, which copies itself, and the host's key its
test stops at, trusted with a button where none is and shown beside the
one trusted, with no button, where it changed (the test's answer
stubbed: no SSH server runs here), and gone once the target names
another host, kept in the form after Trust; an add, a save, a Trust and a
removal whose read of the targets fails after them, the panel as the
server has the target and the line saying why the list cannot be loaded;
a WebDAV target's password asked for
again when its URL names another server, and plain http warned of; a backup whose
copy is missing deleted, after a question, and a failed one's Delete
refused with the question kept. As test_server_backups.py,
each test starts from nothing and takes away what it made (backups_cleaned)."""
import json
import os

from conftest import api_call, backup_ids, backup_key_made, backups_cleaned, sftp_target
from helpers import (answered, assert_saved_but_not_read, choose_dots, frames, has_focus, hold, named_buttons, refuse_the_read, safe_route, scaled_ms, show_view,
                     unhold, wait_held, wait_until, BACKUPS_API, BACKUPS_CARD, BACKUPS_KEEP, BACKUP_KEYS_API, BACKUP_TARGETS_API, data_path, maintenance_shown,
                     page_text)

# The fingerprints a stubbed test answers: the host's key, and another one trusted before.
HOST_KEY = "SHA256:" + "A" * 43
OTHER_KEY = "SHA256:" + "B" * 43


def target_now(uuid):
    """The target uuid as the server lists it now."""
    return next(tg for tg in api_call("GET", BACKUP_TARGETS_API) if tg["uuid"] == uuid)


def msg_is(page, uuid, want):
    """Whether the line of the target uuid's form says want, within 10 s."""
    return wait_until(page, f"document.querySelector(\".sb-target[data-uuid='{uuid}'] .sb-target-msg\")?.textContent === {want!r}", 10)


# The reads of the targets and of the list of backups, and what a refused one answers.
TARGETS_READ, TARGETS_URL = "**/api/v1/server-backup-targets", "/api/v1/server-backup-targets"
LIST_READ, LIST_URL = "**/api/v1/server-backups", "/api/v1/server-backups"
UNREAD = "the targets are not to be read now"


def line_of(uuid):
    """The selector of the line of the target uuid's form."""
    return f".sb-target[data-uuid='{uuid}'] .sb-target-msg"


def opened(page, uuid):
    """The panel of the target uuid, Maintenance shown, unfolded."""
    show_view(page, "maint")
    panel = page.locator(f".sb-target[data-uuid='{uuid}']")
    panel.wait_for(timeout=scaled_ms(10))
    panel.locator(":scope > summary").click()
    return panel


def test_a_target_saved_is_not_undone_by_the_next_save(page, case, watch):
    """A target's retention saved and the read of the targets that follows
    refused (503): the line says saved and why the list cannot be loaded,
    the field keeps what was saved, and the next save, of its name, keeps
    the retention rather than sending the one from before."""
    backups_cleaned()
    where = data_path(f"sb-unread-{case.width}-{case.lang}")
    target = api_call("POST", BACKUP_TARGETS_API, {"name": "Unread", "kind": "local", "config": {"path": where}, "retention": {"last": 3}})["target"]
    uuid = target["uuid"]
    try:
        panel = opened(page, uuid)
        last = panel.locator(f"#sb-target-{uuid}-keep-last")
        save = panel.locator("form.sb-target-form button[type=submit]")
        last.fill("30")
        refused = refuse_the_read(page, watch, TARGETS_READ, TARGETS_URL, UNREAD)
        save.click()
        assert wait_held(page, refused), "the targets are read again after the save"
        assert_saved_but_not_read(page, line_of(uuid), page_text(page, "serverbackup.target.saved", name="Unread"), UNREAD)
        assert last.input_value() == "30" and save.is_disabled(), "the field as saved, Save off"
        page.unroute(TARGETS_READ)
        panel.locator("input[name=name]").fill("Renamed")
        save.click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name="Renamed"))
        now = target_now(uuid)
        assert now["name"] == "Renamed" and now["retention"] == {"last": 30}, f"the retention stays as saved: {now['retention']}"
    finally:
        page.unroute(TARGETS_READ)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_host_saved_keeps_its_key_to_itself(page, case, watch):
    """An SFTP target's host changed after its test stopped at a key, and
    the read of the targets that follows the save refused (503): the form
    keeps the new host, a Trust of the key its test stops at pins it to
    that host, not to the one before, and the next save keeps both. The
    test's answer is stubbed: no SSH server runs here."""
    backups_cleaned()
    uuid = sftp_target("Moved")["uuid"]
    test_route = safe_route(page, f"{TARGETS_READ}/{uuid}/test", lambda r: r.fulfill(
        status=200, content_type="application/json", body=json.dumps({"ok": False, "error": "not confirmed", "host_key": HOST_KEY})))
    try:
        panel = opened(page, uuid)
        host_field = panel.locator(f"#sb-target-{uuid}-field-host")
        save = panel.locator("form.sb-target-form button[type=submit]")
        met = panel.locator(f"#sb-target-{uuid}-host")
        choose_dots(panel, ".sb-target-test", own=True)
        met.wait_for(timeout=scaled_ms(10))
        host_field.fill("127.0.0.2")
        refused = refuse_the_read(page, watch, TARGETS_READ, TARGETS_URL, UNREAD)
        save.click()
        assert wait_held(page, refused), "the targets are read again after the save"
        assert_saved_but_not_read(page, line_of(uuid), page_text(page, "serverbackup.target.saved", name="Moved"), UNREAD)
        assert host_field.input_value() == "127.0.0.2", "the host as saved"
        assert met.count() == 0, "the old host's key gone with the host"

        del refused[:]
        choose_dots(panel, ".sb-target-test", own=True)
        met.wait_for(timeout=scaled_ms(10))
        met.locator(".sb-host-key-trust").click()
        assert wait_held(page, refused), "the targets are read again after Trust"
        assert_saved_but_not_read(page, line_of(uuid), page_text(page, "serverbackup.target.hostKeyTrusted", name="Moved"), UNREAD)
        config = target_now(uuid)["config"]
        assert config["host"] == "127.0.0.2" and config["host_key"] == HOST_KEY, f"the key pinned to the new host: {config}"
        page.unroute(TARGETS_READ)

        panel.locator("input[name=name]").fill("Moved on")
        save.click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name="Moved on"))
        assert target_now(uuid)["config"] == config, "the next save keeps the host and its key"
    finally:
        page.unroute(f"{TARGETS_READ}/{uuid}/test", test_route)
        page.unroute(TARGETS_READ)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_target_added_has_its_panel_though_the_read_after_it_fails(page, case, watch):
    """A target added and the read of the targets that follows refused
    (503): its panel is there all the same, open, and the line says added
    and why the list cannot be loaded."""
    backups_cleaned()
    try:
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator("#sb-target-add").click()
        assert wait_until(page, "[...document.querySelectorAll('#sb-target-new-kind option')].some((o) => o.value === 'local')", 5), "the server offers local"
        page.select_option("#sb-target-new-kind", "local")
        page.fill("#sb-target-new-name", "Added")
        page.fill("#sb-target-new-field-path", data_path(f"sb-added-{case.width}-{case.lang}"))
        refused = refuse_the_read(page, watch, TARGETS_READ, TARGETS_URL, UNREAD)
        page.locator("#sb-target-new button[type=submit]").click()
        assert wait_held(page, refused), "the targets are read again after the add"
        assert_saved_but_not_read(page, "sb-targets-msg", page_text(page, "serverbackup.target.added", name="Added"), UNREAD)
        uuid = api_call("GET", BACKUP_TARGETS_API)[0]["uuid"]
        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        assert panel.count() == 1 and panel.get_attribute("open") is not None, "its panel, open"
        assert panel.locator("input[name=name]").input_value() == "Added"
    finally:
        page.unroute(TARGETS_READ)
        backups_cleaned()
    show_view(page, "tiles")


def two_saved_with_their_reads_held(page, held):
    """Two local targets, A and B, A saved and then B, each save's read of
    the targets held in held. B's uuid, its retention's field, A's uuid,
    and the list as A's read was sent, before B's save."""
    uuids = [api_call("POST", BACKUP_TARGETS_API, {"name": n, "kind": "local", "config": {"path": data_path("sb-late-" + n)},
                                                  "retention": {"last": 3}})["target"]["uuid"] for n in "AB"]
    show_view(page, "maint")
    panels = [page.locator(f".sb-target[data-uuid='{u}']") for u in uuids]
    for panel in panels:
        panel.wait_for(timeout=scaled_ms(10))
        panel.locator(":scope > summary").click()
    hold(page, TARGETS_READ, "GET", held, [])
    before = None
    for i, panel in enumerate(panels):
        panel.locator(f"#sb-target-{uuids[i]}-keep-last").fill("30")
        panel.locator("form.sb-target-form button[type=submit]").click()
        assert wait_held(page, held, n=i + 1), "the targets are read again after the save"
        before = before or api_call("GET", BACKUP_TARGETS_API)
    return uuids, panels[1].locator(f"#sb-target-{uuids[1]}-keep-last"), before


def test_an_older_read_does_not_undo_a_later_save(page, case, watch):
    """A target saved, its read held, then another saved: the first read's
    answer, from before the second save, is dropped, and the second field
    keeps what was saved; the second save's own read, refused (503), still
    counts and is said."""
    backups_cleaned()
    held = []
    try:
        (a, b), last, before = two_saved_with_their_reads_held(page, held)
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith(TARGETS_URL)):
            held[0].fulfill(status=200, content_type="application/json", body=json.dumps(before))
        assert msg_is(page, a, page_text(page, "serverbackup.target.saved", name="A")), "the first save says saved"
        frames(page)
        assert last.input_value() == "30", "the later save stands"
        watch.expected.append((TARGETS_URL, 503))
        held[1].fulfill(status=503, content_type="application/json", body=json.dumps({"error": UNREAD}))
        assert_saved_but_not_read(page, line_of(b), page_text(page, "serverbackup.target.saved", name="B"), UNREAD)
        assert last.input_value() == "30", "as saved"
    finally:
        unhold(page, TARGETS_READ, held)
        backups_cleaned()
    show_view(page, "tiles")


def test_an_overtaken_read_that_fails_says_nothing(page, case, watch):
    """A target saved, its read held, then another saved: the first read,
    refused (503) after the second was asked for, is not said, neither in
    the first save's line nor under the targets."""
    backups_cleaned()
    held = []
    try:
        (a, _), _, _ = two_saved_with_their_reads_held(page, held)
        watch.expected.append((TARGETS_URL, 503))
        held[0].fulfill(status=503, content_type="application/json", body=json.dumps({"error": UNREAD}))
        assert wait_until(page, f"document.querySelector(\".sb-target[data-uuid='{a}'] .sb-target-msg\")?.textContent !== ''", 10)
        assert page.locator(line_of(a)).text_content() == page_text(page, "serverbackup.target.saved", name="A"), "saved, and no more"
        assert page.locator(BACKUPS_CARD).inner_text().count(UNREAD) == 0, "nowhere on the card"
        held[1].continue_()
    finally:
        unhold(page, TARGETS_READ, held)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_target_removal_says_that_the_list_is_old(page, case, watch):
    """A target removed and the read of the targets that follows refused
    (503): the panel stays with the list not read again, its question
    closed and the focus back on ⋯, and the line under the targets
    says removed and why the list cannot be loaded."""
    backups_cleaned()
    where = data_path(f"sb-removed-{case.width}-{case.lang}")
    uuid = api_call("POST", BACKUP_TARGETS_API, {"name": "Gone", "kind": "local", "config": {"path": where}, "retention": BACKUPS_KEEP})["target"]["uuid"]
    try:
        panel = opened(page, uuid)
        choose_dots(panel, ".sb-target-remove", own=True)
        box = panel.locator(".confirm-box")
        box.wait_for()
        refused = refuse_the_read(page, watch, TARGETS_READ, TARGETS_URL, UNREAD)
        box.locator(".confirm-yes").click()
        assert wait_held(page, refused), "the targets are read again after the removal"
        assert_saved_but_not_read(page, "sb-targets-msg", page_text(page, "serverbackup.target.removed", name="Gone"), UNREAD)
        assert wait_until(page, f"!document.querySelector(\".sb-target[data-uuid='{uuid}'] .confirm-box\")", 5), "the question is closed"
        assert wait_until(page, "document.activeElement?.classList.contains('sb-target-menu-sum')", 5), "the focus back on ⋯"
        assert api_call("GET", BACKUP_TARGETS_API) == [], "the server removed the target"
    finally:
        page.unroute(TARGETS_READ)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_failed_scan_keeps_its_words_when_the_lists_cannot_be_read(page, case, watch):
    """An SFTP target added whose scan fails, and the reads of the targets
    and of the backups that follow refused (503): the line keeps the scan's
    failure, in red, and says why the lists cannot be loaded once, the
    card's top not saying it again. A read that follows no write, as
    Maintenance is shown, is said as ever: under the targets and at the
    card's top."""
    backups_cleaned()
    try:
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator("#sb-target-add").click()
        assert wait_until(page, "[...document.querySelectorAll('#sb-target-new-kind option')].some((o) => o.value === 'sftp')", 5), "the server offers sftp"
        page.select_option("#sb-target-new-kind", "sftp")
        page.fill("#sb-target-new-name", "Unscanned")
        for field, value in (("host", "127.0.0.1"), ("port", "1"), ("user", "backup"), ("path", "massimo")):
            page.fill(f"#sb-target-new-field-{field}", value)
        refused = [refuse_the_read(page, watch, path, url, UNREAD) for path, url in ((TARGETS_READ, TARGETS_URL), (LIST_READ, LIST_URL))]
        page.locator("#sb-target-new button[type=submit]").click()
        assert all(wait_held(page, r) for r in refused), "both lists are read again after the add"
        why = page_text(page, "msg.cannotLoad", error=UNREAD)
        assert wait_until(page, f"document.getElementById('sb-targets-msg').textContent.endsWith({json.dumps(' ' + why)})", 10), \
            page.locator("#sb-targets-msg").text_content()
        line = page.locator("#sb-targets-msg")
        head = page_text(page, "serverbackup.target.scanFailed", name="Unscanned", error="\n").split("\n")[0]
        assert line.text_content().startswith(head), f"the scan's failure first: {line.text_content()!r}"
        assert "bad" in line.get_attribute("class").split(), "in red"
        assert page.locator(BACKUPS_CARD).inner_text().count(UNREAD) == 1, "the reason said once"

        maintenance_shown(page)
        unread = page_text(page, "serverbackup.readFailed", error=UNREAD)
        assert wait_until(page, f"document.getElementById('sb-targets-msg').textContent === {json.dumps(unread)}", 10), \
            page.locator("#sb-targets-msg").text_content()
        top = f"[...document.querySelectorAll('.sb-status .cubes-msg.bad')].some((e) => e.textContent === {json.dumps(unread)} && e.offsetParent)"
        assert wait_until(page, top, 10), "and at the card's top"
    finally:
        page.unroute(TARGETS_READ)
        page.unroute(LIST_READ)
        backups_cleaned()
    show_view(page, "tiles")


def test_sftp_key_and_host_key(page, case):
    """An SFTP target: the new form says that the server makes its key,
    and asks for no secret; its panel shows the key line the server made,
    which copies itself, and where it goes. A test that stops at a host's
    key not trusted yet shows its fingerprint and Trust this host key,
    which saves it as the target's host_key, its other fields as stored,
    the form following; one that stops at another key than the one
    trusted shows both, in red, and no button; Maintenance shown again
    takes either away."""
    backups_cleaned()
    name = f"Nas {case.width} {case.lang}"
    target = sftp_target(name)
    uuid, key = target["uuid"], target["public_key"]
    assert key.startswith("ssh-ed25519 AAAA"), target
    answers = []
    route = safe_route(page, f"**/api/v1/server-backup-targets/{uuid}/test",
                       lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(answers[-1])))
    try:
        show_view(page, "maint")
        page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator("#sb-target-add").click()
        assert wait_until(page, "[...document.querySelectorAll('#sb-target-new-kind option')].some((o) => o.value === 'sftp')", 5), "the server offers sftp"
        page.select_option("#sb-target-new-kind", "sftp")
        assert page.locator("#sb-target-new-kind-note").inner_text() == page_text(page, "serverbackup.kindNote.sftp"), "the kind's note"
        assert "sb-target-new-kind-note" in (page.locator("#sb-target-new-kind").get_attribute("aria-describedby") or ""), "describing the choice"
        assert page.locator("#sb-target-new-secret").count() == 0, "no secret: the server makes its key"
        page.select_option("#sb-target-new-kind", "local")
        assert page.locator("#sb-target-new-kind-note").count() == 0, "a kind without a note has none"
        page.locator("#sb-target-new .form-cancel").click()

        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        panel.wait_for(timeout=scaled_ms(10))
        panel.locator(":scope > summary").click()
        line = panel.locator(f"#sb-target-{uuid}-public-key")
        assert line.inner_text() == key, "the key line the server made"
        assert line.get_attribute("aria-label") == page_text(page, "serverbackup.target.copyPublicKey", name=name), "named by what it copies"
        assert panel.locator(".sb-public-key-hint").inner_text() == page_text(page, "serverbackup.target.publicKeyHint"), "and where it goes"
        page.evaluate("navigator.clipboard.writeText('')")
        panel.locator(".sb-public-key .copy-icon").click()
        assert wait_until(page, f"navigator.clipboard.readText().then((t) => t === {key!r})", 3), "the line copies"

        answers.append({"ok": False, "error": "the host's key is not confirmed", "host_key": HOST_KEY})
        choose_dots(panel, ".sb-target-test", own=True)
        host = panel.locator(f"#sb-target-{uuid}-host")
        host.wait_for(timeout=scaled_ms(10))
        assert host.get_attribute("data-state") == "new", "a key to trust"
        assert host.locator(".sb-host-key-shown").inner_text() == HOST_KEY, "with its fingerprint"
        assert host.locator(".warn-text").inner_text().strip() == page_text(page, "serverbackup.target.hostKeyNew")
        named_buttons(page, "a host's key to trust")
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        host.locator(".sb-host-key-trust").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.hostKeyTrusted", name=name)), "it says so"
        assert host.count() == 0, "trusted: the host's key goes from the panel"
        assert has_focus(page, f".sb-target[data-uuid='{uuid}'] > summary details.dots > summary", 3), "the focus on ⋯, whose Test stays on offer"
        now = target_now(uuid)
        assert now["config"] == dict(target["config"], host_key=HOST_KEY), f"host_key set, the rest as stored: {now['config']}"
        assert now["public_key"] == key, "its own key stays"
        assert wait_until(page, f"document.querySelector('#sb-target-{uuid}-field-host_key').value === {HOST_KEY!r}", 5), "the form follows"

        answers.append({"ok": False, "error": "the host's key is not the one confirmed: refused", "host_key": OTHER_KEY, "pinned_host_key": HOST_KEY})
        choose_dots(panel, ".sb-target-test", own=True)
        host.wait_for(timeout=scaled_ms(10))
        assert host.get_attribute("data-state") == "changed", "a changed key"
        assert host.locator(".sb-host-key-pinned").inner_text() == HOST_KEY and host.locator(".sb-host-key-shown").inner_text() == OTHER_KEY, \
            "both fingerprints"
        assert host.locator(".sb-host-key-bad").inner_text().strip() == page_text(page, "serverbackup.target.hostKeyChanged")
        assert host.locator("button").count() == 0, "and no button"
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        maintenance_shown(page)
        assert panel.locator(f"#sb-target-{uuid}-host").count() == 0, "Maintenance shown again: gone"
    finally:
        page.unroute(f"**/api/v1/server-backup-targets/{uuid}/test", route)
        backups_cleaned()
    show_view(page, "tiles")


def test_host_key_follows_its_host(page, case):
    """The host's key a test met belongs to the host and port tested: a
    change to another field, not saved, keeps the key trusted in the form,
    so that its Save keeps the pin, and keeps Test off, the focus going to
    Save (v1.1, D27-A); a save of another host takes the key
    away, as does a target read again that names another host (changed
    through the API, read at the stream's resync), so that no Trust pins
    one host's key to another."""
    backups_cleaned()
    name = f"Moved {case.width} {case.lang}"
    target = sftp_target(name)
    uuid = target["uuid"]
    route = safe_route(page, f"**/api/v1/server-backup-targets/{uuid}/test",
                       lambda r: r.fulfill(status=200, content_type="application/json",
                                           body=json.dumps({"ok": False, "error": "the host's key is not confirmed", "host_key": HOST_KEY})))
    puts = []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/" + uuid) else None)
    try:
        show_view(page, "maint")
        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        panel.wait_for(timeout=scaled_ms(10))
        panel.locator(":scope > summary").click()
        host = panel.locator(f"#sb-target-{uuid}-host")

        def field(key):
            """A field of the target's form."""
            return panel.locator(f"#sb-target-{uuid}-field-{key}")

        choose_dots(panel, ".sb-target-test", own=True)
        host.wait_for(timeout=scaled_ms(10))
        field("path").fill("elsewhere")
        host.locator(".sb-host-key-trust").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.hostKeyTrusted", name=name)), "trusted"
        assert target_now(uuid)["config"]["host_key"] == HOST_KEY, "pinned"
        assert field("host_key").input_value() == HOST_KEY and field("path").input_value() == "elsewhere", "the form keeps the pin beside its change"
        assert panel.locator(".sb-target-test").is_disabled(), "Test off: it reaches the target as saved"
        assert page.evaluate("document.activeElement.type === 'submit'"), "the focus on Save, which the change waits for"
        panel.locator("button[type=submit]").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved"
        assert puts[-1]["config"]["host_key"] == HOST_KEY and puts[-1]["config"]["path"] == "elsewhere", f"the pin sent with the change: {puts[-1]}"
        assert target_now(uuid)["config"]["host_key"] == HOST_KEY, "still pinned"

        choose_dots(panel, ".sb-target-test", own=True)
        host.wait_for(timeout=scaled_ms(10))
        field("host").fill("127.0.0.2")
        assert host.count() == 1, "not saved yet: the key still the stored host's"
        panel.locator("button[type=submit]").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "another host saved"
        assert host.count() == 0, "its key goes: it was the other host's"

        choose_dots(panel, ".sb-target-test", own=True)
        host.wait_for(timeout=scaled_ms(10))
        api_call("PUT", f"{BACKUP_TARGETS_API}/{uuid}", {"config": dict(target_now(uuid)["config"], host="127.0.0.3")})
        page.evaluate("window.MassimoParts.serverEvent({kind: 'resync'})")
        assert wait_until(page, f"document.querySelector('#sb-target-{uuid}-field-host')?.value === '127.0.0.3'", 10), "read again"
        assert host.count() == 0, "a target read again with another host: its key goes"
    finally:
        page.unroute(f"**/api/v1/server-backup-targets/{uuid}/test", route)
        backups_cleaned()
    show_view(page, "tiles")


def test_secret_asked_again_and_http_warned(page, case):
    """A WebDAV target's password (Block 6, v1.1 D26-A): kept while only
    the target's name changes; asked for again as soon as its URL names
    another scheme, host or port, the field required and a note under it
    naming the URL and saying why, since the server takes a change to
    where the password goes only with it, so that Save sends nothing
    without it; with it, both are saved, and the URL back as it was asks
    no more, nor does another folder on the same server or another user.
    Plain http in the URL is warned of (Block 4's warn), in the new
    target's form as under the target's own field."""
    backups_cleaned()
    name = f"Dav {case.width} {case.lang}"
    target = api_call("POST", BACKUP_TARGETS_API, {"name": name, "kind": "webdav", "config": {"url": "http://127.0.0.1:1/dav", "user": "backup"},
                                        "secret": "first", "retention": BACKUPS_KEEP})["target"]
    uuid = target["uuid"]
    puts = []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/" + uuid) else None)
    try:
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator("#sb-target-add").click()
        assert wait_until(page, "[...document.querySelectorAll('#sb-target-new-kind option')].some((o) => o.value === 'webdav')", 5), "the server offers webdav"
        page.select_option("#sb-target-new-kind", "webdav")
        url = page.locator("#sb-target-new-field-url")
        url.fill("http://nas.example/remote.php/dav/files/backup/")
        note = page.locator("#sb-target-new-field-url-warn")
        note.wait_for()
        assert note.inner_text().strip() == page_text(page, "serverbackup.warn.webdav.url"), "plain http warned of, in WebDAV's own words"
        url.fill("https://nas.example/remote.php/dav/files/backup/")
        assert wait_until(page, "!document.querySelector('#sb-target-new-field-url-warn')", 5), "https: no note"
        page.locator("#sb-target-new .form-cancel").click()

        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        panel.wait_for(timeout=scaled_ms(10))
        panel.locator(":scope > summary").click()
        own = panel.locator(f"#sb-target-{uuid}-field-url")
        assert panel.locator(f"#sb-target-{uuid}-field-url-warn").inner_text().strip() == page_text(page, "serverbackup.warn.webdav.url"), \
            "the stored URL warned of too"
        secret = panel.locator(f"#sb-target-{uuid}-secret")
        again = panel.locator(f"#sb-target-{uuid}-secret-again")
        save = panel.locator("button[type=submit]")
        assert not secret.evaluate("(i) => i.required") and again.count() == 0, "kept: not asked for"
        panel.locator(f"#sb-target-{uuid}-name").fill(name + " 2")
        assert again.count() == 0 and not secret.evaluate("(i) => i.required"), "another field than the kind's asks for nothing"
        panel.locator(f"#sb-target-{uuid}-name").fill(name)

        own.fill("https://127.0.0.1:1/dav")
        again.wait_for()
        assert again.inner_text().strip() == page_text(page, "serverbackup.target.secretAgain", fields=page_text(page, "serverbackup.field.webdav.url")), \
            "asked for again, naming the URL and saying why"
        assert secret.evaluate("(i) => i.required") and secret.input_value() == "", "required, and empty"
        assert f"sb-target-{uuid}-secret-again" in (secret.get_attribute("aria-describedby") or "").split(), "the note describes it"
        named_buttons(page, "a target's form asking for its secret again")
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        save.click()
        assert secret.evaluate("(i) => i.validity.valueMissing"), "Save stops at it"
        answered(page)
        assert not puts, f"nothing sent without it: {puts}"
        secret.fill("second")
        save.click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved with it"
        assert puts and puts[-1].get("secret") == "second" and puts[-1]["config"]["url"] == "https://127.0.0.1:1/dav", f"both sent: {puts}"
        now = target_now(uuid)
        assert now["config"]["url"] == "https://127.0.0.1:1/dav" and now["has_secret"], now
        assert wait_until(page, f"!document.querySelector('#sb-target-{uuid}-secret-again')", 5), "saved: asked for no more"

        own.fill("http://127.0.0.1:2/dav")
        again.wait_for()
        own.fill("https://127.0.0.1:1/dav")
        assert wait_until(page, f"!document.querySelector('#sb-target-{uuid}-secret-again')", 5), "the URL back as stored: not asked for"
        assert not secret.evaluate("(i) => i.required")
        own.fill("127.0.0.1:1/other/folder")
        panel.locator(f"#sb-target-{uuid}-field-user").fill("someone")
        answered(page)
        assert again.count() == 0 and not secret.evaluate("(i) => i.required"), "another folder on the same server, another user: kept"
        save.click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved without it"
        assert "secret" not in puts[-1] and puts[-1]["config"]["url"] == "127.0.0.1:1/other/folder", f"the change alone: {puts[-1]}"
        now = target_now(uuid)
        assert now["config"]["user"] == "someone" and now["has_secret"], f"the password kept: {now}"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


def test_secret_asked_where_the_server_reads_another_place(page, case, watch):
    """Where this browser reads a host as the stored one but the server
    does not (127.1 is 127.0.0.1 to the browser, another host to the
    server, as an IDN and its punycode are), Save is refused for want of
    the password (backup_target_secret_again) and the form asks for it
    all the same, naming the URL, until a save with it goes through. An
    SMB user given as user@domain names another domain: the password is
    asked for, naming the user."""
    backups_cleaned()
    name = f"Odd {case.width} {case.lang}"
    target = api_call("POST", BACKUP_TARGETS_API, {"name": name, "kind": "webdav", "config": {"url": "https://127.0.0.1:1/dav", "user": "backup"},
                                        "secret": "first", "retention": BACKUPS_KEEP})["target"]
    share = api_call("POST", BACKUP_TARGETS_API, {"name": "Share " + name, "kind": "smb", "config": {"host": "127.0.0.1", "port": "1", "share": "backups",
                                       "user": "massimo"}, "secret": "first", "retention": BACKUPS_KEEP})["target"]
    uuid = target["uuid"]
    watch.expected.append(("/api/v1/server-backup-targets/" + uuid, 400))
    try:
        show_view(page, "maint")
        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        panel.wait_for(timeout=scaled_ms(10))
        panel.locator(":scope > summary").click()
        secret = panel.locator(f"#sb-target-{uuid}-secret")
        again = panel.locator(f"#sb-target-{uuid}-secret-again")
        panel.locator(f"#sb-target-{uuid}-field-url").fill("https://127.1:1/dav")
        answered(page)
        assert again.count() == 0, "the same host to this browser: not asked for"
        panel.locator("button[type=submit]").click()
        again.wait_for(timeout=scaled_ms(10))
        assert again.inner_text().strip() == page_text(page, "serverbackup.target.secretAgain", fields=page_text(page, "serverbackup.field.webdav.url")), \
            "refused by the server: asked for, naming the URL"
        assert secret.evaluate("(i) => i.required"), "required"
        assert target_now(uuid)["config"]["url"] == "https://127.0.0.1:1/dav", "nothing saved"
        secret.fill("second")
        panel.locator("button[type=submit]").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved with it"
        assert target_now(uuid)["config"]["url"] == "https://127.1:1/dav"
        assert wait_until(page, f"!document.querySelector('#sb-target-{uuid}-secret-again')", 5), "asked for no more"

        smb = page.locator(f".sb-target[data-uuid='{share['uuid']}']")
        smb.locator(":scope > summary").click()
        smb.locator(f"#sb-target-{share['uuid']}-field-user").fill("massimo@other.example")
        note = smb.locator(f"#sb-target-{share['uuid']}-secret-again")
        note.wait_for()
        assert note.inner_text().strip() == page_text(page, "serverbackup.target.secretAgain", fields=page_text(page, "serverbackup.field.smb.user")), \
            "user@domain names another domain"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


def test_nextcloud_form_tests_what_is_saved(page, case, watch):
    """A Nextcloud target added through the form (v1.1, Block 12): the
    kind's note, its fields with their hints, the folder's default; a
    server's address that is a folder's path alone refused with an
    example, as the owner met it; one where nothing answers added, its
    read failing, which the line under the targets says until a test of
    it goes well (stubbed: no Nextcloud runs here). Its head shows active,
    named by the switch's new words. A change keeps Test off, Save first
    beside it and describing it, another folder asking for no password;
    saved, Test is on again. The switch off and saved shows off in place
    of active."""
    watch.expected.append(("/api/v1/server-backup-targets", 400))
    backups_cleaned()
    name = f"Cloud {case.width} {case.lang}"
    route = safe_route(page, "**/api/v1/server-backup-targets/*/test",
                       lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps({"ok": True})))
    try:
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator("#sb-target-add").click()
        assert wait_until(page, "[...document.querySelectorAll('#sb-target-new-kind option')].some((o) => o.value === 'nextcloud')", 5), "the server offers nextcloud"
        page.select_option("#sb-target-new-kind", "nextcloud")
        assert page.locator("#sb-target-new-kind-note").inner_text() == page_text(page, "serverbackup.kindNote.nextcloud"), "the kind's note"
        for key in ("server", "user", "folder"):
            assert page.locator(f".field:has(#sb-target-new-field-{key}) .field-hint").inner_text() == page_text(page, f"serverbackup.hint.nextcloud.{key}"), key
        assert page.locator("#sb-target-new-field-folder").get_attribute("placeholder") == "Massimo", "the folder's default"
        assert page.locator("label[for=sb-target-new-secret]").inner_text() == page_text(page, "serverbackup.field.nextcloud.password"), "an app password"
        page.fill("#sb-target-new-name", name)
        page.fill("#sb-target-new-field-server", "/remote.php/dav/files/anna/Backups")
        page.fill("#sb-target-new-field-user", "anna")
        page.fill("#sb-target-new-secret", "app-password")
        page.fill("#sb-target-new-keep-last", str(BACKUPS_KEEP["last"]))
        named_buttons(page, "the new Nextcloud target's form")
        with page.expect_response(lambda r: r.url.endswith("/api/v1/server-backup-targets") and r.request.method == "POST") as refused:
            page.locator("#sb-target-new button[type=submit]").click()
        answer = refused.value.json()
        line = page.locator("#sb-targets-msg")
        assert wait_until(page, "document.querySelector('#sb-targets-msg').classList.contains('bad')", 10), "a folder's path alone: refused"
        said = page.evaluate("(a) => t('serverbackup.target.failed', {error: refusalText(a, '', '')})", answer)
        assert refused.value.status == 400 and line.inner_text() == said, f"the server's refusal, its example among it: {line.inner_text()} {answer}"
        assert not [tg for tg in api_call("GET", BACKUP_TARGETS_API) if tg["name"] == name], "and not added"

        page.fill("#sb-target-new-field-server", "https://127.0.0.1:1")
        page.locator("#sb-target-new button[type=submit]").click()
        assert wait_until(page, "!document.querySelector('#sb-target-new form')", 10), "added"
        target = next(tg for tg in api_call("GET", BACKUP_TARGETS_API) if tg["name"] == name)
        uuid = target["uuid"]
        assert target["kind"] == "nextcloud" and target["config"] == {"server": "https://127.0.0.1:1", "user": "anna", "folder": "Massimo"}, target
        assert wait_until(page, "document.querySelector('#sb-targets-msg').classList.contains('bad')", 10), "its read failed"
        assert line.inner_text().startswith(page_text(page, "serverbackup.target.scanFailed", name=name, error="")), line.inner_text()

        panel = page.locator(f".sb-target[data-uuid='{uuid}']")
        assert panel.get_attribute("open") is not None, "its panel open"
        badge = panel.locator(":scope > summary .sb-target-active")
        assert badge.inner_text() == page_text(page, "serverbackup.target.active"), "active"
        assert badge.get_attribute("title") == page_text(page, "serverbackup.target.enabled"), "named by the switch's words"
        switch = panel.locator("label.switch:has(input[name=enabled])")
        assert switch.locator(".switch-label").inner_text() == page_text(page, "serverbackup.target.enabled")
        test = panel.locator(".sb-target-test")
        first = panel.locator(f"#sb-target-{uuid}-save-first")
        assert test.is_enabled() and first.count() == 0, "nothing changed: Test on"
        choose_dots(panel, ".sb-target-test", own=True)
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.works", name=name)), "it works"
        assert wait_until(page, "document.querySelector('#sb-targets-msg').classList.contains('hidden')", 5), "the old failure gone"

        panel.locator(f"#sb-target-{uuid}-field-folder").fill("Backups")
        first.wait_for()
        assert test.is_disabled() and first.inner_text() == page_text(page, "serverbackup.target.saveFirst"), "changed: Test off, Save first"
        assert test.get_attribute("aria-describedby") == f"sb-target-{uuid}-save-first", "which describes it"
        assert panel.locator(f"#sb-target-{uuid}-secret-again").count() == 0, "another folder: the password kept"
        named_buttons(page, "a target's form with changes")
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        panel.locator("button[type=submit]").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved"
        now = target_now(uuid)
        assert now["config"]["folder"] == "Backups" and now["has_secret"], now
        assert wait_until(page, f"!document.querySelector('#sb-target-{uuid}-save-first')", 5) and test.is_enabled(), "saved: Test on"

        # a secret typed and cleared again leaves nothing to save: Test and its line "Save first" follow the same check
        secret = panel.locator(f"#sb-target-{uuid}-secret")
        secret.fill("typed")
        first.wait_for()
        assert test.is_disabled() and test.get_attribute("aria-describedby") == f"sb-target-{uuid}-save-first", "a secret typed: Test off, Save first describes it"
        secret.fill("")
        assert wait_until(page, f"!document.querySelector('#sb-target-{uuid}-save-first')", 5), "the secret cleared: no line"
        assert test.is_enabled() and test.get_attribute("aria-describedby") is None, "Test on, describing nothing"

        switch.click()
        assert wait_until(page, f"document.querySelector(\".sb-target[data-uuid='{uuid}'] .sb-target-test\").disabled", 5), "the switch changed: Test off"
        panel.locator("button[type=submit]").click()
        assert msg_is(page, uuid, page_text(page, "serverbackup.target.saved", name=name)), "saved off"
        assert wait_until(page, f"!document.querySelector(\".sb-target[data-uuid='{uuid}'] > summary .sb-target-active\")", 5), "active no more"
        assert panel.locator(":scope > summary .flag.mode").inner_text() == page_text(page, "serverbackup.target.off"), "off"
    finally:
        page.unroute("**/api/v1/server-backup-targets/*/test", route)
        backups_cleaned()
    show_view(page, "tiles")


def test_backup_without_copy_deleted(page, case):
    """A backup no target holds a copy of (Block 4): its file taken from
    its target's directory and a check marking its copy missing, its fold
    offers Delete, which asks first, Cancel keeping it; Yes takes it from
    the list and from the server, saying so under Back up now. A backup
    with a copy there offers none."""
    backups_cleaned()
    backup_key_made()
    where = data_path(f"sb-gone-{case.width}-{case.lang}")
    # the last 50 kept (BACKUPS_KEEP), so that neither the second backup nor the
    # night's run of the schedule meanwhile prunes anything of the first
    target = api_call("POST", BACKUP_TARGETS_API, {"name": "Gone", "kind": "local", "config": {"path": where}, "retention": BACKUPS_KEEP})["target"]
    gone = api_call("POST", BACKUPS_API, {"label": "gone"})["backup"]
    kept = api_call("POST", BACKUPS_API, {"label": "kept"})["backup"]
    copy = next(c for c in gone["copies"] if c["target"] == target["uuid"])
    os.remove(os.path.join(where, copy["path"]))
    api_call("POST", f"{BACKUPS_API}/{gone['uuid']}/check")
    states = [c["state"] for b in api_call("GET", BACKUPS_API)["backups"] if b["uuid"] == gone["uuid"] for c in b["copies"]]
    assert states == ["missing"], f"its copy missing: {states}"
    try:
        show_view(page, "maint")
        fold = page.locator(f".sb-backup[data-uuid='{gone['uuid']}']")
        fold.wait_for(timeout=scaled_ms(10))
        fold.locator(":scope > summary").click()
        other = page.locator(f".sb-backup[data-uuid='{kept['uuid']}']")
        other.locator(":scope > summary").click()
        assert other.locator(".sb-backup-delete").count() == 0, "a backup with a copy there: no Delete"
        menu = fold.locator(":scope > summary .sb-backup-menu-sum")
        delete = fold.locator(".sb-backup-delete")
        menu.click()
        assert fold.get_attribute("open") is not None, "its menu ⋯ opened, the fold stays open"
        assert delete.inner_text() == page_text(page, "action.delete"), "Delete, in its menu"
        named_buttons(page, "a backup no target holds")
        delete.click()
        when = fold.locator(":scope > summary .panel-name").inner_text()
        assert fold.locator(".confirm-text").inner_text() == page_text(page, "serverbackup.deleteBackupAsk", when=when), "it asks first"
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on its action"
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        fold.locator(".confirm-no").click()
        assert gone["uuid"] in backup_ids(), "Cancel keeps it"
        assert page.evaluate("document.activeElement.classList.contains('sb-backup-menu-sum')"), "the focus back on the menu ⋯ that asked"
        menu.click()
        delete.click()
        fold.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".sb-backup[data-uuid='{gone['uuid']}']\")", 10), "gone from the list"
        assert gone["uuid"] not in backup_ids() and kept["uuid"] in backup_ids(), "and from the server, the other kept"
        assert page.locator("#sb-msg").inner_text() == page_text(page, "serverbackup.deletedLast", when=when), "it says so"
        assert wait_until(page, f"document.activeElement === document.querySelector(\".sb-backup[data-uuid='{kept['uuid']}'] > summary > details.dots > summary\")", 5), \
            "the focus on the ⋯ of the backup before it, the list's last (Fold's leaveTo)"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


# A failed backup the schedule made, which the list's answer is given: one made by hand that fails is not kept.
FAILED = {"uuid": "01a21e2c-0000-7000-8000-0000000000f1", "time": "2026-11-27T02:30:00Z", "trigger": "scheduled", "state": "failed",
          "error": "serverbackup: no target took the backup", "tries": 3, "copies": []}


def test_failed_backup_offers_delete(page, case, watch):
    """A failed backup the schedule made (added to the list's answer) offers
    Retry and Delete; Delete asks, and where the server refuses (the
    backup is not one it has: 404, on purpose) the question stays and the
    backup's line says why."""
    watch.expected.append((FAILED["uuid"], 404))
    backups_cleaned()

    def with_failed(route):
        if route.request.method != "GET":
            route.fallback()
            return
        answer = route.fetch()
        body = answer.json()
        body["backups"] = [FAILED] + (body.get("backups") or [])
        route.fulfill(response=answer, body=json.dumps(body))

    handler = safe_route(page, "**/api/v1/server-backups", with_failed)
    try:
        show_view(page, "maint")
        fold = page.locator(f".sb-backup[data-uuid='{FAILED['uuid']}']")
        fold.wait_for(timeout=scaled_ms(10))
        fold.locator(":scope > summary").click()
        assert fold.locator(".sb-retry").count() == 1 and fold.locator(".sb-backup-delete").count() == 1, "Retry and Delete"
        fold.locator(":scope > summary .sb-backup-menu-sum").click()
        fold.locator(".sb-backup-delete").click()
        fold.locator(".confirm-yes").click()
        line = f".sb-backup[data-uuid='{FAILED['uuid']}'] .sb-backup-msg"
        assert wait_until(page, f"document.querySelector(\"{line}\")?.classList.contains('bad')", 10), "refused, under the backup"
        assert page.locator(line).inner_text().startswith(page_text(page, "serverbackup.failedAction", error="")), page.locator(line).inner_text()
        assert fold.locator(".confirm-box").count() == 1, "the question stays"
        fold.locator(".confirm-no").click()
    finally:
        page.unroute("**/api/v1/server-backups", handler)
        backups_cleaned()
    show_view(page, "tiles")
