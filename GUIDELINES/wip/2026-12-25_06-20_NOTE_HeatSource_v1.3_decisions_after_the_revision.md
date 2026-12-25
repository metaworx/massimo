# NOTE HeatSource v1.3: decisions after the revision

The owner's decisions of 2026-12-25, taken after v1.3 of
[AP HeatSource](2026-12-03_12-10_AP_HeatSource_external_heating_unit.md) was written.

- **D6-C, confirmed.**
  Units of a removed integration stay in the table,
  and no list or read shows them.
  It replaces D6-A's reason, which was wrong:
  rule 2 of `unitVisible` hides a unit only from its source.
  What the plan calls proposed is taken.
- **D15-A.**
  A restore of a backup from before the box's key never takes `units`:
  the box's own units stay, the integration sends its units again,
  and they get new ids.
  Rejected: B, leave it refused and document it.
- **D16-A (Block 8).**
  The heat-demand answer counts a room judged by old values and marks it `stale`,
  with `stale_count`.
  Rejected: B, count it unmarked; C, leave it out.
- **D17-A (Block 2).**
  The capability migration also copies the switch-offs and the second-factor
  marks from `read` to `units.read` and from `setpoint` to `units.control`.
  Rejected: B, the switch-offs only; C, neither.
- **AP UnitExport**, the Home Assistant side,
  is written by a fresh session in `massimo-homeassistant`,
  offered once Blocks 3 to 5 are merged into the feature branch.
- **Migration blocks** (the release session, 2026-12-25):
  0.21 takes 03xx, Apartments 04xx, this plan's release 05xx.
  On the branch the plan numbers on, and is renumbered at the merge.
- The next free decision number is D18.
