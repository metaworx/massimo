# NOTE HeatSource v1.1: block 1 before apartments

Decisions of the owner at the gate before Block 1 of
[`AP HeatSource v1.1`](2026-12-03_12-10_AP_HeatSource_external_heating_unit.md), 2026-12-03.

## D1-A: Block 1 runs before AP Apartments' Blocks 5, 6 and 10

- The plan's "Before Block 1: AP Apartments' Blocks 5, 6 and 10 are merged" is relaxed for Block 1 alone.
- Why: Block 1 is store-only (the model, a migration, the restore scope, store functions) and uses none of
  the label resolver, `labels.languages`, `NameField` or the route scope modes.
  Those are first needed in Blocks 3 and 6, and the gate stands for them unchanged.
- AP Apartments' Block 1 is merged (`0106_devices`); Block 1 here takes the next free number, `0107`.
  AP Apartments takes the numbers after it, as its plan names them only "at the time of writing".

## D2-A: of the review findings, only finding 9 is Block 1's

- Finding 9 of [`NOTE HeatSource v1.1: review findings`](2026-12-03_14-45_NOTE_HeatSource_v1.1_review_findings.md),
  a restore of `integrations` alone leaving units of a removed integration:
  accepted and documented, with no repair code.
  Rule 2 of `unitVisible` hides a unit whose source integration is gone, and H1 keeps units, never deletes them.
  Block 1 documents this in the migration's header and `docs/store.md`, and a restore test pins it.
- Findings 2, 3, 4, 5, 7 and 8 concern Blocks 2–6, and finding 1 the design of Block 5:
  they wait for revision v1.2, before the blocks they concern.
