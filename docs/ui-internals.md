# How the web UI is built

For contributors who change the web UI.

## How the page is built

This section is for changing the UI;
its rules are in the project contract (`AGENTS.md`, "The web UI").
The page is HTML, CSS and JavaScript under `internal/server/ui/`,
embedded in the binary: a skeleton, the parts drawn into it,
and the plain scripts beside them.
Every URL the page and the scripts use is relative to the page (`ui/style.css`,
`api/v1/cubes`, `healthz`),
so that a reverse proxy may serve the UI under a path prefix it strips
(docs/reverse-proxy.md); `go test ./internal/server` refuses an absolute one.

### The skeleton

`index.html` is the skeleton: the head, the icons, the sections of the page,
the places the parts draw into and the scripts, with marker comments.
At start the server replaces each marker, such as `<!-- partials: system -->`,
with its frames from `ui/partials/`,
in the order `uiPartials` in `internal/server/ui.go` lists them,
and serves the result at `/`: the header, My settings' notes,
System settings' section cards (in two markers,
before and in the cards that flow in two columns), Maintenance's cards,
the server's own and Limits first, then Server backups and Cube backups,
System info's card, the Cube page, the devices without a room
and the messages' region.
A frame that would be one element, the place a part draws into,
is in `index.html` itself.
So is, in `connect.html` too, the warning of a browser too old,
`#browser-warning` ("The plain scripts"): hidden, a child of `body` outside
`div#page-root` and before `#boot`, at the top of the window over the
loading state when shown, with what is missing and a **Close** button that
hides it until the next load.
The page's own content is in one element, `div#page-root`:
the header, the sections, the sign-in's card and the messages,
all but the loading state (`#boot`), the warning of a browser too old
and the places the dialogs are drawn into
(`#leaving`, `#password-ask`, `#unlock-ask`, `#handover-ask`),
so that a dialog outside the browser's top layer can make it inert
(`PageModal`,
[The password asked again](use/web-account.md#the-password-asked-again));
`connect.html` has one alike.
A long page is a grid of section cards (`section.section-card`,
its heading's `button.section-fold` folding it):
the parts fold them and keep the fold in the browser,
and draw what a card holds in its head (`ui/src/shared/card.ts`,
`ui/src/chrome/`).
The skeleton's static texts take `data-i18n` and `data-i18n-attr`,
which `applyI18n` of `i18n.js` fills at the start and at a change of language,
and nothing else does: no script writes one (`TestUINoHTMLInjection`),
a part calls `t()`.
A `data-help` slot of a card's head gets its help button from `app.js` (`initHelpSlots`),
again at a change of language;
the head's last place, `span.section-menu`, is the chrome's for the card's menu ⋯
(`cardMenu`), right of the ?, the ⋯ the head's right-most item,
at the top right of the head at 390 px,
where it has an item, and an empty place hidden where it has none.
Slots of one key show one state:
a press on either button shows or hides the explanation in all of them.
`go test ./internal/server` holds every id a plain script looks up to the
skeleton's (`TestUIPage`),
and refuses a plain script's `document.querySelector`
and `document.querySelectorAll` but of what every element of a kind shares,
a part's too: the help slots of the cards' heads (`[data-help]`,
`initHelpSlots` of `app.js`).
Through a `root` the document is by default, two more look over the whole page,
which the test does not see: `applyI18n` (`[data-i18n]` and the templates'),
which finds none in a part, and `brandMarks` (`[data-brand]`),
which passes over a mark a part has drawn already.
Anything else of a part a plain script is handed by the part (an element of
the part's own, which it passes to `closeMenu` and its like)
or reaches through `window.MassimoParts`.

### The parts

A region of the page is a part: Preact with its signals,
written in TSX under `ui/src/<region>/`, built once and updated in place.
`make ui` bundles them with esbuild (as a Go tool,
`tools/uibundle`) into `ui/parts.js`, which is not committed;
`make ui-check` type-checks them and checks their hooks.
`ui/src/index.ts` is the entry point:
it imports `shared/data.ts` first (the web page's data as signals,
which write `state` of `app.js`: that page's alone)
and registers `window.MassimoParts`,
by region the functions the plain code calls,
which are also the UI tests' one handle (UiParts D220).
A region's root is drawn once into its place in the skeleton (`mounter` of
`shared/region.ts`):

| Region | Directory | Where it draws | What the plain code calls (`MassimoParts.…`) |
|---|---|---|---|
| the header | `header/` | `#header-pile`, `#tls-slot`, `#home-notice`, `#app-old-slot` (the notice that the app is older than the server needs, `AppOld.tsx`) | `header.render`, `header.tls` (app.js, header.js, home.js, theme.js) |
| the page's chrome | `chrome/` | ☰ in `#nav`, each page's `[data-bar]` row, the cards' heads, ↑ | `chrome.version`, `chrome.reveal` and `chrome.appMin` (header.js), `chrome.showCard` (components.js), `chrome.log` (the log's part) |
| the rooms | `rooms/` | `#rooms` | `rooms.render`, `rooms.loaded`, `rooms.result`, `rooms.ui`, `rooms.route`, `rooms.houseOpen`, `rooms.closeHouse` (app.js, rooms.js, tiles.js, header.js, login.js) |
| the Cubes | `cubes/` | `#cubes-list`, `#cube-page-body` | `cubes.render`, `cubes.polled`, `cubes.openFound`, `cubes.pairingEvent`, `cubes.pairingJoined` (app.js, home.js) |
| the users, roles and providers | `admin/` | `#sys-users-body`, `#sys-roles-body`, `#sys-caps-body`, `#sys-providers-body` | `users.load` (My profile) |
| the integrations | `integrations/` | `#sys-integrations-body` | — |
| the house-wide settings: the review and the progress | `house/` | `#house-runs` | `house.runEvent`, `house.resynced` (app.js), `house.loaded` (header.js), `house.signInAsked` (login.js) |
| the Cubes' backups: Cube backups, and Cube settings' Backup and restore | `backups/` | `#backups-cubes`, `#cube-backup-body` | `backups.cubeChanged`, `backups.restoreEvent`, `backups.resynced` (app.js) |
| the log | `log/` | `#logview` | `log.mount`, `log.event`, `log.render`, `log.load`, `log.poll`, `log.prune`, `log.cubesPolled`, `log.cubeChanged`, `log.selects`, `log.choicesChanged`, `log.loadAlerts`, `log.sign`, `log.kinds` (app.js); `log.focusHead` (the sign-in's first owner's toast); `log.state`, `log.alerts`, `log.matches`, `log.ofChoices`, `log.rangeStart`, `log.upperFirst` (the UI tests) |
| Software update | `software/` | `#sys-software-body` | `software.load` (header.js) |
| Maintenance and Limits | `maintenance/` | `#sys-maint-body`, `#sys-limits-body` | — |
| Server backups | `serverbackups/` | `#sys-server-backups-body` | — |
| System info | `sysinfo/` | `#sys-info-body` | — |
| My settings | `prefs/` | `#prefs-rows`, `#appearance` | — |
| Notifications | `notify/` | `#notify-sec` | `notify.render`, `notify.save`, `notify.takeSave`, `notify.sendNow`, `notify.ruleChanges`, `notify.canKeep`, `notify.rulesOf`, `notify.keepRules` (app.js, login.js) |
| My profile | `profile/` | `#profile-sec` | — |
| My stays, and what Rooms says to a user a stay bounds | `stays/` | `#stays-sec`, `#stay-home` | `stays.follow` (app.js followScope) |
| the sign-in | `signin/` | `#login-dialog` (the first owner's form in it), `#factor-reset-slot` (the notice of a second factor's reset, `FactorReset.tsx`), `#failed-sign-ins-slot` (the notice of failed sign-ins, `FailedSignIns.tsx`), `#factor-missing-slot` (the second factor's warning, `FactorMissing.tsx`), `#kept-changes-slot` (the notice of the changes a sign-in did not save, `KeptChanges.tsx`), `#open-banner-slot`, `#unlock-ask` (the dialog that unlocks a session or sets a factor up, `Unlock.tsx`), `#handover-ask` (the question of a session handed over, `Handover.tsx`) | `signIn.open`, `signIn.closed`, `signIn.providers`, `signIn.readApp`, `signIn.selfSigned`, `signIn.asksOwner`, `signIn.toSignIn`, `signIn.keptNotice`, `signIn.providerStep`, `askUnlock` (login.js, header.js), `askHandover` (login.js) |
| leaving the page | `leaving/` | `#leaving` | `leaving.changes`, `leaving.signOut` (header.js, login.js) |

Beside them, `MassimoParts` carries what every part shares:
`language` and `icons` (the page's language and the icons chosen,
raised by `applyLanguage` and `redrawSigns`), `signedOut` (a sign-out,
or another user's sign-in after a 401:
every region forgets what it kept of the user who was,
the session's number first), `serverEvent` (a server's event of the stream,
for the parts that follow the server while their page is shown),
`pages` (the pages' store of `shared/pages.ts`: `showView`, `isShown`,
`mayShow`, `showAddress`, `shown`),
`askPassword` (the password asked again, `shared/passwordask.tsx`,
which `api()` and `apiRaw()` of `app.js` open),
`session` and `stillSession` (the session's number,
which a plain load takes before its request,
UiParts D212) and `minute` (the page's minute at once,
which the ages and the log's time range follow,
the UI tests' handle of the clock).
An entry only the UI tests call is named so in `index.ts` and in the table;
it carries no property of a part made for a test.

`make ui` makes a second bundle for the apps' connect page,
`ui/connect-parts.js`, from `ui/src/connect.tsx` (AP Dropdowns v1.2, Block 6):
the page's own code, below, and the shared parts it draws with,
no region of the web page and none of its data,
the floating box and its confirmation, and Info's facts (`KvList` with a
fingerprint that copies itself, `kv.tsx`, `copy.tsx`, `icon.tsx`), with what they import.
The app's Gradle build runs the same bundler before it copies the page's files,
so that building the app needs Go (docs/app.md).
The connect page's own code is that bundle too: typed modules under
`ui/src/connect/`, a section a module (AP AppPages v2.1, Block 23, which moved
the script `connect.js` there; every function kept its name, body and calls):
`state.ts` (the model `conn`, the bridge, Back's state and the messages;
`conn`'s data fields are signals underneath since Block 24, made by `shared/adopt.ts`'
`adopt`, which `shared/data.ts` uses for `state` too, and written whole like the
web page's: `TestStateWrittenWhole` reads them; its handles stay plain),
`addresses.ts`, `probe.ts`, `move.ts`,
`list.ts` (the list's logic; its drawing is
the part `serverlist.tsx`) and `open.ts`, `settings.ts`
(a server's settings: opening, closing, saving, the take-on; its panel is the part
`settingspanel.tsx`), `login.ts` (its Login
section's logic: the keys and sessions left, Show in My profile, Store login;
the section's drawing is the part `loginsection.tsx`), `password.ts`
(the password asked again and its proof), `signout.ts`
(sign out and forget), `info.ts` (its Info section's logic: the time, the probe seen,
the link asked; the drawing is the part `infosection.tsx`), `remove.ts`, `pages.ts`
(the page links), `app.ts` (the app's appearance, ☰ and version), `back.ts`,
`trust.ts` (the question whether to trust a certificate), `add.ts` (adding a
server), `link.ts` (the link that adds one), `found.ts` (discovery), `core.ts`
(the server on the phone), `fragment.ts` (what the page's address says) and
`start.ts` (the page's start), beside the three parts the page already had;
and, since AP AppPages v2.2, Block 34, `queue.ts` (the sheets' queue),
`remote.ts` (the question of a public address) and `failures.ts`
(where a failure of an action from a server's settings is said, and taken back).
The page's four sheets are parts since AP AppPages v2.1, Block 25
(`sheets.tsx`): the fingerprint sheet (`#fp-dialog`), the move sheet
(`#move-dialog`), the question of a link (`#link-dialog`) and, since AP AppPages
v2.2, Block 31, the sign-in that confirms a new server (`#signin-dialog`,
its content `signin.tsx`: the shared `SignInForm` and `StepForm`,
or the comparison), each a modal
`<dialog>` drawn from its signals into `#sheets` of `connect.html` (`mountSheets`,
at the page's start, by `mounter` of `shared/region.ts`), with the ids, classes
and texts they had as markup.
`askTrust`, `askLink` and `askMove` stay promises in `trust.ts`, `link.ts` and
`move.ts`, and `askRemote` (`remote.ts`) asks in the move sheet, with words of its own
(`askSheet` of `move.ts`),
as the Add form's question of plain HTTP does (`add.ts`, its answer amber).
One sheet is asked at a time, through the queue (`inSheets` of `queue.ts`;
docs/app.md, "One sheet at a time"): at its turn an ask sets its sheet's signals,
the part opens the dialog in the drawing that shows it
(the focus on Cancel, Not now on the move sheet) and resolves the promise from its buttons
or from the dialog's own `close` event (Escape, Back),
which also tells the app what is open (`syncBack`);
the fingerprint sheet and the link's resolve true at Trust and Add and false else,
the move sheet `"yes"` or `"no"` for the button pressed and `""` for Escape or Back.
A sheet whose part throws while it draws, or whose dialog does not open,
rejects its ask, shows nothing and draws anew at its next one
(`Sheet.fail` and the boundary `Guard` of `sheets.tsx`), and the next that waits opens.
Each dialog's content lies on a `.sheet-card`, with the frames and the line of what waits
in its `.sheet-waiting` (`SheetWait`).
`back.ts` reads `sheetOpen` and the queue and closes the open sheet with `closeSheet`.
The fingerprints in the sheet and in Info are the one shared `Fingerprint` part.
A server's Login section is a part since AP AppPages v2.1, Block 26
(`loginsection.tsx`), which follows the data it draws from
(`servers`, `probes`, `can`; AP AppPages v2.2, Block 35),
patched in place as they are written.
Its ids, classes, texts and order are those `fillLogin` drew: `.server-session`
with Sign out, `.server-login-kept` with Forget login and the bound, unbound
or old line, `.server-clock-off`, `.server-store-login`, `.server-key-left` with
`.server-key-show`, `.server-session-left` and `.server-login-none`.
Its buttons call the logic as before (`signOut`, `turnOff`, `storeLogin`,
`showInProfile`) with the element, which the logic turns while it works; the part
sets only whether it is off and its title.
A server's settings panel is one part since Block 27 (`settingspanel.tsx`,
`MassimoParts.settingsPanel`): its head, the tabs and Connection's form
(`connection.tsx`), the Login section and Info (`infosection.tsx`),
drawn into the element `settings.ts` makes
(`settingsPanel`), which gives the handle of Connection's form (`conn.form`);
`destroy` takes the whole panel off, the Login section's line let go of with it.
Its parts follow the signals they read (Block 35): an element that stays
is patched in place, so that the focus, an open question
and a line's text stay through a redraw;
only the link's fold is made anew for another session or address.
Info's fact lists are the shared `KvList`
(`factList` of `infosection.tsx` makes its facts,
which `MassimoParts.facts` uses too, for the link's body).
The list of servers is a part since Block 28 (`serverlist.tsx`): its rows,
`li.server-row[data-id]` each with its head's slot `.server-head`,
which `serverHead` draws, mounted into the emptied `#server-list` of `connect.html`
(`mountList`, at the page's start, by `mounter`; a list that is not empty is an error,
as is a page without the element)
and drawn by `drawList`, which `renderServers` of `list.ts` calls
with what it worked out of `servers` and `probes` then
(`rowState`, in the order of `byName`).
`followList` (Block 35) calls `renderServers` at each write of `servers`
and `probes`, in the write's own task,
so that what follows a write finds its rows (the focus on a server added);
`followMenu` does the same for the ☰.
The logic calls `renderServers` itself only for what is no signal:
the open panel (`toggleSettings`) and the sign-outs that run (`signout.ts`),
whose ⋯ is drawn in a task of its own.
A row is kept by its server's id and made anew where there is none,
its head (`serverHead`) made with it and destroyed with it while the row still stands,
so that the focus goes on as the row goes.
The rows are drawn in the order they were made in and placed in the order of the names
by the steps the hand-drawn list took (each after the one before it, a row in its place
not touched, a new row last until it is placed),
so that the focus is lost where a row is moved, and only there, as it was.
Rows that go in one drawing are taken before it, in the page's order, each with its head's
hand-over made while the rows beside it still stand, as the hand-drawn loop took them
(the unmount that follows finds them gone).
The open settings panel is no child of the part:
`settle` (`list.ts`) puts its element at its row's end and takes it from any other row
as the row is drawn, and calls `fillFacts` there.
`<template id="tpl-server">` is gone from `connect.html`.
The cards of the page are parts since Block 29 (`cards.ts`): the Add card
(`addcard.tsx`, with the servers found, `foundlist.tsx`, and the Add form, `addform.tsx`),
App settings (`appcard.tsx`) and the server on the phone (`corecard.tsx`,
its state and calls in `core.ts`; its two dialogs, the server's first owner
and a forgotten password, are parts of `coredialogs.tsx` drawn into `#phone-ask`,
AP MobileApp v2.0, Block 7).
Each is drawn into its section of `connect.html`, which stays in the skeleton
with its `hidden` class (`#add`, `#app-card`, `#core-card`; `showPage` shows
and hides them), by `mounter` once at the page's start (`mountCards`, after the
list; a section that is not empty is an error, as is a page without it),
and `TestUIPage` holds the five mounts to the page's ids.
The ids and classes, the order and the texts are the markup's;
a text is `t()`'s at its drawing, no `data-i18n` (a part carries none),
so that a language set after the page's start is followed only where the card is drawn again:
the Add card as the found list or the search changes,
the server on the phone at each status,
App settings not (it is drawn once), which the app never does, the page being loaded anew.
The Add form is a child of the Add card, drawn again with it,
its texts worked out again (`t()`) and only its elements kept; App settings is drawn once.
What stays is patched in place, the focus staying but where its row itself moves:
the Add form's elements and App settings are the page's for as long
as it lives, so that what is typed, its caret and its focus, a busy submit or select
and the lines' classes stay where the logic puts them (`showResult`, `warnPlain`,
`whileBusy`); the logic reaches the elements through `addEls` and `appEls`,
the ids standing in no markup.
The Add card follows `conn`'s found list and search state,
and the server on the phone what `card` of `core.ts` keeps: the status
(`showCore`), the value a call is saving and the redraws asked
(AP AppPages v2.2, Block 35):
a found row is kept by its address, which the list holds one entry of
(`found.ts`: one entry an address and a server, a saved server's gone;
AP AppPages v2.2, Block 32, D43-A), and made anew where there is none,
new rows last and none moved;
a row's name and address are written at each drawing (`showWhere`),
and its Add adds the entry the list holds for the row's address at the tap,
with the name and the node last heard;
the state lines say a state through `plainState`,
the search's button turns busy (`setBusy`),
and the server on the phone's two buttons beside its state, which `whileBusy` turns,
are hidden by a class set on the element (`classList`),
which a part's own `class` would take the busy class with.
`<template id="tpl-found">` and `fromTemplate` of `components.js` are gone.
The entry starts the page as the document is read (`DOMContentLoaded`).
The modules call each other by import; only the names the UI tests and the
Android tests read by name are on `window`, each at the end of its module and
all listed in the entry's header (`ui/src/connect.tsx`).
That page's `window.MassimoParts` holds seventeen entries (docs/app.md,
"A confirmation on the connect page"): `confirm`,
a `Question` under an element the page's modules name (with its `no` label and
`focusNo`); `facts`, the rows of the link's body
(`askAppLink` of `info.ts`, through `infoFacts`) drawn into an element of the page
(docs/app.md, Info, AP AppPages, Block 9);
`pageLinks`, the list's row of page links (Servers, Add server and Settings;
AP AppPages v1.1, Block 11);
`takeOn`, the form of the take-on of another server, the shared `TypedConfirm`
(AP AppPages v1.1, Block 7);
`menu`, the list's ☰, the shared `Dropdown`, `MenuItem` and `VersionRow`
(`ui/src/connect/listmenu.tsx`, AP AppPages v1.1, Block 6; docs/app.md, "The list's ☰");
`serverHead`, a server's row head, the shared `RowHead` (`main` `"button"`)
with the ⋯'s `Dots` and `MenuItem`s and `useHandover` (`ui/src/connect/serverhead.tsx`,
AP AppPages v1.2, Block 12; Block 14, D27-D; docs/app.md, the servers of
the list): the handle it returns has `show(state)` (the name, the address, the
badges and what the ⋯ holds), `button()`
(the questions' anchor and the focus's place), `open()` (a long press),
`run(fn)` (the ⋯ turns while it runs,
one action at a time,
every item that would start a second one off meanwhile,
Open as, Sign in, Sign out, Forget login…, Remove server…
and the server's pages; Stored logins, Server info and Settings stay on:
AP AppPages v2.2, D52-A, D54-A) and `destroy()`, which hands the focus on
as the row goes; the row's frame is the head's (AP AppPages v1.4, Block 21,
F12): the open button and the ⋯ have none of their own, the ⋯ is the head's
right end, as tall as the row, set apart by a hairline, and keeps its tooltip;
`askPassword`, the shared password dialog with the page's own host (Block 5,
below); `reveal(on)`, whether that dialog's password field offers its eye
(AP AppPages v1.4, Block 18);
and `open`, `closeTop` and `watch` (AP AppPages v1.1, Block 3),
the count of floating boxes and open dialogs of the shared parts still in the page,
the close of the one opened last as Escape does, a held one staying,
and a listener of the stack, which the page's Back reads
(the web page registers `closeTop` too, AP AppPages v1.4, Block 15: the app's
Back on a server's page runs `MassimoParts.closeTop()` in the page shown,
which answers `true` for a held box and leaves it open); and
`settingsPanel` (AP AppPages v1.1, Block 8; v2.1, Block 27), a server's settings
panel: its head, tabs and Connection's form, drawn by `Tabs`, `TextField`, `Select`,
`Switch` and `FormFooter` with a `useDraft` of each field (`ui/src/connect/connection.tsx`),
the Login section and Info (`ui/src/connect/settingspanel.tsx`,
docs/app.md, "A server's settings"); `toast`, the messages at the page's
foot (`shared/toast.ts`, [Toasts](use/web-basics.md#toasts));
`result`, the line of an element of the
page that its script owns, as `showResult` hands it over (`shared/result.tsx`
`resultIn`, AP UiCleanup, Block 5; "Signs, texts and buttons"); and
`resultOut`, which lets go of such a line's element where it leaves the page
(`resultOut`, a server's settings closed); and `phoneOwner` and `phonePassword`
(AP MobileApp v2.0, Block 7), the dialogs of the server on the phone,
`PageModal`s drawn into `#phone-ask` (`ui/src/connect/coredialogs.tsx`,
docs/app.md, "Run the server on this phone").
A shared part that bundle takes, `popup.ts`, `float.tsx`, `question.tsx`,
`kv.tsx`, `copy.tsx`, `icon.tsx`, `pagelinks.tsx`, `typedconfirm.tsx`, `field.tsx`,
`tabs.tsx`, `badge.tsx`, `menupages.ts`, `me.ts` and their imports,
calls no plain script's global
but those that page loads (`i18n.js`, `components.js`),
and imports nothing that writes the web page's state:
`tools/uibundle` enforces it, and `make ui` fails, naming the global and the
files that mention it, where the bundle holds one
(`tools/uibundle/README.md`, "The guard").
The page's clock, the minute that an age follows and an open window's
next time, is `shared/clock.ts`, which touches no global of the web page,
so that `Badge` can take it;
`shared/data.ts` stays the web page's.
The password's dialog and the second step's forms
(`shared/passwordask.tsx`, `second.tsx`, `setupcode.tsx`) ask their page
through a host (`shared/host.ts`, `AskHost`; AP AppPages v1.1, Block 5),
so that they reach no global of it:
the sign-in of a proof (`prove`), a step's request (`send`),
the one-time code's call and the second factor's flag (`oneTimeCode`, `factor`),
the clock's skew (the server's less the browser's; the connect page's is the
`skew` its pending step carries, AP AppPages, Block 13 (D25-A)), whether nobody is
signed in and whether the page is in the app.
The web page's host is registered by `index.ts` (`setWebHost`)
and a part takes it where it is not given one;
the connect page passes its own with each ask
(`MassimoParts.askPassword(params, host)`, docs/app.md).
What only the web page answers (`endSession`, `passwordAt`, `loadMe`,
`setFirstPassword`, `providers`, `startProvider`) is optional,
and a host's `ways` leave out the way that needs it.
A setting's help keeps the keys of the explanations shown in a host
that the web page registers (`helpHost` of `shared/help.tsx`, called by
`index.ts` with `helpOpen` of `app.js`);
the connect page registers none.
**A server's pages in the row's ⋯** (AP AppPages v1.4, Block 20, F7, D32-A):
the pages of the server's ☰, their addresses, their entries' ids, icons
and name keys and who may open them, are ONE list, `MENU_ENTRIES` of
`ui/src/shared/menupages.ts`, which the server's ☰ (`chrome/pages.ts`:
`MENU_PAGES`, `PAGE_VIEWS`) and the app's ⋯ (`serverhead.tsx`, through
`menuPagesOf`) both read, so that they cannot differ.
Who may open a page is asked by the capability tests of `shared/me.ts` (`can`,
`settingsPageOf`, `systemOf`) of an answer built as `{mode: "users",
capabilities}` from the server's field `capabilities` (docs/app.md): a
session is held in users mode only.
A Go test (`TestMenuPagesMatchTheApp`) holds the addresses equal to the
fragments the Android adapter's `open` takes (`ServerStore.PAGES`), as
`TestConnectSpriteMatchesIndex` holds the sprite.

A helper of the plain scripts that a shared part needs moves into shared TS
and the plain scripts reach it as `MassimoParts.<name>`
(`fmtShortTime` of `shared/time.ts`); a part never copies it.

What the parts share is under `ui/src/shared/` (the table below);
read it before writing a part.
A region uses these and writes no copy of their markup.
A shared part knows no region:
its data come as properties or signals, its texts as text or as its own keys.
Two regions never import from each other (`TestRegionsKnowNoOtherRegion`:
every directory of `ui/src/` but `shared`, `model` and `plain` is a region,
and imports from itself, `shared`, `model`, Preact and the API's types alone).
A part calls the plain scripts' globals,
each declared to TypeScript in `ui/src/plain/<script>.d.ts`,
with what the parts call alone.

### The data

The page's data are signals (UiParts D123-A).
`app.js`' `state` and `theme.js`' `themeState` stay the plain objects the plain
scripts read and write, and `shared/data.ts`, imported first by the bundle,
makes their fields signals underneath as `parts.js` loads, before `init` runs
(`shared/adopt.ts`' `adopt` does it,
which the connect page's model `conn` uses too for its data fields,
as `connect/state.ts` starts: `conn.servers`, `probes`, `probeSeq`,
`seen`, `heard`, `found`, `app`, `panels` and the flags and texts beside them,
its handles plain):
a plain write is an assignment, as before,
and a part that reads a field in its drawing is drawn again when it is written.
A field is written whole, never in place (`TestStateWrittenWhole`,
which reads the written name alone: `state`, `themeState`,
the log's and `conn`'s fields; assignments of any kind, `++` and `--`,
brackets in brackets and a `window.` before the name;
a property of an item taken through `find`, `for … of`
or a local name it does not see), by the places the table names,
each of them (the table is of the web page's; `conn`'s are in `connect/`):

| Field | Written by | A part reads it as |
|---|---|---|
| `state.cubes`, `state.found` | `loadCubes`, `addFound` (home.js, the stream's `cube_found`), `clearCubeData` | a signal: the header, the Cubes, Cube backups' folds, the log's choices, the cards |
| `state.serial`, `state.tz`, `state.serverDown`, `state.newVersion` | `state.serial` by `init` (the Cube stored), `loadCubes` and `seeCube` (the Cube seen last); `state.tz` by `loadTimeZone`, false for a Cube without daylight-saving rules, nothing while they are not known, that Cube's asked at each load until it has them, another card's connected Cube whose read failed asked again a minute later at the earliest and at once as it reconnects (`readZone`); `state.serverDown` by `serverReached`, `state.newVersion` by `checkVersion` (header.js) | a signal |
| `state.data`, a record per view (a Cube's serial, or `apt:<uid>`) | `loadRooms` (`setCubeData`), `loadCubes` (a Cube gone), an apartment left, `forgetViews`, `clearCubeData`; a record's `rooms`, a room's `devices`, `vwt`, `ready`, `stale` and `unlisted` also by `updateDevice` (rooms.js) | the map a signal, and each record's `rooms`, `unlisted` and `loaded` their own; each room a `live` item, so that a state event draws its tile alone; a part reads it by `roomsOfCube` and its neighbours; a reader across all rooms (a card's panel, a room's copy, the log's names, `rfLabel`) reads the devices `untracked` and follows the list; a card's lowest and highest read each room's `vwt`, in a part of their own |
| `state.settings` | `loadSettings` (at the start and at every applying of the settings), `setSetting` | a `live` object, a signal per setting |
| `state.device` | `loadSettings` (as this browser keeps them), `storeDeviceOverrides` | the settings kept for this device alone, a signal |
| `state.me` | `loadMe` and a sign-out's `forgetSession` (login.js); `shareLanguages` of `maintenance/store.ts` sets its `label_languages` where the setting changes (`me.ts` has no setter, the signal is written whole) | the signal `me` of `shared/me.ts` itself |
| `themeState.custom`, `.draft`, `.base` | `themeState.custom` by theme.js (the schemes taken, saved, imported, forgotten, taken back at a refused push) and the scheme editor's Delete; `.draft` and `.base` by the scheme editor (`prefs/scheme.ts`) | signals |

What stays plain, and why: `state.details` (a cache of a device's detail
by its path in the API, which names its Cube,
as two Cubes can give one radio address;
no part draws from it;
`deviceDetail` fills it, taking the read of a device under way,
and a write that changes one calls `forgetDetails`,
so that no read begun before it is kept or taken),
`state.repliedAt` and `state.lastPoll` (written at every request and poll;
the header's clock reads them at its tick and at `MassimoParts.header.render`),
`state.version` (null until `/healthz` answers;
`MassimoParts.chrome.version` writes the signal `version` of `shared/server.tsx`),
the token, the stream and the poll's timer.
An open window's state changes by the clock alone:
`windowNow` of `shared/clock.ts` is raised at the next warning or alert time,
and `windowState` reads it.
A value's age moves on with the page's minute: `minuteNow` of `shared/clock.ts`,
raised once a minute by `minuteTick` (`MassimoParts.minute`,
the UI tests' handle),
which `Age` reads and at which the log drops the lines its time range no longer holds.
Their timers raise both through `clockTick`,
which a UI test that counts what the page draws by itself holds
(`MassimoParts.clock.hold`, `held_timers` of `tools/ui-test/helpers.py`):
a raise held is noted,
and made once at the hold's end (`MassimoParts.clock.release`).
Who is in is `shared/me.ts`' (`me`, and the rules `can`, `isMe`,
`canManageUsersOf`, `systemOf`, `settingsPageOf`,
line for line with login.js' `hasCap` and its like,
which the plain scripts keep, and `ownerOf`, the routes of the owner's alone):
a part's drawing that asks follows who is in,
a handler asks at that moment (UiParts D214).
The language is `lang` of `shared/lang.ts`,
empty until the page's language has loaded,
and the icons chosen `useIcons` of `shared/look.ts`;
a part reads both with `useLook()`, beside its data (rule 2 of AP UiParts).
A region's own data are its store's `live` objects and signals (`<region>/store.ts`),
written whole after each load;
a `liveMap`'s `forget` and `clear` tell the parts too.
Whatever a store keeps of a user, a question or a typed value is forgotten in
`MassimoParts.signedOut()`, and every write, message and timer that follows an
`await` takes the session's number first (`shared/session.ts`: `session`,
`stillSession`; `actionRunner`'s `bound`), and so does every plain load
(`MassimoParts.session()`, UiParts D212).
The UI tests count what each data source reads on each page (`test_data_updates.py`)
and what each showing of a page reads (`test_shell_updates.py`), and the guard
applies every source in every region (docs/ui-testing.md, sections 1 and 2).

### The plain scripts

The plain scripts are classic scripts sharing the page's global scope,
in the order the page loads them:

- `browser-probe.js`, loaded first in `<head>`, on the connect page too:
  one small use of each syntax the parts' bundles hold (ES2022,
  `tools/uibundle`), then `window.massimoSyntax = true`,
  which a browser that cannot parse the file never reaches;
  a raised target of the bundler brings its new syntax into this file,
  and so does a part's first use of a syntax that ES2022 lets through
  and this file lacks (private `#x` members, `static {}` blocks);
- `browser-check.js`, next, on both pages, in ES5 so that an old browser
  runs it: it asks by presence for what the page needs
  (the probe's flag, the library, the page's and the elements' calls,
  `WebAssembly` and, where it is there, that the page's policy lets it
  build a module (`'wasm-unsafe-eval'`, which an older browser ignores),
  the style sheet's `:has()`, `dialog:modal` and `inset`;
  nothing cosmetic, no list of versions), and where something is missing
  shows the skeleton's warning (`#browser-warning`): for each need missing,
  a line of what will not work without it (`#browser-effects`, an item
  for the needs that share an effect), and the names of the needs;
  where the page does not load, the warning shows that line alone;
  the connect page's items are its own where a lack does something else
  to it;
  `TestUIBrowserCheck` holds the items of both pages to the needs tested,
  but for `Object.fromEntries`, which the connect page names without a line;
  a reverse proxy that sends a stricter `Content-Security-Policy`
  makes `'wasm-unsafe-eval'` count as missing in a current browser too:
  the line about the password sign-in is then true,
  the title "too old" is not;
  it reads the language's JSON itself, since a browser that lacks a
  need may not get as far as the page's translation;
  its one name on the page is `window.massimoBrowser`, `{missing}`;
  nothing is built to do a missing need's work:
  the page warns and stays as it is.
  The oldest browser the pages are known to work in is Chromium 105
  (105.0.5195, run headless on Linux against a fake Cube,
  at 1100 and 390 px, in English, with the pages of the 0.20 line:
  no warning; the password sign-in, the room tiles, a setpoint change,
  the pages from ☰, the menus closing by Escape and by a click outside,
  the password asked again, a message over that dialog,
  the **Copy** button's bubble and the week programme editor
  worked as in a current Chromium,
  but for some borders and fills, which `color-mix()` draws
  and Chromium 105 does not have;
  no Android WebView, phone or installed app was run).
  Safari's and Firefox's minimum is not stated:
  neither was run so far, but that in Firefox 115
  (IceCat 115.24.0 on Windows, a build of `main`, no Cube connected)
  the warning named `:has()` and the password sign-in worked.
- `boot.js`, loaded in `<head>`: the stored Light or Dark choice on `<html>`
  before the first paint, and the error of the loading state after 15 s.
  Until `login.js` knows who is in (`endLoading`) the body is `loading`
  and shows only `#boot`, Massimo's mark in the middle of the window (`style.css`);
  no answer to the read of who is in in 15 s shows the error there, with Retry;
  a read that fails ends the state as it always did;
  and the link of a session handed over, `#handover=…&user=…`,
  read and removed from the address bar before any other script reads the address
  (`handedOver`);
- `i18n.js`, the texts, `t()` and `tn()`, and `applyI18n` for the skeleton;
  the connect page loads it too;
- `components.js`, the builders the connect page, `login.js`,
  `config.js`' kit and `app.js`' help build with,
  and what the parts call of the page's: the menus' arrow keys,
  a copy, a bubble, an icon-only button's tooltip text (`iconButton`,
  `button`'s `icon` option, `tipped`: `data-tip`, which `shared/tooltip.tsx` shows),
  the messages at the foot (`showToast` and
  `clearToasts`, over `MassimoParts.toast`, which keep a call made before the
  parts have run), a sign's blinking and a plain result line (`showResult`,
  which hands its element to `MassimoParts.result`: "Signs, texts and buttons");
  every menu is a part's (`Dropdown`), a floating box of `shared/popup.ts`,
  the connect page's ☰ too (AP AppPages v1.1, Block 6);
- `app.js`, the core: the state, the storage and the settings with their scopes,
  the API with the token and the 401,
  the helpers the plain scripts and the parts share (a temperature, help,
  the Cube clock), and a setpoint as the devices show it, OFF for 4.5 °C,
  for the plain scripts (`fmtSetpoint`, the week programme's kit;
  the parts' is `shared/setpoint.tsx`'), the loads, the poll,
  the home page's poll when it is shown from another page (`homeShown`),
  the event stream's connection and its kinds, each handed to its part,
  the language and `init`;
- `header.js`, what stays plain of the header:
  the server's clock and its last answer,
  a Cube's link's sign and word, the version check, the certificate's text,
  the server's state, the address at home and the session's handover token
  (`loadHomeAddress`, `keepHandover`, `homeLink`);
  `home.js`, the home notice's place shown or hidden,
  the Cubes a `cube_found` event adds and the way to them,
  and what a Cube's address outside the networks needs;
- `rooms.js` and `tiles.js`,
  the rooms' actions (the stepper's setpoint and its timer,
  a setpoint chosen from SET's list, a tile's writes,
  a room's setpoint waiting for its thermostats (`awaitMembers`), the presets,
  the locks, the holiday form,
  Escape) and the room's facts they use (UiParts D218;
  the others are `ui/src/model/room.ts`'),
  among them the room thermostat (`roomThermostat`, whose state is the room's,
  as its virtual wall thermostat names it) and the room's presets (`roomPresets`,
  the room's entry's);
- `week-program.js`, the week programme editor, an element of its own,
  `<massimo-week-program>`,
  so that a Home Assistant card can use the same editor:
  it holds the editor's behaviour, works on a model the page keeps,
  builds its controls with a kit the page gives it (`components.js`, `t()`,
  `weekKit` of `config.js`),
  and tells the page of every edit with a `change` event; the programme tab,
  a part (`ui/src/rooms/Config.tsx`),
  makes it once in an element it leaves to it and puts its two resets beside
  Cancel and Send;
- `login.js`, the session: who is in, `askLogin` and what follows a sign-in,
  the sign-in by OPAQUE and through a provider,
  the question and the exchange of a session handed over (`takeHandover`),
  the pushes,
  the settings that follow the user,
  the first owner asked for at a read of who is in (`askLogin("owner")`) and a
  running page held still behind the card the user opened (its poll stopped,
  its stream closed, both started again where the card is left); its card,
  the first owner's form in it and the open server's banner are parts (`ui/src/signin/`);
  `providers.js`, the enabled sign-in providers,
  which the sign-in and two parts read;
- `theme.js`, the mode and the colour schemes, applied as the script loads,
  the appearance applied (`applyAppearance`) and the system's changes it follows;
- `notifytext.js`, a notification's text; `notify.js`,
  the service worker's language and the message of a notification,
  from the stream or the service worker;
- `parts.js`, the bundle.

A script's top-level code runs as it loads, and the `DOMContentLoaded`
listeners in the order the scripts register them,
so the order of the tags matters where one script's top-level code needs
another's (`theme.js` after `app.js`, `config.js` after `week-program.js`,
`parts.js` last).
`go test ./internal/server` refuses a top-level name that two scripts declare,
and a script embedded that the page does not load
(but those of `uiScriptsOffPage` in `ui_test.go`).
The connect page (`connect.html`) loads `i18n.js`, `components.js`
and its bundle `connect-parts.js` ("The parts"),
and no `parts.js` and no script of its own:
what it draws, it draws as parts (the list, the cards, the sheets, a server's settings);
no script uses `innerHTML`.

### The stream

The heating units have data and a stream of their own, in a part
(`ui/src/units/stream.ts`): the list of `GET /api/v1/units` is the signal
`units` of `shared/units.ts`, which the part alone writes, whole.
`app.js`' `syncUnits` says whether the page reads units for who is in
(a user with `units.read`, not one limited to apartments,
no apartment shown and no card standing in the page's place),
and it is called where the page opens its streams, at each poll before the
Cubes are read, and where who is in is read (`applyCaps`);
`MassimoParts.units.sync` is single flight, and where the list is empty
no stream opens, so that the next poll asks again.
The stream is `GET /api/v1/units/events` with a ticket of its own,
`?lang=` and, where an event was read, `last_event_id`;
a `resync` forgets the id, and it and a stream opened without an id read the
list again, the events that come meanwhile applied after it.
`closeEvents` closes it and keeps the units; a change of the language closes
it, forgets the id and opens it anew.
A unit whose `connected` is false is "not connected" only after 15 s, counted
from when the page first saw it so (D44-A).
A command of the card (`units/commands.ts`) is held by field and action in
this page's memory alone (D43-A) and asked about with
`GET /api/v1/commands/{id}`, every second for 5 s and then every 3 s,
until it is neither `queued` nor `sent`; the units' stream has no event for it.
Nothing of it is a toast: how it ended stands at the field or action (D45-A).

`app.js` follows one stream of every Cube (`GET /api/v1/events`),
opened with a ticket, none while a card the user opened holds a running page still
(`connectEvents`, AP FirstOwner D35);
It is open in a Cube's view and in an apartment's alike;
another Cube seen, or an apartment chosen, opens no second one where one is open,
waiting to retry or being opened.
A user limited to apartments (`cubeless`) has none, and asks for no ticket.
Under `one` (`state.cubesLoaded`, above) it follows one Cube alone,
`GET /api/v1/cubes/{sn}/events` with that route's ticket (`state.eventsCube`),
opened anew where another Cube is chosen,
in an apartment's view too, where it brings the server's events
and the notifications;
`pageCubes` is then the Cube seen last while its card is open or the log,
Cube settings, Week programmes or Room settings is shown, else none,
`cubeFresh` holds only for the Cube followed,
and what was held of a Cube not followed is marked old (`state.data[sn].old`)
and drawn by no card until read anew.
An event of the Cube followed, its card closed, marks what is held of it as behind,
which the log, Cube settings and the card read where they show it.
A part that needs the rooms of another Cube reads them on demand
with `loadRooms(serial)`, which keeps them in `state.data`
without following that Cube, so they are not current after the answer.
The page keeps each view's rooms, devices without a room and whether they were read
under its key, a Cube's serial or `apt:<uid>` for an apartment's
(`viewOf`; `state.data`; `roomsOfCube`, `unlistedOfCube`, `cubeLoaded`,
and, for a Cube's alone, `roomOfCube`, since the Cubes of an apartment repeat
room numbers), and shows each Cube's in its card,
or an apartment's in its one card.
An apartment's record is made by its read (`fetchApartmentRooms`)
and kept only while the apartment is chosen:
no stream of all Cubes follows it, so it is never current (`cubeFresh`)
and is read before it is drawn.
A load opens the stream where none serves the Cube seen last (`openStream`)
and waits for it, 1 s at most (`STREAM_WAIT_MS`), or until it fails,
and not again after a wait in vain until a stream has opened (`streamSilent`),
then reads that Cube's rooms, first and alone,
and the other Cubes' (`pageCubes`) in turn.
In an apartment's view the load waits for no Cube's rooms:
it reads the apartment's, then opens its stream,
and the Cubes behind it are read afterwards, under `one` none
unless something shows them
(the log, Cube settings, Week programmes, Room settings).
A stream that resumes nothing says nothing of what changed before it,
so as it opens every Cube read by then is read again,
the one seen last among them, but where a load waits for that opening to read it.
A Cube the stream's cursor lacks, as one added, is read at its `resync`.
A ticket asked for one stream opens no other:
where another is due once it comes, it is dropped,
and the poll moves a stream that follows another than the page does.
A read of a Cube's rooms keeps the events of that Cube that come meanwhile
(`duringRead`) and applies them to the answer.
The other Cubes are read in turn (`readCubes`), one after another,
each after a read of the view shown under way;
a Cube a person looks at does not wait for the others,
only for a read of its own under way.
A `resync` or `connected` of another Cube has the Cubes' list read before its rooms;
where that read fails, no rooms are read and the poll takes them up.
A Cube looked at (`seeCube`) shows what is held and is read again,
since a device's out of date is worked out as the server answers,
and no event tells it (D5-A).
The poll reads every card's rooms, one after another, the Cube seen last's first,
while the stream is not open and at **Refresh now**,
and as ⌂ is shown from another page;
it reads that Cube's while what is held of it may be behind (a read failed),
and an apartment's at every interval, since its stream carries no Cube-level event,
and while the stream is open the other Cubes not read or behind
(`readMissing`), one whose read failed after a wait that doubles each time,
up to ten minutes.
Every event of a Cube names it (`cube_serial`).
Its `state`, `config` and `battery` change that Cube's data (`updateDevice`,
`updateBattery` of rooms.js, each given the record's key and,
for an apartment's, the event's keyed part of the Cube),
and `metadata`, `paired`, `device_forgotten`, `unconfirmed`, `mismatch`, `clock`
and a `state` that reports a thermostat anew read its rooms again;
`hello`, `disconnected`, `slots` and `cube_clock` are `loadCubes`,
and `connected` reads the Cube seen last by `refresh`, another in turn, the list first.
The pairing, a restore and `MassimoParts.serverEvent` take every Cube's events,
each by its own serial;
the log takes those of the Cube seen last and the server's own,
an event without `cube_serial` only of a kind the server writes itself
(`SERVER_KINDS`), since a Cube whose serial is not known yet sends its own without;
`resync` of the Cube seen last is `refresh`
(in an apartment's view the Cube is read in turn, the list first)
with `MassimoParts.backups.resynced` and `MassimoParts.serverEvent`,
and of another reads first the Cubes' list and then, in turn, its rooms:
a Cube the server has not greeted yet answers no rooms,
and the list says so, so that what is typed for its rooms is kept.
`cube_found` goes to `addFound`, `notification`, of any Cube, to `notifyToast`,
and every other kind the log knows (`MassimoParts.log.kinds`) to the log
and to `MassimoParts.serverEvent`.
A `change` of a window limit or a stale threshold has the maintenance region
call `loadAllRooms` on every page,
so that the tiles' signs follow at once (AP ServerLimits, D5-A):
the server sends a `change` to every stream, whatever the role holds.
The home page shown from another page reads them too, in a whole poll,
`poll(true)`, then `restartPolling`,
in `homeShown`, on the page store's `onView` (D17-A);
the `change`'s read stays for a page that stays on Rooms,
whose poll reads none of the shown Cube's rooms while the stream is open
and they are current.
An event's read of a thing waits for the page's own request for it to end,
and reads once (`burstReader` of `shared/burst.ts`).

Beside it, where an apartment is chosen, the apartment's stream is open
(`connectAptEvents`, `state.aptEvents`, `state.aptEventsOpen`),
with its own cursor, its own retry and its own close and reconnect:
a ticket from `POST …/apartments/{id}/events/ticket`, then
`…/events?devices=all`, its events found by their `cube` and room
(`updateDevice(d, "apt:<uid>", cube)`, which keeps a device's `uid` and `apt`).
Its `state`, `battery` and `config` events are followed in place, the other
room events (`unconfirmed`, `clock`, `device_forgotten`, `device_revived`,
`disagree`, `drift`, `wall_reset`, `error_reset`, `error_watch`) and `resync`
read the rooms again;
its id is the whole cursor of every Cube of it, kept as `apt:<uid>` and sent
back as `last_event_id`.
Nothing of it goes to the log or to the Cubes' parts,
and a stream the server ends (a change of the apartment's rooms or Cubes)
is opened again with a new ticket and the cursor.
It is closed as another view is chosen (`selectApartment`, and `showCubes`),
so that an event of the apartment left is not applied to the new view.
An apartment's view so holds two event streams, two of the browser's six
connections per host over plain HTTP/1.1, shared by all its tabs,
and so does a page that shows a Cube's view where the server holds a heating
unit the user sees (the units' stream), so that three such tabs fill the six;
over HTTP/2 (a TLS reverse proxy, `docs/reverse-proxy.md`) there is no such limit.

A user who becomes limited to apartments while the page runs, or loses one,
keeps nothing of the views it may not see any more (`lostView`, `forgetViews`):
their records, the reads waiting and under way, whose answers are dropped,
what their tiles keep, their panels, forms and clocks (`state.tz`),
the log's rooms read, the pairings and the restore runs (`forgetLost`,
`forgetView`, `cubeModeFollows`).

### The settings runs

The Cubes' runs (`runs.ts`), what a run costs (`runcost.ts`),
the selection (`runselection.ts`) and the lock (`runlock.tsx`)
are shared parts, since the rooms' configuration and the repairs read them too;
the review and the progress are the region `ui/src/house/`.

The pages of all rooms share further pieces.
The **selection** (`runselection.ts`) keeps what is chosen and not sent,
per Cube, device and setting, in the tab's `sessionStorage`:
choosing the device's value takes the choice away,
what a run sends cannot be changed until it ends,
what it did not send stays chosen,
and a sign-out, or another user in the tab, forgets all.
A choice for a device that has left its room is not sent:
the foot and the review name it and offer to remove it.
A room whose choice changed since a run offers no **Retry** for it.
The **head** (`filterbar.tsx`) chooses all Cubes or one,
which under `cubes_loaded` `one` is the Cube shown, with no all Cubes,
and only what differs,
in the words each page gives it.
The **budget strip** (`budget.tsx`) stays under the header and the page's row,
a line per Cube shown, with a choice or with a run,
the names, the bars and the words in three columns.
The **foot** (`tray.tsx`) holds the runs,
with **Abort**, **Undo…** and **Dismiss** for a result, in this browser,
in columns in a wide window
(a result with every room confirmed leaves 10 minutes
after this browser first saw it so, `dismissed.ts`),
and the selection with its share of the budget,
how many devices the filter hides, **Reset** and **Review…**.
The share is planned again once a run of the Cube ends
or a device's configuration changes; a failed plan offers **Ask again**.
In a narrow window the strip keeps at its top only the Cubes with a run
or a choice.

The first of those pages is **Week programmes** (`Programmes.tsx`,
`#programmes`, `?cube=`).
Both pages are entries of ☰ (`MENU_ENTRIES` of `shared/menupages.ts`)
and of a Cube card's ⋯ (`rooms/Card.tsx`), which sets the address with `?cube=`:
the page reads it as it does at a reload or at back and forward,
so that the card calls nothing of `house/` and chooses no Cube itself.
From a card (`openAddress` of `shared/pages.ts`),
and at an address that names another Cube than the page's,
the filter of the differences is turned off (and Room settings' value filters),
so that the Cube's rooms show;
back, forward and ☰ to what the page showed keep them.
A Cube nobody has is dropped once every Cube listed has its serial number:
a Cube configured by its address has none until it answered,
and an address naming it waits for that.
`overview.ts` reads `GET /api/v1/cubes/{serial}/config` for the Cubes shown,
when the page is opened, and again after the Cube's values change,
after its run and at a resync, one read at a time, nothing while not shown.
`weeks.ts` makes the rows of it, the server's values alone,
and puts a choice of days into the selection,
marked `own` where it was made for one thermostat alone
(the review names what any other thermostat loses);
after each read it drops the choices a device turns out to have;
`Room.tsx` draws a room's rows, `editor.tsx` the week editor of the tiles
choosing into the selection, `sheets.tsx` Copy to… and Set for all,
`grid.ts` the one stop of Tab and the arrow keys,
and `view.ts` what the user chose to see, forgotten at a sign-out.

The second is **Room settings** (`Settings.tsx`, `#roomsettings`, `?cube=`).
It reads through `overview.ts` as Week programmes does,
and shares its selection, head, strip and foot.
`values.ts` says what each setting is, what a thermostat has and will have,
and puts a choice or a Reset into the selection,
refusing what `shared/configrules.ts` or a minimum above the maximum rules out
(the rooms' configuration takes its ranges there too);
`badges.tsx` draws the value badges and the entries,
`menubox.tsx` their menus, drawn while open.
`view.ts` alone reads and chooses the Cube of a page that follows one.
There another Cube shown draws the cards anew, so that no menu acts on it,
and closes Week programmes' Set for all.

Both pages open for a user who may `configure`
and is not limited to apartments.
For a limited user their addresses show the home page,
no route of a Cube is asked,
and one who is limited while a page is open keeps nothing of a Cube:
what was chosen and read is forgotten, and an answer under way is dropped.

The page reads each Cube's run when it knows the Cube,
again at its events `config_run` and `config_run_room`, of any Cube,
and at a resync;
every 10 s while it goes, or has a room still sent (30 reads at most),
and no event can come
(the stream closed, or `cubes_loaded` of `GET /healthz` being `one`
and the run another Cube's).

### Signs, texts and buttons

A state is a sign, a colour and a mark, so that it reads without its colour:
nothing for a state that is fine, a triangle for a warning (amber),
a cross for a failure (red).
`Sign` of `shared/icon.tsx`
draw a kind of thing in a state (`signOf` of `components.js`:
the radio and the window as the person chooses, `ICON_CHOICES`,
the Wi-Fi fan or the tower,
the opening sash with the mark inside its frame or the paned window with it at
the bottom right, as the original MAX! software has it; `SIGNS`:
the network of a Cube's link with it on top, the cog for the settings,
the disk for a form's unsaved changes), the drawing and the mark two parts,
so that the mark alone blinks;
`Badge` leads a warning's or a failure's badge with its mark (`Mark`) and sets it in bold,
while a badge that names a state, such as a mode, stays regular;
`keepBlink` keeps a mark's blinking where it was across the drawings that make a
new element of it.
The icons draw in the token `warn-mark`,
a brighter amber than the text's `warn`, at a contrast of 3 on a tile,
the text at 4.5 (`TestUIDefaultSchemeMatchesCSS`); the filled amber,
`fill-warn`, is the Manual mode's alone.
The list of what is wrong in a place is the shared part `Problems`,
wherever it is put, its entries one format at every level:
the icon in a column of its own, the name and a grey detail beside it,
the badges under the name,
and the entries under it (`subs`) indented to the name,
a line down from its icon.
A line that says how an action went is one component (`Result`,
`shared/result.tsx`; AP UiCleanup v1.0, D68-E):
a success line, green, has a **×** and goes by itself,
after the time it takes to read its text ([Toasts](use/web-basics.md#toasts)),
counted while the line can be seen;
an error, red, has a **×** and stays;
a state or a field's hint ("waiting", a write under way, a read that failed,
"Restarting…", the range under a field) has neither and stands until it changes.
The time starts when the line is first shown, does not run
while its page, card or fold is hidden or the window is in the background,
and stands while the pointer or the keyboard focus is on the line.
A closed line stays closed when the page draws again,
and × gives the focus back to the control that caused the line,
or, where that control is gone or outside the line's card,
to the title of the card.
The lines the plain scripts write are the same component:
`showResult(el, text, ok, state, from)` of `components.js`
(`from` an element, or a function that finds it when the × is pressed,
as an `Outcome`'s `from`) hands the element
to `MassimoParts.result` (`resultIn`, on both pages), which draws the line
in the element itself, keeping its id and classes and giving its `role`
to the text:
the page's message line (`#message`), the Cubes' lines (`#cubes-msg`,
`#cube-page-msg`) and the line under the devices without a room
(`#unlisted-msg`), and on the app's connect page `#app-msg` and a server
panel's `.server-msg` (errors), `#add-msg` (a hint), and `#found-state` and
`#core-status`, the search's state and the server on the phone's status, which
are states in the colours of their own classes: `plain`, a sixth parameter of
`showResult` and the fourth of `resultIn`, leaves a line neither green nor red.
A text says an error or a success by `ok`, and `state` marks a state or a hint,
which has neither × nor end: "cannot load" on the message line is one,
which a read that works takes back (`takeBackState`),
and so does a write that was not sent, which waited for the sign-in the read follows,
except one kept for a Cube not shown.
Any other result stays until its time or its × takes it away,
or until the page's script takes it back by name,
as a runner's empty text does, a field's next valid entry,
a save of App settings that works and leaving them,
and a failed save of the user's settings or of the log's marks
(`prefs.saveFailed`, `log.markFailed`), which a later save of the same thing
that works takes back:
`showResult` and `showMessage` return what takes their text back, and it does
so only while the line still says that text, so that another message the shared
line has been given meanwhile stays, and a line closed by its × or its time is
left alone.
A user who is gone takes back every line the plain scripts wrote
(`forgetLines`, called by `forgetSession`), so that the next user sees nothing
of what the page said to the one before, a success's time included,
which runs only while its line is seen;
a Cube chosen on Cube settings or in the log, or, under `cubes_loaded` `one`,
on Week programmes or Room settings (`chooseCube`) takes back the message line,
since it is about the Cube left, but for the outcomes that name their Cube,
and a Cube merely looked at (`seeCube`) takes back a failed read's text;
a read that works and a reconnect of the stream leave it.
A server's settings let go of their line as they close (`dropResult`,
`MassimoParts.resultOut`).
Before the parts have run it writes the text and the classes as it did.
The check on a form's **Save** and the bubble below are no result lines.

A short text that says what was done, such as "Copied",
shows for a moment in the page's bubble (`showBubble` of `components.js`,
which `copied` calls):
above the control the user acted on, centred on it as far as the window lets it,
8 px inside the window's edges at most,
and below the control where the window has no room above it;
at the window's bottom centre, above the safe area, where no control is given:
the version rows of the server's ☰ and of the app's list's ☰ say it there,
since a tap on them closes the menu that holds them (AP MobileApp, D115-D;
`copyable`'s and `copyIcon`'s `foot`, the parts' `Copy` with `foot`).
It stays 1.4 s, unless told otherwise, and a newer bubble takes its place;
it goes earlier at a scroll that moves its control, the page's or a box's,
and once the control has left the page or is hidden,
so that it never says over a new element what was done to the one before
(a suggested password's Copy, drawn anew at each suggestion).
It is one element, made at the first bubble,
on the page and the connect page alike,
over the toast and everything else of the page, hidden from a screen reader;
it sits in the page's body, or, for a control inside an open modal dialog,
which the top layer puts above the body,
or one that says it is (`aria-modal`, the password's,
which lies over the body by its z-index), in that dialog, with its live region
(a copy in the dialogs of the second factor shows and says "Copied");
its text is said once in the page's polite live region beside it.
A button that sends a request is busy from its click until the answer: off,
with a turning ring after its text, and `aria-busy` (`BusyButton`, `useBusy`),
so that a second click or Enter sends nothing.
Each request of the page (`apiRequest`, `apiRaw`) sends the language the page shows
as `Accept-Language`, and the event stream as `?lang=`,
since an `EventSource` sets no header,
so that the server resolves a room's, a device's, an apartment's and a role's name
(`docs/api-v1.md`, "Labels") in the language of the page where the user's setting
is `auto` and this device has its own; a user's own language setting decides over both.
A role's form edits its `stored_name`, the name the role holds itself, not `name`,
which is the one the caller reads (its label, else its text).
The name fields of a room (Room tab), a device (Devices tab), an apartment and a role
are `NameField`s (AP Apartments v1.4, Block 6, D20-A): the field edits the stored name,
and the translations of the languages `labels.languages` lists are written by the
form's own Save after the name, a PUT of the label route for each changed row;
the owner's role, whose name cannot be changed, and a room's virtual wall thermostat
have none, and a built-in role's field is what it was.
A request waits about 20 seconds for its answer (`apiRequest` of `app.js`,
AP MobileApp, D82-A),
so that a link that stalls leaves no button turning for good:
then it fails as "no answer from the server",
a write adding that it may have been done all the same;
the routes that wait longer by design have limits of their own (`waitOf`),
each a little longer than the server's own:
a repair's run ten and a half minutes, the server's being ten;
every other write to a Cube, its rooms or its devices, and a Cube added,
five and a half minutes, a device's settings,
its removal and the configurations and week programs taking up to five,
a setpoint up to two; the search for Cubes a minute and a half;
the look for an update, also as an update is started, 75 seconds,
the server's look taking up to 30 under a lock another look may hold as long;
the look for integrations on the LAN and the end of a sign-in through a provider
45 seconds; a job of the server's backups,
which has no limit of its own and waits for the one that runs (a backup made,
copied, checked or retried, a copy deleted, a target added and read),
a quarter of an hour, and a target's test 75 seconds,
the server's taking up to one minute;
the stream's ticket the 20 seconds of every other request.
The event stream and what the page sends as it is left (`keepalive`) have none,
and neither has what goes as a file (`apiRaw`):
a backup's download, a server backup's download and upload,
and a restore's plan and its run.
A refusal of the server is said in the page's language (AP ErrorCodes):
the error `apiRequest` and `apiRaw` throw (`refusalError`)
has as its message the text of the answer's `code` in the page's tables (`err.<code>`),
with its `params` filled in,
a room and a device by the names the page has for them
where the request was for the Cube seen last
(a room so for a parameter whose name ends in `_room` too),
a duration as the page's lists name it, "15 min" for the API's "15m",
where the code's params are durations (`REFUSAL_DURATIONS`:
the window rule's `alert` and `warning`; `MassimoParts.apiDuration`),
a token, a parameter's word such as `stayed` or `room0`,
by the code's text of it, `err.<code>.<token>`, where the tables have one,
else as given, a list's tokens each so,
and a refusal that stopped this one, its `reason`, by its own text;
the move's `life_error` is such a refusal,
"the move went through, its new life did not start":
its `reason` (`stayed`, `ended`, `unanswered`, `store`)
is said by `err.device_life_not_started.<token>`,
and the Devices tab offers to start the new life (AP Apartments v1.4, Block 3);
the server's English `error` where English has no text for the code,
or the answer no code;
the status line where it has no `error` either.
So every line that shows an error's message shows it in the page's language,
and the error keeps the answer's `status`, `data`, `code` and `params`.
`refusalText` of `app.js` gives the same text for a refusal kept with a result,
which is no thrown error,
such as why a repair's preview has nothing to send or would be refused now,
its `nothing` or its `refused` by the preview's `code` and `params`;
and for an error kept with a step or a run, by its `error`, `code` and `params`:
a restore that stopped (`backups/`), the last failed reboot and why the reboot
and the restart are not offered (`maintenance/`, their `blocked_code`),
what the next start refuses of the settings (`maintenance/`,
a refusal's `code`),
why updates cannot be started, and why a release check, a package source,
a start or the backup before an update failed (`software/`),
a device a room's configuration did not reach (`rooms/configuration.ts`),
a log line's error and a command's step (`log/`),
a Cube's proxy that does not listen and the certificate
of the proxy in front of the server (`sysinfo/`, `cubes/`,
their `error_code`),
and the server backups' errors, stored and live, a restore's refusals
and errors among them (`serverbackups/`, `signin/FromBackup.tsx`);
one kept before the codes by its English `error`;
it is text, set as text, never markup.
A refusal shows where the user acted, on its tile's or its card's line,
as before: a code makes no toast of it (D5-A).
A part gives the focus in the handler of the user's action,
or in a layout effect, in the drawing that shows the thing, never in an effect,
which runs a frame later, when a user may be typing elsewhere;
a handler that must let a listener of the page run first sets a timer for it (a
tile's problem list opened from its line,
after the click outside that closes an open menu:
`NotReadyLine` of `rooms/Tile.tsx`);
a card's badges are set from a layout effect,
or from an effect of the data they count.
The texts are in `ui/i18n/<lang>.json`, one flat table per language,
English the base; a new text is a key in all six files,
which `go test ./internal/server` checks against the skeleton and the parts.
A new region is a directory under `ui/src/`, its place in the skeleton,
its row in the table above and a section in its page under `docs/use/`;
a new frame is a partial, listed in `uiPartials`.

### The model

What several regions read of the API's data beside its fields is under
`ui/src/model/` (`capLabel` of `cap.ts`, what a capability allows,
and `includedHint`,
why a switch of one that another includes is held on (`CAP_INCLUDES`,
the server's includes), for the roles and the integrations, and `event.ts`,
a server's event of the stream (`ServerEvent`) and the settings a change event
set (`settingsChanged`), for the parts that follow the server, among it):
it knows the API's data and no region,
holds no state and no part with hooks of its own,
and may put shared parts together into a small piece of that data;
it imports from itself, the shared parts,
Preact and the API's types alone (`TestModelKnowsNoRegion`).
What one region alone reads stays in the region, anything with state too,
and what is not about the API's data is a shared part.
A part with state that two regions draw is a shared part too (UiParts D193),
since `model/` holds no state and no region imports another:
the form that puts a device into a room (`put.tsx`) and the repairs (`repair.tsx`),
with how long a name may be and the name a device is offered (`name.ts`),
which they read; the update's state (`update.ts`, UiParts D219),
which Software update writes and the server's sign reads.
Such a part knows the API's data and sends its own requests,
and still knows no region:
it imports none, its texts are keys of its own (`put.…`, `repair.…`, `name.…`),
and it reads no id or class of a region's markup it does not draw itself.
`cube.tsx` holds the choice of a Cube (`CubeChoice`),
a Cube's address split into host and port (`hostPort`),
the cube before its name (`CubeIcon`), its network sign (`CubeSign`),
its link's row in its own pill's list (`CubeLink`) and its problems as an entry
of `Problems` (`cubeEntry`,
`cubeSettingItems`) with the label naming their kinds and the Cubes found
(`problemsLabelOf`),
and the keys its settings' forms are kept by (`cubeFormKey`, `roomFormKey`);
`found.tsx` what a Cube or a Massimo proxy found is and who serves it (`foundWhat`);
`device.ts` a device by its radio address as the page names it (`rfLabel`),
a room by its name, else its number (`roomName`),
a failed radiogram's name (`radiogramName`) and a finding's words (`mismatchArgs`,
`mismatchText`), a device's type as its icon (`deviceIcon`),
an open window's state by the page's clock (`windowState`,
`WINDOW_TONE`) and what is wrong with a device as items of `Problems` (`deviceProblems`),
and a device as an entry of `Problems` (`deviceEntry`),
which the rooms list in a tile and a device's row,
and a Cube's entry under the Cube;
`room.ts` the device whose temperature stands for the room (`roomActualDevice`,
`roomActual`), a stale device's warning (`staleText`),
a holiday's end as the API takes it (`apiUntil`) and what a device has not shown
of the writes to it (`confirmItem`, `confirmFieldsText`, `confirmFieldName`);
a value's age it takes from `received` of `rooms.js`, as the rooms do;
`opensetup.ts` what an open server left to its first owner in words (`openSetupText`),
for the first owner's toast and the log's `open_setup` line.

An element's id made by a part (what `aria-labelledby` names)
comes from `useOwnId` (`shared/ownid.ts`), never from Preact's `useId`,
which starts again in each root:
two regions' dialogs would have the same id, and one the other's name.

### The head row

A Cube's head (Cube settings and System settings), a device's row,
and the head of a user's, a role's and a server backup's panel
are one layout, the class `head-row` in `style.css`
(AP HomePage v1.0, Block 2, D15-A), and so are the other panels with a ⋯
(a provider's, a server backup target's, an integration's):
the name and its signs at the left, the badges, or a Cube's pill, at the right
(the class `head-end`),
and the menu **⋯** at the top right.
The badges stay left of ⋯ where they fit beside the name;
where they do not, they go under ⋯ and end where ⋯ ends.
No script measures:
the row is a box of its own whose name and signs float left,
whose end floats right after a spacer that keeps ⋯'s place on the first line,
and ⋯ lies over the spacer.
⋯ follows the badges in the markup, so that the Tab key reaches it after them.
The line's height is ⋯'s own and the place kept is ⋯'s width,
both from its font size in rem, so that they grow with the text,
and the gap is smaller up to 480 px.
A head asks for another size with `--head-line`, `--head-dots`
and `--head-gap`, set on an element around the row and its ⋯,
and ⋯ takes the line and the width with the row,
as a card's 36 px head is to do.
A head without ⋯ keeps no place for it.
A Cube's source badge in System settings keeps a line of its own at the left,
and a card's badges stay where they were.

### Headers and their levels

The pages' headings have four levels, each with one element and one look
(AP UiCleanup, Block 8; D70-A), and none is skipped: a page's outline falls
by any steps and rises by one,
so that a screen reader's list of headings is in order.

| Level | What it titles | Element | Look |
|---|---|---|---|
| Page | a page | `h2` | the page bar's title |
| Card | a section of the page that folds or stands alone, a tile and a Cube's card included | `h3` | the cards' titles |
| In a Cube's card | a room, in a closed card's line and on its tile, and Devices without a room | `h4` | as a tile's title, a line's smaller |
| Group | a titled part of a card | `h4`, in a room's tile `h5` | `GroupTitle`: muted, 1 rem, weight 600, a line above it |
| Caption | a small title over a list or a set of fields, in a group, a panel or a form | `h4`, inside a group `h5`; in a room's tile `h5` and `h6` | `Caption`: 0.9 rem, weight 600, no line |

The product's name in the header is the page's `h1`.
A page's title is the page bar's (`chrome/Bar.tsx`); the log's, which has
a tile of its own, is the `h2` in its head; the app's page has Servers, an
`h2` that only a screen reader meets.
The home page's is **Cubes** (`h2#rooms-title`), the title of its row
(`rooms/Row.tsx`), shown with the page
and before the home notice that says why the page is empty,
so that a screen reader that jumps to it passes no reason;
the Cubes' cards under it are `h3`, and their rooms `h4`.
Where an apartment is shown, and for a user limited to apartments,
it reads **Apartments** and the row is the title alone;
until who is in is known, the title has no word and is not shown.
Cube settings draws the Cube's panel in no card, under the page's `h2`, so
that the panel has a card's title for the screen reader alone:
`h3.cube-page-name`, the class `visually-hidden`, the Cube's name as the panel
names it (`src/cubes/index.tsx`, before the panel, and only where the page shows a
Cube), so that the Cube's repairs, a group, follow an `h3` as a room's do; the
focus a line gives back to the first title shown (`shared/result.tsx`) skips
every title of the class `visually-hidden`.
A card's title is the `h3` of its head, in the HTML partials
(`button.section-fold` folds it), a Cube's card's, or, for the app's phone
card, the `h3` of its `header.tile-head`;
a room's tile and Devices without a room, in a Cube's card, are titled by an `h4`.
That head's title is drawn as the `h2` it was (`.tile-head:not(.section-head) h3`
in `style.css`); the app's Add page has no head, and its **On this network**
is its one `h3`, as it was.
A group is `GroupTitle` (`shared/grouptitle.tsx`): My profile's **Sessions and keys**
and **Linked accounts**, Notifications' three groups, Appearance, the server
backups' three, Integrations' **Waiting for approval** and **Seen on the LAN**,
**Last updates** in Software update and the repair box's title (the box's Close is its `end`);
its text is the heading's name alone, and it has a line above it, but for
Notifications' first group (`.notify > .group-title:first-child`), the repair box's
title (`.repair-box > .group-title`) and a column's group row
(`.col-group > .group-title`), which draw none; **Waiting for approval**,
**Last updates** and **Sessions and keys** keep it.
A caption is `Caption` (`shared/caption.tsx`), an `h4`, or with `group` an `h5`
for one that stands under a group's title, a repair's name under the repair
box's title; where it stands, `style.css` gives it its place by the context
(`.config-body .caption`, `.choices-head .caption`) and never another look.
In a room's tile, under the room's `h4`, a group's title is an `h5`
and a caption an `h5` or `h6` (`HeadingDepth`).
The plain scripts write the same class: `h5.caption`
(`week-program.js`, in a tile, which cannot import a part),
as the app's connect page's Info does (`ui/src/connect/infosection.tsx`):
a plain script's title takes one of the four levels and its class too,
and `tools/ui-test/test_headings.py` fails on a heading of none.
What stays what it is: a fold's summary, a panel's name (`.server-panel-title`,
the scheme editor's), a row's label, and the titles of a dialog and of
its steps (`dialog.tsx`, `Restore.tsx`'s `sb-restore-h`, the sign-in card, the
help of the messages): each is a page of its own, its own `h3` first, and a
caption inside takes the caption's look.

### The shared parts


| Part or helper | File | For | Properties or arguments |
|---|---|---|---|
| `register`, `mounter` | `region.ts` | a region's functions as `MassimoParts.<name>`; its root drawn once into the page's container | `name`, `fns`; `id`, `root` |
| `adopt` | `adopt.ts` | the fields of a plain object made signals underneath, each from its plain value: a write is an assignment, a read tracks (`state`, `themeState` and the like in `data.ts`, the connect page's `conn` in `connect/state.ts`) | the object; the names of its fields |
| `live`, `liveMap` | `live.ts` | objects whose properties are signals, for what a region keeps per place; the plain code reads and writes them as before | `init`; `make`, then `of(key)`, `forget(key)` (what it was kept for is gone), `clear()` |
| `lang`, `useLang`, `languageChanged`, `tParts`, `joinParts`, `languageOptions` | `lang.ts` | the page's language as a signal, raised by `applyLanguage` (`MassimoParts.language`, `languageChanged`); a text with parts in it (`tNodes`); parts joined with " · ", the empty ones left out; the choices of the language, from the browser first (My settings, the sign-in's ☰) | `key`, `texts`, `parts`; `parts`, `lead` (" · " before the first too) |
| `PageLinks`, `PageLink` | `pagelinks.tsx` | the row of page links (AP AppPages v1.1, Block 11; the page-switch of `chrome/Bar.tsx` before): a button per page with its icon and its name (`.page-link-label`), the page shown filled and `aria-current`, a click on it opening nothing, all as wide as the longest name among those shown (`--tab-name`, measured while the row is shown); the icon alone below 900 px but for the page shown (style.css). The settings pages of a server's page (`chrome/Bar.tsx`) and the app's list (`connect.tsx`, `MassimoParts.pageLinks`, Servers, Add server and Settings) draw it; it takes no global of the web page | `pages` (`view`, `icon`, `key`, `needs`), `current`, `onPick`, `shown`, `watch` |
| `ModeChoice` | `mode.tsx` | the mode's choice, light, dark or as the system, `state.settings.theme`, a choice to `chooseMode`, a `SlideChoice` (Appearance, the sign-in's ☰) | `id`, `label`, `help`, `wide` |
| `SlideChoice` | `slide.tsx` | a choice of two to five short options as a sliding switch: a `Field` whose control is a radio group (`id` its own, named by the row's words, `<id>-label`), the chosen one filled by a second copy of the labels clipped to it, placed by measuring (one `ResizeObserver`), the chosen label filled itself until then and where nothing can be measured; options that do not fit in one row wrap, none cut; no dragging | `id`, `label`, `help`, `wide`, `value`, `options` (`[value, label]`), `onChange` |
| `version`, `VersionRow`, `splitVersion` | `server.tsx` | the server's version as `/healthz` gave it when the page loaded (`MassimoParts.chrome.version`), the sign-in card's foot reading it; a ☰'s first row, Massimo's mark and the short version, always copying the whole with its copy icon, closing ☰ and saying it at the window's foot (AP MobileApp, D115-D; AP AppPages v1.1, Block 6): the web page's ☰, the sign-in card's and the app list's (`MassimoParts.menu`, with the app's version and its own name for the copy); `splitVersion` separates the short version ("v0.1.0-alpha.4") from what it was built with, and is what `SysInfo.tsx` and `signin/Card.tsx` read, no global of the web page | `id` (the version's element), `value` (another version than the server's), `named` (the name of its copy, completed as "Copy …") |
| `update`, `updateOut`, `updateLatest` | `update.ts` | the update's state as Software update last read it, null before (UiParts D219): whether a newer version is out and which, for the server's sign in the header and Software update's card | — |
| `useLook`, `useIcons`, `iconsChanged` | `look.ts` | what every part's drawing reads beside its data, the language and the icons chosen (`useLook`); the icons chosen for the window and the radio alone, as a signal raised by `redrawSigns` (`MassimoParts.icons`, `iconsChanged`), which `Sign` reads | – |
| `Island` | `island.tsx` | a plain piece inside a part: an element the part draws empty and plain code fills, again where a key or the language changed | `tag` (div, p, span), `cls`, `keys`, `fill(el)` |
| `Fold`, `FoldHead` | `fold.tsx` | a details that opens and closes, the toggle of its making not passed on; a panel's head | `id` (the plain markup's id, which a region keeps: System info's two folds), `cls`, `open`, `onToggle(open)`, `summary`, `summaryProps`, `data`, the body as children; `before`, `name`, `mono`, `after` (after the monospaced part, a sign of the thing's state), `badges`, `menu` (a `Dots` at the head's top right: the head is then a head row of the class `panel-head` with the menu over its top right, which keeps the panel from folding through `keepFold`); `Fold`'s `leaveTo`, for a fold in a list of folds: the elements a panel taken from the page with the focus in it gives it to after the next panel's ⋯ and the one before's (`useHandover`) |
| `useHandover`, `useFocusTrail`, `useFocusReturn`, `cardHead` | `handover.ts` | where the focus goes when what holds it goes (AP Dropdowns v1.3, Blocks 10 to 13): the one hand-over for a panel of a list of panels (`Fold`'s `leaveTo`) and a row of a list of rows, taken from the page by a Yes, a poll or another browser, or as a list goes with its last row; the focus counts as the item's where it is in it as it goes or was last put there (`useFocusTrail`: a press counts, a click on plain text takes it out) and is on the body now, as a Yes leaves it; it goes, without scrolling the page where the target is in view, to the first of these that is in the page, not off and drawn: the next sibling's ⋯, its head where the item is a panel, the previous sibling's, and then the elements `fallback` gives, in order (the list's Add button, its title, `cardHead` of what stays of its card); a sibling is of the item's kind, its ⋯ found under it by `dots` read with the item as `:scope` (`:scope > summary > details.dots > summary` for a panel), so that a row that holds rows of its own gives its own selector (a `ListRow`'s head's, `:scope > .list-row-head > details.dots > summary`, is the one of the device rows, a device head of a room's settings, a server backup key's and a device of Your devices); the item is judged as it goes and the focus given in a microtask, after the drawing, to the first candidate still in the page; `useFocusReturn` gives the focus back to `to` as a box that held it closes (a repairs box, its Close pressed) where it is on the body | `item` (the item's ref), `dots`, `fallback()`, `on`; `shown`, `within`, `to`; `within`, `on` (`useFocusTrail`'s: the hook's ref holds whether the focus was last put in the element); `el` |
| `Foldable` | `fold.tsx` | a plain fold of one class, `foldable` (AP Dropdowns v1.3, Block 8): a `Fold` with a muted summary of 0.9 rem and the chevron of a panel's head, which turns as it opens, for what is rarely used and sits in a card's flow: My profile's **Change password** and **Second factor (2FA)**, **New API key** at the top of Sessions and keys (`Tokens`, class `key-new`) and a role's **Capabilities** (`RoleForm`, class `role-caps-fold`; AP Dropdowns v1.3, Block 9), whose state each caller keeps live, per place and user, or per role (`profile.keyOpen`, `userUI`'s `keyOpen`, `roleUI`'s `capsOpen`); the plain fold of `sys-sub` is another class; it reads no global of the web page | `Fold`'s, but `cls` is the caller's classes beside `foldable` |
| `GroupTitle` | `grouptitle.tsx` | the group's title, the third level of the headers (AP Dropdowns v1.3, Block 8; AP UiCleanup, Block 8, "Headers and their levels"): one `h4` (in a room's tile an `h5`) of the class `group-title`, muted, 1 rem, weight 600, a line above it (none above the first of Notifications' groups, the repair box's title nor in a column's group row, which draws its own), named by its text alone; it takes `tabIndex` -1, so that a part can give it the focus by script where the row that held it goes, without its being a stop of the Tab key; used by My profile's **Sessions and keys** and **Linked accounts** (a user's panel's and an integration's user's too), Notifications' **On this device**, **What notifies you** and **Your devices**, My settings' **Appearance** (`ColumnGroup`), Maintenance's **Backups**, **Targets** and **Keys** of the server backups, Integrations' **Waiting for approval** and **Seen on the LAN**, Software update's **Last updates** and the repair box's title (with its Close as `end`); not the cards' own titles (`section-title`, an `h3`), `ColumnHead`, nor a caption (`Caption`); it reads no global of the web page | `title` (its text), `id` (a section's `aria-labelledby`), `end` (content at the right end of its row, an ⓘ or a ⋯; the title is then the heading's name alone, by an id of its text from a counter, since `useId` restarts in each root the page draws), `titleRef` (the heading's element, a component's own `ref` being no prop: where the row that held the focus goes, the part gives it to the title) |
| `Caption` | `caption.tsx` | the caption, the fourth level of the headers (AP UiCleanup, Block 8, "Headers and their levels"): the small title over a list or a set of fields, in a group, a panel, a form or a box, an `h4` of the class `caption` (0.9 rem, weight 600, no line; its place is the context's, in `style.css`), or with `group` an `h5` for one that stands under a group's title, each a level lower in a room's tile (`HeadingDepth`); used by a room's configuration (**Radiator thermostats of the room**, **Devices**, the week program's day copy, the copy's choices), the users inside an Integrations panel, a repair's name, the sections of the help of the messages; the plain scripts write the same element of the class `caption`; it reads no global of the web page | `title` (its text), `group` (an `h5`), `cls` (a class of the caller's, besides `caption`), `id` |
| `mainMenuButton` | `menu.tsx` | the header's ☰ button, filled by the page's chrome, for a part that gives the focus back there (the open server's Hide, ☰'s Create the owner…) | |
| `Dropdown` | `menu.tsx` | a menu that drops down, a `details.menu` whose list is a floating box (`float`) while it is open, with `arrows` its arrow keys (`menuArrows`): open, ArrowDown and ArrowUp move between its entries alone, those shown (a box, and not hidden by visibility), round at the ends, while a list, a field or a radio button in it keeps its own arrow keys; closed, ArrowDown and Alt+ArrowDown on its summary open it, the focus on its first item, the key's scroll of the page prevented (AP ServerLimits, D16-A); with no item on, it opens all the same, the focus staying on its summary, where the arrow keys then scroll nothing; with `focusCurrent` the focus on its current item when it opens (among `arrows`' items, else its list's buttons that are on), and with `arrows` too it opens as a choice, at Alt+ArrowUp and F4 as well, the focus on that item at every key; it is placed again, the page not scrolled, where its list changes its size while it is open; a click on any button of its list closes it, but on one marked `data-keep-open` (`MenuItem`'s `keepOpen`); with `greyed` (`useTipOn`'s) it cannot be used now: its summary greyed, its click and its arrow keys opening nothing but the reason, and a menu left open closed (a tile's MORE without an RT or WT); with `focusBack` a click on a button of its list, but one marked `data-keep-open`, gives its summary the focus before the button's own handler runs, which may open what takes it from there | `id`, `cls`, `summaryId`, `summaryCls`, `label` (without it the summary is named by its text), `title` (where the tooltip is not the label), `icon` (the summary shows an icon or a character and no word: its tooltip is the page's, `data-tip`, and it has no `title`; ☰, Sections, ⋯ and the Cube choice at its narrow widths), `summary`, `listCls`, `arrows` (a selector of its items; `MENU_BUTTONS`, the list's own buttons that are on, for a menu of `MenuItem`s: ☰, Sections, the `Picker`), `focusCurrent`, `focusBack`, `busy` (the summary turning while a request sent from its list runs), `greyed`, `onClick`, `onOpen` (told each time it opens), `onClose` (told each time it closes), the items as children |
| `MenuItem` | `menu.tsx` | a menu's button, its icon, label, the icons after it and a grey second line | `icon`, `blank`, `label`, `icons`, `sub` (the second line, a text or elements, there whenever given, empty too), `subCls` (its class), `cls`, `value` (its `data-value`), `current`, `disabled`, `busy`, `keepOpen` (a click on it leaves the menu open, for an item whose result shows in the list), `greyed` (`useTipOn`'s: an item that cannot be used now is shown, `aria-disabled`, its reason its description and its click showing it in a tip, the menu staying open: a device's Replaces… and Restore settings), `onClick`; for an item with a floating box of its own, `buttonRef` (the box's button) and `box` (`{ id, open }`, which gives it `aria-haspopup`, `aria-expanded` and `aria-controls`), with `keepOpen`; `current` "page" for the entry of the page shown (☰'s), `id`, `title`, `aria` (its name for a screen reader), `describedBy` (the id of a line that describes it: Test's "Save first"), `labelId` and `after` (a mark at its end) where the page names them |
| `Dots` | `dots.tsx` | the menu **⋯** of what can be done with a row, a tile or a box (AP Dropdowns v1.2, Block 5): a `Dropdown` whose summary is ⋯ and whose list is its `MenuItem`s, the arrow keys between them; an item chosen gives ⋯ the focus (`focusBack`), and a question or a form that the item opens floats from ⋯ (`summaryRef` is the button of its `useAsk` or `Float`), takes the focus from there and gives it back; ⋯ turns while a request sent from it runs; its button is filled with the grey of the section heads (`--card-head`) and outlined by `--line`, a step toward the text colour (`--fg`) hovered or open (`.menu.dots` in `style.css`: AP Dropdowns v1.3, Block 7); with no item there is no ⋯; a room tile's, a row's of a user's sessions and keys, a Cube backup's row's, a linked account's, a device's of Your devices and Appearance's title row's, a room's device rows' and a device without a room's, a device's head in a room's settings, a server's row in the app's list (`MassimoParts.serverHead`, AP AppPages v1.2, Block 12; Block 14), whose ⋯ sits in the row's frame instead (AP AppPages v1.4, Block 21), a server backup key's first line (the device rows', the device head's, the key's and Your devices' through `ListRow`, AP Dropdowns v1.5, Block 19), and the head of a server backup's, a user's, a server backup target's, a provider's, a role's, an integration's and a Cube's panel (`FoldHead`'s `menu`, or the Cube head's own; `keepFold` keeps a click in ⋯, or in a question drawn beside it, from folding the panel) | `label` (its name, after what it acts on), `title`, `cls`, `summaryCls`, `summaryRef`, `busy`, `onClick`, `onOpen`, `onClose` (told as it opens and closes), the items as children |
| `ListRow`, `RowHead` | `listrow.tsx` | a list row's head as one part (AP Dropdowns v1.5, Block 19; D54-A, D55-B): the head's left to right, the icon (a sprite symbol in a `span` of the class `iconCls`; with an `iconLabel` the span is an image named by it: its `title`, `aria-label` and `role="img"`, as the device row's type icon; without one, or with the empty text, the icon is decorative, the span `aria-hidden="true"` with no role, `title` or `aria-label`, which a screen reader skips and axe's `role-img-alt` has no image to ask a name for, as the app's server row's (AP Dropdowns v1.5, Block 19; D60-A), so that its button's name begins with the server's name; the same span either way, the attributes alone differ; no `icon`, none drawn), the who (`title`, then `badges`; a `title` given as a text, which is the plain code's, is drawn in a `span` of the classes `titleCls` and `list-row-title`, a node is drawn as it is and never wrapped, so that the five rows' markup is as it was) and the menu **⋯** (`Dots` of the caller's `items`, `label`, `busy`, `menuRef`, `menuCls`, `menuSummaryCls`; no item, no ⋯), which is always the head's right-most item, stated once in style.css (`.list-row-head`, `.list-row-who`, `.list-row-icon`); the sub-line (`sub`) under the head, a sibling of it (a text in a `span` of the classes `subCls` and `list-row-sub`, as the title); with `main` `"button"` and `onOpen` the icon, the title, the sub-line and the badges are ONE `button` (`openCls`, `.list-row-open`) with ⋯ beside it, outside it, so that the sub-line is phrasing content there; `headCls` and `whoCls` beside the part's own. `RowHead` is the head alone, and the sub-line after it where the head is plain; `ListRow` is the root, the head and what follows it as children: `as` (`div`, `li` or `form`), `cls` (the root's classes, first, the part's `list-row` after them), `rootRef`, `rootProps` (its other attributes: `data-…`, a form's `onSubmit` and `useForm`'s props but the ref), and the row's focus, `useHandover` with `dots` (the head's own ⋯ where not given) and `fallback`, and `useFocusReturn` for `focusBack`, so that no row keeps its own selector. A redraw is an update in place: every slot keeps its place, so that the same nodes, the focus on ⋯ and an open ⋯ stay. The app's server row (`serverhead.tsx`, AP AppPages, Block 14, D27-D: `main` `"button"`, its own `Dots` items and hand-over), the device row (`rooms/Devices.tsx`), a device's head in a room's settings (`rooms/ConfigDevices.tsx`), a server backup key's row (`serverbackups/Keys.tsx`), a device of Your devices (`notify/Notify.tsx`, whose head gained `div.notify-device-head`) and a target's state (`TargetState`, `serverbackups/Targets.tsx`, whose who gained `span.sb-target-what`; it has no ⋯) draw it, each with the classes it had. | `icon`, `iconCls`, `iconLabel`, `title`, `titleCls`, `badges`, `sub`, `subCls`, `items`, `label`, `busy`, `menuRef`, `menuCls`, `menuSummaryCls`, `onMenu` (told, true and false, as ⋯'s menu opens and closes: a device row reads what greys its life items only while it is open), `main`, `onOpen`, `openCls`, `headCls`, `whoCls`; `ListRow`: `as`, `cls`, `rootRef`, `rootProps`, `dots`, `fallback`, `focusBack`, the row's children |
| `Picker` | `menu.tsx` | a menu that chooses one item, its summary the chosen one; closed, it opens at ArrowDown, Alt+ArrowDown, Alt+ArrowUp and F4, the focus on the chosen item (`Dropdown`'s `arrows` and `focusCurrent`) | `id`, `cls`, `summaryId`, `summaryCls`, `entries` (an item `{ value, label, sub, icon, icons, disabled }`, `{ group }` or `{ separator: true }`), `value`, `onPick(value)`, `onOpen` (told each time it opens, `Dropdown`'s: the Cube choice reads the apartments with it), `shown` (`{ icon, label, title, aria }`) |
| `useTipOn` | `tip.tsx` | a tip for buttons that are there already, which cannot be used now and say why (a room tile's controls without an RT or WT, its configuration's tabs, `Tabs`; AP Dropdowns v1.0, Block 1): `greyed`, spread on each of them in place of what it does, makes it greyed with `aria-disabled` (never `disabled`, which would swallow the tap), names the tip as its description and opens the tip under the button pressed, by a click, a tap, Enter or Space, the same button closing it; the tip is placed again at every drawing while open, and what holds its box (a tile, the tabs' row) is positioned meanwhile, so that it follows its button; the click goes no further, a menu's summary opening nothing; `box` is the one tip, drawn once near the buttons; a floating box as `Tip`'s | `text` (the tip's, "" for none: the box left out and an open tip closed); gives `{ greyed, box }`; a `Greyed` is what `greyed` is |
| `Tip` | `tip.tsx` | a button with a short label that shows a text in a small box under itself while open, its first letter a capital (the label's full term: a room tile's IS and SET, a card's summary's), named by its label and then the text (`aria-labelledby`, the box's text in the name while hidden too: "IS measured temperature"); a floating box (`usePopup`): one open at a time, the menus among them, Escape closing it alone, the focus staying on the button, a click outside, a change of page and a sign-out closing it; the button says whether it is open (`aria-expanded`) and names the box as what it controls; no menu, it has no items and takes no focus | `keepOpen` (in a menu's box: its click leaves the menu open), `text` (the box's text), `label` (the short label, after the children in the button), `labelCls` (its class), `cls` (the button's classes beside `tip-btn`), the button's content before the label as children (an icon) |
| `usePopup`, `useFloating`, `float`, `across`, `modalOf`, `placePopups`, `dismissPopups`, `closePopups`, `openPopups`, `closeTopPopup`, `onTopPopup`, `watchPopups`, `joinDialog` | `popup.ts` | the floating box (AP Dropdowns v1.0, Block 2), which every menu, tip and a room tile's SET list is: a box that floats from a button, in its caller's markup beside it, taken while it is open. One is open at a time, but for one opened from a button inside another, which stays. A click outside closes it and, with `leave`, the focus moving out of it, and a Tab without Shift on its last control; Escape closes the one opened last and nothing else (seen first and stopped there), the focus back on its button where it was in it, but is left to a modal dialog the box is not in (the password prompt over a box that has sent), whose clicks are not outside it either, so that the prompt's Cancel leaves the form that asked; a change of page (`dismissPopups`, which `showView` calls) and a sign-out (`closePopups`, `MassimoParts.signedOut`) close them; while `held` (something is being sent) a sign-out alone does, an Escape pressed in it doing nothing. A box whose button is gone from the page is closed as it would be placed. It is placed under its button, kept 16 px inside the window's sides, one placed `under` lined up with its button's left edge, or with `align: "right"` its right one, and moved from there just far enough to be inside; where it does not fit above the window's bottom the page scrolls until it does, lengthened by an empty element where the box ends it, at most until the button is just under what is pinned at the window's top (`header.top`, `.page-bar`), and only then does it scroll inside, in `scroll`'s element where one is given, 160 px at least; a button that is pinned itself scrolls no page; no box of the stack opens upward (`across`, its placing, is exported for the tooltip, which is placed above its button where there is room, centred on it, in the modal dialog the button is in: `modalOf`), but one placed `under` whose button is in a modal dialog, which would cut it off at its edge: it is fixed in the window there, past that edge, placed again as the dialog scrolls or changes its size, and moved up where it would end below the window. It is placed again, the page not scrolled (but where it fitted the window and not even its 160 px do any more, grown or the window shrunk: then as at the opening), at a resize, by `placePopups` (the header's row folded) and by `place`. The app's Back reads the stack (AP AppPages v1.1, Block 3): `openPopups()` counts the boxes shown and still in the page (an entry whose box has gone, as after a redraw that removed its button, is not counted) and the open dialogs that joined; `closeTopPopup()` closes the one opened last as Escape does, the focus back on its button where it was in it, a held one staying open, and says whether there was one; `placed` of a `Floating` is told after every placing whether the box took the whole window over its button (`whole`), and with false when it is taken off where it did, so that its part draws a button of its own there; `watchPopups(fn)` calls `fn` whenever a box opens or goes, returning what stops it; `joinDialog({ box, backdrop, close, held })` puts a modal dialog on the stack for those three alone (`Modal` and `PageModal` do while they are shown; `close` is what Back does to it, the dialog's own `close()` where not given; `backdrop` gives the element of its own that dims the page behind it, where it draws one, a click on which is one on the dialog): no click, focus or change of page closes or places it. A dialog that joined counts as modal for the rest of the file as one in the top layer (`:modal`) does, so that `PageModal`, which is not in it, keeps its Escape and its clicks from the boxes it is not over and has the boxes opened in it placed in the window; `onTopPopup(box)` says whether a box is the one opened last that is counted. `popup.ts` imports Preact and its signals alone, so that a bundle of its own can have it | `usePopup(prefix, { button, box, scroll, held, leave, under, align })` for a part whose own button opens it (`button`, `box` and `scroll` functions giving elements; `under` puts a box under the button wherever the markup holds it, else the style sheet places it), giving `{ id, open, toggle, close, place }`; `useFloating(open, { …, close, placed })` where the state is the caller's, giving `place`; `float({ …, close })` outside a drawing (a menu's `details`), giving `{ place(page), off() }`; `place(true)` scrolls the page as at the opening; `placePopups(root)`; `openPopups()`, `closeTopPopup()`, `watchPopups(fn)`, `joinDialog({ box, backdrop, close, held })`, `onTopPopup(box)` |
| `Tooltip`, `mountTooltip` | `tooltip.tsx` | the tooltip of every icon-only button (AP UiCleanup, Block 9; D83-B, D114-A), one box that shows an element's `data-tip` ([Menus and tips](use/web-basics.md#menus-and-tips)), on hover 0.4 s after a real move of the mouse, at once on keyboard focus and after a hold of 0.5 s on a touch screen, above the button and under it where there is no room above, in the modal dialog the button is in; no part of the popup stack, so that it closes no menu and no Back; each page's entry point calls `mountTooltip` once (`index.ts`, `connect.tsx`), and it listens on the window, so that a button of the plain scripts is served as one of a part | none |
| `Float` | `float.tsx` | the floating box for any content, on `useFloating`: a `div.float` in the caller's markup beside its button, shown while `open`, lined up with its button's right edge, or with `align="left"` the left one, and moved just far enough where the window lacks the room; its children scroll where the box does not fit the window, `foot` (a question's answers) staying in view under them; `onClose` is asked by Escape, a click outside, a change of page, a sign-out and another box opening, by a sign-out alone while `held`. The caller sets its button's `aria-expanded` and `aria-controls`, and moves the focus back where one of its actions closes it. The focus moves into it as it opens by `focus`, a selector of what in it takes it, or by a layout effect of the component that draws `Float` (the parent's: one of its content would run before the box is placed). With `keep` its content stays drawn, hidden, while it is closed, so that what was typed is there when it opens again, until a sign-out drops it. With `above` it lies over a button at the window's foot; with `whole` (px) it takes the whole window, 16 px inside it, over its button where the room above the button is less than that; `leave` closes it where the focus moves out of it to anything but its button, and where Tab, without Shift, is pressed on its last control, which may leave the page for the browser's own controls (the focus is not given back); `placed` is told after each placing whether it took the whole window, over its button; `scrolls` puts its body in the Tab order, for a text without a control of its own, which a keyboard could not scroll else; `quiet` sets `aria-live="off"`, so that a box that opens in a live region (the column of messages) is not read out as it comes. It imports `popup.ts` and `cls.ts` alone beside Preact | `button` (a ref), `boxRef` (holds the box), `align` ("right" by default), `above`, `whole`, `open`, `onClose`, `held`, `keep`, `focus` (a selector), `leave`, `placed`, `grown` (a value whose change scrolls the page for the box again, for content read after it opened), `scrolls`, `quiet`, `id`, `cls`, `role` ("dialog" by default), `label`, `labelledBy`, `foot`, the content as children |
| `boxArrows` | `boxarrows.ts` | the arrow keys of a box that a menu's item opens (More's Eco and Comfort, Setpoint changes): between its buttons, round, kept from the menu's own arrows | the box's `onKeyDown` |
| `actionRunner` | `action.ts` | a request, a reload, and its outcome (`Outcome`, `{ text, ok, state, from }`: `state` marks a state or a field's hint, no result, `from` is the control that caused it, or a function that finds it when the × is pressed, for one drawn after the line or in the place of the one that was pressed: the restore's refusal and its outcome) in the region's message line (`showResult`) or in a part's state that a `ResultLine` draws, a reload that fails after a request taken leaving it a success, said with why the load failed; `taken` hands a write's answer to the store's entry before that reload, so that no control shows what was | `where()`, `set(res)`, `reload()`, `bound` (an answer after a sign-out reloads and says nothing, `session.ts`); gives `run(fn, ok, fail)`, `ok` a text or a function that makes it once `fn` is done, from what it learnt, `fn`'s outcome knowing the control last used as the run started (`lastUsed`), and `say(text, ok, state)`; `set`; `send`, `write(answer)` |
| `Icon` | `icon.tsx` | a symbol of the page (`iconEl`) | `symbol`, `cls`, `mark` (the symbol is a mark, which blinks where the style makes it), `useId` (its `use` element's id, where the page names it) |
| `Sign` | `icon.tsx` | a kind of `SIGNS` in a state, its mark blinking; the connect page's "changed here" mark is one, drawn in its tab by `connection.tsx` | `kind`, `state` ("", ok, warn, bad, open), `cls`, `blink` (the mark's key), `label` (named for a screen reader, else hidden) |
| `Mark` | `icon.tsx` | a mark alone | `state` (warn, bad), `blink` |
| `CountIcon` | `icon.tsx` | an icon with a number in its corner | `symbol`, `n`, `cls` |
| `IconButton`, `tipAttrs` | `icon.tsx` | a button that is an icon (`symbol`) or a character (`glyph`: a ×, a − or a ⌃) and no word, named for a screen reader (`iconButton`) and with the page's tooltip, `data-tip`, never a `title` ([Menus and tips](use/web-basics.md#menus-and-tips)): a tile's info and cog and its steps, the copy icon, help's question mark, the password's eye and dice, a message's ×; `tipAttrs(label, title)` gives that text and `aria-description` for a button built by hand (a summary, a ×) | `symbol` or `glyph`, `label` (its name, and its tooltip without `title`), `title`, `buttonRef`, `cls`, `iconCls` (the icon's class, `ni` by default, `hi` for help's line drawing), `mark`, and the button's own attributes (`id`, `aria-expanded`, `aria-controls`, `data-…`, the handlers) |
| `Badge` | `badge.tsx` | a `.flag` led by its mark for a warning or a failure; a state, never a control | `kind`, `text`, `blink`, `title` (its tooltip, null for none), `sign` (a drawing that is the badge's whole content, named for a screen reader by `title`), children after the text |
| `FactorBadge` | `badge.tsx` | the second factor's icon as a `Badge`, in the drawing chosen under Appearance: that a role or a capability needs a factor, or, of kind `bad`, that a user needs one and has none | `kind` (`mode` by default), `title` |
| `ColumnHead`, `ColumnRow`, `ColumnGroup` | `column.tsx` | a column of its own at the right of rows, a tinted band with a heading: My settings' **only on this device** (`DevRow`) and Capabilities for every role's **needs 2FA**; a group's title is the shared `GroupTitle` alone in the row's first cell, and the column's cell, the row's right end, holds the group's ⋯, centred in it above the rows' switches and tinted half as strong as theirs (AP Dropdowns v1.3, D27-B); where the column goes away (My settings with no sync) the cell stays for the ⋯, flush right and without a tint | `label`, `title` (the heading's tooltip); `cell` (the column's content, none for an empty cell), `last` (the column's rounded foot), children on the left; `title` (a group's), `cell` (the group's content in the column's cell of its title row, a ⋯) and `titleRef` (the title's element); `cls`, `cellCls` (the caller's classes on the row and on the cell) |
| `Notice` | `badge.tsx` | a lasting warning with since when | `text`, `since`, `next`, `cls`, `id`, `role`, `hidden` (the class `hidden`, the line kept in its place), children after |
| `Age` | `badge.tsx` | how old a value is, by the page's minute (`minuteNow` of `shared/clock.ts`), its exact time in expert mode and as its tooltip | `at`, `stale`, `plain` |
| `Since` | `badge.tsx` | from when a badge's state holds, after its text (a problem list's item) | `at` |
| `Result`, `resultIn`, `lastUsed` | `result.tsx` | the one component of a line that says how something went (AP UiCleanup v1.0, D68-E): its text, green or red, hidden while there is none; with `x` a **×**, named Close to a screen reader and without a text of its own, following the text, 24 px to press and making no line taller; with `timeout` the line goes by itself: 0 or none never, -1 the reading time (`autoMs`, `time.ts`), else that many milliseconds; the time starts as the line is first shown, runs only while it can be seen (`checkVisibility`, looked at every quarter second: not in a hidden page, card or fold, nor with the window in the background) and stands while the pointer or the keyboard focus is on it; a new outcome of the same words puts its text anew into the line, so that a screen reader is told again; the time run and "closed" are kept with the outcome object, so that a redraw, or the line drawn in another place, neither starts the time anew nor brings a closed line back, a new outcome with the same words being a new line, and an outcome that has a × or a time is one stored object, not one made in the drawing; × gives the focus to the control that caused the line, the outcome's `from`, else the one last used as the line was first drawn (`lastUsed`: a control clicked or changed by the user, a menu's item or a floating box's control standing for what opened it), where that control is in the line's card, and else, or where it is gone, to the card's title; of the web page's globals it takes `t` alone, which `i18n.js` gives the connect page too; `resultIn` draws the same line in an element the plain scripts own, at once, the element itself being the line (its classes `hidden`, `ok`, `bad` and `result-closable`, its hold on its own events, its `role` handed to the text, and the text and the × drawn in it): `showResult` of `components.js` calls it as `MassimoParts.result`, on both pages, with a × and the automatic time for a success, a × for an error and neither for a state, and says when the line is closed; `plain` makes the line neither green nor red (a state in the colours of its element's own classes); `resultOut` lets go of the line of an element that leaves the page: its tree is unmounted | `res` (an `Outcome` or null), `x`, `timeout`, `cls`, `role` (on the text, not on the line, so that a screen reader is told the text alone), `id`, `kept`, `plain` (neither green nor red: no `ok` and no `bad` in the class, for a fact or a hint), `as` (its element where that is not a paragraph: `li` in a list, `span` in a line of text), what stands beside the text as children (a button, a sign); `lastUsed()`; `closedOf(res)` and `closeResult(res)`, for what closes with the line (My profile's error at the page's foot), and `focusOn(el)`; `resultIn(el, res, gone, plain)`, `resultOut(el)` |
| `ResultLine` | `badge.tsx` | the line that says how an action went, as an `actionRunner`'s `set` gives it: a `Result` whose × and time come from the outcome: a success has a × and goes after the automatic time, an error has a × and stays, and is in the error colour (`--bad`: each class a `ResultLine` is drawn with has its own `.bad` rule in `style.css`, but the two that keep other colours, the new box's refusal in its notice and the update question's answer in the warning's), a state or a field's hint (`state`: "waiting", a write under way, a failed load, a hint under a field) has neither; with `kept`, there while there is none, empty, so that its status stays in the accessibility tree and a screen reader is told of the next (a row that saves at once, `useSetRow`) | `res` (an `Outcome` or null), `cls`, `role` (`status`, a screen reader told of each; `alert`, at once: the sign-in's lines), `id` (a section's message line the page names, a field's message it describes), `kept` |
| `StateLine` | `badge.tsx` | a line that says a state or a field's hint, no result (AP UiCleanup, Block 7): a `Result` with neither × nor time, that stands until its text changes and is gone while there is none ("Restarting…", a read that failed with its button, the limit before a field, the rule under a new password); `ok` gives it green or red, left out it is neither (a fact or a hint: the class holds no `ok` and no `bad`), so that a line drawn by hand before keeps its class and its look | `text` (none hides it), `ok`, `cls`, `role`, `id`, `kept` (stays in its place, empty, as a line the page always has), `as` (`li`, `span`), what stands beside the text as children |
| `useError` | `badge.tsx` | the error line of a form or a dialog (AP UiCleanup, Block 6), the state a `ResultLine` draws: the error as the `Outcome` of an error, a new one at each error set, so that the same words said again are a new line that a × closed before does not hold shut, and none for an empty text, as a new try takes it away; drawn with `kept` where the line stands empty in its place until it is needed (the password's dialog, the second step's forms, the unlock dialog, My profile's factor), so that its alert stays in the accessibility tree, taking no room (the style gives the empty line no margin); `setError(text, field)` names the field the × gives the focus back to, since a wrong code empties it (and the user may empty a password's) and so turns the submit button, the control last used, off | gives `[error, setError(text, from)]`; `setError("")` for none |
| `outcomeOf` | `action.ts` | the outcome of a line drawn from a state object, a plan, a result or a stored failure, made again at each drawing: one `Outcome` for as long as the object stands, its text taken anew in the page's language, so that the × and the time kept with an outcome (`Result`) stay with the line drawn again, and a new object is a new line, which a closed one does not hold shut; one line to an object (the restore's refusal and its error, the start from a backup's refusal, a preview refused for now, the update question's refused answer, a restore's end on a Cube's backups) | the object, the `Outcome` made now |
| `Countdown`, `useHold` | `countdown.ts` | a time that runs only while what shows it can be seen and nobody holds it, a result line's and a message's (AP UiCleanup): counted each quarter second while one of the elements it watches is drawn, and the window shown; `useHold` holds it while the pointer or the focus is on an element, with `most` at most that long since either last moved (a message's 30 s; a result line's has none) | `ended`, then `start(ms)`, `restart(ms)`, `watch(el, view)`, `hold()`, `stop()`, `elapsed`; `clock`, `ref`, `there`, `most` |
| `autoMs`, `msOf`, `speedHost` | `time.ts` | how long reading a text takes, at the speed the user chose, at least 2 s and at most 15 s ([Toasts](use/web-basics.md#toasts)); a `timeout` as milliseconds, -1 the reading time; where the web page says the speed is read (`index.ts`) | `text`; `timeout`, `text`; `read` |
| `createToast`, `toastParts` | `toast.ts` | a message at the page's foot ([Toasts](use/web-basics.md#toasts); AP UiCleanup, D85-A), added, and its handle; `toastParts` is `MassimoParts.toast` (`create`, `clear(all)`, `hold()`, `inspect()`, what the column holds, `fractions`, the two fractions of D81-A that a test may set, and `durations`, the moves' times that the style sheet takes from the column's custom properties, the last four for the UI tests), which `showToast` and `clearToasts` of `components.js` call, on both pages | `text` (a string, or the parts of `tTags`), `title`, `kind`, `buttons` (`label`, `run`), `links` (`label`, `href`), `key`, `timeout` |
| `messages`, `leaving`, `addMessage`, `removeMessage`, `clearMessages`, `holdMessages`, `stashOne`, `pressHide`, `openPile`, `closePile`, `togglePile`, `clearKinds`, `pileOpen`, `inspect`, `plainText`, `stayHost`, `shownHost` | `toaststore.ts` | the messages as a signal, the oldest first, and the state, time plan, holds, guards, height limit and ladder of the column ([The column](use/web-basics.md#the-column)), apart from the handle, the geometry and the parts that draw them; `holdMessages` holds every time (the UI tests); `setHelp` holds them while the help is open, `messagesStay` and `shownPercent` read the two settings the help names; `stayHost` and `shownHost` register where "Messages stay until closed" and "Shown in full" are read | `message`, `key`, `timeout`, `from`; `entry`, `why`; `all`; `text`, `br` |
| `arrange`, `arrangeOpen`, `seating`, `fits`, `Direction` | `toastlayout.ts` | where each card of the column stands (y, height, side, place), and in the open pile its rank, the pile's seating and the shrink of the texts; the direction the column grows is one parameter, only the foot is built | `env`, `cards`, `pile` |
| `pointing`, `focusedNode`, `touching`, `touchMenu`, `startInput`, `byTab`, `inColumn`, `enteredFrom`, `holdFocus`, `drawing` | `toastinput.ts` | where the mouse is and when it last moved, the node with the focus, the fingers on the column, and whether a `contextmenu` is a long press by touch or pen; whether Tab is down, whether a node is in the column, and the element outside that had the focus before it entered; what settles the focus once the column is drawn again (a cell that moved gets it back, what is gone or hidden hands it to that element, else lets it go, "hide previews" pressed by the keyboard to the front card's bar first); `drawing` says the column is being drawn, which the keyboard's `focusout` listener leaves alone | `ev` |
| `mountGestures`, `swipeable`, `focusCard` | `toastgesture.ts` | the taps, clicks, keys and Tab of the column (opening and closing the open pile) and a card's swipe to the right | `root`; `el`, `entry` |
| `moreUp`, `moreDown`, `arrows`, `page`, `keepPlace`, `wheel`, `ghosted` | `toastscroll.ts` | the open column's scroll: where the arrows show, one page's move, the tapped card's kept place, the wheel and the bounce, a click where an arrow has just gone | `up`, `k`, `e` |
| `ClearBox`, `clearOpen`, `toggleClear`, `closeClear`, `defaults` | `toastclear.tsx` | Clear all's box and its state: the kinds checked by default (all but questions, unless only questions are there) | `present` |
| `HelpBox`, `helpOpen`, `helpButton`, `toggleHelp`, `closeHelp`, `HELP_ID` | `toasthelp.tsx` | the help of the messages: the box the bar's **?** opens and its state; it holds every time while open (`setHelp` of `toaststore.ts`), shuts with the bar, and gives the focus back to the **?** where it was in the box or nowhere; its numbers are the constants' and the settings' (`HOLD_MOST_MS`, `PRESS_MS`, `GUARD_MS`, `ROUND_MS`, `EDGES`, `shownPercent`, `messagesStay`) | `on` |
| `Tagged` | `toasttagged.tsx` | the parts of `tTags` drawn as elements (`<b>`, `<i>`, `<code>`, `<br>`, a copy pair for a code); a card's text and the help's | `parts` |
| `watchOver` | `toastover.ts` | keeps the column's element where it belongs among the boxes (outside `#page-root`, in the topmost modal dialog while one is open) and steps it aside for a question box | `box` |
| `CHARS_PER_SECOND`, `READING_LEAST_MS`, `READING_MOST_MS`, `FRACTIONS`, `DURATIONS`, `SHOWN_PERCENTS` and the named times and sizes of the column | `toastconst.ts` | the reading speeds and the bounds of the reading time; the times (5 s, 10 s, 15 s, 0.5 s, 1 s, 0.25 s) and sizes (`GAP`, `STEP`, `EDGES`, `HELP_ROOM`) of the column; `FRACTIONS`, which a test may set; the durations the style sheet shares | – |
| `TOAST_KINDS`, `kindOf`, `timesOut` | `toastkinds.ts` | the five kinds of message in their order; a name as a kind, info where none; whether a kind has a time | `kind` |
| `ToastCard` | `toastcard.tsx` | a message's card: when it came, its title, its text with its tags and copy icons, its buttons and links, × and the focus handed on as it goes, the time line along its foot | `entry`, `message`, `at` |
| `PileFront` | `pilefront.tsx` | a card's wrapper: the card, its bar and the frames of the hidden cards ([The column](use/web-basics.md#the-column)) | `behind`, `card`, `bar` |
| `PileFrames` | `pileframes.tsx` | the layer behind a front element and its two frames, a frame with a kind's left mark for each element hidden behind it (`.toast-shadow`, `.toast-strip`); `PileFront` and `SheetWait` draw it, and the layout (steps `--s1`, `--s2`, the layer's place) is the caller's CSS | `behind` |
| `SheetWait` | `sheetwait.tsx` | what the connect page's open sheet shows while others wait behind it (AP AppPages v2.2, Block 33): `PileFrames` for each that waits, two at most, behind the sheet's opaque card (`.sheet-card`, in the dialog's flow), so that only their 6 and 12 px steps show, above it and to its right, in 12 px of the dialog's own padding that the dialog takes as a sheet joins (12 px wider where its maximum width allows, else the text column is 12 px narrower); they pulse once as an ask joins the queue and not where less motion is asked for; and a line that says how many, a polite status that is in the tree while it is empty; the page's queue (`ui/src/connect/queue.ts`) gives the sheets' part (`sheets.tsx`), which draws it into each sheet, the id of the open sheet, the count and the number of asks that have joined; `sheets.tsx` makes the text (AP AppPages v2.2, Block 34) | `n`, `text`, `joined` |
| `ToastBar`, `words` | `toastbar.tsx` | the bar under the front card: the help **?**, the counts per kind, "send to the back" or Clear all, and the toggle | – |
| `ToastSign` | `toastsign.tsx` | the sign of a kind, drawn as elements | `kind` |
| `mountToasts` | `toasts.tsx` | the column of the cards, drawn into `#toasts` once, on both pages | – |
| `Problems` | `problems.tsx` | the problem list, entries under entries, an item with an action a button | `entries`, `label`, `ok` (the green check's label where nothing is wrong), `always` (the list there where nothing is wrong too; where `ok` is given, its summary the green check and `ok` a line of its list), `lead` (drawn first in the summary, a sign of the place's own state), `head` (drawn first in the list, items that act on the place or a row of its own state), `onClick`, `onOpen`, `onClose` (as `Dropdown`'s); an entry's `tail` is drawn after its name (a sign of its state where its icon says what it is) |
| `KindIcons`, `problemKinds`, `kindsLabel`, `entryItems` | `problems.tsx` | the kinds' icons of entries without the list; an entry's items, those of the entries under it too; the kinds themselves, to know whether there are any; the label naming the kinds among items in an order of kinds, "" for none | `entries`, `skip`; `entries`, `skip`; `items`, `kinds` |
| `OkPill` | `problems.tsx` | the green check in a list's place | `label` |
| `useHelp` | `help.tsx` | a setting's or a group's help as a pair, the button and its explanation of an id of their own (`help-<key>-…`), which a field's row, a switch and a group of My profile draw where each belongs | `help` (the key), `label` (the name the button is named after); gives `button`, `text` |
| `HelpButton`, `HelpText` | `help.tsx` | a setting's help (`helpParts`): the question mark that shows and hides its explanation (with `box`, a `HelpFloat` of the caller's `open`, `toggle` (given the click), `buttonRef`, `title`, `cls` and `inert`, it opens that box instead, as the messages' bar's **?** does: `aria-haspopup="dialog"`, `key` not read), `help.<key>` of the texts, shown by its key wherever it is drawn again, in the page's one set of keys shown, a host the web page registers (`helpHost` of `help.tsx`, with `helpOpen` of `app.js`), the parts drawn again by a signal of their own, so a key is drawn by one side only; `Field` and `Switch` draw both from their `help` | `help` (the key), `id` (the explanation's, which the button controls), `label` (the setting's name), `box`; `help`, `id` |
| `Field` | `field.tsx` | a label and its control, `.field` or `.field.wide` (`fieldRow`); with `limit`, what the field takes, said in amber just before the control while a value is refused, the box outlined in red and the limit its description (`TextField` and `NumberField` mark their input for it; a control of the caller's inside a `Field` with a limit has no marking of its own yet) | `label`, `group` (the control is a group of its own, which a label element cannot be for: the words take the id `<id>-label`, which names it), `id`, `wide`, `unit`, `hint`, `hintId` (the hint's id, which a `Select` names as its description), `help` (the key of the setting's help: its button after the label, its explanation under the control), `cls` (classes the row adds, a capability's `needs-…`), `labelCls` (the label's class, `action-title` for a row's title in bold: Maintenance's settings; `Select` passes it on), `limit` (`{ text, over, cls }`: the text, whether the value is refused, the line's class beside `field-limit`; in the unit's line where there is one, else on a line of its own above the box), `draft`, `show`, `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), the control as children |
| `TextField` | `field.tsx` | a row with a text input that shows a stored text, from its draft, or a free text (a name offered) by `value` and `set`, or, with neither, a field not controlled that its caller reads through `inputRef` (the sign-in card's, UiParts D210); with `row={false}` the input alone, standing in a tile's head (the log's search), as plain as written: `aria` its name for a screen reader, no name, `autocomplete` or `spellcheck` of its own | `label`, `id`, `name`, `draft` and `show`, or `value` and `set`, or `inputRef` alone; `wide` (on by default), `unit`, `hint`, `help`, `cls`, `limit`, `placeholder`, `type` (`password` too, by `value` and `set` or not controlled, never a draft; `search`), `words` (as `Field`'s), `autocomplete`, `inputMode` and `autocapitalize` (an address's: `url`, `none`), `inputCls` (the input's class, `mono` for a key), `maxLength`, `pattern`, `required`, `disabled`, `inputRef`, `row`, `aria`, `describedBy` (the ids of a note the caller draws under the row that describes the input: a target's field warned of) |
| `NameField`, `useLabels` | `names.tsx` | a name's text field (a `TextField` with its draft) with, under it, the globe button "Translations: n of m" and, while it is open, one row per language `labels.languages` lists (AP Apartments v1.4, Block 6, D20-A): the language's code before a text field, and where a label is stored a **Delete** button, which asks first, a warning `Question` under the button. The name input itself edits the stored name (`stored_name`); there is no row for the label of no language (`default`), which stays the API's. The globe is hidden while the list is empty, for a user without the target's label capability and for a target that has no labels (a room's virtual wall thermostat, the owner's role); the list is `me.label_languages` (`GET /api/v1/me`), so that a user who may rename but not read the settings has it. A target with `base` (a heating unit's names, AP HeatSource v1.3, D46-A) has no stored name of its own: its label `default` is the name edited (`labels.baseDraft`), read with no language listed too, written first by `save()`, an emptied one deleted. A target's labels are read by `GET …/labels` once, as its field is first drawn, so that n is known, and again after a write; a poll reads nothing. The rows' texts are a draft of their own, kept in the form with the name's (`useDraft`, `form.place("labels")`), and the form's own save writes the changed rows after the name, each a `PUT …/labels/{lang}` (`labels.save()`, whose text the form's result line says); a row emptied is refused in place (`names.rowEmpty`) and keeps Save off (`labels.invalid`), a label being removed by its delete button alone; a row with a change keeps the rows open. The list's narrowing deletes nothing: the labels of a language no longer listed stay stored and still resolve, and the field shows no row for them. `useLabels(form, target)` is called with the form, and with `{ path, cap, base }` for the target or `null`; its `changed`, `invalid` and `taker` go to the form's `track`, Save's `off` and `form.track`'s drafts. The rows are not a `Picker`: there is one per listed language, so no language is chosen | `labels` (from `useLabels`), `label`, `id`, `name`, `draft`, `help`, `cls`, `maxLength`, `required`, `placeholder`, `disabled`, `hint`, `limit` (as `TextField`'s) |
| `NumberField`, `numberNorm` | `field.tsx` | a number input that shows a stored number (`numberInput`), its draft the input's text, "" for none, or a free number (a time) by `value` and `set`; `min`, `max` and `step` are left out where there is none (the step then `any`); with `row={false}` the input alone, in a row of the caller's, which draws its notice (`Meanwhile`); how such a draft compares, as a number | `label`, `id`, `name`, `min`, `max`, `step`, `draft` and `show`, or `value` and `set`; `aria` (its name where no label names it), `disabled`, `inputMode` (the keyboard a phone offers: `numeric` for the reboot's delay), `inputRef`, `onChange` (told of the value as the field is left changed: My settings' poll, saved then), `row`, and a row's `wide`, `unit`, `hint`, `help`, `cls`, `limit`, `describedBy` (as `TextField`'s); `v` |
| `Select` | `field.tsx` | a row with a select, its options (`SelectOption`) each kept while it is the same; with `row={false}` the select alone, in a row of the caller's, which draws its notice, or standing in a tile's head (the log's choices) | `label`, `id`, `name`, `options` (`[value, label, disabled]` or `{ group, options }`), `value` and `onChange`, or `draft` and `show`; `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), `row`, `wide`, `unit`, `hint`, `hintId` (the hint's id, which the select names as its description: the update channel's note, which changes with the choice), `help`, `cls`, `disabled`, `before` (between the label with its help and the select: a drawing's preview), `after` (after the select in its row: the language's note of a machine translation); without a row `aria` (its name for a screen reader) and `selectCls` (its own class, `hidden` for a choice left out); `describedBy` (as `TextField`'s, beside the hint) |
| `RoomChoice`, `roomChosen`, `roomValid`, `NEW_ROOM` | `roomchoice.tsx` | the choice of the room a device goes into: a `Select` with a last entry **New room…** (`NEW_ROOM`, which no room's id is) that shows a `TextField` for the new room's name, at most `NAME_BYTES` bytes, the next control, the focus left on the select; `roomChosen` gives what `PUT …/devices/{rf}` takes, `room_id` or `room_name`, `roomValid` whether it can be sent | `label`, `id` (the field's with `-new`), `name`, `help`, `cls` (both rows'), `wide`, `rooms` (`[id, name]`, undefined while not read: nothing to choose), `draft` or `value` and `onChange`, `newName` (`value` and `set`, a draft fits) |
| `StepSelect`, `stepOf` | `steps.tsx` | a setting's row with its list of steps, saved at once (`useSetRow`; AP ServerLimits v1.1, D14-A): **Default** first, named with its value and sent as null, then the steps and a stored value that is none of them, named by one rule (`durationLabel`, `daysLabel`); the steps the server would refuse off, the default too, by `allowed`, read at each drawing, so that a closed list the arrow keys move skips them; the line under it, which the list names as its description; read-only where the setting's `fixed_by` names what decides it; disabled until the setting is read (`useSetRow`'s `unread`); the row's line, and its question where a choice asks first (the Limits card's rows, the Cube intervals); a choice as it is saved, a step, null for the default, NaN for no choice | `id` (the list's; its hint's with `-text`, its line's with `-msg`), `title`, `cls` (the row's), `setting` (as the API gives it, null before it is read), `read` (its values in the list's unit), `steps`, `kind` (`duration`, in seconds, or `days`), `zero` (the row's word for 0: Off, Forever), `allowed(n)`, `hint`, `save(n \| null)`, `line`, `failed`, `ask` (`{ held, when(n \| null), text(value), yes, kind }`); `choice` |
| `DateField` | `field.tsx` | a row with a date input (`type="date"`), its value the API's `YYYY-MM-DD`, "" for none, from a draft or free by `value` and `set`; `halfTyped` reads its `inputRef` for a date half typed | `label`, `id`, `draft` and `show`, or `value` and `set`; `disabled`, `inputRef`, and a row's `wide`, `hint`, `cls`, `limit`, `describedBy` |
| `DateTime` | `field.tsx` | a date and time field (`datetime-local`), its value as the input takes it; with a limit, the limit's line before it and the field marked while the value is refused, as a number field's | `value`, `set`, `id`, `cls`, `step`, `required`, `disabled`, `inputRef`, `limit` (needs `id`) |
| `localOf`, `isoOf` | `time.ts` | a `DateTime`'s value and the API's time as each other, for a field that shows a stored end and sends it (a user's end); the draft compares the field's minute, all it holds | `iso`; `local` |
| `fmtLocal` | `time.ts` | a stay's local date-time (`YYYY-MM-DDTHH:MM`, in its apartment's zone) as date and time in the page's language, the hour of 24, the digits as given and shifted by no zone (My stays, the home screen's next stay) | `local` |
| `fmtWhen` | `time.ts` | an API time as date and time in the page's language, the hour of 24 (a backup's time, a device's in Notifications, a message's) | `iso` |
| `fmtShortTime` | `time.ts` | an instant (ms) as day, month and time in the page's language, the hour of 24 (a badge's "since", a time in a notice); the plain scripts call `MassimoParts.fmtShortTime` | `ms` |
| `minuteNow`, `windowNow`, `clockTick`, `holdClock` | `clock.ts` | the page's clock as signals, raised by its timer: the minute an age follows and an open window's next time; it touches no global of the web page, so the connect page's bundle can take it (`data.ts` is the web page's) | — |
| `durationLabel`, `daysLabel`, `parseGoDuration`, `apiDurationLabel` | `duration.ts` | how long a setting lasts, as a list of steps names it, by one rule in the page's short units (`fmtUnit`; AP ServerLimits v1.1, D13-A): seconds under a minute, minutes under an hour, hours up to and including 48 hours, days up to 366 days, years beyond, a value not whole in its unit with the units below it ("1 hr, 30 min", "2 days, 2 hr"); a count of days in days up to 366, then in years; 0 the row's word; a duration as the API writes it ("1h30m") in seconds, NaN for none, and named by the same rule, a text that is none as it is (`MassimoParts.apiDuration`, a refusal's durations in `refusalText` of `app.js`) | `sec`, `zero`; `days`, `zero`; `text`; `text` |
| `Switch` | `field.tsx` | a checkbox drawn as a switch (`switchEl`), in its own row with its help where asked (`fieldRow` without a label) | `name`, `label`, `checked` and `onChange`, or `draft` and `show`; `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), `row`, `help`, `rowCls` (classes its own row adds, a capability's `needs-…`), `cls` (the switch's classes), `id`, `disabled`, `title`, `aria` (its name where `label` is empty, which draws no text: My settings' "only on this device"), `data` (the checkbox's `data-` attributes), `badge` (inside the switch after its label, a capability's state), `inputRef` (the checkbox's, which a question's `useSetRow` gives the focus back to), children after the switch |
| `Choices` | `choices.tsx` | a choice of several among a list: a group of switches under its heading, All and None as buttons where asked (the configuration's Copy tab), under a legend (an integration's maximum) or without a heading (a role's capabilities, Capabilities for every role), or of checkboxes, All a checkbox first (`look` `check`, a Cube's panel); an option locked shows whether it is chosen and is off (the owner's set, a capability while its request runs), an option held shows chosen and is off whatever is chosen, its why in a badge, and All chooses it not (a capability another chosen one includes) | `title`, `legend` (a fieldset under it), `label` (the group's name for a screen reader), `id`, `cls` (a class the group adds, `cap-grid`, `integration-caps`), `options` (`[value, label, disabled, { title, badge, lock, held }]`, the last for switches alone, `held` the why), `chosen`, `set(chosen)`, `all` (`{ all, none }`, their labels, `none` left out for All alone), `empty` (said where there is no option), `look` (`switch`, the default, or `check`) |
| `ChoiceGroup` | `choices.tsx` | the frame of a choice of several drawn as switches, which `Choices` is drawn with and a region uses where each switch is a part of its own (Capabilities for every role, each switch saved at once) | `id`, `cls`, `label` (the group's name for a screen reader), `legend` (a fieldset under it), `head`, the switches as children |
| `Tabs` | `tabs.tsx` | a row of tabs: a tab list of buttons, each with its key in `data-tab`, the one shown active and selected, a `mark` drawn inside it after its label (the connect page's "changed here" disk and Login's dot), its `id` and the `aria-controls` of the panel it controls, and what follows the list (a close button); a tab marked `off` is unavailable, greyed with `aria-disabled`, and a click, a tap, Enter or Space on it picks nothing and shows `why` in a tip under it (`useTipOn`; a room's configuration without an RT or WT) | `cls` (the row's class), `listCls`, `label` (the list's name), `tabs` (`{ key, label, cls, off, id, controls, mark }`), `current`, `onPick(key)`, `why`, `tabCls` (the button's class, `tab` where not given; the connect page's `page-link server-tab`), `currentCls` (the shown one's, `active`; `current` there), `labelCls` (wraps each label in a span of that class: `page-link-label`), children after the list |
| `Stepper` | `field.tsx` | a number field between − and +, the step within its range; its buttons are named for a temperature, half a degree less and more, and the first user of another unit adds their names | `value`, `set`, `min`, `max`, `step`, `id` and `cls` of the field, `hidden` (the whole kept in its place unseen), `disabled` (the field and its buttons off, the field no part of its form's check: one hidden with a value off its step), children after the + (a unit) |
| `useDraft`, `Meanwhile` | `field.tsx` | a field that shows stored data keeps a draft: untouched it follows, changed it says "changed meanwhile" with Take theirs (D59-A); with a place, a form's (`useForm`), the draft is kept there | `stored`, `norm`, `place`; gives `value`, `stored`, `set`, `changed`, `meanwhile`, `take`; `draft`, `show` |
| `SaveButton` | `field.tsx` | a form's Save by its state, as `FormFooter` draws it, for a Save that stands elsewhere (the scheme editor's Save as, inline with the name) | `label`, `look`, `busy`, `off`, `type` (submit unless given), `onClick`, `buttonRef` (where a question floats from the button) |
| `FormFooter` | `field.tsx` | a form's row of actions (the plain `formFooter` is gone with its last user, the connect page's Connection form); with `look`, Save shows the form's state | `submit`, `busy`, `off`, `cancel` (its button of the class `form-cancel`, as the plain footer's), `cancelOff` (Cancel off, as `off` turns the submit button: Connection's, while the form holds what is kept), `cancelLabel`, `reset` (Reset, of the class `form-reset`, one fixed class per footer button as Cancel's `form-cancel`, off while clean), `look` (a `FormLook` of `useForm`), `held` (Reset, Cancel and Save off while what a question of the form asked is being sent), `submitRef` (the submit button, for a question that floats from it), `extra`, `after` (after the submit button: My profile's ⓘ) |
| `useForm` | `forms.ts` | a settings form that keeps its changes until they are saved or reset, kept by a key the region chooses beyond the part, and its state: clean, changed, unsaved (the focus left it, it was taken away, or a minute passed since the last change), saving, failed, saved | `key`, `name` (a text key and its arguments, naming it in the problem list), `open` (shows it and calls `focusForm`); gives `look`, `props` (the form element's), `place(field)` (for `useDraft`; its `known()` the stored value its draft holds, undefined before it has one), `track(changed, drafts)` (after the fields, at each drawing), `save(fn)`, `reset()` |
| `hasChanges` | `forms.ts` | whether a form, or one under it, has changes not saved: changed, saving, unsaved or failed (a row shown while it holds such a form, otherwise for expert mode alone) | `key` |
| `isSaving` | `forms.ts` | whether a form's save is under way, for what stands beside the form: its box is then not closed, nor another opened beside it (a key's and an identity's Change…) | the form's key |
| `unsavedItems`, `focusForm`, `forgetForms` | `forms.ts` | the unsaved and the failed forms as items of `Problems`, the disk naming the form, a click opening it (the registry they come from, a signal inside `forms.ts`, holds the forms merely changed too, for the question on leaving the page); the focus put into a form once it is shown; a form's drafts forgotten, what it belongs to gone, or all at a sign-out (`MassimoParts.signedOut`, `logout` of `login.js`) | `key` (that form's and those under it, `key:…`); `key`; `key` ("" for all) |
| `unsavedTone` | `forms.ts` | the worse state of the unsaved and the failed forms under keys, as their disks show it: `bad` after a failed save, else `warn`, else ""; a section's pill and ☰'s mark | `keys` |
| `changedItems`, `leaveForms` | `forms.ts` | every form with changes not saved, the merely changed and the saving ones too, as `unsavedItems` draws them: what leaving the page drops; every changed form counted as left, unsaved, at an attempt to leave the page | – |
| `FormsDialog` | `dialog.tsx` | a modal `<dialog>` that lists forms with changes, each a button that closes it and opens its form, with a button that stays (Escape too, and any close without a button of its own) and one that goes on, of the classes `dialog-stay` and `dialog-go` in every use; the focus on the one that stays, given back where it was when it closes | `shown`, `title`, `text`, `forms` (items, as `changedItems` gives them), `stay` (its label), `onStay`, `go` (`{ label, onGo }`, none without) |
| `ConfirmBox`, `Kind`, `ButtonType`, `ButtonColour`, `Answer` | `question.tsx` | the box of a confirmation, a `Float` under a button, shown while it is drawn (AP Dropdowns v1.2, Block 4; the example below the table): the mark of its `kind` (none for `normal`, an amber triangle for `warning`, a red cross for `error`), the text, the children, then the `answers` in the box's foot, in their order, the escape button first (the type requires it, as nothing else would close the box). Each answer has a `type`: `default`, which gets the focus as the box comes, so that Enter presses it, unless the focus is by then on something other than the button, what is in the box or what had it as the question was asked (`from`), so that a question that comes late takes it from no field the user has gone to; `escape`, which Escape, a click outside and a change of page press (`press(false)`, the focus left where it went); or `normal`, where none is given. And a `colour`: `normal` (white), `warning` (amber) or `default` (the accent); where none is given, white, but for the default answer, amber on a warning and the accent otherwise. Neither a held-down Enter nor the second click of a double click presses an answer. A `warning` and an `error` are named for a screen reader with their kind first, "Warning:" or "Error:" (`question.kindWarning`, `question.kindError`), from an element that is not drawn and stands after the text, which the box's `aria-labelledby` names before the text's own element; a `normal` one is named by its text. `Question` is the box with Cancel and Yes; a box with other answers draws this one (the password that could not be checked) | `button` (a ref), `from` (an element), `align` (`Float`'s), `kind`, `text`, `answers`, `held` (a sign-out alone closes it), `stay` (the focus stays where it was), `focusNo` (the escape answer has the focus as the box comes, in the default one's place; D14-A), `step`, `boxRef`, `cls`, `textCls`, the children; an `Answer`: `label`, `cls` (names it, one of its own in the box), `type`, `colour`, `press(clicked)`, `off`, `busy` (where not off too, it keeps the focus and a press does nothing), `described` (by the box's text) |
| `Question` | `question.tsx` | the question before an action, a `ConfirmBox` under the button that asked, which stays where it is (AP Dropdowns v1.0, Block 3, D3-C; [Questions before an action](use/web-basics.md#questions-before-an-action)): the text, then the children where given, then Cancel, the escape button, white, and Yes, the default button, amber on a warning and the accent otherwise. The caller draws it beside its button while it asks: `{ask.asking && <Question ask={ask} kind="warning" text={…} yes={…} onYes={…} />}`. Yes (`.confirm-yes`) gets the focus as it comes (by `ConfirmBox`'s rule), so that Enter presses it; Cancel (`.confirm-no`) is also what Escape, a click outside, a change of page, a sign-out and another box opening do, and what the app's Back does (the box closes, the panel under it staying; D3-A). `no` labels that button where "Cancel" is not the word ("Stay", D4-A); `focusNo` gives it the focus as the box comes, in Yes's place, for a question whose Yes is not to be pressed by an Enter (D14-A). `onYes` returns the request's promise and takes the question back (`ask.done`) once answered; meanwhile both answers are off, a sign-out alone closes the box, and the caller keeps the other buttons of its form off by `ask.sending.busy`. With `stay` the focus stays where it was: on a list whose choice the question follows as the arrow keys move through it (the Limits card's log), Cancel and Yes reached by Tab. `step` names the question where one box asks more than one in turn (a repair's warning, then its confirmation): the focus goes to Yes at each. The children are content between the text and the answers, such as a read-only list of what the action would end | `ask` (what `useAsk` gives), `kind` (`"normal"` where not given, `"warning"`, `"error"`), `align` (`Float`'s), `text`, `yes`, `no` (the escape button's label, Cancel where not given), `focusNo`, `onYes`, `stay`, `off` (Yes off while what it waits for runs: the row's own save), `step`, `cls` (added to `float confirm-box`), the children |
| `useAsk` | `question.tsx` | the state of a button that asks before it acts (`Question`): `ask` shows the question, keeping in `from` what has the focus then, `done` takes it back, the focus on the button (`ref`) in the drawing's own turn (a layout effect), or with `done(false)` left where it is; `sending` is the request Yes sends (`useBusy`); with `held`, whether it asks is a store's live state, which the store takes back where what it asked about changed and at a sign-out (a part drawn once for the page's life: Software update, Maintenance); a question the store takes back while the focus is in its box (`box`) gives it back to the button, or to the row where the button cannot take it, in the same turn | `held` (`{ asking }`); gives `asking`, `ask`, `done`, `sending`, `ref`, `row` (the row of the caller's, which holds the focus with `tabindex` -1 until it leaves, where the button cannot), `box`, `from` |
| `useAskWhat` | `question.tsx` | the one question a part with several actions asks (AP Dropdowns v1.3, Block 13): a `useAsk` and what it asks, `asks(which)` setting what and asking in one step, so that a Yes acts on what the question named, never on a toggle read when it is pressed, and a choice made while a question is shown replaces it; what is kept in state, so that it draws again (a ref would not); adopted by a role's panel, a user's panel and a Cube's menu (`useCubeAsk`) | `first` (what the question is of before one is asked); gives `ask` (a `useAsk`), `what`, `asks(which)` |
| `useBusy`, `busyProps` | `question.tsx` | a button's request under way: busy, off, `aria-busy` (`whileBusy`, `setBusy`); with an epoch, a request belongs to the epoch it ran in, the button ready again in a later one (the sign-in card's opening) | `useBusy(epoch)`, `run(fn)`; `busyProps(cls, busy, off)` |
| `useSetAtOnce` | `question.tsx` | a setting saved at once, a switch without a Save: the user's choice shown while its request runs, the control on so that the focus stays on it, a change meanwhile sending nothing and drawn back, then what is stored, the old value where it was refused (a capability for every role, an integration's Enabled and its heating units' switch; for one read after it is drawn, `useSetOnceRead`) | `stored`; gives `value`, `busy`, `set(v, fn)` |
| `useSetOnceRead` | `question.tsx` | `useSetAtOnce` for a setting whose stored value is read after its control is drawn: unread until a read has given it, the control disabled meanwhile (the password sign-in, the password fields' eye, whether integrations may ask; through `useSetRow`, the announcement, and through `StepSelect` the Cube intervals and the Limits card's rows) | `stored` (null until read), `blank` (what the control shows meanwhile); gives what `useSetAtOnce` gives and `unread` |
| `useSetRow`, `RowLine`, `RowAsk` | `question.tsx` | a row whose control saves its choice at once (`useSetAtOnce`; AP ServerLimits v1.1, D18-A), giving each place of the row what it draws: the control its value, change and ref; the line, "Saved: {value}." with the choice as `named` names it, or `failed`'s text of the error, each with its × and, the success, its time (`ResultLine`), each try starting with the line empty; with `ask`, a `Question`'s properties while a choice asks first, under the control, which keeps the focus; Cancel, Escape or a click outside leaves the value as it was; the line kept by the row's store (`RowLine`), which says there too that a read failed and takes it back as its page is shown again and at a sign-out; until a read has given the stored value, `blank` shown and the control disabled (`useSetOnceRead`'s `unread`) (a `StepSelect`, the announcement on the LAN) | `stored` (null until read), `save(v)` (fails with the error), `{ blank, line, named, failed, ask }`; gives `value`, `change`, `ref`, `row`, `line`, `question`, `unread`; `get()`, `set(res)`; `held`, `when(v)`, `text(v)`, `yes`, `kind` (`Question`'s) |
| `BusyButton` | `question.tsx` | a button that sends a request and turns until its answer (`useBusy`, `busyProps`), a click meanwhile sending nothing | `id`, `cls`, `label`, `run`, `aria` (its name where the text is not enough), `off` (kept off: a request that may not be sent now), `data` (its `data-` attributes: a Link button's provider), `epoch` (`useBusy`'s: the sign-in card's opening) |
| `PageModal` | `dialog.tsx` | `Modal`'s twin for a form a password manager fills (the password asked again), modal in look and behaviour but not in the browser's top layer, which would hide and block the icon and the entries its extension adds to the body: a `<dialog>` opened with `show()` (`dialog.page-modal`, fixed in the middle of the window, scrolling inside where it is taller, z-index 1001), a backdrop element under it (`.page-backdrop`, the dim of `dialog::backdrop`, z-index 1000, which a click leaves alone and which takes no focus), the page's own content (`#page-root`, never the body) inert while it shows, `role="dialog"` and `aria-modal`; what `Modal` does it does: on the stack of Back (`joinDialog`), the focus on `focusRef`'s element and given back to where it was, `held` (Escape and Back leave it open), `onClose` once, a late close event unheard; Escape is heard on the page (a `show()` dialog gets no `cancel` event for it), from the box or from no field at all, never from a node an extension added to the body, for the topmost box alone (`onTopPopup`, and none while a modal dialog of the top layer is open over it), and every Escape so answered is kept from being a close request too; the browser's own close requests, the Back of a phone's browser among them, it takes by `closedby="closerequest"`, as `cancel` and `close`; a click on the backdrop is one on the box for the boxes under it (`joinDialog`'s `backdrop`); where a modal dialog of the top layer is open already, or the page has no `#page-root` or the browser no `inert`, it is opened as `Modal` is, in the top layer | as `Modal` |
| `Modal` | `dialog.tsx` | a modal `<dialog>` whose content is its caller's, open while `shown` and on `popup.ts`'s stack then (`joinDialog`), so that the app's Back closes it as Escape does, a `held` one staying, the focus on `focusRef`'s element as it opens, else where the browser puts it, given back where it was when it closes; a close of the browser's, Escape among it, runs `onClose`, and while `held` (a request under way) Escape leaves it open and a close all the same opens it again (a server backup's restore) | `shown`, `title` (its heading, which names it), `cls`, `held`, `focusRef`, `onClose` |
| `usePageHold` | `pagehold.ts` | the page behind a dialog held still while it is shown: a wheel, a finger or a key scrolls the dialog, where it has more than it shows, or nothing; the scroll bar's room is kept. `Modal`, `PageModal`, `FormsDialog` and the sheets of the apps' connect page (`connect/sheets.tsx`) ask for it; a dialog of another make has to as well | `shown` |
| `askPassword`, `closeAsk` | `passwordask.tsx` | the password asked again (AP KeyLife v1.3, Block 9): for a refusal `403 password_needed` that `api()` and `apiRaw()` of `app.js` meet, a `PageModal` (`dialog.password-ask`) drawn into `#password-ask` at the first ask, by the refusal's `way`, the bodies of `password`, `provider` and `none` leading with one line of their own, `p.password-ask-lead`, "This change requires your authorization." (`passwordAsk.lead`), outside the `p.password-ask-text` under it, which holds its one key's text alone, and the bodies of `first` and `code` and the second step's form drawing none (AP Dropdowns v1.4, Block 16): `password`, the user's password (`PasswordField`), a wrong one said in the dialog (`login.wrong`; with the password sign-in off, `passwordAsk.wrongOrOld`, that one of the old kind is changed in My profile first), kept in the field, masked by the submit's capture listener and selected (a wrong password, or the one whose code's step ended; AP AppPages v1.4, Block 16), whose proof (`signIn` with the purpose proof) sends the change once more with `X-Massimo-Password-Proof`; `first`, the server's first password (`NewPassword` with its suggestion), set by `PUT …/me/profile` (`index.ts`) and then proved, a failed sign-in after a set password tried again alone; `provider`, a sign-in through each provider the user has an account at, which leaves the page and comes back signed in anew, the change to be made again, in the app the line to sign out and in again; `none`, who can give the user a password, a manager or `massimo user passwd` on the box; the focus on the field of `password`, `first` and `code` as the box is drawn (a layout effect, not a frame later); Cancel, Escape and a sign-out (`closeAsk`, `MassimoParts.signedOut`) answer none, and the change fails with the refusal's text; one ask at a time, a second waiting for the first; what it asks of its page goes through a host (`host.ts`, "How the page is built"); `MassimoParts.askPassword`, on the web page and, with the page's own host, on the apps' connect page | `params` (`{ user, way }`), `host` (the connect page's) |
| `askCode` | `passwordask.tsx` | the code of a second factor asked in the same dialog (`dialog.password-ask`, AP SecondFactor v1.4, Block 6), for a sign-in with no place of its own for it, the current password of one's own change (`currentPassword` of `login.js`): `MassimoParts.askCode`, answering what the code gave, null for Cancel, Escape and a sign-out | `step` (the pending step) |
| `SignInForm` | `signinform.tsx` | the password way's form of the sign-in card (AP AppPages v2.2, Block 31): `form#login-form` with the name and the password with its eye, the line that says how it went, a state or what went wrong, and Sign in, its ids `login-user`, `login-password` and `login-error`; fields not controlled, read at the submit (the name trimmed), a submit while busy or off doing nothing, as last drawn, the caller's `useBusy` stopping a second one in the same task; the buttons given in its slots are `type="button"`; it knows nothing of sessions and reaches no state of its page: its caller empties the fields through the refs it holds and gives the focus | `hidden`, `busy`, `off`, `said`, `reset` (hides the eye), `userRef`, `passRef`, `onSubmit(user, password)`; `lead`, `cancel`, `after`, the children |
| `StepForm`, `codeWait`, `stepTitle` | `second.tsx` | the steps of a sign-in (AP SecondFactor v1.14, Blocks 6 and 18): `codeWait` makes the wait for a pending step, which follows the server from step to step and settles once, passed with the server's last answer, ended with why (too many wrong codes, too late) or left (Back, Cancel, the card or dialog closed), a session that comes after it, or one held while codes show, ended at the server; `StepForm` is the form of the step: the factor's code or a recovery code in one field (`autocomplete="one-time-code"`), the one-time code after a reset, a new password or one-time codes, or the setup of a factor, now or later, with the reset that led there; then the recovery codes and the new one-time code until each is kept; the sign-in card's (`signin/`) and the password dialog's; `stepTitle` is the title a step has of its own | `wait`, `id` (the first field's), `submit`, `cancel` (the buttons' labels), `onCancel`; `step` |
| `Secret`, `RecoveryCodes`, `Enrol` | `factor.tsx` | a new secret of a second factor, as a QR code, as text that copies and as an `otpauth` link; the recovery codes, shown once, with Copy and I have kept them; and `Enrol`, the secret with the field for its first code and the choice to end the other sessions and keys (My profile's `Factor`, `StepForm`'s setup, the unlock dialog) | `secret`, `id`, `top` (the line above, for the focus); `codes`, `endFailed`, `done`; `id`, `secret`, `send`, `onCancel` |
| `NewCode` | `setupcode.tsx` | a one-time code shown the one time the server gives it, with the time it ends, Copy and I have kept it | `code`, `until`, `text` (whose it is, in place of the line for one's own), `done`, `quiet` (takes no focus) |
| `useAffected` | `affected.tsx` | a change that makes users need a second factor: `send` sends it, asks what the server asks first, in the sign-in region's dialog for oneself (`dialogs`) and in a `Question` naming the others, and fails it as `Cancelled` (`action.ts`), which says nothing, where either is called off; `question` is drawn beside the control | `from` (the element the question floats from) |
| `startedAt`, `followStart`, `serverBack` | `restart.ts` | the page following the server through a restart (Maintenance's Restart the server, a server backup's restore): the server's start from `/healthz`, which needs no sign-in, read before the request; then read every 2 s until it is another, when `back` runs and the data are read and the stream opened again (`serverBack`), or after `until` `lost`; a sign-out ends it, and so does the function it returns | –; `before`, `until`, `back(now)`, `lost`; – |
| `burstReader` | `burst.ts` | one read for a burst of the stream's events: a read in flight and at most one more after it, which reads what the events meanwhile asked for, none asked for in the session before (the parts that follow the server while shown) | `read(what)`, the reads by name; gives `ask(...what)` |
| `sharedReader` | `burst.ts` | one read where several loads ask for the same: a load that reads only what the page does not hold takes the read under way instead of asking again, never one of the session before, whichever of their requests is answered first; a showing or a change reads anew, and after a write `forget` leaves no read under way to be taken (the roles, for the roles card and the user list's role choice; a Cube's backups and its devices; the kinds of server backup target; the plain scripts', as `MassimoParts.sharedReader`: a device's detail, a Cube's daylight-saving rules and the sign-in providers) | `read(key)`, which reads and keeps what it read, or answers it; gives `fresh(key)`, `take(key)`, `forget()` |
| `session`, `stillSession`, `newSession` | `session.ts` | the session's number, raised by `MassimoParts.signedOut` before anything is forgotten: a store takes it before an await and drops the answer, its message and its next timer where it changed; `actionRunner`'s `bound` does so for a runner, and a plain load takes it as `MassimoParts.session()` | –; `n`; – |
| `me`, `own` | `me.ts` | who the page is signed in as, `state.me` underneath (`shared/data.ts`), which `applyCaps` of `login.js` writes at every read of it, null from a sign-out on; the token it is signed in with, by which a user's sessions say "this device" and "its key" | — |
| `can`, `isMe`, `canManageUsersOf`, `systemOf`, `settingsPageOf`, `profileOf` | `me.ts` | what who is in may do, the rules of `login.js` (`hasCap`, `isSelf`, `canManageUsers`, `hasSystem`, `hasSettingsPage`) line for line, and whether My profile is there for them (a user alone), nobody known answering as `hasCap` does: a drawing that asks follows who is in, a handler asks at that moment | `c` or `name`, and `m` (who is in by default) |
| `ownerOf` | `me.ts` | whether who is in passes a route of the owner's alone (`capOwner` of `auth.go`): everyone outside users mode, else a user of the role owner not through an integration's key; the server backups' keys | `m` (who is in by default) |
| `keptOpen`, `askOwner`, `takeAsker` | `owner.ts` | the ways to the first owner: whether the server is kept open, from who is in, for every place that asks; askOwner opens the sign-in card with the first owner's form and keeps the control that asked, which the card gives the focus back to (the banner, ☰, Users) | `m`, `from` |
| `firstOwnerOf` | `me.ts` | whether the first owner can be created from here: an open server, which has a store, where who is in says `setup`; the sign-in card asks for the owner by it where the server is not kept open | `m` |
| `whoOf`, `Who` | `me.ts` | who is in in the page's words, for the personal page's row, ☰'s Sign out and Personal settings' tooltip and the question before a sign-out alike: the row's line, Sign out or Forget key (none on an open server) with its icon, whether it only forgets a key (`keyOnly`, which ☰ asks before), the name for the tooltip, and whether My profile is there | `me` |
| `cardBadges`, `badgesOf`, `BadgeSpec` | `card.ts` | what a section card's head shows at a glance, also while it is folded: a region gives a card's badges by its id from its drawing's effect, `[]` for none, and the page's chrome draws them (`ui/src/chrome/Cards.tsx`) | `id`, `list` of `{ text, kind }` |
| `cardMenu`, `cardMenuOf`, `CardItem`, `CardMenu`, `cardMenuButton`, `unfoldCard` | `card.ts` | the menu **⋯** of a section card's head (AP Dropdowns v1.4, Block 18), in the head's `span.section-menu`, right of the ?, as the head's right-most item: a region gives the items by the card's id from a layout effect of its drawing, as it gives its badges, `[]` for none, which leaves the head without ⋯; the chrome draws a `Dots` of `MenuItem`s into the place (`ui/src/chrome/Cards.tsx`, named by `card.menuLabel`, "Actions of {title}"); the items' texts and ids make the menu, so that a drawing of the same items changes nothing in the page, and each item calls the action the region gave last; `busy` turns ⋯ while a request sent from an item runs (Look again); `cardMenuButton` is the ⋯ of a card, where the focus goes back as a form that an item opened closes, `unfoldCard` opens a card as its fold does, without the scroll and the focus of `showCard`; the signal reads no global of the web page | `id`, `items` of `{ id, label, run }` (the id is the item's button's: `user-add`, `role-add`, `provider-add`, `integrations-look`), `busy` |
| `showCard`, `wireCards`, `keepInView` | `card.ts` | a section card brought into view, unfolded, the focus on its heading's button, kept there for two seconds where its page has just been opened (`instant`); the cards' folds wired once, each kept in this browser (`massimo.fold.<card id>`), set on the skeleton at once; an element kept in view while the page's content changes size, for `ms` or until the user scrolls, a card at the top, a row in the middle (`block` `"center"`: My profile's marked key), keeping another ending the last | `id`, `instant`; `el`, `ms`, `block` |
| `onFold` | `card.ts` | something a region has run each time its card is folded, by its button or as the page loads it folded: a key made's secret part taken away (Server backups) | `id`, `fn` |
| `Brand`, `BrandName` | `brand.tsx` | Massimo's logo and small mark from the sprite (`brandMarks` of `components.js`, which draws them over the skeleton's `data-brand`), of which the place's style shows one, hidden from screen readers: ☰'s first row; `BrandName`, the big name under the logo, the first owner's form and the sign-in's card | |
| `page`, `isShown`, `showView`, `onView`, `mayShow`, `setAddress`, `definePages`, `pagesPart` | `pages.ts` | the page of the main area shown, a signal: a drawing that reads `page.value` follows it, `isShown` asks at that moment and follows nothing (a handler, a reader, a timer), so that no request is sent again at a change of page; showing a page puts it into the address, as a new entry of the history or in place of the current one, and brings each page back at the scroll it was left at; `onView` runs at each showing, on the `viewshown` event, told the page it was shown in place of, null where it was shown already (Rooms' poll, `homeShown` of `app.js`); `mayShow` says who may open which, reading who is in; a page with an address of its own (the log's, `ui/src/log/index.tsx`) hands it over with `ownAddress`, a card's region what the card's address holds after its `?` with `readCardAddress` (My profile's key to mark), told of every address read, null for another, before the page is shown; the page's chrome hands over the pages at the start (`definePages`, `chrome/pages.ts`), the log puts its choices into the address in place (`setAddress`), and the plain code calls these as `MassimoParts.pages` (`pagesPart`) | `view`, `address`, `card`; `view`, `fn(left)`; `card`, `read(q)` |
| `userPath`, `accountPath`, `Run`, `loadTokens`, `revokeToken`, `revokeOwn`, `createKey`, `setTokenLife`, `rekeyToken`, `loadIdentities`, `addIdentity`, `changeIdentity`, `removeIdentity` | `account.ts` | what a user's sessions, keys and identities read and send (`…/tokens`, `…/identities`), for System settings → Users and My profile alike, by `accountPath`: for the signed-in user's own name (compared in lower case, as the server's `selfOf` does) under `/api/v1/me/profile` (AP Apartments v1.5, Block 10, part 10c), for another's name under `/api/v1/users/{name}` (`userPath`, which the removal of a user keeps for its own name too); where the page has no user, nothing is its own; a change through the caller's runner (`Run`), which reloads what it shows and says how it went in its own line, a text or one made from the answer once it came (a revoke's, which names the keys that went with it, `heirs`); a key made, or a key's new secret (`rekeyToken`, AP KeyLife, Block 5), handed to the caller alone before it reads again; Revoke of the token in use signs out | `name`, `rest`; `run`, `name`, and what each sends |
| `Tokens` | `tokens.tsx` | a user's sessions and keys (a user's panel, My profile) under the title **Sessions and keys** (a `GroupTitle`), the fold **New API key** first, closed (a `Foldable` of the class `key-new`, AP Dropdowns v1.3, Block 9; none where `listOnly`), then a row each with a line after it, read top down (AP Dropdowns v1.2, Block 5): the kind, the id and the tag with the row's menu ⋯ (`Dots`) at the right end of that line, the name, the details (from key, made by, ends, only from, bound to a phone, from the settings file) and "last used"; ⋯ holds Change…, New secret and Revoke, each only where offered, and a row that offers none, the settings file's key's, has no ⋯; Revoke asks first, under ⋯ (AP Dropdowns v1.0, N1): that the key is refused from then on, or whoever uses the session signed out, how many keys it made end with it, and of this device, its key or this device's key that revoking signs out here; a key made by a key naming its maker (`made_by`) by the list's label, else its id, the settings file's key (`from_settings`) saying so among its details, "this device" and "its key" by `own`, in the app "this device's key" by the app's status (`app.ts`), Create key, in the fold, which closes it again once a key is made and gives the focus to the box's `Copy` as the key shows (a refusal leaves the fold open with what was typed), and the key just made, shown once by the read that follows, or at once where the caller's reload failed and none does, and kept in the part's own state alone, in a box above the fold and outside it, a `Copy` of it with its icon, keyed by the key, both named Copy the key, not by the key (AP KeyLife, D1-A); what a key's details say of its life under the idle limit and of its end date (`keyLife`: ends …, ends … unless used where that comes first, kept while unused, or the badge Ended and unused since … or ended …) and, where `keeps` or `ends`, a key's Change… (`KeyChange`, a settings form in a `Float` under ⋯: where `keeps` the switch Keep while unused, where `ends` the field Ends with No end, each with its draft, Save off until one is changed and sending what changed, Cancel, which drops what was typed, the focus on the form's first field as it opens and back on ⋯ after Cancel or a save; while the save is sent ⋯ turns, Change… leaves the box open and New secret and Revoke are off; a tap outside, Escape or a change of page closes it and keeps what was typed (AP Dropdowns v1.0, D7-C), the form kept by the key under `forms.under`, so that the unsaved dialog lists it and opens it through `forms.show`, and forgotten once the list read again lacks its key) on any API key but the settings file's, the page's own key among them, the password asked by `api()` where the server asks (`passwordask.tsx`; AP KeyLife v1.3, D39-A), an integration's key's with the end alone, where `manages` is not set no No end on a key with an end date and no date after it (`max`, AP KeyLife, D10-A); and Create key's switch Keep while unused and field Ends, the part's own state (AP KeyLife, Blocks 3 and 4); a date half typed in either Ends (`halfTyped`, the input's `badInput`: its value reads as empty) sends nothing, `say` telling why and the focus back in it, Change…'s form checking it itself (`noValidate`) and No end emptying its input whole; where `ends` and not `listOnly`, a live API key's New secret, asked first (`Question`, `useAsk`), the question saying that the keys made with it stay, by number where the list holds some (`made_by`), the focus back on ⋯ as the question goes, on none of a key that ended, the settings file's, the one the page is signed in with, the one its session was made from or, in the app, the phone's key, nor where `manages` is not set of a key kept while unused (D10-A); the new secret shown in the box of the key just made, under The new secret of key … (AP KeyLife, Block 5); read when its place opens and again at each change of the caller's counter while open, in the app once the last sign-in's revoke is done (`signInRevoked`); an answer after a sign-out dropped; the API key the caller names tinted (`token-marked`), and the caller told of each read drawn with that row (My profile's key of its address) | `u`, `off`, `open`, `reads` (the caller's counter), `run`, `say` (the caller's message line), `labelId` (the new key's field's id), `forms` (`{ under, show() }`: a key's Change… form is kept as `<under>:<id>`, and `show` brings its place into sight), `keyOpen` and `onKeyOpen` (the fold New API key open, and told of every change of it: the caller's live state, one for each place and user, `profile.keyOpen` and `userUI`'s `keyOpen`, forgotten at a sign-out), `help` (the group's ⓘ, My profile's: its button at the right end of the title's row and its explanation under the title, AP Dropdowns v1.3, Block 8; none with `listOnly`, whose buttons it explains are not offered), `marked` (the id of the API key marked), `drawn(row)` (told of each read drawn, with the row marked or null), `listOnly` (the list, no new key: an integration's user's), `keeps` (the caller may keep the user's keys from the idle limit, who manages the user: AP KeyLife, D7-A), `ends` (the caller may move the user's keys' end dates, the user itself or who manages it: Block 4, D4-A), `manages` (the caller manages the user, who may move an end later or remove it and give a kept key a new secret: D10-A; `keeps` where not given) |
| `Identities`, `Changes` | `identities.tsx` | a user's identities at the sign-in providers (a user's panel, My profile) under `title` (a `GroupTitle`): each with what the provider said and its ⋯ (AP Dropdowns v1.3, Block 11), at the right end of the first line, holding Remove, last, which asks first under ⋯; with `changes`, Change… first, of one no sign-in used, a settings form in a `Float` under ⋯ (it is drawn before ⋯, so that ⋯'s list lies over it), closed by a tap outside with what was typed kept (D7-C), Cancel and Escape giving the focus back to ⋯, left open while it saves, ⋯ turning and Remove off then, and kept by its key, the forms of identities gone or made unchangeable forgotten, and all of them where the box goes off; with `link`, Link {name} again before Remove for a bound identity at an enabled provider, which turns ⋯ while the link starts; with `help`, the group's ⓘ in the title's row (in place of `end`) and its text under it; a row that goes while its menu is open closes it, and the focus goes to the next row's ⋯, else to the title, or to the card's head (`cardHead`) where the box draws nothing once its list is empty (`quiet`, no `offer`) and the title goes with it (`useHandover`); with `assign`, Assign; `after` what follows the list once read (My profile's Link buttons, for a provider with no linked account); `quiet` draws nothing while the list is empty and the caller offers nothing after it (`offer`: My profile's Link buttons, none in the app, where the rows are still named from every provider) | `u`, `off`, `open`, `reads`, `providers` (the enabled ones), `run`, `say`, `title`, `end` (content at the right end of the title's row), `none`, `cls`, `changes` (`key(id)`, `under`, `ui(key)`, `forget(key)`, `show(key)`: the caller's forms and how one is brought into sight), `assign`, `link(provider)`, `help` (the key of the group's help), `after(list)`, `quiet`, `offer` |
| `FileButton` | `file.tsx` | a button that opens the browser's choice of a file of the types it accepts, the same file again too | `id` (the button's), `cls`, `label`, `accept`, `off`, `inputId` and `inputLabel` (the input's id and its name in the page's language), `onFile(file)` |
| `FileInput` | `file.tsx` | the hidden input of a `FileButton` by itself, for a choice that is not a button: it stays in the page, outside a menu's list that closes, and a menu's item clicks it by `input` (the Appearance card's Import…, AP Dropdowns v1.3, Block 11); it is emptied after a file is chosen, so that the same file again is a choice | `input` (its ref), `accept`, `inputId`, `inputLabel`, `onFile(file)` |
| `saveResponse`, `saveText` | `save.ts` | a file the browser saves: an answer of `apiRaw` under the name its `Content-Disposition` gives (a Cube's backup, the server's), and a text the page holds (a key made for the server's backups), through `downloadBlob` of `components.js` | `resp`, `fallback`, `still` (whether the file is still wanted once it has come: the session it was asked in); `name`, `text` |
| `Adder`, `showAdder` | `adder.tsx` | the end of a list that adds an item: the new item's form in its place while shown, the button that shows it hidden meanwhile, the focus in the form's first field when it comes, in the drawing's own turn, and back on the button when it goes (Server backups' targets and keys); with `card`, the id of the section card whose menu ⋯ holds the item that shows the form (Users, Roles, Sign-in providers; AP Dropdowns v1.4, Block 18), no button and the focus back on the card's ⋯; `showAdder` is that item's action: the card unfolded, the form shown, and the focus in its first field where it is shown already | `id` (the button's), `formId` (the form's place), `label`, `card`, `shown`, `set(shown)`, the form as children; `showAdder(card, formId, shown, set)` |
| `UserNameField`, `useNameCheck`, `wordNameError`, `userNamesRefusal` | `username.tsx` | a new user's login name (Add a user, the first owner's form): checked 2 s after the last keystroke and when left, the store's rule and the names in use; a fixed name clears the line at once; the server's refusal worded alike (a 409, the code `user_name_bad`), and what `auth.user_names` refuses said as the server words it; a name of spaces alone refused by the rule where `blank` is given (Add a user; the first owner's form says its own words) | `label`, `id`, `msgId` (the line under it, which describes it), `value` and `set` (Add a user's), or neither, the field not controlled and read through `inputRef` (the first owner's, UiParts D210), `nc` (`useNameCheck(taken, blank)`: `problem`, `say`, `check(v)`, `typed(v)`), `name` (the input's, Add a user's alone), `autocomplete`, `placeholder`, `inputRef`, `typed` (told of each keystroke and change event: the first owner's password line, whose rule takes the name) |
| `PasswordInput`, `PasswordField`, `reveal` | `password.tsx` | a password's input with its eye, every password field's (AP MobileApp, D84-A): the button at the field's right end, beside the input in its box (`.pw-box`, the field's one frame: the border, the fill, the `:focus-within` ring and the red of an invalid field are the box's, the input in it has none; the eye and the dice are in the box's flow after the input, none laid over it, so that a password manager's icon, which an extension draws at the input's right edge, sits left of them: AP Dropdowns v1.4, Block 16), labelled Show password and Hide password, `aria-pressed`, that turns the type between `password` and `text`, the value, the caret and the `autocomplete` kept, the click keeping the focus in the field; hidden again at each change of `reset` (the card's openings, a fold's open state) and at the form's submit, in the capture before the form's handler, and when switched off, the type never turned inside a closed fold, but as it opens; no eye while `reveal`, the setting `auth.password_reveal` as `/healthz` says it (`MassimoParts.chrome.reveal`, on the connect page `MassimoParts.reveal`), is not `true`; the field in its row | `id`, `name`, `autocomplete`, `value` and `set`, or `inputRef`, `required`, `disabled`, `placeholder`, `reset`, `describedBy` (the line that describes it), `typed` (told of each keystroke and change event), `invalid`, `shown` (the state whether the password shows, held by the caller, so that two fields turn together), `eye` (false: no eye of its own), `controls` (the other fields its eye turns), `onEye` (told of each press of the eye, with what it turns the password to, in the press's own event: NewPassword's copy and its emptying); the row's `label`, `hint`, `cls`, `rule` (the rule's context words: given, its line under the field, following the value, or the keystrokes, change events and the value at each refusal of a field not controlled, empty again at each change of `reset`), `refused` (the caller's count of the submits the rule refused: the line says so until the next key, the field marked invalid, while its value is still refused), `suggest` (with `rule`, and given by `NewPassword` to its first field alone: `get` reads the repetition, `fill` fills it with the suggestion and shows the pair as the eye does, `end` hides a pair the dice showed, AP Dropdowns v1.7, Block 21, D62-A, and `replaced` is told of a change that replaced the whole password or left a character or none of it, D74-D; the dice before the eye, labelled by what its next press gives, Suggest five words or Suggest twenty characters: a press fills the field with a suggestion, `shared/suggest.ts`, five words at the first press and at each new start, then twenty characters and five words by turns, each press turning it whatever it fills and a key leaving it, drawn again where the rule refuses it, a controlled field by `set`, one not controlled by its element and an input event, shows the pair as text, a key leaving it shown, until the eye hides it, a submit, a new start, the form's change, the dialog's close or, with no eye, the password's replacement, and the suggestion whole in a line right under the field (`<id>-shown`, `translate="no"`), a `Copy` of it with its icon, `quiet`, keyed by the suggestion, both named Copy the password, and writes the rule's line anew; the shown line's place, two lines tall, comes with the first press, empty while the suggestion is not shown, the line emptied as the dialog the field is in closes; a suggestion drawn while another press, a key, a submit, a change from outside (Reset, a save), a new start or a sign-out came, or after either field changed, fills nothing; the line's place, once there, stays through keys; the list not had says so, any other failure that no suggestion could be made), `problem` (what is wrong with the value now, "" for nothing: a red line under the field, `<id>-problem`, its description, the field marked invalid while it says something), `room` (the longest text that line may say, whose place it keeps while empty) |
| `NewPassword`, `newPasswordProblem` | `password.tsx` | a new password typed twice (My profile's Change password, the first owner's form, and through `CreatePassword` Add a user and Reset password…), one eye, the first field's, showing and hiding both (`PasswordInput`'s `shown`, `eye={false}` on the second, AP MobileApp, Block 20), a press of the first field's dice showing the pair as the eye's press does (AP Dropdowns v1.7, Block 21, D62-A), and with no eye such a pair hidden again, the second emptied, as one change replaces the whole password or leaves a character or none of it (AP Dropdowns, D74-D); while the pair shows, the second is hidden and not required where `required` is given, and holds the first's value, copied in the event that changes it (a key, a fill, the eye's press) through `setAgain` or the field's element, so that a caller's `newPasswordProblem` passes unchanged even at a submit a frame later; the focus the repetition holds as the pair shows moves to the first field; the eye hiding the password again brings it back empty and required where `required` is given, while a hiding by the submit, a fold's closing, a new start, or the form's change or the dialog's close after the dice, keeps what it holds (AP AppPages, Block 10), the second outlined in red with "The two passwords differ." under it (`PasswordField`'s `problem`) while it is not empty and differs (D98-A), the rule's line under the first, free fields of the caller's own state, never a draft, or fields not controlled, read through their refs (the first owner's, UiParts D210); the pair's one check, the rule first (its line says it, the focus then in the first field), then the mismatch (`again` where the repetition is typed: its line says it, the form's line nothing, the focus then in the repetition, D118-A), then none typed | `ids` (the two inputs'), `names` (their name attributes, My profile's alone), `label` (the first's), `value`, `set`, `again`, `setAgain`, `inputRef` (the first's) and `againRef` (the second's), or instead `inputRefs` (the two inputs' refs), `required`, `reset`, `context` (the rule's words), `refused` (the submits the rule refused), `suggest` (the first field's dice, its suggestion filling the second too and showing the pair), `cls` (both rows' classes: `hidden` for a pair whose form chose something else); `password`, `again`, `context` |
| `CreatePassword`, `useCreatePassword` | `createpassword.tsx` | how a user signs in, chosen where one is made or a password is reset (AP Dropdowns v1.4, Block 17; Add a user and a user's Reset password…, one part with `variant` `new` or `reset`, D44-A, D52-C): the select **Signs in with**, `<id>-how` with its hint `<id>-how-hint`, whose options are **One-time code** (where `code`: a page signed in with a session), **Password** and **Key only** (where `keys`: always for a new user, for a reset only where the user has a password, then named **Key only – removes the password**), and for **Password** the pair of `NewPassword` of the ids `<id>-password` and `<id>-password-again`, its dice and its eye showing the pair alike (D62-A), kept in its place, hidden, while another choice is made; the hint of the code or of Key only says what happens (a new user: the code is shown once after Create, or the user acts through API keys only; a reset: the password stops working, said only for a user who has one, the sessions end, and the code is shown next, or the password, the second factor and a pending one-time code are removed, the sessions end and the API keys stay, with a sentence that a sign-in through a provider stays where the user has one; the question before a reset's Key only is its caller's, Reset password…, AP Dropdowns v1.7, Block 21, D63-B); `useCreatePassword`, the caller's state: the choice (`how`, `oneTime`, `keysOnly`), `password` and `again`, `typed` (what the choice sends: the password alone), `changed` (whether the form differs from how it started, for `useForm`'s `track`), `problem(context)` (null for the code, Key only and an acceptable pair), `refuses(context, say)` (its check at a submit: the rule's refusal in the first field's line, two that differ in the repetition's, else, an empty pair, in the words `say` is given, the focus in the field to change) and `clear()`; it reads no global of the web page, so that the app's bundle may take it | `state`, `id`, `variant`, `name` (the user's, for a reset's hints), `hasPassword` and `provider` (what the reset's hints say of the user), `context`, `reset`; `code`, `keys`, `first` |
| `passwordProblem`, `passwordRefusal`, `serverNames`, `hostWord`, `passwordSaid`, `PasswordRule` | `password.tsx` | the rule of a new password, as Go's `internal/password` holds it (AP PasswordRules, D7-A, D50-A): `too_short` below 8 code points, `too_long` above 64, then `common` where it is on the server's list of common passwords as typed or lower-cased (where `commonOn` and the list has come), then `context` where it contains a word of the names given, `massimo` or `maxcube` (each name and each run of letters in it, of 4 letters or more, compared lower-cased a code point at a time), `""` where it may be set, the answers of its `testdata/cases.json`, which the UI test gives it through `MassimoParts.passwordProblem`; `passwordRefusal`, the rule with the server's names beside the user's, which every form asks; `serverNames`, the first label of the page's host (`hostWord`, none for an IP address or `localhost`, as Go's `HostWord` answers the hosts of `cases.json` through `MassimoParts.hostWord`) and in the app the name it gives the server; a refusal's words, while typed or for a refused submit; the line under a new password's field (D6-A), drawn by `PasswordField`'s `rule`: the hint with an i while empty, the refusal with a warning's sign or a tick, a refused submit until the next key, what it says of a suggestion (shown, the list not loaded, none found), never the password, a status region written only when what it says changes, its place the tallest of its texts | `password`, `context`; `password`, `names`; `host`; `answer`, `refused`; `id`, `value`, `context`, `refused`, `note`, `fresh` (raised at each suggestion: the line emptied and written again) |
| `commonPasswords`, `commonOn`, `useListWait` | `password.tsx` | the list of common passwords (AP CommonPasswords): `/ui/common-passwords.bin` fetched once, a fetch running shared, taken only as entries of 5 bytes in order, one that fails tried again at the next call; `commonOn`, whether such are to be refused, as `/healthz` says it (`common_passwords`, `MassimoParts.chrome.commonPasswords`); `PasswordField`'s `rule` asks for the list at the first key; `useListWait`, for a form that sets a new password: `stops`, which its submit handler asks with the event, the new password as its field holds it and `refuses`, the form's own checks, which say what is wrong and answer true; true where they refuse (nothing waited for or asked, D14-B) and while the password cannot be checked yet, the form submitted again once it can, a password changed and submitted meanwhile held in the first one's place; `question`, which the form draws by its buttons where the list was not had within 5 s, its fetch failed or `/healthz` has not answered (D13-C): `.pw-ask`, a warning (`ConfirmBox`) under the submit button with Cancel (the escape button; the form as typed, the focus then on the submit button, as at Escape; a click outside leaves the form as typed too), Use it anyway (amber; the form submitted, the rest of the rule checked) and Try again (the default button, in the accent, with the focus as the question comes unless the user has gone to another field since the submit; submitting the form, busy while it fetches anew, keeping the focus; what was missing coming meanwhile answering the question as a try that got it); nothing sent or asked where the password changed meanwhile, the form is refused, gone or hidden, its fold or dialog closed, another page of the app shown (a form in no dialog), or the session ended, and nothing at all with the list turned off; `MassimoParts.commonPasswords`, so that the UI test loads it | —; —; `stops(ev, password(), refuses())`, `question` |
| `sha1`, `sha1Hex` | `sha1.ts` | SHA-1 (FIPS 180-4) of a text's UTF-8 bytes, synchronous, for the list of common passwords alone, since `crypto.subtle` is a secure context's; a lone surrogate hashed as U+FFFD, as the server reads it; `MassimoParts.sha1Hex`, so that the UI test gives it the texts Go is tested with | `text` |
| `suggestPassword`, `words`, `chars`, `wordList` | `suggest.ts` | a suggested password (AP PasswordRules, D14-A to D19-A): five words of EFF's long list joined by "-" or twenty characters of the 56 letters and digits without `0 O o 1 l I`, picked by `crypto.getRandomValues` without bias (a word's 32-bit number at or above floor(2^32 / 7776) × 7776, a character's byte at or above 224, drawn again), drawn again where the rule given refuses it, at most 20 times, null after; the list `/ui/words-en.txt` fetched once at the first suggestion of words, a fetch running shared, taken only as 7,776 lines of the list's form (`a-z`, `-` inside, none twice), one that fails a `ListError`, tried again at the next; which kind a press asks for is its field's (`PasswordField`), nothing kept in the browser; `MassimoParts.suggestPassword`, so that the UI test draws a thousand | `kind`, `refused(password)`; `list`; —; — |
| `toServers` | `app.ts` | back to the app's servers where the page is in the app (`appConnect` of `login.js`): ☰'s Select server, the sign-in's ☰ and Cancels, the first owner's Cancel | |
| `toServerSettings`, `toAppSettings` | `app.ts` | to this server's settings and to the app's on the app's own page (`appServerSettings` and `appAppSettings` of `login.js`, contract version 5): ☰'s two entries before Select server | |
| `app`, `readApp`, `appKeyId`, `signInRevoked` | `app.ts` | the app's status of the login by fingerprint, a signal read again at each opening of the sign-in, a fingerprint refused, the first owner's form and My profile shown (`login.status`), null in a browser; its key of this device's id, 0 for none; the ids of what the last sign-in's `setToken` revoked, `[]` in a browser (`tokenAnswer` of `login.js`) | `st` (the status) |
| `KvList`, `CountList` | `kv.tsx` | a list of facts, a name and its value each (a text, or a node that draws itself: Info's fingerprint, which copies itself), every fact given, the caller leaving out those it does not show, a fact's value in the monospaced font or with a class of its own (`.server-version`, which the tests read); a list of counts by name, sorted, in columns | `facts` (`[name, value, mono, cls]`); `counts` |
| `Fingerprint` | `fingerprint.tsx` | a certificate's fingerprint as the bare text a user compares (AP AppPages v2.1, Block 25): its lines break after a colon only, it copies its colon form on a tap, Enter or Space, with its copy icon (`CopyPair`) beside it; its own text is its accessible name (no `aria-label`), its title and its icon's name are `name`. The connect page's fingerprint sheet (`sheets.tsx`) and Info's facts (`infosection.tsx`, through `factList`) draw it | `fp`, `name`, `cls` (a class of its element: `ca-key`, `cert-fp-old`), `id` |
| `Copy`, `CopyIcon`, `CopyPair`, `copyHandlers` | `copy.tsx` | a text that copies itself, a copy icon (`copyEl`, `copyIcon`); something with its copy icon after it, a text or a link (an address served: an integration's, System info's) | `text`, `value` (what it copies, where it is not the text), `label` (named "Copy …"), `name` (its whole name in its place: the server's version, a suggested password's Copy the password, the key just made's Copy the key), `icon`, `quiet` (the text hidden from a screen reader inside it, the name alone told, given only with `name`: a suggested password), `cls`, `id`, `foot` (the bubble at the window's foot, where the copy closes the menu its control is in: a ☰'s version row, AP MobileApp, D115-D), `after` (told of the control once the copy has started: the version row's, which closes its menu); `get`, `label`, `foot`, `after`; `get`, `label`, `foot`, `after`, what it follows as children; `copyHandlers(get, { foot, after })` the click, Enter and Space handlers alone, for a text that is its own name (`Fingerprint`) |
| `TypedConfirm` | `typedconfirm.tsx` | the body of a form that asks for an id to be typed before it goes on (AP AppPages v1.1, Block 7, D7-A), out of the sign-in card's keep-open step: the warning (`.notice`, a note), what going on means, the id as a `Copy` with its icon, a wide `Field` to enter it into, the line under it (`hint`) while what is typed is not the id, `aria-invalid` and a description naming the warning and the line, then the buttons: the `before` ones, and the confirming submit button, off until `matches(value)` holds (and turning while `busy`). It draws no form, holds nothing and reads nothing of the page it is on (`make ui`'s guard checks that for the app's connect page): the caller draws the `<form noValidate>`, keeps what is typed (`value`, `setValue`) and does what the button does in its submit handler, which checks `matches` again so that Enter with another id sends nothing. The sign-in card's `KeepOpen` takes it with `sameAddress` of `signin/store.ts` and keeps its own `askLogin` call; the app's take-on takes it through `MassimoParts.takeOn` (`connect.tsx`, docs/app.md) with the id of the server answering and the spaces at its ends aside | `name` (the prefix of its elements' classes: `name-warning`, `name-id`, `name-input`, `name-confirm`; the line under the field is the `Field`'s `.field-hint`), `ids` (`warning`, `text`, `origin`, `field`, `hint`, `confirm`, where the page names them), `warning`, `text`, `shown` (the id), `copyLabel` (the copy's name, "Copy …" with the id where not given), `enter`, `differs`, `confirm`, `value`, `setValue`, `matches`, `busy`, `type` (`"url"` for an address), `msg` (the line of what the request said, after the field), `before`, `warnRef`, `fieldRef` (the focus, which the caller asks for) |
| `TlsCommand`, `TLS_COMMAND` | `tlscommand.tsx` | the command that prints the server's certificate, `massimo tls show`, as code with its copy icon, for the `{command}` of `header.selfSigned` (the header's line, the sign-in card, the first owner's card; AP MobileApp v1.7, D194-D) | none |
| `Link` | `link.tsx` | a link in a tab of its own, the text alone for a url that is not http(s) | `url`, `text`, `cls` |
| `DeviceIds` | `device.tsx` | a device's serial and radio address | `serial`, `rf`, `always` |
| `SetpointLine`, `deviceSeen` | `setpointline.tsx` | one setpoint change as a line (time, from → to, mode, who or what, the help of "At the device"), as the log's view of setpoint changes and the list in a menu ⋯ show it; `deviceSeen` names the device seen first, RT or WT | `entry` (of `setpoints.ts`), `device`, `name` (the line's device, where the list is of no one), `menu` |
| `fmtSetpoint`, `TEMP_OFF` | `setpoint.tsx` | a setpoint as the devices' displays show it, OFF for 4.5 °C without a unit, else as `fmtTemp` gives it, no ON for 30.5 °C, in every text that shows one (a tile's SET, a device row, More, a write's result, the log's "OFF (4.5 °C)"); the number fields keep 4.5; `fmtSetpoint` of `app.js` is the plain scripts' | `v`, `unit` |
| `presetOf`, `presetMarkLabel`, `PresetMark` | `setpoint.tsx` | a setpoint at a thermostat's presets (a device's `eco_temp` and `comfort_temp`): eco, comfort, or both where the two are the same, null otherwise; its name, in the configuration's words; its mark, the moon, the sun or the two (`icon-eco`, `icon-comfort`, `icon-eco-comfort`), an image named by its label and with it as its tooltip (a tile's SET and its members' line, a device row's Set) | `setpoint`, `eco`, `comfort`; `preset`; `preset`, `cls` (its icon's class: `ti`, `di`) |
| `cubePath` | `path.ts` | a Cube's path in the API, which every part's request about a Cube starts from, Backup and restore's too; the plain code's writes go by `roomPath` and `devicePath` of `app.js`, which name the Cube of the room or the device; `base()` there is the chosen Cube's, for what is of that one, such as the log | `serial` |
| `hid` | `cls.ts` | the class `hidden`, with its space, for an element kept in its place and hidden | `off` |
| `PutForm`, `newPut` | `put.tsx` | the form that puts a device in no room into one (with `structure`), wherever such a device is shown, a device that joined while its Cube pairs or one of the devices without a room: its name (with `rename`), offered for the room chosen until one is typed (RadioHealth.D200-A) and marked where it is too long for the Cube (RadioHealth.D201), the room or a new one by its name (`RoomChoice`), offered at once where there is no room and, while the rooms are not read, a line saying so, for a thermostat put into a room that is there the copy of the room's settings (with `configure`), on by default, then `PUT …/devices/{rf}` and its outcome; what the caller keeps of it, live; the room chosen is pinned at its first drawing, the first of the rooms, and moves only where it is gone; a part with state that two regions draw, its texts its own (`put.…`, `help.putCopy`, and `name.long` for the name's limit) | `id` (its fields' ids' beginning), `serial`, `dev`, `rooms`, `put` (what `newPut` makes: the name typed, the room, the new room's name and the copy, the request under way, the outcome, done), `reload` (what follows the request, before `onDone` or `onFail`), `onDone`, `onFail`, `onCancel` (its Cancel, of the class `form-cancel`, none without), `focus` (its first field takes the focus when it comes) |
| `RepairBox`, `toggleRepair`, `repairOpen`, `repairScope`, `forgetRepairs` | `repair.tsx` | the repairs of a Cube, a room or a device (with `repair`), wherever it is shown ([Repairs](use/web-rooms.md#repairs)): the box of a scope while it is open, opened and closed by `toggleRepair` from an item of a menu ⋯ (a Cube's, a room tile's, a device row's: Repair…, marked current by `repairOpen(scope)`), each repair with its preview (`GET`, which sends nothing), its cost, its lines in expert mode, a name it asks for, and Run… that asks first (`Question`, a warning where the run overwrites a device's settings, takes it out of its room or unlinks, normal where it only resets or adds) before it sends (`POST` with the preview's plan), "unlink all and re-link" warning first and asking twice in one box (`step`); a device's Wake up without a preview, its button sending it at once; a box's state kept by its scope, live, across its being drawn again, a question gone wherever its preview is read again, nothing read for a box closed meanwhile; the box opened from an item of ⋯ (a tile's, a Cube's, a device row's, whose item reads `repairOpen(scope)` to mark itself current); a box's scope; every box forgotten at a sign-out and for another user after a 401 (`MassimoParts.signedOut`); a part with state that two regions draw, its texts its own (`repair.…`, and `name.long` for the name's limit) | `scope`; `scope`, `kind` (`cube`, `room`, `device`), `path` (the API path its routes hang off), `{ skip (the repairs it leaves out), names(room) (the names of a room's devices, for the name a listing offers) }`; `scope` (whether its box is open); `serial`, `kind`, `id`; – |
| `PlanPreview`, `repairCost`, `repairOutcome` | `preview.tsx` | what a radio write shows before it is sent, a part of its own since AP Apartments v1.4, Block 3 (D32-A): a preview's cost, its notes, the lines of its steps in expert mode, a refusal for now and Run…, which asks first (`Question`, normal or a warning by its `kind`, the question's text and Yes its own where the run says more than "Run it now?", "unlink all and re-link" asking twice in one box with `warn`); the question is gone wherever the caller sets `st.ask` to "" (its preview read again), so that a changed choice asks again; the repair box (`repair.tsx`) and the device lives' boxes (`lives.tsx`) draw it, each from its route's preview and under its own capability | `p` (the preview), `st` (its `ask` and `lines`, live), `what`, `kind`, `warn`, `question` (`{text, yes}`), `refused`, `busy`, `run`; `p`; `res` |
| `LifeBox`, `toggleLife`, `lifeOpen`, `lifeScope`, `useCandidates`, `forgetLives`, `LifePrompts` | `lives.tsx` | a device's lives (AP Apartments v1.4, Block 3, D48-A): the box of **Replaces…** (with `structure`), of **Restore settings** (with `configure`) and of **Life history** (every role), items of a device's menu ⋯ in a row of Rooms and Devices without a room, all three greyed with their reason in a tip (`useTipOn`) where they need what is not there (the server offers no life of the device's type family, on any Cube the store keeps, to replace, `GET …/predecessors`; no settings to restore, `restorable` false; no life of the device in the store), read only as the row's ⋯ opens (`onMenu` of `ListRow`), and none needing `repair`; the replacement lists the candidates the server offers, each with its state (active, hidden and still in its room, no longer paired, hidden, ended) and, where its Cube is not the device's own, with its Cube (its name as the page knows it, its serial else) in the choice and in the question; a pick the server no longer offers after a read of the candidates is cleared, with its preview, and removes the page's own same-type picker; for an active candidate, or a hidden one still in its room (`hidden_in_room`, D50-D, which is asked just so), it asks what happens to it, "out of its room" or "off the Cube", none preselected (an unpaired one, whose removal stopped halfway, "off the Cube" alone), reads the preview (`GET …/life/replace`) once both are chosen, says what the new device takes, and asks a warning for both choices (D33-A) before it runs (`POST` with the preview's plan); for an ended or a hidden candidate it has nothing to choose: its preview is read at once from the same route, without a choice, and says the name and room the new device takes and the cost, then asks a question: normal for an ended one, a warning for a hidden one, whose life ends with the link; a restore reads `GET …/life/restore` and asks as a repair does; the history lists `GET …/lives`, oldest first, in a box under the row (its Cube, start, end, room, replaced or replaced by); a changed choice reads the preview again and asks again; and the two questions a newly paired device is asked in the pairing's card, "This device was here before" (continue its life or keep it new, with `pair`) and "Does this device replace one?" (the replacement's box, with `structure`, where the server offers a candidate); a box's state kept by its scope, live; every box forgotten at a sign-out | `scope`; `scope`, `kind` (`replace`, `restore`, `history`), `serial`, `dev`, `at`; `scope`; `serial`, `rf`, `kind`; `serial`, `dev`, `wanted`, `stamp` (what changes the answer: the Cube's devices); –; `serial`, `dev`, `placed` |
| `NAME_BYTES`, `byteLength`, `nameFits`, `defaultDeviceName` | `name.ts` | a name as the Cube keeps it, at most 32 bytes of UTF-8; the name a device is offered in a room, "<room> <type> <n>" with the lowest free number whatever the case (RadioHealth.D185, RadioHealth.D200-A), as the server's default; the text of the limit, `name.long`, is the shared parts' | –; `s`; `s`; `room`, `word`, `taken` |

What the table cannot say:

- An entry of `Problems` is
  `{ icon, sign, node, title, sub, items, subs, info, summary }`: its icon,
  or `sign` (`{ kind, state }`) where its own state shows, or `node`,
  a part of its own with the class `problem-icon`; its name,
  a grey detail (a text, monospaced, or parts that are not), its items,
  the entries under it, `info` to list it and those under it without an item,
  and `summary`, shown in the list's summary after the icons.
  An item is `{ kind, icon, sign, tone, mark, text, title, at, stale, since, action }`,
  one badge: `kind` groups the summary's icons (`sign` draws it as a sign),
  an item without one adds no icon; `tone` is the badge's kind,
  `mark` how its icon is coloured where that differs; `title` its tooltip,
  `at` and `stale` its age, `since` from when its state holds,
  said after its text; `action`, where given,
  makes the badge a button that runs it (an unsaved form's item,
  which opens the form).
- `Field` draws the row and the label for `id`; its control comes as children
  and carries that id and, without a unit, the class `field-control`.
  `TextField` makes the input itself.
- `Switch` draws its own `.field` row;
  with `row={false}` it is the switch alone, inside a row of the caller's.
- An action that asks first takes `useAsk` and `Question`,
  and says its `kind`: `"warning"` where it removes, ends,
  restarts or overwrites something, or goes against advice,
  none where nothing is lost, `"error"` for a failure.
  The kind sets the mark and the buttons:

  ```tsx
  const ask = useAsk<HTMLButtonElement>();
  …
  <button ref={ask.ref} type="button" onClick={ask.ask}>{t("x.remove")}</button>
  {ask.asking && (
    <Question ask={ask} kind="warning" text={t("x.removeAsk")} yes={t("x.remove")}
      onYes={async () => {
        await remove();
        ask.done();
      }} />
  )}
  ```

  A box that needs other buttons than Cancel and Yes draws `ConfirmBox`,
  the escape button first,
  each button with its `type` (`"default"`: focused, Enter presses it;
  `"escape"`: Escape and a click outside press it; else `"normal"`)
  and, where the kind's own choice is not it, its `colour`
  (`"normal"` white, `"warning"` amber, `"default"` the accent):

  ```tsx
  <ConfirmBox button={ref} kind="warning" text={t("x.unchecked")} answers={[
    { type: "escape", cls: "x-cancel", label: t("action.cancel"), press: close },
    { colour: "warning", cls: "x-anyway", label: t("x.anyway"), press: anyway },
    { type: "default", colour: "default", cls: "x-retry", label: t("x.retry"), press: retry },
  ]} />
  ```

  `press(false)` of the escape button is Escape, a click outside
  or a change of page: close without moving the focus.
- `useDraft` and `useBusy` are the component's state and go with it;
  what must outlive the component (a request a tile keeps across its being
  drawn again) is live state (`live`), and a settings form's drafts are kept
  by its `useForm`, at the place each field is given.
- A settings form with `useForm`: its fields' `useDraft` at `form.place(field)`,
  then `form.track(changed, drafts)`, `form.props` on the form element,
  `form.save(fn)` in its submit, and `look={form.look}` and `reset={form.reset}`
  on its `FormFooter`; its region lists `unsavedItems(key)` among the items of
  the problem list nearest the form, and forgets the form's key (`forgetForms`)
  when what it belongs to is gone.
  Save's states: clean, plain and off; changed, primary; unsaved, primary
  with the warning mark before its text; saving, turning as every busy button,
  its ring after the text; failed, the cross, until a save goes through, Reset,
  or nothing is left to send; saved, the check, plain and off, for as long as
  `RESULT_FADE_MS`, five seconds, then clean.
  A key in an unsaved form makes it changed again; a failed one stays red.
  The minute is one constant of `forms.ts`,
  which the UI suite moves on with Playwright's clock (the marker `clock`).
  A form without `look` keeps Save's one look, primary.
  One `useForm` per form element; a form of tabs takes a key per tab
  under its owner's key (`<owner>:<tab>`),
  which also gives a section its prefix.
  A form whose stored values load later (the virtual thermostat's settings)
  draws its fields from their places at once where `known()` gives their
  stored values (a form drawn again), and otherwise takes no place,
  calls no `track` and keeps its fields off (`disabled`) until they have come,
  so that its drafts start from them and nothing typed meanwhile is lost.

A part that counts what a card holds gives it by the card's id (`cardBadges`)
from a layout effect, in its drawing's own turn,
so that the card's head and body agree whenever either is read;
the items of a card's menu ⋯ (`cardMenu`) are given the same way.
Known gaps, for the blocks that meet them: a device's type and identifiers,
drawn twice: in a device row's line of expert mode (`rooms/Devices.tsx`,
`.device-sub`, grey,
with when it was last seen and a virtual thermostat's sources) and in a joined
device's head (`cubes/Pairing.tsx`, the type bold, the serial always),
each `typeName` and the shared `DeviceIds`,
so what is left to make one piece is the two spans' markup,
which differs in its classes and what follows;
a Cube's rooms read by a part of their own beside the page's,
the pairing's `cubeRooms` (`cubes/flow.ts`),
the log's `logState.cubeRooms` and `fetchRooms` of `app.js`,
which could be one store of them beside `state.data`;
a room's write's outcome in words,
built in two places (`House.tsx` `houseRequests`, `rooms.js` `resultText`);
a failed save's error with its unsaved form's item (its tooltip),
which `actionRunner`'s `run` does not hand back:
it says only whether the request was taken,
and the error is in the message line;
a sign-in through a provider after a 401 leaves the page while drafts are kept,
so the browser's prompt asks there too,
and staying shows the dialog above the sign-in,
whose forms cannot be shown while signed out.
The block that first needs one writes it under `ui/src/shared/`,
knowing no region, and adds its row to the table above;
no region writes its own.
A section card's badges and its menu ⋯ are the page's chrome's (`ui/src/chrome/Cards.tsx`):
a region gives them by the card's id,
a part with `cardBadges` and `cardMenu` from a layout effect, the Cubes' list too.

A region's parts call these, in this order:

- `useLook()` at the top of each part's drawing, beside the signals it reads
  (the page's data of `shared/data.ts`, its store's `live` objects);
- `register` for `MassimoParts.<region>`, whose functions the plain scripts
  and the UI tests call (UiParts D220),
  and `mounter` for each root, drawn into the container the page has for it;
- `liveMap` for what it keeps per item and place (a panel open, by its key);
- `Fold` for a panel or a fold, `Island` for a plain piece it keeps inside;
- `actionRunner` for its requests and their message line,
  `useBusy` for the button;
- `useDraft` with `TextField`,
  `Switch` or `Field` for a field that shows stored data,
  `FormFooter` for its Save,
  `useForm` for a settings form that keeps its changes and marks them unsaved,
  `useAsk` and `Question` for an action that asks first.

The Cubes (`ui/src/cubes/`) are the first such region:
`index.tsx` mounts System settings' list in `#cubes-list` and Cube settings' panel
in `#cube-page-body`, a panel in one place at a time,
and registers `render`, `polled`, `openFound`,
`pairingEvent` and `pairingJoined`,
which `app.js` calls at a load of the list and at the stream's pairing events,
and `home.js` where a Cube found is to be shown;
the list itself is `state.cubes`, a signal (`shared/data.ts`);
`store.ts` holds each panel's `open` by serial, the folds
and the devices loaded for the hide choice;
`send.ts` holds its requests, run by its action runner;
`flow.ts` a Cube's pairing (AP UiParts Block 9), live by its serial:
the form shown, the time typed, the server's state, the devices that joined,
the last outcome, Start's or Stop's request under way,
the seconds left, which its timer moves on every second,
asking for the state every third second where the stream does not report it,
and what each joined device's form keeps, made where the device is listed;
a read's answer lists its devices and keeps those listed since it was asked for
that it lacks, a paired event's among them (AP SteadyTests v1.2, Block 21);
the Cube's rooms its forms offer, read from `GET …/rooms` for every Cube,
the shown one too;
and what it sends, as `pairing.js` sent it;
at a sign-out,
and for another user's sign-in after a 401 (`MassimoParts.signedOut`,
by `forgetSession` of `login.js`),
`index.tsx` forgets them all, the countdowns stopped;
`Pairing.tsx` draws it in the panel's `.cube-pairing`, its time a `NumberField`
with its `limit`, Start and Cancel a `FormFooter`,
the outcome a `ResultLine`, each joined device its type, a `DeviceIds`
and the shared `PutForm`;
`Actions.tsx` a Cube's menu ⋯ (`CubeMenu`, in the panel's head, with the items
Pair a device, Set the clocks, Refresh the Cube, Repair…, Reboot the Cube and Remove,
each gated by `can()`) and its three questions (`useCubeAsk`: one `useAsk` of ⋯'s button
and the question it is asked, as Block 10's role panel does), and the row under the
groups (`Work`): the pairing and the shared `RepairBox`,
which `repairOpen(scope)` of `shared/repair.tsx` says is open;
`Form.tsx` a Cube's settings as a `useForm` of the key `cubeFormKey(serial)`
(`model/cube.tsx`, which lists its `unsavedItems` in `cubeEntry`,
so in the panel head's pill and in the header's problem list),
`ProxySwitch.tsx` the proxy's two switches,
a Cube's among its form's fields and the server's on the Cubes card,
each a `useSetRow` of `proxyRows` (`store.ts`, by serial)
with its question on turning off,
and `index.tsx` forgets a Cube's form when the list no longer gives the Cube.
The header (`ui/src/header/`) is the second:
`index.tsx` draws the pile in `#header-pile` (`Pile.tsx`: every Cube's problems,
`CubeProblems.tsx`, led by the server's sign, `ServerSign.tsx`,
with Refresh now and the reads' times, `Times.tsx`),
the certificate's line in `#tls-slot` and the home notice inside `#home-notice`,
and registers `render`, `tls` and `loadApartments`,
which the plain code calls where a plain field the header shows changed (`app.js`' loads,
`header.js`' `renderHeader`, `renderServerSign` and `renderTLS`,
`home.js`' `renderHomeNotice` and `addFound`,
a change of language or of the icons);
`store.ts` holds the certificate
and the apartments the header's choice lists,
and `clock.ts` the header's one clock, a signal that moves on each second,
which every time the header shows reads, and `fmtAgo`,
how long ago in the page's language;
`fold.ts` measures the row and folds it where it is short (`data-fold` on `.top-line`),
and after each measure places an open list of the row in the window again
(`placePopups` of `shared/popup.ts`).
The problems are a `Problems` with `lead`,
`always` and `head`,
Refresh now a `MenuItem` with `keepOpen` and its times as `sub`,
the certificate's line a `Notice`.
The logo and the sign-in card's version stay plain,
around the parts' places and not in them; ☰ with its version, and ↑,
are the page's chrome's (`ui/src/chrome/`),
and the home notice's place is shown and hidden by the plain code (and by the
pages' store, `ui/src/shared/pages.ts`), the part drawing inside it.
The rooms (`ui/src/rooms/`) are the third:
`index.tsx` draws a card per Cube in `#rooms`,
or, where an apartment is chosen, that apartment's card alone
(always open, without ⋯, a Cube's notice, figures or devices without a room),
a tile kept by the Cube and the room's key (`roomKey`, below),
and registers `render`, `result`, `ui`, `route`, `loaded`,
`cardOpen`, `showCard`, `houseOpen` and `closeHouse`,
which `rooms.js` calls in `renderRooms`, `showTileResult` and `roomUI`,
`app.js` after a load of the rooms,
`header.js` and `login.js` for the cards' panels; the rooms are those of
`state.data`, `live` rooms (UiParts D216),
so that a state event of a device draws its room's tile alone;
`route.ts` is where a room's and a device's requests go
(AP Apartments v1.4, Block 7c):
`roomRoute(room)` and `deviceRoute(d)` give the paths of the room's or device's own Cube
for a room of a Cube's view and the apartment's for a room of an apartment's view
(`…/apartments/{id}/rooms/{room_uid}` and `…/apartments/{id}/devices/{uid}`),
by the room and the device, never by what the page has chosen now:
a room of an apartment's view carries `cube`, the keyed part of its Cube,
and `apt`, the uid of the apartment it was read through,
which the page also gives its devices (`app.js` `stampCube`) for their route;
`roomKey(room)` is what a room's tile and everything the page keeps of it
are kept by, its Cube's serial and its number (`<serial>:<number>`)
in a Cube's view and its `room_uid` in an apartment's,
since the Cubes' room numbers repeat
(`state.ui`, `roomOf`, `showTileResult`,
the configuration's state, a panel's ticks);
`roomDom(room)` is the tile's `data-id` and the pickers' values,
the number or the `room_uid`;
`roomScope(room)` is the first half of its form keys
(`roomFormKey`, `cfgFormKey`), the Cube's serial or `apt:<uid>:<part>`,
and `roomView(room)` what `openRoom` names a room's view by,
the Cube's serial or `apt:<uid>`, so that a form's disk
(`useConfigForm`, whose view is taken when the form is drawn)
chooses that Cube or that apartment again where another is shown;
the plain scripts reach it as `MassimoParts.rooms.route`;
`store.ts` holds what a tile keeps (`newUI`,
the live object `roomUI` gives the plain actions,
which set it as before) and what each Cube's panel keeps (`houseOf`:
the mode, the duration, the temperature and the end,
whether the user changed either, the rooms unticked, the last result,
a Send under way),
across its close too, and the timer of an open window's next state by the clock;
`Card.tsx` a Cube's card, `cards.ts` which are open, `heat.tsx` the flame,
`CardNotice.tsx` the notice of a Cube not connected,
`facts.ts` what the rooms alone read of a room and its devices (a mode's badge,
the problems of a tile's head and of a device's row with their label,
the room's notices among them, a device's badges in words); `Tile.tsx` the tile,
`SetValue.tsx` its SET with the chevron and its list,
`Presets.tsx` MORE's Eco and Comfort with their boxes,
and the next switch point they name (`useNextSwitch`,
`useNextSwitches` for a Cube's panel's rooms),
`Devices.tsx` a device's row and a tile's device list,
`Config.tsx` a tile's configuration with its tabs,
`ConfigDevices.tsx` its Devices tab,
`configuration.ts` what the configuration keeps and sends,
`House.tsx` an open card's summary and the Cube's panel, a `Float`,
its temperature a `Stepper`, its end a `DateTime`,
its mode and its duration a choice of radio buttons side by side of its own (`Segments`),
the mode's choice giving the others their defaults (`choose`),
its lowest and highest a part of their own (`Range`),
which reads each room's virtual wall thermostat,
so that a state event draws them alone, IS and SET each a `Tip`,
its rooms a `Choices` of checkboxes with All,
its Send and Cancel a `FormFooter`; `Unlisted.tsx` the devices without a room,
each row a device's row (`DeviceRow`),
its menu ⋯ with Put into a room…, Remove from the Cube and Repair…,
the question under ⋯;
each card's section of devices without a room has its own message line,
an `actionRunner`'s.
**The apartment's view** (AP Apartments v1.4, Block 7c) shows an apartment's rooms
in one card in place of the Cubes' cards,
built from the same parts as theirs (the head's mode, the summary,
the tiles, the panel), for the view `apt:<uid>`, not copies.
The card is always open and has no button to close it;
nothing of it is kept in `massimo.cards`.
Its head has the apartment's icon and name and the mode,
and no Cube's signs and no ⋯;
it has no notice of a Cube, no figures and no devices without a room.
The page's title reads **Apartments** then,
and for a user limited to apartments whatever it sees.
`page.cubes_loaded` changes nothing for such a user,
for whom no Cube's route is asked.
The apartments' choice (`header/Choice.tsx`, `apartment-menu`)
is the header's one choice, of apartments alone:
it holds no Cube, no search and no **Select server**.
It lists the apartments
(`GET /api/v1/apartments`, read by `header/store.ts` each time the choice opens
and where the page restores an apartment, through `MassimoParts.header.loadApartments`;
not with the poll, which reads the Cubes and the rooms alone)
for a holder of `apartments` and `read` (the routes need both),
after the entry **Cubes**, which leads back to the Cubes' cards (`showCubes`),
or, for a user a stay or its maker bounds
(`me.scope` is not null; see "The page of a user a stay bounds" below),
the apartments of `me.scope.apartments` alone, which the choice reads from who is in
(`listed()` of `header/store.ts`) and never from the list route,
each value `apt:<uid>`.
Closed it shows the house and the apartment's name,
or **Apartments** while the Cubes' cards show;
where the row is short, `fold.ts` leaves the house alone.
It is not drawn without apartments,
nor for a bounded user whose one apartment is shown.
Choosing one calls `selectApartment(uid, name)` of `app.js`,
which sets `state.apt` (`{uid, name}`, a signal;
`state.serial` stays the Cube seen last)
and keeps the choice under `massimo.apt` and its name under `massimo.aptName`
beside `massimo.serial`, so that a reload restores either, with the name shown
before the list is read (`showCubes` clears `state.apt` and both keys,
and leaves `state.serial` as it is).
What brings a Cube's card or a room of a Cube into view on Home
(a card shown, the problem list, a room opened from the log or a toast)
leaves the apartment first.
A Cube looked at or chosen elsewhere (`seeCube`, `chooseCube`, `markSeen`:
Cube settings, the log's Cubes choice, Week programmes, Room settings)
does not, and Home shows the apartment again.
`setApartmentName` gives it the name the list has now: the choice's list and
the Apartments card (after a rename) call it.
A sign-out forgets `state.apt` with the rest of the data (`clearCubeData`),
its choice stored; the page's start, a sign-in and the sign-in after a sign-out
settle it by who is in (`settleApartment`): kept for a holder of `apartments`
and `read`, dropped for another; for a user `me.scope` bounds, kept while it is
among `me.scope.apartments`, else the one apartment it has where it has one alone,
else none.
The home notice about a missing Cube is hidden where an apartment is shown.
The view's key is `apt:<uid>` then, and `loadRooms` reads
`GET …/apartments/{id}/rooms?devices=all` (`fetchApartmentRooms`:
no devices without a room) in place of a Cube's.
A read or ticket answered 404, or 403 with the code `capability_required`
(the apartment is gone or no longer the caller's), leaves the view
(`leavesApartment`): `apartmentGone` reads who is in and the choice's list again
and shows the one apartment a bounded user has now, else the Cubes' cards;
any other 403 keeps the choice.
Where that read of who is in fails,
a bounded user is not shown the refused apartment again:
`awaitWho` reads who is in by the backoff of the scope's timer (`scopeDelay`)
until a read answers, and no outcome for that apartment is said meanwhile (`lostView`).
A bounded user who has lost an apartment, or is bounded meanwhile,
loses what the page holds of it, as above ("The stream").
**The page of a user a stay bounds** (AP Apartments v1.4, Block 9, part 9f)
is drawn from `me.scope`, `me.scope_until` and `me.has_stays` of `GET /api/v1/me`
and from `GET /api/v1/me/stays`
(`scopeOf` of `shared/me.ts`: the apartments, null for a user not bounded;
an empty list is a bounded user with no current stay).
Such a user never calls `GET /api/v1/apartments`, which is a holder of `apartments`'.
Where it is in the page:

- **Landing.**
  `settleApartment` puts a bounded user into its apartment:
  the one stored (`massimo.apt`) while it is still among `me.scope.apartments`
  (its name from `me.scope`, the name stored beside it is not read),
  else the one it has alone.
  With several and none stored, it is in none, and a user with `read` is shown
  **Choose your apartment**, a button per apartment
  (`#stay-choice`, `stays/Home.tsx`, drawn into `#stay-home` above the rooms;
  `selectApartment` on a click).
  The header's choice lists the same apartments.
  With none, the page shows **You have no current stay.** (`#stay-none`),
  with **Your next stay is in … Start: …** where `me/stays` lists a coming one,
  the soonest, its start in the local time of its apartment (the zone named),
  and **Show my stays** (`#stay-show`, to My stays) where the user has stays.
  A user with no stay at all reads **You have no apartment yet.** and sees no button.
  The notice is for a user in no apartment alone:
  it is empty in an apartment and for a user not bounded.
  The Cube's own views are not hidden by it: the server fences them in Block 10.
- **My stays.**
  A card of the personal page (`#stays`, address `#stays`, `stays/Stays.tsx`,
  `needs-stays`)
  is hidden by the body class `no-stays`,
  and by `CARD_ADDRESSES`, unless `me.has_stays`.
  It lists the user's own stays, read-only:
  current first, then the coming ones soonest first, then the past ones latest first.
  Each row has the apartment's name (**Removed apartment** where `apartment` is null),
  a badge (current, coming, past),
  the dates as **From … / Until … / … to …** in the apartment's local time,
  and the zone under them.
  The dates are `fmtLocal` of `shared/time.ts`: the digits as the server gives them,
  shifted by no zone of the browser.
  `GET /api/v1/me/stays` is read for a user that has stays
  each time who is in is read (`followScope`, `MassimoParts.stays.follow`)
  and as the personal page is shown.
  The card never writes.
- **The clock and the streams.**
  `followScope` of `app.js` is called at each read of who is in (`takeMe` of `login.js`)
  and at a sign-out, and sets one timer for `me.scope_until`.
  `scopeDelay` computes the wait by the server's clock
  (`serverSkew` of `header.js`, the server's clock less the browser's),
  at most `setTimeout`'s 2^31-1 ms, after which the timer sets itself again.
  An instant already past, which a read that failed leaves (`loadMe` keeps who was in)
  or a server whose clock is behind the page's has not yet reached,
  is waited for by a backoff that starts at 2 s and doubles to 5 minutes;
  a new instant resets it.
  When the timer fires, `rereadScope` reads who is in.
  It leaves the apartment shown if it is no longer among the user's
  (`apartmentGone`, which then shows the one apartment the user has alone,
  else the Cubes' cards),
  and shows the apartment a user has alone where it had none.
  A scope that grew shows in the header's choice at once.
  The end of either stream
  (the server ends a bounded user's streams where its scope changed)
  reads who is in once through the same function.
  A read running for a session that ended is not shared with the next user's.
  There is no poll of who is in.

The tile hides what has no apartment route:
Delete, Wake up and Repair… of its ⋯
(and ⋯ itself for a room without a thermostat),
the device rows' New batteries, Repair…, Replaces…, Restore settings
and the life history, the virtual thermostat's row, a device's detail,
and the configuration's Room, Devices and Copy tabs
(`tabHidden` of `configuration.ts`);
what is left is Boost, Lock, Unlock and Setpoint changes, the modes, the presets, Holiday,
a device's Lock, and the Temperatures and Week programme tabs.

**A user a stay bounds asks for no Cube**
(AP Apartments v1.5, Block 10, part 10a).
Where `me.scope` is not null, `cubeless()` of `app.js` is true
(`cubelessOf` of `shared/me.ts` for the parts: one rule, two spellings),
and every place that would read a Cube route asks it first.
Its guards are a second line:
the capabilities that Block 9 (D4-A) drops from a scoped user's role
already hide most controls that need a Cube,
and Block 10's route table (part 10e) refuses what the page no longer asks.
The page of such a user calls only these routes:
- `/healthz`, and the public sign-in routes (`/api/v1/login/…`);
- who is in and what is its own:
  `/api/v1/me` and everything under it (preferences, push, stays,
  the second factor, `password-mark`),
  `/api/v1/push/vapid` and `/api/v1/logout`;
- where the box is at home, `/api/v1/app-link`, as any user's page does,
  for "Open at home address" and its handover token (`/api/v1/me/handover`)
  (AP Apartments v1.5, D67-C;
  [A session taken to the home address](use/web-start.md#a-session-taken-to-the-home-address));
- for a maker, `/api/v1/users` and `/api/v1/users/{name}/…` of another's name;
  the own account's calls (My profile, the unlock's factor set-up, the sign-in's
  password change, the password dialog's first password and its list of
  providers, which reads the user's identities) go to `/api/v1/me/profile/…`;
- the apartment's: `/api/v1/apartments/{uid}/…` (its rooms, its ticket,
  its stream);
- the log and what settles it:
  `/api/v1/log`, `/api/v1/log/alerts`, its settle and `/api/v1/commands/{id}`;
- `GET /api/v1/update` only for a holder of `settings` or `update`.

It makes no request under `/api/v1/cubes` and none to `/api/v1/system`,
and takes no Cube's ticket:
- `loadCubes` keeps no Cube (`forgetCubes`:
  `state.cubes` and `state.found` empty, `state.serial` null), so the start,
  every poll, a stream's end and the apartment's view read no list,
  no Cube's rooms and no Cube's time zone;
- until who is in has been read, no user is known to be unbounded:
  a first read of `/me` that fails is tried again (2 s, doubling to 5 minutes),
  and no Cube route is read meanwhile;
- `connectCubeEvents` opens nothing and asks for no ticket:
  the apartment's stream (`connectAptEvents`) is the only stream it has;
- a read of who is in that finds the user bounded or unbounded meanwhile
  (the end of the stream of all Cubes reads it, and so does a `404` of the Cubes
  or of a ticket) closes that stream and forgets the Cubes,
  or reads them and opens the stream as the start does;
- System info and Cube settings are not offered:
  their entries in ☰ (`needs-cube-route`,
  hidden by `body.cubeless`) and their addresses,
  which show the home page instead (`PAGE_VIEWS`);
  `loadSystemInfo` and `loadAppLink` read nothing for it;
- the log is read through `/api/v1/log`, as under All Cubes,
  with no Cubes choice and no Cube to follow (`logAll` of `log/state.ts`);
- the apartment chosen is kept under keys of its own (`massimo.scopedApt`,
  `massimo.scopedAptName`, taken away at a sign-out), never under `massimo.apt`,
  which the next user on the page restores,
  and the Cube stored last (`massimo.serial`) stays for it;
- the home notice about a missing Cube is not shown.

What else would show a broken control is hidden:
Maintenance's Cube backups card and its Refresh now row (`needs-cube-route`),
and the room picker of the Apartments card, which reads the Cubes' rooms.
The Connect page of the app (`src/connect/`) cannot tell a bounded user
and need not: it asks `GET /api/v1/app-link` for every user.

The notification toasts of such a user come on the apartment's stream
(AP Apartments v1.5, Block 11: `on("notification")` of `connectAptEvents`,
the same `notifyToast`), those of the rooms of the apartment shown, its own
account's, and a Cube offline or back for a Cube holding a room of the
apartment (D63-B), which names no Cube and reads "Heating out of reach" or
"Heating back" (`notify.<kind>.scoped.*`); the "Heating out of reach" stays
until the heating is back, as a Cube offline does, kept under the keyed part of
the Cube that the event carries (`notifyToast(n, part)`, the part never a
serial) and taken back by the "Heating back" of the same part; the push's copy
(no part) shows nothing twice, and one that came first is taken the place of by
the stream's; the push's are not affected. A page that missed the "Heating
back" (the rule switched off, or a stream gap) keeps the message until it is
closed, as a guest has no read of the Cubes to take it back by.
What it loses is what came over the stream of all Cubes alone:
the log's live lines (the log's poll reads it every few seconds,
and on opening), a pairing, a restore's progress, and the header's Cube events.
The rooms follow the apartment's stream and the poll as before.

The tile's actions stay plain (`rooms.js`, `tiles.js`) and set `roomUI`,
which the tile follows:
a write running turns its button and keeps the others off,
a stepper value waiting to be sent shows with Save and Cancel.
The configuration (AP UiParts Block 8) is a part of the tile,
open while `roomUI`'s `config` says so:
`configuration.ts` keeps per room of its Cube, live,
the tab shown and the Copy tab's choice, kept across a close,
the configuration and the week programme as loaded with the programme's tag,
which a Send of the programme makes the one it sent,
reading what differs after it as **Make them match** does,
and the problem list that opens its tab loads again,
the result line and the write under way, and sends what each tab sends,
as `config.js` sent it; its tabs are `Tabs`, its fields `TextField`s,
`NumberField`s, `Select`s and `Switch`es with their drafts and their help,
the Copy tab's rooms and settings `Choices`, a move and a removal `Question`s,
each footer a `FormFooter`, the result line a `ResultLine`,
followed by Load the current programme where the programme changed elsewhere;
the week programme editor stays the element it is (`week-program.js`),
made once in an `Island`, its two resets in another.
Each tab but Copy, a command,
is a `useForm` (`useConfigForm` of `configuration.ts`) of the key
`cfgFormKey(serial, id, form)` of `store.ts`,
`<room>:cfg:<form>` under the room's `roomFormKey` beside the virtual thermostat's `:vwt`,
the form `room`, `temps` or `program`,
and on the Devices tab `valves` and `device:<radio address>`;
a write the Cube discarded or a device did not take leaves the stored values as they were,
so the form stays changed and failed;
its Cancel resets the form and closes (`cancelOf`),
and the programme's draft is the programme kept in its form's place,
a later load taking its place only where nothing of it differs or the user
loaded it again.
The room's own entry in the tile's problem list lists their `unsavedItems`
(`cfgFormKey(serial, id)`, `facts.ts`),
so the virtual thermostat's are listed once, under its own entry;
a click opens the tab from anywhere (`openForm`), by `openRoom` of `store.ts`,
which `openSettings` uses too and which keeps the request until the Cube's rooms
have loaded;
`loaded` forgets a device's form when the room no longer has the device.
A room's repairs and a device's Repair… are the shared `RepairBox`,
the room's opened from its tile's ⋯ by `toggleRepair`,
a device's from the Repair… item of its row's ⋯, its box under its row,
its listing offering the name its room's devices leave free;
the form that puts a device without a room into one is the shared `PutForm`,
over its own Cube's rooms, what it holds kept while it is open.
The menus are `Dropdown`s, their items `MenuItem`s, the problems a `Problems`,
the info and the cog `IconButton`s,
the holiday form's temperature a `Stepper` and its end a `DateTime`,
the deletion's question a `Question`, the line of a refused room a `Notice`,
the result lines `ResultLine`s, a device's badges `Badge`s with their `Age`,
its identifiers a `DeviceIds`,
the virtual thermostat's two settings a `Select` and a `TextField` with their
drafts (`useDraft`),
a `FormFooter` and a `ResultLine` that its `actionRunner` sets,
a `useForm` of the key `vwtFormKey(id)` (`store.ts`),
under the room's `roomFormKey(serial, id)` of `model/cube.tsx`,
which the room's configuration's tabs take keys under too:
`facts.ts` lists its `unsavedItems` in the row's and the tile's problem list (`vwtItems`),
`cubeEntry` those of every room of the Cube (`unsavedItems(roomFormKey(serial))`),
the row shows outside expert mode while `hasChanges` says so,
and `openSettings` (`store.ts`) chooses the Cube,
shows the rooms and keeps the request until that Cube's rooms have loaded;
`index.tsx` registers `loaded`,
which `loadRooms` of `app.js` calls after a load that went through and before
the rooms are drawn: it forgets a room's forms when the load,
from a Cube connected with its greeting,
no longer gives the room or its virtual thermostat (a Cube the server has
not greeted answers no rooms at all), and opens the settings asked for;
the Cubes' `index.tsx` forgets `roomFormKey(serial)` with the Cube;
the tile's result line is a `ResultLine` too.
System settings' lists of users, roles and sign-in providers (`ui/src/admin/`,
AP UiParts Block 10) are one directory for four regions of the guard,
Users, Roles, Capabilities for every role and Sign-in providers,
since they read each other's data and no region imports another:
the role choice reads the roles,
taking the read the roles card has under way where there is one
(`takeRoles` of `sendRoles.ts`),
a user's identities the enabled providers, a provider's role the roles.
`index.tsx` draws each into its card's body, `#sys-users-body`,
`#sys-roles-body`, `#sys-caps-body` and `#sys-providers-body`,
reads it each time System settings is shown, and registers `users` (`load`, `codeShown`),
of which My profile calls `users.load` after a change made there,
and Integrations after each of its changes (AP AccessEnds, D10);
`store.ts` holds the lists as the last load that went through gave them,
each panel's `open` by its item's key, each new item's form shown,
the message lines' outcomes and `reads`, the users' change counter,
at which an open user's panel reads its sessions, keys and identities again,
as every redraw of the plain list did; `sendUsers.ts`,
`sendRoles.ts` and `sendProviders.ts` what each reads and sends,
line for line as the plain scripts did, through an `actionRunner` per list;
`Users.tsx`, `Roles.tsx` and `Providers.tsx` the parts,
on a server without users the Users card a section of its own (`OpenServer` of
`Users.tsx`): the line,
an integration's users as rows with nothing to press (`OpenUsers`),
with Open Integrations (`showCard`),
Create the owner… (`askOwner` of `shared/owner.ts`, the focus given back to it),
and while the server is kept open its switch,
saved at once (`keepOpenOff` of `sendUsers.ts`), which stays in sight, off,
for that showing (`keptOff` of `store.ts`),
a user's sessions and keys and its identities the shared `Tokens`
and `Identities` (`shared/tokens.tsx`, `shared/identities.tsx`,
AP UiParts Block 13), drawn with this list's runner,
`reads` and its forms of an identity's change:
a panel a `Fold` with its `FoldHead`,
its settings form a `useForm` of the key `users:<name>` (an identity's change
`users:<name>:identity:<id>` under it), `roles:<key>` or `providers:<key>`,
its footer a `FormFooter` with Reset,
a user's menu ⋯ (`UserMenu`: Reset password…, Prepare 2FA…,
Reset 2FA…, Remove the password and Remove, each gated by `can()` and by
what the user and the session allow) is the `menu` of its `FoldHead` too, asking
through the panel's `useAskWhat` (one `useAsk` of ⋯'s button and what it asks) and
a `Question` in the panel's body; a target's `TargetMenu` (Test, Remove) the same,
its Test off while the form holds changes (`hasChanges`), `describedBy` the "Save
first" line; a key's ⋯ is a `Dots` in the first line of its row, its Remove asking
in the row;
a provider's and a role's Remove, and a role's Disable where it has users,
are items of the `Dots` that is the `menu` of the panel's `FoldHead`
(`ProviderMenu`, `RoleMenu`), asking through the panel's `useAsk`
and a `Question` in its body, and the item opens the fold first (`ui.open = true`),
so that the question has its place,
the new item's form under an `Adder` that has no button of its own,
the card's ⋯ holding the item that shows it (`cardMenu`),
a role's set and the capabilities a `Choices` of the class `cap-grid`,
inside the role's fold Capabilities (`roleUI`'s `capsOpen`, a `Foldable` that opens by
itself where the set holds an unsaved change or differs from the stored one,
and where the unsaved dialog opens the role), a user's New API key a `Foldable`
(`userUI`'s `keyOpen`; My profile's `profile.keyOpen`), both forgotten at a sign-out.
A user's new password, one's current one,
a provider's client secret and a key just made are a part's own state,
never a draft of the forms' store;
a load that went through forgets the forms of the users,
roles and providers it no longer gives; at a sign-out,
and for another user after a 401 (`MassimoParts.signedOut`), every list, panel,
new item's form and message is forgotten.
The log (`ui/src/log/`, AP UiParts Block 11) is drawn once into its section,
`section#logview`, the skeleton's alone, at the page's start (`log.mount`,
from `init`), and updated in place;
`index.tsx` hands the pages' store the log's address of its own (`ownAddress`:
`address.ts`' `logHash` and `readLogHash`,
the address unchanged to the character) and registers `log`,
which `app.js` and `header.js` call (the loads, the poll, the stream,
the Cubes' changes) and the UI tests read; `state.ts` holds `logState`,
a `live` object, the lines the API's events as plain objects;
`lines.ts` a line made of an event (`logLine`),
its type `LogEvent` the file's own,
since the API file has no schema of a log line (only `LogCursorBeyond`),
a summary's fields read by name as each kind has them;
`text.ts` the line's words; `store.ts` the reads (the first page,
the poll under All Cubes with `after=` and its 409, Older with its question,
a command's detail, the users, every Cube's rooms), the stream's live lines,
the matching, the choices' changes, `view` (the lines drawn, newest first,
followed in place: a new line on top, the oldest out,
worked out again only at a change of the choices or a load) and the scroll of
the lines' box: the first line in view, among those that stay,
put back where it stood as lines come in on top, the scroll kept at a full draw;
`choices.ts` the choices' options and the device chosen put right against the devices;
`alerts.ts` the open alerts, `logAlerts`, each with whether it is seen,
☰'s sign and the marks, and the settle;
under "open alerts" `store.ts` draws the alerts' lines (`openLines`)
in place of the log's;
`blocks.ts` the lines in blocks of about 200,
cut over the lines' own order (not over what the filter shows) and kept by the
lines' keys, so that a new line draws its block alone, not every line,
and a line keeps its block, and so its element, through any filter or load;
`index.tsx`' `signedOut`, which `MassimoParts.signedOut` calls,
forgets the log of whoever was in but its choices (UiParts D209),
and its `serverEvent`, which `MassimoParts.serverEvent` calls,
has a Cube's log shown read on from its newest line at the stream's `resync`,
once the page's own load or Older has ended (UiParts D208);
`Log.tsx` and `Line.tsx` the parts, with the markup,
classes and ids of the partial and the template they replace,
a line's alert and its command's detail read by the line itself.
A line keeps its key while it is the same event: its id with its Cube's serial,
a live line its count,
which a page loaded afterwards takes on for the same event, by its time,
kind and device, as the load decides which live lines it holds already.
The page's chrome says where they are unsaved (`ui/src/chrome/`,
AP UnsavedMarks Block 5), a region of its own drawn once as `parts.js` loads:
a section's pill in its `span.section-pill` beside the badges (`Cards.tsx`),
the forms it shows the beginnings of their keys in `data-forms`,
its entry's name the text key in `data-title`;
a ☰ entry's disk after its name (`Menu.tsx`,
the forms of each page in `chrome/pages.ts`:
System settings' `users roles providers integrations`; Cube settings' `cube`;
Personal settings' `profile scheme`);
☰'s badge at its bottom corner (`span.menu-badge`,
there while it holds a mark or a count):
its mark, the worse of the log's,
which the log's part (`ui/src/log/alerts.ts`) hands it as
`MassimoParts.chrome.log(unseen, open, tone)`,
and the forms' of every entry (`unsavedTone`),
named in ☰'s name and tooltip,
then the log's count, "2/5" or "5" (`LogCount`),
which its Log entry shows at its end too.
☰ and the header's page buttons are the chrome's too (AP UiParts Block 14,
`ui/src/chrome/Menu.tsx`),
drawn into the header's `nav#nav`: ↑, Rooms and ☰,
its first row Massimo's mark (the shared `Brand`) and the server's version,
which `header.js` hands it as `MassimoParts.chrome.version(v)`,
and its entries from the shared list of the pages of ☰
(`ui/src/shared/menupages.ts`), the pages' store (`ui/src/shared/pages.ts`) and
who is in (`ui/src/shared/me.ts`), worded by its `whoOf`,
as the personal page's row words it: Sign out or Forget key,
and whose Personal settings they are;
in the app App settings and This server's settings,
by its `appAppSettings` and `appServerSettings`, and Select server,
by `appConnect` of `login.js`, between two rules, one in a browser,
and Sign out by its `logout`,
which in the app shows the app's list by `appConnect`.
My settings (`ui/src/prefs/`,
AP UiParts Block 13) draws their rows into `#prefs-rows` as `parts.js` loads,
before `init` applies the settings; the rows read `state.settings`,
a `live` object of `shared/data.ts`, and `state.device`,
the settings kept for this device alone,
which `setSetting` and `storeDeviceOverrides` write as before,
so that a row follows its setting alone; no plain script calls it;
`rows.tsx` a row with its switch that keeps the setting on this device alone (`DevRow`),
`Settings.tsx` the rows: each saved as it is changed, the poll as it is left,
a poll being typed kept as a draft through the settings applied again (without
the "changed meanwhile" notice, which the plain field had not:
leaving the field for Take theirs would save it).
The Appearance card is drawn into `#appearance` the same way,
`theme.js` keeping `applyAppearance`, which `app.js` calls,
and the system's changes it follows: `Appearance.tsx` its rows,
its ⋯ in the column's cell at the right end of the title's row
(Customise…, Export, Import…, with the file input beside it),
the line of what came of them and the editor while it is open,
and beside the window's and the radio's choice their drawing as the page shows it (`Icon`,
`Sign`), drawn again by the icons' signal;
`theme.js` applies the choices to the page and writes into none of it;
`scheme.ts` the editor's state beside `theme.js`' `themeState.draft` and `base`,
signals of `shared/data.ts`, which the page applies as the draft changes,
and what Save as, Delete, Export and Import do; `Editor.tsx` the editor,
a `useForm` of the key `scheme`,
its changes the draft's colours and the name typed against the scheme it started from,
Save as a `SaveButton` beside the name, off while the editor holds no change,
Enter in the name saving only where it would (UiParts D204),
Reset putting both back, a hex field's text typed or refused kept by the field;
closing the editor drops the draft and forgets its form, and so does a sign-out.
Notifications (`ui/src/notify/`, AP UiParts Block 13) is a part alone,
drawn into `#notify-sec` as `parts.js` loads and read each time the personal
page is shown, the line emptied first, as `notify.js` read it;
it registers `notify` (`render`, `save`, `takeSave`, `sendNow`),
which `app.js` calls at a change of language,
`login.js`' `holdPushes` and `resumePushes` around a sign-in,
holding a save that waits and sending it again,
and its `logout` before the session ends;
`store.ts` holds the kinds with their defaults, the rules once read,
the devices, this browser's endpoint,
the name of this device typed and the line with whose outcome it shows;
`send.ts` what it reads and sends, line for line as `notify.js` did,
a read that finds a change of the rules waiting keeping the rules shown,
which that change sends; `Notify.tsx` the card: a device's ⋯ with its Remove,
a rule's switch,
saved a second after the last change,
its delay or threshold a draft of the rule shown with its limit,
taken as the field is left; a rule has no Save,
so the card has no marks (UnsavedMarks D6-A).
The rules are off until this session's first read has answered, so that a
change does not send the defaults over the rules the user has.
Sign out sends a change still waiting at once, under the user's own token,
as it sends the waiting settings (`sendNow`, UiParts D205);
for another user after a 401 `holdPushes` takes it and drops it,
for the same user sends it again.
At a sign-out, and for another user after a 401, the rules, the devices, the
name typed and the line are forgotten; an answer after it is dropped.
The toast and the service worker's language stay plain in `notify.js`.
My profile (`ui/src/profile/`, AP UiParts Block 13) is a part alone,
drawn into `#profile-sec` as `parts.js` loads,
for the user who is in names (`me` of `shared/me.ts`, `state.me` underneath,
which `applyCaps` of `login.js` writes at every read of who is in),
and read each time the personal page is shown, as `profile.js` read it:
the user (`GET …/me/profile`), the enabled providers where none are known yet,
then its sessions and keys and its identities,
and after every change made there the users again where the signed-in user may read them,
then My profile; `store.ts` holds the user as that read gave it, the providers,
`reads`, the link come back shown to confirm, Change password open,
the two message lines' outcomes and the API key marked, `marked`:
the pages' store hands `index.tsx` what the card's address holds after its `?`
as it reads an address, before the page is shown,
null for another address (`readCardAddress` of `shared/pages.ts`),
which sets the key `#profile?key=<id>` names, or none (`markKey`),
and asks the second factor's fold to start the setup for `#profile?factor`
(`askFactor`);
the first drawing of the keys after it brings its row into the middle of the
window and keeps it there for two seconds (`keysDrawn` of `Profile.tsx`,
`keepInView` of `shared/card.ts`), and the next page shown after that,
My profile again among them, takes it away (`viewshown`); in the app,
a key marked among those the last sign-in's `setToken` answered as revoked
(`signInRevoked` of `shared/app.ts`) is marked no more as the page is shown,
a toast naming it, and the app's status is read again then (`readApp`),
for the key of this device;
`send.ts` what it reads and sends through its runner,
the requests of `profile.js`, `linked.js` and `login.js`' `changeOwnPassword`,
in the order: the user, the providers where none are known yet,
then the sessions and keys and the identities together; `Profile.tsx` the parts:
the display name a `useForm` of the key `profile:name` and the own password one
of `profile:password`, each with Reset and Save by its state,
the password's three fields its part's own state,
never a draft and kept by no key,
the form's marks knowing only that a new password is typed,
the current one alone, as a password manager fills it in,
being none (UnsavedMarks D28); the shared `Tokens` and `Identities`,
the latter `quiet` and with the Link buttons after it,
and the link come back above it, its title taking the focus as it comes.
Another user signed in draws all of it from nothing: at a sign-out,
and for another user after a 401,
`MassimoParts.signedOut` sets who is in to null,
which takes the parts and what is typed in them away, and forgets the user read,
the link shown and the messages; an answer after it is dropped (`session.ts`);
the key marked stays, the page's address having named it.
No plain script calls it.
Integrations (`ui/src/integrations/`) is a part alone,
drawn into `#sys-integrations-body` and read each time System settings is shown;
no plain script calls it:
`store.ts` holds what it shows as the last loads gave it,
the newest read of each kind, a number per kind,
and per integration for its panel,
beside the session's dropping the answer of a read that a later one of its kind
was asked after, whether the LAN's answer has come (`seen`), each panel open,
each request closed, the message line and the readings of an approval again,
every 3 s in its first minute and every 15 s after,
stopped while the list is not visible (another page,
the card folded) and at a sign-out,
and started again by every load of the list that went through,
which says a key collected meanwhile, and what it sends;
`Integrations.tsx` its parts, the facts a `KvList`,
a request's maximum and an integration's a `Choices` under a legend,
of the class `integration-caps`,
an integration's name and its maximum each a `useForm` of the key
`integrations:<uuid>:name` and `:max`,
Acts as a `Select` with its draft beside Link,
Refuse a `useAsk` with a `Question` beside Approve,
Revoke the same, an item of the `Dots` in the panel's head
(`IntegrationMenu`), which opens a closed panel
and reads its users first, as its opening does;
a request's maximum has chosen at first what whoever approves has themselves,
of what an integration may have (AP SecondFactor, D108-C).
Apartments (`ui/src/apartments/`) is a part alone,
drawn into `#sys-apartments-body` and read each time System settings is shown
with `apartments`; no plain script calls it:
`store.ts` holds the apartments, the stays of those whose panel is open,
the Cubes with their rooms (for the picker and the rooms' names),
and the requests, a read of each kind dropped where a later one was asked
(and after a sign-out); the page does no zone arithmetic (D51-E; `zone.ts` is gone):
a stay's date and time typed are sent as one local text, the defaults 15:00 and 11:00
are constants of `Apartments.tsx`, and `shared/zones.tsx` only offers the zone names
(`ZoneList`, a datalist) and says whether a zone names a place (`zoneNamed`, the server's
rule); `Apartments.tsx` its parts, each apartment a `Fold`
whose head has a `Dots` (**Remove**, a `Question` of the kind warning),
the rooms and the stays `ListRow`s with their own ⋯, the room picker a `Picker`
with a group per Cube, the stay form's greyed button and items by `useTipOn`.
The Cubes' backups (`ui/src/backups/`) draw Maintenance's folds, Cube backups,
into `#backups-cubes`, when Maintenance is shown, and Cube settings' box,
Backup and restore, into `#cube-backup-body`, a box per Cube and place,
and registers `cubeChanged`, `restoreEvent` and `resynced`,
which `app.js` calls at a change of the Cube seen,
at the stream's restore events and at its resync;
`store.ts` keeps what a Cube has by its serial, live,
so that its boxes on both pages show the same: its list,
whether the server keeps it, the comparisons,
the restore shown and the one sent,
a running one shown as unseen at a resync (`app.js`'s resync handler calls `resynced`);
each box's message line and format by its place and serial; each fold open,
a single Cube's at first; the Cubes not served that keep backups,
as `GET /api/v1/backups/unserved` last listed them (`unserved`,
read at the page's showing and after a delete, not `state.found`);
and what it reads and sends; `Backups.tsx` the box,
a fold a `Fold` whose `FoldHead` has the Cube's sign `after` its serial,
a backup's actions a `Dots` of `MenuItem`s, the `menu` of its `FoldHead`,
its deletion a `useAsk` with a `Question` under it;
a restore's plan (`PlanBox`) has Send as the button of a `useAsk` with a warning `Question`
(AP Dropdowns v1.3, Block 14): Send stays drawn, off, while Yes is sent,
so that the question stays with it, and the plan's title is the `row` that takes the focus
once the restore is taken and Send has gone;
a Cube not served has a fold whose head has a `Badge` in place of the sign,
and a box drawn with `served` false.
Leaving the page (`ui/src/leaving/`) is a region of its own,
a dialog without a place in any page's region:
it is no part of the page's chrome, and no region imports another,
so it knows the forms only through `forms.ts`.
`index.tsx` draws a `FormsDialog` into `#leaving` at the end of the page as soon
as `parts.js` loads,
and adds its `beforeunload` and `pagehide` listeners only while `changedItems` has any,
removed once none has,
since a page with a `beforeunload` listener can lose the browser's back and forward cache:
at the prompt it counts the forms left (`leaveForms`),
and the dialog with Close comes `STAY_AFTER_MS` (a second) later where the page
is still there: a browser does not tell the page the user's answer,
and a page that is left runs on until the next one comes (a Pi 1 is slow to send it),
so the dialog shown at once would come on a page that is leaving;
`pagehide` takes back the dialog of a stay, and one that waits to come,
so that a page kept for the back button comes back without it;
once the last form is saved, reset or forgotten,
the dialog closes and a sign-out's question is answered as a sign-out;
it registers `signOut(label)`, which `logout` of `login.js` awaits first,
the dialog with Stay and the label of the page's own button,
resolving true at once where no form has changes, and `changes()`,
which `somethingOpen` of `header.js` asks,
so that a newer server's reload waits.
After a 401, the sign-in of `askLogin` forgets every form (`settleSignIn` of `login.js`,
which calls `forgetSession`, the page's part of `logout`,
and with it `MassimoParts.signedOut`) where the user who signs in is not the one who was,
by `/me`'s user or mode, before the reads that waited for it are sent again.
Moving inside the page (the pages' store, a choice of a Cube) unloads nothing,
so nothing asks there.
The sign-in is a region of its own (`ui/src/signin/`, AP UiParts' Block 14),
drawn once as `parts.js` loads and from then on by its signals:
its card into the skeleton's `<dialog id="login-dialog">`,
which `askLogin` of `login.js` shows, not modal, and closes;
`askLogin` hands the card the way to open on,
a provider's refusal and the sign-in it answers (`MassimoParts.signIn.open`),
the card empties its fields,
chooses the way and gives the focus in the drawing that follows, and each way,
the password, a key or the fingerprint,
sets the token and goes on to `finishSignIn`, which settles the sign-in,
closes the dialog and starts the page as the plain handlers did.
Each way, and a provider's button,
takes the card's opening and the session's number as it is used
(`opening` of `signin/store.ts`),
and after each answer acts only while both hold (AP LooseEnds, D44):
the same session, the same opening still the card's, open,
and not taken by a way that has set its token in it (`still`, `take`;
a provider's start takes none: it sets no token,
and a navigation it starts that leaves the page standing
leaves the opening to the other ways).
An answer that comes later writes no line, asks for no focus and sets no token;
a session it made is ended (AP AccessEnds, D2),
by `POST /api/v1/logout` with it (`endSession` of `login.js`),
and the app's bridge, which keeps the fingerprint's as `setToken` would,
is left with none where the page holds no token, as after a sign-out
(where it still holds a session, which only a script's close of the card leaves,
the app has ended that session already and keeps the fingerprint's, ended);
and a provider's address, which `startProvider` answers, is not opened.
The password's and the key's Sign in and the providers' buttons turn for a request
of their opening alone (`useBusy`'s epoch, the card's `opened`).
The login by fingerprint keeps the card working (`card.working`)
from its press until the card has closed,
and starts only while no other way's request of the opening runs:
the app ends the session it held as it keeps the fingerprint's,
so that a session another way made meanwhile would be ended under the page.
Its fields are not controlled (UiParts D210): no draw sets what a name,
a password or a key field holds, so that a password manager's fill stays;
they are read at the submit and emptied at each opening;
once the card has closed on a sign-in or a new owner (`done(true)` of `askLogin`,
`MassimoParts.signIn.closed(ok)`) and the page's first reads after it have settled,
answered or failed (`afterLogin`, `loadMeAndPreferences`,
`MassimoParts.signIn.settled`, `card.succeeded`), the password,
Again and the API key are emptied too,
and an eye that shows a password is hidden again;
the name stays until the next opening (AP LooseEnds, D13, D41-A,
which changes UiParts D210 and FirstOwner D43).
A refusal, Skip for now, Back to the page, Escape,
Keep it open and the app's Cancel empty nothing;
a card opened again before the reads settle has emptied its fields at the opening,
and nothing empties what is typed in it then.
The app's status of the login by fingerprint is read at each opening and after a
fingerprint refused (`app.ts`),
and with it the server the line above the title names (`Server.tsx`,
`serverOf` of `signin/app.ts`), its ⓘ closed at each opening;
the fingerprint's button and Sign in turn until the sign-in has settled,
and the button stays the same element while the system's prompt is open;
a login not kept shows its box, the focus on Try again,
and the sign-in waits for the choice.
The providers' list comes from `renderLoginProviders`,
the self-signed certificate's line from `renderTLS` of `header.js`;
a change of language draws the card's texts again and reads the providers no more.
A sign-out, and another user's sign-in after a 401 (`forgetSession` of `login.js`),
clears who is in for the plain code and for the parts in one turn (`state.me`,
then `MassimoParts.signedOut`, which raises the session's number first),
then forgets the settings that followed the user,
the lines saying a write was not sent, a Cube's panel,
the stream and the Cubes' data, shows the tiles,
and only then awaits the signed-out language's table (UiParts D211):
nothing of the user who left is drawn, shown, read or answered while it loads.
Every region drops an answer that comes after a sign-out:
it takes the session's number (`shared/session.ts`) before its request and writes, says,
reloads and sends nothing after it where the number has changed,
also no second request of its own after the first one's answer (a device's
settings and its name, a copy's programme after its settings,
a setpoint after the read of a preset),
as Blocks 10 to 13 built it and as the regions moved before them do since (UiParts D212):
the Cubes' pairing and rooms, a Cube's devices and the Cubes' actions,
a room's configuration, a device's detail and the virtual thermostat's settings,
the devices without a room,
a Cube's panel's writes (which stop at the next room), the repairs,
the form that puts a device into a room and the header's search for Cubes.
The plain loads hold the rule too: the Cubes (`loadCubes`, `loadTimeZone`),
the rooms (`loadRooms`, `refresh`), a device's detail (`deviceDetail`),
a tile's writes (`setpointRequest`, `setLock`, `deleteRoom`),
who is in (`loadMe`) and the settings (`loadPreferences`,
`pushPreferences`) take the number as `MassimoParts.session()` and ask
`MassimoParts.stillSession(n)` after the answer and after its error;
a late answer writes, draws and says nothing and still settles, the Cubes',
the rooms' and `refresh` to `false`,
which a plain chain tests before it goes on,
so that every awaiter's `finally` runs and nothing of the next session waits on
the one before; a part's awaiter asks its own session.
Two requests of the sign-in card take no number:
Create the owner (`Owner.tsx`) and Keep it open (`KeepOpen.tsx`) are bound to
the card's ask instead,
which is ended once and does nothing for an ask closed already (`done`,
`finishSignIn`), and they run on an open server,
where no sign-out ends a session and another user signs in only through this card,
which they themselves end in.
Create the owner needs no check of its opening either (AP AccessEnds, D1):
while it turns, `card.working` keeps every way out of the card off,
and `card.creating` keeps another request's 401 from turning the card,
so that only a script's close of the dialog could end its opening before its `setToken`.
Who is in (`shared/me.ts`) draws the open server's warning into `#open-banner-slot`.
The first owner's form is the sign-in card's other state (`Owner.tsx`),
which `loadMe` opens through `askLogin("owner")` (AP FirstOwner),
drawn once with the card and only hidden,
its fields not controlled as the card's;
the app's status of the login by fingerprint is read at each opening (`app.ts`),
for its switch;
its Create the owner turns until the card has closed,
through the app's keeping of the login and the read of who is in after it,
so that a second tap creates nothing (UiParts D213).
Keep it open… shows the card's other step in the form's place (`KeepOpen.tsx`,
the store's `card.ownerStep`):
the confirmation with the page's address to enter,
whose Keep it open writes `auth.keep_open`, reads who is in and closes the card,
the card's `card.working` keeping Back and Select server off meanwhile;
`keepAsk` and `keepBack` of `signin/store.ts` go there and back,
what is typed in both kept.
Start from a backup… shows the third step (`FromBackup.tsx`,
`card.ownerStep` `backup`) in place of both,
outside their one place of one height,
since what it shows grows with the backup;
`backupAsk` and `backupBack` go there and back, the key's field emptied,
a sign-out's `forgetCard` empties the whole step (`card.forgot`),
and `restoring` marks a restore sent,
so that the turn to the sign-in that follows the restart (`toSignIn`) says that
the backup's users sign in now.
Its requests take no session's number, as the card's other two:
they run on an open server,
`card.working` keeping every way out of the card off.
A part's place among plain siblings is an element of the class `part-slot`,
which takes no box of its own (`display: contents`),
so that the part's element is laid out as if it stood there itself.
`make ui` bundles it with esbuild, through esbuild's Go API (`tools/uibundle`,
a module of its own, its `README.md`),
into `ui/parts.js`: one classic script, minified, for ES2022,
with the vendored packages' licence comments at its end.
The page loads it after the plain scripts, whose globals a part calls.
git does not keep the bundle:
every target of the Makefile that compiles Go makes it first,
and so do the scripts of the UI suite, the LAN test and the store fixture,
CI and the Homebrew formula;
`go build` without it stops at the `go:embed` line of `ui.go`, which names it.
Preact 11.2.0 and @preact/signals 2.11.4 are vendored under
`third_party/preact/` (its `README.md`);
the bundler takes them from there and refuses any other import.
`make ui-check` type-checks `ui/src/` with `tsc --noEmit` (its `tsconfig.json`:
strict, the vendored types by `paths`),
then checks its hooks with Biome's two rules (`tools/ui-check/biome.jsonc`):
a hook at the top of a part's drawing,
never after an early return or in a branch,
and an effect that lists what it reads,
or says why not in a `biome-ignore` comment with its reason;
with the TypeScript and the Biome `tools/ui-check/` locks (its `README.md`),
and CI's job UI types runs it.
What a part reads from the API is typed by `ui/src/api.d.ts`,
one declaration per schema of `docs/api-v1-openapi.yaml`,
`Cube`, `Room` or `Device`, which a part imports with `import type`:
`make api-types` writes it (`tools/apitypes`, its `README.md`),
git keeps it, and `go test` fails while it does not follow the OpenAPI file.

Two tests hold the files of both kinds of region to the contract.
`TestUIFileHeaders`: every `ui/*.js` and `ui/*.css` opens with the SPDX line
and the copyright line, and every file under `ui/src/` with both as `//` lines,
then its `@file` header, which names its own path from the repository root
and says what the file is for.
`TestUINoHTMLInjection`: no script and no part puts markup into the page from a
string (`innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`,
`dangerouslySetInnerHTML`) or sets an inline handler (`setAttribute("on…")`,
an `on…=` attribute in `ui/*.html` or a partial),
and no part carries a `data-i18n`, which `applyI18n` would write over;
comments are left out, so that prose may name them.

`ui/connect.html` is a second page, the apps' (docs/app.md),
served at `/ui/connect.html` as it is, not assembled:
its markup, its templates and `<base href="../">`,
so that its URLs resolve as those of the page at `/`;
it loads `browser-probe.js` and `browser-check.js` in `<head>`, then `i18n.js`,
`components.js` and its bundle `connect-parts.js`, not `app.js`.
`go test ./internal/server` checks the ids and templates its modules look up
(`ui/src/connect.tsx` and `ui/src/connect/`, read as sources, the bundle being
minified) against it (`uiPageScripts` in `ui_test.go`) and its texts as the page's.

One file is not the project's: `ui/vendor/opaque.js`,
`@serenity-kit/opaque` as published, the OPAQUE client in WebAssembly,
which the sign-in needs and which the browser does not offer
(`ui/vendor/README.md` says which version, its licence and how to update it;
`ui/vendor/opaque.LICENSE-3RD-PARTY` the licence texts of the Rust crates in it,
which the credits carry and the page does not serve).
`components.js` imports it when a sign-in first needs it, not with the page,
for `login.js` and for the connect page's password ask (AP MobileApp, D162-A),
and the page's `Content-Security-Policy` allows WebAssembly to compile
(`'wasm-unsafe-eval'`) for it, the connect page's too;
`go test ./internal/server` checks the file's SHA-256.
Nor is the Preact the bundle holds, which `go test ./internal/server`
checks the same way (`third_party/preact/README.md`).
