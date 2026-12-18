- The address a reverse proxy serves the server at, which the
  announcement names, is taken only from a caller who holds `settings`:
  a proxy that passes a client's `Forwarded` header on no longer lets
  a viewer set it.
