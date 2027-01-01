// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/sheets.tsx
 *
 * The apps' connect page's sheets as parts (AP AppPages v2.1, Block 25; their markup was connect.html's): the
 * fingerprint sheet (#fp-dialog), the question what a link names (#link-dialog), the move sheet (#move-dialog) and the
 * sign-in that confirms a new server (#signin-dialog, whose content is signin.tsx's), each a modal <dialog> drawn from its
 * signals into the page's #sheets (mountSheets, at the page's start). A module asks with askTrust, askLink, askMove,
 * askRemote or askSignIn, which are promises over these (trust.ts, link.ts, move.ts, signin.tsx): the sheet's signals are
 * set, the part opens the dialog in the drawing that shows it and gives the focus to its Cancel (Not now), the sign-in's to
 * the name, and the promise resolves: the fingerprint sheet and the link's true at the button that goes on, false at any other
 * close (Cancel, Escape, or Back, closeSheet), the move sheet "yes" or "no" for the button pressed and "" for Escape or
 * Back. The dialog's own close event ends the ask, as it did, and tells the app what is open (syncBack). A sheet whose
 * part throws while it draws, or whose dialog does not open, rejects its ask and shows nothing (Sheet.fail, Guard; AP
 * AppPages v2.2, Block 34), and draws anew at its next ask; with no ask under way the error goes to the console. What the
 * sheet drew last stays in it once it is closed, and is gone after a failure. The fingerprints are the shared part's
 * (shared/fingerprint.tsx), as Info's are.
 * One sheet is asked at a time and the others wait in the queue (queue.ts, AP AppPages v2.2, Block 33): each dialog's content
 * lies on a .sheet-card with a .sheet-waiting slot, where the open one shows a frame for each that waits and a line that says
 * how many (shared/sheetwait.tsx; drawn from the signal paintWaiting writes, Block 34).
 * The dialog is plain, not dialog.tsx's Modal: Back closes it through closeSheet before the floating boxes
 * (closeTop of back.ts), where a Modal joins their stack.
 */

import { type Signal, signal } from "@preact/signals";
import { Component, type ComponentChildren, Fragment, type RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Fingerprint } from "../shared/fingerprint";
import { tParts } from "../shared/lang";
import { usePageHold } from "../shared/pagehold";
import { mounter } from "../shared/region";
import { SheetWait } from "../shared/sheetwait";
import { TlsCommand } from "../shared/tlscommand";
import { syncBack } from "./back";
import { SignInBody, type SignInState } from "./signin";
import type { SheetId } from "./types";

/** One sheet: what it shows, whether it is asked, its dialog and the ask under way; A is what the ask is answered with. */
class Sheet<T, A = boolean> {
  /** What the sheet shows, the last asked even after it closes; null before the first ask and after a failure. */
  data: Signal<T | null> = signal(null);
  /** Whether it is asked: true from the ask, before the part opens the dialog; false from the dialog's close event (closed()) or a failure (fail()). */
  shown: Signal<boolean> = signal(false);
  /** The sheet's dialog, once drawn. */
  box: HTMLDialogElement | null = null;
  private none: A;
  private answer: A;
  private resolve: ((answer: A) => void) | null = null;
  private reject: ((e: unknown) => void) | null = null;
  /** True from a failure to the next ask: the sheet is not drawn meanwhile (Guard). */
  broken = false;
  /** Counts the failures: what is drawn after one is made anew. */
  failures = 0;
  /** Draws the sheet's Guard again. */
  redraw: () => void = () => {};
  /** The dialogs of failed asks, whose close event, still on its way, answers nothing. */
  private dead = new WeakSet<EventTarget>();

  /** none is the answer of a close that no button made: Cancel's, Escape's, Back's. */
  constructor(none: A) {
    this.none = none;
    this.answer = none;
  }

  /** ask shows what, and resolves what the button pressed answers, none at any other close. */
  ask(what: T): Promise<A> {
    return new Promise((resolve, reject) => {
      this.answer = this.none;
      this.resolve = resolve;
      this.reject = reject;
      this.data.value = what;
      this.shown.value = true;
      if (this.broken) {
        this.broken = false;
        this.redraw();
      }
    });
  }

  /** close closes the dialog, with the answer. */
  close(answer: A) {
    this.answer = answer;
    this.box?.close();
  }

  /** closed is the close event of the dialog from: the ask is answered and the app told what is open. */
  closed(from: EventTarget | null) {
    if (from && this.dead.has(from)) return;
    this.shown.value = false;
    const resolve = this.resolve;
    this.resolve = this.reject = null;
    resolve?.(this.answer);
    syncBack();
  }

  /**
   * fail ends the ask under way with e, never with an answer: a dialog left half open is closed, the sheet shows nothing and
   * is not drawn until it is asked again, and the app is told what is open. With no ask under way, e goes to the console.
   */
  fail(e: unknown) {
    const reject = this.reject;
    this.resolve = this.reject = null;
    const el = this.box;
    this.box = null;
    if (el) {
      this.dead.add(el);
      if (el.open) el.close();
    }
    this.broken = true;
    this.failures++;
    this.shown.value = false;
    this.data.value = null;
    this.redraw();
    if (reject) reject(e);
    else console.error(e);
    syncBack();
  }

  open(): boolean {
    return !!this.box?.open;
  }
}

/** What the fingerprint sheet draws (askTrust makes it): its title and text, the fingerprints, whether the new one is a CA key's. */
export interface TrustView {
  title: string;
  text: string;
  ca: boolean;
  /** The fingerprint trusted until now, "" or none for a first one. */
  old?: string;
  fresh?: string;
}

/** What the link sheet draws: the link's name and addresses as the link gives them. */
export interface LinkView {
  name: string;
  addresses: string[];
  /** The login name an invitation's link is for; absent for any other link. */
  user?: string;
}

/** What the move sheet draws: its title, none for a question that is its text alone, its text and its two buttons' words. */
export interface MoveView {
  title?: string;
  text: string;
  yes: string;
  no: string;
  /** The button that goes on goes against advice: amber (docs/use/web-basics.md, "Questions before an action"). */
  warn?: boolean;
}

/** The move sheet's answer: the button pressed, "" for Escape or Back. */
export type MoveAnswer = "yes" | "no" | "";

const trust = new Sheet<TrustView>(false);
const link = new Sheet<LinkView>(false);
const move = new Sheet<MoveView, MoveAnswer>("");
const signin = new Sheet<SignInState>(false);

/** showTrust asks the fingerprint sheet; it resolves true at Trust. */
export const showTrust = (v: TrustView) => trust.ask(v);
/** showLink asks the link sheet; it resolves true at Add. */
export const showLink = (v: LinkView) => link.ask(v);
/** showMove asks the move sheet; it resolves "yes" or "no" for the button pressed, "" for Escape or Back. */
export const showMove = (v: MoveView) => move.ask(v);
/** showSignIn asks the sign-in sheet (signin.tsx), which closeSignIn closes. */
export const showSignIn = (v: SignInState) => signin.ask(v);
export const closeSignIn = () => signin.close(false);

/** The sheet that has others waiting behind it, how many, and the asks that have joined the queue so far (queue.ts). */
const waiting = signal({ id: "" as SheetId | "", n: 0, joined: 0 });

/** paintWaiting tells the open sheet id that n others wait, and every sheet how many asks have joined, which pulse the frames. */
export function paintWaiting(id: SheetId | "", n: number, joined: number) {
  waiting.value = { id, n, joined };
}

/** sheetOpen reports whether a sheet is open, which Back closes (anyOpen); false while the part is not drawn. */
export function sheetOpen(): boolean {
  return trust.open() || move.open() || link.open() || signin.open();
}

/**
 * closeSheet closes the sheet that is open, the fingerprint sheet first, as its Cancel does, then the move sheet, as its
 * Not now does, then the link sheet, and reports whether one was open.
 */
export function closeSheet(): boolean {
  // held while the app checks the server: the Back is taken and nothing closes
  if (signin.open() && signin.data.peek()?.held.peek()) return true;
  for (const s of [trust, move, link, signin]) {
    if (s.open()) {
      s.box?.close();
      return true;
    }
  }
  return false;
}

/**
 * Guard is a sheet's error boundary: what throws in its drawing or in its effects fails the sheet (Sheet.fail), and the
 * sheet is left out until its next ask, which draws it anew.
 */
class Guard<T, A> extends Component<{ sheet: Sheet<T, A>; children: ComponentChildren }> {
  componentDidMount() {
    this.props.sheet.redraw = () => this.forceUpdate();
  }

  componentDidCatch(e: unknown) {
    // drawn again from here, which tells Preact that the error is taken care of
    this.props.sheet.redraw = () => this.forceUpdate();
    this.props.sheet.fail(e);
  }

  render() {
    const sheet = this.props.sheet;
    return sheet.broken ? null : <Fragment key={sheet.failures}>{this.props.children}</Fragment>;
  }
}

/**
 * Box is a sheet's modal dialog: opened in the drawing that shows it, focus on focus's element, the app told what is
 * open, as shown goes true. Its close event, by a button, Escape or Back, ends the ask (Sheet.closed).
 */
function Box<T, A>({ sheet, id, label, described, cls, focus, held, children }: {
  sheet: Sheet<T, A>;
  id: SheetId;
  label: string;
  described?: string;
  cls?: string;
  focus: RefObject<HTMLElement | null>;
  /** True while the sheet is not to be closed. */
  held?: boolean;
  children: ComponentChildren;
}) {
  const shown = sheet.shown.value;
  usePageHold(!!shown);
  // the sheet's data too: the next ask of the same dialog, from the queue, may set it shown again before a drawing saw it closed
  const data = sheet.data.value;
  const w = waiting.value;
  const n = w.id === id ? w.n : 0;
  // biome-ignore lint/correctness/useExhaustiveDependencies: sheet and focus are fixed handles, read as the dialog opens
  useLayoutEffect(() => {
    const el = sheet.box;
    // a child that threw failed the sheet while Preact went on drawing this box: nothing of it is opened
    if (!el || sheet.broken) return;
    if (shown && !el.open) {
      try {
        el.showModal();
        focus.current?.focus();
      } catch (e) {
        sheet.fail(e);
        return;
      }
      syncBack(); // Back closes the sheet as its Cancel does (closeSheet)
    }
  }, [shown, data]);
  return (
    <dialog id={id} ref={(el) => { sheet.box = el; }} class={cls} aria-labelledby={label} aria-describedby={described} onClose={(ev) => sheet.closed(ev.currentTarget)} onCancel={(ev) => { if (held) ev.preventDefault(); }}>
      <div class="sheet-card">
        {children}
        <div id={id.replace("-dialog", "-wait")} class="sheet-waiting">
          <SheetWait n={n} text={n ? tn("connect.sheetWaits", n) : ""} joined={w.joined} />
        </div>
      </div>
    </dialog>
  );
}

/** The fingerprint sheet: a self-signed certificate seen for the first time, or one that is not the one trusted before. */
function TrustSheet() {
  const v = trust.data.value || { title: "", text: "", ca: false };
  const cancel = useRef<HTMLButtonElement>(null);
  const fingerprint = (id: string, fp: string | undefined, name: string) => <Fingerprint id={id} fp={fp || ""} cls={fp && fp.split(":").length === 2 ? "ca-key" : ""} name={name} />;
  return (
    <Box sheet={trust} id="fp-dialog" label="fp-title" cls={v.old ? "fp-changed" : undefined} focus={cancel}>
      <h3 id="fp-title">{v.title}</h3>
      <p id="fp-text">{v.text}</p>
      <div id="fp-old-row" class={"fp-row" + (v.old ? "" : " hidden")}>
        <span class="muted small">{t("connect.fpOld")}</span>
        {fingerprint("fp-old", v.old, t("connect.fpCopyOld"))}
      </div>
      <div class="fp-row">
        <span id="fp-new-label" class="muted small">
          <span id="fp-new-cert" class={v.ca ? "hidden" : undefined}>{t("connect.fpNew")}</span>
          <span id="fp-new-ca" class={v.ca ? undefined : "hidden"}>{t("connect.fpCA")}</span>
        </span>
        {fingerprint("fp-new", v.fresh, t(v.ca ? "connect.fpCopyCA" : "connect.fpCopyNew"))}
      </div>
      <p id="fp-compare" class="muted small">{tParts(v.ca ? "connect.fpCaCompare" : "connect.fpCompare", {}, { command: <TlsCommand /> })}</p>
      <div class="actions">
        <button type="button" id="fp-cancel" ref={cancel} onClick={() => trust.close(false)}>{t("action.cancel")}</button>
        <button type="button" id="fp-trust" class="primary" onClick={() => trust.close(true)}>{t("connect.trust")}</button>
      </div>
    </Box>
  );
}

/**
 * The question before a server is added by a link (AP ServerTrust, "The link and its code"): a link comes from anyone,
 * so the app always asks, with the name and the addresses as the link gives them.
 */
function LinkSheet() {
  const v = link.data.value || { name: "", addresses: [] };
  const cancel = useRef<HTMLButtonElement>(null);
  return (
    <Box sheet={link} id="link-dialog" label="link-title" described="link-text" focus={cancel}>
      <h3 id="link-title">{t("connect.link.title")}</h3>
      <p id="link-name" class="link-name">{v.name}</p>
      <p class="muted small">{t("connect.link.addresses")}</p>
      <ul id="link-addresses" class="mono small link-addresses">
        {v.addresses.map((a, i) => <li key={i}>{a}</li>)}
      </ul>
      <p id="link-text">{v.user ? t("connect.invite.text", { user: v.user }) : t("connect.link.text")}</p>
      <div class="actions">
        <button type="button" id="link-cancel" ref={cancel} onClick={() => link.close(false)}>{t("action.cancel")}</button>
        <button type="button" id="link-add" class="primary" onClick={() => link.close(true)}>{t("connect.link.add")}</button>
      </div>
    </Box>
  );
}

/** The move sheet (H7-move: A): a saved server found at another LAN address, which its pinned certificate does not prove its own, takes it only at Use it. */
function MoveSheet() {
  const v = move.data.value || { title: "", text: "", yes: "", no: "" };
  // the buttons' words are the move sheet's own again once it closed, as before a question of another kind
  const asked = move.shown.value;
  const no = useRef<HTMLButtonElement>(null);
  return (
    <Box sheet={move} id="move-dialog" label={v.title === undefined ? "move-text" : "move-title"} focus={no}>
      <h3 id="move-title" class={v.title === undefined ? "hidden" : undefined}>{v.title}</h3>
      <p id="move-text">{v.text}</p>
      <div class="actions">
        <button type="button" id="move-no" ref={no} onClick={() => move.close("no")}>{asked ? v.no : t("connect.moveNo")}</button>
        <button type="button" id="move-yes" class={v.warn ? "amber" : "primary"} onClick={() => move.close("yes")}>{asked ? v.yes : t("connect.moveYes")}</button>
      </div>
    </Box>
  );
}

/** The sign-in by which the password confirms a new server (signin.tsx). */
function SignInSheet() {
  const s = signin.data.value;
  const none = useRef<HTMLInputElement>(null);
  // the comparison has no title: its question names it
  const compared = !!s && s.compare.value !== null;
  return (
    <Box sheet={signin} id="signin-dialog" label={compared ? "signin-ask" : "signin-title"} focus={s?.userRef || none} held={s?.held.value}>
      <h3 id="signin-title" class={compared ? "hidden" : undefined}>{t("connect.signin.title")}</h3>
      {s && <SignInBody key={s.n} s={s} />}
    </Box>
  );
}

/** mountSheets draws the four sheets into the page's #sheets once, at its start, the language being set. */
export const mountSheets = mounter("sheets", () => (
  <>
    <Guard sheet={trust}>
      <TrustSheet />
    </Guard>
    <Guard sheet={move}>
      <MoveSheet />
    </Guard>
    <Guard sheet={link}>
      <LinkSheet />
    </Guard>
    <Guard sheet={signin}>
      <SignInSheet />
    </Guard>
  </>
));
