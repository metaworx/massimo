// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// The commands by their names (AP ReaderDocs, Blocks 18 and 19): the one
// table that the dispatch, the help texts, the note on an older name and
// the hints that name a command read, so that they cannot drift apart;
// and the one way every command answers -h.

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// The Cube commands' names, as the table has them and the hint texts
// say them after "massimo ".
const (
	cmdCube        = "cube"
	cmdCubeSend    = "cube send"
	cmdCubeStatus  = "cube status"
	cmdCubeWatch   = "cube watch"
	cmdCubeBackup  = "cube backup"
	cmdCubeRestore = "cube restore"
	cmdCubeNetwork = "cube network"
)

// command is one command or subcommand.
type command struct {
	// name is the words after massimo, "cube status" or "store info".
	name string
	// old are the older names, which do what name does, flags and exit
	// code included, and say so in a note on stderr. They are removed in
	// the release removedIn (AP ReaderDocs, D18-C): those of 0.21's
	// renaming work in 0.21 and 0.22 and are gone in 0.23.
	old       []string
	removedIn string
	// frozen marks a name that units, helpers and other releases'
	// binaries call (D19-A): it works for good and never says a note.
	// docs/releasing.md lists these names with their flags.
	frozen bool
	// summary is the command's line in massimo help, "" for none.
	summary string
	// run runs a command of the top level or of the cube group; the
	// subcommands of store, tls, user and maintenance are run by their
	// group, which takes only those the table has.
	run func([]string) error
	// synopsis is what may follow the command's name, a line for each
	// form; help a subcommand's part of its group's usage, and more what
	// its own usage says besides.
	synopsis, help, more string
	// The rest is for the command line's page, docs/admin/cli.md, which
	// TestCommandReference renders and checks (AP ReaderDocs, Block 16):
	// purpose is its one line, acts what it acts on, and doc the link to
	// the page that describes it, "" for the command line's page itself.
	purpose, acts, doc string
	// section is the group of the page's overview a command of the top
	// level stands in; its subcommands stand with it.
	section string
	// defaultText replaces a flag's default in the page, by the flag's
	// name, where the default comes from a setting or from the platform:
	// the page is the same wherever it is made.
	defaultText map[string]string
}

// What a command acts on, as the command line's page says it.
const (
	actsCube    = "a Cube"
	actsStore   = "the server's store"
	actsService = "the running service"
	actsHost    = "this computer"
	actsLAN     = "the LAN"
	actsNothing = "nothing"
)

// The groups of the command line page's overview.
const (
	sectionCube        = "For a Cube"
	sectionStore       = "The server's store"
	sectionUsers       = "Users"
	sectionMaintenance = "Maintenance mode"
	sectionServer      = "The server and its service"
	sectionOther       = "Other commands"
	sectionDev         = "For development"
)

// section is one group of the overview.
type section struct {
	title string
	// acts says whether its table says what each command acts on: where
	// the title does not.
	acts bool
}

// sections are the overview's groups, in the page's order.
func sections() []section {
	return []section{{sectionCube, false}, {sectionStore, false}, {sectionUsers, false}, {sectionMaintenance, false},
		{sectionServer, true}, {sectionOther, true}, {sectionDev, true}}
}

// The pages that describe the commands the command line's page only
// lists.
const (
	docServer = "server.md"
	docHTTPS  = "https.md"
)

// newFlagSet is a command's set of flags. TestCommandReference reads the
// flags of the page's commands from the sets made here.
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	if flagSetMade != nil {
		flagSetMade(fs)
	}
	return fs
}

// flagSetMade is told each set newFlagSet makes; nil outside tests.
var flagSetMade func(*flag.FlagSet)

// commands is the table, in the order massimo help lists it.
func commands() []command {
	return []command{
		{name: "decode", section: sectionOther, purpose: "Decode Cube protocol lines and print them as JSON.", acts: actsNothing, synopsis: "[file]", summary: "decode Cube protocol lines (a file, default: stdin) and print JSON", run: runDecode},
		{name: cmdCube, section: sectionCube, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "The commands for a Cube; without one of them, protocol lines sent to a Cube.", acts: actsCube, synopsis: "[-addr <ip>] [flags] [line ...]\n<command> [flags]", run: runCubeGroup},
		{name: cmdCubeSend, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Send protocol lines to a Cube over the LAN and print the replies.", acts: actsCube, synopsis: "[-addr <ip>] [flags] [line ...]", summary: "send protocol lines to a Cube over the LAN; also as cube [line ...]", run: runCubeSend},
		{name: cmdCubeStatus, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Show every device of a Cube, its state and which rooms accept commands.", acts: actsCube, synopsis: "[-addr <ip>] [-json]", old: []string{"status"}, removedIn: "0.23", summary: "show every device, its state and which rooms accept commands", run: runStatus},
		{name: cmdCubeWatch, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Stay connected to a Cube and print state changes.", acts: actsCube, synopsis: "[-addr <ip>] [-poll 10s]", old: []string{"watch"}, removedIn: "0.23", summary: "stay connected to a Cube and print state changes", run: runWatch},
		{name: cmdCubeBackup, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN, "out": "`massimo-backup-<serial>-<time>.json`"}, purpose: "Save a Cube's configuration to a JSON or YAML file.", acts: actsCube, synopsis: "[-addr <ip>] [-out file]", old: []string{"backup"}, removedIn: "0.23", summary: "save the Cube's configuration to a JSON or YAML file", run: runBackup},
		{name: cmdCubeRestore, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Write a backup back to a Cube, only the differences, through the server here or with `-direct`.", acts: actsCube, synopsis: "-from <file> [-sn <serial>] [-addr <ip>] [-dry-run] [-yes] [-portal] [-state] [-skip groups] [-direct] [-gap <pause>]", old: []string{"restore"}, removedIn: "0.23", summary: "write a backup back to the Cube (only the differences), through the server here or with -direct", run: runRestore},
		{name: cmdCubeNetwork, defaultText: map[string]string{"addr": "with `-broadcast`, `255.255.255.255`", "dns": "as read from the Cube", "sn": defaultSN}, purpose: "Show or set a Cube's network configuration, or restart the Cube.", acts: actsCube, synopsis: "-addr <cube-ip> [-json]\n-addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]] [-dry-run] [-yes]\n-addr <cube-ip> -dhcp [-dry-run] [-yes]\n-sn <serial> -broadcast (-dhcp [-encryption] | -static ...) [-dry-run] [-yes]\n(-addr <cube-ip> [-sn <serial>] | -sn <serial> -broadcast) -reboot [-dry-run] [-yes]", old: []string{"netconfig"}, removedIn: "0.23", summary: "show or set a Cube's network configuration (static or DHCP; see its -h)", run: runNetconfig},
		{name: "fakecube", section: sectionDev, defaultText: map[string]string{"clock": "the greeting's own date and time", "free-slots": "`0x31` in S replies, the greeting's own in the H line"}, purpose: "Behave like a Cube on the LAN, with recorded data.", acts: actsHost, synopsis: "-greeting <file> | -fixture <name> [-listen 127.0.0.1:62910]", summary: "serve a recorded greeting as if it were a Cube, for tests", run: runFakeCube},
		{name: "discover", section: sectionCube, purpose: "List the Cubes and the Massimo servers on the local network.", acts: actsLAN, synopsis: "[-wait 3s] [-json] [-addr ip,ip]", summary: "list the Cubes on the local network (UDP broadcast)", run: runDiscover},
		{name: "config", section: sectionServer, purpose: "Show the settings in effect, with secrets redacted.", acts: actsHost, doc: "configuration.md", summary: "show the settings in effect, with secrets redacted", run: runConfig},
		{name: "serve", section: sectionServer, purpose: "Keep the Cubes connected, serve the web UI and the API and answer as a Cube.", acts: actsCube + ", " + actsStore + ", " + actsLAN, doc: docServer, frozen: true, summary: "keep the Cubes connected, serve the JSON API and act as a Cube on the LAN", run: runServe},
		{name: "legacy", section: sectionOther, purpose: "Run the original MAX! software with filtered output.", acts: actsHost, doc: "server.md#original-software", defaultText: map[string]string{"dir": "MAX in %ProgramData% on Windows, else the current directory"}, summary: "run the original MAX! software with filtered output", run: runLegacy},
		{name: "store", section: sectionStore, purpose: "Back up, restore, migrate and describe the server's store.", acts: actsStore, synopsis: "<command> [options] [args]", summary: "back up, migrate or describe serve's store, massimo.db; the server's backups, their keys and files (see its usage)", run: runStore},
		{name: "tls", section: sectionServer, purpose: "The certificates of the server: show them, or make new ones.", acts: actsHost, doc: docHTTPS, summary: "show the certificate serve presents and the box's CA, make a new server certificate, or write the CA's (see its usage)", run: runTLS},
		{name: "link", section: sectionServer, purpose: "Print the link that adds this server to the Android app.", acts: actsStore, synopsis: "[-no-qr]", summary: "print the link that adds this server to the Android app, with its QR code (see its -h)", run: runLink},
		{name: "user", section: sectionUsers, purpose: "Manage the users of the server's store.", acts: actsStore, synopsis: "<command> [options] [args]", summary: "add, list, disable and enable the users of serve's store, set passwords, make API keys (see its usage)", run: runUser},
		{name: "maintenance", section: sectionMaintenance, purpose: "Shut the running server's API and keep its Cubes, and open it again.", acts: actsStore + ", " + actsService, synopsis: "<command> [options]", summary: "shut serve's API but keep its Cubes (on), open it again (off), or say which (status) (see its usage)", run: runMaintenance},
		{name: "install", section: sectionServer, purpose: "Install `massimo serve` as a service, update it or remove it.", acts: actsHost + ", " + actsService, doc: "../install/linux.md#install-with-massimo-install", frozen: true, summary: "install massimo serve as a service (systemd), or update or -remove it", run: runInstall},
		{name: "update", section: sectionServer, purpose: "Install the newest signed release.", acts: actsHost + ", " + actsService, doc: "updates.md", frozen: true, summary: "install the newest signed release from GitHub (-check only looks)", run: runUpdate},
		{name: "restart", section: sectionServer, purpose: "Restart the installed server.", acts: actsService, doc: docServer, defaultText: map[string]string{"service": "massimo.service on Linux, the LaunchDaemon's label on macOS, massimo on Windows"}, frozen: true, summary: "restart the installed server (systemd, launchd, the Windows service)", run: runRestart},
		{name: "credits", section: sectionOther, purpose: "List what a build includes with each licence.", acts: actsNothing, synopsis: "[<name>]", summary: "list what a build for any platform includes with each licence, or print one's licence (credits <name>)", run: runCredits},
		{name: "version", section: sectionOther, purpose: "Print the version.", acts: actsNothing, frozen: true, summary: "print the version (also --version)", run: runVersion},
		{name: "help", section: sectionOther, purpose: "List the commands, or print a command's usage.", acts: actsNothing, synopsis: "[<command>]", summary: "this list, or a command's usage (help <command>, or <command> -h)", run: runHelp},

		{name: "store backup", purpose: "Write a plain copy of the store to a file, or make a server backup now.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<file>\n[-target <name>] [-label <text>]", help: `  backup <file>  write a consistent copy of massimo.db, also while serve runs; plain, by hand
  backup [-target <name>] [-label <text>]
                 make a server backup now, encrypted for the server's keys, and copy it
                 to the target named, or to every target that takes it
`},
		{name: "store backups", purpose: "List the server backups and their copies.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, help: `  backups        the server backups, newest first, with their copies on the targets
`},
		{name: "store push", purpose: "Copy a server backup to a target.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<id> <target>", help: `  push <id> <target>
                 copy a server backup to a target, from a copy that is there
`},
		{name: "store pull", purpose: "Fetch a target's copy of a server backup.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<id> <target>", help: `  pull <id> <target>
                 fetch a server backup's copy on a target to the local target, where
                 it stays until it is deleted
`},
		{name: "store restore", purpose: "Restore scopes of a server backup.", acts: actsStore + ", " + actsService, synopsis: "<file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]", help: `  restore <file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]
                 restore scopes of a server backup, each replaced whole, a pinned
                 backup taken first: settings, users, integrations, units, cubes or
                 cube:<serial>, apartments, history, all; -identity takes its node id and tenant
                 id, -env its env file, -tls its TLS files, each file replaced kept
                 beside as <name>.before-restore (not the key of the server's
                 own certificate); users bring the key file
                 (identity.key) with them: the backup's where it holds one, this
                 box's where it is the one the backup's record names, else the file
                 -identity-key names, without which the restore is refused; -plan
                 prints what it would do, and what the box's keys are afterwards,
                 and changes nothing; the keys are read into memory and written
                 nowhere; a backup of this box from before its key, as after
                 new-key, gives nothing that lets someone in: users, sign-in
                 and integrations only what is missing, without passwords and
                 keys, with -force and once you confirm the list at a
                 terminal; a new
                 box, without a regular user or a key, takes no backup first, and
                 through its open serve takes a file and every scope (-scope all)
` + storeThroughServe},
		{name: "store migrate", purpose: "Create the store or apply its pending migrations.", acts: actsStore, help: `  migrate        create massimo.db or apply its pending migrations, without starting serve;
                 a new one only where -data or MASSIMO_DATA names the directory
`},
		{name: "store info", purpose: "Print the store's schema version, node and row counts.", acts: actsStore, frozen: true, help: `  info           the file's schema version, node and row counts
`},
		{name: "store downgrade", purpose: "Take the store back to an older schema version.", acts: actsStore, synopsis: "-to <version>", frozen: true, help: `  downgrade -to <version>
                 take massimo.db back to what a binary for that schema version opens
                 (its store info names it), for a rollback to an older release;
                 with the service stopped, a copy massimo.db.before-downgrade-<version> first
`},
		{name: "store new-key", purpose: "Give the box a new key file in the place of a stolen one.", acts: actsStore, synopsis: "[-yes]", help: `  new-key [-yes] give the box a new key file in the place of a stolen one, with the service
                 stopped: the sealed secrets are sealed again, every password and
                 sign-in is removed, API keys stay; new CA and server certificates,
                 which the apps follow by a statement; it says what stops working
                 and asks first
`},
		{name: "store keygen", purpose: "Make a key for the server's backups.", acts: actsHost, synopsis: "-kind pq|classic [-out <file>]", help: `  keygen -kind pq|classic [-out <file>]
                 make a key for the server's backups: pq is post-quantum (age1pq1…,
                 about 2000 characters), classic is X25519 (age1…, 62 characters,
                 beside an ssh-ed25519 key); a server's keys are of one kind. The
                 secret key goes to <file> (mode 0600, not replaced) or to standard
                 output; the public key, which the server takes, is printed
`},
		{name: "store inspect", purpose: "Show a server backup's manifest and signature.", acts: actsHost, synopsis: "<file>", help: `  inspect <file> a server backup's manifest, who signed it and its payload's hash,
                 read without the key
`},
		{name: "store decrypt", purpose: "Open a server backup into a directory.", acts: actsHost, synopsis: "<file> -key <file> -out <dir>", help: `  decrypt <file> -key <file> -out <dir>
                 open a server backup with its secret key (age's, or an OpenSSH
                 ssh-ed25519 key) into <dir>, empty or new: massimo.db, identity.key
                 where the backup holds it, env and tls/; age -d -i opens it as well
`},

		{name: "tls show", purpose: "Show the certificates the server presents.", acts: actsHost, doc: docHTTPS, help: `  show         the certificates serve presents: the public one of MASSIMO_TLS (files, or for acme the one
               cached for each name of MASSIMO_TLS_NAMES) and the box's own, their names, expiry and
               fingerprint, the box's CA, its fingerprints and the names it may sign, and whom serve answers
               in plain HTTP
`},
		{name: "tls self-signed", purpose: "Make a new server certificate.", acts: actsHost, doc: docHTTPS, synopsis: "[-names <name,...>]", help: `  self-signed  make a new server certificate for the box's names, signed by the box's CA, in <data>/tls/;
               a running serve takes it up at the next connection, and a browser without
               the CA installed asks once more; the CA signs the local names and addresses and those of
               MASSIMO_LOCAL_NAMES (and of MASSIMO_TLS_NAMES with off and self-signed); a name the
               public certificate covers is that one's; a host name the service listens on
               (MASSIMO_LISTEN, set by its unit) goes in -names, which are kept for later
               certificates until -names is given again
`},
		{name: "tls ca", purpose: "Write or renew the box's CA certificate.", acts: actsHost, doc: docHTTPS, synopsis: "[-renew] [<file>]", help: `  ca           write the box's CA certificate (PEM) to <file>, or print it, to install it in a browser
  ca -renew    make the CA certificate again from the current settings alone, so that names taken
               out of them go out of it, its short name kept, and write it to <file> where one is given
`},

		{name: "user add", purpose: "Create a user.", acts: actsStore, synopsis: "<name> [-role <key>] [-display-name <text>] [-expires <time>] [-no-password | -password-stdin | -code]", more: userRoles, help: `  add <name> [-role <key>] [-display-name <text>] [-expires <time>] [-no-password | -password-stdin | -code]
                     create a user; the password is asked twice on the terminal;
                     with -code the user gets a one-time code in its place,
                     printed once, and chooses a password at the first sign-in
`},
		{name: "user list", purpose: "List the users.", acts: actsStore, help: `  list               every user, as the page shows it, with its role, state, password,
                     second factor and tokens
`},
		{name: "user passwd", purpose: "Set a user's password, or print a one-time code in its place.", acts: actsStore, synopsis: "<name> [-password-stdin | -code]", more: userRoles, help: `  passwd <name> [-password-stdin | -code]
                     set a user's password, which ends its sessions; with -code
                     remove it and print a one-time code the user signs in with
                     in its place
`},
		{name: "user rename", purpose: "Rename a user.", acts: actsStore, synopsis: "<name> <new name> [-no-password | -password-stdin]", more: userRoles, help: `  rename <name> <new name> [-no-password | -password-stdin]
                     rename a user; the password, which goes with the name,
                     is asked again, and the sessions end; API keys stay
`},
		{name: "user disable", purpose: "Refuse a user everything, keeping its rows.", acts: actsStore, synopsis: "<name>", help: `  disable <name>     refuse the user everything, keeping its rows
`},
		{name: "user enable", purpose: "Let a disabled user in again.", acts: actsStore, synopsis: "<name>", help: `  enable <name>
`},
		{name: "user totp", purpose: "Take a user's second factor away, or make a one-time code.", acts: actsStore, synopsis: "<name> off [-revoke-keys]\n<name> code", help: `  totp <name> off [-revoke-keys]
                     take the user's second factor away, which ends its sessions,
                     for a user who lost the phone and the recovery codes; prints
                     the one-time code the user signs in with beside the password,
                     and lists the API keys, which keep working unless
                     -revoke-keys removes them
  totp <name> code   a new one-time code for a user without a second factor,
                     in place of any it had
`},
		{name: "user token", purpose: "Create an API key for a user.", acts: actsStore, synopsis: "<name> -label <text>", help: `  token <name> -label <text>
                     create an API key for the user and print it once
`},
		{name: "user tokens", purpose: "List a user's sessions and API keys, with their ids.", acts: actsStore, synopsis: "<name>", help: `  tokens <name>      the user's live sessions and keys with their ids
`},
		{name: "user revoke", purpose: "Revoke a user's sessions and API keys.", acts: actsStore, synopsis: "<name> [<token id>]", help: `  revoke <name> [<token id>]
                     revoke one session or key of the user (the id of tokens), or every one,
                     with the keys a revoked key made, and theirs
`},
		{name: "user end-sessions", purpose: "End every user's sessions.", acts: actsStore, synopsis: "-all [-yes]", more: userInvalidates, help: `  end-sessions -all [-yes]
                     end every user's sessions
`},
		{name: "user remove-passwords", purpose: "Remove every user's password.", acts: actsStore, synopsis: "-all [-yes]", more: userInvalidates, help: `  remove-passwords -all [-yes]
                     end every session, remove every user's password and open one-time codes,
                     and print a one-time code for each enabled owner
`},
		{name: "user end-keys", purpose: "End every session, password and API key.", acts: actsStore, synopsis: "-all [-yes]", more: "\n\"Both\" is what end-sessions and remove-passwords do." + userInvalidates, help: `  end-keys -all [-yes]
                     both, and end every API key but the settings file's (MASSIMO_API_TOKEN)
`},
		{name: "user added", purpose: "List what was added or changed since a time.", acts: actsStore, synopsis: "-since <time>", help: `  added -since <time>
                     list the users, API keys, linked accounts, second factors and changes of
                     who gets in since an RFC 3339 time (2026-01-02T15:04:05Z) or a date
                     (2026-01-02, from local midnight); it changes nothing
`},

		{name: "maintenance on", purpose: "Turn maintenance mode on.", acts: actsStore + ", " + actsService, synopsis: "[-user <name>] [-proxies keep]", help: `  on [-user <name>] [-proxies keep]
              shut the API: every request is answered 503 maintenance, but from
              a session of the maintenance key, printed once, which lets one
              user in until the mode ends (-user; default the first enabled
              owner), and from the settings file's key on the box itself.
              Sessions and API keys are refused, not ended. On again while on
              makes a new key and ends the sessions of the one before.
              The running server ends every event stream but those of the
              maintenance key, and closes its proxies with their discovery
              replies, within a few seconds; -proxies keep leaves proxies
              and discovery open
`},
		{name: "maintenance off", purpose: "Turn maintenance mode off.", acts: actsStore + ", " + actsService, help: `  off         open the API again and end the maintenance key's sessions
`},
		{name: "maintenance status", purpose: "Say whether maintenance mode is on.", acts: actsStore, help: `  status      whether the mode is on, since when and by whom
`},
	}
}

// storeThroughServe is the paragraph of massimo store's usage on the
// commands that go through a running serve, which the usage of each of
// them says.
const storeThroughServe = `                 (backup, backups, push, pull and restore go through this box's
                 running serve, with MASSIMO_API_TOKEN, at the address it publishes
                 in the data directory, serve.api, else MASSIMO_LISTEN's, and only
                 where it serves this store; otherwise they act on the store, one
                 job at a time with serve's; a restore through serve restarts it)
`

// userInvalidates and userRoles are the paragraphs of massimo user's
// usage that its subcommands' own usage repeats.
const (
	userInvalidates = `
The three commands say what stops working and how the users get back in, and ask once.
`
	userRoles = `
The roles are owner, manager, operator, guest, viewer, integration and the
ones created through the API (viewer when -role is absent); -expires takes
an RFC 3339 time, the end of a guest. -password-stdin reads the password
from the first line of standard input, for scripts. A new password has 8
to 64 characters and contains no name of the user's or the host's, nor
massimo or maxcube, whatever the case (a name of 4 letters or more); 15
or a few words are better. A password set before stays valid, but rename
asks for one again: give a new one there where the old one is shorter or
holds the new name, or -no-password, which leaves the user with its keys
only.
`
)

// The defaults the command line's page shows for flags whose default the
// flag set does not hold: the setting and the search that fill them.
const (
	defaultSN   = "`MASSIMO_CUBE_SN`"
	defaultCube = "see [Which Cube](#which-cube)"
)

// lookup is the command of that name; false where the table has none.
func lookup(name string) (command, bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// commandWords are the other words that mean a command of the top level.
var commandWords = map[string]string{
	"--version": "version", "-v": "version", "-V": "version",
	"-h": "help", "-help": "help", "--help": "help",
}

// resolve finds the command args start with, and the words after its
// name; old is the older name it was called by, "" for its own. cube
// followed by a known word is that subcommand, anything else a raw line.
func resolve(args []string) (c command, rest []string, old string, ok bool) {
	word, rest := args[0], args[1:]
	if w, is := commandWords[word]; is {
		word = w
	}
	// A subcommand's name has a space, so that no single word means one.
	if strings.Contains(word, " ") {
		return command{}, rest, "", false
	}
	for _, c := range commands() {
		if slices.Contains(c.old, word) {
			return c, rest, word, true
		}
	}
	if word == cmdCube && len(rest) > 0 {
		if sub, is := lookup(cmdCube + " " + rest[0]); is {
			return sub, rest[1:], "", true
		}
	}
	c, ok = lookup(word)
	return c, rest, "", ok && c.run != nil
}

// helpForm turns "help <command>" into "<command> -h", which is how the
// command is then run: the two print the same and end the same way. The
// line is made of the command's name alone, so that no word after it is
// read as a flag or a flag's value: help runs nothing. A word left over
// is refused, with the error returned beside the command's own -h; a
// group is run with a word it does not know, which it refuses itself
// before anything.
func helpForm(args []string) ([]string, error) {
	if len(args) < 2 || !isHelp(args[0]) {
		return args, nil
	}
	words := args[1:]
	cmd, rest, _, ok := resolve(words)
	if !ok {
		return words[:1], nil // main says the command is unknown
	}
	name, n := cmd.name, len(words)-len(rest)
	group := subHelp(cmd.name) != ""
	if len(rest) > 0 {
		if sub, is := lookup(cmd.name + " " + rest[0]); is && group {
			name, n, rest, group = sub.name, n+1, rest[1:], false
		}
	}
	form := append(slices.Clone(words[:n]), "-h")
	switch {
	case len(rest) == 0:
		return form, nil
	case group && !strings.HasPrefix(rest[0], "-") && !isHelp(rest[0]):
		return []string{words[0], rest[0]}, nil
	}
	return form, unexpectedArgument(name, rest[0])
}

// oldNameNote is the line on stderr for a command called by an older
// name.
func oldNameNote(old, name string) string {
	return fmt.Sprintf("note: %q is now %q", "massimo "+old, "massimo "+name)
}

// parseFlags is fs.Parse with the one help form of every command: -h
// prints the usage, fs.Usage, on standard output and returns
// flag.ErrHelp, which ends with 0; a mistake prints it on standard error
// with what is wrong and returns the error. fs.Usage writes to
// fs.Output().
func parseFlags(fs *flag.FlagSet, args []string) error {
	return parseFlagsTo(fs, args, os.Stdout, os.Stderr)
}

// parseFlagsTo is parseFlags with the two streams given.
func parseFlagsTo(fs *flag.FlagSet, args []string, out, errOut io.Writer) error {
	usage := fs.Usage
	fs.Usage = func() {}
	fs.SetOutput(errOut)
	err := fs.Parse(args)
	fs.Usage = usage
	switch {
	case errors.Is(err, flag.ErrHelp):
		fs.SetOutput(out)
		usage()
		fs.SetOutput(errOut)
	case err != nil:
		usage()
	}
	return err
}

// isHelp reports whether a group's word asks for its usage.
func isHelp(word string) bool { return word == "help" || commandWords[word] == "help" }

// subUsage writes a subcommand's own usage to w: its part of the group's
// usage, what that says of it besides, and the group's footer.
func subUsage(w io.Writer, name string) {
	c, _ := lookup(name)
	group, sub, _ := strings.Cut(name, " ")
	footer := ""
	switch group {
	case "store":
		if sub != "keygen" && sub != "inspect" && sub != "decrypt" {
			footer = "\n" + dataDirUsage("store", "info")
		}
	case "tls":
		footer = "\n" + dataDirUsage("tls", "show")
	case "user":
		footer = "\n" + dataDirUsage("user", "add", "anna", "-role", "operator")
	case "maintenance":
		footer = "\n" + dataDirUsage("maintenance", "on")
	}
	lead := "usage:"
	for _, form := range strings.Split(c.synopsis, "\n") {
		fmt.Fprintln(w, strings.TrimRight(lead+" massimo [-data <dir>] "+name+" "+form, " "))
		lead = "      "
	}
	fmt.Fprintf(w, "\n%s%s%s", c.help, c.more, footer)
}

// subHelp are the parts of a group's subcommands, in the table's order.
func subHelp(group string) string {
	var b strings.Builder
	for _, c := range commands() {
		if strings.HasPrefix(c.name, group+" ") {
			b.WriteString(c.help)
		}
	}
	return b.String()
}

// unexpectedArgument refuses a word a command takes none for.
func unexpectedArgument(cmd, arg string) error {
	return fmt.Errorf("%s: unexpected argument %q", cmd, arg)
}

// runVersion is massimo version.
func runVersion(args []string) error {
	fs := newFlagSet("version")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), "usage: massimo version\n\nPrint the version (also --version).\n")
	}
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	fmt.Println(versionString())
	return nil
}

// runHelp is massimo help without a command; with one, helpForm has made
// it the command's -h.
func runHelp([]string) error {
	usage(os.Stdout)
	return nil
}

// usageHead is what massimo help says before the list of the commands.
const usageHead = `usage: massimo [-env <file> | -no-env] [-data <dir>] [-sn <serial>] [-log-level <level>] [-show-hidden] [-direct | -no-direct] <command> [args]

Settings are read from the
environment, or from a .env file in the current directory (KEY=VALUE lines;
override the path with -env or MASSIMO_ENV_FILE; -no-env reads none). Keep
that file out of git. On Linux and macOS the service user, which owns
/etc/massimo/env, reads that file alone and keeps its data in
/var/lib/massimo, from any directory, unless -env, -no-env or
MASSIMO_ENV_FILE say otherwise.
Several Cubes: put the serial into the variable names
(MASSIMO_CUBE_KEQ0123456_ADDRESS) and pick one with -sn or
MASSIMO_CUBE_SN; with -sn and no address the Cube is discovered on the
LAN. Devices in room 255 (the parking room for devices that never
report) and those in MASSIMO_CUBE_<SN>_IGNORE are hidden everywhere;
-show-hidden (older names -show-ghosts, -no-ignore) shows and touches
them for this run. With -addr, the serial the Cube reports selects its
key. -addr defaults to MASSIMO_CUBE_ADDRESS. With MASSIMO_CUBE_<SN>_PROXY
set, commands connect to that running massimo serve; if it does not
answer within two seconds they warn and connect to the Cube itself,
which takes the Cube's only connection while serve is away. -no-direct
makes that an error instead; -direct skips the proxy and connects to the
Cube itself even when the proxy answers. -addr wins over both.
-log-level debug, info, warn or error (or MASSIMO_LOG_LEVEL; default
info) is the level the commands log at, also after serve's name.

serve keeps the Cubes and its settings in massimo.db in the data directory
(-data, MASSIMO_DATA, the service user's /var/lib/massimo, else the current
directory); after its first start
the file's _ADDRESS, _NAME, _PROXY, _PROXY_SERIAL and _IGNORE lines only
add Cubes the store does not know. The other commands keep reading them.

commands:
`

// usage writes massimo's usage, with the table's commands, to w.
func usage(w io.Writer) {
	fmt.Fprint(w, usageHead)
	for _, c := range commands() {
		if c.summary != "" {
			fmt.Fprintf(w, "  %-15s %s\n", c.name, c.summary)
		}
	}
}
