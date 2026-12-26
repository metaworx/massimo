// SPDX-License-Identifier: AGPL-3.0-or-later
// The script of the page that adds a server to the Android app (add.html;
// AP ServerTrust, Block 10; docs/api-v1.md, "The link"). It reads the link's
// data from the fragment of the address, which no browser sends to the host,
// in this page alone, and sends it nowhere: it makes no request, stores
// nothing and navigates nowhere. The data comes from anyone, so every part
// of it is shown as text, never as markup, and the page's policy
// (add.html) refuses every request but its own script and style. An
// invitation's link holds a login name and a one-time code besides (AP
// Apartments v1.6, Block 16): the page hands the two to the app in the
// intent that names its package, and to the server's own page in the
// browser in the fragment of its address.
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
  // an invitation's two values, as the app reads them (Link.kt)
  const codes = /^[a-z2-7]{5}-[a-z2-7]{5}$/;
  const users = /^[a-z0-9][a-z0-9._@+'-]{0,253}$/;
  // letters and signs that draw nothing: the Hangul fillers and the empty
  // Braille pattern, as the app drops them (Link.kt)
  const blanks = new Set([0x115f, 0x1160, 0x2800, 0x3164, 0xffa0]);
  const MAX_MARKS = 2;
  const own = new Set(['localhost', 'localhost.localdomain', 'localhost6', 'localhost6.localdomain6', 'ip6-localhost', 'ip6-loopback']);
  const quad = /^((25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])$/;

  // decode takes the percent escapes of a value, a + being itself; null for
  // a malformed one
  function decode(s) {
    try {
      return decodeURIComponent(s.replace(/\+/g, '%2B'));
    } catch (e) {
      return null;
    }
  }

  // shown is a name as the page shows it, as the app does (Link.kt): no
  // control, format, surrogate, unassigned or private character and none
  // that draws nothing, no more than MAX_MARKS combining marks on a
  // character, its spaces single, and at most MAX_NAME characters
  function shown(value) {
    let kept = '';
    let n = 0;
    let marks = 0;
    for (const ch of value) {
      if (n >= MAX_NAME) {
        break;
      }
      if (/[\s\p{Z}]/u.test(ch)) {
        if (kept !== '' && !kept.endsWith(' ')) {
          kept += ' ';
        }
        marks = 0;
      } else {
        const hidden = blanks.has(ch.codePointAt(0)) || /[\p{Cc}\p{Cf}\p{Cs}\p{Cn}\p{Co}]/u.test(ch);
        const mark = /\p{M}/u.test(ch);
        if (hidden || (mark && marks === MAX_MARKS)) {
          continue;
        }
        kept += ch;
        marks = mark ? marks + 1 : 0;
      }
      n++;
    }
    return kept.trim();
  }

  // ipv6Itself is whether an IPv6 host is the phone's own: the loopback
  // address, the unspecified one, or either as an IPv4-mapped one; a host
  // that cannot be read counts, as in the app
  function ipv6Itself(h) {
    const halves = h.split('::');
    if (halves.length > 2) {
      return true;
    }
    const side = (t) => (t === '' ? [] : t.split(':'));
    const head = side(halves[0]);
    const tail = halves.length === 2 ? side(halves[1]) : [];
    const fill = halves.length === 2 ? 8 - head.length - tail.length : 0;
    const groups = head.concat(Array(Math.max(fill, 0)).fill('0'), tail);
    if (groups.length !== 8 || !groups.every((g) => /^[0-9a-f]{1,4}$/.test(g))) {
      return true;
    }
    const v = groups.map((g) => parseInt(g, 16));
    if (v.slice(0, 7).every((x) => x === 0) && (v[7] === 0 || v[7] === 1)) {
      return true;
    }
    return v.slice(0, 5).every((x) => x === 0) && v[5] === 0xffff && (v[6] >> 8 === 0 || v[6] >> 8 === 127);
  }

  // itself is whether a host is the phone's own: a loopback address, or the
  // unspecified one, which reaches it too. A name's last label starts with no
  // digit; a number is a dotted quad written in full. No name is resolved.
  function itself(host) {
    const h = host.toLowerCase().replace(/^\[/, '').replace(/\]$/, '').replace(/\.+$/, '');
    if (h.includes(':')) {
      return ipv6Itself(h);
    }
    const last = h.slice(h.lastIndexOf('.') + 1);
    if (!/^[0-9]/.test(last)) {
      return own.has(h) || h.endsWith('.localhost');
    }
    if (!quad.test(h)) {
      return true;
    }
    const first = Number(h.split('.')[0]);
    return first === 0 || first === 127;
  }

  // address is value if the app may save it: over https, printable ASCII
  // alone, not too long, at a port there is, and not the phone's own; null
  // for any other
  function address(value) {
    if (value.length > MAX_ADDRESS || !value.startsWith('https://') || !/^[!-~]+$/.test(value)) {
      return null;
    }
    let u;
    try {
      u = new URL(value);
    } catch (e) {
      return null;
    }
    if (u.hostname === '' || (u.port !== '' && !(Number(u.port) >= 1 && Number(u.port) <= 65535))) {
      return null;
    }
    // the host as written and as a browser reads it: a number such as 1.2.3
    // is no dotted quad written in full, and 2130706433 is 127.0.0.1
    const written = value.slice('https://'.length).replace(/[/?#].*$/, '').replace(/^.*@/, '').replace(/^(\[[^\]]*\]|[^:]*).*$/, '$1');
    return itself(written) || itself(u.hostname) ? null : value;
  }

  // isPrivate is whether a host is in the home network alone, by the app's
  // rule (ui/src/connect/addresses.ts): the private IPv4 ranges, loopback,
  // link-local, IPv6 unique local and link-local addresses, a .local name or
  // a name without a dot
  function isPrivate(host) {
    const h = host.toLowerCase().replace(/^\[|\]$/g, '').replace(/\.+$/, '');
    if (h === 'localhost' || h.endsWith('.local') || (!h.includes('.') && !h.includes(':'))) {
      return true;
    }
    const v4 = /^(\d+)\.(\d+)\.\d+\.\d+$/.exec(h);
    if (v4) {
      const a = Number(v4[1]);
      const b = Number(v4[2]);
      return a === 10 || a === 127 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) || (a === 169 && b === 254);
    }
    return h.includes(':') && (h === '::1' || /^f[cd]/.test(h) || /^fe[89ab]/.test(h));
  }

  // fragmentOf is an invitation's fragment as the server's page reads it,
  // and as the app's connect page writes it (ServerStore.opening)
  function fragmentOf(data) {
    const invite = data.invite === null ? '' : 'invite=' + encodeURIComponent(data.invite) + '&';
    return invite + 'user=' + encodeURIComponent(data.user);
  }

  // inBrowser is where "Open in the browser" goes for an invitation: the
  // first public address of the link, else the first of them all with
  // place, the sentence that it is reached at home only; null where no
  // address is a plain one, without a user, a query or a fragment of its own
  function inBrowser(data) {
    const plain = [];
    for (const a of data.addresses) {
      const u = new URL(a);
      if (u.username === '' && u.password === '' && !/[?#]/.test(a)) {
        plain.push(u);
      }
    }
    const open = plain.find((u) => !isPrivate(u.hostname));
    const u = open || plain[0];
    if (!u) {
      return null;
    }
    const path = u.pathname.endsWith('/') ? u.pathname : u.pathname + '/';
    return { href: u.origin + path + '#' + fragmentOf(data), host: u.host, place: !open };
  }

  // read is what a fragment (without its #) says, by its form alone:
  //   {state: 'ok', node, ca, name, addresses, invite, user} a server's data,
  //     ca '' for none, user '' for a link that is no invitation, invite the
  //     code, '' where it comes another way, null where the link has none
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
    let ca = '';
    let name = '';
    let invite = null;
    let user = null;
    const addresses = [];
    for (const [key, raw] of pairs) {
      const value = decode(raw);
      if (value === null) {
        return { state: 'bad' };
      }
      if (key === 'n' && node === '') {
        node = value;
      } else if (key === 'ca') {
        if (!hashes.test(value)) {
          return { state: 'bad' };
        }
        if (ca === '') {
          ca = value;
        }
      } else if (key === 'name' && name === '') {
        name = shown(value);
      } else if (key === 'a' && addresses.length < MAX_ADDRESSES) {
        const a = address(value);
        if (a !== null && !addresses.includes(a)) {
          addresses.push(a);
        }
      } else if (key === 'invite' && invite === null) {
        invite = value;
      } else if (key === 'user' && user === null) {
        user = value;
      }
    }
    if (!nodes.test(node) || addresses.length === 0) {
      return { state: 'bad' };
    }
    // either key makes the link an invitation, which needs a name; a value of
    // another form refuses the link whole, and is shown nowhere
    if (invite !== null || user !== null) {
      if (user === null || !users.test(user) || (invite !== null && invite !== '' && !codes.test(invite))) {
        return { state: 'bad' };
      }
    }
    return { state: 'ok', node, ca, name, addresses, invite, user: user || '' };
  }

  // escape is a value of the data as the intent's query holds it: every
  // character but the unreserved ones and the two a fragment takes as they
  // are, : and /, percent-encoded, so that nothing of a link can end its
  // value, the data or the intent's own settings (# and ;)
  function escape(value) {
    let out = '';
    for (const ch of value) {
      if (/[A-Za-z0-9._~:/-]/.test(ch)) {
        out += ch;
      } else {
        for (const b of new TextEncoder().encode(ch)) {
          out += '%' + b.toString(16).toUpperCase().padStart(2, '0');
        }
      }
    }
    return out;
  }

  // intentLink is the button's link, for what read returned as ok: the
  // keys the page knows, v, n, ca, a and name, and an invitation's invite
  // and user, with the values it read, as the query of a massimo: address
  // (the app reads the same data from it), for the app of PACKAGE alone, so
  // that no other app takes a one-time code: the page makes no massimo:
  // address without the package. A key it does not know, a later otp among
  // them, never travels over a scheme any app can declare.
  //
  // An invitation's data is in the fragment of that address in place of its
  // query: Android writes the address of an intent into the system's log,
  // the query with it and the fragment not, and the app reads either.
  function intentLink(data) {
    let query = 'v=' + VERSION + '&n=' + escape(data.node);
    if (data.ca !== '') {
      query += '&ca=' + escape(data.ca);
    }
    for (const a of data.addresses) {
      query += '&a=' + escape(a);
    }
    if (data.name !== '') {
      query += '&name=' + escape(data.name);
    }
    if (data.user !== '') {
      // in the form it came: no invite, an empty one or the code
      if (data.invite !== null) {
        query += '&invite=' + escape(data.invite);
      }
      query += '&user=' + escape(data.user);
    }
    const start = data.user === '' ? 'intent://add?' : 'intent://add#';
    return start + query + '#Intent;scheme=massimo;package=' + PACKAGE + ';end';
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
    if (data.user !== '') {
      // the invitation's words in place of those of a server's link
      for (const lang of ['en', 'de']) {
        el('intro-' + lang).hidden = true;
        el('invited-' + lang).hidden = false;
        el('invited-name-' + lang).textContent = data.user;
      }
      const web = inBrowser(data);
      if (web !== null) {
        el('browser').hidden = false;
        el('browser-open').setAttribute('href', web.href);
        el('browser-host').textContent = web.host;
        el('browser-host-de').textContent = web.host;
        el('browser-place').hidden = !web.place;
        el('browser-place-de').hidden = !web.place;
      }
    }
    el('link').value = href;
    if (android) {
      el('open').setAttribute('href', intentLink(data));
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
