// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/serverbackups/Keys.tsx
 *
 * Server backups' keys (AP ServerBackup, Block 4, D4-A, D17-C), for a
 * holder of backup.server, who reads them; the owner alone adds,
 * confirms, names and removes one. A row per key: its label, its kind,
 * its fingerprint with a copy of its public key, which is long for a
 * post-quantum one; a key made and not confirmed says until when it
 * waits, shows its secret part once, as text and as a file to save, while
 * this page holds it, and asks for its last six characters; for the
 * owner its label in place, a settings form with its draft (Block 14),
 * and Remove, which asks, in the menu ⋯ at the right end of the row's first
 * line (AP Dropdowns v1.3, Block 13). Add a key pastes a public key of the
 * owner's own, an ssh-ed25519 line named by its comment where no label
 * is typed, or makes one of the kind chosen, post-quantum first, classic
 * second, each with its line; the kind the box's keys no longer take is
 * off, its line saying why, and a pasted key's mix is refused with why.
 */

import { useRef, useState } from "preact/hooks";
import type { ServerBackupKey } from "../api";
import { Adder } from "../shared/adder";
import { Badge, Notice, ResultLine } from "../shared/badge";
import { showCard } from "../shared/card";
import { Copy, CopyIcon } from "../shared/copy";
import { Dots } from "../shared/dots";
import { FormFooter, Select, TextField, useDraft } from "../shared/field";
import { focusForm, useForm } from "../shared/forms";
import { GroupTitle } from "../shared/grouptitle";
import { useHandover } from "../shared/handover";
import { useLook } from "../shared/look";
import { ownerOf } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { isShown, showView } from "../shared/pages";
import { Question, busyProps, useAsk, useBusy } from "../shared/question";
import { saveText } from "../shared/save";
import { fmtWhen } from "../shared/time";
import { addKey, confirmKey, removeKey, saveKeyLabel } from "./send";
import { card, keyFormKey, type Made, sb } from "./store";

/** keyName is a key as a text names it: its label, else its fingerprint. */
function keyName(k: ServerBackupKey): string {
  return k.label || k.fingerprint || "";
}

/** fileName is the name a key made is saved under: its label's letters and digits, else its uuid's end. */
function fileName(k: ServerBackupKey): string {
  const base = (k.label || "").replace(/[^\p{L}\p{N}._-]+/gu, "-").replace(/^-+|-+$/g, "") || (k.uuid || "").slice(-12);
  return "massimo-backup-key-" + base + ".txt";
}

/** MadeKey is a key made, shown once while this page holds it: the note, its secret part as text with its copy, and the key file to save. */
function MadeKey({ k, made }: { k: ServerBackupKey; made: Made }) {
  useLook();
  return (
    <div class="sb-made">
      <Notice role="note" text={t("serverbackup.key.madeNote")} />
      <p class="action-title">{t("serverbackup.key.identity")}</p>
      <Copy id={"sb-key-" + k.uuid + "-identity"} cls="mono sb-identity" text={made.identity} icon name={t("serverbackup.key.copyIdentity")} />
      <div class="actions sb-key-actions">
        <button type="button" class="sb-key-save" onClick={() => saveText(fileName(k), made.file)}>{t("serverbackup.key.save")}</button>
      </div>
    </div>
  );
}

/**
 * Confirm is a pending key's last six characters and Confirm, for the
 * owner: typed back they make it a key. The whole secret key pasted
 * gives its last six, so the field takes any length.
 */
function Confirm({ k }: { k: ServerBackupKey }) {
  useLook();
  const [typed, setTyped] = useState("");
  const send = useBusy();
  const id = "sb-key-" + k.uuid + "-six";
  const six = typed.trim().slice(-6);
  const submit = (ev: Event) => {
    ev.preventDefault();
    void send.run(() => confirmKey(k, six));
  };
  return (
    <form class="sb-key-confirm" onSubmit={submit}>
      <TextField label={t("serverbackup.key.lastSix")} id={id} name="last_six" inputCls="mono" required value={typed} set={setTyped}
        hint={t("serverbackup.key.lastSixHint")} />
      <div class="actions sb-key-actions">
        <button type="submit" {...busyProps("primary sb-key-confirm-btn", send.busy, six.length !== 6)}>{t("serverbackup.key.confirm")}</button>
      </div>
    </form>
  );
}

/** openKey shows a key's label form and puts the focus into it, from any page: Maintenance shown, its card unfolded. */
function openKey(uuid: string): void {
  if (!isShown("maint")) showView("maint");
  showCard("sys-server-backups");
  focusForm(keyFormKey(uuid));
}

/**
 * LabelForm is a key's label as the owner changes it in place (Block
 * 14): a settings form of its own, the field's draft against the label
 * stored, Reset and Save the label, off while it is as stored; an empty
 * label names the key by its fingerprint. Remove is in the row's menu ⋯, and
 * the form's buttons are off (held) while its question is sent. The field has no maxLength: the browser
 * counts UTF-16 units, the server characters, and its refusal says the
 * limit (server_backup_key_label_bad); so does Add a key's.
 */
function LabelForm({ k, held }: { k: ServerBackupKey; held: boolean }) {
  useLook();
  const uuid = k.uuid || "";
  const form = useForm({ key: keyFormKey(uuid), name: { key: "serverbackup.key.formName", args: { name: keyName(k) } }, open: () => openKey(uuid) });
  const label = useDraft(k.label || "", (v) => v.trim(), form.place("label"));
  form.track(label.changed, [label]);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (!label.changed) return;
    const v = label.value.trim();
    form.save(() => saveKeyLabel(k, v));
  };
  return (
    <form {...form.props} class="sb-key-label-form" onSubmit={submit}>
      <TextField label={t("serverbackup.key.label")} id={"sb-key-" + uuid + "-label"} name="label" placeholder={k.fingerprint}
        hint={t("serverbackup.key.labelHint")} draft={label} />
      <FormFooter submit={t("serverbackup.key.saveLabel")} look={form.look} reset={form.reset} off={!label.changed} held={held} />
    </form>
  );
}

/**
 * KeyRow is a key: its label, kind and fingerprint with its public key's copy
 * and, for the owner, its menu ⋯ at the right end of the first line, holding
 * Remove, which asks first, under ⋯; pending, until when, the key made and its
 * confirmation; for the owner its label's form. A key that goes with the focus
 * in it, on ⋯ or in its question, gives the focus to the next key's ⋯, else the
 * one before's, else to Add a key or the title of the keys (useHandover).
 */
function KeyRow({ k }: { k: ServerBackupKey }) {
  useLook();
  const owner = ownerOf();
  const ask = useAsk<HTMLElement>();
  const row = useRef<HTMLLIElement>(null);
  useHandover(row, { dots: ":scope > .sb-row-head > details.dots > summary", fallback: () => [document.getElementById("sb-key-add"), document.getElementById("sb-keys-h")] });
  const made = card.made && card.made.uuid === k.uuid ? card.made : null;
  return (
    <li ref={row} class="sb-key" data-uuid={k.uuid}>
      <div class="sb-row-head">
        <span class="sb-key-what">
          <span class="panel-name">{keyName(k)}</span>
          <Badge kind="mode" text={t("serverbackup.key.kind." + k.kind)} />
          {k.pending && <Badge kind="warn" text={t("serverbackup.key.pendingBadge")} />}
        </span>
        <Dots cls="sb-key-menu" summaryCls="sb-key-menu-sum" summaryRef={ask.ref} busy={ask.sending.busy} label={t("serverbackup.key.menuLabel", { name: keyName(k) })}>
          {owner && <MenuItem cls="sb-key-remove" label={t("serverbackup.key.remove")} disabled={ask.sending.busy} onClick={ask.ask} />}
        </Dots>
      </div>
      <p class="muted small sb-key-fp">
        <span class="mono">{k.fingerprint}</span> <CopyIcon get={() => k.recipient || ""} label={t("serverbackup.key.copyRecipient", { name: keyName(k) })} />
      </p>
      {k.pending && k.expires_at && <p class="small sb-key-pending">{t("serverbackup.key.pending", { when: fmtWhen(k.expires_at) })}</p>}
      {made && <MadeKey k={k} made={made} />}
      {k.pending && owner && <Confirm k={k} />}
      {owner && <LabelForm k={k} held={ask.sending.busy} />}
      {owner && ask.asking && (
        <Question ask={ask} kind="warning" text={t("serverbackup.key.removeAsk", { name: keyName(k) })} yes={t("serverbackup.key.remove")} onYes={async () => {
          if (!(await removeKey(k))) ask.done();
        }} />
      )}
    </li>
  );
}

/**
 * offKind is the kind of key made that the box's keys no longer take,
 * "" while none is set: classic beside post-quantum keys, post-quantum
 * beside classic ones, an ssh-ed25519 key among them (D17-C).
 */
function offKind(keys: ServerBackupKey[]): string {
  if (!keys.length) return "";
  return keys.some((k) => k.kind === "pq") ? "classic" : "pq";
}

/** NewKey is the form that adds a key: its label, then the way, a key made of one kind or a public key pasted, each with its line; the kind the box's keys no longer take off, the line saying why. */
function NewKey() {
  useLook();
  // the kind the keys set take, so that the box's keys stay of one kind (D17-C); post-quantum where none is set, and
  // the other kind where the one chosen is no longer taken (the keys read after the form opened)
  const off = offKind(sb.keys);
  const [chosen, setWay] = useState("");
  const way = chosen && chosen !== off ? chosen : off === "pq" ? "classic" : "pq";
  const [label, setLabel] = useState("");
  const [recipient, setRecipient] = useState("");
  const add = useBusy();
  const submit = (ev: Event) => {
    ev.preventDefault();
    void add.run(() => addKey(label.trim(), way, recipient.trim())).then((ok) => {
      if (ok) card.addingKey = false;
    });
  };
  return (
    <form class="panel sb-key-form" onSubmit={submit}>
      <TextField label={t("serverbackup.key.label")} id="sb-key-label" name="label" placeholder={t("serverbackup.key.labelPlaceholder")}
        hint={way === "paste" ? t("serverbackup.key.labelFromComment") : undefined} value={label} set={setLabel} />
      <Select label={t("serverbackup.key.way")} id="sb-key-way" name="way" wide value={way} onChange={setWay}
        hint={t("serverbackup.key.line." + way) + (off ? " " + t("serverbackup.key.off." + off) : "")} hintId="sb-key-way-line"
        options={[["pq", t("serverbackup.key.way.pq"), off === "pq"], ["classic", t("serverbackup.key.way.classic"), off === "classic"], ["paste", t("serverbackup.key.way.paste")]]} />
      {way === "paste" && (
        <TextField label={t("serverbackup.key.recipient")} id="sb-key-recipient" name="recipient" inputCls="mono" required placeholder="age1…"
          value={recipient} set={setRecipient} />
      )}
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" onClick={() => { card.addingKey = false; }}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", add.busy)}>{t(way === "paste" ? "serverbackup.key.addOne" : "serverbackup.key.make")}</button>
        </span>
      </div>
    </form>
  );
}

/** Keys is the keys' part of the card: what a key is for, the rows, the form that adds one for the owner, and the line. */
export function Keys() {
  useLook();
  const owner = ownerOf();
  const keys = sb.keys;
  return (
    <section class="sb-group sb-keys" aria-labelledby="sb-keys-h">
      <GroupTitle id="sb-keys-h" title={t("serverbackup.keys")} />
      <p class="muted small">{t("serverbackup.keysText")}</p>
      {sb.keysLoaded && !keys.length && <p class="muted small sb-keys-none">{t("serverbackup.keysNone")}</p>}
      <ul class="sb-key-list">{keys.map((k) => <KeyRow key={k.uuid} k={k} />)}</ul>
      {owner ? (
        <Adder id="sb-key-add" formId="sb-key-new" label={t("serverbackup.key.add")} shown={card.addingKey} set={(v) => { card.addingKey = v; }}>
          <NewKey />
        </Adder>
      ) : <p class="muted small">{t("serverbackup.key.ownerOnly")}</p>}
      <ResultLine id="sb-keys-msg" cls="small cubes-msg" role="status" res={card.keys} />
    </section>
  );
}
