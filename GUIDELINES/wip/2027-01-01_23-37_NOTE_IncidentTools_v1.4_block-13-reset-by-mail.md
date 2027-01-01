# NOTE IncidentTools v1.4: block 13 reset by mail

Decisions on Block 13, where it differs from the plan's text,
and what it leaves open.

## Decisions

- **P20-A, P21-A, P22-A, P24-A, P25-A, P26-A**
  (the owner, 2027-01-01, "all A").
- **P23** is closed as A by Mail.D48-H,
  as AP Mail's side put it to the owner:
  an address confirmed after the cut-off never admits
  to the reset of a removed password.
- **D30-A** (the owner, 2027-01-01):
  the removal also sets back to "confirm again"
  every address settled at or after the cut-off, of all accounts;
  with "no reset by mail" the 30 days are used.
  D30 was asked with A to set them back, B to document it only,
  C to keep the cut-off on the account after a new password.

The next free decision is D31.

## Deviations

- A trigger of migration 0612 ends the mark
  at every password written into a user's row, whoever writes the file.
- Beside the ends that P22-A names, a new password
  and a removal of that one user's password on purpose,
  the mark also ends at `massimo store new-key`, for every account,
  and at a rename of the account, with or without a new password.
  A one-time code still leaves it.
- A cut-off before 1970 is refused.
- The command reads a date in the server's time zone, not its process's.
- The cut-off and the counts are kept out of the log line
  that every reader of the log sees.
- The setting `auth.addresses_set_back` holds each removal's time and cut-off,
  and no restore brings or removes it;
  a store that holds none takes the backup's.
  A restore of users from before a removal sets back
  the backup's addresses settled since the earliest cut-off
  of the removals the backup does not know.
  The removal of the latch that has no entry,
  one made by an earlier build, counts with 30 days before its time.
  A value that does not read counts as none.
- The plan and the answer of the passwords' step also hold
  `addresses_set_back` and `addresses_set_back_from`.
- The release mail's sender skips an address before with no end,
  and tests were added for that address
  (a manager's write and drop of another one, the prune, a restore,
  the untie of the provider).
- The step voids every mail link of every kind,
  and cancels the waiting mails of verification, of a reset and of a release,
  and the waiting requests to a manager.
  A security notice to an address that now only waits is cancelled too.

## Open points

Known and left:

- Where an older address before still lasts,
  the newly confirmed address gets no notice of the removal
  and the older one does (D28-D).
- A sign-in provider linked before the removal
  still confirms a set-back address at that user's sign-in.
- On a young server most addresses are set back
  and `reset_admitted` is near zero.
- Not tested: the other UI cases, a real mail server,
  a restore between stores with different keys.
