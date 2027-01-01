// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytemare/opaque"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// runUserWith runs massimo user with a standard input and returns what
// it printed.
func runUserWith(t *testing.T, input string, args ...string) (string, error) {
	t.Helper()
	testkit.Swapping(t)
	var out bytes.Buffer
	stdin, stdout = strings.NewReader(input), &out
	defer func() { stdin, stdout = nil, nil }()
	err := runUser(args)
	return out.String(), err
}

// signsIn runs a sign-in by OPAQUE against the store with the browser's
// key stretching, as the web UI's client would: whether the password
// opens the user's record.
func signsIn(t *testing.T, st *store.Store, name, password string) bool {
	t.Helper()
	c, err := opaque.DefaultConfiguration().Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := c.GenerateKE1([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	start, err := st.StartOpaque(context.Background(), name, ke1.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	ke2, err := c.Deserialize.KE2(start.KE2)
	if err != nil {
		t.Fatal(err)
	}
	m, tt, p, _ := store.ParseKSF(start.KSF)
	ke3, _, _, err := c.GenerateKE3(ke2, nil, nil, store.BrowserKSF(m, tt, p))
	return err == nil && st.FinishOpaque(start, ke3.Serialize()) == nil
}

// The user commands against a store in a temporary directory, with the
// password from standard input, and the audit rows they leave.
func TestUserCommands(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	if out, err := runUserWith(t, "a-pass-001\n", "add", "Anna", "-role", "operator", "-display-name", "Anna", "-password-stdin"); err != nil || !strings.Contains(out, "user anna added with the role operator") {
		t.Fatalf("add: %q %v", out, err)
	}
	if _, err := runUserWith(t, "", "add", "anna", "-no-password"); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Fatalf("add twice: %v", err)
	}
	if _, err := runUserWith(t, "", "add", "bob", "-role", "nope", "-no-password"); err == nil {
		t.Fatal("unknown role accepted")
	}
	if _, err := runUserWith(t, "", "add", "bob"); err == nil || !strings.Contains(err.Error(), "no terminal") {
		t.Fatalf("add without a terminal: %v", err)
	}
	if _, err := runUserWith(t, "\n", "add", "bob", "-password-stdin"); err == nil {
		t.Fatal("empty password accepted")
	}
	// The end dates come from the real clock, which the command compares
	// them with: a date written out expires some day, and the list then
	// says "expired" where the test wants "until". The command prints the
	// day in the local zone, so the test names it the same way.
	const day = "2006-01-02"
	ends := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	ended := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	if _, err := runUserWith(t, "", "add", "-no-password", "-role", "guest", "-expires", ends.Format(time.RFC3339), "guest1"); err != nil {
		t.Fatalf("add a guest with the flags first: %v", err)
	}
	if _, err := runUserWith(t, "", "add", "-no-password", "-role", "guest", "-expires", ended.Format(time.RFC3339), "guest2"); err != nil {
		t.Fatalf("add a guest that has ended: %v", err)
	}
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	anna, ok, _ := st.User(ctx, "anna")
	if !ok || anna.Role != store.RoleOperator || !anna.HasPassword || anna.DisplayName != "Anna" {
		t.Fatalf("anna %+v", anna)
	}
	if !signsIn(t, st, "anna", "a-pass-001") || anna.AuthVersion != 2 {
		t.Fatalf("anna does not sign in by OPAQUE: auth_version %d", anna.AuthVersion)
	}
	g, _, _ := st.User(ctx, "guest1")
	if g.Role != store.RoleGuest || g.ExpiresAt.IsZero() || g.HasPassword {
		t.Fatalf("guest %+v", g)
	}
	st.Close()

	out, err := runUserWith(t, "", "list")
	if err != nil || !strings.Contains(out, "anna") || !strings.Contains(out, "operator") || !strings.Contains(out, "until "+ends.Local().Format(day)) || !strings.Contains(out, "NAME") {
		t.Fatalf("list: %q %v", out, err)
	}
	if !strings.Contains(out, "expired "+ended.Local().Format(day)) {
		t.Fatalf("list, a guest that has ended: %q", out)
	}
	if _, err := runUserWith(t, "a-pass-002\n", "passwd", "anna", "-password-stdin"); err != nil {
		t.Fatalf("passwd: %v", err)
	}
	if _, err := runUserWith(t, "x\n", "passwd", "nobody", "-password-stdin"); err == nil {
		t.Fatal("passwd of nobody")
	}
	if out, err := runUserWith(t, "", "disable", "anna"); err != nil || !strings.Contains(out, "disabled") {
		t.Fatalf("disable: %q %v", out, err)
	}
	if out, err := runUserWith(t, "", "enable", "anna"); err != nil || !strings.Contains(out, "enabled") {
		t.Fatalf("enable: %q %v", out, err)
	}
	key, err := runUserWith(t, "", "token", "anna", "-label", "Loxone")
	key = strings.TrimSpace(key)
	if err != nil || len(key) != 64 {
		t.Fatalf("token: %q %v", key, err)
	}
	if _, err := runUserWith(t, "", "token", "anna"); err == nil {
		t.Fatal("token without a label")
	}
	runUserWith(t, "", "token", "anna", "-label", "Second")
	st, _ = store.OpenReadOnly(dir, store.Options{})
	tok, ok, _ := st.TokenByHash(ctx, store.HashToken(key))
	if !ok || tok.Label != "Loxone" || tok.Kind != store.TokenAPI {
		t.Fatalf("key %+v %v", tok, ok)
	}
	if !signsIn(t, st, "anna", "a-pass-002") || signsIn(t, st, "anna", "a-pass-001") {
		t.Fatal("password not set")
	}
	st.Close()
	if out, err := runUserWith(t, "", "revoke", "anna", "999"); err == nil {
		t.Fatalf("revoke unknown: %q", out)
	}
	if out, err := runUserWith(t, "", "revoke", "anna", "1"); err != nil || !strings.Contains(out, "1 token(s)") {
		t.Fatalf("revoke one: %q %v", out, err)
	}
	if out, err := runUserWith(t, "", "revoke", "anna"); err != nil || !strings.Contains(out, "1 token(s)") {
		t.Fatalf("revoke the rest: %q %v", out, err)
	}
	st, _ = store.OpenReadOnly(dir, store.Options{})
	defer st.Close()
	if list, _ := st.Tokens(ctx, anna.ID); len(list) != 0 {
		t.Fatalf("tokens left %+v", list)
	}
	rows, _ := st.AuditList(ctx, time.Time{}, 100, "")
	actions := map[string]int{}
	for _, r := range rows {
		if r.Remote != store.RemoteCLI || r.EffectiveUserID != 0 {
			t.Fatalf("audit row %+v", r)
		}
		actions[r.Action+":"+r.Result]++
	}
	for _, want := range []string{"user.add:ok", "user.add:failed", "user.update:ok", "token.add:ok", "token.revoke:ok"} {
		if actions[want] == 0 {
			t.Errorf("no audit row %s in %v", want, actions)
		}
	}
	if _, err := runUserWith(t, "", "nope"); err == nil {
		t.Fatal("unknown command")
	}
	if _, err := runUserWith(t, ""); err == nil {
		t.Fatal("no command")
	}
}

// user tokens lists a user's live sessions and keys with the ids that
// user revoke takes, so that one leaked key can go alone.
func TestUserTokens(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	if _, err := runUserWith(t, "", "add", "anna", "-no-password"); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, label := range []string{"Loxone", "laptop"} {
		out, err := runUserWith(t, "", "token", "anna", "-label", label)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, strings.TrimSpace(out))
	}
	// A key made on the box counts as having passed a second factor (AP
	// SecondFactor, D61-A).
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		secret := k[strings.LastIndexAny(k, " \n")+1:]
		if tok, ok, err := st.TokenByHash(context.Background(), store.HashToken(secret)); err != nil || !ok || !tok.Factor {
			t.Errorf("a key of user token: found %v, marked %v, %v", ok, tok.Factor, err)
		}
	}
	st.Close()
	out, err := runUserWith(t, "", "tokens", "anna")
	if err != nil {
		t.Fatalf("tokens: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[1], "Loxone") || !strings.Contains(lines[2], "laptop") ||
		!strings.Contains(lines[1], "api") || !strings.Contains(lines[1], "never") {
		t.Fatalf("tokens:\n%s", out)
	}
	for _, k := range keys {
		if strings.Contains(out, k) {
			t.Fatal("a key's secret listed")
		}
	}
	id := strings.Fields(lines[1])[0]
	if out, err := runUserWith(t, "", "revoke", "anna", id); err != nil || !strings.Contains(out, "1 token(s)") {
		t.Fatalf("revoke %s: %q %v", id, out, err)
	}
	if out, _ := runUserWith(t, "", "tokens", "anna"); strings.Contains(out, "Loxone") || !strings.Contains(out, "laptop") {
		t.Fatalf("after the revoke:\n%s", out)
	}
	if _, err := runUserWith(t, "", "tokens", "nobody"); err == nil {
		t.Fatal("tokens of nobody")
	}
}

// user revoke takes the keys a key made with it, and theirs, and says
// which, beyond the user's own tokens it names (AP KeyLife, Block 2); a
// revoke of every token of a user goes on past those an earlier revoke
// of the same run took, a key's heir and its session.
func TestUserRevokeHeirs(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	for _, name := range []string{"anna", "bob"} {
		if _, err := runUserWith(t, "", "add", name, "-no-password"); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	anna, _, _ := st.User(ctx, "anna")
	bob, _, _ := st.User(ctx, "bob")
	key := func(userID int64, label string, madeBy int64) store.Token {
		t.Helper()
		tok, _, err := st.AddKey(ctx, userID, store.KeyOptions{Label: label, MadeBy: madeBy})
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	one := key(anna.ID, "one", 0)
	ofOne := key(bob.ID, "bob's, made with one", one.ID)
	root := key(anna.ID, "root", 0)
	child := key(anna.ID, "child", root.ID)
	ofChild := key(bob.ID, "bob's, made with child", child.ID)
	if _, _, err := st.AddKeySession(ctx, root.ID, "phone", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	st.Close()

	out, err := runUserWith(t, "", "revoke", "anna", strconv.FormatInt(one.ID, 10))
	if want := fmt.Sprintf("1 token(s) of anna revoked, with 1 key(s) made by them: %d", ofOne.ID); err != nil || !strings.Contains(out, want) {
		t.Fatalf("revoke one: %q %v, want %q", out, err, want)
	}
	out, err = runUserWith(t, "", "revoke", "anna")
	if want := fmt.Sprintf("3 token(s) of anna revoked, with 1 key(s) made by them: %d", ofChild.ID); err != nil || !strings.Contains(out, want) {
		t.Fatalf("revoke every one: %q %v, want %q", out, err, want)
	}
	if out, _ := runUserWith(t, "", "tokens", "bob"); strings.Contains(out, "made with") {
		t.Fatalf("bob's heirs after the revokes:\n%s", out)
	}
	if out, _ := runUserWith(t, "", "tokens", "anna"); len(strings.Split(strings.TrimSpace(out), "\n")) != 1 {
		t.Fatalf("anna's tokens after the revoke of every one:\n%s", out)
	}
}

// Each user command that changed something writes a change line of the
// server's, by the command line, naming the user as they are then; the
// key a token command prints is in none (AP Logging v1.1, Block 6).
func TestUserCommandsLog(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	if _, err := runUserWith(t, "", "add", "anna", "-no-password", "-display-name", "Anna"); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserWith(t, "", "disable", "anna"); err != nil {
		t.Fatal(err)
	}
	out, err := runUserWith(t, "", "token", "anna", "-label", "phone")
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rows, err := st.Events(context.Background(), store.EventQuery{Kind: "change", Limit: 10})
	if err != nil || len(rows) != 3 {
		t.Fatalf("%d change lines, %v", len(rows), err)
	}
	var actions []string
	for i := len(rows) - 1; i >= 0; i-- {
		r := rows[i]
		var ev struct {
			Source  string
			Summary map[string]any
		}
		if err := json.Unmarshal(r.Data, &ev); err != nil {
			t.Fatal(err)
		}
		if r.CubeID != 0 || r.Source != "config" || ev.Source != "config" || ev.Summary["via"] != "cli" || r.EffectiveUserID != 0 {
			t.Fatalf("line %d: %+v %s", i, r, r.Data)
		}
		actions = append(actions, ev.Summary["action"].(string))
		if ev.Summary["action"] == "user.add" {
			subject, _ := ev.Summary["subject"].(map[string]any)
			if subject["name"] != "anna" || subject["display_name"] != "Anna" || subject["uuid"] == nil {
				t.Fatalf("the user added: %v", ev.Summary)
			}
		}
		for _, line := range strings.Fields(out) {
			if len(line) > 20 && strings.Contains(string(r.Data), line) {
				t.Fatalf("the printed key %q in the log: %s", line, r.Data)
			}
		}
	}
	if strings.Join(actions, ",") != "user.add,user.update,token.add" {
		t.Fatalf("the actions: %v", actions)
	}
}

// The first regular user user add makes, whatever its role, is told what
// was set up before it, as the page's first owner is (AP AccessEnds,
// D12): a second line of output, a part for each list, the integration's
// name without its control and format characters, and the log's
// open_setup line at warn, by the command line, naming the integration
// and not its key; user list and user tokens print the name without them
// too. Not on a clean store, nor for a second user.
func TestUserAddSaysWhatWasSetUp(t *testing.T) {
	clearCubeEnv(t)
	ctx := context.Background()
	for _, setUp := range []bool{true, false} {
		dir := t.TempDir()
		t.Setenv(env.DataVar, dir)
		st, err := store.Open(dir, store.Options{Version: "test"})
		if err != nil {
			t.Fatal(err)
		}
		var key, uuid string
		if setUp {
			// a name with an escape sequence, as a request without a credential may report one
			req, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa \x1b[2J\u202eEs\u2066empio\u2069", InstanceID: "0123456789abcdef0123456789abcdef"}, "ABCDEF")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := st.ApproveIntegration(ctx, req.UUID, []string{"read"}, "", 0); err != nil {
				t.Fatal(err)
			}
			uuid = req.UUID
			if key, _, err = st.CollectIntegrationKey(ctx, req.UUID, "ABCDEF"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", AutoCreate: true, Enabled: true}, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "work", Issuer: "https://work.example.com", ClientID: "massimo", Enabled: true}, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := st.UpdateRole(ctx, store.RoleViewer, func(r *store.Role) error { r.Capabilities = append(r.Capabilities, "users"); return nil }, 0); err != nil {
				t.Fatal(err)
			}
			if err := st.SetCapabilityDisabled(ctx, "update", true, 0); err != nil {
				t.Fatal(err)
			}
		}
		st.Close()
		first, err := runUserWith(t, "a-long-secret-1\n", "add", "anna", "-role", "viewer", "-password-stdin")
		if err != nil {
			t.Fatal(err)
		}
		second, err := runUserWith(t, "", "add", "bob", "-no-password")
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(first), "\n")
		const told = "still in effect from before this user: 1 integration (Casa [2JEsempio); sign-in providers: cloud (creates users), work; " +
			"roles added or changed: viewer; capabilities off: update; check them in System settings"
		if setUp && (len(lines) != 2 || !strings.HasPrefix(lines[0], "user anna added with the role viewer") || lines[1] != told) ||
			!setUp && len(lines) != 1 || strings.Count(second, "\n") != 1 {
			t.Fatalf("set up %v: the first user's output %q, the second's %q", setUp, first, second)
		}
		ro, err := store.OpenReadOnly(dir, store.Options{})
		if err != nil {
			t.Fatal(err)
		}
		rows, err := ro.Events(ctx, store.EventQuery{Kind: "open_setup", Limit: 10})
		ro.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !setUp {
			if len(rows) != 0 {
				t.Fatalf("a clean store: %d open_setup lines", len(rows))
			}
			continue
		}
		if list, err := runUserWith(t, "", "list"); err != nil || strings.ContainsAny(list, "\x1b\u202e\u2066\u2069") || !strings.Contains(list, "Casa [2JEsempio") {
			t.Fatalf("user list: %q %v", list, err)
		}
		if tokens, err := runUserWith(t, "", "tokens", uuid+":"); err != nil || strings.ContainsAny(tokens, "\x1b\u202e\u2066\u2069") || !strings.Contains(tokens, "integration Casa [2JEsempio") {
			t.Fatalf("user tokens: %q %v", tokens, err)
		}
		if len(rows) != 1 || rows[0].Level != store.LevelWarn || rows[0].Source != "system" || rows[0].CubeID != 0 {
			t.Fatalf("%d open_setup lines: %+v", len(rows), rows)
		}
		var ev struct {
			Kind, Source, Level string
			Summary             map[string]any
		}
		if err := json.Unmarshal(rows[0].Data, &ev); err != nil {
			t.Fatal(err)
		}
		integs, _ := ev.Summary["integrations"].([]any)
		var named any
		if len(integs) == 1 {
			named = integs[0].(map[string]any)["name"]
		}
		if ev.Kind != "open_setup" || ev.Level != "warn" || ev.Summary["user"] != "anna" || ev.Summary["role"] != "viewer" || ev.Summary["via"] != "cli" ||
			named != "Casa \x1b[2J\u202eEs\u2066empio\u2069" || strings.Contains(string(rows[0].Data), key) || strings.Contains(string(rows[0].Data), "a-long-secret-1") {
			t.Fatalf("the line: %s", rows[0].Data)
		}
	}
}

// Help, and a command with wrong arguments, print the usage without
// opening the store, which would create it with its keys: here in the
// current directory, the data directory when no -data is given.
func TestHelpCreatesNoStore(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv(env.DataVar, "")
	// store backup without a file asks the serve of MASSIMO_LISTEN first:
	// one that answers nowhere
	t.Setenv("MASSIMO_LISTEN", "127.0.0.1:1")
	run := map[string]func([]string) error{
		"user": func(args []string) error { _, err := runUserWith(t, "", args...); return err },
		// The server's backups, under their older names here, are the
		// table's to run.
		"store": func(args []string) error {
			cmd, rest, _, ok := resolve(append([]string{"store"}, args...))
			if !ok {
				t.Fatalf("store %v: no command", args)
			}
			return cmd.run(rest)
		},
	}
	for _, c := range []struct {
		help bool
		args string
	}{
		{true, "user -h"}, {true, "user help"}, {true, "user --help"},
		{true, "user add -h"}, {true, "user add anna -h"}, {true, "user list -h"},
		{true, "user passwd -h"}, {true, "user disable -h"}, {true, "user enable -h"},
		{true, "user token -h"}, {true, "user tokens -h"}, {true, "user revoke -h"}, {true, "user rename -h"},
		{true, "user totp -h"}, {false, "user totp"}, {false, "user totp anna"}, {false, "user totp anna on"},
		{true, "store -h"}, {true, "store help"}, {true, "store backup -h"},
		{true, "store migrate -h"}, {true, "store info -h"},
		{true, "store keygen -h"}, {true, "store inspect -h"}, {true, "store decrypt -h"},
		{false, "store keygen"}, {false, "store keygen -kind rsa"}, {false, "store keygen -kind pq extra"},
		{false, "store inspect"}, {false, "store inspect backup.zip"},
		{false, "store decrypt backup.zip"}, {false, "store decrypt backup.zip -key key.txt"},
		{false, "user"}, {false, "user bogus"}, {false, "user add"},
		{false, "user add -x anna"}, {false, "user add anna -no-password -expires tomorrow"},
		{false, "user list extra"}, {false, "user passwd"}, {false, "user disable"},
		{false, "user enable anna bob"}, {false, "user token anna"}, {false, "user tokens"},
		{false, "user revoke"}, {false, "user revoke anna x"}, {false, "user rename anna"},
		{false, "user rename anna bob -no-password -password-stdin"},
		{false, "store"}, {false, "store bogus"}, {false, "store backup"}, {false, "store backup -target nas"}, {false, "store backup x.db -target nas"},
		{true, "store backups -h"}, {true, "store push -h"}, {false, "store backups"}, {false, "store push x"}, {false, "store pull x nas"},
		{true, "store restore -h"}, {false, "store restore"}, {false, "store restore x"}, {false, "store restore x -key k"}, {false, "store restore x -key k -scope users"},
		{false, "store migrate extra"}, {false, "store info extra"},
	} {
		f := strings.Fields(c.args)
		err := run[f[0]](f[1:])
		switch {
		case c.help && err != nil && !errors.Is(err, flag.ErrHelp):
			t.Errorf("%s: %v", c.args, err)
		case !c.help && err == nil:
			t.Errorf("%s: no error", c.args)
		}
		left, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(left) > 0 {
			t.Fatalf("%s left %s in the directory", c.args, left[0].Name())
		}
	}
}

// massimo user and store migrate create no store in a directory nobody
// named: the current directory without massimo.db. They name the
// service's command where the service is installed, -data where not;
// a change says which store it was written to, and a store other than
// the service's draws a warning. The service's directory is the test's
// (serviceFiles), which Windows does not use.
func TestUserStoreDir(t *testing.T) {
	testkit.Swapping(t)
	if runtime.GOOS == "windows" {
		t.Skip("the service's store is under %ProgramData% on Windows")
	}
	clearCubeEnv(t)
	_, stateDir := serviceFiles(t)
	cwd := t.TempDir()
	t.Chdir(cwd)
	var errOut bytes.Buffer
	stderr = &errOut
	t.Cleanup(func() { stderr = os.Stderr })
	empty := func(what string) {
		t.Helper()
		if left, _ := os.ReadDir(cwd); len(left) > 0 {
			t.Fatalf("%s left %s in the current directory", what, left[0].Name())
		}
	}

	_, err := runUserWith(t, "a-pass-001\n", "add", "anna", "-password-stdin")
	if err == nil || !strings.Contains(err.Error(), "user add: no massimo.db in the current directory") ||
		!strings.Contains(err.Error(), stateDir) || !strings.Contains(err.Error(), "sudo -u _massimo") {
		t.Fatalf("add with the service installed: %v", err)
	}
	empty("add")
	if err := runStore([]string{"migrate"}); err == nil || !strings.Contains(err.Error(), "store migrate: no massimo.db") {
		t.Fatalf("migrate: %v", err)
	}
	empty("migrate")
	if err := os.Remove(stateDir); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserWith(t, "", "list"); err == nil || !strings.Contains(err.Error(), "give -data") {
		t.Fatalf("list without a service: %v", err)
	}
	empty("list")
	if err := os.Mkdir(stateDir, 0o750); err != nil {
		t.Fatal(err)
	}

	other := t.TempDir()
	t.Setenv(env.DataVar, other)
	out, err := runUserWith(t, "a-pass-001\n", "add", "anna", "-password-stdin")
	if want := "(store " + filepath.Join(other, store.FileName) + ")"; err != nil || !strings.Contains(out, want) {
		t.Fatalf("add with MASSIMO_DATA: %q %v, want %q", out, err, want)
	}
	if w := errOut.String(); !strings.Contains(w, "warning: "+filepath.Join(other, store.FileName)+" is not the service's store, which is in "+stateDir) {
		t.Fatalf("the warning: %q", w)
	}
	errOut.Reset()
	if _, err := runUserWith(t, "", "token", "anna", "-label", "x"); err != nil || !strings.Contains(errOut.String(), "API key 1 of anna (store ") {
		t.Fatalf("token: %v %q", err, errOut.String())
	}

	// A store already in the current directory is used, as a
	// developer's checkout has one; the service's own draws no warning.
	t.Setenv(env.DataVar, cwd)
	if _, err := runUserWith(t, "", "add", "bob", "-no-password"); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.DataVar, "")
	if out, err := runUserWith(t, "", "disable", "bob"); err != nil || !strings.Contains(out, string(filepath.Separator)+store.FileName+")") {
		t.Fatalf("disable in the current directory's store: %q %v", out, err)
	}
	t.Setenv(env.DataVar, stateDir)
	errOut.Reset()
	if _, err := runUserWith(t, "", "add", "carl", "-no-password"); err != nil || errOut.Len() > 0 {
		t.Fatalf("the service's store: %v %q", err, errOut.String())
	}
}

// user rename moves the user and its password to the new name, ends its
// sessions and keeps its keys; it asks for the password unless
// -no-password, and refuses a taken name before asking.
func TestUserRename(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	if _, err := runUserWith(t, "a-pass-001\n", "add", "anna", "-password-stdin"); err != nil {
		t.Fatal(err)
	}
	runUserWith(t, "", "add", "bob", "-no-password")
	key, _ := runUserWith(t, "", "token", "anna", "-label", "k")
	for _, c := range []struct{ in, args, want string }{
		{"x\n", "rename anna bob -password-stdin", "exists"},
		{"x\n", "rename nobody carl -password-stdin", "no user"},
		{"", "rename anna carl", "no terminal"},
		{"", "rename anna carl -no-password -password-stdin", "exclude each other"},
		{"", "rename anna", "give the name and the new name"},
		{"a-pass-003\n", "rename anna bad! -password-stdin", "bad user name"},
	} {
		if _, err := runUserWith(t, c.in, strings.Fields(c.args)...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.args, err, c.want)
		}
	}
	st, _ := store.Open(dir, store.Options{})
	anna, _, _ := st.User(ctx, "anna")
	st.AddToken(ctx, anna.ID, store.TokenSession, "browser", time.Now().Add(time.Hour))
	st.Close()
	out, err := runUserWith(t, "a-pass-003\n", "rename", "anna", "Annabel", "-password-stdin")
	if err != nil || !strings.Contains(out, "user anna renamed to annabel; its sessions are ended, its API keys kept (store ") {
		t.Fatalf("rename: %q %v", out, err)
	}
	st, err = store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	got, ok, _ := st.User(ctx, "annabel")
	if !ok || got.ID != anna.ID || !signsIn(t, st, "annabel", "a-pass-003") || signsIn(t, st, "anna", "a-pass-001") {
		t.Fatalf("annabel %+v %v", got, ok)
	}
	toks, _ := st.Tokens(ctx, anna.ID)
	if len(toks) != 1 || toks[0].Kind != store.TokenAPI {
		t.Fatalf("the tokens left: %+v", toks)
	}
	if tok, ok, _ := st.TokenByHash(ctx, store.HashToken(strings.TrimSpace(key))); !ok || tok.UserID != anna.ID {
		t.Fatalf("the key: %+v %v", tok, ok)
	}
	rows, _ := st.AuditList(ctx, time.Time{}, 50, "")
	found := false
	for _, r := range rows {
		found = found || r.Action == "user.update" && r.Target == "user:annabel" && strings.Contains(string(r.Detail), `"from":"anna"`)
	}
	if !found {
		t.Fatalf("no audit row of the rename: %+v", rows)
	}
}

// massimo user add, passwd and rename hold a new password to the rule of
// internal/password, 8 to 64 characters (AP PasswordRules, D4-A,
// D7-A): seven are refused with the rule's words and change nothing,
// eight are taken. A rename of a user whose password of two characters
// was set before asks for a new one, or -no-password (D54-A).
func TestUserPasswordRule(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	short, eight := "seven-7\n", "eight-88\n"
	refused := func(what string, err error, want string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", what, err, want)
		}
	}
	_, err := runUserWith(t, short, "add", "anna", "-password-stdin")
	refused("add, 7", err, "user add: password: at least 8 characters")
	_, err = runUserWith(t, strings.Repeat("ü", 65)+"\n", "add", "anna", "-password-stdin")
	refused("add, 65", err, "user add: password: at most 64 characters")
	if _, err := runUserWith(t, strings.Repeat("ü", 64)+"\n", "add", "anna", "-password-stdin"); err != nil {
		t.Fatalf("add, 64 of two bytes each: %v", err)
	}
	_, err = runUserWith(t, short, "passwd", "anna", "-password-stdin")
	refused("passwd, 7", err, "user passwd: password: at least 8 characters")
	_, err = runUserWith(t, "password1\n", "passwd", "anna", "-password-stdin")
	refused("passwd, a common one", err, "user passwd: password: a common password")
	_, err = runUserWith(t, "password1\n", "add", "erin", "-password-stdin")
	refused("add, a common one", err, "user add: password: a common password")
	_, err = runUserWith(t, "password1\n", "rename", "anna", "annabel", "-password-stdin")
	refused("rename, a common one", err, "user rename: password: a common password; a rename sets the password again, under the new name: give a new one, or -no-password, which leaves the user with its keys only")
	// MASSIMO_COMMON_PASSWORDS turns the list off, and a value that is
	// neither on nor off stops the command.
	t.Cleanup(func() { password.UseCommon(true) })
	t.Setenv(env.CommonPasswords, "maybe")
	_, err = runUserWith(t, eight, "add", "erin", "-password-stdin")
	refused("add, a bad switch", err, `user add: MASSIMO_COMMON_PASSWORDS "maybe": want on or off`)
	t.Setenv(env.CommonPasswords, "off")
	if _, err := runUserWith(t, "password1\n", "add", "erin", "-password-stdin"); err != nil {
		t.Fatalf("add, a common one with the list off: %v", err)
	}
	t.Setenv(env.CommonPasswords, "")
	_, err = runUserWith(t, "password1\n", "passwd", "erin", "-password-stdin")
	refused("passwd, the list on again", err, "user passwd: password: a common password")
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !signsIn(t, st, "anna", strings.Repeat("ü", 64)) {
		t.Fatal("a refused passwd changed the password")
	}
	// Two users with a password of two characters, set before the rule.
	for _, name := range []string{"bob", "carl"} {
		if _, err := st.AddUserOpaque(ctx, store.User{Name: name, Role: store.RoleViewer}, "pw", 0); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()
	if _, err := runUserWith(t, eight, "passwd", "anna", "-password-stdin"); err != nil {
		t.Fatalf("passwd, 8: %v", err)
	}
	_, err = runUserWith(t, "pw\n", "rename", "bob", "robert", "-password-stdin")
	refused("rename with the old short password", err, "user rename: password: at least 8 characters; a rename sets the password again, under the new name: give a new one, or -no-password, which leaves the user with its keys only")
	if _, err := runUserWith(t, eight, "rename", "bob", "robert", "-password-stdin"); err != nil {
		t.Fatalf("rename, 8: %v", err)
	}
	if _, err := runUserWith(t, "", "rename", "carl", "charles", "-no-password"); err != nil {
		t.Fatalf("rename -no-password: %v", err)
	}
	st, err = store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if !signsIn(t, st, "anna", "eight-88") || !signsIn(t, st, "robert", "eight-88") {
		t.Fatal("a password of 8 characters does not sign in")
	}
	if c, ok, _ := st.User(ctx, "charles"); !ok || c.HasPassword {
		t.Fatalf("charles after a rename with -no-password: %+v", c)
	}
}

// massimo user add, passwd and rename refuse a new password that
// contains the user's name or display name, the host's name, massimo or
// maxcube, whatever the case, with the rule's words, and change nothing
// (AP PasswordRules, D50-A); the same password with one letter changed
// is taken.
func TestUserPasswordNames(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	const said = "password: contains the user's or the server's name"
	refused := func(what string, err error, cmd string) {
		t.Helper()
		if err == nil || err.Error() != cmd+": "+said {
			t.Errorf("%s: %v, want %q", what, err, cmd+": "+said)
		}
	}
	_, err := runUserWith(t, "ANNA-river-2026\n", "add", "anna", "-password-stdin")
	refused("add, the login name", err, "user add")
	_, err = runUserWith(t, "river-BERG-2026\n", "add", "anna", "-display-name", "Anna Berg", "-password-stdin")
	refused("add, a word of the display name", err, "user add")
	_, err = runUserWith(t, "ferry-KITCHEN-7\n", "add", "anna", "-password-stdin")
	refused("add, the host's name", err, "user add")
	if _, err := runUserWith(t, "anne-river-2026\n", "add", "anna", "-display-name", "Anna Berg", "-password-stdin"); err != nil {
		t.Fatalf("add, the name with one letter changed: %v", err)
	}
	_, err = runUserWith(t, "my-Massimo-1\n", "passwd", "anna", "-password-stdin")
	refused("passwd, massimo", err, "user passwd")
	_, err = runUserWith(t, "berg-river-2026\n", "passwd", "anna", "-password-stdin")
	refused("passwd, the stored display name", err, "user passwd")
	_, err = runUserWith(t, "robert-river-9\n", "rename", "anna", "robert", "-password-stdin")
	if err == nil || !strings.HasPrefix(err.Error(), "user rename: "+said+"; a rename sets the password again") {
		t.Errorf("rename, the new name: %v", err)
	}
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, ok, _ := st.User(context.Background(), "robert"); ok {
		t.Fatal("a refused rename renamed")
	}
	if !signsIn(t, st, "anna", "anne-river-2026") {
		t.Fatal("a refused passwd changed the password")
	}
}

// user list shows an integration's users as the page does, by the chain
// "<the integration's name> › <its display name>", with ", as <login
// name>" where one is linked to a Massimo user (AP StoreRaise v1.2,
// Block 4).
func TestUserListChain(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	if _, err := runUserWith(t, "", "add", "anna", "-display-name", "Anna", "-no-password"); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	req, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa", InstanceID: strings.Repeat("ab", 16)}, "ABCDEF")
	if err != nil {
		t.Fatal(err)
	}
	i, err := st.ApproveIntegration(ctx, req.UUID, []string{"read"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	subject := strings.Repeat("c1", 16)
	if _, err := st.IntegrationUser(ctx, i, store.IntegrationSeen{Subject: subject, Name: "Anna's phone", Level: "view"}); err != nil {
		t.Fatal(err)
	}
	anna, _, _ := st.User(ctx, "anna")
	if _, err := st.LinkIntegrationUser(ctx, i.ID, subject, anna.ID, 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	out, err := runUserWith(t, "", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"SHOWN AS", "Casa › Anna's phone, as anna", "Casa › system", i.UUID + ":  ", "Casa  "} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %s", want, out)
		}
	}
}

// user list shows a user's e-mail address: the verified one, the one that
// waits marked, "-" for none (AP Mail v1.0, Block 6).
func TestUserListShowsEmail(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	for _, name := range []string{"anna", "bert", "carl"} {
		if _, err := runUserWith(t, "", "add", name, "-no-password"); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	anna, _, _ := st.User(ctx, "anna")
	bert, _, _ := st.User(ctx, "bert")
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "idp", Issuer: "https://idp.example.org", ClientID: "massimo", ClientSecret: "s3cret"}, 0); err != nil {
		t.Fatal(err)
	}
	identity, err := st.AddSubjectIdentity(ctx, anna.ID, "idp", "sub-anna", 0)
	if err != nil {
		t.Fatal(err)
	}
	if took, err := st.ProviderEmail(ctx, anna.ID, identity.ID, "anna@example.org", now); err != nil || !took {
		t.Fatal(took, err)
	}
	for id, address := range map[int64]string{anna.ID: "new@example.org", bert.ID: "bert@example.org"} {
		if _, err := st.SetEmail(ctx, id, address, now, 0); err != nil {
			t.Fatal(err)
		}
	}
	// carl's address, verified and removed: mailed notices for its seven days
	carl, _, _ := st.User(ctx, "carl")
	its, err := st.AddSubjectIdentity(ctx, carl.ID, "idp", "sub-carl", 0)
	if err != nil {
		t.Fatal(err)
	}
	if took, err := st.ProviderEmail(ctx, carl.ID, its.ID, "carl@example.org", now); err != nil || !took {
		t.Fatal(took, err)
	}
	if _, err := st.SetEmail(ctx, carl.ID, "", now, 0); err != nil {
		t.Fatal(err)
	}
	out, err := runUserWith(t, "", "list")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	at := strings.Index(lines[0], "E-MAIL")
	if at < 0 {
		t.Fatalf("no column E-MAIL: %s", out)
	}
	got := map[string]string{}
	for _, l := range lines[1:] {
		got[strings.Fields(l)[0]] = strings.TrimSpace(l[at:])
	}
	if got["anna"] != "anna@example.org, new@example.org (not confirmed)" || got["bert"] != "bert@example.org (not confirmed)" ||
		got["carl"] != "carl@example.org (removed, mails until "+now.Add(7*24*time.Hour).Local().Format("2006-01-02 15:04")+")" {
		t.Errorf("the column: %v", got)
	}

	// set back to be confirmed again: the address that waits and is mailed
	// is printed once
	if _, err := st.SetEmail(ctx, anna.ID, "anna@example.org", now, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	if out, err = runUserWith(t, "", "list"); err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
		if column := strings.TrimSpace(l[at:]); strings.Fields(l)[0] == "anna" &&
			(!strings.HasPrefix(column, "anna@example.org (not confirmed, security mails while it waits)") || strings.Count(column, "@") != 1) {
			t.Errorf("set back: %q", column)
		}
	}
	if _, err := st.SetEmail(ctx, anna.ID, "new@example.org", now, 0); err != nil {
		t.Fatal(err)
	}
	if out, err = runUserWith(t, "", "list"); err != nil {
		t.Fatal(err)
	}
	const earlier = "anna@example.org (earlier, security mails until another is confirmed, then 7 days), new@example.org (not confirmed)"
	if !strings.Contains(out, earlier) {
		t.Errorf("another typed: %s", out)
	}
}

// massimo user totp <name> off takes a user's second factor away and ends
// its sessions, its keys kept; user list shows who has one (AP
// SecondFactor, Block 4).
func TestUserSecondFactorOff(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	for _, name := range []string{"anna", "bert"} {
		if _, err := runUserWith(t, "", "add", name, "-no-password"); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	anna, _, _ := st.User(ctx, "anna")
	if _, err := st.SetFactor(ctx, anna.ID, []byte("placeholder-secret-0"), 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "script"}); err != nil {
		t.Fatal(err)
	}
	// factors is user list's SECOND FACTOR column by user.
	factors := func() map[string]string {
		t.Helper()
		out, err := runUserWith(t, "", "list")
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		from, to := strings.Index(lines[0], "SECOND FACTOR"), strings.Index(lines[0], "TOKENS")
		if from < 0 || to < from {
			t.Fatalf("no column SECOND FACTOR: %s", out)
		}
		got := map[string]string{}
		for _, l := range lines[1:] {
			got[strings.Fields(l)[0]] = strings.TrimSpace(l[from:to])
		}
		return got
	}
	if got := factors(); got["anna"] != "yes" || got["bert"] != "no" {
		t.Errorf("before: %v", got)
	}
	if _, err := runUserWith(t, "", "totp", "bert", "off"); err == nil || !strings.Contains(err.Error(), "no second factor") {
		t.Errorf("a user without one: %v", err)
	}
	if _, err := runUserWith(t, "", "totp", "nobody", "off"); err == nil || !strings.Contains(err.Error(), "no user") {
		t.Errorf("no such user: %v", err)
	}
	// codeIn is the one-time code a command printed.
	codeIn := func(out string) string {
		t.Helper()
		m := regexp.MustCompile(`one-time code of \w+: ([a-z2-7]{5}-[a-z2-7]{5})\n`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no code in %q", out)
		}
		return m[1]
	}
	passes := func(code string) bool {
		t.Helper()
		_, ok, _, err := st.JudgeSetupCode(ctx, anna.ID, code, false)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	out, err := runUserWith(t, "", "totp", "Anna", "off")
	if err != nil || !strings.Contains(out, "second factor of anna turned off") {
		t.Fatalf("off: %q %v", out, err)
	}
	first := codeIn(out)
	if !passes(first) {
		t.Error("the printed code does not pass")
	}
	if !strings.Contains(out, "still work") || !strings.Contains(out, "script") {
		t.Errorf("the keys are not listed: %q", out)
	}
	if got := factors(); got["anna"] != "code" {
		t.Errorf("after: %v", got)
	}
	// a new code replaces the first
	out, err = runUserWith(t, "", "totp", "anna", "code")
	if err != nil {
		t.Fatalf("code: %q %v", out, err)
	}
	if next := codeIn(out); passes(first) || !passes(next) {
		t.Error("the first code still passes, or the new one does not")
	}
	tokens, err := st.Tokens(ctx, anna.ID)
	if err != nil || len(tokens) != 1 || tokens[0].Kind != store.TokenAPI {
		t.Errorf("what is left: %+v %v", tokens, err)
	}
	rows, err := st.Events(ctx, store.EventQuery{Kind: "change", Limit: 10})
	if err != nil || !slices.ContainsFunc(rows, func(r store.Event) bool { return strings.Contains(fmt.Sprintf("%s", r.Data), "second_factor.reset") }) {
		t.Errorf("no line of the reset among %d: %v", len(rows), err)
	}
	// the warning the user is told of, as a reset through the API writes it
	// (AP SecondFactor, D93-A)
	rows, err = st.Events(ctx, store.EventQuery{Server: true, Kind: "second_factor_reset", Audit: true, Limit: 10})
	if err != nil || len(rows) != 1 || rows[0].Level != store.LevelWarn || rows[0].Visibility != store.VisibilityAudit {
		t.Fatalf("the warning of the reset: %+v %v", rows, err)
	}
	for _, want := range []string{`"user":"anna"`, `"via":"cli"`} {
		if !strings.Contains(string(rows[0].Data), want) {
			t.Errorf("the warning has no %s: %s", want, rows[0].Data)
		}
	}
	// with a factor there is no code to make, and -revoke-keys removes the
	// keys with the reset
	if _, err := st.SetFactor(ctx, anna.ID, []byte("placeholder-secret-0"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := runUserWith(t, "", "totp", "anna", "code"); err == nil || !strings.Contains(err.Error(), "has a second factor") {
		t.Errorf("a code for a user with a factor: %v", err)
	}
	out, err = runUserWith(t, "", "totp", "anna", "off", "-revoke-keys")
	if err != nil || !strings.Contains(out, "(script) revoked") {
		t.Fatalf("off -revoke-keys: %q %v", out, err)
	}
	if tokens, err := st.Tokens(ctx, anna.ID); err != nil || len(tokens) != 0 {
		t.Errorf("tokens left: %+v %v", tokens, err)
	}
}

// -code gives a one-time code in place of a password: to a new user with
// add, to one that had a password with passwd, whose sessions end.
func TestUserPasswordCode(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	codeOf := regexp.MustCompile(`one-time code of \w+: ([a-z2-7]{5}-[a-z2-7]{5})\n`)
	out, err := runUserWith(t, "", "add", "olga", "-role", "owner", "-code")
	m := codeOf.FindStringSubmatch(out)
	if err != nil || m == nil {
		t.Fatalf("add -code: %q %v", out, err)
	}
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// stands reports whether code stands in place of name's password.
	stands := func(name, code string) bool {
		t.Helper()
		u, ok, err := st.User(ctx, name)
		if err != nil || !ok || u.HasPassword {
			return false
		}
		c, right, _, err := st.JudgeSetupCode(ctx, u.ID, code, false)
		if err != nil {
			t.Fatal(err)
		}
		return right && c.ReplacesPassword
	}
	if !stands("olga", m[1]) {
		t.Error("the new user's code does not stand for a password")
	}
	if _, err := runUserWith(t, "placeholder-pass-1\n", "add", "anna", "-password-stdin"); err != nil {
		t.Fatal(err)
	}
	anna, _, _ := st.User(ctx, "anna")
	if _, _, err := st.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), false); err != nil {
		t.Fatal(err)
	}
	out, err = runUserWith(t, "", "passwd", "anna", "-code")
	if m = codeOf.FindStringSubmatch(out); err != nil || m == nil || !strings.Contains(out, "password of anna removed") {
		t.Fatalf("passwd -code: %q %v", out, err)
	}
	if !stands("anna", m[1]) {
		t.Error("anna's code does not stand for a password")
	}
	if tokens, err := st.Tokens(ctx, anna.ID); err != nil || len(tokens) != 0 {
		t.Errorf("her sessions: %v %v", tokens, err)
	}
	// a password set takes the code away
	if _, err := runUserWith(t, "placeholder-pass-2\n", "passwd", "anna", "-password-stdin"); err != nil {
		t.Fatal(err)
	}
	if _, has, _ := st.SetupCodeOf(ctx, anna.ID); has {
		t.Error("the code stayed")
	}
	for _, args := range [][]string{{"add", "x", "-code", "-no-password"}, {"add", "x", "-code", "-password-stdin"}, {"passwd", "anna", "-code", "-password-stdin"}} {
		if _, err := runUserWith(t, "", args...); err == nil {
			t.Errorf("%v taken", args)
		}
	}
}

// user passwd and user rename set the password and end the sessions in one
// write: where the sessions cannot be ended, nothing changes.
func TestUserPasswdSessionsStay(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	if _, err := runUserWith(t, "a-pass-001\n", "add", "anna", "-password-stdin"); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	anna, _, _ := st.User(ctx, "anna")
	if _, _, err := st.AddToken(ctx, anna.ID, store.TokenSession, "browser", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := storekit.Raw(t, st).ExecContext(ctx, `CREATE TRIGGER sessions_stay BEFORE UPDATE OF deleted_at ON tokens WHEN old.kind = 'session' BEGIN SELECT RAISE(ABORT, 'refused'); END`); err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{"passwd anna -password-stdin", "rename anna annabel -password-stdin"} {
		if _, err := runUserWith(t, "a-pass-002\n", strings.Fields(args)...); err == nil || !strings.Contains(err.Error(), "refused") {
			t.Errorf("%s: %v", args, err)
		}
		if !signsIn(t, st, "anna", "a-pass-001") {
			t.Errorf("%s: the old password does not hold", args)
		}
	}
}
