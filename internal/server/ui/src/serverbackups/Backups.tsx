// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/serverbackups/Backups.tsx
 *
 * Server backups' list (AP ServerBackup, Block 4, D13-A; its rows Block
 * 13, D28-A): a fold per backup, newest first, built once per backup and
 * updated in place. Its head: when it was made, its size, its SHA-256
 * shortened, which copies itself whole, why (the trigger) and its marks
 * (failed, a copy failed, pinned, made by another box), and its menu ⋯:
 * with backup.server Download, Check all, Pin or Unpin; for the owner
 * alone Restore… and Check with the key…, which open the dialog
 * (Restore.tsx, AP ServerBackup, Block 5); with backup.server Delete of
 * a backup no target holds a copy of, which asks inside the fold. Inside,
 * who asked, its label and version, a failed one's error and next try,
 * and a menu button per target named after it, its copy's state in its
 * colour, an icon and a word: there (green, ✓), not there, never pushed
 * (amber), missing or failed (red). Its menu shows the copy's file (a
 * local copy's full path on this box), its SHA-256 as last checked, and a
 * failure's error and next try; with backup.server Push where it is not
 * there, Pull to this box from another target, Verify (that copy read
 * back) and Delete, which asks under the button, saying so where no other
 * copy is there, and the backup goes from the list with its last copy;
 * with backup.retry Retry where something of it failed. A holder of
 * backup.retry alone sees the state and Retry, nothing more. A menu's
 * choice gives the focus back to its button; the head's Check all, Pin
 * and Delete open the fold, whose line says how they went, Download only
 * where it failed.
 */

import type { Ref, TargetedMouseEvent } from "preact";
import type { ServerBackup, ServerBackupCopy, ServerBackupTargetState } from "../api";
import { Badge, ResultLine } from "../shared/badge";
import { Copy } from "../shared/copy";
import { Fold, FoldHead } from "../shared/fold";
import { Icon, Mark } from "../shared/icon";
import { useLook } from "../shared/look";
import { can, ownerOf } from "../shared/me";
import { Dropdown, MenuItem } from "../shared/menu";
import { BusyButton, Question, useAsk, useBusy } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { openRestore } from "./restoring";
import { check, deleteBackup, deleteCopy, download, pin, pull, push, retry, verify } from "./send";
import { backupUI, sb } from "./store";

/** sizeText is a file's size, in kB below a megabyte, else in MB. */
export function sizeText(n?: number): string {
  if (!n) return "";
  return n < 1024 * 1024 ? t("serverbackup.kB", { n: fmtNum(n / 1024, 1) }) : t("serverbackup.MB", { n: fmtNum(n / (1024 * 1024), 1) });
}

/** shortSum is a SHA-256 as a backup's head shows it: its first twelve digits and "…". */
function shortSum(sum: string): string {
  return sum.length > 12 ? sum.slice(0, 12) + "…" : sum;
}

/** pinnedText says until when a backup is pinned, "" where it is not: a pin by hand lasts until it is taken back. */
function pinnedText(b: ServerBackup): string {
  const until = Date.parse(b.pinned_until || "");
  if (isNaN(until) || until <= Date.now()) return "";
  return new Date(until).getUTCFullYear() >= 9999 ? t("serverbackup.pinned") : t("serverbackup.pinnedUntil", { when: fmtWhen(b.pinned_until || "") });
}

/** The items of a backup's menus the arrow keys move between, as the shared menus' (menuArrows of components.js). */
const MENU_ITEMS = ".menu-items button:not(:disabled)";

/** A row's question in its own place, whose button gives the focus back (useAsk). */
type Ask = ReturnType<typeof useAsk<HTMLElement>>;

/** A copy's tone, by its state: green where it is there, amber where it never was, red where it is missing or failed. */
const COPY_TONE: Record<string, "ok" | "warn" | "bad"> = { there: "ok", none: "warn", missing: "bad", failed: "bad" };

/**
 * StateIcon is a copy's state as an icon before its word, so that it
 * reads without its colour: ✓ there, the warning's triangle where it never
 * was, not blinking (nothing went wrong), the failure's cross where it is
 * missing or failed.
 */
function StateIcon({ tone }: { tone: "ok" | "warn" | "bad" }) {
  if (tone === "ok") return <Icon symbol="icon-check" cls="ni ok-check sb-copy-icon" />;
  if (tone === "warn") return <Icon symbol="mark-warn" cls="ni mark-sign tone-warn sb-copy-icon" />;
  return <Mark state="bad" />;
}

/**
 * CopyRow is a backup's copy on a target, or its place where the target
 * has none: a menu button named after the target, its state in its tone,
 * icon and word, pulled where it was. Its menu shows the copy's file, a
 * local copy's full path, copiable; its SHA-256 where it is there, which
 * is the backup's, with when it was pushed and last checked; a failed or
 * missing one's error and next try; then, with backup.server, Push where
 * it is not there, Pull to this box from another target, Verify (POST
 * …/{id}/check with its target) and Delete, which asks under the button,
 * saying where no other copy is there (alone); last is the backup's last
 * copy of any state, which takes the backup from the list.
 */
function CopyRow({ b, target, c, alone, last, localThere }: {
  b: ServerBackup;
  target?: ServerBackupTargetState;
  c?: ServerBackupCopy;
  alone: boolean;
  last: boolean;
  localThere: boolean;
}) {
  useLook();
  const ask = useAsk<HTMLElement>();
  const busy = useBusy();
  const server = can("backup.server");
  const state = c?.state || "none";
  const tone = COPY_TONE[state] || "warn";
  const name = target?.name || c?.target_name || c?.target || "";
  const word = t("serverbackup.copy." + state);
  const error = state !== "there" && c?.error ? c.error : "";
  const next = state === "failed" && c?.next_try ? t("serverbackup.nextTry", { when: fmtWhen(c.next_try) }) : "";
  const made = b.state === "made";
  const canPush = server && !!target && state !== "there" && made;
  const canPull = server && !!c && state === "there" && target?.kind !== "local" && !localThere;
  const canVerify = server && !!c?.path && made;
  const where = c?.full_path || c?.path || "";
  const sum = state === "there" ? b.sha256 || "" : "";
  const when = [
    c?.pushed_at ? t("serverbackup.copyPushed", { when: fmtWhen(c.pushed_at) }) : "",
    sum ? (c?.checked_at ? t("serverbackup.copyChecked", { when: fmtWhen(c.checked_at) }) : t("serverbackup.copyNotChecked")) : "",
  ].filter(Boolean).join(" · ");
  // the menu closes on its item: the focus back on its button, then the request
  const run = (fn: () => Promise<unknown>) => () => {
    ask.ref.current?.focus();
    void busy.run(fn);
  };
  const said = c?.pulled ? word + ", " + t("serverbackup.copy.pulled") : word;
  return (
    <li ref={ask.row as Ref<HTMLLIElement>} class="sb-copy" data-target={target?.uuid || c?.target} data-state={state}>
      <Dropdown cls="sb-copy-menu" summaryCls={"sb-copy-sum tone-" + tone} summaryRef={ask.ref} busy={busy.busy} arrows={MENU_ITEMS}
        label={t("serverbackup.copyMenu", { target: name, state: said })} summary={
          <>
            <StateIcon tone={tone} />
            <span class="sb-copy-name">{name}</span>
            <span class="sb-copy-word">{word}</span>
            {c?.pulled && <span class="sb-copy-pulled">{t("serverbackup.copy.pulled")}</span>}
            <Icon symbol="icon-chevron-down" cls="ni caret" />
          </>
        }>
        <div class="sb-copy-facts">
          {!c && <p class="muted sb-copy-none">{t("serverbackup.copyNone")}</p>}
          {c && where && (
            <p class="sb-copy-where">
              <span class="muted">{t(c.full_path ? "serverbackup.copyPath" : "serverbackup.copyFile")}</span>{" "}
              <Copy cls="mono sb-copy-path" text={where} icon />
            </p>
          )}
          {sum && (
            <p class="sb-copy-sha">
              <span class="muted">{t("serverbackup.sha256")}</span>{" "}
              <Copy cls="mono sb-copy-sum-text" text={sum} icon name={t("serverbackup.shaCopy", { sum })} />
            </p>
          )}
          {when && <p class="muted small sb-copy-when">{when}</p>}
          {(error || next) && <p class="small sb-copy-error">{[error, next].filter(Boolean).join(" · ")}</p>}
        </div>
        {server && !!(canPush || canPull || canVerify || c) && <hr class="menu-sep" />}
        {canPush && <MenuItem cls="sb-push" label={t("serverbackup.push")} disabled={busy.busy}
          onClick={run(() => push(b, target as ServerBackupTargetState))} />}
        {canPull && <MenuItem cls="sb-pull" label={t("serverbackup.pull")} disabled={busy.busy} onClick={run(() => pull(b, c as ServerBackupCopy))} />}
        {canVerify && <MenuItem cls="sb-verify" label={t("serverbackup.verify")} disabled={busy.busy}
          onClick={run(() => verify(b, c as ServerBackupCopy, name))} />}
        {server && c && <MenuItem cls="sb-copy-delete" label={t("action.delete")} disabled={busy.busy} onClick={ask.ask} />}
      </Dropdown>
      {ask.asking && c && (
        <Question text={t(alone ? "serverbackup.deleteLastAsk" : "serverbackup.deleteAsk", { target: name })} yes={t("action.delete")} no={t("action.cancel")}
          boxRef={ask.box} onNo={() => ask.done()} onYes={async () => {
            // refused, the question stays, the message under the backup; done, the focus back on the button where its row stays
            if (await deleteCopy(b, c, last)) ask.done(!last);
          }} />
      )}
    </li>
  );
}

/** keepFold keeps a click in a backup's menu from folding the backup: one on the menu's own button opens the menu alone. */
function keepFold(ev: TargetedMouseEvent<HTMLDetailsElement>) {
  if (!(ev.target as Element).closest(".sb-backup-menu > summary")) ev.preventDefault();
}

/**
 * BackupMenu is a backup's ⋯ in its head (D28-A): with backup.server
 * Download, Check all (each copy read back for its size and hash) and Pin
 * or Unpin; for the owner Restore… and Check with the key…; with
 * backup.server Delete where no target holds a copy, which asks inside
 * the fold (ask, DeleteQuestion). Nothing where it offers nothing. Its
 * choice gives the focus back to ⋯; the fold opens where its line says
 * how the request went.
 */
function BackupMenu({ b, there, ask }: { b: ServerBackup; there: number; ask: Ask }) {
  useLook();
  const busy = useBusy();
  const ui = backupUI.of(b.uuid || "");
  const server = can("backup.server");
  const owner = ownerOf();
  const made = b.state === "made";
  const pinned = pinnedText(b);
  const offers = (server && made) || (owner && made && there > 0) || (server && !there);
  if (!offers) return null;
  const back = () => ask.ref.current?.focus();
  // the request, the fold opened where its line says how it went: always, or where it failed (said)
  const run = (fn: () => Promise<boolean>, said = false) => () => {
    back();
    if (!said) ui.open = true;
    void busy.run(async () => {
      if (!(await fn()) && said) ui.open = true;
    });
  };
  return (
    <Dropdown cls="sb-backup-menu" summaryCls="sb-backup-menu-sum" summaryRef={ask.ref} busy={busy.busy} arrows={MENU_ITEMS} onClick={keepFold}
      label={t("serverbackup.backupMenu", { when: b.time ? fmtWhen(b.time) : "" })} summary="⋯">
      {server && made && there > 0 && <MenuItem cls="sb-download" label={t("serverbackup.download")} disabled={busy.busy} onClick={run(() => download(b), true)} />}
      {server && made && there > 0 && <MenuItem cls="sb-check" label={t("serverbackup.checkAll")} disabled={busy.busy} onClick={run(() => check(b))} />}
      {server && made && <MenuItem cls="sb-pin" label={t(pinned ? "serverbackup.unpin" : "serverbackup.pin")} disabled={busy.busy}
        onClick={run(() => pin(b, !pinned))} />}
      {owner && made && there > 0 && (
        <>
          <MenuItem cls="sb-restore" label={t("serverbackup.restore")} onClick={() => {
            back();
            openRestore(b, "restore");
          }} />
          <MenuItem cls="sb-check-key" label={t("serverbackup.checkKey")} onClick={() => {
            back();
            openRestore(b, "check");
          }} />
        </>
      )}
      {server && !there && <MenuItem cls="sb-backup-delete" label={t("action.delete")} onClick={() => {
        ui.open = true;
        ask.ask();
      }} />}
    </Dropdown>
  );
}

/**
 * DeleteQuestion asks, inside the fold, whether to delete a backup no
 * target holds a copy of, one that failed or whose copies are missing
 * (DELETE …/{id}): No gives the focus back to the menu ⋯ that asked;
 * deleted, the backup goes from the list, the focus going to the list's
 * next backup, else the one before, else Back up now or Upload a
 * backup…; refused, the question stays, the message under the backup.
 */
function DeleteQuestion({ b, ask }: { b: ServerBackup; ask: Ask }) {
  return (
    <Question text={t("serverbackup.deleteBackupAsk", { when: b.time ? fmtWhen(b.time) : "" })} yes={t("action.delete")} no={t("action.cancel")}
      boxRef={ask.box} onNo={() => ask.done()} onYes={async () => {
        // where the focus goes once the backup's fold has left the list, found while it is there
        const fold = ask.box.current?.closest(".sb-backup");
        const body = fold?.closest(".sb-backups")?.parentElement;
        const next = (fold?.nextElementSibling || fold?.previousElementSibling)?.querySelector<HTMLElement>(":scope > summary")
          || body?.querySelector<HTMLElement>("#sb-now:not([disabled])") || body?.querySelector<HTMLElement>("#sb-upload:not([disabled])");
        if (!(await deleteBackup(b))) return;
        ask.done(false);
        next?.focus();
      }} />
  );
}

/** facts are a backup's lines inside its fold: who asked, its label, the version that made it, and a failed one's error with its next try. */
function facts(b: ServerBackup): string[] {
  const out = [];
  const who = [b.by ? t("serverbackup.by", { user: b.by }) : "", b.version ? t("serverbackup.version", { version: b.version }) : ""].filter(Boolean).join(" · ");
  if (who) out.push(who);
  if (b.label) out.push(t("serverbackup.label", { label: b.label }));
  if (!b.this_box && b.node) out.push(t("serverbackup.otherBoxText", { node: b.node }));
  return out;
}

/** BackupRow is a backup's fold: its head with its menu; inside, its facts, a failed one's error, its copies per target, Retry and Delete's question; its line. */
function BackupRow({ b, targets }: { b: ServerBackup; targets: ServerBackupTargetState[] }) {
  useLook();
  const ask = useAsk<HTMLElement>();
  const uuid = b.uuid || "";
  const ui = backupUI.of(uuid);
  const copies = b.copies || [];
  const failed = copies.filter((c) => c.state === "failed").length;
  const there = copies.filter((c) => c.state === "there");
  const localThere = there.some((c) => targets.find((s) => s.uuid === c.target)?.kind === "local");
  const mayRetry = can("backup.retry") && (b.state === "failed" || failed > 0);
  const pinned = pinnedText(b);
  // a copy per target, those of a target the list no longer has after them
  const rows = [
    ...targets.map((s) => ({ key: s.uuid || "", target: s as ServerBackupTargetState | undefined, c: copies.find((c) => c.target === s.uuid) })),
    ...copies.filter((c) => !targets.some((s) => s.uuid === c.target)).map((c) => ({ key: c.target || "", target: undefined, c })),
  ];
  const badges = [
    <span key="trigger" class="flag mode sb-trigger">{t("serverbackup.trigger." + b.trigger)}</span>,
    b.state === "failed" && <Badge key="failed" kind="bad" text={t("serverbackup.failed")} />,
    failed > 0 && <Badge key="copy" kind="bad" text={t("serverbackup.copyFailed")} />,
    pinned && <Badge key="pinned" kind="mode" text={pinned} />,
    !b.this_box && !!b.node && <Badge key="other" kind="warn" text={t("serverbackup.otherBox")} />,
  ];
  const after = (
    <>
      <span class="muted small sb-size">{sizeText(b.size)}</span>
      {b.sha256 && <Copy cls="mono muted small sb-sha" text={shortSum(b.sha256)} value={b.sha256} name={t("serverbackup.shaCopy", { sum: b.sha256 })} />}
    </>
  );
  return (
    <Fold cls="panel sb-backup" open={ui.open} onToggle={(o) => { ui.open = o; }} data={{ uuid, state: b.state || "" }}
      summary={
        <>
          <span class="sb-backup-head"><FoldHead name={b.time ? fmtWhen(b.time) : ""} after={after} badges={badges} /></span>
          <BackupMenu b={b} there={there.length} ask={ask} />
        </>
      }>
      {facts(b).map((x, i) => <p key={i} class="muted small sb-fact">{x}</p>)}
      {b.state === "failed" && (
        <p class="small sb-backup-error">
          {[b.error || "", b.next_try ? t("serverbackup.nextTry", { when: fmtWhen(b.next_try) }) : ""].filter(Boolean).join(" · ")}
        </p>
      )}
      {b.state !== "failed" && (
        <ul class="sb-copies" aria-label={t("serverbackup.copies")}>
          {rows.map((r) => <CopyRow key={r.key} b={b} target={r.target} c={r.c} alone={!!r.c && !there.some((x) => x !== r.c)}
              last={copies.length <= 1 && !!r.c} localThere={localThere} />)}
        </ul>
      )}
      {(mayRetry || ask.asking) && (
        <div class="actions sb-backup-actions">
          {mayRetry && <BusyButton cls="small sb-retry" label={t("serverbackup.retry")} run={() => retry(b)} />}
          {ask.asking && <DeleteQuestion b={b} ask={ask} />}
        </div>
      )}
      <ResultLine cls="small cubes-msg sb-backup-msg" role="status" res={ui.said} />
    </Fold>
  );
}

/** Backups is the backups' part of the card: a fold per backup, newest first, or that there is none yet. */
export function Backups() {
  useLook();
  const l = sb.list;
  const list = l?.backups || [];
  const targets = l?.targets || [];
  return (
    <section class="sb-group sb-backups" aria-labelledby="sb-backups-h">
      <h4 id="sb-backups-h" class="sb-group-title">{t("serverbackup.backups")}</h4>
      {l && !list.length && <p class="muted small sb-none">{t("serverbackup.none")}</p>}
      <div class="sb-backup-list">{list.map((b) => <BackupRow key={b.uuid} b={b} targets={targets} />)}</div>
    </section>
  );
}
