// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo apps' connect page (connect.html, docs/app.md): the
// servers the app keeps, sorted by the name shown, each probed at its LAN
// and its remote address, marked where the app holds a session, and
// opened in the app by a tap, the app asking for the fingerprint first
// where a login is kept; the list's ☰ in the header (the app's version,
// Add server…, Sign out of all, Forget all stored credentials, App
// settings, Exit); the servers discovery finds and an address
// typed, probed before they are added, in a card shown while the list is
// empty or from the ☰; the fingerprint sheet of a self-signed
// certificate; a server's settings with Open at start, its session, its
// certificate, its login by fingerprint with Store login, which asks for
// the password in the page's dialog where the server asks for it first,
// and the keys and
// sessions of the phone's left valid there, and the row's sign-in icon
// that opens its sign-in card; the app's
// own settings, its appearance; a server's settings or App settings open at
// the start where a server's ☰ asked for them; a server whose page failed
// to load said not to answer; Back, which the app sends as an event while
// the page has told it that something is open, and which closes the layers
// in turn, the topmost first (syncBack, closeTop);
// a pull down in the app, which checks every server again as ↻ does; the
// server on the phone where the app has
// it built in; what an action came to, as a message at the page's foot. Everything
// goes through the app's bridge, window.massimo, whose calls answer with
// promises and whose events arrive as "massimo" events on window; a
// browser has no bridge and sees a line saying that the page is the
// app's. Loaded after i18n.js and components.js, without app.js.
"use strict";

// --- the page links: Servers, Add server and Settings -----------------

// PAGE_VIEWS are the list's pages, in the row's order (src/connect.tsx):
// the Servers card's list, the Add card, and App settings, whose link the
// app has where it keeps settings.
const PAGE_VIEWS = ["servers", "add", "app"];

// firstPage is the page the list opens at, and Back returns to: Servers
// once a server is saved, Add server while none is.
function firstPage() {
  return conn.servers.length > 0 ? "servers" : "add";
}

// pageNow is the page shown: the one chosen, else the first; App settings
// only where the app has them.
function pageNow() {
  const p = conn.page;
  if (p === "app" && !can("settings")) return firstPage();
  return PAGE_VIEWS.includes(p) ? p : firstPage();
}

// renderPages shows the page chosen: the Servers card's list and its ↻
// for Servers, the Add card, or App settings, the row of page links with
// the one shown marked; and tells the app what is open (syncBack).
function renderPages() {
  const now = pageNow();
  $("servers-body").classList.toggle("hidden", now !== "servers");
  $("probe-btn").classList.toggle("hidden", now !== "servers");
  $("add").classList.toggle("hidden", now !== "add");
  $("app-card").classList.toggle("hidden", now !== "app");
  if (conn.links) conn.links.show(now, can("settings"));
  syncBack();
}

// initPages draws the row of page links into the Servers card's head,
// where the bundle has it; a link chosen shows its page (showPage).
function initPages() {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.pageLinks !== "function") return;
  conn.links = parts.pageLinks($("page-links"), showPage);
}

// focusLinks gives the focus to the link of the page shown (found by its
// view, the row being drawn again a moment later), where a page
// closed or a server removed leaves it nowhere.
function focusLinks() {
  const link = document.querySelector(`#page-links .page-link[data-view="${pageNow()}"]`);
  if (link) link.focus();
}

// showPage shows a page: a link chosen, Back, a server added; null is the
// first page. The Add page starts discovery, as it opens from a link; App
// settings are noted in the page's address, which the app loads again once
// it took another appearance (initApp), and the note goes with them. A page
// other than the first counts as open for Back (anyOpen); no page takes the
// focus, which stays on the link chosen.
function showPage(view) {
  const was = pageNow();
  conn.page = view && view !== firstPage() ? view : null;
  const now = pageNow();
  if (now === was) {
    renderPages();
    return;
  }
  if (was === "add") showResult($("add-msg"), "", false);
  if (was === "app") {
    showResult($("app-msg"), "", false);
    history.replaceState(history.state, "", location.pathname + location.search);
  }
  if (now === "app") history.replaceState(history.state, "", location.pathname + location.search + APP_HASH);
  renderPages();
  if (now === "add") search();
}

// applyAppearance gives the page the app's appearance, as theme.js gives
// the web UI its mode: data-theme on <html>, and the browser's own
// controls with it; the app gives the same to every server's page set to
// "as the system", through the phone's mode it sets for itself.
function applyAppearance(a) {
  const root = document.documentElement;
  if (a === "light" || a === "dark") {
    root.dataset.theme = a;
    root.style.colorScheme = a;
  } else {
    root.removeAttribute("data-theme");
    root.style.colorScheme = "";
  }
}

// saveAppearance keeps the appearance chosen (saveSettings) and gives it
// to the page; one the app refused is said in the card, the choice as
// it was.
async function saveAppearance() {
  const sel = $("app-appearance");
  const want = Object.assign({}, conn.app, { appearance: sel.value });
  let saved;
  try {
    saved = await whileBusy(sel, () => conn.bridge.saveSettings(want));
  } catch (e) {
    sel.value = conn.app.appearance;
    showResult($("app-msg"), t("connect.saveFailed", { error: e.message }), false);
    return;
  }
  conn.app = Object.assign({ appearance: "system" }, saved || want);
  applyAppearance(conn.app.appearance);
  showResult($("app-msg"), "", true);
}

// initApp reads the app's settings where it has them and gives the page
// its appearance, which App settings offer to change only once the read
// is over, as the system where it failed; App settings open again where
// the address says they were open when the app loaded the page anew.
async function initApp() {
  if (!can("settings")) return;
  try {
    conn.app = Object.assign({ appearance: "system" }, (await conn.bridge.settings()) || {});
  } catch (e) {
    conn.app = { appearance: "system" };
  }
  if (!APPEARANCES.includes(conn.app.appearance)) conn.app.appearance = "system";
  $("app-appearance").value = conn.app.appearance;
  $("app-appearance").disabled = false;
  applyAppearance(conn.app.appearance);
  if (location.hash === APP_HASH) showPage("app");
}

// initMenu draws the list's ☰ in the header, the shared menu
// (MassimoParts.menu, src/connect/listmenu.tsx), its entries calling the page's
// actions; what it holds is told at renderMenu.
function initMenu() {
  const parts = window.MassimoParts;
  if (parts && typeof parts.menu === "function") {
    conn.menu = parts.menu($("list-menu"), { signOutAll, forgetAll, exit: exitApp });
  }
  $("app-appearance").addEventListener("change", saveAppearance);
}

// initVersion notes the app's version where the bridge gives it (about,
// contract version 7), and whether the phone has a strong biometric
// enrolled (its can, conn.can); the ☰'s first row shows it, Massimo's mark,
// the version and its copy icon, a tap on either copying the whole version
// and closing the ☰ (VersionRow, src/shared/server.tsx; AP MobileApp,
// D115-D). No row where the bridge has no about, or it gives no version.
async function initVersion() {
  if (!can("about")) return;
  let v = "";
  try {
    const a = (await conn.bridge.about()) || {};
    v = typeof a.version === "string" ? a.version.trim() : "";
    conn.can = a.can !== false;
  } catch (e) {
    return;
  }
  conn.version = v;
  renderMenu();
}

// askCan reads again whether the phone has a strong biometric enrolled
// (about's can, contract version 7), as a server's settings open, since
// the user may have enrolled one meanwhile: Store login follows.
async function askCan() {
  if (!can("about")) return;
  let a;
  try {
    a = (await conn.bridge.about()) || {};
  } catch (e) {
    return;
  }
  const c = a.can !== false;
  if (c === conn.can) return;
  conn.can = c;
  renderServers();
}

// exitApp ends the app as a swipe from the recent apps does (exit,
// contract version 7; AP MobileApp, D91-A): the sessions held in memory
// dropped, each one recorded as held left to its revoke code at the next
// start's contact, nothing sent to a server, the app out of the recent
// apps.
async function exitApp() {
  try {
    await conn.bridge.exit();
  } catch (e) {
    say(e.message, { kind: "error" });
  }
}

// --- Back -------------------------------------------------------------

// panelShown notes that a server's settings panel ("settings") was opened,
// or closed, and tells the app what is open (syncBack).
function panelShown(name, on) {
  conn.panels = conn.panels.filter((x) => x !== name);
  if (on) conn.panels.push(name);
  syncBack();
}

// boxes is the number of floating boxes open (MassimoParts.open of
// src/shared/popup.ts): a question that floats from a button, a dialog of
// the shared parts; 0 where the bundle is not loaded.
function boxes() {
  const parts = window.MassimoParts;
  return parts && typeof parts.open === "function" ? parts.open() : 0;
}

// anyOpen reports whether anything is open that Back closes: a box (the ☰
// is one), a dialog (the fingerprint sheet, the move sheet; the password's is
// a box of the shared parts), a panel, the settings' question among them, a
// page other than the first.
function anyOpen() {
  return boxes() > 0 || $("fp-dialog").open || $("move-dialog").open || $("link-dialog").open || pageNow() !== firstPage() || conn.panels.length > 0;
}

// syncBack tells the app, through backOpen (contract version 10), whether
// anything is open, ahead of the Back that would reach it: the app's back
// callback is on while it is, and leaves the app while it is not. Told when
// the state changes alone, and once at the first call; a call that failed
// is told again at the next change.
function syncBack() {
  if (!can("backOpen")) return;
  const open = anyOpen();
  if (open === back.told) return;
  back.told = open;
  conn.bridge.backOpen(open).catch(() => {
    if (back.told === open) back.told = null;
  });
}

// onBack takes the app's event back, its Back with the page's state open:
// the top layer closes (closeTop), and the page tells its state again, as
// a layer that stays (a box held, the settings asking) leaves it open.
function onBack() {
  closeTop();
  syncBack();
}

// closeTop closes what Back closes, the topmost first: the fingerprint
// sheet, as its Cancel does (askTrust resolves false) and the move sheet as
// its Not now does; then a floating box, among them the password's dialog
// and the ☰, as Escape closes it (MassimoParts.closeTop; askPassword
// resolves null), the focus going back to the button where it was in the box
// or on the button, a held one staying, before the panel under it (D3-A,
// D13-A); else a page other than the first, which Back shows the first page
// instead (Servers once a server is
// saved); else a server's settings, with changes asking first, the focus
// where its own close puts it.
function closeTop() {
  for (const id of ["fp-dialog", "move-dialog", "link-dialog"]) {
    if ($(id).open) {
      $(id).close();
      return;
    }
  }
  if (boxes() > 0) {
    window.MassimoParts.closeTop();
    return;
  }
  if (pageNow() !== firstPage()) {
    showPage(null);
    focusLinks();
    return;
  }
  if (!conn.panels.includes("settings")) return;
  if (!conn.open) panelShown("settings", false); // gone by other means: nothing to close
  else closeSettingsAsked();
}

// initBack wires Back: the floating boxes' (MassimoParts.watch), the ☰
// among them, opening and closing tell the app what is open.
function initBack() {
  const parts = window.MassimoParts;
  if (parts && typeof parts.watch === "function") parts.watch(syncBack);
}

// --- adding a server --------------------------------------------------

// keyForm reports whether fp is a CA key's fingerprint, `SHA256:` and
// base64, as `massimo tls show` writes it, and not a certificate's, hex
// pairs between colons.
function keyForm(fp) {
  return !!fp && fp.split(":").length === 2;
}

// showFingerprint writes a fingerprint into an element so that a line
// breaks only after one of its colons, never inside a pair of digits,
// and a copy of it is the fingerprint as it is.
function showFingerprint(el, fp) {
  clear(el);
  el.classList.toggle("ca-key", keyForm(fp));
  const parts = (fp || "").split(":");
  parts.forEach((part, i) => {
    el.append(i < parts.length - 1 ? part + ":" : part);
    if (i < parts.length - 1) el.appendChild(document.createElement("wbr"));
  });
}

// fingerprintCopy makes the fingerprint shown in el copy what get()
// returns, the colon form, on a tap as the sign-in card's does (its text
// stays the bare fingerprint, its breaks in it), and returns its copy
// icon. The icon is named name; the fingerprint keeps its own text as its
// accessible name, which a user compares before trusting it, and has name
// as its tooltip only (fingerprintName).
function fingerprintCopy(el, get, name) {
  copyable(el, get, name);
  fingerprintName(el, name);
  return copyIcon(get, name);
}

// fingerprintName gives the fingerprint el the tooltip name, without an
// aria-label, which would replace its text as its accessible name.
function fingerprintName(el, name) {
  el.removeAttribute("aria-label");
  el.title = name;
}

// The fingerprints the sheet shows now, which its copy icons (the markup's)
// copy.
const fpSheetCopy = { old: "", fresh: "" };

// initFingerprintSheet puts a copy icon beside each fingerprint of the
// sheet, the markup's boxes (.copy-pair), once; they copy the fingerprints
// askTrust has set (fpSheetCopy).
function initFingerprintSheet() {
  $("fp-old").after(fingerprintCopy($("fp-old"), () => fpSheetCopy.old, ""));
  $("fp-new").after(fingerprintCopy($("fp-new"), () => fpSheetCopy.fresh, ""));
  nameFingerprintSheet();
}

// nameFingerprintSheet names the sheet's fingerprints and their icons in
// the page's language of the time.
function nameFingerprintSheet() {
  // the new one is the certificate's, or the CA key's, as its label says (askTrust)
  const fresh = $("fp-new-ca").classList.contains("hidden") ? "connect.fpCopyNew" : "connect.fpCopyCA";
  for (const [id, key] of [["fp-old", "connect.fpCopyOld"], ["fp-new", fresh]]) {
    fingerprintName($(id), t(key));
    copyLabel($(id).nextElementSibling, t(key));
  }
}

// askTrust shows the fingerprint sheet for the server at url and
// resolves true when the user trusts the certificate: fresh, the
// server's, for the first time, or in place of old, the one trusted
// until now, whose change it warns of. With ca, fresh is the fingerprint
// of the key of the box's CA that signed the certificate, which is what
// the app then pins; from is the address a redirect led here from, which
// the sheet names beside url; with trusted, a redirect's target whose
// certificate the phone trusts, where the question is the address. While
// it shows, Back closes it as Cancel does (syncBack, closeTop).
function askTrust({ url, old, fresh, ca, from, trusted }) {
  const dlg = $("fp-dialog");
  const params = { address: hostOf(url) };
  $("fp-title").textContent = old ? t("connect.fpChangedTitle") : trusted ? t("connect.movedTitle") : t("connect.fpTitle");
  const text = trusted ? "connect.movedText" : old ? (ca ? "connect.fpCaChangedText" : "connect.fpChangedText") : ca ? "connect.fpCaText" : "connect.fpText";
  const moved = from ? t("connect.fpMoved", { from, address: url }) + " " : "";
  $("fp-text").textContent = moved + t(text, params);
  // the label of the two that the sheet holds, each translated with the page
  $("fp-new-cert").classList.toggle("hidden", !!ca);
  $("fp-new-ca").classList.toggle("hidden", !ca);
  // the command on the box is code and copies itself, inside the sentence (AP MobileApp, D194-D)
  $("fp-compare").replaceChildren(...tNodes(ca ? "connect.fpCaCompare" : "connect.fpCompare", { command: copyEl("massimo tls show", { icon: true, cls: "mono tls-command" }) }));
  $("fp-old-row").classList.toggle("hidden", !old);
  showFingerprint($("fp-old"), old);
  showFingerprint($("fp-new"), fresh);
  fpSheetCopy.old = old;
  fpSheetCopy.fresh = fresh;
  nameFingerprintSheet();
  dlg.classList.toggle("fp-changed", !!old);
  return new Promise((resolve) => {
    let trusted = false;
    $("fp-trust").onclick = () => {
      trusted = true;
      dlg.close();
    };
    $("fp-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("fp-trust").onclick = null;
      $("fp-cancel").onclick = null;
      dlg.onclose = null;
      resolve(trusted);
      syncBack();
    };
    dlg.showModal();
    $("fp-cancel").focus();
    syncBack(); // Back closes the sheet as its Cancel does (closeTop)
  });
}

// addServer probes the addresses of a server to add and adds it at the
// first that answers, after the fingerprint sheet where its certificate
// is not one the phone trusts; what happened goes to the toast. A server
// already in the list by its node is left as it is (saveNew), with keep,
// a link's, not even an empty address of it filled. Where none answers,
// follow, the https:// address typed, is asked whether it redirects to a
// link (addLink). It resolves whether the server is in the list now.
//
// An address that redirects (D25-C) gives its target's address to the
// server only where it moved for good on the same host, over TLS from an
// address that passed, and the target passed its check. Else the address
// typed is saved, and unless it moved so, the user is asked first, naming
// both addresses: on the sheet of the target's certificate, or, where the
// phone trusts that one, about the redirect itself, whose certificate the
// server then trusts for that target (movedFp).
async function addServer(urls, { name, node, keep, follow }) {
  let results;
  try {
    results = (await conn.bridge.probe(urls, "")) || [];
  } catch (e) {
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the step down from https:// to http:// is none for a node known with a CA (AP ServerTrust, D3-A)
  const caOverPlain = (x) => (x && x.ok && x.node && plainHTTP(x.moved_to || x.url) && conn.servers.find((s) => s.node === x.node && hasCA(s))) || null;
  const r = results.find((x) => x && !caOverPlain(x) && (x.ok || (x.trusted === false && x.fingerprint)));
  if (!r) {
    const known = results.map(caOverPlain).find(Boolean);
    if (known) {
      say(t("connect.knownPlain", { name: shownName(known) }), { kind: "error" });
      return false;
    }
    const link = follow && conn.bridge.followLink ? await conn.bridge.followLink(follow).catch(() => null) : null;
    if (link) return addLink(link);
    const failed = results.find((x) => x && x.error);
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + (failed ? " " + failed.error : ""), { kind: "error" });
    return false;
  }
  let answer = r;
  let fp = "";
  let movedFp = "";
  const sheet = (x, trusted) => ({ url: x.moved_to || x.url, old: "", fresh: x.ca || x.fingerprint, ca: !!x.ca, from: x.moved_to ? x.url : "", trusted });
  const no = (key) => {
    say(t(key), { kind: "error" });
    return false;
  };
  if (!r.ok) {
    if (!(await askTrust(sheet(r, false)))) return no("connect.notTrusted");
    fp = r.fingerprint;
    // the address typed is asked again with what was trusted, and has to lead where the sheet said
    try {
      [answer] = (await conn.bridge.probe([r.url], fp)) || [];
    } catch (e) {
      answer = { ok: false, error: e.message };
    }
    if (!answer || !answer.ok || (r.moved_to && answer.moved_to !== r.moved_to)) {
      say(t("connect.noAnswer", { address: hostOf(r.url) }) + (answer && answer.error ? " " + answer.error : ""), { kind: "error" });
      return false;
    }
  }
  // a target the first sheet did not name
  if (answer.moved_to && !takes(answer) && !(fp && r.moved_to)) {
    if (!(await askTrust(sheet(answer, true)))) return no("connect.movedNotAdded");
    // a server with a CA passes its check at every target; one without trusts the target's certificate beside its own
    if (!(fp && r.ca) && answer.fingerprint !== fp) movedFp = answer.fingerprint;
  }
  const url = takes(answer) ? answer.moved_to : answer.url || r.url;
  return saveNew({ name, url, node: answer.node || node || "", fp, movedFp, keep });
}

// takes says whether a probe's redirect gives its target to the server:
// it moved for good on the same host (D25-C).
function takes(x) {
  return !!x.moved_to && x.moved_for_good === true && new URL(x.moved_to).hostname === new URL(x.url).hostname;
}

// --- the link that adds a server (contract version 12) --------------------

// askLink shows the server a link names, its name and addresses as the
// link gives them, and resolves true when the user adds it; Back closes it
// as Cancel does (syncBack, closeTop).
function askLink(link) {
  const dlg = $("link-dialog");
  $("link-name").textContent = link.name || hostOf(link.addresses[0]);
  clear($("link-addresses"));
  for (const a of link.addresses) $("link-addresses").appendChild(textEl("li", a));
  return new Promise((resolve) => {
    let add = false;
    $("link-add").onclick = () => {
      add = true;
      dlg.close();
    };
    $("link-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("link-add").onclick = null;
      $("link-cancel").onclick = null;
      dlg.onclose = null;
      resolve(add);
      syncBack();
    };
    dlg.showModal();
    $("link-cancel").focus();
    syncBack();
  });
}

// addLink adds the server of a link, after asking (AP ServerTrust, "The
// link and its code"). A link of a node the list has changes nothing of the
// saved server and sends nothing. Nothing of the link's addresses is asked
// before the user adds. No fingerprint is compared where an address answers
// with the link's node and a CA of the link's fingerprint, or with the
// link's node over a certificate the phone trusts; else the server is added
// as at an address typed, its trust question asked. It resolves whether the
// server was added.
async function addLink(link) {
  if (link.error) {
    say(t(link.error === "newer" ? "connect.link.newer" : "connect.link.none"), { kind: "error" });
    return false;
  }
  const known = () => conn.servers.find((s) => s.node === link.node);
  if (known()) {
    say(t("connect.knownNotChanged", { name: shownName(known()) }), { kind: "error" });
    return false;
  }
  if (!(await askLink(link))) return false;
  let results;
  try {
    results = (await conn.bridge.probe(link.addresses, "")) || [];
  } catch (e) {
    say(t("connect.noAnswer", { address: hostOf(link.addresses[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the addresses that are the link's server without a question, and the fingerprint its CA signed
  const ours = [];
  let fp = "";
  for (const r of results) {
    if (!r) continue;
    let answer = r;
    let pinned = "";
    if (!r.ok) {
      if (!(r.trusted === false && r.fingerprint && link.ca && r.ca === link.ca)) continue;
      [answer] = (await conn.bridge.probe([r.url], r.fingerprint).catch(() => [])) || [];
      pinned = r.fingerprint;
    }
    if (!answer || !answer.ok || answer.node !== link.node || (answer.moved_to && !takes(answer))) continue;
    ours.push(takes(answer) ? answer.moved_to : answer.url || r.url);
    if (!fp) fp = pinned;
  }
  if (!ours.length) return addServer(link.addresses, { name: "", node: "", keep: true });
  const where = (url) => (isPrivateHost(new URL(url).hostname) ? "lan" : "remote");
  const urls = { lan: "", remote: "" };
  // the addresses that answered first; then, where a CA is pinned, which alone can answer at them, the link's others
  for (const u of fp ? [...ours, ...link.addresses] : ours) urls[where(u)] = urls[where(u)] || u;
  return saveNew({ name: link.name, url: ours[0], node: link.node, fp, keep: true, urls });
}

// takeLinks asks about the link an intent carried, and about those that
// arrive meanwhile, one after the other. One whose event comes while the
// app's answer that none waits is still on its way is asked for again.
async function takeLinks() {
  if (!conn.bridge.takeLink) return;
  conn.linkWaits = true;
  if (conn.linking) return; // the loop under way sees linkWaits
  conn.linking = true;
  try {
    while (conn.linkWaits) {
      conn.linkWaits = false;
      const link = await conn.bridge.takeLink();
      if (!link) continue;
      showPage(null);
      await addLink(link);
      conn.linkWaits = true; // the app keeps one link: another may have come
    }
  } catch (e) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  } finally {
    conn.linking = false;
  }
}

// fillsKnown reports whether Add may give a server already in the list
// the address url: only into its empty slot where, an https address that
// answers with the server's node and passes the check of its CA, or shows
// the very certificate pinned for it where it has none.
// Anything else (another certificate, http, an address in place of one it
// has, a server with no pin) is changed in its settings by hand.
async function fillsKnown(known, where, url) {
  if (!known.fp || known[where] || !url.startsWith("https://")) return false;
  let r;
  try {
    [r] = (await conn.bridge.probe([url], known.fp, known.id)) || [];
  } catch (e) {
    return false;
  }
  return !!r && r.ok === true && !r.moved_to && r.node === known.node && (!!known.ca_fingerprint || r.fingerprint === known.fp);
}

// saveNew keeps a server that answered: a new one named as discovery
// heard its node where it did, else by its address, until discovery
// hears it (takeHeardName), opened at start where it is the first; one
// in the list by its node changes nothing of it (fillsKnown aside, and
// never with keep), and says where its address and certificate are
// changed. urls, a link's, are both addresses of a new one. The Add card
// closes, and the server's row takes the focus.
async function saveNew({ name, url, node, fp, movedFp, keep, urls }) {
  const where = isPrivateHost(new URL(url).hostname) ? "lan" : "remote";
  const known = node ? conn.servers.find((s) => s.node === node) : null;
  const heard = node ? conn.heard[node] : "";
  let saved;
  try {
    if (known) {
      if (keep || !(await fillsKnown(known, where, url))) {
        say(t("connect.knownNotChanged", { name: known.name }), { kind: "error" });
        return false;
      }
      saved = await conn.bridge.save(Object.assign({}, known, { [where]: url }));
    } else {
      const at = urls || { lan: where === "lan" ? url : "", remote: where === "remote" ? url : "" };
      saved = await conn.bridge.save({ name: name || heard || hostOf(url), node, ...at, fp: "", ask: "start", push: false, start: conn.servers.length === 0 });
      if (fp) await conn.bridge.trust(saved.id, fp, true);
      if (movedFp) await conn.bridge.trust(saved.id, movedFp);
    }
  } catch (e) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
    return false;
  }
  await loadServers();
  conn.found = conn.found.filter((f) => !(node && f.node === node) && f.url !== url);
  renderFound();
  showPage(null);
  renderServers();
  say(known ? t("connect.known", { name: saved.name }) : t("connect.added", { name: saved.name }));
  const open = document.querySelector(`.server-row[data-id="${CSS.escape(saved.id)}"] .server-open`);
  if (open) open.focus();
  probeServer(serverById(saved.id));
  return true;
}

// addAddress adds the server at the address typed; one that is not an
// address is said under the field, where it is typed.
async function addAddress() {
  const input = $("add-address");
  const msg = $("add-msg");
  const text = input.value.trim();
  const button = $("add-form").querySelector("button[type=submit]");
  // a pasted link, read by its form alone, which sends nothing
  const link = conn.bridge.readLink ? await conn.bridge.readLink(text).catch(() => null) : null;
  let add;
  if (link) add = () => addLink(link);
  else {
    const urls = addressURLs(text);
    if (!urls.length) {
      showResult(msg, t("connect.badAddress"), false, true);
      input.focus();
      return;
    }
    add = () => addServer(urls, { follow: /^https:\/\//i.test(text) ? text : "" });
  }
  showResult(msg, "", false);
  if (await whileBusy(button, add)) {
    input.value = "";
    warnPlain();
  }
}

// warnPlain warns under the address of a plain-HTTP URL typed outside
// the home network.
function warnPlain() {
  const urls = addressURLs($("add-address").value);
  $("add-warn").classList.toggle("hidden", !(urls.length === 1 && plainOutside(urls[0])));
}

// --- discovery ----------------------------------------------------------

// search asks the app to look for servers on the LAN; they arrive as
// found events while it runs.
async function search() {
  if (conn.searching) return;
  conn.searching = true;
  conn.searchError = "";
  renderFound();
  try {
    await conn.bridge.discover(SEARCH_MS);
  } catch (e) {
    conn.searchError = e.message;
  }
  conn.searching = false;
  renderFound();
}

// namedByAddress reports whether a server is still named by one of its
// addresses, as the page names a server added by its address (saveNew)
// or saved without a name (saveSettings): not by a name the user gave.
function namedByAddress(s) {
  return [s.lan, s.remote].some((u) => u && s.name === hostOf(u));
}

// takeHeardName names a saved server by the name discovery heard for its
// node while it is still named by its address; a name the user gave it
// stays. It resolves the server as it stands.
async function takeHeardName(s, name) {
  if (!name || name === s.name || !namedByAddress(s)) return s;
  try {
    keepServer(await conn.bridge.save(Object.assign({}, s, { name })));
  } catch (e) {
    return s; // named again at the next search
  }
  renderServers();
  return serverById(s.id) || s;
}

// onFound takes a server discovery found: a saved one by its node takes
// the name heard where it is named by its address (takeHeardName), then
// is noted for its LAN address (maybeMoveLan); any other is offered.
function onFound(svc) {
  const url = svc && serviceURL(svc);
  if (!url) return;
  const node = String(svc.node || "");
  const name = String(svc.name || "");
  const saved = node ? conn.servers.find((s) => s.node === node) : null;
  if (node) {
    conn.seen[node] = url;
    conn.heard[node] = name;
  }
  if (saved) {
    takeHeardName(saved, name).then(maybeMoveLan);
    return;
  }
  const f = { name: name || hostOf(url), url, node };
  const i = conn.found.findIndex((x) => (node && x.node === node) || x.url === url);
  if (i >= 0) conn.found[i] = f;
  else conn.found.push(f);
  renderFound();
}

function foundRow(f) {
  const li = fromTemplate("tpl-found");
  li.dataset.url = f.url;
  const add = li.querySelector(".found-add");
  add.addEventListener("click", () => whileBusy(add, () => addServer([f.url], { name: f.name, node: f.node })));
  return li;
}

// plainState says a neutral state in its element (the search's, the server
// on the phone's): a result line of a state, with neither colour nor ×, nor
// end, in the colours of the element's own classes (showResult), taken back
// where there is no text; said only where the text changed, so that a
// screen reader is not told the same state at every render.
function plainState(el, text) {
  if (el.textContent !== text) showResult(el, text, true, true, null, true);
}

// renderFound brings the found servers up to date row by row, and says
// how the search goes.
function renderFound() {
  const list = $("found-list");
  const rows = new Map([...list.children].map((li) => [li.dataset.url, li]));
  for (const f of conn.found) {
    let li = rows.get(f.url);
    rows.delete(f.url);
    if (!li) {
      li = foundRow(f);
      list.appendChild(li);
    }
    li.querySelector(".found-name").textContent = f.name;
    showWhere(li.querySelector(".found-where"), hostOf(f.url), f.name);
  }
  for (const li of rows.values()) li.remove();
  let state = "";
  if (conn.searching) state = t("connect.searching");
  else if (conn.searchError) state = t("connect.searchFailed", { error: conn.searchError });
  else if (!conn.found.length) state = t("connect.foundNone");
  plainState($("found-state"), state);
  setBusy($("search-btn"), conn.searching);
}

// --- the server on the phone (Block 7 of AP MobileApp) -----------------

function renderCore(st) {
  const s = st || {};
  let text = t("connect.coreStopped");
  if (s.running) text = t("connect.coreRunning", { address: hostOf(s.address || "") });
  else if (s.error) text = t("connect.coreError", { error: s.error });
  plainState($("core-status"), text);
  setOff($("core-start"), !!s.running);
  setOff($("core-stop"), !s.running);
}

async function coreDo(btn, fn) {
  try {
    const st = await whileBusy(btn, fn);
    if (st) renderCore(st);
  } catch (e) {
    renderCore({ running: false, error: e.message });
  }
}

// initCore shows the card of the server on the phone where the app has
// it built in.
async function initCore() {
  const core = conn.bridge.core;
  if (!core || typeof core.status !== "function") return;
  $("core-card").classList.remove("hidden");
  $("core-start").addEventListener("click", (ev) => coreDo(ev.currentTarget, () => core.start()));
  $("core-stop").addEventListener("click", (ev) => coreDo(ev.currentTarget, () => core.stop()));
  try {
    renderCore(await core.status());
  } catch (e) {
    renderCore({ running: false, error: e.message });
  }
}

// unreachableFromAddress takes the fragment #unreachable=<id> from the
// page's address, with which the app loads the page where that server's
// page failed to load (contract version 7; AP MobileApp, D108-A), and gives
// the id where it is the list's, else null.
function unreachableFromAddress() {
  const m = UNREACHABLE_HASH.exec(location.hash);
  if (!m) return null;
  history.replaceState(history.state, "", location.pathname + location.search);
  return serverById(m[1]) ? m[1] : null;
}

// sayUnreachable says in a message, once the probe at the page's start or
// after a refused open has run, and a newer one that replaced it (probed),
// that the server id whose
// page failed to load, or was not reached, does not answer, with
// the probe's reason, or that another server answers there, as a tap's
// failed probe does (openServer, sayDown), the message
// tied to the server, so that a probe that finds it takes it back;
// nothing where it answers now.
async function sayUnreachable(id) {
  await probed(id);
  const s = serverById(id);
  const q = conn.probes[id] || {};
  if (!s || q.state === "lan" || q.state === "remote") return;
  sayDown(s, q);
}

// openFromAddress opens the settings of the server the page's address
// names, #settings=<id>, as the app loads it from that server's ☰ (AP
// MobileApp, D73-A), and takes the fragment from the address; an id that
// is none of the list's opens nothing.
function openFromAddress() {
  const m = SETTINGS_HASH.exec(location.hash);
  if (!m) return;
  history.replaceState(null, "", location.pathname + location.search);
  if (!serverById(m[1])) return;
  toggleSettings(m[1]);
  if (conn.panel) conn.panel.scrollIntoView({ block: "nearest" });
}

// --- start ----------------------------------------------------------------

// onBridgeEvent takes the app's events; an unknown type is ignored. The
// list pulled down (refresh, contract version 7) checks every server again
// as ↻ does, ↻ turning meanwhile.
function onBridgeEvent(ev) {
  const d = (ev && ev.detail) || {};
  if (d.type === "found") onFound(d.service);
  else if (d.type === "network") probeAll();
  else if (d.type === "refresh") whileBusy($("probe-btn"), probeAll);
  else if (d.type === "core") renderCore(d.status);
  else if (d.type === "back") onBack();
  // one before the list is read waits for init's own takeLinks: a saved node would not be known
  else if (d.type === "link" && conn.listed) takeLinks();
}

async function init() {
  try {
    await setLanguage("auto");
  } catch (e) {
    // the texts stay those of the markup, in English
  }
  applyI18n(document);
  conn.bridge = theBridge();
  if (!conn.bridge) {
    $("no-bridge").classList.remove("hidden");
    return;
  }
  $("servers").classList.remove("hidden");
  initPages();
  window.addEventListener("massimo", onBridgeEvent);
  $("add-form").addEventListener("submit", (ev) => {
    ev.preventDefault();
    addAddress();
  });
  $("add-address").addEventListener("input", warnPlain);
  $("probe-btn").addEventListener("click", (ev) => whileBusy(ev.currentTarget, probeAll));
  $("search-btn").addEventListener("click", search);
  initMenu();
  initBack();
  initFingerprintSheet();
  initVersion();
  await loadServers();
  renderServers();
  openFromAddress();
  const down = unreachableFromAddress();
  probeAll().then(() => down && sayUnreachable(down));
  // at the start for the saved servers too: a LAN address that changed,
  // and the names discovery hears (onFound)
  search();
  initApp();
  initCore();
  conn.listed = true;
  takeLinks();
}

document.addEventListener("DOMContentLoaded", init);
