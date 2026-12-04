# NOTE SteadyTests v1.7: how the run went

The owner's `PLAN++ D35-B` of 2026-12-04 on v1.5's completion gate,
the others as recommended, for v1.6 (Blocks 33 to 43),
and `EXEC as recommended` of the same day on the evaluation's gate,
for v1.7 (Block 44, D37-A, D38-A).

## What was built

All of it is on the local branch `claude/steady-v16`.
Nothing of it is pushed and no pull request is open:
the gate the `PLAN++` answered stated no push.
`merge: main into the SteadyTests v1.6 branch, with SteadyTests v1.7`
brought v1.7 onto the branch before Block 44.

- **Block 33:**
  `ci(ui-test): The UI suite waits by the host's load, and CI's runners at 1`.
- **Block 34:**
  `test(testkit): One wait for a Cube client's first greeting`:
  `testkit.Ready` takes the place of the four copies of `ready()`,
  of five inline waits and of one rig's poll.
- **Block 35:**
  `test(testkit): A time the product set is checked between the moments the test saw`,
  with `testkit.Between`.
- **Block 36:**
  `test(server): A late ticket is refused for what the test did, never for its age`.
- **Block 37:**
  `test(ui-test): The kit sets the window limits,
  and a poll test the server's poll it counts by`.
- **Block 38:**
  `test(ui-test): The held requests let go by the kit's helper,
  and dead branches and imports gone`.
- **Block 39:**
  `test(ui-test): The idioms guard counts a fill and a change of one locator
  with statements between`.
  The wider count finds no pair in the suite, so its list stays empty.
- **Block 40:**
  `fix(fakecube): The fake clears error flags at r:, and c: has a builder`,
  with byte-for-byte tests of the builders.
- **Block 41:**
  `chore(config): The test kit under internal/testkit/ is not shipped`.
- **Block 42:**
  `fix(cubelan): A connection's end ends the poll waiting for its reply`.
  A close or a `Reconnect` during a poll no longer waits out the reply timeout of 10 s.
- **Block 43:**
  `test(app-emulator): The device log keeps the radio's lines`,
  with `APP_EMU_CORES`,
  and the README's run times from CI and its CPU table.
  Four CPUs did not pay, so the AVD keeps two.
- **Block 44:**
  `build(make): Local test runs give way to the host's work at nice 10`.

## Where the run went otherwise than the plan

- **The gathered branch needed one fix:**
  Block 42's new test called `ready()`,
  which Block 34 had replaced with `testkit.Ready`.
  The fix is folded into Block 42's commit.
- **Block 34's helper** is in the kit's root and takes the client through an interface,
  `Greeter`,
  so that `internal/cubelan`'s own tests use it without an import cycle.
- **Block 40 added `fc.KeepErrors`** to the fake Cube,
  for five server tests that relied on the old fake's flag lasting past `r:`.
- **The contract moved twice:**
  to v1.28.0 with Block 41's shipped paths,
  and to v1.29.0 with Block 44's rule for an agent's local `go test`.
- **Block 33** set `UI_TEST_SCALE` in the nightly soak's workflow too.
- **Block 37's sweep** also fixed the poll test of `test_first_owner.py`,
  which depended on the server's poll as `test_login.py`'s did.
- **Block 38** found `test_log_updates.py`'s `let_go` on `released` already,
  and removed more dead code than listed:
  parameters no call varies, and three more unused imports.
- **Block 44** also leaves `target-test` out of the niceness:
  its servers run in Docker,
  and its client's `go test` alone would gain nothing.
- **Block 43's measurement was cut short** by D38-A:
  its 24 planted busy loops slowed the owner's machine.
  Each row is one run,
  and neither loaded run reached the suite.
- **AP EmulatorRuns' D5-A:**
  the data show no reason to revisit it.
  SystemUI's kill loop comes with the host's load, not with D5-A or the CPUs.
- **Local runs** were the plant proofs, touched tests run by name,
  Block 43's emulator runs, and what compiles or lints.
  The suites await CI,
  among them the whole of `test_limits.py` under its new `reset()`
  and the UI suite against the fake's new `r:`.

## Found outside the plan

- **`ForgetAllTest`'s SIGSEGV**, in CI run 46048316851,
  is a null dereference inside the WebView
  while the app's bridge posts through a reply proxy,
  330 ms after the fingerprint's touch.
  A stale reply proxy is suspected, not shown.
  A fix is for AP MobileApp.
- **The fingerprint prompt that stayed in `TapTest`**
  (CI run 46069980986, first attempt) was dismissed by a task change:
  the app asks for it in `onResume` while the launcher's task is still on top,
  and SystemUI evicts it 97 ms later, its dialog still drawn.
  A fix is for AP MobileApp.
- **An emulator run that is not strict passes a lost enrollment:**
  under load the enrollment can end with "No test results",
  which Gradle passes,
  and `run.sh` then runs the suite with no finger.
- **Protocol lines are still built by hand**
  outside `internal/protocol/cube`:
  `internal/proxy/virtual.go` rewrites a client's `s:` payload,
  and `cmd/massimo/legacy.go` builds a radiogram line and `m:00`.
- **The bare `f:` read** has no recorded form in `docs/cube-protocol.md`,
  which its test case says.
- **`internal/push/pushtest/`** is still listed as shipped,
  as the plan decided unless the owner says otherwise.
- **The guidelines check had two findings on `main`** during the run,
  since mended there by their sessions:
  the contract's v1.27.0 without a recording commit,
  and AP HeatSource naming a NOTE git no longer tracked.
