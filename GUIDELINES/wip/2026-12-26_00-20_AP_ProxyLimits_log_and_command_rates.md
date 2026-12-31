# AP ProxyLimits v1.7: Log and command rates

## TL;DR

The LAN proxy takes anything from anyone on the LAN at any rate;
repeated log rows get counted instead of written one each,
and each client address gets a limit on what it may ask.

- equal proxy lines → first at once, the rest "{N} more events like #{id}"
- differing lines → capped per Cube and kind
- `s:`/`r:` → discarded from 80 % duty (now 95 %), and above 30 a minute
- other commands, `l:`, `c:`, greeting → delayed, never refused
- connections per address → 8
- `a:` from a client → refused, unless a window is open (`factory.reset`)
- log limit: fix, `maint/0.17`, merged up; command limits: `main`, 0.21

### Blocks

1. The log counts a proxy's repeated lines (`maint/0.17`)
2. Command, read and connection limits (`main`)
3. `a:` is refused outside a window; factory reset on Maintenance (`main`)

## Discussion

### Decided by the owner (2026-12-25/26)

- **The log**
  (AP AlertsStored's D10, taken as D10-D there):
  a rate limit that counts instead of ignoring rows.
  The first row at once; equal ones within a window in one row,
  worded "{N} more events like #{id}" or so;
  differing ones capped per Cube and kind, the rest in one such row.
- **Commands:**
  limits per client address,
  different for radio commands (tied to the remaining budget),
  for writes and the rest, and for reading the device list and configurations;
  a maximum of connections per address.
- **D8-A, `a:`:**
  the proxy refuses a client's `a:` and logs a warning;
  an owner can allow it for a time window of so many seconds,
  as pairing mode is opened.
  Rejected: B, pass and warn; C, leave it as it is.
- **D9-C:**
  a capability of its own for the factory reset from Massimo,
  held by the owner alone by default.
  Massimo has no factory reset of the Cube today
  (its "reset" repair is `r:`, the error flag),
  so the window is its first use and a later one takes the same.
  Rejected: A, the owner role only; B, `repair`.
- **D10-A:**
  the window closes with the first `a:` the Cube accepts.
- **D11-A:**
  API, and a button with a countdown in the Cube's settings, expert view.
- **D12-A:**
  refusal and window together, on `main`.
- **D13-A:**
  no integration may hold `factory.reset`.
  Rejected: B, grantable to an integration.
- **A factory reset on the Maintenance page:**
  Massimo sends `a:` itself.
- **D14-A (2026-12-28), Massimo's own radio commands are paced:**
  the server's and `massimo restore`'s go 30 at once,
  then one each two seconds,
  so that a proxy in front of the Cube does not discard them;
  with a real Cube too.
  Rejected: B, send again after a discard only where a proxy sits between.

### Open decisions

- **D1.
  Window and cap of the log.**
  - **A (recommended).**
    5 minutes, 10 differing rows:
    one flooding program writes 2 rows in 5 minutes,
    and the worst case is about 18 rows a minute for a Cube;
    the count is up to 5 minutes late.
  - B. 1 minute, 10: the count comes sooner, up to 90 rows a minute.
  - C. 1 hour, 10: fewest rows; the count is up to an hour late.
- **D2.
  How the user finds `#{id}`.**
  The log shows no ids today.
  - **A (recommended).**
    Expert view shows each line's id, as it shows the radio address:
    one small change.
  - B.
    "#{id}" in the count line scrolls to that line where it is loaded:
    easier to follow, more UI code.
  - C.
    The id stands in the text only.
- **D3.
  A person settles the first row of a count.**
  Concerns `proxy_discarded` and `proxy_delete_refused`.
  - **A (recommended).**
    The count row is an alert of its own, settled on its own: no code,
    and its events may be later ones.
  - B.
    Settling a row settles its count rows: one click less,
    and it settles events the person may not have seen.
- **D4.
  Radio commands (`s:`, `r:`).**
  - **A (recommended).**
    Discarded from 80 % duty, 30 a minute.
  - B. 80 %, 10 a minute: cuts a room's week programme (up to 14 lines).
  - C. 90 %, 30: leaves the server only 2 to 4 commands.
- **D5.
  Delayed lines.**
  - **A (recommended).**
    Writes and the rest: 20 at once, then 1 a second.
    Reads: 60 at once, then 2 a second.
    One client that waits for each reply waits 1 s at most for a line,
    5 s for a greeting.
  - B.
    Writes 10 at once, then one in 3 s; reads 1 a second: tighter,
    and closer to the clients' timeouts.
- **D6.
  Connections per address and Cube.**
  - **A (recommended).**
    8: several programs behind one address (a container host, a NAT) still fit.
  - B. 4: tighter.
    C. 16: looser.
- **D7.
  Settings or fixed values.**
  - **A (recommended).**
    Fixed: no one has asked to tune them, and each setting is API, UI,
    six languages and tests.
  - B.
    Settings, with these values as defaults.
- **D15.
  Massimo's own factory reset in the maintenance mode.**
  The mode lets in a session the maintenance key opened
  and the settings file's key from the box.
  - **A (taken, the owner, 2026-12-31).**
    Kept for them: the mode shuts LAN clients and other users out,
    not the person at work in it.
  - B.
    Blocked too: no factory reset while the mode is on.

## Analysis

### The log

- Every proxy line goes `Proxy.note` → `runtime.proxyEvent`
  (`server/proxylog.go`) → `emit`: the store, the stream, the server's own log.
  Nothing limits it.
- The fault is on `maint/0.17` to `maint/0.20`, `main`,
  `feat/apartments`, `feat/heatsource` and `feat/mail` (all read).
- Neither the proxy nor the server knows the log's id of a line:
  the store's writer assigns it later.
  So **the server counts** (in `server`, per Cube, which covers
  all three outputs) and **the writer hands the id back**:
  a line carries a reference the writer fills at its insert,
  and the count line a reference the writer reads.
  A first row that was dropped leaves "{N} more events" with no id.
- Order matters to the alert list, where a line settles older ones.
  So a pending count is written before any line of the same Cube
  whose kind settles it or that it settles.
- Not covered by Block 1: the command rows and step lines of passed-on commands.
  Block 2 limits their rate, on `main` only.

### The commands

What the two clients we know send:

| Client | `l:` | Commands |
|---|---|---|
| Original software 1.4.6 | one every 10 s (measured) | by hand; a room's week programme is `z:` and up to 14 `s:`; `r:` before them per flagged device |
| Massimo's Cube client | one every 10 s | from its queue, one at a time, each waiting up to 10 s for the reply |

- A radio command costs about 1.25 to 3 % duty cycle: 80 % is about
  27 to 64 commands an hour, and 80 to 95 % leaves the server 5 to 12.
- `z:`, `t:` and `n:` use the radio too but have no "discarded" answer:
  they are delayed only.
- The protocol has no refusal for `l:`, `c:` or a write,
  and the original software reads replies in order:
  a delay keeps that order, an invented answer might not.
  A delay is the proxy not reading the next line: nothing piles up.
- `c:` for an unknown address goes to the Cube: the read limit covers it.
- **Reboot:**
  a proxy client cannot reboot the Cube.
  The proxy answers only the UDP identify request;
  `R` is left unanswered and not passed on,
  and no TCP line for a reboot is known.
  A LAN host can still send `R` to the Cube itself.
- Limits are per address: a client with many addresses is not held back.

**Seen on 2026-12-31** (the original software, a test proxy that discarded
from the fourth radio command on, before a real Cube's proxy):
on a discard at a low duty cycle, at a week programme's first part
or in mid-programme, it sends no further part, reports that the configuration
was not transferred, does not send again by itself and stays usable.
The parts sent before the discard reached the Cube.

**Unverified** (needs the original software, or hardware):

- its reply timeout, and so how long a delay it bears;
- how many lines it sends at connect and in a restore-sized action;
- what a passed-on `a:` does in the Cube.

## Implementation Plan

### Block 1: The log counts

- [ ] Branch from `maint/0.17`, pull request into it, then merged up.
- **Server:**
  in front of `emit` for proxy lines.
  - Equal: same Cube, kind, reason (the error),
    details and client address without port.
  - The first is written at once; equal ones within D1's window are counted,
    then written as one line of the same kind and level, with `more`,
    `like` and the address.
  - Beyond the cap of differing lines per Cube and kind in a window,
    all are counted in one line, `like` the kind's first of the window.
    The counters are bounded by that cap.
  - Written early: before a line that settles or is settled by it,
    at the server's stop, at a Cube's removal.
- **Store:**
  the two references of the writer (Analysis).
- **UI and log text:**
  "{N} more events like #{id}" for each proxy kind, in the six languages; D2.
- **Tests:**
  a flood writes the first and one count with its id; another port counts,
  another address or detail does not; the cap;
  the order with `connected` for `proxy_refused` (the alert list ends settled);
  stop writes pending counts; a UI test of the line in the four cases.
- **Docs:**
  `docs/proxy.md`, `docs/api-v1.md` (`more`, `like`), the OpenAPI file.
- **CHANGELOG:**
  `CHANGELOG.d/0.17/Fixed/`:
  a LAN client's repeated lines are counted instead of filling the log.
- **Verification:**
  `go test ./...`, `make race`, the touched UI test.

### Merge up of Block 1

- From `maint/0.18` on, a restore of history moves the log's ids
  (`store/restore.go`): it moves `like` with them, with a test there.
- On `main`, AP AlertsStored settles rows as they are written
  (`log.settled_by_id`):
  - a count row is a row of its kind: it is settled by later lines,
    settles older ones and ages out as they do (its D9-A);
    no new rule, no column, no change of its rules version;
  - a person's settle names one row (D3);
  - whichever merges second puts the writer's references into `insertEvents`,
    and the equivalence test includes count rows.

### Block 2: The limits

- [ ] Branch from `main` once Block 1 is merged up.
- **Proxy** (`internal/proxy/`), per Cube and client address:

  | Lines | Limit (D4, D5, D6) | Over it |
  |---|---|---|
  | `s:`, `r:` | duty below 80 %; 30 a minute | `S:<duty>,1,<slots>`, not sent |
  | every other command | 20 at once, then 1 a second | delayed |
  | `l:`, `c:`; a greeting counts 10 | 60 at once, then 2 a second | delayed |
  | `q:` | none | |
  | connections | 8 | closed without greeting |

  - "At once, then": a bucket that refills at that rate;
    60 covers a `c:` for every device of a full Cube.
  - The proxy's 80 % is its own; the queue stays at 95 %.
  - A discard for the rate and a refused connection are logged
    (`proxy_discarded`, `proxy_refused`) with their reason, counted by Block 1.
  - Massimo's own radio lines are paced at the same rate (D14-A);
    a server's LAN clients' lines are counted and not held back.
- **Tests** (the fake Cube, an injected clock):
  each limit at and past its number; the order of replies under delay;
  a second address unaffected; the server's own command sent at 85 % duty;
  an ended connection ends its delay.
- **Docs:**
  `docs/proxy.md` ("Budget", a section "Limits"),
  and that `massimo restore` through the proxy now stops at 80 %.
- **UI:**
  the two new reasons' texts, in the six languages.
- **CHANGELOG:**
  `CHANGELOG.d/0.21/Changed/`: the limits, with numbers.
- **Verification:**
  `go test ./...`, `make race`; then, on the owner's go,
  the original software through the proxy: connect, a week programme, a discard.

### Block 3: `a:` needs an owner's window

- [ ] After Block 2.
- **Capability** `factory.reset`:
  in the server's list, the docs' table and the page's copy;
  the owner holds it, no other role by default,
  and it can be granted like any other, but to no integration (D13-A).
- **Proxy:**
  a client's `a:` is not passed on while no window is open:
  a warning (`proxy_reset_refused`), counted by Block 1, and no reply,
  since an invented `A:` would claim success.
- **Server:**
  `POST`, `GET` and `DELETE /api/v1/cubes/{sn}/proxy/reset-window`,
  `{"seconds": N}`, 60 by default, 1 to 300; `factory.reset`,
  `GET` with `read`.
  The window closes when the Cube answers a passed `a:` with `A:`;
  one that fails or gets no answer leaves it open until its time is up.
  While one waits for its answer, another is refused.
  Kept in memory: a restart closes it.
  The maintenance mode closes every Cube's window,
  and while it is on none is opened and no client's `a:` passes,
  the proxies kept too (v1.5).
  Opening, closing and the passed line are logged, with the user.
- **Factory reset:**
  `POST /api/v1/cubes/{sn}/factory-reset`, `factory.reset`,
  sends the Cube `a:` and reports accepted only on its `A:`;
  logged with the user.
  On the Maintenance page, shown with `factory.reset`:
  choose the Cube, then a confirmation that names it,
  says that rooms, devices and programmes on it are lost
  and that a backup comes first.
  It needs no window: the window is for proxy clients.
- **UI:**
  the button and countdown (D11-A), shown with `factory.reset`;
  the texts and the capability's name in the six languages.
- **Tests:**
  refused without a window; passed within it;
  closed by an accepted one, open after an unanswered one, one at a time;
  refused after it ends; another Cube unaffected;
  who may open it, with and without the granted capability;
  a UI test in the four cases.
- **Docs:**
  `docs/proxy.md`, `docs/api-v1.md`, the OpenAPI file,
  `docs/cube-protocol.md` (`a:`, unverified).
- **CHANGELOG:**
  `CHANGELOG.d/0.21/Changed/`: `a:` is refused unless an owner allows it;
  `CHANGELOG.d/0.21/Added/`: a Cube's factory reset on Maintenance.
- **Unverified:**
  what `a:` does in the Cube and whether it answers `A:`
  (never tried on one), and how a client bears the missing reply.
  The tests use the fake Cube, which answers `A:` by assumption.

## Proposed commit message

The plan: `chore(aps): +ProxyLimits v1.0`

- Block 1:
  `fix(server/log): A proxy client's repeated lines are counted, not written one each`
- Block 2:
  `feat(proxy): Each client address has limits on commands, reads and connections`
- Block 3:
  `feat(proxy): A client's a: command passes only in an opened window`,
  `feat(server): A Cube can be factory-reset from the Maintenance page`

## Change History

- v1.0 (2026-12-26): the first revision,
  from the owner's words on AP AlertsStored's D10 and on a command rate limit.
  D1 to D7 asked.
- v1.1 (2026-12-26): D8-A, with an owner's time window (the owner's words);
  Block 3 added; D9 to D12 asked.
- v1.2 (2026-12-26): D9-C (`factory.reset`, the owner's by default),
  D10-A on the Cube's acceptance, D11-A, D12-A (the owner's words);
  D13 asked.
- v1.3 (2026-12-26): D13-A and a factory reset on the Maintenance page,
  in Block 3 (the owner's words).
- v1.4 (2026-12-28): D14-A, the pacing of Massimo's own radio commands in
  Block 2 (the owner's word).
- v1.5 (2026-12-30): the maintenance mode closes a factory reset's window
  and passes no client's `a:`, in Block 3 (the owner's order);
  D15 asked.
- v1.6 (2026-12-31): D15-A, Massimo's own factory reset stays usable
  in the maintenance mode (the owner's word).
- v1.7 (2026-12-31): the original software's answer to a discard is seen
  and no longer unverified (the owner's test).
