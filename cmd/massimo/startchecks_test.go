// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/update"
)

// Each of the start's checks reads the variables its entry names and no
// other, so that a reload runs it where one of them changed: the Cubes'
// check, whose prefix stands for every Cube line, reads the selected
// Cube through get and the lines from the environment it is given.
func TestStartChecksReadTheirVariables(t *testing.T) {
	t.Parallel()
	for _, c := range startChecks {
		var read []string
		c.check(func(k string) string {
			if !slices.Contains(read, k) {
				read = append(read, k)
			}
			return ""
		}, nil)
		slices.Sort(read)
		if len(c.vars) == 1 && strings.HasSuffix(c.vars[0], "_") {
			for _, k := range read {
				if !strings.HasPrefix(k, c.vars[0]) {
					t.Errorf("the check of %s* reads %s", c.vars[0], k)
				}
			}
			continue
		}
		if want := slices.Sorted(slices.Values(c.vars)); !slices.Equal(read, want) {
			t.Errorf("the check of %v reads %v", c.vars, read)
		}
	}
}

// hideSecrets names the value of MASSIMO_TLS_KEY by the variable, as it
// is and as %q escapes it, in one pass: a value the name holds, a letter
// and a Windows path come out named once, and other values stay.
func TestHideSecrets(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ key, text, want string }{
		{"KEY", "tls: stat KEY: no such file or directory", "tls: stat MASSIMO_TLS_KEY: no such file or directory"},
		{"S", "tls: stat S: no such file or directory", "tls: stat MASSIMO_TLS_KEY: no such file or directory"},
		{`C:\ssl\key.pem`, `tls: open C:\ssl\key.pem: denied; "C:\\ssl\\key.pem"`, `tls: open MASSIMO_TLS_KEY: denied; "MASSIMO_TLS_KEY"`},
		{"/etc/ssl/key.pem", "tls: open /etc/ssl/cert.pem: denied", "tls: open /etc/ssl/cert.pem: denied"},
		{"", "tls: stat key.pem: no such file or directory", "tls: stat key.pem: no such file or directory"},
	} {
		values := map[string]string{env.TLSKey: c.key, env.TLSCert: "/etc/ssl/cert.pem"}
		if got := hideSecrets(c.text, func(k string) string { return values[k] }); got != c.want {
			t.Errorf("key %q: %q, want %q", c.key, got, c.want)
		}
	}
}

// Each refusal of the start's checks the program words has its code and
// params for GET /api/v1/restart and POST /api/v1/reload (apiRefusal; AP
// ErrorCauses, D2-A), the check's English text staying its error; a file
// the check cannot use has its cause's code as the reason; a certificate
// and a key that do not load are named by their settings, the check's
// text their detail, a key that is not the certificate's told apart
// (D6-A). The path of MASSIMO_TLS_KEY, a secret, is in no part of a
// refusal, which names the variable instead; the variables a refusal
// names and the code of a reason stay as they are, though the path is a
// part of them.
func TestStartCheckCodes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := func(name, text string, mode os.FileMode) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cert := file("cert.pem", "no PEM\n", 0o600)
	key := file("key.pem", "no PEM\n", 0o600)
	hook := file("hook.sh", "#!/bin/sh\n", 0o755)
	missing := filepath.Join(dir, "none.pem")
	// stat is the system's error for a file that is not there.
	stat := func(path string) string {
		t.Helper()
		_, err := os.Stat(path)
		if err == nil {
			t.Fatalf("%s is there", path)
		}
		return err.Error()
	}
	_, pairErr := tls.LoadX509KeyPair(cert, key)
	if pairErr == nil {
		t.Fatal("a pair of no PEM loads")
	}
	certA, _, _ := testkit.CertPair(t, t.TempDir())
	_, keyB, _ := testkit.CertPair(t, t.TempDir())
	// A directory as the key: it is there, and no read of it succeeds, for
	// no cause known, the system's error naming it.
	keyDir := filepath.Join(dir, "key.d")
	if err := os.Mkdir(keyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	_, dirErr := os.ReadFile(keyDir)
	if dirErr == nil {
		t.Fatal("a directory reads as a file")
	}
	unread := strings.ReplaceAll("tls: "+dirErr.Error(), keyDir, env.TLSKey)
	// pair are the params of a refusal of a certificate and a key that do
	// not load, the check's text detail.
	pair := func(detail string) map[string]any {
		return map[string]any{"cert_variable": env.TLSCert, "key_variable": env.TLSKey, "detail": detail}
	}
	const mismatch = "tls: private key does not match public key"
	const switched = "tls: failed to find certificate PEM data in certificate input, but did find a private key; PEM inputs may have been switched"
	// of are the params of a refusal of the value of the variable v.
	of := func(v, value string) map[string]any { return map[string]any{"variable": v, "value": value} }
	// unusable are the params of a refusal of the file of the variable v,
	// the check's error text, the file path as the params name it.
	unusable := func(v, path, text string) map[string]any {
		return map[string]any{"variable": v, "reason": map[string]any{"error": text, "code": "file_missing",
			"params": map[string]any{"path": path, "detail": text}}}
	}
	const cubeIgnore = "MASSIMO_CUBE_KEQ0000000_IGNORE"
	const cubeAddress = "MASSIMO_CUBE_KEQ0000000_ADDRESS=192.0.2.1"
	type refusalCase struct {
		what   string
		lines  []string
		code   string
		params map[string]any
		error  string // the refusal's, where the case checks it
	}
	acme := []string{env.TLS + "=acme", env.TLSNames + "=massimo.example.net"}
	cases := []refusalCase{
		{what: "a format", lines: []string{env.LogFormat + "=xml"}, code: "start_log_format_bad", params: of(env.LogFormat, "xml"),
			error: `-log-format or MASSIMO_LOG_FORMAT: unknown log format "xml", want json or plain`},
		{what: "the file's format", lines: []string{env.LogFileFormat + "=none"}, code: "start_log_format_bad", params: of(env.LogFileFormat, "none")},
		{what: "stderr's format", lines: []string{env.LogProcessFormat + "=yaml"}, code: "start_log_process_format_bad", params: of(env.LogProcessFormat, "yaml")},
		{what: "a rotation size", lines: []string{env.LogRotateSize + "=big"}, code: "start_log_size_bad", params: of(env.LogRotateSize, "big")},
		{what: "a number of files", lines: []string{env.LogKeep + "=many"}, code: "start_log_keep_bad", params: of(env.LogKeep, "many")},
		{what: "a size to keep", lines: []string{env.LogKeepMin + "=-1"}, code: "start_log_size_bad", params: of(env.LogKeepMin, "-1")},
		{what: "a level", lines: []string{env.LogLevel + "=deubg"}, code: "start_log_level_bad", params: of(env.LogLevel, "deubg"),
			error: `-log-level or MASSIMO_LOG_LEVEL: unknown log level "deubg", want debug, info, warn or error`},
		{what: "HSTS", lines: []string{env.HSTS + "=-1"}, code: "start_hsts_bad", params: of(env.HSTS, "-1")},
		{what: "a trusted proxy", lines: []string{env.TrustedProxies + "=127.0.0.1, 10.0.0.300"}, code: "start_trusted_proxy_bad", params: of(env.TrustedProxies, "10.0.0.300")},
		{what: "a caller of plain HTTP", lines: []string{env.PlainHTTP + "=192.0.2.1, 10.0.0.300"}, code: "start_plain_http_bad", params: of(env.PlainHTTP, "10.0.0.300")},
		{what: "an address of the home network", lines: []string{env.LANAddresses + "=192.0.2.9, 127.0.0.1"}, code: "start_lan_address_bad", params: of(env.LANAddresses, "127.0.0.1")},
		{what: "the proxy's address at home", lines: []string{env.ProxyLANAddress + "=http://192.0.2.3"}, code: "start_lan_address_bad", params: of(env.ProxyLANAddress, "http://192.0.2.3")},
		{what: "the restart", lines: []string{restartVar + "=always"}, code: "start_restart_bad", params: of(restartVar, "always")},
		{what: "SIGHUP", lines: []string{sighupVar + "=ignore"}, code: "start_sighup_bad", params: of(sighupVar, "ignore")},
		{what: "the reboot's switch", lines: []string{rebootVar + "=maybe"}, code: "start_switch_bad", params: of(rebootVar, "maybe")},
		{what: "the announcement", lines: []string{env.Announce + "=maybe"}, code: "start_switch_bad", params: of(env.Announce, "maybe")},
		{what: "the common passwords' switch", lines: []string{env.CommonPasswords + "=maybe"}, code: "start_switch_bad", params: of(env.CommonPasswords, "maybe")},
		{what: "the key file in backups' switch", lines: []string{env.KeyInBackups + "=maybe"}, code: "start_switch_bad", params: of(env.KeyInBackups, "maybe")},
		{what: "a Cube's hidden list", lines: []string{cubeAddress, cubeIgnore + "=0a0101,zz"}, code: "start_cube_hidden_bad", params: of(cubeIgnore, "zz")},
		{what: "the plain hidden list", lines: []string{cubeAddress, env.Ignore + "=zz"}, code: "start_cube_hidden_bad", params: of(env.Ignore, "zz")},
		{what: "a TLS mode", lines: []string{env.TLS + "=yes"}, code: "start_tls_mode_bad", params: of(env.TLS, "yes")},
		{what: "the HTTP-01 port without acme", lines: []string{env.TLSHTTP + "=:80"}, code: "start_needs_acme", params: of(env.TLSHTTP, ":80")},
		{what: "a DNS hook without acme", lines: []string{env.ACMEDNSHook + "=" + hook}, code: "start_needs_acme", params: of(env.ACMEDNSHook, hook)},
		{what: "the HTTP-01 port beside a DNS hook", lines: append(slices.Clone(acme), env.TLSHTTP+"=:80", env.ACMEDNSHook+"="+hook),
			code: "start_tls_http_with_dns_hook", params: of(env.TLSHTTP, ":80")},
		{what: "files without the files", lines: []string{env.TLS + "=files"}, code: "start_tls_files_missing",
			error: "-tls files needs -tls-cert and -tls-key (MASSIMO_TLS_CERT and MASSIMO_TLS_KEY)"},
		{what: "acme without names", lines: []string{env.TLS + "=acme"}, code: "start_tls_names_missing", error: "tls: -tls acme needs the names of -tls-names"},
		{what: "an address among the names", lines: []string{env.TLS + "=acme", env.TLSNames + "=192.0.2.10"},
			code: "start_tls_name_address", params: of(env.TLSNames, "192.0.2.10")},
		{what: "an address among the names of DNS-01", lines: []string{env.TLS + "=acme", env.TLSNames + "=192.0.2.10", env.ACMEDNSHook + "=" + hook},
			code: "start_tls_name_address", params: of(env.TLSNames, "192.0.2.10")},
		{what: "a wildcard", lines: []string{env.TLS + "=acme", env.TLSNames + "=*.example.net"},
			code: "start_tls_name_wildcard", params: of(env.TLSNames, "*.example.net")},
		{what: "a name without a dot", lines: []string{env.TLS + "=acme", env.TLSNames + "=massimo.example.net massimo"},
			code: "start_tls_name_not_public", params: of(env.TLSNames, "massimo")},
		{what: "a name of DNS-01 without a dot", lines: []string{env.TLS + "=acme", env.TLSNames + "=massimo", env.ACMEDNSHook + "=" + hook},
			code: "start_tls_name_not_public", params: of(env.TLSNames, "massimo")},
		{what: "a certificate that is not there", lines: []string{env.TLS + "=files", env.TLSCert + "=" + missing, env.TLSKey + "=" + key},
			code: "start_file_unusable", params: unusable(env.TLSCert, missing, "tls: "+stat(missing)), error: "tls: " + stat(missing)},
		{what: "a key that is not there", lines: []string{env.TLS + "=files", env.TLSCert + "=" + cert, env.TLSKey + "=" + missing},
			code: "start_file_unusable", params: unusable(env.TLSKey, env.TLSKey, "tls: "+strings.ReplaceAll(stat(missing), missing, env.TLSKey)),
			error: "tls: " + strings.ReplaceAll(stat(missing), missing, env.TLSKey)},
		{what: "a DNS hook that is not there", lines: append(slices.Clone(acme), env.ACMEDNSHook+"="+missing),
			code: "start_file_unusable", params: unusable(env.ACMEDNSHook, missing, "tls: -acme-dns-hook: "+stat(missing))},
		{what: "a certificate and a key that do not load", lines: []string{env.TLS + "=files", env.TLSCert + "=" + cert, env.TLSKey + "=" + key},
			code: "start_tls_pair_unusable", params: pair(pairErr.Error()), error: pairErr.Error()},
		{what: "the certificate and the key switched", lines: []string{env.TLS + "=files", env.TLSCert + "=" + keyB, env.TLSKey + "=" + certA},
			code: "start_tls_pair_unusable", params: pair(switched), error: switched},
		{what: "a key that is not the certificate's", lines: []string{env.TLS + "=files", env.TLSCert + "=" + certA, env.TLSKey + "=" + keyB},
			code: "start_tls_key_mismatch", params: pair(mismatch), error: mismatch},
		{what: "a key that cannot be read", lines: []string{env.TLS + "=files", env.TLSCert + "=" + certA, env.TLSKey + "=" + keyDir},
			code: "start_tls_pair_unusable", params: pair(unread), error: unread},
	}
	// A key's path that the variable's name or the reason's code holds is
	// named once, and they stay.
	for _, short := range []string{"KEY", "missing"} {
		text := "tls: " + strings.ReplaceAll(stat(short), short, env.TLSKey)
		cases = append(cases, refusalCase{what: "a key's path " + short, lines: []string{env.TLS + "=files", env.TLSCert + "=" + cert, env.TLSKey + "=" + short},
			code: "start_file_unusable", params: unusable(env.TLSKey, env.TLSKey, text), error: text})
	}
	if runtime.GOOS != "windows" { // which checks no execute bit
		noExec := file("noexec.sh", "#!/bin/sh\n", 0o644)
		cases = append(cases, refusalCase{what: "a DNS hook that is not executable", lines: append(slices.Clone(acme), env.ACMEDNSHook+"="+noExec),
			code: "start_dns_hook_not_executable", params: of(env.ACMEDNSHook, noExec)})
	}
	for _, c := range cases {
		values := map[string]string{}
		for _, l := range c.lines {
			k, v, _ := strings.Cut(l, "=")
			values[k] = v
		}
		get := func(k string) string { return values[k] }
		found := startRefusals(get, c.lines, nil)
		if len(found) != 1 {
			t.Errorf("%s: %d refusals, want one: %+v", c.what, len(found), found)
			continue
		}
		r := apiRefusal(found[0], get)
		if r.Code != c.code || !reflect.DeepEqual(r.Params, c.params) {
			t.Errorf("%s: the code %q, params %#v; want %q, %#v", c.what, r.Code, r.Params, c.code, c.params)
		}
		if c.error != "" && r.Error != c.error {
			t.Errorf("%s: the error %q, want %q", c.what, r.Error, c.error)
		}
		if path := values[env.TLSKey]; strings.ContainsRune(path, filepath.Separator) {
			if namesPath(t, r, path) {
				t.Errorf("%s: the key's path in the refusal %+v", c.what, r)
			}
		}
	}
	// A key's path that the variables' names hold is not looked for in
	// them: the detail names it once.
	const text, hidden = "tls: read KEY: is a directory", "tls: read MASSIMO_TLS_KEY: is a directory"
	short := apiRefusal(checkRefusal{err: &server.StartCheckError{Check: server.StartTLSPairUnusable, Err: errors.New(text)}},
		func(k string) string { return map[string]string{env.TLSKey: "KEY"}[k] })
	if short.Error != hidden || !reflect.DeepEqual(short.Params, pair(hidden)) {
		t.Errorf("a key's path KEY: %+v, want %q and the params %v", short, hidden, pair(hidden))
	}
}

// namesPath reports whether v, as the API writes it in JSON, holds path.
func namesPath(t *testing.T, v any, path string) bool {
	t.Helper()
	all, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	quoted, err := json.Marshal(path)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Contains(all, quoted[1:len(quoted)-1])
}

// The guard of the start's checks (AP ReloadChecks, D4-A): every
// variable serve reads is one its start refuses a bad value of, alone or
// beside others, or one it takes any value of, for a reason. The built
// massimo runs once per bad value, nothing else wrong, and stops with
// the table's own error, the one a reload warns of, which has a code
// (server.NewRefusal; AP ErrorCauses, D2-A); a value the start
// alone refuses, on the box's state, the table leaves be (D1-A), and
// the start's error names its setting as the table's do (AP
// StartConfiguration, D20-A); and, with every variable that takes any
// value set to an odd one, it starts.
// The table runs here too, over the same settings in the environment,
// where its check of the Cubes reads them (serve.FileCubes). It catches
// a variable nobody classified, a refusal of the start's without its
// entry, a text the start says otherwise than the table or its case,
// an error of the start's own that names no setting, and an entry for a
// value the start takes; not a pairing nobody listed.
func TestStartChecksCoverTheStart(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the built massimo once per refused setting")
	}
	cases := startRefusalCases(t, t.TempDir())
	refused := map[string]bool{}
	for _, c := range cases {
		refused[c.of] = true
	}

	// Every variable serve reads is classified once, and every one
	// classified is one it reads and env.Known knows.
	named := serveVariables(t)
	for name, where := range named {
		_, anyValue := startTakesAny[name]
		switch {
		case refused[name] && anyValue:
			t.Errorf("%s is both refused and taking any value", name)
		case !refused[name] && !anyValue:
			t.Errorf("%s (%s) is not classified: a refusal of the start's for it (startRefusalCases), or why the start takes any value (startTakesAny)", name, where)
		}
		if !env.Known(name) && !env.Removed(name) {
			t.Errorf("%s (%s) is not known to env.Known: massimo config calls it a typo, and a reload lists no change of it", name, where)
		}
	}
	for name := range refused {
		if _, ok := named[name]; !ok {
			t.Errorf("a refusal of %s, which serve does not read", name)
		}
	}
	for name := range startTakesAny {
		if _, ok := named[name]; !ok {
			t.Errorf("%s takes any value, but serve does not read it", name)
		}
	}
	for _, c := range startChecks {
		for _, v := range c.vars {
			if !strings.HasSuffix(v, "_") && !refused[v] {
				t.Errorf("the check of %v reads %s, which no case refuses", c.vars, v)
			}
		}
	}

	// The table over each case's settings, in the environment as the
	// settings file puts them there, with the flags the run gives; what
	// this process's environment sets, which the built massimo does not
	// get (guardEnv), unset.
	var anyLines []string
	for name, a := range startTakesAny {
		anyLines = append(anyLines, name+"="+a.odd)
	}
	slices.Sort(anyLines)
	clearCubeEnv(t)
	unset := map[string]bool{}
	for _, lines := range append([][]string{anyLines}, linesOf(cases)...) {
		for _, l := range lines {
			k, _, _ := strings.Cut(l, "=")
			unset[k] = true
		}
	}
	for _, c := range startChecks {
		for _, v := range c.vars {
			if !strings.HasSuffix(v, "_") {
				unset[v] = true
			}
		}
	}
	for k := range unset {
		unsetForTest(t, k)
	}
	table := func(lines []string) (errs []error, first int) {
		for _, l := range lines {
			k, v, _ := strings.Cut(l, "=")
			os.Setenv(k, v)
		}
		defer func() {
			for _, l := range lines {
				k, _, _ := strings.Cut(l, "=")
				os.Unsetenv(k)
			}
		}()
		_, given := guardArgs("", "", "", lines)
		get := settingOf(fixedSettings(given))
		first = -1
		for i, c := range startChecks {
			if c.check(get, os.Environ()) != nil {
				first = i
				break
			}
		}
		for _, f := range startRefusals(get, os.Environ(), nil) {
			errs = append(errs, f.err)
		}
		return errs, first
	}
	wants := make([]string, len(cases))
	covered := map[int]bool{}
	for i, c := range cases {
		if !slices.ContainsFunc(c.lines, func(l string) bool { return strings.HasPrefix(l, c.of+"=") }) {
			t.Errorf("%s: no line of %s", c.what, c.of)
		}
		errs, first := table(c.lines)
		if len(errs) > 0 {
			wants[i] = errs[0].Error()
		}
		switch {
		case c.alone != "":
			if len(errs) > 0 {
				t.Errorf("%s: the table refuses it, which the start alone was to (%s): %v", c.what, c.alone, errs)
			}
			if named := "serve: " + startSetting(c.of) + ": "; c.says == "" {
				t.Errorf("%s: no beginning of the start's own error", c.what)
			} else if !strings.HasPrefix(c.says, named) {
				t.Errorf("%s: the start's own error begins %q, naming no setting as %q", c.what, c.says, named)
			}
		case len(errs) == 0:
			t.Errorf("%s: the table refuses nothing of %q", c.what, c.lines)
		case len(errs) > 1:
			t.Errorf("%s: %d refusals, where one value is wrong: %v", c.what, len(errs), errs)
		case !startChecks[first].reads(c.of):
			t.Errorf("%s: refused by the check of %v, which does not read %s", c.what, startChecks[first].vars, c.of)
		case server.NewRefusal(nil, errs[0]).Code == "":
			t.Errorf("%s: the table's refusal has no code, so a page shows it in English: %v", c.what, errs[0])
		default:
			covered[first] = true
		}
	}
	for i, c := range startChecks {
		if !covered[i] {
			t.Errorf("no case is refused by the check of %v", c.vars)
		}
	}
	if errs, _ := table(anyLines); len(errs) > 0 {
		t.Errorf("the table refuses values of those that take any: %v", errs)
	}

	// The start, from the built massimo, side by side.
	base := guardEnv()
	isError := func(r testkit.Record) bool { return strings.HasPrefix(r.Line, "error: ") }
	for i, c := range cases {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			s := guardStart(t, base, c.lines)
			r, _ := s.log.Await(t, 0, "the start's error: line", func(r testkit.Record) bool {
				return isError(r) || !c.listens && r.Msg == "api listening"
			}, serveWait)
			switch {
			case !isError(r) && wants[i] != "":
				t.Errorf("the start takes %q and listens; the table refuses it with %q", c.lines, wants[i])
			case !isError(r):
				t.Errorf("the start takes %q and listens", c.lines)
			case c.alone != "":
				if !strings.HasPrefix(r.Line, "error: "+c.says) {
					t.Errorf("the start stops with\n%s\nnot with its own error, which begins\nerror: %s", r.Line, c.says)
				}
			case wants[i] == "":
				t.Errorf("the start refuses it, the table does not:\n%s", r.Line)
			case r.Line != "error: serve: "+wants[i]:
				t.Errorf("the start stops with\n%s\nthe table refuses it with\nerror: serve: %s", r.Line, wants[i])
			}
		})
	}
	t.Run("an odd value of each that takes any", func(t *testing.T) {
		t.Parallel()
		s := guardStart(t, base, anyLines)
		r, _ := s.log.Await(t, 0, "api listening", func(r testkit.Record) bool { return isError(r) || r.Msg == "api listening" }, serveWait)
		if isError(r) {
			t.Errorf("the start refuses a value of those that take any:\n%s", r.Line)
		}
	})
}

// startRefusal is a refusal of the start's the guard runs: the variable
// whose value it refuses, the settings file's lines, with nothing else
// wrong in them, and, for a value the start alone refuses (D1-A), why,
// and what its error begins with, after "error: ", up to the parts that
// differ between systems; listens says that the start refuses it after
// "api listening".
type startRefusal struct {
	of, what    string
	lines       []string
	alone, says string
	listens     bool
}

// startSetting names the variable v as the start's errors do, its flag
// first: the flag of flagVars, or massimo's own -data.
func startSetting(v string) string {
	if v == env.DataVar {
		return "-data or " + v
	}
	for f, fv := range flagVars {
		if fv == v {
			return "-" + f + " or " + v
		}
	}
	return v
}

// linesOf are the cases' settings files, their lines each.
func linesOf(cases []startRefusal) [][]string {
	var out [][]string
	for _, c := range cases {
		out = append(out, c.lines)
	}
	return out
}

// guardCube is the serial of the guard's per-Cube variables.
const guardCube = "KEQ0000000"

// startRefusalCases are the start's refusals, in its table's order, one
// bad value each or a pairing of values that go together alone, then
// those the start alone makes; dir holds the files they name.
func startRefusalCases(t *testing.T, dir string) []startRefusal {
	t.Helper()
	file := func(name, text string, mode os.FileMode) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cert := file("cert.pem", "not read: the key is missing\n", 0o600)
	key := file("key.pem", "not read: the certificate is missing\n", 0o600)
	hook := file("hook.sh", "#!/bin/sh\n", 0o755)
	notDir := file("file", "a file where a directory belongs\n", 0o600)
	logFile := filepath.Join(notDir, "serve.log")
	missing := filepath.Join(dir, "missing")
	acme := []string{env.TLS + "=acme", env.TLSNames + "=massimo.example.net"}
	cubeAddress := env.PerCube(env.Address, guardCube) + "=127.0.0.1:1"
	cases := []startRefusal{
		{of: env.LogFormat, what: "a bad format", lines: []string{env.LogFormat + "=xml"}},
		{of: env.LogFileFormat, what: "none in the file", lines: []string{env.LogFileFormat + "=none"}},
		{of: env.LogProcessFormat, what: "a bad format on stderr", lines: []string{env.LogProcessFormat + "=yaml"}},
		{of: env.LogRotateSize, what: "a bad rotation size", lines: []string{env.LogRotateSize + "=big"}},
		{of: env.LogKeep, what: "a bad number of files", lines: []string{env.LogKeep + "=many"}},
		{of: env.LogKeepMin, what: "a bad size to keep", lines: []string{env.LogKeepMin + "=-1"}},
		{of: env.LogLevel, what: "a bad level", lines: []string{env.LogLevel + "=deubg"}},
		{of: env.HSTS, what: "a bad HSTS", lines: []string{env.HSTS + "=-1"}},
		{of: env.TrustedProxies, what: "a bad proxy", lines: []string{env.TrustedProxies + "=10.0.0.300"}},
		{of: env.PlainHTTP, what: "a bad caller of plain HTTP", lines: []string{env.PlainHTTP + "=10.0.0.300"}},
		{of: env.LANAddresses, what: "a bad address of the home network", lines: []string{env.LANAddresses + "=127.0.0.1"}},
		{of: env.ProxyLANAddress, what: "a bad address of the proxy at home", lines: []string{env.ProxyLANAddress + "=http://192.0.2.3"}},
		{of: restartVar, what: "a bad restart", lines: []string{restartVar + "=always"}},
		{of: sighupVar, what: "a bad SIGHUP", lines: []string{sighupVar + "=ignore"}},
		{of: rebootVar, what: "a bad reboot switch", lines: []string{rebootVar + "=maybe"}},
		{of: env.Announce, what: "a bad announcement", lines: []string{env.Announce + "=maybe"}},
		{of: env.CommonPasswords, what: "a bad switch of the common passwords", lines: []string{env.CommonPasswords + "=maybe"}},
		{of: env.KeyInBackups, what: "a bad switch of the key file in backups", lines: []string{env.KeyInBackups + "=maybe"}},
		{of: env.TLS, what: "a bad TLS mode", lines: []string{env.TLS + "=yes"}},
		{of: env.TLS, what: "files without the files", lines: []string{env.TLS + "=files"}},
		{of: env.TLSCert, what: "a certificate that is not there", lines: []string{env.TLS + "=files", env.TLSCert + "=" + missing, env.TLSKey + "=" + key}},
		{of: env.TLSKey, what: "a key that is not there", lines: []string{env.TLS + "=files", env.TLSCert + "=" + cert, env.TLSKey + "=" + missing}},
		{of: env.TLSNames, what: "acme without names", lines: []string{env.TLS + "=acme", env.TLSNames + "="}},
		{of: env.TLSNames, what: "a name without a dot", lines: []string{env.TLS + "=acme", env.TLSNames + "=massimo"}},
		{of: env.TLSNames, what: "a wildcard without DNS-01", lines: []string{env.TLS + "=acme", env.TLSNames + "=*.example.net"}},
		{of: env.TLSNames, what: "a DNS-01 name without a dot", lines: []string{env.TLS + "=acme", env.TLSNames + "=massimo", env.ACMEDNSHook + "=" + hook}},
		{of: env.TLSHTTP, what: "the HTTP-01 port without acme", lines: []string{env.TLSHTTP + "=:80"}},
		{of: env.TLSHTTP, what: "the HTTP-01 port beside a DNS hook", lines: append(slices.Clone(acme), env.TLSHTTP+"=:80", env.ACMEDNSHook+"="+hook)},
		{of: env.ACMEDNSHook, what: "a DNS hook without acme", lines: []string{env.ACMEDNSHook + "=" + hook}},
		{of: env.ACMEDNSHook, what: "a DNS hook that is not there", lines: append(slices.Clone(acme), env.ACMEDNSHook+"="+missing)},
	}
	if runtime.GOOS != "windows" { // which checks no execute bit
		noExec := file("noexec.sh", "#!/bin/sh\n", 0o644)
		cases = append(cases, startRefusal{of: env.ACMEDNSHook, what: "a DNS hook that is not executable", lines: append(slices.Clone(acme), env.ACMEDNSHook+"="+noExec)})
	}
	return append(cases, []startRefusal{
		{of: env.PerCube(env.Ignore, guardCube), what: "a Cube's bad hidden list", lines: []string{cubeAddress, env.PerCube(env.Ignore, guardCube) + "=zz"}},
		{of: env.Ignore, what: "the plain hidden list beside a Cube", lines: []string{cubeAddress, env.Ignore + "=zz"}},

		// The start's own errors, up to the system's error text, such as
		// "not a directory".
		{of: "MASSIMO_LISTEN", what: "a listen address that does not parse", lines: []string{"MASSIMO_LISTEN=127.0.0.1:99999"},
			alone: "a port taken shows at the listen alone, and every packaged service gives -listen",
			says:  "serve: -listen or MASSIMO_LISTEN: listen tcp: address 99999: invalid port"},
		{of: "MASSIMO_LOG", what: "a log file that does not open", lines: []string{"MASSIMO_LOG=" + logFile},
			alone: "a directory missing or not writable shows at the open alone, and every packaged service gives -log",
			says:  "serve: -log or MASSIMO_LOG: open " + logFile + ": "},
		{of: env.DataVar, what: "a data directory that is a file", lines: []string{env.DataVar + "=" + notDir},
			alone: "a directory missing or not writable shows at the store's open alone, and every packaged service gives -data",
			says:  "serve: -data or MASSIMO_DATA: store: mkdir " + notDir + ": "},
		// Refused after the API listens, so the ACME directory is the
		// loopback's, which nothing asks before the start ends.
		{of: env.TLSHTTP, what: "an HTTP-01 port that does not parse", alone: "a port taken shows at the listen alone", listens: true,
			lines: append(slices.Clone(acme), env.TLSHTTP+"=127.0.0.1:99999", env.ACMEDirectory+"=http://127.0.0.1:1/directory"),
			says:  "serve: -tls-http or MASSIMO_TLS_HTTP: listen tcp: address 99999: invalid port"},
	}...)
}

// anyValue is a variable the start takes any value of: an odd one, for
// the run that shows it, and why.
type anyValue struct{ odd, why string }

// startTakesAny are the variables serve reads whose every value its start
// takes, those of the Cubes in their plain and their per-Cube forms.
var startTakesAny = map[string]anyValue{
	tokenVar:                 {"an odd token", "any text is a token; one the store cannot keep is the store's error"},
	env.ACMEEmail:            {"not an address", "the ACME order's, after the start, which logs its failure; unread outside acme"},
	env.ACMEDirectory:        {"not a URL", "the ACME order's, after the start, which logs its failure; unread outside acme"},
	env.PublicURL:            {"not a URL", "the announcement's url, as it is"},
	env.AppContractMin:       {"not a number", "a test server's hidden override of /healthz's app_contract.min; what is no whole number above 0 leaves the constant"},
	env.AllowedHosts:         {"not a name", "names an open server answers to, as they are; a name no client sends allows nothing"},
	env.LocalNames:           {"not a name", "names of the box's own certificate; what is no name and no address adds nothing to it"},
	env.ProxyCerts:           {"no/such/file", "the proxy's certificate files, read as the signed answer needs them; one that does not read is warned of and refuses that answer alone"},
	"MASSIMO_UPDATE_REQUEST": {"no/such/request", "the request file an update from the API writes"},
	"MASSIMO_UPDATE_CHANNEL": {"nightlyy", "the channel an update check asks for, which says so of one it does not know"},
	update.APIVar:            {"not a URL", "an update check's, which fails on a bad one and says so"},
	update.TokenVar:          {"not a token", "an update check's, which fails on a bad one and says so"},
	env.FileVar:              {"no such file", "names the settings file, read before its lines: a file not there is none, and one that cannot be read stops every command, the file's refusal, not a setting's"},
	env.SN:                   {"not a serial", "picks a Cube: one neither the file nor the store has is looked for on the LAN"},

	env.Address:                             {"127.0.0.1:99999", "a bad address costs that Cube alone, which warns and tries again"},
	env.PerCube(env.Address, guardCube):     {"127.0.0.1:99999", "a bad address costs that Cube alone, which warns and tries again"},
	env.Name:                                {"an odd name", "a Cube's name, as it is"},
	env.PerCube(env.Name, guardCube):        {"an odd name", "a Cube's name, as it is"},
	env.Proxy:                               {"127.0.0.1:99999", "a bad proxy address costs that Cube's proxy, which warns; the guard's runs give -proxy off"},
	env.PerCube(env.Proxy, guardCube):       {"127.0.0.1:99999", "a bad proxy address costs that Cube's proxy, which warns; the guard's runs give -proxy off"},
	env.ProxySerial:                         {"not a serial", "the serial of the proxy's discovery answers, as it is"},
	env.PerCube(env.ProxySerial, guardCube): {"not a serial", "the serial of the proxy's discovery answers, as it is"},
	env.Key:                                 {"not hex", "read no more, the portal's (env.Removed)"},
	env.PerCube(env.Key, guardCube):         {"not hex", "read no more, the portal's (env.Removed)"},
	env.IV:                                  {"not hex", "read no more, the portal's (env.Removed)"},
	env.PerCube(env.IV, guardCube):          {"not hex", "read no more, the portal's (env.Removed)"},
}

// serveVariables are the variables serve reads, each with where it is
// named: the MASSIMO_ names the product's code spells, a string literal
// each or env.Prefix and one, in the files massimo is built from
// (serveFiles), every command's, which serve reads too; the variables of
// flagVars and of the start's checks; and the per-Cube form, for
// guardCube, of each Cube variable that has one. env.Known is a switch
// and lists nothing, so the code is the list: a name made otherwise at
// run time is not found, and the platform's variables, such as systemd's
// INVOCATION_ID and Windows's ProgramData, say where serve runs and are
// no settings.
func serveVariables(t *testing.T) map[string]string {
	t.Helper()
	isName := regexp.MustCompile(`^MASSIMO_[A-Z0-9]+(_[A-Z0-9]+)*$`)
	out := map[string]string{}
	add := func(name, where string) {
		if _, ok := out[name]; !ok {
			out[name] = where
		}
	}
	fset := token.NewFileSet()
	for _, path := range serveFiles(t) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(src, []byte("MASSIMO_")) && !bytes.Contains(src, []byte("Prefix")) {
			continue
		}
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		// prefix reports whether e is env.Prefix, its name in package
		// env and the selector elsewhere, or a sum that ends in it, as
		// "…"+env.Prefix.
		prefix := func(e ast.Expr) bool {
			for {
				b, ok := e.(*ast.BinaryExpr)
				if !ok || b.Op != token.ADD {
					break
				}
				e = b.Y
			}
			switch e := e.(type) {
			case *ast.Ident:
				return f.Name.Name == "env" && e.Name == "Prefix"
			case *ast.SelectorExpr:
				x, ok := e.X.(*ast.Ident)
				return ok && x.Name == "env" && e.Sel.Name == "Prefix"
			}
			return false
		}
		ast.Inspect(f, func(n ast.Node) bool {
			var name string
			var at token.Pos
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					name, _ = strconv.Unquote(n.Value)
					at = n.Pos()
				}
			case *ast.BinaryExpr:
				if lit, ok := n.Y.(*ast.BasicLit); ok && n.Op == token.ADD && lit.Kind == token.STRING && prefix(n.X) {
					s, _ := strconv.Unquote(lit.Value)
					name, at = env.Prefix+s, lit.Pos()
				}
			}
			if isName.MatchString(name) {
				add(name, fset.Position(at).String())
			}
			return true
		})
	}
	for f, v := range flagVars {
		add(v, "flagVars, -"+f)
	}
	for _, c := range startChecks {
		for _, v := range c.vars {
			if !strings.HasSuffix(v, "_") {
				add(v, "startChecks")
			}
		}
	}
	for name := range maps.Clone(out) {
		if pc := env.PerCube(name, guardCube); strings.HasPrefix(name, env.Prefix) && (env.Known(pc) || env.Removed(pc)) {
			add(pc, "the per-Cube form of "+name)
		}
	}
	return out
}

// serveFiles are the files massimo is built from on Linux, macOS and
// Windows, of this module's packages alone: those go list -deps names
// for each system, which leaves out the tests' files and the test kit,
// as no file of the program imports it (TestOnlyTestsImportTheKit). A
// path is relative to this directory, as a failure names it.
func serveFiles(t *testing.T) []string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		cmd := exec.Command("go", "list", "-deps", "-json=Dir,GoFiles,CgoFiles,Module", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v\n%s", goos, err, stderr.Bytes())
		}
		for d := json.NewDecoder(bytes.NewReader(out)); d.More(); {
			var p struct {
				Dir               string
				GoFiles, CgoFiles []string
				Module            *struct{ Main bool }
			}
			if err := d.Decode(&p); err != nil {
				t.Fatalf("go list for %s: %v", goos, err)
			}
			if p.Module == nil || !p.Module.Main {
				continue
			}
			for _, name := range append(p.GoFiles, p.CgoFiles...) {
				path := filepath.Join(p.Dir, name)
				if rel, err := filepath.Rel(wd, path); err == nil {
					path = rel
				}
				files[path] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(files))
}

// guardArgs are the built massimo's arguments for a settings file and a
// data directory: loopback only, a search on the LAN only at target, a
// socket the test holds, and no proxy; -data and -listen where the lines
// do not set their variables, which the flags would fix. given are
// serve's flags given, as fixedSettings takes them.
func guardArgs(file, data, target string, lines []string) (args []string, given map[string]string) {
	sets := func(k string) bool {
		return slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, k+"=") })
	}
	args = []string{"-env", file}
	if !sets(env.DataVar) {
		args = append(args, "-data", data)
	}
	given = map[string]string{"discover-interval": "0", "discover-target": target, "discover-listen": "127.0.0.1:0", "proxy": "off"}
	if !sets("MASSIMO_LISTEN") {
		given["listen"] = "127.0.0.1:0"
	}
	args = append(args, "serve")
	for _, f := range slices.Sorted(maps.Keys(given)) {
		args = append(args, "-"+f, given[f])
	}
	return args, given
}

// guardEnv is the built massimo's environment: this process's, without
// its MASSIMO_ variables and the marks of a systemd service, and with no
// settings file but the one -env names.
func guardEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "MASSIMO_") && !strings.HasPrefix(kv, "INVOCATION_ID=") && !strings.HasPrefix(kv, "SYSTEMD_EXEC_PID=") {
			out = append(out, kv)
		}
	}
	return append(out, env.FileVar+"="+os.DevNull)
}

// guardStart starts serve from the built massimo over a settings file of
// lines, with a data directory of its own (guardArgs) and base for its
// environment.
func guardStart(t *testing.T, base, lines []string) *builtServe {
	t.Helper()
	settingsFile := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(settingsFile, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args, _ := guardArgs(settingsFile, t.TempDir(), testkit.ListenPacket(t).LocalAddr().String(), lines)
	cmd := exec.Command(builtBinary(t), args...)
	cmd.Env = base
	return runBuilt(t, cmd)
}
