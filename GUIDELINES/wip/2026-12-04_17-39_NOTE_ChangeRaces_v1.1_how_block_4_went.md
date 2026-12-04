# NOTE ChangeRaces v1.1: how block 4 went

How Block 4, Detach, went under `PLAN++ D5-A`,
what differs from the plan, what is left open, and what verified it.

## What it made

As the plan's Block 4 has it:

- the session's end takes the connection away from the client first,
  `c.conn` cleared and the pending reply closed in one section of `c.mu`,
  and only then closes the connection and waits for the reader;
- a new method, `greet`, completes a greeting only where `c.conn` is still the
  session's connection; a greeting of a connection taken away completes nothing,
  with a Debug line;
- `write` answers `ErrNotConnected` for a connection closed after it took it;
- tests: a Send, a Reconnect and the late greeting while a session ends,
  and a write on a closed connection; Block 3's two late-greeting tests now expect
  the greeting dropped;
- the `Fixed` fragment amended.

## What differs from the plan

- **`greet` marks the session greeted last,**
  not before the section as the code did before:
  the session's loop begins a hold only on a greeted connection,
  so marked first it could begin one between the mark and `Connected` being stored,
  and leave the client held with `Connected` true.
  An older window, found and closed with this block.
- **The loss after an earlier loss keeps its time.**
  With the late greeting completing nothing, `Run` is told of no greeting
  and reports no new loss: the Cube stays lost since the first loss,
  as it never came back for the client.
- **A reply read but not yet handled** when the end takes the connection away
  finds no Send waiting: Block 3 had delivered it, before Block 3 it was lost too.

## What it left open

As the builder listed them; the user visible ones first.

- **A Cube's own reset or a broken pipe** met by a Send's write still fails with
  that error, not `ErrNotConnected`,
  so the API answers a plain failure; older than this plan.
- **The reply lost** (above): only at `serve`'s stop, or in a window of microseconds
  at a session ending on missed polls; for an `s:` nothing follows the write up.
- **A Reconnect that read `c.conn` before the end's section** closes the dying
  connection and marks the reconnect, so `Run` dials at once and does not report
  the loss of a session that ended for another reason;
  a failing dial reports it one attempt later; older.
- **A hold begun between `greet` and the reader's connected line and event** orders
  the loss before the greeting's line and event; older,
  and the two missed polls it takes are unlikely there.
- **A dropped greeting's lines still go into the snapshot** as a whole greeting,
  with its events flagged as a greeting's and no `EventConnected`;
  they are the Cube's own lines, and the next greeting replaces them.
- **A connection ending before its greeting's L** leaves the snapshot in greeting
  mode until the next session begins; older.
- **Tests and code:** `greet` compares connections as interfaces,
  which every dialer in use returns as pointers;
  the Reconnect test reads `wake`'s length to know the Reconnect has read its channel;
  the test after an earlier loss does not use the late greeting's rig.

A greeting completed just before the end's section logs `cube connected` right
before the loss: a connection that came and went, and no defect.

## What verified it

- `gofmt -l .` and `go vet ./...` for linux, windows and darwin exit 0.
- `GUIDELINES/shared/tools/check` over the branch: 12 checks, all well;
  `commit-msg.sh` and `changelog.sh check --staged` clean.
- The Go suite, `make race` and the cross builds are left to CI.
- The block was built across a usage limit: the builder resumed from its half-finished
  edits and found no half-done edit.
