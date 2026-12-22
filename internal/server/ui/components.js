// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, components: the pieces the plain scripts build
// with, each a function that returns an element or fills one, for the
// connect page (connect.js), the sign-in's plain code (login.js), the
// week programme's kit (config.js) and app.js' help; and what the parts
// call of the page's (the menus' placing, a copy, a bubble, a message at
// the page's foot, a sign's blinking, a result line); and the OPAQUE client's loading, which
// the sign-in and the connect page's password ask share. Texts arrive
// translated (t() in i18n.js) and go in through textContent only; a
// component never builds markup from a string. Loaded after i18n.js and
// before app.js; the
// helpers that read the page's state (fmtAge, helpParts, fmtTemp) are in
// app.js.
"use strict";

// How long the check on a form's Save stays shown, in ms (ui/src/shared/forms.ts);
// a result line's success goes by its reading time (showResult).
const RESULT_FADE_MS = 5000;

// clear removes every child of an element.
function clear(el) {
  while (el.firstChild) el.removeChild(el.firstChild);
}

// textEl is an element of a tag with a text and a class.
function textEl(tag, text, cls) {
  const el = document.createElement(tag);
  el.textContent = text;
  if (cls) el.className = cls;
  return el;
}

// elem is an element of a tag with a class and children (elements, or
// strings, which become text).
function elem(tag, cls, ...children) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  e.append(...children);
  return e;
}

// buttonOpts reads the options of button and iconButton: a string is the
// class; an object gives cls, aria (the accessible name, when the text
// alone does not say it) and title (the tooltip); with icon the button
// shows no word (an icon, or a character such as ×), so its tooltip is the
// page's own, tipped, and not the browser's title.
function buttonOpts(b, opts) {
  const o = typeof opts === "string" ? { cls: opts } : opts || {};
  if (o.cls) b.className = o.cls;
  if (o.aria) b.setAttribute("aria-label", o.aria);
  if (o.icon) tipped(b, o.title || o.aria, o.aria);
  else if (o.title) b.title = o.title;
}

// tipped gives an icon-only element the text of its tooltip, the page's own
// (data-tip, which ui/src/shared/tooltip.tsx shows on hover, on focus and on
// a long press, where the browser's title would show on hover alone and not
// on a phone), and, where that text says more than the element's name, the
// text as its description for a screen reader, which a title did. Again for
// a text that changes (copyLabel).
function tipped(el, tip, name) {
  if (tip) el.dataset.tip = tip;
  else delete el.dataset.tip;
  if (tip && tip !== name) el.setAttribute("aria-description", tip);
  else el.removeAttribute("aria-description");
}

// button is a type=button with a text, its options (see buttonOpts) and
// a click handler.
function button(label, opts, onClick) {
  const b = document.createElement("button");
  b.type = "button";
  b.textContent = label;
  buttonOpts(b, opts);
  if (onClick) b.addEventListener("click", onClick);
  return b;
}

// busyWas keeps, per button made busy, whether it was off before.
const busyWas = new WeakMap();

// setBusy marks a button as sending, or ends that: while on, the button
// is off, shows a spinner after its text (the class busy, style.css)
// and is aria-busy; at the end it is as off as it was before. A button
// that sends goes busy from its click until the answer, so that a
// second click or Enter sends nothing (whileBusy). No button does
// nothing.
function setBusy(btn, on) {
  if (!btn || !!on === isBusy(btn)) return;
  if (on) {
    busyWas.set(btn, btn.disabled);
    btn.disabled = true;
    btn.classList.add("busy");
    btn.setAttribute("aria-busy", "true");
    return;
  }
  btn.classList.remove("busy");
  btn.removeAttribute("aria-busy");
  btn.disabled = !!busyWas.get(btn);
  busyWas.delete(btn);
}

// isBusy reports whether a button's request is still running.
function isBusy(btn) {
  return !!btn && btn.classList.contains("busy");
}

// setOff turns a button off or on; a busy one keeps turning, and is off
// or on as set here once its request has answered.
function setOff(btn, off) {
  if (!btn) return;
  if (isBusy(btn)) busyWas.set(btn, !!off);
  else btn.disabled = !!off;
}

// whileBusy runs fn, which sends a request, with btn busy (setBusy) and
// returns what fn returns; while the button is busy it runs nothing and
// returns undefined.
async function whileBusy(btn, fn) {
  if (isBusy(btn)) return undefined;
  setBusy(btn, true);
  try {
    return await fn();
  } finally {
    setBusy(btn, false);
  }
}

// BADGE_STATE is the state a badge's kind stands for, where it is one a
// mark shows: amber a warning, red a failure.
const BADGE_STATE = { warn: "warn", bad: "bad", "fill-bad": "bad" };

// badgeState is the state a badge's kind stands for (BADGE_STATE), by
// its first class: "warn stale-badge" is a warning.
function badgeState(kind) {
  return BADGE_STATE[(kind || "").split(" ")[0]];
}

// iconEl returns a small inline icon referencing a symbol of the page.
function iconEl(symbol, cls) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", cls);
  svg.setAttribute("aria-hidden", "true");
  const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
  use.setAttribute("href", "#" + symbol);
  svg.appendChild(use);
  return svg;
}

// SIGNS draw a kind of thing in a state: its icon alone where all is
// well; else its drawing, smaller where the mark takes a corner, and the
// mark, a triangle (warn) or a cross (bad). The radio and the window are
// drawn as the person chooses (ICON_CHOICES); the network (a Cube's
// link) carries the mark on top, in place of its upper node; the cog
// (the settings), the log (its open alerts, ui/src/log/alerts.ts) and
// the disk (a form's unsaved changes, ui/src/shared/forms.ts) at the
// bottom right. A battery has no mark: it is amber or nothing.
const SIGNS = {
  net: { icon: "icon-net", base: "icon-net-base", warn: "mark-net-warn", bad: "mark-net-x" },
  cog: { icon: "icon-cog", base: "icon-cog-small", warn: "mark-corner-warn", bad: "mark-corner-x" },
  log: { icon: "icon-log", base: "icon-log-small", warn: "mark-corner-warn", bad: "mark-corner-x" },
  disk: { icon: "icon-disk", base: "icon-disk-small", warn: "mark-corner-warn", bad: "mark-corner-x" },
  battery: { icon: "icon-battery" },
};

// ICON_CHOICES are the drawings a person chooses for the window and the
// radio (My settings → Appearance, AP IconChoice), the first of each the
// default: each its sign, as SIGNS has them, and the window's type icon,
// a window contact's (closed). The opening sash carries its mark inside
// its frame, at its size; the paned window of the original MAX! software
// and the Wi-Fi fan at the bottom right, drawn smaller; the tower of the
// thermostats' display moves aside for it. A second factor not set up
// (factor, AP SecondFactor) is two keys, a shield or a phone with a key,
// the mark a part of the drawing itself: the second key, the keyhole, the
// key.
const ICON_CHOICES = {
  window: {
    sash: { type: "icon-window-sash", sign: { icon: "icon-window-sash-open", base: "icon-window-sash-open", warn: "mark-sash-warn", bad: "mark-sash-x" } },
    paned: { type: "icon-window", sign: { icon: "icon-window-open", base: "icon-window-open-small", warn: "mark-corner-warn", bad: "mark-corner-x" } },
  },
  radio: {
    wifi: { sign: { icon: "icon-radio", base: "icon-radio-small", warn: "mark-corner-warn", bad: "mark-corner-x" } },
    tower: { sign: { icon: "icon-tower", base: "icon-tower-small", warn: "mark-tower-warn", bad: "mark-tower-x" } },
  },
  factor: {
    keys: { sign: { icon: "icon-factor-keys", base: "icon-factor-keys-base", warn: "mark-factor-keys", bad: "mark-factor-keys" } },
    shield: { sign: { icon: "icon-factor-shield", base: "icon-factor-shield-base", warn: "mark-factor-shield", bad: "mark-factor-shield" } },
    phone: { sign: { icon: "icon-factor-phone", base: "icon-factor-phone-base", warn: "mark-factor-phone", bad: "mark-factor-phone" } },
  },
};

// ICON_SETTINGS name the person's setting of each kind of ICON_CHOICES
// (app.js state.settings).
const ICON_SETTINGS = { window: "iconWindow", radio: "iconRadio", factor: "iconFactor" };

// iconChoice is the drawing of a kind of ICON_CHOICES that the person's
// setting chooses, the default where it chooses none of them; the
// default on a page without the settings.
function iconChoice(kind) {
  const set = ICON_CHOICES[kind];
  const settings = (typeof state !== "undefined" && state.settings) || {}; // app.js; none on the connect page
  return set[settings[ICON_SETTINGS[kind]]] || Object.values(set)[0];
}

// signOf is a kind's sign: the person's choice for the window, the radio
// and the second factor, SIGNS' for the others.
function signOf(kind) {
  return ICON_CHOICES[kind] ? iconChoice(kind).sign : SIGNS[kind];
}

// The messages at the page's foot are the part's (ui/src/shared/toast.ts,
// AP UiCleanup), MassimoParts.toast, which parts.js and connect-parts.js
// register: showToast, hideToast and clearToasts call it. A call made
// before they have run is kept, in its order, until they are there
// (toastsReady).
const toastWaiting = [];

function toastPart() {
  return window.MassimoParts && window.MassimoParts.toast;
}

// showToast shows text, a string or the parts of a tagged text (tTags of
// i18n.js), at the page's foot, with title, kind, buttons ({ label, run }),
// links ({ label, href }), key and timeout (ui/src/shared/toast.ts
// ToastOptions), and returns its handle; before the parts have run, one
// that has cancel() and done alone.
function showToast(text, opts) {
  if (toastPart()) return toastPart().create(text, opts);
  let handle = null;
  let settle;
  const done = new Promise((resolve) => {
    settle = resolve;
  });
  const call = (toast) => {
    handle = toast.create(text, opts);
    handle.done.then(settle);
  };
  toastWaiting.push(call);
  return {
    cancel() {
      if (handle) return handle.cancel();
      const i = toastWaiting.indexOf(call);
      if (i >= 0) toastWaiting.splice(i, 1);
      settle("cancelled");
    },
    done,
  };
}

// hideToast takes away the messages that have a time; one that stays until
// closed stays. A question box needs none of it: the column steps aside for
// the box and drops nothing (toastover.ts).
function hideToast() {
  const call = (toast) => toast.clear();
  if (toastPart()) call(toastPart());
  else toastWaiting.push(call);
}

// clearToasts takes away every message, at a sign-out.
function clearToasts() {
  const call = (toast) => toast.clear(true);
  if (toastPart()) call(toastPart());
  else toastWaiting.push(call);
}

// toastsReady makes the calls kept until the parts were there, in their order.
function toastsReady() {
  for (const call of toastWaiting.splice(0)) call(toastPart());
}

// marksSeen are when each mark was first drawn and last drawn, by key.
const marksSeen = new Map();

// keepBlink keeps a mark's blinking where it was across the redraws that
// make a new element of it: its animation starts back at when the mark
// with this key was first drawn, so that "at first" blinks five seconds
// from the sign's coming and not from each redraw, and "on" does not
// jump. A mark not drawn for a minute counts as new again. Without a
// key, a mark is new each time.
function keepBlink(use, key) {
  if (!key) return;
  const now = performance.now();
  let seen = marksSeen.get(key);
  if (!seen || now - seen.last > 60000) {
    seen = { first: now, last: now };
    if (marksSeen.size > 500) marksSeen.clear();
    marksSeen.set(key, seen);
  }
  seen.last = now;
  use.style.animationDelay = -((now - seen.first) / 1000).toFixed(2) + "s";
}

// copyText puts text on the clipboard: through navigator.clipboard where
// the page may use it (HTTPS or localhost), else through a hidden text
// area and the browser's copy command, which every browser still runs on
// a click, as a page served over plain HTTP on the LAN needs, the focus
// given back to the element that had it, which the text area took.
// Resolves to whether it copied.
async function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch (e) {
      // refused: the fallback may still work
    }
  }
  const had = document.activeElement;
  const area = document.createElement("textarea");
  area.value = text;
  area.setAttribute("readonly", "");
  area.className = "copy-area";
  document.body.appendChild(area);
  area.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch (e) {
    ok = false;
  }
  area.remove();
  if (had instanceof HTMLElement && had !== document.body && had.isConnected) had.focus({ preventScroll: true });
  return ok;
}

// copied says that something was copied, or that it could not be: in a
// bubble above the control el (showBubble), or with el null at the
// window's foot, where the copy closes the menu that holds the control
// (a ☰'s version row; AP MobileApp, D115-D), whose bubble would go with
// it.
function copied(el, ok) {
  showBubble(t(ok ? "copy.done" : "copy.failed"), el);
}

// The page's bubble (showBubble): its element and its live region, made
// at the first bubble and kept; the control it shows at, where that was
// when it was last placed, the page's scroll when it was shown, and its
// timers and frame.
const bubbleState = { el: null, live: null, ctrl: null, at: null, scroll: null, timer: 0, say: 0, frame: 0 };

// How far a bubble keeps from its control, and from the window's edges,
// in px.
const BUBBLE_GAP = 4;
const BUBBLE_EDGE = 8;

// showBubble shows a short text for a moment in a bubble: with ctrl,
// above ctrl's centre, as near to it as the window's edges let it, and
// below ctrl where the window has no room above it; without one, at the
// window's bottom centre, above the safe area. It stays ms milliseconds,
// 1.4 s by default, and goes earlier at a scroll that moves ctrl (or,
// without one, at a scroll of the page), and once ctrl has left the page
// or is hidden; a newer bubble takes its place. Its text is said once in
// the page's polite live region, the bubble itself hidden from a screen
// reader. The bubble and the region are made at the first bubble, on the
// page and the connect page alike, and kept; they sit in the page's body,
// or, for a ctrl inside an open modal dialog (:modal, which the top layer
// puts above the body; one opened with show() is not, but for the one
// that says it is modal, aria-modal, and lies over the body by its
// z-index: PageModal, ui/src/shared/dialog.tsx), in that dialog, so that
// the bubble shows there.
function showBubble(text, ctrl, { ms = 1400 } = {}) {
  const b = bubbleState;
  if (!b.el) {
    b.el = textEl("div", "", "bubble hidden");
    b.el.id = "bubble";
    b.el.setAttribute("aria-hidden", "true");
    b.live = textEl("span", "", "visually-hidden");
    b.live.id = "bubble-status";
    b.live.setAttribute("role", "status");
    b.live.setAttribute("aria-live", "polite");
    addEventListener("scroll", bubbleScrolled, { capture: true, passive: true });
  }
  const host = (ctrl && ctrl.closest && ctrl.closest("dialog:modal, dialog[aria-modal=true]")) || document.body;
  if (b.el.parentNode !== host) host.append(b.live, b.el);
  clearTimeout(b.timer);
  clearTimeout(b.say);
  cancelAnimationFrame(b.frame);
  b.ctrl = ctrl || null;
  b.scroll = [window.scrollX, window.scrollY];
  b.el.textContent = text;
  b.el.classList.toggle("foot", !b.ctrl);
  b.el.classList.remove("hidden");
  if (b.ctrl) followBubble();
  else Object.assign(b.el.style, { left: "", top: "" });
  b.timer = setTimeout(hideBubble, ms);
  // emptied, then the words, so that a screen reader hears a text the
  // region holds already
  b.live.textContent = "";
  b.say = setTimeout(() => {
    b.live.textContent = text;
  }, 50);
}

// hideBubble takes the bubble away (showBubble); what its live region
// said stays there.
function hideBubble() {
  const b = bubbleState;
  clearTimeout(b.timer);
  cancelAnimationFrame(b.frame);
  b.timer = 0;
  b.frame = 0;
  b.ctrl = null;
  b.at = null;
  if (b.el) b.el.classList.add("hidden");
}

// followBubble keeps the bubble at its control, frame by frame while it
// shows, where the page's layout moves the control, and takes it away
// once the control has left the page or is hidden: a bubble over the
// element drawn in its place (a new suggested password) would say what
// was not done to it.
function followBubble() {
  const b = bubbleState;
  b.frame = 0;
  if (!b.ctrl) return;
  if (!b.ctrl.isConnected || !b.ctrl.getClientRects().length) {
    hideBubble();
    return;
  }
  placeBubble();
  b.frame = requestAnimationFrame(followBubble);
}

// placeBubble places the bubble above its control's centre, kept
// BUBBLE_EDGE inside the window's edges, or below the control where the
// window has no room above it.
function placeBubble() {
  const b = bubbleState;
  const r = b.ctrl.getBoundingClientRect();
  const vw = document.documentElement.clientWidth;
  const vh = document.documentElement.clientHeight;
  const w = b.el.offsetWidth;
  const h = b.el.offsetHeight;
  const left = Math.max(BUBBLE_EDGE, Math.min(r.left + r.width / 2 - w / 2, vw - BUBBLE_EDGE - w));
  let top = r.top - BUBBLE_GAP - h;
  if (top < BUBBLE_EDGE) top = Math.max(BUBBLE_EDGE, Math.min(r.bottom + BUBBLE_GAP, vh - BUBBLE_EDGE - h));
  b.el.style.left = left + "px";
  b.el.style.top = top + "px";
  b.at = r;
}

// bubbleScrolled takes the bubble away at a scroll that has moved its
// control, the page's or a box's that holds it, since a bubble fixed in
// the window would stay where the control was; without a control, at a
// scroll of the page. A scroll elsewhere, or one that had ended before
// the bubble showed, leaves it.
function bubbleScrolled() {
  const b = bubbleState;
  if (!b.el || b.el.classList.contains("hidden")) return;
  if (b.ctrl) {
    const r = b.ctrl.getBoundingClientRect();
    if (b.at && Math.abs(r.left - b.at.left) < 0.5 && Math.abs(r.top - b.at.top) < 0.5) return;
  } else if (b.scroll && window.scrollX === b.scroll[0] && window.scrollY === b.scroll[1]) {
    return;
  }
  hideBubble();
}

// copyable makes an element copy what get() returns on a click, and on
// Enter or Space: a button to the keyboard and a screen reader, named by
// label, its tooltip saying so; with foot the bubble says it at the
// window's foot, not above the element (copied). Wired once; label may
// change later (copyLabel).
function copyable(el, get, label, { foot = false } = {}) {
  el.classList.add("copyable");
  if (!/^(BUTTON|A)$/.test(el.tagName)) {
    el.setAttribute("role", "button");
    el.tabIndex = 0;
  }
  copyLabel(el, label);
  const run = async (ev) => {
    ev.preventDefault();
    ev.stopPropagation();
    const text = get();
    if (text) copied(foot ? null : el, await copyText(text));
  };
  el.addEventListener("click", run);
  el.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter" || ev.key === " ") run(ev);
  });
  return el;
}

// copyLabel names a copyable element: what it copies, for a screen
// reader and as its tooltip, the page's where it shows no word (the copy
// icon), the browser's title where it does.
function copyLabel(el, label) {
  el.setAttribute("aria-label", label);
  if (el.textContent.trim()) el.title = label;
  else tipped(el, label, label);
}

// copyIcon is a small button with the copy icon that copies what get()
// returns; label names what it copies; opts as copyable's.
function copyIcon(get, label, opts) {
  return copyable(iconButton("icon-copy", label, null, "copy-icon"), get, label, opts);
}

// copyEl is a text that copies itself, as a mono span, and with icon a
// copy icon after it, both copying text; label names what.
function copyEl(text, { label, icon, cls } = {}) {
  const span = textEl("span", text, cls || "mono");
  const name = t("copy.what", { what: label || text });
  copyable(span, () => text, name);
  if (!icon) return span;
  return elem("span", "copy-pair", span, copyIcon(() => text, name));
}

// iconButton is a button that shows an icon of the page only, so its
// name is aria and its tooltip title where it has one, else aria (the
// page's tooltip, tipped); opts as for button, iconCls the icon's class
// ("ni"). A button that shows a character in place of an icon, a ×,
// is button(character, { icon: true, aria, … }).
function iconButton(symbol, aria, onClick, opts) {
  const o = Object.assign({}, typeof opts === "string" ? { cls: opts } : opts, { aria, icon: true });
  const b = button("", o, onClick);
  b.appendChild(iconEl(symbol, o.iconCls || "ni"));
  return b;
}

// switchEl is a slide switch: a checkbox styled as a switch, with its
// label; name, when given, is the checkbox's name in its form.
function switchEl(label, checked, onChange, name) {
  const sw = document.createElement("label");
  sw.className = "switch";
  const cb = document.createElement("input");
  cb.type = "checkbox";
  cb.checked = !!checked;
  if (name) cb.name = name;
  if (onChange) cb.addEventListener("change", () => onChange(cb.checked));
  const slider = textEl("span", "", "slider");
  slider.setAttribute("aria-hidden", "true");
  sw.append(cb, slider, textEl("span", label, "switch-label"));
  return sw;
}

// fieldRow is a row of a label and its control (.field): the label at
// the left, the control at the right on the same line, wrapping under
// the label where there is no room; wide puts the control on a line of
// its own at full width, for text inputs and long selects. unit follows
// the control; help is the key of a help button and its explanation
// (helpParts); hint is a line of small text under the row; id is the
// control's id, for the label, else it gets one. Without a label the
// control labels itself (a switch), and the help button follows it.
let fieldSeq = 0;
function fieldRow(label, control, { unit, help, hint, id, wide } = {}) {
  const row = document.createElement("div");
  row.className = "field" + (wide ? " wide" : "");
  if (label) {
    const lab = textEl("label", label);
    const target = control.matches("input, select, textarea") ? control : control.querySelector("input, select, textarea");
    if (target) {
      if (id) target.id = id;
      else if (!target.id) target.id = "field-" + ++fieldSeq;
      lab.htmlFor = target.id;
    }
    row.appendChild(lab);
  }
  let text = null;
  if (help) {
    const h = helpParts(help, label || control.textContent);
    if (label) row.appendChild(h.btn);
    text = h;
  }
  let box = control;
  if (unit) {
    box = document.createElement("span");
    box.className = "inline";
    box.append(control, textEl("span", unit, "muted"));
  }
  if (label) box.classList.add("field-control");
  row.appendChild(box);
  if (text && !label) row.appendChild(text.btn);
  if (text) row.appendChild(text.text);
  if (hint) row.appendChild(textEl("p", hint, "muted small field-hint"));
  return row;
}

// numberInput is a number input calling onChange with its number, or
// undefined when emptied.
function numberInput(value, min, max, step, onChange) {
  const i = document.createElement("input");
  i.type = "number";
  i.min = String(min);
  i.max = String(max);
  i.step = String(step);
  if (value !== undefined && value !== null) i.value = String(value);
  i.addEventListener("change", () => onChange(i.value === "" ? undefined : Number(i.value)));
  return i;
}

// showResult says how an action went in a message element: the text,
// the class ok or bad; no text hides it. The element is the part's once
// the parts have run (MassimoParts.result, ui/src/shared/result.tsx): a
// success has a × and goes by itself, an error has a × and stays, and a
// state (state: a read that failed, a hint under a field) has neither;
// from is the control that caused it, which the × gives the focus back
// to (the one last used where it is not given; a function finds it when the
// × is pressed); plain is a state's neutral
// line, with neither the green nor the red of a result, in the colour of
// its own classes. Before the parts have run it writes the text and the
// classes alone. It returns what takes this text back (takeBack of the
// call): it does so only while the line still says it, so that a caller who
// said a failure can take it back once the same thing works, and never
// another message the line has been given meanwhile (a line is shared by
// whatever the page says on it), nor one the × or its time has closed.
function showResult(el, text, ok, state, from, plain) {
  const part = window.MassimoParts && window.MassimoParts.result;
  const call = text ? {} : null;
  saidBy.set(el, call);
  if (part) {
    part(el, text ? { text, ok: !!ok, state: !!state, from } : null, () => {
      failedLines.delete(el);
      stateLines.delete(el);
      shownLines.delete(el);
      if (saidBy.get(el) === call) saidBy.delete(el);
    }, !!plain);
  } else {
    el.textContent = text || "";
    el.classList.toggle("hidden", !text);
    el.classList.toggle("ok", !!text && !!ok && !plain);
    el.classList.toggle("bad", !!text && !ok && !plain);
  }
  if (text && !ok) failedLines.add(el);
  else failedLines.delete(el);
  if (text && state) stateLines.add(el);
  else stateLines.delete(el);
  if (text) shownLines.add(el);
  else shownLines.delete(el);
  return () => {
    if (call && saidBy.get(el) === call) showResult(el, "");
  };
}

// saidBy is the call of showResult that said what a line says now (null
// where it says none), so that what a call returned takes back that call's
// text and no other.
const saidBy = new WeakMap();

// shownLines are the lines that showResult shows a text in, until the text
// is taken back or the line is closed or goes by its time, so that the page
// can take back what it told a user who is gone (forgetLines).
const shownLines = new Set();

// failedLines are the lines that showResult shows a failure in, so that
// the page can take back what it told a user who is gone (forgetNotSent,
// app.js); a line that is closed leaves them.
const failedLines = new Set();

// stateLines are the lines that showResult shows a state in.
const stateLines = new Set();

// forgetLines takes back every line showResult shows, a success, an error
// or a state, for a user who is gone (forgetSession, login.js): what a
// line says is of that user's rooms and writes, and a success's time runs
// only while the line is seen, which the signed-out page does not show.
function forgetLines() {
  for (const el of [...shownLines]) showResult(el, "");
}

// dropResult lets go of the line of el, an element that leaves the page
// (a server's settings, closed): its part is unmounted, so that nothing
// keeps the detached element or runs a time for it, and the page's lists
// forget it.
function dropResult(el) {
  const part = window.MassimoParts && window.MassimoParts.resultOut;
  if (part) part(el);
  failedLines.delete(el);
  stateLines.delete(el);
  shownLines.delete(el);
}

// takeBackState takes back the line of el where it says a state (a read
// that failed), once what it waits for is over: a result stays until its
// time or its × takes it away.
function takeBackState(el) {
  if (stateLines.has(el)) showResult(el, "");
}

// fromTemplate clones the first element of a <template> of the page.
// The template's data-i18n texts are those of the language of the last
// applyI18n(document); a change of language applies them again and then
// redraws what was cloned from them.
function fromTemplate(id) {
  return document.getElementById(id).content.firstElementChild.cloneNode(true);
}

// downloadBlob saves a blob as a file: a blob: link with the download
// attribute, which the page's Content-Security-Policy allows.
function downloadBlob(name, blob) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// --- the OPAQUE client (docs/api-v1.md, "The sign-in by OPAQUE") ---------
//
// What the sign-in (login.js) and the connect page's password ask
// (connect.js, AP MobileApp D162-A) share of the vendored client.

// opaqueLoad is the vendored OPAQUE client (ui/vendor/opaque.js,
// @serenity-kit/opaque), imported when a sign-in or a password first
// needs it rather than with the page.
let opaqueLoad = null;

function opaqueModule() {
  if (!opaqueLoad) {
    opaqueLoad = import("./vendor/opaque.js").then(async (m) => {
      await m.ready;
      return m;
    });
    opaqueLoad.catch(() => {
      opaqueLoad = null;
    });
  }
  return opaqueLoad;
}

// keyStretching is the argon2id a record asks for, "m=19456,t=2,p=1" as
// the server sends it, in the client's terms.
function keyStretching(ksf) {
  const m = /^m=(\d+),t=(\d+),p=(\d+)$/.exec(ksf || "");
  if (!m) throw new Error("the server's key stretching " + JSON.stringify(ksf));
  return { "argon2id-custom": { memory: Number(m[1]), iterations: Number(m[2]), parallelism: Number(m[3]) } };
}

// NO_KE3 ends a sign-in whose answer the password did not open: a KE3 the
// server refuses as a wrong password, so that it lets the address go at
// once rather than after the start's minute.
const NO_KE3 = "A".repeat(86);

// --- a page of section cards -------------------------------------------
//
// A long page (System settings) is a grid of cards, each a
// section.section-card with an id (ui/src/shared/card.ts): their folds,
// kept in this browser, and their heads' badges are the parts'
// (ui/src/chrome/).

// showCard brings a card into view, opened, with the focus on its
// heading's button, as the parts do (ui/src/shared/card.ts showCard); on a
// page just opened (instant) it is kept there while the cards around it
// grow. home.js calls it.
function showCard(card, instant) {
  MassimoParts.chrome.showCard(card.id, instant);
}

// BRAND_PARTS are the parts of Massimo's mark in the sprite
// (ui/brand/brand.svg, make ui-brand, tools/brand/README.md), each with
// the class that colours it (ui/brand/brand.css): the cover first. The
// parts draw the mark with a copy of their own (ui/src/shared/brand.tsx):
// brandMarks draws it over the skeleton's data-brand, which connect.html
// has too, and the connect page loads no parts.js.
const BRAND_PARTS = [
  ["cover", "brand-cover"],
  ["back", "brand-back"],
  ["m", "brand-m"],
  ["hour", "brand-hands"],
  ["minute", "brand-hands"],
];

// brandMarks draws Massimo's logo over every element marked data-brand,
// whose own text, the word, stays: under the drawing's cover once the
// sprite has come, in view until then and where it never comes, and what
// a screen reader reads. Each gets the full logo and the small mark, of
// which style.css shows one; the drawings are hidden from screen readers.
function brandMarks(root = document) {
  const NS = "http://www.w3.org/2000/svg";
  const draw = (cls, prefix, parts) => {
    const svg = document.createElementNS(NS, "svg");
    svg.setAttribute("class", cls);
    svg.setAttribute("aria-hidden", "true");
    svg.setAttribute("focusable", "false");
    for (const [part, partClass] of parts) {
      const use = document.createElementNS(NS, "use");
      use.setAttribute("href", "ui/brand/brand.svg#" + prefix + "-" + part);
      use.setAttribute("class", partClass);
      svg.appendChild(use);
    }
    return svg;
  };
  for (const el of root.querySelectorAll("[data-brand]")) {
    if (el.querySelector("svg")) continue;
    el.append(
      draw("brand-logo", "logo", [...BRAND_PARTS, ["letters", "brand-letters"], ["dot", "brand-hands"]]),
      draw("brand-mark", "mark", BRAND_PARTS),
    );
  }
}

document.addEventListener("DOMContentLoaded", () => brandMarks());

// --- menus ---------------------------------------------------------------
//
// Every menu is a part's (Dropdown of ui/src/shared/menu.tsx), which its
// floating box places and closes (ui/src/shared/popup.ts); what stays here
// is the arrow keys they call.

// menuArrows gives a menu (Dropdown) the arrow keys of a menu button, its items
// the elements matching selector that are shown, with a box and not
// hidden by visibility (a role's needs-* class hides some of ☰'s).
// Closed, ArrowDown and Alt+ArrowDown on its summary open it, and with
// choice (the choice of one item, the Picker of ui/src/shared/menu.tsx)
// Alt+ArrowUp and F4 too, as a select opens its list: the key's default,
// a scroll of the page, prevented, the list placed (by place, which the menu
// gives: a part's menu places its own box), and the
// focus on a choice's item marked current, else on the first item; with
// none on, the focus stays on the summary. A summary greyed with
// aria-disabled (a menu that cannot be used now) is not opened by them,
// the page still not scrolling. Open, down and up move the focus between
// the items, round at the ends, from its summary down to the first and up
// to the last; on the summary of a menu with none on they scroll nothing.
// An element of the menu that takes the arrow keys itself (a list, a
// field, a radio button) keeps them.
function menuArrows(details, selector, choice, place) {
  const visible = (el) => {
    const r = el.getBoundingClientRect();
    if (!r.width || !r.height) return false;
    // checkVisibilityCSS is visibilityProperty's name before Chromium 121 and Firefox 122
    if (el.checkVisibility) return el.checkVisibility({ visibilityProperty: true, checkVisibilityCSS: true });
    return getComputedStyle(el).visibility === "visible";
  };
  const shown = () => [...details.querySelectorAll(selector)].filter(visible);
  const keepsKeys = (el) =>
    el.isContentEditable || el.matches("select, textarea, input:not([type=checkbox], [type=button], [type=submit], [type=reset], [type=image])");
  const opens = (ev) => {
    if (ev.ctrlKey || ev.metaKey || ev.shiftKey) return false;
    if (ev.key === "ArrowDown") return true;
    return choice && ((ev.key === "ArrowUp" && ev.altKey) || (ev.key === "F4" && !ev.altKey));
  };
  details.addEventListener("keydown", (ev) => {
    const summary = details.querySelector(":scope > summary");
    if (!details.open) {
      if (ev.target !== summary || !opens(ev)) return;
      ev.preventDefault();
      if (summary.getAttribute("aria-disabled") === "true") return;
      details.open = true;
      place(details);
      const items = shown();
      const b = (choice && items.find((x) => x.getAttribute("aria-current") === "true")) || items[0];
      if (b) b.focus();
      return;
    }
    if ((ev.key !== "ArrowDown" && ev.key !== "ArrowUp") || keepsKeys(ev.target)) return;
    const items = shown();
    if (!items.length) {
      if (ev.target === summary) ev.preventDefault();
      return;
    }
    ev.preventDefault();
    const i = items.indexOf(document.activeElement);
    const next = ev.key === "ArrowDown" ? (i + 1) % items.length : (i <= 0 ? items.length - 1 : i - 1);
    items[next].focus();
  });
}
