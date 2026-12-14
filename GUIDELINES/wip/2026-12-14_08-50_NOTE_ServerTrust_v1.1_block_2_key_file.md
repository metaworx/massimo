# NOTE ServerTrust v1.1: block 2 key file

Where block 2, "One key file, `identity.key`",
differs from the plan's text, and what it leaves open.

## Deviations

- **A fresh store writes `opaque.key` beside `identity.key`,
  with the same bytes.**
  The plan has an existing `opaque.key` kept for a release;
  a store made new gets both, so that the build before finds its own file too.

- **The key file travels with the users scope only.**
  The identity scope takes `node.id` and `tenant.id` and no key,
  where the plan has the key file travel with the identity as well.

- **The backup's manifest has a new field, `files.layout`,**
  which says which files its payload holds.

- **A backup's former keys are merged only where it proves them:**
  its manifest is signed by the signing key
  that the key file it carries derives.
  The merge only appends entries that are new to the box,
  at most 50 a restore, and never changes an entry the box has.

- **A backup's `node.key` joins no record of keys.**
  A box that restores another box's backup made before the upgrade
  therefore does not call that box's older backups "this box".

- **The CA's retry label is `massimo identity ca v1 <n>`,**
  `<n>` counting from 1.

- **A restore of rows that hold sealed values is refused
  where no key file is known for them.**

## Findings left open

- A restore of the history scope replaces the log's lines
  and can drop the alert line of an open warning about the key file.
- The new key file takes the owner of `opaque.key`; no test covers that.
- The warning's occasion `new_key` has no producer until block 12.
- A backup made before block 2 still holds the key's bytes.
  The warning and the documents say so.
  The owner considers an automatic new key
  at the first start with the CA (D28-C) for a later revision of the plan.
