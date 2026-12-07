# NOTE ErrorCauses v1.0: how the run went

The run of AP ErrorCauses v1.0's five blocks under the owner's "EXEC++"
of 2026-12-02, with "continue with a sonnet-5-5 builder" of 2026-12-05.

## The run

- The plan was registered on main.
  Block 1's first builder stopped on an API billing error, having written
  only `internal/cause/cause.go`;
  at the owner's word a Sonnet 5.5 builder finished it, after the file was read.
- Blocks 2 to 5 were built side by side on Block 1, by a Sonnet builder each,
  checked here and committed signed;
  each as a pull request of its own onto main:
  #549 (Block 1), #552 (2), #554 (3), #551 (4), #550 (5).
- CI passed on every pull request's first head,
  and on #552's and #554's again after main was merged into them.
  The owner merged #549, #550 and #551; #552 and #554 are open, green and
  clean, and each merges with the other.
- No test ran locally (the owner, 2026-11-28):
  `make ui`, gofmt, vet for three platforms, `make ui-check`, the apitypes
  check and the guidelines check did; CI ran the tests.

## Where it went differently from the plan

- **Block 1.**
  CI's Windows and macOS jobs gained `internal/cause`,
  which names Windows' own error numbers and would else never run there
  (`GUIDELINES/project/CI.md`, a revision of its own).
  A canceled name lookup and a lock's EAGAIN are given no cause.
- **Block 2.**
  `cause.HTTPStatus` gained `Anonymous`, so that GitHub's 403 for a rate limit
  to a request without credentials is no refused sign-in.
  The `reason` of `update_check_failed` and `update_source_failed` is an error
  object rather than a string; neither code is in a release.
  A code `update_no_local_target` the plan did not name.
- **Block 3.**
  The migration is 0107, since AP KeyLife's merged Block 8 took 0106;
  AP HeatSource plans 0107 too.
  The plan's `massimo serverbackup list` is `massimo store backups`,
  which keeps the English text.
  A restore refused for a file it cannot place keeps its status, 502,
  with a code of its own instead of `server_backup_failed`.
- **Block 4.**
  Typed errors in `internal/serve`, `internal/certs`, `internal/env`
  and the proxies' parser, beyond the sites the plan named.
- **CHANGELOG:**
  none for Block 1, as planned; a fragment for each other block.

## Left in English

- An address the host does not carry yet ("cannot assign requested address"),
  one of the usual reasons a proxy does not listen:
  D1-A's list does not name it.
- Homebrew's other reasons why a package manager updates the server
  (not in a Cellar, run as root, no brew beside the keg),
  inside the translated sentence.
- The settings file's own refusals, "expected KEY=VALUE" and a UTF-16 file,
  and a TLS certificate and key that do not load.
- The SMB target's sign-in and mount errors, and rarer errors of the targets;
  `server_backup_failed`'s and `backup_target_failed`'s `reason`.
- The update helper's own `message`.
