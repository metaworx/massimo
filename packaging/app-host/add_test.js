// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors
//
// The tests of add.js, run by apphost_test.go (node --test; a Go test skips
// where there is no node): what the page does with a link's data, which comes
// from anyone, and that it makes no request. The page is a fake of the DOM
// built from add.html's own ids and its hidden elements, and the script runs
// in a context that knows no network: each way to a request is a trap that
// records the call and throws.
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const dir = __dirname;
const source = fs.readFileSync(path.join(dir, 'add.js'), 'utf8');
const html = fs.readFileSync(path.join(dir, 'add.html'), 'utf8');
const add = require('./add.js');

const NODE = '01999999-0000-7000-8000-000000000001';
const CA = '47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU';
const LINK_HOST = 'https://app.massimo.metaworx.ch/add#';
const good = `v=1&n=${NODE}&ca=${CA}&a=https://heating.example.invalid/&a=https://192.0.2.7:62910/&name=massimo`;

// El is an element of the fake page: it keeps what the script sets, and an
// attempt to set markup fails the test.
class El {
  constructor(id, hidden) {
    this.id = id;
    this.hidden = hidden;
    this.children = [];
    this.attributes = {};
    this.textContent = '';
    this.value = '';
  }
  set innerHTML(v) {
    throw new Error('innerHTML set on ' + this.id);
  }
  set outerHTML(v) {
    throw new Error('outerHTML set on ' + this.id);
  }
  insertAdjacentHTML() {
    throw new Error('insertAdjacentHTML on ' + this.id);
  }
  setAttribute(k, v) {
    this.attributes[k] = String(v);
  }
  appendChild(c) {
    this.children.push(c);
    return c;
  }
}

// page makes the fake page and the context the script runs in, and returns
// what the test looks at.
function page({ hash = '#' + good, ua = 'Mozilla/5.0 (Linux; Android 15) Chrome/140', languages = ['en-US'], href } = {}) {
  const elements = {};
  for (const m of html.matchAll(/<[a-z0-9]+\b[^>]*\sid="([^"]+)"[^>]*>/g)) {
    elements[m[1]] = new El(m[1], /\shidden(\s|>|=)/.test(m[0]));
  }
  const calls = [];
  const trap = (name) =>
    function () {
      calls.push(name);
      throw new Error('the page called ' + name);
    };
  const classes = new Set();
  const document = {
    documentElement: { classList: { add: (c) => classes.add(c) } },
    getElementById: (id) => {
      assert.ok(elements[id], 'add.html has no element ' + id);
      return elements[id];
    },
    createElement: (tag) => new El('<' + tag + '>', false),
  };
  Object.defineProperty(document, 'cookie', { set: () => calls.push('cookie'), get: () => '' });
  const location = {
    hash,
    assign: trap('location.assign'),
    replace: trap('location.replace'),
  };
  const url = href || LINK_HOST + hash.replace(/^#/, '');
  Object.defineProperty(location, 'href', { get: () => url, set: () => calls.push('location.href') });
  const navigator = { userAgent: ua, languages, language: languages[0], sendBeacon: trap('sendBeacon') };
  const win = { document, location, navigator, open: trap('open') };
  const sandbox = {
    window: win,
    TextEncoder,
    URL,
    fetch: trap('fetch'),
    XMLHttpRequest: trap('XMLHttpRequest'),
    WebSocket: trap('WebSocket'),
    EventSource: trap('EventSource'),
    Image: trap('Image'),
    Worker: trap('Worker'),
    importScripts: trap('importScripts'),
    setTimeout: trap('setTimeout'),
    setInterval: trap('setInterval'),
  };
  for (const name of ['localStorage', 'sessionStorage', 'indexedDB', 'caches']) {
    Object.defineProperty(sandbox, name, { get: () => calls.push(name) });
  }
  vm.runInNewContext(source, vm.createContext(sandbox), { filename: 'add.js' });
  return { elements, calls, classes, win };
}

test('a good link is shown as text, and the button hands it to the release app', () => {
  const p = page();
  assert.equal(p.elements.server.hidden, false);
  assert.equal(p.elements.problem.hidden, true);
  assert.equal(p.elements.name.textContent, 'massimo');
  assert.deepEqual(
    p.elements.addresses.children.map((li) => li.textContent),
    ['https://heating.example.invalid/', 'https://192.0.2.7:62910/'],
  );
  assert.equal(p.elements.link.value, LINK_HOST + good);
  assert.equal(p.elements['open-line'].hidden, false);
  assert.equal(p.elements['not-android'].hidden, true);
  assert.equal(
    p.elements.open.attributes.href,
    `intent://add?${good}#Intent;scheme=massimo;package=ch.metaworx.massimo;end`,
  );
  assert.deepEqual(p.calls, []);
});

test('markup in the data is text, and no part of it reaches the intent', () => {
  const evil = '<img src=x onerror=alert(1)><script>alert(2)</script>#Intent;package=evil.app;S.browser_fallback_url=https://evil.example.invalid/;end';
  const hash = `#v=1&n=${NODE}&a=https://heating.example.invalid/&name=${encodeURIComponent(evil)}`;
  const p = page({ hash });
  assert.equal(p.elements.name.textContent, evil.slice(0, 80));
  const href = p.elements.open.attributes.href;
  // one # and the three ; of the intent's own settings: the data's are escaped
  assert.equal(href.split('#').length, 2);
  assert.equal(href.split(';').length, 4);
  assert.ok(href.endsWith('#Intent;scheme=massimo;package=ch.metaworx.massimo;end'));
  assert.ok(!/[<>"' ]/.test(href));
  assert.deepEqual(p.calls, []);
});

test('the page makes no request, stores nothing and goes nowhere', () => {
  for (const hash of ['#' + good, '', '#v=2', '#nonsense', '#v=1&n=x&a=http://a.example.invalid/']) {
    const p = page({ hash });
    assert.deepEqual(p.calls, [], 'for ' + hash);
  }
});

test('a phone that is not Android is told, and offered no button', () => {
  const p = page({ ua: 'Mozilla/5.0 (X11; Linux x86_64) Firefox/140' });
  assert.equal(p.elements['open-line'].hidden, true);
  assert.equal(p.elements.open.attributes.href, undefined);
  assert.equal(p.elements['not-android'].hidden, false);
  assert.equal(p.elements['not-android-de'].hidden, false);
  assert.equal(p.elements.link.value, LINK_HOST + good);
});

test('the language is the browser\'s first, English where it is not German', () => {
  assert.ok(page({ languages: ['de-CH', 'en'] }).classes.has('de'));
  assert.ok(!page({ languages: ['en-US', 'de'] }).classes.has('de'));
  assert.ok(page().classes.has('js'));
});

test('what is no link is told, in both languages', () => {
  for (const [hash, state] of [['', 'none'], ['#', 'none'], ['#x=1', 'bad'], ['#v=2&n=a', 'newer'], ['#v=1', 'bad']]) {
    const p = page({ hash });
    assert.equal(p.elements.server.hidden, true, hash);
    assert.equal(p.elements.problem.hidden, false, hash);
    for (const s of ['none', 'bad', 'newer']) {
      assert.equal(p.elements['problem-' + s].hidden, s !== state, hash + ' ' + s);
      assert.equal(p.elements['problem-' + s + '-de'].hidden, s !== state, hash + ' ' + s);
    }
  }
});

test('read: the states of a fragment', () => {
  const ok = add.read(good);
  assert.equal(ok.state, 'ok');
  assert.equal(ok.name, 'massimo');
  assert.equal(add.read('').state, 'none');
  assert.equal(add.read('v=2&n=a').state, 'newer');
  assert.equal(add.read('v=99999999999999999999').state, 'newer');
  for (const bad of [
    'n=' + NODE + '&a=https://h.example.invalid/',
    'v=abc&n=' + NODE + '&a=https://h.example.invalid/',
    'v=0&n=' + NODE + '&a=https://h.example.invalid/',
    'v=1&a=https://h.example.invalid/',
    'v=1&n=' + NODE,
    'v=1&n=a%20b&a=https://h.example.invalid/',
    'v=1&n=' + NODE + '&ca=short&a=https://h.example.invalid/',
    'v=1&n=' + NODE + '&a=https://h.example.invalid/&name=%E0%A4%A',
    'v=1&n=' + NODE + '&a=' + 'x'.repeat(5000),
  ]) {
    assert.equal(add.read(bad).state, 'bad', bad);
  }
});

test('read: only an https address of printable ASCII is shown', () => {
  const link = (a) => add.read('v=1&n=' + NODE + '&' + a.map((x) => 'a=' + encodeURIComponent(x)).join('&'));
  assert.equal(link(['http://h.example.invalid/']).state, 'bad');
  assert.equal(link(['javascript:alert(1)']).state, 'bad');
  assert.equal(link(['https://h.example.invalid/ x']).state, 'bad');
  assert.equal(link(['https://hä.example.invalid/']).state, 'bad');
  assert.equal(link(['https://' + 'h'.repeat(200)]).state, 'bad');
  assert.deepEqual(link(['http://a.example.invalid/', 'https://b.example.invalid/', 'https://b.example.invalid/']).addresses, ['https://b.example.invalid/']);
  const many = Array.from({ length: 30 }, (_, i) => `https://h${i}.example.invalid/`);
  assert.equal(link(many).addresses.length, 16);
});

test('read: a name that hides or reorders text is cleaned, and cut at 80 characters', () => {
  const name = (s) => add.read('v=1&n=' + NODE + '&a=https://h.example.invalid/&name=' + encodeURIComponent(s)).name;
  assert.equal(name('Hea‮ting​\u0007 ⠀ㅤroom'), 'Heating room');
  assert.equal(name('a'.repeat(100)), 'a'.repeat(80));
  assert.equal(name('\u{1F3E0}'.repeat(100)), '\u{1F3E0}'.repeat(80));
  assert.equal(name('  padded  '), 'padded');
  assert.equal(name('a+b'), 'a+b');
});

test('intentLink: the data shown, and nothing else gets in', () => {
  const link = add.intentLink(add.read(good));
  assert.equal(link, `intent://add?${good}#Intent;scheme=massimo;package=ch.metaworx.massimo;end`);
  assert.equal(add.PACKAGE, 'ch.metaworx.massimo');
  const name = 'a;b#c d"eä\u{1F3E0}&x=1';
  const odd = add.intentLink(add.read(`v=1&n=${NODE}&a=https://h.example.invalid/&name=${encodeURIComponent(name)}`));
  assert.equal(
    odd,
    `intent://add?v=1&n=${NODE}&a=https://h.example.invalid/&name=a%3Bb%23c%20d%22e%C3%A4%F0%9F%8F%A0%26x%3D1#Intent;scheme=massimo;package=ch.metaworx.massimo;end`,
  );
});

test('a key the page does not know, an otp among them, never reaches the intent', () => {
  const hash = `#${good}&otp=123456&x=1&otp=654321&a%5B%5D=https://evil.example.invalid/&massimo=1`;
  const href = page({ hash }).elements.open.attributes.href;
  assert.equal(href, `intent://add?${good}#Intent;scheme=massimo;package=ch.metaworx.massimo;end`);
  for (const word of ['otp', 'x=1', 'evil', '123456', 'massimo=1']) {
    assert.ok(!href.includes(word), word);
  }
  // a second n, ca or name is no part of it either, and the addresses are the shown ones
  const two = page({ hash: `#v=1&n=${NODE}&n=other&ca=${CA}&ca=${CA}&name=a&name=b&a=http://h.example.invalid/&a=https://h.example.invalid/` });
  assert.equal(
    two.elements.open.attributes.href,
    `intent://add?v=1&n=${NODE}&ca=${CA}&a=https://h.example.invalid/&name=a#Intent;scheme=massimo;package=ch.metaworx.massimo;end`,
  );
});

test('read: the phone\'s own addresses are dropped, as the app drops them', () => {
  const only = (a) => add.read(`v=1&n=${NODE}&a=${encodeURIComponent(a)}&a=https://ok.example.invalid/`).addresses;
  const ok = ['https://ok.example.invalid/'];
  for (const own of [
    'https://localhost/',
    'https://LOCALHOST:8443/',
    'https://localhost./',
    'https://x.localhost/',
    'https://ip6-localhost/',
    'https://127.0.0.1/',
    'https://127.1.2.3:62910/',
    'https://0.0.0.0/',
    'https://0.1.2.3/',
    'https://[::1]/',
    'https://[::]:8080/',
    'https://[0:0:0:0:0:0:0:1]/',
    'https://[::ffff:127.0.0.1]/',
    'https://[::ffff:7f00:1]/',
    'https://2130706433/',
    'https://0x7f.1/',
    'https://127.0.0.1.:1/',
    'https://1.2.3/',
    'https://h.example.invalid:0/',
    'https://h.example.invalid:70000/',
  ]) {
    assert.deepEqual(only(own), ok, own);
  }
  assert.equal(add.read(`v=1&n=${NODE}&a=https://localhost/`).state, 'bad');
  for (const fine of ['https://192.0.2.7:62910/', 'https://[2001:db8::7]/', 'https://localhost.example.invalid/', 'https://127.example.invalid/', 'https://h.example.invalid:8443/']) {
    assert.deepEqual(only(fine), [fine, ...ok], fine);
  }
});

test('read: a name keeps two combining marks on a character at most, and its spaces single', () => {
  const name = (s) => add.read('v=1&n=' + NODE + '&a=https://h.example.invalid/&name=' + encodeURIComponent(s)).name;
  assert.equal(name('é̂̃̄x'), 'é̂x');
  assert.equal(name('á̂̃ b́̂̃'), 'á̂ b́̂');
  assert.equal(name('a   b\t c'), 'a b c');
  assert.equal(name('x￾y'), 'xy');
});

// An invitation's link (AP Apartments v1.6, Block 16): a login name and a
// one-time code besides, which come from anyone.
const CODE = 'abcde-fgh23';
const invitation = `${good}&invite=${CODE}&user=anna`;
const LINK_PACKAGE = '#Intent;scheme=massimo;package=ch.metaworx.massimo;end';
// an invitation's data is in the intent's fragment, any other link's in its query
const INVITED = 'intent://add#';

test('an invitation is named, and handed to the app in the intent that names its package alone', () => {
  const p = page({ hash: '#' + invitation });
  for (const lang of ['en', 'de']) {
    assert.equal(p.elements['invited-' + lang].hidden, false, lang);
    assert.equal(p.elements['intro-' + lang].hidden, true, lang);
    assert.equal(p.elements['invited-name-' + lang].textContent, 'anna', lang);
  }
  const href = p.elements.open.attributes.href;
  assert.equal(href, `${INVITED}${good}&invite=${CODE}&user=anna${LINK_PACKAGE}`);
  // nothing in the query, which Android writes into the system's log, and no # but the data's and the intent's
  assert.ok(!href.includes('?'));
  assert.equal(href.split('#').length, 3);
  // every place the code goes: the pasted link (the page's own address), the two buttons; never a bare massimo: address
  for (const el of Object.values(p.elements)) {
    for (const v of [el.value, el.textContent, ...Object.values(el.attributes)]) {
      assert.ok(!v.startsWith('massimo:'), el.id + ' ' + v);
      if (el.id !== 'link' && el.id !== 'open' && el.id !== 'browser-open') {
        assert.ok(!v.includes(CODE), el.id + ' shows the code');
      }
    }
  }
  assert.deepEqual(p.calls, []);
});

test('an invitation\'s name is escaped in the intent and in the browser\'s address, and a bare one says no code', () => {
  const user = "a.b+c@example.invalid'x";
  const p = page({ hash: `#${good}&invite=&user=${encodeURIComponent(user)}` });
  assert.equal(p.elements['invited-name-en'].textContent, user);
  assert.equal(
    p.elements.open.attributes.href,
    `${INVITED}${good}&invite=&user=a.b%2Bc%40example.invalid%27x${LINK_PACKAGE}`,
  );
  assert.equal(p.elements['browser-open'].attributes.href, "https://heating.example.invalid/#invite=&user=a.b%2Bc%40example.invalid'x");
});

test('Open in the browser goes to the first public address, on an iPhone too', () => {
  const hash = `#v=1&n=${NODE}&a=https://192.0.2.7:62910/&a=https://massimo-00000001.local:62910/&a=https://heating.example.invalid/&invite=${CODE}&user=anna`;
  // 192.0.2.7 is a documentation address, public by the rule
  for (const ua of ['Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X)', undefined]) {
    const p = page(ua ? { hash, ua } : { hash });
    assert.equal(p.elements.browser.hidden, false);
    assert.equal(p.elements['browser-open'].attributes.href, `https://192.0.2.7:62910/#invite=${CODE}&user=anna`);
    assert.equal(p.elements['browser-place'].hidden, true);
    assert.equal(p.elements['browser-host'].textContent, '192.0.2.7:62910');
    assert.equal(p.elements['browser-host-de'].textContent, '192.0.2.7:62910');
  }
  const named = page({ hash: `#v=1&n=${NODE}&a=https://10.0.0.7/&a=https://heating.example.invalid/&invite=${CODE}&user=anna` });
  assert.equal(named.elements['browser-open'].attributes.href, `https://heating.example.invalid/#invite=${CODE}&user=anna`);
});

test('with private addresses alone, the page says so and offers the first', () => {
  const hash = `#v=1&n=${NODE}&a=https://192.168.1.20:62910/&a=https://massimo-00000001.local:62910/&a=https://10.1.2.3/&a=https://172.20.0.1/&a=https://%5Bfd00::1%5D/&a=https://box/&invite=${CODE}&user=anna`;
  const p = page({ hash });
  assert.equal(p.elements['browser-open'].attributes.href, `https://192.168.1.20:62910/#invite=${CODE}&user=anna`);
  assert.equal(p.elements['browser-place'].hidden, false);
  assert.equal(p.elements['browser-place-de'].hidden, false);
});

test('an address with a user, a query or a fragment is no place to send a code to', () => {
  for (const a of ['https://u:p@evil.example.invalid/', 'https://h.example.invalid/?x=1', 'https://h.example.invalid/#x']) {
    const p = page({ hash: `#v=1&n=${NODE}&a=${encodeURIComponent(a)}&invite=${CODE}&user=anna` });
    assert.equal(p.elements.browser.hidden, true, a);
    assert.equal(p.elements['browser-open'].attributes.href, undefined, a);
  }
});

test('a link that is no invitation is the link of before', () => {
  const p = page();
  assert.equal(p.elements['invited-en'].hidden, true);
  assert.equal(p.elements['intro-en'].hidden, false);
  assert.equal(p.elements.browser.hidden, true);
  assert.equal(p.elements.open.attributes.href, `intent://add?${good}${LINK_PACKAGE}`);
});

test('a malformed code or name refuses the link, and is shown nowhere', () => {
  const bad = [
    'invite=ABCDE-FGH23&user=anna',
    'invite=abcdefgh23&user=anna',
    'invite=abcde-fgh231&user=anna',
    'invite=abcde-fgh23%20&user=anna',
    `invite=${CODE}`,
    `invite=${CODE}&user=`,
    `invite=${CODE}&user=Anna`,
    `invite=${CODE}&user=.anna`,
    `invite=${CODE}&user=a%20b`,
    `invite=${CODE}&user=%3Cimg%3E`,
    `invite=${CODE}&user=${'a'.repeat(255)}`,
    `invite=${CODE}&user=%zz`,
    'invite=nonsense&user=anna',
    'user=',
    'invite=',
  ];
  for (const extra of bad) {
    const p = page({ hash: `#${good}&${extra}` });
    assert.equal(p.elements.server.hidden, true, extra);
    assert.equal(p.elements['problem-bad'].hidden, false, extra);
    for (const el of Object.values(p.elements)) {
      assert.equal(el.textContent + el.value + Object.values(el.attributes).join(''), '', extra + ' ' + el.id);
    }
  }
  assert.equal(add.read(`${good}&invite=${CODE}&user=${'a'.repeat(254)}`).state, 'ok');
});

test('the first of two codes or names counts', () => {
  const data = add.read(`${good}&invite=${CODE}&user=anna&invite=zzzzz-zzzzz&user=eve`);
  assert.deepEqual([data.invite, data.user], [CODE, 'anna']);
});

test('v stays 1, and the server of an invitation\'s link is the one of the link without it', () => {
  const { invite, user, ...server } = add.read(invitation);
  const { invite: none, user: nobody, ...plain } = add.read(good);
  assert.deepEqual(server, plain);
  assert.deepEqual([invite, user, none, nobody], [CODE, 'anna', null, '']);
});

test('the home network\'s addresses, by the app\'s rule', () => {
  const place = (host) => {
    const p = page({ hash: `#v=1&n=${NODE}&a=${encodeURIComponent('https://' + host + '/')}&invite=${CODE}&user=anna` });
    return !p.elements['browser-place'].hidden;
  };
  for (const host of ['172.16.0.1', '172.31.255.1', '169.254.1.1', '[fe80::1]', '[febf::1]', '[fc00::1]']) {
    assert.equal(place(host), true, host);
  }
  for (const host of ['172.15.0.1', '172.32.0.1', '[fec0::1]', '[2001:db8::1]']) {
    assert.equal(place(host), false, host);
  }
});

test('the intent of an invitation has its data in the fragment, that of a plain link in the query', () => {
  assert.equal(add.intentLink(add.read(invitation)), `${INVITED}${invitation}${LINK_PACKAGE}`);
  assert.equal(add.intentLink(add.read(good)), `intent://add?${good}${LINK_PACKAGE}`);
});

test('a guest who signs in already: the name alone, handed on in the form it came', () => {
  const p = page({ hash: `#${good}&user=anna` });
  assert.equal(p.elements['invited-en'].hidden, false);
  assert.equal(p.elements['invited-name-de'].textContent, 'anna');
  assert.equal(p.elements.open.attributes.href, `${INVITED}${good}&user=anna${LINK_PACKAGE}`);
  assert.equal(p.elements['browser-open'].attributes.href, 'https://heating.example.invalid/#user=anna');
  assert.equal(add.read(`${good}&user=anna`).invite, null);
  assert.equal(add.read(`${good}&invite=&user=anna`).invite, '');
});
