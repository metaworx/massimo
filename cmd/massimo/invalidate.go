// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo user end-sessions, remove-passwords, end-keys, confirm-addresses
// (AP IncidentTools v1.3, Block 9) and added: the invalidation of
// everybody's credentials, every address to be confirmed again, and what was
// added since a time
// (AP IncidentTools v1.0, Block 4; docs/server.md, "Invalidating for
// all"). They work beside a running server and in maintenance mode.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// The commands of the three steps.
var invalidateCommands = map[string]string{
	"end-sessions":     store.StepSessions,
	"remove-passwords": store.StepPasswords,
	"end-keys":         store.StepKeys,
}

// invalidate is massimo user end-sessions, remove-passwords and end-keys:
// it says what stops working, asks once, runs the step and records it.
func (u *userCmd) invalidate(cmd string, args []string) error {
	step := invalidateCommands[cmd]
	set := flag.NewFlagSet("user "+cmd, flag.ContinueOnError)
	all := set.Bool("all", false, "for every user")
	yes := set.Bool("yes", false, "do not ask before the change")
	before := set.String("addresses-before", "", "remove-passwords, end-keys: reset by mail for addresses confirmed before this RFC 3339 time or date, instead of 30 days ago")
	noReset := set.Bool("no-reset-by-mail", false, "remove-passwords, end-keys: no reset by mail for the accounts whose password goes")
	names, err := u.flags(cmd, args, set)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return fmt.Errorf("user %s: it is for every user alone and takes no name; massimo user revoke ends one user's", cmd)
	}
	if !*all {
		return fmt.Errorf("user %s: give -all: it is for every user", cmd)
	}
	if step == store.StepSessions && (*before != "" || *noReset) {
		return fmt.Errorf("user %s: -addresses-before and -no-reset-by-mail go with remove-passwords and end-keys alone", cmd)
	}
	if err := u.open(); err != nil {
		return err
	}
	// a date counts in the server's time zone, as on its page
	zone, _ := u.st.ServerZone(u.ctx)
	choice, err := server.ParseResetChoice(*before, *noReset, zone, time.Now())
	if err != nil {
		return fmt.Errorf("user %s: %w", cmd, err)
	}
	token := os.Getenv(tokenVar)
	file := env.File()
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	failed := func(err error) error { return fmt.Errorf("user %s: %w", cmd, err) }
	plan, err := u.st.InvalidationPlanChoosing(u.ctx, step, token, choice)
	if err != nil {
		return failed(err)
	}
	printInvalidation(stdout, u.file(), plan)
	if step == store.StepKeys && !plan.SettingsKey {
		printNoSettingsKey(stdout, file, plan)
	}
	if step != store.StepSessions {
		printResetByMail(stdout, plan, "will be", zone, time.Now())
		fmt.Fprintln(stdout)
	}
	if !*yes {
		fmt.Fprint(stdout, "Do it now? [y/N] ")
		if !readYes(stdin) {
			return fmt.Errorf("user %s: not confirmed; nothing is changed", cmd)
		}
	}
	action := "auth." + strings.ReplaceAll(cmd, "-", "_")
	// written inside the step's transaction, so that no step is without it;
	// counts alone: no names, no codes
	record := func(done store.Invalidation) (store.AuditEntry, []store.Event) {
		detail := map[string]any{"step": step, "sessions": done.Sessions, "passwords": done.Passwords, "codes": done.Codes,
			"keys": done.Keys, "integration_requests": done.Requests, "subscriptions": done.Subscriptions, "owner_codes": len(done.Owners),
			"settings_key_spared": done.SettingsKey}
		admitted := 0
		if step != store.StepSessions {
			admitted = server.ResetAdmitted(done.Reset, time.Now())
			detail["reset_before"], detail["reset_admitted"] = server.ResetCutOffText(done.ResetBefore), admitted
			detail["addresses_set_back"] = done.AddressesSetBack
		}
		raw, _ := json.Marshal(detail)
		return store.AuditEntry{Remote: store.RemoteCLI, Action: action, Target: "server", Detail: raw, Result: store.ResultOK},
			[]store.Event{server.CommandLineChange(action, "server", everyReaders(detail)), server.CommandLineInvalidated(done, admitted)}
	}
	var done store.Invalidation
	switch step {
	case store.StepSessions:
		done, err = u.st.EndAllSessions(u.ctx, record)
	case store.StepPasswords:
		done, err = u.st.RemoveAllPasswordsChoosing(u.ctx, choice, record)
	default:
		done, err = u.st.EndAllKeysChoosing(u.ctx, token, choice, record)
	}
	if err != nil {
		u.audit(action, "server", map[string]any{"step": step}, err)
		return failed(err)
	}
	fmt.Fprintf(stdout, "done%s: %d session(s) ended", u.where(), done.Sessions)
	if step != store.StepSessions {
		fmt.Fprintf(stdout, ", %d password(s) removed, %d one-time code(s) ended", done.Passwords, done.Codes)
	}
	if step == store.StepKeys {
		fmt.Fprintf(stdout, ", %d API key(s) ended, %d integration request(s) closed", done.Keys, done.Requests)
	}
	fmt.Fprintln(stdout)
	if step == store.StepKeys {
		if done.SettingsKey {
			fmt.Fprintf(stdout, "the settings file's key is not ended: %s in %s still works; whoever may know it: change that line and reload or restart the server\n", tokenVar, file)
		} else {
			printNoSettingsKey(stdout, file, done)
		}
	}
	if step != store.StepSessions {
		printResetByMail(stdout, done, "are", zone, time.Now())
	}
	u.printSurvivors(done)
	if step != store.StepSessions {
		u.printOwnerCodes(done)
	}
	return nil
}

// confirmAddresses is massimo user confirm-addresses -all: it says what
// stops working until a user has confirmed, asks once, sets every verified
// address back and records it.
func (u *userCmd) confirmAddresses(args []string) error {
	const cmd = "confirm-addresses"
	set := flag.NewFlagSet("user "+cmd, flag.ContinueOnError)
	all := set.Bool("all", false, "for every user")
	yes := set.Bool("yes", false, "do not ask before the change")
	names, err := u.flags(cmd, args, set)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return fmt.Errorf("user %s: it is for every user alone and takes no name", cmd)
	}
	if !*all {
		return fmt.Errorf("user %s: give -all: it is for every user", cmd)
	}
	if err := u.open(); err != nil {
		return err
	}
	failed := func(err error) error { return fmt.Errorf("user %s: %w", cmd, err) }
	plan, err := u.st.ConfirmAddressesPlan(u.ctx)
	if err != nil {
		return failed(err)
	}
	fmt.Fprintf(stdout, "For every user of the store %s.\n\n", u.file())
	fmt.Fprintf(stdout, "Verified e-mail addresses to be confirmed again: %d; of them %d wait for another address already: that one stays.\n", plan.Addresses, plan.Waiting)
	fmt.Fprint(stdout, "A verified address still receives the account's security notices while it waits, and for 7 days after it is replaced or removed, unless an older one still does, which keeps its days.\n")
	fmt.Fprint(stdout, "Until a user has confirmed, there is for that user:\n  - no password reset by mail\n  - no mail to them as a manager\n")
	fmt.Fprint(stdout, "No mail is sent now: each user asks for the link on the page, or signs in through a provider that names the address.\n\n")
	if !*yes {
		fmt.Fprint(stdout, "Do it now? [y/N] ")
		if !readYes(stdin) {
			return fmt.Errorf("user %s: not confirmed; nothing is changed", cmd)
		}
	}
	const action = "auth.confirm_addresses"
	record := func(done store.Invalidation) (store.AuditEntry, []store.Event) {
		detail := map[string]any{"step": done.Step, "addresses": done.Addresses, "waiting": done.Waiting}
		raw, _ := json.Marshal(detail)
		return store.AuditEntry{Remote: store.RemoteCLI, Action: action, Target: "server", Detail: raw, Result: store.ResultOK},
			[]store.Event{server.CommandLineChange(action, "server", detail), server.CommandLineAddresses(done.Addresses)}
	}
	done, err := u.st.ConfirmAddressesAgain(u.ctx, record)
	if err != nil {
		u.audit(action, "server", map[string]any{"step": store.StepAddresses}, err)
		return failed(err)
	}
	fmt.Fprintf(stdout, "done%s: %d address(es) to be confirmed again\n", u.where(), done.Addresses)
	return nil
}

// everyReaders is a step's detail without what it leaves of reset by mail:
// the change's line of the log is every reader's, the cut-off and the counts
// are for the audit's row and the line that is the audit's alone.
func everyReaders(detail map[string]any) map[string]any {
	out := maps.Clone(detail)
	delete(out, "reset_before")
	delete(out, "reset_admitted")
	delete(out, "addresses_set_back")
	return out
}

// printResetByMail says what a step that removes passwords leaves of reset by
// mail: the cut-off, the addresses set back, how many of the accounts without a password the reset
// admits, and whether the reset is on at all.
func printResetByMail(w io.Writer, p store.Invalidation, are string, zone *time.Location, now time.Time) {
	if p.ResetBefore.IsZero() {
		fmt.Fprint(w, "reset by mail: off for the accounts whose password goes\n")
	} else {
		fmt.Fprintf(w, "reset by mail: for addresses confirmed before %s (time zone %s)\n", p.ResetBefore.In(zone).Format(time.RFC3339), zone)
	}
	fmt.Fprintf(w, "addresses set or confirmed since %s that %s set back to be confirmed again: %d\n", p.SetBackFrom.In(zone).Format(time.RFC3339), are, p.AddressesSetBack)
	fmt.Fprintf(w, "accounts without a password that %s admitted to it: %d\n", are, server.ResetAdmitted(p.Reset, now))
	if !p.ResetOn {
		fmt.Fprint(w, "reset by mail is not on at this server: nobody gets a link until it is\n")
	}
}

// printNoSettingsKey says why the keys' step spares no key.
func printNoSettingsKey(w io.Writer, file string, p store.Invalidation) {
	if p.SettingsKeyUnmatched {
		fmt.Fprintf(w, "the %s line in %s matches no live key, so no key is spared: after changing the line, reload or restart the server\n", tokenVar, file)
		return
	}
	fmt.Fprintf(w, "%s sets no %s, so no key is spared; where the server's settings file is another, give it with -env\n", file, tokenVar)
}

// printSurvivors says what a step leaves standing by design, and where to
// look for what somebody else may have added to it.
func (u *userCmd) printSurvivors(done store.Invalidation) {
	stays := []string{"provider links (an account linked during the incident still signs in)"}
	if done.Step != store.StepKeys {
		stays = append(stays, "API keys and phones' kept logins")
	} else if done.SettingsKey {
		stays = append(stays, "the settings file's key")
	}
	if m, err := u.st.Maintenance(u.ctx); err == nil && m.On {
		stays = append(stays, "the maintenance key, which still enters while maintenance mode is on")
	}
	fmt.Fprintf(stdout, "stays by design: %s\nsee what was added: massimo user added -since <time>\n", strings.Join(stays, "; "))
}

// printOwnerCodes shows the owners' one-time codes, the one time there is.
func (u *userCmd) printOwnerCodes(done store.Invalidation) {
	if len(done.Owners) == 0 {
		fmt.Fprintln(stdout, "no enabled owner: give a code with massimo user passwd <name> -code")
		return
	}
	fmt.Fprintln(stdout, "\nOne-time codes of the owners, shown this once (a second factor is still asked where one is on):")
	for _, o := range done.Owners {
		printCode(o.Name, o.Code, o.SetupCode)
	}
	if m, err := u.st.Maintenance(u.ctx); err == nil && m.On {
		fmt.Fprintln(stdout, "maintenance mode is on: the codes sign in once it is off (massimo maintenance off)")
	}
}

// printInvalidation says what a step ends and how the users get in again,
// before it is asked for.
func printInvalidation(w io.Writer, file string, p store.Invalidation) {
	fmt.Fprintf(w, "For every user of the store %s.\n\nWhat stops working:\n", file)
	fmt.Fprintf(w, "  - every sign-in ends (%d sessions), with what each gets as notifications (%d subscriptions)\n", p.Sessions, p.Subscriptions)
	if p.Step != store.StepSessions {
		fmt.Fprintf(w, "  - every password is removed (%d users), and every open one-time code (%d)\n", p.Passwords, p.Codes)
	}
	if p.Step == store.StepKeys {
		fmt.Fprintf(w, "  - every API key ends (%d), the apps' and integrations' among them, and every integration's open request (%d)\n", p.Keys, p.Requests)
		if p.SettingsKey {
			fmt.Fprintf(w, "  - but not the settings file's key (%s)\n", tokenVar)
		}
	}
	switch p.Step {
	case store.StepSessions:
		fmt.Fprint(w, "What stays: passwords, API keys, second factors with their recovery codes, linked accounts.\n")
	case store.StepPasswords:
		fmt.Fprint(w, "What stays: API keys, second factors with their recovery codes, linked accounts.\n")
	default:
		fmt.Fprint(w, "What stays: second factors with their recovery codes, linked accounts.\n")
	}
	if p.Step == store.StepSessions {
		fmt.Fprintf(w, "\nOf %d enabled users, each signs in again as before.\n", p.Ways.Users)
	}
	fmt.Fprintf(w, "\nWays back without a password, of %d enabled users:\n  a linked account at a sign-in provider: %d\n  a one-time code from a manager or an owner above them: %d\n  the server's command line alone: %d (the owners among them get a code here)\n\n",
		p.Ways.Users, p.Ways.Provider, p.Ways.Code, p.Ways.Box)
}

// parseSince reads -since: an RFC 3339 time, or a date, from its local
// midnight.
func parseSince(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("-since takes an RFC 3339 time (2026-01-02T15:04:05Z) or a date (2026-01-02), not %q", s)
}

// added is massimo user added -since <time>: it reads only.
func (u *userCmd) added(args []string) error {
	set := flag.NewFlagSet("user added", flag.ContinueOnError)
	since := set.String("since", "", "an RFC 3339 time, or a date")
	names, err := u.flags("added", args, set)
	if err != nil {
		return err
	}
	if len(names) > 0 || *since == "" {
		userUsage()
		return errors.New("user added: give -since <time>, and nothing else")
	}
	at, err := parseSince(*since)
	if err != nil {
		return fmt.Errorf("user added: %w", err)
	}
	if err := u.open(); err != nil {
		return err
	}
	rows, audit, err := u.st.AddedSince(u.ctx, at)
	if err != nil {
		return fmt.Errorf("user added: %w", err)
	}
	when := func(t time.Time) string { return t.Local().Format("2006-01-02 15:04") }
	fmt.Fprintf(stdout, "added or changed since %s%s\n\n", at.Local().Format(time.RFC3339), u.where())
	w := tabwriter.NewWriter(stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "TIME\tWHAT\tCHANGE\tUSER\tNAME")
	for _, a := range rows {
		change := a.Change
		if a.Removed {
			change += ", removed since"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", when(a.Time), a.What, change, terminalText(a.User), terminalText(a.Detail))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	keep, err := u.st.AuditKeepDays(u.ctx)
	if err != nil {
		return fmt.Errorf("user added: %w", err)
	}
	kept := "it is kept without limit"
	if keep > 0 {
		kept = fmt.Sprintf("rows older than its retention of %d days are gone", keep)
	}
	fmt.Fprintf(stdout, "\nchanges of who gets in, from the audit log (%s):\n", kept)
	fmt.Fprintln(w, "TIME\tACTION\tOF\tBY\tFROM\tROLE\tRESULT")
	for _, e := range audit {
		var detail struct {
			Role any `json:"role"`
		}
		_ = json.Unmarshal(e.Detail, &detail)
		role := ""
		if r, ok := detail.Role.(string); ok {
			role = r
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", when(e.Time), e.Action, terminalText(e.Target), terminalText(e.User), terminalText(e.Remote), terminalText(role), e.Result)
	}
	return w.Flush()
}
