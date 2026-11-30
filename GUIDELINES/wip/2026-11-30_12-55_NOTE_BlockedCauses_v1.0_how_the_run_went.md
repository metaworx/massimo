# NOTE BlockedCauses v1.0: how the run went

How Blocks 1 to 3 went under `PLAN++` (D3-A, D4-A),
what differs from the plan, and what verified it.

## What it made

As the plan's blocks have it:

- **Block 1, Restart:** `ErrRestartSwitchedOff`, `ErrRestartNoServiceManager`,
  `ErrRestartJobObject` in `internal/server/blocked.go`, their texts the codes'
  formats; `RestartOptions.Blocked` an `error`;
  `restart_switched_off`, `restart_no_service_manager`, `restart_job_object`.
- **Block 2, Reboot:** `ErrRebootUserService`, `ErrRebootNoService`;
  `RebootOptions.Blocked` an `error`; `reboot_user_service`, `reboot_no_service`.
- **Block 3, Update:** `ErrUpdateJobObject`, `ErrUpdateNoHealthURL` and
  `HealthURLError`; `UpdateOptions.Blocked` an `error`;
  `update_job_object`, `update_no_health_url` with `listen` and `detail`.
- The API's English `error` is word for word what it was for every cause;
  `update_no_health_url`'s format reproduces `install.HealthURL`'s text,
  which a test checks for real bad addresses.
- One fragment, `CHANGELOG.d/Fixed/claude-blocked-causes.md`,
  from Block 1, amended by Blocks 2 and 3.
- An Opus builder wrote each block; the coordinating session reviewed each diff,
  ran the checks once and made the commits.

## What differs from the plan

- **The switch in a function of its own.**
  `restartUnavailable`, `rebootUnavailable` and `updateUnstartable`
  hold each view's switch, called from the state function;
  each case still names its code variable, as `TestErrorCodes` asks.
- **The helpers take the job's decision as arguments.**
  `newRestartHelper` and a new `newUpdateHelper` take the creation flags and
  whether the job kills its processes, so that a test reaches the job-object
  case by `errors.Is` on a runner in no such job;
  `jobDecision` reports that job as a flag.
- **`err.restart_unavailable` without the switched-off cause.**
  That cause has its own code now, so the generic text names
  only the cause it is left with: "no service manager would start the server
  again", as its English says; in six languages.
- **`err.reboot_no_service`'s hint describes, not instructs:**
  "massimo install sets it up as one", since the code also covers a server in a
  container or on Linux without systemd, where `massimo install` cannot.
- **`err.update_open` without its "from here".**
  The Software page wraps the update's blocked in
  "Updating from here is not possible:", so the open server's reason said it
  twice, as `err.update_helper_unstartable` did, which the plan named;
  in six languages.
- **`ErrUpdateNoHealthURL` has a text of its own,**
  since the code's format carries the address and the reason as verbs;
  a `HealthURLError`'s text is `install.HealthURL`'s, unchanged.
- **Two docs sections beyond the "Error codes" rows:**
  the restart's `409` list and the update's list of `blocked` causes
  now name the Windows job object, which they had left out.
- **The UI tests wait for the exact text,**
  since a generic text can begin a cause's,
  and an `includes()` wait could read the row's previous text.

## Left as it is

- Under brew, `install.HealthURL`'s error still goes into `UpdateOptions.Managed`
  (`update_managed`), as before; the plan's causes are serve's `Blocked`.
- The `detail` param of `update_no_health_url` stays Go's English
  (`bad port`), inside the translated sentence.

## What verified it

Locally, for each block: `make ui`, `gofmt -l .` printing nothing,
`go vet` for linux, windows and darwin, `make ui-check`,
the tests compiled for linux, windows and darwin (`-run '^$'`, `go test -c`),
`reflow.sh --check docs/api-v1.md` with no error,
`changelog.sh check --staged`, `commit-msg.sh` and
`GUIDELINES/shared/tools/check`, twelve checks all well; each exit 0.
No test ran locally, by the owner's rule: the pull request's CI runs the Go
suite, the race run and the UI suite.
