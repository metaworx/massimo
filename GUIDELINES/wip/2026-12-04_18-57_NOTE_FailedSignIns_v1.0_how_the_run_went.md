# NOTE FailedSignIns v1.0: how the run went

The run of AP FailedSignIns v1.0 from the owner's `PLAN++ push`,
the scope the plan gate stated: the plan onto `main`,
Blocks 1 to 3 on `claude/failed-sign-ins` with pull request #543 onto `main`,
and the room-list master text (D6-A) as pull request #542 onto `maint/0.17`.

## The run

- Blocks 1 to 3 were built one after the other, each by a builder of its own,
  then read and committed here; `main` was merged in before the push.
- #542 was written here; its CI passed.
- Since the owner's word of 2026-11-28 no tests ran on this host:
  the new tests compiled or were only read, and CI runs them.

## Where it went differently from the plan

- **Block 1.**
  A reader without `audit` but with `users` or `guests`
  gets the failed sign-ins from a query of their own,
  so that other audit lines take no place in the scan.
  The answer of `POST /api/v1/login/key` carries `failed_sign_ins` too.
  `docs/store.md` and the UI tests' notes that stated the old rule were corrected.
- **Block 2.**
  **Change password** is a link to a new card address, `#profile?password`,
  since regions may not import each other;
  for a user with keys only it reads **Set a password**.
  A **That was me** refused as settled elsewhere takes the line off too.
  The UI tests' kit settles, after every test,
  whatever failed sign-in the test left (`failed_sign_ins_settled`,
  `docs/ui-testing.md` v1.50.0, whose record also covers Block 1's edit).
- **Block 3.**
  The badge sits 3 px lower than the sign did,
  or "2/6" would hide ☰'s lowest line;
  a long count grows to the left, with no cap.
  `.menu-mark` became `.menu-badge`.

## Open for the owner

- **D9-A to D12-A** were the plan's own choices.
- **A long count** covers part of the button beside ☰ at 390 px:
  "12/12" about 7 px, "1000/1000" about 35 of its 40 px.
- **The notice reads once per load:**
  an attempt settled in the Log, or a **Hide** on another device,
  stays on it until who is in is read again.
- **The scans** take the newest 1000 failed sign-ins and settled lines,
  so a flood on other names can push an older one out.
- **`main`'s Guidelines check** fails since 2026-12-03 on two findings
  of other work (the HeatSource plan's citation of a removed NOTE,
  the contract's v1.27.0 without a record);
  #543 inherits the failure in its required check.
