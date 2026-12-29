// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/safefile"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/store"
)

// runTLS handles massimo tls show | self-signed | ca: the certificate
// serve presents, by the settings in effect, a new server certificate
// under the box's CA into the data directory's tls/, which a running
// serve takes up at the next connection, and the CA certificate for a
// browser to install. Like store, it runs as the service user beside the
// server.
func runTLS(args []string) error { return tlsCommand(args, os.Stdout) }

func tlsCommand(args []string, w io.Writer) error {
	usage := func() {
		fmt.Fprint(os.Stderr, `usage: massimo [-data <dir>] tls show | self-signed [-names <name,...>] | ca [-renew] [<file>]

  show         the certificates serve presents: the public one of MASSIMO_TLS (files, or for acme the one
               cached for each name of MASSIMO_TLS_NAMES) and the box's own, their names, expiry and
               fingerprint, the box's CA, its fingerprints and the names it may sign, and whom serve answers
               in plain HTTP
  self-signed  make a new server certificate for the box's names, signed by the box's CA, in <data>/tls/;
               a running serve takes it up at the next connection, and a browser without
               the CA installed asks once more; the CA signs the local names and addresses and those of
               MASSIMO_LOCAL_NAMES (and of MASSIMO_TLS_NAMES with off and self-signed); a name the
               public certificate covers is that one's; a host name the service listens on
               (MASSIMO_LISTEN, set by its unit) goes in -names, which are kept for later
               certificates until -names is given again
  ca           write the box's CA certificate (PEM) to <file>, or print it, to install it in a browser
  ca -renew    make the CA certificate again from the current settings alone, so that names taken
               out of them go out of it, its short name kept, and write it to <file> where one is given

`+dataDirUsage("tls", "show"))
	}
	if len(args) == 0 {
		usage()
		return errors.New("tls: which command?")
	}
	switch args[0] {
	case "show":
		fs := flag.NewFlagSet("tls show", flag.ContinueOnError)
		fs.Usage = usage
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if err := noLeftover(fs); err != nil {
			return err
		}
		printTLS(w) // what massimo config prints of it
	case "self-signed":
		return tlsSelfSigned(args[1:], w, usage)
	case "ca":
		return tlsCA(args[1:], w, usage)
	default:
		usage()
		return fmt.Errorf("tls: unknown command %q", args[0])
	}
	return nil
}

// tlsCA is "massimo tls ca": the box's CA certificate, with -renew made
// again first.
func tlsCA(args []string, w io.Writer, usage func()) error {
	fs2 := flag.NewFlagSet("tls ca", flag.ContinueOnError)
	renew := fs2.Bool("renew", false, "make the CA certificate again from the current settings alone, narrowed to them")
	fs2.Usage = usage
	// The file may stand before -renew or after it.
	var files []string
	for {
		if err := fs2.Parse(args); err != nil {
			return err
		}
		if fs2.NArg() == 0 {
			break
		}
		files, args = append(files, fs2.Arg(0)), fs2.Args()[1:]
	}
	if len(files) > 1 {
		usage()
		return errors.New("tls ca: at most one file")
	}
	file := ""
	if len(files) == 1 {
		file = files[0]
	}
	if *renew {
		if err := tlsRenewCA(w); err != nil {
			return err
		}
		if file == "" {
			fmt.Fprintln(w, "write it to a file, to install it, with: massimo tls ca <file>")
			return nil
		}
	}
	ca, err := certs.ReadCA(dataDir())
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("tls: no CA certificate in %s yet: serve makes it at its start, or make it now with: massimo tls self-signed", filepath.Dir(certs.CAPath(dataDir())))
	}
	if err != nil {
		return err
	}
	b := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw})
	if file == "" {
		_, err = w.Write(b)
		return err
	}
	if err := safefile.Write(file, b, safefile.Options{Mode: 0o644}); err != nil {
		return fmt.Errorf("tls ca: %w", err)
	}
	fmt.Fprintf(w, "wrote %s; fingerprint %s\n", file, certs.Fingerprint(ca.Raw))
	return nil
}

// tlsRenewCA is "massimo tls ca -renew".
func tlsRenewCA(w io.Writer) error {
	o, err := boxCommand(w)
	if err != nil {
		return err
	}
	ca, had, err := certs.RenewCA(o)
	if err != nil {
		return err
	}
	dns, ips := certs.LimitOf(ca).Strings()
	fmt.Fprintf(w, "made the box's CA certificate again, from the current settings: %s\n", certs.CAPath(dataDir()))
	fmt.Fprintf(w, "fingerprint:   %s\n", certs.Fingerprint(ca.Raw))
	fmt.Fprintf(w, "may sign:      names %s; addresses %s\n", strings.Join(dns, ", "), strings.Join(ips, ", "))
	if had {
		fmt.Fprintln(w, "devices that installed the old one keep the wider limit until they install the new one")
	}
	fmt.Fprintln(w, "a running serve takes up its certificate at the next connection; one started with other settings widens the CA again until it is restarted")
	return nil
}

// boxCommand are the box certificate's options as serve has them, by the
// settings in effect, for a command beside it; w takes the notes and
// warnings.
func boxCommand(w io.Writer) (certs.BoxOptions, error) {
	key, err := store.ReadCAKey(dataDir())
	if errors.Is(err, fs.ErrNotExist) {
		return certs.BoxOptions{}, fmt.Errorf("tls: no key file in %s yet: serve makes it at its first start, and the server certificate with it", dataDir())
	}
	if err != nil {
		return certs.BoxOptions{}, fmt.Errorf("tls: %w", err)
	}
	mode := tlsSettings()
	supplied, err := serve.Supplied(mode, dataDir())
	if err != nil {
		fmt.Fprintf(w, "note:          the public certificate cannot be read, so its names are not left to it: %v\n", err)
	}
	// The node id, from which the name serve announces comes.
	node := ""
	if st, err := openStoreToRead(); err == nil {
		node = st.NodeID()
		st.Close()
	} else if !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(w, "note:          the announced name massimo-<id>.local is not in the certificate, the store is not read: %v\n", err)
	}
	local, tlsNames := serve.BoxSettings(mode)
	return certs.BoxOptions{DataDir: dataDir(), Key: key, Local: local, TLSNames: tlsNames, Supplied: supplied,
		Files: serve.TLSMode(mode.Mode, mode.Cert, mode.Key) == "files",
		Names: serve.BoxNames(os.Getenv("MASSIMO_LISTEN"), serve.BoxAdded(mode), node),
		Warn:  func(msg string) { fmt.Fprintf(w, "warning:       %s\n", msg) }}, nil
}

// tlsSelfSigned is "massimo tls self-signed": a new server certificate
// under the box's CA, whose key derives from the key file.
func tlsSelfSigned(args []string, w io.Writer, usage func()) error {
	fs2 := flag.NewFlagSet("tls self-signed", flag.ContinueOnError)
	names := fs2.String("names", "", "names and addresses the certificate holds besides the box's own and those of the settings, comma-separated, kept for later issues in the place of those given before (-names \"\" takes them out; without -names they stay); what the box's CA may not sign goes into "+localNamesVar+" first")
	fs2.Usage = usage
	if err := fs2.Parse(args); err != nil {
		return err
	}
	if err := noLeftover(fs2); err != nil {
		return err
	}
	// Names given on the command line are asked for and kept; those of the
	// settings that the CA may not sign are left out, as serve leaves them
	// out.
	var required []string // nil: those given before stay
	fs2.Visit(func(f *flag.Flag) {
		if f.Name == "names" {
			required = append([]string{}, certs.ParseNames(strings.ToLower(*names))...)
		}
	})
	o, err := boxCommand(w)
	if err != nil {
		return err
	}
	st, left, err := certs.IssueBox(o, required)
	if err != nil {
		return err
	}
	certPath, keyPath := certs.BoxPaths(dataDir())
	fmt.Fprintf(w, "wrote %s and %s\n", certPath, keyPath)
	fmt.Fprintf(w, "names:         %s\n", strings.Join(st.Names, ", "))
	if len(left) > 0 {
		fmt.Fprintf(w, "left out:      %s (outside the names the box's CA may sign; add them to %s)\n", strings.Join(left, ", "), localNamesVar)
	}
	if public := certs.Missing(certs.Uncovered(o.Supplied, o.Names), o.Names); len(public) > 0 {
		fmt.Fprintf(w, "left out:      %s (the public certificate is for them)\n", strings.Join(public, ", "))
	}
	fmt.Fprintf(w, "expires:       %s\n", st.NotAfter.Format("2006-01-02"))
	fmt.Fprintf(w, "fingerprint:   %s\n", st.Fingerprint)
	fmt.Fprintln(w, "a running serve presents it from the next connection; a browser without the box's CA installed asks once more")
	return nil
}
