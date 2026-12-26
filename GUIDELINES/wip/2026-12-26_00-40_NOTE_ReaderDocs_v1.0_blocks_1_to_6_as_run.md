# NOTE ReaderDocs v1.0: blocks 1 to 6 as run

## Decisions

- **S1-A.** The owner's clean-up for S1 was done before the roadmap's
  item 13 left (the owner, 2026-12-25).
- **D7-B.** `Homepage` and `Documentation=` name `https://massimo.metaworx.ch/`;
  `go.metaworx.ch` gets no address (the owner, 2026-12-26).
  A box installed before keeps the old line until its package is upgraded
  or `massimo install` writes its units again.
- **D13-B.** The stubs of `docs/ui.md` and `docs/user-manual.md` are kept for good
  (the owner, 2026-12-26).
  Blocks 12 and 13 therefore add no roadmap item for their removal.
- **D3-A, D5-A, D6-A, D8-A, D10-A, D11-A and D12-A** are taken as recommended
  (the owner, 2026-12-26); D3-A stays the owner's own step.
- **D14-A. Block 5 is the 0.19 pull request alone.**
  T6 and X3, which exist since 0.20 only, stay with the session "AppPages",
  whose own change corrects them on `maint/0.20`.
  This plan opens nothing for `maint/0.20` (the owner, 2026-12-25).

## Deviations

- **The upward merge is not this plan's.**
  The session "Organize and plan the LeftOpen analyses" makes one merge
  of `maint/0.19` upward, after all six blocks are in.
  It has this plan's notes on which side's text is kept.
- **Block 6, step 3:** on `maint/0.20` no picture differs.
  Taken again from that tree with the port of the committed set,
  57 of 59 are the committed ones pixel for pixel,
  and the two log pictures differ by the run's timing alone.
  On `main` the comparison is still to make.
- **A second pull request into `maint/0.20`,** after the upward merge,
  corrects what only that line has:
  the privacy page's "a phone or browser" for push,
  and four menu paths in `docs/app.md`, `docs/user-manual.md`
  and `docs/update-windows.md`.
- **Block 4 is wider than T4.**
  "System settings → Software", "→ Maintenance" and "→ System info"
  were wrong on 0.19 at about twenty places, the OpenAPI descriptions,
  `packaging/env.template` and the `serve` help among them;
  all are corrected as the same fault.
- **Block 3 is wider than I4.**
  The `massimo tls …` commands of `README.md` and `docs/server.md`
  name the service user too, with a form for each platform.
- **Block 2 also** adds `identity.key` to `.gitignore`.

## Findings left open

- **`docs/roadmap.md`:** the error texts of item 8 and some clauses of item 12
  have shipped as well; they are outside T14.
- **The screenshot run** (`tools/ui-test/screenshots.py`):
  its fixed machine answer leaves out the processor count,
  the redirect address in System settings follows the run's port,
  and the log's lines of one time, and the row of the first automatic backup,
  change between runs.
  They belong to K5.
- **Wording:** a comment in `app/core/core.go` places the three intervals
  under System settings,
  and the capability list of System settings says "thermostats"
  where the contract asks for RT or WT.
- **`docs/images/`:** one picture that only the Windows test report names
  is still copied to the site.
- **Unverified for want of a platform:** every Windows command of Block 3,
  the macOS and Homebrew forms, a whole store downgrade between two releases,
  and "Install by hand" under systemd.
  The macOS job of Block 4's run found no runner,
  so the changed Homebrew formula has not run on a Mac.
- **The app host's page** changes on its host
  only when the owner publishes it.
