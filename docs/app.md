# The apps

The app for Android is the web UI in a thin native shell
(roadmap item 16); one for iOS is planned (item 17).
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

`internal/server/ui/connect.html` with its bundle `connect-parts.js`,
made by `make ui` from `ui/src/connect.tsx` and `ui/src/connect/`
(typed modules, AP AppPages v2.1, Block 23),
in the server's embed as every other file of the UI,
served at `/ui/connect.html`.
It needs an Android System WebView of Chromium 105 or later,
the oldest the web UI is known to work in
([ui-internals.md](ui-internals.md), "The plain scripts").
The connect page of the 0.20 line was run in Chromium 105.0.5195 on a computer,
not in a WebView on a phone:
at 390 px, in German, with a fake bridge, with no server and with one:
no warning, the list drew, ☰ opened and Escape closed it,
and no page error, as in a current Chromium;
no server was added and no sign-in was tried there.
In an older WebView the connect page stays empty
but for the logo and the warning of `browser-check.js`,
which says that it does not load and names what is missing.
The page's model `conn` keeps its data (the servers, their probes, the panels open, …)
in signals underneath (AP AppPages v2.1, Block 24), written whole and never in place
(a server's session too: the list is written with the item replaced by a copy);
its handles to elements and objects stay plain.
`TestStateWrittenWhole` reads a field's writes by the name `conn.<field>`:
a property of an item taken from a field, through `find`, `serverById` or `for … of`,
it does not see, so that review holds those.
Its four sheets, the fingerprint sheet, the move sheet, the question of a link
and the sign-in that confirms a new server,
are parts drawn from signals into `#sheets` (AP AppPages v2.1, Block 25,
`ui/src/connect/sheets.tsx`), with the ids they had as markup (`#fp-dialog`,
`#move-dialog`, `#link-dialog`, their titles, texts and buttons;
`#signin-dialog` since AP AppPages v2.2, Block 31);
they exist once the page has started, as the bridge is found,
and draw a tick after the module asks (`askTrust`, `askLink`, `askMove`).
Its cards are parts too (AP AppPages v2.1, Block 29, `ui/src/connect/cards.ts`):
the Add card, with the servers found and the Add form (`addcard.tsx`),
App settings (`appcard.tsx`) and the server on the phone (`corecard.tsx`),
drawn into the sections `#add`, `#app-card` and `#core-card` of `connect.html`
(their elements exist once the page has started, as the sheets' do;
`#core-card`'s `aria-labelledby="core-h"` names `#core-h`, which the part draws),
with the ids, classes and texts the markup had
(`#add-form`, `#add-address`, `#add-warn`, `#add-msg`, `#found-list`,
`#found-state`, `#search-btn`, `#app-appearance`, `#app-msg`,
`#core-status`, `#core-stop`, `#core-start`);
`#probe-btn` stays in the skeleton.
A browser sees it without the bridge and says so:
a line that the page is the app's, and a link to the web UI.

The shell loads its own copy, bundled from the same `ui/` sources,
never a second copy in git,
among them `connect-parts.js`, which the web UI's bundler makes (`make ui`,
and the app's Gradle build runs it itself, so that it needs Go; below,
"A confirmation on the connect page").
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
  a changed certificate, or "another server answers here":
  a server answers at one of its addresses with another `node`,
  which a tap says in the toast and does not open;
  AP MobileApp v1.7, D164-C),
  the amber badge "http" where the address found is one of plain HTTP,
  the home network's included, and where no address answers
  and every saved address is plain (AP AppPages v2.2, Block 31, D57-A):
  its tooltip, and its name for a screen reader, say that the connection is not private;
  a probe still running keeps what the last one found
  (a server without a CA alone: one with a CA is never reached there,
  "The server's CA"),
  and, in green,
  the user the app is signed in as there (`session`); a tap opens the server,
  the app asking for the fingerprint first where a login is kept,
  as `open`'s rule says (below), a long press opens the row's ⋯;
  a row is the shared list row's head (AP AppPages, Block 14, D27-D;
  `MassimoParts.serverHead` of `ui/src/connect/serverhead.tsx`, which draws `RowHead`,
  below): one button (`button.server-open`) with the servers icon (decorative,
  `aria-hidden`, so that a screen reader reads the name first), the name
  (`.server-name`) and the badges after it on its line, and the address under
  both (`.server-where`, none drawn where it is the name), and, beside it,
  never inside, the row's
  **⋯ menu** (AP AppPages v1.2, Block 12; the shared `Dots`,
  `summary.server-menu-btn`), always the head's right-most item, as tall as
  the row, in place of the cog and the sign-in icon, whose items follow
  what the app holds for the server (D21-A): where a login is kept or a session held,
  **Open as {user}** (the session's user where the app holds both, a name
  longer than 24 characters ending in "…", its title the whole name) with
  the icon of how Open goes, the fingerprint where the phone asks first,
  the key where a kept login opens at once, the person where a held
  session does (the server's `opening`, below; an app before it gives
  none, and the item has a blank place in the icon's), and **Sign in
  another way…**, which opens the server at its sign-in card, without the
  prompt (`open` with `{signIn: true}`); with neither, **Sign in…**, as
  the row's tap; **Sign out** where a session is held (the session
  ends, a kept login stays), **Forget login…** where a login is kept (no
  icon; Block 4's question, from the ⋯); **Stored logins**, **Server
  info** and **Settings**, the settings panel at its Login, Info or
  Connection tab; and **Remove server…**, a warning from the ⋯ (below).
  A failure of Sign out, Forget login… or Remove from the ⋯ goes to the
  toast, red, and the ⋯ turns while the request runs.
  It runs one action at a time, so while it turns every item that would start
  a second one is off: **Open as**, **Sign in**, **Sign out**,
  **Forget login…**, **Remove server…** and the server's pages;
  **Stored logins**, **Server info** and **Settings** stay on
  (AP AppPages v2.2, D52-A, D54-A).
  A question asked from the ⋯ goes as the ⋯ is opened again, unanswered;
- **the page links** in the Servers card's head (AP AppPages v1.1,
  Block 11): **Servers**, **Add server** and **Settings** (the app's own
  settings, where the app has `settings`), each with its icon and its name,
  as the server page's settings pages (docs/ui-internals.md, `PageLinks`), the icon
  alone below 900 px but for the page shown.
  The page shown is filled and marked current; the first page is Servers
  once a server is saved, Add server while none is.
  Only the page shown has its content: the list with ↻ for Servers, the
  Add server card, the Settings card, each without a title of its own and
  without ×; a click on a link takes the page shown, the focus staying on
  the link.
  Back on Add server or Settings shows the first page (below);
- **the list's ☰**, in the header at the logo's right,
  where a server's page has its ☰ (D90-A): first the app's version (`about`,
  version 7), Massimo's mark and the build's version with its copy icon,
  a tap on either copying it whole and closing ☰ (the same row as a server's
  ☰ and the sign-in card's, `VersionRow`); then
  **Sign out of all**, where there is a server, which asks first too;
  **Forget all stored credentials**, where a server has a kept login,
  which asks first, in a box under the ☰,
  and forgets every kept login as **Forget login…** does,
  its toast naming the servers that keep a key,
  left to revoke at the next sign-in or listed at the server alone;
  and **Exit** (`exit`, version 7, Android),
  which ends the app as a swipe from the recent apps does:
  the sessions held in memory dropped,
  each one recorded as held ended by its revoke code at the next start's contact,
  nothing sent to a server, the app out of the recent apps (D91-A).
  Closed, it opens at ArrowDown and Alt+ArrowDown too,
  the focus on its first entry;
  the arrow keys move between its entries,
  and the version's copy text and icon are reached by Tab alone,
  as in a server's ☰ (docs/use/web-basics.md; AP ServerLimits, D16-A).
  It is the shared `Dropdown` (AP AppPages v1.1, Block 6; "The list's ☰"
  below): a floating box, closed by Escape, by a click outside and by Back;
  with no server and an app before contract version 7 it holds nothing and
  has no button.
  Add server and App settings are page links, no longer entries of the ☰.
  ↻ stays beside the links, on the Servers page alone; pulling the list
  down in the app, at its top, does what ↻ does (the event `refresh`,
  version 7);
- **add a server**, the page of the Add server link, the first page while
  the list is empty, without title or × (the link names it), shown until a
  server is added or another page is chosen:
  the servers discovery finds as they arrive,
  its search started as the card opens, or an address typed (`host`,
  `host:port` or a URL); the probe,
  then, for a certificate of the box's CA that the phone cannot check,
  the sign-in that confirms the server ("The sign-in at a new server"),
  and for a certificate of the server's own the comparison in the same sheet;
  the address's field takes no focus,
  so that a phone's keyboard stays closed until the field is touched;
  the field also takes the link that adds a server,
  and a tapped or scanned one opens the app at the same question,
  "Add this server?", with the name and the addresses as the link gives them
  ("The link that adds a server");
- **the messages** at the page's foot, the web UI's (`showToast`,
  docs/use/web-basics.md, "Toasts"; `MassimoParts.toast` of the apps' bundle),
  saying what an action came to: a server added, saved or removed,
  one that does not answer, or at whose addresses another server answers,
  a certificate not trusted, a failure as an error;
  they show as a few previews over a pile that counts them by kind,
  an error staying until closed
  and the others going once read, at the default reading speed, medium,
  since the app's page has no settings of its own,
  and over a box that is open, such as the fingerprint sheet,
  where the column stands in the box (docs/use/web-basics.md, "Toasts");
  a tap or the keyboard opens the pile to show every message,
  a swipe to the right closes a card,
  and "Clear all" asks which kinds to clear (docs/use/web-basics.md, "The open pile");
  one says that a server does not answer for each server,
  put again in its place when asked again,
  and a probe that finds the server takes it back.
  An address typed that is not one is said under the field, a hint
  with neither × nor end that the next try takes back,
  and a server's open settings and App settings keep their own line
  (the web UI's result line, `MassimoParts.result`,
  docs/ui-internals.md, "Signs, texts and buttons"),
  an error with a × that stays until it is closed
  or the settings are left;
  in App settings a save that works takes it back too,
  in a server's settings the same action once it works,
  a failed Store login's line a Sign out as well,
  and Connection's Cancel clears a failed Save's line;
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
    a Save closes these settings when it is done, and not those of another
    server opened meanwhile, and one that fails says so on Connection's line
    while the panel it was started from stays open and can be seen
    (Connection the tab shown, the list the page shown),
    else in a toast naming the server;
    the tabs and the form are drawn by the shared parts
    (`ui/src/connect/connection.tsx`, AP AppPages v1.1, Block 8: `Tabs`,
    `TextField`, `Select`, `Switch`, `FormFooter`; the panel part, below),
    each field a draft of what is kept (`useDraft`): a field the user has not
    changed takes what is kept where it changed meanwhile (a name discovery
    heard, a LAN address found again), no change of the user's; a field the
    user changed keeps the change and says under it that what is kept
    changed, with Take theirs;
    **Remove server** is no part of the panel (D23-A): the row's ⋯ has
    **Remove server…**, whose question says that the server leaves the list,
    and where it answers the phone is signed out there first,
    a kept login forgotten first as **Forget login…** does, and warns of
    a key or a session left;
    its toast names the keys and sessions still valid there;
    **the take-on**, above the form and apart from it by a rule,
    while the last probe found another server at its addresses
    and the app has `takeNode` (version 9; AP MobileApp v1.7, D164-C, F50):
    a form of its own, so that Enter in Connection never takes a server on,
    in the form and style of the sign-in card's Keep it open (`KeepOpen`),
    a part this page does not load:
    the warning first, in bold (`role="note"`),
    that the server may have been replaced or manipulated,
    and that the app trusts it as this server from now on;
    what taking it on ends; the id of the server answering,
    a text that copies itself with one tap;
    a field to enter it into, the line under it saying where it differs;
    and **Take on this server**, off until the field holds that id,
    spaces at its ends aside, Enter with another id sending nothing.
    It calls `takeNode(id, node)`; the list is read again,
    the toast says the server is the one answering there now,
    and the server is probed again.
    A refusal is said under the field, and the server probed again;
  - **Login**, no form, each line acting at once:
    the session the app holds there with its user and **Sign out** (`session`),
    the login by fingerprint with the user's name and **Forget login…** where one is
    kept (`login`), a Sign out or Forget login that fails saying so on this
    section's line while the panel it was started from stays open and can be
    seen (Login the tab shown, the list the page shown),
    else (from the row's ⋯ too) in a toast naming the server,
    that line going once the same action for that server works (a ⋯ run
    among them, a Sign out's too where Sign out of all works and a Forget
    login's where Forget all does), unless it says something else by then
    (a Sign out that works takes that server's failed Store login's line too,
    below),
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
    the dialog is the shared parts' one (AP AppPages v1.1, Block 5), with the
    code of a second factor after the password (`proofSecond`), with its
    note of a clock that differs by more than 30 s from the server's, from
    the step's `skew` (AP AppPages, Block 13 (D25-A)), and the
    one-time code of a user without a password (`oneTimeCode`);
    Cancel, a sign-in through a provider, which the dialog cannot answer at once,
    and a server that asks again keep nothing,
    the line under it saying so in plain words;
    a Store login that fails says so on that line while these settings stay
    open and it can be seen, else in a toast naming the server,
    as a failed Sign out does, that line going once Store login works,
    or once a Sign out of that server does, or Sign out of all,
    which takes any server's: the line speaks of a session the app no longer
    holds (AP AppPages v2.2, D51-A);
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
  - **Info**, no form, in parts, each under its heading (AP MobileApp v1.7,
    D163-A; the Certificate section before it), their facts drawn by the
    shared list `KvList` (Info is a part, `ui/src/connect/infosection.tsx`,
    AP AppPages v2.1, Block 27), each value in an element of its class
    (`.server-version`, `.server-node`, `.cert-subject`, `.cert-fp`, …):
    - **Server**:
      the version the last probe found the server at (the probe's `version`),
      and its id, the `node` saved for it,
      which the server's Maintenance shows as its node;
      wherever the server's row has the badge "http" (the address found plain,
      or no answer and every saved address plain; another server answering too),
      a line that it is not private;
      where it does not answer, the id saved,
      and that the version is unknown until the server answers;
      while another server answers at its addresses (D164-C),
      a line that says so, the id saved and the id of the server answering,
      each labelled as the certificate's two fingerprints are,
      and the version of the one answering;
      a probe still running keeps what the last one found;
    - **Certificate**:
      the certificate of an HTTPS address in use, in place,
      its address, subject, issuer or "self-signed", names, validity,
      SHA-256 fingerprint and since when it is trusted (`trusted_at`);
      where the app pins the server's CA, or the certificate is one the box's
      CA signed, the fingerprint of the CA's key, with its copy icon, and,
      where the probe saw the CA, what it may sign for: its name limit, and
      what that leaves out;
      the name limit describes the CA, not a limit the app keeps:
      the app, where it pinned the CA, takes any certificate this CA's key
      signed, whatever its name, since `CaTrust` and `PinningTrustManager`
      check signature and dates and no name there (AP ServerTrust, D2-D),
      so that the limit is for browsers and protects nothing inside the app;
      each fingerprint, also the old and the new one of a changed
      certificate and the pinned one, with a copy icon beside it that copies
      it with its colons;
      until a probe has answered,
      that the certificate shows once the server answers;
      where the certificate changed, the one trusted and the new one;
      where the server does not answer, or another server answers there,
      the fingerprint pinned and since when, or where none is,
      that the certificate shows once the server answers; over plain HTTP,
      that there is none.
    - **Add to the Android app** (version 12),
      after the certificate, a fold shown while the app holds a session
      at a server that answers: opened, it asks for the link and its code
      (`appLink`) and shows both, the link with its copy icon,
      not to be followed from here;

  Back or ✕ while Connection differs from what is kept shows Connection and asks
  there once (D93-A, below);
  the other ways the settings close (another server's ⋯ opening its own,
  a tap on a row) close them without asking;
- **App settings**, the page of the Settings link, without title or ×:
  **Appearance**, as the phone,
  light or dark,
  for the list and for every server's page whose own appearance is "as the
  system" (`settings`),
  disabled until that call has answered or failed;
- **One sheet at a time** (AP AppPages v2.2, Block 33): the four sheets,
  the fingerprint sheet, the move sheet, the question of a link and the sign-in,
  are asked in one queue (`ui/src/connect/queue.ts`, `sheets`).
  A sheet asked while another is asked or open waits, in the order asked,
  and opens when the open one has closed, whichever way
  (its buttons, Escape, Back); its ask settles as it always did,
  and every ask's promise settles, so that a link's flow never stays stuck.
  The question of a move keeps its rule and never queues:
  it is not asked while another sheet is asked, open or waiting,
  and asked again at a later discovery.
  The question of plain HTTP for a new server, which the move sheet asks too,
  waits its turn like any other.
  The open sheet shows what waits:
  a frame behind it for each, two at most, as the message pile's front card
  has them (`PileFrames`): the sheet is an opaque card (`.sheet-card`, in the
  dialog's flow, so that it scrolls with the text) over the frames, and only
  their steps show, 6 and 12 px, above it and to its right.
  A modal dialog clips what lies outside it, so the room is 12 px of the
  dialog's own padding, which the dialog takes as a sheet joins:
  the open sheet grows by those 12 px above, and is 12 px wider where the
  window allows, so that its text keeps its column; on a phone, where the
  dialog is at its maximum width, the column is 12 px narrower and a text may
  take a line more (a language with long words does); and the
  line, "One more question is waiting." or "N more questions are waiting.",
  appears under its buttons, a polite status
  that is in the page's tree while it is empty,
  so that a screen reader hears one that joins
  (`SheetWait` of `ui/src/shared/sheetwait.tsx`,
  which the sheets' part draws into each sheet, `ui/src/connect/sheets.tsx`;
  the keys `connect.sheetWaits.*`).
  Nothing waiting, a sheet is as it always was.
  The frames pulse once as an ask joins the queue, and not at all where
  `prefers-reduced-motion` asks for less (the page has no setting of its own);
  nothing blinks steadily, and the sheets are not switched between;
- **Back**
  (Android; AP AppPages v1.1, Block 3, in place of the history entry of
  v1.0): the page keeps no history entry of its own.
  It tells the app, through `backOpen(open)` (version 10), whether anything is
  open that Back closes: a floating box (a question, the ☰, the password's
  dialog, a box of the shared parts), a dialog (the fingerprint sheet, the
  move sheet and the link's question, a sheet that waits included: parts of the page,
  `ui/src/connect/sheets.tsx`), a panel (a server's
  settings, a page other than the first: Add server or Settings, which Back
  closes by showing the first page: Servers once a server is saved, Add
  server while none is);
  it tells it when that changes, and once at its start.
  While the list is shown, the adapter's back callback is on exactly while
  the page says so, and sends the event `back`, never `web.goBack()`
  (`MainActivity.followBack`, which `doUpdateVisitedHistory` and `onPageFinished`
  leave to that state; it is reset to closed at each `onPageStarted`):
  with something open Back never leaves the app, and with nothing open it does.
  The page closes the top layer at each `back` and tells its state again:
  the sheet that is open, as its Cancel does (the fingerprint sheet's, the
  move sheet's Not now, the link's, the sign-in's, which is held while the app
  checks the server), the next that waits then opening
  ("One sheet at a time"), before the rest;
  then a floating box, among them the password's dialog (Cancel's close) and
  the ☰, as Escape closes it (`MassimoParts.closeTop`), the panel under it
  staying (D3-A), and a box held, its Yes being sent or a one-time code shown
  that is kept once (the password's dialog), staying open, the app staying
  (D13-A); then the panel opened last.
  A server's settings whose Connection differs from what is kept show Connection
  and ask once, in the shared box under the panel's **×**, a warning with the
  focus on **Stay**, which keeps them (D93-A, D14-A), or **Discard**; a second
  Back, with the question open, is its Stay: the question closes, the settings
  stay with their changes.
  On a server's page (AP AppPages v1.4, Block 15; F1 to F3, D29-A) the
  callback is on for every server's page (`shown` a server's origin, also
  where nothing is behind it: the server opened at the app's start), off
  where nothing is shown yet.
  The app first asks the page, `web.evaluateJavascript` with the script
  `window.MassimoParts && typeof MassimoParts.closeTop === "function" ?
  MassimoParts.closeTop() : false`, one ask at a time, a late answer dropped by
  a sequence number: `true` ends the Back (the ☰, a question or a dialog
  closed, or a held box found, which stays open; the page's `closeTop` is the
  web page's own, so a server of an older version answers `false`);
  any other answer, or none within 1 s, goes on to the step.
  The step goes back in the WebView's history where the page before the
  current one is of the server's origin (a page of ☰ pushes its own entry);
  where it is the list, or there is none, the Back would leave the server: the
  first shows Android's toast "Press Back again for the server list" and arms
  for two seconds from the answer, a second Back within them (timed at its
  press) leaves, back into the list or, with none behind, loading it;
  any change of the history and a Back that closed something disarm, and a
  newer toast cancels the older.
  After three `true` answers in a row, each within two seconds of the one
  before, Back skips the ask while Backs keep coming within two seconds of the
  one before, so that a page that always answers `true` cannot trap the user
  (`ServerBack`);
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
- **"Run the server on this phone"** (within version 13; AP MobileApp v2.0, Block 7),
  a card where the bridge has `core` and none without it,
  in three places and no other (AP MobileApp v2.7, Block 28, D215-A):
  on **Add server** while the status's `mode` is `off`
  (no add-on, no owner and no status read yet among them),
  on the **Settings** page,
  and in the tab **Server** of the phone's own server's settings
  ("A server's settings").
  Whether Add server shows it is judged as that page is shown,
  so that a mode chosen there does not take the card from under the finger.
  There is one card, `#core-card`,
  which moves between the three places, so that its ids stand once
  (`ui/src/connect/cardplace.ts`),
  and leaves a closing panel before the panel goes.
  The server on the phone runs in an add-on app of its own, **Massimo Server**,
  and `core` is there where that app is installed,
  or where the app's flavour is not `play`
  and the phone's `Build.SUPPORTED_ABIS` has `arm64-v8a`:
  - **the add-on**, where the status's `addon` is not `ok`:
    the state line says which way it is not, naming Massimo Server,
    and no mode, switch, hint or way to the server shows:
    `absent`, that the server is an add-on app to install;
    `untrusted`, that it is not signed as this app is, so the app does not use it,
    that to use it one removes it and installs both from the same source,
    and that removing it loses the server on this phone with everything in it;
    `update_addon`, that Massimo Server is older than the app needs;
    `update_app`, that it is newer than the app, which is to be updated;
    `unreachable`, that it does not answer.
    **Get the add-on** (`core.install()`) stands beside the line
    for `absent` and `update_addon`;
  - **the mode**, three radios, `off` ("Off, the app is a client only", the
    default), `foreground` ("While the app is open") and `permanent`
    ("Always, in the background"), whose choice calls `core.setMode`;
    `permanent` first asks in the shared floating box
    (Massimo Server keeps a notification, Android may ask to allow its
    notifications and to leave it out of battery saving, the Cube accepts one
    client while the phone holds it) and calls `setMode("permanent")` only at
    its Yes: Cancel, Escape and a click outside change nothing;
  - **Finish setting up** (`core.setup()`), with a line that Massimo Server is
    not running in the background yet, under `permanent` where `needs_setup`;
  - **Start when the phone starts** (`boot`), under `permanent` alone, and,
    under it, a plain hint for each of `notifications` and `battery`, which are
    Massimo Server's, that the status gives as `false`
    (none where the field is absent): the card has no button for them;
  - **Other devices may connect** (`lan`), under `foreground` and `permanent`,
    whose text says that the server speaks TLS
    with this phone's own certificate authority
    and is added on another phone by its link, which the server's own page gives
    (`appLink`: its entry in the list, its settings, Info,
    once the app holds a session there);
    the status has no `ca_fingerprint` and no `link` for it;
  - **the server's owner** (D205-C), who is made here:
    a mode that runs the server, chosen while the status's `owner` is `false`,
    first opens the dialog "The server's owner"
    (`MassimoParts.phoneOwner`, `ui/src/connect/coredialogs.tsx`:
    a name and the password twice, checked as the web page's forms check them,
    `core.createOwner`),
    and sends the mode once one is made, `permanent` asking its question after;
    Cancel, Escape and Back make none and leave the mode as it was.
    A mode kept without an owner
    has **Create the owner** beside a line that says so;
  - **Forgot the password** (D206-C), where `owner` is `true`, in every mode,
    beside "Whoever holds this phone unlocked can reset any user's password
    and turn that user's second factor off.":
    the dialog lists the server's users (`core.users`)
    and takes a new password (`core.setPassword`),
    with the switch **Also turn off the second factor**, off unless switched,
    and shows once the one-time code that a second factor turned off leaves
    (Escape does not close it then),
    a new one for a code lost, where the switch is on once more.
    The app asks for no screen lock first;
  - the notice that the Cube takes one connection at a time,
    which the phone holds while the server runs,
    and, under `foreground` and `permanent`,
    that every app on the phone can reach the server at `127.0.0.1`
    and that only its sign-in protects it
    (the loopback is the phone's, "The server on the phone", Limits),
    and what a lost phone, or Massimo Server removed from it, loses
    and what keeps a copy of the server away from the phone,
    in words, with no link (the app has no user manual
    in it): a backup target, set up in the server's own pages (Maintenance →
    Server backups), since the app cannot save a backup file yet, and that the
    server's users and their sign-ins are not restored from such a backup on
    a phone ("The server on the phone", Limits);
  - **the state**, under the notice, a line in the colours of its own classes,
    neither green nor red, with no × and no end (`plain`, docs/ui-internals.md, "Signs,
    texts and buttons"), like the search's state under "On this network":
    "Starting…" while `starting`, "Running at …" with the host of `url` while
    `running`, "Stopped: …" with `error`, else "Not running."; where
    `status()` fails it says that the state cannot be read and the card's
    controls stay off until a `core` event gives a status;
  - **Open this phone's server**, beside the state while the core runs:
    opens the saved server whose address is `url`,
    else the entry of the same server saved at another address
    ("The server on the phone", "On its own phone"),
    or first adds it through the Add card's own path
    (`probe`, then `save`), named "This phone" in the app's language, and
    opens it as a tap in the list does; no call of its own. It is added with
    no question: the server's address is `https://127.0.0.1:8099/`, and the app
    pins its certificate authority by the key the add-on names ("On its own
    phone").
    The app opens that address, and sends it anything, only where the add-on
    says the server runs there.
    On this phone that server is offered for adding under no other address
    ("The server on the phone", "On its own phone").

  A change the card sends shows the value chosen until the answer; another
  change meanwhile is drawn back and sends nothing, and a call that fails says
  so in the toast, in the adapter's words, the card showing the state as it
  was.
  The answer is drawn only if no event and no reading drew the card since the
  call was made: the adapter takes the answer's status on its own thread and
  posts it later, and the event it posts as the core moves may come first, so
  that an answer of "starting" would otherwise stand over a "running" that
  came before it; the card then shows the event's state.

The texts are the web UI's, `connect.*` in `ui/i18n/<lang>.json`;
the language is the phone's, as `auto` is in a browser.

### A confirmation on the connect page

The page's code is one bundle, `ui/connect-parts.js`:
its own modules (`ui/src/connect/`) and the web UI's floating box and its
confirmation (`ui/src/shared/`, docs/ui-internals.md, "How the page is built"),
bundled by `make ui` from `ui/src/connect.tsx`, with no region of the web page,
and by the app's Gradle build, which runs the bundler before it copies the files
(AP Dropdowns v1.2, Block 6).
The page's modules reach it as `window.MassimoParts.confirm(from, question)`:
a box under `from`, an element of the page, which stays where it is,
its right edge with that of `from`, with Cancel and the action.
The action gets the focus where that is on `from`,
on an item of the menu `from` opens, or nowhere;
a question asked once the user has gone elsewhere,
as after a read the page waited for, leaves it there.
Escape, a click outside and another box opening are Cancel,
and the second click of a double click presses nothing.

| `question` | |
|---|---|
| `text` | the question |
| `yes` | the action's label |
| `no` | the label of the other button, Cancel where not given (D4-A, "Stay" for the unsaved settings' question) |
| `focusNo` | true gives the other button the focus as the box opens, in the action's place (D14-A) |
| `kind` | `"normal"` where not given, `"warning"` with an amber mark, `"error"` with a red one |
| `onYes()` | the action: its button turns, and nothing closes the box, until the promise it returns has settled; the box then goes |
| `onNo()` | where given, told once the box has gone without the action |

An element whose question is open or whose answer is still being sent
is not asked again.
A menu's question is asked from the menu's button, its `summary`,
since its items are hidden once one is chosen;
opening the menu again takes the question back.
The box draws the symbols `mark-warn` and `mark-x`, which `connect.html` holds,
and the sprite holds the icons of the shared parts the page may take
(`icon-eye`, `icon-eye-off`, `icon-dice`, `icon-info`, `icon-help`,
`icon-check`), copied exactly from `index.html`;
a Go test keeps each symbol both pages hold equal and each name in the
bundle a symbol of the page.

The bundle takes no global of the web page's scripts, those that `connect.html`
does not load: `make ui` and the app's Gradle build refuse to build one that
does, naming the global and the files that mention it
(`tools/uibundle/README.md`, "The guard"), so that no app goes out with a page
that broke at load.

The page asks through it all its questions (AP AppPages v1.1, Block 4),
each a warning, from the element that asked:

| Question | From | Yes | Other button, focus |
|---|---|---|---|
| Remove server… | the row's ⋯ `summary` (AP AppPages v1.2, Block 12) | Remove | Cancel; the action |
| Forget login… | its button in the Login section, or the row's ⋯ `summary` | Forget login | Cancel; the action |
| Forget all stored credentials | the ☰'s `summary` | Forget all stored credentials | Cancel; the action |
| Sign out of all | the ☰'s `summary` | Sign out of all | Cancel; the action |
| Unsaved settings | the panel's `×`, also where Back asks | Discard | Stay; Stay (D14-A) |

Sign out of one server asks nothing.
The question of a Forget login lives beside its button, or beside the row's ⋯
where it was asked from there: a redraw of the Login section that removes the
button (the part draws it from the page's model) takes the box with it.

The handle holds three entries more, which Back reads (AP AppPages v1.1,
Block 3; "Back" above): `MassimoParts.open()`, the number of boxes open that
are still in the page (a question's box, and a modal dialog of the shared
parts, `Modal` and `PageModal`), a stale entry whose box has gone not counted;
`MassimoParts.closeTop()`, which closes the box opened last as Escape does,
the focus given back as Escape gives it, a held box staying open, and says
whether there was one; and `MassimoParts.watch(fn)`, which calls `fn` whenever
a box opens or goes and returns the function that stops it.

One entry more, `takeOn`, draws the take-on of another server (AP AppPages v1.1, Block 7):
`MassimoParts.takeOn(host, { n, node, onTake })` draws its form in `host`, an
element of the page, the shared `TypedConfirm` (docs/ui-internals.md): the warning, what
taking it on means, `node`, the id of the server answering, as a text that
copies itself, a field to enter it into, and Take on, off until the field holds
that id, spaces at its ends aside, the line under the field saying where it
differs.
`n` numbers the form's ids; `onTake(node, taken)` is called with the id typed,
where Enter or Take on is pressed with it, and returns a promise: where it
fails, the form says `connect.takeOn.failed` with the error under the field;
`taken()` empties the field and that line once the app has taken the server
on.
Drawn again with another `node` the form keeps what is typed;
`MassimoParts.takeOn(host, null)` takes it away.

Another entry, `toast`, is the messages at the page's foot (`shared/toast.ts`;
AP UiCleanup): the list is drawn into the page's `#toasts`,
and the page's modules reach it through `showToast` of `components.js`
(docs/use/web-basics.md, "Toasts").

Another entry, `askPassword`, is the password's dialog (AP AppPages v1.1,
Block 5): `MassimoParts.askPassword(params, host)`, the shared dialog of a
server's page (`shared/passwordask.tsx`) for a refusal `password_needed`'s
`params`, which resolves to `{proof}` or `null`.
The page's `<div id="password-ask">` holds it, drawn at the first ask,
outside `div#page-root`, which holds the rest of the page
and is inert while the dialog shows:
the dialog is modal but not in the browser's top layer
(`PageModal`, `shared/dialog.tsx`),
so that a password manager's icon and entries,
nodes an extension adds to the body, are not hidden behind it.
The `host` is the page's end of the dialog (`shared/host.ts`), made for the
server and the address Store login uses: `prove` makes the OPAQUE proof, a
pending step going to the dialog's code form (`second`); `send` takes the
step's code (`proofSecond`: the proof, or a further step; a wrong code rejects
`2fa_wrong` with its `params.tries`); `factor` and `oneTimeCode` are the bridge's
calls of the same names. Its ways are `password`, `provider` (which says to
sign out and in again), `none` and `code`, not `first`: the server's first
password is set on a server's page.
`MassimoParts.reveal(on)` sets whether the dialog's password field offers its
eye, and the page calls it before each ask (AP AppPages v1.4, Block 18).

### The list's ☰

`MassimoParts.menu(host, actions)` (AP AppPages v1.1, Block 6;
`ui/src/connect/listmenu.tsx`) draws the list's ☰ into `host`, an element of the
header at the logo's right (`#list-menu`), with the shared `Dropdown`,
`MenuItem` and `VersionRow` (docs/ui-internals.md), and returns a handle: `show(state)`
says what it holds, `{version, signOutAll, forgetAll, exit}`, the app's
version (`""` for none) and which entries do something now; the page tells
it at each `renderMenu`, which `followMenu` calls as the version or the servers
are written.
`actions` are what the entries call (`signOutAll`, `forgetAll`, `exit`); the
two that ask do it in the shared box under the ☰'s summary
(`MassimoParts.confirm`).
An entry that does nothing now is not drawn, and a ☰ with neither a version
nor an entry draws no button.
The version row copies the whole version, named "{version} (the app's
version)", and closes the ☰ with the focus back on its summary, "Copied" said
at the window's foot.
The ids stay: `servers-menu` (the details), `menu-version` (the version's
copy text), `menu-version-sep`, `menu-sign-out-all`, `menu-forget-all` and
`menu-exit`; the emulator's tests read them.
The handle's `button()` gives its summary, where the focus goes back to and
the questions are asked from.

### A server's settings

`MassimoParts.settingsPanel(host, options)`
(AP AppPages v2.1, Block 27; `ui/src/connect/settingspanel.tsx`)
draws a server's settings panel into `host`, the panel's element
(`div.panel.server-panel`, which the page makes with its focus and its
`aria-label`), and gives the handle of Connection's form (`conn.form`).
The panel is one part, which follows the page's model it draws from
(`servers`, `probes`; AP AppPages v2.2, Block 35); a server that is gone
from the list leaves the panel as it was last drawn:

- **the head**, `.server-panel-head`, with the server's name
  (`.server-panel-title`) and the labelled ✕ (`.server-close`), which closes the
  panel as Back does;
- **the tabs** are `Tabs`: the classes `page-link server-tab`, `current` for
  the one shown, `data-tab`, the ids `server-tab-<n>-<key>` and the
  `aria-controls` of their section; Connection's carries the "changed here"
  disk while the form differs, Login's a dot while a key or a session is left;
- **Connection** is the section `.server-section[data-section="connection"]`,
  its `hidden` class set as the other sections' are (EmulatorTest's `section`
  clicks the tabs and reads the sections as before), holding the form
  `.server-connection`: `TextField`s for the name and the two addresses, a
  `Switch` for Open at start and one for notifications where the app has push,
  a `Select` for when the fingerprint is asked, the line `.server-msg`,
  `FormFooter` with Cancel and Save (`connection.tsx`, AP AppPages v1.1, Block 8);
  above the form the take-on of another server (`.server-take-on-host`, while
  one answers at the server's addresses and the app can take it on);
- **Login** and **Info**, below;
- **Server**, a fourth tab after Info, for the phone's own server alone
  (AP MobileApp v2.7, Block 28): the entry kept at the loopback address at port
  8099, or with the node that server answered with and no other CA than it
  showed, where the bridge has `core`. It holds the card of "Run the server on
  this phone" (`.server-core-host`), moved there and back as the panel opens
  and closes; Back, the focus and an open question of the card work there as on
  the pages;
- **the options** are Connection's (`kept`, what the app keeps now; `asks`;
  `push`; `n`, the panel's number; `tab`, the tab shown first: the panel opens
  at a tab given, the way in of a row's menu; `pick(key)`; `save()`) and the
  panel's: `id` (the server's), `take(typed, taken)` and `close()`;
- **the handle** it returns has `kept(k)` (the app keeps these now: a field not
  changed follows them), `differs()`, `values()` (the fields, the texts
  trimmed), `say(text, ok)`, `show(key)` (the tab and section shown: the part
  hides and shows the sections as it draws), `left(on)` and `destroy()`, which
  takes the whole panel off the element.

What stays is patched in place as the data changes, so that a field being
typed in keeps its value, caret and focus, the focus stays on a button and an
open question stays open through a redraw (the focus is lost only where the
row itself moves in the list); only the link's fold is made anew
for another session or address (it asks the server as it opens, once, until
the server has answered); a Certificate waiting for a probe keeps what was
drawn; the take-on's form stays while another server answers, with what is
typed in it.

The Login section is a part too (AP AppPages v2.1, Block 26;
`ui/src/connect/loginsection.tsx`), which the panel part draws into the
section's `.server-facts`; it is drawn from the page's model (`servers`,
`probes`, `can`) and follows it, with the same classes and texts:
`.server-session` and Sign out, `.server-login-kept` and
Forget login, Store login, the clock note, `.server-key-left` with
`.server-key-show`, `.server-session-left`; the section's line `.server-msg`
is the part's, written by `showResult` and let go of with the panel.
Info is the part `ui/src/connect/infosection.tsx` (Block 27): the Server's facts
(`.server-node-facts`), the Certificate (`.server-certificate`, with `.cert-ca`),
and the link's fold (`.server-app-link`), their lists the shared `KvList`.
The page's modules (`settings.ts`) keep the logic: opening and closing the
panel (`toggleSettings`, `showSection`), saving (`saveSettings`, which takes the
draft through the handle), what the form is told of what is kept (`fillFacts`),
the take-on (`takeOn`) and the link asked of the server (`askAppLink`).

### A server's row

A server's row draws the shared list row's head (`RowHead` of
`ui/src/shared/listrow.tsx`, AP Dropdowns v1.5, Block 19; docs/ui-internals.md;
AP AppPages, Block 14, D27-D):
`MassimoParts.serverHead(host, actions)` of `ui/src/connect/serverhead.tsx` draws
`RowHead` with `main` `"button"` as elements, for
the ⋯'s items keep their icons, `busy` and the hand-over of the row; the page
gives it the name, the address (`""` where it is the name) and the badges as
data (`{kind, text}`).
The servers icon is given no `iconLabel`, so that `RowHead` draws it as
decorative (`aria-hidden="true"`, no role, `title` or `aria-label`;
AP Dropdowns v1.5, Block 19, D60-A):
the button's name begins with the server's name, not with a word for the
icon, and axe finds no image without a name.
The list is a part (`ui/src/connect/serverlist.tsx`, AP AppPages v2.1, Block 28)
drawn into the empty `#server-list` of `connect.html`: `renderServers` hands it the
servers in the order of their names and what each row's head holds, and it keeps
a row by its server's id; the page has no `<template>` for the row.
The row stays `li.server-row` with `div.server-head` for the head and the
settings panel after it, and the Android tests read the classes they read
before: `.server-row`, `button.server-open`, `.server-menu-btn` and
`.server-menu-<item>`; `.server-name` and `.server-where` stay for the UI tests
and the styles.

**What cannot work together** is said on the row before the server is opened
(AP AppPages v1.4, Block 22, D30-A): the probe's `app_min` above the app's
number (`massimo.version`) puts the badge "Update the app" (warn) beside the
state's, and a feature the app needs (`APP_NEEDS` of
`ui/src/connect/probe.ts`, empty until the app starts to need one) that
`features` lacks puts "This server is too old for this app";
Server info says the same in a line (`.server-app-old`, `.server-too-old`,
the missing features named).
Only a server that answered says it, and a tap still opens the server: the
message never blocks.
The server's own page says it too, in the app alone, from the `min` of the
`/healthz` answer it reads at each look (docs/use/web-basics.md, "The app is older than
the server needs").

**A signed-in server's ⋯ offers the server's pages** (AP AppPages v1.4,
Block 20, F7, D32-A).
Under its own items and a rule the ⋯ of a server whose session is held and
checked (its `capabilities`, in "A server" below) draws an item for each page of the
server's ☰ that the session may open, in ☰'s order, with ☰'s icons and its
names, as `.server-menu-page-<view>` (`log`, `programmes`, `roomsettings`,
`cube`, `system`, `maint`, `info`, `me`).
A tap runs `open(id, url + hash)` as a tap on the row would with that place,
the opening rule (the fingerprint first where the phone asks) unchanged, and
the server's own page falls back to Rooms for a page the session may not see
and shows the sign-in card where the session was withheld or has ended.
A server with no session held, or whose session has not been checked yet,
shows none and no rule.
The ⋯'s tooltip (`data-tip` on its summary), the tap and the long press are as
before.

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
  within version 7 in 0.18 and 9 in 0.19, AP MobileApp, D162-A).
  `open` carries the `code` `unreached`, the app's own,
  where an address did not answer its check (within version 11).
- **Values are JSON**:
  objects, arrays, strings, numbers, booleans and `null`.
- **`massimo.version`** is the contract's version, the number `14`.
  `refused` of `forget`, `forgetAll` and `remove`,
  and `refusedUnknown` of `remove`, came within version 7,
  with no new number (AP MobileApp, D137-A, D142-A);
  the page tests `forget`'s `refused` and `remove`'s `refusedUnknown` with `=== true`,
  while `refused` of `forgetAll` and of `remove` are arrays of ids.
  `keep`'s `proof`, `proofStart`, `proofFinish`
  and a refusal's `code` and `params` on the `Error` came within version 7 too,
  in 0.18 (AP MobileApp, D162-A),
  and within version 9 in 0.19, whose 8 and 9 were made before them,
  with no new number either:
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
  `forget` answering `left` too, `remove(id, url)` forgetting a kept login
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
  Version 9 adds on the connect page `takeNode(id, node)`,
  the take-on of another server that answers at a saved server's addresses
  (AP MobileApp v1.7, D164-C):
  a call of its own, not `save` with another `node`,
  since the app checks the addresses itself,
  and ends what was bound to the old node, the session held among it,
  which `save` keeps;
  and the page tests for it, offering no take-on to an app before it.
  `login.keep`'s `trade`, a login kept bound answering the session of its key,
  came within version 9, with no new number (AP MobileApp, D165-A):
  the page passes it to every app,
  and one before it answers `true` and keeps the password's session.
  Version 11 (AP ServerTrust, Block 7) adds `probe`'s third argument, `id`,
  and `trust`'s, `added`;
  the probe result's `moved_to`, `moved_for_good`, `ca`, `ca_names`,
  `ca_excluded` and `ca_addresses`;
  `ca_fingerprint` of the server, in `servers()` and in `login.status`'s
  `server`, and `ca_learned` in `servers()` ("The server's CA").
  Version 12 (AP ServerTrust, Block 10) adds on the connect page `readLink`,
  `followLink`, `takeLink` and `appLink`, and the event `link`
  ("The link that adds a server").
  Within version 12, with no new number, a server's page gains `codeTaken` and
  `codeWasTaken`, and `proofSecond`'s `2fa_wrong` may carry `used: true`
  (AP AppPages v1.4, Block 17; "The codes the server took").
  Version 10 adds on the connect page `backOpen(open)`, whether the list's page
  has anything open that Back closes (AP AppPages v1.1, Block 3; MobileApp.D187-A,
  MobileApp.D188-A), and the event `back`, the system's Back sent while it does;
  the page tests for `backOpen` and tells an app before it nothing.
  `proofSecond`, `secondFactor` and `oneTimeCode`, the calls of the password's
  dialog for a second factor and for one-time codes, came within version 10
  with no new number (AP AppPages v1.1, Block 5), as `trade` did for version 9;
  so did the server field `opening` (AP AppPages v1.2, Block 12)
  and the pending step's `skew` (Block 13).
  The server field `capabilities` and `open`'s six page fragments came
  within version 12, with no new number (AP AppPages v1.4, Block 20).
  The probe result's `password_reveal` came within version 12 with no new
  number (AP AppPages v1.4, Block 18).
  The probe result's `app_min` and `features` came within version 12 with no
  new number (AP AppPages v1.4, Block 22).
  Version 13 (AP AppPages v2.2, Block 31) adds on the connect page
  `signInStart`, `signInFinish`, `signInDrop` and `signInSecond`
  ("The password confirms the server").
  Within version 13 (AP MobileApp v2.0, Block 7; no new number, version 13 being
  unreleased) the connect page also has the server on the phone:
  `core.status()`, `core.setMode(mode)`, `core.setLan(on)`,
  `core.setBoot(on)`, `core.users()`, `core.createOwner(name, password)`,
  `core.setPassword(name, password, secondFactorOff)`, `core.install()` and
  `core.setup()`, which replace the `core.start()` and `core.stop()` this table
  named and no adapter had, the status's fields and the event `core` ("The
  server on the phone's status").
  Version 14 (AP Apartments v1.6, Block 16) adds no call for the links:
  `readLink`, `followLink` and `takeLink` answer `invite` and `user`
  for an invitation's link, and `open` takes a server's address with
  the fragment `#invite=…&user=…` or `#user=…` ("An invitation's link").
  Within version 14, which is unreleased, so with no new number, came too
  `front()`, the server on the phone at `https` (the status's `url`) and the status's `ca`
  (AP MobileApp v2.7, Blocks 25 and 26),
  and `core.deleteData` and the status's `deletable` (Block 29).
- **What the number says of a server.**
  A server names the lowest contract version at which its page works as it is
  meant to, `app_contract.min` of its `/healthz` (`AppContractMin` of
  `internal/server`), and the app compares it with `massimo.version`.
  The number is true only while it rises with every app release that changes
  what the app asks of a server or what a page of it needs, not for bridge
  changes alone: bridge changes raise it as before, and so do the app releases
  the rule names.
  The field is read where the TLS is not proven, so it only shows a message
  ("Update the app", below): nothing is allowed, loosened or hidden by it, and
  no step of the app asks it.
- **Where the bridge exists, and with what:**
  - on the connect page, the shell's own origin: every call below
    but `token` and `setToken`;
  - on a server's page, the origin of the address `open` loaded: `version`,
    `token`, `setToken`, `login.status`, `login.keep`, `login.fingerprint`,
    `connect`, `openServerSettings`, `openAppSettings`, `codeTaken` and
    `codeWasTaken` alone, for that server alone;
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
| `save(server)` | the server as saved | adds a server without an `id`, giving it one, or replaces the one with its `id`; keeps `fp` and `trusted_at` as `trust` set them; `start` true turns it off at every other server, and the first server added has it whatever it says; `link_ca` (within version 12), the fingerprint the link named, of a new server only, with no `id` and a `node` no saved server has, and one `linkKey` found a match for (kept once), pins that CA key as one the user confirmed in the same step as the save, and is rejected for any other, nothing saved |
| `remove(id, url)` | `{revoked, keys, refused, refusedUnknown, sessions, local, pending}` | forgets a kept login first at `url`, or at the address that answers where `url` is `""`, as `forget` does (the fingerprint asked once where no session is held), else signs the session it holds out there as `signOut` does (AP MobileApp, D69-A), then forgets the server, its pinned certificate, its session, its kept login and its `unrevoked` keys and `unended` sessions; `revoked`: the login's key was revoked; `keys`: the ids of the phone's keys still valid there, the login's among them where it could not be revoked, to revoke under My profile; `refused` (within version 7, D139-A, D142-A): the ids of the keys among the `unrevoked` that the server refused, left out of `keys`, revoked, ended or given a new secret elsewhere; `refusedUnknown`: the login's key was refused and its id is not known, so no id is named; the page says of both, once, that the key, if it is still listed under My profile at the server, is to be revoked there; `sessions`: the ids of the phone's sessions still valid there (`unended`, the one signed out among them where the server did not end it), until they end 30 days after their last use or are revoked under My profile; `local`: the login's key was not revoked and its id is not known; `pending` (version 6): their revoke codes wait, posted where the app finds the server again at its node, for 90 days at most ("The revoke codes"), a code the server took at the Remove leaving its id out of `keys` and `sessions` |
| `discover(ms)` | `null`, when the search ends; an error where it cannot start (Android: the multicast lock refused, the system's service not to be had) | browses `_massimo._tcp` for `ms` milliseconds (Android `NsdManager`, its calls and the multicast lock's off the main thread, which a page's close does not wait for; iOS `NWBrowser`) and sends a `found` event for each server resolved |
| `probe(urls, fp, id)` | an array of probe results, in the order of `urls` | `GET <url>healthz` of each in parallel, four seconds a request; `fp`, optional, is a certificate fingerprint it accepts beside those the system trusts; `id`, optional (version 11), a saved server's, whose own pin the adapter takes in `fp`'s place, its CA among it, and for which it follows the hand-over, a new key and a redirect ("The server's CA") |
| `trust(id, fp, added)` | `null` | for a server that has no CA, confirmed or learned: pins the fingerprint for the server and notes when (`trusted_at`), and with it the box's CA where the probe saw it sign that certificate (version 11); a certificate trusted at a redirect's target is kept for that address beside the pinned one, unless `added` (version 11) says the server is being added, which takes it as its own too; one the server's pinned CA signed changes nothing, that CA being trusted for it within its dates and never outside them. A server without a CA is then accepted by that fingerprint in `probe` and in the WebView, and a self-signed one with another is refused. A server that has a CA, pinned or learned, refuses every other trust with the `code` `ca_kept` (version 11; D39-D): it replaces, drops, confirms or adds to nothing, and changes nothing ("**No question for a server with a CA**"); `save` refuses a changed `node` of such a server the same way, which only `takeNode` takes, and a new record with the `node` of one: the record for it is that server, which Remove and a new Add replace |
| `open(id, url, opts)` | `true`, or `false` | loads `url`, the server's `lan` or `remote`, in the WebView, or one of them with My profile's fragment that marks a key, `#profile?key=<id>` (docs/use/web-account.md, "My profile"), or with the address of one of the pages of the server's ☰, `#log`, `#programmes`, `#roomsettings`, `#cube`, `#system`, `#maintenance`, `#info` or `#me` (within version 12, AP AppPages v1.4, Block 20; `#programmes` and `#roomsettings` AP HouseSettings, Block 9, which an older app does not offer and refuses, and which a server without those pages answers with its home page; the ⋯ of a server's row opens the server at them, docs/ui-internals.md, "A server's pages in the row's ⋯"), or with an invitation's fragment `#invite=<code>&user=<name>`, `#invite=&user=<name>` or `#user=<name>` (version 14, "An invitation's link"), the code `xxxxx-xxxxx` of `a`–`z` and `2`–`7` or empty, the name percent-encoded, at an `https://` address alone; with it, `opts` `{ca}` (version 14) is the CA key's fingerprint the link named, and the app refuses with the `code` `ca_other` where it holds another key of the server, confirmed or learned; another URL is refused. The server on this phone, at `https://127.0.0.1:8099/`, it opens only where the add-on says that server runs, and else rejects in the app's words (within version 13; "The server on the phone", Limits). For a server with a CA it first has the address show that it is the server's; an `http://` one it asks for its redirect alone, and loads the `https://` address that leads to, with the fragment; where there is none, or the address shows nothing, it rejects, nothing opened and no prompt shown ("The server's CA"). Where the address did not answer that check, it rejects with the `code` `unreached` (within version 11), on which the connect page does as after a page that failed to load: it probes the server again and says that it does not answer. Without `opts`, a tap in the list, it asks for the fingerprint first as the rule of "Opening from the list" says (below, version 5), the prompt titled with the server's name: passed, the page opens with the session held or the one made; cancelled or failed, the page opens with the session withheld for that opening (`token()` answers `null`), so that its sign-in card shows; a kept key the server refuses is forgotten and rejects, as do a key the phone no longer opens and a server that fails the login. With `opts` `{signIn: true}` (version 5) it opens the page so at once, the session withheld and no prompt. With `opts` `{login: true}` it first logs in by fingerprint (below): `false`, nothing opened, where the prompt was dismissed; a kept key the server refuses is forgotten and rejects; at an `http://` address it rejects before any prompt, nothing sent ("Over plain HTTP") |
| `forget(id, url)` | `{revoked, left, refused, pending}` | forgets the server's login by fingerprint (Forget login) at `url`, an address of the server that answered, or, for `""`, and for a plain `url` of a server with a CA, at the one that answers now with its node, the LAN one first, never a plain one of such a server: revokes the kept key with the session the app holds there (`DELETE /api/v1/users/{name}/tokens/{id}`, the key's id kept beside it, or, for a login kept before version 3, the id of the key the session was made from, `GET /api/v1/me`), without a prompt; where it holds none, or the server refuses it, or it is another user's (a `403`, or a `404`, as a server answers a user limited to an apartment: a `404` counts as revoked already only for a session of the login's own user), asks for the fingerprint once and revokes the key with the key itself (`DELETE /api/v1/me/token`, at a server older than that route, which answers `404` or `405`, by its user and id; where it answers `403`, a disabled user or a disabled role, the app posts the key's revoke code at once in a second request, `POST /api/v1/tokens/revoke`, which needs no token, and a `204` is a revoked key; AP MobileApp, D141-A; where it answers `401` the code is sent at once too, and the key stays refused, `refused` `true`: D160-A), never over plain HTTP, the private ranges included (AP ServerTrust, D26-A: at an `http://` address the key is left by its id with its revoke code, no prompt); then signs the session out and forgets the login. Where the prompt or the server fails it forgets both all the same, `revoked` `false`, the key, where its id is known, is left in the server's `unrevoked` first (`left` `true`), and the failure is in the phone's log, without any secret; where the server refuses the key's own revoke (`401`), `refused` is `true` and `revoked` `false` (AP MobileApp, D137-A), the key's id, where known, is left in `unrevoked` with no code (`left` `false`), and the page says what happened and no more (D142-A); `pending` (version 6): the key it left there carries its revoke code, the next contact ending it |
| `forgetAll()` | `{revoked, left, local, pending, refused}` | forgets every kept login as `forget` does, one server after the other in the list's order, each at the address that answers with its node, the LAN one first (never a plain one of a server with a CA): the fingerprint asked once for every server where the app holds no session there (the app key), and once more for each login kept before it, never only for the forgetting; `revoked`, `left` and `local` are the ids of the servers whose key the server revoked, of those whose key was left in their `unrevoked`, and of those whose key was forgotten on the phone alone (no id known, or a login no longer the server's), still listed at the server under My profile; `pending` (version 6) the ids of those among `left` whose key carries its revoke code; `refused` (within version 7, AP MobileApp, D139-A, D142-A) the ids of those whose key the server refused (`401`), revoked, ended or given a new secret elsewhere, apart from `left` and `local` whether its id is noted or not; the page adds no sentence for them |
| `session(id, url)` | a string, or `null` | the user of the session the app holds for the server, checked at `url`, an address of the server's that answered (`GET /api/v1/me`, over the probe's trust); `null` where it holds none, or the server refused it (`401`), which forgets it, so that it is not sent again; a server that cannot be asked leaves what the last check found. With the user known, and the session's id, which the app keeps beside it, it revokes the server's `unrevoked` keys and its `unended` sessions of that user with the session: an id only where the user's list (`GET /api/v1/users/{name}/tokens`) has it as an API key, or as a session, and never the token in use, nor a session whose sign-out is running in the app (D130-A), an id the list does not have so being dropped unasked (gone, or another token's after a store rolled back); a `404` drops one too, a `403` or a failure keeps it, a failure in the phone's log. A check whose session was replaced or forgotten while the server was asked sends no list or revoke and learns nothing of the login (D131-A); it answers what the last check found of the session held now, `null` till that one is checked, as does a check of such a session that the server refused (`401`) or failed (any other status, `5xx` first), which forgets or clears nothing of the session held now (D132-A). The same answer comes where the session was replaced or forgotten while the check's revoke ran, never the replaced session's user (D133-A). Once the list's Exit has come, a refusal or a failure forgets and clears nothing and answers `null` (D133-A). A login kept without its key's id takes the id of the key the session was made from, unless it was kept or forgotten meanwhile. Before the check it posts the server's revoke codes at `url` (version 6, "The revoke codes"), so that the check finds what they ended; at an `http://` `url` it posts and asks nothing and answers what the last check found, `null` for a session not checked yet ("Over plain HTTP") |
| `signOut(id, url)` | `{ended, pending}` | ends the session the app holds for the server at `url` (`POST /api/v1/logout`), `""` for no address that answers, and forgets it in every case, a session the server did not end left in the server's `unended` by the id its last check found; `ended` `true` where the server ended it, or had already; `pending` (version 6): it was not, and the session it left carries its revoke code, which the next contact posts |
| `signOutAll()` | `null` | the same for every server the app holds a session for, at the address that answers with its node, the LAN one first, never a plain one of a server with a CA ("The server's CA"); each forgotten at once |
| `settings()` | the app's settings | reads them (below) |
| `saveSettings(s)` | the app's settings as saved | keeps what `s` gives, the rest as it was, and applies it; an appearance that is none is refused |
| `front()` | a boolean | within version 14 (no new number), the connect page alone: answers `true` once the app is in front, its activity resumed and no screen it opened still on its way over it, and `false` where it is not within 3 minutes; the page waits on it before it asks for the fingerprint (AP MobileApp v2.7, Block 27) |
| `about()` | `{version, can}` | the app's version, the build's `versionName` (Android), which the list's ☰ shows first, and `can`, whether the phone has a strong biometric enrolled, as `login.status()`'s, which Store login needs; asked again as a server's settings open (version 7) |
| `exit()` | `null` | ends the app as a swipe from the recent apps does (version 7; AP MobileApp, D91-A): drops the sessions held in memory, each one recorded as held moving into its server's `unended` with its revoke code at once (`MassimoApp.exit`), sends nothing to a server from then on, a check the page asked for just before among it, and a run begun before it (a check, Sign out of all, Forget login, Remove, Forget all) ends at its next request, what it left staying noted for the next start (D134-A), answers the page no more, and ends the task (`finishAndRemoveTask`); the codes go at the next start's contact. Android only |
| `keep(id, url, proof)` | `true`, or `false` | Store login (version 7): keeps the login by fingerprint for the session the app holds for the server at `url`, one of its addresses without a fragment, the one the probe found, as `login.keep` does for a server's page: the user from `GET /api/v1/me`, a key of the user's made with the session (`POST /api/v1/users/{name}/tokens`, labelled with the phone, bound to the phone where the server can bind: version 8), the fingerprint asked once and the key sealed under the app key with its revoke code beside its id; a login kept bound then has the app hold a session of its key in place of the password's, which it ends (within version 9, "The login bound to the phone", D165-A), or where that fails, the password's owed it at the next opening (D166-A); `false`, nothing kept and the key revoked again, where the prompt was not passed; never over plain HTTP, the private ranges included (AP ServerTrust, D27-A: the bridge rejects with the words of "Over plain HTTP", nothing is made or sent); refused without a session held there. `proof`, optional (within version 7 in 0.18 and 9 in 0.19, AP MobileApp, D162-A), a proof of the user's password that `proofFinish` answered, goes with the key's request as `X-Massimo-Password-Proof`, beside `bind_key` and `bind_proof` where the server can bind; where the server asks for the password first, it rejects with the `code` `password_needed` and its `params`, `user` and `way` (docs/api-v1.md, "The password asked again"), in plain words, as `login.keep` does |
| `proofStart(id, url, user, ke1)` | `{login, ke2, ksf, v1}` | the start of a proof of `user`'s password (within version 7 in 0.18 and 9 in 0.19, D162-A): `POST /api/v1/login/start` with `ke1`, the page's OPAQUE client's, and the purpose `proof`, without a token, at `url`, one of the server's addresses, the one the probe found, never over plain HTTP outside the private ranges; the server's answer as it is, but `expires_at`; a refusal rejects with its `code` and `params` |
| `proofFinish(id, url, login, ke3)` | the proof, a string, or a pending step | its end: `POST /api/v1/login/finish` with the page's `ke3`, at the same address; for a user with a second factor the pending step in place of the proof, an object `{second, pending, expires_at, recovery_left, skew}` that `proofSecond` answers (within version 10; AP AppPages v1.1, Block 5), where `skew` is the server's clock less the phone's in ms as the app noted it from the answers' `Date` (`KeyProof.offsetMs`; 0 where none is known; AP AppPages, Block 13 (D25-A)), a further step carrying it too; a wrong password rejects with the `code` `login_wrong`. The page makes both messages, so the password stays in the page, as on a server's page |
| `proofSecond(id, url, pending, code)` | the proof, a string, or a further step | the code of a second factor a pending step of a proof asks for (within version 10; AP AppPages v1.1, Block 5): `POST /api/v1/login/second` with `pending` and `code`, a code of the app or a recovery code, without a token, at the same address over the trust of the server ("The server's CA"); a wrong code rejects with the `code` `2fa_wrong` and its `params`, `tries` left, and `used: true` where the code is one this server took from the phone a moment ago ("The codes the server took"); a step too old with `2fa_not_started` |
| `secondFactor(id, url)` | `true` or `false` | whether the user of the session the app holds for the server has a second factor (within version 10; D15-B): `GET /api/v1/me` with that session, which the page never sees; refused without a session held there |
| `oneTimeCode(id, url, code, factorCode)` | `{proof, setup_code, setup_code_expires_at}` | the current one-time code of a user without a password, with the code of the second factor in `factorCode` where the user has one (within version 10; D15-B): `POST /api/v1/me/second-factor` with `proof` true and the session held as the bearer; the answer holds the proof of the change and the next code, which the page shows once; refused without a session held there |
| `backOpen(open)` | `null` | version 10: the page's word of whether anything on it is open that Back closes (`open` true, else false); the adapter's back callback follows it while the list is shown, and sends the event `back` (Android `MainActivity.followBack`); the list's page alone may call it |
| `takeNode(id, node)` | the server as saved | the take-on of another server at the server's addresses (version 9; AP MobileApp v1.7, D164-C, F50), the node the user typed, trimmed: probes the server's two addresses with what the app trusts of it, as `probe` does, and refuses where one of them answers with the `node` saved ("The server saved answers at one of its addresses again") or none answers with the node given ("No server answers at the server's addresses with that id now"), changing nothing; else forgets on the phone the session held for the server, what was checked of it and the clock found off for it (`Sessions.forget`), then the kept login with its Keystore keys (`forgetLogin`: a login kept at the old server never moves to the new one), and saves the server with the new `node`, which drops `unrevoked`, `unended`, `held`, the server's CA, pinned or learned, and the redirect targets trusted, as `save` does where the node changes; a removed server's codes of the new node are taken back as `save` takes them (D117-A). Its id, name, addresses, choices and pinned certificate stay: the new node is trusted anew, and a certificate that changed too is trusted by its own step (`trust`). A node equal to the one saved answers the server as it is, without a probe (`TakeOn`) |
| `core.status()` | the server on the phone's status | within version 13 (AP MobileApp v2.0, Block 7): the state of the server on the phone, below. The server runs in the add-on app Massimo Server: the `core` object is there, on the connect page alone, where that app is installed, or where the app's flavour is not `play` and the phone's `Build.SUPPORTED_ABIS` has `arm64-v8a`; else it is absent and the page shows no card. The page reads the status at its start and each time it is shown again, and follows the event `core` between |
| `core.setMode(mode)` | the status | keeps `mode`, `off`, `foreground` or `permanent`, and applies it: `off` runs nothing, `foreground` runs the core while the app is in front, `permanent` runs it around the clock in a service; any other `mode` rejects with the `code` `err_bad_call`, where `addon` is not `ok` every `setMode` rejects with `err_no_addon`, and `foreground` and `permanent` reject with `err_no_owner` while `owner` is `false`, nothing changed. `permanent` also opens Massimo Server's setup, as `core.setup()` does, and resolves once it is opened, not once the user has answered; the answers show in `needs_setup`, `notifications` and `battery` of the status and in the event `core` |
| `core.setLan(on)` | the status | keeps `on`, a boolean (any other value rejects with `err_bad_call`), whether other devices may connect, and restarts a core that runs; rejects with `err_no_addon` where `addon` is not `ok` |
| `core.setBoot(on)` | the status | keeps `on`, a boolean (any other value rejects with `err_bad_call`), whether the service starts when the phone does; it counts in `permanent` alone; rejects with `err_no_addon` where `addon` is not `ok` |
| `core.users()` | an array of names | the users of the phone's server (D206-C), an integration's not among them, none without one; read from the store alone, while the server runs or is off |
| `core.createOwner(name, password)` | `{}`, or `{refused}` | makes the server's first owner, only while it has no user (D205-C), as `massimo user add` does on a box, by the store alone and by no HTTP request; the name and password rules are those of every user: `refused` is `bad_name`, `name_taken`, `owner_exists`, `too_short`, `too_long`, `common` or `context` |
| `core.setPassword(name, password, secondFactorOff)` | `{}`, `{code, code_expires_at}` or `{refused}` | sets a user's password as `massimo user passwd` does, which ends the user's sessions, and, with `secondFactorOff` `true` and a second factor there, turns it off as `massimo user totp off` does: the next sign-in asks the one-time code answered here beside the password. With `secondFactorOff` `true` where there is no second factor and the sign-in still asks such a code, left by an earlier reset (lost maybe, expired or void), a new one is made, as `massimo user totp <name> code` does, and answered. `refused` is `no_user` or a rule of the password's. These three calls reject with `err_no_addon` where `addon` is not `ok`, with `err_bad_call` for an argument of another kind, and no password is kept, logged or put into an answer or an error. Where the add-on refuses a call of these, or a change of the mode or a switch, they reject in the app's words with the `code` `cannot_run` (this phone cannot run the server), `not_kept` (the choice could not be kept) or `users_failed` (a call on the users did not work; why is in the add-on's log alone) |
| `core.setMaintenance(on)` | `{on}`, or `{on, since}` | switches the maintenance mode of the phone's server on or off (docs/server.md, "Maintenance mode"; AP IncidentTools v1.2, Block 12), by the store alone, while the server runs and while it does not; on makes no maintenance key and closes the Cube proxies, and changes nothing where the mode is on. It rejects with `err_bad_call` for an argument that is no boolean, with `err_no_addon` where `addon` is not `ok`, and with the `code` `not_kept` where the core did not make the switch. The page shows the switch only where the status has `maintenance`, and reads the status again after the call |
| `core.deleteData()` | the status | within version 14 (no new number); deletes the data of the phone's server (AP MobileApp v2.7, Block 29; D218-A): all in its data directory, and the add-on's choices back to their defaults, only while the mode is `off` and the server neither runs nor starts. The app then forgets its entry of that server, with its login, session and pin, asking no server: the entries at the phone's loopback, port 8099, those of the same node with the same CA, and those pinned to the CA key the status named as `ca`, which the app reads before the call. An entry kept at an address on the network alone goes so too; one with another CA key, or none (plain HTTP), stays. Since a server there may be another that has the same CA key, as a box whose backup, its key with it, was restored on the phone, such an entry is removed as `remove` does: its key and session are revoked at the server where it answers, else their revoke codes are kept. The entries are forgotten where the call rejects with `not_deleted` too, the data being out of use then. It rejects with the `code` `not_off` where the server is not off, with `not_kept` where the choices could not be saved, nothing deleted, with `not_deleted` where data was left behind (`deletable` stays `true`, and a second call removes it), and with `err_no_addon` where `addon` is not `ok` |
| `core.install()` | `null` | opens the add-on's download page, the F-Droid repository of the app's flavour, in the browser; rejects where the flavour has no page (`play`) |
| `core.setup()` | `null` | opens Massimo Server's setup, which asks for what **Always** needs: the notification permission (Android 13 and later), then the service's start, then the battery list; rejects with `err_no_addon` where `addon` is not `ok` |
| `push` | | push to this phone (Block 8); absent where the app has none |

**A server** is an object:

| Field | |
|---|---|
| `id` | the adapter's, a string; absent before the first `save` |
| `name` | the name the list shows |
| `node` | the server's `node_id` from `/healthz` (docs/api-v1.md), `""` for a server without a store; the server's id in Info (D163-A); where another server answers at its addresses, the take-on gives it that server's (`takeNode`, D164-C) |
| `lan` | the address on the LAN, a URL ending in `/`, or `""` |
| `remote` | the address from elsewhere, a URL ending in `/`, or `""` |
| `fp` | the pinned fingerprint, `""` for none; read only for `save` |
| `ca_fingerprint` | version 11: the fingerprint of the key of the CA the app pins for the server, `SHA256:` and base64 as `massimo tls show` writes its "box CA key"; absent where it pins none; read only for `save` |
| `ca_learned` | version 11: `true` where the app holds a CA key of the server's that it learned and nobody confirmed ("A learned key only narrows"); absent otherwise; read only for `save`. With it or with `ca_fingerprint` the server has a CA: an `http://` address of it is asked for its redirect alone ("Never less than before") |
| `login` | the user whose key the phone keeps for the login by fingerprint, `""` for none; read only for `save` |
| `login_key` | the id of that key at the server, `0` for none or one not known (a login kept before version 3, until its next check); read only for `save` (version 5) |
| `ask` | when the fingerprint is asked once a login is kept: `return`, each time the app comes back from being hidden; `start` (the default), when the app starts; `logout`, only after a logout |
| `push` | `true`: the user asked for notifications from this server (Block 11) |
| `start` | `true`: the app opens this server at its start, in place of the connect page, at the address that answers with its node, the LAN one first, and shows the connect page where neither does; one server at most |
| `session` | the user of the session the app holds for the server, as its last check found it (`session`), `null` for none or none checked yet; read only for `save` |
| `trusted_at` | when the user confirmed the server (`trust`, `signInFinish`, or `save` with `link_ca`), RFC 3339 in UTC, `""` for none or one pinned before version 3; read only for `save` |
| `unrevoked` | the keys of the phone's left valid there whose id is known, each `{user, id}`, its user (a string) and its row at the server (a number), no secret, with `refused: true` where the server refused the key's own revoke, or took its code while the key lived on (D139-A, D145-A; absent in an older file, read as `false`, kept by a later note; the page shows no line for such an entry, D142-A, and the next sign-in asks about it, "The question about a refused key"): where Forget login or Forget all could not revoke one (the server not reached, the prompt dismissed, plain HTTP, the private ranges included, the key not opening, the revoke failing, or the server refusing the key's own revoke (`401`, D137-A), with no code), and where a login is forgotten that the phone no longer opens or whose certificate was trusted anew (Forget login of such a login too); never Remove's, whose server goes with them; the next session the app holds there for that user revokes them; `[]` for none; dropped where `save` changes the node; read only for `save`; an entry whose revoke code waits carries `pending: true`, and one the server took is no more listed (version 6, "The revoke codes") |
| `opening` | within version 10 (AP AppPages v1.2, Block 12; no new number, version 10 being unreleased): how a tap on the server would open it, the rule of `Opening.of`: `open` (the page, with the session held or at its card), `ask` (the fingerprint first, then the page), `login` (the kept login's key, for a session) or `trade` (the key, for a session owed a trade); the list's ⋯ draws the icon of Open as from it, which the page cannot work out from `login`, `ask` and `session`; read only, never kept; absent from an app before it; a tap makes two exceptions by the address it opens, which the page maps, its probe having chosen the address: over plain HTTP, the home network's included (D36-A, AP ServerTrust D26-A), a `login` opens the card with no prompt and a `trade` opens the page at once, and a login kept before binding (D155-C) opens the card |
| `capabilities` | within version 12 (AP AppPages v1.4, Block 20, D32-A; no new number, version 12 being unreleased): what the session the app holds for the server may do, the `capabilities` array of the answer of the session's last check (`GET /api/v1/me`, which the check makes anyway: no request of its own), as names, in the server's order; read only, never kept; absent where the server holds no session or its session has not been checked since the app started (a session held from before is not asked for it), so that the page draws no server page for it; as old as the last check, and the server's own page decides on opening what the session may see; absent from an app before it |
| `login_bound` | version 8 (D147-E): `true` where the kept login is bound to the phone, `false` for none or one kept before binding; with the server's probe (`key_proof` in its result) the connect page's Login section says "Bound to this phone", "Kept before binding: the next sign-in binds it" or "This server cannot bind the login" |
| `clock_off` | version 8 (D161-C): present while the server's last check found the phone's time for it off after the one retry, the offset in seconds with the sign of the server's `offset` (positive: ahead); the Login section says it |
| `unended` | the sessions of the phone's left valid there, each `{user, id, created_at}`, as `unrevoked`'s keys and when the session was made, as the server wrote it (contract version 5, AP MobileApp D70-A): where the app forgot one without the server ending it, the server not answering (Forget login, Forget all, Sign out, Sign out of all, a session `setToken` replaced), by the id and the user its last check found (`session`, `setToken`'s); one never checked is forgotten on the phone alone; never Remove's, which names them in its answer; the next session the app holds there for that user revokes them, where the user's list has the id as a session made at that time, so that an id a store rolled back gave another live session is not signed out (one whose time is not known never matches, and is dropped unasked), and never the token in use, nor a session whose sign-out is running in the app (D130-A); a session `setToken` replaces is noted from the moment it is replaced until it is ended, so that an app ended meanwhile leaves it recorded; `[]` for none; dropped where `save` changes the node; read only for `save`; an entry whose revoke code waits carries `pending: true`, and one the server took is no more listed (version 6, "The revoke codes") |

**A probe result** is an object:

| Field | |
|---|---|
| `url` | the URL probed, as given; where a saved server's public address does not answer, the result can hold one the page did not ask for, an address of its box in the home network that the app learned of ("The way at home"), which the page takes as the home network's |
| `moved_to` | version 11: the address a redirect led to, which answered in `url`'s place and is the one to open; absent without a redirect |
| `moved_for_good` | version 11, with `moved_to`: `true` where every redirect to it was a `301` over HTTPS from an address that passed its check, and it passed without a question: an address that may be saved in `url`'s place |
| `ok` | `true`: `/healthz` answered `ok` over a connection the adapter trusts: plain HTTP (never the own answer of an `http://` address of a saved server with a CA, whose redirect alone counts), or a certificate "The server's CA" accepts |
| `node` | `node_id` of the answer, `""` without one |
| `version` | `version` of the answer |
| `key_proof` | `true` where the answer's `features` list `key_proof`: the server can bind a login to the phone (version 8) |
| `password_reveal` | within version 12 (unreleased; AP AppPages v1.4, Block 18): the answer's `password_reveal`, the server's setting `auth.password_reveal`, `true` for an `ok` answer without the field (a server before the setting); absent for an answer that is not `ok` and for a redirect that was not followed. Only the password dialog's eye follows it, taken from the address the password goes to and never kept (see Store login's dialog, below) |
| `app_min`, `features` | within version 12 (unreleased; AP AppPages v1.4, Block 22): `app_min` is the answer's `app_contract.min`, the lowest contract version the server's page works with, 0 for none (a server before the field, or one that gives no whole number above 0); `features` is the answer's `features` map, name to version, `{}` where it has none; both present for an `ok` answer alone, absent for any other answer and for a redirect that was not followed. They only show a message: the row says "Update the app" below `app_min`, and "This server is too old for this app" where a feature the app needs (its list begins empty) is missing from `features`; no step of the app follows them (see "A server's row", below) |
| `maintenance` | `true` where the answer says `maintenance: true`: the list then says "in maintenance" and offers no sign-in (AP IncidentTools v1.0, Block 3). Absent otherwise (the Android adapter: AP IncidentTools v1.1, Block 11) |
| `fingerprint` | for HTTPS, the SHA-256 of the server's certificate as the server writes it (`SHA256:` and upper-case hex pairs separated by colons, `massimo tls show`) |
| `self_signed` | for HTTPS, `true` where the certificate is its own issuer |
| `subject`, `issuer` | for HTTPS, the certificate's subject and issuer, distinguished names as RFC 4514 writes them (`CN=massimo,O=Massimo`) |
| `names` | for HTTPS, the DNS names and IP addresses the certificate is for, an array of strings, in its order |
| `not_before`, `not_after` | for HTTPS, the certificate's validity, RFC 3339 in UTC |
| `ca` | version 11: for HTTPS, the fingerprint of the key of the box's CA that signed the certificate, as `ca_fingerprint` writes it; absent for any other certificate |
| `ca_names`, `ca_addresses`, `ca_excluded` | version 11, with `ca`: the CA's name limit, the DNS names and the address ranges it may sign for, and the names it may not, arrays of strings |
| `trusted` | for HTTPS, `false` where the certificate is none the app accepts, neither one the system trusts nor the pinned CA's or fingerprint's, and the user may be asked to trust it; the adapter then reads nothing from the server, and `ok` is `false` |
| `error` | why it failed, in words, where `ok` is `false` and `trusted` is not |

**The app's settings** are an object:

| Field | |
|---|---|
| `appearance` | `system`, as the phone (the default), `light` or `dark`; the app takes it for itself (Android: AppCompat's night mode, which the theme's `android:isLightTheme` for day and for night hands on to the WebView's `prefers-color-scheme`), so the connect page and every server's page whose own appearance is "as the system" follow it; the connect page also sets it on itself (`data-theme`), and opens App settings again where the app loaded it anew for the change |

**The server on the phone's status**
(within version 13; AP MobileApp v2.0, Block 7) is an object, each call's answer
and the event `core`'s `status`:

| Field | |
|---|---|
| `addon` | how the add-on app Massimo Server stands: `ok`; `absent` (not installed); `untrusted` (an app of its id is not signed as the app is, so the app never binds it); `update_addon` (it speaks an older protocol than the app); `update_app` (a newer one); `unreachable` (it did not answer the binding within 5 s) |
| `needs_setup` | `true` where `mode` is `permanent` and the add-on's service is not on |
| `owner` | the server has a user, an owner: `core.createOwner` makes the first; without it no mode but `off` is taken and nothing runs. Massimo Server notes it beside the store (a file `owner`), and a server that finds no user there takes the note away |
| `mode`, `lan`, `boot` | as `core.setMode`, `setLan` and `setBoot` kept them: `off` (the default), `foreground` or `permanent`, and two booleans; Massimo Server's, never the core's; `lan` counts under `foreground` and `permanent`, `boot` under `permanent` alone, and both are kept while the mode is `off`, with no effect |
| `deletable` | within version 14: `true` where there is data of the server for `core.deleteData` to delete, what a failed deletion left included; absent from an add-on without that call |
| `maintenance` | whether the server's maintenance mode is on (AP IncidentTools v1.2, Block 12), absent from an add-on that has no `setMaintenance`: Massimo Server notes it beside the store (a file `maintenance`), anew at each switch and each start, so that a status asks nothing of the library |
| `running` | the core is up |
| `starting` | `true` while a start is under way, or has been asked and has not answered |
| `address`, `url`, `version` | the core's own: the address it listens on, the URL the page opens it at (`https://127.0.0.1:8099/`, and with `lan` on still the loopback one), the version it was given |
| `error` | where the core stopped by itself or a start failed, in the app's own words and the phone's language, never the core's flag-naming text; `""` otherwise |
| `notifications` | Massimo Server's notification permission is granted (always `true` below Android 13) |
| `battery` | Massimo Server is exempt from battery optimisation |
| `ca` | the public key of the server's certificate authority (`core.CA`: its SubjectPublicKeyInfo in base64), `""` where there is none or the server never had an owner; Massimo Server notes it beside the store (a file `ca`) where an owner is made and at each start, so that a status asks nothing of the library; `core.deleteData` takes the note with the data (within version 14). It is no secret: every client is shown it with the authority's certificate |

Where `addon` is not `ok` the other fields say nothing of a server:
`mode` `off`, every boolean `false` and every string `""`,
and the page draws none of them.
The status has no `ca_fingerprint` and no `link`: another phone adds this
server by its link, which comes from the server's own page (`appLink`),
or by the search or an address, as it adds any server ("The server on the phone",
Limits).
`address` and `url` are `""` unless the core runs. The adapter gives every
field, always; the page still treats a field it does not find as unknown, not
as `false`, so that `notifications` and `battery` give a hint where they are
`false` alone.
The words of the card are the page's own (`connect.core*` in
`ui/i18n/<lang>.json`); the `error` is the adapter's, shown as it is, and so are
its notification's and its system dialogs'.

Since version 12 (AP ServerTrust, Block 10) the connect page also has:

| Call | Resolves to | What the adapter does |
|---|---|---|
| `readLink(text)` | a link, `{error}` or `null` | reads `text` as the link that adds a server ("The link that adds a server"), asking nothing: `{node, ca, name, addresses}`, and for an invitation (version 14) `user` too, with `invite` where the link has it: the code, or `""`; both are absent from any other link; `{error: "newer"}` for a form's version the app does not know, `{error: "bad"}` for a link that names no server; `null` for a text that is no link, an `https://` address without the data among them |
| `followLink(url)` | a link, `{error}` or `null` | requests the `https://` address `url`, which holds no data, and follows its 301 or 302, five at most and to `https://` only, the fragment carried along where the target names none, to the first that holds it; `{error: "empty"}` where it redirects to none; `null` where it does not redirect or does not answer |
| `takeLink()` | a link, `{error}` or `null` | the link of the intent that started the app or reached it, once |
| `linkKey(url, node, ca)` | `{match}` or `null` | within version 12 (AP ServerTrust, the link's `ca`): asks the `https://` address `url` of a link for its signed answer, as for a key to learn ("From a public address"), for the server of `node`, kept nowhere, and says whether the CA key it carries has the fingerprint `ca` (the link's, `SHA256:` and base64); a key that matches is kept by the app for the `save` of that link's server. `null` for an address that is not asked (plain, written as a number, or with no `node`); rejected where the address proves nothing or is not reached, a public address that gives no signed answer (a proxy that blocks `POST /api/v1/server-proof`, say) included, which refuses the add of a link that carries a `ca` |
| `appLink(id, url)` | `{link, qr, addresses, lan, proxy_lan}` or `null` | the link that adds the server `id` to another phone and its QR code, asked at `url` with the session held (`GET /api/v1/app-link`); `addresses`, `lan` and `proxy_lan` are the strings among the answer's of those names (the link's addresses, and the box's and the proxy's at home), `[]` for none; `null` without a session; the session never goes to the page |
| `remoteOffer(id, url)` | `{address, host, unicode}` or `null` | within version 12 (AP ServerTrust v1.4, Block 13, D57-B): the public address a server with no `remote` address may be asked to use when away from home, read from its link at `url`, an `https://` address of the server that answered, with the session held (`GET /api/v1/app-link`, `addresses`; "A public address for a server found on the LAN"); `null` for none, or without a session, and rejected where the link cannot be read. `address` is what Yes saves, `host` the host (and port, unless 443) the question names, as the app dials it, `unicode` its name in its own letters where `host` is written in punycode (`xn--`), absent otherwise. Nothing is saved and nothing dialled |
| `remoteAnswer(id, address, yes, url)` | the server as saved, or `null` | the user's answer to that offer (within version 12; D57-B): `yes` true writes `address` as the server's `remote` through `save`'s address check, only where it is the address offered last for the server and the server has no `remote` address and the node it had then, and has the app learn the box's addresses at home at `url` again (`GET /api/v1/app-link`, "Where the box is at home"); the server as it was where it has a `remote` address meanwhile; `yes` false notes `address`'s origin as declined for the server (kept with it in the file, up to six, never in `servers()`), which is then not offered again, and answers `null` |
| `signInStart(url, user, ke1, node, ca)` | `{handle, ke2, ksf}` | version 13: the first request of a sign-in at a server not saved yet ("The password confirms the server"): `url` an `https://` address, `ke1` OPAQUE's first message, `node` the server id a link or an announcement named and `ca` a link's CA fingerprint, both `""` for none |
| `signInFinish(handle, ke3, name, addresses)` | `{server, user}`, `{server, step}` or `{server, failed: true}` | version 13: checks the server, saves it as `name` with its CA pinned and `url` and the link's `addresses`, and only then sends `ke3` |
| `signInDrop(handle)` | `null` | version 13: ends a sign-in not gone on with, as where KE2 did not open; a handle no longer good is no error |
| `signInSecond(id, url, pending, code)` | `{user}`, `{step}` or `{failed: true}` | version 13: the second factor's `code` for the pending step of `signInFinish`, at the saved server `id`; the app keeps the session |

### The calls of a server's page

| Call | Resolves to | What the adapter does |
|---|---|---|
| `token()` | a string, or `null` | the session or API key kept for the server it opened, `null` for none |
| `setToken(t)` | `{revoked}`, or `null` | keeps `t` for that server, `null` forgets it (but from a page whose session is withheld, at its sign-in card, where it forgets nothing: version 5): sealed by the Keystore (Android) or the Keychain (iOS), or, for a server with a kept login whose `ask` is `return` or `start`, in the app's memory alone; what the connect page's `session` last found of the one before holds no more. A session `t` replaces is ended at the address the page was opened at before the new one is checked and the answer is given (`POST /api/v1/logout`, AP MobileApp D68-A, D127-A), so that the check's revoke of the sessions left does not come first and make the logout refused; the answer waits for it, as for the check: the sign-in card does not, but Store login's prompt after a password sign-in and My profile's key list do; a key it replaces is not, the server's `400` there going to no log, and one the server does not end is left in its `unended`. A new session is then checked as `session` checks one, at the address the page was opened at, before the answer, after that logout: its id kept, and the server's `unrevoked` keys and `unended` sessions of its user revoked; `revoked` names the ids the server revoked so (AP MobileApp, D67-A), which My profile waits for before it reads its keys; `null` for `null`, and from an app before version 5. A session or key `t` of the login's user beside a login kept bound that is not one of its key's is owed the trade the next opening makes, once its check names that user ("A session owed the trade", D168-A, D169-C) |
| `login.status()` | `{can, user, ask, plain, key_id, bound, rebind, server}` | `can`: the phone has a strong biometric enrolled; `user`: the user whose key is kept for the server, `""` for none, and `""` too where `rebind` is `true`; `bound` (version 8): the kept login is bound to the phone ("The login bound to the phone"); `rebind` (version 8, D155-C): the login was kept before binding and the server can bind (`key_proof` among `/healthz`'s features), so that the card offers no fingerprint for it but the keeping of a new, bound login after a password's sign-in; a login whose signing key the phone no longer gives is turned off here, as Forget login does (D153-C); `ask`, as the server's; `plain`: the page is open over plain HTTP, the private ranges included, where no key is sent (AP ServerTrust, D26-A; the sign-in card says the fingerprint sign-in needs an `https://` address); `key_id` (version 5): the id of the key kept, `0` for none or not known, which My profile tags "this device's key" (AP MobileApp, D65-A); `server` (version 5): the server the page was opened for, `{name, url, node, fp, ca_fingerprint}`, its name in the list, the address it was opened at, its `node` (the instance id of `/healthz`), its pinned fingerprint, `""` for none, and, with a pinned CA, its key's fingerprint as the list's `ca_fingerprint` (version 11), which the card shows in the certificate's place, which the sign-in card shows above its title in place of the address bar the app has not (D62-A; Block 20) |
| `login.keep(trade)` | `true`, a string, or `false` | for a page just signed in: makes an API key of the signed-in user's at the server with the page's session (`POST /api/v1/users/{name}/tokens`, labelled with the phone, with `bind_key` and `bind_proof` where the server can bind: version 8), asks for the fingerprint once and keeps the key sealed under the app key behind it; a login kept before it, at the same server, is ended by its revoke code (D155-C); a bound login kept there already is not replaced: the call rejects, and the way to a new one is Forget login, then Store login; `false`, nothing kept and the key revoked again, where the prompt was not passed; rejects at an `http://` address, nothing made (AP ServerTrust, D27-A). With `trade` `true` (within version 9, with no new number; D165-A) a login kept bound answers a session the app made from its key (`POST /api/v1/login/key`, signed), which the page hands to `setToken` in place of the password's, whose replace ends the password's session; `true` where the login is kept unbound (a server that cannot bind) or that session could not be made, the password's session staying, owed the trade the next opening makes (D166-A); without `trade`, `true`, the session owed so too |
| `proof(resync)` | `{w, s, off}`, or `null` | version 8: the phone's signature for this server's page, `null` for a login not bound: the window `w` and its signature `s` (base64url) for the key of the kept login, and `off`, the server's clock less the phone's in ms as the app has learnt it, from which the page makes each request's `t` and `d` itself ("The login bound to the phone"). `resync` is `true` after a `401` `clock_off` of the page's own request, else absent: the app then learns the server's clock again from a request of its own, at the page's address and, where that is `https://`, over the pinned connection (`GET /healthz`, whose `Date` it takes as it takes every answer's, not more than once in 10 s per address; at an `http://` address no `Date` is taken, "The server's clock"), never from the page, which could name any time and so harvest signatures of windows to come. A login whose signing key the phone no longer gives for good (no such key, or the phone took it back) rejects and is turned off (D153-C); any other failure of the Keystore, a locked phone among them, rejects this call alone and the login stays. The page sends no request of a bound session unsigned: where the call rejects, the request fails there as a broken connection does. At an `http://` address the proof of a bound login is attached as at any other, for the user's own acts alone (AP ServerTrust, D31-A); the kept key's secret is never sent or made there |
| `login.off()` | `true` | version 8: turns the kept login off after a password's sign-in that did not keep a new one (D155-C): the login kept before binding forgotten, its key ended by its revoke code at once and, where the server did not take it, left noted with it; the page's session stays. It is the one call of a server's page that changes a login without the fingerprint (D73-A says why a server's page gets no settings), so it acts only in the case `login.status`'s `rebind` names, a login kept and not bound at a server that can bind, and only once the page holds a session in this opening; any other call is refused |
| `login.fingerprint()` | a string, or `null` | asks for the fingerprint, opens the kept key, makes a session with it (`POST /api/v1/login/key`) and resolves to that session, which it keeps as `setToken` would, the session it replaces ended whoever's it is and those noted there ended by their revoke codes ("A fingerprint login ends the others", D169-C); `null` where the prompt was dismissed; a key the server refuses is forgotten and rejects; at an `http://` address it rejects before any prompt, nothing sent (AP ServerTrust, D26-A) |
| `connect()` | `null` | shows the connect page, "Select server", the sign-in's "Cancel", the pile's "Back to the server list" while the server cannot be reached (AP AppPages v2.2, Block 30), and Sign out once the page has ended and forgotten its session (AP MobileApp, Block 20); the server's session stays as the page left it |
| `openServerSettings()` | `null` | shows the connect page with the settings of the server the page was opened for open (`ui/connect.html#settings=<id>`, the id the adapter's), ☰'s "This server's settings" (version 5; AP MobileApp, D73-A); the page passes no id and reads and saves nothing of them, since a server's page that could would turn its own login off, trust another certificate or see the other servers |
| `openAppSettings()` | `null` | shows the connect page with App settings open, its Settings page (`ui/connect.html#app-settings`), ☰'s "App settings" of a server's page (version 5) |
| `codeTaken(code)` | `null` | version 12 (AP AppPages v1.4, Block 17, D31-D): the page tells that the server took this TOTP code from it, after a request the server answered without a refusal; six digits once white space is left out, anything else is ignored; kept for this server alone ("The codes the server took") |
| `codeWasTaken(code)` | `true`, or `false` | whether the app has this code as one the server took less than 90 s ago, which the page asks after a refusal `2fa_wrong`, to say that the code was used; for this server alone |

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
the app pinned what the user confirmed when the server was added,
by the password, a link or a comparison, the
certificate or the box's CA ("The server's CA"),
and refuses another's.
The warnings of a certificate that ends within two weeks, or has ended, stay.

### The links a server's page passes on

A server's page is the server's own,
so the app takes a link off it to Android only where it is the web,
mail or a second factor's setup (AP AppPages v1.4, Block 19):
`http`, `https`, `mailto` and `otpauth` (`Origins.externalScheme`);
any other scheme (`javascript:`, `intent:`, `file:`) is dropped.
An `otpauth:` link starts an `ACTION_VIEW` intent only for a tap,
as the link that adds a server does (`Origins.handsOn`):
never from a script alone or a redirect.
Where no app on the phone takes it,
the app's own toast `link_unhandled` says to enter the key shown on the page instead,
and the page stays.

### The codes the server took

A one-time code of a second factor works once,
and the server refuses a second use as it refuses a wrong code (`2fa_wrong`).
To say that a refused code was used a moment ago, not wrong
(AP AppPages v1.4, Block 17, F6, D31-D),
the app keeps what the server took from this phone, in `TakenCodes`:

- the six digits of a TOTP code the server answered without a refusal;
  never a recovery code, never a code that was refused;
- per server (the id the app opened, so that a server's page reaches its own
  record alone), at most 16 codes, the oldest dropped;
- for 90 s after the taking,
  when no step of the server's window of three matches the code any more;
- in memory alone: never in the server store, a file, a log or the page's
  storage, and cleared when the bridge closes.

On the connect page the record is the app's own:
`proofSecond` records the code on success and,
where the server refuses a code on the record with `2fa_wrong`,
adds `used: true` to the refusal's `params`.
A server's page, whose sign-in the WebView sends itself,
calls `codeTaken` and `codeWasTaken`;
for an app before them it keeps its own record in the page's memory,
as a browser does.
The calls came within contract version 12, with no new number.

### The events

The adapter sends an event as
`window.dispatchEvent(new CustomEvent("massimo", { detail }))`
on the page the event is for, `detail.type` naming it:

| `type` | The rest of `detail` | When |
|---|---|---|
| `found` | `service`: `name`, `host` (an address, IPv6 without brackets, or a name), `port`, `node`, `version`, `tls` (a boolean), `fp` | discovery resolved a server: `host` and `port` from its SRV and address records, the rest from its TXT record (`name`, else the instance's name; `node`; `v`; `tls=1`; `fp`, with TLS) |
| `network` | | the phone's network changed (Android `ConnectivityManager`, iOS `NWPathMonitor`); the page probes again |
| `refresh` | | the list pulled down at its top (version 7; Android, the WebView in a `SwipeRefreshLayout`, on while the connect page is shown, its spinner stopping as the event is sent); the page probes every server again as ↻ does, ↻ turning meanwhile |
| `back` | | the system's Back (version 10; Android, the back callback, on while the list is shown and the page says something is open): the page closes its top layer and tells its state again ("Back"); the adapter never goes back in the WebView's history for it |
| `link` | | an intent brought a link (version 12); the page takes it with `takeLink` |
| `core` | `status`, as `core.status()` | within version 13: any field of the server on the phone's status changed: Massimo Server was installed, removed or updated or stopped answering (`addon`), its service started or stopped (`needs_setup`), the core started or stopped, by a call or by itself, the mode, `lan` or `boot` changed, the user answered the notification permission or the battery dialog; the page draws the status given, a later one replacing it; the adapter sends it for every change, the page reading the status again as well when it is shown again, since the core of the mode "while the app is open" stops and starts as the app leaves and returns |
| `notification` | | Block 11 |

An unknown `type` is ignored by the page.

## How the page uses it

- **The link that adds a server** (AP ServerTrust, Block 10;
  its form: docs/api-v1.md, "The link").
  It comes from an intent, which the manifest takes for
  `https://app.massimo.metaworx.ch` (`autoVerify`) and for `massimo:`,
  or from the Add form's field, and one place reads it, `Link.kt`.
  A link comes from anyone, so the page treats each field as a stranger's text:
  - it always asks before it adds, showing the name and the addresses
    as the link gives them, as text, and says that such a link comes
    from one's own Massimo; nothing is requested before the answer;
  - a link whose node a saved server has changes nothing of that server
    and says so, naming the address it is saved at, without a question,
    as does an address that turns out to answer with a saved server's node,
    the server of the phone's own apart ("The server on the phone",
    "On its own phone");
  - a link adds a server only where its `ca` is proven (D55-A):
    at an address that answers with the link's node id, either a box CA
    of that fingerprint signed the certificate shown, or, where the phone
    trusts the certificate, the public address typically,
    the app asks that address for its signed answer
    (`linkKey`, "A learned key only narrows") and the CA key it carries
    is the link's.
    Nothing is saved before that, and no fingerprint is compared:
    the sign-in that confirms the server follows, at a proven address,
    and its "I sign in another way" saves the server as the link says,
    after a sentence that says that only the link says it is the user's,
    the CA key pinned as one the user confirmed;
  - a link never reaches the trust question: one without `ca`,
    and one not proven at any address, is refused (`connect.link.unshown`;
    `connect.link.caOther` where an address shows another CA key;
    a public address that gives no signed answer, a proxy that blocks it
    included, proves nothing), and one with no address that answers
    says so (`connect.noAnswer`);
  - one address in the home network and one public are saved at most,
    the proven ones first, then the link's others,
    which the pinned CA then checks at every request,
    so that the server is reached at home by the box's own address;
    a plain address proves nothing and is never saved (D57-A);
  - an address is taken only of printable ASCII, at a port there is,
    and never the phone's own (a loopback address or `localhost`);
    a name keeps no character that hides, reorders or draws nothing,
    and two combining marks on a character at most;
  - a version the app does not know is refused with a message,
    and keys it does not know are ignored.

  Only the user's own act brings such a link to the app.
  From a server's page, a link of the app's host goes to Android by a tap alone,
  never by the page's script or a redirect,
  and a `massimo:` address never goes on.

  The host's page `/add`, which a browser or a phone without the app shows,
  its privacy note and `/.well-known/assetlinks.json` are built in
  `packaging/app-host/` (packaging/README.md, "The app's host"):
  the page shows the link's name and addresses as text, sends nothing,
  and has a button that opens the release app with the link's data.
  For an invitation it says who is invited, hands its values on in
  that button's `intent:` alone, which names the app's package,
  and offers **Open in the browser**, to the link's first public address
  with the invitation's fragment;
  with addresses of the home network alone it says so and offers the first.
  They are published by a workflow of the host's own repository,
  `metaworx/massimo-app-host`, which the owner runs by hand.
  The published `assetlinks.json` names no certificate of Google Play yet,
  so that for an install from Play the `https://` link does not open
  the app by itself, and a link is pasted into the Add form.

  A pasted `https://` address that holds no data is probed as a server's address;
  where nothing answers, `followLink` asks it where it moved.
  A tapped `https://app.massimo.metaworx.ch` address without data is followed
  the same way; the app requests no other host for an intent.
  All of a following takes 15 seconds at most,
  whatever each answer does.
- **An invitation's link** (AP Apartments v1.6, Block 16, D70-A;
  version 14): a link with `user` (docs/api-v1.md, "The link"), in one of
  three forms: `invite=<code>&user=<name>`, with the code;
  `invite=&user=<name>`, the code coming another way;
  and `user=<name>` alone, for a guest who signs in already.
  `user` is read by the rule of a login name, 254 characters at most,
  `invite` as a code of the server's form or empty;
  any other value, and `invite` without `user`,
  refuses the link whole, and is shown nowhere.
  An app before version 14 drops the two keys and adds the server.
  All three go the way below, and are handed on in the form they came.
  - The server is proven as for any link, and the question of the link is
    asked as for any.
    The question of the link names who is invited (`connect.invite.text`).
    With `invite`, the code or empty, no password sheet follows,
    the guest having no password yet:
    only the last question follows, with words of its own
    (`connect.invite.linkOnly`);
    at **Add** the server is saved and opened at the invitation's fragment.
    A link whose server is barred for the day is refused.
  - The name alone is a guest's who signs in already, and has a password
    that a stranger's page must not be opened to ask for:
    at a new server the password sheet follows as for any link,
    the name filled in ("The sign-in at a new server"),
    and "I sign in another way" asks the link's warning
    (`connect.signin.linkOnly`),
    after which the server is saved and opened at `#user=…`.
  - A server the app has already is never opened without a tap:
    **Open {name} and sign in as {user} with this invitation?**
    asks first, and **Cancel** forgets the code;
    at **Open** that entry is opened at the fragment, at its own address.
  - The code never goes over plain HTTP on a network ("Over plain HTTP"):
    a server with plain addresses alone is refused before anything;
    one whose plain address answers first is opened at its `https://`
    address where that one answers too, and refused in place of the opening
    where it does not (`connect.invite.plain`, which names the next step);
    `open` itself takes the fragment at an `https://` address alone.
  - The server on the phone itself ("The server on the phone") is asked about
    in the same words, **This phone** or the entry's name in them,
    and saved first where the list has it not.
    It opens at its loopback, `https://127.0.0.1:8099/`,
    before any address of the network:
    what goes there never leaves the phone,
    and the app opens it only where the add-on says that server runs.
  - A link that names another CA key than the one the app holds of the entry
    is refused: a confirmed one by the page, a learned one, whose fingerprint
    the page is not given, by the app (`open`'s `ca`, `ca_other`).
  - The code is kept in the app's memory until the page takes the link,
    and in the page's until the server is opened:
    never saved by the app, never logged,
    in no text of the app's own objects;
    the data of an invitation's intent is dropped once taken,
    and a WebView history that still holds the fragment is not saved
    in the activity's state.
    Android itself keeps the intent that started the app.
  - The host page's `intent:` has an invitation's data in the fragment
    of the `massimo:` address, not in its query:
    Android 8 to 12 write an intent's address into the system's log,
    the query with it and the fragment not.
- **The sign-in at a new server** (AP AppPages v2.2, Block 31, D55-A;
  "The password confirms the server", `ui/src/connect/signin.tsx`).
  A server not in the list that shows a box CA the phone does not trust,
  typed, found or reached by a redirect (both addresses named, without their
  paths, which are the server's words, and not where only the path changed),
  gets a sheet with the sign-in's form, the switch "Keep the login by
  fingerprint" where the phone has a strong biometric, "I sign in another way"
  and Cancel.
  The page shows nothing the server says before the app's check has passed:
  each refusal is a text of the page's own, by its code, with the address,
  but for the certificate's dates and a failed save, which are the app's words.
  It drops a start it does not finish, holds the sheet while the check runs,
  and empties the password field after each try and at every close.
  A stretching above `m=65536,t=4,p=4` is refused before any of it runs.
  "I sign in another way" is offered only until the password has opened the
  server's answer.
  On a link the server's answer is judged: opened or not, the link's node and
  CA key get no other way again for one day.
  Each further judged try starts the day anew.
  A password that only opened the answer lifts nothing,
  since a server in the middle can pass that exchange on:
  where `signInFinish` refuses, the block stays.
  The block is lifted when `signInFinish` added the server,
  asked by the link, by its address or from the found list:
  for the node and `ca_fingerprint` of the server it answers,
  and for a link its own node and CA key.
  A sign-in that added another server, and a server added by the comparison,
  lift nothing.
  "Only the link says…" reads the block again at its Add and refuses a blocked
  link, another of the server judged meanwhile.
  The page keeps the ids, each with the time of its block, in `localStorage`
  as `massimo.barred`, on the phone, over the app's closing.
  The web view writes that storage a few seconds late,
  as measured in Chromium, not on Android:
  a block set just before the app is killed can be lost,
  while one set before Back is kept.
  A clock set forward past the day ends the block;
  one set back neither ends it early nor makes it last more than a day from
  then, since a time later than the clock shows counts as now.
  An answer that comes after its sheet was closed changes no other sheet and is
  not told; only where a held sheet was closed all the same (Escape twice) are
  `check_failed`, `other_server` and `save_failed` said as a message.
  After `check_failed` the focus is on Cancel.
  A `listed` names the saved server, by the `id` in the refusal's `params`,
  and closes the sheet.
  While a link came meanwhile or another sheet waits, the server added is shown
  and said, and its page is not opened.
  A user with a second factor gives its code in the same sheet;
  a factor to set up, or a sign-in that failed after the check, is said,
  the server staying added and its page opened.
  **The comparison** (D56-A) stands in the same sheet where no check can be made
  of a server typed or found: no box CA, no users, a stretching above the
  ceiling, or "I sign in another way".
  One field takes the server's link or a fingerprint `massimo tls show`
  prints, of the box CA key or of the certificate, the certificate's with its
  separators or without, in any case, a box CA key's in its own case, each
  whole.
  Only that text answers it: a scanned code or an opened link is a link add of
  its own.
  The page shows, logs and writes to the document nothing of what the server
  showed, before a mismatch or after it, and offers no Trust.
  On a match the server is pinned and saved, and its own page signs in.
  The Trust sheet stays for a saved server, and asks about a redirect that did
  not move the address for good, a new server's too, where the phone trusts the
  target's certificate or the server has just been compared.
- **Adding by address.**
  A URL is probed as it is (with `/` added);
  `host:port` as `https://` and then `http://`;
  `host` alone as `https://host/`, `http://host/`, `https://host:8099/`
  and `http://host:8099/`.
  The first answer in that order wins, an untrusted certificate being an answer;
  for a new server, a plain answer counts only as "Plain HTTP, for a new server"
  says below.
  An address in the private ranges (RFC 1918, loopback, link-local,
  IPv6 unique local, a `.local` name) becomes the server's `lan`,
  any other its `remote`.
- **A certificate the phone does not trust**, self-signed or signed by the
  server's own CA, comes back `trusted: false` with its fingerprint,
  and with `ca` where the box's CA signed it:
  a new server is confirmed by the password, or compared
  ("The sign-in at a new server").
  For a saved server with none pinned, the sheet shows the CA key's fingerprint
  where there is one, else the certificate's,
  the user compares it with the server's log or `massimo tls show`
  ("box CA key"),
  and Trust `trust`s the certificate.
  A saved server without a CA that shows another certificate shows the old
  and the new fingerprint and opens only once the new one is trusted the same
  way.
  A saved server with a CA, confirmed or learned, that shows another CA's
  certificate, or one its CA did not sign, is asked no question:
  the row says the certificate changed and its info shows the old and the new
  fingerprint as information, and a tap says the error
  (`connect.caOther`) and opens nothing ("**No question for a server with a CA**").
  Where a redirect led there (`moved_to`), the sheet names both addresses,
  as every text of a redirect does, without their paths,
  and names none where only the path changed.
  A new server is added at that address only where it moved for good
  (`moved_for_good`) on the same host; else at the address typed,
  and unless it moved so, the page asks first, naming both:
  above the sign-in or the comparison, or, where the phone trusts that
  target's certificate, about the redirect, whose certificate is then trusted
  for that target.
- **Plain HTTP** is allowed for a server without a CA;
  the page warns for an `http://` address outside the private ranges,
  where anyone on the way can read the token and change the page,
  and marks such a server with the badge "http" on its row
  and as not private in Info.
  For a `node` that a saved server with a CA has,
  Add takes no `http://` answer: where `https://` does not answer,
  the step down to `http://` is refused, the toast says why,
  and nothing is added.
- **Plain HTTP, for a new server** (AP AppPages v2.2, Block 31, D57-A).
  A new server is added over plain HTTP only where the user typed `http://`
  in front of its address, and after a question:
  "Add the server at {address} without encryption?",
  on the question sheet, the focus on Cancel,
  which adds nothing and leaves what was typed.
  It is asked once the address answered, before anything is saved,
  and, where a typed `http://` redirects, after the redirect's own questions,
  only where the address saved is plain.
  Its answer that goes on is amber, as one that goes against advice.
  Without the typed `http://`, a plain answer adds nothing:
  the toast says that the server answers only without encryption
  and to type its address with `http://` in front.
  An `https://` answer later in the order wins over such a one.
  One plain answer goes on: a redirect to `https://` on the same host,
  with the target's checks and questions, and the `https://` address is saved,
  where `http://` was typed too, since nothing then goes unencrypted.
  Without the typed `http://` a redirect to another host is not followed,
  and the toast says where it leads (`connect.fpMoved`).
  The found list and a pasted link never count as typed.
  The server on this phone is no exception: **Open this phone's server** adds
  it over TLS, at the loopback address the add-on gives (AP MobileApp v2.7).
  Saved servers, their settings and their probes are unchanged,
  as is Add at an address that answers with a saved server's `node`.
- **A server's name.**
  A server added from discovery is named as discovery heard it;
  one added by its address is named by its host and port (`192.168.1.20:8099`,
  `home.example.net`), unless discovery heard its `node` before.
  A `found` service whose `node` is a saved server's that is still named by
  one of its addresses gives that server its `name`,
  saved; a name the user gave stays.
  A row shows the address only where it differs from the name.
  A row is two columns, a badge on it or not (AP AppPages v2.2, Block 31,
  D58-A): the text at the left and **Add** at the right, centred on the row's
  height; in the text the name, the badge beside it (below a long name),
  and the address on a line of its own, which breaks only where it is wider
  than the column.
  The found list holds one entry an address and one a server,
  and not the phone's own while its server runs
  ("The server on the phone", "On its own phone"):
  what is heard replaces the entry with its node or its address,
  but an announcement without TLS never replaces one with TLS of the same node,
  while one with TLS replaces one without
  (a row of a server announced without TLS has the badge "http",
  and its Add takes no plain answer, "Plain HTTP, for a new server");
  and an entry left at that address by an older announcement goes, as one does
  where a saved server is heard there, by its address or its node;
  a row's **Add** adds the entry the list holds at the tap, with the name and
  the node last heard.
- **Which address.**
  The page probes both addresses of a server with its `fp` and its `id`,
  and takes the one that answers with the server's `node`, the LAN one first,
  at its `moved_to` where a redirect led on;
  for a server with a CA, what a plain address says itself counts for nothing,
  its redirect aside ("The server's CA");
  it probes again on a `network` event, and with ↻.
  An address that answers with another `node` is none of the server's:
  where no address answers with its own,
  the row says another server answers there (D164-C),
  and no page opens there until the user takes it on (`takeNode`);
  an answer without a `node` names no server,
  and the row says the server is not reachable;
  a name that cannot be looked up, as where the phone has no internet,
  is said in one plain sentence.
  The adapter chooses so too where it opens a server itself,
  at its start (`start`), showing a spinner from its first frame until the page
  is there (a server with a way at home is chosen for as "The way at home" says):
  it takes the LAN address as soon as it answers,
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
  A `lan` at the phone's own loopback is probed again first,
  and stays while it answers
  ("The server on the phone", "On its own phone").
  The move never weakens the server:
  the new address is a private host's;
  an `https://` `lan` never becomes `http://`;
  an `http://` address is taken where the saved `lan` is `http://` too,
  whatever the remote one is and whether or not the server has an `fp`,
  which covers only `https://` (plain at home beside a TLS proxy outside),
  else only where the server has neither an `fp` nor an `https://` address,
  so an empty `lan` beside an `https://` remote takes none;
  for a server with a CA an `http://` address is never taken,
  nor even probed;
  an `https://` address, for a server with a CA, must pass its check,
  and for one with an `fp` alone must show that very certificate;
  an address that redirects is none;
  a probe of it, with the server's `fp` for `https://`,
  must answer with the server's `node`.
  A server with a CA or an `fp` moves to an `https://` address at once,
  its certificate proving it the server's.
  Any other move waits for a tap (H7-move: A):
  the move sheet names the server, the address found and the saved `lan`,
  and says to take it only on a network one trusts;
  only **Use it** saves it, so an advert on a foreign network
  that answers the probe with the server's `node` is not taken unasked.
  **Not now**, Escape and Back change nothing,
  and the same address is not asked again for that server
  until the page loads again (kept in the page, not stored).
  One sheet shows at a time, and the question of a move none while another sheet is
  asked, open or waiting ("One sheet at a time");
  a move that comes meanwhile is dropped,
  and asked at the server's next probe (a `network` event, ↻, a search).
  The move is saved onto the server as the list holds it after that probe,
  and only while its `lan`, `fp` and `node` are unchanged
  and it still does not answer at its `lan`;
  after **Use it**, while its `lan`, `fp` and `node` are unchanged.
  Add, for an address that answers with a saved server's `node`,
  changes nothing of that server, neither an address nor its `fp`:
  the toast names the server and the address or addresses it is saved at,
  says to remove it first and add the link again if it is not the user's
  server (a link that squats a real node id is seen and undone so),
  and says to change its addresses under Connection in its settings,
  and, for a server without a CA, to trust a changed certificate by a tap on its row.
  The one exception fills an empty address of a server with an `fp`:
  an `https://` address that a probe with that `fp` and the server's `id`
  finds answering with the server's `node`, under its CA or with that very
  certificate.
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
  is not sent, from the panel's **Sign out** or the row's ⋯, and a
  **Sign out** drawn while it runs is drawn busy, the ⋯'s item off.
  Sign out of all, too, runs once at a time; it waits for the sign-outs that
  run, and none starts while it runs, the open settings' **Sign out** busy
  till it ends.
- **The server and its certificate.**
  The probe's result at the address in use gives a server's Info section
  the server's version (`version`), beside its `node`, and the certificate;
  "trusted since" is `trusted_at` where the certificate is the one pinned,
  and the phone's certificate authorities where none is pinned.
- **Another server at the addresses.**
  A server answering with another `node` (D164-C, F50) may be the same box,
  set up anew with a new store, or a server put in its place,
  by the user or by another:
  the page never takes it on of itself.
  The take-on asks for its id typed,
  as Keep it open asks for the page's address,
  and `takeNode` checks the addresses again before it saves:
  what was bound to the old node, the kept login and its key,
  the session held, the keys and sessions left there and the server's CA,
  goes,
  so that nothing made at the server before reaches the new one
  and the new one is trusted anew.
- **The login by fingerprint** is the next section's:
  a tap opens a server with `open(id, url)`, the asking left to the app,
  one opening at a time,
  so that a second tap while the prompt shows asks nothing;
  the row's ⋯ Sign in another way… with `open(id, url, {signIn: true})`;
  an opening that rejects reads the list again, a kept key refused being gone;
  **Forget login…** calls `forget(id, url)` with the address the probe chose,
  and "Forget all stored credentials" `forgetAll()`;
  a Forget login or a Sign out the server did not answer, and a Remove that failed,
  probe the server again, so that what needs it turns off at once;
  a tap opens where the last probe found the server,
  its page coming back to the list where it fails to load (D109-A).
- **The keys left.**
  A server's settings show each of its `unrevoked` keys,
  and **Show in My profile** opens `<address>#profile?key=<id>` at the
  address the probe chose (`open`), where the server's page marks the key
  and brings it into view once it is signed in.
  **Remove** passes the address the probe chose, so that a kept login is
  forgotten there first, or the session signed out there.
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
  Nor does the app learn the server's clock from a plain answer
  ("The server's clock", D32-A).
  An invitation's code goes to an `https://` address alone
  ("An invitation's link").
  A tap on the server, or the page's opening of it, works as before,
  at an `http://` address too: it opens the page, the page's own sign-in
  and `setToken` are checked as usual, the fingerprint is asked where the
  server's rule asks for it, and the revoke codes go at the address opened.
  Forget login, Remove, Sign out, Sign out of all and Store login are the user's
  own acts and run as before.
  The login by fingerprint needs an `https://` address (AP ServerTrust, D26-A):
  the app never sends the kept key, the long-lived one, to an `http://` address,
  in the home network or out of it, whether the user's tap or the page asks.
  That holds for the login (`login.fingerprint`, `open` with `login`,
  a tap that would ask for the key) and for Forget login's revoke by the key itself
  (no prompt then: the key is left by its id with its revoke code,
  which the next contact at an `https://` address posts).
  A server with a plain address alone signs in by the password;
  a session, which is no key, goes as it did after a tap.
  A session bound to the phone (a key's, "The login bound to the phone")
  is held at a plain address only where it was made at the same server's
  `https://` address; there the phone's proof goes with the user's own acts
  as at any other address (AP ServerTrust, D31-A), and the key's secret never.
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
  The probe, `GET /healthz`, carries nothing secret and goes as before.
  For a server that has shown a CA it takes nothing from a plain address but
  a redirect, and the user's acts go over plain HTTP no more than the app's
  own ("The server's CA").
  All of the above holds for a server without a CA.

## The server's CA

The app trusts a server by the key of its box's CA (AP ServerTrust, D1-A),
at every address: a certificate that CA signed, within its dates,
is the server's, whatever names it has,
so that a renewal and a new address ask nothing.
The rules are the adapter's (`CaTrust.kt`, `Prober.kt`, `ServerApi.kt`,
and `MainActivity.onReceivedSslError` for the WebView), and compare the
server's certificate alone, never its chain.
The signed answer's certificate, common name `massimo server proof`, is
never taken as a server's, although the CA signed it.
A certificate the CA signed that is outside its dates is an error,
which names them and the phone's clock: no question is asked,
and no trust of the user's replaces the CA for it.

- **Pinning.**
  The CA is read at the first contact: the box's CA, known by its subject,
  in the chain of the certificate shown as the user confirms a new server
  ("The sign-in at a new server") or trusts a saved one's
  (the sheet shows its key's fingerprint),
  or in the chain of the very certificate pinned already.
  A server without a CA is trusted as before (D3-A).
  A CA once held is not changed by the user's trust: **No question for a
  server with a CA**, below.
- **Never less than before** (AP ServerTrust, Block 8; D3-A).
  A server that has shown a CA, pinned or learned,
  is never reached over plain HTTP:
  nothing is sent there, and nothing is taken from there but the pointer.
  The probe asks an `http://` address of it, carrying nothing held,
  for a redirect alone:
  the address's own answer counts for nothing, not for reachability,
  its `node`, a move or an opened page,
  and only an `https://` target that passes the check does ("**A redirect**"),
  as a server of this release redirects plain HTTP from the network to
  `https://` on the same port (docs/api-v1.md).
  A tap and `open` load that target;
  no tap, no opening at the start and no restored page loads an `http://`
  address;
  no announcement moves its `lan` to one;
  Add takes no step down to `http://` for its `node`.
  An `http://` address that answers for itself instead,
  as one the server allows plain HTTP to, is not reachable
  until it is changed to `https://`.
  Nor is it reached by the certificate authorities of the phone alone:
  where those vouch for an address's certificate, it counts only with the
  signed answer (below),
  for the app's own requests and for the page it loads.
  The take-on of another node (`takeNode`) drops the CA with the node,
  and the new one is trusted anew.
  Where nothing of such a server is opened, the words say why:
  the probe's own error, that the address was not reached,
  or that it did not show it is the server.
  The last says what helps where the server is the right one,
  a box set up anew among the causes:
  to remove the server and add it again;
  not where the address asked to be asked later,
  or the trust question answers it.
  A server's CA is taken away, or added to, in two ways only:
  the take-on, where another server id answers,
  and Remove with a new Add, which knows nothing of the removed server's CA
  ("**No question for a server with a CA**").
  A redirect of a plain address may be anyone's,
  so whoever answers there can name a target of their own with a certificate
  that nobody vouches for;
  for a server with a CA that target is not opened,
  and the error says so, with no question.
- **No question for a server with a CA** (D39-D).
  A server that has a CA, confirmed or learned, gets no certificate question.
  Where it answers with another CA's key, or with a certificate that does not
  fit its CA, at an address of its own or at a redirect's target,
  the page shows one error and nothing else
  (`connect.caOther`, with the address):
  the app does not go on, and the user is told to get in touch with the
  administrator, or, where the administrator says the server was reinstalled,
  to remove the server and add it again.
  There is no "certificate changed" sheet, no **Trust**, and no replacing,
  dropping, confirming of a learned key, or adding of a key beside it.
  The row still says the certificate changed, and the server's info shows the
  old and the new fingerprint, as information.
  The app enforces it as the page does:
  `trust` of a server with a CA refuses with the `code` `ca_kept`,
  whoever calls it, except for a certificate its own CA signed,
  which changes nothing;
  `save` refuses a changed `node` of such a server, which drops the CA with it;
  only `takeNode`, which the user confirms by the id typed, takes another node.
  The take-on's warning ends: if the administrator has not told the user that
  the server was reinstalled or replaced, not to take it on,
  but to cancel and get in touch with the administrator.
  What the user trusted by hand of a server with a CA before this release
  stays; a wrong learned key, or the CA of a reinstalled server, is now put
  right by Remove and a new Add.
- **From a public address** (D37-A).
  A server with neither a CA nor a pinned fingerprint, a redirect's included,
  gives its CA's public key in the signed answer (`Asker.learn`):
  asked at an `https://` address saved as the server's,
  never at a redirect's target that is not saved,
  never at an address written as a number,
  before anything held goes there,
  and once for an address while the app runs.
  A network failure, a `429` or a `5xx` counts for no asking,
  and the whole asking has a time limit.
  The system's authorities, never one a user added,
  must vouch for the certificate of that connection, for both kinds of answer,
  and the answer is checked as a pinned CA's is, under the key it carries.
  The key is kept only where the record still has the node and the address
  asked and still nothing pinned.
  Where there is no such answer, nothing changes and nothing is shown.
- **A learned key only narrows.**
  It is stored apart from a pinned CA (`learned_ca`, `gone.json` too),
  and no user confirmed it, so it makes no certificate the server's by itself.
  An address takes what the app holds
  where the system's authorities vouch for its certificate and its name
  and a signed answer under the key proves it, never by the system alone;
  a plain `http://` address is asked for its redirect alone
  ("**Never less than before**").
  Where the answer fails under the key, the message says to remove the server
  and add it again.
  A learned key opens no address by itself.
  A certificate the system does not vouch for, the box's own at the server's
  LAN address for one, is refused:
  nothing is asked, nothing is loosened, no signed answer passes it,
  and the key is not confirmed by it, the CA that signed it being the same
  or not (D40-A; "**No question for a server with a CA**").
  The error says that the certificate at that address is not proven to be the
  server's (`connect.caLearned`), not that the CA is another one,
  which it says only for a CA the user confirmed (`connect.caOther`).
  The ways on are the server's public address, which the system vouches for
  and the key proves,
  and Remove with a new Add at the LAN address,
  where the sign-in that confirms a new server pins the box CA key
  ("The sign-in at a new server");
  the public address is then added under Connection in the server's settings,
  or by Add, which fills the empty address of a server whose CA is pinned
  where the address passes its check.
  Where the server has told the app of a reverse proxy in the home network,
  such a server is reached there under its public address
  ("The way at home").
  The first proof is trust on first use:
  a wrong key learned then makes the real server's public address fail
  until the server is removed and added again.
  A server added by a link that carries a `ca`, at an address the app asks,
  is the exception: the link's hash is the confirmation, so that the key is
  compared with it at the add and pinned as one the user confirmed, never
  learned ("The link that adds a server"); a key whose fingerprint is another's
  is refused there, so that a certificate for the public name held at that
  asking plants nothing. An address the app does not ask (plain, or written as
  a number) proves a link's `ca` only by a box CA's signature; a server added
  by its address learns its key at the first asking as before.
- **The hand-over** (D18-A).
  Where the certificate of a server with a pinned fingerprint and no CA is
  another, the app asks `GET /api/v1/key-statements`, with nothing it holds,
  and follows a statement of the kind `certificate` that names the server's node
  and the pinned certificate, signed by that certificate's key,
  where the certificate of that connection is one the named CA signed.
  The pinned certificate must be self-signed: one a CA signed takes its CA
  from the chain alone, and signs no hand-over.
  Its dates are not read.
  From then on the old fingerprint counts for nothing.
- **A new key** (D21-D).
  Statements of the kind `ca`, a chain of at most eight from the pinned CA,
  for the server's node,
  the certificate of the connection under the last one's CA,
  move the app to that CA.
  It forgets the session held and tells the user once that the server has a new
  key.
- **An address the CA did not sign for**,
  a public or proxied one with another certificate,
  is the server's only by the signed answer (docs/api-v1.md,
  "The signed answer"), asked with nothing held before a session is checked,
  a token handed to a page, a key or a revoke code sent, or a key proof signed.
  Here the pinned key decides, and the answer's `ca_key` is not read.
  The answer's certificate is the pinned CA's,
  with the subject `massimo server proof`, within its dates;
  its signature verifies, and its purpose, random number,
  node and kind are each what was asked.
  A `cert` answer names the certificate the app saw, within its dates;
  an `origin` answer names the address asked, and counts only where the
  system's authorities vouched for it.
  An address that answered `cert` once is never taken with `origin`.
  The result is kept for the address and the certificate while the app runs.
  An address that does not prove itself gets nothing: the row says so.
  A server with a CA gets nothing over `http://`.
- **Which address for what is held.**
  For a server with a CA, pinned or learned,
  where the plain LAN address answers and the `https://` one answers too,
  the `https://` one is the address found:
  a tap opens it,
  and the session's check with its revoke codes and keys left,
  Sign out, Sign out of all, Forget login, Forget all, Remove,
  Store login and the password's proof go to it.
- **The WebView** asks the app only about a certificate the phone does
  not trust: it proceeds for one the CA signed or a signed answer named,
  else for the pinned fingerprint of a server without a CA.
  A certificate the phone's own authorities trust, the WebView loads by itself,
  without asking the app.
  So a page of a server with a CA is loaded only from an `https://` address
  that has just shown it is the server's:
  `open` asks the address anew first, before any prompt, and refuses where it
  does not;
  Open at start opens only an address its probe found proven;
  and the page the WebView would restore after the system ended the app is
  dropped, for the list, where the run has not proven its address,
  as any page whose server was removed meanwhile is.
  The adapter also hands such a page no token and signs no proof until the
  address has proved itself,
  and it asks the address anew each time it hands a page the token.
  What the WebView fetches after the page loaded,
  and a certificate that changes then, the app does not see.
- **A redirect** (D25-C).
  The probe follows a `301` or `302`, five in a row at most, never to `http://`;
  no other request follows one.
  A server with a CA, confirmed or learned, takes a target that passes its
  check, and fails any other without a question.
  A saved server without a CA
  asks the trust question once for a target, which names both addresses;
  what the user trusts there is kept for that origin,
  beside the server's pinned certificate, which stays.
  A redirect over plain HTTP may be anyone's:
  it leads only to a target that must pass the same check,
  and it never replaces the saved address.
  A `301` replaces the saved address only where every redirect of the chain was
  a `301` over HTTPS from an address that passed the check, and the target
  passed it without a question; else the address is used while the app runs.
  At a first contact the same holds, on the same host alone
  ("How the page uses it").

The signed answer and the statements are asked with no `Origin` header,
so that the server's cross-origin protection refuses neither behind a proxy that
rewrites `Host`.

### The password confirms the server

A server the app trusts nothing of yet is added by signing in at it
(AP AppPages v2.2, Block 31, D55-A).
The connect page runs OPAQUE (docs/api-v1.md, "The sign-in by OPAQUE"):
it hands the app KE1, gets KE2 and `ksf`, and hands back KE3.
The app (`SignIn.kt`) compares and pins: no argument names a key to pin,
and no answer of a call holds the CA's key, its fingerprint
or words of the server's before the check has passed.

**Where the name goes.**
`signInStart` sends `user` and `ke1` to `url` only

- where the handshake shows a box CA that signed the server's certificate,
  within its dates, and where `ca` is given, one of that fingerprint; or
- where `linkKey` proved the key of `ca` for `node` at this very `url`
  while the process runs, as behind a public certificate or a proxy.

Otherwise the handshake fails, and nothing is sent.
No redirect is followed, and plain HTTP is refused.

**Where KE3 goes.**
`signInFinish` sends it only after all of the following, in this order:

1. the answer's `check` (docs/api-v1.md, "The server check") is the one
   of the CA key of that handshake, or of the key `linkKey` proved,
   compared in constant time; a `check` or `node_id` not there is a wrong one;
2. the answer's `node_id` is a server id, is `node` where one was given,
   and is what `/healthz` answers over that key;
3. no server of that `node_id` is kept: a listed one stays as it is;
4. the server is saved with the CA key pinned, and with the fingerprint
   of the certificate where the CA signed the one shown, in one write.

KE3 then goes over that pin alone.
The addresses are `url` and the link's `addresses`, the plain ones left out,
a private one as `lan` and another as `remote`, the first of each.
Where `login/finish` then fails, the server stays saved and pinned,
and the answer is `{server, failed: true}`.
The session is kept as `setToken` keeps one; the page never gets the token.
`{server, user}` names the user signed in, and `server` is as `save` answers.
`{server, step}` is a second factor's pending step, with `second`, `pending`,
`expires_at`, `recovery_left` and `skew` as `proofSecond` has them.

**The handle** is good once, for a minute, and one sign-in runs at a time.
The page gone or loaded anew drops it.
Every end of a started sign-in before the finish's request sends the server
64 zero bytes as KE3, over the same trust,
which opens nothing and lets the address go.
No call waits for the server's answer to that longer than 3 s;
the request runs to its end behind the call.
A drop, or a page gone, does not stop a `signInFinish` already running.

**Arguments and answers.**
`url` ends in `/`; one that does not is refused.
`ksf` is `m=<digits>,t=<digits>,p=<digits>`
and `ke2` 427 characters of base64url;
an answer of another form is refused (`unreached`),
so that neither carries words of the server's.
`step.second` is one of docs/api-v1.md's:
`signInSecond` answers `totp` alone,
and `setup_code` and `enrol` go on at the server's page.
A `user` of `""` is signed in, the name not read.
A server removed from the list while the finish runs gets no session,
and the answer is `{server, failed: true}`.

**The codes.**
A refusal rejects with an error whose `code` is one of these.
Its message is the code itself, for the page to show its own text,
except `cert_dates`, which carries the app's,
and `save_failed`, whose message is the phone's reason,
for the page's "Not saved: {error}".

| Code | From | When |
|---|---|---|
| `no_box_ca` | start | no box CA signed the certificate shown, and `linkKey` proved none at `url`: for **Add** the page goes on by comparing, for a link it refuses ("The link that adds a server") |
| `ca_other` | start | the box CA's key is not the one of `ca`, or changed between two handshakes |
| `cert_dates` | start | the certificate is outside its dates |
| `no_users` | start | the server has no user yet (`409`) |
| `busy` | start | a sign-in is under way here, or the server holds or locks out the address (`429`) |
| `unreached` | start, finish | no answer, or one that is none of a sign-in |
| `expired` | start, finish | the handle is not good any more, or the page was loaded anew meanwhile |
| `check_failed` | finish | `check` or `node_id` is missing, or `check` differs |
| `other_server` | finish | `node_id` is not the one announced or linked, or not `/healthz`'s |
| `listed` | finish | the server is in the list already; `params` is `{id}`, the saved server's |
| `save_failed` | finish | the store could not be written: nothing is kept |

A `url` that is no address rejects with `err_bad_address`'s text,
and a plain one, or an argument missing or too long, as any bad call does,
both without a `code`.
`signInSecond` rejects as `proofSecond` does, with the server's `code`
(`2fa_wrong`, `2fa_not_started` and the others of docs/api-v1.md).

**Its limits** are those of `check` (docs/api-v1.md, "The server check"):
any server that holds a record of the same password can make one
for its own CA, whatever node id it names.

### The way at home

A server with a public `https://` address keeps one page, the public address's,
at home and away: one origin and one sign-in, and a change of network keeps
the page (AP ServerTrust, Block 13).
There are two ways at home:

- **The box's own address**, for a server whose CA the app has pinned, so that
  the box's certificate is taken there: saved as its LAN address or told by the
  server, with the same path as the public one.
- **The reverse proxy's address** (D53-A), for any server, one of which the app
  holds only a key learned on first use among them: told by the server alone
  ([reverse-proxy.md](reverse-proxy.md), "At home, past the proxy").
  The certificate there is the public one, and only the system's check for the
  public name counts: no pinned CA, pinned certificate or learned key widens
  it, for the page and for the app's own requests.

Both need a WebView that can be told to use a proxy (`PROXY_OVERRIDE`).
A server without a way is opened at the address its probe found, as before;
so a server of which the app holds only a learned key, and that names no
proxy's address, shows the error of "**Never less than before**" at its home
address.

- **Which way.**
  The ways at home are the box's addresses, the saved one before a told one,
  then the reverse proxy's;
  which side is asked first is the network's (AP ServerTrust, D54-D).
  Where it **looks like home**,
  the ways at home and the public address are both tried, home 50 ms ahead,
  and the first whose probe passes wins:
  a host that only takes a connection drops nothing.
  Among the ways at home an earlier one is waited for only a moment after a
  later one passed.
  Elsewhere the public address is tried first,
  and the ways at home only where it fails or has not passed within a second.
  A network looks like home where one of its address ranges holds an address of
  a way at home (a name is resolved first,
  and one that does not resolve is not home),
  or where a way at home has answered on this range with this gateway before
  (a range without a gateway, as a VPN's, is not remembered);
  the app keeps that with the server, the newest twelve,
  and forgets them with it.
  The ranges and the gateway are what Android says of the network without a
  permission for the location; no network name is read.
  The box's address is probed by the address itself and checked against the
  pinned CA before anything goes there that names the public host.
  A saved plain `http://` LAN address is asked for its redirect alone,
  and the `https://` address it leads to is the way.
  The proxy's address is asked under the public name, and nothing is sent there
  before the system's check of the certificate and its name passes;
  the server's other checks, its node and its signed answer, then hold as at
  the public address, and a redirect is not followed.
- **The proxy in the app.**
  The page is loaded at the public address, and the WebView reaches that host
  through a proxy inside the app, on `127.0.0.1` alone, at a port new for each
  way.
  It opens a tunnel to the one address of the way and nowhere else, and ends no
  TLS: the WebView checks the certificate as for any page.
  On the box's way the box's own certificate is taken by the pinned CA;
  on the reverse proxy's way nothing the app pinned opens a page.
  The proxy asks a password that is made anew for each process, so that another
  app on the phone cannot use it.
  Few connections without it wait at once, each a short time, and they take no
  tunnel's place.
  The WebView asks the app for it by host alone, with no port, so it is given
  only from the moment the WebView has taken the proxy until it is told to
  drop it, and the WebView then reaches `127.0.0.1`, the one
  host it is given for, through the proxy too, which refuses it: another app's
  server there cannot ask for it in the proxy's name.
  Of a name's addresses, one that does not answer is waited for a moment alone
  before the next is tried beside it.
  The app's own requests go to the box's address directly, and to the reverse
  proxy's through a proxy of the same kind of their own, under the public name.
- **A change of network.**
  When the phone's default network changes, when the app comes to the front on
  another network, and when the way reaches nothing or shows a certificate the
  app does not take,
  the app chooses again and moves the page to the way that holds, without
  loading it again.
  A certificate refused at a way at home, or in the moment after it was left,
  is told to the user where no other way holds, and where the same way comes
  back, whatever was refused there, though not where the word came late from a
  way just left; where another holds, the page is moved to it, and loaded again
  if it was the page that was refused.
  Where no way holds, the page stays and says that the server cannot be reached.
  A way at home that the app first learns of while the page is shown is taken at
  the next such change or opening, and loads the page once more.
  On a way at home the WebView's cache is cleared; on the reverse proxy's way
  and on the public one, what the WebView took of the box's certificate is
  forgotten.
- **Where the box is at home.**
  Over the session it holds, at an `https://` address, the app asks
  `GET /api/v1/app-link` and keeps the answer's `lan` and `proxy_lan` addresses
  with the server: at a probe of the list, when the page asks for its token,
  and when it signs in, so that it has them before the public address is lost.
  The list's probe asks a told address only where the saved ones do not answer.
  A told address that another saved server has is left out, so that no
  server's word takes what the app sends to another.
  A box that listens on loopback alone names none, and one in a container may
  name a wrong one: the setting `MASSIMO_LAN_ADDRESSES` says them
  ([server.md](server.md), "One name at home and away").
  The reverse proxy's is named by `MASSIMO_PROXY_LAN_ADDRESS` alone.
- **A public address for a server found on the LAN.**
  A server added from the LAN holds the box's address and its CA but no public
  address, so that away from home it has no way and the box's addresses are not
  learned.
  Once the app holds a session there and the page has the server answering at an
  `https://` address, the page asks the app for an offer (`remoteOffer`): the app
  reads the link's `addresses` over the pinned route and offers the one
  `https://` address of a public host: a DNS name or a public IP address, not an
  IP address of a private, loopback, link-local or shared range (one of IPv6 that
  holds an IPv4 address, as `::ffff:`, NAT64 and 6to4 do, is judged by it, and an
  IPv4 octet with a leading zero is none), not a name of the home network:
  `.local`, `.localhost`, `.lan`, `.home`, `.internal`, `.home.arpa`,
  `.localdomain`, `.corp` or `.intranet`, or one without a dot; not any place the
  server is reached at in the home network: its own LAN address, those it told of
  before and those its link tells of now (`lan` and `proxy_lan`, the box's
  configured names among them, which may be no reserved name); with no user,
  query or fragment.
  Where the server has a public address already (by link, QR code or by hand),
  the link names no such address or **several**, or the user said No to it
  before, there is no question and nothing is done; the user can still type an
  address in the server's settings.
  The question, in the move sheet, reads "Also use *host* when you are away from
  home?" and names the host as the app dials it, with its name in its own letters
  beside it where it is written in punycode; the address is not used before Yes.
  Yes saves it as the server's remote address through the same checks as any
  saved address and learns the box's addresses at home (`remoteAnswer`); No
  keeps the address as declined with the server, as its origin, so that no other
  path of the same host is offered; Escape and Back answer nothing, and the
  question comes again when the page loads again.
  An answer counts only for the address the app offered last for that server and
  the node it had then: Yes writes the address only where the server still has no
  remote address, as one change, and nothing is changed otherwise.
  The question never queues behind or over another sheet or dialog, nor another
  server's question; the server is asked at a later check.
  Every way proves the box's key before it is used, so a wrong address cannot take
  the server over.
- **The end of a way.**
  Leaving the server's page ends it, as do removing the server and changing its
  addresses.
  A new process starts without one and restores no page of a server with a CA:
  the list, or the open at start, takes it again.

A debug build also trusts a certificate authority the user added on the phone
(`app/src/debug/res/xml/network_security_config.xml`, for the emulator's tests);
a release build trusts the system's authorities alone.

## The login by fingerprint

A session of the app is named by the app's agent,
`Massimo/<version> (Android <release>; <model>)`:
the login by fingerprint sends it as the `label`,
and the page's password, one-time code and provider sign-ins
send the part of the User-Agent before the WebView's own (`login.js`, `appLabel`),
so that the server's cut of a long User-Agent does not name them
(AP MobileApp v1.7, D190-B; the provider's, D195-A).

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
noting the key's id as Forget login does below (AP MobileApp, D142-A);
the key's session, made by an earlier login, ends with the new secret.
A key held to a list of addresses (`allowed_from`, AP KeyLife v1.3,
Block 11) is not meant for the phone's key, which moves between networks:
the app makes its key without one,
and a list set on it in a browser refuses the login by fingerprint from every
other address with `401` `token_wrong`,
as an ended token is answered (AP MobileApp v1.7, D150-F;
the `403` `key_address_refused` of 0.18.0-alpha.1 is gone,
and the `403` is a disabled user's or role's alone):
the app takes it for a key that ended and forgets the kept login,
and the refused address is on the key's row under My profile.
A key bound to the phone holds no list (below).
Forget login before that login (AP KeyLife, D13-A)
cannot tell that case from a key revoked or ended already:
without a session held, the app revokes the key with the old secret it holds
(`DELETE /api/v1/me/token`);
the server refuses it (`401`) as a token that ended,
which it does for a key revoked, ended and given a new secret alike.
Forget login then says what happened and no more (AP MobileApp, D142-A):
the login is off on this phone and the app signed out (`refused`),
whether the key's id is known or not;
it says neither that the key was revoked nor that it lives.
Forget login notes the key's id as left in `unrevoked`, marked `refused`,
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
With a password session held, Forget login revokes the key by its id
(`DELETE /api/v1/users/{name}/tokens/{id}`), its new secret with it.
After Exit nothing is sent (D134-A):
a revoke stopped so is a failure, not a refusal.

**A key the server answers `403`** on Forget login, its own revoke (AP MobileApp,
D141-A), is one of a disabled user or of a disabled role
(a list of addresses answers `401` since D150-F, which D160-A below takes up).
The app does not wait for the next contact:
it posts the key's revoke code at once, `POST /api/v1/tokens/revoke`,
which needs no token,
and matches a live key by its code whatever its address list,
user or role says (`revokeByCode`, `internal/server/login_api.go`:
the code's hash and a key not revoked, nothing else).
A `204` is a revoked key, and Forget login says so as for any revoked key.
It is not proof, since the server answers `204` to every code:
after a `403` the code matches the live key, except for a key made
before the server kept revoke codes and never accepted since;
there Forget login says revoked while the key lives on,
and the app cannot check this.
No answer, or any failure of that second request,
leaves the key by its id with its code,
as a Forget login the server did not answer does:
Forget login says that the server did not answer,
and that the app revokes the key the next time it reaches the server.
After Exit the second request is not sent.

**A key the server answers `401`** on Forget login, its own revoke,
is sent by its revoke code at once too (AP MobileApp v1.7, D160-A),
in a second request as after a `403`: a key held to a list from another address,
or one whose signature is refused, answers `401` and may live on, and the code,
which needs no token, ends it where it matches.
The key stays noted as refused, `refused` `true`,
and Forget login's words do not change:
the code's own answer is the same `204` for every code,
and changes nothing the app says.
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
with the eye where the server's `/healthz` says so
(`password_reveal` of the probe's answer of the address the password goes to,
read at each opening, never stored, and none where no current answer says so;
the field only shows or hides the eye, whatever its value, and loosens nothing),
makes its proof (`proofStart`, `proofFinish`) and keeps again with it,
which the key's request carries as `X-Massimo-Password-Proof`
(AP MobileApp, D162-A),
beside its `bind_key` and `bind_proof` where the server can bind:
the server judges `bind_proof` first, so a `401` `clock_off` spends no proof,
and the request sent once more carries the same.
A way the dialog cannot answer at once, a sign-in through a provider,
or a password that has none of OPAQUE yet (`v1`), keeps nothing, said so;
on a server's page, signed in with the password again, its key is made.

A scoped user, a guest among them, keeps the login like anyone:
the app lists, makes and revokes its keys under
`/api/v1/users/{name}/tokens` with its own name,
which the server answers a scoped user as its own profile's routes
(docs/api-v1.md, "Your own profile"; AP Apartments v1.6, D69-A).

A guest who joins by an invitation ("An invitation's link")
ends at the password step of the one-time code,
in a session that has given no second factor.
Where no capability of the guest's role needs one
(docs/api-v1.md, "Needing a second factor") and the guest has none,
the login is kept at once.
A guest who needs one is led to set a factor up at that sign-in:
set up, the session has passed it and makes the key;
put off, the session is limited,
and the key is refused until it is unlocked with the new one-time code,
or a factor is set up (the next paragraph).

A user with a second factor, or who needs one,
makes a key only with a session that passed it
(docs/api-v1.md, "Tokens"; AP SecondFactor v1.2, Block 5);
a sign-in through a provider passes none (v1.12, D100-C),
so such a session makes no key before it has given a code,
but where the user had the provider sign-in ask the second factor
(D104-C): the app's provider sign-in then meets the second step.
With a session from before, `keep` and `login.keep` are refused
with `403 2fa_needed_for_key`, nothing kept,
and the app shows the refusal's English text the same way,
"sign in with your second factor to make a key";
signed out and in again with the code, Store login makes its key.
The session a kept key gives has passed it where the key had,
so a login kept before the factor was turned on still signs in,
but its sessions make no key.

- **Enabling.**
  The sign-in form asks `login.status()` when it is drawn,
  and where the phone `can` shows the switch "Enable login by fingerprint".
  After a sign-in with it on, the page hands the session to `setToken` and,
  once that has answered, calls `login.keep(true)`,
  which makes the key with the session the app holds;
  where it answers a session of a key it bound,
  the page takes that one in place of the password's (D165-A, below);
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
  in the app the ☰ ends with the same entry,
  and while the server cannot be reached the header's pile offers
  **Back to the server list**, which calls `connect()` too
  (docs/use/web-basics.md, "Header").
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
  (AP MobileApp, F40; D72-B, D74-A, D166-A, D168-A, D169-C; version 5).
  A tap's `open(id, url)` applies one rule,
  so that no page opens around it (`Opening.kt`,
  a pure function with a JVM test of every row):

  | Login kept | Asked | Session held | A tap |
  |---|---|---|---|
  | none | | either | opens the page, with its session or at its sign-in card |
  | kept | `return` | in memory, not owed | the prompt, then the page with that session: asked each time it is opened, the app hidden between or not (D72-B) |
  | kept | `start` or `logout` | yes, not owed | opens the page with it: the fingerprint was asked in this run, or is asked after a logout |
  | kept | any | none | the prompt with the key, then the page with a new session (D74-A) |
  | kept | any | yes, owed a trade | the prompt with the key, then the page with a session of the key in place of the one held, any of the login's user not of the key of a login kept bound ("A session owed the trade", D166-A, D168-A, D169-C) |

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
  The row's ⋯ opens the card so, without a prompt (Sign in another way…).
  Open at start is not a tap and stays as it was:
  the card with its fingerprint button,
  but at an `https://` address alone ("Over plain HTTP");
  a session owed a trade is traded first, as a tap does (D166-A).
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
- **Forgetting it** (**Forget login…** in the server's settings, `forget`)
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
  A Sign out of all, Forget login, Remove or Forget all begun before it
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
  and so do Forget login, Forget all and Remove,
  whose revoke of the key ends its sessions.
- **The keys left.**
  A key Forget login or Forget all could not revoke,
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
  a session forgotten without the server ending it (Forget login, Forget all,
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
  that is at the app's start, a return, ↻ and a probe,
  by `open` at the address it opens,
  a server opened at the start among them (D43-A),
  and by a fingerprint login before its session's check
  ("A fingerprint login ends the others", D169-C).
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
  Forget login or Remove, meanwhile) goes no further (D131-A):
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
  A removed server that held a CA, confirmed or learned,
  has its codes taken back, or posted at a server of the list with its node,
  only where that server holds the same CA, and `trust` takes them back
  when it pins it;
  an address that shows a certificate of its own under the same node
  takes none, and the codes stay in `gone.json` until their time (D39-D).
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
  and where a key is revoked with its sessions (Forget login, Forget all, Remove):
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
  `massimo.login.<id>`, and its own prompt until it is forgotten,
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

## The login bound to the phone

AP MobileApp v1.7, Block 22 (D147-E, D150-F, D152-C, D153-C, D155-C, D156-C,
D160-A, D161-C), D165-A, D166-A, D168-A and D169-C.
A key or a session copied off the phone is worth nothing without the phone's private key:
the app gives each kept login a key pair of its own in the phone's Keystore,
and every request of the login carries a signature of that key.

- **The key pair** (`BindKey`): per kept login, `massimo.bind.<server id>`,
  EC P-256, `PURPOSE_SIGN` with SHA-256,
  no user authentication, as one would ask every 30 s,
  usable only while the phone is unlocked from Android 9,
  in StrongBox where the phone has it (`FEATURE_STRONGBOX_KEYSTORE`;
  the Keystore's own where it cannot give one).
  Its public key, an SPKI in base64url, goes to the server once,
  as `bind_key` of the request that makes the login's API key
  (`POST /api/v1/users/{name}/tokens`) with a proof of purpose `make`,
  key id `0`, in the body as `bind_proof`;
  the server keeps the public key alone.
  The key pair goes with the kept login, whichever way it goes: Forget login,
  Forget all, Remove, and where the app key is taken back (D153-C).
- **The header** (`KeyProof`):
  every request of a bound login carries
  `X-Massimo-Key-Proof: t=<s>, d=<s>, w=<window>, s=<signature>`,
  as docs/api-v1.md says under "A key bound to its phone":
  the adapter's own, the checks, the revokes, Forget login, the login with the key,
  all in `ServerApi`, and the page's, through the bridge's `proof()`.
  Signed text:
  `"massimo key proof v1\n" ‖ purpose ‖ "\n" ‖ window ‖ "\n" ‖ key id`,
  with no time in it, signed with ES256 in DER, base64url;
  the window is `floor((t - 30) / 30)`,
  floor division for negatives;
  one signature is kept per window and key and reused by every request in it,
  `t` and `d` made fresh with each.
  The shared vector, `internal/server/testdata/keyproof_vector.json`,
  is read by the server's test and by `KeyProofTest`,
  which checks the text and verifies the signatures with the public key;
  ECDSA signing is random, so it never compares signatures.
- **The server's clock**
  (D161-C): the phone signs by the server's time, not its own,
  which may be any amount off.
  Every answer carries `Date`, and the app keeps, per server,
  the difference between it and its own clock,
  updated from every `https://` answer `ServerApi` gets;
  `t` is the server's time as the phone then estimates it and `d` the correction
  it applied, its clock less the server's.
  A `401` `clock_off` (the request's `t` more than 30 s off,
  `offset` in seconds with its sign) is corrected from that answer's `Date`
  and the request sent once more, in `ServerApi` and, for the page's own,
  in `app.js`, which asks `proof(true)`, so that the app learns the server's
  clock itself and never from the page;
  so is the request that makes a bound key, whose `bind_proof` is made anew.
  A second `clock_off` is no refusal of the session, which is kept:
  the adapter says the offset in its words, "ahead" or "behind" by its sign,
  and the list's Login section says it (`clock_off`).
  **A plain `http://` answer's `Date` is not learnt**
  (AP ServerTrust v1.1, Block 1, D32-A):
  whoever is in between can write it,
  and the phone would then sign windows to come,
  which `t` and `d`, not signed, let him use later.
  At an `http://` address the app takes what it learnt at the same server's
  `https://` address, its `lan` or `remote`, and 0, its own clock,
  where the server has none, where more than one server of the list has that
  `http://` address (two sites' home addresses can be the same),
  or where the app has heard nothing at the `https://` one since it started;
  what it learnt is kept in memory alone.
  So where the phone's clock and the server's differ by more than 30 s
  and nothing was learnt, a bound login does not work at the plain address:
  nothing corrects it, the retry is refused too,
  and the app and the page say `clock_off` with the offset and "Try again",
  which helps only once the two clocks are set right
  or the server was reached at its `https://` address.
  The second factor's step there has its note of a clock that differs
  only from what was learnt at the `https://` address.
- **The page** (`app.js`):
  one helper adds the header where the bearer goes (`apiRequest`, `apiRaw`),
  asks `proof()` once per window and keeps the answer, makes `t` and `d` itself,
  takes the stream's ticket with it (the page's `EventSource` sends no header,
  its ticket is taken by a request that carries one),
  and sends a `keepalive` request as the page hides (the password mark's delete,
  the preferences) with the newest proof the server still takes:
  the server takes the windows of its time from two before the current one,
  so a hide a few seconds into a new window goes with the one before's,
  inside the 90 seconds of D152-C; with none it takes, the request is not sent
  for a login that may be bound, and for one the bridge said is not bound,
  however long ago, it goes as it always did.
  Where the bridge cannot sign (a locked phone),
  the request is never sent unsigned: it fails in the page with its own notice,
  "This app could not sign the request for {server}:
  unlock the phone and try again",
  which the server's sign shows in place of a dead server's.
  A browser, a login not bound and an app before version 8 send none.
- **What a bound key refuses**:
  a list, the switch that lets it manage users and a new secret,
  each `409` `key_bound` (D156-C);
  the phone renews its key by keeping its login anew.
  The server answers a request without a good signature `401` `token_wrong`,
  as it answers an ended token,
  so that no refusal tells a thief that a key lives;
  the key's row under My profile says "bound to its phone" and "last refused
  <time>, from <address>" (D150-F).
- **A session of the key is held**, never the password's (D165-A, F51):
  a password's session is not bound,
  so right after a login is kept bound, by any way (the sign-in card's switch,
  the first owner's, Store login, or a login kept before binding),
  the app makes a session from the new key (`POST /api/v1/login/key`, signed,
  as a fingerprint's opening does)
  and the password's session is signed out (`POST /api/v1/logout`):
  every session the app holds at a server that binds is bound.
  Store login, where no page holds the session, has the app hold it itself,
  the password's ended before the new one is checked (`Sessions.trade`).
  On a server's page `login.keep(true)` answers the session,
  and the page drops the proof it kept, which may say "not bound",
  then hands the session to `setToken`,
  whose replace ends the password's (D68-A):
  the page holds the new session before the old one ends,
  so a read still under way with the old one, refused,
  is of an earlier sign-in, sent again, and opens no card;
  it comes inside the sign-in, before the card closes,
  so no write of the page's is under way.
  A page that does not pass `true` keeps the password's session for now.
  Where the trade fails (a broken connection,
  a phone locked whose key cannot sign, a refusal, Exit), nothing changes:
  the login stays kept, the password's session stays held as it is,
  and `login.keep` answers `true`.
- **A session owed the trade** is traded at the next opening (D166-A, D168-A):
  under `logout` a session is sealed and opens the page at each tap for up to 30 days,
  and no fingerprint's opening replaces it.
  So the app notes as owed a trade for the key's
  every session it holds beside a login kept bound that is not of its key,
  in its file beside `held` (`untraded`, the key's id; never to the page),
  till a session of the key replaces it:
  the password's the login was kept with, where the trade failed,
  and on a page that took none or has not yet handed it to `setToken`;
  and one the page hands in later without keeping a login,
  the prompt cancelled and the password or an API key typed at the card (D168-A).
  `Sessions` judges each one where it is held:
  at its check, by the user and the key the server names (`key_id`),
  which clears the note of the key's session the page took from `login.keep`;
  and at the opening, by what the app knows of it:
  its check, its making or its record as held,
  so that a session held from before the note is noted too;
  one whose user the app does not know yet keeps its note as it is.
  A session of the kept key is never owed,
  nor is any at a server that cannot bind or beside a login kept unbound,
  nor another user's (D169-C):
  signed in at the card, it asks for no prompt and stays signed in
  till the next fingerprint login there ends it ("A fingerprint login ends the others").
  The next opening, a tap or Open at start, then follows the row
  "owed a trade" of "Opening from the list":
  the kept login's prompt, asked once whatever the ask,
  opens the key, and the app makes the key's session and holds it,
  the session owed ended before the new one is checked (`Bridge.retrade`),
  an API key the page held replaced and not ended,
  before the page opens with it.
  A session forgotten takes its note with it:
  Sign out, Forget login, Remove, Forget all,
  a session the server refused, the process's end for one held in memory;
  one put in its place is judged anew.
  A prompt cancelled or failed opens the page at its card,
  the session withheld for that opening as for every prompt of a tap,
  and still owed;
  a trade that fails again opens the page with the session held,
  still owed, so that the next opening tries again;
  neither ends the session nor turns the login off.
  A key the server refuses, or one the phone no longer opens,
  can make no session: its note is waived (the key's id negative),
  so that no prompt is asked in vain and no check or opening
  notes that session owed again till another is held in its place,
  and the opening by fingerprint judges that login once no session is held:
  D142-A, D153-C.
  Over plain HTTP, the home network included, no key is sent (AP ServerTrust, D26-A):
  the page opens with the session held, still owed.
- **A fingerprint login ends the others**:
  a session made from the kept login's key ends every other session
  the app holds or has noted at that server, whoever's it is (D169-C),
  on every path to one (`Sessions.login`):
  a tap's prompt, Open at start's, the card's fingerprint button,
  and a trade's, at an opening or after the keeping.
  The session it replaces is signed out before the check (D68-A, D127-A),
  one made from the same key being ended by the server already (D31-A),
  and an API key the page held let go, a key being no session;
  then the sessions noted as left there (`unended`), any user's,
  are ended by their revoke codes ("The revoke codes"),
  and the check revokes those of its own user by their ids, as every check does.
  Nothing new is asked of the server, and the sessions of other devices stay.
  A logout or a code that fails loses neither the new session nor the login:
  the session stays noted with its code, ended at the next contact.
  Afterwards the app holds the key's session alone.
- **A server without `key_proof`** among `/healthz`'s features keeps the login as before,
  not bound (D155-C):
  Store login and the page's keeping ask the server's features first;
  the password's session stays held there.
- **A login kept before binding**, at a server that can bind (D155-C):
  the card asks for the password once at the first use,
  instead of the fingerprint (`login.status`'s `rebind`, `user` empty);
  after that sign-in the app keeps a new,
  bound login and ends the old key by its revoke code, which needs no session
  (the key left noted with the code where the server did not take it).
  The card's keep switch is honoured: switched off, `login.off()` turns the old
  login off and keeps none.
  A bound login is not replaced in place:
  `login.keep()` and Store login refuse it,
  and the way to a new one is Forget login, then Store login.
- **A signing key the phone no longer gives** (the screen lock turned off,
  the key taken back; D153-C): the login is forgotten as Forget login does,
  noticed where the list is read, at the card and at `proof()`,
  and its key is left noted with its revoke code,
  which ends it at the next contact.
  Only a key gone for good does this.
  A phone that is locked, or a Keystore that is busy,
  fails the request as a broken connection does, and the login and its key stay;
  the page's timers are paused while the app is out of sight.
- **Nothing is sent after Exit**
  (D134-A): `ServerApi`'s gate stops signed requests as it stops any.
- **The fingerprint at a start** is unchanged (D149-A):
  `ask` still decides when it is asked; the binding guards a copy,
  the fingerprint the phone in another's hand,
  which the hint of the three choices says.

## The core

The core is the Massimo server as a library, the Go package `app/core`
(AP MobileApp, Block 1):
what `massimo serve` runs, started and stopped by a few calls,
so that an app can carry it.
The page does not call it; the add-on "Massimo Server" does,
and the page asks the app, which asks the add-on
(`core.status()`, `core.setMode()`, `core.setLan()`,
`core.setBoot()`, `core.setMaintenance()` and the calls on the users, above).
This is the core's own API and how it is built;
what the add-on does with it is in "The server on the phone", below.

```text
Start(dataDir, listen, optionsJSON string) error
Stop() error
Status() string
SetEvents(Events)
Users(dataDir string) (string, error)
CreateOwner(dataDir, name, password string) (string, error)
SetPassword(dataDir, name, password string, secondFactorOff bool) (string, error)
Maintenance(dataDir string) (string, error)
SetMaintenance(dataDir string, on bool) (string, error)
CA(dataDir string) (string, error)
```

- `Start` opens the store in `dataDir`
  and serves the API and the web UI on `listen`,
  empty for `127.0.0.1:8099`, the loopback:
  the server speaks TLS alone, under its own certificate authority, there as
  at every address, and a plain HTTP request is redirected to `https://`
  or refused, from the phone itself too.
  There is no Cube proxy and no announcement on the LAN unless the options ask for them.
  The loopback is the phone's, not the app's:
  every app on the same phone can reach the port,
  so the core never runs open:
  `Start` refuses a store without a user
  (`core: the server has no owner; the app makes one first`,
  "The server on the phone", Limits).
  There is one server at a time: a second `Start` is an error.
  `Stop` returns once the server has stopped and the store is closed,
  or with an error after 30 seconds,
  and then the server still counts as running
  (`Status` says so and `Start` is refused) until it has ended;
  where none runs, `Stop` does nothing.
  Every call is safe beside the others, from any thread,
  and returns a panic as an error instead of ending the process.
  A `Start` that fails returns the server's own error,
  whose text names the command line's flags and variables
  (`-listen or MASSIMO_LISTEN: …`), which mean nothing in an app:
  the add-on shows its own words and may log this text.
- The server's certificate is signed by its own certificate authority,
  as a box's is,
  and a phone has no command that makes a new one.
  So the server makes a new certificate under the same authority
  where the phone has an IPv4 address on the LAN that the certificate lacks
  and the authority may sign,
  and `listen` lets others on the LAN connect:
  a server on a loopback address alone,
  as the add-on's with `lan` off, renews nothing.
  It does so at `Start` (AP MobileApp, D207-A) and while it runs (D208-A):
  every 30 seconds it compares the phone's addresses with the certificate it serves,
  and serves a new one from the next connection on, without a restart.
  An app that pinned the authority, and a browser that installed it,
  ask nothing,
  and a browser that only let the certificate pass asks once more.
  An address on the LAN is one of an interface that is up and broadcast-capable,
  as Wi-Fi, a hotspot and Ethernet are,
  neither loopback nor link-local (`certs.LANAddresses`):
  a mobile network's address and a VPN's are none,
  or the certificate would change at nearly every start.
  An IPv6 address renews nothing either,
  since a network may give the phone temporary ones that change;
  a new certificate lists the IPv6 addresses there are, as before.
  A changed host name alone and no network keep the certificate.
  Where the new certificate is not written,
  the server logs that and serves the old one;
  one that runs tries again every 30 seconds
  and says it once for as long as the same addresses are lacking.
  `massimo serve` on a box renews for no address:
  it logs what the certificate lacks.
- `Users`, `CreateOwner` and `SetPassword` work on the store of `dataDir`,
  the running server's own where it runs on it, and else opened for the call,
  and take the path of `massimo user` (`internal/server/useradmin.go`),
  so that the name and password rules are one.
  `Users` answers the regular users' names as a JSON array,
  `[]` with no store made where there is none.
  `CreateOwner` makes the first user, an owner, only while there is none.
  `SetPassword` sets a user's password, ending the user's sessions,
  and turns the second factor off where asked;
  where there is none and the sign-in still asks the one-time code
  that an earlier reset left, lost maybe, expired or void,
  it makes a new one as `massimo user totp <name> code` does.
  A write answers JSON: `{}`, `{"refused": …}`, or, with a factor turned off,
  `{"code": …, "code_expires_at": …}`.
  No password goes to the log, an answer or an error.
  The audit records both as `massimo user` does, the writer "cli".
- `Maintenance` and `SetMaintenance` read and switch the maintenance mode
  of `dataDir`'s store the same way (docs/server.md, "Maintenance mode"),
  and answer `{"on": false}` or `{"on": true, "since": "…"}`.
  Neither makes a store where there is none: the mode is off there.
  On makes no maintenance key, keeps no proxy open,
  and changes nothing where the mode is on;
  off ends it.
  Each change writes an audit row `maintenance.on` or `maintenance.off`,
  the writer "cli" as above, and a line of the log:
  on the `maintenance` warning, an alert, and off the line that settles it.
  A running server reads the mode at each request
  and closes or opens its proxies within a few seconds.
- `Status` is a JSON object: `running`, `address`, `url`, `version`,
  `cubes` (each `{serial, name, address, configured}`), and `error`
  where the last run ended by itself or the call met one.
  `address` is what the server listens on;
  `url` is that address as the device reaches it,
  with `127.0.0.1` where the server listens on every address.
- `Events`, which `SetEvents` registers, is what the add-on implements:
  `OnStatus(json)` with `Status`'s JSON whenever the server has started or stopped,
  and `OnNotification(json)`, the server's local deliverer (`internal/push`):
  a notification as Web Push carries it, with the user's id as `user_id`.
  One goroutine of the core's makes the calls, one after the other,
  in the order of the states and never while the core holds a lock:
  a callback may call `Status`, `Start`, `Stop` and `SetEvents`,
  and `Start` and `Stop` never wait for one.
  A status is the state at its time, which `Status` may have left when it is told.
  A callback that does not return holds the later ones back in a queue
  that is not bounded and drops and merges nothing;
  the goroutine exists only while the queue holds something,
  and with the Events taken away what is queued is dropped.
- The options are one JSON object, every key optional, an unknown one refused:
  `version`, `proxy`, `announce`, `name`,
  `poll_interval`, `refresh_interval` and `discover_interval`,
  as `massimo serve`'s flags of those names take them.
  A key left out takes the server's default,
  and for the three intervals the store's setting,
  but not for `proxy` and `announce`:
  with none given there is no proxy and no announcement, whatever the store holds.
  The web UI's ☰ → Maintenance therefore shows the announcement as set by the app
  and offers no choice (`fixed_by` of the API is `the app`,
  which the page says in a sentence of its own language),
  and System settings → Integrations,
  where the server does not look on the LAN,
  names the switch **Other devices may connect** that the app has off.
  The proxy is always given to the server (`off` where the options give none),
  so the server takes it as fixed by the command line:
  a proxy address changed in the web UI is stored and takes effect at no start of the core.
  The package comment of `app/core/core.go` lists each key with its default.

On Android the core makes no system call that the app's filter blocks.
An app runs under a seccomp filter
(bionic's `SECCOMP_BLOCKLIST_APP.TXT` and `SECCOMP_BLOCKLIST_COMMON.TXT`),
and a call it does not allow gets no error:
the process ends with SIGSYS.
The core is built for `GOOS=android`, which takes the files of `linux`,
so a build constraint leaves out the two things a server on Linux does there.
The clock's state is not asked of the kernel
(`adjtimex`, blocked from Android 9),
and `clock_synced` of `GET /api/v1/system` is absent (`internal/server/clock_linux.go`).
A DNS-01 hook is not run (`internal/certs/hook_android.go`),
since Go's start of a program probes `pidfd_send_signal` first,
which the filter does not allow before Android 12,
and a library built for an app has no handler for the signal that follows
(golang/go issue 70508): the first start would end the app on Android 8 to 11.
The core never asks for that challenge and starts no other program;
the update's and the installer's starts are linked and never called.
`app/core/seccomp` holds the tests:
the Go files the core is built from for android/arm64 and android/arm
name no wrapper of a blocked call,
and the core linked for android/arm64 holds no program start and no `adjtimex`.

What the core cannot change is SQLite's C library,
which `modernc.org/sqlite` carries as Go
(`modernc.org/libc`, pinned by SQLite's module).
On 64-bit ARM a run of the core under QEMU's user mode with its system calls logged
(a first start, the API, an event stream, a settings write,
a server backup and a first owner, with and without the LAN) made 61 different ones,
all allowed on Android 8 to 15.
On 32-bit ARM (`armeabi-v7a`) the same run shows the library asking `statx`
and `clock_gettime64` first,
which the filter does not allow before Android 11,
so a 32-bit process on Android 8 to 10 is ended as `Start` opens the store,
and the add-on has no server there
(the condition is stated in "The server on the phone", "The build").
The `.aar` carries x86 and x86-64 libraries too, which that run did not cover.
On x86-64 the library calls `lstat` directly, which the filter does not allow:
that ended the app on the emulator's image, which therefore runs with the filter off
(`tools/app-emulator/README.md`, "The core and Android's seccomp filter").
The 32-bit x86 library is built from the same libc source as the ARM one
and has not been run;
the add-on's condition is the process's width and Android's release, not the architecture,
so it covers 32-bit x86 as it does 32-bit ARM.
It does not cover x86-64:
an x86-64 phone or Chromebook with the filter on may end the app at the first start.
The ARM findings are read from AOSP's policy and seen in QEMU's log,
the x86-64 one was seen on an emulator;
none of it has been run on a phone,
where the filter has the last word.

`make app-core-android` binds the package with gomobile
(`golang.org/x/mobile`, a `tool` of `go.mod`)
into `app/android/core/core.aar`:
the Java classes `core.Core` and `core.Events` and the library for the four ABIs,
for `minSdk` 26, linked with 16 KB pages
(`-extldflags=-Wl,-z,max-page-size=16384`, which Android 15 maps a library in
and lint's `Aligned16KB` asks of an app that targets it; the iOS build has none).
`APP_CORE_ANDROID_TARGETS` names the ABIs, gomobile's `-target`:
`android`, the default, is the four and the `.aar` an APK ships (44 MB);
`make APP_CORE_ANDROID_TARGETS=android/amd64 app-core-android`
makes the one an x86-64 emulator runs (11 MB).
It needs an Android NDK and an SDK platform under `ANDROID_HOME`
(or `ANDROID_NDK_HOME` for the NDK) and a JDK 17,
and says which of them it misses;
without `ANDROID_HOME` it looks where gomobile does,
`~/Library/Android/sdk` on macOS and `~/Android/Sdk` elsewhere.
`make app-core-ios` makes `app/ios/Frameworks/Core.xcframework`
for devices and the simulator; it needs macOS with Xcode.
Both build the web UI first, which the server embeds.
The outputs are not committed, and `make distclean` removes them.

The `.aar` is made to be the same bytes from any path:
`-trimpath`, no build ID, and `-X=runtime.modinfo=`,
which blanks Go's build information,
because the module gomobile generates names the tree by its absolute path
and the build information would carry that path into the library.
CI builds the `.aar` twice at two paths and compares them,
and hands the one it compared to the jobs that build from it,
so that what CI builds, lints, tests and runs on an emulator has the core,
as the release is to have it (`GUIDELINES/project/CI.md`, section 2).
The iOS XCFramework is not yet reproducible.
Measured on a Mac, no path is in it,
but gomobile writes the framework's `CFBundleVersion` as `0.0.<build time>`
and the modification time of an `ar` member inside the Mach-O
differs by two bytes between builds;
Block 9 has to give both a fixed time.

The credits of the core are the server's, with the versions the link hands over.
With the build information blanked,
`debug.ReadBuildInfo()` reports none inside the core,
and the credits page (`internal/credits/credits.go` reads it)
would show no module versions.
So both binds pass `-X=go.metaworx.ch/massimo/internal/credits.coreModules=`
and the modules the core links, as `path@version` pairs separated by commas,
which `go list -deps` finds for `app/core` and for the package of gomobile's
that the binding imports (`bind/java` for Android, `bind/objc` for iOS):
a module that `go.mod`'s replace gives a release of another module has the replacement's version,
and one it gives a directory (`third_party/bytemare-ksf/`, `third_party/rsc-qr/`)
the version `go.mod` requires, as a binary's own build information says them.
No path is in them, so the `.aar` is the same bytes at any path with them too.
A `go list` that fails fails the bind (`go list failed or found no module of the core`),
and never leaves a part of the list in the credits.
`golang.org/x/mobile` (BSD-3-Clause), whose packages the binding links into the library,
has its entry in `internal/credits/credits.json`:
`tools/credits` walks the core on the platforms the Makefile binds it for
beside `./cmd/massimo` on those it builds,
and the `massimo` binary, which does not link the module, shows it with no version.

One cost of the build is left, to settle with the release of the app:
**the NDK.**
CI builds with the NDK of the runner image, which changes with the image,
where `app/README.md` names NDK 27.2 for a build at hand:
to reproduce a tag's `.aar` elsewhere needs the same NDK.

## The server on the phone

The server on the phone is an app of its own, **Massimo Server**
(AP MobileApp v2.0, Block 7):
it carries the core and runs it,
so that the phone holds the Cube's one client
and other devices may use it as a server.
It is optional, and off until the user turns it on.
The app without it is the client alone that every earlier version is:
it holds no library of the core
and asks for none of the permissions, the service or the receivers
that running a server needs.
The app drives it over a link of its own, a bound service ("The link and its checks").

### The two apps

| module | what it is | application id |
| --- | --- | --- |
| `app/android/app` | the app, the client | `ch.metaworx.massimo`, `.nightly` for Massimo nightly |
| `app/android/server` | the add-on "Massimo Server" ("Massimo Server nightly") | the app's id plus `.server` |
| `app/android/link` | the AIDL and the constants both are built against | none, a library |

The add-on has the app's version (`app/version.json`, `-Pmassimo.version`,
`-Pmassimo.versionCode`), the app's icon and the app's signing key,
and comes in the flavours `foss` and `nightly`.
The connect page has the card of the server on the phone,
and `window.massimo.core`, where the add-on is installed,
or where it could be: in a build that is not Google Play's,
on a phone of 64-bit ARM (`arm64-v8a`), which the add-on is released for
(`AddonRule.present`).
The page gets the add-on from the F-Droid repository of its own build
(`core.install()`):
`https://massimo.metaworx.ch/fdroid/repo/`,
the rolling repository for Massimo nightly,
and none in the Google Play build (`BuildConfig.ADDON_PAGE`).

### The link and its checks

The add-on's `LinkService` is exported, has no intent filter
and is bound by its component name;
its interface is `IMassimoServer` (`protocol`, `status`, `setMode`, `setLan`,
`setBoot`, `attach`, `detach`, `foreground`, and, for the server's users,
`createOwner`, `setPassword` and `users`, `setMaintenance` and `deleteData`,
each answering JSON text) and the listener `IMassimoServerListener` (`onStatus`,
one way).
Because any app can bind an exported service, both sides check the other:

- **The add-on, in every call:**
  the caller's uid, read on the binder thread before anything else,
  belongs to the package of the add-on's id without `.server`,
  and `checkSignatures` of the two uids is `SIGNATURE_MATCH`
  (`CallerCheck`).
  Otherwise the call is a `SecurityException` and nothing happens.
- **The app, before it binds:**
  a package of the add-on's id is installed
  and `checkSignatures` of the two packages is `SIGNATURE_MATCH`
  (`AddonRule.trust`), checked again when the binder is there
  and before the add-on's screen is opened.
  A package of that name signed with another key is never bound,
  nothing is sent to it,
  and the status says `untrusted`.
- There is no permission of the manifest's:
  what it grants would depend on which of the two apps was installed first.
  Each app sees the other alone (`<queries>`).
- The first call is `protocol()`, `Link.PROTOCOL`, 2 today
  (2 since the server on the phone speaks TLS alone, AP MobileApp v2.7).
  An add-on that speaks a lower one is to be updated (`update_addon`),
  one that speaks a higher one asks for the app's update (`update_app`),
  and nothing else is called.
  A key added to the status does not raise it.
  Nor do `setMaintenance` and `deleteData`, the last methods of the interface:
  an add-on that has them says `maintenance` and `deletable` in its status,
  and the app offers the switch and the button only there,
  so that an add-on from before offers neither (AP IncidentTools v1.2, P11).

The status the page gets is the add-on's with `addon`
(`ok`, `absent`, `untrusted`, `update_addon`, `update_app`, `unreachable`);
where it is not `ok`, every other field is empty or `false`,
and a change is refused (`err_no_addon`), a write of a user among them.
The app binds (`BIND_AUTO_CREATE`) when it comes to the front
(`ProcessLifecycleOwner` `ON_START`) and when the page asks for the status,
and makes every binder call on a thread of its own:
a connection that does not come within 5 s is `unreachable`,
a lost one is bound again,
and the add-on installed, updated or removed makes the link anew.

**"In front"** is what the app says of itself:
`foreground(listener, true)` at `ON_START` and `false` at `ON_STOP`,
the binding kept.
The add-on counts it for each client and drops it when the client's binder dies,
so that an app that Android killed, or one swiped away, holds no server up (`Clients`).
An app that lets its binding go detaches its listener first:
another app bound to the add-on, whose calls are refused,
keeps the add-on from forgetting its clients at the unbind.
The controller's rule of "While the app is open"
follows: the core is wanted where the mode is `permanent`,
or `foreground` and some client is in front.

### The modes

The add-on (`CoreController`, `CoreService`, `CoreSettings`)
keeps three choices of its own, in `files/core_settings.json`,
never in the core's store:

| `mode` | the core runs | the service |
| --- | --- | --- |
| `off` (the default) | never; its library is not even loaded | none |
| `foreground` ("While the app is open") | while the app is in front: it starts when the app comes in front and stops when it leaves | none |
| `permanent` ("Always, in the background") | all the time | `CoreService`, a foreground service |

- **`foreground`** is the app's `ProcessLifecycleOwner` STARTED, over the link:
  the core goes with the app's being in front,
  and the Cubes are connected only then.
  A screen turned off, a home button and another app on top all leave the front,
  and the core stops a moment after.
- **`permanent`** starts `CoreService` first,
  which Android keeps while the phone runs,
  then the core.
  The app being in front changes nothing.
- **`lan`**, "Other devices may connect",
  counts in both modes that run the core.
  Off, the core listens on `127.0.0.1:8099` alone: no other device reaches it,
  but every app on the phone does (Limits);
  on: on every address, port 8099,
  announced on the LAN under the phone's model name (`Build.MODEL`),
  over TLS as at the loopback.
  A change restarts a running core.
- **`boot`**, "Start when the phone starts", counts in `permanent` alone:
  a receiver for `BOOT_COMPLETED` starts the service,
  which starts the core, with no app opened.
  It starts nothing in another mode.

A server without an owner runs in no mode (D205-C):
`setMode` refuses `foreground` and `permanent` (`err_no_owner`),
and a mode kept from before, the phone's start and an update start nothing.

Every rule above, row for row, is `CoreRule`'s
and has its test (`CoreRuleTest.kt`);
`CoreController` is the one owner that brings the core and the service to them
after every change of the mode, of `lan`,
of the app's being in front and of the service,
on a single worker thread, so that `Start` and `Stop`
(which may take 30 s) never run on a caller's thread or beside each other.
A change answers at once, with `starting` where a start is asked,
and the page learns the rest from the `core` event.

### The service

- It is the add-on's foreground service of type `connectedDevice`
  (permission `FOREGROUND_SERVICE_CONNECTED_DEVICE`,
  which `CHANGE_WIFI_MULTICAST_STATE`, in the add-on's manifest, qualifies for),
  a type that has no time limit and may start from `BOOT_COMPLETED`.
  It is not exported and has no intent filter.
- It holds a Wi-Fi lock (`massimo:core`) while it runs,
  `WIFI_MODE_FULL_LOW_LATENCY` from Android 14 and `WIFI_MODE_FULL_HIGH_PERF` before,
  which asks Android to keep the Wi-Fi radio from saving power while the lock is held.
  From Android 14 `WIFI_MODE_FULL_HIGH_PERF` is deprecated and Android replaces it
  with `WIFI_MODE_FULL_LOW_LATENCY`, which has restrictions of its own
  (Android's documentation of that lock),
  and whether the lock keeps the Wi-Fi connection of the Cubes and the LAN
  listener up while the screen is off, on Android 14 and later, is not established.
  What the connection is meant to survive the screen being off on is the
  exemption from battery optimisation below (the Doze exemption),
  and the lock is an aid beside it.
  Neither is checked on a phone yet: the phone check is an hour with the screen off,
  the app left out of battery saving and the server running as `permanent`.
  If it shows the Cube's connection lost, a CPU wake lock
  (a partial wake lock, `WAKE_LOCK` being in the manifest already)
  is the next step, and whether to take it is the owner's decision.
- Its notification (channel "Server on this phone", low importance, ongoing)
  says what the core is: starting, running on this phone only at its address,
  running with other devices allowed on the port, not running, or the error;
  a tap opens the app, where there is one signed as the add-on is,
  else the add-on's screen, and **Switch off** sets the mode to `off`.
- In `permanent` the core runs only while the service is on (`CoreRule.mayRun`):
  a core in a process that nothing keeps may be frozen
  with the Cube's connection held and nobody served.
  Where Android would not start the service
  (a start from the background that the phone refuses),
  the core is not started, and one that runs is stopped,
  the status's `error` says so (the add-on's words, `core_err_service`),
  and the next change of the mode or of the app's being in front tries the service again.
  The add-on has no activity of its own on screen then,
  so this happens where the phone refuses a start from the background (Android 12 and later);
  the status says `needs_setup` where the mode is `permanent` and its service is not on,
  and the add-on's screen starts it ("Setting up Always").
- Android 13 and later asks for `POST_NOTIFICATIONS`,
  which the add-on's screen asks once, when the user chooses `permanent`.
  A refusal does not stop the service,
  which Android then lists in its task manager alone.
- The battery: the add-on asks no exemption by itself.
  After the notifications, the screen opens the system's list of apps
  that are not optimised (`ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS`)
  with a hint to find Massimo Server there.
  The direct dialog needs `REQUEST_IGNORE_BATTERY_OPTIMIZATIONS`,
  which Google Play allows only where the core function needs it,
  and the manifest does not hold it
  (`ManifestTest.kt` keeps the list of permissions exact).
  Whether the phone leaves the add-on out is `battery` in the status,
  and `notifications` and `battery` are the add-on's, not the app's.
- What the service does at a start command is `CoreRule.startPlan`'s,
  a table (`CoreRuleTest.kt`).
  It stays, with its Wi-Fi lock, its listener and its notification, for `permanent` alone,
  and `serviceStarted` then has the core follow
  (after a start with the phone or any start by Android, a process that came back).
  Every other command holds nothing:
  a notification's **Switch off** that finds the service gone (a double tap),
  a stale start after the user chose another mode, a build without the core.
  The service calls `startForeground` first all the same,
  because a service started with `startForegroundService` that stops without it
  ends the app (Android's "Troubleshoot foreground services" names the exception,
  and documents no earlier stop that is safe),
  and then takes the foreground state and its notification back and stops itself.
  **Switch off** sets the mode to `off` before that.
  An update of the add-on ends the process and the service with it,
  and a receiver for `MY_PACKAGE_REPLACED` (not exported, the system's action alone)
  starts the service again for `permanent`, the boot switch aside,
  since an update is no boot, and the core follows:
  an F-Droid auto-update does not leave Always stopped until the app is opened.
  An update of the app alone leaves the service running.
  Android's "Restrictions on starting a foreground service from the background"
  lists a receiver of `ACTION_MY_PACKAGE_REPLACED` among the exemptions
  (and `connectedDevice` is not one of the types Android 15 refuses a `BOOT_COMPLETED` receiver),
  so the start is allowed by that page;
  it has not been seen on a phone, a phone check,
  and where Android refuses it all the same the start fails safe:
  the log says so, nothing runs, and the app's card offers to finish the set-up.

### Setting up Always

The add-on has one screen (`SetupActivity`), its launcher entry:
the server's state in a line, "Switch off" while it runs and "Open Massimo".
The app starts it with the extra `setup` when the user chooses `permanent`
and from `core.setup()`.
It asks then, in order, for what `permanent` needs:
the notification permission (Android 13 and later),
the foreground service, which it may start because its activity is visible,
and the battery list with its hint, and then it closes;
where the kept mode is not `permanent` it does nothing but show itself.
It is exported, as a launcher entry is:
another app that starts it can make it ask the user for these permissions
and start the service only where the user has chosen Always,
and can do nothing more. No extra changes a setting.

### The store, the data and the owner

- The core's data directory is the add-on's `noBackupFilesDir/core`:
  the store, `identity.key` and the box's CA.
  Android never backs it up,
  and the backup and the device-transfer rules exclude every domain besides
  (`ManifestTest.kt`).
  A lost phone, an uninstalled add-on and "Clear storage" lose it with the rest,
  and Android restores none of it: the server on a new phone starts empty
  and has to meet its Cubes anew.
  Uninstalling the app leaves the add-on's data where it is.
  Neither app makes or restores a backup of the server,
  and the app cannot save a backup file yet:
  a download in the WebView only shows the toast `download_unsupported`
  (`MainActivity.setDownloadListener`), so a backup downloaded from the
  server's own pages is not kept.
  What works is a backup target, which the server's own pages set up
  (☰ → Maintenance → Server backups; the owner sets the keys):
  a key under **Keys**, since the server makes no backup while none is set,
  and under **Targets** a target of the kind **SMB share** or
  **S3-compatible storage**, to which the server copies its backups.
  The server makes its own at the time its page names, which only a running
  core does (with `foreground`, only if the app is open then);
  **Back up now** makes one at once.
  The target a first backup makes by itself, **Directory on this box**
  (in the data directory), lies on the phone and is lost with it.
  The card says this in short.
- **The certificate authority** is made at the server's first start,
  its key derived from `identity.key`.
  Before its certificate ends, a running server makes it again with the same key,
  so that an app that pinned the key, which the status names as `ca`, asks
  nothing (AP MobileApp v2.7, D219-A).
- **The owner's login, stored as the owner is made** (AP MobileApp v2.7).
  The dialog that makes the owner has the switch "Log in by fingerprint next
  time", on as it opens, where the phone has a strong biometric
  (`about`'s `can`) and the app can sign in at a new server.
  Before the sign-in, and again before the keeping, the page waits until the
  app is in front (`front()`) and the page visible: under **Always** Massimo
  Server's setup opens over the app, with the notification question and the
  battery list, and Android shows no fingerprint prompt to a covered app. Not
  back within 3 minutes, the line says that the login was not stored yet.
  While it stores the login the page sends no change of the server, offers
  neither **Open this phone's server** nor a deletion of its data,
  and **Add server** stays the page where that was shown, though the first
  server saved would move to **Servers** (D215-A).
  With it on, the page holds the name and the password until the server runs in
  the mode chosen, then adds **This phone** by the sign-in that saves a server
  pinned (`signInStart`, `signInFinish`; "On its own phone") and keeps the login
  (`keep`): the fingerprint prompt is the one thing asked, no sheet is shown
  and no page opened. Then it holds the password no longer.
  Where the mode is not taken, the server does not start or the sign-in or the
  keeping fails, or the fingerprint prompt is not passed, the password is
  dropped and one message says that the login was not stored yet and can be
  stored from the server's settings. A server that has not answered 15 seconds
  after the mode was taken counts as not started.
  Before the sign-in the page removes an entry that an earlier server left at the
  loopback (another node, as after the add-on's data was cleared); one that names
  another address too stays, and nothing is stored.
- **The data can be deleted** in the app (D218-A, `core.deleteData`):
  **Delete the server's data** is on the card on the **Settings** page and in
  the server's **Server** tab, while the server is off and holds data.
  A confirmation names what is lost: the users, the settings, the history,
  the certificate authority and the backups kept on this phone.
  Other devices have to add the new server again.
  The add-on saves its choices' defaults, renames the directory aside
  and removes it.
  What a stopped process or a failed removal leaves aside is removed
  when the add-on starts next or at the next deletion,
  and the button stays till then.
  Afterwards the card makes a new owner as on a new phone.
- The phone's server has no HTTP way to make its first owner:
  the app makes one with `core.createOwner` (D205-C),
  and the server refuses to run without it, at the loopback as on the LAN,
  so that it is never open and the LAN can start at once.
  The `keep_open` setting is a box's and plays no part here.
  No call leaves a server with an owner without one:
  the last enabled owner cannot be removed, disabled or demoted,
  a restore of users that would leave no owner is refused,
  and the data cleared goes with the note.
  The add-on notes that there is an owner in an empty file `owner`
  in the core's data directory, so that a status asks nothing of the library;
  a `Start` that finds no user takes the note away.
- **The maintenance mode** is switched on the app's card (AP IncidentTools v1.2,
  Block 12, D27-A), since a phone has no command line:
  `core.setMaintenance`, shown where the server has an owner.
  While it is on nobody is let in, the Cube proxies are closed,
  and the server's own page says that the mode ends in the app's App settings,
  with no field for a key, since there is none.
  The server's page cannot switch it (`maintenance_not_here`),
  and the call is the connect page's alone.
  The add-on notes it in an empty file `maintenance` beside `owner`,
  anew at each switch and at each start of the server,
  and its status says it as `maintenance`.
- A forgotten password is set in the app (D206-C, `core.setPassword`),
  and the user's second factor turned off there where asked:
  there is no mail and no other way on a phone.
- The announcement's `name` is the model name,
  not the name the user gave the phone,
  which often carries a person's name onto the LAN.
  The server's version is the add-on's, the app's.

### On its own phone

The server the add-on runs is one entry of its own phone's list,
**This phone** at `https://127.0.0.1:8099/`,
which **Open this phone's server** adds and opens,
and it is offered for adding under no other address (AP MobileApp v2.3).

- **How the app trusts it** (AP MobileApp v2.7, D216-C).
  The server speaks TLS at the loopback as at every address, under its own
  certificate authority, and answers no plain HTTP there.
  The app takes the CA key from the add-on's status (`ca`), over the checked
  binding, and pins it for this address in `probe`, and in `save` for a new
  record, asking no question; a record there already is pinned by `probe`
  alone, which has the server's node from the address.
  It takes it neither from a handshake nor from the page: a handshake of another
  CA there is refused and nothing sent.
  Where the add-on's key differs from the pin of the phone's entry, and the
  address, asked under the add-on's key, answers with the entry's node, the pin
  is replaced, the one exception to a CA that stays, and the session and the
  kept login of the old one are forgotten, as at a `trust`. Another node there
  is another server: its entry keeps its pin, the row offers the take-on, whose
  `takeNode` asks the phone's address under the add-on's key too, and `save`
  replaces no pinned CA.
  Where the add-on says no key (no server with an owner, an add-on that does not
  answer), an entry that already has a pin is still asked under that pin, and an
  address of a server without one is not contacted.
  On a refused handshake the prober follows a CA key statement signed by the old
  key, so the stored pin of the phone's entry can follow such a statement until
  the next probe under the add-on's key puts it right.
  The password of a sign-in at this address is checked under the add-on's key.

- **How the page knows it.**
  Once the status says `running`, the page probes the status's `url`,
  a loopback address (`probe`, for no saved server), once for each run:
  the answer names the server's `node`,
  and the certificate the CA of its box (`ca`),
  which the certificate at its other addresses shows as well.
  It sends nothing the app holds,
  and the port is asked only while the server runs.
  Both are kept while the page lives;
  where the `node` or the CA did not come, the address is asked again,
  at the next status or the next add, and a CA once known of that node stays.
- **On this network** leaves it out
  while the status says `running` or `starting`:
  a `found` service with its node is not offered,
  and one offered before the node was known is taken off the list once it is.
  Entries are left out by the node alone,
  so that an announcement that claims it
  at another server's address hides nothing.
- **A link, a QR code or an address typed** that turns out to be it,
  by the node the link names or the probe answers, or by the CA the link names
  or the certificate shows, adds nothing at that address:
  the page says why (`connect.ownText`) and asks to open **This phone**,
  or the name that entry has in the list,
  which saves it at the loopback address where it is not saved yet and opens it,
  as the card's button does.
  **Cancel** adds nothing.
  One that shows a CA other than the loopback's is another server's,
  whatever `node` it gives, and is added as any server's.
  One opening runs at a time,
  so that the button and a second question of this kind save it once.
- **When it judges.**
  Before it judges, the page reads the status anew,
  so that a link followed as the app comes back to the front
  is not judged by the status of before,
  waits for a start that is under way and asks who answers at the loopback,
  at most 15 s in all;
  then it goes on as though the server were not the phone's,
  and a later add does not wait for that start again.
  A typed address waits so before it is asked,
  since the server answers nowhere before it runs.
  A link is judged by what it names and again by what its addresses answered,
  before any password,
  so that a server that came to run while the link's question was open is found.
  While a link another app sent waits, a message says that it is being checked
  (`connect.link.checking`).
- **Where it does not run**
  (`off`, no owner, no add-on or one not signed as the app),
  the page takes nothing for it:
  what is announced with its node is offered,
  since another device may have that node now (a backup restored there),
  and a link or an address is added as any server's.
- **An entry saved at another address**,
  as an earlier app made one at the server's address on the network,
  is what **Open this phone's server**, its link and its address open
  (AP MobileApp v2.4):
  its `lan` becomes the loopback address,
  so that it opens with **Other devices may connect** off,
  on no network and after the phone's address changed,
  and its name, sign-in and pin stay.
  It becomes `https://127.0.0.1:8099/`,
  where the certificate is checked by the entry's CA, else by the add-on's key,
  by the rules of a changed LAN address ("Addresses"):
  the loopback answers with the entry's `node` and passes its pin.
  An entry reached by a public name under a certificate the system trusts takes
  the loopback too, and keeps that name beside it.
  Where the move is refused, the page reads the list again
  and judges the entry once more,
  since the app may have learned its CA meanwhile,
  as for a certificate renewed under it;
  and the address is saved onto the entry as the list holds it
  once the loopback answered,
  only while its `node`, `lan` and `fp` are unchanged.
  The entry is the one with the loopback's `node`:
  a second box restored with the whole identity, users and key,
  counts as the same server, and its entry is taken over.
  The exception is an entry under a CA other than the loopback's
  (`ca_fingerprint`),
  as of a server whose backup was restored on the phone
  without its users and key:
  that is another server, neither moved nor opened as this phone's,
  and the page says so (`connect.ownOther`).
  The app keeps one entry of a `node` with a CA,
  so this phone's server is added once that entry is removed.
- **Other devices** add it as any server, and another server on the same phone
  that the add-on does not run, at another port, is added as before.

### Errors

The status's `error` is in the add-on's words and in the phone's language;
the core's own text names the command line's flags and goes to the log (`Massimo`).
A server without an owner says that one is to be made (`core_err_no_owner`),
a taken port 8099 says which, a start that failed says the log holds the reason,
a stop that did not end in 30 s keeps the core counted as running
until the core's own status says it has ended,
and a core that ended by itself is said and not started again.
The controller reads that status at the start and at the end of each pass,
after a stop that gave up, and when the core's event comes:
the event is only the cue, and one of a run that is over changes nothing,
so that a core that ended late is not counted as running for ever
and a new run is not marked ended by the old one's event.
No failure starts a loop: the next try is the next change of the mode,
of `lan`, of the app's being in front or of the service.

### Limits

- **The loopback is the phone's.**
  Every app on the phone can reach `127.0.0.1:8099`,
  whatever signs it: the port is not part of the link and no check is on it.
  Any of them can try the server's login:
  the phone's own server has the protection of the server's login alone,
  which it has from its first start, never running open.
  The plan accepts this; the owner decides on a mitigation.
- **The phone's server is opened, and sent anything, only while it runs.**
  While it is off, another app on the phone may listen at `127.0.0.1:8099`,
  answer as the server does and serve a page of its own that asks for the password.
  So the app opens the phone's own address, `https://` at the loopback's port 8099,
  only where the add-on, asked over the checked binding, says its server runs there,
  and brings its page back after the activity is made anew
  only where the add-on has said so.
  Before every request of its own to that address it asks the add-on too,
  and sends nothing where the server does not run:
  no session, key, code or password proof,
  and no page at that address is given the session held (`token`),
  a bound login's signature (`proof`) or a login by fingerprint.
  A code or a sign-out meant for it waits, as for a server the app does not reach.
  Another app on the port cannot show a certificate of the CA the app pinned
  ("On its own phone"), and is sent nothing.
  The pin covers a page of the server already open when the server stops
  (its reload and its own requests) and an app that takes the port between the
  add-on's word and the request: neither shows a certificate of the pinned CA.
  The list's probe of the entry sends nothing the app holds.
  A server of one's own at that address, not the add-on's,
  the app does not open and sends nothing to:
  it takes another port.
- **The unlocked phone is the key.**
  Whoever holds this phone unlocked can reset the password
  of any user of the server, the owner's among them,
  and turn that user's second factor off,
  with **Forgot the password** (D206-C);
  the app asks for no screen lock first.
  The card says so.
  The same holds for the maintenance mode:
  whoever holds the phone unlocked can switch it on, which shuts everybody out,
  and off, which lets them in again.
- **How another phone adds this server.**
  The status has no `ca_fingerprint` and no `link`:
  the page asks the server for its link as it does of any server (`appLink`,
  `GET /api/v1/app-link`, with the session the app holds),
  and the card says that the link is where another phone starts.
  The call works at the phone's own entry, `https://127.0.0.1:8099/`,
  which holds the CA the add-on names, so that `ServerApi` asks it over that
  pin, and the entry's Info, "Add to the Android app",
  is drawn where the app holds a session there,
  so once the first owner has signed in.
  With `lan` off the server listens on the loopback alone and names no address
  another phone could reach, so the answer has no link,
  and Info says so in the words of a box.
  With `lan` on the link holds the node, the key of the server's CA and the
  addresses the server finds:
  its announced name, `massimo-<id>.local`, at port 8099,
  and those of the phone's interfaces.
  From Android 11 an app may not list the interfaces the way Go does (b/155595000),
  so the core lists them by the C library's `getifaddrs` (`internal/netif`);
  the server's certificate, its announcement and its Cube search
  take them from there too.
  On the emulator with Android 14 the certificate and the link name the phone's address,
  and the server announces itself.
  None of it has been tried on a phone.
  Without the link another phone finds the server by its search ("On this network"),
  which the announcement of `lan` serves,
  or by its address typed in the Add card,
  `https://` and the phone's address at port 8099;
  both open the sign-in sheet, the server having an owner and a CA of its own,
  where a user's password confirms it and pins that CA
  ("The password confirms the server"),
  and "I sign in another way" takes its link or a fingerprint instead.
- **A network that comes or changes while the server runs.**
  The link names the addresses of the moment it is asked for.
  With `lan` on, the server makes the certificate anew for a new IPv4 address on the LAN,
  within 30 seconds ("The core").
  Until then, and for an IPv6 address,
  which the certificate lists only from the next time it is made,
  a browser warns at an address it lacks,
  while the app, which trusts the server's CA, connects.
  A server that started with no network that takes multicast
  is announced once there is one,
  and an interface that comes up after another,
  as IPv4 by DHCP after the Wi-Fi's own IPv6 address,
  is announced on too:
  the server looks every ten seconds in the first five minutes after its start,
  and every two minutes after that,
  so a phone away from any network is then not woken every few seconds.
- **A file picker takes the app out of the front.**
  The page opens the phone's file picker where it asks for a file:
  a backup to upload, a key file to read (Maintenance → Server backups, and
  the first start from a backup).
  The picker is another app's screen, so the app leaves the front,
  and with `foreground` the server stops about 700 ms later,
  as for any other app on top, in the middle of what the file was for.
  By the rule above this is so; it is not tried on a phone.
  With `foreground` a key is pasted instead of read from a file,
  and what needs a file is done under `permanent`.
- **A backup brings less back than it holds.**
  A server backup holds no key file (`identity.key` stays on the phone:
  the core passes no `-key-in-backups`),
  and the core gives the server no way to restart itself (`RestartOptions.Restart` is not set),
  which a restore of users and sign-in, or of the identity, needs:
  such a restore is refused with `server_restore_needs_restart` (`409`),
  and the server's users and their sign-ins are not restored from a backup
  on a phone (by the code as it reads; not tried on a phone).
  Whether another scope restores there is not known from here
  (one whose rows hold a sealed value asks for the key file too).
  Whether the core is to hand the server a restart, or the backups the key file,
  is the owner's decision; the card and the manual say what holds now.
- **The card is decided as the app's window is made**:
  on a phone that is not 64-bit ARM,
  an add-on installed while the app runs shows its card at the app's next start.
- **Google Play** has no add-on to publish to yet,
  and a release of the add-on there would have to declare the foreground service type
  `connectedDevice` in the Play Console; F-Droid needs nothing.
- **Phone makers** that kill a foreground service in the background
  are not known from here; the exemption above is the one remedy the add-on offers.

### The build

`app/android/server/build.gradle.kts` chooses a source set:
`src/withCore/` if `app/android/core/core.aar` exists (`make app-core-android`),
else `src/noCore/`, whose `CoreLib.factory` is `null`,
so that the add-on builds, lints and passes its JVM tests without the library,
and says that the phone cannot run the server.
The manifest is the same either way, and the app holds nothing of the core.
The `.aar` is linked with 16 KB pages ("The core", above):
one linked with 4 KB pages fails the add-on's `lintFossDebug`.
Which ABIs the APK holds is the `.aar`'s
(`APP_CORE_ANDROID_TARGETS`, "The core"),
and a release stores the library compressed, which the phone unpacks at install.
`app/README.md` has the sizes.

A phone whose process is 32-bit and whose Android is older than 11 cannot run the server,
whatever the build carries:
the core's SQLite library makes system calls that Android's seccomp policy for apps
allows from Android 11 only,
so that on Android 8 to 10 the add-on would be ended by `SIGSYS`
at the first start, whereas 64-bit ARM is fine on 8 to 15.
"The core", above, has the calls (`statx`, `clock_gettime64`) and what was seen:
a run of 32-bit ARM under QEMU, and for 32-bit x86 the same libc source and no run.
`CoreRule.phoneCanRun` is that condition,
and `CoreOnPhone` is the one place that decides whether the add-on has the core:
where it does not, `ServerApp.core` is `null`,
so that the status says the phone cannot run the server,
a change is refused,
the controller is never made, the library is never loaded,
the service ends at once if anything starts it,
and neither the phone's start nor an update starts anything,
whatever mode the file keeps.
The condition rests on that reading of the policy files and that run,
and has not been seen on a phone;
it does not leave out x86-64, which "The core" says may end the add-on.

The add-on's JVM tests (`CoreRuleTest`, `CoreOnPhoneTest`, `BootTest`, `UpdatedTest`,
`CoreSettingsTest`, `CoreControllerTest`, `CallerCheckTest`,
`LinkEndpointTest`, `ClientsTest`, `SetupTest`, `ManifestTest`)
and the app's (`AddonRuleTest`, `AddonClientTest`, `CoreCallsTest`, `ManifestTest`)
need neither phone nor `.aar`:
the core is a fake of `CoreHost`, and the link's two sides meet fakes.
What no test here can see is the phone's:
the two apps bound to each other, the signature check of real packages,
the service's survival with the screen off,
the notification, the battery list, the start with the phone.

## Testing

The pytest suite of `tools/ui-test/` covers the connect page with a fake
bridge in `test_connect.py`, put into the page by Playwright's
`add_init_script` as the token is (`tools/ui-test/README.md`):
the page holds no code for tests.
The join by an invitation's link runs on an emulator too,
against a real server (`InvitationTest.kt`, `tools/app-emulator/README.md`).
The same fake bridge checks the server's page's `token` and `setToken`,
the sign-in form's login by fingerprint and its "Cancel",
☰'s "Select server", Sign out to the list,
and the self-signed notice left out there (`test_tls.py`).
On a server's page, its `login.status()` answers the test's `key_id` and `server`,
and its `setToken` revokes the test's `revokeAtSignIn` at the server with the
new token before it answers `{revoked}`, as the app's check does;
its `setToken` and its `login.fingerprint()` keep the token
and end at the server the session it replaces, as the app does,
a key the server refusing to end;
its `login.keep(true)` answers the test's `traded` session,
which it keeps not, for the page's `setToken` (D165-A).
Its version 3 records the sessions' calls and the settings' as it does the others,
and answers them from the test's configuration;
its version 4 keeps a server's `unrevoked` and turns a kept login off as the
app's `Revoker` does when Forget login, Forget all or Remove runs:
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
sign-out and Forget login's revoke against a fake server, a tap's rule,
row for row (`OpeningTest.kt`),
and what an opening withholds on leaving for the list and of a page's `null`
(`OpenedTest.kt`), Forget login and Forget all on every path,
the app key over a fake Keystore (one prompt a step, Forget all's included,
none more once dismissed, its drop, a login kept before it,
a key taken back and a failure that is none, two keeps at once),
the keys and the sessions left and their revoke at the next session,
a session replaced ended, Remove's sign-out, a key's own revoke,
the trade a session is owed beside a login kept bound (D166-A, D168-A),
by each way it is held, and another user's owed none (D169-C),
the sessions held or noted that a fingerprint login ends,
and its failures (D169-C),
the certificate's details, the address a server opens at at the start,
the app's settings,
the merged manifest (AP MobileApp, D120-A),
which takes no emoji font from Google Play services,
when a return asks for the fingerprint (`ReturnAskTest.kt`),
and where and in what order a search calls the system (`DiscoveryTest`).
