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

test('intentLink: the data stays as it is, and nothing else gets in', () => {
  const link = add.intentLink(good);
  assert.equal(link, `intent://add?${good}#Intent;scheme=massimo;package=ch.metaworx.massimo;end`);
  assert.equal(add.PACKAGE, 'ch.metaworx.massimo');
  const odd = add.intentLink('v=1&n=a;b#c d"eä\u{1F3E0}');
  assert.equal(odd, 'intent://add?v=1&n=a%3Bb%23c%20d%22e%C3%A4%F0%9F%8F%A0#Intent;scheme=massimo;package=ch.metaworx.massimo;end');
});
