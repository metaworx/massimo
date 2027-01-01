// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the browser check: at the page's load, tests for what
// the page needs of a browser, and shows the warning of the skeleton
// (#browser-warning) where some of it is missing, without blocking the
// page. It is a file of its own, loaded in <head> by both pages ahead of
// every other script but the probe, and it is old JavaScript (ES5, held to
// it by TestUIBrowserCheck), since a browser too old for the page cannot
// run the rest of it. What it needs is asked for by its presence, not by a
// list of browser versions, and only what breaks the page counts; a lack
// that only looks different raises no warning.
//
// - Syntax is read from the flag browser-probe.js sets when the browser
//   could parse it: the page's Content-Security-Policy refuses eval, which
//   would ask here.
// - The warning's texts are the skeleton's, in English, with data-i18n,
//   which i18n.js and the page's start translate. What will not work
//   without a need is a list item of #browser-effects, hidden, its
//   data-need the needs that share it; the items of what is missing are
//   shown. A need added here gets an item in index.html and connect.html.
//   The page's start may never come, or stop on the way: i18n.js reads its
//   texts with fetch and Promise and cuts them with
//   String.prototype.matchAll, what calls it at the page's start is the
//   parts' bundle (the connect page) or waits for it (the page at /), and a
//   browser that lacks one need or another cannot run either to its end.
//   So, wherever something is missing, the check reads the language's table
//   itself with XMLHttpRequest, the language chosen as the page chooses it,
//   and writes the warning's texts as text. A request that fails leaves the
//   English.
//
// The one name it adds to the page is window.massimoBrowser, {missing},
// the names of what is missing, for the tests.
(function () {
  "use strict";

  var LANGUAGES = ["en", "de", "fr", "it", "nl", "pl"]; // LANGUAGE_NAMES of i18n.js
  var missing = [];
  var syntax = window.massimoSyntax === true;

  // need adds name to what is missing where there() gives nothing or throws.
  function need(name, there) {
    var ok = false;
    try {
      ok = !!there();
    } catch (e) {
      // asking failed: it is not there
    }
    if (!ok) missing.push(name);
  }

  // styles asks the style sheet's engine; without CSS.supports the browser
  // counts as lacking what is asked.
  function styles(query, value) {
    return window.CSS && window.CSS.supports && (value === undefined ? window.CSS.supports(query) : window.CSS.supports(query, value));
  }

  need("syntax", function () { return syntax; });
  need("Array.at", function () { return Array.prototype.at; });
  need("Promise.allSettled", function () { return window.Promise.allSettled; });
  need("String.matchAll", function () { return String.prototype.matchAll; });
  need("Object.fromEntries", function () { return Object.fromEntries; });
  need("fetch", function () { return window.fetch; });
  need("AbortController", function () { return window.AbortController; });
  need("EventSource", function () { return window.EventSource; });
  need("customElements", function () { return window.customElements; });
  need("ResizeObserver", function () { return window.ResizeObserver; });
  need("MutationObserver", function () { return window.MutationObserver; });
  need("queueMicrotask", function () { return window.queueMicrotask; });
  need("crypto.getRandomValues", function () { return window.crypto.getRandomValues; });
  need("TextEncoder", function () { return window.TextEncoder; });
  need("URLSearchParams", function () { return window.URLSearchParams; });
  need("dialog.showModal", function () { return window.HTMLDialogElement.prototype.showModal; });
  need("replaceChildren", function () { return window.Element.prototype.replaceChildren; });
  need("getAnimations", function () { return window.Element.prototype.getAnimations; });
  need("WebAssembly", function () { return window.WebAssembly; });
  // The page's Content-Security-Policy allows the password sign-in's
  // WebAssembly with 'wasm-unsafe-eval', which an older browser ignores:
  // building a module from its bytes, the empty one, then throws.
  // (WebAssembly.validate does not ask the policy, and compile answers
  // after the warning is written.)
  if (window.WebAssembly) {
    need("wasm-unsafe-eval", function () {
      return new window.WebAssembly.Module(new window.Uint8Array([0, 97, 115, 109, 1, 0, 0, 0]));
    });
  }
  need(":has()", function () { return styles("selector(:has(*))"); });
  need("dialog:modal", function () { return styles("selector(dialog:modal)"); });
  need("inset", function () { return styles("inset", "0"); });

  window.massimoBrowser = { missing: missing };
  if (!missing.length) return;

  function byId(id) {
    return document.getElementById(id);
  }

  // offered is the language of a code as the page offers it, or "".
  function offered(code) {
    var base = String(code).toLowerCase().split("-")[0];
    return LANGUAGES.indexOf(base) < 0 ? "" : base;
  }

  // stored is the setting of the language this device keeps, as app.js
  // readSetting reads it: the device's own (massimo.device), else the
  // user's (massimo.lang); "" or "auto" for the browser's.
  function stored() {
    try {
      var device = /"lang"\s*:\s*"([a-z]+)"/.exec(localStorage.getItem("massimo.device") || "");
      if (device && (device[1] === "auto" || offered(device[1]))) return device[1];
      return localStorage.getItem("massimo.lang") || "";
    } catch (e) {
      return ""; // storage blocked: the browser's
    }
  }

  // language is the page's: the connect page follows the browser alone
  // (src/connect/start.ts), the page at / the stored setting first
  // (app.js), then the first of the browser's languages the page offers.
  function language() {
    var set = /(^| )connect( |$)/.test(document.body.className) ? "" : stored();
    if (LANGUAGES.indexOf(set) >= 0) return set;
    var prefs = navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language || "en"];
    for (var i = 0; i < prefs.length; i++) {
      var lang = offered(prefs[i]);
      if (lang) return lang;
    }
    return "en";
  }

  // translate writes the texts of the language's table into the warning.
  function translate(frame) {
    var lang = language();
    if (lang === "en") return; // the skeleton's own
    var request = new XMLHttpRequest();
    request.onload = function () {
      var table;
      if (request.status !== 200) return;
      try {
        table = JSON.parse(request.responseText);
        var all = frame.getElementsByTagName("*");
        for (var i = 0; i < all.length; i++) {
          var key = all[i].getAttribute("data-i18n");
          if (key && typeof table[key] === "string") all[i].textContent = table[key];
        }
      } catch (e) {
        // not a table: the English stays
      }
    };
    request.open("GET", "ui/i18n/" + lang + ".json");
    request.send();
  }

  // effects shows the list items of what is missing; where the page does not
  // load, which the first item says, it shows that one alone.
  function effects(frame) {
    var items = frame.getElementsByTagName("li");
    for (var i = 0; i < items.length; i++) {
      var needs = items[i].getAttribute("data-need").split(" ");
      for (var j = 0; j < needs.length; j++) {
        if (missing.indexOf(needs[j]) >= 0) {
          items[i].removeAttribute("hidden");
          if (items[i].getAttribute("data-i18n") === "browser.effect.load") {
            return;
          }
          break;
        }
      }
    }
  }

  function warn() {
    try {
      var frame = byId("browser-warning");
      byId("browser-missing").textContent = missing.join(", ");
      byId("browser-close").addEventListener("click", function () {
        frame.setAttribute("hidden", ""); // until the next load
      });
      effects(frame);
      frame.removeAttribute("hidden");
      translate(frame);
    } catch (e) {
      // a warning that cannot be shown must not stop the page
    }
  }

  try {
    if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", warn);
    else warn();
  } catch (e) {
    // as above
  }
})();
