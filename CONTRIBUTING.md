# Contributing

The conventions of this repository are written for people and agents alike:
the [project contract](GUIDELINES/README.md) holds them,
and [AGENTS.md](AGENTS.md) carries the same contract with the rules for agents.
This page says where to start; where it and the contract differ,
the contract holds.

## Building

Git, make and Go 1.26 or later:

```bash
git clone --recurse-submodules https://github.com/metaworx/massimo.git
cd massimo
make
```

`make` runs the tests and builds `./massimo`.
The other targets are in [Building from source](docs/install/source.md).
Everything runs against the fake Cube (`massimo dev fakecube`), without hardware
([Working on it](GUIDELINES/README.md#working-on-it)).

## Testing

[Testing](docs/testing.md) is the front page of the tests:
every suite and how it runs, and what to read before writing a test.
Which suites and checks a change needs before its pull request,
the contract says ("Project Facts", the test gate and the lint command).
Tests run with `MASSIMO_ENV_FILE=/dev/null` or against the fake Cube,
so that no real hardware is reached.

## Where the documents live

- [The list of documents](docs/fragments/_documents.md),
  which `README.md`'s "Documentation" and the site are made from:
  a new document under `docs/` is listed there.
- Installing: `docs/install/`; running the server: `docs/admin/`.
- In the command line's page, `docs/admin/cli.md`,
  the parts between `BEGIN GENERATED` and `END GENERATED` comments
  are made from the program:
  after a change to a command or a flag, run `make cli-docs`.
  A new command also needs its entry in `cmd/massimo/commands.go`,
  and its heading, the two comments and its text in the page;
  `go test ./cmd/massimo/` says what is missing.
- A `massimo` command in a shell's fenced block of any other document
  must name a command and flags the program has;
  `go test ./cmd/massimo/` names the file and line of one that does not,
  in the forms `docs/testing.md` lists ("The suites").
- A picture a document names is committed.
  Those of `docs/screenshots/` are taken by `make ui-screenshots`
  (`tools/ui-test/README.md`, "Screenshots");
  `python3 tools/doccheck/links.py` says what is missing.
- The Linux install blocks are run against the last release
  by `tools/install-test/test.sh`, with Docker;
  a new block of `docs/install/linux.md` or `debian.md`,
  or of a fragment of theirs that `blocks.py` reads,
  (fenced as `bash`, `sh`, `shell`, `console` or unmarked)
  has its entry in `tools/install-test/blocks.py`,
  and a changed block that no scenario runs a new digest there;
  `python3 tools/doccheck/links.py` says which, without Docker.
- Documents move with the code: which document a change touches,
  the contract says ("Documents move with the code").

## Proposing a change

- Develop on `main` through pull requests, which the owner merges.
  A fix goes to the lowest release line whose code has the fault (the contract,
  "Branches and pull requests").
- Commit summaries are `type(component): headline`,
  and commits are signed
  (the contract, "Project Facts", has the whole form,
  an agent's `Assisted-by` line included).
- A change to a shipped path carries a CHANGELOG entry,
  a file of its own under `CHANGELOG.d/` (the contract, "Project Facts").
- `README.md`'s "Documentation" is generated:
  after a change to the list of documents,
  run `GUIDELINES/shared/tools/sync-docs.sh`.
- No keys, tokens, real device names or real Cube serials in code, tests,
  documents or commit messages (the contract, "Secrets and identities").
