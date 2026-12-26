// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// runMail handles massimo mail off: the switch of account mail turned off on
// the box, the other settings kept (AP Mail v1.0, D13-A). Like user, it
// opens serve's store beside a running server, which reads the switch at
// each mail.
func runMail(args []string) error { return mailCommand(args, os.Stdout) }

func mailCommand(args []string, w io.Writer) error {
	usage := func() {
		fmt.Fprint(os.Stderr, `usage: massimo [-data <dir>] mail off

  off  switch account mail off, the smarthost's settings and password kept; a
       running serve sends no more mail from then on. Switch it on again on
       System settings → E-mail.

`+dataDirUsage("mail", "off"))
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		usage()
		return nil
	}
	if len(args) != 1 || args[0] != "off" {
		usage()
		if len(args) == 0 {
			return errors.New("mail: which command?")
		}
		return fmt.Errorf("mail: unknown command %q", strings.Join(args, " "))
	}
	if err := checkStoreDir(append([]string{"mail"}, args...)...); err != nil {
		return fmt.Errorf("mail off: %w", err)
	}
	logger, err := newLogger(os.Stderr)
	if err != nil {
		return err
	}
	st, err := store.Open(dataDir(), store.Options{Version: versionString(), Logger: logger})
	if err != nil {
		return err
	}
	defer st.Close()
	file := st.File()
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	warnOtherStore(stderr, file, append([]string{"mail"}, args...)...)
	ctx := context.Background()
	was := false
	_, _, err = st.SetMail(ctx, func(m *store.Mail) error {
		was = m.Enabled()
		m.On = false
		return nil
	}, nil, 0)
	// the row and the log's line, as the API's change writes them
	(&userCmd{ctx: ctx, st: st}).audit("mail.update", "", map[string]any{"on": false}, err)
	if err != nil {
		return err
	}
	// no owner is told from the box: the log's warning says it
	if was {
		if err := st.InsertEvent(ctx, server.MailUntoldEvent()); err != nil {
			logger.Warn("mail off: the log's warning not written", "error", err)
		}
	}
	fmt.Fprintf(w, "mail is off (store %s)\n", file)
	return nil
}
