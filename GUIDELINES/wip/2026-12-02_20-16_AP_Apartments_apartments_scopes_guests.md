# AP Apartments v1.6: Apartments, scopes and guests

## TL;DR

Rooms from any Cube are gathered into apartments, whose users see and control those
rooms alone; a guest is invited by a link and a one-time code, for the dates of a stay.

- Built (Blocks 1–12): device lives and replacement, apartments with stays, labels,
  the apartment view, proxy switches, scopes, route modes, stream, push and log by stay
- Access: role → role ∩ scope, refused by default; a guest's page and app find the way home
- Guest roles: `guest` flag on any role, six capabilities at most
- Login names: e-mail addresses, a rule setting
- Invitation = guest user + one-time code; link, QR, card; the app joins by the link
- First sign-in: password, codes or a provider
- Remaining blocks → parallel teams, builder + reviewer each

Apartments ships in v0.22, after v0.21 (built on `feat/0.21`),
whose pages it brings to scoped users.

### Blocks

1. Devices and their lives in the store; room and life on log rows (done)
2. Device lives in the API: move, revival, replacement (done);
   2a: replacement and returning devices (done)
3. Device lives in the page: the questions, the ⋯ menu entries,
   the return alert (done)
4. Apartments: tables with stays, key, capability, routes,
   the membership guard (done)
5. Labels: four tables, the name resolver (done)
6. Label languages setting and the shared `NameField` (done)
7. The apartment view: routes, merged stream, picker (done)
8. Proxy switches and the shared-LAN alert (done)
9. The scope bound: principal and clock, made users, integrations, `me`,
   `me/stays` (done)
10. Route scope modes in parts 10a to 10e: the page, `/me/profile`, its callers,
    the filtered routes, the modes and the table test (done)
11. Stream (with its timer and replay bound),
    push and notifications for a scoped principal (done)
12. The scoped log window by stays; the membership guard lifted (done)
13. Guest roles: the `guest` flag's writes, `guestOf`, the form and the editor
14. Login names: e-mail addresses and `auth.user_names`
15. Invitations by one-time code: 15a store, 15b server, 15c the maker's page,
    15d the guest's page
16. Joining from the app: 16a the host page, 16b the app, 16c the token calls,
    16d the emulator test
17. Documents, roadmap and follow-ups
18. Provider choice at the first sign-in (D37-C): 18a server, 18b page
19. The pages of v0.21 for a scoped user: waits for `feat/0.21`

## Discussion

The owner's evaluation ran in five rounds (2026-11-28 to 2026-12-02), untracked.
A review of v1.0 followed (2026-12-02), untracked too.
Four more evaluations (2026-12-11 to 2026-12-14), untracked, settled D32 to D46.
D47 to D60 (2026-12-14 to 2026-12-18) came while Blocks 3 to 9 were built,
D62 to D68 (2026-12-20 to 2026-12-25) while Blocks 10 to 12 were.
Four surveys of the code (2026-12-25) corrected Blocks 13 to 16 and 18 for v1.6.
Block 10's review of the route table (D6) is folded in too,
"NOTE Apartments v1.4: block 10 route table review".
What all of them settled is written out here, so this plan stands alone.
Every name below is a placeholder (`KEQ0000000`, `JEQ0000502`, `0a0101`, `anna`).

### Decisions taken by the owner

| # | Decision |
|---|---|
| D2-B | Labels on rooms, devices, apartments and roles; a room reads the same in every apartment |
| D3-B | The apartment is the access group; a user is in one apartment or more and gets the union of their rooms; a user in none is unscoped, as today |
| D4-A | Changed by D54-A (`notifications` joins) and D60-B (a guest role holds six capabilities); `units.*` exist once AP HeatSource builds them. As first taken: A scoped principal keeps only `read` (filtered), `setpoint`, `lock`, `configure`, `preferences` and `guests`, and `units.read` and `units.control` (filtered by the units of its apartments; AP HeatSource, 2026-12-03); every other capability is dropped while a scope applies |
| D5-A | A key carries its user's scope; a user made by a scoped user is bounded live by its maker's scope; only an unscoped holder of `users` widens or re-parents it |
| D6 | The filter of every surface is reviewed by an agent before it is built (Block 10, step 1) |
| D7-A, D22-A | A scoped user's log: rows of rooms in its scope, from its grant; `log.room_id` and `log.device_id` written with each row |
| D8-A | An integration's user linked to a scoped user takes its scope; a scope on the integration itself is deferred |
| D9-A, D11-A | Massimo enforces; guests live in Massimo and do not use Home Assistant |
| D10-A | The owner sends the invitation; the server sends no mail |
| D12-A | `apartments`, `apartment_rooms`, `apartment_users` |
| D14-C | Every app link on `app.massimo.metaworx.ch` |
| D21-A | Login names take `+` and `'`, up to 254 characters |
| 7.1, 7.2 | One Home Assistant installation; a scoped user sees nothing Cube-level |
| Q1 | When a maker stops being scoped (removed; cleared of its scoped flag or its bound, D56-A; or, without the flag, out of its last stay row), its last effective scope is copied to the users it bounds |
| Q2 | The proxy's lack of sign-in is documented; plus a global and a per-Cube proxy switch, and an alert while a proxy listens and an apartment has a user, settled when either ends or by an owner |
| Q3 | A guest role may hold `guests`, so guests may invite guests; the built-in `guest` does not hold it |
| Q4-A | Each device row keeps the `tenant.id` its key was made with (`key_tenant`) |
| Q5-A | Membership answers `501 scope_not_enforced` until the last access-control block lands |

### Decisions this plan takes as recommended

| # | Taken | In short |
|---|---|---|
| D13 | A | One row per device life; uuid = UUIDv8 of keyed device part (60 bits), keyed Cube part (48), life (14); a new life offered on a move, an ended life on re-pairing, a predecessor by `replaces_id`; never automatic |
| D15 | A | `roles.guest`, set by holders of `roles` |
| D16 | A | An apartment's uuid in the API and a short `key` for people; no `APT` serial |
| D17 | A | A label lives as long as its target's row |
| D18 | A | One label table per target type, strict foreign keys |
| D19 | A | Role labels without seeding |
| D20 | A | `labels.languages`, empty by default; one shared `NameField` with a globe and a count |
| D23 | A | `auth.user_names`: `any` (default), `email`, `email_mx`; checked when a name is made |

### Decisions on Block 2's open questions (2026-12-03)

The NOTE on how Block 2 went asked six questions; the owner answered them on
2026-12-03. The orchestrator numbered its three questions D4 to D6; they are D24 to D26
here, since D4-A, D5-A and D6 above are other decisions. The owner's answer to D24
replaces the NOTE's recommended "no".

| # | Decision |
|---|---|
| D24.1 | Linking a predecessor with `replaces` **ends the predecessor's life** |
| D24.2 | **An active predecessor can be replaced.** Active: the device is in the Cube's device list and has an open, answered life. Before anything is sent the user chooses: **(a) out of its room**: unlinked from every device it is linked with, kept paired, put into room 0 and named `<serial> <type word>` (`KEQ0000000 thermostat`); or **(b) off the Cube**: unlinked from every device, then unpaired. Both are radio writes through the existing configuration and removal writes, bytes only from `internal/protocol/cube`, with the preview, the duty cost and a plan hash, as the restore of Block 2 |
| D24.3 | **The new device takes the predecessor's name and is put into the predecessor's room**; the run applies both, the room move a radio write in the same preview |
| D24.4 | **A re-paired original device starts a new life**; a replaced life is not offered for revival |
| D24.5 | **A replaced, hidden device that comes back** (lost, not dead) and reappears on the Cube **starts a new life**, and a warning alert `device_returned` is logged. It is settled automatically when the device leaves the predecessor's old room or is assigned to another room, or by hand through the log's existing settle |
| D24.6 | A predecessor with an open life that is not in the Cube's device list is **hidden**: it is replaced without asking, its life simply ended, except `hidden_in_room` (D50-D) |
| D25 | Name, labels and room stay an **offer** in the preview; the confirmed run applies name and room (D24.3); labels come with Block 5 |
| D26 | The restore does not cover mode and setpoint |
| R10 | Without `backup`, the restore preview hides the source Cube's serial and `backup_id`; its routes are looked at again in Block 10's review (D6) |
| R11 | `replaces` across Cubes for the same `device_key` is refused with a code of its own, `replaces_other_cube_same_device` |
| R15 | A `replaces` link writes a `device_replaces` log row; a "new" answer writes none, the audit is enough |

How this plan reads them (taken here, 2026-12-03):

- **The Cube's device list** is the visible one (`view.Devices`): a device on the hidden
  list (`MASSIMO_CUBE_<SN>_IGNORE`) or in the hidden room is not in it.
  A device the Cube no longer names at all has no open life (Block 1's sync ends it).
- **The type word** of (a) is a fixed English word, written to the Cube's metadata:
  `thermostat` for both radiator thermostats, `wall thermostat`, `window contact`,
  `eco button`, the words of `i18n/en.json`'s `type.*` keys, the radiator's shortened as
  the owner's example has it.
  Not a key the page translates: the Cube's names are read by every client, the original
  software and Home Assistant's `maxcube` among them, which would show the key.
- **D24.3 with D25:** the preview's `offer` shows the name and the room the run will
  apply, and the steps that apply them; confirming the preview is accepting them.
  The user renames or moves the device afterwards as any device.
  Where the predecessor has no room on this Cube (the hidden room, another Cube),
  the offer has no room and nothing is moved.
- **D24.4 against Block 2's revival:** the sync offers no revival (no provisional life)
  where the last ended life has a successor; it starts an answered life.
- **D24.5's room** is the predecessor's room when its life ended, the one its successor
  took; where it had none, only an assignment to a room, or a person, settles the alert.
  A device removed from the Cube has left the room too.
- **An active predecessor on another Cube** is refused (`replaces_active_other_cube`):
  its writes would go to another Cube and its room cannot be taken; the user parks or
  removes it on its own Cube first.
  A provisional predecessor is refused (`replaces_unanswered`): answer it first.

### Decisions of 2026-12-09 and 2026-12-10

The gate of 2026-12-09 numbered its three questions D1 to D3; they are D28 to D30 here,
since D1 to D3 above are other decisions.

| # | Decision |
|---|---|
| D27-C | The owner, 2026-12-10: the review's T9 is skipped here. T9 was the file splits: `devicelife_replace_test.go` at 661 lines, and `repair_api.go` and `logalerts.go` over 500 (each already over 500 on main before this branch). Instead docs/roadmap.md gets a general cleanup of the long files at the end of v0.20, once Apartments and HeatSource have landed. D27-A (split on the branch, its own code only) and D27-B (split on main first) were not taken |
| D28 | The gate's D1-A: the move path's master fix and the `000000` finding went to AP FakeGroup, whose v1.1 Block 6 added the shared helper `cubeio.SettleMasters`; Apartments uses that helper |
| D29 | D2-A: a room left with only a WT gets the WT as master; `000000` only when no RT or WT is left |
| D30 | D3-A: the migrations kept their numbers on the branch until main had SecondFactor's `0200`; the first merge of main after that renumbered them to `0300` and `0301`, done on 2026-12-10 |

Also taken by the owner:
- **2026-12-09, replaced on 2026-12-25 (v0.22, above):** Apartments ships in v0.20.
  Nothing of it merges into main before `maint/0.19` is cut (`make freeze 0.19`).
  Merges of main into the branch go on.
  Its `CHANGELOG.d` bullets are Added ones for 0.20, plus Security where this plan
  already says so.
- **2026-12-10, the order for T5:** first the move path split into a plan half and a
  run half (AP MoveSplit, merged into main); then main merged into the branch; then T5
  on the plan half. This replaced T5's first design, a single call of `SettleMasters`
  in place of `masterOf`.
- **2026-12-10:** the plan's revisions from v1.3 on are committed on feat/apartments and
  pushed with the code. v1.1 is on main and maint/0.18, and v1.2 is on feat/apartments.
- **Migrations go by release:** `01xx` is 0.18, `02xx` is 0.19, `03xx` is Apartments.
  This branch's are `0300_devices` and `0301_devices_replaced`, after main's
  `0201_second_factor`; both declare min_reader 201, since the loader refuses a
  min_reader below the previous migration's.

### Decisions of 2026-12-11 to 2026-12-14

The owner took these after four evaluations: Apartments against what Dropdowns and
SecondFactor landed on main, the invitation as a one-time code, and a guest's stay as
dates. Each letter is the option taken; the others are named where they matter.

| # | Decision |
|---|---|
| D32-A | The replacement and the life restore are own entries in the device's ⋯ menu, drawn by the shared repair parts: the preview, the cost and the Run… question of `shared/repair.tsx` are extracted into a part both use, and the two routes keep their own gates (`structure`, `configure`), not `repair`. B (add both to the repair box's list, which needs `repair` on top) and C (a question of their own, which copies the preview) were not taken |
| D33-A | The replacement's question is a warning for both choices: "out of its room" ends the predecessor's life and moves it to room 0, "off the Cube" removes it. B (normal for the first) was not taken |
| D34-D | An invitation is a guest user, made by the maker, plus SecondFactor's one-time code with `replaces_password`. Apartments drops its own `invitations` table, its code hash and its redeem route, and adds no lookup route. A partly stood: a sign-in by a code opens a session that is not marked, which SecondFactor's own rule already handles; makers reset and give codes (D36); a maker that needs a factor is unlocked first, by SecondFactor's rule. B and C are void, since the role flag they rested on is gone (marked capabilities replace it). E (an own table built from the code's parts), F (as planned) and G (D without the parts that touch SecondFactor's code) were not taken |
| D35-A | The plan is revised once, before Block 3: this revision. B (a NOTE per block) was not taken |
| D36-A | A maker may give a one-time code to, and reset the second factor of, the users it made, and only those. On main `mayGivePasswordCode` is `maySetPassword`, which already admits a `guests` holder for a guest it reaches; `mayReset` still needs `users`. Block 9 widens the second and narrows "reaches" to "made". B (owner or `users` holder only) was not taken |
| D37-C | The password step of the one-time-code sign-in lists the providers: the guest picks one, the browser goes to the provider, the account is confirmed and linked, and a failure brings the step back with Retry, another provider, a password or a new code. The pending step stays alive across the round trip, and the code is spent and the identity linked in one transaction, only on success. It is Block 18, built after Blocks 15 and 16. Until then D37-A applies: the guest links a provider in My profile after the first sign-in. B is void under D34-D; D (the maker pre-links the e-mail) was not taken |
| D38-A | The link carries name and code in the fragment: `<server>/#invite=<code>&user=<name>`. The invitation card also offers **Link without the code** (`#invite&user=<name>`), with the code shown beside it. The page only fills the form, never submits, and `history.replaceState` clears the fragment. B (name only, always) was not taken |
| D39-A | A guest that exists and needs a code asks its maker, by messenger. The maker's guests list has a **New one-time code** button that asks first and warns that it removes the password and ends the sessions. The sign-in card says "Ask the person who invited you for a new code". No request route. B (a request in the sign-in card) was not taken |
| D40-A | A code has its own life: `Life` in `SetupCodeUse`, 1 hour to 30 days, default 7 days, cut at the account's end (`users.expires_at`), not at a stay's end. Apartments builds it in Block 15, with a NOTE on AP SecondFactor, whose rule for codes changes. B (7 days for all) and C (up to 60 days) were not taken, nor D (cut at the last stay's end) |
| D41-A | As first taken; the columns are `starts_local` and `ends_local` under D51-E. A stay's dates live on the membership: `apartment_users.starts_at` and `ends_at`, nullable, half-open `[starts_at, ends_at)`. Both null = always; a start only = open end; an end only = from the row's creation until then. They go into Block 4's migration (Block 4 is not built; the number is `0302`). `users.expires_at` stays the account's end, a separate thing. It replaces D7-A's "from its grant" by the stay windows (Block 12). B (a start date on the user) and C (both) were not taken |
| D42-A | A user whose role carries the guest flag is always scoped: the empty set where it has no membership. D3-B's "a user in none is unscoped" holds for the other roles. The `roles.guest` column moves from Block 13's migration into Block 9's; Block 13 keeps the rules and the editor. Guests that exist before Apartments see nothing after the upgrade until a maker puts them into an apartment; the upgrade notes say so. B (only the rule that any row scopes) was not taken |
| D43-A | As first taken; `ends_at` reads `ends_local` under D51-E. One row per stay; no unique (apartment, user). Stays of one user in one apartment may not overlap (`409`). Ending a current stay sets `ends_at` to now; a coming stay is deleted; past rows stay, and a holder of `apartments` may purge one. A stay has its own id: `POST …/{id}/users/{name}/stays` adds, `PUT` and `DELETE …/{id}/users/{name}/stays/{stay}` change or end one. These replace Block 4's `PUT` and `DELETE …/{id}/users/{name}`, and keep the Q5-A guard. B (one row per apartment and user, updated per stay) was not taken |
| D44-A | **Replaced for stays by D51-E (2026-12-16).** As first taken: Instants (UTC, RFC 3339) in the API and the store. The form takes date and time in the server's zone, with defaults 15:00 (start) and 11:00 (end), so a changeover day has two guests. B (whole days) was not taken |
| D45-A | Shapes as built in Block 9 (item 4). As first taken: apartments with labels, `{key, label}`, the list as the home screen of a guest with no current stay. `GET /api/v1/me` carries only what the principal holds: the current `scope` (apartments with labels), `scope_until` (the next start or end after now), `has_stays` and `time_zone` (the server's; `/system` is `404` to a scoped user). `GET /api/v1/me/stays` lists the stays: one entry per stay, `{id, apartment: {key, label}, starts_at, ends_at, state}`, `state` being `current`, `coming` or `past`; a stay that is not current shows labels and dates only. It is the home screen of a guest with no current stay. A `stays` list inside `me` was not taken |
| D46-A | As first taken; Block 10 now treats `/users/{name}/…` as `maker` (D55-A), the own name answering `404 user_unknown`, and the app has three token calls. `/api/v1/me/profile/…` twins the `/api/v1/users/{name}/…` routes a user may call on its own account: its record (`GET`, `PUT`), tokens, register, the second factor and its subroutes, identities and the link routes; not `DELETE` of the user. A wrapper sets the name from the principal (`r.SetPathValue`) and refuses where `selfOf` would (no user, or through an integration). Block 10 builds it. Block 10's `self` mode covers everything under `/api/v1/me`, `/me/profile/…` and `/me/stays` included, while `/users/{name}/…` stays `unscoped`. The page's `userPath` helper (`ui/src/shared/account.ts`), login.js's two calls and the app's two token calls use it. The prefix is `profile` because `/api/v1/me/second-factor` already exists and unlocks a session |

Settled in the text, with no decision of their own:
- The scope's existence rule, the clock rule for the bound, the Q1 copy, the stream's
  timer and the page's reload (Design summary, Blocks 9 and 11).
- The log window by the user's own stay windows (Block 12).
- An index on `apartment_users(user_uuid)`, since every request reads it (Block 4).
- A scoped maker gives stays only inside its own windows for that apartment (Block 9).
- An invitation sets no `users.expires_at` unless the maker fills "account ends".
- The first sign-in step's answer carries `invitation: {by, apartments}` after the
  right code, and there is no lookup route, since it would be an oracle (Block 15).
- Block 3 reads the components that landed on main: the floating `Question`, the ⋯
  menus, the shared repair box, greyed controls with a tip, and `askRoutes` rows for
  every write route under `guests`, `users` and `roles` (Blocks 3, 9, 10, 13, 15).

Migrations, as built: `0300_devices` and `0301_devices_replaced`,
then `0302_apartments`, `0303_labels` and `0304_cubes_proxy_enabled`,
each with min_reader 202, and `0305_scope_bound` with min_reader 305 (D57-A).
The loader refuses a migration whose min_reader is below the previous one's.
The next free number is `0306`; no block but 19 needs one.
Block 19 renumbers them to `05xx`, since `03xx` is v0.20's block and `04xx` v0.21's.

### Decisions of 2026-12-14 to 2026-12-18

The owner took these while Blocks 3 to 9 were built,
some in answer to the questions the blocks' reviews put.
Each letter is the option taken.

| # | Date | Decision |
|---|---|---|
| D47-A | 2026-12-14 | **The line is 0.22 since 2026-12-25.** As first taken: Apartments builds for the release line 0.20: `packaging/line` says 0.20 on the branch, and the branch's changelog fragments live in `CHANGELOG.d/0.20/` ("build(packaging): Apartments builds for the release line 0.20, with its changelog fragments"). Main's line file stays 0.19 until the freeze of 0.19 moves it |
| D48-A | 2026-12-14 | The server answers what the device-lives page needs, built in Block 3: `GET …/devices/{rf}/lives` lists a device's lives; `GET …/devices/{rf}/predecessors` lists the lives it may replace, in the states active, unpaired, hidden and ended, of its own type family only (an RT and an RT+ are one family; a WT, a shutter contact and an eco switch are each a family of their own); the life view gains `restorable`. A replacement by another family is refused with a code of its own, `replaces_other_type`: "by type alone; an RT cannot be replaced with a WT or vice versa" |
| D49-A | 2026-12-15 | S2's retry: the room a failed move left is held in memory, taken from the move's `store` life error. S2 is offered only for that life, while the device is still in the remembered room. A restart loses it, a benign loss: one life is kept in the new room. There is no migration, and `LifeStartRoom` is gone |
| D50-D | 2026-12-15 | A predecessor on its own Cube's hidden list (`MASSIMO_CUBE_<SN>_IGNORE`) that the Cube still has in a room other than 0 or 255 is the state `hidden_in_room`. It is replaced as an active one is, with the choice "out of its room" or "off the Cube", and then the new device moves into the room. This sets D24.6's "a hidden predecessor is replaced without asking" aside for this case. A hidden-list device on another Cube stays as it is: linked, with no room taken over. A (the limit as documented) and B (refused with a hint) were not taken; the owner chose D after asking about hidden rooms |
| D51-E | 2026-12-16 | The owner's own design, replacing D44-A for stays. Stays are stored as apartment-local date-times (`starts_local` and `ends_local`, minute precision). At check time they are converted to instants by the apartment's zone: a skipped time becomes the instant after the gap, and a repeated time its first occurrence. The zone is the apartment's optional IANA zone, else the server's zone setting (`PUT /api/v1/settings`, capability `settings`), else the OS zone. The server setting is initialised once from the system's zone, and a warning alert is raised while it is UTC, a fixed offset or not geographic. The Cube's zone rules are stored on change, and used only for a mismatch hint. There is no per-Cube override |
| D52-A | 2026-12-17 | An apartment has a user, for Block 8's alert, while a live stay of it is current or coming, not past; checked at the triggers, at the start and once a minute. B (any live row of any date) was not taken |
| D53-B | 2026-12-17 | No fence in Block 9. Blocks 9 and 10 ship together (one pull request, or never released apart), since until Block 10 a guest reaches what the built-in guest reaches today. A (an allow-list of routes in Block 9) was not taken |
| D54-A | 2026-12-17 | `notifications` joins D4-A's kept list, and Block 11 filters push by the scope at send time. B (no push for guests, Block 11's item 3 struck) was not taken |
| D55-A | 2026-12-17 | A fourth route mode, `maker`, in Block 10's table: its routes answer for the users the caller made, and `404` for anyone else. B (no D36-A rights for scoped makers) was not taken |
| D56-A | 2026-12-17 | A sticky `users.scoped` flag: the first stay row sets it, and only an unscoped holder of `users` clears it, as with `bound_by_maker`. No purge or restore widens a scope by accident. B (the plan's rule, documented) was not taken |
| D57-A | 2026-12-18 | Migration 0305 raises min_reader to 305: a binary for 0.19 or older knows no scope, so it refuses the store and names the downgrade instead of giving every scoped user its role's whole house. Its down part disables every user 0.20 scopes, until an owner turns each back on (precedent: `0202_second_factor_marks`, fail-closed). B (keep 202 and document the widening) was not taken |
| D58-A | 2026-12-18 | The stay routes ask for the password as a role or a later end does: `POST` of a stay asks, `PUT` asks where the stay comes to cover an instant it did not, `DELETE` never asks (as `PUT /users/{name}` asks only for an end later or removed). B (never, as Block 4 had it) was not taken |
| D59-A | 2026-12-18 | Block 10 has no `room` mode. Every route under `/api/v1/cubes` is `unscoped` for a scoped principal, and its rooms are reached through its apartment's routes alone. B (the `room` mode for the 15 Cube routes a scoped user keeps) was not taken. The owner added: a set of capabilities incompatible with the guest role, `configure` among them ("configure, and any other?"), which led to D60-B |
| D60-B | 2026-12-18 | A role with the guest flag can never hold `configure` nor any capability D4-A drops; `lock` stays allowed. The store refuses them on a guest role, and migration 0305 strips them from guest roles, so the built-in `guest` loses `configure`. A scoped resident whose role is not a guest role keeps `configure` |

D44-A is replaced for stays by D51-E, wherever this plan states it.
D4-A is changed by D54-A (`notifications`) and D60-B (the guest set).
D45-A's shapes are those of Block 9's item 4.
D41-A's and D43-A's columns are `starts_local` and `ends_local` (D51-E).
Under D55-A `/users/{name}/…` is `maker`, not `unscoped` as D46-A first had it,
and the own name there answers `404 user_unknown`.

### Decisions of 2026-12-20 to 2026-12-25

The owner took these while Blocks 10 to 12 were built and main was merged.
Each letter is the option taken; D61 was withdrawn unasked, its point being D50-D's.

| # | Date | Decision |
|---|---|---|
| D62-A | 2026-12-20 | A scoped maker that holds `guests` sees and settles the failed sign-ins of the users it made, beside its own; never an alert of the house |
| D63-B | 2026-12-21 | A scoped user is told, on its stream and by push: `window_open`, `battery_low`, `battery_weak`, `device_error`, `frost` and `device_stale` of its rooms, its own `second_factor`, and `cube_offline` and `cube_online` for a Cube that holds a room of its scope, without the Cube's serial or name. A (without the two Cube kinds) was not taken |
| D64-A | 2026-12-21 | A log window starts at the later of the stay's start and the stay's entry, so a stay entered late opens nothing from before it was written. The owner's rule on names came with it: "the log may only ever show usernames for users that are created by the guest themselves, never the username from another guest or user" |
| D65-A | 2026-12-21 | A call through an integration for a scoped user gets that user's own account's lines alone, none of its rooms' |
| D66-A | 2026-12-21 | A guest settles only its own failed sign-ins and those of the users it made. The alerts of its rooms are listed without `settle`; a settle of one is `403 alert_settle_forbidden`. B (it settles them for everyone, as Block 12's item 2 had it) and C (a settle per user) were not taken |
| D67-C | 2026-12-25 | A guest takes its session to the home address as anyone does, in the browser and in the app: `GET /api/v1/app-link` and `POST /api/v1/me/handover` are `self`, in full. A (no) and B (the browser alone) were not taken. It replaces Block 10's `unscoped` for `/app-link` |
| D68-B | 2026-12-24 | A log line that waited for the writer while a restore removed its room, device, command or user is kept without the dead reference. Where a user is gone both user references are cleared, and the line says "by a removed user"; a scoped reader is not told so. A (a line of a removed user still dropped) and C (all dropped, as main did) were not taken |
| - | 2026-12-25 | **The release plan:** v0.20 is AppPages and MobileApp's Block 1; v0.21 is all Cubes on one home page, HouseSettings and SetpointHistory, built on `feat/0.21`; **v0.22 is Apartments**, "and the pages of v0.21 for a user limited to an apartment" (docs/roadmap.md, item 27). It replaces the v0.20 of 2026-12-09 and D47-A's line. Nothing of Apartments goes to main before `maint/0.21` is cut |
| - | 2026-12-25 | **The build:** the remaining blocks are tried in parallel teams, each a builder with its own reviewer (Implementation Plan, "Parallel teams") |

### Open decisions of v1.6

None of the three holds a team up: each names the part that waits for it.

| # | Question | Recommended | Else |
|---|---|---|---|
| D69 | A scoped user's keys, made and revoked by the app under its own name (16c) | A: the server runs the three token routes under the own name as their `/me/profile` twins, for a scoped user too. Every app already installed then works, and a revoke revokes. It is an exception to D46-A's `404` on the own name, for these routes alone, and gives nothing the twins do not | B: the app moves to `/me/profile/tokens…` with a fallback, as v1.5 planned; an app older than v0.22 cannot make a guest's key, and may take a live key for a revoked one |
| D70 | An invitation opened in the app: a new guest has no password, and the app's add flow asks for one, since the password proves the server (AP AppPages) (16b) | A: an invitation skips the password sheet and goes to its existing last question, "only the link says it is yours"; then the server opens at the code | B: the password sheet first, whose "I sign in another way" leads to the same question |
| D71 | **Scan QR code** in the app, planned since v1.0 (16b) | A: dropped. The phone's own camera opens the link in the app, and pasting a link is built | B: built with ZXing (Apache-2.0) and the camera permission |

### Taken by v1.6 for Blocks 13 to 16 and 18

The surveys found these points open; each follows a rule that exists.

- **Turning a role's flag off** widens its users to what the role allows, so it takes
  what enabling a role takes (`mayEnableRole`): the caller holds the role's
  capabilities itself. It asks for the password.
- **Turning it on** for a role with users asks first, naming how many lose the house at
  once; no password, since it only narrows.
- A new role may be made with the flag (`POST /roles` and its form).
- `GET /api/v1/me` tells a holder of `guests` the guest roles it may give:
  it cannot read the roles list.
- `ClearBound` and `ClearScoped` check, in their own transaction, that the row is
  still the one judged, as every other write of a user does.
- **`email` as a name:** ASCII, one `@`, a dot in the domain; an IDN in its punycode form.
- A user a provider would create under a name that is taken is refused, under `email` and
  `email_mx`: `anna@example.com-2` is no address. The other levels keep the suffix.
- The users list marks a name by its form alone; it looks nothing up.
- The rule against a password that holds the name reads the part before the `@`.
- **An invitation is for guests:** a user whose role is no guest role is refused
  (`409 invitation_not_guest`) and gets a stay on the apartment's card.
- **Signed in already** when an invitation opens: the page asks to sign out first.
- The links carry the server's configured addresses, never the request's.
- **Who may invite** follows from the stay routes: an unscoped holder of `guests` needs
  `apartments` too, so the seeded `manager` cannot invite until its role holds it.
- The host page hands the code to the app in an `intent:` that names the app's package.

### Gap decisions of Blocks 3 to 9

The building sessions took these where the plan left a point open,
following the plan, its decisions or the code.
Only what binds a later block or the plan's design is kept here;
how a block was built is in its commits.

**Blocks 3 and 4**
- An end must lie after now.
  Ending a stay now writes the apartment's local minute.
- A role with `apartments` and without `read` sees the rooms' names;
  only the room picker needs `read`.
- An apartment whose zone disagrees with the rules of its Cube
  (the lowest serial among its rooms') carries `time_zone_mismatch`.
- D50-D, built in Block 3: a device on its own Cube's hidden list that the Cube
  still has in a room is `hidden_in_room` and is replaced as an active one is.
  Open for the owner's word, in Block 17's follow-ups:
  a hardware test of two WTs in one room.

**Block 5**
- In `…/labels/{lang}` the label of no language is `default`;
  any of the six languages is accepted whether or not `labels.languages` lists it.

**Blocks 6 and 7**
- `GET /api/v1/me` gives `label_languages` to a caller that may write a label,
  so that a field shows its globe without `settings`.
- 7a: a hidden, moved or unreachable target answers exactly as an unknown one (code, text,
  parameters); `apiApt` is the seam Block 10 reuses.
  A room names its Cube by the keyed part (`cube`, 12 hex digits),
  never a serial.
- 7b: a ticket's target is `cube:<key>` or `apt:<uuid>`,
  taken from the route at the redeem.
  The apartment's stream keeps the events of its rooms and their devices, each
  naming its Cube; it drops Cube, server and user events, and the findings that
  name a second room.
  Replays are merged by time, each Cube in its own order,
  with no order across Cubes.
  It ends at once after an apartment write, else at the keep-alive.
- 7c, the page's two streams: while an apartment is shown, the last Cube's own
  stream stays open beside the apartment's.
  The Cube's serves pairing, the notification toasts, the live log,
  restore progress and the header's Cube events;
  the tiles take their events from the apartment's alone.
  An apartment's view so holds two event sources, a Cube's one:
  over plain HTTP/1.1 a browser allows 6 connections per host across all tabs,
  so three tabs hold them all (docs/ui.md and docs/reverse-proxy.md say so).
  Block 10a ends the Cube stream for a scoped user, and Block 11 moves its
  notifications to the apartment's stream.
- 7c: the picker's apartment group needs `apartments` and `read`; only a `404`,
  or a `403 capability_required`, makes the page leave a stored choice.
  A guest's choice is Block 9f's, from `me.scope`.
- An apartment's tile hides the device-level writes on purpose:
  the new-battery mark, a device's settings and programme, the life restore,
  and Repair, Wake up and the device lives.

**Block 9**
- 9b, the principal: an error reading a scope is never unscoped;
  it refuses the request (`401 token_wrong` where the key's own user is gone,
  else `500`).
  `holds` and the notices apply the scope drop,
  and a failed read is not delivered.
- An owner needs an unscoped principal (`capOwner`, `isOwner`);
  making a scoped user an owner is `400 owner_unscoped`.
- A call through an integration takes the intersection of every non-nil scope
  (the linked user, the integration's user, the key's user);
  D8-A's deferral does not unscope a guest-flagged integration user (D42-A).
- The second factor is still asked by the role's whole set for a scoped user:
  a cleared scope would otherwise leave a key with no factor and marked capabilities.
- 9a: a maker's chain is followed to 8 makers, at a read and at a creation:
  a cycle, a missing maker or a longer chain is the empty set with a warning,
  and a maker whose chain is already 8 long makes no user (`400 scope_chain_too_deep`).
  A disabled or expired maker still bounds its users,
  since the bound follows rows, not account state.
  A maker put into an apartment again widens its users' bound to its new scope.
- 9c: a scoped user reaches the apartment's routes and stream for an apartment of its
  scope without `apartments`; any other apartment, room or device answers `404`
  with the body of a missing one.
  For it the view and the stream come without stored names,
  real devices' serials, mismatches, the Cube's serial, who acted,
  an event's error text, and a summary other than a battery's level.
  Its stream does not resume from a cursor: each Cube is resynced,
  and the event ids are an opaque per-stream counter.
  `GET /apartments` has no route exception: the guest's picker reads `me.scope`.
- 9d: through an integration `me/stays` refuses as `selfOf` does on the
  `/me/profile` twins (D46-A), and `has_stays` is false.
  `scope_until` may name a maker's stay edge (an instant only), so the docs say
  "may change".
  `me`'s rooms and the apartment's view share one helper.
- 9e: for a scoped holder of `guests`, the users list and every route of a user
  answer only for the users it made; any other user is `404 user_unknown`.
  Only an unscoped holder of `users` clears `bound_by_maker` or `scoped`,
  by `PUT /users/{name}` with `false` and the password;
  `true` is `400 user_flags_clear_only`,
  and a clear of what is not set changes nothing and asks nothing.
  `ClearBound` writes the Q1 copy as `ClearScoped` does.
  A maker's `PUT` of a stay is checked with the row's `created_at`.
  A viewer's `403` on the stay routes names `apartments` again.
- 9f: the choice needs `read` and two or more apartments;
  the last apartment shown comes back after a reload only while it is in the scope.

### Gap decisions of Blocks 10 to 12

**Block 10**
- The mode's `404` differs from the mux's in one header, `Cache-Control: no-store`.
- A scoped maker whose `guests` waits for its second factor counts as holding it:
  it gets `403 capability_needs_2fa`, not the mode's `404`.
- The own name under `/users/{name}` is compared as the store reads a name,
  with the user the call acts as, through an integration too.
- A Cube stream's ticket taken before its user was scoped is refused at its redeem
  with the mode's `404`.
- The OpenAPI file carries `x-mode` only where a route is not `unscoped`.
- A page whose user is given a first stay may say "cannot load" for one poll.

**Block 11**
- A reconnect resumes nothing across stays:
  each Cube sends a `resync` and its rooms' state.
- The stream ends also where a write moves the scope's end, a time zone's among them.
- A push payload is stripped and its names resolved per subscription, as the stream's are.
- The store's rooms of a Cube decide whether its going dark is told,
  so a Cube that is down since the server's start is told too.
- A guest's "Heating out of reach" stays until the heating is back,
  kept by the apartment stream's Cube part, never a serial.

**Block 12**
- A user bounded by a copy (`user_bounds`, Q1) has no window: a copy has no dates.
- A room's window starts at its joining of the apartment;
  a room moved out and back is read from its return.
- The strip list is the stream's (`scopedEvent`), in place of item 2's own;
  a command and an unconfirmed write keep their words without serials.
- Names are compared by the user's id, so a removed user's name taken again leaks nothing.
- A row written during a move is its old life's, read by the room it left (S3).

### Decisions made in this plan

- **P1:** a capability `apartments` manages apartments, their rooms and their users.
  It is seeded for `owner` alone and is dropped from every scoped principal.
- **P2:** the merged stream's cursor is a list of
  `<keyed Cube part, 12 hex>:<epoch>-<seq>`, joined by `,`.
  An unknown or missing part gives `resync` for that Cube alone.
- **P3:** the Home Assistant integration's change (entities that answer `404`
  disappear) is a plan of its own in `metaworx/massimo-homeassistant`, after Block 12.
- **P4:** only a user made while its maker was scoped is bounded by its maker:
  `users.bound_by_maker`, set at creation.
  Putting a manager into an apartment later bounds nobody it made before.
- **P5:** where the command line's `-proxy` fixes the listeners,
  `proxy.enabled` shows `fixed_by` as every fixed setting does, and does not stop them.
  The alert of Block 8 counts them as listening.

## Analysis

### What exists (2026-12-02, `main` at the plan's first revision)

Read at that date; what main has gained since is in the Discussion and the blocks.

- **Rooms** have rows (`rooms`, uuid = `room_uid`).
  Devices have none; the log names them by `device` and `serial` (`store.sql`).
- **The principal** (`internal/server/auth.go`) holds `caps`, `off`, `integration`
  and `actsFor`.
  It is built in `principalFor` and rebuilt in `actingFor` (`onbehalf.go:261`),
  `admittedNow` (`auth.go:965`), `stillActsFor` and `admitPush`.
  `meOf` recomputes capabilities from the role (`login_api.go:636`).
- **Routes** are registered with one capability (`server.go:1554` onward).
  Owner routes check `capOwner` by role (`auth.go:1035`).
- **Restore** places every table in a scope (`store/restore.go:184`),
  and `TestEveryTableInAScope` holds it.
- **The stream** is per Cube: tickets carry the Cube (`auth.go:751`),
  and `subscriber.sees` filters by user, audit, needs and view (`resume.go:61`).
  The log writer batches events (`store/events.go:364`).
- **Guests:** role `guest`, `users.expires_at`, `users.invited_by`.
  `invited_by` is set for every user that is made (`store/users.go:75`).
  `guestOf` compares `u.Role == store.RoleGuest`.
  `adminCapabilities` (`oidc.go:89`) is the list `auto_role` refuses, `guests` included.
- **Login names:** `^[a-z0-9][a-z0-9._@-]{0,63}$` (`store/users.go:59`),
  and `nameChars` (`oidc.go:687`).
- **Proxies:** one listener per Cube with a proxy address (`runtimes.go:291`),
  set by `MASSIMO_CUBE_<SERIAL>_PROXY`, the store or `-proxy`; no switch.
  docs/proxy.md says the proxy has no sign-in.
- **Alerts** a person settles exist (`open_setup`, `logalerts.go:114`).
- **The app** has a launcher intent filter only. **The site** is script-free.
- **Migrations** are at `0105`; the next is `0106`, with a `.down.sql`.

### What Blocks 1 and 2 built (2026-12-03)

- `devices` (migration `0300_devices`), kept in step by `SyncDevices` (`store/devices.go`);
  the answers in `store/devicelives.go`: `ReviveLife`, `AnswerNewLife`, `SetReplaces`
  (the loop check is one recursive CTE, `replacesChain`), `NewLifeOnMove`.
- `POST …/devices/{rf}/life` (`revive`, `new`, `replaces`) and the restore's preview and
  run, `GET`/`POST …/devices/{rf}/life/restore?plan=`, through `s.repair`, in
  `server/devicelife_api.go` (609 lines).
- The Cube writes a replacement needs exist: `cubeio.MoveCommands` (its out half unlinks
  a device from its room's partners, the only links the Cube keeps), and
  `cubeio.Writer.RemoveDevice` (unlink, `t:` with the force flag, the metadata without it).
- Alerts and their settling: `settleRules` in `server/logalerts.go`, `hand` for a person's.
- **Block 1, as built:**
  - the fixture's move takes a second room from the Cube's JSON and fails where the
    Cube has none;
  - a blank or repeated serial is skipped with a Warn, the other devices still sync;
    a key clash is skipped the same way;
  - `lastEndedLife` takes answered lives only (`provisional = 0`), and the next life
    counts over every row of the device's keys, whatever its state, so a device
    re-paired twice still syncs;
  - a continued life keeps the matched row's own `key_tenant` and Cube key;
  - room events carry their room (`logChange`, `stepEvent`, the `disagree` rows);
  - a `cubes` restore clears a newer life, as it clears a newer room (documented in
    `docs/store.md`).
- **Block 2, as built, where it differs from the text below:**
  - the restore has a preview-and-run route of its own,
    `GET`/`POST /api/v1/cubes/{sn}/devices/{rf}/life/restore?plan=`, needing
    `configure` and bound to its preview by the plan hash, not a field of
    `POST …/life`;
  - a revival takes its settings from the newest backup taken before the life ended,
    and the preview names it;
  - `replaces_same_device` also refuses the same serial;
  - `POST …/life` is registered under `pair`, and the handler requires `structure` for
    `replaces`;
  - a lock `livesMu` per runtime orders the pump's sync and a route's answer, taken
    before `devicesMu`;
  - a move with `"life": "new"` refuses a provisional life (`device_life_unanswered`)
    and `room_id` 0 (`400`); a move that went through but whose new life was not
    started answers `200` with `life_error` (`device_life_not_started`);
  - the life branch of `updateDevice` moved into `lifeOnMove`, `prepareLifeOnMove` and
    `finishLifeOnMove`;
  - `docs/user-manual.md` is Block 3's to write.
- **Left open:** the long files `config_api.go`, `server.go` and `auth.go` are not
  split here; D27-C puts them in the roadmap's cleanup.

### What Blocks 3 to 9 built (2026-12-18)

Each block's commits are named in its **Done** paragraph.
Only what a later block relies on is listed.

- **Block 3:**
  - `GET …/devices/{rf}/lives` (`read`) and `GET …/devices/{rf}/predecessors`
    (`structure`), `restorable` in the life view, `replaces_other_type` (D48-A),
    and the state `hidden_in_room` (D50-D).
  - S2's memory (D49-A) is forgotten when the life ends or is replaced,
    when the device replaces another, moves again or leaves the Cube's list,
    and at a restart; an answered life without it is `409 device_life_answered`.
  - `shared/preview.tsx` carries the repair box's preview,
    cost and Run… question for the lives' boxes;
    `MenuItem` takes a greyed reason.
  - D47-A is its own commit.
- **Block 4:**
  - Migration `0302_apartments`: `apartments` (with an optional `time_zone`),
    `apartment_rooms`, `apartment_users` (one row per stay,
    `starts_local` and `ends_local`) and `cubes.tz_rules`;
    the restore scope `apartments`, after `cubes`, which `all` includes.
  - The capability `apartments`, held by the owner alone by default,
    and ten routes under `/api/v1/apartments`.
  - The stay routes answer `501 scope_not_enforced` and write nothing but their audit row,
    until Block 12.
  - The setting `server.time_zone`,
    its alert `time_zone` and the Cubes' zone rules.
- **Block 5:**
  - Migration `0303_labels`: `room_labels`, `device_labels`,
    `apartment_labels` and `role_labels`,
    each keyed to its target's row with `ON DELETE CASCADE`,
    one live label per target and language, in the target's restore scope.
  - The resolver: the label in the caller's language, else the default label,
    else the stored name,
    else a built-in role's text from the page's own tables.
    It resolves rooms, devices, apartments, roles, `me`, the stream's events
    per subscriber on a copy, and the log's rows.
  - `GET`, `PUT` and `DELETE …/labels/{lang}` for rooms and devices (`rename`),
    apartments (`apartments`) and roles (`roles`).
- **Block 6:**
  the setting `labels.languages`, `me.label_languages`,
  and the shared `NameField`, which the four name fields take.
- **Block 7:**
  - `GET /api/v1/apartments/{id}/rooms`,
    `GET`/`PUT …/rooms/{room_uid}/config` and `…/program`,
    `PUT …/rooms/{room_uid}/setpoint`,
    `PUT …/devices/{device_uid}/setpoint` and `…/lock`;
    each runs the Cube route's handler, so the queue,
    the budget and the confirmations are the Cube's.
  - `POST …/apartments/{id}/events/ticket` and `GET …/events`, with P2's cursor.
  - The page: the picker's apartment group,
    `rooms/route.ts` routing by the view a room was read through,
    tiles keyed by the room's uid.
- **Block 8:**
  migration `0304_cubes_proxy_enabled`; the setting `proxy.enabled`;
  `proxy_enabled`, `proxy_stopped` and `proxy_fixed_by` on a Cube;
  the alert `proxy_apartments`; the feature `proxy_switch`;
  `make lan-test`'s check 14.
- **Block 9:**
  - Migration `0305_scope_bound` (min_reader 305, D57-A): `roles.guest`,
    `users.bound_by_maker`, `users.scoped` and `user_bounds`;
    it flags every user that holds a stay row and strips guest roles of what a guest
    role may not hold (D60-B).
    Its down part disables every live user that 0.20 scopes but an owner,
    and gives nothing back.
  - The scope model: `store.ScopeOf(user, now)` is `nil` for an unscoped user,
    else the rooms, the apartments, whether the user has stays and `until`.
    The flags are `users.scoped` (sticky, D56-A),
    `users.bound_by_maker` (P4) and `roles.guest` (D42-A);
    `user_bounds` holds Q1's copy.
    Every principal carries it, read per request at the server's clock.
  - `GET /api/v1/me` gives `scope` (null for an unscoped user,
    else the apartments, each with its `name` and the rooms it reaches),
    `scope_until`, `has_stays`, the server's `time_zone` and,
    where the caller may write a label, `label_languages`.
    `GET /api/v1/me/stays` lists
    `{id, apartment: {key, name} or null, time_zone, starts_local, ends_local,
    starts_at, ends_at, state}`.
  - The guest capability set is `store.GuestCapabilities`: `read`, `setpoint`,
    `lock`, `preferences`, `notifications` and `guests`.
    The store refuses any other on a guest role,
    `PUT /api/v1/roles/{key}` answers `400 guest_capability`,
    and `GET /api/v1/roles` gives each role's `guest` (read only),
    with one list `guest_capabilities` beside the roles.
    A scoped principal keeps that set and `configure` where its role is no guest role.
  - The stay routes ask for the password as D58-A says; they answered `501` until
    Block 12.
    They are registered under `guests`: a scoped caller needs `guests`,
    an unscoped one `apartments` (`allowed`'s stay-route exception,
    `stayCapability`); 10e's `apiMaker` keeps that exception.

### What Blocks 10 to 12 built (2026-12-25)

- **Block 10:**
  - `route_modes.go`: the six modes, the registrars `api`, `apiSelf`, `apiMaker`,
    `apiFiltered` and `apiApt`, and the check in `authorize` before the capability.
    `route_modes_table_test.go` holds every route with its mode, apart from the
    registration: a new route needs its row there, or `TestRouteModesTable` fails.
  - The 23 twins under `/me/profile`; the page's one rule is `accountPath`
    (`ui/src/shared/account.ts`), which login.js calls too.
  - `cubeless()` (app.js) and `cubelessOf` (`shared/me.ts`):
    the page reads no Cube route where `me.scope` is not null.
- **Block 11:**
  the stream's timer; `scopeTold`, the one place that says what a scoped user is told;
  push shaped per subscription; toasts on the apartment's stream.
- **Block 12:**
  `store.LogWindows`; the names rule and the stripping in one place
  (`apartment_scope.go`); the stay routes answer, and nudge the streams.
- **D67-C and D68-B:** built, each its own commit.
- **Release line 0.22:** `packaging/line`, the fragments in `CHANGELOG.d/0.22/`,
  and the rollback texts "from 0.22 to 0.21 or older".

### Design summary

- **Guests and units (AP HeatSource, 2026-12-03):** the built-in `guest` role holds
  `units.read`, not `units.control`; an owner may give a guest role `units.control`.
  `apartment_units` (an apartment's units, held by uuid as `apartment_rooms` holds
  rooms) is AP HeatSource's, in this plan's `apartments` restore scope.
  An apartment's units count for a user only while its stay holds, as its rooms do.
  No `units.*` capability exists before AP HeatSource builds it;
  for a guest role to hold `units.read` or `units.control`
  it must join `store.GuestCapabilities` (D60-B).

- **Device uuid (D13, Q4-A):** a UUIDv8 holding 60 bits of HMAC-SHA-256(`tenant.id`,
  device serial), 48 bits of HMAC-SHA-256(`tenant.id`, Cube serial) and a 14-bit life,
  60 + 48 + 14 + 6 = 128 bits.
  The parts are columns too (`device_key`, `cube_id`, `life`), and searches use them.
  Each row keeps `key_tenant`, so a restore onto a box with another `tenant.id`
  still matches: a sighting looks under the current `tenant.id` first,
  then under each `key_tenant` the table holds.
  The key hides serials from scoped and API-only users,
  not from holders of `settings`, who can read `tenant.id`.
- **Lives:** a life starts at a first sighting, at a re-pairing answered "new",
  at a move answered "new", or at the sighting of a replaced device (D24.4, D24.5).
  It ends at a forget, at such a move, or when another device replaces it (D24.1).
  A re-pairing runs on a provisional life until answered.
  Revival marks the provisional row `merged_into` the ended life,
  and never rewrites the log: reads resolve `device_id` through `merged_into`, one step.
- **Scope:**
  - `own(u)`:
    - **applies** where `u` is flagged scoped (`users.scoped`, D56-A),
      has any `apartment_users` row, of any date,
      or has a role that carries the guest flag (D42-A);
      it does not apply otherwise;
    - the flag is set by the first stay row,
      which migration 0305 does for every user that holds one,
      and cleared only by an unscoped holder of `users`;
      a purge or a restore never lowers it;
    - **contains** the rooms of the apartments whose stay holds now;
    - zero current rows give the empty set, which is still a scope.
  - "Scoped" means the scope is not `nil`, never "not empty". A check written as
    `len(scope) > 0` would make a guest whose stay ended unscoped, and it would see
    all its role allows.
  - `bound(u)`, where `u.bound_by_maker` (P4):
    - the maker's effective scope, where the maker is scoped now;
    - else the copy in `user_bounds` (Q1);
    - else the empty set.
  - A scoped maker whose stay ended has the empty scope, so the users it bounds have
    none either. This fails closed and follows the clock with no write.
  - The Q1 copy is written only by a write: the maker is removed,
    or cleared of its scoped flag or its bound (D56-A), or,
    where it lacks the flag, its last row is deleted.
    Never by time.
    A copy made in a gap between stays is the empty set.
  - A chain deeper than 8, or one that cannot be read, is the empty set with a Warn.
  - An error reading a scope is never unscoped: the request is refused.
  - The effective scope is `own ∩ bound` where both apply, the one that applies
    otherwise. It is `nil`, unscoped, only where neither applies.
  - **An empty set grants no room.**
  - A call through an integration takes the intersection of the scopes of its linked user,
    the integration's user and the key's user.
- **Stays (D41 to D44, D51-E):**
  - A stay is a row of `apartment_users`: this user, this apartment,
    `starts_local` and `ends_local`, nullable local date-times to the minute,
    the interval half-open.
  - Both null: always. A start only: open end. An end only: from the row's creation.
    Both: the start before the end, else `400`.
  - At check time each is converted to an instant by the apartment's zone:
    a skipped local time counts from the end of the gap,
    a repeated one at its first occurrence.
  - The zone is the apartment's optional IANA zone, else the server's
    `server.time_zone` (`PUT /api/v1/settings`), else the OS zone.
    The server's setting is set once from the system's zone,
    and a warning alert is raised while it is UTC,
    a fixed offset or not geographic.
    A Cube's zone rules are kept for a mismatch hint only;
    there is no per-Cube zone.
  - One row per stay. The stays of one user in one apartment do not overlap (`409`);
    a changeover at one instant is no overlap.
  - Ending a current stay sets `ends_local` to now; a coming stay is deleted;
    a past one stays, and only a holder of `apartments` purges it.
  - `users.expires_at` is the account's end and is separate: a guest may sign in
    before and after its stay, and sees only its own settings and its stays.
  - The form takes date and time in the apartment's zone (defaults 15:00 and 11:00).
- **Time:** the scope changes by the clock, with no event.
  - `principalFor` and `actingFor` compute it with their `now`; nothing is cached
    across requests. The scope also holds `until`, the next start or end after now.
  - The stream arms a timer for `until` and ends there; `sees` and the replay drop an
    event at or after it; the keep-alive stays as the check for changes by writes.
  - The page reloads `me`, the picker and the stream at `scope_until`, on a stream
    end and on an apartment `404`. The app does the same (Block 16).
- **Enforcement:**
  - The scope and the D4-A capability drop are computed where the principal is built
    (`principalFor`, `actingFor`), and kept wherever it is rebuilt.
  - A guest role holds only `read`, `setpoint`, `lock`, `preferences`,
    `notifications` and `guests` (D60-B); a scoped principal keeps that set,
    and `configure` where its role is no guest role.
  - Every route is registered with a scope mode (public, `self`, `maker`,
    `apartment`, filtered or `unscoped`), `unscoped` by default,
    so a forgotten route refuses a scoped principal.
  - A scoped principal gets the same `404` for a target outside its scope as for an
    unknown one.
  - Every route under `/api/v1/cubes` is `unscoped` (D59-A):
    a scoped principal reaches its rooms through its apartment's routes alone.
  - A scoped user's own account is reached through `/api/v1/me`, `/me/profile/…` and
    `/me/stays` (`self`), never through `/users/{name}/…` (D46-A).

## Implementation Plan

Every block follows the project contract:
- SPDX headers, comments, `fmt.Errorf` wrapping, `slog` levels;
- every text in all six `ui/i18n/<lang>.json`;
- its documents in the same commit: `docs/api-v1.md` and the OpenAPI file,
  `docs/store.md` for a migration (section 5) and a capability or scope (section 6),
  `docs/ui.md` for a part or a card, `docs/user-manual.md` for what a user sees;
- a `CHANGELOG.d/0.22/` bullet: `Added` for Blocks 1–7 (2a among them), 13–16, 18
  and 19, `Added` and `Security` for Block 8, `Security` for Blocks 9–12.

Each migration takes the next free number in the `03xx` block (`0306` now)
with its `.down.sql`, places its tables in `scopeTables`, names every foreign key's `ON DELETE`, regenerates `store.sql`
(`go test ./internal/store -run TestStoreSQL -update`), and adds no release fixture,
which `make release` makes.
No block sends anything to a real Cube.

Blocks 1 to 12 are done.
Their text keeps what was planned, corrected where a decision changed it;
each says what was built in its **Done** paragraph,
and the Analysis says what the later blocks rely on.

### Parallel teams

The owner, 2026-12-25: the remaining blocks are tried in parallel teams.
It is a trial: after the first merges the session says what it gained and what it cost.

- **A team** is one builder (Sonnet) in a worktree and on a branch of its own,
  `claude/apartments-<part>`, off the plan's branch,
  and one reviewer (Opus), who gets the code and the block's text,
  not the builder's conclusions.
  Findings go back to the same builder; a blocking one is reviewed again.
- **This session** fixes the contracts (they stand in the blocks), starts the teams,
  reads each diff, commits each part as one signed commit, takes it onto the plan's
  branch in the order below, and puts open points to the owner.
- **At most three teams build at once,** and over all teams at most two heavy runs
  (the server's tests, a UI run, an app build) go at a time, held by a lock:
  the owner's computer has other sessions on it.
  A team runs the tests of what it touched; the whole set below runs once per part,
  on the plan's branch after it was taken in.
- **Files every part changes** (`docs/api-v1.md`, the OpenAPI file, `ui/i18n/*.json`,
  `route_modes_table_test.go`, `asks.go`): a team adds its own rows where they belong
  and rewrites no neighbour's. `api.d.ts` and the bundles are made again after each
  part is taken in, never merged.

| Order | Part | Starts | Shares code with |
|---|---|---|---|
| 0 | The contract's schemas (Block 15), by this session | first | 15b, 15d |
| 1 | 15a + 15b, the invitation's store and server | at once | 18a (the sign-in's step), 13 (`users_api.go`) |
| 2 | 13, guest roles | at once; reviewed on 15b's code | 14, 15c (`Users.tsx`, `sendUsers.ts`) |
| 3 | 15d, the guest's page | at once, on the contract | 18b (`second.tsx`, `login.js`, `signin/Card.tsx`) |
| 4 | 16a + 16b, the host page and the app | when a team is free; 16b's join after D70 | none |
| 5 | 14, login names | after 13 is in | 13, 18a (`oidc.go`) |
| 6 | 15c, the maker's page | after 13 and 15b are in | 13, 14 |
| 7 | 18a, the provider's server part | after 15b is in | 15b, 14 |
| 8 | 16c, the token calls | after D69 | none |
| 9 | 18b, the provider's page | after 15d and 18a are in | 15d |
| 10 | 16d and 17, the join's emulator test and the documents | last | all |
| - | 19, the pages of v0.21 | when `feat/0.21` holds them | - |

**15b and 13 both touch `postUser`'s role check.** 15b moves it into a function of its
own and changes nothing in it; 13 changes the rule inside it.
15a and 15b go in first; 13 merges the plan's branch before its review.
Until then a holder of `guests` gives `guest` alone, and 15b's tests use that role.

### The verification after every block

Beside the block's own checkpoint:

- `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./...`;
- `make race`;
- `gofmt -l .` prints nothing;
- `go vet ./...` for linux, windows and darwin;
- `make cross-check`;
- for a change under `internal/server/ui/src/`, `make ui-check`;
- for a change under `internal/server/ui/`, `make ui-test`;
- for a migration, `TestEveryTableInAScope` among the tests;
- for a new route, `TestOpenAPICoversRoutes` among the tests.

`make target-test` applies to no block.
`make lan-test` applies to Block 8 alone.

### Block 1: Devices and their lives in the store; room and life on log rows (done)

**Done** (AP Apartments v1.1, Block 1) in
"feat(store): Devices and their lives, room and life on log rows";
how it went is in the Analysis.

1. A migration (`0300_devices.sql`) adds `devices`:
   - `id`, `uuid`, `device_key` (8 bytes), `key_tenant`, `life`, `serial`,
     `rf_address`, `type`, `cube_name`, `started_at`, `ended_at`, `provisional`;
   - `cube_id REFERENCES cubes (id) ON DELETE CASCADE`;
   - `room_id`, `merged_into` and `replaces_id`, each `ON DELETE SET NULL`;
   - the replication columns;
   - unique `(cube_id, device_key, life)` and unique `replaces_id`;
   - an index on `device_key`;
   - a partial unique index on `(cube_id, rf_address)` for rows not ended and not merged.

   The same migration adds `log.room_id` and `log.device_id`, both `ON DELETE SET NULL`,
   with an index on `(room_id, time)`.
2. `devices` goes into restore scope `cubes`.
   The log's columns stay in `history`, which restores alone.
3. A uuid builder (`internal/store/deviceid.go`) with test vectors of placeholder
   serials. It refuses a second serial under one `device_key`, and matches across
   `key_tenant` values as the Analysis says.
4. The snapshot sync keeps `devices` as it keeps `rooms`:
   - a first sighting starts life 0;
   - a forget sets `ended_at`;
   - a name or a room change updates the row.
   The devices already known at the migration are filled at the first start from the
   running snapshot, because the migration has no serials.
5. `store.Event` gains `RoomID` and `DeviceID`.
   The runtime sets them when it emits the event, from its cache of device rows.
   A room's own event (a room setpoint, configuration, programme, rename or repair)
   takes the room itself.
6. `tools/store-fixture/make.sh` gains a request that moves a device,
   so that `columnFates` sees the new columns.

**Verification:**
- store tests: the uuid builder, the sync (first sighting, forget, re-sighting),
  the match under another `key_tenant`;
- a fake-Cube test: a move writes the new room on the next row, and a room setpoint
  writes its room;
- restore tests: `cubes` alone, and `history` alone;
- `tools/identifiers` passes.
### Block 2: Device lives in the API (done)

**Done** (AP Apartments v1.1, Block 2) in
"feat(server): Device lives in the API: move, revival, replacement";
how it went and its departures are in the
Analysis. Block 2a changes what it built for a replacement.


1. `PUT …/devices/{rf}` with `room_id` takes `"life": "keep" | "new"`, `keep` by default.
2. A re-paired device whose `device_key` has an ended life on this Cube gets a
   provisional life.
   Its row says `revivable`, with the ended life's name and end.
3. `POST …/devices/{rf}/life` takes one of:
   - `{"revive": <life>}`: the last ended life continues,
     the provisional row is marked `merged_into` it, and a `device_revived` row is
     written; the log is not changed;
   - `{"new": true}`: the provisional flag goes;
   - `{"replaces": "<uuid>"}`: the link, with the predecessor's name, labels and room
     offered. It needs `structure`, and refuses a loop, itself and its own `device_key`.
4. **Restore settings** for a revived or replacing device: the predecessor's comfort,
   eco, offset, valve settings and week programme.
   It is a radio write, with its cost shown before it is sent, through the existing
   configuration writes.

**Verification:**
- route tests against the fake Cube, with the exact lines sent for a restore;
- the rules of `replaces`;
- revival leaves every log row as it was.

#### Block 2a: Replacement and returning devices (done)

**Done** in "feat(server): Replacement and returning devices" (2026-12-09),
and its review's finding T5 in
"fix(server): A replacement moves its new device by the shared path and settles every room's master"
(2026-12-10).
T5 changed the replacement's room handling, as follows; none of it is confirmed on
hardware:
- the replacement places its new device through the plan half of the shared move path,
  `planDeviceMove` and `addSteps` in `internal/server/devicemove.go` (AP MoveSplit,
  merged into main);
- the predecessor's room is settled by `cubeio.SettleMasters` after that placement,
  the hidden room 255 included, and `masterOf` is gone;
- the run's bind holds every room master that the write changes;
- the rule: a room's master is its WT, else its first RT, else `000000`, and no path
  keeps a master that left (D28, D29).

The owner's decisions D24 to D26, R10, R11 and R15 (2026-12-03), and the findings S1,
S4, S5 and S6 that Block 2 left. Nothing here is sent to a real Cube.

1. **First, the file split (S6):** the restore (`buildLifeRestore`, `settingsOf`,
   `deviceNotes`, `restoreNothing`) moves out of `devicelife_api.go` into
   `devicelife_restore.go`, unchanged, so that the steps below land in files under 500
   lines; the replacement's own code goes into `devicelife_replace.go`.
2. **The loop check (S4):** `replacesChain` matches `id`, `device_key` and `serial`.
3. **Across Cubes (R11):** `SetReplaces` refuses a predecessor of the same `device_key`
   on another Cube as `ErrReplacesOtherCube`, answered
   `409 replaces_other_cube_same_device`; `replaces_same_device` stays for the same Cube.
4. **The predecessor's state:** the answer to `replaces` sorts the predecessor into
   - **ended**: linked, as today;
   - **hidden** (D24.6): an open, answered life not in the Cube's visible device list
     (`view.Devices`), or on another Cube and not in that Cube's list;
   - **`hidden_in_room`**
     (D50-D, built in Block 3):
     on its own Cube's hidden list but still in a room other than 0 or 255;
     replaced as an active one is;
   - **active** (D24.2): an open, answered life in its Cube's visible device list;
   - **provisional**: refused, `409 replaces_unanswered`;
   - **active on another Cube**: refused, `409 replaces_active_other_cube`.
5. **The replacement as a preview and a run**, beside the restore and as it is:
   `GET`/`POST /api/v1/cubes/{sn}/devices/{rf}/life/replace?replaces=<uuid>&predecessor=room0|remove&plan=`,
   registered under `structure`, through `s.repair`, with the steps, the duty cost and
   the plan hash; a changed Cube between preview and run is `409 repair_changed`.
   - `predecessor` is required for an active predecessor (`400 replaces_choice_needed`,
     its params the two choices) and refused for any other (`400 replaces_choice_unused`).
   - **(a) `room0`:** the predecessor's move to room 0: `cubeio.MoveCommands`' out half
     for its room (the `r:`s, the 0x23, the 0x21s on both sides), then the metadata
     with it in room 0 and named `<serial> <type word>` (the Decisions' word, a helper in
     `cubeio` beside the metadata writes, refusing a name over 255 bytes).
   - **(b) `remove`:** `cubeio.RemoveCommands` (the unlink, then `t:` with the force flag),
     then the metadata without it, as `DELETE …/devices/{rf}` does.
   - **The new device (D24.3):** where the predecessor had a room on this Cube, the
     metadata names the new device with the predecessor's name, and a move into that
     room (`cubeio.MoveCommands`, both halves) follows the predecessor's step, as
     `PUT …/devices/{rf}` does;
     a second wall thermostat in the room is refused by the server before
     anything is sent (`room_wall_thermostat_taken`), as there.
     The metadata is written once, with
     both devices, where the order of the lines allows.
   - **The store**, once the run's writes went through: the link and the end of the
     predecessor's life in one transaction (D24.1); the cache is reloaded under
     `livesMu`. A run that failed part-way writes no link and answers the failing step;
     the Cube's state is re-read as after any repair.
   - **The restore after it:** `settingsOf` reads the predecessor's settings from the
     Cube where it is still paired (a), its life ended or not, before the backups;
     after (b) they come from the newest backup, as for any ended life.
   - `POST …/life {"replaces": …}` keeps the link for an ended or hidden predecessor,
     and now ends a hidden one's life too (D24.6); for an active one it answers
     `409 replaces_needs_preview`, naming the route above. Both write the
     `device_replaces` row of step 8.
6. **D25:** the preview's `offer` keeps `name`, `labels` (`[]` until Block 5) and the
   room, and gains `applied: ["name", "room"]`, the parts the run applies; with no room
   on this Cube, `room` is `null` and only the name is applied.
7. **Re-pairing and return (D24.4, D24.5):**
   - the sync (`lastLife`) offers no revival where the device's last ended life has a
     successor (`replaces_id` of another live row names it): an answered life starts;
   - where that last life was ended by a replacement while the device was hidden or
     parked, the new life writes a `device_returned` row at warn, with `device`,
     `serial`, `room` (the predecessor's room at its end, `null` for none) and the
     successor's uuid;
   - `device_returned` joins `settleRules`: settled by a later `structure` or
     `device_*` row of the same device whose room is another than the alert's `room`
     (a move or a placement), by its removal from the Cube, and by hand (`hand: true`);
   - `log.kind.device_returned` and its text in all six i18n files.
8. **The log row (R15):** `device_replaces`, at info, with `device`, `serial`, the
   predecessor's uuid and serial, and `predecessor`: `ended`, `hidden`, `room0` or
   `remove`; its `log.kind` key in all six files. A "new" answer writes no row.
9. **R10:** the restore's preview and its run answer without `details.cube` (the source
   Cube's serial) and `details.backup_id` for a caller without `backup`; Block 10's
   review (D6) looks at the restore and replacement routes again.
10. **S1:** `life_error.params.reason` becomes a token, `stayed`, `ended` or `unanswered`
    or `store`, and the page shows `err.device_life_not_started.<token>`; the six i18n
    files gain the four texts.
11. **S5:** `restoreNothing` answers `life_restore_unread` only for the planner's note
    that the device's C line has no settings, and `life_restore_same` otherwise.
12. **The codes:** `replaces_other_cube_same_device`, `replaces_unanswered`,
    `replaces_active_other_cube`, `replaces_choice_needed`, `replaces_choice_unused`,
    `replaces_needs_preview`, each with its `errorCode`, its row in `docs/api-v1.md`'s
    table and its `err.*` text in all six i18n files (FR/IT/NL/PL machine-translated
    and marked).
13. **Documents:** `docs/api-v1.md` (the replacement route, the predecessor's states,
    the new rows and codes, the `offer`, R10), `docs/api-v1-openapi.yaml`,
    `docs/store.md` section 5 (a replacement ends the predecessor's life, a replaced
    life is not revived, the return), `internal/server/ui/src/api.d.ts` regenerated, and
    a `CHANGELOG.d/Added/` fragment.
14. **A migration only where one is needed.** None is expected: the predecessor's room
    is its row's `room_id`, kept when its life ends. Should one be needed: the next free
    number with its `.down.sql`, its tables in `scopeTables`, `store.sql` regenerated.

**Verification**, against the fake Cube only:
- (a): the exact lines sent, the `r:`s, the 0x23 and the 0x21s that unlink the
  predecessor from every partner, then the metadata with it in room 0 named
  `KEQ0000000 thermostat`, and it still paired;
- (b): the exact lines sent, the unlink, `t:` with the force flag, the metadata
  without it;
- the new device's move into the predecessor's room in the same run, its lines exact,
  and its name; the preview's steps and cost equal to what the run sends; a stale plan
  refused;
- a hidden predecessor: no question, no line sent, its life ended;
- an ended predecessor: the link alone;
- `device_returned`: raised when the replaced device is seen again with a new life,
  settled by its move to another room, settled by a person, and not settled by a row
  of the same room;
- a re-paired original device starts an answered life, with no revival offered;
- the refusals: the same `device_key` on another Cube, an active predecessor on another
  Cube, a provisional predecessor, the choice missing and unused;
- the loop check through a serial (S4);
- R10: the restore preview of a `configure` holder without `backup` has no source
  serial and no `backup_id`; with `backup` it has both;
- the `device_replaces` row for each `predecessor` value, and none for "new";
- S1's tokens and S5's message;
- `TestOpenAPICoversRoutes` and the i18n tests among the tests; `tools/identifiers` passes.

### Block 3: Device lives in the page (done)

Main's page has no move dialogue. It has the Devices tab's form with a **Send**
button, floating questions under the button that asked, a shared repair box, ⋯ menus
(`shared/menu.tsx`) and greyed controls with a tip (`shared/tip.tsx`).
This block is written for those (D32-A, D33-A).

**Done:**
in "feat(server): The page asks a device's life where it moves,
replaces or returns, and shows its history" (with D48-A, D49-A and D50-D),
and its test fix "test(ui-test):
The put form's test through a change of Cube answers the device's detail as the kit does".
Departures: S2 follows D49-A (item 7), and item 8 adds nothing.

1. **The move form** gains the life choice, `keep` or `new`, `keep` preselected: a
   `Select` or radio pair of `shared/field.tsx`. The move's floating `Question` names
   the choice.
2. **The pairing card:** "This device was here before…" and "Does this device
   replace one?", with the shared parts.
3. **The device's ⋯ menu**, in the device list's row and in the unlisted row, beside
   Repair… and Wake up. No second button.
   - **Replaces…**, **Restore settings** and the life history: every life of its
     `device_key`, across Cubes.
   - An item that needs something absent (no life to restore, no predecessor the
     server offers) is shown greyed with the tip's reason (`useTipOn`), not hidden.
4. **The shared repair parts (D32-A):** the preview, the cost and the Run… question
   of `shared/repair.tsx` are extracted into a part that both the repair box and
   these two entries use.
   - The replacement and the life restore keep their gates, `structure` and
     `configure`, so a role with `structure` and without `repair` sees them.
   - A question never outlives its preview: a changed choice reads the preview again
     and asks again.
5. **The replacement (Block 2a):** for an active predecessor the entry asks "out of
   its room" or "off the Cube", none preselected, then shows the preview (steps,
   cost, the name and room the new device takes), then asks a **warning** question
   for both choices (D33-A): amber, Enter on the default, **Cancel** white, and a
   screen reader hears "Warning:".
6. **The return alert:** `device_returned` in the log and the alerts, with its text in
   `log/text.ts` and `log/Line.tsx`, and a way to the device's row with its move form
   open: the box follows data, so it stays open while the log updates.
   Settle is the log's existing button.
7. **S2 (D49-A):**
   a way to start a new life after a `life_error`, without a second move.
   The room a failed move left is held in memory,
   taken from the move's `store` life error.
   `POST …/life {"new": true}` is offered only for that life,
   while the device is still in the remembered room, with its route test.
   A restart loses it, a benign loss: one life is kept in the new room.
   There is no migration, and `LifeStartRoom` is gone.
8. Roadmap item 18 (create a room, move a device into a new room):
   main's move form selects among existing rooms and cannot create one,
   so this block adds nothing to it; Block 17 orders the item.
9. **Words:** "question" for the floating box, "dialog" only for a modal over the
   page, as `docs/ui.md` has it; the texts in the six languages are checked for
   "dialogue".
10. **Documents:** `docs/user-manual.md` (device lives, replacement, return alert);
    `docs/ui.md`, one row per new part, and a paragraph on `err.<code>.<token>`: the
    token texts that `refusalParams` and `refusalText` give every page.
11. **The server's part (D48-A):**
    - `GET …/devices/{rf}/lives` lists the device's lives, with room ids,
      across the Cubes the store keeps;
      under D59-A every `/cubes` route is `unscoped`,
      so a scoped user never sees them;
    - `GET …/devices/{rf}/predecessors` lists the lives a link accepts:
      states active, unpaired, hidden, `hidden_in_room` (D50-D) and ended,
      of the device's own type family;
    - the life view gains `restorable`;
    - `replaces_other_type` refuses a replacement across families,
      on both routes.

**Verification:**
- `make ui-check`;
- `make ui-test`, a case per question and menu at 1100 and 390 px: the move's life
  choice, the replacement's two choices with the warning, the greyed items with
  their tip, a role with `structure` and no `repair`, the return alert;
- the i18n key parity test.

### Block 4: Apartments (done)

**Done:**
in "feat(server): Apartments group rooms and record stays in their local time;
the server gets a time zone", and its two fixes "fix(server):
The Apartments card asks no rooms of a Cube only found;
tests know the card and the zone row" and "fix(server):
The time-zone alert comes back where the log lost its line,
and raises nothing it cannot record" (found in Block 8's review).
Departures: D51-E replaces D44-A,
so the body and the answers carry `starts_local` and `ends_local`,
and the page's date fields are in the apartment's zone;
the stay routes' `{name}` also takes a user's uid (docs/api-v1.md).

1. The capability `apartments` (P1) goes into:
   - `capabilities` (`auth.go`);
   - `adminCapabilities` (`oidc.go`);
   - the capability table of `docs/api-v1.md` and the page's copy.
   It does not go into `integrationCeiling`.
2. A migration (`0302`) adds:
   - `apartments`:
     id, uuid, `key` (unique among the live), `name`,
     an optional IANA `time_zone`, the replication columns;
   - `apartment_rooms`: apartment, `room_uuid`, `created_at`;
   - `apartment_users`, one row per stay (D41-A, D43-A, D51-E): `id`,
     `uuid` (the stay's id in the API), apartment, `user_uuid`, `starts_local`,
     `ends_local` (nullable local date-times, `YYYY-MM-DDTHH:MM`), `created_at`,
     `created_by`, the replication columns;
     - no unique (apartment, user);
     - `starts_local` before `ends_local` where both are set;
     - an index on `user_uuid`, since every request reads it.

   The migration also adds `cubes.tz_rules` (D51-E):
   the zone rules of a Cube's greeting, written when they change,
   used only for a mismatch hint.

   The rooms and the users are held by uuid, not by a foreign key across restore
   scopes. The store checks them on write. A restore of `cubes` or `users` leaves the
   memberships, and one whose target is gone is ignored and shown as lost.
   All three tables go into a new restore scope, `apartments`, after `cubes` in
   `RestoreScopes`; a restore of it carries the dates.
3. **The range:** both null is always; a start only is an open end; an end only runs
   from the row's creation until then; the interval is `starts <= t < ends`,
   each read as a local time in the apartment's zone at the moment of the check (D51-E:
   a skipped time counts from the end of the gap,
   a repeated one at its first occurrence).
   Stays of one user in one apartment may not overlap: `409 stay_overlap`, checked in
   the writing transaction. One that begins where another ends does not overlap.
4. Routes, each needing `apartments` (`{id}` is the key or the uuid),
   the three stay routes excepted: Block 9 registers them under `guests`,
   and a scoped caller needs that (see "What Blocks 3 to 9 built"):
   - `GET`/`POST /api/v1/apartments`;
   - `GET`/`PUT`/`DELETE /api/v1/apartments/{id}`; the `GET` lists the apartment's
     stays, past ones too, each with its id, user, dates and state;
   - `PUT`/`DELETE …/{id}/rooms/{room_uid}`;
   - `POST …/{id}/users/{name}/stays`, body `{starts_local, ends_local}`,
     adds a stay;
   - `PUT …/{id}/users/{name}/stays/{stay}` changes its dates (a past stay is
     `409 stay_past`);
   - `DELETE …/{id}/users/{name}/stays/{stay}` ends a stay: a current one gets
     `ends_local` = now (the apartment's local minute);
     a coming one is deleted; a past one is `409 stay_past`, unless
     `purge=true` from a holder of `apartments`, which deletes it.

   These replace the earlier `PUT`/`DELETE …/{id}/users/{name}`.
   Stays are local date-times with no offset (D51-E,
   which replaces D44-A's instants).
   `{name}` is a login name or a user's uid.
5. **The guard (Q5-A):** the three stay routes answer `501 scope_not_enforced` and
   write nothing, until Block 12 removes the guard.
   They also refuse an owner (`400 owner_unscoped`) and an integration's user (`400`,
   since it takes its linked user's scope).
6. An apartment with a lost room says so on its card until the owner acts.
   A removed apartment's stays keep their dates; Block 9's list shows them as
   "removed apartment".
7. System settings → Apartments: the list, a room picker across Cubes, and the users
   with their stays: date and time fields in the apartment's zone, with its name
   beside them and the defaults 15:00 and 11:00; a list of each user's stays.
   All are shown as not yet available while the guard stands.
   - Deleting an apartment asks with a warning `Question` under its button.
   - Row actions sit in a ⋯ menu read top down.
8. Audit lines for every change.
9. **The server's time zone (D51-E):**
   the setting `server.time_zone` in Maintenance, its warning alert,
   and the zone rules of each Cube (docs/api-v1.md and docs/store.md say how).

**Verification:**
- route tests: capability, key rules, the guard, the owner refused;
- the range: both null, a start only, an end only, both,
  a start not before the end (`400`), overlap (`409`), a back-to-back pair,
  a skipped and a repeated local time;
- ending: a current stay gets `ends_local`, a coming one goes,
  a past one stays and needs `purge`;
- restore tests: `cubes`, `users` and `apartments`, each alone, the dates kept;
- `TestCapabilityTableCoversRoutes` and `TestPageCapabilitiesAreTheServers`;
- `make ui-test`.

### Block 5: Labels (done)

**Done:**
in "feat(server): Rooms, devices,
apartments and roles carry a label per language, given in the caller's".
Departure: item 6 is Block 6's (Block 6 builds it).

1. A migration adds `room_labels`, `device_labels`, `apartment_labels` and `role_labels`.
   Each has:
   - `target_id … REFERENCES <target> (id) ON DELETE CASCADE`, each in its target's
     restore scope (`cubes`, `cubes`, `apartments`, `users`);
   - `language`: one of the six UI languages, or `''`;
   - `label`;
   - unique `(target_id, language)`, and the replication columns.
2. A resolver used by every answer that holds a name: rooms, devices, the log's `data`,
   apartments, roles, `me`, and the stream's events.
   It falls back in this order:
   1. the label in the caller's language;
   2. the label in `''`;
   3. the stored name;
   4. for a built-in role, its i18n text.

   `cube_name` stays raw where the target is a Cube's.
3. `PUT`/`DELETE …/{target}/labels/{lang}`, and `GET …/labels`
   (`{lang}` is one of the six, or `default` for `''`):
   - rooms and devices need `rename`;
   - apartments need `apartments`;
   - roles need `roles`.
4. A soft-deleted target keeps its labels (D17), and no route shows them.
5. The caller's language is its `ui` preference, else `Accept-Language`, else `''`.
6. The page: none in this block.
   The delete question and the editor are Block 6's `NameField` (item 5 there).

**Verification:**
- store tests of the cascade;
- the resolver's order;
- a route test per target type;
- a stream test in which a label changes an event's `name`.

### Block 6: Label languages and the shared `NameField` (done)

**Done:**
in "feat(server): The name fields take a row per chosen language,
chosen in Maintenance", which also builds Block 5's item 6.

1. The setting `labels.languages`: a list of the six, empty by default,
   in GET/PUT /api/v1/settings and in System settings.
   `GET /api/v1/me` gives the list as `label_languages` to a caller that may write a
   label (`rename`, `apartments` or `roles`), so that a field shows its globe
   without `settings`.
2. `NameField` in `internal/server/ui/src/shared/`, with its row in docs/ui.md:
   - the name input, holding a draft;
   - a button with a globe, labelled "Translations: n of m";
   - one row per listed language, with its code;
   - the button hidden while the list is empty.
3. The room, device, apartment and role name fields take it.
4. It is built on `shared/field.tsx` (`TextField`, `Field`, `limit`, `useDraft`) and
   `shared/forms.ts`, both read before the block.
5. A row's Delete asks with a warning `Question` under its button (Block 5's item 6).
   No `Picker` is drawn, since a row per chosen language needs none;
   the label of no language stays the API's.
   The rows are written with the form's save, after the name.

**Verification:**
- `make ui-check`;
- `make ui-test`: 390 and 1100 px, keyboard use, the empty list;
- `TestSharedPartsKnowNoRegion`.

### Block 7: The apartment view (done)

**Done:**
in "feat(server): An apartment's rooms are read and set through the apartment,
on whichever Cube holds them" (7a), "feat(server):
An apartment has one event stream of its rooms,
merged from its Cubes and resumed per Cube" (7b) and "feat(server):
The page lists apartments in the Cube choice and shows an apartment's rooms with
the one tile" (7c).

1. Routes:
   - `GET /api/v1/apartments/{id}/rooms`;
   - `PUT …/{id}/rooms/{room_uid}/setpoint`, `…/config` and `…/program`;
   - `PUT …/{id}/devices/{device uuid}/setpoint` and `…/lock`.

   Each resolves to the Cube route it stands for, so the queue, the budget and the
   confirmations are unchanged.
   A scoped user reaches them without `apartments` (Block 9);
   an unscoped one needs it beside the room's capability.
   `GET …/{id}/rooms` drops hidden rooms, as the views do (a hidden room keeps its
   row since #667), and a test covers it.
   An apartment outside the scope, a past or a coming stay's, is `404`, the same code
   and text as an unknown one (Block 9).
2. The merged stream:
   - a ticket's target becomes `cube:<key>` or `apt:<uuid>`, and the redeem takes the
     target from the route pattern;
   - `subscriber` gains `rooms` (`nil` for unscoped), and `sees` and the replay drop an
     event of a room outside it;
   - `POST /api/v1/apartments/{id}/events/ticket` and `GET …/events` subscribe to each
     Cube's runtime under its `subsMu`;
   - Cube events are dropped;
   - the cursor is P2's.
3. The page: the Cube picker lists the apartments after the Cubes for a holder of
   `apartments` and `read`.
   An apartment shows its room tiles as a Cube does,
   with main's `rooms/Tile.tsx` reused, not copied:
   its greyed rule, tip and ⋯ menu come with it.
   The ⋯ menu shows items by the user's capabilities, so a guest with `setpoint` and
   without `repair` gets no Repair… and no Wake up.
   The guest's home screen (Block 9's notice and My stays) is Block 9's.
   The stream's end by the clock is Block 11's.
   While an apartment is shown, the last Cube's own stream stays open beside the
   apartment's (pairing, toasts, the live log and restore progress need it);
   the tiles take their events from the apartment's alone (the Gap decisions).

**Verification:**
- route tests with two fake Cubes;
- the merged stream's order, filter, cursor and `resync` for one Cube;
- a hidden room is not in `GET …/rooms`;
- `make ui-test`.

### Block 8: Proxy switches and the shared-LAN alert (Q2) (done)

**Done:**
in "feat(server): The Cube proxy can be switched off for the server and per Cube,
and comes back as it was", "feat(server):
The page switches the Cube proxy for the server and per Cube,
and asks before cutting clients" and "feat(server):
The log warns while the Cube proxy listens and an apartment has a user,
and settles itself".

1. The setting `proxy.enabled` (on by default, in GET/PUT /api/v1/settings):
   - off stops every proxy listener and its discovery answers;
   - on starts the listeners again;
   - a listener fixed by `-proxy` reports `fixed_by` (P5).
2. A migration adds `cubes.proxy_enabled` (1 by default).
   `PUT /api/v1/cubes/{sn}` takes `proxy_enabled`, which stops or starts that Cube's
   listener and keeps its address and serial.
   The Cube card gets the switch.
   A listener runs only where both switches are on.
3. The alert `proxy_apartments`, at warn,
   while a proxy listens and an apartment has a user (D52-A:
   a stay that is current or coming), checked at these triggers,
   at the start and once a minute:
   - it is raised at the start, when a membership makes the first user of any
     apartment, and when a switch starts a listener;
   - the server settles it, with a `settled` line, when either condition ends;
   - an owner may settle it too, and it then stays quiet until the condition ends and
     forms again.
4. docs/proxy.md and the user manual: the proxy has no sign-in, so an apartment is not
   isolated on a shared LAN; the switches and the alert.
   Note that Home Assistant's `maxcube` reads through the proxy.

**Verification:**
- fake-Cube tests: listeners stop and start with each switch, and keep their address;
- the alert's raise, its settle by the server and by an owner, and its quiet after an
  owner's settle (memberships inserted in the store, since the guard stands);
- `make lan-test`, since the discovery answers change;
- `make ui-test` for both switches.

### Block 9: The scope bound (done)

**Done:**
in six parts, "feat(store): A user's scope is its current stays,
bounded by its maker's, and no write or restore widens it" (9a), "feat(server):
A scoped user keeps only what a guest may do, and an owner,
a notice or a link never widens it" (9b), "feat(server):
A guest reaches its apartment's rooms, and any other apartment,
room or device is a 404" (9c), "feat(server):
me tells a user its scope and until when it holds,
and me/stays lists its own stays" (9d), "feat(server):
A guest who makes users reaches only those it made,
and gives them stays only within its own" (9e) and "feat(server):
A guest lands in its apartment, sees its stays,
and the page follows its scope as stays end" (9f),
then the owner's three decisions, each in its own commit: D57-A "feat(store):
0.19 refuses the store until a downgrade disables every user 0.20 scopes",
D58-A "feat(server): A stay given asks for the password,
and a stay changed asks only where it grows" and D59-A with D60-B "feat(store):
A guest role holds only what a guest may do,
and the built-in guest loses configure".
The proxy fix that the block's check found is Block 8's "fix(proxy):
A client accepted just before the proxy stops is cut with the others,
not served on".
Blocks 9 and 10 ship together (D53-B).

1. A migration, `0305_scope_bound` (min_reader 305, D57-A):
   - adds `users.bound_by_maker`, set at creation where the maker's effective scope is
     not `nil` (P4);
   - adds `users.scoped` (D56-A), set by the first stay row;
     it flags every user that already holds one;
   - adds `user_bounds` (user, `room_uuid`, `created_at`) in restore scope `users`;
   - adds `roles.guest` (D42-A, moved here from Block 13), the built-in `guest`
     seeded with the flag and without `guests` (Q3); `owner` and `integration`
     refuse the flag;
   - strips guest roles of every capability outside the guest set (D60-B);
   - its down part disables every live user that 0.20 scopes,
     and ends no session: a disabled user is refused at its next request,
     in 0.19 as in 0.20.
2. The scope, as in the Design summary:
   - `store.ScopeOf(user, now)` is computed in `principalFor` and in `actingFor`
     with their `now`, from the linked user for an integration's user,
     and never cached across requests;
   - "scoped" is "the scope is not `nil`"; no check reads `len(scope)`;
   - the scope holds `until`,
     the next start or end after now (Block 11 arms the timer);
   - it is kept by `admittedNow`, `stillActsFor` and `admitPush`;
   - the D4-A capability drop applies to `p.caps` in the same places,
     before a second factor's limit; it keeps `notifications` (D54-A);
   - no `units.*` capability exists until AP HeatSource builds it,
     and its Block 9 adds them to the kept list;
   - `accessOf` in `users_api.go` also serves SecondFactor's limited sessions; the
     scope drop and the marked drop both act in `principalFor`.
3. **The copy (Q1):**
   when a maker stops being scoped by a write,
   its effective scope at that moment is written into `user_bounds` for every
   user it bounds, in the same transaction.
   The writes are removing the maker and clearing its flag or its bound (`ClearScoped`,
   `ClearBound`, D56-A);
   a maker without the flag copies when its last row is deleted.
   A maker whose stay merely ends is still scoped, with the empty set;
   nothing is written by time.
   A copy made in a gap is the empty set.
   Only an unscoped holder of `users` clears `bound_by_maker` and the flag.
4. **`me` (D45-A, as built):**
   - `meOf` uses `p.caps` where a scope applies;
   - `GET /api/v1/me` carries only what the principal holds:
     `scope` (null where unscoped, else the current apartments,
     each with its `name` in the caller's language and the rooms it reaches),
     `scope_until` (null or an instant), `has_stays`,
     and `time_zone` (the server's);
   - `GET /api/v1/me/stays` lists one entry per stay of the user:
     `{id, apartment: {key, name}, time_zone, starts_local, ends_local,
     starts_at, ends_at, state}`,
     with `state` set by the server's clock
     and each stay shown in its apartment's zone (D51-E);
   - a stay that is not current shows its name and dates and nothing else:
     no rooms, no counts, no link to the apartment routes
     (those are `404` outside the stay);
   - the entry of a removed apartment has `apartment: null`; the page says "removed
     apartment";
   - both are `self` routes (Block 10), so they work with an empty scope.
5. `users_api.go`:
   - a scoped holder of `guests` sees and manages only the users it made;
     any other user is `404 user_unknown` (D55-A);
   - it assigns only apartments inside its scope, and stays only inside its own
     windows for that apartment (`400 stay_outside_yours`);
   - it gives only roles the rank rule allows;
   - **D36-A:** it may give a one-time code to, and reset the second factor of, a
     user it made, and only those: "reaches" narrowed to "made";
   - **D58-A:**
     the stay routes ask for the password: `POST` always,
     `PUT` where the stay grows (an earlier start, a later end,
     a start or end removed), `DELETE` never;
     they still answer `501` until Block 12;
   - each new or changed write route has its row in `askRoutes` and in
     `docs/api-v1.md`'s table (`TestAskTableCoversRoutes`);
   - the users list says "needs a factor and has none" (`without_second_factor`) and
     shows the one-time-code badge and its end, as SecondFactor's Users does.
6. A stream ends at its next keep-alive when its scope has changed by a write;
   removing a user and each stay write nudge the streams at once.
   The end by the clock is Block 11's.
7. **The page:**
   - the Cube picker of a scoped user lists its apartments alone,
     from `me.scope`, and never asks for the list of all apartments;
   - **the home screen:**
     a guest with one current apartment lands in it, one with several chooses;
     with no current stay but `has_stays`,
     the Rooms page shows a notice with the next stay ("Apartment 1,
     from 12 July, 15:00") and a button to **My stays**, which lists the stays,
     current, coming and past, read-only;
     a guest with no stays is told that it has no apartment yet,
     and an unscoped user sees no list;
   - a guest may sign in before and after its stay and sees its own settings and
     its stays;
   - a timer at `scope_until` (by the server's clock) reads `me` again,
     the picker and the stream follow;
     a stream end or an apartment `404` reads them too;
   - times show in the stay's own `time_zone`.

**Verification:**
- a table test over roles × scoped or not × maker chains × integration links, with
  rows for:
  - an empty intersection, an apartment without rooms, and the depth cap;
  - a removed maker, and a maker cleared of its flag (the copy);
  - a manager put into an apartment after making users (no bound);
  - the clock: a past stay only, a future stay only, a gap between two stays, an open
    end, a stay ending exactly now, and a daylight-saving change;
  - a guest role with no row (the empty set, not unscoped), and a user with rows and
    none current (scoped, empty);
  - a maker whose stay ended (the users it made have none; no copy written);
  - a limited and scoped session;
- `admittedNow`, `stillActsFor` and `admitPush` keep the scope, at the call's `now`;
- `GET /me` and `GET /me/stays` of a scoped user in each state, and of an unscoped one;
- a maker's code and reset: only for users it made;
- a maker's stay outside its own windows is `400`;
- the migration, its down part against `ScopeOf` for every user,
  and the refusal of a reader for 304 and 202 (D57-A);
- a guest role refused any capability outside the guest set (D60-B);
- `make ui-test`: the home screen with and without a current stay.

### Block 10: Route scope modes, `/me/profile`, and the route table test (done)

**Done:**
in its parts 10a to 10e, "feat(server): A guest's page reads no Cube route,
only its apartment's view, its stream and the log" (10a),
"feat(server): Every signed-in user reaches its own account through
/api/v1/me/profile" (10b), "feat(server): The page reaches the signed-in user's own
account through /api/v1/me/profile" (10c), "feat(server):
A scoped user gets only its own commands of its rooms, in short,
and its own failed sign-ins" (10d) and "feat(server):
A scoped user finds every route outside its own as a path no route has" (10e);
then D62-A, "feat(server): A scoped maker holding guests sees and settles
the failed sign-ins of the users it made", and D67-C, "feat(server/handover):
A guest takes its session to the home address, and its app learns the way home".

Blocks 9 and 10 ship together (D53-B):
until this block closes the house, a scoped user reaches by route what the
capabilities it keeps reach.
The block runs in the parts 10a to 10e below, in that order, 10e last.

1. **The review (D6) is done** (2026-12-18):
   "NOTE Apartments v1.4: block 10 route table review", folded into this text.
   It read the 232 registered routes and called each as two scoped users on the
   apartment tests' two-Cube rig: one with a current stay, one without.
2. **Six modes.**
   `unscoped` is the default of a registration.

   | Mode | Routes | n |
   |---|---|---|
   | public | the sign-ins, the key statements, the server's proof, the revoke by code, an integration's request; no principal | 14 |
   | `self` | `/me` and everything under it, `/me/profile/…` and `/me/stays` among them; `POST /logout`, `POST /login/key`, `GET /push/vapid` | 19, and 23 twins |
   | `maker` | `GET`, `POST /users`; `/users/{name}/…`; the three stay routes | 29 |
   | `apartment` | the apartment's view and its stream | 10 |
   | filtered | `GET /commands/{id}`; `GET /log`, `GET /log/alerts`, `POST /log/alerts/{id}/settle` | 4 |
   | `unscoped` | everything else, every route under `/cubes` among them | 156 |

   There is no `room` mode (D59-A):
   every route under `/api/v1/cubes` is `unscoped`,
   and a scoped principal reaches its rooms through its apartment's routes alone.
   `GET …/devices/{rf}/lives` lists other Cubes' lives with room ids;
   it needs nothing more, since every `/cubes` route is `unscoped`.
   An integration's user linked to a scoped user finds no Cube
   (P3's plan in the Home Assistant repository covers that).
3. **The routes by surface** (232; the twins are new and not counted):

   | Routes | n | Capability | Mode |
   |---|---|---|---|
   | `POST /login`, `/login/start`, `/login/finish`, `/login/second`, `/login/code`, `GET /login/providers`, `/login/oidc/…` (3), `GET /key-statements`, `POST /server-proof`, `POST /tokens/revoke`, `/integrations/requests…` (2) | 14 | none | public |
   | `POST /login/key` | 1 | any | `self` |
   | `/me` and the 15 routes under it (token, password-mark, second-factor, stays, preferences, push), `POST /logout`, `GET /push/vapid` | 18 | any, `preferences`, `notifications`, `read` | `self` |
   | `GET`, `POST /users` | 2 | `users` | `maker` |
   | `/users/{name}/…` | 24 | `users` | `maker` |
   | `POST`, `PUT`, `DELETE …/apartments/{id}/users/{name}/stays…` | 3 | `guests` | `maker` |
   | The apartment's view: `…/{id}/rooms`, its config, program and setpoint, `…/devices/{device_uid}/setpoint`, `…/lock`, `…/events`, `…/events/ticket` | 10 | `read`, `setpoint`, `lock`, `configure` | `apartment` |
   | Managing apartments: `/apartments`, `…/{id}`, `…/{id}/rooms/{room_uid}`, `…/{id}/labels…` | 10 | `apartments` | `unscoped` |
   | `GET /commands/{id}` | 1 | `read` | filtered |
   | `GET /log`, `GET /log/alerts`, `POST /log/alerts/{id}/settle` | 3 | `read` | filtered |
   | `GET /cubes/{sn}/log` | 1 | `read` | `unscoped` |
   | `GET /cubes`, `GET /cubes/{sn}` | 2 | `read` | `unscoped` |
   | `GET /cubes/{sn}/rooms`, `…/devices`, `…/events`, `POST …/events/ticket` | 4 | `read` | `unscoped` |
   | `/cubes/{sn}/rooms/{id}/…`, `/cubes/{sn}/devices/{rf}/…` | 45 | 15 kept, 30 `rename`, `structure`, `pair`, `repair` | `unscoped` (D59-A) |
   | Pairing (3), restore (3), backup and backups (6), repair and reset (2), clock, reboot, refresh; `POST /cubes`, `/cubes/discover`, `PUT`, `DELETE /cubes/{sn}` | 21 | `read` (2 `GET`s), else dropped | `unscoped` |
   | `GET /system`, `GET /update` | 2 | `read` | `unscoped` |
   | `GET /app-link`, `POST /me/handover` | 2 | `read` | `self` (D67-C) |
   | Settings, store, config, audit, roles, capabilities, providers, integrations, `backups/unserved`, server backups, keys and targets, `setup/backup`, the update's writes, restart, reload, reboot | 70 | dropped by D4-A, or `owner` (12) | `unscoped` |

   `/healthz`, `/ca.crt` and the page's files are given to the mux directly,
   with no principal.
   The unit routes of AP HeatSource do not exist yet;
   until its Block 9 they come `unscoped`, the default.
4. **What each mode does** for a scoped principal;
   an unscoped one meets none of it:
   - `unscoped`:
     `404`, checked in `authorize` **before the capability**,
     so the answer is the same whatever the principal holds.
     The body is the mux's own for a path no route serves.
     A write refused so is an audit row, `refused`.
     The management routes of apartments,
     `403 capability_required` at the end of Block 9, become `404`;
     `docs/api-v1.md`, "The apartment's view", says `403` and changes.
   - `self`:
     the route as for anyone, its capability still asked.
     A twin refuses as `selfOf` does;
     `me/stays` refuses a call through an integration.
   - `maker`:
     `404` without `guests`, and on its own name under `/users/{name}/…`
     `404 user_unknown` (D46-A).
     The handlers narrow the rest (Block 9's 9e):
     `404 user_unknown` for a user it did not make,
     `…/register` taking such a name as one to add,
     and the stay routes keep 9e's `400 stay_outside_yours`
     for every name the maker did not make, its own included.
   - `apartment`:
     9c's resolver.
   - filtered: the handler narrows by the scope.
   - Every answer to a scoped principal carries `Cache-Control: no-store`,
     the mode's `404` and the apartment's stream among them.
     No answer of the API has it today but the provider's return and the server's proof,
     and the apartment's stream sets `no-cache`.
5. **The registration carries the mode.**
   - `api` stays `unscoped`; `apiSelf`,
     `apiMaker` and `apiFiltered` stand beside `apiApt`, which is `apartment`.
     The four helpers that take `api` as a parameter (`configRoutes`,
     `repairRoutes`, `serverBackupRoutes`, `newBoxRoutes`) take `api` alone,
     so their routes stay `unscoped` by construction. 52 existing calls change
     their registrar; the 23 twins are new.
   - `register` records each route with its capability and mode on the server.
     The tests read that list from a started server in place of the regex of
     `registeredRoutes` in `openapi_test.go`,
     which knows `api(` and `apiApt(` alone: `TestOpenAPICoversRoutes`,
     `TestCapabilityTableCoversRoutes` and `TestAskTableCoversRoutes` would lose
     the other registrars' routes without a word.
6. **`/me/profile/…` (D46-A):**
   twins of the `/users/{name}/…` routes a user may call on its own account.
   Without them a scoped guest could not change its password,
   set up a second factor, link a provider or end a session,
   since `/users/{name}/…` is `404` to it.
   - **The routes:**
     every route under `/users/{name}/` but the user's `DELETE`, 23:
     - `GET`, `PUT /me/profile`;
     - `GET`, `POST …/tokens`; `PUT`, `DELETE …/tokens/{id}`;
       `POST …/tokens/{id}/rekey`;
     - `POST …/register` (the OPAQUE password change);
     - `GET`, `POST`, `PUT`, `DELETE …/second-factor`;
       `POST …/second-factor/recovery`, `…/code`;
       `PUT …/second-factor/provider`;
     - `GET`, `POST …/identities`; `PUT`, `DELETE …/identities/{id}`;
       `POST …/identities/link/{key}`;
       `GET`, `POST`, `DELETE …/identities/link/pending/{code}`.

     `…/second-factor/code` answers `2fa_code_not_own`, as its original does for
     one's own account; it stays, to keep the set whole.
   - **The wrapper** sets the name from the principal (`r.SetPathValue`) and calls
     the twin's handler, so the handler's own narrowing still applies (a guest cannot
     change its own role or end date). It refuses where `selfOf` would: a principal
     with no user, or one through an integration (`refuseSelf`).
   - **The prefix is `profile`:** `/api/v1/me/second-factor` already exists and
     unlocks a session.
   - Each twin has its original's `actions` entry,
     since `register` audits by pattern and a password changed through
     `/me/profile` would otherwise write no audit row and no command;
     its original's `askRoutes` row;
     and its row in `docs/api-v1.md` and the OpenAPI file;
     `api.d.ts` is regenerated.
7. **The commands' filter:**
   a scoped caller gets its own command of a room in its scope, with its id,
   action, state, status and times, and the result's `ok`, `confirmation`,
   `discarded` and error code; no Cube, room number, budget or steps.
   Anything else is `404 command_unknown`, as an unknown id.
   Block 11's former item 4 is this.
8. **The log until Block 12:**
   the log, its alerts and the settle give a scoped principal its own account's
   lines alone, which `me.failed_sign_ins` lists.
   An alert of the house is `404` to settle.
   `GET /cubes/{sn}/log` is `unscoped` (D59-A).
9. **D59-A's cost:**
   a scoped user that holds `configure` has no new-battery mark and no device
   settings or programme, even in its own rooms.
   For a guest role that is moot (D60-B);
   Block 17's follow-ups name the later plan.

**The split,** by Block 9's pattern; each part is testable alone,
and none breaks the page or widens what a scoped principal reaches:

- **10a, the page:**
  where `me.scope` is not null,
  no read of `/cubes` or of a Cube's time zone (the page's start and its poll read them,
  and `refresh` would say "cannot load"),
  and no Cube stream beside the apartment's (7c).
  System info (`#info`, which reads `/system`) is hidden,
  and the log reads `/log`, without the Cube choice.
  The failed sign-ins notice keeps settling through `POST /log/alerts/{id}/settle`.
  Against Block 9's server this only skips calls.
- **10b, `/me/profile`:**
  the 23 twins and their wrapper, with their `actions` and `askRoutes` rows,
  OpenAPI, `api.d.ts` and the docs.
- **10c, the callers:**
  every call of the own name moves to `/me/profile`:
  - My profile (`src/profile/send.ts`, `src/shared/account.ts`): the record,
    the sessions and keys, the identities and their link, the second factor;
  - the unlock's factor set-up, `POST` and `PUT …/second-factor`, in
    `src/signin/Unlock.tsx`;
  - the sign-in's password change:
    `login.js`'s `PUT /users/{name}` and `POST …/register`,
    and `src/index.ts`'s `PUT`.

  `userPath` (`src/shared/account.ts`) also serves the Users card,
  where the name is another's: only the own name moves.
  The app's three token calls move in Block 16.
- **10d, the filtered routes:**
  items 7 and 8.
- **10e, the modes and the table test:**
  - the registrars and the recorded list (item 5), the check in `authorize`,
    `maker`'s refusals, `no-store`;
  - **the table test keeps its own table:**
    every route with the mode this block gives it,
    kept apart from the registration,
    so that asserting a mode is not the registration checking itself.
    It fails on a registered route with no row, on a row with no route,
    on a mode that differs, and on a path value it cannot fill.
    It calls every route as each principal under Verification and asserts by the mode;
  - the docs' "A scoped user", "The apartment's view" and "A scoped maker".

  It closes the house, so it goes last,
  when nothing a guest uses needs a route it closes.

**What a guest still needs, and the table keeps open:**
`POST /login/key` is `self` (as `unscoped` it would stop every scoped user of
the app at its next start); the own account's calls are the twins';
`/app-link` and `/me/handover` are `self` (D67-C; `unscoped` as this block built them):
by them a guest's page and app learn the way home.
`GET /update` and `GET /apartments` are not needed (the first is asked for by holders
of `settings` or `update` alone, and 9f reads `me.scope`).
`…/life/restore` is `unscoped` (R10).

**Verification:**
- the table test's principals:
  - a scoped user with a current stay whose role holds every capability;
  - a `guest` with no stay;
  - a scoped maker, on its own name, a user it made,
    a user it did not make and a name no user has;
  - a call through an integration whose user is linked to a scoped user;
  - an owner, for whom nothing changes;
- `unscoped`:
  the answer equals the mux's `404` for a path no route has, byte for byte,
  on a route whose capability D4-A drops (`403` at Block 9) and on an owner's route;
  the same code and text for an existing target outside the scope and an unknown one;
  a write refused so is an audit row, `refused`:
  10e has `authorize` return the principal so that it is audited,
  since a nil principal is only counted per address;
- `self`:
  `POST /login/key` with a scoped user's key opens a session; logout,
  `/me/token`, push, preferences and `push/vapid` answer;
  `/me/stays` and a twin refuse a call through an integration;
- the twins: each behaves as its original for the principal's own account,
  refuses an integration's call and a call with no user,
  and leaves the role and the end date; a row for each (`self`),
  one for the principal's own name under `/users/…` (`404`) and one for another user's;
  each twin's audit row and command row equal its original's;
- `maker`:
  without `guests`, `404`; on the own name under `/users/…`,
  `404 user_unknown` with the body of a name no user has;
  the stay routes answer `400 stay_outside_yours` for every name it did not make;
- the commands' filter: a scoped user's own command of a room in its scope
  answers without the Cube's serial, the room number, the budget and the steps;
  its own command of a room outside the scope,
  another's and an unknown id answer one `404`;
- the log's filter until Block 12:
  the own failed sign-ins are listed and settled; no room's line is shown,
  and an alert of the house is `404` to settle;
- a ticket of a Cube's stream taken before its user was scoped is refused at its redeem;
- `no-store` on a `200`, a `4xx`,
  the mode's `404` and the apartment's stream of a scoped principal;
  nothing added for an unscoped one;
- `make ui-test` as a guest: no request to `/cubes…` or `/system`,
  not at the start, not in the poll, not in the apartment's view; My profile,
  the unlock's factor set-up and the sign-in's password change go through `/me/profile`;
  System info is hidden and the log reads `/log`;
- `TestAskTableCoversRoutes`, `TestCapabilityTableCoversRoutes` and
  `TestOpenAPICoversRoutes`, reading the recorded list.

### Block 11: Stream, push and notifications for a scoped principal (done)

**Done:**
"feat(server): A scoped user's stream ends with its stay
and carries its rooms' notifications, as push does", then D63-B, "feat(server):
A scoped user is told when the heating of its rooms is out of reach
and when it is back".

1. A scoped principal's `POST /cubes/{sn}/events/ticket` is `404`: done by 10e,
   since every `/cubes` route is `unscoped`.
   The apartment stream is its stream, and its keep-alive checks the scope again
   (Block 9's 9c).
2. **The stream's timer (Block 9's `until`):**
   - the stream arms one timer for the scope's `until` and ends there;
   - `sees` and the replay also drop an event when its time is at or after `until`,
     so nothing is sent in the gap before the timer runs;
   - **the replay's lower time bound:**
     the replay judges ring events by today's room set,
     so a cursor from an earlier stay would replay what happened between two
     stays while the ring holds it;
     the replay drops events before the scope's start, or resyncs across stays;
   - the keep-alive stays as the check for changes by writes.
3. **Push** filters by the scope at send time, the call's own (D54-A:
   `notifications` is kept, so a scoped user can hold a push subscription).
4. *Moved to 10d:*
   `GET /commands/{id}`.
5. **Notifications on the apartment's stream:**
   the page's toasts came on the Cube's stream (7c),
   which no longer opens for a scoped user.
   The apartment's stream carries the user's own notifications,
   filtered by the scope when sent, as item 3 does for push.
6. The serial and the user names on apartment events (`serial`, `by`,
   `effective_user`,
   `real_user`) are already stripped by 9c for a scoped subscriber;
   a test here keeps them so.

**Verification:**
- stream tests: the ticket refused, the scope narrowed mid-stream, the stream ended by
  the timer with a fake clock, no event sent at or after `until`, the replay dropping
  the same, a cursor from an earlier stay not replaying the gap between stays;
- a push test, with a stay that ends between two sends;
- a notification of a room outside the scope not sent on the apartment's stream;
- `make ui-test` as a scoped user: picker, tiles, toasts, no Cube cards.

### Block 12: The scoped log window; the membership guard lifted (done)

**Done:**
"feat(server): A guest reads its rooms' log only for its own stays,
and stays now take effect" (D64-A, D65-A), then D66-A, "feat(server):
A guest settles only its own failed sign-ins and its users',
not the alerts of its rooms", and D68-B, "feat(store/log):
A waiting line whose room, device, command or user a restore removed is kept".

1. A scoped principal's rows are those with `room_id` in its scope and `time` inside
   one of the user's own stay windows for an apartment that holds the room:
   - a window is a row's `[starts_local, ends_local)`,
     read in the apartment's zone at the moment of the check (D51-E);
   - a null start counts as the row's `created_at`, a null end runs to now;
   - the windows for a room are the union over the user's rows for the apartments
     holding it, so a guest never reads the previous or the next guest's log;
   - during a current stay the guest reads the rows of its earlier stays in that
     apartment; after the stay, none, since its scope is empty;
   - for a scope from a bound alone: its own creation, cut by the maker's windows,
     as the bound's scope already is.

   Rows with a `NULL` room are never shown to it.
2. `GET /log`, `/log/alerts` and `POST /log/alerts/{id}/settle` apply it
   (the settle for the own lines alone, D66-A);
   Block 10d gave them the own account's lines alone,
   and this widens that to the windows, the own account's lines kept.
   `GET …/log` of a Cube is `unscoped` under D59-A, and not this block's.
   What is left out is what the stream leaves out (`scopedEvent`),
   other people's names among it (D64-A).
3. **The guard of Block 4 is removed in this commit,** on the three stay routes.
   Membership then works, and the alert of Block 8 can fire in practice.
   The stay routes nudge the streams (they are wired behind the guard,
   Block 9's 9e): until the guard is lifted a stream runs up to one keep-alive
   (30 s) on its old scope after a stay write, and a test with the guard lifted
   proves the nudge.
4. **R4:** reads resolve `log.device_id` through `merged_into`, one step, as the
   Analysis says; Block 2 left it unbuilt.
5. **S3:** rows written between a move's radio writes and its new life carry the old
   life and the new room; scoping by device life uses the life's
   `[started_at, ended_at)` window, not the row's `room_id` alone.

**Verification:**
- a log test with a device moved between apartments, and a room setpoint visible;
- the windows:
  - a membership made in advance: no log of the previous guest;
  - two stays with a gap: no log from the gap;
  - one room in two apartments;
  - a null start, a null end, and a daylight-saving change;
- the own account's lines still listed and settled;
- settle refused outside the scope;
- Block 4's guard test now expects success, and the streams are nudged;
- a revived device's rows found under its continued life (R4);
- a row written during a move scoped by its life's window (S3);
- `make ui-test`: the users of an apartment, with their stays.

### Block 13: Guest roles

**Done by Block 9**
(D42-A, D59-A, D60-B):
- the column `roles.guest`, and the capability rule:
  a guest role holds only `read`, `setpoint`, `lock`, `preferences`,
  `notifications` and `guests` (`store.GuestCapabilities`);
- the store's refusal of any other, and `400 guest_capability`, naming it, from
  `PUT /api/v1/roles/{key}` before the password is asked;
- the strip of guest roles by migration 0305 (the built-in `guest` loses `configure`),
  and the restore's strip, logged once;
- the runtime cut of a guest role's principal;
- `GET /api/v1/roles` with each role's `guest` (read only) and `guest_capabilities`;
- the editor's greyed switches for a guest role's other capabilities,
  with a note.

**What is left:**
1. `PUT` and `POST /api/v1/roles` take `guest`, on the plain routes.
   The store refuses the flag on a role that holds a capability outside the set
   (`400 guest_capability`); `owner` and `integration` are immutable already.
   The flag and the capabilities of one request are judged together, on the row it
   leaves, and again in the write's transaction (`putRole` judges by the row as it was).
   The editor keeps the `GuestMay` rule when the flag is turned on.
   `auto_role` is unchanged and still refuses `guests`.
2. A flagged role may hold a marked capability (SecondFactor's) among the six:
   such a guest is limited at sign-in until it enters the new code or sets up a factor.
   No code is needed; a test holds it.
3. **The flag in place of the name `guest`:**
   `guestOf`, `mayAssign`, `reaching`, `manageFail` and `assignFail` of `users_api.go`,
   and the page's `sendUsers.ts`, `Users.tsx` (the default role) and `Profile.tsx`,
   compare the role's key today.
   They read the flag: `store.User.GuestRole`, and for a new user the role's own, which
   `postUser` reads from the store before `mayAssign` (it hands over the key alone
   today). A user's shape gains `guest_role` (a bool).
   A holder of `guests` gives only flagged roles it outranks.
   A guest with `guests` invites within its own bound (Block 9).
   A user whose role is flagged is always scoped (Block 9).
4. `me` answers `guest_roles: [{key, name}]` to a holder of `guests`: those it may
   give; absent for others. The guest form and Block 15's card offer them.
5. The roles editor shows the flag's switch beside the marked capabilities
   (`admin/Roles.tsx`), with a notice that a flagged role is always scoped and sees
   nothing until it is in an apartment, and that it can hold only the six.
   Turning it on asks first where the role has users.
6. `askRoutes`, the row of `PUT /api/v1/roles/{key}`: turning the flag off asks for the
   password, turning it on does not, as the rows of `…/disabled` do; off needs the
   role's capabilities (`mayEnableRole`).
   Off, a user with a stay stays scoped (D56-A); one without reaches what the role
   allows, inside its maker's scope where it is bound (P4), and its streams are nudged.
7. **`ClearBound` and `ClearScoped`** take the check of the judged row into their
   transaction (`keyOnlyOn` is the pattern); the audit names only what changed.
8. The apartment key `events` is reserved (`400 apartment_key_reserved`, Block 19);
   an apartment that has it already keeps it.

**Verification:**
- the users matrix extended by a second guest role, and by a guest that invites;
- setting the flag on a role that holds a capability outside the six (`400`),
  and on `owner` and `integration`; a role made with it;
- a flagged role with `guests`, and with a marked capability;
- the flag turned on and off with users of it signed in: scope, stream, push;
- off without the role's capabilities (`403`); the flag's `askRoutes` rows;
- the flag off and a capability outside the six on, in one request;
- a user promoted between the judgement and the clear: the clear is refused;
- `make ui-test`: `test_users.py` and the roles editor's.

### Block 14: Login names

1. `userName` becomes `^[a-z0-9][a-z0-9._@+'-]{0,253}$`, and `nameChars` in
   `oidc.go` changes with it, its cut at 60 and the suffix's at 64 (`identities.go`) too.
   The page's own pattern and length (`shared/username.tsx`) follow,
   and `log/address.ts`, which drops a name with `@` today.
   The page encodes `+` in the log's `user=` query already.
   The texts that say "at most 64 characters" (`users.nameBad`, `err.user_name_bad`,
   in six languages), the signs `oidc.go` trims from a name's ends, `docs/api-v1.md`,
   the OpenAPI file and `docs/store.md` change with it.
2. The setting `auth.user_names` = `any` | `email` | `email_mx`, `any` by default:
   - it is checked where a name is made: `POST /api/v1/users`, a rename,
     `massimo user add` and `user rename`, and an invitation's user;
   - it is never checked at sign-in;
   - its refusal has a code of its own, and the server marks a refused name in the
     user's record, since a holder of `users` may not read the settings;
   - an integration's users and the bootstrap `owner` are exempt.
3. `email_mx`:
   - an MX is accepted, else an A or AAAA;
   - a null MX or NXDOMAIN is `400`;
   - DNS not answering within 3 s is `503` with `Retry-After`;
   - a refused domain is logged at Info;
   - the resolver is an interface, so that tests use a fake one;
   - `docs/api-v1.md` says the server looks up the domain the caller gives.
4. Under `email` or `email_mx`, a user a provider creates is named by its verified e-mail.
   Where that name is taken, the creation is refused, not suffixed.
5. The users list marks a name whose form the setting would refuse.
6. The rule against a password that holds the name reads the part before the `@`.

**Verification:**
- names of 1, 64, 254 and 255 characters, with `+` and `'`, through `/users/{name}`
  and `user=`;
- the three levels with the fake resolver;
- the naming of a user a provider creates, a taken name among them;
- long names in the users list, a push and the log, at 390 pixels;
- `make app-emulator-test`.

### Block 15: Invitations by one-time code

**In four parts** ("Parallel teams"; one team builds 15a and 15b):
- **15a, the store:** the code's life; the invitation in one transaction
  (`addStayIn(tx)` out of `AddStay`, which opens its own today).
- **15b, the server:** the route, `life` on the two routes it joins, the links,
  the step's `invitation`.
- **15c, the maker's page:** the invitation card, the guests list.
- **15d, the guest's page:** `#invite`, the sign-in card, the step's text.
  It reads nothing of 15b but the step's `invitation`, so it is built beside it:
  its UI test answers the step itself, and runs against the server once 15b is in.

Before the teams start, this session commits the contract's schemas to the OpenAPI file
with `api.d.ts`: `Invitation` in `SecondPasswordStep`, and the request and the answer of
`/invitations`, without a path. No team edits them; 15b adds the path with its route.

**The contract,** which 15b answers, and 15c, 15d and Block 16 read:

`POST /api/v1/invitations` (capability `guests`, mode `maker`):
- an unscoped caller needs `apartments` besides, as on the stay routes
  (`stayCapability`); a scoped one is held to its own stays (`400 stay_outside_yours`);
- only a signed-in session may call it, whatever the user's state (`signedInOnly`):
  an API key used directly, a call through an integration and an open server get
  `403 2fa_reset_session`, a limited session `403 2fa_full_session`;
- the password is asked once for all of it (`askGive`, D58-A), after every refusal and
  before anything is written.

```json
{"name": "anna", "display_name": "Anna", "role": "guest", "life": 604800, "expires_at": null,
 "apartments": [{"key": "a1", "starts_local": "2027-01-24T15:00", "ends_local": "2027-01-27T11:00"}]}
```

`201` for a user made, else `200`:

```json
{"state": "made", "user": {}, "stays": [],
 "setup_code": "xxxxx-xxxxx", "setup_code_expires_at": "2027-01-31T15:00:00Z",
 "link": "https://app.massimo.metaworx.ch/add#v=1&n=…&ca=…&a=…&name=…&invite=<code>&user=anna",
 "link_bare": "…&invite=&user=anna",
 "direct": "https://heating.example.invalid/#invite=<code>&user=anna",
 "direct_bare": "https://heating.example.invalid/#invite=&user=anna",
 "direct_own_ca": false,
 "qr": "data:image/png;base64,…"}
```

What is sent:
- `role` absent is `guest`; a role without the guest flag is
  `400 invitation_role_not_guest`.
- `display_name`, `role` and `expires_at` are for a new user alone.
- `life` is in seconds, 3600 to 2592000; absent or null is 604800; any other value, `0`
  among them, is `400 code_life_bad` with `min` and `max` in seconds.
  Where the account ends sooner the code ends with it, under an hour too.
- `apartments` has at least one entry (`400`). An entry equal to a stay the user has
  (the same apartment and the same two dates) is that stay: answered, not refused,
  so the same invitation can be sent again.

What is answered:
- `state` is `made`, `renewed` or `existing`; `user` is the shape of `POST /users`,
  and `stays` are the entries' stays in the shape of the stay routes.
- `existing` has no `setup_code…`, and its links are the bare ones alone.
- `link` and `link_bare` are the app link (docs/api-v1.md, "The link") with two keys
  more, `invite` and `user`; `v` stays 1, so an older app adds the server and drops them.
  They are absent where the server has no CA (the app refuses a link without `ca`) or no
  `https` address. 15b tests this itself: `GET /app-link` answers a link without `ca`.
- `direct` and `direct_bare` have the app link's first address, never the request's
  host, and are absent without one.
- `direct_own_ca` is true where that address is neither the public URL nor a name of the
  public certificate: a browser warns there.
- `qr` is `link`'s, else `direct`'s, else absent; for `existing`, the bare one's.
  With neither, the card shows name and code alone.
- The name is percent-encoded, `+` as `%2B`.

What is refused, in this order, and nothing written:
1. `403 capability_required`, and the two session refusals above;
2. `400` for the body's form: `user_name_bad`, `code_life_bad`,
   `invitation_role_not_guest`, no apartment;
3. a user the caller may not manage, for a scoped maker one it did not make:
   `409 user_exists`, whatever that user is;
4. a user whose role carries no guest flag: `409 invitation_not_guest`;
5. `404 apartment_unknown` (an unscoped caller), `400 stay_outside_yours` (a scoped one),
   `400 stay_local_bad` with its field as `apartments[1].starts_local`,
   `409 stay_overlap` with the apartment's key beside `user`,
   `400 scope_chain_too_deep`, and the role refusals of `POST /users`.

The password step of the sign-in, from each of its three callers, gains
`"invitation": {"by": "Olga", "apartments": [{"key": "a1", "name": "…"}]}`,
where the user's role carries the guest flag and its maker still exists;
else the key is absent. `by` is the maker's display name, else its login name.
`apartments` are those of the user's current and coming stays (`StaysOf`, not the
scope, which is empty before a stay), each once, named as `me/stays` names them;
the list may be empty.

`POST …/second-factor/code` with `replaces_password` answers `link`, `link_bare`,
`direct`, `direct_bare`, `direct_own_ca` and `qr` too, for a user whose role carries the
guest flag, so that **New one-time code** shows a link and a QR code.

An invitation is a guest user made by the maker plus SecondFactor's one-time code with
`replaces_password` (D34-D); SecondFactor is on main.
There is no `invitations` table, no migration, no lookup route and no redeem route.
The sign-in is SecondFactor's: `POST /api/v1/login/code`, then a pending step that
ends with the guest choosing a password or keeping codes.

1. **The code's own life (D40-A):** `Life` in `SetupCodeUse`, zero meaning
   `SetupCodeLife` (7 days).
   - `makeSetupCode` sets `ExpiresAt = min(now + life, users.expires_at)`: cut at the
     account's end, never at a stay's end, and not at all where the account has none;
   - `POST /users` (`one_time_code`) and `POST …/second-factor/code` take an optional
     `life`, as the contract has it, at most 30 days (`SetupCodeMaxLife`);
     without `one_time_code` it is `400`;
   - a NOTE on AP SecondFactor says its rule for codes changed: one life per code.
2. **`POST /api/v1/invitations`,** as the contract has it; the maker's bound applies.
   `expires_at` is the account's end, empty by default. By the user's state:
   - **unknown name:** the guest is made, with a one-time code that replaces the
     password, with the given life, and the stays, in one transaction;
   - **made, never signed in** (no password, no provider, no factor, no first
     sign-in): a new code replaces the old one, cut at the stored end of the account,
     and the stays are added;
   - **existing** (a password, a provider, a factor, or a first sign-in): the stays
     only, no code, and the link without the code. An invitation never removes an
     existing user's password or ends its sessions.
     An API key alone makes no user "existing", since only a sign-in can make one.
     A disabled or ended user stays so: the answer's `user` says it, and the card warns;
   - **existing, and no guest** (its role does not carry the guest flag):
     `409 invitation_not_guest`. A stay would scope that user for good (D56-A),
     which a mistyped name must not do; the apartment's card adds one on purpose;
   - **a user the caller may not manage** (for a scoped maker, one it did not make):
     the taken-name refusal, as `POST /users` gives for a name in use, judged first.

   `stayMaker` reads the user from the path, so the bound of a user not made yet needs
   a form that takes the maker alone. The answer is the contract's, the code in it once.
   The state test is written here, with a table test of the five states.
3. **The first step's answer** (`passwordStep`) carries `invitation: {by, apartments}`
   as the contract has it, nothing else. Only the holder of the right code sees it.
   There is no lookup route; it would be an oracle, a second route that takes a code.
4. **Revoke:** of a never-used invitation, it is removing that user (which removes its
   stays too) or giving a new code; no route deletes a code alone. For an existing
   user it is ending its stays (Block 4).
   A code does not depend on its maker once made; the guest's rooms follow the maker
   through the bound (Block 9).
5. **Previews never redeem.** The fragment is never sent to a server; the page fills
   the form and submits nothing; a right code at step one spends nothing, since
   SecondFactor spends it only in the last step.
   A right code at step one counts one failure for the name and the address
   (`holdSecond`), which the sign-in's success clears; `docs/api-v1.md` says so, where
   it now says only that a wrong code counts.
6. **The page:**
   - **the invitation card** (it reuses `shared/setupcode.tsx`, `NewCode`): the link,
     the QR, Copy, `mailto:`, **Link without the code** (`#invite=&user=<name>`) with
     the code shown beside it and its own Copy, the life picker (1 day / 7 days /
     30 days, and "until the account ends" where an end is set) on the shared
     dropdown, the optional "account ends" field, one row of dates per apartment
     (date and time in the apartment's zone, defaults 15:00 and 11:00),
     a warning for a private address,
     and one where `direct_own_ca` is true: the app trusts it by the link, a browser
     warns. It reads a refusal's `code`: `wordNameError` (`shared/username.tsx`) words
     every `409` as a name in use;
   - **"Accept invitation":** the page reads `#invite=<code>&user=<name>` before its
     own address, as it reads `#oidc=`: the name is percent-encoded, read with
     `URLSearchParams`, and any other key is ignored. It opens the sign-in card on the
     one-time-code tab with name and code filled, never submits, and calls
     `history.replaceState(null, "", location.pathname + location.search)` at once.
     `#invite=&user=<name>` fills the name alone. After the right code the step shows
     who invited the guest and to which apartments.
     Where someone is signed in already, the page asks "Sign out and accept the
     invitation?" with that user's name; "no" leaves the session,
     and the code is dropped from memory;
   - **the guests list:** a one-time-code badge and its end; **New one-time code**
     (D39-A), which asks first and warns that it removes the password and ends the
     sessions, and never runs by itself; Revoke (remove the user) asks with a warning
     `Question` in the ⋯ menu;
   - **the sign-in card** says "Ask the person who invited you for a new code" where
     it said "Ask your administrator" (`login.codeText`, `login.codeNone`, `code.ask`).
     No request route.
7. `askRoutes`: a row for `POST /invitations`, and the `life` field on the two routes
   it joins; `docs/api-v1.md`'s table.
8. Audit lines. The code is never in the log or the audit.
9. **Documents:** `docs/api-v1.md` (the invitation, `life`, `invitation` in the first
   step, the lockout count), the OpenAPI file, `api.d.ts`, `docs/ui.md`, the user
   manual.

**Verification:**
- route tests:
  - the five states, each with its answer;
  - the life: 1 hour, 30 days, 0 and 31 days (`400`), the cut at `users.expires_at`,
    a code of 30 days that still works after 8;
  - the maker's bound, and a role it may not give;
  - the stays written with the guest, and rolled back with it;
- the previews:
  - a `GET` of `/` and of the link changes nothing;
  - the right code without the last step: code good, no password, no `last_login_at`,
    no session;
  - a step that timed out leaves the code good, and a second attempt works;
  - the right code counts one lockout failure and success clears it;
  - two scanners and the guest in parallel: one code, one session;
  - wrong, expired, none and an unknown name give one answer;
- `askRoutes` rows;
- `make ui-test`: both cards; with the link, the fields are filled, no request is made
  until the button, and the address is clean;
- `make app-emulator-test`.

### Block 16: The app host and joining from the app

**Built since v1.5 by AP ServerTrust and AP AppPages:**
the repository `metaworx/massimo-app-host`, its DNS, HTTPS and publishing;
its page `/add`, which reads the app link; `/privacy`; `assetlinks.json` with the
release's and the nightly's keys; the App Link filter with `autoVerify`;
adding a server by its node id and CA, with a confirmation of the page's own;
pasting a link; the reload at `scope_until`, which is the page's (the native app keeps
no state of a room).
`/add` takes the place of this block's `/join` and `/open`.

**What is left:**
1. **16a, the host page** (`packaging/app-host/`):
   - `/add` reads `invite` and `user`, shows "You are invited as <name>",
     and hands both on through its button, the `intent:` link (scheme `massimo`, the
     app's package named, so that no other app takes the code);
     the page makes no `massimo:` address without the package;
   - **Open in the browser:** a button to `<address>/#invite=…&user=…` at the link's
     first public address, for a guest without the app, on an iPhone among them;
     where the link has private addresses alone, it says that the server is reached
     at its place only, and offers the first;
   - `/privacy` says that a link may hold a name and a one-time code,
     which stay in the browser and the app.
2. **16b, the app** (`Link.kt`, `Bridge.kt`, `ServerStore.kt`, `ui/src/connect/`):
   - `readLink`, `takeLink` and `followLink` answer `invite` and `user`; the contract version is 14;
     `AppContractMin` stays;
   - the server's CA is proven as for any link, then the guest confirms
     **(D70: whether the password sheet is left out)**;
   - after the save the app opens the server at `#invite=…&user=…`,
     which `ServerStore.opening` allows, for a server it has already too;
   - the code is never stored and never logged.
3. **16c, a scoped user's token calls (D69):**
   the app lists, makes and revokes its keys under `/users/{own name}/tokens…`,
   which answers a scoped user `404`.
   It then cannot set up the sign-in by fingerprint. Turn off, Remove and Forget take
   the `404` of a revoke for "revoked already", so a key made before its user was scoped
   stays good while the app says it is gone; and a key noted as left is never revoked,
   since its list answers `404` too.
   Under D69-A the mode's check lets the three through for the own name before it asks
   for `guests`, with the twins' handlers; an integration's call,
   `PUT …/tokens/{id}` and `…/rekey` keep the `404`,
   and the route table's test names the exception.
   No release holds this: it comes with Block 10's modes.
4. **The key after a join:** a session that a one-time code opened is not marked.
   A guest whose role holds a marked capability unlocks first with the new code, or
   sets up a factor, before the app makes its key (`err.2fa_needed_for_key`); other
   guests make it at once. `docs/app.md` says so.
5. **16d,** last: a `tools/app-emulator` test that opens an invitation link,
   and docs/app.md, with its stale sentences on the host.

**D71** asks whether **Scan QR code** in the app (ZXing, a camera permission) is dropped.

**For the owner alone:** Play's app signing fingerprint in `assetlinks.json`,
and F-Droid's where it signs itself; the privacy text; publishing the page again once
it is on main; on a phone: a tapped link, one scanned by the camera, the page's button,
the sign-in by fingerprint.

**Verification:**
- `node` tests of `add.js`: the two keys shown, and handed on in the intent, which
  names the package;
- unit tests of `Link.kt` and `ServerStore.opening`; `test_connect.py` for the join;
- a scoped user's three token calls, and a key made before its user was scoped,
  revoked by an app of today;
- `make app-emulator-test` for the join.

### Block 17: Documents, roadmap and follow-ups

1. docs/design.md section 6: the Group, Membership and Share it foresaw, as built.
2. docs/roadmap.md:
   - the items this plan opened and closed;
   - item 4: the new tables join the export and import of design.md section 7 when it
     is written;
   - item 18: its order with Block 3;
   - the follow-up plan in `metaworx/massimo-homeassistant` (P3).
3. docs/homeassistant.md: a linked scoped user's calls are scoped,
   and an integration's user linked to a scoped user finds no Cube (D59-A).
4. D27-C: the roadmap's cleanup of the long files stands at the end of v0.22, once
   Apartments and HeatSource have landed; this plan does not split them.
5. **The upgrade note (D42-A):** guests that exist before Apartments see nothing after
   the upgrade until a maker puts them into an apartment.
   It is a `CHANGELOG.d/` bullet and a paragraph in `docs/api-v1.md`.
6. `docs/api-v1.md`: the stays and their routes, the range and the clock rule, `me`
   with `scope_until`, `has_stays` and `time_zone`, `me/stays`, `me/profile/…`.
7. **Follow-ups, for a later plan:**
   - D59-A's cost: a scoped user holding `configure` has no new-battery mark and no
     device settings or programme.
     A plan may add apartment twins of those routes, where they are wanted;
     a guest role never needs them (D60-B).
8. **A NOTE on AP HeatSource:**
   `units.read` and `units.control` join `store.GuestCapabilities` (D60-B),
   as Block 15 does for SecondFactor;
   its H8 seeds the built-in `guest` with `units.read`,
   which D60-B refuses until then.
9. **Open, for the owner's word (D50-D):**
   a hardware test of how the Cube treats two WTs in one room (dead ones parked
   in room 255 among them),
   and of whether a dead device moved to room 0 still blocks its old room.
   Nothing may claim the Cube's behaviour there until it has been tried;
   a roadmap item for it needs the owner's word.

**Verification:**
- `GUIDELINES/shared/tools/check` passes;
- the documents name no real identifiers.

### Block 18: Provider choice at the first sign-in (D37-C)

The password step of the one-time-code sign-in lists the providers (D37-C).
It is built after Blocks 15 and 16, so that the invitation does not wait for it; until
then the guest links a provider in My profile after the first sign-in (D37-A).
It touches SecondFactor's and Oidc's code, and carries its own documents and tests.
**In two parts:** 18a, the server (items 1 to 3, 5 and 7), after 15b;
18b, the page (items 4, 6, 8 and 9), after 15d and 18a.

**The contract:** the password step adds `providers`;
`POST /login/second` takes `{pending, provider, redirect}` → `{url, expires_at}`,
`{pending, resume: true}` → the password step again with `user`,
`{pending, confirm}` → `{account: {provider, provider_name, email, name}, step}`,
and `{pending, confirm, link: true}` → the session or the factor's set-up.
`valid()` counts exactly one answer and `fits()` ties it to its step: `provider`,
`resume` and `confirm` (with or without `link`) join both, for the password step alone.
`new_code` alone keeps the codes, so the default of `passPassword` must not take them.

1. **The step lists the providers:** `passwordStep` adds `providers: [{key, name}]`,
   the enabled ones, as `GET /login/providers` lists them.
2. **A start from a pending step:** `POST /login/second {pending, provider,
   redirect}` answers `{url}`, as `oidcStartFlow` does; `oidcStarted` gains `step`.
   The step's `expires` moves to now + 11 minutes once, when a provider is started,
   and the step stays held to the address. A cap of 5 starts per step ends a retry
   loop.
3. **The callback** of a started flow with a `step`:
   - does not look the user up and does not bind by e-mail;
   - checks the group rule as now, and refuses an identity that belongs to another
     user (`taken`, as `oidcLink` does);
   - holds the account (subject and details) under the step, in memory;
   - sends the page back with `#invite-back=<pending id>&confirm=<code>`, or
     `…&error=<reason>` (`taken`, `group`, `denied`, `failed`), with
     `Cache-Control: no-store`. The `confirm` code is a one-time handle of the held
     account, as the code of `#oidc-link-confirm=<code>` is of a pending link:
     `POST /login/second {pending, confirm}` answers the account to show (item 4),
     and the same with `link: true` ends the step (item 5).

   Nothing is stored and nothing counts against the address: a link is no sign-in.
4. **The page confirms** the account ("Link anna@example.com at Cloud?", name and
   e-mail) before anything is stored, as My profile does. One more click.
5. **The end, in one transaction:** `CodeSignIn` gains `Identity *IdentityLink`;
   `FinishCodeSignIn` accepts it as a third end beside `Password` and `KeepCodes` and,
   in the same transaction, spends the code, links the identity (`LinkIdentity`, which
   returns `ErrIdentityTaken`) and makes the session. A failure writes nothing.
6. **The resume:** the step's id comes back in the fragment (`#invite-back=…`), is
   read once and removed; nothing is kept in the browser.
   The page reads the step again by `{pending, resume: true}`, after an error too,
   since the redirect left it neither the name nor the step. A step that is gone says
   "start again with your code"; the code was not spent.
7. **A guest with a marked capability** is led on to the factor setup step after the
   provider, as `passPassword` leads a user who needs a factor; an unmarked guest gets
   its session. A guest that signs in through a provider only, and needs a factor,
   shows the red icon in Users, as intended.
8. **The page:** the password step gets a row **Sign in with <provider>** per
   provider beside **Use one-time codes instead**. On a failed return the step comes
   back with the reason's text and **Retry**, the other providers, **Choose a
   password** and **New code**. The texts are in all six languages.
9. **The app:** how it returns from a provider (its `#oidc=` handling) is read first;
   it must hand `#invite-back` on too.
10. **Documents:** `docs/api-v1.md`, the OpenAPI file, `docs/ui.md` (the sign-in card),
    the user manual, and a `CHANGELOG.d/0.22/Added/` fragment.

**Verification:**
- route tests for each branch: a provider started, the callback with each reason, the
  cap of 5, the expiry moved once, a step that is gone with its code unspent;
- the end: code spent, identity linked and session made together; a failure (taken)
  writes nothing and leaves the code good;
- a marked guest is led to the factor setup;
- `make ui-test`: the retry loop, and the confirmation;
- `make app-emulator-test` for the return.

### Block 19: The pages of v0.21 for a scoped user

The roadmap gives v0.22 "the pages of v0.21 for a user limited to an apartment".
Their code does not exist yet; each part starts when `feat/0.21` holds what it stands on
and is merged here.

1. **The merge that brings `0400_log_setpoints`:**
   - 0300 to 0305 become 0500 to 0505; main's rule for blocks allows it by then;
   - 0400 adds `log.room_id` and its index, which our 0300 adds as well:
     git reports nothing, and the store would not start.
     Ours loses both, its down part too, and keeps `log.device_id`;
     where both sides set a row's room, ours stays; `set_by` comes from 0400;
   - `min_reader` 305 of 0305 becomes 505 (D57-A), with its tests, `docs/store.md`
     and the texts that name the numbers;
   - `packaging/line` stays 0.22.
2. **The setpoint history** (AP SetpointHistory, Blocks 5 to 7):
   `room=` and `setpoints=` of `GET /api/v1/log` hold inside a guest's stay windows
   and for its own account's lines; the apartment's stream names the reader itself
   and the users it made, as the log does (D64-A), and nobody else.
3. **The home page** (AP HomePage, Block 9):
   a card per apartment, and one stream of all of a user's apartments.
   The key `events` is reserved for an apartment from now on (Block 13's commit),
   so that a route `/api/v1/apartments/events` hides none.
4. **Programmes and settings of all rooms** (AP HouseSettings, Block 9):
   apartment twins for a scoped resident with `configure`, never for a guest (D60-B).

**Open until their code is here,** each with this plan's recommendation:
- whether a scoped resident sets its devices' own values (offset, display) in these
  pages, which D59-A left out: yes;
- who may stop, retry or undo a run of the whole house that touches a resident's rooms:
  the house alone; the resident sees its rooms' progress;
- a guest's key lock during such a run: refused, with a text that names no run.

**Verification:** with each part, as its plan says; the store of a released
v0.21 migrates; `TestScopedLog…` with the new filters.

## Proposed commit message

For this revision, when it is committed:

```
chore(aps): Apartments v1.6, the open blocks in parallel teams

Takes in the owner's decisions D62 to D68, the move to v0.22 and the build in parallel teams (AP Apartments v1.6). Blocks 10 to 12 are marked done, and the open blocks are corrected after four surveys of the code and a review.

Key changes:
- D62 to D68 and the gap decisions of Blocks 10 to 12 recorded; the app link is a scoped user's too (D67-C)
- Blocks 13 to 16 and 18 corrected, with the contract of the invitation, its links and the sign-in's steps; Block 16 without what AP ServerTrust built
- Block 19: the pages of v0.21 for a scoped user, with the renumbering of the migrations
- Parallel teams: order, shared files, limits on the owner's computer
- Open: D69 (an app's token calls), D70 (an invitation without a password in the app), D71 (scanning in the app)

File-revision-v1: GUIDELINES/wip/2026-12-02_20-16_AP_Apartments_apartments_scopes_guests.md::v1.6::2026-12-25::TL;DR, Discussion, Analysis, Implementation Plan, Proposed commit message, Change History::D62-D68; Blocks 10-12 done; Blocks 13-16 and 18 corrected; Block 19 and the teams added
Assisted-by: claude-code:claude-sonnet-5-6
Assisted-by: claude-code:claude-opus-5-6
```

Each block then commits as one functional change, with its message at its own commit gate.

## Change History

- v1.0 (2026-12-02): first revision, from the owner's evaluation of 2026-11-28 to
  2026-12-02 and its decisions.
- v1.1 (2026-12-02): the review of v1.0 taken in, with the owner's answers Q1 to Q5:
  - scope `nil` only where nothing applies, and an empty set granting no room;
  - route scope modes, refusing by default;
  - the scope and the capability drop applied where the principal is built and kept
    where it is rebuilt;
  - restore scopes for every new table, and memberships held by uuid;
  - revival through `merged_into`, with the log unchanged;
  - `key_tenant`;
  - room and life set when the event is emitted;
  - stream tickets by target, and a room filter in `sees`;
  - the log window and settle filtered, and Cube fields left out;
  - the membership guard until Block 12;
  - `apartments` in the capability lists, owners never scoped;
  - `bound_by_maker` (P4) and the copy of the maker's last scope (Q1);
  - proxy switches and their alert (Q2, P5);
  - guest roles that may hold `guests` (Q3);
  - invitation codes posted in the body;
  - `nameChars`;
  - `no-store`, and `404` parity;
  - Blocks 2 and 8 split, giving 17 blocks;
  - the documents moved into each block.
- v1.2 (2026-12-03): the owner's answers to the questions of the NOTE on Block 2
  (not folded: it, and the NOTE on Block 1, record a run):
  - D24 (the orchestrator's D4, as the owner corrected the NOTE's "no"): a replacement
    ends the predecessor's life; an active predecessor is moved out of its room to
    room 0 or removed from the Cube first, as a radio write with a preview; the new
    device takes its name and room; a re-paired original starts a new life; a
    returning replaced device starts a new life with the alert `device_returned`;
    a hidden predecessor is replaced without asking;
  - D25 (the orchestrator's D5): name, labels and room an offer, name and room applied
    by the confirmed run;
  - D26 (the orchestrator's D6): the restore leaves mode and setpoint;
  - R10: the restore's source hidden without `backup`; R11: `replaces` across Cubes
    refused with its own code; R15: the `device_replaces` row;
  - Block 2a added: those decisions, and S1, S4, S5 and S6 of Block 2;
  - Block 3 gains the replacement's question, the return alert and S2;
    Block 12 gains R4 and S3;
  - Blocks 1 and 2 marked done, named by their commits' summaries; "What Blocks 1 and 2 built"
    added to the Analysis.
- v1.3 (2026-12-10): the NOTEs folded in
  ("NOTE Apartments v1.1: how block 1 went",
  "NOTE Apartments v1.1: units in the scoped set",
  "NOTE Apartments v1.1: how block 2 went"), and Block 2a done:
  - the NOTEs' findings that still bind went into the Analysis ("What Blocks 1 and 2
    built"), D4-A, the Design summary, Blocks 9 and 10; the rest is left to git;
  - Block 2a is a part of Block 2 (a level-4 heading, its label kept), so that the
    plan check reads the blocks 1 to 17; marked done with its two commits and T5;
  - the branch's migrations are `0300_devices` and `0301_devices_replaced`, and a new
    migration takes the next free number in the `03xx` block;
  - "Decisions of 2026-12-09 and 2026-12-10": D27-C, D28 to D30, Apartments in v0.20,
    the order for T5, where the revisions are committed;
  - Block 17 keeps D27-C's cleanup for the end of v0.20;
  - the proposed commit message's trailer reads claude-code.

- v1.4 (2026-12-14): the owner's decisions D32 to D46, from four evaluations of
  2026-12-11 to 2026-12-14 (no NOTE to fold: v1.3 had none and there are none now):
  - D32 to D35: Block 3 rewritten for main's floating questions, ⋯ menus, shared
    repair parts and greyed controls; the replacement a warning question; the
    invitation rides on SecondFactor's one-time code (D34-D); this single revision;
  - D36: makers give codes to, and reset, the users they made (Block 9);
  - D37 to D40: Block 18 added for the provider choice (Blocks 16 and 17 keep their
    numbers); the link `#invite=<code>&user=<name>`, **New one-time code**, an
    individual code life with a NOTE on SecondFactor;
  - D41 to D44: dates on `apartment_users` in Block 4's migration, one row per stay
    with its own routes, instants in UTC; the scope applies where any row exists,
    contains the stays that hold now, and "scoped" means not `nil`; guests always
    scoped, `roles.guest` moved into Block 9's migration; the Q1 copy only by
    writes; the log window by stays; the stream's timer, the page's reload;
  - D45 and D46: `me` with `scope_until`, `has_stays` and `time_zone`, `me/stays`,
    and `/me/profile/…` under Block 10's `self` mode; the page and the app use them;
  - Block 15 rewritten: no `invitations` table, no lookup and no redeem route, the
    four states of a user, previews that never redeem;
  - Blocks 4, 7, 9 to 13 and 16 to 17 changed as above; an index on
    `apartment_users(user_uuid)`;
  - migrations: 0300 and 0301 rise to min_reader 202 at the next merge of main; the
    next free number is `0302`;
  - the Design summary and the Discussion rewritten to match; the title and TL;DR
    read v1.4.

- v1.5 (2026-12-18): the owner's decisions D47 to D60 and the NOTE folded
  ("NOTE Apartments v1.4: block 10 route table review"):
  - D47 to D60 recorded, with the gap decisions of Blocks 3 to 9;
    D44-A replaced for stays by D51-E; rows a later decision changed are marked
    as first taken; "What Blocks 3 to 9 built" added to the Analysis;
  - Blocks 1 to 9 marked done, each with a Done paragraph; corrections:
    migration 0305, stays as local times, no `units.*` before AP HeatSource,
    the Q1 copy also by `ClearScoped` and `ClearBound` (D56-A) with a last row
    deleted copying only for a maker without the flag, `name` in `me`,
    the guest's notice and My stays, Block 5's item 6 in Block 6;
  - Block 10 rewritten from the NOTE under D59-A, in parts 10a to 10e;
  - Blocks 11, 12, 13, 16 and 17 changed; the title and TL;DR read v1.5.

- v1.6 (2026-12-25): the owner's decisions D62 to D68, the release plan and the build
  in parallel teams (no NOTE to fold):
  - D62 to D68 recorded, D61 withdrawn, with the gap decisions of Blocks 10 to 12;
    "What Blocks 10 to 12 built" added to the Analysis; those blocks marked done;
  - v0.22 in place of v0.20 (D47-A's line, Block 17's cleanup);
  - `/app-link` and `/me/handover` are `self` (D67-C), where Block 10 had them closed;
  - Blocks 13 to 16 and 18 corrected after four surveys: the flag's writes and who may
    turn it off, `me`'s guest roles, the clears held to the judged row, the places a
    long name breaks, the invitation's contract and its refusal of a user that is no
    guest, `/add` in place of `/join` and `/open`, the app's join;
  - Block 19 added for the pages of v0.21, with the migrations' move to `05xx`;
  - "Parallel teams" added; the verification after every block is a section of its own;
  - D69 to D71 open; the title and TL;DR read v1.6.
