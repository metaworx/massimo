// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo user: the users of serve's store from the command line
// (docs/store.md section 6, "The commands"). It opens the store
// directly, beside a running server thanks to WAL, and takes -data like
// serve; for the service it runs as the service user. The audit records
// what it does with no user and the remote "cli".

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"

	"golang.org/x/term"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// stdin, stdout and stderr are the command's streams, replaced by the
// tests.
var (
	stdin  io.Reader = os.Stdin
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func userUsage() {
	fmt.Fprint(os.Stderr, `usage: massimo [-data <dir>] user <command> [options] [args]

  add <name> [-role <key>] [-display-name <text>] [-expires <time>] [-no-password | -password-stdin | -code]
                     create a user; the password is asked twice on the terminal;
                     with -code the user gets a one-time code in its place,
                     printed once, and chooses a password at the first sign-in
  list               every user, as the page shows it, with its role, state, password,
                     second factor and tokens
  passwd <name> [-password-stdin | -code]
                     set a user's password, which ends its sessions; with -code
                     remove it and print a one-time code the user signs in with
                     in its place
  rename <name> <new name> [-no-password | -password-stdin]
                     rename a user; the password, which goes with the name,
                     is asked again, and the sessions end; API keys stay
  disable <name>     refuse the user everything, keeping its rows
  enable <name>
  totp <name> off [-revoke-keys]
                     take the user's second factor away, which ends its sessions,
                     for a user who lost the phone and the recovery codes; prints
                     the one-time code the user signs in with beside the password,
                     and lists the API keys, which keep working unless
                     -revoke-keys removes them
  totp <name> code   a new one-time code for a user without a second factor,
                     in place of any it had
  token <name> -label <text>
                     create an API key for the user and print it once
  tokens <name>      the user's live sessions and keys with their ids
  revoke <name> [<token id>]
                     revoke one session or key of the user (the id of tokens), or every one,
                     with the keys a revoked key made, and theirs
  end-sessions -all [-yes]
                     end every user's sessions
  remove-passwords -all [-addresses-before <date> | -no-reset-by-mail] [-yes]
                     end every session, remove every user's password and open one-time codes,
                     and print a one-time code for each enabled owner; who lost a password can
                     reset it by mail with an address confirmed more than 30 days before, or
                     before the date given, or not at all
  end-keys -all [-addresses-before <date> | -no-reset-by-mail] [-yes]
                     both, and end every API key but the settings file's (MASSIMO_API_TOKEN)
  confirm-addresses -all [-yes]
                     every user's verified e-mail address is to be confirmed again
  added -since <time>
                     list the users, API keys, linked accounts, second factors and changes of
                     who gets in since an RFC 3339 time (2026-01-02T15:04:05Z) or a date
                     (2026-01-02, from local midnight); it changes nothing

The four commands say what stops working, the first three how the users get back in,
and ask once.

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
`+dataDirUsage("user", "add", "anna", "-role", "operator"))
}

// runUser handles massimo user. Each command checks its flags and
// arguments before it opens the store, which creates the store with its
// keys, so that its help and a mistake leave nothing behind.
func runUser(args []string) error {
	if len(args) == 0 {
		userUsage()
		return errors.New("user: which command?")
	}
	u := &userCmd{ctx: context.Background(), args: append([]string{"user"}, args...)}
	defer u.close()
	switch args[0] {
	case "add":
		return u.add(args[1:])
	case "list":
		return u.list(args[1:])
	case "passwd":
		return u.passwd(args[1:])
	case "rename":
		return u.rename(args[1:])
	case "disable", "enable":
		return u.setDisabled(args[1:], args[0] == "disable")
	case "totp":
		return u.totp(args[1:])
	case "token":
		return u.token(args[1:])
	case "tokens":
		return u.tokens(args[1:])
	case "revoke":
		return u.revoke(args[1:])
	case "end-sessions", "remove-passwords", "end-keys":
		return u.invalidate(args[0], args[1:])
	case "confirm-addresses":
		return u.confirmAddresses(args[1:])
	case "added":
		return u.added(args[1:])
	case "help", "-h", "--help":
		userUsage()
		return nil
	}
	userUsage()
	return fmt.Errorf("user: unknown command %q", args[0])
}

type userCmd struct {
	ctx  context.Context
	args []string     // the command line from "user" on, for the hints
	st   *store.Store // nil until open
}

// open opens the store in the data directory, once the command's
// arguments are good: never a new one in a directory nobody named
// (checkStoreDir), and with a warning where it is not the service's.
func (u *userCmd) open() error {
	if err := checkStoreDir(u.args...); err != nil {
		return fmt.Errorf("%s: %w", strings.Join(u.args[:min(2, len(u.args))], " "), err)
	}
	logger, err := newLogger(os.Stderr)
	if err != nil {
		return err
	}
	if u.st, err = store.Open(dataDir(), store.Options{Version: versionString(), Logger: logger}); err != nil {
		return err
	}
	warnOtherStore(stderr, u.file(), u.args...)
	return nil
}

// file is the store's file as an absolute path.
func (u *userCmd) file() string {
	if f, err := filepath.Abs(u.st.File()); err == nil {
		return f
	}
	return u.st.File()
}

// where ends a change's line with the store it was written to.
func (u *userCmd) where() string { return " (store " + u.file() + ")" }

// close closes the store if the command opened it.
func (u *userCmd) close() {
	if u.st != nil {
		u.st.Close()
	}
}

// mailResolver asks DNS where a new name's domain takes mail; the tests
// give a fake one.
var mailResolver store.MailResolver = net.DefaultResolver

// checkName holds a name that is to be made to auth.user_names, as the
// server does: its form, and with email_mx its domain, looked up.
func (u *userCmd) checkName(name string) error {
	level, err := u.st.CheckNewName(u.ctx, name)
	if errors.Is(err, store.ErrNameNotEmail) {
		return fmt.Errorf("%w; the setting %s asks for one", err, store.UserNamesKey)
	}
	if err != nil {
		return err
	}
	return store.LookupNameDomain(u.ctx, mailResolver, level, store.NormalName(name), nil)
}

// shellName is a user's name as a command line takes it: a name may hold
// an apostrophe, which a shell reads as the start of a quotation.
func shellName(name string) string {
	if strings.Contains(name, "'") {
		return `"` + name + `"`
	}
	return name
}

// flags parses a subcommand's flags, which may come before or after the
// name: "user add anna -role operator" and "user add -role operator anna".
func (u *userCmd) flags(cmd string, args []string, fs *flag.FlagSet) ([]string, error) {
	fs.Usage = userUsage
	var names []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) > 0 {
			names = append(names, args[0])
			args = args[1:]
		}
	}
	return names, nil
}

// admin is the changes of users that the command line shares with the
// phone's own server (internal/server, useradmin.go), over the store opened here.
func (u *userCmd) admin() server.UserAdmin {
	host, _ := hostName()
	return server.UserAdmin{Store: u.st, Host: host, Warn: func(what string, err error) {
		fmt.Fprintf(stderr, "warning: %s: %v\n", what, err)
	}}
}

// audit writes the audit row of a command and, on success, the change's
// line of the log (server.UserAdmin.Audit).
func (u *userCmd) audit(action, target string, detail map[string]any, err error) {
	u.admin().Audit(u.ctx, action, target, detail, err)
}

// hostName is the host's name, the server's name a new password must not
// contain (password.HostWord); the tests give it a fixed one (TestMain),
// so that none reads the machine's.
var hostName = os.Hostname

// readPassword asks for a new password twice on the terminal, or reads
// it from standard input with -password-stdin, and holds it to the rule
// of internal/password; names are the user's names, which the rule
// checks it against with the host's name (AP PasswordRules, D50-A).
// MASSIMO_COMMON_PASSWORDS=off takes a common password, as it makes
// serve do; a value that is neither on nor off is refused before the
// password is asked.
func readPassword(fromStdin bool, names ...string) (string, error) {
	common, err := newSwitchFlag("common-passwords", env.CommonPasswords, os.Getenv(env.CommonPasswords))
	if err != nil {
		return "", err
	}
	password.UseCommon(!common.set || common.on)
	pw, err := enterPassword(fromStdin)
	if err != nil {
		return "", err
	}
	host, _ := hostName()
	if err := server.CheckUserPassword(host, pw, names...); err != nil {
		return "", err
	}
	return pw, nil
}

// enterPassword is readPassword without the rule: the password as
// entered, refused only where the two differ or none is given.
func enterPassword(fromStdin bool) (string, error) {
	if fromStdin {
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		pw := strings.TrimRight(line, "\r\n")
		if pw == "" {
			return "", errors.New("no password on standard input")
		}
		return pw, nil
	}
	f, ok := stdin.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return "", errors.New("no terminal to ask for the password on: give -password-stdin, or -no-password for a user with keys only")
	}
	ask := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	pw, err := ask("Password: ")
	if err != nil {
		return "", err
	}
	again, err := ask("Again: ")
	if err != nil {
		return "", err
	}
	if pw != again {
		return "", errors.New("the passwords differ")
	}
	if pw == "" {
		return "", errors.New("an empty password; give -no-password for a user with keys only")
	}
	return pw, nil
}

func (u *userCmd) add(args []string) error {
	fs := flag.NewFlagSet("user add", flag.ContinueOnError)
	role := fs.String("role", store.RoleViewer, "the user's role")
	display := fs.String("display-name", "", "the name shown")
	expires := fs.String("expires", "", "the end of a guest, RFC 3339")
	noPassword := fs.Bool("no-password", false, "a user that logs in with keys only")
	fromStdin := fs.Bool("password-stdin", false, "read the password from standard input")
	withCode := fs.Bool("code", false, "a one-time code in place of a password")
	names, err := u.flags("add", args, fs)
	if err != nil {
		return err
	}
	if len(names) != 1 {
		userUsage()
		return errors.New("user add: give the name")
	}
	if *withCode && (*noPassword || *fromStdin) {
		return errors.New("user add: -code goes without -no-password and -password-stdin")
	}
	nu := store.User{Name: names[0], DisplayName: *display, Role: *role}
	if *expires != "" {
		if nu.ExpiresAt, err = time.Parse(time.RFC3339, *expires); err != nil {
			return fmt.Errorf("user add: -expires: %w", err)
		}
	}
	if err := u.open(); err != nil {
		return err
	}
	if err := u.checkName(nu.Name); err != nil {
		return fmt.Errorf("user add: %w", err)
	}
	pw := ""
	if !*noPassword && !*withCode {
		if pw, err = readPassword(*fromStdin, nu.Name, nu.DisplayName); err != nil {
			return fmt.Errorf("user add: %w", err)
		}
	}
	// A password of version 2: the browser signs in by OPAQUE and the
	// server never sees it (docs/store.md section 6). The first regular
	// user, whatever its role, closes an open server, and is told what
	// was set up before it (AP AccessEnds, D12): the store says whether
	// it is, in the transaction that writes it.
	var created store.User
	var first bool
	var code string
	var c store.SetupCode
	detail := map[string]any{"role": *role}
	if *withCode {
		created, first, code, c, err = u.st.AddCommandCodeUser(u.ctx, nu)
		detail["one_time_code"] = true
	} else {
		created, first, err = u.st.AddCommandUser(u.ctx, nu, pw, store.FromBox)
		detail["password"] = pw != ""
	}
	u.audit("user.add", "user:"+store.NormalName(names[0]), detail, err)
	if err != nil {
		return fmt.Errorf("user add: %w", err)
	}
	fmt.Fprintf(stdout, "user %s added with the role %s%s\n", created.Name, created.Role, u.where())
	if code != "" {
		printCode(created.Name, code, c)
	}
	if first {
		u.tellOpenSetup(created)
	}
	return nil
}

// tellOpenSetup says what was set up before the store's first regular
// user, created, and still works (store.OpenSetup), where anything was,
// as the server says it for its first owner (internal/server's
// opensetup.go): a line on standard output, and the log's open_setup
// line at warn (server.UserAdmin.TellOpenSetup). Names only, never a key
// or a secret.
func (u *userCmd) tellOpenSetup(created store.User) {
	set, err := u.admin().TellOpenSetup(u.ctx, created)
	if err != nil {
		fmt.Fprintln(stderr, "warning: what was set up before this user not read:", err)
		return
	}
	if set.Empty() {
		return
	}
	fmt.Fprintln(stdout, openSetupLine(set))
}

// openSetupLine is what was set up before the first regular user, in a
// line of the command's output, a part for each list joined by "; ":
// "still in effect from before this user: 1 integration (Kitchen); roles
// added or changed: viewer; check them in System settings". A name an
// integration reported comes from a request without a credential, so it
// is printed without its control and format characters (terminalText).
func openSetupLine(set store.OpenSetup) string {
	var parts []string
	if n := len(set.Integrations); n > 0 {
		names := make([]string, n)
		for i, x := range set.Integrations {
			names[i] = terminalText(x.Name)
		}
		word := "integrations"
		if n == 1 {
			word = "integration"
		}
		parts = append(parts, fmt.Sprintf("%d %s (%s)", n, word, strings.Join(names, ", ")))
	}
	if len(set.Providers) > 0 {
		keys := make([]string, len(set.Providers))
		for i, p := range set.Providers {
			keys[i] = p.Key
			if p.AutoCreate {
				keys[i] += " (creates users)"
			}
		}
		parts = append(parts, "sign-in providers: "+strings.Join(keys, ", "))
	}
	if len(set.Roles) > 0 {
		keys := make([]string, len(set.Roles))
		for i, r := range set.Roles {
			keys[i] = r.Key
		}
		parts = append(parts, "roles added or changed: "+strings.Join(keys, ", "))
	}
	if len(set.CapabilitiesOff) > 0 {
		parts = append(parts, "capabilities off: "+strings.Join(set.CapabilitiesOff, ", "))
	}
	if len(set.CapabilitiesSecondFactor) > 0 {
		parts = append(parts, "capabilities that need a second factor: "+strings.Join(set.CapabilitiesSecondFactor, ", "))
	}
	if len(set.BackupKeys) > 0 {
		names := make([]string, len(set.BackupKeys))
		for i, k := range set.BackupKeys {
			names[i] = terminalText(k.Label + " " + k.Fingerprint)
		}
		parts = append(parts, "server backups are encrypted for these keys: "+strings.Join(names, ", "))
	}
	if len(set.BackupTargets) > 0 {
		names := make([]string, len(set.BackupTargets))
		for i, x := range set.BackupTargets {
			names[i] = terminalText(strings.TrimSpace(x.Name + " (" + x.Kind + " " + x.Host + ")"))
		}
		parts = append(parts, "server backups are sent to: "+strings.Join(names, ", "))
	}
	return "still in effect from before this user: " + strings.Join(parts, "; ") + "; check them in System settings"
}

// terminalText is s without its control characters and its format
// characters (Unicode Cc and Cf), for a terminal: an escape sequence in
// a name that a request without a credential gave, an integration's,
// written to the owner's terminal would be obeyed, and a bidirectional
// override such as U+202E would reorder what the terminal shows. No
// letter, digit, mark, space or punctuation is taken.
func terminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

func (u *userCmd) list(args []string) error {
	names, err := u.flags("list", args, flag.NewFlagSet("user list", flag.ContinueOnError))
	if err != nil {
		return err
	}
	if len(names) > 0 {
		userUsage()
		return errors.New("user list takes no argument")
	}
	if err := u.open(); err != nil {
		return err
	}
	users, err := u.st.Users(u.ctx)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSHOWN AS\tROLE\tSTATE\tPASSWORD\tSECOND FACTOR\tTOKENS\tLAST LOGIN\tE-MAIL")
	now := time.Now()
	// E-MAIL is the user's verified address, and the one that waits to be
	// verified, marked (AP Mail v1.0, Block 6)
	emails, err := u.st.UserEmails(u.ctx)
	if err != nil {
		return err
	}
	// SHOWN AS is the page's name for the user: an integration's user
	// by its chain, "<the integration's name> › <its display name>".
	namer := u.st.Namer()
	namer.Seed(users...)
	for _, us := range users {
		state := "enabled"
		switch {
		case us.Disabled:
			state = "disabled"
		case us.Expired(now):
			state = "expired " + us.ExpiresAt.Local().Format("2006-01-02")
		case !us.ExpiresAt.IsZero():
			state = "until " + us.ExpiresAt.Local().Format("2006-01-02")
		}
		yesNo := map[bool]string{false: "no", true: "yes"}
		tokens, err := u.st.Tokens(u.ctx, us.ID)
		if err != nil {
			return err
		}
		last := "never"
		if !us.LastLoginAt.IsZero() {
			last = us.LastLoginAt.Local().Format("2006-01-02 15:04")
		}
		second := yesNo[us.HasFactor]
		if c, ok, err := u.st.SetupCodeOf(u.ctx, us.ID); err != nil {
			return err
		} else if ok && !us.HasFactor && c.Good(now) {
			second = "code"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%s\n", us.Name, terminalText(namer.Current(u.ctx, us)), us.Role, state, yesNo[us.HasPassword], second, len(tokens), last, emailColumn(emails[us.ID], now))
	}
	return w.Flush()
}

// emailColumn is user list's E-MAIL column: the verified address, or the one
// removed that is mailed security notices still, with until when, then the
// one that waits with "(not confirmed)", "-" for none. One address that is
// both is printed once. An address before with no end has no time to print.
func emailColumn(e store.UserEmail, now time.Time) string {
	// set back to be confirmed again: one address, that waits and is mailed
	if e.WaitsAsBefore(now) {
		until := "until " + e.OldUntil.Local().Format("2006-01-02 15:04")
		if e.OldOpen() {
			until = "while it waits"
		}
		return terminalText(e.Pending) + " (not confirmed, security mails " + until + ")"
	}
	var out []string
	if v := e.Verified(); v != "" {
		out = append(out, terminalText(v))
	} else if kept := e.OldAt(now); kept != "" && e.OldOpen() {
		out = append(out, terminalText(kept)+" (earlier, security mails until another is confirmed, then 7 days)")
	} else if kept != "" {
		out = append(out, terminalText(kept)+" (removed, mails until "+e.OldUntil.Local().Format("2006-01-02 15:04")+")")
	}
	if e.Pending != "" {
		out = append(out, terminalText(e.Pending)+" (not confirmed)")
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, ", ")
}

func (u *userCmd) passwd(args []string) error {
	fs := flag.NewFlagSet("user passwd", flag.ContinueOnError)
	fromStdin := fs.Bool("password-stdin", false, "read the password from standard input")
	withCode := fs.Bool("code", false, "a one-time code in place of the password")
	names, err := u.flags("passwd", args, fs)
	if err != nil {
		return err
	}
	if len(names) != 1 {
		userUsage()
		return errors.New("user passwd: give the name")
	}
	if *withCode && *fromStdin {
		return errors.New("user passwd: -code goes without -password-stdin")
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user passwd: no user %q", names[0])
	}
	if *withCode {
		return u.passwordCode(us)
	}
	pw, err := readPassword(*fromStdin, us.Name, us.DisplayName)
	if err != nil {
		return fmt.Errorf("user passwd: %w", err)
	}
	if err := u.admin().SetPassword(u.ctx, us, pw); err != nil {
		return fmt.Errorf("user passwd: %w", err)
	}
	fmt.Fprintf(stdout, "password of %s set; its sessions are ended%s\n", us.Name, u.where())
	return nil
}

// passwordCode is user passwd <name> -code: the password goes, the
// sessions end, and a one-time code stands in its place (AP SecondFactor
// v1.12, Block 23).
func (u *userCmd) passwordCode(us store.User) error {
	code, c, err := u.st.GivePasswordCode(u.ctx, us.ID, 0)
	u.audit("second_factor.code", "user:"+us.Name, map[string]any{"replaces_password": true}, err)
	if err != nil {
		return fmt.Errorf("user passwd: %w", err)
	}
	fmt.Fprintf(stdout, "password of %s removed; its sessions are ended%s\n", us.Name, u.where())
	printCode(us.Name, code, c)
	return nil
}

// rename gives a user a new login name. The password is set again under
// it, asked as add asks it: a record of version 2 holds the name it was
// registered under, so the old one would not open under the new name.
// -no-password leaves the user with its API keys only. The new password
// is held to the rule as any other (AP PasswordRules, D54-A): a user
// whose old one is shorter gives a new one, or -no-password.
func (u *userCmd) rename(args []string) error {
	fs := flag.NewFlagSet("user rename", flag.ContinueOnError)
	noPassword := fs.Bool("no-password", false, "leave the user with API keys only")
	fromStdin := fs.Bool("password-stdin", false, "read the new password from standard input")
	names, err := u.flags("rename", args, fs)
	if err != nil {
		return err
	}
	if len(names) != 2 {
		userUsage()
		return errors.New("user rename: give the name and the new name")
	}
	if *noPassword && *fromStdin {
		return errors.New("user rename: -no-password and -password-stdin exclude each other")
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user rename: no user %q", names[0])
	}
	// The name checked before the password is asked; RenameUser checks
	// it again.
	if _, taken, err := u.st.UserIDByName(u.ctx, names[1]); err != nil {
		return err
	} else if taken {
		return fmt.Errorf("user rename: %w: %s", store.ErrUserExists, store.NormalName(names[1]))
	}
	if err := u.checkName(names[1]); err != nil {
		return fmt.Errorf("user rename: %w", err)
	}
	pw := ""
	if !*noPassword {
		if pw, err = readPassword(*fromStdin, names[1], us.DisplayName); err != nil {
			if errors.Is(err, password.ErrTooShort) || errors.Is(err, password.ErrCommon) || errors.Is(err, password.ErrContext) {
				return fmt.Errorf("user rename: %w; a rename sets the password again, under the new name: give a new one, or -no-password, which leaves the user with its keys only", err)
			}
			return fmt.Errorf("user rename: %w", err)
		}
	}
	renamed, err := u.st.RenameUser(u.ctx, us.Name, names[1], pw, store.FromBox)
	if err == nil {
		err = u.st.RevokeSessions(u.ctx, us.ID)
	}
	target := "user:" + us.Name
	if err == nil {
		target = "user:" + renamed.Name
	}
	// user.update, as a rename through PUT /api/v1/users/{name} would be.
	u.audit("user.update", target, map[string]any{"from": us.Name, "name": store.NormalName(names[1]), "password": pw != ""}, err)
	if err != nil {
		return fmt.Errorf("user rename: %w", err)
	}
	fmt.Fprintf(stdout, "user %s renamed to %s; its sessions are ended, its API keys kept%s\n", us.Name, renamed.Name, u.where())
	return nil
}

func (u *userCmd) setDisabled(args []string, disabled bool) error {
	verb := "enable"
	if disabled {
		verb = "disable"
	}
	names, err := u.flags(verb, args, flag.NewFlagSet("user "+verb, flag.ContinueOnError))
	if err != nil {
		return err
	}
	if len(names) != 1 {
		userUsage()
		return fmt.Errorf("user %s: give the name", verb)
	}
	if err := u.open(); err != nil {
		return err
	}
	us, err := u.st.UpdateUser(u.ctx, names[0], func(c *store.User) error { c.Disabled = disabled; return nil }, 0)
	u.audit("user.update", "user:"+store.NormalName(names[0]), map[string]any{"disabled": disabled}, err)
	if err != nil {
		return fmt.Errorf("user %s: %w", verb, err)
	}
	fmt.Fprintf(stdout, "user %s %sd%s\n", us.Name, verb, u.where())
	return nil
}

// totp resets a user's second factor, as a reset in the page does, or
// makes a one-time code: off ends the sessions, keeps the API keys unless
// -revoke-keys is given, and prints the code the user then signs in with
// beside the password; code makes a new one for a user without a factor,
// for one lost or expired, and for the only owner (AP SecondFactor v1.12,
// Block 14). A user turns a factor on for itself.
func (u *userCmd) totp(args []string) error {
	fs := flag.NewFlagSet("user totp", flag.ContinueOnError)
	revoke := fs.Bool("revoke-keys", false, "with off: revoke the user's API keys too")
	names, err := u.flags("totp", args, fs)
	if err != nil {
		return err
	}
	if len(names) != 2 || names[1] != "off" && names[1] != "code" || *revoke && names[1] != "off" {
		userUsage()
		return errors.New("user totp: give the name and off or code")
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user totp: no user %q", names[0])
	}
	if names[1] == "code" {
		return u.totpCode(us)
	}
	if !us.HasFactor {
		return fmt.Errorf("user totp: %s has no second factor", us.Name)
	}
	code, c, err := u.admin().ResetFactor(u.ctx, us)
	if err != nil {
		return fmt.Errorf("user totp: %w", err)
	}
	fmt.Fprintf(stdout, "second factor of %s turned off; its sessions are ended%s\n", us.Name, u.where())
	printCode(us.Name, code, c)
	if *revoke {
		return u.revokeKeys(us)
	}
	tokens, err := u.st.Tokens(u.ctx, us.ID)
	if err != nil {
		return err
	}
	tokens = slices.DeleteFunc(tokens, func(t store.Token) bool { return t.Kind != store.TokenAPI })
	if len(tokens) == 0 {
		fmt.Fprintf(stdout, "%s has no API key\n", us.Name)
		return nil
	}
	fmt.Fprintf(stdout, "these API keys of %s still work; remove one with massimo user revoke %s <id>:\n", us.Name, shellName(us.Name))
	w := tabwriter.NewWriter(stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tLABEL\tLAST USE")
	for _, t := range tokens {
		used := "never"
		if !t.LastUsedAt.IsZero() {
			used = t.LastUsedAt.Local().Format("2006-01-02 15:04")
		}
		fmt.Fprintf(w, "%d\t%s\t%s\n", t.ID, terminalText(t.Label), used)
	}
	return w.Flush()
}

// totpCode is user totp <name> code.
func (u *userCmd) totpCode(us store.User) error {
	code, c, err := u.admin().NewCode(u.ctx, us)
	if errors.Is(err, store.ErrHasFactor) {
		return fmt.Errorf("user totp: %s has a second factor; massimo user totp %s off resets it and gives a code", us.Name, shellName(us.Name))
	}
	if err != nil {
		return fmt.Errorf("user totp: %w", err)
	}
	printCode(us.Name, code, c)
	return nil
}

// printCode shows a one-time code, the one time there is.
func printCode(name, code string, c store.SetupCode) {
	fmt.Fprintf(stdout, "one-time code of %s: %s\ngood once, until %s; it is not shown again\n", name, code, c.ExpiresAt.Local().Format("2006-01-02 15:04"))
}

// revokeKeys is user totp <name> off -revoke-keys's second half.
func (u *userCmd) revokeKeys(us store.User) error {
	ended, err := u.st.RevokeKeys(u.ctx, us.ID)
	if err != nil {
		u.audit("token.revoke", "user:"+us.Name, nil, err)
		return fmt.Errorf("user totp: the keys were not revoked: %w", err)
	}
	for _, k := range ended {
		u.audit("token.revoke", "token:"+strconv.FormatInt(k.ID, 10), map[string]any{"user": us.Name, "with": "second_factor.reset"}, nil)
		fmt.Fprintf(stdout, "API key %d (%s) revoked\n", k.ID, terminalText(k.Label))
	}
	if len(ended) == 0 {
		fmt.Fprintf(stdout, "%s had no API key to revoke\n", us.Name)
	}
	return nil
}

func (u *userCmd) token(args []string) error {
	fs := flag.NewFlagSet("user token", flag.ContinueOnError)
	label := fs.String("label", "", "what the key is for (required)")
	names, err := u.flags("token", args, fs)
	if err != nil {
		return err
	}
	if len(names) != 1 || strings.TrimSpace(*label) == "" {
		userUsage()
		return errors.New("user token: give the name and -label")
	}
	if strings.TrimSpace(*label) == store.BootstrapLabel {
		return fmt.Errorf("user token: the label %s is kept for the settings file's key; give another", store.BootstrapLabel)
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user token: no user %q", names[0])
	}
	// Who runs a command on the box has the store itself: the key counts as
	// having passed a second factor, so that it can make keys where its
	// user has one (AP SecondFactor, D61-A).
	tok, secret, err := u.st.AddKey(u.ctx, us.ID, store.KeyOptions{Label: strings.TrimSpace(*label), Factor: true})
	target := "user:" + us.Name
	if err == nil {
		target = "token:" + strconv.FormatInt(tok.ID, 10)
	}
	u.audit("token.add", target, map[string]any{"user": us.Name, "label": strings.TrimSpace(*label)}, err)
	if err != nil {
		return fmt.Errorf("user token: %w", err)
	}
	fmt.Fprintf(stderr, "API key %d of %s%s, shown once; send it as \"Authorization: Bearer <key>\":\n", tok.ID, us.Name, u.where())
	fmt.Fprintln(stdout, secret)
	return nil
}

// tokens lists a user's live sessions and keys, oldest first, with the
// ids revoke takes; never their secrets, which the store does not have.
func (u *userCmd) tokens(args []string) error {
	names, err := u.flags("tokens", args, flag.NewFlagSet("user tokens", flag.ContinueOnError))
	if err != nil {
		return err
	}
	if len(names) != 1 {
		userUsage()
		return errors.New("user tokens: give the name")
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user tokens: no user %q", names[0])
	}
	tokens, err := u.st.Tokens(u.ctx, us.ID)
	if err != nil {
		return err
	}
	when := func(t time.Time) string {
		if t.IsZero() {
			return "never"
		}
		return t.Local().Format("2006-01-02 15:04")
	}
	w := tabwriter.NewWriter(stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tKIND\tLABEL\tCREATED\tLAST USED\tFROM\tEXPIRES")
	for _, t := range tokens {
		from := t.LastUsedFrom
		if from == "" {
			from = "-"
		}
		// an integration's key is labelled with the name the integration reported
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n", t.ID, t.Kind, terminalText(t.Label), when(t.CreatedAt), when(t.LastUsedAt), from, when(t.ExpiresAt))
	}
	return w.Flush()
}

// revoke revokes one of a user's tokens by its id, or every one, each
// key's sessions and heirs with it (store.RevokeToken), and says how many
// of the user's went, and which keys beyond them.
func (u *userCmd) revoke(args []string) error {
	names, err := u.flags("revoke", args, flag.NewFlagSet("user revoke", flag.ContinueOnError))
	if err != nil {
		return err
	}
	if len(names) < 1 || len(names) > 2 {
		userUsage()
		return errors.New("user revoke: give the name, and a token id to revoke one")
	}
	var id int64
	if len(names) == 2 {
		if id, err = strconv.ParseInt(names[1], 10, 64); err != nil {
			return fmt.Errorf("user revoke: bad token id %q", names[1])
		}
	}
	if err := u.open(); err != nil {
		return err
	}
	us, ok, err := u.st.User(u.ctx, names[0])
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("user revoke: no user %q", names[0])
	}
	tokens, err := u.st.Tokens(u.ctx, us.ID)
	if err != nil {
		return err
	}
	if len(names) == 2 {
		found := false
		for _, t := range tokens {
			found = found || t.ID == id
		}
		if !found {
			return fmt.Errorf("user revoke: %s has no live token %d", us.Name, id)
		}
		tokens = []store.Token{{ID: id}}
	}
	// A key's revoke takes its sessions and its heirs, the keys it made and
	// theirs (AP KeyLife, D5-A): a token of the list an earlier revoke took
	// is passed over, and the heirs beyond the list are named.
	named, gone := map[int64]bool{}, map[int64]bool{}
	for _, t := range tokens {
		named[t.ID] = true
	}
	var heirs []string
	for i, t := range tokens {
		took, err := u.st.RevokeToken(u.ctx, t.ID)
		if errors.Is(err, store.ErrNoToken) && i > 0 && (gone[t.ID] || t.ParentID != 0) {
			continue // an heir of an earlier one, or a session of a key revoked before it
		}
		detail := map[string]any{"user": us.Name}
		if len(took) > 0 {
			detail["heirs"] = took
		}
		u.audit("token.revoke", "token:"+strconv.FormatInt(t.ID, 10), detail, err)
		if err != nil {
			return fmt.Errorf("user revoke: %w", err)
		}
		for _, h := range took {
			gone[h] = true
			if !named[h] {
				heirs = append(heirs, strconv.FormatInt(h, 10))
			}
		}
	}
	if len(heirs) > 0 {
		fmt.Fprintf(stdout, "%d token(s) of %s revoked, with %d key(s) made by them: %s%s\n", len(tokens), us.Name, len(heirs), strings.Join(heirs, ", "), u.where())
		return nil
	}
	fmt.Fprintf(stdout, "%d token(s) of %s revoked%s\n", len(tokens), us.Name, u.where())
	return nil
}
