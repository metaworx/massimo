// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/server"
)

func runInstall(args []string) error {
	fs := newFlagSet(cmdServiceInstall)
	settings := fs.String("settings", "", "copy this settings `file` (a .env) as the service's settings when there are none yet")
	noHelper := fs.Bool("no-update-helper", false, "leave out the update helper (Linux and macOS: its units or LaunchDaemon; Windows: the service's -update-request; the Debian package: its path unit disabled); the web UI then cannot start updates")
	rebootHelper := fs.Bool("reboot-helper", false, "Linux and macOS: install the root helper that reboots the computer when the web UI asks (massimo-reboot.path and .service, the LaunchDaemon "+install.RebootLabel+"); the server offers the reboot once MASSIMO_REBOOT=on is in its settings; kept by later installs")
	noRebootHelper := fs.Bool("no-reboot-helper", false, "take the reboot helper out again")
	noStart := fs.Bool("no-start", false, "enable the service without starting it")
	listen := fs.String("listen", "", "serve the API and web UI on this `address`, such as :80 (default :8099; kept by later installs)")
	tlsMode := fs.String("tls", "", "the `mode` of the public certificate beside the box's own: files for -tls-cert and -tls-key, acme, or off for none; self-signed has the box's own alone and the update helper check it over https://; written into the settings and kept by later installs (default: what the settings say)")
	tlsCert := fs.String("tls-cert", "", "the certificate `file` to install beside the settings for -tls files: PEM, the chain after the server's certificate")
	tlsKey := fs.String("tls-key", "", "its private key `file`, PEM")
	tlsNames := fs.String("tls-names", "", "with -tls acme, the DNS name the public certificate is for; with -tls off and self-signed, `names` and addresses of the box's own certificate, as -local-names, which a later install keeps and moves into "+env.LocalNames+" with -tls files or acme; comma-separated")
	localNames := fs.String("local-names", "", "`names` and addresses the box's own certificate holds besides the box's own, in every mode of -tls, comma-separated: sets "+env.LocalNames+" in the settings, kept by later installs; off takes it out")
	acmeEmail := fs.String("acme-email", "", "with -tls acme, the account's contact `address`")
	acmeDirectory := fs.String("acme-directory", "", "with -tls acme, the CA's directory `URL`, such as Let's Encrypt's staging one, https://acme-staging-v02.api.letsencrypt.org/directory, for a first try (default: Let's Encrypt's)")
	tlsHTTP := fs.String("tls-http", "", "with -tls acme, also listen on this plain `address`, such as :80, for the HTTP-01 challenge and the redirect to https://<name>:443/, the port a router forwards")
	acmeDNSHook := fs.String("acme-dns-hook", "", "with -tls acme, get the certificate by the DNS-01 challenge through this `executable`, given by its absolute path (packaging/acme-dns-hooks/), readable and executable by the service user; no port, wildcards allowed")
	keyInBackups := fs.Bool("key-in-backups", false, "put the key file, identity.key, into the server's backups: sets MASSIMO_KEY_IN_BACKUPS=on in the settings, kept by later installs; without it a backup holds no key file and an install says so")
	noKeyInBackups := fs.Bool("no-key-in-backups", false, "take MASSIMO_KEY_IN_BACKUPS out of the settings again")
	plainHTTP := fs.String("plain-http", "", "the callers answered in plain HTTP beside this computer and the trusted proxies, `addresses` and CIDRs separated by commas, or all: sets "+env.PlainHTTP+" in the settings, kept by later installs; off takes it out")
	dryRun := fs.Bool("dry-run", false, "only show what would be done")
	// -remove and -purge are install -remove, the older name of massimo
	// service remove, which goes in 0.24: no help of install shows them.
	remove := fs.Bool("remove", false, "")
	purge := fs.Bool("purge", false, "")
	root := fs.String("root", "", "Linux and macOS: install below this `directory` instead of / and run no commands (for images and tests)")
	fs.Usage = func() {
		if *remove {
			removeUsage(fs.Output(), removeFlags(new(string), new(bool), new(bool)))
			return
		}
		win := install.WindowsPaths("", "")
		fmt.Fprintf(fs.Output(), `usage: massimo service install [-settings <.env>] [-listen <addr>] [-tls-cert <pem> -tls-key <pem> | -tls self-signed [-tls-names <list>] | -tls acme -tls-names <name> [-acme-email <addr>] [-acme-directory <url>] [-tls-http :80 | -acme-dns-hook <script>]] [-local-names <list>|off] [-no-update-helper] [-reboot-helper | -no-reboot-helper] [-key-in-backups | -no-key-in-backups] [-plain-http <list>|all|off] [-no-start] [-dry-run]

Install this binary and the server as a service, or update both when
run again (existing settings are kept). With -tls-cert and -tls-key the
files are copied beside the settings, owned by the service user, and
MASSIMO_TLS, MASSIMO_TLS_CERT and MASSIMO_TLS_KEY are set in the settings,
so the service serves https:// (and the update helper checks it there);
The server's port always speaks TLS, with a certificate for the box's
names that its own CA signs, which browsers warn about once per
device until the CA is installed (compare the fingerprint of the log, or
of massimo tls show); -tls self-signed says that this certificate is
what the server is used with; -tls acme has it get one from Let's
Encrypt for a DNS name that resolves to this box, with the router
forwarding port 443 to the service (-tls-http :80 adds the HTTP-01
challenge on port 80; -acme-dns-hook <script> takes the DNS-01 challenge
instead, with no port and wildcards); -tls off drops the public
certificate again. Run the service once with -hsts 0 first, or browsers
refuse http://, and a certificate they do not trust, for a year.

-local-names names further names and addresses of the box's own
certificate, whatever -tls says.

Plain HTTP on the same port is answered to this computer and to the
proxies of MASSIMO_TRUSTED_PROXIES alone; -plain-http names others.

- Linux with systemd: the binary as %s, the user _massimo, %s,
  the units massimo.service and the update helper
  massimo-update.path/.service, with -reboot-helper the reboot helper
  massimo-reboot.path/.service; the logrotate file an older install
  wrote is removed; a unit edited by hand is kept as .bak. On a box
  with the Debian package only the settings, the listen address and
  the package's update and reboot helpers, enabled or disabled. Needs
  root.
- Windows: the binary as %s, settings and log in %s
  (SYSTEM and Administrators only), the service "massimo" (automatic
  start, restarted on failure) and a firewall rule for private and
  domain networks; the server starts the update helper itself when the
  web UI asks for an update, and reboots the computer itself, needing
  no helper. Needs an administrator prompt.
- macOS: the binary as %s, the hidden user %s, %s, the
  LaunchDaemons %s and the update helper %s, with
  -reboot-helper the reboot helper %s, in %s, loaded with
  launchctl. Needs root.

See docs/install/overview.md.

`, install.BinPath, install.EnvPath, win.Bin, win.DataDir,
			install.BinPath, install.DarwinUser, install.EnvPath, install.Label, install.HelperLabel, install.RebootLabel, install.DaemonDir)
		printFlagsBut(fs, "remove", "purge")
	}
	err := parseFlags(fs, args)
	if *remove {
		fmt.Fprintln(os.Stderr, oldNameNote(oldInstallRemove, cmdServiceRemove))
	}
	if err != nil {
		return err
	}
	if *remove && fs.NArg() > 0 {
		return unexpectedArgument(cmdServiceRemove, fs.Arg(0))
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	if *purge && !*remove {
		return errors.New("-purge is for removing: massimo service remove -purge")
	}
	if *rebootHelper && *noRebootHelper {
		return errors.New("-reboot-helper and -no-reboot-helper exclude each other")
	}
	if *keyInBackups && *noKeyInBackups {
		return errors.New("-key-in-backups and -no-key-in-backups exclude each other")
	}
	if _, err := server.ParsePlainHTTP(*plainHTTP); err != nil {
		return fmt.Errorf("%w; nothing was written", err)
	}
	o := install.Options{Root: *root, Settings: *settings, NoUpdateHelper: *noHelper, RebootHelper: *rebootHelper, NoRebootHelper: *noRebootHelper, KeyInBackups: *keyInBackups, NoKeyInBackups: *noKeyInBackups, PlainHTTP: *plainHTTP, LocalNames: *localNames, NoStart: *noStart, DryRun: *dryRun, Listen: *listen, TLS: *tlsMode, TLSCert: *tlsCert, TLSKey: *tlsKey, TLSNames: *tlsNames, ACMEEmail: *acmeEmail, ACMEDirectory: *acmeDirectory, TLSHTTP: *tlsHTTP, ACMEDNSHook: *acmeDNSHook, StartChecks: installChecks}
	if *remove {
		return removeService(o, *purge)
	}
	switch runtime.GOOS {
	case "linux":
		return install.Install(o)
	case "windows":
		if *root != "" {
			return errors.New("-root is for Linux and macOS")
		}
		if *rebootHelper {
			fmt.Printf("Windows needs no reboot helper: the service reboots the computer itself once MASSIMO_REBOOT=on is in %s\n", install.WindowsPaths(os.Getenv("ProgramFiles"), os.Getenv("ProgramData")).Env)
		}
		return install.InstallWindows(o)
	case "darwin":
		return install.InstallDarwin(o)
	default:
		return fmt.Errorf("install does not support %s", runtime.GOOS)
	}
}

// removeFlags are the flags of massimo service remove.
func removeFlags(root *string, dryRun, purge *bool) *flag.FlagSet {
	fs := newFlagSet(cmdServiceRemove)
	fs.BoolVar(purge, "purge", false, "also delete the settings, the logs, the store, the key file and the local backups in the data directory; a local backup target elsewhere stays (Linux and macOS: the service user goes too)")
	fs.BoolVar(dryRun, "dry-run", false, "only show what would be done")
	fs.StringVar(root, "root", "", "Linux and macOS: remove below this `directory` instead of / and run no commands (for images and tests)")
	return fs
}

// removeUsage writes the usage of massimo service remove to w.
func removeUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprint(w, "usage: massimo service remove [-purge] [-dry-run]\n\nStop and remove the service and the binary; the settings, the store, the logs\nand the service user stay without -purge.\n\n")
	fs.SetOutput(w)
	fs.PrintDefaults()
}

// printFlagsBut is fs.PrintDefaults without the flags named.
func printFlagsBut(fs *flag.FlagSet, hidden ...string) {
	// A set of its own, not newFlagSet's, which the command line's page
	// reads.
	var shown flag.FlagSet
	fs.VisitAll(func(f *flag.Flag) {
		if !slices.Contains(hidden, f.Name) {
			shown.Var(f.Value, f.Name, f.Usage)
			shown.Lookup(f.Name).DefValue = f.DefValue
		}
	})
	shown.SetOutput(fs.Output())
	shown.PrintDefaults()
}

// runServiceRemove is massimo service remove.
func runServiceRemove(args []string) error {
	var root string
	var dryRun, purge bool
	fs := removeFlags(&root, &dryRun, &purge)
	fs.Usage = func() { removeUsage(fs.Output(), fs) }
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	return removeService(install.Options{Root: root, DryRun: dryRun, StartChecks: installChecks}, purge)
}

// removeService stops and removes the service and the binary.
func removeService(o install.Options, purge bool) error {
	switch runtime.GOOS {
	case "linux":
		return install.Remove(o, purge)
	case "windows":
		if o.Root != "" {
			return errors.New("-root is for Linux and macOS")
		}
		return install.RemoveWindows(o, purge)
	case "darwin":
		return install.RemoveDarwin(o, purge)
	default:
		return fmt.Errorf("install does not support %s", runtime.GOOS)
	}
}
