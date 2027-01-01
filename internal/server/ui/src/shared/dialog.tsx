// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/dialog.tsx
 *
 * The dialog that lists the forms with changes not saved, as a part (AP
 * UnsavedMarks): a modal <dialog> of the page, as the fingerprint sheet
 * of connect.html is, with its title, a line that says what is asked, a
 * button per form, which closes the dialog and opens the form, and its
 * own buttons: the one that stays, which Escape is too, and one that
 * goes on where there is something to go on to. Opened, it puts the
 * focus on the button that stays; closed, the browser gives the focus
 * back to where it was, and a form opened from it takes it from there.
 * However it is closed, by a button, by Escape or because it is no
 * longer shown, its close event says what follows: what the button does,
 * else a Stay; one heard after the dialog opened again says nothing
 * (lateClose). Beside it, a modal <dialog> whose content is its caller's
 * (Modal): a server backup's restore and its check with the key; and the
 * same for a form that a password manager fills, which is modal without
 * the browser's top layer (PageModal): the password asked again. While
 * any of them is shown the page behind it does not scroll (pagehold.ts).
 */

import type { ComponentChildren, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Sign } from "./icon";
import { useOwnId } from "./ownid";
import { usePageHold } from "./pagehold";
import { joinDialog, onTopPopup } from "./popup";
import type { Item } from "./problems";

/**
 * lateClose says whether a dialog's close event is of an earlier close,
 * to be left unheard. The browser sends the event a frame after the
 * close, so a dialog that is open as it arrives has been opened again
 * meanwhile, and what the event would end is what was shown next. The
 * sign-in card's dialog asks the same (askLogin, login.js).
 */
function lateClose(ev: Event): boolean {
  return (ev.currentTarget as HTMLDialogElement).open;
}

/**
 * FormsDialog asks while shown: title and text, then forms, the items of
 * the forms with changes (forms.ts changedItems), each a button that
 * closes the dialog, runs onStay and opens its form (its action); stay
 * labels the button that closes it and runs onStay, as Escape does; go,
 * where given, is a button that closes it and runs its onGo, its label
 * given.
 */
export function FormsDialog({ shown, title, text, forms, stay, onStay, go }: {
  shown: boolean;
  title: string;
  text: string;
  forms: Item[];
  stay: string;
  onStay: () => void;
  go?: { label: string; onGo: () => void };
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const stayRef = useRef<HTMLButtonElement>(null);
  const after = useRef<(() => void) | null>(null);
  const titleId = useOwnId();
  const textId = useOwnId();
  usePageHold(shown);
  // opened and closed as shown says, Stay taking the focus in the drawing that opens it; a button closes it itself (end)
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (shown && !el.open) {
      el.showModal();
      stayRef.current?.focus();
    } else if (!shown && el.open) {
      el.close();
    }
  }, [shown]);
  // a button closes the dialog, then what it does runs once it is closed (onClose): the browser has given the focus back by then, and a form opened from it takes it
  const end = (then: () => void) => {
    after.current = then;
    if (ref.current?.open) ref.current.close();
    else done();
  };
  // closed by a button, by Escape (the browser's own close), or as shown says: a close without a button of its own stays
  const done = () => {
    const then = after.current || onStay;
    after.current = null;
    then();
  };
  return (
    <dialog ref={ref} class="forms-dialog" aria-labelledby={titleId} aria-describedby={textId} onClose={(ev) => {
      if (lateClose(ev)) after.current = null; // a button's of the earlier showing: not for this one
      else done();
    }}>
      <h3 id={titleId}>{title}</h3>
      <p id={textId}>{text}</p>
      <ul class="dialog-forms">
        {forms.map((it, i) => (
          <li key={i + ":" + it.text}>
            <button type="button" class="dialog-form" onClick={() => end(() => {
              onStay();
              it.action?.();
            })}>
              <Sign kind={it.sign || "disk"} state={it.tone || "warn"} />
              <span>{it.text}</span>
            </button>
          </li>
        ))}
      </ul>
      <div class="actions">
        <button ref={stayRef} type="button" class={go ? "dialog-stay" : "dialog-stay primary"} onClick={() => end(onStay)}>{stay}</button>
        {go && <button type="button" class="dialog-go" onClick={() => end(go.onGo)}>{go.label}</button>}
      </div>
    </dialog>
  );
}

/** What a Modal and a PageModal are given. */
export interface ModalProps {
  shown: boolean;
  title: string;
  cls?: string;
  held?: boolean;
  focusRef?: RefObject<HTMLElement>;
  onClose: () => void;
  children?: ComponentChildren;
}

/**
 * Modal is a modal <dialog> of the page, its content the caller's, open
 * while shown: opened in the drawing that shows it, the focus on
 * focusRef's element where given, else where the browser puts it;
 * closed as shown says, the browser then giving the focus back to where
 * it was. While open it is on popup.ts's stack for the app's Back, which
 * closes it as Escape does (joinDialog). Closed by the browser, by Escape among it, it runs onClose,
 * but not for a close event heard after it opened again (lateClose);
 * while held (a request under way that is not to be left) Escape leaves
 * it open, and a close the browser makes all the same (a second Escape)
 * opens it again. title is its heading, which names it; cls its class.
 */
export function Modal({ shown, title, cls, held, focusRef, onClose, children }: ModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useOwnId();
  usePageHold(shown);
  const keep = useRef(held);
  keep.current = held;
  // opened and closed as shown says, the focus given in the drawing that opens it
  // biome-ignore lint/correctness/useExhaustiveDependencies: focusRef is a ref, read as the dialog opens
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (shown && !el.open) {
      el.showModal();
      focusRef?.current?.focus();
    } else if (!shown && el.open) {
      el.close();
    }
  }, [shown]);
  // on the stack of Back while shown, after the effect that opens it
  useLayoutEffect(() => {
    if (!shown) return;
    return joinDialog({ box: () => ref.current, held: () => !!keep.current });
  }, [shown]);
  return (
    <dialog ref={ref} class={cls} aria-labelledby={titleId} onCancel={(ev) => {
      if (held) ev.preventDefault();
    }} onClose={(ev) => {
      // a close of its own, shown no longer, says nothing, nor does a late one; held, it is opened again
      if (!shown || lateClose(ev)) return;
      if (held) ev.currentTarget.showModal();
      else onClose();
    }}>
      <h3 id={titleId}>{title}</h3>
      {children}
    </dialog>
  );
}

/** The id of the element that holds all of a page's own content (index.html, connect.html), which a PageModal makes inert while it is shown. */
export const PAGE_ROOT = "page-root";

/**
 * PageModal is Modal's twin for a form a password manager fills (the
 * password asked again, passwordask.tsx): modal in its look and in what it
 * does, but not in the browser's top layer. A password manager's icon and
 * the list it opens are nodes its extension adds to the body; the top layer
 * lies over them and a modal dialog blocks the nodes outside it, so that
 * the icon does nothing and a click on an entry fills nothing. So it is
 * opened with show(), a <dialog> fixed in the window and centred (style.css
 * .page-modal), with a backdrop element under it, a window-sized dim that a
 * click leaves alone, as a modal dialog's does, and the page's own content
 * (the element PAGE_ROOT, never the body, which holds the extension's
 * nodes too) is inert while it is shown, so that no click and no Tab reaches
 * it. It is role dialog and aria-modal, for a screen reader.
 *
 * What Modal does it does: open while shown, the focus on focusRef's
 * element where given, given back to where it was when it closes; on
 * popup.ts's stack for the app's Back, which closes it as Escape does;
 * Escape, which a dialog opened with show() gets no cancel event for, is
 * heard here, and for the box shown topmost alone (a box opened in it takes
 * its own first, and a modal dialog of the top layer opened over it keeps its
 * own), from the box or from no field at all, never from a node an extension
 * added to the body; a browser's own close request, the Back of a phone's
 * browser among them, which a dialog opened with show() takes only where it
 * says so (closedby), comes as a modal dialog's does, by cancel and close;
 * while held, Escape and Back leave it open; its close, by onClose, is its
 * caller's, and a close event heard after it opened again says nothing
 * (lateClose). The boxes that float in it are placed as in a modal dialog
 * (popup.ts, which counts it as one), and a click on its backdrop is a click
 * on it for the boxes under it.
 *
 * Where the page's content cannot be made inert, because a modal dialog is
 * in the top layer already (a server backup's restore, whose request asks
 * for the password), which blocks the page as it lies over it and over this
 * dialog too, or the page has no PAGE_ROOT or the browser no inert, it is
 * opened as a Modal is, in the top layer.
 */
export function PageModal({ shown, title, cls, held, focusRef, onClose, children }: ModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useOwnId();
  usePageHold(shown);
  const keep = useRef(held);
  keep.current = held;
  const close = useRef(onClose);
  close.current = onClose;
  // whether it is shown without the top layer: the backdrop's element is drawn then
  const [page, setPage] = useState(false);
  const back = useRef<HTMLDivElement>(null);
  const own = useRef(false);
  // opened in the drawing that shows it, and closed as shown says: the page inert and given back, the focus too
  // biome-ignore lint/correctness/useExhaustiveDependencies: focusRef is a ref, read as the dialog opens
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || !shown) return;
    const root = document.getElementById(PAGE_ROOT);
    const opener = document.activeElement;
    own.current = !!root && "inert" in root && !document.querySelector("dialog:modal");
    if (own.current && root) {
      // without it a dialog that show() opened takes no close request of the browser's, so no Back of a phone's
      el.setAttribute("closedby", "closerequest");
      el.show();
      // after it: a show that threw would leave the page inert
      root.inert = true;
    } else {
      el.showModal();
    }
    setPage(own.current);
    focusRef?.current?.focus();
    const leave = joinDialog({ box: () => el, backdrop: () => back.current, held: () => !!keep.current, close: own.current ? () => close.current() : undefined });
    // Escape of the page's own: a dialog that show() opened is sent no cancel event; it is heard wherever the focus is, as a modal dialog's is
    const escape = (ev: KeyboardEvent) => {
      if (ev.key !== "Escape" || ev.defaultPrevented || ev.isComposing || !own.current) return;
      // a modal dialog of the top layer opened since lies over this one, one that is not on popup.ts's stack too (the forms with changes)
      if (document.querySelector("dialog:modal")) return;
      // answered here, so that the browser makes no close request of the key as well (closedby)
      ev.preventDefault();
      // the box's own where it comes from the box, or from no field at all; one from a node an extension added to the body is not
      const at = ev.target as Node;
      if ((at === document.body || at === document.documentElement || el.contains(at)) && onTopPopup(el) && !keep.current) close.current();
    };
    document.addEventListener("keydown", escape);
    return () => {
      document.removeEventListener("keydown", escape);
      leave();
      if (el.open) el.close();
      if (root) root.inert = false;
      setPage(false);
      // a dialog of the top layer gives the focus back itself; this one does, where it is in the dialog or nowhere
      const at = document.activeElement;
      if (opener instanceof HTMLElement && opener.isConnected && (!at || at === document.body || el.contains(at))) opener.focus();
    };
  }, [shown]);
  return (
    <>
      {page && <div ref={back} class="page-backdrop" aria-hidden="true" onMouseDown={(ev) => ev.preventDefault()} />}
      <dialog ref={ref} class={"page-modal" + (cls ? " " + cls : "")} role="dialog" aria-modal="true" aria-labelledby={titleId} onCancel={(ev) => {
        if (held) ev.preventDefault();
      }} onClose={(ev) => {
        // a close of its own, shown no longer, says nothing, nor does a late one; held, it is opened again as it was
        if (!shown || lateClose(ev)) return;
        if (!held) onClose();
        else if (own.current) ev.currentTarget.show();
        else ev.currentTarget.showModal();
      }}>
        <h3 id={titleId}>{title}</h3>
        {children}
      </dialog>
    </>
  );
}
