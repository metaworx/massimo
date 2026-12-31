// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo app's bridge, window.massimo (docs/app.md, contract
// version 13), on iOS. The shell injects this script at the document's
// start of every main frame, since a WKUserScript has no filter by origin,
// and calls it with its own origin, the opened server's ("" for none) and
// the contract's version: the script defines window.massimo in the connect
// page and in that server's page, and nowhere else. A call goes as a message
// to the shell's handler, which checks the frame's origin again and replies
// with {result} or {error, code, params}; an error rejects with an Error
// whose message the page shows. It is Android's res/raw/bridge.js, call for
// call, but for exit, backOpen and core, which an iPhone's app cannot serve
// or does not yet, and which the page tests for.
(function (connectOrigin, serverOrigin, version) {
  "use strict";
  let kind = "";
  if (location.origin === connectOrigin) kind = "connect";
  else if (serverOrigin && location.origin === serverOrigin) kind = "server";
  if (!kind || window.massimo) return;

  // refusal is the Error of a failed call: the words the page shows, and the
  // code and the params of a refusal that has them.
  function refusal(m) {
    const e = new Error(m.error);
    if (typeof m.code === "string" && m.code) {
      e.code = m.code;
      e.params = m.params && typeof m.params === "object" ? m.params : {};
    }
    return e;
  }

  function call(name, ...args) {
    return new Promise((resolve, reject) => {
      const handlers = window.webkit && window.webkit.messageHandlers;
      if (!handlers || !handlers.massimo) {
        reject(new Error("The app's channel is missing."));
        return;
      }
      handlers.massimo.postMessage(JSON.stringify({ call: name, args })).then((data) => {
        let m;
        try {
          m = JSON.parse(data);
        } catch (e) {
          reject(e);
          return;
        }
        if (typeof m.error === "string") reject(refusal(m));
        else resolve(m.result === undefined ? null : m.result);
      }, reject);
    });
  }

  const api = { version };
  if (kind === "connect") {
    api.servers = () => call("servers");
    api.save = (server) => call("save", server);
    api.remove = (id, url) => call("remove", id, url || "");
    api.discover = (ms) => call("discover", ms);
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
    api.keep = (id, url, proof) => call("keep", id, url, proof || "");
    api.proofStart = (id, url, user, ke1) => call("proofStart", id, url, user, ke1);
    api.proofFinish = (id, url, login, ke3) => call("proofFinish", id, url, login, ke3);
    api.proofSecond = (id, url, pending, code) => call("proofSecond", id, url, pending, code);
    api.secondFactor = (id, url) => call("secondFactor", id, url);
    api.oneTimeCode = (id, url, code, factorCode) => call("oneTimeCode", id, url, code, factorCode || "");
    api.takeNode = (id, node) => call("takeNode", id, node);
    api.readLink = (text) => call("readLink", String(text));
    api.followLink = (text) => call("followLink", String(text));
    api.takeLink = () => call("takeLink");
    api.appLink = (id, url) => call("appLink", id, url);
    api.remoteOffer = (id, url) => call("remoteOffer", id, url);
    api.linkKey = (url, node, ca) => call("linkKey", String(url), String(node), String(ca));
    api.signInStart = (url, user, ke1, node, ca) => call("signInStart", String(url), String(user), String(ke1), node || "", ca || "");
    api.signInFinish = (handle, ke3, name, addresses) => call("signInFinish", String(handle), String(ke3), name || "", addresses || []);
    api.signInDrop = (handle) => call("signInDrop", String(handle));
    api.signInSecond = (id, url, pending, code) => call("signInSecond", id, url, pending, code);
    api.remoteAnswer = (id, address, yes, url) => call("remoteAnswer", id, address, yes === true, url === undefined ? "" : url);
  } else {
    api.token = () => call("token");
    api.setToken = (t) => call("setToken", t === undefined ? null : t);
    api.login = Object.freeze({
      status: () => call("login.status"),
      keep: (trade) => call("login.keep", trade === true),
      fingerprint: () => call("login.fingerprint"),
      off: () => call("login.off"),
    });
    api.proof = (resync) => call("proof", resync === true);
    api.connect = () => call("connect");
    api.openServerSettings = () => call("openServerSettings");
    api.openAppSettings = () => call("openAppSettings");
    api.codeTaken = (code) => call("codeTaken", String(code));
    api.codeWasTaken = (code) => call("codeWasTaken", String(code));
  }
  Object.defineProperty(window, "massimo", { value: Object.freeze(api), enumerable: true });
})
