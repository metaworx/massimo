// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo maintenance: the maintenance mode of serve from the command
// line (AP IncidentTools v1.0, Block 1; docs/server.md, "Maintenance
// mode"). It writes the store's setting beside a running server, which
// reads it at each request, and takes -data as massimo user does.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

func maintenanceUsage() {
	fmt.Fprint(os.Stderr, `usage: massimo [-data <dir>] maintenance <command> [options]

  on [-user <name>] [-proxies keep]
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
  off         open the API again and end the maintenance key's sessions
  status      whether the mode is on, since when and by whom

The server's own work goes on in the mode.
`+dataDirUsage("maintenance", "on"))
}

// runMaintenance handles massimo maintenance.
func runMaintenance(args []string) error {
	if len(args) == 0 {
		maintenanceUsage()
		return errors.New("maintenance: which command?")
	}
	u := &userCmd{ctx: context.Background(), args: append([]string{"maintenance"}, args...)}
	defer u.close()
	switch args[0] {
	case "on":
		return maintenanceOn(u, args[1:])
	case "off":
		return maintenanceOff(u, args[1:])
	case "status":
		return maintenanceStatus(u, args[1:])
	case "help", "-h", "--help":
		maintenanceUsage()
		return nil
	}
	maintenanceUsage()
	return fmt.Errorf("maintenance: unknown command %q", args[0])
}

// openMaintenance opens the store the mode is kept in, never a new one.
func openMaintenance(u *userCmd) error {
	if _, err := os.Stat(store.Path(dataDir())); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("maintenance: no store in %s: the mode is kept in serve's store (-data); a server without one is shut by stopping its service", dataDir())
	}
	return u.open()
}

// noArguments refuses anything after a command that takes nothing.
func noArguments(u *userCmd, cmd string, args []string) error {
	names, err := u.flags(cmd, args, flag.NewFlagSet("maintenance "+cmd, flag.ContinueOnError))
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return fmt.Errorf("maintenance %s: unexpected %q", cmd, strings.Join(names, " "))
	}
	return nil
}

func maintenanceOn(u *userCmd, args []string) error {
	set := flag.NewFlagSet("maintenance on", flag.ContinueOnError)
	name := set.String("user", "", "the user the maintenance key lets in")
	proxies := set.String("proxies", "", "keep: the proxies and discovery stay open")
	names, err := u.flags("on", args, set)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return fmt.Errorf("maintenance on: unexpected %q", strings.Join(names, " "))
	}
	if *proxies != "" && *proxies != "keep" {
		return fmt.Errorf(`maintenance on: -proxies takes "keep", not %q`, *proxies)
	}
	if err := openMaintenance(u); err != nil {
		return err
	}
	user, err := maintenanceUser(u, *name)
	if err != nil {
		return err
	}
	m := store.Maintenance{Since: time.Now().UTC().Truncate(time.Second), By: store.RemoteCLI, KeepProxies: *proxies == "keep"}
	var key string
	if user.ID != 0 {
		if key, err = store.NewSecret(); err != nil {
			return err
		}
		m.KeyHash, m.User = store.HashToken(key), user.UUID
	}
	ended, err := u.st.SetMaintenance(u.ctx, m)
	detail := map[string]any{"proxies_kept": m.KeepProxies, "sessions_ended": ended}
	if user.ID != 0 {
		detail["user"] = user.Name
	}
	u.audit("maintenance.on", "server", detail, err)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "maintenance mode is on: the API answers 503%s\n", u.where())
	if m.KeepProxies {
		fmt.Fprintln(stdout, "the proxies and discovery stay open (-proxies keep); event streams end")
	} else {
		fmt.Fprintln(stdout, "a running server closes its proxies and discovery replies, and ends the event streams, within a few seconds")
	}
	if ended > 0 {
		fmt.Fprintf(stdout, "%d session(s) of the maintenance key before ended\n", ended)
	}
	if user.ID == 0 {
		fmt.Fprintln(stdout, "no maintenance key: the server has no user for one; massimo maintenance off ends the mode")
		return nil
	}
	fmt.Fprintf(stdout, "maintenance key of %s, shown this once, good until the mode ends:\n%s\n", user.Name, key)
	return nil
}

// maintenanceUser is the user the maintenance key is made for: the one
// named, else the first enabled owner; the zero user where none is named
// and the server has no user at all, which has nobody to let in.
func maintenanceUser(u *userCmd, name string) (store.User, error) {
	users, err := u.st.Users(u.ctx)
	if err != nil {
		return store.User{}, err
	}
	now := time.Now()
	usable := func(x store.User) bool { return x.IntegrationID == 0 && !x.Disabled && !x.Expired(now) }
	if name != "" {
		for _, x := range users {
			if x.Name != store.NormalName(name) {
				continue
			}
			if !usable(x) {
				return store.User{}, fmt.Errorf("maintenance on: user %s is disabled, past its end or an integration's", x.Name)
			}
			return x, unscoped(u, x, now)
		}
		return store.User{}, fmt.Errorf("maintenance on: no user %q", name)
	}
	var first store.User
	regular := false
	for _, x := range users {
		if x.IntegrationID != 0 {
			continue
		}
		regular = true
		if x.Role == store.RoleOwner && usable(x) && (first.ID == 0 || x.ID < first.ID) {
			first = x
		}
	}
	if regular && first.ID == 0 {
		return store.User{}, errors.New("maintenance on: no enabled owner; name the user with -user")
	}
	if first.ID == 0 {
		return first, nil
	}
	return first, unscoped(u, first, now)
}

// unscoped refuses a user that reaches its apartments alone for the
// maintenance key: its session could not switch the mode off.
func unscoped(u *userCmd, x store.User, now time.Time) error {
	scope, err := u.st.ScopeOf(u.ctx, x, now)
	if err != nil {
		return fmt.Errorf("maintenance on: %w", err)
	}
	if scope != nil {
		return fmt.Errorf("maintenance on: user %s reaches only the rooms of its stays, so its session could not switch the mode off; name another user with -user", x.Name)
	}
	return nil
}

func maintenanceOff(u *userCmd, args []string) error {
	if err := noArguments(u, "off", args); err != nil {
		return err
	}
	if err := openMaintenance(u); err != nil {
		return err
	}
	was, ended, err := u.st.ClearMaintenance(u.ctx)
	u.audit("maintenance.off", "server", map[string]any{"was_on": was.On, "sessions_ended": ended}, err)
	if err != nil {
		return err
	}
	if !was.On {
		fmt.Fprintf(stdout, "maintenance mode was off already%s\n", u.where())
		return nil
	}
	// The line settles the alert of the mode on, which only a store with
	// the server's rules does as it writes.
	if err := server.SettleAlertsIn(u.ctx, u.st); err != nil {
		fmt.Fprintf(stderr, "warning: the maintenance alert stays open: %v\n", err)
	}
	if err := u.st.InsertEvent(u.ctx, server.CommandLineMaintenanceOff()); err != nil {
		fmt.Fprintf(stderr, "warning: log line not written: %v\n", err)
	}
	fmt.Fprintf(stdout, "maintenance mode is off; %d session(s) of the maintenance key ended%s\n", ended, u.where())
	return nil
}

func maintenanceStatus(u *userCmd, args []string) error {
	if err := noArguments(u, "status", args); err != nil {
		return err
	}
	if err := openMaintenance(u); err != nil {
		return err
	}
	m, err := u.st.Maintenance(u.ctx)
	if err != nil {
		return err
	}
	if !m.On {
		fmt.Fprintf(stdout, "maintenance mode is off%s\n", u.where())
		return nil
	}
	proxies := "closed by a running server, with their discovery replies"
	if m.KeepProxies {
		proxies = "kept open"
	}
	key := "none"
	if m.KeyHash != "" {
		key = "for a user that is gone"
		users, err := u.st.Users(u.ctx)
		if err != nil {
			return err
		}
		for _, x := range users {
			if x.UUID == m.User {
				key = "for " + x.Name
			}
		}
	}
	fmt.Fprintf(stdout, "maintenance mode is on since %s, switched on by %s%s\nproxies: %s\nmaintenance key: %s, %d session(s) opened\n",
		m.Since.Local().Format(time.RFC3339), m.By, u.where(), proxies, key, len(m.Sessions))
	return nil
}
