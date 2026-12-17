// SPDX-License-Identifier: AGPL-3.0-or-later
// The script of the page that adds a server to the Android app (add.html;
// AP ServerTrust, Block 10; docs/api-v1.md, "The link"). It reads the link's
// data from the fragment of the address, which no browser sends to the host,
// in this page alone, and sends it nowhere: it makes no request, stores
// nothing and navigates nowhere. The data comes from anyone, so every part
// of it is shown as text, never as markup, and the page's policy
// (add.html) refuses every request but its own script and style.
'use strict';

(function (root) {
  const MAX_LINK = 4096;
  const MAX_ADDRESSES = 16;
  const MAX_ADDRESS = 200;
  const MAX_NAME = 80;
  // the form this page reads, the link's v; the app reads the same one (Link.kt)
  const VERSION = 1;
  // the release's package, which an intent link names so that no other app takes it
  const PACKAGE = 'ch.metaworx.massimo';
  const nodes = /^[A-Za-z0-9._-]{1,64}$/;
  const hashes = /^[A-Za-z0-9_-]{43}$/;
  // control and format characters, and the letters that draw nothing
  // (the Hangul fillers and the empty Braille pattern), as the app drops them
  const hidden = /[\p{Cc}\p{Cf}ᅟᅠ⠀ㅤﾠ]/gu;

  // decode takes the percent escapes of a value, a + being itself; null for
  // a malformed one
  function decode(s) {
    try {
      return decodeURIComponent(s.replace(/\+/g, '%2B'));
    } catch (e) {
      return null;
    }
  }

  // shown is a name as the page shows it: nothing that hides or reorders
  // text, at most MAX_NAME characters
  function shown(s) {
    return Array.from(s.replace(hidden, '')).slice(0, MAX_NAME).join('').trim();
  }

  // address is value if the app may save it: over https, printable ASCII
  // alone, not too long; null for any other
  function address(value) {
    if (value.length > MAX_ADDRESS || !value.startsWith('https://') || !/^[!-~]+$/.test(value)) {
      return null;
    }
    return value;
  }

  // read is what a fragment (without its #) says, by its form alone:
  //   {state: 'ok', name, addresses} a server's data
  //   {state: 'none'} no data, {state: 'newer'} a form above VERSION,
  //   {state: 'bad'} data that is no server's
  function read(fragment) {
    if (typeof fragment !== 'string' || fragment === '') {
      return { state: 'none' };
    }
    if (fragment.length > MAX_LINK) {
      return { state: 'bad' };
    }
    const pairs = fragment
      .split('&')
      .filter((p) => p !== '')
      .map((p) => {
        const i = p.indexOf('=');
        return i < 0 ? [p, ''] : [p.slice(0, i), p.slice(i + 1)];
      });
    const v = pairs.find((p) => p[0] === 'v');
    if (!v || !/^[0-9]+$/.test(v[1])) {
      return { state: 'bad' };
    }
    if (Number(v[1]) > VERSION) {
      return { state: 'newer' };
    }
    if (Number(v[1]) !== VERSION) {
      return { state: 'bad' };
    }
    let node = '';
    let name = '';
    const addresses = [];
    for (const [key, raw] of pairs) {
      const value = decode(raw);
      if (value === null) {
        return { state: 'bad' };
      }
      if (key === 'n' && node === '') {
        node = value;
      } else if (key === 'ca' && !hashes.test(value)) {
        return { state: 'bad' };
      } else if (key === 'name' && name === '') {
        name = shown(value);
      } else if (key === 'a' && addresses.length < MAX_ADDRESSES) {
        const a = address(value);
        if (a !== null && !addresses.includes(a)) {
          addresses.push(a);
        }
      }
    }
    if (!nodes.test(node) || addresses.length === 0) {
      return { state: 'bad' };
    }
    return { state: 'ok', name, addresses };
  }

  // intentLink is the button's link: the data of the fragment as the query
  // of a massimo: address (the app reads the same data from it), for the
  // app of PACKAGE alone. Every character outside the unreserved ones and
  // those the data's own form uses is escaped, so that nothing of a link
  // can end the data or add a setting of the intent's own (# and ;).
  function intentLink(fragment) {
    let query = '';
    for (const ch of fragment) {
      if (/[A-Za-z0-9._~:/&=%+-]/.test(ch)) {
        query += ch;
      } else {
        for (const b of new TextEncoder().encode(ch)) {
          query += '%' + b.toString(16).toUpperCase().padStart(2, '0');
        }
      }
    }
    return 'intent://add?' + query + '#Intent;scheme=massimo;package=' + PACKAGE + ';end';
  }

  // show puts what a fragment says into the page. Everything of the data
  // goes in as text (textContent, value) or as the href of the one button.
  function show(doc, fragment, href, android) {
    const el = (id) => doc.getElementById(id);
    const data = read(fragment);
    if (data.state !== 'ok') {
      el('problem').hidden = false;
      el('problem-' + data.state).hidden = false;
      el('problem-' + data.state + '-de').hidden = false;
      return data;
    }
    el('server').hidden = false;
    el('name').textContent = data.name;
    el('name').hidden = data.name === '';
    const list = el('addresses');
    for (const a of data.addresses) {
      const li = doc.createElement('li');
      li.textContent = a;
      list.appendChild(li);
    }
    el('link').value = href;
    if (android) {
      el('open').setAttribute('href', intentLink(fragment));
      el('open-line').hidden = false;
    } else {
      el('not-android').hidden = false;
      el('not-android-de').hidden = false;
    }
    return data;
  }

  // start is the page's one run: the language, then the data of the address
  function start(win) {
    const doc = win.document;
    doc.documentElement.classList.add('js');
    const lang = (win.navigator.languages && win.navigator.languages[0]) || win.navigator.language || '';
    if (/^de\b/i.test(lang)) {
      doc.documentElement.classList.add('de');
    }
    const fragment = win.location.hash.replace(/^#/, '');
    show(doc, fragment, win.location.href, /Android/i.test(win.navigator.userAgent || ''));
  }

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = { read, intentLink, show, start, VERSION, PACKAGE };
  } else {
    start(root);
  }
})(typeof window !== 'undefined' ? window : globalThis);
