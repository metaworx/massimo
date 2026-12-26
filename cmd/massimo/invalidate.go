// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo user end-sessions, remove-passwords, end-keys and added: the
// invalidation of everybody's credentials, and what was added since a time
// (AP IncidentTools v1.0, Block 4; docs/server.md, "Invalidating for
// all"). They work beside a running server and in maintenance mode.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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
	if err := u.open(); err != nil {
		return err
	}
	token := os.Getenv(tokenVar)
	file := env.File()
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	failed := func(err error) error {
		if errors.Is(err, store.ErrSettingsKeyUnread) {
			return fmt.Errorf("user %s: %w (settings file read: %s); nothing is changed: give the server's settings file with -env, or, where that key is not the file's, revoke it first (massimo user tokens, massimo user revoke)", cmd, err, file)
		}
		return fmt.Errorf("user %s: %w", cmd, err)
	}
	plan, err := u.st.InvalidationPlan(u.ctx, step, token)
	if err != nil {
		return failed(err)
	}
	printInvalidation(stdout, u.file(), plan)
	if !*yes {
		fmt.Fprint(stdout, "Do it now? [y/N] ")
		if !readYes(stdin) {
			return fmt.Errorf("user %s: not confirmed; nothing is changed", cmd)
		}
	}
	var done store.Invalidation
	switch step {
	case store.StepSessions:
		done, err = u.st.EndAllSessions(u.ctx)
	case store.StepPasswords:
		done, err = u.st.RemoveAllPasswords(u.ctx)
	default:
		done, err = u.st.EndAllKeys(u.ctx, token)
	}
	// counts alone: no names, no codes
	detail := map[string]any{"step": step, "sessions": done.Sessions, "passwords": done.Passwords, "codes": done.Codes,
		"keys": done.Keys, "integration_requests": done.Requests, "subscriptions": done.Subscriptions, "owner_codes": len(done.Owners)}
	u.audit("auth."+strings.ReplaceAll(cmd, "-", "_"), "server", detail, err)
	if err != nil {
		return failed(err)
	}
	if ierr := u.st.InsertEvent(u.ctx, server.CommandLineInvalidated(step, done.Sessions, done.Passwords, done.Keys)); ierr != nil {
		fmt.Fprintf(stderr, "warning: log line not written: %v\n", ierr)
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
			fmt.Fprintf(stdout, "no key of the settings file is in the store; where the server's settings set %s (read here: %s), change that line\n", tokenVar, file)
		}
	}
	if step != store.StepSessions {
		u.printOwnerCodes(done)
	}
	return nil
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
	fmt.Fprintf(stdout, "\nchanges of who gets in, from the audit log (as far back as it is kept):\n")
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
