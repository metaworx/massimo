// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// certWatch is how often a source checks its certificate: a renewal 30
// days before the end needs no finer clock.
const certWatch = time.Hour

// addressWatchEvery is how often the box's certificate is held against the
// addresses of the LAN, where it is renewed for a new one
// (TLS.RenewForAddress). A look that finds it lacking none reads no file.
const addressWatchEvery = 30 * time.Second

// TLS names the public certificate of the server's port (internal/certs),
// as serve's -tls flags give it; the box's own certificate is served
// beside it in every mode.
type TLS struct {
	// Mode is off, files, self-signed or acme; "" is files where Cert
	// or Key is given, else off (TLSMode).
	Mode string
	// Cert and Key are the PEM files of files mode, re-read when they
	// change.
	Cert, Key string
	// Names, comma-separated: with off and self-signed, names and
	// addresses of the box's certificate, as LocalNames'; with acme, the
	// DNS names to get a certificate for; with files none, the
	// certificate has its own.
	Names string
	// LocalNames, comma-separated, are the names and addresses the box's
	// own certificate holds besides the box's own, in every mode.
	LocalNames string
	// ACMEEmail is the account's contact address, ACMEDirectory the
	// directory URL (Let's Encrypt's when empty).
	ACMEEmail, ACMEDirectory string
	// HTTP, with acme, is a plain address such as :80 also listened on
	// for the HTTP-01 challenge and a redirect to https://.
	HTTP string
	// DNSHook, with acme, gets the certificate by the DNS-01 challenge
	// through this executable.
	DNSHook string
	// RenewForAddress renews the box's own certificate, at a start and
	// while the server runs, where it lacks an IPv4 address of the LAN
	// (certs.LANAddresses) that its CA may sign, unless the server listens
	// on a loopback address alone. serve has no flag and no variable for
	// it: the server an app carries sets it (app/core), on a phone, where
	// no command makes a certificate.
	RenewForAddress bool
}

// lanAddresses lists the addresses of the LAN for RenewForAddress, and
// hostNames the host's own names, its addresses among them; a test swaps
// them to move its LAN.
var lanAddresses, hostNames = certs.LANAddresses, certs.Names

// renewFor lists the addresses whose absence from the box's certificate
// renews it: nil, for none, without RenewForAddress, and where listen is
// reached from this computer alone, since nobody on the LAN connects there.
func (o TLS) renewFor(listen string) func() []string {
	if !o.RenewForAddress || LoopbackListen(listen) {
		return nil
	}
	return lanAddresses
}

// TLSMode is the mode as it applies: "files" when only the files are
// given, "off" when nothing is.
func TLSMode(mode, certPath, keyPath string) string {
	if mode == "" {
		if certPath != "" || keyPath != "" {
			return "files"
		}
		return "off"
	}
	return mode
}

// The refusals CheckTLS words itself, so that a reload can say each by a
// code (cmd/massimo).
var (
	// ErrTLSHTTPWithoutACME is the HTTP-01 port set without TLS by acme.
	ErrTLSHTTPWithoutACME = errors.New("-tls-http goes with -tls acme")
	// ErrDNSHookWithoutACME is the DNS hook set without TLS by acme.
	ErrDNSHookWithoutACME = errors.New("-acme-dns-hook goes with -tls acme")
	// ErrTLSHTTPWithDNSHook is the HTTP-01 port set beside the DNS hook.
	ErrTLSHTTPWithDNSHook = errors.New("-tls-http is for the HTTP-01 challenge; with -acme-dns-hook the DNS-01 challenge needs no port")
	// ErrTLSFilesMissing is TLS from files without a certificate or a
	// key.
	ErrTLSFilesMissing = errors.New("-tls files needs -tls-cert and -tls-key (" + env.TLSCert + " and " + env.TLSKey + ")")
	// ErrTLSMode is a mode of TLS that is none, which its error names.
	ErrTLSMode = errors.New("want off, files, self-signed or acme")
)

// CheckTLS is what serve's start refuses of o before it makes the
// certificate source: the flags that go together, the mode, the files'
// pair, which it loads, and the names and hook of acme. It creates no
// directory and no certificate, so that a reload of the settings file
// can ask it what the next start would refuse (cmd/massimo); a
// self-signed certificate is made at the start, and refused only there.
func CheckTLS(o TLS) error {
	m := TLSMode(o.Mode, o.Cert, o.Key)
	if o.HTTP != "" && m != "acme" {
		return ErrTLSHTTPWithoutACME
	}
	if o.DNSHook != "" && m != "acme" {
		return ErrDNSHookWithoutACME
	}
	if o.DNSHook != "" && o.HTTP != "" {
		return ErrTLSHTTPWithDNSHook
	}
	switch m {
	case "off", "self-signed":
		return nil
	case "files":
		if o.Cert == "" || o.Key == "" {
			return ErrTLSFilesMissing
		}
		_, err := certs.OpenFiles(o.Cert, o.Key, nil)
		return err
	case "acme":
		if o.DNSHook != "" {
			return certs.CheckDNS01(certs.ParseNames(o.Names), o.DNSHook)
		}
		return certs.CheckACMENames(certs.ParseNames(o.Names))
	}
	return fmt.Errorf("-tls or %s %q: %w", env.TLS, m, ErrTLSMode)
}

// boxIdentity is what the box's own certificate is made of: the CA key of
// the key file, and the node id of the store, "" without one.
type boxIdentity struct {
	key  *ecdsa.PrivateKey
	node string
}

// identityOf is the box identity of the store, or, without one
// (Config.Addr), of the key file in the data directory, none where there
// is no key file: such a server serves a self-signed pair.
func identityOf(st *store.Store, dataDir string, log *slog.Logger) (boxIdentity, error) {
	if st != nil {
		return boxIdentity{key: st.CAKey(), node: st.NodeID()}, nil
	}
	key, err := store.ReadCAKey(dataDir)
	if errors.Is(err, fs.ErrNotExist) {
		return boxIdentity{}, nil
	}
	if err != nil {
		return boxIdentity{}, fmt.Errorf("serve: -data or %s: %w", env.DataVar, err)
	}
	log.Debug("the box's CA key read from the key file, without the store")
	return boxIdentity{key: key}, nil
}

// publicSource is the source of the public certificate o names, the
// owner's files' or Let's Encrypt's, nil for off and self-signed, which
// have none. What CheckTLS refuses it refuses first; it makes nothing of
// the box's own certificate, which needs the store's keys (boxSource).
func publicSource(o TLS, dataDir string, log *slog.Logger) (certs.Named, error) {
	if err := CheckTLS(o); err != nil {
		return nil, fmt.Errorf("serve: %w", err)
	}
	var src certs.Named
	var err error
	switch TLSMode(o.Mode, o.Cert, o.Key) {
	case "files":
		var f *certs.Files
		if f, err = certs.OpenFiles(o.Cert, o.Key, log); err == nil {
			src = f
		}
	case "acme":
		if o.DNSHook != "" {
			var d *certs.DNS01
			if d, err = certs.OpenDNS01(dataDir, certs.ParseNames(o.Names), o.ACMEEmail, o.ACMEDirectory, o.DNSHook, log); err == nil {
				src = d
			}
		} else {
			var a *certs.ACME
			if a, err = certs.OpenACME(dataDir, certs.ParseNames(o.Names), o.ACMEEmail, o.ACMEDirectory, log); err == nil {
				src = a
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("serve: %w", err)
	}
	return src, nil
}

// BoxSettings are the names the settings add to the box's own
// certificate under o, which the box CA's name limit permits: local those
// of MASSIMO_LOCAL_NAMES, in every mode ("off" among them names nobody),
// and names those of MASSIMO_TLS_NAMES with off and self-signed. With acme
// that variable holds the public certificate's names, and with files the
// certificate has its own.
func BoxSettings(o TLS) (local, names []string) {
	local = slices.DeleteFunc(certs.ParseNames(o.LocalNames), func(n string) bool { return strings.EqualFold(n, "off") })
	switch TLSMode(o.Mode, o.Cert, o.Key) {
	case "off", "self-signed":
		names = certs.ParseNames(o.Names)
	}
	return local, names
}

// BoxAdded are all the names of BoxSettings.
func BoxAdded(o TLS) []string {
	local, names := BoxSettings(o)
	return slices.Concat(local, names)
}

// Supplied is the public certificate of o as it can be read now, for a
// command beside the server, which makes no certificate of its own for a
// name that one covers; nil where o names none.
func Supplied(o TLS, dataDir string) (certs.Supplied, error) {
	src, err := publicSource(o, dataDir, slog.New(slog.DiscardHandler))
	if err != nil || src == nil {
		return nil, err
	}
	return src, nil
}

// PublicHosts are the host names of o's public certificate as it can be
// read now, for a command beside the server (massimo server link); none where o
// names no public certificate.
func PublicHosts(o TLS, dataDir string) ([]string, error) {
	src, err := publicSource(o, dataDir, slog.New(slog.DiscardHandler))
	if err != nil || src == nil {
		return nil, err
	}
	return certs.HostNames(src.Status().Names), nil
}

// BoxNames are the names of the box's own certificate, listen the API's
// address: the box's own, extra, and, where node is known, the host name
// the announcement gives it, which the announced url= names without a
// public URL (announce.HostName).
func BoxNames(listen string, extra []string, node string) []string {
	if node != "" {
		extra = append(slices.Clone(extra), announce.HostName(node))
	}
	return hostNames(ListenHost(listen), extra)
}

// boxSource is the source of the box's own certificate, which the
// server's port presents in every mode: the box CA's, or, without a key
// file (serve -addr), the self-signed pair of the data directory where o
// asks for one, else one held in memory, which writes nothing. It lists
// no name that public, nil for none, covers.
func boxSource(public certs.Named, o TLS, listen, dataDir string, box boxIdentity, log *slog.Logger) (certs.Source, error) {
	local, tlsNames := BoxSettings(o)
	names := BoxNames(listen, BoxAdded(o), box.node)
	var supplied certs.Supplied
	if public != nil {
		supplied = public
	}
	if TLSMode(o.Mode, o.Cert, o.Key) == "files" && len(certs.ParseNames(o.Names)) > 0 {
		log.Info("tls: "+env.TLSNames+" is ignored with files, the certificate file has its names; "+env.LocalNames+" names the box's own", "names", o.Names)
	}
	var src certs.Source
	var err error
	switch {
	case box.key != nil:
		src, err = certs.OpenBox(certs.BoxOptions{DataDir: dataDir, Key: box.key, NodeID: box.node, Names: names,
			Current: func() []string { return BoxNames(listen, BoxAdded(o), box.node) },
			Local:   local, TLSNames: tlsNames, Supplied: supplied, Files: TLSMode(o.Mode, o.Cert, o.Key) == "files", Log: log,
			RenewFor: o.renewFor(listen)})
	case TLSMode(o.Mode, o.Cert, o.Key) == "self-signed":
		src, err = certs.OpenSelfSigned(dataDir, names, log, nil)
	default:
		src, err = certs.NewMemory(certs.Uncovered(supplied, names), time.Now())
	}
	if err != nil {
		return nil, fmt.Errorf("serve: %w", err)
	}
	return src, nil
}

// tlsSource is the certificate source of the server's port: the box's own
// certificate (boxSource) and, where public is not nil (publicSource),
// that one for its names.
func tlsSource(public certs.Named, o TLS, listen, dataDir string, box boxIdentity, log *slog.Logger) (*certs.ByName, error) {
	own, err := boxSource(public, o, listen, dataDir, box, log)
	if err != nil {
		return nil, err
	}
	return certs.NewByName(own, public), nil
}

// ListenHost is the host of a listen address, "" for every interface.
func ListenHost(listen string) string {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return strings.Trim(listen, "[]")
	}
	return host
}

// serveHTTP serves hs on ln until ctx is done, ln saying which of its
// connections are TLS (portListener), then shuts down with a short grace.
// It returns once the requests still being answered have finished, or the
// grace is over, so that their audit rows are written before the store
// closes; Serve itself returns as soon as the listener is closed.
func serveHTTP(ctx context.Context, hs *http.Server, ln net.Listener) error {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(shutdown)
	}()
	if err := hs.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	<-stopped
	return nil
}

// BackupTLSFiles are the TLS files a server backup carries for o, with
// their roles (AP ServerBackup, Block 2): files mode's certificate and
// key, the server's own certificate and key, or the regular files of the
// ACME directory, the account key, the keys (.key) and the certificates
// (any other); none for off. The server's own certificate travels only
// with keyInBackups (-key-in-backups; AP ServerTrust, D20-D): its key
// alone would pose as the box to an app that pins the box's CA, and a
// restore without it issues a new certificate. A file not there yet, a
// certificate not ordered yet, is left out, so that the list is read at
// each backup.
func BackupTLSFiles(o TLS, dataDir string, keyInBackups bool) []serverbackup.TLSFile {
	var out []serverbackup.TLSFile
	add := func(role serverbackup.Role, path string) {
		if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
			out = append(out, serverbackup.TLSFile{Role: role, Path: path})
		}
	}
	switch TLSMode(o.Mode, o.Cert, o.Key) {
	case "files":
		add(serverbackup.RoleTLSCert, o.Cert)
		add(serverbackup.RoleTLSKey, o.Key)
	case "off", "self-signed":
		if !keyInBackups {
			break
		}
		cert, key := certs.BoxPaths(dataDir)
		if _, err := os.Stat(key); errors.Is(err, fs.ErrNotExist) {
			// The pair of the build before, which the next start replaces.
			cert, key = certs.SelfSignedPaths(dataDir)
		}
		add(serverbackup.RoleTLSCert, cert)
		add(serverbackup.RoleTLSKey, key)
	case "acme":
		dir, _ := certs.ACMEPaths(dataDir, "")
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			name := e.Name()
			switch {
			case strings.HasPrefix(name, "."), !e.Type().IsRegular():
			case name == certs.AccountKeyFile:
				add(serverbackup.RoleACMEAccount, filepath.Join(dir, name))
			case strings.HasSuffix(name, ".key"):
				add(serverbackup.RoleACMEKey, filepath.Join(dir, name))
			default:
				add(serverbackup.RoleACMECert, filepath.Join(dir, name))
			}
		}
	}
	return out
}

// RestoreTLSPlace is where a restore of a server backup puts its TLS
// files for o (AP ServerBackup, Block 5): files mode's certificate and
// key, else the place of the server's own certificate in the data
// directory, and the ACME directory, whichever the box serves; the paths
// of the box that made the backup are not taken, since a new box's can
// differ.
func RestoreTLSPlace(o TLS, dataDir string) serverbackup.TLSPlace {
	var p serverbackup.TLSPlace
	p.ACMEDir, _ = certs.ACMEPaths(dataDir, "")
	if TLSMode(o.Mode, o.Cert, o.Key) == "files" {
		p.Cert, p.Key = o.Cert, o.Key
	} else {
		p.Cert, p.Key = certs.BoxPaths(dataDir)
		p.KeyIssued = true
	}
	return p
}
