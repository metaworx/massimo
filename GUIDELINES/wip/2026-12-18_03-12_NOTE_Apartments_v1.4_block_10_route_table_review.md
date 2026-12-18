# NOTE Apartments v1.4: block 10 route table review

The review of D6, step 1 of Block 10:
Block 10's table of route modes against the plan and the code as Block 9 left it,
at "feat(server): A guest lands in its apartment, sees its stays,
and the page follows its scope as stays end".
What it changes goes into the next revision, which the owner starts with PLAN.

The routes were read from the registration itself:
a probe recorded every pattern as `register` received it, 232 of them,
the same 232 the regex of `registeredRoutes` finds.
Each was then called on the two-Cube rig of the apartment tests as two scoped users:
one with a current stay in `casa` whose role holds every capability,
and a `guest` with no stay at all, whose scope is the empty set.
Room 2 of KEQ0000100, in `other`, is outside both scopes.

## 1. Open decision

### D59. The Cube's room and device routes for a scoped principal

The plan's `room` mode lets a scoped principal reach `/cubes/{sn}/rooms/{id}/…`
and `/cubes/{sn}/devices/{rf}/…` for the rooms of its scope.
Of these 45 routes, 15 need a capability D4-A keeps:
`read`, `setpoint`, `lock` or `configure`.
The other 30 stay closed either way.

- **A (recommended):**
  no `room` mode.
  Every route under `/api/v1/cubes` is `unscoped`,
  and a scoped principal reaches its rooms through its apartment's routes alone.
  The reasons:
  - the page calls none of them for a scoped user:
    `rooms/route.ts` sends every room and device of an apartment's view
    to the apartment's routes;
  - a scoped user is never told a Cube's serial (9c),
    and `GET /api/v1/cubes` is `404` to it under either option,
    so these routes serve only someone who learned a serial elsewhere;
  - they answer what 9c strips from the apartment's view:
    the serials, the names the Cube holds, the findings, a device's lives;
  - the apartment's view leaves the device-level writes out on purpose:
    the new-battery mark, a device's settings and programme, the life restore;
    A keeps them out;
  - one resolver fewer, no filtered Cube lists,
    and fewer rows that must prove the `404` parity.

  This costs a scoped user that holds `configure`
  the new-battery mark and a device's own settings and programme,
  even in its own rooms.
  A later plan adds apartment twins where they are wanted.
- **B:**
  the `room` mode as planned, for those 15 routes.
  The wrapper resolves `{sn}` with `{id}` or `{rf}` to a room and checks it,
  their answers are stripped as 9c strips the apartment's view,
  and `…/life/restore` stays `unscoped` (R10).
  This costs a second way to the same rooms,
  with its own strip, resolver and parity tests.
  The Cube's lists (`…/rooms`, `…/devices`, `…/log`) need a mode too,
  which the table does not give them.

Under either option an integration's user linked to a scoped user (D8-A) finds no Cube,
since `GET /api/v1/cubes` is `unscoped`.
P3's plan in the Home Assistant repository covers that.

## 2. Every registered route, classified

By prefix, with the plan's mode, the proposed one (with D59-A),
and what a scoped principal meets at the end of Block 9.
"Answered" means the handler runs for any Cube, room or device.

| Routes | n | Capability | Plan's table | Proposed | End of Block 9 |
|---|---|---|---|---|---|
| `POST /login`, `/login/start`, `/login/finish`, `/login/second`, `/login/code`, `GET /login/providers`, `/login/oidc/…` (3), `GET /key-statements`, `POST /server-proof`, `POST /tokens/revoke`, `/integrations/requests…` (2) | 14 | `none` | not named | public: no principal, no mode | public |
| `POST /login/key` | 1 | `any` | not named, so `unscoped` | `self` | answered |
| `/me` and the 15 routes under it (token, password-mark, second-factor, stays, preferences, push), `POST /logout`, `GET /push/vapid` | 18 | `any`, `preferences`, `notifications`, `read` | `self` | `self` | answered |
| `/me/profile/…` (new, D46-A) | 23 | `any` | `self` | `self` | not built |
| `GET`, `POST /users` | 2 | `users` | not named | `maker` | the users it made (9e) |
| `/users/{name}/…` | 24 | `users` | `unscoped` | `maker` | own name answered (`selfOf`); a user it made answered; any other `404 user_unknown` (9e) |
| `POST`, `PUT`, `DELETE …/apartments/{id}/users/{name}/stays…` | 3 | `guests` | `apartment` | `maker` | `501` first (the guard); `403` without `guests` |
| The apartment's view: `…/{id}/rooms`, its config, program and setpoint, `…/devices/{device_uid}/setpoint`, `…/lock`, `…/events`, `…/events/ticket` | 10 | `read`, `setpoint`, `lock`, `configure` | `apartment` | `apartment` | its scope answered, else the `404` parity of 9c |
| Managing apartments: `/apartments`, `…/{id}`, `…/{id}/rooms/{room_uid}`, `…/{id}/labels…` | 10 | `apartments` | `apartment` | `unscoped` | `403 capability_required` |
| `GET /commands/{id}` | 1 | `read` | the caller's, without `cube` | filtered | its own commands, naming the Cube, the room number and the budget |
| `GET /log`, `GET /log/alerts`, `POST /log/alerts/{id}/settle` | 3 | `read` | filtered (Block 12) | filtered | every line; an alert of the house settled |
| `GET /cubes/{sn}/log` | 1 | `read` | filtered (Block 12) | `unscoped` | every line of the Cube |
| `GET /cubes`, `GET /cubes/{sn}` | 2 | `read` | `unscoped` | `unscoped` | answered: every Cube |
| `GET /cubes/{sn}/rooms`, `…/devices`, `…/events`, `POST …/events/ticket` | 4 | `read` | not named | `unscoped` | answered |
| `/cubes/{sn}/rooms/{id}/…`, `/cubes/{sn}/devices/{rf}/…` | 45 | 15 kept (above); 30 `rename`, `structure`, `pair`, `repair` | `room` | `unscoped` (D59-A) | the 15 answered; the 30 `403` |
| `/cubes/{sn}` pairing (3), restore (3), backup and backups (6), repair/reset (2), clock, reboot, refresh; `POST /cubes`, `/cubes/discover`, `PUT`, `DELETE /cubes/{sn}` | 21 | `read` (2 `GET`s), else dropped | `unscoped`: the `GET`s of pairing and restore, the backups, and the restore's 2 writes read as backups; 11 not named | `unscoped` | the 2 `GET`s answered; the rest `403` |
| `GET /system`, `GET /update`, `GET /app-link` | 3 | `read` | `/system` and `/update` `unscoped`; `/app-link` not named | `unscoped` | answered |
| settings, store, config, audit, roles, capabilities, providers, integrations, `backups/unserved`, server backups, keys and targets, `setup/backup`, the update's writes, restart, reload, reboot | 70 | dropped by D4-A, or `owner` (12) | `unscoped`; audit, capabilities, update, restart, reload and reboot not named | `unscoped` | `403` (`capability_owner_only` for the 12) |

By mode, proposed: public 14, `self` 19 (42 with the twins), `maker` 29,
`apartment` 10, filtered 4, `unscoped` 156.
By the plan's table: 32 routes are not named, besides the 14 public ones;
45 are `room` (D59);
27 have a mode that 9e and D55-A since contradict
(the 24 `/users/{name}/…` and the 3 stay routes);
and 10, the routes that manage apartments, have `apartment`,
where the capability they need is one no scoped principal holds.

Outside the table: `/healthz`, `/ca.crt` and the page's files,
which `routes()` gives the mux directly, with no principal.

At the end of Block 9,
27 of the 156 proposed `unscoped` routes are answered for a scoped principal
whose role holds every capability, 26 for the built-in `guest`;
the other 129 are `403`, not `404`.

## 3. Where the plan's table and the code disagree

- **`/users/{name}/…`** is `unscoped` in the table,
  and 9e answers there for the users a scoped maker made: D55-A's `maker`.
  - `maker` takes `GET` and `POST /api/v1/users`,
    all 24 `/users/{name}/…` routes (`DELETE` of the user and `…/register` among them),
    and the three stay routes.
  - The wrapper refuses a scoped principal without `guests` (`404`)
    and its own name (`404 user_unknown`, as a name it did not make, D46-A);
    the rest is the handlers' narrowing of 9e, with its parity:
    `404 user_unknown` for a user it did not make,
    `…/register` taking such a name as one to add,
    and the stay routes' `400 stay_outside_yours`.
- **"Apartment routes"** is one row for three kinds:
  - the 10 routes of the apartment's view are `apartment`, by 9c's resolver;
  - the 10 that manage apartments need `apartments`, which D4-A drops:
    `unscoped`;
  - the 3 stay routes are under `guests` since 9e: `maker`, not `apartment`.
    9e answers `400 stay_outside_yours` alike for an apartment outside the scope,
    a user it did not make and a window outside its own;
    the `apartment` mode would split that into a `404` and a `400`.
- **`/me/stays`** refuses a call through an integration, as the twins will,
  and a caller that is no user (9d, `refuseSelf`).
  The `self` mode admits, and the handler refuses.
- **`GET /commands/{id}`:**
  "without `cube`" is not enough.
  A guest's own command also names the Cube's room number or a device's serial (`target`),
  the Cube's duty cycle and memory slots (`result.budget`),
  and its steps' radio addresses and room numbers.
- **Log, alerts and settle** wait for Block 12,
  and until then a scoped user reads every line,
  and settles an alert that a person settles for the whole house,
  such as `device_returned`.
  `GET /cubes/{sn}/log` is a Cube route, `unscoped` under D59-A;
  Block 12's item 2 names it.
- **push and `push/vapid`** are `self` as planned.
  The push routes still need `notifications`, which D54-A keeps,
  and `push/vapid` needs `read`.
- **preferences** are `self` as planned;
  `GET /me/preferences/notify` asks no capability.
- **logout** is `self` as planned.
- **`POST /login/key`**, the app's sign-in by fingerprint,
  is missing from the table.
  As `unscoped` it would stop every scoped user of the app at its next start.
- **`/me/second-factor`** (the unlock) is under `/me`, so `self`;
  `DELETE /me/token` and `DELETE /me/password-mark` are too.
- **The twins of D46-A** are 23,
  every `/users/{name}/…` route but the user's `DELETE`:
  - `GET`, `PUT /me/profile`;
  - `GET`, `POST …/tokens`; `PUT`, `DELETE …/tokens/{id}`;
    `POST …/tokens/{id}/rekey`;
  - `POST …/register`;
  - `GET`, `POST`, `PUT`, `DELETE …/second-factor`;
    `POST …/second-factor/recovery`, `…/code`; `PUT …/second-factor/provider`;
  - `GET`, `POST …/identities`; `PUT`, `DELETE …/identities/{id}`;
    `POST …/identities/link/{key}`;
    `GET`, `POST`, `DELETE …/identities/link/pending/{code}`.

  `…/second-factor/code` answers `2fa_code_not_own`,
  as its original does for one's own account.
  It stays, to keep the set whole.
  Each twin needs its `actions` entry, equal to its original's:
  `register` audits by pattern,
  so without it a password changed through `/me/profile`
  writes no audit row and no command.
- **`Cache-Control: no-store`** is on no answer of the API today
  but the provider's return and the server's proof.
  The apartment's stream sets `no-cache`.
- **The `404` parity:**
  a scoped principal meets `403 capability_required` on 117 routes
  and `403 capability_owner_only` on 12, where the table's `unscoped` is `404`.
  `docs/api-v1.md`, "The apartment's view",
  says the management routes stay `403` for a scoped user;
  under the table they are `404`.
- **`/system`, `/update`, `/app-link`:**
  `/system` is `404` by D45-A, and `/update` by the table.
  `/app-link` is not named,
  and gives the box's addresses, its node id and its CA's key.
- **R10 (Block 2):**
  `GET` and `POST …/devices/{rf}/life/restore` need `configure`,
  which D4-A keeps.
  At the end of Block 9 a guest reads the preview of any device's life restore,
  and its run is the same route with the plan's hash.
  Under the table's `room` mode it would stay open for the guest's own devices.

## 4. Risks

### What a scoped principal reaches at the end of Block 9

No fence (D53-B), so Block 10's table must close these, by harm:

1. **Writes to every room and device of every Cube.**
   A scoped user keeps `setpoint`, `lock` and `configure`,
   the built-in `guest` holds `setpoint` and `configure`,
   and the Cube's routes check no room.
   A `guest` with no stay set room 2 of KEQ0000100, a room of another apartment,
   and the server took it (`200`, on the fake Cube).
   It reaches the setpoints,
   the configuration and the programmes of rooms and devices,
   the buttons' lock and the new-battery mark.
2. **The life restore of any device (R10).**
   The preview answers a guest,
   and the run rewrites a device's configuration by radio from the house's backups.
3. **The Cube's event streams.**
   A ticket and the stream of every Cube, with every room's live state,
   the devices' serials, other people's names and the Cube's notifications.
4. **The house in reads.**
   `GET /cubes` and `/cubes/{sn}` (serials, addresses, the link's state),
   the Cube's rooms and devices (serials, the names the Cube holds,
   the findings), a device's lives, configurations and programmes,
   the pairing and restore state, `/system`, `/update` and `/app-link`.
5. **The log.**
   `/log`, `/cubes/{sn}/log` and `/log/alerts` give every room's lines,
   with other people's names and actions,
   and an alert of the house that a person settles can be settled.
6. **A guest's own command** names the Cube's serial,
   the room's number and the budget.

All six hold for a guest whose scope is empty:
"a guest with no current stay reaches no room" holds in the apartment's view alone.

### What a guest needs that the table, as written, closes

- **`POST /login/key`** is not named, so `unscoped`.
  It must be `self`.
- **Its own name under `/users/{name}/…`** is `404` (D46-A),
  so every own-account call of the page moves to `/me/profile` in Block 10:
  - My profile (`src/profile/send.ts`, `src/shared/account.ts`):
    the record, the sessions and keys, the identities and their link,
    the second factor;
  - the unlock's factor set-up:
    `POST` and `PUT …/second-factor` in `src/signin/Unlock.tsx`;
  - the sign-in's password change:
    `login.js`'s `PUT /users/{name}` and `POST …/register`,
    and `src/index.ts`'s `PUT`.

  The plan names `userPath` and "login.js's two calls";
  `Unlock.tsx` and `src/index.ts` call too.
  `userPath` also serves the Users card, where the name is another's:
  only the own name moves.
- **The page's start and its poll** read `GET /api/v1/cubes`
  and `GET /cubes/{sn}` (the Cube's time zone),
  and the apartment's view keeps the Cube's stream open beside its own (7c).
  Under the table all are `404`,
  and `refresh` would say "cannot load" at every start.
  The page must skip them where `me.scope` is not null.
- **The page's notification toasts** came on the Cube's stream (7c).
  A scoped user keeps `notifications` (D54-A),
  so the apartment's stream should carry its own notifications,
  filtered by the scope when sent, as Block 11.3 does for push.
- **System info** (`#info`, open to `read`) reads `/system` and `/app-link`:
  hidden for a scoped user.
- **The log page** reads `/cubes/{sn}/log` in a Cube's view:
  for a scoped user it reads `/log`, without the Cube choice.
- **The failed sign-ins notice** settles through `POST /log/alerts/{id}/settle`
  (`src/signin/failed.ts`), and the log button reads `GET /log/alerts`:
  `filtered` must keep the own account's lines.
- Not needed: `GET /update` (asked for holders of `settings` or `update` alone),
  `GET /apartments` (9f reads `me.scope`),
  and the Cube's room and device routes (`rooms/route.ts`).

What the pages call for a scoped user:
- the sign-in (`login.js`, `providers.js`, `src/signin/`, `src/index.ts`):
  the public sign-ins, `/me`, `/me/password-mark`, `/me/preferences…`,
  `/me/second-factor`, `/logout`,
  and on its own name `PUT /users/{name}`, `…/register` and `…/second-factor`;
- the page (`app.js`, `header.js`, `src/`): `/healthz`, `/me`, `/me/stays`,
  `/me/preferences…`, `/me/push…`, `/push/vapid`,
  the apartment's view and its stream,
  `/cubes`, `/cubes/{sn}`, the Cube's stream, the log and its alerts,
  `/commands/{id}`, `/system`, `/app-link`,
  its own `/users/{name}/…`, and for a maker `/users` and `/users/{name}/…`.

### 4a. What the Android app calls

The app lives in `app/android/`;
its calls are in `ServerApi.kt`, `KeysLeft.kt` and `Sessions.kt`.
- Public: `/healthz`, `key-statements`, `server-proof`,
  `login/start`, `login/finish`, `login/second` and `tokens/revoke`.
- `self`:
  `login/key`, `logout`, `me`, `me/second-factor` and `me/token`.
- `unscoped`:
  `/app-link`, which it takes as a server without the link where it is `404`.
- On its own name: `GET` and `POST …/tokens`, and `DELETE …/tokens/{id}`.

The plan says the app's "two token calls" move in Block 16: they are three.
Until they move, and in any app from before Block 16,
a scoped user of the app cannot make the key its fingerprint sign-in uses,
list its keys when it signs out, or revoke a key by its id.
Its Server info shows no app link.
The page in the app's WebView is the page above.

## 5. Proposed changes to Block 10

### The revised table

| Mode | Routes | n |
|---|---|---|
| public | the sign-ins, the key statements, the server's proof, the revoke by code, an integration's request; no principal | 14 |
| `self` | `/me` and everything under it, `/me/profile/…` and `/me/stays` among them; `POST /logout`, `POST /login/key`, `GET /push/vapid` | 19 + 23 |
| `maker` | `GET`, `POST /users`; `/users/{name}/…`; the three stay routes | 29 |
| `apartment` | the apartment's view and its stream | 10 |
| filtered | `GET /commands/{id}`; `GET /log`, `GET /log/alerts`, `POST /log/alerts/{id}/settle` | 4 |
| `unscoped` | everything else, every route under `/cubes` among them | 156 |

What each mode does for a scoped principal; an unscoped one meets none of it:
- `unscoped`:
  `404`, checked in `authorize` before the capability,
  so the answer is the same whatever the principal holds.
  The body is the mux's own for a path no route serves.
- `self`:
  the route as for anyone, its capability still asked.
  A twin refuses as `selfOf` does.
- `maker`:
  `404` without `guests`, and `404 user_unknown` on its own name.
  The handlers narrow the rest (9e).
- `apartment`:
  9c's resolver.
- filtered: the handler narrows by the scope.
- Every answer carries `Cache-Control: no-store`.

The unit routes of AP HeatSource do not exist yet;
until its Block 9 they come `unscoped`, the default.

### The table test

- **How routes are registered:**
  the closures `api` and `apiApt` in `routes()`,
  and four helpers that take `api` as a parameter: `configRoutes`,
  `repairRoutes`, `serverBackupRoutes` and `newBoxRoutes`.
  The tests find the routes with a regex over the source,
  `registeredRoutes` in `openapi_test.go`,
  which knows `api(` and `apiApt(` alone.
- **"Fails on a route it does not know"** needs the routes as the server registers them,
  and an expected mode per route kept apart from the registration:
  a new route with no row then fails,
  and asserting a mode is not the registration checking itself.
- **The registration can carry the mode:**
  `apiSelf`, `apiMaker` and `apiFiltered` beside `apiApt` for `apartment`,
  with `api` staying `unscoped`, the default.
  The four helpers take `api` alone,
  so their routes stay `unscoped` by construction.
  Of the existing calls, 52 change their registrar;
  the 23 twins are new.
- **`register` records** each route with its capability and mode on the server,
  and the tests read that list from a started server instead of the regex:
  a regex for `api(` and `apiApt(` would miss `apiSelf(` and the others,
  and `TestOpenAPICoversRoutes`, `TestCapabilityTableCoversRoutes`
  and `TestAskTableCoversRoutes` would lose those routes without a word.
- **The test keeps its own table:**
  every route with the mode this review gives it.
  It fails on a registered route with no row, on a row with no route,
  on a mode that differs, and on a path value it cannot fill.
  It calls every route as each principal below and asserts by the mode.
- **Recommended:**
  the mode in the registration, the list recorded there,
  and the test's own table beside it.

### Verification rows to add

- The table test's principals:
  a scoped user with a current stay whose role holds every capability;
  a `guest` with no stay;
  a scoped maker, on its own name, a user it made, a user it did not make
  and a name no user has;
  a call through an integration whose user is linked to a scoped user;
  and an owner, for whom nothing changes.
- `unscoped`:
  the answer equals the mux's `404` for a path no route has, byte for byte,
  on a route whose capability D4-A drops (`403` at Block 9) and on an owner's route.
  A write refused so is an audit row, `refused`.
- `self`:
  `POST /login/key` with a scoped user's key opens a session.
  Logout, `/me/token`, push, preferences and `push/vapid` answer.
  `/me/stays` and a twin refuse a call through an integration.
- `maker`:
  without `guests`, `404`.
  On the own name, `404 user_unknown` with the body of a name no user has.
  The stay routes answer `400 stay_outside_yours` as before.
- The commands' filter: a scoped user's own command of a room in its scope
  answers without the Cube's serial, the room number, the budget and the steps.
  Its own command of a room outside the scope, another's and an unknown id
  answer one `404`.
- The log's filter until Block 12:
  the own failed sign-ins are listed and settled.
  No room's line is shown, and an alert of the house is `404` to settle.
- A ticket of a Cube's stream taken before its user was scoped is refused at its redeem.
- `no-store` on a `200`, a `4xx`, the mode's `404` and the apartment's stream
  of a scoped principal; nothing added for an unscoped one.
- Each twin's audit row and command row equal its original's.
- A guest in `make ui-test` requests no `/cubes…`, `/system` or `/app-link`:
  not at the start, not in the poll, not in the apartment's view.
  My profile, the unlock's factor set-up and the sign-in's password change
  go through `/me/profile`.
  System info is hidden, and the log reads `/log`.

### The split

By Block 9's pattern; each part is testable alone,
and none breaks the page or widens what a scoped principal reaches.

- **10a, the page:**
  where `me.scope` is not null, no read of `/cubes` or of a Cube's time zone,
  and no Cube stream; System info hidden, and the log through `/log`.
  Against Block 9's server this only skips calls.
- **10b, `/me/profile`:**
  the 23 twins and their wrapper,
  which takes the name from the principal and refuses as `refuseSelf` does.
  Their `actions` and `askRoutes` rows, OpenAPI, `api.d.ts` and the docs.
- **10c, the callers:**
  `userPath` for the own name, `login.js`'s two calls,
  `src/index.ts` and `Unlock.tsx` move to `/me/profile`; `make ui-test`.
- **10d, the filtered routes:**
  the commands' filter.
  The log, its alerts and the settle narrowed to the own account,
  which Block 12 widens to the stay windows.
- **10e, the modes and the table test:**
  the registrars, the recorded list and `registeredRoutes` on it,
  the check in `authorize`, `maker`'s refusals, `no-store`,
  the table test with the `404` parity,
  and the docs' "A scoped user", "The apartment's view" and "A scoped maker".
  It closes the house, so it goes last,
  when nothing a guest uses needs a route it closes.

## What the review settles

From the plan, D53 to D56 and the hand-offs, with no decision of its own:
- The mode is checked in `authorize` before the capability;
  `unscoped` answers the mux's `404` whatever the principal holds,
  so an existing target and an unknown one answer alike by construction;
  `apartment`, `maker` and filtered keep their handlers' parity.
- `POST /login/key` is `self`.
- `GET` and `POST /users` and the three stay routes are `maker`.
- The routes that manage apartments are `unscoped`,
  `404` where 9c documented `403`.
- `/app-link` is `unscoped`, as `/system`:
  a guest adds the server to the app through its invitation (Blocks 15 and 16).
- `…/life/restore` is `unscoped` for a scoped principal under either option of D59 (R10).
- The commands' filter is built in Block 10, and Block 11's item 4 goes.
  A scoped caller gets its own command of a room in its scope,
  with its id, action, state, status and times,
  and the result's `ok`, `confirmation`, `discarded` and error code.
  Anything else is `404 command_unknown`, as an unknown id.
- Until Block 12, the log, its alerts and the settle give a scoped principal
  its own account's lines alone, which `me.failed_sign_ins` lists.
- The twins are every route under `/users/{name}/` but the user's `DELETE`, 23,
  each with its original's `actions` entry and `askRoutes` row.
- `no-store` covers every answer to a scoped principal,
  the mode's `404` and the apartment's stream among them.
- The app's three token calls move in Block 16, in the same release;
  the upgrade note says that a scoped user needs the app Block 16 ships.

## Left for later blocks

- **Block 11:**
  item 1, the Cube's ticket `404`, is done by 10e.
  The apartment's stream carries a scoped user's own notifications,
  filtered by the scope when sent,
  since the Cube's stream no longer opens for it.
- **Block 12:**
  item 2's `GET …/log` of a Cube is `unscoped` under D59-A.
  The windows apply to `/log`, `/log/alerts` and the settle,
  which 10d gave the own account alone.
- **Block 16:**
  the app's token calls are three, not two.
