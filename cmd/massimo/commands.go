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

// The names of the server, service and dev groups' commands, likewise.
const (
	cmdServer         = "server"
	cmdServerRun      = "server run"
	cmdServerSettings = "server settings"
	cmdServerLink     = "server link"
	cmdServerMail     = "server mail"
	cmdServerBackup   = "server backup"
	cmdServerRestore  = "server restore"
	cmdServerBackups  = "server backups"
	cmdBackupsPush    = "server backups push"
	cmdBackupsPull    = "server backups pull"
	cmdBackupsKeygen  = "server backups keygen"
	cmdBackupsInspect = "server backups inspect"
	cmdBackupsDecrypt = "server backups decrypt"
	cmdService        = "service"
	cmdServiceInstall = "service install"
	cmdServiceRemove  = "service remove"
	cmdServiceUpdate  = "service update"
	cmdServiceRestart = "service restart"
	cmdDev            = "dev"
	cmdDevDecode      = "dev decode"
	cmdDevFakeCube    = "dev fakecube"
)

// oldInstallRemove is service remove's older name, a command and its flag:
// runInstall takes it, not resolve.
const oldInstallRemove = "install -remove"

// command is one command or subcommand.
type command struct {
	// name is the words after massimo, "cube status" or "store info".
	name string
	// old are the older names, which do what name does, flags and exit
	// code included, and say so in a note on stderr. They are removed in
	// the release removedIn (AP ReaderDocs, D18-C): those of 0.21's
	// renaming work in 0.21 and 0.22 and are gone in 0.23, those of 0.22's
	// in 0.22 and 0.23 and are gone in 0.24.
	old       []string
	removedIn string
	// kept are older names that units, helpers and other releases'
	// binaries call (D19-A): they work for good and never say a note.
	// frozen says the same of name itself. docs/releasing.md lists these
	// names with their flags.
	kept   []string
	frozen bool
	// summary is the command's line in massimo help, "" for none.
	summary string
	// run runs a command of the top level or of the cube, server, service
	// and dev groups; the subcommands of store, tls, user and maintenance
	// are run by their group, which takes only those the table has.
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
	sectionService     = "The service"
	sectionStore       = "The server's store"
	sectionUsers       = "Users"
	sectionMaintenance = "Maintenance mode"
	sectionServer      = "The server"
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
		{sectionServer, true}, {sectionService, true}, {sectionOther, true}, {sectionDev, true}}
}

// The pages that describe the commands the command line's page only
// lists.
const (
	docServer  = "server.md"
	docHTTPS   = "https.md"
	docInstall = "../install/linux.md#install-with-massimo-install"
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
		{name: cmdDevDecode, purpose: "Decode Cube protocol lines and print them as JSON.", acts: actsNothing, synopsis: "[file]", old: []string{"decode"}, removedIn: "0.24", summary: "decode Cube protocol lines (a file, default: stdin) and print JSON", help: "  decode [file]  decode Cube protocol lines and print JSON\n", run: runDecode},
		{name: cmdCube, section: sectionCube, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "The commands for a Cube; without one of them, protocol lines sent to a Cube.", acts: actsCube, synopsis: "[-addr <ip>] [flags] [line ...]\n<command> [flags]", run: runCubeGroup},
		{name: cmdCubeSend, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Send protocol lines to a Cube over the LAN and print the replies.", acts: actsCube, synopsis: "[-addr <ip>] [flags] [line ...]", summary: "send protocol lines to a Cube over the LAN; also as cube [line ...]", run: runCubeSend},
		{name: cmdCubeStatus, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Show every device of a Cube, its state and which rooms accept commands.", acts: actsCube, synopsis: "[-addr <ip>] [-json]", old: []string{"status"}, removedIn: "0.23", summary: "show every device, its state and which rooms accept commands", run: runStatus},
		{name: cmdCubeWatch, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Stay connected to a Cube and print state changes.", acts: actsCube, synopsis: "[-addr <ip>] [-poll 10s]", old: []string{"watch"}, removedIn: "0.23", summary: "stay connected to a Cube and print state changes", run: runWatch},
		{name: cmdCubeBackup, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN, "out": "`massimo-backup-<serial>-<time>.json`"}, purpose: "Save a Cube's configuration to a JSON or YAML file.", acts: actsCube, synopsis: "[-addr <ip>] [-out file]", old: []string{"backup"}, removedIn: "0.23", summary: "save the Cube's configuration to a JSON or YAML file", run: runBackup},
		{name: cmdCubeRestore, defaultText: map[string]string{"addr": defaultCube, "sn": defaultSN}, purpose: "Write a backup back to a Cube, only the differences, through the server here or with `-direct`.", acts: actsCube, synopsis: "-from <file> [-sn <serial>] [-addr <ip>] [-dry-run] [-yes] [-portal] [-state] [-skip groups] [-direct] [-gap <pause>]", old: []string{"restore"}, removedIn: "0.23", summary: "write a backup back to the Cube (only the differences), through the server here or with -direct", run: runRestore},
		{name: cmdCubeNetwork, defaultText: map[string]string{"addr": "with `-broadcast`, `255.255.255.255`", "dns": "as read from the Cube", "sn": defaultSN}, purpose: "Show or set a Cube's network configuration, or restart the Cube.", acts: actsCube, synopsis: "-addr <cube-ip> [-json]\n-addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]] [-dry-run] [-yes]\n-addr <cube-ip> -dhcp [-dry-run] [-yes]\n-sn <serial> -broadcast (-dhcp [-encryption] | -static ...) [-dry-run] [-yes]\n(-addr <cube-ip> [-sn <serial>] | -sn <serial> -broadcast) -reboot [-dry-run] [-yes]", old: []string{"netconfig"}, removedIn: "0.23", summary: "show or set a Cube's network configuration (static or DHCP; see its -h)", run: runNetconfig},
		{name: cmdDevFakeCube, defaultText: map[string]string{"clock": "the greeting's own date and time", "free-slots": "`0x31` in S replies, the greeting's own in the H line"}, purpose: "Behave like a Cube on the LAN, with recorded data.", acts: actsHost, synopsis: "-greeting <file> | -fixture <name> [-listen 127.0.0.1:62910]", old: []string{"fakecube"}, removedIn: "0.24", summary: "serve a recorded greeting as if it were a Cube, for tests", help: "  fakecube       behave like a Cube on the LAN, with recorded data\n", run: runFakeCube},
		{name: "discover", section: sectionCube, purpose: "List the Cubes and the Massimo servers on the local network.", acts: actsLAN, synopsis: "[-wait 3s] [-json] [-addr ip,ip]", summary: "list the Cubes on the local network (UDP broadcast)", run: runDiscover},
		{name: cmdServer, section: sectionServer, purpose: "Run the server, show its settings, link the app to it and back it up.", acts: actsStore + ", " + actsService, synopsis: "<command> [options] [args]", run: runGroup(cmdServer)},
		{name: cmdServerSettings, purpose: "Show the settings in effect, with secrets redacted.", acts: actsHost, doc: "configuration.md", old: []string{"config"}, removedIn: "0.24", summary: "show the settings in effect, with secrets redacted", help: "  settings       show the settings in effect, with secrets redacted\n", run: runConfig},
		{name: cmdServerRun, purpose: "Keep the Cubes connected, serve the web UI and the API and answer as a Cube.", acts: actsCube + ", " + actsStore + ", " + actsLAN, doc: docServer, kept: []string{"serve"}, summary: "keep the Cubes connected, serve the JSON API and act as a Cube on the LAN", help: "  run            keep the Cubes connected, serve the JSON API and act as a Cube\n", run: runServe},
		{name: "legacy", section: sectionOther, purpose: "Run the original MAX! software with filtered output.", acts: actsHost, doc: "server.md#original-software", defaultText: map[string]string{"dir": "MAX in %ProgramData% on Windows, else the current directory"}, summary: "run the original MAX! software with filtered output", run: runLegacy},
		{name: "store", section: sectionStore, purpose: "Migrate and describe the server's store, and give it a new key.", acts: actsStore, synopsis: "<command> [options] [args]", summary: "migrate or describe the server's store, massimo.db, or give it a new key (see its usage)", run: runStore},
		{name: "tls", section: sectionServer, purpose: "The certificates of the server: show them, or make new ones.", acts: actsHost, doc: docHTTPS, summary: "show the certificate serve presents and the box's CA, make a new server certificate, or write the CA's (see its usage)", run: runTLS},
		{name: cmdServerLink, purpose: "Print the link that adds this server to the Android app.", acts: actsStore, synopsis: "[-no-qr]", old: []string{"link"}, removedIn: "0.24", summary: "print the link that adds this server to the Android app, with its QR code (see its -h)", help: "  link [-no-qr]  print the link that adds this server to the Android app\n", run: runLink},
		{name: cmdServerMail, purpose: "Switch account mail off on the box.", acts: actsStore, synopsis: "off", old: []string{"mail"}, removedIn: "0.26", summary: "switch account mail off on the box (mail off)", help: "  mail off       switch account mail off on the box\n", more: mailMore, run: runMail},
		{name: "user", section: sectionUsers, purpose: "Manage the users of the server's store.", acts: actsStore, synopsis: "<command> [options] [args]", summary: "add, list, disable and enable the users of serve's store, set passwords, make API keys (see its usage)", run: runUser},
		{name: "maintenance", section: sectionMaintenance, purpose: "Shut the running server's API and keep its Cubes, and open it again.", acts: actsStore + ", " + actsService, synopsis: "<command> [options]", summary: "shut serve's API but keep its Cubes (on), open it again (off), or say which (status) (see its usage)", run: runMaintenance},
		{name: cmdService, section: sectionService, purpose: "Install the server as a service, remove, update or restart it.", acts: actsHost + ", " + actsService, synopsis: "<command> [options]", run: runGroup(cmdService)},
		{name: cmdServiceInstall, purpose: "Install the server as a service, or update it.", acts: actsHost + ", " + actsService, doc: docInstall, kept: []string{"install"}, summary: "install the server as a service (systemd), or update it", help: "  install        install the server as a service, or update it\n", run: runInstall},
		{name: cmdServiceRemove, purpose: "Stop and remove the service and the binary.", acts: actsHost + ", " + actsService, doc: docInstall, old: []string{oldInstallRemove}, removedIn: "0.24", summary: "stop and remove the service and the binary", help: "  remove         stop and remove the service and the binary\n", run: runServiceRemove},
		{name: cmdServiceUpdate, purpose: "Install the newest signed release.", acts: actsHost + ", " + actsService, doc: "updates.md", kept: []string{"update"}, summary: "install the newest signed release from GitHub (-check only looks)", help: "  update         install the newest signed release\n", run: runUpdate},
		{name: cmdServiceRestart, purpose: "Restart the installed server.", acts: actsService, doc: docServer, defaultText: map[string]string{"service": "massimo.service on Linux, the LaunchDaemon's label on macOS, massimo on Windows"}, kept: []string{"restart"}, summary: "restart the installed server (systemd, launchd, the Windows service)", help: "  restart        restart the installed server\n", run: runRestart},
		{name: "credits", section: sectionOther, purpose: "List what a build includes with each licence.", acts: actsNothing, synopsis: "[<name>]", summary: "list what a build for any platform includes with each licence, or print one's licence (credits <name>)", run: runCredits},
		{name: "version", section: sectionOther, purpose: "Print the version.", acts: actsNothing, frozen: true, summary: "print the version (also --version)", run: runVersion},
		{name: "help", section: sectionOther, purpose: "List the commands, or print a command's usage.", acts: actsNothing, synopsis: "[<command>]", summary: "this list, or a command's usage (help <command>, or <command> -h)", run: runHelp},
		{name: cmdDev, section: sectionDev, purpose: "Tools for development: decode protocol lines, or behave like a Cube.", acts: actsHost, synopsis: "<command> [options] [args]", run: runGroup(cmdDev)},

		{name: cmdServerBackup, purpose: "Write a plain copy of the store to a file, or make a server backup now.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<file>\n[-target <name>] [-label <text>]", old: []string{"store backup"}, removedIn: "0.24", summary: "make a server backup now, or write a plain copy of the store (see its -h)", run: runServerBackup, help: `  backup <file>  write a consistent copy of massimo.db, also while serve runs; plain, by hand
  backup [-target <name>] [-label <text>]
                 make a server backup now, encrypted for the server's keys, and copy it
                 to the target named, or to every target that takes it
`},
		{name: cmdServerRestore, purpose: "Restore scopes of a server backup.", acts: actsStore + ", " + actsService, synopsis: "<file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]", old: []string{"store restore"}, removedIn: "0.24", summary: "restore scopes of a server backup (see its -h)", run: runServerRestore, help: `  restore <file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]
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
		{name: cmdServerBackups, purpose: "List the server backups and their copies.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, old: []string{"store backups"}, removedIn: "0.24", synopsis: "\n<command> [options] [args]", summary: "list the server's backups; their copies, keys and files (see its -h)", run: runServerBackups, help: `  backups        the server backups, newest first, with their copies on the targets
`},
		{name: cmdBackupsPush, purpose: "Copy a server backup to a target.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<id> <target>", old: []string{"store push"}, removedIn: "0.24", run: runBackupsPush, help: `  backups push <id> <target>
                 copy a server backup to a target, from a copy that is there
`},
		{name: cmdBackupsPull, purpose: "Fetch a target's copy of a server backup.", acts: actsStore + ", " + actsService, more: "\n" + storeThroughServe, synopsis: "<id> <target>", old: []string{"store pull"}, removedIn: "0.24", run: runBackupsPull, help: `  backups pull <id> <target>
                 fetch a server backup's copy on a target to the local target, where
                 it stays until it is deleted
`},
		{name: cmdBackupsKeygen, purpose: "Make a key for the server's backups.", acts: actsHost, synopsis: "-kind pq|classic [-out <file>]", old: []string{"store keygen"}, removedIn: "0.24", run: runBackupsKeygen, help: `  backups keygen -kind pq|classic [-out <file>]
                 make a key for the server's backups: pq is post-quantum (age1pq1…,
                 about 2000 characters), classic is X25519 (age1…, 62 characters,
                 beside an ssh-ed25519 key); a server's keys are of one kind. The
                 secret key goes to <file> (mode 0600, not replaced) or to standard
                 output; the public key, which the server takes, is printed
`},
		{name: cmdBackupsInspect, purpose: "Show a server backup's manifest and signature.", acts: actsHost, synopsis: "<file>", old: []string{"store inspect"}, removedIn: "0.24", run: runBackupsInspect, help: `  backups inspect <file> a server backup's manifest, who signed it and its payload's hash,
                 read without the key
`},
		{name: cmdBackupsDecrypt, purpose: "Open a server backup into a directory.", acts: actsHost, synopsis: "<file> -key <file> -out <dir>", old: []string{"store decrypt"}, removedIn: "0.24", run: runBackupsDecrypt, help: `  backups decrypt <file> -key <file> -out <dir>
                 open a server backup with its secret key (age's, or an OpenSSH
                 ssh-ed25519 key) into <dir>, empty or new: massimo.db, identity.key
                 where the backup holds it, env and tls/; age -d -i opens it as well
`},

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
		{name: "user confirm-addresses", purpose: "Have every user confirm their e-mail address again.", acts: actsStore, synopsis: "-all [-yes]", more: userInvalidates, help: `  confirm-addresses -all [-yes]
                     every user's verified e-mail address is to be confirmed again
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
const storeThroughServe = `                 (backup, restore, backups, push and pull go through this box's
                 running serve, with MASSIMO_API_TOKEN, at the address it publishes
                 in the data directory, serve.api, else MASSIMO_LISTEN's, and only
                 where it serves this store; otherwise they act on the store, one
                 job at a time with serve's; a restore through serve restarts it)
`

// mailMore is what server mail's usage says besides its line.
const mailMore = `
off switches account mail off: the smarthost's settings and password are
kept, and a running serve sends no more mail from then on. Switch it on again
on System settings → E-mail.
`

// userInvalidates and userRoles are the paragraphs of massimo user's
// usage that its subcommands' own usage repeats.
const (
	userInvalidates = `
The four commands say what stops working, the first three how the users get back in,
and ask once.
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
// name; old is the older name it was called by where that says a note,
// else "". A name of several words is taken before a shorter one, so that
// cube followed by a known word is that subcommand, anything else a raw
// line; a flag is no word of a name.
func resolve(args []string) (c command, rest []string, old string, ok bool) {
	words := slices.Clone(args)
	if w, is := commandWords[words[0]]; is {
		words[0] = w
	}
	for n := min(len(words), 3); n > 0; n-- {
		// A word with a space would make one argument a name of two.
		if slices.ContainsFunc(words[:n], func(w string) bool { return strings.Contains(w, " ") || n > 1 && strings.HasPrefix(w, "-") }) {
			continue
		}
		name := strings.Join(words[:n], " ")
		for _, c := range commands() {
			switch {
			case c.run == nil: // run by its group, with the words after it
			case c.name == name, slices.Contains(c.kept, name):
				return c, args[n:], "", true
			case slices.Contains(c.old, name):
				return c, args[n:], name, true
			}
		}
	}
	return command{}, args[1:], "", false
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
	// install -remove, a command and its flag, answers as its own -h.
	if strings.Join(words, " ") == oldInstallRemove {
		return append(slices.Clone(words), "-h"), nil
	}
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
		return append(slices.Clone(words[:n]), rest[0]), nil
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
	group, _, _ := strings.Cut(name, " ")
	footer := ""
	switch group {
	case "store":
		footer = "\n" + dataDirUsage("store", "info")
	case cmdServer:
		if name != cmdBackupsKeygen && name != cmdBackupsInspect && name != cmdBackupsDecrypt {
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
	fmt.Fprintf(w, "\n%s%s%s%s", c.help, subHelp(name), c.more, footer)
}

// runGroup runs a group that only passes on to its commands, which the
// table runs itself: it says their names.
func runGroup(name string) func([]string) error {
	return func(args []string) error {
		usage := func(w io.Writer) {
			data, footer := "", ""
			if name == cmdServer {
				// server run makes a store, so the group says which
				// of its commands need one.
				data, footer = "[-data <dir>] ", "\n"+strings.Replace(dataDirUsage("store", "info"), "which must have a store already;",
					"where link, backup, restore and backups need a store (but keygen, inspect and decrypt);", 1)
			}
			fmt.Fprintf(w, "usage: massimo %s%s <command> [options] [args]\n\n%s%s", data, name, subHelp(name), footer)
		}
		if len(args) == 0 {
			usage(os.Stderr)
			return fmt.Errorf("%s: which command?", name)
		}
		if isHelp(args[0]) {
			usage(os.Stdout)
			return nil
		}
		usage(os.Stderr)
		return fmt.Errorf("%s: unknown command %q", name, args[0])
	}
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
set, commands connect to that running massimo server; if it does not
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
