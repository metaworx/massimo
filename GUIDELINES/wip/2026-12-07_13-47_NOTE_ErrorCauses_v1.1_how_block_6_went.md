# NOTE ErrorCauses v1.1: how Block 6 went

The run of Block 6 under the owner's "EXEC+" of 2026-12-07:
built by a Sonnet 5.5 builder, committed here, opened as #569 onto main.
CI passed after one fix and a rerun of one flaky job.
No test ran locally.

## Where it went differently from the plan

- **Reload now.**
  The request's own error for a settings file that cannot be read gets a code
  too, `settings_reload_failed` with the file's refusal as its `reason`,
  beyond the plan's text,
  since it is the likeliest way a user meets D6-A's refusals.
- **`settings_file_encoding`,** not the plan's `settings_file_utf16`:
  a code takes lower-case words alone, which TestErrorCodes holds.
- **The TLS pair.**
  A key whose type does not match the certificate counts as a mismatch too;
  a TLS file that cannot be read for no known cause is
  `start_tls_pair_unusable`, which had no code before.
- The key's path stays hidden: the codes name the settings,
  and a parameter ending in `_variable` is left out of the secrets' hiding.

## CI

- The first run failed TestErrorCodes on the digit in the code's name,
  and one UI test of a hint read before its settings
  (`test_limits.py`, 390-de).
- The second run's one failure was the same race
  (`test_announce_setting.py::test_announce_fixed`, 390-en),
  which AP SteadyTests records from its soak of 2026-12-07;
  the failed job passed on a rerun.

## Left as D6-A decided

Homebrew's other reasons, the SMB target's errors and rarer errors of the
targets, `server_backup_failed`'s and `backup_target_failed`'s `reason`,
and the update helper's message stay English.
