# NOTE ReaderDocs v1.4: blocks 11, 16, 17 and 18 as run

## Deviations

- **Block 17 is wider than its list.**
  `serve -h` printed the path of the TLS key as it printed the API token;
  both are fixed.
  `tls self-signed` ignored left-over arguments too and refuses them now.
  `tls show -h` prints the usage, where it printed the certificate.
- **Block 11 keeps three installed files as they were.**
  The comments of two systemd path units and of the reboot job for launchd
  still cite `packaging/README.md`:
  `massimo install` compares installed units byte for byte,
  and a changed comment alone would have replaced them on a box.
  The cited headings keep their "Moved to" lines.
- **Block 11: the platform pages say some things at two depths,**
  a short path first and the full section below.
  Only whole repeats were removed.
- **Block 18 freezes two more flags,** `serve -log-process-format`
  and `serve -proxy`, because the launchd job and the formula pass them,
  and the refusal text of a store that is too new, which a rollback reads.
- **Block 18: `massimo help <command>` takes no further word.**
  The first build added `-h` after all words, and a trailing flag
  that takes a value could run the command; the review found it.
  A flag before a `cube` subcommand is refused before the connection.
- **Block 18's exit codes of help changed:**
  `help <unknown>` ends with 2, `massimo -help` and `tls help` with 0,
  and a word starting with `-` after `decode` or `store push <id>`
  is an unknown flag.
- **Block 16 has no "has flags" field.**
  Every command but `help` is called with `-h`,
  so that a flag added to a command without flags cannot go unnoticed.
- **Block 16's overview is by group,** not in the table's order,
  and `massimo help` keeps its order.
- **Block 16 changes the site's tables:**
  a flag that opens a table row stays whole.
  At 390 px more tables scroll sideways in exchange.
- **Block 16's check is three steps** at the end of the Guidelines job:
  module download, build and run.
  Only the run's failure names `make cli-docs`.
  The module download has no retry wrapper,
  since the rule on that wrapper is another plan's decision.
- **Block 16 rewords more than planned.**
  Against the page before it, 83 of 174 pieces are word for word;
  the pull request lists the rest.
  Every flag names its value in `-h`; `duration` flags keep the type word.

## Findings left open

- **Seen in Block 17 and left, each older than it:**
  `config` and `tls show` print the TLS key's path in their `tls:` line;
  `serve -token= <value>` repeats the typed value in its error;
  `cube` sends a line before it refuses a later unknown flag.
- **`docs/releasing.md` and `docs/admin/updates.md`** both describe
  the flavours and the channels.
- **`docs/admin/cli.md`:** "Through the running serve" and the paragraphs
  on passwords are still long.
- **The check of the command line's page does not read** backtick
  substitution, HTML, indented code inside a list,
  and what follows `exec`, `if`, `!`, `doas` or `sudo --user <name>`;
  it refuses `{push,pull}`, `-- -x` and a flag named alone
  that no command has.
- **The owner of `feat/apartments` has the word through the session
  "CI queue" only:** a new command needs its entry in
  `cmd/massimo/commands.go` and its section in `docs/admin/cli.md`.
- **Unverified for want of a platform or hardware:**
  the Windows service, its helpers and the launchd jobs after an update;
  `sudo` with a real service user; Homebrew;
  the page as GitHub and other browsers show it;
  the French, Italian, Dutch and Polish label "the network line";
  anything on a real Cube.
  The macOS job found no runner on the runs of Blocks 17, 18 and its
  second run; it ran on the upward merges of Block 17.
