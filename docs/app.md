# The apps

The apps for Android and iOS are the web UI in a thin native shell
(roadmap items 16 and 17).
The shell shows one page of the project's own, the connect page,
and then the page of the server the user chose, as a browser would.
What a page cannot do itself, the shell's adapter does: the list of servers,
discovery on the LAN, the probe of an address,
the pinned certificate of a self-signed server,
the session kept for a server and its check, the login by fingerprint,
the server opened at the app's start, the app's appearance, and, later,
the server running on the phone and push.
The page and the adapter talk through one object, `window.massimo`,
whose contract is this document.

## The connect page

`internal/server/ui/connect.html` with `connect.js`,
in the server's embed as every other file of the UI,
served at `/ui/connect.html`.
A browser sees it without the bridge and says so:
a line that the page is the app's, and a link to the web UI.

The shell loads its own copy, bundled from the same `ui/` sources,
never a second copy in git.
The copy keeps the server's layout:
the page at `<origin>/ui/connect.html` and the files beside it under `<origin>/ui/`,
so that `<base href="../">` makes every URL of the page resolve as the server's
page resolves its own (`ui/style.css`, `ui/i18n/de.json`).
The page carries its Content-Security-Policy in a `<meta>` element as well,
since the shell's copy is served without the server's header;
like the server's, it lets WebAssembly compile (`'wasm-unsafe-eval'`)
for the OPAQUE client (`ui/vendor/`, which the copy carries with its licences),
with which Store login makes a proof of the password (AP MobileApp, D162-A).

What the page shows, the cards at the page's full width,
up to the 1100 px of a server's page (AP MobileApp, D92-A):

- **the servers**, sorted by the name shown (the server's name,
  else its address) in the collation of the page's language,
  case and accents ignored and numbers by their value,
  "server 9" before "server 10", the order saved left as it is (D95-A),
  each with its name, its address where it is not the name,
  what the probe found (on the LAN, remote, not reachable,
  or a changed certificate), and, in green,
  the user the app is signed in as there (`session`); a tap opens the server,
  the app asking for the fingerprint first where a login is kept,
  as `open`'s rule says (below), a long press (or its ⚙) its settings;
  a server with a kept login has the sign-in icon on its row,
  the mirror of the sign-out icon, labelled "Sign in with password or key",
  which opens its sign-in card at once, without the prompt;
- **the list's ☰**, in the header at the logo's right,
  where a server's page has its ☰ (D90-A): first the app's version (`about`,
  version 7), Massimo's mark and the build's version with its copy icon,
  a tap on either copying it whole and closing ☰; after a rule **Add server…**;
  **Sign out of all**, where there is a server;
  **Forget all stored credentials**, where a server has a kept login,
  which asks first, in the card under the list,
  and turns every kept login off as **Turn off** does,
  its toast naming the servers that keep a key,
  left to revoke at the next sign-in or listed at the server alone;
  after a rule **App settings**, without "…" since it only opens a card (D96-A);
  and **Exit** (`exit`, version 7, Android),
  which ends the app as a swipe from the recent apps does:
  the sessions held in memory dropped,
  each one recorded as held ended by its revoke code at the next start's contact,
  nothing sent to a server, the app out of the recent apps (D91-A).
  Closed, it opens at ArrowDown and Alt+ArrowDown too,
  the focus on its first entry;
  the arrow keys move between its entries,
  and the version's copy text and icon are reached by Tab alone,
  as in a server's ☰ (docs/ui.md; AP ServerLimits, D16-A).
  The Servers card keeps ↻ alone; pulling the list down in the app,
  at its top, does what ↻ does (the event `refresh`, version 7);
- **add a server**, a card shown while the list is empty,
  or from the ☰ with × at its top right until a server is added:
  the servers discovery finds as they arrive,
  its search started as the card opens, or an address typed (`host`,
  `host:port` or a URL); the probe,
  then the fingerprint sheet for a self-signed certificate;
  the card takes the focus itself, not the address's field,
  so that a phone's keyboard stays closed until the field is touched;
- **the toast** at the page's foot, the web UI's (`showToast`),
  saying what an action came to: a server added, saved or removed,
  one that does not answer, a certificate not trusted, a failure in red;
  a newer outcome takes the place of the one shown,
  and a probe that finds a server takes back the toast saying it does not answer.
  An address typed that is not one is said under the field,
  and a server's open settings keep their own line;
- **a server's settings**, which take the focus themselves,
  not the name's field, for the keyboard's sake:
  a head with the server's name and a labelled ✕,
  which closes them as Back does,
  and three sections switched by a row of tabs in the look of the server's settings pages,
  their names alone, with the roles of a tab list (AP MobileApp, D111-A),
  all built as the settings open and hidden but the one shown,
  so that what is typed outlives a switch; Connection first:
  - **Connection**, the form: the name, the LAN and the remote address,
    **Open at start** (`start`: the app opens this server at its start,
    in place of the list, at an `https://` address alone, never a plain one;
    one server at most,
    the first added until the user chooses),
    "Notify me on this phone" (`push`,
    where the app has push), "Ask for the fingerprint" (`ask`:
    each time the app comes back, when the app starts, or only after a logout);
    Cancel and Save, off while the form holds what is kept,
    compared field by field at each input,
    Cancel giving the fields what is kept again (D94-A),
    its tab carrying the "changed here" disk while it differs;
    a field still holding what the settings opened with takes what is kept where
    it changed meanwhile (a name discovery heard, a LAN address found again),
    no change of the user's; and under them, after a rule,
    **Remove server** on a line of its own (F34),
    with a line saying what it does: the server leaves the list,
    and where it answers the phone is signed out there first,
    a kept login turned off first as **Turn off** does;
    its question says so and warns of a key left,
    its toast naming the keys still valid there;
    a Save and a removal close these settings when they are done,
    and not those of another server opened meanwhile;
    a Save, Remove, Sign out or Turn off that fails says so on its section's
    line (Connection's for Save and Remove, Login's for Sign out and Turn off)
    while the panel it was started from stays open,
    else in a toast naming the server,
    and so where that section is not the one shown,
    the user having switched to another tab meanwhile;
    a line of Login's goes once the same action,
    Sign out, Turn off or Store login, works for that server,
    a Sign out's too where Sign out of all works
    and a Turn off's where Forget all works,
    a Store login's too where a Sign out or Sign out of all works,
    since its "You are signed in" is then false,
    unless the line says something else by then;
  - **Login**, no form, each line acting at once:
    the session the app holds there with its user and **Sign out** (`session`),
    the login by fingerprint with the user's name and **Turn off** where one is
    kept (`login`),
    or **Store login** where the app holds a session there and keeps no login (`keep`,
    version 7):
    the key made with that session at the address the probe found and the
    fingerprint asked once, as a sign-in that keeps the login makes it,
    off while the server does not answer,
    where the phone has no strong biometric enrolled (`about`'s `can`) and at an
    address of plain HTTP, the private ranges included (no key is made there:
    AP ServerTrust, D27-A), its title saying to use an `https://` address,
    its toast saying the login is kept;
    where the server asks for the password first (`403 password_needed`),
    the page asks for it in the dialog a server's page asks in,
    makes its proof by OPAQUE (`proofStart`, `proofFinish`)
    and keeps again with it, once (`keep`'s `proof`; AP MobileApp, D162-A);
    Cancel, a sign-in through a provider, which the dialog cannot answer at once,
    and a server that asks again keep nothing,
    the line under it saying so in plain words;
    a Store login that fails says so on that line while these settings stay
    open with Login shown, else in a toast naming the server,
    as a failed Sign out does;
    a line for each key of the phone's still valid there, its id and user,
    with **Show in My profile**, which probes the server first,
    waiting for a newer probe that replaces its own,
    and opens the server's page at My profile with the key marked (`unrevoked`)
    only where it answers now,
    else says in the toast that it does not answer (D108-A),
    off while the probe finds the server at neither address,
    its title saying why (AP MobileApp, F33),
    and for each session left (`unended`); a line where there is none of these;
    its tab carries a dot, named for a screen reader,
    while a key or a session is left there;
  - **Certificate**, no form: the certificate of an HTTPS address in use,
    in place (`tpl-cert`), its address, subject, issuer or "self-signed", names,
    validity, SHA-256 fingerprint and since when it is trusted (`trusted_at`);
    until a probe has answered,
    that the certificate shows once the server answers;
    where the certificate changed, the one trusted and the new one;
    where the server does not answer, the fingerprint pinned and since when,
    or where none is, that the certificate shows once the server answers;
    over plain HTTP, that there is none.

  Back or ✕ while Connection differs from what is kept shows Connection and asks
  there once (D93-A, below);
  the other ways the settings close (another server's cog,
  a tap on a row) close them without asking;
- **App settings**, from the ☰, with ×: **Appearance**, as the phone,
  light or dark,
  for the list and for every server's page whose own appearance is "as the
  system" (`settings`),
  disabled until that call has answered or failed;
- **Back**
  (Android): a menu or a panel that opens (☰, a server's settings,
  the Add card from the ☰,
  App settings) pushes a history entry of the page's own, the address unchanged,
  from half a second after the page's load on,
  once the adapter has forgotten the pages before the list,
  which it does at the list's own load alone (`onPageFinished` after an `onPageStarted`),
  and once the user has touched the page (`navigator.userActivation`):
  an entry a page adds before that is one the WebView's Back passes over,
  as Chromium's history intervention marks it,
  so that a panel opened at the start by the app's handover has its entry at the
  first touch; the adapter's Back (`web.goBack()`,
  on while the WebView can go back) reaches the page as a `popstate`,
  which closes the open menu first, then the panel opened last,
  the fingerprint sheet before them, as its Cancel does;
  a server's settings whose Connection differs from what is kept show Connection
  and ask once, in place of its Cancel and Save, the focus on the question:
  **Discard**, or **Stay**, which pushes the entry again (D93-A);
  a menu or a panel closed by other means takes its entry back,
  so that with nothing open there is none, and Back leaves the app;
- **what a server's ☰ asked for**:
  the page loaded with `#settings=<id>` opens that server's settings at its
  start and takes the fragment from the address,
  an id not in the list opening nothing; with `#app-settings`,
  App settings (version 5, `openServerSettings` and `openAppSettings`);
  with `#unreachable=<id>`, where that server's page failed to load (version 7),
  the page probes that server at its start and says in the toast that it does not answer,
  with the probe's reason, as a tap's failed probe does,
  the toast tied to the server;
  the adapter loads it so at the bridge's handover alone:
  a page's own link or script to the page loads it without its fragment (Android
  `shouldOverrideUrlLoading`, `Origins.byPage`), a form posted there,
  which that hook does not see, is answered `405`,
  the app's own origin serving `GET` alone (`Origins.appServes`),
  and the page the WebView restores after a new appearance keeps `#app-settings`,
  as before;
- **"Run the server on this phone"**, a card with Start, Stop and the status,
  where the app has the server built in (`core`).

The texts are the web UI's, `connect.*` in `ui/i18n/<lang>.json`;
the language is the phone's, as `auto` is in a browser.

## The bridge, `window.massimo`

The adapter defines `window.massimo` before the page's own scripts run:
a script injected at the document's start (Android
`WebViewCompat.addDocumentStartJavaScript`,
iOS a `WKUserScript` at `atDocumentStart`),
over the adapter's message channel (Android `WebViewCompat.addWebMessageListener`,
iOS a `WKScriptMessageHandlerWithReply`).
How the script reaches the native side is the adapter's;
the page sees only what follows.

- **Every call returns a Promise.**
  A biometric prompt, a probe and a search take their time,
  and neither platform's channel answers synchronously.
  A failed call rejects with an `Error` whose message the page shows as it is.
  Where it passes a refusal of the server's on that the page answers,
  the `Error` carries the refusal's `code` and `params` beside it
  (`password_needed` of `keep`, `login_wrong` of `proofFinish`;
  within version 7, AP MobileApp, D162-A).
- **Values are JSON**:
  objects, arrays, strings, numbers, booleans and `null`.
- **`massimo.version`** is the contract's version, the number `7`.
  `refused` of `forget`, `forgetAll` and `remove`,
  and `refusedUnknown` of `remove`, came within version 7,
  with no new number (AP MobileApp, D137-A, D142-A);
  the page tests `forget`'s `refused` and `remove`'s `refusedUnknown` with `=== true`,
  while `refused` of `forgetAll` and of `remove` are arrays of ids.
  `keep`'s `proof`, `proofStart`, `proofFinish`
  and a refusal's `code` and `params` on the `Error` came within version 7 too
  (AP MobileApp, D162-A):
  the connect page and the adapter ship in the same app,
  and the page asks for the password only where `proofStart` and `proofFinish` are there.
  A later version adds calls and fields;
  the page tests for what it uses (`massimo.login`, `massimo.session`,
  `massimo.settings`, `massimo.core`, `massimo.push`) rather than for a version.
  Version 2 (AP MobileApp v1.1, Block 8) added the login by fingerprint:
  `login.*` and `connect` on a server's page, `forget` and `forgetAll` and
  `open`'s options on the connect page, a server's `login` and `ask`,
  which take the place of version 1's `biometric`.
  Version 3 (AP MobileApp v1.2,
  Block 13) added the sessions the app holds and its settings: `session`,
  `signOut`, `signOutAll`, `settings` and `saveSettings` on the connect page,
  a server's `start`, `session` and `trusted_at`, a probe's certificate details,
  `forget` revoking with the session,
  and on a server's page the dead session that `setToken(null)` forgets.
  Version 4 (AP MobileApp v1.3, Block 14) added the keys left valid:
  `forgetAll` revoking as `forget` does and answering `{revoked, left, local}`,
  `forget` answering `left` too, `remove(id, url)` turning a kept login off
  first and answering `{revoked, keys, local}`, a server's `unrevoked`,
  revoked with the next session the app holds there (`session`, `setToken`),
  and `open` at My profile with a key marked.
  Version 5 (AP MobileApp v1.4, Blocks 16 and 15,
  the first to land raising the number) adds the sessions left valid:
  a server's `unended`,
  `remove` signing a session out first and answering `sessions` too,
  and `setToken` ending the session it replaces; the key of this device:
  `login.status()`'s `key_id` and a server's `login_key`;
  and `setToken` answering `{revoked}` (Block 16); and a tap's rule in `open`,
  with `{signIn: true}`, and on a server's page `login.status()`'s `server`,
  `openServerSettings()` and `openAppSettings()` (Block 15).
  Version 6 (AP MobileApp v1.6, Block 21, the first of v1.6's two,
  Block 19 taking 7) adds the revoke codes: a server's `held`,
  the session held there,
  kept in the app's file alone and never given to the page;
  `unended` fed from a process that ended;
  an entry of `unended` or `unrevoked` `pending: true` while its code waits,
  the code itself never given to the page,
  and an entry the server took no more listed; the answers of `signOut`,
  `forget`, `forgetAll` and `remove` saying what waits for its code (`pending`);
  `session` posting the server's codes before its check;
  and a fingerprint tap's session checked at once.
  Version 7 (AP MobileApp v1.6, Block 19) adds on the connect page `about()`,
  the app's version, `exit()`, the list's Exit, `keep(id, url)`, Store login,
  the event `refresh`, the list pulled down,
  and the handover `#unreachable=<id>`:
  a server's page whose main frame fails to load gives way to the list (Android
  `onReceivedError` for the opened server's origin, the opening dropped;
  AP MobileApp, D108-A),
  so that no way into a server's page ends on the WebView's own error page;
  a certificate refused keeps its own dialog.
- **Where the bridge exists, and with what:**
  - on the connect page, the shell's own origin: every call below
    but `token` and `setToken`;
  - on a server's page, the origin of the address `open` loaded: `version`,
    `token`, `setToken`, `login.status`, `login.keep`, `login.fingerprint`,
    `connect`, `openServerSettings` and `openAppSettings` alone,
    for that server alone;
  - on any other origin, a page the server's page links to: nothing.

  The adapter checks the origin of every message against these,
  not the page: a server's page is the server's,
  and it must never learn another server's token or address.

  On Android the adapter adds its channel to each WebView once,
  when the activity makes it, for every origin (`"*"`),
  and never adds or removes it again:
  a listener changed while a page it matches is live leaves the page's next post
  to crash the app (WebView up to at least 160, where Chromium 161 guards it;
  AP MobileApp, D128-A).
  The cost: every page in the app, a sign-in provider's among them,
  sees an object named `massimoChannel`;
  what it posts is answered with a refusal (`Origins.caller`,
  `Origins.allowed`), and it gets no `window.massimo`,
  which the document-start scripts define for the connect page and the opened
  server's origin alone.

### The calls of the connect page

| Call | Resolves to | What the adapter does |
|---|---|---|
| `servers()` | an array of servers | reads the saved servers, in their order |
| `save(server)` | the server as saved | adds a server without an `id`, giving it one, or replaces the one with its `id`; keeps `fp` and `trusted_at` as `trust` set them; `start` true turns it off at every other server, and the first server added has it whatever it says |
| `remove(id, url)` | `{revoked, keys, refused, refusedUnknown, sessions, local, pending}` | turns a kept login off first at `url`, or at the address that answers where `url` is `""`, as `forget` does (the fingerprint asked once where no session is held), else signs the session it holds out there as `signOut` does (AP MobileApp, D69-A), then forgets the server, its pinned certificate, its session, its kept login and its `unrevoked` keys and `unended` sessions; `revoked`: the login's key was revoked; `keys`: the ids of the phone's keys still valid there, the login's among them where it could not be revoked, to revoke under My profile; `refused` (within version 7, D139-A, D142-A): the ids of the keys among the `unrevoked` that the server refused, left out of `keys`, revoked, ended or given a new secret elsewhere; `refusedUnknown`: the login's key was refused and its id is not known, so no id is named; the page says of both, once, that the key, if it is still listed under My profile at the server, is to be revoked there; `sessions`: the ids of the phone's sessions still valid there (`unended`, the one signed out among them where the server did not end it), until they end 30 days after their last use or are revoked under My profile; `local`: the login's key was not revoked and its id is not known; `pending` (version 6): their revoke codes wait, posted where the app finds the server again at its node, for 90 days at most ("The revoke codes"), a code the server took at the Remove leaving its id out of `keys` and `sessions` |
| `discover(ms)` | `null`, when the search ends; an error where it cannot start (Android: the multicast lock refused, the system's service not to be had) | browses `_massimo._tcp` for `ms` milliseconds (Android `NsdManager`, its calls and the multicast lock's off the main thread, which a page's close does not wait for; iOS `NWBrowser`) and sends a `found` event for each server resolved |
| `probe(urls, fp)` | an array of probe results, in the order of `urls` | `GET <url>healthz` of each in parallel, four seconds at most; `fp`, optional, is a certificate fingerprint it accepts beside those the system trusts |
| `trust(id, fp)` | `null` | pins the fingerprint for the server and notes when (`trusted_at`): its certificate is accepted in `probe` and in the WebView, and a self-signed one with another fingerprint is refused |
| `open(id, url, opts)` | `true`, or `false` | loads `url`, the server's `lan` or `remote`, in the WebView, or one of them with My profile's fragment that marks a key, `#profile?key=<id>` (docs/ui.md, "My profile"); another URL is refused. Without `opts`, a tap in the list, it asks for the fingerprint first as the rule of "Opening from the list" says (below, version 5), the prompt titled with the server's name: passed, the page opens with the session held or the one made; cancelled or failed, the page opens with the session withheld for that opening (`token()` answers `null`), so that its sign-in card shows; a kept key the server refuses is forgotten and rejects, as do a key the phone no longer opens and a server that fails the login. With `opts` `{signIn: true}` (version 5) it opens the page so at once, the session withheld and no prompt. With `opts` `{login: true}` it first logs in by fingerprint (below): `false`, nothing opened, where the prompt was dismissed; a kept key the server refuses is forgotten and rejects; at an `http://` address it rejects before any prompt, nothing sent ("Over plain HTTP") |
| `forget(id, url)` | `{revoked, left, refused, pending}` | turns the server's login by fingerprint off (Turn off) at `url`, an address of the server that answered, or, for `""`, at the one that answers now with its node, the LAN one first: revokes the kept key with the session the app holds there (`DELETE /api/v1/users/{name}/tokens/{id}`, the key's id kept beside it, or, for a login kept before version 3, the id of the key the session was made from, `GET /api/v1/me`), without a prompt; where it holds none, or the server refuses it, asks for the fingerprint once and revokes the key with the key itself (`DELETE /api/v1/me/token`, at a server older than that route, which answers `404` or `405`, by its user and id; where it answers `403`, the key's list of addresses, a disabled user or a disabled role, the app posts the key's revoke code at once in a second request, `POST /api/v1/tokens/revoke`, which needs no token, and a `204` is a revoked key; AP MobileApp, D141-A), never over plain HTTP, the private ranges included (AP ServerTrust, D26-A: at an `http://` address the key is left by its id with its revoke code, no prompt); then signs the session out and forgets the login. Where the prompt or the server fails it forgets both all the same, `revoked` `false`, the key, where its id is known, is left in the server's `unrevoked` first (`left` `true`), and the failure is in the phone's log, without any secret; where the server refuses the key's own revoke (`401`), `refused` is `true` and `revoked` `false` (AP MobileApp, D137-A), the key's id, where known, is left in `unrevoked` with no code (`left` `false`), and the page says what happened and no more (D142-A); `pending` (version 6): the key it left there carries its revoke code, the next contact ending it |
| `forgetAll()` | `{revoked, left, local, pending, refused}` | turns every kept login off as `forget` does, one server after the other in the list's order, each at the address that answers with its node, the LAN one first: the fingerprint asked once for every server where the app holds no session there (the app key), and once more for each login kept before it, never only for the forgetting; `revoked`, `left` and `local` are the ids of the servers whose key the server revoked, of those whose key was left in their `unrevoked`, and of those whose key was forgotten on the phone alone (no id known, or a login no longer the server's), still listed at the server under My profile; `pending` (version 6) the ids of those among `left` whose key carries its revoke code; `refused` (within version 7, AP MobileApp, D139-A, D142-A) the ids of those whose key the server refused (`401`), revoked, ended or given a new secret elsewhere, apart from `left` and `local` whether its id is noted or not; the page adds no sentence for them |
| `session(id, url)` | a string, or `null` | the user of the session the app holds for the server, checked at `url`, an address of the server's that answered (`GET /api/v1/me`, over the probe's trust); `null` where it holds none, or the server refused it (`401`), which forgets it, so that it is not sent again; a server that cannot be asked leaves what the last check found. With the user known, and the session's id, which the app keeps beside it, it revokes the server's `unrevoked` keys and its `unended` sessions of that user with the session: an id only where the user's list (`GET /api/v1/users/{name}/tokens`) has it as an API key, or as a session, and never the token in use, nor a session whose sign-out is running in the app (D130-A), an id the list does not have so being dropped unasked (gone, or another token's after a store rolled back); a `404` drops one too, a `403` or a failure keeps it, a failure in the phone's log. A check whose session was replaced or forgotten while the server was asked sends no list or revoke and learns nothing of the login (D131-A); it answers what the last check found of the session held now, `null` till that one is checked, as does a check of such a session that the server refused (`401`) or failed (any other status, `5xx` first), which forgets or clears nothing of the session held now (D132-A). The same answer comes where the session was replaced or forgotten while the check's revoke ran, never the replaced session's user (D133-A). Once the list's Exit has come, a refusal or a failure forgets and clears nothing and answers `null` (D133-A). A login kept without its key's id takes the id of the key the session was made from, unless it was kept or forgotten meanwhile. Before the check it posts the server's revoke codes at `url` (version 6, "The revoke codes"), so that the check finds what they ended; at an `http://` `url` it posts and asks nothing and answers what the last check found, `null` for a session not checked yet ("Over plain HTTP") |
| `signOut(id, url)` | `{ended, pending}` | ends the session the app holds for the server at `url` (`POST /api/v1/logout`), `""` for no address that answers, and forgets it in every case, a session the server did not end left in the server's `unended` by the id its last check found; `ended` `true` where the server ended it, or had already; `pending` (version 6): it was not, and the session it left carries its revoke code, which the next contact posts |
| `signOutAll()` | `null` | the same for every server the app holds a session for, at the address that answers with its node, the LAN one first; each forgotten at once |
| `settings()` | the app's settings | reads them (below) |
| `saveSettings(s)` | the app's settings as saved | keeps what `s` gives, the rest as it was, and applies it; an appearance that is none is refused |
| `about()` | `{version, can}` | the app's version, the build's `versionName` (Android), which the list's ☰ shows first, and `can`, whether the phone has a strong biometric enrolled, as `login.status()`'s, which Store login needs; asked again as a server's settings open (version 7) |
| `exit()` | `null` | ends the app as a swipe from the recent apps does (version 7; AP MobileApp, D91-A): drops the sessions held in memory, each one recorded as held moving into its server's `unended` with its revoke code at once (`MassimoApp.exit`), sends nothing to a server from then on, a check the page asked for just before among it, and a run begun before it (a check, Sign out of all, Turn off, Remove, Forget all) ends at its next request, what it left staying noted for the next start (D134-A), answers the page no more, and ends the task (`finishAndRemoveTask`); the codes go at the next start's contact. Android only |
| `keep(id, url, proof)` | `true`, or `false` | Store login (version 7): keeps the login by fingerprint for the session the app holds for the server at `url`, one of its addresses without a fragment, the one the probe found, as `login.keep` does for a server's page: the user from `GET /api/v1/me`, a key of the user's made with the session (`POST /api/v1/users/{name}/tokens`, labelled with the phone), the fingerprint asked once and the key sealed under the app key with its revoke code beside its id; `false`, nothing kept and the key revoked again, where the prompt was not passed; never over plain HTTP, the private ranges included (AP ServerTrust, D27-A: the bridge rejects with the words of "Over plain HTTP", nothing is made or sent); refused without a session held there. `proof`, optional (within version 7, AP MobileApp, D162-A), a proof of the user's password that `proofFinish` answered, goes with the key's request as `X-Massimo-Password-Proof`; where the server asks for the password first, it rejects with the `code` `password_needed` and its `params`, `user` and `way` (docs/api-v1.md, "The password asked again"), in plain words, as `login.keep` does |
| `proofStart(id, url, user, ke1)` | `{login, ke2, ksf, v1}` | the start of a proof of `user`'s password (within version 7, D162-A): `POST /api/v1/login/start` with `ke1`, the page's OPAQUE client's, and the purpose `proof`, without a token, at `url`, one of the server's addresses, the one the probe found, never over plain HTTP outside the private ranges; the server's answer as it is, but `expires_at`; a refusal rejects with its `code` and `params` |
| `proofFinish(id, url, login, ke3)` | the proof, a string | its end: `POST /api/v1/login/finish` with the page's `ke3`, at the same address; a wrong password rejects with the `code` `login_wrong`. The page makes both messages, so the password stays in the page, as on a server's page |
| `core.start()`, `core.stop()`, `core.status()` | the core's status | the server on the phone (Block 7); absent where it is not built in |
| `push` | | push to this phone (Block 8); absent where the app has none |

**A server** is an object:

| Field | |
|---|---|
| `id` | the adapter's, a string; absent before the first `save` |
| `name` | the name the list shows |
| `node` | the server's `node_id` from `/healthz` (docs/api-v1.md), `""` for a server without a store |
| `lan` | the address on the LAN, a URL ending in `/`, or `""` |
| `remote` | the address from elsewhere, a URL ending in `/`, or `""` |
| `fp` | the pinned fingerprint, `""` for none; read only for `save` |
| `login` | the user whose key the phone keeps for the login by fingerprint, `""` for none; read only for `save` |
| `login_key` | the id of that key at the server, `0` for none or one not known (a login kept before version 3, until its next check); read only for `save` (version 5) |
| `ask` | when the fingerprint is asked once a login is kept: `return`, each time the app comes back from being hidden; `start` (the default), when the app starts; `logout`, only after a logout |
| `push` | `true`: the user asked for notifications from this server (Block 11) |
| `start` | `true`: the app opens this server at its start, in place of the connect page, at the address that answers with its node, the LAN one first, and shows the connect page where neither does; one server at most |
| `session` | the user of the session the app holds for the server, as its last check found it (`session`), `null` for none or none checked yet; read only for `save` |
| `trusted_at` | when `trust` pinned `fp`, RFC 3339 in UTC, `""` for none or one pinned before version 3; read only for `save` |
| `unrevoked` | the keys of the phone's left valid there whose id is known, each `{user, id}`, its user (a string) and its row at the server (a number), no secret, with `refused: true` where the server refused the key's own revoke, or took its code while the key lived on (D139-A, D145-A; absent in an older file, read as `false`, kept by a later note; the page shows no line for such an entry, D142-A, and the next sign-in asks about it, "The question about a refused key"): where Turn off or Forget all could not revoke one (the server not reached, the prompt dismissed, plain HTTP outside the private ranges, the key not opening, the revoke failing, or the server refusing the key's own revoke (`401`, D137-A), with no code), and where a login is forgotten that the phone no longer opens or whose certificate was trusted anew (Turn off of such a login too); never Remove's, whose server goes with them; the next session the app holds there for that user revokes them; `[]` for none; dropped where `save` changes the node; read only for `save`; an entry whose revoke code waits carries `pending: true`, and one the server took is no more listed (version 6, "The revoke codes") |
| `unended` | the sessions of the phone's left valid there, each `{user, id, created_at}`, as `unrevoked`'s keys and when the session was made, as the server wrote it (contract version 5, AP MobileApp D70-A): where the app forgot one without the server ending it, the server not answering (Turn off, Forget all, Sign out, Sign out of all, a session `setToken` replaced), by the id and the user its last check found (`session`, `setToken`'s); one never checked is forgotten on the phone alone; never Remove's, which names them in its answer; the next session the app holds there for that user revokes them, where the user's list has the id as a session made at that time, so that an id a store rolled back gave another live session is not signed out (one whose time is not known never matches, and is dropped unasked), and never the token in use, nor a session whose sign-out is running in the app (D130-A); a session `setToken` replaces is noted from the moment it is replaced until it is ended, so that an app ended meanwhile leaves it recorded; `[]` for none; dropped where `save` changes the node; read only for `save`; an entry whose revoke code waits carries `pending: true`, and one the server took is no more listed (version 6, "The revoke codes") |

**A probe result** is an object:

| Field | |
|---|---|
| `url` | the URL probed, as given |
| `ok` | `true`: `/healthz` answered `ok` over a connection the adapter trusts, plain HTTP, a certificate the system trusts, or the fingerprint given |
| `node` | `node_id` of the answer, `""` without one |
| `version` | `version` of the answer |
| `fingerprint` | for HTTPS, the SHA-256 of the server's certificate as the server writes it (`SHA256:` and upper-case hex pairs separated by colons, `massimo tls show`) |
| `self_signed` | for HTTPS, `true` where the certificate is its own issuer |
| `subject`, `issuer` | for HTTPS, the certificate's subject and issuer, distinguished names as RFC 4514 writes them (`CN=massimo,O=Massimo`) |
| `names` | for HTTPS, the DNS names and IP addresses the certificate is for, an array of strings, in its order |
| `not_before`, `not_after` | for HTTPS, the certificate's validity, RFC 3339 in UTC |
| `trusted` | for HTTPS, `false` where the certificate is neither one the system trusts nor the fingerprint given; the adapter then reads nothing from the server, and `ok` is `false` |
| `error` | why it failed, in words, where `ok` is `false` and `trusted` is not |

**The app's settings** are an object:

| Field | |
|---|---|
| `appearance` | `system`, as the phone (the default), `light` or `dark`; the app takes it for itself (Android: AppCompat's night mode, which the theme's `android:isLightTheme` for day and for night hands on to the WebView's `prefers-color-scheme`), so the connect page and every server's page whose own appearance is "as the system" follow it; the connect page also sets it on itself (`data-theme`), and opens App settings again where the app loaded it anew for the change |

**The core's status**
(Block 7) is an object with `running`, a boolean, `address`,
the URL the page opens it at, `version`, and `error` where it stopped by itself;
Block 7 adds what else Block 1's `Status()` carries.

### The calls of a server's page

| Call | Resolves to | What the adapter does |
|---|---|---|
| `token()` | a string, or `null` | the session or API key kept for the server it opened, `null` for none |
| `setToken(t)` | `{revoked}`, or `null` | keeps `t` for that server, `null` forgets it (but from a page whose session is withheld, at its sign-in card, where it forgets nothing: version 5): sealed by the Keystore (Android) or the Keychain (iOS), or, for a server with a kept login whose `ask` is `return` or `start`, in the app's memory alone; what the connect page's `session` last found of the one before holds no more. A session `t` replaces is ended at the address the page was opened at before the new one is checked and the answer is given (`POST /api/v1/logout`, AP MobileApp D68-A, D127-A), so that the check's revoke of the sessions left does not come first and make the logout refused; the answer waits for it, as for the check: the sign-in card does not, but Store login's prompt after a password sign-in and My profile's key list do; a key it replaces is not, the server's `400` there going to no log, and one the server does not end is left in its `unended`. A new session is then checked as `session` checks one, at the address the page was opened at, before the answer, after that logout: its id kept, and the server's `unrevoked` keys and `unended` sessions of its user revoked; `revoked` names the ids the server revoked so (AP MobileApp, D67-A), which My profile waits for before it reads its keys; `null` for `null`, and from an app before version 5 |
| `login.status()` | `{can, user, ask, plain, key_id, server}` | `can`: the phone has a strong biometric enrolled; `user`: the user whose key is kept for the server, `""` for none; `ask`, as the server's; `plain`: the page is open over plain HTTP, the private ranges included, where no key is sent (AP ServerTrust, D26-A; the sign-in card says the fingerprint sign-in needs an `https://` address); `key_id` (version 5): the id of the key kept, `0` for none or not known, which My profile tags "this device's key" (AP MobileApp, D65-A); `server` (version 5): the server the page was opened for, `{name, url, node, fp}`, its name in the list, the address it was opened at, its `node` (the instance id of `/healthz`) and its pinned fingerprint, `""` for none, which the sign-in card shows above its title in place of the address bar the app has not (D62-A; Block 20) |
| `login.keep()` | `true`, or `false` | for a page just signed in: makes an API key of the signed-in user's at the server with the page's session (`POST /api/v1/users/{name}/tokens`, labelled with the phone), asks for the fingerprint once and keeps the key sealed under the app key behind it; `false`, nothing kept and the key revoked again, where the prompt was not passed; rejects at an `http://` address, nothing made (AP ServerTrust, D27-A) |
| `login.fingerprint()` | a string, or `null` | asks for the fingerprint, opens the kept key, makes a session with it (`POST /api/v1/login/key`) and resolves to that session, which it keeps as `setToken` would; `null` where the prompt was dismissed; a key the server refuses is forgotten and rejects |
| `connect()` | `null` | shows the connect page, "Select server", the sign-in's "Cancel", and Sign out once the page has ended and forgotten its session (AP MobileApp, Block 20); the server's session stays as the page left it |
| `openServerSettings()` | `null` | shows the connect page with the settings of the server the page was opened for open (`ui/connect.html#settings=<id>`, the id the adapter's), ☰'s "This server's settings" (version 5; AP MobileApp, D73-A); the page passes no id and reads and saves nothing of them, since a server's page that could would turn its own login off, trust another certificate or see the other servers |
| `openAppSettings()` | `null` | shows the connect page with App settings open (`ui/connect.html#app-settings`), ☰'s "App settings" (version 5) |

The page asks `token()` once, at its start, before it asks the server who is in;
without a token, or with one the server refuses,
it shows its sign-in as a browser does,
with the login by fingerprint where `login.status()` offers it (below).
A sign-in, a key pasted and the first owner hand the new token to `setToken`,
and Sign out and Forget key hand it `null`;
so does the page at the first request the server refuses with `401`,
a session that expired or was revoked, which the app then forgets
rather than hand it to the page again at the next start.
Sign out then shows the list (`connect()`, once `setToken(null)` has answered)
in place of the server's sign-in card, which shows only where `connect()` fails.
The page then keeps no token in `localStorage` (in a browser it keeps it there,
as before).
OPAQUE runs in the page as in a browser;
the password never reaches the adapter.
The connect page's Store login makes a proof of the password the same way,
the adapter carrying OPAQUE's two messages alone (`proofStart`, `proofFinish`; D162-A).

Where the bridge is there, the page also leaves out the web UI's
notice of a self-signed certificate, on the sign-in and under the header,
which asks to compare the fingerprint in the browser's certificate details:
the app pinned the fingerprint the user compared when the server was added,
and refuses a certificate with another.
The warnings of a certificate that ends within two weeks, or has ended, stay.

### The events

The adapter sends an event as
`window.dispatchEvent(new CustomEvent("massimo", { detail }))`
on the page the event is for, `detail.type` naming it:

| `type` | The rest of `detail` | When |
|---|---|---|
| `found` | `service`: `name`, `host` (an address, IPv6 without brackets, or a name), `port`, `node`, `version`, `tls` (a boolean), `fp` | discovery resolved a server: `host` and `port` from its SRV and address records, the rest from its TXT record (`name`, else the instance's name; `node`; `v`; `tls=1`; `fp`, with TLS) |
| `network` | | the phone's network changed (Android `ConnectivityManager`, iOS `NWPathMonitor`); the page probes again |
| `refresh` | | the list pulled down at its top (version 7; Android, the WebView in a `SwipeRefreshLayout`, on while the connect page is shown, its spinner stopping as the event is sent); the page probes every server again as ↻ does, ↻ turning meanwhile |
| `core` | `status`, as `core.status()` | the server on the phone started or stopped (Block 7) |
| `notification` | | Block 11 |

An unknown `type` is ignored by the page.

## How the page uses it

- **Adding by address.**
  A URL is probed as it is (with `/` added);
  `host:port` as `https://` and then `http://`;
  `host` alone as `https://host/`, `http://host/`, `https://host:8099/`
  and `http://host:8099/`.
  The first answer in that order wins, an untrusted certificate being an answer.
  An address in the private ranges (RFC 1918, loopback, link-local,
  IPv6 unique local, a `.local` name) becomes the server's `lan`,
  any other its `remote`.
- **A self-signed certificate** comes back `trusted: false` with its fingerprint:
  the sheet shows it,
  the user compares it with the server's log or `massimo tls show`,
  and Trust probes again with that fingerprint,
  saves the server and `trust`s it.
  A saved server whose certificate changed shows the old and the new
  fingerprint and opens only once the new one is trusted the same way.
- **Plain HTTP** is allowed;
  the page warns for an `http://` address outside the private ranges,
  where anyone on the way can read the token and change the page.
- **A server's name.**
  A server added from discovery is named as discovery heard it;
  one added by its address is named by its host and port (`192.168.1.20:8099`,
  `home.example.net`), unless discovery heard its `node` before.
  A `found` service whose `node` is a saved server's that is still named by
  one of its addresses gives that server its `name`,
  saved; a name the user gave stays.
  A row shows the address only where it differs from the name.
  The found list holds one entry an address and one a server:
  what is heard replaces the entry with its node or its address,
  and an entry left at that address by an older announcement goes, as one does
  where a saved server is heard there, by its address or its node;
  a row's **Add** adds the entry the list holds at the tap, with the name and
  the node last heard.
- **Which address.**
  The page probes both addresses of a server with its `fp`, and takes
  the one that answers with the server's `node`, the LAN one first;
  it probes again on a `network` event, and with ↻.
  The adapter chooses so too where it opens a server itself,
  at its start (`start`): it takes the LAN address as soon as it answers,
  and the remote one where the LAN one failed,
  or has not answered within a second of it;
  an `http://` address is not asked at all there,
  so that where the server's `https://` address answers that one is used,
  and a server with a plain address alone is left to a tap,
  as "Over plain HTTP" says, below.
  A `found` service whose `node` is a saved server's,
  at an address that is not its `lan`, becomes its `lan`
  where the saved addresses do not answer on the LAN:
  a LAN address that changed is found again.
  The move never weakens the server:
  the new address is a private host's;
  an `https://` `lan` never becomes `http://`;
  an `http://` address is taken where the saved `lan` is `http://` too,
  whatever the remote one is and whether or not the server has an `fp`,
  which covers only `https://` (plain at home beside a TLS proxy outside),
  else only where the server has neither an `fp` nor an `https://` address,
  so an empty `lan` beside an `https://` remote takes none;
  an `https://` address, for a server with an `fp`,
  must show that very certificate;
  a probe of it, with the server's `fp` for `https://`,
  must answer with the server's `node`.
  A server with an `fp` moves to an `https://` address at once,
  its certificate proving it the server's.
  Any other move waits for a tap (H7-move: A):
  the move sheet names the server, the address found and the saved `lan`,
  and says to take it only on a network one trusts;
  only **Use it** saves it, so an advert on a foreign network
  that answers the probe with the server's `node` is not taken unasked.
  **Not now**, Escape and Back change nothing,
  and the same address is not asked again for that server
  until the page loads again (kept in the page, not stored).
  One sheet shows at a time, and none while another sheet shows;
  a move that comes meanwhile is dropped,
  and asked at the server's next probe (a `network` event, ↻, a search).
  The move is saved onto the server as the list holds it after that probe,
  and only while its `lan`, `fp` and `node` are unchanged
  and it still does not answer at its `lan`;
  after **Use it**, while its `lan`, `fp` and `node` are unchanged.
  Add, for an address that answers with a saved server's `node`,
  changes nothing of that server, neither an address nor its `fp`:
  the toast names the server and says to change its addresses
  under Connection in its settings,
  and to trust a changed certificate by a tap on its row.
  The one exception fills an empty address of a server with an `fp`:
  an `https://` address that a probe with that `fp`
  finds answering with the server's `node` and that very certificate.
  The page searches at its start for that, whether or not the Add card shows,
  and again each time the card opens.
  No Wi-Fi name is read.
- **The sessions.**
  Each probe that finds a server at an `https://` address has the adapter check the
  session it holds there (`session(id, url)`); the row's green badge and
  the settings' line follow the answer.
  At an `http://` address the adapter asks nothing and answers what the last
  check found ("Over plain HTTP").
  A session the server refused is gone from the phone with that one request,
  so a dead session is not sent again and counts against the address once.
  **Sign out** calls `signOut(id, url)` with the address the probe chose,
  and **Sign out of all** `signOutAll()`.
  A server's sign-out runs once at a time: a second tap or call while it runs
  is not sent, and a **Sign out** drawn while it runs is drawn busy.
  Sign out of all, too, runs once at a time; it waits for the sign-outs that
  run, and none starts while it runs, the open settings' **Sign out** busy
  till it ends.
- **The certificate.**
  The probe's result at the address in use gives a server's settings their
  Certificate section; "trusted since" is `trusted_at` where the
  certificate is the one pinned, and the phone's certificate authorities
  where none is pinned.
- **The login by fingerprint** is the next section's:
  a tap opens a server with `open(id, url)`, the asking left to the app,
  one opening at a time,
  so that a second tap while the prompt shows asks nothing;
  the row's sign-in icon with `open(id, url, {signIn: true})`;
  an opening that rejects reads the list again, a kept key refused being gone;
  **Turn off** calls `forget(id, url)` with the address the probe chose,
  and "Forget all stored credentials" `forgetAll()`;
  a Turn off or a Sign out the server did not answer, and a Remove that failed,
  probe the server again, so that what needs it turns off at once;
  a tap opens where the last probe found the server,
  its page coming back to the list where it fails to load (D109-A).
- **The keys left.**
  A server's settings show each of its `unrevoked` keys,
  and **Show in My profile** opens `<address>#profile?key=<id>` at the
  address the probe chose (`open`), where the server's page marks the key
  and brings it into view once it is signed in.
  **Remove** passes the address the probe chose, so that a kept login is
  turned off there first, or the session signed out there.
- **The sessions left.**
  A server's settings show each of its `unended` sessions, by its id and user,
  which the next sign-in there as that user ends;
  removing the server warns of them, and Remove's message names them.
- **Over plain HTTP**
  (AP ServerTrust, Block 1).
  The contract version is unchanged.
  The app sends nothing to a server by itself over an `http://` address,
  in the home network or out of it:
  "by itself" is what it does without the user's own act.
  At an `http://` address it makes no check of the session it holds (`session`,
  the check after each probe;
  the connect page gets what the last check found,
  `null` for a session not checked yet),
  posts no revoke codes (not the server's, not a removed server's, which are
  probed at `https://` addresses alone),
  and does not open the server at the start (Open at start asks only the
  server's `https://` address, the LAN one first, and shows the list where it
  has none or none answers).
  Where a server has an `https://` address too and it answers, the app's own
  choice (Open at start, the checks) is that one;
  a tap opens the address the probe found, `http://` or not, as below.
  A tap on the server, or the page's opening of it, works as before,
  at an `http://` address too: it opens the page, the page's own sign-in
  and `setToken` are checked as usual, the fingerprint is asked where the
  server's rule asks for it, and the revoke codes go at the address opened.
  Turn off, Remove, Sign out, Sign out of all and Store login are the user's
  own acts and run as before.
  The login by fingerprint needs an `https://` address (AP ServerTrust, D26-A):
  the app never sends the kept key, the long-lived one, to an `http://` address,
  in the home network or out of it, whether the user's tap or the page asks.
  That holds for the login (`login.fingerprint`, `open` with `login`,
  a tap that would ask for the key) and for Turn off's revoke by the key itself
  (no prompt then: the key is left by its id with its revoke code,
  which the next contact at an `https://` address posts).
  A server with a plain address alone signs in by the password;
  a session, which is no key, goes as it did after a tap.
  Where the login is refused, the app says so:
  the sign-in card shows that the fingerprint sign-in needs an `https://` address
  and that the server has to be upgraded to speak https and that address used
  (`login.status`'s `plain` is true for every `http://` address),
  and the bridge's refusal of `login.fingerprint` or `open` says the same.
  No key is made over plain HTTP either (D27-A): `keep` (Store login) and
  `login.keep` (the sign-in's switch) reject at an `http://` address with the same words,
  since a key made there would arrive in the clear;
  Store login is off there, its title saying so.
  The password's proof (`proofStart`, `proofFinish`) is the password's,
  not the key, and keeps the rule it had: never outside the private ranges.
  Open at start opens a server at an `https://` address alone;
  a page, at any address, can ask for the prompt,
  never get the key without one.
  The probe, `GET /healthz`, carries nothing secret and goes as before;
  Block 8 of AP ServerTrust takes the rest (a server that has shown a CA is
  never reached over plain HTTP).

## The login by fingerprint

The owner's design of the phone test of 2026-11-17 (AP MobileApp v1.1, Block 8).
The phone keeps an API key of the user's own, and the adapter holds it:
it never enters the page.
The server turns the key into a session (`POST /api/v1/login/key`,
docs/api-v1.md), which names the key, so that revoking the key,
under My profile → Sessions and keys by the phone's name, ends the session.
Under the server's idle limit (`auth.key_idle_days`, AP KeyLife, Block 3)
the phone's key stays alive as long as the phone is used:
each login by fingerprint is a use of the key, and each use of its session
counts as the key's too, at most an hour late.
A key left unused past the limit ends, its session with it,
and the next login by fingerprint is refused (`401`),
which makes the app forget the kept login, as it does for a revoked key:
nothing to build in the app.
So does a key past the end date its user, or who manages the user,
gave it in a browser (AP KeyLife, Block 4):
the app never sets one, since its key is made by the page's session without one,
and the key itself may not move its own end date;
where the date is moved later before the app's next login,
that login goes through.
So does a key given a new secret elsewhere (AP KeyLife, Block 5):
the phone keeps the old secret,
which the server answers `401` as a token that ended,
so the next login by fingerprint is refused and the app forgets the kept login,
noting the key's id as Turn off does below (AP MobileApp, D142-A);
the key's session, made by an earlier login, ends with the new secret.
A key held to a list of addresses (`allowed_from`, AP KeyLife v1.3,
Block 11) is not meant for the phone's key, which moves between networks:
the app makes its key without one,
and a list set on it in a browser refuses the login by fingerprint from every
other address (`403` `key_address_refused`),
which the app does not take for a revoked key and so keeps the login,
for the next try from an allowed address.
Turn off before that login (AP KeyLife, D13-A)
cannot tell that case from a key revoked or ended already:
without a session held, the app revokes the key with the old secret it holds
(`DELETE /api/v1/me/token`);
the server refuses it (`401`) as a token that ended,
which it does for a key revoked, ended and given a new secret alike.
Turn off then says what happened and no more (AP MobileApp, D142-A):
the login is off on this phone and the app signed out (`refused`),
whether the key's id is known or not;
it says neither that the key was revoked nor that it lives.
Turn off notes the key's id as left in `unrevoked`, marked `refused`,
with no code, since a new secret moves the code,
and forgets the kept login as it does; a login kept before contract version 3,
with no key id, has nothing to note.
A login by fingerprint that the server refuses at a tap (`401`) is forgotten.
Its key's id is noted as left, marked `refused`, with no code.
The page says the server no longer takes the kept login,
and to sign in with the password.
The places that show such a key say little (D142-A):
Forget all adds no sentence for it,
the answer's `refused` only naming its servers;
the server's settings show no line for it;
and Remove says one line in its question, and in its toast after,
that if the key is still listed under My profile at the server,
it is to be revoked there, with the key's number where it is known,
as `refused` (left out of `keys`) and `refusedUnknown` say.
Where the server is not reached, the old secret's revoke code,
posted at the next contact ("The revoke codes"), ends only the old secret's row,
and the server answers `204` as it does to every code;
the key's id stays noted beside it (`unrevoked`),
and the next session revokes the key by its id.
With a password session held, Turn off revokes the key by its id
(`DELETE /api/v1/users/{name}/tokens/{id}`), its new secret with it.
After Exit nothing is sent (D134-A):
a revoke stopped so is a failure, not a refusal.

**A key the server answers `403`** on Turn off, its own revoke (AP MobileApp,
D141-A), is one held to a list of addresses the phone is not on,
of a disabled user or of a disabled role.
The app does not wait for the next contact:
it posts the key's revoke code at once, `POST /api/v1/tokens/revoke`,
which needs no token,
and matches a live key by its code whatever its address list,
user or role says (`revokeByCode`, `internal/server/login_api.go`:
the code's hash and a key not revoked, nothing else).
A `204` is a revoked key, and Turn off says so as for any revoked key.
It is not proof, since the server answers `204` to every code:
after a `403` the code matches the live key, except for a key made
before the server kept revoke codes and never accepted since;
there Turn off says revoked while the key lives on,
and the app cannot check this.
No answer, or any failure of that second request,
leaves the key by its id with its code,
as a Turn off the server did not answer does:
Turn off says that the server did not answer,
and that the app revokes the key the next time it reaches the server.
After Exit the second request is not sent.

**The question about a refused key**
(AP MobileApp, D142-A, D143-A, D145-A):
at the next sign-in to that server as that user,
where the app checks the keys left,
a note marked `refused` whose key the user's list still has, live,
is not revoked silently.
So is a note whose revoke code the server took (`taken`) where the list shows
the key with a `secret_at` (D145-A): the server answers `204` to every code,
but the phone never gives its own key a new secret,
so a `secret_at` proves the phone's secret is dead and the code ended nothing.
The app marks such a note `refused`, drops its code,
and asks as for any refused key if the key lives;
a key the list shows ended is dropped unasked.
A taken note whose key shows no `secret_at` is revoked by its id, as before.
The app asks once, in a native dialog:
"Key {id} of this phone still works at {name}:
{who} gave it a new secret on {date} from {address}.
Revoke it?", with Revoke and Keep,
and under them "You can also revoke it later under My profile."
The facts are the list's `secret_at`,
`secret_by` and `secret_from` (`GET /api/v1/users/{name}/tokens`, D143-A),
shown to the key's user and who manages the user;
without `secret_by` and `secret_from` (a server without the audit row) the
question names the date alone,
and without `secret_at` (an older server) it says the key has a new secret.
Revoke revokes the key by its id with the session, and Keep drops the note;
either way the question is not asked again.
Several keys at one server are asked one at a time,
the next after the first is answered,
and a server with no name is named by its address, as the page names it.
A dialog dismissed without a choice leaves the note:
the same session is not asked again,
and the next sign-in, a check with another session, asks again.
A note whose key the list does not have, or has ended, is dropped,
and nothing is said.
No question comes after Exit (D134-A).
A note not marked `refused`, whose code the server did not take,
keeps its silent revoke.
The page in the app offers no New secret on this device's key (the status' `key_id`),
nor on the key its session was made from,
since the phone would keep the old secret: nothing to build in the app.
A page signed in by the login by fingerprint holds a session made from the key,
which no password was entered on:
a change that gives access, of a key or of one's own password among them,
asks for the password in the page's dialog, every time,
since a proof marks the session for 5 minutes (AP KeyLife v1.3, Block 9;
docs/api-v1.md, "The password asked again").
A session signed in with the password is not asked for 5 minutes after it;
the page forgets that as the app leaves the screen (`visibilitychange` to hidden,
`DELETE /api/v1/me/password-mark` with `keepalive`),
so that the next change asks again, whoever picks the phone up.
A move inside the app (to the list of servers, after `pagehide`) keeps it.
Store login (`keep`, and the page's `login.keep`) makes its key with the session
the app holds (`POST /api/v1/users/{name}/tokens`):
more than 5 minutes after the session's sign-in with the password,
or once the app left the screen, the key is refused with `403 password_needed`,
never `401` (AP KeyLife v1.3, D30-A).
The app passes the refusal on in plain words, with its `code` and `params`;
the connect page's Store login then asks for the password in its dialog,
makes its proof (`proofStart`, `proofFinish`) and keeps again with it,
which the key's request carries as `X-Massimo-Password-Proof`
(AP MobileApp, D162-A).
A way the dialog cannot answer at once, a sign-in through a provider,
or a password that has none of OPAQUE yet (`v1`), keeps nothing, said so;
on a server's page, signed in with the password again, its key is made.

- **Enabling.**
  The sign-in form asks `login.status()` when it is drawn,
  and where the phone `can` shows the switch "Enable login by fingerprint".
  After a sign-in with it on, the page hands the session to `setToken` and,
  once that has answered, calls `login.keep()`,
  which makes the key with the session the app holds;
  where that resolves `false` or fails,
  the sign-in form offers "Try again" and "Sign in without it",
  and the first owner's form, the owner made and signed in all the same,
  says in its toast that the login was not kept (AP FirstOwner, D26).
- **The login.**
  Where a key is kept (`user`), the form shows "Login by fingerprint",
  which calls `login.fingerprint()` and is signed in with the session it resolves to;
  the password stays the other way.
  "Select server", last in the form's ☰, calls `connect()`,
  as does "Cancel" left of each form's "Sign in" and of "Create the owner";
  in the app the Cube choice ends with the same entry.
- **When the fingerprint is asked** (`ask`,
  chosen per server on the connect page;
  a server without a kept login keeps its session sealed):
  - `return`:
    the session is in memory alone;
    the adapter covers the page when the app is hidden,
    and the prompt uncovers it, the session and the page as they were;
    the prompt is asked once the activity is resumed with the window's focus
    at the return, once per return,
    not in the activity's start, where the launcher's task may still be on top
    and the system drops a prompt asked then (D125-A).
    The app's own file chooser does not count as hidden;
    the cover is kept when the activity is made anew while the app is hidden
    (a new system theme, language or font size),
    and the prompt is asked once at the return (D129-A);
    an activity made anew while the app is shown covers nothing
    (the phone's dark theme switched from its quick settings).
    Android may end a hidden app, and the return is then a start.
    While such a page is shown the system keeps no picture of it for its recent apps:
    on Android 13 and later by `setRecentsScreenshotEnabled(false)`,
    which leaves screenshots allowed, before it by `FLAG_SECURE`,
    which forbids them there too.
  - `start`:
    the session is in memory alone,
    so a start shows the form with "Login by fingerprint",
    or a tap in the list asks for the fingerprint and signs in at once.
  - `logout`:
    the session is sealed as without a kept login,
    and the fingerprint is asked on the sign-in form alone.
- **Opening from the list**
  (AP MobileApp, F40; D72-B, D74-A; version 5).
  A tap's `open(id, url)` applies one rule,
  so that no page opens around it (`Opening.kt`,
  a pure function with a JVM test of every row):

  | Login kept | Asked | Session held | A tap |
  |---|---|---|---|
  | none | | either | opens the page, with its session or at its sign-in card |
  | kept | `return` | in memory | the prompt, then the page with that session: asked each time it is opened, the app hidden between or not (D72-B) |
  | kept | `start` or `logout` | yes | opens the page with it: the fingerprint was asked in this run, or is asked after a logout |
  | kept | any | none | the prompt with the key, then the page with a new session (D74-A) |

  The prompt takes the phone's PIN too from Android 11 (below), and offers
  no "Use password" button:
  cancelled or failed, it opens the page at its sign-in card,
  the session held withheld for that opening (`token()` answers `null`),
  so that the card's fingerprint button, the password and the key are there;
  a session made there replaces the one withheld, which is ended (D68-A).
  Over plain HTTP, in the home network too,
  the key is not sent (AP ServerTrust, D26-A):
  the tap opens the card, which says that the fingerprint sign-in needs an
  `https://` address, to which the server is to be upgraded.
  The row's sign-in icon opens the card so, without a prompt.
  Open at start is not a tap and stays as it was:
  the card with its fingerprint button,
  but at an `https://` address alone ("Over plain HTTP").
  The withholding holds while the page is made anew (a new appearance),
  and ends with a session the page is handed (`setToken`, `login.fingerprint`);
  the page's `setToken(null)` meanwhile forgets nothing,
  the session withheld being none of the page's;
  the cover leaves a page at its card alone.
  The list in a server's page's place, by its way back (`connect`, "Cancel",
  ☰'s entries) or by Back,
  withholds the session of a server asked at each return,
  so that its page reached again without a tap shows its card;
  and once the list has loaded, the WebView forgets the pages before it,
  so that Back from the list leaves the app (`Bridge.leaving`, `Opened.leaving`,
  `Opened.takes`, `OpenedTest.kt`; the WebView's half is the emulator suite's,
  `TapTest.kt`, `tools/app-emulator/README.md`).
- **Logout** ends the session alone; the key stays,
  and the form offers both ways.
- **Turning it off** (**Turn off** in the server's settings, `forget`)
  revokes the key at the server and signs the app out there:
  with the session the app holds, without a prompt, the key's id being kept
  in clear beside the sealed key; where it holds none, with the key itself
  after the fingerprint (AP MobileApp, F6), which revokes itself
  (`DELETE /api/v1/me/token`, D80-B; at a server older than the route,
  by its user and id).
  A login kept before version 3 has no id beside it:
  the session the app holds gives it, as the key the session was made from,
  and the login keeps it from the next check on (F28).
  The session is signed out before the login is forgotten,
  so that one kept in memory for the login is ended at the server too.
- **Forget all stored credentials** (`forgetAll`) does the same for every kept login,
  one server after the other (F26, D56-A),
  the fingerprint asked once for all the servers where the app holds no session there,
  since one prompt, titled as the menu's entry,
  opens the app key for the whole run (D63-A),
  and once more for each login kept before the app key;
  that prompt dismissed asks no more in the run,
  each key it would have opened left as a dismissed prompt leaves one;
  a prompt that cannot show (the app hidden) counts as dismissed.
  **Remove** turns a kept login off the same way before the server goes.
- **After the list's Exit** nothing is sent (D91-A, D134-A):
  the app's requests, its probes included, end before they connect,
  as a broken connection that forgets nothing.
  A Sign out of all, Turn off, Remove or Forget all begun before it
  ends at its next request:
  Forget all goes to no further server,
  a code is not posted nor probed for,
  and what the run left stays noted for the next start.
  A key Store login made just before it is noted as left, not revoked,
  and the fingerprint prompt is not shown.
  A key Store login made that its undo could not revoke is noted so too (D135-A).
  A fingerprint sign-in whose request was already sent when the Exit came
  can leave a session at the server that the app does not record (D136-A):
  the next fingerprint sign-in with the same key ends it,
  a new session by a key ending that key's earlier one (D31-A),
  and so do Turn off, Forget all and Remove,
  whose revoke of the key ends its sessions.
- **The keys left.**
  A key Turn off or Forget all could not revoke,
  or a kept login's that the phone no longer opens or whose certificate was trusted anew,
  stays in the server's entry as its user and id, no secret (D57-A),
  where its id is known, and is forgotten on the phone all the same;
  the next session the app holds there for that user revokes it:
  any session of a user may revoke the user's key by its id.
  The server's settings name it, with **Show in My profile**,
  and removing the server warns of it;
  Remove names in its message the keys that stay valid as the server goes.
  A key whose id is not known (a login kept before version 3,
  its server not reached) is forgotten on the phone alone,
  and stays listed at the server under My profile.
- **The sessions left**
  (AP MobileApp, F38, F39, D69-A, D70-A).
  The app keeps no secret it was asked to forget:
  a session forgotten without the server ending it (Turn off, Forget all,
  Sign out, Sign out of all, a session replaced,
  the server not answering) stays in the server's entry as its user and id,
  as its last check found them (`session`, `setToken`'s), with when it was made,
  and the next session the app holds there for that user revokes it,
  where the server lists that id as a session made then,
  as it revokes a key left (`DELETE /api/v1/users/{name}/tokens/{id}`).
  Remove signs the session out before the server goes,
  and names in its message a session it could not end;
  one whose id was never learnt is forgotten on the phone alone,
  valid at the server until it ends by itself, 30 days after its last use.
- **The sessions held**
  (AP MobileApp, F43, F47; D102-A).
  The sessions held in memory and what was checked of them live with the
  app's process (`MassimoApp`), not with the activity,
  so that the phone's dark mode or language, or the app's Appearance,
  which make the activity anew, keep them.
  What a process's end loses no holder keeps:
  so each server records the session the app holds there once a check has learnt its id,
  its user, id and time and the key it was made from, no secret (`held`,
  in the app's file alone, never given to the page),
  cleared where the session ends, goes into `unended` or is replaced.
  At the next process's start, before any activity,
  a `held` whose session the app no longer holds, none in memory,
  moves into `unended`, a swipe from the recent apps and Android ending a
  hidden app alike, and the next session there for that user ends it;
  a sealed session is still held, and stays.
  `MassimoApp.exit` moves them so at once, for the list's Exit (`exit`,
  version 7).
  A fingerprint tap's session is checked at once, as `setToken` checks a page's,
  one more `GET /api/v1/me`,
  so that its id is known before anything can forget it;
  a check's failure goes to the phone's log, without any secret.
  A key typed into the card's "API key" way is the page's, not the app's:
  it gets no `held`, and nothing of it reaches `unended`.
- **The revoke codes**
  (AP MobileApp, D112-A, D116-A; version 6).
  A token the app forgets while its server does not answer is ended at the next
  contact by its revoke code (`POST /api/v1/tokens/revoke`, docs/api-v1.md):
  the hex of SHA-256 of `massimo revoke v1` followed by the token,
  which only a client that held the token can work out (`RevokeCode.kt`,
  one vector shared with `internal/store/tokens_test.go`).
  A code lets nothing in, so the app keeps it unsealed, in its file alone:
  a session's in its `held` and in the entry it leaves in `unended`,
  worked out at the check that learns its id;
  the kept login's beside its key's id (`logins.json`),
  written at the key's making and, for a login kept before this version,
  at its next unseal, until when its key falls to the path before codes;
  none for a key typed into the card, which is the page's.
  The page sees `pending: true` on an entry whose code waits, never the code.
  The codes are posted without a token, the probe's trust pinning the
  certificate as for every call: by `session(id, url)` before its check,
  that is at the app's start, a return, ↻ and a probe, and by `open` at the
  address it opens, a server opened at the start among them (D43-A).
  Over plain HTTP the app posts none by itself: `session` posts at `https://`
  addresses alone, a removed server's codes are probed and posted at
  `https://` addresses alone,
  and `open` posts at the address the user's tap opened, plain or not;
  the codes wait for such a tap or an `https://` address,
  as "Over plain HTTP" says.
  A session whose sign-out is running in this process is left out (AP MobileApp,
  D126-A): Sign out, Sign out of all and a sign-in that replaces
  a session note it in `unended` and then send its logout,
  and a code posted between the two, from the check's thread, would end the
  session first and the logout would be refused.
  Its code is marked before the session is noted and waits until the logout
  has answered (`Leaving`, a count shared by `Sessions`, `Codes` and `KeysLeft`,
  which Remove's posts and the removed servers' honour too):
  a logout that ends the session takes the entry away,
  and a failed one leaves the code for the next contact.
  A check on another thread (a probe, a network change, the pull-down,
  ↻ or a second sign-in) does not revoke such a session by its id either (D130-A):
  `KeysLeft` skips a session left whose code is marked,
  and the entry stays noted,
  so that the next check revokes it where the logout failed.
  A key left is never marked, and is not skipped.
  A check whose own session was replaced or forgotten while its
  `GET /api/v1/me` was asked (a sign-in, a kept login's opening, Sign out,
  Turn off or Remove, meanwhile) goes no further (D131-A):
  it sends no list and no revoke with that token,
  whose logout may be running and would make them refused,
  records nothing,
  and answers what the last check found of the session held now,
  `null` till that one is checked,
  as it does where the server refused (`401`) or failed (any other status) that check:
  only a session still held is forgotten or its record removed,
  the one held now is left as it is (D132-A).
  A replacement or a forgetting during the check's revoke answers so too,
  not the replaced user (D133-A);
  once the list's Exit has come,
  a refusal or a failure writes nothing (D91-A, D133-A),
  and the learning of the login's key id is not done,
  nor is a revoke of what was left sent (D134-A).
  The next check, with the session held, revokes what was left.
  `204` marks the entry taken,
  hidden from the page until the next session there for that user checks it
  against the user's list,
  which drops it where the code ended its token and revokes it where the server
  had not seen that token since its update,
  except a key the list shows with a `secret_at`: given a new secret,
  which the phone never does, so the code ended nothing,
  and the note is asked about as a refused one (D145-A); `400` drops the code,
  logged; a broken connection, `429` and `5xx` keep it for the next contact;
  any other answer, `404` first (a server older than the route), and `401`,
  `403`, `405`, `409`, a redirect or a proxy's page of `200`,
  is a server that takes no codes: the code goes,
  and the entry is ended at the next sign-in there as before.
  **Remove** posts the server's codes where it answers,
  and keeps those still to post in `gone.json`, a file of its own:
  the server's id, node, addresses and pinned fingerprint with the codes,
  each code with the token it ends, its user, its id and, a session's,
  when it was made, never a secret (D117-A);
  never listed nor opened;
  the app probes those addresses at its start and each time the list is shown,
  and posts the codes only where the probe finds the server at its node,
  so that an address given to another host spends none.
  Where it does not find it there and the removed server has a node,
  it probes each server of the list with that node too,
  at that server's addresses and with its pin,
  and posts the codes at the first that answers with the node (D117-A).
  Adding or saving a server whose node is a removed one's
  takes that one's codes back into its entry,
  as the keys and sessions left there with their codes,
  which its next contact posts, and drops them from `gone.json`;
  a code kept before its token was kept with it stays there.
  A removed server without a node is found at its own addresses alone.
  Each goes on `204` or a server that takes none,
  a session's 30 days after it was left,
  and every code 90 days after the Remove at the latest (D116-A),
  which then bounds only a server never seen again.
  No code ever reaches the phone's log.
- **A logout the server would refuse**
  (F41, D100-A).
  The server ends a session itself where the app makes the next session from the
  same key (`POST /api/v1/login/key`, D31-A),
  and where a key is revoked with its sessions (Turn off, Forget all, Remove):
  the app forgets such a session without `POST /api/v1/logout`,
  and leaves it in no `unended`;
  a session not made from the new one's key is logged out as before,
  and before the new session's check,
  which would revoke it by its id first (D127-A,
  `setToken` and the kept login's opening):
  a logout that fails leaves it in `unended`, and the check revokes it there.
  The app knows the key a session was made from by `GET /api/v1/me`'s `token.key_id`,
  or by the kept key it made it with,
  and after a restart by the session's record as held.
- **Kept and matched**:
  one key per server, used at whichever of its two addresses the page opened (D34-B);
  the record is bound to the server's id, its `node`,
  its pinned fingerprint and the user's name, so that it opens for nothing else.
  A certificate trusted anew forgets it.
- **Plain HTTP**:
  no key is made or sent over plain HTTP,
  to an address in the private ranges neither (`plain`,
  D36-A, D26-A, D27-A);
  there the form offers the password alone and says that
  the fingerprint sign-in needs an `https://` address.
- **The prompt**:
  a strong biometric, with the screen lock's PIN as the prompt's fallback on
  Android 11 and later; on Android 8 to 10 the fingerprint alone.
- **One key for the app**, AP MobileApp's D63-A:
  one Keystore key, `massimo.login.app`, requires the prompt for every use,
  sealing included, and seals the app key, 256 random bits,
  kept sealed beside the logins;
  each server's login is sealed under the app key in software (AES-GCM),
  bound as above, so that it still opens for its own server alone.
  A prompt opens the app key for one step:
  keeping a login, opening one, turning one off, or Forget all,
  which opens every login it needs with it;
  the step's end drops it, its bytes cleared, and so does the app closing.
  Keeping a login asks once, as before:
  the app key opened, or made the first time, so "ask for the fingerprint,
  then keep" is one step.
  One keep at a time makes it:
  a second keep while the first one's prompt shows is answered as dismissed.
  When the app asks is each server's own choice (`ask`), not the Keystore's.
  The cost: for its step, a prompt passed for one server gives what opens
  every server's login, in the app's memory;
  every opening still asks, and a copy of the files opens nothing.
- **A login kept before the app key** keeps its own Keystore key,
  `massimo.login.<id>`, and its own prompt until it is turned off,
  forgotten or kept anew; nothing is moved at the update,
  which would take a prompt per login.
- **A key the phone takes back**:
  on Android 8 to 10 a fingerprint enrolled later invalidates the Keystore key;
  from Android 11, where the PIN opens it as well, it does not (D35-A).
  Turning the screen lock off invalidates it on every version.
  Where the app's key is taken back,
  every login under the app key is forgotten at once,
  each with its key left by its id (D57-A),
  as each went one by one before, and the next keep makes a new app key;
  where a login's own key is, that login is.
  The form then offers the password.
  Only the Keystore saying so counts, a bad tag or the key invalidated:
  any other failure of an opening (a key user not authenticated,
  an operation pruned) forgets nothing, and the step fails.
- **Version 1's switch**, "Ask for my fingerprint or PIN", is gone:
  a server that had it on starts without a kept login and with its session forgotten.

## Testing

The pytest suite of `tools/ui-test/` covers the connect page with a fake
bridge in `test_connect.py`, put into the page by Playwright's
`add_init_script` as the token is (`tools/ui-test/README.md`):
the page holds no code for tests.
The same fake bridge checks the server's page's `token` and `setToken`,
the sign-in form's login by fingerprint and its "Cancel",
the Cube choice's "Select server", Sign out to the list,
and the self-signed notice left out there (`test_tls.py`).
On a server's page, its `login.status()` answers the test's `key_id` and `server`,
and its `setToken` revokes the test's `revokeAtSignIn` at the server with the
new token before it answers `{revoked}`, as the app's check does;
its `setToken` and its `login.fingerprint()` keep the token
and end at the server the session it replaces, as the app does,
a key the server refusing to end.
Its version 3 records the sessions' calls and the settings' as it does the others,
and answers them from the test's configuration;
its version 4 keeps a server's `unrevoked` and turns a kept login off as the
app's `Revoker` does when Turn off, Forget all or Remove runs:
revoked where the server answers and is not `unrevokable`,
else left by the id the test's `keys` gives, else forgotten on the phone alone;
it answers `forget`, `forgetAll` and `remove` as version 4 does,
refuses to `open` any other URL than a server's address,
and a session found revokes the keys left there for its user;
its version 5 keeps a server's `unended`:
a session it forgets without reaching the server is left by the id the test's
`sessionIds` gives, `remove` signs out first and answers `sessions`,
and a session found revokes the sessions left there for its user too.
Its version 7 answers `about` with the test's `appVersion` and `canStrong`,
records `exit`, and keeps a login at `keep` as the test's `storeLogin` answers,
a server without a session refusing it; its `contract` 6 leaves those three out,
an app before version 7.
Its `open` answers a tap at a server with a kept login with the test's `openLogin`,
as a prompt, and `{signIn: true}` at once;
a server's page has `openServerSettings` and `openAppSettings`,
whether the test configures a login or not,
but where its `appEntries` is `false`, an app before version 5.
Each adapter tests its own side: Block 3 for Android, Block 9 for iOS;
Android's JVM tests (`app/android/app/src/test/`) cover the sessions' check,
sign-out and Turn off's revoke against a fake server, a tap's rule,
row for row (`OpeningTest.kt`),
and what an opening withholds on leaving for the list and of a page's `null`
(`OpenedTest.kt`), Turn off and Forget all on every path,
the app key over a fake Keystore (one prompt a step, Forget all's included,
none more once dismissed, its drop, a login kept before it,
a key taken back and a failure that is none, two keeps at once),
the keys and the sessions left and their revoke at the next session,
a session replaced ended, Remove's sign-out, a key's own revoke,
the certificate's details, the address a server opens at at the start,
the app's settings,
the merged manifest (AP MobileApp, D120-A),
which takes no emoji font from Google Play services,
when a return asks for the fingerprint (`ReturnAskTest.kt`),
and where and in what order a search calls the system (`DiscoveryTest`).
