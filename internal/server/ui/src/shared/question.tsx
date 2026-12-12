// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/question.tsx
 *
 * A question before an action, as a part, and a button's request under way:
 * the question floats under the button that asked, which stays where it is,
 * with Cancel and Yes; Yes is busy and nothing closes the question from its
 * click until its request has answered, and the second click of a double
 * click presses nothing.
 * A confirmation is normal, a warning or an error (Kind), and each of its
 * buttons has a type and a colour (ConfirmBox, AP Dropdowns v1.2, Block 4);
 * a warning and an error also say what they are to a screen reader, as the
 * first word of the box's name.
 * A setting saved at once, and the row it stands in (useSetRow, AP
 * ServerLimits v1.1, D18-A): the control, the line saying how its last
 * change went, which names the value saved and fades, and the question a
 * choice asks first.
 */

import type { ComponentChildren, RefObject } from "preact";
import { useId, useLayoutEffect, useRef, useState } from "preact/hooks";
import { fader, type Outcome } from "./action";
import { Float } from "./float";
import { Icon } from "./icon";
import { session, stillSession } from "./session";

/**
 * useBusy is a request under way, for the button that sends it: busy
 * from run's start until the promise fn returns has settled; a second
 * run meanwhile does nothing and returns undefined (whileBusy). With
 * epoch, a number its caller raises where a request under way no longer
 * concerns the button (the sign-in card's opening), the request belongs
 * to the epoch it ran in: in a later one the button is not busy and runs
 * again, and the earlier request's end leaves the later's busy as it is.
 */
export function useBusy(epoch = 0): { busy: boolean; run<T>(fn: () => Promise<T>): Promise<T | undefined> } {
  const [at, setAt] = useState<number | null>(null);
  const on = useRef<number | null>(null);
  return {
    busy: at === epoch,
    async run(fn) {
      if (on.current === epoch) return undefined;
      const mine = epoch;
      on.current = mine;
      setAt(mine);
      try {
        return await fn();
      } finally {
        if (on.current === mine) {
          on.current = null;
          setAt(null);
        }
      }
    },
  };
}

/**
 * useSetAtOnce is a setting saved at once (a switch without a Save): value
 * is stored, the value the server last gave, but while its request runs
 * the value the user chose, so that the control shows it meanwhile; set
 * sends fn's request with the value chosen. The control stays on, so
 * that the keyboard's focus stays on it: a change while a request runs
 * sends nothing and is drawn back to the value chosen. Once the request
 * has answered the control shows stored again, the new value where it
 * was taken, the old one where it was refused.
 */
export function useSetAtOnce<T>(stored: T): { value: T; busy: boolean; set(v: T, fn: (v: T) => Promise<unknown>): void } {
  const [chosen, setChosen] = useState<{ v: T } | null>(null);
  const [, redraw] = useState(0);
  const sending = useBusy();
  return {
    value: chosen ? chosen.v : stored,
    busy: sending.busy,
    set(v, fn) {
      if (sending.busy) {
        redraw((n) => n + 1); // the control drawn back to the value chosen
        return;
      }
      setChosen({ v });
      sending.run(() => fn(v)).finally(() => setChosen(null));
    },
  };
}

/**
 * useSetOnceRead is useSetAtOnce for a setting whose stored value is read
 * after its control is drawn: stored is null until a read has given it,
 * and until then unread is true, which keeps the control disabled, so
 * that nobody changes a position that is not the server's (AP
 * SteadyTests v1.9, D47-A); blank is what it shows meanwhile. Once read,
 * it is useSetAtOnce's, on while it saves.
 */
export function useSetOnceRead<T>(stored: T | null, blank: T) {
  const choice = useSetAtOnce<T>(stored === null ? blank : stored);
  return { ...choice, unread: stored === null };
}

/**
 * BusyButton is a button that sends a request and turns until its answer
 * (useBusy, busyProps): cls its class, label its text, run the request;
 * id its element's (a button the page names); aria-label names it for a
 * screen reader where its text does not say enough; off keeps it off (a
 * request that may not be sent now); data are its data- attributes (a
 * Link button's provider in My profile); epoch is useBusy's (the sign-in
 * card's opening); a click while it turns sends nothing.
 */
export function BusyButton({ id, cls, label, run, aria, off, data, epoch }: {
  id?: string;
  cls?: string;
  label: string;
  run: () => Promise<unknown>;
  aria?: string;
  off?: boolean;
  data?: Record<string, string>;
  epoch?: number;
}) {
  const b = useBusy(epoch);
  const attrs: Record<string, string> = {};
  for (const [k, v] of Object.entries(data || {})) attrs["data-" + k] = v;
  return <button type="button" id={id} {...busyProps(cls || "", b.busy, off)} aria-label={aria} {...attrs} onClick={() => b.run(run)}>{label}</button>;
}

/**
 * busyProps are a button's attributes while its request runs (setBusy):
 * off, the class busy (a turning ring after its text) and aria-busy;
 * off also where nothing is to be sent.
 */
export function busyProps(cls: string, busy: boolean, off?: boolean) {
  return { class: busy ? cls + " busy" : cls, disabled: busy || !!off, "aria-busy": busy ? ("true" as const) : undefined };
}

/**
 * What a confirmation is (AP Dropdowns v1.2, Block 4): "normal", where
 * nothing is lost; "warning", with an amber mark, where its action removes,
 * ends, restarts or overwrites something, or goes against advice; "error",
 * with a red mark, for a failure.
 */
export type Kind = "normal" | "warning" | "error";

/** The number of the last word of a kind given an id (ConfirmBox). */
let kindSeq = 0;

/**
 * The word that says a kind to a screen reader, "Warning:" or "Error:", for
 * the start of a box's name: the mark says it to the eye and is hidden from a
 * screen reader, so that a warning and an error would sound as a normal
 * question does. None for a normal one.
 */
function kindWord(kind: Kind): string | null {
  return kind === "normal" ? null : kind === "error" ? t("question.kindError") : t("question.kindWarning");
}

/**
 * What a button of a confirmation does: the "default" one has the focus as
 * the box opens, so that Enter presses it (D15-C); the "escape" one is what
 * Escape, a click outside and a change of page press; a "normal" one is
 * neither.
 */
export type ButtonType = "default" | "escape" | "normal";

/** A button's colour: "normal" is white, "warning" amber, "default" the accent. */
export type ButtonColour = "normal" | "warning" | "default";

/** A button of a ConfirmBox. */
export interface Answer {
  label: string;
  /** Its class, which names it: one of its own in its box. */
  cls: string;
  /** "normal" where not given. A box has one "default" and one "escape", the escape button first. */
  type?: ButtonType;
  /** Where not given: white, but for the default button, amber on a warning and the accent otherwise. */
  colour?: ButtonColour;
  /**
   * What the button does. clicked is false where Escape, a click outside or a
   * change of page pressed the escape button: the focus is then left where it
   * went.
   */
  press(clicked: boolean): void;
  /** Off: disabled. */
  off?: boolean;
  /** Turning, while what it sends runs; where not off too, it keeps the focus and a press does nothing. */
  busy?: boolean;
  /** Described by the box's text, for a screen reader. */
  described?: boolean;
}

/** The class that draws each colour but white, which a button is by itself. */
const COLOUR_CLASS: Record<ButtonColour, string> = { normal: "", warning: " amber", default: " primary" };

/** A held-down Enter presses no button: still held, the one that opened the box, or that answered the question before, would answer too. */
function noRepeat(ev: KeyboardEvent): void {
  if (ev.key === "Enter" && ev.repeat) ev.preventDefault();
}

/**
 * Whether the user has gone elsewhere since the question was asked: the focus
 * is on something, and that is neither the button that asked, nor in the box,
 * nor what had it as the question was asked (from: a field whose Enter sent a
 * form, a menu's item). A question that comes late, once a read has answered,
 * leaves it there, so that an Enter or a Space typed there answers nothing.
 */
function elsewhere(button: Element | null, box: Element | null, from: Element | null | undefined): boolean {
  const at = document.activeElement;
  return !!at && at !== document.body && at !== from && !button?.contains(at) && !box?.contains(at);
}

/**
 * ConfirmBox is the box of a confirmation, a floating box (Float) under
 * button: its mark where kind is "warning" or "error", its text, then the
 * children where given, content that scrolls with the text where the box does
 * not fit the window, and its buttons (answers, in their order), always in
 * view. Question is the one with Cancel and Yes; a box with other buttons
 * draws this. It is shown while it is drawn, and closed by its escape
 * button's press, which is why the answers start with that one. The focus goes
 * to the default button when it comes, so that Enter presses it, unless the
 * user has gone elsewhere meanwhile (elsewhere; from is what had the focus as
 * the question was asked), and but with stay, where it stays where it is: on a
 * list whose choice the question follows as the arrow keys move through it
 * (the Limits card's log), the buttons reached by Tab. step names the question
 * where one box asks more than one in turn (a repair's warning, then its
 * confirmation): at each the focus goes to the default button again. Neither a
 * held-down Enter nor the second click of a double click presses anything.
 * While held, a request under way, a sign-out alone closes it. boxRef, where
 * given, holds the box; align is Float's; cls is added to its classes and
 * textCls to its text's.
 * A warning and an error say what they are to a screen reader too:
 * the box's name, which it reads as the box opens, is the word of the kind
 * (kindWord) and then the text. The word is an element of its own that is not
 * drawn and not read as content (hidden, which a name taken by id from it
 * still reads), so that it is said first and once, and the text's own element
 * holds the text alone; it stands after the text, where it moves nothing, the
 * children following it. A normal one has the text alone. With focusNo the
 * escape button has the focus as the box opens, in the default button's
 * place, for a question whose Yes is the one to be pressed with care (AP
 * AppPages, D14-A).
 */
export function ConfirmBox({ button, boxRef, from, align, kind = "normal", text, textCls, cls, answers, held, stay, focusNo, step = "", children }: {
  button: RefObject<HTMLElement | null>;
  boxRef?: RefObject<HTMLDivElement | null>;
  from?: Element | null;
  align?: "left" | "right";
  kind?: Kind;
  text: string;
  textCls?: string;
  cls?: string;
  answers: [Answer & { type: "escape" }, ...Answer[]];
  held?: boolean;
  stay?: boolean;
  focusNo?: boolean;
  step?: string;
  children?: ComponentChildren;
}) {
  const id = useId();
  // from a counter, as useId restarts in each root the page draws, so that the id could be another element's
  const [kindId] = useState(() => "confirm-kind-" + ++kindSeq);
  const word = kindWord(kind);
  const own = useRef<HTMLDivElement>(null);
  const box = boxRef || own;
  const first = useRef<HTMLButtonElement>(null);
  const focused = useRef<string | null>(null);
  // the button that has the focus as the box opens: the default one, or with focusNo the escape one
  const main = focusNo ? answers[0] : answers.find((a) => a.type === "default");
  // in the drawing's own turn, once Float has placed the box (its effects run before its parent's); a next step waits until the button is on
  useLayoutEffect(() => {
    if (stay || held || main?.off || focused.current === step) return;
    focused.current = step;
    if (!elsewhere(button.current, box.current, from)) first.current?.focus();
  });
  return (
    <Float button={button} boxRef={box} align={align} open held={held} onClose={() => answers[0].press(false)} role="alertdialog" labelledBy={word ? kindId + " " + id : id}
      cls={"confirm-box" + (kind === "normal" ? "" : " confirm-" + kind) + (cls ? " " + cls : "")}
      foot={answers.map((a) => {
        const colour = a.colour || (a.type !== "default" ? "normal" : kind === "warning" ? "warning" : "default");
        const waits = !!a.busy && !a.off; // busy but not disabled, which would take the focus from it to the page
        return (
          <button key={a.cls} ref={a === main ? first : undefined} type="button" class={a.cls + COLOUR_CLASS[colour] + (a.busy ? " busy" : "")}
            disabled={!!a.off} aria-busy={a.busy ? "true" : undefined} aria-disabled={waits ? "true" : undefined}
            aria-describedby={a.described ? id : undefined} onKeyDown={noRepeat}
            onClick={waits ? undefined : (ev) => {
              // the second click of a double click: in a modal dialog the box moves up over its button, where that click would answer it
              if (ev.detail <= 1) a.press(true);
            }}>{a.label}</button>
        );
      })}>
      <p id={id} class={"confirm-text" + (textCls ? " " + textCls : "")}>
        {kind !== "normal" && <Icon symbol={kind === "error" ? "mark-x" : "mark-warn"} cls="ni confirm-mark" />}
        {text}
      </p>
      {word && <span id={kindId} hidden>{word}</span>}
      {children}
    </Float>
  );
}

/**
 * Question asks whether to go on, in a ConfirmBox under the button that
 * asked, which stays where it is (AP Dropdowns v1.0, Block 3, D3-C): text,
 * then the children where given (a list of what the action would end), then
 * Cancel, the escape button, white, and Yes (its label), the default button,
 * which gets the focus (ConfirmBox's rule), amber on a warning and the accent
 * otherwise. kind says what it is (Kind), "normal" where not given; align is
 * Float's. ask is the question's state
 * (useAsk), whose ref holds the button; the caller draws the question while it
 * asks, beside the button: {ask.asking && <Question ask={ask} … />}. Yes runs
 * onYes, which returns the request's promise and takes the question back
 * (ask.done) where the button stays once it is answered. Cancel takes it
 * back, the focus on the button; so do Escape, a click outside, which leaves
 * the focus where it went, a change of page, a sign-out and another box
 * opening. From Yes's click until its request has answered (ask.sending)
 * Cancel and Yes are off and a sign-out alone closes the box. stay, step and
 * cls are ConfirmBox's. off keeps Yes off while something it waits for runs
 * (the row's own save still under way). no labels the button that
 * takes the question back, Cancel where not given (D4-A: "Stay"); focusNo
 * gives that button the focus as the box opens, in Yes's place (D14-A).
 */
export function Question({ ask, kind, align, text, yes, no, focusNo, onYes, stay, off, step, cls, children }: {
  ask: Asked;
  kind?: Kind;
  align?: "left" | "right";
  text: string;
  yes: string;
  no?: string;
  focusNo?: boolean;
  onYes: () => Promise<unknown>;
  stay?: boolean;
  off?: boolean;
  step?: string;
  cls?: string;
  children?: ComponentChildren;
}) {
  const busy = ask.sending.busy;
  return (
    <ConfirmBox button={ask.ref} boxRef={ask.box} from={ask.from.current} align={align} kind={kind} text={text} cls={cls} held={busy} stay={stay} focusNo={focusNo} step={step} answers={[
      { type: "escape", cls: "confirm-no", label: no || t("action.cancel"), off: busy, press: (clicked) => ask.done(clicked) },
      { type: "default", cls: "confirm-yes", label: yes, off: busy || off, busy, press: () => ask.sending.run(onYes) },
    ]}>
      {children}
    </ConfirmBox>
  );
}

/**
 * useAsk is the state of a button that asks before it acts (Question): asking
 * while the question is shown; ask shows it, keeping in from what has the
 * focus then (the question may take it from there), done takes it back and puts the
 * focus on the element ref holds, the button that asked, in that drawing's
 * own turn (a layout effect); done(false) leaves the focus where it is.
 * sending is the request Yes sends: while sending.busy, the caller keeps the
 * buttons of its form off, the one that asked among them, so a done called
 * from onYes gives the focus back once the request is over, unless it has
 * gone elsewhere meanwhile. held, where given, keeps whether it asks
 * beyond the part, a store's live state, so that the store takes the question
 * back where what it asked about changed, and at a sign-out (a part drawn
 * once for the page's life); without it the part keeps it. A question the
 * store takes back while the focus is in its box (box) gives the focus back
 * the same way, judged as the drawing that takes it away begins, before the
 * box leaves the page. Where the button cannot take the focus (hidden or
 * off), the element row holds takes it (a row of the caller's, which holds it
 * with tabindex -1 until it leaves).
 */
export function useAsk<E extends HTMLElement>(held?: { asking: boolean }) {
  const [own, setOwn] = useState(false);
  const asking = held ? held.asking : own;
  const setAsking = (v: boolean) => {
    if (held) held.asking = v;
    else setOwn(v);
  };
  const back = useRef(false);
  const ref = useRef<E>(null);
  const row = useRef<HTMLElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const from = useRef<Element | null>(null);
  const sending = useBusy();
  const quiet = useRef(false);
  const inside = useRef(false);
  const waited = useRef(false);
  // the drawing that takes the question away begins with its box still in the page: whether the focus is in it
  if (!asking && box.current && box.current.isConnected && box.current.contains(document.activeElement)) inside.current = true;
  // in that drawing's own turn, not after the next frame
  useLayoutEffect(() => {
    if (inside.current && !quiet.current) back.current = true;
    inside.current = false;
    quiet.current = false;
    if (asking) {
      back.current = waited.current = false;
      return;
    }
    if (!back.current) return;
    // the button is off until what Yes sent is answered
    if (sending.busy) {
      waited.current = true;
      return;
    }
    back.current = false;
    const late = waited.current;
    waited.current = false;
    if (late && document.activeElement && document.activeElement !== document.body) return;
    const b = ref.current as (E & { disabled?: boolean }) | null;
    const r = row.current;
    if (b && !b.disabled && b.offsetParent) b.focus();
    else if (r) {
      // the row takes the focus for as long as it holds it, and no click on its text after
      r.tabIndex = -1;
      r.addEventListener("blur", () => r.removeAttribute("tabindex"), { once: true });
      r.focus();
    }
  }, [asking, sending.busy]);
  return {
    asking,
    ref,
    row,
    box,
    from,
    sending,
    ask: () => {
      from.current = document.activeElement;
      setAsking(true);
    },
    done: (focus = true) => {
      back.current = focus;
      quiet.current = !focus;
      setAsking(false);
    },
  };
}

/** A question's state, as useAsk gives it. */
export type Asked = ReturnType<typeof useAsk<HTMLElement>>;

/**
 * useAskWhat is the state of a menu ⋯ whose items ask more than one question
 * (AP Dropdowns v1.3, Block 13: a role's, a Cube's, a user's): one useAsk,
 * whose ref is ⋯'s button, which every question floats from and the focus
 * goes back to, and which question it is, what, in state: the part is drawn
 * again where one chosen while another shows replaces it, which a ref would
 * not do. asks(which) sets it and asks; first is what it is before any is
 * asked. The part draws one Question at a time, by what, and a Yes acts on
 * what its question named, a value the part holds in state or the question's
 * own, never on a toggle read as Yes is pressed (a role that is disabled
 * meanwhile is not enabled by a Yes that asked about disabling it).
 */
export function useAskWhat<W extends string>(first: W) {
  const ask = useAsk<HTMLElement>();
  const [what, setWhat] = useState<W>(first);
  return {
    ask,
    what,
    asks: (which: W) => {
      setWhat(which);
      ask.ask();
    },
  };
}

/** A ⋯'s questions' state, as useAskWhat gives it. */
export type AskWhat<W extends string> = ReturnType<typeof useAskWhat<W>>;

/**
 * A row's line, how its last change went (useSetRow), kept by the row's
 * store beyond the part: get reads it in the drawing, as a signal, set
 * writes it, null for none. The store says there too that a read of
 * what the row shows failed, and takes the line back as its page is
 * shown again and at a sign-out.
 */
export interface RowLine {
  get(): Outcome | null;
  set(res: Outcome | null): void;
}

/**
 * A row's question before a choice is saved (useSetRow): held is whether
 * it asks and the choice it names, a store's live state, so that the
 * store takes it back where the choice needs asking no more; when says
 * whether a choice asks first, text is the question naming it, yes Yes's
 * label, kind what the question is (Question's).
 */
export interface RowAsk<T> {
  held: { asking: boolean; choice: T };
  when(v: T): boolean;
  text(v: T): string;
  yes: string;
  kind?: Kind;
}

/** The properties of a Question, as useSetRow gives them while its row asks. */
type QuestionProps = Parameters<typeof Question>[0];

/**
 * useSetRow is a row whose control saves its choice at once (D18-A), and
 * gives each of the row's places what it draws: the control its value,
 * change and ref (useSetAtOnce: on while it saves, so that the focus
 * stays on it); the row its ref; the line, line's
 * value, "Saved: {value}." with the choice as named names it, taken back
 * after RESULT_FADE_MS (fader), or failed's text of the error, which
 * stays until the next try; each try starts with the line empty, so that
 * a screen reader is told of its outcome even where its text is the
 * last one's. A request that answers after a sign-out says nothing.
 * With ask, a choice it names asks first, under the control: it shows
 * the choice and keeps the focus, so that the arrow keys move on through
 * the choices, the question following them; a choice that needs no
 * asking takes the question back and is saved; question is the
 * Question's properties meanwhile, null otherwise: Cancel, Escape or a
 * click outside leaves the value as it was, and Yes saves the choice, off
 * while the row's save of an earlier one runs.
 * stored is null until a read has given it (useSetOnceRead): blank is
 * what the control shows meanwhile, and unread keeps it disabled, so
 * that nobody changes a value that is not the server's (AP SteadyTests
 * v1.10, Block 50, D47-A).
 */
export function useSetRow<T, E extends HTMLElement = HTMLSelectElement>(stored: T | null, save: (v: T) => Promise<unknown>, { blank, line, named, failed, ask }: {
  blank: T;
  line: RowLine;
  named: (v: T) => string;
  failed: (error: string) => string;
  ask?: RowAsk<T>;
}) {
  const choice = useSetOnceRead(stored, blank);
  const asking = useAsk<E>(ask?.held);
  const at = useRef(line);
  at.current = line;
  // a success taken back where the line still holds it: the store may have said something else there meanwhile, or taken it back
  const [say] = useState(() => {
    let mine: Outcome | null = null;
    return fader((res) => {
      if (res) at.current.set((mine = res));
      else if (mine && at.current.get() === mine) {
        mine = null;
        at.current.set(null);
      }
    }, RESULT_FADE_MS);
  });
  const send = (v: T) => {
    const said = named(v); // the choice as the control names it as it is chosen
    choice.set(v, async (x) => {
      const n = session();
      at.current.set(null);
      try {
        await save(x);
        // a unit that ends in a full stop ("2 Std.") ends the sentence too
        if (stillSession(n)) say({ text: t("action.saved", { value: said }).replace(/\.\.$/, "."), ok: true });
      } catch (e) {
        if (stillSession(n)) say({ text: failed((e as Error).message), ok: false });
      }
    });
  };
  const change = (v: T) => {
    if (ask && ask.when(v)) {
      ask.held.choice = v;
      asking.ask();
      return;
    }
    if (asking.asking) asking.done(false); // a choice that needs no asking takes the question back
    send(v);
  };
  const question: QuestionProps | null = !ask || !asking.asking ? null : {
    ask: asking,
    kind: ask.kind,
    text: ask.text(ask.held.choice),
    yes: ask.yes,
    stay: true,
    off: choice.busy,
    onYes: () => {
      const c = ask.held.choice;
      asking.done();
      send(c);
      return Promise.resolve();
    },
  };
  return {
    value: ask && asking.asking ? ask.held.choice : choice.value,
    change,
    ref: asking.ref,
    row: asking.row,
    line: line.get(),
    question,
    unread: choice.unread,
  };
}
