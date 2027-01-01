// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/lives.tsx
 *
 * The device's lives as parts (AP Apartments v1.4, Block 3; docs/api-v1.md,
 * "Device lives"): the boxes that Replaces…, Restore settings and the life
 * history, items of a device's ⋯ menu, open under its row (rooms) or under
 * its card (the pairing), and the prompts that a re-paired or a newly
 * paired device asks (LifePrompts). A box shows the route's preview with the shared
 * PlanPreview and asks before it runs, as the repair box does, but keeps
 * its own gate: the replacement's is structure, the restore's configure,
 * not repair (D32-A). A box's state is kept by its scope, live, so that a
 * row that follows data never closes a box or drops what is chosen in it.
 * The replacement asks first which device the new one replaces, among the
 * lives the server offers (GET …/predecessors, D48-A: its Cube, its type
 * family, each with its state), and what happens to that one, "out of its
 * room" or "off the Cube", none preselected, then shows the preview, then
 * asks a warning for both choices (D33-A); a changed choice reads the
 * preview again and asks again. That is for an active predecessor, and an
 * unpaired one, whose removal stopped halfway, which "off the Cube"
 * completes; an ended or a hidden one has nothing to choose and is
 * linked by POST …/life with replaces, after a question: a hidden one's
 * life ends with it (a warning), an ended one's does not (normal).
 */

import { GroupTitle } from "./grouptitle";
import { signal } from "@preact/signals";
import { useEffect, useState } from "preact/hooks";
import type { Device, DeviceDetail, DeviceLifeEntry, DevicePredecessor, RepairPlan, RepairResult } from "../api";
import type { Outcome } from "./action";
import { Notice, ResultLine } from "./badge";
import { Select } from "./field";
import { useLang } from "./lang";
import { live } from "./live";
import { can } from "./me";
import { cubePath } from "./path";
import { PlanPreview, repairCost, repairOutcome } from "./preview";
import { busyProps, BusyButton, type Kind } from "./question";
import { useLock } from "./runlock";
import { session, stillSession } from "./session";
import { fmtShortTime } from "./time";

/** What a box is for: the replacement of another device by this one, the restore of the settings of the life it continues, or the list of the device's lives. */
export type LifeKind = "replace" | "restore" | "history";

/**
 * A box's content, live: its state, "idle" (the replacement waits for
 * what it asks), "loading" (a preview is being read), "ready" (its
 * preview), "none" (the preview's refusal, or why it has nothing to do,
 * error) and "running"; the preview, the outcome of the last run, the
 * question open under Run… and the lines' fold (PlanState); the
 * replacement's choices: the uuid of the life it replaces (pick, one of
 * the candidates the server offers), what happens to it (choice, none
 * until chosen); the history's lives; and seq, which numbers the reads so
 * that the answer of one that a change has passed is dropped.
 */
interface Item {
  state: "idle" | "loading" | "ready" | "none" | "running";
  preview: RepairPlan | null;
  error: string;
  result: Outcome | null;
  ask: "" | "confirm" | "warn" | "again";
  lines: boolean;
  pick: string;
  choice: "" | "room0" | "remove";
  lives: DeviceLifeEntry[];
  seq: number;
}

/** Where a box is drawn: under a device's row (rooms), or under its card (the pairing's). A device's box is drawn in one place at a time, so that its ids and its radio group are one. */
export type LifePlace = "row" | "card";

/** An open box: its scope, where it is drawn, its kind, the Cube and the device. */
interface Box {
  scope: string;
  at: LifePlace;
  kind: LifeKind;
  serial: string;
  dev: Device;
  item: Item;
}

/** The open boxes by scope; a closed box is forgotten. */
const boxes = signal<Record<string, Box>>({});

/** lifeScope is the scope of a device's box of a kind: its Cube, its radio address and the kind. */
export function lifeScope(serial: string, rf: string, kind: LifeKind): string {
  return serial + "|life|" + rf + "|" + kind;
}

/** lifeOpen says whether the box of scope is open; read in a part's drawing, it follows the box. */
export function lifeOpen(scope: string): boolean {
  return !!boxes.value[scope];
}

/** deviceApi is the API path of a device of a Cube, by its serial where it has one. */
function deviceApi(serial: string, d: Device): string {
  return cubePath(serial) + "/devices/" + encodeURIComponent(d.serial || d.rf_address);
}

/** The lives each device may replace, as the server offers them, by its Cube and radio address; absent until read. */
const candidates = signal<Record<string, DevicePredecessor[] | undefined>>({});

/** Counts what changes the candidates: a replacement or a link that went through. */
const lifeEpoch = signal(0);

/** candidatesKey is a device's key in candidates. */
function candidatesKey(serial: string, d: Device): string {
  return serial + "|" + d.rf_address;
}

/** candidatesOf is the lives dev may replace, as last read (undefined before it was); read in a part's drawing, it follows the read. */
export function candidatesOf(serial: string, dev: Device): DevicePredecessor[] | undefined {
  return candidates.value[candidatesKey(serial, dev)];
}

/** readCandidates reads the lives dev may replace (GET …/predecessors) into candidates, and says the reason where it cannot (the Cube's greeting not complete, no life in the store yet). */
export async function readCandidates(serial: string, dev: Device): Promise<string> {
  const n = session();
  try {
    const r = await api<{ predecessors: DevicePredecessor[] }>("GET", deviceApi(serial, dev) + "/predecessors");
    if (stillSession(n)) {
      const list = r.predecessors || [];
      candidates.value = { ...candidates.value, [candidatesKey(serial, dev)]: list };
      // a life the box had picked that the server no longer offers is no pick: nothing of it is asked or previewed
      for (const box of Object.values(boxes.value)) {
        if (box.kind === "replace" && box.serial === serial && box.dev.rf_address === dev.rf_address && box.item.pick && !list.some((c) => c.uuid === box.item.pick)) {
          pickDevice(box, "");
        }
      }
    }
    return "";
  } catch (e) {
    return (e as Error).message;
  }
}

/**
 * useCandidates is the lives dev may replace, as the server offers them,
 * for a part that needs to know whether there are any (the greyed
 * Replaces…, the pairing's second question): read where wanted and again
 * where stamp changes (what the answer depends on: the Cube's devices) or
 * a replacement went through; undefined before it is read, and where it
 * cannot be.
 */
export function useCandidates(serial: string, dev: Device, wanted: boolean, stamp: string): DevicePredecessor[] | undefined {
  const epoch = lifeEpoch.value;
  const known = candidates.value[candidatesKey(serial, dev)];
  // biome-ignore lint/correctness/useExhaustiveDependencies: dev is a new object at every report; its address is what the read is for
  useEffect(() => {
    if (wanted) void readCandidates(serial, dev);
  }, [serial, dev.rf_address, wanted, stamp, epoch]);
  return wanted ? known : undefined;
}

/** cubeNamed is a Cube as the page names it: its name, its serial where it has none or the page does not know it. */
function cubeNamed(serial: string): string {
  return state.cubes.find((c) => c.serial === serial)?.name || serial;
}

/** candidateName is a candidate's name: the one the Cube held for it, its type where it had none, and its Cube where that is not the device's own (own), as lives of every Cube are offered. */
function candidateName(c: DevicePredecessor, own: string): string {
  const name = c.name || t("device.unnamed") + " · " + typeName(c.type);
  return c.cube && c.cube !== own ? t("life.otherCube", { name, cube: cubeNamed(c.cube) }) : name;
}

/** candidateLabel is a candidate in the choice: its name, its state and, for an ended one, its end. */
function candidateLabel(c: DevicePredecessor, own: string): string {
  const name = candidateName(c, own);
  const state = t("life.state." + c.state);
  return c.state === "ended" && c.ended_at ? t("life.candidateEnded", { name, state, ended: fmtShortTime(Date.parse(c.ended_at)) }) : t("life.candidate", { name, state });
}

/**
 * toggleLife opens the box of scope at a place, or closes it where it is
 * open there; a box open at the other place moves here with what is
 * chosen in it. A replacement reads its candidates and waits for the
 * choices, a restore reads its preview, the history its lives.
 */
export function toggleLife(scope: string, kind: LifeKind, serial: string, dev: Device, at: LifePlace = "row"): void {
  const all = { ...boxes.value };
  const was = all[scope];
  if (was) {
    if (was.at === at) delete all[scope];
    else all[scope] = { ...was, at };
    boxes.value = all;
    return;
  }
  const item = live<Item>({ state: "idle", preview: null, error: "", result: null, ask: "", lines: false, pick: "", choice: "", lives: [], seq: 0 });
  const box: Box = { scope, at, kind, serial, dev, item };
  all[scope] = box;
  boxes.value = all;
  if (kind === "restore") void loadPreview(box);
  else if (kind === "replace") void loadCandidates(box);
  else void loadHistory(box);
}

/** forgetLives closes every box: at a sign-out, so that the next user finds nothing of the last one's. */
export function forgetLives(): void {
  boxes.value = {};
  candidates.value = {};
}

/** open says whether box is still the one open for its scope (it may have moved to the other place, which keeps its item). */
function open(box: Box): boolean {
  return boxes.peek()[box.scope]?.item === box.item;
}

/** why is the text of a refusal or of what a preview has nothing to do for, in the page's language by its code and params. */
function why(box: Box, text: string, p: RepairPlan): string {
  return refusalText({ error: text, code: p.code, params: p.params }, box.serial);
}

/** The radio route's end of each kind that has one. */
const ROUTE: Record<"replace" | "restore", string> = { replace: "/life/replace", restore: "/life/restore" };

/** query is the replacement's query: the life it replaces and, for an active, a hidden_in_room or an unpaired one, what happens to it. */
function query(box: Box): string {
  const it = box.item;
  return box.kind === "replace" ? "?replaces=" + encodeURIComponent(it.pick) + (it.choice ? "&predecessor=" + it.choice : "") : "";
}

/** chosenOf is the candidate the replacement's box has picked, where the server still offers it. */
function chosenOf(box: Box): DevicePredecessor | undefined {
  return candidates.value[candidatesKey(box.serial, box.dev)]?.find((c) => c.uuid === box.item.pick);
}

/** needsChoice says whether the picked life is one that still holds its place on its Cube, an active one, one on the hidden list that is still in its room or an unpaired one: what happens to it is chosen before the preview. */
function needsChoice(c: DevicePredecessor | undefined): boolean {
  return c?.state === "active" || c?.state === "hidden_in_room" || c?.state === "unpaired";
}

/** loadCandidates reads the lives the box's device may replace afresh, as the box opens; a read that fails says why where the choice would be. */
async function loadCandidates(box: Box): Promise<void> {
  const it = box.item;
  const seq = ++it.seq;
  it.state = "loading";
  const n = session();
  const failed = await readCandidates(box.serial, box.dev);
  if (!stillSession(n) || seq !== it.seq || !open(box)) return;
  it.error = failed;
  it.state = failed ? "none" : "idle";
}

/** loadHistory reads the lives of the box's device, across the Cubes, as the box opens. */
async function loadHistory(box: Box): Promise<void> {
  const it = box.item;
  it.state = "loading";
  const n = session();
  try {
    const r = await api<{ lives: DeviceLifeEntry[] }>("GET", deviceApi(box.serial, box.dev) + "/lives");
    if (!stillSession(n) || !open(box)) return;
    it.lives = r.lives || [];
    it.state = "ready";
  } catch (e) {
    if (!stillSession(n) || !open(box)) return;
    it.error = (e as Error).message;
    it.state = "none";
  }
}

/**
 * loadPreview reads the box's preview: a restore's at once, a
 * replacement's once it has the life it replaces and the choice. The
 * question is gone with the preview it asked about: read again, Run…
 * asks again about the new one. A read that a change has passed, or of a
 * box closed meanwhile, is dropped.
 */
async function loadPreview(box: Box): Promise<void> {
  const it = box.item;
  const seq = ++it.seq;
  it.ask = "";
  if (box.kind === "replace" && (!it.pick || (needsChoice(chosenOf(box)) && !it.choice))) {
    it.preview = null;
    it.state = "idle";
    return;
  }
  it.state = "loading";
  const n = session();
  try {
    const p = await api<RepairPlan>("GET", deviceApi(box.serial, box.dev) + ROUTE[box.kind as "replace" | "restore"] + query(box));
    if (!stillSession(n) || seq !== it.seq || !open(box)) return;
    it.preview = p;
    if (p.nothing) {
      it.error = why(box, p.nothing, p);
      it.state = "none";
    } else {
      it.state = "ready";
    }
  } catch (e) {
    if (!stillSession(n) || seq !== it.seq || !open(box)) return;
    it.preview = null;
    it.error = (e as Error).message;
    it.state = "none";
  }
}

/** pickDevice takes the life the new device replaces, one of the candidates; what happens to it is chosen next, and for an ended or a hidden one there is nothing to choose: its preview is read at once. */
function pickDevice(box: Box, uuid: string): void {
  const it = box.item;
  it.seq++;
  it.pick = uuid;
  it.choice = "";
  it.ask = "";
  it.preview = null;
  it.result = null;
  it.state = "idle";
  if (uuid && !needsChoice(chosenOf(box))) void loadPreview(box);
}

/** runLife sends the box's run with its preview's plan, says how it went and, for a replacement, loads the rooms again. */
async function runLife(box: Box): Promise<void> {
  const it = box.item;
  const plan = it.preview?.plan || "";
  const q = query(box);
  it.state = "running";
  const n = session();
  let done = false;
  try {
    const res = await api<RepairResult>("POST", deviceApi(box.serial, box.dev) + ROUTE[box.kind as "replace" | "restore"] + (q ? q + "&" : "?") + "plan=" + encodeURIComponent(plan));
    if (!stillSession(n)) return;
    it.result = { text: repairOutcome(res), ok: true };
    done = true;
    forgetDetails(); // the settings and the life the page kept of the device are the old ones

  } catch (e) {
    if (!stillSession(n)) return;
    it.result = { text: (e as Error).message, ok: false };
  }
  if (done && box.kind === "replace") {
    // the device is in the other's room, and the other is out of its room or off the Cube
    it.preview = null;
    it.state = "idle";
    it.pick = "";
    it.choice = "";
    lifeEpoch.value++; // the lives it may replace are others now
    await loadRooms(box.serial).catch(() => {}); // the box's Cube, whichever is chosen by now
    return;
  }
  if (open(box)) await loadPreview(box);
}

/** The box's own classes: the capability its action needs, as the menu item has it; the history needs none (read). */
const NEEDS: Record<LifeKind, string> = { replace: " needs-structure", restore: " needs-configure", history: "" };

/** LifeBox is the box of scope while it is open, under what it is for; nothing while it is closed. */
export function LifeBox({ scope, at = "row" }: { scope: string; at?: LifePlace }) {
  useLang(); // its texts follow the page's language
  const box = boxes.value[scope];
  if (!box || box.at !== at) return null;
  const it = box.item;
  const name = deviceName(box.dev);
  const kind = box.kind;
  return (
    <div class={"panel repair-box life-box" + NEEDS[kind]} role="group" data-life={kind}>
      <GroupTitle title={t("life." + kind + "Title", { device: name })} end={(
        <button type="button" class="repair-close" aria-label={t("life.close")} onClick={() => toggleLife(scope, kind, box.serial, box.dev, at)}>
          {t("action.close")}
        </button>
      )} />
      <p class="muted small repair-help">{t("life." + kind + "Help")}</p>
      {it.result && <p class={"repair-result " + (it.result.ok ? "ok" : "bad")}>{it.result.text}</p>}
      {kind === "replace" && it.state !== "none" && <ReplaceChoices box={box} />}
      {it.state === "loading" && <p class="muted small">{t("repair.loading")}</p>}
      {it.state === "none" && <p class="muted small repair-none">{it.error}</p>}
      {kind === "history" && it.state === "ready" && <LifeHistory lives={it.lives} />}
      {kind !== "history" && (it.state === "ready" || it.state === "running") && it.preview && <LifePreview box={box} p={it.preview} />}
    </div>
  );
}

/** roomLabel is the room of a life: its name where the page has the rooms of that Cube, else its number. */
function roomLabel(r: { cube?: string; room_id?: number }): string {
  const known = r.cube ? roomOfCube(r.cube, r.room_id ?? 0)?.name : "";
  return known || t("log.room", { id: r.room_id ?? 0 });
}

/**
 * LifeHistory lists the lives of the device across the Cubes, oldest
 * first: its number, its Cube, its start and its end, its room, and what
 * links it to another: a replacement it made or that ended it (and how), a
 * re-pairing merged into another life, a re-pairing still waiting for an
 * answer.
 */
function LifeHistory({ lives }: { lives: DeviceLifeEntry[] }) {
  if (lives.length === 0) return <p class="muted small repair-none">{t("life.historyNone")}</p>;
  return (
    <ol class="life-history">
      {lives.map((l) => {
        const notes = [
          l.room ? t("life.historyRoom", { room: roomLabel(l.room) }) : "",
          l.replaces ? t("life.historyReplaces") : "",
          l.replaced_by ? t("life.historyReplacedBy", { how: t("life.replacedAs." + (l.replaced_as || "ended")) }) : "",
          l.merged_into ? t("life.historyMerged") : "",
          l.provisional ? t("life.historyProvisional") : "",
        ].filter((x) => x);
        return (
          <li key={l.uuid} class="life-entry" data-life-uuid={l.uuid}>
            <span class="life-entry-head">
              {t("life.historyLife", { life: l.life, cube: l.cube, from: fmtShortTime(Date.parse(l.started_at)), to: l.ended_at ? fmtShortTime(Date.parse(l.ended_at)) : t("life.historyNow") })}
            </span>
            {notes.length > 0 && <span class="life-entry-notes muted small">{notes.join(" · ")}</span>}
          </li>
        );
      })}
    </ol>
  );
}

/**
 * ReplaceChoices are the replacement's choices: the life the new device
 * replaces, among the candidates the server offers (each with its state),
 * and, for an active or an unpaired one, what happens to it, "out of its
 * room" or "off the Cube"; an unpaired one, whose removal stopped halfway,
 * has "off the Cube" alone. For an ended or a hidden one there is nothing
 * to choose: its preview follows at once. Neither choice is
 * preselected: a replacement is not run from a default.
 */
function ReplaceChoices({ box }: { box: Box }) {
  const it = box.item;
  const cands = candidates.value[candidatesKey(box.serial, box.dev)] || [];
  const chosen = cands.find((c) => c.uuid === it.pick);
  const direct = chosen && needsChoice(chosen) ? chosen : undefined;
  const name = "life-what-" + box.scope;
  return (
    <>
      <Select label={t("life.predecessor")} id={"life-pick-" + box.scope} name="replaces" wide value={it.pick}
        options={[["", t("life.pickPredecessor")], ...cands.map((c): [string, string] => [c.uuid, candidateLabel(c, box.serial)])]}
        onChange={(v) => pickDevice(box, v)} />
      {direct && (
        <fieldset class="life-choice">
          <legend>{t("life.choiceLegend")}</legend>
          <label>
            <input type="radio" name={name} value="room0" checked={it.choice === "room0"} disabled={direct.state === "unpaired"} onChange={() => chooseWhat(box, "room0")} /> <span>{t("life.choiceRoom0")}</span>
          </label>
          <label>
            <input type="radio" name={name} value="remove" checked={it.choice === "remove"} onChange={() => chooseWhat(box, "remove")} /> <span>{t("life.choiceRemove")}</span>
          </label>
          {direct.state === "unpaired" && <p class="muted small life-unpaired">{t("life.unpairedOnly")}</p>}
        </fieldset>
      )}
      {chosen && !direct && <p class="muted small life-link-help">{t("life.linkHelp." + chosen.state)}</p>}
    </>
  );
}

/** chooseWhat takes what happens to the replaced device and reads the preview again. */
function chooseWhat(box: Box, choice: "room0" | "remove"): void {
  box.item.choice = choice;
  void loadPreview(box);
}

/** roomOf names the room of a preview's offer: its name where the page has the Cube's rooms, else its number. */
function roomOf(box: Box, id: number): string {
  const r = roomOfCube(box.serial, id);
  return r?.name || t("log.room", { id });
}

/**
 * LifePreview is the box's preview, drawn by the shared PlanPreview: the
 * replacement's first says what the new device takes of the replaced one,
 * its name and its room, and asks its warning for both choices; the
 * restore's asks as a repair does.
 */
function LifePreview({ box, p }: { box: Box; p: RepairPlan }) {
  const it = box.item;
  // the restore of settings is held by a run and a restore alike, the replacement, a change of links, by a restore alone (the server)
  const lock = useLock(box.serial);
  const name = deviceName(box.dev);
  let takes = "";
  let question: { text: string; yes: string } | undefined;
  let kind: Kind = "warning";
  if (box.kind === "replace") {
    const offer = (p.details?.offer || {}) as { name?: string; room?: { room_id?: number } | null };
    const chosen = chosenOf(box);
    const old = chosen ? candidateName(chosen, box.serial) : name;
    takes = offer.room?.room_id
      ? t("life.takesRoom", { device: name, name: offer.name || "", room: roomOf(box, offer.room.room_id) })
      : t("life.takesName", { device: name, name: offer.name || "" });
    const cost = repairCost(p);
    // an ended life is no loss (normal), a hidden one's life ends with the link (a warning), as an active one's does
    const asks = needsChoice(chosen) ? (it.choice === "remove" ? "life.askRemove" : "life.askRoom0") : "life.ask." + (chosen?.state === "ended" ? "ended" : "hidden");
    question = { text: t(asks, { old, device: name, cost }), yes: t("life.replaceNow") };
    kind = chosen?.state === "ended" ? "normal" : "warning";
  }
  return (
    <>
      {takes && <p class="small life-takes">{takes}</p>}
      <PlanPreview p={p} st={it} what={t("life.restoreOpen")} kind={kind} question={question}
        refused={p.refused ? why(box, p.refused, p) : ""} lock={box.kind === "restore" || lock.restore ? lock : undefined}
        busy={it.state === "running"} run={() => runLife(box)} />
    </>
  );
}

/** How often the Cube's device list is read for a device that joined before the card gives up: about two minutes. */
const LISTED_TRIES = 60;

/**
 * whenListed waits until the Cube's device list names the device, and says
 * whether it did while still() holds. The server says `paired` before it
 * has read the device's configuration, and answers a read of the device
 * 404 until then. The list is read here rather than taken from the page's:
 * the page keeps none current for a Cube its stream does not follow.
 */
async function whenListed(serial: string, rf: string, still: () => boolean): Promise<boolean> {
  for (let i = 1; i <= LISTED_TRIES && still(); i++) {
    try {
      const list = (await api<Device[] | null>("GET", cubePath(serial) + "/devices?devices=real")) || [];
      if (list.some((d) => d.rf_address === rf)) return still();
    } catch {
      // read again, as where it does not name the device yet
    }
    await new Promise((done) => setTimeout(done, Math.min(500 * i, 2000)));
  }
  return false;
}

/**
 * LifePrompts are the two questions a device that has just been paired is
 * asked (the pairing's card; AP Apartments v1.4, Block 3, item 2), each
 * only where the server says they apply: "This device was here before",
 * for a re-pairing whose last life ended, which continues that life or
 * is kept as new (a role with pair), and "Does this device replace one?",
 * which opens the replacement's box (a role with structure) where the
 * server offers a life this device may replace. The life is read from the
 * device's detail when the card is drawn and again once an answer has
 * gone through or the device has been put into a room (placed), when the
 * store may have its life only now; each time once the Cube lists the
 * device (whenListed).
 */
export function LifePrompts({ serial, dev, placed }: { serial: string; dev: Device; placed?: boolean }) {
  useLang(); // its texts follow the page's language
  const [life, setLife] = useState<DeviceDetail["life"] | null>(null);
  const [result, setResult] = useState<Outcome | null>(null);
  const [again, setAgain] = useState(0);
  const scope = lifeScope(serial, dev.rf_address, "replace");
  // asked once the store has the device's life: before it the server has none to offer for, and the read is refused
  const asked = (useCandidates(serial, dev, can("structure") && !!life && !life.provisional, String(placed) + ":" + again)?.length || 0) > 0;
  // biome-ignore lint/correctness/useExhaustiveDependencies: dev is a new object at every report; its address is what the read is for
  useEffect(() => {
    let gone = false;
    const n = session();
    const still = () => !gone && stillSession(n);
    whenListed(serial, dev.rf_address, still).then((listed) => {
      if (!listed) return;
      api<DeviceDetail>("GET", deviceApi(serial, dev)).then((d) => {
        if (still()) setLife(d.life || null);
      }, () => {
        if (still()) setLife(null);
      });
    });
    return () => {
      gone = true;
    };
  }, [serial, dev.rf_address, again, placed]);
  const answer = async (body: { revive: number } | { new: true }, said: string) => {
    const n = session();
    try {
      await api("POST", deviceApi(serial, dev) + "/life", body);
      if (!stillSession(n)) return;
      forgetDetails(); // its life is no longer provisional
      setResult({ text: t(said, { device: deviceName(dev) }), ok: true });
      setAgain((x) => x + 1);
    } catch (e) {
      if (stillSession(n)) setResult({ text: (e as Error).message, ok: false });
    }
  };
  const back = life?.provisional ? life.revivable : undefined;
  return (
    <div class="life-prompts">
      {back && can("pair") && (
        <Notice cls="life-before needs-pair">
          <span>{t("life.before", { device: deviceName(dev), name: back.name || "–", ended: back.ended_at ? fmtShortTime(Date.parse(back.ended_at)) : "–" })}</span>
          <span class="actions">
            <BusyButton cls="life-continue" label={t("life.continue")} run={() => answer({ revive: back.life ?? 0 }, "life.continued")} />
            <BusyButton cls="life-new" label={t("life.asNew")} run={() => answer({ new: true }, "life.keptNew")} />
          </span>
        </Notice>
      )}
      {life && !life.provisional && asked && (
        <p class="life-replaces needs-structure">
          <span>{t("life.replacesAsk")}</span>{" "}
          <button type="button" {...busyProps("life-replaces-open", false)} aria-expanded={lifeOpen(scope) ? "true" : "false"}
            onClick={() => toggleLife(scope, "replace", serial, dev, "card")}>{t("life.replacesYes")}</button>
        </p>
      )}
      <ResultLine res={result} cls="small life-result" role="status" />
      <LifeBox scope={scope} at="card" />
    </div>
  );
}
