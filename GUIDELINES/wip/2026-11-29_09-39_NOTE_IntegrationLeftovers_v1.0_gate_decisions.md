# NOTE IntegrationLeftovers v1.0: gate decisions

The owner, 2026-11-29, at the plan's gate: "PLAN++ as recommended".
So every open decision takes its recommended option, and the blocks run as
the plan writes them, which it does for those options.

- **D1-A.**
  The migration removes every subscription made through an integration for
  one of its users (a row whose user is not its key's user);
  one that an older binary makes later is never sent to (Block 2).
- **D2-A.**
  A subscription made through an integration also keeps the installation id
  it was made with, and gets nothing once another is accepted.
- **D3-A.**
  A call through an integration lists, reads and removes only the
  subscriptions of the identity it acts through; the others answer `404`.
- **D4-A.**
  Neither a subscription made through an integration nor a stream through one
  gets a kind of notification whose capability its chain does not hold:
  `server_backup_failed` never through an integration.
- **D5-A.**
  The approval of an attach revokes the integration's keys in its transaction,
  before the integration is active again;
  the new installation collects its key as a new one does.
- **D6-A.**
  Block 3 on `main`, with the rest of the plan, for the next version.

The run: Blocks 1 and 3 are built at the same time,
each in a pull request against `main`; Block 2 on top of Block 1,
once that is merged.
No retirement, no release.
