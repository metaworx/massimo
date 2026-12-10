# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance → Server backups, the keys' labels and kinds (AP
ServerBackup, Block 14), against the server run.sh starts: a key's label
changed in its row, Save off until it differs, an empty one naming the
key by its fingerprint; Make a key with the kind the box's keys no
longer take off, the choice's line saying why, and both on again once
no key is set; an ssh-ed25519 line pasted without a label named by its
comment, the fingerprint in it left out. As test_server_backups.py,
each test starts from nothing and takes away what it made (backups_cleaned)."""
import pytest

from conftest import api_call, backup_key_made, backups_cleaned
from helpers import (named_buttons, scaled_ms, show_view, wait_until, BACKUPS_CARD, BACKUPS_KEEP, BACKUP_KEYS_API, BACKUP_TARGETS_API,
                     maintenance_shown, page_text)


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
