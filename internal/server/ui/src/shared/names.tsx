// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/names.tsx
 *
 * The name field of a room, a device, an apartment and a role, with the
 * names it has in other languages (AP Apartments v1.4, Block 6, D20-A): the
 * name input itself edits the stored name (stored_name), and under it a
 * button with a globe, "Translations: n of m", shows and hides one row per
 * language the setting labels.languages lists (GET /api/v1/me gives the
 * list as label_languages, so that a user who may rename but not read the
 * settings sees it), each row with its code and a text field. The button
 * is hidden while the list is empty, and for a user without the target's
 * label capability. A target's labels are read by GET …/labels once, as
 * its field is first drawn, so that the count is known, and again after a
 * write; a poll reads nothing. The rows' texts are drafts of their own, kept
 * in the form like the name's (useDraft, forms.ts); the form's own save writes
 * the changed rows after the name, each as a PUT …/labels/{lang} (save).
 * A row's delete button removes its label at once, after a warning
 * Question under the button. A label cannot be emptied by its text: an
 * emptied row is refused and says to delete. A narrowing of the list shows
 * no row for the languages it dropped, and deletes nothing.
 * There is no row for the label of no language ("default"): that stays an
 * API's label, except for a target with base (a heating unit's names, AP
 * HeatSource v1.3, D46-A), whose stored name the page edits as that label:
 * its labels are read with no language listed too, baseDraft is its text,
 * and save writes it first, an emptied one removed.
 */

import { useEffect } from "preact/hooks";
import { ResultLine } from "./badge";
import type { Outcome } from "./action";
import { type Draft, type Limit, TextField, useDraft } from "./field";
import type { Form } from "./forms";
import { Icon } from "./icon";
import { liveMap } from "./live";
import { can, me } from "./me";
import { byteLength, LABEL_BYTES } from "./name";
import { Question, useAsk } from "./question";
import { session, stillSession } from "./session";

/** A target's labels as the page last read them, by its route: the labels by language, whether its rows are open, and how its last delete went. */
interface Entry {
  /** The session's number it was read in: one of another session is as none. */
  session: number;
  /** The labels by language, null until read. */
  stored: Record<string, string> | null;
  open: boolean;
  loading: boolean;
  /** The number of the newest read: an older answer that comes late is dropped. */
  seq: number;
  /** Why the labels could not be read. */
  error: string;
  said: Outcome | null;
}

const entries = liveMap<Entry>(() => ({ session: -1, stored: null, open: false, loading: false, seq: 0, error: "", said: null }));

const NONE: Record<string, string> = {};

/** The route and the capability of the target a name field is of; its route is …/labels's parent. */
export interface LabelTarget {
  /** The target's API path, "api/v1/cubes/{sn}/rooms/{id}". */
  path: string;
  /** The capability its labels need: rename, apartments or roles. */
  cap: string;
  /** The target has no stored name of its own: its label "default" is edited as one (baseDraft). */
  base?: boolean;
  /** Reads the page's own data of the target again (the rooms, the roles, the apartments), so that a label in the page's language shows at once; the region gives it, shared/ knows none. */
  reload?: () => Promise<unknown> | void;
}

/** What useLabels gives the form and its name field. */
export interface Labels {
  /** The globe is drawn: languages are listed, the user holds the capability and the target has labels. */
  on: boolean;
  /** A row or the base label differs from the stored one, or is refused. */
  changed: boolean;
  /** A row of a language does, which keeps the rows open. */
  rowsChanged: boolean;
  /** The base label's draft, "" for none; only with target.base. */
  baseDraft: Draft<string>;
  /** The stored labels once read, null before; why they could not be read. */
  stored: Record<string, string> | null;
  error: string;
  /** A row is refused: emptied, or over LABEL_BYTES. The form's Save stays off. */
  invalid: boolean;
  /** For form.track: takes the stored labels into the rows. */
  taker: { take(): void };
  /** The rows' drafts, kept in the form. */
  draft: Draft<Record<string, string>>;
  /**
   * save writes every changed row (PUT …/labels/{lang}), in the order of the
   * list, and reads the labels again; null where there is nothing to write.
   * A row refused stops it and says which; those written stay written.
   */
  save(): Promise<{ ok: boolean; text: string } | null>;
  /** The state of the globe and the rows. */
  languages: string[];
  target: LabelTarget | null;
  /** Internal: the target's entry, the rows' draw. */
  entry: Entry | null;
  setRow(lang: string, text: string): void;
  remove(lang: string): Promise<boolean>;
}

/** languageName is a label language's own name. */
function languageName(code: string): string {
  return (LANGUAGE_NAMES as Record<string, string>)[code] || code;
}

/** rowsNorm is how the rows' draft compares: the listed languages' texts, trimmed. */
const rowsNorm = (langs: string[]) => (v: Record<string, string>) => JSON.stringify(langs.map((l) => (v[l] ?? "").trim()));

let reads = 0;

/** forgetLabels forgets every target's labels, at a sign-out. */
export function forgetLabels(): void {
  entries.clear();
}

/** load reads a target's labels; the newest read wins, and what an earlier session read is dropped first. */
async function load(path: string, e: Entry): Promise<void> {
  const n = session();
  if (e.session !== n) {
    e.stored = null;
    e.open = false;
    e.said = null;
  }
  const mine = ++reads;
  e.seq = mine;
  e.loading = true;
  e.error = "";
  try {
    const res = await api<{ labels?: Record<string, string> } | null>("GET", path + "/labels");
    if (!stillSession(n) || e.seq !== mine) return;
    e.stored = res?.labels || {};
    e.session = n;
  } catch (err) {
    if (!stillSession(n) || e.seq !== mine) return;
    e.stored = null;
    e.error = (err as Error).message;
    e.session = n;
  } finally {
    if (e.seq === mine) e.loading = false;
  }
}

/**
 * useLabels is the labels of a form's target for its name field: target is
 * null where the target has none (the virtual wall thermostat, a built-in
 * name field that is off). The rows' draft is kept in form under "labels"; the form
 * passes taker to track beside its other drafts, and off and invalid to its
 * Save, and calls save after its own request.
 */
export function useLabels(form: Form, target: LabelTarget | null): Labels {
  const languages = me.value?.label_languages ?? [];
  const mayRead = !!target && (languages.length > 0 || !!target.base) && can(target.cap);
  const on = mayRead && languages.length > 0;
  const e = mayRead && target ? entries.of(target.path) : null;
  const fresh = !!e && e.session === session();
  const stored = (fresh ? e.stored : null) ?? NONE;
  const draft = useDraft<Record<string, string>>(stored, rowsNorm(languages), form.place<Record<string, string>>("labels"));
  const storedBase = stored.default ?? "";
  const baseDraft = useDraft(storedBase, (v: string) => v.trim(), form.place<string>("base"));
  const base = baseDraft.value.trim();
  const baseWrites = !!target?.base && fresh && !!e.stored && base !== storedBase;
  const baseLong = !!target?.base && byteLength(base) > LABEL_BYTES;
  // read once as the field is first drawn, again where the session is another
  useEffect(() => {
    if (e && target && (!fresh || (!e.stored && !e.error)) && !e.loading) void load(target.path, e);
  });
  const typed = (l: string) => (draft.value[l] ?? "").trim();
  const was = (l: string) => stored[l] ?? "";
  const writes = on && fresh && e.stored ? languages.filter((l) => typed(l) !== "" && typed(l) !== was(l)) : [];
  const emptied = on ? languages.filter((l) => was(l) !== "" && typed(l) === "") : [];
  const long = on ? languages.filter((l) => byteLength(typed(l)) > LABEL_BYTES) : [];
  const taker = {
    take() {
      const en = target && entries.of(target.path);
      const now = (en && en.session === session() ? en.stored : null) || {};
      draft.set({ ...now });
      baseDraft.set(now.default ?? "");
    },
  };
  return {
    on,
    changed: baseWrites || writes.length + emptied.length > 0,
    rowsChanged: writes.length + emptied.length > 0,
    invalid: baseLong || emptied.length + long.length > 0,
    baseDraft,
    stored: fresh ? e.stored : null,
    error: fresh ? e.error : "",
    taker,
    draft,
    languages,
    target,
    entry: e,
    setRow: (lang, text) => draft.set({ ...draft.value, [lang]: text }),
    async save() {
      if (!target || !e || (writes.length === 0 && !baseWrites)) return null;
      const n = session();
      if (baseWrites) {
        try {
          if (base) await api("PUT", target.path + "/labels/default", { label: base });
          else await api("DELETE", target.path + "/labels/default");
        } catch (err) {
          if (!stillSession(n)) return { ok: false, text: "" };
          return { ok: false, text: (err as Error).message };
        }
      }
      for (const l of writes) {
        try {
          await api("PUT", target.path + "/labels/" + l, { label: typed(l) });
        } catch (err) {
          if (!stillSession(n)) return { ok: false, text: "" };
          await load(target.path, e);
          await target.reload?.();
          return { ok: false, text: t("names.failed", { language: languageName(l), error: (err as Error).message }) };
        }
      }
      if (!stillSession(n)) return { ok: false, text: "" };
      await load(target.path, e);
      await target.reload?.();
      return { ok: true, text: writes.length ? t("names.saved", { languages: writes.map(languageName).join(", ") }) : "" };
    },
    async remove(lang) {
      if (!target || !e) return false;
      const n = session();
      try {
        await api("DELETE", target.path + "/labels/" + lang);
      } catch (err) {
        if (stillSession(n)) e.said = { text: t("names.removeFailed", { language: languageName(lang), error: (err as Error).message }), ok: false };
        return false;
      }
      if (!stillSession(n)) return false;
      await load(target.path, e);
      await target.reload?.();
      draft.set({ ...draft.value, [lang]: "" });
      e.said = { text: t("names.removed", { language: languageName(lang) }), ok: true };
      return true;
    },
  };
}

/**
 * NameField is a name's text field (TextField, with its draft) and, under it,
 * the globe button and the rows of its translations (labels, useLabels);
 * the other props are TextField's.
 */
export function NameField({ labels, label, id, name, help, cls, maxLength, required, placeholder, disabled, hint, draft, limit }: {
  labels: Labels;
  label: string;
  id: string;
  name?: string;
  help?: string;
  cls?: string;
  maxLength?: number;
  required?: boolean;
  placeholder?: string;
  disabled?: boolean;
  hint?: string;
  draft: Draft<string>;
  limit?: Limit;
}) {
  return (
    <>
      <TextField label={label} id={id} name={name} help={help} cls={cls} maxLength={maxLength} required={required} placeholder={placeholder} disabled={disabled}
        hint={hint} limit={limit} draft={draft} />
      {labels.on && <Translations labels={labels} id={id} />}
    </>
  );
}

/** Translations is the globe button and, under it while open, a row per listed language. */
function Translations({ labels, id }: { labels: Labels; id: string }) {
  const e = labels.entry as Entry;
  const fresh = e.session === session();
  const stored = (fresh ? e.stored : null) ?? NONE;
  const known = fresh && !!e.stored;
  const m = labels.languages.length;
  const n = labels.languages.filter((l) => !!stored[l]).length;
  // a row with a change stays in sight: no change is out of sight
  const open = (fresh && e.open) || labels.rowsChanged;
  return (
    <div class="name-translations" data-for={id}>
      <button type="button" class="name-globe" id={id + "-globe"} aria-expanded={open} aria-controls={id + "-rows"}
        title={labels.rowsChanged ? t("names.keepOpen") : undefined}
        onClick={() => {
          // rows with a change stay open: no change is out of sight (as a role's capabilities fold)
          if (labels.rowsChanged) return;
          e.open = !open;
          if (e.error) e.error = ""; // a read that failed is tried again
        }}>
        <Icon symbol="icon-globe" cls="ni" />
        <span class="name-globe-text">{known ? t("names.button", { n, m }) : t("names.buttonUnread", { m })}</span>
      </button>
      {open && (
        <div id={id + "-rows"} class="name-rows" role="group" aria-label={t("names.rows")}>
          {fresh && e.error && <p class="small warn-text name-error" role="status">{t("names.readFailed", { error: e.error })}</p>}
          {labels.languages.map((l) => <LabelRow key={l} labels={labels} id={id} lang={l} stored={stored} known={known} />)}
          <ResultLine id={id + "-msg"} cls="small cubes-msg name-msg" role="status" res={fresh ? e.said : null} kept />
        </div>
      )}
    </div>
  );
}

/** LabelRow is a language's row: its code, its text field and, where a label is stored, its delete button, which asks first. */
function LabelRow({ labels, id, lang, stored, known }: { labels: Labels; id: string; lang: string; stored: Record<string, string>; known: boolean }) {
  const ask = useAsk<HTMLButtonElement>();
  const text = labels.draft.value[lang] ?? "";
  const has = !!stored[lang];
  const emptied = has && text.trim() === "";
  const long = byteLength(text.trim()) > LABEL_BYTES;
  const limit: Limit = { text: t(emptied ? "names.rowEmpty" : "names.rowLong", { n: LABEL_BYTES }), over: emptied || long, cls: "name-limit" };
  const language = languageName(lang);
  return (
    <div class="name-row" data-lang={lang}>
      <TextField label={lang} id={id + "-" + lang} name={"label-" + lang} wide={false} cls="name-row-field" inputCls="name-row-input" placeholder={t("names.placeholder", { language })}
        disabled={!known} limit={limit} value={text} set={(v) => labels.setRow(lang, v)} />
      {has && (
        <button type="button" class="name-remove" ref={ask.ref} aria-label={t("names.removeLabel", { language })} disabled={ask.sending.busy} onClick={ask.ask}>{t("names.remove")}</button>
      )}
      {ask.asking && (
        <Question ask={ask} kind="warning" text={t("names.removeConfirm", { language, label: stored[lang] })} yes={t("names.remove")} onYes={async () => {
          const gone = await labels.remove(lang);
          ask.done(!gone);
          // its button is gone with the label: the focus goes to the row's field
          if (gone) document.getElementById(id + "-" + lang)?.focus();
        }} />
      )}
    </div>
  );
}
