// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/store"
)

// storeNewKey is "massimo store new-key": a new key file in the place of
// a stolen one, with the server stopped (docs/store.md, "A new key"). It
// says what stops working, asks once, has the store take the key
// (store.NewKey) and makes the certificates under the new CA.
func storeNewKey(ctx context.Context, args []string, out io.Writer) error {
	set := flag.NewFlagSet("store new-key", flag.ContinueOnError)
	set.Usage = func() { subUsage(set.Output(), set.Name()) }
	yes := set.Bool("yes", false, "do not ask before the change")
	if err := parseFlags(set, args); err != nil {
		return err
	}
	if len(set.Args()) > 0 {
		subUsage(os.Stderr, "store new-key")
		return errors.New("store new-key takes no argument")
	}
	dir := dataDir()
	if err := checkStoreDir("store", "new-key"); err != nil {
		return fmt.Errorf("store new-key: %w", err)
	}
	// before anything of the store is opened or written
	if err := store.CheckNewKeyUser(dir, geteuid()); err != nil {
		return fmt.Errorf("store new-key: %w", err)
	}
	logger, err := newLogger(os.Stderr)
	if err != nil {
		return err
	}
	// The CA certificate's short name stays: browsers know the box by it,
	// whatever the host name is now.
	short := ""
	if c, err := certs.ReadCA(dir); err == nil {
		short = certs.CAShortName(c)
	}
	st, err := store.OpenAlone(dir, store.Options{Version: versionString(), Logger: logger})
	if err != nil {
		return storeError(dir, err)
	}
	closed := false
	defer func() {
		if !closed {
			st.Close()
		}
	}()
	if f, err := filepath.Abs(st.File()); err == nil {
		warnOtherStore(stderr, f, "store", "new-key")
	}
	finished := st.NewKeyWasFinished()
	// the file of the old key where this open finished an earlier new key
	retired := st.RetiredKeyFile()
	var rep store.NewKeyReport
	if !finished {
		plan, err := st.NewKeyPlan(ctx)
		if err != nil {
			return err
		}
		printNewKeyPlan(out, st.File(), plan)
		if !*yes {
			fmt.Fprint(out, "Give the box a new key now? [y/N] ")
			if !readYes(stdin) {
				return errors.New("store new-key: not confirmed; nothing is changed")
			}
		}
		if rep, err = st.NewKey(ctx); err != nil {
			return fmt.Errorf("store new-key: %w", err)
		}
		retired = rep.Retired
		detail, _ := json.Marshal(map[string]any{"passwords_removed": len(rep.Passwords), "sessions_ended": rep.Sessions, "codes_ended": rep.Codes,
			"ca": rep.After.CA, "signing": rep.After.Signing, "opaque": rep.After.Opaque})
		if _, aerr := st.Audit(ctx, store.AuditEntry{Remote: store.RemoteCLI, Action: "key.new", Target: "key", Detail: detail, Result: store.ResultOK}); aerr != nil {
			fmt.Fprintln(stderr, "warning: audit row not written:", aerr)
		}
	}
	closed = true
	if err := st.Close(); err != nil {
		fmt.Fprintln(stderr, "warning:", err)
	}
	if finished {
		fmt.Fprintf(out, "An earlier new key had stopped half-way; it is finished now. Run the command again to replace that key as well.\n")
	} else {
		fmt.Fprintf(out, "The box has a new key.\n  sealed secrets sealed again: %d\n", rep.Secrets)
		if rep.Lost > 0 {
			fmt.Fprintf(out, "  sealed secrets that did not open before, left as they are: %d (enter them again)\n", rep.Lost)
		}
	}
	// The certificates, which the next start would otherwise make.
	if err := newKeyCertificates(dir, short, out, logger); err != nil {
		fmt.Fprintf(out, "The certificates are not made yet (%v); the server's next start makes them.\n", err)
	}
	fmt.Fprintf(out, `Next:
  - keep a copy of the new key file, %s, somewhere safe, and make a new server backup;
  - start the server;
  - give the owner a password: massimo user passwd <name>
  - in every browser that installed the box's old CA certificate, remove it and install the new one (massimo tls ca <file>).
  - reissue and revoke the certificate of your own or of ACME, drop the ACME account key, and change the secrets
    of the settings file: whoever took the key file with a backup or a copy of the data directory has them too.
The old key file is kept beside, as %s; the server never reads it again. It still opens the secrets
of every copy of the store made before today: change at their source those a thief may have (docs/server.md, "A stolen key").
`, store.IdentityKeyPath(dir), retired)
	return nil
}

// printNewKeyPlan says what a new key stops, before it is asked for.
func printNewKeyPlan(w io.Writer, file string, p store.NewKeyReport) {
	fmt.Fprintf(w, "A new key for the box, store %s. The server must stay stopped while it is made.\n", file)
	fmt.Fprintf(w, "It replaces the key file, the CA key, the signing key, the sealing key and the push key.\n\nWhat stops working:\n")
	users := ""
	if len(p.Passwords) > 0 {
		users = ": " + strings.Join(p.Passwords, ", ")
	}
	fmt.Fprintf(w, "  - every password is removed (%d users%s); each needs a new one (massimo user passwd <name>)\n", len(p.Passwords), users)
	fmt.Fprintf(w, "  - every sign-in ends (%d sessions), and every one-time code (%d)\n", p.Sessions, p.Codes)
	fmt.Fprintf(w, "  - a browser that installed the box's CA certificate refuses the server until the new one is installed\n")
	fmt.Fprintf(w, "  - an app follows by itself only at an address that shows the box's own certificate; elsewhere it says it cannot check the server until it has\n")
	fmt.Fprintf(w, "  - every subscription to notifications goes (%d); at its next start the server sends each one last notification, and a browser subscribes again when its page is next opened\n", p.Subscriptions)
	fmt.Fprintf(w, "  - a backup made before gives nothing back that lets someone in; store restore -force adds only what is missing, without passwords or keys\n")
	fmt.Fprintf(w, "What stays: API keys (%d; revoke those the thief may have), second factors (%d) with their recovery codes,\n", p.APIKeys, p.Factors)
	fmt.Fprintf(w, "  the sealed secrets (%d), sealed again under the new key.\n\n", p.Secrets)
}

// newKeyCertificates makes the CA certificate and the server certificate
// of the new CA key, keeping the old CA's short name.
func newKeyCertificates(dir, short string, w io.Writer, log *slog.Logger) error {
	o, err := boxCommand(w)
	if err != nil {
		return err
	}
	o.Log = log
	if short != "" {
		o.Hostname = short
	}
	_, left, err := certs.IssueBox(o, nil)
	if err != nil {
		return err
	}
	c, err := certs.ReadCA(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "New CA certificate and server certificate made (CA key %s).\n", certs.KeyFingerprint(c.RawSubjectPublicKeyInfo))
	if len(left) > 0 {
		fmt.Fprintf(w, "  not in the certificate, outside what the CA may sign: %s\n", strings.Join(left, ", "))
	}
	return nil
}

// readYes reads one line and reports whether it says yes.
func readYes(r io.Reader) bool {
	a := strings.ToLower(strings.TrimSpace(readLine(r)))
	return a == "y" || a == "yes"
}

// readLine reads one line, a byte at a time, so that nothing after it is
// taken from r.
func readLine(r io.Reader) string {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				break
			}
			line = append(line, buf[0])
		}
		if err != nil {
			break
		}
	}
	return string(line)
}
