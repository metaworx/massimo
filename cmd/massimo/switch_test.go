// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A switch is on or off in the usual spellings, enabled and disabled
// among them; anything else is refused with the variable's name.
func TestParseSwitch(t *testing.T) {
	t.Parallel()
	for v, want := range map[string]bool{"on": true, "ON": true, "true": true, "yes": true, "1": true, " on ": true, "enabled": true, "Enabled": true,
		"": false, "off": false, "false": false, "no": false, "0": false, "disabled": false, "DISABLED": false} {
		if got, err := parseSwitch(rebootVar, v); err != nil || got != want {
			t.Errorf("%q: %v %v", v, got, err)
		}
	}
	if _, err := parseSwitch(rebootVar, "maybe"); err == nil || !strings.Contains(err.Error(), `MASSIMO_REBOOT "maybe": want on or off`) {
		t.Fatalf("maybe: %v", err)
	}
}

// A switch flag takes the same values, stands alone for on, and starts
// from its variable's value; an empty variable leaves it unset.
func TestSwitchFlag(t *testing.T) {
	t.Parallel()
	parse := func(variable string, args ...string) (*switchFlag, error) {
		f, err := newSwitchFlag("announce", "MASSIMO_ANNOUNCE", variable)
		if err != nil {
			return f, err
		}
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fs.Var(f, "announce", "")
		return f, fs.Parse(args)
	}
	for _, c := range []struct {
		variable string
		args     []string
		on, set  bool
	}{
		{"", nil, false, false},
		{"", []string{"-announce"}, true, true},
		{"", []string{"-announce=disabled"}, false, true},
		{"enabled", nil, true, true},
		{"off", []string{"-announce=YES"}, true, true},
	} {
		f, err := parse(c.variable, c.args...)
		if err != nil || f.on != c.on || f.set != c.set {
			t.Errorf("%q %v: on %v set %v, %v", c.variable, c.args, f.on, f.set, err)
		}
	}
	if _, err := parse("", "-announce=maybe"); err == nil || !strings.Contains(err.Error(), `-announce "maybe": want on or off`) {
		t.Errorf("-announce=maybe: %v", err)
	}
	if f, err := parse("maybe"); err == nil || !strings.Contains(err.Error(), `MASSIMO_ANNOUNCE "maybe"`) || f.set {
		t.Errorf("MASSIMO_ANNOUNCE=maybe: %v", err)
	}
}

// A switch's value given after a space ends the flags at the value:
// serve refuses the argument it is left with, before it opens anything,
// and says how to write the switch; another stray argument is refused
// too, without the hint.
func TestServeRefusesAStrayArgument(t *testing.T) {
	clearCubeEnv(t)
	resetLogLevel(t)
	base := []string{"-addr", "127.0.0.1:1", "-listen", "127.0.0.1:0"}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-announce", "off", "-proxy", "off"}, `serve: unexpected argument "off": write -announce=off, a switch takes its value after =`},
		{[]string{"-allow-reboot", "off", "-proxy", "off"}, `serve: unexpected argument "off": write -allow-reboot=off, a switch takes its value after =`},
		{[]string{"--announce", "Yes"}, `serve: unexpected argument "Yes": write -announce=Yes`},
		{[]string{"-proxy", "off", "extra"}, `serve: unexpected argument "extra"`},
	} {
		err := runServe(append(append([]string{}, base...), c.args...))
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%v: %v, want %s", c.args, err, c.want)
		}
		if err != nil && c.args[len(c.args)-1] == "extra" && strings.Contains(err.Error(), "write -") {
			t.Errorf("%v: a hint for no switch: %v", c.args, err)
		}
	}
}

// What follows an empty -token may be the token, typed after a space:
// serve refuses it without showing it, in the error or on stderr. An
// argument after another flag is quoted as any stray one.
func TestServeKeepsWhatFollowsAnEmptyToken(t *testing.T) {
	clearCubeEnv(t)
	resetLogLevel(t)
	const made = "made-up-token"
	const hidden = "serve: -token got no value, and what followed it is not shown: write -token=<value>, without a space"
	base := []string{"-addr", "127.0.0.1:1", "-listen", "127.0.0.1:0"}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-token=", made}, hidden},
		{[]string{"--token=", made, "-proxy", "off"}, hidden},
		{[]string{"-token", "", made}, hidden},
		{[]string{"-token", "=", made}, hidden},
		{[]string{"--token", "=", "-" + made}, hidden},
		{[]string{"-token", " ", made}, hidden},
		{[]string{"-token= ", made}, hidden},
		{[]string{"-token=", "-" + made}, hidden},
		{[]string{"-token=", "--" + made + "=x"}, hidden},
		{[]string{"-token=", "---" + made}, hidden},
		{[]string{"-token=", "-proxy", "off", "extra"}, `serve: unexpected argument "extra"`},
		{[]string{"extra", "-token=", made}, `serve: unexpected argument "extra"`},
	} {
		out, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
		if err != nil {
			t.Fatal(err)
		}
		stderr := os.Stderr
		os.Stderr = out
		err = runServe(append(append([]string{}, base...), c.args...))
		os.Stderr = stderr
		out.Close()
		printed, readErr := os.ReadFile(out.Name())
		if readErr != nil {
			t.Fatal(readErr)
		}
		if err == nil || err.Error() != c.want {
			t.Errorf("%q: %v, want %s", c.args, err, c.want)
		}
		if strings.Contains(string(printed), made) {
			t.Errorf("%q: stderr shows the value: %s", c.args, printed)
		}
	}
}

// serve takes the switch of the common passwords from its flag and from
// its variable, the flag first: off, the log warns at the start and the
// server says so; without either it is on. A value the flag does not
// take is refused before anything is opened.
func TestServeCommonPasswordsSwitch(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	const warned = "common passwords are not refused: the list is off"
	for _, c := range []struct {
		what string
		env  []string
		args []string
		on   bool
		by   string
	}{
		{what: "neither", on: true},
		{what: "the flag", args: []string{"-common-passwords=off"}, by: "-common-passwords"},
		{what: "the variable", env: []string{env.CommonPasswords + "=off"}, by: env.CommonPasswords},
		{what: "the flag over the variable", env: []string{env.CommonPasswords + "=off"}, args: []string{"-common-passwords"}, on: true},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			s := startBuiltServe(t, c.env, append([]string{"-proxy", "off"}, c.args...)...)
			code, text := get(t, "http://"+s.addr+"/healthz", "")
			var h struct {
				CommonPasswords *bool `json:"common_passwords"`
			}
			if code != 200 || json.Unmarshal([]byte(text), &h) != nil || h.CommonPasswords == nil || *h.CommonPasswords != c.on {
				t.Errorf("GET /healthz: %d %s, want common_passwords %v", code, text, c.on)
			}
			if c.on {
				s.log.HasNot(t, 0, "a warning with the list on", testkit.Msg(warned))
				return
			}
			s.log.Await(t, 0, "the start's warning", testkit.MsgAt(slog.LevelWarn, warned, "by", c.by), serveWait)
		})
	}
	// A value that is neither is refused at the flags; one taken would
	// leave serve running, so the run is given a limit.
	ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(time.Minute))
	defer cancel()
	out, err := exec.CommandContext(ctx, builtBinary(t), "-env", os.DevNull, "-data", t.TempDir(),
		"serve", "-listen", "127.0.0.1:0", "-proxy", "off", "-discover-interval", "0", "-common-passwords=maybe").CombinedOutput()
	const refused = `invalid boolean value "maybe" for -common-passwords: -common-passwords "maybe": want on or off`
	if err == nil || ctx.Err() != nil || !strings.Contains(string(out), refused) {
		t.Errorf("-common-passwords=maybe: %v (%v), want %q:\n%s", err, ctx.Err(), refused, out)
	}
}
