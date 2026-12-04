# AP FailedSignIns v1.0: Failed sign-ins settled by hand

## TL;DR

A failed sign-in stays open until someone allowed settles it,
a person is told about the failed sign-ins on their own name,
and ☰ shows its sign and count in one badge.

- `login_failed` → no longer settled by the same name's next sign-in;
  a person's **Settle** only (D1-C)
- who → `users` any name; `guests` a guest's; the person their own (D1-C)
- older failed sign-ins → open again (D4-A)
- `GET /api/v1/me` → `failed_sign_ins` (D5-B)
- page → a notice at the top: each attempt with time and address,
  **That was me**, **Hide**, change password (D7-A)
- **Hide** → this person's page only; their preference,
  else the browser (D8-A)
- ☰ → the blinking sign, then "2/6", in one badge (D3-A)

The room-list text for a master at 000000 is a fix of its own
onto `maint/0.17`, outside this plan (D6-A).

### Blocks

1. Rights: failed sign-ins settled by hand, by whom, and in the me answer
2. Notice: the page tells the person
3. Badge: ☰'s sign and count in one badge

## Discussion

### What the owner reported

On 2026-11-30 the owner showed the local server's two failed sign-ins
of a name that is no user, which nothing ever settles,
and said: "if someone attempts to login as myself, and I don't know about.
then I login (using the correct password, of course) the other attempts are cleared.
So I will never notice that someone tried to login as myself.
that is a stupid rule to clear such a security relevant warning!"
On ☰ the owner asked for the numbers "in the existing batch straight after the blinking sign".

### The decisions

Their numbers are the chat's, which this plan takes over.

- **D1-C.**
  A failed sign-in is settled by a person's Settle only:
  a holder of `users` any name's,
  a holder of `guests` a guest's,
  and each person their own, after the page has told them about it.
- **D3-A.**
  ☰ shows one badge in the sign's corner:
  the blinking sign followed by the count;
  the count's own pill at the top corner goes,
  and the Log entry in the menu keeps its count after its label.
- **D4-A.**
  The failed sign-ins a sign-in had settled open again after the update,
  since the alerts are worked out from the log at every read.
- **D5-B.**
  The person is told in this plan:
  `GET /api/v1/me` carries their open failed sign-ins.
- **D6-A.**
  A room-list master at address 000000 gets words of its own,
  "{room}: the room list names no master for it.",
  as a fix onto `maint/0.17` outside this plan.
- **D7-A.**
  A notice at the top of the page, after sign-in and at every load
  while any is open: each attempt with its time and address,
  a Settle ("That was me") and the way to change the password.
- **D8-A.**
  The notice has a **Hide** too (the owner's question):
  it takes the attempts shown off this person's page only,
  they stay open for the admins,
  and a newer one brings the notice back with the new ones alone.
  It is kept as the log's marks are:
  the person's preference with `preferences`, else the browser's own storage.

### The plan's own choices

Made in writing this plan under `PLAN++`;
the completion gate names them for the owner to turn.

- **D9-A.**
  Whoever may settle a failed sign-in sees it among the alerts too,
  also without `audit`:
  a holder of `users` every one, a holder of `guests` a guest's.
  A person's own are in the me answer and the notice alone,
  not in their alerts or ☰'s count.
- **D10-A.**
  The `settled` line of a failed sign-in is an audit line, as its alert is,
  and the alerts read the settled lines whatever the reader may see,
  so that a settle holds for everyone.
- **D11-A.**
  A person's own are those after their account was made,
  so that a name taken again inherits no removed user's attempts.
- **D12-A.**
  **That was me** is each attempt's own;
  **Hide** hides all those shown.

### What stays as it is

- A lockout ends by itself, and every other kind's settling rule.
- Which lines of the log a role sees (`GET /api/v1/log`):
  the sign-in lines stay audit lines.
- The settle route's capability, `read` (AP OpenAlerts, D14-A).

## Analysis

### Today

`settleRules` (`internal/server/logalerts.go`) settles `login_failed`
by a later `login` of the same name (`sameUser`),
so a name that is no user never settles
and a person's own sign-in clears the attempts of whoever tried their name.
`logSignIn` (`systemlog.go`) writes `login` and `login_failed` as audit lines
with the name typed (lower-cased for the password and OPAQUE sign-ins;
OpenID Connect writes the user's name, or the provider's e-mail or subject
where it found none) and the address.
The alerts hold audit lines for a holder of `audit` only,
and `POST /api/v1/log/alerts/{id}/settle` settles only an alert
whose rule has no counterpart (`bySettle`) or `hand`.
Who may manage a user is `accessOf` (`users_api.go`):
`users` every one, `guests` the guests it reaches (`guestOf`).

### The rights

`login_failed` takes no counterpart, so `bySettle` holds.
A failed sign-in is settled by the principal who may settle it:
`users`; else `guests` where the name is a user that `guestOf` reaches;
else the person, a regular user signed in and not through an integration,
whose name (`store.NormalName`) the line has and whose account is older than the line.
The alerts carry `settle` for the reader who may settle it.
The settle route looks among the reader's alerts and then among their own failed sign-ins;
a failed sign-in the reader sees but may not settle answers 403 with a code of its own,
any other id 404, as today.

### The notice

The me answer carries `failed_sign_ins`, newest first,
each with its id, time and address.
The page draws a part at the top, under the header,
while the answer holds attempts newer than what the person hid.
**That was me** settles the line through the route,
takes it off the notice and loads the alerts again;
a refusal is said on the message line.
**Hide** stores the newest id shown, under the preference `signins.hidden`
as `{"all": <id>}` with `preferences`,
else in the browser's storage for that user's name.

### ☰

The summary's `.menu-mark` draws the sign at the bottom corner
and the count as a pill of its own at the top corner (`ui/src/chrome/Menu.tsx`).
Both go into one badge at the bottom corner: the sign, then the count.
Without a count (unsaved settings alone) the badge is the sign's, as today.

## Implementation Plan

The three blocks go onto one branch, `claude/failed-sign-ins` from `origin/main`,
and one pull request onto `main`, which the owner merges;
its title and body in commit form (`merge(FailedSignIns/Blocks-1-3): …`).
The plan's own commit goes onto `main` first, no pull request
(0.18; `maint/0.17` takes none of it).
Deviations go into one NOTE for the run (AGENTS.md §5.4).
Since the owner's word of 2026-11-28 no tests run on this host:
CI runs them; here `make ui`, `gofmt -l .`, `go vet` for linux,
windows and darwin, `make ui-check`, `go run ./tools/apitypes -check`,
`GUIDELINES/shared/tools/check` and `commit-msg.sh`.
Every test is written for the fake Cube or the store,
placeholders only (`KEQ0000000`, `0a0101`).

### Block 1: Rights

- **Goal:**
  a failed sign-in is settled by hand by whoever may settle it (D1-C, D4-A,
  D9-A, D10-A, D11-A), and the me answer names a person's own (D5-B).
- **Changes:**
  1. `internal/server/logalerts.go`:
     `login_failed` without a counterpart; `sameUser` goes;
     who may settle a failed sign-in;
     the alerts list failed sign-ins for whoever may settle them as well as for `audit`;
     `settle` per reader; the settled lines read whatever the reader may see;
     the header comments.
  2. The settle route:
     among the reader's alerts, then their own failed sign-ins;
     403 with a code declared beside the log's in `errcodes_cubes.go`
     for a failed sign-in seen but not theirs to settle;
     the `settled` line of a failed sign-in an audit line.
  3. `GET /api/v1/me`, and the answer a sign-in gives:
     `failed_sign_ins` (`{id, time, remote}`, newest first),
     only for a regular user signed in, not through an integration.
- **Tests** (`internal/server`):
  `TestFailedSignInStays` (a sign-in of the same name settles nothing);
  `TestSettleFailedSignIn` (a holder of `users` settles an unknown name's and a user's;
  `guests` a guest's, refused for another's;
  the person their own, without `audit`; the 403 and the 404; the settled line audit);
  `TestMeFailedSignIns` (own only, since the account, gone once settled,
  none through an integration or on an open server);
  the existing tests of the old rule changed.
- **Documents:**
  `docs/api-v1.md` (the settling table, the settle route, "Error codes",
  `GET /api/v1/me`), the OpenAPI file, `ui/src/api.d.ts` regenerated,
  `docs/ui.md` "Log" (a failed sign-in until someone settles it);
  `err.<code>` in the six `ui/i18n` tables.
- **CHANGELOG:** `CHANGELOG.d/Security/claude-failed-sign-ins.md`:
  "A failed sign-in stays open until someone settles it by hand:
  a user admin, a guest manager for a guest, or the person named;
  a sign-in no longer clears it."
- **Commit:**
  `fix(security:log-alerts): A failed sign-in stays open until it is settled by hand`
- **Verification:** the list above, each by its exit code.

### Block 2: Notice

- **Goal:**
  the page tells a person about the failed sign-ins on their name (D7-A, D8-A, D12-A).
- **Changes:**
  1. A slot at the top of `<main>` in `index.html`;
     a part `ui/src/signin/FailedSignIns.tsx`:
     the title, each attempt as time and address with **That was me**,
     one **Hide**, and a link to My profile to change the password;
     the newest five listed, the older counted.
  2. Hide: the preference `signins.hidden` with `preferences`,
     else the browser's storage (D8-A).
  3. The texts in all six tables, FR/IT/NL/PL machine-translated; the styles.
- **Tests:** `tools/ui-test/test_failed_sign_ins.py`:
  the notice lists a person's attempts with their address;
  **That was me** settles one;
  **Hide** hides those shown and a newer one shows alone;
  no notice without any; the link opens My profile.
- **Documents:** `docs/ui.md` (a section for the notice, and "How the page is built"),
  `docs/ui-testing.md` where a helper is added.
- **CHANGELOG:** `CHANGELOG.d/Added/claude-failed-sign-ins-notice.md`:
  "The page tells a person about failed sign-ins on their name,
  to confirm, hide or answer with a new password."
- **Commit:** `feat(ui): The page tells a person about failed sign-ins on their name`
- **Verification:** the list above.

### Block 3: Badge

- **Goal:** ☰'s sign and count are one badge (D3-A).
- **Changes:**
  1. `ui/src/chrome/Menu.tsx` and `style.css`:
     one badge at ☰'s bottom corner, the blinking sign followed by the count;
     no pill at the top corner; the Log entry as it is.
- **Tests:** `test_log_alerts.py` follows the new elements;
  a case that the sign and the count share one badge, the sign first.
- **Documents:** `docs/ui.md` (☰'s mark and count).
- **CHANGELOG:** `CHANGELOG.d/Changed/claude-menu-badge.md`:
  "☰ shows its sign and the count of the log's alerts in one badge."
- **Commit:** `feat(ui): ☰ shows its sign and count in one badge`
- **Verification:** the list above.

## Proposed commit message

The plan's own, onto `main`:
`chore(aps): +FailedSignIns v1.0`, its trailer
`File-revision-v1: GUIDELINES/wip/2026-12-04_17-38_AP_FailedSignIns_failed_sign_ins_settled_by_hand.md::v1.0::2026-12-04::All::first revision`.

Blocks 1 to 3: as their **Commit** lines,
each with a summary paragraph and its Key changes.

## Change History

- v1.0 (2026-12-04): first revision, from the owner's reports of 2026-11-30
  and their answers (D1-C, D3-A, D4-A, D5-B, D6-A, D7-A, D8-A), then
  `PLAN++ push`; D9-A to D12-A the plan's own choices.
