# NOTE Apartments v1.1: units in the scoped set

A decision of the owner, 2026-12-03, taken in the evaluation of AP HeatSource
(`wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md`, v1.1, D4-A and "Amend").
It changes no block of this plan's own work. It extends a set this plan defines.

## The decision

- **D4-A's kept set gains `units.read` and `units.control`.**
  A scoped principal keeps `read` (filtered), `setpoint`, `lock`, `configure`, `preferences`, `guests`,
  and now `units.read` and `units.control`, both filtered by the units of its apartments.
- **The built-in `guest` role** holds `units.read`, and not `units.control`.
  An owner may give a guest role `units.control`.
- **Until AP HeatSource's Block 9 runs**, after this plan's Block 12, unit routes are `unscoped`,
  and a scoped principal gets `404` on every unit. The kept set's two entries take effect with that block.

## What it touches here

- **Block 9:** the list of capabilities kept while a scope applies.
  It names `units.read` and `units.control` where those exist, which is after AP HeatSource's Block 2.
  If this plan's Block 9 runs first, AP HeatSource's Block 9 adds them to the list.
- **Block 10:** the route table names the unit routes, `unscoped` until AP HeatSource's Block 9.
- **`apartment_units`** (an apartment's units, held by uuid as `apartment_rooms` holds rooms) is AP HeatSource's,
  in this plan's `apartments` restore scope.

A revision of this plan folds this NOTE in, or the retirement takes it.
