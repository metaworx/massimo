// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/serverbackups/store.ts
 *
 * What Maintenance → Server backups is drawn from (AP ServerBackup,
 * Block 4): the backups with their copies, each target's state, how
 * many keys are set and the daily time (GET /api/v1/server-backups, for
 * a holder of backup.retry, which backup.server includes); the targets
 * with their fields and their retention, the keys, and the kinds of
 * target with the fields of each one's form, read once (GET
 * /api/v1/server-backup-targets, …/server-backup-keys and
 * …/server-backup-targets/kinds), for a holder of backup.server. Beside
 * them what the card keeps beyond its parts: a new key's or target's form
 * shown, the key just made with its secret part, held until it is
 * confirmed, its hour is over, another page is shown or the card is
 * folded, a fold open per backup and per target, the host's key a
 * target's test stopped at, and the message lines. A sign-out forgets it
 * all, the secret part first.
 */

import type { ServerBackupKey, ServerBackupKind, ServerBackupList, ServerBackupPolicy, ServerBackupTarget } from "../api";
import type { Outcome } from "../shared/action";
import { forgetForms } from "../shared/forms";
import { live, liveMap } from "../shared/live";

/** What the card shows, as the last reads gave it. */
export const sb = live({
  /** The backups, the targets' states, the keys set and the daily time, null before the list was read. */
  list: null as ServerBackupList | null,
  /** Why the list could not be read, "" where it was. */
  failed: "",
  /** When all passwords were removed, by the log's open alert of it, read for a holder of audit; "" for no such alert. */
  removed: "",
  /** The targets with their fields and retention, read for a holder of backup.server. */
  targets: [] as ServerBackupTarget[],
  /** The targets were read. */
  targetsLoaded: false,
  /** The keys, a pending one with its end, read for a holder of backup.server. */
  keys: [] as ServerBackupKey[],
  /** The keys were read. */
  keysLoaded: false,
  /** The kinds of target this server knows and their fields, read once; null before. */
  kinds: null as ServerBackupKind[] | null,
});

/** A key just made: its uuid, its secret part and the key file, shown until it is confirmed (D4-A). */
export interface Made {
  uuid: string;
  identity: string;
  file: string;
}

/** What the card keeps beyond its parts: the new key's and the new target's forms shown, the key made, an upload under way, and the message lines. */
export const card = live({
  /** The form that adds a key is shown. */
  addingKey: false,
  /** The form that adds a target is shown. */
  addingTarget: false,
  /** The key made, with its secret part, until it is confirmed or gone. */
  made: null as Made | null,
  /** A file is being uploaded. */
  uploading: false,
  /** How Back up now or an upload went. */
  backups: null as Outcome | null,
  /** How a target added or removed went, or why the targets could not be read, until a target's next action goes well. */
  targets: null as Outcome | null,
  /** How a key added, confirmed or removed went, or why the keys could not be read. */
  keys: null as Outcome | null,
});

/** Per backup, by its uuid: its fold open, and how its last action went. */
export const backupUI = liveMap(() => ({ open: false, said: null as Outcome | null }));

/**
 * A host's key that a target's test or its add's scan stopped at (an
 * SFTP target's, D8-A): the host's fingerprint, the one trusted where the
 * host's differs from it ("" where none is), and where it was met
 * (hostAt of the config tested): the key is that host's alone.
 */
export interface HostKey {
  key: string;
  pinned: string;
  at: string;
}

/** hostAt is where a target's host key belongs: the host and port its config names, as a test reaches them. */
export function hostAt(config?: Record<string, string>): string {
  return (config?.host || "") + "\n" + (config?.port || "");
}

/**
 * Per target, by its uuid: its panel open, how its last test went, the
 * host's key it stopped at, and the fields whose save the server refused
 * without the secret (backup_target_secret_again) until a save goes
 * through: where the page read their place as the same (a host this
 * browser writes otherwise, an IDN), the form asks for the secret for
 * them all the same.
 */
export const targetUI = liveMap(() => ({ open: false, said: null as Outcome | null, host: null as HostKey | null, refused: null as Record<string, string> | null }));

/** The counts of a target's retention, in the form's order (serverbackup.Policy). */
export const KEEPS = ["last", "daily", "weekly", "monthly", "yearly"] as const;

/** One count of a retention. */
export type KeepKey = (typeof KEEPS)[number];

/** What a target takes, in the form's order (serverbackup.Takes). */
export const TAKES = ["every", "daily", "weekly", "monthly"] as const;

/** DEFAULT_KEEP is the retention of a target added without one, the server's (serverbackup.DefaultPolicy). */
export const DEFAULT_KEEP: ServerBackupPolicy = { daily: 7, weekly: 4, monthly: 6 };

/** The timer that takes the key made away at its end, 0 for none. */
let madeTimer: ReturnType<typeof setTimeout> | 0 = 0;

/**
 * holdMade shows a key made, its secret part, until its end (expires,
 * the server's expires_at), when it goes by itself and gone() runs (the
 * keys read again); dropMade takes it away at once: confirmed, removed,
 * gone from the list, another page shown, the card folded, a sign-out
 * (D4-A: the secret part is shown that once).
 */
export function holdMade(m: Made, expires: string | null | undefined, gone: () => void): void {
  dropMade();
  card.made = m;
  const ms = Date.parse(expires || "") - Date.now();
  if (isNaN(ms)) return;
  madeTimer = setTimeout(() => {
    madeTimer = 0;
    if (card.made?.uuid !== m.uuid) return;
    card.made = null;
    gone();
  }, Math.max(ms, 0));
}

/** dropMade takes the key made and its secret part from the page, and its timer. */
export function dropMade(): void {
  if (madeTimer) clearTimeout(madeTimer);
  madeTimer = 0;
  card.made = null;
}

/** keyFormKey is the key of a key's label form (shared/forms.ts, Block 14), under the card's "serverbackups", beside the targets' uuids. */
export function keyFormKey(uuid: string): string {
  return "serverbackups:key:" + uuid;
}

/** targetFormKey is the key of a target's settings form (shared/forms.ts), under the card's "serverbackups". */
export function targetFormKey(uuid: string): string {
  return "serverbackups:" + uuid;
}

/** quiet takes the card's messages back, as Maintenance is shown, and the host keys the targets' tests stopped at. */
export function quiet(): void {
  card.backups = null;
  card.targets = null;
  card.keys = null;
  for (const b of sb.list?.backups || []) backupUI.of(b.uuid || "").said = null;
  for (const tg of sb.targets) {
    const ui = targetUI.of(tg.uuid || "");
    ui.said = null;
    ui.host = null;
  }
}

/**
 * forgetServerBackups forgets what the card kept of the user who was
 * signed in (MassimoParts.signedOut): the key made with its secret part
 * first, the lists, the folds, the forms shown with their drafts and the
 * messages; the part is drawn from nothing.
 */
export function forgetServerBackups(): void {
  dropMade();
  for (const tg of sb.targets) forgetForms(targetFormKey(tg.uuid || ""));
  for (const k of sb.keys) forgetForms(keyFormKey(k.uuid || ""));
  sb.list = null;
  sb.failed = "";
  sb.removed = "";
  sb.targets = [];
  sb.targetsLoaded = false;
  sb.keys = [];
  sb.keysLoaded = false;
  sb.kinds = null;
  card.addingKey = false;
  card.addingTarget = false;
  card.uploading = false;
  card.backups = null;
  card.targets = null;
  card.keys = null;
  backupUI.clear();
  targetUI.clear();
}
