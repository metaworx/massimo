# AP FirstOwner v1.1: first owner in the sign-in card

## TL;DR

A server without users asks whoever opens its page to create the owner,
in the sign-in card,
and can be kept open on purpose instead, by a setting on the server.
All four blocks are built and merged.

- open server → the sign-in card with the create-owner form, at every load
- three ways out → create the owner · skip for now · keep open
- keep open → a confirmation: the warning, the full address,
  the address entered → the setting `auth.keep_open` on the server
- kept open → no card; the page loads to Rooms; the banner stays
- undone → a switch in System settings → Users, shown while kept open;
  the setting goes with the first user
- no store → no card, banner as before, without buttons
- the banner → "Create the owner…", and Hide, kept per browser
- ☰ → "Create the owner…" after Sign out's place
- untouched → the API's open mode, the app's bridge
- decided → D17-A, D18-A as recommended; D19 to D45 taken in the runs
- left → integration users on an open server (AP IntegrationUsers)

### Blocks

1. Server: the setting, what `/me` says of it, the first owner created once;
   built, merged in #398
2. Card: the create-owner form in the sign-in card, skip, when it opens;
   built, merged in #401
3. KeepOpen: the confirmation with the address, the switch that undoes it;
   built, merged in #402
4. Ways: the banner's button and hiding, ☰'s entry, Users' section;
   built, merged in #403

## Discussion

### What is decided

The owner, 2026-11-21,
on the phone check's finding that the first owner's form is far down the page
and asks nobody (AP MobileApp's F30, its D61);
asked through that plan's session, evaluated by this one,
decided in this session, in the owner's words where quoted:

- **D1.
  Keep open is remembered on the server.**
  "With the card getting three options:
  1. create an owner 2. skip for now 3. keep open";
  "the create-owner form is shown instead of the login-form every time
  until either a user exists or the keep-open setting is set";
  "once the keep-open setting is set, nor the login-from,
  nor the create-owner form are shown.
  instead the house panel is loaded and shown."
- **D2.
  The banner can be hidden.**
  "as long as there is no owner,
  a user may decide to hide the open-server banner -
  stored the local browser/app."
- **D3.
  A plan of its own, by this session,** built after AP UiParts' sign-in half is
  on main.
- **D4.
  Keep open asks first:**
  a plain button under the form,
  "opening a confirmation with warning text (the one mentioned),
  a text showing the full url,
  an text input to copy the full proto://host:port info into and a confirmation
  button".
  The warning: "Not recommended - ONLY use it on a local network you trust!"
- **D5-A.
  Keep open is undone by a switch in System settings,** and is cleared by itself
  when the first user is created (the switch built as D32-B:
  shown while kept open, only undoes).
- **D6-A.
  The setting lives with the server's other settings, in its store.**
  A server without a store gets no card and stays as it is.
- **D7-A.
  On a server kept open the owner can still be created:**
  from the banner's button, unless the banner is hidden,
  and from System settings → Users.
- **D8-A.
  The address in the confirmation can be copied with one tap,** so that on a
  phone it is pasted, not typed.
- **D9-A.
  An entry "Create the owner…" in the main menu ☰,** where Sign out stands on a
  server with users.

### Decided in the writing

Each as recommended, and each the owner's to change:

- **D10-A.
  "Skip for now" holds for that load of the page.**
  Nothing is stored; the next load asks again,
  as "every time" says.
- **D11-A.
  The setting is `auth.keep_open`,** a switch among the server's settings,
  off unless set, read and written by the settings' routes as any other.
  On an open server everybody on the local network may write it:
  that is what open means.
  `GET /api/v1/me` says `kept_open` on an open server,
  so that the page knows at its first read whether to ask.
- **D12-A.
  Cleared when the first user is created** means:
  the setting counts only while the server has no users,
  and the server removes it where it finds users and the setting both:
  as the first owner is created by the API,
  at its start and at a reload (the owner made by `massimo user add` or from
  `MASSIMO_API_TOKEN`).
  Should a server ever lose all its users, it asks again.
- **D13-A.
  The address entered is compared with the page's own origin,** scheme,
  host and port as the browser has them:
  letters' case and a slash at the end do not matter;
  Confirm is off until it matches.
- **D14-A.
  System settings → Users, on a server without users, opens the card.**
  One form, not two: the server refuses any first user but an owner,
  and the section's own form offers roles.
- **D15-A.
  The first owner is created once.**
  Two requests at the same moment can both create an owner today
  (the server reads its mode once per request,
  and the store does not look again):
  the store checks inside its transaction, and the second request is refused.
- **D16-A.
  The tests:**
  the server's behaviour in Go tests;
  the page's in UI tests that answer `/me` and the settings themselves,
  as the tests of the open banner do.
  No test runs a second server.

### Open at the writing, decided at the gate

Both as recommended, taken at the plan's gate with the owner's `EXEC++`,
whose gate said so:

- **D17-A.
  Integration users count as users.**
  An integration approved on an open server makes users of the role
  `integration`, and the server then counts as one with users: no card asks,
  nobody can sign in, and only `massimo user add` helps.
  Found in the writing; it is so on main today.
  - **A (taken).**
    Named here and left to AP IntegrationUsers, whose subject it is;
    this plan's card asks while `/me` says open.
  - **B (not taken).**
    In Block 1: an integration cannot be approved while the server has no owner.
    It changes that plan's flow.
- **D18-A.
  The phone as its own server.**
  AP MobileApp's local server runs open at a loopback address:
  the app would be asked at every start until it is kept open.
  - **A (taken).**
    Nothing special here: that plan's block sets the setting or creates an owner
    when it is built.
    AP MobileApp's session read the point and sees it the same:
    its block would set `auth.keep_open` for the phone's own server
    and clear it when the server is opened to the local network.
  - **B (not taken).**
    No card where the page is reached at a loopback address:
    wrong where the same server also answers the local network.

### Decided in the runs

Each as recommended unless a letter says otherwise,
and each the owner's to change.
The numbers follow the order they were answered in;
D19 to D27 and D42 to D43 are Blocks 1 and 2's,
D28 to D33 and D44 Block 3's, D34 to D41 and D45 Block 4's.
The next free number is D46.
Their reasons and the other ways are under each block's `How it went`.

- **D19-A.**
  The setting is removed in every store transaction that makes a user row.
- **D20-A.**
  A PUT of `auth.keep_open` true on a server with users is `409`.
- **D21-A.**
  Skip for now in a row of its own under the form.
- **D22-A.**
  A toast after the owner is created.
- **D23-A.**
  The owner's state has a height of its own.
- **D24-A.**
  No focus placed after Skip.
- **D25-A.**
  The other tests' stubs of an open server get no card.
- **D26-A.**
  In the app the login is kept by one try.
- **D27-A.**
  The card's condition is checked in `loadMe`.
- **D28-A.**
  The address is parsed by the browser's reader and compared by origin.
- **D29-A.**
  No Paste button.
- **D30-A.**
  The banner's words stay on a server kept open.
- **D31-A.**
  The switch turned off does nothing at once; the next load asks.
- **D32-B.**
  The switch only undoes; keeping open is the confirmation alone.
- **D33-A.**
  The address table's rows are tested on the test server's origin and at
  `localhost`.
- **D34-A.**
  The page is hidden behind a card the user opened.
- **D35-B.**
  The page behind that card stands still.
- **D36-A.**
  "Back to the page" on a card the user opened.
- **D37-A.**
  After Create the owner on a running page the same page is shown.
- **D38-A.**
  One storage key per origin for the hidden warning.
- **D39-B.**
  A server without a store keeps its warning as it is, without buttons.
- **D40-A.**
  No "Create the owner…" on the card's own ☰.
- **D41-A.**
  "Users opens the card" is a button in the section.
- **D42-A.**
  A server seen open that has a store opens a later sign-in on the password's
  way.
- **D43-A.**
  The owner's password fields are emptied at an opening alone.
- **D44-A.**
  After the switch is turned off who is in is read again, asking for no owner.
- **D45-A.**
  The warning's hiding is forgotten as soon as this browser learns of users.

### How the blocks were run

The owner's `EXEC++` ran all four blocks.
Each was built by a sub-agent on Opus 5.5 and read by two independent readers,
as AP UiParts' blocks are (the owner's word of 2026-11-20 in this session:
"use opus subagents for most of the work and only do the coordination (and
important verification) here"); the coordinating session verified, committed,
opened the pull request and merged it once every check was green.
The plan's retirement was not part of the run.

### Where the plan met AP UiParts

AP UiParts' sign-in half was on main when the plan was written.
In it the first owner's form is a part whose fields are controlled:
each draw writes back what its state holds.
The sign-in card's own fields are not (UiParts D210):
no draw sets what they hold, so that a password manager's fill stays,
and they are read at the submit.
In the card the first owner's form follows the card's rule:
its name and its two passwords are not controlled and are read at the submit.
AP MobileApp's session found the difference when it read the sign-in half for
the app; in practice nothing was lost,
since the fillers it knows fire the input's event.

Block 1 touched the server alone and waited for nothing.
Blocks 2 to 4 changed files that AP UiParts' last block also changes:
`login.js`, ☰, System settings → Users
and the handle through which the UI tests reach the page.
Whichever of the two reached main second merged main first;
Block 4 landed before AP UiParts' Block 15.

### What stays as it is

- The API's open mode: every request from the local network may do everything,
  and a caller beyond it is refused.
- A server without a store: its banner, no owner, no card.
- `massimo user add`, `MASSIMO_API_TOKEN` and `-token`.
- The app: its bridge, its Cancel and its switch for the login by fingerprint
  on the first owner's form; "skip" and "keep open" need nothing of it.
  A server's line under the card's title in the app is AP MobileApp's (its D62).

## Analysis

Read on main and on the sign-in half's tree, which is not on main yet;
this plan builds on it (D3).

- **The sign-in card never shows on an open server.**
  It opens only after a request was refused for lack of a session (`askLogin`,
  `login.js`), and an open server refuses none.
  The card's part takes the waiting request when it is opened and knows two
  ways, the password's and the key's: it needs a third state,
  and a way to open with no request behind it.
- **The first owner's form is a tile among the rooms,**
  mounted while `/me` says `setup`,
  which on an open server is always the case:
  a caller beyond the local network is refused before `/me` answers.
- **The card's forms share one height**
  (AP UiParts D224, for the phone): the create-owner form is taller than both.
- **A setting is cheap on the server:**
  rows of key and value, no migration;
  a switch is one entry among the switches (`settings_api.go`)
  and a key with its reader in `internal/store/settings.go`.
  The settings' type in the page does not change; `/me`'s does,
  and `make api-types` follows the OpenAPI file.
- **Nothing hooks the first user's creation today,** and it has four paths:
  the API, `massimo user add` (a process of its own, on the store),
  the owner made from `MASSIMO_API_TOKEN` at a start, and at a reload.
  Hence D12's form.
- **The banner has no control,** and nothing of it is stored.
- **The shared question** has a text and two buttons;
  it takes no field, and its Yes cannot wait for one.
  A text that copies itself, a text field, a switch saved at once
  and a busy button that can be off exist as shared parts.
- **No UI test runs against an open server:**
  every one answers `/me` itself (D16).
- **☰ hides Sign out on an open server already;**
  the new entry takes that place.

## Implementation Plan

Each block moves its documents with its code,
and ends with the gate of `GUIDELINES/shared/GATE_WORKFLOW.md`.
Block 2 starts once AP UiParts' sign-in half is on main;
Block 1 does not wait for it.

### Block 1: Server

- **The setting** `auth.keep_open`: its key and reader in the store,
  its entry among the switches, its default off.
- **`GET /api/v1/me`:**
  `kept_open`, true on an open server where the setting is set,
  absent otherwise.
- **Removed with users**
  (D12, built as D19-A): in every store transaction that makes a user row;
  at the server's start and at a reload,
  where the server has users and the setting both.
- **The first owner once**
  (D15): the store's check in its transaction;
  the API answers the second request `409`.
- **Documents:**
  `docs/api-v1.md` ("Authentication", `/me`, the settings),
  `docs/api-v1-openapi.yaml`,
  `internal/server/ui/src/api.d.ts` by `make api-types`, `docs/store.md`.
- **Tests:**
  the setting set, read and reset on an open server; `/me` in each mode;
  the setting gone after the first owner by each path; two first owners at once.

**Verification:**
the test gate of the project contract (`make ui`,
then `MASSIMO_ENV_FILE=/dev/null go test ./...`),
`make race` for the touched packages, `gofmt` and `go vet` for three platforms,
`go run ./tools/apitypes -check`, `TestOpenAPICoversRoutes`.


#### How it went

Built by a sub-agent on Opus 5.5 in an exported copy of main,
not in the session's worktree, which AP UiParts' Block 15 held:
each step a recorded tree, the two commits made from the trees afterwards.
No design turn: the block is small.
Merged in #398, with two commits, as the plan names them,
and a CHANGELOG fragment each, under Added and under Fixed.

What it made:

- **The setting `auth.keep_open`,** a switch among the server's settings,
  off by default; on an open server anyone on the local network may write it,
  as every setting there.
- **`GET /api/v1/me` says `kept_open: true`** on an open server while the
  setting is on; absent otherwise: a server with users,
  a server without a store, with or without a token.
- **It changes nothing about who is let in:**
  a caller beyond the local network is refused as before,
  the setting's own PUT included;
  the sign-in on an open server answers as before.
- **The first owner is created once:**
  the store counts the users again inside the transaction that writes the first
  owner.
  A second request that also saw no users is answered `409`,
  "the first owner exists already: sign in",
  by a password and by OPAQUE alike;
  one that comes after the first has been written is `401` as before.
- **Documents:**
  `docs/api-v1.md`, `docs/api-v1-openapi.yaml`, `docs/store.md`,
  `internal/server/ui/src/api.d.ts` by `make api-types`;
  in the README and `packaging/README.md` no sentence became untrue.

Different from the plan, each decision taken in the run,
the owner's to change:

1. **D19-A, where the setting goes.**
   The plan (D12) names three places:
   the API's creation of the first owner, the server's start, a reload.
   Built: the store removes it in every transaction of its own that makes a user
   row: the API's first owner, `massimo user add`,
   the owner from `MASSIMO_API_TOKEN`, a sign-in provider's user,
   an integration approved, an integration user's first call.
   No path is forgotten, and no window is left between a user and the setting.
   The server also sweeps at its start and at every reload of the settings file,
   for what a process of an older version or a store put in by hand can leave.
   Each removal is an Info line, `keep-open setting removed`;
   no change line of its own,
   the removal being part of the user's audited creation.
   The other way: the plan's three places alone,
   which leaves `massimo user add` beside a running server to the next reload.
2. **D20-A, the setting on a server with users.**
   A PUT of true there is refused with `409`
   ("auth.keep_open counts only on a server without users: this one has users");
   false and null are taken;
   `GET /api/v1/settings` shows it not in effect there.
   The write counts the users in its own transaction,
   so a first owner and a PUT of true cannot leave the setting on beside users.
   The other way: taken and removed at once, or stored and ignored.
3. **D17-A, as the gate took it:**
   integration users count as users,
   so an integration approved on an open server takes the setting with it;
   left to AP IntegrationUsers.
4. **A server that loses all its users asks again**
   (D12) on every path of this version: a test makes a user and removes it,
   finds the setting gone, and keeps the server open again by a new PUT.
   One window is left, named in `docs/store.md`:
   a process of an older version adds a user while the setting is on,
   and every user is removed again before the next start or reload.
5. **In a PUT of several keys `auth.keep_open` is written first,**
   so that its refusal comes before any other key is written or audited;
   both readers found the keys written in sorted order.
6. The next free number was FirstOwner D21.

What the readings found.
Two independent readers on Opus read the two recorded trees through git:
one the store, the transactions, the race and what "open" lets in;
the other the API, the settings' model, the documents, the tests and the trees.
Both confirmed the block.
One reader could not break the first owner once:
the store opens its database with one connection,
and every transaction takes the write lock at its start,
also against a second process.
The race tests ran twenty times under the race detector;
the reader's own harder test, two stores on one file as two processes,
first owners and PUTs of true mixed, thirty rounds:
always one owner and the setting off.
With the count taken out of the transaction the tests fail, with two owners.

Two musts:
a store assertion on the second owner by OPAQUE could not fail,
passing a nil record, refused whatever the count said;
two comments said that `massimo user add` can leave the setting beside users,
which this version cannot.
Seven shoulds, all done.
The one that mattered: the server's race test rested on timing,
a second request after the first one's commit being `401`, not `409`;
a test now holds the second request after its mode was read,
by a body that blocks, until the first owner exists,
and must then see `409`, by a password and by OPAQUE;
the concurrent rounds stay, and a round that did not race is no failure.
The others: `auth.keep_open` written first in a PUT;
the removal's log line naming an integration under `integration`, not `user`;
the window's sentence in `docs/store.md`;
`/me` on a server with a token and no store;
a message's list; forward guards named as such.
The coordinating session read the rework itself.

What it left for Blocks 2 to 4:

- The page knows at its first read of who is in whether to ask:
  `mode: "open"`, `setup`, and `kept_open`, absent unless on.
- `POST /api/v1/users` for the first owner: `201`;
  `409` "the first owner exists already: sign in"
  where another got there first while this request was under way;
  `401` once the server has users.
  In both the card should end as the sign-in's card for that server.
- The switch that undoes keep open writes `auth.keep_open` false or null;
  a PUT of true on a server with users is `409`.

Seen and left: `TestLogAfterReadsABurstOnce/store`, not this block's,
timed out once after 20 s under the race detector
while another builder's UI suites loaded the machine; it passes alone.

What verified it:

- **The builder, on each tree,** each exit 0:
  `make ui`, `gofmt -l .` empty, `go vet` for linux, windows and darwin,
  the Go tests of the store, the server and `cmd`;
  on the last tree also `go test -count=1 ./...`,
  `go test -race -count=20 -run 'FirstOwner|KeepOpen'` over the three packages,
  `go run ./tools/apitypes -check`, `make ui-check` and `make cross`.
  Each new test shown failing with its change taken out;
  the checks from beyond the local network are forward guards.
- **The readers:**
  both trees built and tested alone; the generated types current;
  the OpenAPI file loads and names the new answers at the right routes;
  `reflow.sh --check` on the two changed documents, 0 errors.
- **The coordinating session:**
  what each tree changes, and that the copy is the last;
  both messages by `commit-msg.sh`; the changelog check, strict, per commit;
  `GUIDELINES/shared/tools/check` on the two commits in a scratch clone,
  12 checks, all well.
- **Not run locally:**
  the UI suite, which CI runs; no page changes,
  only the generated `api.d.ts` gains a field.

### Block 2: Card

- **The card's third state,** the first owner's:
  the create-owner form in the sign-in card, with its name's check,
  its two passwords, the app's switch and Cancel as they are today;
  its tile among the rooms goes.
- **When it opens:**
  at the page's start and after each read of who is in,
  where the server is open, may have an owner (D6) and is not kept open,
  and this load has not skipped it.
  The page behind it is hidden as at a sign-in.
- **Create the owner:**
  today's request, in today's order; then the page, signed in.
- **Skip for now**
  (D10): the card closes, the page goes on as today.
- **The card's height** on a phone (UiParts D224) with the third form,
  and no focus put into a field on a touch screen.
- **Documents:**
  `docs/ui.md` (the sign-in), the README's first start (`docs/fragments/`),
  `packaging/README.md` where it tells the first start.
- **Tests:**
  the card on an open server, with the form; none where the server is kept open,
  has no store, or has users; skip, and the card again at the next load;
  the owner created; the guard's region of the form, in the card;
  the card's measures at 390 px in six languages.

**Verification:**
`make ui-check`; the sign-in's UI test files and the guard in all four cases;
the whole UI suite in two cases; screenshots of the card at 390 and 1100 px.


#### How it went

Merged in #401, one commit, as the plan names it.
A sub-agent on Opus 5.5 designed and built it,
after a design turn before any code, answered by the coordinating session,
in an exported copy of main with Block 1 in it, beside AP UiParts' Block 15,
which held the session's worktree: one step a recorded tree,
the commit made from it afterwards.

What it made:

- **The card opens with the form that creates the owner**
  at the page's start and after each read of who is in
  that finds an open server for a caller on the local network,
  not kept open and not skipped in this load.
  Before, the form was a tile among the rooms, which asked nobody.
- **The start waits for the card:**
  behind it only the version and the update's state are read, not the Cubes,
  the rooms, the stream or the sign-in providers.
- **Skip for now,** under the form: the page as an open server's for this load;
  the next load asks again.
  Nothing is stored.
- **Create the owner** as before: the password registered,
  the owner created, signed in, in the app the login kept once.
  Then who is in is read before the card closes;
  the button turns until then, Skip for now and the app's Cancel off meanwhile.
  A toast says "Owner {name} created and signed in.",
  and in the app that the login by fingerprint was not kept, where it was not.
- **An owner made elsewhere meanwhile,** a 401 or the server's 409:
  the card turns to the sign-in for that server,
  "The owner exists now: sign in."
- **No card** on a server kept open, without a store, or with users.
- **The form's fields are not controlled,** as the card's own (UiParts D210).
- **Shared:**
  `TextField` gains a third way, not controlled, read through a ref;
  `UserNameField` and `NewPassword` take a value with its setter or a ref;
  Add a user and My profile's Change password are unchanged;
  `shared/me.ts` gains `firstOwnerOf`.
- **`login.js`:**
  `askLogin("owner")` opens the card on the form, saying nothing;
  `loadMe` asks for it, `loadMeAndPreferences` waits for it;
  `finishSignIn` reads who is in before the card closes on the owner's path.
- **Texts and documents:**
  `setup.skip` and `setup.exists` in six languages; `docs/ui.md`,
  `packaging/README.md`, the first start's text with its two copies,
  in `README.md` and `packaging/site/index.html`.
- **Tests:**
  `test_first_owner.py`, new; five other test files changed;
  `test_login.py` and `test_connect.py`, the app's acceptance test, unchanged.

Different from the plan, each decision taken in the run,
the owner's to change:

1. **D21-A.**
   Skip for now in a row of its own under the form,
   which Block 3's "Keep it open…" shares.
   The other way: in the form's row of actions.
2. **D22-A.**
   A toast after the owner is created, since the card has closed.
   The other ways: a toast only where the app kept no login; nothing.
3. **D23-A.**
   The owner's state has a height of its own:
   at 390 px about 702 px in a browser, 745 to 792 px in the app, by language.
   The sign-in keeps its height and place, 470 px at the top 215, unchanged.
   The other way: one place of one height for all three forms,
   which adds about 180 px of empty space to every sign-in.
4. **D24-A.**
   No focus placed after Skip, as after a sign-in.
   The other way: the banner focused, so that a screen reader reads it.
5. **D25-A.**
   The other tests' stubs of an open server without `setup` stay as they are,
   and get no card.
   The other way: `setup` and `kept_open` added to each.
6. **D26-A.**
   In the app the login is kept by one try, as before;
   a failure is said in the toast.
   The other way: the sign-in's box with Try again.
7. **D27-A.**
   The condition is checked in `loadMe`, at every read of who is in;
   the start and a sign-out wait for the card.
   The other way: checked at the start and at a sign-out alone.
8. **D42-A,** from the first reading.
   A server seen open that has a store opens a later sign-in on the password's
   way, also after Skip; one seen without a store on the API key's way,
   as before.
   Before, after Skip it was the key's way,
   from the owner's form the password's.
   The other way: the key's way after Skip, as it was.
9. **D43-A,** from the first reading.
   The owner's password fields are emptied at an opening alone,
   never at the closing, as the sign-in card's own (UiParts D210):
   a password manager takes the values when the form goes.
   So the typed password stays in the unseen fields
   until the page is loaded again or the card opens again;
   before this block the form went with who is in.
   The other way: emptied once the card has closed after Create.
10. **Closed on the way:**
    AP MobileApp's session had found on main that Create the owner's busy state
    ended before the read of who is in had answered,
    a window in which a second tap was told that the name is taken.
    The button now turns until the card has closed.
11. D28 to D41 were the designs of Blocks 3 and 4,
    answered while this block was read.

What the readings found.
Two independent readers on Opus read the recorded tree through git
and ran tests of their own in exports:
one `login.js`, the card's states and its store, the session and the app's side;
the other the form and the shared parts, the texts, the look, the tests,
the documents, the tree and its message.
Both confirmed:
a refused request's sign-in unchanged statement by statement;
no card flashing on a server kept open or without a store;
one read of who is in from the click to the page;
no password in a signal, a store, an attribute, a log line or a toast;
the app's bridge, its calls and their order as they were.

Three musts:

1. **Skip for now stayed live while Create the owner was busy,**
   found by both readers, each with a test.
   Tapped then, the start went on as an open page,
   and the creation's late end started the page a second time:
   a second poll, a second ticket of the stream.
   In a worse sequence, Skip, then a refused request's sign-in,
   then the late end, that sign-in's promise never answered
   and the reads waiting on it hung.
   Now Skip and Cancel are off while it is busy,
   and an ask whose card was closed or opened anew is ended no more.
   The same check serves the sign-in's own three ways,
   which had the hole in principle,
   though no user could close that card mid-sign-in.
2. **The site's page was stale:**
   it inlines the first start's text too,
   and only the README had been changed by hand;
   CI's guidelines check would have failed.
3. **A sentence of `docs/ui.md` claimed too much:**
   "the page behind the card reads nothing" holds at a start alone,
   and the version and the update's state are read even then.

Twelve shoulds, done, among them:
the sign-in's notice over plain HTTP hidden on the owner's form;
tests for the passwords' mismatch, the name's check while typing,
the toast of a login not kept, a 390 by 640 screen in the app,
each button's text on one line;
the Dutch and German texts; `packaging/README.md` saying "at each load".

The second reading: both readers verified the rework and found it settled;
the one that had found the hole of Skip during Create ran its own two tests
again: they pass.
Two small points were done:
a comment that still said "seen open" where it now means "without a store",
and a count in a new test read too early to catch what it counts.

For AP MobileApp's session:

- **Unchanged:**
  the bridge's calls and their order:
  `login.status()` once per opening of the card,
  `login.keep()` once after the sign-in,
  `connect()` from Cancel and from ☰'s Select server;
  every `setup-…` id `test_connect.py` reaches; `fake_bridge.js`;
  the dialog not modal, the form a real form;
  `test_connect.py` and `test_login.py` unchanged and passing.
- **New:**
  the owner's form is inside the sign-in dialog (`#setup` in `#login-dialog`),
  where it was a tile among the rooms; Skip for now (`#setup-skip`) under it,
  beside the app's Cancel: Skip shows this server's page without an owner,
  Cancel goes back to the app's servers; `#setup-tls`, the self-signed line;
  a login not kept is said in a toast.
- **The phone as its own server**
  (D18-A) is asked at every start until it is kept open or has an owner.

For Blocks 3 and 4:

- Block 3: "Keep it open…" goes into `#setup-more` beside Skip;
  its confirmation into `#setup` in the form's place; the store gains the step.
- Block 4: the one opening is `askLogin("owner")`;
  `firstOwnerOf` serves ☰ and Users.
- An opening on a running page must mind, as the first reading showed,
  that once the owner exists and before the page holds its session,
  every request of the open page is refused:
  the page behind the card stands still, the poll stopped and the stream closed;
  the card does not turn while its own creation is under way;
  and a turn there runs what a refused request's opening runs.

Seen and left:

- An integration approved on an open server makes it a server with users and no
  owner: the card turns to a sign-in nobody can pass (D17-A,
  left to AP IntegrationUsers).
- The typed password in the unseen fields (D43-A).

What verified it:

- **The builder, on the last tree,** each exit 0: `make ui`, `gofmt -l .` empty,
  `make ui-check`, `go run ./tools/apitypes -check`, `go vet` for linux,
  windows and darwin, the Go tests of `internal/server` and `tools`;
  `sync-docs.sh --check`,
  the README and the site's page equal to their fragment;
  `reflow.sh --check` on every changed Markdown file; `commit-msg.sh`.
  UI: the whole suite in 1100-en and 390-de, 1231 passed;
  `test_first_owner.py` in all four cases, 76 passed.
- **The readers' own runs** in exports of the new tree:
  eight files of the sign-in in two cases, 188 passed,
  two of a reader's own stricter probes failing as they should;
  the step's ten other files in 1100-de and 390-en, 168 passed;
  the guard fails on a planted replacement of the form.
- **Shown failing:**
  on main without the block the new file's tests fail at "the card opens",
  and the six of "no card where not asked" pass, as forward guards;
  the builder's two new tests of Skip during Create fail on the tree before the
  rework.
- **The coordinating session:**
  the recorded tree and the builder's copy equal; the message;
  the changelog's check, strict;
  `GUIDELINES/shared/tools/check` on the commit in a scratch clone.
- **Not run locally:**
  the whole UI suite in 1100-de and 390-en, which CI runs.

### Block 3: KeepOpen

- **The button** under the form, and **its confirmation in the card** (D4, D8,
  D13): the warning, the page's origin as a text that copies itself,
  a field for it, Confirm off until it matches, and the way back to the form.
- **Confirm** writes the setting, reads who is in again, and the page loads.
  A refusal is said in the card.
- **The switch that undoes it**
  (D5, built as D32-B): in System settings → Users,
  shown while the server is kept open, only undoes, saved at once.
  Off again, the next load asks.
- **The texts** in six languages, the four machine-translated ones marked.
- **Documents:**
  `docs/ui.md` (the sign-in; System settings → Users),
  `docs/api-v1.md`'s words on an open server.
- **Tests:**
  Confirm off for a wrong address and on for the right one, entered and pasted;
  the request sent; a refusal; the page after it; the switch.

**Verification:**
as Block 2's, with `test_users.py` and `test_admin_updates.py`.


#### How it went

Merged in #402, one commit, as the plan names it.
Designed in one design turn for Blocks 3 and 4 together,
while Block 2 was being read, the coordinating session answering;
built by the builder of Block 2, a sub-agent on Opus 5.5,
in an exported copy of Block 2's branch head.

What it made:

- **"Keep it open…"** under the first owner's form in the sign-in card,
  beside Skip for now; not offered where the server is kept open already.
- **The confirmation,** in the form's place and of its height,
  so the card neither moves nor resizes:
  the owner's warning first and word for word,
  "Not recommended - ONLY use it on a local network you trust!";
  what keeping it open means; this page's address, which a tap copies;
  a field to enter it into, a line saying when the address differs;
  Back, and Keep it open, off until the address entered is this page's own.
- **The address counts as the browser reads it:**
  the same origin, scheme, host and port,
  its case, spaces, a default port typed and a slash at the end not mattering;
  the path "/" or the page's base, no user, query or fragment;
  no scheme, no match.
  It is a confirmation, not a lock:
  anybody on the local network may write the setting through the API.
- **Keep it open** writes the setting, reads who is in,
  and closes the card as Skip does; the page starts once;
  no card at any later load.
  A refusal for lack of a session, or because the server has users now,
  turns the card to the sign-in; any other is said under the field.
- **While a request of the card runs,**
  Create the owner or Keep it open, Skip for now, the app's Cancel,
  Back and the card's ☰ "Select server" are off.
- **System settings → Users** shows a switch while the server is kept open, on.
  Turned off, it is saved at once and stays in sight, off, for that showing;
  who is in is read again by a read that asks for no owner;
  the next load asks.
- **The banner's words are unchanged.**
  Fourteen new keys in six languages,
  French, Italian, Dutch and Polish machine-translated.
- **Documents:**
  `docs/ui.md`; `docs/api-v1.md`, two lines beside the setting; `docs/app.md`,
  where a login by fingerprint not kept is said in a toast on the first owner's
  form, a sentence Block 2 left untrue;
  the first start's text with its two copies,
  in `README.md` and the site's page.
- **Tests:**
  `tools/ui-test/test_keep_open.py`, new;
  `test_first_owner.py` and `test_parts_guard.py` changed.

Different from the plan, each decision taken in the run,
the owner's to change:

1. **D28-A.**
   The address is parsed by the browser's own reader of addresses and compared
   by origin.
   The other way: a plain text comparison,
   which refuses a typed default port and another spelling of the same host.
2. **D29-A.**
   No Paste button: the field and the copy alone.
   The other way: a button that reads the clipboard,
   with a permission prompt, in secure contexts only.
3. **D30-A.**
   The banner's words stay on a server kept open.
   The other way: "kept open on purpose" added.
4. **D31-A.**
   The switch turned off does nothing at once; the next load asks.
   The other way: the card opens at once.
5. **D32-B: the switch only undoes.**
   It is the coordinating session's choice,
   against the builder's recommendation,
   and it departs from the plan's words,
   "shown while the server has no users".
   The switch is shown while the server is kept open;
   keeping a server open is the card's confirmation alone,
   so that the confirmation the owner asked for,
   the warning and the address entered, has no one-tap way around it.
   The other way: a switch that works both ways, its hint the warning.
6. **D33-A.**
   The address table's rows are tested on the test server's own origin and with
   the page opened at `localhost`; an https page,
   an IPv6 host and a path prefix are covered by reading.
   The other way: an entry of the page for the tests alone.
7. **D44-A,** from the first reading.
   After the switch is turned off who is in is read again,
   so that the page knows what the server says,
   and that one read does not ask for the owner;
   every other read asks as before (D27).
   The builder had first left that read out,
   since it would have opened the card over System settings at once,
   against D31, and kept a state of its own for the load:
   the page then went on believing the server kept open.
   The other way, a reader's:
   the card opens by itself only while the page's start waits,
   never at a running page's read.
   Not taken, because the app's acceptance test and Block 2's tests
   open the card by a read of who is in on a running page.
8. **From AP MobileApp's session's reading of Block 2's pull request,**
   done here: the sentence in `docs/app.md`;
   the card's ☰ "Select server" off while a request of the card runs.
9. D34 to D41 were Block 4's, answered already, D42 and D43 Block 2's.

What the readings found.
Block 2's two readers read the recorded tree through git and ran tests in
exports: one the flow, the states, the session and who may do what;
the other the part and its look, the texts, the tests, the documents,
the tree and its message.
Both confirmed:
the steps with what is kept and emptied;
the focus, the field on a desktop, the warning on a touch screen;
the card's place and height measured and unchanged;
two Confirms send one request; each refusal as designed;
`login.js` unchanged but for the one word `loadMe` takes;
at 390 px in six languages, light and dark, in a browser and in the app,
no horizontal scroll and every button's text on one line.

One must: **after the switch was turned off the page kept believing
the server kept open** for the rest of the load, shown by a reader's test:
the card opened afterwards did not offer "Keep it open…",
and kept open again from the card, the switch did not come back.
Now the page reads who is in again, by a read that asks for no owner (D44-A).

Seven shoulds, done, among them:
the flag that turns the card's ways out off cleared at the turn to the sign-in,
where Select server had stayed off;
the copy's test asserting that something was copied,
in a browser and in the app without the clipboard;
`docs/ui.md` saying all the address check does, and that it is no lock;
the switch's refusal a text of its own, where it read ": refused …".

The second reading: both readers found the rework settled, with no new fault:
the page believes what the server says in every order tried,
a refused turn-off and a server that got users meanwhile among them;
only the switch's read asks for nobody.

For AP MobileApp's session:

- **Unchanged:**
  the bridge's calls.
- **New markup:**
  `#setup-keep-open` under the form; `form#keep-open` in the form's place,
  with `#keep-open-warning`, the address as a text that copies itself,
  `#keep-open-address`, `#keep-open-hint`, `#keep-open-msg`,
  Back and Keep it open; in System settings → Users `#keep-open-switch`.
- **The copy without the clipboard's API,** the app over plain HTTP,
  works by the page's other way;
  the card's "Select server" is off while a request of the card runs.
- **The phone as its own server**
  (D18-A): the setting is written by `PUT /api/v1/settings` with
  `auth.keep_open`; the page's confirmation is for a person.

For Block 4:

- `askLogin("owner")` opens the card on a running page;
  "Keep it open…" hides itself where the server is kept open.
- Whether the server is kept open is who is in's `kept_open` alone.
- The flag of a request under way is cleared at the turn to the sign-in;
  Block 4 keeps the card from turning during its own creation by a narrower one.

Seen and left: the address check takes a few odd spellings of the same address,
a tab inside, a backslash for a slash: the same origin each;
`docs/ui.md` says it as "as the browser reads it".

What verified it:

- **The builder, on the last tree,** each exit 0: `make ui`, `make ui-check`,
  the Go tests of `internal/server`, `sync-docs.sh --check`,
  `reflow.sh --check` on every changed Markdown file, `commit-msg.sh`;
  before the rework also `gofmt -l .` empty,
  `go run ./tools/apitypes -check`,
  `go vet` for linux, windows and darwin, the Go tests of `tools`.
- **UI, the builder's:**
  the whole suite in 1100-en and 390-de, 1259 passed and 2 failed,
  both one test of the builder's own with a wrong expectation,
  corrected afterwards; `test_keep_open.py` in all four cases after it,
  60 passed.
- **The readers' own runs** in exports of the new tree:
  `test_keep_open.py`, `test_first_owner.py`, `test_users.py`,
  `test_admin_updates.py`, `test_connect.py`, `test_login.py` and the guard
  in all four cases, 516 passed;
  seven files of the sign-in with a reader's three probes in two cases,
  170 passed.
- **Shown failing:**
  on Block 2's tree the new file's tests fail where they should,
  its one forward guard named;
  the builder's two new tests of the must fail on the tree before the rework.
- **The coordinating session:**
  the recorded tree and the builder's copy equal; the message;
  the one change to `login.js` read; the changelog's check, strict;
  `GUIDELINES/shared/tools/check` on the commit in a scratch clone,
  its one finding a commit of main that is not this block's.
- **The merge of main** brought Block 2's merge with its NOTE
  and the fix of the pairing's test on main; nothing met.
- **Not run locally:**
  the whole UI suite on the final tree in all four cases, CI's.

### Block 4: Ways

- **The banner:**
  "Create the owner…", which opens the card with the form, and Hide,
  kept in the browser's storage for that server (D2);
  a hidden banner stays hidden while there is no owner.
  Built on a server with a store only (D39-B).
- **☰:**
  "Create the owner…" where Sign out stands (D9),
  on a server that may have an owner and has none.
- **System settings → Users** on such a server opens the card (D14),
  by a button in a section of its own (D41-A).
- **Documents:**
  `docs/ui.md` ("Header", the banner, Users).
- **Tests:**
  each of the three opens the card;
  the banner hidden and still hidden after a load;
  ☰'s entries on an open server and on one with users;
  the guard's views of ☰ and the banner.

**Verification:**
as Block 2's, with `test_main_menu.py` and `test_open_banner.py`;
at the end the whole UI suite in all four cases and `make cross`.


#### How it went

Merged in #403, one commit, as the plan names it; the plan's last block.
Designed with Block 3 in one design turn;
started while Block 3 was being read, on Block 3's tree,
and taken onto Block 3's commit when that existed.
Built by the builder of Blocks 2 and 3.
Before it, once the page had gone on without an owner, skipped or kept open,
only a reload asked again, and the open server's warning could not be put away.

What it made:

- **The warning** of an open server with a store has "Create the owner…"
  and Hide.
  Hide hides it in this browser while the server has no owner,
  one key per origin in the browser's storage,
  and is forgotten as soon as this browser learns that the server has users.
  A server without a store keeps its warning as it is, without buttons.
- **☰** has "Create the owner…" after Sign out's place,
  on a server that can have an owner and has none, kept open or not;
  not on the card's own ☰.
- **System settings → Users** on a server without users shows a section of its
  own: a line, "Create the owner…",
  and the switch that undoes keep open while the server is kept open;
  no password sign-in, list or Add a user there.
  With users the section is as it was.
- **Each opens the sign-in card with the first owner's form on the running
  page.**
  The page is hidden behind it and stands still:
  its poll stopped and its stream closed until the card is left.
  The button under the form reads "Back to the page" there,
  marks nothing as skipped and gives the focus back to what opened the card.
  After Create the owner the page it was opened on is shown again,
  read as the owner.
- **A request refused while Create the owner runs,** the owner existing already
  and the page's session not yet, no longer turns the card:
  a read waits for the sign-in the creation ends in and is sent again under the
  owner; a write is said not sent.
  Where Create then ends without a session, the card turns to the sign-in.
- **The turn to the sign-in on a running page,**
  an owner made elsewhere while the card was up,
  answers what the open page had under way as a refused request's sign-in does:
  the pushes held, a setpoint still waiting dropped;
  another user's sign-in forgets the open page.
- **Whether the server is kept open** is one answer for the card,
  Users and the rest, from who is in (`shared/owner.ts`).
- **Texts:**
  five new keys in six languages, French, Italian,
  Dutch and Polish machine-translated;
  `docs/ui.md` on the three ways and the card on a running page.
- **Tests:**
  `tools/ui-test/test_ways.py`, new; `test_main_menu.py`,
  `test_parts_guard.py` and `test_first_owner.py` changed;
  `test_connect.py` and `test_login.py` unchanged and passing.

Different from the plan, each decision taken in the run,
the owner's to change:

1. **D34-A.**
   The page is hidden behind a card the user opened, as at every opening.
   The other way: the card over the page, with a backdrop.
2. **D35-B: the page behind that card stands still.**
   It is the coordinating session's choice,
   against the builder's recommendation.
   Its poll is stopped and its stream closed,
   both started again when the card is left.
   Block 2's first reading had shown why:
   between the moment the owner is made and the moment the page holds its
   session every request of the open page is refused,
   which turned the card to "The owner exists now:
   sign in" in the middle of Create and said a write was not sent.
   What still goes on behind the card:
   the log's own poll under All Cubes, an update being followed,
   a restart being waited for, none of which opens the stream there;
   a read of theirs in that window waits and is sent again under the owner.
   The other way: the poll and the stream go on.
3. **D36-A.**
   On a card the user opened the button under the form reads "Back to the page"
   and marks nothing as skipped.
   The other way: "Skip for now", as at the start.
4. **D37-A.**
   After Create the owner on a running page the same page is shown again.
   The other way: Rooms, as after a sign-in.
5. **D38-A.**
   One storage key per origin for the hidden warning:
   two servers behind one origin share it.
   The other way: a key named with the page's base path.
6. **D39-B: a server without a store keeps its warning as it is,
   without buttons.**
   It is the coordinating session's choice,
   against the builder's recommendation.
   The plan lists it under what stays as it is ("A server without a store:
   its banner, no owner, no card"),
   and hidden there the warning would be hidden for good,
   on the one kind of server that can never get an owner from the page.
   The other way: Hide offered there, no Create.
7. **D40-A.**
   No "Create the owner…" on the card's own ☰.
   The other way: the entry there too.
8. **D41-A.**
   "Users opens the card" is a button in the section.
   The other way: opening the section opens the card.
9. **D45-A,** from the first reading.
   The warning's hiding is forgotten as soon as this browser learns of users:
   at every opening of the sign-in and every turn to it,
   a refusal meaning users, not only where who is in is later read as a user's.
   Before, a browser that was never signed in kept the warning hidden
   on a server that had got an owner elsewhere,
   lost all its users and was open again.
   The other way: as first built.
10. **The plan is built with this block:**
    its four blocks are on main once this one is merged.
    Its retirement is not part of the run; it waits for the owner's word.
    The next free number was FirstOwner D46.

What the readings found.
The same two readers read the recorded tree through git and ran tests in
exports: one `login.js`, the card opened on a running page and the session;
the other the three ways' parts and their look, the warning's storage,
the texts, the tests, the documents, the tree and its message.
Both confirmed:
the sign-in on a server with users unchanged,
the new branches unable to run there;
the page standing still and started again exactly once,
one poll interval and one more ticket of the stream per opening;
the turn, then another user's sign-in, forgets the open page;
a setpoint stepped just before the opening lands; no turn while Create runs;
the warning, ☰'s entry and Users right for each kind of server,
with users the Users section element for element as before;
the guard catches a replaced button.

One must: the message named two files the tree does not change.
Eight shoulds, done, among them:
the words on "standing still" say exactly what stops and what goes on,
and a restart's end no longer opens the stream behind the card;
a refusal not turned while Create ran turns the card when Create ends without a
session,
where Create failing on the network had left the owner's form though the server
had users; Hide reaches ☰'s button through a shared holder,
not a selector into the header; D45;
tests for a half-typed form of System settings kept through the card,
a storage that throws at the read, and the warning's buttons in six languages.

The second reading: both readers found the rework settled.
The stream opens exactly once however the card is left,
and never stays closed;
behind a card that stands still the page learns of an owner made elsewhere
through the card's own requests, or, once the card is left,
the stream and the poll, a test of Block 2 changed to say so;
the hiding is forgotten at a sign-in's opening and at a turn,
not at the owner's form's.
Two small points on tests were done.

For AP MobileApp's session:

- **Unchanged:**
  the bridge's calls; `test_connect.py`:
  its check that Select server comes just before Sign out holds,
  ☰'s new entry being placed after Sign out's.
- **New markup:**
  `#menu-owner` in ☰; the warning's `#open-banner-create`
  and `#open-banner-hide`;
  `#users-open` with `#users-create-owner` in System settings → Users.
  In the app the card's Cancel and Select server behave as in Block 3.
- **The hidden warning** is kept per origin in the WebView's storage.

For AP UiParts' Block 15, which landed after this block:

- Plain names this block newly uses from `login.js` and `app.js`:
  `state.pollTimer`, `closeEvents`, `startPolling`, `showView`, `currentView`,
  `connectEvents`,
  which now opens no stream while a card stands over a running page; from parts:
  `askLogin` (`shared/owner.ts`), the storage's `readStored` and `store`.
- Page globals the new tests call: `loadMe`, `askLogin`, `api`,
  `connectEvents`, `registerPassword`, `signIn`, `state`, `currentView`, `t`,
  `localStorage`.

Seen and left:

- **A test of the log from AP UiParts' Block 11,**
  `test_a_late_question_of_older_reaches_nothing_of_the_next`,
  failed once and passed on its retry in each whole-suite run of this block.
  It counts every line of the log, also the next user's own live ones;
  the page is right: a reader read it and waited for a late answer,
  and none lands.
  It is corrected in AP UiParts' Block 15.
- **Behind a card the user opened** the log's poll, an update's follow
  and a restart's wait go on (D35).

What verified it:

- **The builder, on the last tree,** each exit 0:
  `make ui`, `gofmt -l .` empty, `make ui-check`,
  `go run ./tools/apitypes -check`, `go vet` for linux, windows and darwin,
  the Go tests of `internal/server` and `tools`,
  `make cross`, `sync-docs.sh --check`,
  `reflow.sh --check` on every changed Markdown file, `commit-msg.sh`.
- **UI, the builder's:**
  the whole suite in all four cases, 2535 passed and 1 failed,
  which passed on its retry, the log's test under "Seen and left";
  the block's files, the guard,
  `test_login.py` and `test_connect.py` in all four cases.
- **The readers' own runs** in exports of the new tree:
  nine files of the ways and the sign-in, the guard among them,
  in all four cases, 458 passed;
  seven files of the sign-in with a reader's six probes in two cases,
  196 and 6 passed.
- **Shown failing:**
  on the tree before the rework the new tests of the stream,
  of the refusal during a failed creation and of the hiding;
  on Block 3's tree the new file's tests, but the forward guard without a store.
- **The coordinating session:**
  the recorded tree and the builder's copy equal; the message;
  the changes to `login.js` and `app.js` read; the changelog's check, strict;
  `GUIDELINES/shared/tools/check` on the commit in a scratch clone.

## Proposed commit messages

- The plan: `chore(aps): +FirstOwner v1.0`
- Block 1:
  `feat(server): An open server can be kept open by a setting`,
  `fix(server): The first owner is created once`
- Block 2:
  `feat(ui): A server without users asks for its owner in the sign-in card`
- Block 3:
  `feat(ui): An open server is kept open after its address is entered`
- Block 4:
  `feat(ui): The owner can be created from the banner, the menu and Users`

## Change History

- v1.0 (2026-11-21): first revision, by `PLAN+`,
  from the owner's decisions on the phone check's finding
  that the first owner's form asks nobody (AP MobileApp's F30):
  D1 to D9 as the owner chose, D10-A to D16-A as recommended,
  D17 and D18 open.
- v1.1 (2026-11-28): every NOTE folded in at the owner's word before the
  retirement: NOTE FirstOwner v1.0: gate decisions; NOTE FirstOwner v1.0:
  how block 1 went; NOTE FirstOwner v1.0: how block 2 went;
  NOTE FirstOwner v1.0: how block 3 went; NOTE FirstOwner v1.0:
  how block 4 went.
