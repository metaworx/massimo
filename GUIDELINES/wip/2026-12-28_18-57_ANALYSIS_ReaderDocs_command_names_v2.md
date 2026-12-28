# ANALYSIS ReaderDocs: the names of the commands

Written 2026-12-28 for the owner's question of that day
on the names of the `massimo` commands.
AP ReaderDocs rests on it.
This second version adds what was decided after the first:
D24 to D28, and their effect on the table of D17-E.

Read against `origin/main` of that day,
with the `maintenance` command and the new `user` subcommands.
Only help and usage output was run, with no network and no Cube.
"From code" means read, not run.

The naming schemes are named by words
and lettered as the options of D17, and nowhere else:

| Option | Scheme |
|---|---|
| D17-A | the `cube` group |
| D17-B | names stay |
| D17-C | the colliding pair only |
| D17-D | noun first |
| D17-E | in two steps |

The owner took D17-E.
The sections up to "Who depends on today's names"
describe the commands as they were before any change.

## 1. Summary

**The questions first.**
There is one page about the command line, `docs/admin/cli.md`.
It is written by hand.
It is not generated from `massimo help`, and nothing checks that the two agree.
The help itself is also written by hand;
only the flag lists of some commands are printed from the code.

**What is wrong.**

- The top level mixes commands for a Cube, for the server's store,
  for the running service and for developers, without saying which is which.
- `backup`/`restore` act on a Cube,
  `store backup`/`store restore` on the server.
- Help behaves in several different ways.
- Two faults are worse than the names:
  `massimo serve -h` prints the API token (N7),
  and several commands silently ignore extra arguments (N2).

**What was recommended** was D17-A,
with the two faults fixed whatever is decided about names,
the names that programs call never renamed,
and the renaming done before the command reference is generated.

## 2. Inventory

### 2.1 Global options

Before the command name:
`-env <file>`, `-no-env`, `-data <dir>`, `-sn <serial>`, `-log-level <level>`,
`-show-hidden`, `-direct`, `-no-direct`.
`-show-ghosts` and `-no-ignore` are hidden older names of `-show-hidden`.
`-sn` is also accepted after `cube`, `watch`, `status`, `backup`, `restore`,
`netconfig`, `config` and `serve`.

### 2.2 Commands

"Help" says whether `massimo help` lists the command.
Documents: cli, server, https, config = the files of `docs/admin/`;
pkg = `packaging/README.md`.

| Command | Flags and arguments | Acts on | Help | Described in |
|---|---|---|---|---|
| `decode` | `[file]` | nothing (reads lines) | yes | **no document** |
| `cube` | `-addr -wait -quiet -portal -sn [line…]` | Cube, raw lines | yes | **no section**; a mention in `docs/start.md` |
| `watch` | `-addr -poll -sn` | Cube | yes | cli |
| `status` | `-addr -json -sn` | Cube | yes | cli |
| `backup` | `-addr -out -yaml -sn` | Cube → file | yes | cli |
| `restore` | `-addr -from -dry-run -yes -portal -state -skip -gap -sn` | file → Cube | yes | cli |
| `fakecube` (developer) | `-greeting -fixture -listen -control` and 11 more | a local port | yes | cli |
| `discover` | `-wait -json -addr` | LAN: Cubes and servers | yes | cli |
| `netconfig` | `-addr -static -gateway -netmask -dns -dhcp -broadcast -encryption -reboot -dry-run -yes -json -sn` | Cube's network setup | yes | cli |
| `config` | `-sn` | settings on this computer | yes | config |
| `serve` | 46 flags, one hidden (`-app-contract-min`) | runs the service | yes | server |
| `legacy` (developer) | `-java -dir -out -all -width` | the original software | yes | server |
| `store backup` | `<file>`, or `-target -label` | server's store | yes, as `store` | cli |
| `store backups`, `push`, `pull` | `<id> <target>` | server backups | as `store` | cli |
| `store restore` | `<file\|id> -scope -key -identity -identity-key -env -tls -force -plan` | server's store | as `store` | cli |
| `store migrate`, `info`, `downgrade`, `new-key` | `-to`, `-yes` | store | as `store` | cli, `docs/store.md` |
| `store keygen`, `inspect`, `decrypt` | `-kind -out -key` | backup and key files, no store | as `store` | cli |
| `tls show`, `self-signed`, `ca` | `-names`, `-renew [file]` | certificates in the data directory | yes, as `tls` | https |
| `link` | `-no-qr` | reads the store | yes | cli |
| `user add`, `list`, `passwd`, `rename`, `disable`, `enable`, `totp`, `token`, `tokens`, `revoke` | per subcommand | store | yes, as `user` | cli |
| `user end-sessions`, `remove-passwords`, `end-keys`, `added` (`origin/main`) | `-all -yes`, `-since` | store | as `user` | cli, "Maintenance mode" (`origin/main`) |
| `maintenance on`, `off`, `status` (`origin/main`) | `-user -proxies` | store, followed by the running service | yes | cli |
| `install` | 24 flags, `-remove -purge` among them | this host's installation | yes | pkg |
| `update` | `-check -channel -version -rollback -binary -restart -health -health-timeout -request -status -yes -force -no-backup` | network, binary, service | yes | pkg |
| `restart` | `-service` | the service | yes | server, pkg |
| `credits` | `[name]` | nothing | yes | cli |
| `version`, `--version`, `-v`, `-V` | | nothing | `version`, `--version` | mentions only |
| `help`, `-h`, `--help` | | nothing | no | cli |

Internal use, not hidden: `update -request`, which the update helper runs.

`cli.md` introduces its list as "the ones useful today".
The commands are described in five documents.

## 3. Findings

### 3.1 Two backup and restore pairs (N1)

| | Cube | Server |
|---|---|---|
| Make | `backup -out <file>` | `store backup <file>` (plain copy) or `store backup` (encrypted, to targets) |
| Restore | `restore -from <file>` | `store restore <file\|id> -key <file> -scope <list>` |
| Try first | `-dry-run` | `-plan` |

- Nothing in `backup` or `restore` says "Cube".
- `store backup` is two different things, told apart by one argument.
- `store restore` takes a server backup, not the plain copy
  that `store backup <file>` writes (from code and usage).

### 3.2 Extra arguments are silently ignored (N2)

From code: `backup`, `restore`, `watch`, `status`, `config`, `update`,
`install`, `discover` and `legacy` do not check what is left over.
Go's parser also stops at the first such word,
so **every flag after it is dropped**.

- `massimo backup mybackup.yaml` writes a file of the default name instead.
- `massimo install remove` installs.
- `massimo install remove -dry-run` installs for real.
- `massimo update <tag>` goes for the newest release, after asking.
- From code: `decode` reads its first file and ignores a second,
  `tls show` takes no look at what follows it, and `version` ignores it.

Run: `config junk` and `version junk` end with 0.
The others were not run, since they act.
The check is missing from `maint/0.17` to `maint/0.20` as well
(read in the code of each line, not run).

### 3.3 Verbs, nouns, and no grouping (N3)

- Verbs:
  `decode watch status backup restore discover serve install update restart`.
- Nouns that group: `store tls user maintenance`.
- Nouns that do something else: `cube` (sends raw lines), `config` (shows),
  `link` (prints), `credits`.
- "Show me" has many words: `status`, `info`, `show`, `list`, `backups`,
  `tokens`, `config`.
- `status` is the Cube's state, `maintenance status` the server's,
  and there is no command for the server's state.

### 3.4 Names that do not say what they act on (N4)

| Name | A newcomer expects | It does |
|---|---|---|
| `config` | the Cube's configuration, or a way to set | shows this computer's settings |
| `status` | the server's state | asks a Cube |
| `watch` | the server's log | follows a Cube |
| `link` | a radio or device link | prints the Android app's link and QR code |
| `netconfig` | the server's network | the Cube's network |
| `legacy` | old commands | starts the original software |
| `cube` | a group of Cube commands | sends protocol lines |
| `restart` vs `serve` | two halves of one thing | restarts the installed service; `serve` runs a new server |
| `install -remove` | `uninstall` | the removal |

`restart` and `install` do not say "service" or "this computer".

### 3.5 Flags that mean different things (N5)

| Flag | Meanings |
|---|---|
| `-addr` | a Cube's address; `serve`: serve this one Cube without the store; `discover`: a list of IPs to ask; `netconfig -broadcast`: the broadcast target |
| `-out` | `backup`: the backup; `legacy`: the output log; `keygen`: the secret key; `decrypt`: a directory |
| `-env` | global: the settings file; `store restore`: a switch |
| `-tls` | `serve`, `install`: a mode; `store restore`: a switch |
| `-restart` | `update`: a service's name; `serve`: `auto\|exit\|off`; `restart` itself calls it `-service` |
| `-proxy` | `serve`: where to answer as a Cube; setting `…_PROXY`: the server a command connects to |
| input file | `restore -from`; `store restore <file>`; `decode [file]` |
| key file | `-key` (backup's secret key), `-identity-key` (box's key), `-tls-key` (certificate's) |
| `-names` | `tls self-signed`; `serve` and `install` say `-local-names` |

`store new-key` (the box's key file) and `store keygen` (a backup key)
sit side by side and are easy to confuse.

### 3.6 Help, usage and exit codes (N6)

| Typed | Result |
|---|---|
| `massimo help`, `-h`, `--help` | top list on **stderr**, exit 0 (`\| less` shows nothing) |
| `massimo` alone, unknown command | top list, exit 2 |
| `massimo help backup` | the top list; the word is ignored |
| `massimo backup -h` and most others | usage, then `error: flag: help requested`, exit 1 |
| `massimo store -h`, `store help`, `user -h` | usage, exit 0 |
| `massimo store info -h`, `user add -h` | the whole group's usage, exit 1 |
| `massimo tls -h`, `tls help` | `error: tls: unknown command`, exit 1 |
| `massimo tls show -h` | runs `show`, exit 0 |
| `massimo version -h` | prints the version |
| `massimo decode -h` | tries to open a file named `-h` |
| `store`, `user`, `tls` alone | usage, exit 1 (not 2) |

`store` and `user` subcommands have no help of their own.
`cube` takes flags after its arguments, `watch` or `backup` do not.
`-data` works only before the command:
`store info -data <dir>` fails as an undefined flag.

### 3.7 `serve -h` prints secrets, a fault to fix regardless (N7)

`massimo serve -h` prints the values in effect as flag defaults.
Run with a dummy value: `-token … (default "<the token>")`.
The settings file is read first,
so `massimo serve -h` as the service user would show the service's real token
(from code; `config` redacts it).
The same `-token` line is on `maint/0.17` to `maint/0.20`.
A help text pasted into a bug report or a generated document would carry it.

### 3.8 Documents and code are not tied together (N8)

Help texts exist in four forms:
the top list, printed flag lists,
whole hand-written blocks (`store`, `user`, `tls`, `netconfig`)
and hint strings in code and in six languages.
No check compares `cli.md` with any of them.

## 4. Who depends on today's names

### 4.1 Called by a program (breaking these breaks boxes)

| Caller | Calls |
|---|---|
| systemd unit | `-env -data serve -listen -log -update-request` |
| systemd and Debian update units | `update -request -status [-restart] -health` |
| launchd plists | `serve …`, `update -request … -restart … -health` |
| Windows service arguments, stored by `install` | `-env -data serve -listen -log [-update-request -update-status]` |
| Windows server, starting its helpers | `update -request …`, `restart -service` |
| Homebrew formula and brew helper | `-env -data serve …`, `update -request …` |
| update, checking the new binary | `version`, and reads its second word |
| update and rollback, **running another release's binary** | `store info` (reads its `this binary: N)` line), `store downgrade -to` |
| CI workflows | `install`, `update -rollback`, `fakecube`, `tls show`, `version` |
| `tools/store-fixture` | builds old releases and runs their commands |

The callers pass flags with these words, which are part of the contract:
`serve -listen -log -update-request -update-status`,
`update -request -status -restart -health`,
`restart -service` and `store downgrade -to`;
of `store info` they read the schema version from its text.
No program on a box was found to call `install`:
people and CI do.

`massimo update` replaces the binary only.
The units on disk keep the old words until `install` or the package replaces them.
So a new binary meets old units,
and after a rollback an old binary meets whatever units are there.

The Android app runs no command; it links the server as a library.
No script parses the output of the Cube commands,
as far as the repository shows.

### 4.2 Shown to people

- Web UI hints in six languages: `store`, `user`, `install`, `update`,
  `restart`, `discover`.
- The web UI builds a `massimo netconfig …` line for a Cube
  outside the box's networks (`internal/server/ui/home.js`),
  and its copy button's label says "netconfig" in six languages.
  No other hint names `cube`, `status`, `watch`, `backup` or `restore`.
- Code hints: the owner line of `install` and the Debian postinstall
  (`user add`), `store` and `user` examples.
- `packaging/site/` (the public site): `serve`, `update`, `user add`,
  `install`, `discover`.
- `packaging/app-host/`: `link`.
- `packaging/README.md` names `status`.

### 4.3 Text matches per command

Matches of `massimo <command>` in tracked files,
counted before `maintenance` and the new `user` subcommands were read.
Changelogs, plans and SQL files left out.
A lower bound: wrapped lines and commands built in code are missed.

| Command | Docs | Code | UI texts | Packaging | Tests, CI, other | Total |
|---|---|---|---|---|---|---|
| `serve` | 51 | 23 | 0 | 16 | 14 | 104 |
| `install` | 37 | 29 | 30 | 59 | 33 | 188 |
| `user` | 75 | 24 | 12 | 18 | 41 | 170 |
| `store` | 42 | 32 | 24 | 6 | 8 | 112 |
| `update` | 32 | 18 | 12 | 25 | 20 | 107 |
| `tls` | 41 | 23 | 0 | 6 | 29 | 99 |
| `discover` | 21 | 9 | 6 | 2 | 14 | 52 |
| `config` | 16 | 12 | 0 | 2 | 14 | 44 |
| `restart` | 9 | 8 | 12 | 2 | 4 | 35 |
| `netconfig` | 16 | 8 | 0 | 0 | 6 | 30 |
| `fakecube` | 9 | 4 | 0 | 0 | 10 | 23 |
| `credits` | 7 | 6 | 0 | 0 | 9 | 22 |
| `link` | 7 | 5 | 0 | 4 | 2 | 18 |
| `restore` | 9 | 2 | 0 | 0 | 1 | 12 |
| `status` | 4 | 2 | 0 | 3 | 0 | 9 |
| `backup` | 5 | 1 | 0 | 0 | 3 | 9 |
| `cube` | 3 | 3 | 0 | 0 | 0 | 6 |
| `watch` | 3 | 1 | 0 | 0 | 0 | 4 |

### 4.4 Release lines and the site

- 0.20 is frozen.
  A rename goes into `main` (0.21).
- `maint/0.17` to `maint/0.20` keep the old names.
  They have `docs/server.md` alone, not `docs/admin/`.
- A fix there that merges up may bring old names into `main`'s documents.
  With aliases that is harmless until the old names go.
- Documents built per release match their binary.
  The pages of `packaging/site/` are published from `main` (not re-checked
  here), so they must not use a new name before a release has it.
  D17-A and step one of D17-E rename no command they name.

`tools/store-fixture` runs `fakecube`, `serve` and `user`
on binaries of older releases,
which know the old words only.

## 5. Schemes

In every scheme with renames:

- The old name stays an alias that does the same, flags included.
- It prints one line on stderr,
  such as `note: "massimo restore" is now "massimo cube restore"`.
  stdout and `-json` output do not change.
- `help` and the documents show the new names only.

### 5.1 The `cube` group (D17-A)

| Old | New |
|---|---|
| `cube [line…]` | `cube send [line…]`; `cube [line…]` stays |
| `status` | `cube status` |
| `watch` | `cube watch` |
| `backup` | `cube backup` |
| `restore` | `cube restore` |
| `netconfig` | `cube network` |

Every other command keeps its name.
`discover` stays at the top: it finds Cubes and servers.

- **Gain:**
  the two pairs read as `cube backup` and `store backup`.
  Every Cube command is in one place, one help page.
- **Cost:**
  about 70 matches, no unit,
  the web UI's `netconfig` line and its label.
- **Dispatch:**
  `cube` followed by a known word is that subcommand,
  anything else is a raw line, as today.
  A raw line has `:` as its second character, so the two cannot collide.
  Flags go after the subcommand (`cube status -addr …`);
  `cube -addr … status` stays the raw form and errors.
- **Upgrade:**
  nothing on a box changes.
  Scripts keep working.
- **Rollback:**
  a script using a new name fails on 0.20.
  There `cube backup` opens the Cube's connection, prints the greeting,
  then refuses `backup` as no protocol line and sends nothing (from code).
  The other new names behave the same way.
  That takes the Cube's only connection for some seconds.
- **Release:**
  0.21.

### 5.2 Names stay (D17-B)

No name changes.
The top help is grouped under headings (Cube, server, this computer, developer).
The lines say "the Cube's" or "the server's".
N2, N6 and N7 are fixed.

- **Gain:**
  no break, no rollback question.
- **Cost:**
  help texts and `cli.md`.
- **Loses:**
  `restore` and `store restore` stay.
- Could even go into 0.20 as fixes.

### 5.3 The colliding pair only (D17-C)

| Old | New |
|---|---|
| `backup` | `cube backup` |
| `restore` | `cube restore` |
| `cube [line…]` | unchanged, plus `cube send` |

Every other command keeps its name.

- **Gain:**
  removes the owner's example.
- **Cost:**
  about 21 matches.
- **Loses:**
  `status`, `watch`, `netconfig` still do not say "Cube",
  and `cube` is half a group.
- Compatibility and rollback as under D17-A. 0.21.

### 5.4 Noun first (D17-D)

| Today | Under D17-D |
|---|---|
| `decode [file]` | `dev decode [file]` |
| `cube [line…]` | `cube send [line…]`; bare form stays |
| `watch` | `cube watch` |
| `status` | `cube status` |
| `backup` | `cube backup` |
| `restore` | `cube restore` |
| `fakecube` | `dev fakecube` |
| `discover` | `cube discover` |
| `netconfig` | `cube network` |
| `config` | `server settings` |
| `serve` | `server run` |
| `legacy` | `dev legacy` |
| `store backup <file>` | `store backup <file>` |
| `store backup` | `store backup` |
| `store backups` | `store backups` |
| `store push` | `store push` |
| `store pull` | `store pull` |
| `store restore` | `store restore` |
| `store migrate` | `store migrate` |
| `store info` | `store info` |
| `store downgrade` | `store downgrade` |
| `store new-key` | `store new-key` |
| `store keygen` | `store keygen` |
| `store inspect` | `store inspect` |
| `store decrypt` | `store decrypt` |
| `tls show` | `tls show` |
| `tls self-signed` | `tls self-signed` |
| `tls ca` | `tls ca` |
| `link` | `server link` |
| `user add` | `user add` |
| `user list` | `user list` |
| `user passwd` | `user passwd` |
| `user rename` | `user rename` |
| `user disable` | `user disable` |
| `user enable` | `user enable` |
| `user totp` | `user totp` |
| `user token` | `user token` |
| `user tokens` | `user tokens` |
| `user revoke` | `user revoke` |
| `user end-sessions` | `user end-sessions` |
| `user remove-passwords` | `user remove-passwords` |
| `user end-keys` | `user end-keys` |
| `user added` | `user added` |
| `maintenance on` | `maintenance on` |
| `maintenance off` | `maintenance off` |
| `maintenance status` | `maintenance status` |
| `install` | `service install` |
| `install -remove` | `service remove` |
| `update` | `service update` |
| `restart` | `service restart` |
| `credits` | `credits` |
| `version` | `version` |
| `help` | `help` |

- **Gain:**
  one rule.
- **Cost:**
  about 650 matches, translated hints in six languages, all units, the formula,
  the Windows arguments, the public site.
- **Compatibility:**
  `serve`, `update`, `restart` and `install` must stay as aliases **for good**,
  since old units call them.
  Units written with new names do not start after a rollback to 0.20.
  So units would keep the old words, and the two names live on side by side.
- **Release:**
  0.22 at the earliest, in several pieces.

### 5.5 In two steps (D17-E)

Step one is the `cube` group of D17-A, in 0.21.
Step two, in 0.22, renames the rest noun first,
but `discover` stays at the top
and `legacy` keeps its name there (D23):
it is not a developer's command only,
since it is also how someone runs the original software beside Massimo.

The last column says what becomes of the old name.
It holds the releases of D18-C: two minor releases, then removed.
The server's backup commands move in step two by D24-D,
and `install -remove` goes in 0.24 by D27-B.

| Today | After step one, 0.21 | After step two, 0.22 | Old name |
|---|---|---|---|
| `decode [file]` | `decode [file]` | `dev decode [file]` | removed in 0.24 |
| `cube [line…]` | `cube send [line…]`; bare form stays | `cube send [line…]`; bare form stays | - |
| `watch` | `cube watch` | `cube watch` | removed in 0.23 |
| `status` | `cube status` | `cube status` | removed in 0.23 |
| `backup` | `cube backup` | `cube backup` | removed in 0.23 |
| `restore` | `cube restore` | `cube restore` | removed in 0.23 |
| `fakecube` | `fakecube` | `dev fakecube` | removed in 0.24 |
| `discover` | `discover` | `discover` | - |
| `netconfig` | `cube network` | `cube network` | removed in 0.23 |
| `config` | `config` | `server settings` | removed in 0.24 |
| `serve` | `serve` | `server run` | stays for good |
| `legacy` | `legacy` | `legacy` | - |
| `store backup <file>` | `store backup <file>` | `server backup <file>` | removed in 0.24 |
| `store backup` | `store backup` | `server backup` | removed in 0.24 |
| `store backups` | `store backups` | `server backups` | removed in 0.24 |
| `store push` | `store push` | `server backups push` | removed in 0.24 |
| `store pull` | `store pull` | `server backups pull` | removed in 0.24 |
| `store restore` | `store restore` | `server restore` | removed in 0.24 |
| `store migrate` | `store migrate` | `store migrate` | - |
| `store info` | `store info` | `store info` | - |
| `store downgrade` | `store downgrade` | `store downgrade` | - |
| `store new-key` | `store new-key` | `store new-key` | - |
| `store keygen` | `store keygen` | `server backups keygen` | removed in 0.24 |
| `store inspect` | `store inspect` | `server backups inspect` | removed in 0.24 |
| `store decrypt` | `store decrypt` | `server backups decrypt` | removed in 0.24 |
| `tls show` | `tls show` | `tls show` | - |
| `tls self-signed` | `tls self-signed` | `tls self-signed` | - |
| `tls ca` | `tls ca` | `tls ca` | - |
| `link` | `link` | `server link` | removed in 0.24 |
| `user add` | `user add` | `user add` | - |
| `user list` | `user list` | `user list` | - |
| `user passwd` | `user passwd` | `user passwd` | - |
| `user rename` | `user rename` | `user rename` | - |
| `user disable` | `user disable` | `user disable` | - |
| `user enable` | `user enable` | `user enable` | - |
| `user totp` | `user totp` | `user totp` | - |
| `user token` | `user token` | `user token` | - |
| `user tokens` | `user tokens` | `user tokens` | - |
| `user revoke` | `user revoke` | `user revoke` | - |
| `user end-sessions` | `user end-sessions` | `user end-sessions` | - |
| `user remove-passwords` | `user remove-passwords` | `user remove-passwords` | - |
| `user end-keys` | `user end-keys` | `user end-keys` | - |
| `user added` | `user added` | `user added` | - |
| `maintenance on` | `maintenance on` | `maintenance on` | - |
| `maintenance off` | `maintenance off` | `maintenance off` | - |
| `maintenance status` | `maintenance status` | `maintenance status` | - |
| `install` | `install` | `service install` | stays for good |
| `install -remove` | `install -remove` | `service remove` | removed in 0.24 |
| `update` | `update` | `service update` | stays for good |
| `restart` | `restart` | `service restart` | stays for good |
| `credits` | `credits` | `credits` | - |
| `version` | `version` | `version` | - |
| `help` | `help` | `help` | - |

- **Gain:**
  the owner's example goes in 0.21;
  the rule holds for the rest one release later.
- **Cost:**
  step one as D17-A;
  step two touches the hints in six languages, the site and the documents.
  The units and helpers keep their words.
- **Compatibility:**
  `serve`, `update`, `restart` and `install` keep two names for good.

## 6. Risks

- **R1.**
  A unit with a new name and an older binary does not start: unknown command,
  exit 2.
  Rule: units, service arguments and helpers never use a new name.
- **R2.**
  `update` and rollback run `store info` and `store downgrade` on a binary of
  another release and read its text.
  Renaming them, or rewording that line, breaks rollback.
- **R3.**
  `serve` prints no alias notice; its stderr is the log.
  The same holds for any name a unit calls.
- **R4.**
  The Windows service keeps its arguments until `install` runs again (unverified
  on a Windows box).
- **R5.**
  Homebrew renders its service from the formula of the release,
  so binary and arguments should move together (unverified).
- **R6.**
  An alias must be decided in one place, or help, hints and aliases drift apart.

## 7. What a renaming means for the generated reference

- Decide the names first.
  Otherwise the block, its check and `cli.md` are written twice.
- The reference shows the new names,
  with one short table of old names.
- The check of commands in the documents (the plan's Block 15)
  has to know which old names are still accepted.
- Help output today depends on the platform,
  on the binary's path (examples in `store`, `user`,
  `tls`) and on the environment (N7).
  Generation needs one platform, a fixed path and an empty environment.
- The frozen names of §4.1 should be marked as such.

## 8. Decisions

The options as they were offered, and what the owner took on 2026-12-28.

**D17. Which naming scheme?** Taken: **D17-E.**

- D17-A: the `cube` group (was recommended).
- D17-B: names stay.
- D17-C: the colliding pair only.
- D17-D: noun first.
- D17-E: in two steps, D17-A in 0.21 and the rest noun first in 0.22.

**D18. How long do old names work?** Taken: **D18-C.**

- D18-A: until 1.0, with the notice (was recommended).
- D18-B: for good, without a notice.
- D18-C: two minor releases, then removed.

**D19. Are the names a program calls frozen?** Taken: **D19-A.**

- D19-A: yes, written down and held by a test:
  they are a contract between releases.
- D19-B: renaming allowed with permanent aliases:
  works forward, not after a rollback.

**D20. What happens to N7, N2 and N6?** Taken: **D20-A.**

- D20-A: N7 and N2 as fixes of their own now,
  from the lowest line that takes fixes; N6 with the renaming.
- D20-B: all with the renaming on `main`.
- D20-C: leave them; the generated reference then works around N7.

**D21. Order of renaming and generated reference?** Taken: **D21-A.**

- D21-A: rename first, then generate.
- D21-B: reference first, redone after the renaming.

**D23. Does `legacy` go under a developer group?** Taken: **no.**
It keeps its name and stays at the top level.

**D24. Where do the server's backup commands go in step two?**
Taken: **D24-D**, the owner's own.

- D24-A: `store` stays a top-level group with all its commands
  (was recommended).
- D24-B: `server backup`, `server restore` and the like as new names,
  with `store …` kept.
- D24-C: `store` stays; `keygen`, `inspect` and `decrypt`,
  which act on files, move to a group of their own.
- D24-D: the server's backups move to `server`,
  `store` keeps the database commands,
  and the files get their own words under `server backups`.
  A backup sits with the thing it is taken of,
  so `cube backup` and `server backup` are a pair.

**D25. Where does the fix of N2 and N7 start?** Taken: **D25-B.**

- D25-A: N7 from `maint/0.17`, N2 from `maint/0.20` (was recommended).
- D25-B: both from `maint/0.17`, in one pull request.

**D26. The label "the netconfig line".** Taken: **D26-A.**

- D26-A: the six labels say "the network line".
- D26-B: keep the labels.

**D27. Does `install -remove` ever go?** Taken: **D27-B.**

- D27-A: it stays for good with `install` (was recommended).
- D27-B: it goes in 0.24, as the other old names do.

**D28. Who removes the old names?** Taken: **D28-A.**

- D28-A: two roadmap items, written when the plan retires.
- D28-B: two more blocks of the plan.

## 9. Not verified

- Windows service, Homebrew and launchd behaviour: from files and code only.
- The effects of N2 other than `config` and `version`: from code, not run.
- Rollback behaviour of new names on 0.20: from code, not run.
- That no program on a box calls `install`: searched in the tree, not run.
- Which scripts users have of their own.
