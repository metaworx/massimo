// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
)

// The TLS of the installed service: -tls-cert and -tls-key are copied
// beside the settings, owned by the service user, and the settings file
// gets MASSIMO_TLS, MASSIMO_TLS_CERT and MASSIMO_TLS_KEY, which serve
// reads at its start (docs/store.md section 4) and later installs keep,
// as they keep -listen. The update helper's health URL follows: https://
// where the settings say the server has TLS.
const (
	// The variables serve reads, named once in internal/env.
	tlsVar        = env.TLS
	tlsCertVar    = env.TLSCert
	tlsKeyVar     = env.TLSKey
	tlsNamesVar   = env.TLSNames
	localNamesVar = env.LocalNames
	acmeEmail     = env.ACMEEmail
	acmeDirectory = env.ACMEDirectory
	tlsHTTPVar    = env.TLSHTTP
	acmeDNSHook   = env.ACMEDNSHook
	// The owner's files beside the settings.
	certName = "cert.pem"
	keyName  = "key.pem"
)

// tlsMode is Options.TLS as it applies: "files" when only the files are
// given, "" when nothing is.
func (o Options) tlsMode() string {
	if o.TLS == "" && (o.TLSCert != "" || o.TLSKey != "") {
		return "files"
	}
	return o.TLS
}

// checkTLS refuses TLS options that cannot be installed: those that do
// not go together, or name a file that is not there, the hook of
// -acme-dns-hook under Root. A relative hook is refused on every
// system, abs saying what is absolute on the installed one (AP
// StartConfiguration, D66-A): the service runs the hook from its own
// working directory, not install's, so install asks for the absolute
// path. What serve's start refuses of them is checkSettingsFile's.
func (o Options) checkTLS(abs func(string) bool) error {
	switch o.tlsMode() {
	case "":
		return nil
	case "off":
		if o.TLSCert != "" || o.TLSKey != "" {
			return errors.New("-tls off and -tls-cert or -tls-key exclude each other")
		}
		return nil
	case "files":
		if o.TLSCert == "" || o.TLSKey == "" {
			return errors.New("-tls files needs -tls-cert and -tls-key")
		}
		for _, p := range []string{o.TLSCert, o.TLSKey} {
			if _, err := os.Stat(p); err != nil {
				return fmt.Errorf("-tls: %v", err)
			}
		}
		return nil
	case "self-signed":
		if o.TLSCert != "" || o.TLSKey != "" {
			return errors.New("-tls self-signed and -tls-cert or -tls-key exclude each other")
		}
		return nil
	case "acme":
		if o.TLSCert != "" || o.TLSKey != "" {
			return errors.New("-tls acme and -tls-cert or -tls-key exclude each other")
		}
		if o.TLSNames == "" {
			return errors.New("-tls acme needs -tls-names, the DNS name the certificate is for")
		}
		if o.ACMEDirectory != "" {
			if u, err := url.Parse(o.ACMEDirectory); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				return fmt.Errorf("-acme-directory %q: want the directory's URL, such as https://acme-staging-v02.api.letsencrypt.org/directory", o.ACMEDirectory)
			}
		}
		if o.TLSHTTP != "" {
			if _, _, err := readListen(o.TLSHTTP); err != nil {
				return fmt.Errorf("-tls-http %q: %w", o.TLSHTTP, err)
			}
		}
		if o.ACMEDNSHook != "" {
			if o.TLSHTTP != "" {
				return errors.New("-tls-http is for the HTTP-01 challenge; with -acme-dns-hook the DNS-01 challenge needs no port")
			}
			if !abs(o.ACMEDNSHook) {
				return fmt.Errorf("-acme-dns-hook %q: give the hook's absolute path", o.ACMEDNSHook)
			}
			hook := o.ACMEDNSHook
			if o.Root != "" {
				hook = filepath.Join(o.Root, hook)
			}
			fi, err := os.Stat(hook)
			if err != nil {
				return fmt.Errorf("-acme-dns-hook: %v", err)
			}
			if runtime.GOOS != "windows" && fi.Mode()&0o111 == 0 {
				return fmt.Errorf("-acme-dns-hook %s is not executable", o.ACMEDNSHook)
			}
		}
		return nil
	default:
		return fmt.Errorf("-tls %q: want off, files, self-signed or acme", o.TLS)
	}
}

// unixAbs says whether p is an absolute path of Linux's or macOS's,
// which starts with "/", on any system, so that an install under -root
// checks it as the box would.
func unixAbs(p string) bool { return strings.HasPrefix(p, "/") }

// modeVars are the TLS variables an install's -tls sets; it removes the
// others, so that a variable of the mode before (-tls-http, a DNS hook,
// which serve refuses outside acme) does not outlive a switch. One stays
// where the new mode reads it without being given: MASSIMO_TLS_NAMES,
// which with off and self-signed names the box's certificate.
var modeVars = []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, acmeEmail, acmeDirectory, tlsHTTPVar, acmeDNSHook}

// tlsSettings are the TLS variables the -tls options set in the
// settings file, files mode's naming cert and key; none where -tls keeps
// what the file says. The others of modeVars go from the file.
func (o Options) tlsSettings(cert, key string) [][2]string {
	switch o.tlsMode() {
	case "off", "self-signed":
		// The server makes its certificate at its start, as the service
		// user, into the data directory, which it may write.
		vars := [][2]string{{tlsVar, o.tlsMode()}}
		if o.TLSNames != "" {
			vars = append(vars, [2]string{tlsNamesVar, o.TLSNames})
		}
		return vars
	case "acme":
		// The server orders the certificate at its start, into the data
		// directory's tls/acme/.
		vars := [][2]string{{tlsVar, "acme"}, {tlsNamesVar, o.TLSNames}}
		if o.ACMEEmail != "" {
			vars = append(vars, [2]string{acmeEmail, o.ACMEEmail})
		}
		if o.ACMEDirectory != "" {
			vars = append(vars, [2]string{acmeDirectory, o.ACMEDirectory})
		}
		if o.TLSHTTP != "" {
			vars = append(vars, [2]string{tlsHTTPVar, o.TLSHTTP})
		}
		if o.ACMEDNSHook != "" {
			vars = append(vars, [2]string{acmeDNSHook, o.ACMEDNSHook})
		}
		return vars
	case "files":
		return [][2]string{{tlsVar, "files"}, {tlsCertVar, cert}, {tlsKeyVar, key}}
	}
	return nil
}

// tlsFiles installs the TLS options: the files copied to certDst and
// keyDst (system paths; owned by the service user where chown is set,
// else the directory's rights hold), and the variables set in the
// settings file env (tlsSettings), those of modeVars the mode does not
// set removed.
func (in *installer) tlsFiles(certDst, keyDst, env string, chown bool) error {
	switch in.tlsMode() {
	case "":
		return nil
	case "files": // the files first, below
	default:
		return in.setSettings(env, chown, append(in.tlsSettings(certDst, keyDst), in.movedNames(env)...))
	}
	for _, f := range [][2]string{{in.TLSCert, certDst}, {in.TLSKey, keyDst}} {
		in.say("copy %s to %s", f[0], f[1])
		if !in.DryRun {
			b, err := os.ReadFile(f[0])
			if err != nil {
				return err
			}
			if err := writeAtomic(in.path(f[1]), b, 0o600); err != nil {
				return err
			}
		}
		if chown {
			if err := in.run("chown", "-h", in.svcUser+":"+in.svcUser, in.path(f[1])); err != nil {
				return err
			}
		}
	}
	return in.setSettings(env, chown, append(in.tlsSettings(certDst, keyDst), in.movedNames(env)...))
}

// movedNames are the lines that keep the box's certificate its names where
// -tls files or acme takes MASSIMO_TLS_NAMES from it: those the line held
// with off or self-signed, and the new one does not, go into
// MASSIMO_LOCAL_NAMES, which it says. env is the settings file, a system
// path. Options.LocalNames, where given, takes them in too, and with "off"
// none are kept.
func (in *installer) movedNames(env string) [][2]string {
	mode := in.tlsMode()
	if mode != "files" && mode != "acme" {
		return nil
	}
	vars, unread := in.settingsVars(in.path(env))
	before := vars[tlsVar]
	if before == "" && vars[tlsCertVar] == "" && vars[tlsKeyVar] == "" {
		before = "off"
	}
	if unread || before != "off" && before != "self-signed" {
		return nil
	}
	var public []string
	if mode == "acme" {
		public = certs.ParseNames(in.TLSNames)
	}
	moved := certs.Missing(public, certs.ParseNames(vars[tlsNamesVar]))
	if len(moved) == 0 {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(in.LocalNames), "off") {
		in.say("the box's certificate loses %s, the names of %s: -local-names off", strings.Join(moved, ", "), tlsNamesVar)
		return nil
	}
	local := certs.ParseNames(vars[localNamesVar])
	if in.LocalNames != "" {
		local = certs.ParseNames(in.LocalNames)
	}
	list := strings.Join(append(local, certs.Missing(local, moved)...), ",")
	in.say("move %s from %s to %s: they named the box's own certificate, which %s does not with -tls %s",
		strings.Join(moved, ", "), tlsNamesVar, localNamesVar, tlsNamesVar, mode)
	if in.LocalNames != "" {
		in.LocalNames = list // localNamesOption writes it
	}
	return [][2]string{{localNamesVar, list}}
}

// setSettings sets the TLS variables of a mode in the settings file env
// (a system path), removing the other modeVars, and keeps the file's
// mode and, where chown is set, its owner.
func (in *installer) setSettings(env string, chown bool, vars [][2]string) error {
	var names []string
	set := map[string]bool{}
	for _, v := range vars {
		names = append(names, v[0]+"="+v[1])
		set[v[0]] = true
	}
	var drop []string
	boxNames := in.tlsMode() == "off" || in.tlsMode() == "self-signed"
	for _, k := range modeVars {
		if !set[k] && !(boxNames && k == tlsNamesVar) {
			drop = append(drop, k)
		}
	}
	in.say("set %s in %s", strings.Join(names, " "), env)
	if in.DryRun {
		return nil
	}
	if err := setEnvLines(in.path(env), vars, drop); err != nil {
		return err
	}
	if chown {
		return in.run("chown", "-h", in.svcUser+":"+in.svcUser, in.path(env))
	}
	return nil
}

// utf8BOM is the UTF-8 byte order mark, which Windows' editors and
// PowerShell write at the start of a file, and serve skips there.
const utf8BOM = "\xEF\xBB\xBF"

// setEnvLines sets KEY=VALUE lines in a settings file, replacing every
// line of a variable that is there (an "export " prefix too), so the
// first, which serve takes, and appending the others, removes the lines
// of the variables in drop, and writes the file atomically with its
// mode. A name is matched by its key, as serve reads it (env.NameKey):
// on Windows a line of the name in another case is replaced, which the
// start would take before a line appended below it. A UTF-8 byte order
// mark at the file's start is skipped, as serve skips it, so that the
// first line's name is matched, and kept.
func setEnvLines(path string, vars [][2]string, drop []string) error {
	mode := os.FileMode(0o600)
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	text, bom := strings.CutPrefix(string(b), utf8BOM)
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	if len(drop) > 0 {
		kept := lines[:0]
		for _, line := range lines {
			k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
			if ok && slices.ContainsFunc(drop, func(d string) bool { return env.NameKey(d) == env.NameKey(strings.TrimSpace(k)) }) {
				continue
			}
			kept = append(kept, line)
		}
		lines = kept
	}
	for _, v := range vars {
		found := false
		for i, line := range lines {
			k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
			if ok && env.NameKey(strings.TrimSpace(k)) == env.NameKey(v[0]) {
				lines[i] = v[0] + "=" + v[1]
				found = true
			}
		}
		if !found {
			lines = append(lines, v[0]+"="+v[1])
		}
	}
	text = strings.Join(lines, "\n") + "\n"
	if bom {
		text = utf8BOM + text
	}
	return writeAtomic(path, []byte(text), mode)
}

// tlsOn says whether settings read with readSettings make serve serve TLS.
func tlsOn(vars map[string]string) bool {
	switch vars[tlsVar] {
	case "files", "self-signed", "acme":
		return true
	case "":
		return vars[tlsCertVar] != "" || vars[tlsKeyVar] != ""
	}
	return false
}

// settingsVars reads the settings file env (a path under Root), or the
// one being copied in a dry run (checkedFile); nothing when there is
// neither. unread is set where it is there but cannot be read
// (readSettings), UTF-16 text or a line too long, which the next start
// refuses too: its TLS is not known, which is not TLS off.
func (in *installer) settingsVars(env string) (vars map[string]string, unread bool) {
	env = in.checkedFile(env)
	if env == "" {
		return nil, false
	}
	vars, err := in.readSettings(env)
	return vars, err != nil
}

// tlsEffective says whether the installed service has TLS: by this
// run's options, else by the settings file, else, where that cannot be
// read, by the units installed before (keptHTTPS).
func (in *installer) tlsEffective(env string) bool {
	switch in.tlsMode() {
	case "off":
		return false
	case "":
		vars, unread := in.settingsVars(env)
		if unread {
			return in.keptHTTPS()
		}
		return tlsOn(vars)
	}
	return true
}

// tlsHTTPEffective is the plain helper address of the installed
// service, from this run's options, else the settings file; "" without
// TLS, and where the settings file cannot be read (capKept).
func (in *installer) tlsHTTPEffective(env string) string {
	if in.TLSHTTP != "" {
		return in.TLSHTTP
	}
	if in.tlsMode() != "" && in.tlsMode() != "acme" || !in.tlsEffective(env) {
		return ""
	}
	vars, _ := in.settingsVars(env)
	return vars[tlsHTTPVar]
}

// helperHTTPS finds an https:// health URL in the update helper's plist.
var helperHTTPS = regexp.MustCompile(`<string>-health</string>\s*<string>https://`)

// keptHTTPS says whether the update helper installed before checks the
// server over https://, its health drop-in, on macOS its plist: where
// the settings file cannot be read and -tls does not say, install keeps
// the TLS the units have, as it does not know the settings' (AP
// StartConfiguration, D51-A), rather than take TLS as off, which an https
// server's health check, and so every update, would fail on once the
// file is fixed. It says once what it found (warnUnread).
func (in *installer) keptHTTPS() bool {
	unit := HealthDropIn
	if in.darwin {
		unit = PlistPath(HelperLabel)
	}
	b, err := os.ReadFile(in.path(unit))
	found := err == nil
	https := found && (in.darwin && helperHTTPS.Match(b) || !in.darwin && bytes.Contains(b, []byte("Environment=MASSIMO_HEALTH=https://")))
	if !in.tlsKept {
		in.tlsKept = true
		in.warnUnread(found, https)
	}
	return https
}

// warnUnread says that the settings file cannot be read, so that its TLS
// is not known, and what the units keep until install runs again on a
// file it can read: the update helper's scheme, that of the helper found
// (found, https), else http://, none without the helper; and the listen
// drop-in's capability, where it has one (capKept).
func (in *installer) warnUnread(found, https bool) {
	var until []string
	switch {
	case in.NoUpdateHelper:
	case found && https:
		until = append(until, "the update helper keeps checking https:// as installed before")
	case found:
		until = append(until, "the update helper keeps checking http:// as installed before")
	default:
		until = append(until, "the update helper checks http://")
	}
	if !in.darwin && in.capKept() {
		until = append(until, "the listen drop-in keeps its capability to bind a port below 1024")
	}
	msg := "warning: " + EnvPath + " cannot be read, so its TLS is not known: run install again once the file is fixed"
	if len(until) > 0 {
		msg += "; until then " + strings.Join(until, ", and ")
	}
	fmt.Fprintln(in.Out, msg)
}

// checkTLSFile refuses -tls over a settings file kept that cannot be
// read, kept, before an install writes anything, with the parser's error
// (env.ReadFileLenient): -tls writes its lines into that file
// (setEnvLines), which the next start refuses anyway, and the units
// would follow a TLS the file does not say. UTF-16 text and a line too
// long, one rule. Nothing where -tls is not given or there is no file.
func (o Options) checkTLSFile(kept string) error {
	if o.tlsMode() == "" {
		return nil
	}
	if _, err := os.Stat(kept); err != nil {
		return nil
	}
	if _, _, err := env.ReadFileLenient(kept); err != nil {
		return fmt.Errorf("-tls: %w; nothing was written", err)
	}
	return nil
}

// fileError is err, an error of the read of the settings file at path,
// naming the file by name, as the notes on its lines name it:
// "/etc/massimo/env: UTF-16 text, save it as UTF-8".
func fileError(name, path string, err error) string {
	if rest, ok := strings.CutPrefix(err.Error(), path); ok {
		return name + rest
	}
	return name + ": " + err.Error()
}

// capKept says whether the listen drop-in keeps the capability to bind a
// port below 1024 that it has: where the settings file cannot be read
// and -tls does not say, the plain helper address of MASSIMO_TLS_HTTP,
// :80 the one that needs it, is not known (keptHTTPS).
func (in *installer) capKept() bool {
	if in.tlsMode() != "" {
		return false
	}
	if _, unread := in.settingsVars(in.path(EnvPath)); !unread {
		return false
	}
	b, err := os.ReadFile(in.path(ListenDropIn))
	return err == nil && bytes.Contains(b, []byte(capLine))
}
