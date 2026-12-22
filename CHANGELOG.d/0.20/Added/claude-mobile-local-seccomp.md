- The server on the phone makes no system call that Android's filter
  blocks, which would end the app: `GET /api/v1/system` no longer asks
  `adjtimex` for the clock, so `clock_synced` is absent there.
