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
