- The server on the phone makes no system call that Android's filter
  blocks, which would end the app: no `adjtimex` for the clock (so
  `clock_synced` is absent there) and no program started (a DNS hook).
