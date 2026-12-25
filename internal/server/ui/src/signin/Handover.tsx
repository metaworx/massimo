// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/Handover.tsx
 *
 * The question of a page opened with a session handed over (AP ServerTrust,
 * Block 14, D46-B, D52-A; docs/api-v1.md, "A session taken to the home
 * address"), drawn into the page's element handover-ask: "Continue as
 * <name>?", and on Continue the exchange, which the plain code makes
 * (login.js takeHandover). A refusal of the server, the check's before the
 * question (Block 20) or the exchange's after it, is said in the dialog under
 * a title of its own, which names no user, with nothing left but to close it,
 * to the sign-in or the page; an exchange that got no answer is said under
 * the question, and may be tried again.
 */

import { signal } from "@preact/signals";
import { useState } from "preact/hooks";
import { Modal } from "../shared/dialog";
import { useLang } from "../shared/lang";
import { busyProps } from "../shared/question";
import { mounter } from "../shared/region";

/** The ask shown: the user's name the link says, the server's refusal ("" for the question), the exchange, and the dialog's end. */
interface Asking {
  user: string;
  refused: string;
  take: () => Promise<void>;
  done: () => void;
}

const asking = signal<Asking | null>(null);

/** True while the exchange is under way, which nothing closes. */
const busy = signal(false);

/** The dialog's content for one ask. */
function Content({ a }: { a: Asking }) {
  useLang();
  // said: why the exchange got no answer; a refusal of the server is the ask's own, with nothing to try again
  const [said, setSaid] = useState("");
  const go = async () => {
    if (busy.peek()) return;
    busy.value = true;
    setSaid("");
    try {
      await a.take();
      a.done();
    } catch (e) {
      const err = e as Error & { status?: number };
      if (err.status) asking.value = { ...a, refused: err.message };
      else setSaid(t("login.failed", { error: err.message }));
    } finally {
      busy.value = false;
    }
  };
  return (
    <div class="handover-form">
      {!a.refused && <p class="handover-text">{t("handover.text")}</p>}
      <p class="small bad handover-error" role="alert">{a.refused || said}</p>
      <div class="actions">
        {a.refused ? <button type="button" class="handover-close primary" onClick={a.done}>{t("action.close")}</button> : (
          <>
            <button type="button" class="handover-cancel" disabled={busy.value} onClick={a.done}>{t("action.cancel")}</button>
            <button type="button" {...busyProps("primary handover-continue", busy.value)} onClick={go}>{t("handover.continue")}</button>
          </>
        )}
      </div>
    </div>
  );
}

/** Handover is the dialog, shown while an ask waits; its close is a Cancel. */
function Handover() {
  useLang();
  const a = asking.value;
  const title = !a ? "" : a.refused ? t("handover.refused") : t("handover.title", { name: a.user });
  return (
    <Modal shown={!!a} title={title} cls="handover-ask" held={busy.value} onClose={() => a?.done()}>
      {a && <Content a={a} />}
    </Modal>
  );
}

/** The dialog's place, the element of the page with the id handover-ask. */
const mount = mounter("handover-ask", () => <Handover />);

/**
 * askHandover asks "Continue as user?" and runs take on Continue, or, where
 * refused says why the box would not take the session, says that and asks
 * nothing; it resolves once the dialog is closed, after a take that succeeded
 * or not.
 */
export function askHandover(user: string, take: () => Promise<void>, refused = ""): Promise<void> {
  if (!mount()) return Promise.resolve();
  return new Promise((resolve) => {
    asking.value = {
      user,
      refused,
      take,
      done: () => {
        asking.value = null;
        resolve();
      },
    };
  });
}
