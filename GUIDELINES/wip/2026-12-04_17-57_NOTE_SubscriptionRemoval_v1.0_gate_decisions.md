# NOTE SubscriptionRemoval v1.0: gate decisions

The owner's answers at the completion gate of the plan's block,
2026-11-30, for the two points it left open:

- **D5-C.**
  On 0.17, two users of one integration linked to the same Massimo user
  can remove each other's subscriptions without `preferences`:
  both call with the integration's key for that user,
  and on 0.17 the key is what tells a subscription apart.
  Dropped: it is D1-A's cost on the maintenance line,
  and `main` tells them apart by the identity a subscription names.
- **D6-A.**
  The server test's `stillRefused` checks the `403`'s text as well as its
  status.
  The test file is on `main` too, by the upward merge,
  so the line is built there, in AP IntegrationLeftovers v1.2's Block 5;
  `maint/0.17` keeps its test as it is.
