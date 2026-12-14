# AP UiCleanup v1.0: One result line, clear headers

## TL;DR

Every result the web UI shows goes through one component with a flag for a ×
and one for a timeout, Change password says when the password was last changed,
and headers follow one model of levels.

- success: ×, gone after 10 s + 1 s per 12 characters, at most 30 s;
  error: ×, stays; state and hint: neither (D68-E)
- room tiles: 5 s → the same rule
- Change password → badge with the date (new column, migration 0203);
  done → a toast, the section closes (D67-A)
- headers: page, card, group, caption (from Dropdowns.D37-C)
- built here, not in Dropdowns (D69-A);
  what shares a file with Dropdowns' Blocks 20 or 21 waits for them
- open: D70 (level model), D71 (the date in Users),
  D72 (a standing error toast)

### Blocks

1. The store and the API keep the date a password was set
2. My profile: the date beside Change password, a toast and a closed section
3. One result component, and every result line is it
4. A toast takes its time from the result it says
5. The lines the plain scripts write
6. Errors drawn by hand
7. States and hints drawn by hand
8. One level model for headers

## Discussion

### What the owner asked for

Of Integrations' three plain titles (Dropdowns.D37-C):
"they should go on a list for an AP UI cleanup & consistency,
so that a clear structure of levels, groups and their headers is established
and used everywhere".

On 2026-12-14, with "PLAN+ UI Cleanup":

> `> Change password`
> * add a batch [badge] showing the date of the last change
> * once the password is changed:
>   * show a toast
>   * close the `<details>` section
> * which begs the question if it's confirmation message should be *below*
>   the `<details>` section, or in it's `summary`.
>
> general: confirmations are never going a way.
> should we make a double-tap on the message make it go away?

And on how confirmations go away:
"EVAL A+B with 30 seconds. make it a shared component with a flag for the x
and a flag for the timeout (0|undefined=no timeout, -1 = auto = depending on
length as you suggested). use this one component for every result shown in the
entire UI."

### What is decided

- **D67-A.** Once the section closes, the confirmation is neither below it nor
  in its title: a toast says it, and the new date badge is what remains.
  Not taken: D67-B, a line in the title beside the badge;
  D67-C, a line below the section.
- **D68-E.** One shared component, with a flag for the × and one for the
  timeout: 0 or nothing is no timeout, -1 is automatic,
  10 s plus 1 s per 12 characters, at most 30 s.
  It is D68-A (success lines go by themselves, errors stay) and D68-B (an × on
  each line) together.
  Not taken: D68-C, a double tap on the message (nobody finds it, it is often
  the phone's zoom gesture, and it has no keyboard way);
  D68-D, every success line stays 30 s and nothing uses the automatic time.
- **D69-A.** Built in this plan; Dropdowns ends with its Blocks 20 and 21.
  Not taken: D69-B, a Block 22 of Dropdowns.

The flags, shown to the owner, who did not object:

| What the line is | × | Timeout |
|---|---|---|
| a success | on | automatic |
| an error | on | none: it stays |
| a field's hint, "cannot load", "Restarting…" (a state, not a result) | off | none |
| a toast with a result | on | as for success or error |

A notification's toast keeps its own time.
Room tiles change too: their success lines last longer than today's 5 s and
get the ×.
The component pauses its time while the pointer or the keyboard focus is on the
line, keeps a closed line closed when the page draws again,
and gives the focus back to the control that caused the line when × is pressed.
The tick on a Save button and the "Copied" bubble are no result lines and stay
as they are.

With D67 the owner was told, and did not object:
no date of a password change is stored today, so the badge needs a new column
and a migration, set wherever a password is set;
an existing account shows no badge until its next change.

### Open decisions

- **D70. The levels of headers**
  - **A (recommended).** Four: page, card, group, caption
    (the table under "The level model").
    Every header on every page has a place in it, and a small title inside a
    form stays small.
  - **B.** Three: page, card, group; every title inside a card looks like a
    group.
    One look fewer, but the small titles inside forms and panels get the line
    above them, which makes a room tile's configuration heavier.
  - **C.** Only Integrations' three titles are made to match.
    Smallest, but not the structure "used everywhere" that was asked for.
- **D71. The date in System settings, Users**
  - **A (recommended).** Only My profile shows it, where it was asked;
    the API carries it for every user, so it can be shown later.
  - **B.** A user's panel shows it too.
    One more line in a full panel.
- **D72. A new toast while an error toast stands** (an error now stays until
  closed, and the page has one toast)
  - **A (recommended).** A newer result replaces it, as today: the user has
    just acted and has a new answer.
    A toast that is no result (a notification, the open-setup warning) shows
    for its time, and the standing error comes back after it.
    An error is not lost unread to something that arrives by itself.
  - **B.** Any newer toast replaces it, as today.
    Nothing to build, but a notification can take an unread error away.
  - **C.** Toasts stack, each with its ×.
    Nothing is replaced, but on a phone they cover the page,
    and the menus and Back need rules for a pile.

## Analysis

Read on `origin/main` of 2026-12-14, "merge(ServerTrust/Block-2): One key file,
identity.key, holds the box's identity (#742)".
Paths below are under `internal/server/ui/` where they start with `src/` or name
a page file.

### The password's date

No column holds it.
`users.updated_at` moves with every change of a user (name, role, disabled),
so it cannot stand for it.

Every path that sets or removes a password:

| What happens | Store | Reached by | The date |
|---|---|---|---|
| A new user with a password | `addUser` (`AddUser`, `AddOpaqueUser`, `AddFirstOwner`, `AddFirstOpaqueOwner`, `AddCommandUser`) | `POST /api/v1/users`, the first owner, `massimo user add` | set |
| A new user without one | `addUser` (`AddCodeUser`, `AddCommandCodeUser`, `Bootstrap`); the inserts of `identities.go` and `integrations.go` | a user given a one-time code, the owner made for the server's token, a provider's user, an integration's | none |
| Set or changed, one's own or another's | `SetPassword`, `SetOpaqueRecord` | `PUT /api/v1/users/{name}` | set |
| Set on the command line | `SetPasswordOpaque` → `SetOpaqueRecord` | `massimo user passwd` | set |
| Chosen at a one-time code's sign-in | `writePassword` (`FinishCodeSignIn`) | `POST /api/v1/login/second` | set |
| Renamed with a password | `RenameUser` | `massimo user rename` | set: the password is typed again, and the server cannot know that it is the old one |
| Renamed without one | `RenameUser` | `massimo user rename -no-password` | cleared |
| Removed | `SetPassword` with an empty one, `SetKeyOnly`, `GivePasswordCode` | one's own or an integration user's removal, Reset password's Key only and new one-time code, `massimo user passwd -code` | cleared |
| Hashed again at sign-in, newer parameters | `rehash` | a password sign-in | unchanged: it writes `password_hash` alone |
| Moved from version 1 to 2 at sign-in | `SetOpaqueRecord` | `login.js` `upgradePassword`, a `PUT` with the proof the sign-in answered | unchanged, which needs the change below |

A restored server backup brings the column back with the database.

**The upgrade at sign-in.**
Today the server cannot tell it from a change:
it is a `PUT` of a record with a proof,
the same form as one's own change with a proof of the password dialog.
So the proof that the sign-in issues for the upgrade is marked
(`passwordProof` in `opaque_api.go`), and a `PUT` that redeems a marked proof
writes the record and leaves the date.
A client that used such a proof to set another password would keep the older
date on its own account; the date informs and guards nothing.

**The column.**

- `users.password_changed_at TEXT`; NULL where the user has no password,
  or has one set before this release.
- Migration `0203_password_changed_at.sql` with its `.down.sql`,
  the next number of `main`'s block for 0.19 (0200 to 0202 are taken;
  AP Apartments plans 03xx; no plan on any local or remote branch names 0203).
- `-- min_reader: 202`, unchanged, as it adds a nullable column.
  The limit: a binary of 202 writes passwords without it, so after a rollback
  and back, a password changed meanwhile shows the older date.

**The API.**
A user carries `password_changed_at` (a date-time, absent where NULL),
in `GET /api/v1/me` and in the users routes (`userView`, `login_api.go`).

**The badge.**
It stands in the fold's summary beside "Change password":
"changed 14.12.2026", the date in the page's language with its year,
the date and time as its tooltip.
No date, no badge.
A user with keys only reads "Set password" there, without one.

**Today after a change.**
`changePassword` (`src/profile/send.ts`) says "Password changed." in
`#me-password-msg`, which nothing takes back, and the section stays open.
With D67-A: a toast, the section closed, the focus on its title;
a failure stays in the line of the open section.

### Result lines today

- **One part, 48 uses.**
  `ResultLine` (`src/shared/badge.tsx`) draws an outcome `{text, ok}`.
- **Times today.**
  5 s on room tiles, rows that save at once, New batteries and unlisted devices
  (`RESULT_FADE_MS`); no end at all on the settings cards;
  10 s for a toast (8 and 15 s for "Search for new Cubes", 30 s for the
  open-setup warning, 10 s for a notification).
- **Plain scripts** write seven elements with `showResult` (`components.js`),
  and `connect.js` sends 34 of its results to toasts.
- **By hand:** 20 error lines and the states and hints listed below have their
  own markup.
- **The longest result text** is `connect.loginOffLeft`: 243 characters in
  German (English 211, French 236, Italian 234, Dutch 229, Polish 241).
  The automatic time is 13 s for 40 characters, 20 s for 120 and 30 s for 243.

### The component

`src/shared/result.tsx`, new, under `shared/` so that the app's bundle has it.

- `Result` takes the outcome, `x`, `timeout`, the element's id, class and role,
  `kept`, and what stands beside the text (a Reload button, a rule's sign).
- `timeout`: 0 or nothing, none; -1, automatic:
  10 000 ms plus 1000 ms for every full 12 characters of the text,
  at most 30 000 ms; a positive number, that many milliseconds.
- `x`: a button without text of its own, named "Close" (`action.close`,
  there in six languages), so that a line's text stays its message;
  24 px or more to press, without making the line taller.
- The time starts when the line is first drawn and stops while the pointer or
  the focus is on the line.
- The time run and "closed" are kept with the outcome object.
  A redraw, or the line drawn in another place, neither restarts the time nor
  brings a closed line back; a new outcome with the same words is a new line.
  So a success or an error must be one stored object.
  It is in every source but one: a restore plan's result
  (`src/backups/Backups.tsx`) is built anew at each drawing, and Block 3 makes
  it one object a run.
  The other outcomes built while drawing are hints and states,
  which have neither × nor time.
- × gives the focus to the control that caused the line:
  the runner notes it when it starts, a line made otherwise notes the control
  last used when first drawn;
  where that control is gone, the title of the line's card takes it.
- A screen reader is told the text: the role `status` or `alert` sits on it,
  the × beside it.

`ResultLine` stays the one call and picks the flags from the outcome:
`ok` → × and automatic; not `ok` → × and none; `state`, a new mark on an
outcome for a state or a hint → neither.
So of the 48 uses only the states and hints change.
`fader`, the runners' `fade` and the four 5 s fades go,
as the component owns the time;
`RESULT_FADE_MS` stays for the Save button's tick (`shared/forms.ts`).
Plain scripts reach the component as `MassimoParts.result`,
and a toast takes the same time, pause and focus rules.

One outcome said twice closes as one:
My profile says a failure in its line and in a toast (MobileApp.D104-A),
and the × of either closes both.

### Inventory

Classes: **S** a success, **E** an error or a refusal (both × and, for S, the
automatic time), **St** a state, **H** a field's hint (both neither).

**The 48 `ResultLine` uses** (all move in Block 3):

| # | Place | Line | Class | Beside the move |
|---|---|---|---|---|
| 1 | `src/admin/Providers.tsx:257` | `#providers-msg` | S, E, St | the failed load is marked state (`admin/index.tsx`) |
| 2 | `src/admin/Roles.tsx:322` | `#roles-msg` | S, E | |
| 3 | `src/admin/Users.tsx:756` | `#users-msg` | S, E | |
| 4 | `src/admin/Users.tsx:772` | `#users-msg` | S, E | |
| 5 | `src/backups/Backups.tsx:170` | `.restore-result` | S, E, St | one object a run; "running" and "nothing to restore" marked |
| 6 | `src/backups/Backups.tsx:235` | `.backup-msg` | S, E | |
| 7 | `src/connect.tsx:165` | `.server-take-on-msg` | E | app |
| 8 | `src/connection.tsx:167` | `.server-msg` | E | app |
| 9 | `src/cubes/Pairing.tsx:47` | `.pair-result` | S, E | |
| 10 | `src/cubes/Pairing.tsx:117` | `.pairing-msg` | S, E | |
| 11 | `src/integrations/Integrations.tsx:108` | register form | H | marked |
| 12 | `src/integrations/Integrations.tsx:510` | `#integrations-msg` | S, E | |
| 13 | `src/maintenance/Maintenance.tsx:69` | `#announce-msg`, kept | S, E | 5 s fade goes |
| 14 | `src/maintenance/Maintenance.tsx:118` | `.refresh-result`, one a Cube | S, E | |
| 15 | `src/maintenance/Maintenance.tsx:224` | `#reboot-msg` | S, E | |
| 16 | `src/maintenance/Maintenance.tsx:268` | `#settings-reload-msg` | S, E | |
| 17 | `src/notify/Notify.tsx:149` | `#notify-msg` | S, E, St | the failed load is marked |
| 18 | `src/prefs/Appearance.tsx:114` | `#scheme-msg` | S, E | |
| 19 | `src/prefs/Editor.tsx:116` | `#scheme-hex-msg` | H | marked |
| 20 | `src/profile/Factor.tsx:316` | `#me-factor-msg` | S, E | |
| 21 | `src/profile/Profile.tsx:169` | `#me-password-msg` | E | its success is a toast (Block 2) |
| 22 | `src/profile/Profile.tsx:286` | `#profile-msg` | S, E | with its toast (Block 4) |
| 23 | `src/rooms/Config.tsx:326` | `.tile-result` | S, E, St | progress, "program changed" and failed loads marked |
| 24 | `src/rooms/Devices.tsx:282` | `.tile-result`, virtual thermostat | S, E, St | the failed load is marked |
| 25 | `src/rooms/Devices.tsx:393` | `.battery-result` | S, E | 5 s fade goes |
| 26 | `src/rooms/House.tsx:349` | `.tile-result` | S, E, St | "sending" and "no room" marked |
| 27 | `src/rooms/SetValue.tsx:224` | `.set-msg` | H | marked |
| 28 | `src/rooms/Tile.tsx:379` | `.tile-result` | S, E, St | "waiting" marked, 5 s fade goes |
| 29 | `src/serverbackups/Backups.tsx:308` | `.sb-backup-msg` | S, E | |
| 30 | `src/serverbackups/Card.tsx:62` | `#sb-msg` | S, E | |
| 31 | `src/serverbackups/Card.tsx:63` | `#sb-restored` | S, E | |
| 32 | `src/serverbackups/Keys.tsx:237` | `#sb-keys-msg` | S, E | |
| 33 | `src/serverbackups/Restore.tsx:113` | `#sb-restore-msg` | E | |
| 34 | `src/serverbackups/Restore.tsx:206` | `#sb-restore-msg` | E | |
| 35 | `src/serverbackups/Restore.tsx:229` | `#sb-restore-msg` | E | |
| 36 | `src/serverbackups/Targets.tsx:436` | `.sb-target-msg` | S, E | |
| 37 | `src/serverbackups/Targets.tsx:657` | `#sb-targets-msg` | S, E | |
| 38 | `src/shared/put.tsx:204` | `.pair-result` | S, E, St | "no rooms" and "putting" marked |
| 39 | `src/shared/repair.tsx:504` | `.repair-name-note` | E | |
| 40 | `src/shared/steps.tsx:110` | a row's line, kept | S, E | 5 s fade goes |
| 41 | `src/shared/username.tsx:119` | `.field-hint` | H | marked |
| 42 | `src/signin/Card.tsx:353` | `#login-providers-error` | E | |
| 43 | `src/signin/Card.tsx:381` | `#login-error` | E, St | "new box: sign in" marked |
| 44 | `src/signin/Card.tsx:397` | `#login-code-error` | E | |
| 45 | `src/signin/Card.tsx:417` | `#login-key-error` | E | |
| 46 | `src/signin/FromBackup.tsx:508` | `#new-box-msg` | E, St | "restarting" marked |
| 47 | `src/signin/KeepOpen.tsx:89` | `#keep-open-msg` | E | |
| 48 | `src/signin/Owner.tsx:279` | `#setup-msg` | E | |

**Written by the plain scripts** (Block 5):

| Element | Written by | Class |
|---|---|---|
| `#message` | `app.js`, `rooms.js`, `login.js`, `src/signin/failed.ts`, `src/log/alerts.ts`, `src/log/store.ts`, the unlisted runner where its tile is hidden | S (room deleted), E, St (cannot load) |
| `#cubes-msg`, `#cube-page-msg` | the runner of `src/cubes/send.ts` | S, E |
| `#unlisted-msg` | the runner of `src/rooms/Unlisted.tsx`; 5 s fade goes | S, E |
| `#add-msg` (app) | `connect.js` | H |
| `#app-msg` (app) | `connect.js` | E |
| `p.server-msg` of a server's panel (app) | `connect.js` `lineOf` | E |

**Toasts** (Block 4):

| Said by | Today | Class | Then |
|---|---|---|---|
| `connect.js` `say`, 34 calls (app) | 10 s | S, or E where `bad` | S automatic, E stays |
| `src/header/send.ts`, "Search for new Cubes": found or none | 8 s, Show | S | automatic (10 s or more) |
| `src/header/send.ts`, "Search for new Cubes": failed | 15 s | E | stays |
| `src/profile/send.ts`, My profile's failures | 10 s | E | stays |
| `src/profile/index.tsx`, a key revoked at sign-in | 10 s | S | automatic |
| `src/signin/Owner.tsx`, setup done | 10 s | S | automatic |
| `src/signin/Owner.tsx`, the server is still open | 30 s, Show | no result | 30 s, as today |
| `notify.js`, a notification | 10 s | no result | 10 s, as today |
| Block 2's "Password changed." | (a line) | S | automatic |

**Drawn by hand** (Blocks 6 and 7):

| Place | Class | Block |
|---|---|---|
| `src/shared/passwordask.tsx:247, 310, 354, 422` | E | 6 |
| `src/shared/second.tsx:292, 349, 383, 428` | E | 6 |
| `src/profile/Factor.tsx:88, 122`; `src/shared/factor.tsx:113` | E | 6 |
| `src/signin/Unlock.tsx:261, 282` | E | 6 |
| `src/signin/Card.tsx:404`; `src/signin/FromBackup.tsx:505` | E | 6 |
| `src/serverbackups/Restore.tsx:57, 261` | E | 6 |
| `src/shared/repair.tsx:363, 425` | S, E | 6 |
| `src/software/Ask.tsx:83` | E | 6 |
| failed loads: `src/rooms/Config.tsx:211, 259, 315`; `src/sysinfo/SysInfo.tsx:286`; `src/sysinfo/Credits.tsx:108`; `src/serverbackups/Card.tsx:61`; `src/shared/tokens.tsx:666`; `src/shared/identities.tsx:367` | St | 7 |
| a stored backup's own error: `src/serverbackups/Backups.tsx:161, 292` | St | 7 |
| restart and progress: `#sb-restart` (`Card.tsx:65`), `#sb-restore-restart` (`Restore.tsx:244`), Maintenance's restart, `#reboot-text` and `#settings-file-text`, Software's `#update-text` and `#update-helper`, the pairing countdown (`Pairing.tsx:110`), `#notify-device-state`, the app's `#found-state` and `#core-status` | St | 7 |
| hints: `src/shared/field.tsx:142`; `src/shared/password.tsx:623, 1093` | H | 7 |

**No result lines**, and left as they are:
the lasting warnings (`Notice`, `.notice`, `#home-notice`,
the warnings about a choice in Restore, Targets and keys, the app's
`#add-warn`), the Save button's tick, the "Copied" bubble,
and `#boot-error`, which shows where the parts may not have loaded.

### Headers today, by level

| What | Element today | Where |
|---|---|---|
| The product's name | `h1` | both top bars |
| A page's title | `h2` | `src/chrome/Bar.tsx`, `src/log/Log.tsx`, the house (`src/rooms/House.tsx`), the app's Servers |
| A card's title, with its fold button | `h3` | the 12 card partials, My profile, My settings, Notifications |
| A tile's title | `h2`, the page title's level | room tiles (`src/rooms/Tile.tsx`), "Devices without a room", the app's "Run the server on this phone" |
| A section of the app's page | `h3` | "On this network" |
| A group's title (`GroupTitle`, muted, a line above) | `h3`, the card's own level | Notifications (3), Sessions and keys, Linked accounts, Appearance's columns, the server backups' Backups, Targets and Keys |
| A plain title | `h4`, in several looks | Integrations (users, waiting, found), Update history, the radiators and devices of a room's configuration, a choice list beside All and None, the week program's day copy, the app's server panel (2) |
| The repair box and its entries | `h3`, `h4` | `src/shared/repair.tsx` |
| No header | a fold's summary (Change password, Second factor, New API key, a role's Capabilities), a panel's name, a row's label (`p.action-title`) | |

A dialog, the scheme editor, the app's server panel and the sign-in card are
each a page of their own, with their own titles.

Page by page:

| Page | Cards and tiles | Groups, titles and folds inside |
|---|---|---|
| Rooms | the house, the room tiles, "Devices without a room" | a tile's configuration (radiators, devices, the copy's choice lists, the week program), the repair box |
| Log | the log's one tile | none |
| My pages | My profile, My settings, Notifications | groups: Sessions and keys, Linked accounts, Appearance's columns, Notifications' three; folds: Change password, Second factor, New API key |
| System settings | Cubes, Users, Sign-in providers, Integrations, Roles, Capabilities | Integrations' three plain titles; in a user's panel Sessions and keys and Linked accounts; the repair box; a role's Capabilities fold |
| Maintenance | Software update, Maintenance, Limits, Server backups, Cube backups | Update history; the groups Backups, Targets, Keys; a restore's steps |
| Cube settings | the Cube's panel, Cube backups | the repair box |
| System info | one tile without a head | folds: Store, Configuration, Credits |
| The app's page | "On this network", "Run the server on this phone" | the server panel's "Server" and "Certificate" |

### The level model (D70-A)

| Level | What it titles | Element | Look |
|---|---|---|---|
| Page | a page | `h2` | the page bar's title |
| Card | a section of the page that folds or stands alone, a tile included | `h3` | the cards' titles of today |
| Group | a titled part of a card | `h4` | today's group title: muted, 1rem, 600, a line above |
| Caption | a small title over a list or a set of fields, in a group, a panel or a form | `h4`, inside a group `h5` | one look: 0.9rem, 600, no line |

No level is skipped, and each level has one look.
Folds' summaries, panels' names and row labels stay what they are.
A dialog keeps its title and its step titles;
a caption inside it takes the caption's look.

Where today's pages differ:

1. Group titles are `h3`, the card's level.
2. Integrations: "Waiting" and "Found" stand in the card, so they are groups;
   the users inside a panel are a caption.
3. Update history stands in its card: a group.
4. The repair box stands inside a card (Cubes, a room tile):
   its title is a group, its entries' names captions.
5. Captions have several looks.
6. Room tiles, "Devices without a room" and the app's server tile are `h2`:
   they are cards.

### Dropdowns' Blocks 20 and 21, and the app

Block 20 (the password box leaves the browser's top layer) is built and not
merged; Block 21 (the dice, Key only, Linked accounts' help) is not started.

| Block here | Waits for | Shared files | The app's page changes |
|---|---|---|---|
| 1 | nothing | `users_api.go`, which Block 21 changes elsewhere | no |
| 2 | nothing | language files | no |
| 3 | nothing | `style.css` | yes |
| 4 | Block 20 | `components.js` | yes |
| 5 | Block 20 | `components.js`, `connect.html` | yes |
| 6 | Block 20 | `shared/passwordask.tsx` | yes |
| 7 | Block 21 | `shared/password.tsx` | yes |
| 8 | Block 20 | `connect.html` | yes |

The app bundles `src/shared/` through `src/connect.tsx`
(`tools/uibundle/guard.go`, run by `make ui`),
so what Blocks 3 to 8 change reaches the app with its next build.
AP ServerTrust's open blocks change `connect.js` too.

## Implementation Plan

Each block is one pull request into `main`, built by a Sonnet sub-agent on a
branch from `origin/main`, with the blocks it needs merged;
an Opus sub-agent reviews its diff before the push.
Every block carries its texts in all six languages, its part of the
documentation and, where a user sees a change, a fragment under
`CHANGELOG.d/0.19/`.
Commits are signed, cite `AP UiCleanup v<X.Y>, Block <n>` and end with
`Assisted-by:` alone.
Locally the focused Go tests and the new and changed UI test files run,
the latter in the four cases (390 and 1100 px, English and German);
the whole suites are CI's.
Where a block touches `src/`, its verification includes `make ui`,
`make ui-check`, `go test ./tools/ui-test/idioms/`,
`go test -run 'TestUI|TestParallelOrListed' ./internal/server/`,
and CI's Android job where `src/shared/` changed.

### Block 1: The store and the API keep the date a password was set

Waits for nothing.
Changes `internal/store/` (the migration and its down part, `store.sql`,
`users.go`, `opaque.go`, `codepassword.go`),
`internal/server/` (`login_api.go`, `opaque_api.go`, `users_api.go`),
`docs/store.md`, `docs/api-v1.md`, `docs/api-v1-openapi.yaml`
and the generated `src/api.d.ts`.

1. Migration `0203_password_changed_at.sql`: the column, `-- min_reader: 202`;
   `0203_password_changed_at.down.sql` drops it;
   `store.sql` is written again by its test.
2. Every writer of the table "The password's date" sets, clears or leaves the
   date as it says; `store.User` reads it.
3. The upgrade: the proof issued at a sign-in for a version 1 user is marked,
   and the `PUT` that redeems it writes the record through a store call that
   leaves the date.
4. `password_changed_at` in `userView`, the OpenAPI schema, `docs/api-v1.md`
   and, by `make api-types`, `src/api.d.ts`.
5. `docs/store.md`: the column in the `users` table, and what 0203 does,
   its limit after a rollback included.
6. Fragment `Added/claude-uicleanup-password-date-api.md`.

**Verification**

- A store test with one case for each row of the table,
  the rehash included.
- A server test: the upgrade's `PUT` leaves the date NULL;
  one's own change sets it; `GET /api/v1/me` carries it.
- The migration tests on the released stores, the down part, `TestStoreSQL`
  and the check of `tools/apitypes`.

### Block 2: My profile: the date beside Change password, a toast and a closed section

After Block 1.
Changes `src/profile/Profile.tsx` and `send.ts`, `src/shared/time.ts`
(a date without a time), the six language files, `docs/ui.md` ("My profile")
and one UI test file.
D71 decides whether `src/admin/Users.tsx` shows the date too;
as recommended it does not.

1. The badge in the fold's summary, its date and tooltip as under "The badge";
   none without a date.
2. A change taken: a toast with today's words ("Password set." or
   "Password changed."), the section closes, its fields are empty,
   the focus goes to its title, and no line is left.
3. A change refused: the line in the open section, as today.
4. The text `me.passwordChangedOn`, "changed {date}", in six languages.
5. Fragment `Added/claude-uicleanup-password-date.md`.

**Verification**

- The UI test, in four cases: no badge for a user with keys only;
  set a password → toast, section closed, focus on its title,
  badge with today's date; a wrong current password → the line,
  the section open, no toast.

### Block 3: One result component, and every result line is it

Waits for nothing.
Changes `src/shared/result.tsx` (new), `badge.tsx`, `action.ts`,
`question.tsx`, `src/rooms/index.tsx`, `Devices.tsx`, `Unlisted.tsx`,
`rooms.js`, the sources marked in the table of 48, `style.css`, `docs/ui.md`
(the shared parts) and UI tests.

1. `Result`, as under "The component".
2. `ResultLine` takes its flags from the outcome; `Outcome` gets `state`;
   `MassimoParts.rooms.result` passes the mark on for "waiting".
3. The states and hints of the table are marked.
4. `fader`, the runners' `fade` and their uses go.
5. Fragment `Changed/claude-uicleanup-result-lines.md`:
   "A success line goes by itself, an error stays, and each has a ×."

**Verification**

- `tools/ui-test/test_result_line.py`, in four cases, with the page's clock:
  a success goes after its automatic time and not before;
  an error stays; a hint has no ×; the pointer and the focus hold the time;
  a closed line stays closed after a redraw; × gives the focus back;
  a room tile's "waiting" stays until the outcome.
- The tests that pin 5 s (`test_limits.py`) say the new time.
- At 390 px a tile with a result is checked for its height and the × to press.

### Block 4: A toast takes its time from the result it says

After Block 3 and Dropdowns' Block 20.
Changes `components.js`, `src/header/send.ts`, `src/profile/send.ts`,
`src/signin/Owner.tsx`, `connect.js`, `docs/ui.md` and UI tests.

1. `showToast` takes its time from the component's rules:
   an error none, another result the automatic one;
   a time in milliseconds only for what is no result.
2. The toast stops its time under the pointer and the focus,
   and its × gives the focus back.
3. A new toast and a standing error as D72 decides;
   as recommended, a result replaces it and it comes back after any other.
4. Signing out drops the toast and a held error.
5. My profile's failure in line and toast closes as one.
6. Fragment `Changed/claude-uicleanup-toasts.md`.

**Verification**

- UI tests: an error toast stays and closes by ×; a success goes;
  a notification over an error gives the error back (D72-A);
  sign-out leaves no toast for the next user.
- The connect page's tests and those that wait for a toast to go.

### Block 5: The lines the plain scripts write

After Block 3 and Dropdowns' Block 20.
Changes `components.js`, `src/shared/result.tsx`, `src/index.ts`,
`src/connect.tsx`, `app.js`, `rooms.js`, `connect.js`, `docs/ui.md` and
UI tests.

1. `showResult` hands the element to `MassimoParts.result`,
   with a mark for a state or a hint;
   before the parts have loaded it writes as today.
2. The seven elements of the table get their flags.
3. `app.js` still takes back its "not sent" lines,
   and a line closed leaves that list.
4. Fragment `Changed/claude-uicleanup-page-lines.md`.

**Verification**

- UI tests: a deleted room's line goes; a failed one stays and closes;
  "cannot load" has no ×; a reconnect still drops "not sent";
  on the app's page a failed save stays.

### Block 6: Errors drawn by hand

After Block 3 and Dropdowns' Block 20.
Changes the files of the table's Block 6 rows.

1. Each becomes `Result` with × and no time,
   keeping its id, classes and `role="alert"`.
2. Where a line stands empty in the page until it is needed, it stays so
   (`kept`).
3. Fragment `Changed/claude-uicleanup-error-lines.md`: "Errors have a ×."

**Verification**

- The tests of these dialogs and forms stay green;
  the four cases show a × on a dialog's error that neither moves its buttons
  nor takes the dialog's focus from its fields.

### Block 7: States and hints drawn by hand

After Block 3 and Dropdowns' Block 21.
Changes the files of the table's Block 7 rows.

1. Each becomes `Result` with neither × nor time.
2. No look and no behaviour changes; no text, no fragment.

**Verification**

- `make ui-screenshots` of the pages concerned show no difference;
  the existing UI tests stay green.

### Block 8: One level model for headers

After D70 and Dropdowns' Block 20.
Changes `src/shared/grouptitle.tsx`, `repair.tsx`, `choices.tsx`,
`src/integrations/Integrations.tsx`, `src/software/Software.tsx`,
`src/rooms/Tile.tsx` and `ConfigDevices.tsx`, `week-program.js`,
`partials/unlisted.html`, `connect.html`, `connect.js`, `style.css`,
`docs/ui.md` (a new section, "Headers and their levels") and UI tests.
The text below is D70-A.

1. `GroupTitle` is an `h4`.
2. "Waiting", "Found", "Update history" and the repair box's title are
   `GroupTitle`s.
3. One class for captions, one look; the remaining plain titles take it,
   `h5` inside a group.
4. The tiles of the Rooms page and the app's server tile are `h3`,
   looking as today.
5. Fragment `Changed/claude-uicleanup-headers.md`.

**Verification**

- `tools/ui-test/test_headings.py`, in four cases: on every page no level is
  skipped, every card's title is an `h3` and every group's an `h4`.
- The tests that look for `h3.group-title` or `#update-history h4` follow.
- Screenshots of System settings, My profile, Rooms and the app's page.

### Build order and bases

| Order | Block | Base |
|---|---|---|
| 1 | 1 | `origin/main` |
| 2 | 2 | `origin/main` with Block 1 |
| 3 | 3 | `origin/main`, independent of 1 and 2 |
| 4 | 4, 5, 6 | `origin/main` with Block 3 and Dropdowns' Block 20; 4 before 5, both change `components.js` |
| 5 | 8 | `origin/main` with Dropdowns' Block 20 |
| 6 | 7 | `origin/main` with Block 3 and Dropdowns' Block 21 |

A block that shares a file with one still open merges `main` after it.

### Who is told

Once, when building starts, one message each:

- session "MobileApp, Block 8", whose plan asks to be told before the server
  page's shared code changes (`src/shared/`, `src/profile/`, `src/signin/`,
  `components.js`, `login.js`, `app.js`);
- AppPages' session: the app's connect page and its bundle change
  (Blocks 3 to 8);
- the session that builds AP ServerTrust: Blocks 4, 5 and 8 change
  `connect.js`.

### Open points

1. After a rollback to a binary of 202 and back, the date can be older than
   the password (accepted in Block 1; no action).
2. A password set before this release has no date until it is changed.
3. The app shows Blocks 3 to 8 only with a new build of it.
4. Dropdowns' open point 16, "AP UI cleanup & consistency", is answered by
   this plan; its own plan is left as it is.

## Proposed commit messages

- The plan: `chore(aps): +UiCleanup v1.0`
- Block 1: `feat(store): The store and the API keep when a password was set`
- Block 2: `feat(ui): My profile says when the password was changed`
- Block 3: `feat(ui): A success line goes by itself, an error stays, and
  each can be closed`
- Block 4: `feat(ui): A toast takes its time from the result it says`
- Block 5: `feat(ui): The page's own result lines are the shared one`
- Block 6: `feat(ui): An error in a dialog or form can be closed`
- Block 7: `refactor(ui): States and hints are the shared result line`
- Block 8: `refactor(ui): Cards, groups and captions have one level each`

Each pull request's title is `merge(UiCleanup/Block-<n>):` and the headline of
its block's commit, at most 101 characters in all.

## Change History

- v1.0 (2026-12-14): the first revision, by `PLAN+` "UI Cleanup".
  It takes up the owner's request for Change password, the question how
  confirmations go away (D67-A, D68-E, D69-A taken) and the list carried by
  Dropdowns.D37-C.
  Open: D70, D71, D72.
