# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance → Server backups: the owner's restore of a server backup
and its check with the key (AP ServerBackup, Block 5, D6-A, D7-A), in
the dialog a backup's row opens. Against the server run.sh starts, a
backup made of it for a classic key: the key refused when it does not
open the backup, read from a file in the browser, the plan's scopes with
their counts and the fake Cube by its serial, the choice planned and
confirmed, the key cleared as the dialog closes and at a sign-out; the
check with the key and its verdict. With the plan and the restore
stubbed, so that the test server is never restored: a backup of another
box, its identity with the warning and that box still answering, an env
file this server cannot write, off with why, the TLS files; a restore
refused with the rows missing; a restore whose server restarts, followed
until it is back (/healthz stubbed), with its Cube offered to the Cube
restore; a restore asked for the password, answered in the page's
dialog (AP KeyLife v1.3, Block 10); a backup from before the server's
key, what users and sign-in add listed and confirmed by its own button
(the owner's decisions of 2026-12-16). The four cases share the server,
so each test starts from nothing and takes away what it made
(test_server_backups.clean)."""
import json

from conftest import api_call, backups_cleaned
from helpers import (ASK_OPEN, OWNER_PASSWORD, PROOF_HEADER, answer_ask, assert_error_x, close_result, named_buttons, safe_route, scaled_ms, show_view, start_pushed, unhold, wait_held,
                     wait_until, BACKUPS_API, BACKUPS_CARD, BACKUP_KEYS_API, BACKUP_TARGETS_API, data_path, page_text)

DIALOG = "dialog.sb-restore-dialog"
PLAN = "**/api/v1/server-backups/*/restore/plan"
RESTORE = "**/api/v1/server-backups/*/restore"
# The server's refusal of a restore without the password (internal/server,
# codePasswordNeeded; docs/api-v1.md, "The password asked again").
ASKED = {"error": "this needs a fresh sign-in of user owner: sign out and sign in again, or send a password's proof in "
                  "X-Massimo-Password-Proof (way: password)",
         "code": "password_needed", "params": {"user": "owner", "way": "password"}}


def made_backup(case):
    """A classic key made and confirmed, a local target, and a backup of
    the server onto it: the backup's uuid and the key file's text. The
    target keeps the last 50, so that the night's run of the schedule,
    which may come meanwhile (run.sh has the server make up none it
    missed), prunes nothing of the test's: the target's default keeps the
    newest of each day alone."""
    backups_cleaned()
    made = api_call("POST", BACKUP_KEYS_API, {"label": "restore", "make": "classic"})
    api_call("POST", f"{BACKUP_KEYS_API}/{made['key']['uuid']}/confirm", {"last_six": made["identity"][-6:]})
    api_call("POST", BACKUP_TARGETS_API, {"name": "Here", "kind": "local", "config": {"path": data_path(f"sb-restore-{case.width}-{case.lang}")},
                               "retention": {"last": 50}})
    return api_call("POST", BACKUPS_API, {})["backup"]["uuid"], made["key_file"]


def other_key():
    """The key file of a classic key the server no longer has, which opens no backup of it."""
    made = api_call("POST", BACKUP_KEYS_API, {"label": "other", "make": "classic"})
    api_call("DELETE", f"{BACKUP_KEYS_API}/{made['key']['uuid']}")
    return made["key_file"]


def open_dialog(page, uuid, button=".sb-restore"):
    """Maintenance shown, the backup's fold opened and Restore… (or
    another item of its menu ⋯, Block 13) chosen: the dialog."""
    show_view(page, "maint")
    page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
    fold = page.locator(f".sb-backup[data-uuid='{uuid}']")
    fold.wait_for(timeout=scaled_ms(10))
    if fold.get_attribute("open") is None:
        fold.locator(":scope > summary").click()
    fold.locator(":scope > summary .sb-backup-menu-sum").click()
    fold.locator(button).click()
    dialog = page.locator(DIALOG)
    dialog.wait_for(state="visible")
    return dialog


def tick(page, id):
    """A switch of the dialog flipped by its label, as a user does."""
    page.locator(f"{DIALOG} label.switch:has(#{id})").click()


def focused(page):
    """The id, or else the class, of the element that has the focus."""
    return page.evaluate("document.activeElement.id || document.activeElement.className")


def is_open(page):
    """Whether the dialog is open."""
    return page.evaluate(f"!!document.querySelector('{DIALOG}')?.open")


def test_dialog_plans_the_restore(page, case, watch):
    """Restore… opens the dialog, the focus in the key's box and its
    button off without a key; a key that does not open the backup is
    refused with why; the key file read in the browser opens it, and the
    choice shows each scope with its counts, the fake Cube by its serial,
    nothing ticked, users and sign-in off where the server cannot restart
    itself, no identity for a backup of this box; the choice of the
    settings is planned and confirmed, naming what it replaces and the
    backup taken first; Back, then Escape closes the dialog, and the key
    is gone when it opens again, as at a sign-out."""
    watch.expected.append(("/restore/plan", 422))
    # the page's start hands the server its settings by itself, a preference more among the users' rows: before the
    # backup and the plans, so that both plans count the same rows
    assert start_pushed(page), "the page's start has pushed its settings"
    uuid, key_file = made_backup(case)
    wrong = other_key()
    restart = api_call("GET", "api/v1/restart") or {}
    plan = api_call("POST", f"{BACKUPS_API}/{uuid}/restore/plan", {"key_file": key_file})
    try:
        dialog = open_dialog(page, uuid)
        when = page.locator(f".sb-backup[data-uuid='{uuid}'] > summary .panel-name").inner_text()
        assert dialog.locator("h3").inner_text() == page_text(page, "serverbackup.restore.title", when=when), "named by the backup's time"
        assert focused(page) == "sb-restore-key", "the key's box takes the focus"
        assert page.locator("#sb-restore-open").is_disabled(), "no key, nothing to open"
        page.fill("#sb-restore-key", wrong)
        page.locator("#sb-restore-open").click()
        prefix = page_text(page, "serverbackup.restore.openFailed", error="")
        assert wait_until(page, f"document.querySelector('#sb-restore-msg').textContent.startsWith({prefix!r})", 15), \
            page.locator("#sb-restore-msg").inner_text()
        assert page.locator("#sb-restore-msg").inner_text() != prefix, "with the server's reason"

        page.set_input_files("#sb-restore-keyfile-input", files=[{"name": "restore-key.txt", "mimeType": "text/plain", "buffer": key_file.encode()}])
        line = page.locator(".sb-restore-keyfile")
        line.wait_for()
        assert page_text(page, "serverbackup.restore.keyFrom", name="restore-key.txt") in line.inner_text(), "the file named"
        assert page.locator("#sb-restore-key").count() == 0, "its text not shown"
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(15))
        assert "sb-restore-h" in focused(page), "the choice's heading takes the focus"

        counts = {}
        for tb in (plan.get("report") or {}).get("tables") or []:
            c = counts.setdefault(tb["scope"], [0, 0])
            c[0] += tb.get("restored") or 0
            c[1] += (tb.get("removed") or 0) - (tb.get("kept_removed") or 0)
        for s in ("settings", "users", "integrations", "units", "apartments", "history"):
            box = page.locator(f"#sb-restore-scope-{s}")
            assert box.count() == 1 and not box.is_checked(), f"{s}: offered, not ticked"
            got = page.locator(f".sb-restore-scope:has(#sb-restore-scope-{s}) .sb-restore-line").inner_text()
            restored, removed = counts.get(s, [0, 0])
            want = page.evaluate("([k, r, d]) => t(k, {restored: fmtNum(r, 0), removed: fmtNum(d, 0)})", ["serverbackup.restore.count", restored, removed])
            if s == "history":
                # the audit grows with every request meanwhile, the plans' own among them
                assert got.split(" ")[0] == want.split(" ")[0], f"{s}: {got!r}, want {want!r}"
            else:
                assert got == want, f"{s}: {got!r}, want {want!r}"
        order = page.evaluate("[...document.querySelectorAll('.sb-restore-scopes .sb-restore-scope input')].map((i) => i.name)")
        assert order == ["settings", "users", "integrations", "units", "cube:KEQ0000100", "apartments", "history"], f"the scopes in the server's order, the Cubes between: {order}"
        cube = page.locator(".sb-restore-scope:has(#sb-restore-scope-cube-KEQ0000100)")
        assert cube.locator("label.switch").inner_text().strip() == page_text(page, "serverbackup.restore.cube", name="Fake Cube", serial="KEQ0000100")
        assert cube.locator(".sb-restore-line").inner_text() == page_text(page, "serverbackup.restore.cubeLive"), "this server has it"
        if not restart.get("available"):
            assert page.locator("#sb-restore-no-restart").is_visible(), "the server cannot restart itself, and says so"
            assert page.locator("#sb-restore-scope-users").is_disabled(), "users and sign-in off without a restart"
        assert page.locator("#sb-restore-identity").count() == 0, "a backup of this box: no identity to take"
        named_buttons(page, "the restore's choice")
        assert page.locator("#sb-restore-next").is_disabled(), "nothing ticked, nothing to restore"

        tick(page, "sb-restore-scope-settings")
        assert page.locator("#sb-restore-scope-settings").is_checked()
        page.locator("#sb-restore-next").click()
        confirm = page.locator(".sb-restore-confirm")
        confirm.wait_for(timeout=scaled_ms(15))
        assert "sb-restore-h" in focused(page), "the confirmation's heading takes the focus"
        assert confirm.locator(".sb-restore-what li").all_inner_texts() == [page_text(page, "serverbackup.restore.scope.settings")], "what it replaces"
        assert page_text(page, "serverbackup.restore.backupFirst") in confirm.inner_text(), "a backup taken first"
        assert page.evaluate("document.documentElement.scrollWidth") <= case.width, "no horizontal scroll"
        assert dialog.evaluate("(d) => d.scrollWidth <= d.clientWidth"), "nothing wider than the dialog"
        confirm.locator(".form-cancel").click()
        page.locator(".sb-restore-choose").wait_for()
        assert page.locator("#sb-restore-scope-settings").is_checked(), "Back keeps the choice"

        page.keyboard.press("Escape")
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "Escape closes the dialog"
        assert focused(page) != "sb-restore-key"
        open_dialog(page, uuid)
        assert page.locator("#sb-restore-key").input_value() == "" and page.locator(".sb-restore-keyfile").count() == 0, "closed, the key is gone"
        page.fill("#sb-restore-key", key_file)
        page.evaluate("MassimoParts.signedOut()")
        assert wait_until(page, f"!document.querySelector('{DIALOG}')?.open", 5), "a sign-out closes the dialog"
        show_view(page, "tiles")
        open_dialog(page, uuid)
        assert page.locator("#sb-restore-key").input_value() == "", "after a sign-out, the key is gone"
        page.keyboard.press("Escape")
    finally:
        backups_cleaned()
    show_view(page, "tiles")


def test_check_with_the_key(page, case, watch):
    """Check with the key… asks for the key, then gives the check's
    verdict: the backup opens, its store is whole, this box made it, the
    files it holds; a key that does not open it is refused with why."""
    watch.expected.append(("/check-key", 422))
    uuid, key_file = made_backup(case)
    wrong = other_key()
    try:
        dialog = open_dialog(page, uuid, ".sb-check-key")
        when = page.locator(f".sb-backup[data-uuid='{uuid}'] > summary .panel-name").inner_text()
        assert dialog.locator("h3").inner_text() == page_text(page, "serverbackup.checkKey.title", when=when), "named by the backup's time"
        page.fill("#sb-restore-key", wrong)
        page.locator("#sb-restore-open").click()
        prefix = page_text(page, "serverbackup.checkKey.failed", error="")
        assert wait_until(page, f"document.querySelector('#sb-restore-msg').textContent.startsWith({prefix!r})", 15), \
            page.locator("#sb-restore-msg").inner_text()
        page.fill("#sb-restore-key", key_file)
        page.locator("#sb-restore-open").click()
        verdict = page.locator(".sb-check-verdict")
        verdict.wait_for(timeout=scaled_ms(15))
        assert verdict.get_attribute("data-ok") == "true", "the store is whole"
        assert verdict.locator("h4").inner_text() == page_text(page, "serverbackup.checkKey.ok")
        assert "sb-restore-h" in focused(page), "the verdict takes the focus"
        assert page_text(page, "serverbackup.checkKey.thisBox") in verdict.inner_text(), "this box made it"
        assert "massimo.db" in verdict.locator(".sb-check-files").inner_text(), "the files it holds"
        named_buttons(page, "the check's verdict")
        verdict.locator("button.primary").click()
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "Close closes it"
        assert "sb-backup-menu-sum" in focused(page), "the focus back on the menu ⋯ it was chosen from"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


def first_plan(uuid, **over):
    """A plan of every scope as the server answers it, of a backup of
    another box that still answers, of an older schema, with an env file
    this server cannot write and two TLS files it can; over replaces
    fields."""
    plan = {
        "backup": {"uuid": uuid, "time": "2026-11-20T03:30:00Z", "trigger": "scheduled", "label": "", "version": "v0.18.0", "schema": 40},
        "identity": {"this_box": False, "fingerprint": "SHA256:placeholder", "node": "node-of-the-other-box", "answers": True},
        "migrated": True, "scopes": ["settings", "users", "integrations", "units", "cubes", "apartments", "history"], "serials": [],
        "cubes": [{"serial": "KEQ0000100", "name": "Fake Cube", "live": True}, {"serial": "KEQ0000300", "name": "Attic", "live": False}],
        "env": True, "tls": 2, "files": [], "report": {"tables": [{"scope": "users", "table": "users", "restored": 3, "replaced": 1, "removed": 1}]},
        "env_refused": "serverbackup: this server cannot write /etc/massimo/env (permission denied)", "tls_refused": "",
        "restart": {"available": True, "by": "systemd", "blocked": ""}, "refused": "",
    }
    plan.update(over)
    return plan


def stub_plan(page, uuid, sent, **over):
    """The plans answered: every scope's as first_plan, a choice's with
    nothing refused; each body kept in sent."""
    def handle(route):
        body = route.request.post_data_json
        sent.append(body)
        p = first_plan(uuid, **over)
        if body.get("scopes"):
            p["scopes"] = body["scopes"]
        route.fulfill(status=200, content_type="application/json", body=json.dumps(p))
    safe_route(page, PLAN, handle)


def to_confirmation(page, uuid, scope):
    """The dialog opened, a key typed, the backup opened, scope ticked and Restore… pressed: the confirmation."""
    open_dialog(page, uuid)
    page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
    page.locator("#sb-restore-open").click()
    page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
    tick(page, scope)
    page.locator("#sb-restore-next").click()
    page.locator(".sb-restore-confirm").wait_for(timeout=scaled_ms(10))


def test_restore_refused_with_its_list(page, case, watch):
    """A backup of another box: its identity offered with the warning, and
    that the other box still answers; the env file off with why this
    server cannot write it, the TLS files offered; a new Cube beside the
    one it has. A restore of a Cube refused (409, server_restore_missing)
    goes back to the choice with the refusal in the page's language and
    the rows missing; the restore's body carried the key and the Cube by
    its serial, nothing else."""
    watch.expected.append(("/restore", 409))
    uuid, _ = made_backup(case)
    sent, posts = [], []
    stub_plan(page, uuid, sent)
    refusal = "store: the restore names rows this server lacks"

    def restore(route):
        posts.append(route.request.post_data_json)
        route.fulfill(status=409, content_type="application/json", body=json.dumps({
            "error": refusal, "code": "server_restore_missing",
            "report": {"missing": [{"table": "users", "uuid": "u-1", "name": "olga", "by": "cube_users"}]}}))
    safe_route(page, RESTORE, restore)
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        made = page.locator(".sb-restore-made").inner_text()
        assert page_text(page, "serverbackup.restore.otherBox") in made and page_text(page, "serverbackup.restore.migrated") in made, made
        assert page.locator("#sb-restore-no-restart").count() == 0, "the server can restart itself"
        assert page.locator("#sb-restore-identity").is_enabled(), "another box's identity offered"
        warn = page.locator(".sb-restore-scope:has(#sb-restore-identity) .warn-text").inner_text()
        assert warn == page_text(page, "serverbackup.restore.identityWarn"), "with its warning"
        assert page.locator("#sb-restore-answers").inner_text() == page_text(page, "serverbackup.restore.answers"), "that box still answers"
        assert page.locator("#sb-restore-env").is_disabled(), "the env file off"
        assert page.locator("#sb-restore-env-off").inner_text() == first_plan(uuid)["env_refused"], "with why"
        assert page.locator("#sb-restore-tls").is_enabled(), "the TLS files offered"
        tls = page.locator(".sb-restore-scope:has(#sb-restore-tls) label.switch").inner_text().strip()
        assert tls == page_text(page, "serverbackup.restore.tls", n=2), tls
        attic = page.locator(".sb-restore-scope:has(#sb-restore-scope-cube-KEQ0000300) .sb-restore-line").inner_text()
        assert attic == page_text(page, "serverbackup.restore.cubeNew"), "a Cube this server has not"
        users = page.locator(".sb-restore-scope:has(#sb-restore-scope-users) .sb-restore-line").inner_text()
        assert users == page_text(page, "serverbackup.restore.count", restored="3", removed="1"), users
        assert page.locator(".sb-restore-refused").count() == 0, "nothing refused"
        assert sent[0] == {"key_file": "AGE-SECRET-KEY-1PLACEHOLDER", "scopes": []}, f"the first plan, every scope: {sent}"

        tick(page, "sb-restore-scope-cube-KEQ0000100")
        page.locator("#sb-restore-next").click()
        confirm = page.locator(".sb-restore-confirm")
        confirm.wait_for(timeout=scaled_ms(10))
        assert sent[-1]["scopes"] == ["cube:KEQ0000100"], f"the choice planned: {sent[-1]}"
        assert confirm.locator(".sb-restore-what li").all_inner_texts() == [page_text(page, "serverbackup.restore.cube", name="Fake Cube", serial="KEQ0000100")]
        assert page_text(page, "serverbackup.restore.restarts") in confirm.inner_text(), "the server then restarts"
        named_buttons(page, "the restore's confirmation")
        page.locator("#sb-restore-run").click()
        refused = page.locator(".sb-restore-refused")
        refused.wait_for(timeout=scaled_ms(10))
        assert page.locator(".sb-restore-choose").count() == 1, "back to the choice"
        said = page_text(page, "serverbackup.restore.refused", error=page_text(page, "err.server_restore_missing"))
        assert refused.locator("p.bad").inner_text() == said, f"the refusal in the page's language: {refused.inner_text()}"
        rows = refused.locator(".sb-restore-missing li").all_inner_texts()
        assert rows == [page_text(page, "serverbackup.restore.missingRow", name="olga", table="users", by="cube_users")], rows
        assert_error_x(page, ".sb-restore-refused p.bad", [f"{DIALOG} .sb-restore-choose .form-cancel", "#sb-restore-next"])
        assert posts == [{"key_file": "AGE-SECRET-KEY-1PLACEHOLDER", "scopes": ["cube:KEQ0000100"], "take_identity": False, "env": False, "tls": False}], posts
        assert page.locator("#sb-restore-scope-cube-KEQ0000100").is_checked(), "the choice kept"
        tick(page, "sb-restore-scope-settings")
        assert page.locator(".sb-restore-refused").count() == 0, "another choice: the refusal goes"
        page.keyboard.press("Escape")
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5)
    finally:
        page.unroute(RESTORE)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_a_refusal_closes_with_its_rows_and_comes_back_with_the_next(page, case, watch):
    """The refusal of a choice is a result line whose × closes it with the
    rows it lists (the dialog stays, the choice kept); a refusal that comes
    next, the same words from a new answer, is shown again."""
    watch.expected.append(("/restore", 409))
    uuid, _ = made_backup(case)
    sent, posts = [], []
    stub_plan(page, uuid, sent)

    def restore(route):
        posts.append(route.request.post_data_json)
        route.fulfill(status=409, content_type="application/json", body=json.dumps({
            "error": "store: the restore names rows this server lacks", "code": "server_restore_missing",
            "report": {"missing": [{"table": "users", "uuid": "u-1", "name": "olga", "by": "cube_users"}]}}))
    safe_route(page, RESTORE, restore)
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        tick(page, "sb-restore-scope-cube-KEQ0000100")
        for n in (1, 2):
            page.locator("#sb-restore-next").click()
            page.locator(".sb-restore-confirm").wait_for(timeout=scaled_ms(10))
            page.locator("#sb-restore-run").click()
            refused = page.locator(".sb-restore-refused")
            refused.wait_for(timeout=scaled_ms(10))
            assert len(posts) == n and refused.locator(".sb-restore-missing li").count() == 1, f"the refusal {n} with its rows: {posts}"
            close_result(page, ".sb-restore-refused p.bad", focus="#sb-restore-next")
            refused.wait_for(state="detached", timeout=scaled_ms(10))
            assert page.locator(".sb-restore-choose").count() == 1 and page.locator("#sb-restore-scope-cube-KEQ0000100").is_checked(), \
                "closed with its rows, the choice kept in the dialog"
        page.keyboard.press("Escape")
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5)
    finally:
        page.unroute(RESTORE)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_an_error_after_the_store_changed_has_a_x(page, case, watch):
    """A restore whose store changed before a file failed (500 with the
    answer) shows its outcome with the error in a result line, which has a
    × that moves neither the dialog's Close nor the focus from the
    outcome's heading; the × closes the line and the dialog stays."""
    watch.expected.append(("/restore", 500))
    uuid, _ = made_backup(case)
    sent, posts = [], []
    stub_plan(page, uuid, sent)
    failure = "serverbackup: the file /etc/massimo/env could not be put in place"

    def restore(route):
        posts.append(route.request.post_data_json)
        route.fulfill(status=500, content_type="application/json", body=json.dumps({
            "error": failure, "restart": {"started": False, "blocked": "no service manager to start the server again"},
            "before_backup": "b-1", "restored_at": "2026-11-27T10:00:05Z", "scopes": ["settings"], "report": {}, "files": []}))
    safe_route(page, RESTORE, restore)
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        tick(page, "sb-restore-scope-settings")
        page.locator("#sb-restore-next").click()
        page.locator(".sb-restore-confirm").wait_for(timeout=scaled_ms(10))
        page.locator("#sb-restore-run").click()
        page.locator(".sb-restore-done").wait_for(timeout=scaled_ms(10))
        assert posts, "the restore sent"
        said = page_text(page, "serverbackup.restore.error", error=failure)
        assert page.locator("#sb-restore-error").inner_text() == said, f"the error in the page's language: {page.locator('#sb-restore-error').inner_text()!r}"
        assert page.locator("#sb-restore-error").get_attribute("class").split() == ["small", "bad", "result-closable"], "its classes"
        assert_error_x(page, "#sb-restore-error", [".sb-restore-done .actions button"])
        assert "sb-restore-h" in focused(page), "the outcome's heading keeps the focus"
        close_result(page, "#sb-restore-error", focus=".sb-restore-done .sb-restore-h")
        assert page.locator(".sb-restore-done").is_visible() and wait_until(page, f"document.querySelector('{DIALOG}').open", 1), "the outcome stays"
        page.locator(".sb-restore-done button.primary").click()
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "Close closes it"
    finally:
        page.unroute(RESTORE)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_refusals_in_the_page_language(page, case):
    """Why every scope together would be refused, and why the env file
    cannot go back (the plan stubbed), are said by their codes in the
    page's language (AP ErrorCauses, D3-A), a nested reason by its own."""
    uuid, _ = made_backup(case)
    sent = []
    path, denied = "/etc/massimo/env", "permission denied"
    stub_plan(page, uuid, sent, env_refused="serverbackup: this server cannot write /etc/massimo/env (permission denied)",
              env_refused_code="server_restore_unwritable",
              env_refused_params={"path": path, "reason": {"error": denied, "code": "permission_denied", "params": {"path": path, "detail": denied}}},
              refused="store: the backup holds no owner", refused_code="server_restore_no_owner")
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        reason = page_text(page, "err.permission_denied", path=path, detail=denied)
        said = page.locator("#sb-restore-env-off").inner_text()
        assert said == page_text(page, "err.server_restore_unwritable", path=path, reason=reason), f"why the env file is off: {said}"
        said = page.locator(".sb-restore-refused p.bad").inner_text()
        assert said == page_text(page, "serverbackup.restore.refusedAll", error=page_text(page, "err.server_restore_no_owner")), f"the refusal: {said}"
        page.keyboard.press("Escape")
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5)
    finally:
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_restore_restarts_and_offers_the_cube_restore(page, case, watch):
    """A restore whose server restarts: the outcome lists what it
    restored, the secrets to enter again and the writes in neither
    backup; the page follows the server through /healthz (stubbed) and
    says when it is back; then the restored Cube is offered to the Cube
    restore, whose link closes the dialog and shows Cube settings at that
    Cube's Backup and restore, its heading with the focus."""
    uuid, _ = made_backup(case)
    sent, posts = [], []
    stub_plan(page, uuid, sent)
    health = api_call("GET", "healthz")
    later = dict(health, started_at="2099-01-02T03:04:05Z")
    calls = {"after": 0}

    def healthz(route):
        if posts:
            calls["after"] += 1
        # the first look after the restore still finds the old server
        route.fulfill(status=200, content_type="application/json", body=json.dumps(later if calls["after"] > 1 else health))

    def restore(route):
        posts.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "restart": {"started": True, "by": "systemd"}, "before_backup": "b-1", "before_backup_time": "2026-11-27T10:00:00Z",
            "restored_at": "2026-11-27T10:00:05Z", "scopes": ["settings", "cubes"], "serials": ["KEQ0000100"],
            "report": {"secrets_lost": 2}, "files": [],
            "cubes": [{"serial": "KEQ0000100", "name": "Fake Cube", "live": True, "backup": "7"}]}))
    safe_route(page, "**/healthz", healthz)
    safe_route(page, RESTORE, restore)
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        tick(page, "sb-restore-scope-settings")
        tick(page, "sb-restore-scope-cube-KEQ0000100")
        page.locator("#sb-restore-next").click()
        page.locator(".sb-restore-confirm").wait_for(timeout=scaled_ms(10))
        page.locator("#sb-restore-run").click()
        done = page.locator(".sb-restore-done")
        done.wait_for(timeout=scaled_ms(10))
        assert "sb-restore-h" in focused(page), "the outcome's heading takes the focus"
        assert posts and posts[0]["scopes"] == ["settings", "cube:KEQ0000100"], posts
        assert done.locator(".sb-restore-what li").all_inner_texts() == [
            page_text(page, "serverbackup.restore.scope.settings"), page_text(page, "serverbackup.restore.cube", name="Fake Cube", serial="KEQ0000100")]
        assert page.evaluate("tn('serverbackup.restore.secretsLost', 2)") in done.inner_text(), "the secrets to enter again"
        assert done.locator(".sb-restore-gap").is_visible(), "the writes in neither"
        restarting = page_text(page, "restart.restarting")
        back = page.evaluate("t('restart.back', {time: fmtInstant(new Date(Date.parse('2099-01-02T03:04:05Z')))})")
        assert wait_until(page, f"['{restarting}', {json.dumps(back)}].includes(document.querySelector('#sb-restore-restart')?.textContent)", 5), \
            "the page follows the restart"
        assert wait_until(page, f"document.querySelector('#sb-restore-restart').textContent === {json.dumps(back)}", 15), \
            "the server back, and since when"
        assert calls["after"] >= 2, calls
        link = page.locator(".sb-cube-restore[data-serial='KEQ0000100']")
        link.wait_for()
        want = page_text(page, "serverbackup.restore.cubeLink", cube=page_text(page, "serverbackup.restore.cube", name="Fake Cube", serial="KEQ0000100"))
        assert link.inner_text() == want, link.inner_text()
        named_buttons(page, "the restore's outcome")
        assert is_open(page), "the dialog stays until it is closed"
        link.click()
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "the link closes the dialog"
        assert wait_until(page, "MassimoParts.pages.shown() === 'cube' && state.serial === 'KEQ0000100'", 5), "Cube settings, that Cube"
        assert wait_until(page, "document.activeElement === document.querySelector('#cube-backup .section-fold')", 5), \
            f"its Backup and restore's heading has the focus: {focused(page)}"
    finally:
        page.unroute(RESTORE)
        page.unroute("**/healthz")
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_choice_off_while_its_plan_runs(page, case):
    """While the plan of the choice runs (held), the switches and Back are
    off, so that the confirmation shows the choice that was planned; its
    answer then shows the confirmation."""
    uuid, _ = made_backup(case)
    held, sent = [], []

    def handle(route):
        body = route.request.post_data_json
        sent.append(body)
        if body.get("scopes"):
            held.append(route)
        else:
            route.fulfill(status=200, content_type="application/json", body=json.dumps(first_plan(uuid)))
    safe_route(page, PLAN, handle)
    try:
        open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        tick(page, "sb-restore-scope-settings")
        page.locator("#sb-restore-next").click()
        assert wait_held(page, held), "the choice's plan asked for"
        for id in ("sb-restore-scope-settings", "sb-restore-scope-users", "sb-restore-scope-cube-KEQ0000100", "sb-restore-identity", "sb-restore-tls"):
            assert page.locator(f"#{id}").is_disabled(), f"{id} off while the plan runs"
        assert page.locator(".sb-restore-choose .form-cancel").is_disabled(), "Back off while the plan runs"
        held[0].fulfill(status=200, content_type="application/json", body=json.dumps(first_plan(uuid, scopes=["settings"])))
        confirm = page.locator(".sb-restore-confirm")
        confirm.wait_for(timeout=scaled_ms(10))
        assert sent[-1]["scopes"] == ["settings"], sent
        assert confirm.locator(".sb-restore-what li").all_inner_texts() == [page_text(page, "serverbackup.restore.scope.settings")], "the choice planned"
        page.keyboard.press("Escape")
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5)
    finally:
        unhold(page, PLAN, held)
        backups_cleaned()
    show_view(page, "tiles")


def test_restore_away_while_it_runs(page, case):
    """Another page shown while the restore runs (the browser's Back): the
    dialog goes and the page is not held by it; Maintenance shown again
    brings it back, its restore still running. Ended while another page
    is shown, the dialog closes, and the next showing of Maintenance says
    in the card how it went, the restore and why the server did not
    restart; the showing after it no longer."""
    uuid, _ = made_backup(case)
    sent, held, posts = [], [], []
    stub_plan(page, uuid, sent)

    def restore(route):
        posts.append(route.request.post_data_json)
        held.append(route)
    safe_route(page, RESTORE, restore)
    blocked = "no service manager would start this server again"
    try:
        to_confirmation(page, uuid, "sb-restore-scope-settings")
        page.locator("#sb-restore-run").click()
        assert wait_held(page, held), "the restore sent"
        page.go_back()
        assert wait_until(page, "MassimoParts.pages.shown() !== 'maint'", 5), "another page"
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open && !document.querySelector('dialog:modal')", 5), \
            "the dialog away, nothing modal holds the page"
        show_view(page, "maint")
        assert wait_until(page, f"document.querySelector('{DIALOG}').open", 5), "Maintenance shown again: the dialog back"
        assert page.locator("#sb-restore-run").is_disabled(), "its restore still running"
        page.go_back()
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "away again"
        held[0].fulfill(status=200, content_type="application/json", body=json.dumps({
            "restart": {"started": False, "blocked": blocked}, "before_backup": "b-1", "before_backup_time": "2026-11-27T10:00:00Z",
            "restored_at": "2026-11-27T10:00:05Z", "scopes": ["settings"], "serials": [], "report": {}, "files": [], "cubes": []}))
        assert wait_until(page, f"!document.querySelector('{DIALOG} .sb-restore-step')", 10), "ended away: the dialog closed"
        show_view(page, "maint")
        want = page_text(page, "serverbackup.restore.doneSaid", what=page_text(page, "serverbackup.restore.scope.settings")) + " " + \
            page_text(page, "serverbackup.restore.restartBlocked", blocked=blocked)
        assert wait_until(page, f"document.querySelector('#sb-restored')?.textContent === {json.dumps(want)}", 10), \
            page.locator(f"{BACKUPS_CARD} .sb-status").inner_text()
        assert not is_open(page), "the dialog closed"
        assert len(posts) == 1, posts
        show_view(page, "tiles")
        show_view(page, "maint")
        assert wait_until(page, "!document.querySelector('#sb-restored') || document.querySelector('#sb-restored').classList.contains('hidden')", 5), \
            "the showing after it takes it back"
    finally:
        unhold(page, RESTORE, held)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_restore_asks_for_the_password(page, case, watch):
    """With the suite's key, a pasted key, a restore confirmed is refused
    403 password_needed, and the page asks for the owner's password in
    its dialog over the restore's; given, the restore is sent once more,
    the one that carries the proof, with the same body, and its outcome
    shows (AP KeyLife v1.3, Block 10). The plan and the restore are
    stubbed, the refusal in the server's own body, so that the test
    server is never restored: the proof is the server's, from the
    dialog's sign-in, and is never spent. The restore's dialog is a modal
    dialog in the top layer, which a dialog outside the top layer would
    lie under: the password dialog opens as a modal dialog of the top
    layer then (AP Dropdowns, Block 20), over it, the restore's dialog
    not inert, the page's content not made inert."""
    watch.expected.append(("/restore", 403))  # the ask is the test's
    uuid, _ = made_backup(case)
    sent, posts = [], []
    stub_plan(page, uuid, sent)

    def restore(route):
        proved = bool(route.request.headers.get(PROOF_HEADER.lower()))
        posts.append((route.request.post_data_json, proved))
        if not proved:
            route.fulfill(status=403, content_type="application/json", body=json.dumps(ASKED))
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "restart": {"started": False, "blocked": "no service manager would start this server again"}, "before_backup": "b-1",
            "before_backup_time": "2026-11-27T10:00:00Z", "restored_at": "2026-11-27T10:00:05Z", "scopes": ["settings"], "serials": [],
            "report": {}, "files": [], "cubes": []}))
    safe_route(page, RESTORE, restore)
    try:
        to_confirmation(page, uuid, "sb-restore-scope-settings")
        page.locator("#sb-restore-run").click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked"
        assert page.evaluate("""() => ({ask: document.querySelector('dialog.password-ask').matches(':modal'),
                                         restore: document.querySelector('dialog.sb-restore-dialog').matches(':modal'),
                                         inert: document.getElementById('page-root').inert || document.querySelector('dialog.sb-restore-dialog').inert,
                                         backdrop: !!document.querySelector('.page-backdrop')})""") \
            == {"ask": True, "restore": True, "inert": False, "backdrop": False}, "over the restore's dialog, in the top layer as it is, nothing made inert"
        answer_ask(page, "owner", OWNER_PASSWORD)
        done = page.locator(".sb-restore-done")
        done.wait_for(timeout=scaled_ms(10))
        assert [proved for _, proved in posts] == [False, True], f"the restore sent once more, the last with the proof: {posts}"
        assert posts[0][0] == posts[1][0], f"with the same body: {posts}"
        assert done.locator(".sb-restore-what li").all_inner_texts() == [page_text(page, "serverbackup.restore.scope.settings")], "its outcome"
        done.locator("button.primary").click()
        assert wait_until(page, f"!document.querySelector('{DIALOG}').open", 5), "Close closes it"
    finally:
        page.unroute(RESTORE)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")


def test_restore_of_a_backup_from_before_the_key(page, case, watch):
    """A backup from before this server's key (the plan stubbed): a note
    says that nothing in it that lets someone in comes back, and the
    identity is off with why; with users and sign-in ticked, what they
    would add is listed, each account with its role and each sign-in
    provider with its issuer and client id, and confirmed by its own
    button before the confirmation; the restore carries the confirmed
    list's hash, a list changed meanwhile goes back to the choice, and the
    outcome says that the accounts added have no password."""
    watch.expected.append(("/restore", 409))
    uuid, _ = made_backup(case)
    added = {"accounts": [{"name": "bob", "display_name": "Bob", "role": "viewer", "role_name": "", "disabled": False},
                          {"name": "eve", "display_name": "", "role": "cleaner", "role_name": "Owner", "new_role": True, "disabled": True}],
             "providers": [{"key": "example", "name": "Example", "issuer": "https://id.example.invalid", "client_id": "massimo", "scopes": "openid",
                            "auto_domains": [], "groups_claim": "groups", "allowed_groups": ["family"]}],
             "roles": ["cleaner"], "integrations": [{"name": "Home", "kind": "homeassistant", "url": "https://ha.example.invalid",
                                                     "instance_id": "0123456789abcdef", "app_version": "1.0", "users": ["Home"]}],
             "hash": "0123abcd"}
    why = "this backup is from before this box's key"
    sent, posts = [], []
    stub_plan(page, uuid, sent, restricted=True, identity_refused=why, identity_refused_code="server_restore_restricted",
              env=False, tls=0, env_refused="", report={"tables": [], "accounts_only": added})

    def restore(route):
        posts.append(route.request.post_data_json)
        if len(posts) == 1:
            route.fulfill(status=409, content_type="application/json", body=json.dumps(
                {"error": "store: what would come back is not the list that was confirmed", "code": "server_restore_accounts_changed"}))
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps({
            "restart": {"started": False, "blocked": ""}, "scopes": ["users"], "report": {"accounts_only": added, "left_out": ["units"]}, "files": []}))
    safe_route(page, RESTORE, restore)

    def to_accounts():
        page.locator("#sb-restore-next").click()
        accounts = page.locator(".sb-restore-accounts")
        accounts.wait_for(timeout=scaled_ms(10))
        return accounts

    try:
        dialog = open_dialog(page, uuid)
        page.fill("#sb-restore-key", "AGE-SECRET-KEY-1PLACEHOLDER")
        page.locator("#sb-restore-open").click()
        page.locator(".sb-restore-choose").wait_for(timeout=scaled_ms(10))
        assert page.locator("#sb-restore-restricted").inner_text() == page_text(page, "serverbackup.restore.restricted")
        assert page.locator("#sb-restore-identity").is_disabled(), "no identity of such a backup"
        assert page.locator("#sb-restore-identity-off").inner_text() == page_text(page, "err.server_restore_restricted")

        # integrations alone are confirmed too
        tick(page, "sb-restore-scope-integrations")
        to_accounts().locator(".form-cancel").click()
        page.locator(".sb-restore-choose").wait_for()
        tick(page, "sb-restore-scope-integrations")

        tick(page, "sb-restore-scope-users")
        tick(page, "sb-restore-scope-units")
        accounts = to_accounts()
        assert "sb-restore-h" in focused(page), "the list's heading takes the focus"
        # the role each gets, a new one said to be new and without any right
        new_role = page.evaluate("a => t('serverbackup.restore.newRole', a)", {"role": "Owner", "key": "cleaner"})
        assert accounts.locator(".sb-restore-added-accounts li").all_inner_texts() == [
            page_text(page, "serverbackup.restore.account", name="Bob (bob)", role=page_text(page, "role.viewer")),
            page_text(page, "serverbackup.restore.accountOff", name="eve", role=new_role)]
        provider = accounts.locator(".sb-restore-added-providers li").inner_text()
        assert page_text(page, "serverbackup.restore.provider", name="Example", issuer="https://id.example.invalid", client="massimo") in provider, provider
        limits = page_text(page, "serverbackup.restore.providerLimits", scopes="openid", domains=page_text(page, "serverbackup.restore.any"),
                           claim="groups", groups="family")
        assert limits in provider, f"what restricts it: {provider}"
        where = page_text(page, "serverbackup.restore.integrationMore", url="https://ha.example.invalid", instance="0123456789abcdef", version="1.0",
                          users="Home")
        assert where in accounts.locator(".sb-restore-added-integrations li").inner_text()
        named_buttons(page, "the accounts a restore adds")
        assert dialog.evaluate("(d) => d.scrollWidth <= d.clientWidth"), "nothing wider than the dialog"
        assert not posts, "nothing sent yet"
        page.locator("#sb-restore-accounts-confirm").click()
        confirm = page.locator(".sb-restore-confirm")
        confirm.wait_for(timeout=scaled_ms(10))
        assert page_text(page, "serverbackup.restore.restrictedReplaces") in confirm.inner_text()
        units = page_text(page, "serverbackup.restore.scope.units")
        assert units not in confirm.locator(".sb-restore-what").inner_text(), "the units are not taken"
        page.locator("#sb-restore-run").click()
        refused = page.locator(".sb-restore-refused")
        refused.wait_for(timeout=scaled_ms(10))
        assert page.locator(".sb-restore-choose").count() == 1, "back to the choice, to read the list again"
        assert posts[0]["accounts_confirm"] == added["hash"], posts
        assert "accounts_confirm" not in sent[-1], f"a plan confirms nothing: {sent[-1]}"

        to_accounts()
        page.locator("#sb-restore-accounts-confirm").click()
        page.locator("#sb-restore-run").click()
        done = page.locator(".sb-restore-done")
        done.wait_for(timeout=scaled_ms(10))
        assert page.locator("#sb-restore-no-passwords").inner_text() == page_text(page, "serverbackup.restore.restrictedDone")
        assert units not in done.locator(".sb-restore-what").inner_text(), "not named as restored"
        assert page.locator("#sb-restore-units-left-out").inner_text() == page_text(page, "serverbackup.restore.unitsLeftOut")
        done.locator("button.primary").click()
    finally:
        page.unroute(RESTORE)
        page.unroute(PLAN)
        backups_cleaned()
    show_view(page, "tiles")
