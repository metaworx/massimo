// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo app's bridge, window.massimo (docs/app.md, contract
// version 14). The Android shell injects this script at the document's
// start into the connect page and into the page of the server it opened,
// and calls it with the page's kind, "connect" or "server", and whether the app
// can have the server on the phone, the add-on "Massimo Server" (the connect
// page's core, which is not defined where it cannot). The calls go as messages over the
// channel the shell adds, window.massimoChannel, which answers each one;
// the shell checks every message's origin, so this script only gives the
// calls their shape: each returns a Promise, an error rejects with an
// Error whose message the page shows, with the code and the params of the
// server's refusal where the shell passes one on (within version 7, AP
// MobileApp D162-A), and an event the shell sends is a "massimo"
// CustomEvent on window.
(function (kind, hasCore) {
  "use strict";
  if (window.massimo) return;
  let channel = null;
  let seq = 0;
  const pending = new Map();

  function onMessage(ev) {
    let m;
    try {
      m = JSON.parse(ev.data);
    } catch (e) {
      return;
    }
    if (m.event) {
      window.dispatchEvent(new CustomEvent("massimo", { detail: m.event }));
      return;
    }
    const p = pending.get(m.id);
    if (!p) return;
    pending.delete(m.id);
    if (typeof m.error === "string") p.reject(refusal(m));
    else p.resolve(m.result === undefined ? null : m.result);
  }

  // refusal is the Error of a failed call: the words the page shows, and
  // the code and the params of a refusal of the server's the shell passed
  // on, which the page reads (password_needed, login_wrong; D162-A).
  function refusal(m) {
    const e = new Error(m.error);
    if (typeof m.code === "string" && m.code) {
      e.code = m.code;
      e.params = m.params && typeof m.params === "object" ? m.params : {};
    }
    return e;
  }

  // open finds the channel, which the shell adds beside this script, and
  // says hello, so that the shell can send events before the first call.
  function open() {
    if (channel) return channel;
    const c = window.massimoChannel;
    if (!c) throw new Error("The app's channel is missing.");
    channel = c;
    channel.addEventListener("message", onMessage);
    channel.postMessage(JSON.stringify({ id: 0, call: "hello", args: [] }));
    return channel;
  }

  function call(name, ...args) {
    return new Promise((resolve, reject) => {
      seq += 1;
      pending.set(seq, { resolve, reject });
      try {
        open().postMessage(JSON.stringify({ id: seq, call: name, args }));
      } catch (e) {
        pending.delete(seq);
        reject(e);
      }
    });
  }

  const api = { version: 14 };
  if (kind === "connect") {
    api.servers = () => call("servers");
    api.save = (server) => call("save", server);
    api.remove = (id, url) => call("remove", id, url || "");
    api.discover = (ms) => call("discover", ms);
    // id: a saved server's, whose own pin the app then takes, its CA among it (version 11)
    api.probe = (urls, fp, id) => call("probe", urls, fp || "", id || "");
    api.trust = (id, fp, added) => call("trust", id, fp, !!added);
    api.open = (id, url, opts) => call("open", id, url, opts || null);
    api.forget = (id, url) => call("forget", id, url || "");
    api.forgetAll = () => call("forgetAll");
    api.session = (id, url) => call("session", id, url || "");
    api.signOut = (id, url) => call("signOut", id, url || "");
    api.signOutAll = () => call("signOutAll");
    api.settings = () => call("settings");
    api.saveSettings = (s) => call("saveSettings", s || {});
    api.about = () => call("about");
    // answered once the app is in front, false where it is not in time, within version 14
    api.front = () => call("front");
    api.exit = () => call("exit");
    // keep's proof, and proofStart and proofFinish, the two messages of a
    // proof of the password the page makes by OPAQUE, within version 7 on
    // 0.18 and 9 on 0.19: the page and the shell ship together (AP MobileApp,
    // D162-A)
    api.keep = (id, url, proof) => call("keep", id, url, proof || "");
    api.proofStart = (id, url, user, ke1) => call("proofStart", id, url, user, ke1);
    api.proofFinish = (id, url, login, ke3) => call("proofFinish", id, url, login, ke3);
    // the code of the second factor a proof's pending step asks for, whether the held session's user has a factor, and the one-time
    // code of a user without a password: the dialog's calls (AP AppPages v1.1, Block 5), within version 10
    api.proofSecond = (id, url, pending, code) => call("proofSecond", id, url, pending, code);
    api.secondFactor = (id, url) => call("secondFactor", id, url);
    api.oneTimeCode = (id, url, code, factorCode) => call("oneTimeCode", id, url, code, factorCode || "");
    // the take-on of the server that answers at the server's addresses with another node, the server as saved (version 9)
    api.takeNode = (id, node) => call("takeNode", id, node);
    // whether anything on the page is open that Back closes: the app's back callback is on while it is, and sends the event
    // back (version 10)
    api.backOpen = (open) => call("backOpen", open === true);
    // the link that adds a server: a text read as one, an https address followed to one, and an intent's (version 12; an
    // invitation's invite and user with it, version 14)
    api.readLink = (text) => call("readLink", String(text));
    api.followLink = (text) => call("followLink", String(text));
    api.takeLink = () => call("takeLink");
    // the link that adds this server to another phone, with its code, asked of the server with the session held (version 12)
    api.appLink = (id, url) => call("appLink", id, url);
    // the public address of a server added from the LAN, offered once signed in, and the user's answer (within version 12, D57-B)
    api.remoteOffer = (id, url) => call("remoteOffer", id, url);
    // whether the signed answer at a link's address carries the CA key the link names (within version 12, AP ServerTrust)
    api.linkKey = (url, node, ca) => call("linkKey", String(url), String(node), String(ca));
    // the sign-in at a server not trusted yet, by which the password confirms its CA (version 13, AP AppPages)
    api.signInStart = (url, user, ke1, node, ca) => call("signInStart", String(url), String(user), String(ke1), node || "", ca || "");
    api.signInFinish = (handle, ke3, name, addresses) => call("signInFinish", String(handle), String(ke3), name || "", addresses || []);
    api.signInDrop = (handle) => call("signInDrop", String(handle));
    api.signInSecond = (id, url, pending, code) => call("signInSecond", id, url, pending, code);
    api.remoteAnswer = (id, address, yes, url) => call("remoteAnswer", id, address, yes === true, url === undefined ? "" : url);
    // the server on the phone, in the add-on "Massimo Server" (within version 13, AP MobileApp v2.0, Block 7): the mode, the two switches and
    // the status, each answering the status; the shell checks what each is given, so that a mode that is none or a switch that
    // is no boolean is refused as it is. users answers the names of the server's users, createOwner and setPassword the core's
    // answer (refused, or the one-time code of a second factor turned off): a password goes to the add-on and nowhere else.
    // setMaintenance switches the server's maintenance mode and answers it, {on, since}
    // deleteData removes the phone server's data, the server off, and the app forgets its entry of that server; it answers the status
    // install opens the page to get the add-on from, setup the add-on's own screen for what the mode Always lacks; both
    // answer null
    if (hasCore === true) {
      api.core = Object.freeze({
        status: () => call("core.status"),
        setMode: (mode) => call("core.setMode", mode),
        setLan: (on) => call("core.setLan", on),
        setBoot: (on) => call("core.setBoot", on),
        users: () => call("core.users"),
        createOwner: (name, password) => call("core.createOwner", name, password),
        setPassword: (name, password, secondFactorOff) => call("core.setPassword", name, password, secondFactorOff),
        setMaintenance: (on) => call("core.setMaintenance", on),
        deleteData: () => call("core.deleteData"),
        install: () => call("core.install"),
        setup: () => call("core.setup"),
      });
    }
  } else {
    api.token = () => call("token");
    api.setToken = (t) => call("setToken", t === undefined ? null : t);
    api.login = Object.freeze({
      status: () => call("login.status"),
      // trade true: a login kept bound answers the session made from its key, for the page's setToken (within version 9, D165-A)
      keep: (trade) => call("login.keep", trade === true),
      fingerprint: () => call("login.fingerprint"),
      off: () => call("login.off"),
    });
    // the phone's signature of a bound login: {w, s, off} (the window, its signature, the server's clock less the phone's
    // in ms), null where the login is not bound; resync true is the page's clock_off: the app learns the server's clock
    // again itself, never from the page
    api.proof = (resync) => call("proof", resync === true);
    api.connect = () => call("connect");
    api.openServerSettings = () => call("openServerSettings");
    api.openAppSettings = () => call("openAppSettings");
    // the TOTP codes this server took from this phone, kept by the app in memory for 90 s (version 12): codeTaken(code) after a
    // request the server took, codeWasTaken(code) after a refusal 2fa_wrong, which answers true for a code taken a moment ago
    api.codeTaken = (code) => call("codeTaken", String(code));
    api.codeWasTaken = (code) => call("codeWasTaken", String(code));
  }
  Object.defineProperty(window, "massimo", { value: Object.freeze(api), enumerable: true });

  try {
    open();
  } catch (e) {
    document.addEventListener("DOMContentLoaded", () => {
      try {
        open();
      } catch (e2) {
        // the first call reports it
      }
    });
  }
})
