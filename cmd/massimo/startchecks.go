// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// The settings serve's start refuses, in one table (AP ReloadChecks,
// D3-A): the start runs it right after its flags are parsed and stops
// at the first refusal; a reload of the settings file runs the checks
// whose settings changed (reload.go), so that the log says at once, in
// the start's own words, what the next start would refuse; and massimo
// install runs it on the settings file it installs and on one it keeps
// (installChecks), refusing the first and warning of the second where
// the next start would refuse them. The table
// holds the checks without side effects only (D1-A): MASSIMO_LISTEN,
// MASSIMO_LOG, MASSIMO_DATA and the -tls-http bind fail on the box's
// state, a port taken or a directory not writable, and stay the start's,
// whose errors name the setting as the table's do, "-listen or
// MASSIMO_LISTEN: …" (AP StartConfiguration, D20-A).
//
// A check's refusal that the program words itself is a
// *server.StartCheckError, its text the check's: which refusal it is,
// the setting and its value, by which GET /api/v1/restart and POST
// /api/v1/reload say it with a code (AP ErrorCauses, D2-A).

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/cause"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/server"
)

// startCheck is one check of the start's: the variables it reads, one
// ending in "_" standing for every variable it begins, and the check,
// the start's own parser, which reads each setting through get, the
// Cubes' lines, which no list of names holds, from environ, KEY=VALUE
// lines as os.Environ gives them, and returns the error the start stops
// with, without its "serve: ".
type startCheck struct {
	vars  []string
	check func(get func(string) string, environ []string) error
}

// reads reports whether the check reads the variable k.
func (c startCheck) reads(k string) bool {
	for _, v := range c.vars {
		if v == k || strings.HasSuffix(v, "_") && strings.HasPrefix(k, v) {
			return true
		}
	}
	return false
}

// startChecks are the start's checks in its order: the log's formats,
// its rotation and level, HSTS, the trusted proxies, the restart,
// SIGHUP (refused on Windows too, which has none), the reboot switch,
// the announcement, the common passwords' switch, TLS, and the settings file's Cubes, whose _IGNORE
// lists the start refuses even for a Cube the store holds (D11-A). With
// -addr, setupCubes also refuses a plain MASSIMO_CUBE_IGNORE through
// env.HiddenList, which the table does not check, -addr being for one run.
var startChecks = []startCheck{
	{[]string{env.LogFormat}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogFormat, env.LogFormat, get, formatsCheck(logFormatFlags{general: get(env.LogFormat)}))
	}},
	{[]string{env.LogFileFormat}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogFormat, env.LogFileFormat, get, formatsCheck(logFormatFlags{file: get(env.LogFileFormat)}))
	}},
	{[]string{env.LogProcessFormat}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogProcessFormat, env.LogProcessFormat, get,
			formatsCheck(logFormatFlags{process: get(env.LogProcessFormat)}))
	}},
	{[]string{env.LogRotateSize}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogSize, env.LogRotateSize, get, rotationCheck(logRotation{size: get(env.LogRotateSize)}))
	}},
	{[]string{env.LogKeep}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogKeep, env.LogKeep, get, rotationCheck(logRotation{keep: get(env.LogKeep)}))
	}},
	{[]string{env.LogKeepMin}, func(get func(string) string, _ []string) error {
		return refusedValue(server.StartLogSize, env.LogKeepMin, get, rotationCheck(logRotation{keepMin: get(env.LogKeepMin)}))
	}},
	{[]string{env.LogLevel}, func(get func(string) string, _ []string) error {
		_, err := parseLogLevel(get(env.LogLevel))
		if err != nil {
			err = fmt.Errorf("%s: %w", serveLevelWhat, err)
		}
		return refusedValue(server.StartLogLevel, env.LogLevel, get, err)
	}},
	{[]string{env.HSTS}, func(get func(string) string, _ []string) error {
		_, err := hstsDays(get(env.HSTS))
		return refusedValue(server.StartHSTS, env.HSTS, get, err)
	}},
	{[]string{env.TrustedProxies}, func(get func(string) string, _ []string) error {
		_, err := server.ParseTrustedProxies(get(env.TrustedProxies)) // names the entry refused itself
		return err
	}},
	{[]string{env.LANAddresses}, func(get func(string) string, _ []string) error {
		return hostsCheck(env.LANAddresses, get)
	}},
	{[]string{env.ProxyLANAddress}, func(get func(string) string, _ []string) error {
		return hostsCheck(env.ProxyLANAddress, get)
	}},
	{[]string{env.PlainHTTP}, func(get func(string) string, _ []string) error {
		_, err := server.ParsePlainHTTP(get(env.PlainHTTP)) // names the entry refused itself
		return err
	}},
	{[]string{restartVar}, func(get func(string) string, _ []string) error {
		_, _, err := restartBy(get(restartVar), currentProcess())
		return refusedValue(server.StartRestart, restartVar, get, err)
	}},
	{[]string{sighupVar}, func(get func(string) string, _ []string) error {
		_, err := sighupAction(get(sighupVar), false, false)
		return refusedValue(server.StartSighup, sighupVar, get, err)
	}},
	{[]string{rebootVar}, func(get func(string) string, _ []string) error {
		_, err := parseSwitch(rebootVar, get(rebootVar))
		return refusedValue(server.StartSwitch, rebootVar, get, err)
	}},
	{[]string{env.Announce}, func(get func(string) string, _ []string) error {
		_, err := parseSwitch(env.Announce, get(env.Announce))
		return refusedValue(server.StartSwitch, env.Announce, get, err)
	}},
	{[]string{env.KeyInBackups}, func(get func(string) string, _ []string) error {
		_, err := parseSwitch(env.KeyInBackups, get(env.KeyInBackups))
		return refusedValue(server.StartSwitch, env.KeyInBackups, get, err)
	}},
	{[]string{env.CommonPasswords}, func(get func(string) string, _ []string) error {
		_, err := parseSwitch(env.CommonPasswords, get(env.CommonPasswords))
		return refusedValue(server.StartSwitch, env.CommonPasswords, get, err)
	}},
	{[]string{env.TLS, env.TLSCert, env.TLSKey, env.TLSNames, env.TLSHTTP, env.ACMEDNSHook}, func(get func(string) string, _ []string) error {
		o := serve.TLS{Mode: get(env.TLS), Cert: get(env.TLSCert), Key: get(env.TLSKey), Names: get(env.TLSNames),
			HTTP: get(env.TLSHTTP), DNSHook: get(env.ACMEDNSHook)}
		return tlsRefusal(o, serve.CheckTLS(o))
	}},
	// FileCubes reads the Cubes' lines from environ: no flag fixes one,
	// but -sn the Cube it selects.
	{[]string{env.Prefix}, func(get func(string) string, environ []string) error {
		_, _, err := serve.FileCubes(get(env.SN), environ)
		return cubesRefusal(err)
	}},
}

// refusedValue is err, a check's error of the value of the variable v,
// which get reads, as the refusal check (server.StartCheckError); nil
// for nil.
func refusedValue(check server.StartCheck, v string, get func(string) string, err error) error {
	if err == nil {
		return nil
	}
	return &server.StartCheckError{Check: check, Variable: v, Value: get(v), Err: err}
}

// tlsRefusal is err, serve.CheckTLS's error of the TLS settings o, as a
// refusal the server says by a code (server.StartCheckError): of what
// the program words itself, with the setting and its value; of a file
// the check cannot use, whose cause internal/cause knows, with the
// file's variable; and of a certificate and a key that do not load
// otherwise (certs.PairError), a key that is not the certificate's
// told apart (certs.ErrKeyMismatch). Any other error is err as it is,
// and nil is nil.
func tlsRefusal(o serve.TLS, err error) error {
	refusal := func(check server.StartCheck, variable, value string) error {
		return &server.StartCheckError{Check: check, Variable: variable, Value: value, Err: err}
	}
	var name *certs.NameError
	var file *fs.PathError
	var pair *certs.PairError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, serve.ErrTLSMode):
		return refusal(server.StartTLSMode, env.TLS, o.Mode)
	case errors.Is(err, serve.ErrTLSHTTPWithoutACME):
		return refusal(server.StartNeedsACME, env.TLSHTTP, o.HTTP)
	case errors.Is(err, serve.ErrDNSHookWithoutACME):
		return refusal(server.StartNeedsACME, env.ACMEDNSHook, o.DNSHook)
	case errors.Is(err, serve.ErrTLSHTTPWithDNSHook):
		return refusal(server.StartTLSHTTPWithDNSHook, env.TLSHTTP, o.HTTP)
	case errors.Is(err, serve.ErrTLSFilesMissing):
		return refusal(server.StartTLSFilesMissing, "", "")
	case errors.Is(err, certs.ErrNoNames):
		return refusal(server.StartTLSNamesMissing, "", "")
	case errors.Is(err, certs.ErrHookNotExecutable):
		return refusal(server.StartDNSHookNotExecutable, env.ACMEDNSHook, o.DNSHook)
	case errors.As(err, &name):
		for _, c := range []struct {
			why   error
			check server.StartCheck
		}{{certs.ErrNameAddress, server.StartTLSNameAddress}, {certs.ErrNameWildcard, server.StartTLSNameWildcard},
			{certs.ErrNameNotPublic, server.StartTLSNameNotPublic}} {
			if errors.Is(err, c.why) {
				return refusal(c.check, env.TLSNames, name.Name)
			}
		}
	case errors.As(err, &file):
		if _, known := cause.Of(err); !known {
			break
		}
		// The file the error names, by the setting that gives it.
		for _, s := range []struct{ variable, path string }{{env.TLSCert, o.Cert}, {env.TLSKey, o.Key}, {env.ACMEDNSHook, o.DNSHook}} {
			if s.path == file.Path {
				return refusal(server.StartFileUnusable, s.variable, "")
			}
		}
	}
	switch {
	case errors.Is(err, certs.ErrKeyMismatch):
		return refusal(server.StartTLSKeyMismatch, "", "")
	case errors.As(err, &pair):
		return refusal(server.StartTLSPairUnusable, "", "")
	}
	return err
}

// cubesRefusal is err, serve.FileCubes' error, as a refusal the server
// says by a code where it is an entry of a Cube's hidden devices that is
// no radio address (env.ListError); else err as it is, nil for nil.
func cubesRefusal(err error) error {
	var list *env.ListError
	if !errors.As(err, &list) {
		return err
	}
	return &server.StartCheckError{Check: server.StartCubeHidden, Variable: list.Variable, Value: list.Entry, Err: err}
}

// hostsCheck is the start's check of the addresses of the home network the
// variable v names, its refusal naming v and the entry refused.
func hostsCheck(v string, get func(string) string) error {
	_, err := applink.ParseHosts(get(v))
	var bad *applink.HostError
	if !errors.As(err, &bad) {
		return err
	}
	return &server.StartCheckError{Check: server.StartLANAddress, Variable: v, Value: bad.Entry, Err: fmt.Errorf("%s: %w", v, err)}
}

// formatsCheck is the start's check of the log's formats, its error.
func formatsCheck(g logFormatFlags) error {
	_, _, err := g.formats()
	return err
}

// rotationCheck is the start's check of the log's rotation, its error.
func rotationCheck(g logRotation) error {
	_, _, _, err := g.options()
	return err
}

// checkRefusal is a check of the start's that refuses: the variables of
// only (startRefusals) it reads, sorted, and its error.
type checkRefusal struct {
	vars []string
	err  error
}

// startRefusals runs the start's checks in its order, each reading the
// settings through get and the Cubes' lines from environ, and returns
// those that refuse; a nil only runs every check, another only those
// that read one of its variables, each refusal naming those it reads.
func startRefusals(get func(string) string, environ []string, only map[string]bool) []checkRefusal {
	var out []checkRefusal
	for _, c := range startChecks {
		vars := readOf(c, only)
		if only != nil && len(vars) == 0 {
			continue
		}
		if err := c.check(get, environ); err != nil {
			out = append(out, checkRefusal{vars: vars, err: err})
		}
	}
	return out
}

// readOf are the variables of only that c reads, sorted.
func readOf(c startCheck, only map[string]bool) []string {
	var vars []string
	for k := range only {
		if c.reads(k) {
			vars = append(vars, k)
		}
	}
	sort.Strings(vars)
	return vars
}

// settingOf is how the start reads a setting: the value of its flag
// where the flag was given (fixed, fixedSettings), else the variable.
func settingOf(fixed map[string]string) func(string) string {
	return func(k string) string {
		if v, ok := fixed[k]; ok {
			return v
		}
		return os.Getenv(k)
	}
}

// installChecks are the start's checks for massimo install
// (install.Options.StartChecks), run on a settings file's values alone,
// vars, as install says the next start reads them: each setting read
// from vars, the Cubes' lines too, and nothing from install's own
// environment (AP StartConfiguration, D46-A, D47-A). It runs the checks
// that read one of vars, as a reload runs those of the settings that
// changed: the others read the defaults alone, which the start takes.
// Each refusal names the variables of vars its check reads, in the
// start's order. The list's order decides between two spellings of a
// Cube's line (env.PerCubeValue): sorted here, the file's order at the
// start.
func installChecks(vars map[string]string) []install.StartRefusal {
	environ := make([]string, 0, len(vars))
	only := make(map[string]bool, len(vars))
	for k, v := range vars {
		environ = append(environ, k+"="+v)
		only[k] = true
	}
	sort.Strings(environ)
	var out []install.StartRefusal
	for _, r := range startRefusals(func(k string) string { return vars[k] }, environ, only) {
		out = append(out, install.StartRefusal{Vars: r.vars, Err: r.err})
	}
	return out
}
