// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// runConfig prints the MASSIMO_* settings in effect. A secret's value
// and that of a name Massimo does not know (hidden) are redacted to
// their length, as GET /api/v1/config leaves them out, so the output can
// be pasted into a bug report; a Cube key or IV left over from the
// portal commands is named as ignored (env.Removed). The notes on the
// settings file follow the settings, as they name lines by their numbers
// and never a value.
func runConfig(args []string) error {
	fs := newFlagSet(cmdServerSettings)
	snFlag(fs)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), "usage: massimo server settings\n\nShow the settings in effect (env file, selected Cube, variables), with\nsecrets redacted.\n\n")
		fs.PrintDefaults()
	}
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	fmt.Println(envFileLine())
	src := "none"
	switch {
	case snExplicit:
		src = "-sn"
	case selectedSN != "":
		src = env.SN
	}
	fmt.Println(dataDirLine())
	fmt.Printf("log level:     %s\n", logLevelState())
	fmt.Printf("selected cube: %s (from %s)\n", orNone(selectedSN), src)
	fmt.Println("for the commands (serve takes these from its store, see below):")
	fmt.Printf("address:       %s\n", orNone(cubeEnv(env.Address)))
	fmt.Printf("hidden:        %s\n", orNone(cubeEnv(env.Ignore)))
	fmt.Printf("proxy:         %s\n", orNone(cubeEnv(env.Proxy)))
	fmt.Printf("proxy serial:  %s\n", orNone(cubeEnv(env.ProxySerial)))
	fmt.Printf("name:          %s\n", orNone(cubeEnv(env.Name)))
	printTLS(os.Stdout)
	printVariables(os.Stdout)
	printNotes(os.Stdout, startNotes)
	printStore(os.Stdout)
	return nil
}

// printVariables prints every MASSIMO_* variable in effect, a line
// each, with where it came from, a hidden value redacted to its length,
// and a note on a name the program ignores or does not know
// (massimoNames).
func printVariables(w io.Writer) {
	fmt.Fprintln(w, "\nvariables:")
	for _, k := range massimoNames() {
		v := os.Getenv(k)
		if hidden(k) {
			v = redact(v)
		}
		src := env.Source(k)
		note := ""
		switch key := env.NameKey(k); {
		case env.Removed(key):
			note = "   <- ignored: the portal commands were removed (archive/portal)"
		case !env.Known(key):
			note = "   <- unknown name, typo?"
		}
		fmt.Fprintf(w, "  %-40s %-45s (%s)%s\n", k, v, src, note)
	}
}

// printNotes prints the notes on the settings file as the start read it,
// a line each, under the settings; nothing where it has none.
func printNotes(w io.Writer, notes []env.Note) {
	if len(notes) == 0 {
		return
	}
	fmt.Fprintln(w, "\nthe settings file, lines set aside:")
	for _, n := range notes {
		fmt.Fprintf(w, "  %s\n", n.Text)
	}
}

// hidden reports whether massimo server settings and GET /api/v1/config hide a
// variable's value: a secret's (server.SecretVariable, a name in any
// case), and that of a name Massimo does not know, which the rule by
// name misses where it holds a secret, MASSIMO_API_TOKEN_OLD (AP
// StartConfiguration, D65-A). A known name keeps the rule by name.
func hidden(k string) bool {
	return server.SecretVariable(k) || !env.Known(env.NameKey(k))
}

// massimoNames are the MASSIMO_* variables in effect, sorted, each named
// as the environment holds it, which on Windows may be in any case: the
// start reads such a name there (env.NameKey; AP StartConfiguration,
// D53-A).
func massimoNames() []string {
	var names []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(env.NameKey(k), "MASSIMO_") {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	return names
}

// configView is what massimo server settings shows, for GET /api/v1/config
// (☰ → System info): the settings file, the data
// directory, the address serve listens on, its TLS mode, the log level
// and every MASSIMO_* variable with where it came from, a hidden value
// left out and marked as a secret's, which the web UI shows beside the
// unknown name's mark. The command's own text stays as it is; both are
// made of the same helpers.
func configView(listen, tls string) server.ConfigView {
	file := env.File()
	_, err := os.Stat(file)
	v := server.ConfigView{File: file, FileFound: err == nil, DataDir: dataDir(), Listen: listen, TLS: tls, LogLevel: logLevelState()}
	for _, k := range massimoNames() {
		cv := server.ConfigVariable{Name: k, Source: env.Source(k), Unknown: !env.Known(env.NameKey(k))}
		if hidden(k) {
			cv.Secret = true
		} else {
			cv.Value = os.Getenv(k)
		}
		v.Variables = append(v.Variables, cv)
	}
	return v
}

// openStoreToRead opens the data directory's store read-only, or says
// why it cannot.
func openStoreToRead() (*store.Store, error) {
	return store.OpenReadOnly(dataDir(), store.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

// logLevelState says which level the commands log at and where it
// came from, or why it is refused.
func logLevelState() string {
	v := os.Getenv(env.LogLevel)
	l, err := parseLogLevel(v)
	switch {
	case err != nil:
		return "invalid: " + err.Error()
	case v == "":
		return "info (default)"
	}
	return strings.ToLower(l.String()) + " (" + env.LogLevel + ", " + env.Source(env.LogLevel) + ")"
}

// envFileLine is config's line on the settings file: which, whether it
// was found, and whether it is the service user's default; none with
// -no-env.
func envFileLine() string {
	if noEnv {
		return "env file:      none (-no-env)"
	}
	file := env.File()
	state := "not found"
	if _, err := os.Stat(file); err == nil {
		state = "loaded"
	}
	if serviceDefaults {
		state += "; the service user's default, -env for another"
	}
	return fmt.Sprintf("env file:      %s (%s)", file, state)
}

// dataDirLine is config's line on the data directory: which, its store,
// and whether it is the service user's default.
func dataDirLine() string {
	state := storeState()
	if serviceDefaults && os.Getenv(env.DataVar) == "" {
		state += "; the service user's default"
	}
	return fmt.Sprintf("data dir:      %s (%s)", dataDir(), state)
}

// storeState says whether the data directory has a store and its
// version.
func storeState() string {
	st, err := openStoreToRead()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "no " + store.FileName + " yet; serve creates it"
	case err != nil:
		return store.FileName + ": " + err.Error()
	}
	defer st.Close()
	v, _ := st.SchemaVersion()
	return fmt.Sprintf("%s, schema version %d, node %s", store.FileName, v, st.NodeID())
}

// plainLookup looks up the hosts of massimo server settings's tie of the plain
// lines (serve.PlainRow): nil, the system's resolver, as serve's; the
// tests' own, which answers without the network.
var plainLookup serve.HostLookup

// printStore prints, for each Cube serve would serve, every value of the
// settings file's kind and where it comes from: the store (which wins),
// or the file (a Cube the store does not know yet, added at serve's next
// start), with the file's line where it differs.
func printStore(w io.Writer) {
	file, plain, err := serve.FileCubes(selectedSN, os.Environ())
	if err != nil {
		fmt.Fprintf(w, "\nsettings file: %v\n", err)
		return
	}
	var rows []store.Cube
	if st, err := openStoreToRead(); err == nil {
		rows, err = st.Cubes(context.Background())
		if sn, _ := st.PlainSerial(context.Background()); sn != "" && plain != nil {
			plain.Serial = sn
			file, plain = append(file, *plain), nil
		} else if plain != nil {
			if row, ok, _ := serve.PlainRow(context.Background(), rows, *plain, plainLookup); ok {
				// serve ties the plain lines to the Cube at their
				// address at its next start, by name or IP, with the
				// same lookup; to none where several have its IP.
				plain.Serial = row.Serial
				file, plain = append(file, *plain), nil
			}
		}
		st.Close()
		if err != nil {
			fmt.Fprintf(w, "\nstore: %v\n", err)
		}
	}
	byFile := map[string]store.FileCube{}
	for _, fc := range file {
		byFile[store.NormalSerial(fc.Serial)] = fc
	}
	fmt.Fprintln(w, "\ncubes for serve (the store wins; the file's lines add a Cube the store does not know):")
	shown := map[string]bool{}
	value := func(field, v, src string) {
		fmt.Fprintf(w, "    %-14s %-30s (%s)\n", field, orNone(v), src)
	}
	for _, row := range rows {
		if !row.Configured && row.Source == store.SourceDiscovery {
			fmt.Fprintf(w, "  %s  found on the LAN at %s, not configured\n", row.Serial, orNone(row.DiscoveredAddress))
			if _, ok := byFile[row.Serial]; !ok {
				continue
			}
		}
		shown[row.Serial] = true
		fc, inFile := byFile[row.Serial]
		state := "configured"
		if !row.Configured {
			state = "removed, not served"
			if row.Source == store.SourceDiscovery {
				state = "found; added from the file at serve's next start"
			}
		}
		fmt.Fprintf(w, "  %s  in the store (source %s), %s\n", row.Serial, row.Source, state)
		diffs := map[string]store.Difference{}
		for _, d := range store.Differences(row, fc) {
			diffs[d.Field] = d
		}
		for _, f := range store.Fields {
			src := "store"
			if fv, ok := fc.Values[f]; inFile && ok {
				if d, differs := diffs[f]; differs {
					src = fmt.Sprintf("store; the file's %s=%s differs and is ignored", d.Variable, d.File)
				} else {
					src = "store, same as " + fv.Variable
				}
			}
			v := store.StoreValue(row, f)
			if f == store.FieldAddress && row.FollowDiscovery {
				v = strings.TrimSpace(v + " (follows discovery)")
			}
			value(f, v, src)
		}
	}
	for _, fc := range file {
		if shown[store.NormalSerial(fc.Serial)] {
			continue
		}
		fmt.Fprintf(w, "  %s  in the settings file only; added to the store at serve's next start\n", fc.Serial)
		for _, f := range store.Fields {
			if fv, ok := fc.Values[f]; ok {
				value(f, fv.Value, "file, "+fv.Variable)
			}
		}
	}
	if plain != nil {
		fmt.Fprintln(w, "  (serial not known yet)  the plain lines; added to the store once the Cube reports its serial")
		for _, f := range store.Fields {
			if fv, ok := plain.Values[f]; ok {
				value(f, fv.Value, "file, "+fv.Variable)
			}
		}
	}
	if len(rows) == 0 && len(file) == 0 && plain == nil {
		fmt.Fprintln(w, "  (none)")
	}
}

// printTLS says which certificates the server's port presents, the
// public one of MASSIMO_TLS and the box's own, each with its names,
// expiry and fingerprint when the files can be read here (they belong to
// the service user), and whom it answers in plain HTTP.
func printTLS(w io.Writer) {
	defer printPlainHTTP(w)
	certPath, keyPath := os.Getenv(tlsCertVar), os.Getenv(tlsKeyVar)
	mode := serve.TLSMode(os.Getenv(tlsVar), certPath, keyPath)
	switch mode {
	case "off":
		printBoxTLS(w, "tls:           off (no public certificate")
		return
	case "self-signed":
		printBoxTLS(w, "tls:           self-signed (")
		return
	}
	days, err := hstsDays(os.Getenv(hstsVar))
	hsts := fmt.Sprintf("%d days", days)
	if err != nil {
		hsts = "invalid: " + os.Getenv(hstsVar)
	}
	switch mode {
	case "acme":
		fmt.Fprintf(w, "tls:           acme (hsts %s)\n", hsts)
		printACME(w)
	case "files":
		fmt.Fprintf(w, "tls:           %s (cert %s, key %s; hsts %s)\n", mode, orNone(certPath), orNone(keyPath), hsts)
		if certPath != "" && keyPath != "" {
			printCertificate(w, mode, certPath, keyPath)
		}
	default:
		fmt.Fprintf(w, "tls:           %s (no such mode; serve's start refuses it)\n", mode)
		return
	}
	printBoxTLS(w, "box cert:      for every other name and address (")
}

// tlsSettings are the settings of TLS in effect.
func tlsSettings() serve.TLS {
	return serve.TLS{Mode: os.Getenv(tlsVar), Cert: os.Getenv(tlsCertVar), Key: os.Getenv(tlsKeyVar), Names: os.Getenv(tlsNamesVar),
		LocalNames: os.Getenv(localNamesVar), ACMEDirectory: os.Getenv(acmeDirectoryVar), DNSHook: os.Getenv(acmeDNSHookVar)}
}

// printPlainHTTP says whom the port answers in plain HTTP.
func printPlainHTTP(w io.Writer) {
	line := "this computer and the trusted proxies (" + env.TrustedProxies + ")"
	p, err := server.ParsePlainHTTP(os.Getenv(env.PlainHTTP))
	switch {
	case err != nil:
		line += "; " + env.PlainHTTP + " invalid: " + os.Getenv(env.PlainHTTP)
	case p.All:
		line = "everyone (" + env.PlainHTTP + "=all)"
	case len(p.From) > 0:
		line += ", and " + p.String() + " (" + env.PlainHTTP + ")"
	}
	fmt.Fprintf(w, "plain http:    %s\n", line)
}

// printBoxTLS prints, for config and tls show, the server's own
// certificate and the box's CA that signed it, its fingerprints and what
// it may sign; before the first start with the CA, the self-signed pair
// the next start replaces. head opens its first line, up to the
// directory.
func printBoxTLS(w io.Writer, head string) {
	certPath, keyPath := certs.BoxPaths(dataDir())
	sep := ""
	if !strings.HasSuffix(head, "(") {
		sep = "; "
	}
	fmt.Fprintf(w, "%s%s%s)\n", head, sep, filepath.Dir(certPath))
	// The names the settings add; with acme MASSIMO_TLS_NAMES holds the
	// public certificate's.
	mode := tlsSettings()
	if names := serve.BoxAdded(mode); len(names) > 0 {
		fmt.Fprintf(w, "               names given: %s\n", strings.Join(names, ", "))
	}
	if serve.TLSMode(mode.Mode, mode.Cert, mode.Key) == "files" && mode.Names != "" {
		fmt.Fprintf(w, "               %s is ignored with files; %s names the box's own\n", tlsNamesVar, localNamesVar)
	}
	if _, err := os.Stat(certPath); errors.Is(err, fs.ErrNotExist) {
		old, oldKey := certs.SelfSignedPaths(dataDir())
		if _, err := os.Stat(oldKey); err == nil {
			printCertificate(w, "self-signed", old, oldKey)
			fmt.Fprintf(w, "               serve replaces it at its next start with a certificate that the box's CA signs\n")
			return
		}
		fmt.Fprintf(w, "               no certificate in %s yet: serve makes one at its start\n", filepath.Dir(certPath))
		return
	}
	printCertificate(w, "self-signed", certPath, keyPath)
	ca, err := certs.ReadCA(dataDir())
	if err != nil {
		fmt.Fprintf(w, "               cannot read the box's CA certificate here: %v\n", err)
		return
	}
	limit := certs.LimitOf(ca)
	dns, ips := limit.Strings()
	fmt.Fprintf(w, "               signed by the box's CA: a browser warns once per device until the CA is installed (massimo tls ca)\n")
	fmt.Fprintf(w, "box CA key:    %s (what an app pins)\n", certs.KeyFingerprint(ca.RawSubjectPublicKeyInfo))
	fmt.Fprintf(w, "box CA:        %s; expires %s\n", certs.Fingerprint(ca.Raw), ca.NotAfter.Format("2006-01-02"))
	fmt.Fprintf(w, "               may sign server certificates for the names %s\n", strings.Join(dns, ", "))
	if len(limit.Excluded) > 0 {
		fmt.Fprintf(w, "               but none below %s\n", strings.Join(limit.Excluded, ", "))
	}
	fmt.Fprintf(w, "               and the addresses %s\n", strings.Join(ips, ", "))
}

// printACME prints, for config and tls show, the certificate autocert
// cached for each name of MASSIMO_TLS_NAMES, or that there is none yet.
func printACME(w io.Writer) {
	dir, _ := certs.ACMEPaths(dataDir(), "")
	names := certs.ParseNames(os.Getenv(tlsNamesVar))
	if hook := os.Getenv(acmeDNSHookVar); hook != "" {
		fmt.Fprintf(w, "source:        acme by DNS-01 (%s; names %s; directory %s; hook %s)\n", dir, orNone(strings.Join(names, ", ")), orNone(os.Getenv(acmeDirectoryVar)), hook)
		if len(names) == 0 {
			return
		}
		certPath, keyPath := certs.DNS01Paths(dataDir(), names[0])
		if _, err := os.Stat(certPath); err != nil {
			fmt.Fprintf(w, "               no certificate yet (serve orders one at its start)\n")
			return
		}
		printCertificate(w, "acme", certPath, keyPath)
		return
	}
	fmt.Fprintf(w, "source:        acme (%s; names %s; directory %s; http %s)\n", dir, orNone(strings.Join(names, ", ")), orNone(os.Getenv(acmeDirectoryVar)), orNone(os.Getenv(tlsHTTPVar)))
	for _, n := range names {
		st, err := certs.LoadACMECache(dataDir(), n)
		if err != nil {
			fmt.Fprintf(w, "               %s: no certificate yet (serve orders one at its start)\n", n)
			continue
		}
		fmt.Fprintf(w, "               %s: expires %s; fingerprint %s\n", n, st.NotAfter.Format("2006-01-02"), st.Fingerprint)
	}
}

// printCertificate prints a certificate's names, expiry and fingerprint
// under a line of config or tls show.
func printCertificate(w io.Writer, mode, certPath, keyPath string) {
	_, st, err := certs.Load(mode, certPath, keyPath)
	if err != nil {
		fmt.Fprintf(w, "               cannot read the certificate here: %v\n", err)
		return
	}
	fmt.Fprintf(w, "               names %s; expires %s; fingerprint %s\n", strings.Join(st.Names, ", "), st.NotAfter.Format("2006-01-02"), st.Fingerprint)
	if st.SelfSigned {
		fmt.Fprintf(w, "               self-signed: browsers warn once per device; compare this fingerprint there\n")
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

// redact shows only whether a secret is set and how long it is.
func redact(s string) string {
	if s == "" {
		return "(unset)"
	}
	hexDigits := 0
	for _, c := range strings.TrimLeft(s, "kK") {
		if strings.ContainsRune("0123456789abcdefABCDEF", c) {
			hexDigits++
		}
	}
	return fmt.Sprintf("set (%d characters, %d hex digits)", len(s), hexDigits)
}
