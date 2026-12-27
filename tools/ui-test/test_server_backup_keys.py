# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance → Server backups, the keys' labels and kinds (AP
ServerBackup, Block 14), against the server run.sh starts: a key's label
changed in its row, Save off until it differs, an empty one naming the
key by its fingerprint; a key made, a label saved and a key removed
whose read of the keys fails after them; Make a key with the kind the box's keys no
longer take off, the choice's line saying why, and both on again once
no key is set; an ssh-ed25519 line pasted without a label named by its
comment, the fingerprint in it left out. As test_server_backups.py,
each test starts from nothing and takes away what it made (backups_cleaned)."""
import pytest

from conftest import api_call, backup_key_made, backups_cleaned
from helpers import (assert_saved_but_not_read, choose_dots, frames, hold, named_buttons, refuse_the_read, scaled_ms, show_view, unhold, wait_held, wait_until,
                     BACKUPS_CARD, BACKUPS_KEEP, BACKUP_KEYS_API, BACKUP_TARGETS_API, maintenance_shown, page_text)


def ssh_line(case):
    """An ssh-ed25519 public line without a comment: the key the server
    makes for an SFTP target (its host a loopback port where nothing
    listens), the target removed again."""
    config = {"host": "127.0.0.1", "port": "1", "user": "backup", "path": "massimo"}
    target = api_call("POST", BACKUP_TARGETS_API, {"name": f"Keys {case.width} {case.lang}", "kind": "sftp", "config": config, "retention": BACKUPS_KEEP})["target"]
    api_call("DELETE", f"{BACKUP_TARGETS_API}/{target['uuid']}")
    return " ".join(target["public_key"].split()[:2])


def keys_msg_is(page, want):
    """Whether the line under the keys says want, within 10 s."""
    return wait_until(page, f"document.querySelector('#sb-keys-msg')?.textContent === {want!r}", 10)


def test_key_label_changed_in_place(page, case, watch):
    """A key's label in its row: the stored one, Save off until the field
    differs; saved, the row is named anew and Save is off again; emptied
    and saved, the key has no label and the row names it by its
    fingerprint. Its length is counted in characters, as the server
    counts it: 100 emoji, 200 of the browser's units, are taken, emoji
    joined by the zero-width joiner too, and 101 characters are refused
    with the limit, on purpose (a 400)."""
    backups_cleaned()
    backup_key_made()
    try:
        key = api_call("GET", BACKUP_KEYS_API)[0]
        uuid = key["uuid"]
        watch.expected.append((f"/server-backup-keys/{uuid}", 400))
        show_view(page, "maint")
        row = page.locator(f".sb-key[data-uuid='{uuid}']")
        row.wait_for(timeout=scaled_ms(10))
        row.scroll_into_view_if_needed()
        field = page.locator(f"#sb-key-{uuid}-label")
        save = row.locator(".sb-key-label-form button[type=submit]")
        assert field.input_value() == "test", "the label stored"
        assert save.is_disabled(), "Save off while the label is as stored"
        field.fill("desk")
        assert save.is_enabled(), "Save on once it differs"
        save.click()
        assert keys_msg_is(page, page_text(page, "serverbackup.key.labelSaved", name="desk")), page.locator("#sb-keys-msg").inner_text()
        assert api_call("GET", BACKUP_KEYS_API)[0]["label"] == "desk", "saved"
        assert wait_until(page, f"document.querySelector(\".sb-key[data-uuid='{uuid}'] .panel-name\")?.textContent === 'desk'", 5), \
            "the row named anew"
        assert field.input_value() == "desk" and save.is_disabled(), "the field as stored, Save off again"
        named_buttons(page, "a key's label")

        field.fill("")
        save.click()
        fingerprint = key["fingerprint"]
        assert keys_msg_is(page, page_text(page, "serverbackup.key.labelSaved", name=fingerprint)), page.locator("#sb-keys-msg").inner_text()
        assert api_call("GET", BACKUP_KEYS_API)[0]["label"] == "", "no label"
        assert wait_until(page, f"document.querySelector(\".sb-key[data-uuid='{uuid}'] .panel-name\")?.textContent === {fingerprint!r}", 5), \
            "named by its fingerprint"
        assert field.get_attribute("placeholder") == fingerprint, "the field names it so too"

        # built from their numbers, so that no line of the file holds an invisible character
        for label in (chr(0x1F600) * 100, chr(0x1F469) + chr(0x200D) + chr(0x1F4BB) + " Laptop"):
            field.fill(label)
            save.click()
            assert wait_until(page, f"document.querySelector(\".sb-key[data-uuid='{uuid}'] .panel-name\")?.textContent === {label!r}", 10), \
                page.locator("#sb-keys-msg").inner_text()
            assert api_call("GET", BACKUP_KEYS_API)[0]["label"] == label, "taken as the server counts it"
        field.fill("x" * 101)
        save.click()
        refused = page_text(page, "serverbackup.key.refused", error=page_text(page, "err.server_backup_key_label_bad", max=100))
        assert keys_msg_is(page, refused), page.locator("#sb-keys-msg").inner_text()
        assert field.input_value() == "x" * 101, "the draft kept"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


# The read of the keys, and what a refused one answers.
KEYS_READ, KEYS_URL = "**/api/v1/server-backup-keys", "/api/v1/server-backup-keys"
UNREAD = "the keys are not to be read now"


def key_row(page):
    """The one key the server has, and its row, Maintenance shown."""
    key = api_call("GET", BACKUP_KEYS_API)[0]
    show_view(page, "maint")
    row = page.locator(f".sb-key[data-uuid='{key['uuid']}']")
    row.wait_for(timeout=scaled_ms(10))
    row.scroll_into_view_if_needed()
    return key["uuid"], row


@pytest.mark.fresh_session
def test_a_key_made_shows_its_secret_though_the_read_after_it_fails(page, case, watch):
    """A key made and the read of the keys that follows refused (503): the
    key has its row all the same, with its secret part, which the server
    gives once. Its last six characters typed confirm it, and with that
    read refused too the row asks no more and the secret part goes. The
    page holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked."""
    backups_cleaned()
    try:
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        page.locator(".sb-keys-none").wait_for(timeout=scaled_ms(10))
        page.locator("#sb-key-add").click()
        page.fill("#sb-key-label", "made")
        refused = refuse_the_read(page, watch, KEYS_READ, KEYS_URL, UNREAD)
        page.locator("#sb-key-new button[type=submit]").click()
        assert wait_held(page, refused), "the keys are read again after the key"
        assert_saved_but_not_read(page, "sb-keys-msg", page_text(page, "serverbackup.key.madeSaid", label="made"), UNREAD)
        key = api_call("GET", BACKUP_KEYS_API)[0]
        row = page.locator(f".sb-key[data-uuid='{key['uuid']}']")
        assert row.count() == 1 and page.locator(".sb-key").count() == 1, "one row, the key made"
        secret = row.locator(".sb-identity").inner_text().strip()
        row.locator(f"#sb-key-{key['uuid']}-six").fill(secret[-6:])
        del refused[:]
        row.locator(".sb-key-confirm-btn").click()
        assert wait_held(page, refused), "the keys are read again after the confirmation"
        assert_saved_but_not_read(page, "sb-keys-msg", page_text(page, "serverbackup.key.confirmed", label="made"), UNREAD)
        assert row.locator(".sb-key-confirm").count() == 0 and row.locator(".sb-key-pending").count() == 0, "a key, asking no more"
        assert row.locator(".sb-identity").count() == 0, "its secret part gone"
    finally:
        page.unroute(KEYS_READ)
        backups_cleaned()
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_an_older_read_does_not_take_a_made_key_away(page, case):
    """The read of the keys that Maintenance's showing sends held, a key
    made meanwhile and read: the first read's answer, from before the key,
    is dropped, and the row and its secret part stay. The page holds a
    session of the owner's, its password just entered (fresh_session)."""
    backups_cleaned()
    held = []
    try:
        show_view(page, "tiles")
        hold(page, KEYS_READ, "GET", held, [])
        show_view(page, "maint")
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        assert wait_held(page, held), "the keys are read as Maintenance is shown"
        page.locator("#sb-key-add").click()
        page.fill("#sb-key-label", "made")
        page.locator("#sb-key-new button[type=submit]").click()
        assert wait_held(page, held, n=2), "and again after the key"
        held[1].continue_()
        assert keys_msg_is(page, page_text(page, "serverbackup.key.madeSaid", label="made"))
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith(KEYS_URL)):
            held[0].fulfill(status=200, content_type="application/json", body="[]")
        frames(page)
        assert page.locator(".sb-key").count() == 1 and page.locator(".sb-identity").is_visible(), "the key and its secret part stay"
    finally:
        unhold(page, KEYS_READ, held)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_key_label_saved_stays_though_the_read_after_it_fails(page, case, watch):
    """A key's label saved and the read of the keys that follows refused
    (503): the row and the field have the new label, Save off, and the line
    says saved and why the list cannot be loaded."""
    backups_cleaned()
    backup_key_made()
    try:
        uuid, row = key_row(page)
        field = page.locator(f"#sb-key-{uuid}-label")
        save = row.locator(".sb-key-label-form button[type=submit]")
        field.fill("desk")
        refused = refuse_the_read(page, watch, KEYS_READ, KEYS_URL, UNREAD)
        save.click()
        assert wait_held(page, refused), "the keys are read again after the save"
        assert_saved_but_not_read(page, "sb-keys-msg", page_text(page, "serverbackup.key.labelSaved", name="desk"), UNREAD)
        assert row.locator(".panel-name").inner_text() == "desk", "the row named as saved"
        assert field.input_value() == "desk" and save.is_disabled(), "the field as saved, Save off"
    finally:
        page.unroute(KEYS_READ)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_key_removal_says_that_the_list_is_old(page, case, watch):
    """A key removed and the read of the keys that follows refused (503):
    the row stays with the list not read again, its question closed and the
    focus back on ⋯, and the line says removed and why the list cannot
    be loaded."""
    backups_cleaned()
    backup_key_made()
    try:
        uuid, row = key_row(page)
        choose_dots(row, ".sb-key-remove")
        box = row.locator(".confirm-box")
        box.wait_for()
        refused = refuse_the_read(page, watch, KEYS_READ, KEYS_URL, UNREAD)
        box.locator(".confirm-yes").click()
        assert wait_held(page, refused), "the keys are read again after the removal"
        assert_saved_but_not_read(page, "sb-keys-msg", page_text(page, "serverbackup.key.removed", label="test"), UNREAD)
        assert wait_until(page, f"!document.querySelector(\".sb-key[data-uuid='{uuid}'] .confirm-box\")", 5), "the question is closed"
        assert wait_until(page, "document.activeElement?.classList.contains('sb-key-menu-sum')", 5), "the focus back on ⋯"
        assert api_call("GET", BACKUP_KEYS_API) == [], "the server removed the key"
    finally:
        page.unroute(KEYS_READ)
        backups_cleaned()
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_kind_off_and_ssh_line_named_by_its_comment(page, case):
    """Beside a classic key, Make a post-quantum key is off and the
    choice's line says why, classic chosen; Paste says that a comment
    names an ssh-ed25519 line, and one pasted without a label, an MD5
    fingerprint in its comment, is named by the rest of it. With no key
    set, both kinds are on again, post-quantum first. The page holds a
    session of the owner's, its password just entered (fresh_session),
    so that the key pasted is not asked (AP KeyLife v1.3, Block 10)."""
    backups_cleaned()
    backup_key_made()
    line = ssh_line(case)
    # built here, so that no line of the file holds what reads as a MAC
    md5 = ":".join(["d6"] * 16)
    try:
        show_view(page, "maint")
        page.locator(f"{BACKUPS_CARD} .sb-key").first.wait_for(timeout=scaled_ms(10))
        page.locator("#sb-key-add").click()
        assert page.locator("#sb-key-way").input_value() == "classic", "the kind the keys take"
        assert page.locator("#sb-key-way option[value=pq]").is_disabled(), "post-quantum off beside a classic key"
        assert page.locator("#sb-key-way option[value=classic]").is_enabled(), "classic on"
        why = page_text(page, "serverbackup.key.line.classic") + " " + page_text(page, "serverbackup.key.off.pq")
        assert page.locator("#sb-key-way-line").inner_text() == why, "the choice's line says why"
        assert page_text(page, "serverbackup.key.labelFromComment") not in page.locator("#sb-key-new").inner_text(), "no comment for a key made"
        page.select_option("#sb-key-way", "paste")
        assert page_text(page, "serverbackup.key.labelFromComment") in page.locator("#sb-key-new").inner_text(), "the label's line: the comment names it"
        page.fill("#sb-key-recipient", f"{line} {md5} anna@laptop")
        page.locator("#sb-key-new button[type=submit]").click()
        assert keys_msg_is(page, page_text(page, "serverbackup.key.added", label="anna@laptop")), page.locator("#sb-keys-msg").inner_text()
        added = next(k for k in api_call("GET", BACKUP_KEYS_API) if k["kind"] == "ssh-ed25519")
        assert added["label"] == "anna@laptop", added
        row = page.locator(f".sb-key[data-uuid='{added['uuid']}']")
        row.wait_for(timeout=scaled_ms(10))
        assert row.locator(".panel-name").inner_text() == "anna@laptop", "the row by its comment"
        assert page.locator(f"#sb-key-{added['uuid']}-label").input_value() == "anna@laptop", "its label's field too"

        backups_cleaned()
        maintenance_shown(page)
        page.locator(".sb-keys-none").wait_for(timeout=scaled_ms(10))
        page.locator("#sb-key-add").click()
        assert wait_until(page, "![...document.querySelectorAll('#sb-key-way option')].some((o) => o.disabled)", 5), "both kinds on, no key set"
        assert page.locator("#sb-key-way").input_value() == "pq", "post-quantum first"
        assert page.locator("#sb-key-way-line").inner_text() == page_text(page, "serverbackup.key.line.pq"), "the line without a why"
        page.locator("#sb-key-new .form-cancel").click()
    finally:
        backups_cleaned()
    show_view(page, "tiles")
