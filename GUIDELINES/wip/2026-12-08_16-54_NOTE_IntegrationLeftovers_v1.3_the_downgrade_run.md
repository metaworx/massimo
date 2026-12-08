# NOTE IntegrationLeftovers v1.3: the downgrade run

The run of D21-A as D41-A words it,
made on 2026-12-08 on test stores alone (the loopback, the fake Cube,
`MASSIMO_ENV_FILE=/dev/null`), with `main`'s binary at "merge:
maint/0.17 into main,
with SteadyTests v1.15" and `maint/0.17`'s binary (schema 26).

## What was run

1. **The store, made by `main`'s binary:**
   a first owner, a user of a new role that holds `notifications`,
   that user's API key, an integration approved with a narrowed maximum,
   its user linked to the first user,
   one push subscription made through the integration and one of the user's own;
   then `notifications` switched off for every role.
   `store info`: schema 109, `min_reader` 24.
2. **`store downgrade`, the server stopped:**
   `-to 104`, `-to 103` and `-to 26` each answer that the file is at schema
   109 (`min_reader` 24), which a binary for that version opens,
   and that there is nothing to do; exit 0, the file's SHA-256 the same
   before and after each, no copy made.
3. **`maint/0.17`'s binary serves the file:**
   it logs that the store is at a newer schema and opens it as it is (schema
   109, binary 26), no warning and no error; the sign-ins,
   the user's key and the integration's key work;
   it shows `notifications` as a stored capability it does not know;
   it writes a user, a key and two subscriptions,
   the one made through the integration naming no identity (the D18-C case).
4. **`main`'s binary serves it again:**
   no migration runs, the schema stays 109; every user, key, link, role,
   maximum and subscription of steps 1 and 3 is there, and every call works;
   with `notifications` still switched off the subscription lists answer `403`;
   switched on again, the user lists all four, the integration only its own.

## What it shows

A rollback from a store at 0105 (and 0104) to 0.17 needs no downgrade and loses
nothing: 0.17 reads and writes the file,
and `main` serves it again as it left it.

## Seen and left

- While 0.17 runs, the integration acting for the linked user lists the user's
  own subscription too, and under 0.17's rules could remove it;
  `main` lists only the one made through the integration (D3-A) again at its
  next start.
- 0.17's `store info` leaves an empty `-wal` and a `-shm` beside the file;
  `main`'s next open removes them.
