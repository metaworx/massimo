# NOTE SteadyTests v1.4: how the run went

The owner's `PLAN++` of 2026-11-29 with D24-A, D25-A and D26-A:
Blocks 22 to 27 of v1.3 and v1.4.

## What was built

- **#520**
  (Blocks 22, 23, 24 and 27, against `main`) merged:
  - the test servers start with the follow-up's re-reads an hour away
    unless a test sets its own (59 tests in 13 files);
  - the kit's `commit_field` commits a typed value with one change,
    the eleven fill-and-dispatch pairs take it,
    and the idioms guard counts the old pair;
  - `make test` sets `MASSIMO_ENV_FILE=/dev/null`;
  - a test's child process lives until the test lets it go.
- **#522**
  (Blocks 25 and 26, against `main`):
  the app's unit tests order their answers through `HeldAnswer` instead of
  timing them; `run.sh` waits for no SIM the system lacks,
  and its default boot deadline grows with the host's load.

## Where the run went otherwise than the plan

- **#520 merged before Blocks 25 and 26 were in,**
  so they went into #522 of their own.
- **Block 24's premise did not hold:**
  no test reads the checkout's `.env` today,
  since each names its own settings file.
  The fix guards the next test that does not;
  a planted test showed the old recipe reading the `.env`.
- **Block 25 changed product code:**
  `Addresses.pick` took an optional `took` hook, with its fragment.
  Without it, the order of the answers still flipped in 211 of 2000 tries at a
  load of 48.
- **Block 26 measured first (D25-A).**
  Over 196 CI jobs, the 420 s were margin;
  the one CI failure was a modem that never gave a SIM.
  On the loaded host, the host took up to 76 % of the emulator's CPU and
  Android's own limits killed SystemUI again and again.
  `start the clock at the builds' end` already held,
  and `boot before building` would not help,
  since the competition is other sessions', so neither was taken.
- **Block 27's sweep** found the pattern twice more:
  `TestHelperStarterGuard`'s helper lived about 2 s,
  and a safefile test started its timer before its check.
  Each holder takes the fix in its own form; they share no code.
- **Block 23's `keep_focus`** commits with Enter, since a dispatched change
  with the focus kept still leaves the browser's own for the next blur.
- **The commits** name v1.4 for every block, the blocks being v1.3's and v1.4's.

## Found outside the plan

- **SystemUI's kill loop on a starved emulator:**
  with `hide_error_dialogs=1` (AP EmulatorRuns, D5-A), the system kills an
  ANR'd SystemUI and restarts it, and each restart can miss the limits again;
  the content providers' 10 s timeout kills it whatever that setting is.
  Weighing D5-A again is the owner's.
- **Two emulator CPUs more** (`hw.cpu.ncore=4`) would roughly double its
  share of a loaded host's CPUs; untested.
- **The radio's log** is not in `run.sh`'s device log;
  `radio.txt` covers only the case of no SIM.
- **The fill-and-dispatch guard** misses a pair with another statement
  between the fill and the dispatch.
- **On Windows the image stays held** a second after its process ended,
  likely by the virus scanner reading the new copy.
- **`tools/app-emulator/README.md`'s opening** still says its first runs in CI
  will tell how long a run takes.
