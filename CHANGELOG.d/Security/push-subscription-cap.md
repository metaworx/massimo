- A user keeps at most 16 push subscriptions: a new endpoint past that
  is refused (409, `push_subscriptions_full`), so that dead endpoints
  no longer hold the delivery slots.
