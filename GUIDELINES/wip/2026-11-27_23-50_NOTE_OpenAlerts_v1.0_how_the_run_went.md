# NOTE OpenAlerts v1.0: how the run went

The run of AP OpenAlerts v1.0's three blocks, from the owner's
"PLAN++ as recommended" with "a disconnect would also be settled by the
removal of the cube" (D13).
No gate had stated a scope for it, so it ran the plan's blocks only:
the plan and the three blocks are committed on the local branch
`claude/open-alerts`, nothing pushed.

## The run

- Block 1 was written here; Blocks 2 and 3 were built one after the other,
  each by a builder of its own, then checked again and committed here.
- Each new test was seen failing on the code before its change:
  Block 2's with `go test -overlay` and the old files,
  the removed Cube's (D13) with the removal taken out,
  since it passes on the code as it is;
  Block 3's five UI cases in 1100-en and 390-de.

## Where it went differently from the plan

- **Block 1.**
  `docs/ui.md` carries no version, so its change has no trailer.
  The state line's **battery warning** got a clause too:
  at info, and no problem of its own.
- **Block 2.**
  - The settle route is audited as `log.settle` with the target `line:<id>`,
    which the audit's test requires of every write.
  - Its codes, `alert_unknown` (404) and `alert_settled_otherwise` (409),
    have their rows in `docs/api-v1.md` "Error codes", which `TestErrorCodes` requires.
  - `settled` has no entry in `LOG_KIND_SOURCE`:
    its source, `system`, is the map's default.
  - Settles go one at a time (`settleMu`),
    so that a second finds the first's line and answers 404.
  - The OpenAPI file gained the schemas `LogAlerts` and `LogAlert`,
    which `api.d.ts` now carries.
  - `docs/store.md` says `open_setup` stays until a person settles it.
- **Block 3.**
  - The level's option reads "open alerts", lower case like the others.
  - **Settle** shows on every open alert a person settles, seen or not,
    since a seen one could otherwise never be settled.
  - ☰'s count sits at its top corner; the tone's mark stays at the bottom.
  - **Show all alerts** sets All Cubes with one Cube too (D6-A),
    and the Cubes choice then shows.
  - The UI tests' kit gained `AlertsStub` (`docs/ui-testing.md` v1.36.0).
  - `log.markAllSeen` and `nav.logAlerts` left the six tables, unused.
  - `docs/ui.md` says that a write's `unconfirmed` warning,
    other than a room's setpoint, stays open.

## Open for the owner

- **Alerts that never settle.**
  An `unconfirmed` warning of a write other than a room's setpoint,
  and a failed `command` whose key is never acknowledged again,
  have a counterpart that may never come;
  D12-A gives them no Settle,
  and under D2-B they stay open, and ☰'s mark with them.
  The completion gate asks how they settle.
- **D14-A**, the settle route's capability `read`,
  is the plan's own choice; the completion gate names it.
