// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo server backup, restore and backups: the server's backups, which
// go through a running serve where one answers (serverbackups.go,
// serverrestore.go), and their keys and files (docs/store.md, "Server
// backups"), which open no store. massimo store keeps the database
// commands (AP ReaderDocs, Block 19, D24-D).

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"go.metaworx.ch/massimo/internal/store"
)

// subFlagSet is the set of a command whose usage is subUsage's.
func subFlagSet(name string) *flag.FlagSet {
	set := newFlagSet(name)
	set.Usage = func() { subUsage(set.Output(), name) }
	return set
}

// runServerBackup is massimo server backup: with a file a plain copy of
// the store, without one a server backup now.
func runServerBackup(args []string) error {
	set := subFlagSet(cmdServerBackup)
	target := set.String("target", "", "the target to copy the server backup to alone, by its `name`")
	label := set.String("label", "", "a `text` that labels the server backup, in plain in its manifest")
	rest, err := parseMixed(set, args)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if len(rest) == 0 {
		// A server backup now, encrypted, to its targets.
		return newBackupCLI(ctx, os.Stdout).make(ctx, *target, *label)
	}
	if len(rest) != 1 || *target != "" || *label != "" {
		subUsage(os.Stderr, cmdServerBackup)
		return errors.New("server backup: give the file to write a plain copy to, or no file and -target or -label for a server backup")
	}
	dir := dataDir()
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		return storeError(dir, err)
	}
	defer st.Close()
	if err := st.Backup(ctx, rest[0]); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", rest[0])
	return nil
}

// runServerRestore is massimo server restore.
func runServerRestore(args []string) error {
	set := subFlagSet(cmdServerRestore)
	scope := set.String("scope", "", "the `scopes`, separated by commas: settings, users, integrations, units, cubes, cube:<serial>, apartments, history, all")
	key := set.String("key", "", "the key `file` that opens the backup")
	identity := set.Bool("identity", false, "take the backup's node id and tenant id")
	identityKey := set.String("identity-key", "", "the key `file` (identity.key) of the box the backup is of, for a backup that holds none")
	envFile := set.Bool("env", false, "put the backup's env file where serve reads its own")
	tlsFiles := set.Bool("tls", false, "put the backup's TLS files where serve keeps its own")
	force := set.Bool("force", false, "restore the accounts of a backup from before the box's key, once their list is confirmed")
	plan := set.Bool("plan", false, "print what the restore would do, and change nothing")
	rest, err := parseMixed(set, args)
	if err != nil {
		return err
	}
	if len(rest) != 1 || *key == "" {
		subUsage(os.Stderr, cmdServerRestore)
		return errors.New("server restore: give the backup, a file or its id as massimo server backups lists it, and -key <file>")
	}
	if *scope == "" && !*identity && !*envFile && !*tlsFiles && !*plan {
		subUsage(os.Stderr, cmdServerRestore)
		return errors.New("server restore: name what to restore: -scope <list>, -identity, -env or -tls; -plan to see what a restore would do")
	}
	var scopes []string
	if *scope != "" {
		scopes = []string{*scope}
	}
	ctx := context.Background()
	return newBackupCLI(ctx, os.Stdout).restore(ctx, rest[0], restoreArgs{scopes: scopes, keyFile: *key, identityKeyFile: *identityKey, identity: *identity, env: *envFile, tls: *tlsFiles, plan: *plan, force: *force})
}

// runServerBackups is massimo server backups: the list. A word after it
// that the table knows is a command of its own.
func runServerBackups(args []string) error {
	rest, err := parseMixed(subFlagSet(cmdServerBackups), args)
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		subUsage(os.Stderr, cmdServerBackups)
		return errors.New("server backups takes no argument")
	}
	ctx := context.Background()
	return newBackupCLI(ctx, os.Stdout).list(ctx)
}

func runBackupsPush(args []string) error { return runBackupsCopy(cmdBackupsPush, args) }

func runBackupsPull(args []string) error { return runBackupsCopy(cmdBackupsPull, args) }

// runBackupsCopy is massimo server backups push or pull.
func runBackupsCopy(name string, args []string) error {
	rest, err := parseMixed(subFlagSet(name), args)
	if err != nil {
		return err
	}
	if len(rest) != 2 {
		subUsage(os.Stderr, name)
		return fmt.Errorf("%s: %w", name, errBackupArgs)
	}
	ctx := context.Background()
	return newBackupCLI(ctx, os.Stdout).copy(ctx, rest[0], rest[1], name == cmdBackupsPull)
}

func runBackupsKeygen(args []string) error { return storeKeygen(args, os.Stdout, os.Stderr) }

func runBackupsInspect(args []string) error { return storeInspect(args, dataDir(), os.Stdout) }

func runBackupsDecrypt(args []string) error {
	return storeDecrypt(args, dataDir(), os.Stdout, os.Stderr)
}
